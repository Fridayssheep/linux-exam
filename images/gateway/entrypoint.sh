#!/bin/bash
set -euo pipefail

: "${SSH_PASSWORD:?SSH_PASSWORD is required}"
: "${GATEWAY_SECRET:?GATEWAY_SECRET is required}"
: "${EXAM_API_URL:?EXAM_API_URL is required}"
echo "exam:${SSH_PASSWORD}" | chpasswd
printf 'EXAM_API_URL=%s\nGATEWAY_SECRET=%s\n' "$EXAM_API_URL" "$GATEWAY_SECRET" > /etc/exam/config
chown root:root /etc/exam/config
chmod 0600 /etc/exam/config
ssh-keygen -A
exec /usr/sbin/sshd -D -e