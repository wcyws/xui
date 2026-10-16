"""Supervisor continuation through the existing checker and original native IDs."""
import json
import os
import sqlite3
import unittest
from unittest.mock import patch

from mailbox import SCHEMA, Store
from rpc import Rejected
import test_events


class HandoffCheckTests(unittest.TestCase):
    setUp = test_events.EventTests.setUp
    tearDown = test_events.EventTests.tearDown
    cli = test_events.EventTests.cli

    def prepare(self, stage='turn_started'):
        with self.s.db:
            self.s.db.execute("UPDATE roles SET state='accepted' WHERE id IN ('P','W')")
        self.n.add_thread('S2')
        self.s.remember_runtime('S2', self.n.socket_path)
        self.result = self.db.parent / 'successor result.json'
        self.result.write_text(json.dumps({'role': 'S', 'successor': True,
            'previous_thread_id': 'S', 'thread_id': 'S2', 'stage': stage}))
        # The predecessor is still finishing, while the successor's first turn ended.
        self.n.threads['S']['status'] = {'type': 'active'}
        self.n.threads['S']['turns'][0]['status'] = 'inProgress'
        with patch.dict(os.environ, CODEX_THREAD_ID='S'):
            return self.cli('defer-handoff', '--file', str(self.result))

    def finish_old(self):
        self.n.threads['S']['status'] = {'type': 'idle'}
        self.n.threads['S']['turns'][0]['status'] = 'completed'

    def release_old(self):
        evidence = self.db.parent / 'handover.md'
        evidence.write_text('Duties and writes handed over; predecessor only finishes its reply.')
        with patch.dict(os.environ, CODEX_THREAD_ID='S'):
            return self.cli('defer-handoff', '--file', str(self.result), '--release', '--evidence', str(evidence))

    def test_released_active_turn_transfers_and_archive_finishes_without_model_wake(self):
        self.prepare()
        self.release_old()
        self.cli('check')
        self.assertEqual(len(self.n.threads['S2']['queue']), 1)
        self.n.consume('S2')
        with patch.dict(os.environ, CODEX_THREAD_ID='S2'):
            result = self.cli('finish-handoff', '--file', str(self.result))
        self.assertEqual(result['role']['thread_id'], 'S2')
        self.assertEqual(result['archive']['state'], 'pending')
        self.assertIsNone(self.s.role('S')['handoff'])
        self.assertFalse(self.n.threads['S']['archived'])
        # Reopen durable state: no original task replay and no new model turn.
        self.s.db.close(); self.s = Store(self.db)
        self.finish_old()
        self.cli('check')
        self.assertTrue(self.n.threads['S']['archived'])
        self.assertEqual(len(self.n.activations), 1)
        self.assertEqual(self.n.threads['S2']['queue'], [])

    def test_new_execution_or_user_queue_cannot_borrow_previous_release(self):
        self.prepare(); self.release_old()
        self.n.call('thread/queue/add', {'threadId': 'S', 'clientUserMessageId': 'user', 'input': []})
        with patch.dict(os.environ, CODEX_THREAD_ID='S2'), self.assertRaisesRegex(ValueError, 'queued input'):
            self.cli('finish-handoff', '--file', str(self.result))
        self.n.threads['S']['queue'].clear()
        self.n.threads['S']['turns'].insert(0, {'id': 'new-business-turn', 'status': 'inProgress', 'items': []})
        self.cli('check')
        self.assertEqual(self.n.threads['S2']['queue'], [])
        with patch.dict(os.environ, CODEX_THREAD_ID='S2'), self.assertRaisesRegex(ValueError, 'not released'):
            self.cli('finish-handoff', '--file', str(self.result))
        self.assertEqual(self.s.role('S')['thread_id'], 'S')

    def test_successor_can_register_missing_pending_but_cannot_release_old_duties(self):
        self.prepare()
        with self.s.db:
            self.s.db.execute("UPDATE roles SET handoff=NULL WHERE id='S'")
        with patch.dict(os.environ, CODEX_THREAD_ID='S2'):
            with self.assertRaises(ValueError):
                self.cli('finish-handoff', '--file', str(self.result))
            self.assertIsNotNone(self.s.role('S')['handoff'])
            with self.assertRaisesRegex(ValueError, 'Only the predecessor'):
                self.cli('defer-handoff', '--file', str(self.result), '--release', '--evidence', 'anything')
        self.finish_old(); self.cli('check')
        self.assertEqual(len(self.n.threads['S2']['queue']), 1)

    def test_ended_successor_wakes_after_predecessor_finishes_and_completion_is_quiet(self):
        self.prepare()
        self.cli('defer-handoff', '--file', str(self.result))
        self.cli('check')
        self.assertEqual(self.n.threads['S2']['queue'], [])
        self.finish_old()
        self.cli('check')
        q = self.n.threads['S2']['queue']
        self.assertEqual(len(q), 1)
        self.assertEqual(self.n.threads['S']['queue'], [])
        text = q[0]['input'][0]['text']
        self.assertIn('finish-handoff', text)
        self.assertIn(str(self.result), text)
        self.cli('check')
        self.assertEqual(len(q), 1)
        self.n.consume('S2')
        self.cli('check')
        self.assertEqual(self.n.threads['S2']['queue'], [])
        with patch.dict(os.environ, CODEX_THREAD_ID='S2'):
            result = self.cli('finish-handoff', '--file', str(self.result))
        self.assertEqual(result['role']['thread_id'], 'S2')
        self.assertTrue(self.n.threads['S']['archived'])
        self.cli('check')
        self.assertEqual(self.n.threads['S2']['queue'], [])

    def test_original_creation_result_can_be_freshly_verified_without_rewriting_it(self):
        self.prepare(stage='turn_started_unverified')
        self.assertEqual(json.loads(self.result.read_text())['stage'], 'turn_started_unverified')
        self.finish_old(); self.cli('check')
        self.assertEqual(len(self.n.threads['S2']['queue']), 1)

    def test_lost_add_reply_reconciles_original_and_unloaded_successor_is_resumed(self):
        self.prepare(); self.finish_old()
        self.n.threads['S2']['status'] = {'type': 'notLoaded'}
        self.n.lose_add_reply = True
        self.cli('check')
        original = self.n.threads['S2']['queue'][0]['clientUserMessageId']
        self.n.lose_add_reply = False
        self.cli('check')
        self.assertEqual(len(self.n.activations), 1)
        self.assertEqual(self.n.activations[0][0], 'S2')
        self.cli('check')
        self.assertEqual(self.n.threads['S2']['queue'], [])
        self.assertEqual(len(self.n.activations), 1)
        self.assertEqual(self.s.one('SELECT * FROM notifications WHERE id=?', (original,))['state'], 'consumed')

    def test_unknown_missing_input_is_not_replayed(self):
        self.prepare(); self.finish_old()
        self.n.lose_add_reply = True
        self.cli('check')
        self.n.threads['S2']['queue'].clear()
        self.n.lose_add_reply = False
        self.cli('check')
        self.cli('check')
        self.assertEqual(self.n.threads['S2']['queue'], [])
        self.assertEqual(self.s.db.execute('SELECT count(*) FROM notifications').fetchone()[0], 1)

    def test_pause_cancels_only_our_input_and_preserves_pending_handoff(self):
        self.prepare(); self.finish_old(); self.cli('check')
        self.n.call('thread/queue/add', {'threadId': 'S2', 'clientUserMessageId': 'user-input',
                                      'input': [{'type': 'text', 'text': 'user work'}]})
        self.cli('pause', '--role', 'S', '--from', 'S', '--reason', 'user paused')
        self.assertEqual([q['clientUserMessageId'] for q in self.n.threads['S2']['queue']], ['user-input'])
        self.cli('check')
        self.assertEqual(len(self.n.threads['S2']['queue']), 1)
        self.cli('unpause', '--role', 'S', '--from', 'S')
        self.cli('check')
        self.assertEqual(len(self.n.threads['S2']['queue']), 2)

    def test_consumed_notice_cannot_bypass_pause_and_explicit_unpause_resumes_pending(self):
        self.prepare(); self.finish_old(); self.cli('check'); self.n.consume('S2')
        self.cli('pause', '--role', 'S', '--from', 'S', '--reason', 'user paused')
        with patch.dict(os.environ, CODEX_THREAD_ID='S2'), self.assertRaises(ValueError):
            self.cli('finish-handoff', '--file', str(self.result))
        self.assertEqual(self.s.role('S')['thread_id'], 'S')
        self.cli('check')
        self.assertEqual(self.n.threads['S2']['queue'], [])
        self.cli('unpause', '--role', 'S', '--from', 'S')
        self.cli('check')
        self.assertEqual(len(self.n.threads['S2']['queue']), 1)
        self.n.consume('S2'); self.cli('check')
        self.assertEqual(self.n.threads['S2']['queue'], [])

    def test_not_ready_native_states_do_not_start_successor(self):
        self.prepare(); self.finish_old()
        for state in ('failed', 'interrupted'):
            self.n.threads['S2']['turns'][0]['status'] = state
            self.cli('check')
            self.assertEqual(self.n.threads['S2']['queue'], [])
        self.n.threads['S2']['turns'][0]['status'] = 'completed'
        self.cli('unpause', '--role', 'S', '--from', 'S')
        self.n.call('thread/queue/add', {'threadId': 'S', 'clientUserMessageId': 'user-input', 'input': []})
        self.cli('check')
        self.assertEqual(self.n.threads['S2']['queue'], [])

    def test_wrong_actor_or_different_successor_cannot_replace_original(self):
        self.prepare()
        with patch.dict(os.environ, CODEX_THREAD_ID='P'), self.assertRaises(ValueError):
            self.cli('defer-handoff', '--file', str(self.result))
        changed = self.db.parent / 'other.json'
        data = json.loads(self.result.read_text()); data['thread_id'] = 'S3'
        changed.write_text(json.dumps(data)); self.n.add_thread('S3')
        with self.assertRaises(ValueError):
            self.cli('defer-handoff', '--file', str(changed))
        self.finish_old(); self.cli('check')
        self.assertEqual(len(self.n.threads['S2']['queue']), 1)
        self.assertEqual(self.n.threads['S3']['queue'], [])

    def test_predecessor_new_turn_ending_is_a_new_continuation_fact(self):
        self.prepare(); self.finish_old(); self.cli('check'); self.n.consume('S2')
        self.n.threads['S']['turns'].insert(0, {'id': 'old-new-turn', 'status': 'inProgress', 'items': []})
        self.n.threads['S']['status'] = {'type': 'active'}
        self.cli('check')
        self.assertEqual(self.n.threads['S2']['queue'], [])
        self.finish_old(); self.cli('check')
        self.assertEqual(len(self.n.threads['S2']['queue']), 1)
        self.cli('check')
        self.assertEqual(len(self.n.threads['S2']['queue']), 1)

    def test_explicit_add_rejection_can_retry_without_recreating_successor(self):
        self.prepare(); self.finish_old()
        original = self.n.call
        def rejected(method, params):
            if method == 'thread/queue/add':
                raise Rejected('TEST explicit rejection')
            return original(method, params)
        with patch.object(self.n, 'call', side_effect=rejected):
            self.cli('check')
        self.assertEqual(self.n.threads['S2']['queue'], [])
        self.cli('check')
        self.assertEqual(len(self.n.threads['S2']['queue']), 1)

    def test_business_messages_do_not_coalesce_into_or_cancel_handoff_notice(self):
        self.prepare(); self.finish_old(); self.cli('check')
        handoff_id = self.n.threads['S2']['queue'][0]['clientUserMessageId']
        self.s.takeover('S', 'S2', self.n)
        self.n.add_thread('P2')
        self.s.register('P2', 'PM', 'S', 'P2', 'test', 'contract', self.n)
        result = self.cli('report', '--role', 'P2', '--kind', 'decision', '--phase', 'choice',
                          '--summary', 'choose', '--evidence', 'task.md')
        self.assertNotEqual(result['notification']['id'], handoff_id)
        self.assertEqual(len(self.n.threads['S2']['queue']), 2)
        with patch.dict(os.environ, CODEX_THREAD_ID='S2'):
            self.cli('handle', '--role', 'S', '--message', str(result['message_id']), '--note', 'resolved')
        self.assertEqual([q['clientUserMessageId'] for q in self.n.threads['S2']['queue']], [handoff_id])

    def test_takeover_alone_does_not_authorize_checker_archive(self):
        self.prepare(); self.finish_old()
        self.s.takeover('S', 'S2', self.n)
        self.cli('check')
        self.assertIsNone(self.s.role('S')['handoff'])
        self.assertFalse(self.n.threads['S']['archived'])
        self.assertEqual(self.s.db.execute('SELECT count(*) FROM archive_tasks').fetchone()[0], 0)

    def test_ancestor_unpause_releases_descendant_handoff_but_keeps_local_pause(self):
        for role, manager in [('P', 'S'), ('W', 'P')]:
            new = role + '2'
            self.n.add_thread(new)
            self.s.remember_runtime(new, self.n.socket_path)
            result = self.db.parent / (role + '-successor.json')
            result.write_text(json.dumps({'role': role, 'successor': True,
                'previous_thread_id': role, 'thread_id': new}))
            self.cli('defer-handoff', '--file', str(result))
        self.cli('check')
        self.n.consume('P2'); self.n.consume('W2')
        self.cli('pause', '--role', 'W', '--from', 'P', '--reason', 'local pause')
        self.cli('pause', '--role', 'S', '--from', 'S', '--reason', 'ancestor pause')
        self.cli('unpause', '--role', 'S', '--from', 'S')
        self.assertEqual(self.n.threads['P2']['queue'], [])  # unpause itself does not activate
        self.cli('check')
        self.assertEqual(len(self.n.threads['P2']['queue']), 1)
        self.assertEqual(self.s.role('W')['paused'], 1)
        self.assertEqual(self.n.threads['W2']['queue'], [])
        self.cli('check')
        self.assertEqual(len(self.n.threads['P2']['queue']), 1)
        self.cli('unpause', '--role', 'W', '--from', 'P')
        self.cli('check')
        self.assertEqual(len(self.n.threads['W2']['queue']), 1)

    def test_defer_after_binding_does_not_reopen_handoff_while_archive_pending(self):
        self.prepare(); self.release_old()
        with patch.dict(os.environ, CODEX_THREAD_ID='S2'):
            result = self.cli('finish-handoff', '--file', str(self.result))
            self.assertEqual(result['archive']['state'], 'pending')
            self.assertIsNone(self.s.role('S')['handoff'])
            again = self.cli('defer-handoff', '--file', str(self.result))
            self.assertEqual(again['state'], 'complete')
            self.assertIsNone(self.s.role('S')['handoff'])
        self.assertEqual(self.s.one("SELECT state FROM archive_tasks WHERE thread_id='S'")['state'], 'pending')

    def test_message_phase_migration_preserves_history_and_role_state(self):
        with self.s.db:
            mid = self.s.message('P', 'S', 'checkpoint', 'historical checkpoint', ['old.md'])
            self.s.db.execute('ALTER TABLE messages DROP COLUMN phase')
        roles_before = [tuple(r) for r in self.s.db.execute('SELECT * FROM roles')]
        message_before = self.s.one('SELECT * FROM messages WHERE id=?', (mid,))
        self.assertTrue(self.s.migrate()['migrated'])
        migrated = self.s.one('SELECT * FROM messages WHERE id=?', (mid,))
        self.assertIsNone(migrated['phase'])
        self.assertEqual({k: migrated[k] for k in message_before}, message_before)
        self.assertEqual([tuple(r) for r in self.s.db.execute('SELECT * FROM roles')], roles_before)
        self.assertFalse(self.s.migrate()['migrated'])

    def test_archive_table_migration_preserves_all_existing_role_facts(self):
        before = [tuple(r) for r in self.s.db.execute('SELECT * FROM roles')]
        with self.s.db:
            self.s.db.execute('DROP TABLE archive_tasks')
        self.assertTrue(self.s.migrate()['migrated'])
        self.assertEqual([tuple(r) for r in self.s.db.execute('SELECT * FROM roles')], before)
        self.assertEqual(self.s.db.execute('SELECT count(*) FROM archive_tasks').fetchone()[0], 0)
        self.assertFalse(self.s.migrate()['migrated'])

    def test_schema_migration_does_not_pause_current_roles(self):
        old = self.db.parent / 'before.sqlite3'
        schema = SCHEMA.replace(' ,handoff TEXT\n', '')
        self.assertNotEqual(schema, SCHEMA)
        with sqlite3.connect(old) as db:
            db.executescript(schema)
            db.execute("INSERT INTO roles(id,kind,thread_id,cwd,goal,contract_ref,updated_at) VALUES('S','Supervisor','S','/test/S','goal','contract','now')")
        store = Store(old)
        try:
            before = store.role('S')
            self.assertTrue(store.migrate()['migrated'])
            after = store.role('S')
            self.assertEqual({k: after[k] for k in before}, before)
            self.assertEqual(after['paused'], 0)
            self.assertFalse(store.migrate()['migrated'])
        finally:
            store.db.close()


if __name__ == '__main__':
    unittest.main()
