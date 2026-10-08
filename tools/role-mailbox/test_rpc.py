"""Request deadlines across a stream of unrelated native notifications/replies."""
import json
import unittest
from unittest.mock import patch

from rpc import RPC


class TimedSocket:
    def __init__(self, unrelated):
        self.elapsed = 0
        self.unrelated = unrelated
        self.request = None
        self.response_after = None
        self.sent = []
        self.timeout = None

    def settimeout(self, seconds):
        self.timeout = seconds

    def send(self, data):
        self.request = json.loads(data)
        self.sent.append(self.request)

    def recv(self):
        self.elapsed += 1
        if self.response_after is not None and self.elapsed >= self.response_after:
            return json.dumps({'id': self.request['id'], 'result': {'read': True}})
        if self.elapsed > 40:
            raise AssertionError('RPC kept waiting beyond 40 simulated seconds')
        return json.dumps(self.unrelated)


class RPCTests(unittest.TestCase):
    def test_unrelated_traffic_does_not_extend_request_deadline_or_resend(self):
        for unrelated in ({'method': 'turn/updated', 'params': {}},
                          {'id': 'another-request', 'result': {}}):
            with self.subTest(unrelated=unrelated):
                rpc = RPC()
                rpc.ws = TimedSocket(unrelated)
                with patch('time.monotonic', side_effect=lambda: rpc.ws.elapsed):
                    with self.assertRaisesRegex(TimeoutError, 'outcome may be unknown'):
                        rpc.call('thread/queue/add', {'threadId': 'fixture'})
                self.assertLessEqual(rpc.ws.elapsed, 30)
                self.assertEqual(len(rpc.ws.sent), 1)

    def test_matching_response_and_next_request_have_independent_deadlines(self):
        rpc = RPC()
        rpc.ws = TimedSocket({'method': 'turn/updated', 'params': {}})
        with patch('time.monotonic', side_effect=lambda: rpc.ws.elapsed):
            rpc.ws.response_after = 29
            self.assertEqual(rpc.call('thread/read', {'threadId': 'fixture'}), {'read': True})
            rpc.ws.response_after = 31
            self.assertEqual(rpc.call('thread/read', {'threadId': 'fixture'}), {'read': True})
        self.assertEqual(len(rpc.ws.sent), 2)

    def test_observation_deadline_is_shared_by_sequential_reads(self):
        rpc = RPC()
        rpc.deadline = 3
        rpc.ws = TimedSocket({'method': 'turn/updated', 'params': {}})
        with patch('time.monotonic', side_effect=lambda: rpc.ws.elapsed):
            rpc.ws.response_after = 2
            rpc.call('thread/read', {'threadId': 'fixture'})
            rpc.ws.response_after = None
            with self.assertRaises(TimeoutError):
                rpc.call('thread/turns/list', {'threadId': 'fixture'})
            self.assertEqual(rpc.ws.elapsed, 3)
            with self.assertRaises(TimeoutError):
                rpc.call('thread/queue/list', {'threadId': 'fixture'})
        self.assertEqual(len(rpc.ws.sent), 2)


if __name__ == '__main__':
    unittest.main()
