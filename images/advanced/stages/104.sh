#!/bin/bash
set -e
supervisorctl stop backend >/dev/null
printf '%s backend stopped: listen 8081 unreachable\n' "$(date -Is)" >> /var/log/exam/nginx-error.log
exit 0