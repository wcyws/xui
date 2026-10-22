#!/usr/bin/env python3
"""One parameterized core-update production caller; no old lab inputs.

Reuse the public controller-recovery HTTP/process helpers and relay namespace
identity/drain/retention and node-recovery certificate fixture/service extension.
All remote writers enter the one new task cgroup before touching private tmpfs.
The private systemd bridge controls real Agent/Core, never the host services.
"""
import argparse, ast, base64, copy, hashlib, importlib.util, json, os, pathlib, re
import shlex, socket, sqlite3, subprocess, sys, threading, time, traceback
import datetime as dt
import tarfile
import paramiko

REPO = pathlib.Path(__file__).resolve().parents[2]
def module(name,path):
    spec=importlib.util.spec_from_file_location(name,path)
    value=importlib.util.module_from_spec(spec);spec.loader.exec_module(value);return value
original=module('core_update_original',REPO/'tools/verification/controller-recovery.py')
relay=module('core_update_relay',REPO/'tools/relay-proof/proof.py')
node=module('core_update_node',REPO/'tools/verification/node-recovery.py')
wait_for,stamp=original.wait_for,original.stamp
OLD='26.7.28';NEW='26.9.9'
OLD_HASH='64d46afb80adea1bf97a0d467e83f4a9ac1ebd0995891e84bca3f1a1d1affb1d'
NEW_HASH='c4ae6798c38e0e5343b192406746333cd0ba7ff3eb984f8c4b9939dcb68c3f8a'
def sha(path):return hashlib.sha256(pathlib.Path(path).read_bytes()).hexdigest()
def timestamp_ns(value):
    match=re.fullmatch(r'(.+T\d{2}:\d{2}:\d{2})(?:\.(\d+))?(Z|[+-]\d{2}:\d{2})',value)
    return int(dt.datetime.fromisoformat(match[1]+match[3].replace('Z','+00:00')).timestamp())*1000000000+int((match[2] or '').ljust(9,'0'))
def quoted_python(source):return '/usr/bin/python3 -c '+shlex.quote(source)
def probe(host,port):
    try:
        with socket.create_connection((host,port),.3):return True
    except OSError:return False

class Proof(original.Proof):
    def __init__(self,args):
        self.args=args;self.f=json.loads(pathlib.Path(args.input).read_text())
        self.out=pathlib.Path(args.out).resolve();self.out.mkdir(mode=0o700,parents=True,exist_ok=False)
        self.remote=self.f['remote_root'].rstrip('/');self.cg=self.f['control_group']
        if self.remote!='/run/xui-core-update-2165' or self.cg!='/sys/fs/cgroup/xui-core-update-2165':raise ValueError('use the exact new task root/control group')
        if self.f['tmpfs_bytes']>234881024 or self.f['memory_max']>469762048 or self.f['fresh_mem_available_min']<603979776:raise ValueError('resource ceiling differs from grant')
        self.executions=[];self.record_lock=threading.Lock();self.processes=[];self.admin=None;self.identity=None;self.keeper=None;self.controller=None;self.boundaries=[];self.created=False
        self.binary=pathlib.Path(args.binary).resolve() if args.binary else None
        self.database=self.out/'controller.db';self.key=self.out/'controller.key';self.base='http://127.0.0.1:'+str(self.f['http_port'])
        self.save('input.json',self.f)
        self.save('source-binding.json',{str(p.relative_to(REPO)):sha(p) for p in [pathlib.Path(__file__),REPO/'tools/verification/core-update.browser.mjs',REPO/'tools/verification/controller-recovery.py',REPO/'tools/relay-proof/proof.py',REPO/'tools/verification/node-recovery.py',REPO/'tools/client-observation-proof/node_runtime.go']})
    def budget(self):
        sizes={name:pathlib.Path(getattr(self.args,name)).stat().st_size for name in ['xnode','agent','old_core','new_core']}
        assert sha(self.args.old_core)==OLD_HASH and sha(self.args.new_core)==NEW_HASH
        # Old Core is hardlinked for old target and client; no second page copy.
        # Install holds a new candidate plus its ZIP until exclusive publication.
        fixture=pathlib.Path(self.args.fixture).stat().st_size if getattr(self.args,'fixture',None) else None
        fixed=sum(sizes.values());install_peak=fixed+sizes['new_core']+21356337+self.f['dynamic_reserve_bytes']
        setup_peak=sizes['xnode']+2*sizes['agent']+sizes['old_core']+(fixture or 0)+self.f['dynamic_reserve_bytes']
        peak_files=max(install_peak,setup_peak)
        peak_total=peak_files+self.f['process_budget_bytes']
        value={'actual_asset_bytes':sizes,'setup_fixture_bytes':fixture,'setup_copy_window_bytes':setup_peak,'install_reuse_window_bytes':install_peak,'new_zip_bytes':21356337,'file_peak_bytes':peak_files,'memory_peak_plan_bytes':peak_total,'tmpfs_bytes':self.f['tmpfs_bytes'],'memory_max':self.f['memory_max'],'sequence':'client stopped before install; one Agent/one tested Core/one client Core only; reuse includes installed new file plus downloaded ZIP/candidate; setup helper and copied Agent removed before install','charging':'new holder and every direct stdin writer enter child before first private page; private sshd inherits child so production SFTP/download/extraction descendants are charged','process_estimate_is_not_measurement':True,'setup_measured':fixture is not None}
        self.save('budget.json',value)
        assert peak_files<=self.f['tmpfs_bytes'] and peak_total<=self.f['memory_max'],'final artifact budget exceeds grant'
        return value
    def connect(self):
        p=pathlib.Path(self.args.node_profile)
        if p.stat().st_mode&0o077:raise ValueError('administrative profile must be owner restricted')
        profile=json.loads(p.read_text());assert profile['host']=='10.1.2.22'
        self.node_host=profile['host'];self.admin=paramiko.SSHClient();self.admin.set_missing_host_key_policy(paramiko.AutoAddPolicy())
        self.admin.connect(profile['host'],port=profile.get('ssh_port') or 22,username=profile['username'],password=profile['password'],look_for_keys=False,allow_agent=False,timeout=15)
        self.admin.get_transport().set_keepalive(15)
    def remote_command(self,command,name,namespace=False,check=True):
        if namespace:
            # The exec session stays outside the child. A newly forked task
            # writer enters it, then joins the verified private mount namespace.
            enter="import os\nfrom pathlib import Path\n"+relay.namespace_check(self.identity)+"\nPath(%r).write_text(str(os.getpid()))\nos.execvp('nsenter',['nsenter','-t',%r,'-m','--','/bin/sh','-ec',%r])\n"%(self.cg+'/cgroup.procs',str(self.keeper),command)
            command=quoted_python(enter)
        return original.Proof.remote_command(self,command,name,check=check)
    def upload(self,relative,data,mode=0o600):
        target=self.remote+'/'+relative
        source="import os,sys,hashlib\nfrom pathlib import Path\n"+relay.namespace_check(self.identity)+"\nPath(%r).write_text(str(os.getpid()))\nos.execvp('nsenter',['nsenter','-t',%r,'-m','--','/usr/bin/python3','-c',%r])\n"%(self.cg+'/cgroup.procs',str(self.keeper),"import os,sys,hashlib\nfrom pathlib import Path\np=Path(%r);p.parent.mkdir(parents=True,exist_ok=True)\nh=hashlib.sha256();count=0\nwith p.open('xb') as f:\n for b in iter(lambda:sys.stdin.buffer.read(1048576),b''):f.write(b);h.update(b);count+=len(b)\np.chmod(%d)\nprint(count,h.hexdigest())\n"%(target,mode))
        incoming,out,err=self.admin.exec_command(quoted_python(source),timeout=60)
        incoming.write(data);incoming.channel.shutdown_write();raw,error=out.read(),err.read();code=out.channel.recv_exit_status()
        self.record({'name':'charged upload '+relative,'bytes':len(data),'sha256':hashlib.sha256(data).hexdigest(),'exit':code})
        (self.out/('upload-'+relative.replace('/','-')+'.stderr')).write_bytes(error)
        assert code==0 and raw.decode().strip()==str(len(data))+' '+hashlib.sha256(data).hexdigest(),'charged writer failed; originals retained'
    def env(self):return 'export PATH='+shlex.quote(self.remote+'/bin:/usr/local/sbin:/usr/local/bin:/usr/sbin:/usr/bin:/sbin:/bin')+'\nexport XUI_PUSH_SERVICE_ROOT='+shlex.quote(self.remote+'/service')+'\nexport XUI_PUSH_API=127.0.0.1:'+str(self.f['api_port'])+'\nexport TMPDIR='+shlex.quote(self.remote+'/tmp')+'\n'
    def command_node(self,cmd,name,check=True):return self.remote_command(self.env()+cmd,name,namespace=True,check=check)
    def normal(self,name):
        source="""import json,subprocess,hashlib,os,stat,re
from pathlib import Path
units=['xnode-agent.service','xray.service','ssh.service']
def file_hash(path):
 digest=hashlib.sha256()
 with Path(path).open('rb') as f:
  for b in iter(lambda:f.read(1048576),b''):digest.update(b)
 return digest.hexdigest()
services={}
for unit in units:
 text=subprocess.check_output(['systemctl','show',unit,'--property=MainPID','--property=ActiveState','--property=ExecMainStartTimestampMonotonic','--property=FragmentPath']).decode()
 fields=dict(line.split('=',1) for line in text.splitlines());pid=int(fields['MainPID'])
 assert fields['ActiveState']=='active' and pid>0
 p=Path('/proc')/str(pid);fields.update(start_ticks=p.joinpath('stat').read_text().rsplit(')',1)[1].split()[19],executable=os.readlink(p/'exe'),sha256=file_hash(p/'exe'))
 services[unit]=fields
targets={}
for path in ['/etc/xui','/etc/systemd/system','/var/lib/xui','/opt/xui/cores','/usr/local/bin/xnode']:
 s=Path(path).stat();assert stat.S_ISREG(s.st_mode) if path.endswith('/xnode') else stat.S_ISDIR(s.st_mode)
 targets[path]={'device':s.st_dev,'inode':s.st_ino,'mode':s.st_mode}
tcp=subprocess.check_output(['ss','-H','-lnt']).decode();udp=subprocess.check_output(['ss','-H','-lnu']).decode()
listeners=subprocess.check_output(['ss','-H','-lntup']).decode()
protected=sorted(x for x in listeners.splitlines() if any(re.search(r':'+str(p)+r'\\s',x) for p in [22,53,443]))
resolv=Path('/etc/resolv.conf')
print(json.dumps({'services':services,'canonical_targets':targets,'config_sha256':hashlib.sha256(Path('/etc/xui/agent/config.json').read_bytes()).hexdigest(),'dns_config_sha256':hashlib.sha256(resolv.read_bytes()).hexdigest(),'protected_listeners':protected,'tcp_ports':tcp,'udp_ports':udp,'root_available':os.statvfs('/').f_bavail*os.statvfs('/').f_frsize,'mem_available':int(next(x.split()[1] for x in Path('/proc/meminfo').read_text().splitlines() if x.startswith('MemAvailable:')))*1024}))
"""
        value=json.loads(self.remote_command(quoted_python(source),name));self.save(name+'.json',value);return value
    def preflight(self):
        value=self.normal('normal-before')
        ports=[self.f[k] for k in ['remote_ssh_port','api_port','vless_port','hy2_port','marker_port','client_port']]
        for protocol in ['tcp_ports','udp_ports']:
            for line in value[protocol].splitlines():assert not any(line.split()[3].endswith(':'+str(p)) for p in ports),protocol+': port occupied'
        assert value['mem_available']>=self.f['fresh_mem_available_min']
        controllers=self.remote_command('test ! -e '+shlex.quote(self.remote)+'\ntest ! -e '+shlex.quote(self.cg)+'\ncat /sys/fs/cgroup/cgroup.controllers','new-resource-preflight')
        assert all(x in controllers.decode().split() for x in ['memory','pids'])
        return value
    def prepare(self):
        assert self.args.serial_lease,'explicit PM serial lease required before remote writes'
        self.before=self.preflight();self.budget()
        setup="from pathlib import Path\nr=Path(%r);g=Path(%r)\nassert not r.exists() and not g.exists()\ng.mkdir()\nfor n,v in [('memory.max',%d),('memory.swap.max',0),('pids.max',96)]:\n (g/n).write_text(str(v));assert (g/n).read_text().strip()==str(v)\nr.mkdir(mode=0o700)\n"%(self.remote,self.cg,self.f['memory_max'])
        self.remote_command(quoted_python(setup),'new-child-limits-before-writes')
        self.created=True;self.save('resource-ledger.json',{'owner':self.f['owner'],'root':self.remote,'control_group':self.cg,'created':True,'released':False})
        keeper="import os,subprocess,json\nfrom pathlib import Path\nPath(%r).write_text(str(os.getpid()))\nos.execvp('unshare',['unshare','--mount','--propagation','private','/usr/bin/python3','-c',%r])\n"%(self.cg+'/cgroup.procs',"import os,subprocess,json\nfrom pathlib import Path\nsubprocess.run(['mount','-n','-t','tmpfs','-o','size=%d,mode=0700,exec','tmpfs',%r],check=True)\np=Path('/proc')/str(os.getpid());print(json.dumps({'pid':os.getpid(),'start':p.joinpath('stat').read_text().rsplit(')',1)[1].split()[19],'namespace':os.readlink(p/'ns/mnt')}),flush=True)\nos.execvp('sleep',['sleep','infinity'])\n"%(self.f['tmpfs_bytes'],self.remote))
        _,out,err=self.admin.exec_command('exec nohup '+quoted_python(keeper),timeout=30)
        line=out.readline();assert line,'namespace holder failed before identity'
        self.identity=json.loads(line);self.keeper=self.identity['pid'];self.namespace_channel=out.channel;self.namespace_error=err;self.save('namespace-identity.json',self.identity)
        self.remote_command('mkdir -p '+ ' '.join(shlex.quote(self.remote+'/'+p) for p in ['bin','var','tmp','etc-xui/agent','units','service','fixture','cores/xray/'+OLD,'cores/xray/'+NEW,'node-state']), 'private-paths',namespace=True)
        for name,path in [('xnode',self.args.xnode),('xnode-agent',self.args.agent),('xray',self.args.old_core),('fixture',self.args.fixture)]:self.upload('bin/'+name,pathlib.Path(path).read_bytes(),0o755)
        self.command(['ssh-keygen','-q','-t','ed25519','-N','','-f',str(self.out/'node-key')],'fresh-node-key')
        credential=self.http('POST','/api/v1/credentials','new-credential',value={'name':self.f['run_name'],'type':'private_key','username':'root','secret':(self.out/'node-key').read_text()})
        n=self.http('POST','/api/v1/nodes','new-node',value={'alias':self.f['node_alias'],'host':self.node_host,'port':self.f['remote_ssh_port'],'credential':credential['id']});self.node_id=n['ID']
        self.upload('authorized_keys',(self.out/'node-key.pub').read_bytes())
        self.command_node("ssh-keygen -q -t ed25519 -N '' -f "+self.remote+'/host_key','private-host-key')
        config={'traffic_interval':'1s','state_db_path':self.remote+'/var/state.db','ipc_socket_path':self.remote+'/agent.sock','core':{'type':'xray','api_address':'127.0.0.1:'+str(self.f['api_port'])}}
        self.upload('etc-xui/agent/config.json',json.dumps(config).encode())
        initial={'log':{'loglevel':'warning'},'api':{'tag':'api','services':['HandlerService','StatsService']},'stats':{},'inbounds':[{'tag':'api-in','listen':'127.0.0.1','port':self.f['api_port'],'protocol':'dokodemo-door','settings':{'address':'127.0.0.1'}}],'outbounds':[{'tag':'prepared-direct','protocol':'freedom'}],'routing':{'rules':[{'type':'field','inboundTag':['api-in'],'outboundTag':'api'}]}}
        self.upload('var/active.json',json.dumps(initial).encode())
        argv=['/usr/bin/env','-u','xray.location.confdir','-u','XRAY_LOCATION_CONFDIR','--',self.remote+'/bin/xray','run','-config',self.remote+'/var/active.json']
        self.upload('service/loaded.json',json.dumps(argv).encode())
        self.upload('units/xray.service',('[Service]\nType=simple\nExecStart='+shlex.join(argv)+'\n').encode())
        self.upload('units/xnode-agent.service',('[Service]\nType=simple\nExecStart='+self.remote+'/bin/xnode-agent\n').encode())
        # Original bridge with own cgroup/mount identity guard and fixed installed
        # paths admitted for these two real Core executables.
        bridge=relay.bridge(self.remote,self.identity)
        bridge=bridge.replace("assert mounts.get(str(root.parent))=='tmpfs'", "assert mounts.get(str(root))=='tmpfs'")
        bridge=bridge.replace(repr([self.remote+'/bin/xray',self.remote+'/bin/xnode-agent']),repr([self.remote+'/bin/xray',self.remote+'/bin/xnode-agent','/opt/xui/cores/xray/'+OLD+'/xray','/opt/xui/cores/xray/'+NEW+'/xray']))
        bridge=bridge.replace("if old:\n  os.kill(old,signal.SIGTERM)","if old:\n  owned_signal(old,signal.SIGTERM)")
        bridge=bridge.replace("cmd=a[0]", "cmd=a[0]\nwith (r/'calls.jsonl').open('a') as f:f.write(json.dumps({'at_ns':time.time_ns(),'command':cmd,'loaded':json.loads((r/'loaded.json').read_text()),'pid':pid()})+'\\n')")
        for name in ['systemctl','busctl']:self.upload('bin/'+name,bridge.encode(),0o755)
        force='#!/bin/sh\n'+self.env()+'printf \'%s\\n\' "$SSH_ORIGINAL_COMMAND" >>'+self.remote+'/ssh-commands.log\nif [ "$SSH_ORIGINAL_COMMAND" = "internal-sftp" ]; then exec /usr/lib/openssh/sftp-server; fi\nexec /bin/sh -c "$SSH_ORIGINAL_COMMAND"\n'
        self.upload('ssh-command',force.encode(),0o755)
        sshcfg='Port '+str(self.f['remote_ssh_port'])+'\nListenAddress 0.0.0.0\nHostKey '+self.remote+'/host_key\nPidFile '+self.remote+'/sshd.pid\nAuthorizedKeysFile '+self.remote+'/authorized_keys\nPermitRootLogin yes\nPasswordAuthentication no\nPubkeyAuthentication yes\nUsePAM no\nPrintLastLog no\nStrictModes no\nSubsystem sftp internal-sftp\nForceCommand '+self.remote+'/ssh-command\n'
        self.upload('sshd_config',sshcfg.encode())
        self.command(['openssl','req','-x509','-newkey','ec','-pkeyopt','ec_paramgen_curve:P-256','-nodes','-days','7','-subj','/CN='+self.f['tls_hostname'],'-addext','subjectAltName=DNS:'+self.f['tls_hostname'],'-keyout',str(self.out/'fixture.key'),'-out',str(self.out/'fixture.pem')],'own-tls-fixture')
        self.upload('fixture/leaf.pem',(self.out/'fixture.pem').read_bytes());self.upload('fixture/leaf.key',(self.out/'fixture.key').read_bytes())
        setup='mount -n --bind '+self.remote+'/etc-xui /etc/xui\nmount -n --bind '+self.remote+'/units /etc/systemd/system\nmount -n --bind '+self.remote+'/node-state /var/lib/xui\nmount -n --bind '+self.remote+'/cores /opt/xui/cores\nmount -n --bind '+self.remote+'/bin/xnode /usr/local/bin/xnode\n'+self.env()
        setup+='ln '+self.remote+'/bin/xray '+self.remote+'/cores/xray/'+OLD+'/xray\nxnode init -node-id '+shlex.quote(self.node_id)+' -root '+self.remote+'/init -state-db '+self.remote+'/var/state.db -agent-binary '+self.remote+'/bin/xnode-agent -dry-run -json >'+self.remote+'/init.json\n'
        setup+=self.remote+'/bin/fixture '+self.remote+'/var/state.db '+self.f['run_name']+' '+self.f['tls_hostname']+' '+self.remote+'/fixture/leaf.pem '+self.remote+'/fixture/leaf.key '+self.remote+'/var/installed.pem '+self.remote+'/var/installed.key\n'
        setup+='rm -- '+self.remote+'/init/usr/local/bin/xnode-agent '+self.remote+'/bin/fixture\nsystemctl start xray.service\nsystemctl start xnode-agent.service\nnohup /usr/sbin/sshd -D -e -f '+self.remote+'/sshd_config >'+self.remote+'/sshd.log 2>&1 </dev/null & echo $! >'+self.remote+'/sshd-launch.pid\n'
        self.remote_command(setup,'start-private-production-foundation',namespace=True)
        wait_for(lambda:probe(self.node_host,self.f['remote_ssh_port']),15,'private SSH')
        marker="from http.server import BaseHTTPRequestHandler,ThreadingHTTPServer\nimport json,time\nclass Handler(BaseHTTPRequestHandler):\n def do_POST(self):\n  b=self.rfile.read(int(self.headers['Content-Length']));v=%r+b'R'*%d\n  with open(%r,'a') as f:f.write(json.dumps({'path':self.path,'bytes':len(b),'at_ns':time.time_ns()})+'\\n')\n  self.send_response(200);self.send_header('Content-Length',str(len(v)));self.end_headers();self.wfile.write(v)\n def log_message(self,*args):pass\nThreadingHTTPServer(('127.0.0.1',%d),Handler).serve_forever()\n"%(self.f['marker'].encode(),self.f['response_bytes'],self.remote+'/fixture/markers.jsonl',self.f['marker_port'])
        self.upload('fixture/marker.py',marker.encode())
        self.command_node('nohup python3 '+self.remote+'/fixture/marker.py >'+self.remote+'/fixture/marker.log 2>&1 </dev/null &','start-owned-marker')
        self.http('POST','/api/v1/nodes/'+self.node_id+'/test-ssh','normal-test-ssh')
        self.save('materialized-input.json',{'node_id':self.node_id,'client_id':self.f['client_id'],'node_host':self.node_host,'serial_lease':self.args.serial_lease,'private_systemd_bridge':True,'normal_host_service_control':False})
        self.charging('foundation-charging')
        # One tiny sampler remains in this same child. Capture actual peaks,
        # descendants and first-write charging throughout production install.
        sampler="import os,time,json\nfrom pathlib import Path\ng=Path(%r);out=Path(%r)\nwith out.open('a') as f:\n while True:\n  ids=[int(p) for p in (g/'cgroup.procs').read_text().split()]\n  rows=[]\n  for pid in ids:\n   p=Path('/proc')/str(pid)\n   try:rows.append({'pid':pid,'ppid':p.joinpath('stat').read_text().rsplit(')',1)[1].split()[1],'start':p.joinpath('stat').read_text().rsplit(')',1)[1].split()[19],'namespace':os.readlink(p/'ns/mnt'),'cgroup':p.joinpath('cgroup').read_text(),'args':p.joinpath('cmdline').read_bytes().replace(b'\\0',b' ').decode(errors='replace')})\n   except FileNotFoundError:pass\n  f.write(json.dumps({'at_ns':time.time_ns(),'current':int((g/'memory.current').read_text()),'peak':int((g/'memory.peak').read_text()),'events':(g/'memory.events').read_text(),'rows':rows})+'\\n');f.flush();time.sleep(.2)\n"%(self.cg,self.remote+'/fixture/resource-samples.jsonl')
        self.upload('fixture/resource-sampler.py',sampler.encode())
        self.command_node('nohup python3 '+self.remote+'/fixture/resource-sampler.py >'+self.remote+'/fixture/resource-sampler.log 2>&1 </dev/null &','start-owned-resource-sampler')
    def charging(self,name):
        source="import os,json\nfrom pathlib import Path\ng=Path(%r);ids=[int(p) for p in (g/'cgroup.procs').read_text().split()]\nrows=[]\nfor pid in ids:\n p=Path('/proc')/str(pid)\n try:rows.append({'pid':pid,'cgroup':p.joinpath('cgroup').read_text(),'namespace':os.readlink(p/'ns/mnt'),'rss_kib':next((x.split()[1] for x in p.joinpath('status').read_text().splitlines() if x.startswith('VmRSS:')),None)})\n except FileNotFoundError:pass\nassert all('0::/xui-core-update-2165' in r['cgroup'] for r in rows)\nprint(json.dumps({'memory':{n:(g/n).read_text() for n in ['memory.max','memory.swap.max','pids.max','memory.current','memory.peak','memory.events']},'processes':rows}))\n"%self.cg
        value=json.loads(self.remote_command(quoted_python(source),name));self.save(name+'.json',value)
        assert int(value['memory']['memory.current'])<=self.f['memory_max'];assert 'oom_kill 0' in value['memory']['memory.events']
        assert self.keeper in [r['pid'] for r in value['processes']]
        mounts=self.command_node(quoted_python("import os,json\nfrom pathlib import Path\nr=Path(%r)\nmounts=[{'path':line.split()[4],'options':line.split()[5],'type':line.split(' - ',1)[1].split()[0]} for line in Path('/proc/self/mountinfo').read_text().splitlines()]\nprivate=next(x for x in mounts if x['path']==str(r));assert private['type']=='tmpfs' and 'noexec' not in private['options']\nexpected={'/etc/xui':r/'etc-xui','/etc/systemd/system':r/'units','/var/lib/xui':r/'node-state','/opt/xui/cores':r/'cores','/usr/local/bin/xnode':r/'bin/xnode'}\nfor path,source in expected.items():assert Path(path).stat().st_ino==source.stat().st_ino and Path(path).stat().st_dev==source.stat().st_dev\nprint(json.dumps({'private_mount':private,'binds':{p:{'inode':Path(p).stat().st_ino,'device':Path(p).stat().st_dev} for p in expected},'namespace':os.readlink('/proc/self/ns/mnt')}))\n"%self.remote),name+'-mounts')
        self.save(name+'-mounts.json',json.loads(mounts))
        return value
    def runtime(self,name):
        source="import json,os,hashlib,subprocess\nfrom pathlib import Path\nr=Path(%r);pid=int((r/'service/pid').read_text());assert pid>0;p=Path('/proc')/str(pid);cfg=r/'var/active.json';exe=p/'exe';binary=os.readlink(exe);loaded=json.loads((r/'service/loaded.json').read_text());cmd=[x.decode() for x in p.joinpath('cmdline').read_bytes().split(b'\\0') if x]\nassert cmd==[binary,'run','-config',str(cfg)] and loaded[-4:]==cmd\nassert exe.stat().st_ino==Path(binary).stat().st_ino\nprint(json.dumps({'pid':pid,'start_ticks':p.joinpath('stat').read_text().rsplit(')',1)[1].split()[19],'executable':binary,'binary_sha256':hashlib.sha256(exe.read_bytes()).hexdigest(),'binary_inode':exe.stat().st_ino,'binary_device':exe.stat().st_dev,'actual_version':subprocess.check_output([binary,'version']).decode().splitlines()[0],'namespace':os.readlink(p/'ns/mnt'),'loaded':loaded,'cmdline':cmd,'config_sha256':hashlib.sha256(cfg.read_bytes()).hexdigest(),'config_inode':cfg.stat().st_ino,'effective_config':json.loads(cfg.read_text())}))\n"%self.remote
        value=json.loads(self.command_node(quoted_python(source),name));self.save(name+'.json',value);return value
    def node_db(self,name):
        source="""import sqlite3,json,base64
with sqlite3.connect('file:'+%r+'?mode=ro',uri=True) as d:
 tables={}
 for (t,) in d.execute("SELECT name FROM sqlite_schema WHERE type='table' AND name NOT LIKE 'sqlite_%%' ORDER BY name"):
  columns=[c[1] for c in d.execute('PRAGMA table_info("'+t+'")')]
  tables[t]=[dict(zip(columns,r)) for r in d.execute('SELECT * FROM "'+t+'"')]
 print(json.dumps(tables,default=lambda b:{'blob':base64.b64encode(b).decode()}))
"""%(self.remote+'/var/state.db')
        value=json.loads(self.command_node(quoted_python(source),name));self.save(name+'.json',value);return value
    def snapshot(self,name):
        raw=self.command_node('xnode snapshot --json',name);v=json.loads(raw);assert v['ok'];self.save(name+'.json',v);return v['data']
    def poll(self,name):
        accepted=self.http('POST','/api/v1/nodes/'+self.node_id+'/probe',name+'-accepted',expected=202)
        result=self.task(accepted,name+'-result');assert result['status']=='succeeded';return result
    def push(self,name,success=True):
        accepted=self.http('POST','/api/v1/nodes/'+self.node_id+'/push',name+'-accepted',value={},expected=202)
        result=self.task(accepted,name+'-terminal',seconds=120);self.save(name+'-result.json',result)
        assert (result['status']=='succeeded')==success,name+': unexpected original Task result'
        return result
    def limits(self,kind,value,name,client=None):
        path='/api/v1/'+('nodes/'+self.node_id if kind=='A' else 'clients/'+(client or self.f['client_id']))+'/traffic-policy'
        result=self.http('PATCH',path,name,value=value);assert result['saved'] and not result.get('sync_error'),name
        if kind=='A':assert result['sync']['received']['execution']=='complete'
        else:assert result['sync']['nodes'][0]['received']['execution']=='complete'
        return result
    def prepare_center(self):
        f=self.f
        self.clients=[{k:f[k] for k in ['client_id','client_name','client_uuid','hy2_auth','client_stat_identity']}]+f['restricted_clients']
        for c in self.clients:self.http('POST','/api/v1/clients','normal-client-'+c['client_id'],value={'id':c['client_id'],'name':c['client_name'],'email':c['client_id']+'@proof.test','vless_uuid':c['client_uuid'],'hy2_auth':c['hy2_auth'],'xray_user_stat_identity':c['client_stat_identity']})
        self.fixed={'kind':'fixed','first_reset_at':(dt.datetime.now(dt.timezone.utc)+dt.timedelta(days=1)).isoformat(),'interval_seconds':f['fixed_interval_seconds']}
        initial_A=self.http('PATCH','/api/v1/nodes/'+self.node_id+'/traffic-policy','initial-current-A',value={'quota_bytes':f['a_quota_bytes'],'node_usage_mode':'sum_in_out','reset_policy':self.fixed})
        assert initial_A['saved'] and initial_A['sync']['received']['saved'] and initial_A['sync']['received']['failure_phase']=='source','first A must save with no paired source yet'
        for c in self.clients:
            policy={'quota_bytes':0 if c.get('restriction')=='B0' else f['b_quota_bytes'],'enabled':True,'reset_policy':self.fixed}
            if c.get('restriction')=='expired':policy['expires_at']=(dt.datetime.now(dt.timezone.utc)+dt.timedelta(seconds=c['expiry_offset_seconds'])).isoformat()
            initial_B=self.http('PATCH','/api/v1/clients/'+c['client_id']+'/traffic-policy','initial-center-B-'+c['client_id'],value=policy)
            assert initial_B['saved'] and not initial_B.get('sync_error') and initial_B['sync']['nodes']==[],'unbound initial B must persist without claiming Node execution'
        self.draft={'core':{'core_type':'xray','target_version':OLD,'api_address':'127.0.0.1:'+str(f['api_port'])},'inbounds':[
            {'id':f['run_name']+'-vless','tag':f['run_name']+'-vless','protocol':'vless','listen':'0.0.0.0','port':f['vless_port'],'default_outbound_id':f['run_name']+'-direct','protocol_config':{'decryption':'none'},'transport':{'Kind':'raw','Raw':{}},'security':{'Kind':'none'}},
            {'id':f['run_name']+'-hy2','tag':f['run_name']+'-hy2','protocol':'hysteria2','listen':'0.0.0.0','port':f['hy2_port'],'default_outbound_id':f['run_name']+'-direct','protocol_config':{'version':2},'transport':{'Kind':'hysteria','Hysteria':{'Version':2}},'security':{'Kind':'tls','TLS':{'ServerName':f['tls_hostname'],'Certificates':[{'certificateFile':self.remote+'/var/installed.pem','keyFile':self.remote+'/var/installed.key','oneTimeLoading':True}]}}}],
            'outbounds':[{'id':f['run_name']+'-direct','tag':f['run_name']+'-direct','protocol':'freedom','freedom':{'domain_strategy':'UseIPv4','final_rules':[{'action':'allow','network':['tcp'],'ip':['127.0.0.1/32'],'port':[{'from':f['marker_port'],'to':f['marker_port']}]}]}}],
            'raw_patch':{'present':True,'value':{'log':{'loglevel':'warning'},f['run_name']+'_preserve':{'marker':f['marker'],'big':900719925474099312345,'zero':0,'flag':False,'nil':None}}}}
        self.http('PATCH','/api/v1/nodes/'+self.node_id+'/draft','initial-save',value=self.draft)
        for c in self.clients:self.http('POST','/api/v1/clients/'+c['client_id']+'/assign','normal-binding-'+c['client_id'],value={'node_id':self.node_id,'inbound_ids':[f['run_name']+'-vless',f['run_name']+'-hy2'],'enabled':True})
        self.push('first-old-target-source')
        # Obtain real raw/boot baselines before adding the declared history.
        for proto in ['vless','hy2']:self.connection(proto,'old-raw-baseline-'+proto)
        def observed():
            db=self.node_db('first-real-sample')
            row=next((r for r in db['traffic_counters'] if r['scope_type']=='node' and r['scope_id']==self.node_id),None)
            return row and row['last_raw_uplink']>=f['raw_sequence_seed'] and row['last_raw_downlink']>=f['raw_sequence_seed']
        wait_for(observed,8,'first actual nonreset Node sample reaches declared floor')
        history=f['historical_node_usage']
        code="""import sqlite3,datetime
with sqlite3.connect(%r,timeout=1) as d:
 d.execute("UPDATE traffic_counters SET uplink_total=uplink_total+?,downlink_total=downlink_total+?,cycle_usage=cycle_usage+? WHERE scope_type='node' AND scope_id=?",%r)
 for scope,id,up in %r:
  d.execute("UPDATE traffic_counters SET uplink_total=uplink_total+? WHERE scope_type=? AND scope_id=?",(up,scope,id))
  assert d.execute("SELECT changes()").fetchone()[0]==1,'actual mapped sample row missing'
"""%(self.remote+'/var/state.db',tuple(history)+ (self.node_id,),[('inbound',f['run_name']+'-vless',history[0]),('outbound',f['run_name']+'-direct',history[1])])
        self.command_node(quoted_python(code),'declared-historical-node-input')
        up,down,cu,cd=f['historical_client_usage']
        with sqlite3.connect(self.database) as db:
            db.execute('INSERT INTO client_traffic_usage VALUES(?,?,?,?,?,?) ON CONFLICT(client_id) DO UPDATE SET lifetime_uplink=lifetime_uplink+excluded.lifetime_uplink,lifetime_downlink=lifetime_downlink+excluded.lifetime_downlink,cycle_uplink=cycle_uplink+excluded.cycle_uplink,cycle_downlink=cycle_downlink+excluded.cycle_downlink',(f['client_id'],up,down,cu,cd,'2026-10-20T01:02:03Z'))
            db.execute('INSERT INTO client_contribution_history(node_id,client_id,uplink_delta,downlink_delta,source,source_updated_at,received_at) VALUES(?,?,?,?,?,?,?)',(self.node_id,f['client_id'],up,down,'persisted_node_counters','2026-10-20T01:02:03Z','2026-10-20T01:02:04Z'))
        self.save('declared-history.json',{'node':history,'mapped_source_history':{'inbound_vless_total_added':history[0],'outbound_direct_total_added':history[1]},'client':f['historical_client_usage'],'fixed':self.fixed,'runtime_increment':'declared history added after actual first sample; existing raw/boot/timestamps retained; all subsequent growth actual traffic only'})
        self.poll('old-raw-baseline-ledger');self.accounting('initial-history-and-real-raw')

    def accounting(self,name):
        node_db=self.node_db(name+'-node')
        with sqlite3.connect('file:'+str(self.database)+'?mode=ro',uri=True) as db:
            center={}
            for table in ['client_traffic_usage','client_contribution_history','client_contribution_watermarks','client_cycle_state','node_quota_policies','client_quota_policies']:
                cur=db.execute('SELECT * FROM '+table);keys=[d[0] for d in cur.description];center[table]=[dict(zip(keys,r)) for r in cur]
        value={'node':node_db,'center':center,'at':stamp()};self.save(name+'-accounting.json',value)
        if not self.boundaries:
            raw=next(r for r in node_db['traffic_counters'] if r['scope_type']=='node' and r['scope_id']==self.node_id)
            assert raw['last_raw_uplink']>=self.f['raw_sequence_seed'] and raw['last_raw_downlink']>=self.f['raw_sequence_seed'],'real nonreset raw sample below declared observation floor'
            self.save('real-raw-observation-floor.json',{'input_raw_sequence_seed':self.f['raw_sequence_seed'],'meaning':'minimum independently declared real sample value, not a raw sequence/schema or injected baseline','actual_node_row':raw,'observed_after':'fresh authenticated P0 traffic and original Agent sample'})
        if self.boundaries:
            old=self.boundaries[-1]
            for before in old['node']['traffic_counters']:
                after=next(r for r in node_db['traffic_counters'] if (r['scope_type'],r['scope_id'])==(before['scope_type'],before['scope_id']))
                for col in ['uplink_total','downlink_total','cycle_usage']:assert after[col]>=before[col],name+': counter decreased'
                if after['xray_boot_id']==before['xray_boot_id']:
                    for col in ['last_raw_uplink','last_raw_downlink']:assert after[col]>=before[col],name+': raw decreased within boot'
            for before in old['center']['client_traffic_usage']:
                after=next(r for r in center['client_traffic_usage'] if r['client_id']==before['client_id'])
                for col in ['lifetime_uplink','lifetime_downlink','cycle_uplink','cycle_downlink']:assert after[col]>=before[col],name+': ledger decreased'
            for row in old['center']['client_contribution_history']:assert row in center['client_contribution_history'],name+': history lost'
            assert center['client_cycle_state']==old['center']['client_cycle_state'],name+': automatic cycle plan/progress changed'
            old_meta={r['key']:r['value'] for r in old['node']['node_meta']}
            new_meta={r['key']:r['value'] for r in node_db['node_meta']}
            for key,val in old_meta.items():
                if 'cycle' in key:
                    before_cycle=json.loads(val);after_cycle=json.loads(new_meta[key])
                    # Receipt binding follows explicit current A changes; the
                    # fixed plan and reset progress must remain exact.
                    for field in ['plan','last_reset_at','last_committed_at','next_reset_at','execution','failure_phase']:assert after_cycle[field]==before_cycle[field],name+': Node automatic cycle state changed'
                    assert after_cycle['receipt_policy_id']==json.loads(new_meta['traffic.node_quota'])['policy_id'],name+': cycle receipt not bound to actual current A'
            for table in ['node_quota_policies','client_quota_policies']:
                for before in old['center'][table]:
                    idkey='node_id' if table.startswith('node') else 'client_id';after=next(r for r in center[table] if r[idkey]==before[idkey])
                    for key in ['reset_policy','recent_reset_policy']:assert after.get(key)==before.get(key),name+': fixed plan changed'
        self.boundaries.append(value);return value

    def browser(self,mode):
        fixture={'node_id':self.node_id,'base':self.base,'mode':mode,'core_target':NEW}
        self.save('browser-input.json',fixture)
        self.command(['node',str(REPO/'tools/verification/core-update.browser.mjs'),'--input',str(self.out/'input.json'),'--out',str(self.out),'--base',self.base,'--mode',mode,'--module',self.args.playwright,'--chrome',self.args.chrome],'browser-'+mode)
    def install_and_save(self):
        before=self.runtime('before-install-runtime');db=self.node_db('before-install-node-db');draft=self.http('GET','/api/v1/nodes/'+self.node_id+'/draft','before-install-draft')
        self.browser('install-save')
        installed_draft=json.loads((self.out/'browser-installed-before-submit-draft.json').read_text())['data']
        assert installed_draft['draft']==draft['draft'],'install changed saved Draft/applied before Submit'
        self.accounting('after-install-submit-save')
        result=json.loads((self.out/'browser-install-terminal.json').read_text());assert result['status']=='succeeded' and result['payload']['outcome']=='installed'
        p=result['payload'];assert p['binary_sha256']==NEW_HASH and p['actual_version']==NEW and p['installed'] is True
        assert self.runtime('after-install-runtime')==before,'install changed old running pair/config'
        after=self.node_db('after-install-node-db')
        for table in ['running_config','current_traffic_policy']:assert after[table]==db[table],'install changed '+table
        saved=self.http('GET','/api/v1/nodes/'+self.node_id+'/draft','after-save-draft')
        expected=copy.deepcopy(draft['draft']['document']);expected['core']['target_version']=NEW
        assert saved['draft']['document']==expected,'Save changed another saved field'
        assert saved['draft']['last_applied_revision']==draft['draft']['last_applied_revision']
        reuse=self.http('POST','/api/v1/nodes/'+self.node_id+'/core/install','reuse-install',value={'version':'v26.9.9'},expected=202)
        terminal=self.task(reuse,'reuse-install-terminal',120);assert terminal['status']=='succeeded' and terminal['payload']['outcome']=='reused' and terminal['payload']['installed'] is False
        assert self.runtime('after-reuse-runtime')==before
        self.charging('install-charging')
    def assert_pair(self,result,name,version=NEW):
        runtime=self.runtime(name+'-runtime');digest=NEW_HASH if version==NEW else OLD_HASH
        assert runtime['binary_sha256']==digest and runtime['executable']=='/opt/xui/cores/xray/'+version+'/xray'
        assert runtime['actual_version'].split()[1]==version and runtime['namespace']==self.identity['namespace']
        receipt=result['payload']['receipt'];assert receipt['ok']
        applied=receipt['data']['apply'];enforced=receipt['data']['enforcement'];revision=result['payload']['revision_id']
        assert applied['nodeId']==self.node_id and applied['revisionId']==revision and applied['runningRevisionId']==revision and applied['runtimeState']=='applied' and applied['status']=='succeeded'
        pair=enforced['Core'];assert pair['Binary']==runtime['executable'] and pair['ConfigPath']==self.remote+'/var/active.json' and enforced['Complete']
        assert enforced['NodeID']==self.node_id and enforced['RevisionID']==revision and enforced['CoreRebuilt'] and enforced['CoreBootID']
        assert enforced['CoreBootID']==str(runtime['pid'])+':'+runtime['start_ticks']
        stages={x['name']:x for x in applied['stages']}
        for stage in ['check-config','apply-config']:
            detail=stages[stage]['detail'];assert stages[stage]['status']=='succeeded' and detail['revision_id']==revision and detail['core_version']==version and detail['binary_path']==runtime['executable'] and detail['binary_sha256']==digest
        assert stages['check-config']['detail']['started']=='true' and stages['check-config']['detail']['exit_code']=='0'
        assert int(stages['apply-config']['detail']['rebuilt_pid'])==runtime['pid']
        source_path=self.remote+'/var/state.db.bundles/'+revision.encode().hex()+'.json'
        raw=self.command_node('cat '+shlex.quote(source_path),name+'-full-source');source=json.loads(raw)
        upload=self.command_node('cat '+shlex.quote('/var/lib/xui/inbox/'+revision+'.json'),name+'-uploaded-wire')
        assert raw==upload,'retained source differs from exact uploaded wire'
        manifest=source['manifest'];assert manifest['schemaVersion']=='bundle.xui/v2' and manifest['nodeId']==self.node_id and manifest['revisionId']==revision and manifest['core_type']=='xray' and manifest['core_version']==version
        assert manifest['components']==source['components'] and len(source['components'])==2
        components={c['kind']:c['json'] for c in source['components']};assert set(components)=={'core-config','traffic-policy'}
        complete=components['core-config'];policy=components['traffic-policy']
        with sqlite3.connect('file:'+str(self.database)+'?mode=ro',uri=True) as center:
            row=center.execute('SELECT node_id,frozen FROM node_revisions WHERE revision_id=?',(revision,)).fetchone()
            assert row[0]==self.node_id;frozen=json.loads(row[1])
        compiled=frozen['Compiled'];assert complete==compiled['Config'] and complete==json.loads(base64.b64decode(compiled['JSON']))
        assert compiled['NodeID']==self.node_id and compiled['CoreType']=='xray' and compiled['TargetVersion']==version
        assert policy['client_identities']==[{'client_id':r['ClientID'],'xray_user_stat_identity':r['CoreEmail']} for r in compiled['ClientIdentities']]
        assert policy['inbound_identities']==[{'object_id':r['InboundID'],'xray_tag':r['Tag']} for r in compiled['InboundBindings']]
        assert policy['outbound_identities']==[{'object_id':r['OutboundID'],'xray_tag':r['Tag']} for r in compiled['OutboundIdentities']]
        assert {r['client_id'] for r in policy['client_identities']}=={c['client_id'] for c in self.clients}
        by_tag={r['tag']:r for r in complete['inbounds']}
        for membership in policy['inbound_memberships']:
            identity=next(r for r in policy['inbound_identities'] if r['object_id']==membership['inbound_id'])
            inbound=by_tag[identity['xray_tag']];assert inbound['protocol']==membership['protocol']
            auth=inbound['settings']['clients'];assert len(auth)==len(self.clients)==len(membership['client_ids'])
            for c in self.clients:
                member=next(r for r in auth if r['email']==c['client_stat_identity'])
                assert member['id' if inbound['protocol']=='vless' else 'auth']==c['client_uuid' if inbound['protocol']=='vless' else 'hy2_auth'] and member.get('level',0)==0
        self.save(name+'-sources.json',source)
        db=self.node_db(name+'-running-record');assert db['running_config']==[{'singleton_id':1,'source_revision_id':'','requested_revision_id':revision,'running_revision_id':revision,'core_type':'xray','core_version':version,'binary_path':runtime['executable'],'config_path':pair['ConfigPath'],'runtime_state':'applied','status':'succeeded'}]
        raw_policy=db['current_traffic_policy'][0]['policy_json']
        current=json.loads(base64.b64decode(raw_policy['blob']) if isinstance(raw_policy,dict) else raw_policy)
        for key in ['client_identities','inbound_identities','outbound_identities','inbound_memberships']:assert current[key]==policy[key]
        effective=copy.deepcopy(complete);allowed={r['Scope']['ID']:r['Allowed'] for r in enforced['Recorded'] if r['Scope']['Type']=='client'}
        for inbound in effective['inbounds']:
            if inbound['protocol'] in ['vless','hysteria']:
                inbound['settings']['clients']=[r for r in inbound['settings']['clients'] if allowed[next(c['client_id'] for c in self.clients if c['client_stat_identity']==r['email'])]]
        assert runtime['effective_config']==effective,'unique cfg differs from complete source filtered by actual same receipt'
        self.snapshot(name+'-snapshot');self.accounting(name+'-boundary')
        self.save(name+'-pair.json',{'actual':runtime,'original_push_task':result['id'],'receipt_payload':result['payload'],'source_path':source_path})
    def connection(self,protocol,name,allowed=True,wrong_auth=False,client=None):
        f={**self.f,**(client or {})};config={'log':{'loglevel':'warning'},'inbounds':[{'listen':'127.0.0.1','port':f['client_port'],'protocol':'socks','settings':{'auth':'noauth','udp':False}}]}
        if protocol=='vless':out={'protocol':'vless','settings':{'vnext':[{'address':'127.0.0.1','port':f['vless_port'],'users':[{'id':str(__import__('uuid').uuid4()) if wrong_auth else f['client_uuid'],'encryption':'none'}]}]},'streamSettings':{'network':'raw','security':'none'}}
        else:out={'protocol':'hysteria','settings':{'version':2,'address':'127.0.0.1','port':f['hy2_port']},'streamSettings':{'network':'hysteria','hysteriaSettings':{'version':2,'auth':'invalid-auth' if wrong_auth else f['hy2_auth']},'security':'tls','tlsSettings':{'serverName':f['tls_hostname'],'certificates':[{'certificateFile':self.remote+'/fixture/leaf.pem','usage':'verify'}]}}}
        config['outbounds']=[out];relative='fixture/client-'+name+'.json';self.upload(relative,json.dumps(config).encode())
        pidfile=self.remote+'/fixture/client-'+name+'.pid'
        self.command_node('nohup '+self.remote+'/bin/xray run -config '+self.remote+'/'+relative+' >'+self.remote+'/fixture/client-'+name+'.log 2>&1 </dev/null & echo $! >'+pidfile,name+'-start-client')
        try:
            wait_for(lambda:self.command_node('ss -H -lnt | awk '+shlex.quote('$4 ~ /:'+str(f['client_port'])+'$/ {print "ready"}'),name+'-client-ready',check=False).strip(),10,'client SOCKS')
            command='curl --silent --show-error --max-time 5 --noproxy "" --socks5-hostname 127.0.0.1:'+str(f['client_port'])+' --data-binary '+shlex.quote('Q'*f['request_bytes'])+' http://127.0.0.1:'+str(f['marker_port'])+'/'+name
            data=self.command_node(command,name+'-marker',check=False)
            assert (data==f['marker'].encode()+b'R'*f['response_bytes'])==allowed,name+': actual marker allow/deny mismatch'
        finally:
            stop="import os,signal,select\nfrom pathlib import Path\npid=int(Path(%r).read_text());p=Path('/proc')/str(pid)\ntry:fd=os.pidfd_open(pid)\nexcept ProcessLookupError:raise SystemExit(0)\ntry:\n assert os.readlink(p/'ns/mnt')==%r and os.readlink(p/'exe')==%r and %r.encode() in p.joinpath('cmdline').read_bytes()\n signal.pidfd_send_signal(fd,signal.SIGTERM);poll=select.poll();poll.register(fd,select.POLLIN);assert poll.poll(5000),'owned client did not stop'\nfinally:os.close(fd)\n"%(pidfile,self.identity['namespace'],self.remote+'/bin/xray',(self.remote+'/'+relative))
            self.command_node(quoted_python(stop),name+'-stop-client')
            wait_for(lambda:not probe(self.node_host,f['client_port']),5,'client stopped')
        self.charging(name+'-charging')
    def restrictions(self):
        for proto in ['vless','hy2']:
            self.connection(proto,proto+'-allowed');self.connection(proto,proto+'-wrong-auth',False,True)
            for c in self.clients[1:]:self.connection(proto,proto+'-'+c['restriction']+'-independent-denied',False,client=c)
        stats=json.loads(self.command_node('/opt/xui/cores/xray/'+NEW+'/xray api statsquery --server=127.0.0.1:'+str(self.f['api_port'])+' -pattern "user>>>"','new-core-nonreset-api'))
        assert any(int(x.get('value',0))>0 for x in stats.get('stat',[]));self.save('nonreset-stats.json',stats)
        time.sleep(1.2);self.poll('actual-traffic-ledger')
        self.accounting('actual-traffic-ledger')
        self.limits('B',{'quota_bytes':0,'enabled':True},'current-B0')
        for proto in ['vless','hy2']:self.connection(proto,proto+'-B0-denied',False)
        self.assert_pair(self.push('same-new-target-B0-rebuild'),'same-new-target-B0-rebuild')
        for proto in ['vless','hy2']:self.connection(proto,proto+'-B0-rebuild-denied',False)
        self.limits('B',{'quota_bytes':self.f['b_quota_bytes'],'enabled':True,'expires_at':None},'restore-B')
        expiry=(dt.datetime.now(dt.timezone.utc)+dt.timedelta(seconds=self.f['expiry_seconds'])).isoformat()
        self.limits('B',{'expires_at':expiry},'future-expiry')
        time.sleep(self.f['expiry_seconds']+1)
        for proto in ['vless','hy2']:self.connection(proto,proto+'-local-expiry-denied',False)
        self.limits('B',{'expires_at':None},'clear-expiry')
        self.limits('A',{'quota_bytes':0,'node_usage_mode':'sum_in_out'},'current-A0')
        self.assert_pair(self.push('same-new-target-A0-rebuild'),'same-new-target-A0-rebuild')
        for proto in ['vless','hy2']:self.connection(proto,proto+'-A0-rebuild-denied',False)
        before=self.node_db('A0-before-lifecycle')
        before_runtime=self.runtime('A0-before-lifecycle-runtime');self.accounting('before-Agent-lifecycle')
        self.command_node('systemctl stop xnode-agent.service\nsystemctl stop xray.service\nsystemctl start xnode-agent.service','new-agent-lifecycle')
        # Denial is valid only after an actual new Core is online and its
        # management endpoint/loaded pair/current restrictions were rebuilt.
        def rebuilt():
            ready="import os,json\nfrom pathlib import Path\npid=int(Path(%r).read_text());p=Path('/proc')/str(pid)\nassert pid!=%d and os.readlink(p/'exe')==%r\nassert p.joinpath('cmdline').read_bytes().split(b'\\0')[:-1]==[%r,b'run',b'-config',%r]\nprint(pid)\n"%(self.remote+'/service/pid',before_runtime['pid'],'/opt/xui/cores/xray/'+NEW+'/xray',('/opt/xui/cores/xray/'+NEW+'/xray').encode(),(self.remote+'/var/active.json').encode())
            raw=self.command_node(quoted_python(ready),'lifecycle-Core-ready',check=False)
            if not raw.strip():return False
            snapshot=json.loads(self.command_node('xnode snapshot --json','lifecycle-Agent-ready',check=False))
            data=snapshot.get('data',{});live=data.get('xray',{}).get('value');online=data.get('xray_online',{}).get('value')
            # Automatic recovery intentionally is not a newly confirmed Push.
            # Require live Core and rebuilt online source, then check actual
            # persisted current A/decisions and effective users below.
            return snapshot.get('ok') and live and live['runtime']['pid']==int(raw) and online and online['core_version']==NEW and online['revision_id']
        wait_for(rebuilt,15,'Agent rebuilt a real Core')
        actual=self.runtime('A0-after-lifecycle-runtime');assert actual['pid']!=before_runtime['pid'] and actual['binary_sha256']==NEW_HASH
        self.command_node('/opt/xui/cores/xray/'+NEW+'/xray api statsquery --server=127.0.0.1:'+str(self.f['api_port']),'lifecycle-live-nonreset-api')
        observation=self.snapshot('lifecycle-current-observation')
        self.assert_rebuilt_observation(observation,actual)
        for proto in ['vless','hy2']:self.connection(proto,proto+'-lifecycle-A0-denied',False)
        after=self.node_db('A0-after-lifecycle')
        assert before['current_traffic_policy']==after['current_traffic_policy']
        assert before['running_config']==after['running_config'],'Agent inherited a different Running source'
        meta={r['key']:r['value'] for r in after['node_meta']};assert json.loads(meta['traffic.node_quota'])['node_quota_bytes']==0
        assert all(r['allowed']==0 for r in after['enforcement_states'] if r['scope_type'] in ['node','inbound','client'])
        assert all(not r['settings']['clients'] for r in actual['effective_config']['inbounds'] if r['protocol'] in ['vless','hysteria'])
        self.accounting('after-Agent-lifecycle')
        self.limits('A',{'quota_bytes':self.f['a_quota_bytes'],'node_usage_mode':'sum_in_out'},'restore-A')
        for proto in ['vless','hy2']:self.connection(proto,proto+'-restored-allowed')
    def assert_rebuilt_observation(self,data,runtime):
        confirmation=data['runtime_confirmation'];assert confirmation['error'] is None
        value=confirmation['value'];assert value['node_id']==self.node_id and value['confirmed'] is False and value['reason']=='window_invalid'
        assert all(value[key]=='' for key in ['revision_id','core_type','core_version','core_boot_id']) and value['limits'] is None,'new Agent inherited old Push confirmation'
        health=data['management_health'];assert health['error'] is None and health['value']['node_id']==self.node_id
        assert health['value']['health']['db_healthy'] and health['value']['health']['core_healthy'] and health['value']['health']['core_type']=='xray'
        running=data['running_config']['value'];online=data['xray_online']['value']
        assert running['binaryPath']==runtime['executable'] and running['configPath']==self.remote+'/var/active.json' and running['coreVersion']==NEW
        assert online['revision_id']==running['runningRevisionId'] and online['core_version']==NEW and data['xray']['value']['runtime']['pid']==runtime['pid']
    def failures(self):
        # Config checker is real new Core; a wrong log-level JSON type reaches the
        # checker without compiler ownership changes. Stop count stays fixed.
        draft=self.http('GET','/api/v1/nodes/'+self.node_id+'/draft','failure-basis-draft')['draft']['document']
        bad=copy.deepcopy(draft['raw_patch']);bad['value']['log']={'loglevel':{'invalid':self.f['run_name']}}
        before=self.runtime('before-check-failure')
        self.accounting('before-check-failure')
        calls_before=self.service_calls('before-check-failure-calls')
        running=self.node_db('before-check-failure-record')['running_config'][0]
        source_path=self.remote+'/var/state.db.bundles/'+running['running_revision_id'].encode().hex()+'.json'
        source_before=self.command_node('cat '+shlex.quote(source_path),'before-check-failure-source')
        self.http('PATCH','/api/v1/nodes/'+self.node_id+'/draft','save-bad-check',value={'raw_patch':bad})
        result=self.push('actual-check-failure',False);assert self.runtime('after-check-failure')==before
        assert self.command_node('cat '+shlex.quote(source_path),'after-check-failure-source')==source_before,'check failure changed retained Running source'
        calls=self.service_calls('after-check-failure-calls')[len(calls_before):]
        terminal_at=next(r['at'] for r in reversed(self.executions) if r['name']=='actual-check-failure-terminal')
        window=[r for r in calls if timestamp_ns(result['created_at'])<=r['at_ns']<=timestamp_ns(terminal_at)]
        self.save('check-failure-exact-window.json',{'task_id':result['id'],'accepted_at':result['created_at'],'terminal_updated_at':result['updated_at'],'terminal_observed_at':terminal_at,'task_window_calls':window,'outside_task_window_calls':[r for r in calls if r not in window],'runtime_before_after_exact':True,'retained_source_sha256':hashlib.sha256(source_before).hexdigest(),'receipt':result['payload']['receipt']})
        assert not any(r['command'] in ['stop','start'] for r in window),'check failure mutated runtime within its Task window'
        stages=result['payload']['receipt']['data']['apply']['stages'];check=next(r for r in stages if r['name']=='check-config')
        assert check['status']=='failed' and check['detail']['started']=='true' and check['detail']['exit_code']!='0' and check['detail']['binary_sha256']==NEW_HASH
        assert not any(r['name']=='apply-config' for r in stages),'failed checker entered apply-config'
        self.accounting('after-check-failure')
        self.http('PATCH','/api/v1/nodes/'+self.node_id+'/draft','restore-saved-raw',value={'raw_patch':draft['raw_patch']})
        self.push('restore-valid-target')
        # Return explicitly to the old saved target to make one genuine
        # crossbinary candidate failure and oldpair recovery.
        old=copy.deepcopy(draft['core']);old['target_version']=OLD
        self.http('PATCH','/api/v1/nodes/'+self.node_id+'/draft','save-old-for-recovery',value={'core':old});old_result=self.push('old-before-recovery');self.assert_pair(old_result,'old-before-recovery',OLD)
        old_revision=old_result['payload']['revision_id'];source_path=self.remote+'/var/state.db.bundles/'+old_revision.encode().hex()+'.json';old_source=self.command_node('cat '+shlex.quote(source_path),'old-recovery-source-before')
        self.limits('B',{'quota_bytes':0},'recovery-current-B0')
        new=copy.deepcopy(old);new['target_version']=NEW
        self.http('PATCH','/api/v1/nodes/'+self.node_id+'/draft','save-new-failing-candidate',value={'core':new})
        self.accounting('before-old-pair-recovery');calls_before=self.service_calls('before-old-pair-recovery-calls');started=stamp()
        self.command_node('touch '+self.remote+'/service/fail-next-core-start','one-shot-private-start-fault')
        result=self.push('one-old-pair-recovery',False)
        # A subsequent owner tick can independently rebuild the old source.
        # Observe its real live pair; never replay the failed Task or mistake
        # its transient zero PID for the enclosing recovery receipt.
        attempt=0
        def recovered_pair():
            nonlocal attempt
            attempt+=1
            try:runtime=self.runtime('actual-recovered-old-pair-observation-'+str(attempt))
            except RuntimeError:return False
            assert runtime['binary_sha256']==OLD_HASH and runtime['executable']=='/opt/xui/cores/xray/'+OLD+'/xray'
            observation=self.snapshot('recovered-old-management-'+str(attempt))
            health=observation['management_health'];live=observation['xray']['value']
            return runtime if health['error'] is None and health['value']['health']['db_healthy'] and health['value']['health']['core_healthy'] and live and live['runtime']['pid']==runtime['pid'] else False
        runtime=wait_for(recovered_pair,15,'actual healthy recovered old pair');self.save('actual-recovered-old-pair.json',runtime)
        receipt=result['payload']['receipt'];assert not receipt['ok'] and receipt['error']['code']=='node.deploy_apply_failed'
        data=receipt['data'];assert data['apply']['runtimeState']=='restored' and data['apply']['runningRevisionId']==old_revision and old_revision!=result['payload']['revision_id'] and data['failure_phase']=='install'
        recovery=data['recovery'];assert recovery['Restored'] and recovery['RevisionID']==old_revision and recovery['CoreVersion']==OLD and recovery['Core']=={'Binary':runtime['executable'],'ConfigPath':self.remote+'/var/active.json'} and recovery['Enforcement']['Complete']
        all_calls=self.service_calls('after-old-pair-recovery-calls')[len(calls_before):]
        calls=[r for r in all_calls if timestamp_ns(result['created_at'])<=r['at_ns']<=timestamp_ns(result['updated_at'])]
        self.save('recovery-task-calls.json',{'task_id':result['id'],'accepted_at':result['created_at'],'terminal_updated_at':result['updated_at'],'task_window_calls':calls,'outside_task_window_calls':[r for r in all_calls if r not in calls]})
        starts=[r for r in calls if r['command']=='start'];stops=[r for r in calls if r['command']=='stop']
        assert len(starts)==2 and len(stops)==2 and starts[0]['loaded'][-4]==('/opt/xui/cores/xray/'+NEW+'/xray') and starts[1]['loaded'][-4]==runtime['executable'],'not exactly one candidate Start and one original Restore'
        assert self.command_node('cat '+shlex.quote(source_path),'old-recovery-source-after')==old_source
        self.assert_recovered_effective(runtime,json.loads(old_source),recovery['Enforcement'])
        db=self.node_db('old-pair-recovery-record');assert db['running_config']==[{'singleton_id':1,'source_revision_id':'','requested_revision_id':result['payload']['revision_id'],'running_revision_id':old_revision,'core_type':'xray','core_version':OLD,'binary_path':runtime['executable'],'config_path':self.remote+'/var/active.json','runtime_state':'restored','status':'failed'}]
        self.accounting('after-old-pair-recovery');self.save('recovery-exact-window.json',{'started_at':started,'finished_at':stamp(),'calls':calls,'requested_revision':result['payload']['revision_id'],'restored_revision':old_revision,'original_failure':receipt['error'],'source_sha256':hashlib.sha256(old_source).hexdigest(),'enforcement':recovery['Enforcement']})
        meta={r['key']:r['value'] for r in db['node_meta']}
        received_B=json.loads(meta['traffic.eligibility.'+self.f['client_id'].encode().hex()]);assert not received_B['eligible'] and received_B['reason']=='quota_exhausted'
        recorded=recovery['Enforcement']['Recorded'];assert next(r for r in recorded if r['Scope']=={'Type':'node','ID':self.node_id})['Allowed']
        assert not next(r for r in recorded if r['Scope']=={'Type':'client','ID':self.f['client_id']})['Allowed']
        expired=next(c for c in self.clients if c.get('restriction')=='expired');assert not next(r for r in recorded if r['Scope']=={'Type':'client','ID':expired['client_id']})['Allowed']
        for proto in ['vless','hy2']:self.connection(proto,proto+'-recovery-B0-denied',False)
        self.limits('B',{'quota_bytes':self.f['b_quota_bytes']},'clear-recovery-B0');self.push('new-after-recovery')
        self.assert_pair(self.task_from_last('new-after-recovery'),'new-after-recovery')
    def assert_recovered_effective(self,runtime,source,enforced):
        assert source['manifest']['components']==source['components'] and source['manifest']['core_version']==OLD
        components={r['kind']:r['json'] for r in source['components']};assert set(components)=={'core-config','traffic-policy'}
        effective=copy.deepcopy(components['core-config'])
        identities={r['xray_user_stat_identity']:r['client_id'] for r in components['traffic-policy']['client_identities']}
        allowed={r['Scope']['ID']:r['Allowed'] for r in enforced['Recorded'] if r['Scope']['Type']=='client'}
        for inbound in effective['inbounds']:
            if inbound['protocol'] in ['vless','hysteria']:inbound['settings']['clients']=[r for r in inbound['settings']['clients'] if allowed[identities[r['email']]]]
        assert runtime['effective_config']==effective,'restored unique cfg differs from complete old source and recovery-time restrictions'
        assert enforced['Core']=={'Binary':runtime['executable'],'ConfigPath':self.remote+'/var/active.json'} and enforced['RevisionID']==source['manifest']['revisionId'] and enforced['Complete']
    def task_from_last(self,name):return json.loads((self.out/(name+'-result.json')).read_text())
    def service_calls(self,name):
        raw=self.command_node('cat '+shlex.quote(self.remote+'/service/calls.jsonl'),name);return [json.loads(line) for line in raw.splitlines()]
    def reopen(self):
        self.stop_controller(self.controller,'controller-stop-before-reopen');self.controller=None
        self.controller=self.start_controller('same-DB-key-new-controller')
        self.browser('readback');self.poll('reopen-original-probe');self.snapshot('reopen-node-observation')
        self.save('reopen-boundary.json',{'same_database':str(self.database),'same_key_path':str(self.key),'new_controller_pid':self.controller.pid,'browser_fresh':True})
    def cleanup(self):
        if self.controller:self.stop_controller(self.controller,'final-controller-drain-before-archive');self.controller=None
        if self.identity:
            # Drain first and safely retain original unique dynamic bytes before
            # ending the only namespace holding those volatile pages.
            self.remote_command(quoted_python(relay.drain_namespace(self.identity)),'drain-owned-namespace')
            excludes=['bin/xnode','bin/xnode-agent','bin/xray','cores/xray/'+OLD+'/xray','cores/xray/'+NEW+'/xray','init/usr/local/bin/xnode-agent']
            manifest_source=relay.original_manifest(self.remote).replace(repr(relay.REPRODUCIBLE_BINARIES),repr(excludes))
            manifest=json.loads(self.remote_command(manifest_source and quoted_python(manifest_source),'original-manifest',namespace=True))
            archive=self.remote_command('tar '+ ' '.join('--exclude='+shlex.quote('./'+p) for p in excludes)+' -C '+shlex.quote(self.remote)+' -czf - .','retain-private-originals',namespace=True)
            path=self.out/'private-originals.tar.gz';path.write_bytes(archive);path.chmod(0o600)
            with tarfile.open(path,'r:gz') as retained:
                for member in retained:
                    key=member.name.removeprefix('./')
                    if member.isfile():assert member.mode==manifest[key]['mode'],'archive original mode changed'
            relay.verify_originals(path,manifest,self.out/'retained-originals');self.save('retained-manifest.json',manifest)
            sample_path=self.out/'retained-originals/fixture/resource-samples.jsonl'
            if sample_path.exists():
                samples=[json.loads(x) for x in sample_path.read_text().splitlines()]
                assert samples and all(s['peak']<=self.f['memory_max'] and 'oom_kill 0' in s['events'] and 'oom 0' in s['events'] for s in samples)
                assert all('0::/xui-core-update-2165' in r['cgroup'] for s in samples for r in s['rows'])
                self.save('actual-resource-peaks.json',{'peak':max(s['peak'] for s in samples),'samples':len(samples),'all_descendants_in_child':True})
            else:
                assert (self.out/'failure.json').exists(),'completed proof requires resource sampler'
                memory=self.charging('failed-setup-before-sampler-charging')
                self.save('actual-resource-peaks.json',{'peak':int(memory['memory']['memory.peak']),'events':memory['memory']['memory.events'],'sampler_not_started':True,'completed':False})
            self.remote_command(quoted_python(relay.release_keeper(self.identity)),'release-own-holder')
            self.namespace_channel.close();self.identity=None
            self.remote_command(quoted_python("from pathlib import Path\ng=Path(%r);r=Path(%r)\nassert not (g/'cgroup.procs').read_text().strip()\ng.rmdir();r.rmdir()\n"%(self.cg,self.remote)),'release-empty-new-child-root')
            self.remote_command('test ! -e '+shlex.quote(self.cg)+'\ntest ! -e '+shlex.quote(self.remote),'verify-exact-resources-absent')
            after=self.normal('normal-after')
            for key in ['services','canonical_targets','config_sha256','dns_config_sha256','protected_listeners']:assert after[key]==self.before[key],'normal resource changed: '+key
            ports=[self.f[k] for k in ['remote_ssh_port','api_port','vless_port','hy2_port','marker_port','client_port']]
            for protocol in ['tcp_ports','udp_ports']:
                for line in after[protocol].splitlines():assert not any(line.split()[3].endswith(':'+str(p)) for p in ports),'task port remains after release'
            self.save('resource-ledger.json',{'owner':self.f['owner'],'root':self.remote,'control_group':self.cg,'namespace':self.keeper,'released':True,'normal_preserved':True,'original_archive':str(path),'no_active_remote_execution':True})
        elif self.created:
            # Before holder identity there are no uploaded originals. Release
            # only an actually empty own child/root; active or mounted state
            # remains owned and is reported for PM control.
            empty="from pathlib import Path\ng=Path(%r);r=Path(%r)\nassert not (g/'cgroup.procs').read_text().strip(),'unidentified task descendants remain'\nassert not any(x.split()[4]==str(r) for x in Path('/proc/self/mountinfo').read_text().splitlines())\nassert not list(r.iterdir()),'unexpected pre-holder bytes require retention'\ng.rmdir();r.rmdir()\n"%(self.cg,self.remote)
            self.remote_command(quoted_python(empty),'release-empty-pre-holder-resources')
            after=self.normal('normal-after-pre-holder')
            for key in ['services','canonical_targets','config_sha256','dns_config_sha256','protected_listeners']:assert after[key]==self.before[key]
            self.save('resource-ledger.json',{'owner':self.f['owner'],'root':self.remote,'control_group':self.cg,'released':True,'normal_preserved':True,'no_active_remote_execution':True,'pre_holder_failure':True})
        if self.controller:self.stop_controller(self.controller,'final-controller-drain');self.controller=None
        for name,p,out,err in self.processes:
            if p.poll() is None:p.terminate();p.wait(timeout=15)
            out.close();err.close()
        if self.admin:self.admin.close()
    def run(self):
        self.budget();self.connect()
        if self.args.mode=='preflight':self.preflight();self.admin.close();return
        self.key.write_bytes(base64.b64encode(os.urandom(32)));self.key.chmod(0o600)
        self.controller=self.start_controller('fresh-controller')
        self.prepare();self.prepare_center();self.install_and_save()
        result=self.push('explicit-new-target-Push');self.assert_pair(result,'explicit-new-target-Push')
        self.restrictions();self.failures();self.reopen()
        self.save('actual-result.json',{'completed':False,'proof_completed':True,'cleanup':'pending','proof':'actual production HTTP/Task/SSH/CLI/UDS/Agent/Core, private service bridge, no host systemd claim'})

def main():
    os.umask(0o077)
    parser=argparse.ArgumentParser(description=__doc__)
    parser.add_argument('mode',choices=['budget','preflight','run']);parser.add_argument('--input',required=True);parser.add_argument('--out',required=True)
    for name in ['binary','xnode','agent','old-core','new-core','node-profile','playwright','chrome','fixture']:parser.add_argument('--'+name,required=name in ['xnode','agent','old-core','new-core'])
    parser.add_argument('--serial-lease',help='exact PM-issued serial lease receipt identifier')
    args=parser.parse_args();proof=Proof(args)
    if args.mode=='budget':proof.budget();return
    if args.mode=='run':
        source=proof.out/'certificate-fixture.go';source.write_text(node.FIXTURE_SOURCE);args.fixture=str(proof.out/'certificate-fixture')
        proof.command(['go','build','-mod=readonly','-o',args.fixture,str(source)],'build-original-certificate-fixture')
    try:proof.run()
    except BaseException as error:
        proof.save('failure.json',{'type':type(error).__name__,'message':str(error),'traceback':traceback.format_exc(),'completed':False})
        raise
    finally:
        # Collection failure intentionally keeps the private namespace alive
        # and reports ownership; never discard untransferred original bytes.
        if args.mode=='run':
            try:proof.cleanup()
            except BaseException as error:
                proof.save('cleanup-failure.json',{'type':type(error).__name__,'message':str(error),'traceback':traceback.format_exc(),'namespace_identity':proof.identity,'created':proof.created,'completed':False})
                raise
    if args.mode=='run':
        ledger=json.loads((proof.out/'resource-ledger.json').read_text())
        assert ledger['released'] and ledger['normal_preserved'] and ledger['no_active_remote_execution']
        proof.save('actual-result.json',{'completed':True,'proof_completed':True,'resources_released':True,'proof':'actual production HTTP/Task/SSH/CLI/UDS/Agent/Core, private service bridge, no host systemd claim'})
if __name__=='__main__':main()
