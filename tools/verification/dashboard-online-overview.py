#!/usr/bin/env python3
"""Two independent real Node sources on one serial VM -> normal Dashboard union.

Normal production Controller/embedded SPA, supported InitNode, HTTP identities,
Binding/Draft Save/Compile/explicit Push, official Core marker streams and default
30-second SSH/CLI/Agent polling. No seed, fake RPC, manual polling or new writer.
External input/DB/key/binaries are required. Only the current VM write owner runs
this script. Exact original trees/files are preserved using existing /dev/shm,
also retained locally, and restored in finally. Secrets stay in restricted local.
"""
import argparse
import base64
import hashlib
import importlib.util
import json
import os
import re
from pathlib import Path
import shlex
import shutil
import socket
import sqlite3
import subprocess
import sys
import time
import urllib.error
import urllib.parse

import paramiko

sys.dont_write_bytecode = True
REPO = Path(__file__).resolve().parents[2]
spec = importlib.util.spec_from_file_location('online_observation', Path(__file__).with_name('node-online-observation.py'))
old = importlib.util.module_from_spec(spec)
spec.loader.exec_module(old)
save, request, wait, remote = old.save, old.request, old.wait, old.remote


def wire_time(at):
    if '.' not in at:
        return at
    whole, fraction = at[:-1].split('.')
    fraction = fraction.rstrip('0')
    return whole + ('.' + fraction if fraction else '') + 'Z'


def main():
    parser = argparse.ArgumentParser(description=__doc__)
    for name in ['input', 'out', 'db', 'key', 'profile', 'binary', 'node-binaries', 'core-binary', 'playwright-module']:
        parser.add_argument('--' + name, required=True)
    parser.add_argument('--chrome', default='/usr/bin/google-chrome')
    a = parser.parse_args()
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
    assert len(f['nodes']) == 2 and len(f['clients']) == 3
    node_sets = [set(n['client_ids']) for n in f['nodes']]
    assert all(len(s) == 2 for s in node_sets) and len(node_sets[0] & node_sets[1]) == 1
    assert node_sets[0] | node_sets[1] == {cl['id'] for cl in f['clients']}
    save(out / 'input.json', f)
    for path in [Path(__file__), Path(__file__).with_suffix('.browser.mjs'), Path(__file__).with_name('node-online-observation.py')]:
        shutil.copy2(path, out / path.name)
    binary = out / 'xpanel-controller'
    shutil.copy2(a.binary, binary)
    save(out / 'build-inputs.json', {'head': subprocess.check_output(['git', 'rev-parse', 'HEAD'], cwd=REPO, text=True).strip(), 'controller_sha256': hashlib.sha256(binary.read_bytes()).hexdigest(), 'node_binary_sha256': {n: hashlib.sha256((Path(a.node_binaries) / n).read_bytes()).hexdigest() for n in ['xnode', 'xnode-agent']}, 'core_sha256': hashlib.sha256(Path(a.core_binary).read_bytes()).hexdigest(), 'python': sys.executable})
    profile = json.loads(Path(a.profile).read_text())
    c = paramiko.SSHClient()
    c.set_missing_host_key_policy(paramiko.AutoAddPolicy())
    c.connect(profile['host'], port=profile.get('ssh_port') or 22, username=profile['username'], password=profile['password'], timeout=15)
    base = 'http://127.0.0.1:' + str(f['http_port'])
    root = '/dev/shm/xui-overview-' + f['resource_tag'] + '-' + str(time.time_ns())
    q = shlex.quote
    paths = ['/var/log/xui', '/var/lib/xui', '/etc/xui', '/opt/xui', '/usr/local/bin/xnode', '/usr/local/bin/xnode-agent', '/etc/systemd/system/xnode-agent.service', '/etc/systemd/system/xray.service']
    trees = paths[:4]
    eight = ['/usr/local/bin/xnode', '/usr/local/bin/xnode-agent', '/etc/xui/agent/config.json', '/etc/xui/core/config.json', '/etc/systemd/system/xray.service', '/etc/systemd/system/xnode-agent.service', '/opt/xui/cores/xray/26.7.28/xray', '/var/lib/xui/state.db']
    manifest = 'sha256sum ' + ' '.join(map(q, eight))
    # Full relative tree bytes, symlink targets, owner/mode and timestamps are
    # checked at the stopped boundary, independent of natural service writes.
    tree_check = "python3 - <<'PY'\nimport os,stat,json,hashlib,sys\nroot=sys.argv[1] if len(sys.argv)>1 else ''\npaths=" + repr(paths) + "\nrows=[]\nfor path in paths:\n target=root+path\n for base,dirs,files in os.walk(target) if os.path.isdir(target) and not os.path.islink(target) else [(os.path.dirname(target),[],[os.path.basename(target)])]:\n  for full in [base] + [os.path.join(base,n) for n in files+dirs] if os.path.isdir(target) and not os.path.islink(target) else [target]:\n   s=os.lstat(full);rel=full[len(root):];row=[rel,stat.S_IFMT(s.st_mode),stat.S_IMODE(s.st_mode),s.st_uid,s.st_gid,s.st_mtime_ns]\n   if stat.S_ISLNK(s.st_mode):row.append(os.readlink(full))\n   elif stat.S_ISREG(s.st_mode):row.append(hashlib.sha256(open(full,'rb').read()).hexdigest())\n   rows.append(row)\nprint(json.dumps(sorted(rows)))\nPY"
    process, clients, flows, logs, processes, moved, nodes = None, [], [], [], [], [], []
    backup = False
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

    def browse(label, mode='observations'):
        expected = [request(base, 'GET', '/nodes/' + n['node_id']) for n in nodes]
        save(out / 'browser-input.json', {'nodes': nodes, 'expected': expected, 'mode': mode})
        command = ['node', str(Path(__file__).with_suffix('.browser.mjs')), str(out), base, label, str(Path(a.playwright_module).resolve()), a.chrome, str(db), sys.executable]
        with (out / (label + '-browser.log')).open('wb') as log:
            subprocess.run(command, stdout=log, stderr=subprocess.STDOUT, check=True)
        return expected

    def record(n, label, ids, after=None):
        api = '127.0.0.1:' + str(n['api_port'])
        core = '/opt/xui/cores/xray/26.7.28/xray'
        keys = sorted('user>>>' + cl['xray_user_stat_identity'] + '>>>online' for cl in f['clients'] if cl['id'] in ids)
        def official():
            raw = remote(c, q(core) + ' api statsgetallonlineusers --server=' + q(api))
            (out / (label + '-official-online.json')).write_bytes(raw)
            return sorted(json.loads(raw).get('users', [])) == keys
        wait(official, 25)
        raw = remote(c, 'xnode snapshot --json')
        (out / (label + '-snapshot.json')).write_bytes(raw)
        cli = json.loads(raw)['data']['xray_online']
        assert cli['error'] is None and cli['value']['client_ids'] == sorted(ids)
        def persisted():
            d = request(base, 'GET', '/nodes/' + n['node_id'])
            o = d.get('observation')
            s = o.get('xray_online') if o else None
            return d if s and s['error'] is None and s['value']['client_ids'] == sorted(ids) and o['received_at'] != after else None
        d = wait(persisted, 100)
        with sqlite3.connect(db) as conn:
            received_at, raw = conn.execute('SELECT received_at,raw FROM node_observations WHERE node_id=?', (n['node_id'],)).fetchone()
        original = json.loads(raw)['data']['xray_online']
        assert original['value'] == d['observation']['xray_online']['value']
        assert original['error'] is None and str(original['duration_ns']) == d['observation']['xray_online']['duration_ns']
        assert wire_time(received_at) == d['observation']['received_at']
        save(out / (label + '-http.json'), d)
        (out / (label + '-stored-raw.json')).write_bytes(raw)
        save(out / (label + '-correspondence.json'), {'node_id': n['node_id'], 'official_keys': keys, 'client_ids': sorted(ids), 'online': original['value'], 'received_at': received_at, 'read_at': d['read_at'], 'raw_sha256': hashlib.sha256(raw).hexdigest()})
        return d

    def close_flows():
        for flow in flows:
            flow.close()
        for client in clients:
            if client.poll() is None:
                client.terminate()
                assert client.wait(timeout=10) == 0

    try:
        (out / 'vm-before.txt').write_bytes(remote(c, 'systemctl show xray xnode-agent --property=ActiveState,SubState,UnitFileState,MainPID; ss -lntup; findmnt -rn -o TARGET,SOURCE,FSTYPE,OPTIONS; df -h / /dev/shm /run; du -sh ' + ' '.join(map(q, paths)) + '; systemctl cat xray xnode-agent'))
        mounts = remote(c, 'findmnt -rn -o TARGET,SOURCE,FSTYPE,OPTIONS')
        original_service_pids = set(remote(c, 'systemctl show xray xnode-agent --property=MainPID --value').decode().split())
        listeners_before = remote(c, 'ss -lntup').decode()
        preserved_pids = sorted({pid for pid in re.findall(r'pid=(\d+)', listeners_before) if pid not in original_service_pids}, key=int)
        save(out / 'unrelated-listener-pids.json', preserved_pids)
        used = remote(c, 'ss -lntu').decode()
        for port in [f['target_port'], *[n[k] for n in f['nodes'] for k in ['api_port', 'vless_port']]]:
            assert ':' + str(port) + ' ' not in used, port
        for port in [f['http_port'], *[p for n in f['nodes'] for p in n['socks_ports']]]:
            with socket.socket() as test:
                test.setsockopt(socket.SOL_SOCKET, socket.SO_REUSEADDR, 1)
                test.bind(('127.0.0.1', port))
        start('normal')
        credential = request(base, 'POST', '/credentials', {'name': f['resource_tag'] + ' SSH', 'type': 'password', 'username': profile['username'], 'secret': profile['password']})
        for n in f['nodes']:
            created = request(base, 'POST', '/nodes', {'alias': n['alias'], 'host': profile['host'], 'port': profile.get('ssh_port') or 22, 'credential': credential['id']})
            nodes.append({**n, 'node_id': created['ID']})
        save(out / 'created-nodes.json', nodes)
        for cl in f['clients']:
            request(base, 'POST', '/clients', cl)
            request(base, 'PATCH', '/clients/' + urllib.parse.quote(cl['id'], safe='') + '/traffic-policy', {'quota_bytes': 100000000000, 'enabled': True})
        remote(c, 'mkdir -p ' + q(root + '/backup') + '; systemctl stop xnode-agent xray')
        original_manifest = remote(c, manifest)
        original_trees = remote(c, tree_check)
        (out / 'vm-original-stopped-eight.sha256').write_bytes(original_manifest)
        (out / 'vm-original-stopped-trees.json').write_bytes(original_trees)
        save(out / 'vm-path-map.json', {'temporary_root': root, 'originals': {p: root + '/backup' + p for p in paths}, 'new_node_runs': {n['node_id']: root + '/node-' + str(i) for i, n in enumerate(nodes)}, 'local_original_archive': str(out / 'vm-originals.tar.gz'), 'local_new_runs_archive': str(out / 'vm-new-runs.tar.gz')})
        backup = True
        # GNU mv preserves metadata when crossing devices. Originals are moved
        # intact, never recycled as test state. Byte/metadata equality is checked.
        for path in paths:
            remote(c, 'mkdir -p ' + q(root + '/backup' + str(Path(path).parent)) + '; mv ' + q(path) + ' ' + q(root + '/backup' + path))
            moved.append(path)
            save(out / 'vm-moved-paths.json', moved)
        backed = remote(c, tree_check.replace("python3 - <<'PY'", "python3 - " + q(root + '/backup') + " <<'PY'"))
        assert backed == original_trees, 'all stopped tree bytes and metadata preserved'
        remote(c, 'tar -C ' + q(root + '/backup') + ' -czf ' + q(root + '/originals.tar.gz') + ' .')
        sftp = c.open_sftp()
        sftp.get(root + '/originals.tar.gz', str(out / 'vm-originals.tar.gz'))
        sftp.put(str(Path(a.node_binaries) / 'xnode'), '/usr/local/bin/xnode')
        sftp.chmod('/usr/local/bin/xnode', 0o755)
        sftp.put(str(Path(a.node_binaries) / 'xnode-agent'), root + '/agent-source')
        sftp.chmod(root + '/agent-source', 0o755)
        sftp.close()
        core = '/opt/xui/cores/xray/26.7.28/xray'
        preserved_core = root + '/backup' + core
        assert remote(c, 'sha256sum ' + q(preserved_core)).decode().split()[0] == hashlib.sha256(Path(a.core_binary).read_bytes()).hexdigest()
        (out / 'official-version.txt').write_bytes(remote(c, q(preserved_core) + ' version'))
        assert b'26.7.28' in (out / 'official-version.txt').read_bytes() and b'5ca6f4b' in (out / 'official-version.txt').read_bytes()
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
        sftp = c.open_sftp()
        with sftp.open(root + '/target.py', 'w') as file:
            file.write(target)
        sftp.close()
        remote(c, 'nohup python3 ' + q(root + '/target.py') + ' ' + q(root) + ' ' + str(f['target_port']) + ' >' + q(root + '/target.log') + ' 2>&1 < /dev/null & echo $! >' + q(root + '/target.pid'))
        for index, n in enumerate(nodes):
            api = '127.0.0.1:' + str(n['api_port'])
            remote(c, '/usr/local/bin/xnode init --json --node-id ' + q(n['node_id']) + ' --agent-binary ' + q(root + '/agent-source') + ' --service-user root --core-type xray --api-address ' + q(api) + ' >' + q(root + '/init-' + str(index) + '.json') + '; mkdir -p /opt/xui/cores/xray/26.7.28 /etc/xui/core; ln -s ' + q(preserved_core) + ' ' + q(core))
            (out / ('node-' + str(index) + '-init.json')).write_bytes(remote(c, 'cat ' + q(root + '/init-' + str(index) + '.json')))
            for client_id in n['client_ids']:
                request(base, 'POST', '/clients/' + urllib.parse.quote(client_id, safe='') + '/assign', {'node_id': n['node_id'], 'inbound_ids': [n['inbound_id']], 'enabled': True})
            request(base, 'PATCH', '/nodes/' + n['node_id'] + '/traffic-policy', {'quota_bytes': 100000000000, 'node_usage_mode': 'sum_in_out'})
            draft = {'inbounds': [{'id': n['inbound_id'], 'tag': n['inbound_id'], 'protocol': 'vless', 'listen': '0.0.0.0', 'port': n['vless_port'], 'default_outbound_id': 'direct', 'protocol_config': {'decryption': 'none'}, 'transport': {'Kind': 'raw', 'Raw': {}}, 'security': {'Kind': 'none'}}], 'outbounds': [{'ID': 'direct', 'Tag': 'direct', 'Protocol': 'freedom', 'Freedom': {'domain_strategy': 'AsIs', 'final_rules': [{'action': 'allow', 'network': ['tcp'], 'port': [{'from': f['target_port'], 'to': f['target_port']}], 'ip': ['127.0.0.0/8']}]}}], 'core': {'core_type': 'xray', 'target_version': '26.7.28', 'api_address': api}}
            save(out / ('node-' + str(index) + '-draft-input.json'), draft)
            save(out / ('node-' + str(index) + '-saved-draft.json'), request(base, 'PATCH', '/nodes/' + n['node_id'] + '/draft', draft))
            compiled = request(base, 'POST', '/nodes/' + n['node_id'] + '/draft/compile', {})
            save(out / ('node-' + str(index) + '-compiled.json'), compiled)
            # Environment preparation uses the actual compiler output to start
            # the service; explicit production Push establishes the real source.
            sftp = c.open_sftp()
            with sftp.open('/etc/xui/core/config.json', 'w') as file:
                file.write(json.dumps(compiled['json']))
            with sftp.open('/etc/systemd/system/xray.service', 'w') as file:
                file.write('[Unit]\nDescription=Xray Service\nAfter=network.target\n[Service]\nType=simple\nExecStart=/usr/bin/env -u xray.location.confdir -u XRAY_LOCATION_CONFDIR -- ' + core + ' run -config /etc/xui/core/config.json\nRestart=on-failure\n[Install]\nWantedBy=multi-user.target\n')
            sftp.close()
            remote(c, 'systemctl daemon-reload; systemctl start xray xnode-agent')
            save(out / ('node-' + str(index) + '-push-task.json'), old.task(base, request(base, 'POST', '/nodes/' + n['node_id'] + '/push', {})))
            empty = record(n, 'node-' + str(index) + '-empty', [])
            if index == 0:
                browse('partial-success-empty')
            for client_id, port, marker in zip(n['client_ids'], n['socks_ports'], n['markers']):
                cl = next(cl for cl in f['clients'] if cl['id'] == client_id)
                config = {'log': {'loglevel': 'warning'}, 'inbounds': [{'listen': '127.0.0.1', 'port': port, 'protocol': 'socks', 'settings': {'auth': 'noauth'}}], 'outbounds': [{'protocol': 'vless', 'settings': {'vnext': [{'address': profile['host'], 'port': n['vless_port'], 'users': [{'id': cl['vless_uuid'], 'encryption': 'none'}]}]}, 'streamSettings': {'network': 'raw', 'security': 'none'}}]}
                file = out / ('client-' + str(port) + '.json')
                save(file, config)
                log = (out / ('client-' + str(port) + '.log')).open('wb')
                logs.append(log)
                clients.append(subprocess.Popen([str(Path(a.core_binary).resolve()), 'run', '-config', str(file)], stdout=log, stderr=subprocess.STDOUT))
                time.sleep(1)
                flows.append(old.socks(port, '127.0.0.1', f['target_port'], marker))
            held = record(n, 'node-' + str(index) + '-held', n['client_ids'], empty['observation']['received_at'])
            assert all(not flow.stop.is_set() for flow in flows[-2:]), 'both genuine streams must span saved observation'
            save(out / ('node-' + str(index) + '-flow-at-observation.json'), [{'marker': marker, 'started': flow.started, 'heartbeat_roundtrips': flow.beats, 'observed_at': held['observation']['xray_online']['value']['observed_at']} for marker, flow in zip(n['markers'], flows[-2:])])
            # Exact Node metadata freeze stops successful background receptions;
            # it is setup outside GET windows, not a change to production polling.
            request(base, 'PATCH', '/nodes/' + n['node_id'], {'ssh_port': 1})
            if index == 1:
                browse('first-real-union', 'live')
            close_flows()
            remote(c, 'systemctl stop xnode-agent xray; mkdir -p ' + q(root + '/node-' + str(index)))
            for path in trees:
                remote(c, 'mkdir -p ' + q(root + '/node-' + str(index) + str(Path(path).parent)) + '; mv ' + q(path) + ' ' + q(root + '/node-' + str(index) + path))
        fault_baseline = old.database_image(db)
        save(out / 'fault-before-full-db.json', fault_baseline)
        expected = browse('actual-read-error-recovery', 'failure-recovery')
        fault_after = old.database_image(db)
        save(out / 'fault-after-full-db.json', fault_after)
        assert fault_after == fault_baseline, 'real timestamp read fault restores exact original stored bytes and all logical DB state'
        baseline = old.database_image(db)
        save(out / 'get-before-full-db.json', baseline)
        browse('static-read', 'static')
        after = old.database_image(db)
        save(out / 'get-after-full-db.json', after)
        assert after == baseline, 'all DB schema/tables/rows/columns/BLOBs equal across pure GET window'
        stop()
        start('same-db-key-reopened')
        reopened = browse('reopened', 'reopened')
        assert [d['observation'] for d in reopened] == [d['observation'] for d in expected]
        assert [d['read_at'] for d in reopened] != [d['read_at'] for d in expected]
        assert old.database_image(db) == baseline
        markers = remote(c, 'cat ' + q(root + '/markers.jsonl'))
        (out / 'target-markers.jsonl').write_bytes(markers)
        assert [json.loads(line)['marker'] for line in markers.splitlines()] == [m for n in nodes for m in n['markers']]
        save(out / 'flow-lifecycle.json', [{'started': flow.started, 'closed': flow.closed, 'heartbeat_roundtrips': flow.beats} for flow in flows])
        save(out / 'result.json', {'nodes': nodes, 'union': sorted(node_sets[0] | node_sets[1]), 'default_poll_seconds': 30, 'same_db_key': True, 'get_full_db_equal': True, 'background_writes': 'original Node metering and Controller polling; successful receptions explicitly stopped before static GET windows via Node SSH metadata', 'topology': 'one existing VM; two genuine independently initialized Node state/source instances used serially, observations at different times, no simultaneous two-VM claim', 'limits': 'identity observations, not people/devices/IP/connections/current global online; existing protocol/generation tests reused by version'})
    finally:
        close_flows()
        stop()
        for port in [f['http_port'], *[p for n in f['nodes'] for p in n['socks_ports']]]:
            with socket.socket() as test:
                test.setsockopt(socket.SOL_SOCKET, socket.SO_REUSEADDR, 1)
                test.bind(('127.0.0.1', port))
        save(out / 'processes.json', processes)
        for log in logs:
            log.close()
        if backup:
            remote(c, 'systemctl stop xnode-agent xray; if [ -f ' + q(root + '/target.pid') + ' ]; then kill "$(cat ' + q(root + '/target.pid') + ')"; fi; mkdir -p ' + q(root + '/completed'))
            # Preserve only this run's remaining resources before exact restore.
            for path in moved:
                remote(c, 'if [ -e ' + q(path) + ' ] || [ -L ' + q(path) + ' ]; then mkdir -p ' + q(root + '/completed' + str(Path(path).parent)) + '; mv ' + q(path) + ' ' + q(root + '/completed' + path) + '; fi; if [ -e ' + q(root + '/backup' + path) + ' ] || [ -L ' + q(root + '/backup' + path) + ' ]; then mv ' + q(root + '/backup' + path) + ' ' + q(path) + '; fi')
            restored_manifest = remote(c, manifest)
            restored_trees = remote(c, tree_check)
            (out / 'vm-restored-before-start-eight.sha256').write_bytes(restored_manifest)
            (out / 'vm-restored-before-start-trees.json').write_bytes(restored_trees)
            assert restored_manifest == original_manifest and restored_trees == original_trees
            remote(c, 'systemctl daemon-reload; systemctl start xray xnode-agent')
            final = remote(c, 'systemctl show xray xnode-agent --property=ActiveState,SubState,UnitFileState,MainPID; ss -lntup; findmnt -rn -o TARGET,SOURCE,FSTYPE,OPTIONS')
            (out / 'vm-restored.txt').write_bytes(final)
            assert remote(c, 'findmnt -rn -o TARGET,SOURCE,FSTYPE,OPTIONS') == mounts
            assert final.count(b'ActiveState=active') == 2 and final.count(b'UnitFileState=enabled') == 2
            for pid in preserved_pids:
                remote(c, 'kill -0 ' + pid)
            ports = remote(c, 'ss -lntu').decode()
            for port in [f['target_port'], *[n[k] for n in nodes for k in ['api_port', 'vless_port']]]:
                assert ':' + str(port) + ' ' not in ports, port
            preserved = ['completed', *['node-' + str(i) for i in range(len(nodes))], 'target.py', 'target.log', 'markers.jsonl']
            existing = [name for name in preserved if remote(c, 'if [ -e ' + q(root + '/' + name) + ' ]; then echo present; fi').strip()]
            remote(c, 'tar -C ' + q(root) + ' -czf ' + q(root + '/new-runs.tar.gz') + ' ' + ' '.join(map(q, existing)))
            sftp = c.open_sftp()
            sftp.get(root + '/new-runs.tar.gz', str(out / 'vm-new-runs.tar.gz'))
            sftp.close()
            # This exact temporary run has been retained locally. Original and
            # older evidence trees are already restored and never removed here.
            remote(c, 'rm -rf -- ' + q(root))
            save(out / 'resource-closeout.json', {'vm': profile['host'], 'eight_stopped_files_equal': True, 'full_tree_bytes_metadata_equal': True, 'original_services_active_enabled': True, 'mounts_equal': True, 'temporary_vm_root_removed_after_local_preservation': root, 'new_ports_exited': True, 'controller_processes': processes, 'local_archives': ['vm-originals.tar.gz', 'vm-new-runs.tar.gz'], 'control_returned_to': 'PM16-2079'})
        c.close()


if __name__ == '__main__':
    main()
