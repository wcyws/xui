"""Mechanical tails retain original identity and stop at failed prerequisites."""
import json
import os
import unittest
from unittest.mock import patch
import test_events
from mailbox import Store


class CloseoutTests(unittest.TestCase):
    def setUp(self):
        test_events.EventTests.setUp(self)
        with self.s.db:
            self.s.db.execute("UPDATE roles SET state='accepted' WHERE id='W'")
        self.evidence = self.db.parent / 'review.md'
        self.evidence.write_text('Manager independently reviewed the complete delivered goal.')
    tearDown = test_events.EventTests.tearDown
    cli = test_events.EventTests.cli
    report = test_events.EventTests.report

    def close(self, delivery):
        return self.cli('close', '--from', 'S', '--role', 'P', '--delivery', str(delivery), '--evidence', str(self.evidence))

    def handoff(self):
        path = self.db.parent / 'created.json'
        if not path.exists():
            path.write_text(json.dumps({'role': 'P', 'successor': True, 'thread_id': 'P2',
                                        'previous_thread_id': 'P', 'stage': 'turn_started'}))
        return self.cli('finish-handoff', '--file', str(path))

    def test_close_accepts_archives_and_repeats_original_result(self):
        delivery = self.report('P', 'delivered')['message_id']
        result = self.close(delivery)
        self.assertEqual(result['archive']['id'], 'P')
        self.assertEqual(self.s.role('P')['state'], 'accepted')
        self.assertEqual(self.close(delivery)['archive']['id'], 'P')

    def test_close_reconciles_lost_archive_response_without_resubmitting(self):
        delivery = self.report('P', 'delivered')['message_id']
        call = self.n.call
        def lost(method, params):
            result = call(method, params)
            if method == 'thread/archive':
                raise TimeoutError('reply lost after archive')
            return result
        with patch.object(self.n, 'call', side_effect=lost):
            result = self.close(delivery)
            self.assertEqual(result['role']['state'], 'accepted')
            self.assertEqual(result['archive']['state'], 'unknown')
        with patch.object(self.n, 'call', side_effect=lambda m,p: (_ for _ in ()).throw(AssertionError('resent')) if m == 'thread/archive' else call(m,p)):
            self.assertEqual(self.close(delivery)['archive']['id'], 'P')

    def test_unconfirmed_archive_is_not_resent_and_explicit_pause_holds_pending_tail(self):
        delivery = self.report('P', 'delivered')['message_id']
        original = self.n.call
        def lost(method, params):
            if method == 'thread/archive':
                raise TimeoutError('unknown archive submission')
            return original(method, params)
        with patch.object(self.n, 'call', side_effect=lost):
            self.assertEqual(self.close(delivery)['archive']['state'], 'unknown')
        with patch.object(self.n, 'call', side_effect=lambda m,p: (_ for _ in ()).throw(AssertionError('resent')) if m == 'thread/archive' else original(m,p)):
            self.cli('check')
            self.assertEqual(self.close(delivery)['archive']['state'], 'unknown')
        self.assertFalse(self.n.threads['P']['archived'])

    def test_pause_and_remaining_user_input_hold_only_requested_archive(self):
        self.n.threads['P']['status'] = {'type': 'active'}
        self.n.threads['P']['turns'][0]['status'] = 'inProgress'
        delivery = self.report('P', 'delivered')['message_id']
        self.close(delivery)
        self.n.threads['P']['status'] = {'type': 'idle'}
        self.n.threads['P']['turns'][0]['status'] = 'completed'
        self.cli('pause', '--from', 'S', '--role', 'S', '--reason', 'user pause')
        self.cli('check')
        self.assertFalse(self.n.threads['P']['archived'])
        self.cli('unpause', '--from', 'S', '--role', 'S')
        self.n.call('thread/queue/add', {'threadId': 'P', 'clientUserMessageId': 'user', 'input': []})
        self.cli('check')
        self.assertFalse(self.n.threads['P']['archived'])
        self.n.threads['P']['queue'].clear()
        self.cli('check')
        self.assertTrue(self.n.threads['P']['archived'])

    def test_close_never_accepts_failed_or_user_queued_thread(self):
        delivery = self.report('P', 'delivered')['message_id']
        for state in ('failed', 'queued'):
            with self.subTest(state=state):
                t = self.n.threads['P']; t['turns'][0]['status'] = state if state != 'queued' else 'completed'
                if state == 'queued':
                    self.n.call('thread/queue/add', {'threadId': 'P', 'clientUserMessageId': 'user', 'input': []})
                with self.assertRaises(ValueError):
                    self.close(delivery)
                self.assertEqual(self.s.role('P')['state'], 'delivered')
                self.assertFalse(t['archived'])

    def test_missing_or_empty_evidence_stops_before_acceptance_and_archive(self):
        delivery = self.report('P', 'delivered')['message_id']
        for missing in (True, False):
            if missing:
                self.evidence.unlink()
            else:
                self.evidence.write_text('')
            with self.assertRaisesRegex(ValueError, 'missing or empty'):
                self.close(delivery)
            self.assertEqual(self.s.role('P')['state'], 'delivered')
            self.assertFalse(self.n.threads['P']['archived'])
            self.assertEqual(self.s.db.execute('SELECT count(*) FROM archive_tasks').fetchone()[0], 0)

    def test_active_delivery_accepts_and_archive_pending_does_not_wake_accepted_role(self):
        self.n.threads['P']['status'] = {'type': 'active'}
        self.n.threads['P']['turns'][0]['status'] = 'inProgress'
        delivery = self.report('P', 'delivered')['message_id']
        result = self.close(delivery)
        self.assertEqual(result['role']['state'], 'accepted')
        self.assertEqual(result['archive']['state'], 'pending')
        self.n.threads['P']['status'] = {'type': 'idle'}
        self.n.threads['P']['turns'][0]['status'] = 'completed'
        self.cli('check')
        self.assertTrue(self.n.threads['P']['archived'])
        self.assertEqual(self.n.activations, [])
        self.assertEqual(self.s.role('P')['state'], 'accepted')

    def test_close_keeps_unfinished_child_chain_and_wrong_manager_untouched(self):
        delivery = self.report('P', 'delivered')['message_id']
        with self.s.db:
            self.s.db.execute("UPDATE roles SET state='working' WHERE id='W'")
        with self.assertRaises(ValueError):
            self.close(delivery)
        with patch.dict(os.environ, CODEX_THREAD_ID='P'), self.assertRaises(ValueError):
            self.close(delivery)
        self.assertFalse(self.n.threads['P']['archived'])

    def test_handoff_uses_original_pair_and_does_not_rebind_again_on_retry(self):
        self.n.add_thread('P2')
        with patch.dict(os.environ, CODEX_THREAD_ID='P2'):
            result = self.handoff()
            self.assertEqual(result['role']['thread_id'], 'P2')
            self.assertEqual(result['archive']['id'], 'P')
            self.assertEqual(self.handoff()['archive']['id'], 'P')
        self.assertFalse(self.n.threads['P2']['archived'])

    def test_old_turn_reactivation_after_takeover_blocks_archive_and_same_result_resumes(self):
        self.n.add_thread('P2')
        original = Store.takeover
        def reactivate(store, *args):
            result = original(store, *args)
            self.n.threads['P']['turns'][0]['status'] = 'inProgress'
            return result
        with patch.dict(os.environ, CODEX_THREAD_ID='P2'), patch('mailbox.Store.takeover', autospec=True, side_effect=reactivate):
            self.assertEqual(self.handoff()['archive']['state'], 'pending')
        self.assertEqual(self.s.role('P')['thread_id'], 'P2')
        self.assertFalse(self.n.threads['P']['archived'])
        self.n.threads['P']['turns'][0]['status'] = 'completed'
        with patch.dict(os.environ, CODEX_THREAD_ID='P2'):
            self.assertEqual(self.handoff()['archive']['id'], 'P')

    def test_handoff_rejects_wrong_actor_stale_binding_and_user_queue(self):
        self.n.add_thread('P2')
        with patch.dict(os.environ, CODEX_THREAD_ID='S'), self.assertRaises(ValueError):
            self.handoff()
        self.n.call('thread/queue/add', {'threadId': 'P', 'clientUserMessageId': 'user', 'input': []})
        with patch.dict(os.environ, CODEX_THREAD_ID='P2'), self.assertRaises(ValueError):
            self.handoff()
        self.assertEqual(self.s.role('P')['thread_id'], 'P')
        self.n.threads['P']['queue'].clear()
        with self.s.db:
            self.s.db.execute("UPDATE roles SET thread_id='P3' WHERE id='P'")
        with patch.dict(os.environ, CODEX_THREAD_ID='P2'), self.assertRaises(ValueError):
            self.handoff()



if __name__ == '__main__':
    unittest.main()
