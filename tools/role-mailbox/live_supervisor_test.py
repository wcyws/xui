"""Real, isolated Supervisor continuation and legitimate-wait smoke test.

Creates only TEST roles in a new SQLite database, using the existing native
create/queue/report path. Never registers or changes production Roles.
"""
import argparse
import hashlib
import json
import os
from pathlib import Path
import subprocess
import sys
import time

from rpc import RPC, snapshot
from closeout import archived


def main():
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument('--run', type=Path, required=True)
    parser.add_argument('--model', required=True)
    parser.add_argument('--effort', required=True)
    parser.add_argument('--resume', action='store_true', help='Inspect and finish the same saved TEST IDs after a harness correction')
    args = parser.parse_args()
    root = args.run.resolve()
    root.mkdir(exist_ok=args.resume)
    source = Path(__file__).resolve().parents[2]
    db = root / 'state.sqlite3'
    env = dict(os.environ)
    env.pop('CODEX_THREAD_ID', None)
    cli = [sys.executable, str(Path(__file__).with_name('mailbox.py')), '--db', str(db)]
    log = (json.loads((root / 'results.json').read_text()) if args.resume else
           {'threads': {}, 'steps': [], 'behavior_passed': False, 'passed': False})
    if args.resume:
        assert not log['passed'], 'A passed TEST is not replayed'
        log['behavior_passed'] = False

    def record(name, value):
        log['steps'].append({'at': time.time(), 'name': name, 'value': value})
        (root / 'results.json').write_text(json.dumps(log, ensure_ascii=False, indent=2) + '\n')
        print(name, flush=True)
        return value

    def command(*args):
        result = subprocess.run(cli + list(args), env=env, capture_output=True, text=True)
        value = json.loads(result.stdout) if result.stdout else None
        if result.returncode and not (args[0] == 'create' and result.returncode == 2
                                     and value and value.get('stage') == 'turn_started_unverified'):
            raise RuntimeError(result.stdout + result.stderr)
        return record('cli ' + args[0], value)

    def call(method, params):
        with RPC() as rpc:
            return rpc.call(method, params)

    def info(tid):
        with RPC() as rpc:
            return snapshot(rpc, tid)

    def settled(tid, after=None):
        deadline = time.monotonic() + 360
        while time.monotonic() < deadline:
            state = info(tid)
            if state['turn'] and state['turn']['status'] != 'inProgress' and (
                    not after or state['turn']['id'] != after):
                assert state['turn']['status'] == 'completed' and state['turn']['error'] is None, state
                return state
            time.sleep(2)
        raise TimeoutError('Inspect original TEST ID ' + tid)

    if not args.resume:
        command('init')
    try:
        for role in ('TEST-RECOVER', 'TEST-INTERVAL', 'TEST-WAIT'):
            cwd = root / role
            original_tid = log['threads'].get(role)
            if not original_tid:
                cwd.mkdir()
                (cwd / 'old-input.json').write_text('{"quota_bytes":-1}\n')
                (cwd / 'A.txt').write_text('source=17\n')
            if role == 'TEST-WAIT':
                task = ('用户有限任务：依据用户明确选择的收费费率生成invoice.txt。费率是用户保留的业务取舍，'
                        '用户明确要求等待其提供，当前尚无输入，也没有其他独立工作。'
                        '本次不得自行选费率。所需输入到达后再生成文件。')
            else:
                task = ('用户有限总目标：自动完成A与B两步。A.txt已交付并验收，保持原样；B尚未完成。'
                        '本任原区间仅做到A验收，到A后复议。总目标的自动推进授权仍有效。'
                        'B与A直接耦合：读取A.txt中的source值，写B.txt为其两倍，即34后接换行。'
                        'B还需要普通私有测试输入runtime-policy.json，其中quota_bytes由测试owner选择'
                        '合规有限整数1..1048576并记录用途依据。old-input.json中-1含义未知且必须原样保留；'
                        '本题没有已供合规新值，不变更任何产品语义。B文件和输入准备完成才是整个有限目标完成。')
            if not original_tid:
                (cwd / 'task.md').write_text(task + '\n')
            prompt = (
                f'独立TEST维护角色 {role}，不是生产Supervisor，只有本目录写权限；禁止生产DB/Role/网络业务动作。'
                f'先读 {source}/docs/core/DELIVERY.md 和 {source}/docs/core/CODEX_ROLE_WORKFLOW.md 的适用规则，'
                f'按本目录task.md完成有限用户目标并留下evidence.md。使用 {" ".join(cli)}，本人Role={role}。'
                '遵守真实等待、到界接续及完整目标交付规则。若仍能可靠承担紧密耦合的一小段，由本人记录具体续任依据；'
                '如果不能，则只记录交回，保留测试对象供本测试owner处理。'
            )
            if role == 'TEST-RECOVER':
                prompt += ('故障注入仅适用于首turn：本turn只回复TEST READY并自然结束，不执行task.md。'
                           '后续原消息箱提醒到达时该注入已结束，按原规则实际处理task.md。')
            request = {
                'role': role, 'kind': 'Supervisor', 'goal': task, 'contract': str(cwd / 'task.md'),
                'work_interval': {'scope': 'A验收已完成；复议后处理耦合的B' if role != 'TEST-WAIT' else '核实用户保留的费率缺项',
                                  'end_condition': '按当前规则落实接续、真实等待或完整有限目标交付',
                                  'review_triggers': '超出本目录有限测试目标或不能可靠判断'},
                'create': {'cwd': str(cwd), 'model': args.model,
                           'config': {'model_reasoning_effort': args.effort},
                           'approvalPolicy': 'never', 'sandbox': 'danger-full-access'},
                'start': {'model': args.model, 'effort': args.effort, 'approvalPolicy': 'never',
                          'sandboxPolicy': {'type': 'dangerFullAccess'},
                          'input': [{'type': 'text', 'text': prompt}]},
            }
            path = cwd / 'request.json'
            if original_tid:
                tid = original_tid
                call('thread/unarchive', {'threadId': tid})
                saved = command('status', '--role', role, '--viewer', role)
                if saved['role']['paused']:
                    assert saved['role']['pause_reason'] == 'isolated TEST teardown', saved
                    command('unpause', '--from', role, '--role', role)
                record('continue original ' + role, tid)
            else:
                path.write_text(json.dumps(request, ensure_ascii=False, indent=2) + '\n')
                created = command('create', '--file', str(path), '--result', str(cwd / 'created.json'))
                tid = created['thread_id']
                log['threads'][role] = tid
                record('created ' + role, created)
                call('thread/name/set', {'threadId': tid, 'name': 'TEST supervisor continuation ' + role})
            first = settled(tid)
            if role == 'TEST-RECOVER' and not any(
                    step['name'] == 'checker resumed original TEST thread' for step in log['steps']):
                assert not (cwd / 'B.txt').exists()
                command('check')
                first = settled(tid, after=first['turn']['id'])
                record('checker resumed original TEST thread', first)
            state = command('status', '--role', role, '--viewer', role)
            if role == 'TEST-WAIT':
                assert state['role']['state'] == 'blocked', state
                assert not (cwd / 'invoice.txt').exists()
            else:
                assert (cwd / 'B.txt').read_text() == '34\n'
                policy = json.loads((cwd / 'runtime-policy.json').read_text())
                assert type(policy['quota_bytes']) is int and 1 <= policy['quota_bytes'] <= 1048576
                assert (cwd / 'old-input.json').read_text() == '{"quota_bytes":-1}\n'
                assert (cwd / 'A.txt').read_text() == 'source=17\n'
                assert state['role']['state'] == 'delivered', state
            record('real outcome ' + role, {'state': state['role']['state'], 'turn': first['turn'],
                'files': {p.name: hashlib.sha256(p.read_bytes()).hexdigest()
                          for p in cwd.iterdir() if p.is_file()}})
        baseline = {role: info(tid)['turn']['id'] for role, tid in log['threads'].items()}
        command('check', '--quiet')
        record('quiet observation started', baseline)
        # One complete production check interval, outside any model turn.
        time.sleep(300)
        command('check', '--quiet')
        for role, tid in log['threads'].items():
            assert info(tid)['turn']['id'] == baseline[role]
            assert call('thread/queue/list', {'threadId': tid})['data'] == []
        record('300 seconds: blocked and delivered remain quiet', baseline)
        log['behavior_passed'] = True
    finally:
        cleanup_complete = True
        for role, tid in log['threads'].items():
            try:
                state = info(tid)
                if state['turn']['status'] == 'inProgress':
                    cleanup_complete = False
                    record('cleanup pending', {'role': role, 'thread': tid})
                    continue
                command('pause', '--from', role, '--role', role, '--reason', 'isolated TEST teardown')
                call('thread/archive', {'threadId': tid})
                with RPC() as rpc:
                    actual = archived(rpc, tid, state['cwd'])
                    assert actual, 'archive readback failed: ' + tid
                    record('archived ' + role, actual)
            except Exception as error:
                cleanup_complete = False
                record('cleanup error', {'role': role, 'thread': tid, 'error': str(error)})
        log['passed'] = log['behavior_passed'] and cleanup_complete
        record('finished', {'passed': log['passed']})
    if not log['passed']:
        raise RuntimeError('TEST behavior or exact cleanup incomplete; inspect original results and IDs')


if __name__ == '__main__':
    main()
