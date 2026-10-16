"""Current management reads omit only settled history, without handling it."""
import unittest

import test_events


class CurrentViewTests(unittest.TestCase):
    setUp = test_events.EventTests.setUp
    tearDown = test_events.EventTests.tearDown
    cli = test_events.EventTests.cli

    def test_current_views_keep_unfinished_work_and_uncertain_old_receipts(self):
        self.n.add_thread('P2')
        self.s.register('P2', 'PM', 'S', 'P2', 'ongoing goal', 'current.md', self.n)
        for key, recipient, transport, stage in (
                ('old-done', 'P', 'accepted', 'handled'),
                ('old-received', 'P', 'accepted', 'received'),
                ('old-unknown', 'P', 'unknown', 'handled'),
                ('current-handled', 'P2', 'accepted', 'handled')):
            with self.s.db:
                self.s.db.execute('INSERT INTO instructions(id,sender,recipient,thread_id,body,transport,'
                                  'created_at,updated_at) VALUES(?,?,?,?,?,?,?,?)',
                                  (key, 'S', recipient, recipient, 'full original ' + key,
                                   transport, '2026-10-08', '2026-10-08'))
            self.s.ack(recipient, key, 'received', 'received ' + key)
            if stage == 'handled':
                self.s.ack(recipient, key, 'handled', 'arranged ' + key)
        with self.s.db:
            # Acceptance ends the goal, but does not erase any old instruction.
            self.s.db.execute("UPDATE roles SET state='accepted' WHERE id='P'")
            important = self.s.message('P', 'S', 'decision', 'original unresolved question', ['original.md'])
        before = {table: [tuple(r) for r in self.s.db.execute('SELECT * FROM ' + table)]
                  for table in ('roles', 'instructions', 'messages', 'notifications')}
        outbox = self.cli('outbox', '--role', 'S')
        self.assertEqual({r['id'] for r in outbox}, {'old-received', 'old-unknown', 'current-handled'})
        self.assertEqual({r['id']: r['task_state'] for r in outbox},
                         {'old-received': 'accepted', 'old-unknown': 'accepted', 'current-handled': 'working'})
        self.assertEqual(self.cli('outbox', '--role', 'S', '--current'), outbox)
        inbox = self.cli('inbox', '--role', 'S')
        self.assertEqual({r['instruction_id'] for r in inbox},
                         {None, 'old-done', 'old-received', 'old-unknown', 'current-handled'})
        self.assertEqual(next(r for r in inbox if r['id'] == important)['summary'], 'original unresolved question')
        self.assertEqual(next(r for r in inbox if r['id'] == important)['task_state'], 'accepted')
        self.assertEqual(self.cli('inbox', '--role', 'S', '--current'), inbox)
        # Full history and full original text remain available through existing reads.
        self.assertEqual(len(self.cli('outbox', '--role', 'S', '--all')), 4)
        self.assertEqual(len(self.cli('inbox', '--role', 'S', '--all')), len(inbox))
        self.assertEqual(self.cli('instructions', '--role', 'P')[0]['body'], 'full original old-done')
        after = {table: [tuple(r) for r in self.s.db.execute('SELECT * FROM ' + table)] for table in before}
        self.assertEqual(after, before)
        for receipt in inbox:
            if receipt['instruction_id'] == 'old-done':
                self.cli('handle', '--role', 'S', '--message', str(receipt['id']), '--note', 'receipt checked')
        self.assertNotIn('old-done', {r['instruction_id'] for r in self.cli('inbox', '--role', 'S')})


if __name__ == '__main__':
    unittest.main()
