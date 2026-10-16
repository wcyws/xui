#!/usr/bin/env python3
"""Normal Controller/embedded SPA/default polling + official Core protocol proof.

Pass external JSON (example alongside), new DB/key/output, binaries and browser.
The old-controller binary uses the frozen compiler before online support; all
setup/clients/bindings/draft/compile/push use normal HTTP. No online/raw DB seed.
Old VM resources are moved intact to a unique backup and restored in finally.
Only this serial owner may run against the VM. Secrets stay in restricted local.
"""
import argparse, base64, hashlib, json, os
from pathlib import Path
import shlex, socket, sqlite3, struct, subprocess, threading, time
import urllib.request, urllib.error, urllib.parse
import paramiko

REPO=Path(__file__).resolve().parents[2]

def save(path,value):
    Path(path).write_text(json.dumps(value,ensure_ascii=False,indent=2)+'\n')

def request(base,method,path,body=None):
    req=urllib.request.Request(base+'/api/v1'+path,data=None if body is None else json.dumps(body).encode(),method=method,headers={'Content-Type':'application/json'})
    try:
        with urllib.request.urlopen(req,timeout=50) as r: envelope=json.load(r)
    except urllib.error.HTTPError as e: raise RuntimeError(f'{method} {path}: HTTP {e.code}') from None
    if not envelope.get('ok'):raise RuntimeError(f'{method} {path}: failed')
    return envelope['data']

def wait(ready,seconds=80):
    deadline=time.monotonic()+seconds
    while time.monotonic()<deadline:
        value=ready()
        if value:return value
        time.sleep(.5)
    raise RuntimeError('bounded observation deadline exceeded')

def task(base,value):
    got=wait(lambda:(r if (r:=request(base,'GET','/tasks/'+value['id']))['status'] not in ('queued','running') else None),300)
    if got['status']!='succeeded':raise RuntimeError('normal Task failed; inspect retained Task')
    return got

def remote(c,cmd):
    _,o,e=c.exec_command('set -e\n'+cmd,timeout=300)
    b=o.read();err=e.read();code=o.channel.recv_exit_status()
    if code:raise RuntimeError(f'VM command exit {code}: {err.decode()[:200]}')
    return b

class HeldFlow:
    def __init__(self,s):
        self.socket=s;self.stop=threading.Event();self.started=time.time();self.closed=None;self.beats=0
        def heartbeat():
            try:
                while not self.stop.wait(1):
                    s.sendall(b'.');assert s.recv(1)==b'.';self.beats+=1
            except (OSError,AssertionError):
                if not self.stop.is_set():self.stop.set()
        self.thread=threading.Thread(target=heartbeat,daemon=True);self.thread.start()
    def close(self):
        self.stop.set()
        if self.closed is None:
            self.closed=time.time()
            try:self.socket.shutdown(socket.SHUT_RDWR)
            except OSError:pass
            self.socket.close();self.thread.join(timeout=2)


def socks(port,destination,target_port,marker):
    s=socket.create_connection(('127.0.0.1',port),timeout=8);s.sendall(b'\x05\x01\x00');assert s.recv(2)==b'\x05\x00'
    s.sendall(b'\x05\x01\x00\x01'+socket.inet_aton(destination)+struct.pack('!H',target_port))
    def read(n):
        b=b''
        while len(b)<n:
            chunk=s.recv(n-len(b))
            if not chunk:raise ConnectionError('official client closed the proxy stream')
            b+=chunk
        return b
    head=read(4);assert head[1]==0,head
    read(4 if head[3]==1 else 16 if head[3]==4 else read(1)[0]);read(2)
    encoded=marker.encode();s.sendall(encoded+b'\n');assert read(len(encoded)+1)==encoded+b'\n'
    return HeldFlow(s)

def database_image(db):
    # Read the complete logical SQLite state, including BLOB bytes. A stopped
    # external source makes this static GET window independent of poll writes.
    with sqlite3.connect(db) as conn:
        schema=conn.execute("SELECT type,name,tbl_name,sql FROM sqlite_master ORDER BY type,name").fetchall()
        tables={}
        for (name,) in conn.execute("SELECT name FROM sqlite_master WHERE type='table' ORDER BY name"):
            escaped=name.replace('"','""')
            tables[name]=[[{'blob_hex':v.hex()} if isinstance(v,bytes) else v for v in row] for row in conn.execute('SELECT * FROM "'+escaped+'"')]
        return {'schema':schema,'tables':tables}

def main():
    p=argparse.ArgumentParser(description=__doc__)
    for name in ['input','out','db','key','profile','binary','old-controller-binary','node-binaries','core-binary','playwright-module']:p.add_argument('--'+name,required=True)
    p.add_argument('--chrome',default='/usr/bin/google-chrome');a=p.parse_args();os.umask(0o077)
    out=Path(a.out).resolve();out.mkdir(parents=True,exist_ok=False)
    db=Path(a.db).resolve();key=Path(a.key).resolve();assert not db.exists(),'new DB required'
    db.parent.mkdir(parents=True,exist_ok=True);key.parent.mkdir(parents=True,exist_ok=True)
    if not key.exists():key.write_bytes(base64.b64encode(os.urandom(32))+b'\n')
    assert not key.stat().st_mode&0o077 and not Path(a.profile).stat().st_mode&0o077
    f=json.loads(Path(a.input).read_text());save(out/'input.json',f)
    profile=json.loads(Path(a.profile).read_text());c=paramiko.SSHClient();c.set_missing_host_key_policy(paramiko.AutoAddPolicy())
    c.connect(profile['host'],port=profile.get('ssh_port') or 22,username=profile['username'],password=profile['password'],timeout=15)
    base='http://127.0.0.1:'+str(f['http_port']);process=None;logs=[];clients=[];flows=[];backup=None;last_received=None
    vmroot='/root/xui-online-'+f['resource_tag']+'-'+str(time.time_ns());q=shlex.quote
    env={k:v for k,v in os.environ.items() if not k.startswith('XUI_CONTROLLER_')}
    env.update(XUI_CONTROLLER_DB_PATH=str(db),XUI_CONTROLLER_SECRET_KEY_FILE=str(key),XUI_CONTROLLER_HTTP_ENABLED='true',XUI_CONTROLLER_HTTPS_ENABLED='false',XUI_CONTROLLER_HTTP_BIND_ADDRESS='127.0.0.1',XUI_CONTROLLER_HTTP_PORT=str(f['http_port']))
    def start(binary,label):
        nonlocal process
        log=open(out/('controller-'+label+'.log'),'wb');logs.append(log)
        process=subprocess.Popen([str(Path(binary).resolve())],env=env,stdout=log,stderr=subprocess.STDOUT)
        def ready():
            if process.poll() is not None:raise RuntimeError('Controller exited; inspect log')
            try:return request(base,'GET','/nodes') is not None
            except urllib.error.URLError:return False
        wait(ready,30)
    def stop():
        nonlocal process
        if process is not None:
            process.terminate();code=process.wait(timeout=30);process=None;assert code==0,code
    def snapshot(label):
        raw=remote(c,'xnode snapshot --json');(out/(label+'-snapshot.json')).write_bytes(raw)
        return json.loads(raw)['data']
    def cli(label):
        command=q(core)+' api statsgetallonlineusers --server='+q(api)
        raw=remote(c,command);(out/(label+'-official-online.json')).write_bytes(raw)
        return json.loads(raw).get('users',[])
    def detail():return request(base,'GET','/nodes/'+node_id)
    def observed(ids):
        r=detail();v=(r.get('observation') or {}).get('xray_online')
        return r if v and v['error'] is None and v['value']['client_ids']==sorted(ids) else None
    def browser(label,expected,mode='live',reason=None):
        save(out/'browser-input.json',{'node_id':node_id,'alias':f['alias'],'expected':sorted(expected),'mode':mode,'reason':reason})
        command=['node',str(Path(__file__).with_suffix('.browser.mjs')),str(out),base,label,str(Path(a.playwright_module).resolve()),a.chrome,str(db)]
        with open(out/(label+'-browser.log'),'wb') as log:subprocess.run(command,stdout=log,stderr=subprocess.STDOUT,check=True)
    def record(label,ids,browse=True):
        nonlocal last_received
        # Actual official CLI and snapshot are close observations; the saved
        # raw is a later default poll with its own original Node timestamp.
        expected_keys=sorted('user>>>'+x['xray_user_stat_identity']+'>>>online' for x in f['clients'] if x['id'] in ids)
        wait(lambda: sorted(cli(label))==expected_keys,25)
        s=snapshot(label);assert s['xray_online']['error'] is None and s['xray_online']['value']['client_ids']==sorted(ids)
        d=wait(lambda:(value if (value:=observed(ids)) and value['observation']['received_at']!=last_received else None));last_received=d['observation']['received_at'];save(out/(label+'-http.json'),d)
        with sqlite3.connect(db) as conn:received,raw=conn.execute('SELECT received_at,raw FROM node_observations WHERE node_id=?',(node_id,)).fetchone()
        stored=json.loads(raw)['data']['xray_online'];assert stored['error'] is None and stored['value']==d['observation']['xray_online']['value'];assert d['observation']['received_at']==received
        (out/(label+'-stored-raw.json')).write_bytes(raw)
        save(out/(label+'-correspondence.json'),{'keys':expected_keys,'ids':sorted(ids),'snapshot_observed_at':s['xray_online']['value']['observed_at'],'stored_observed_at':stored['value']['observed_at'],'received_at':received,'read_at':d['read_at'],'raw_sha256':hashlib.sha256(raw).hexdigest()})
        if browse:browser(label,ids)
        return d
    def unavailable(label,expected_reason=None):
        s=snapshot(label);reason=s['xray_online']['error']
        assert reason is not None and (expected_reason is None or reason==expected_reason)
        assert s['system']['error'] is None and s['traffic']['error'] is None
        d=wait(lambda: (d if (sec:=((d:=detail()).get('observation') or {}).get('xray_online')) and sec['error']==reason else None))
        save(out/(label+'-http.json'),d)
        with sqlite3.connect(db) as conn:received,raw=conn.execute('SELECT received_at,raw FROM node_observations WHERE node_id=?',(node_id,)).fetchone()
        assert json.loads(raw)['data']['xray_online']['error']==reason
        assert d['observation']['received_at']==received and d['observation']['system']['error'] is None
        (out/(label+'-stored-raw.json')).write_bytes(raw)
        browser(label,[],mode='unavailable',reason=reason)
        return reason
    def generation(label):
        raw=remote(c,'pid=$(systemctl show xray --property=MainPID --value); echo "$pid"; cat "/proc/$pid/stat"')
        lines=raw.decode().splitlines();pid=lines[0];starttime=lines[1].rsplit(')',1)[1].split()[19]
        value={'pid':pid,'starttime':starttime,'boot_id':pid+':'+starttime};save(out/(label+'-generation.json'),value);return value
    try:
        before=remote(c,'systemctl show xray xnode-agent --property=ActiveState,MainPID; ss -lntup; findmnt -rn -o TARGET,SOURCE,FSTYPE; df -h /; free -m; sha256sum /usr/local/bin/xnode /usr/local/bin/xnode-agent; systemctl cat xray xnode-agent')
        (out/'vm-before.txt').write_bytes(before)
        # Explicit new ports are checked before stopping any prior service.
        used=remote(c,'ss -lntu').decode()
        for port in [f['api_port'],*f['vless_ports'],f['hy2_port'],f['target_port']]:assert ':'+str(port)+' ' not in used,port
        start(a.old_controller_binary,'old-compiler')
        credential=request(base,'POST','/credentials',{'name':f['alias']+' SSH','type':'password','username':profile['username'],'secret':profile['password']})
        node=request(base,'POST','/nodes',{'alias':f['alias'],'host':profile['host'],'port':profile.get('ssh_port') or 22,'credential':credential['id']})
        node_id=node['ID'];save(out/'created-node.json',node)
        # Preserve exact old paths/bytes including units and state, no cleanup
        # of unrelated resources. They are restored after this serial run.
        paths=['/var/log/xui','/var/lib/xui','/etc/xui','/opt/xui','/usr/local/bin/xnode','/usr/local/bin/xnode-agent','/etc/systemd/system/xnode-agent.service','/etc/systemd/system/xray.service']
        remote(c,'mkdir -p '+q(vmroot)+'/backup; systemctl stop xnode-agent xray')
        backup=paths
        manifest_command='sha256sum /usr/local/bin/xnode /usr/local/bin/xnode-agent /etc/xui/agent/config.json /etc/xui/core/config.json /etc/systemd/system/xray.service /etc/systemd/system/xnode-agent.service /opt/xui/cores/xray/26.7.28/xray /var/lib/xui/state.db'
        original_manifest=remote(c,manifest_command);(out/'vm-original-closed-files.sha256').write_bytes(original_manifest)
        remote(c,'\n'.join('if [ -e '+q(path)+' ]; then mkdir -p '+q(vmroot+'/backup'+str(Path(path).parent))+'; mv '+q(path)+' '+q(vmroot+'/backup'+path)+'; fi' for path in paths)+'\nsystemctl daemon-reload')
        # Use the supported local installer with caller-built Agent/CLI and
        # the verified official Core. This proof does not need release download
        # or claim to reverify the independent Bootstrap product.
        core='/opt/xui/cores/xray/26.7.28/xray';api='127.0.0.1:'+str(f['api_port'])
        agent_stage='/run/'+f['resource_tag']+'-agent-source'
        # Root disk is small and prior resources must remain intact. Upload the
        # CLI once and stage Agent input on existing /run; InitNode installs it.
        sftp=c.open_sftp()
        sftp.put(str(Path(a.node_binaries)/'xnode'),'/usr/local/bin/xnode');sftp.chmod('/usr/local/bin/xnode',0o755)
        sftp.put(str(Path(a.node_binaries)/'xnode-agent'),agent_stage)
        sftp.close()
        digest=hashlib.sha256(Path(a.core_binary).read_bytes()).hexdigest()
        preserved_core=vmroot+'/backup'+core
        assert remote(c,'sha256sum '+q(preserved_core)).decode().split()[0]==digest
        remote(c,'/usr/local/bin/xnode init --json --node-id '+q(node_id)+' --agent-binary '+q(agent_stage)+' --service-user root --core-type xray --api-address '+q(api)+' >'+q(vmroot+'/init.json')+'; mkdir -p /opt/xui/cores/xray/26.7.28 /etc/xui/core; ln -s '+q(preserved_core)+' '+q(core)+'; rm -f '+q(agent_stage))
        (out/'node-init.json').write_bytes(remote(c,'cat '+q(vmroot+'/init.json')))
        version=remote(c,q(core)+' version');assert b'26.7.28' in version and b'5ca6f4b' in version;(out/'official-version.txt').write_bytes(version)
        remote(c,'openssl req -x509 -newkey rsa:2048 -nodes -keyout '+q(vmroot+'/key.pem')+' -out '+q(vmroot+'/cert.pem')+' -days 1 -subj /CN=online-proof.invalid -addext subjectAltName=DNS:online-proof.invalid >'+q(vmroot+'/openssl.log')+' 2>&1')
        cert=remote(c,'cat '+q(vmroot+'/cert.pem'));(out/'cert.pem').write_bytes(cert)
        target_script='''import socket,threading,json,sys,time
root,port=sys.argv[1],int(sys.argv[2])
s=socket.socket();s.setsockopt(socket.SOL_SOCKET,socket.SO_REUSEADDR,1);s.bind(('0.0.0.0',port));s.listen()
def run(c,peer):
 try:
  with c:
   b=b''
   while not b.endswith(b'\\n'):b+=c.recv(1)
   with open(root+'/markers.jsonl','a') as f:f.write(json.dumps({'marker':b.decode().strip(),'peer':peer[0],'at':time.time()})+'\\n')
   c.sendall(b)
   while True:
    data=c.recv(1024)
    if not data:break
    c.sendall(data)
 finally:pass
while True:
 c,p=s.accept();threading.Thread(target=run,args=(c,p),daemon=True).start()
'''
        sftp=c.open_sftp()
        with sftp.open(vmroot+'/target.py','w') as file:file.write(target_script)
        sftp.close();remote(c,'nohup python3 '+q(vmroot+'/target.py')+' '+q(vmroot)+' '+str(f['target_port'])+' >'+q(vmroot+'/target.log')+' 2>&1 < /dev/null & echo $! >'+q(vmroot+'/target.pid'))
        for cl,indexes in zip(f['clients'],[f['inbound_ids'][:2],[f['inbound_ids'][2]]]):
            request(base,'POST','/clients',cl)
            request(base,'POST','/clients/'+urllib.parse.quote(cl['id'],safe='')+'/assign',{'node_id':node_id,'inbound_ids':indexes,'enabled':True})
            request(base,'PATCH','/clients/'+urllib.parse.quote(cl['id'],safe='')+'/traffic-policy',{'quota_bytes':100000000000,'enabled':True})
        request(base,'PATCH',f'/nodes/{node_id}/traffic-policy',{'quota_bytes':100000000000,'node_usage_mode':'sum_in_out'})
        ins=[]
        for i,(iid,port) in enumerate(zip(f['inbound_ids'],[*f['vless_ports'],f['hy2_port']])):
            h=i==2
            ins.append({'id':iid,'tag':iid,'protocol':'hysteria2' if h else 'vless','listen':'0.0.0.0','port':port,'default_outbound_id':'direct','protocol_config':{'version':2} if h else {'decryption':'none'},'transport':{'Kind':'hysteria','Hysteria':{'Version':2}} if h else {'Kind':'raw','Raw':{}},'security':{'Kind':'tls','TLS':{'Certificates':[{'CertificateFile':vmroot+'/cert.pem','KeyFile':vmroot+'/key.pem'}]}} if h else {'Kind':'none'}})
        draft={'inbounds':ins,'outbounds':[{'ID':'direct','Tag':'direct','Protocol':'freedom','Freedom':{'domain_strategy':'AsIs','final_rules':[{'action':'allow','network':['tcp'],'port':[{'from':f['target_port'],'to':f['target_port']}],'ip':['127.0.0.0/8']}]}}],'core':{'core_type':'xray','target_version':'26.7.28','api_address':api}}
        request(base,'PATCH',f'/nodes/{node_id}/draft',draft)
        compiled=request(base,'POST',f'/nodes/{node_id}/draft/compile',{})
        save(out/'old-compile.json',compiled)
        sftp=c.open_sftp()
        with sftp.open('/etc/xui/core/config.json','w') as file:file.write(json.dumps(compiled['json']))
        unit='[Unit]\nDescription=Xray Service\nAfter=network.target\n[Service]\nType=simple\nExecStart=/usr/bin/env -u xray.location.confdir -u XRAY_LOCATION_CONFDIR -- '+core+' run -config /etc/xui/core/config.json\nRestart=on-failure\n[Install]\nWantedBy=multi-user.target\n'
        with sftp.open('/etc/systemd/system/xray.service','w') as file:file.write(unit)
        sftp.close();remote(c,'systemctl daemon-reload; systemctl start xray xnode-agent')
        save(out/'old-push-task.json',task(base,request(base,'POST',f'/nodes/{node_id}/push',{})))
        assert cli('old-flag')==[];s=snapshot('old-flag');assert s['xray_online']['error']=='xray_online.not_enabled',s['xray_online']
        stop();start(a.binary,'new-compiler')
        unavailable('old-flag-dashboard','xray_online.not_enabled')
        save(out/'new-compile.json',request(base,'POST',f'/nodes/{node_id}/draft/compile',{}))
        save(out/'new-push-task.json',task(base,request(base,'POST',f'/nodes/{node_id}/push',{})))
        record('enabled-empty',[])
        # Official client configs use the same explicit credentials and ports.
        def start_official_clients():
            for i,port in enumerate([*f['vless_ports'],f['hy2_port']]):
                cl=f['clients'][0 if i<2 else 1];h=i==2
                outbound={'protocol':'hysteria','settings':{'version':2,'address':profile['host'],'port':port},'streamSettings':{'network':'hysteria','security':'tls','hysteriaSettings':{'version':2,'auth':cl['hy2_auth']},'tlsSettings':{'serverName':'online-proof.invalid','certificates':[{'usage':'verify','certificate':cert.decode().splitlines()}]}}} if h else {'protocol':'vless','settings':{'vnext':[{'address':profile['host'],'port':port,'users':[{'id':cl['vless_uuid'],'encryption':'none'}]}]},'streamSettings':{'network':'raw','security':'none'}}
                config={'log':{'loglevel':'warning'},'inbounds':[{'listen':'127.0.0.1','port':f['socks_ports'][i],'protocol':'socks','settings':{'auth':'noauth'}}],'outbounds':[outbound]}
                path=out/('official-client-'+str(i)+'.json');save(path,config)
                log=open(out/('official-client-'+str(i)+'.log'),'ab');logs.append(log)
                proc=subprocess.Popen([str(Path(a.core_binary).resolve()),'run','-config',str(path)],stdout=log,stderr=subprocess.STDOUT);clients.append(proc)
            time.sleep(1)
        start_official_clients()
        def open_flows(phase):
            markers=[m+':'+phase for m in f['markers']]
            for i,marker in enumerate(markers):flows.append(socks(f['socks_ports'][i],'127.0.0.1',f['target_port'],marker))
            raw=remote(c,'cat '+q(vmroot+'/markers.jsonl'));(out/'target-markers.jsonl').write_bytes(raw)
            assert all(x in raw.decode() for x in markers)
            (out/'flow-sockets.txt').write_bytes(remote(c,'ss -tnp; ss -unp'))
        open_flows('initial')
        before=remote(c,'systemctl show xray --property=MainPID; sha256sum /etc/xui/core/config.json; journalctl -u xnode-agent --no-pager -n 10')
        record('two-identities',[x['id'] for x in f['clients']])
        stat=remote(c,q(core)+' api statsonline --server='+q(api)+' -email '+q(f['clients'][0]['xray_user_stat_identity']));(out/'same-source-ip-count.json').write_bytes(stat);assert json.loads(stat)['stat']['value']==1
        flows[0].close();record('one-c1-flow',[x['id'] for x in f['clients']])
        flows[1].close();record('only-c2',[f['clients'][1]['id']])
        flows[2].close();save(out/'initial-flow-lifecycle.json',[{'started':x.started,'closed':x.closed,'heartbeat_roundtrips':x.beats} for x in flows]);flows=[];record('closed-empty',[])
        (out/'read-window-before.txt').write_bytes(before)
        (out/'read-window-after.txt').write_bytes(remote(c,'systemctl show xray --property=MainPID; sha256sum /etc/xui/core/config.json; journalctl -u xnode-agent --no-pager -n 10'))
        # Make the actual Core unavailable without touching its official
        # bytes: this run owns the symlink. The original tick's real failure
        # latches blocked, so default polling can preserve the failed segment.
        remote(c,'mv '+q(core)+' '+q(core+'.online-proof-offline')+'; systemctl stop xray')
        try:unavailable('core-failure')
        finally:remote(c,'mv '+q(core+'.online-proof-offline')+' '+q(core)+'; systemctl start xray')
        save(out/'recovery-push-task.json',task(base,request(base,'POST',f'/nodes/{node_id}/push',{})))
        # Existing owner may recover on its original tick after an RPC error.
        # This is logged separately from online reads and never called by them.
        wait(lambda:snapshot('rpc-recovered')['xray_online']['error'] is None,30)
        open_flows('before-restart');record('before-restart-nonempty',[x['id'] for x in f['clients']])
        old_generation=generation('before-restart')
        remote(c,'systemctl stop xnode-agent; systemctl restart xray')
        new_generation=generation('after-restart');assert new_generation['boot_id']!=old_generation['boot_id']
        assert cli('new-core-before-owner')==[]
        for flow in flows:flow.close()
        save(out/'restart-old-flow-lifecycle.json',[{'started':x.started,'closed':x.closed,'heartbeat_roundtrips':x.beats} for x in flows]);flows=[]
        remote(c,'systemctl start xnode-agent')
        wait(lambda:snapshot('new-generation-empty')['xray_online']['error'] is None,30)
        record('new-generation-empty',[])
        for proc in clients:proc.terminate();proc.wait(timeout=10)
        clients.clear();start_official_clients()
        open_flows('after-restart');record('new-generation-flows',[x['id'] for x in f['clients']])
        for flow in flows:flow.close()
        save(out/'restart-new-flow-lifecycle.json',[{'started':x.started,'closed':x.closed,'heartbeat_roundtrips':x.beats} for x in flows]);flows=[]
        final=record('final-empty',[])
        # Freeze the external target only through this new center's normal
        # metadata API. GET/readback cannot trigger SSH or overwrite this raw.
        request(base,'PATCH',f'/nodes/{node_id}',{'host':'127.0.0.1','ssh_port':1});stop()
        with sqlite3.connect(db) as conn:received,raw=conn.execute('SELECT received_at,raw FROM node_observations WHERE node_id=?',(node_id,)).fetchone()
        save(out/'reopen-oracle.json',{'received_at':received,'online':json.loads(raw)['data']['xray_online']})
        start(a.binary,'reopen');reopened=detail();save(out/'reopened-http.json',reopened)
        assert reopened['observation']['received_at']==received
        browser('reopen',[],mode='reopen')
        read_before=database_image(db);save(out/'read-window-before-db.json',read_before)
        with sqlite3.connect(db) as conn:conn.execute('UPDATE node_observations SET received_at=? WHERE node_id=?',('actual-invalid-read-time',node_id))
        try:browser('read-failure',[],mode='failure')
        finally:
            with sqlite3.connect(db) as conn:conn.execute('UPDATE node_observations SET received_at=? WHERE node_id=?',(received,node_id))
        with sqlite3.connect(db) as conn:assert conn.execute('SELECT received_at,raw FROM node_observations WHERE node_id=?',(node_id,)).fetchone()==(received,raw)
        read_after=database_image(db);assert read_after==read_before;save(out/'read-window-after-db.json',read_after)
        save(out/'result.json',{'node_id':node_id,'alias':f['alias'],'states':['old-not-enabled','enabled-empty','two-identities','one-c1-flow','only-c2','closed-empty','real-Core-failure-recovery','new-generation-empty','new-generation-flows','final-empty','same-DB-key-new-process-browser','real-read-failure-explicit-recovery'],'default_poll_seconds':30,'background':'original 5s Node metering and 30s central polling continue; all browser calls GET','vm_backup':vmroot+'/backup','secrets':'restricted local only'})
        print('Production evidence:',out,flush=True)
    finally:
        for flow in flows:flow.close()
        for proc in clients:
            if proc.poll() is None:proc.terminate();proc.wait(timeout=10)
        stop()
        for log in logs:log.close()
        if backup is not None:
            # Keep this run's new resources too. Restore exact original paths.
            remote(c,'systemctl stop xnode-agent xray 2>/dev/null || true; if [ -f '+q(vmroot+'/target.pid')+' ]; then kill "$(cat '+q(vmroot+'/target.pid')+')"; fi; mkdir -p '+q(vmroot+'/completed'))
            for path in backup:
                remote(c,'if [ -e '+q(path)+' ]; then mkdir -p '+q(vmroot+'/completed'+str(Path(path).parent))+'; mv '+q(path)+' '+q(vmroot+'/completed'+path)+'; fi; if [ -e '+q(vmroot+'/backup'+path)+' ]; then mv '+q(vmroot+'/backup'+path)+' '+q(path)+'; fi')
            restored_manifest=remote(c,manifest_command);(out/'vm-restored-before-start.sha256').write_bytes(restored_manifest);assert restored_manifest==original_manifest
            remote(c,'rm -f '+q('/run/'+f['resource_tag']+'-agent-source')+' '+q(vmroot+'/completed/usr/local/bin/xnode')+' '+q(vmroot+'/completed/usr/local/bin/xnode-agent')+'; systemctl daemon-reload; systemctl start xray xnode-agent')
            (out/'vm-restored.txt').write_bytes(remote(c,'systemctl show xray xnode-agent --property=ActiveState,MainPID; sha256sum /usr/local/bin/xnode /usr/local/bin/xnode-agent; ss -lntup'))
        c.close()

if __name__=='__main__':main()
