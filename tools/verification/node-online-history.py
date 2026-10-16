#!/usr/bin/env python3
"""One real VLESS stream -> default polling -> saved online history -> embedded SPA.

Build the normal Controller with bash web/build-production.sh, and current xnode /
xnode-agent into --node-binaries. Requires paramiko, Chrome and playwright-core.
Use a new --out/--db and independent --input/--key. VM access is serial: preserve
original resources, use supported InitNode and the existing pinned official Core,
then restore exact stopped bytes/services/ports/mounts in finally. No history seed,
manual poll, new writer or production dependency. Restricted originals stay local.
"""
import argparse
import base64
import hashlib
import importlib.util
import json
import os
from pathlib import Path
import shlex
import shutil
import socket
import sqlite3
import subprocess
import sys
import time
import urllib.parse
import urllib.error
import paramiko

sys.dont_write_bytecode = True
REPO = Path(__file__).resolve().parents[2]
spec = importlib.util.spec_from_file_location('online_observation', Path(__file__).with_name('node-online-observation.py'))
old = importlib.util.module_from_spec(spec)
spec.loader.exec_module(old)
save, request, wait, remote = old.save, old.request, old.wait, old.remote


def utc_wire(at):
    # SQLite stores fixed nine-digit UTC; Go wire omits trailing fraction zeros.
    if "." not in at:
        return at
    whole, fraction = at[:-1].split(".")
    fraction = fraction.rstrip("0")
    return whole + ("." + fraction if fraction else "") + "Z"


def main():
    p = argparse.ArgumentParser(description=__doc__)
    for name in ['input', 'out', 'db', 'key', 'profile', 'binary', 'node-binaries', 'core-binary', 'playwright-module']:
        p.add_argument('--' + name, required=True)
    p.add_argument('--chrome', default='/usr/bin/google-chrome')
    a = p.parse_args()
    os.umask(0o077)
    out = Path(a.out).resolve()
    out.mkdir(parents=True, exist_ok=False)
    db, key = Path(a.db).resolve(), Path(a.key).resolve()
    assert not db.exists(), 'new DB required'
    db.parent.mkdir(parents=True, exist_ok=True)
    key.parent.mkdir(parents=True, exist_ok=True)
    if not key.exists():
        key.write_bytes(base64.b64encode(os.urandom(32)) + b'\n')
    assert key.stat().st_mode & 0o077 == 0 and Path(a.profile).stat().st_mode & 0o077 == 0
    f = json.loads(Path(a.input).read_text())
    assert f['limit'] == 1, 'real one-record continuation is required'
    save(out / 'input.json', f)
    for file in [Path(__file__), Path(__file__).with_suffix('.browser.mjs'), Path(__file__).with_name('node-online-observation.py')]:
        shutil.copy2(file, out / file.name)
    binary = out / 'xpanel-controller'
    shutil.copy2(a.binary, binary)
    save(out / 'build-inputs.json', {'head': subprocess.check_output(['git', 'rev-parse', 'HEAD'], cwd=REPO, text=True).strip(), 'controller_sha256': hashlib.sha256(binary.read_bytes()).hexdigest(), 'node_binary_sha256': {name: hashlib.sha256((Path(a.node_binaries) / name).read_bytes()).hexdigest() for name in ['xnode', 'xnode-agent']}, 'core_sha256': hashlib.sha256(Path(a.core_binary).read_bytes()).hexdigest(), 'python': sys.executable})
    profile = json.loads(Path(a.profile).read_text())
    c = paramiko.SSHClient()
    c.set_missing_host_key_policy(paramiko.AutoAddPolicy())
    c.connect(profile['host'], port=profile.get('ssh_port') or 22, username=profile['username'], password=profile['password'], timeout=15)
    base = 'http://127.0.0.1:' + str(f['http_port'])
    vmroot = '/root/xui-online-history-' + f['resource_tag'] + '-' + str(time.time_ns())
    q = shlex.quote
    paths = ['/var/log/xui', '/var/lib/xui', '/etc/xui', '/opt/xui', '/usr/local/bin/xnode', '/usr/local/bin/xnode-agent', '/etc/systemd/system/xnode-agent.service', '/etc/systemd/system/xray.service']
    eight = ['/usr/local/bin/xnode', '/usr/local/bin/xnode-agent', '/etc/xui/agent/config.json', '/etc/xui/core/config.json', '/etc/systemd/system/xray.service', '/etc/systemd/system/xnode-agent.service', '/opt/xui/cores/xray/26.7.28/xray', '/var/lib/xui/state.db']
    manifest_cmd = 'sha256sum ' + ' '.join(map(q, eight))
    process, client, flow, backup = None, None, None, False
    logs, processes = [], []
    env = {k: v for k, v in os.environ.items() if not k.startswith('XUI_CONTROLLER_')}
    env.update(XUI_CONTROLLER_DB_PATH=str(db), XUI_CONTROLLER_SECRET_KEY_FILE=str(key), XUI_CONTROLLER_HTTP_ENABLED='true', XUI_CONTROLLER_HTTPS_ENABLED='false', XUI_CONTROLLER_HTTP_BIND_ADDRESS='127.0.0.1', XUI_CONTROLLER_HTTP_PORT=str(f['http_port']))

    def start(label):
        nonlocal process
        log = (out / ('controller-' + label + '.log')).open('wb')
        logs.append(log)
        process = subprocess.Popen([str(binary)], cwd=REPO, env=env, stdout=log, stderr=subprocess.STDOUT)
        processes.append({'label': label, 'pid': process.pid})
        def ready():
            if process.poll() is not None:
                raise RuntimeError('Controller exited; inspect retained log')
            try:
                return request(base, 'GET', '/nodes') is not None
            except urllib.error.URLError:
                return False
        wait(ready, 30)

    def stop():
        nonlocal process
        if process is not None:
            process.terminate()
            code = process.wait(timeout=30)
            processes[-1]['exit'] = code
            process = None
            assert code == 0, code

    def history(cursor=None, start=None, end=None):
        query = {'resource': 'xray_online', 'from': start or f['from'], 'to': end or f['to'], 'limit': str(f['limit'])}
        if cursor:
            query['cursor'] = cursor
        return request(base, 'GET', '/nodes/' + node_id + '/resource-history?' + urllib.parse.urlencode(query))

    def all_history():
        pages, items, cursor = [], [], None
        while True:
            page = history(cursor)
            pages.append(page)
            items.extend(page['items'])
            cursor = page['next_cursor']
            if cursor is None:
                return pages, items

    def received(label, ids, after):
        command = q(core) + ' api statsgetallonlineusers --server=' + q(api)
        expected_keys = ['user>>>' + f['client']['xray_user_stat_identity'] + '>>>online'] if ids else []
        def official():
            b = remote(c, command)
            (out / (label + '-official-online.json')).write_bytes(b)
            return sorted(json.loads(b).get('users', [])) == expected_keys
        wait(official, 25)
        raw = remote(c, 'xnode snapshot --json')
        (out / (label + '-snapshot.json')).write_bytes(raw)
        snap = json.loads(raw)['data']['xray_online']
        assert snap['error'] is None and snap['value']['client_ids'] == ids
        def find():
            with sqlite3.connect(db) as conn:
                rows = conn.execute('SELECT sample_id,received_at,raw FROM node_traffic_history WHERE node_id=? ORDER BY sample_id', (node_id,)).fetchall()
            for sid, at, raw in reversed(rows):
                section = json.loads(raw)['data'].get('xray_online')
                if sid > after and section and section['error'] is None and section['value']['client_ids'] == ids:
                    return sid, at, raw
        sid, at, raw = wait(find, 95)
        (out / (label + '-stored-raw.json')).write_bytes(raw)
        pages, items = all_history()
        save(out / (label + '-http-pages.json'), pages)
        item = next(i for i in items if i['sample_id'] == str(sid))
        original = json.loads(raw)['data']['xray_online']
        assert item['received_at'] == utc_wire(at) and item['section']['value'] == original['value'] and item['section']['duration_ns'] == str(original['duration_ns']) and item['section']['error'] is None
        save(out / (label + '-correspondence.json'), {'sample_id': str(sid), 'expected_client_ids': ids, 'official_keys': expected_keys, 'observed_at': original['value']['observed_at'], 'received_at': at, 'read_at': pages[-1]['read_at'], 'raw_sha256': hashlib.sha256(raw).hexdigest()})
        return sid

    def browser(mode, expected=None):
        save(out / 'fixture.json', {'node_id': node_id, 'uncollected_id': uncollected_id, 'alias': f['alias'], 'from': f['from'], 'to': f['to'], 'limit': f['limit'], 'client_id': f['client']['id'], 'expected': expected})
        command = ['node', str(Path(__file__).with_suffix('.browser.mjs')), str(out), base, mode, str(Path(a.playwright_module).resolve()), a.chrome, str(db), sys.executable]
        with (out / ('browser-' + mode + '.log')).open('wb') as log:
            subprocess.run(command, stdout=log, stderr=subprocess.STDOUT, check=True)

    try:
        before = remote(c, 'systemctl show xray xnode-agent --property=ActiveState,SubState,UnitFileState; ss -lntup; findmnt -rn -o TARGET,SOURCE,FSTYPE,OPTIONS; stat -f -c "%a %f %S" / /run; systemctl cat xray xnode-agent')
        (out / 'vm-before.txt').write_bytes(before)
        mounts = remote(c, 'findmnt -rn -o TARGET,SOURCE,FSTYPE,OPTIONS')
        (out / 'vm-mounts-before.txt').write_bytes(mounts)
        used = remote(c, 'ss -lntu').decode()
        for port in [f['api_port'], f['vless_port'], f['target_port']]:
            assert ':' + str(port) + ' ' not in used, port
        for port in [f['http_port'], f['socks_port']]:
            with socket.socket() as test:
                test.setsockopt(socket.SOL_SOCKET, socket.SO_REUSEADDR, 1)
                test.bind(('127.0.0.1', port))
        start('normal')
        credential = request(base, 'POST', '/credentials', {'name': f['alias'] + ' SSH', 'type': 'password', 'username': profile['username'], 'secret': profile['password']})
        node = request(base, 'POST', '/nodes', {'alias': f['alias'], 'host': profile['host'], 'port': profile.get('ssh_port') or 22, 'credential': credential['id']})
        node_id = node['ID']
        save(out / 'created-node.json', node)
        uncollected_id = request(base, 'POST', '/nodes', {'alias': f['alias'] + ' uncollected', 'host': '127.0.0.1', 'port': 1, 'credential': credential['id']})['ID']
        remote(c, 'mkdir -p ' + q(vmroot) + '/backup; systemctl stop xnode-agent xray')
        original_manifest = remote(c, manifest_cmd)
        (out / 'vm-original-closed-files.sha256').write_bytes(original_manifest)
        moved = []
        save(out / 'vm-path-map.json', {'root': vmroot, 'paths': paths, 'eight_files': eight})
        backup = True
        for path in paths:
            remote(c, 'if [ -e ' + q(path) + ' ]; then mkdir -p ' + q(vmroot + '/backup' + str(Path(path).parent)) + '; mv ' + q(path) + ' ' + q(vmroot + '/backup' + path) + '; fi')
            moved.append(path)
        remote(c, 'systemctl daemon-reload')
        core, api = '/opt/xui/cores/xray/26.7.28/xray', '127.0.0.1:' + str(f['api_port'])
        agent_stage = '/run/' + f['resource_tag'] + '-agent-source'
        sftp = c.open_sftp()
        sftp.put(str(Path(a.node_binaries) / 'xnode'), '/usr/local/bin/xnode')
        sftp.chmod('/usr/local/bin/xnode', 0o755)
        sftp.put(str(Path(a.node_binaries) / 'xnode-agent'), agent_stage)
        sftp.close()
        preserved_core = vmroot + '/backup' + core
        assert remote(c, 'sha256sum ' + q(preserved_core)).decode().split()[0] == hashlib.sha256(Path(a.core_binary).read_bytes()).hexdigest()
        remote(c, '/usr/local/bin/xnode init --json --node-id ' + q(node_id) + ' --agent-binary ' + q(agent_stage) + ' --service-user root --core-type xray --api-address ' + q(api) + ' >' + q(vmroot + '/init.json') + '; mkdir -p /opt/xui/cores/xray/26.7.28 /etc/xui/core; ln -s ' + q(preserved_core) + ' ' + q(core) + '; rm -f ' + q(agent_stage))
        (out / 'node-init.json').write_bytes(remote(c, 'cat ' + q(vmroot + '/init.json')))
        version = remote(c, q(core) + ' version')
        assert b'26.7.28' in version and b'5ca6f4b' in version
        (out / 'official-version.txt').write_bytes(version)
        # Same supported InitNode preparation as #2075; all managed identities
        # and the applied revision are created by the normal HTTP path below.
        cl = f['client']
        request(base, 'POST', '/clients', cl)
        request(base, 'POST', '/clients/' + urllib.parse.quote(cl['id'], safe='') + '/assign', {'node_id': node_id, 'inbound_ids': [f['inbound_id']], 'enabled': True})
        request(base, 'PATCH', '/clients/' + urllib.parse.quote(cl['id'], safe='') + '/traffic-policy', {'quota_bytes': 100000000000, 'enabled': True})
        request(base, 'PATCH', '/nodes/' + node_id + '/traffic-policy', {'quota_bytes': 100000000000, 'node_usage_mode': 'sum_in_out'})
        draft = {'inbounds': [{'id': f['inbound_id'], 'tag': f['inbound_id'], 'protocol': 'vless', 'listen': '0.0.0.0', 'port': f['vless_port'], 'default_outbound_id': 'direct', 'protocol_config': {'decryption': 'none'}, 'transport': {'Kind': 'raw', 'Raw': {}}, 'security': {'Kind': 'none'}}], 'outbounds': [{'ID': 'direct', 'Tag': 'direct', 'Protocol': 'freedom', 'Freedom': {'domain_strategy': 'AsIs', 'final_rules': [{'action': 'allow', 'network': ['tcp'], 'port': [{'from': f['target_port'], 'to': f['target_port']}], 'ip': ['127.0.0.0/8']}]}}], 'core': {'core_type': 'xray', 'target_version': '26.7.28', 'api_address': api}}
        save(out / 'draft-input.json', draft)
        request(base, 'PATCH', '/nodes/' + node_id + '/draft', draft)
        compiled = request(base, 'POST', '/nodes/' + node_id + '/draft/compile', {})
        save(out / 'compiled.json', compiled)
        sftp = c.open_sftp()
        with sftp.open('/etc/xui/core/config.json', 'w') as file:
            file.write(json.dumps(compiled['json']))
        unit = '[Unit]\nDescription=Xray Service\nAfter=network.target\n[Service]\nType=simple\nExecStart=/usr/bin/env -u xray.location.confdir -u XRAY_LOCATION_CONFDIR -- ' + core + ' run -config /etc/xui/core/config.json\nRestart=on-failure\n[Install]\nWantedBy=multi-user.target\n'
        with sftp.open('/etc/systemd/system/xray.service', 'w') as file:
            file.write(unit)
        target = '''import socket,threading,json,sys,time
root,port=sys.argv[1],int(sys.argv[2])
s=socket.socket();s.setsockopt(socket.SOL_SOCKET,socket.SO_REUSEADDR,1);s.bind(('0.0.0.0',port));s.listen()
def run(c,peer):
 with c:
  b=b''
  while not b.endswith(b'\\n'):
   v=c.recv(1)
   if not v:return
   b+=v
  with open(root+'/markers.jsonl','a') as f:f.write(json.dumps({'marker':b.decode().strip(),'peer':peer[0],'at':time.time()})+'\\n')
  c.sendall(b)
  while True:
   data=c.recv(1024)
   if not data:return
   c.sendall(data)
while True:
 c,p=s.accept();threading.Thread(target=run,args=(c,p),daemon=True).start()
'''
        with sftp.open(vmroot + '/target.py', 'w') as file:
            file.write(target)
        sftp.close()
        remote(c, 'systemctl daemon-reload; systemctl start xray xnode-agent; nohup python3 ' + q(vmroot + '/target.py') + ' ' + q(vmroot) + ' ' + str(f['target_port']) + ' >' + q(vmroot + '/target.log') + ' 2>&1 < /dev/null & echo $! >' + q(vmroot + '/target.pid'))
        save(out / 'push-task.json', old.task(base, request(base, 'POST', '/nodes/' + node_id + '/push', {})))
        empty_id = received('enabled-empty', [], 0)
        config = {'log': {'loglevel': 'warning'}, 'inbounds': [{'listen': '127.0.0.1', 'port': f['socks_port'], 'protocol': 'socks', 'settings': {'auth': 'noauth'}}], 'outbounds': [{'protocol': 'vless', 'settings': {'vnext': [{'address': profile['host'], 'port': f['vless_port'], 'users': [{'id': cl['vless_uuid'], 'encryption': 'none'}]}]}, 'streamSettings': {'network': 'raw', 'security': 'none'}}]}
        save(out / 'official-client.json', config)
        log = (out / 'official-client.log').open('wb')
        logs.append(log)
        client = subprocess.Popen([str(Path(a.core_binary).resolve()), 'run', '-config', str(out / 'official-client.json')], stdout=log, stderr=subprocess.STDOUT)
        time.sleep(1)
        flow = old.socks(f['socks_port'], '127.0.0.1', f['target_port'], f['marker'])
        nonempty_id = received('held-nonempty', [cl['id']], empty_id)
        browser('live')
        assert flow.beats > 30 and not flow.stop.is_set(), 'actual stream must span default polling'
        flow.close()
        save(out / 'flow-lifecycle.json', {'started': flow.started, 'closed': flow.closed, 'heartbeat_roundtrips': flow.beats})
        received('closed-empty', [], nonempty_id)
        markers = remote(c, 'cat ' + q(vmroot + '/markers.jsonl'))
        (out / 'target-markers.jsonl').write_bytes(markers)
        assert [json.loads(line)['marker'] for line in markers.splitlines()] == [f['marker']]
        client.terminate(); assert client.wait(timeout=10) == 0; client = None
        # Stop successful external receptions for a static, full logical DB GET
        # window. This explicit metadata change is outside that window.
        request(base, 'PATCH', '/nodes/' + node_id, {'ssh_port': 1})
        stop(); start('same-db-key')
        pages, items = all_history()
        with sqlite3.connect(db) as conn:
            raw_rows = conn.execute('SELECT sample_id,received_at,raw FROM node_traffic_history WHERE node_id=? ORDER BY received_at,sample_id', (node_id,)).fetchall()
        assert len(raw_rows) == len(items)
        correspondence = []
        for item, (sid, at, raw) in zip(items, raw_rows):
            assert item['sample_id'] == str(sid) and item['received_at'] == utc_wire(at)
            original = json.loads(raw)['data'].get('xray_online')
            expected = None if original is None else {'value': original['value'] if original['error'] is None else None, 'duration_ns': str(original['duration_ns']), 'error': original['error']}
            assert item['section'] == expected, 'raw -> safe HTTP online must match without current identity lookup'
            (out / ('raw-sample-' + str(sid) + '.json')).write_bytes(raw)
            correspondence.append({'sample_id': str(sid), 'received_at': at, 'sha256': hashlib.sha256(raw).hexdigest()})
        save(out / 'raw-correspondence.json', correspondence)
        save(out / 'static-http-pages.json', pages)
        half = history(start=items[0]['received_at'], end=items[1]['received_at'])
        assert [i['sample_id'] for i in half['items']] == [items[0]['sample_id']] and half['next_cursor'] is None
        save(out / 'half-open-http.json', half)
        save(out / 'fault-before-full-db.json', old.database_image(db))
        browser('failure-recovery', items)
        save(out / 'fault-after-full-db.json', old.database_image(db))
        # Fault injection intentionally changes DDL outside the static pure-GET
        # window; SQLite quotes restored table names. Preserve both originals.
        baseline = old.database_image(db)
        save(out / 'get-before-full-db.json', baseline)
        browser('static', items)
        after = old.database_image(db)
        save(out / 'get-after-full-db.json', after)
        assert after == baseline, 'all schemas/tables/columns/rows/BLOBs must match across the static GET window'
        first_read = pages[-1]['read_at']
        stop(); start('reopened')
        reopened_pages, reopened_items = all_history()
        assert reopened_items == items and reopened_pages[-1]['read_at'] != first_read
        save(out / 'reopened-http-pages.json', reopened_pages)
        browser('reopened', items)
        assert old.database_image(db) == baseline
        save(out / 'processes.json', processes)
        save(out / 'result.json', {'node_id': node_id, 'samples': len(items), 'default_poll_seconds': 30, 'raw_correspondence': correspondence, 'background': 'original central polling and Node metering stay enabled; static window uses unreachable metadata and is compared separately', 'vm_root': vmroot, 'same_db_key': True, 'get_full_db_equal': True, 'limitations': 'one VLESS identity; no new producer/Core failure matrix, people/connection count or continuous status claim'})
    finally:
        if flow:
            flow.close()
        if client and client.poll() is None:
            client.terminate(); client.wait(timeout=10)
        stop()
        save(out / 'processes.json', processes)
        for log in logs:
            log.close()
        if backup:
            remote(c, 'systemctl stop xnode-agent xray; if [ -f ' + q(vmroot + '/target.pid') + ' ]; then kill "$(cat ' + q(vmroot + '/target.pid') + ')"; fi; mkdir -p ' + q(vmroot + '/completed'))
            # Keep only this run's metadata/state/config in completed; its exact
            # new binaries already persist under --node-binaries on the host.
            for path in moved:
                remote(c, 'if [ -e ' + q(path) + ' ] || [ -L ' + q(path) + ' ]; then mkdir -p ' + q(vmroot + '/completed' + str(Path(path).parent)) + '; mv ' + q(path) + ' ' + q(vmroot + '/completed' + path) + '; fi; if [ -e ' + q(vmroot + '/backup' + path) + ' ]; then mv ' + q(vmroot + '/backup' + path) + ' ' + q(path) + '; fi')
            restored = remote(c, manifest_cmd)
            (out / 'vm-restored-before-start.sha256').write_bytes(restored)
            assert restored == original_manifest, 'exact original stopped eight files must restore'
            remote(c, 'rm -f ' + q('/run/' + f['resource_tag'] + '-agent-source') + ' ' + q(vmroot + '/completed/usr/local/bin/xnode') + ' ' + q(vmroot + '/completed/usr/local/bin/xnode-agent') + '; systemctl daemon-reload; systemctl start xray xnode-agent')
            (out / 'vm-restored.txt').write_bytes(remote(c, 'systemctl show xray xnode-agent --property=ActiveState,SubState,UnitFileState; ss -lntup; findmnt -rn -o TARGET,SOURCE,FSTYPE,OPTIONS'))
            assert remote(c, 'findmnt -rn -o TARGET,SOURCE,FSTYPE,OPTIONS') == mounts
            ports = remote(c, 'ss -lntu').decode()
            for port in [f['api_port'], f['vless_port'], f['target_port']]:
                assert ':' + str(port) + ' ' not in ports, 'run port remains open'
            save(out / 'vm-restoration.json', {'eight_file_bytes_equal': True, 'mounts_equal': True, 'original_services': 'active', 'run_ports_released': True, 'vm_root': vmroot, 'original_paths': paths})
        c.close()


if __name__ == '__main__':
    main()
