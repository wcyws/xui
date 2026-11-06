#!/usr/bin/env python3
"""Local production proof using two normal Controller and Chromium processes."""

import argparse
import base64
from contextlib import contextmanager
import hashlib
import json
import os
from pathlib import Path
import socket
import sqlite3
import subprocess
import time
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
    with urllib.request.urlopen(request, timeout=10) as response:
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


def snapshot(root, label, expected):
    path = root / "controller.db"
    with sqlite3.connect(f"{path.as_uri()}?mode=ro", uri=True) as db:
        db.row_factory = sqlite3.Row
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
    assert counts == {"tasks": 0, "task_logs": 0}, (label, counts)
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


def main():
    parser = argparse.ArgumentParser(description=__doc__)
    for name in ("manifest", "run", "binary", "playwright", "chromium"):
        parser.add_argument(f"--{name}", type=Path, required=True)
    args = parser.parse_args()
    os.umask(0o077)
    repo = Path(__file__).resolve().parents[2]
    root = args.run.resolve()
    root.mkdir(parents=True, exist_ok=False)
    raw = args.manifest.read_bytes()
    manifest = json.loads(raw)
    (root / "input.json").write_bytes(raw)
    binary = args.binary.resolve(strict=True)
    key = root / "secret-key"
    key.write_bytes(base64.b64encode(os.urandom(32)) + b"\n")

    # Explicit config and the same private key/DB survive both process lifetimes.
    env = {name: value for name, value in os.environ.items() if not name.startswith("XUI_CONTROLLER_")}
    env.update(PRESET_PLAYWRIGHT=str(args.playwright.resolve(strict=True)),
               PRESET_CHROMIUM=str(args.chromium.resolve(strict=True)))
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
        target.bind(("127.0.0.1", 0))
        target_port = target.getsockname()[1]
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
            credential = http(base, root, "local-credential", "POST", "/api/v1/credentials", 200, {
                "name": "local-no-listener", "type": "password", "username": "local-proof",
                "secret": os.urandom(16).hex(),
            }, private=True)
            node = http(base, root, "local-node", "POST", "/api/v1/nodes", 200, {
                "alias": manifest["node_alias"], "host": "127.0.0.1", "port": target_port,
                "credential": credential["id"],
            })
            save(root / "node.json", {"id": node["ID"], "alias": node["Alias"], "host": "127.0.0.1", "port": target_port})
            save(root / "expected-reopen.json", [updated, other])

        with controller(binary, root, base, 2, env) as second_pid:
            assert second_pid != first_pid
            assert snapshot(root, "reopened", [updated, other]) == baseline
            reopened = browser(repo, root, base, "reopen", env)
            assert reopened["command_posts"] == 0 and reopened["guarded_commands"] == 0
            assert snapshot(root, "after-cancel-and-delete", [updated]) == baseline
        assert snapshot(root, "after-stop", [updated]) == baseline
    save(root / "result.json", {
        "controller_pids": [first_pid, second_pid], "same_db_and_key": True,
        "migrations_reapplied": 0, "command_posts": 0, "tasks": 0, "task_logs": 0,
        "scope": "local production Save/Update/reopen/Load/Cancel and exact Delete",
    })
    print(root)


if __name__ == "__main__":
    main()
