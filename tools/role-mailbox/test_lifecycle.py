"""Lifecycle transitions at public commands with real SQLite/native boundaries."""
import json
import unittest
from unittest.mock import patch
import events
from rpc import Rejected
import test_events


class LifecycleTests(unittest.TestCase):
    setUp = test_events.EventTests.setUp
    tearDown = test_events.EventTests.tearDown
    cli = test_events.EventTests.cli
    report = test_events.EventTests.report

    def test_pre_submission_failure_does_not_strand_report(self):
        call = self.n.call
        reads = 0
        def fail_last_read(method, params):
            nonlocal reads
            if method == 'thread/read' and params['threadId'] == 'P':
                reads += 1
                if reads == 3:
                    raise TimeoutError('eligibility read failed before queue/add')
            return call(method, params)
        with patch.object(self.n, 'call', side_effect=fail_last_read):
            first = self.report('W', 'blocked')
        self.assertEqual(self.n.threads['P']['queue'], [])
        self.assertTrue(first['notification'].get('reason') or first['notification'].get('error'))
        events.check(self.s, self.n)
        self.assertEqual(len(self.n.threads['P']['queue']), 1)
        self.assertEqual([m['id'] for m in events.pending(self.s, 'P')], [first['message_id']])
        events.check(self.s, self.n)
        self.assertEqual(len(self.n.threads['P']['queue']), 1)

    def test_definite_queue_rejection_does_not_block_later_delivery(self):
        call = self.n.call
        def reject_add(method, params):
            if method == 'thread/queue/add':
                raise Rejected('queue temporarily unavailable')
            return call(method, params)
        with patch.object(self.n, 'call', side_effect=reject_add):
            first = self.report('W', 'blocked')
        self.assertEqual(self.n.threads['P']['queue'], [])
        self.assertEqual(first['notification']['state'], 'rejected')
        events.check(self.s, self.n)
        self.assertEqual(len(self.n.threads['P']['queue']), 1)
        self.assertEqual([m['id'] for m in events.pending(self.s, 'P')], [first['message_id']])

    def test_resume_rejection_after_add_keeps_original_queue_request(self):
        self.n.threads['P']['status'] = {'type': 'notLoaded'}
        call = self.n.call
        def reject_resume(method, params):
            if method == 'thread/resume':
                raise Rejected('resume unavailable')
            return call(method, params)
        with patch.object(self.n, 'call', side_effect=reject_resume):
            first = self.report('W', 'blocked')
        self.assertEqual(first['notification']['state'], 'queued')
        original = self.n.threads['P']['queue'][0]['id']
        events.check(self.s, self.n)
        self.assertEqual(self.n.activations, [('P', original)])
        self.assertEqual(len(events.pending(self.s, 'P')), 1)

    def test_pause_recovery_releases_consumed_unhandled_report_once(self):
        first = self.report('W', 'blocked')
        self.n.consume('P')
        events.reconcile(self.s, first['notification'], self.n)
        self.cli('pause', '--role', 'P', '--from', 'S', '--reason', 'user pause')
        self.assertEqual(self.cli('attention', '--role', 'P')['state'], 'held')
        events.check(self.s, self.n)
        self.assertEqual(self.n.threads['P']['queue'], [])
        self.cli('unpause', '--role', 'P', '--from', 'S')
        events.check(self.s, self.n)
        self.assertEqual(len(self.n.threads['P']['queue']), 1)
        self.n.consume('P')
        self.cli('handle', '--role', 'P', '--message', str(first['message_id']), '--note', 'resolved')
        self.cli('pause', '--role', 'P', '--from', 'S', '--reason', 'pause again')
        self.cli('unpause', '--role', 'P', '--from', 'S')
        events.check(self.s, self.n)
        self.assertEqual(self.n.threads['P']['queue'], [])

    def test_pause_and_takeover_do_not_replay_unresolved_native_submission(self):
        self.n.lose_add_reply = True
        report = self.report('W', 'blocked')
        self.n.lose_add_reply = False
        original = self.n.threads['P']['queue'].pop()
        # Neither the queue nor turn history currently establishes the outcome.
        with self.assertRaisesRegex(RuntimeError, 'unresolved'):
            self.cli('pause', '--role', 'P', '--from', 'S', '--reason', 'user pause')
        self.assertEqual(self.s.role('P')['paused'], 1)
        self.n.add_thread('P2')
        with self.assertRaisesRegex(RuntimeError, 'unresolved'):
            self.cli('takeover', '--role', 'P', '--thread', 'P2')
        self.assertEqual(self.s.role('P')['thread_id'], 'P')
        self.cli('unpause', '--role', 'P', '--from', 'S')
        events.check(self.s, self.n)
        additional = self.report('W', 'decision', 'new fact while cleanup unresolved')
        self.assertEqual(additional['notification']['state'], 'held')
        self.assertEqual(self.n.threads['P']['queue'], [])
        self.assertEqual(self.s.one('SELECT * FROM messages WHERE id=?',
                                   (report['message_id'],))['notification_id'], report['notification']['id'])
        # Original input becomes observable: retire only after confirmed removal.
        self.n.threads['P']['queue'].append(original)
        self.cli('pause', '--role', 'P', '--from', 'S', '--reason', 'user pause')
        self.cli('unpause', '--role', 'P', '--from', 'S')
        events.check(self.s, self.n)
        self.assertEqual(len(self.n.threads['P']['queue']), 1)

    def test_send_refreshes_after_resume_consumes_pending_input(self):
        self.report('W', 'checkpoint')
        self.n.threads['P']['status'] = {'type': 'notLoaded'}
        call = self.n.call
        starts = []
        def resume_into_turn(method, params):
            if method == 'thread/resume':
                result = call(method, params)
                self.n.threads['P']['status'] = {'type': 'active'}
                self.n.threads['P']['turns'][0]['status'] = 'inProgress'
                return result
            if method == 'turn/start':
                starts.append(params)
                raise Rejected('turn already in progress')
            if method == 'turn/steer':
                self.assertEqual(params['expectedTurnId'], self.n.threads['P']['turns'][0]['id'])
                return {'turnId': params['expectedTurnId']}
            return call(method, params)
        body = self.db.parent / 'instruction.txt'
        body.write_text('continue original task')
        with patch.object(self.n, 'call', side_effect=resume_into_turn):
            result = self.cli('send', '--from', 'S', '--to', 'P', '--id', 'after-resume',
                              '--file', str(body), '--model', 'test-model', '--effort', 'high')
        self.assertEqual(result['method'], 'turn/steer')
        self.assertEqual(result['transport'], 'accepted')
        self.assertEqual(starts, [])

    def test_cleanup_consumption_blocks_takeover(self):
        self.check_cleanup_consumption('takeover')

    def test_cleanup_consumption_blocks_archive(self):
        self.check_cleanup_consumption('archive')

    def test_cleanup_consumption_blocks_acceptance_until_reporting_turn_ends(self):
        self.check_cleanup_consumption('accept')

    def check_cleanup_consumption(self, action):
        self.report('W', 'blocked')
        with self.s.db:
            self.s.db.execute("UPDATE roles SET state='accepted' WHERE id='W'")
        delivery = self.report('P', 'delivered') if action == 'accept' else None
        self.n.add_thread('P2')
        call = self.n.call
        def consume_during_delete(method, params):
            if method == 'thread/queue/delete' and params['threadId'] == 'P':
                self.n.consume('P')
                self.n.threads['P']['status'] = {'type': 'active'}
                self.n.threads['P']['turns'][0]['status'] = 'inProgress'
                return {'deleted': False}
            return call(method, params)
        with patch.object(self.n, 'call', side_effect=consume_during_delete):
            with self.assertRaisesRegex(ValueError, 'turn to end|not released|turn changed'):
                if action == 'takeover':
                    self.cli('takeover', '--role', 'P', '--thread', 'P2')
                elif action == 'accept':
                    self.cli('accept', '--from', 'S', '--role', 'P', '--delivery',
                             str(delivery['message_id']), '--evidence', 'review.md')
                else:
                    request = self.db.parent / 'archive.json'
                    request.write_text(json.dumps({'threadId': 'P'}))
                    self.cli('rpc', 'thread/archive', '--file', str(request))
        self.assertEqual(self.s.role('P')['thread_id'], 'P')
        self.assertFalse(self.n.threads['P']['archived'])
        if action == 'accept':
            self.assertEqual(self.s.role('P')['state'], 'delivered')
            self.n.consume('S')
            self.n.threads['P']['status'] = {'type': 'idle'}
            self.n.threads['P']['turns'][0]['status'] = 'completed'
            events.check(self.s, self.n)
            self.assertEqual(len(self.n.threads['S']['queue']), 1)
            self.cli('accept', '--from', 'S', '--role', 'P', '--delivery',
                     str(delivery['message_id']), '--evidence', 'review.md')
            self.assertEqual(self.s.role('P')['state'], 'accepted')

    def test_accept_retry_completes_cleanup_without_changing_acceptance(self):
        self.report('W', 'checkpoint')
        with self.s.db:
            self.s.db.execute("UPDATE roles SET state='accepted' WHERE id='W'")
        delivery = self.report('P', 'delivered')
        command = ('accept', '--role', 'P', '--from', 'S', '--delivery',
                   str(delivery['message_id']), '--evidence', 'review.md')
        call = self.n.call
        def lose_delete_reply(method, params):
            if method == 'thread/queue/delete' and params['threadId'] == 'S':
                raise TimeoutError('cleanup response lost')
            return call(method, params)
        with patch.object(self.n, 'call', side_effect=lose_delete_reply):
            with self.assertRaises(TimeoutError):
                self.cli(*command)
        self.assertEqual(self.s.role('P')['state'], 'accepted')
        accepted = self.s.one('SELECT * FROM messages WHERE id=?', (delivery['message_id'],))
        self.cli(*command)
        self.assertEqual(self.n.threads['P']['queue'], [])
        self.assertEqual(self.n.threads['S']['queue'], [])
        self.assertEqual(self.s.one('SELECT * FROM messages WHERE id=?', (delivery['message_id'],)), accepted)
        with self.assertRaises(ValueError):
            self.cli(*command[:-1], 'different-review.md')
        with self.assertRaises(ValueError):
            self.report('P', 'status', 'reopen')


if __name__ == '__main__':
    unittest.main()
