#!/usr/bin/env python3
"""Run the normal executable/embedded SPA recovery with external input/oracle.

Preparation uses only a new mount namespace and owned Node directory. The
service-manager adapter is copied from the existing accepted Node proof;
SSH, xnode, IPC, Agent, official Core, SQLite and HTTP remain real.
Requires paramiko, OpenSSH tools, and the normal built product binaries.
"""
import argparse
import base64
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
        self.processes = []
        self.admin = None
        self.keeper = None
        self.node_running = False
        self.remote = self.f['remote_root']
        if not self.remote.startswith(REMOTE_BASE + '/'):
            raise ValueError('Node material must use the task-owned remote directory')
        self.base = 'http://127.0.0.1:' + str(self.f['http_port'])
        self.database = self.out / 'controller.db'
        self.binary = pathlib.Path(args.binary).resolve()
        self.key = pathlib.Path(self.f['codec_key_file']).resolve()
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
        self.executions.append({'at': stamp(), **entry})
        self.save('executions.json', self.executions)

    def command(self, argv, name, env=None, background=False):
        out = open(self.out / (name + '.stdout'), 'wb')
        err = open(self.out / (name + '.stderr'), 'wb')
        proc = subprocess.Popen(argv, cwd=REPO, env={**os.environ, 'TMPDIR': str(self.out), **(env or {})}, stdout=out, stderr=err)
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

    def start_controller(self, name, database=None, key=None, port=None):
        proc = self.command([str(self.binary)], name, env={
            'XUI_CONTROLLER_DB_PATH': str(database or self.database),
            'XUI_CONTROLLER_SECRET_KEY_FILE': str(key or self.key),
            'XUI_CONTROLLER_HTTP_BIND_ADDRESS': '127.0.0.1',
            'XUI_CONTROLLER_HTTP_PORT': str(port or self.f['http_port']),
            'XUI_CONTROLLER_HTTPS_ENABLED': 'false',
        }, background=True)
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
        credential = self.http('POST', '/api/v1/credentials', 'prepare-credential', value={
            'name': self.f['credential_name'], 'type': 'private_key', 'username': 'root', 'secret': key_path.read_text()})
        self.credential_id = credential['id']
        node = self.http('POST', '/api/v1/nodes', 'prepare-node', value={
            'alias': self.f['node_alias'], 'host': self.node_host, 'port': self.f['remote_ssh_port'], 'credential': self.credential_id})
        self.node_id = node['ID']
        self.client_id = str(uuid.uuid4())
        self.client_uuid = str(uuid.uuid4())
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
                       'code=p.wait()\nrecord("end",code)\nraise SystemExit(code)\n')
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

    def prepare_center(self):
        self.http('POST', '/api/v1/clients', 'prepare-client', value={
            'id': self.client_id, 'name': self.f['client_name'], 'email': self.client_id + '@proof.test',
            'vless_uuid': self.client_uuid, 'hy2_auth': uuid.uuid4().hex, 'xray_user_stat_identity': self.client_id + '@stats.test'})
        self.http('POST', '/api/v1/clients/' + self.client_id + '/assign', 'prepare-binding', value={
            'node_id': self.node_id, 'inbound_ids': ['recovery-inbound'], 'enabled': True})
        anchor = dt.datetime.now(UTC) + dt.timedelta(seconds=self.f['first_reset_offset_seconds'])
        self.fixed_policy = {'kind': 'fixed', 'first_reset_at': anchor.isoformat().replace('+00:00', 'Z'),
                             'interval_seconds': int(self.f['fixed_interval_seconds'])}
        self.http('PATCH', '/api/v1/clients/' + self.client_id + '/traffic-policy', 'prepare-client-B', value={
            'quota_bytes': int(self.f['quota_bytes']), 'enabled': True, 'reset_policy': self.fixed_policy})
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
            'outbounds': [{'ID': 'recovery-direct', 'Tag': self.f['outbound_tag'], 'Protocol': 'freedom', 'Freedom': {'domain_strategy': 'UseIPv4'}}],
            'raw_patch': {'Present': True, 'Value': {'log': {'loglevel': 'warning'}, 'outbounds': [
                {'tag': self.f['outbound_tag'], 'protocol': 'freedom', 'settings': {'domainStrategy': 'UseIPv4', 'finalRules': [
                    {'action': 'allow', 'network': 'tcp', 'ip': [self.traffic_host + '/32']}]}}]}}}
        self.http('PATCH', '/api/v1/nodes/' + self.node_id + '/draft', 'prepare-draft', value=self.draft)
        pushed = self.http('POST', '/api/v1/nodes/' + self.node_id + '/push', 'prepare-push', value={}, expected=202)
        result = self.task(pushed, 'push-result')
        if result['status'] != 'succeeded':
            raise AssertionError('normal Push failed; original result retained')
        self.http('POST', '/api/v1/cloudflare/providers', 'prepare-encrypted-CF-provider', value={
            'name': self.f['controller_name'], 'zone_id': uuid.uuid4().hex, 'token': 'own-not-live-token-' + uuid.uuid4().hex})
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
        request = urllib.request.Request(self.base + '/api/v1/backup/controller', data=b'', method='POST')
        with urllib.request.urlopen(request, timeout=40) as response:
            archive = response.read()
            self.save('download-response.json', {'status': response.status, 'headers': dict(response.headers), 'bytes': len(archive)})
        package = self.out / 'original-download.tar.gz'
        package.write_bytes(archive); package.chmod(0o600)
        self.save('download-sha256.json', {'path': str(package), 'sha256': sha(package)})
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
        self.draft['raw_patch']['Value']['log']['access'] = self.remote + '/post-backup-access.log'
        self.http('PATCH', '/api/v1/nodes/' + self.node_id + '/draft', 'post-backup-draft', value=self.draft)
        post_push = self.http('POST', '/api/v1/nodes/' + self.node_id + '/push', 'post-backup-push', value={}, expected=202)
        if self.task(post_push, 'post-backup-push-result')['status'] != 'succeeded':
            raise AssertionError('post-backup configuration preparation failed')
        self.traffic(24576, 'post-backup-real-traffic')
        self.http('PATCH', '/api/v1/clients/' + self.client_id, 'post-backup-client-name', value={'name': self.f['client_after']})
        self.http('PATCH', '/api/v1/credentials/' + self.credential_id, 'post-backup-credential-name', value={'name': self.f['credential_after']})
        self.http('PATCH', '/api/v1/nodes/' + self.node_id, 'post-backup-node-alias', value={'alias': self.f['node_after']})
        reset = self.http('POST', '/api/v1/clients/' + self.client_id + '/traffic/reset', 'post-backup-manual-reset', data=b'', expected=202)
        reset_result = self.task(reset, 'post-backup-manual-reset-result')
        if reset_result['payload']['reset_committed'] is not True:
            raise AssertionError('manual reset did not really commit')
        self.http('PATCH', '/api/v1/clients/' + self.client_id + '/traffic-policy', 'post-backup-disabled', value={'enabled': False})
        self.traffic(1024, 'post-backup-denied-new-connection', allowed=False)
        time.sleep(1.2)
        current_node = self.node_snapshot('node-current-before-restore')
        traffic = current_node['traffic']
        if traffic['error'] is not None:
            raise AssertionError('actual Node traffic is unavailable')
        client_counter = next(c for c in traffic['value']['clients'] if c['scope_id'] == self.client_id)
        current_config = self.remote_command('sha256sum ' + self.remote + '/var/active.json', 'node-config-before-restore', namespace=True)
        self.upload_package(package, 'normal-preview', preview=True)
        self.db_snapshot('center-before-restore')
        accepted = self.upload_package(package, 'restore-admission', expected=202)
        result = self.task(accepted, 'restore-result')
        if len(result) != 9 or result['id'] != accepted['id'] or result['created_at'] != accepted['created_at']:
            raise AssertionError('original nine-field Task receipt changed across replacement')
        value = result['payload']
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
        self.db_snapshot('center-after-restore')
        self.save('first-real-root-checkpoint.json', {'task_id': result['id'], 'accepted_created_at': accepted['created_at'],
                                                   'normal_executable_sha256': sha(self.binary), 'package_sha256': sha(package),
                                                   'actual_outcome': value['outcome'], 'online_and_offline': nodes,
                                                   'same_task_receipt': True, 'first_contribution_round_before_sync': value['reconciliation']['contribution_round_finished_at'],
                                                   'proof_scope': 'real root/Task/Node/ledger seam; UI/full holder/deployment cases are completed separately'})

    def cleanup_node(self):
        if self.admin is None or self.keeper is None:
            return
        if self.node_running:
            self.remote_command('set -eu\nif test -f ' + self.remote + '/agent.pid; then kill -TERM $(cat ' + self.remote + '/agent.pid); fi\n'
                                'if test -f ' + self.remote + '/sshd-launch.pid; then kill -TERM $(cat ' + self.remote + '/sshd-launch.pid); fi\n'
                                'XUI_PUSH_SERVICE_ROOT=' + self.remote + '/service XUI_PUSH_API=127.0.0.1:' + str(self.api_port) + ' ' + self.remote + '/bin/systemctl stop xray.service\n',
                                'stop-owned-node', namespace=True, check=False)
            self.remote_command('for i in $(seq 1 100); do p=$(cat ' + self.remote + '/agent.pid); test ! -e /proc/$p/stat && exit 0; '
                                'test "$(awk \'{print $3}\' /proc/$p/stat)" = Z && exit 0; sleep .1; done; exit 1',
                                'owned-agent-finished', namespace=True)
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
    parser.add_argument('--node-profile', default='/work/xui/.local/user-resources/node-test-vm-20261012.json')
    args = parser.parse_args()
    os.umask(0o077)
    proof = Proof(args)
    try:
        proof.start_controller('controller-initial')
        proof.prepare_node()
        proof.prepare_center()
        proof.exercise_root()
    finally:
        proof.close()


if __name__ == '__main__':
    main()
