#!/usr/bin/env python3
"""External input -> fresh normal Controller -> real SSH sysctl -> SQL/SSE/DOM."""
import argparse
import base64
from contextlib import closing
import hashlib
import json
import os
from pathlib import Path
import shlex
import shutil
import signal
import socket
import sqlite3
import subprocess
import time
import urllib.request

import paramiko


KEYS = ('net.core.default_qdisc', 'net.ipv4.tcp_congestion_control', 'net.ipv4.tcp_fastopen')
TARGET = dict(zip(KEYS, ('fq', 'bbr', '3')))
OWNED_PATH = '/etc/sysctl.d/99-xui-network-tuning.conf'
MARKER = '# XUI network tuning (managed)'
CONTENT = (MARKER + '\n' + ''.join(f'{k} = {v}\n' for k, v in TARGET.items())).encode()
FAILURE_CONTENT = (MARKER + '\n# Declared immutable persistence failure fixture\n').encode()
PROFILE = Path('/work/xui/.local/user-resources/node-test-vm-20261012.json')


def main():
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument('--input', '--manifest', dest='input', type=Path, required=True)
    parser.add_argument('--run', type=Path, required=True)
    parser.add_argument('--binary', type=Path, required=True)
    parser.add_argument('--playwright', type=Path, required=True)
    parser.add_argument('--chromium', type=Path, required=True)
    args = parser.parse_args()
    repo = Path(__file__).resolve().parents[2]
    input = json.loads(args.input.read_text())
    assert input['preset'] == 'bbr-fq-tfo' and input['expected_settings'] == TARGET
    assert input['persistence_path'] == OWNED_PATH and input['failure'] == 'immutable_owned_file'
    for name in ('baseline', 'failure_baseline'):
        assert set(input[name]) == set(KEYS)
        assert all(isinstance(input[name][key], str) and input[name][key] != TARGET[key] for key in KEYS)
    root = args.run.resolve()
    root.mkdir(parents=True, exist_ok=False, mode=0o700)
    (root / 'input.json').write_bytes(args.input.read_bytes())
    binary = root / 'xpanel-controller'
    shutil.copy2(args.binary, binary)
    (root / 'secret-key').write_bytes(base64.b64encode(os.urandom(32)) + b'\n')
    (root / 'secret-key').chmod(0o600)
    env = dict(os.environ, PATH='/usr/local/go/bin:' + os.environ['PATH'],
               NETWORK_TUNING_PRODUCTION_ROOT=str(root), NETWORK_TUNING_PLAYWRIGHT=str(args.playwright.resolve()),
               NETWORK_TUNING_CHROMIUM=str(args.chromium.resolve()))
    # Use only the current user's original private profile. Never persist it.
    profile = json.loads(PROFILE.read_text())
    assert profile['host'] == '10.1.2.22'
    ssh = paramiko.SSHClient()
    ssh.set_missing_host_key_policy(paramiko.AutoAddPolicy())
    ssh.connect(profile['host'], port=profile.get('ssh_port') or 22, username=profile['username'], password=profile['password'], timeout=10)
    (root / 'vm-host-key').write_bytes(ssh.get_transport().get_remote_server_key().asbytes())
    process, controller_log = None, None
    mutated, immutable, original = False, False, None
    command_number = 0
    result = {'binary_sha256': hashlib.sha256(binary.read_bytes()).hexdigest(), 'source_head': subprocess.check_output(['git','rev-parse','HEAD'], cwd=repo, text=True).strip(),
              'input_sha256': hashlib.sha256(args.input.read_bytes()).hexdigest(), 'vm_host': profile['host'], 'vm_port': profile.get('ssh_port') or 22}

    def save(name, value):
        (root / name).write_text(json.dumps(value, ensure_ascii=False, indent=2) + '\n')

    def remote(command, label, check=True):
        nonlocal command_number
        command_number += 1
        name = f'remote-{command_number:03d}-{label}'
        _, stdout, stderr = ssh.exec_command(command, timeout=15)
        data, error = stdout.read(), stderr.read()
        status = stdout.channel.recv_exit_status()
        (root / (name + '.stdout')).write_bytes(data)
        (root / (name + '.stderr')).write_bytes(error)
        save(name + '.json', {'command': command, 'exit_code': status})
        if check and status != 0:
            raise RuntimeError(f'{label}: actual remote exit {status}; originals in {root}')
        return data, status

    def remote_python(code, label):
        return json.loads(remote('python3 -c ' + shlex.quote(code), label)[0])

    def observe(label):
        code = '''import os,stat,json,subprocess,base64
p=%r
values={key:subprocess.check_output(['sysctl','-n',key],text=True).strip() for key in %r}
file={'exists':os.path.lexists(p)}
if file['exists']:
 s=os.lstat(p);file.update(mode=stat.S_IMODE(s.st_mode),uid=s.st_uid,gid=s.st_gid,regular=stat.S_ISREG(s.st_mode),symlink=stat.S_ISLNK(s.st_mode))
 if file['regular']:file['content_base64']=base64.b64encode(open(p,'rb').read()).decode()
 file['attrs']=subprocess.check_output(['lsattr','-d',p],text=True).split()[0]
print(json.dumps({'values':values,'file':file}))
''' % (OWNED_PATH, KEYS)
        data = remote_python(code, label)
        save(label + '.json', data)
        return data

    def preserved_remote(label):
        code = '''import os,stat,hashlib,json,subprocess
roots=['/etc/sysctl.d','/run/sysctl.d','/usr/local/lib/sysctl.d','/usr/lib/sysctl.d','/etc/sysctl.conf','/etc/xui','/var/lib/xui','/usr/local/x-ui/bin/config.json']
out={}
def record(p):
 if p==%r:return
 if not os.path.lexists(p):out[p]={'absent':True};return
 s=os.lstat(p);d={'mode':s.st_mode,'uid':s.st_uid,'gid':s.st_gid}
 if stat.S_ISREG(s.st_mode):d['sha256']=hashlib.sha256(open(p,'rb').read()).hexdigest()
 elif stat.S_ISLNK(s.st_mode):d['target']=os.readlink(p)
 out[p]=d
 if stat.S_ISDIR(s.st_mode):
  for n in sorted(os.listdir(p)):record(os.path.join(p,n))
for p in roots:record(p)
out['current_qdisc']=subprocess.check_output(['tc','qdisc','show'],text=True)
out['boot_id']=open('/proc/sys/kernel/random/boot_id').read().strip()
print(json.dumps(out))
''' % OWNED_PATH
        data = remote_python(code, label)
        save(label + '.json', data)
        return data

    def set_values(values, label):
        command = 'LC_ALL=C sysctl -w ' + ' '.join(shlex.quote(key + '=' + values[key]) for key in KEYS)
        remote(command, label)
        assert observe(label + '-readback')['values'] == values

    def write_file(content, label):
        code = 'import base64;open(%r,"wb").write(base64.b64decode(%r))' % (OWNED_PATH, base64.b64encode(content).decode())
        remote('python3 -c ' + shlex.quote(code), label)

    def get(path):
        with urllib.request.urlopen(base + path, timeout=15) as response:
            return response.read()

    def start(index):
        nonlocal process, controller_log
        controller_log = (root / f'controller-{index}.log').open('w')
        process = subprocess.Popen([str(binary), '-config', str(root / 'controller.json')], env=env, cwd=repo, stdout=controller_log, stderr=subprocess.STDOUT)
        save(f'controller-{index}-process.json', {'pid': process.pid, 'binary': str(binary)})
        deadline = time.monotonic() + 10
        while time.monotonic() < deadline:
            if process.poll() is not None: raise RuntimeError('normal Controller exited during startup')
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
                process.wait(timeout=15)
            save(f'process-{pid}-stopped.json', {'pid': pid, 'exit_code': process.returncode})
            if process.returncode != 0: raise RuntimeError('normal Controller shutdown failed')
            process = None
        if controller_log is not None:
            controller_log.close(); controller_log = None

    def fixture(test, label):
        with (root / (label + '.log')).open('w') as log:
            subprocess.run(['/usr/local/go/bin/go','test','./internal/controller/app','-run','^'+test+'$','-count=1'],cwd=repo,env=env,stdout=log,stderr=subprocess.STDOUT,check=True,timeout=45)

    def browser(action, label):
        with (root / f'{label}-{action}-browser.log').open('w') as log:
            subprocess.run(['node',str(repo/'tools/pm13-network-tuning/browser.mjs'),str(root),base,action,label],env=env,cwd=repo,stdout=log,stderr=subprocess.STDOUT,check=True,timeout=60)

    def snapshot(label):
        with closing(sqlite3.connect(root/'controller.db')) as db:
            schema = list(db.execute("SELECT type,name,tbl_name,sql FROM sqlite_master ORDER BY type,name"))
            tables = [row[0] for row in db.execute("SELECT name FROM sqlite_master WHERE type='table' ORDER BY name")]
            columns = {table:list(db.execute('PRAGMA table_info("'+table+'")')) for table in tables}
            rows = {table:list(db.execute('SELECT * FROM "'+table+'" ORDER BY rowid')) for table in tables}
        data = json.loads(json.dumps({'schema':schema,'columns':columns,'rows':rows},default=lambda value:{'blob_hex':value.hex()}))
        save(label+'.json',data)
        return data

    def wait_task(label):
        accepted = json.loads((root / f'{label}-accepted.json').read_text())
        id = accepted['data']['id']
        deadline = time.monotonic()+20
        while time.monotonic()<deadline:
            row = json.loads(get('/api/v1/tasks/'+id))['data']
            if row['status'] in ('succeeded','failed'): return row
            time.sleep(0.1)
        raise RuntimeError('Task did not settle: '+label)

    def evidence(label):
        row = wait_task(label)
        save(label+'-get.json',row)
        raw = get('/api/v1/tasks/'+row['id']+'/events')
        (root / (label+'-events.sse')).write_bytes(raw)
        browser('read', label)
        with closing(sqlite3.connect(root/'controller.db')) as db:
            columns = ('task_id','sequence','stream','source','message','created_at')
            logs = [dict(zip(columns, record)) for record in db.execute('SELECT '+','.join(columns)+' FROM task_logs WHERE task_id=? ORDER BY sequence',(row['id'],))]
            payload = json.loads(db.execute('SELECT payload FROM tasks WHERE id=?',(row['id'],)).fetchone()[0])
            sql_task = list(db.execute('SELECT * FROM tasks WHERE id=?',(row['id'],)).fetchone())
        save(label+'-sql.json',{'row':sql_task,'payload':payload,'logs':logs})
        events = [json.loads(block.split('\ndata: ',1)[1]) for block in raw.decode().split('\n\n') if 'event: log\n' in block]
        dom = json.loads((root / (label+'-tasks-dom.json')).read_text())
        assert row['payload']==payload==dom['payload']
        assert logs==events
        assert [(str(x['sequence']),x['stream'],x['source'],x['message']) for x in logs]==[(str(x['sequence']),x['stream'],x['source'],x['message']) for x in dom['logs']]
        assert [x['sequence'] for x in logs]==list(range(1,len(logs)+1))
        assert any(x['source']=='node.network.tuning' for x in logs)
        assert any('reboot persistence' in x['message'] for x in logs)
        assert raw.decode().endswith('\n\n') and 'event: end\n' in raw.decode()
        return row, logs

    try:
        original = observe('vm-original')
        if original['file']['exists']:
            assert original['file']['regular'] and not original['file']['symlink']
            assert base64.b64decode(original['file']['content_base64']).split(b'\n')[0] == MARKER.encode()
            assert 'i' not in original['file']['attrs'], 'preexisting immutable file must be preserved'
        (root/'vm-environment.txt').write_bytes(remote('id; uname -r; cat /etc/os-release; sysctl --version; systemctl --version | head -1; getent passwd "$(id -u)"; command -v xnode || true','environment')[0])
        preserved_before = preserved_remote('remote-preserved-before')
        assert not remote('command -v xnode','polling-precondition',False)[0], 'this bounded proof expects actual unavailable xnode; no fake polling'
        with socket.socket() as listener:
            listener.bind(('127.0.0.1',0)); port=listener.getsockname()[1]
        base='http://127.0.0.1:'+str(port)
        save('controller.json',{'database':{'path':str(root/'controller.db'),'busy_timeout':'5s'},'secret_codec':{'key_file':str(root/'secret-key')},'http':{'enabled':True,'bind_address':'127.0.0.1','port':port},'https':{'enabled':False}})
        fixture('TestNetworkTuningProductionSeed','seed')
        before = snapshot('sqlite-before')
        mutated=True
        set_values(input['baseline'],'success-baseline')
        start(1)
        cancelled_before=observe('cancel-before')
        browser('cancel','success')
        assert observe('cancel-after')==cancelled_before
        assert snapshot('sqlite-after-cancel')==before
        browser('submit','success')
        success, success_logs=evidence('success')
        payload=success['payload']
        assert success['status']=='succeeded' and payload['outcome']=='applied' and payload['exit_code']==0
        assert payload['before']['values']==input['baseline'] and payload['before']['complete']
        assert payload['after']['values']==TARGET and payload['after']['complete']
        assert payload['persistence']['status']=='verified' and payload['persistence']['after_content']==CONTENT.decode()
        assert [stage['name'] for stage in payload['stages']]==['observe_before','apply_runtime','observe_after','write_persistence','read_persistence']
        assert all(stage['exit_code']==0 for stage in payload['stages'])
        success_state=observe('success-remote-after')
        assert success_state['values']==TARGET and base64.b64decode(success_state['file']['content_base64'])==CONTENT
        stop()
        write_file(FAILURE_CONTENT,'failure-owned-file')
        _,code=remote('chattr +i '+shlex.quote(OWNED_PATH),'failure-immutable',False)
        if code != 0:
            save('failure-injection-blocked.json',{'actual_exit':code,'suggestion':'use one actual read-only bind mount on the same owned file; PM technical adjustment required'})
            raise RuntimeError('actual filesystem refused immutable injection; retained originals and restored state')
        immutable=True
        assert 'i' in observe('failure-immutable-observed')['file']['attrs']
        set_values(input['failure_baseline'],'failure-baseline')
        start(2)
        browser('submit','partial')
        partial, partial_logs=evidence('partial')
        payload=partial['payload']
        assert partial['status']=='failed' and payload['outcome']=='partial' and payload['exit_code']==0
        assert payload['before']['values']==input['failure_baseline'] and payload['after']['values']==TARGET
        assert payload['persistence']['status']=='failed' and payload['persistence']['before_content']==FAILURE_CONTENT.decode() and payload['persistence']['after_content']==FAILURE_CONTENT.decode()
        write_exit=next(stage['exit_code'] for stage in payload['stages'] if stage['name']=='write_persistence')
        assert write_exit is not None and write_exit != 0
        assert observe('partial-remote-after')['values']==TARGET, 'must not rollback'
        stop()
        remote('chattr -i '+shlex.quote(OWNED_PATH),'failure-restore-attribute');immutable=False
        fixture('TestNetworkTuningProductionOldTasks','old-task-seed')
        seeded=json.loads((root/'old-tasks.json').read_text())
        before_reopen=snapshot('sqlite-before-reopen')
        remote_before_reopen=observe('remote-before-reopen')
        start(3)
        reopened_success, reopened_success_logs=evidence('success')
        reopened_partial, reopened_partial_logs=evidence('partial')
        assert reopened_success==success and reopened_success_logs==success_logs
        assert reopened_partial==partial and reopened_partial_logs==partial_logs
        for old in seeded:
            row=json.loads(get('/api/v1/tasks/'+old['id']))['data']
            assert row['status']=='failed' and row['payload']['outcome']=='unknown'
            assert row['payload'].get('exit_code')==old['payload'].get('exit_code')
            if old['kind']=='node.network.tuning':
                assert row['payload']['stages']==old['payload']['stages']
                for key in ('node_id','preset','settings','exit_code','before','after','persistence'):
                    assert row['payload'][key]==old['payload'][key], 'lost original tuning fact: '+key
                save('old-'+old['id']+'-accepted.json',{'data':row})
                browser('read','old-'+old['id'])
        assert observe('remote-after-reopen')==remote_before_reopen
        stop()
        after=snapshot('sqlite-after')
        assert after['schema']==before['schema'] and after['columns']==before['columns']
        independent={table:rows for table,rows in before['rows'].items() if table not in ('tasks','task_logs')}
        assert independent=={table:rows for table,rows in after['rows'].items() if table not in ('tasks','task_logs')}
        for table in ('clients','node_drafts','node_revisions','node_client_bindings','node_ssh_host_keys'):
            assert before['rows'][table], 'must preserve nonempty '+table
        original_task_ids={row[0] for row in before['rows']['tasks']}
        assert [row for row in after['rows']['tasks'] if row[0] in original_task_ids]==before['rows']['tasks']
        assert [row for row in after['rows']['task_logs'] if row[0] in original_task_ids]==before['rows']['task_logs']
        old_ids={row['id'] for row in seeded}
        assert [row for row in after['rows']['task_logs'] if row[0] in old_ids]==[row for row in before_reopen['rows']['task_logs'] if row[0] in old_ids], 'reopen emitted execution logs'
        assert preserved_remote('remote-preserved-after')==preserved_before
        polling=[]
        for path in sorted(root.glob('controller-*.log')):
            polling.extend({'file':path.name,'message':line} for line in path.read_text().splitlines() if 'NODE_POLL_SCHEDULE' in line)
        save('default-polling-observations.json',{'source':'original NodePollingScheduler, actual unavailable xnode','diagnostics':polling,'independent_sqlite_equal':True})
        assert polling, 'default polling must run with actual unavailable diagnostics'
        result.update(success_task=success['id'],partial_task=partial['id'],persistence_write_exit=write_exit,old_tasks_classified=len(seeded),independent_sqlite_equal=True,other_remote_state_equal=True,normal_reopen_only_read=True)
    finally:
        cleanup_errors=[]
        try: stop()
        except Exception as error: cleanup_errors.append(str(error))
        try:
            if immutable:
                remote('chattr -i '+shlex.quote(OWNED_PATH),'cleanup-immutable');immutable=False
            if mutated and original is not None:
                if original['file']['exists']:
                    write_file(base64.b64decode(original['file']['content_base64']),'cleanup-original-file')
                    remote('chown '+str(original['file']['uid'])+':'+str(original['file']['gid'])+' '+shlex.quote(OWNED_PATH)+' && chmod '+oct(original['file']['mode'])[2:]+' '+shlex.quote(OWNED_PATH),'cleanup-file-owner-mode')
                else:
                    remote('rm -f -- '+shlex.quote(OWNED_PATH),'cleanup-original-absent')
                set_values(original['values'],'cleanup-original-runtime')
                assert observe('vm-restored')==original
        except Exception as error: cleanup_errors.append(str(error))
        ssh.close()
        result.update(controller_stopped=process is None, browser_stopped=True,immutable_restored=not immutable,cleanup_errors=cleanup_errors)
        save('result.json',result)
        hashes={str(path.relative_to(root)):hashlib.sha256(path.read_bytes()).hexdigest() for path in root.rglob('*') if path.is_file()}
        save('sha256.json',hashes)
        if cleanup_errors: raise RuntimeError('cleanup incomplete; see result.json: '+'; '.join(cleanup_errors))
    print('Real network tuning proof saved in',root)


if __name__ == '__main__':
    main()
