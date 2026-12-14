#!/usr/bin/env python3
# Test için llama-server taklidi: /health ve akışlı /v1/chat/completions.
import sys, json, http.server, socketserver
port = int(sys.argv[sys.argv.index('--port') + 1])

class H(http.server.BaseHTTPRequestHandler):
    def do_GET(self):
        self.send_response(200); self.send_header('Content-Type', 'application/json'); self.end_headers()
        self.wfile.write(b'{"status":"ok"}')
    def do_POST(self):
        n = int(self.headers.get('Content-Length', 0)); json.loads(self.rfile.read(n) or b'{}')
        self.send_response(200); self.send_header('Content-Type', 'text/event-stream'); self.end_headers()
        for w in ['Merhaba', ' dünya']:
            self.wfile.write(('data: ' + json.dumps({'choices': [{'delta': {'content': w}}]}) + '\n\n').encode())
        self.wfile.write(b'data: [DONE]\n\n')
    def log_message(self, *a): pass

socketserver.TCPServer.allow_reuse_address = True
socketserver.TCPServer(('127.0.0.1', port), H).serve_forever()
