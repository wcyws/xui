"""An explicit risk decision survives progress before a successor exists."""
import json
import os
import unittest
from unittest.mock import patch

from mailbox import Store
import test_events
import test_mailbox


class HandoffRequestTests(unittest.TestCase):
    setUp = test_events.EventTests.setUp
    tearDown = test_events.EventTests.tearDown
    cli = test_events.EventTests.cli

    def request(self, role='S', sender=None, mode='auto'):
        return self.cli('request-handoff', '--from', sender or role, '--role', role,
                        '--reason', 'Repeated authorization confusion; safe handoff required',
                        '--evidence', 'original-task#risk', '--mode', mode)

    def test_root_decision_survives_progress_reopen_and_checker_without_successor(self):
        for tid in ('P', 'W'):
            self.n.threads[tid]['status'] = {'type': 'active'}
            self.n.threads[tid]['turns'][0]['status'] = 'inProgress'
        first = self.request()
        self.cli('report', '--role', 'S', '--kind', 'status', '--phase', 'checkpoint',
                 '--summary', 'PM local repair completed; goal incomplete')
        self.s.db.close(); self.s = Store(self.db)
        for _ in range(2):
            self.assertEqual(self.cli('check')['problems'], [])
        role = self.s.role('S')
        self.assertEqual(role['state'], 'needs_decision')
        intent = json.loads(role['handoff'])
        self.assertIsNone(intent['thread_id'])
        self.assertEqual(intent['request_message_id'], first['message_id'])
        self.assertEqual(len(self.n.activations), 0)
        self.assertEqual(self.n.threads['S']['queue'], [])
        self.assertEqual(self.cli('attention', '--role', 'S')['messages'][0]['id'], first['message_id'])
        self.assertFalse(self.s.role('P')['paused'])
        self.assertEqual(self.n.threads['W']['status']['type'], 'active')

    def test_self_handoff_does_not_requeue_predecessor_or_successor(self):
        for tid in ('S', 'P', 'W'):
            self.n.threads[tid]['status'] = {'type': 'active'}
            self.n.threads[tid]['turns'][0]['status'] = 'inProgress'
        first = self.request()
        self.assertEqual(self.n.threads['S']['queue'], [])
        self.assertEqual(first['notification']['state'], 'quiet')
        self.n.add_thread('S2')
        self.s.remember_runtime('S2', self.n.socket_path)
        result = self.db.parent/'self-successor.json'
        result.write_text(json.dumps({'role': 'S', 'successor': True,
                          'previous_thread_id': 'S', 'thread_id': 'S2', 'stage': 'turn_started'}))
        evidence = self.db.parent/'released.md'
        evidence.write_text('Original goal unfinished; all execution handed to S2.\n')
        with patch.dict(os.environ, CODEX_THREAD_ID='S'):
            self.cli('defer-handoff', '--file', str(result), '--release', '--evidence', str(evidence))
            self.cli('report', '--role', 'S', '--kind', 'status', '--phase', 'released',
                     '--summary', 'Only final reply remains')
        self.cli('check')
        self.assertEqual(self.n.threads['S']['queue'], [])
        with patch.dict(os.environ, CODEX_THREAD_ID='S2'):
            done = self.cli('finish-handoff', '--file', str(result))
            self.assertEqual(done['role']['thread_id'], 'S2')
            self.assertEqual(done['archive']['state'], 'pending')
            self.assertEqual(self.cli('attention', '--role', 'S')['messages'][0]['id'], first['message_id'])
            self.cli('push', '--role', 'S')
            self.assertEqual(self.n.threads['S2']['queue'], [])
            self.cli('handle', '--role', 'S', '--message', str(first['message_id']),
                     '--note', 'Same goal now continued by S2')
        self.assertEqual(self.n.activations, [])

    def test_child_and_manager_can_request_only_along_original_chain(self):
        with patch.dict(os.environ, CODEX_THREAD_ID='P'):
            result = self.request('P')
        self.assertEqual(self.s.one('SELECT recipient FROM messages WHERE id=?',
                                   (result['message_id'],))['recipient'], 'S')
        self.assertEqual(self.s.role('P')['parent'], 'S')
        self.assertEqual(self.s.role('P')['goal'], 'test')
        with patch.dict(os.environ, CODEX_THREAD_ID='S'):
            with self.assertRaises(ValueError):
                self.request('W', sender='S')
        with patch.dict(os.environ, CODEX_THREAD_ID='P'):
            self.request('W', sender='P')
        self.assertEqual(self.s.role('W')['state'], 'needs_decision')

    def test_ordinary_replies_cannot_close_or_replace_pending_decision(self):
        first = self.request()
        with self.assertRaisesRegex(ValueError, 'handoff'):
            self.cli('handle', '--role', 'S', '--message', str(first['message_id']),
                     '--note', 'Local issue repaired; continue')
        with self.assertRaisesRegex(ValueError, 'handoff'):
            self.cli('report', '--role', 'S', '--kind', 'delivered', '--phase', 'done',
                     '--summary', 'Close goal instead', '--evidence', 'result.md')
        with self.assertRaisesRegex(ValueError, 'handoff'):
            self.s.check_registration('P2', 'PM', 'S')
        again = self.request()
        self.assertEqual(again['message_id'], first['message_id'])
        self.assertEqual(self.s.db.execute("SELECT count(*) FROM messages WHERE kind='decision'").fetchone()[0], 1)

    def test_manual_root_is_quiet_and_does_not_automatically_create(self):
        request = self.request(mode='manual')
        self.assertEqual(self.n.threads['S']['queue'], [])
        for role in ('P', 'W'):
            self.n.threads[role]['status'] = {'type': 'active'}
            self.n.threads[role]['turns'][0]['status'] = 'inProgress'
        self.cli('check')
        self.assertEqual(self.n.threads['S']['queue'], [])
        with self.assertRaisesRegex(ValueError, 'manual'):
            self.s.create({'role': 'S'}, self.db.parent/'new.json', self.n, successor=True)
        self.assertIsNotNone(self.s.role('S')['handoff'])
        self.assertEqual(self.cli('attention', '--role', 'S')['messages'][0]['id'], request['message_id'])

    def test_request_transitions_to_existing_transfer_and_resolves_only_after_binding(self):
        request = self.request('P')
        self.n.consume('S')
        self.n.add_thread('P2')
        self.s.remember_runtime('P2', self.n.socket_path)
        result = self.db.parent/'successor.json'
        result.write_text(json.dumps({'role': 'P', 'successor': True,
                          'previous_thread_id': 'P', 'thread_id': 'P2', 'stage': 'turn_started'}))
        with patch.dict(os.environ, CODEX_THREAD_ID='P'):
            self.cli('defer-handoff', '--file', str(result))
        self.assertEqual(json.loads(self.s.role('P')['handoff'])['request_message_id'], request['message_id'])
        with patch.dict(os.environ, CODEX_THREAD_ID='P2'):
            finished = self.cli('finish-handoff', '--file', str(result))
        self.assertEqual(finished['role']['thread_id'], 'P2')
        self.assertEqual(finished['role']['goal'], 'test')
        self.assertEqual(finished['role']['parent'], 'S')
        self.assertIsNone(finished['role']['handoff'])
        self.cli('handle', '--role', 'S', '--message', str(request['message_id']), '--note', 'P2 actually bound')
        with patch.dict(os.environ, CODEX_THREAD_ID='P2'):
            self.cli('report', '--role', 'P', '--kind', 'status', '--phase', 'continue', '--summary', 'Original goal continues')
        self.assertEqual(self.s.role('P')['state'], 'working')
        self.assertEqual(self.s.role('W')['parent'], 'P')
        self.assertTrue(self.n.threads['P']['archived'])

    def test_migrated_manager_creates_child_for_the_named_manual_decision(self):
        first = self.request('P', mode='manual')
        self.n.add_thread('S2')
        self.s.remember_runtime('S2', 'new-account')
        with self.s.db:
            self.s.db.execute("UPDATE roles SET thread_id='S2' WHERE id='S'")
        server = test_mailbox.CreationServer(self.db, self.db.parent/'rollout.jsonl')
        server.expected_role, server.expected_binding = 'P', 'P'
        request = test_mailbox.MailboxTests.create_request(self)
        request['role'] = 'P'
        result = self.db.parent/'successor.json'
        with patch.dict(os.environ, CODEX_THREAD_ID='S2'):
            request['account_migration_decision'] = first['message_id']
            with self.assertRaisesRegex(ValueError, 'manual'):
                self.s.create(request, result, server, successor=True)
            server.socket_path = 'new-account'
            request['account_migration_decision'] += 1
            with self.assertRaisesRegex(ValueError, 'manual'):
                self.s.create(request, result, server, successor=True)
            request['account_migration_decision'] = first['message_id']
            self.s.create(request, result, server, successor=True)
            with self.assertRaisesRegex(ValueError, 'already recorded'):
                self.s.create(request, result, server, successor=True)
        self.assertEqual(server.calls, ['thread/start', 'turn/start'])
        intent = json.loads(self.s.role('P')['handoff'])
        self.assertEqual((intent['request_message_id'], intent['mode'], intent['thread_id']),
                         (first['message_id'], 'manual', 'new-thread'))

    def test_healthy_work_and_local_errors_do_not_request_handoff(self):
        self.cli('report', '--role', 'S', '--kind', 'status', '--phase', 'long-validation',
                 '--summary', 'Long work and repaired command; all constraints understood')
        self.s.check_registration('P2', 'PM', 'S')
        self.assertIsNone(self.s.role('S')['handoff'])
        self.assertEqual(self.s.role('S')['state'], 'working')
        self.assertEqual(self.n.threads['S']['queue'], [])

    def test_manual_user_created_successor_uses_original_takeover_without_result_file(self):
        first = self.request(mode='manual')
        self.n.add_thread('S2')
        self.s.remember_runtime('S2', self.n.socket_path)
        with patch.dict(os.environ, CODEX_THREAD_ID='S2'):
            result = self.cli('takeover', '--role', 'S', '--thread', 'S2')
            self.assertEqual(result['role']['thread_id'], 'S2')
            self.assertIsNone(result['role']['handoff'])
            self.cli('handle', '--role', 'S', '--message', str(first['message_id']),
                     '--note', 'User-created successor bound; original goal preserved')
        self.assertEqual(self.s.role('P')['parent'], 'S')
        self.assertFalse(self.n.threads['S']['archived'])

    def test_pause_retains_request_and_does_not_stop_children_without_user_pause(self):
        first = self.request()
        self.cli('pause', '--from', 'S', '--role', 'S', '--reason', 'Explicit user pause')
        self.cli('check')
        self.assertEqual(self.cli('attention', '--role', 'S')['state'], 'held')
        self.assertEqual(json.loads(self.s.role('S')['handoff'])['request_message_id'], first['message_id'])
        self.assertEqual(self.n.threads['S']['queue'], [])
        self.cli('unpause', '--from', 'S', '--role', 'S')
        self.cli('check')
        self.assertIsNotNone(self.s.role('S')['handoff'])

    def test_requested_successor_creation_preserves_intent_and_cannot_duplicate(self):
        first = self.request()
        request = test_mailbox.MailboxTests.create_request(self)
        request = {k: v for k, v in request.items() if k in ('create', 'start', 'work_interval')}
        request['role'] = 'S'
        server = test_mailbox.CreationServer(self.db, self.db.parent/'rollout.jsonl')
        server.expected_role, server.expected_binding = 'S', 'S'
        with patch.dict(os.environ, CODEX_THREAD_ID='S'):
            result = self.s.create(request, self.db.parent/'result.json', server, successor=True)
            with self.assertRaisesRegex(ValueError, 'already recorded'):
                self.s.create(request, self.db.parent/'duplicate.json', server, successor=True)
        self.assertEqual(server.calls, ['thread/start', 'turn/start'])
        pending = json.loads(self.s.role('S')['handoff'])
        self.assertEqual(pending['thread_id'], result['thread_id'])
        self.assertEqual(pending['request_message_id'], first['message_id'])
        self.assertEqual(self.s.role('S')['thread_id'], 'S')

    def test_unknown_request_notice_keeps_original_input_and_decision(self):
        self.n.lose_add_reply = True
        first = self.request('P')
        self.assertEqual(first['notification']['state'], 'unknown')
        self.n.lose_add_reply = False
        original = self.n.threads['S']['queue'][0]['clientUserMessageId']
        self.assertEqual(self.request('P')['message_id'], first['message_id'])
        self.cli('check')
        self.assertEqual([q['clientUserMessageId'] for q in self.n.threads['S']['queue']], [original])

    def test_lost_creation_reply_keeps_original_attempt_before_successor_id_exists(self):
        self.request()
        request = test_mailbox.MailboxTests.create_request(self)
        request = {k: v for k, v in request.items() if k in ('create', 'start', 'work_interval')}
        request['role'] = 'S'
        server = test_mailbox.CreationServer(self.db, self.db.parent/'rollout.jsonl')
        result_path = self.db.parent/'original.json'
        with patch.dict(os.environ, CODEX_THREAD_ID='S'):
            with patch.object(server, 'call', side_effect=TimeoutError('reply unknown')) as call:
                result = self.s.create(request, result_path, server, successor=True)
                with self.assertRaisesRegex(ValueError, 'already recorded'):
                    self.s.create(request, self.db.parent/'replacement.json', server, successor=True)
                self.assertEqual(call.call_count, 1)
        self.assertIsNone(result['thread_id'])
        pending = json.loads(self.s.role('S')['handoff'])
        self.assertEqual(pending['result_path'], str(result_path))
        self.assertIsNone(pending['thread_id'])

    def test_user_created_successor_cannot_take_over_unreleased_active_predecessor(self):
        self.request(mode='manual')
        self.n.threads['S']['status'] = {'type': 'active'}
        self.n.threads['S']['turns'][0]['status'] = 'inProgress'
        self.n.add_thread('S2')
        self.s.remember_runtime('S2', self.n.socket_path)
        with patch.dict(os.environ, CODEX_THREAD_ID='S2'):
            with self.assertRaisesRegex(ValueError, 'not released'):
                self.cli('takeover', '--role', 'S', '--thread', 'S2')
        self.assertEqual(self.s.role('S')['thread_id'], 'S')
        self.assertIsNone(json.loads(self.s.role('S')['handoff'])['thread_id'])
