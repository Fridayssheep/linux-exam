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
if [ ! -f /etc/.setup ]; then
    bash /opt/exam/setup.sh
    touch /etc/.setup
fi
touch /etc/.ready
exec sleep infinity