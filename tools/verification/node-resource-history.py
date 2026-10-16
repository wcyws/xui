#!/usr/bin/env python3
"""Normal embedded Statistics/resource-history proof using the existing VM read-only.

Build with bash web/build-production.sh. Requires paramiko, Chrome and an existing
playwright-core module. --input follows the adjacent example; use distinct new
out/DB/key paths for every independent run. Only central inventory is fixture
prepared with the VM's real identity; credential/uncollected Node use real HTTP.
No history/latest seed, VM service/config/DB/binary change, probe or manual poll.
Two or more receptions come from the existing default 30s production scheduler.
Exact raw/DB/HTTP/DOM evidence and failed-run originals are retained in --out.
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
import paramiko

sys.dont_write_bytecode=True
REPO=Path(__file__).resolve().parents[2]

def helper(name):
    spec=importlib.util.spec_from_file_location(name,Path(__file__).with_name(name+'.py'))
    module=importlib.util.module_from_spec(spec);spec.loader.exec_module(module);return module

history=helper('node-traffic-history')
resources=helper('dashboard-node-resources')
save=history.save
http=history.http
logical_snapshot=history.logical_snapshot

# A bounded read-only /proc observer, independent of the Controller. It records
# any xnode CLI process seen every 10ms. This is sampled observation, not auditing
# all kernel execs; source/composition and full DB comparisons complement it.
OBSERVER='''import glob,json,os,select,sys,time
seen={}; samples=0
print("ready",flush=True)
while not select.select([sys.stdin],[],[],0)[0]:
 for p in glob.glob('/proc/[0-9]*/cmdline'):
  try:
   b=open(p,'rb').read().split(b'\\0');exe=os.path.basename(b[0].decode())
   if exe=='xnode':seen[p.split('/')[2]]=[s.decode(errors='replace') for s in b if s]
  except (OSError,IndexError):pass
 samples+=1;time.sleep(.01)
print(json.dumps({'interval_ms':10,'samples':samples,'xnode_processes':seen}),flush=True)
'''

def main():
    parser=argparse.ArgumentParser(description=__doc__)
    for name in ['input','out','db','key','profile','binary','playwright-module']:parser.add_argument('--'+name,required=True)
    parser.add_argument('--chrome',default='/opt/google/chrome/chrome')
    args=parser.parse_args();os.umask(0o077)
    out=Path(args.out).resolve();out.mkdir(parents=True,exist_ok=False)
    db,key=Path(args.db).resolve(),Path(args.key).resolve()
    assert not db.exists(),'requires a new DB'
    db.parent.mkdir(parents=True,exist_ok=True);key.parent.mkdir(parents=True,exist_ok=True)
    if not key.exists():key.write_bytes(base64.b64encode(os.urandom(32))+b'\n')
    assert key.stat().st_mode & 0o077==0 and Path(args.profile).stat().st_mode & 0o077==0
    f=json.loads(Path(args.input).read_text());save(out/'input.json',f)
    assert f['limit']==1 and f['minimum_samples']>=2
    for p in [Path(__file__),Path(__file__).with_suffix('.browser.mjs')]:shutil.copy2(p,out/p.name)
    runtime=out/'runtime';runtime.mkdir();shutil.copy2(args.binary,runtime/'xpanel-controller')
    binary=runtime/'xpanel-controller'
    save(out/'build-inputs.json',{'head':subprocess.check_output(['git','rev-parse','HEAD'],cwd=REPO,text=True).strip(),'binary_sha256':hashlib.sha256(binary.read_bytes()).hexdigest(),'python':sys.executable})
    profile=json.loads(Path(args.profile).read_text())
    ssh=paramiko.SSHClient();ssh.set_missing_host_key_policy(paramiko.AutoAddPolicy());ssh.connect(profile['host'],port=profile.get('ssh_port') or 22,username=profile['username'],password=profile['password'],timeout=15)
    def remote(command,label):
        _,stdout,stderr=ssh.exec_command(command,timeout=40)
        data,error=stdout.read(),stderr.read();code=stdout.channel.recv_exit_status()
        (out/(label+'.stdout')).write_bytes(data);(out/(label+'.stderr')).write_bytes(error)
        if code:raise RuntimeError(f'{label}: exit {code}; see original files')
        return data
    preserve='systemctl is-active xnode-agent xray && sha256sum /usr/local/bin/xnode /usr/local/bin/xnode-agent /etc/xui/agent/config.json && systemctl show -p MainPID xnode-agent xray'
    before=remote(preserve,'vm-preserved-before')
    raw=remote('xnode snapshot --json','vm-identify-snapshot');source=json.loads(raw)['data'];node_id=source['traffic']['value']['node_id']
    assert node_id and source['system']['error'] is None and source['xray']['error'] is None
    base='http://127.0.0.1:'+str(f['http_port']);process=None;logs=[];processes=[];observer=None
    env={k:v for k,v in os.environ.items() if not k.startswith('XUI_CONTROLLER_')}
    env.update(XUI_CONTROLLER_DB_PATH=str(db),XUI_CONTROLLER_SECRET_KEY_FILE=str(key),XUI_CONTROLLER_HTTP_ENABLED='true',XUI_CONTROLLER_HTTPS_ENABLED='false',XUI_CONTROLLER_HTTP_BIND_ADDRESS='127.0.0.1',XUI_CONTROLLER_HTTP_PORT=str(f['http_port']))
    def start(label):
        nonlocal process
        log=(out/('controller-'+label+'.log')).open('wb');logs.append(log)
        process=subprocess.Popen([str(binary)],cwd=REPO,env=env,stdout=log,stderr=subprocess.STDOUT);processes.append({'label':label,'pid':process.pid})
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
        processes[-1]['exit_code']=process.returncode;process=None
        assert processes[-1]['exit_code']==0,processes[-1]
    def rows():
        with sqlite3.connect(db) as c:return c.execute('SELECT sample_id,received_at,raw FROM node_traffic_history WHERE node_id=? ORDER BY received_at,sample_id',(node_id,)).fetchall()
    def get(resource,frm=None,to=None,cursor=None,limit=500):
        q={'resource':resource,'from':frm or f['from'],'to':to or f['to'],'limit':str(limit)}
        if cursor is not None:q['cursor']=cursor
        body,headers=http(base,'GET','/nodes/'+node_id+'/resource-history?'+urllib.parse.urlencode(q));assert headers['Cache-Control']=='no-store';return body
    def browser(mode):
        command=['node',str(Path(__file__).with_suffix('.browser.mjs')),str(out),base,mode,str(Path(args.playwright_module).resolve()),args.chrome,str(db),sys.executable]
        with (out/('browser-'+mode+'.log')).open('wb') as log:subprocess.run(command,stdout=log,stderr=subprocess.STDOUT,check=True)
    try:
        start('prepare')
        credential=http(base,'POST','/credentials',{'name':f['alias']+' SSH','type':'password','username':profile['username'],'secret':profile['password']})[0]['data']
        empty=http(base,'POST','/nodes',{'alias':f['uncollected_alias'],'host':f['unreachable_host'],'port':f['unreachable_port'],'credential':credential['id']})[0]['data'];stop()
        with sqlite3.connect(db) as c:
            now=dt.datetime.now(dt.timezone.utc).isoformat().replace('+00:00','Z');c.execute('PRAGMA foreign_keys=ON')
            c.execute('INSERT INTO nodes(id,alias,host,ssh_port,credential_id,created_at,updated_at) VALUES(?,?,?,?,?,?,?)',(node_id,f['alias'],profile['host'],profile.get('ssh_port') or 22,credential['id'],now,now))
        start('default-polling')
        deadline=time.monotonic()+f['minimum_samples']*35+30
        while time.monotonic()<deadline:
            if len(rows())>=f['minimum_samples']:break
            time.sleep(.5)
        else:raise RuntimeError('normal default polling did not persist enough points')
        # Freeze only this new center's target; do not touch VM or old services.
        http(base,'PATCH','/nodes/'+node_id,{'host':f['unreachable_host'],'ssh_port':f['unreachable_port']})
        saved_rows=rows();assert len(saved_rows)>=f['minimum_samples']
        expected={name:get(name)['data'] for name in ['system','xray']};checks=[]
        assert len(expected['system']['items'])==len(saved_rows)
        for index,(sample,received,raw) in enumerate(saved_rows):
            (out/f'sample-{sample}-raw.json').write_bytes(raw)
            pair={name:expected[name]['items'][index]['section'] for name in ['system','xray']}
            checks.extend([dict(sample_id=str(sample),**x) for x in resources.verify_saved_source(raw,pair)])
            for name in pair:
                item=expected[name]['items'][index];assert item['sample_id']==str(sample) and history.utc_nanoseconds_text(item['received_at'])==received
        save(out/'raw-db-http-checks.json',checks)
        save(out/'stored-rows.json',[{'sample_id':str(i),'received_at':at,'raw_sha256':hashlib.sha256(raw).hexdigest()} for i,at,raw in saved_rows])
        for name in expected:save(out/f'http-{name}.json',expected[name])
        first,second=[history.utc_nanoseconds_text(expected['system']['items'][i]['received_at']) for i in [0,1]]
        boundary={name:get(name,first,second)['data'] for name in expected}
        assert all([i['sample_id'] for i in p['items']]==[str(saved_rows[0][0])] for p in boundary.values());save(out/'boundary-http.json',boundary)
        for name in expected:assert get(name,'2000-01-01T00:00:00Z','2000-01-02T00:00:00Z')['data']['items']==[]
        fixture=dict(f,node_id=node_id,uncollected_id=empty['ID'],expected=expected)
        save(out/'fixture.json',fixture)
        browser('live')
        # First real new backend + normal embedded SPA integration is now persisted.
        save(out/'integration-checkpoint.json',{'source':'existing VM → SSH/CLI/Agent → default30s → newDB full raw → resource GET → normal Statistics','points':len(saved_rows),'node_id':node_id,'raw_checks':len(checks),'binary_sha256':hashlib.sha256(binary.read_bytes()).hexdigest()})
        print('INTEGRATED '+str(out/'integration-checkpoint.json'),flush=True)
        stop();start('reopened')
        # Allow the original initial unreachable management attempt to settle.
        time.sleep(1)
        stdin,stdout,stderr=ssh.exec_command('python3 -u -c '+shlex.quote(OBSERVER),timeout=180);observer=(stdin,stdout,stderr)
        assert stdout.readline().strip()=='ready'
        before_db=logical_snapshot(db);save(out/'get-database-before.json',before_db)
        for name in expected:
            again=get(name)['data'];assert again['items']==expected[name]['items'] and again['read_at']!=expected[name]['read_at'];save(out/f'reopened-{name}.json',again)
        browser('reopen')
        after_db=logical_snapshot(db);save(out/'get-database-after.json',after_db);assert before_db==after_db,'pure GET logical database changed'
        stdin.channel.shutdown_write();observed=stdout.read();error=stderr.read();code=stdout.channel.recv_exit_status();observer=None
        (out/'remote-process-observer.stdout').write_bytes(observed);(out/'remote-process-observer.stderr').write_bytes(error)
        assert code==0;observed=json.loads(observed);assert observed['samples']>0 and not observed['xnode_processes']
        # One actual SQL failure on continuation, with the first page retained.
        browser('failure')
        assert rows()==saved_rows
        stop()
        assert remote(preserve,'vm-preserved-after')==before,'VM services/binary/config/PIDs changed'
        save(out/'result.json',{'points':len(saved_rows),'raw_db_http_fields':len(checks),'default_polling':True,'central_history_seeded':False,'boundary':'[first received_at, second received_at) contains only first','same_db_key_new_controller_browser':True,'get_full_schema_rows_blobs_unchanged':True,'remote_xnode_observer':observed,'processes':processes,'vm_control_returned':True,'vm_mutated':False,'limitations':'Inventory identity fixture only, not onboarding. Existing VM system metrics are dynamic and checked against each actual raw. Synthetic uint64/unknown/zero/empty/section/target cases are separate tests. /proc observer samples every10ms and is not an exhaustive exec audit; read-only code/composition and database snapshots provide the other evidence. Background polling attempts unreachable new metadata; GET does not trigger it.'})
        print('COMPLETED '+str(out/'result.json'),flush=True)
    finally:
        if observer is not None:
            observer[0].channel.shutdown_write();observer[1].read();observer[2].read();observer[1].channel.recv_exit_status()
        with sqlite3.connect(db) as c:
            if c.execute("SELECT count(*) FROM sqlite_master WHERE name='resource_history_read_fault'").fetchone()[0]:c.execute('ALTER TABLE resource_history_read_fault RENAME TO node_traffic_history')
        stop();save(out/'process-exits.json',processes)
        for log in logs:log.close()
        ssh.close()

if __name__=='__main__':main()
