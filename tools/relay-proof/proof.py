#!/usr/bin/env python3
"""Parameterized normal Relay proof, using real Controller/SSH/Agent/Core.

The command/HTTP/process helpers are called directly from the accepted
controller-recovery.py. The isolated real-Core service bridge and Agent
extension are taken verbatim from node_runtime.go/node-recovery.py; only
first-start capture and a one-shot failure marker are adapted. No recovery,
certificate, accounting or configuration implementation is duplicated.
"""
import argparse, ast, base64, datetime as dt, gzip, hashlib, importlib.util, json, os
import pathlib, shlex, socket, sqlite3, subprocess, tarfile, threading, time, urllib.request, uuid
import paramiko

REPO = pathlib.Path(__file__).resolve().parents[2]
def module(name, path):
    spec = importlib.util.spec_from_file_location(name, path)
    value = importlib.util.module_from_spec(spec); spec.loader.exec_module(value); return value
original = module('relay_original_helpers', REPO/'tools/verification/controller-recovery.py')
node_original = module('relay_original_node_helpers', REPO/'tools/verification/node-recovery.py')
wait_for, stamp = original.wait_for, original.stamp
REPRODUCIBLE_BINARIES = ['bin/'+name+suffix for name in ['xnode','xnode-agent','xray'] for suffix in ['', '.gz']] + ['bin/init/usr/local/bin/xnode-agent']

def python_command(source):
    return '/usr/bin/python3 -c ' + shlex.quote(source)

def namespace_check(identity):
    return """import os
from pathlib import Path
identity=%r
p=Path('/proc')/str(identity['pid'])
assert p.joinpath('stat').read_text().rsplit(')',1)[1].split()[19]==identity['start'], 'keeper PID changed'
assert os.readlink(p/'ns/mnt')==identity['namespace'], 'keeper namespace changed'
assert identity['namespace']!=os.readlink('/proc/1/ns/mnt'), 'host namespace rejected'
""" % identity

def private_storage_check(root, identity):
    # Use mount identity, not the mere existence of canonical directories.
    return namespace_check(identity) + """
assert os.readlink('/proc/self/ns/mnt')==identity['namespace'], 'outside private namespace'
root=Path(%r)
mounts={line.split()[4]:line.split(' - ',1)[1].split()[0] for line in Path('/proc/self/mountinfo').read_text().splitlines()}
assert mounts.get(str(root.parent))=='tmpfs', 'private run storage tmpfs missing'
""" % root

def isolation_check(root, identity):
    return private_storage_check(root,identity)+"""
for relative,canonical in [('etc-xui','/etc/xui'),('node-state','/var/lib/xui'),('units','/etc/systemd/system')]:
 assert canonical in mounts, 'canonical bind mount missing: '+canonical
 assert os.path.samestat((root/relative).stat(),Path(canonical).stat()), 'wrong canonical bind: '+canonical
"""

def storage_check(root, required, process_memory=0):
    return """import os
from pathlib import Path
root=%r
fs=os.statvfs(root)
available=fs.f_bavail*fs.f_frsize
memory=int(next(line.split()[1] for line in Path('/proc/meminfo').read_text().splitlines() if line.startswith('MemAvailable:')))*1024
assert available>=%d, 'actual target storage capacity insufficient'
assert memory>=%d, 'physical memory capacity insufficient'
""" % (root,required,required+process_memory)

def unpack_binary(root, name, digest):
    source=shlex.quote(root+'/bin/'+name+'.gz')
    target=shlex.quote(root+'/bin/'+name)
    return ('set -eu\ngzip -dc '+source+' >'+target+
            '\nprintf \'%s  %s\\n\' '+shlex.quote(digest)+' '+target+
            ' | sha256sum -c -\nchmod 755 '+target+'\nrm -- '+source)

def drain_namespace(identity):
    # Adapt the accepted controller-recovery namespace drain. pidfds keep a
    # process exit/PID reuse between inspection and signalling from changing
    # the target. No service executable or PID-file target is invoked.
    return namespace_check(identity) + """
import signal,time,json
keeper=identity['pid']
def live():
 result=[]
 for p in Path('/proc').iterdir():
  if not p.name.isdigit() or int(p.name)==keeper: continue
  try:
   fd=os.pidfd_open(int(p.name))
   try:
    if os.readlink(p/'ns/mnt')==identity['namespace'] and p.joinpath('stat').read_text().rsplit(')',1)[1].split()[0]!='Z':
     result.append((int(p.name),fd));fd=None
   finally:
    if fd is not None:os.close(fd)
  except ProcessLookupError:pass
  except FileNotFoundError:pass
 return result
def stop(entries,sig):
 for pid,fd in entries:
  try:signal.pidfd_send_signal(fd,sig)
  except ProcessLookupError:pass
  finally:os.close(fd)
def remaining():
 entries=live();ids=[pid for pid,fd in entries]
 for pid,fd in entries:os.close(fd)
 return ids
before=remaining()
# Let the real Agent drain its owner before terminating the other processes.
agents=[]
for pid,fd in live():
 try:
  args=Path('/proc',str(pid),'cmdline').read_bytes().split(bytes([0]))
  if args and args[0].endswith(b'/bin/xnode-agent'):agents.append((pid,fd));fd=None
 finally:
  if fd is not None:os.close(fd)
agent_ids=[pid for pid,fd in agents];stop(agents,signal.SIGTERM)
deadline=time.monotonic()+15
while set(agent_ids)&set(remaining()) and time.monotonic()<deadline:time.sleep(.05)
stop(live(),signal.SIGTERM)
deadline=time.monotonic()+5
while remaining() and time.monotonic()<deadline:time.sleep(.05)
stop(live(),signal.SIGKILL)
deadline=time.monotonic()+5
while remaining() and time.monotonic()<deadline:time.sleep(.05)
after=remaining()
print(json.dumps({'namespace':identity['namespace'],'owned_before':before,'owned_after':after}))
assert not after, 'private processes remain'
"""

def release_keeper(identity):
    return namespace_check(identity)+"""
import signal,select
keeper=identity['pid']
fd=os.pidfd_open(keeper)
try:
 assert Path('/proc',str(keeper),'stat').read_text().rsplit(')',1)[1].split()[19]==identity['start']
 assert os.readlink('/proc/%d/ns/mnt'%keeper)==identity['namespace']
 signal.pidfd_send_signal(fd,signal.SIGTERM)
 poll=select.poll();poll.register(fd,select.POLLIN)
 assert poll.poll(5000), 'keeper did not exit'
finally:os.close(fd)
"""

def original_manifest(root):
    return """import os,stat,json,hashlib
from pathlib import Path
root=Path(%r)
excluded=%r
files={}
for directory,dirs,names in os.walk(root):
 for name in dirs+names:
  path=Path(directory)/name
  info=path.lstat();relative=str(path.relative_to(root))
  if relative in excluded:continue
  if stat.S_ISREG(info.st_mode):
   digest=hashlib.sha256()
   with path.open('rb') as file:
    for block in iter(lambda:file.read(1048576),b''):digest.update(block)
   files[relative]={'kind':'file','bytes':info.st_size,'sha256':digest.hexdigest(),'mode':stat.S_IMODE(info.st_mode)}
  elif stat.S_ISLNK(info.st_mode):
   files[relative]={'kind':'symlink','target':os.readlink(path)}
print(json.dumps(files,sort_keys=True))
""" % (root,REPRODUCIBLE_BINARIES)

def verify_originals(archive, manifest, destination):
    """Read every retained byte before permitting the volatile mirror to end."""
    destination.mkdir(mode=0o700)
    seen=set()
    with tarfile.open(archive,'r:gz') as source:
        for member in source:
            if member.isdir():continue
            name=member.name.removeprefix('./')
            relative=pathlib.PurePosixPath(name)
            assert not relative.is_absolute() and '..' not in relative.parts
            assert name not in seen and name in manifest,'unexpected retained member'
            seen.add(name);expected=manifest[name]
            if member.issym():
                assert expected['kind']=='symlink' and member.linkname==expected['target']
                continue # Preserve target in manifest; never follow archive links.
            assert member.isfile() and expected['kind']=='file'
            target=destination/relative
            target.parent.mkdir(mode=0o700,parents=True,exist_ok=True)
            digest=hashlib.sha256();count=0
            with source.extractfile(member) as incoming, target.open('xb') as output:
                target.chmod(0o600)
                for block in iter(lambda:incoming.read(1048576),b''):
                    output.write(block);digest.update(block);count+=len(block)
                output.flush();os.fsync(output.fileno())
            assert count==expected['bytes'] and digest.hexdigest()==expected['sha256'],'retained bytes differ'
    assert seen==set(manifest),'retained original missing'
    databases=0
    for name in seen:
        if manifest[name]['kind']=='file' and name.endswith('.db'):
            with sqlite3.connect((destination/name).as_uri()+'?mode=ro',uri=True) as db:
                assert db.execute('PRAGMA integrity_check').fetchall()==[('ok',)],'retained DB unreadable'
            databases+=1
    return databases

def bridge_process_guard(root,identity):
    return """import os,signal
from pathlib import Path
def owned_pid_value(pid):
 if not pid:return 0
 p=Path('/proc')/str(pid)
 try:
  if p.joinpath('stat').read_text().rsplit(')',1)[1].split()[0]=='Z':return 0
  assert os.readlink(p/'ns/mnt')==%r, 'service PID is outside owned namespace'
  assert os.readlink(p/'exe').removesuffix(' (deleted)') in %r, 'service PID is not owned Agent/Core'
  return pid
 except FileNotFoundError:return 0
def owned_pid(file):
 return owned_pid_value(int(file.read_text())) if file.exists() else 0
def owned_signal(pid,sig):
 try:fd=os.pidfd_open(pid)
 except ProcessLookupError:return
 try:
  if owned_pid_value(pid):signal.pidfd_send_signal(fd,sig)
 except ProcessLookupError:pass
 finally:os.close(fd)
""" % (identity['namespace'],[root+'/bin/xray',root+'/bin/xnode-agent'])

def bridge(root, identity):
    source=(REPO/'tools/client-observation-proof/node_runtime.go').read_text().split('const script = `',1)[1].split('`',1)[0]
    tree=ast.parse((REPO/'tools/verification/node-recovery.py').read_text())
    extension=next(ast.literal_eval(n.value) for n in ast.walk(tree) if isinstance(n,ast.Assign) and any(isinstance(t,ast.Name) and t.id=='extension' for t in n.targets))
    source=source.replace("if Path(sys.argv[0]).name=='busctl':",extension+"\nif Path(sys.argv[0]).name=='busctl':")
    source=source.replace("elif cmd=='start':", "elif cmd=='start':\n if (r/'fail-next-core-start').exists():\n  (r/'fail-next-core-start').unlink();sys.exit(29)")
    source=source.replace("argv=json.loads((r/'loaded.json').read_text());log=", "(r/('core-start-%d.json'%time.time_ns())).write_bytes((r.parent/'var/active.json').read_bytes())\n argv=json.loads((r/'loaded.json').read_text());log=")
    source=source.replace("r=Path(os.environ", isolation_check(root,identity)+"\nr=Path(os.environ",1)
    source=source.replace("def pid(): return int((r/'pid').read_text()) if (r/'pid').exists() else 0",bridge_process_guard(root,identity)+"\ndef pid(): return owned_pid(r/'pid')")
    source=source.replace("old=int(pfile.read_text()) if pfile.exists() else 0","old=owned_pid(pfile)")
    source=source.replace("os.kill(old,signal.SIGTERM)","owned_signal(old,signal.SIGTERM)")
    return source

def check_local_isolation(output):
    """Exercise the incident's failure paths without SSH or host services."""
    root=pathlib.Path(output).resolve()
    root.mkdir(mode=0o700,parents=True,exist_ok=False)
    (root/'bin').mkdir()
    sentinel=root/'host-service-called'
    fake=root/'bin/systemctl'
    fake.write_text('#!/bin/sh\ntouch '+shlex.quote(str(sentinel))+'\n')
    fake.chmod(0o755)
    identity={'pid':os.getpid(),
              'start':pathlib.Path('/proc/self/stat').read_text().rsplit(')',1)[1].split()[19],
              'namespace':os.readlink('/proc/self/ns/mnt')}
    stale={**identity,'start':'invalid'}
    cases={}
    def reject(name,command):
        result=subprocess.run(['/bin/sh','-ec',command],capture_output=True,
                              env={**os.environ,'PATH':str(root/'bin')+':/usr/bin:/bin'})
        (root/(name+'.stderr')).write_bytes(result.stderr)
        cases[name]={'exit':result.returncode,'host_service_called':sentinel.exists()}
        assert result.returncode!=0 and not sentinel.exists(),name
    trailing='\nsystemctl stop xray.service'
    reject('host-namespace',python_command(isolation_check(str(root),identity))+trailing)
    reject('stale-keeper',python_command(namespace_check(stale))+trailing)
    (root/'bin/xnode.gz').write_bytes(b'invalid gzip')
    reject('decompression',unpack_binary(str(root),'xnode',hashlib.sha256(b'x').hexdigest())+trailing)
    assert (root/'bin/xnode').stat().st_mode&0o111==0
    (root/'bin/xnode.gz').write_bytes(gzip.compress(b'x'))
    reject('digest',unpack_binary(str(root),'xnode',hashlib.sha256(b'wrong').hexdigest())+trailing)
    # /dev/full gives the actual write error without filling any filesystem.
    (root/'bin/xnode').unlink()
    (root/'bin/xnode').symlink_to('/dev/full')
    reject('storage-full',unpack_binary(str(root),'xnode',hashlib.sha256(b'x').hexdigest())+trailing)
    process=subprocess.Popen(['/bin/sleep','60'])
    try:
        reject('cleanup-host-namespace',python_command(drain_namespace(identity)))
        reject('cleanup-stale-keeper',python_command(drain_namespace(stale)))
        reject('bridge-unowned-service-pid',python_command(bridge_process_guard(str(root),identity)+'\nowned_signal('+str(process.pid)+',signal.SIGTERM)'))
        assert process.poll() is None
    finally:
        process.terminate();process.wait()
    script=bridge(str(root),identity)
    compile(script,'private bridge','exec')
    (root/'bridge').write_text(script)
    reject('bridge-host-namespace','/usr/bin/python3 '+shlex.quote(str(root/'bridge'))+' stop xray.service')
    capacity=os.statvfs(root)
    reject('storage-capacity',python_command(storage_check(str(root),capacity.f_blocks*capacity.f_frsize+1))+trailing)
    reject('physical-memory',python_command(storage_check(str(root),0,2**63))+trailing)
    reject('release-host-keeper',python_command(release_keeper(identity))+trailing)
    originals=root/'retention-source';originals.mkdir()
    (originals/'config.json').write_text('{"owned":"retention-check"}\n')
    with sqlite3.connect(originals/'state.db') as db:
        db.execute('CREATE TABLE retained (value TEXT)')
        db.execute("INSERT INTO retained VALUES ('actual-local-original')")
    manifest=json.loads(subprocess.check_output(['/usr/bin/python3','-c',original_manifest(str(originals))]))
    archive=root/'retention.tar.gz'
    with tarfile.open(archive,'w:gz') as tar:tar.add(originals,arcname='.')
    assert verify_originals(archive,manifest,root/'verified-originals')==1
    for name,broken in [
        ('missing-original',{**manifest,'missing.txt':manifest['config.json']}),
        ('changed-original',{**manifest,'config.json':{**manifest['config.json'],'sha256':'0'*64}}),
    ]:
        try:verify_originals(archive,broken,root/name)
        except AssertionError:cases[name]={'rejected':True,'keeper_release_attempted':False}
        else:raise AssertionError(name+': invalid originals accepted')
    (root/'result.json').write_text(json.dumps({
        'cases':cases,'remote_connections':0,
        'retention_local_DB_verified':True,
        'boundary':'Local failure paths and retained byte/SQLite checks only; successful private mounts, Agent/Core and real two-node traffic are not proved.'
    },indent=2)+'\n')
    print(root/'result.json')

class Proof(original.Proof):
    def __init__(self,args):
        self.args=args; self.f=json.loads(pathlib.Path(args.input).read_text())
        self.out=pathlib.Path(args.out).resolve()
        if self.out.parent!=REPO/'.local/normal-reality-relay' or self.out.name!=self.f['run_name']:
            raise ValueError('new run originals must use assigned .local/normal-reality-relay/<run_name>')
        self.out.mkdir(mode=0o700,parents=True,exist_ok=False)
        prefix=self.f['remote_prefix'].rstrip('/')+'/'
        allowed='/var/tmp/xui-normal-reality-relay/pm11-2143/'
        if prefix not in [allowed+'worker/',allowed+'pm/']: raise ValueError('use the assigned isolated role root')
        ranges={'WORKER-PM11-2144':32400,'PM11-2143':32500}
        if self.f['owner'] not in ranges:raise ValueError('use the explicitly assigned executor')
        low=ranges[self.f['owner']]
        ports=[self.f['http_port'],self.f['socks_port']]+[self.f[r][k] for r in ['source','landing'] for k in ['ssh_port','api_port','inbound_port','marker_port']]
        if not all(low<=p<low+100 for p in ports): raise ValueError('use assigned role ports')
        if not self.f['run_name'].replace('-','').isalnum(): raise ValueError('run_name must identify one new owned directory')
        if self.f['source']['host']==self.f['landing']['host']:raise ValueError('two independent authorized hosts required')
        if self.f['connection']['landing_port']!=self.f['landing']['inbound_port']:raise ValueError('advertised port must match the reserved landing inlet')
        if self.f['maintenance_fingerprint']==self.f['connection']['fingerprint']:raise ValueError('maintenance must use a different explicit fingerprint')
        self.remote=prefix+self.f['run_name']; self.hosts=[]; self.processes=[]; self.executions=[]; self.record_lock=threading.Lock(); self.admin=None; self.keeper=None
        self.anchor=prefix.rstrip('/')
        self.runtime_budget=self.f['runtime_budget_bytes'];self.package_budget=self.f['package_budget_bytes']
        self.process_memory=self.f['process_memory_bytes'];self.tmpfs_bytes=self.f['tmpfs_bytes']
        binaries=[pathlib.Path(p) for p in [args.xnode,args.agent,args.core]]
        self.binary_bytes=sum(p.stat().st_size for p in binaries)
        assert min(self.runtime_budget,self.package_budget,self.process_memory)>0
        self.planned_bytes=max(2*self.binary_bytes, self.binary_bytes+pathlib.Path(args.agent).stat().st_size+self.runtime_budget+self.package_budget)
        assert self.tmpfs_bytes>=self.planned_bytes+1048576
        self.binary=pathlib.Path(args.binary).resolve(); self.database=self.out/'controller.db'; self.key=self.out/'controller-key'
        self.key.write_text(base64.b64encode(os.urandom(32)).decode()+'\n'); self.key.chmod(0o600)
        self.base='http://127.0.0.1:'+str(self.f['http_port']); self.controller=None; self.client=None
        self.save('input.json',self.f); (self.out/'actual-proof.py').write_bytes(pathlib.Path(__file__).read_bytes())
        self.save('resource-reservation.json',{'executor':self.f['owner'],'at':stamp(),'roots':{r:self.remote for r in ['source','landing']},'ports':{r:self.f[r] for r in ['source','landing']},'local_ports':[self.f['http_port'],self.f['socks_port']],'normal_baselines':{},'isolation':'entire new run in private tmpfs at the existing authorized anchor; canonical paths bound only in private namespace','persistent_originals':str(self.out),'remote_is_temporary_mirror':True,'tmpfs_bytes':self.tmpfs_bytes,'Docker':False,'preserve':'normal Agent/Core/config,443,DNS,private keys,ACME,counter-source and all old originals'})
        self.save('binary-inputs.json',{name:{'path':str(p.resolve()),'bytes':p.stat().st_size,'sha256':hashlib.sha256(p.read_bytes()).hexdigest()} for name,p in zip(['xnode','xnode-agent','xray'],binaries)})
    def select(self,role):
        h=next(h for h in self.hosts if h['role']==role); self.admin=h['admin'];self.keeper=h['keeper'];self.node_host=h['host'];return h
    def env(self):
        h=self.select(self.role)
        guard=python_command(isolation_check(self.remote,h['identity']))+'\n'
        for name in ['systemctl','busctl']:
            path=shlex.quote(self.remote+'/bin/'+name)
            guard+='test -x '+path+'\nprintf \'%s  %s\\n\' '+h['bridge_sha256']+' '+path+' | sha256sum -c - >/dev/null\n'
        # Reserve package workspace at package admission, not again for every
        # SSH status/cleanup while that same workspace is already allocated.
        guard+=python_command(storage_check(self.remote,self.runtime_budget,self.process_memory))+'\n'
        return 'set -eu\n'+guard+'export PYTHONDONTWRITEBYTECODE=1\nexport TMPDIR='+shlex.quote(self.remote+'/tmp')+'\nexport PATH='+shlex.quote(self.remote+'/bin:/usr/local/sbin:/usr/local/bin:/usr/sbin:/usr/bin:/sbin:/bin')+'\nexport XUI_PUSH_SERVICE_ROOT='+shlex.quote(self.remote+'/service')+'\nexport XUI_PUSH_API=127.0.0.1:'+str(self.f[self.role]['api_port'])+'\n'
    def remote_command(self,command,name,namespace=False,check=True):
        if namespace:
            h=self.select(self.role)
            command=(python_command(namespace_check(h['identity']))+'\nnsenter -t '+str(self.keeper)+
                     ' -m -- /bin/sh -ec '+shlex.quote(command))
        return super().remote_command('set -eu\n'+command,name,namespace=False,check=check)
    def upload(self,relative,data,mode=0o600):
        h=self.select(self.role)
        self.remote_command(python_command(private_storage_check(self.remote,h['identity'])+storage_check(self.remote,len(data)+self.runtime_budget+self.package_budget,self.process_memory)),self.role+'-upload-namespace-capacity-check',namespace=True)
        return super().upload(relative,data,mode)
    def command_node(self,role,command,name,check=True):
        self.role=role;self.select(role);return self.remote_command(self.env()+command,role+'-'+name,namespace=True,check=check)
    def http(self,method,path,name,value=None,data=None,headers=None,expected=200):
        provider=node_original.Proof if '/restore' in path else original.Proof
        return provider.http(self,method,path,name,value=value,data=data,headers=headers,expected=expected)
    def prepare(self,role):
        self.role=role;spec=self.f[role]
        profile=json.loads(pathlib.Path(self.args.node_profile if role=='source' else self.args.landing_authorization).read_text())
        admin=paramiko.SSHClient();admin.set_missing_host_key_policy(paramiko.AutoAddPolicy())
        if role=='source':
            if profile['host']!=spec['host']:raise ValueError('source host differs from authorized profile')
            admin.connect(profile['host'],port=profile.get('ssh_port') or 22,username=profile['username'],password=profile['password'],look_for_keys=False,allow_agent=False,timeout=15)
        else:
            if profile['ssh_host']!=spec['host']:raise ValueError('landing host differs from authorized profile')
            admin.connect(profile['ssh_host'],username=profile['ssh_user'],key_filename=profile['ssh_private_key'],look_for_keys=False,allow_agent=False,timeout=15)
        admin.get_transport().set_keepalive(15);self.admin=admin;self.keeper=None;self.node_host=spec['host']
        baseline='systemctl show xnode-agent.service xray.service --property=MainPID --property=ActiveState\nsha256sum /etc/xui/agent/config.json\nss -H -lntp\ndf -Pk /var/tmp\nfree -b'
        normal=self.remote_command(baseline,role+'-normal-before').decode().splitlines()
        assert normal.count('ActiveState=active')==2, role+': normal services must be active before isolation'
        pids=[int(line.split('=',1)[1]) for line in normal if line.startswith('MainPID=')]
        assert len(pids)==2 and all(pid>0 for pid in pids), role+': normal service PID unavailable'
        # An existing anchor needs no host write. A missing landing anchor may
        # be created only after checking ordinary capacity on its real parent.
        anchor_check="""import os
from pathlib import Path
anchor=Path(%r)
assert anchor.resolve()==anchor, 'anchor is not the exact authorized directory'
memory=int(next(line.split()[1] for line in Path('/proc/meminfo').read_text().splitlines() if line.startswith('MemAvailable:')))*1024
assert memory>=%d, 'insufficient physical memory for tmpfs plus processes'
if not anchor.exists():
 parent=anchor.parent
 while not parent.exists():parent=parent.parent
 fs=os.statvfs(parent)
 assert fs.f_bavail*fs.f_frsize>=1048576, 'no ordinary capacity for missing anchor'
 anchor.mkdir(mode=0o700,parents=True)
assert anchor.is_dir()
""" % (self.anchor,self.tmpfs_bytes+self.process_memory)
        self.remote_command(python_command(anchor_check),role+'-anchor-and-memory-precondition')
        ports=sorted(set(spec[k] for k in ['ssh_port','api_port','inbound_port','marker_port']))
        occupied=self.remote_command("ss -H -lnt | awk "+shlex.quote('$4 ~ /:('+'|'.join(map(str,ports))+')$/ {print}'),role+'-free-ports')
        if occupied.strip():raise RuntimeError('assigned port occupied; no changes made')
        if role=='source':
            occupied=self.remote_command("ss -H -lnt | awk "+shlex.quote('$4 ~ /:'+str(self.f['landing']['marker_port'])+'$/ {print}'),role+'-no-direct-marker')
            if occupied.strip():raise RuntimeError('landing marker port is occupied on source')
        reservation=json.loads((self.out/'resource-reservation.json').read_text());reservation['normal_baselines'][role]=role+'-normal-before.stdout';self.save('resource-reservation.json',reservation)
        # Reuse the original full-private-tmpfs namespace, but carry its PID
        # and diagnostics over SSH to local originals from the first command.
        identity_source="import os,json\nfrom pathlib import Path\npid=os.getppid();p=Path('/proc')/str(pid)\nprint(json.dumps({'pid':pid,'start':p.joinpath('stat').read_text().rsplit(')',1)[1].split()[19],'namespace':os.readlink(p/'ns/mnt')}),flush=True)"
        keeper=('mount -n -t tmpfs -o size='+str(self.tmpfs_bytes)+',mode=0700 tmpfs '+shlex.quote(self.anchor)+
                '\ninstall -d -m 0700 '+shlex.quote(self.remote)+'\n'+python_command(identity_source)+'\nexec sleep infinity')
        command='exec nohup unshare --mount --propagation private /bin/sh -ec '+shlex.quote(keeper)
        self.record({'name':role+'-namespace-start','remote_command':command})
        _,output,error=admin.exec_command(command,timeout=30)
        line=output.readline()
        (self.out/(role+'-namespace.stdout')).write_text(line)
        if not line:
            (self.out/(role+'-namespace.stderr')).write_bytes(error.read())
            raise RuntimeError('private namespace failed before identity; no runtime started')
        identity=json.loads(line);self.keeper=identity['pid']
        self.save(role+'-namespace-identity.json',identity)
        self.hosts.append({'role':role,'admin':admin,'keeper':self.keeper,'identity':identity,'host':spec['host'],'ports':ports,'node_id':None,'namespace_channel':output.channel,'namespace_stderr':error})
        self.remote_command(python_command(namespace_check(identity)),role+'-private-namespace-verified')
        self.remote_command(python_command(private_storage_check(self.remote,identity)+storage_check(self.remote,self.planned_bytes,self.process_memory)),role+'-private-storage-verified',namespace=True)
        self.remote_command('install -d -m 0700 '+' '.join(self.remote+'/'+p for p in ['bin','var','tmp','etc-xui/agent','node-state','units','service','fixture']),role+'-private-paths',namespace=True)
        for name,path in [('xnode',self.args.xnode),('xnode-agent',self.args.agent),('xray',self.args.core)]:
            data=pathlib.Path(path).read_bytes()
            self.upload('bin/'+name+'.gz',gzip.compress(data,compresslevel=1))
            self.remote_command(python_command(storage_check(self.remote,len(data)+self.runtime_budget+self.package_budget,self.process_memory))+'\n'+unpack_binary(self.remote,name,hashlib.sha256(data).hexdigest()),role+'-install-owned-'+name,namespace=True)
        credential=self.http('POST','/api/v1/credentials',role+'-normal-credential',value={'name':self.f['run_name']+'-'+role,'type':'private_key','username':'root','secret':(self.out/'node-key').read_text()})
        node=self.http('POST','/api/v1/nodes',role+'-normal-node',value={'alias':spec['alias'],'host':spec['host'],'port':spec['ssh_port'],'credential':credential['id']})
        node_id=node['ID'];self.hosts[-1]['node_id']=node_id
        self.upload('authorized_keys',(self.out/'node-key.pub').read_bytes())
        self.remote_command("ssh-keygen -q -t ed25519 -N '' -f "+self.remote+'/host_key',role+'-own-host-key',namespace=True)
        cfg={'traffic_interval':'1s','state_db_path':self.remote+'/var/state.db','ipc_socket_path':self.remote+'/agent.sock','core':{'type':'xray','api_address':'127.0.0.1:'+str(spec['api_port'])}}
        self.upload('etc-xui/agent/config.json',json.dumps(cfg).encode())
        initial={'log':{'loglevel':'warning'},'api':{'tag':'api','services':['HandlerService','StatsService']},'stats':{},'inbounds':[{'tag':'api-in','listen':'127.0.0.1','port':spec['api_port'],'protocol':'dokodemo-door','settings':{'address':'127.0.0.1'}}],'outbounds':[{'tag':'prepared-direct','protocol':'freedom'}],'routing':{'rules':[{'type':'field','inboundTag':['api-in'],'outboundTag':'api'}]}}
        self.upload('var/active.json',json.dumps(initial).encode())
        argv=['/usr/bin/env','-u','xray.location.confdir','-u','XRAY_LOCATION_CONFDIR','--',self.remote+'/bin/xray','run','-config',self.remote+'/var/active.json']
        self.upload('service/loaded.json',json.dumps(argv).encode())
        self.upload('units/xray.service',('[Service]\nType=simple\nExecStart='+shlex.join(argv)+'\n').encode())
        self.upload('units/xnode-agent.service',('[Service]\nType=simple\nExecStart='+self.remote+'/bin/xnode-agent\n').encode())
        service_bridge=bridge(self.remote,identity).encode()
        self.hosts[-1]['bridge_sha256']=hashlib.sha256(service_bridge).hexdigest()
        for name in ['systemctl','busctl']:self.upload('bin/'+name,service_bridge,0o755)
        force='#!/bin/sh\n'+self.env()+'printf \'%s\\n\' "$SSH_ORIGINAL_COMMAND" >>'+self.remote+'/ssh-commands.log\nif [ "$SSH_ORIGINAL_COMMAND" = "internal-sftp" ]; then exec /usr/lib/openssh/sftp-server; fi\nexec /bin/sh -c "$SSH_ORIGINAL_COMMAND"\n'
        self.upload('ssh-command',force.encode(),0o755)
        sshcfg='Port '+str(spec['ssh_port'])+'\nListenAddress 0.0.0.0\nHostKey '+self.remote+'/host_key\nPidFile '+self.remote+'/sshd.pid\nAuthorizedKeysFile '+self.remote+'/authorized_keys\nPermitRootLogin yes\nPasswordAuthentication no\nPubkeyAuthentication yes\nUsePAM no\nPrintLastLog no\nStrictModes no\nSubsystem sftp internal-sftp\nForceCommand '+self.remote+'/ssh-command\n'
        self.upload('sshd_config',sshcfg.encode())
        setup='set -eu\nmount -n --bind '+self.remote+'/etc-xui /etc/xui\nmount -n --bind '+self.remote+'/node-state /var/lib/xui\nmount -n --bind '+self.remote+'/units /etc/systemd/system\n'+self.env()
        setup+='xnode init -node-id '+shlex.quote(node_id)+' -root '+self.remote+'/bin/init -state-db '+self.remote+'/var/state.db -agent-binary '+self.remote+'/bin/xnode-agent -dry-run -json >'+self.remote+'/init.json\n'+self.remote+'/bin/systemctl start xray.service\n'+self.remote+'/bin/systemctl start xnode-agent.service\nnohup /usr/sbin/sshd -D -e -f '+self.remote+'/sshd_config >'+self.remote+'/sshd.log 2>&1 </dev/null & echo $! >'+self.remote+'/sshd-launch.pid\n'
        self.remote_command(setup,role+'-start-real-Agent-Core-SSH',namespace=True)
        def ssh_ready():
            try:
                with socket.create_connection((spec['host'],spec['ssh_port']),.5):return True
            except OSError:return False
        wait_for(ssh_ready,15,role+' private SSH listener')
        self.http('POST','/api/v1/nodes/'+node_id+'/test-ssh',role+'-normal-SSH-test')
        self.save('runtime-identities.json',{h['role']:{'node_id':h['node_id'],'host':h['host'],'keeper':h['keeper'],'root':self.remote,'ports':h['ports']} for h in self.hosts})
        return node_id
    def snapshot(self,role,name):
        raw=self.command_node(role,'xnode snapshot --json',name)
        response=json.loads(raw);assert response['ok'];return response['data']
    def accounting(self):
        # Reuse the original public probe and pure F11 replay material; do not
        # insert ledger/counter rows or implement a second ingestion algorithm.
        self.stop_client();self.client_id=self.f['client_id']
        for role in ['source','landing']:
            self.node_id=self.select(role)['node_id']
            node_original.Proof.poll(self,'accounting-'+role+'-normal-probe')
        self.stop_controller(self.controller,'accounting-controller-drain');self.controller=None
        evidence={}
        for role in ['source','landing']:
            snapshot=self.snapshot(role,'accounting-fixed-wire')
            assert snapshot['traffic']['error'] is None
            value=snapshot['traffic']['value']
            node=value['node'];mode=self.f[role]['mode']
            assert node['cycle_usage']>0
            limits=snapshot['runtime_confirmation']['value']['limits']
            assert limits['node_usage_mode']==mode
            if mode=='max_in_out':
                # The existing owner sums per-collection maxima; a maximum
                # of lifetime totals is only a lower bound, not that sum.
                assert max(node['inbound_total'],node['outbound_total'])<=node['cycle_usage']<=node['inbound_total']+node['outbound_total']
            else:
                expected={'sum_in_out':node['inbound_total']+node['outbound_total'],
                          'outbound_only':node['outbound_total']}[mode]
                assert node['cycle_usage']==expected
            first=node_original.Proof.pure_f11(self,self.database,role+'-accounting-fixed-wire','accounting-'+role+'-F11')
            duplicate=node_original.Proof.pure_f11(self,self.database,role+'-accounting-fixed-wire','accounting-'+role+'-duplicate')
            assert not duplicate['ingest']['Updates'] and duplicate['before']==duplicate['after']
            if role=='landing':
                assert value['clients']==[] and not first['ingest']['Updates'] and first['before']==first['after']
            else:
                assert [c['scope_id'] for c in value['clients']]==[self.client_id]
                client=value['clients'][0]
                ledger=self.ledger()
                assert tuple(ledger['usage'])==(client['uplink_total'],client['downlink_total'])*2
                assert [row[0] for row in ledger['watermarks']]==[self.source_id]
            evidence[role]={'mode':mode,'node':node,'ordinary_clients':value['clients'],'duplicate_updates':duplicate['ingest']['Updates']}
        self.save('accounting-exact.json',evidence)
        self.controller=self.start_controller('accounting-same-DB-key-reopen')
    def online_services(self):
        self.start_client()
        held=self.command(['curl','--silent','--show-error','--max-time','120','--noproxy','','--socks5-hostname','127.0.0.1:'+str(self.f['socks_port']),'--data','owned-held-request','--output',str(self.out/'online-held.body'),'http://'+self.f['landing']['host']+':'+str(self.f['landing']['marker_port'])+'/hold-'+self.f['marker']],'online-held-request',background=True)
        self.command_node('landing','for n in $(seq 1 100); do test ! -e '+self.remote+'/fixture/hold-entered || exit 0; sleep .1; done; exit 1','online-held-entered')
        evidence={}
        for role in ['source','landing']:
            raw=self.command_node(role,'xray api statsgetallonlineusers --server=127.0.0.1:'+str(self.f[role]['api_port']),'online-official-keys')
            keys=json.loads(raw)['users']
            if role=='source':
                assert keys==['user>>>'+self.f['client_stat_identity']+'>>>online']
            else:
                config=json.loads(self.command_node(role,'cat '+self.remote+'/var/active.json','online-active-config'))
                inbound=next(i for i in config['inbounds'] if i['tag']==self.link['landing_inbound_id'])
                stat=inbound['settings']['clients'][0]['email']
                assert stat!=self.f['client_stat_identity'] and keys==['user>>>'+stat+'>>>online']
            observed=self.snapshot(role,'online-owner-observation')['xray_online']
            assert observed['error'] is None
            assert observed['value']['client_ids']==([self.f['client_id']] if role=='source' else [])
            evidence[role]={'actual_Core_keys':keys,'owner_online':observed['value']}
        self.command_node('landing','touch '+self.remote+'/fixture/hold-release','online-release-held')
        assert held.wait(timeout=15)==0
        assert (self.out/'online-held.body').read_bytes()==self.f['marker'].encode()+b'R'*self.f['response_bytes']
        self.stop_client();self.save('online-service-exclusion.json',evidence)
    def node_limit(self,role,quota,name):
        node=self.select(role)['node_id']
        result=self.http('PATCH','/api/v1/nodes/'+node+'/traffic-policy',name,value={'quota_bytes':quota,'node_usage_mode':self.f[role]['mode']})
        assert result['saved'] and not result.get('sync_error')
        received=result['sync']['received']
        assert received['saved'] and received['execution']=='complete'
    def client_limit(self,patch,name):
        result=self.http('PATCH','/api/v1/clients/'+self.f['client_id']+'/traffic-policy',name,value=patch)
        assert result['saved'] and not result.get('sync_error')
        nodes=result['sync']['nodes']
        assert len(nodes)==1 and nodes[0]['node_id']==self.source_id
        assert nodes[0]['received']['saved'] and nodes[0]['received']['execution']=='complete'
    def new_connection(self,name,allowed):
        self.stop_client();self.start_client();self.traffic(name,allowed);self.stop_client()
    def limits(self):
        # The actual normal A/F12 endpoints synchronously report the owner
        # execution. Saved=true alone cannot authorize the next assertion.
        for role in ['source','landing']:
            self.node_limit(role,0,role+'-A0')
            self.new_connection(role+'-A0-denied',False)
            self.node_limit(role,self.f['a_quota_bytes'],role+'-A-restored')
            self.new_connection(role+'-A-restored-marker',True)
        self.client_limit({'quota_bytes':0},'source-B0')
        self.new_connection('source-B0-denied',False)
        self.stop_controller(self.controller,'B0-center-offline');self.controller=None
        self.new_connection('B0-center-offline-denied',False)
        self.controller=self.start_controller('B0-center-reopen')
        self.client_limit({'quota_bytes':self.f['b_quota_bytes'],'expires_at':None},'source-B-restored')
        self.new_connection('source-B-restored-marker',True)
        expiry=(dt.datetime.now(dt.timezone.utc)-dt.timedelta(seconds=1)).isoformat()
        self.client_limit({'expires_at':expiry},'source-expired')
        self.new_connection('source-expiry-denied',False)
        self.client_limit({'expires_at':None},'source-expiry-cleared')
        self.new_connection('source-expiry-cleared-marker',True)
        self.save('limits.json',{'node_A0':['source','landing'],'entry_B0':True,'entry_expiry':True,'center_offline_B0':True,'controlled_rebuild':'still pending; these checks do not prove reconstruction'})
    def deploy_pair(self,name):
        accepted=self.http('POST','/api/v1/relays/'+self.link['id']+'/deploy',name+'-accepted',value={})
        assert len(accepted)==2 and [t['node_id'] for t in accepted]==[self.landing_id,self.source_id]
        return [self.task(t,name+'-'+role,120) for role,t in zip(['landing','source'],accepted)]
    def apply_count(self,role,name):
        code="from pathlib import Path\nprint(sum(line.startswith('xnode deploy apply ') for line in Path("+repr(self.remote+'/ssh-commands.log')+").read_text().splitlines()))"
        return int(self.command_node(role,python_command(code),name))
    def deployment_failures(self):
        before=self.apply_count('source','before-landing-failure-apply-count')
        self.command_node('landing','touch '+self.remote+'/service/fail-next-core-start','arm-landing-owned-start-failure')
        landing,source=self.deploy_pair('landing-real-start-failure')
        assert landing['status']=='failed' and landing['payload']['outcome']!='applied'
        assert source['status']=='failed' and source['payload']['outcome']=='not_executed'
        assert source['payload']['error_code']=='relay.landing_not_applied'
        assert self.apply_count('source','after-landing-failure-apply-count')==before
        restored=self.deploy_pair('explicit-deploy-after-landing-failure')
        assert all(t['status']=='succeeded' and t['payload']['outcome']=='applied' for t in restored)
        self.new_connection('marker-after-explicit-redeploy',True)
        self.command_node('source','touch '+self.remote+'/service/fail-next-core-start','arm-source-owned-start-failure')
        landing,source=self.deploy_pair('source-real-start-failure')
        assert landing['status']=='succeeded' and landing['payload']['outcome']=='applied'
        assert source['status']=='failed' and source['payload']['outcome']!='applied'
        self.save('deployment-failure-order.json',{'landing_failure_source_apply_calls':0,'source_failure_landing_task':landing,'source_failure_source_task':source,'automatic_retry':False})
        restored=self.deploy_pair('explicit-deploy-after-source-failure')
        assert all(t['status']=='succeeded' and t['payload']['outcome']=='applied' for t in restored)
        self.new_connection('marker-after-source-redeploy',True)
    def package_capacity(self,role,name):
        code="""import os,json
from pathlib import Path
root=Path(%r)
size=sum(p.stat().st_size for p in root.rglob('*') if p.is_file() and not p.is_symlink())
# Original capture copies full dependencies and DB, then writes compressed
# output; preview stages an uploaded archive and its expanded members.
required=3*size
assert required<=%d, 'declared package budget does not cover current complete input'
fs=os.statvfs(root)
assert fs.f_bavail*fs.f_frsize>=required+%d, 'actual tmpfs lacks complete package workspace'
memory=int(next(line.split()[1] for line in Path('/proc/meminfo').read_text().splitlines() if line.startswith('MemAvailable:')))*1024
assert memory>=required+%d, 'physical memory lacks complete package workspace plus runtime/process reserve'
print(json.dumps({'current_files_bytes':size,'required_package_workspace':required,'available':fs.f_bavail*fs.f_frsize}))
"""%(self.remote,self.package_budget,self.runtime_budget,self.runtime_budget+self.process_memory)
        self.command_node(role,python_command(code),name+'-capacity')
        local=os.statvfs(self.out)
        assert local.f_bavail*local.f_frsize>=self.package_budget*3,'local full-package retention capacity insufficient'
    def packages(self,name):
        result={}
        for role in ['source','landing']:
            self.node_id=self.select(role)['node_id'];self.role=role
            self.package_capacity(role,name+'-'+role)
            path=node_original.Proof.download(self,name+'-'+role)
            with tarfile.open(path,'r:gz') as archive:
                manifest=json.load(archive.extractfile('manifest.json'))
            services=manifest['services']
            assert len(services)==1 and services[0]['role']==role
            assert services[0]['link_id']==self.link['id'] and services[0]['version']==self.link['version']
            assert len(manifest['members'])==(1 if role=='source' else 0)
            preview=node_original.Proof.package_post(self,path,name+'-'+role+'-compatible',preview=True)
            assert preview['compatible'] and preview['manifest']['services']==services
            result[role]=path
        return result
    def reject_packages(self,packages,name):
        with sqlite3.connect(self.database) as db:
            before=db.execute('SELECT COUNT(*) FROM tasks').fetchone()[0]
        for role,path in packages.items():
            self.node_id=self.select(role)['node_id'];self.role=role
            node_original.Proof.package_post(self,path,name+'-'+role,preview=True,expected=400)
        with sqlite3.connect(self.database) as db:
            assert db.execute('SELECT COUNT(*) FROM tasks').fetchone()[0]==before
    def restricted_package_rebuild(self,path):
        self.client_limit({'quota_bytes':0},'package-current-B0')
        self.new_connection('package-current-B0-denied',False)
        self.role='source';self.node_id=self.source_id;self.select('source')
        before=node_original.Proof.current_counters(self,'source-before-restricted-rebuild')
        source_before=json.loads(self.command_node('source',python_command(original_manifest(self.remote+'/var/state.db.bundles')),'source-before-rebuild-bundles'))
        ledger=self.ledger()
        self.package_capacity('source','restricted-rebuild')
        accepted=node_original.Proof.package_post(self,path,'restricted-rebuild-admission',expected=202)
        result=self.task(accepted,'restricted-rebuild-task',120)
        assert result['status']=='succeeded' and result['payload']['outcome']=='complete'
        assert result['payload']['installed']['current_preserved']
        after=node_original.Proof.current_counters(self,'source-after-restricted-rebuild')
        current=result['payload']['preparation']['current']
        expected={('node',self.source_id):[current['node']['inbound_total'],current['node']['outbound_total'],current['node']['cycle_usage']]}
        for scope,field in [('client','clients'),('inbound','inbounds'),('outbound','outbounds')]:
            for row in current[field]:expected[(scope,row['scope_id'])]=[row['uplink_total'],row['downlink_total'],row['cycle_usage']]
        assert expected=={tuple(row[:2]):row[2:5] for row in after['counters']}
        def document(value):
            try:return json.loads(value)
            except ValueError:return json.loads(base64.b64decode(value))
        assert before['policy'][0][:2]==after['policy'][0][:2]
        assert document(before['policy'][0][2])==document(after['policy'][0][2])
        keys=['traffic.node_cycle_epoch','traffic.node_a_cycle','traffic.node_quota']
        assert {r[0]:r[1] for r in before['traffic_meta'] if r[0] in keys}=={r[0]:r[1] for r in after['traffic_meta'] if r[0] in keys}
        source_after=json.loads(self.command_node('source',python_command(original_manifest(self.remote+'/var/state.db.bundles')),'source-after-rebuild-bundles'))
        assert source_before and all(source_after.get(key)==value for key,value in source_before.items())
        booked=self.ledger()
        assert booked['history'][:len(ledger['history'])]==ledger['history']
        assert all(new>=old for new,old in zip(booked['usage'],ledger['usage']))
        # Direct adaptation of node-recovery.first_rebuild_denied: observe
        # every actual first-start file after the original stop boundary.
        cut=result['payload']['preparation']['core_stopped_at']
        cutoff=int(dt.datetime.fromisoformat(cut.replace('Z','+00:00')).timestamp()*1_000_000_000)
        code="import json\nfrom pathlib import Path\nr=Path("+repr(self.remote+'/service')+")\nprint(json.dumps([{'file':p.name,'config':json.loads(p.read_text())} for p in sorted(r.glob('core-start-*.json')) if int(p.stem.split('-')[-1])>="+str(cutoff)+"]))"
        starts=json.loads(self.command_node('source',python_command(code),'restricted-first-starts'))
        assert starts
        for start in starts:
            inbound=next(i for i in start['config']['inbounds'] if i['tag']==self.f['source_inbound_tag'])
            assert inbound['settings']['clients']==[]
        self.new_connection('restricted-rebuild-denied',False)
        self.stop_controller(self.controller,'restricted-rebuild-center-offline');self.controller=None
        self.new_connection('restricted-rebuild-offline-denied',False)
        confirmation=self.snapshot('source','restricted-rebuild-owner')['runtime_confirmation']
        assert confirmation['error'] is None and not confirmation['value']['confirmed']
        self.save('restricted-rebuild.json',{'Task':result['id'],'first_start_files':[v['file'] for v in starts],'counters_and_policy_semantics_preserved':True,'source_bundle_bytes_preserved':True,'offline_new_connection_denied':True,'confirmation':confirmation['value']})
        self.controller=self.start_controller('restricted-rebuild-center-reopen')
        self.client_limit({'quota_bytes':self.f['b_quota_bytes']},'after-rebuild-B-allow')
        self.new_connection('after-rebuild-allowed-marker',True)
    def maintenance_and_packages(self):
        original_link=dict(self.link)
        with sqlite3.connect(self.database) as db:
            private_before=json.loads(db.execute('SELECT payload FROM relay_links WHERE id=?',(self.link['id'],)).fetchone()[0])
            ordinary_before=db.execute('SELECT * FROM clients WHERE id=?',(self.f['client_id'],)).fetchone()
        version_one=self.packages('package-v1')
        self.browser('delete-blocked',409)
        self.browser('update')
        self.link=json.loads((self.out/'browser-update-response.json').read_text())['data']['link']
        assert self.link['version']==original_link['version']+1
        for key in ['id','source_node_id','landing_node_id','source_inbound_ids','source_outbound_id','landing_inbound_id','landing_outbound_id']:
            assert self.link[key]==original_link[key]
        with sqlite3.connect(self.database) as db:
            private_after=json.loads(db.execute('SELECT payload FROM relay_links WHERE id=?',(self.link['id'],)).fetchone()[0])
        for key in ['service_id','stat_identity','credential','reality_pair','short_id']:
            assert private_before[key]==private_after[key]
        self.stop_controller(self.controller,'maintenance-controller-exit')
        self.controller=self.start_controller('maintenance-same-DB-key-reopen');self.browser('reopen-updated')
        self.reject_packages(version_one,'incompatible-old-service-package')
        deployed=self.deploy_pair('maintenance-v2-deploy')
        assert all(t['status']=='succeeded' and t['payload']['outcome']=='applied' for t in deployed)
        version_two=self.packages('package-v2')
        self.restricted_package_rebuild(version_two['source'])
        self.browser('detach');self.browser('delete')
        self.reject_packages(version_two,'deleted-service-package')
        for role in ['source','landing']:
            node=self.select(role)['node_id']
            accepted=self.http('POST','/api/v1/nodes/'+node+'/push','deleted-'+role+'-ordinary-push',value={},expected=202)
            terminal=self.task(accepted,'deleted-'+role+'-ordinary-push-task',120)
            assert terminal['status']=='succeeded' and terminal['payload']['outcome']=='applied'
            assert terminal['payload']['receipt']['data']['apply']['runningRevisionId']==terminal['payload']['revision_id']
        active=json.loads(self.command_node('landing','cat '+self.remote+'/var/active.json','deleted-landing-active-config'))
        assert [i['tag'] for i in active['inbounds']]==['xui-api']
        handlers=json.loads(self.command_node('landing',self.remote+'/bin/xray api lsi --server=127.0.0.1:'+str(self.f['landing']['api_port'])+' --isOnlyTags=true','deleted-landing-live-handlers'))
        assert [i['tag'] for i in handlers['inbounds']]==['xui-api']
        with sqlite3.connect(self.database) as db:
            assert db.execute('SELECT COUNT(*) FROM relay_links').fetchone()[0]==0
            assert db.execute('SELECT * FROM clients WHERE id=?',(self.f['client_id'],)).fetchone()==ordinary_before
        self.save('maintenance-and-package-services.json',{'normal_UI_update_and_reopen':True,'stable_owned_ids':True,'delete_blocked_until_explicit_UI_detach':True,'compatible_complete_packages':['source','landing'],'incompatible_and_deleted_packages_rejected':['source','landing'],'ordinary_identity_preserved':True,'deleted_Drafts_both_applied':True})
    def prepare_saved(self):
        source=self.select('source')['node_id'];landing=self.select('landing')['node_id']
        self.source_id,self.landing_id=source,landing
        self.http('POST','/api/v1/clients','ordinary-client',value={'id':self.f['client_id'],'name':self.f['run_name'],'email':'relay-user@example.test','vless_uuid':self.f['client_uuid'],'hy2_auth':uuid.uuid4().hex,'xray_user_stat_identity':self.f['client_stat_identity']})
        for role,id in [('source',source),('landing',landing)]:
            self.http('PATCH','/api/v1/nodes/'+id+'/traffic-policy',role+'-normal-A',value={'quota_bytes':self.f['a_quota_bytes'],'node_usage_mode':self.f[role]['mode']})
            self.http('GET','/api/v1/nodes/'+id+'/draft',role+'-initialize-empty-Draft')
            document={'core':{'core_type':'xray','target_version':'26.7.28','api_address':'127.0.0.1:'+str(self.f[role]['api_port'])},'inbounds':[],'outbounds':[{'id':'direct','tag':self.f[role]['direct_tag'],'protocol':'freedom'}],'raw_patch':{'present':True,'value':{'log':{'loglevel':'info'}}}}
            if role=='source':document['inbounds']=[{'id':self.f['source_inbound_id'],'tag':self.f['source_inbound_tag'],'protocol':'vless','listen':'0.0.0.0','port':self.f['source']['inbound_port'],'default_outbound_id':'direct','protocol_config':{'decryption':'none'},'transport':{'Kind':'raw','Raw':{}},'security':{'Kind':'none'}}]
            self.http('PATCH','/api/v1/nodes/'+id+'/draft',role+'-normal-saved-Draft',value=document)
        self.http('PATCH','/api/v1/clients/'+self.f['client_id']+'/traffic-policy','normal-B',value={'quota_bytes':self.f['b_quota_bytes'],'enabled':True})
        self.http('POST','/api/v1/clients/'+self.f['client_id']+'/assign','normal-Binding',value={'node_id':source,'inbound_ids':[self.f['source_inbound_id']],'enabled':True})
    def browser(self,action,expected=200):
        settings={'base':self.base,'source_id':self.source_id,'landing_id':self.landing_id,'input':self.f,'action':action,'expected':expected,'out':str(self.out),'module':str(pathlib.Path(self.args.playwright_module).resolve()),'chrome':self.args.chrome}
        self.save('browser-'+action+'-settings.json',settings)
        script=r'''
import fs from 'node:fs/promises';import {pathToFileURL} from 'node:url';import assert from 'node:assert/strict';
const s=JSON.parse(await fs.readFile(process.argv[2],'utf8'));
const {chromium}=await import(pathToFileURL(s.module));
const context=await chromium.launchPersistentContext(s.out+'/browser-'+s.action,{executablePath:s.chrome,headless:true,args:['--no-sandbox','--disable-dev-shm-usage'],viewport:{width:1440,height:1000}});
try {
 const page=await context.newPage();await page.goto(s.base+'/nodes/'+s.source_id+'/xray');
 const panel=page.getByRole('region',{name:'Encrypted Relay',exact:true});await panel.waitFor();
 await panel.getByRole('button',{name:'重读中转与最近 Task',exact:true}).waitFor({state:'visible'});
 await page.waitForFunction(()=>!document.querySelector('[aria-label="Relay landing node"]')?.closest('fieldset')?.disabled);
 if(s.action==='create'||s.action==='sql-failure'){
  await panel.getByLabel('Relay landing node',{exact:true}).selectOption(s.landing_id);
  await panel.getByLabel('Relay source inbound '+s.input.source_inbound_id,{exact:true}).check();
  for(const [label,key]of [['落地代理地址','landing_address'],['落地监听地址','landing_listen'],['REALITY target（host:port）','reality_target'],['REALITY SNI','server_name'],['客户端 fingerprint','fingerprint'],['落地监听端口','landing_port']])await panel.getByLabel(label,{exact:true}).fill(String(s.input.connection[key]));
  const response=page.waitForResponse(r=>r.request().method()==='POST'&&new URL(r.url()).pathname==='/api/v1/relays');
  await panel.getByRole('button',{name:'创建并保存两端',exact:true}).click();const res=await response;assert.equal(res.status(),s.expected);const body=await res.json();
  await fs.writeFile(s.out+'/browser-'+s.action+'-response.json',JSON.stringify(body,null,2));
  if(s.expected>=400){assert.equal(await panel.getByLabel('落地代理地址',{exact:true}).inputValue(),s.input.connection.landing_address);assert.equal(await panel.getByLabel('Relay source inbound '+s.input.source_inbound_id,{exact:true}).isChecked(),true);}
  else await panel.getByRole('region',{name:'Relay '+body.data.link.id,exact:true}).waitFor();
 }else if(s.action==='reopen'||s.action==='reopen-updated'){
  await panel.getByRole('button',{name:'修改连接',exact:true}).click();assert.equal(await panel.getByLabel('落地代理地址',{exact:true}).inputValue(),s.input.connection.landing_address);assert.equal(await panel.getByLabel('Relay source inbound '+s.input.source_inbound_id,{exact:true}).isChecked(),true);
  if(s.action==='reopen-updated')assert.equal(await panel.getByLabel('客户端 fingerprint',{exact:true}).inputValue(),s.input.maintenance_fingerprint);
 }else if(s.action==='update'){
  await panel.getByRole('button',{name:'修改连接',exact:true}).click();
  await panel.getByLabel('客户端 fingerprint',{exact:true}).fill(s.input.maintenance_fingerprint);
  const response=page.waitForResponse(r=>r.request().method()==='PATCH'&&new URL(r.url()).pathname.startsWith('/api/v1/relays/'));
  await panel.getByRole('button',{name:'保存中转修改',exact:true}).click();const res=await response;assert.equal(res.status(),200);
  await fs.writeFile(s.out+'/browser-update-response.json',JSON.stringify(await res.json(),null,2));
 }else if(s.action==='detach'){
  const editor=page.getByRole('textbox',{name:'inbounds',exact:true});
  const inbounds=JSON.parse(await editor.inputValue());const selected=inbounds.find(i=>i.id===s.input.source_inbound_id);assert.ok(selected);selected.default_outbound_id='direct';
  await editor.fill(JSON.stringify(inbounds,null,2));
  const response=page.waitForResponse(r=>r.request().method()==='PATCH'&&new URL(r.url()).pathname==='/api/v1/nodes/'+s.source_id+'/draft');
  await page.getByRole('button',{name:'Save Draft',exact:true}).click();const res=await response;assert.equal(res.status(),200);
  await fs.writeFile(s.out+'/browser-detach-response.json',JSON.stringify(await res.json(),null,2));
 }else if(s.action==='delete'||s.action==='delete-blocked'){
  await panel.getByRole('button',{name:'删除中转',exact:true}).click();
  const response=page.waitForResponse(r=>r.request().method()==='DELETE'&&new URL(r.url()).pathname.startsWith('/api/v1/relays/'));
  await panel.getByRole('button',{name:'确认删除此中转',exact:true}).click();const res=await response;assert.equal(res.status(),s.expected);
  await fs.writeFile(s.out+'/browser-'+s.action+'-response.json',JSON.stringify(await res.json(),null,2));
 }else if(s.action==='deploy'){
  const response=page.waitForResponse(r=>r.request().method()==='POST'&&new URL(r.url()).pathname.endsWith('/deploy'));
  await panel.getByRole('button',{name:'显式部署：先落地后入口',exact:true}).click();const res=await response;assert.equal(res.status(),200);await fs.writeFile(s.out+'/browser-deploy-response.json',JSON.stringify(await res.json(),null,2));
 }
 await panel.screenshot({path:s.out+'/browser-'+s.action+'.png'});
}finally{await context.close();}
'''
        (self.out/'browser.mjs').write_text(script)
        # Reuse controller-recovery.browser's short /proc directory alias;
        # Chrome's singleton socket must fit sun_path without leaving .local.
        directory=os.open(self.out,os.O_RDONLY|os.O_DIRECTORY)
        try:
            self.command(['node',str(self.out/'browser.mjs'),str(self.out/('browser-'+action+'-settings.json'))],'normal-browser-'+action,env={'TMPDIR':'/proc/'+str(os.getpid())+'/fd/'+str(directory)})
        finally:os.close(directory)
    def marker(self):
        role='landing';self.select(role);self.role=role
        code="""import json,time
from pathlib import Path
from http.server import BaseHTTPRequestHandler,ThreadingHTTPServer
ROOT=Path(%r)
LANDING=%r
class Marker(BaseHTTPRequestHandler):
 def do_POST(self):
  if self.client_address[0]!=LANDING:
   self.send_error(403);return
  body=self.rfile.read(int(self.headers.get('Content-Length','0')));response=%r+b'R'*%d
  with (ROOT/'fixture/markers.jsonl').open('a') as f:f.write(json.dumps({'path':self.path,'peer':self.client_address[0],'request_bytes':len(body),'response_bytes':len(response),'at_ns':time.time_ns()})+'\\n')
  self.send_response(200);self.send_header('X-Relay-Peer',self.client_address[0]);self.send_header('X-Relay-Marker',%r);self.send_header('Content-Length',str(len(response)));self.end_headers()
  if self.path.startswith('/hold'):
   (ROOT/'fixture/hold-entered').touch()
   while not (ROOT/'fixture/hold-release').exists():time.sleep(.05)
  self.wfile.write(response)
 def log_message(self,*args):pass
ThreadingHTTPServer((LANDING,%d),Marker).serve_forever()
"""%(self.remote,self.f['landing']['host'],self.f['marker'].encode(),self.f['response_bytes'],self.f['marker'],self.f['landing']['marker_port'])
        self.upload('fixture/marker.py',code.encode())
        self.command_node(role,'nohup python3 '+self.remote+'/fixture/marker.py >'+self.remote+'/fixture/marker.log 2>&1 </dev/null & echo $! >'+self.remote+'/fixture/marker.pid','start-marker')
    def start_client(self,wrong_service=False):
        outbound={'tag':'proxy','protocol':'vless','settings':{'address':self.f['source']['host'],'port':self.f['source']['inbound_port'],'id':self.f['client_uuid'],'encryption':'none'},'streamSettings':{'network':'tcp','security':'none'}}
        if wrong_service:
            draft=self.http('GET','/api/v1/nodes/'+self.source_id+'/draft','source-read-service-public-connection')['draft']
            v=next(o for o in draft['document']['outbounds'] if o['id']==self.link['source_outbound_id'])['vless'];r=v['security']['Reality']
            outbound['settings'].update(address=v['address'],port=v['port']);outbound['streamSettings']={'network':'tcp','security':'reality','realitySettings':{'serverName':r['ServerName'],'fingerprint':r['Fingerprint'],'publicKey':r['PublicKey'],'shortId':r['ShortID']}}
        name='ordinary-at-service' if wrong_service else 'ordinary-entry-client'
        config={'log':{'loglevel':'info'},'inbounds':[{'listen':'127.0.0.1','port':self.f['socks_port'],'protocol':'socks','settings':{'auth':'noauth','udp':False}}],'outbounds':[outbound]}
        self.save(name+'.json',config)
        self.client=self.command([str(pathlib.Path(self.args.core).resolve()),'run','-config',str(self.out/(name+'.json'))],name,background=True)
        wait_for(lambda:self.socket_ready(self.f['socks_port']),10,'ordinary client SOCKS')
    @staticmethod
    def socket_ready(port):
        try:s=socket.create_connection(('127.0.0.1',port),.1);s.close();return True
        except OSError:return False
    def stop_client(self):
        if self.client and self.client.poll() is None:self.client.terminate();self.client.wait(timeout=10)
        self.client=None
    def traffic(self,name,allowed=True):
        request=self.out/'request.bin';request.write_bytes(b'U'*self.f['request_bytes'])
        result=subprocess.run(['curl','--silent','--show-error','--max-time','8','--noproxy','','--socks5-hostname','127.0.0.1:'+str(self.f['socks_port']),'-D',str(self.out/(name+'.headers')),'-o',str(self.out/(name+'.body')),'--data-binary','@'+str(request),'http://'+self.f['landing']['host']+':'+str(self.f['landing']['marker_port'])+'/'+self.f['marker']+'-'+name],stdout=subprocess.PIPE,stderr=subprocess.PIPE)
        (self.out/(name+'.stderr')).write_bytes(result.stderr);self.record({'name':name,'exit':result.returncode,'expected_allowed':allowed})
        if allowed:
            assert result.returncode==0, name+': request did not complete'
            assert (self.out/(name+'.body')).read_bytes()==self.f['marker'].encode()+b'R'*self.f['response_bytes']
            assert 'X-Relay-Marker: '+self.f['marker'] in (self.out/(name+'.headers')).read_text()
            assert 'X-Relay-Peer: '+self.f['landing']['host'] in (self.out/(name+'.headers')).read_text()
        else:assert result.returncode!=0, name+': denied new connection succeeded'
    def close(self):
        self.stop_client()
        if self.controller and self.controller.poll() is None:self.stop_controller(self.controller,'stop-controller');self.controller=None
        released=[]
        for h in self.hosts:
            role=h['role'];self.role=role;self.select(role)
            self.save('execution-retention.json',{'at':stamp(),'stage':'drain-and-retain','current_host':role,'execution_rights_returned':False,'keepers':{v['role']:v['identity'] for v in self.hosts if not v.get('released')}})
            self.remote_command(python_command(drain_namespace(h['identity'])),role+'-drain-owned-namespace')
            # The real owner and other runtime processes have exited; keep
            # the exact mount alive until all unique dynamic bytes are local.
            manifest=json.loads(self.remote_command(python_command(original_manifest(self.remote)),role+'-original-manifest',namespace=True))
            self.save(role+'-original-manifest.json',manifest)
            required=sum(v['bytes'] for v in manifest.values() if v['kind']=='file')
            local=os.statvfs(self.out)
            assert local.f_bavail*local.f_frsize>=required*3+1048576,'insufficient local retention capacity; keep remote mirror'
            excludes=' '.join('--exclude='+shlex.quote('./'+name) for name in REPRODUCIBLE_BINARIES)
            archive=self.remote_command('tar '+excludes+' -C '+shlex.quote(self.remote)+' -czf - .',role+'-original-archive',namespace=True)
            path=self.out/(role+'-original-archive.stdout')
            with path.open('rb') as retained:os.fsync(retained.fileno())
            databases=verify_originals(path,manifest,self.out/(role+'-originals'))
            after_manifest=json.loads(self.remote_command(python_command(original_manifest(self.remote)),role+'-original-manifest-after',namespace=True))
            assert manifest==after_manifest,'originals changed during retention; keep remote mirror'
            self.save(role+'-retention.json',{'originals':str(path),'sha256':hashlib.sha256(archive).hexdigest(),'manifest':role+'-original-manifest.json','verified_files':len(manifest),'verified_SQLite_databases':databases,'binary_inputs':'binary-inputs.json','excluded_reproducible_binaries':REPRODUCIBLE_BINARIES,'local_is_persistent_original':True})
            self.remote_command(python_command(release_keeper(h['identity'])),role+'-release-retained-namespace')
            h['released']=True
            (self.out/(role+'-namespace.stderr')).write_bytes(h['namespace_stderr'].read())
            h['namespace_channel'].close()
            self.remote_command('systemctl show xnode-agent.service xray.service --property=MainPID --property=ActiveState\nsha256sum /etc/xui/agent/config.json\nss -H -lntp',role+'-normal-after')
            before=(self.out/(role+'-normal-before.stdout')).read_text().splitlines();after=(self.out/(role+'-normal-after.stdout')).read_text().splitlines()
            # Runtime listener rows can have changing SSH connections, but the
            # normal service PIDs and canonical config identity must remain.
            assert before[:6]==after[:6],role+': normal baseline changed'
            occupied=self.remote_command("ss -H -lnt | awk "+shlex.quote('$4 ~ /:('+'|'.join(map(str,h['ports']))+')$/ {print}'),role+'-released-port-check')
            assert not occupied.strip(),role+': an owned listener remains'
            audit="""python3 - <<'PY'
import pathlib,json
root=%r
active=[]
for entry in pathlib.Path('/proc').iterdir():
 if not entry.name.isdigit():continue
 try:
  args=(entry/'cmdline').read_bytes().split(bytes([0]))
  if args and (args[0].decode().startswith(root+'/bin/') or any(a.decode()==root+'/sshd_config' or a.decode()==root+'/fixture/marker.py' for a in args)):
   if not (entry/'stat').read_text().split(') ')[1].startswith('Z'):active.append(int(entry.name))
 except (FileNotFoundError,PermissionError,ProcessLookupError):pass
print(json.dumps(active))
assert not active
PY"""%self.remote
            self.remote_command(audit,role+'-owned-process-drain')
            released.append({'role':role,'host':h['host'],'namespace_closed':True,'listeners':0,'static_originals':str(path),'normal_baseline_preserved':True});h['admin'].close()
        for name,proc,out,err in self.processes:
            if proc.poll() is None:proc.terminate();proc.wait(timeout=20)
            out.close();err.close()
        complete=(self.out/'result.json').exists() and json.loads((self.out/'result.json').read_text()).get('complete',False)
        self.save('execution-release.json',{'at':stamp(),'owner':self.f['owner'],'active_remote_instances':0,'active_local_instances':0,'hosts':released,'execution_rights':'held by '+self.f['owner']+(' until explicit role-mailbox handback to PM11-2143' if self.f['owner']=='WORKER-PM11-2144' else ' as sole owner; run drain does not transfer execution rights'),'product_complete':complete,'static_originals_preserved':True})
    def run(self):
        for port in [self.f['http_port'],self.f['socks_port']]:
            with socket.socket() as probe:probe.bind(('127.0.0.1',port))
        self.command(['go','version','-m',str(self.binary),str(pathlib.Path(self.args.agent).resolve()),str(pathlib.Path(self.args.xnode).resolve())],'actual-binary-build-info')
        self.command([str(pathlib.Path(self.args.core).resolve()),'version'],'fixed-official-Core')
        self.command(['ssh-keygen','-q','-t','ed25519','-N','','-f',str(self.out/'node-key')],'own-product-SSH-key')
        self.controller=self.start_controller('normal-controller')
        self.prepare('source');self.prepare('landing');self.prepare_saved();self.marker()
        with sqlite3.connect(self.database) as db:
            before=db.execute('SELECT node_id,draft_version,document FROM node_drafts ORDER BY node_id').fetchall()
            db.execute("CREATE TRIGGER relay_proof_reject AFTER INSERT ON relay_links BEGIN SELECT RAISE(ABORT,'owned proof SQL failure'); END")
        self.browser('sql-failure',500)
        with sqlite3.connect(self.database) as db:
            assert db.execute('SELECT node_id,draft_version,document FROM node_drafts ORDER BY node_id').fetchall()==before
            assert db.execute('SELECT COUNT(*) FROM relay_links').fetchone()[0]==0
            db.execute('DROP TRIGGER relay_proof_reject')
        self.save('actual-SQL-rollback.json',{'same_Draft_rows':True,'relay_rows':0,'trigger':'AFTER INSERT abort, after both Draft saves'})
        self.browser('create');created=json.loads((self.out/'browser-create-response.json').read_text());self.link=created['data']['link']
        self.stop_controller(self.controller,'first-controller-exit');self.controller=self.start_controller('same-DB-key-new-controller');self.browser('reopen')
        for role,id in [('source',self.source_id),('landing',self.landing_id)]:self.http('POST','/api/v1/nodes/'+id+'/draft/compile',role+'-complete-compiled',value={})
        # The first actual landing installation must already enforce A0;
        # a later policy update cannot substitute for this original owner seam.
        self.http('PATCH','/api/v1/nodes/'+self.landing_id+'/traffic-policy','landing-A0-before-first-install',value={'quota_bytes':0,'node_usage_mode':self.f['landing']['mode']})
        self.browser('deploy');accepted=json.loads((self.out/'browser-deploy-response.json').read_text())['data']
        assert len(accepted)==2 and accepted[0]['node_id']==self.landing_id and accepted[1]['node_id']==self.source_id
        terminal=[self.task(t,'initial-'+str(n)+'-Task',120) for n,t in enumerate(accepted)]
        assert all(t['status']=='succeeded' and t['payload']['outcome']=='applied' for t in terminal), 'both actual applications must complete'
        restricted=self.snapshot('landing','first-install-A0-owner')
        confirmation=restricted['runtime_confirmation']['value']
        assert restricted['runtime_confirmation']['error'] is None and confirmation['confirmed']
        assert confirmation['limits']['node_quota_bytes']==0
        effective=json.loads(self.command_node('landing','cat '+self.remote+'/var/active.json','first-install-A0-file'))
        # Original PrepareEffectiveConfig retains business inbound objects
        # with no permitted users; F05 removes their live handlers for A0.
        business=next(i for i in effective['inbounds'] if i['tag']==self.link['landing_inbound_id'])
        assert business['settings']['clients']==[]
        handlers=json.loads(self.command_node('landing',self.remote+'/bin/xray api lsi --server=127.0.0.1:'+str(self.f['landing']['api_port'])+' --isOnlyTags=true','first-install-A0-handlers'))
        assert [i['tag'] for i in handlers['inbounds']]==['xui-api']
        self.start_client();self.traffic('first-install-A0-denied',allowed=False);self.stop_client()
        self.node_limit('landing',self.f['a_quota_bytes'],'landing-A-allow')
        # Bounded diagnostics of only this run's private data path. These
        # TCP connections are not an authenticated Relay success claim.
        for role,host,port in [('source',self.f['landing']['host'],self.f['landing']['inbound_port']),('landing',self.f['landing']['host'],self.f['landing']['marker_port'])]:
            code='import socket\nwith socket.create_connection(('+repr(host)+','+str(port)+'),5):pass\nprint("private TCP endpoint reachable")'
            self.command_node(role,python_command(code),'private-data-path-connect')
        code="""import urllib.request,urllib.error
try:
 urllib.request.build_opener(urllib.request.ProxyHandler({})).open(urllib.request.Request(%r,data=b'direct-source-must-be-denied'),timeout=5)
except urllib.error.HTTPError as e:
 assert e.code==403
 print('source direct marker denied: HTTP 403')
else:raise AssertionError('source direct marker accepted')
"""%('http://'+self.f['landing']['host']+':'+str(self.f['landing']['marker_port'])+'/direct-source')
        self.command_node('source',python_command(code),'source-direct-marker-denied')
        self.start_client();self.traffic('two-end-landing-marker')
        time.sleep(2)
        snapshots={role:self.snapshot(role,'initial-owner-snapshot') for role in ['source','landing']}
        for role,s in snapshots.items():
            assert s['traffic']['error'] is None and s['traffic']['value']['node']['cycle_usage']>0
            assert s['runtime_confirmation']['error'] is None and s['runtime_confirmation']['value']['confirmed']
        assert [v['scope_id'] for v in snapshots['source']['traffic']['value']['clients']]==[self.f['client_id']]
        assert snapshots['landing']['traffic']['value']['clients']==[]
        self.save('checkpoint.json',{'at':stamp(),'link_id':self.link['id'],'task_ids':[t['id'] for t in terminal],'source_revision':terminal[1]['payload']['revision_id'],'landing_revision':terminal[0]['payload']['revision_id'],'real_independent_nodes':{h['role']:h['node_id'] for h in self.hosts},'actual_marker':self.f['marker'],'service_client_contributions':0,'same_DB_trusted_projection_and_strict_policy':True,'ordinary_preserved':True,'restricted_first_install_F05':True,'scope':'original owner A0 first install, real two-end traffic and A/non-B split; further restrictions/rebuild/package/negative sequence follow'})
        print('CHECKPOINT '+str(self.out/'checkpoint.json'),flush=True)
        self.stop_client();self.start_client(wrong_service=True)
        self.traffic('ordinary-credential-at-service-denied',allowed=False);self.stop_client()
        self.online_services();self.accounting();self.limits();self.deployment_failures();self.maintenance_and_packages()
        self.save('result.json',{'complete':True,'initial_real_chain':True,'accounting_and_live_limits':True,'online_service_exclusion':True,'actual_deployment_failure_order':True,'current_B0_restricted_rebuild':True,'source_landing_package_compatibility':True,'normal_UI_maintenance':True,'resource_release':'separate execution-release.json required','PM_independent_acceptance':'not performed by Worker'})

def main():
    os.umask(0o077)
    if len(os.sys.argv)>1 and os.sys.argv[1]=='check-local-isolation':
        p=argparse.ArgumentParser();p.add_argument('mode');p.add_argument('--out',required=True)
        check_local_isolation(p.parse_args().out);return
    p=argparse.ArgumentParser();p.add_argument('--input',required=True);p.add_argument('--out',required=True)
    for name in ['binary','agent','xnode','core','node-profile','landing-authorization','playwright-module'] :p.add_argument('--'+name,required=True)
    p.add_argument('--chrome',default='/opt/google/chrome/chrome');args=p.parse_args();proof=Proof(args)
    try:proof.run()
    finally:proof.close()
if __name__=='__main__':main()
