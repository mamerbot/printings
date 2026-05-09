#!/usr/bin/env python3
import argparse
import json
from http.server import BaseHTTPRequestHandler, ThreadingHTTPServer
from urllib.parse import parse_qs, urlparse


ACTIONS = [
    {"id": "1", "ref": "core.local", "pack": "core", "description": "Run a local shell command"},
    {"id": "2", "ref": "core.noop", "pack": "core", "description": "No-op action"},
]
EXECUTIONS = [
    {"id": "e1", "action": "core.local", "status": "succeeded", "start_timestamp": "2026-05-08T21:20:00Z"},
    {"id": "e2", "action": "core.noop", "status": "running", "start_timestamp": "2026-05-08T21:21:00Z"},
]
PACKS = [
    {"id": "p1", "name": "core", "version": "3.8.0", "description": "Core StackStorm actions"},
    {"id": "p2", "name": "chatops", "version": "1.0.0", "description": "ChatOps integration"},
]


class Handler(BaseHTTPRequestHandler):
    def _write(self, code, payload):
        body = json.dumps(payload).encode()
        self.send_response(code)
        self.send_header("Content-Type", "application/json")
        self.send_header("Content-Length", str(len(body)))
        self.end_headers()
        self.wfile.write(body)

    def _authorized(self):
        return bool(self.headers.get("St2-Api-Key") or self.headers.get("X-Auth-Token"))

    def do_GET(self):
        if not self._authorized():
            return self._write(401, {"faultstring": "missing auth"})
        parsed = urlparse(self.path)
        qs = parse_qs(parsed.query)
        if parsed.path == "/api/v1/actions":
            items = ACTIONS
            if "pack" in qs:
                items = [x for x in items if x["pack"] == qs["pack"][0]]
            if "ref" in qs:
                items = [x for x in items if x["ref"] == qs["ref"][0]]
            return self._write(200, items)
        if parsed.path == "/api/v1/executions":
            items = EXECUTIONS
            if "status" in qs:
                items = [x for x in items if x["status"] == qs["status"][0]]
            if "action" in qs:
                items = [x for x in items if x["action"] == qs["action"][0]]
            return self._write(200, items)
        if parsed.path == "/api/v1/packs":
            items = PACKS
            if "name" in qs:
                items = [x for x in items if x["name"] == qs["name"][0]]
            return self._write(200, items)
        self._write(404, {"faultstring": f"unknown path {parsed.path}"})

    def do_POST(self):
        if not self._authorized():
            return self._write(401, {"faultstring": "missing auth"})
        length = int(self.headers.get("Content-Length", "0"))
        raw = self.rfile.read(length) if length else b"{}"
        payload = json.loads(raw.decode())
        if self.path == "/api/v1/executions":
            result = {
                "id": "e-new",
                "action": payload.get("action"),
                "status": "requested",
                "parameters": payload.get("parameters", {}),
            }
            return self._write(201, result)
        self._write(404, {"faultstring": f"unknown path {self.path}"})

    def log_message(self, format, *args):
        return


def main():
    parser = argparse.ArgumentParser()
    parser.add_argument("--port", type=int, default=19101)
    parser.add_argument("--once", action="store_true", help="Serve until interrupted; accepted for documentation compatibility")
    args = parser.parse_args()
    server = ThreadingHTTPServer(("127.0.0.1", args.port), Handler)
    print(f"mock StackStorm API listening on 127.0.0.1:{args.port}", flush=True)
    server.serve_forever()


if __name__ == "__main__":
    main()