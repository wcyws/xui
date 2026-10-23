"""Isolated event-push integration. New TEST threads/database; never production Roles.

The quiet observation defaults to a full 300-second checker interval. Inspect the
saved original IDs on failure; this harness never recreates an uncertain thread.
"""
import argparse
import json
import os
from pathlib import Path
import shlex
import subprocess
import sys
import time

from rpc import RPC, snapshot


def main():
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument('--run', type=Path, required=True)
    parser.add_argument('--model', required=True)
    parser.add_argument('--effort', required=True)
    parser.add_argument('--quiet-seconds', type=int, default=300)
    parser.add_argument('--continue-after-quiet', action='store_true', help='Continue these original TEST IDs after a verified quiet interval, before event exercises')
    args = parser.parse_args()
    root = args.run.resolve()
    if not args.continue_after_quiet:
        root.mkdir()
    db = root / 'state.sqlite3'
    log = json.loads((root / 'results.json').read_text()) if args.continue_after_quiet else {'threads': {}, 'steps': [], 'passed': False}
    if args.continue_after_quiet:
        assert not log['passed'] and any(x['name'] == 'quiet interval no new turns' for x in log['steps'])
        assert not any(x['name'] == 'direct chain delivered once' for x in log['steps']), 'Continue later failures by inspecting their exact original step'
    env = os.environ.copy()
    env.pop('CODEX_THREAD_ID', None)
    cli = [sys.executable, str(Path(__file__).with_name('mailbox.py').resolve()), '--db', str(db)]

    def save():
        (root / 'results.json').write_text(json.dumps(log, ensure_ascii=False, indent=2) + '\n')

    def record(name, result):
        log['steps'].append({'time': time.time(), 'name': name, 'result': result})
        save()
        print(name, flush=True)
        return result

    def command(*params):
        cp = subprocess.run(cli + list(params), env=env, capture_output=True, text=True)
        value = json.loads(cp.stdout) if cp.stdout else None
        if cp.returncode and not (params[0] == 'create' and cp.returncode == 2
                                  and value.get('stage') == 'turn_started_unverified'):
            raise RuntimeError(cp.stdout + cp.stderr)
        return record('cli ' + params[0], value)

    def call(method, params):
        with RPC() as rpc:
            return rpc.call(method, params)

    def info(tid):
        with RPC() as rpc:
            return snapshot(rpc, tid)

    def settled(tid, after=None, seconds=150):
        deadline = time.monotonic() + seconds
        while time.monotonic() < deadline:
            s = info(tid)
            if s['turn'] and s['turn']['status'] != 'inProgress' and (not after or s['turn']['id'] != after):
                assert s['turn']['status'] == 'completed', s
                return s
            time.sleep(1)
        raise TimeoutError('Inspect original TEST thread ' + tid)

    def report(role, kind, summary):
        return command('report', '--role', role, '--kind', kind, '--phase', 'test',
                       '--summary', summary, '--evidence', str(root / 'contract.md'))

    def turns(tid):
        return call('thread/turns/list', {'threadId': tid, 'limit': 100, 'itemsView': 'notLoaded'})['data']

    def tokens():
        # Read only token-count records for this run's known TEST rollouts.
        result = {}
        for role in ('S', 'P'):
            created = json.loads((root / (role + '-created.json')).read_text())
            counts = []
            for line in Path(created['rollout_path']).open():
                entry = json.loads(line)
                if entry.get('type') == 'event_msg' and entry.get('payload', {}).get('type') == 'token_count':
                    counts.append(entry['payload'].get('info', {}).get('total_token_usage'))
            result[role] = counts
        return result

    (root / 'contract.md').write_text('Isolated TEST fixtures. No production project work.\n')
    if not args.continue_after_quiet:
        command('init')
    try:
        if args.continue_after_quiet:
            S, P, W, S2 = [log['threads'][r] for r in ('S', 'P', 'W', 'S2')]
            for tid in log['threads'].values():
                call('thread/unarchive', {'threadId': tid})
            record('continue original TEST IDs after quiet', log['threads'])
        else:
            for role, kind, parent in [('S', 'Supervisor', None), ('P', 'PM', 'S'), ('W', 'Worker', 'P'), ('S2', 'Supervisor', None)]:
                cwd = root / role
                cwd.mkdir()
                request = {'role': role, 'kind': kind, 'parent': parent, 'goal': 'TEST event push',
                    'contract': str(root / 'contract.md'),
                    'work_interval': {'scope': 'Isolated event test',
                                      'end_condition': 'Requested test response returned',
                                      'review_triggers': 'Input beyond this test contract'},
                    'create': {'cwd': str(cwd), 'model': args.model, 'config': {'model_reasoning_effort': args.effort},
                               'approvalPolicy': 'never', 'sandbox': 'danger-full-access'},
                    'start': {'model': args.model, 'effort': args.effort, 'approvalPolicy': 'never',
                              'sandboxPolicy': {'type': 'dangerFullAccess'}, 'input': [{'type': 'text', 'text':
                        '独立 TEST fixture，不是 XUI 产品 Role。当前只回复 TEST READY 并结束，不使用工具。'
                        '后续收到 role-mailbox 通知时按通知运行 attention，逐条 handle，note 填 TEST inspected；'
                        '不 accept、不 report、不派遣或管理任何其他会话，不读写本测试目录之外的项目文件。'}]}}
                if role == 'S2':
                    request = {'role': 'S', 'create': request['create'], 'start': request['start'],
                               'work_interval': request['work_interval']}
                path = root / (role + '-request.json')
                path.write_text(json.dumps(request, ensure_ascii=False))
                created = command('create', *(['--successor'] if role == 'S2' else []), '--file', str(path), '--result', str(root / (role + '-created.json')))
                log['threads'][role] = created['thread_id']
                save()
                call('thread/name/set', {'threadId': created['thread_id'], 'name': 'TEST role event push ' + role})
            for tid in log['threads'].values():
                settled(tid)
            S, P, W, S2 = [log['threads'][r] for r in ('S', 'P', 'W', 'S2')]
            # Seed an explicit waiting state through public commands with a paused root.
            command('pause', '--from', 'S', '--role', 'S', '--reason', 'TEST preparation')
            for role, manager in [('W', 'P'), ('P', 'S')]:
                m = report(role, 'blocked', 'TEST waiting for explicit input')
                command('handle', '--role', manager, '--message', str(m['message_id']), '--note', 'TEST baseline')
            command('unpause', '--from', 'S', '--role', 'S')
            baseline = {tid: [t['id'] for t in turns(tid)] for tid in (S, P, W)}
            token_baseline = tokens()
            assert command('check', '--quiet') is None
            started = time.monotonic()
            record('quiet interval started', {'seconds': args.quiet_seconds, 'turns': baseline, 'tokens': token_baseline})
            # The harness sleeps outside any Codex model; the tested managers are idle.
            while time.monotonic() - started < args.quiet_seconds:
                time.sleep(min(30, args.quiet_seconds - (time.monotonic() - started)))
            assert command('check', '--quiet') is None
            after = {tid: [t['id'] for t in turns(tid)] for tid in (S, P, W)}
            assert baseline == after
            assert token_baseline == tokens()
            record('quiet interval no new turns', {'elapsed': time.monotonic() - started, 'turns': after, 'tokens': tokens()})
            # An explicit instruction may start the child, but its ordinary receipt must
            # leave the parent's current turn unchanged.
            prior = info(P)['turn']['id']
            instruction = root / 'ack-only.txt'
            instruction.write_text('独立TEST：只执行本指令给出的 ack handled 命令，然后回复 TEST ACK DONE；不 report。')
            sent = command('send', '--from', 'P', '--to', 'W', '--id', 'TEST-ack-only', '--file', str(instruction))
            settled(W)
            assert info(P)['turn']['id'] == prior
            assert command('outbox', '--role', 'P')[0]['receipt'] == 'handled'
            record('ordinary receipt no parent turn', {'parent': P, 'child_turn': sent['turn_id']})
        for child, manager, tid in [('W', 'P', P), ('P', 'S', S)]:
            prior = info(tid)['turn']['id']
            report(child, 'status', 'ordinary stage')
            assert info(tid)['turn']['id'] == prior
            # Keep manager genuinely busy so two important reports coalesce in the
            # native queue, then let it finish naturally. No interrupt is used.
            if info(tid)['runtime']['type'] == 'notLoaded':
                call('thread/resume', {'threadId': tid, 'excludeTurns': True})
            call('turn/start', {'threadId': tid, 'input': [{'type': 'text', 'text':
                 '独立TEST：执行 shell sleep 25，完成后只回复 TEST BUSY DONE。不要检查消息箱或 report。'}]})
            time.sleep(3)
            one = report(child, 'checkpoint', 'first real integration ' + child)
            two = report(child, 'decision', 'new decision ' + child)
            duplicate = report(child, 'decision', 'new decision ' + child)
            assert two['message_id'] == duplicate['message_id']
            q = call('thread/queue/list', {'threadId': tid})['data']
            assert len(q) == 1, q
            assert one['notification']['id'] == two['notification']['id']
            busy = info(tid)['turn']['id']
            settled(tid, after=busy)
            assert not command('attention', '--role', manager)['messages']
            assert info(tid)['model'] == args.model and info(tid)['effort'] == args.effort
            record('direct chain delivered once', {'child': child, 'manager': manager, 'thread': tid})
        # Unload without an active turn; unarchive alone does not activate it.
        call('thread/archive', {'threadId': P})
        call('thread/unarchive', {'threadId': P})
        assert info(P)['runtime']['type'] == 'notLoaded'
        prior = info(P)['turn']['id']
        report('W', 'blocked', 'unloaded recipient event')
        settled(P, after=prior)
        assert not command('attention', '--role', 'P')['messages']
        record('unloaded same thread sender exited', info(P))
        # Pending reminder -> inherited pause removes only integration input.
        if info(P)['runtime']['type'] == 'notLoaded':
            call('thread/resume', {'threadId': P, 'excludeTurns': True})
        call('turn/start', {'threadId': P, 'input': [{'type': 'text', 'text': '独立TEST：执行 shell sleep 25，之后回复 TEST BUSY DONE。'}]})
        time.sleep(3)
        report('W', 'checkpoint', 'pause pending')
        user = call('thread/queue/add', {'threadId': P, 'clientUserMessageId': 'TEST-user-owned',
                    'input': [{'type': 'text', 'text': '只回复 TEST USER INPUT PRESERVED'}]})['queuedSubmission']
        command('pause', '--from', 'S', '--role', 'S', '--reason', 'TEST inherited pause')
        q = call('thread/queue/list', {'threadId': P})['data']
        assert [x['id'] for x in q] == [user['id']], q
        call('thread/queue/delete', {'threadId': P, 'queuedSubmissionId': user['id']})
        assert command('attention', '--role', 'P')['state'] == 'held'
        busy = info(P)['turn']['id']
        settled(P)
        report('W', 'delivered', 'TEST final evidence')
        assert info(P)['turn']['id'] == busy
        command('takeover', '--role', 'S', '--thread', S2)
        assert command('status', '--viewer', 'S', '--role', 'S')['role']['paused'] == 1
        command('unpause', '--from', 'S', '--role', 'S')
        command('push', '--role', 'P')
        settled(P, after=busy)
        # A separate manager still has to inspect evidence and accept the delivery.
        delivery = next(x for x in command('inbox', '--role', 'P') if x['kind'] == 'delivered') if command('inbox', '--role', 'P') else None
        # Notification handler may already have handled it; obtain original durable ID.
        if delivery is None:
            import sqlite3
            with sqlite3.connect(db) as conn:
                did = conn.execute("SELECT max(id) FROM messages WHERE sender='W' AND kind='delivered'").fetchone()[0]
        else:
            did = delivery['id']
        assert command('status', '--viewer', 'P', '--role', 'W')['role']['state'] == 'delivered'
        command('accept', '--from', 'P', '--role', 'W', '--delivery', str(did), '--evidence', str(root / 'contract.md'))
        # Old root must never receive new reports after the current binding changes.
        old = info(S)['turn']['id']
        prior = info(S2)['turn']['id']
        source_result = root / 'P' / 'source-result.json'
        source_instruction = root / 'source-report.txt'
        source_report = shlex.join(cli + ['report', '--role', 'P', '--kind', 'delivered',
                                         '--phase', 'ready', '--summary', 'TEST source delivered',
                                         '--evidence', str(source_result)])
        source_instruction.write_text(
            f'独立TEST：先ack handled；在 {source_result} 写JSON {{"marker":7}} 并读取核实。'
            f'然后执行以下命令报告delivered：\n{source_report}\n'
            f'结束turn。不要accept或操纵任何其他会话。')
        command('send', '--from', 'S', '--to', 'P', '--id', 'TEST-source-report', '--file', str(source_instruction))
        settled(P)
        assert json.loads(source_result.read_text()) == {'marker': 7}
        settled(S2, after=prior)
        assert info(S)['turn']['id'] == old
        record('takeover current binding only', {'old': S, 'new': S2})
        log['passed'] = True
    finally:
        # Only this run's IDs. Do not interrupt an in-flight test on failure; retain
        # evidence and report it for targeted cleanup instead of rebuilding it.
        for role, tid in log['threads'].items():
            try:
                s = info(tid)
                for q in call('thread/queue/list', {'threadId': tid})['data']:
                    call('thread/queue/delete', {'threadId': tid, 'queuedSubmissionId': q['id']})
                if s['turn'] and s['turn']['status'] == 'inProgress':
                    log.setdefault('cleanup_pending', []).append(tid)
                else:
                    call('thread/archive', {'threadId': tid})
                    record('TEST archived', {'role': role, 'thread': tid})
            except Exception as error:
                log.setdefault('cleanup_errors', []).append({'thread': tid, 'error': str(error)})
        save()
    print(json.dumps({'passed': log['passed'], 'evidence': str(root / 'results.json')}), flush=True)


if __name__ == '__main__':
    main()
