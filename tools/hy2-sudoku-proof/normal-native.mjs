// Ordinary native provision/consumer adapter. The control functions are reused
// from native.mjs; its historical top-level runner and diagnostic overlays are unused.
import assert from 'node:assert/strict';
import {readFile,writeFile,mkdir,copyFile} from 'node:fs/promises';
import {spawnSync} from 'node:child_process';
import {resolve} from 'node:path';
import {createHash} from 'node:crypto';
const controlSource = String.raw`import datetime,hashlib,json,os,pathlib,re,shutil,signal,subprocess,sys,tarfile,time,traceback
root=pathlib.Path('/opt/pm15-2211-normal3312-r2')
unit='xui-pm15-2211-normal3312-r2.service'
targets={'xnode':'/usr/local/bin/xnode','config':'/etc/xui/agent/config.json','unit':'/etc/systemd/system/xray.service'}
def now(): return datetime.datetime.now(datetime.timezone.utc).isoformat()
def save(name,value): (root/name).write_text(json.dumps(value,indent=2)+'\n')
def run(args,check=True):
 began=now(); p=subprocess.Popen(args,stdout=subprocess.PIPE,stderr=subprocess.PIPE); out,err=p.communicate()
 r={'args':args,'pid':p.pid,'began':began,'ended':now(),'status':p.returncode if p.returncode>=0 else None,'signal':signal.Signals(-p.returncode).name if p.returncode<0 else None,'stdout':out.decode(),'stderr':err.decode()}
 if root.exists():
  with (root/'commands.jsonl').open('a') as f: f.write(json.dumps(r)+'\n')
 if check and p.returncode!=0: raise RuntimeError(json.dumps(r))
 return r
def meta(path):
 p=pathlib.Path(path); s=p.stat(); return {'sha256':hashlib.sha256(p.read_bytes()).hexdigest(),'mode':s.st_mode&0o7777,'uid':s.st_uid,'gid':s.st_gid,'mtime_ns':s.st_mtime_ns,'symlink':p.is_symlink()}
def directory(path):
 p=pathlib.Path(path); s=p.stat()
 return {'path':str(p),'mode':s.st_mode&0o7777,'uid':s.st_uid,'gid':s.st_gid,'symlink':p.is_symlink(),'directory':p.is_dir(),'writable':os.access(p,os.W_OK),'executable':os.access(p,os.X_OK)}
def proc(pid):
 p=pathlib.Path('/proc')/str(pid); raw=(p/'stat').read_text().rsplit(') ',1)[1].split()
 return {'pid':pid,'state':raw[0],'starttime':raw[19],'exe':os.readlink(p/'exe'),'argv':(p/'cmdline').read_bytes().decode().split('\0')[:-1]}
def service(name):
 r=run(['systemctl','show',name,'-p','ActiveState','-p','SubState','-p','MainPID','-p','DropInPaths','-p','UnitFileState'])
 return dict(l.split('=',1) for l in r['stdout'].splitlines() if '=' in l)
def inventory():
 keys=[pathlib.Path('/root/.ssh/authorized_keys'),*sorted(pathlib.Path('/etc/ssh').glob('ssh_host_*_key*'))]
 return {'at':now(),'pid1':pathlib.Path('/proc/1/comm').read_text().strip(),'machine':os.uname().machine,'root_exists':os.path.lexists(root),'parent_chain':[directory(p) for p in reversed(root.parents)],'parent_mount':run(['findmnt','-J','-T',str(root.parent),'-o','TARGET,FSTYPE,OPTIONS']),'socket_exists':os.path.lexists('/run/xui/agent.sock'),
  'runtime_parent_exists':os.path.lexists('/run/xui'),'socket_lock_exists':os.path.lexists('/run/xui/agent.sock.lock'),
  'services':{u:service(u) for u in ['xray.service','xnode-agent.service']},'files':{k:meta(p) for k,p in targets.items()},
  'installed_core':meta('/opt/xui/cores/xray/26.7.28/xray'),'installed_core_version':run(['/opt/xui/cores/xray/26.7.28/xray','version']),
  'task_service':run(['systemctl','show',unit,'-p','LoadState','-p','ActiveState','-p','MainPID'],False),
  'keys':{str(p):meta(p) for p in keys},'host_key_fingerprints':{str(p):{'algorithm':p.read_text().split()[0],'fingerprint':run(['ssh-keygen','-lf',str(p),'-E','sha256'])['stdout'].split()[1]} for p in keys if p.name.endswith('.pub')},'protected':{str(pid):proc(pid) for pid in [602,608,637]},'listeners':run(['ss','-H','-lntup'])}
def loaded(label):
 state=service('xray.service'); assert state['ActiveState']=='active' and int(state['MainPID'])>0
 p=proc(int(state['MainPID'])); expected=[p['exe'],'run','-config',str(root/'node/var/lib/xui/active.json')]
 assert p['argv']==expected and p['exe'] in [str(root/'xray'),'/opt/xui/cores/xray/26.7.28/xray'] and meta(p['exe'])['sha256']==meta(root/'xray')['sha256']
 get=run(['busctl','--system','--json=short','call','org.freedesktop.systemd1','/org/freedesktop/systemd1','org.freedesktop.systemd1.Manager','GetUnit','s','xray.service'])
 obj=json.loads(get['stdout']); assert obj['type']=='o' and len(obj['data'])==1
 ex=run(['busctl','--system','--json=short','get-property','org.freedesktop.systemd1',obj['data'][0],'org.freedesktop.systemd1.Service','ExecStart'])
 value={'at':now(),'service':state,'process':p,'getunit':get,'execstart':ex,'config':meta(root/'node/var/lib/xui/active.json'),'core':meta(root/'xray')};save(label+'.json',value);return value
mode=sys.argv[1]
if mode=='inventory': print(json.dumps(inventory()))
elif mode=='reserve':
 before=inventory();
 for p in before['parent_chain']: assert p['directory'] and not p['symlink'] and p['uid']==0 and p['gid']==0 and p['mode']==0o755 and p['writable'] and p['executable']
 options=json.loads(before['parent_mount']['stdout'])['filesystems'][0]['options'].split(',');assert 'rw' in options and 'noexec' not in options
 assert before['pid1']=='systemd' and before['machine']=='x86_64'
 assert before['installed_core']['sha256']=='64d46afb80adea1bf97a0d467e83f4a9ac1ebd0995891e84bca3f1a1d1affb1d' and '26.7.28' in before['installed_core_version']['stdout'] and '5ca6f4b' in before['installed_core_version']['stdout']
 assert not before['root_exists'] and not before['socket_exists'] and not before['runtime_parent_exists'] and not before['socket_lock_exists']
 assert not re.search(r':3342[3456]\s',before['listeners']['stdout'])
 task=dict(l.split('=',1) for l in before['task_service']['stdout'].splitlines() if '=' in l);assert task['LoadState']=='not-found' and task['ActiveState']=='inactive' and task['MainPID']=='0'
 for state in before['services'].values(): assert state['ActiveState']=='inactive' and state['MainPID']=='0' and state['UnitFileState']=='disabled' and not state['DropInPaths']
 assert all(not v['symlink'] for v in before['files'].values())
 root.mkdir(mode=0o700);(root/'before').mkdir(mode=0o700)
 for name,path in targets.items():
  shutil.copy2(path,root/'before'/name); os.chown(root/'before'/name,before['files'][name]['uid'],before['files'][name]['gid'])
 save('before/manifest.json',before); print(json.dumps(before))
elif mode=='initial':
 assert (root/'before/manifest.json').exists()
 assert meta(root/'xray')['sha256']=='64d46afb80adea1bf97a0d467e83f4a9ac1ebd0995891e84bca3f1a1d1affb1d'
 installed=pathlib.Path('/opt/xui/cores/xray/26.7.28/xray')
 if installed.exists(): assert meta(installed)['sha256']==meta(root/'xray')['sha256']
 else:
  installed.parent.mkdir(parents=True,exist_ok=True);shutil.copy2(root/'xray',installed);os.chmod(installed,0o755)
 run([str(installed),'version'])
 run([str(root/'xray'),'version'])
 for name,src in [('xnode','xnode'),('config','agent-config.json'),('unit','xray.service')]:
  shutil.copyfile(root/src,targets[name]);os.chmod(targets[name],{'xnode':0o755,'config':0o600,'unit':0o644}[name]);os.chown(targets[name],0,0)
 run(['systemctl','daemon-reload']);run(['systemctl','start','xray.service']); print(json.dumps(loaded('initial-core')))
elif mode=='agent':
 run(['systemd-run','--unit='+unit,'--property=Type=exec','--property=Restart=no','--property=RuntimeDirectory=xui','--property=RuntimeDirectoryMode=0755',str(root/'xnode-agent')])
 for n in range(300):
  if pathlib.Path('/run/xui/agent.sock').exists(): break
  time.sleep(.1)
 else: raise RuntimeError('Agent socket readiness timeout')
 state=service(unit); assert state['ActiveState']=='active' and int(state['MainPID'])>0
 parent=pathlib.Path('/run/xui').stat()
 value={'at':now(),'service':state,'process':proc(int(state['MainPID'])),'socket_inode':pathlib.Path('/run/xui/agent.sock').stat().st_ino,'runtime_parent':{'inode':parent.st_ino,'mode':parent.st_mode&0o7777,'uid':parent.st_uid,'gid':parent.st_gid},'socket_lock':meta('/run/xui/agent.sock.lock')};save('agent-identity.json',value);print(json.dumps(value))
elif mode=='observe': print(json.dumps(loaded('after-push-core')))
elif mode=='marker':
 log=(root/'marker.log').open('ab'); p=subprocess.Popen([sys.executable,str(root/'marker.py')],stdout=log,stderr=log,start_new_session=True); save('marker-pid.json',proc(p.pid)); print(json.dumps(proc(p.pid)))
elif mode=='traffic':
 label=sys.argv[2]; cfg=root/'consumer'/ (label+'.json'); body=root/'consumer'/ (label+'-payload.txt')
 tested=run([str(root/'xray'),'run','-test','-config',str(cfg)])
 log=(root/'consumer'/ (label+'.log')).open('ab'); p=subprocess.Popen([str(root/'xray'),'run','-config',str(cfg)],stdout=log,stderr=log,start_new_session=True)
 identity=proc(p.pid); save('consumer/'+label+'-pid.json',identity)
 try:
  for n in range(300):
   assert p.poll() is None,'consumer exited before readiness'
   try:
    sock=__import__('socket').create_connection(('127.0.0.1',33425),.05);sock.close();break
   except OSError: time.sleep(.01)
  else: raise RuntimeError('consumer readiness timeout')
  before=(root/'marker-events.jsonl').read_text().count('\n') if (root/'marker-events.jsonl').exists() else 0
  result=run(['curl','--silent','--show-error','--max-time','8','--socks5-hostname','127.0.0.1:33425','--data-binary','@'+str(body),'http://127.0.0.1:33426/marker'],False)
  after=(root/'marker-events.jsonl').read_text().count('\n') if (root/'marker-events.jsonl').exists() else 0
 finally:
  if p.poll() is None: p.terminate()
  code=p.wait();save('consumer/'+label+'-exit.json',{'pid':p.pid,'returncode':code})
 value={'config_test':tested,'process':identity,'exit':code,'curl':result,'markers_before':before,'markers_after':after,'blob_sha256':meta(cfg)['sha256']};save('consumer/'+label+'-result.json',value);print(json.dumps(value))
elif mode=='cleanup':
 if (root/'marker-pid.json').exists():
  marker=json.loads((root/'marker-pid.json').read_text())
  try:
   actual=proc(marker['pid']);assert actual['starttime']==marker['starttime'] and str(root/'marker.py') in actual['argv'];os.kill(marker['pid'],signal.SIGTERM)
   for n in range(300):
    if not pathlib.Path('/proc/'+str(marker['pid'])).exists() or proc(marker['pid'])['state']=='Z':break
    time.sleep(.01)
   else:raise RuntimeError('marker not stopped')
  except FileNotFoundError:pass

 before=json.loads((root/'before/manifest.json').read_text()); results=[]
 # Only these two units belong to this attempt; the original Agent is untouched.
 # Initial was requested, but only actual changed files/owned services need recovery.
 for p in pathlib.Path('/proc').glob('[0-9]*/cmdline'):
  try:
   args=p.read_bytes().split(b'\0')
   assert not (b'python3' in args and str(root).encode() in b''.join(args) and args[-2:-1] in [[b'initial'],[b'agent']]),'remote request still executing'
  except (FileNotFoundError,ProcessLookupError): pass
 agent=service(unit)
 if int(agent['MainPID'])>0:
  assert proc(int(agent['MainPID']))['exe']==str(root/'xnode-agent')
  results.append(run(['systemctl','stop',unit]))
 current=service('xray.service')
 if int(current['MainPID'])>0:
  p=proc(int(current['MainPID'])); assert p['exe'] in [str(root/'xray'),'/opt/xui/cores/xray/26.7.28/xray'] and p['argv'][-1]==str(root/'node/var/lib/xui/active.json')
  results.append(run(['systemctl','stop','xray.service']))
 assert service('xray.service')['MainPID']=='0'
 assert run(['systemctl','show',unit,'-p','MainPID','--value'],False)['stdout'].strip() in ['0','']
 restored=[]
 for name,path in targets.items():
  v=before['files'][name]
  if any(meta(path)[k]!=v[k] for k in ['sha256','mode','uid','gid','mtime_ns']):
   shutil.copy2(root/'before'/name,path);os.chmod(path,v['mode']);os.chown(path,v['uid'],v['gid']);restored.append(name)
 if restored: run(['systemctl','daemon-reload'])
 for name,path in targets.items():
  after=meta(path)
  for k in ['sha256','mode','uid','gid','mtime_ns']: assert after[k]==before['files'][name][k],(name,k)
 for name in ['agent','core']:
  since=before['at'].split('.')[0].replace('T',' ')+' UTC'
  journal=run(['journalctl','--no-pager','-o','short-iso-precise','-u',unit if name=='agent' else 'xray.service','--since',since],False)
  (root/(name+'.journal')).write_text(journal['stdout'])
 after=inventory()
 for u,v in after['services'].items(): assert v['ActiveState']=='inactive' and v['MainPID']=='0' and v['UnitFileState']=='disabled'
 for name,v in before['keys'].items(): assert after['keys'][name]==v
 for pid,v in before['protected'].items():
  for k in ['pid','starttime','exe','argv']: assert after['protected'][pid][k]==v[k]
 assert not after['socket_exists'] and not after['runtime_parent_exists'] and not after['socket_lock_exists'] and not re.search(r':3342[3456]\s',after['listeners']['stdout'])
 leftovers=[]
 for p in pathlib.Path('/proc').glob('[0-9]*/cmdline'):
  try:
   args=p.read_bytes().split(b'\0')
   if any(a.startswith(str(root).encode()) for a in args): leftovers.append(int(p.parent.name))
  except (FileNotFoundError,ProcessLookupError): pass
 assert not leftovers,leftovers
 value={'at':now(),'stop_results':results,'restored_files':restored,'after':after,'root_processes':leftovers};save('final-control.json',value)
 # Retain new run evidence locally, excluding the three original private backups.
 with tarfile.open(root/'evidence.tar','w') as archive:
  for p in root.iterdir():
   if p.name not in ['before','evidence.tar','prepare','xnode','xnode-agent','xray']: archive.add(p,arcname=p.name)
  archive.add(root/'before/manifest.json',arcname='before-metadata.json')
 print(json.dumps(value))
else: raise RuntimeError('unknown mode')`;
const quote = s => "'"+s.replaceAll("'", "'\\''")+"'";
export async function normalNative(root,input,ports,deps) {
 assert.deepEqual([ports.api,ports.hy2,ports.socks,ports.marker],[33423,33424,33425,33426]);
 assert.ok(new Date()<new Date('2026-11-01T16:00:00Z'));
 const profile=JSON.parse(spawnSync('sudo',['-n','cat','/work/xui/.local/user-resources/certificate-frt-20261020/authorization.json'],{encoding:'utf8'}).stdout);
 assert.equal(profile.ssh_host,'154.36.144.141');assert.equal(profile.ssh_user,'root');
 const remoteRoot='/opt/pm15-2211-normal3312-r2',target='root@'+profile.ssh_host;
 const buildRoot=resolve('.local/hy2-sudoku-native/normal3312-r1');
 const buildManifest=JSON.parse(await readFile(buildRoot+'-source/manifest.json'));
 for(const [path,sha] of Object.entries(buildManifest.files))if(!path.endsWith('run.mjs')&&!path.endsWith('normal-native.mjs')&&!path.endsWith('README.md'))assert.equal(createHash('sha256').update(await readFile(resolve(path))).digest('hex'),sha,'Reused build source changed: '+path);
 async function reuseBuild(binary,label) {
  const original=JSON.parse(await readFile(resolve(buildRoot,label+'.json')));assert.equal(original.exit,0);
  if(binary==='controller')for(const label of ['typecheck','spa-build'])assert.equal(JSON.parse(await readFile(resolve(buildRoot,label+'.json'))).exit,0);
  const source=resolve(buildRoot,binary),sha=createHash('sha256').update(await readFile(source)).digest('hex');
  const built=JSON.parse(await readFile(buildRoot+'-source/actual-go-build-info.json'));
  assert.equal(sha,built[binary].sha256);
  await copyFile(source,resolve(root,binary));
  await writeFile(resolve(root,label+'.json'),JSON.stringify({reused:true,source,sha256:sha,original_head:buildManifest.head,original_command:original,verification:buildRoot+'-source/actual-go-build-info.json'},null,2));
 }
 const options=['-i',profile.ssh_private_key,'-o','BatchMode=yes','-o','ConnectTimeout=15','-o','StrictHostKeyChecking=no','-o','UserKnownHostsFile=/dev/null','-o','LogLevel=ERROR'];
 let reserved=false,initial=false,baseline,unknownControl=false;
 async function shell(args,label) {
  const began=new Date().toISOString(),r=spawnSync('sudo',['-n','--',...args],{encoding:'utf8',maxBuffer:32*1024*1024});
  await writeFile(resolve(root,label+'.json'),JSON.stringify({began,ended:new Date().toISOString(),program:args[0],args:args.slice(1),status:r.status,signal:r.signal,stdout:r.stdout,stderr:r.stderr},null,2),{mode:0o600});
  if(args[0]==='ssh' && (r.status===null || r.status===255))unknownControl=true;
  assert.equal(r.status,0,r.stderr?.slice(-2000));return r.stdout;
 }
 async function remote(mode,label,...args) {return JSON.parse(await shell(['ssh',...options,target,'python3 -c '+quote(controlSource)+' '+[mode,...args].map(quote).join(' ')],label));}
 async function upload(files,dir,label) {await shell(['scp',...options,...files,target+':'+dir],label);}
 async function setup() {
  await writeFile(resolve(root,'native-control.py'),controlSource,{mode:0o600});
  await remote('reserve','remote-before');reserved=true;
  await writeFile(resolve(root,'remote-seed.json'),JSON.stringify({node_id:input.node_id,ports,runtime_rule:{certificate_subject_x:input.runtime_rule.certificate_subject_x}}),{mode:0o600});
  await shell(['ssh',...options,target,'cp -p /opt/pm15-2211-normal3312-r1/prepare /opt/pm15-2211-normal3312-r1/xnode /opt/pm15-2211-normal3312-r1/xnode-agent /opt/pm15-2211-normal3312-r1/xray '+quote(remoteRoot+'/')],'reuse-own-remote-binaries');
  const expected=Object.fromEntries(await Promise.all(['prepare','xnode','xnode-agent','xray'].map(async name=>[name,createHash('sha256').update(await readFile(name==='xray'?resolve(deps,'xray/xray'):resolve(root,name))).digest('hex')])));
  const hashes=await shell(['ssh',...options,target,'sha256sum '+['prepare','xnode','xnode-agent','xray'].map(n=>quote(remoteRoot+'/'+n)).join(' ')],'reused-remote-hashes');
  for(const [name,sha] of Object.entries(expected))assert.ok(hashes.includes(sha+'  '+remoteRoot+'/'+name));
  await upload([resolve(root,'remote-seed.json'),resolve(root,'native-control.py')],remoteRoot+'/','upload-seed-control');
  await shell(['ssh',...options,target,[remoteRoot+'/prepare','node-init',remoteRoot,remoteRoot+'/remote-seed.json'].map(quote).join(' ')],'remote-node-init');
  const cfg={traffic_interval:'1s',state_db_path:remoteRoot+'/node/var/lib/xui/state.db',ipc_socket_path:'/run/xui/agent.sock',core:{type:'xray',api_address:'127.0.0.1:'+ports.api}};
  await writeFile(resolve(root,'agent-config.json'),JSON.stringify(cfg));
  await writeFile(resolve(root,'prepared-active.json'),JSON.stringify({outbounds:[{protocol:'freedom',tag:'prepared-direct'}]}));
  const unit=spawnSync(resolve(root,'prepare'),['unit',root,remoteRoot+'/xray',remoteRoot+'/node/var/lib/xui/active.json'],{encoding:'utf8'});
  await writeFile(resolve(root,'render-native-unit.json'),JSON.stringify({program:resolve(root,'prepare'),args:['unit',root,remoteRoot+'/xray',remoteRoot+'/node/var/lib/xui/active.json'],status:unit.status,signal:unit.signal,stdout:unit.stdout,stderr:unit.stderr},null,2));assert.equal(unit.status,0,unit.stderr);
  await upload([resolve(root,'agent-config.json'),resolve(root,'xray.service')],remoteRoot+'/','upload-unit');
  await upload([resolve(root,'prepared-active.json')],remoteRoot+'/node/var/lib/xui/active.json','upload-active');
  await upload([resolve(root,'node/var/lib/xui/proof-server.crt'),resolve(root,'node/var/lib/xui/proof-server.key')],remoteRoot+'/node/var/lib/xui/','upload-new-certificate');
  const marker=`import http.server,json,datetime
from pathlib import Path
r=Path('${remoteRoot}')
class Handler(http.server.BaseHTTPRequestHandler):
 def do_POST(self):
  body=self.rfile.read(int(self.headers['Content-Length'])).decode();reply=('Sudoku-REPLY:'+body).encode()
  with (r/'marker-events.jsonl').open('a') as f:f.write(json.dumps({'at':datetime.datetime.now(datetime.timezone.utc).isoformat(),'url':self.path,'body':body,'remote_port':self.client_address[1]})+'\\n')
  self.send_response(200);self.send_header('Content-Length',str(len(reply)));self.end_headers();self.wfile.write(reply)
http.server.HTTPServer(('127.0.0.1',${ports.marker}),Handler).serve_forever()
`;
  await writeFile(resolve(root,'marker.py'),marker);await upload([resolve(root,'marker.py')],remoteRoot+'/','upload-marker');
  await shell(['ssh',...options,target,'mkdir -m 700 '+quote(remoteRoot+'/consumer')],'consumer-directory');
  initial=true;await remote('initial','initial-core');await remote('agent','native-agent');await remote('marker','native-marker');
 }
 async function credential() {const r=spawnSync('sudo',['-n','cat',profile.ssh_private_key],{encoding:'utf8'});assert.equal(r.status,0);return {type:'private_key',username:'root',secret:r.stdout};}
 async function gate(label) {
  // Existing stage only: read original journal immediately before dependent work.
  const journal=await shell(['ssh',...options,target,'journalctl --no-pager -o short-iso-precise -u xui-pm15-2211-normal3312-r2.service'],'journal-'+label);
  assert.ok(!/\bERROR\s+\S+|panic|SIGSEGV|segmentation fault|core dumped|enforcement.*failed|recovery.*failed/i.test(journal),'Agent first important error at '+label+'; stop dependencies');
  const observed=await remote('observe','identity-'+label),agent=await shell(['ssh',...options,target,'systemctl show xui-pm15-2211-normal3312-r2.service -p MainPID -p ActiveState'],'agent-status-'+label);
  assert.ok(agent.includes('ActiveState=active'));
  const identity=JSON.stringify({pid:observed.process.pid,starttime:observed.process.starttime,exe:observed.process.exe,argv:observed.process.argv,agent});
  if(baseline)assert.equal(identity,baseline,'Agent/Core identity changed');else baseline=identity;
  await shell(['ssh',...options,target,'/usr/local/bin/xnode snapshot --json'],'snapshot-'+label);
 }
 async function traffic(path,payload,label) {
  await gate(label+'-before');await writeFile(resolve(root,label+'-payload.txt'),payload);
  await upload([path],remoteRoot+'/consumer/'+label+'.json','upload-'+label+'-blob');
  await upload([resolve(root,label+'-payload.txt')],remoteRoot+'/consumer/'+label+'-payload.txt','upload-'+label+'-payload');
  const value=await remote('traffic',label+'-remote-result',label);await gate(label+'-after');
  assert.equal(value.blob_sha256,createHash('sha256').update(await readFile(path)).digest('hex'),'Remote consumer must use the original Blob bytes');
  assert.ok(Number.isInteger(value.curl.status),'curl exit remains unknown');
  return {status:value.curl.status,stdout:value.curl.stdout,stderr:value.curl.stderr,markers_before:value.markers_before,markers_after:value.markers_after,blob_sha256:value.blob_sha256};
 }
 async function cleanup() {
  assert.equal(unknownControl,false,'Original remote command control unknown; no concurrent restoration');
  if(initial)await remote('cleanup','remote-final-control');else if(reserved)await remote('inventory','remote-final-readonly');
  if(initial){await shell(['scp',...options,target+':'+remoteRoot+'/evidence.tar',resolve(root,'remote-evidence.tar')],'download-own-evidence');await mkdir(resolve(root,'remote-evidence'));const r=spawnSync('tar',['-xf',resolve(root,'remote-evidence.tar'),'-C',resolve(root,'remote-evidence')]);assert.equal(r.status,0);}
 }
 return {remoteRoot,setup,reuseBuild,credential,gate,traffic,cleanup};
}
