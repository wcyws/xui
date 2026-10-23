import json
import os
from pathlib import Path
import sqlite3
import shutil
import subprocess
import sys
import tempfile
import time
import unittest
from contextlib import redirect_stdout
from io import StringIO
from unittest.mock import patch

from mailbox import SCHEMA, Store, main, wait


class Server:
    """Only protocol edge cases are simulated; persistence and wait use real OS/SQLite."""
    socket_path = 'test-native'

    def for_thread(self, _):
        return self

    def __init__(self):
        self.calls = []
        self.running = False
        self.archived = False
        self.fail_read = False
        self.lose_reply = False
        self.prompt = ""

    def call(self, method, params):
        self.calls.append((method, params))
        if method == "thread/read":
            if self.fail_read:
                raise TimeoutError("read timed out")
            return {"thread": {"id": params["threadId"], "cwd": "/tmp/test-role",
                               "status": {"type": "active" if self.running else "idle"},
                               "model": "caller-model", "reasoningEffort": "high"}}
        if method == "thread/list":
            return {"data": [] if self.archived else [{"id": "pm-thread"}], "nextCursor": None}
        if method == "thread/turns/list":
            return {"data": [{"id": "steered" if self.running else "old", "status": "inProgress" if self.running else "completed"}], "nextCursor": None}
        if method in ("turn/start", "turn/steer"):
            self.prompt = params["input"][0]["text"]
            if self.lose_reply:
                raise TimeoutError("reply lost")
            return {"turnId": "steered"} if method == "turn/steer" else {"turn": {"id": "new"}}
        if method == "thread/queue/list":
            return {"data": []}
        if method == "thread/items/list":
            return {"data": [{"turnId": "steered", "item": {"type": "userMessage", "content": [{"type": "text", "text": self.prompt}]}}], "nextCursor": None}
        raise AssertionError("Unexpected method " + method)


class CreationServer:
    socket_path = 'test-native'

    def for_thread(self, _):
        return self

    def __init__(self, db, rollout):
        self.db = db
        self.rollout = rollout
        self.calls = []
        self.connections = 0
        self.lose_turn_reply = False
        self.empty_turn_id = False
        self.materialize_rollout = True
        self.expected_role = "W"
        self.expected_binding = "new-thread"

    def __enter__(self):
        self.connections += 1
        return self

    def __exit__(self, *_):
        pass

    def call(self, method, params):
        self.calls.append(method)
        if method == "thread/start":
            return {"thread": {"id": "new-thread", "path": str(self.rollout)},
                    "cwd": params["cwd"], "model": params["model"],
                    "reasoningEffort": params["config"]["model_reasoning_effort"],
                    "approvalPolicy": params["approvalPolicy"],
                    "sandbox": {"type": "dangerFullAccess"}}
        if method == "thread/read":
            return {"thread": {"id": params["threadId"], "cwd": "/tmp/test-role", "status": {"type": "idle"}}}
        if method == "thread/turns/list":
            return {"data": [{"id": "previous-turn", "status": "completed", "error": None}]}
        if method == "thread/list":
            return {"data": []}
        if method == "thread/queue/list":
            return {"data": []}
        if method == "turn/start":
            with sqlite3.connect(self.db) as db:
                assert db.execute("SELECT thread_id FROM roles WHERE id=?", (self.expected_role,)).fetchone() == (self.expected_binding,)
            if self.lose_turn_reply:
                raise TimeoutError("turn reply lost")
            if self.materialize_rollout:
                self.rollout.write_text("{}\n")
            return {"turn": {"id": "" if self.empty_turn_id else "first-turn"}}
        raise AssertionError("Unexpected method " + method)


class MailboxTests(unittest.TestCase):
    def setUp(self):
        self.env = patch.dict(os.environ)
        self.env.start()
        os.environ.pop("CODEX_THREAD_ID", None)  # Emulate a human terminal, not another role.
        self.temp = tempfile.TemporaryDirectory()
        self.path = Path(self.temp.name) / "mail.sqlite3"
        with sqlite3.connect(self.path) as db:
            db.executescript(SCHEMA)
        self.store = Store(self.path)
        self.server = Server()
        self.store.register("S", "Supervisor", None, "s-thread", "test", "contract.md", self.server)
        self.store.register("P", "PM", "S", "pm-thread", "A then B", "contract.md", self.server)
        self.server.calls.clear()

    def tearDown(self):
        self.store.db.close()
        self.temp.cleanup()
        self.env.stop()

    def test_dispatch_and_receipt_are_separate_and_no_repeat(self):
        sent = self.store.send("S", "P", "priority-1", "A first", self.server)
        self.assertEqual((sent["transport"], sent["method"], sent["receipt"]), ("accepted", "turn/start", None))
        self.assertEqual(self.store.role("P")["state"], "working")
        count = len(self.server.calls)
        self.store.send("S", "P", "priority-1", "A first", self.server)
        self.assertEqual(len(self.server.calls), count)
        self.store.ack("P", "priority-1", "handled", "A executing; B not started")
        self.assertEqual(self.store.inbox("S")[0]["instruction_id"], "priority-1")
        self.assertEqual(self.store.role("P")["state"], "working")
        for method, params in self.server.calls:
            if method == "thread/read":
                self.assertFalse(params["includeTurns"])
            if method == "thread/turns/list":
                self.assertEqual(params["itemsView"], "notLoaded")

    def test_running_turn_steer_and_unknown_reconciliation(self):
        self.server.running = True
        self.server.lose_reply = True
        sent = self.store.send("S", "P", "priority-2", "A first", self.server)
        self.assertEqual(sent["transport"], "unknown")
        method, params = self.server.calls[-1]
        self.assertEqual((method, params["threadId"], params["expectedTurnId"]), ("turn/steer", "pm-thread", "steered"))
        result = self.store.reconcile("priority-2", self.server)
        self.assertEqual((result["transport"], result["turn_id"], result["receipt"]), ("accepted", "steered", None))
        self.store.send("S", "P", "priority-2", "A first", self.server)
        self.assertEqual(sum(m.startswith("turn/") for m, _ in self.server.calls), 1)

    def test_query_failure_does_not_send_or_replace(self):
        self.server.fail_read = True
        result = self.store.send("S", "P", "unreadable", "A first", self.server)
        self.assertEqual(result["transport"], "not_sent")
        self.assertEqual([m for m, _ in self.server.calls], ["thread/read"])
        self.assertEqual(self.store.role("P")["thread_id"], "pm-thread")

    def test_archived_thread_is_not_resumed(self):
        self.server.archived = True
        result = self.store.send("S", "P", "archived", "A first", self.server)
        self.assertEqual(result["transport"], "not_sent")
        self.assertNotIn("thread/resume", [m for m, _ in self.server.calls])
        self.assertFalse(any(m.startswith("turn/") for m, _ in self.server.calls))

    def test_quiet_receipts_and_status_but_wait_wakes_for_block(self):
        self.store.send("S", "P", "quiet", "A first", self.server)
        self.store.ack("P", "quiet", "received", "Got instruction")
        self.store.report("P", "status", "working", "A running", [])
        self.assertTrue(wait(self.store, "S", 0.05)["timed_out"])
        process = subprocess.Popen([sys.executable, str(Path(__file__).with_name("mailbox.py")),
            "--db", str(self.path), "wait", "--role", "S", "--seconds", "3"], stdout=subprocess.PIPE, text=True)
        time.sleep(0.2)
        self.assertIsNone(process.poll())
        self.store.report("P", "blocked", "waiting", "Missing test value", [])
        output, _ = process.communicate(timeout=3)
        result = json.loads(output)
        self.assertEqual([m["kind"] for m in result["messages"]], ["blocked"])
        self.assertFalse(result["timed_out"])

    def test_wait_decision_and_delivery_for_each_manager_without_replaying_handled(self):
        self.store.register("W", "Worker", "P", "w-thread", "test", "contract.md", self.server)
        for manager, child in (("S", "P"), ("P", "W")):
            for kind in ("decision", "delivered"):
                with self.subTest(manager=manager, kind=kind):
                    with subprocess.Popen([sys.executable, str(Path(__file__).with_name("mailbox.py")),
                            "--db", str(self.path), "wait", "--role", manager],
                            stdout=subprocess.PIPE, text=True) as process:
                        try:
                            self.store.report(child, "status", "working", "ordinary progress", [])
                            with self.assertRaises(subprocess.TimeoutExpired):
                                process.communicate(timeout=0.2)
                            report = self.store.report(child, kind, "ready", "Action needed", ["result.md"])
                            output, _ = process.communicate(timeout=3)
                            result = json.loads(output)
                            self.assertFalse(result["timed_out"])
                            self.assertEqual([m["id"] for m in result["messages"]], [report["message_id"]])
                            self.store.handle(manager, report["message_id"], "Handled original event")
                            self.assertTrue(wait(self.store, manager, 0.02)["timed_out"])
                        finally:
                            if process.poll() is None:
                                process.kill()
                                process.communicate()

    def test_reopen_and_takeover_preserve_unhandled_messages(self):
        result = self.store.report("P", "decision", "waiting", "Choose test value", ["contract.md"])
        self.store.db.close()
        self.store = Store(self.path)
        self.store.takeover("S", "successor-thread", self.server)
        messages = self.store.inbox("S")
        self.assertEqual(messages[0]["id"], result["message_id"])
        self.assertEqual(self.store.role("P")["thread_id"], "pm-thread")
        self.store.handle("S", messages[0]["id"], "Use value 7")
        self.assertEqual(self.store.inbox("S"), [])

    def test_delivery_requires_explicit_manager_acceptance(self):
        result = self.store.report("P", "delivered", "ready", "A done, B not started", ["result.json"])
        self.assertEqual(self.store.role("P")["state"], "delivered")
        self.store.handle("S", result["message_id"], "read only")
        self.assertEqual(self.store.role("P")["state"], "delivered")
        self.store.accept("S", "P", result["message_id"], "review.md", self.server)
        self.assertEqual(self.store.role("P")["state"], "accepted")

    def test_review_scope_creation_and_read_only_cli_with_carry_in(self):
        scope = {'since': '2000-01-02T00:00:00+00:00', 'until': '2000-01-03T00:00:00+00:00'}
        request = self.create_request()
        request.update(role='R', kind='Reviewer', parent='S', review_scope=scope)
        server = CreationServer(self.path, Path(self.temp.name) / 'review-rollout.jsonl')
        server.expected_role = 'R'
        os.environ['CODEX_THREAD_ID'] = 's-thread'
        code, created = self.invoke_create(request, server, Path(self.temp.name) / 'review-created.json')
        self.assertEqual((code, created['stage']), (0, 'turn_started'))
        self.assertEqual(json.loads(self.store.role('R')['review_scope']), scope)
        for key, created_at, handled_at in [('old-done', '2000-01-01', '2000-01-01'),
                                           ('carry', '2000-01-01', None),
                                           ('in-range', '2000-01-02', '2000-01-02'),
                                           ('future', '2000-01-04', None)]:
            mid = self.store.message('P', 'S', 'checkpoint', key)
            self.store.db.execute('UPDATE messages SET created_at=?,handled_at=? WHERE id=?',
                                  (created_at, handled_at, mid))
        self.store.message('P', 'R', 'decision', 'unrelated recipient')
        for key, created_at, receipt in [('old-done', '2000-01-01', 'handled'),
                                        ('carry', '2000-01-01', None),
                                        ('in-range', '2000-01-02', 'received'),
                                        ('future', '2000-01-04', None)]:
            self.store.db.execute('INSERT INTO instructions(id,sender,recipient,thread_id,body,created_at,updated_at,receipt) '
                                  'VALUES(?,?,?,?,?,?,?,?)',
                                  (key, 'S', 'P', 'pm-thread', key, created_at, created_at, receipt))
        self.store.db.commit()
        before = list(self.store.db.iterdump())
        os.environ['CODEX_THREAD_ID'] = created['thread_id']
        output = StringIO()
        with patch.object(sys, 'argv', ['mailbox', '--db', str(self.path), 'review-evidence', '--role', 'R']), \
                patch('mailbox.RPC', side_effect=AssertionError('Read must not call native RPC')), redirect_stdout(output):
            self.assertEqual(main(), 0)
        result = json.loads(output.getvalue())
        self.assertEqual(result['subject'], 'S')
        self.assertEqual([m['summary'] for m in result['messages']], ['carry', 'in-range'])
        self.assertEqual([i['id'] for i in result['instructions']], ['carry', 'in-range'])
        self.assertEqual(list(self.store.db.iterdump()), before)

    def test_review_equivalent_timezone_formats_return_the_same_evidence(self):
        mid = self.store.message('P', 'S', 'checkpoint', 'in range')
        self.store.db.execute('UPDATE messages SET created_at=? WHERE id=?', ('2000-01-02T12:00:00Z', mid))
        self.store.db.execute('INSERT INTO instructions(id,sender,recipient,thread_id,body,created_at,updated_at) '
                              'VALUES(?,?,?,?,?,?,?)',
                              ('in-range', 'S', 'P', 'pm-thread', 'review', '2000-01-02', '2000-01-02'))
        self.store.db.commit()
        for role, offset in [('R1', '+00:00'), ('R2', '+0000')]:
            scope = {'since': '2000-01-02T00:00:00' + offset, 'until': '2000-01-03T00:00:00' + offset}
            with self.subTest(offset=offset):
                os.environ['CODEX_THREAD_ID'] = 's-thread'
                self.store.register(role, 'Reviewer', 'S', role + '-thread', 'review', 'contract', self.server, scope)
                os.environ['CODEX_THREAD_ID'] = role + '-thread'
                evidence = self.store.review_evidence(role)
                self.assertEqual([m['id'] for m in evidence['messages']], [mid])
                self.assertEqual([i['id'] for i in evidence['instructions']], ['in-range'])
                self.assertEqual(evidence['scope'], scope)

    def test_review_requires_grant_and_actor_and_preserves_existing_permissions(self):
        scope = {'since': '2000-01-01T00:00:00Z', 'until': '2000-01-03T00:00:00Z'}
        self.store.register('R', 'Reviewer', 'S', 'r-thread', 'review', 'contract', self.server, scope)
        self.store.register('R2', 'Reviewer', 'S', 'r2-thread', 'ordinary', 'contract', self.server)
        for actor, target in [('r2-thread', 'R2'), ('pm-thread', 'P'), ('r2-thread', 'R')]:
            with self.subTest(actor=actor, target=target), patch.dict(os.environ, CODEX_THREAD_ID=actor):
                with self.assertRaises(ValueError):
                    self.store.review_evidence(target)
        os.environ['CODEX_THREAD_ID'] = 'r-thread'
        for call in (lambda: self.store.status('R', 'S'), lambda: self.store.inbox('S'),
                     lambda: self.store.child('R', 'P')):
            with self.assertRaises(ValueError):
                call()
        self.store.db.execute("UPDATE roles SET paused=1 WHERE id='S'")
        self.store.db.commit()
        self.store.review_evidence('R')
        self.assertEqual(self.store.role('S')['paused'], 1)

    def test_review_invalid_grant_rejected_before_native_creation(self):
        for kind, scope in [('Worker', {'since': '2000-01-01T00:00:00Z', 'until': '2000-01-02T00:00:00Z'}),
                            ('Reviewer', {'since': '2000-01-02T00:00:00Z', 'until': '2000-01-01T00:00:00Z'}),
                            ('Reviewer', {'since': '2000-01-01', 'until': '2000-01-02'}),
                            ('Reviewer', {'since': '2000-01-01T00:00:00Z', 'until': '2999-01-01T00:00:00Z'})]:
            request = self.create_request()
            request.update(kind=kind, parent='S' if kind == 'Reviewer' else 'P', review_scope=scope)
            server = CreationServer(self.path, Path(self.temp.name) / 'unused.jsonl')
            with self.subTest(kind=kind, scope=scope), self.assertRaises(ValueError):
                self.invoke_create(request, server, Path(self.temp.name) / 'never-created.json')
            self.assertEqual(server.calls, [])

    def test_review_migration_and_takeover_keep_grant_and_original_state(self):
        old = Path(self.temp.name) / 'before-review.sqlite3'
        with sqlite3.connect(old) as db:
            db.executescript(SCHEMA.replace(' ,review_scope TEXT\n', ''))
            db.execute("INSERT INTO roles(id,kind,thread_id,cwd,goal,contract_ref,updated_at,paused,check_error) "
                       "VALUES('S','Supervisor','s','/test','old goal','contract','old',1,'old error')")
        store = Store(old)
        try:
            before = store.role('S')
            self.assertTrue(store.migrate()['migrated'])
            self.assertEqual({k: store.role('S')[k] for k in before}, before)
            self.assertIsNone(store.role('S')['review_scope'])
            self.assertFalse(store.migrate()['migrated'])
        finally:
            store.db.close()
        scope = {'since': '2000-01-01T00:00:00Z', 'until': '2000-01-03T00:00:00Z'}
        self.store.register('R', 'Reviewer', 'S', 'r-thread', 'review', 'contract', self.server, scope)
        self.store.takeover('R', 'r-successor', self.server)
        os.environ['CODEX_THREAD_ID'] = 'r-successor'
        self.assertEqual(self.store.review_evidence('R')['scope'], scope)
        request = self.create_request()
        request.update(role='R', review_scope=scope)
        os.environ['CODEX_THREAD_ID'] = 's-thread'
        with self.assertRaises(ValueError):
            self.store.create(request, Path(self.temp.name) / 'no-second-grant.json', self.server, successor=True)

    def test_status_separates_history_from_current_binding_without_erasing_it(self):
        self.store.db.execute("UPDATE roles SET goal='old goal',summary='current result',check_error='old 503',"
                              "anomaly_key='old turn' WHERE id='P'")
        self.store.db.commit()
        before = self.store.role('P')
        status = self.store.status('S', 'P', self.server)
        self.assertEqual(status['registration']['goal'], 'old goal')
        self.assertEqual(status['role']['summary'], 'current result')
        self.assertNotIn('check_error', status['role'])
        self.assertEqual(status['diagnostics']['last_check_error'], 'old 503')
        self.assertEqual(status['live']['turn']['status'], 'completed')
        self.assertEqual(self.store.role('P'), before)
        self.store.takeover('P', 'new-pm', self.server)
        self.assertEqual(self.store.status('S', 'P', self.server)['live']['thread_id'], 'new-pm')
        self.store.db.execute("UPDATE roles SET paused=1 WHERE id='P'")
        self.store.db.commit()
        without_live = self.store.status('S', 'P')
        self.assertNotIn('live', without_live)
        self.assertEqual(without_live['role']['paused'], 1)
        self.assertEqual(without_live['diagnostics']['last_check_error'], 'old 503')
        with self.assertRaises(ValueError):
            self.store.send("S", "P", "restart", "Do it again", self.server)

    def test_direct_manager_and_original_thread_identity(self):
        self.store.register("W", "Worker", "P", "w-thread", "test", "contract.md", self.server)
        with self.assertRaises(ValueError):
            self.store.send("S", "W", "bypass", "do it", self.server)
        self.store.send("S", "P", "original", "do it", self.server)
        with self.assertRaises(ValueError):
            self.store.ack("W", "original", "handled", "wrong recipient")
        os.environ["CODEX_THREAD_ID"] = "wrong-thread"
        with self.assertRaises(ValueError):
            self.store.ack("P", "original", "handled", "wrong session")

    def test_explicit_model_effort_and_no_active_model_switch(self):
        self.store.send("S", "P", "configured", "do it", self.server, "selected-model", "max")
        self.assertEqual(self.server.calls[-1][1]["model"], "selected-model")
        self.assertEqual(self.server.calls[-1][1]["effort"], "max")
        self.server.running = True
        self.server.calls.clear()
        result = self.store.send("S", "P", "mismatch", "do it", self.server, "selected-model", "max")
        self.assertEqual(result["transport"], "not_sent")
        self.assertFalse(any(m.startswith("turn/") for m, _ in self.server.calls))

    def test_supervisor_local_status_has_no_parent_notification(self):
        self.store.report("S", "status", "coordinating", "A before B", [])
        self.assertEqual(self.store.role("S")["summary"], "A before B")
        self.assertEqual(self.store.inbox("S"), [])

    def test_linked_worktrees_share_default_mailbox_and_runtime(self):
        root = Path(self.temp.name) / "repo"
        tool = root / "tools/role-mailbox"
        tool.mkdir(parents=True)
        for name in ("mailbox.py", "rpc.py", "events.py", "closeout.py", "role-mailbox"):
            shutil.copy2(Path(__file__).with_name(name), tool / name)
        def git(*args):
            subprocess.run(["git", "-C", str(root), *args], check=True, capture_output=True)
        git("init", "--quiet")
        git("add", "tools")
        git("-c", "user.name=Test", "-c", "user.email=test@example.invalid", "commit", "-qm", "fixture")
        linked = Path(self.temp.name) / "linked"
        git("worktree", "add", "--detach", str(linked))
        runtime = root / ".local/role-mailbox"
        runtime.mkdir(parents=True)
        (runtime / "venv").symlink_to(Path(sys.executable).parent.parent)
        def run(checkout, *args):
            output = subprocess.check_output([str(checkout / "tools/role-mailbox/role-mailbox"), *args], text=True)
            return json.loads(output)
        result = run(linked, "init")
        self.assertEqual(result["db"], str(runtime / "state.sqlite3"))
        shared = Store(runtime / "state.sqlite3")
        shared.register("S", "Supervisor", None, "s-thread", "test", "contract", self.server)
        shared.db.close()
        run(linked, "report", "--role", "S", "--kind", "status", "--phase", "working", "--summary", "shared")
        self.assertEqual(run(root, "status", "--role", "S", "--viewer", "S")["role"]["summary"], "shared")
        self.assertFalse((linked / ".local/role-mailbox/state.sqlite3").exists())

    def create_request(self):
        return {"role": "W", "kind": "Worker", "parent": "P", "goal": "test task",
                "contract": "contract.md",
                "work_interval": {"scope": "Original task integration",
                                  "end_condition": "Accepted consumer result handed back",
                                  "review_triggers": "New capability or unexpected proof work"},
                "create": {"cwd": "/tmp/test-role", "model": "selected-model",
                           "config": {"model_reasoning_effort": "high"},
                           "approvalPolicy": "never", "sandbox": "danger-full-access"},
                "start": {"model": "selected-model", "effort": "high",
                          "approvalPolicy": "never", "sandboxPolicy": {"type": "dangerFullAccess"},
                          "input": [{"type": "text", "text": "Start the assigned task"}]}}

    def invoke_create(self, request, server, result_path, successor=False):
        request_path = Path(self.temp.name) / "create-request.json"
        request_path.write_text(json.dumps(request))
        argv = ["mailbox.py", "--db", str(self.path), "create", "--file", str(request_path),
                "--result", str(result_path)]
        if successor:
            argv.append("--successor")
        output = StringIO()
        with patch.object(sys, "argv", argv), patch("mailbox.RPC", return_value=server), redirect_stdout(output):
            exit_code = main()
        return exit_code, json.loads(output.getvalue())

    def test_successor_cli_keeps_original_mailbox_until_explicit_takeover(self):
        self.store.report("P", "blocked", "waiting", "Need manager decision", ["contract.md"])
        before = self.store.inbox("S")
        request = {k: v for k, v in self.create_request().items() if k in ("create", "start", "work_interval")}
        request["role"] = "S"
        server = CreationServer(self.path, Path(self.temp.name) / "rollout.jsonl")
        server.expected_role, server.expected_binding = "S", "s-thread"
        result_path = Path(self.temp.name) / "successor.json"
        os.environ["CODEX_THREAD_ID"] = "s-thread"
        code, result = self.invoke_create(request, server, result_path, successor=True)
        self.assertEqual(code, 0)
        self.assertEqual(server.connections, 1)
        self.assertEqual(server.calls, ["thread/start", "turn/start"])
        self.assertEqual((result["successor"], result["previous_thread_id"]), (True, "s-thread"))
        self.assertEqual(self.store.role("S")["thread_id"], "s-thread")
        self.assertEqual(self.store.db.execute("SELECT COUNT(*) FROM roles").fetchone()[0], 2)
        self.assertEqual(json.loads(result_path.read_text()), result)
        self.assertEqual(json.loads(self.store.role("S")["handoff"])["thread_id"], "new-thread")
        with self.assertRaisesRegex(ValueError, "already recorded"):
            self.invoke_create(request, server, result_path, successor=True)
        with self.assertRaisesRegex(ValueError, "already recorded"):
            self.invoke_create(request, server, result_path.with_name("duplicate.json"), successor=True)
        self.assertEqual(server.calls, ["thread/start", "turn/start"])
        os.environ["CODEX_THREAD_ID"] = result["thread_id"]
        self.store.takeover("S", result["thread_id"], server)
        self.assertEqual(self.store.inbox("S"), before)
        self.assertEqual(self.store.role("P")["thread_id"], "pm-thread")
        self.store.handle("S", before[0]["id"], "Received by successor")
        self.assertEqual(self.store.inbox("S"), [])
        os.environ["CODEX_THREAD_ID"] = "s-thread"
        with self.assertRaisesRegex(ValueError, "not the registered actor"):
            self.store.inbox("S")

    def test_pm_successor_is_created_only_by_its_supervisor(self):
        request = {k: v for k, v in self.create_request().items() if k in ("create", "start", "work_interval")}
        request["role"] = "P"
        server = CreationServer(self.path, Path(self.temp.name) / "rollout.jsonl")
        server.expected_role, server.expected_binding = "P", "pm-thread"
        os.environ["CODEX_THREAD_ID"] = "pm-thread"
        with self.assertRaisesRegex(ValueError, "not the registered actor"):
            self.invoke_create(request, server, Path(self.temp.name) / "denied.json", successor=True)
        self.assertEqual(server.calls, [])
        os.environ["CODEX_THREAD_ID"] = "s-thread"
        code, result = self.invoke_create(request, server, Path(self.temp.name) / "pm-successor.json", successor=True)
        self.assertEqual(code, 0)
        self.assertEqual(result["previous_thread_id"], "pm-thread")
        self.assertEqual(self.store.role("P")["thread_id"], "pm-thread")

    def test_successor_unknown_first_turn_preserves_original_manager(self):
        request = {k: v for k, v in self.create_request().items() if k in ("create", "start", "work_interval")}
        request["role"] = "S"
        server = CreationServer(self.path, Path(self.temp.name) / "rollout.jsonl")
        server.expected_role, server.expected_binding = "S", "s-thread"
        server.lose_turn_reply = True
        code, result = self.invoke_create(request, server, Path(self.temp.name) / "unknown.json", successor=True)
        self.assertEqual(code, 2)
        self.assertEqual((result["stage"], result["thread_id"], result["outcome"]),
                         ("thread_created", "new-thread", "unknown"))
        self.assertEqual(self.store.role("S")["thread_id"], "s-thread")
        self.assertEqual(self.store.db.execute("SELECT COUNT(*) FROM roles").fetchone()[0], 2)

    def test_create_cli_registers_before_first_turn_on_one_connection(self):
        result_path = Path(self.temp.name) / "created.json"
        server = CreationServer(self.path, Path(self.temp.name) / "rollout.jsonl")
        code, result = self.invoke_create(self.create_request(), server, result_path)
        self.assertEqual(code, 0)
        self.assertEqual(server.connections, 1)
        self.assertEqual(server.calls, ["thread/start", "thread/read", "turn/start"])
        self.assertEqual((result["thread_id"], result["turn_id"], result["stage"], result["rollout_exists"]),
                         ("new-thread", "first-turn", "turn_started", True))
        self.assertEqual(json.loads(result_path.read_text()), result)
        self.assertEqual(self.store.role("W")["parent"], "P")
        with self.assertRaises(ValueError):
            self.invoke_create(self.create_request(), server, Path(self.temp.name) / "duplicate.json")
        self.assertEqual(server.calls, ["thread/start", "thread/read", "turn/start"])

    def test_create_cli_rejects_incomplete_request_before_thread_start(self):
        request = self.create_request()
        request["start"]["input"] = [{"type": "text", "text": " "}]
        result_path = Path(self.temp.name) / "created.json"
        server = CreationServer(self.path, Path(self.temp.name) / "rollout.jsonl")
        with self.assertRaisesRegex(ValueError, "non-empty text prompt"):
            self.invoke_create(request, server, result_path)
        self.assertEqual(server.calls, [])
        self.assertFalse(result_path.exists())
        request = self.create_request()
        request["parent"] = "S"  # Supervisor cannot create a Worker directly.
        with self.assertRaisesRegex(ValueError, "Supervisor -> PM/Reviewer or PM -> Worker"):
            self.invoke_create(request, server, result_path)
        self.assertEqual(server.calls, [])

    def test_create_cli_keeps_original_id_when_first_turn_reply_is_unknown(self):
        result_path = Path(self.temp.name) / "created.json"
        server = CreationServer(self.path, Path(self.temp.name) / "rollout.jsonl")
        server.lose_turn_reply = True
        code, result = self.invoke_create(self.create_request(), server, result_path)
        self.assertEqual(code, 2)
        self.assertEqual((result["thread_id"], result["turn_id"], result["stage"], result["outcome"]),
                         ("new-thread", None, "registered", "unknown"))
        self.assertEqual(json.loads(result_path.read_text()), result)
        self.assertEqual(self.store.role("W")["thread_id"], "new-thread")
        self.assertEqual(server.calls, ["thread/start", "thread/read", "turn/start"])
        with self.assertRaisesRegex(ValueError, "Role already registered"):
            self.invoke_create(self.create_request(), server, result_path)
        self.assertEqual(server.calls, ["thread/start", "thread/read", "turn/start"])

    def test_create_cli_rejects_ephemeral_before_thread_start(self):
        request = self.create_request()
        request["create"]["ephemeral"] = True
        server = CreationServer(self.path, Path(self.temp.name) / "rollout.jsonl")
        with self.assertRaisesRegex(ValueError, "persistent thread"):
            self.invoke_create(request, server, Path(self.temp.name) / "created.json")
        self.assertEqual(server.calls, [])

    def test_accepted_manager_cannot_create_worker_or_successor(self):
        delivery = self.store.report("P", "delivered", "ready", "Goal complete", ["result.json"])
        self.store.accept("S", "P", delivery["message_id"], "review.md", self.server)
        server = CreationServer(self.path, Path(self.temp.name) / "rollout.jsonl")
        worker_result = Path(self.temp.name) / "worker-created.json"
        with self.assertRaisesRegex(ValueError, "accepted"):
            self.invoke_create(self.create_request(), server, worker_result)
        successor = {k: v for k, v in self.create_request().items() if k in ("create", "start", "work_interval")}
        successor["role"] = "P"
        successor_result = Path(self.temp.name) / "successor-created.json"
        with self.assertRaisesRegex(ValueError, "accepted"):
            self.invoke_create(successor, server, successor_result, successor=True)
        self.assertEqual(server.calls, [])
        self.assertFalse(worker_result.exists())
        self.assertFalse(successor_result.exists())
        self.assertEqual(self.store.role("P")["thread_id"], "pm-thread")

    def test_accepted_sender_cannot_dispatch_but_can_read_original_instruction(self):
        self.store.register("W", "Worker", "P", "w-thread", "test", "contract.md", self.server)
        original = self.store.send("P", "W", "original-work", "do it", self.server)
        with self.store.db:
            self.store.db.execute("UPDATE roles SET state='accepted' WHERE id='W'")
        delivery = self.store.report("P", "delivered", "ready", "Goal complete", ["result.json"])
        self.store.accept("S", "P", delivery["message_id"], "review.md", self.server)
        self.server.calls.clear()
        self.assertEqual(self.store.send("P", "W", "original-work", "do it", self.server), original)
        with self.assertRaisesRegex(ValueError, "accepted"):
            self.store.send("P", "W", "new-work", "do more", self.server)
        self.assertEqual(self.server.calls, [])
        self.assertEqual(self.store.db.execute("SELECT COUNT(*) FROM instructions WHERE id='new-work'").fetchone()[0], 0)
        self.assertEqual(self.store.role("P")["state"], "accepted")

    def test_create_cli_does_not_accept_empty_turn_id(self):
        server = CreationServer(self.path, Path(self.temp.name) / "rollout.jsonl")
        server.empty_turn_id = True
        code, result = self.invoke_create(self.create_request(), server, Path(self.temp.name) / "created.json")
        self.assertEqual(code, 2)
        self.assertEqual((result["stage"], result["thread_id"], result["turn_id"]),
                         ("registered", "new-thread", ""))
        self.assertIn("empty ID", result["error"])

    def test_create_cli_keeps_id_when_turn_rollout_is_not_yet_materialized(self):
        result_path = Path(self.temp.name) / "created.json"
        server = CreationServer(self.path, Path(self.temp.name) / "rollout.jsonl")
        server.materialize_rollout = False
        code, result = self.invoke_create(self.create_request(), server, result_path)
        self.assertEqual(code, 2)
        self.assertEqual((result["stage"], result["thread_id"], result["turn_id"], result["rollout_exists"]),
                         ("turn_started_unverified", "new-thread", "first-turn", False))
        self.assertEqual(json.loads(result_path.read_text()), result)
        self.assertEqual(self.store.role("W")["thread_id"], "new-thread")
        self.assertEqual(server.calls, ["thread/start", "thread/read", "turn/start"])


if __name__ == "__main__":
    unittest.main()
