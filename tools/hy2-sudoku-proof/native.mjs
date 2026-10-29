// PM3233: derive the existing intake; execute once on the authorized native Node.
import assert from 'node:assert/strict';
import {mkdir, readFile, writeFile, stat, open} from 'node:fs/promises';
import {spawn, spawnSync} from 'node:child_process';
import {createHash} from 'node:crypto';
import {resolve} from 'node:path';

const remoteControl = String.raw`import datetime,hashlib,json,os,pathlib,re,shutil,signal,subprocess,sys,tarfile,time,traceback
root=pathlib.Path('/opt/pm15-2211-native3226-r1')
unit='xui-pm15-2211-native3226-r1.service'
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
 keys=[pathlib.Path('/root/.ssh/authorized_keys'),*sorted(pathlib.Path('/etc/ssh').glob('ssh_host_*_key.pub'))]
 return {'at':now(),'pid1':pathlib.Path('/proc/1/comm').read_text().strip(),'machine':os.uname().machine,'root_exists':os.path.lexists(root),'parent_chain':[directory(p) for p in reversed(root.parents)],'parent_mount':run(['findmnt','-J','-T',str(root.parent),'-o','TARGET,FSTYPE,OPTIONS']),'socket_exists':os.path.lexists('/run/xui/agent.sock'),
  'runtime_parent_exists':os.path.lexists('/run/xui'),'socket_lock_exists':os.path.lexists('/run/xui/agent.sock.lock'),
  'services':{u:service(u) for u in ['xray.service','xnode-agent.service']},'files':{k:meta(p) for k,p in targets.items()},
  'keys':{str(p):meta(p) for p in keys},'host_key_fingerprints':{str(p):{'algorithm':p.read_text().split()[0],'fingerprint':run(['ssh-keygen','-lf',str(p),'-E','sha256'])['stdout'].split()[1]} for p in keys if p.name.endswith('.pub')},'protected':{str(pid):proc(pid) for pid in [602,608,637]},'listeners':run(['ss','-H','-lntup'])}
def loaded(label):
 state=service('xray.service'); assert state['ActiveState']=='active' and int(state['MainPID'])>0
 p=proc(int(state['MainPID'])); expected=[str(root/'xray'),'run','-config',str(root/'node/var/lib/xui/active.json')]
 assert p['argv']==expected and os.path.samefile('/proc/'+str(p['pid'])+'/exe',root/'xray')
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
 assert not before['root_exists'] and not before['socket_exists'] and not before['runtime_parent_exists'] and not before['socket_lock_exists']
 assert not re.search(r':3342[34]\s',before['listeners']['stdout'])
 for state in before['services'].values(): assert state['ActiveState']=='inactive' and state['MainPID']=='0' and state['UnitFileState']=='disabled' and not state['DropInPaths']
 assert all(not v['symlink'] for v in before['files'].values())
 root.mkdir(mode=0o700);(root/'before').mkdir(mode=0o700)
 for name,path in targets.items():
  shutil.copy2(path,root/'before'/name); os.chown(root/'before'/name,before['files'][name]['uid'],before['files'][name]['gid'])
 save('before/manifest.json',before); print(json.dumps(before))
elif mode=='initial':
 assert (root/'before/manifest.json').exists()
 assert meta(root/'xray')['sha256']=='64d46afb80adea1bf97a0d467e83f4a9ac1ebd0995891e84bca3f1a1d1affb1d'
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
elif mode=='cleanup':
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
  assert proc(int(current['MainPID']))['exe']==str(root/'xray')
  results.append(run(['systemctl','stop','xray.service']))
 assert service('xray.service')['MainPID']=='0'
 assert run(['systemctl','show',unit,'-p','MainPID','--value'],False)['stdout'].strip() in ['0','']
 restored=[]
 for name,path in targets.items():
  v=before['files'][name]
  if any(meta(path)[k]!=v[k] for k in ['sha256','mode','uid','gid']):
   shutil.copy2(root/'before'/name,path);os.chmod(path,v['mode']);os.chown(path,v['uid'],v['gid']);restored.append(name)
 if restored: run(['systemctl','daemon-reload'])
 for name,path in targets.items():
  after=meta(path)
  for k in ['sha256','mode','uid','gid']: assert after[k]==before['files'][name][k],(name,k)
 for name in ['agent','core']:
  since=before['at'].split('.')[0].replace('T',' ')+' UTC'
  journal=run(['journalctl','--no-pager','-o','short-iso-precise','-u',unit if name=='agent' else 'xray.service','--since',since],False)
  (root/(name+'.journal')).write_text(journal['stdout'])
 after=inventory()
 for u,v in after['services'].items(): assert v['ActiveState']=='inactive' and v['MainPID']=='0' and v['UnitFileState']=='disabled'
 for name,v in before['keys'].items(): assert after['keys'][name]['sha256']==v['sha256'] and after['keys'][name]['mode']==v['mode']
 for pid,v in before['protected'].items():
  for k in ['pid','starttime','exe','argv']: assert after['protected'][pid][k]==v[k]
 assert not after['socket_exists'] and not after['runtime_parent_exists'] and not after['socket_lock_exists'] and not re.search(r':3342[34]\s',after['listeners']['stdout'])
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
else: raise RuntimeError('unknown mode')
`;

assert.equal(process.argv.length, 3);
const root = resolve(process.argv[2]), sourceRoot = root + '-source';
assert.equal(root, resolve('.local/hy2-sudoku-native/native3226-r1'));
for (const p of [root, sourceRoot]) assert.equal(await stat(p).then(() => true, e => {if (e.code === 'ENOENT') return false; throw e;}), false, 'existing attempt');
await mkdir(sourceRoot, {mode: 0o700});
const hash = bytes => createHash('sha256').update(bytes).digest('hex');
const save = (path, value) => writeFile(path, JSON.stringify(value, null, 2) + '\n', {mode: 0o600});
const git = args => {
  const r = spawnSync('git', ['-c', 'safe.directory=' + resolve('.'), '-c', 'gc.auto=0', '-c', 'maintenance.auto=false', ...args], {encoding: 'utf8'});
  assert.equal(r.status, 0, r.stderr); return r.stdout.trim();
};
function once(source, before, after) {assert.equal(source.split(before).length, 2, before); return source.replace(before, after);}
function section(source, begin, end) {
  assert.equal(source.split(begin).length, 2, begin); assert.equal(source.split(end).length, 2, end);
  return source.slice(source.indexOf(begin), source.indexOf(end));
}
const files = [
  'tools/hy2-sudoku-proof/native.mjs', 'tools/hy2-sudoku-proof/native-unit.go',
  'tools/hy2-sudoku-proof/agent-runtime.mjs', 'tools/hy2-sudoku-proof/prepare.go', 'tools/hy2-sudoku-proof/run.mjs', 'tools/hy2-sudoku-proof/go-source.mjs',
  'internal/node/install/xray_unit.go', 'internal/node/install/units.go', 'internal/node/install/bootstrap.go',
  'internal/node/install/templates.go', 'internal/node/ipc/common/listen_unix_socket.go',
  'internal/node/xray/runtime_status.go', 'internal/node/xray/loaded_core.go', 'internal/node/xray/installed_core.go',
  'internal/node/deploy/apply_service.go', 'internal/node/agent/config.go', 'internal/node/agent/run.go', 'internal/node/agent/traffic_runtime.go',
  'internal/controller/httpapi/credentials/handler.go', 'internal/controller/credentials/update.go',
  'internal/controller/httpapi/nodes/handler.go', 'internal/controller/deployment/push.go', 'go.mod', 'go.sum', 'web/package-lock.json',
  'internal/controller/sshtransport/upload.go',
  'internal/controller/sshtransport/run.go',
  'internal/controller/sshtransport/manager.go',
  'internal/controller/sshtransport/dial.go',
  'internal/controller/sshtransport/host_key.go',
  'internal/controller/credentials/resolve_auth.go',
  'internal/controller/nodes/test_ssh.go',
  'internal/controller/nodes/host_key_provider.go',
  'internal/controller/nodes/host_key_confirmation.go',
  'internal/controller/nodes/update.go',
  'internal/controller/store/nodes/update.go',
  'internal/controller/store/nodes/host_key.go',
  'internal/controller/httpapi/nodes/host_key.go',
  'internal/controller/app/controller.go',
  'internal/controller/app/start_controller.go',
  'internal/controller/app/production_polling.go',
  'internal/controller/telemetry/schedule_node_polling.go',
  'tools/verification/node-recovery.py',
  'docs/pm/PM15/workers/hy2-sudoku-native.md',
];
const snapshots = [];
for (const path of files) {
  const bytes = await readFile(path), target = sourceRoot + '/original/' + path;
  await mkdir(resolve(target, '..'), {recursive: true, mode: 0o700}); await writeFile(target, bytes, {mode: 0o600});
  snapshots.push({path, snapshot: target, sha256: hash(bytes)});
}
const original = await readFile('tools/hy2-sudoku-proof/agent-runtime.mjs', 'utf8');
let entry = original;
entry = once(entry, "const ports = {ssh: 33421, controller: 33422, api: 33423, hy2: 33424};", "const ports = {ssh: 22, controller: 33422, api: 33423, hy2: 33424};");
entry = once(entry, "const nodeRoot = root + '/node', active = nodeRoot + '/var/lib/xui/active.json';", "const remoteRoot = '/opt/pm15-2211-native3226-r1';\nconst nodeRoot = remoteRoot + '/node', active = nodeRoot + '/var/lib/xui/active.json';");
entry = entry.replace(section(entry, 'const env = {PATH:', 'const hash ='), 'const env = {...process.env};\n');
entry = entry.replace(section(entry, 'async function portsFree()', 'async function identity('), `async function portsFree() {
  await new Promise((ok, reject) => {const s = createServer(); s.once('error', reject); s.listen(ports.controller, '127.0.0.1', () => s.close(ok));});
}
`);
entry = once(entry, 'label, status = 200)', 'label, status = 200, secret = false)');
entry = once(entry, 'path, method, body, status: r.status, response', "path, method, body: secret ? '[credential request redacted]' : body, status: r.status, response");
entry = once(entry, "['xnode-agent', './cmd/xnode-agent']", "['xnode-agent', './cmd/xnode-agent'], ['native-unit', './tools/hy2-sudoku-proof/native-unit.go']");
entry = once(entry, "  await checked('/usr/bin/proot', ['--version'], 'proot-version');\n", '');
const document = section(original, '  const document =', "  assert.equal(applied.status, 'succeeded');");
const helpers = `const profile = JSON.parse(await readFile('/work/xui/.local/user-resources/certificate-frt-20261020/authorization.json', 'utf8'));
assert.equal(profile.ssh_host, '154.36.144.141'); assert.equal(profile.ssh_user, 'root');
assert.ok(new Date() < new Date('2026-11-01T16:00:00Z'), 'server authorization expires');
const sshOptions = ['-i', profile.ssh_private_key, '-o', 'BatchMode=yes', '-o', 'ConnectTimeout=15', '-o', 'StrictHostKeyChecking=no', '-o', 'UserKnownHostsFile=/dev/null', '-o', 'LogLevel=ERROR'];
const target = 'root@' + profile.ssh_host;
const quote = value => "'" + value.replaceAll("'", "'" + String.fromCharCode(92) + "''") + "'";
const controlSource = ${JSON.stringify(remoteControl)};
async function remote(mode, label) {
  return JSON.parse((await checked('/usr/bin/ssh', [...sshOptions, target, 'python3 -c ' + quote(controlSource) + ' ' + mode], label, process.env)).stdout);
}
async function testSSH(label) {
  const path = '/nodes/' + nodeID + '/test-ssh';
  const r = await fetch('http://127.0.0.1:' + ports.controller + '/api/v1' + path, {method: 'POST'});
  const raw = await r.text();
  await save(label, {at: new Date().toISOString(), path, method: 'POST', body: null, status: r.status, headers: Object.fromEntries(r.headers), raw});
  const value = JSON.parse(raw);
  if (r.status === 200) {
    assert.equal(value.ok, true);
    for (const phase of ['dns', 'connect', 'auth', 'command']) assert.equal(value.data[phase], true, 'SSH ' + phase);
  } else {
    assert.equal(r.status, 409, label); assert.equal(value.ok, false);
    assert.equal(value.error.code, 'CONFLICT');
    assert.equal(value.error.details.type, 'ssh_trust_confirmation_required');
  }
  return {status: r.status, value};
}
let reserved = false, initialRequested = false;
`;
entry = entry.replace(section(entry, 'const binds =', 'try {\n  await portsFree();'), helpers);
const afterInit = `  const before = await remote('reserve', 'remote-before'); reserved = true;
  await checked('/usr/bin/scp', [...sshOptions, root + '/prepare', root + '/xnode', root + '/xnode-agent', core, root + '/input.json', target + ':' + remoteRoot + '/'], 'upload-binaries', process.env);
  await checked('/usr/bin/ssh', [...sshOptions, target, remoteRoot + '/prepare node-init ' + remoteRoot + ' ' + remoteRoot + '/input.json'], 'prepare-remote-node', process.env);
  const cfg = {traffic_interval: '1s', state_db_path: nodeRoot + '/var/lib/xui/state.db', ipc_socket_path: '/run/xui/agent.sock', core: {type: 'xray', api_address: '127.0.0.1:' + ports.api}};
  await save('agent-config', cfg);
  await save('prepared-active', {outbounds: [{protocol: 'freedom', tag: 'prepared-direct'}]});
  const unit = await checked(root + '/native-unit', [remoteRoot + '/xray', active], 'render-native-unit', process.env);
  await writeFile(root + '/xray.service', unit.stdout, {mode: 0o600});
  await checked('/usr/bin/scp', [...sshOptions, root + '/agent-config.json', root + '/xray.service', target + ':' + remoteRoot + '/'], 'upload-unit-config', process.env);
  await checked('/usr/bin/scp', [...sshOptions, root + '/prepared-active.json', target + ':' + active], 'upload-initial-config', process.env);
  await checked('/usr/bin/scp', [...sshOptions, root + '/node/var/lib/xui/proof-server.crt', root + '/node/var/lib/xui/proof-server.key', target + ':' + nodeRoot + '/var/lib/xui/'], 'upload-new-certificates', process.env);
  initialRequested = true; await save('initial-request', {at: new Date().toISOString(), requested: true, executed: null});
  await remote('initial', 'initial-core');
  await remote('agent', 'native-agent');
  await start(root + '/controller', ['-config', root + '/controller.json'], 'controller');
  await until(async () => fetch('http://127.0.0.1:' + ports.controller + '/api/v1/clients').then(r => r.status === 200, () => false));
  await http('/credentials/sudoku-credential-' + nodeID, 'PATCH', {type: 'private_key', username: 'root', secret: await readFile(profile.ssh_private_key, 'utf8')}, 'credential-patch', 200, true);
  await http('/nodes/' + nodeID, 'PATCH', {host: profile.ssh_host, ssh_port: 22, credential_id: 'sudoku-credential-' + nodeID}, 'node-patch');
  const tested = await testSSH('ssh-test-initial');
  if (tested.status === 409) {
    const details = tested.value.error.details, observed = details.observed, trusted = details.trusted;
    assert.equal(details.node_id, nodeID); assert.equal(observed.endpoint, profile.ssh_host + ':22');
    assert.ok(Object.values(before.host_key_fingerprints).some(k => k.algorithm === observed.algorithm && k.fingerprint === observed.fingerprint), 'candidate differs from reserved remote public key');
    assert.equal(typeof trusted.version, 'string'); assert.match(trusted.version, /^[1-9][0-9]*$/);
    const confirmed = await http('/nodes/' + nodeID + '/ssh-host-key/confirm', 'POST', {expected_version: trusted.version, endpoint: observed.endpoint, algorithm: observed.algorithm, fingerprint: observed.fingerprint}, 'ssh-confirm');
    assert.equal(confirmed.node_id, nodeID); assert.equal(confirmed.trusted.confirmed, true);
    for (const field of ['endpoint', 'algorithm', 'fingerprint']) assert.equal(confirmed.trusted[field], observed[field]);
    assert.equal(confirmed.trusted.version, String(BigInt(trusted.version) + 1n));
    assert.equal((await testSSH('ssh-test-fresh')).status, 200);
  }
${document}
  await save('task-final', applied);
  if (applied.status === 'succeeded' && applied.phase === 'applied') {
    await command('/usr/bin/ssh', [...sshOptions, target, '/usr/local/bin/xnode snapshot --json'], 'snapshot-once', process.env);
    await remote('observe', 'after-push-core');
  }
`;
entry = entry.replace(section(entry, "  await checked(root + '/prepare', ['node-init'", '} catch (error) {'), afterInit);
const oldCleanup = section(entry, '  const pid = await readFile(root', '\n}\nconsole.log(');
entry = entry.replace(oldCleanup, `  if (initialRequested) {
    try {
      const request = JSON.parse(await readFile(root + '/initial-core.json', 'utf8'));
      assert.ok([0, 1].includes(request.status) && request.signal === null, 'initial control unknown; do not restore concurrently');
      await remote('cleanup', 'remote-final-control');
      await checked('/usr/bin/scp', [...sshOptions, target + ':' + remoteRoot + '/evidence.tar', root + '/remote-evidence.tar'], 'download-new-evidence', process.env);
      await mkdir(root + '/remote-evidence', {mode: 0o700});
      await checked('/usr/bin/tar', ['-xf', root + '/remote-evidence.tar', '-C', root + '/remote-evidence'], 'extract-new-evidence', process.env);
    } catch (error) {failure = String(error.stack ?? error); await save('cleanup-failure', {error: failure});}
  } else {
    try {await remote('inventory', 'remote-final-readonly');}
    catch (error) {failure = String(error.stack ?? error); await save('cleanup-failure', {error: failure});}
  }
  await portsFree();
  await save('cleanup', {children: children.map(c => ({pid: c.pid, exit: c.exitCode, signal: c.signalCode})), local_controller_port_released: true, remote_reserved: reserved, initial_requested: initialRequested});`);
await writeFile(sourceRoot + '/entry.mjs', entry, {mode: 0o600});
await writeFile(sourceRoot + '/remote-control.py', remoteControl, {mode: 0o600});
const syntax = spawnSync(process.execPath, ['--check', sourceRoot + '/entry.mjs'], {encoding: 'utf8'}); assert.equal(syntax.status, 0, syntax.stderr);
const diff = spawnSync('diff', ['-u', sourceRoot + '/original/tools/hy2-sudoku-proof/agent-runtime.mjs', sourceRoot + '/entry.mjs'], {encoding: 'utf8'});
assert.equal(diff.status, 1); await writeFile(sourceRoot + '/entry.diff', diff.stdout, {mode: 0o600});
const coreBytes = await readFile('.local/hy2-sudoku-native/deps/xray/xray');
assert.equal(hash(coreBytes), '64d46afb80adea1bf97a0d467e83f4a9ac1ebd0995891e84bca3f1a1d1affb1d');
assert.equal(hash(await readFile('.local/hy2-sudoku-native/deps/xray.zip')), '8195d909f1109b8f3d99eefe401a3c451d7bf4af71f24d3815420f77e5dd2a40');
const versions = [];
for (const [program, args] of [['/usr/local/go/bin/go', ['version']], [process.execPath, ['--version']], ['npm', ['--version']]]) {
  const r = spawnSync(program, args, {encoding: 'utf8'}); assert.equal(r.status, 0); versions.push({program, args, status: r.status, stdout: r.stdout});
}
await save(sourceRoot + '/manifest.json', {at: new Date().toISOString(), run_id: 'native3226-r1', head: git(['rev-parse', 'HEAD']), branch: git(['branch', '--show-current']), dirty: git(['status', '--porcelain=v1']),
  command: ['node', 'tools/hy2-sudoku-proof/native.mjs', process.argv[2]], snapshots, versions,
  entry_sha256: hash(entry), remote_control_sha256: hash(remoteControl), core_sha256: hash(coreBytes), private_go_overlay: false,
  scope: '3233 first native result/control only; initial active is not applied/confirmed; no second build/run or Willow'});
const log = await open(sourceRoot + '/entry-console.log', 'a', 0o600), began = new Date().toISOString();
const child = spawn(process.execPath, [sourceRoot + '/entry.mjs', root], {stdio: ['ignore', log.fd, log.fd]}); await log.close();
await save(sourceRoot + '/outer-exit.json', {wrapper_pid: process.pid, entry_pid: child.pid, began, state: 'running'});
const closed = await new Promise(ok => {child.once('error', error => ok({status: null, signal: null, error: String(error)})); child.once('close', (status, signal) => ok({status, signal}));});
await save(sourceRoot + '/outer-exit.json', {wrapper_pid: process.pid, entry_pid: child.pid, began, ended: new Date().toISOString(), state: 'closed', ...closed});
console.log(JSON.stringify({root, ...closed})); process.exitCode = closed.status ?? 1;
