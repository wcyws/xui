"""Connect to the current user's existing Codex daemon. Never launch one."""
import json
import socket
import subprocess
import uuid

import websocket


class Rejected(RuntimeError):
    pass


class RPC:
    def __enter__(self):
        daemon = json.loads(subprocess.check_output(
            ["codex", "app-server", "daemon", "version"], text=True))
        if daemon["status"] != "running":
            raise RuntimeError("Current user's App Server is not running")
        sock = socket.socket(socket.AF_UNIX, socket.SOCK_STREAM)
        sock.settimeout(30)
        try:
            sock.connect(daemon["socketPath"])
            self.ws = websocket.create_connection("ws://localhost/", socket=sock, timeout=30)
        except Exception:
            sock.close()
            raise
        try:
            self.call("initialize", {
                "clientInfo": {"name": "role_mailbox", "version": "0.1.0"},
                "capabilities": {"experimentalApi": True},
            })
            self.ws.send(json.dumps({"method": "initialized", "params": {}}))
        except Exception:
            self.ws.close()
            raise
        return self

    def __exit__(self, *_):
        self.ws.close()

    def call(self, method, params):
        request_id = "mailbox-" + uuid.uuid4().hex
        self.ws.send(json.dumps({"id": request_id, "method": method, "params": params}))
        while True:
            raw = self.ws.recv()
            if not raw:
                raise ConnectionError("App Server disconnected; request outcome may be unknown")
            message = json.loads(raw)
            if "method" in message:
                if "id" in message:
                    raise RuntimeError("App Server requested " + message["method"]
                                       + "; handle in original client; no approval was sent")
                # Do not store or forward chat/tool/reasoning notifications.
                continue
            if message.get("id") == request_id:
                if "error" in message:
                    raise Rejected(json.dumps(message["error"], ensure_ascii=False))
                return message["result"]


def snapshot(rpc, thread_id):
    thread = rpc.call("thread/read", {"threadId": thread_id, "includeTurns": False})["thread"]
    turns = rpc.call("thread/turns/list", {
        "threadId": thread_id, "limit": 1, "sortDirection": "desc", "itemsView": "notLoaded",
    })["data"]
    turn = turns[0] if turns else None
    return {
        "thread_id": thread["id"], "cwd": thread["cwd"],
        "runtime": thread["status"], "model": thread.get("model"),
        "effort": thread.get("reasoningEffort"),
        "turn": ({k: turn.get(k) for k in ("id", "status", "error")} if turn else None),
    }


def require_unarchived(rpc, thread_id, cwd):
    cursor = None
    while True:
        page = rpc.call("thread/list", {"cwd": cwd, "archived": False, "limit": 100,
                                       "cursor": cursor, "sourceKinds": ["appServer", "cli", "vscode", "exec"]})
        if any(t["id"] == thread_id for t in page["data"]):
            return
        cursor = page.get("nextCursor")
        if not cursor:
            raise ValueError("Thread is not listed as unarchived; no resume or instruction sent")
