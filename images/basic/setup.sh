#!/bin/bash
set -euo pipefail
mkdir -p /home/exam/task/data /home/exam/task/www
cat > /home/exam/task/run.sh <<'EOF'
#!/bin/bash
printf 'permission repaired\n'
EOF
printf 'private\n' > /home/exam/task/data/secret.txt
chown -R exam:exam /home/exam/task
chmod 0644 /home/exam/task/run.sh
chmod 0600 /home/exam/task/data/secret.txt
chmod 0755 /home/exam/task /home/exam/task/data /home/exam/task/www