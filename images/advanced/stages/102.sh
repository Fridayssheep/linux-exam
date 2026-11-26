#!/bin/bash
set -e
# 从 supervisor 停掉后端，再以考生身份启动无关进程占用 8081。
supervisorctl stop backend >/dev/null 2>&1 || true
pkill -u exam -f 'python3 -m http.server 8081' 2>/dev/null || true
su -s /bin/bash exam -c 'python3 -m http.server 8081 --bind 0.0.0.0 >/var/log/exam/rogue.log 2>&1 &'
exit 0