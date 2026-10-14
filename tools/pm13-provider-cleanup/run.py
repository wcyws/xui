#!/usr/bin/env python3
"""External fixture input -> normal embedded SPA/Task/SSH -> SQL/SSE/DOM."""
import argparse
import base64
from contextlib import closing
import hashlib
import json
import os
from pathlib import Path
import re
import shlex
import shutil
import signal
import socket
import sqlite3
import subprocess
import time
import urllib.request

import paramiko

PROFILE = Path('/work/xui/.local/user-resources/node-test-vm-20261012.json')


def main():
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument('--input', type=Path, required=True)
    parser.add_argument('--run', type=Path, required=True)
    parser.add_argument('--binary', type=Path, required=True)
    parser.add_argument('--playwright', type=Path, required=True)
    parser.add_argument('--chromium', type=Path, required=True)
    args = parser.parse_args()
    repo = Path(__file__).resolve().parents[2]
    fixture = json.loads(args.input.read_text())
    for key in ('success_service', 'failure_service', 'unknown_service'):
        assert re.fullmatch(r'[A-Za-z0-9_.-]+\.service', fixture[key])
    for key in ('success_package', 'dependent_package', 'failure_package'):
        assert re.fullmatch(r'[a-z0-9][a-z0-9+.-]+', fixture[key])
    assert fixture['architecture'] == 'all', 'declared harmless fixtures use Architecture all'
    assert len({fixture[k] for k in ('success_service', 'failure_service', 'unknown_service')}) == 3
    assert len({fixture[k] for k in ('success_package', 'dependent_package', 'failure_package')}) == 3
    assert re.fullmatch(r'/root/[A-Za-z0-9_./-]+', fixture['remote_directory']) and '..' not in fixture['remote_directory'].split('/')
    for key in ('success_version', 'failure_version'):
        assert re.fullmatch(r'[0-9][A-Za-z0-9.+:~_-]*', fixture[key])
    root = args.run.resolve()
    root.mkdir(parents=True, exist_ok=False, mode=0o700)
    (root / 'input.json').write_bytes(args.input.read_bytes())
    binary = root / 'xpanel-controller'
    shutil.copy2(args.binary, binary)
    (root / 'secret-key').write_bytes(base64.b64encode(os.urandom(32)) + b'\n')
    (root / 'secret-key').chmod(0o600)
    env = dict(os.environ, PATH='/usr/local/go/bin:' + os.environ['PATH'],
               PROVIDER_CLEANUP_PRODUCTION_ROOT=str(root),
               PROVIDER_CLEANUP_PLAYWRIGHT=str(args.playwright.resolve()),
               PROVIDER_CLEANUP_CHROMIUM=str(args.chromium.resolve()))
    profile = json.loads(PROFILE.read_text())
    assert profile['host'] == '10.1.2.22'
    ssh = paramiko.SSHClient()
    ssh.set_missing_host_key_policy(paramiko.AutoAddPolicy())
    ssh.connect(profile['host'], port=profile.get('ssh_port') or 22,
                username=profile['username'], password=profile['password'], timeout=10)
    (root / 'vm-host-key').write_bytes(ssh.get_transport().get_remote_server_key().asbytes())
    process, controller_log = None, None
    owned, command_number = False, 0
    result = {'binary_sha256': hashlib.sha256(binary.read_bytes()).hexdigest(),
              'source_head': subprocess.check_output(['git', 'rev-parse', 'HEAD'], cwd=repo, text=True).strip(),
              'input_sha256': hashlib.sha256(args.input.read_bytes()).hexdigest(),
              'vm_host': profile['host'], 'vm_port': profile.get('ssh_port') or 22}

    def save(name, value):
        (root / name).write_text(json.dumps(value, ensure_ascii=False, indent=2) + '\n')

    def remote(command, label, check=True, timeout=25):
        nonlocal command_number
        command_number += 1
        name = f'remote-{command_number:03d}-{label}'
        _, stdout, stderr = ssh.exec_command(command, timeout=timeout)
        data, error = stdout.read(), stderr.read()
        code = stdout.channel.recv_exit_status()
        (root / (name + '.stdout')).write_bytes(data)
        (root / (name + '.stderr')).write_bytes(error)
        save(name + '.json', {'command': command, 'exit_code': code})
        if check and code != 0:
            raise RuntimeError(f'{label}: actual exit {code}; originals in {root}')
        return data, code

    def remote_python(code, label):
        return json.loads(remote('python3 -c ' + shlex.quote(code), label)[0])

    def preserved_remote(label):
        code = '''import os,stat,hashlib,json,subprocess
roots=['/etc/xui','/var/lib/xui','/usr/local/x-ui','/etc/ssh','/etc/apt','/etc/network','/etc/systemd/network','/etc/default/grub','/etc/default/grub.d','/etc/grub.d','/boot/grub','/etc/fstab','/etc/resolv.conf','/etc/nftables.conf','/etc/sysctl.conf','/etc/sysctl.d','/run/sysctl.d','/usr/lib/sysctl.d']
out={}
def record(p):
 if not os.path.lexists(p):out[p]={'absent':True};return
 s=os.lstat(p);v={'mode':s.st_mode,'uid':s.st_uid,'gid':s.st_gid}
 if stat.S_ISREG(s.st_mode):v['sha256']=hashlib.sha256(open(p,'rb').read()).hexdigest()
 elif stat.S_ISLNK(s.st_mode):v['target']=os.readlink(p)
 out[p]=v
 if stat.S_ISDIR(s.st_mode):
  for n in sorted(os.listdir(p)):record(os.path.join(p,n))
for p in roots:record(p)
out['units']=subprocess.check_output(['systemctl','show','--property=Id,LoadState,ActiveState,SubState,MainPID,Result,UnitFileState,FragmentPath','--','ssh.service','x-ui.service'],text=True)
out['boot_id']=open('/proc/sys/kernel/random/boot_id').read().strip()
out['kernel']=subprocess.check_output(['uname','-r'],text=True)
out['addresses']=subprocess.check_output(['ip','-j','address','show'],text=True)
out['routes']=subprocess.check_output(['ip','-j','route','show'],text=True)
out['package_inventory']=subprocess.check_output(['dpkg-query','-W','-f=${Package}\\t${Architecture}\\t${Version}\\t${db:Status-Status}\\n'],text=True)
out['private_cleanup_directories']=sorted(p for p in os.listdir('/tmp') if p.startswith('xui-provider-cleanup.'))
print(json.dumps(out))
'''
        data = remote_python(code, label)
        save(label + '.json', data)
        comparison = json.loads(json.dumps(data))
        addresses = json.loads(comparison['addresses'])
        for interface in addresses:
            for address in interface.get('addr_info', []):
                address.pop('valid_life_time', None)
                address.pop('preferred_life_time', None)
        comparison['addresses'] = addresses
        package_lines = comparison['package_inventory'].splitlines()
        excluded = {fixture[k] for k in ('success_package', 'dependent_package', 'failure_package')}
        comparison['package_inventory'] = [line for line in package_lines if line.split('\t', 1)[0] not in excluded]
        return comparison

    def observe(label):
        code = '''import os,json,subprocess,hashlib
f=json.loads(%r);out={'services':{},'packages':{},'files':{}}
for key in ('success_service','failure_service','unknown_service'):
 out['services'][f[key]]=subprocess.check_output(['systemctl','show','--all','--property=Id,LoadState,ActiveState,SubState,MainPID,Result,UnitFileState,FragmentPath','--',f[key]],text=True)
for key in ('success_package','dependent_package','failure_package'):
 p=subprocess.run(['dpkg-query','-W','-f=${Package}\\t${Architecture}\\t${Version}\\t${db:Status-Status}\\n','--',f[key]],capture_output=True,text=True)
 out['packages'][f[key]]={'exit_code':p.returncode,'stdout':p.stdout,'stderr':p.stderr}
paths=[f['remote_directory']+'/'+name for name in ('success.stops','failure.stops','unknown.stops','prerm.attempts','unknown.entered')]
paths += ['/lib/systemd/system/'+f[k] for k in ('success_service','failure_service','unknown_service')]
paths += ['/etc/'+f[k]+'.conf' for k in ('success_package','failure_package')]
for p in paths:
 out['files'][p]={'exists':os.path.exists(p),'sha256':hashlib.sha256(open(p,'rb').read()).hexdigest() if os.path.isfile(p) else None}
 if p.startswith(f['remote_directory']) and os.path.isfile(p):out['files'][p]['text']=open(p).read()
print(json.dumps(out))
''' % json.dumps(fixture)
        data = remote_python(code, label)
        save(label + '.json', data)
        return data

    def get(path):
        with urllib.request.urlopen(base + path, timeout=20) as response:
            return response.read()

    def start(index):
        nonlocal process, controller_log
        controller_log = (root / f'controller-{index}.log').open('w')
        process = subprocess.Popen([str(binary), '-config', str(root / 'controller.json')],
                                   env=env, cwd=repo, stdout=controller_log, stderr=subprocess.STDOUT)
        save(f'controller-{index}-process.json', {'pid': process.pid, 'binary': str(binary)})
        deadline = time.monotonic() + 10
        while time.monotonic() < deadline:
            if process.poll() is not None:
                raise RuntimeError('normal Controller exited during startup')
            try:
                get('/api/v1/nodes')
                return
            except OSError:
                time.sleep(0.1)
        raise RuntimeError('normal Controller did not listen')

    def stop():
        nonlocal process, controller_log
        if process is not None:
            pid = process.pid
            if process.poll() is None:
                process.send_signal(signal.SIGTERM)
                process.wait(timeout=20)
            save(f'process-{pid}-stopped.json', {'pid': pid, 'exit_code': process.returncode})
            if process.returncode != 0:
                raise RuntimeError('normal Controller shutdown failed')
            process = None
        if controller_log is not None:
            controller_log.close()
            controller_log = None

    def interrupt():
        nonlocal process, controller_log
        assert process is not None and process.poll() is None
        pid = process.pid
        process.send_signal(signal.SIGKILL)
        process.wait(timeout=10)
        save(f'process-{pid}-interrupted.json', {'pid': pid, 'signal': 'SIGKILL', 'exit_code': process.returncode})
        assert process.returncode == -signal.SIGKILL
        process = None
        controller_log.close()
        controller_log = None

    def seed(test, label):
        with (root / (label + '.log')).open('w') as log:
            subprocess.run(['/usr/local/go/bin/go', 'test', './internal/controller/app', '-run', '^' + test + '$', '-count=1'],
                           cwd=repo, env=env, stdout=log, stderr=subprocess.STDOUT, check=True, timeout=60)

    def browser(action, label):
        with (root / f'{label}-{action}-browser.log').open('w') as log:
            subprocess.run(['node', str(repo / 'tools/pm13-provider-cleanup/browser.mjs'), str(root), base, action, label],
                           env=env, cwd=repo, stdout=log, stderr=subprocess.STDOUT, check=True, timeout=65)

    def snapshot(label):
        with closing(sqlite3.connect(root / 'controller.db')) as db:
            schema = list(db.execute('SELECT type,name,tbl_name,sql FROM sqlite_master ORDER BY type,name'))
            tables = [row[0] for row in db.execute("SELECT name FROM sqlite_master WHERE type='table' ORDER BY name")]
            columns = {table: list(db.execute('PRAGMA table_info("' + table + '")')) for table in tables}
            rows = {table: list(db.execute('SELECT * FROM "' + table + '" ORDER BY rowid')) for table in tables}
        data = json.loads(json.dumps({'schema': schema, 'columns': columns, 'rows': rows},
                                    default=lambda value: {'blob_hex': value.hex()}))
        save(label + '.json', data)
        return data

    def wait_task(label):
        accepted = json.loads((root / f'{label}-accepted.json').read_text())
        task_id = accepted['data']['id']
        deadline = time.monotonic() + 40
        while time.monotonic() < deadline:
            row = json.loads(get('/api/v1/tasks/' + task_id))['data']
            if row['status'] in ('succeeded', 'failed'):
                return row
            time.sleep(0.1)
        raise RuntimeError('Task did not settle: ' + label)

    def evidence(label):
        row = wait_task(label)
        save(label + '-get.json', row)
        raw = get('/api/v1/tasks/' + row['id'] + '/events')
        (root / (label + '-events.sse')).write_bytes(raw)
        browser('read', label)
        with closing(sqlite3.connect(root / 'controller.db')) as db:
            columns = ('task_id', 'sequence', 'stream', 'source', 'message', 'created_at')
            logs = [dict(zip(columns, record)) for record in db.execute('SELECT ' + ','.join(columns) + ' FROM task_logs WHERE task_id=? ORDER BY sequence', (row['id'],))]
            payload = json.loads(db.execute('SELECT payload FROM tasks WHERE id=?', (row['id'],)).fetchone()[0])
            sql_task = list(db.execute('SELECT * FROM tasks WHERE id=?', (row['id'],)).fetchone())
        save(label + '-sql.json', {'row': sql_task, 'payload': payload, 'logs': logs})
        events = [json.loads(block.split('\ndata: ', 1)[1]) for block in raw.decode().split('\n\n') if 'event: log\n' in block]
        dom = json.loads((root / (label + '-tasks-dom.json')).read_text())
        assert row['payload'] == payload == dom['payload']
        assert logs == events
        assert [(str(x['sequence']), x['stream'], x['source'], x['message'], x['created_at']) for x in logs] == [(str(x['sequence']), x['stream'], x['source'], x['message'], x['created_at']) for x in dom['logs']]
        assert [x['sequence'] for x in logs] == list(range(1, len(logs) + 1))
        assert 'event: end\n' in raw.decode()
        return row, logs

    def create_fixtures():
        nonlocal owned
        # Reject all pre-existing targets before any writes. Each package is
        # local, Architecture all, optional, and owns only declared new paths.
        preflight = '''import os,json,subprocess
f=json.loads(%r)
paths=[f['remote_directory']]+['/lib/systemd/system/'+f[k] for k in ('success_service','failure_service','unknown_service')]+['/etc/'+f[k]+'.conf' for k in ('success_package','failure_package')]+['/etc/systemd/system/'+f[k] for k in ('success_service','failure_service','unknown_service')]+['/etc/systemd/system/multi-user.target.wants/'+f[k] for k in ('success_service','failure_service','unknown_service')]
assert not any(os.path.lexists(p) for p in paths),'fixture path already exists'
for key in ('success_package','dependent_package','failure_package'):
 p=subprocess.run(['dpkg-query','-W','-f=${db:Status-Status}','--',f[key]],capture_output=True,text=True)
 assert p.returncode==1,'fixture package already exists'
print(json.dumps({'exclusive_new_paths':paths,'packages_absent':True}))
''' % json.dumps(fixture)
        save('fixture-preflight.json', remote_python(preflight, 'fixture-preflight'))
        owned = True
        code = '''import os,json,subprocess
from pathlib import Path
f=json.loads(%r);root=Path(f['remote_directory']);root.mkdir(mode=0o700)
def write(p,text,mode=0o644):p.parent.mkdir(parents=True,exist_ok=True);p.write_text(text);p.chmod(mode)
def unit(service,mark,blocking=False):
 stop='echo stop >> '+str(root/(mark+'.stops'))+'; '
 if blocking:stop+='touch '+str(root/'unknown.entered')+'; while [ ! -e '+str(root/'unknown.release')+' ]; do sleep 1; done'
 else:stop+='echo fixture-stop-'+mark
 return '[Unit]\\nDescription=Declared harmless provider cleanup fixture\\n[Service]\\nType=simple\\nExecStart=/bin/sleep infinity\\nExecStop=/bin/sh -c "'+stop+'"\\nKillMode=control-group\\nTimeoutStopSec=120\\n[Install]\\nWantedBy=multi-user.target\\n'
def package(name,version,service=None,mark=None,dependent=False,failing=False):
 build=root/('build-'+name);build.mkdir()
 control='Package: '+name+'\\nVersion: '+version+'\\nArchitecture: '+f['architecture']+'\\nMaintainer: XUI fixture <fixture@example.invalid>\\nPriority: optional\\nSection: misc\\nDescription: Explicit disposable provider-cleanup proof fixture\\n'
 if dependent:control+='Depends: '+f['success_package']+' (= '+f['success_version']+')\\n'
 write(build/'DEBIAN/control',control)
 if service:
  write(build/'lib/systemd/system'/service,unit(service,mark))
  config='/etc/'+name+'.conf';write(build/config.lstrip('/'),'preserve-config-'+name+'-'+version+'\\n');write(build/'DEBIAN/conffiles',config+'\\n')
  write(build/'DEBIAN/postinst','#!/bin/sh\\nset -eu\\nif [ "$1" = configure ]; then systemctl daemon-reload; fi\\n',0o755)
  write(build/'DEBIAN/postrm','#!/bin/sh\\nset -eu\\nif [ "$1" = remove ] || [ "$1" = purge ]; then systemctl daemon-reload; fi\\n',0o755)
 if failing:write(build/'DEBIAN/prerm','#!/bin/sh\\nset -eu\\nif [ "$1" = remove ]; then echo attempt >> '+str(root/'prerm.attempts')+'; if [ ! -e '+str(root/'allow-prerm')+' ]; then echo declared-real-prerm-refusal >&2; exit 1; fi; fi\\n',0o755)
 if dependent:write(build/'usr/share'/name/'marker','declared reverse dependency\\n')
 subprocess.run(['dpkg-deb','--build',str(build),str(root/(name+'.deb'))],check=True)
package(f['success_package'],f['success_version'],f['success_service'],'success')
package(f['dependent_package'],f['success_version'],dependent=True)
package(f['failure_package'],f['failure_version'],f['failure_service'],'failure',failing=True)
subprocess.run(['dpkg','-i']+[str(root/(f[k]+'.deb')) for k in ('success_package','dependent_package','failure_package')],check=True)
write(Path('/lib/systemd/system')/f['unknown_service'],unit(f['unknown_service'],'unknown',True))
subprocess.run(['systemctl','daemon-reload'],check=True)
subprocess.run(['systemctl','enable','--']+[f[k] for k in ('success_service','failure_service','unknown_service')],check=True)
subprocess.run(['systemctl','start','--']+[f[k] for k in ('success_service','failure_service','unknown_service')],check=True)
print(json.dumps({'created':True}))
''' % json.dumps(fixture)
        remote('python3 -c ' + shlex.quote(code), 'create-fixtures')
        # Real dpkg path ownership is acquired separately from fixture input.
        remote('LC_ALL=C dpkg-query -S -- ' + shlex.quote('/lib/systemd/system/' + fixture['success_service']), 'actual-package-unit-owner')

    def cleanup_fixtures():
        if not owned:
            return
        code = '''import json,os,subprocess,shutil
from pathlib import Path
f=json.loads(%r);root=Path(f['remote_directory'])
if root.exists():
 (root/'unknown.release').touch();(root/'allow-prerm').touch()
 services=[f[k] for k in ('success_service','failure_service','unknown_service')]
 for service in services:
  state=subprocess.run(['systemctl','show','-p','LoadState','--value','--',service],capture_output=True,text=True,check=True).stdout.strip()
  if state=='loaded':subprocess.run(['systemctl','stop','--',service],check=True)
  link=Path('/etc/systemd/system/multi-user.target.wants')/service
  if link.is_symlink():link.unlink()
 packages=[]
 for key in ('success_package','dependent_package','failure_package'):
  p=subprocess.run(['dpkg-query','-W','-f=${db:Status-Status}','--',f[key]],capture_output=True,text=True)
  if p.returncode==0:packages.append(f[key])
 if packages:subprocess.run(['dpkg','--purge','--']+packages,check=True)
 for service in services:
  p=Path('/lib/systemd/system')/service
  if p.exists():p.unlink()
 subprocess.run(['systemctl','daemon-reload'],check=True)
 subprocess.run(['systemctl','reset-failed','--']+services,capture_output=True)
 assert not any((Path('/lib/systemd/system')/s).exists() for s in services)
 assert not any((Path('/etc')/(f[k]+'.conf')).exists() for k in ('success_package','failure_package'))
 shutil.rmtree(root)
print(json.dumps({'only_declared_fixture_removed':True}))
''' % json.dumps(fixture)
        remote('python3 -c ' + shlex.quote(code), 'cleanup-only-declared-fixtures', timeout=40)

    try:
        remote('id; uname -r; cat /etc/os-release; systemctl --version; apt-get --version; dpkg-query --version; command -v xnode || true', 'environment')
        assert not remote('command -v xnode', 'actual-polling-precondition', False)[0], 'bounded evidence requires real unavailable xnode, no fake polling'
        preserved_before = preserved_remote('remote-preserved-before')
        create_fixtures()
        fixtures_before = observe('fixtures-before')
        with socket.socket() as listener:
            listener.bind(('127.0.0.1', 0)); port = listener.getsockname()[1]
        base = 'http://127.0.0.1:' + str(port)
        save('controller.json', {'database': {'path': str(root / 'controller.db'), 'busy_timeout': '5s'},
                                 'secret_codec': {'key_file': str(root / 'secret-key')},
                                 'http': {'enabled': True, 'bind_address': '127.0.0.1', 'port': port}, 'https': {'enabled': False}})
        seed('TestProviderCleanupProductionSeed', 'seed')
        before = snapshot('sqlite-before')
        with (root / 'actual-v3-range-gate.log').open('w') as log:
            subprocess.run(['/usr/local/go/bin/go', 'test', './internal/controller/systemops', '-run', '^TestProviderCleanupActualV3RangeGate$', '-count=1'],
                           cwd=repo, env=env, stdout=log, stderr=subprocess.STDOUT, check=True, timeout=40)
        assert observe('after-v3-range-gate') == fixtures_before
        assert snapshot('sqlite-after-v3-range-gate') == before
        start(1)
        browser('blocked', 'blocked')
        assert observe('after-blocked') == fixtures_before
        assert snapshot('sqlite-after-blocked') == before
        browser('cancel', 'success')
        assert observe('after-cancel') == fixtures_before
        assert snapshot('sqlite-after-cancel') == before
        browser('submit', 'success')
        success, success_logs = evidence('success')
        p = success['payload']
        assert success['status'] == 'succeeded' and p['outcome'] == 'completed' and p['exit_code'] == 0, p
        assert success['progress'] == 100 and p['before']['complete'] and p['after_stop']['complete'] and p['after']['complete']
        assert p['before']['services'][0]['provided_by']['name'] == fixture['success_package']
        assert p['after_stop']['services'][0]['active_state'] == 'inactive' and p['after_stop']['services'][0]['main_pid'] == 0
        assert p['after_stop']['services'][0]['result'] == 'success'
        assert p['after_stop']['services'][0]['unit_file_state'] == p['before']['services'][0]['unit_file_state'] == 'enabled'
        assert p['after']['services'][0]['unit_file_exists'] is False
        assert all(p['status'] in ('config-files', 'not-installed') for p in p['after']['packages'])
        after_success = observe('success-remote-after')
        config = '/etc/' + fixture['success_package'] + '.conf'
        assert after_success['files'][config] == fixtures_before['files'][config]
        assert after_success['files'][fixture['remote_directory'] + '/success.stops']['text'].splitlines() == ['stop']
        browser('submit', 'partial')
        partial, partial_logs = evidence('partial')
        p = partial['payload']
        assert partial['status'] == 'failed' and p['outcome'] == 'partial' and p['exit_code'] == 100, p
        assert p['after_stop']['services'][0]['active_state'] == 'inactive' and p['after']['packages'][0]['status'] == 'installed'
        assert any(stage['name'] == 'remove_packages' and stage['exit_code'] == 100 for stage in p['stages'])
        partial_state = observe('partial-remote-after')
        assert partial_state['files'][fixture['remote_directory'] + '/prerm.attempts']['text'].splitlines() == ['attempt']
        browser('submit', 'unknown')
        deadline = time.monotonic() + 15
        while time.monotonic() < deadline:
            entered = remote('test -f ' + shlex.quote(fixture['remote_directory'] + '/unknown.entered'), 'unknown-stop-entered', False)[1] == 0
            if entered:
                break
            time.sleep(0.1)
        assert entered, 'real ExecStop must be blocking before Controller exits'
        accepted = json.loads((root / 'unknown-accepted.json').read_text())
        running = json.loads(get('/api/v1/tasks/' + accepted['data']['id']))['data']
        save('unknown-before-controller-exit.json', running)
        assert running['status'] == 'running' and running['payload']['before']['complete']
        interrupt()
        with closing(sqlite3.connect(root / 'controller.db')) as db:
            status, raw = db.execute('SELECT status,payload FROM tasks WHERE id=?', (accepted['data']['id'],)).fetchone()
        interrupted = json.loads(raw)
        save('unknown-after-controller-exit.json', {'status': status, 'payload': interrupted})
        assert status == 'running' and interrupted == running['payload']
        remote('touch ' + shlex.quote(fixture['remote_directory'] + '/unknown.release'), 'release-only-declared-blocking-stop')
        remote('systemctl stop -- ' + shlex.quote(fixture['unknown_service']), 'wait-only-declared-stop')
        seed('TestProviderCleanupProductionOldTasks', 'old-task-seed')
        seeded = json.loads((root / 'old-tasks.json').read_text())
        before_reopen = snapshot('sqlite-before-reopen')
        remote_before_reopen = observe('remote-before-reopen')
        start(2)
        reopened_success, reopened_success_logs = evidence('success')
        reopened_partial, reopened_partial_logs = evidence('partial')
        unknown, unknown_logs = evidence('unknown')
        assert reopened_success == success and reopened_success_logs == success_logs
        assert reopened_partial == partial and reopened_partial_logs == partial_logs
        assert unknown['status'] == 'failed' and unknown['payload']['outcome'] == 'unknown'
        assert unknown['payload']['error_code'] == 'cleanup.process_interrupted' and unknown['payload']['exit_code'] is None
        for key, value in interrupted.items():
            if key not in ('outcome', 'error_code'):
                assert unknown['payload'][key] == value, 'lost interrupted cleanup fact: ' + key
        for old in seeded:
            row = json.loads(get('/api/v1/tasks/' + old['id']))['data']
            assert row['status'] == 'failed' and row['payload']['outcome'] == 'unknown'
            for key, value in old['payload'].items():
                if key not in ('outcome', 'error_code'):
                    assert row['payload'][key] == value, 'lost original cleanup fact: ' + key
            label = 'old-' + old['id']
            save(label + '-accepted.json', {'data': row})
            browser('read', label)
        assert observe('remote-after-reopen') == remote_before_reopen
        stop()
        after = snapshot('sqlite-after')
        assert after['schema'] == before['schema'] and after['columns'] == before['columns']
        independent = {table: rows for table, rows in before['rows'].items() if table not in ('tasks', 'task_logs')}
        assert independent == {table: rows for table, rows in after['rows'].items() if table not in ('tasks', 'task_logs')}
        for table in ('clients', 'node_drafts', 'node_revisions', 'node_client_bindings', 'node_ssh_host_keys', 'ssh_credentials', 'client_quota_policies', 'node_quota_policies', 'client_contribution_watermarks', 'client_traffic_usage'):
            assert before['rows'][table], 'preservation fixture must be nonempty: ' + table
        original_ids = {row[0] for row in before['rows']['tasks']}
        for table in ('tasks', 'task_logs'):
            assert [row for row in after['rows'][table] if row[0] in original_ids] == before['rows'][table]
        old_ids = {row['id'] for row in seeded}
        assert [row for row in after['rows']['task_logs'] if row[0] in old_ids] == [row for row in before_reopen['rows']['task_logs'] if row[0] in old_ids]
        assert preserved_remote('remote-preserved-after') == preserved_before
        polling = [{'file': path.name, 'message': line} for path in sorted(root.glob('controller-*.log')) for line in path.read_text().splitlines() if 'NODE_POLL_SCHEDULE' in line]
        save('default-polling-observations.json', {'source': 'original scheduler/actual unavailable xnode', 'diagnostics': polling, 'independent_sqlite_equal': True})
        assert polling
        result.update(success_task=success['id'], partial_task=partial['id'], unknown_task=unknown['id'], old_tasks_classified=len(seeded),
                      independent_sqlite_equal=True, other_remote_state_equal=True, normal_reopen_only_read=True,
                      unknown_controller_exit='actual SIGKILL during blocking ExecStop; startup classification preserves facts',
                      remote_comparison_excludes=['address valid_life_time and preferred_life_time countdowns', 'only the three explicitly owned fixture packages; raw originals retained'])
    finally:
        cleanup_errors = []
        try:
            stop()
        except Exception as error:
            cleanup_errors.append(str(error))
        try:
            cleanup_fixtures()
            if owned:
                assert preserved_remote('remote-preserved-after-cleanup') == preserved_before
        except Exception as error:
            cleanup_errors.append(str(error))
        ssh.close()
        result.update(controller_stopped=process is None, browser_stopped=True, cleanup_errors=cleanup_errors, fixture_removed=owned and not cleanup_errors)
        save('result.json', result)
        save('sha256.json', {str(path.relative_to(root)): hashlib.sha256(path.read_bytes()).hexdigest() for path in root.rglob('*') if path.is_file()})
        if cleanup_errors:
            raise RuntimeError('cleanup incomplete; see result.json: ' + '; '.join(cleanup_errors))
    print('Real provider cleanup proof saved in', root)


if __name__ == '__main__':
    main()
