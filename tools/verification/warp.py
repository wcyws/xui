#!/usr/bin/env python3
"""Normal WARP proof materials. All originals stay in a fresh restricted run.

First seam (local only): production Controller/migrations -> normal WARP HTTP
consumer -> typed Save -> CompileFrozen/BuildNodeIR/complete CompileNode JSON ->
pinned official Core -> original VLESS identity -> trace/direct control.
No final server JSON edits, remote SSH, host routing, daemon or account retry.
This first stage does not establish browser/Push/Node accounting or restrictions.
"""
import argparse
import base64
import hashlib
import json
import os
from pathlib import Path
import socket
import subprocess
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
        write(run / 'processes.json', {'controller_pid': process.pid, 'remote': []})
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
        write(run / 'result-safe.json', result)
        print(json.dumps(result), flush=True)


def main():
    parser = argparse.ArgumentParser(description=__doc__)
    commands = parser.add_subparsers(dest='command', required=True)
    command = commands.add_parser('seam')
    for name in ('input', 'controller', 'core', 'out'):
        command.add_argument('--'+name, required=True)
    command.add_argument('--account', help='owner-only original JSON, required for import')
    command.add_argument('--prepare-only', action='store_true', help='Compile/config-test only; no tunnel success claim')
    args = parser.parse_args()
    os.umask(0o077)
    seam(args)


if __name__ == '__main__':
    main()
