#!/usr/bin/env python3
"""Run the normal executable/embedded SPA recovery with external input/oracle.

Preparation uses only a new mount namespace and owned Node directory. The
service-manager adapter is copied from the existing accepted Node proof;
SSH, xnode, IPC, Agent, official Core, SQLite and HTTP remain real.
Requires paramiko, OpenSSH tools, and the normal built product binaries.
"""
import argparse
import base64
import concurrent.futures
import datetime as dt
import hashlib
import http.client
import io
import json
import os
import pathlib
import shlex
import signal
import socket
import sqlite3
import ssl
import stat
import struct
import subprocess
import tarfile
import threading
import time
import urllib.error
import urllib.request
import urllib.parse
import uuid
from http.server import BaseHTTPRequestHandler, ThreadingHTTPServer

import paramiko

UTC = dt.timezone.utc
REPO = pathlib.Path(__file__).resolve().parents[2]
REMOTE_BASE = '/var/tmp/xui-controller-recovery-2133'


def stamp():
    return dt.datetime.now(UTC).isoformat()


def sha(path):
    return hashlib.sha256(pathlib.Path(path).read_bytes()).hexdigest()


def wait_for(predicate, seconds, description):
    deadline = time.monotonic() + seconds
    while time.monotonic() < deadline:
        value = predicate()
        if value:
            return value
        time.sleep(.1)
    raise RuntimeError('Timed out: ' + description)


class Proof:
    def __init__(self, args):
        self.args = args
        self.input_path = pathlib.Path(args.input).resolve()
        self.oracle_path = pathlib.Path(args.oracle).resolve()
        self.f = json.loads(self.input_path.read_text())
        self.oracle = json.loads(self.oracle_path.read_text())
        self.out = pathlib.Path(args.out or self.f['controller_directory']).resolve()
        self.out.mkdir(mode=0o700, parents=True, exist_ok=False)
        self.executions = []
        self.record_lock = threading.Lock()
        self.processes = []
        self.admin = None
        self.keeper = None
        self.node_running = False
        self.remote = self.f['remote_root']
        if not self.remote.startswith(REMOTE_BASE + '/') or '..' in pathlib.PurePosixPath(self.remote).parts:
            raise ValueError('Node material must use the task-owned remote directory')
        if self.f['remote_ssh_port'] != 22243 or self.f['remote_port_range'] != list(range(31433, 31440)):
            raise ValueError('the assigned Node SSH/port reservation must be preserved exactly')
        if self.f['scenario'] != self.oracle['scenario']:
            raise ValueError('external input and oracle belong to different scenarios')
        self.base = 'http://127.0.0.1:' + str(self.f['http_port'])
        self.database = self.out / 'controller.db'
        self.binary = pathlib.Path(args.binary).resolve()
        self.key = pathlib.Path(self.f['codec_key_file']).resolve()
        self.cf_zone = uuid.uuid4().hex
        self.cf_token = 'own-not-live-token-' + uuid.uuid4().hex
        self.save('input.json', self.f)
        self.save('oracle.json', self.oracle)
        self.save('sealed-inputs.json', {'input': str(self.input_path), 'input_sha256': sha(self.input_path),
                                       'oracle': str(self.oracle_path), 'oracle_sha256': sha(self.oracle_path)})

    def save(self, name, value):
        path = self.out / name
        path.parent.mkdir(parents=True, exist_ok=True)
        path.write_text(json.dumps(value, indent=2, ensure_ascii=False) + '\n')
        path.chmod(0o600)

    def record(self, entry):
        with self.record_lock:
            self.executions.append({'at': stamp(), **entry})
            self.save('executions.json', self.executions)

    def command(self, argv, name, env=None, background=False):
        out = open(self.out / (name + '.stdout'), 'wb')
        err = open(self.out / (name + '.stderr'), 'wb')
        environment = {k: v for k, v in os.environ.items() if not k.startswith('XUI_CONTROLLER_')}
        proc = subprocess.Popen(argv, cwd=REPO, env={**environment, 'TMPDIR': str(self.out), **(env or {})}, stdout=out, stderr=err)
        self.record({'name': name, 'argv': argv, 'pid': proc.pid})
        if background:
            self.processes.append((name, proc, out, err))
            return proc
        code = proc.wait()
        out.close(); err.close()
        self.record({'name': name, 'exit': code})
        if code:
            raise RuntimeError(name + ': exit ' + str(code) + '; original output retained')

    def remote_command(self, command, name, namespace=False, check=True):
        if namespace:
            command = 'nsenter -t ' + str(self.keeper) + ' -m -- /bin/sh -c ' + shlex.quote(command)
        _, out, err = self.admin.exec_command(command, timeout=60)
        data, error = out.read(), err.read()
        code = out.channel.recv_exit_status()
        (self.out / (name + '.stdout')).write_bytes(data)
        (self.out / (name + '.stderr')).write_bytes(error)
        self.record({'name': name, 'remote_command': command, 'exit': code})
        if check and code:
            raise RuntimeError(name + ': remote exit ' + str(code) + '; original output retained')
        return data

    def upload(self, relative, data, mode=0o600):
        path = self.remote + '/' + relative
        # /proc/PID/root resolves to this exact owned path in its mount
        # namespace; it does not write the host's canonical mounts.
        target = '/proc/' + str(self.keeper) + '/root' + path
        with self.admin.open_sftp() as sftp:
            with sftp.file(target, 'wb') as file:
                file.write(data)
            sftp.chmod(target, mode)
        self.record({'name': 'upload ' + relative, 'target_in_namespace': path,
                     'bytes': len(data), 'sha256': hashlib.sha256(data).hexdigest()})

    def http(self, method, path, name, value=None, data=None, headers=None, expected=200):
        headers = dict(headers or {})
        if value is not None:
            data = json.dumps(value).encode()
            headers['Content-Type'] = 'application/json'
        request = urllib.request.Request(self.base + path, data=data, method=method, headers=headers)
        try:
            with urllib.request.urlopen(request, timeout=40) as response:
                code, raw = response.status, response.read()
        except urllib.error.HTTPError as error:
            code, raw = error.code, error.read()
        (self.out / (name + '.json')).write_bytes(raw)
        self.record({'name': name, 'method': method, 'path': path, 'http_status': code})
        if code != expected:
            raise AssertionError(name + ': HTTP ' + str(code) + '; original response retained')
        value = json.loads(raw)
        if expected < 400 and not value.get('ok'):
            raise AssertionError(name + ': unsuccessful envelope')
        return value.get('data', value)

    def upload_package(self, path, name, preview=False, expected=200):
        boundary = 'xui-recovery-' + uuid.uuid4().hex
        data = ('--' + boundary + '\r\nContent-Disposition: form-data; name="file"; filename="original.tar.gz"\r\n'
                'Content-Type: application/gzip\r\n\r\n').encode()
        data += pathlib.Path(path).read_bytes() + ('\r\n--' + boundary + '--\r\n').encode()
        return self.http('POST', '/api/v1/restore/controller' + ('/preview' if preview else ''), name,
                         data=data, headers={'Content-Type': 'multipart/form-data; boundary=' + boundary}, expected=expected)

    def start_controller(self, name, database=None, key=None, port=None, config=None):
        environment = {
            'XUI_CONTROLLER_DB_PATH': str(database or self.database),
            'XUI_CONTROLLER_SECRET_KEY_FILE': str(key or self.key),
            'XUI_CONTROLLER_HTTP_BIND_ADDRESS': '127.0.0.1',
            'XUI_CONTROLLER_HTTP_PORT': str(port or self.f['http_port']),
            'XUI_CONTROLLER_HTTPS_ENABLED': 'false',
        } if config is None else {}
        proc = self.command([str(self.binary)] + (['-config', str(config)] if config else []), name, env=environment, background=True)
        base = 'http://127.0.0.1:' + str(port or self.f['http_port'])
        def ready():
            if proc.poll() is not None:
                raise RuntimeError('normal Controller exited during startup')
            try:
                with urllib.request.urlopen(base + '/system', timeout=1) as response:
                    return response.status == 200
            except OSError:
                return False
        wait_for(ready, 20, 'normal embedded SPA')
        return proc

    def stop_controller(self, process, name):
        process.terminate()
        code = process.wait(timeout=30)
        self.record({'name': name, 'pid': process.pid, 'exit': code})
        if code != 0:
            raise AssertionError(name + ': normal process did not finish cleanly')

    def task(self, accepted, name, seconds=60):
        def terminal():
            try:
                value = self.http('GET', '/api/v1/tasks/' + accepted['id'], name)
                return value if value['status'] not in ('queued', 'running') else False
            except (OSError, AssertionError):
                return False
        return wait_for(terminal, seconds, 'original Task terminal readback')

    def db_snapshot(self, name):
        destination = self.out / (name + '.db')
        with sqlite3.connect('file:' + str(self.database) + '?mode=ro', uri=True) as source, sqlite3.connect(destination) as target:
            source.backup(target)
        destination.chmod(0o600)
        with sqlite3.connect(destination) as db:
            schema = db.execute('SELECT type,name,tbl_name,sql FROM sqlite_schema ORDER BY type,name').fetchall()
            rows = {}
            for (table,) in db.execute("SELECT name FROM sqlite_schema WHERE type='table' AND name NOT LIKE 'sqlite_%' ORDER BY name"):
                columns = [r[1] for r in db.execute('PRAGMA table_info("' + table + '")')]
                records = db.execute('SELECT * FROM "' + table + '"').fetchall()
                rows[table] = {'columns': columns, 'rows': [[{'blob_base64': base64.b64encode(v).decode()} if isinstance(v, bytes) else v for v in row] for row in records]}
        self.save(name + '.json', {'database_sha256': sha(destination), 'schema': schema, 'tables': rows})
        return destination

    def prepare_node(self):
        profile_path = pathlib.Path(self.args.node_profile)
        if profile_path.stat().st_mode & 0o077:
            raise ValueError('Node administrative profile must be owner-restricted')
        profile = json.loads(profile_path.read_text())
        self.node_host = profile['host']
        self.admin = paramiko.SSHClient()
        self.admin.set_missing_host_key_policy(paramiko.AutoAddPolicy())
        self.admin.connect(profile['host'], port=profile.get('ssh_port') or 22, username=profile['username'],
                           password=profile['password'], look_for_keys=False, allow_agent=False, timeout=15)
        before = self.remote_command("set -eu\nps -p 624668,626384 -o pid=,comm=\nsha256sum /etc/xui/agent/config.json\n"
                                     "ss -H -lntp | awk '$4 ~ /:(22243|3143[3-9])$/ {print}'\ndf -Pk /var/tmp\nfree -b\n", 'node-before')
        if 'bd70c9ba1960885ee2e68e84cc80f381bb3c6cc8fc9add8d029326cc36e53c21' not in before.decode():
            raise RuntimeError('canonical Node configuration changed; preserve before mutation')
        self.remote_command('test -z "$(ss -H -lnt | awk \'$4 ~ /:(22243|3143[3-9])$/ {print}\')"', 'reserved-ports-free')
        token = uuid.uuid4().hex[:10]
        host_pid = REMOTE_BASE + '/namespace-' + token + '.pid'
        keeper_command = 'mount -t tmpfs -o size=160m,mode=0700 tmpfs ' + shlex.quote(REMOTE_BASE) + '; exec sleep infinity'
        self.remote_command('set -eu\nmkdir -p ' + shlex.quote(REMOTE_BASE) + '\n'
                            'nohup unshare --mount --propagation private /bin/sh -ec ' + shlex.quote(keeper_command) +
                            ' >' + REMOTE_BASE + '/namespace-' + token + '.log 2>&1 </dev/null & echo $! >' + host_pid,
                            'start-owned-mount-namespace')
        self.keeper = int(self.remote_command('cat ' + host_pid, 'namespace-pid'))
        self.remote_command('mountpoint -q ' + shlex.quote(REMOTE_BASE) + '\nmkdir -p ' +
                            ' '.join(shlex.quote(self.remote + '/' + p) for p in ['bin', 'var', 'etc-xui/agent', 'units', 'service']),
                            'namespace-private-storage', namespace=True)
        self.save('namespace.json', {'keeper_pid': self.keeper, 'owned_path': self.remote, 'tmpfs_bytes': 160 * 1024 * 1024,
                                     'reason': 'existing VM root disk is full; no old files removed', 'host_pid_record': host_pid})
        for name, path in [('xnode', self.args.xnode), ('xnode-agent', self.args.agent), ('xray', self.args.core)]:
            self.upload('bin/' + name, pathlib.Path(path).read_bytes(), 0o755)
        key_path = self.out / 'node-ssh-key'
        self.command(['ssh-keygen', '-q', '-t', 'ed25519', '-N', '', '-f', str(key_path)], 'new-owned-ssh-key')
        self.upload('authorized_keys', key_path.with_suffix('.pub').read_bytes())
        self.remote_command('ssh-keygen -q -t ed25519 -N \'\' -f ' + shlex.quote(self.remote + '/host_key'), 'new-owned-host-key', namespace=True)
        ports = self.f['remote_port_range']
        self.api_port, self.inbound_port = ports[0], ports[1]
        self.client_id = str(uuid.uuid4())
        self.client_uuid = str(uuid.uuid4())
        self.hy2_auth = uuid.uuid4().hex
        self.browser('identities')
        created = json.loads((self.out / 'browser-created.json').read_text())
        self.credential_id, self.node_id = created['credential_id'], created['node_id']
        self.save('fixture-identities.json', {'node_id_from_normal_create': self.node_id, 'client_id_before_client_actions': self.client_id, 'vless_uuid': self.client_uuid})
        api = '127.0.0.1:' + str(self.api_port)
        config = {'traffic_interval': '1s', 'state_db_path': self.remote + '/var/state.db', 'ipc_socket_path': self.remote + '/agent.sock',
                  'core': {'type': 'xray', 'api_address': api}}
        self.upload('etc-xui/agent/config.json', json.dumps(config).encode())
        initial = {'log': {'loglevel': 'warning'}, 'api': {'tag': 'api', 'services': ['HandlerService', 'StatsService']}, 'stats': {},
                   'inbounds': [{'tag': 'api-in', 'listen': '127.0.0.1', 'port': self.api_port, 'protocol': 'dokodemo-door', 'settings': {'address': '127.0.0.1'}}],
                   'outbounds': [{'tag': 'prepared-direct', 'protocol': 'freedom'}],
                   'routing': {'rules': [{'type': 'field', 'inboundTag': ['api-in'], 'outboundTag': 'api'}]}}
        self.upload('var/active.json', json.dumps(initial).encode())
        argv = ['/usr/bin/env', '-u', 'xray.location.confdir', '-u', 'XRAY_LOCATION_CONFDIR', '--', self.remote + '/bin/xray', 'run', '-config', self.remote + '/var/active.json']
        self.upload('service/loaded.json', json.dumps(argv).encode())
        unit = '[Unit]\nDescription=Owned recovery proof Core\n[Service]\nType=simple\nExecStart=' + shlex.join(argv) + '\n'
        self.upload('units/xray.service', unit.encode())
        # Direct reuse of the existing scoped service-manager adapter. It
        # controls the real official Core; it never calls host systemd.
        helper = (REPO / 'tools/client-observation-proof/node_runtime.go').read_text()
        service_script = helper.split('const script = `', 1)[1].split('`', 1)[0]
        for name in ['systemctl', 'busctl']:
            self.upload('bin/' + name, service_script.encode(), 0o755)
        ssh_command = ('#!/usr/bin/python3\nimport os,json,subprocess,signal,time\n'
                       'os.environ["PATH"]=' + repr(self.remote + '/bin:/usr/local/sbin:/usr/local/bin:/usr/sbin:/usr/bin:/sbin:/bin') + '\n'
                       'os.environ["XUI_PUSH_SERVICE_ROOT"]=' + repr(self.remote + '/service') + '\n'
                       'os.environ["XUI_PUSH_API"]=' + repr(api) + '\n'
                       'command=os.environ["SSH_ORIGINAL_COMMAND"]\n'
                       'def record(event,code=None):\n with open(' + repr(self.remote + '/ssh-commands.jsonl') + ',"a") as f:f.write(json.dumps({"at_ns":time.time_ns(),"pid":os.getpid(),"event":event,"command":command,"exit":code})+"\\n")\n'
                       'record("start")\np=subprocess.Popen(command,shell=True,executable="/bin/sh",start_new_session=True)\n'
                       'def stop(sig,frame):\n try:os.killpg(p.pid,signal.SIGTERM)\n except ProcessLookupError:pass\n'
                       'signal.signal(signal.SIGTERM,stop)\nsignal.signal(signal.SIGHUP,stop)\n'
                       'code=p.wait()\n'
                       '# One real snapshot has completed; forward its unchanged output but hold only the SSH exit acknowledgement.\n'
                       'if command=="xnode snapshot --json" and code==0:\n'
                       ' try:os.unlink(' + repr(self.remote + '/hold-next-snapshot') + ');hold=True\n'
                       ' except FileNotFoundError:hold=False\n'
                       ' if hold:\n'
                       '  record("snapshot_result_ready",code)\n'
                       '  with open(' + repr(self.remote + '/snapshot-release.fifo') + ') as gate:gate.read(1)\n'
                       '  record("snapshot_result_released",code)\n'
                       'record("end",code)\nraise SystemExit(code)\n')
        self.upload('ssh-command', ssh_command.encode(), 0o755)
        ssh_config = ('Port ' + str(self.f['remote_ssh_port']) + '\nListenAddress 0.0.0.0\nHostKey ' + self.remote + '/host_key\n'
                      'PidFile ' + self.remote + '/sshd.pid\nAuthorizedKeysFile ' + self.remote + '/authorized_keys\n'
                      'PermitRootLogin yes\nPasswordAuthentication no\nPubkeyAuthentication yes\nUsePAM no\nStrictModes no\n'
                      'Subsystem sftp /usr/lib/openssh/sftp-server\nForceCommand ' + self.remote + '/ssh-command\n')
        self.upload('sshd_config', ssh_config.encode())
        start = ('#!/bin/sh\nset -eu\nmount --bind ' + self.remote + '/etc-xui /etc/xui\nmount --bind ' + self.remote + '/var /var/lib/xui\n'
                 'mount --bind ' + self.remote + '/units /etc/systemd/system\nexport PATH=' + shlex.quote(self.remote + '/bin:/usr/sbin:/usr/bin:/bin') + '\n'
                 'export XUI_PUSH_SERVICE_ROOT=' + self.remote + '/service\nexport XUI_PUSH_API=' + api + '\n'
                 'xnode init -node-id ' + self.node_id + ' -root ' + self.remote + '/init -state-db ' + self.remote + '/var/state.db -agent-binary ' + self.remote + '/bin/xnode-agent -dry-run -json >' + self.remote + '/init.json\n'
                 'systemctl start xray.service\nnohup xnode-agent >' + self.remote + '/agent.log 2>&1 </dev/null & echo $! >' + self.remote + '/agent.pid\n'
                 'nohup /usr/sbin/sshd -D -e -f ' + self.remote + '/sshd_config >' + self.remote + '/sshd.log 2>&1 </dev/null & echo $! >' + self.remote + '/sshd-launch.pid\n')
        self.upload('start-runtime', start.encode(), 0o755)
        self.remote_command(self.remote + '/start-runtime', 'start-isolated-runtime', namespace=True)
        self.node_running = True
        self.remote_command('for i in $(seq 1 100); do test ! -S ' + self.remote + '/agent.sock || exit 0; sleep .1; done; exit 1', 'agent-socket-ready', namespace=True)
        self.save('preparation-boundary.json', {'bootstrap_claim': False, 'service_management': 'isolated adapter controlling real official Core',
                                              'ssh': 'independent OpenSSH server', 'agent_config': 'canonical path only inside owned mount namespace'})

    def node_snapshot(self, name):
        raw = self.remote_command('PATH=' + self.remote + '/bin:/usr/bin:/bin ' + self.remote + '/bin/xnode snapshot --json', name, namespace=True)
        value = json.loads(raw)
        if not value.get('ok'):
            raise RuntimeError('real Node snapshot failed; original output retained')
        return value['data']

    def browser(self, mode):
        self.save('browser-input.json', {
            'node_host': self.node_host, 'node_id': getattr(self, 'node_id', None),
            'credential_id': getattr(self, 'credential_id', None),
            'ssh_key_file': str(self.out / 'node-ssh-key'), 'client_id': self.client_id,
            'client_uuid': self.client_uuid, 'hy2_auth': self.hy2_auth,
            'draft': getattr(self, 'draft', None), 'fixed_policy': getattr(self, 'fixed_policy', None),
            'cf_zone': self.cf_zone, 'cf_token': self.cf_token,
            'coordinated_restore': getattr(self, 'coordinated_restore', False),
        })
        # Chrome's Unix socket has a 108-byte path limit. This short /proc
        # alias resolves to this owned evidence directory; every temporary
        # byte still lives in assigned .local, without a global /tmp alias.
        directory = os.open(self.out, os.O_RDONLY | os.O_DIRECTORY)
        try:
            self.command(['node', str(REPO / 'tools/verification/controller-recovery.browser.mjs'),
                          '--input', str(self.input_path), '--oracle', str(self.oracle_path),
                          '--out', str(self.out), '--base', self.base, '--mode', mode,
                          '--module', str(pathlib.Path(self.args.playwright_module).resolve()),
                          '--chrome', self.args.chrome], 'browser-' + mode,
                         env={'TMPDIR': '/proc/' + str(os.getpid()) + '/fd/' + str(directory)})
        finally:
            os.close(directory)

    def prepare_center(self):
        anchor = dt.datetime.now(UTC) + dt.timedelta(seconds=self.f['first_reset_offset_seconds'])
        self.fixed_policy = {'kind': 'fixed', 'first_reset_at': anchor.isoformat().replace('+00:00', 'Z'),
                             'interval_seconds': int(self.f['fixed_interval_seconds'])}
        self.http('PATCH', '/api/v1/nodes/' + self.node_id + '/traffic-policy', 'prepare-node-A', value={
            'quota_bytes': int(self.f['quota_bytes']) * 10, 'node_usage_mode': 'sum_in_out'})
        route = socket.socket(socket.AF_INET, socket.SOCK_DGRAM)
        route.connect((self.node_host, self.f['remote_ssh_port']))
        self.traffic_host = route.getsockname()[0]
        route.close()
        class Marker(BaseHTTPRequestHandler):
            def do_GET(self):
                size = int(urllib.parse.parse_qs(urllib.parse.urlparse(self.path).query)['bytes'][0])
                self.send_response(200); self.send_header('Content-Length', str(size)); self.end_headers()
                self.wfile.write(b'T' * size)
            def log_message(self, *args):
                pass
        self.marker = ThreadingHTTPServer(('0.0.0.0', 0), Marker)
        self.marker_thread = threading.Thread(target=self.marker.serve_forever, daemon=True)
        self.marker_thread.start()
        self.marker_port = self.marker.server_port
        self.draft = {
            'core': {'core_type': 'xray', 'target_version': '26.7.28', 'api_address': '127.0.0.1:' + str(self.api_port)},
            'inbounds': [{'id': 'recovery-inbound', 'tag': self.f['inbound_tag'], 'protocol': 'vless', 'listen': '0.0.0.0',
                          'port': self.inbound_port, 'default_outbound_id': 'recovery-direct', 'protocol_config': {'decryption': 'none'},
                          'transport': {'Kind': 'raw', 'Raw': {}}, 'security': {'Kind': 'none'}}],
            'outbounds': [{'id': 'recovery-direct', 'tag': self.f['outbound_tag'], 'protocol': 'freedom', 'freedom': {'domain_strategy': 'UseIPv4'}}],
            'raw_patch': {'present': True, 'value': {'log': {'loglevel': 'warning'}, 'outbounds': [
                {'tag': self.f['outbound_tag'], 'protocol': 'freedom', 'settings': {'domainStrategy': 'UseIPv4', 'finalRules': [
                    {'action': 'allow', 'network': 'tcp', 'ip': [self.traffic_host + '/32']}]}}]}}}
        self.browser('configuration')
        self.witness_id = str(uuid.uuid4())
        self.http('POST', '/api/v1/clients', 'prepare-probe-witness', value={
            'id': self.witness_id, 'name': self.f['client_name'] + ' probe witness', 'email': self.witness_id + '@proof.test',
            'vless_uuid': str(uuid.uuid4()), 'hy2_auth': uuid.uuid4().hex, 'xray_user_stat_identity': self.witness_id + '@stats.test'})
        self.http('POST', '/api/v1/clients/' + self.witness_id + '/assign', 'prepare-probe-witness-binding', value={
            'node_id': self.node_id, 'inbound_ids': ['recovery-inbound'], 'enabled': True})
        self.http('PATCH', '/api/v1/clients/' + self.witness_id + '/traffic-policy', 'prepare-probe-witness-B', value={
            'quota_bytes': int(self.f['quota_bytes']) * 2, 'enabled': True, 'reset_policy': None})
        pushed = self.http('POST', '/api/v1/nodes/' + self.node_id + '/push', 'prepare-push', value={}, expected=202)
        result = self.task(pushed, 'push-result')
        if result['status'] != 'succeeded':
            raise AssertionError('normal Push failed; original result retained')
        # This exact target was checked closed locally. It is an intentionally
        # offline test Node, not a change to any existing managed Node.
        with socket.socket() as closed:
            if closed.connect_ex(('127.0.0.1', 1)) == 0:
                raise RuntimeError('explicit offline target is unexpectedly listening')
        offline = self.http('POST', '/api/v1/nodes', 'prepare-offline-node', value={
            'alias': self.f['node_alias'] + ' offline', 'host': '127.0.0.1', 'port': 1, 'credential': self.credential_id})
        self.offline_id = offline['ID']
        self.http('POST', '/api/v1/clients/' + self.client_id + '/assign', 'prepare-offline-binding', value={
            'node_id': self.offline_id, 'inbound_ids': [], 'enabled': False})
        self.save('materialized-input.json', {'input': self.f, 'node_id': self.node_id, 'offline_node_id': self.offline_id,
                                             'client_id': self.client_id, 'client_uuid': self.client_uuid, 'fixed_policy': self.fixed_policy,
                                             'marker_endpoint': [self.traffic_host, self.marker_port]})

    def traffic(self, size, name, allowed=True):
        # Adapted directly from tools/node-a-cycle-proof/node_runtime.go probe:
        # a real VLESS request to the official Core and controlled HTTP source.
        received = None
        error = None
        try:
            with socket.create_connection((self.node_host, self.inbound_port), 5) as connection:
                connection.settimeout(5)
                request = bytes([0]) + uuid.UUID(self.client_uuid).bytes + bytes([0, 1])
                request += struct.pack('!H', self.marker_port) + bytes([1]) + socket.inet_aton(self.traffic_host)
                request += ('GET /?bytes=' + str(size) + ' HTTP/1.1\r\nHost: proof\r\nConnection: close\r\n\r\n').encode()
                connection.sendall(request)
                stream = connection.makefile('rb', buffering=0)
                header = stream.read(2)
                if len(header) != 2:
                    raise RuntimeError('Core rejected the new VLESS connection')
                if header[1]:
                    stream.read(header[1])
                response = http.client.HTTPResponse(connection)
                response.begin()
                received = response.read()
                if response.status != 200 or received != b'T' * size:
                    raise RuntimeError('controlled marker bytes differ')
        except (OSError, RuntimeError, http.client.HTTPException) as cause:
            error = type(cause).__name__ + ': ' + str(cause)
        self.save(name + '.json', {'requested_bytes': size, 'received_bytes': None if received is None else len(received),
                                  'marker_sha256': None if received is None else hashlib.sha256(received).hexdigest(), 'error': error})
        if (error is None) != allowed:
            raise AssertionError(name + ': actual new connection did not match the external policy oracle')

    def ledger(self, db_path=None):
        with sqlite3.connect(db_path or self.database) as db:
            return {'usage': db.execute('SELECT lifetime_uplink,lifetime_downlink,cycle_uplink,cycle_downlink FROM client_traffic_usage WHERE client_id=?', (self.client_id,)).fetchone(),
                    'watermarks': db.execute('SELECT node_id,uplink_high_watermark,downlink_high_watermark,source,source_updated_at,received_at FROM client_contribution_watermarks WHERE client_id=? ORDER BY node_id', (self.client_id,)).fetchall(),
                    'history': db.execute('SELECT * FROM client_contribution_history WHERE client_id=? ORDER BY event_id', (self.client_id,)).fetchall()}

    def pending_snapshot(self):
        code = ('import json;rows=[json.loads(x) for x in open(' + repr(self.remote + '/ssh-commands.jsonl') + ')];'
                'ended={x["pid"] for x in rows if x["event"]=="end"};'
                'print(json.dumps([x for x in rows if x["event"]=="snapshot_result_ready" and x["pid"] not in ended]))')
        return json.loads(self.remote_command('python3 -c ' + shlex.quote(code), 'pending-production-snapshot', namespace=True))

    def hold_next_snapshot(self):
        # The normal scheduled C22 command runs the actual xnode/Agent and
        # forwards its bytes. Only its SSH exit acknowledgement waits on this
        # one-use external input. No F11/storage has run for that observation.
        self.remote_command('mkfifo ' + self.remote + '/snapshot-release.fifo\ntouch ' + self.remote + '/hold-next-snapshot',
                            'prepare-one-snapshot-exit-input', namespace=True)
        self.snapshot_fifo = True
        held = wait_for(self.pending_snapshot, 35, 'actual scheduled snapshot completed with SSH caller still pending')
        self.save('actual-pending-c22-before-preparation.json', {'at': stamp(), 'commands': held,
                                                               'boundary': 'original Node bytes/exit0; only SSH exit acknowledgement held by external FIFO'})

    def release_snapshot(self, name):
        # Atomic unlink distinguishes an unconsumed input from an actual
        # pending acknowledgement, including cleanup before C22 has run.
        code = ('import os\ntry:os.unlink(' + repr(self.remote + '/hold-next-snapshot') + ')\n'
                'except FileNotFoundError:\n'
                ' with open(' + repr(self.remote + '/snapshot-release.fifo') + ',"w") as gate:gate.write("release")\n')
        self.remote_command('timeout 2 python3 -c ' + shlex.quote(code), name, namespace=True)
        self.snapshot_fifo = False

    def start_active_holders(self):
        # The endpoint is a real deliberately silent TCP peer in the owned
        # Node namespace. The official short-lived Core must actually start,
        # connect, and be collected; no probe executor is replaced.
        silent = ('#!/usr/bin/python3\nimport socket,threading,time,json\n'
                  's=socket.socket();s.setsockopt(socket.SOL_SOCKET,socket.SO_REUSEADDR,1);s.bind(("0.0.0.0",' + str(self.f['remote_port_range'][2]) + '));s.listen()\n'
                  'def handle(c):\n'
                  ' with open(' + repr(self.remote + '/silent-peer.jsonl') + ',"a") as f:f.write(json.dumps({"accepted_at_ns":time.time_ns()})+"\\n")\n'
                  ' try:\n  while c.recv(4096):pass\n'
                  ' finally:\n  c.close()\n  with open(' + repr(self.remote + '/silent-peer.jsonl') + ',"a") as f:f.write(json.dumps({"closed_at_ns":time.time_ns()})+"\\n")\n'
                  'while True:\n c,_=s.accept();threading.Thread(target=handle,args=(c,),daemon=True).start()\n')
        self.upload('silent-peer', silent.encode(), 0o755)
        self.remote_command('nohup ' + self.remote + '/silent-peer >' + self.remote + '/silent-peer.log 2>&1 </dev/null & echo $! >' + self.remote + '/silent-peer.pid', 'start-owned-probe-peer', namespace=True)
        # A future B plan is still a writer: resetDue locks its policy before
        # checking its due time. Explicit normal post-backup edits leave no
        # active plans here. C22 is pending before its storage stage, and no
        # accepted unfinished Task exists. Do the single selection write now.
        with sqlite3.connect(self.database) as db:
            plans = db.execute('SELECT client_id,reset_policy FROM client_quota_policies WHERE reset_policy IS NOT NULL').fetchall()
            unfinished = db.execute("SELECT id,kind,status FROM tasks WHERE status IN ('queued','running')").fetchall()
            probes = db.execute('SELECT node_id,inbound_id,attempt_at FROM node_proxy_probes').fetchall()
        pending = self.pending_snapshot()
        self.save('probe-selection-preparation-boundary.json', {'at': stamp(), 'active_fixed_plans': plans,
                                                              'unfinished_tasks': unfinished, 'existing_probes': probes, 'pending_c22': pending})
        if plans or unfinished or probes or len(pending) != 1:
            raise AssertionError('single probe selection write lacks its observed preparation boundary')
        self.http('PUT', '/api/v1/nodes/' + self.node_id + '/probe-selections', 'active-probe-selection', value={'selections': [{
            'node_id': self.node_id, 'inbound_id': 'recovery-inbound', 'client_id': self.witness_id,
            'advertised': {'host': self.node_host, 'port': self.f['remote_port_range'][2]}, 'tls': {'server_name': ''}}]})
        def official_children():
            rows = []
            for proc in pathlib.Path('/proc').glob('[0-9]*/cmdline'):
                try:
                    argv = proc.read_bytes().split(b'\0')
                    if argv[0] == str(pathlib.Path(self.args.core).resolve()).encode() and b'run' in argv and any(str(self.out).encode() in v for v in argv):
                        rows.append({'pid': int(proc.parent.name), 'argv': [x.decode() for x in argv if x]})
                except (OSError, IndexError):
                    pass
            return rows or False
        self.old_proxy_children = wait_for(official_children, 8, 'actual official proxy client process')
        self.remote_command('mkfifo ' + self.remote + '/active-task.fifo', 'prepare-long-task-input', namespace=True)
        self.active_fifo = True
        self.long_task = self.http('POST', '/api/v1/nodes/' + self.node_id + '/commands', 'active-long-task-admission', value={
            'command': 'printf running > ' + self.remote + '/active-task-started; read release < ' + self.remote + '/active-task.fifo; printf finished > ' + self.remote + '/active-task-finished'}, expected=202)
        wait_for(lambda: self.http('GET', '/api/v1/tasks/' + self.long_task['id'], 'active-long-task')['status'] == 'running', 10, 'actual long Task running')
        self.sse_first, self.sse_ended = threading.Event(), threading.Event()
        def stream():
            try:
                with urllib.request.urlopen(self.base + '/api/v1/tasks/' + self.long_task['id'] + '/events?after=0', timeout=90) as response, open(self.out / 'active-sse.original', 'wb') as output:
                    self.save('active-sse-open.json', {'at': stamp(), 'http_status': response.status, 'headers': dict(response.headers)})
                    while True:
                        line = response.readline()
                        if not line:
                            break
                        output.write(line); output.flush()
                        if line.startswith(b'event: task'):
                            self.sse_first.set()
                self.save('active-sse-end.json', {'at': stamp(), 'normal_eof': True})
            finally:
                self.sse_ended.set()
        self.sse_thread = threading.Thread(target=stream, daemon=True)
        self.sse_thread.start()
        if not self.sse_first.wait(10):
            raise RuntimeError('real SSE did not deliver the running original Task')
        # Only after the real proxy and long Task are established, enable one
        # actual due B plan. Wait for its complete original sync receipt, not
        # just the earlier reset commit; no write is retried.
        due = dt.datetime.now(UTC) + dt.timedelta(seconds=1.5)
        self.http('PATCH', '/api/v1/clients/' + self.witness_id + '/traffic-policy', 'actual-due-B-plan', value={
            'reset_policy': {'kind': 'fixed', 'first_reset_at': due.isoformat().replace('+00:00', 'Z'), 'interval_seconds': 86400}})
        def finished_cycle():
            with sqlite3.connect(self.database) as db:
                row = db.execute('SELECT * FROM client_cycle_state WHERE client_id=?', (self.witness_id,)).fetchone()
            if row and row[5]:
                receipt = json.loads(row[5])
                if receipt.get('sync_recorded_at') and receipt.get('sync_error') is None and row[6] is None:
                    return row
            return False
        cycle = wait_for(finished_cycle, 10, 'actual original due B loop reset and final sync receipt')
        self.manual_probe = self.http('POST', '/api/v1/nodes/' + self.node_id + '/probe', 'active-manual-probe-admission', data=b'', expected=202)
        probe = self.http('GET', '/api/v1/tasks/' + self.manual_probe['id'], 'active-manual-probe')
        if probe['status'] != 'queued':
            raise AssertionError('original ordered Dispatcher did not retain the probe behind the actual long Task')
        poll = self.pending_snapshot()
        live_proxy = official_children() or []
        long_task = self.http('GET', '/api/v1/tasks/' + self.long_task['id'], 'active-long-task-at-admission')
        if (len(poll) != 1 or not {p['pid'] for p in self.old_proxy_children}.issubset({p['pid'] for p in live_proxy})
                or self.sse_ended.is_set() or long_task['status'] != 'running'):
            raise AssertionError('actual old C22/proxy/SSE/Task did not remain active at restore admission')
        self.save('active-holders-at-admission.json', {'at': stamp(), 'c22_snapshot': poll, 'long_task': long_task,
                                                    'sse_received_actual_task': self.sse_first.is_set(), 'sse_ended': self.sse_ended.is_set(),
                                                    'original_due_B_state': cycle, 'official_proxy_children': self.old_proxy_children, 'manual_probe': self.manual_probe})

    def release_long_task_after_observing_drain_wait(self):
        # The original SSH primitive waits for the actual command exit. Prove
        # the DB-owning root has not bypassed it, then supply the real command's
        # external input. This is not a replacement session/Task implementation.
        log = self.out / 'controller-initial.stderr'
        wait_for(lambda: self.sse_ended.is_set() and 'APP_SHUTDOWN component=http' in log.read_text(), 10, 'old HTTP/SSE stops with real C22 and long Task still pending')
        text = log.read_text()
        if 'CONTROLLER_RECOVERY_DB_CLOSED' in text:
            raise AssertionError('root closed DB while original long Task was still in flight')
        with sqlite3.connect(self.database) as db:
            row = db.execute('SELECT id,status,payload FROM tasks WHERE id=?', (self.long_task['id'],)).fetchone()
            name = db.execute('SELECT name FROM clients WHERE id=?', (self.client_id,)).fetchone()[0]
        if row[1] != 'running' or name != self.f['client_after']:
            raise AssertionError('old DB/Task did not remain owned through drain wait')
        self.save('actual-drain-wait-before-long-task-exit.json', {'at': stamp(), 'actual_old_task': row,
                                                               'center_literal_still_post_backup': name, 'db_not_closed': True,
                                                               'log_prefix': text})
        self.release_snapshot('finish-real-c22-exit-during-drain')
        wait_for(lambda: 'CONTROLLER_HOLDER_DRAINED holder=node_polling' in log.read_text()
                 and 'CONTROLLER_HOLDER_DRAINED holder=client_cycles' in log.read_text(), 10, 'original C22 and B owners finish before releasing the long Task')
        if 'CONTROLLER_RECOVERY_DB_CLOSED' in log.read_text():
            raise AssertionError('root bypassed the original long Task after C22 completed')
        with sqlite3.connect(self.database) as db:
            after_poll = db.execute('SELECT id,status,payload FROM tasks WHERE id=?', (self.long_task['id'],)).fetchone()
        if after_poll[1] != 'running':
            raise AssertionError('original long Task ended before receiving its external input')
        self.save('actual-drain-wait-after-c22-before-long-task-exit.json', {'at': stamp(), 'actual_old_task': after_poll,
                                                                        'log_prefix': log.read_text(), 'db_not_closed': True})
        self.remote_command('printf release > ' + self.remote + '/active-task.fifo', 'finish-real-long-task-during-drain', namespace=True)
        self.active_fifo = False

    def verify_drained_holders(self, result):
        if not self.sse_ended.wait(10):
            raise AssertionError('old SSE did not end')
        self.sse_thread.join(timeout=1)
        for child in self.old_proxy_children:
            if pathlib.Path('/proc/' + str(child['pid'])).exists():
                raise AssertionError('old official proxy client was not collected')
        snapshot = self.out / result['payload']['retained_copy']
        with sqlite3.connect(snapshot) as db:
            tasks = {row[0]: row for row in db.execute('SELECT id,status,phase,payload FROM tasks WHERE id IN (?,?)', (self.long_task['id'], self.manual_probe['id']))}
        if len(tasks) != 2 or any(row[1] not in ('success', 'failed') for row in tasks.values()):
            raise AssertionError('old accepted Task/probe terminal persistence did not finish before retained backup')
        text = (self.out / 'controller-initial.stderr').read_text()
        before_switch = text[:text.index('CONTROLLER_RECOVERY_DB_CLOSED')]
        for holder in ['http_sse', 'node_polling', 'client_cycles', 'tasks', 'proxy_probe', 'ssh']:
            if 'holder=' + holder not in before_switch:
                raise AssertionError('actual holder completion was not observed before DB close: ' + holder)
        first_round = text.index('CONTROLLER_RECOVERY_CONTRIBUTION_ROUND_DONE')
        if text.index('CONTROLLER_RECOVERY_ELIGIBILITY') < first_round:
            raise AssertionError('first F12 preceded the full contribution round')
        self.save('actual-holder-drain.json', {'old_tasks_from_retained_online_backup': tasks,
                                             'old_proxy_child_pids_gone': [c['pid'] for c in self.old_proxy_children],
                                             'sse_original': 'active-sse.original', 'log': 'controller-initial.stderr',
                                             'all_holder_completion_before_db_close': True, 'full_contribution_round_before_first_F12': True})

    def exercise_root(self):
        self.traffic(16384, 'before-backup-real-traffic')
        # Node was created after the Controller's initial empty list. Wait for
        # its actual default 30-second polling, not a replacement scheduler.
        def booked():
            value = self.ledger()
            return value if value['usage'] and value['usage'][1] >= 16384 else False
        wait_for(booked, 45, 'normal default polling books real Core traffic')
        self.remote_command('mkfifo ' + self.remote + '/old-task.fifo', 'prepare-old-task-input', namespace=True)
        old_command = 'printf ' + shlex.quote(self.f['scenario'] + ':before\n') + ' >> ' + self.remote + '/old-task-marker; read token < ' + self.remote + '/old-task.fifo; printf ' + shlex.quote(self.f['scenario'] + ':after\n') + ' >> ' + self.remote + '/old-task-marker'
        old_task = self.http('POST', '/api/v1/nodes/' + self.node_id + '/commands', 'old-task-admission', value={'command': old_command}, expected=202)
        wait_for(lambda: self.http('GET', '/api/v1/tasks/' + old_task['id'], 'old-task-running')['status'] == 'running', 10, 'actual old Task running')
        self.browser('export')
        package = self.out / 'original-download.tar.gz'
        package.chmod(0o600)
        with tarfile.open(package, 'r:gz') as tar:
            exported = self.out / 'exported-controller.db'
            exported.write_bytes(tar.extractfile('controller.db').read()); exported.chmod(0o600)
            self.save('exported-manifest.json', json.load(tar.extractfile('manifest.json')))
        original_ledger = self.ledger(exported)
        self.save('exported-ledger.json', original_ledger)
        self.remote_command('printf release > ' + self.remote + '/old-task.fifo', 'finish-original-old-task', namespace=True)
        if self.task(old_task, 'old-task-after-original-execution')['status'] != 'succeeded':
            raise AssertionError('old Task original execution failed')
        old_marker = self.remote_command('cat ' + self.remote + '/old-task-marker', 'old-task-marker-before', namespace=True)
        # A real post-backup Push creates a distinct current Node revision.
        # Restoring the center must leave this current Node configuration.
        self.draft['raw_patch']['value']['log']['access'] = self.remote + '/post-backup-access.log'
        self.http('PATCH', '/api/v1/nodes/' + self.node_id + '/draft', 'post-backup-draft', value=self.draft)
        post_push = self.http('POST', '/api/v1/nodes/' + self.node_id + '/push', 'post-backup-push', value={}, expected=202)
        if self.task(post_push, 'post-backup-push-result')['status'] != 'succeeded':
            raise AssertionError('post-backup configuration preparation failed')
        self.traffic(24576, 'post-backup-real-traffic')
        self.browser('mutate')
        reset = json.loads((self.out / 'browser-manual-reset-admission.json').read_text())
        reset_result = self.task(reset, 'post-backup-manual-reset-result')
        if reset_result['payload']['reset_committed'] is not True:
            raise AssertionError('manual reset did not really commit')
        self.browser('disable')
        self.traffic(1024, 'post-backup-denied-new-connection', allowed=False)
        time.sleep(1.2)
        self.hold_next_snapshot()
        self.http('PATCH', '/api/v1/credentials/' + self.credential_id, 'post-backup-credential-name', value={'name': self.f['credential_after']})
        self.http('PATCH', '/api/v1/nodes/' + self.node_id, 'post-backup-node-alias', value={'alias': self.f['node_after']})
        current_node = self.node_snapshot('node-current-before-restore')
        traffic = current_node['traffic']
        if traffic['error'] is not None:
            raise AssertionError('actual Node traffic is unavailable')
        client_counter = next(c for c in traffic['value']['clients'] if c['scope_id'] == self.client_id)
        current_config = self.remote_command('sha256sum ' + self.remote + '/var/active.json', 'node-config-before-restore', namespace=True)
        self.browser('preview')
        self.db_snapshot('center-before-restore')
        self.coordinated_restore = True
        with concurrent.futures.ThreadPoolExecutor(max_workers=1) as pool:
            browser_restore = pool.submit(self.browser, 'restore')
            wait_for(lambda: (self.out / 'browser-restore-ready.json').exists() or browser_restore.done(), 30, 'browser confirmation ready')
            if browser_restore.done():
                browser_restore.result()
                raise AssertionError('browser restore ended before explicit confirmation coordination')
            self.start_active_holders()
            self.save('browser-restore-release.json', {'at': stamp(), 'reason': 'actual old holders observed; now click the explicit normal confirmation'})
            self.release_long_task_after_observing_drain_wait()
            browser_restore.result(timeout=120)
        accepted = json.loads((self.out / 'restore-admission.json').read_text())['data']
        result = self.task(accepted, 'restore-result')
        if len(result) != 9 or result['id'] != accepted['id'] or result['created_at'] != accepted['created_at']:
            raise AssertionError('original nine-field Task receipt changed across replacement')
        value = result['payload']
        self.verify_drained_holders(result)
        if value['database_installed'] is not True or value['outcome'] != 'partial' or result['status'] != 'failed':
            raise AssertionError('offline reconciliation was not reported separately as partial')
        nodes = {row['node_id']: row for row in value['reconciliation']['nodes']}
        if nodes[self.node_id]['outcome'] != 'complete' or nodes[self.offline_id]['outcome'] != 'unknown':
            raise AssertionError('real online/offline catch-up facts differ')
        watermark = next(row for row in original_ledger['watermarks'] if row[0] == self.node_id)
        delta = [max(client_counter['uplink_total'] - watermark[1], 0), max(client_counter['downlink_total'] - watermark[2], 0)]
        expected_usage = [original_ledger['usage'][0] + delta[0], original_ledger['usage'][1] + delta[1],
                          original_ledger['usage'][2] + delta[0], original_ledger['usage'][3] + delta[1]]
        actual = self.ledger()
        if list(actual['usage']) != expected_usage or delta[0] + delta[1] <= 0:
            raise AssertionError('actual directional max-watermark ledger oracle failed')
        self.save('directional-oracle-observed.json', {'exported_ledger': original_ledger, 'actual_post_backup_node': client_counter,
                                                     'positive_delta': delta, 'expected_usage': expected_usage, 'actual': actual})
        restored = self.http('GET', '/api/v1/clients/' + self.client_id, 'restored-client')
        if restored['name'] != self.oracle['expected_restored_literals']['client_name']:
            raise AssertionError('external restored Client literal differs')
        if self.remote_command('cat ' + self.remote + '/old-task-marker', 'old-task-marker-after', namespace=True) != old_marker:
            raise AssertionError('old Task side effect replayed')
        old_restored = self.http('GET', '/api/v1/tasks/' + old_task['id'], 'restored-old-task')
        if old_restored['status'] != 'failed' or old_restored['payload']['outcome'] != 'unknown':
            raise AssertionError('old unfinished Task was not classified unknown without replay')
        if self.remote_command('sha256sum ' + self.remote + '/var/active.json', 'node-config-after-restore', namespace=True) != current_config:
            raise AssertionError('Controller recovery rolled back current Node configuration')
        # A normal duplicate poll must leave the ledger/watermark/history exact.
        duplicate = self.http('POST', '/api/v1/nodes/' + self.node_id + '/probe', 'duplicate-poll-admission', data=b'', expected=202)
        self.task(duplicate, 'duplicate-poll-result')
        after_duplicate = self.ledger()
        self.save('duplicate-ledger.json', {'before': actual, 'after': after_duplicate})
        if after_duplicate != actual:
            raise AssertionError('duplicate actual snapshot rebooked contributions')
        self.traffic(2048, 'restored-allow-new-connection')
        time.sleep(1.2)
        after_node = self.node_snapshot('node-current-after-restore')['traffic']
        if after_node['error'] is not None:
            raise AssertionError('post-recovery real Node counters unavailable')
        counter_after = next(c for c in after_node['value']['clients'] if c['scope_id'] == self.client_id)
        if after_node['value']['source'] != traffic['value']['source'] or any(counter_after[k] < client_counter[k] for k in ['uplink_total', 'downlink_total']):
            raise AssertionError('Node cumulative counters or original source rolled back')
        if any(after_node['value']['node'][k] < traffic['value']['node'][k] for k in ['inbound_total', 'outbound_total', 'cycle_usage']):
            raise AssertionError('Node A/current counters rolled back')
        self.save('node-counter-preservation.json', {'before': traffic['value'], 'after': after_node['value'],
                                                   'same_source': True, 'client_and_node_cumulative_non_decreasing': True,
                                                   'current_node_config_sha256_originals': ['node-config-before-restore.stdout', 'node-config-after-restore.stdout']})
        self.browser('inspect')
        self.db_snapshot('center-after-restore')
        self.save('first-real-root-checkpoint.json', {'task_id': result['id'], 'accepted_created_at': accepted['created_at'],
                                                   'normal_executable_sha256': sha(self.binary), 'package_sha256': sha(package),
                                                   'actual_outcome': value['outcome'], 'online_and_offline': nodes,
                                                   'same_task_receipt': True, 'first_contribution_round_before_sync': value['reconciliation']['contribution_round_finished_at'],
                                                   'proof_scope': 'real normal executable/embedded SPA, original Task/Node/ledger, active holder collection; deployment/failure observations have separate originals'})

    def exercise_preflight(self):
        package = self.out / 'original-download.tar.gz'
        bad = self.out / 'corrupt-original-input.tar.gz'
        bad.write_bytes(b'actual invalid controller package\n'); bad.chmod(0o600)
        self.db_snapshot('bad-package-before')
        self.upload_package(bad, 'bad-package-preview-refused', preview=True, expected=400)
        self.db_snapshot('bad-package-after')
        with sqlite3.connect(self.out / 'bad-package-before.db') as before, sqlite3.connect(self.database) as after:
            for table in ['clients', 'ssh_credentials', 'dns_providers', 'tasks']:
                if before.execute('SELECT * FROM ' + table).fetchall() != after.execute('SELECT * FROM ' + table).fetchall():
                    raise AssertionError('bad package changed central state or Tasks')
        original_db, original_base = self.database, self.base
        target = self.out / 'wrong-key-target'
        target.mkdir(mode=0o700)
        self.database = target / 'controller.db'
        self.base = 'http://127.0.0.1:' + str(self.f['second_instance_port'])
        process = None
        try:
            process = self.start_controller('wrong-key-target', key=pathlib.Path(self.f['wrong_codec_key_file']), port=self.f['second_instance_port'])
            before = self.db_snapshot('wrong-key-before')
            self.upload_package(package, 'wrong-key-preview-refused', preview=True, expected=400)
            after = self.db_snapshot('wrong-key-after')
            with sqlite3.connect(before) as first, sqlite3.connect(after) as second:
                names = [r[0] for r in first.execute("SELECT name FROM sqlite_schema WHERE type='table' AND name NOT LIKE 'sqlite_%'")]
                for name in names:
                    if first.execute('SELECT * FROM "' + name + '"').fetchall() != second.execute('SELECT * FROM "' + name + '"').fetchall():
                        raise AssertionError('wrong key preflight changed target DB')
            with urllib.request.urlopen(self.base + '/system', timeout=3) as response:
                if response.status != 200:
                    raise AssertionError('wrong key preflight damaged current service')
            self.save('preflight-rejection.json', {'package_sha256': sha(package), 'wrong_key_http': 400, 'corrupt_package_http': 400,
                                                 'wrong_key_target_all_tables_unchanged': True, 'corrupt_package_center_and_tasks_unchanged': True,
                                                 'real_service_still_serving_embedded_spa': True})
        finally:
            if process and process.poll() is None:
                self.stop_controller(process, 'wrong-key-target-stopped')
            self.database, self.base = original_db, original_base

    def exercise_linux_and_reopen_failure(self):
        target = self.out / 'linux-target'
        target.mkdir(mode=0o700)
        cert, private = target / 'certificate.pem', target / 'private.pem'
        self.command(['openssl', 'req', '-x509', '-newkey', 'rsa:2048', '-nodes', '-days', '1',
                      '-keyout', str(private), '-out', str(cert), '-subj', '/CN=controller-recovery.test',
                      '-addext', 'subjectAltName=IP:127.0.0.1,IP:10.1.2.3'], 'prepare-explicit-test-TLS')
        private.chmod(0o600)
        original_db, original_base = self.database, self.base
        self.database = target / 'controller.db'
        port = self.f['second_instance_port']
        self.base = 'http://127.0.0.1:' + str(port)
        config = target / 'controller.json'
        value = {'database': {'path': str(self.database), 'busy_timeout': '5s'},
                 'http': {'enabled': True, 'bind_address': '127.0.0.1', 'port': port},
                 'https': {'enabled': True, 'bind_address': '127.0.0.1', 'port': port + 1, 'certificate_file': str(cert), 'private_key_file': str(private)},
                 'secret_codec': {'key_file': str(self.key)}}
        config.write_text(json.dumps(value, indent=2) + '\n'); config.chmod(0o600)
        process, blocker = None, None
        try:
            process = self.start_controller('controller-linux-target', port=port, config=config)
            prepared_id = str(uuid.uuid4())
            self.http('POST', '/api/v1/clients', 'linux-prepared-center', value={
                'id': prepared_id, 'name': self.f['controller_name'] + ' prepared target', 'email': 'target@proof.test',
                'vless_uuid': str(uuid.uuid4()), 'hy2_auth': uuid.uuid4().hex, 'xray_user_stat_identity': 'prepared-target-' + uuid.uuid4().hex})
            self.http('PATCH', '/api/v1/clients/' + prepared_id + '/traffic-policy', 'linux-prepared-center-B', value={
                'quota_bytes': int(self.f['quota_bytes']), 'enabled': True})
            # Preserve a second real original download from the prepared
            # all-online target (zero managed Nodes, one policy-ready Client).
            # Use this single fault case so reconciliation actually persists
            # complete before the subsequent listener failure corrects it.
            fault_package = target / 'prepared-original-download.tar.gz'
            request = urllib.request.Request(self.base + '/api/v1/backup/controller', data=b'', method='POST')
            with urllib.request.urlopen(request, timeout=20) as response:
                raw = response.read(); fault_package.write_bytes(raw); fault_package.chmod(0o600)
                self.save('reopen-failure-package-original.json', {'status': response.status, 'headers': dict(response.headers),
                                                                'path': str(fault_package), 'sha256': sha(fault_package),
                                                                'source': 'actual normal prepared-target download, complete reconciliation expected'})
            package = self.out / 'original-download.tar.gz'
            preview = self.upload_package(package, 'linux-original-key-preview', preview=True)
            if preview['target_config']['database_path'] != str(self.database) or preview['target_config']['https_certificate_file'] != str(cert):
                raise AssertionError('target explicit config/TLS were replaced by package source paths')
            admitted = self.upload_package(package, 'linux-restore-admission', expected=202)
            terminal = self.task(admitted, 'linux-original-task-result')
            if terminal['created_at'] != admitted['created_at'] or len(terminal) != 9:
                raise AssertionError('Linux new-instance original Task receipt changed')
            live = next(r for r in terminal['payload']['reconciliation']['nodes'] if r['node_id'] == self.node_id)
            if live['outcome'] != 'complete':
                raise AssertionError('original encrypted SSH credential was not consumed by actual new Linux root')
            context = ssl.create_default_context(cafile=str(cert))
            with urllib.request.urlopen('https://127.0.0.1:' + str(port + 1) + '/system', context=context, timeout=5) as response:
                raw = response.read()
                (self.out / 'linux-explicit-CA-system.html').write_bytes(raw)
                self.save('linux-explicit-CA-HTTPS.json', {'status': response.status, 'pem_sha256': sha(cert), 'html_sha256': hashlib.sha256(raw).hexdigest(), 'trust_scope': 'explicit own test PEM; no public CA claim'})
            self.db_snapshot('linux-new-instance-restored')
            # A public, real listener conflict after old HTTP drains but before
            # the new generation starts. No private open hook or replacement
            # executable participates. Actual root/Task/local result are read.
            blocker = socket.socket()
            blocker.setsockopt(socket.SOL_SOCKET, socket.SO_REUSEADDR, 1)
            bound, abort = threading.Event(), threading.Event()
            failure = []
            def reserve_released_listener():
                deadline = time.monotonic() + 20
                while not abort.is_set() and time.monotonic() < deadline:
                    try:
                        blocker.bind(('127.0.0.1', port)); blocker.listen(); bound.set(); return
                    except OSError:
                        time.sleep(.002)
                failure.append('old listener did not release in time')
            watcher = threading.Thread(target=reserve_released_listener)
            watcher.start()
            accepted = self.upload_package(fault_package, 'real-reopen-failure-admission', expected=202)
            if not bound.wait(20):
                raise AssertionError('real listener fault did not materialize')
            code = process.wait(timeout=30)
            watcher.join(timeout=1)
            if failure or code != 1:
                raise AssertionError('normal root did not report actual service reopening failure')
            with sqlite3.connect(self.database) as db:
                row = db.execute('SELECT id,status,phase,payload,created_at FROM tasks WHERE id=?', (accepted['id'],)).fetchone()
            result = json.loads(row[3])
            complete_fact = 'CONTROLLER_RECOVERY_RECONCILED task_id=' + accepted['id'] + ' outcome=complete'
            if complete_fact not in (self.out / 'controller-linux-target.stderr').read_text():
                raise AssertionError('listener fault did not exercise the actual complete-then-start path')
            if row[1] != 'failed' or result['outcome'] != 'unknown' or result['error_code'] != 'controller.restore_service_start_failed' or result['database_installed'] is not True:
                raise AssertionError('listener failure left an unsupported complete result')
            retained = target / result['retained_copy']
            local = retained.parent.parent / 'restore-result.json'
            local_result = json.loads(local.read_text())
            if not retained.is_file() or 'address already in use' not in local_result['cause']:
                raise AssertionError('real listener cause or original online backup was not retained')
            self.save('real-root-service-reopen-failure.json', {'normal_process_exit': code, 'same_task_id': row[0], 'original_created_at': accepted['created_at'],
                                                             'db_row': row, 'retained_online_backup': str(retained), 'retained_sha256': sha(retained),
                                                             'local_unavailable_result': local_result,
                                                             'actual_complete_before_new_listener_start': complete_fact,
                                                             'original_fault_package_sha256': sha(fault_package),
                                                             'boundary': 'actual normal root listener reopening failure; SQLite WAL-dir provider failure is a separate test'})
            blocker.close(); blocker = None
            process = self.start_controller('controller-linux-after-failure', port=port, config=config)
            readback = self.http('GET', '/api/v1/tasks/' + accepted['id'], 'real-reopen-failure-original-task-readback')
            if readback['status'] != 'failed' or readback['payload']['outcome'] != 'unknown' or readback['created_at'] != accepted['created_at']:
                raise AssertionError('same failed original receipt was not readable on normal restart')
            self.save('linux-deployment-smoke.json', {'normal_executable': str(self.binary), 'normal_executable_sha256': sha(self.binary),
                                                    'explicit_target_config': str(config), 'original_key_file': str(self.key), 'original_package_sha256': sha(package),
                                                    'online_ssh_key_consumed_by_real_snapshot': live, 'same_Task_id': terminal['id'], 'tls': 'linux-explicit-CA-HTTPS.json'})
        finally:
            if blocker:
                blocker.close()
            if process and process.poll() is None:
                self.stop_controller(process, 'linux-target-stopped')
            self.database, self.base = original_db, original_base

    def exercise_docker(self):
        # Reuse only the exact pre-existing test daemon. Its wrapper fixes
        # socket/config/temp/cache under test; no default Docker invocation.
        profile_path = pathlib.Path(self.args.docker_profile)
        if profile_path.stat().st_mode & 0o077:
            raise ValueError('Docker administrative profile must be owner-restricted')
        profile = json.loads(profile_path.read_text())
        client = paramiko.SSHClient(); client.set_missing_host_key_policy(paramiko.AutoAddPolicy())
        client.connect(profile['host'], port=profile.get('ssh_port') or 22, username=profile['username'], password=profile['password'], look_for_keys=False, allow_agent=False, timeout=15)
        wrapper = '/volume2/docker/test/xui-controller-2032/docker-test'
        daemon_config = '/volume2/docker/test/xui-controller-2032/daemon.json'
        run = '/volume2/docker/test/xui-controller-recovery-2133/' + uuid.uuid4().hex[:12]
        # The authorized Synology host exposes the same shared folder through
        # SFTP's virtual root /docker (confirmed by stat), while SSH/Docker use
        # the canonical /volume2/docker path. Both resolve to the owned test dir.
        transfer_root = run.removeprefix('/volume2')
        name = 'xui-recovery-2133-' + uuid.uuid4().hex[:10]
        image = 'xui-controller:recovery-2133-' + uuid.uuid4().hex[:10]
        base_image = 'xui-controller:probe-2056'
        base_identity = 'sha256:c44b54d1a18e2a2f3e325f0e0dbf013e47c355d7adc6e8f79d5bee3ed60fab7b'
        port = self.f['second_instance_port'] + 2
        created = False
        mapped = False
        original_base = self.base
        def execute(command, label, check=True, timeout=120):
            stdin, stdout, stderr = client.exec_command("sudo -S -p '' -- /bin/sh -c " + shlex.quote(command), timeout=timeout)
            stdin.write(profile['password'] + '\n'); stdin.flush(); stdin.channel.shutdown_write()
            raw, error = stdout.read(), stderr.read(); code = stdout.channel.recv_exit_status()
            (self.out / ('docker-' + label + '.stdout')).write_bytes(raw)
            (self.out / ('docker-' + label + '.stderr')).write_bytes(error)
            self.record({'name': 'docker-' + label, 'exact_test_wrapper': wrapper, 'remote_command': command, 'exit': code})
            if check and code:
                raise RuntimeError('docker-' + label + ': exit ' + str(code) + '; original output retained')
            return raw
        def docker(arguments, label, **options):
            return execute(shlex.quote(wrapper) + ' ' + shlex.join(arguments), label, **options)
        try:
            config = json.loads(execute('cat ' + daemon_config, 'original-daemon-config'))
            if config['hosts'] != ['unix:///volume2/docker/test/xui-controller-2032/docker.sock'] or any(not config[key].startswith('/volume2/docker/test/') for key in ['data-root', 'exec-root']):
                raise AssertionError('test-only daemon preservation boundary is not satisfied')
            original_containers = docker(['ps', '-aq', '--no-trunc'], 'original-container-ids').decode().split()
            old_images = docker(['image', 'ls', '-q', '--no-trunc'], 'original-image-ids').decode().split()
            actual_base = docker(['image', 'inspect', '--format', '{{.Id}}', base_image], 'base-image-identity').decode().strip()
            if actual_base != base_identity:
                raise AssertionError('existing test runtime base identity changed')
            execute('test -z "$(ss -H -lnt | awk \'$4 ~ /:(' + str(port) + '|' + str(port + 1) + ')$/ {print}\')"', 'ports-free')
            owned_parent = '/volume2/docker/test/xui-controller-recovery-2133'
            execute('mkdir -p ' + shlex.join([run + '/context', run + '/data', run + '/secrets']) +
                    '\nchown 1000:100 ' + owned_parent + '\nchmod 700 ' + owned_parent +
                    '\nchown -R 1000:100 ' + shlex.quote(run) + '\nchmod 700 ' + shlex.join([run, run + '/data', run + '/secrets']), 'prepare-owned-directories')
            # The pre-existing daemon uses a private compatibility root with
            # only its original runtime mounted in. Add one temporary bind at
            # the new task path; the DB/key/data remain the host's new owned
            # directory. No original mount/config/process is changed.
            execute('nsenter -t 3830175 -m -p -- /bin/sh -c ' + shlex.quote('test ! -e ' + owned_parent), 'new-daemon-mountpoint-free')
            mapped = True
            # Clone the one owned directory before entering the private
            # mount namespace, then attach that detached mount. A pathname
            # bind would resolve against the compatibility root, not the host.
            # open_tree/move_mount are available on this host's observed 6.18.
            mapping = '''import os,ctypes,json
p=b'/volume2/docker/test/xui-controller-recovery-2133'
lib=ctypes.CDLL(None,use_errno=True);lib.syscall.restype=ctypes.c_long
source=os.stat(p)
tree=lib.syscall(428,-100,ctypes.c_char_p(p),1|os.O_CLOEXEC)
if tree<0:raise OSError(ctypes.get_errno(),'open_tree')
root=os.open('/proc/3830175/root',os.O_RDONLY|os.O_DIRECTORY)
namespace=os.open('/proc/3830175/ns/mnt',os.O_RDONLY)
if lib.setns(namespace,0x00020000):raise OSError(ctypes.get_errno(),'setns')
os.fchdir(root);os.chroot('.');os.chdir('/')
os.mkdir(p,0o700)
if lib.syscall(429,tree,ctypes.c_char_p(b''),-100,ctypes.c_char_p(p),4)<0:raise OSError(ctypes.get_errno(),'move_mount')
actual=os.stat(p);os.close(tree)
print(json.dumps({'source':[source.st_dev,source.st_ino],'target':[actual.st_dev,actual.st_ino]}))
'''
            observed = json.loads(execute('python3 -c ' + shlex.quote(mapping), 'map-only-owned-task-directory'))
            if observed['source'] != observed['target']:
                raise AssertionError('Docker private path does not identify the actual owned host directory')
            with client.open_sftp() as sftp:
                def put(local, relative, mode=0o600):
                    sftp.put(str(local), transfer_root + '/' + relative); sftp.chmod(transfer_root + '/' + relative, mode)
                put(self.binary, 'context/xpanel-controller', 0o755)
                put(self.key, 'secrets/controller-key.b64')
                put(self.out / 'linux-target/certificate.pem', 'secrets/certificate.pem')
                put(self.out / 'linux-target/private.pem', 'secrets/private.pem')
                config = {'database': {'path': '/var/lib/xui/controller.db', 'busy_timeout': '5s'},
                          'http': {'enabled': True, 'bind_address': '0.0.0.0', 'port': port},
                          'https': {'enabled': True, 'bind_address': '0.0.0.0', 'port': port + 1, 'certificate_file': '/run/secrets/certificate.pem', 'private_key_file': '/run/secrets/private.pem'},
                          'secret_codec': {'key_file': '/run/secrets/controller-key.b64'}}
                with sftp.file(transfer_root + '/secrets/controller.json', 'w') as target:
                    target.write(json.dumps(config, indent=2) + '\n')
                sftp.chmod(transfer_root + '/secrets/controller.json', 0o600)
                dockerfile = 'FROM ' + base_image + '\nCOPY xpanel-controller /usr/local/bin/xpanel-controller\n'
                with sftp.file(transfer_root + '/context/Dockerfile', 'w') as target:
                    target.write(dockerfile)
            self.save('docker-new-image-source.json', {'normal_executable': str(self.binary), 'sha256': sha(self.binary), 'base_image': base_image,
                                                      'base_image_id': actual_base, 'Dockerfile': dockerfile, 'context': run + '/context', 'SFTP_virtual_root': transfer_root,
                                                      'scope': 'minimal normal-runtime recovery smoke, reusing the existing official client/CA base; not a new full release rebuild'})
            docker(['build', '--pull=false', '--network=none', '-t', image, run + '/context'], 'build-own-image')
            docker(['image', 'inspect', image], 'own-image-inspect')
            docker(['run', '-d', '--name', name, '--network', 'host', '--security-opt', 'apparmor=unconfined',
                    '--mount', 'type=bind,source=' + run + '/data,target=/var/lib/xui',
                    '--mount', 'type=bind,source=' + run + '/secrets,target=/run/secrets,readonly', image, '-config', '/run/secrets/controller.json'], 'run-own-container')
            created = True
            self.base = 'http://' + profile['host'] + ':' + str(port)
            def serving():
                try:
                    with urllib.request.urlopen(self.base + '/system', timeout=1) as response:
                        return response.status == 200
                except OSError:
                    return False
            wait_for(serving, 25, 'normal Docker executable and embedded SPA')
            self.http('POST', '/api/v1/clients', 'docker-prepared-center', value={
                'id': str(uuid.uuid4()), 'name': self.f['controller_name'] + ' prepared Docker target', 'email': 'docker-target@proof.test',
                'vless_uuid': str(uuid.uuid4()), 'hy2_auth': uuid.uuid4().hex, 'xray_user_stat_identity': 'docker-target-' + uuid.uuid4().hex})
            package = self.out / 'original-download.tar.gz'
            preview = self.upload_package(package, 'docker-preview-original-package', preview=True)
            if preview['target_config']['database_path'] != '/var/lib/xui/controller.db' or preview['target_config']['https_certificate_file'] != '/run/secrets/certificate.pem':
                raise AssertionError('Docker target config/TLS were replaced by source package paths')
            admitted = self.upload_package(package, 'docker-restore-admission', expected=202)
            result = self.task(admitted, 'docker-restored-original-task')
            if result['created_at'] != admitted['created_at'] or len(result) != 9:
                raise AssertionError('Docker original Task receipt changed')
            live = next(r for r in result['payload']['reconciliation']['nodes'] if r['node_id'] == self.node_id)
            if live['outcome'] != 'complete':
                raise AssertionError('Docker did not consume original key with real external SSH/Node snapshot')
            context = ssl.create_default_context(cafile=str(self.out / 'linux-target/certificate.pem'))
            with urllib.request.urlopen('https://' + profile['host'] + ':' + str(port + 1) + '/system', context=context, timeout=5) as response:
                raw = response.read(); (self.out / 'docker-explicit-CA-system.html').write_bytes(raw)
                self.save('docker-explicit-CA-HTTPS.json', {'status': response.status, 'html_sha256': hashlib.sha256(raw).hexdigest(), 'trust_scope': 'explicit own test PEM with LAN IP SAN; no public CA claim'})
            docker(['exec', name, 'sha256sum', '/usr/local/bin/xpanel-controller', '/usr/local/lib/xui/xray'], 'actual-runtime-binary-hashes')
            self.save('docker-deployment-smoke.json', {'container_name': name, 'image': image, 'remote_directory': run,
                                                     'exact_test_socket': 'unix:///volume2/docker/test/xui-controller-2032/docker.sock',
                                                     'original_package_sha256': sha(package), 'normal_executable_sha256': sha(self.binary),
                                                     'original_key_file': str(self.key), 'same_original_task': result, 'live_external_node': live,
                                                     'TLS': 'docker-explicit-CA-HTTPS.json', 'network_scope': 'original restricted-host host network/AppArmor setting; normal executable, no public trust claim'})
        finally:
            self.base = original_base
            if created:
                docker(['logs', name], 'own-container-original-logs', check=False)
                docker(['stop', '-t', '30', name], 'stop-own-container')
                inspected = json.loads(docker(['inspect', name], 'stopped-own-container-inspect'))[0]
                if inspected['State']['Running'] or inspected['State']['Pid'] != 0 or inspected['State']['ExitCode'] != 0:
                    raise AssertionError('owned Docker Controller did not drain with exit0')
                local = self.out / 'docker-retained-data'; local.mkdir(mode=0o700)
                with client.open_sftp() as sftp:
                    # Recursively retain only this task's data directory,
                    # including retained old/failed DBs and original sidecars.
                    def retain(remote, destination):
                        destination.mkdir(mode=0o700, exist_ok=True)
                        for entry in sftp.listdir_attr(remote):
                            if stat.S_ISDIR(entry.st_mode):
                                retain(remote + '/' + entry.filename, destination / entry.filename)
                            elif stat.S_ISREG(entry.st_mode):
                                sftp.get(remote + '/' + entry.filename, str(destination / entry.filename)); (destination / entry.filename).chmod(0o600)
                    retain(transfer_root + '/data', local)
                docker(['rm', name], 'remove-own-stopped-container')
                current = docker(['ps', '-aq', '--no-trunc'], 'after-container-ids').decode().split()
                images = docker(['image', 'ls', '-q', '--no-trunc'], 'after-image-ids').decode().split()
                if not set(original_containers).issubset(current) or not set(old_images).issubset(images):
                    raise AssertionError('an original Docker container or image was removed')
                execute('test -S /volume2/docker/test/xui-controller-2032/docker.sock\nps -p 3830125,3830175 -o pid=,comm=', 'original-daemon-preserved')
                self.save('docker-resource-release.json', {'owned_container_stopped_and_removed': name, 'exit': inspected['State']['ExitCode'],
                                                         'original_container_ids_retained': original_containers, 'original_image_ids_retained': old_images,
                                                         'existing_daemon_preserved': True, 'raw_data_retained_local': str(local), 'raw_remote_inputs_and_data_retained': run})
            if mapped:
                release = 'if mountpoint -q /volume2/docker/test/xui-controller-recovery-2133; then umount /volume2/docker/test/xui-controller-recovery-2133; fi; rmdir /volume2/docker/test/xui-controller-recovery-2133'
                execute('nsenter -t 3830175 -m -p -- /bin/sh -ec ' + shlex.quote(release), 'release-only-owned-temporary-bind')
            client.close()

    def cleanup_node(self):
        if self.admin is None or self.keeper is None:
            return
        if self.node_running:
            self.remote_command('set -eu\nif test -f ' + self.remote + '/agent.pid; then kill -TERM $(cat ' + self.remote + '/agent.pid); fi\n'
                                'if test -f ' + self.remote + '/silent-peer.pid; then kill -TERM $(cat ' + self.remote + '/silent-peer.pid); fi\n'
                                'if test -f ' + self.remote + '/sshd-launch.pid; then kill -TERM $(cat ' + self.remote + '/sshd-launch.pid); fi\n'
                                'XUI_PUSH_SERVICE_ROOT=' + self.remote + '/service XUI_PUSH_API=127.0.0.1:' + str(self.api_port) + ' ' + self.remote + '/bin/systemctl stop xray.service\n',
                                'stop-owned-node', namespace=True, check=False)
            self.remote_command('for i in $(seq 1 100); do p=$(cat ' + self.remote + '/agent.pid); test ! -e /proc/$p/stat && exit 0; '
                                'test "$(awk \'{print $3}\' /proc/$p/stat)" = Z && exit 0; sleep .1; done; exit 1',
                                'owned-agent-finished', namespace=True)
        # OpenSSH sessions may have remote children after their transport has
        # closed. Collect only processes in the exact newly created mount
        # namespace; the original host Agent/Core cannot match this inode.
        collect = '''import os,signal,time,json
keeper=KEEPER
namespace=os.readlink('/proc/%d/ns/mnt'%keeper)
excluded={keeper}; current=os.getpid()
while current>1:
 excluded.add(current)
 try: current=int(open('/proc/%d/stat'%current).read().rsplit(')',1)[1].split()[1])
 except (OSError,ValueError,IndexError): break
def live():
 found=[]
 for name in os.listdir('/proc'):
  if not name.isdigit() or int(name) in excluded: continue
  try:
   if os.readlink('/proc/'+name+'/ns/mnt')==namespace and open('/proc/'+name+'/stat').read().rsplit(')',1)[1].split()[0]!='Z': found.append(int(name))
  except OSError: pass
 return found
before=live()
for pid in before:
 try: os.kill(pid,signal.SIGTERM)
 except ProcessLookupError: pass
deadline=time.monotonic()+5
while live() and time.monotonic()<deadline: time.sleep(.05)
remaining=live()
for pid in remaining:
 try: os.kill(pid,signal.SIGKILL)
 except ProcessLookupError: pass
deadline=time.monotonic()+5
while live() and time.monotonic()<deadline: time.sleep(.05)
after=live(); print(json.dumps({'namespace':namespace,'owned_before':before,'required_kill':remaining,'owned_after':after})); assert not after
'''.replace('KEEPER', str(self.keeper))
        self.remote_command('python3 -c ' + shlex.quote(collect), 'owned-namespace-children-finished', namespace=True)
        # Preserve all task-created source/DB/failed/successful raw material
        # before releasing the private memory filesystem. Binaries are already
        # identified and retained locally, so they are not duplicated here.
        archive = self.remote_command('tar --exclude=./bin --exclude=./init/usr -C ' + shlex.quote(self.remote) + ' -czf - .', 'node-archive-transfer', namespace=True)
        path = self.out / 'node-originals.tar.gz'
        path.write_bytes(archive); path.chmod(0o600)
        self.record({'name': 'node-originals-retained', 'bytes': len(archive), 'sha256': sha(path)})
        self.remote_command('kill -TERM ' + str(self.keeper), 'release-owned-mount-namespace')
        self.keeper = None
        self.node_running = False
        after = self.remote_command('ps -p 624668,626384 -o pid=,comm=\nsha256sum /etc/xui/agent/config.json\n'
                                    "ss -H -lntp | awk '$4 ~ /:(22243|3143[3-9])$/ {print}'", 'node-after')
        self.save('node-release.json', {'originals': str(path), 'originals_sha256': sha(path), 'old_services_and_config_observed': after.decode(),
                                        'owned_namespace_released': True})

    def close(self):
        errors = []
        if getattr(self, 'snapshot_fifo', False) and self.admin and self.keeper:
            try:
                self.release_snapshot('release-owned-c22-exit-on-cleanup')
            except Exception as error:
                errors.append(str(error))
        if getattr(self, 'active_fifo', False) and self.admin and self.keeper:
            self.remote_command('timeout 2 /bin/sh -c ' + shlex.quote('printf cleanup > ' + self.remote + '/active-task.fifo'), 'release-owned-long-task-on-cleanup', namespace=True, check=False)
            self.active_fifo = False
        for name, process, out, err in reversed(self.processes):
            if process.poll() is None:
                process.terminate()
            try:
                code = process.wait(timeout=20)
                self.record({'name': name + '-finished', 'pid': process.pid, 'exit': code})
            except subprocess.TimeoutExpired:
                errors.append(name + ' did not finish; process retained for explicit handling')
            out.close(); err.close()
        try:
            self.cleanup_node()
        except Exception as error:
            errors.append(str(error))
        if self.admin:
            self.admin.close()
        if hasattr(self, 'marker'):
            self.marker.shutdown(); self.marker.server_close(); self.marker_thread.join(timeout=5)
        self.save('cleanup.json', {'finished_at': stamp(), 'errors': errors})
        if errors:
            raise RuntimeError('; '.join(errors))


def main():
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument('--input', required=True)
    parser.add_argument('--oracle', required=True)
    parser.add_argument('--out')
    parser.add_argument('--binary', required=True)
    parser.add_argument('--xnode', required=True)
    parser.add_argument('--agent', required=True)
    parser.add_argument('--core', required=True)
    parser.add_argument('--playwright-module', required=True)
    parser.add_argument('--chrome', default='/opt/google/chrome/chrome')
    parser.add_argument('--node-profile', default='/work/xui/.local/user-resources/node-test-vm-20261012.json')
    parser.add_argument('--docker-profile', default='/work/xui/.local/user-resources/controller-docker-host-2032.json')
    args = parser.parse_args()
    os.umask(0o077)
    proof = Proof(args)
    try:
        proof.start_controller('controller-initial')
        proof.prepare_node()
        proof.prepare_center()
        proof.exercise_root()
        proof.exercise_preflight()
        proof.exercise_linux_and_reopen_failure()
        proof.exercise_docker()
    finally:
        proof.close()


if __name__ == '__main__':
    main()
