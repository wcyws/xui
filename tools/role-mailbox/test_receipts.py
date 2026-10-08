"""Compact write receipts keep full task text in the existing read surfaces."""
import json
import unittest
from contextlib import redirect_stdout
from io import StringIO
from unittest.mock import patch

from mailbox import main
import test_events
import test_mailbox


class ReportReceiptTests(unittest.TestCase):
    setUp = test_events.EventTests.setUp
    tearDown = test_events.EventTests.tearDown
    cli = test_events.EventTests.cli

    def test_report_and_handle_keep_full_evidence_without_echoing_it(self):
        summary = '本次完整结果与尚未完成的事项。' * 100
        evidence = ['contract.md', 'delivery.json']
        with self.s.db:
            self.s.db.execute("UPDATE roles SET anomaly_key='old failure' WHERE id='P'")
        self.n.lose_add_reply = True
        result = self.cli('report', '--role', 'P', '--kind', 'decision', '--phase', 'waiting',
                          '--summary', summary, '--evidence', evidence[0], '--evidence', evidence[1])
        self.assertNotIn(summary, json.dumps(result, ensure_ascii=False))
        self.assertNotIn('old failure', json.dumps(result))
        self.assertEqual(result['role']['state'], 'needs_decision')
        self.assertEqual(result['notification']['state'], 'unknown')
        self.assertIn('lost add response', result['notification']['error'])
        self.n.lose_add_reply = False
        messages = self.cli('attention', '--role', 'S')['messages']
        self.assertEqual(messages[0]['summary'], summary)
        self.assertEqual(json.loads(messages[0]['evidence']), evidence)
        status = self.cli('status', '--viewer', 'S', '--role', 'P')
        self.assertEqual(status['role']['summary'], summary)
        self.assertEqual(status['diagnostics']['last_runtime_anomaly'], 'old failure')
        handled = self.cli('handle', '--role', 'S', '--message', str(result['message_id']),
                           '--note', '已解决原事项')
        self.assertNotIn(summary, json.dumps(handled, ensure_ascii=False))
        self.assertEqual(handled['id'], result['message_id'])
        self.assertIsNotNone(handled['handled_at'])
        self.assertEqual(handled['handling_note'], '已解决原事项')
        stored = self.s.one('SELECT * FROM messages WHERE id=?', (handled['id'],))
        self.assertEqual(stored['summary'], summary)
        self.assertEqual(json.loads(stored['evidence']), evidence)
        self.assertEqual(self.cli('attention', '--role', 'S')['messages'], [])


class SendReceiptTests(unittest.TestCase):
    setUp = test_mailbox.MailboxTests.setUp
    tearDown = test_mailbox.MailboxTests.tearDown

    def test_unknown_send_retains_original_body_and_receipt_without_echo_or_resend(self):
        body = '优先完成原目标，保留这些完整约束。' * 100
        path = self.path.parent / 'instruction.txt'
        path.write_text(body)
        self.server.lose_reply = True

        def send():
            out = StringIO()
            with patch('sys.argv', ['mailbox', '--db', str(self.path), 'send', '--from', 'S',
                       '--to', 'P', '--id', 'original', '--file', str(path)]), \
                    patch('mailbox.RoutedRPC') as routed, redirect_stdout(out):
                routed.return_value.__enter__.return_value = self.server
                self.assertEqual(main(), 2)
            return json.loads(out.getvalue())

        result = send()
        self.assertNotIn(body, json.dumps(result, ensure_ascii=False))
        self.assertEqual(result['transport'], 'unknown')
        self.assertIn('reply lost', result['error'])
        calls = list(self.server.calls)
        self.assertEqual(send(), result)
        self.assertEqual(self.server.calls, calls)
        self.assertEqual(self.store.instructions('P')[0]['body'], body)
        self.assertIn(body, self.server.prompt)


if __name__ == '__main__':
    unittest.main()
