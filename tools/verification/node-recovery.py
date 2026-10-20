#!/usr/bin/env python3
"""Normal Node recovery proof; external input/oracle stay read-only.

Directly reuses the existing controller-recovery Proof's small command,
HTTP/Task, namespace upload, SQLite read and process helpers. There is no
Controller restore/Docker/CA matrix here. Official Core and client are real;
only service management is isolated from preserved host units.
"""
import argparse, base64, gzip, datetime as dt, hashlib, importlib.util, io, json, os
import pathlib, shlex, socket, sqlite3, tarfile, subprocess, threading, time, traceback
import urllib.request, urllib.error, urllib.parse, uuid
from http.server import BaseHTTPRequestHandler, ThreadingHTTPServer
import paramiko

REPO=pathlib.Path(__file__).resolve().parents[2]
spec=importlib.util.spec_from_file_location('original_controller_proof',REPO/'tools/verification/controller-recovery.py')
original=importlib.util.module_from_spec(spec);spec.loader.exec_module(original)
wait_for=original.wait_for;stamp=original.stamp;sha=original.sha
REMOTE='/var/tmp/xui-node-recovery/worker-pm14-2139'
FIXTURE_SOURCE='package main\nimport("os";"github.com/wcyws/xui/internal/node/state/core";"github.com/wcyws/xui/internal/node/cert";"github.com/wcyws/xui/internal/node/install")\nfunc main(){if os.Args[1]=="--bind"{if err:=install.NewUnitInstaller().BindXrayService(os.Args[2],os.Args[3]);err!=nil{panic(err)};return};db,err:=core.OpenStateDB(os.Args[1]);if err!=nil{panic(err)};defer db.Close();err=cert.NewCertificateInstaller(core.NewMetaRepository(db)).InstallCertificateFiles(cert.InstallCertificateInput{ProfileID:os.Args[2],ExpectedDomains:[]string{os.Args[3]},CertificatePath:os.Args[4],PrivateKeyPath:os.Args[5],TargetCertificatePath:os.Args[6],TargetPrivateKeyPath:os.Args[7],Recovery:&cert.InstallationRecovery{}});if err!=nil{panic(err)}}\n'

F11_SOURCE='package main\nimport("context";"encoding/json";"os";"time";"github.com/wcyws/xui/internal/controller/app";"github.com/wcyws/xui/internal/controller/telemetry";store "github.com/wcyws/xui/internal/controller/store/traffic")\nfunc main(){ctx:=context.Background();raw,err:=os.ReadFile(os.Args[2]);if err!=nil{panic(err)};ob,err:=telemetry.ParseNodeSnapshot(raw);if err!=nil||ob.Traffic.Error!=nil{panic("original traffic observation unavailable")};db,err:=app.OpenControllerDB(ctx,app.ControllerConfig{DatabasePath:os.Args[1],DatabaseBusyTimeout:time.Second});if err!=nil{panic(err)};defer db.Close();r:=store.NewContributionRepository(db);before,err:=r.GetClientLedger(ctx,os.Args[3]);if err!=nil{panic(err)};result,err:=r.IngestClientContributions(ctx,ob.Traffic.Value);if err!=nil{panic(err)};after,err:=r.GetClientLedger(ctx,os.Args[3]);if err!=nil{panic(err)};if err=json.NewEncoder(os.Stdout).Encode(map[string]any{"before":before,"ingest":result,"after":after});err!=nil{panic(err)}}\n'

class Proof(original.Proof):
    def __init__(self,args):
        self.args=args;self.input_path=pathlib.Path(args.input).resolve();self.oracle_path=pathlib.Path(args.oracle).resolve()
        self.f=json.loads(self.input_path.read_text());self.oracle=json.loads(self.oracle_path.read_text())
        if self.f['scenario']!=self.oracle['scenario']:raise ValueError('input/oracle scenario differs')
        self.out=pathlib.Path(args.out).resolve();self.out.mkdir(mode=0o700,parents=True,exist_ok=False)
        self.remote=self.f['remote_root'].rstrip('/')
        if self.remote!=REMOTE and self.remote!='/var/tmp/xui-node-recovery/pm14-2139':raise ValueError('use the assigned role-owned remote root')
        self.executions=[];self.record_lock=threading.Lock();self.processes=[];self.hosts=[];self.admin=None;self.keeper=None
        self.binary=pathlib.Path(args.binary).resolve();self.base='http://127.0.0.1:'+str(self.f['http_port']);self.database=self.out/'controller.db'
        self.key=pathlib.Path(self.f['codec_key_file']).resolve()
        self.save('input.json',self.f);self.save('oracle.json',self.oracle)
        (self.out/'proof-source.py').write_text(pathlib.Path(__file__).read_text())
        (self.out/'browser-source.mjs').write_text((REPO/'tools/verification/node-recovery.browser.mjs').read_text())
        (self.out/'original-controller-source.py').write_text((REPO/'tools/verification/controller-recovery.py').read_text())
        (self.out/'adapter-source.go').write_text((REPO/'tools/client-observation-proof/node_runtime.go').read_text())
        self.save('source-binding.json',{name:sha(self.out/name) for name in ['proof-source.py','browser-source.mjs','original-controller-source.py','adapter-source.go']})
        self.command(['git','rev-parse','HEAD','HEAD^{tree}'],'actual-product-source')
        self.command(['go','version','-m',str(self.binary),str(pathlib.Path(args.xnode).resolve()),str(pathlib.Path(args.agent).resolve())],'actual-product-build-info')
        self.save('sealed-inputs.json',{'input_sha256':sha(self.input_path),'oracle_sha256':sha(self.oracle_path)})
        self.replacement_storage=self.remote+'/storage-'+uuid.uuid4().hex[:10]
        self.save('resource-reservation.json',{'at':stamp(),'owner':self.f['owner'],'roots':{h:self.remote for h in [self.f['source_host'],self.f['replacement_host']]},'ports':{'ssh':self.f['remote_ssh_port'],'range':self.f['remote_port_range']},'preserve':'normal Agent/Core/canonical config/units/PEM/keys/ACME/counter-source/x-ui443/DNS/old backups; private mount namespaces only','Docker':False,'replacement_disk_storage':self.replacement_storage})

    def http(self,method,path,name,value=None,data=None,headers=None,expected=200):
        # Direct original helper adaptation: full Node packages traverse a
        # real WAN SSH upload during preflight, so observe that one request
        # for up to 3600 seconds. Measured full WAN transfers have exceeded
        # 900 seconds. This observes one request and never retries it.
        headers=dict(headers or {})
        if value is not None:data=json.dumps(value).encode();headers['Content-Type']='application/json'
        request=urllib.request.Request(self.base+path,data=data,method=method,headers=headers)
        try:
            with urllib.request.urlopen(request,timeout=3600) as response:code,raw=response.status,response.read()
        except urllib.error.HTTPError as error:code,raw=error.code,error.read()
        (self.out/(name+'.json')).write_bytes(raw);self.record({'name':name,'method':method,'path':path,'http_status':code})
        if code!=expected:raise AssertionError(name+': HTTP '+str(code)+'; original response retained')
        value=json.loads(raw)
        if expected<400 and not value.get('ok'):raise AssertionError(name+': unsuccessful envelope')
        return value.get('data',value)

    def upload(self,relative,data,mode=0o600):
        path=self.remote+'/'+relative;target='/proc/'+str(self.keeper)+'/root'+path
        with self.admin.open_sftp() as sftp:
            with sftp.file(target,'wb') as file:
                # The original helper's transfer is unchanged except for
                # pipelining, needed for the observed WAN round-trip latency.
                file.set_pipelined(True);file.write(data)
            sftp.chmod(target,mode)
        self.record({'name':'upload '+relative,'target_in_namespace':path,'bytes':len(data),'sha256':hashlib.sha256(data).hexdigest()})

    def connect_admin(self,replacement=False):
        client=paramiko.SSHClient();client.set_missing_host_key_policy(paramiko.AutoAddPolicy())
        if replacement:
            p=json.loads(pathlib.Path(self.args.replacement_authorization).read_text())
            client.connect(p['ssh_host'],username=p['ssh_user'],key_filename=p['ssh_private_key'],look_for_keys=False,allow_agent=False,timeout=15)
            host=p['ssh_host']
        else:
            p=json.loads(pathlib.Path(self.args.node_profile).read_text())
            client.connect(p['host'],port=p.get('ssh_port') or 22,username=p['username'],password=p['password'],look_for_keys=False,allow_agent=False,timeout=15)
            host=p['host']
        # Keep the operator's independent administration channel observable
        # while the normal product uploads the full package over its own pool.
        client.get_transport().set_keepalive(15)
        return client,host

    def prepare_node(self,replacement=False):
        self.admin,self.node_host=self.connect_admin(replacement)
        label='replacement' if replacement else 'source'
        self.api_port,self.inbound_port=self.f['remote_port_range'][:2]
        ports=[self.f['remote_ssh_port'],*self.f['remote_port_range']]
        regex=':('+'|'.join(map(str,ports))+')$'
        self.remote_command('set -eu\nss -H -lntp\nsystemctl show xnode-agent.service xray.service --property=MainPID --property=ActiveState\nsha256sum /etc/xui/agent/config.json\ndf -Pk /var/tmp\nfree -b',label+'-host-before')
        output=self.remote_command('ss -H -lnt | awk '+shlex.quote('$4 ~ /'+regex+'/ {print}'),label+'-owned-port-check')
        if output.strip():raise RuntimeError('assigned ports already in use; preserve originals')
        token=uuid.uuid4().hex[:10];pidfile=self.remote+'/namespace-'+token+'.pid'
        if replacement:
            self.remote_command('install -d -m 0700 '+shlex.quote(self.replacement_storage),label+'-own-disk-storage')
            keeper='mount --bind '+shlex.quote(self.replacement_storage)+' '+shlex.quote(self.remote)+'; exec sleep infinity'
        else:keeper='mount -t tmpfs -o size=512m,mode=0700 tmpfs '+shlex.quote(self.remote)+'; exec sleep infinity'
        self.remote_command('set -eu\nmkdir -p '+shlex.quote(self.remote)+'\nnohup unshare --mount --propagation private /bin/sh -ec '+shlex.quote(keeper)+' >'+self.remote+'/namespace-'+token+'.log 2>&1 </dev/null & echo $! >'+pidfile,label+'-owned-namespace')
        self.keeper=int(self.remote_command('cat '+pidfile,label+'-namespace-pid'))
        self.hosts.append({'admin':self.admin,'host':self.node_host,'keeper':self.keeper,'label':label,'pidfile':pidfile})
        self.remote_command('set -eu\nmountpoint -q '+self.remote+'\nmkdir -p '+ ' '.join(self.remote+'/'+x for x in ['bin','var','etc-xui/agent','units','service','fixture']),label+'-namespace-storage',namespace=True)
        for name,path in [('xnode',self.args.xnode),('xnode-agent',self.args.agent),('xray',self.args.core),('cert-fixture',self.args.cert_fixture)]:
            raw=pathlib.Path(path).read_bytes();self.upload('bin/'+name+'.gz',gzip.compress(raw,compresslevel=1))
            digest=self.remote_command('gzip -dc '+self.remote+'/bin/'+name+'.gz >'+self.remote+'/bin/'+name+'\nchmod 755 '+self.remote+'/bin/'+name+'\nsha256sum '+self.remote+'/bin/'+name+'\nrm -- '+self.remote+'/bin/'+name+'.gz',label+'-prepare-exact-'+name,namespace=True)
            assert digest.decode().split()[0]==hashlib.sha256(raw).hexdigest()

        if not replacement:
            self.command(['ssh-keygen','-q','-t','ed25519','-N','','-f',str(self.out/'node-ssh-key')],'own-ssh-key')
            credential=self.http('POST','/api/v1/credentials','create-credential',value={'name':self.f['credential_name'],'type':'private_key','username':'root','secret':(self.out/'node-ssh-key').read_text()})
            self.credential_id=credential['id']
            node=self.http('POST','/api/v1/nodes','create-node',value={'alias':self.f['node_alias'],'host':self.node_host,'port':self.f['remote_ssh_port'],'credential':self.credential_id})
            self.node_id=node['ID'];self.client_id=str(uuid.uuid4());self.client_uuid=str(uuid.uuid4());self.hy2_auth=uuid.uuid4().hex
            self.save('fixture-identities.json',{'node_id':self.node_id,'client_id':self.client_id,'client_uuid':self.client_uuid,'credential_id':self.credential_id})
        self.upload('authorized_keys',(self.out/'node-ssh-key.pub').read_bytes())
        self.remote_command('ssh-keygen -q -t ed25519 -N \'\' -f '+self.remote+'/host_key',label+'-own-host-key',namespace=True)
        cfg={'traffic_interval':'1s','state_db_path':self.remote+'/var/state.db','ipc_socket_path':self.remote+'/agent.sock','core':{'type':'xray','api_address':'127.0.0.1:'+str(self.api_port)}}
        self.upload('etc-xui/agent/config.json',json.dumps(cfg).encode())
        initial={'log':{'loglevel':'warning'},'api':{'tag':'api','services':['HandlerService','StatsService']},'stats':{},'inbounds':[{'tag':'api-in','listen':'127.0.0.1','port':self.api_port,'protocol':'dokodemo-door','settings':{'address':'127.0.0.1'}}],'outbounds':[{'tag':'prepared-direct','protocol':'freedom'}],'routing':{'rules':[{'type':'field','inboundTag':['api-in'],'outboundTag':'api'}]}}
        self.upload('var/active.json',json.dumps(initial).encode())
        argv=['/usr/bin/env','-u','xray.location.confdir','-u','XRAY_LOCATION_CONFDIR','--',self.remote+'/bin/xray','run','-config',self.remote+'/var/active.json']
        self.upload('service/loaded.json',json.dumps(argv).encode())
        self.upload('units/xray.service',('[Unit]\nDescription=Owned Node recovery Core\n[Service]\nType=simple\nExecStart='+shlex.join(argv)+'\n').encode())
        self.upload('units/xnode-agent.service',('[Unit]\nDescription=Owned Node recovery Agent\nWants=xray.service\nAfter=xray.service\n[Service]\nType=simple\nExecStart='+self.remote+'/bin/xnode-agent\n').encode())
        source=(self.out/'adapter-source.go').read_text().split('const script = `',1)[1].split('`',1)[0]
        # Reuse the real-Core service adapter; add the actual Agent lifecycle
        # and immutable observations of each first configuration at start.
        extension='''
if Path(sys.argv[0]).name=='systemctl' and 'xnode-agent.service' in a:
 pfile=r/'agent.pid'
 old=int(pfile.read_text()) if pfile.exists() else 0
 def alive(p):
  f=Path('/proc/%d/stat'%p)
  return p>0 and f.exists() and not f.read_text().split(') ')[1].startswith('Z')
 if a[0]=='show':
  if '--property=FragmentPath' in a: print('FragmentPath=/etc/systemd/system/xnode-agent.service\\nDropInPaths=')
  elif '--value' in a: print(old if alive(old) else 0)
  else: print('MainPID=%d'%(old if alive(old) else 0))
 elif a[0]=='stop':
  if alive(old):
   os.kill(old,signal.SIGTERM)
   for n in range(1000):
    if not alive(old):break
    time.sleep(.01)
   if alive(old):sys.exit(19)
  pfile.write_text('0')
  with (r/'agent-lifecycle.jsonl').open('a') as f:f.write(json.dumps({'event':'stopped','old_pid':old,'at_ns':time.time_ns()})+'\\n')
 elif a[0]=='start':
  if alive(old):sys.exit(0)
  # Match the original unit's dependency: Core may start first, so the
  # product must have installed its current filtered startup file already.
  if not pid():subprocess.run([sys.argv[0],'start','xray.service'],check=True)
  root=r.parent
  log=(r/'agent.log').open('ab')
  process=subprocess.Popen([str(root/'bin/xnode-agent')],stdout=log,stderr=log,start_new_session=True)
  pfile.write_text(str(process.pid))
  for n in range(1000):
   if process.poll() is not None:sys.exit(18)
   if (root/'agent.sock').is_socket():break
   time.sleep(.01)
  with (r/'agent-lifecycle.jsonl').open('a') as f:f.write(json.dumps({'event':'started','pid':process.pid,'at_ns':time.time_ns()})+'\\n')
 else:sys.exit(17)
 sys.exit(0)
'''
        source=source.replace("elif cmd=='start':", "elif cmd=='start':\n if (r/'fail-next-core-start').exists():\n  (r/'fail-next-core-start').unlink();sys.exit(29)")
        source=source.replace("if Path(sys.argv[0]).name=='busctl':",extension+"\nif Path(sys.argv[0]).name=='busctl':")
        source=source.replace("argv=json.loads((r/'loaded.json').read_text());log=", "\n (r/('core-start-%d.json'%time.time_ns())).write_bytes((r.parent/'var/active.json').read_bytes())\n argv=json.loads((r/'loaded.json').read_text());log=")
        for name in ['systemctl','busctl']:self.upload('bin/'+name,source.encode(),0o755)
        env='export PATH='+shlex.quote(self.remote+'/bin:/usr/local/sbin:/usr/local/bin:/usr/sbin:/usr/bin:/sbin:/bin')+'\nexport XUI_PUSH_SERVICE_ROOT='+shlex.quote(self.remote+'/service')+'\nexport XUI_PUSH_API=127.0.0.1:'+str(self.api_port)+'\n'
        # OpenSSH's ordinary SFTP subsystem is used directly, with exec
        # commands forced only to inherit this exact private namespace env.
        sshcommand='#!/bin/sh\n'+env+'printf \'%s\\n\' "$SSH_ORIGINAL_COMMAND" >>'+self.remote+'/ssh-commands.log\nexec /bin/sh -c "$SSH_ORIGINAL_COMMAND"\n'
        self.upload('ssh-command',sshcommand.encode(),0o755)
        config='Port '+str(self.f['remote_ssh_port'])+'\nListenAddress 0.0.0.0\nHostKey '+self.remote+'/host_key\nPidFile '+self.remote+'/sshd.pid\nAuthorizedKeysFile '+self.remote+'/authorized_keys\nPermitRootLogin yes\nPasswordAuthentication no\nPubkeyAuthentication yes\nUsePAM no\nStrictModes no\nSubsystem sftp internal-sftp\nForceCommand '+self.remote+'/ssh-command\n'
        # ForceCommand must preserve SFTP too; ssh-command dispatches the
        # standard installed sftp-server instead of interpreting its name.
        sshcommand=sshcommand.replace('exec /bin/sh -c', 'if [ "$SSH_ORIGINAL_COMMAND" = "internal-sftp" ]; then exec /usr/lib/openssh/sftp-server; fi\nexec /bin/sh -c')
        self.upload('ssh-command',sshcommand.encode(),0o755);self.upload('sshd_config',config.encode())
        setup='#!/bin/sh\nset -eu\nmount --bind '+self.remote+'/etc-xui /etc/xui\nmount --bind '+self.remote+'/units /etc/systemd/system\n'+env+'xnode init -node-id '+self.node_id+' -root '+self.remote+'/init -state-db '+self.remote+'/var/state.db -agent-binary '+self.remote+'/bin/xnode-agent -dry-run -json >'+self.remote+'/init.json\n'
        if not replacement:
            self.command(['openssl','req','-x509','-newkey','ec','-pkeyopt','ec_paramgen_curve:P-256','-nodes','-days','7','-subj','/CN='+self.f['tls_hostname'],'-addext','subjectAltName=DNS:'+self.f['tls_hostname'],'-keyout',str(self.out/'fixture.key'),'-out',str(self.out/'fixture.pem')],'owned-tls-fixture')
            self.upload('fixture/leaf.pem',(self.out/'fixture.pem').read_bytes());self.upload('fixture/leaf.key',(self.out/'fixture.key').read_bytes())
            setup+=self.remote+'/bin/cert-fixture '+self.remote+'/var/state.db '+shlex.quote(self.f['profile_id'])+' '+shlex.quote(self.f['tls_hostname'])+' '+self.remote+'/fixture/leaf.pem '+self.remote+'/fixture/leaf.key '+self.remote+'/var/installed.pem '+self.remote+'/var/installed.key\n'
        setup+=self.remote+'/bin/cert-fixture --bind '+self.remote+'/bin/xray '+self.remote+'/var/active.json\n'
        setup+='systemctl start xray.service\nsystemctl start xnode-agent.service\nnohup /usr/sbin/sshd -D -e -f '+self.remote+'/sshd_config >'+self.remote+'/sshd.log 2>&1 </dev/null & echo $! >'+self.remote+'/sshd-launch.pid\n'
        self.upload('start-runtime',setup.encode(),0o755)
        self.remote_command(self.remote+'/start-runtime',label+'-start-real-Agent-Core',namespace=True)
        wait_for(lambda:self.remote_command('test -S '+self.remote+'/agent.sock && echo ready',label+'-socket-ready',namespace=True,check=False).strip()==b'ready',20,'real Agent socket')
        marker_source="import json,time\nfrom http.server import BaseHTTPRequestHandler,ThreadingHTTPServer\nclass Marker(BaseHTTPRequestHandler):\n def do_POST(self):\n  body=self.rfile.read(int(self.headers['Content-Length']));response=b'R'*"+str(self.f['response_bytes'])+"\n  with open("+repr(self.remote+'/fixture/markers.jsonl')+",'a') as log:log.write(json.dumps({'path':self.path,'request_bytes':len(body),'response_bytes':len(response),'at_ns':time.time_ns()})+'\\n')\n  self.send_response(200);self.send_header('Content-Length',str(len(response)));self.end_headers();self.wfile.write(response)\n def log_message(self,*args):pass\nThreadingHTTPServer(('127.0.0.1',"+str(self.f['remote_port_range'][2])+"),Marker).serve_forever()\n"
        self.upload('fixture/marker.py',marker_source.encode())
        self.remote_command('nohup python3 '+self.remote+'/fixture/marker.py >'+self.remote+'/fixture/marker.stdout 2>'+self.remote+'/fixture/marker.stderr </dev/null & echo $! >'+self.remote+'/fixture/marker.pid',label+'-owned-marker',namespace=True)
        self.save(label+'-preparation-boundary.json',{'host':self.node_host,'namespace_pid':self.keeper,'root':self.remote,'bootstrap_claim':False,'official_core':sha(self.args.core),'actual_Agent':sha(self.args.agent),'service_management':'isolated adapter controlling actual Core and Agent; no host systemd writes','TLS_fixture':'own local test certificate, no public-CA claim'})

    def prepare_center(self):
        self.http('POST','/api/v1/clients','create-client',value={'id':self.client_id,'name':self.f['client_name'],'email':self.client_id+'@node-recovery.test','vless_uuid':self.client_uuid,'hy2_auth':self.hy2_auth,'xray_user_stat_identity':self.client_id+'@stats.test'})
        self.fixed_policy={'kind':'fixed','first_reset_at':(dt.datetime.now(dt.timezone.utc)+dt.timedelta(seconds=self.f['first_reset_offset_seconds'])).isoformat().replace('+00:00','Z'),'interval_seconds':self.f['fixed_interval_seconds']}
        self.http('PATCH','/api/v1/nodes/'+self.node_id+'/traffic-policy','set-A',value={'quota_bytes':self.f['a_quota_bytes'],'node_usage_mode':'sum_in_out','reset_policy':self.fixed_policy})
        self.http('PATCH','/api/v1/clients/'+self.client_id+'/traffic-policy','set-B',value={'quota_bytes':self.f['b_quota_bytes'],'enabled':True})
        self.http('POST','/api/v1/clients/'+self.client_id+'/assign','set-Binding',value={'node_id':self.node_id,'inbound_ids':['node-recovery-in'],'enabled':True})
        self.traffic_host='127.0.0.1';self.marker_port=self.f['remote_port_range'][2]
        self.draft={'core':{'core_type':'xray','target_version':'26.7.28','api_address':'127.0.0.1:'+str(self.api_port)},'inbounds':[{'id':'node-recovery-in','tag':self.f['inbound_tag'],'protocol':'vless','listen':'0.0.0.0','port':self.inbound_port,'default_outbound_id':'node-recovery-direct','protocol_config':{'decryption':'none'},'transport':{'Kind':'raw','Raw':{}},'security':{'Kind':'tls','TLS':{'ServerName':self.f['tls_hostname'],'Certificates':[{'certificateFile':self.remote+'/var/installed.pem','keyFile':self.remote+'/var/installed.key','oneTimeLoading':True}]}}}],'outbounds':[{'id':'node-recovery-direct','tag':self.f['outbound_tag'],'protocol':'freedom','freedom':{'domain_strategy':'UseIPv4'}}],'raw_patch':{'present':True,'value':{'log':{'loglevel':'warning'},'outbounds':[{'tag':self.f['outbound_tag'],'protocol':'freedom','settings':{'domainStrategy':'UseIPv4','finalRules':[{'action':'allow','network':'tcp','ip':[self.traffic_host+'/32']}]}}]}}}
        self.http('PATCH','/api/v1/nodes/'+self.node_id+'/draft','save-Draft',value=self.draft)
        self.http('POST','/api/v1/nodes/'+self.node_id+'/draft/compile','compile-Draft',value={})
        pushed=self.http('POST','/api/v1/nodes/'+self.node_id+'/push','normal-Push',value={},expected=202);result=self.task(pushed,'normal-Push-result')
        if result['status']!='succeeded':raise AssertionError('normal Push did not succeed')
        self.save('materialized-input.json',{'node_id':self.node_id,'client_id':self.client_id,'credential_id':self.credential_id,'fixed_policy':self.fixed_policy,'source_host':self.node_host})
        self.start_client()

    def prepare_nodes(self):
        # Both management foundations precede the business/reset fixture.
        # WAN binary preparation must not consume its fixed reset interval.
        self.prepare_node()
        source=self.hosts[-1]
        self.prepare_node(replacement=True)
        self.prepared_replacement=self.hosts[-1]
        self.admin,self.node_host,self.keeper=source['admin'],source['host'],source['keeper']

    def browser(self,mode):
        # Chrome's POSIX singleton socket must fit sun_path. Keep its fresh
        # profile/temp files in a short private directory inside this assigned
        # checkout, rather than the longer evidence run directory.
        temporary=REPO/'.local/nr';temporary.mkdir(mode=0o700,parents=True,exist_ok=True)
        self.command(['node',str(self.out/'browser-source.mjs'),'--input',str(self.input_path),'--oracle',str(self.oracle_path),'--out',str(self.out),'--base',self.base,'--mode',mode,'--module',str(pathlib.Path(self.args.playwright_module).resolve()),'--chrome',self.args.chrome],'browser-'+mode,env={'TMPDIR':str(temporary)})

    def certificate_wait_input(self):
        root=self.remote+'/var/certificates';profile=hashlib.sha256(self.f['profile_id'].encode()).hexdigest()
        self.remote_command('mkdir -p '+root+'/client/dnsapi '+root+'/'+profile+'/acme/state '+root+'/'+profile+'/acme/certs', 'owned-cert-directories',namespace=True)
        for rel in ['acme.sh','dnsapi/dns_cf.sh','LICENSE.md']:
            self.upload('var/certificates/client/'+rel,(pathlib.Path('/work/xui/reference_projects/acmesh-autonomy-20260912')/rel).read_bytes())
        ca='https://127.0.0.1:'+str(self.f['remote_port_range'][6])+'/directory'
        # Use the fixed client's real offline primitives in the exact profile
        # workspace selected by ACMEClient.Generate. These are independent
        # controlled private inputs, with no account registration/CA response.
        common=['sh',root+'/client/acme.sh','--home',root+'/client','--config-home',root+'/'+profile+'/acme/state','--cert-home',root+'/'+profile+'/acme/certs','--server',ca]
        self.remote_command('set -eu\numask 077\n'+shlex.join(common+['--create-account-key','--accountkeylength','ec-256'])+'\n'+shlex.join(common+['--create-domain-key','--domain',self.f['tls_hostname'],'--keylength','ec-256']),'fixed-client-offline-private-inputs',namespace=True)
        find="import pathlib,json\nr=pathlib.Path("+repr(root+'/'+profile+'/acme')+")\nprint(json.dumps([str(p) for p in sorted(r.rglob('*')) if p.is_file()]))\n"
        self.private_paths=json.loads(self.remote_command('python3 -c '+shlex.quote(find),'offline-private-paths',namespace=True))
        assert any(p.endswith('/account.key') for p in self.private_paths)
        assert any(p.endswith('/'+self.f['tls_hostname']+'.key') for p in self.private_paths)
        assert any(p.endswith('/'+self.f['tls_hostname']+'.conf') for p in self.private_paths)
        policy={'profile_id':self.f['profile_id'],'node_id':self.node_id,'hostname':self.f['tls_hostname'],'provider_id':'own-wait-input','zone_id':'own-fixture-zone','token':'own-fixture-token-not-live','ca_directory':ca,'certificate_path':self.remote+'/var/installed.pem','private_key_path':self.remote+'/var/installed.key'}
        self.upload('fixture/policy.json',json.dumps(policy).encode());self.upload('fixture/profile.json',json.dumps({'profile_id':self.f['profile_id']}).encode())
        env='PATH='+self.remote+'/bin:/usr/bin:/bin '
        self.remote_command(env+'xnode cert policy apply --json < '+self.remote+'/fixture/policy.json','normal-cert-policy',namespace=True)
        # A TCP input deliberately withholds the TLS handshake. The real
        # pinned acme.sh process waits on its own network operation; no CA or
        # DNS response or success is fabricated and no external DNS is touched.
        wait_server="import socket,time\ns=socket.socket();s.setsockopt(socket.SOL_SOCKET,socket.SO_REUSEADDR,1);s.bind(('127.0.0.1',"+str(self.f['remote_port_range'][6])+"));s.listen()\nwhile True:\n c,a=s.accept();time.sleep(90);c.close()\n"
        self.upload('fixture/ca-network-wait.py',wait_server.encode())
        self.remote_command('nohup python3 '+self.remote+'/fixture/ca-network-wait.py >'+self.remote+'/fixture/ca-network-wait.log 2>&1 </dev/null & echo $! >'+self.remote+'/fixture/ca-network-wait.pid','start-owned-cert-network-input',namespace=True)
        run=env+'xnode cert issue --json < '+self.remote+'/fixture/profile.json > '+self.remote+'/fixture/cert-job.stdout 2> '+self.remote+'/fixture/cert-job.stderr'
        self.remote_command('nohup /bin/sh -c '+shlex.quote(run)+' >'+self.remote+'/fixture/cert-wrapper.stdout 2>'+self.remote+'/fixture/cert-wrapper.stderr </dev/null & echo $! >'+self.remote+'/fixture/cert-job.pid','start-normal-cert-issue',namespace=True)
        wait_for(lambda:self.remote_command('test -s '+root+'/'+profile+'/result.json && echo started','cert-operation-started',namespace=True,check=False).strip()==b'started',10,'real cert.Service job admission')
        self.save('cert-wait-boundary.json',{'profile_id':self.f['profile_id'],'actual_client':'fixed acme.sh '+ '181425b3c8373ca23c0664948b97edf5ed84e9c5','operation':'normal cert.issue','network_input':'owned TCP listener withholds TLS handshake; actual process cancellation/drain is observed','CA_or_DNS_success_claim':False})

    def private_facts(self,name):
        code="import pathlib,json,hashlib\npaths="+repr(self.private_paths)+"\nprint(json.dumps({p:{'sha256':hashlib.sha256(pathlib.Path(p).read_bytes()).hexdigest(),'mode':pathlib.Path(p).stat().st_mode & 0o777,'size':pathlib.Path(p).stat().st_size} for p in paths}))\n"
        value=json.loads(self.remote_command('python3 -c '+shlex.quote(code),name,namespace=True))
        self.save(name+'.json',value);return value

    def private_package(self):
        self.private_expected={}
        live=self.private_facts('private-inputs-after-download')
        with tarfile.open(self.package,'r:gz') as archive:
            manifest=json.load(archive.extractfile('manifest.json'))
            self.save('original-package-manifest.json',manifest)
            entries={e['path']:e for e in manifest['entries']}
            for path in self.private_paths:
                e=entries[path];member=archive.getmember(e['name']);content=archive.extractfile(member).read()
                facts={'sha256':hashlib.sha256(content).hexdigest(),'mode':member.mode,'size':len(content)}
                assert facts==live[path] and e['sha256']==facts['sha256'] and e['mode']==facts['mode']
                assert facts['mode']==0o600
                self.private_expected[path]=facts
        self.save('private-input-provenance.json',{'installed_PEM_key':'own local fixture installed through original F05; no public CA issuance','ACME_private_inputs':'fixed acme.sh offline create-account-key/create-domain-key at actual Service profile paths; no CA registration or DNS success','actual_job':'normal cert.Service issue with owned withheld TLS input; real cancellation/drain','packaged_exact_bytes_and_modes':self.private_expected,'CA_success_claim':False})

    def private_restored(self,name):
        assert self.private_facts(name)==self.private_expected

    def start_client(self):
        self.client_port=self.f['client_port']
        config={'log':{'loglevel':'warning'},'inbounds':[{'tag':'socks','listen':'127.0.0.1','port':self.client_port,'protocol':'socks','settings':{'auth':'noauth','udp':False}}],'outbounds':[{'tag':'remote','protocol':'vless','settings':{'vnext':[{'address':self.node_host,'port':self.inbound_port,'users':[{'id':self.client_uuid,'encryption':'none'}]}]},'streamSettings':{'network':'raw','security':'tls','tlsSettings':{'serverName':self.f['tls_hostname'],'certificates':[{'certificateFile':str(self.out/'fixture.pem'),'usage':'verify'}]}}}]}
        self.save('official-client.json',config)
        self.client=self.command([str(pathlib.Path(self.args.core).resolve()),'run','-config',str(self.out/'official-client.json')],'official-client-'+str(len(self.processes)),background=True)
        wait_for(lambda:socket_probe('127.0.0.1',self.client_port),10,'official client SOCKS')

    def marker_request(self,name,allowed=True):
        body=self.out/(name+'.body');body.write_bytes(b'Q'*self.f['request_bytes']);dest=self.out/(name+'.response')
        argv=['curl','--silent','--show-error','--max-time','5','--noproxy','','--socks5-hostname','127.0.0.1:'+str(self.client_port),'--data-binary','@'+str(body),'http://'+self.traffic_host+':'+str(self.marker_port)+'/'+name,'--output',str(dest)]
        code=subprocess.call(argv,stdout=open(self.out/(name+'.stdout'),'wb'),stderr=open(self.out/(name+'.stderr'),'wb'))
        self.record({'name':name,'official_client_pid':self.client.pid,'curl_exit':code,'response_bytes':dest.stat().st_size if dest.exists() else None})
        if allowed and (code!=0 or dest.read_bytes()!=b'R'*self.f['response_bytes']):raise AssertionError(name+': real official client marker failed')
        if not allowed and code==0:raise AssertionError(name+': denied new connection succeeded')

    def poll(self,name):
        task=self.http('POST','/api/v1/nodes/'+self.node_id+'/probe',name+'-accepted',expected=202)
        result=self.task(task,name+'-result')
        if result['status']!='succeeded':raise AssertionError(name+': original probe Task did not succeed; result retained')
        return result

    def package_post(self,path,name,preview=False,expected=200):
        boundary='node-recovery-'+uuid.uuid4().hex
        content=('--'+boundary+'\r\nContent-Disposition: form-data; name="file"; filename="original.tar.gz"\r\nContent-Type: application/gzip\r\n\r\n').encode()+pathlib.Path(path).read_bytes()+b'\r\n'
        if not preview:content+=('--'+boundary+'\r\nContent-Disposition: form-data; name="previous_instance_stopped"\r\n\r\ntrue\r\n').encode()
        content+=('--'+boundary+'--\r\n').encode()
        return self.http('POST','/api/v1/nodes/'+self.node_id+'/restore'+('/preview' if preview else ''),name,data=content,headers={'Content-Type':'multipart/form-data; boundary='+boundary},expected=expected)

    def download(self,name):
        request=urllib.request.Request(self.base+'/api/v1/nodes/'+self.node_id+'/backup',data=b'',method='POST')
        with urllib.request.urlopen(request,timeout=3600) as response:raw=response.read();headers=dict(response.headers)
        path=self.out/(name+'.tar.gz');path.write_bytes(raw);path.chmod(0o600)
        self.save(name+'.json',{'path':str(path),'bytes':len(raw),'sha256':sha(path),'headers':headers})
        return path

    def current_counters(self,name):
        raw=self.remote_command("python3 - <<'PY'\nimport sqlite3,json,base64\nwith sqlite3.connect('file:"+self.remote+"/var/state.db?mode=ro',uri=True) as d:\n print(json.dumps({'counters':d.execute('SELECT * FROM traffic_counters ORDER BY scope_type,scope_id').fetchall(),'traffic_meta':d.execute(\"SELECT * FROM node_meta WHERE key LIKE 'traffic.%' ORDER BY key\").fetchall(),'policy':d.execute('SELECT * FROM current_traffic_policy').fetchall()},default=lambda b:base64.b64encode(b).decode()))\nPY",name,namespace=True)
        return json.loads(raw)

    def exercise(self):
        self.marker_request(self.f['before_marker']);time.sleep(1.3);self.poll('before-book')
        self.certificate_wait_input()
        self.browser('export');self.package=self.out/'original-download.tar.gz'
        self.private_package()
        assert self.request_artifacts('after-normal-download')==[], 'download must release its Node export artifact'
        self.browser('preview-cancel')
        assert self.request_artifacts('after-normal-preview-cancel')==[], 'preview/cancel must release its Node upload artifact'
        self.before_center=self.db_snapshot('center-before-Node-restore')
        self.marker_request(self.f['between_marker']);time.sleep(1.3);self.poll('between-book')
        self.http('PATCH','/api/v1/nodes/'+self.node_id+'/traffic-policy','post-package-current-A',value={'quota_bytes':self.f['a_quota_bytes']*2,'node_usage_mode':'outbound_only'})
        self.http('PATCH','/api/v1/clients/'+self.client_id+'/traffic-policy','post-package-current-deny',value={'quota_bytes':0,'enabled':True})
        self.marker_request('deny-before-restore',allowed=False)
        reset=self.http('POST','/api/v1/nodes/'+self.node_id+'/traffic/reset','post-package-manual-A-reset',expected=202)
        assert self.task(reset,'post-package-manual-A-result')['status']=='succeeded'
        self.node_snapshot('pre-restore-late-wire')
        self.before_restore=self.current_counters('current-before-restore')
        self.browser('restore')
        accepted=json.loads((self.out/'browser-same-node-admission.json').read_text())
        result=self.task(accepted,'same-node-original-Task',seconds=90)
        if result['status']!='succeeded' or result['payload']['outcome']!='complete':raise AssertionError('same Node restore failed; original Task retained')
        self.save('same-node-result.json',result)
        self.marker_request('deny-after-first-business-rebuild',allowed=False)
        self.assert_current_preserved(result)
        self.private_restored('same-node-private-restored')
        self.first_rebuild_denied(result)
        self.bad_package()
        self.http('PATCH','/api/v1/clients/'+self.client_id+'/traffic-policy','allow-after-real-denied-rebuild',value={'quota_bytes':self.f['b_quota_bytes'],'enabled':True})
        self.replacement()

    def replacement(self):
        self.marker_request('before-replacement');time.sleep(1.3);self.poll('before-replacement-book')
        self.pre_replacement_ledger=self.ledger();self.save('before-replacement-ledger.json',self.pre_replacement_ledger)
        # The former actual Agent/Core are explicitly stopped before any
        # replacement business starts. Its complete own originals remain.
        self.remote_command('PATH='+self.remote+'/bin:/usr/bin:/bin XUI_PUSH_SERVICE_ROOT='+self.remote+'/service XUI_PUSH_API=127.0.0.1:'+str(self.api_port)+' systemctl stop xnode-agent.service\nPATH='+self.remote+'/bin:/usr/bin:/bin XUI_PUSH_SERVICE_ROOT='+self.remote+'/service XUI_PUSH_API=127.0.0.1:'+str(self.api_port)+' systemctl stop xray.service','stop-source-before-replacement',namespace=True)
        self.client.terminate();self.client.wait(timeout=10)
        target=self.prepared_replacement
        self.admin,self.node_host,self.keeper=target['admin'],target['host'],target['keeper']
        self.http('PATCH','/api/v1/nodes/'+self.node_id,'normal-change-target',value={'host':self.node_host})
        challenge=self.http('POST','/api/v1/nodes/'+self.node_id+'/test-ssh','target-trust-challenge',expected=409)
        details=challenge['error']['details'] if 'error' in challenge else challenge['details']
        observed=details['observed'];trusted=details['trusted']
        self.http('POST','/api/v1/nodes/'+self.node_id+'/ssh-host-key/confirm','normal-confirm-target-key',value={'expected_version':trusted['version'],'endpoint':observed['endpoint'],'algorithm':observed['algorithm'],'fingerprint':observed['fingerprint']})
        self.http('POST','/api/v1/nodes/'+self.node_id+'/test-ssh','target-SSH-ready')
        self.restore_replacement()

    def restore_replacement(self):
        authority=self.central_authority()
        # Restore's original stageNode performs the complete target preflight
        # before it creates a Task. The separate preview endpoint has already
        # been exercised through the normal browser, including Cancel.
        accepted=self.package_post(self.package,'replacement-accepted',expected=202)
        result=self.task(accepted,'replacement-original-Task',seconds=90)
        if result['status']!='succeeded' or result['payload']['outcome']!='complete':raise AssertionError('replacement restore failed; original Task retained')
        self.save('replacement-result.json',result)
        receipt=result['payload']['installed'];prep=result['payload']['preparation'];basis=result['payload']['alignment']
        assert prep['current_readable'] is False and receipt['agent_pid_before']!=receipt['agent_pid_after']
        assert receipt['handlers_drained'] and receipt['owner_drained'] and receipt['database_closed'] and receipt['enforcement_complete']
        self.private_restored('replacement-private-restored')
        self.assert_package_point(result,authority)
        assert any(b['booked_uplink']>b['start_uplink'] or b['booked_downlink']>b['start_downlink'] for b in basis['clients'])
        self.start_client();before=self.ledger();snapshot_before=self.node_snapshot('before-new-real-marker')['traffic']['value']
        self.marker_request(self.f['new_marker']);time.sleep(1.3)
        snapshot_after=self.node_snapshot('after-new-real-marker')['traffic']['value'];self.poll('new-real-marker-book');after=self.ledger()
        by=lambda s:next(c for c in s['clients'] if c['scope_id']==self.client_id)
        a,b=by(snapshot_before),by(snapshot_after);delta=(b['uplink_total']-a['uplink_total'],b['downlink_total']-a['downlink_total'])
        actual=(after['usage'][0]-before['usage'][0],after['usage'][1]-before['usage'][1])
        assert min(delta)>0 and actual==delta,(delta,actual)
        assert tuple(after['usage'][n+2]-before['usage'][n+2] for n in range(2))==delta
        with sqlite3.connect(self.database) as db:
            history=db.execute('SELECT SUM(uplink_delta),SUM(downlink_delta) FROM client_contribution_history WHERE client_id=?',(self.client_id,)).fetchone()
        assert history==tuple(after['usage'][:2])
        coordinate=next(c for c in basis['clients'] if c['client_id']==self.client_id)
        effective=(b['uplink_total']+coordinate['booked_uplink']-coordinate['start_uplink'],b['downlink_total']+coordinate['booked_downlink']-coordinate['start_downlink'])
        watermark=next(w for w in after['watermarks'] if w[0]==self.node_id)
        assert tuple(watermark[1:3])==effective
        self.save('exact-new-directional-oracle.json',{'measured_before':a,'measured_after':b,'delta':delta,'effective':effective,'ledger_before':before,'ledger_after':after,'history_sums':history})
        self.poll('duplicate-book');assert self.ledger()['usage']==after['usage']
        self.save('checkpoint.json',{'source_package':str(self.package),'same_Node_Task':json.loads((self.out/'same-node-result.json').read_text())['id'],'replacement_Task':result['id'],'first_runtime_receipt':receipt,'explicit_basis':basis,'real_new_counter_delta':delta,'original_B_lifetime_delta':actual,'duplicate_unchanged':True,'proof_boundary':'actual official Core/client/SSH/SFTP/CLI/IPC/Agent/cert service/handlers/owner/DB; service-manager adapter isolated from host systemd; no public CA claim'})
        self.additional_accounting()
        self.post_switch_failure()

    def request_artifacts(self,name):
        code="import pathlib,json\nr=pathlib.Path("+repr(self.remote+'/var')+")\nprint(json.dumps([str(p) for pattern in ['.node-capture-*','.node-upload-*'] for p in sorted(r.glob(pattern))]))\n"
        rows=json.loads(self.remote_command('python3 -c '+shlex.quote(code),name,namespace=True))
        self.save(name+'.json',{'remaining_request_artifacts':rows});return rows

    def assert_current_preserved(self,result):
        after=self.current_counters('current-after-restore')
        # Scope totals, cycle, A mode and manual/fixed progress are original
        # measured facts; raw/boot legitimately change with the actual Core.
        snap=result['payload']['preparation']['current'];before={}
        n=snap['node'];before[('node',self.node_id)]=[n['inbound_total'],n['outbound_total'],n['cycle_usage']]
        for scope,field in [('client','clients'),('inbound','inbounds'),('outbound','outbounds')]:
            for row in snap[field]:before[(scope,row['scope_id'])]=[row['uplink_total'],row['downlink_total'],row['cycle_usage']]
        assert before=={tuple(row[:2]):row[2:5] for row in after['counters']}
        def document(value):
            try:return json.loads(value)
            except ValueError:return json.loads(base64.b64decode(value))
        before_policy=self.before_restore['policy'][0];after_policy=after['policy'][0]
        assert before_policy[:2]==after_policy[:2] and document(before_policy[2])==document(after_policy[2])
        bykey=lambda value:{r[0]:r[1] for r in value['traffic_meta'] if r[0] in ['traffic.node_cycle_epoch','traffic.node_a_cycle','traffic.node_quota']}
        assert bykey(self.before_restore)==bykey(after)
        current_A=json.loads(bykey(after)['traffic.node_quota'])
        assert current_A['node_quota_bytes']==self.f['a_quota_bytes']*2 and current_A['node_usage_mode']=='outbound_only'
        assert result['payload']['installed']['current_preserved']
        self.save('current-preserved.json',{'all_scope_totals_cycle':True,'current_A_mode':True,'manual_fixed_progress':True})

    def central_authority(self):
        with sqlite3.connect(self.database) as db:
            queries={
                'Node':('SELECT id,credential_id,host,ssh_port FROM nodes WHERE id=?',self.node_id),
                'Client':('SELECT * FROM clients WHERE id=?',self.client_id),
                'Binding':('SELECT * FROM node_client_bindings WHERE client_id=? ORDER BY node_id',self.client_id),
                'B':('SELECT * FROM client_quota_policies WHERE client_id=?',self.client_id),
                'central_A':('SELECT * FROM node_quota_policies WHERE node_id=?',self.node_id)}
            facts={name:hashlib.sha256(json.dumps(db.execute(query,(identity,)).fetchall()).encode()).hexdigest() for name,(query,identity) in queries.items()}
        ledger=self.ledger()
        facts['ledger']={'usage':ledger['usage'],'watermarks':[row[:4] for row in ledger['watermarks']],'history':ledger['history']}
        return facts

    def assert_package_point(self,result,authority):
        current=self.current_counters('replacement-package-point-persisted')
        path=self.out/'original-package-node.db'
        with tarfile.open(self.package,'r:gz') as archive:path.write_bytes(archive.extractfile('node.db').read())
        path.chmod(0o600)
        keys=['traffic.node_cycle_epoch','traffic.node_a_cycle','traffic.node_quota']
        with sqlite3.connect('file:'+str(path)+'?mode=ro',uri=True) as db:
            counters=db.execute('SELECT * FROM traffic_counters ORDER BY scope_type,scope_id').fetchall()
            progress={key:json.loads(value) for key,value in db.execute("SELECT key,value FROM node_meta WHERE key LIKE 'traffic.%'") if key in keys}
        assert [list(row[:5]) for row in counters]==[row[:5] for row in current['counters']]
        actual={row[0]:json.loads(row[1]) for row in current['traffic_meta'] if row[0] in keys}
        assert actual==progress
        prep=result['payload']['preparation'];assert prep['package']==prep['start']
        snapshot=prep['start'];expected={('node',self.node_id):[snapshot['node']['inbound_total'],snapshot['node']['outbound_total'],snapshot['node']['cycle_usage']]}
        for scope,field in [('client','clients'),('inbound','inbounds'),('outbound','outbounds')]:
            for row in snapshot[field]:expected[(scope,row['scope_id'])]=[row['uplink_total'],row['downlink_total'],row['cycle_usage']]
        assert expected=={tuple(row[:2]):list(row[2:5]) for row in counters}
        assert self.central_authority()==authority
        assert result['payload']['installed']['gap_after']==result['payload']['source']['manifest']['cut_at']
        assert result['payload']['source']['missing_interval_disclosure']
        self.save('replacement-package-point.json',{'package_database':str(path),'four_scope_totals_cycles':True,'package_A_manual_fixed_progress':progress,'preparation_package_equals_start':True,'central_authority_before_after':authority,'gap_after':result['payload']['installed']['gap_after'],'read_before_any_new_business_marker':True})

    def runtime_facts(self,name):
        code="import pathlib,json,hashlib\nr=pathlib.Path("+repr(self.remote)+")\ndef process(name):\n p=int((r/'service'/name).read_text());s=pathlib.Path('/proc/%d/stat'%p).read_text().split(') ')[1].split();return {'pid':p,'state':s[0],'start_ticks':s[19]}\np=r/'var/active.json'\nprint(json.dumps({'effective_sha256':hashlib.sha256(p.read_bytes()).hexdigest(),'effective_size':p.stat().st_size,'Core':process('pid'),'Agent':process('agent.pid')}))\n"
        value=json.loads(self.remote_command('python3 -c '+shlex.quote(code),name,namespace=True))
        self.save(name+'.json',value);return value

    def bad_package(self):
        before=self.current_counters('before-bad-package')
        runtime=self.runtime_facts('before-bad-package-runtime')
        with sqlite3.connect(self.database) as db:tasks=db.execute("SELECT COUNT(*) FROM tasks WHERE kind='node.restore'").fetchone()[0]
        bad=self.out/'invalid-package.tar.gz';bad.write_bytes(b'owned corrupt input')
        self.package_post(bad,'bad-package-rejection',preview=True,expected=400)
        assert self.current_counters('after-bad-package')['policy']==before['policy']
        assert self.runtime_facts('after-bad-package-runtime')==runtime
        with sqlite3.connect(self.database) as db:assert db.execute("SELECT COUNT(*) FROM tasks WHERE kind='node.restore'").fetchone()[0]==tasks
        self.save('bad-package-boundary.json',{'http':400,'restore_Task_created':False,'effective_replacement':False})

    def first_rebuild_denied(self,result):
        cut=result['payload']['preparation']['core_stopped_at']
        cutoff=int(dt.datetime.fromisoformat(cut.replace('Z','+00:00')).timestamp()*1_000_000_000)
        code="import json,pathlib\nr=pathlib.Path("+repr(self.remote+'/service')+")\nrows=[{'file':p.name,'config':json.loads(p.read_text())} for p in sorted(r.glob('core-start-*.json')) if int(p.stem.split('-')[-1])>="+str(cutoff)+"]\nprint(json.dumps(rows))\n"
        raw=self.remote_command('python3 -c '+shlex.quote(code),'first-business-start-file-observations',namespace=True)
        starts=json.loads(raw);assert starts
        business=next(x for x in starts[0]['config']['inbounds'] if x['tag']==self.f['inbound_tag'])
        assert business['settings']['clients']==[], 'current B0 must apply before the first Core start, including the Agent unit dependency'
        self.save('first-business-start-denied.json',{'Task':result['id'],'first_file':starts[0]['file'],'current_B0_before_first_business_start':True})

    def pure_f11(self,database,wire,name):
        source=self.out/'pure-f11.go';source.write_text(F11_SOURCE)
        binary=self.out/'pure-f11'
        if not binary.exists():self.command(['go','build','-o',str(binary),str(source)],'build-original-pure-F11')
        self.command([str(binary),str(database),str(self.out/(wire+'.stdout')),self.client_id],name)
        value=json.loads((self.out/(name+'.stdout')).read_text());self.save(name+'.json',value);return value

    def additional_accounting(self):
        # A real earlier Controller DB view contains no later restore Task or
        # coordinates. Its existing pure F11 consumes only the actual Node wire.
        old=self.ledger(self.before_center)
        value=self.pure_f11(self.before_center,'after-new-real-marker','older-controller-F11')
        observed=json.loads((self.out/'after-new-real-marker.stdout').read_text())['data']['traffic']['value']
        c=next(c for c in observed['clients'] if c['scope_id']==self.client_id);basis=next(b for b in observed['recovery']['clients'] if b['client_id']==self.client_id)
        effective=(c['uplink_total']+basis['booked_uplink']-basis['start_uplink'],c['downlink_total']+basis['booked_downlink']-basis['start_downlink'])
        w=next(w for w in old['watermarks'] if w[0]==self.node_id)
        expected=tuple(max(effective[n]-w[n+1],0) for n in range(2))
        booked=self.ledger(self.before_center)
        assert tuple(booked['usage'][n]-old['usage'][n] for n in range(2))==expected
        assert tuple(booked['usage'][n+2]-old['usage'][n+2] for n in range(2))==expected
        self.save('older-controller-exact-oracle.json',{'older':old,'Node_effective':effective,'expected_delta':expected,'booked':booked})
        value=self.pure_f11(self.before_center,'after-new-real-marker','older-controller-duplicate-reopen')
        assert not value['ingest']['Updates']
        clone=self.db_snapshot('after-new-marker-clone')
        value=self.pure_f11(clone,'pre-restore-late-wire','old-segment-arrives-late')
        assert not value['ingest']['Updates']
        before=self.ledger()['usage']
        self.stop_controller(self.controller,'stop-normal-controller-after-restore')
        self.controller=self.start_controller('reopened-normal-controller')
        self.poll('reopen-duplicate-book');assert self.ledger()['usage']==before
        self.associated_backup()
        self.save('reopen-older-center-boundary.json',{'older_original_F11':True,'old_segment_zero':True,'duplicate_after_reopen_zero':True})

    def associated_backup(self):
        package=self.download('replacement-associated-backup')
        with tarfile.open(package,'r:gz') as archive:
            dbpath=self.out/'reexported-node.db';dbpath.write_bytes(archive.extractfile('node.db').read());dbpath.chmod(0o600)
        with sqlite3.connect('file:'+str(dbpath)+'?mode=ro',uri=True) as db:
            basis=json.loads(db.execute("SELECT value FROM node_meta WHERE key='traffic.recovery'").fetchone()[0])
        assert basis['restore_id']==json.loads((self.out/'replacement-result.json').read_text())['id']
        self.save('reexported-explicit-association.json',basis)
        self.latest_package=package

    def post_switch_failure(self):
        self.remote_command('touch '+self.remote+'/service/fail-next-core-start','owned-next-start-failure-input',namespace=True)
        admitted=self.package_post(self.latest_package,'post-switch-failure-admission',expected=202)
        result=self.task(admitted,'post-switch-failure-original-Task',seconds=90)
        assert result['status']=='failed' and result['payload']['outcome']=='partial'
        receipt=result['payload']['installed'];assert receipt['database_installed'] and receipt['alignment_installed'] and receipt['outcome']=='partial'
        original=receipt['original_directory']
        self.remote_command('test -s '+shlex.quote(original+'/previous.db'),'post-switch-original-DB-retained',namespace=True)
        for n in range(2):
            value=self.http('GET','/api/v1/nodes/'+self.node_id+'/restore/'+admitted['id']+'/state','post-switch-read-only-'+str(n))
            assert value['restore_id']==admitted['id'] and value['outcome']=='partial'
        raw=self.remote_command('cat '+self.remote+'/ssh-commands.log','original-SSH-operation-log',namespace=True).decode().splitlines()
        imports=[line for line in raw if line.startswith('xnode state import --json')]
        assert len(imports)==2,imports  # replacement and this separate explicit failure request
        self.save('post-switch-failure-boundary.json',{'Task':admitted['id'],'created_at':admitted['created_at'],'original_database_retained':True,'receipt':receipt,'all_explicit_import_commands':len(imports),'read_only_state_calls':2})

    def close(self):
        errors=[]
        for name,p,out,err in reversed(self.processes):
            if p.poll() is None:
                try:p.terminate();p.wait(timeout=60)
                except Exception as e:errors.append(str(e))
            out.close();err.close()
        if hasattr(self,'marker'):self.marker.shutdown();self.marker.server_close()
        for host in self.hosts:
            self.admin=host['admin'];self.keeper=host['keeper']
            try:
                prefix='PATH='+self.remote+'/bin:/usr/bin:/bin XUI_PUSH_SERVICE_ROOT='+self.remote+'/service XUI_PUSH_API=127.0.0.1:'+str(self.api_port)+' '
                self.remote_command('if [ -x '+self.remote+'/bin/systemctl ]; then '+prefix+self.remote+'/bin/systemctl stop xnode-agent.service; '+prefix+self.remote+'/bin/systemctl stop xray.service; fi\nfor name in ca-network-wait marker; do if [ -f '+self.remote+'/fixture/$name.pid ]; then kill $(cat '+self.remote+'/fixture/$name.pid); fi; done','cleanup-'+host['label']+'-Agent-Core',namespace=True,check=False)
                # Preserve own static originals before ending the namespace;
                # do not copy old resources or credentials into this archive.
                archive='nsenter -t '+str(self.keeper)+' -m -- tar -czf - -C '+shlex.quote(self.remote)+' --exclude=owned-static.tar.gz .'
                _,stream,archive_errors=self.admin.exec_command(archive,timeout=60)
                with (self.out/(host['label']+'-owned-static.tar.gz')).open('wb') as retained:
                    while True:
                        block=stream.read(1024*1024)
                        if not block:break
                        retained.write(block)
                errtext=archive_errors.read().decode();code=stream.channel.recv_exit_status()
                (self.out/(host['label']+'-archive.stderr')).write_text(errtext)
                if code:raise RuntimeError('static archive failed; namespace retained')
                self.remote_command('kill $(cat '+self.remote+'/sshd-launch.pid'+')','cleanup-'+host['label']+'-SSH',namespace=True,check=False)
                self.remote_command('kill '+str(self.keeper),'cleanup-'+host['label']+'-namespace',check=False)
                self.admin.close()
            except Exception as e:errors.append(type(e).__name__+': '+str(e))
        self.save('cleanup.json',{'at':stamp(),'errors':errors,'execution_rights':self.f['owner']+' until its explicit release through the original task','normal_host_resources':'preserved'})
        if errors:raise RuntimeError('owned resource cleanup failed; see retained records')

def socket_probe(host,port):
    try:
        with socket.create_connection((host,port),.1):return True
    except OSError:return False

def main():
    p=argparse.ArgumentParser();p.add_argument('--input',required=True);p.add_argument('--oracle',required=True);p.add_argument('--out',required=True)
    for name in ['binary','xnode','agent','core','node-profile','replacement-authorization']:p.add_argument('--'+name,required=True)
    p.add_argument('--playwright-module',required=True);p.add_argument('--chrome',default='/opt/google/chrome/chrome')
    args=p.parse_args();proof=Proof(args)
    source=proof.out/'cert-fixture.go';source.write_text(FIXTURE_SOURCE);args.cert_fixture=str(proof.out/'cert-fixture')
    proof.command(['go','build','-o',args.cert_fixture,str(source)],'build-original-F05-fixture')
    try:
        proof.controller=proof.start_controller('normal-controller');proof.prepare_nodes();proof.prepare_center();proof.exercise();proof.save('result.json',{'at':stamp(),'passed':True,'checkpoint':'checkpoint.json'})
    except BaseException as e:
        proof.save('failure.json',{'at':stamp(),'type':type(e).__name__,'message':str(e),'traceback':traceback.format_exc()});raise
    finally:proof.close()
if __name__=='__main__':main()
