"""One public closeout observation; no model loop or lifecycle mutation."""
import fcntl
import unittest
from unittest.mock import patch

import events
import test_terminal


class SettleTests(unittest.TestCase):
    setUp = test_terminal.TerminalTests.setUp
    tearDown = test_terminal.TerminalTests.tearDown
    cli = test_terminal.TerminalTests.cli
    report = test_terminal.TerminalTests.report
    active_sender = test_terminal.TerminalTests.active_sender
    finish_sender = test_terminal.TerminalTests.finish_sender

    def settle(self, message):
        return self.cli('settle', '--from', 'S', '--message', str(message))

    def test_report_before_final_settles_without_accepting_or_locking_sender(self):
        self.active_sender()
        message = self.report('P', 'delivered')['message_id']
        self.n.consume('S')
        def finish(_):
            with open(str(self.db) + '.lock', 'a') as lock:
                fcntl.flock(lock, fcntl.LOCK_EX | fcntl.LOCK_NB)
                self.finish_sender()
        with patch('mailbox.time.sleep', side_effect=finish):
            result = self.settle(message)
        self.assertEqual(result['state'], 'settled')
        self.assertEqual(self.s.role('P')['state'], 'delivered')
        self.assertIsNone(self.s.one('SELECT * FROM messages WHERE id=?', (message,))['handled_at'])
        self.cli('accept', '--from', 'S', '--role', 'P', '--delivery', str(message), '--evidence', 'review.md')
        events.check(self.s, self.n)
        self.assertEqual(self.n.threads['S']['queue'], [])

    def test_timeout_retains_original_delivery_for_checker_continuation(self):
        self.active_sender()
        message = self.report('P', 'delivered')['message_id']
        self.n.consume('S')
        ticks = [0.0]
        with patch('mailbox.time.monotonic', side_effect=lambda: ticks[0]), patch(
                'mailbox.time.sleep', side_effect=lambda seconds: ticks.__setitem__(0, ticks[0] + seconds)):
            result = self.settle(message)
        self.assertEqual(result['state'], 'pending')
        self.assertTrue(result['timed_out'])
        self.assertEqual(ticks[0], 60)
        self.assertEqual(self.n.threads['S']['queue'], [])
        self.finish_sender()
        events.check(self.s, self.n)
        self.assertEqual(len(self.n.threads['S']['queue']), 1)

    def test_already_finished_returns_without_sleep_but_user_queue_is_preserved(self):
        message = self.report('P', 'delivered')['message_id']
        with patch('mailbox.time.sleep', side_effect=AssertionError('unnecessary wait')):
            self.assertEqual(self.settle(message)['state'], 'settled')
            self.n.call('thread/queue/add', {'threadId': 'P', 'clientUserMessageId': 'user', 'input': []})
            result = self.settle(message)
        self.assertEqual(result['state'], 'pending')
        self.assertFalse(result['timed_out'])
        self.assertEqual(len(self.n.threads['P']['queue']), 1)

    def test_new_turn_or_changed_report_returns_to_owner_without_following_new_work(self):
        for change in ('turn', 'report', 'pause', 'failure'):
            with self.subTest(change=change):
                self.active_sender()
                with self.s.db:
                    self.s.db.execute("UPDATE roles SET paused=0 WHERE id='P'")
                self.n.threads['P']['turns'][0].pop('error', None)
                message = self.report('P', 'delivered', change)['message_id']
                def update(_):
                    if change == 'turn':
                        self.n.threads['P']['turns'][0]['id'] += '-new'
                    elif change == 'report':
                        self.report('P', 'status', 'new work')
                    elif change == 'pause':
                        self.cli('pause', '--role', 'P', '--from', 'S', '--reason', 'user stop')
                    else:
                        self.n.threads['P']['turns'][0]['status'] = 'failed'
                        self.n.threads['P']['turns'][0]['error'] = {'message': 'failed'}
                with patch('mailbox.time.sleep', side_effect=update):
                    result = self.settle(message)
                self.assertEqual(result['state'], {'pause': 'held', 'failure': 'failed'}.get(change, 'changed'))

    def test_only_direct_manager_and_lifecycle_message_can_wait(self):
        message = self.report('W', 'delivered')['message_id']
        with self.assertRaises(ValueError):
            self.settle(message)
        message = self.report('P', 'checkpoint')['message_id']
        with self.assertRaises(ValueError):
            self.settle(message)

    def test_handled_decision_does_not_notify_again_but_unhandled_one_does(self):
        self.active_sender()
        message = self.report('P', 'decision')['message_id']
        self.n.consume('S')
        self.cli('handle', '--role', 'S', '--message', str(message), '--note', 'decision resolved')
        self.finish_sender()
        events.check(self.s, self.n)
        self.assertEqual(self.n.threads['S']['queue'], [])
        self.assertEqual(self.settle(message)['state'], 'handled')
        self.report('P', 'decision', 'new unresolved lifecycle action')
        self.n.consume('S')
        events.check(self.s, self.n)
        self.assertEqual(len(self.n.threads['S']['queue']), 1)

    def test_decision_handled_after_terminal_event_clears_only_its_pending_reminder(self):
        self.active_sender()
        message = self.report('P', 'decision')['message_id']
        self.n.consume('S')
        self.finish_sender()
        events.check(self.s, self.n)
        self.n.call('thread/queue/add', {'threadId': 'S', 'clientUserMessageId': 'user', 'input': []})
        self.cli('handle', '--role', 'S', '--message', str(message), '--note', 'resolved')
        self.assertEqual([q['clientUserMessageId'] for q in self.n.threads['S']['queue']], ['user'])
        self.assertEqual(self.cli('attention', '--role', 'S')['messages'], [])


if __name__ == '__main__':
    unittest.main()
