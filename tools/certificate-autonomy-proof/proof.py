#!/usr/bin/env python3
"""Normal REST/Task and real TLS evidence. Inputs are explicit; no ACME simulator."""
import argparse
import hashlib
import json
import pathlib
import socket
import ssl
import time
import urllib.request
import uuid


def save(path, value):
    pathlib.Path(path).write_text(json.dumps(value, indent=2) + '\n')


def request(base, method, path, value=None):
    req = urllib.request.Request(base.rstrip('/') + '/api/v1' + path,
        method=method, data=None if value is None else json.dumps(value).encode(),
        headers={'Content-Type': 'application/json'})
    with urllib.request.urlopen(req, timeout=40) as response:
        raw = json.load(response)
    if not raw.get('ok'):
        raise RuntimeError('REST operation failed; inspect the safe response')
    return raw['data']


def task(args):
    # issue/renew here are real operations. The operator must already have
    # authorization for this exact hostname/zone/token/CA and VM writer access.
    accepted = request(args.base, 'POST', '/nodes/' + args.node + '/certificates/' + args.operation,
                       {'profile_id': args.profile})
    save(args.output + '.accepted.json', accepted)
    wait_task(args.base, accepted['id'], args.output)


def wait_task(base, task_id, output):
    deadline = time.monotonic() + 22 * 60
    while time.monotonic() < deadline:
        actual = request(base, 'GET', '/tasks/' + task_id)
        save(output, actual)
        if actual['status'] in ('succeeded', 'failed'):
            print(json.dumps(actual))
            return
        time.sleep(1)
    raise TimeoutError('Task still nonterminal; do not resend automatically')


def tls(args):
    p = json.loads(pathlib.Path(args.input).read_text())
    context = ssl.create_default_context(cafile=p['trust_pem'])
    pem = pathlib.Path(p['trust_pem']).read_text()
    begin = pem.index('-----BEGIN CERTIFICATE-----')
    end = pem.index('-----END CERTIFICATE-----', begin) + len('-----END CERTIFICATE-----')
    expected = hashlib.sha256(ssl.PEM_cert_to_DER_cert(pem[begin:end])).hexdigest()
    results = []
    for identity in p['identities']:
        fact = {'identity': identity['name'], 'expected_marker': identity['expect_marker'],
                'marker': False, 'fingerprint': None, 'bytes': 0, 'failure_phase': None}
        try:
            with socket.create_connection((p['host'], p['tls_port']), timeout=5) as raw:
                with context.wrap_socket(raw, server_hostname=p['hostname']) as stream:
                    stream.settimeout(3)
                    fact['fingerprint'] = hashlib.sha256(stream.getpeercert(binary_form=True)).hexdigest()
                    # VLESS TCP request to the VM's explicit local HTTP marker.
                    stream.sendall(bytes([0]) + uuid.UUID(identity['uuid']).bytes + bytes([0, 1]) +
                        int(p['marker_port']).to_bytes(2, 'big') + bytes([1, 127, 0, 0, 1]) +
                        b'GET / HTTP/1.0\r\nHost: localhost\r\n\r\n')
                    data = b''
                    try:
                        while True:
                            chunk = stream.recv(4096)
                            if not chunk:
                                break
                            data += chunk
                    except (TimeoutError, ssl.SSLError):
                        fact['failure_phase'] = 'read'
                    fact['marker'] = p['marker'].encode() in data
                    fact['bytes'] = len(data)
        except ConnectionRefusedError:
            fact['failure_phase'] = 'connect_refused'
        except (TimeoutError, ssl.SSLError, ConnectionResetError):
            fact['failure_phase'] = 'connect_or_tls'
        results.append(fact)
    save(args.output, {'expected_fingerprint': expected, 'results': results})
    for fact in results:
        if fact['marker'] != fact['expected_marker']:
            raise RuntimeError('new connection marker differs from the explicit expectation; see raw evidence')
        if fact['fingerprint'] is not None and fact['fingerprint'] != expected:
            raise RuntimeError('served leaf differs from installed PEM')
    print(json.dumps({'expected_fingerprint': expected, 'results': results}))


def owner(args):
    p = json.loads(pathlib.Path(args.input).read_text())
    if p['SourceBefore'] and p['SourceBefore'] != p['SourceAfter']:
        raise RuntimeError('immutable source changed')
    before = {(r['Scope']['Type'], r['Scope']['ID']): r for r in p['Before']}
    after = {(r['Scope']['Type'], r['Scope']['ID']): r for r in p['After']}
    for key, old in before.items():
        new = after[key]
        for field in ('UplinkTotal', 'DownlinkTotal', 'CycleUsage'):
            if old[field] != new[field]:
                raise RuntimeError('counter changed; account for concurrent traffic before claiming preservation')
    result = p['result']
    if p['failed']:
        if result['files_restored'] is not True or result['runtime_recovery'] is None:
            raise RuntimeError('expected actual file/recovery facts are missing')
        retry = p.get('BlockedRetry')
        if retry is None and not result['runtime_recovery']['restored']:
            raise RuntimeError('expected actual runtime recovery is missing')
        if retry is not None and (result['runtime_recovery']['restored'] or retry['failure_phase'] != 'owner_blocked' or retry['install_attempted']):
            raise RuntimeError('failed recovery did not preserve blocked')
    print(json.dumps({'result': result, 'source_before': p['SourceBefore'], 'source_after': p['SourceAfter'],
                      'wait_started': p['WaitStarted'], 'submitted': p['Submitted'],
                      'counters_before': p['Before'], 'counters_after': p['After']}))


parser = argparse.ArgumentParser(description=__doc__)
sub = parser.add_subparsers(dest='command', required=True)
a = sub.add_parser('task'); a.add_argument('base'); a.add_argument('node'); a.add_argument('profile'); a.add_argument('operation', choices=['issue','renew']); a.add_argument('output'); a.set_defaults(run=task)
a = sub.add_parser('task-wait'); a.add_argument('base'); a.add_argument('id'); a.add_argument('output'); a.set_defaults(run=lambda a: wait_task(a.base, a.id, a.output))
a = sub.add_parser('status'); a.add_argument('base'); a.add_argument('node'); a.add_argument('output'); a.set_defaults(run=lambda a: save(a.output, request(a.base, 'GET', '/nodes/' + a.node + '/certificates')))
a = sub.add_parser('tls'); a.add_argument('input'); a.add_argument('output'); a.set_defaults(run=tls)
a = sub.add_parser('owner'); a.add_argument('input'); a.set_defaults(run=owner)
arguments = parser.parse_args(); arguments.run(arguments)
