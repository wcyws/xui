#!/usr/bin/env python3
"""Small, local role mailbox. Business reports are explicit, never inferred."""
import argparse
import ctypes
import fcntl
import functools
import json
import os
from pathlib import Path
import select
import shlex
import sqlite3
import subprocess
import sys
import time
from datetime import datetime, timezone
from contextlib import contextmanager

from rpc import RPC, RoutedRPC, Rejected, snapshot, require_unarchived, require_inactive
import events
import closeout


def now():
    return datetime.now(timezone.utc).isoformat(timespec="milliseconds")


def encoded(value):
    return json.dumps(value, ensure_ascii=False)


def project_root():
    common = subprocess.check_output([
        "git", "-C", str(Path(__file__).resolve().parent), "rev-parse",
        "--path-format=absolute", "--git-common-dir"], text=True).strip()
    return Path(common).parent


SCHEMA = """
CREATE TABLE roles (
 id TEXT PRIMARY KEY, kind TEXT NOT NULL, parent TEXT REFERENCES roles(id),
 thread_id TEXT UNIQUE NOT NULL, cwd TEXT NOT NULL, goal TEXT NOT NULL,
 contract_ref TEXT NOT NULL, state TEXT NOT NULL DEFAULT 'working',
 phase TEXT NOT NULL DEFAULT 'registered', summary TEXT NOT NULL DEFAULT '',
 blocker TEXT, decision TEXT, evidence TEXT NOT NULL DEFAULT '[]', updated_at TEXT NOT NULL
 ,paused INTEGER NOT NULL DEFAULT 0, pause_reason TEXT, anomaly_key TEXT, check_error TEXT
 ,review_scope TEXT
 ,handoff TEXT
);
CREATE TABLE instructions (
 id TEXT PRIMARY KEY, sender TEXT NOT NULL REFERENCES roles(id),
 recipient TEXT NOT NULL REFERENCES roles(id), thread_id TEXT NOT NULL,
 body TEXT NOT NULL, transport TEXT NOT NULL DEFAULT 'prepared', method TEXT,
 baseline_turn TEXT, turn_id TEXT, error TEXT, receipt TEXT,
 created_at TEXT NOT NULL, updated_at TEXT NOT NULL
);
CREATE TABLE messages (
 id INTEGER PRIMARY KEY, sender TEXT NOT NULL REFERENCES roles(id),
 recipient TEXT NOT NULL REFERENCES roles(id), kind TEXT NOT NULL,
 instruction_id TEXT REFERENCES instructions(id), summary TEXT NOT NULL,
 evidence TEXT NOT NULL DEFAULT '[]', created_at TEXT NOT NULL,
 handled_at TEXT, handled_by_thread TEXT, handling_note TEXT,
 notification_id TEXT,
 phase TEXT,
 UNIQUE(instruction_id, kind)
);
CREATE TABLE notifications (
 id TEXT PRIMARY KEY, recipient TEXT NOT NULL REFERENCES roles(id), thread_id TEXT NOT NULL,
 state TEXT NOT NULL, queue_id TEXT, baseline_turn TEXT, error TEXT, created_at TEXT NOT NULL
);
CREATE TABLE thread_runtimes (
 thread_id TEXT PRIMARY KEY, socket_path TEXT NOT NULL
);
CREATE TABLE archive_tasks (
 thread_id TEXT PRIMARY KEY, role TEXT NOT NULL REFERENCES roles(id), cwd TEXT NOT NULL,
 state TEXT NOT NULL DEFAULT 'pending', error TEXT
);
"""


def serialized(method):
    @functools.wraps(method)
    def wrapped(self, *args, **kwargs):
        with self.lock():
            return method(self, *args, **kwargs)
    return wrapped


class Store:
    def __init__(self, path):
        self.path = Path(path).resolve()
        self.db = sqlite3.connect(f"file:{self.path}?mode=rw", uri=True)
        self.db.row_factory = sqlite3.Row
        self.db.execute("PRAGMA foreign_keys=ON")
        self._locked = False

    @contextmanager
    def lock(self):
        """Serialize the native activation boundary with local lifecycle changes."""
        if self._locked:
            yield
            return
        with open(str(self.path) + ".lock", "a") as guard:
            fcntl.flock(guard, fcntl.LOCK_EX)
            self._locked = True
            try:
                yield
            finally:
                self._locked = False
                fcntl.flock(guard, fcntl.LOCK_UN)

    @serialized
    def migrate(self):
        columns = {r[1] for r in self.db.execute("PRAGMA table_info(roles)")}
        legacy = "paused" not in columns
        runtimes = self.db.execute("SELECT 1 FROM sqlite_master WHERE name='thread_runtimes'").fetchone()
        archives = self.db.execute("SELECT 1 FROM sqlite_master WHERE name='archive_tasks'").fetchone()
        message_columns = {r[1] for r in self.db.execute("PRAGMA table_info(messages)")}
        if not legacy and runtimes and archives and {'review_scope', 'handoff'} <= columns and 'phase' in message_columns:
            return {"migrated": False}
        # Legacy phase text cannot establish permission to wake a task.
        with self.db:
            self.db.execute('BEGIN IMMEDIATE')
            if legacy:
                self.db.execute("ALTER TABLE roles ADD COLUMN paused INTEGER NOT NULL DEFAULT 1")
                self.db.execute("ALTER TABLE roles ADD COLUMN pause_reason TEXT")
                self.db.execute("ALTER TABLE roles ADD COLUMN anomaly_key TEXT")
                self.db.execute("ALTER TABLE roles ADD COLUMN check_error TEXT")
                self.db.execute("UPDATE roles SET pause_reason='migration: explicit unpause required'")
                self.db.execute("ALTER TABLE messages ADD COLUMN notification_id TEXT")
                self.db.execute(SCHEMA[SCHEMA.index('CREATE TABLE notifications'):].split(';', 1)[0])
            if not runtimes:
                self.db.execute('CREATE TABLE thread_runtimes (thread_id TEXT PRIMARY KEY, socket_path TEXT NOT NULL)')
            if 'review_scope' not in columns:
                self.db.execute('ALTER TABLE roles ADD COLUMN review_scope TEXT')
            if 'handoff' not in columns:
                self.db.execute('ALTER TABLE roles ADD COLUMN handoff TEXT')
            if not archives:
                self.db.execute(SCHEMA[SCHEMA.index('CREATE TABLE archive_tasks'):].split(';', 1)[0])
            if 'phase' not in message_columns:
                self.db.execute('ALTER TABLE messages ADD COLUMN phase TEXT')
        return {"migrated": True, "legacy_roles_paused": legacy}

    def runtime_for(self, thread_id):
        row = self.db.execute('SELECT socket_path FROM thread_runtimes WHERE thread_id=?', (thread_id,)).fetchone()
        return row[0] if row else None

    def remember_runtime(self, thread_id, socket_path):
        previous = self.runtime_for(thread_id)
        if previous and previous != socket_path:
            raise ValueError('Thread already belongs to another App Server; do not rebind its runtime')
        with self.db:
            self.db.execute('INSERT OR IGNORE INTO thread_runtimes VALUES(?,?)', (thread_id, socket_path))

    @serialized
    def bind_runtime(self, thread_id, rpc):
        known = self.db.execute('SELECT 1 FROM roles WHERE thread_id=? UNION SELECT 1 FROM notifications '
                                'WHERE thread_id=? UNION SELECT 1 FROM instructions WHERE thread_id=?',
                                (thread_id, thread_id, thread_id)).fetchone()
        if not known:
            raise ValueError('Only an existing project thread can be enrolled')
        rpc.call('thread/read', {'threadId': thread_id, 'includeTurns': False})
        self.remember_runtime(thread_id, rpc.socket_path)
        return {'thread_id': thread_id, 'socket_path': rpc.socket_path}

    def one(self, sql, args=()):
        row = self.db.execute(sql, args).fetchone()
        if row is None:
            raise ValueError("No matching registered role, instruction or message")
        return dict(row)

    def role(self, role):
        return self.one("SELECT * FROM roles WHERE id=?", (role,))

    def actor(self, role):
        record = self.role(role)
        current = os.environ.get("CODEX_THREAD_ID")
        if current and current != record["thread_id"]:
            raise ValueError("This Codex thread is not the registered actor")
        return record

    def child(self, parent, child):
        self.actor(parent)
        record = self.role(child)
        if record["parent"] != parent:
            raise ValueError("Only the direct manager can perform this operation")
        return record

    def instruction(self, key):
        return self.one("SELECT * FROM instructions WHERE id=?", (key,))

    def message(self, sender, recipient, kind, summary, evidence=(), instruction=None, phase=None):
        cur = self.db.execute(
            "INSERT INTO messages(sender,recipient,kind,instruction_id,summary,evidence,created_at,phase) "
            "VALUES(?,?,?,?,?,?,?,?)", (sender, recipient, kind, instruction, summary, encoded(evidence), now(), phase))
        return cur.lastrowid

    @serialized
    def register(self, role, kind, parent, thread_id, goal, contract, rpc, review_scope=None):
        self.check_registration(role, kind, parent)
        self.validate_review_scope(kind, review_scope)
        info = rpc.call("thread/read", {"threadId": thread_id, "includeTurns": False})["thread"]
        self.remember_runtime(thread_id, rpc.for_thread(thread_id).socket_path)
        with self.db:
            self.db.execute(
                "INSERT INTO roles(id,kind,parent,thread_id,cwd,goal,contract_ref,updated_at,paused,review_scope) "
                "VALUES(?,?,?,?,?,?,?,?,0,?)",
                (role, kind, parent, info["id"], info["cwd"], goal, contract, now(),
                 encoded(review_scope) if review_scope is not None else None))
        return self.role(role)

    @staticmethod
    def validate_review_scope(kind, scope):
        if scope is None:
            return
        if (kind != 'Reviewer' or not isinstance(scope, dict) or set(scope) != {'since', 'until'} or
                not all(isinstance(v, str) for v in scope.values())):
            raise ValueError('Only a Reviewer may receive a review_scope with since/until')
        start, end = (datetime.fromisoformat(scope[k]) for k in ('since', 'until'))
        if (start.tzinfo is None or end.tzinfo is None or
                not start <= end <= datetime.now(timezone.utc)):
            raise ValueError('Review interval must be timezone-aware, ordered and end no later than now')

    def review_evidence(self, reviewer):
        record = self.actor(reviewer)
        if record['kind'] != 'Reviewer' or not record['review_scope']:
            raise ValueError('Reviewer task has no granted review scope')
        subject = self.role(record['parent'])
        scope = json.loads(record['review_scope'])
        since, until = (datetime.fromisoformat(scope[k]).astimezone(timezone.utc).isoformat()
                        for k in ('since', 'until'))
        # Include carry-in obligations. Processing fields describe the read time,
        # not a reconstructed snapshot at the interval end.
        messages = [dict(r) for r in self.db.execute(
            "SELECT * FROM messages WHERE recipient=? AND julianday(created_at)<=julianday(?) "
            "AND (julianday(created_at)>=julianday(?) OR handled_at IS NULL "
            "OR julianday(handled_at)>=julianday(?)) ORDER BY id",
            (subject['id'], until, since, since))]
        instructions = [dict(r) for r in self.db.execute(
            "SELECT * FROM instructions WHERE sender=? AND julianday(created_at)<=julianday(?) "
            "AND (julianday(created_at)>=julianday(?) OR receipt IS NULL OR receipt!='handled' "
            "OR julianday(updated_at)>=julianday(?)) ORDER BY created_at,id",
            (subject['id'], until, since, since))]
        return {'reviewer': reviewer, 'subject': subject['id'], 'contract': record['contract_ref'],
                'scope': scope, 'observed_at': now(), 'messages': messages, 'instructions': instructions}

    def status(self, viewer, role, rpc=None):
        self.actor(viewer)
        record = self.role(role)
        if viewer not in (role, record['parent']):
            raise ValueError('Read only self or direct child status')
        registration = {'goal': record.pop('goal'), 'contract_ref': record['contract_ref']}
        diagnostics = {'last_runtime_anomaly': record.pop('anomaly_key'),
                       'last_check_error': record.pop('check_error')}
        result = {'role': record, 'registration': registration, 'diagnostics': diagnostics}
        result['archive_tasks'] = [dict(r) for r in self.db.execute(
            "SELECT * FROM archive_tasks WHERE role=? AND state!='complete'", (role,))]
        if rpc is not None:
            result['live'] = snapshot(rpc, record['thread_id'])
            result['observed_at'] = now()
        return result

    def check_registration(self, role, kind, parent):
        if self.db.execute("SELECT 1 FROM roles WHERE id=?", (role,)).fetchone():
            raise ValueError("Role already registered; use its original thread")
        if kind == "Supervisor":
            if parent:
                raise ValueError("Supervisor has no parent")
        else:
            owner = self.actor(parent)
            if owner["state"] == "accepted":
                raise ValueError("Manager task already accepted; no new child task")
            if owner['handoff'] and json.loads(owner['handoff']).get('request_message_id'):
                raise ValueError('Manager has a pending handoff; finish it before assigning a new task')
            if events.local_gate(self, parent):
                raise ValueError("Manager chain is paused or closed; no new child task")
            expected = "PM" if kind == "Worker" else "Supervisor"
            if owner["kind"] != expected:
                raise ValueError("Use Supervisor -> PM/Reviewer or PM -> Worker")

    @serialized
    def create(self, request, result_path, rpc, successor=False):
        role = request["role"]
        if successor:
            record = self.role(role)
            if record["state"] == "accepted":
                raise ValueError("Task already accepted; no successor for a completed goal")
            if events.local_gate(self, role):
                raise ValueError("Role chain is paused or closed; no automatic successor")
            kind, parent = record["kind"], record["parent"]
            if kind == "Supervisor":
                self.actor(role)
            else:
                self.child(parent, role)
            if record['handoff']:
                pending = json.loads(record['handoff'])
                if pending['thread_id']:
                    raise ValueError('Original successor already recorded; inspect that request instead of creating another')
                if pending['result_path']:
                    raise ValueError('Original successor request already recorded; inspect its original result')
                if pending.get('mode') == 'manual':
                    # The user can hand the manager to a new account and leave child creation to it.
                    old_service = self.runtime_for(record['thread_id'])
                    decision = request.get('account_migration_decision')
                    if not (parent and decision and decision == pending.get('request_message_id')
                            and old_service and old_service != rpc.socket_path
                            and self.runtime_for(self.role(parent)['thread_id']) == rpc.socket_path):
                        raise ValueError('Original handoff is manual; use the user-created successor')
            goal, contract = record["goal"], record["contract_ref"]
        else:
            kind, parent = request["kind"], request.get("parent")
            goal, contract = request["goal"], request["contract"]
            self.check_registration(role, kind, parent)
        if successor and request.get('review_scope') is not None:
            raise ValueError('A successor preserves the original review scope')
        self.validate_review_scope(kind, request.get('review_scope'))
        create, start = request["create"], request["start"]
        if kind not in ("Supervisor", "PM", "Reviewer", "Worker"):
            raise ValueError("Invalid role kind")
        if not all((goal, contract, create.get("cwd"), create.get("model"),
                    create.get("config", {}).get("model_reasoning_effort"))):
            raise ValueError("Role goal, contract, cwd, model and effort are required")
        if create.get("ephemeral"):
            raise ValueError("Formal Role creation requires a persistent thread")
        if start.get("threadId") is not None:
            raise ValueError("First turn threadId is supplied by create")
        if not any(item.get("type") == "text" and item.get("text", "").strip()
                   for item in start.get("input", [])):
            raise ValueError("First turn needs a non-empty text prompt")
        if (start.get("model"), start.get("effort")) != (
                create["model"], create["config"]["model_reasoning_effort"]):
            raise ValueError("First turn model and effort must match thread/start")
        sandbox_types = {"read-only": "readOnly", "workspace-write": "workspaceWrite",
                         "danger-full-access": "dangerFullAccess"}
        if (not create.get("approvalPolicy") or not create.get("sandbox") or
                start.get("approvalPolicy") != create["approvalPolicy"] or
                start.get("sandboxPolicy", {}).get("type") != sandbox_types.get(create["sandbox"])):
            raise ValueError("First turn approval and sandbox must match thread/start")

        interval = request.get('work_interval')
        if not isinstance(interval, dict) or any(
                not isinstance(interval.get(key), str) or not interval[key].strip()
                for key in ('scope', 'end_condition', 'review_triggers')):
            raise ValueError('work_interval needs scope, end_condition and review_triggers before creation')
        interval_prompt = (
            '本任工作区间（创建者确定；首个业务动作前核对原任务，不合适沿直属链纠正）：\n'
            + encoded(interval) + '\n' + events.CONTINUATION_REVIEW
        )
        start = {**start, 'input': [*start['input'], {'type': 'text', 'text': interval_prompt}]}

        result_path = Path(result_path).resolve()
        fd = os.open(result_path, os.O_CREAT | os.O_EXCL | os.O_RDWR, 0o600)
        result = {"role": role, "stage": "pending", "thread_id": None, "turn_id": None,
                  'work_interval': interval}
        if successor:
            result.update(successor=True, previous_thread_id=record["thread_id"])

        def save():
            data = (encoded(result) + "\n").encode()
            os.lseek(fd, 0, os.SEEK_SET)
            remaining = data
            while remaining:
                remaining = remaining[os.write(fd, remaining):]
            os.ftruncate(fd, len(data))
            os.fsync(fd)

        turn_attempted = False
        try:
            save()
            if successor and record['handoff']:
                pending = json.loads(record['handoff'])
                pending['result_path'] = str(result_path)
                with self.db:
                    self.db.execute('UPDATE roles SET handoff=? WHERE id=?', (encoded(pending), role))
            created = rpc.call("thread/start", create)
            result["thread_id"] = created["thread"]["id"]
            result["rollout_path"] = created["thread"].get("path")
            result["actual"] = {"cwd": created.get("cwd"), "model": created.get("model"),
                                "effort": created.get("reasoningEffort"),
                                "socket_path": rpc.socket_path,
                                "approvalPolicy": created.get("approvalPolicy"),
                                "sandbox": created.get("sandbox")}
            result["stage"] = "thread_created"
            save()  # Preserve the original ID before any later request.
            self.remember_runtime(result['thread_id'], rpc.socket_path)
            if successor:
                self.remember_handoff(role, record['thread_id'], result['thread_id'], result_path)
            if not result["rollout_path"]:
                raise ValueError("Created thread has no persisted rollout path")
            if (created.get("cwd"), created.get("model"), created.get("reasoningEffort"),
                    created.get("approvalPolicy"), created.get("sandbox", {}).get("type")) != (
                    create["cwd"], create["model"], create["config"]["model_reasoning_effort"],
                    create["approvalPolicy"], sandbox_types[create["sandbox"]]):
                raise ValueError("Created thread configuration differs from request")
            if not successor:
                self.register(role, kind, parent, result["thread_id"], goal, contract, rpc,
                              request.get('review_scope'))
                result["stage"] = "registered"
                save()
            turn_attempted = True
            started = rpc.call("turn/start", {**start, "threadId": result["thread_id"]})
            result["turn_id"] = started["turn"]["id"]
            if not result["turn_id"]:
                raise ValueError("First turn returned an empty ID; inspect original thread")
            result["rollout_exists"] = bool(result["rollout_path"] and Path(result["rollout_path"]).is_file())
            result["stage"] = "turn_started" if result["rollout_exists"] else "turn_started_unverified"
            save()
        except Exception as error:
            result["error"] = str(error)
            result["outcome"] = ("rejected" if isinstance(error, Rejected) else "unknown") if turn_attempted else "unknown"
            save()
        finally:
            os.close(fd)
        return result

    def guide(self, role, instruction):
        command = self.command()
        role_arg, key_arg = shlex.quote(role), shlex.quote(instruction)
        return (f"[role-mailbox instruction {instruction}]\n"
                "这是向你原任务发送的临时指令。理解后显式回执，继续原任务。\n"
                f"回执命令：{command} ack --role {role_arg} --id {key_arg} "
                "--stage handled --summary '你已理解并采取的安排'\n"
                "尚未处理时可先用 --stage received；回执不代表任务完成。\n"
                "回执与报告按 docs/core/CODEX_ROLE_WORKFLOW.md#回执与报告；"
                "已读且版本未变则复用。\n" + events.CONTINUATION_REVIEW + "\n")

    def command(self):
        root = project_root()
        entry = (root / 'tools/role-mailbox/role-mailbox' if self.path == root / '.local/role-mailbox/state.sqlite3'
                 else Path(__file__).with_name('role-mailbox').resolve())
        return shlex.join([str(entry), '--db', str(self.path)])

    @serialized
    def send(self, sender, recipient, key, body, rpc, model=None, effort=None):
        role = self.child(sender, recipient)
        existing = self.db.execute("SELECT * FROM instructions WHERE id=?", (key,)).fetchone()
        if existing:
            if (existing["sender"], existing["recipient"], existing["body"]) != (sender, recipient, body):
                raise ValueError("Instruction ID already belongs to different content")
            return dict(existing)  # Same ID never sends twice, including unknown outcomes.
        if role["state"] == "accepted":
            raise ValueError("Task already accepted; no automatic reopening")
        if self.role(sender)["state"] == "accepted":
            raise ValueError("Manager task already accepted; no new instruction")
        if events.local_gate(self, recipient):
            raise ValueError("Role chain is paused or closed; explicitly unpause before send")
        with self.db:
            self.db.execute(
                "INSERT INTO instructions(id,sender,recipient,thread_id,body,created_at,updated_at) "
                "VALUES(?,?,?,?,?,?,?)", (key, sender, recipient, role["thread_id"], body, now(), now()))
        submitted = False
        try:
            info = snapshot(rpc, role["thread_id"])
            require_unarchived(rpc, role["thread_id"], role["cwd"])
            if info["cwd"] != role["cwd"]:
                raise ValueError("Registered cwd differs from original thread")
            if info["runtime"]["type"] == "notLoaded":
                resume = {"threadId": role["thread_id"], "excludeTurns": True}
                if model:
                    resume["model"] = model
                if effort:
                    resume["config"] = {"model_reasoning_effort": effort}
                rpc.call("thread/resume", resume)
                # Resume may consume queued input and start a turn immediately.
                info = snapshot(rpc, role["thread_id"])
            latest = info["turn"]
            running = latest and latest["status"] == "inProgress"
            if running and ((model and model != info["model"]) or (effort and effort != info["effort"])):
                raise ValueError("Active turn settings differ; steer cannot change model or effort")
            if info["runtime"]["type"] == "systemError":
                raise ValueError("Original thread reports systemError; inspect it")
            if info["runtime"]["type"] == "active" and not running:
                raise ValueError("Runtime and latest turn disagree; inspect original state")
            params = {"threadId": role["thread_id"], "input": [
                {"type": "text", "text": self.guide(recipient, key) + "\n指令正文：\n" + body}]}
            method = "turn/steer" if running else "turn/start"
            if running:
                params["expectedTurnId"] = latest["id"]
            else:
                # Preserve the target's effective configuration; no role/model matrix here.
                if model or info["model"]:
                    params["model"] = model or info["model"]
                if effort or info["effort"]:
                    params["effort"] = effort or info["effort"]
            with self.db:
                self.db.execute("UPDATE instructions SET method=?,baseline_turn=?,transport='unknown' WHERE id=?",
                                (method, latest["id"] if latest else None, key))
            submitted = True
            result = rpc.call(method, params)
            turn_id = result["turnId"] if running else result["turn"]["id"]
            with self.db:
                self.db.execute("UPDATE instructions SET transport='accepted',turn_id=?,updated_at=? WHERE id=?",
                                (turn_id, now(), key))
        except Exception as error:
            state = "rejected" if isinstance(error, Rejected) and submitted else "unknown" if submitted else "not_sent"
            with self.db:
                self.db.execute("UPDATE instructions SET transport=?,error=?,updated_at=? WHERE id=?",
                                (state, str(error), now(), key))
        return self.instruction(key)

    def ack(self, role, key, stage, summary):
        record = self.actor(role)
        instruction = self.instruction(key)
        if instruction["recipient"] != role or instruction["thread_id"] != record["thread_id"]:
            raise ValueError("Receipt must come from the original recipient thread")
        kind = "ack_" + stage
        with self.db:
            previous = self.db.execute("SELECT * FROM messages WHERE instruction_id=? AND kind=?", (key, kind)).fetchone()
            if previous:
                return dict(previous)
            if instruction["receipt"] == "handled":
                raise ValueError("Instruction already handled")
            mid = self.message(role, instruction["sender"], kind, summary, instruction=key)
            self.db.execute("UPDATE instructions SET receipt=?,updated_at=? WHERE id=?", (stage, now(), key))
        return self.one("SELECT * FROM messages WHERE id=?", (mid,))

    @serialized
    def report(self, role, kind, phase, summary, evidence, wait_for=None, remaining_work=None):
        record = self.actor(role)
        handoff = json.loads(record['handoff']) if record['handoff'] else None
        if handoff and handoff.get('request_message_id') and kind == 'delivered':
            raise ValueError('Pending risk handoff must transfer before delivering the goal')
        if not record["parent"] and kind not in ("status", "blocked", "delivered"):
            raise ValueError("Supervisor reports decisions/delivery to the user; mailbox status is local")
        project_wait = not record["parent"] and kind == "blocked"
        if project_wait:
            if not any(ref.strip() for ref in evidence):
                raise ValueError('Supervisor waiting needs evidence of the dependency, owner and resume action')
            if wait_for not in ('user-decision', 'external-input') or not (remaining_work or '').strip():
                raise ValueError('Project blocked requires --wait-for user-decision|external-input and '
                                 '--remaining-work describing why the remaining user outcome depends on that input. '
                                 'For a local action or work interval, keep working and continue the independent work.')
        elif wait_for is not None or remaining_work is not None:
            raise ValueError('Project wait arguments apply only to a root blocked report')
        if record["state"] == "accepted":
            raise ValueError("Task already accepted")
        if kind == "delivered" and not evidence:
            raise ValueError("Delivery needs an evidence reference for manager review")
        state = {"status": "working", "checkpoint": "working", "blocked": "blocked", "decision": "needs_decision", "delivered": "delivered"}[kind]
        if handoff and handoff.get('request_message_id'):
            state = 'needs_decision'
        blocker = summary if kind == 'blocked' else None
        if project_wait:
            blocker = f'{summary}\n{wait_for}: {remaining_work.strip()}'
        with self.db:
            self.db.execute(
                "UPDATE roles SET state=?,phase=?,summary=?,blocker=?,decision=?,evidence=?,updated_at=? WHERE id=?",
                (state, phase, summary, blocker,
                 summary if kind == "decision" else None, encoded(evidence), now(), role))
            mid = None
            if kind != "status" and record['parent']:
                previous = self.db.execute(
                    "SELECT * FROM messages WHERE sender=? AND kind IN ('blocked','decision','delivered','checkpoint') "
                    "ORDER BY id DESC LIMIT 1", (role,)).fetchone()
                if previous and record['state'] == state and (previous["kind"], previous["phase"], previous["summary"], previous["evidence"]) == (kind, phase, summary, encoded(evidence)):
                    mid = previous["id"]
                else:
                    mid = self.message(role, record["parent"], kind, summary, evidence, phase=phase)
        if not record['parent'] and kind in ('blocked', 'delivered'):
            for pending in self.db.execute(
                    "SELECT id FROM messages WHERE sender=? AND recipient=? AND kind='runtime_error' "
                    "AND phase='continuation_missing' AND handled_at IS NULL", (role, role)).fetchall():
                self.handle(role, pending['id'], 'Local ' + kind + ' recorded: ' + summary)
        return {"role": self.role(role), "message_id": mid}

    @serialized
    def request_handoff(self, sender, role, reason, evidence, mode):
        """Persist an explicit risk decision before a successor is created."""
        record = self.actor(role) if sender == role else self.child(sender, role)
        if record['state'] == 'accepted':
            raise ValueError('Task already accepted; no handoff for a completed goal')
        if not reason.strip() or not evidence:
            raise ValueError('A handoff decision needs its concrete reason and evidence reference')
        recipient = record['parent'] or role
        if record['handoff']:
            pending = json.loads(record['handoff'])
            if not pending.get('request_message_id'):
                raise ValueError('Original successor already exists; continue its handoff')
            if (pending['reason'], pending['evidence'], pending['mode']) != (reason, evidence, mode):
                raise ValueError('Original handoff decision is pending; do not replace it with progress')
            return {'role': record, 'message_id': pending['request_message_id'], 'recipient': recipient}
        with self.db:
            mid = self.message(role, recipient, 'decision', reason, evidence, phase='handoff_requested')
            pending = {'previous_thread_id': record['thread_id'], 'thread_id': None,
                       'result_path': None, 'notice_id': None, 'observed_turn': None,
                       'request_message_id': mid, 'reason': reason, 'evidence': evidence, 'mode': mode}
            self.db.execute('UPDATE roles SET handoff=?,state=?,decision=?,updated_at=? WHERE id=?',
                            (encoded(pending), 'needs_decision', reason, now(), role))
        return {'role': self.role(role), 'message_id': mid, 'recipient': recipient}

    def inbox(self, role, attention=False, current=False):
        self.actor(role)
        columns = 'messages.*'
        if current:
            columns += ', (SELECT state FROM roles WHERE id=messages.sender) AS task_state'
        sql = 'SELECT ' + columns + ' FROM messages WHERE recipient=? AND handled_at IS NULL'
        if attention:
            sql += " AND kind IN ('blocked','decision','delivered','checkpoint','runtime_error','runtime_settled')"
        return [dict(r) for r in self.db.execute(sql + " ORDER BY id", (role,))]

    def instructions(self, role):
        self.actor(role)
        return [dict(r) for r in self.db.execute(
            "SELECT * FROM instructions WHERE recipient=? ORDER BY created_at", (role,))]

    def remember_handoff(self, role, old, new, result_path):
        pending = {'previous_thread_id': old, 'thread_id': new,
                   'result_path': str(Path(result_path).resolve()), 'notice_id': None, 'observed_turn': None}
        record = self.role(role)
        if record['handoff']:
            existing = json.loads(record['handoff'])
            if not existing['thread_id'] and existing['previous_thread_id'] == old:
                if existing['result_path'] not in (None, pending['result_path']):
                    raise ValueError('Use the original handoff creation result')
                pending = {**existing, **pending}
                with self.db:
                    self.db.execute('UPDATE roles SET handoff=? WHERE id=?', (encoded(pending), role))
                return pending
            if any(existing[k] != pending[k] for k in ('previous_thread_id', 'thread_id', 'result_path')):
                raise ValueError('Another handoff is pending; inspect its original result')
            return existing
        with self.db:
            self.db.execute('UPDATE roles SET handoff=? WHERE id=?', (encoded(pending), role))
        return pending

    @serialized
    def defer_handoff(self, request, result_path, rpc, release=False, evidence=None):
        role = request['role']
        old, new = request.get('previous_thread_id'), request.get('thread_id')
        if not request.get('successor') or not old or not new or old == new:
            raise ValueError('Use the original successor creation result with distinct old/new thread IDs')
        record = self.role(role)
        current = os.environ.get('CODEX_THREAD_ID')
        manager_thread = self.role(record['parent'])['thread_id'] if record['parent'] else None
        if current and current not in (old, new, manager_thread):
            raise ValueError('Only the original predecessor, successor, direct manager or a human terminal may defer handoff')
        if record['state'] == 'accepted' or record['thread_id'] not in (old, new):
            raise ValueError('Defer only the original open handoff')
        if not self.runtime_for(old) or not self.runtime_for(new):
            raise ValueError('Enroll both original thread services before deferring handoff')
        successor = snapshot(rpc, new)
        if not successor['turn']:
            raise ValueError('Original successor has no first turn; inspect its creation result')
        require_unarchived(rpc, new, successor['cwd'])
        if record['thread_id'] == new and not record['handoff']:
            return {'role': role, 'state': 'complete', 'handoff': None}
        if release:
            if current and current not in (old, manager_thread):
                raise ValueError('Only the predecessor or its direct manager may release its execution duties')
            closeout.require_evidence(evidence)
            previous = snapshot(rpc, old)
            if not previous['turn'] or previous['cwd'] != record['cwd'] or record['thread_id'] != old:
                raise ValueError('Release the current predecessor and its actual turn')
            closeout.no_user_input(self, rpc, old)
        pending = self.remember_handoff(role, old, new, result_path)
        if release:
            pending['release'] = {'turn_id': previous['turn']['id'], 'evidence': evidence,
                                  'by_thread': current, 'at': now()}
            with self.db:
                self.db.execute('UPDATE roles SET handoff=? WHERE id=?', (encoded(pending), role))
        return {'role': role, 'state': 'deferred', 'handoff': pending}

    @serialized
    def handle(self, role, mid, note):
        actor = self.actor(role)
        message = self.one('SELECT * FROM messages WHERE id=? AND recipient=?', (mid, role))
        source = self.role(message['sender'])
        handoff = json.loads(source['handoff']) if source['handoff'] else {}
        if handoff.get('request_message_id') == mid:
            raise ValueError('Complete the original handoff before handling its decision')
        with self.db:
            self.db.execute(
                "UPDATE messages SET handled_at=?,handled_by_thread=?,handling_note=? "
                "WHERE id=? AND recipient=? AND handled_at IS NULL", (now(), actor["thread_id"], note, mid, role))
            message = self.one('SELECT * FROM messages WHERE id=? AND recipient=?', (mid, role))
            if message['kind'] == 'decision':
                for settled in self.db.execute("SELECT id,evidence FROM messages WHERE sender=? AND recipient=? "
                                               "AND kind='runtime_settled' AND handled_at IS NULL",
                                               (message['sender'], role)).fetchall():
                    if json.loads(settled['evidence'])[0]['report_id'] == mid:
                        self.db.execute('UPDATE messages SET handled_at=?,handled_by_thread=?,handling_note=? WHERE id=?',
                                        (now(), actor['thread_id'], note, settled['id']))
        if not events.pending(self, role):
            events.cancel_notifications(self, role)
        return self.one("SELECT * FROM messages WHERE id=? AND recipient=?", (mid, role))

    @serialized
    def accept(self, manager, role, delivery, evidence, rpc=None):
        record = self.child(manager, role)
        package = self.one("SELECT * FROM messages WHERE id=? AND sender=? AND recipient=? AND kind='delivered'",
                           (delivery, role, manager))
        latest = self.one("SELECT MAX(id) AS id FROM messages WHERE sender=? AND kind='delivered'", (role,))
        if latest["id"] != package["id"] or record["state"] not in ("delivered", "accepted"):
            raise ValueError("Accept only the current delivery after reviewing its evidence")
        if record["state"] == "accepted":
            if package["handling_note"] != evidence:
                raise ValueError("Retry cleanup with the original acceptance evidence")
        if rpc is None:
            with RoutedRPC(self.runtime_for, RPC) as connection:
                return self.accept(manager, role, delivery, evidence, connection)
        if record['state'] != 'accepted':
            before = closeout.require_delivery(self, record, rpc)
        events.cancel_tree(self, role, rpc)
        if record['state'] != 'accepted':
            after = closeout.require_delivery(self, record, rpc)
            if after['turn']['id'] != before['turn']['id']:
                raise ValueError('Delivery turn changed during cleanup; inspect before acceptance')
            with self.db:
                self.db.execute("UPDATE roles SET state='accepted',updated_at=? WHERE id=?", (now(), role))
                self.db.execute(
                    "UPDATE messages SET handled_at=?,handled_by_thread=?,handling_note=? WHERE id=?",
                    (now(), self.role(manager)["thread_id"], evidence, delivery))
        with self.db:
            self.db.execute(
                "UPDATE messages SET handled_at=?,handled_by_thread=?,handling_note=? "
                "WHERE sender=? AND recipient=? AND kind='runtime_settled' AND handled_at IS NULL",
                (now(), self.role(manager)["thread_id"], evidence, role, manager))
        if not events.pending(self, manager):
            events.cancel_notifications(self, manager, rpc)
        return self.role(role)

    @serialized
    def takeover(self, role, thread_id, rpc):
        record = self.role(role)
        if record["state"] == "accepted":
            raise ValueError("Task already accepted; cannot take over a completed goal")
        current = os.environ.get("CODEX_THREAD_ID")
        if current and current != thread_id:
            raise ValueError("Takeover must be performed by the successor thread or a human terminal")
        if thread_id == record['thread_id']:
            return {'previous_thread': record['thread_id'], 'role': record}
        if self.db.execute('SELECT 1 FROM roles WHERE thread_id=?', (thread_id,)).fetchone():
            raise ValueError('Successor thread is already bound to a role')
        handoff = json.loads(record['handoff']) if record['handoff'] else {}
        if handoff and handoff['thread_id'] not in (None, thread_id):
            raise ValueError('Use the original recorded successor')
        if handoff and not handoff['thread_id'] and handoff['result_path']:
            raise ValueError('Inspect the original handoff creation result before takeover')
        previous = closeout.require_transfer(self, role, rpc)
        if (previous['turn'] or {}).get('status') == 'interrupted':
            with self.db:
                self.db.execute('UPDATE roles SET paused=1,pause_reason=? WHERE id=? AND paused=0',
                                ('native interrupted turn ' + previous['turn']['id'], role))
            events.cancel_tree(self, role, rpc)
        info = rpc.call("thread/read", {"threadId": thread_id, "includeTurns": False})["thread"]
        self.remember_runtime(thread_id, rpc.for_thread(thread_id).socket_path)
        # An archived old thread with pending input must be explicitly unarchived
        # (without resume) for cleanup. A failure must leave the binding unchanged.
        events.cancel_notifications(self, role, rpc, old_thread=record["thread_id"])
        closeout.require_transfer(self, role, rpc)
        with self.db:
            self.db.execute("UPDATE roles SET thread_id=?,cwd=?,updated_at=? WHERE id=?",
                            (info["id"], info["cwd"], now(), role))
            if handoff and not handoff['thread_id']:
                # A user-created successor has no create-result file to defer.
                handoff['thread_id'] = thread_id
                self.db.execute('UPDATE roles SET handoff=? WHERE id=?', (encoded(handoff), role))
        if handoff and not handoff.get('result_path'):
            events.clear_handoff(self, role, rpc, record['thread_id'], thread_id)
        events.push(self, role, rpc)
        return {"previous_thread": record["thread_id"], "role": self.role(role)}

    def reconcile(self, key, rpc):
        instruction = self.instruction(key)
        self.child(instruction["sender"], instruction["recipient"])
        if instruction["transport"] != "unknown":
            return instruction
        marker = f"[role-mailbox instruction {key}]"
        cursor = None
        while True:
            page = rpc.call("thread/turns/list", {"threadId": instruction["thread_id"], "limit": 10,
                "itemsView": "notLoaded", "sortDirection": "desc", "cursor": cursor})
            for turn in page["data"]:
                if turn["id"] == instruction["baseline_turn"] and instruction["method"] == "turn/start":
                    return instruction
                item_cursor = None
                while True:
                    items = rpc.call("thread/items/list", {"threadId": instruction["thread_id"],
                        "turnId": turn["id"], "limit": 50, "cursor": item_cursor})
                    for entry in items["data"]:
                        item = entry["item"]
                        if item["type"] == "userMessage" and any(
                                c.get("text", "").startswith(marker + "\n") for c in item["content"]):
                            with self.db:
                                self.db.execute("UPDATE instructions SET transport='accepted',turn_id=?,error=NULL,updated_at=? WHERE id=?",
                                                (turn["id"], now(), key))
                            return self.instruction(key)
                    item_cursor = items.get("nextCursor")
                    if not item_cursor:
                        break
                if turn["id"] == instruction["baseline_turn"]:
                    return instruction
            cursor = page.get("nextCursor")
            if not cursor:
                return instruction  # Absence is not proof of rejection; never resend.


def settle(store, manager, message_id, rpc, deadline):
    """Observe one reported closing turn without locking, accepting or activating."""
    message = store.one('SELECT * FROM messages WHERE id=?', (message_id,))
    role = store.child(manager, message['sender'])
    if message['recipient'] != manager or message['kind'] not in ('delivered', 'decision'):
        raise ValueError('Settle requires a delivered/decision message to its direct manager')
    thread_id, turn_id, observed = role['thread_id'], None, None
    expected = 'delivered' if message['kind'] == 'delivered' else 'needs_decision'
    while True:
        role = store.child(manager, message['sender'])
        if reason := events.local_gate(store, role['id']):
            return {'state': 'held', 'reason': reason, 'message_id': message_id}
        latest = store.one("SELECT id,handled_at FROM messages WHERE sender=? AND kind IN "
                           "('delivered','decision','blocked','checkpoint') ORDER BY id DESC LIMIT 1",
                           (role['id'],))
        if role['thread_id'] != thread_id or role['state'] != expected or latest['id'] != message_id:
            return {'state': 'changed', 'message_id': message_id}
        if expected == 'needs_decision' and latest['handled_at'] is not None:
            return {'state': 'handled', 'message_id': message_id}
        if time.monotonic() >= deadline:
            return {'state': 'pending', 'timed_out': True, 'message_id': message_id, 'live': observed}
        observed = snapshot(rpc, thread_id)
        turn = observed['turn'] or {}
        if observed['cwd'] != role['cwd'] or (turn_id is not None and turn.get('id') != turn_id):
            return {'state': 'changed', 'message_id': message_id, 'live': observed}
        turn_id = turn.get('id')
        if observed['runtime']['type'] == 'systemError' or turn.get('status') in ('failed', 'interrupted') or turn.get('error'):
            return {'state': 'failed', 'message_id': message_id, 'live': observed}
        if turn.get('status') == 'completed' and observed['runtime']['type'] in ('idle', 'notLoaded'):
            queued = events.queued(rpc, thread_id)
            return {'state': 'pending' if queued else 'settled', 'timed_out': False,
                    'message_id': message_id, 'live': observed, 'queued_count': len(queued)}
        time.sleep(max(0, min(2, deadline - time.monotonic())))


def wait(store, role, seconds):
    """Linux inotify blocks on local commits, with no model or App Server polling."""
    libc = ctypes.CDLL(None, use_errno=True)
    fd = libc.inotify_init1(os.O_CLOEXEC | os.O_NONBLOCK)
    if fd < 0:
        raise OSError(ctypes.get_errno(), "inotify_init1")
    try:
        if libc.inotify_add_watch(fd, os.fsencode(store.path.parent), 0x00000FCE) < 0:
            raise OSError(ctypes.get_errno(), "inotify_add_watch")
        deadline = time.monotonic() + seconds
        while True:
            messages = store.inbox(role, attention=True)
            if messages:
                return {"messages": messages, "timed_out": False}
            remaining = deadline - time.monotonic()
            if remaining <= 0 or not select.select([fd], [], [], remaining)[0]:
                return {"messages": [], "timed_out": True}
            os.read(fd, 65536)
    finally:
        os.close(fd)


def main():
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument("--db", type=Path, default=project_root() / ".local/role-mailbox/state.sqlite3")
    sub = parser.add_subparsers(dest="cmd", required=True)
    sub.add_parser("init")
    sub.add_parser("migrate", help="Add event/runtime/review schema; pause only pre-event legacy roles")
    p = sub.add_parser('bind-runtime', help='Enroll a legacy project thread from its own App Server; no task or queue changes')
    p.add_argument('--thread', required=True)
    p = sub.add_parser('settle', help='Observe a reported closing turn once, silently, for at most 60 seconds')
    p.add_argument('--from', dest='sender', required=True)
    p.add_argument('--message', type=int, required=True)
    p = sub.add_parser('finish-handoff', help='Take over and verify archive of the original predecessor; no creation or resend')
    p.add_argument('--file', type=Path, required=True, help='Original create --successor result')
    p = sub.add_parser('defer-handoff', help='Let the existing checker continue one original Role handoff')
    p.add_argument('--file', type=Path, required=True, help='Original verified create --successor result')
    p.add_argument('--release', action='store_true', help='Predecessor or direct manager confirms duties and writes handed over')
    p.add_argument('--evidence', help='Existing handover evidence; required with --release')
    p = sub.add_parser("check", help="One model-free runtime/delivery check")
    p.add_argument("--quiet", action="store_true", help="Print only new problems")
    p = sub.add_parser("rpc", help="Existing App Server lifecycle operations; JSON file input, no retries")
    p.add_argument("method")
    p.add_argument("--file", required=True, help="JSON parameters file, or - for stdin")
    p.add_argument('--runtime-thread', help='Use this enrolled thread service for RPCs without threadId, such as thread/list')
    p = sub.add_parser("register")
    p.add_argument("--role", required=True)
    p.add_argument("--kind", choices=["Supervisor", "PM", "Reviewer", "Worker"], required=True)
    p.add_argument("--parent")
    p.add_argument("--thread", required=True)
    p.add_argument("--goal", required=True)
    p.add_argument("--contract", required=True)
    p.add_argument('--review-scope', type=Path, help='Creator-granted Reviewer since/until JSON file')
    p = sub.add_parser("create", help="Create, register and start a Role on one App Server connection")
    p.add_argument("--file", required=True, help="JSON request with role/kind/parent/goal/contract/create/start")
    p.add_argument("--result", type=Path, required=True, help="New durable result file; never reused")
    p.add_argument("--successor", action="store_true",
                   help="Create an unregistered successor for an existing Role; JSON needs role/create/start")
    p = sub.add_parser("send")
    p.add_argument("--from", dest="sender", required=True)
    p.add_argument("--to", required=True)
    p.add_argument("--id", required=True, help="Stable instruction ID; same ID never sends twice")
    p.add_argument("--file", required=True, help="UTF-8 instruction file, or - for stdin")
    p.add_argument("--model", help="Target model selected by current DELIVERY")
    p.add_argument("--effort", help="Target effort selected by current DELIVERY")
    p = sub.add_parser("ack")
    p.add_argument("--role", required=True)
    p.add_argument("--id", required=True)
    p.add_argument("--stage", choices=["received", "handled"], required=True)
    p.add_argument("--summary", required=True)
    p = sub.add_parser("report")
    p.add_argument("--role", required=True)
    p.add_argument("--kind", choices=["status", "blocked", "decision", "delivered", "checkpoint"], required=True)
    p.add_argument("--phase", required=True)
    p.add_argument("--summary", required=True)
    p.add_argument("--evidence", action="append", default=[])
    p.add_argument("--wait-for", choices=("user-decision", "external-input"),
                   help="Root project wait: a reserved user decision or an unavailable external input")
    p.add_argument("--remaining-work", help="Why the outstanding user outcome depends on this input")
    p = sub.add_parser('request-handoff', help='Record a concrete risk decision before creating its successor')
    p.add_argument('--from', dest='sender', required=True)
    p.add_argument('--role', required=True)
    p.add_argument('--reason', required=True)
    p.add_argument('--evidence', action='append', required=True)
    p.add_argument('--mode', choices=['auto', 'manual'], required=True)
    for name in ("status", "inbox", "outbox", "instructions", "wait", "handle", "accept", "close", "takeover", "attention", "push", "pause", "unpause", "notifications", "review-evidence"):
        p = sub.add_parser(name)
        p.add_argument("--role", required=True)
        if name == "status":
            p.add_argument("--viewer", required=True)
            p.add_argument("--live", action="store_true", help="Read runtime/latest turn without chat items")
        if name == "wait":
            p.add_argument("--seconds", type=float, default=600,
                           help="Event wait deadline (default: 600s); ordinary status/receipts do not return")
        if name in ('inbox', 'outbox'):
            view = p.add_mutually_exclusive_group()
            view.add_argument('--current', action='store_true', default=True,
                              help=('Default: all unhandled messages with current task state' if name == 'inbox' else
                                    'Default: omit settled instruction history; keep unfinished tasks and uncertain receipts'))
            view.add_argument('--all', dest='current', action='store_false',
                              help=('All unhandled messages without current task-state annotation' if name == 'inbox' else
                                    'Include settled instruction history'))
        if name == "handle":
            p.add_argument("--message", type=int, required=True)
            p.add_argument("--note", required=True)
        if name in ("accept", "close"):
            p.add_argument("--from", dest="sender", required=True)
            p.add_argument("--delivery", type=int, required=True)
            p.add_argument("--evidence", required=True, help="Manager's actual review evidence reference")
        if name == "takeover":
            p.add_argument("--thread", required=True)
        if name in ("pause", "unpause"):
            p.add_argument("--from", dest="sender", required=True)
        if name == "pause":
            p.add_argument("--reason", required=True)
    p = sub.add_parser("reconcile")
    p.add_argument("--id", required=True)
    args = parser.parse_args()
    if args.cmd == "rpc":
        params = json.load(sys.stdin) if args.file == "-" else json.loads(Path(args.file).read_text())
        store = Store(args.db) if args.db.exists() else None
        try:
            with RoutedRPC(store.runtime_for if store else lambda _: None, RPC) as rpc:
                if args.method in ("thread/archive", "turn/interrupt") and store:
                    with store.lock():
                        if args.method == 'thread/archive':
                            require_inactive(rpc, params['threadId'], 'archive')
                        row = store.db.execute("SELECT * FROM roles WHERE thread_id=?", (params["threadId"],)).fetchone()
                        if row:
                            current = os.environ.get("CODEX_THREAD_ID")
                            manager = row["id"] if not current or current == row["thread_id"] else row["parent"]
                            events.pause(store, row["id"], manager, args.method, rpc)
                            if args.method == 'thread/archive':
                                require_inactive(rpc, params['threadId'], 'archive')
                        result = rpc.call(args.method, params)
                else:
                    if args.runtime_thread and params.get('threadId', args.runtime_thread) != args.runtime_thread:
                        raise ValueError('runtime-thread must match the target threadId')
                    connection = rpc.for_thread(args.runtime_thread) if args.runtime_thread else rpc
                    result = connection.call(args.method, params)
        finally:
            if store:
                store.db.close()
    elif args.cmd == "init":
        args.db.parent.mkdir(parents=True, exist_ok=True)
        # Explicit initialization; never overwrite an existing mailbox.
        fd = os.open(args.db, os.O_CREAT | os.O_EXCL | os.O_WRONLY, 0o600)
        os.close(fd)
        with sqlite3.connect(args.db) as db:
            db.executescript(SCHEMA)
        result = {"db": str(args.db.resolve())}
    else:
        store = Store(args.db)
        try:
            if args.cmd == 'bind-runtime':
                with RPC() as rpc:
                    result = store.bind_runtime(args.thread, rpc)
            elif args.cmd in ("create", "register", "send", "takeover", "reconcile"):
                with RoutedRPC(store.runtime_for, RPC) as rpc:
                    if args.cmd == "create":
                        request = json.load(sys.stdin) if args.file == "-" else json.loads(Path(args.file).read_text())
                        result = store.create(request, args.result, rpc, args.successor)
                    elif args.cmd == "register":
                        scope = json.loads(args.review_scope.read_text()) if args.review_scope else None
                        result = store.register(args.role, args.kind, args.parent, args.thread, args.goal, args.contract, rpc, scope)
                    elif args.cmd == "send":
                        body = sys.stdin.read() if args.file == "-" else Path(args.file).read_text()
                        if not body.strip():
                            raise ValueError("Instruction cannot be empty")
                        result = store.send(args.sender, args.to, args.id, body, rpc, args.model, args.effort)
                    elif args.cmd == "takeover":
                        result = store.takeover(args.role, args.thread, rpc)
                    else:
                        result = store.reconcile(args.id, rpc)
            elif args.cmd == "ack":
                result = store.ack(args.role, args.id, args.stage, args.summary)
            elif args.cmd == 'request-handoff':
                result = store.request_handoff(args.sender, args.role, args.reason, args.evidence, args.mode)
                try:
                    with RoutedRPC(store.runtime_for, RPC) as rpc:
                        result['notification'] = events.push(store, result['recipient'], rpc)
                except (RuntimeError, OSError) as error:
                    result['notification'] = {'state': 'held', 'reason': str(error)}
            elif args.cmd == "report":
                result = store.report(args.role, args.kind, args.phase, args.summary, args.evidence,
                                      args.wait_for, args.remaining_work)
                if result["message_id"] and not events.local_gate(store, result["role"]["parent"]):
                    # The report is durable even if connecting or delivery fails.
                    try:
                        with RoutedRPC(store.runtime_for, RPC) as rpc:
                            result["notification"] = events.push(store, result["role"]["parent"], rpc)
                    except (RuntimeError, OSError) as error:
                        result["notification"] = {"state": "held", "reason": str(error)}
            elif args.cmd == "migrate":
                result = store.migrate()
            elif args.cmd in ("check", "push", "pause"):
                with RoutedRPC(store.runtime_for, RPC) as rpc:
                    if args.cmd == "check":
                        result = events.check(store, rpc)
                        if args.quiet and not result["problems"]:
                            return 0
                    elif args.cmd == "pause":
                        result = events.pause(store, args.role, args.sender, args.reason, rpc)
                    else:
                        store.actor(args.role)
                        result = events.push(store, args.role, rpc)
            elif args.cmd == "unpause":
                result = events.unpause(store, args.role, args.sender)
            elif args.cmd == "attention":
                result = events.attention(store, args.role)
            elif args.cmd == 'notifications':
                store.actor(args.role)
                result = [dict(r) for r in store.db.execute('SELECT * FROM notifications WHERE recipient=? ORDER BY created_at', (args.role,))]
            elif args.cmd == "status":
                if args.live:
                    with RoutedRPC(store.runtime_for, RPC) as rpc:
                        result = store.status(args.viewer, args.role, rpc)
                else:
                    result = store.status(args.viewer, args.role)
            elif args.cmd == 'review-evidence':
                result = store.review_evidence(args.role)
            elif args.cmd == "inbox":
                result = store.inbox(args.role, current=args.current)
            elif args.cmd == "instructions":
                result = store.instructions(args.role)
            elif args.cmd == "outbox":
                store.actor(args.role)
                columns = 'id,recipient,thread_id,transport,method,turn_id,error,receipt,updated_at'
                if args.current:
                    columns += ', (SELECT state FROM roles WHERE id=instructions.recipient) AS task_state'
                sql = 'SELECT ' + columns + ' FROM instructions WHERE sender=?'
                if args.current:
                    sql += (" AND (transport!='accepted' OR receipt IS NULL OR receipt!='handled' "
                            "OR EXISTS (SELECT 1 FROM roles r WHERE r.id=instructions.recipient "
                            "AND r.state!='accepted'))")
                result = [dict(r) for r in store.db.execute(sql + ' ORDER BY created_at', (args.role,))]
            elif args.cmd == "wait":
                result = wait(store, args.role, args.seconds)
            elif args.cmd == 'settle':
                with RoutedRPC(store.runtime_for, RPC, deadline=time.monotonic() + 60) as rpc:
                    try:
                        result = settle(store, args.sender, args.message, rpc, rpc.deadline)
                    except (OSError, RuntimeError) as error:
                        if time.monotonic() < rpc.deadline:
                            raise
                        result = {'state': 'pending', 'timed_out': True, 'message_id': args.message,
                                  'observation_error': str(error)}
            elif args.cmd == "handle":
                result = store.handle(args.role, args.message, args.note)
            elif args.cmd == "accept":
                result = store.accept(args.sender, args.role, args.delivery, args.evidence)
            elif args.cmd in ('close', 'finish-handoff', 'defer-handoff'):
                with RoutedRPC(store.runtime_for, RPC) as rpc:
                    if args.cmd == 'close':
                        result = closeout.close(store, args.sender, args.role, args.delivery, args.evidence, rpc)
                    elif args.cmd == 'defer-handoff':
                        result = store.defer_handoff(json.loads(args.file.read_text()), args.file, rpc, args.release, args.evidence)
                    else:
                        result = closeout.finish_handoff(store, json.loads(args.file.read_text()), rpc, args.file)
        finally:
            store.db.close()
    # Write receipts confirm the operation; full text stays in the read surfaces.
    if args.cmd in ('report', 'request-handoff'):
        handoff = result['role']['handoff']
        result['role'] = {key: result['role'][key] for key in
                          ('id', 'parent', 'thread_id', 'state', 'phase', 'paused', 'updated_at')}
        if handoff:
            result['role']['handoff'] = json.loads(handoff)
    elif args.cmd == 'send':
        result = {key: value for key, value in result.items() if key != 'body'}
    elif args.cmd == 'handle':
        result = {key: value for key, value in result.items() if key not in ('summary', 'evidence')}
    print(encoded(result))
    if isinstance(result, dict) and result.get("stage") in ("pending", "thread_created", "registered", "turn_started_unverified"):
        return 2
    if isinstance(result, dict) and result.get("transport") in ("unknown", "not_sent", "rejected"):
        return 2
    return 0


if __name__ == "__main__":
    try:
        sys.exit(main())
    except (ValueError, RuntimeError, OSError, sqlite3.Error) as error:
        print(encoded({"error": str(error)}), file=sys.stderr)
        sys.exit(1)
