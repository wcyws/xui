#!/usr/bin/env python3
"""Normal Client B history proof with external input/out/new DB/key/ports.

Build: bash web/build-production.sh. Requires existing paramiko, Chrome and
playwright-core (--playwright-module). Adjacent example and PM preselected input
use the same schema. Two isolated VM InitNode/CounterRepo/Agent/real OpenSSH/CLI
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
type input struct {Client string `json:"client_id"`;Zero string `json:"zero_client_id"`;Later string `json:"later_client_id"`;Nodes []map[string]json.RawMessage `json:"nodes"`;ZeroRow row `json:"zero_client"`;LaterRow row `json:"later_client"`}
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
 set("client",f.Client,r);set("client",f.Zero,f.ZeroRow)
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
    f = json.loads(Path(args.input).read_text()); save(out/'input.json', f)
    assert len(f['nodes']) == 2 and f['limit'] == 1
    # Freeze expected deltas from input before running any product query.
    expected = []
    for index, node in enumerate(f['nodes']):
        old = {'uplink_total':'0', 'downlink_total':'0'}
        for stage in ['initial', 'advance', 'rollback_then_retry', 'late_after_reset']:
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
    save(out/'build-inputs.json', {'head':subprocess.check_output(['git','rev-parse','HEAD'],cwd=REPO,text=True).strip(),'binary_sha256':hashlib.sha256(binary.read_bytes()).hexdigest(),'input_sha256':hashlib.sha256(Path(args.input).read_bytes()).hexdigest(),'oracle_sha256':hashlib.sha256((out/'input-oracle.json').read_bytes()).hexdigest()})
    source = REPO/'.local/client-b-history'/('runtime-'+uuid.uuid4().hex[:12]); source.mkdir(parents=True)
    (source/'driver.go').write_text(DRIVER); (out/'driver.go').write_text(DRIVER)
    binaries = {}
    for name,target in [('driver',str(source/'driver.go')),('xnode','./cmd/xnode'),('xnode-agent','./cmd/xnode-agent')]:
        path = source/name
        with (out/('build-'+name+'.log')).open('wb') as log: subprocess.run(['go','build','-o',str(path),target],cwd=REPO,stdout=log,stderr=subprocess.STDOUT,check=True)
        binaries[name] = path; shutil.copy2(path,runtime/name)
    profile = json.loads(Path(args.profile).read_text())
    ssh = paramiko.SSHClient(); ssh.set_missing_host_key_policy(paramiko.AutoAddPolicy())
    ssh.connect(profile['host'],port=profile.get('ssh_port') or 22,username=profile['username'],password=profile['password'],timeout=15)
    remote = '/root/xui-client-b-history-'+uuid.uuid4().hex[:12]
    roots = [remote+'/node-'+str(i) for i in range(2)]
    port = args.port or f['http_port']; ssh_ports = args.ssh_ports or f['ssh_ports'];base = 'http://127.0.0.1:'+str(port)
    process = None; processes, logs, agents, sshds = [], [], [], []
    node_ids = []
    def command(text,label,check=True):
        _,stdout,stderr = ssh.exec_command(text,timeout=45)
        data,error = stdout.read(),stderr.read();code = stdout.channel.recv_exit_status()
        (out/(label+'.stdout')).write_bytes(data);(out/(label+'.stderr')).write_bytes(error)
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
    def browser(mode):
        cmd=['node',str(Path(__file__).with_suffix('.browser.mjs')),str(out),base,mode,str(Path(args.playwright_module).resolve()),args.chrome,str(db),sys.executable]
        with (out/('browser-'+mode+'.log')).open('wb') as log: subprocess.run(cmd,cwd=REPO,stdout=log,stderr=subprocess.STDOUT,check=True)
    def snapshot(label):
        s=logical_snapshot(db);save(out/(label+'.json'),s);return s
    def remote_execs(label):
        return [command('cat '+shlex.quote(r+'/ssh-execs.log'),label+'-'+str(i)) for i,r in enumerate(roots)]
    try:
        start('prepare')
        cred=http(base,'POST','/credentials',{'name':f['node_aliases'][0]+' SSH','type':'password','username':profile['username'],'secret':profile['password']})[0]['data']
        for alias in f['node_aliases']:
            node=http(base,'POST','/nodes',{'alias':alias,'host':'127.0.0.1','port':9,'credential':cred['id']})[0]['data'];node_ids.append(node['ID'])
        for id in [f['client_id'],f['later_client_id']]:
            created=http(base,'POST','/clients',{'id':id,'name':'History '+id,'email':id+'@example.invalid','vless_uuid':id,'hy2_auth':'fixture-'+id,'xray_user_stat_identity':id})[0]['data'];save(out/('client-created-'+id+'.json'),created)
        save(out/'created-identity.json',{'node_ids':node_ids,'client_ids':[f['client_id'],f['later_client_id']]});stop()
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
        # A full duplicate round still reaches real missing-policy F12.
        counts=raw_counts();wait_for(lambda:all(raw_counts().get(id,0)>counts.get(id,0) for id in node_ids),'duplicate two nodes')
        assert event_count()==2;snapshot('duplicate-db')
        for i in range(2):driver(i,'advance')
        wait_for(lambda:event_count()==4,'advance two nodes');snapshot('advance-db')
        # Older values cannot replace watermarks, provenance or add events.
        for i in range(2):driver(i,'initial')
        counts=raw_counts();wait_for(lambda:all(raw_counts().get(id,0)>counts.get(id,0) for id in node_ids),'older two nodes')
        assert event_count()==4;snapshot('older-db')
        for i in range(2):driver(i,'advance')
        # Real late INSERT abort; original F11 writes precede this trigger.
        before_ledger=sql('SELECT * FROM client_traffic_usage');before_watermarks=sql('SELECT * FROM client_contribution_watermarks ORDER BY node_id,client_id')
        before_events=sql('SELECT * FROM client_contribution_history ORDER BY event_id')
        sql("CREATE TRIGGER client_history_verification_abort BEFORE INSERT ON client_contribution_history WHEN NEW.node_id='"+node_ids[0]+"' BEGIN SELECT RAISE(ABORT,'client-history-after-usage-abort'); END")
        driver(0,'rollback_then_retry');counts=raw_counts();wait_for(lambda:raw_counts().get(node_ids[0],0)>counts.get(node_ids[0],0),'abort reception')
        assert sql('SELECT * FROM client_traffic_usage')==before_ledger
        assert sql('SELECT * FROM client_contribution_watermarks ORDER BY node_id,client_id')==before_watermarks
        assert sql('SELECT * FROM client_contribution_history ORDER BY event_id')==before_events
        save(out/'rollback-proof.json',{'usage':before_ledger,'watermarks':before_watermarks,'history':before_events,'aborted_reception_counts':raw_counts()})
        sql('DROP TRIGGER client_history_verification_abort')
        wait_for(lambda:event_count()==5,'retry exactly once')
        # Original explicit manual reset, real Task/admission, no policy:
        # central reset commits, F12 reports sync_failed, history survives.
        events_before_reset=sql('SELECT * FROM client_contribution_history ORDER BY event_id')
        task=http(base,'POST','/clients/'+f['client_id']+'/traffic/reset',expected=202)[0]['data'];save(out/'reset-accepted.json',task)
        task_id=task['id']
        wait_for(lambda:http(base,'GET','/tasks/'+task_id)[0]['data']['status'] in ['failed','succeeded'],'manual reset task')
        completed=http(base,'GET','/tasks/'+task_id)[0]['data'];save(out/'reset-task.json',completed)
        assert completed['payload']['reset_committed'] is True and completed['payload']['outcome']=='sync_failed'
        assert sql('SELECT cycle_uplink,cycle_downlink FROM client_traffic_usage WHERE client_id=?',(f['client_id'],))==[(0,0)]
        assert events_before_reset==sql('SELECT * FROM client_contribution_history ORDER BY event_id')
        driver(0,'late_after_reset');wait_for(lambda:event_count()==6,'late delta after reset')
        late=f['nodes'][0]['late_after_reset'];prior=f['nodes'][0]['rollback_then_retry']
        assert sql('SELECT cycle_uplink,cycle_downlink FROM client_traffic_usage WHERE client_id=?',(f['client_id'],))==[(int(late['uplink_total'])-int(prior['uplink_total']),int(late['downlink_total'])-int(prior['downlink_total']))]
        driver(1,'later_client');wait_for(lambda:event_count()==7,'new historical client')
        # Historical deletion is through the original identity API; it keeps
        # the committed old events. Reader does not replace the old 404 getter.
        deleted=http(base,'DELETE','/clients/'+f['client_id'])[0];save(out/'client-deleted.json',deleted)
        http(base,'GET','/clients/'+f['client_id']+'/traffic',expected=404)
        all_history=get();items=all_history['items'];assert len(items)==7
        def signature(e):return (e['node_id'],e['client_id'],e['uplink_delta'],e['downlink_delta'],e['source_updated_at'])
        want=Counter((node_ids[e['node_index']],e['client_id'],e['uplink_delta'],e['downlink_delta'],e['source_updated_at']) for e in expected)
        assert Counter(signature(e) for e in items)==want,(items,expected)
        assert all(e['source']=='persisted_node_counters' for e in items)
        assert not any(e['client_id']==f['zero_client_id'] for e in items)
        assert {e['node_id'] for e in items if e['client_id']==f['client_id']}==set(node_ids)
        save(out/'http-history.json',all_history)
        first_at=items[0]['received_at'];next_at=next(e['received_at'] for e in items if e['received_at']!=first_at)
        boundary=get(first_at,next_at);assert boundary['items']==[e for e in items if e['received_at']==first_at];save(out/'boundary.json',boundary)
        empty=get(f['empty_range']['from'],f['empty_range']['to']);assert empty['items']==[];save(out/'empty.json',empty)
        page=get(limit=1);seen=[]
        while True:
            seen+=page['items']
            if page['next_cursor'] is None:break
            page=get(cursor=page['next_cursor'],limit=1)
        assert seen==items
        for sid,node,received,raw in sql('SELECT sample_id,node_id,received_at,raw FROM node_traffic_history ORDER BY sample_id'):
            (out/f'raw-{sid}.json').write_bytes(raw)
            observation=json.loads(raw)['data']['traffic'];assert observation['error'] is None and observation['value']['node_id']==node
        save(out/'fixture.json',dict(f,node_ids=node_ids,expected=all_history))
        # First real integration checkpoint is observable before fault/reopen.
        # Actual background polling remains configured; compare complete DB
        # and command logs over this bounded GET/browser span separately.
        before_get=snapshot('active-get-before');execs=remote_execs('active-execs-before')
        browser('live')
        after_get=snapshot('active-get-after');assert before_get==after_get
        assert execs==remote_execs('active-execs-after')
        print('INTEGRATED '+str(out),flush=True)
        save(out/'active-read-proof.json',{'full_schema_rows_columns_blobs_equal':True,'remote_commands_equal':True,'polling_enabled':True,'note':'No tick crossed this GET/browser span. Other successful/failed background rounds retained in controller logs/raw.'})
        # Stop new receptions for persistence and deliberate SQL-fault checks;
        # this is isolated metadata only, never an old VM service mutation.
        for id in node_ids:http(base,'PATCH','/nodes/'+id,{'host':'127.0.0.1','ssh_port':9})
        stop();start('read-only-fault')
        save(out/'fault-before.json',logical_snapshot(db));browser('failure');save(out/'fault-after.json',logical_snapshot(db))
        assert get()['items']==items
        stop();start('same-db-key-reopen')
        time.sleep(1)
        reopen_before=snapshot('reopen-get-before');execs=remote_execs('reopen-execs-before')
        browser('reopen');assert reopen_before==snapshot('reopen-get-after');assert execs==remote_execs('reopen-execs-after')
        reopened=get();assert reopened['items']==items and reopened['history_migration_at']==all_history['history_migration_at']
        save(out/'reopen-history.json',reopened)
        diagnostics='\n'.join(p.read_text() for p in out.glob('controller-*.log'))
        assert 'client-history-after-usage-abort' in diagnostics and 'CONTROLLER_TRAFFIC_SYNC' in diagnostics
        save(out/'background-accounting.json',{'raw_receptions':raw_counts(),'F11_history_events':event_count(),'F12':'Real missing-policy eligibility failures after each successful F11 including duplicates; booked history persists. Aborted F11 has no committed result/F12.','GET':'Complete schema/all table rows/columns/BLOB and remote command logs unchanged over active production GET/browser span; other background rounds retained separately.'})
        save(out/'result.json',{'events':len(items),'two_nodes':node_ids,'no_central_history_seed':True,'real_default_polling_SSH_CLI_Agent':True,'exact_input_delta_source_time_HTTP_DOM':True,'duplicate_older_zero_no_history':True,'late_SQL_abort_full_rollback_retry_once':True,'manual_reset_history_kept_late_current_cycle':True,'historical_deleted_Client_visible_old_getter_404':True,'true_paging_retry_reread':True,'same_DB_key_new_controller_browser':True,'limitations':'Explicit Node CounterRepo lifetime fixtures, not measured user network traffic. No proof of Node occurrence-period bytes, exact commit/reset timestamp, unreported catchup or current enforcement. Due/same-time cursor exact counterexamples are public Go seam evidence; unchanged Core matrix reused.'})
        print('COMPLETED '+str(out/'result.json'),flush=True)
    finally:
        if db.exists():
            with sqlite3.connect(db) as c:
                c.execute('DROP TRIGGER IF EXISTS client_history_verification_abort')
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
            save(out/'resource-handover.json',{'remote_tmpfs_unmounted':args.remote_tmpfs,'remote':remote,'ssh_ports':ssh_ports,'old_services_binaries_config_equal':before_vm==after_vm,'own_processes_not_running':not live,'VM_control_returned':True,'retained_isolated_fixture':not args.remote_tmpfs,'local_VM_archive_retained':True})
            ssh.close()
            for log in logs:log.close()

if __name__ == '__main__':main()
