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

    def for_thread(self, _):
        return self

    def call(self, method, params):
        if 'threadId' in params and params['threadId'] not in self.threads:
            raise Rejected('no rollout found for thread id ' + params['threadId'])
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


if __name__ == '__main__':
    unittest.main()
