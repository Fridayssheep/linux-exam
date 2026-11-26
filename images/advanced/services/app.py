#!/usr/bin/env python3
import json
import os
from http.server import BaseHTTPRequestHandler, ThreadingHTTPServer

CONFIG = '/opt/exam/services/app.conf'


def read_config():
    data = {'port': 8081, 'service': 'orders', 'status': 'ok'}
    if os.path.exists(CONFIG):
        with open(CONFIG, encoding='utf-8') as f:
            data.update(json.load(f))
    return data


class Handler(BaseHTTPRequestHandler):
    def do_GET(self):
        config = read_config()
        if self.path == '/api/health':
            self.respond(200, {'service': config['service'], 'status': config['status']})
        elif self.path == '/api/orders':
            self.respond(200, {'orders': [{'id': 1001, 'item': 'linux-book'}]})
        else:
            self.respond(404, {'error': 'not found'})

    def respond(self, status, data):
        body = json.dumps(data).encode()
        self.send_response(status)
        self.send_header('Content-Type', 'application/json')
        self.send_header('Content-Length', str(len(body)))
        self.end_headers()
        self.wfile.write(body)

    def log_message(self, fmt, *args):
        print(fmt % args, flush=True)


if __name__ == '__main__':
    port = int(read_config()['port'])
    ThreadingHTTPServer(('0.0.0.0', port), Handler).serve_forever()