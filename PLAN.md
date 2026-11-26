# Linux Exam 架构重构 Plan（决策版 v3 · Compose 简化版）

> 本文基于仓库根目录原 `exam改造方案和回答.md` 中的最终决策重新设计。
> v3 变更：砍掉 `exam-docker-helper` / `exam-docker-admin.sock`，改为全量 Docker Compose；网关独立容器 + 内置 sshd + 挂载 docker.sock；网关容器内 `ForceCommand sudo` 直接 `docker exec -it` 透传 PTY。

---

## 0. 决策基线

| 项目 | 最终决定 |
|---|---|
| 排行榜 | **仅内网/大屏展示**，不做公网访问，去掉 sslh/HAProxy |
| SSH 网关 | `exam-gateway` 独立容器，内置 sshd；宿主机只映射一个公网端口，不改宿主机 sshd_config |
| 缓存 | **去掉 Redis**，提交冷却、登录失败计数全部用 Go 内存实现 |
| 容器池 | **取消 idle 池、prewarm.sh、SKIP LOCKED**；首次进入 basic / 解锁 advanced 时按需 `docker run` |
| 资源与上限 | CPU/内存/pids/最大容器数由管理接口和 Web 端动态配置 |
| 旧数据 | 不保留、不迁移，旧库仅留作纪念 |
| 高级题防伪造 | 不做独立 `app` 用户 + secret；接受“能伪造就算他赢” |
| 口令 | 选手自定义，不强制 6 位数字；服务端做最小长度校验 + 失败锁定 |
| 考生容器 sudo | 暂不写死，按后续高级题实际需要再加最小白名单；网关容器的 sudo 仅限网关二进制一条 |
| 审计 | 技术脚本保留；日志保留时长/告知方式由你们活动时决定 |
| 网关 docker 权限 | **不自研 helper**；`exam-gateway` 和 `dashboard-server` 容器挂载 `/var/run/docker.sock`；网关容器内 sshd + `ForceCommand sudo` + 单条 NOPASSWD sudoers；考生容器严格不挂载 |
| 部署方式 | **全量 docker compose**；宿主机 sshd 不改；只映射 gateway 容器的公网 SSH 端口 |

---

## 1. 目标架构

```
                 公网唯一端口（例如 2222）
                          │
                 ┌────────┴─────────┐
                 │ exam-gateway     │  独立容器，内置 sshd
                 │ 容器             │  ForceCommand sudo exam-gateway
                 │ 挂载 docker.sock │  sudo NOPASSWD 单条规则
                 └────────┬─────────┘
                          │ docker exec -it（PTY 直接透传）
        ┌─────────────────┼──────────────────┐
        │                 │                  │
  basic 容器        advanced 容器      dashboard-server 容器
  exam-basic-u42    exam-adv-u42      ├─ 挂载 docker.sock
  （无 sshd）       （supervisord）    ├─ MySQL（无 Redis）
  不挂 docker.sock  不挂 docker.sock   ├─ judge：docker exec verify.sh
                                      ├─ 按需创建/重置容器
                                      └─ 管理接口 + 内存限流
                          │
                 dashboard-web（Nginx，仅内网/大屏）
```

关键原则：

- 容器内**没有 sshd、没有 verify 脚本、没有 flag**。
- 判题由 `dashboard-server` 容器通过挂载的 docker.sock 执行：`docker exec` 读取宿主机 `/opt/exam/challenges/<id>/verify.sh`。
- 容器**按需创建**，不预热、不维护 idle 池。
- 考生容器不能上公网、不能互相访问，只能访问 dashboard API。
- **只有 gateway 容器和 dashboard-server 容器挂载 docker.sock**；考生容器严格不挂载。
- 宿主机 sshd 不动，公网只映射 gateway 容器的 SSH 端口。
- gateway 容器内 `exam` 用户没有 docker 组，只能 sudo 执行网关二进制；网关二进制以 root 身份直接调用 `docker exec -it`。

---

## 2. 关键设计

### 2.1 单端口 SSH 网关（独立容器 + 内置 sshd）

- `exam-gateway` 做成独立容器，容器内跑 sshd，宿主机只映射一个公网端口：

```yaml
exam-gateway:
  build: ./images/gateway
  ports:
    - "2222:22"          # 宿主机唯一公网端口
  volumes:
    - /var/run/docker.sock:/var/run/docker.sock
  networks:
    - exam-svc
  depends_on:
    - dashboard-server
```

- **宿主机 sshd 完全不动**，不配置 `Match User`，也不改 `/etc/ssh/sshd_config`。
- 网关容器内 `/etc/ssh/sshd_config`：

```text
Port 22
PasswordAuthentication yes
PermitRootLogin no
AllowUsers exam
MaxAuthTries 3
LoginGraceTime 20
ClientAliveInterval 60
ForceCommand /usr/bin/sudo /usr/local/bin/exam-gateway
AllowTcpForwarding no
AllowAgentForwarding no
PermitTunnel no
X11Forwarding no
AllowStreamLocalForwarding no
PermitUserEnvironment no
Subsystem sftp /bin/false
```

- 网关容器内 sudoers（单条规则）：

```text
exam ALL=(root) NOPASSWD: /usr/local/bin/exam-gateway
```

- 网关容器内的 `exam` 用户：
  - 使用赛事期间随机 SSH 密码（只作为传输层入口；通过 compose env/secret 注入，启动时设置，不写死在镜像）；
  - **不加入 docker 组**，不能直接执行 `docker`；
  - 只能通过 `sudo /usr/local/bin/exam-gateway` 进入网关程序。
- `exam-gateway` 二进制以 root 运行（sudo 提权）。`GATEWAY_SECRET`、`EXAM_API_URL` 由 entrypoint 写入 root-only `/etc/exam/config`（0600），网关二进制读文件，不依赖 sudo 环境继承。
- 网关二进制职责：
  1. 校验 stdin 是 TTY，非 TTY 直接退出；
  2. **忽略 `SSH_ORIGINAL_COMMAND` 和任何 argv**；
  3. 输入 username / 自定义 passcode，调用 dashboard-server 注册或登录；
  4. 调用 `ensure-container` 按需创建/获取容器；
  5. 校验容器名匹配 `^exam-(basic|advanced)-u[0-9]+$`，并确认容器 running；
  6. 直接 `syscall.Exec` 成 `docker exec -it`（docker CLI 路径按镜像实际，`/usr/bin/docker` 或 `/usr/local/bin/docker`）：

```go
syscall.Exec(dockerPath, []string{
    "docker", "exec", "-it",
    "-u", "exam", "-w", "/home/exam",
    containerName, "bash", "-l",
}, cleanEnv) // cleanEnv: DOCKER_HOST/PATH/TERM/HOME，不含 SSH_*
```

- 因为用 `syscall.Exec` 把网关进程替换成 docker CLI，**PTY 和窗口 resize 完全交给 sshd + docker CLI**，不自己写转发逻辑，避免 resize/信号 bug。
- 代价：从容器里 `exit` 后 SSH 会话直接结束；要切换 basic/advanced 就重新 SSH 登录，再走菜单。这个取舍换来实现简单、稳定。
- 网关流程：

```text
ssh exam@host -p 2222
  → 网关容器 sshd
  → ForceCommand sudo /usr/local/bin/exam-gateway
  → 校验 TTY，忽略 SSH_ORIGINAL_COMMAND
  → 输入 username
      ├─ 新用户：设置自定义 passcode（两次确认）→ /api/gateway/register
      └─ 老用户：输入 passcode → /api/gateway/login
  → 查询用户容器
      ├─ 无 basic：/api/gateway/ensure-container 按需创建
      └─ 有 basic：继续
  → 若 basic 全通关且无 advanced：
        菜单 [1] 进入 basic  [2] 创建/进入 advanced  [3] 退出
  → syscall.Exec docker exec -it
  → 退出容器 = 结束本次 SSH 会话
```

- 非 TTY 拒绝只能挡管道类自动化；Agent 仍可用 PTY。防作弊主要靠网络隔离 + bpftrace 审计 + 赛前规则，不承诺 100%。

### 2.2 docker.sock 权限模型与风险（简化版）

**最终选择**：不自研 `exam-docker-helper` / `exam-docker-admin.sock`，直接给容器挂 docker.sock。

- `exam-gateway` 容器：挂载 `/var/run/docker.sock`。
  - socket 保持 `root:docker 0660`，容器内 `exam` 用户没有 docker 组；
  - 只有一条 sudoers：`exam ALL=(root) NOPASSWD: /usr/local/bin/exam-gateway`；
  - 网关二进制以 root 运行，内部固定调用 `docker exec -it`，不接受学生传入任意命令；
  - 容器名必须由 dashboard-server 返回并通过正则校验。
- `dashboard-server` 容器：挂载 `/var/run/docker.sock`。
  - 容器内进程以 root 或 docker 组用户运行（两者都能访问 socket，均为 root-equivalent）；
  - 用于按需 `docker run`、`docker start/stop/rm`、判题 `docker exec`；
  - API 只在内网/宿主机 bridge 上暴露，使用 gateway secret / container token / admin token；
  - 不在公网暴露。
- **考生容器永远不挂载 docker.sock**。
- 风险：
  - docker.sock = 宿主机 root。网关容器或 server 容器一旦被逃逸/RCE，等于宿主机 root。这是本方案明确接受的取舍。
  - 缓解：
    - 网关镜像最小化（只装 sshd、sudo、docker CLI、ca-certificates、网关二进制），不装编译器和多余工具；
    - `ForceCommand` 固定，禁用转发/sftp；
    - 单条 sudoers，不允许 `sudo docker`；
    - 网关二进制忽略 argv、校验 TTY、固定 docker exec 参数，显式设置 `DOCKER_HOST`/`PATH` 并清理 `SSH_*` 环境变量，不依赖继承环境；
    - 考生容器无 socket、无公网、不能互访；
    - server API 只在内网，token 鉴权；
    - 公网防火墙只放行 gateway 的 SSH 端口。
- 这个方案比 helper 简单很多，PTY/resize 由 `docker exec -it` 自己处理，不再维护自定义 socket 代理。

### 2.3 按需容器生命周期（无池）

**首次进入 basic**：

1. 网关调用 `POST /api/gateway/ensure-container {user_id, tier:"basic"}`。
2. 服务端查 `container` 表 `(user_id, tier)`：
   - 已存在且 running：直接返回；
   - 已存在但 stopped：`docker start` 后返回；
   - 已存在但 error：返回“容器异常，请联系管理员”，并告警；
   - 不存在：创建。
3. 创建流程（全局 `allocMu` 串行化，避免并发重复创建）：

```text
检查上限（max_total / max_basic / max_advanced）
生成 container_id (UUID)、token (32 bytes hex)、docker_name
INSERT container(status=creating)   -- uk_user_tier 兜底
docker run -d \
  --name exam-basic-u<uid> \
  --label exam.managed=true \
  --label exam.tier=basic \
  --label exam.user_id=<uid> \
  --network exam-net \
  --cpus <settings> --memory <settings>m --pids-limit <settings> \
  -e CONTAINER_ID=<uuid> \
  -e CONTAINER_TOKEN=<token> \
  -e EXAM_API_URL=http://host.docker.internal:8888 \
  <image>
等待 /etc/.ready（healthcheck 或 docker exec test -f）
UPDATE container SET status=running
失败：docker rm -f + status=error + 返回 30009
```

4. 并发保护：
   - `uk_user_tier (user_id, tier)` 保证一人一层级只有一台；
   - 全局 `allocMu` 只保护“计数 + INSERT creating”这一小段，不覆盖 `docker run`/ready 等待；
   - 全局 `createSem`（如 5）限制同时执行的 `docker run` + ready 等待，避免开场 50 人打满 Docker daemon；
   - 同一用户的并发请求用 per-user mutex 串行，第二个请求命中唯一键后轮询等待第一台进入 running（最多 30s）。
5. 首次登录延迟：`docker run` + init 通常 1~3s；镜像提前 `docker pull` 到宿主机，禁止运行时拉取。

**advanced 解锁**：

- `ensure-container tier=advanced` 前先校验：
  `count(submissions where user_id=? and question_id in basic_ids) == len(basic_ids)`。
- 未通关返回 `30007`。
- 通关后按同样流程创建 `exam-adv-u<uid>`。

**资源与上限动态配置**：

- 新增 `setting` 表（key/value），服务端启动时加载到内存，管理接口更新 DB + 内存。
- 配置项：
  - `container.cpus`
  - `container.memory_mb`
  - `container.pids_limit`
  - `container.max_total`
  - `container.max_basic`
  - `container.max_advanced`
  - `container.image_basic`
  - `container.image_advanced`
- 创建时读取当前值，并写入 `container` 行留痕。
- 管理接口支持 `apply_running=true`，对运行中容器执行 `docker update --cpus --memory --pids-limit`。
- 上限计数口径：`status IN ('creating','running','resetting')` 视为占用；`stopped/error` 不占容量，但保留记录。
- 超限返回 `30008`，并飞书告警。

**重置**：

- `POST /api/admin/containers/:id/reset`：
  - 置 `resetting`；
  - `docker rm -f`；
  - 用相同 `docker_name`、`container_id`、`token` 重建；
  - advanced 重新执行 generator 恢复故障；
  - 等待 ready，置 `running`；
  - 保持 `user_id` 绑定。
- 如果怀疑 token 泄露，重置时可轮换 token（容器内 `/etc/exam/token` 随之更新，CLI 无需重配）。

**清理**：

- 赛后 `POST /api/admin/containers/cleanup` 或 `ops/cleanup.sh` 删除所有 `exam.managed=true` 容器。
- 不保留 idle 池，不需要 prewarm。

### 2.4 判题

```text
exam-cli submit 101
  → 读取 /etc/exam/token
  → POST /api/user/verify {token, problem_id}
  → server: token_hash → container → user
  → 校验：容器绑定、题目 tier、未提交、内存冷却
  → docker exec -i --user root <container> \
       timeout 10 bash --noprofile --norc -s \
       < /opt/exam/challenges/<id>/verify.sh
  → exit 0：写 submission，返回得分
  → exit != 0：返回截断 stdout 作为提示
```

要点：

- `dashboard-server` 容器只读挂载宿主机 `/opt/exam/challenges`，判题脚本不进入考生容器。
- 双层超时：容器内 `timeout -k 1 10` + server 侧 `context.WithTimeout`。
- 干净环境：`PATH/HOME/LANG` 固定，`WorkingDir=/`，`--noprofile --norc`，避免学生 `.bashrc`/`BASH_ENV` 注入。
- 输出上限 64KB。
- 全局判题并发 semaphore（如 10），满返回 `30013`。
- 重复提交先查 `submission`，再靠 `uk_user_question` 兜底。
- 容器不可用先 `inspect`，stopped 尝试 `start` 一次，仍失败返回 `30009`。

### 2.5 认证、口令与内存限流（无 Redis）

**口令**：

- 选手自定义，注册时输入两次确认。
- 服务端校验：长度 6~64（建议 6 起步，允许字母/数字/符号；不强制纯数字）。
- bcrypt 存储。
- 管理端可重置口令。

**登录失败计数（Go 内存）**：

```go
type FailGuard struct {
    mu    sync.Mutex
    state map[string]*failState // key: username|ip
    max   int
    lock  time.Duration
}
```

- 5 次失败锁 5 分钟；10 次锁 15 分钟（阈值可配置）。
- 后台 goroutine 每分钟清理过期条目。
- 单实例有效；server 重启后计数清零（50 人单机可接受，需在文档注明）。
- 管理端提供“解锁用户”接口。

**提交冷却（Go 内存）**：

```go
type Cooldown struct {
    mu       sync.Mutex
    last     map[int64]time.Time // user_id -> last submit
    cooldown time.Duration
}
```

- `Allow(userID)` 判断并更新时间；默认 3s，可由配置调整。
- 后台清理 10 分钟前的条目。
- 不做分布式锁；明确仅支持单实例部署。

**Redis 移除范围**：

- `conf/config.example.yaml` 删除 redis 段；
- `deploy/docker-compose.yml` 不启动 Redis；
- `register/boot.go` 不初始化 Redis；
- 判题/认证代码不引用 Redis 客户端；
- `dashboard-server/go.mod` 如无直接依赖则清理。

### 2.6 数据库 Schema

```sql
CREATE TABLE user (
  id            BIGINT UNSIGNED NOT NULL AUTO_INCREMENT,
  username      VARCHAR(20)     NOT NULL,
  passcode_hash VARCHAR(255)    NOT NULL,
  created_at    TIMESTAMP(3)    NOT NULL DEFAULT CURRENT_TIMESTAMP(3),
  updated_at    TIMESTAMP(3)    NOT NULL DEFAULT CURRENT_TIMESTAMP(3)
                                ON UPDATE CURRENT_TIMESTAMP(3),
  PRIMARY KEY (id),
  UNIQUE KEY uk_username (username)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4;

CREATE TABLE container (
  id           BIGINT UNSIGNED NOT NULL AUTO_INCREMENT,
  container_id CHAR(36)        NOT NULL,          -- 服务端生成 UUID
  docker_id    VARCHAR(64)     NULL,              -- docker inspect 的 Id
  docker_name  VARCHAR(64)     NOT NULL,          -- exam-basic-u42
  tier         ENUM('basic','advanced') NOT NULL,
  user_id      BIGINT UNSIGNED NOT NULL,
  status       ENUM('creating','running','resetting','stopped','error','disabled')
               NOT NULL DEFAULT 'creating',
  token_hash   CHAR(64)        NOT NULL,          -- 容器 token SHA-256
  cpus         DECIMAL(4,2)    NOT NULL,          -- 创建时快照
  memory_mb    INT UNSIGNED    NOT NULL,
  pids_limit   INT UNSIGNED    NOT NULL,
  last_error   TEXT            NULL,
  last_seen_at TIMESTAMP(3)    NULL,
  created_at   TIMESTAMP(3)    NOT NULL DEFAULT CURRENT_TIMESTAMP(3),
  updated_at   TIMESTAMP(3)    NOT NULL DEFAULT CURRENT_TIMESTAMP(3)
                               ON UPDATE CURRENT_TIMESTAMP(3),
  PRIMARY KEY (id),
  UNIQUE KEY uk_container_id (container_id),
  UNIQUE KEY uk_docker_name (docker_name),
  UNIQUE KEY uk_user_tier (user_id, tier),        -- 一人一层级一台
  KEY idx_status (status),
  CONSTRAINT fk_container_user FOREIGN KEY (user_id) REFERENCES user(id)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4;

CREATE TABLE submission (
  id           BIGINT UNSIGNED NOT NULL AUTO_INCREMENT,
  user_id      BIGINT UNSIGNED NOT NULL,
  question_id  BIGINT          NOT NULL,
  container_id CHAR(36)        NULL,              -- 审计用
  created_at   TIMESTAMP(3)    NOT NULL DEFAULT CURRENT_TIMESTAMP(3),
  updated_at   TIMESTAMP(3)    NOT NULL DEFAULT CURRENT_TIMESTAMP(3)
                               ON UPDATE CURRENT_TIMESTAMP(3),
  PRIMARY KEY (id),
  UNIQUE KEY uk_user_question (user_id, question_id),
  KEY idx_question (question_id),
  CONSTRAINT fk_submission_user FOREIGN KEY (user_id) REFERENCES user(id)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4;

CREATE TABLE setting (
  k          VARCHAR(64)  NOT NULL,
  v          VARCHAR(255) NOT NULL,
  updated_at TIMESTAMP(3) NOT NULL DEFAULT CURRENT_TIMESTAMP(3)
                          ON UPDATE CURRENT_TIMESTAMP(3),
  PRIMARY KEY (k)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4;
```

- 不再有 `idle` 状态，不再需要池表。
- `uk_user_tier` 是按需创建的核心并发保护。
- 旧库不迁移，直接新库。

### 2.7 API 协议

统一响应仍用 mygo `reply.Success/Fail` 的 `{code,message,data}`。

#### 网关内部接口（仅 compose 内网 / 考生网络 bridge，`Authorization: Bearer <gateway_secret>`）

| 方法 | 路径 | 说明 |
|---|---|---|
| POST | `/api/gateway/register` | `{username, passcode}` 注册 |
| POST | `/api/gateway/login` | `{username, passcode, ip}` 登录，返回用户 + 容器 |
| POST | `/api/gateway/ensure-container` | `{user_id, tier}` 按需创建/返回容器 |
| GET | `/api/gateway/containers?user_id=` | 用户容器列表 |
| POST | `/api/gateway/session` | `{user_id, container_id, action, ip}` 会话日志 |

#### 考生接口（容器 token）

| 方法 | 路径 | 说明 |
|---|---|---|
| POST | `/api/user/verify` | `{token, problem_id}` 触发判题 |
| POST | `/api/user/info` | `{token}` 用户分数、容器、basic/advanced 进度 |
| GET | `/api/problem/:id?token=` | 题面 |

#### 排行榜（内网）

| 方法 | 路径 | 说明 |
|---|---|---|
| GET | `/api/dashboard` | 合并 basic/advanced 分数、最后提交时间 |

#### 管理接口（`X-Admin-Token`）

| 方法 | 路径 | 说明 |
|---|---|---|
| GET/PUT | `/api/admin/settings` | 读取/更新 CPU、内存、pids、max_total/basic/advanced；`apply_running` |
| GET | `/api/admin/containers` | 容器列表、状态、资源、用户 |
| POST | `/api/admin/containers/:id/reset` | 重建容器，保持绑定 |
| POST | `/api/admin/containers/:id/start|stop|remove` | 生命周期 |
| POST | `/api/admin/containers/cleanup` | 清理所有 managed 容器 |
| GET | `/api/admin/participants` | 参赛者分数、basic 通关情况（手动核对奖品） |
| POST | `/api/admin/users/:username/reset-passcode` | 重置口令 |
| POST | `/api/admin/users/:username/unlock` | 解除登录锁定 |
| GET | `/api/admin/stats` | 容器数、宿主机资源、判题统计 |

#### 错误码

| 码 | 含义 |
|---|---|
| 30000 | 答案错误 |
| 30001 | 题目不存在 |
| 30002 | 已提交过 |
| 30003 | 容器未注册/未绑定 |
| 30004 | 题目层级不匹配 |
| 30005 | 提交冷却中 |
| 30006 | 判题超时 |
| 30007 | basic 未通关，advanced 未解锁 |
| 30008 | 容器数量已达上限 |
| 30009 | 容器创建/启动失败 |
| 30010 | 认证失败 |
| 30011 | 账号锁定 |
| 30012 | 口令格式非法 |
| 30013 | 系统繁忙（判题并发满） |
| 30014 | 容器创建中，请稍候 |

### 2.8 题目元数据

宿主机 `/opt/exam/challenges/<tier>/<id>_<name>/`：

```yaml
id: 101
name: "修复 Nginx 上游端口"
tier: advanced
score: 100
order: 1
description: |
  ...
verify_script: verify.sh
timeout: 10
cooldown: 3
requires: []
```

- `id` 全局唯一。
- `verify_script` 限制在题目目录内，禁止 `..`。
- 启动时校验脚本存在、tier 合法、分数非负。
- `exam-cli show <id>` 返回 `description`。
- 题目目录**只放宿主机**，不 COPY 进镜像。

### 2.9 镜像、Compose 与网络

**gateway 镜像**：

- 基础：Debian slim 或 Ubuntu minimal。
- 包：`openssh-server sudo ca-certificates` + 静态 docker CLI（只装 CLI，不装 dockerd）。
- 内置：
  - `/usr/local/bin/exam-gateway`
  - `/etc/ssh/sshd_config`（`ForceCommand sudo exam-gateway`、禁用转发/sftp）
  - `/etc/sudoers.d/exam-gateway`（单条 NOPASSWD）
- 容器启动时从 `SSH_PASSWORD` 设置 `exam` 密码、生成 host key，前台 `sshd -D`。
- 挂载 `/var/run/docker.sock`；不挂载考生容器的任何东西。
- 资源建议：`--cpus=0.5 --memory=128m`（按实际调整）。

**basic 镜像**：

- Ubuntu 24.04。
- 包：`bash coreutils procps iproute2 curl ca-certificates vim nano less grep sed gawk findutils tar gzip unzip`。
- 不装：`openssh-server`、`shc`、`gcc`。
- 用户 `exam`。
- `init.sh`：读取 env → 写 `/etc/container_id`、`/etc/exam/token`、`/etc/exam/config` → `touch /etc/.ready` → `exec sleep infinity`。
- 默认资源：`--cpus=1 --memory=256m --pids-limit=256`（可被管理端覆盖）。

**advanced 镜像**：

- Ubuntu 24.04 + `nginx python3 supervisord curl iproute2 procps`。
- **不创建 app 用户、不做 secret 防伪造**（按最终决策）。
- supervisord 以 root 运行，程序尽量 `user=exam`、高位端口（8080/8081），减少 sudo 需求。
- 如果某题必须 root 操作，再在 Phase 4 按题加最小 sudo 白名单；不预先写死。
- generator 以 root 布置故障，文件尽量 chown 给 exam，保证考生可修。
- `init.sh`：
  - 首次启动运行 generator（`/var/lib/exam/.generated` 标记）；
  - 每次启动拉起 supervisord；
  - `touch /etc/.ready`；
  - `exec supervisord -n`。
- 默认资源：`--cpus=1 --memory=512m --pids-limit=512`（可覆盖）。

**init.sh 幂等**：

- 源脚本保留在 `/opt/exam/` 只读层，不删除；
- 去掉 `shc`、`rm verify.sh*`、`rm generator.py`；
- 修复当前 `docker restart` 必挂问题。

**全量 Docker Compose 部署**：

```yaml
services:
  mysql:
    image: mysql:8
    networks: [exam-svc]
    # 不映射公网端口

  dashboard-server:
    build: ./dashboard-server
    volumes:
      - /var/run/docker.sock:/var/run/docker.sock
      - /opt/exam/challenges:/opt/exam/challenges:ro
    networks: [exam-svc, exam-net]
    depends_on: [mysql]
    ports:
      - "10.42.0.1:8888:8888"   # 仅绑到 exam-net bridge 网关 IP

  dashboard-web:
    build: ./dashboard-web
    networks: [exam-svc]
    ports:
      - "127.0.0.1:8080:80"      # 仅内网/本机；大屏按需改 LAN IP

  exam-gateway:
    build: ./images/gateway
    ports:
      - "2222:22"
    environment:
      EXAM_API_URL: "http://dashboard-server:8888"
      GATEWAY_SECRET: "${GATEWAY_SECRET}"
      SSH_PASSWORD: "${SSH_PASSWORD}"
    volumes:
      - /var/run/docker.sock:/var/run/docker.sock
    networks: [exam-svc]
    depends_on: [dashboard-server]

networks:
  exam-svc:
  exam-net:
    internal: true
    ipam:
      config:
        - subnet: 10.42.0.0/16
    driver_opts:
      com.docker.network.bridge.enable_icc: "false"
```

**考生容器网络**：

- 由 dashboard-server 通过 docker.sock 创建：

```bash
docker run -d \
  --name exam-basic-u42 \
  --network exam-net \
  --add-host=host.docker.internal:host-gateway \
  --label exam.managed=true \
  ...
```

- `exam-net` 使用 `internal: true` + `enable_icc=false`：
  - 考生容器不能上公网；
  - 考生容器之间不能互访；
  - 只能访问宿主机上暴露的 dashboard API。
- dashboard-server API 的暴露方式：
  - 方案 A（优先）：把 server 的 8888 绑定到 `exam-net` 的 bridge 网关 IP，例如 `10.42.0.1:8888:8888`；
  - server 同时接到 `exam-svc` 和 `exam-net`，确保网络和端口绑定存在；`icc=false` 阻止考生直接访问 server 容器 IP，考生走宿主 bridge IP；
  - 方案 B（A 不通时）：server 用 `network_mode: host`，监听 `10.42.0.1:8888`；
  - 考生容器通过 `http://host.docker.internal:8888` 访问。
- 宿主机防火墙/`DOCKER-USER`：
  - 公网只放行 gateway 的 2222；宿主机 sshd 只监听 127.0.0.1 或由防火墙拒绝 22；
  - 允许 `exam-net` 网段 → `10.42.0.1:8888`；
  - 拒绝 `exam-net` 网段 → 宿主机其他端口（包括宿主机 sshd 和 gateway 的 2222）。
- MySQL 只在 `exam-svc`，不加入 `exam-net`，考生不可达。
- gateway 容器只在 `exam-svc`，考生不可达。
- 排行榜 Nginx 只监听内网/`127.0.0.1`，不开放公网。
- Phase 0 必须实测“`icc=false` + 宿主发布端口”下考生能否访问 API；不通就切方案 B。

### 2.10 管理端动态配置

- 后端 `setting` 表 + 内存缓存。
- 管理 Web（dashboard-web 增加 `/admin` 页面）：
  - 输入 admin token；
  - 修改 `cpus / memory_mb / pids_limit / max_total / max_basic / max_advanced`；
  - 可选“应用到运行中容器”（`docker update`）；
  - 查看容器列表、状态、重置/停止/启动/删除；
  - 查看参赛者 basic 通关和分数，便于手动核对奖品。
- 排行榜页面保持只读，不加管理入口（或仅内网可见）。

### 2.11 审计

- 保留 `ops/audit/execsnoop.bt` + `analyze.py`：
  - 抓 `tracepoint:syscalls:sys_enter_execve`；
  - 输出时间、PID、cgroup、容器 ID、argv；
  - 分析脚本按容器聚合，标记命令间隔 < 3s、连续大量命令、无编辑行为等。
- **审计日志必须能映射回人**：
  - `ops/audit/analyze.py` 支持 `--mapping mapping.csv` 或直接查数据库，把 cgroup / 容器 ID 映射为 `docker_name`（如 `exam-basic-u42`）和 `username`；
  - 新增 `ops/audit/export-mapping.sh`，从 MySQL 导出：
    `container_id, docker_id, docker_name, tier, user_id, username, status, created_at, updated_at`；
  - 分析输出按人汇总：`username`、`docker_name`、时间范围、命令数、异常标记、原始日志文件路径；
  - 容器重建/重置时保持 `container_id`/`docker_name` 不变；清理容器前先导出 mapping，避免赛后只剩 cgroup ID 无法对人。
- 网关层按键审计为可选增强，不在 MVP 内。
- 日志保留时长和告知方式由活动方决定，技术侧只负责落盘和轮转。

---

## 3. 分阶段实施

### Phase 0：架构 PoC（1~2 天）

目标：验证五个关键假设，避免后面返工。

1. **Compose 网络**：`exam-net` 使用 `internal: true` + `enable_icc=false` 时：
   - 考生容器能否通过宿主机发布端口访问 dashboard API（优先 `10.42.0.1:8888`）；
   - 是否完全不能访问公网、不能互访；
   - 不通则验证 server `network_mode: host` 方案。
2. **网关容器 PTY**：
   - 网关容器内 sshd + `ForceCommand /usr/bin/sudo /usr/local/bin/exam-gateway` 可用；
   - `syscall.Exec` 成 `docker exec -it` 后，输入、输出、窗口 resize 正常；
   - 非 TTY 被拒绝；`SSH_ORIGINAL_COMMAND` 被忽略；
   - `exam` 用户不能直接执行 `docker`，`sudo -l` 只有网关一条规则。
3. **按需创建**：`docker run` + ready 检测的耗时；50 并发创建时 Docker daemon 压力；确定创建并发上限。
4. **docker.sock 挂载**：确认 gateway/server 容器能通过挂载的 socket 创建/exec；考生容器无 socket。
5. **bpftrace 环境**：在宿主机直接验证：
   - `bpftrace --version`、内核版本、`/sys/kernel/debug/tracing` / `tracefs` 是否可用；
   - `tracepoint:syscalls:sys_enter_execve` 能否正常挂载并输出 PID/cgroup/argv；
   - 容器内执行命令时，日志能否抓到对应 cgroup/容器 ID；
   - 如果内核头文件/权限/内核版本不支持，Phase 0 就改用替代方案（如 `execsnoop-bpfcc`、auditd 或 Docker events），不要拖到 Phase 6。

**验证**：记录网络、PTY、创建耗时、socket 权限、bpftrace 可用性数据；确定默认资源上限和审计备选方案。

> 当前开发机快速检查（2026-11-26）：`uname -r` = `7.3.5+deb14-amd64`；当前登录用户 uid 1000，`bpftrace` 仍不在 PATH，`sudo` 需要密码，因此未在此环境直接挂探针。
> 已提供安全的一键检查脚本 `ops/audit/check-bpftrace.sh`：只列 tracepoint，并挂一个 10 秒内自动退出的一次性 `sys_enter_execve` 探针，不修改内核参数、不加载 kprobe、不常驻。请在比赛宿主机用 root 执行：`sudo bash ops/audit/check-bpftrace.sh`。

### Phase 1：数据模型、配置与内存限流（2~3 天）

**改动**：

- 新 Schema：`user/container/submission/setting`。
- 删除旧 `user.container_id`、`submission.container_id` 逻辑。
- `dashboard-server/dao/model|query` 重新生成。
- `cmd/gen/generate.go` 更新表列表，清理 `deleted_at` 生成配置。
- `comm/code.go` 修 30002 冲突，新增错误码。
- `comm/config.go`：Judge、Gateway、Container、Contest 配置。
- 新增 `service/problem/`：meta.yaml 加载/校验。
- 新增 `service/cooldown/`：Go 内存冷却。
- 新增 `service/failguard/`：Go 内存登录失败计数。
- 删除 Redis 配置与初始化。
- `register/boot.go`：加载题目、settings、内存限流器。

**验证**：

- `go test -race ./...`
- 空库执行 Schema，检查 `uk_user_tier`、`uk_user_question`。
- 合法/非法 meta.yaml 启动校验。
- 内存冷却/失败计数并发测试，无 data race。
- server 重启后计数清零（预期行为）。

### Phase 2：docker.sock 判题 + exam-cli 重写（3~4 天）

**改动**：

- `dashboard-server/service/judge/`：Docker exec 判题、双层超时、输出截断、并发 semaphore。
- `api/user/verify.go`：token + problem_id，校验绑定/tier/重复/冷却。
- `exam-cli`：
  - 删除 `login.go`；
  - `submit <problem_id>` 新协议；
  - `info` 新响应；
  - 新增 `show <problem_id>`；
  - `conf` 改为 `EXAM_API_URL` / `EXAM_TOKEN`；
  - 修冗余错误分支和帮助文本。
- `exam-cli/comm` 新响应结构。

**验证**：

- 测试容器上提交正确/错误/重复/冷却/超时/tier 不匹配/token 错误。
- DB 只落一条 submission，分数正确。
- verify 失败返回 stdout，输出截断。
- `.bashrc`/`PATH` 注入不影响判题。

### Phase 3：网关容器、按需容器与管理接口（5~6 天）

**改动**：

- 新增 `images/gateway/`：
  - `Dockerfile`（sshd + sudo + docker CLI + exam-gateway）
  - `sshd_config`（ForceCommand sudo、禁用转发/sftp）
  - `sudoers`（单条 `exam ALL=(root) NOPASSWD: /usr/local/bin/exam-gateway`）
  - `entrypoint.sh`（生成 host key，前台 sshd）
- 新增 `exam-gateway/` 二进制：
  - `main.go`
  - `internal/auth/`（自定义口令注册/登录）
  - `internal/api/`（调用 dashboard-server）
  - `internal/menu/`（basic/advanced 菜单）
  - `internal/session/`（会话日志）
  - `internal/attach/`（校验容器名后 `syscall.Exec` docker exec -it）
  - **不实现 helper / socket 代理 / PTY 转发**
- `dashboard-server/service/container/`：
  - `ensure`（按需创建）
  - `start/stop/remove/reset`
  - `docker run` 参数拼装
  - ready 轮询
- `dashboard-server` 容器挂载 `/var/run/docker.sock`。
- `api/gateway/`：register/login/ensure-container/containers/session。
- `api/admin/settings.go`、`containers.go`、`participants.go`、`users.go`。
- `setting` 表读写 + 内存缓存。
- `deploy/docker-compose.yml`：mysql + dashboard-server + dashboard-web + exam-gateway。
- `ops/reset-container.sh`、`ops/cleanup.sh`（不再有 prewarm）。

**验证**：

- 非 TTY 拒绝；`SSH_ORIGINAL_COMMAND` 忽略；`ssh -L`/`sftp`/agent forwarding 拒绝。
- 网关容器内 `exam` 用户执行 `docker ps` → 无权限；`sudo -l` 只有 `/usr/local/bin/exam-gateway`。
- 网关容器内 `docker exec -it` 的输入输出、窗口 resize 正常；退出后 SSH 会话结束，重连可切换容器。
- 新用户注册 → 首次登录按需创建 basic → 进入容器。
- 并发双击/双端登录只创建一台（`uk_user_tier` + per-user mutex）。
- basic 全通关 → 菜单 → 按需创建 advanced。
- 达到 max 上限 → 30008，管理端调大后可继续。
- 管理端修改 CPU/内存/pids → 新容器生效；`apply_running` 后旧容器也生效。
- 重置容器 → 用户重新登录仍进入同一绑定。
- 无 Redis：重启 server 后冷却/锁定清零，功能正常。
- 考生容器内确认没有 `/var/run/docker.sock`。

### Phase 4：双镜像、网络隔离与题目内容（5~7 天）

**改动**：

- `images/basic/`：Dockerfile、init.sh、rootfs；构建 `linux-exam-basic`。
- `images/advanced/`：Dockerfile、init.sh、supervisord.conf、generator、services；构建 `linux-exam-advanced`。
- 镜像提前 `docker pull`/`docker build` 到宿主机，运行时禁止拉取。
- 去掉 shc/sshd/verify 脚本。
- init.sh 幂等，修复 restart。
- 网络 `exam-net` + icc=false + internal。
- 题目：
  - basic 6~8 题（文件、权限、grep/sed、进程、网络、压缩、软链接等）；
  - advanced 4~5 个 checkpoint（Nginx 配置、端口冲突、权限、日志排错等），每个独立 problem_id/分数。
- 高级题暂不做 secret 防伪造；verify 检查进程/端口/配置/日志/HTTP 响应，接受伪造风险。
- sudo 白名单按题目需要再加，不预先写死。

**验证**：

- `docker restart` 后容器健康。
- 容器内无法访问公网；容器 A 无法访问容器 B。
- 每个 checkpoint 初始失败，按预期修复后通过。
- 资源限制生效（`docker stats`）。
- 首次创建耗时在可接受范围。

### Phase 5：排行榜、管理 Web、部署与运维（3~4 天）

**改动**：

- `/api/dashboard` 合并 basic/advanced 分数、最后提交、basic 通关。
- `dashboard-web` 排行榜改为分层展示。
- 新增 `/admin` 管理页：settings、容器列表/重置、参赛者列表。
- `deploy/docker-compose.yml`：MySQL + dashboard-server + dashboard-web（Nginx）+ exam-gateway；不启动 Redis。
- gateway 和 server 容器挂载 `/var/run/docker.sock`；考生容器不挂载。
- 宿主机 sshd 不改；公网只映射 gateway 的 SSH 端口。
- Nginx 仅内网监听；排行榜不开放公网。
- `ops/healthcheck.sh`、`ops/backup.sh`、`ops/cleanup.sh`、`ops/reset-container.sh`。

**验证**：

- 从零部署，跑通注册/登录/按需创建/判题/排行榜/管理页。
- 50 并发登录创建压测，观察 Docker daemon、CPU、内存、创建耗时。
- 管理端调整上限/资源，验证新容器和运行中容器。
- 重置、清理、备份可用。

### Phase 6：审计与加固（2~3 天）

**改动**：

- `ops/audit/execsnoop.bt` + `analyze.py` + `export-mapping.sh`。
- `analyze.py` 支持 `--mapping mapping.csv` 或 `--db` 查询，把 cgroup / 容器 ID 解析为：
  - `docker_name`（如 `exam-basic-u42`）；
  - `username`；
  - `tier`、`container_id`、时间范围。
- `export-mapping.sh` 从 MySQL 导出 `container_id, docker_id, docker_name, tier, user_id, username, status, created_at, updated_at`；清理容器前必须先导出。
- 分析输出按人汇总：`username`、`docker_name`、命令数、异常标记、原始日志路径，赛后可直接按人复核。
- 判题脚本安全：绝对路径、干净环境、不 source 学生文件、输出上限。
- 网关容器加固：最小镜像、ForceCommand 固定、单条 sudoers、忽略 argv/SSH_ORIGINAL_COMMAND、sshd 禁用转发/sftp、记录登录与 exec 日志。
- 可选：gateway 容器 `--read-only` + tmpfs、`cap-drop`、`no-new-privileges`（需实测 sshd/sudo 兼容）。
- 管理/考生接口 token、限流、仅内网。
- 容器 cap-drop（在不影响 sudo 的前提下）、pids/内存限制。
- 记录 docker.sock 挂载点与访问日志；确认只有 gateway/server 挂载，考生容器无 socket。

**验证**：

- 脚本化命令被 bpftrace 记录，分析脚本能标记异常节奏。
- `export-mapping.sh` 能导出容器↔用户映射；`analyze.py --mapping` 能把日志中的 cgroup/容器 ID 还原成 `docker_name` + `username`，并按人输出汇总。
- 容器重置/重建后，历史日志仍能通过 mapping 快照对应到原用户。
- 伪造服务、路径注入、超大输出、fork bomb 被限制。
- 跨容器、公网、宿主机其他端口访问失败。
- 网关容器内 `exam` 用户不能直接 `docker`；`sudo -l` 只有网关一条；`SSH_ORIGINAL_COMMAND`/argv 被忽略。

### Phase 7：全流程彩排（1~2 天）

- 5~10 名测试者完整走：注册 → basic → 按需 advanced → 排行榜 → 管理端重置。
- 检查创建延迟、并发、判题稳定性、告警、备份。
- 固定镜像版本，预拉镜像，写 runbook。
- 彩排后冻结代码，只允许配置变更。

---

## 4. 目录结构

```text
linux-exam/
├── exam-gateway/                 # 新增：网关二进制（不含 PTY 代理）
│   ├── main.go
│   └── internal/{auth,api,attach,menu,session}/
├── exam-cli/                     # 改造：submit/info/show，删除 login
├── dashboard-server/             # 改造
│   ├── api/{gateway,user,admin,dashboard}/
│   ├── service/{judge,container,problem,cooldown,failguard}/
│   ├── dao/{model,query}/
│   └── deploy/sql/
├── dashboard-web/                # 排行榜 + /admin 管理页
├── images/
│   ├── gateway/{Dockerfile,sshd_config,sudoers,entrypoint.sh}
│   ├── basic/{Dockerfile,init.sh,rootfs/}
│   └── advanced/{Dockerfile,init.sh,supervisord.conf,generator/,services/}
├── challenge/                    # 只放宿主机，不 COPY 进镜像
│   ├── basic/<id>_<name>/{meta.yaml,verify.sh}
│   └── advanced/<id>_<name>/{meta.yaml,verify.sh}
├── deploy/
│   ├── docker-compose.yml        # mysql + server + web + gateway；无 Redis
│   └── nginx/
├── ops/
│   ├── reset-container.sh
│   ├── cleanup.sh
│   ├── healthcheck.sh
│   ├── backup.sh
│   └── audit/{execsnoop.bt,analyze.py,export-mapping.sh}
└── docs/{architecture.md,runbook.md,problem-authoring.md}
```

已删除：`exam-docker-helper/`、`exam-docker-admin.sock`、`ops/prewarm.sh`、`ops/pool-status.sh`、`deploy/sslh/`、Redis 配置。

---

## 5. 核心代码改动清单

| 模块 | 改动 |
|---|---|
| `dashboard-server/comm/code.go` | 修 30002 冲突；新增 30003~30014 |
| `dashboard-server/comm/config.go` | Judge/Gateway/Container/Contest 配置；删除 Redis |
| `dashboard-server/register/boot.go` | 加载 meta.yaml、settings；初始化 Docker client、内存限流 |
| `dashboard-server/register/route.go` | gateway/user/admin/dashboard 路由 |
| `dashboard-server/register/cron.go` | 清理 creating/resetting 残留、健康检查、告警 |
| `dashboard-server/api/user/verify.go` | token + problem_id；触发 docker.sock 判题 |
| `dashboard-server/api/user/info.go` | 多容器、tier、解锁状态 |
| `dashboard-server/api/dashboard/score.go` | 合并 basic/advanced |
| `dashboard-server/api/gateway/*` | register/login/ensure-container/containers/session |
| `dashboard-server/api/admin/*` | settings/containers/participants/users/stats |
| `dashboard-server/service/judge/*` | Docker exec 判题、超时、截断、并发 |
| `dashboard-server/service/container/*` | 按需创建、启动、停止、重置、docker update |
| `dashboard-server/service/problem/*` | meta.yaml 加载/校验 |
| `dashboard-server/service/cooldown/*` | Go 内存冷却 |
| `dashboard-server/service/failguard/*` | Go 内存登录失败计数 |
| `dashboard-server/dao/model|query` | 重新生成 |
| `exam-cli/cmd/login.go` | 删除 |
| `exam-cli/cmd/submit.go` | 新协议 |
| `exam-cli/cmd/show.go` | 新增题面 |
| `exam-cli/conf/config.go` | token/api URL；修冗余分支 |
| `exam-gateway/*` | 新增网关二进制；`syscall.Exec` docker exec -it；无 helper/PTY 代理 |
| `images/gateway/*` | 新增网关容器：sshd + sudo + docker CLI + sshd_config + sudoers |
| `images/basic/*` | 新增极简镜像 |
| `images/advanced/*` | 新增排障镜像（无 app/secret） |
| `challenge/*` | 新题目 + meta.yaml |
| `dashboard-web/*` | 分层排行榜 + /admin |
| `deploy/docker-compose.yml` | mysql + server + web + gateway；gateway/server 挂 docker.sock |
| `ops/*` | reset/cleanup/healthcheck/backup/audit；audit 含 mapping 导出与按人分析；无 prewarm |

---

## 6. 验证清单（汇总）

### 功能

- [ ] 新用户注册、自定义口令、登录、失败锁定、管理端解锁/重置口令。
- [ ] 首次 basic 登录按需创建容器；第二次登录复用。
- [ ] basic 全通关后 advanced 按需创建；未通关拒绝。
- [ ] 提交正确/错误/重复/冷却/超时/tier 不匹配/token 错误。
- [ ] 排行榜合并分数、最后提交排序。
- [ ] 管理端动态修改 CPU/内存/pids/上限，新容器生效；`apply_running` 旧容器生效。
- [ ] 重置容器保持用户绑定。
- [ ] 清理所有容器。

### 安全

- [ ] 非 TTY、`ssh -L`、`sftp`、agent forwarding、tunnel 全部拒绝。
- [ ] `SSH_ORIGINAL_COMMAND` 被忽略。
- [ ] 网关容器内 `exam` 用户直接执行 `docker` → 无权限；`sudo -l` 只有 `/usr/local/bin/exam-gateway`。
- [ ] 网关容器内 `docker exec -it` 的 PTY、窗口 resize、退出行为正常。
- [ ] gateway/server 容器有 docker.sock；考生容器内确认没有 `/var/run/docker.sock`。
- [ ] 容器无法访问公网、无法互访、无法访问宿主机其他端口。
- [ ] 判题脚本不被 `.bashrc`/`PATH` 注入。
- [ ] 管理接口仅内网 + token。
- [ ] 容器 cap-drop / pids / 内存限制生效。

### 审计

- [ ] 宿主机 `bpftrace` 可运行，`tracepoint:syscalls:sys_enter_execve` 能抓到 PID/cgroup/argv。
- [ ] `export-mapping.sh` 能导出 `container_id / docker_name / user_id / username` 映射。
- [ ] `analyze.py --mapping` 能把日志中的 cgroup/容器 ID 还原成 `docker_name` + `username`，并按人输出异常汇总。
- [ ] 容器重置/重建后，历史日志仍能映射到原用户。

### 稳定性

- [ ] `docker restart` 后容器健康。
- [ ] 50 并发登录/创建压测，Docker daemon 不崩，创建排队可控。
- [ ] server 重启后内存限流清零，功能正常（预期）。
- [ ] 判题超时不会留下僵尸进程。
- [ ] 数据库备份/恢复可用。

---

## 7. 风险与待定项

### 风险

1. **按需创建的开场压力**：50 人同时首次登录会触发 50 次 `docker run`。需要全局创建并发限制（如 5）+ 队列 + 友好“创建中”提示；镜像必须预拉。
2. **docker.sock = 宿主机 root**：gateway 容器和 server 容器都挂载 socket，任一容器被逃逸/RCE 都等于宿主机 root。这是本方案明确接受的取舍。缓解：网关镜像最小化、ForceCommand 固定、单条 sudoers、忽略 argv、考生容器无 socket、API 仅内网 + token。
3. **Compose 网络可达性**：`exam-net` 的 `internal + icc=false` 与宿主机发布端口组合需要 Phase 0 实测；不通则 server 改 `network_mode: host` 监听 `10.42.0.1:8888`。
4. **网关 PTY**：用 `syscall.Exec` 把进程替换成 `docker exec -it`，避免自己转发 PTY/resize；代价是退出容器即结束 SSH 会话，需要重连切换容器。
5. **内存限流单实例**：server 重启后冷却/锁定清零；不支持多实例。50 人单机可接受，需在 runbook 注明。
6. **无 secret 防伪造**：高级题可以被学生用假服务骗过；这是已接受的取舍。
7. **自定义口令强度**：选手可能设置弱口令；服务端至少做 6 位长度 + 失败锁定，管理端可重置。
8. **判题脚本注入**：学生控制容器文件，verify 必须绝对路径、干净环境、不 source 学生文件。
9. **bpftrace 环境不兼容**：内核版本、tracefs、头文件或权限可能导致 `sys_enter_execve` 抓不到。Phase 0 必须验证；不行则改用 `execsnoop-bpfcc`、auditd 或 Docker events + 容器内 shell 审计。
10. **审计映射丢失**：容器清理/重建后 cgroup ID 可能无法对人。清理前必须 `export-mapping.sh`，并保留 `container` 历史行或 mapping 快照。

### 待定（不阻塞开工）

1. 口令最小长度：建议 6；是否允许 4 位由你们定。
2. advanced 题目是否需要 root 操作；决定是否加 sudo 白名单。
3. Compose 网络最终用“宿主机发布端口”还是 server `network_mode: host`；Phase 0 实测决定。
4. gateway 镜像基础（Debian slim / Ubuntu minimal）和 docker CLI 安装方式（静态包 / 包管理器）。
5. 是否给 gateway 容器加 `--read-only`、`cap-drop`、`no-new-privileges`；需实测 sshd/sudo 兼容性。
6. 管理页是放在 dashboard-web 的 `/admin`，还是单独部署；建议放同一 Vue 应用。
7. 宿主机规格和默认 `max_total/max_basic/max_advanced/cpus/memory`；需要实际机器数据。
8. 审计脚本是否本次上线；技术脚本会保留。
9. bpftrace 不可用时的替代方案（`execsnoop-bpfcc` / auditd / Docker events）；Phase 0 实测后决定。
10. mapping 导出格式（CSV 文件 / 直接查库）；建议两者都支持，CSV 用于赛后离线复核。

---

## 8. 下一步

1. 你确认本 Plan 后，进入 Phase 0。
2. 先做 Phase 0 五个 PoC：
   - compose 网络：`internal + icc=false` 下考生访问 API；
   - gateway 容器：sshd + ForceCommand sudo + `docker exec -it` PTY/resize；
   - 按需创建耗时与 50 并发压力；
   - gateway/server 挂 docker.sock、考生容器无 socket；
   - 宿主机 bpftrace + `tracepoint:syscalls:sys_enter_execve` 可用性（内核/头文件/权限），不支持则 Phase 0 确定替代方案。
3. PoC 通过后进入 Phase 1：Schema + 配置 + 内存限流。
4. 每个 Phase 结束按第 6 节清单验收，再进入下一阶段。

---

## 9. 实施进度（2026-11-26）

已完成并提交的模块：

1. **数据模型与后端骨架**
   - 新 Schema：`user/container/submission/setting`；
   - 删除旧 `user.container_id` 与 `container_id + question_id` 唯一键；
   - 新增 `uk_user_tier (user_id, tier)`；
   - Go 内存提交冷却与登录失败计数，无 Redis；
   - 新增 `meta.yaml` 题目注册表、错误码、题目层级校验。
2. **判题与 CLI**
   - `docker exec` 宿主机判题，双层超时、干净环境、输出截断、并发限制；
   - `exam-cli` 改为 `submit <problem_id>` / `info` / `show`，不再提交答案或 flag。
3. **网关与部署骨架**
   - 独立 `exam-gateway` 容器，内置 sshd；
   - `ForceCommand sudo exam-gateway`，单条 sudoers；
   - 网关二进制校验 TTY、忽略 `SSH_ORIGINAL_COMMAND`，`syscall.Exec` 直接进入 `docker exec -it`；
   - Compose：MySQL + server + web + gateway；
   - basic / advanced / gateway / server / web 镜像。
4. **按需容器与动态配置**
   - 首次 basic / 解锁 advanced 时 `docker run`；
   - `uk_user_tier` + per-user mutex + 创建 semaphore；
   - 管理接口动态更新 CPU/内存/pids/上限，并可 `docker update` 运行中容器。
5. **题目**
   - basic：签到、文件权限、启动 HTTP 服务；
   - advanced：Nginx 上游、端口冲突、配置/权限、日志 502 四个递进 Checkpoint；
   - 上一关通过后调用 `/opt/exam/stages/<next>.sh` 布置下一关。
6. **Material 3 前端**
   - 分层排行榜、基础通关标记、自动轮询；
   - `/admin` 管理页：环境规格、上限、容器重置/启停、参赛进度。
7. **审计与运维**
   - `export-mapping.sh`、`analyze.py --mapping` 按人复核；
   - 安全的 `check-bpftrace.sh`；
   - backup/healthcheck/cleanup/reset 脚本。

### 实际验证结果

- `dashboard-server`：`go test -race ./...` 通过。
- `exam-gateway`、`exam-cli`：`go test ./...`、`go vet ./...`、`go build` 通过。
- `dashboard-web`：`npm run build` 通过。
- Compose 全栈：MySQL healthy、server healthy、gateway 2222、web 8080。
- SSH 非 TTY 拒绝；`SSH_ORIGINAL_COMMAND` 忽略；网关内 `exam` 无 docker 权限，`sudo -l` 仅网关一条。
- 注册 → 按需 basic → `exam-cli info` → `exam-cli submit` → 排行榜更新通过。
- basic 全通关 → 高阶菜单 → 按需 advanced → 管理端重置通过。
- 高级四个 Checkpoint 在本地联调中完整走通。
- 考生容器无 docker.sock、不能访问公网、不能访问其他考生容器。

### Phase 0 网络结论

在 `exam-net` 使用 `internal: true` + `enable_icc=false`、server 发布端口到 `10.42.0.1:8888` 时，考生容器访问该 DNAT 端口会超时。已按 PLAN 方案 B 落地：

- `dashboard-server` 使用 `network_mode: host`，监听 `10.42.0.1:8888`；
- gateway/web 同时加入 `exam-net`，可访问宿主 bridge IP；
- 考生容器通过 `host.docker.internal:8888` 访问；
- MySQL 只绑定 `127.0.0.1:3306`。

### bpftrace 结论

当前开发环境仍看不到 `bpftrace`，且 `sudo` 需要密码，未直接挂载探针。已提供 `ops/audit/check-bpftrace.sh`，请在比赛宿主机用 root 执行：

```bash
sudo bash ops/audit/check-bpftrace.sh
```

脚本只列 tracepoint 并挂一个 10 秒内自动退出的 `sys_enter_execve` 探针，不修改内核参数、不加载 kprobe、不常驻。
