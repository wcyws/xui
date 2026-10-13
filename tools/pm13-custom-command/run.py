#!/usr/bin/env python3
"""Normal embedded Controller/real VM/browser proof with external inputs."""
import argparse
import base64
import hashlib
import json
import os
from pathlib import Path
import shlex
import shutil
import signal
import socket
import sqlite3
import subprocess
import time
import urllib.request

import paramiko


parser = argparse.ArgumentParser()
parser.add_argument('--manifest', type=Path, required=True)
parser.add_argument('--run', type=Path, required=True)
parser.add_argument('--binary', type=Path, required=True)
parser.add_argument('--playwright', type=Path, required=True)
parser.add_argument('--chromium', type=Path, required=True)
args = parser.parse_args()
repo = Path(__file__).resolve().parents[2]
root = args.run.resolve()
root.mkdir(parents=True, exist_ok=False)
os.chmod(root, 0o700)
manifest = json.loads(args.manifest.read_text())
(root / 'input.json').write_bytes(args.manifest.read_bytes())
binary = root / 'xpanel-controller'
shutil.copy2(args.binary, binary)
(root / 'secret-key').write_bytes(base64.b64encode(os.urandom(32)) + b'\n')
os.chmod(root / 'secret-key', 0o600)
profile = json.loads(Path('/work/xui/.local/user-resources/node-test-vm-20261012.json').read_text())
ssh = paramiko.SSHClient()
ssh.set_missing_host_key_policy(paramiko.AutoAddPolicy())
ssh.connect(profile['host'], port=profile.get('ssh_port') or 22, username=profile['username'], password=profile['password'])
process = None
controller_log = None
directory_created = False
remote_execution_stopped = False
env = dict(os.environ, PATH='/usr/local/go/bin:' + os.environ['PATH'], CUSTOM_COMMAND_PRODUCTION_ROOT=str(root),
           CUSTOM_COMMAND_PLAYWRIGHT=str(args.playwright.resolve()), CUSTOM_COMMAND_CHROMIUM=str(args.chromium.resolve()))


def save(name, value):
    (root / name).write_text(json.dumps(value, indent=2, ensure_ascii=False) + '\n')


def remote(command):
    _, stdout, stderr = ssh.exec_command(command)
    data, error = stdout.read(), stderr.read()
    status = stdout.channel.recv_exit_status()
    if status != 0:
        raise RuntimeError('remote proof command failed with status ' + str(status))
    return data


def browser(action, case):
    with (root / f'{case}-{action}-browser.log').open('w') as log:
        subprocess.run(['node', str(repo / 'tools/pm13-custom-command/browser.mjs'), str(root), base, action, case], env=env, check=True, stdout=log, stderr=subprocess.STDOUT, timeout=60)


def get(path):
    with urllib.request.urlopen(base + path, timeout=10) as response:
        return response.read()


def task(case):
    accepted = json.loads((root / f'{case}-accepted.json').read_text())
    return json.loads(get('/api/v1/tasks/' + accepted['data']['id']))['data']


def wait_task(case, terminal=True):
    deadline = time.monotonic() + 20
    while time.monotonic() < deadline:
        row = task(case)
        ready = row['status'] in ('succeeded', 'failed') if terminal else row['status'] == 'running'
        if ready:
            return row
        time.sleep(0.1)
    raise AssertionError('Task did not reach required state: ' + case)


def snapshot():
    with sqlite3.connect(root / 'controller.db') as db:
        schema = list(db.execute("SELECT type,name,tbl_name,sql FROM sqlite_master WHERE name NOT LIKE 'sqlite_%' ORDER BY type,name"))
        tables = [r[0] for r in db.execute("SELECT name FROM sqlite_master WHERE type='table' AND name NOT LIKE 'sqlite_%' ORDER BY name")]
        rows = {table: list(db.execute('SELECT * FROM "' + table + '" ORDER BY rowid')) for table in tables if table not in ('tasks', 'task_logs')}
    # Persist BLOBs as hex solely to compare stored opaque bytes.
    return {'schema': schema, 'rows': json.loads(json.dumps(rows, default=lambda value: {'blob_hex': value.hex()}))}


def start(index):
    global process, controller_log
    controller_log = (root / f'controller-{index}.log').open('w')
    process = subprocess.Popen([str(binary), '-config', str(root / 'controller.json')], env=env, stdout=controller_log, stderr=subprocess.STDOUT)
    for _ in range(100):
        if process.poll() is not None:
            raise RuntimeError('normal Controller exited')
        try:
            get('/api/v1/nodes')
            return
        except OSError:
            time.sleep(0.1)
    raise RuntimeError('normal Controller did not listen')


def stop(hard=False):
    global process
    if process and process.poll() is None:
        process.send_signal(signal.SIGKILL if hard else signal.SIGTERM)
        process.wait(timeout=15)
    if controller_log:
        controller_log.close()
    process = None


def stop_remote_execution(directory):
    def processes():
        return [line.split(None, 3) for line in remote('ps -eo pid=,ppid=,stat=,args=').decode().splitlines()]

    rows = processes()
    selected = {row[0] for row in rows if directory in row[3]}
    ordered = list(selected)
    for parent in ordered:
        for row in rows:
            if row[1] == parent and row[0] not in selected:
                selected.add(row[0])
                ordered.append(row[0])
    save('remote-execution-before-stop.json', [row for row in rows if row[0] in selected])
    if ordered:
        remote('kill -TERM ' + ' '.join(reversed(ordered)) + ' 2>/dev/null || true')
    for _ in range(50):
        active = [row for row in processes() if (row[0] in selected or directory in row[3]) and not row[2].startswith('Z')]
        if not active:
            save('remote-execution-after-stop.json', active)
            return
        time.sleep(0.1)
    raise AssertionError('remote execution is still active')


def evidence(case):
    row = wait_task(case)
    save(f'{case}-get.json', row)
    accepted = json.loads((root / f'{case}-accepted.json').read_text())
    raw = get('/api/v1/tasks/' + accepted['data']['id'] + '/events')
    (root / f'{case}-events.sse').write_bytes(raw)
    browser('read', case)
    with sqlite3.connect(root / 'controller.db') as db:
        logs = [dict(zip(('sequence', 'stream', 'source', 'message'), r)) for r in db.execute('SELECT sequence,stream,source,message FROM task_logs WHERE task_id=? ORDER BY sequence', (row['id'],))]
        payload = json.loads(db.execute('SELECT payload FROM tasks WHERE id=?', (row['id'],)).fetchone()[0])
    save(f'{case}-sql.json', {'task': row, 'payload': payload, 'logs': logs})
    sse_logs = [json.loads(block.split('\ndata: ', 1)[1]) for block in raw.decode().split('\n\n') if 'event: log\n' in block]
    dom = json.loads((root / f'{case}-tasks-dom.json').read_text())
    assert dom['payload'] == payload == row['payload']
    assert [(str(l['sequence']), l['stream'], l['source'], l['message']) for l in logs] == [(str(l['sequence']), l['stream'], l['source'], l['message']) for l in dom['logs']]
    assert [(str(l['sequence']), l['stream'], l['source'], l['message']) for l in logs] == [(str(l['sequence']), l['stream'], l['source'], l['message']) for l in sse_logs]
    input = next(c for c in manifest['cases'] if c['id'] == case)
    assert payload['command'] == input['command']
    assert payload['exit_code'] == input['exit_code']
    expected_outcome = 'unknown' if input['exit_code'] is None else 'completed' if input['exit_code'] == 0 else 'failed'
    assert payload['outcome'] == expected_outcome
    assert payload['output_complete'] == (input['exit_code'] == 0)
    for stream in ('stdout', 'stderr'):
        output = ''.join(l['message'] for l in logs if l['stream'] == stream)
        (root / f'{case}-{stream}.txt').write_text(output)
        if stream in input:
            assert output == input[stream], (case, stream, 'output mismatch')
        if stream + '_prefix' in input:
            assert output.startswith(input[stream + '_prefix']), (case, stream, 'missing prefix')
    return payload


try:
    directory = manifest['remote_directory']
    # A fresh directory avoids overwriting any previous proof or user effects.
    remote('test ! -e ' + shlex.quote(directory) + ' && mkdir -p ' + shlex.quote(directory))
    directory_created = True
    (root / 'vm-environment.txt').write_bytes(remote('cat /etc/os-release; ssh -V 2>&1; getent passwd $(id -u); readlink /bin/sh'))
    with socket.socket() as listener:
        listener.bind(('127.0.0.1', 0))
        port = listener.getsockname()[1]
    base = 'http://127.0.0.1:' + str(port)
    config = {'database': {'path': str(root / 'controller.db'), 'busy_timeout': '5s'}, 'secret_codec': {'key_file': str(root / 'secret-key')}, 'http': {'enabled': True, 'bind_address': '127.0.0.1', 'port': port}, 'https': {'enabled': False}}
    save('controller.json', config)
    with (root / 'seed.log').open('w') as log:
        subprocess.run(['/usr/local/go/bin/go', 'test', './internal/controller/app', '-run', '^TestCustomCommandProductionSeed$', '-count=1'], cwd=repo, env=env, check=True, stdout=log, stderr=subprocess.STDOUT)
    start(1)
    browser('cancel', 'success')
    assert remote('test ! -e ' + shlex.quote(directory + '/once.txt') + ' && printf absent') == b'absent'
    browser('submit', 'success')
    evidence('success')
    before = snapshot()
    save('independent-before.json', before)
    browser('submit', 'failure')
    evidence('failure')
    browser('submit', 'disconnect')
    evidence('disconnect')
    # A killed SSH child can leave the original pool holding a dead transport.
    # A new normal Controller owns a fresh pool; do not retry the old command.
    stop()
    start('fresh-pool')
    browser('submit', 'interrupted')
    wait_task('interrupted', terminal=False)
    browser('submit', 'queued')
    assert task('queued')['status'] == 'queued'
    save('pre-interruption.json', {case: task(case) for case in ('interrupted', 'queued')})
    stop(hard=True)
    start(2)
    for case in ('success', 'failure', 'disconnect', 'interrupted', 'queued'):
        evidence(case)
    after = snapshot()
    save('independent-after.json', after)
    assert before == after, 'independent DB/schema changed'
    effects = {}
    for file in ('once.txt', 'disconnect.txt', 'interrupted.txt', 'queued.txt'):
        data = remote('if test -f ' + shlex.quote(directory + '/' + file) + '; then cat ' + shlex.quote(directory + '/' + file) + '; fi')
        (root / ('remote-' + file)).write_bytes(data)
        effects[file] = data.decode()
    assert all(len(effects[f].splitlines()) == 1 for f in ('once.txt', 'disconnect.txt', 'interrupted.txt'))
    assert effects['queued.txt'] == ''
    stop()
    # Stop this run's command and its child processes, preserving other work.
    stop_remote_execution(directory)
    remote_execution_stopped = True
    save('result.json', {'manifest_sha256': hashlib.sha256(args.manifest.read_bytes()).hexdigest(), 'binary_sha256': hashlib.sha256(binary.read_bytes()).hexdigest(), 'source_head': subprocess.check_output(['git', 'rev-parse', 'HEAD'], cwd=repo, text=True).strip(), 'source_diff_sha256': hashlib.sha256(subprocess.check_output(['git', 'diff', 'HEAD'], cwd=repo)).hexdigest(), 'cases': [c['id'] for c in manifest['cases']], 'independent_state_equal': before == after, 'effects': effects, 'controller_stopped': True, 'browser_stopped': True, 'remote_execution_stopped': True})
    print('Complete proof saved in', root)
finally:
    stop()
    try:
        if directory_created and not remote_execution_stopped:
            stop_remote_execution(directory)
    finally:
        ssh.close()
