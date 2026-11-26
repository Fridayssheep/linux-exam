# Linux Exam

面向校园 Linux 实操赛的双层级考试系统：公网只开放一个 SSH 端口，账号贯穿 basic / advanced 容器，宿主机侧判题，排行榜与管理端仅内网访问。

## 架构

- `exam-gateway/`：交互式 SSH 网关。首次登录注册并设置口令，按需创建容器，随后直接通过 `docker exec -it` 进入终端。
- `dashboard-server/`：账号、容器生命周期、宿主机判题、动态资源限制、排行榜与管理 API。无 Redis，冷却与登录锁定使用单实例内存。
- `exam-cli/`：容器内的 `info`、`show`、`submit` 命令；考生不提交 flag。
- `images/`：SSH 网关、basic、advanced 三种镜像。考生容器不运行 sshd、不包含判题脚本、不挂 docker socket。
- `challenge/`：宿主机题目 `meta.yaml` 和 `verify.sh`，通过只读卷提供给服务端。
- `deploy/`：MySQL + 后端 + Web + 网关的完整 Compose。
- `ops/`：备份、重置、清理、健康检查与审计脚本。

完整设计与决策见 [PLAN.md](./PLAN.md)。

## 本地部署

1. 构建考生镜像（镜像构建时从源码编译 CLI，无需本机 Go）：

```bash
docker build -f images/basic/Dockerfile -t linux-exam-basic:latest .
docker build -f images/advanced/Dockerfile -t linux-exam-advanced:latest .
```

2. 设置部署配置：

```bash
cp deploy/.env.example deploy/.env
# 必须修改 deploy/.env 中 SSH_PASSWORD、GATEWAY_SECRET、MySQL 密码
# 同时修改 deploy/server-config.yaml 的 gateway.secret、admin.token、db 密码
```

`deploy/.env.example` 与 `deploy/server-config.yaml` 的默认值只用于本地联调，不能直接用于公网比赛。

3. 启动整套服务：

```bash
docker compose -f deploy/docker-compose.yml --env-file deploy/.env up -d --build
```

4. 选手从公网唯一端口进入：

```bash
ssh -p 2222 exam@<比赛服务器>
```

首次登录先输入 SSH 共享密码，再设置比赛账号口令。基础全部通关后重新 SSH 登录，可以选择高阶环境。

5. 内网访问：

- 排行榜：`http://127.0.0.1:8080/`（大屏可按需将端口绑定改为内网 IP）。
- 管理端：`http://127.0.0.1:8080/admin`，使用 `server-config.yaml` 的 `biz.admin.token`。
- 健康检查：`curl http://10.42.0.1:8888/api/health` 或 `curl http://127.0.0.1:8080/api/health`。

> 当前 Compose 采用 PLAN 的方案 B：`dashboard-server` 使用 `network_mode: host`，监听 `10.42.0.1:8888`。原因是 `exam-net` 的 `internal + icc=false` 与“容器端口发布”组合下，考生容器访问宿主 bridge 上的 DNAT 端口会超时。局域网/公网防火墙必须只放行 SSH 端口，并拒绝访问 `10.42.0.1:8888`，避免管理 API 暴露。

## 题目

每题一个目录，包含 `meta.yaml` 与 `verify.sh`。判题由服务端将脚本通过 stdin 传给 `docker exec`，以 root、干净环境运行；退出码 0 通过，非 0 的 stdout 作为排错提示。脚本有容器内 `timeout` 和服务端 context 两层超时，输出限制为 64KiB。

高级题成功判题后可以调用 `/opt/exam/stages/<next-id>.sh` 布置下一关，因此只支持按 Checkpoint 顺序推进。重置容器会恢复初始故障。

## 运维

```bash
ADMIN_TOKEN=<admin-token> bash ops/reset-container.sh <容器数据库ID>
bash ops/backup.sh
bash ops/healthcheck.sh
bash ops/cleanup.sh
```

清理和备份前会导出容器↔用户映射。`ops/audit/analyze.py --mapping <mapping.csv> <execve.log>` 可以按选手复核命令节奏。bpftrace 审计需要宿主机 root、bpftrace 和可用的 tracefs；部署前先运行安全探针：

```bash
sudo bash ops/audit/check-bpftrace.sh
```

脚本只列 tracepoint 并挂一个 10 秒内自动退出的 `sys_enter_execve` 探针，不修改内核参数、不加载 kprobe、不常驻。

## 已验证

- `go test -race ./...`（dashboard-server）通过。
- `go test ./...`、`go vet ./...`（exam-gateway、exam-cli）通过。
- `npm run build`（dashboard-web，Vue + TypeScript）通过。
- `docker build`：basic / advanced / gateway / server / web 镜像均构建成功。
- Compose 全栈联调通过：MySQL healthy、server healthy、gateway 监听 2222、Web 监听 127.0.0.1:8080。
- SSH 非 TTY 被拒绝；`SSH_ORIGINAL_COMMAND` 被忽略；网关内 `exam` 用户不能直接执行 docker，`sudo -l` 只有网关一条。
- 新用户注册 → 按需创建 basic → `exam-cli info` → `exam-cli submit` → 排行榜更新。
- basic 全通关 → 重新登录出现高阶菜单 → 按需创建 advanced → 重置 advanced 成功。
- 高级题四个 Checkpoint 在本地联调中完整走通（101 Nginx、102 端口冲突、103 配置权限、104 日志 502）。
- 考生容器内无 `/var/run/docker.sock`；无法访问公网；无法访问另一台考生容器。

## 安全边界

docker socket 等价于宿主机 root。本方案为降低复杂度，明确让 gateway/server 两个受控容器挂载 socket；网关内考生 SSH 用户不属于 docker 组，只能 sudo 执行固定网关二进制。考生容器无 socket、不能互访、不能访问公网。上线前仍需完成真实 SSH 转发/sftp/TTY 测试和宿主机防火墙配置。