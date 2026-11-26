#!/bin/bash
set -euo pipefail

: "${CONTAINER_ID:?CONTAINER_ID is required}"
: "${CONTAINER_TOKEN:?CONTAINER_TOKEN is required}"
: "${EXAM_API_URL:?EXAM_API_URL is required}"
printf '%s\n' "$CONTAINER_ID" > /etc/container_id
printf '%s\n' "$CONTAINER_TOKEN" > /etc/exam/token
printf '%s\n' "$EXAM_API_URL" > /etc/exam/api_url
chown -R root:exam /etc/exam
chmod 0750 /etc/exam
chmod 0640 /etc/exam/token /etc/exam/api_url
printf 'EXAM_API_URL=%s\nEXAM_TOKEN=%s\n' "$EXAM_API_URL" "$CONTAINER_TOKEN" > /etc/profile.d/exam.sh
chmod 0644 /etc/profile.d/exam.sh
mkdir -p /var/log/exam /var/lib/exam /run
if [ ! -f /var/lib/exam/.generated ]; then
    python3 /opt/exam/generator.py
    touch /var/lib/exam/.generated
fi
touch /etc/.ready
exec /usr/bin/supervisord -c /etc/supervisor/supervisord.conf