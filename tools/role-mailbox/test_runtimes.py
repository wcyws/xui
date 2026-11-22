"""Public CLI behavior with real SQLite and two disjoint native protocol servers."""
import json
import os
from pathlib import Path
import sqlite3
import tempfile
import unittest
from contextlib import redirect_stdout
from io import StringIO
from unittest.mock import patch

from mailbox import SCHEMA, main
from rpc import Rejected
from test_events import Native


class Runtime(Native):
    def __init__(self, endpoint):
        super().__init__()
        self.socket_path = endpoint
        self.reject_model_calls = False
        self.created = 0

    def for_thread(self, _):
        return self

    def call(self, method, params):
        if self.reject_model_calls and method in ('thread/start', 'turn/start', 'turn/steer', 'thread/resume', 'thread/queue/add'):
            raise AssertionError('Old account must not execute: ' + method)
        if method == 'thread/start':
            self.created += 1
            tid = self.socket_path + '-new-' + str(self.created)
            self.add_thread(tid)
            t = self.threads[tid]
            t.update(cwd=params['cwd'], model=params['model'], reasoningEffort=params['config']['model_reasoning_effort'])
            t['path'] = str(Path(params['cwd']) / (tid + '.jsonl'))
            t['turns'] = []
            return {'thread': t, 'cwd': t['cwd'], 'model': t['model'], 'reasoningEffort': t['reasoningEffort'],
                    'approvalPolicy': params['approvalPolicy'], 'sandbox': {'type': 'dangerFullAccess'}}
        if 'threadId'  in params and params['threadId'] not in self.threads:
            raise Rejected('no rollout found for thread id ' + params['threadId'])
        if method in ('turn/start', 'turn/steer'):
            t = self.threads[params['threadId']]
            self.next_id += 1
            turn = {'id': self.socket_path + '-turn-' + str(self.next_id), 'status': 'completed',
                    'items': [{'type': 'userMessage', 'content': params['input']}]}
            t['turns'].insert(0, turn)
            if 'path' in t:
                Path(t['path']).write_text('{}\n')
            return {'turn': turn} if method == 'turn/start' else {'turnId': turn['id']}
        if method == 'thread/unarchive':
            self.threads[params['threadId']]['archived'] = False
            return {}
        return super().call(method, params)


class RuntimeTests(unittest.TestCase):
    def setUp(self):
        self.env = patch.dict(os.environ)
        self.env.start()
        os.environ.pop('CODEX_THREAD_ID', None)
        self.tmp = tempfile.TemporaryDirectory()
        self.db = Path(self.tmp.name) / 'state.sqlite3'
        with sqlite3.connect(self.db) as db:
            db.executescript(SCHEMA)
        self.servers = {name: Runtime(name) for name in ('root-socket', 'capi-socket')}
        self.current = 'root-socket'
        self.servers['root-socket'].add_thread('previous')
        self.servers['root-socket'].add_thread('child')
        self.servers['capi-socket'].add_thread('successor')
        self.factory = lambda socket_path=None: self.servers[socket_path or self.current]
        self.patches = [patch('mailbox.RPC', side_effect=self.factory),
                        patch('events.RPC', side_effect=self.factory)]
        for p in self.patches:
            p.start()
        self.cli('register', '--role', 'S', '--kind', 'Supervisor', '--thread', 'previous', '--goal', 'test', '--contract', 'test')
        self.cli('register', '--role', 'P', '--kind', 'PM', '--parent', 'S', '--thread', 'child', '--goal', 'test', '--contract', 'test')
        self.cli('report', '--role', 'S', '--kind', 'blocked', '--phase', 'test-driver',
                 '--summary', 'waiting for next test input', '--evidence', 'test.md',
                 '--wait-for', 'external-input', '--remaining-work', 'The test driver supplies the next event.')

    def tearDown(self):
        for p in reversed(self.patches):
            p.stop()
        self.tmp.cleanup()
        self.env.stop()

    def cli(self, *args):
        out = StringIO()
        with patch('sys.argv', ['mailbox', '--db', str(self.db), *args]), redirect_stdout(out):
            self.assertEqual(main(), 0)
        return json.loads(out.getvalue()) if out.getvalue() else None

    def test_cross_user_takeover_cleans_old_server_and_delivers_on_new_server(self):
        delivery = self.cli('report', '--role', 'P', '--kind', 'delivered', '--phase', 'done', '--summary', 'result', '--evidence', 'test.md')
        self.servers['root-socket'].consume('previous')
        self.cli('check', '--quiet')
        self.current = 'capi-socket'
        os.environ['CODEX_THREAD_ID'] = 'successor'
        result = self.cli('takeover', '--role', 'S', '--thread', 'successor')
        self.assertEqual(result['role']['thread_id'], 'successor')
        notices = self.cli('notifications', '--role', 'S')
        self.assertEqual(notices[0]['state'], 'retired')
        self.assertEqual(self.cli('attention', '--role', 'S')['messages'][0]['id'], delivery['message_id'])
        self.assertEqual(len(self.servers['capi-socket'].threads['successor']['queue']), 1)
        # The root cron must follow the capi binding without changing its own environment.
        self.current = 'root-socket'
        self.assertIsNone(self.cli('check', '--quiet'))
        status = self.cli('status', '--viewer', 'S', '--role', 'P', '--live')
        self.assertEqual(status['live']['thread_id'], 'child')
        accepted = self.cli('accept', '--from', 'S', '--role', 'P', '--delivery', str(delivery['message_id']), '--evidence', 'review')
        self.assertEqual(accepted['state'], 'accepted')
        self.assertEqual(self.servers['capi-socket'].threads['successor']['queue'], [])

    def test_finish_handoff_routes_archive_to_old_account_and_preserves_pause_and_failure(self):
        self.current = 'capi-socket'
        created = self.successor('S')
        self.cli('pause', '--from', 'S', '--role', 'S', '--reason', 'explicit pause')
        old = self.servers['root-socket']
        old.threads['previous']['turns'][0].update(status='failed', error={'message': 'credits exhausted'})
        old.reject_model_calls = True
        os.environ['CODEX_THREAD_ID'] = created['thread_id']
        args = ('finish-handoff', '--file', str(Path(self.tmp.name) / 'S-result.json'))
        with self.assertRaisesRegex(ValueError, 'held'):
            self.cli(*args)
        result = self.cli('takeover', '--role', 'S', '--thread', created['thread_id'])
        self.assertEqual(result['role']['paused'], 1)
        self.assertFalse(old.threads['previous']['archived'])
        self.cli('unpause', '--from', 'S', '--role', 'S')
        result = self.cli(*args)
        self.assertEqual(result['previous']['turn']['status'], 'failed')
        self.assertEqual(result['previous']['turn']['error']['message'], 'credits exhausted')
        self.assertTrue(old.threads['previous']['archived'])
        self.assertFalse(self.servers['capi-socket'].threads[created['thread_id']]['archived'])
        self.assertEqual(self.cli(*args)['archive']['id'], 'previous')
        self.assertEqual(self.cli('attention', '--role', 'S')['state'], 'ready')

    def test_existing_event_database_enrolls_legacy_thread_without_changing_roles(self):
        with sqlite3.connect(self.db) as db:
            db.execute('DROP TABLE thread_runtimes')
            before = db.execute('SELECT * FROM roles').fetchall()
        self.assertFalse(self.cli('migrate')['legacy_roles_paused'])
        with sqlite3.connect(self.db) as db:
            self.assertEqual(db.execute('SELECT * FROM roles').fetchall(), before)
        self.assertEqual(self.cli('bind-runtime', '--thread', 'previous')['socket_path'], 'root-socket')
        self.current = 'capi-socket'
        with self.assertRaises(Rejected):
            self.cli('bind-runtime', '--thread', 'previous')
        self.assertEqual(self.cli('takeover', '--role', 'S', '--thread', 'successor')['previous_thread'], 'previous')
        params = Path(self.tmp.name) / 'rpc.json'
        params.write_text(json.dumps({'threadId': 'previous'}))
        self.cli('rpc', 'thread/archive', '--file', str(params))
        params.write_text(json.dumps({'cwd': '/test/previous', 'archived': True}))
        result = self.cli('rpc', 'thread/list', '--runtime-thread', 'previous', '--file', str(params))
        self.assertEqual([t['id'] for t in result['data']], ['previous'])

    def test_cross_user_paused_chain_stays_held_and_native_failure_does_not_rebind(self):
        self.cli('pause', '--from', 'S', '--role', 'S', '--reason', 'user pause')
        report = self.cli('report', '--role', 'P', '--kind', 'checkpoint', '--phase', 'test', '--summary', 'evidence')
        self.current = 'capi-socket'
        result = self.cli('takeover', '--role', 'S', '--thread', 'successor')
        self.assertEqual(result['role']['paused'], 1)
        self.assertEqual(self.cli('attention', '--role', 'S')['state'], 'held')
        self.assertEqual(self.servers['capi-socket'].threads['successor']['queue'], [])
        self.cli('unpause', '--from', 'S', '--role', 'S')
        self.cli('push', '--role', 'S')
        self.assertEqual(self.cli('attention', '--role', 'S')['messages'][0]['id'], report['message_id'])
        # New endpoint enrollment must not make failed old cleanup a successful takeover.
        self.servers['root-socket'].add_thread('next')
        self.current = 'root-socket'
        self.servers['capi-socket'].threads['successor']['archived'] = True
        with self.assertRaises(Rejected):
            self.cli('takeover', '--role', 'S', '--thread', 'next')
        self.assertEqual(self.cli('status', '--viewer', 'S', '--role', 'S')['role']['thread_id'], 'successor')


    def add_leaves(self):
        for role, kind, parent in [('W', 'Worker', 'P'), ('R', 'Reviewer', 'S')]:
            self.servers['root-socket'].add_thread(role)
            self.cli('register', '--role', role, '--kind', kind, '--parent', parent,
                     '--thread', role, '--goal', 'original ' + role, '--contract', 'original-task.md')

    def successor(self, role, result_name=None):
        request = {'role': role,
                   'work_interval': {'scope': 'Continue original remaining result',
                                     'end_condition': 'Original result handed back',
                                     'review_triggers': 'Changed scope or context burden'},
                   'create': {'cwd': self.tmp.name, 'model': 'test-model',
                              'config': {'model_reasoning_effort': 'high'},
                              'approvalPolicy': 'never', 'sandbox': 'danger-full-access'},
                   'start': {'model': 'test-model', 'effort': 'high', 'approvalPolicy': 'never',
                             'sandboxPolicy': {'type': 'dangerFullAccess'},
                             'input': [{'type': 'text', 'text': 'TEST read predecessor and take over remaining task'}]}}
        path = Path(self.tmp.name) / (role + '-request.json')
        path.write_text(json.dumps(request))
        return self.cli('create', '--successor', '--file', str(path), '--result',
                        str(Path(self.tmp.name) / (result_name or role + '-result.json')))

    def rpc(self, method, **params):
        path = Path(self.tmp.name) / 'rpc.json'
        path.write_text(json.dumps(params))
        return self.cli('rpc', method, '--file', str(path))

    def rows(self, table):
        with sqlite3.connect(self.db) as db:
            db.row_factory = sqlite3.Row
            return [dict(r) for r in db.execute('SELECT * FROM ' + table)]

    def test_full_chain_moves_to_new_account_without_old_model_execution(self):
        self.add_leaves()
        instruction = Path(self.tmp.name) / 'instruction.txt'
        instruction.write_text('original remaining task; same Issue/branch/PR')
        for parent, child in [('S', 'P'), ('P', 'W'), ('S', 'R')]:
            self.cli('send', '--from', parent, '--to', child, '--id', child + '-original', '--file', str(instruction))
        self.cli('ack', '--role', 'W', '--id', 'W-original', '--stage', 'handled', '--summary', 'partial result saved')
        for role in ('W', 'R', 'P'):
            self.cli('report', '--role', role, '--kind', 'checkpoint', '--phase', 'integrated',
                     '--summary', 'original result ' + role, '--evidence', 'original-task.md')
        original_instructions = self.rows('instructions')
        original_roles = {r['id']: r for r in self.rows('roles')}
        original_messages = self.rows('messages')
        old = self.servers['root-socket']
        for t in old.threads.values():
            t['turns'][0].update(status='failed', error={'message': 'TEST usage limit'})
            t['status'] = {'type': 'idle'}
        old_turns = json.loads(json.dumps({k: t['turns'] for k, t in old.threads.items()}))
        old.reject_model_calls = True
        self.current = 'capi-socket'
        new = {}
        for role, parent in [('S', None), ('P', 'S'), ('W', 'P'), ('R', 'S')]:
            if parent:
                os.environ['CODEX_THREAD_ID'] = new[parent]
            else:
                os.environ.pop('CODEX_THREAD_ID', None)  # Authorized human terminal, no old Supervisor turn.
            created = self.successor(role)
            self.assertEqual(created['previous_thread_id'], original_roles[role]['thread_id'])
            self.assertEqual({r['id']: r['thread_id'] for r in self.rows('roles')}[role], created['previous_thread_id'])
            previous = self.rpc('thread/turns/list', threadId=created['previous_thread_id'], limit=1)['data'][0]
            self.assertEqual(previous['status'], 'failed')
            items = self.rpc('thread/items/list', threadId=created['previous_thread_id'], turnId=previous['id'])
            if parent:
                self.assertIn('original remaining task', items['data'][0]['item']['content'][0]['text'])
            new[role] = created['thread_id']
            os.environ['CODEX_THREAD_ID'] = new[role]
            result = self.cli('takeover', '--role', role, '--thread', new[role])['role']
            self.assertEqual({k: v for k, v in result.items() if k not in ('thread_id', 'cwd', 'updated_at', 'handoff')},
                             {k: v for k, v in original_roles[role].items() if k not in ('thread_id', 'cwd', 'updated_at', 'handoff')})
            received = self.cli('instructions', '--role', role)
            self.assertEqual(received, [r for r in original_instructions if r['recipient'] == role])
            if parent:
                with self.assertRaisesRegex(ValueError, 'original recipient thread'):
                    self.cli('ack', '--role', role, '--id', role + '-original', '--stage', 'handled', '--summary', 'cannot forge')
            os.environ['CODEX_THREAD_ID'] = created['previous_thread_id']
            with self.assertRaisesRegex(ValueError, 'not the registered actor'):
                self.cli('report', '--role', role, '--kind', 'status', '--phase', 'stale', '--summary', 'stale actor')
        self.assertEqual(len(self.rows('roles')), 4)
        self.assertEqual(self.rows('instructions'), original_instructions)
        self.assertEqual([{k: v for k, v in m.items() if k != 'notification_id'} for m in self.rows('messages')],
                         [{k: v for k, v in m.items() if k != 'notification_id'} for m in original_messages])
        self.assertEqual({k: t['turns'] for k, t in old.threads.items()}, old_turns)
        self.assertTrue(all(not t['queue'] for t in old.threads.values()))
        # Resume only remaining work with a new instruction; old instruction IDs never replay.
        os.environ['CODEX_THREAD_ID'] = new['P']
        before = len(self.servers['capi-socket'].threads[new['W']]['turns'])
        self.cli('send', '--from', 'P', '--to', 'W', '--id', 'W-original', '--file', str(instruction))
        self.assertEqual(len(self.servers['capi-socket'].threads[new['W']]['turns']), before)
        self.cli('send', '--from', 'P', '--to', 'W', '--id', 'W-remaining', '--file', str(instruction))
        os.environ['CODEX_THREAD_ID'] = new['W']
        self.cli('ack', '--role', 'W', '--id', 'W-remaining', '--stage', 'handled', '--summary', 'remaining work done')
        for role, parent in [('W', 'P'), ('R', 'S'), ('P', 'S')]:
            os.environ['CODEX_THREAD_ID'] = new[role]
            delivery = self.cli('report', '--role', role, '--kind', 'delivered', '--phase', 'done',
                                '--summary', 'same task complete', '--evidence', 'original-task.md')
            self.assertEqual(delivery['notification']['thread_id'], new[parent])
            os.environ['CODEX_THREAD_ID'] = new[parent]
            self.assertEqual(self.cli('accept', '--from', parent, '--role', role,
                                     '--delivery', str(delivery['message_id']), '--evidence', 'review')['state'], 'accepted')
        for tid, turns in old_turns.items():
            self.rpc('thread/archive', threadId=tid)
            path = Path(self.tmp.name) / 'list.json'
            path.write_text(json.dumps({'cwd': old.threads[tid]['cwd'], 'archived': True}))
            archived = self.cli('rpc', 'thread/list', '--runtime-thread', tid, '--file', str(path))
            self.assertIn(tid, [t['id'] for t in archived['data']])
            self.assertEqual(old.threads[tid]['turns'], turns)

    def test_leaf_successor_requires_direct_parent_and_preserves_paused_and_accepted(self):
        self.add_leaves()
        self.current = 'capi-socket'
        for role, parent, wrong_actor in [('W', 'P', 'previous'), ('R', 'S', 'child')]:
            os.environ['CODEX_THREAD_ID'] = wrong_actor
            with self.assertRaisesRegex(ValueError, 'not the registered actor'):
                self.successor(role)
            os.environ['CODEX_THREAD_ID'] = 'child' if parent == 'P' else 'previous'
            created = self.successor(role)
            self.cli('pause', '--from', parent, '--role', role, '--reason', 'explicit pause')
            with self.assertRaisesRegex(ValueError, 'paused'):
                self.successor(role, role + '-paused.json')
            os.environ['CODEX_THREAD_ID'] = created['thread_id']
            result = self.cli('takeover', '--role', role, '--thread', created['thread_id'])
            self.assertEqual((result['role']['paused'], result['role']['pause_reason']), (1, 'explicit pause'))
            self.assertEqual(self.cli('attention', '--role', role)['state'], 'held')
            self.cli('unpause', '--from', role, '--role', role)
            delivery = self.cli('report', '--role', role, '--kind', 'delivered', '--phase', 'done', '--summary', 'done', '--evidence', 'test')
            os.environ['CODEX_THREAD_ID'] = 'child' if parent == 'P' else 'previous'
            self.cli('accept', '--from', parent, '--role', role, '--delivery', str(delivery['message_id']), '--evidence', 'test')
            with self.assertRaisesRegex(ValueError, 'accepted'):
                self.successor(role, role + '-accepted.json')
            os.environ['CODEX_THREAD_ID'] = created['thread_id']
            with self.assertRaisesRegex(ValueError, 'accepted'):
                self.cli('takeover', '--role', role, '--thread', 'successor')

    def test_takeover_waits_for_old_execution_without_cancelling_or_rebinding(self):
        self.cli('report', '--role', 'P', '--kind', 'checkpoint', '--phase', 'test', '--summary', 'pending')
        old = self.servers['root-socket'].threads['previous']
        old['status'] = {'type': 'active'}
        old['turns'][0]['status'] = 'inProgress'
        pending = list(old['queue'])
        self.current = 'capi-socket'
        os.environ['CODEX_THREAD_ID'] = 'successor'
        with self.assertRaisesRegex(ValueError, 'not released'):
            self.cli('takeover', '--role', 'S', '--thread', 'successor')
        self.assertEqual(self.rows('roles')[0]['thread_id'], 'previous')
        self.assertEqual(old['queue'], pending)
        self.assertEqual(old['turns'][0]['status'], 'inProgress')

    def test_takeover_preserves_native_stop_before_checker_observes_it(self):
        self.add_leaves()
        self.cli('report', '--role', 'W', '--kind', 'checkpoint', '--phase', 'test', '--summary', 'pending result')
        old = self.servers['root-socket'].threads['child']
        old['turns'][0]['status'] = 'interrupted'
        old['status'] = {'type': 'notLoaded'}
        self.current = 'capi-socket'
        os.environ['CODEX_THREAD_ID'] = 'successor'
        result = self.cli('takeover', '--role', 'P', '--thread', 'successor')['role']
        self.assertEqual(result['paused'], 1)
        self.assertIn('native interrupted', result['pause_reason'])
        self.assertEqual(self.cli('attention', '--role', 'P')['state'], 'held')
        self.assertEqual(self.servers['capi-socket'].threads['successor']['queue'], [])
        self.assertEqual(old['queue'], [])
        self.assertEqual(old['turns'][0]['status'], 'interrupted')
        os.environ['CODEX_THREAD_ID'] = 'W'
        self.cli('report', '--role', 'W', '--kind', 'decision', '--phase', 'test', '--summary', 'held by inherited pause')
        self.assertEqual(self.cli('attention', '--role', 'W')['state'], 'held')
        self.assertEqual(self.servers['capi-socket'].threads['successor']['queue'], [])


if __name__ == '__main__':
    unittest.main()
