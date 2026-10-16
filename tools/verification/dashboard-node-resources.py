#!/usr/bin/env python3
"""Normal Controller + embedded SPA proof against the current read-only VM.

Prerequisites: normal `bash web/build-production.sh` executable, paramiko,
playwright-core module and Chrome. Example (choose your own new paths/input):
  python dashboard-node-resources.py --input INPUT.json --out NEW_OUT \
    --db NEW_DB --key NEW_KEY --profile RESTRICTED_PROFILE \
    --binary web/xpanel-controller --playwright-module /path/playwright-core/index.mjs

Creates a new DB only. Creates a persistent random key if the given file does
not exist; otherwise uses the caller's supplied key. Only the new DB's Node
inventory is fixture-prepared using the VM's actual identity. Observations
come exclusively from normal production polling. No VM mutation/Bootstrap/
Push/probe/limit operation. Offline proof PATCHes only this new central Node.
All outputs (including raw snapshot and encrypted DB) stay in the owner run dir.
"""
import argparse
import base64
import datetime
import hashlib
import json
import os
from pathlib import Path
import sqlite3
import subprocess
import time
import urllib.error
import urllib.request
import paramiko


def save(path, value):
    path.write_text(json.dumps(value, ensure_ascii=False, indent=2)+'\n')


def request(base, method, path, body=None):
    data=None if body is None else json.dumps(body).encode()
    req=urllib.request.Request(base+'/api/v1'+path,data=data,method=method,headers={'Content-Type':'application/json'})
    try:
        with urllib.request.urlopen(req,timeout=15) as response:
            envelope=json.load(response)
    except urllib.error.HTTPError as error:
        # Do not expose secret-bearing request bodies or arbitrary remote output.
        raise RuntimeError(f'{method} {path}: HTTP {error.code}') from None
    if not envelope.get('ok'):
        raise RuntimeError(f'{method} {path}: API failure')
    return envelope['data']


def verify_saved_source(raw, saved):
    """Check concrete safe system/Xray fields against this run's SQLite BLOB."""
    source=json.loads(raw)['data']
    checks=[]
    def compare(original, public, path):
        if isinstance(original, dict):
            for field, value in original.items():
                if field=='unavailable':
                    assert set(value or {})==set(public.get(field) or {})
                else:compare(value,public[field],path+'.'+field)
        elif isinstance(original,list):
            assert len(original)==len(public)
            for index,(a,b) in enumerate(zip(original,public)):compare(a,b,path+'.'+str(index))
        else:
            # The provider intentionally projects only 64-bit counters to strings.
            assert public==(str(original) if isinstance(public,str) and isinstance(original,int) else original),(path,original,public)
            checks.append({'field':path,'stored':original,'safe':public})
    for name in ['system','xray']:
        assert source[name]['error'] is None and saved[name]['error'] is None
        assert str(source[name]['duration_ns'])==saved[name]['duration_ns']
        compare(source[name]['value'],saved[name]['value'],name)
    return checks


def main():
    parser=argparse.ArgumentParser(description=__doc__)
    for name in ['input','out','db','key','profile','binary','playwright-module']:
        parser.add_argument('--'+name,required=True)
    parser.add_argument('--chrome',default='/opt/google/chrome/chrome')
    args=parser.parse_args()
    os.umask(0o077)
    out=Path(args.out).resolve();out.mkdir(parents=True,exist_ok=False)
    db=Path(args.db).resolve();key=Path(args.key).resolve()
    if db.exists():raise RuntimeError('proof requires a new DB path')
    db.parent.mkdir(parents=True,exist_ok=True);key.parent.mkdir(parents=True,exist_ok=True)
    if not key.exists():key.write_bytes(base64.b64encode(os.urandom(32))+b'\n')
    if key.stat().st_mode & 0o077:raise RuntimeError('key must be owner-only')
    if Path(args.profile).stat().st_mode & 0o077:raise RuntimeError('profile must be owner-only')
    f=json.loads(Path(args.input).read_text());save(out/'input.json',f)
    profile=json.loads(Path(args.profile).read_text())
    client=paramiko.SSHClient();client.set_missing_host_key_policy(paramiko.AutoAddPolicy())
    client.connect(profile['host'],port=profile.get('ssh_port') or 22,username=profile['username'],password=profile['password'],timeout=15)
    try:
        _,stdout,stderr=client.exec_command('xnode snapshot --json',timeout=40)
        raw=stdout.read();error=stderr.read();code=stdout.channel.recv_exit_status()
        (out/'vm-before-snapshot.json').write_bytes(raw);(out/'vm-before-snapshot.stderr').write_bytes(error)
        if code:raise RuntimeError(f'read-only VM snapshot exit {code}')
        remote=json.loads(raw)['data'];node_id=remote['traffic']['value']['node_id']
        assert node_id and remote['system']['error'] is None and remote['xray']['error'] is None
        # Preserve evidence of actual services and binaries without printing profile.
        _,stdout,_=client.exec_command('systemctl is-active xnode-agent xray; sha256sum /usr/local/bin/xnode /usr/local/bin/xnode-agent',timeout=15)
        (out/'vm-services-before.txt').write_bytes(stdout.read())
    finally:client.close()
    base='http://127.0.0.1:'+str(f['http_port']);process=None;logs=[]
    env={k:v for k,v in os.environ.items() if not k.startswith('XUI_CONTROLLER_')}
    env.update(XUI_CONTROLLER_DB_PATH=str(db),XUI_CONTROLLER_SECRET_KEY_FILE=str(key),XUI_CONTROLLER_HTTP_ENABLED='true',XUI_CONTROLLER_HTTPS_ENABLED='false',XUI_CONTROLLER_HTTP_BIND_ADDRESS='127.0.0.1',XUI_CONTROLLER_HTTP_PORT=str(f['http_port']))
    def start(label):
        nonlocal process
        log=open(out/('controller-'+label+'.log'),'wb');logs.append(log)
        process=subprocess.Popen([str(Path(args.binary).resolve())],env=env,stdout=log,stderr=subprocess.STDOUT)
        deadline=time.monotonic()+20
        while time.monotonic()<deadline:
            if process.poll() is not None:raise RuntimeError('Controller exited; inspect its original log')
            try:request(base,'GET','/nodes');return
            except (urllib.error.URLError,RuntimeError):time.sleep(.2)
        raise RuntimeError('Controller startup deadline exceeded')
    def stop():
        nonlocal process
        if process is not None:
            process.terminate()
            try:process.wait(timeout=20)
            except subprocess.TimeoutExpired:
                process.kill();process.wait();raise RuntimeError('Controller did not stop normally')
            code=process.returncode;process=None
            if code!=0:raise RuntimeError(f'Controller shutdown exit {code}')
    def row():
        with sqlite3.connect(db) as conn:
            return conn.execute('SELECT received_at,raw FROM node_observations WHERE node_id=?',(node_id,)).fetchone()
    def browser(mode):
        command=['node',str(Path(__file__).with_suffix('.browser.mjs')),str(out),base,mode,str(Path(args.playwright_module).resolve()),args.chrome,str(db)]
        with open(out/('browser-'+mode+'.log'),'wb') as log:subprocess.run(command,stdout=log,stderr=subprocess.STDOUT,check=True)
    saved=None
    try:
        start('prepare')
        credential=request(base,'POST','/credentials',{'name':f['alias']+' SSH','type':'password','username':profile['username'],'secret':profile['password']})
        empty=request(base,'POST','/nodes',{'alias':f['uncollected_alias'],'host':f['unreachable_host'],'port':f['unreachable_port'],'credential':credential['id']})
        stop()
        with sqlite3.connect(db) as conn:
            now=datetime.datetime.now(datetime.timezone.utc).isoformat().replace('+00:00','Z')
            conn.execute('PRAGMA foreign_keys=ON')
            conn.execute('INSERT INTO nodes(id,alias,host,ssh_port,credential_id,created_at,updated_at) VALUES(?,?,?,?,?,?,?)',(node_id,f['alias'],profile['host'],profile.get('ssh_port') or 22,credential['id'],now,now))
        save(out/'fixture.json',dict(f,node_id=node_id,uncollected_id=empty['ID']))
        start('polling')
        deadline=time.monotonic()+75
        while time.monotonic()<deadline:
            d=request(base,'GET','/nodes/'+node_id)
            if d['observation'] is not None:break
            time.sleep(.5)
        else:raise RuntimeError('normal production polling did not persist an observation')
        browser('live')
        # Only our new center metadata changes. VM and its identity/services stay intact.
        request(base,'PATCH','/nodes/'+node_id,{'host':f['unreachable_host'],'ssh_port':f['unreachable_port']})
        stop()
        received,raw=row();(out/'polling-saved-raw.json').write_bytes(raw)
        save(out/'polling-saved-row.json',{'node_id':node_id,'received_at':received,'raw_sha256':hashlib.sha256(raw).hexdigest()})
        start('offline-read')
        d=request(base,'GET','/nodes/'+node_id);saved=d['observation'];assert saved['received_at']==received
        assert saved['system']['error'] is None and saved['xray']['error'] is None
        save(out/'stored-source-checks.json',verify_saved_source(raw,saved))
        fixture=dict(f,node_id=node_id,uncollected_id=empty['ID'],saved=saved)
        save(out/'fixture.json',fixture);save(out/'offline-get.json',d)
        # Actual stored receive-time decoding failure affects this Node only;
        # raw bytes remain untouched, and the original value is restored below.
        with sqlite3.connect(db) as conn:conn.execute('UPDATE node_observations SET received_at=? WHERE node_id=?',('invalid-read-time',node_id))
        try:browser('failure')
        finally:
            with sqlite3.connect(db) as conn:conn.execute('UPDATE node_observations SET received_at=? WHERE node_id=?',(received,node_id))
        stop()
        start('reopened')
        browser('reopen')
        reopened=request(base,'GET','/nodes/'+node_id)
        assert reopened['observation']==saved
        assert reopened['read_at']!=d['read_at']
        save(out/'reopened-get.json',reopened)
        assert row()==(received,raw)
        save(out/'result.json',{'node_id':node_id,'uncollected_id':empty['ID'],'source':'current real VM → original production polling → new SQLite → normal embedded SPA','stored_raw_sha256':hashlib.sha256(raw).hexdigest(),'received_at':received,'initial_read_at':d['read_at'],'reopened_read_at':reopened['read_at'],'browser_modes':['live','failure-and-manual-recovery','reopen-with-real-30s-refresh'],'read_failure':'actual persisted received_at decoding failure; original bytes/time restored','limitations':'Only new-center inventory is fixture prepared, not onboarding. Page requests only GET; normal background polling attempts SSH and may write health/traffic independently. No Bootstrap/Push/proxy/limit or VM mutation.'})
        print('Production evidence:',out,flush=True)
    finally:
        stop()
        for log in logs:log.close()


if __name__=='__main__':main()
