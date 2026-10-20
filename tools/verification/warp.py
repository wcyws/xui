#!/usr/bin/env python3
"""Normal WARP proof materials. All originals stay in a fresh restricted run.

First seam (local only): production Controller/migrations -> normal WARP HTTP
consumer -> typed Save -> CompileFrozen/BuildNodeIR/complete CompileNode JSON ->
pinned official Core -> original VLESS identity -> trace/direct control.
No final server JSON edits, host routing, daemon or account retry.
This first stage does not establish browser/Push/Node accounting or restrictions.

remote-seam is a separate PM-executed entrypoint for the frozen resource
manifest. It retains its private tmpfs until verified preservation and an
explicit owner ACK; it never invokes a service bridge or service control.
"""
import argparse
import base64
import copy
import hashlib
import json
import os
from pathlib import Path
import shlex
import select
import socket
import sqlite3
import subprocess
import sys
import tarfile
import time
import urllib.error
import urllib.parse
import urllib.request
import uuid

CORE_SHA256 = '64d46afb80adea1bf97a0d467e83f4a9ac1ebd0995891e84bca3f1a1d1affb1d'


def write(path, value):
    path = Path(path)
    data = value if isinstance(value, bytes) else (json.dumps(value, indent=2) + '\n').encode()
    path.write_bytes(data)
    path.chmod(0o600)


def read_private(path):
    path = Path(path)
    if path.stat().st_mode & 0o077:
        raise RuntimeError('account file must be owner-only')
    return json.loads(path.read_text())


def request(base, method, path, body=None):
    data = None if body is None else json.dumps(body).encode()
    req = urllib.request.Request(base + '/api/v1' + path, data=data, method=method,
                                 headers={'Content-Type': 'application/json'})
    try:
        with urllib.request.urlopen(req, timeout=25) as response:
            envelope = json.load(response)
    except urllib.error.HTTPError as error:
        raise RuntimeError(f'{method} API: HTTP {error.code}') from None
    if not envelope.get('ok'):
        raise RuntimeError('API returned failure')
    return envelope['data']


def wait_port(port, process):
    # Bounded process readiness only; no business request or upstream retries.
    deadline = time.monotonic() + 15
    while time.monotonic() < deadline:
        if process.poll() is not None:
            raise RuntimeError('process exited before readiness; see restricted log')
        try:
            with socket.create_connection(('127.0.0.1', port), timeout=.2):
                return
        except OSError:
            time.sleep(.1)
    raise RuntimeError('process did not open expected port')


def start(command, log, processes, cwd):
    handle = open(log, 'wb')
    Path(log).chmod(0o600)
    process = subprocess.Popen(command, cwd=cwd, stdout=handle, stderr=subprocess.STDOUT)
    handle.close()
    processes.append(process)
    write(Path(cwd) / 'processes.json', [{'pid': child.pid, 'command': child.args} for child in processes])
    return process


def client_config(port, entry, identity):
    # This is an independent normal Core *client*, never a replacement server
    # renderer or an edit of the compiled server artifact.
    return {'log': {'loglevel': 'warning'},
            'inbounds': [{'listen': '127.0.0.1', 'port': port, 'protocol': 'socks',
                          'settings': {'auth': 'noauth', 'udp': True}}],
            'outbounds': [{'protocol': 'vless', 'settings': {'vnext': [
                {'address': '127.0.0.1', 'port': entry,
                 'users': [{'id': identity, 'encryption': 'none'}]}]},
                'streamSettings': {'network': 'tcp', 'security': 'none'}}]}


def trace(core, run, cfg, label, entry, identity, processes):
    client_file = run / (label + '-client.json')
    write(client_file, client_config(cfg['client_port'], entry, identity))
    process = start([core, 'run', '-c', str(client_file)], run / (label + '-client.log'), processes, run)
    try:
        wait_port(cfg['client_port'], process)
        observed = subprocess.run(['curl', '--silent', '--show-error', '--fail', '--max-time', '25',
                                   '--noproxy', '', '--socks5-hostname', f'127.0.0.1:{cfg["client_port"]}',
                                   cfg['trace_url']], capture_output=True)
        write(run / (label + '-trace.txt'), observed.stdout)
        write(run / (label + '-curl.stderr'), observed.stderr)
        if observed.returncode:
            raise RuntimeError(label + ' new connection failed; restricted trace/log retained')
        values = dict(line.split('=', 1) for line in observed.stdout.decode().splitlines() if '=' in line)
        return values
    finally:
        process.terminate()
        process.wait(timeout=5)


def seam(args):
    cfg = json.loads(Path(args.input).read_text())
    core = str(Path(args.core).resolve())
    controller = str(Path(args.controller).resolve())
    if hashlib.sha256(Path(core).read_bytes()).hexdigest() != CORE_SHA256:
        raise RuntimeError('Core differs from pinned official linux64 binary')
    version = subprocess.check_output([core, 'version'], text=True)
    if '26.7.28' not in version or '5ca6f4b' not in version:
        raise RuntimeError('Core version mismatch')
    run = Path(args.out).resolve()
    run.mkdir(mode=0o700, parents=True, exist_ok=False)
    write(run / 'input.json', cfg)
    write(run / 'expected.json', {'direct_warp': 'off', 'tunnel_warp': 'on',
                                 'no_kernel_tun': True, 'domain_strategy': 'ForceIPv4v6',
                                 'source': cfg['source']})
    processes = []
    result = {'stage': 'local-compiler-core-seam', 'success': False,
              'browser_push_node_accounting_proven': False, 'remote_instances': []}
    try:
        for port in (cfg['controller_port'], cfg['direct_port'], cfg['warp_port'], cfg['api_port'], cfg['client_port']):
            with socket.socket() as probe:
                probe.bind(('127.0.0.1', port))
        write(run / 'controller.key', base64.b64encode(os.urandom(32)))
        write(run / 'controller.json', {'database': {'path': str(run / 'controller.db')},
              'http': {'enabled': True, 'bind_address': '127.0.0.1', 'port': cfg['controller_port']},
              'https': {'enabled': False}, 'secret_codec': {'key_file': str(run / 'controller.key')}})
        process = start([controller, '-config', str(run / 'controller.json')], run / 'controller.log', processes, run)
        wait_port(cfg['controller_port'], process)
        base = f'http://127.0.0.1:{cfg["controller_port"]}'
        credential = request(base, 'POST', '/credentials', {'name': cfg['name']+'-local-unused',
                    'type': 'password', 'username': 'unused', 'secret': str(uuid.uuid4())})
        node = request(base, 'POST', '/nodes', {'alias': cfg['name'], 'host': '127.0.0.1',
                    'port': 9, 'credential': credential['id']})
        node_id = node['ID']
        identity = str(uuid.uuid4())
        client_id = cfg['name']+'-client'
        request(base, 'POST', '/clients', {'id': client_id, 'name': cfg['name'],
                'email': cfg['name']+'@example.test', 'vless_uuid': identity,
                'hy2_auth': str(uuid.uuid4()), 'xray_user_stat_identity': cfg['name']+'-stat'})
        if cfg['source'] == 'import':
            account = read_private(args.account)
            parameters = request(base, 'POST', '/warp/import',
                {key: account[key] for key in ('device_id', 'access_token', 'private_key')})
            assert all(parameters['account'][key] == account[key] for key in ('device_id', 'access_token', 'private_key'))
        elif cfg['source'] == 'generate':
            parameters = request(base, 'POST', '/warp/generate', {})
        else:
            raise RuntimeError('source must be generate or import')
        write(run / 'parameters.json', parameters)
        write(run / 'account.json', parameters['account'])
        wg = parameters['wireguard']
        assert wg['private_key'] == parameters['account']['private_key']
        assert wg['reserved'] == parameters['account']['client_id']
        assert wg['no_kernel_tun'] is True and wg['domain_strategy'] == 'ForceIPv4v6'
        inbounds = []
        for label in ('direct', 'warp'):
            inbounds.append({'id': label+'-in', 'tag': cfg['name']+'-'+label+'-in', 'protocol': 'vless',
                'listen': '127.0.0.1', 'port': cfg[label+'_port'], 'default_outbound_id': label+'-out',
                'protocol_config': {'decryption': 'none'}, 'transport': {'Kind': 'raw', 'Raw': {}},
                'security': {'Kind': 'none'}})
        patch = {'inbounds': inbounds,
                 'outbounds': [{'id': 'direct-out', 'tag': cfg['name']+'-direct', 'protocol': 'freedom', 'freedom': cfg['direct_freedom']},
                               {'id': 'warp-out', 'tag': cfg['name']+'-warp', 'protocol': 'wireguard', 'wireguard': wg}],
                 'core': {'core_type': 'xray', 'target_version': '26.7.28', 'api_address': f'127.0.0.1:{cfg["api_port"]}'}}
        write(run / 'patch.json', patch)
        request(base, 'PATCH', '/nodes/'+node_id+'/draft', patch)
        request(base, 'POST', '/clients/'+urllib.parse.quote(client_id, safe='')+'/assign',
                {'node_id': node_id, 'inbound_ids': ['direct-in', 'warp-in'], 'enabled': True})
        compiled = request(base, 'POST', '/nodes/'+node_id+'/draft/compile', {})
        write(run / 'compiled-response.json', compiled)
        assert compiled['json'] == compiled['config']
        settings = next(row['settings'] for row in compiled['json']['outbounds'] if row['tag'] == cfg['name']+'-warp')
        assert settings['noKernelTun'] is True and settings['domainStrategy'] == 'ForceIPv4v6'
        assert settings['secretKey'] == wg['private_key'] and settings['address'] == wg['addresses']
        assert settings['reserved'] == wg['reserved'] and settings['peers'][0]['endpoint'] == wg['peers'][0]['endpoint']
        # Only encode the complete value transported by CompileDraftResponse;
        # do not add log/settings/noKernelTun/routing to the final artifact.
        final = run / 'compiled.json'
        write(final, compiled['json'])
        original_hash = hashlib.sha256(final.read_bytes()).hexdigest()
        checked = subprocess.run([core, 'run', '-test', '-c', str(final)], capture_output=True)
        write(run / 'core-config-test.log', checked.stdout+checked.stderr)
        if checked.returncode:
            raise RuntimeError('official Core rejected complete compiler artifact')
        result.update({'node_id': node_id, 'compiled_sha256': original_hash,
                       'same_response_association': True, 'core_config_test': True})
        if not args.prepare_only:
            server = start([core, 'run', '-c', str(final)], run / 'core.log', processes, run)
            wait_port(cfg['warp_port'], server)
            direct = trace(core, run, cfg, 'direct', cfg['direct_port'], identity, processes)
            result['direct_warp'] = direct.get('warp')
            result['userspace'] = 'Using gVisor TUN' in (run / 'core.log').read_text()
            assert direct.get('warp') == 'off'
            tunnel = trace(core, run, cfg, 'warp', cfg['warp_port'], identity, processes)
            assert direct.get('warp') == 'off' and tunnel.get('warp') == 'on'
            assert 'Using gVisor TUN' in (run / 'core.log').read_text()
            assert hashlib.sha256(final.read_bytes()).hexdigest() == original_hash
            result.update({'direct_warp': direct['warp'], 'tunnel_warp': tunnel['warp'], 'userspace': True})
        result['success'] = True
        result['network_exercised'] = not args.prepare_only
    except Exception as error:
        # Sensitive responses/errors stay out of stdout and the safe summary.
        result['failure_type'] = type(error).__name__
        write(run / 'failure.txt', str(error).encode())
        raise
    finally:
        for process in reversed(processes):
            if process.poll() is None:
                process.terminate()
                process.wait(timeout=10)
        result['local_processes_stopped'] = all(process.poll() is not None for process in processes)
        result['processes'] = [{'pid': process.pid, 'exit_code': process.poll()} for process in processes]
        write(run / 'result-safe.json', result)
        print(json.dumps(result), flush=True)


def browser_oracle(fixture, document):
    """Independent literal oracle for this declared RAW/VLESS/WG fixture.

    Built from the pre-Compile fixture and source preparation, never from a
    Compile response. It is verification data, never a server configuration.
    """
    sockopt = dict(mark=0, tcpFastOpen=None, tproxy='', acceptProxyProtocol=False,
                   domainStrategy='', dialerProxy='', tcpKeepAliveInterval=0,
                   tcpKeepAliveIdle=0, tcpCongestion='', tcpWindowClamp=0,
                   tcpMaxSeg=0, penetrate=False, tcpUserTimeout=0, v6only=False,
                   interface='', tcpMptcp=False, customSockopt=None,
                   addressPortStrategy='', happyEyeballs=None, trustedXForwardedFor=None)
    mux = dict(enabled=False, concurrency=0, xudpConcurrency=0, xudpProxyUDP443='reject')
    inbound_rows = sorted(document['inbounds'], key=lambda r: (r['tag'], r['id'], r['port']))
    outbound_rows = sorted(document['outbounds'], key=lambda r: (r['tag'], r['id']))
    api = document['core']['api_address']; host, port = api.rsplit(':', 1)
    wire = {'api': {'tag': 'xui-api', 'services': ['StatsService', 'HandlerService']},
            'inbounds': [{'tag': 'xui-api', 'listen': host, 'port': int(port), 'protocol': 'dokodemo-door',
                          'settings': {'address': host, 'network': 'tcp'}}],
            'outbounds': [], 'routing': {'rules': [{'type': 'field', 'inboundTag': ['xui-api'], 'outboundTag': 'xui-api'}]},
            'policy': {'levels': {'0': {'statsUserUplink': True, 'statsUserDownlink': True, 'statsUserOnline': True}},
                       'system': dict(statsInboundUplink=True, statsInboundDownlink=True, statsOutboundUplink=True, statsOutboundDownlink=True)},
            'stats': {}, 'log': {'loglevel': 'info'}}
    trace = {'node': {fixture['node_id']: ['']}, 'inbound': {}, 'outbound': {}, 'client': {fixture['client_id']: []}}
    bindings = []
    for index, row in enumerate(inbound_rows, 1):
        wire['inbounds'].append({'listen': row['listen'], 'port': row['port'], 'tag': row['tag'], 'protocol': 'vless',
              'settings': {'clients': [{'id': fixture['uuid'], 'email': fixture['stat']}], 'decryption': 'none'},
              'streamSettings': {'network': 'tcp', 'security': 'none', 'tcpSettings': {}, 'sockopt': copy.deepcopy(sockopt), 'finalmask': {}}})
        tag = next(r['tag'] for r in outbound_rows if r['id'] == row['default_outbound_id'])
        wire['routing']['rules'].append({'type': 'field', 'inboundTag': [row['tag']], 'outboundTag': tag})
        trace['inbound'][row['id']] = [f'/inbounds/{index}']
        trace['client'][fixture['client_id']].append(f'/inbounds/{index}/settings/clients/0')
        bindings.append({'ServiceIDs': None, 'InboundID': row['id'], 'Tag': row['tag'], 'Protocol': 'vless', 'ClientIDs': [fixture['client_id']]})
    identities = []
    for index, row in enumerate(outbound_rows):
        settings = {}
        if row['protocol'] == 'wireguard':
            wg = row['wireguard']
            settings = {'secretKey': wg['private_key'], 'address': wg['addresses'], 'peers': [
                {'endpoint': peer['endpoint'], 'publicKey': peer['public_key'], **({'preSharedKey': peer['pre_shared_key']} if peer.get('pre_shared_key') else {})} for peer in wg['peers']]}
            for source, target in [('reserved', 'reserved'), ('mtu', 'mtu'), ('no_kernel_tun', 'noKernelTun'), ('domain_strategy', 'domainStrategy')]:
                if wg.get(source): settings[target] = wg[source]
        else:
            assert row['protocol'] == 'freedom', 'oracle fixture supports only the declared protocols'
            rules = row['freedom'].get('final_rules')
            if rules:
                settings['finalRules'] = [{**{key: value for key, value in r.items() if key != 'port'},
                    'port': ','.join(str(v['from']) if v['from'] == v['to'] else str(v['from'])+'-'+str(v['to']) for v in r['port'])} for r in rules]
        wire['outbounds'].append({'tag': row['tag'], 'protocol': row['protocol'], 'settings': settings,
                                  'mux': copy.deepcopy(mux), 'streamSettings': {'sockopt': copy.deepcopy(sockopt)}})
        identities.append({'OutboundID': row['id'], 'Tag': row['tag'], 'Protocol': row['protocol']})
        trace['outbound'][row['id']] = [f'/outbounds/{index}']
    referenced = {row['default_outbound_id'] for row in inbound_rows}
    findings = [{'severity': 'warning', 'code': 'validation.unreachable_outbound',
                 'message': 'outbound is not referenced by any inbound and is not an implicit default',
                 'object_id': row['id'], 'object_type': 'outbound', 'path': 'outbounds[id='+row['id']+']'}
                for row in outbound_rows if row['protocol'] == 'wireguard' and row['id'] not in referenced]
    return {'service_identities': None, 'relay_outbounds': None, 'node_id': fixture['node_id'], 'core_type': 'xray',
            'target_version': '26.7.28', 'api_address': api, 'config': wire, 'json': copy.deepcopy(wire),
            'client_identities': [{'ClientID': fixture['client_id'], 'CoreEmail': fixture['stat']}],
            'inbound_bindings': bindings, 'outbound_identities': identities, 'warnings': None,
            'validation': {'valid': True, 'findings': findings}, 'trace': trace}


def browser_snapshot(database, run, label):
    # Transplant of controller-recovery.py Proof.db_snapshot. Include SQLite's
    # sequence table too; deterministic row ordering only changes the evidence.
    destination = run / ('db-'+label+'.sqlite')
    with sqlite3.connect('file:'+str(database)+'?mode=ro', uri=True) as source, sqlite3.connect(destination) as target:
        source.backup(target)
    destination.chmod(0o600)
    with sqlite3.connect(destination) as db:
        value = {'schema': db.execute('SELECT type,name,tbl_name,sql FROM sqlite_schema ORDER BY type,name').fetchall(), 'tables': {}}
        for (table,) in db.execute("SELECT name FROM sqlite_schema WHERE type='table' ORDER BY name"):
            columns = [r[1] for r in db.execute('PRAGMA table_info("'+table+'")')]
            records = [[{'blob_base64': base64.b64encode(v).decode()} if isinstance(v, bytes) else v for v in row]
                       for row in db.execute('SELECT * FROM "'+table+'"')]
            records.sort(key=lambda row: json.dumps(row, sort_keys=True))
            value['tables'][table] = {'columns': columns, 'rows': records}
    write(run/('db-'+label+'.json'), value)
    return value


def local_browser(args):
    cfg = read_private(args.input)
    run = Path(args.out).resolve();run.mkdir(mode=0o700, parents=True, exist_ok=False)
    controller = str(Path(args.controller).resolve())
    write(run/'input.json', cfg);write(run/'controller.key', base64.b64encode(os.urandom(32)))
    database = run/'controller.db'
    write(run/'controller.json', {'database': {'path': str(database)}, 'http': {'enabled': True, 'bind_address': '127.0.0.1', 'port': cfg['controller_port']},
                                'https': {'enabled': False}, 'secret_codec': {'key_file': str(run/'controller.key')}})
    processes = []; browser_processes = []; audit = []; result = {'success': False, 'remote_execution': False}
    key_hash = hashlib.sha256((run/'controller.key').read_bytes()).hexdigest()
    def launch(label):
        process = start([controller, '-config', str(run/'controller.json')], run/(label+'.log'), processes, run)
        wait_port(cfg['controller_port'], process);return process
    def stop(process):
        if process.poll() is None: process.terminate();process.wait(timeout=15)
    def unchanged(before, after):
        assert before == after, 'pure phase changed database; inspect restricted complete snapshots'
    try:
        with socket.socket() as probe: probe.bind(('127.0.0.1', cfg['controller_port']))
        first = launch('controller-first');base = f'http://127.0.0.1:{cfg["controller_port"]}'
        credential = request(base, 'POST', '/credentials', {'name': cfg['name']+'-unused-local', 'type': 'password', 'username': 'unused', 'secret': str(uuid.uuid4())})
        node = request(base, 'POST', '/nodes', {'alias': cfg['name'], 'host': '127.0.0.1', 'port': 9, 'credential': credential['id']})
        other = request(base, 'POST', '/nodes', {'alias': cfg['name']+'-other', 'host': '127.0.0.1', 'port': 9, 'credential': credential['id']})
        request(base, 'GET', '/nodes/'+other['ID']+'/draft')
        fixture = {'node_id': node['ID'], 'other_node_id': other['ID'], 'client_id': cfg['name']+'-client', 'uuid': str(uuid.uuid4()), 'stat': cfg['name']+'-stat'}
        request(base, 'POST', '/clients', {'id': fixture['client_id'], 'name': cfg['name'], 'email': cfg['name']+'@example.test', 'vless_uuid': fixture['uuid'], 'hy2_auth': str(uuid.uuid4()), 'xray_user_stat_identity': fixture['stat']})
        old_wg = {'private_key': base64.b64encode(bytes(range(32))).decode(), 'addresses': ['172.16.0.7/32'],
                  'peers': [{'endpoint': '127.0.0.1:9', 'public_key': base64.b64encode(bytes(range(32,64))).decode()}],
                  'reserved': 'BwgJ', 'mtu': 1281, 'interface': 'preserved-interface', 'workers': 7}
        patch = {'inbounds': [{'id': arm+'-in', 'tag': cfg['name']+'-'+arm+'-in', 'protocol': 'vless', 'listen': '127.0.0.1', 'port': cfg[arm+'_port'],
                    'default_outbound_id': 'direct-out' if arm == 'direct' else 'outbound-2', 'protocol_config': {'decryption': 'none'},
                    'transport': {'Kind': 'raw', 'Raw': {}}, 'security': {'Kind': 'none'}} for arm in ('direct','warp')],
                 'outbounds': [{'id': 'direct-out', 'tag': cfg['name']+'-direct', 'protocol': 'freedom', 'freedom': cfg['direct_freedom']},
                               {'id': 'outbound-2', 'tag': cfg['name']+'-ordinary-wg', 'protocol': 'wireguard', 'wireguard': old_wg}],
                 'core': {'core_type': 'xray', 'target_version': '26.7.28', 'api_address': f'127.0.0.1:{cfg["api_port"]}'},
                 'raw_patch': {'present': True, 'value': {'log': {'loglevel': 'info'}}}}
        saved = request(base, 'PATCH', '/nodes/'+fixture['node_id']+'/draft', patch)
        request(base, 'POST', '/clients/'+fixture['client_id']+'/assign', {'node_id': fixture['node_id'], 'inbound_ids': ['direct-in','warp-in'], 'enabled': True})
        # Declared independent nonzero history fixture, before the first audit.
        # Runtime accounting increments are a later real Node stage.
        with sqlite3.connect(database) as db:
            db.execute('INSERT INTO node_quota_policies(node_id,quota_bytes,mode) VALUES(?,?,?)', (fixture['node_id'], 987654321, 'sum_in_out'))
            db.execute('INSERT INTO client_quota_policies(client_id,quota_bytes,enabled) VALUES(?,?,?)', (fixture['client_id'], 876543219, 1))
            db.execute('INSERT INTO client_traffic_usage VALUES(?,?,?,?,?,?)', (fixture['client_id'],93,17,9,2,'2026-10-01T01:02:03Z'))
            db.execute('INSERT INTO client_contribution_watermarks VALUES(?,?,?,?,?,?,?)', (fixture['node_id'],fixture['client_id'],93,17,'persisted_node_counters','2026-10-01T01:02:03Z','2026-10-01T01:02:04Z'))
            db.execute('INSERT INTO client_contribution_history(node_id,client_id,uplink_delta,downlink_delta,source,source_updated_at,received_at) VALUES(?,?,?,?,?,?,?)',
                       (fixture['node_id'],fixture['client_id'],93,17,'persisted_node_counters','2026-10-01T01:02:03Z','2026-10-01T01:02:04Z'))
            historical = {'schema_version': 'snapshot.xui/v1', **{name: {'value': value, 'duration_ns': 0, 'error': 'declared historical fixture'}
                          for name,value in [('system',{}),('xray',{}),('running_config',None),('certificates',[])]},
                          'traffic': {'duration_ns': 0, 'error': None, 'value': {'node_id': fixture['node_id'], 'source': 'persisted_node_counters',
                                      'node': {'inbound_total': 193, 'outbound_total': 117, 'cycle_usage': 31, 'updated_at': '2026-10-01T01:02:03Z'},
                                      'clients': [], 'inbounds': [], 'outbounds': []}}}
            historical_raw = json.dumps({'type': 'response', 'request_id': 'declared-history-fixture', 'ok': True, 'data': historical}).encode()
            db.execute('INSERT INTO node_observations VALUES(?,?,?)', (fixture['node_id'],'2026-10-01T01:02:04.000000000Z',historical_raw))
            db.execute('INSERT INTO node_traffic_history(node_id,received_at,raw) VALUES(?,?,?)', (fixture['node_id'],'2026-10-01T01:02:04.000000000Z',historical_raw))
        fixture['document'] = saved['document'];write(run/'fixture.json', fixture)
        baseline_oracle = browser_oracle(fixture, fixture['document']);write(run/'baseline-oracle.json', baseline_oracle)
        last = browser_snapshot(database, run, 'prepared-fixture')
        browser_input = {**cfg, 'base_url': base, 'node_id': fixture['node_id'], 'out': str(run/'browser'),
                         'baseline_oracle': str(run/'baseline-oracle.json'), 'expected_compile': str(run/'saved-oracle.json'),
                         'route_inbound_id': 'warp-in'}
        write(run/'browser-input.json', browser_input)
        expected_document = None
        def browser(mode):
            nonlocal last, expected_document
            command = ['node', str(Path(__file__).with_name('warp.browser.mjs').resolve()), '--input', str(run/'browser-input.json'),
                       '--module', args.module, '--chrome', args.chrome, '--mode', mode, '--coordinated', 'true']
            if args.account: command += ['--account', str(Path(args.account).resolve())]
            if mode == 'reread': command += ['--oracle', str(run/'saved-oracle.json')]
            with (run/('browser-'+mode+'.stderr')).open('wb') as log:
                child = subprocess.Popen(command, stdin=subprocess.PIPE, stdout=subprocess.PIPE, stderr=log, text=True, bufsize=1)
                browser_processes.append(child)
                while True:
                    assert select.select([child.stdout], [], [], 90)[0], 'browser checkpoint deadline exceeded'
                    line = child.stdout.readline()
                    if not line: break
                    with (run/('browser-'+mode+'.stdout')).open('a') as output: output.write(line)
                    if not line.startswith('{'): continue
                    event = json.loads(line)
                    if 'checkpoint' not in event: continue
                    label = mode+'-'+event['checkpoint'];current = browser_snapshot(database, run, label)
                    if event['checkpoint'] == 'prepared':
                        unchanged(last, current)
                        parameters = read_private(run/'browser'/'parameters.json');wg = parameters['wireguard']
                        assert wg['private_key'] == parameters['account']['private_key'] and wg['reserved'] == parameters['account']['client_id'], 'source association differs'
                        expected_document = copy.deepcopy(fixture['document'])
                        new = copy.deepcopy(expected_document['outbounds'][1]);new.update(id='outbound-1', tag=cfg['tag'], protocol='wireguard', wireguard=wg)
                        expected_document['outbounds'].append(new)
                        next(r for r in expected_document['inbounds'] if r['id'] == 'warp-in')['default_outbound_id'] = 'outbound-1'
                        write(run/'expected-document.json', expected_document)
                        write(run/'saved-oracle.json', browser_oracle(fixture, expected_document))
                        write(run/'oracle-seal.json', {name: hashlib.sha256((run/name).read_bytes()).hexdigest() for name in ['baseline-oracle.json','saved-oracle.json','expected-document.json']})
                    elif event['checkpoint'] == 'saved':
                        assert last['schema'] == current['schema']
                        old_rows = last['tables']['node_drafts'];new_rows = current['tables']['node_drafts'];cols = old_rows['columns']
                        before = next(r for r in old_rows['rows'] if r[cols.index('node_id')] == fixture['node_id'])
                        after = next(r for r in new_rows['rows'] if r[cols.index('node_id')] == fixture['node_id'])
                        changed = {key for key,a,b in zip(cols,before,after) if a != b}
                        assert changed == {'document','draft_version','updated_at'}, 'Save changed unexpected Draft columns'
                        assert after[cols.index('draft_version')] == before[cols.index('draft_version')]+1
                        assert json.loads(after[cols.index('document')]) == expected_document, 'saved Document differs from presealed typed expectation'
                        normalized = copy.deepcopy(current);target = next(r for r in normalized['tables']['node_drafts']['rows'] if r[cols.index('node_id')] == fixture['node_id'])
                        for key in changed: target[cols.index(key)] = before[cols.index(key)]
                        unchanged(last, normalized)
                    else: unchanged(last, current)
                    audit.append({'phase': label, 'passed': True, 'allowed_write': event['checkpoint'] == 'saved'})
                    last = current;child.stdin.write('continue\n');child.stdin.flush()
                assert child.wait(timeout=10) == 0, 'normal browser stage failed; restricted logs retained'
        browser('prepare-save')
        stop(first);after_stop = browser_snapshot(database, run, 'first-stopped');unchanged(last, after_stop);last = after_stop
        second = launch('controller-second');assert second.pid != first.pid
        assert hashlib.sha256((run/'controller.key').read_bytes()).hexdigest() == key_hash
        browser('reread');stop(second)
        unchanged(last, browser_snapshot(database, run, 'second-stopped'))
        result.update(success=True, controller_pids=[first.pid,second.pid], new_profile_each_stage=True, full14_presealed=True,
                      snapshots=len(audit)+3, audit=audit, source=cfg['source'], network_push_accounting_proven=False)
    finally:
        for child in browser_processes:
            if child.poll() is None: child.terminate();child.wait(timeout=15)
        for process in reversed(processes): stop(process)
        result['local_processes_stopped'] = all(p.poll() is not None for p in processes+browser_processes)
        write(run/'result-safe.json', result);print(json.dumps(result), flush=True)


# The namespace identity checks below transplant the small, already used
# /proc PID/start/mount-namespace unit from tools/relay-proof/proof.py:26-43.
# Adaptation: this seam mounts the exact per-run root, uses its own cgroup,
# and never calls any service bridge or service-control command.
REMOTE_COMMON = r'''
import os,sys,json,hashlib,subprocess,time,signal,socket,tarfile,select
from pathlib import Path
os.umask(0o077)
root=Path(spec['root']);cg=Path(spec['new_cgroup'])
def identity(pid):
 p=Path('/proc')/str(pid)
 return {'pid':pid,'start':p.joinpath('stat').read_text().rsplit(')',1)[1].split()[19],
         'namespace':os.readlink(p/'ns/mnt'),'executable':os.readlink(p/'exe')}
def check_identity(want):
 got=identity(want['pid'])
 assert all(got[k]==want[k] for k in ['pid','start','namespace','executable']), 'PID identity changed'
 assert got['namespace']!=os.readlink('/proc/1/ns/mnt'), 'host namespace rejected'
 assert str(root).startswith('/run/xui-warp-2147/'), 'wrong run root'
 return got
def check_private(want):
 check_identity(want)
 assert os.readlink('/proc/self/ns/mnt')==want['namespace'], 'outside own namespace'
 mounts={line.split()[4]:line.split(' - ',1)[1].split()[0] for line in Path('/proc/self/mountinfo').read_text().splitlines()}
 assert mounts.get(str(root))=='tmpfs', 'exact private tmpfs missing'
 assert json.loads((root/'keeper.json').read_text())==want, 'keeper/root association differs'
def dump(name,value):
 (root/name).write_text(json.dumps(value,indent=2)+'\n');(root/name).chmod(0o600)
def digest(file):
 h=hashlib.sha256()
 with open(file,'rb') as source:
  for chunk in iter(lambda:source.read(1024*1024),b''):h.update(chunk)
 return h.hexdigest()
def used_ports(ports):
 found=[]
 for name in ['tcp','tcp6','udp','udp6']:
  for line in Path('/proc/net',name).read_text().splitlines()[1:]:
   cells=line.split();port=int(cells[1].rsplit(':',1)[1],16)
   if port in ports and (not name.startswith('tcp') or cells[3]=='0A'):found.append(port)
 return sorted(set(found))
def normal_state(check=True):
 # Read-only D-Bus properties; never invoke systemctl or a bridge.
 result={}
 for unit in normal:
  object_path='/org/freedesktop/systemd1/unit/'+unit.replace('-','_2d').replace('.','_2e')
  values={}
  for interface,prop in [('Unit','ActiveState'),('Service','MainPID')]:
   output=subprocess.check_output(['/usr/bin/busctl','--system','get-property','org.freedesktop.systemd1',object_path,'org.freedesktop.systemd1.'+interface,prop],text=True)
   values[prop]=json.loads(output.split(' ',1)[1])
  if check:assert values==normal[unit], 'normal service state differs'
  if check:assert Path('/proc',str(values['MainPID'])).exists(), 'normal service PID missing'
  result[unit]=values
 return result
def memory_available():
 return int(next(line.split()[1] for line in Path('/proc/meminfo').read_text().splitlines() if line.startswith('MemAvailable:')))*1024
def task_rss():
 total=0
 for pid in set(cg.joinpath('cgroup.procs').read_text().split()):
  try:
   for line in Path('/proc',pid,'status').read_text().splitlines():
    if line.startswith('VmRSS:'):total+=int(line.split()[1])*1024
  except FileNotFoundError:pass
 return total
def owns_listener(pid,port):
 sockets=set()
 for file in Path('/proc',str(pid),'fd').iterdir():
  try:target=os.readlink(file)
  except FileNotFoundError:continue
  if target.startswith('socket:['):sockets.add(target[8:-1])
 for name in ['tcp','tcp6']:
  for line in Path('/proc/net',name).read_text().splitlines()[1:]:
   cells=line.split()
   if cells[3]=='0A' and int(cells[1].rsplit(':',1)[1],16)==port and cells[9] in sockets:return True
 return False
'''

REMOTE_BOOT = r'''
assert os.geteuid()==0, 'root execution required'
assert not root.parent.exists() and not root.exists(), 'new anchor already exists'
assert not cg.exists(), 'new cgroup already exists'
assert {'memory','pids'} <= set(cg.parent.joinpath('cgroup.subtree_control').read_text().split()), 'parent controllers unavailable'
mounts={line.split()[4]:line.split(' - ',1)[1].split()[0] for line in Path('/proc/self/mountinfo').read_text().splitlines()}
assert mounts.get('/sys/fs/cgroup')=='cgroup2', 'cgroup2 mount missing'
assert memory_available()>=spec['fresh_MemAvailable_minimum_bytes'], 'fresh memory gate failed'
assert not used_ports(ports), 'reserved task port occupied'
for tool in ['/usr/bin/unshare','/usr/bin/nsenter','/usr/bin/mount','/usr/bin/curl','/usr/bin/busctl','/usr/bin/python3']:
 assert os.access(tool,os.X_OK), 'required tool missing'
fs=os.statvfs('/run');assert fs.f_bavail*fs.f_frsize>=8192 and fs.f_favail>=4, 'anchor capacity insufficient'
before=normal_state()
cg.mkdir()
cg.joinpath('memory.max').write_text(str(spec['cgroup_memory_max_bytes']))
cg.joinpath('memory.swap.max').write_text('0')
cg.joinpath('pids.max').write_text(str(spec['cgroup_pids_max']))
assert cg.joinpath('memory.max').read_text().strip()==str(spec['cgroup_memory_max_bytes'])
assert cg.joinpath('memory.swap.max').read_text().strip()=='0'
assert cg.joinpath('pids.max').read_text().strip()==str(spec['cgroup_pids_max'])
# Charge all task descendants and their tmpfs writes to the new bounded group.
cg.joinpath('cgroup.procs').write_text(str(os.getpid()))
root.parent.mkdir(mode=0o700);root.mkdir(mode=0o700)
reader,writer=os.pipe()
keeper_code=common+''' + 'r"""' + r'''
try:
 subprocess.run(['/usr/bin/mount','-n','-t','tmpfs','-o','size='+str(spec['tmpfs_limit_bytes'])+',mode=0700,nosuid,nodev','tmpfs',str(root)],check=True,stdout=subprocess.DEVNULL,stderr=subprocess.DEVNULL)
 me=identity(os.getpid())
 assert me['namespace']!=os.readlink('/proc/1/ns/mnt'), 'private namespace missing'
 dump('keeper.json',me)
 os.write(writer,(json.dumps({'keeper':me,'normal_before':before})+'\n').encode());os.close(writer)
 signal.signal(signal.SIGTERM,lambda *_:sys.exit(0))
 while True:signal.pause()
except Exception as error:
 os.write(writer,(json.dumps({'setup_failure':type(error).__name__})+'\n').encode());sys.exit(1)
''' + '"""' + r'''
prefix='spec='+repr(spec)+'\nnormal='+repr(normal)+'\nports='+repr(ports)+'\nwriter='+str(writer)+'\nbefore='+repr(before)+'\n'
process=subprocess.Popen(['/usr/bin/unshare','--mount','--propagation','private','/usr/bin/python3','-B','-c',prefix+keeper_code],pass_fds=(writer,),stdin=subprocess.DEVNULL,stdout=subprocess.DEVNULL,stderr=subprocess.DEVNULL,start_new_session=True)
os.close(writer)
if not select.select([reader],[],[],10)[0]:
 print(json.dumps({'setup_unknown':True,'launcher_pid':process.pid,'root':str(root),'cgroup':str(cg)}),flush=True)
 raise RuntimeError('keeper setup unknown; retain exact resources, do not retry')
line=os.read(reader,65536);os.close(reader)
receipt=json.loads(line)
assert 'keeper' in receipt, 'keeper setup failed; retain allocated resources'
check_identity(receipt['keeper'])
print(json.dumps(receipt),flush=True)
'''

REMOTE_RUN = r'''
archive=spec['archive']
check_private(keeper)
dump('runner.json',identity(os.getpid()))
def load_bundle():
 global archive
 check_private(keeper)
 assert os.getpid() in {int(x) for x in cg.joinpath('cgroup.procs').read_text().split()}, 'runner outside task cgroup'
 assert memory_available()>=spec['normal_service_reserve_bytes']+spec['process_rss_budget_bytes'], 'remaining memory gate failed'
 assert not used_ports(ports), 'task port conflict after setup'
 archive=spec['archive'];payload=root/'payload.tar.gz'
 assert os.statvfs(root).f_bavail*os.statvfs(root).f_frsize>=archive['compressed_bytes']+archive['expanded_file_bytes']+16*1024*1024, 'tmpfs payload workspace insufficient'
 remaining=archive['compressed_bytes']
 with payload.open('xb') as target:
  while remaining:
   chunk=sys.stdin.buffer.read(min(1024*1024,remaining));assert chunk, 'bundle truncated'
   target.write(chunk);remaining-=len(chunk)
 assert sys.stdin.buffer.read(1)==b'', 'bundle has trailing bytes'
 assert digest(payload)==archive['sha256'], 'bundle hash mismatch'
 with tarfile.open(payload,'r:gz') as bundle:
  members=bundle.getmembers()
  assert len(members)==5 and {m.name.removeprefix('./') for m in members}==set(archive['files']), 'bundle must contain the exact five files'
  for member in members:
   name=member.name.removeprefix('./');wanted=archive['files'][name]
   assert member.isfile() and member.size==wanted['bytes'], 'bundle member type/size mismatch'
   with bundle.extractfile(member) as source, (root/name).open('xb') as target:
    while True:
     chunk=source.read(1024*1024)
     if not chunk:break
     target.write(chunk)
   (root/name).chmod(0o755 if name=='xray' else 0o600)
   assert digest(root/name)==wanted['sha256'], 'original file hash mismatch'
 assert digest(root/'xray')==core_sha, 'wrong official Core'
 for name in ['direct-client.json','warp-client.json']:
  client=json.loads((root/name).read_text())
  assert len(client['inbounds'])==1 and client['inbounds'][0]['listen']=='127.0.0.1' and client['inbounds'][0]['port']==client_port, 'client socket differs from manifest'
 compiled=json.loads((root/'compiled.json').read_text())
 wg=[r for r in compiled['outbounds'] if r['protocol']=='wireguard']
 assert len(wg)==1 and wg[0]['settings']['noKernelTun'] is True, 'compiler artifact is not userspace'
 assert {int(r['port']) for r in compiled['inbounds']}==set(server_ports), 'compiled ports differ from frozen manifest'
 assert all(r.get('listen')=='127.0.0.1' for r in compiled['inbounds']), 'non-loopback server listener rejected'
processes=[];owned=[];peak=0
def check_budget():
 global peak
 rss=task_rss();peak=max(peak,rss)
 assert rss<=spec['process_rss_budget_bytes'], 'task RSS budget exceeded'
 assert memory_available()>=spec['normal_service_reserve_bytes'], 'normal memory reserve exhausted'
def wait(process,limit):
 deadline=time.monotonic()+limit
 while process.poll() is None:
  check_budget();assert time.monotonic()<deadline, 'owned process deadline exceeded';time.sleep(.1)
 return process.returncode
def start(args,name):
 with (root/(name+'.log')).open('wb') as log:
  process=subprocess.Popen(args,cwd=root,env={**os.environ,'TMPDIR':str(root)},stdin=subprocess.DEVNULL,stdout=log,stderr=subprocess.STDOUT)
 processes.append(process)
 deadline=time.monotonic()+3
 while True:
  try:me=identity(process.pid)
  except FileNotFoundError:
   if process.poll() is not None:
    me={'pid':process.pid,'exited_before_capture':True};break
   raise
  if me['executable']==os.path.realpath(args[0]):break
  if process.poll() is not None:break
  assert time.monotonic()<deadline, 'child exec identity not established'
  time.sleep(.01)
 if 'namespace' in me:assert me['namespace']==keeper['namespace'], 'child namespace mismatch'
 owned.append(me);dump('processes.json',owned)
 return process
def stop(process):
 if process.poll() is None:
  want=next(row for row in owned if row['pid']==process.pid)
  check_identity(want)
  process.terminate()
  try:process.wait(timeout=5)
  except subprocess.TimeoutExpired:
   check_identity(want);process.kill();process.wait(timeout=5)
def ready(process,port):
 deadline=time.monotonic()+10
 while True:
  check_budget();assert process.poll() is None, 'owned Core exited'
  if owns_listener(process.pid,port):
   row=next(row for row in owned if row['pid']==process.pid)
   row.setdefault('listening_ports',[]).append(port);dump('processes.json',owned);return
  assert time.monotonic()<deadline, 'owned listener not ready';time.sleep(.1)
result={'stage':'remote-core-seam','network_success':False,'system_service_control_called':False}
try:
 load_bundle()
 test=start([str(root/'xray'),'run','-test','-c',str(root/'compiled.json')],'config-test')
 assert wait(test,10)==0, 'official Core config-test failed'
 server=start([str(root/'xray'),'run','-c',str(root/'compiled.json')],'server')
 for port in server_ports:ready(server,port)
 result['userspace']='Using gVisor TUN' in (root/'server.log').read_text()
 assert result['userspace'], 'userspace log not observed'
 for plan in spec['trace_plan']:
  arm=plan['arm'];client=start([str(root/'xray'),'run','-c',str(root/(arm+'-client.json'))],arm+'-client')
  ready(client,client_port)
  curl=start(['/usr/bin/curl','--silent','--show-error','--fail','--max-time','25','--noproxy','','--socks5-hostname','127.0.0.1:'+str(client_port),plan['url']],arm+'-trace')
  code=wait(curl,30);result[arm+'_curl_exit']=code
  if code:
   result['failure_arm']=arm;break
  trace=dict(line.split('=',1) for line in (root/(arm+'-trace.log')).read_text().splitlines() if '=' in line)
  result[arm+'_warp']=trace.get('warp')
  stop(client)
  if trace.get('warp')!=plan['expected_warp']:
   result['failure_arm']=arm;break
 else:result['network_success']=True
except Exception as error:
 result['failure_type']=type(error).__name__
 (root/'failure.txt').write_text(str(error))
finally:
 stop_errors=[]
 for process in reversed(processes):
  try:stop(process)
  except Exception as error:stop_errors.append({'pid':process.pid,'failure_type':type(error).__name__})
 result['stop_errors']=stop_errors
 result['peak_task_rss_bytes']=peak
 result['all_owned_children_stopped']=all(p.poll() is not None for p in processes)
 result['normal_after']=normal_state(check=False)
 result['task_ports_free']=not used_ports(ports)
 result['originals']={name:({'bytes':(root/name).stat().st_size,'sha256':digest(root/name)} if (root/name).is_file() else None) for name in archive['files']}
 result['original_files_verified']=result['originals']==archive['files']
 if (not result['original_files_verified'] or stop_errors or not result['all_owned_children_stopped']
     or result['normal_after']!=normal or not result['task_ports_free']):result['network_success']=False
 dump('result-safe.json',result)
 with tarfile.open(root/'evidence.tar.gz','w:gz') as evidence:
  for file in sorted(root.iterdir()):
   if file.is_file() and file.name!='evidence.tar.gz':evidence.add(file,arcname=file.name,recursive=False)
 print(json.dumps({'result':result,'evidence_sha256':digest(root/'evidence.tar.gz'),'evidence_bytes':(root/'evidence.tar.gz').stat().st_size,'keeper_held_for_preservation_ack':True}),flush=True)
'''

REMOTE_RELEASE = r'''
check_identity(keeper)
assert os.readlink('/proc/self/ns/mnt')!=keeper['namespace'], 'release must execute outside own private mount'
members={int(x) for x in cg.joinpath('cgroup.procs').read_text().split()}
assert members=={keeper['pid']}, 'unexpected live task children; keeper retained'
assert normal_state()==normal, 'normal baseline changed before release'
assert not used_ports(ports), 'task ports still occupied'
fd=os.pidfd_open(keeper['pid'])
try:
 check_identity(keeper)
 signal.pidfd_send_signal(fd,signal.SIGTERM)
 poll=select.poll();poll.register(fd,select.POLLIN)
 assert poll.poll(5000), 'keeper did not exit'
finally:os.close(fd)
assert not cg.joinpath('cgroup.procs').read_text().strip(), 'task cgroup still occupied'
# The last private namespace reference is gone: its private tmpfs disappears.
for p in Path('/proc').iterdir():
 if not p.name.isdigit():continue
 try:assert os.readlink(p/'ns/mnt')!=keeper['namespace'], 'private namespace reference remains'
 except FileNotFoundError:pass
assert not list(root.iterdir()), 'host anchor is not empty; do not remove'
root.rmdir();root.parent.rmdir();cg.rmdir()
assert normal_state()==normal and not used_ports(ports), 'post-cleanup normal state or ports differ'
print(json.dumps({'released':True,'normal_after':normal,'task_ports_free':True,'new_empty_anchors_and_cgroup_removed':True}),flush=True)
'''

REMOTE_COLLECT = r'''
check_private(keeper)
assert os.getpid() in {int(x) for x in cg.joinpath('cgroup.procs').read_text().split()}, 'collector outside task cgroup'
rows=json.loads((root/'processes.json').read_text()) if (root/'processes.json').exists() else []
rows=list(reversed(rows))
if (root/'runner.json').exists():rows.insert(0,json.loads((root/'runner.json').read_text()))
for row in rows:
 if row.get('exited_before_capture'):continue
 try:
  fd=os.pidfd_open(row['pid'])
 except ProcessLookupError:continue
 try:
  # A reused PID is never signalled; preserve and report the conflict.
  check_identity(row)
  signal.pidfd_send_signal(fd,signal.SIGTERM)
  poll=select.poll();poll.register(fd,select.POLLIN)
  if not poll.poll(5000):
   check_identity(row);signal.pidfd_send_signal(fd,signal.SIGKILL)
   assert poll.poll(5000), 'recorded task child did not exit'
 finally:os.close(fd)
members={int(x) for x in cg.joinpath('cgroup.procs').read_text().split()}
assert members <= {keeper['pid'],os.getpid()}, 'unrecorded task children remain'
result={'stage':'remote-core-seam-collection','network_success':False,'interrupted_run':True,
        'all_owned_children_stopped':True,'normal_after':normal_state(check=False),'task_ports_free':not used_ports(ports)}
result['originals']={name:({'bytes':(root/name).stat().st_size,'sha256':digest(root/name)} if (root/name).is_file() else None) for name in spec['archive']['files']}
result['original_files_verified']=result['originals']==spec['archive']['files']
dump('collection-safe.json',result)
# Preserve the original failed result too. The collection receipt points at
# its own safe result and never claims a successful network run.
with tarfile.open(root/'evidence.tar.gz','w:gz') as evidence:
 for file in sorted(root.iterdir()):
  if file.is_file() and file.name!='evidence.tar.gz':evidence.add(file,arcname=file.name,recursive=False)
print(json.dumps({'result':result,'result_file':'collection-safe.json','evidence_sha256':digest(root/'evidence.tar.gz'),
                 'evidence_bytes':(root/'evidence.tar.gz').stat().st_size,'keeper_held_for_preservation_ack':True}),flush=True)
'''


def validate_bundle(bundle, archive):
    assert bundle.stat().st_size == archive['compressed_bytes'], 'bundle size mismatch'
    assert hashlib.sha256(bundle.read_bytes()).hexdigest() == archive['sha256'], 'bundle hash mismatch'
    with tarfile.open(bundle, 'r:gz') as source:
        members = source.getmembers()
        assert len(members) == 5 and {m.name.removeprefix('./') for m in members} == set(archive['files']), 'exact five-file bundle required'
        for member in members:
            wanted = archive['files'][member.name.removeprefix('./')]
            assert member.isfile() and member.size == wanted['bytes'], 'bundle member type/size mismatch'
            assert hashlib.sha256(source.extractfile(member).read()).hexdigest() == wanted['sha256'], 'bundle original hash mismatch'


def validate_evidence(file, receipt, archive, bundle=None):
    assert file.stat().st_size == receipt['evidence_bytes'], 'evidence size mismatch'
    assert hashlib.sha256(file.read_bytes()).hexdigest() == receipt['evidence_sha256'], 'evidence hash mismatch'
    with tarfile.open(file, 'r:gz') as source:
        members = {m.name: m for m in source.getmembers()}
        assert set(receipt['result']['originals']) == set(archive['files']), 'original receipt file set differs'
        assert receipt['result']['original_files_verified'] == (receipt['result']['originals'] == archive['files']), 'original receipt verification differs'
        if not receipt['result']['original_files_verified']:
            assert bundle is not None, 'incomplete remote run requires the preserved original bundle'
            validate_bundle(Path(bundle), archive)
        for name, wanted in receipt['result']['originals'].items():
            if wanted is None: continue
            member = members[name]
            assert member.isfile() and member.size == wanted['bytes'], 'preserved original size mismatch'
            assert hashlib.sha256(source.extractfile(member).read()).hexdigest() == wanted['sha256'], 'preserved original hash mismatch'
        assert json.load(source.extractfile(members[receipt.get('result_file', 'result-safe.json')])) == receipt['result']


def remote_seam(args):
    manifest = json.loads(Path(args.manifest).read_text())
    runtime_target = manifest.get('runtime_target', 'source')
    assert runtime_target in ('source', 'landing'), 'unsupported runtime target'
    target = manifest[runtime_target]
    spec = target['first_remote_core_seam']
    assert args.executor == manifest['execution_owner'] == spec['owner'], 'remote execution owner differs'
    assert manifest['task'] == '2147' and manifest['revision'] >= 2
    bindings = {
        'source': ('10.1.2.22', '/run/xui-warp-2147/pm-maple-2147-01', '/sys/fs/cgroup/xui-warp-2147-pm-maple-2147-01'),
        'landing': ('154.36.144.141', '/run/xui-warp-2147/pm-maple-landing-2147-01', '/sys/fs/cgroup/xui-warp-2147-pm-maple-landing-2147-01'),
    }
    assert (target['host'], spec['root'], spec['new_cgroup']) == bindings[runtime_target], 'runtime target binding differs'
    assert (spec['tmpfs_limit_bytes'], spec['cgroup_memory_max_bytes'], spec['cgroup_memory_swap_max_bytes'], spec['cgroup_pids_max'],
            spec['process_rss_budget_bytes'], spec['normal_service_reserve_bytes'], spec['fresh_MemAvailable_minimum_bytes']) == (
                256*1024**2, 384*1024**2, 0, 96, 128*1024**2, 128*1024**2, 512*1024**2)
    if not args.release and not args.collect:
        assert not manifest['running_task_instances'], 'another remote instance recorded'
    assert spec['trace_plan'] == [
        {'arm': 'direct', 'url': 'https://www.cloudflare.com/cdn-cgi/trace', 'expected_warp': 'off', 'max_seconds': 25},
        {'arm': 'warp', 'url': 'https://1.1.1.1/cdn-cgi/trace', 'expected_warp': 'on', 'max_seconds': 25}]
    profile = read_private(args.profile)
    assert profile['host'] == target['host'], 'wrong remote target'
    ports_by_name = target['ports']['pm']
    client_port = manifest['local']['client_ports']['pm']
    if runtime_target == 'landing':
        assert manifest['revision'] >= 3 and manifest['allowlist_revision'] >= 3, 'landing grant revision missing'
        assert target['authorized_executions'] == 1, 'landing grant must be the single execution'
        assert spec['archive']['sha256'] == '588c279e555e2f880465193aac1a0b1c2e4b996c1c63dae08cca437b2437198a', 'landing original bundle differs'
        assert ports_by_name == {'direct': 32741, 'warp': 32742, 'api': 32743} and client_port == 34747, 'landing ports differ'
    ports = [*ports_by_name.values(), client_port]
    server_ports = [ports_by_name[k] for k in ('direct', 'warp', 'api')]
    normal = target['normal_baseline']
    out = Path(args.out).resolve()
    if not args.release and not args.collect:
        assert spec['state'] == 'prepared_not_started', 'remote seam already started'
        validate_bundle(Path(args.bundle), spec['archive'])
        assert spec['archive']['expanded_file_bytes'] == sum(v['bytes'] for v in spec['archive']['files'].values())
        assert spec['archive']['compressed_bytes'] + spec['archive']['expanded_file_bytes'] + 16*1024**2 < spec['tmpfs_limit_bytes']
        out.mkdir(parents=True, mode=0o700, exist_ok=False)
        write(out/'manifest.json', manifest)
    else:
        state = json.loads((out/'remote-state.json').read_text())
        assert state['spec'] == spec, 'original run specification differs'
        assert state['keeper'] is not None, 'bootstrap identity unknown; retain resources for original PM to reconcile before cleanup'
        if args.release:
            receipt = state['receipt']
            validate_evidence(out/state['evidence_file'], receipt, spec['archive'], args.bundle)
            ack = read_private(args.preservation_ack)
            assert ack == {'owner': args.executor, 'archive_sha256': receipt['evidence_sha256'], 'readable': True, 'original_hashes_verified': True}, 'explicit preservation ACK missing or different'
    # Optional dependency is only loaded by the explicitly selected remote CLI.
    import paramiko
    ssh = paramiko.SSHClient()
    ssh.set_missing_host_key_policy(paramiko.AutoAddPolicy())
    ssh.connect(profile['host'], port=profile.get('ssh_port', 22), username=profile['username'],
                password=profile.get('password'), key_filename=profile.get('key_file'),
                allow_agent=False, look_for_keys=False, timeout=15)
    prefix = 'spec='+repr(spec)+'\nnormal='+repr(normal)+'\nports='+repr(ports)+'\nclient_port='+str(client_port)+'\nserver_ports='+repr(server_ports)+'\ncore_sha='+repr(CORE_SHA256)+'\n'
    def execute(code, binary_input=None, binary_output=None):
        channel = ssh.get_transport().open_session(timeout=15)
        channel.settimeout(120)
        channel.exec_command('/usr/bin/python3 -B -c '+shlex.quote(prefix+code))
        if binary_input is not None:
            with open(binary_input, 'rb') as source:
                for chunk in iter(lambda: source.read(1024*1024), b''): channel.sendall(chunk)
        channel.shutdown_write()
        stdout = channel.makefile('rb')
        if binary_output:
            with open(binary_output, 'xb') as target:
                for chunk in iter(lambda: stdout.read(1024*1024), b''): target.write(chunk)
            output = b''
        else:
            output = stdout.read()
        error = channel.makefile_stderr('rb').read()
        status = channel.recv_exit_status()
        channel.close()
        write(out/'last-ssh.stderr', error)
        if status:
            write(out/'last-ssh.stdout', output)
            raise RuntimeError('remote stage failed; keep exact resources and inspect restricted stderr/state; no automatic cleanup')
        return output
    def private_code(keeper, code):
        inner = prefix+'keeper='+repr(keeper)+'\n'+REMOTE_COMMON+code
        return 'keeper='+repr(keeper)+'\n'+REMOTE_COMMON+"check_identity(keeper)\ncg.joinpath('cgroup.procs').write_text(str(os.getpid()))\nos.execv('/usr/bin/nsenter',['nsenter','-t',str(keeper['pid']),'-m','--','/usr/bin/python3','-B','-c',"+repr(inner)+'])\n'
    try:
        if args.release:
            released = json.loads(execute('keeper='+repr(state['keeper'])+'\n'+REMOTE_COMMON+REMOTE_RELEASE))
            write(out/'release-safe.json', released)
            print(json.dumps(released), flush=True)
        else:
            if args.collect:
                boot = {'keeper': state['keeper']}
                receipt = json.loads(execute(private_code(boot['keeper'], REMOTE_COLLECT)))
            else:
                write(out/'remote-state.json', {'spec': spec, 'stage': 'bootstrap-requested', 'keeper': None})
                boot = json.loads(execute('common='+repr(REMOTE_COMMON)+'\n'+REMOTE_COMMON+REMOTE_BOOT))
                write(out/'remote-keeper.json', boot)
                state = {'spec': spec, 'keeper': boot['keeper'], 'stage': 'keeper-held'}
                write(out/'remote-state.json', state)
                receipt = json.loads(execute(private_code(boot['keeper'], REMOTE_RUN), binary_input=args.bundle))
            state.update(receipt=receipt, stage='preservation-required')
            write(out/'remote-state.json', state)
            evidence_file = out/('remote-evidence-'+uuid.uuid4().hex+'.tar.gz')
            execute(private_code(boot['keeper'], "check_private(keeper)\nassert digest(root/'evidence.tar.gz')=="+repr(receipt['evidence_sha256'])+"\nwith (root/'evidence.tar.gz').open('rb') as source:\n while True:\n  chunk=source.read(1024*1024)\n  if not chunk:break\n  sys.stdout.buffer.write(chunk)\n"), binary_output=evidence_file)
            validate_evidence(evidence_file, receipt, spec['archive'], args.bundle)
            state['evidence_file'] = evidence_file.name
            write(out/'remote-state.json', state)
            write(out/'preservation-verified.json', {'archive_sha256': receipt['evidence_sha256'], 'readable': True, 'original_hashes_verified': True,
                  'remote_original_files_match_manifest': receipt['result']['original_files_verified'],
                  'explicit_PM_ack_still_required': True, 'keeper_held': True})
            print(json.dumps(receipt), flush=True)
    finally:
        ssh.close()


def main():
    parser = argparse.ArgumentParser(description=__doc__)
    commands = parser.add_subparsers(dest='command', required=True)
    command = commands.add_parser('seam')
    for name in ('input', 'controller', 'core', 'out'):
        command.add_argument('--'+name, required=True)
    command.add_argument('--account', help='owner-only original JSON, required for import')
    command.add_argument('--prepare-only', action='store_true', help='Compile/config-test only; no tunnel success claim')
    command.add_argument('--browser', action='store_true', help='normal local embedded-SPA/Save/restart/full14 chain; no remote or Push')
    command.add_argument('--module', help='existing Playwright module for --browser')
    command.add_argument('--chrome', help='existing Chromium executable for --browser')
    remote = commands.add_parser('remote-seam', help='PM-owned frozen remote Core seam; retains keeper until explicit preservation ACK/release')
    for name in ('profile', 'manifest', 'executor', 'out'):
        remote.add_argument('--'+name, required=True)
    remote.add_argument('--bundle', help='exact five-file original bundle, required for initial run')
    remote_modes = remote.add_mutually_exclusive_group()
    remote_modes.add_argument('--release', action='store_true')
    remote_modes.add_argument('--collect', action='store_true', help='collect interrupted original run; no network request or new namespace')
    remote.add_argument('--preservation-ack', help='PM-authored owner/archive_sha256/readable/original_hashes_verified JSON for release')
    args = parser.parse_args()
    if args.command == 'remote-seam':
        if not args.release and not args.collect and not args.bundle:
            parser.error('remote-seam initial run requires --bundle')
        if args.release and not args.preservation_ack:
            parser.error('remote-seam --release requires --preservation-ack')
    os.umask(0o077)
    if args.command == 'seam':
        if args.browser:
            if not args.module or not args.chrome: parser.error('--browser requires --module and --chrome')
            local_browser(args)
        else: seam(args)
    else: remote_seam(args)


if __name__ == '__main__':
    main()
