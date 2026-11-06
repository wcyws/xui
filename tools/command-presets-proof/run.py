#!/usr/bin/env python3
"""Normal Controller and Chromium proof with an optional assigned SSH target."""

import argparse
import base64
from contextlib import closing, contextmanager
import hashlib
import json
import os
from pathlib import Path
import re
import shlex
import socket
import sqlite3
import subprocess
import time
import urllib.error
from urllib.parse import quote
import urllib.request

COLLECTION = "/api/v1/system/command-presets"


def save(path, value):
    path.write_text(json.dumps(value, indent=2, ensure_ascii=False) + "\n")


@contextmanager
def controller(binary, root, base, index, env):
    # Same normal config/start/stop pattern as tools/pm13-custom-command/run.py.
    with (root / f"controller-{index}.log").open("w") as log:
        process = subprocess.Popen(
            [str(binary), "-config", str(root / "controller.json")],
            cwd=root, env=env, stdout=log, stderr=subprocess.STDOUT,
        )
        try:
            for _ in range(100):
                if process.poll() is not None:
                    raise RuntimeError("normal Controller exited")
                try:
                    with urllib.request.urlopen(base + "/api/v1/nodes", timeout=1) as response:
                        if response.status == 200:
                            break
                except OSError:
                    time.sleep(0.1)
            else:
                raise RuntimeError("normal Controller did not listen")
            yield process.pid
        finally:
            if process.poll() is None:
                process.terminate()
                try:
                    process.wait(timeout=15)
                except subprocess.TimeoutExpired:
                    process.kill()
                    process.wait()
                    raise
    if process.returncode != 0:
        raise RuntimeError(f"normal Controller exit status {process.returncode}")


def http(base, root, label, method, path, status, body=None, *, private=False):
    wire = None if body is None else json.dumps(body, ensure_ascii=False).encode()
    request = urllib.request.Request(
        base + path, data=wire, method=method,
        headers={} if wire is None else {"Content-Type": "application/json"},
    )
    try:
        response = urllib.request.urlopen(request, timeout=10)
    except urllib.error.HTTPError as error:
        response = error
    with response:
        evidence = {
            "method": method, "path": path, "request": None if private or wire is None else wire.decode(),
            "status": response.status, "headers": dict(response.headers), "response": response.read().decode(),
        }
    save(root / f"{label}-http.json", evidence)
    envelope = json.loads(evidence["response"])
    assert evidence["status"] == status and envelope["ok"] is True, evidence
    if path == COLLECTION:
        headers = {name.lower(): value for name, value in evidence["headers"].items()}
        assert headers["cache-control"] == "no-store" and headers["x-request-id"] == envelope["request_id"]
    return envelope["data"]


def read_db(root):
    path = root / "controller.db"
    db = sqlite3.connect(f"{path.as_uri()}?mode=ro", uri=True)
    db.row_factory = sqlite3.Row
    return closing(db)


def snapshot(root, label, expected, task_logs=None):
    with read_db(root) as db:
        rows = [dict(row) for row in db.execute(
            "SELECT id,name,command,created_at,updated_at,hex(name) AS name_hex,"
            "hex(command) AS command_hex FROM system_command_presets ORDER BY name,id"
        )]
        migrations = [dict(row) for row in db.execute("SELECT * FROM schema_migrations ORDER BY version")]
        counts = {table: db.execute(f"SELECT count(*) FROM {table}").fetchone()[0]
                  for table in ("tasks", "task_logs")}
        schema = db.execute("SELECT sql FROM sqlite_schema WHERE name='system_command_presets'").fetchone()[0]
    save(root / f"{label}-sqlite.json", {
        "presets": rows, "migrations": migrations, "counts": counts, "table_sql": schema,
    })
    expected_rows = [
        dict(row, name_hex=row["name"].encode().hex().upper(), command_hex=row["command"].encode().hex().upper())
        for row in sorted(expected, key=lambda row: (row["name"].encode(), row["id"].encode()))
    ]
    assert rows == expected_rows, (label, rows, expected_rows)
    wanted_counts = {"tasks": 0, "task_logs": 0} if task_logs is None else {"tasks": 1, "task_logs": task_logs}
    assert counts == wanted_counts, (label, counts)
    assert len(migrations) == 28 and (migrations[-1]["version"], migrations[-1]["name"]) == (
        3015, "create_system_command_presets",
    )
    return migrations


def browser(repo, root, base, stage, env):
    with (root / f"{stage}-browser.log").open("w") as log:
        subprocess.run(
            ["node", str(repo / "tools/command-presets-proof/browser.mjs"), str(root), base, stage],
            env=env, check=True, stdout=log, stderr=subprocess.STDOUT, timeout=90,
        )
    return json.loads((root / f"{stage}-dom.json").read_text())


class RemoteTarget:
    """Only an explicitly assigned, pinned target and one fresh effect directory."""

    def __init__(self, profile_path, expected):
        profile = json.loads(profile_path.read_text())
        self.host = profile["host"]
        self.port = profile["ssh_port"]
        self.username = profile["username"]
        self.identity = Path(profile["ssh_identity_file"])
        known_hosts = profile["known_hosts_file"]
        host = self.host if self.port == 22 else f"[{self.host}]:{self.port}"
        entries = subprocess.check_output(["ssh-keygen", "-F", host, "-f", known_hosts], text=True)
        self.pins = {
            fields[1]: "SHA256:" + base64.b64encode(hashlib.sha256(base64.b64decode(fields[2])).digest()).decode().rstrip("=")
            for line in entries.splitlines() if line and not line.startswith("#")
            for fields in [line.split()]
        }
        self.ssh = [
            "ssh", "-F", "/dev/null", "-o", f"UserKnownHostsFile={known_hosts}",
            "-o", "GlobalKnownHostsFile=/dev/null", "-o", "StrictHostKeyChecking=yes",
            "-o", "IdentitiesOnly=yes", "-o", "BatchMode=yes",
            "-o", "PreferredAuthentications=publickey", "-o", "PasswordAuthentication=no",
            "-o", "KbdInteractiveAuthentication=no", "-o", "UpdateHostKeys=no",
            "-o", "ConnectTimeout=5", "-i", str(self.identity), "-p", str(self.port),
            f"{self.username}@{self.host}",
        ]
        directory = expected["directory"]
        filename = expected["marker_file"]
        if not re.fullmatch(r"/tmp/xui-pm13-2235-[A-Za-z0-9_-]+", directory) or not re.fullmatch(r"[A-Za-z0-9_-][A-Za-z0-9_.-]*", filename):
            raise ValueError("proof requires one declared #2235 directory and one plain marker filename")
        self.directory, self.filename = directory, filename
        self.dir = shlex.quote(directory)
        self.file = shlex.quote(directory + "/" + filename)
        self.marker = expected["marker"].encode()
        self.owner = None

    def execute(self, script):
        return subprocess.check_output([*self.ssh, "set -eu; " + script], timeout=15)

    def require_absent(self):
        return self.execute(f"test ! -e {self.dir}; test ! -L {self.dir}; printf 'target absent\n'")

    def create_directory(self, root):
        self.owner = self.execute(f"mkdir -m 700 -- {self.dir}; stat -c '%d:%i:%u:%a' -- {self.dir}").decode().strip()
        save(root / "effect-directory.json", {"path": self.directory, "identity": self.owner})

    def owner_check(self):
        return f"test -d {self.dir}; test ! -L {self.dir}; test \"$(stat -c '%d:%i:%u:%a' -- {self.dir})\" = {shlex.quote(self.owner)}"

    def marker_absent(self):
        return self.execute(f"{self.owner_check()}; test ! -e {self.file}; test ! -L {self.file}; printf 'marker absent\n'")

    def marker_bytes(self):
        return self.execute(f"{self.owner_check()}; test -f {self.file}; test ! -L {self.file}; cat -- {self.file}")

    def cleanup(self):
        digest = hashlib.sha256(self.marker).hexdigest()
        return self.execute(
            f"{self.owner_check()}; test -f {self.file}; test ! -L {self.file}; "
            f"test \"$(find {self.dir} -mindepth 1 -maxdepth 1 -printf '%f\n')\" = {shlex.quote(self.filename)}; "
            f"test \"$(sha256sum -- {self.file} | cut -d ' ' -f 1)\" = {digest}; "
            f"rm -- {self.file}; rmdir -- {self.dir}; "
            f"test ! -e {self.dir}; test ! -L {self.dir}; printf 'owned file and directory removed\n'"
        )

    def verify_controller_trust(self, base, root, node):
        result = http(base, root, "test-ssh", "POST", f"/api/v1/nodes/{quote(node['id'], safe='')}/test-ssh", 200)
        assert all(result[stage] is True for stage in ("dns", "connect", "auth", "command")), result
        self.check_saved_trust(root, node, "controller")

    def check_saved_trust(self, root, node, label):
        with read_db(root) as db:
            row = db.execute(
                "SELECT endpoint,algorithm,fingerprint,confirmed,trust_version FROM node_ssh_host_keys WHERE node_id=?",
                (node["id"],),
            ).fetchone()
        saved = dict(row) if row else None
        save(root / f"{label}-pinned-trust.json", {"node_id": node["id"], "saved": saved, "expected_pins": self.pins})
        assert saved and saved["endpoint"] == f"{self.host}:{self.port}" and saved["confirmed"] == 1, saved
        assert self.pins.get(saved["algorithm"]) == saved["fingerprint"], "saved Node trust differs from fixed pin"
        return saved


def task_evidence(repo, root, base, env, task_id, node_id, manifest, stage):
    path = "/api/v1/tasks/" + quote(task_id, safe="")
    for attempt in range(60):
        task = http(base, root, f"{stage}-task-get-{attempt:02d}", "GET", path, 200)
        if task["status"] in ("succeeded", "failed") or stage == "reopened":
            break
        time.sleep(0.25)
    payload = task["payload"]
    expected = manifest["remote"]
    assert len(task) == 9 and task["id"] == task_id and task["node_id"] == node_id
    assert task["kind"] == "node.custom.command" and task["status"] == "succeeded", task
    assert payload["node_id"] == node_id and payload["command"] == manifest["edited_command"]
    assert payload["outcome"] == "completed" and payload["exit_code"] == expected["exit_code"] == 0
    assert payload["output_complete"] is True

    with urllib.request.urlopen(base + path + "/events", timeout=10) as response:
        sse = response.read()
        assert response.status == 200 and response.headers["Content-Type"] == "text/event-stream"
        save(root / f"{stage}-events-headers.json", dict(response.headers))
    (root / f"{stage}-events.sse").write_bytes(sse)
    events = [
        (next(line[7:] for line in block.splitlines() if line.startswith("event: ")),
         json.loads(next(line[6:] for line in block.splitlines() if line.startswith("data: "))))
        for block in sse.decode().split("\n\n") if block
    ]
    with read_db(root) as db:
        sql_task = dict(db.execute("SELECT * FROM tasks WHERE id=?", (task_id,)).fetchone())
        logs = [dict(row) for row in db.execute("SELECT * FROM task_logs WHERE task_id=? ORDER BY sequence", (task_id,))]
    save(root / f"{stage}-task-sqlite.json", {"task": sql_task, "logs": logs})
    assert sql_task["status"] == "success"
    assert dict(sql_task, status="succeeded", payload=json.loads(sql_task["payload"])) == task
    assert [data for event, data in events if event == "task"] == [task]
    assert events[-1] == ("end", {"after": logs[-1]["sequence"]})
    sse_logs = [data for event, data in events if event == "log"]
    assert logs == sse_logs
    dom = browser(repo, root, base, stage + "-tasks", env)
    assert dom["payload"] == payload and dom["task"]["status"] == "succeeded"
    assert dom["task"]["id"] == task_id and dom["task"]["node_id"] == node_id
    assert dom["logs"] == [{key: row[key] for key in ("sequence", "stream", "source", "message", "created_at")} for row in logs]
    for stream in ("stdout", "stderr"):
        output = "".join(row["message"] for row in logs if row["stream"] == stream)
        (root / f"{stage}-{stream}.bin").write_bytes(output.encode())
        assert output == expected[stream], (stage, stream, "output mismatch")
    return sql_task, logs


def main():
    parser = argparse.ArgumentParser(description=__doc__)
    for name in ("manifest", "run", "binary", "playwright", "chromium"):
        parser.add_argument(f"--{name}", type=Path, required=True)
    parser.add_argument("--ssh-profile", type=Path)
    args = parser.parse_args()
    os.umask(0o077)
    repo = Path(__file__).resolve().parents[2]
    root = args.run.resolve()
    root.mkdir(parents=True, exist_ok=False)
    raw = args.manifest.read_bytes()
    manifest = json.loads(raw)
    (root / "input.json").write_bytes(raw)
    (root / "input.sha256").write_text(hashlib.sha256(raw).hexdigest() + "\n")
    remote = RemoteTarget(args.ssh_profile, manifest["remote"]) if args.ssh_profile else None
    binary = args.binary.resolve(strict=True)
    key = root / "secret-key"
    key.write_bytes(base64.b64encode(os.urandom(32)) + b"\n")

    # Explicit config and the same private key/DB survive both process lifetimes.
    env = {name: value for name, value in os.environ.items() if not name.startswith("XUI_CONTROLLER_")}
    env.update(PRESET_PLAYWRIGHT=str(args.playwright.resolve(strict=True)),
               PRESET_CHROMIUM=str(args.chromium.resolve(strict=True)),
               PRESET_REMOTE="1" if remote else "0")
    with socket.socket() as listener:
        listener.bind(("127.0.0.1", 0))
        port = listener.getsockname()[1]
    base = f"http://127.0.0.1:{port}"
    save(root / "controller.json", {
        "database": {"path": str(root / "controller.db"), "busy_timeout": "5s"},
        "secret_codec": {"key_file": str(key)},
        "http": {"enabled": True, "bind_address": "127.0.0.1", "port": port},
        "https": {"enabled": False},
    })
    head = subprocess.check_output(["git", "rev-parse", "HEAD"], cwd=repo, text=True).strip()
    metadata = subprocess.check_output(["go", "version", "-m", str(binary)], text=True)
    (root / "go-build-metadata.txt").write_text(metadata)
    with binary.open("rb") as file:
        digest = hashlib.file_digest(file, "sha256").hexdigest()
    save(root / "build-identity.json", {"head": head, "binary": str(binary), "binary_sha256": digest})
    settings = {line.strip().removeprefix("build\t") for line in metadata.splitlines()}
    if not {f"vcs.revision={head}", "vcs.modified=false"} <= settings:
        raise RuntimeError("normal Controller build must be stamped with this clean Git HEAD")

    # Hold a bound, non-listening loopback port throughout. Existing Node read
    # and polling paths can observe connection refusal without an SSH session.
    with socket.socket() as target:
        if remote:
            (root / "pinned-preflight.txt").write_bytes(remote.require_absent())
            target_host, target_port = remote.host, remote.port
        else:
            target.bind(("127.0.0.1", 0))
            target_host, target_port = "127.0.0.1", target.getsockname()[1]
        with controller(binary, root, base, 1, env) as first_pid:
            baseline = snapshot(root, "empty", [])
            created = browser(repo, root, base, "save", env)["record"]
            snapshot(root, "after-save", [created])
            updated = browser(repo, root, base, "update", env)["record"]
            assert updated["id"] == created["id"] and updated["created_at"] == created["created_at"]
            assert updated["updated_at"] != created["updated_at"]
            snapshot(root, "after-update", [updated])
            other = http(base, root, "other-create", "POST", COLLECTION, 201, manifest["other"])
            snapshot(root, "before-reopen", [updated, other])
            credential_input = {
                "name": "assigned-pinned-node" if remote else "local-no-listener",
                "type": "private_key" if remote else "password",
                "username": remote.username if remote else "local-proof",
                "secret": remote.identity.read_text() if remote else os.urandom(16).hex(),
            }
            credential = http(base, root, "credential", "POST", "/api/v1/credentials", 200, credential_input, private=True)
            del credential_input
            created_node = http(base, root, "node", "POST", "/api/v1/nodes", 200, {
                "alias": manifest["node_alias"], "host": target_host, "port": target_port,
                "credential": credential["id"],
            })
            node = {"id": created_node["ID"], "alias": created_node["Alias"], "host": target_host, "port": target_port}
            save(root / "node.json", node)
            if remote:
                remote.verify_controller_trust(base, root, node)
            save(root / "expected-reopen.json", [updated, other])

        with controller(binary, root, base, 2, env) as second_pid:
            assert second_pid != first_pid
            assert snapshot(root, "reopened", [updated, other]) == baseline
            if remote:
                remote.create_directory(root)
                (root / "before-cancel-effect.txt").write_bytes(remote.marker_absent())
            reopened = browser(repo, root, base, "reopen", env)
            assert reopened["command_posts"] == 0 and reopened["guarded_commands"] == 0
            if remote:
                snapshot(root, "after-cancel", [updated, other])
                (root / "after-cancel-effect.txt").write_bytes(remote.marker_absent())
                submitted = browser(repo, root, base, "submit", env)
                task_id = submitted["task"]["id"]
                executed = task_evidence(repo, root, base, env, task_id, node["id"], manifest, "executed")
                marker = remote.marker_bytes()
                (root / "effect-before-restart.bin").write_bytes(marker)
                assert marker == remote.marker, "effect bytes differ from one declared marker"
                assert snapshot(root, "after-execution", [updated, other], len(executed[1])) == baseline
            else:
                assert snapshot(root, "after-cancel-and-delete", [updated]) == baseline
        pids = [first_pid, second_pid]
        result = {"same_db_and_key": True, "migrations_reapplied": 0, "command_posts": 0, "tasks": 0, "task_logs": 0}
        if remote:
            with controller(binary, root, base, 3, env) as third_pid:
                assert third_pid not in pids
                pids.append(third_pid)
                assert snapshot(root, "reopened-after-execution", [updated, other], len(executed[1])) == baseline
                browser(repo, root, base, "delete-after-reopen", env)
                persisted = task_evidence(repo, root, base, env, task_id, node["id"], manifest, "reopened")
                assert persisted == executed
                assert remote.check_saved_trust(root, node, "reopened") == json.loads(
                    (root / "controller-pinned-trust.json").read_text()
                )["saved"]
                assert snapshot(root, "after-delete-with-task", [updated], len(executed[1])) == baseline
            marker = remote.marker_bytes()
            (root / "effect-after-restart.bin").write_bytes(marker)
            assert marker == remote.marker, "marker changed across Controller restart"
            assert snapshot(root, "after-stop", [updated], len(executed[1])) == baseline
            (root / "effect-cleanup.txt").write_bytes(remote.cleanup())
            result.update(command_posts=1, tasks=1, task_logs=len(executed[1]), task_id=task_id,
                          remote_path=remote.directory, remote_cleaned=True)
        else:
            assert snapshot(root, "after-stop", [updated]) == baseline
        save(root / "result.json", dict(result, controller_pids=pids))
    print(root)


if __name__ == "__main__":
    main()
