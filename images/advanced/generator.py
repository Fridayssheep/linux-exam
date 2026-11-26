#!/usr/bin/env python3
"""布置高级题故障。脚本保留在 /opt/exam，重启时不会重复破坏修复结果。"""
import json
import os
from pathlib import Path

base = Path('/opt/exam/services')
(base / 'app.conf').write_text(json.dumps({'port': 8081, 'service': 'orders', 'status': 'ok'}) + '\n')
nginx = base / 'exam.conf'
nginx.write_text('''server {
    listen 8080;
    location /api/ {
        proxy_pass http://127.0.0.1:8082;
        proxy_http_version 1.1;
    }
    location / {
        return 404;
    }
}
''')
(base / 'nginx-main.conf').write_text('''user exam;
worker_processes auto;
pid /tmp/exam-nginx.pid;
error_log /var/log/exam/nginx-error.log;
events { worker_connections 256; }
http {
    include /etc/nginx/mime.types;
    default_type application/octet-stream;
    access_log /var/log/exam/nginx-access.log;
    client_body_temp_path /tmp/exam-client-body;
    proxy_temp_path /tmp/exam-proxy;
    fastcgi_temp_path /tmp/exam-fastcgi;
    uwsgi_temp_path /tmp/exam-uwsgi;
    scgi_temp_path /tmp/exam-scgi;
    include /opt/exam/services/exam.conf;
}
''')
# 预置排障资料，避免题目完全依赖在线文档。
(base / 'README.txt').write_text('''服务拓扑：nginx:8080 -> backend:8081
配置：/opt/exam/services/exam.conf 与 app.conf
进程管理：supervisorctl
日志：/var/log/exam/
''')
for path in [Path('/var/log/exam'), base]:
    os.chmod(path, 0o777)
for file in [nginx, base / 'app.conf', base / 'README.txt', base / 'nginx-main.conf']:
    os.chmod(file, 0o666)
# 初始故障为第 1 题。后续故障由上一题判题脚本通过 /opt/exam/stages/<id>.sh 布置。
print('advanced challenge generated')