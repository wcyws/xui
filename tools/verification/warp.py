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

workflow adds the granted full Node caller: local prepare, optional guard-only
refresh-auxiliary without account actions, PM review, one run, preserved
collection, then an independent owner ACK and release. Every SSH call retains
unique exit/stdout/stderr originals before any failure collection.
seam --browser and --runtime-fixture-from remain local-only preparations.
"""
import argparse
import base64
import copy
from contextlib import closing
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
        full_userspace_artifact(compiled)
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
    with closing(sqlite3.connect('file:'+str(database)+'?mode=ro', uri=True)) as source, closing(sqlite3.connect(destination)) as target:
        source.backup(target)
    destination.chmod(0o600)
    with closing(sqlite3.connect(destination)) as db:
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
        with socket.socket() as probe:
            probe.setsockopt(socket.SOL_SOCKET,socket.SO_REUSEADDR,1)
            probe.bind(('127.0.0.1',cfg['controller_port']))
        first = launch('controller-first');base = f'http://127.0.0.1:{cfg["controller_port"]}'
        credential = request(base, 'POST', '/credentials', {'name': cfg['name']+'-unused-local', 'type': 'password', 'username': 'unused', 'secret': str(uuid.uuid4())})
        alias=cfg.get('node_alias',cfg['name'])
        node = request(base, 'POST', '/nodes', {'alias': alias, 'host': '127.0.0.1', 'port': 9, 'credential': credential['id']})
        other = request(base, 'POST', '/nodes', {'alias': alias+'-other', 'host': '127.0.0.1', 'port': 9, 'credential': credential['id']})
        request(base, 'GET', '/nodes/'+other['ID']+'/draft')
        history = cfg.get('metering_fixture', {'node_quota_bytes':987654321,'client_quota_bytes':876543219,
                 'client_usage':[93,17,9,2],'node_usage':[193,117,31]})
        identity = cfg.get('client_identity', {'id':cfg['name']+'-client','uuid':str(uuid.uuid4()),'stat':cfg['name']+'-stat'})
        fixture = {'node_id': node['ID'], 'other_node_id': other['ID'], 'client_id': identity['id'], 'uuid': identity['uuid'], 'stat': identity['stat'], 'metering_fixture':history}
        request(base, 'POST', '/clients', {'id': fixture['client_id'], 'name': cfg['name'], 'email': cfg['name']+'@example.test', 'vless_uuid': fixture['uuid'], 'hy2_auth': str(uuid.uuid4()), 'xray_user_stat_identity': fixture['stat']})
        old_wg = {'private_key': base64.b64encode(bytes(range(32))).decode(), 'addresses': ['172.16.0.7/32'],
                  'peers': [{'endpoint': '127.0.0.1:9', 'public_key': base64.b64encode(bytes(range(32,64))).decode()}],
                  'reserved': 'BwgJ', 'mtu': 1281, 'interface': 'preserved-interface', 'workers': 7}
        if cfg.get('ordinary_wireguard_userspace') is True:old_wg['no_kernel_tun'] = True
        patch = {'inbounds': [{'id': arm+'-in', 'tag': cfg['name']+'-'+arm+'-in', 'protocol': 'vless', 'listen': '127.0.0.1', 'port': cfg[arm+'_port'],
                    'default_outbound_id': 'direct-out' if arm == 'direct' else 'outbound-2', 'protocol_config': {'decryption': 'none'},
                    'transport': {'Kind': 'raw', 'Raw': {}}, 'security': {'Kind': 'none'}} for arm in ('direct','warp')],
                 'outbounds': [{'id': 'direct-out', 'tag': cfg.get('direct_tag',cfg['name']+'-direct'), 'protocol': 'freedom', 'freedom': cfg['direct_freedom']},
                               {'id': 'outbound-2', 'tag': cfg['name']+'-ordinary-wg', 'protocol': 'wireguard', 'wireguard': old_wg}],
                 'core': {'core_type': 'xray', 'target_version': '26.7.28', 'api_address': f'127.0.0.1:{cfg["api_port"]}'},
                 'raw_patch': {'present': True, 'value': {'log': {'loglevel': 'info'}}}}
        saved = request(base, 'PATCH', '/nodes/'+fixture['node_id']+'/draft', patch)
        request(base, 'POST', '/clients/'+fixture['client_id']+'/assign', {'node_id': fixture['node_id'], 'inbound_ids': ['direct-in','warp-in'], 'enabled': True})
        # Declared independent nonzero history fixture, before the first audit.
        # Runtime accounting increments are a later real Node stage.
        with closing(sqlite3.connect(database)) as db, db:
            up,down,cycle_up,cycle_down=history['client_usage']
            db.execute('INSERT INTO node_quota_policies(node_id,quota_bytes,mode) VALUES(?,?,?)', (fixture['node_id'], history['node_quota_bytes'], 'sum_in_out'))
            db.execute('INSERT INTO client_quota_policies(client_id,quota_bytes,enabled) VALUES(?,?,?)', (fixture['client_id'], history['client_quota_bytes'], 1))
            db.execute('INSERT INTO client_traffic_usage VALUES(?,?,?,?,?,?)', (fixture['client_id'],up,down,cycle_up,cycle_down,'2026-10-01T01:02:03Z'))
            db.execute('INSERT INTO client_contribution_watermarks VALUES(?,?,?,?,?,?,?)', (fixture['node_id'],fixture['client_id'],up,down,'persisted_node_counters','2026-10-01T01:02:03Z','2026-10-01T01:02:04Z'))
            db.execute('INSERT INTO client_contribution_history(node_id,client_id,uplink_delta,downlink_delta,source,source_updated_at,received_at) VALUES(?,?,?,?,?,?,?)',
                       (fixture['node_id'],fixture['client_id'],up,down,'persisted_node_counters','2026-10-01T01:02:03Z','2026-10-01T01:02:04Z'))
            historical = {'schema_version': 'snapshot.xui/v1', **{name: {'value': value, 'duration_ns': 0, 'error': 'declared historical fixture'}
                          for name,value in [('system',{}),('xray',{}),('running_config',None),('certificates',[])]},
                          'traffic': {'duration_ns': 0, 'error': None, 'value': {'node_id': fixture['node_id'], 'source': 'persisted_node_counters',
                                      'node': {'inbound_total': history['node_usage'][0], 'outbound_total': history['node_usage'][1], 'cycle_usage': history['node_usage'][2], 'updated_at': '2026-10-01T01:02:03Z'},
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
                        if getattr(args, 'oracle_destination', None):
                            target = Path(args.oracle_destination)
                            if target.exists():
                                assert read_private(target) == browser_oracle(fixture, expected_document), 'owner oracle differs before first Compile'
                            else:
                                with target.open('xb') as output: output.write((run/'saved-oracle.json').read_bytes())
                                target.chmod(0o600)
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


FULL_GRANT_SHA256 = '6d977cc748c27d4122320aff3ebd9a65db05934e125fec40bcc7af08d423a446'
FULL_PROPOSAL_SHA256 = '8a746c194f8c1f9f990912098e8a80457fa6d98fa3e7567722383a6ae16774ae'
FULL_BINARIES = {
    'xray': {'bytes': 37720190, 'sha256': CORE_SHA256},
    'xnode': {'bytes': 23244751, 'sha256': '49e4eeb3ef76427edcee1962926db2010b989efc0b8b6291c3df42c3e206abf2'},
    'xnode-agent': {'bytes': 25622851, 'sha256': '91051b0fa762424ed650e4dbb7690a8a97b0f367d82493f34d92f088ca7c0c6e'},
}
FULL_SCENARIOS = {
    'WORKER-PM16-2147': ('worker-pine-full-2147-01', {'ssh': 22647, 'direct': 32641, 'warp': 32642, 'api': 32643, 'client': 34647}, 34147),
    'PM16-2147': ('pm-maple-full-2147-01', {'ssh': 22747, 'direct': 32741, 'warp': 32742, 'api': 32743, 'client': 34747}, 34247),
}


# Full workflow keeps the proved common unit; archive imports belong only to
# setup/collection, not every keeper/monitor/bridge/guard resident interpreter.
# The five original Core-seam REMOTE_* constants remain unchanged.
FULL_COMMON = REMOTE_COMMON.replace(',socket,tarfile','')
FULL_COMMON = FULL_COMMON.replace(REMOTE_COMMON.split('def task_rss():',1)[1].split('def owns_listener',1)[0], r'''
 global full_rss_peak
 started=time.monotonic_ns();rows=[]
 for pid in set(cg.joinpath('cgroup.procs').read_text().split()):
  try:
   me=identity(int(pid))
   for line in Path('/proc',pid,'status').read_text().splitlines():
    if line.startswith('VmRSS:'):
     rows.append({**me,'rss_bytes':int(line.split()[1])*1024});break
  except FileNotFoundError:pass
 total=sum(row['rss_bytes'] for row in rows)
 if total>globals().get('full_rss_peak',-1):
  full_rss_peak=total;sampler=identity(os.getpid())
  dump('rss-peak-'+str(sampler['pid'])+'-'+sampler['start']+'.json',{'sampler':sampler,'sample_started_ns':started,
       'sample_finished_ns':time.monotonic_ns(),'total_rss_bytes':total,'rss_limit_bytes':spec['process_rss_budget_bytes'],
       'over_budget':total>spec['process_rss_budget_bytes'],'processes':rows})
 return total
''')


FULL_SERVICE_GUARD = r'''
def in_cgroup(pid):
 return Path('/proc',str(pid),'cgroup').read_text().strip()=='0::/'+cg.name
def record_process(pid):
 me=identity(pid)
 assert me['namespace']==keeper['namespace'] and in_cgroup(pid), 'task process association differs'
 with (root/'process-ledger.jsonl').open('a') as target:target.write(json.dumps(me)+'\n')
 return me
def guard_argv(argv):
 assert argv==['/usr/bin/env','-u','xray.location.confdir','-u','XRAY_LOCATION_CONFDIR','--',str(root/'bin/xray'),'run','-config',str(root/'var/active.json')], 'Core executable/config binding differs'
 assert digest(root/'bin/xray')==binding['binaries']['xray']['sha256'], 'Core executable changed'
 configuration=json.loads((root/'var/active.json').read_text())
 assert all(row.get('settings',{}).get('noKernelTun') is True for row in configuration.get('outbounds',[]) if row['protocol']=='wireguard'), 'kernel WG fixture rejected before service/Core action'
def service_guard():
 check_private(keeper)
 assert in_cgroup(os.getpid()) and in_cgroup(keeper['pid']), 'service escaped task cgroup'
 assert not (root/'budget-failed.json').exists(), 'task budget gate failed'
 for target,source in binding['binds'].items():
  a=Path(target).stat();b=Path(source).stat()
  assert (a.st_dev,a.st_ino)==(b.st_dev,b.st_ino), 'private bind identity differs'
 for name,wanted in binding['immutable'].items():
  path=root/name
  assert path.stat().st_size==wanted['bytes'] and digest(path)==wanted['sha256'], 'task adapter/input hash changed'
 for tool in ['systemctl','busctl','xnode','xnode-agent']:
  assert os.path.samefile(__import__('shutil').which(tool), root/'bin'/tool), 'task executable resolution differs'
 record_process(os.getpid())
 loaded=root/'service/loaded.json'
 if loaded.exists():guard_argv(json.loads(loaded.read_text()))
 pidfile=root/'service/pid'
 pid=int(pidfile.read_text()) if pidfile.exists() else 0
 if pid:
  me=json.loads((root/'service/core-identity.json').read_text())
  assert me['pid']==pid
  check_identity(me)
  assert in_cgroup(pid) and me['executable']==str(root/'bin/xray'), 'Core PID binding differs'
  assert Path('/proc',str(pid),'cmdline').read_bytes().split(b'\0')[:-1]==[str(v).encode() for v in json.loads(loaded.read_text())[6:]], 'Core command binding differs'
 return pid
def terminate_core(pid):
 me=json.loads((root/'service/core-identity.json').read_text());assert me['pid']==pid
 fd=os.pidfd_open(pid)
 try:
  check_identity(me);assert in_cgroup(pid)
  signal.pidfd_send_signal(fd,signal.SIGTERM)
  poll=select.poll();poll.register(fd,select.POLLIN)
  assert poll.poll(5000), 'exact Core did not stop; retain state'
 finally:os.close(fd)
def capture_core(process):
 deadline=time.monotonic()+3
 while True:
  assert process.poll() is None, 'new task Core exited'
  me=identity(process.pid)
  if me['executable']==str(root/'bin/xray'):break
  assert time.monotonic()<deadline, 'new Core exec identity deadline'
  time.sleep(.01)
 assert in_cgroup(process.pid) and me['namespace']==keeper['namespace']
 dump('service/core-identity.json',me);record_process(process.pid)
def terminate_command(pid):
 # Popen's direct child may legitimately exec its shell into the CLI. Capture
 # its actual executable now, verify direct parent/start/ns/cgroup, use pidfd.
 try:
  me=record_process(pid)
  assert int(Path('/proc',str(pid),'stat').read_text().rsplit(')',1)[1].split()[1])==os.getpid()
  fd=os.pidfd_open(pid)
 except ProcessLookupError:return
 try:check_identity(me);signal.pidfd_send_signal(fd,signal.SIGTERM)
 finally:os.close(fd)
'''


def full_service_adapter():
    # The COMPLETE selected source unit was read before reuse. Preserve the
    # adapter's original command behavior; add only frozen task-identity gates.
    source = (Path(__file__).resolve().parents[1]/'client-observation-proof/node_runtime.go').read_text()
    unit = source.split('func pushServiceTools(', 1)[1].split('\n}\n', 1)[0]
    script = unit.split('const script = `', 1)[1].split('`', 1)[0]
    script = script.replace("r=Path(os.environ['XUI_PUSH_SERVICE_ROOT']);a=sys.argv[1:]", "r=Path(os.environ['XUI_PUSH_SERVICE_ROOT']);a=sys.argv[1:]\nimport runpy\ng=runpy.run_path(str(r.parent/'service-guard.py'));g['service_guard']()")
    script = script.replace(" (r/'loaded.json').write_text(json.dumps(argv))", " g['guard_argv'](argv)\n (r/'loaded.json').write_text(json.dumps(argv))")
    script = script.replace('  os.kill(old,signal.SIGTERM)', "  g['terminate_core'](old)")
    script = script.replace(' process=subprocess.Popen(argv,stdout=log,stderr=log,start_new_session=True)', " process=subprocess.Popen(argv,stdout=log,stderr=log,start_new_session=True)\n g['capture_core'](process)")
    script = script.replace(' process.kill();sys.exit(9)', " g['terminate_core'](process.pid);sys.exit(9)")
    compile(script, 'selected-service-adapter', 'exec')
    return script.encode()


def full_guard_source():
    return "import os,json\nfrom pathlib import Path\nroot=Path(os.environ['XUI_PUSH_SERVICE_ROOT']).parent\nbinding=json.loads((root/'runtime-binding.json').read_text())\nspec=binding['spec'];keeper=binding['keeper'];normal={};ports=[]\n"+FULL_COMMON+FULL_SERVICE_GUARD


def full_boot_source():
    # Reuse prepare_node's exec sleep infinity and the complete proved boot
    # unit. Only full workflow replaces the idle interpreter, never REMOTE_*.
    code=REMOTE_BOOT.replace(" dump('keeper.json',me)\n os.write(writer,(json.dumps({'keeper':me,'normal_before':before})+'\\n').encode());os.close(writer)\n signal.signal(signal.SIGTERM,lambda *_:sys.exit(0))\n while True:signal.pause()",
        " os.write(writer,(json.dumps({'mounted':me,'normal_before':before})+'\\n').encode())\n os.set_inheritable(writer,False)\n os.execv('/usr/bin/sleep',['sleep','infinity'])")
    finish=r'''
try:
 assert 'mounted' in receipt and receipt['mounted']['pid']==process.pid,'unknown mounted child; retain exact resources'
 mounted=receipt['mounted'];deadline=time.monotonic()+5
 fd=os.pidfd_open(process.pid)
 try:
  while True:
   assert process.poll() is None,'mounted child exited before sleep identity'
   me=identity(process.pid)
   assert all(me[k]==mounted[k] for k in ['pid','start','namespace']),'keeper PID/start/namespace changed'
   if me['executable']=='/usr/bin/sleep':break
   assert me['executable']==mounted['executable'] and time.monotonic()<deadline,'keeper did not exec exact sleep'
   time.sleep(.01)
  check_identity(me)
  assert digest(Path('/proc',str(me['pid']),'exe'))==sleep_sha,'running sleep image differs'
  member=Path('/proc',str(me['pid']),'cgroup')
  assert member.read_text().strip()=='0::/'+cg.name,'keeper outside exact child cgroup'
  mounts=[line.split() for line in Path('/proc',str(me['pid']),'mountinfo').read_text().splitlines() if line.split()[4]==str(root)]
  assert len(mounts)==1 and mounts[0][mounts[0].index('-')+1]=='tmpfs','keeper private tmpfs association missing'
  view=Path('/proc',str(me['pid']),'root')/str(root).lstrip('/')
  info=view.stat();capacity=os.statvfs(view)
  assert str(os.major(info.st_dev))+':'+str(os.minor(info.st_dev))==mounts[0][2],'private-root mount device differs'
  assert info.st_dev!=root.stat().st_dev and capacity.f_blocks*capacity.f_frsize==spec['tmpfs_limit_bytes'],'host view or wrong tmpfs capacity'
  check_identity(me)
  assert member.read_text().strip()=='0::/'+cg.name,'keeper cgroup changed before private write'
  with (view/'keeper.json').open('x') as target:target.write(json.dumps(me,indent=2)+'\n')
  check_identity(me)
  assert json.loads((view/'keeper.json').read_text())==me,'private keeper record differs'
  receipt={'keeper':me,'normal_before':receipt['normal_before'],'full_started_monotonic':full_started_monotonic}
 finally:os.close(fd)
except Exception as error:
 print(json.dumps({'setup_unknown':True,'launcher_pid':process.pid,'mounted':receipt.get('mounted'),
       'root':str(root),'cgroup':str(cg),'failure_type':type(error).__name__}),flush=True)
 raise
print(json.dumps(receipt),flush=True)
'''
    code=code.replace("assert 'keeper' in receipt, 'keeper setup failed; retain allocated resources'\ncheck_identity(receipt['keeper'])\nprint(json.dumps(receipt),flush=True)",finish)
    assert 'os.execv(\'/usr/bin/sleep\'' in code and "view/'keeper.json'" in code and 'signal.pause()' not in code
    return "sleep_sha='4add4bb89d8ca0e3b1bd861130ddd7ae0fd9617a8055de0a38c8d2ca1ac95723'\nsleep=Path('/usr/bin/sleep')\nassert os.path.realpath(sleep)==str(sleep) and os.access(sleep,os.X_OK) and sleep.stat().st_size==43888 and digest(sleep)==sleep_sha,'existing exact sleep tool required before allocation'\n"+code


def full_auxiliary(run, local, cfg, spec):
    """Scoped prepare_node transplant: files only, no SSH or service action."""
    directory = run/'auxiliary';directory.mkdir(mode=0o700)
    root = spec['root'];port = spec['ports'];fixture = read_private(local/'fixture.json')
    new_key = run/'node-ssh-key';host_key = run/'node-host-key'
    for key in [new_key,host_key]:
        subprocess.run(['ssh-keygen','-q','-t','ed25519','-N','','-f',str(key)], check=True, timeout=10,
                       stdout=subprocess.DEVNULL, stderr=subprocess.DEVNULL)
    api = '127.0.0.1:'+str(port['api'])
    initial = {'log': {'loglevel': 'warning'}, 'api': {'tag': 'api', 'services': ['HandlerService','StatsService']}, 'stats': {},
               'inbounds': [{'tag': 'api-in', 'listen': '127.0.0.1', 'port': port['api'], 'protocol': 'dokodemo-door', 'settings': {'address': '127.0.0.1'}}],
               'outbounds': [{'tag': 'prepared-direct', 'protocol': 'freedom'}],
               'routing': {'rules': [{'type': 'field', 'inboundTag': ['api-in'], 'outboundTag': 'api'}]}}
    argv = ['/usr/bin/env','-u','xray.location.confdir','-u','XRAY_LOCATION_CONFDIR','--',root+'/bin/xray','run','-config',root+'/var/active.json']
    guard = full_guard_source()
    # Complete ForceCommand shell execution/recording unit from prepare_node.
    # The recovery-only snapshot-hold feature is unused. Task guards are run
    # before each command, including the actual SFTP subsystem.
    force = ('#!/usr/bin/python3\nimport os,json,subprocess,signal,time,runpy\n'
             'os.environ["PATH"]='+repr(root+'/bin:/usr/sbin:/usr/bin:/sbin:/bin')+'\n'
             'os.environ["XUI_PUSH_SERVICE_ROOT"]='+repr(root+'/service')+'\n'
             'os.environ["XUI_PUSH_API"]='+repr(api)+'\n'
             'g=runpy.run_path('+repr(root+'/service-guard.py')+');g["service_guard"]()\n'
             'command=os.environ["SSH_ORIGINAL_COMMAND"]\n'
             'def record(event,code=None):\n with open('+repr(root+'/ssh-commands.jsonl')+',"a") as f:f.write(json.dumps({"at_ns":time.time_ns(),"pid":os.getpid(),"event":event,"command":command,"exit":code})+"\\n")\n'
             'record("start")\np=subprocess.Popen(command,shell=True,executable="/bin/sh",start_new_session=True)\n'
             'try:g["record_process"](p.pid)\nexcept FileNotFoundError:\n if p.poll() is None:raise\n'
             'def stop(sig,frame):\n g["terminate_command"](p.pid)\n'
             'signal.signal(signal.SIGTERM,stop)\nsignal.signal(signal.SIGHUP,stop)\n'
             'code=p.wait()\nrecord("end",code)\nraise SystemExit(code)\n')
    ssh_config = ('Port '+str(port['ssh'])+'\nListenAddress 0.0.0.0\nHostKey '+root+'/host_key\nPidFile '+root+'/sshd.pid\nAuthorizedKeysFile '+root+'/authorized_keys\n'
                  'PermitRootLogin yes\nPasswordAuthentication no\nPubkeyAuthentication yes\nUsePAM no\nStrictModes no\n'
                  'Subsystem sftp /usr/lib/openssh/sftp-server\nForceCommand '+root+'/ssh-command\n')
    values = {'bin/systemctl': full_service_adapter(), 'bin/busctl': full_service_adapter(), 'service-guard.py': guard.encode(),
              'ssh-command': force.encode(), 'udp-dns.py': SOCKS_DNS.encode(), 'sshd_config': ssh_config.encode(), 'host_key': host_key.read_bytes(),
              'authorized_keys': new_key.with_suffix('.pub').read_bytes(),
              'etc-xui/agent/config.json': json.dumps({'traffic_interval': '1s', 'state_db_path': root+'/var/state.db', 'ipc_socket_path': root+'/agent.sock', 'core': {'type': 'xray', 'api_address': api}}).encode(),
              'var/active.json': json.dumps(initial).encode(), 'service/loaded.json': json.dumps(argv).encode(),
              'units/xray.service': ('[Unit]\nDescription=Owned WARP2147 proof Core\n[Service]\nType=simple\nExecStart='+shlex.join(argv)+'\n').encode()}
    for arm in ['direct','warp']:values[arm+'-client.json'] = json.dumps(client_config(port['client'],port[arm],fixture['uuid'])).encode()
    for name,data in values.items():
        target = directory/name;target.parent.mkdir(mode=0o700, parents=True, exist_ok=True);write(target,data)
        if name.startswith('bin/') or name == 'ssh-command':target.chmod(0o700)
    for name in ['service-guard.py','ssh-command']:compile(values[name],name,'exec')
    files = {name: {'bytes': len(data), 'sha256': hashlib.sha256(data).hexdigest()} for name,data in values.items()}
    assert sum(row['bytes'] for row in files.values()) <= 65536, 'static auxiliary transfer exceeds grant'
    write(run/'auxiliary-manifest.json', {'files': files, 'total_bytes': sum(row['bytes'] for row in files.values()),
          'node_id': fixture['node_id'], 'service_adapter_source': 'tools/client-observation-proof/node_runtime.go:pushServiceTools',
          'preparation_source': 'tools/verification/controller-recovery.py:Proof.prepare_node', 'remote_execution': False})
    return files


def full_userspace_artifact(response):
    assert response['json']==response['config'], 'complete Compiler config/json differ'
    rows=[r for r in response['json']['outbounds'] if r['protocol']=='wireguard']
    assert rows and all(r['settings'].get('noKernelTun') is True for r in rows), 'every runtime WG, including ordinary fixture, must be typed userspace before Compile; no final JSON correction'


FULL_SETUP = r'''
import base64,runpy,tarfile
check_private(keeper)
assert os.getpid() in {int(v) for v in cg.joinpath('cgroup.procs').read_text().split()}
capacity=os.statvfs(root);assert capacity.f_blocks*capacity.f_frsize==spec['tmpfs_limit_bytes'],'actual tmpfs limit differs'
dump('setup-runner.json',identity(os.getpid()))
archive=spec['archive'];payload=root/'payload.tar.gz'
with payload.open('xb') as target:
 remaining=archive['compressed_bytes']
 while remaining:
  chunk=sys.stdin.buffer.read(min(1024*1024,remaining));assert chunk,'truncated base bundle'
  target.write(chunk);remaining-=len(chunk)
assert digest(payload)==archive['sha256']
aux=json.loads(sys.stdin.buffer.read(65537));assert set(aux)==set(spec['auxiliary']['files'])
(root/'bin').mkdir(mode=0o700)
with tarfile.open(payload,'r:gz') as bundle:
 members=bundle.getmembers()
 assert len(members)==3 and {m.name.removeprefix('./') for m in members}==set(spec['binaries'])
 for member in members:
  name=member.name.removeprefix('./');wanted=spec['binaries'][name]
  assert member.isfile() and member.size==wanted['bytes']
  with bundle.extractfile(member) as source,(root/'bin'/name).open('xb') as target:
   while True:
    chunk=source.read(1024*1024)
    if not chunk:break
    target.write(chunk)
  (root/'bin'/name).chmod(0o700);assert digest(root/'bin'/name)==wanted['sha256']
for name,data in aux.items():
 assert not name.startswith('/') and '..' not in Path(name).parts
 raw=base64.b64decode(data,validate=True);wanted=spec['auxiliary']['files'][name]
 assert len(raw)==wanted['bytes'] and hashlib.sha256(raw).hexdigest()==wanted['sha256']
 path=root/name;path.parent.mkdir(mode=0o700,parents=True,exist_ok=True);path.write_bytes(raw)
 path.chmod(0o700 if name.startswith('bin/') or name=='ssh-command' else 0o600)
assert not used_ports(ports),'full task port conflict'
assert memory_available()>=spec['normal_service_reserve_bytes']+spec['process_rss_budget_bytes']
binds={'/etc/xui':str(root/'etc-xui'),'/var/lib/xui':str(root/'var'),'/etc/systemd/system':str(root/'units'),
       '/usr/bin/systemctl':str(root/'bin/systemctl'),'/usr/bin/busctl':str(root/'bin/busctl')}
for target,source in binds.items():
 assert Path(target).exists(),'canonical bind anchor missing; no host mkdir'
 subprocess.run(['/usr/bin/mount','-n','--bind',source,target],check=True,timeout=5)
 a=Path(target).stat();b=Path(source).stat();assert (a.st_dev,a.st_ino)==(b.st_dev,b.st_ino)
os.environ.update(PATH=str(root/'bin')+':/usr/sbin:/usr/bin:/sbin:/bin',XUI_PUSH_SERVICE_ROOT=str(root/'service'),
                  XUI_PUSH_API='127.0.0.1:'+str(spec['ports']['api']),TMPDIR=str(root),GOMEMLIMIT='64MiB',GOGC='50')
immutable={k:v for k,v in spec['auxiliary']['files'].items() if k not in ['var/active.json','service/loaded.json','units/xray.service']}
binding={'spec':spec,'keeper':keeper,'binds':binds,'immutable':immutable,'binaries':spec['binaries'],'started_monotonic':full_started_monotonic}
dump('runtime-binding.json',binding)
g=runpy.run_path(str(root/'service-guard.py'));g['service_guard']()
assert Path('/run/sshd').is_dir(),'sshd privilege separation directory absent; no host mkdir'
monitor_prefix='spec='+repr(spec)+'\nkeeper='+repr(keeper)+'\nnormal={}\nports='+repr(ports)+'\n'
with (root/'monitor.log').open('wb') as log:
 monitor=subprocess.Popen(['/usr/bin/python3','-B','-c',monitor_prefix+common+monitor_code],stdin=subprocess.DEVNULL,stdout=log,stderr=subprocess.STDOUT,start_new_session=True)
deadline=time.monotonic()+5
while not (root/'monitor-identity.json').exists():
 assert monitor.poll() is None and time.monotonic()<deadline,'task monitor did not start';time.sleep(.05)
check_identity(json.loads((root/'monitor-identity.json').read_text()))
# Direct prepare_node reuse: normal dry-run writes metadata, state and units;
# it skips systemd. Its temporary duplicate agent is verified and moved over
# the original identical task binary before the runtime/archive budget stage.
assert os.statvfs(root).f_bavail*os.statvfs(root).f_frsize>=spec['binaries']['xnode-agent']['bytes']+spec['runtime_bytes_max']
with (root/'init.json').open('wb') as log:
 subprocess.run([str(root/'bin/xnode'),'init','-node-id',spec['node_id'],'-root',str(root/'init'),'-state-db',str(root/'var/state.db'),
                 '-agent-binary',str(root/'bin/xnode-agent'),'-dry-run','-json'],stdout=log,stderr=subprocess.STDOUT,check=True,timeout=25)
installed=root/'init/usr/local/bin/xnode-agent'
assert digest(installed)==spec['binaries']['xnode-agent']['sha256']
os.replace(installed,root/'bin/xnode-agent');g['service_guard']()
with (root/'sshd-check.log').open('wb') as log:
 subprocess.run(['/usr/sbin/sshd','-t','-f',str(root/'sshd_config')],stdout=log,stderr=subprocess.STDOUT,check=True,timeout=5)
with (root/'service-start.log').open('wb') as log:
 subprocess.run(['/usr/bin/systemctl','start','xray.service'],stdout=log,stderr=subprocess.STDOUT,check=True,timeout=10)
children=[]
for name,argv in [('agent',[str(root/'bin/xnode-agent')]),('sshd',['/usr/sbin/sshd','-D','-e','-f',str(root/'sshd_config')])]:
 with (root/(name+'.log')).open('wb') as log:
  child=subprocess.Popen(argv,stdin=subprocess.DEVNULL,stdout=log,stderr=subprocess.STDOUT,start_new_session=True)
 children.append((name,child));deadline=time.monotonic()+5
 while True:
  assert child.poll() is None,name+' exited before identity capture'
  me=identity(child.pid)
  if me['executable']==os.path.realpath(argv[0]):break
  assert time.monotonic()<deadline;time.sleep(.01)
 g['record_process'](child.pid);dump(name+'-identity.json',me)
deadline=time.monotonic()+10
while not (root/'agent.sock').is_socket() or not owns_listener(children[1][1].pid,spec['ports']['ssh']):
 assert all(child.poll() is None for _,child in children),'task Agent/SSH exited'
 assert time.monotonic()<deadline,'task Agent/SSH readiness deadline';time.sleep(.1)
g['service_guard']()
dump('ready-safe.json',{'node_id':spec['node_id'],'keeper':keeper,'agent':identity(children[0][1].pid),
     'sshd':identity(children[1][1].pid),'core':json.loads((root/'service/core-identity.json').read_text()),
     'binds_verified':True,'official_core':True,'xnode_init_dry_run_only':True,'executor':'PM16-2147',
     'actual_tmpfs_limit_bytes':capacity.f_blocks*capacity.f_frsize,
     'actual_limits':{key:cg.joinpath(key).read_text().strip() for key in ['memory.max','memory.swap.max','pids.max']}})
print((root/'ready-safe.json').read_text(),flush=True)
'''

FULL_MONITOR = r'''
check_private(keeper)
dump('monitor-identity.json',identity(os.getpid()))
peak=0
while not (root/'collecting').exists():
 try:
  check_private(keeper)
  for key,wanted in [('memory.max',spec['cgroup_memory_max_bytes']),('memory.swap.max',0),('pids.max',96)]:
   assert cg.joinpath(key).read_text().strip()==str(wanted),'task cgroup limit changed'
  rss=task_rss();peak=max(peak,rss)
  assert rss<=spec['process_rss_budget_bytes'],'task RSS budget exceeded'
  assert memory_available()>=spec['normal_service_reserve_bytes'],'normal memory reserve exhausted'
  assert time.monotonic()-json.loads((root/'runtime-binding.json').read_text())['started_monotonic']<=1200,'full run deadline exceeded'
  events=dict(line.split() for line in cg.joinpath('memory.events').read_text().splitlines())
  assert int(events['oom'])==0 and int(events['oom_kill'])==0,'task OOM observed'
  excluded={root/'payload.tar.gz',root/'evidence.tar.gz',*(root/'bin'/name for name in spec['binaries']),*(root/name for name in spec['auxiliary']['files'])}
  for name in ['init/usr/local/bin/xnode-agent','init/usr/local/bin/xnode-agent.install-new']:
   path=root/name
   if path.exists():assert path.stat().st_size<=spec['binaries']['xnode-agent']['bytes'];excluded.add(path)
  size=sum(p.stat().st_size for p in root.rglob('*') if p.is_file() and p not in excluded)
  # Mutable active/loaded/unit files are runtime payload, not static inputs.
  size+=sum((root/name).stat().st_size for name in ['var/active.json','service/loaded.json','units/xray.service'])
  assert size<=spec['runtime_bytes_max'],'generated config/DB/log budget exceeded'
  dump('budget-safe.json',{'peak_task_rss_bytes':peak,'current_task_rss_bytes':rss,'runtime_bytes':size,'memory_current':int(cg.joinpath('memory.current').read_text()),'memory_peak':int(cg.joinpath('memory.peak').read_text()),'memory_events':events})
  # Kernel cgroup + exact private mount association records SSH descendants,
  # including short-lived normal CLI and SFTP children, without PID guesses.
  rows=[]
  for pid in {int(v) for v in cg.joinpath('cgroup.procs').read_text().split()}:
   try:
    me=identity(pid);assert me['namespace']==keeper['namespace'],'task child escaped private namespace'
    rows.append(me)
   except FileNotFoundError:pass
  dump('active-processes.json',rows)
 except Exception as error:
  dump('budget-failed.json',{'type':type(error).__name__,'reason':str(error)})
  # Stop only exact currently associated own children. Keep keeper/originals.
  for pid in {int(v) for v in cg.joinpath('cgroup.procs').read_text().split()}-{keeper['pid'],os.getpid()}:
   try:
    me=identity(pid);assert me['namespace']==keeper['namespace'];fd=os.pidfd_open(pid)
    try:check_identity(me);signal.pidfd_send_signal(fd,signal.SIGTERM)
    finally:os.close(fd)
   except ProcessLookupError:pass
  break
 time.sleep(.5)
'''

FULL_COLLECT = r'''
import tarfile
check_private(keeper)
if (root/'collection-receipt.json').exists():
 receipt=json.loads((root/'collection-receipt.json').read_text())
 assert digest(root/'evidence.tar.gz')==receipt['evidence_sha256'] and (root/'evidence.tar.gz').stat().st_size==receipt['evidence_bytes']
 print(json.dumps(receipt),flush=True);sys.exit(0)
(root/'collecting').touch()
time.sleep(.6)
rows=[]
for pid in {int(v) for v in cg.joinpath('cgroup.procs').read_text().split()}-{keeper['pid'],os.getpid()}:
 try:
  me=identity(pid);assert me['namespace']==keeper['namespace'],'unassociated child; keeper retained'
  assert Path('/proc',str(pid),'cgroup').read_text().strip()=='0::/'+cg.name,'child cgroup changed; keeper retained'
  fd=os.pidfd_open(pid)
 except (FileNotFoundError,ProcessLookupError):
  assert not Path('/proc',str(pid)).exists(),'PID still present with unknown identity; keeper retained'
  continue
 try:
  check_identity(me)
  assert Path('/proc',str(pid),'cgroup').read_text().strip()=='0::/'+cg.name,'child cgroup changed; keeper retained'
  signal.pidfd_send_signal(fd,signal.SIGTERM)
  poll=select.poll();poll.register(fd,select.POLLIN)
  if not poll.poll(5000):
   check_identity(me)
   assert Path('/proc',str(pid),'cgroup').read_text().strip()=='0::/'+cg.name,'child cgroup changed; keeper retained'
   signal.pidfd_send_signal(fd,signal.SIGKILL);assert poll.poll(5000)
  rows.append(me)
 finally:os.close(fd)
assert {int(v) for v in cg.joinpath('cgroup.procs').read_text().split()}<={keeper['pid'],os.getpid()},'task children remain'
assert not used_ports(ports),'task listener remains'
originals={name:({'bytes':(root/'bin'/name).stat().st_size,'sha256':digest(root/'bin'/name)} if (root/'bin'/name).is_file() else None) for name in spec['binaries']}
dump('collection-safe.json',{'executor':'PM16-2147','original_binaries_verified':originals==spec['binaries'],'originals':originals,'task_children_stopped':True,'task_ports_free':True,
     'keeper_held_for_preservation_ack':True,'stopped':rows,'budget_failed':(root/'budget-failed.json').exists()})
class BoundedArchive:
 def __init__(self,stream):self.stream=stream;self.bytes=0
 def write(self,data):
  assert self.bytes+len(data)<=spec['evidence_bytes_max'],'archive limit; retain partial original without replacement'
  result=self.stream.write(data);self.bytes+=result;return result
 def flush(self):self.stream.flush()
with (root/'evidence.tar.gz').open('xb') as output,tarfile.open(fileobj=BoundedArchive(output),mode='w:gz') as evidence:
 for file in sorted(root.rglob('*')):
  if file.is_file() and file!=root/'evidence.tar.gz':evidence.add(file,arcname=str(file.relative_to(root)),recursive=False)
assert (root/'evidence.tar.gz').stat().st_size<=spec['evidence_bytes_max'],'archive exceeds grant; keep original tmpfs'
index={str(p.relative_to(root)):{'bytes':p.stat().st_size,'sha256':digest(p)} for p in root.rglob('*') if p.is_file() and p.name not in ['evidence.tar.gz','collection-receipt.json']}
receipt={'evidence_sha256':digest(root/'evidence.tar.gz'),'evidence_bytes':(root/'evidence.tar.gz').stat().st_size,
      'original_index':index,'collection':json.loads((root/'collection-safe.json').read_text()),'keeper_held_for_preservation_ack':True}
dump('collection-receipt.json',receipt)
print(json.dumps(receipt),flush=True)
'''


SOCKS_DNS = r'''
import socket,struct,secrets,json,sys
port=int(sys.argv[1]);transaction=secrets.randbelow(65536)
query=struct.pack('!HHHHHH',transaction,0x0100,1,0,0,0)+b'\x07example\x03com\x00'+struct.pack('!HH',1,1)
def take(stream,size):
 result=b''
 while len(result)<size:
  chunk=stream.recv(size-len(result));assert chunk,'SOCKS connection closed';result+=chunk
 return result
with socket.create_connection(('127.0.0.1',port),timeout=25) as control,socket.socket(socket.AF_INET,socket.SOCK_DGRAM) as udp:
 control.settimeout(25);udp.settimeout(25);udp.bind(('127.0.0.1',0))
 control.sendall(b'\x05\x01\x00');assert take(control,2)==b'\x05\x00'
 control.sendall(b'\x05\x03\x00\x01\x00\x00\x00\x00\x00\x00')
 head=take(control,4);assert head[:3]==b'\x05\x00\x00'
 if head[3]==1:host=socket.inet_ntoa(take(control,4))
 elif head[3]==3:host=take(control,take(control,1)[0]).decode()
 else:raise AssertionError('unexpected SOCKS UDP relay address')
 relay_port=struct.unpack('!H',take(control,2))[0]
 if host=='0.0.0.0':host='127.0.0.1'
 packet=b'\x00\x00\x00\x01'+socket.inet_aton('1.1.1.1')+struct.pack('!H',53)+query
 udp.sendto(packet,(host,relay_port));reply,source=udp.recvfrom(65535)
 assert reply[:3]==b'\x00\x00\x00' and source[1]==relay_port,'unexpected SOCKS UDP datagram'
 offset=4
 if reply[3]==1:offset+=4
 elif reply[3]==3:offset+=1+reply[4]
 elif reply[3]==4:offset+=16
 else:raise AssertionError('unknown SOCKS datagram address')
 dns=reply[offset+2:];identifier,flags,questions,answers,_,_=struct.unpack('!HHHHHH',dns[:12])
 assert identifier==transaction and flags&0x8000 and flags&15==0 and questions==1 and answers>0,'DNS transaction/RCODE/answer mismatch'
 def skip_name(at):
  while dns[at]:
   if dns[at]&0xc0==0xc0:return at+2
   at+=1+dns[at]
  return at+1
 at=skip_name(12)+4;addresses=[]
 for _ in range(answers):
  at=skip_name(at);kind,cls,ttl,size=struct.unpack('!HHIH',dns[at:at+10]);at+=10
  if kind==1 and cls==1 and size==4:addresses.append(socket.inet_ntoa(dns[at:at+4]))
  at+=size
 assert addresses,'no actual DNS A answer'
 print(json.dumps({'query':'example.com','destination':'1.1.1.1:53','transaction':transaction,'rcode':flags&15,'answers':addresses,'udp_associate':True}))
'''

FULL_PROCESS = 'processes=[];owned=[];peak=0\n'+REMOTE_RUN.split('processes=[];owned=[];peak=0\n',1)[1].split("result={'stage'",1)[0]
FULL_NETWORK = r'''
check_private(keeper)
assert not (root/'budget-failed.json').exists(),'budget failure; no new network action'
assert plan['arm'] in ['direct','warp'] and plan['expect'] in ['off','on','blocked']
client_file=root/(plan['arm']+'-client.json')
assert digest(client_file)==spec['auxiliary']['files'][client_file.name]['sha256']
assert all(row['protocol']=='vless' for row in json.loads(client_file.read_text())['outbounds']), 'normal VLESS client only; no WG Core construction'
assert plan['url']==('https://www.cloudflare.com/cdn-cgi/trace' if plan['arm']=='direct' else 'https://1.1.1.1/cdn-cgi/trace')
os.environ.update(TMPDIR=str(root),GOMEMLIMIT='64MiB',GOGC='50')
result={'plan':plan,'executor':'PM16-2147','success':False}
try:
 client=start([str(root/'bin/xray'),'run','-c',str(root/(plan['arm']+'-client.json'))],plan['label']+'-client')
 ready(client,spec['ports']['client'])
 curl=start(['/usr/bin/curl','--silent','--show-error','--fail','--max-time','25','--noproxy','','--socks5-hostname',
             '127.0.0.1:'+str(spec['ports']['client']),plan['url']],plan['label']+'-trace')
 code=wait(curl,30);result['curl_exit']=code
 if plan['expect']=='blocked':assert code!=0,'restricted/bad-peer connection unexpectedly succeeded'
 else:
  assert code==0,'normal new trace connection failed'
  trace=dict(line.split('=',1) for line in (root/(plan['label']+'-trace.log')).read_text().splitlines() if '=' in line)
  result['warp']=trace.get('warp');result['ip']=trace.get('ip')
  assert trace.get('warp')==plan['expect'],'actual trace egress differs'
 if plan.get('udp'):
  dns=start(['/usr/bin/python3','-B',str(root/'udp-dns.py'),str(spec['ports']['client'])],plan['label']+'-udp-dns')
  assert wait(dns,30)==0,'normal user UDP/DNS failed'
  result['udp_dns']=json.loads((root/(plan['label']+'-udp-dns.log')).read_text())
 result['success']=True
finally:
 for process in reversed(processes):stop(process)
 result['peak_stage_rss_bytes']=peak;result['all_stage_children_stopped']=all(p.poll() is not None for p in processes)
 dump(plan['label']+'-safe.json',result)
print(json.dumps(result),flush=True)
'''


FULL_HOST_CHECK = r'''
assert os.readlink('/proc/self/ns/mnt')==os.readlink('/proc/1/ns/mnt'),'normal fingerprint check must stay outside task mount'
assert os.uname().machine=='x86_64' and os.geteuid()==0,'granted root/x86_64 target differs'
for tool in ['/usr/sbin/sshd','/usr/lib/openssh/sftp-server','/usr/bin/ssh-keygen','/usr/bin/systemctl','/usr/bin/busctl']:
 assert os.access(tool,os.X_OK),'full Node required executable missing; no allocation'
for path in ['/etc/xui','/var/lib/xui','/etc/systemd/system','/run/sshd']:
 assert Path(path).is_dir(),'existing private-bind/SSH anchor missing; no host mkdir'
normal_state()
extra=spec['normal_fingerprints']
assert len(extra['processes'])>=3 and len(extra['files'])>=3,'normal Agent/Core/443/DNS/config fingerprints incomplete'
for expected in extra['processes']:
 assert identity(expected['pid'])==expected,'normal PID-start-exe-namespace changed'
for expected in extra['files']:
 path=Path(expected['path'])
 assert path.is_absolute(),'normal fingerprint path must be exact'
 assert os.path.realpath(path)==expected['realpath'] and digest(path)==expected['sha256'],'normal config/DNS fingerprint changed'
assert any(row['path']=='/etc/resolv.conf' for row in extra['files']),'DNS fingerprint missing'
assert extra['https_pid'] in {p['pid'] for p in extra['processes']} and owns_listener(extra['https_pid'],443),'normal443 listener changed'
assert set(extra['parent_controls'])=={'cgroup.controllers','cgroup.subtree_control','memory.max','memory.swap.max','pids.max'},'parent control fingerprint incomplete'
for key,value in extra['parent_controls'].items():
 path=cg.parent/key
 assert (path.read_text() if path.exists() else None)==value,'parent control presence/content changed'
print(json.dumps({'normal_state':normal,'fingerprints_match':True,'task_ports_free':not used_ports(ports)}),flush=True)
'''


def full_specification(manifest):
    assert manifest['executor'] == 'PM16-2147' and manifest['runtime_target'] == 'landing'
    assert manifest['allowlist_revision'] == 4 and manifest['grant_sha256'] == FULL_GRANT_SHA256 and manifest['proposal_sha256'] == FULL_PROPOSAL_SHA256
    name, ports, controller_port = FULL_SCENARIOS[manifest['scenario_owner']]
    assert (manifest['host'],manifest['root'],manifest['cgroup']) == (
        '154.36.144.141','/run/xui-warp-2147/'+name,'/sys/fs/cgroup/xui-warp-2147-'+name)
    assert manifest['ports'] == ports and manifest['local_controller_port'] == controller_port
    assert manifest['max_active_remote_task_runs'] == 1 and manifest['authorized_executions'] == 1
    assert manifest['other_task_instances'] == [], 'another task instance recorded'
    assert manifest['preceding_scenarios_returned'] == ([] if manifest['scenario_owner']=='WORKER-PM16-2147' else ['WORKER-PM16-2147']), 'full scenario order/return differs'
    spec = {'root': manifest['root'], 'new_cgroup': manifest['cgroup'], 'ports': ports,
            'tmpfs_limit_bytes': 256*1024**2, 'cgroup_memory_max_bytes': 448*1024**2,
            'cgroup_memory_swap_max_bytes': 0, 'cgroup_pids_max': 96,
            'process_rss_budget_bytes': 192*1024**2, 'normal_service_reserve_bytes': 128*1024**2,
            'fresh_MemAvailable_minimum_bytes': 576*1024**2, 'runtime_bytes_max': 8*1024**2, 'evidence_bytes_max': 96*1024**2,
            'binaries': FULL_BINARIES, 'normal_fingerprints': manifest['normal_fingerprints'], 'normal_baseline':manifest['normal_baseline']}
    spec['archive'] = manifest['archive']
    assert manifest['limits'] == {k:spec[k] for k in ['tmpfs_limit_bytes','cgroup_memory_max_bytes','cgroup_memory_swap_max_bytes','cgroup_pids_max',
            'process_rss_budget_bytes','normal_service_reserve_bytes','fresh_MemAvailable_minimum_bytes','runtime_bytes_max','evidence_bytes_max']}, 'full runtime limits differ'
    assert {k:v for k,v in spec['archive'].items() if k != 'path'} == {
        'compressed_bytes': 40141389, 'expanded_file_bytes': 86587792,
        'sha256': 'ad42da5273ca8acd1fcdbbc53f815a68dba184436230d3e20416ef1a2f14808a', 'files': FULL_BINARIES}
    assert spec['archive']['compressed_bytes']+spec['archive']['expanded_file_bytes']+spec['runtime_bytes_max']+spec['evidence_bytes_max']+65536 <= spec['tmpfs_limit_bytes']
    return spec


def local_runtime_fixture(args, source, run, cfg):
    """Reuse a sealed own local chain; one ordinary-WG control Save, no WARP GET."""
    import shutil
    source=Path(source).resolve();run=Path(run).resolve();run.mkdir(mode=0o700,parents=True,exist_ok=False)
    original=read_private(source/'result-safe.json');assert original['success'] and original['local_processes_stopped'] and original['full14_presealed']
    seal=read_private(source/'oracle-seal.json')
    for name in ['baseline-oracle.json','saved-oracle.json','expected-document.json']:
        assert hashlib.sha256((source/name).read_bytes()).hexdigest()==seal[name], 'source pre-Compile seal differs'
    prior=read_private(source/'saved-oracle.json');assert prior==read_private(source/'browser/browser-compiled-response.json')
    source_input=read_private(source/'input.json')
    assert cfg['name']==source_input['name'] and cfg['source']==source_input['source'],'prepared source identity differs from scenario input'
    expected_document=read_private(source/'expected-document.json');fixture=read_private(source/'fixture.json')
    assert cfg.get('ordinary_wireguard_userspace') is True, 'runtime ordinary WG choice must be explicit'
    ordinary=next(r for r in expected_document['outbounds'] if r['id']=='outbound-2')
    already_userspace=ordinary['wireguard'].get('no_kernel_tun') is True
    ordinary['wireguard']['no_kernel_tun']=True
    expected=copy.deepcopy(prior)
    for arm in ['config','json']:next(r for r in expected[arm]['outbounds'] if r['tag']==ordinary['tag'])['settings']['noKernelTun']=True
    full_userspace_artifact(expected)
    with closing(sqlite3.connect('file:'+str(source/'controller.db')+'?mode=ro',uri=True)) as db:
        row=db.execute('SELECT document FROM node_drafts WHERE node_id=?',(fixture['node_id'],)).fetchone()
        assert json.loads(row[0])==read_private(source/'expected-document.json'),'source DB changed since sealed local proof'
        with closing(sqlite3.connect(run/'controller.db')) as target:db.backup(target)
    (run/'controller.db').chmod(0o600)
    for name in ['controller.key','fixture.json']:shutil.copyfile(source/name,run/name);(run/name).chmod(0o600)
    (run/'browser').mkdir(mode=0o700)
    for name in ['parameters.json','added.json']:
        shutil.copyfile(source/'browser'/name,run/'browser'/name);(run/'browser'/name).chmod(0o600)
    if (source/'browser/account.json').exists():shutil.copyfile(source/'browser/account.json',run/'browser/account.json');(run/'browser/account.json').chmod(0o600)
    write(run/'input.json',cfg);write(run/'baseline-oracle.json',prior);write(run/'saved-oracle.json',expected);write(run/'expected-document.json',expected_document)
    write(run/'oracle-seal.json',{name:hashlib.sha256((run/name).read_bytes()).hexdigest() for name in ['baseline-oracle.json','saved-oracle.json','expected-document.json']})
    if getattr(args,'oracle_destination',None):
        target=Path(args.oracle_destination)
        if target.exists():assert read_private(target)==expected,'owner runtime oracle differs before Compile'
        else:
            with target.open('xb') as output:output.write((run/'saved-oracle.json').read_bytes())
            target.chmod(0o600)
    write(run/'controller.json',{'database':{'path':str(run/'controller.db')},'http':{'enabled':True,'bind_address':'127.0.0.1','port':cfg['controller_port']},
                                'https':{'enabled':False},'secret_codec':{'key_file':str(run/'controller.key')}})
    browser_input={**cfg,'base_url':'http://127.0.0.1:'+str(cfg['controller_port']),'node_id':fixture['node_id'],'out':str(run/'browser'),'read_ordinary_userspace':True}
    write(run/'browser-input.json',browser_input)
    last=browser_snapshot(run/'controller.db',run,'before-runtime-control');processes=[];children=[];audit=[]
    result={'success':False,'remote_execution':False,'WARP_requests':0,'source_reused_without_registration':str(source)}
    try:
        for mode in (['reread'] if already_userspace else ['runtime-fixture','reread']):
            with socket.socket() as probe:
                probe.setsockopt(socket.SOL_SOCKET,socket.SO_REUSEADDR,1)
                probe.bind(('127.0.0.1',cfg['controller_port']))
            controller=start([str(Path(args.controller).resolve()),'-config',str(run/'controller.json')],run/(mode+'-controller.log'),processes,run)
            wait_port(cfg['controller_port'],controller)
            command=['node',str(Path(__file__).with_name('warp.browser.mjs').resolve()),'--input',str(run/'browser-input.json'),'--module',args.module,'--chrome',args.chrome,
                     '--mode',mode,'--oracle',str(run/'saved-oracle.json'),'--coordinated','true']
            with (run/(mode+'-browser.log')).open('wb') as log:
                child=subprocess.Popen(command,stdin=subprocess.PIPE,stdout=subprocess.PIPE,stderr=log,text=True,bufsize=1);children.append(child)
                while True:
                    assert select.select([child.stdout],[],[],60)[0],'runtime fixture browser deadline'
                    line=child.stdout.readline()
                    if not line:break
                    if not line.startswith('{'):continue
                    phase=json.loads(line).get('checkpoint')
                    if not phase:continue
                    current=browser_snapshot(run/'controller.db',run,mode+'-'+phase)
                    if phase=='saved':
                        old=last['tables']['node_drafts'];new=current['tables']['node_drafts'];columns=old['columns']
                        before=next(r for r in old['rows'] if r[columns.index('node_id')]==fixture['node_id']);after=next(r for r in new['rows'] if r[columns.index('node_id')]==fixture['node_id'])
                        changed={key for key,a,b in zip(columns,before,after) if a!=b}
                        assert changed=={'document','draft_version','updated_at'} and after[columns.index('draft_version')]==before[columns.index('draft_version')]+1
                        assert json.loads(after[columns.index('document')])==expected_document
                        normalized=copy.deepcopy(current);row=next(r for r in normalized['tables']['node_drafts']['rows'] if r[columns.index('node_id')]==fixture['node_id'])
                        for key in changed:row[columns.index(key)]=before[columns.index(key)]
                        assert normalized==last,'runtime control Save changed unrelated DB data'
                    else:assert current==last,'pure runtime controls/Compile changed DB'
                    last=current;audit.append({'mode':mode,'phase':phase,'passed':True});child.stdin.write('continue\n');child.stdin.flush()
                assert child.wait(timeout=10)==0,'runtime control browser failed'
            controller.terminate();controller.wait(timeout=15)
            current=browser_snapshot(run/'controller.db',run,mode+'-stopped');assert current==last;last=current
            requests=read_private(run/'browser'/('browser-'+mode+'-requests.json'))
            assert not any(r['path'].startswith('/api/v1/warp/') for r in requests),'runtime fixture must not replay account request'
        result.update(success=True,full14_presealed=True,local_processes_stopped=True,controller_pids=[p.pid for p in processes],audit=audit)
    finally:
        for p in reversed(children+processes):
            if p.poll() is None:p.terminate();p.wait(timeout=15)
        result['local_processes_stopped']=all(p.poll() is not None for p in children+processes)
        write(run/'result-safe.json',result)
    return run


def full_refresh_auxiliary(run,state,spec):
    """Update only the generated guard of an unstarted, owner-sealed prepare."""
    assert state['stage']=='prepared_not_started' and state['keeper'] is None, 'never refresh an attempted/consumed run'
    raw=full_guard_source().encode();compile(raw,'service-guard.py','exec')
    files=spec['auxiliary']['files'];name='service-guard.py'
    wanted={'bytes':len(raw),'sha256':hashlib.sha256(raw).hexdigest()}
    if files[name]==wanted:
        print(json.dumps({'auxiliary_changed':False,'account_requests':0,'remote_execution':False}),flush=True);return
    manifest=read_private(run/'auxiliary-manifest.json');transfer=read_private(run/'auxiliary-transfer.json')
    assert manifest['files']==files and set(transfer)==set(files)
    for key in files:assert base64.b64decode(transfer[key],validate=True)==(run/'auxiliary'/key).read_bytes()
    backup=run/('auxiliary-refresh-'+uuid.uuid4().hex);backup.mkdir(mode=0o700)
    for key in ['auxiliary/service-guard.py','auxiliary-manifest.json','auxiliary-transfer.json','prepared-spec.json','workflow-state.json']:
        target=backup/key;target.parent.mkdir(mode=0o700,parents=True,exist_ok=True);write(target,(run/key).read_bytes())
    old=files[name];files[name]=wanted;manifest['files']=files
    manifest['total_bytes']=sum(row['bytes'] for row in files.values());assert manifest['total_bytes']<=65536
    transfer[name]=base64.b64encode(raw).decode()
    assert len((json.dumps(transfer,indent=2)+'\n').encode())<=65536
    write(run/'auxiliary'/name,raw);write(run/'auxiliary-manifest.json',manifest);write(run/'auxiliary-transfer.json',transfer)
    write(run/'prepared-spec.json',spec)
    state['auxiliary_manifest_sha256']=hashlib.sha256((run/'auxiliary-manifest.json').read_bytes()).hexdigest()
    write(run/'workflow-state.json',state)
    result={'changed_auxiliary':{name:{'before':old,'after':wanted}},'auxiliary_manifest_sha256':state['auxiliary_manifest_sha256'],
            'preserved_previous_material':str(backup),'account_requests':0,'browser_or_Controller_started':False,'remote_execution':False,
            'source_input_oracle_unchanged':True,'PM_review_new_source_and_auxiliary_hash_required':True}
    write(backup/'refresh-safe.json',result);print(json.dumps(result),flush=True)


def workflow(args):
    """One scoped caller; prepare locally, PM reviews then runs once, ACK release."""
    assert args.executor == 'PM16-2147', 'full workflow remote executor is PM16-2147 only'
    assert args.stage in ['prepare','refresh-auxiliary'], 'r4 exhausted: remote full stages disabled until a real new grant and exact binding are frozen'
    cfg = read_private(args.input);manifest = read_private(args.runtime_manifest);spec = full_specification(manifest)
    assert cfg['name'].startswith('worker-pine' if manifest['scenario_owner']=='WORKER-PM16-2147' else 'pm-maple'), 'owner input namespace differs'
    assert cfg['controller_port'] == manifest['local_controller_port']
    assert all(cfg[key+'_port'] == spec['ports'][key] for key in ['direct','warp','api','client'])
    run = Path(args.out).resolve()
    if args.stage == 'prepare':
        primary_source=cfg.get('source_runs',{}).get(cfg['source']) or cfg.get('prepared_local_run')
        if cfg.get('source_runs',{}).get(cfg['source']) and cfg.get('prepared_local_run'):
            assert Path(primary_source).resolve()==Path(cfg['prepared_local_run']).resolve(), 'conflicting primary source proof paths; no account action'
        other_source='import' if cfg['source']=='generate' else 'generate'
        assert cfg.get('source_runs',{}).get(other_source) or cfg.get('other_source_tag'), 'declare the second source input/tag before any account action'
        # Fail binary prerequisites before any new local account action.
        for name,path in [('xray',args.core),('xnode',args.xnode),('xnode-agent',args.agent)]:
            path=Path(path);wanted=FULL_BINARIES[name]
            assert path.stat().st_size == wanted['bytes'] and hashlib.sha256(path.read_bytes()).hexdigest() == wanted['sha256'], 'production binary differs from grant'
        run.mkdir(mode=0o700,parents=True,exist_ok=False)
        write(run/'input.json',cfg)
        # Reuse an already genuinely completed owner-local browser chain
        # without replaying its registration. The PM writes only this new out.
        if primary_source:
            local_args=argparse.Namespace(**vars(args));local_args.oracle_destination=args.oracle
            local=local_runtime_fixture(local_args,primary_source,run/'local',cfg)
        else:
            local = run/'local'
            assert cfg.get('ordinary_wireguard_userspace') is True, 'full new typed fixture requires explicit ordinary_wireguard_userspace=true'
            local_args = argparse.Namespace(**vars(args));local_args.out = str(local);local_args.oracle_destination = args.oracle
            local_browser(local_args)
        fixture = read_private(local/'fixture.json');spec['node_id'] = fixture['node_id']
        assert read_private(args.oracle) == read_private(local/'saved-oracle.json')
        full_userspace_artifact(read_private(args.oracle))
        # Both public source actions belong to the local capability proof.
        # Only the selected primary account is used by this one remote run.
        # Reuse completed owner source proofs through controls, never replay
        # their registration/GET merely to choose a userspace ordinary fixture.
        other_source='import' if cfg['source']=='generate' else 'generate'
        other_args=argparse.Namespace(**vars(args));other_args.out=str(run/('local-'+other_source));other_args.oracle_destination=str(run/(other_source+'-full14-oracle.json'))
        if cfg.get('source_runs',{}).get(other_source):
            source=Path(cfg['source_runs'][other_source]);other_cfg=read_private(source/'input.json')
            assert other_cfg['source']==other_source and other_cfg['name'].startswith('worker-pine' if manifest['scenario_owner']=='WORKER-PM16-2147' else 'pm-maple')
            other_cfg.update(ordinary_wireguard_userspace=True,invalid_token_check=False)
            local_runtime_fixture(other_args,source,other_args.out,other_cfg)
        else:
            other_cfg={**cfg,'source':other_source,'tag':cfg['other_source_tag'],'invalid_token_check':False}
            write(run/'other-source-input.json',other_cfg);other_args.input=str(run/'other-source-input.json')
            local_browser(other_args)
        write(run/'two-source-local-safe.json',{'primary':cfg['source'],'other':other_source,'both_sources_actual_controls_Save_restart_full14':True,
              'primary_result':str(local/'result-safe.json'),'other_result':str(Path(other_args.out)/'result-safe.json'),'remote_primary_account_only':True})
        spec['auxiliary'] = {'files':full_auxiliary(run,local,cfg,spec)}
        import base64
        write(run/'auxiliary-transfer.json',{name:base64.b64encode((run/'auxiliary'/name).read_bytes()).decode() for name in spec['auxiliary']['files']})
        assert (run/'auxiliary-transfer.json').stat().st_size <= 65536
        write(run/'prepared-spec.json',spec)
        write(run/'workflow-state.json',{'stage':'prepared_not_started','scenario_owner':manifest['scenario_owner'],'executor':args.executor,
              'source_input_sha256':hashlib.sha256(Path(args.input).read_bytes()).hexdigest(), 'oracle_sha256':hashlib.sha256(Path(args.oracle).read_bytes()).hexdigest(),
              'auxiliary_manifest_sha256':hashlib.sha256((run/'auxiliary-manifest.json').read_bytes()).hexdigest(),'keeper':None})
        print(json.dumps({'prepared':True,'remote_execution':False,'source':str(run),'auxiliary_bytes':sum(v['bytes'] for v in spec['auxiliary']['files'].values()),
                          'PM_source_auxiliary_identity_and_fresh_manifest_review_required':True}),flush=True)
        return
    state = read_private(run/'workflow-state.json');prepared = read_private(run/'prepared-spec.json')
    assert state['source_input_sha256'] == hashlib.sha256(Path(args.input).read_bytes()).hexdigest()
    assert state['oracle_sha256'] == hashlib.sha256(Path(args.oracle).read_bytes()).hexdigest()
    for key,value in spec.items():assert prepared[key] == value, 'frozen full specification changed'
    spec = prepared
    full_userspace_artifact(read_private(args.oracle))
    assert state['auxiliary_manifest_sha256'] == hashlib.sha256((run/'auxiliary-manifest.json').read_bytes()).hexdigest()
    for name,wanted in spec['auxiliary']['files'].items():
        file=run/'auxiliary'/name
        assert file.stat().st_size==wanted['bytes'] and hashlib.sha256(file.read_bytes()).hexdigest()==wanted['sha256']
    if args.stage=='refresh-auxiliary':
        full_refresh_auxiliary(run,state,spec);return
    assert manifest['review']['source_reviewed'] and manifest['review']['adapter_identity_reviewed'] and manifest['review']['auxiliary_manifest_sha256']==state['auxiliary_manifest_sha256'], 'PM material review missing'
    profile = read_private(args.profile)
    assert set(profile) <= {'host','username','key_file','ssh_port'} and profile['host']==manifest['host'] and profile.get('ssh_port',22)==22
    assert state['stage'] == 'prepared_not_started' if args.stage=='run' else state['keeper'] is not None
    # Copy of the already proved remote-seam SSH execution unit. It stays
    # private to this caller; no generic transport or product dependency.
    import paramiko
    ssh=paramiko.SSHClient();ssh.set_missing_host_key_policy(paramiko.AutoAddPolicy())
    ssh.connect(profile['host'],port=22,username=profile['username'],key_filename=profile['key_file'],allow_agent=False,look_for_keys=False,timeout=15)
    normal=manifest['normal_baseline'];ports=list(spec['ports'].values())
    prefix='spec='+repr(spec)+'\nnormal='+repr(normal)+'\nports='+repr(ports)+'\n'
    def execute(code, inputs=(), destination=None):
        calls=run/'ssh-calls';calls.mkdir(mode=0o700,exist_ok=True)
        call=uuid.uuid4().hex;output=Path(destination) if destination else calls/(call+'.stdout')
        error=calls/(call+'.stderr');channel=None;status=None;failure=None
        record={'id':call,'operation':args.stage,'workflow_stage':state['stage'],'started_at_ns':time.time_ns(),
                'code_sha256':hashlib.sha256((prefix+code).encode()).hexdigest()}
        try:
            with output.open('xb') as target,error.open('xb') as errors:
                channel=ssh.get_transport().open_session(timeout=15);channel.settimeout(120)
                channel.exec_command('/usr/bin/python3 -B -c '+shlex.quote(prefix+code))
                for input_path in inputs:
                    with open(input_path,'rb') as source:
                        for chunk in iter(lambda:source.read(1024*1024),b''):channel.sendall(chunk)
                channel.shutdown_write();deadline=time.monotonic()+120
                while True:
                    progressed=False
                    for ready,receive,sink in [(channel.recv_ready,channel.recv,target),(channel.recv_stderr_ready,channel.recv_stderr,errors)]:
                        while ready():
                            chunk=receive(1024*1024)
                            if not chunk:break
                            sink.write(chunk);progressed=True
                    if channel.exit_status_ready() and not channel.recv_ready() and not channel.recv_stderr_ready():
                        status=channel.recv_exit_status();break
                    if progressed:deadline=time.monotonic()+120
                    remaining=deadline-time.monotonic()
                    if remaining<=0:raise TimeoutError('SSH output idle timeout; preserve partial originals')
                    select.select([channel],[],[],remaining)
        except Exception as exception:
            failure=type(exception).__name__
            raise
        finally:
            if channel is not None:
                # An input/transport failure may precede the normal receive
                # loop. Preserve already received bytes before closing it.
                for ready,receive,path in [(channel.recv_ready,channel.recv,output),(channel.recv_stderr_ready,channel.recv_stderr,error)]:
                    with path.open('ab') as target:
                        while ready():
                            chunk=receive(1024*1024)
                            if not chunk:break
                            target.write(chunk)
                if status is None and channel.exit_status_ready():status=channel.recv_exit_status()
                channel.close()
            record.update(exit=status,exception_type=failure,completed_at_ns=time.time_ns())
            for name,path in [('stdout',output),('stderr',error)]:
                if path.exists():
                    path.chmod(0o600);record[name]={'path':str(path.relative_to(run)),'bytes':path.stat().st_size,
                                                'sha256':hashlib.sha256(path.read_bytes()).hexdigest()}
            with (calls/(call+'.json')).open('x') as target:json.dump(record,target,indent=2);target.write('\n')
            with (calls/'index.jsonl').open('a') as target:target.write(json.dumps(record)+'\n')
        if status:
            raise RuntimeError('full runtime stage failed; keep originals/keeper, no automatic retry; use this out --stage collect')
        return b'' if destination else output.read_bytes()
    def private(code, inputs=(), destination=None):
        keeper=state['keeper'];check='keeper='+repr(keeper)+'\n'+FULL_COMMON
        environment="os.environ.update(PATH=str(root/'bin')+':/usr/sbin:/usr/bin:/sbin:/bin',XUI_PUSH_SERVICE_ROOT=str(root/'service'),XUI_PUSH_API='127.0.0.1:'+str(spec['ports']['api']),TMPDIR=str(root),GOMEMLIMIT='64MiB',GOGC='50')\n"
        entry="me=identity(os.getpid())\nassert all(me[k]==bridge[k] for k in ['pid','start','executable']) and me['namespace']==keeper['namespace'] and bridge['namespace']!=me['namespace'],'namespace bridge/PID association differs'\ncg.joinpath('cgroup.procs').write_text(str(os.getpid()))\ncheck_private(keeper)\nif not (root/'collection-receipt.json').exists():\n with (root/'namespace-bridge-ledger.jsonl').open('a') as target:target.write(json.dumps({'before':bridge,'after':me})+'\\n')\n"
        inner=prefix+check+entry+environment+code
        outer=check+"check_identity(keeper)\nbridge=identity(os.getpid())\ninner='bridge='+repr(bridge)+'\\n'+"+repr(inner)+"\nos.execv('/usr/bin/nsenter',['nsenter','-t',str(keeper['pid']),'-m','--','/usr/bin/python3','-B','-c',inner])\n"
        return execute(outer,inputs,destination)
    try:
        if args.stage == 'run':
            # Exact frozen original base archive, then auxiliary stdin; secrets
            # never appear in the remote command argv or public output.
            archive=Path(spec['archive']['path']);assert archive.stat().st_size==40141389 and hashlib.sha256(archive.read_bytes()).hexdigest()==spec['archive']['sha256']
            write(run/'normal-before.json',json.loads(execute(REMOTE_COMMON+FULL_HOST_CHECK)))
            state.update(stage='bootstrap_requested');write(run/'workflow-state.json',state)
            # Preserve the verified bootstrap unit, adding only the full-run
            # timer receipt so upload/setup also count toward1200 seconds.
            boot_code=full_boot_source()
            boot=json.loads(execute('common='+repr(FULL_COMMON)+'\n'+FULL_COMMON+'\nfull_started_monotonic=time.monotonic()\n'+boot_code))
            state.update(keeper=boot['keeper'],full_started_monotonic=boot['full_started_monotonic'],stage='keeper_held');write(run/'workflow-state.json',state)
            setup='common='+repr(FULL_COMMON)+'\nfull_started_monotonic='+repr(state['full_started_monotonic'])+'\nmonitor_code='+repr(FULL_MONITOR)+'\n'+FULL_SETUP
            ready=json.loads(private(setup,[archive,run/'auxiliary-transfer.json']))
            write(run/'ready-safe.json',ready);state['stage']='node_running';write(run/'workflow-state.json',state)
            full_normal_consumer(args,run,cfg,spec,state,private)
            state['goal_proof_completed']=True;write(run/'workflow-state.json',state)
            full_collect(run,state,private,execute)
        elif args.stage == 'collect':
            full_collect(run,state,private,execute)
        elif args.stage == 'release':
            receipt=read_private(run/'collection-receipt.json');full_verify_evidence(run/state['evidence_file'],receipt)
            ack=read_private(args.preservation_ack)
            assert ack=={'owner':'PM16-2147','archive_sha256':receipt['evidence_sha256'],'readable':True,'original_hashes_verified':True}, 'explicit independent preservation ACK missing'
            write(run/'normal-before-release.json',json.loads(execute(REMOTE_COMMON+FULL_HOST_CHECK)))
            released=json.loads(execute('keeper='+repr(state['keeper'])+'\n'+REMOTE_COMMON+REMOTE_RELEASE))
            write(run/'normal-after-release.json',json.loads(execute(REMOTE_COMMON+FULL_HOST_CHECK)))
            state.update(stage='released',active_remote_instances=0,authorized_executions_remaining=0);write(run/'workflow-state.json',state)
            write(run/'release-safe.json',released);print(json.dumps(released),flush=True)
    except Exception:
        # No hidden cleanup or second network attempt. A known keeper remains
        # collectable; a bootstrap-unknown identity needs exact PM reconciliation.
        state['failed_stage']=state['stage'];write(run/'workflow-state.json',state)
        if args.stage == 'run' and state['keeper'] is not None and state['stage'] not in ['preservation_required','collection_requested']:
            try:full_collect(run,state,private,execute)
            except Exception as error:write(run/'collection-failure-safe.json',{'type':type(error).__name__,'keeper_retained':True,'manual_original_out_collection_required':True})
        raise
    finally:ssh.close()


def full_verify_evidence(path, receipt):
    assert path.stat().st_size==receipt['evidence_bytes'] and hashlib.sha256(path.read_bytes()).hexdigest()==receipt['evidence_sha256']
    with tarfile.open(path,'r:gz') as archive:
        members=archive.getmembers()
        assert len(members)==len(receipt['original_index']) and {m.name for m in members}==set(receipt['original_index'])
        for member in members:
            assert member.isfile() and member.name in receipt['original_index']
            wanted=receipt['original_index'][member.name]
            assert member.size==wanted['bytes'] and hashlib.sha256(archive.extractfile(member).read()).hexdigest()==wanted['sha256'], 'returned original differs'


def full_collect(run,state,private,execute):
    state['stage']='collection_requested';write(run/'workflow-state.json',state)
    receipt=json.loads(private(FULL_COLLECT));write(run/'collection-receipt.json',receipt)
    file=run/('full-evidence-'+uuid.uuid4().hex+'.tar.gz')
    private("check_private(keeper)\nwith (root/'evidence.tar.gz').open('rb') as source:\n while True:\n  chunk=source.read(1024*1024)\n  if not chunk:break\n  sys.stdout.buffer.write(chunk)\n",destination=file)
    full_verify_evidence(file,receipt)
    write(run/'normal-after-collect.json',json.loads(execute(REMOTE_COMMON+FULL_HOST_CHECK)))
    state.update(stage='preservation_required',evidence_file=file.name,active_remote_instances=1,authorized_executions_remaining=0)
    if state.get('goal_proof_completed'):
        state['goal_proof_completed']=(receipt['collection']['original_binaries_verified'] and not receipt['collection']['budget_failed'] and
           {'var/state.db','var/active.json','runtime-binding.json','payload.tar.gz','authorized_keys','host_key'}<=set(receipt['original_index']))
    write(run/'workflow-state.json',state)
    print(json.dumps({'preserved':True,'archive_sha256':receipt['evidence_sha256'],'keeper_held':True,'explicit_PM_independent_read_hash_ACK_required':True,
                      'full_goal_proof_completed':state.get('goal_proof_completed',False),'executor':'PM16-2147'}),flush=True)


def full_normal_consumer(args,run,cfg,spec,state,private):
    """Original production Controller/SPA/Push/policy/metering consumers."""
    local=run/'local';fixture=read_private(local/'fixture.json');node=fixture['node_id'];client=fixture['client_id']
    history=fixture.get('metering_fixture',{'node_quota_bytes':987654321,'client_quota_bytes':876543219,'client_usage':[93,17,9,2],'node_usage':[193,117,31]})
    expected=read_private(args.oracle);assert expected==read_private(local/'browser/browser-compiled-response.json')
    full_userspace_artifact(expected)
    database=local/'controller.db';before=browser_snapshot(database,run,'before-network')
    write(run/'controller.json',{'database':{'path':str(database)},'http':{'enabled':True,'bind_address':'127.0.0.1','port':cfg['controller_port']},
                                'https':{'enabled':False},'secret_codec':{'key_file':str(local/'controller.key')}})
    browser_input={**cfg,'base_url':'http://127.0.0.1:'+str(cfg['controller_port']),'node_id':node,'out':str(local/'browser')}
    write(run/'browser-input.json',browser_input)
    with socket.socket() as probe:
        probe.setsockopt(socket.SOL_SOCKET,socket.SO_REUSEADDR,1)
        probe.bind(('127.0.0.1',cfg['controller_port']))
    processes=[];controller=start([str(Path(args.controller).resolve()),'-config',str(run/'controller.json')],run/'controller-runtime.log',processes,run)
    base=browser_input['base_url'];proof={'executor':'PM16-2147','scenario_owner':state['scenario_owner'],'success':False,'network':[]}
    def browser(mode,label):
        oracle=copy.deepcopy(expected)
        if mode=='bad-peer':
            tag=read_private(local/'browser/added.json')['tag']
            for arm in ['config','json']:next(r for r in oracle[arm]['outbounds'] if r['tag']==tag)['settings']['peers'][0]['endpoint']='127.0.0.1:9'
        write(run/(label+'-presealed-oracle.json'),oracle)
        command=['node',str(Path(__file__).with_name('warp.browser.mjs').resolve()),'--input',str(run/'browser-input.json'),
                 '--module',args.module,'--chrome',args.chrome,'--mode',mode,'--oracle',str(run/(label+'-presealed-oracle.json'))]
        with (run/(label+'-browser.log')).open('wb') as log:
            process=subprocess.Popen(command,stdout=log,stderr=subprocess.STDOUT)
            try:assert process.wait(timeout=110)==0,'original browser action failed; do not repeat it'
            finally:
                if process.poll() is None:process.terminate();process.wait(timeout=15)
        task=read_private(local/'browser'/('push-'+mode+'-task.json'));write(run/(label+'-task.json'),task)
        assert task['node_id']==node and task['phase']=='applied' and task['status']=='succeeded'
        payload=task['payload'];receipt=payload.get('receipt');revision=payload['revision_id']
        if receipt:
            applied=receipt['data']['apply'];enforcement=receipt['data']['enforcement']
            assert receipt['ok'] and applied['nodeId']==node and applied['revisionId']==revision and applied['runningRevisionId']==revision
            assert applied['runtimeState']=='applied' and applied['status']=='succeeded'
            assert enforcement['NodeID']==node and enforcement['RevisionID']==revision and enforcement['Complete'] and enforcement['CoreRebuilt']
            assert enforcement['Core']=={'Binary':spec['root']+'/bin/xray','ConfigPath':spec['root']+'/var/active.json'}
        else:assert payload['observation']['runtime_confirmation'],'real runtime confirmation missing'
        association=json.loads(private("check_private(keeper)\nimport runpy\nrunpy.run_path(str(root/'service-guard.py'))['service_guard']()\nme=json.loads((root/'service/core-identity.json').read_text())\nrecord={'task_id':"+repr(task['id'])+",'node_id':spec['node_id'],'revision_id':"+repr(revision)+",'core':me,'active_sha256':digest(root/'var/active.json')}\ndump('task-association-'+record['task_id']+'.json',record)\nprint(json.dumps({'association':record,'active':json.loads((root/'var/active.json').read_text())}),flush=True)\n"))
        write(run/(label+'-actual-core.json'),association)
        if receipt:
            applied_stage=next(row for row in applied['stages'] if row['name']=='apply-config')
            assert applied_stage['detail']['rebuilt_pid']==str(association['association']['core']['pid']), 'same Task/Core PID differs'
            core=association['association']['core']
            assert enforcement['CoreBootID']==str(core['pid'])+':'+core['start'], 'same Task/Core lifetime differs'
        if label in ['initial-push','corrected-peer-push']:
            assert association['active']==expected['json'],'actual original Push config differs from complete Compiler JSON'
        elif label=='bad-peer-push':
            bad=copy.deepcopy(expected['json']);tag=read_private(local/'browser/added.json')['tag']
            next(r for r in bad['outbounds'] if r['tag']==tag)['settings']['peers'][0]['endpoint']='127.0.0.1:9'
            assert association['active']==bad,'bad peer changed unrelated original Compiler config'
        with closing(sqlite3.connect(database)) as db:
            assert db.execute('SELECT last_applied_revision FROM node_drafts WHERE node_id=?',(node,)).fetchone()[0]==revision
        return task
    def network(label,arm='warp',expect='on',udp=False):
        plan={'label':label,'arm':arm,'expect':expect,'udp':udp,'url':'https://www.cloudflare.com/cdn-cgi/trace' if arm=='direct' else 'https://1.1.1.1/cdn-cgi/trace'}
        result=json.loads(private('client_port='+str(spec['ports']['client'])+'\nplan='+repr(plan)+'\n'+FULL_PROCESS+FULL_NETWORK))
        write(run/(label+'-safe.json'),result);assert result['success'] and result['all_stage_children_stopped']
        proof['network'].append(result)
    def policy(kind,identity,patch,label,allowed):
        value=request(base,'PATCH','/'+kind+'/'+identity+'/traffic-policy',patch);write(run/(label+'-receipt.json'),value)
        assert value['saved'] and not value.get('sync_error'),'original policy synchronization failed'
        if kind=='nodes':received=value['sync']['received']
        else:
            nodes=value['sync']['nodes'];assert len(nodes)==1 and nodes[0]['node_id']==node and not nodes[0].get('transport_error')
            received=nodes[0]['received']
        assert received['node_id']==node and received['saved'] and received['execution']=='complete' and received['applicability']=='applicable'
        enforcement=received['enforcement'];assert enforcement['node_id']==node and enforcement['complete']
        scope='node' if kind=='nodes' else 'client';target=node if kind=='nodes' else client
        record=next(r for r in enforcement['recorded'] if r['scope']=={'type':scope,'id':target})
        assert record['allowed'] is allowed,'same policy receipt has wrong effective decision'
        if not allowed:assert record['reason']=='node_quota' if kind=='nodes' else record['reason']=='disabled'
        return value
    def snapshot(label):
        command="check_private(keeper)\nimport runpy\nrunpy.run_path(str(root/'service-guard.py'))['service_guard']()\nwith (root/"+repr(label+'-snapshot.json')+").open('wb') as target,(root/"+repr(label+'-snapshot.stderr')+").open('wb') as error:\n subprocess.run([str(root/'bin/xnode'),'snapshot','--json'],stdout=target,stderr=error,check=True,timeout=25)\nprint((root/"+repr(label+'-snapshot.json')+").read_text(),flush=True)\n"
        value=json.loads(private(command));write(run/(label+'-node-snapshot.json'),value)
        assert value['ok'] and value['data']['schema_version']=='snapshot.xui/v1'
        traffic=value['data']['traffic'];assert traffic['error'] is None and traffic['value']['node_id']==node and traffic['value']['source']=='persisted_node_counters'
        return traffic['value']
    try:
        wait_port(cfg['controller_port'],controller)
        credential=request(base,'POST','/credentials',{'name':cfg['name']+'-isolated-node-key','type':'private_key','username':'root','secret':(run/'node-ssh-key').read_text()})
        request(base,'PATCH','/nodes/'+node,{'host':'154.36.144.141','ssh_port':spec['ports']['ssh'],'credential_id':credential['id']})
        browser('push','initial-push')
        assert json.loads(private("check_private(keeper)\nprint(json.dumps({'userspace':'Using gVisor TUN' in (root/'service/core.log').read_text()}),flush=True)\n"))['userspace']
        baseline=snapshot('before-traffic')
        network('direct','direct','off');network('warp',udp=True)
        # Wait for the ORIGINAL30s scheduler and1s Agent, never reissue a
        # Generate/Push/policy/network request to make an observation pass.
        deadline=time.monotonic()+65
        while True:
            with closing(sqlite3.connect(database)) as db:
                row=db.execute('SELECT lifetime_uplink,lifetime_downlink,cycle_uplink,cycle_downlink FROM client_traffic_usage WHERE client_id=?',(client,)).fetchone()
            if row and all(actual>previous for actual,previous in zip(row,history['client_usage'])):break
            assert time.monotonic()<deadline,'normal contribution polling did not produce real positive B increments';time.sleep(1)
        actual=snapshot('after-traffic')
        assert actual['node']['inbound_total']>baseline['node']['inbound_total'] and actual['node']['outbound_total']>baseline['node']['outbound_total']
        member=next(r for r in actual['clients'] if r['scope_id']==client)
        assert member['uplink_total']>0 and member['downlink_total']>0
        proof['metering']={'real_node_A_increment':True,'real_user_B_and_center_cycle_increment':True,'center_usage':row}
        policy('clients',client,{'enabled':False},'B-disable',False);network('B-disabled',expect='blocked')
        policy('clients',client,{'enabled':True},'B-restore',True)
        policy('nodes',node,{'quota_bytes':0},'A-limit',False);network('A-limited',expect='blocked')
        browser('push','A-limited-rebuild');network('A-rebuilt-limited',expect='blocked')
        policy('nodes',node,{'quota_bytes':history['node_quota_bytes']},'A-restore',True)
        browser('bad-peer','bad-peer-push');network('bad-peer',expect='blocked')
        browser('restore-peer','corrected-peer-push');network('restored-warp')
        proof['success']=True
    finally:
        if controller.poll() is None:controller.terminate();controller.wait(timeout=15)
        proof['local_controller_stopped']=controller.poll() is not None
        after=browser_snapshot(database,run,'after-network')
        proof['network_steps_completed']=proof['success']
        try:full_database_delta(before,after,fixture,expected['node_id'],credential['id'] if 'credential' in locals() else None,run,proof['success'])
        except Exception as error:
            proof.update(success=False,database_failure_type=type(error).__name__)
            raise
        finally:write(run/'consumer-safe.json',proof)


def full_database_delta(before,after,fixture,node,credential,run,completed):
    assert before['schema']==after['schema'],'network flow changed schema'
    # Exact original production write set. Every other table stays byte/value
    # equal; append-only history retains every original row/BLOB.
    allowed={'nodes','ssh_credentials','node_ssh_host_keys','node_drafts','node_revisions','tasks','task_logs','node_snapshots','node_observations',
             'node_traffic_history','client_traffic_usage','client_contribution_watermarks','client_contribution_history','sqlite_sequence'}
    if not completed:allowed |= {'client_quota_policies','node_quota_policies'}
    changed=[]
    for name,old in before['tables'].items():
        new=after['tables'][name]
        if old==new:continue
        assert name in allowed,'unexpected network-stage table write: '+name
        changed.append(name);columns=old['columns'];assert columns==new['columns']
        if name in {'ssh_credentials','node_revisions','client_contribution_history','node_traffic_history','task_logs'}:
            assert all(row in new['rows'] for row in old['rows']),'original historical row/BLOB changed: '+name
        if name=='ssh_credentials':
            added=[r for r in new['rows'] if r not in old['rows']]
            assert len(added)==1 and added[0][columns.index('id')]==credential
        elif 'node_id' in columns:
            index=columns.index('node_id')
            assert [r for r in old['rows'] if r[index]!=node]==[r for r in new['rows'] if r[index]!=node],'other Node rows changed: '+name
        elif name=='nodes':
            index=columns.index('id');assert [r for r in old['rows'] if r[index]!=node]==[r for r in new['rows'] if r[index]!=node]
            a=next(r for r in old['rows'] if r[index]==node);b=next(r for r in new['rows'] if r[index]==node)
            assert {key for key,x,y in zip(columns,a,b) if x!=y}<={'host','ssh_port','credential_id','updated_at'},'unrelated target Node fields changed'
        elif 'client_id' in columns:
            index=columns.index('client_id')
            assert [r for r in old['rows'] if r[index]!=fixture['client_id']]==[r for r in new['rows'] if r[index]!=fixture['client_id']]
        elif name=='sqlite_sequence':
            newer=dict(new['rows']);assert all(newer[k]>=v for k,v in old['rows'])
    if completed:
        columns=after['tables']['node_drafts']['columns'];row=next(r for r in after['tables']['node_drafts']['rows'] if r[columns.index('node_id')]==node)
        old=next(r for r in before['tables']['node_drafts']['rows'] if r[columns.index('node_id')]==node)
        assert row[columns.index('draft_version')]==old[columns.index('draft_version')]+2
        assert json.loads(row[columns.index('document')])==json.loads(old[columns.index('document')]),'corrected peer must restore exact original typed document'
    write(run/'network-database-delta-safe.json',{'schema_unchanged':True,'original_history_and_BLOBs_retained':True,
          'all_other_tables_and_identities_unchanged':True,'changed_tables':changed,'completed_and_recovered':completed})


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
    command.add_argument('--runtime-fixture-from', help='reuse own sealed local chain; only original ordinary-WG userspace control Save/restart, no account request')
    remote = commands.add_parser('remote-seam', help='PM-owned frozen remote Core seam; retains keeper until explicit preservation ACK/release')
    for name in ('profile', 'manifest', 'executor', 'out'):
        remote.add_argument('--'+name, required=True)
    remote.add_argument('--bundle', help='exact five-file original bundle, required for initial run')
    remote_modes = remote.add_mutually_exclusive_group()
    remote_modes.add_argument('--release', action='store_true')
    remote_modes.add_argument('--collect', action='store_true', help='collect interrupted original run; no network request or new namespace')
    remote.add_argument('--preservation-ack', help='PM-authored owner/archive_sha256/readable/original_hashes_verified JSON for release')
    full = commands.add_parser('workflow', help='full original production caller; PM-only execution, explicit prepare/run/collect/ACK release')
    for name in ('input','oracle','controller','core','xnode','agent','module','chrome','account','runtime-manifest','profile','executor','out'):
        full.add_argument('--'+name, required=True)
    full.add_argument('--stage', choices=['prepare','refresh-auxiliary','run','collect','release'], required=True)
    full.add_argument('--preservation-ack', help='independent PM full archive/hash ACK, required for release')
    args = parser.parse_args()
    if args.command == 'remote-seam':
        if not args.release and not args.collect and not args.bundle:
            parser.error('remote-seam initial run requires --bundle')
        if args.release and not args.preservation_ack:
            parser.error('remote-seam --release requires --preservation-ack')
    os.umask(0o077)
    if args.command == 'workflow':
        if args.stage == 'release' and not args.preservation_ack:parser.error('workflow release requires --preservation-ack')
        workflow(args);return
    if args.command == 'seam':
        if args.browser:
            if not args.module or not args.chrome: parser.error('--browser requires --module and --chrome')
            if args.runtime_fixture_from:local_runtime_fixture(args,args.runtime_fixture_from,args.out,read_private(args.input))
            else:local_browser(args)
        else: seam(args)
    else: remote_seam(args)


if __name__ == '__main__':
    main()
