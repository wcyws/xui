// Normal SSH/CLI/bootstrap/systemd/UDS control. Process, marker and original
// Blob receipts are adapted from vless-tcp-sudoku-proof/normal-native.mjs;
// provisioning uses the real cold bootstrap in this task's new namespace.
import assert from 'node:assert/strict';
import {readFile,writeFile,mkdir} from 'node:fs/promises';
import {spawnSync} from 'node:child_process';
import {resolve} from 'node:path';
import {createHash} from 'node:crypto';
import {pathToFileURL} from 'node:url';
const hash=b=>createHash('sha256').update(b).digest('hex');
const quote=s=>"'"+String(s).replaceAll("'","'\\''")+"'";
export async function normalNative(root,input,providerPath) {
 const {parse:losslessParse,stringify,LosslessNumber}=await import(pathToFileURL(resolve('.local/header-custom/deps/web/node_modules/lossless-json/lib/esm/index.js')));
 const parse=raw=>losslessParse(String(raw),undefined,s=>Number.isSafeInteger(Number(s))?Number(s):new LosslessNumber(s));
 const provider=parse(await readFile(providerPath));
 assert.equal(provider.schema,'xui-header-custom-resource/v1');assert.equal(provider.user,'root');
 assert.equal(hash(await readFile(provider.key_path)),provider.key_sha256);assert.equal(hash(await readFile(provider.known_hosts_path)),provider.known_hosts_sha256);
 assert.deepEqual(input.ports,provider.ports);assert.ok(provider.remote_root.startsWith('/opt/xui-pm15-2222-'));
 const remoteRoot=provider.remote_root,target=provider.user+'@'+provider.host;
 const options=['-F','/dev/null','-i',provider.key_path,'-o','BatchMode=yes','-o','ConnectTimeout=15','-o','StrictHostKeyChecking=yes','-o','UpdateHostKeys=no','-o','HostKeyAlgorithms='+provider.host_key_algorithm,'-o','UserKnownHostsFile='+provider.known_hosts_path];
 const fingerprint=spawnSync('ssh-keygen',['-lf',provider.known_hosts_path,'-E','sha256'],{encoding:'utf8'});assert.equal(fingerprint.status,0);const hostKeyFingerprint=fingerprint.stdout.split(/\s+/)[1];
 let reserved=false,unknownControl=false,baseline;
 const controlSource=String.raw`import datetime,hashlib,http.server,json,os,pathlib,shutil,signal,socket,subprocess,sys,tarfile,time,zipfile
root=pathlib.Path(${stringify(remoteRoot)})
namespace=${stringify(provider.namespace)}
ports=${stringify(input.ports)}
nodeid=${stringify(input.node_id)}
budget=${provider.node_memory_bytes}
diskbudget=${provider.node_disk_initial_budget_bytes}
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
def inventory():
 keys=[pathlib.Path('/root/.ssh/authorized_keys'),*sorted(pathlib.Path('/etc/ssh').glob('ssh_host_*_key*'))]
 return {'at':now(),'hostname':socket.gethostname(),'machine_id':pathlib.Path('/etc/machine-id').read_text().strip(),'pid1':pathlib.Path('/proc/1/comm').read_text().strip(),'memory_max':pathlib.Path('/sys/fs/cgroup/memory.max').read_text().strip(),'memory_events':pathlib.Path('/sys/fs/cgroup/memory.events').read_text(),'disk_free':shutil.disk_usage('/opt').free,'root_exists':root.exists(),'keys':{str(p):meta(p) for p in keys},'services':{u:service(u) for u in ['xray.service','xnode-agent.service']},'listeners':run(['ss','-H','-lntup'])['stdout']}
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
 before=inventory();assert before['hostname']==namespace and before['pid1']=='systemd' and before['memory_max']==str(budget)
 assert not before['root_exists'] and before['disk_free']>diskbudget
 protected=['/usr/local/bin/xnode','/usr/local/bin/xnode-agent','/etc/xui/agent/config.json','/etc/xui/core/config.json','/var/lib/xui/state.db','/var/lib/xui/bootstrap-input.json','/opt/xui/cores/xray/26.7.28/xray','/etc/systemd/system/xnode-agent.service','/etc/systemd/system/xray.service','/run/xui/agent.sock']
 assert all(not os.path.lexists(p) for p in protected),{p:os.path.lexists(p) for p in protected}
 for p in ['api','vless','socks','marker']:
  with socket.socket() as s:s.setsockopt(socket.SOL_SOCKET,socket.SO_REUSEADDR,1);s.bind(('127.0.0.1',ports[p]))
 root.mkdir(mode=0o700);save('before.json',before);print(json.dumps(before))
elif mode=='bootstrap':
 assert (root/'before.json').exists() and meta(root/'xray')['sha256']==corehash
 with zipfile.ZipFile(root/'official-core.zip','w',compression=zipfile.ZIP_DEFLATED) as z:z.write(root/'xray','xray')
 api=ports['api'];cfg={'api':{'tag':'api','services':['HandlerService','StatsService']},'stats':{},'policy':{'system':{'statsInboundUplink':True,'statsInboundDownlink':True,'statsOutboundUplink':True,'statsOutboundDownlink':True}},'inbounds':[{'tag':'api','listen':'127.0.0.1','port':api,'protocol':'dokodemo-door','settings':{'address':'127.0.0.1'}}],'outbounds':[{'protocol':'freedom'}],'routing':{'rules':[{'type':'field','inboundTag':['api'],'outboundTag':'api'}]}}
 supplied={'node_id':nodeid,'node_release':'0.0.0-dev','core':{'type':'xray','version':'26.7.28','api_address':'127.0.0.1:'+str(api)},'agent_binary':str(root/'xnode-agent'),'agent_sha256':meta(root/'xnode-agent')['sha256'],'cli_sha256':meta(root/'xnode')['sha256'],'core_archive':str(root/'official-core.zip'),'core_archive_sha256':meta(root/'official-core.zip')['sha256'],'core_config':cfg,'task_id':'header-custom-initial-'+nodeid,'plan_id':'header-custom-initial-'+nodeid};save('bootstrap-input.json',supplied)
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
 save('marker-pid.json',proc(os.getpid()));http.server.HTTPServer(('127.0.0.1',ports['marker']),Handler).serve_forever()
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
  curl=run(['curl','--silent','--show-error','--max-time','8','--socks5-hostname','127.0.0.1:'+str(ports['socks']),'--data-binary','@'+str(body),'--output',str(root/'consumer'/(label+'-response.bin')),'http://127.0.0.1:'+str(ports['marker'])+'/header-custom'],False)
  after=len((root/'marker-events.jsonl').read_text().splitlines()) if (root/'marker-events.jsonl').exists() else 0
 finally:
  if p.poll() is None:p.terminate()
  code=p.wait();save('consumer/'+label+'-exit.json',{'pid':p.pid,'exit':code})
 v={'config_test':tested,'process':identity,'exit':code,'curl':curl,'markers_before':before,'markers_after':after,'blob_sha256':meta(cfg)['sha256'],'response':meta(root/'consumer'/(label+'-response.bin')) if (root/'consumer'/(label+'-response.bin')).exists() else None};save('consumer/'+label+'-result.json',v);print(json.dumps(v))
elif mode=='cleanup':
 before=json.loads((root/'before.json').read_text());stopped=[]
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
 for unit,binary in [('xnode-agent.service','/usr/local/bin/xnode-agent'),('xray.service','/opt/xui/cores/xray/26.7.28/xray')]:
  state=service(unit)
  if int(state.get('MainPID','0')):
   owner=proc(int(state['MainPID']));assert owner['exe']==binary
   assert meta(binary)['sha256']==meta(root/('xnode-agent' if unit.startswith('xnode') else 'xray'))['sha256'];stopped.append(run(['systemctl','stop',unit]))
 for p in ['api','vless','socks','marker']:
  with socket.socket() as s:s.setsockopt(socket.SOL_SOCKET,socket.SO_REUSEADDR,1);s.bind(('127.0.0.1',ports[p]))
 after=inventory();assert before['keys']==after['keys'] and before['machine_id']==after['machine_id'];assert all(int(v.get('MainPID','0'))==0 for v in after['services'].values())
 for unit in ['xnode-agent.service','xray.service']:
  journal=run(['journalctl','--no-pager','-o','short-iso-precise','-u',unit],False);(root/(unit+'.journal')).write_text(journal['stdout'])
 v={'at':now(),'after':after,'stop_results':stopped,'canonical_files_and_state_preserved':True,'no_remote_control_request_inflight':True};save('final-control.json',v)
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
  if(program==='ssh'&&(r.status===null||r.status===255))unknownControl=true;
  assert.equal(r.status,0,r.stderr?.slice(-1500));return r.stdout;
 }
 const ssh=(cmd,label)=>shell('ssh',['-p',String(provider.ssh_port),...options,target,cmd],label);
 const upload=(files,dest,label)=>shell('scp',['-P',String(provider.ssh_port),...options,...files,target+':'+dest],label);
 async function remote(mode,label,...args) {return parse(await ssh(['python3',quote(remoteRoot+'/control.py'),quote(mode),...args.map(quote)].join(' '),label));}
 async function setup() {
  await writeFile(resolve(root,'native-control.py'),controlSource,{mode:0o600});
  const before=parse(await shell('ssh',['-p',String(provider.ssh_port),...options,target,'python3 -c '+quote(controlSource)+' reserve'],'remote-before'));reserved=true;assert.equal(before.hostname,provider.namespace);
  await upload(['xnode','xnode-agent','xray','upload.bin','expected-download.bin'].map(n=>resolve(root,n)),remoteRoot+'/','upload-build');
  await upload([resolve(root,'native-control.py')],remoteRoot+'/control.py','upload-control');
  await ssh('mkdir -p -m 700 '+quote(remoteRoot+'/node/var/lib/xui')+' '+quote(remoteRoot+'/consumer'),'prepare-evidence-paths');
  await upload(['proof-server.crt','proof-server.key'].map(n=>resolve(root,'node/var/lib/xui',n)),remoteRoot+'/node/var/lib/xui/','upload-certificates');
  const hashes=await ssh('sha256sum '+['xnode','xnode-agent','xray'].map(n=>quote(remoteRoot+'/'+n)).join(' '),'remote-build-hashes');for(const n of ['xnode','xnode-agent','xray'])assert.ok(hashes.includes(hash(await readFile(resolve(root,n)))+'  '+remoteRoot+'/'+n));
  await remote('bootstrap','real-bootstrap');
  await ssh('nohup python3 '+quote(remoteRoot+'/control.py')+' marker > '+quote(remoteRoot+'/marker.log')+' 2>&1 < /dev/null &','start-marker');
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
