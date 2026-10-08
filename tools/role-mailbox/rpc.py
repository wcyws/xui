"""Connect to existing Codex daemons; keep each thread on its original service."""
from contextlib import ExitStack
import json
import socket
import subprocess
import sys
import time
import uuid

import websocket


class Rejected(RuntimeError):
    pass


class RPC:
    def __init__(self, socket_path=None):
        self.socket_path = socket_path
        self.deadline = None

    def remaining(self):
        remaining = 30 if self.deadline is None else min(30, self.deadline - time.monotonic())
        if remaining <= 0:
            raise TimeoutError('App Server observation deadline exceeded')
        return remaining

    def __enter__(self):
        if self.socket_path is None:
            daemon = json.loads(subprocess.check_output(
                ["codex", "app-server", "daemon", "version"], text=True, timeout=self.remaining()))
            if daemon["status"] != "running":
                raise RuntimeError("Current user's App Server is not running")
            self.socket_path = daemon["socketPath"]
        sock = connect_socket(self.socket_path, self.remaining())
        try:
            self.ws = websocket.create_connection("ws://localhost/", socket=sock, timeout=self.remaining())
        except Exception as error:
            sock.close()
            if isinstance(error, websocket.WebSocketException):
                raise ConnectionError(str(error)) from error
            raise
        try:
            self.call("initialize", {
                "clientInfo": {"name": "role_mailbox", "version": "0.1.0"},
                "capabilities": {"experimentalApi": True},
            })
            self.ws.send(json.dumps({"method": "initialized", "params": {}}))
        except Exception as error:
            self.ws.close()
            if isinstance(error, websocket.WebSocketException):
                raise ConnectionError(str(error)) from error
            raise
        return self

    def __exit__(self, *_):
        self.ws.close()

    def for_thread(self, _):
        return self

    def call(self, method, params):
        try:
            request_id = "mailbox-" + uuid.uuid4().hex
            budget = self.remaining()
            deadline = time.monotonic() + budget
            self.ws.settimeout(budget)
            self.ws.send(json.dumps({"id": request_id, "method": method, "params": params}))
            while True:
                remaining = deadline - time.monotonic()
                if remaining <= 0:
                    raise TimeoutError("App Server response deadline exceeded; request outcome may be unknown")
                self.ws.settimeout(remaining)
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
        except websocket.WebSocketException as error:
            raise ConnectionError('App Server transport failed; request outcome may be unknown: ' + str(error)) from error


def connect_socket(path, timeout=30):
    sock = socket.socket(socket.AF_UNIX, socket.SOCK_STREAM)
    sock.settimeout(timeout)
    try:
        sock.connect(path)
        return sock
    except PermissionError:
        sock.close()
        # Cross-user socket access uses existing sudo rights, not another user's
        # HOME/config/auth. The helper only opens a socket and returns its fd.
        receiver, sender = socket.socketpair()
        with receiver, sender:
            result = subprocess.run(
                ['sudo', '-n', '--', sys.executable, __file__, '--connect-socket', path],
                stdout=sender, stderr=subprocess.PIPE, text=True, timeout=timeout)
            if result.returncode:
                raise RuntimeError('Cannot open registered App Server socket: ' + result.stderr.strip())
            _, fds, _, _ = socket.recv_fds(receiver, 1, 1)
        sock = socket.socket(fileno=fds[0])
        sock.settimeout(timeout)
        return sock
    except Exception:
        sock.close()
        raise


class RoutedRPC:
    """One local creation connection; thread operations follow persisted endpoints."""
    def __init__(self, runtime_for, factory=RPC, deadline=None):
        self.runtime_for, self.factory = runtime_for, factory
        self.deadline = deadline
        self.stack = ExitStack()
        self.connections = {}

    def __enter__(self):
        return self

    def __exit__(self, *args):
        return self.stack.__exit__(*args)

    def connection(self, endpoint):
        if endpoint not in self.connections:
            connection = self.factory(endpoint)
            connection.deadline = self.deadline
            self.connections[endpoint] = self.stack.enter_context(connection)
            self.connections[self.connections[endpoint].socket_path] = self.connections[endpoint]
        return self.connections[endpoint]

    @property
    def socket_path(self):
        return self.connection(None).socket_path

    def for_thread(self, thread_id):
        return self.connection(self.runtime_for(thread_id))

    def call(self, method, params):
        connection = self.for_thread(params['threadId']) if 'threadId' in params else self.connection(None)
        return connection.call(method, params)


def snapshot(rpc, thread_id):
    thread = rpc.call("thread/read", {"threadId": thread_id, "includeTurns": False})["thread"]
    turns = rpc.call("thread/turns/list", {
        "threadId": thread_id, "limit": 1, "sortDirection": "desc", "itemsView": "notLoaded",
    })["data"]
    turn = turns[0] if turns else None
    return {
        "thread_id": thread["id"], "cwd": thread["cwd"],
        "socket_path": rpc.for_thread(thread_id).socket_path,
        "runtime": thread["status"], "model": thread.get("model"),
        "effort": thread.get("reasoningEffort"),
        "turn": ({k: turn.get(k) for k in ("id", "status", "error")} if turn else None),
    }


def require_inactive(rpc, thread_id, action):
    info = snapshot(rpc, thread_id)
    if info['runtime']['type'] == 'active' or (info['turn'] or {}).get('status') == 'inProgress':
        raise ValueError('Wait for the original turn to end before ' + action)
    return info


def require_unarchived(rpc, thread_id, cwd):
    rpc = rpc.for_thread(thread_id)
    cursor = None
    while True:
        page = rpc.call("thread/list", {"cwd": cwd, "archived": False, "limit": 100,
                                       "cursor": cursor, "sourceKinds": ["appServer", "cli", "vscode", "exec"]})
        if any(t["id"] == thread_id for t in page["data"]):
            return
        cursor = page.get("nextCursor")
        if not cursor:
            raise ValueError("Thread is not listed as unarchived; no resume or instruction sent")


if __name__ == '__main__':
    if len(sys.argv) != 3 or sys.argv[1] != '--connect-socket':
        raise SystemExit('usage: rpc.py --connect-socket PATH')
    with socket.socket(socket.AF_UNIX) as target, socket.socket(fileno=1) as output:
        target.settimeout(30)
        target.connect(sys.argv[2])
        socket.send_fds(output, [b'1'], [target.fileno()])
