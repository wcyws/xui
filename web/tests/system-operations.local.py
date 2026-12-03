"""Prepare two isolated loopback SSH/Agent nodes and run the production browser proof."""

import argparse
import base64
from contextlib import ExitStack
from hashlib import sha256
import json
import os
from pathlib import Path
import re
import shutil
import socket
import sqlite3
import subprocess
import tarfile
import time
import urllib.request


def wait_for(check, timeout=25):
    deadline = time.monotonic() + timeout
    while time.monotonic() < deadline:
        try:
            return check()
        except OSError:
            time.sleep(.15)
    return check()


def free_port():
    with socket.socket() as server:
        server.bind(('127.0.0.1', 0))
        return server.getsockname()[1]


def listen(port):
    with socket.create_connection(('127.0.0.1', port), timeout=.4):
        pass


def run(*argv, **kwargs):
    return subprocess.run(argv, check=True, timeout=30, **kwargs)


def save(path, value):
    path.write_text(json.dumps(value, ensure_ascii=False, indent=2) + '\n')


def api(base, path, payload=None, *, method=None, status=200):
    body = None if payload is None else json.dumps(payload).encode()
    request = urllib.request.Request(base + '/api/v1' + path, data=body, method=method,
                                     headers={'Content-Type': 'application/json'})
    with urllib.request.urlopen(request, timeout=12) as response:
        assert response.status == status, (path, response.status)
        return json.load(response)['data']


def stop(process, privileged):
    if process.poll() is None:
        if privileged:
            run('sudo', '-n', 'kill', '-TERM', str(process.pid))
        else:
            process.terminate()
    process.wait(timeout=20)


def spawn(stack, argv, log, *, env=None, privileged=False):
    with log.open('wb') as output:
        process = subprocess.Popen(argv, stdout=output, stderr=subprocess.STDOUT, env=env)
    stack.callback(stop, process, privileged)
    return process


def start_controller(stack, binary, dest, port):
    dest.mkdir()
    key = dest / 'codec.key'
    key.write_bytes(base64.b64encode(os.urandom(32)) + b'\n')
    env = {name: value for name, value in os.environ.items() if not name.startswith('XUI_CONTROLLER_')}
    env.update(XUI_CONTROLLER_SECRET_KEY_FILE=str(key), XUI_CONTROLLER_DB_PATH=str(dest / 'controller.db'),
               XUI_CONTROLLER_HTTP_BIND_ADDRESS='127.0.0.1', XUI_CONTROLLER_HTTP_PORT=str(port),
               XUI_CONTROLLER_HTTPS_ENABLED='false')
    spawn(stack, [binary], dest / 'controller.log', env=env)
    base = f'http://127.0.0.1:{port}'
    wait_for(lambda: api(base, '/nodes'))
    return base


def create_node(base, alias, port, key):
    credential = api(base, '/credentials', {'name': alias, 'type': 'private_key', 'username': 'root',
                                            'secret': key.read_text()})
    return api(base, '/nodes', {'alias': alias, 'host': '127.0.0.1', 'port': port,
                                'credential': credential['id']})['ID']


def read_database(path, statement, params=()):
    with sqlite3.connect(path.as_uri() + '?mode=ro', uri=True) as db:
        db.row_factory = sqlite3.Row
        return [dict(row) for row in db.execute(statement, params)]


def verify_persistence(root, spec, runtime):
    result = json.loads((root / 'result.json').read_text())
    evidence = {}
    for item in result['tasks']:
        tag, task_id = item['tag'], item['id']
        db = root / ('recovery' if tag == 'center' else 'operations') / 'controller.db'
        task, = read_database(db, 'SELECT * FROM tasks WHERE id = ?', (task_id,))
        task['payload'] = json.loads(task['payload'])
        logs = read_database(db, 'SELECT * FROM task_logs WHERE task_id = ? ORDER BY sequence', (task_id,))
        evidence[tag] = {'task': task, 'logs': logs}
    save(root / 'sqlite-task-readback.json', evidence)
    for tag, record in evidence.items():
        task, rows = record['task'], record['logs']
        wire = json.loads((root / f'{tag}-task.json').read_text())
        events = [event.split('data: ', 1)[1] for event in (root / f'{tag}.sse').read_text().split('\n\n')
                  if 'event: log\n' in event]
        observed = [{**log, 'sequence': int(log['sequence'])} for log in map(json.loads, events)]
        assert observed == rows
        assert {**task, 'status': 'succeeded' if task['status'] == 'success' else task['status']} == wire

    attachment = json.loads((root / 'original-attachment.json').read_text())
    with tarfile.open(root / attachment['name']) as package:
        database_bytes = package.extractfile('controller.db').read()
    extracted_db = root / 'original-attachment.db'
    extracted_db.write_bytes(database_bytes)
    select = 'SELECT id, alias, host, ssh_port, credential_id FROM nodes ORDER BY id'
    before = read_database(extracted_db, select)
    after = read_database(root / 'recovery/controller.db', select)
    save(root / 'sqlite-recovery-nodes.json', {'package': before, 'installed': after})
    expected = runtime['recovery']
    assert {row['id']: row['alias'] for row in after} == {
        expected['id']: spec['recovery']['alias'], expected['live_id']: spec['recovery']['live_alias'],
    }
    assert before == after
    assert sha256(database_bytes).hexdigest() == evidence['center']['task']['payload']['source']['manifest']['database_sha256']
    save(root / 'verified.json', result)


def copy_executable(path, root):
    # Use the real host shell and curl with just their load-time libraries in the chroot.
    source = Path(path)
    paths = [path, *re.findall(r'(/\S+)\s+\(0x', run('ldd', path, capture_output=True, text=True).stdout)]
    for name in paths:
        dest = root / name.lstrip('/')
        dest.parent.mkdir(parents=True, exist_ok=True)
        shutil.copy2(source if name == path else name, dest)


def start_node(stack, base, binaries, dest, label, port, certificate):
    dest.mkdir()
    host_key = dest / 'host-key'
    identity = dest / 'client-key'
    run('ssh-keygen', '-q', '-t', 'ed25519', '-N', '', '-f', str(host_key))
    run('ssh-keygen', '-q', '-t', 'ed25519', '-N', '', '-f', str(identity))
    node_id = create_node(base, label, port, identity)
    root = dest / 'root'
    root.mkdir()
    with (dest / 'init.json').open('wb') as log:
        run('sudo', '-n', binaries / 'xnode', 'init', '-root', root, '-node-id', node_id,
            '-service-user', 'root', '-agent-binary', binaries / 'xnode-agent', '-dry-run', '-json', stdout=log)

    run('sudo', '-n', 'chown', '-R', f'{os.getuid()}:{os.getgid()}', root)
    for path in ('/bin/sh', '/usr/bin/curl', '/usr/bin/cat', '/usr/bin/uname'):
        copy_executable(path, root)
    shutil.copy2(binaries / 'xnode', root / 'usr/local/bin/xnode')
    for directory in ('etc/ssl/certs', 'run/xui', 'root', 'dev'):
        (root / directory).mkdir(parents=True, exist_ok=True)
    run('sudo', '-n', 'mknod', '-m', '666', root / 'dev/null', 'c', '1', '3')
    if certificate:
        shutil.copy2(certificate, root / 'etc/ssl/certs/ca-certificates.crt')
    (root / 'etc/passwd').write_text('root:x:0:0:root:/root:/bin/sh\n')
    (root / 'etc/group').write_text('root:x:0:\n')
    shutil.copy2('/etc/os-release', root / 'etc/os-release')
    (root / 'etc/xui/agent/config.json').write_text(json.dumps({
        'state_db_path': '/var/lib/xui/state.db', 'ipc_socket_path': '/run/xui/agent.sock',
        'core': {'type': 'xray', 'api_address': f'127.0.0.1:{free_port()}'},
    }))
    (root / 'root/identity').write_text(label + '\n')
    run('sudo', '-n', 'chown', 'root:root', root / 'run/xui')

    # The per-key command only places OpenSSH's original command in the same
    # chroot as the real Agent; the shell, xnode and IPC handle the product work.
    script = dest / 'enter-node'
    script.write_text('#!/bin/sh\nexec /usr/sbin/chroot ' + str(root) +
                      ' /bin/sh -c "$SSH_ORIGINAL_COMMAND"\n')
    script.chmod(0o700)
    own_pub = Path(str(identity) + '.pub').read_text().strip()
    authorized = dest / 'authorized_keys'
    authorized.write_text(f'restrict,command="{script}" {own_pub}\n')
    config = dest / 'sshd_config'
    config.write_text(f'''Port {port}
ListenAddress 127.0.0.1
HostKey {host_key}
PidFile {dest}/sshd.pid
AuthorizedKeysFile {authorized}
AllowUsers root
PermitRootLogin forced-commands-only
AuthenticationMethods publickey
PasswordAuthentication no
KbdInteractiveAuthentication no
UsePAM no
StrictModes no
PrintMotd no
PrintLastLog no
LogLevel VERBOSE
''')
    spawn(stack, ['sudo', '-n', 'chroot', root, '/usr/local/bin/xnode-agent'], dest / 'agent.log', privileged=True)
    wait_for(lambda: (root / 'run/xui/agent.sock').stat())
    spawn(stack, ['sudo', '-n', '/usr/sbin/sshd', '-D', '-e', '-f', config], dest / 'sshd.log', privileged=True)
    wait_for(lambda: listen(port))
    api(base, f'/nodes/{node_id}/test-ssh', method='POST')
    return {'id': node_id, 'alias': label, 'port': port, 'root': str(root)}


def main():
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument('--input', required=True, type=Path)
    parser.add_argument('--root', required=True, type=Path)
    parser.add_argument('--controller', required=True, type=Path)
    parser.add_argument('--node-binaries', required=True, type=Path)
    parser.add_argument('--playwright', required=True, type=Path)
    parser.add_argument('--chromium', type=Path)
    args = parser.parse_args()
    os.umask(0o077)
    root = args.root.resolve()
    spec = json.loads(args.input.read_text())
    assert len(spec['nodes']) == 2 and len({node['alias'] for node in spec['nodes']}) == 2
    root.mkdir()
    assert not any(char.isspace() for char in str(root))
    save(root / 'input.json', spec)
    certificate = root / 'receiver.crt'
    cert_key = root / 'receiver.key'
    run('openssl', 'req', '-x509', '-newkey', 'rsa:2048', '-nodes', '-days', '1', '-subj', '/CN=127.0.0.1',
        '-addext', 'subjectAltName=IP:127.0.0.1', '-keyout', cert_key, '-out', certificate, stderr=subprocess.DEVNULL)
    binaries = args.node_binaries.resolve()
    sha = {path.name: sha256(path.read_bytes()).hexdigest() for path in
           (args.controller.resolve(), binaries / 'xnode', binaries / 'xnode-agent')}
    evidence = Path(__file__).parent
    with ExitStack() as stack:
        main_base = start_controller(stack, args.controller.resolve(), root / 'operations', free_port())
        nodes = [start_node(stack, main_base, binaries, root / f'node-{i}', node['alias'], free_port(), certificate if i == 1 else None)
                 for i, node in enumerate(spec['nodes'])]
        save(root / 'runtime.json', {'main_base': main_base, 'nodes': nodes, 'sha256': sha})
        restore_base = start_controller(stack, args.controller.resolve(), root / 'recovery', free_port())
        # Use a socket bound without listen() as the deliberately unreachable target.
        offline = stack.enter_context(socket.socket())
        offline.bind(('127.0.0.1', 0))
        offline_port = offline.getsockname()[1]
        offline_key = root / 'offline-key'
        run('ssh-keygen', '-q', '-t', 'ed25519', '-N', '', '-f', str(offline_key))
        recovery_node = create_node(restore_base, spec['recovery']['alias'], offline_port, offline_key)
        live_recovery_node = start_node(stack, restore_base, binaries, root / 'recovery-node',
                                       spec['recovery']['live_alias'], free_port(), None)
        receiver_port = free_port()
        receiver_password = base64.b64encode(os.urandom(18)).decode()
        receiver_env = {**os.environ, 'W16_TEST_RECEIVER_PASSWORD': receiver_password}
        spawn(stack, ['node', evidence / 'system-operations.browser.mjs', 'receive', root, str(receiver_port),
                      certificate, cert_key], root / 'receiver.log', env=receiver_env)
        wait_for(lambda: listen(receiver_port))
        runtime = {'main_base': main_base, 'restore_base': restore_base, 'nodes': nodes, 'sha256': sha,
                   'recovery': {'id': recovery_node, 'port': offline_port, 'live_id': live_recovery_node['id']},
                   'receiver_port': receiver_port}
        save(root / 'runtime.json', runtime)
        with (root / 'browser.log').open('wb') as log:
            browser_run = ['node', evidence / 'system-operations.browser.mjs', 'run', root, args.playwright.resolve()]
            if args.chromium:
                browser_run.append(args.chromium.resolve())
            subprocess.run(browser_run, check=True, timeout=180, env=receiver_env, stdout=log, stderr=subprocess.STDOUT)
    verify_persistence(root, spec, runtime)


if __name__ == '__main__':
    main()
