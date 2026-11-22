"""Top-level completion, explicit waiting, and reminder-loop regression cases."""
import json
import unittest

import test_events


class SupervisorContinuationTests(unittest.TestCase):
    setUp = test_events.EventTests.setUp
    tearDown = test_events.EventTests.tearDown
    cli = test_events.EventTests.cli
    report = test_events.EventTests.report

    def complete_children(self):
        with self.s.db:
            self.s.db.execute("UPDATE roles SET state='accepted' WHERE parent IS NOT NULL")
        self.report('S', 'status', 'capability complete; project authorization continues')

    def root_events(self):
        return [dict(row) for row in self.s.db.execute(
            "SELECT * FROM messages WHERE sender='S' AND recipient='S' AND kind='runtime_error'")]

    def test_completed_supervisor_with_accepted_children_is_not_silent(self):
        self.complete_children()
        result = self.cli('check')
        self.assertEqual([p['role'] for p in result['problems']], ['S'])
        self.assertEqual(len(self.root_events()), 1)
        self.assertEqual(len(self.n.threads['S']['queue']), 1)
        self.assertIsNone(self.cli('check', '--quiet'))
        self.assertEqual(len(self.root_events()), 1)

    def test_returned_child_waiting_for_supervisor_does_not_hide_stop(self):
        self.report('S', 'status', 'working')
        self.report('P', 'decision', 'test preparation needs owner decision')
        self.n.consume('S')
        with self.s.db:
            self.s.db.execute("UPDATE roles SET handoff=? WHERE id='P'", (
                json.dumps({'previous_thread_id': 'P', 'thread_id': None,
                            'request_message_id': 1, 'mode': 'manual'}),))
        self.cli('check')
        self.assertEqual(len(self.root_events()), 1)

    def test_local_limits_cannot_silence_project_continuation(self):
        self.complete_children()
        for reason in ('two links may be restored separately', 'test window ended',
                       'VM23 restoration needs evidence', 'display change outside observation interval'):
            with self.subTest(reason=reason), self.assertRaisesRegex(ValueError, 'wait-for'):
                self.s.report('S', 'blocked', 'waiting', reason, ['original-task.md'])
        self.assertEqual(self.s.role('S')['state'], 'working')
        self.cli('check')
        self.assertEqual(len(self.n.threads['S']['queue']), 1)

    def test_project_wait_requires_a_remaining_dependency_and_a_supported_source(self):
        self.complete_children()
        for source, dependency in (('external-input', ' '), (None, 'a real dependency'),
                                   ('work-interval', 'window elapsed')):
            with self.subTest(source=source), self.assertRaisesRegex(ValueError, 'wait-for'):
                self.s.report('S', 'blocked', 'wait', 'local observation', ['task.md'], source, dependency)
        self.assertEqual(self.s.role('S')['state'], 'working')

    def test_explicit_root_blocker_is_local_and_status_resumes(self):
        self.complete_children()
        result = self.report('S', 'blocked', 'user owns unresolved product choice; evidence in task')
        self.assertIsNone(result['message_id'])
        self.assertIn('user-decision: Both remaining actions', self.s.role('S')['blocker'])
        self.assertEqual(self.s.role('S')['state'], 'blocked')
        self.assertIsNone(self.cli('check', '--quiet'))
        self.assertEqual(self.n.threads['S']['queue'], [])
        self.report('S', 'status', 'user answered; original work resumes')
        self.cli('check')
        self.assertEqual(len(self.root_events()), 1)

    def test_root_blocker_requires_evidence_and_does_not_clear_pause(self):
        with self.assertRaisesRegex(ValueError, 'evidence'):
            self.s.report('S', 'blocked', 'waiting', 'missing user choice', [])
        self.cli('pause', '--from', 'S', '--role', 'S', '--reason', 'user stop')
        self.report('S', 'blocked', 'user choice pending')
        self.report('S', 'status', 'reply received')
        self.assertEqual(self.s.role('S')['paused'], 1)
        self.assertIsNone(self.cli('check', '--quiet'))

    def test_local_wait_or_delivery_retires_only_stale_continuation(self):
        for kind in ('blocked', 'delivered'):
            with self.subTest(kind=kind):
                self.complete_children()
                self.n.threads['S']['turns'][0]['id'] = 'ending-' + kind
                self.cli('check')
                self.n.threads['S']['queue'].append(
                    {'id': 'user', 'clientUserMessageId': 'user', 'input': []})
                self.report('S', kind, 'explicit owner disposition and evidence')
                self.assertEqual([q['id'] for q in self.n.threads['S']['queue']], ['user'])
                self.assertTrue(all(m['handled_at'] for m in self.root_events()))
                self.n.threads['S']['queue'].clear()
                self.assertIsNone(self.cli('check', '--quiet'))

    def test_local_blocker_keeps_coalesced_child_event_deliverable(self):
        self.complete_children()
        self.cli('check')
        with self.s.db:
            self.s.db.execute("UPDATE roles SET state='working' WHERE id='P'")
        delivery = self.report('P', 'decision', 'new product decision still needs owner')
        self.report('S', 'blocked', 'waiting for separate user choice')
        self.assertEqual(len(self.n.threads['S']['queue']), 1)
        self.assertEqual([m['id'] for m in self.s.inbox('S', attention=True)], [delivery['message_id']])

    def test_reminder_only_turn_does_not_generate_another_reminder(self):
        self.complete_children()
        self.cli('check')
        self.n.consume('S')
        self.cli('handle', '--role', 'S', '--message', str(self.root_events()[0]['id']),
                 '--note', 'read, but incorrectly ended without continuing')
        self.report('S', 'status', 'still working')
        self.assertIsNone(self.cli('check', '--quiet'))
        self.assertEqual(len(self.root_events()), 1)
        self.assertEqual(self.n.threads['S']['queue'], [])
        # A later real user turn is a new event, not the checker chasing itself.
        self.n.threads['S']['turns'].insert(0, {
            'id': 'real-user-turn', 'status': 'completed', 'items': [
                {'type': 'userMessage', 'content': [{'type': 'text', 'text': 'Continue original project'}]}]})
        self.cli('check')
        self.assertEqual(len(self.root_events()), 2)

    def test_user_input_in_reminder_turn_still_gets_checked(self):
        self.complete_children()
        self.cli('check')
        self.n.consume('S')
        self.n.threads['S']['turns'][0]['items'].append({
            'type': 'userMessage', 'content': [{'type': 'text', 'text': 'New authorized work'}]})
        self.cli('check')
        self.assertEqual(len(self.root_events()), 2)

    def test_pending_user_queue_and_active_child_remain_quiet(self):
        self.report('S', 'status', 'working')
        self.n.threads['P']['status'] = {'type': 'active'}
        self.n.threads['P']['turns'][0]['status'] = 'inProgress'
        self.cli('check')
        self.assertEqual(self.root_events(), [])
        self.complete_children()
        self.n.threads['S']['queue'].append({'id': 'user', 'input': [], 'clientUserMessageId': 'user'})
        self.cli('check')
        self.assertEqual(self.root_events(), [])

    def test_running_grandchild_is_real_pending_work(self):
        self.report('S', 'status', 'waiting for PM and Worker result')
        self.n.threads['W']['status'] = {'type': 'active'}
        self.n.threads['W']['turns'][0]['status'] = 'inProgress'
        self.assertIsNone(self.cli('check', '--quiet'))
        self.assertEqual(self.root_events(), [])

    def test_finite_root_goal_delivery_is_local_and_quiet(self):
        self.complete_children()
        result = self.report('S', 'delivered', 'entire user-assigned maintenance goal completed')
        self.assertIsNone(result['message_id'])
        self.assertEqual(self.s.role('S')['state'], 'delivered')
        self.assertIsNone(self.cli('check', '--quiet'))
        self.assertEqual(self.n.threads['S']['queue'], [])

    def test_existing_root_handoff_remains_on_original_path(self):
        self.complete_children()
        self.cli('request-handoff', '--from', 'S', '--role', 'S', '--reason', 'interval ended',
                 '--evidence', 'task.md', '--mode', 'manual')
        self.cli('check')
        self.assertEqual(self.root_events(), [])
        self.assertEqual(self.n.threads['S']['queue'], [])

    def test_lost_root_notification_reply_does_not_duplicate(self):
        self.complete_children()
        self.n.lose_add_reply = True
        self.cli('check')
        self.assertEqual(len(self.n.threads['S']['queue']), 1)
        self.n.lose_add_reply = False
        self.cli('check')
        self.assertEqual(len(self.root_events()), 1)
        self.assertEqual(len(self.n.threads['S']['queue']), 1)


if __name__ == '__main__':
    unittest.main()
