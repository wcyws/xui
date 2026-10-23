"""Creation must deliver a bounded assignment; wakeups must prompt review."""
import copy
import json
from pathlib import Path
import unittest
from unittest.mock import patch

import test_events
import test_mailbox


INTERVAL = {
    'scope': 'Integrate the already selected provider and its consumer',
    'end_condition': 'Consumer acceptance and resource handback recorded',
    'review_triggers': 'Before a different capability or unexpected proof work',
}


class WorkIntervalTests(unittest.TestCase):
    setUp = test_mailbox.MailboxTests.setUp
    tearDown = test_mailbox.MailboxTests.tearDown
    invoke_create = test_mailbox.MailboxTests.invoke_create

    def request(self):
        request = test_mailbox.MailboxTests.create_request(self)
        request['work_interval'] = dict(INTERVAL)
        return request

    def test_missing_or_partial_interval_rejected_before_native_creation(self):
        for interval in (None, {}, {**INTERVAL, 'end_condition': '  '},
                         {**INTERVAL, 'review_triggers': []}):
            with self.subTest(interval=interval):
                request = self.request()
                request['work_interval'] = interval
                result_path = Path(self.temp.name) / 'created.json'
                server = test_mailbox.CreationServer(self.path, result_path.with_suffix('.jsonl'))
                with self.assertRaisesRegex(ValueError, 'work_interval'):
                    self.invoke_create(request, server, result_path)
                self.assertFalse(result_path.exists())
                self.assertEqual(server.calls, [])

    def test_first_turn_receives_interval_and_result_keeps_original_assignment(self):
        request = self.request()
        original = copy.deepcopy(request)
        result_path = Path(self.temp.name) / 'created.json'
        server = test_mailbox.CreationServer(self.path, result_path.with_suffix('.jsonl'))
        call = server.call
        prompts = []

        def capture(method, params):
            if method == 'turn/start':
                prompts.append(params['input'])
            return call(method, params)

        with patch.object(server, 'call', side_effect=capture):
            code, result = self.invoke_create(request, server, result_path)
        self.assertEqual(code, 0)
        self.assertEqual(result['work_interval'], INTERVAL)
        text = '\n'.join(item.get('text', '') for item in prompts[0])
        for value in INTERVAL.values():
            self.assertIn(value, text)
        self.assertIn('docs/core/DELIVERY.md#role-的防漂移与交接', text)
        self.assertIn(original['start']['input'][0], prompts[0])
        self.assertEqual(request, original)
        self.assertEqual(json.loads(result_path.read_text())['work_interval'], INTERVAL)

    def test_successor_must_define_its_own_interval(self):
        request = {k: v for k, v in self.request().items() if k in ('create', 'start')}
        request['role'] = 'P'
        result_path = Path(self.temp.name) / 'successor.json'
        server = test_mailbox.CreationServer(self.path, result_path.with_suffix('.jsonl'))
        with self.assertRaisesRegex(ValueError, 'work_interval'):
            self.invoke_create(request, server, result_path, successor=True)
        self.assertFalse(result_path.exists())
        self.assertEqual(server.calls, [])

    def test_direct_instruction_carries_review_without_altering_body(self):
        body = 'Continue the original consumer integration'
        result = self.store.send('S', 'P', 'scope-change', body, self.server)
        self.assertEqual(result['transport'], 'accepted')
        self.assertEqual(result['body'], body)
        self.assertIn('本任工作区间', self.server.prompt)
        self.assertIn('续任依据', self.server.prompt)


class ContinuationEntryTests(unittest.TestCase):
    setUp = test_events.EventTests.setUp
    tearDown = test_events.EventTests.tearDown
    cli = test_events.EventTests.cli

    def test_important_event_and_attention_surface_review_before_more_work(self):
        self.cli('report', '--role', 'W', '--kind', 'checkpoint', '--phase', 'integrated',
                 '--summary', 'First real consumer proof', '--evidence', 'original-contract')
        queued = self.n.threads['P']['queue']
        self.assertEqual(len(queued), 1)
        self.assertIn('本任工作区间', json.dumps(queued, ensure_ascii=False))
        attention = self.cli('attention', '--role', 'P')
        self.assertIn('续任依据', attention['continuation_review'])
        self.assertEqual(len(attention['messages']), 1)
        self.assertIsNone(self.s.role('P')['handoff'])
        self.cli('pause', '--from', 'S', '--role', 'P', '--reason', 'explicit pause')
        held = self.cli('attention', '--role', 'P')
        self.assertEqual(held['state'], 'held')
        self.assertNotIn('continuation_review', held)


if __name__ == '__main__':
    unittest.main()
