"""Production ordering: report wakes manager before sender's natural final."""
import unittest
from unittest.mock import patch
import events
from mailbox import Store
import test_events


class TerminalTests(unittest.TestCase):
    setUp = test_events.EventTests.setUp
    tearDown = test_events.EventTests.tearDown
    cli = test_events.EventTests.cli
    report = test_events.EventTests.report

    def active_sender(self):
        with self.s.db:
            self.s.db.execute("UPDATE roles SET state='accepted' WHERE id='W'")
        self.n.threads['P']['status'] = {'type': 'active'}
        self.n.threads['P']['turns'][0]['status'] = 'inProgress'

    def finish_sender(self):
        self.n.threads['P']['status'] = {'type': 'idle'}
        self.n.threads['P']['turns'][0]['status'] = 'completed'

    def test_delivered_then_quiet_ack_then_final_wakes_manager_once(self):
        self.active_sender()
        delivery = self.report('P', 'delivered')
        self.n.consume('S')
        events.check(self.s, self.n)
        self.assertEqual(self.n.threads['S']['queue'], [])
        call = self.n.call
        def steer(method, params):
            if method == 'turn/steer':
                return {'turnId': params['expectedTurnId']}
            return call(method, params)
        with patch.object(self.n, 'call', side_effect=steer):
            self.s.send('S', 'P', 'sync', 'read exact framework version', self.n)
        self.cli('ack', '--role', 'P', '--id', 'sync', '--stage', 'handled', '--summary', 'integrated')
        self.assertEqual(self.n.threads['S']['queue'], [])
        self.finish_sender()
        events.check(self.s, self.n)
        self.assertEqual(len(self.n.threads['S']['queue']), 1)
        messages = self.cli('attention', '--role', 'S')['messages']
        self.assertEqual([m['kind'] for m in messages], ['delivered', 'runtime_settled'])
        self.assertIn(str(delivery['message_id']), messages[-1]['summary'])
        self.n.consume('S')
        self.s.db.close()
        self.s = Store(self.db)
        events.check(self.s, self.n)
        self.assertEqual(self.n.threads['S']['queue'], [])
        self.assertEqual(len(self.cli('attention', '--role', 'S')['messages']), 2)

    def test_handled_delivery_is_not_accept_and_final_still_wakes_manager(self):
        self.active_sender()
        delivery = self.report('P', 'delivered')
        self.n.consume('S')
        self.cli('handle', '--role', 'S', '--message', str(delivery['message_id']), '--note', 'waiting natural final')
        self.finish_sender()
        events.check(self.s, self.n)
        self.assertEqual(len(self.n.threads['S']['queue']), 1)
        self.assertEqual([m['kind'] for m in self.cli('attention', '--role', 'S')['messages']], ['runtime_settled'])
        self.assertEqual(self.s.role('P')['state'], 'delivered')

    def test_accept_waits_for_natural_end_so_closeout_remains_observable(self):
        self.active_sender()
        delivery = self.report('P', 'delivered')
        self.n.consume('S')
        command = ('accept', '--role', 'P', '--from', 'S', '--delivery',
                   str(delivery['message_id']), '--evidence', 'review.md')
        with self.assertRaisesRegex(ValueError, 'turn to end'):
            self.cli(*command)
        self.assertEqual(self.s.role('P')['state'], 'delivered')
        self.finish_sender()
        events.check(self.s, self.n)
        self.assertEqual(len(self.n.threads['S']['queue']), 1)
        self.n.consume('S')
        self.cli(*command)
        events.check(self.s, self.n)
        self.assertEqual(self.s.role('P')['state'], 'accepted')
        self.assertEqual(self.n.threads['S']['queue'], [])

    def test_decision_final_coalesces_with_unconsumed_original_reminder(self):
        self.active_sender()
        self.report('P', 'decision')
        original = self.n.threads['S']['queue'][0]['id']
        self.finish_sender()
        events.check(self.s, self.n)
        self.assertEqual([q['id'] for q in self.n.threads['S']['queue']], [original])
        self.assertEqual([m['kind'] for m in self.cli('attention', '--role', 'S')['messages']], ['decision', 'runtime_settled'])

    def test_paused_and_accepted_do_not_activate_on_natural_final(self):
        self.active_sender()
        delivery = self.report('P', 'delivered')
        self.n.consume('S')
        self.cli('pause', '--role', 'S', '--from', 'S', '--reason', 'user stop')
        self.finish_sender()
        events.check(self.s, self.n)
        self.assertEqual(self.n.threads['S']['queue'], [])
        self.cli('unpause', '--role', 'S', '--from', 'S')
        events.check(self.s, self.n)
        self.assertEqual(len(self.n.threads['S']['queue']), 1)
        for message in self.cli('attention', '--role', 'S')['messages']:
            self.cli('handle', '--role', 'S', '--message', str(message['id']), '--note', 'reviewed')
        self.cli('accept', '--role', 'P', '--from', 'S', '--delivery', str(delivery['message_id']), '--evidence', 'review.md')
        events.check(self.s, self.n)
        self.assertEqual(self.n.threads['S']['queue'], [])


if __name__ == '__main__':
    unittest.main()
