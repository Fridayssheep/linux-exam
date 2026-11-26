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

完整设计见 [PLAN.md](./PLAN.md)。

## 本地部署

1. 构建考生镜像（镜像构建时从源码编译 CLI，无需本机 Go）：

```bash
docker build -f images/basic/Dockerfile -t linux-exam-basic:latest .
docker build -f images/advanced/Dockerfile -t linux-exam-advanced:latest .
```

2. 设置部署配置：

```bash
cp deploy/.env.example deploy/.env
# 修改 .env 中 SSH_PASSWORD、GATEWAY_SECRET、MySQL 密码
# 同步修改 deploy/server-config.yaml 的 gateway.secret、admin.token、db.password
```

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
- 健康检查：`curl http://127.0.0.1:8888/api/health`。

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

清理和备份前会导出容器↔用户映射。`ops/audit/analyze.py --mapping <mapping.csv> <execve.log>` 可以按选手复核命令节奏。bpftrace 审计需要宿主机 root、bpftrace 和可用的 tracefs；部署前须先验证环境。

## 安全边界

docker socket 等价于宿主机 root。本方案为降低复杂度，明确让 gateway/server 两个受控容器挂载 socket；网关内考生 SSH 用户不属于 docker 组，只能 sudo 执行固定网关二进制。考生容器无 socket、不能互访、不能访问公网。上线前仍需完成真实 SSH 转发/sftp/TTY 测试和宿主机防火墙配置。