#!/usr/bin/env bash
# 安全验证 bpftrace + sys_enter_execve：只列 tracepoint，并挂一个一次性探针。
# 不会修改内核参数、不会加载 kprobe、不会常驻。需要 root。
set -euo pipefail

if [ "$(id -u)" != 0 ]; then
  echo "请用 root 运行：sudo bash ops/audit/check-bpftrace.sh" >&2
  exit 1
fi
if ! command -v bpftrace >/dev/null 2>&1; then
  echo "bpftrace 未安装或不在 PATH 中" >&2
  exit 1
fi

echo "kernel: $(uname -r)"
bpftrace --version
TRACE=/sys/kernel/tracing/events/syscalls/sys_enter_execve
[ -d "$TRACE" ] || TRACE=/sys/kernel/debug/tracing/events/syscalls/sys_enter_execve
[ -d "$TRACE" ] || { echo "找不到 sys_enter_execve tracepoint（tracefs 未挂载或内核不支持）" >&2; exit 1; }
echo "tracepoint: $TRACE"
echo "--- 列出 tracepoint ---"
bpftrace -l 'tracepoint:syscalls:sys_enter_execve'

echo "--- 一次性探针（抓到一条 execve 立即退出）---"
set +e
timeout 10 bpftrace -q -e '
tracepoint:syscalls:sys_enter_execve
{
  printf("pid=%d cgroup=%llu comm=%s exe=%s\n", pid, cgroup, comm, str(args->filename));
  exit();
}' -c /bin/true
rc=$?
set -e

if [ "$rc" -ne 0 ]; then
  echo "带 cgroup 的探针失败，重试不含 cgroup 字段……" >&2
  timeout 10 bpftrace -q -e '
tracepoint:syscalls:sys_enter_execve
{
  printf("pid=%d comm=%s exe=%s\n", pid, comm, str(args->filename));
  exit();
}' -c /bin/true
fi

echo "验证完成。若两条探针都失败，改用 execsnoop-bpfcc、auditd 或 Docker events。"