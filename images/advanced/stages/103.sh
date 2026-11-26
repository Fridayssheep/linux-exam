#!/bin/bash
set -e
chown exam:exam /opt/exam/services/app.conf /opt/exam/services/README.txt
chmod 0666 /opt/exam/services/app.conf
chmod 0600 /opt/exam/services/README.txt
supervisorctl restart backend >/dev/null
exit 0