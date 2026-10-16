#!/usr/bin/env python3
"""Normal embedded Dashboard traffic/A proof using the current read-only VM.

First run `bash web/build-production.sh`. Requires paramiko, playwright-core and
Chrome. Pass external --input JSON containing alias, uncollected_alias,
http_port, unreachable_host/port, quota_bytes (decimal string), node_usage_mode.
Use a new --out/--db and owner-only persistent --key (created if absent).
Only new-center inventory/central A are declared fixtures. Observation BLOBs
come exclusively from the unmodified default production poller. VM, old DBs
and keys are never modified. Browser source is materialized inside --out.
"""
import argparse
import base64
import datetime
import hashlib
import importlib.util
import json
import os
from pathlib import Path
import socket
import sqlite3
import subprocess
import sys
import time
import urllib.error
import paramiko

# Reuse only the existing small normal-HTTP/material helpers, not its run or DB.
sys.dont_write_bytecode = True
_spec = importlib.util.spec_from_file_location('resource_proof', Path(__file__).with_name('dashboard-node-resources.py'))
_resources = importlib.util.module_from_spec(_spec)
_spec.loader.exec_module(_resources)
save, request = _resources.save, _resources.request


def verify_traffic_source(raw, observation):
    source = json.loads(raw)['data']['traffic']
    public = observation['traffic']
    checks = []
    def compare(a, b, path):
        if isinstance(a, dict):
            assert set(a) == set(b), path
            for k in a: compare(a[k], b[k], path+'.'+k)
        elif isinstance(a, list):
            assert len(a) == len(b), path
            for i, (x, y) in enumerate(zip(a, b)): compare(x, y, path+'.'+str(i))
        else:
            assert b == (str(a) if isinstance(a, int) else a), (path, a, b)
            checks.append({'field': path, 'stored': a, 'safe': b})
    assert source['error'] is None and public['error'] is None
    compare(source, public, 'traffic')
    assert all(source['value'][name] for name in ['node', 'inbounds', 'outbounds', 'clients'])
    assert source['value']['node']['cycle_usage'] > 0
    return checks


BROWSER = r'''
import assert from 'node:assert/strict';
import fs from 'node:fs/promises';
import {spawnSync} from 'node:child_process';
import {pathToFileURL} from 'node:url';
const [out,base,mode,modulePath,chrome,db]=process.argv.slice(2);
const f=JSON.parse(await fs.readFile(out+'/fixture.json'));
const {chromium}=await import(pathToFileURL(modulePath));
const browser=await chromium.launch({executablePath:chrome,headless:true,args:['--no-sandbox','--disable-dev-shm-usage']});
const requests=[],checks=[],responses=[];
try {
 const page=await browser.newPage({viewport:{width:1440,height:1200}});
 page.on('request',r=>{if(r.url().includes('/api/v1/'))requests.push({method:r.method(),path:new URL(r.url()).pathname,body:r.postData()});});
 page.on('response',r=>{if(r.url().includes('/api/v1/'))responses.push(r);});
 await page.goto(base+'/');
 const main=page.getByRole('article',{name:'Node '+f.alias,exact:true});
 const empty=page.getByRole('article',{name:'Node '+f.uncollected_alias,exact:true});
 const traffic=main.getByRole('region',{name:'最近已保存流量',exact:true});
 const quota=main.getByRole('region',{name:'中心当前保存的 A 设置',exact:true});
 await empty.getByText('未采集：中心没有该 Node 的流量观察。',{exact:true}).waitFor();
 await main.getByRole('button',{name:'Check selected connections now',exact:true}).waitFor();
 await main.getByRole('button',{name:'Choose monitored connections',exact:true}).waitFor();
 assert.ok((await main.innerText()).includes('Management:'));
 const sql=(code,...params)=>{
  const r=spawnSync(f.python,['-c','import sqlite3,sys; c=sqlite3.connect(sys.argv[1]); '+code+'; c.commit()',db,...params],{encoding:'utf8'});
  assert.equal(r.status,0,r.stderr);
 };
 const path='/api/v1/nodes/'+f.node_id;
 const capture=async label=>{
  await fs.writeFile(out+'/browser-'+label+'.txt',await page.locator('main').innerText());
  await page.screenshot({path:out+'/browser-'+label+'.png',fullPage:true});
 };
 if(mode==='detail-failure') {
  await traffic.getByText('流量读取失败',{exact:true}).waitFor();
  await quota.getByText(f.quota_bytes+' B',{exact:true}).waitFor();
  assert.ok((await traffic.innerText()).includes('INTERNAL_ERROR'));
  const failed=responses.filter(r=>new URL(r.url()).pathname===path).at(-1);assert.equal(failed.status(),500);
  await fs.writeFile(out+'/detail-failure-http.json',await failed.text());await capture(mode);
  sql("c.execute('UPDATE node_observations SET received_at=? WHERE node_id=?',(sys.argv[2],sys.argv[3]))",f.saved.received_at,f.node_id);
  await traffic.getByRole('button',{name:'重读已保存流量',exact:true}).click();
  checks.push('real stored receive-time error; independent central A and other Node/management survive; same-page GET recovery');
 }
 if(mode==='quota-failure') {
  await quota.getByText('中心 A 设置读取失败',{exact:true}).waitFor();
  assert.ok((await quota.innerText()).includes('INTERNAL_ERROR'));
  assert.ok(!(await quota.innerText()).includes('设置未配置'));
  const failed=responses.filter(r=>new URL(r.url()).pathname===path+'/traffic-policy').at(-1);assert.equal(failed.status(),500);
  await fs.writeFile(out+'/quota-failure-http.json',await failed.text());
  // Detail/traffic/system continue to read while the independent SQL getter fails.
  await traffic.getByText(f.saved.traffic.value.node.cycle_usage+' B',{exact:true}).waitFor();
  assert.ok((await main.getByRole('region',{name:'system',exact:true}).innerText()).includes('CPU busy'));
  await capture(mode);
  sql('c.execute("ALTER TABLE proof_held_node_quota_policies RENAME TO node_quota_policies")');
  await quota.getByRole('button',{name:'重读中心 A 设置',exact:true}).click();
  await empty.getByRole('button',{name:'重读中心 A 设置',exact:true}).click();
  checks.push('real policy-table SQL read error kept distinct from missing; independent observation/resources survive; same-page GET recovery');
 }
 await traffic.getByText('中心最近收到观察：',{exact:false}).waitFor();
 await quota.getByText(f.quota_bytes+' B',{exact:true}).waitFor();
 await empty.getByText('中心 A 设置未配置（404）；未创建默认策略。',{exact:true}).waitFor();
 async function verify() {
  const response=responses.filter(r=>new URL(r.url()).pathname===path).at(-1);
  assert.equal(response.status(),200);const body=await response.json();const d=body.data,o=d.observation,t=o.traffic;
  assert.equal(o.node_id,f.node_id);assert.equal(t.value.node_id,f.node_id);assert.equal(t.error,null);
  if(mode!=='live')assert.deepEqual(o,f.saved);
  const text=await traffic.innerText();for(const v of [o.received_at,d.read_at,t.value.node_id,t.value.source,t.duration_ns+' ns'])assert.ok(text.includes(v),v);
  async function field(label,expected) {
   const div=traffic.locator('dl > div').filter({has:page.locator('dt',{hasText:label})});
   assert.equal(await div.locator('dd').innerText(),expected,label);checks.push(label+': '+expected);
  }
  for(const name of ['inbound_total','outbound_total','cycle_usage'])await field('Node '+(name==='cycle_usage'?'本地 A ':'累计 ')+name,t.value.node[name]+' B');
  await field('Node 行 updated_at',t.value.node.updated_at);
  await traffic.locator('details').evaluate(e=>{e.open=true;});
  for(const scope of ['inbounds','outbounds','clients']) {
   const region=traffic.getByRole('region',{name:'流量 '+scope,exact:true});
   const rows=await region.locator('tbody tr').all();assert.equal(rows.length,t.value[scope].length);
   for(let i=0;i<rows.length;i++) {
    const r=t.value[scope][i];assert.deepEqual(await rows[i].locator('td').allTextContents(),[r.scope_id,r.uplink_total+' B',r.downlink_total+' B',r.cycle_usage+' B',r.updated_at]);
    checks.push(scope+'['+i+']: '+JSON.stringify(r));
   }
  }
  const policyText=await quota.innerText();assert.ok(policyText.includes(f.quota_bytes+' B'));assert.ok(policyText.includes(f.node_usage_mode));assert.ok(policyText.includes('0 为 0，非无限'));
  // Save exact HTTP bytes; default JSON.parse would round the int64 quota.
  const pr=responses.filter(r=>new URL(r.url()).pathname===path+'/traffic-policy').at(-1);
  const raw=await pr.text();assert.equal(pr.status(),200);assert.ok(raw.includes('"quota_bytes":'+f.quota_bytes));
  await fs.writeFile(out+'/browser-'+mode+'-quota-http.json',raw);
  await fs.writeFile(out+'/browser-'+mode+'-detail.json',JSON.stringify(body,null,2));return d;
 }
 const first=await verify();
 if(mode==='quota-failure') {
  sql("c.execute('UPDATE node_quota_policies SET quota_bytes=0 WHERE node_id=?',(sys.argv[2],))",f.node_id);
  try {
   await quota.getByRole('button',{name:'重读中心 A 设置',exact:true}).click();await quota.getByText('0 B',{exact:true}).waitFor();
   const r=responses.filter(r=>new URL(r.url()).pathname===path+'/traffic-policy').at(-1);await fs.writeFile(out+'/zero-quota-http.json',await r.text());
   await capture('zero');checks.push('declared new-center fixture set to actual 0; GET renders 0 B, not unlimited; restored original integer');
  } finally {sql("c.execute('UPDATE node_quota_policies SET quota_bytes=? WHERE node_id=?',(int(sys.argv[2]),sys.argv[3]))",f.quota_bytes,f.node_id);}
  await quota.getByRole('button',{name:'重读中心 A 设置',exact:true}).click();await quota.getByText(f.quota_bytes+' B',{exact:true}).waitFor();
 }
 if(mode==='reopen') {
  const r=await page.waitForResponse(r=>new URL(r.url()).pathname===path&&r.status()===200,{timeout:40000});
  const d=(await r.json()).data;await traffic.getByText(d.read_at,{exact:true}).waitFor();
  assert.notEqual(d.read_at,first.read_at);assert.deepEqual(d.observation,first.observation);
  await verify();checks.push('same DB/key new Controller/browser; actual original 30s refresh advanced read_at only');
 }
 await main.getByRole('button',{name:'Choose monitored connections',exact:true}).click();
 await main.getByRole('button',{name:'Cancel',exact:true}).click();
 assert.ok(requests.length>0&&requests.every(r=>r.method==='GET'&&r.body===null),JSON.stringify(requests));
 assert.ok(!requests.some(r=>r.path.endsWith('/traffic')),JSON.stringify(requests));
 await capture(mode+'-recovered');
 await fs.writeFile(out+'/browser-'+mode+'-checks.json',JSON.stringify({checks,requests},null,2));
 console.log(mode+': real DOM four scopes/order/integers/units/times, central A, independent unknown/failures and GET only verified');
} finally {await browser.close();}
'''


def main():
    parser=argparse.ArgumentParser(description=__doc__)
    for name in ['input','out','db','key','profile','binary','playwright-module']:parser.add_argument('--'+name,required=True)
    parser.add_argument('--chrome',default='/opt/google/chrome/chrome')
    args=parser.parse_args();os.umask(0o077)
    out=Path(args.out).resolve();out.mkdir(parents=True,exist_ok=False)
    db=Path(args.db).resolve();key=Path(args.key).resolve()
    if db.exists():raise RuntimeError('requires a new DB')
    db.parent.mkdir(parents=True,exist_ok=True);key.parent.mkdir(parents=True,exist_ok=True)
    if not key.exists():key.write_bytes(base64.b64encode(os.urandom(32))+b'\n')
    if key.stat().st_mode & 0o077 or Path(args.profile).stat().st_mode & 0o077:raise RuntimeError('key/profile must be owner-only')
    f=json.loads(Path(args.input).read_text());save(out/'input.json',f)
    assert f['node_usage_mode'] in ['max_in_out','sum_in_out','outbound_only']
    quota=int(f['quota_bytes']);assert 0<=quota<=9223372036854775807
    f['quota_bytes']=str(quota)
    profile=json.loads(Path(args.profile).read_text())
    vm=paramiko.SSHClient();vm.set_missing_host_key_policy(paramiko.AutoAddPolicy())
    vm.connect(profile['host'],port=profile.get('ssh_port') or 22,username=profile['username'],password=profile['password'],timeout=15)
    try:
        _,stdout,stderr=vm.exec_command('xnode snapshot --json',timeout=40)
        raw=stdout.read();(out/'vm-before-snapshot.json').write_bytes(raw);(out/'vm-before-snapshot.stderr').write_bytes(stderr.read())
        assert stdout.channel.recv_exit_status()==0
        source=json.loads(raw)['data'];node_id=source['traffic']['value']['node_id']
        assert node_id and source['traffic']['error'] is None
        _,stdout,_=vm.exec_command('systemctl is-active xnode-agent xray; sha256sum /usr/local/bin/xnode /usr/local/bin/xnode-agent',timeout=15)
        (out/'vm-services-before.txt').write_bytes(stdout.read())
    finally:vm.close()
    base='http://127.0.0.1:'+str(f['http_port']);process=None;logs=[];exits=[]
    env={k:v for k,v in os.environ.items() if not k.startswith('XUI_CONTROLLER_')}
    env.update(XUI_CONTROLLER_DB_PATH=str(db),XUI_CONTROLLER_SECRET_KEY_FILE=str(key),XUI_CONTROLLER_HTTP_ENABLED='true',XUI_CONTROLLER_HTTPS_ENABLED='false',XUI_CONTROLLER_HTTP_BIND_ADDRESS='127.0.0.1',XUI_CONTROLLER_HTTP_PORT=str(f['http_port']))
    def start(label):
        nonlocal process
        log=open(out/('controller-'+label+'.log'),'wb');logs.append(log)
        process=subprocess.Popen([str(Path(args.binary).resolve())],env=env,stdout=log,stderr=subprocess.STDOUT)
        deadline=time.monotonic()+20
        while time.monotonic()<deadline:
            if process.poll() is not None:raise RuntimeError('Controller exited; inspect original log')
            try:request(base,'GET','/nodes');return
            except (urllib.error.URLError,RuntimeError):time.sleep(.2)
        raise RuntimeError('startup deadline')
    def stop():
        nonlocal process
        if process is None:return
        process.terminate()
        try:process.wait(timeout=20)
        except subprocess.TimeoutExpired:
            process.kill();process.wait();raise RuntimeError('Controller did not stop normally')
        code=process.returncode;exits.append(code);process=None
        assert code==0,code
    def sql(statement,params=()):
        with sqlite3.connect(db) as conn:return conn.execute(statement,params).fetchall()
    def browser(mode):
        path=out/'browser.mjs';path.write_text(BROWSER)
        with open(out/('browser-'+mode+'.log'),'wb') as log:
            subprocess.run(['node',str(path),str(out),base,mode,str(Path(args.playwright_module).resolve()),args.chrome,str(db)],stdout=log,stderr=subprocess.STDOUT,check=True)
    try:
        start('prepare')
        credential=request(base,'POST','/credentials',{'name':f['alias']+' SSH','type':'password','username':profile['username'],'secret':profile['password']})
        empty=request(base,'POST','/nodes',{'alias':f['uncollected_alias'],'host':f['unreachable_host'],'port':f['unreachable_port'],'credential':credential['id']})
        stop()
        now=datetime.datetime.now(datetime.timezone.utc).isoformat().replace('+00:00','Z')
        sql('INSERT INTO nodes(id,alias,host,ssh_port,credential_id,created_at,updated_at) VALUES(?,?,?,?,?,?,?)',(node_id,f['alias'],profile['host'],profile.get('ssh_port') or 22,credential['id'],now,now))
        sql('INSERT INTO node_quota_policies(node_id,quota_bytes,mode) VALUES(?,?,?)',(node_id,quota,f['node_usage_mode']))
        fixture=dict(f,node_id=node_id,uncollected_id=empty['ID'],python=sys.executable,preparation='Only new-center inventory and central A fixtures; observations exclusively default polling')
        save(out/'fixture.json',fixture)
        start('polling')
        deadline=time.monotonic()+75
        while time.monotonic()<deadline:
            d=request(base,'GET','/nodes/'+node_id)
            if d['observation'] is not None:break
            time.sleep(.5)
        else:raise RuntimeError('default polling did not save observation')
        verify_traffic_source(sql('SELECT raw FROM node_observations WHERE node_id=?',(node_id,))[0][0],d['observation'])
        browser('live')
        request(base,'PATCH','/nodes/'+node_id,{'host':f['unreachable_host'],'ssh_port':f['unreachable_port']})
        stop()
        received,raw=sql('SELECT received_at,raw FROM node_observations WHERE node_id=?',(node_id,))[0]
        (out/'polling-saved-raw.json').write_bytes(raw)
        save(out/'polling-saved-row.json',{'node_id':node_id,'received_at':received,'raw_sha256':hashlib.sha256(raw).hexdigest()})
        start('offline-read')
        initial=request(base,'GET','/nodes/'+node_id);saved=initial['observation'];assert saved['received_at']==received
        save(out/'stored-source-checks.json',verify_traffic_source(raw,saved));save(out/'offline-get.json',initial)
        fixture['saved']=saved;save(out/'fixture.json',fixture)
        policy=request(base,'GET','/nodes/'+node_id+'/traffic-policy');assert policy['quota_bytes']==quota and policy['node_usage_mode']==f['node_usage_mode']
        save(out/'central-a-get.json',policy)
        sql('UPDATE node_observations SET received_at=? WHERE node_id=?',('invalid-read-time',node_id))
        try:browser('detail-failure')
        finally:sql('UPDATE node_observations SET received_at=? WHERE node_id=?',(received,node_id))
        sql('ALTER TABLE node_quota_policies RENAME TO proof_held_node_quota_policies')
        try:browser('quota-failure')
        finally:
            if sql("SELECT name FROM sqlite_master WHERE name='proof_held_node_quota_policies'"):
                sql('ALTER TABLE proof_held_node_quota_policies RENAME TO node_quota_policies')
            sql('UPDATE node_quota_policies SET quota_bytes=? WHERE node_id=?',(quota,node_id))
        stop();start('reopened');browser('reopen')
        reopened=request(base,'GET','/nodes/'+node_id);assert reopened['observation']==saved and reopened['read_at']!=initial['read_at']
        assert sql('SELECT received_at,raw FROM node_observations WHERE node_id=?',(node_id,))[0]==(received,raw)
        assert not sql('SELECT 1 FROM node_observations WHERE node_id=?',(empty['ID'],))
        assert not sql('SELECT 1 FROM node_quota_policies WHERE node_id=?',(empty['ID'],))
        assert sql('SELECT COUNT(*) FROM tasks')[0][0]==0
        assert request(base,'GET','/nodes/'+node_id+'/traffic-policy')==policy
        save(out/'reopened-get.json',reopened);stop()
        with socket.socket() as sock:
            sock.setsockopt(socket.SOL_SOCKET,socket.SO_REUSEADDR,1)
            sock.bind(('127.0.0.1',f['http_port']))
        save(out/'result.json',{'node_id':node_id,'uncollected_id':empty['ID'],'source':'current real VM → unmodified default production polling → new SQLite BLOB → normal embedded Dashboard','quota_fixture':policy,'raw_sha256':hashlib.sha256(raw).hexdigest(),'received_at':received,'initial_read_at':initial['read_at'],'reopened_read_at':reopened['read_at'],'controller_exits':exits,'port_released':True,'browser_modes':['live','detail-failure-and-recovery','quota-failure-and-recovery-and-real-zero','reopen-with-real-30s-refresh'],'limitations':'Only new-center inventory/central A fixtures; no observation seed, VM mutation, Bootstrap/Push/probe/limit proof. Browser requests are GET only; original background polling performs its own SSH/writes and may report post-ingest eligibility errors for unknown central Clients. Historical cycle and current A are never subtracted.'})
        print('Production evidence:',out,flush=True)
    finally:
        stop()
        for log in logs:log.close()


if __name__=='__main__':main()
