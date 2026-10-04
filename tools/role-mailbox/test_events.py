"""Behavior at the public CLI/store + native protocol seam; real durable SQLite."""
import json
import os
from pathlib import Path
import sqlite3
import tempfile
import unittest
from contextlib import redirect_stdout
from io import StringIO
from unittest.mock import patch

import events
from mailbox import SCHEMA, Store, main
from rpc import Rejected


class Native:
    socket_path = 'test-native'

    def for_thread(self, _):
        return self

    def __init__(self):
        self.threads = {}
        self.next_id = 0
        self.lose_add_reply = False
        self.activations = []

    def __enter__(self):
        return self

    def __exit__(self, *_):
        pass

    def add_thread(self, tid, status='idle', turn='completed'):
        self.threads[tid] = {'id': tid, 'cwd': '/test/' + tid, 'status': {'type': status},
                            'model': 'test-model', 'reasoningEffort': 'high', 'archived': False,
                            'queue': [], 'turns': [{'id': tid + '-initial', 'status': turn, 'items': []}]}

    def consume(self, tid):
        t = self.threads[tid]
        q = t['queue'].pop(0)
        self.next_id += 1
        t['turns'].insert(0, {'id': 'turn-' + str(self.next_id), 'status': 'completed',
                            'items': [{'type': 'userMessage', 'content': q['input']}]})
        t['status'] = {'type': 'idle'}
        self.activations.append((tid, q['id']))

    def call(self, method, p):
        if method == 'thread/list':
            return {'data': [t for t in self.threads.values() if t['cwd'] == p['cwd'] and t['archived'] == p.get('archived', False)]}
        t = self.threads[p['threadId']]
        if method == 'thread/read':
            return {'thread': t}
        if method == 'thread/turns/list':
            return {'data': t['turns'][:p['limit']]}
        if method == 'thread/items/list':
            turn = next(x for x in t['turns'] if x['id'] == p['turnId'])
            return {'data': [{'item': i} for i in turn['items']]}
        if method.startswith('thread/queue/') and t['archived']:
            raise Rejected('archived: unarchive first')
        if method == 'thread/queue/list':
            return {'data': list(t['queue'])}
        if method == 'thread/queue/add':
            self.next_id += 1
            q = {'id': 'queue-' + str(self.next_id), 'clientUserMessageId': p['clientUserMessageId'], 'input': p['input']}
            t['queue'].append(q)
            if self.lose_add_reply:
                raise TimeoutError('TEST lost add response')
            return {'queuedSubmission': q}
        if method == 'thread/queue/delete':
            found = any(q['id'] == p['queuedSubmissionId'] for q in t['queue'])
            t['queue'] = [q for q in t['queue'] if q['id'] != p['queuedSubmissionId']]
            return {'deleted': found}
        if method == 'thread/resume':
            t['status'] = {'type': 'idle'}
            if t['queue']:
                self.consume(t['id'])
            return {'thread': t}
        if method in ('thread/archive', 'turn/interrupt'):
            if method == 'thread/archive':
                t['archived'] = True
                t['status'] = {'type': 'notLoaded'}
            else:
                t['turns'][0]['status'] = 'interrupted'
            return {}
        raise AssertionError(method)


class EventTests(unittest.TestCase):
    def setUp(self):
        self.env = patch.dict(os.environ)
        self.env.start()
        os.environ.pop('CODEX_THREAD_ID', None)
        self.tmp = tempfile.TemporaryDirectory()
        self.db = Path(self.tmp.name) / 'state.sqlite3'
        with sqlite3.connect(self.db) as db:
            db.executescript(SCHEMA)
        self.s = Store(self.db)
        self.n = Native()
        for role, kind, parent in [('S', 'Supervisor', None), ('P', 'PM', 'S'), ('W', 'Worker', 'P')]:
            self.n.add_thread(role)
            self.s.register(role, kind, parent, role, 'test', 'contract', self.n)
        self.rpc = patch('mailbox.RPC', return_value=self.n)
        self.rpc.start()
        self.event_rpc = patch('events.RPC', return_value=self.n)
        self.event_rpc.start()

    def tearDown(self):
        self.event_rpc.stop()
        self.rpc.stop()
        self.s.db.close()
        self.tmp.cleanup()
        self.env.stop()

    def cli(self, *args):
        out = StringIO()
        with patch('sys.argv', ['mailbox', '--db', str(self.db), *args]), redirect_stdout(out):
            code = main()
        self.assertEqual(code, 0)
        return json.loads(out.getvalue()) if out.getvalue() else None

    def report(self, role, kind, summary='new fact'):
        return self.cli('report', '--role', role, '--kind', kind, '--phase', 'test', '--summary', summary, '--evidence', 'test.md')

    def test_direct_chains_coalesce_and_handle_is_not_accept(self):
        for child, manager in [('W', 'P'), ('P', 'S')]:
            self.report(child, 'status')
            self.assertEqual(self.n.threads[manager]['queue'], [])
            first = self.report(child, 'checkpoint')
            repeated = self.report(child, 'checkpoint')
            self.assertEqual(first['message_id'], repeated['message_id'])
            second = self.report(child, 'delivered', 'result ready')
            self.assertEqual(len(self.n.threads[manager]['queue']), 1)
            self.assertEqual(first['notification']['id'], second['notification']['id'])
            self.n.consume(manager)
            attention = self.cli('attention', '--role', manager)
            self.assertEqual([m['id'] for m in attention['messages']], [first['message_id'], second['message_id']])
            for m in attention['messages']:
                self.cli('handle', '--role', manager, '--message', str(m['id']), '--note', 'reviewed')
            self.assertEqual(self.s.role(child)['state'], 'delivered')
            self.cli('accept', '--from', manager, '--role', child, '--delivery', str(second['message_id']), '--evidence', 'review.md')
            self.assertEqual(self.s.role(child)['state'], 'accepted')
            self.assertEqual(self.n.threads[manager]['queue'], [])

    def test_lost_reply_reconciles_original_request_without_duplicate(self):
        self.n.lose_add_reply = True
        first = self.report('W', 'blocked')
        self.assertEqual(first['notification']['state'], 'unknown')
        self.n.lose_add_reply = False
        second = self.report('W', 'decision', 'choose')
        self.assertEqual(first['notification']['id'], second['notification']['id'])
        self.assertEqual(len(self.n.threads['P']['queue']), 1)
        self.n.consume('P')
        third = self.report('W', 'checkpoint', 'integration')
        self.assertNotEqual(second['notification']['id'], third['notification']['id'])
        self.assertEqual(len(self.n.threads['P']['queue']), 1)
        old = self.s.one('SELECT * FROM notifications WHERE id=?', (first['notification']['id'],))
        self.assertEqual(old['state'], 'consumed')
        # Lost input is not evidence of rejection and never authorizes replay.
        self.n.threads['P']['queue'].clear()
        fourth = self.report('W', 'blocked', 'another fact')
        self.assertEqual(third['notification']['id'], fourth['notification']['id'])
        self.assertEqual(fourth['notification']['state'], 'unknown')
        self.assertEqual(self.n.threads['P']['queue'], [])

    def test_same_blocker_after_reported_recovery_is_a_new_event(self):
        first = self.report('W', 'blocked', 'A unavailable')
        self.n.consume('P')
        self.cli('handle', '--role', 'P', '--message', str(first['message_id']), '--note', 'resolved')
        repeated = self.report('W', 'blocked', 'A unavailable')
        self.assertEqual(repeated['message_id'], first['message_id'])
        self.assertEqual(self.n.threads['P']['queue'], [])
        self.report('W', 'status', 'working again')
        recurrence = self.report('W', 'blocked', 'A unavailable')
        self.assertNotEqual(recurrence['message_id'], first['message_id'])
        self.assertEqual(len(self.n.threads['P']['queue']), 1)

    def test_unloaded_loads_same_thread_and_keeps_configuration(self):
        self.n.threads['P']['status'] = {'type': 'notLoaded'}
        self.report('W', 'decision')
        self.assertEqual([tid for tid, _ in self.n.activations], ['P'])
        self.assertEqual(self.n.threads['P']['model'], 'test-model')
        self.assertEqual(self.n.threads['P']['reasoningEffort'], 'high')

    def test_pause_inherits_cancels_only_ours_and_is_preserved_by_takeover(self):
        self.report('W', 'checkpoint')
        self.report('P', 'checkpoint')
        user = {'id': 'user-input', 'clientUserMessageId': 'user-own', 'input': []}
        self.n.threads['P']['queue'].append(user)
        self.cli('pause', '--from', 'S', '--role', 'S', '--reason', 'user pause')
        self.assertEqual(self.n.threads['S']['queue'], [])
        self.assertEqual(self.n.threads['P']['queue'], [user])
        self.report('W', 'decision')
        self.assertEqual(self.n.threads['P']['queue'], [user])
        self.assertEqual(self.cli('attention', '--role', 'P')['state'], 'held')
        self.n.add_thread('S2')
        self.cli('takeover', '--role', 'S', '--thread', 'S2')
        self.assertEqual(self.s.role('S')['paused'], 1)
        self.assertEqual(self.n.threads['S2']['queue'], [])
        self.cli('unpause', '--from', 'S', '--role', 'S')
        self.cli('push', '--role', 'S')
        self.assertEqual(len(self.n.threads['S2']['queue']), 1)
        self.assertEqual(self.n.threads['S']['queue'], [])

    def test_takeover_redelivers_unhandled_consumed_reminder_to_current_binding(self):
        report = self.report('P', 'checkpoint')
        self.n.consume('S')
        events.reconcile(self.s, report['notification'], self.n)
        self.n.add_thread('S2')
        self.cli('takeover', '--role', 'S', '--thread', 'S2')
        self.assertEqual(len(self.n.threads['S2']['queue']), 1)
        self.assertEqual(self.n.threads['S']['queue'], [])
        os.environ['CODEX_THREAD_ID'] = 'S'
        with self.assertRaises(ValueError):
            self.cli('attention', '--role', 'S')

    def test_accept_cancels_child_manager_queue_and_locks_task(self):
        self.report('W', 'blocked')
        report = self.report('P', 'delivered')
        self.cli('accept', '--from', 'S', '--role', 'P', '--delivery', str(report['message_id']), '--evidence', 'independent review')
        self.assertEqual(self.n.threads['P']['queue'], [])
        self.report('W', 'checkpoint')
        self.assertEqual(self.n.threads['P']['queue'], [])
        with self.assertRaises(ValueError):
            self.cli('takeover', '--role', 'P', '--thread', 'S')

    def test_archived_old_binding_is_kept_until_its_queue_can_be_cleaned(self):
        notice = self.report('P', 'checkpoint')['notification']
        self.n.threads['S']['archived'] = True
        self.n.add_thread('S2')
        with self.assertRaises(Rejected):
            self.cli('takeover', '--role', 'S', '--thread', 'S2')
        self.assertEqual(self.s.role('S')['thread_id'], 'S')
        self.assertEqual(self.n.threads['S2']['queue'], [])
        self.n.threads['S']['archived'] = False  # Explicit visibility recovery, no resume.
        self.cli('takeover', '--role', 'S', '--thread', 'S2')
        self.assertEqual(self.n.threads['S']['queue'], [])
        self.assertEqual(len(self.n.threads['S2']['queue']), 1)
        self.assertEqual(self.s.one('SELECT state FROM notifications WHERE id=?', (notice['id'],))['state'], 'cancelled')

    def test_consumed_notification_is_retired_not_claimed_deleted(self):
        notice = self.report('W', 'checkpoint')['notification']
        self.n.consume('P')
        self.cli('pause', '--from', 'S', '--role', 'P', '--reason', 'pause')
        row = self.s.one('SELECT * FROM notifications WHERE id=?', (notice['id'],))
        self.assertEqual(row['state'], 'retired')
        self.assertIn('cannot be revoked', row['error'])
        self.assertEqual(self.cli('attention', '--role', 'P')['state'], 'held')

    def test_public_archive_and_stop_clear_only_integration_queue_before_native_action(self):
        for method in ('thread/archive', 'turn/interrupt'):
            self.report('W', 'checkpoint', method)
            self.n.threads['P']['queue'].append({'id': 'user', 'clientUserMessageId': 'user', 'input': []})
            path = Path(self.tmp.name) / 'params.json'
            path.write_text(json.dumps({'threadId': 'P', 'turnId': 'P-initial'}))
            self.cli('rpc', method, '--file', str(path))
            self.assertEqual(self.n.threads['P']['queue'], [{'id': 'user', 'clientUserMessageId': 'user', 'input': []}])
            self.assertEqual(self.s.role('P')['paused'], 1)
            self.n.threads['P']['archived'] = False
            self.n.threads['P']['queue'].clear()
            self.cli('unpause', '--from', 'S', '--role', 'P')

    def test_check_quiet_waiting_manager_and_new_runtime_error_once(self):
        self.n.threads['W']['turns'][0]['status'] = 'inProgress'
        self.n.threads['W']['status'] = {'type': 'active'}
        self.assertIsNone(self.cli('check', '--quiet'))
        self.assertEqual(self.n.activations, [])
        self.assertEqual(self.n.threads['S']['queue'], [])
        self.assertEqual(self.n.threads['P']['queue'], [])
        self.n.threads['W']['turns'][0].update(status='failed', error={'message': 'test failure'})
        first = self.cli('check')
        self.assertEqual(first['problems'][0]['role'], 'W')
        self.assertEqual(len(self.n.threads['P']['queue']), 1)
        self.assertEqual(self.n.threads['S']['queue'], [])
        self.assertIsNone(self.cli('check', '--quiet'))
        self.assertEqual(len(self.s.inbox('P', attention=True)), 1)
        self.assertEqual(self.s.role('W')['state'], 'working')

    def test_native_interrupted_manager_is_not_auto_resumed(self):
        self.n.threads['P']['turns'][0]['status'] = 'interrupted'
        self.n.threads['P']['status'] = {'type': 'notLoaded'}
        self.report('W', 'blocked')
        self.assertEqual(self.n.activations, [])
        self.assertEqual(self.n.threads['P']['queue'], [])
        self.assertEqual(self.s.role('P')['paused'], 1)
        self.assertEqual(len(events.pending(self.s, 'P')), 1)

    def test_delivered_child_waiting_for_accept_does_not_make_idle_manager_abnormal(self):
        notice = self.report('W', 'delivered')
        self.assertEqual(self.cli('check')['problems'], [])
        self.assertEqual([m['kind'] for m in self.s.inbox('P', attention=True)], ['delivered'])

    def test_cron_install_preserves_other_jobs_and_has_one_project_entry(self):
        import install_check
        from subprocess import CompletedProcess
        previous = '# unrelated\n0 0 * * * /bin/true\n' + install_check.cron_line(self.db) + '\n'
        installed = []

        def crontab(args, **kwargs):
            if args == ['crontab', '-l']:
                return CompletedProcess(args, 0, previous, '')
            installed.append(kwargs['input'])
            return CompletedProcess(args, 0)

        with patch('install_check.subprocess.run', side_effect=crontab):
            install_check.install(self.db)
        self.assertTrue(installed[0].startswith('# unrelated\n0 0 * * * /bin/true\n'))
        self.assertEqual(installed[0].count('# xui-role-mailbox-check'), 1)
        self.assertIn('*/10 * * * * ', installed[0])
        self.assertIn('check --quiet', installed[0])

    def test_old_database_migration_preserves_rows_receipts_and_pauses_every_role(self):
        old = Path(self.tmp.name) / 'old.sqlite3'
        legacy = SCHEMA.replace(" ,paused INTEGER NOT NULL DEFAULT 0, pause_reason TEXT, anomaly_key TEXT, check_error TEXT\n", '')
        legacy = legacy.replace(' notification_id TEXT,\n', '').split('CREATE TABLE notifications')[0]
        with sqlite3.connect(old) as db:
            db.executescript(legacy)
            db.execute("INSERT INTO roles(id,kind,thread_id,cwd,goal,contract_ref,updated_at) VALUES('old','Supervisor','old-thread','/old','goal','contract','now')")
        s = Store(old)
        try:
            before = s.role('old')
            self.assertTrue(s.migrate()['migrated'])
            after = s.role('old')
            self.assertEqual({k: after[k] for k in before}, before)
            self.assertEqual(after['paused'], 1)
            self.assertFalse(s.migrate()['migrated'])
            self.assertEqual(s.db.execute('PRAGMA integrity_check').fetchone()[0], 'ok')
        finally:
            s.db.close()


if __name__ == '__main__':
    unittest.main()
