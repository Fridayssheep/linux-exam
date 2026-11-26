#!/bin/bash
set -e
chmod 0666 /opt/exam/services/app.conf
chmod 0600 /opt/exam/services/README.txt
supervisorctl restart backend >/dev/null
exit 0