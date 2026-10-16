#!/usr/bin/env python3
"""Normal Client B overview proof with external input/out/new DB/key/ports.

Build: bash web/build-production.sh. Requires existing paramiko, Chrome and
playwright-core (--playwright-module). Adjacent example and PM preselected input
use the same schema. Only initial/advance/reread/later-client fixtures are used. Two isolated VM InitNode/CounterRepo/Agent/real OpenSSH/CLI
sources feed the original default30s production poller. No central history seed.
Counter fixtures are declared lifetime bytes, not measured user network traffic.
All failed attempts, exact inputs/oracle, commands, raw, DB and browser evidence
remain in --out. The existing VM services/binaries/config are preserved.
"""
import argparse
import base64
from collections import Counter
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
DRIVER = r'''
package main
import("encoding/json";"errors";"os";"strconv";"fmt";"database/sql"
 "github.com/wcyws/xui/internal/node/install"
 core "github.com/wcyws/xui/internal/node/state/core"
 "github.com/wcyws/xui/internal/node/state/counters")
type row struct {Up string `json:"uplink_total"`;Down string `json:"downlink_total"`;At string `json:"updated_at"`}
type input struct {Client string `json:"client_id"`;Later string `json:"later_client_id"`;Nodes []map[string]json.RawMessage `json:"nodes"`;LaterRow row `json:"later_client"`}
func must(e error){if e!=nil{panic(e)}}
func integer(s string)int64{v,e:=strconv.ParseInt(s,10,64);must(e);return v}
func main(){mode,root,node:=os.Args[1],os.Args[2],os.Args[3]
 if mode=="init"{r:=install.NewBootstrapper().InitNode(install.InitNodeConfig{NodeID:node,Root:root+"/init",StateDBPath:root+"/state.db",AgentBinary:root+"/../bin/xnode-agent",DryRun:true});must(r.Err());return}
 db,e:=core.OpenStateDB(root+"/state.db");must(e);defer db.Close();repo:=counters.NewCounterRepo(db)
 var f input;b,e:=os.ReadFile(root+"/input.json");must(e);must(json.Unmarshal(b,&f));index,e:=strconv.Atoi(os.Args[4]);must(e)
 set:=func(kind,id string,r row){scope:=counters.TrafficScope{Type:kind,ID:id};old,e:=repo.Get(scope);if e!=nil&&!errors.Is(e,sql.ErrNoRows){must(e)}
 _,e=repo.AddDelta(scope,counters.TrafficDelta{Uplink:integer(r.Up)-old.UplinkTotal,Downlink:integer(r.Down)-old.DownlinkTotal},0,old.LastRawUplink,old.LastRawDownlink,old.XrayBootID);must(e)
 _,e=db.Exec(`UPDATE traffic_counters SET updated_at=? WHERE scope_type=? AND scope_id=?`,r.At,kind,id);must(e)
 fmt.Println(kind,id,r.Up,r.Down,r.At)
 }
 if mode=="later_client"{set("client",f.Later,f.LaterRow);return}
 var r row;must(json.Unmarshal(f.Nodes[index][mode],&r))
 set("client",f.Client,r)
 // Node total is independent and small; it is never counted as B.
 set("node",node,row{Up:"23",Down:"31",At:r.At})
}
'''


def main():
    parser = argparse.ArgumentParser(description=__doc__)
    for name in ['input', 'out', 'db', 'key', 'profile', 'binary', 'playwright-module']:
        parser.add_argument('--'+name, required=True)
    parser.add_argument('--port', type=int)
    parser.add_argument('--remote-tmpfs', action='store_true', help='use a 192 MiB tmpfs on this run isolated VM directory when root disk is full; archived locally before unmount')
    parser.add_argument('--ssh-ports', type=int, nargs=2)
    parser.add_argument('--chrome', default='/opt/google/chrome/chrome')
    args = parser.parse_args()
    os.umask(0o077)
    out = Path(args.out).resolve(); out.mkdir(parents=True, exist_ok=False)
    db, key = Path(args.db).resolve(), Path(args.key).resolve()
    assert not db.exists(), 'use a new DB'
    db.parent.mkdir(parents=True, exist_ok=True); key.parent.mkdir(parents=True, exist_ok=True)
    if not key.exists(): key.write_bytes(base64.b64encode(os.urandom(32))+b'\n')
    assert key.stat().st_mode & 0o077 == 0 and Path(args.profile).stat().st_mode & 0o077 == 0
    save(out/'invocation.json', {'argv':[sys.executable,*sys.argv],'cwd':str(REPO)})
    f = json.loads(Path(args.input).read_text()); save(out/'input.json', f)
    assert len(f['nodes']) == 2 and f['limit'] == 1
    # Freeze expected deltas from input before running any product query.
    expected = []
    for index, node in enumerate(f['nodes']):
        old = {'uplink_total':'0', 'downlink_total':'0'}
        for stage in ['initial', 'advance', 'reread']:
            if stage not in node: continue
            row = node[stage]
            up, down = max(0, int(row['uplink_total'])-int(old['uplink_total'])), max(0, int(row['downlink_total'])-int(old['downlink_total']))
            assert up or down
            expected.append({'node_index':index,'stage':stage,'client_id':f['client_id'],'uplink_delta':str(up),'downlink_delta':str(down),'source_updated_at':row['updated_at']})
            old = row
    expected.append({'node_index':1,'stage':'later_client','client_id':f['later_client_id'],'uplink_delta':f['later_client']['uplink_total'],'downlink_delta':f['later_client']['downlink_total'],'source_updated_at':f['later_client']['updated_at']})
    save(out/'input-oracle.json', expected)
    for artifact in [Path(__file__), Path(__file__).with_suffix('.browser.mjs')]: shutil.copy2(artifact, out/artifact.name)
    runtime = out/'runtime'; runtime.mkdir(); shutil.copy2(args.binary, runtime/'xpanel-controller'); binary = runtime/'xpanel-controller'
    save(out/'source-sha256.json', {str(p.relative_to(REPO)):hashlib.sha256(p.read_bytes()).hexdigest() for p in [Path(__file__),Path(__file__).with_suffix('.browser.mjs'),Path(__file__).with_name('node-traffic-history.py'),REPO/'web/src/features/statistics/ClientTrafficHistory.tsx']})
    save(out/'build-inputs.json', {'head':subprocess.check_output(['git','rev-parse','HEAD'],cwd=REPO,text=True).strip(),'binary_sha256':hashlib.sha256(binary.read_bytes()).hexdigest(),'input_sha256':hashlib.sha256(Path(args.input).read_bytes()).hexdigest(),'oracle_sha256':hashlib.sha256((out/'input-oracle.json').read_bytes()).hexdigest()})
    source = REPO/'.local/client-b-overview'/('runtime-'+uuid.uuid4().hex[:12]); source.mkdir(parents=True)
    (source/'driver.go').write_text(DRIVER); (out/'driver.go').write_text(DRIVER)
    binaries = {}
    for name,target in [('driver',str(source/'driver.go')),('xnode','./cmd/xnode'),('xnode-agent','./cmd/xnode-agent')]:
        path = source/name
        with (out/('build-'+name+'.log')).open('wb') as log: subprocess.run(['go','build','-o',str(path),target],cwd=REPO,stdout=log,stderr=subprocess.STDOUT,check=True)
        binaries[name] = path; shutil.copy2(path,runtime/name)
    profile = json.loads(Path(args.profile).read_text())
    ssh = paramiko.SSHClient(); ssh.set_missing_host_key_policy(paramiko.AutoAddPolicy())
    ssh.connect(profile['host'],port=profile.get('ssh_port') or 22,username=profile['username'],password=profile['password'],timeout=15)
    remote = '/root/xui-client-b-overview-'+uuid.uuid4().hex[:12]
    save(out/'runtime-source.json', {'source':str(source),'remote':remote,'sha256':{k:hashlib.sha256(v.read_bytes()).hexdigest() for k,v in binaries.items()}})
    roots = [remote+'/node-'+str(i) for i in range(2)]
    port = args.port or f['http_port']; ssh_ports = args.ssh_ports or f['ssh_ports'];base = 'http://127.0.0.1:'+str(port)
    process = None; browser_process = None; processes, logs, agents, sshds = [], [], [], []
    node_ids = []
    def command(text,label,check=True):
        _,stdout,stderr = ssh.exec_command(text,timeout=45)
        data,error = stdout.read(),stderr.read();code = stdout.channel.recv_exit_status()
        (out/(label+'.stdout')).write_bytes(data);(out/(label+'.stderr')).write_bytes(error)
        save(out/(label+'.command.json'),{'command':text,'exit_code':code})
        if check and code: raise RuntimeError(f'{label}: exit {code}; inspect original logs')
        return data
    def upload(path,data,mode=0o600):
        with ssh.open_sftp() as s:
            with s.open(path,'wb') as stream: stream.write(data)
            s.chmod(path,mode)
    def driver(i,stage):
        return command(' '.join(map(shlex.quote,[remote+'/bin/driver',stage,roots[i],node_ids[i],str(i)])),f'counter-{i}-{stage}-{time.time_ns()}')
    preserve = 'systemctl is-active xnode-agent xray; sha256sum /usr/local/bin/xnode /usr/local/bin/xnode-agent /etc/xui/agent/config.json; systemctl show -p MainPID xnode-agent xray'
    before_vm = command(preserve,'vm-preserved-before')
    env = {k:v for k,v in os.environ.items() if not k.startswith('XUI_CONTROLLER_')}
    env.update(XUI_CONTROLLER_DB_PATH=str(db),XUI_CONTROLLER_SECRET_KEY_FILE=str(key),XUI_CONTROLLER_HTTP_ENABLED='true',XUI_CONTROLLER_HTTPS_ENABLED='false',XUI_CONTROLLER_HTTP_BIND_ADDRESS='127.0.0.1',XUI_CONTROLLER_HTTP_PORT=str(port))
    def start(label):
        nonlocal process
        log = (out/('controller-'+label+'.log')).open('wb');logs.append(log)
        process = subprocess.Popen([str(binary)],cwd=REPO,env=env,stdout=log,stderr=subprocess.STDOUT);processes.append({'label':label,'pid':process.pid})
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
        except subprocess.TimeoutExpired: process.kill();process.wait();raise RuntimeError('Controller bounded shutdown failed')
        processes[-1]['exit_code'] = process.returncode;process = None
        assert processes[-1]['exit_code'] == 0, processes[-1]
    def sql(statement,values=()):
        with sqlite3.connect(db) as c: return c.execute(statement,values).fetchall()
    def wait_for(predicate,label):
        deadline = time.monotonic()+50
        while time.monotonic()<deadline:
            if predicate(): return
            time.sleep(.3)
        raise RuntimeError('default polling deadline: '+label)
    def event_count(): return sql('SELECT COUNT(*) FROM client_contribution_history')[0][0]
    def raw_counts(): return dict(sql('SELECT node_id,COUNT(*) FROM node_traffic_history GROUP BY node_id'))
    def get(frm=None,to=None,cursor=None,limit=500,expected_status=200):
        q={'from':frm or f['from'],'to':to or f['to'],'limit':str(limit)}
        if cursor is not None:q['cursor']=cursor
        b,h=http(base,'GET','/traffic/client-history?'+urllib.parse.urlencode(q),expected=expected_status)
        assert h['Cache-Control']=='no-store';return b['data'] if expected_status==200 else b
    def browser(mode, background=False):
        cmd=['node',str(Path(__file__).with_suffix('.browser.mjs')),str(out),base,mode,str(Path(args.playwright_module).resolve()),args.chrome,str(db),sys.executable]
        log=(out/('browser-'+mode+'.log')).open('wb');logs.append(log)
        if background:return subprocess.Popen(cmd,cwd=REPO,stdout=log,stderr=subprocess.STDOUT)
        subprocess.run(cmd,cwd=REPO,stdout=log,stderr=subprocess.STDOUT,check=True)
    def snapshot(label):
        s=logical_snapshot(db);save(out/(label+'.json'),s);return s
    def remote_execs(label):
        return [command('cat '+shlex.quote(r+'/ssh-execs.log'),label+'-'+str(i)) for i,r in enumerate(roots)]
    try:
        start('prepare')
        cred=http(base,'POST','/credentials',{'name':f['node_aliases'][0]+' SSH','type':'password','username':profile['username'],'secret':profile['password']})[0]['data']
        for alias in f['node_aliases']:
            node=http(base,'POST','/nodes',{'alias':alias,'host':'127.0.0.1','port':9,'credential':cred['id']})[0]['data'];node_ids.append(node['ID'])
        for id in [f['client_id']]:
            created=http(base,'POST','/clients',{'id':id,'name':'History '+id,'email':id+'@example.invalid','vless_uuid':id,'hy2_auth':'fixture-'+id,'xray_user_stat_identity':id})[0]['data'];save(out/('client-created-'+id+'.json'),created)
        save(out/'created-identity.json',{'node_ids':node_ids,'client_ids':[f['client_id']], 'historical_id_without_directory':f['later_client_id']});stop()
        command('mkdir -p '+shlex.quote(remote),'remote-root')
        if args.remote_tmpfs:command('mount -t tmpfs -o size=192m tmpfs '+shlex.quote(remote),'remote-tmpfs')
        command('mkdir -p '+shlex.quote(remote+'/bin'),'remote-bin')
        with ssh.open_sftp() as s:
            for name,path in binaries.items():s.put(str(path),remote+'/bin/'+name);s.chmod(remote+'/bin/'+name,0o755)
        for i,root in enumerate(roots):
            command('mkdir -p '+shlex.quote(root+'/agent'),'remote-root-'+str(i));upload(root+'/input.json',json.dumps(f).encode());driver(i,'init');driver(i,'initial')
            config={'traffic_interval':'5s','state_db_path':root+'/state.db','ipc_socket_path':root+'/agent.sock','core':{'type':'xray','api_address':'127.0.0.1:10085'}}
            upload(root+'/agent/config.json',json.dumps(config).encode())
            upload(root+'/start-agent',('#!/bin/sh\nmount --bind '+shlex.quote(root+'/agent')+' /etc/xui/agent\nexec '+shlex.quote(remote+'/bin/xnode-agent')+'\n').encode(),0o755)
            command('nohup setsid unshare --mount --propagation private '+shlex.quote(root+'/start-agent')+' >'+shlex.quote(root+'/agent.log')+' 2>&1 </dev/null & echo $! >'+shlex.quote(root+'/agent.pid'),'start-agent-'+str(i))
            pid=int(command('cat '+shlex.quote(root+'/agent.pid'),'agent-pid-'+str(i)).strip());agents.append(pid)
            command('sleep 1; test -S '+shlex.quote(root+'/agent.sock'),'agent-ready-'+str(i))
            wrapper='#!/bin/sh\nprintf "%s\\n" "$SSH_ORIGINAL_COMMAND" >> '+shlex.quote(root+'/ssh-execs.log')+'\nif [ "$SSH_ORIGINAL_COMMAND" != "xnode snapshot --json" ]; then exit 64; fi\nexec nsenter -t '+str(pid)+' -m -- '+shlex.quote(remote+'/bin/xnode')+' snapshot --json\n'
            upload(root+'/ssh-command',wrapper.encode(),0o755)
            cfg=f'Port {ssh_ports[i]}\nListenAddress 0.0.0.0\nHostKey /etc/ssh/ssh_host_ed25519_key\nPidFile {root}/sshd.pid\nPasswordAuthentication yes\nPermitRootLogin yes\nUsePAM no\nAllowUsers {profile["username"]}\nForceCommand {root}/ssh-command\nLogLevel VERBOSE\n'
            upload(root+'/sshd_config',cfg.encode());command('nohup /usr/sbin/sshd -D -f '+shlex.quote(root+'/sshd_config')+' -E '+shlex.quote(root+'/sshd.log')+' >'+shlex.quote(root+'/sshd-start.log')+' 2>&1 </dev/null & echo $! >'+shlex.quote(root+'/sshd-process.pid'),'start-sshd-'+str(i))
            sshds.append(int(command('cat '+shlex.quote(root+'/sshd-process.pid'),'sshd-pid-'+str(i)).strip()))
        start('connect')
        for i,id in enumerate(node_ids):http(base,'PATCH','/nodes/'+id,{'host':profile['host'],'ssh_port':ssh_ports[i]})
        stop();start('default-polling')
        wait_for(lambda:event_count()==2,'initial two nodes');save(out/'initial-http.json',get());snapshot('initial-db')
        for i in range(2):driver(i,'advance')
        wait_for(lambda:event_count()==4,'advance two nodes');snapshot('advance-db')
        driver(1,'later_client');wait_for(lambda:event_count()==5,'new historical client')
        http(base,'GET','/clients/'+f['later_client_id']+'/traffic',expected=404)
        def validate(items, include_reread):
            want=Counter((node_ids[e['node_index']],e['client_id'],e['uplink_delta'],e['downlink_delta'],e['source_updated_at']) for e in expected if include_reread or e['stage']!='reread')
            actual=Counter((e['node_id'],e['client_id'],e['uplink_delta'],e['downlink_delta'],e['source_updated_at']) for e in items)
            assert actual==want,(actual,want)
            assert all(e['source']=='persisted_node_counters' for e in items)
        all_history=get();items=all_history['items'];validate(items,False)
        save(out/'http-history.json',all_history)
        save(out/'fixture.json',dict(f,node_ids=node_ids,expected=all_history))
        browser_process=browser('live',background=True)
        wait_for(lambda:(out/'browser-fixed-upper-ready.json').exists(),'browser first page')
        driver(0,'reread');wait_for(lambda:event_count()==6,'reread positive event through default polling')
        updated=get();validate(updated['items'],True);save(out/'reread-http-history.json',updated)
        save(out/'new-event-ready.json',updated)
        assert browser_process.wait(timeout=60)==0,'inspect browser-live.log'
        browser_process=None
        print('INTEGRATED '+str(out),flush=True)
        # Fresh default-polling round, then bounded reads. All schema/tables/
        # columns/rows/BLOB and remote command logs must remain identical.
        counts=raw_counts();wait_for(lambda:all(raw_counts().get(id,0)>counts.get(id,0) for id in node_ids),'before failure read window')
        # Canonicalize table quoting before the fault window; the deliberate
        # rename/recovery then restores the identical complete schema.
        sql('ALTER TABLE client_contribution_history RENAME TO client_history_read_fault')
        sql('ALTER TABLE client_history_read_fault RENAME TO client_contribution_history')
        before=snapshot('fault-before');execs=remote_execs('fault-execs-before')
        browser('failure');assert before==snapshot('fault-after');assert execs==remote_execs('fault-execs-after')
        save(out/'fault-read-proof.json',{'complete_database_equal':True,'remote_commands_equal':True,'default_polling_configured':True,'fault':'temporary table rename, restored; true safe HTTP500'})
        stop();start('same-db-key-reopen')
        wait_for(lambda:event_count()==6 and sum(raw_counts().values())>sum(counts.values())+2,'reopened default reception')
        # Allow the startup poll to finish its separate F12/latest/raw writes.
        time.sleep(1)
        before=snapshot('active-get-before');execs=remote_execs('active-execs-before')
        browser('reopen');assert before==snapshot('active-get-after');assert execs==remote_execs('active-execs-after')
        reopened=get();assert reopened['items']==updated['items'] and reopened['history_migration_at']==updated['history_migration_at']
        save(out/'reopen-history.json',reopened)
        save(out/'active-read-proof.json',{'full_schema_rows_columns_blobs_equal':True,'remote_commands_equal':True,'polling_enabled':True,'note':'No tick crossed bounded read span. Other background rounds recorded separately.'})
        for sid,node,received,raw in sql('SELECT sample_id,node_id,received_at,raw FROM node_traffic_history ORDER BY sample_id'):
            (out/f'raw-{sid}.json').write_bytes(raw)
            observation=json.loads(raw)['data']['traffic'];assert observation['error'] is None and observation['value']['node_id']==node
        # Raw reception and F11 booking receive times are independent.
        # Match literal source rows, retaining both original receive times.
        # Trace every expected literal delta to its actual complete raw
        # reception, persisted event and exact HTTP projection.
        source_proof=[]
        db_events={str(r[0]):r for r in sql('SELECT event_id,node_id,client_id,uplink_delta,downlink_delta,source,source_updated_at,received_at FROM client_contribution_history')}
        raw_rows=sql('SELECT sample_id,node_id,received_at,raw FROM node_traffic_history ORDER BY sample_id')
        for e in expected:
            literal=f['later_client'] if e['stage']=='later_client' else f['nodes'][e['node_index']][e['stage']]
            event=next(i for i in updated['items'] if (i['node_id'],i['client_id'],i['source_updated_at'],i['uplink_delta'],i['downlink_delta'])==(node_ids[e['node_index']],e['client_id'],e['source_updated_at'],e['uplink_delta'],e['downlink_delta']))
            persisted=db_events[event['event_id']]
            assert list(persisted[1:6])==[event['node_id'],event['client_id'],int(event['uplink_delta']),int(event['downlink_delta']),event['source']]
            assert persisted[6]==helpers.utc_nanoseconds_text(event['source_updated_at']) and persisted[7]==helpers.utc_nanoseconds_text(event['received_at'])
            matching=[]
            for sid,node,at,raw in raw_rows:
                if node!=event['node_id']:continue
                traffic=json.loads(raw)['data']['traffic']['value']
                row=next((r for r in traffic['clients'] if r['scope_id']==event['client_id']),None)
                if row is None or row['updated_at']!=literal['updated_at']:continue
                assert traffic['source']==event['source']
                assert (row['uplink_total'],row['downlink_total'])==(int(literal['uplink_total']),int(literal['downlink_total']))
                matching.append({'sample_id':sid,'raw_received_at':at,'raw_sha256':hashlib.sha256(raw).hexdigest()})
            assert matching,(e,event)
            source_proof.append({'literal':e,'event':event,'raw':matching})
        save(out/'source-chain-proof.json',source_proof)
        save(out/'background-accounting.json',{'raw_receptions':raw_counts(),'F11_history_events':event_count(),'F12':'Real missing-policy or missing-current-identity eligibility failures after successful F11; history remains.','pure_read_windows':'fault and fresh Controller/browser separately compare complete database and remote commands with normal polling configured.'})
        save(out/'result.json',{'events_initial_upper':5,'events_reread_upper':6,'two_nodes':node_ids,'no_central_history_seed':True,'real_default_polling_SSH_CLI_Agent':True,'exact_three_views_every_loaded_prefix':True,'old_upper_excludes_new_event':True,'true_SQL_failure_explicit_recovery':True,'historical_id_without_directory_preserved':True,'same_DB_key_new_controller_browser':True,'limitations':'Declared Node CounterRepo lifetime fixture, not user network measurement. Central reception range is not Node occurrence period/current cycle/catchup/enforcement. No old writer/reset/Core matrix rerun.'})
        print('COMPLETED '+str(out/'result.json'),flush=True)
    finally:
        if browser_process is not None and browser_process.poll() is None:
            browser_process.terminate();browser_process.wait(timeout=15)
        if db.exists():
            with sqlite3.connect(db) as c:
                if c.execute("SELECT COUNT(*) FROM sqlite_master WHERE name='client_history_read_fault'").fetchone()[0]:c.execute('ALTER TABLE client_history_read_fault RENAME TO client_contribution_history')
        stop();save(out/'process-exits.json',processes)
        for i,pid in enumerate(sshds):command('kill -TERM '+str(pid),'stop-sshd-'+str(i),False)
        for i,pid in enumerate(agents):command('kill -TERM '+str(pid),'stop-agent-'+str(i),False)
        time.sleep(.5)
        after_vm=command(preserve,'vm-preserved-after');assert before_vm==after_vm,'old VM service/config/binary changed'
        live=[]
        for label,pids in [('agent',agents),('sshd',sshds)]:
            for i,pid in enumerate(pids):
                state=command('ps -o stat= -p '+str(pid),f'final-{label}-{i}',False).decode().strip()
                if state and not state.startswith('Z'):live.append({'label':label,'pid':pid,'state':state})
        assert not live,live
        command('tar -C '+shlex.quote(remote)+' --exclude=bin --exclude=init --exclude=evidence.tgz -czf '+shlex.quote(remote+'/evidence.tgz')+' .','archive-isolated-state',False)
        try:
            with ssh.open_sftp() as s:s.get(remote+'/evidence.tgz',str(out/'vm-isolated-evidence.tgz'))
        finally:
            if args.remote_tmpfs:command('umount '+shlex.quote(remote),'unmount-own-tmpfs')
            save(out/'resource-handover.json',{'remote_tmpfs_unmounted':args.remote_tmpfs,'remote':remote,'ssh_ports':ssh_ports,'http_port':port,'agents':agents,'sshds':sshds,'controllers':processes,'local_runtime_source':str(source),'old_services_binaries_config_equal':before_vm==after_vm,'own_processes_not_running':not live,'VM_control_returned':True,'retained_isolated_fixture':not args.remote_tmpfs,'local_VM_archive_retained':True})
            ssh.close()
            for log in logs:log.close()

if __name__ == '__main__':main()
