#!/usr/bin/env python3
"""Normal scope-history proof, driven by external JSON and new DB/key/ports.

Build: bash web/build-production.sh. Requires existing paramiko, Chrome and
playwright-core (--playwright-module). The adjacent example defines the input.
Only this run's isolated VM InitNode/CounterRepo fixture is written; its
three directional scopes are declared counters, not measured user traffic.
Original default30s polling writes all central history: no history/latest seed,
manual poll, Task or old service/binary/config replacement. All failed runs and
raw evidence remain in --out; use a new output and DB each time.
"""
import argparse
import base64
import datetime as dt
import hashlib
import importlib.util
import json
import os
from pathlib import Path
import shlex
import shutil
import sqlite3
import subprocess
import sys
import time
import urllib.parse
import uuid
import paramiko

sys.dont_write_bytecode = True
REPO = Path(__file__).resolve().parents[2]
spec = importlib.util.spec_from_file_location('history_helpers', Path(__file__).with_name('node-traffic-history.py'))
helpers = importlib.util.module_from_spec(spec)
spec.loader.exec_module(helpers)
save, http, logical_snapshot = helpers.save, helpers.http, helpers.logical_snapshot
SCOPES = ['client', 'inbound', 'outbound']
DRIVER = r'''
package main
import("encoding/json";"errors";"os";"strconv";"fmt";"database/sql"
 "github.com/wcyws/xui/internal/node/install"
 core "github.com/wcyws/xui/internal/node/state/core"
 "github.com/wcyws/xui/internal/node/state/counters")
type row struct {ID string `json:"scope_id"`; Up string `json:"uplink_total"`;Down string `json:"downlink_total"`;Cycle string `json:"cycle_usage"`;At string `json:"updated_at"`}
type nodeRow struct {Up string `json:"inbound_total"`;Down string `json:"outbound_total"`;Cycle string `json:"cycle_usage"`;At string `json:"updated_at"`}
type sample struct {Node nodeRow `json:"node"`;Client []row `json:"client"`;Inbound []row `json:"inbound"`;Outbound []row `json:"outbound"`}
type input struct {Samples []sample `json:"samples"`}
func must(e error){if e!=nil{panic(e)}}
func integer(s string)int64{v,e:=strconv.ParseInt(s,10,64);must(e);return v}
func main(){mode,root,node:=os.Args[1],os.Args[2],os.Args[3]
 if mode=="init"{r:=install.NewBootstrapper().InitNode(install.InitNodeConfig{NodeID:node,Root:root+"/init",StateDBPath:root+"/state.db",AgentBinary:root+"/bin/xnode-agent",DryRun:true});must(r.Err());return}
 db,e:=core.OpenStateDB(root+"/state.db");must(e);defer db.Close();repo:=counters.NewCounterRepo(db)
 var f input;b,e:=os.ReadFile(root+"/input.json");must(e);must(json.Unmarshal(b,&f));index,e:=strconv.Atoi(mode);must(e);p:=f.Samples[index]
 set:=func(scope counters.TrafficScope,r row){old,e:=repo.Get(scope);if e!=nil&&!errors.Is(e,sql.ErrNoRows){must(e)}
 _,e=repo.AddDelta(scope,counters.TrafficDelta{Uplink:integer(r.Up)-old.UplinkTotal,Downlink:integer(r.Down)-old.DownlinkTotal},integer(r.Cycle)-old.CycleUsage,old.LastRawUplink,old.LastRawDownlink,old.XrayBootID);must(e)
 _,e=db.Exec(`UPDATE traffic_counters SET updated_at=? WHERE scope_type=? AND scope_id=?`,r.At,scope.Type,scope.ID);must(e)
 fmt.Println(scope.Type,scope.ID,r.Up,r.Down,r.Cycle,r.At)
 }
 // Only this isolated fixture DB: replace its declared directional rows so
 // the second batch has real missing/new objects. No old Node DB is touched.
 _,e=db.Exec(`DELETE FROM traffic_counters WHERE scope_type IN ('client','inbound','outbound')`);must(e)
 for scope,rows:=range map[string][]row{"client":p.Client,"inbound":p.Inbound,"outbound":p.Outbound}{for _,r:=range rows{set(counters.TrafficScope{Type:scope,ID:r.ID},r)}}
 set(counters.TrafficScope{Type:"node",ID:node},row{Up:p.Node.Up,Down:p.Node.Down,Cycle:p.Node.Cycle,At:p.Node.At})
}
'''

def main():
    parser = argparse.ArgumentParser(description=__doc__)
    for name in ['input', 'out', 'db', 'key', 'profile', 'binary', 'playwright-module']:
        parser.add_argument('--'+name, required=True)
    parser.add_argument('--ssh-port', type=int)
    parser.add_argument('--port', type=int, help='override input.http_port')
    parser.add_argument('--chrome', default='/opt/google/chrome/chrome')
    args = parser.parse_args()
    os.umask(0o077)
    out = Path(args.out).resolve(); out.mkdir(parents=True, exist_ok=False)
    db, key = Path(args.db).resolve(), Path(args.key).resolve()
    assert not db.exists(), 'use a new DB'
    db.parent.mkdir(parents=True, exist_ok=True); key.parent.mkdir(parents=True, exist_ok=True)
    if not key.exists(): key.write_bytes(base64.b64encode(os.urandom(32))+b'\n')
    assert key.stat().st_mode & 0o077 == 0 and Path(args.profile).stat().st_mode & 0o077 == 0
    f = json.loads(Path(args.input).read_text()); save(out/'input.json', f)
    assert len(f['samples']) == 2 and f['limit'] == 1
    for batch in f['samples']:
        for scope in SCOPES:
            assert len(batch[scope]) >= 2
            for row in batch[scope]:
                for lane in ['uplink_total', 'downlink_total', 'cycle_usage']:
                    assert isinstance(row[lane], str) and 0 <= int(row[lane]) <= 9223372036854775807
    for artifact in [Path(__file__), Path(__file__).with_suffix('.browser.mjs')]: shutil.copy2(artifact, out/artifact.name)
    runtime = out/'runtime'; runtime.mkdir(); shutil.copy2(args.binary, runtime/'xpanel-controller')
    binary = runtime/'xpanel-controller'
    save(out/'build-inputs.json', {'head': subprocess.check_output(['git','rev-parse','HEAD'],cwd=REPO,text=True).strip(), 'binary_sha256':hashlib.sha256(binary.read_bytes()).hexdigest(), 'input_sha256':hashlib.sha256(Path(args.input).read_bytes()).hexdigest()})
    source = REPO/'.local/node-scope-history'/('runtime-'+uuid.uuid4().hex[:12]); source.mkdir(parents=True)
    (source/'driver.go').write_text(DRIVER); (out/'driver.go').write_text(DRIVER)
    binaries = {}
    for name, target in [('driver',str(source/'driver.go')),('xnode','./cmd/xnode'),('xnode-agent','./cmd/xnode-agent')]:
        path = source/name
        with (out/('build-'+name+'.log')).open('wb') as log: subprocess.run(['go','build','-o',str(path),target],cwd=REPO,stdout=log,stderr=subprocess.STDOUT,check=True)
        binaries[name] = path; shutil.copy2(path, runtime/name)
    profile = json.loads(Path(args.profile).read_text())
    ssh = paramiko.SSHClient(); ssh.set_missing_host_key_policy(paramiko.AutoAddPolicy())
    ssh.connect(profile['host'],port=profile.get('ssh_port') or 22,username=profile['username'],password=profile['password'],timeout=15)
    remote = '/root/xui-node-scope-history-'+uuid.uuid4().hex[:12]
    agent_pid = sshd_pid = process = None
    processes, logs = [], []
    remote_created = False
    def command(text, label, check=True):
        _, stdout, stderr = ssh.exec_command(text,timeout=45)
        data, error = stdout.read(), stderr.read(); code = stdout.channel.recv_exit_status()
        (out/(label+'.stdout')).write_bytes(data); (out/(label+'.stderr')).write_bytes(error)
        if check and code: raise RuntimeError(f'{label}: exit {code}; inspect original logs')
        return data
    def upload(path, data, mode=0o600):
        with ssh.open_sftp() as s:
            with s.open(path,'wb') as stream: stream.write(data)
            s.chmod(path,mode)
    def driver(index):
        return command(' '.join(map(shlex.quote,[remote+'/bin/driver',str(index),remote,node_id])),'counter-fixture-'+str(index))
    preserve = 'systemctl is-active xnode-agent xray; sha256sum /usr/local/bin/xnode /usr/local/bin/xnode-agent /etc/xui/agent/config.json; systemctl show -p MainPID xnode-agent xray'
    before = command(preserve,'vm-preserved-before')
    port = args.port or f['http_port']; base = 'http://127.0.0.1:'+str(port)
    env = {k:v for k,v in os.environ.items() if not k.startswith('XUI_CONTROLLER_')}
    env.update(XUI_CONTROLLER_DB_PATH=str(db),XUI_CONTROLLER_SECRET_KEY_FILE=str(key),XUI_CONTROLLER_HTTP_ENABLED='true',XUI_CONTROLLER_HTTPS_ENABLED='false',XUI_CONTROLLER_HTTP_BIND_ADDRESS='127.0.0.1',XUI_CONTROLLER_HTTP_PORT=str(port))
    def start(label):
        nonlocal process
        log = (out/('controller-'+label+'.log')).open('wb'); logs.append(log)
        process = subprocess.Popen([str(binary)],cwd=REPO,env=env,stdout=log,stderr=subprocess.STDOUT); processes.append({'label':label,'pid':process.pid})
        deadline = time.monotonic()+25
        while time.monotonic() < deadline:
            if process.poll() is not None: raise RuntimeError('Controller exited; inspect original log')
            try: http(base,'GET','/nodes'); return
            except (OSError,AssertionError): time.sleep(.2)
        raise RuntimeError('Controller startup deadline')
    def stop():
        nonlocal process
        if process is None: return
        process.terminate()
        try: process.wait(timeout=25)
        except subprocess.TimeoutExpired: process.kill(); process.wait(); raise RuntimeError('Controller bounded shutdown failed')
        processes[-1]['exit_code'] = process.returncode; process = None
        assert processes[-1]['exit_code'] == 0, processes[-1]
    def rows():
        with sqlite3.connect(db) as c: return c.execute('SELECT sample_id,received_at,raw FROM node_traffic_history WHERE node_id=? ORDER BY received_at,sample_id',(node_id,)).fetchall()
    def wait_points(count):
        deadline = time.monotonic()+50
        while time.monotonic() < deadline:
            result = rows()
            if len(result) >= count: return result
            time.sleep(.3)
        raise RuntimeError('default polling did not persist required receptions')
    def get(scope, frm=None, to=None, cursor=None, limit=500):
        q = {'scope':scope,'from':frm or f['from'],'to':to or f['to'],'limit':str(limit)}
        if cursor is not None: q['cursor'] = cursor
        body, headers = http(base,'GET','/nodes/'+node_id+'/scope-history?'+urllib.parse.urlencode(q))
        assert headers['Cache-Control'] == 'no-store'; return body['data']
    def browser(mode):
        cmd = ['node',str(Path(__file__).with_suffix('.browser.mjs')),str(out),base,mode,str(Path(args.playwright_module).resolve()),args.chrome,str(db),sys.executable]
        with (out/('browser-'+mode+'.log')).open('wb') as log: subprocess.run(cmd,cwd=REPO,stdout=log,stderr=subprocess.STDOUT,check=True)
    try:
        start('prepare')
        credential = http(base,'POST','/credentials',{'name':f['alias']+' SSH','type':'password','username':profile['username'],'secret':profile['password']})[0]['data']
        node = http(base,'POST','/nodes',{'alias':f['alias'],'host':'127.0.0.1','port':9,'credential':credential['id']})[0]['data']; node_id = node['ID']
        empty = http(base,'POST','/nodes',{'alias':f['uncollected_alias'],'host':'127.0.0.1','port':9,'credential':credential['id']})[0]['data']
        save(out/'created-identity.json',{'node':node,'uncollected':empty})
        stop()
        command('mkdir -p '+shlex.quote(remote+'/bin')+' '+shlex.quote(remote+'/agent'),'remote-directories'); remote_created = True
        with ssh.open_sftp() as s:
            for name,path in binaries.items(): s.put(str(path),remote+'/bin/'+name); s.chmod(remote+'/bin/'+name,0o755)
        upload(remote+'/input.json',json.dumps(f).encode()); driver('init'); driver(0)
        config = {'traffic_interval':'5s','state_db_path':remote+'/state.db','ipc_socket_path':remote+'/agent.sock','core':{'type':'xray','api_address':'127.0.0.1:10085'}}
        upload(remote+'/agent/config.json',json.dumps(config).encode())
        upload(remote+'/start-agent',('#!/bin/sh\nmount --bind '+shlex.quote(remote+'/agent')+' /etc/xui/agent\nexec '+shlex.quote(remote+'/bin/xnode-agent')+'\n').encode(),0o755)
        command('nohup setsid unshare --mount --propagation private '+shlex.quote(remote+'/start-agent')+' >'+shlex.quote(remote+'/agent.log')+' 2>&1 </dev/null & echo $! >'+shlex.quote(remote+'/agent.pid'),'start-isolated-agent')
        agent_pid = int(command('cat '+shlex.quote(remote+'/agent.pid'),'agent-pid').strip())
        command('sleep 1; test -S '+shlex.quote(remote+'/agent.sock'),'agent-ready')
        ssh_port = args.ssh_port or f.get('ssh_port')
        assert ssh_port and 1 <= ssh_port <= 65535, 'provide isolated --ssh-port or input.ssh_port'
        wrapper = '#!/bin/sh\nprintf "%s\\n" "$SSH_ORIGINAL_COMMAND" >> '+shlex.quote(remote+'/ssh-execs.log')+'\nif [ "$SSH_ORIGINAL_COMMAND" != "xnode snapshot --json" ]; then exit 64; fi\nexec nsenter -t '+str(agent_pid)+' -m -- '+shlex.quote(remote+'/bin/xnode')+' snapshot --json\n'
        upload(remote+'/ssh-command',wrapper.encode(),0o755)
        ssh_config = f'Port {ssh_port}\nListenAddress 0.0.0.0\nHostKey /etc/ssh/ssh_host_ed25519_key\nPidFile {remote}/sshd.pid\nPasswordAuthentication yes\nPermitRootLogin yes\nUsePAM no\nAllowUsers {profile["username"]}\nForceCommand {remote}/ssh-command\nLogLevel VERBOSE\n'
        upload(remote+'/sshd_config',ssh_config.encode())
        command('nohup /usr/sbin/sshd -D -f '+shlex.quote(remote+'/sshd_config')+' -E '+shlex.quote(remote+'/sshd.log')+' >'+shlex.quote(remote+'/sshd-start.log')+' 2>&1 </dev/null & echo $! >'+shlex.quote(remote+'/sshd-process.pid'),'start-isolated-sshd')
        sshd_pid = int(command('cat '+shlex.quote(remote+'/sshd-process.pid'),'sshd-pid').strip())
        start('connect'); http(base,'PATCH','/nodes/'+node_id,{'host':profile['host'],'ssh_port':ssh_port}); stop()
        start('default-polling'); first = wait_points(1)[0]
        driver(1); second = wait_points(2)[1]
        # Freeze only new center metadata; all old VM services remain untouched.
        http(base,'PATCH','/nodes/'+node_id,{'host':'127.0.0.1','ssh_port':9}); stop()
        saved_rows = rows(); assert len(saved_rows) == 2, 'expected the two bounded default receptions'
        start('read-only')
        expected = {scope:get(scope) for scope in SCOPES}; checks = []
        for index,(sid,received,raw) in enumerate(saved_rows):
            (out/f'sample-{sid}-raw.json').write_bytes(raw)
            traffic = json.loads(raw)['data']['traffic']; assert traffic['error'] is None
            for scope,raw_name in [('client','clients'),('inbound','inbounds'),('outbound','outbounds')]:
                original = traffic['value'][raw_name]
                oracle = sorted(f['samples'][index][scope],key=lambda r:r['scope_id'])
                assert [{k:str(r[k]) if k in ['uplink_total','downlink_total','cycle_usage'] else r[k] for k in r} for r in original] == oracle, (index,scope,original,oracle)
                item = expected[scope]['items'][index]
                assert item['sample_id'] == str(sid) and helpers.utc_nanoseconds_text(item['received_at']) == received
                assert item['state'] == 'available' and item['rows'] == oracle
                checks.append({'scope':scope,'sample_id':str(sid),'rows':item['rows'],'raw_sha256':hashlib.sha256(raw).hexdigest()})
        save(out/'raw-db-http-checks.json',checks)
        for scope in SCOPES:
            save(out/('http-'+scope+'.json'),expected[scope])
            boundary = get(scope,first[1],second[1]); assert [i['sample_id'] for i in boundary['items']] == [str(first[0])]; save(out/('boundary-'+scope+'.json'),boundary)
            p = get(scope,limit=1); assert p['next_cursor']; after = get(scope,cursor=p['next_cursor'],limit=1)
            assert after['items'] == expected[scope]['items'][1:] and after['next_cursor'] is None
        save(out/'fixture.json',dict(f,node_id=node_id,uncollected_id=empty['ID'],expected=expected))
        time.sleep(1)
        before_db = logical_snapshot(db); save(out/'get-database-before.json',before_db)
        execs = command('cat '+shlex.quote(remote+'/ssh-execs.log'),'ssh-execs-before-get')
        browser('live')
        for scope in SCOPES: assert get(scope)['items'] == expected[scope]['items']
        after_db = logical_snapshot(db); save(out/'get-database-after.json',after_db); assert before_db == after_db
        assert execs == command('cat '+shlex.quote(remote+'/ssh-execs.log'),'ssh-execs-after-get')
        print('INTEGRATED '+str(out),flush=True)
        # Deliberate SQL fault DDL has its own before/after evidence. SQLite
        # quotes restored table names in sqlite_master; do not count that DDL
        # as a GET mutation or weaken the exact pure-read schema comparison.
        save(out/'fault-database-before.json',logical_snapshot(db))
        browser('failure')
        fault_after = logical_snapshot(db); save(out/'fault-database-after.json',fault_after)
        assert after_db['tables'] == fault_after['tables']
        stop(); start('same-db-key-reopen')
        time.sleep(1)
        reopen_before = logical_snapshot(db); save(out/'get-reopen-before.json',reopen_before)
        browser('reopen')
        reopen_after = logical_snapshot(db); save(out/'get-reopen-after.json',reopen_after); assert reopen_before == reopen_after
        for scope in SCOPES: assert get(scope)['items'] == expected[scope]['items']
        assert rows() == saved_rows
        # Separate background accounting failures from successful persistence.
        diagnostics = '\n'.join(p.read_text() for p in out.glob('controller-*.log'))
        save(out/'background-accounting.json',{'F11':'original coordinator commits fixture lifetime contributions; inspect CONTROLLER_TRAFFIC_SYNC and full DB rows. This is fixture input, not measured business B','F12':'attempted after F11 commit; fixture has no center Client/Binding/policy, per-client eligibility failures are retained in logs; no successful synchronization claimed','history_successes':diagnostics.count('CONTROLLER_TRAFFIC_HISTORY_SAVE'),'central_client_rows':sqlite3.connect(db).execute('SELECT COUNT(*) FROM clients').fetchone()[0]})
        save(out/'result.json',{'default_polling_points':2,'central_history_seeded':False,'raw_db_http_exact_scopes':SCOPES,'normal_embedded_statistics':True,'discovery_missing_new_id_zero':True,'true_cursor_retry_reread':True,'same_DB_key_reopen':True,'full_schema_rows_columns_blobs_GET_unchanged':True,'GET_remote_execs_unchanged':True,'boundary':'[first received_at, second received_at) contains first only','limitations':'Explicit isolated CounterRepo fixture, not real user metering or center B. F11/F12 background are recorded separately. Old VM services/binaries/config preserved; only this new center target disabled for read checks.'})
        print('COMPLETED '+str(out/'result.json'),flush=True)
    finally:
        # A browser failure must not leave a renamed table behind.
        with sqlite3.connect(db) as c:
            if c.execute("SELECT COUNT(*) FROM sqlite_master WHERE name='scope_history_read_fault'").fetchone()[0]: c.execute('ALTER TABLE scope_history_read_fault RENAME TO node_traffic_history')
        stop(); save(out/'process-exits.json',processes)
        if sshd_pid: command('kill -TERM '+str(sshd_pid),'stop-isolated-sshd',False)
        if agent_pid: command('kill -TERM '+str(agent_pid),'stop-isolated-agent',False)
        time.sleep(.5)
        after = command(preserve,'vm-preserved-after'); assert before == after, 'old VM service/config/binary changed'
        live = []
        for label,pid in [('agent',agent_pid),('sshd',sshd_pid)]:
            if pid:
                state = command('ps -o stat= -p '+str(pid),'final-'+label+'-state',False).decode().strip()
                if state and not state.startswith('Z'): live.append({'label':label,'pid':pid,'state':state})
        assert not live, live
        if remote_created:
            command('tar -C '+shlex.quote(remote)+' --exclude=bin --exclude=init --exclude=evidence.tgz -czf '+shlex.quote(remote+'/evidence.tgz')+' .','archive-isolated-state')
            with ssh.open_sftp() as s: s.get(remote+'/evidence.tgz',str(out/'vm-isolated-evidence.tgz'))
        save(out/'resource-handover.json',{'remote':remote,'existing_services_binaries_config_equal':before==after,'own_processes_not_running':not live,'VM_control_returned':True,'retained_isolated_fixture':True})
        ssh.close()
        for log in logs: log.close()

if __name__ == '__main__': main()
