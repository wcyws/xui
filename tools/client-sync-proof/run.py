#!/usr/bin/env python3
"""Normal Client B synchronization readback; all remote writes require a PM lease.

Reuse original preparation/normal Controller, the complete typed DB snapshot,
and the published namespace identity, real-Core bridge and retention helpers.
No old task runner or old input is executed.
"""
import argparse, inspect, base64, datetime as dt, hashlib, importlib.util, json, os, pathlib
import shlex, socket, sqlite3, subprocess, sys, tarfile, threading, time, traceback
os.umask(0o077)
sys.dont_write_bytecode=True
REPO=pathlib.Path(__file__).resolve().parents[2]
def module(name,path):
    spec=importlib.util.spec_from_file_location(name,path);m=importlib.util.module_from_spec(spec);spec.loader.exec_module(m);return m
core=module('sync_charged_helpers',REPO/'tools/verification/core-update.py')
original=core.original;relay=core.relay
quote=core.quoted_python;wait_for=original.wait_for

class Proof(original.Proof):
    def __init__(self,a):
        self.args=a;self.f=json.loads(pathlib.Path(a.input).read_text());self.out=pathlib.Path(a.root).resolve()
        assert self.out.is_relative_to(REPO/'.local'),'run root must stay in assigned .local'
        self.out.mkdir(parents=True,exist_ok=False,mode=0o700)
        self.remote=self.f['remote_root'];self.cg=self.f['control_group']
        assert self.remote=='/run/xui-client-sync-2168' and self.cg=='/sys/fs/cgroup/xui-client-sync-2168'
        assert self.f['memory_max']<=452984832 and self.f['tmpfs_bytes']<=234881024 and self.f['pids_max']==96 and self.f['swap_max']==0
        assert self.f['fresh_mem_available_min']>=self.f['memory_max']+134217728
        self.bins=pathlib.Path(a.binaries).resolve();self.binary=self.bins/'xpanel-normal';self.database=self.out/'controller.db';self.key=self.out/'secret.key'
        self.base='http://127.0.0.1:'+str(self.f['controller_port']);self.f['http_port']=self.f['controller_port']
        self.executions=[];self.record_lock=threading.Lock();self.processes=[];self.admin=None;self.identity=None;self.keeper=None;self.controller=None;self.created=False;self.names={}
        self.save('input.json',self.f);self.save('input-seal.json',{'path':str(pathlib.Path(a.input).resolve()),'sha256':core.sha(a.input)})
        self.save('source-hashes.json',{str(p.relative_to(REPO)):core.sha(p) for p in [pathlib.Path(__file__),REPO/'tools/client-sync-proof/browser.mjs',REPO/'tools/client-b-cycle-proof/run.py',REPO/'tools/node-a-cycle-proof/main.go',REPO/'tools/node-a-cycle-proof/node_runtime.go',REPO/'tools/client-observation-proof/db.py',REPO/'tools/client-observation-proof/observe.py',REPO/'tools/verification/core-update.py',REPO/'tools/relay-proof/proof.py',REPO/'tools/verification/controller-recovery.py']})
        self.save('oracle.json',{'from_input_sha256':core.sha(a.input),'client_id':self.f['client_id'],'qualification':{'eligible':True,'reason':'','expires_at':self.f['expires_at']},'target_ids':[self.f['node_id'],self.f['offline_node_id']],'safe_online_result':{'saved':True,'applicability':'applicable','execution':'complete'},'offline_result':{'received':None,'transport_error':'eligibility.transport_failed'},'changed_expiry':self.f['changed_expires_at'],'historical_receipt_does_not_confirm_current_execution':True})
    connect=core.Proof.connect
    def unique(self,name):
        self.names[name]=self.names.get(name,0)+1
        return name+'-%03d'%self.names[name]
    def http(self,method,path,name,**kwargs):
        return original.Proof.http(self,method,path,self.unique(name),**kwargs)
    def command(self,argv,name,env=None,background=False):
        return original.Proof.command(self,argv,self.unique(name),env={**(env or {}),'XUI_OBSERVATION_PROOF_TRACE':str(self.out/'runtime-trace.jsonl')},background=background)

    def env(self):
        return 'export PATH='+shlex.quote(self.remote+'/bin:/usr/local/sbin:/usr/local/bin:/usr/sbin:/usr/bin:/sbin:/bin')+'\nexport XUI_PUSH_SERVICE_ROOT='+shlex.quote(self.remote+'/service')+'\nexport XUI_PUSH_API='+shlex.quote(self.f['api_address'])+'\nexport TMPDIR='+shlex.quote(self.remote+'/tmp')+'\n'
    def enter(self,command):
        return quote(relay.namespace_check(self.identity)+"\ng=Path(%r);g.joinpath('cgroup.procs').write_text(str(os.getpid()))\nassert Path('/proc/self/cgroup').read_text().strip()=='0::/xui-client-sync-2168'\nassert int(g.joinpath('memory.current').read_text())>0\nos.execvp('nsenter',['nsenter','-t',%r,'-m','--','/bin/sh','-ec',%r])\n"%(self.cg,str(self.keeper),command))
    def remote_command(self,command,name,namespace=False,check=True):
        return original.Proof.remote_command(self,self.enter(command) if namespace else command,self.unique(name),check=check)
    def upload(self,relative,data,mode=0o600):
        writer="import sys,hashlib\nfrom pathlib import Path\np=Path(%r);p.parent.mkdir(parents=True,exist_ok=True)\nh=hashlib.sha256();n=0\nwith p.open('xb') as f:\n for b in iter(lambda:sys.stdin.buffer.read(1048576),b''):f.write(b);h.update(b);n+=len(b)\np.chmod(%d)\nprint(n,h.hexdigest())\n"%(self.remote+'/'+relative,mode)
        command=self.enter('exec '+quote(writer));incoming,out,err=self.admin.exec_command(command,timeout=60)
        incoming.write(data);incoming.channel.shutdown_write();raw,error=out.read(),err.read();code=out.channel.recv_exit_status()
        name='upload-'+relative.replace('/','-');(self.out/(name+'.stdout')).write_bytes(raw);(self.out/(name+'.stderr')).write_bytes(error)
        self.record({'name':name,'command':command,'bytes':len(data),'sha256':hashlib.sha256(data).hexdigest(),'exit':code})
        assert code==0 and raw.decode().strip()==str(len(data))+' '+hashlib.sha256(data).hexdigest()
    def command_node(self,cmd,name,check=True):return self.remote_command(self.env()+cmd,name,namespace=True,check=check)
    def normal(self,name):
        value=core.Proof.normal(self,name)
        extra="""import json,hashlib,os,stat
from pathlib import Path
pid=int(%r['services']['xray.service']['MainPID']);p=Path('/proc')/str(pid)
cmd=[x.decode() for x in p.joinpath('cmdline').read_bytes().split(bytes([0])) if x]
key=next(k for k in ['-config','--config','-c'] if k in cmd)
config=Path(cmd[cmd.index(key)+1]);s=config.stat()
print(json.dumps({'cmdline':cmd,'config':str(config),'mode':stat.S_IMODE(s.st_mode),'uid':s.st_uid,'bytes':s.st_size,'sha256':hashlib.sha256(config.read_bytes()).hexdigest()}))
"""%value
        value['actual_normal_core']=json.loads(self.remote_command(quote(extra),name+'-actual-core-config'))
        actual=value['actual_normal_core'];assert actual['config']=='/etc/xui/core/config.json' and actual['mode']==0o600 and actual['uid']==0 and actual['bytes']==5323 and actual['sha256']=='f94024ae17b4aa44ce5c19cb8b84e0a097cdf3d99266094d11c6e6ab71273cc8'
        self.save(name+'.json',value);return value
    def budget(self):
        assets={n:(self.bins/n).stat().st_size for n in ['driver','xnode','xnode-agent']};assets['xray']=pathlib.Path(self.args.core).stat().st_size
        assert core.sha(self.args.core)==core.OLD_HASH
        dynamic=16*1024*1024;processes=160*1024*1024
        # InitNode copies the Agent once; that copy and driver are removed
        # before normal Agent/Core/private SSH are started.
        setup=sum(assets.values())+assets['xnode-agent']+dynamic
        running=assets['xnode']+assets['xnode-agent']+assets['xray']+dynamic
        planned=max(setup,running)+processes
        result={'assets':assets,'setup_peak_file_bytes':setup,'running_file_bytes':running,'dynamic_reserve_bytes':dynamic,'process_budget_bytes':processes,'planned_memory_bytes':planned,'tmpfs_bytes':self.f['tmpfs_bytes'],'memory_max':self.f['memory_max'],'process_budget_is_estimate':True,'all_direct_writers':'move to child, assert actual membership and charged memory, then nsenter before first runtime write; private sshd and its descendants inherit child'}
        assert setup<=self.f['tmpfs_bytes'] and planned<=self.f['memory_max'];self.save('budget.json',result)
        self.save('binary-hashes.json',{n:core.sha(self.bins/n) for n in ['driver','xnode','xnode-agent','xpanel-normal','xpanel-observed'] }|{'core':core.sha(self.args.core)})
        self.save('setup-cleanup-source.json',{name:inspect.getsource(getattr(type(self),name)) for name in ['setup','cleanup','upload','enter','charging','normal']})
        return result
    def preflight(self):
        self.before=self.normal('normal-before')
        assert self.before['mem_available']>=self.f['fresh_mem_available_min']
        ports=[self.f[k] for k in ['ssh_port','inbound_port','traffic_port','offline_ssh_port']]+[int(self.f['api_address'].split(':')[-1])]
        for protocol in ['tcp_ports','udp_ports']:
            for line in self.before[protocol].splitlines():assert not any(line.split()[3].endswith(':'+str(p)) for p in ports),'candidate port occupied'
        controllers=self.remote_command('test ! -e '+self.remote+'\ntest ! -e '+self.cg+'\ncat /sys/fs/cgroup/cgroup.controllers','fresh-resource-preflight')
        assert all(c in controllers.decode().split() for c in ['memory','pids'])
    def setup(self):
        assert self.args.serial_lease,'PM serial lease required'
        self.preflight();self.budget()
        setup="from pathlib import Path\nr=Path(%r);g=Path(%r)\nassert not r.exists() and not g.exists()\ng.mkdir()\nfor key,value in [('memory.max',%d),('memory.swap.max',0),('pids.max',96)]:\n (g/key).write_text(str(value));assert (g/key).read_text().strip()==str(value)\nr.mkdir(mode=0o700)\n"%(self.remote,self.cg,self.f['memory_max'])
        self.save('initial-setup-source.json',{'source':setup});self.remote_command(quote(setup),'new-owned-child-limits');self.created=True
        body="import os,subprocess,json\nfrom pathlib import Path\nsubprocess.run(['mount','-n','-t','tmpfs','-o','size=%d,mode=0700,exec','tmpfs',%r],check=True)\np=Path('/proc')/str(os.getpid());print(json.dumps({'pid':os.getpid(),'start':p.joinpath('stat').read_text().rsplit(')',1)[1].split()[19],'namespace':os.readlink(p/'ns/mnt')}),flush=True)\nos.execvp('sleep',['sleep','infinity'])\n"%(self.f['tmpfs_bytes'],self.remote)
        holder="import os\nfrom pathlib import Path\ng=Path(%r);(g/'cgroup.procs').write_text(str(os.getpid()))\nassert Path('/proc/self/cgroup').read_text().strip()=='0::/xui-client-sync-2168' and int((g/'memory.current').read_text())>0\nos.execvp('unshare',['unshare','--mount','--propagation','private','/usr/bin/python3','-c',%r])\n"%(self.cg,body)
        self.save('holder-source.json',{'source':holder});_,out,err=self.admin.exec_command('exec nohup '+quote(holder),timeout=30)
        line=out.readline();assert line,'holder did not publish identity';self.identity=json.loads(line);self.keeper=self.identity['pid'];self.namespace_channel=out.channel;self.namespace_error=err;self.save('namespace-identity.json',self.identity)
        self.remote_command('mkdir -p '+' '.join(self.remote+'/'+p for p in ['bin','var','tmp','etc-xui/agent','units','service','node-state/inbox']),'private-directories',namespace=True)
        for name,path in [('driver',self.bins/'driver'),('xnode',self.bins/'xnode'),('xnode-agent',self.bins/'xnode-agent'),('xray',pathlib.Path(self.args.core))]:self.upload('bin/'+name,path.read_bytes(),0o755)
        helper={'node_id':self.f['node_id'],'clients':[{'id':self.f['client_id'],'uuid':self.f['uuid'],'enabled':True,'expires_at':self.f['expires_at']}],'b_quota_bytes':self.f['quota_bytes'],'inbound_port':self.f['inbound_port'],'api_address':self.f['api_address'],'ssh_port':self.f['ssh_port'],'remote_root':self.remote,'traffic_target':'127.0.0.1'}
        self.helper=helper;self.save('helper-input.json',helper);self.upload('input.json',json.dumps(helper).encode())
        self.command_node(self.remote+'/bin/driver init-node '+self.remote+'\nrm -- '+self.remote+'/init/usr/local/bin/xnode-agent '+self.remote+'/bin/driver','original-preparation-init')
        config={'traffic_interval':'1s','state_db_path':self.remote+'/var/state.db','ipc_socket_path':self.remote+'/agent.sock','core':{'type':'xray','api_address':self.f['api_address']}}
        self.upload('etc-xui/agent/config.json',json.dumps(config).encode())
        initial={'log':{'loglevel':'warning'},'api':{'tag':'api','services':['HandlerService','StatsService']},'stats':{},'inbounds':[{'tag':'api-in','listen':'127.0.0.1','port':int(self.f['api_address'].split(':')[-1]),'protocol':'dokodemo-door','settings':{'address':'127.0.0.1'}}],'outbounds':[{'tag':'prepared-direct','protocol':'freedom'}],'routing':{'rules':[{'type':'field','inboundTag':['api-in'],'outboundTag':'api'}]}}
        self.upload('var/active.json',json.dumps(initial).encode())
        argv=['/usr/bin/env','-u','xray.location.confdir','-u','XRAY_LOCATION_CONFDIR','--',self.remote+'/bin/xray','run','-config',self.remote+'/var/active.json']
        self.upload('service/loaded.json',json.dumps(argv).encode());self.upload('units/xray.service',('[Service]\nType=simple\nExecStart='+shlex.join(argv)+'\n').encode());self.upload('units/xnode-agent.service',('[Service]\nType=simple\nExecStart='+self.remote+'/bin/xnode-agent\n').encode())
        bridge=relay.bridge(self.remote,self.identity).replace("assert mounts.get(str(root.parent))=='tmpfs'","assert mounts.get(str(root))=='tmpfs'")
        for name in ['systemctl','busctl']:self.upload('bin/'+name,bridge.encode(),0o755)
        force='#!/usr/bin/python3\nimport os,json,time\nfrom pathlib import Path\nassert Path("/proc/self/cgroup").read_text().strip()=="0::/xui-client-sync-2168"\nos.environ["PATH"]='+repr(self.remote+'/bin:/usr/local/sbin:/usr/local/bin:/usr/sbin:/usr/bin:/sbin:/bin')+'\nos.environ["XUI_PUSH_SERVICE_ROOT"]='+repr(self.remote+'/service')+'\nos.environ["XUI_PUSH_API"]='+repr(self.f['api_address'])+'\ncommand=os.environ["SSH_ORIGINAL_COMMAND"]\nwith open('+repr(self.remote+'/ssh-commands.jsonl')+',"a") as f:f.write(json.dumps({"at_ns":time.time_ns(),"pid":os.getpid(),"command":command,"cgroup":Path("/proc/self/cgroup").read_text()})+"\\n")\nif command=="internal-sftp":os.execv("/usr/lib/openssh/sftp-server",["sftp-server"])\nos.execv("/bin/sh",["sh","-c",command])\n'
        self.upload('ssh-command',force.encode(),0o755)
        sshcfg='Port '+str(self.f['ssh_port'])+'\nListenAddress 0.0.0.0\nHostKey '+self.remote+'/host_key\nPidFile '+self.remote+'/sshd.pid\nPermitRootLogin yes\nPasswordAuthentication yes\nPubkeyAuthentication no\nUsePAM no\nPrintLastLog no\nSubsystem sftp internal-sftp\nForceCommand '+self.remote+'/ssh-command\n'
        self.upload('sshd_config',sshcfg.encode())
        setup='mount -n --bind '+self.remote+'/etc-xui /etc/xui\nmount -n --bind '+self.remote+'/units /etc/systemd/system\nmount -n --bind '+self.remote+'/node-state /var/lib/xui\nmount -n --bind '+self.remote+'/bin/xnode /usr/local/bin/xnode\n'+self.env()
        setup+="ssh-keygen -q -t ed25519 -N '' -f "+self.remote+'/host_key\nsystemctl start xray.service\nsystemctl start xnode-agent.service\nnohup /usr/sbin/sshd -D -e -f '+self.remote+'/sshd_config >'+self.remote+'/sshd.log 2>&1 </dev/null &\n'
        traffic="from http.server import BaseHTTPRequestHandler,HTTPServer\nclass Handler(BaseHTTPRequestHandler):\n def do_GET(self):\n  body=b'T'*4096;self.send_response(200);self.send_header('Content-Length',str(len(body)));self.end_headers();self.wfile.write(body)\nHTTPServer(('127.0.0.1',%d),Handler).serve_forever()\n"%self.f['traffic_port']
        setup+='nohup '+quote(traffic)+' >'+self.remote+'/traffic.log 2>&1 </dev/null &\n'
        self.save('foundation-setup-source.json',{'source':setup});self.remote_command(setup,'start-private-foundation',namespace=True)
        wait_for(lambda:core.probe(self.node_host,self.f['ssh_port']),15,'private SSH')
        self.charging('foundation-charge')
    def charging(self,name):
        script="from pathlib import Path\nimport json,os\ng=Path(%r);rows=[]\nfor pid in (g/'cgroup.procs').read_text().split():\n p=Path('/proc')/pid\n try:rows.append({'pid':int(pid),'cgroup':p.joinpath('cgroup').read_text(),'namespace':os.readlink(p/'ns/mnt'),'args':p.joinpath('cmdline').read_bytes().replace(bytes([0]),b' ').decode()})\n except FileNotFoundError:pass\nassert all(x['cgroup'].strip()=='0::/xui-client-sync-2168' for x in rows)\nprint(json.dumps({'memory':{k:(g/k).read_text() for k in ['memory.current','memory.peak','memory.max','memory.swap.max','pids.max','memory.events']},'processes':rows}))\n"%self.cg
        v=json.loads(self.remote_command(quote(script),name));self.save(name+'.json',v)
        assert int(v['memory']['memory.peak'])<=self.f['memory_max'] and 'oom 0' in v['memory']['memory.events'] and 'oom_kill 0' in v['memory']['memory.events'];return v
    def snapshot(self,name):
        self.command(['python3',str(REPO/'tools/client-observation-proof/db.py'),str(self.out),'snapshot',str(self.out/(name+'.json'))],name)
        return json.loads((self.out/(name+'.json')).read_text())
    def sql(self,statement,args=()):
        with sqlite3.connect(self.database) as db:db.execute('PRAGMA busy_timeout=5000');db.execute(statement,args)
        self.record({'sql':statement,'parameters':args})
    def view(self,name,client=None):return self.http('GET','/api/v1/clients/'+(client or self.f['client_id'])+'/traffic/sync',name)
    def browser(self,action):self.command(['node',str(REPO/'tools/client-sync-proof/browser.mjs'),str(self.out),self.base,action,self.args.browser,self.args.chrome],'browser-'+action)
    def setup_center(self):
        # Original preparation seeds identity/Binding/B, never last_attempt.
        (self.out/'input.json').write_text(json.dumps(self.helper));self.key.write_bytes(base64.b64encode(os.urandom(32))+b'\n')
        self.command([str(self.bins/'driver'),'seed',str(self.out)],'original-center-preparation')
        self.save('input.json',self.f)
        # Add the explicit unavailable target as an ordinary saved Node+Binding.
        with sqlite3.connect(self.database) as db:
            at='2026-10-23T00:00:00Z';credential=self.f['node_id']+'-credential'
            db.execute('INSERT INTO nodes(id,alias,host,ssh_port,credential_id,created_at,updated_at) VALUES(?,?,?,?,?,?,?)',(self.f['offline_node_id'],'Explicit unreachable target',self.node_host,self.f['offline_ssh_port'],credential,at,at))
            db.execute('INSERT INTO node_client_bindings(node_id,client_id,inbound_ids,enabled,created_at,updated_at) VALUES(?,?,?,?,?,?)',(self.f['offline_node_id'],self.f['client_id'],'[]',0,at,at))
        self.binary=self.bins/'xpanel-observed'
        self.controller=self.start_controller('controller-observed')
        self.http('PATCH','/api/v1/nodes/'+self.f['node_id']+'/traffic-policy','normal-A-save',value={'quota_bytes':self.f['a_quota_bytes'],'node_usage_mode':'outbound_only'})
        self.http('PATCH','/api/v1/nodes/'+self.f['node_id']+'/draft','normal-draft-save',value=json.loads((self.out/'draft-request.json').read_text()))
        task=self.http('POST','/api/v1/nodes/'+self.f['node_id']+'/push','normal-Push',value={},expected=202);done=self.task(task,'normal-Push-result');assert done['status']=='succeeded'
    def exercise(self):
        # Missing policy and known empty targets remain distinct normal GETs.
        for key in ['empty_client_id','missing_policy_client_id']:
            client=self.f[key]
            self.http('POST','/api/v1/clients','create-'+key,value={'id':client,'name':client,'email':client+'@proof.test','vless_uuid':('00000000-0000-4000-8000-'+hashlib.sha256(client.encode()).hexdigest()[:12]),'hy2_auth':client,'xray_user_stat_identity':client})
        self.view('missing-policy-no-record',self.f['missing_policy_client_id'])
        self.http('PATCH','/api/v1/clients/'+self.f['empty_client_id']+'/traffic-policy','empty-target-attempt',value={'quota_bytes':self.f['quota_bytes'],'enabled':True})
        empty=self.view('empty-target-record',self.f['empty_client_id']);assert empty['last_attempt']['target_node_ids']==[] and empty['last_attempt']['sync']['nodes']==[]
        self.browser('save')
        saved=self.view('saved-read');a=saved['last_attempt'];assert a and a['eligibility']['expires_at']==self.f['expires_at']
        assert sorted(a['target_node_ids'])==sorted([self.f['node_id'],self.f['offline_node_id']]);assert saved['eligibility_comparison']=='same' and saved['targets_comparison']=='same'
        good=next(n for n in a['sync']['nodes'] if n['node_id']==self.f['node_id']);bad=next(n for n in a['sync']['nodes'] if n['node_id']==self.f['offline_node_id'])
        assert good['received']['saved'] and good['received']['execution']=='complete' and good['received']['enforcement']['complete'] and good['received']['enforcement']['core_boot_id'];assert bad['received'] is None and bad['transport_error']=='eligibility.transport_failed'
        self.save('production-checkpoint.json',{'saved':saved,'online':good,'offline':bad,'controller_pid':self.controller.pid})
        self.command_node('xnode snapshot --json','actual-node-raw')
        self.sql("CREATE TRIGGER reject_sync_finish BEFORE UPDATE OF attempt ON client_sync_state WHEN NEW.attempt_id=OLD.attempt_id BEGIN SELECT RAISE(ABORT,'proof-final-record-failure');END")
        self.browser('save')
        unknown=self.view('real-finish-failure-unknown');assert unknown['last_attempt']['sync'] is None
        self.browser('unknown')
        self.sql('DROP TRIGGER reject_sync_finish')
        self.browser('save')
        # The real snapshot has no Client counters until actual Core traffic.
        # Feed the original VLESS probe through this run's controlled source;
        # the unchanged default scheduler then performs F11 -> F12 itself.
        self.command([str(self.bins/'driver'),'probe',str(self.out),self.node_host,str(self.f['inbound_port']),self.f['uuid'],'127.0.0.1',str(self.f['traffic_port']),'4096'],'real-Core-traffic-for-default-poll')
        # Normal manual Task and automatic cadence both pass the same writer.
        manual=self.http('POST','/api/v1/clients/'+self.f['client_id']+'/traffic/reset','manual-reset',expected=202);manual=self.task(manual,'manual-result');self.save('manual-before-ordinary.json',manual)
        anchor=(dt.datetime.now(dt.timezone.utc).replace(microsecond=0)+dt.timedelta(seconds=self.f['first_reset_offset_seconds'])).isoformat().replace('+00:00','Z')
        self.f['first_reset_at']=anchor;self.save('input.json',self.f)
        self.http('PATCH','/api/v1/clients/'+self.f['client_id']+'/traffic-policy','set-auto-plan',value={'reset_policy':{'kind':'fixed','first_reset_at':anchor,'interval_seconds':self.f['reset_interval_seconds']}})
        cycle_path='/api/v1/clients/'+self.f['client_id']+'/traffic/cycle'
        def auto_done():
            v=self.http('GET',cycle_path,'auto-pending');c=v['last_cycle'];return v if c and c['sync_recorded_at'] else False
        cycle=wait_for(auto_done,self.f['first_reset_offset_seconds']+35,'one real automatic B cycle');self.save('auto-before-ordinary.json',cycle)
        self.snapshot('after-default-poll-and-auto')
        with sqlite3.connect(self.database) as db:
            rows=db.execute('SELECT node_id,received_at,raw FROM node_observations').fetchall()
            for node_id,received_at,raw in rows:
                (self.out/('persisted-raw-'+node_id+'.json')).write_bytes(bytes(raw))
        trace=[json.loads(line) for line in (self.out/'runtime-trace.jsonl').read_text().splitlines()]
        assert any(x['kind']=='sql-exec' and any('SyncClientEligibility' in f for f in x['stack']) and any('PollNode' in f for f in x['stack']) for x in trace),'no real polling F12 writer observed'
        self.save('default-poll-source-proof.json',{'poll_F12_writes':[x for x in trace if x['kind']=='sql-exec' and any('SyncClientEligibility' in f for f in x['stack']) and any('PollNode' in f for f in x['stack'])]})
        self.http('PATCH','/api/v1/clients/'+self.f['client_id']+'/traffic-policy','close-plan',value={'reset_policy':None})
        self.http('DELETE','/api/v1/clients/'+self.f['client_id']+'/bindings/'+self.f['offline_node_id'],'remove-offline-binding')
        later=self.http('PATCH','/api/v1/clients/'+self.f['client_id']+'/traffic-policy','later-ordinary',value={'quota_bytes':self.f['changed_quota_bytes']})
        assert later['saved'] and 'sync_error' not in later and len(later['sync']['nodes'])==1 and later['sync']['nodes'][0]['received']['execution']=='complete'
        after=self.http('GET',cycle_path,'auto-after-ordinary');assert after['last_cycle']==cycle['last_cycle']
        after_manual=self.http('GET','/api/v1/tasks/'+manual['id'],'manual-after-ordinary');assert after_manual==manual
        # Freeze subsequent write sources by draining this run's private Node.
        self.command_node('systemctl stop xnode-agent.service','stop-owned-agent-for-pure-read')
        self.command_node('systemctl stop xray.service','stop-owned-core-for-pure-read')
        def failed_poll_drained():
            with sqlite3.connect(self.database) as db:return db.execute('SELECT COUNT(*) FROM node_snapshots WHERE node_id=?',(self.f['node_id'],)).fetchone()[0]==0
        wait_for(failed_poll_drained,40,'default poll invalidates stopped Node health')
        # Change current facts directly only to test read comparison, never the
        # stored attempt. Nanosecond precision survives both SQLite and REST.
        self.sql('UPDATE client_quota_policies SET expires_at=? WHERE client_id=?',(self.f['changed_expires_at'],self.f['client_id']))
        at='2026-10-23T00:00:00Z'
        self.sql('INSERT INTO node_client_bindings(node_id,client_id,inbound_ids,enabled,created_at,updated_at) VALUES(?,?,?,?,?,?)',(self.f['offline_node_id'],self.f['client_id'],'[]',0,at,at))
        changed=self.view('changed-current-read');assert changed['eligibility_comparison']=='different' and changed['targets_comparison']=='different';assert len(changed['last_attempt']['sync']['nodes'])==1
        self.pure_reads('observed')
        self.stop_controller(self.controller,'observed-controller-drained');self.controller=None
        self.binary=self.bins/'xpanel-normal';self.controller=self.start_controller('controller-normal-reopen')
        reopened=self.view('same-db-key-new-normal-PID');assert reopened['last_attempt']==changed['last_attempt'];self.browser('read')
        self.pure_reads('normal-reopen')
        # Real stored decode/association errors and explicit browser refresh.
        with sqlite3.connect(self.database) as db:raw=db.execute('SELECT attempt FROM client_sync_state WHERE client_id=?',(self.f['client_id'],)).fetchone()[0]
        self.sql('UPDATE client_sync_state SET attempt=? WHERE client_id=?',('!',self.f['client_id']))
        fail=self.http('GET','/api/v1/clients/'+self.f['client_id']+'/traffic/sync','real-decode-failure',expected=500);assert 'data' not in fail
        self.browser('read-fail')
        self.sql('UPDATE client_sync_state SET attempt=? WHERE client_id=?',(raw,self.f['client_id']));self.browser('read')
        self.charging('final-charge')
    def pure_reads(self,name):
        trace_path=self.out/'runtime-trace.jsonl'
        offset=len(trace_path.read_text().splitlines()) if trace_path.exists() else 0
        before=self.snapshot(name+'-before');self.browser('read');self.view(name+'-GET');after=self.snapshot(name+'-after');assert before==after,'GET changed some actual schema/table/value/BLOB'
        trace_path=self.out/'runtime-trace.jsonl'
        trace=[json.loads(line) for line in trace_path.read_text().splitlines()[offset:]] if trace_path.exists() else []
        reads=[x for x in trace if any('GetClientSync' in f for f in x['stack'])]
        if self.binary.name=='xpanel-observed':assert reads,'no actual GET source trace'
        assert all(x['kind']=='sql-query' for x in reads),'GET made a write or SSH call'
        self.save(name+'-pure-proof.json',{'all_actual_tables':list(before['tables']),'full_schema_typed_values_and_BLOB_equal':True,'instrumented':self.binary.name=='xpanel-observed','GET_stacks':reads,'background_separate':[x for x in trace if x not in reads]})
    def cleanup(self):
        if self.controller:self.stop_controller(self.controller,'final-controller-drain');self.controller=None
        if self.identity:
            self.charging('pre-drain-charge')
            self.remote_command(quote(relay.drain_namespace(self.identity)),'drain-exact-owned-namespace')
            excluded=['bin/driver','bin/xnode','bin/xnode-agent','bin/xray','init/usr/local/bin/xnode-agent']
            source=relay.original_manifest(self.remote).replace(repr(relay.REPRODUCIBLE_BINARIES),repr(excluded));manifest=json.loads(self.remote_command(quote(source),'retained-manifest',namespace=True))
            archive=self.remote_command('tar '+' '.join('--exclude='+shlex.quote('./'+p) for p in excluded)+' -C '+self.remote+' -czf - .','retain-every-dynamic-original',namespace=True)
            path=self.out/'private-originals.tar.gz';path.write_bytes(archive);relay.verify_originals(path,manifest,self.out/'retained-originals');self.save('retained-manifest.json',manifest)
            self.remote_command(quote(relay.release_keeper(self.identity)),'release-exact-holder');self.namespace_channel.close();self.identity=None
        if self.created:
            self.remote_command(quote("from pathlib import Path\ng=Path(%r);r=Path(%r)\nassert not (g/'cgroup.procs').read_text().strip()\nassert not list(r.iterdir())\ng.rmdir();r.rmdir()\n"%(self.cg,self.remote)),'release-empty-child-and-root')
            after=self.normal('normal-after')
            for k in ['services','canonical_targets','config_sha256','dns_config_sha256','protected_listeners','actual_normal_core']:assert after[k]==self.before[k],k+' changed'
            ports=[self.f[k] for k in ['ssh_port','inbound_port','traffic_port','offline_ssh_port']]+[int(self.f['api_address'].split(':')[-1])]
            for protocol in ['tcp_ports','udp_ports']:
                for line in after[protocol].splitlines():assert not any(line.split()[3].endswith(':'+str(p)) for p in ports),'task port remains'
            self.save('resource-release.json',{'lease_returned':True,'root':self.remote,'child':self.cg,'namespace_holder':self.keeper,'normal_services_and_actual_core_config_unchanged':True,'no_owned_execution':True})
        if self.admin:self.admin.close()
    def run(self):
        self.budget()
        if self.args.mode=='budget':return
        self.connect()
        if self.args.mode=='preflight':self.preflight();self.admin.close();return
        self.setup();self.setup_center();self.exercise()
        self.save('result.json',{'proof_completed':True,'cleanup_pending':True,'limits':'real SSH/CLI/UDS/Agent/official Core; private service bridge, not host systemd validation'})

def main():
    p=argparse.ArgumentParser();p.add_argument('--input',required=True);p.add_argument('--root',required=True);p.add_argument('--binaries',required=True);p.add_argument('--core',required=True);p.add_argument('--browser',required=True);p.add_argument('--chrome',default='/opt/google/chrome/chrome');p.add_argument('--node-profile',default='/work/xui/.local/user-resources/node-test-vm-20261012.json');p.add_argument('--mode',choices=['budget','preflight','run'],default='budget');p.add_argument('--serial-lease')
    a=p.parse_args();proof=Proof(a)
    try:
        proof.run()
    except BaseException as error:
        proof.save('failure.json',{'type':type(error).__name__,'message':str(error),'traceback':traceback.format_exc()});raise
    finally:
        if a.mode=='run':
            try:proof.cleanup()
            except BaseException as error:proof.save('cleanup-failure.json',{'message':str(error),'traceback':traceback.format_exc(),'identity':proof.identity});raise
if __name__=='__main__':main()
