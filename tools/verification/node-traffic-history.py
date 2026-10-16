#!/usr/bin/env python3
"""Rerun the normal Node traffic-history chain with external literal inputs.

Prerequisites: bash web/build-production.sh; Python paramiko; Chrome;
playwright-core (pass --playwright-module or set PLAYWRIGHT_MODULE).
--input JSON follows node-traffic-history.example.json. --db must be new;
--key is persisted, created once if absent. --port overrides input.http_port.
Only new isolated VM state is fixture-prepared with real InitNode/CounterRepo.
No center history/latest seed, fake SSH/parser, Core/service replacement or
change to existing VM binaries/config/DB. The isolated Agent uses canonical
config in a private mount namespace, with real OpenSSH/CLI on a separate port.
Original default Controller polling writes the first two receptions; original
manual probes exercise repeats/zero/missing/error. Snapshot errors are real
Node SQLite faults, and removed before cleanup. All original logs are kept.
"""
import argparse
import base64
import datetime as dt
import hashlib
import json
import os
from pathlib import Path
import shlex
import shutil
import sqlite3
import subprocess
import sys
import time
import urllib.error
import urllib.parse
import urllib.request
import uuid
import paramiko

REPO = Path(__file__).resolve().parents[2]
DRIVER = r'''
package main
import("encoding/json";"errors";"os";"strconv";"fmt";"database/sql"
 "github.com/wcyws/xui/internal/node/install"
 core "github.com/wcyws/xui/internal/node/state/core"
 "github.com/wcyws/xui/internal/node/state/counters")
type point struct {Inbound string `json:"inbound_total"`;Outbound string `json:"outbound_total"`;Cycle string `json:"cycle_usage"`;At string `json:"updated_at"`}
type input struct {Samples []point `json:"samples"`;ClientUp string `json:"client_uplink"`;ClientDown string `json:"client_downlink"`}
func must(e error){if e!=nil{panic(e)}}
func integer(v string)int64{n,e:=strconv.ParseInt(v,10,64);must(e);return n}
func main(){mode,root,node,client:=os.Args[1],os.Args[2],os.Args[3],os.Args[4]
 if mode=="init"{r:=install.NewBootstrapper().InitNode(install.InitNodeConfig{NodeID:node,Root:root+"/init",StateDBPath:root+"/state.db",AgentBinary:root+"/bin/xnode-agent",DryRun:true});must(r.Err());return}
 db,e:=core.OpenStateDB(root+"/state.db");must(e);defer db.Close();repo:=counters.NewCounterRepo(db)
 scope:=counters.TrafficScope{Type:"node",ID:node}
 if mode=="missing"{_,e=db.Exec(`DELETE FROM traffic_counters WHERE scope_type='node' AND scope_id=?`,node);must(e);return}
 if mode=="error"{_,e=db.Exec(`ALTER TABLE traffic_counters RENAME TO held_traffic_counters`);must(e);return}
 if mode=="recover"{_,e=db.Exec(`ALTER TABLE held_traffic_counters RENAME TO traffic_counters`);must(e);return}
 var f input;b,e:=os.ReadFile(root+"/input.json");must(e);must(json.Unmarshal(b,&f));index,e:=strconv.Atoi(mode);must(e)
 p:=point{Inbound:"0",Outbound:"0",Cycle:"0",At:f.Samples[0].At};if index>=0{p=f.Samples[index]}
 set:=func(scope counters.TrafficScope,up,down,cycle int64,at string){old,e:=repo.Get(scope);if e!=nil&&!errors.Is(e,sql.ErrNoRows){must(e)}
 // Explicit Node-only fixtures through the original CounterRepo; not a producer,
 // meter, raw Xray measurement or center history writer.
 row,e:=repo.AddDelta(scope,counters.TrafficDelta{Uplink:up-old.UplinkTotal,Downlink:down-old.DownlinkTotal},cycle-old.CycleUsage,old.LastRawUplink,old.LastRawDownlink,old.XrayBootID);must(e)
 // Intentionally old row time, independent of actual reception time.
 _,e=db.Exec(`UPDATE traffic_counters SET updated_at=? WHERE scope_type=? AND scope_id=?`,at,scope.Type,scope.ID);must(e);fmt.Println(row.Scope.Type,row.Scope.ID,row.UplinkTotal,row.DownlinkTotal,row.CycleUsage,at)
 }
 set(scope,integer(p.Inbound),integer(p.Outbound),integer(p.Cycle),p.At)
 set(counters.TrafficScope{Type:"client",ID:client},integer(f.ClientUp),integer(f.ClientDown),integer(f.ClientUp)+integer(f.ClientDown),p.At)
}
'''

def save(path, value):
    Path(path).write_text(json.dumps(value, ensure_ascii=False, indent=2)+'\n')

def http(base, method, path, body=None, expected=200):
    payload = None if body is None else json.dumps(body).encode()
    req = urllib.request.Request(base+'/api/v1'+path, data=payload, method=method, headers={'Content-Type':'application/json'})
    try:
        response = urllib.request.urlopen(req, timeout=20)
    except urllib.error.HTTPError as error:
        response = error
    with response:
        raw = response.read()
        assert response.status == expected, (method, path, response.status, raw.decode())
        value = json.loads(raw)
        if expected == 200 or expected == 202:
            assert value['ok'], (method,path,value)
        else:
            assert not value['ok'] and 'data' not in value
        return value, dict(response.headers)


def utc_nanoseconds_text(value):
    seconds, _, fraction = value[:-1].partition('.')
    assert value.endswith('Z') and len(fraction) <= 9
    return seconds + '.' + fraction.ljust(9, '0') + 'Z'


def logical_snapshot(db):
    with sqlite3.connect(db) as c:
        names = [x[0] for x in c.execute("SELECT name FROM sqlite_master WHERE type='table' ORDER BY name")]
        tables = {}
        for name in names:
            columns = [r[1] for r in c.execute('PRAGMA table_info("'+name+'")')]
            rows = [[{'blob_hex':v.hex()} if isinstance(v,bytes) else v for v in row] for row in c.execute('SELECT * FROM "'+name+'"')]
            tables[name] = {'columns':columns, 'rows':sorted(rows,key=lambda r:json.dumps(r,sort_keys=True))}
        return {'schema':c.execute('SELECT type,name,tbl_name,sql FROM sqlite_master ORDER BY type,name').fetchall(),'tables':tables}


def main():
    parser=argparse.ArgumentParser(description=__doc__)
    for name in ['input','out','db','key']: parser.add_argument('--'+name,required=True)
    parser.add_argument('--binary',default=str(REPO/'web/xpanel-controller'))
    parser.add_argument('--profile',default='/work/xui/.local/user-resources/node-test-vm-20261012.json')
    parser.add_argument('--port',type=int)
    parser.add_argument('--ssh-port',type=int,help='unused separate VM OpenSSH port; otherwise reserve one')
    parser.add_argument('--playwright-module',default=os.environ.get('PLAYWRIGHT_MODULE'))
    parser.add_argument('--chrome',default='/opt/google/chrome/chrome')
    args=parser.parse_args()
    if not args.playwright_module: parser.error('--playwright-module or PLAYWRIGHT_MODULE is required')
    os.umask(0o077)
    out=Path(args.out).resolve();out.mkdir(parents=True,exist_ok=False)
    db,key=Path(args.db).resolve(),Path(args.key).resolve()
    assert not db.exists(), 'use a new DB path'
    db.parent.mkdir(parents=True,exist_ok=True);key.parent.mkdir(parents=True,exist_ok=True)
    if not key.exists(): key.write_bytes(base64.b64encode(os.urandom(32))+b'\n')
    assert key.stat().st_mode & 0o077 == 0 and Path(args.profile).stat().st_mode & 0o077 == 0
    f=json.loads(Path(args.input).read_text());save(out/'input.json',f)
    for artifact in [Path(__file__),Path(__file__).with_suffix('.browser.mjs')]:shutil.copy2(artifact,out/artifact.name)
    (out/'runtime').mkdir()
    shutil.copy2(args.binary,out/'runtime/xpanel-controller')
    save(out/'build-inputs.json',{'head':subprocess.check_output(['git','rev-parse','HEAD'],cwd=REPO,text=True).strip(),'controller_sha256':hashlib.sha256(Path(args.binary).read_bytes()).hexdigest(),'python':sys.executable})
    assert len(f['samples'])==2
    for sample in f['samples']:
        for lane in ['inbound_total','outbound_total','cycle_usage']: assert isinstance(sample[lane],str) and 0<=int(sample[lane])<=9223372036854775807
        assert sample['updated_at'].endswith('Z')
    assert int(f['samples'][1]['cycle_usage'])<int(f['samples'][0]['cycle_usage'])
    profile=json.loads(Path(args.profile).read_text())
    remote='/root/xui-node-traffic-history-'+uuid.uuid4().hex[:12]
    source=REPO/'.local/node-traffic-history'/('runtime-'+uuid.uuid4().hex[:12]);source.mkdir(parents=True)
    (source/'driver.go').write_text(DRIVER)
    binaries={}
    for name,target in [('driver',str(source/'driver.go')),('xnode','./cmd/xnode'),('xnode-agent','./cmd/xnode-agent')]:
        binary=source/name
        with (out/('build-'+name+'.log')).open('wb') as log: subprocess.run(['go','build','-o',str(binary),target],cwd=REPO,stdout=log,stderr=subprocess.STDOUT,check=True)
        binaries[name]=binary
        shutil.copy2(binary,out/'runtime'/name)
    save(out/'runtime-source.json',{'source':str(source),'remote':remote,'sha256':{k:hashlib.sha256(v.read_bytes()).hexdigest() for k,v in binaries.items()}})
    (out/'driver.go').write_text(DRIVER)
    ssh=paramiko.SSHClient();ssh.set_missing_host_key_policy(paramiko.AutoAddPolicy());ssh.connect(profile['host'],port=profile.get('ssh_port') or 22,username=profile['username'],password=profile['password'],timeout=15)
    agent_pid=sshd_pid=None;process=None;logs=[];fault=False;remote_created=False
    def command(text,label,check=True):
        _,stdout,stderr=ssh.exec_command(text,timeout=45)
        data,error=stdout.read(),stderr.read();code=stdout.channel.recv_exit_status()
        (out/(label+'.stdout')).write_bytes(data);(out/(label+'.stderr')).write_bytes(error)
        if check and code: raise RuntimeError(f'{label}: remote exit {code}, inspect saved logs')
        return data
    def upload(path,data,mode=0o600):
        with ssh.open_sftp() as s:
            with s.open(path,'wb') as file: file.write(data)
            s.chmod(path,mode)
    def driver(mode,label):return command(' '.join(map(shlex.quote,[remote+'/bin/driver',str(mode),remote,node_id,client_id])),label)
    preserve="systemctl is-active xnode-agent xray; sha256sum /usr/local/bin/xnode /usr/local/bin/xnode-agent /etc/xui/agent/config.json; systemctl show -p MainPID xnode-agent xray"
    before=command(preserve,'vm-preserved-before')
    port=args.port or f['http_port'];base='http://127.0.0.1:'+str(port)
    env={k:v for k,v in os.environ.items() if not k.startswith('XUI_CONTROLLER_')}
    env.update(XUI_CONTROLLER_DB_PATH=str(db),XUI_CONTROLLER_SECRET_KEY_FILE=str(key),XUI_CONTROLLER_HTTP_ENABLED='true',XUI_CONTROLLER_HTTPS_ENABLED='false',XUI_CONTROLLER_HTTP_BIND_ADDRESS='127.0.0.1',XUI_CONTROLLER_HTTP_PORT=str(port))
    def start(label):
        nonlocal process
        log=(out/('controller-'+label+'.log')).open('wb');logs.append(log)
        process=subprocess.Popen([str(Path(args.binary).resolve())],cwd=REPO,env=env,stdout=log,stderr=subprocess.STDOUT)
        deadline=time.monotonic()+25
        while time.monotonic()<deadline:
            if process.poll() is not None:raise RuntimeError('Controller exited; inspect original log')
            try:http(base,'GET','/nodes');return
            except (OSError,AssertionError):time.sleep(.2)
        raise RuntimeError('Controller startup deadline')
    def stop():
        nonlocal process
        if process is None:return
        process.terminate()
        try:process.wait(timeout=25)
        except subprocess.TimeoutExpired:process.kill();process.wait();raise RuntimeError('Controller failed bounded shutdown')
        code=process.returncode;process=None
        assert code==0,('Controller shutdown',code)
    def rows():
        with sqlite3.connect(db) as c:return c.execute('SELECT sample_id,received_at,raw FROM node_traffic_history WHERE node_id=? ORDER BY received_at,sample_id',(node_id,)).fetchall()
    def until_count(count,timeout=45):
        deadline=time.monotonic()+timeout
        while time.monotonic()<deadline:
            r=rows()
            if len(r)>=count:return r
            time.sleep(.3)
        raise RuntimeError('normal poller did not append required receptions')
    def probe(label):
        old=len(rows());task,_=http(base,'POST','/nodes/'+node_id+'/probe',expected=202)
        save(out/(label+'-accepted.json'),task)
        until_count(old+1,20)
        deadline=time.monotonic()+20
        while time.monotonic()<deadline:
            value,_=http(base,'GET','/tasks/'+task['data']['id'])
            if value['data']['status'] not in ['queued','running']:save(out/(label+'-task.json'),value);return
            time.sleep(.2)
        raise RuntimeError('manual original probe task did not settle')
    def history(frm,to,limit=500,cursor=None,expected=200):
        q={'from':frm,'to':to,'limit':str(limit)}
        if cursor is not None:q['cursor']=cursor
        value,headers=http(base,'GET','/nodes/'+node_id+'/traffic-history?'+urllib.parse.urlencode(q),expected=expected)
        assert headers.get('Cache-Control')=='no-store'
        return value
    def browser(mode):
        cmd=['node',str(Path(__file__).with_suffix('.browser.mjs')),str(out),base,mode,str(Path(args.playwright_module).resolve()),args.chrome,str(db),sys.executable]
        with (out/('browser-'+mode+'.log')).open('wb') as log:subprocess.run(cmd,cwd=REPO,stdout=log,stderr=subprocess.STDOUT,check=True)
    try:
        start('prepare')
        cred,_=http(base,'POST','/credentials',{'name':f['alias']+' SSH','type':'password','username':profile['username'],'secret':profile['password']})
        node,_=http(base,'POST','/nodes',{'alias':f['alias'],'host':'127.0.0.1','port':9,'credential':cred['data']['id']});node_id=node['data']['ID']
        empty,_=http(base,'POST','/nodes',{'alias':f['uncollected_alias'],'host':'127.0.0.1','port':9,'credential':cred['data']['id']})
        client_id='history-client-'+uuid.uuid4().hex[:10]
        client,_=http(base,'POST','/clients',{'id':client_id,'name':f['alias']+' contribution','email':client_id+'@example.test','vless_uuid':str(uuid.uuid4()),'hy2_auth':uuid.uuid4().hex,'xray_user_stat_identity':client_id})
        save(out/'created-identity.json',{'node':node['data'],'client':client['data'],'uncollected_node':empty['data']})
        policy,_=http(base,'PATCH','/nodes/'+node_id+'/traffic-policy',{'quota_bytes':int(f['quota_bytes']),'node_usage_mode':f['node_usage_mode']});assert policy['data']['saved'];save(out/'center-current-policy-save.json',policy)
        stop()
        command('mkdir -p '+shlex.quote(remote+'/bin')+' '+shlex.quote(remote+'/agent'),'remote-directories');remote_created=True
        with ssh.open_sftp() as s:
            for name,path in binaries.items():s.put(str(path),remote+'/bin/'+name);s.chmod(remote+'/bin/'+name,0o755)
        upload(remote+'/input.json',json.dumps(f).encode())
        driver('init','original-init-node');driver(0,'counter-fixture-first')
        config={'traffic_interval':'5s','state_db_path':remote+'/state.db','ipc_socket_path':remote+'/agent.sock','core':{'type':'xray','api_address':'127.0.0.1:10085'}}
        upload(remote+'/agent/config.json',json.dumps(config).encode())
        upload(remote+'/start-agent',('#!/bin/sh\nmount --bind '+shlex.quote(remote+'/agent')+' /etc/xui/agent\nexec '+shlex.quote(remote+'/bin/xnode-agent')+'\n').encode(),0o755)
        command('nohup setsid unshare --mount --propagation private '+shlex.quote(remote+'/start-agent')+' >'+shlex.quote(remote+'/agent.log')+' 2>&1 </dev/null & echo $! >'+shlex.quote(remote+'/agent.pid'),'start-isolated-agent')
        agent_pid=int(command('cat '+shlex.quote(remote+'/agent.pid'),'agent-pid').strip())
        for i in range(50):
            ready=command('test -S '+shlex.quote(remote+'/agent.sock')+' && echo ready','agent-ready',False)
            if ready.strip()==b'ready':break
            time.sleep(.2)
        else:raise RuntimeError('isolated Agent socket unavailable')
        ssh_port=args.ssh_port or int(command("python3 -c 'import socket;s=socket.socket();s.bind((\"0.0.0.0\",0));print(s.getsockname()[1])'",'ssh-port').strip())
        wrapper='#!/bin/sh\nprintf "%s\\n" "$SSH_ORIGINAL_COMMAND" >> '+shlex.quote(remote+'/ssh-execs.log')+'\nif [ "$SSH_ORIGINAL_COMMAND" != "xnode snapshot --json" ]; then exit 64; fi\nexec nsenter -t '+str(agent_pid)+' -m -- '+shlex.quote(remote+'/bin/xnode')+' snapshot --json\n'
        upload(remote+'/ssh-command',wrapper.encode(),0o755)
        ssh_config=f'Port {ssh_port}\nListenAddress 0.0.0.0\nHostKey /etc/ssh/ssh_host_ed25519_key\nPidFile {remote}/sshd.pid\nPasswordAuthentication yes\nPermitRootLogin yes\nUsePAM no\nAllowUsers {profile["username"]}\nForceCommand {remote}/ssh-command\nLogLevel VERBOSE\n'
        upload(remote+'/sshd_config',ssh_config.encode())
        command('nohup /usr/sbin/sshd -D -f '+shlex.quote(remote+'/sshd_config')+' -E '+shlex.quote(remote+'/sshd.log')+' >'+shlex.quote(remote+'/sshd-start.log')+' 2>&1 </dev/null & echo $! >'+shlex.quote(remote+'/sshd-process.pid'),'start-isolated-sshd')
        sshd_pid=int(command('cat '+shlex.quote(remote+'/sshd-process.pid'),'sshd-pid').strip())
        # All center identity creation uses the normal API. Enable only this new target.
        start('connect');http(base,'PATCH','/nodes/'+node_id,{'host':profile['host'],'ssh_port':ssh_port});stop()
        start('default-polling')
        first=until_count(1)[0];first_value=json.loads(first[2])['data']['traffic']['value']['node']
        for lane in ['inbound_total','outbound_total','cycle_usage']:assert str(first_value[lane])==f['samples'][0][lane]
        assert first_value['updated_at']==f['samples'][0]['updated_at']
        save(out/'first-reception.json',{'sample_id':first[0],'received_at':first[1],'node':first_value})
        driver(1,'counter-fixture-second')
        second=until_count(2,45)[-1];second_value=json.loads(second[2])['data']['traffic']['value']['node']
        for lane in ['inbound_total','outbound_total','cycle_usage']:assert str(second_value[lane])==f['samples'][1][lane]
        assert second_value['updated_at']==f['samples'][1]['updated_at']
        before_ledger=http(base,'GET','/clients/'+client_id+'/traffic')[0];save(out/'ledger-before-repeat.json',before_ledger)
        probe('repeat-original-second');assert http(base,'GET','/clients/'+client_id+'/traffic')[0]['data']==before_ledger['data']
        repeat=rows()[-1];assert json.loads(repeat[2])['data']['traffic']['value']['node']==second_value
        driver(-1,'counter-fixture-zero');probe('zero')
        driver('missing','counter-fixture-missing');probe('node-missing')
        driver('error','real-node-counter-read-fault');fault=True
        probe('traffic-error');driver('recover','remove-node-counter-read-fault');fault=False
        all_rows=rows();assert len(all_rows)>=6
        # Disconnect only the new center target. Existing VM services are untouched.
        http(base,'PATCH','/nodes/'+node_id,{'host':'127.0.0.1','ssh_port':9});stop()
        # Default polling now fails before parse; it must not invent another point.
        start('disconnected-pure-read');assert rows()==all_rows
        frm=all_rows[0][1];to=(dt.datetime.now(dt.timezone.utc)+dt.timedelta(minutes=2)).isoformat().replace('+00:00','Z')
        full=history(frm,to);save(out/'history-all.json',full)
        assert len(full['data']['items'])==len(all_rows)
        states=[i['state'] for i in full['data']['items']];assert 'node_missing' in states and 'traffic_error' in states
        assert any(i['node'] and all(i['node'][k]=='0' for k in ['inbound_total','outbound_total','cycle_usage']) for i in full['data']['items'])
        # Every item matches original SQLite raw from the real writer.
        for (sid,received,raw),item in zip(all_rows,full['data']['items']):
            assert item['sample_id']==str(sid)
            assert utc_nanoseconds_text(item['received_at']) == utc_nanoseconds_text(received)
            traffic=json.loads(raw)['data']['traffic']
            if traffic['error'] is None and traffic['value']['node'] is not None:
                for lane in ['inbound_total','outbound_total','cycle_usage']:assert item['node'][lane]==str(traffic['value']['node'][lane])
                assert item['node']['updated_at']==traffic['value']['node']['updated_at']
            (out/('sample-'+str(sid)+'.json')).write_bytes(raw)
        left=history(frm,second[1]);right=history(second[1],to)
        assert [i['sample_id'] for i in left['data']['items']]==[str(first[0])]
        assert first[0] not in [int(i['sample_id']) for i in right['data']['items']]
        assert str(second[0])==right['data']['items'][0]['sample_id']
        save(out/'range-left.json',left);save(out/'range-right.json',right)
        first_page=history(frm,to,1);cursor=first_page['data']['next_cursor'];assert cursor
        again=history(frm,to,1,cursor);assert again['data']['items'][0]['sample_id']==str(all_rows[1][0])
        fixture=dict(f,node_id=node_id,uncollected_id=empty['data']['ID'],from_=frm,to=to,expected_items=full['data']['items'],python=sys.executable)
        fixture['from']=fixture.pop('from_');save(out/'fixture.json',fixture)
        time.sleep(1) # allow this process's immediate disconnected poll to settle
        baseline=logical_snapshot(db);save(out/'get-before.json',baseline)
        execs_before=command('cat '+shlex.quote(remote+'/ssh-execs.log'),'ssh-execs-before-get')
        browser('live')
        history(frm,to);http(base,'GET','/nodes/'+node_id+'/traffic-policy')
        after=logical_snapshot(db);save(out/'get-after.json',after);assert baseline==after
        assert execs_before==command('cat '+shlex.quote(remote+'/ssh-execs.log'),'ssh-execs-after-get')
        # Real SQLite range-read fault, removed by the same browser's explicit recovery.
        with sqlite3.connect(db) as c:c.execute('ALTER TABLE node_traffic_history RENAME TO history_read_fault')
        try:browser('failure')
        finally:
            with sqlite3.connect(db) as c:
                if c.execute("SELECT count(*) FROM sqlite_master WHERE name='history_read_fault'").fetchone()[0]:c.execute('ALTER TABLE history_read_fault RENAME TO node_traffic_history')
        stop();start('same-db-key-reopen');browser('reopen')
        reopened=history(frm,to);assert reopened['data']['items']==full['data']['items'];save(out/'reopened-history.json',reopened)
        assert rows()==all_rows
        result={'node_id':node_id,'remote':remote,'samples':len(all_rows),'default_polling_first_two':True,'manual_shared_poller':['repeat','zero','missing','traffic_error'],'no_repeat_ledger_contribution':True,'normal_embedded_SPA':True,'pure_GET_full_database_unchanged':True,'pure_GET_remote_execs_unchanged':True,'same_DB_key_reopen':True,'source':'real isolated VM CounterRepo/Agent/CLI/OpenSSH → original shared polling → same DB → REST/Statistics','limitations':'CounterRepo values and intentionally old row times are declared Node-only fixtures; they do not prove Core metering or ready. No existing VM service/config/binary is replaced. Manual probes produce their real Tasks; GET produces none.'}
        save(out/'result.json',result)
        print('Production evidence:',out,flush=True)
    finally:
        stop()
        if fault:
            driver('recover','cleanup-node-counter-read-fault')
        if sshd_pid:command('kill -TERM '+str(sshd_pid),'stop-isolated-sshd',False)
        if agent_pid:command('kill -TERM '+str(agent_pid),'stop-isolated-agent',False)
        time.sleep(.5)
        after=command(preserve,'vm-preserved-after');assert before==after,'existing VM binary/config/service PID changed'
        live=[]
        for label,pid in [('agent',agent_pid),('sshd',sshd_pid)]:
            if pid:
                state=command('ps -o stat= -p '+str(pid),'final-'+label+'-state',False).decode().strip()
                if state and not state.startswith('Z'):live.append({'role':label,'pid':pid,'state':state})
        assert not live,('isolated processes still running',live)
        if remote_created:
            command('tar -C '+shlex.quote(remote)+' --exclude=bin --exclude=init --exclude=evidence.tgz -czf '+shlex.quote(remote+'/evidence.tgz')+' .','archive-isolated-state')
            with ssh.open_sftp() as s:s.get(remote+'/evidence.tgz',str(out/'vm-isolated-evidence.tgz'))
        save(out/'resource-handover.json',{'remote':remote,'remote_created':remote_created,'isolated_agent_pid':agent_pid,'isolated_sshd_pid':sshd_pid,'isolated_processes_not_running':not live,'existing_services_binaries_config_equal':before==after,'retained_remote_state':remote_created,'VM_test_write_control_returned':True})
        ssh.close()
        for log in logs:log.close()

if __name__=='__main__':main()
