// Consume the original full Compile JSON and Client Blob/ZIP with two official
// local Cores. This material does not perform Push or confirm Node runtime.
import assert from 'node:assert/strict';
import {readFile,writeFile,open,readlink,mkdir} from 'node:fs/promises';
import {spawn,spawnSync} from 'node:child_process';
import {resolve} from 'node:path';
import {pathToFileURL} from 'node:url';
import {createHash} from 'node:crypto';
import {createServer} from 'node:http';
import {createConnection} from 'node:net';
const hash=b=>createHash('sha256').update(b).digest('hex');
const coreHash='64d46afb80adea1bf97a0d467e83f4a9ac1ebd0995891e84bca3f1a1d1affb1d';
export async function normalNative(root,input,expected) {
 const core=resolve(root,'xray'),children=[],events=[],commands=[];
 let marker,serverPath,serverOriginal;
 const store=(name,value)=>writeFile(resolve(root,name),JSON.stringify(value,null,2)+'\n');
 async function command(program,args,label) {
  const began=new Date().toISOString(),c=spawn(program,args,{stdio:['ignore','pipe','pipe']}),out=[],err=[];
  c.stdout.on('data',b=>out.push(b));c.stderr.on('data',b=>err.push(b));
  const result=await new Promise((ok,reject)=>{c.once('error',reject);c.once('exit',(exit,signal)=>ok({program,args,pid:c.pid,began,ended:new Date().toISOString(),exit,signal,stdout:Buffer.concat(out).toString(),stderr:Buffer.concat(err).toString()}))});
  commands.push(result);await store(label+'-command.json',result);return result;
 }
 async function start(path,label) {
  assert.equal(hash(await readFile(core)),coreHash);
  const test=await command(core,['run','-test','-config',path],label+'-config-test');assert.equal(test.exit,0,test.stderr);
  const log=await open(resolve(root,label+'-core.log'),'a',0o600);
  const c=spawn(core,['run','-config',path],{detached:true,stdio:['ignore',log.fd,log.fd]});children.push(c);
  c.closed=new Promise(ok=>c.once('exit',(exit,signal)=>ok({pid:c.pid,exit,signal})));
  const spawned=new Promise((ok,reject)=>{c.once('spawn',ok);c.once('error',reject)});
  await log.close();await spawned;
  const stat=await readFile(`/proc/${c.pid}/stat`,'utf8');
  await store(label+'-pid.json',{pid:c.pid,argv:[core,'run','-config',path],starttime:stat.slice(stat.lastIndexOf(') ')+2).split(' ')[19],exe:await readlink(`/proc/${c.pid}/exe`),binary_sha256:coreHash,config_sha256:hash(await readFile(path))});
  return c;
 }
 async function stop(c) {
  if(c.exitCode===null&&c.signalCode===null)process.kill(-c.pid,'SIGTERM');
  return c.closed;
 }
 async function ready(port,c) {
  for(let n=0;n<100;n++) {
   assert.equal(c.exitCode,null,'Core exited during readiness');assert.equal(c.signalCode,null);
   const yes=await new Promise(ok=>{const socket=createConnection({host:'127.0.0.1',port});socket.once('connect',()=>{socket.destroy();ok(true)});socket.once('error',()=>ok(false))});
   if(yes)return;await new Promise(ok=>setTimeout(ok,50));
  }
  throw Error('Local Core TCP readiness timeout');
 }
 async function setup(path) {
  serverPath=path;serverOriginal=await readFile(path);
  const version=await command(core,['version'],'local-official-version');assert.equal(version.exit,0);assert.ok(version.stdout.includes('26.7.28'));
  const wantedUpload=await readFile(resolve(root,'upload.bin')),reply=await readFile(resolve(root,'expected-download.bin'));
  marker=createServer(async(req,res)=>{
   const chunks=[];for await(const b of req)chunks.push(b);const body=Buffer.concat(chunks),index=events.length;
   await writeFile(resolve(root,'marker-upload-'+index+'.bin'),body);
   const match=body.equals(wantedUpload);events.push({at:new Date().toISOString(),bytes:body.length,upload_match:match,sha256:hash(body),response_sha256:hash(reply)});
   await store('marker-events.json',events);res.writeHead(match?200:422,{'Content-Length':reply.length});res.end(reply);
  });
  await new Promise((ok,reject)=>{marker.once('error',reject);marker.listen(input.ports.marker,'127.0.0.1',ok)});
  const server=await start(path,'server');await ready(input.ports.api,server);
 }
 async function traffic(path,label,success) {
  const original=await readFile(path),before=events.length;
  const client=await start(path,label);
  let curl,ended;
  try {
   await ready(input.ports.socks,client);
   curl=await command('curl',['--silent','--show-error','--fail','--max-time','8','--noproxy','','--socks5-hostname','127.0.0.1:'+input.ports.socks,'--data-binary','@'+resolve(root,'upload.bin'),'--output',resolve(root,label+'-response.bin'),'http://127.0.0.1:'+input.ports.marker+'/mkcp-legacy'],label+'-traffic');
  } finally {ended=await stop(client);await store(label+'-exit.json',ended)}
  assert.deepEqual(await readFile(path),original);assert.deepEqual(await readFile(serverPath),serverOriginal);
  const after=events.length;let response=null;
  if(success)assert.equal(curl.exit,0,curl.stderr);
  try {const b=await readFile(resolve(root,label+'-response.bin'));response={bytes:b.length,sha256:hash(b)};if(success)assert.deepEqual(b,await readFile(resolve(root,'expected-download.bin')))}catch(e){if(e.code!=='ENOENT')throw e;if(success)throw e}
  await store(label+'-result.json',{success_expected:success,original_config_sha256:hash(original),server_config_sha256:hash(serverOriginal),curl,process_exit:ended,markers_before:before,markers_after:after,response});
  if(success){assert.equal(after,before+1);assert.equal(events[before].upload_match,true);assert.equal(events[before].sha256,expected.payloads['upload.bin'].sha256);assert.equal(response.sha256,expected.payloads['expected-download.bin'].sha256)}
  else {assert.notEqual(curl.exit,0);assert.equal(after,before)}
 }
 async function cleanup() {
  const exits=[];for(const c of [...children].reverse())exits.push(await stop(c));
  if(marker)await new Promise(ok=>marker.close(ok));
  await store('local-core-cleanup.json',{at:new Date().toISOString(),children:exits,marker_closed:!!marker,marker_count:events.length,commands,server_original_unchanged:serverPath?(await readFile(serverPath)).equals(serverOriginal):null});
 }
 return {setup,traffic,cleanup};
}

// The SSH/bootstrap/systemd control unit below is adapted from the tracked
// hy2-udp-mask-chain proof. Only a fresh #2232 PM grant supplies custody/access;
// the stock xnode and Agent implement deployment and runtime confirmation.
const quote=s=>"'"+String(s).replaceAll("'","'\\''")+"'";
export async function remoteNative(root,input,providerPath,deps) {
 const {parse:losslessParse,stringify,LosslessNumber}=await import(pathToFileURL(resolve(deps,'web/node_modules/lossless-json/lib/esm/index.js')));
 const parse=raw=>losslessParse(String(raw),undefined,s=>Number.isSafeInteger(Number(s))?Number(s):new LosslessNumber(s));
 const provider=parse(await readFile(providerPath));
 assert.equal(provider.schema,'xui-hy2-mkcp-legacy-resource/v1');assert.equal(provider.user,'root');
 assert.equal(hash(await readFile(provider.key_path)),provider.key_sha256);assert.equal(hash(await readFile(provider.known_hosts_path)),provider.known_hosts_sha256);
 const resourceHash=hash(await readFile(providerPath));
 assert.equal(provider.control_owner,'PM15-2232');assert.equal(provider.writer,'PM15-2232');
 assert.ok(provider.grant);assert.ok(['10.1.2.22','10.1.2.23'].includes(provider.host));
 assert.deepEqual(provider.ports,input.ports);
 const remoteRoot=provider.remote_root,target=provider.user+'@'+provider.host;
 const options=['-F','/dev/null','-i',provider.key_path,'-o','BatchMode=yes','-o','IdentitiesOnly=yes','-o','GlobalKnownHostsFile=/dev/null','-o','ConnectTimeout=15','-o','StrictHostKeyChecking=yes','-o','UpdateHostKeys=no','-o','HostKeyAlgorithms='+provider.host_key_algorithm,'-o','UserKnownHostsFile='+provider.known_hosts_path];
 const fingerprint=spawnSync('ssh-keygen',['-lf',provider.known_hosts_path,'-E','sha256'],{encoding:'utf8'});assert.equal(fingerprint.status,0);const hostKeyFingerprint=fingerprint.stdout.split(/\s+/)[1];
 let reserved=false,unknownControl=false,baseline;
 const controlSource=String.raw`import datetime,hashlib,http.server,json,os,pathlib,shutil,signal,socket,stat,subprocess,sys,tarfile,time
os.umask(0o077)
root=pathlib.Path(${stringify(remoteRoot)})
bootid=${stringify(provider.boot_id)}
custody=pathlib.Path(${stringify(provider.custody_manifest_path)})
custody_hash=${stringify(provider.custody_manifest_sha256)}
machineid=${stringify(provider.machine_id)}
expected_canonical=${stringify(provider.canonical_before)}
expected_units=${stringify(provider.units_before)}
expected_ssh=${stringify(provider.ssh_before)}
expected_auth=${stringify(provider.auth_metadata_with_key)}
ports=${stringify(input.ports)}
nodeid=${stringify(input.node_id)}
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
def tree(path):
 p=pathlib.Path(path)
 if not os.path.lexists(p):return {}
 paths=[p]+(sorted(p.rglob('*')) if p.is_dir() and not p.is_symlink() else [])
 values={}
 for q in paths:
  st=q.lstat();v={'mode':st.st_mode&0o7777,'uid':st.st_uid,'gid':st.st_gid,'mtime_ns':st.st_mtime_ns,'ino':st.st_ino,'dev':st.st_dev}
  if stat.S_ISLNK(st.st_mode):v.update(kind='link',target=os.readlink(q))
  elif stat.S_ISDIR(st.st_mode):v.update(kind='dir')
  elif stat.S_ISREG(st.st_mode):v.update(kind='file',bytes=st.st_size,sha256=hashlib.sha256(q.read_bytes()).hexdigest())
  else:raise RuntimeError('unexpected canonical object kind')
  values['.' if q==p else str(q.relative_to(p))]=v
 return values
def canonical():return {p:tree(p) for p in expected_canonical}
def proc(pid):
 p=pathlib.Path('/proc')/str(pid);raw=(p/'stat').read_text().rsplit(') ',1)[1].split();return {'pid':pid,'state':raw[0],'starttime':raw[19],'exe':os.readlink(p/'exe'),'argv':(p/'cmdline').read_bytes().decode().split('\0')[:-1]}
def service(name):
 r=run(['systemctl','show',name,'-p','LoadState','-p','ActiveState','-p','MainPID','-p','UnitFileState'],False);return dict(v.split('=',1) for v in r['stdout'].splitlines() if '=' in v)
def identity():
 assert pathlib.Path('/etc/machine-id').read_text().strip()==machineid
 assert pathlib.Path('/proc/sys/kernel/random/boot_id').read_text().strip()==bootid
 assert pathlib.Path('/proc/1/comm').read_text().strip()=='systemd'
 manifest=custody.read_bytes()
 assert hashlib.sha256(manifest).hexdigest()==custody_hash
 return json.loads(manifest)['objects']
def inventory():
 identity()
 return {'at':now(),'machine_id':machineid,'boot_id':bootid,'custody_manifest_sha256':custody_hash,'disk_free':shutil.disk_usage('/opt').free,'services':{u:service(u) for u in ['xray.service','xnode-agent.service']},'listeners':run(['ss','-H','-lntup'])['stdout']}
def clear_ports(state):
 endpoints=[line.split()[4] for line in state['listeners'].splitlines()]
 listening={int(endpoint.rsplit(':',1)[1]) for endpoint in endpoints if endpoint.rsplit(':',1)[1].isdigit()}
 assert not listening.intersection(ports.values()),listening
 assert 22 in listening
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
 assert len(protected)==${stringify(provider.custody_object_count)} and set(protected)==set(expected_canonical)
 assert not os.path.lexists(root) and not os.path.lexists('/run/xui/agent.sock')
 before=inventory()
 before.update(canonical=canonical(),ssh=service('ssh.service'),auth_metadata={k:v for k,v in meta('/root/.ssh/authorized_keys').items() if k!='bytes'})
 clear_ports(before)
 assert before['canonical']==expected_canonical and sum(len(v) for v in before['canonical'].values())==${stringify(provider.canonical_object_count)}
 assert before['services']==expected_units and before['ssh']==expected_ssh and before['auth_metadata']==expected_auth
 root.mkdir(mode=0o700)
 save('before.json',before)
 preserved=root/'canonical-before';preserved.mkdir(mode=0o700)
 for path in protected:
  destination=preserved/path.lstrip('/');destination.parent.mkdir(parents=True,exist_ok=True)
  os.rename(path,destination)
 original={path:tree(preserved/path.lstrip('/')) for path in protected}
 assert original==expected_canonical
 save('canonical-before-manifest.json',{'at':now(),'objects':original,'preserved_path':str(preserved),'content_and_inodes_unchanged':True})
 run(['systemctl','daemon-reload'])
 assert all(not os.path.lexists(p) for p in protected)
 print(json.dumps(before))
elif mode=='bootstrap':
 assert (root/'before.json').exists() and meta(root/'xray')['sha256']==corehash
 assert meta(root/'official-core.zip')['sha256']=='8195d909f1109b8f3d99eefe401a3c451d7bf4af71f24d3815420f77e5dd2a40'
 api=ports['api'];cfg={'api':{'tag':'api','services':['HandlerService','StatsService']},'stats':{},'policy':{'system':{'statsInboundUplink':True,'statsInboundDownlink':True,'statsOutboundUplink':True,'statsOutboundDownlink':True}},'inbounds':[{'tag':'api','listen':'127.0.0.1','port':api,'protocol':'dokodemo-door','settings':{'address':'127.0.0.1'}}],'outbounds':[{'protocol':'freedom'}],'routing':{'rules':[{'type':'field','inboundTag':['api'],'outboundTag':'api'}]}}
 identity()
 supplied={'node_id':nodeid,'node_release':'0.0.0-dev','core':{'type':'xray','version':'26.7.28','api_address':'127.0.0.1:'+str(api)},'agent_binary':str(root/'xnode-agent'),'agent_sha256':meta(root/'xnode-agent')['sha256'],'cli_sha256':meta(root/'xnode')['sha256'],'core_archive':str(root/'official-core.zip'),'core_archive_sha256':meta(root/'official-core.zip')['sha256'],'core_config':cfg,'task_id':'mkcp-legacy-initial-'+nodeid,'plan_id':'mkcp-legacy-initial-'+nodeid};save('bootstrap-input.json',supplied)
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
  curl=run(['curl','--silent','--show-error','--max-time','8','--noproxy','','--socks5-hostname','127.0.0.1:'+str(ports['socks']),'--data-binary','@'+str(body),'--output',str(root/'consumer'/(label+'-response.bin')),'http://127.0.0.1:'+str(ports['marker'])+'/mkcp-legacy'],False)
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
 exits={}
 for unit in ['xnode-agent.service','xray.service']:
  exits[unit]=run(['systemctl','show',unit,'-p','ExecMainCode','-p','ExecMainStatus','-p','Result'])
  since=datetime.datetime.fromisoformat(json.loads((root/'before.json').read_text())['at'])
  journal=run(['journalctl','--no-pager','-o','short-iso-precise','--since','@'+str(int(since.timestamp())),'-u',unit],False)
  (root/(unit+'.journal')).write_text(journal['stdout'])
 v={'at':now(),'after':after,'stop_results':stopped,'unit_exits':exits,'consumer_exits':consumer_exits,'canonical_files_and_state_preserved':True,'no_remote_control_request_inflight':True}
 # Preserve this run's own state before returning the original opaque objects.
 for name,path in [('node-state.db','/var/lib/xui/state.db'),('agent-config.json','/etc/xui/agent/config.json'),('active-core.json','/etc/xui/core/config.json')]:
  if pathlib.Path(path).exists():shutil.copy2(path,root/name)
 current=canonical();save('canonical-after-manifest.json',{'at':now(),'objects':current})
 preserved=root/'canonical-before'
 assert {path:tree(preserved/path.lstrip('/')) for path in expected_canonical}==expected_canonical
 retained=root/'canonical-after';retained.mkdir(mode=0o700)
 for path in expected_canonical:
  destination=retained/path.lstrip('/');destination.parent.mkdir(parents=True,exist_ok=True)
  if os.path.lexists(path):os.rename(path,destination)
  original=preserved/path.lstrip('/');assert os.path.lexists(original) and not os.path.lexists(path)
  os.rename(original,path)
 run(['systemctl','daemon-reload'])
 restored=inventory();restored.update(canonical=canonical(),ssh=service('ssh.service'))
 clear_ports(restored)
 assert restored['canonical']==expected_canonical and restored['services']==expected_units and restored['ssh']==expected_ssh
 restoration={'at':now(),'canonical_exact':True,'content_mode_owner_mtime_inode_exact':True,'original_state_not_deleted_or_replayed':True,'units_exact':True,'ssh_exact':True,'own_after_preserved':str(retained),'restored':restored}
 save('canonical-restoration.json',restoration);v['restoration']=restoration
 save('final-control.json',v)
 with tarfile.open(root/'evidence.tar','w') as archive:
  for p in root.iterdir():
   if p.name not in ['evidence.tar','xnode','xnode-agent','xray','official-core.zip','canonical-before','canonical-after']:archive.add(p,arcname=p.name)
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
  const before=parse(await shell('ssh',['-p',String(provider.ssh_port),...options,target,'python3 -c '+quote(controlSource)+' reserve'],'remote-before'));reserved=true;assert.equal(before.machine_id,provider.machine_id);
  await upload(['xnode','xnode-agent','xray','official-core.zip','upload.bin','expected-download.bin'].map(n=>resolve(root,n)),remoteRoot+'/','upload-build');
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
 return {remoteRoot,resourceHash,hostKeyFingerprint,setup,gate,traffic,cleanup};
}
