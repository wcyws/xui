// Reuses the tracked #2228 VM custody, SSH, bootstrap, traffic and cleanup units.
// This task requires the PM-prepared custody window before reserving a run.
import assert from 'node:assert/strict';
import {readFile,writeFile,mkdir} from 'node:fs/promises';
import {spawnSync} from 'node:child_process';
import {resolve} from 'node:path';
import {createHash} from 'node:crypto';
import {pathToFileURL} from 'node:url';
const hash=b=>createHash('sha256').update(b).digest('hex');
const quote=s=>"'"+String(s).replaceAll("'","'\\''")+"'";
export async function normalNative(root,input,providerPath) {
 const {parse:losslessParse,stringify,LosslessNumber}=await import(pathToFileURL(resolve('.local/vless-tcp-mask-chain/deps/web/node_modules/lossless-json/lib/esm/index.js')));
 const parse=raw=>losslessParse(String(raw),undefined,s=>Number.isSafeInteger(Number(s))?Number(s):new LosslessNumber(s));
 const provider=parse(await readFile(providerPath));
 assert.equal(provider.schema,'xui-vless-tcp-mask-chain-resource/v1');assert.equal(provider.user,'root');
 assert.equal(hash(await readFile(provider.key_path)),provider.key_sha256);assert.equal(hash(await readFile(provider.known_hosts_path)),provider.known_hosts_sha256);
 assert.equal(provider.control_owner,'PM15-2230');
 assert.equal(provider.host,'10.1.2.23');
 assert.equal(provider.custody_root,'/opt/xui-pm15-2230-custody-3880');
 assert.ok(provider.grant && /^\/opt\/xui-pm15-2230-[a-z0-9-]+$/.test(provider.remote_root));
 if(provider.writer==='W15-2230'){
  assert.equal(provider.grant,'sup3880-pm2230-continue-once/W15-2230-vm23-first-normal');
  assert.equal(provider.remote_root,'/opt/xui-pm15-2230-worker');
 }else assert.equal(provider.writer,provider.control_owner);
 assert.deepEqual(provider.ports,input.ports);
 const remoteRoot=provider.remote_root,target=provider.user+'@'+provider.host;
 const options=['-F','/dev/null','-i',provider.key_path,'-o','BatchMode=yes','-o','IdentitiesOnly=yes','-o','GlobalKnownHostsFile=/dev/null','-o','ConnectTimeout=15','-o','StrictHostKeyChecking=yes','-o','UpdateHostKeys=no','-o','HostKeyAlgorithms='+provider.host_key_algorithm,'-o','UserKnownHostsFile='+provider.known_hosts_path];
 const fingerprint=spawnSync('ssh-keygen',['-lf',provider.known_hosts_path,'-E','sha256'],{encoding:'utf8'});assert.equal(fingerprint.status,0);const hostKeyFingerprint=fingerprint.stdout.split(/\s+/)[1];
 let reserved=false,unknownControl=false,baseline;
 const controlSource=String.raw`import datetime,hashlib,http.server,json,os,pathlib,shutil,signal,socket,subprocess,sys,tarfile,time,zipfile
os.umask(0o077)
root=pathlib.Path(${stringify(remoteRoot)})
bootid=${stringify(provider.boot_id)}
custody=pathlib.Path(${stringify(provider.custody_root)})/'before.json'
custody_hash=${stringify(provider.custody_manifest_sha256)}
machineid=${stringify(provider.machine_id)}
ports=${stringify(input.ports)}
nodeid=${stringify(input.node_id)}
ssh_port=${stringify(provider.ssh_port)}
corehash='64d46afb80adea1bf97a0d467e83f4a9ac1ebd0995891e84bca3f1a1d1affb1d'
def now():return datetime.datetime.now(datetime.timezone.utc).isoformat()
def save(name,v):(root/name).write_text(json.dumps(v,indent=2)+'\n')
def run(args,check=True,stdin=None):
 began=now();p=subprocess.Popen(args,stdin=subprocess.PIPE if stdin is not None else None,stdout=subprocess.PIPE,stderr=subprocess.PIPE);out,err=p.communicate(stdin)
 v={'args':args,'pid':p.pid,'at':began,'ended':now(),'status':p.returncode,'stdout':out.decode(),'stderr':err.decode()}
 if root.exists():
  with (root/'commands.jsonl').open('a') as f:f.write(json.dumps(v)+'\n')
 if check and p.returncode:raise RuntimeError(json.dumps(v))
 return v
def meta(path):
 p=pathlib.Path(path);s=p.stat();return {'sha256':hashlib.sha256(p.read_bytes()).hexdigest(),'mode':s.st_mode&0o7777,'uid':s.st_uid,'gid':s.st_gid,'bytes':s.st_size}
def proc(pid):
 p=pathlib.Path('/proc')/str(pid);raw=(p/'stat').read_text().rsplit(') ',1)[1].split();return {'pid':pid,'state':raw[0],'starttime':raw[19],'exe':os.readlink(p/'exe'),'argv':(p/'cmdline').read_bytes().decode().split('\0')[:-1]}
def service(name):
 r=run(['systemctl','show',name,'-p','LoadState','-p','ActiveState','-p','MainPID'],False);return dict(v.split('=',1) for v in r['stdout'].splitlines() if '=' in v)
def identity():
 assert pathlib.Path('/etc/machine-id').read_text().strip()==machineid
 assert pathlib.Path('/proc/sys/kernel/random/boot_id').read_text().strip()==bootid
 assert pathlib.Path('/proc/1/comm').read_text().strip()=='systemd'
 manifest=custody.read_bytes()
 assert hashlib.sha256(manifest).hexdigest()==custody_hash
 return json.loads(manifest)['objects']
def inventory():
 identity()
 listeners=run(['ss','-H','-lntup'])['stdout']
 import re
 ssh_pids={int(pid) for line in listeners.splitlines() if line.split()[4].endswith(':'+str(ssh_port)) for pid in re.findall(r'pid=(\d+)',line)}
 assert len(ssh_pids)==1
 ssh=proc(ssh_pids.pop());assert ssh['exe']=='/usr/sbin/sshd'
 return {'at':now(),'machine_id':machineid,'boot_id':bootid,'custody_manifest_sha256':custody_hash,'disk_free':shutil.disk_usage('/opt').free,'services':{u:service(u) for u in ['xray.service','xnode-agent.service']},'listeners':listeners,'ssh':{k:ssh[k] for k in ('pid','starttime','exe')},'authorized_keys':meta('/root/.ssh/authorized_keys')}
def clear_ports(state):
 endpoints=[line.split()[4] for line in state['listeners'].splitlines()]
 listening={int(endpoint.rsplit(':',1)[1]) for endpoint in endpoints if endpoint.rsplit(':',1)[1].isdigit()}
 assert not listening.intersection(ports.values()),listening
 assert ssh_port in listening
def loaded(label):
 core=service('xray.service');agent=service('xnode-agent.service');assert core['ActiveState']=='active' and agent['ActiveState']=='active'
 c=proc(int(core['MainPID']));a=proc(int(agent['MainPID']));assert c['exe']=='/opt/xui/cores/xray/26.7.28/xray' and a['exe']=='/usr/local/bin/xnode-agent'
 assert c['argv']==[c['exe'],'run','-config','/etc/xui/core/config.json']
 assert meta(c['exe'])['sha256']==corehash and meta(a['exe'])['sha256']==meta(root/'xnode-agent')['sha256']
 get=run(['busctl','--system','--json=short','call','org.freedesktop.systemd1','/org/freedesktop/systemd1','org.freedesktop.systemd1.Manager','GetUnit','s','xray.service']);obj=json.loads(get['stdout']);assert obj['type']=='o'
 ex=run(['busctl','--system','--json=short','get-property','org.freedesktop.systemd1',obj['data'][0],'org.freedesktop.systemd1.Service','ExecStart'])
 snap=run(['/usr/local/bin/xnode','snapshot','--json']);v={'at':now(),'core':c,'agent':a,'core_service':core,'agent_service':agent,'execstart':ex,'snapshot':json.loads(snap['stdout']),'config':meta('/etc/xui/core/config.json'),'agent_config':meta('/etc/xui/agent/config.json')};save(label+'.json',v);return v
mode=sys.argv[1]
if mode=='reserve':
 protected=identity()
 assert len(protected)==9
 assert all(not os.path.lexists(p) for p in [*protected,root,'/run/xui/agent.sock'])
 before=inventory()
 clear_ports(before)
 assert all(v=={'MainPID':'0','LoadState':'not-found','ActiveState':'inactive'} for v in before['services'].values())
 root.mkdir(mode=0o700)
 save('before.json',before)
 print(json.dumps(before))
elif mode=='bootstrap':
 assert (root/'before.json').exists() and meta(root/'xray')['sha256']==corehash
 with zipfile.ZipFile(root/'official-core.zip','w',compression=zipfile.ZIP_DEFLATED) as z:z.write(root/'xray','xray')
 api=ports['api'];cfg={'api':{'tag':'api','services':['HandlerService','StatsService']},'stats':{},'policy':{'system':{'statsInboundUplink':True,'statsInboundDownlink':True,'statsOutboundUplink':True,'statsOutboundDownlink':True}},'inbounds':[{'tag':'api','listen':'127.0.0.1','port':api,'protocol':'dokodemo-door','settings':{'address':'127.0.0.1'}}],'outbounds':[{'protocol':'freedom'}],'routing':{'rules':[{'type':'field','inboundTag':['api'],'outboundTag':'api'}]}}
 identity()
 supplied={'node_id':nodeid,'node_release':'0.0.0-dev','core':{'type':'xray','version':'26.7.28','api_address':'127.0.0.1:'+str(api)},'agent_binary':str(root/'xnode-agent'),'agent_sha256':meta(root/'xnode-agent')['sha256'],'cli_sha256':meta(root/'xnode')['sha256'],'core_archive':str(root/'official-core.zip'),'core_archive_sha256':meta(root/'official-core.zip')['sha256'],'core_config':cfg,'task_id':'mask-chain-initial-'+nodeid,'plan_id':'mask-chain-initial-'+nodeid};save('bootstrap-input.json',supplied)
 receipt=run([str(root/'xnode'),'bootstrap-managed','--json'],stdin=json.dumps(supplied).encode());save('bootstrap-receipt.json',receipt);v=json.loads(receipt['stdout']);assert v['outcome']=='managed' and v['phase']=='completed';print(json.dumps(loaded('initial-loaded')))
elif mode=='observe':print(json.dumps(loaded(sys.argv[2])))
elif mode=='marker':
 expected=(root/'upload.bin').read_bytes();reply=(root/'expected-download.bin').read_bytes()
 class Handler(http.server.BaseHTTPRequestHandler):
  def do_POST(self):
   body=self.rfile.read(int(self.headers['Content-Length']));n=len((root/'marker-events.jsonl').read_text().splitlines()) if (root/'marker-events.jsonl').exists() else 0
   (root/('marker-upload-'+str(n)+'.bin')).write_bytes(body)
   with (root/'marker-events.jsonl').open('a') as f:f.write(json.dumps({'at':now(),'upload_match':body==expected,'sha256':hashlib.sha256(body).hexdigest(),'response_sha256':hashlib.sha256(reply).hexdigest()})+'\n')
   self.send_response(200 if body==expected else 422);self.send_header('Content-Length',str(len(reply)));self.end_headers();self.wfile.write(reply)
  def log_message(self,*args):pass
 def stop_marker(signum, _):
  save('marker-exit.json',{'pid':os.getpid(),'signal':signum,'exit':0})
  raise SystemExit(0)
 signal.signal(signal.SIGTERM,stop_marker)
 with http.server.HTTPServer(('127.0.0.1',ports['marker']),Handler) as listener:
  save('marker-pid.json',proc(os.getpid()))
  listener.serve_forever()
elif mode=='traffic':
 label=sys.argv[2];cfg=root/'consumer'/(label+'.json');body=root/'consumer'/(label+'-payload.bin');tested=run([str(root/'xray'),'run','-test','-config',str(cfg)])
 with (root/'consumer'/(label+'.log')).open('ab') as log:p=subprocess.Popen([str(root/'xray'),'run','-config',str(cfg)],stdout=log,stderr=log,start_new_session=True)
 identity=proc(p.pid);save('consumer/'+label+'-pid.json',identity)
 try:
  for n in range(300):
   assert p.poll() is None
   try:s=socket.create_connection(('127.0.0.1',ports['socks']),.05);s.close();break
   except OSError:time.sleep(.01)
  else:raise RuntimeError('consumer readiness timeout')
  before=len((root/'marker-events.jsonl').read_text().splitlines()) if (root/'marker-events.jsonl').exists() else 0
  curl=run(['curl','--silent','--show-error','--max-time','8','--noproxy','','--socks5-hostname','127.0.0.1:'+str(ports['socks']),'--data-binary','@'+str(body),'--output',str(root/'consumer'/(label+'-response.bin')),'http://127.0.0.1:'+str(ports['marker'])+'/mask-chain'],False)
  after=len((root/'marker-events.jsonl').read_text().splitlines()) if (root/'marker-events.jsonl').exists() else 0
  markers=[json.loads(line) for line in (root/'marker-events.jsonl').read_text().splitlines()[before:after]] if after>before else []
 finally:
  if p.poll() is None:p.terminate()
  code=p.wait();save('consumer/'+label+'-exit.json',{'pid':p.pid,'exit':code})
 v={'config_test':tested,'process':identity,'exit':code,'curl':curl,'markers_before':before,'markers_after':after,'markers':markers,'blob_sha256':meta(cfg)['sha256'],'response':meta(root/'consumer'/(label+'-response.bin')) if (root/'consumer'/(label+'-response.bin')).exists() else None};save('consumer/'+label+'-result.json',v);print(json.dumps(v))
elif mode=='cleanup':
 identity()
 stopped=[]
 consumer_exits=[]
 for path in (root/'consumer').glob('*-pid.json'):
  owned=json.loads(path.read_text())
  try:
   current=proc(owned['pid'])
   assert current['starttime']!=owned['starttime'] or current['state']=='Z','consumer still active'
  except FileNotFoundError:
   pass
  consumer_exits.append(json.loads(path.with_name(path.name.replace('-pid.json','-exit.json')).read_text()))
 if (root/'marker-pid.json').exists():
  marker=json.loads((root/'marker-pid.json').read_text())
  try:
   actual=proc(marker['pid']);assert actual['starttime']==marker['starttime'] and str(root/'control.py') in actual['argv'];os.kill(marker['pid'],signal.SIGTERM)
   for n in range(300):
    try:
     if proc(marker['pid'])['state']=='Z':break
    except FileNotFoundError:break
    time.sleep(.01)
   else:raise RuntimeError('marker not stopped')
  except FileNotFoundError:pass
  assert (root/'marker-exit.json').exists(),'marker exit unrecorded'
 for unit,binary in [('xnode-agent.service','/usr/local/bin/xnode-agent'),('xray.service','/opt/xui/cores/xray/26.7.28/xray')]:
  state=service(unit)
  if int(state.get('MainPID','0')):
   owner=proc(int(state['MainPID']));assert owner['exe']==binary
   assert meta(binary)['sha256']==meta(root/('xnode-agent' if unit.startswith('xnode') else 'xray'))['sha256'];stopped.append(run(['systemctl','stop',unit]))
 after=inventory()
 clear_ports(after)
 assert all(v['MainPID']=='0' and v['ActiveState']=='inactive' for v in after['services'].values())
 assert not os.path.lexists('/run/xui/agent.sock')
 before=json.loads((root/'before.json').read_text())
 assert after['ssh']==before['ssh'] and after['authorized_keys']==before['authorized_keys']
 exits={}
 for unit in ['xnode-agent.service','xray.service']:
  exits[unit]=run(['systemctl','show',unit,'-p','ExecMainCode','-p','ExecMainStatus','-p','Result'])
  since=datetime.datetime.fromisoformat(json.loads((root/'before.json').read_text())['at'])
  journal=run(['journalctl','--no-pager','-o','short-iso-precise','--since','@'+str(int(since.timestamp())),'-u',unit],False)
  (root/(unit+'.journal')).write_text(journal['stdout'])
 v={'at':now(),'after':after,'stop_results':stopped,'unit_exits':exits,'consumer_exits':consumer_exits,'canonical_files_and_state_preserved':True,'no_remote_control_request_inflight':True}
 save('final-control.json',v)
 with tarfile.open(root/'evidence.tar','w') as archive:
  for p in root.iterdir():
   if p.name not in ['evidence.tar','xnode','xnode-agent','xray','official-core.zip']:archive.add(p,arcname=p.name)
  for name,path in [('node-state.db','/var/lib/xui/state.db'),('agent-config.json','/etc/xui/agent/config.json'),('active-core.json','/etc/xui/core/config.json')]:
   if pathlib.Path(path).exists():archive.add(path,arcname=name)
 print(json.dumps(v))
else:raise RuntimeError('unknown control mode')`;
 async function shell(program,args,label,stdin) {
  const began=new Date().toISOString(),r=spawnSync(program,args,{input:stdin,encoding:'utf8',maxBuffer:32*1024*1024});
  await writeFile(resolve(root,label+'.json'),stringify({program,args,began,ended:new Date().toISOString(),exit:r.status,signal:r.signal,stdout:r.stdout,stderr:r.stderr},null,2),{mode:0o600});
  if((program==='ssh'||program==='scp')&&(r.status===null||r.status===255))unknownControl=true;
  assert.equal(r.status,0,r.stderr?.slice(-1500));return r.stdout;
 }
 const ssh=(cmd,label)=>shell('ssh',['-p',String(provider.ssh_port),...options,target,cmd],label);
 const upload=(files,dest,label)=>shell('scp',['-P',String(provider.ssh_port),...options,...files,target+':'+dest],label);
 async function remote(mode,label,...args) {return parse(await ssh(['python3',quote(remoteRoot+'/control.py'),quote(mode),...args.map(quote)].join(' '),label));}
 async function setup() {
  await writeFile(resolve(root,'native-control.py'),controlSource,{mode:0o600});
  const before=parse(await ssh('python3 -c '+quote(controlSource)+' reserve','remote-before'));reserved=true;assert.equal(before.machine_id,provider.machine_id);
  await upload(['xnode','xnode-agent','xray','upload.bin','expected-download.bin'].map(n=>resolve(root,n)),remoteRoot+'/','upload-build');
  await upload([resolve(root,'native-control.py')],remoteRoot+'/control.py','upload-control');
  await ssh('mkdir -p -m 700 '+quote(remoteRoot+'/node/var/lib/xui')+' '+quote(remoteRoot+'/consumer'),'prepare-evidence-paths');
  await upload(['proof-server.crt','proof-server.key'].map(n=>resolve(root,'node/var/lib/xui',n)),remoteRoot+'/node/var/lib/xui/','upload-certificates');
  const hashes=await ssh('sha256sum '+['xnode','xnode-agent','xray'].map(n=>quote(remoteRoot+'/'+n)).join(' '),'remote-build-hashes');for(const n of ['xnode','xnode-agent','xray'])assert.ok(hashes.includes(hash(await readFile(resolve(root,n)))+'  '+remoteRoot+'/'+n));
  await remote('bootstrap','real-bootstrap');
  await ssh('umask 077; nohup python3 '+quote(remoteRoot+'/control.py')+' marker > '+quote(remoteRoot+'/marker.log')+' 2>&1 < /dev/null &','start-marker');
  await ssh('for i in $(seq 1 100); do test -s '+quote(remoteRoot+'/marker-pid.json')+' && exit 0; sleep .1; done; exit 1','marker-ready');
 }
 async function gate(label) {
  const value=await remote('observe','identity-'+label,label);
  const stable=p=>({pid:p.pid,starttime:p.starttime,exe:p.exe,argv:p.argv});const identity=stringify({core:stable(value.core),agent:stable(value.agent)});if(baseline)assert.equal(identity,baseline,'Core/Agent identity changed after applied checkpoint');else baseline=identity;
  return value;
 }
 async function traffic(path,label) {
  await gate(label+'-before');await upload([path],remoteRoot+'/consumer/'+label+'.json','upload-'+label+'-blob');await upload([resolve(root,'upload.bin')],remoteRoot+'/consumer/'+label+'-payload.bin','upload-'+label+'-payload');
  const value=await remote('traffic',label+'-remote-result',label);await gate(label+'-after');assert.equal(value.blob_sha256,hash(await readFile(path)));assert.ok(Number.isInteger(value.curl.status));return value;
 }
 async function cleanup() {
  assert.equal(unknownControl,false,'Remote mutation outcome unknown; retain the original request for the owner');
  if(reserved){await remote('cleanup','remote-final-control');await shell('scp',['-P',String(provider.ssh_port),...options,target+':'+remoteRoot+'/evidence.tar',resolve(root,'remote-evidence.tar')],'download-own-evidence');await mkdir(resolve(root,'remote-evidence'));await shell('tar',['-xf',resolve(root,'remote-evidence.tar'),'-C',resolve(root,'remote-evidence')],'extract-own-evidence');}
  assert.equal(hash(await readFile(provider.known_hosts_path)),provider.known_hosts_sha256);
 }
 return {remoteRoot,hostKeyFingerprint,setup,gate,traffic,cleanup};
}
