"""One private real Node, normal Controller/SPA, original preparation and probe."""
import argparse,base64,datetime,hashlib,json,math,os,pathlib,shlex,shutil,socket,sqlite3,subprocess,time,urllib.request,uuid
import paramiko

# PM's original private SSH feasibility body, retained here so the published
# entry survives cleanup of a PM worktree. Only measured tmpfs size differs.
BOOTSTRAP=r'''#!/bin/bash
set -euo pipefail
runtime_anchor=$1
port=$2
mount -t tmpfs -o size=TMPFS_BYTES,mode=700 xui-calendar-2160-proof "$runtime_anchor"
private_root=$runtime_anchor/root
mkdir -p "$private_root"/{usr,lib,lib64,proc,dev,etc,root,tmp,var/lib/xui/inbox,run,usr-local-bin}
for path in /usr /lib /lib64; do
  mount --bind "$path" "$private_root$path"
  mount -o remount,bind,ro "$private_root$path"
done
mount --bind "$private_root/usr-local-bin" "$private_root/usr/local/bin"
mount --bind /proc "$private_root/proc"
mount --bind /dev "$private_root/dev"
ln -s usr/bin "$private_root/bin"
ln -s usr/sbin "$private_root/sbin"
printf 'root:x:0:0:root:/root:/bin/bash\n' > "$private_root/etc/passwd"
printf 'root:x:0:\n' > "$private_root/etc/group"
printf 'passwd: files\ngroup: files\nhosts: files dns\n' > "$private_root/etc/nsswitch.conf"
/usr/bin/ssh-keygen -q -t ed25519 -N '' -f "$runtime_anchor/host-key"
cat > "$runtime_anchor/sshd-config" <<EOF
Port $port
ListenAddress 0.0.0.0
HostKey $runtime_anchor/host-key
PidFile $runtime_anchor/sshd.pid
UsePAM no
PasswordAuthentication yes
PermitRootLogin yes
PubkeyAuthentication no
KbdInteractiveAuthentication no
AuthorizedKeysFile none
ChrootDirectory $private_root
Subsystem sftp internal-sftp
PrintMotd no
PrintLastLog no
LogLevel ERROR
EOF
chroot "$private_root" /bin/sh -c 'test -d /var/lib/xui/inbox && test ! -e /usr/local/bin/xnode && echo isolated-root-ready'
exec /usr/sbin/sshd -D -e -f "$runtime_anchor/sshd-config"
'''

os.umask(0o077)
UTC=datetime.timezone.utc
p=argparse.ArgumentParser()
p.add_argument('--input',required=True);p.add_argument('--root',required=True)
p.add_argument('--binaries',required=True);p.add_argument('--core',required=True);p.add_argument('--browser',required=True)
p.add_argument('--runtime-role',choices=['worker','pm'],default='worker')
a=p.parse_args();repo=pathlib.Path(__file__).resolve().parents[2];source=pathlib.Path(__file__).parent
root=pathlib.Path(a.root).resolve();assert root.is_relative_to(repo/'.local') or root.is_relative_to(pathlib.Path('/work/xui/.local/pm10-calendar-cycle-2160/worker'))
root.mkdir(mode=0o700);bins=pathlib.Path(a.binaries).resolve();events=[];processes=[];host=None;ssh=None;anchor=None;namespace_pid=None;agent_pid=None;controller=None
def save(name,value): (root/name).write_text(json.dumps(value,indent=2,ensure_ascii=False)+'\n')
def now():return datetime.datetime.now(UTC)
def record(value):events.append(value);save('commands.json',events)
def local(argv,name,bg=False,env=None,check=True):
 log=open(root/(name+'.log'),'wb');proc=subprocess.Popen(argv,cwd=repo,stdout=log,stderr=log,env={**os.environ,**(env or {})})
 if bg:processes.append((proc,log));record({'name':name,'argv':argv,'pid':proc.pid,'started':now().isoformat()});return proc
 code=proc.wait();log.close();record({'name':name,'argv':argv,'exit':code});
 if check and code:raise RuntimeError(name+' failed: '+str(code))
 return code
def remote(conn,command,name,check=True):
 stream,out,err=conn.exec_command(command);stream.channel.shutdown_write();stdout=out.read();stderr=err.read();code=out.channel.recv_exit_status()
 (root/(name+'.stdout')).write_bytes(stdout);(root/(name+'.stderr')).write_bytes(stderr);(root/(str(len(events))+'-'+name+'.raw')).write_bytes(stdout+b'\nSTDERR\n'+stderr);record({'name':name,'command':command,'exit':code})
 if check and code:raise RuntimeError(name+' remote failed: '+str(code))
 return stdout
def upload(conn,path,data,mode=0o600):
 with conn.open_sftp() as s:
  with s.file(path,'wb') as f:f.write(data)
  s.chmod(path,mode)
def exists(path):
 with ssh.open_sftp() as s:
  try:s.stat(path);return True
  except FileNotFoundError:return False
def until(fn,seconds=20):
 deadline=time.monotonic()+seconds
 while time.monotonic()<deadline:
  if fn():return
  time.sleep(.4)
 raise RuntimeError('bounded evidence wait expired')
def http(path,name,method='GET',data=None):
 request=urllib.request.Request(base+path,method=method,data=None if data is None else json.dumps(data).encode(),headers={'Content-Type':'application/json'})
 with urllib.request.urlopen(request,timeout=20) as r:raw=r.read();(root/(name+'.http')).write_bytes(raw);(root/(str(len(events))+'-'+name+'.http')).write_bytes(raw);record({'name':name,'method':method,'path':path,'status':r.status});return json.loads(raw)
def snapshot(name):
 raw=remote(ssh,'xnode snapshot --json',name);v=json.loads(raw);assert v['ok'];return v['data']
def node_db(name):
 script="import sqlite3,json;d=sqlite3.connect('/proof/var/state.db');print(json.dumps({'counters':d.execute('SELECT * FROM traffic_counters ORDER BY scope_type,scope_id').fetchall(),'meta':d.execute('SELECT key,value,updated_at FROM node_meta ORDER BY key').fetchall()}))"
 return json.loads(remote(ssh,'python3 -c '+shlex.quote(script),name))
def a_usage(v):return next(row[4] for row in v['counters'] if row[:2]==['node',f['node_id']])
def controller_sql(name):
 d=sqlite3.connect(root/'controller.db');v={}
 for table in ['client_quota_policies','client_cycle_state','client_traffic_usage','client_contribution_watermarks','node_quota_policies']:
  v[table]=d.execute('SELECT * FROM '+table+' ORDER BY 1').fetchall()
 d.close();save(name+'.sql.json',v);return v
def probe(c,name,allowed=None):
 code=local([str(bins/'driver'),'probe',str(root),profile['host'],str(f['inbound_port']),c['uuid'],f['traffic_target'],str(traffic_port),str(f['probe_bytes'])],name,check=False)
 if allowed is not None:assert (code==0)==allowed,name
 if code==0:assert 'bytes='+str(f['probe_bytes'])+' ' in (root/(name+'.log')).read_text()
 return code==0
def browser(action,phase):local(['/usr/local/bin/node',str(source/'browser.mjs'),str(root),base,action,a.browser,str(root/(phase+'.input.json'))],'browser-'+action)
def start_controller(name,observed=False):
 proc=local([str(bins/('xpanel-observed' if observed else 'xpanel-controller'))],name,True,{'XUI_CONTROLLER_DB_PATH':str(root/'controller.db'),'XUI_CONTROLLER_SECRET_KEY_FILE':str(root/'secret.key'),'XUI_CONTROLLER_HTTP_BIND_ADDRESS':'127.0.0.1','XUI_CONTROLLER_HTTP_PORT':str(controller_port),'XUI_CONTROLLER_HTTPS_ENABLED':'false','TMPDIR':str(root),'XUI_OBSERVATION_PROOF_TRACE':str(root/'trace.jsonl') if observed else ''})
 def ready():
  try:
   with urllib.request.urlopen(base+'/nodes',timeout=1) as r:return r.status==200
  except OSError:return False
 until(ready);return proc
def stop_controller(proc,name):
 requested=now().isoformat();proc.terminate();code=proc.wait(timeout=20);record({'name':name,'pid':proc.pid,'exit':code,'requested':requested,'exited':now().isoformat()});assert code==0
def materialize(phase,kind):
 offset=f['first_reset_offset_seconds'];assert offset>=120
 origin=now();boundary=(origin+datetime.timedelta(seconds=offset)).replace(microsecond=0)
 if boundary<origin+datetime.timedelta(seconds=120):boundary+=datetime.timedelta(seconds=1)
 first=boundary.isoformat().replace('+00:00','Z')
 value={**f,phase+'_plan':{'kind':kind,'first_reset_at':first}}
 save(phase+'.input.json',value);save(phase+'.oracle.json',{'input_sha256':hashlib.sha256((root/(phase+'.input.json')).read_bytes()).hexdigest(),'origin_now':origin.isoformat(),'materialized_at':now().isoformat(),'first':first,'kind':kind,'first_is_boundary':True,'before_depleted':[False,False,False],'after_boundary':[True,False,False]})
 return value

try:
 f=json.loads(pathlib.Path(a.input).read_text());save('input-template.json',f)
 local(['/usr/local/go/bin/go','test','./internal/contracts/trafficpolicy','-run','TestCalendarInputOracles','-v'],'external-frozen-provider-oracles',env={'XUI_CALENDAR_PROOF_INPUT':str(pathlib.Path(a.input).resolve())})
 # Accept the pre-frozen public names as well as the original helper names.
 for old,new in [('node_quota_bytes','quota_bytes'),('client_quota_bytes','b_quota_bytes'),('traffic_response_bytes','probe_bytes')]:
  if old in f:f[new]=f[old]
 f.setdefault('first_reset_offset_seconds',150);f.setdefault('a_kind','daily');f.setdefault('b_kind','monthly')
 assert f['alias'] and f['inbound_id']
 # A tiny test-only overlay changes only the old preparation Input and its
 # literal alias/inbound references; production and the published helper stay.
 helper_path=repo/'tools/node-a-cycle-proof/main.go';helper_text=helper_path.read_text()
 helper_text=helper_text.replace('NodeID  string `json:"node_id"`','NodeID  string `json:"node_id"`\n Alias string `json:"alias"`\n InboundID string `json:"inbound_id"`')
 helper_text=helper_text.replace('Alias: "Cycle proof Node"','Alias: f.Alias').replace('"proof-inbound"','f.InboundID')
 overlay=root/'helper-main.go';overlay.write_text(helper_text);save('helper-overlay.json',{'Replace':{str(helper_path):str(overlay)}})
 local(['/usr/local/go/bin/go','build','-overlay',str(root/'helper-overlay.json'),'-o',str(root/'driver'),'./tools/node-a-cycle-proof'],'build-input-preparation')
 # The existing SQL/SSH observer is reused unchanged for an attributed GET
 # window only. Normal offline/cadence/recovery run on the ordinary binary.
 if not (bins/'xpanel-observed').exists():
  local(['python3',str(repo/'tools/client-observation-proof/observe.py'),str(bins/'observer-overlay')],'original-observe-overlay')
  local(['/usr/local/go/bin/go','build','-overlay',str(bins/'observer-overlay/overlay.json'),'-o',str(bins/'xpanel-observed'),'./cmd/xpanel-controller'],'build-observed-controller')
 profile=json.loads(pathlib.Path('/work/xui/.local/user-resources/node-test-vm-20261012.json').read_text())
 assert profile['host']=='10.1.2.22' and f['ssh_port']==32660 and f['inbound_port'] in [32761,32861] and f['api_address'] in ['127.0.0.1:32762','127.0.0.1:32862']
 host=paramiko.SSHClient();host.set_missing_host_key_policy(paramiko.AutoAddPolicy());host.connect(profile['host'],port=profile.get('ssh_port') or 22,username=profile['username'],password=profile['password'])
 normal='systemctl show xray.service xnode-agent.service -p Id -p MainPID -p ActiveState -p SubState -p ExecMainStartTimestampMonotonic'
 preserved=remote(host,normal,'normal-services-before')
 inventory={name:(bins/name).stat().st_size for name in ['driver','xnode','xnode-agent']};inventory['xray']=pathlib.Path(a.core).stat().st_size
 # InitNode installs its own agent once; leave measured space for DB, bundle,
 # active config and logs, rather than duplicating binaries or old artifacts.
 needed=sum(inventory.values())+inventory['xnode-agent']+32*1024*1024
 size=math.ceil(needed/(16*1024*1024))*16*1024*1024;assert size<=256*1024*1024
 capacity=json.loads(remote(host,"python3 -c 'import json,pathlib,shutil; m=dict((x.split()[0].rstrip(\":\"),int(x.split()[1])*1024) for x in pathlib.Path(\"/proc/meminfo\").read_text().splitlines());print(json.dumps({\"MemAvailable\":m[\"MemAvailable\"],\"root\":shutil.disk_usage(\"/\").free,\"run\":shutil.disk_usage(\"/run\").free}))'",'capacity'))
 save('inventory.json',{'files':inventory,'tmpfs_limit':size,'capacity':capacity});assert capacity['MemAvailable']>size+160*1024*1024
 anchor='/run/pm10-calendar-2160-'+a.runtime_role+'-'+uuid.uuid4().hex[:10];boot=anchor+'-boot.sh';bootlog=anchor+'-boot.log'
 remote(host,'test ! -e '+anchor+' && test ! -e '+boot+' && test ! -e '+bootlog+" && test -z \"$(ss -ltnH sport = :32660)\"",'private-preconditions')
 bootstrap=BOOTSTRAP.replace('TMPFS_BYTES',str(size))
 (root/'bootstrap.sh').write_text(bootstrap);remote(host,'mkdir -m700 '+anchor,'create-owned-anchor');upload(host,boot,bootstrap.encode(),0o700)
 namespace_pid=int(remote(host,'nohup unshare --mount --propagation private /bin/bash '+boot+' '+anchor+' 32660 >'+bootlog+' 2>&1 </dev/null & echo $!','start-private-namespace'))
 def connect():
  global ssh
  c=paramiko.SSHClient();c.set_missing_host_key_policy(paramiko.AutoAddPolicy())
  try:c.connect(profile['host'],port=32660,username=profile['username'],password=profile['password'],timeout=1);ssh=c;return True
  except (OSError,paramiko.SSHException):c.close();return False
 until(connect,10);remote(host,'readlink /proc/'+str(namespace_pid)+'/ns/mnt /proc/1/ns/mnt','namespace-identity')
 remote(ssh,'test ! -e /etc/xui/agent/config.json && test ! -e /etc/systemd/system/xray.service && test ! -e /usr/local/bin/xnode && mkdir -p /proof/bin /proof/var /proof/init/etc/systemd/system /etc/xui/agent /etc/systemd/system /proof/service','private-runtime-dirs')
 with ssh.open_sftp() as s:
  for name in ['driver','xnode','xnode-agent']:s.put(str(bins/name),'/proof/bin/'+name);s.chmod('/proof/bin/'+name,0o755)
  s.put(a.core,'/proof/bin/xray');s.chmod('/proof/bin/xray',0o755)
 manager=(repo/'tools/client-observation-proof/node_runtime.go').read_text().split('const script = `',1)[1].split('`',1)[0]
 for tool in ['systemctl','busctl']:upload(ssh,'/usr/local/bin/'+tool,manager.encode(),0o700)
 prefix='export PATH=/usr/local/bin:/usr/bin:/bin XUI_PUSH_SERVICE_ROOT=/proof/service XUI_PUSH_API='+f['api_address']+'\n'
 upload(ssh,'/usr/local/bin/xnode',('#!/bin/sh\n'+prefix+'exec /proof/bin/xnode "$@"\n').encode(),0o700)
 unit='[Unit]\nDescription=Private calendar Core\n[Service]\nExecStart=/usr/bin/env -u xray.location.confdir -u XRAY_LOCATION_CONFDIR -- /proof/bin/xray run -config /proof/var/active.json\n'
 upload(ssh,'/etc/systemd/system/xray.service',unit.encode());upload(ssh,'/proof/var/active.json',b'{"outbounds":[{"tag":"prepared-direct","protocol":"freedom"}]}')
 remote(ssh,'XUI_PUSH_SERVICE_ROOT=/proof/service systemctl daemon-reload','private-loaded-binding')
 cfg={'traffic_interval':'1s','state_db_path':'/proof/var/state.db','ipc_socket_path':'/proof/agent.sock','core':{'type':'xray','api_address':f['api_address']}}
 upload(ssh,'/etc/xui/agent/config.json',json.dumps(cfg).encode())
 with socket.socket(socket.AF_INET,socket.SOCK_DGRAM) as s:s.connect((profile['host'],22));f['traffic_target']=s.getsockname()[0]
 phase_now=now();f['clients']=[{**c,**({'expires_at':(phase_now-datetime.timedelta(seconds=30)).isoformat().replace('+00:00','Z')} if c.get('expires_at_rule')=='phase_now_minus_30_seconds' else {})} for c in f['clients']]
 f['remote_root']='/proof';save('input.json',f)
 upload(ssh,'/proof/input.json',json.dumps(f).encode());remote(ssh,'/proof/bin/driver init-node /proof','original-init-node')
 upload(ssh,'/proof/start-agent',('#!/bin/sh\n'+prefix+'exec /proof/bin/xnode-agent\n').encode(),0o700)
 agent_pid=int(remote(ssh,'nohup /proof/start-agent >/proof/agent.log 2>&1 </dev/null & echo $!','start-private-agent'));until(lambda:exists('/proof/agent.sock'))
 (root/'secret.key').write_text(base64.b64encode(os.urandom(32)).decode()+'\n')
 # A's offline run uses a generous current B; its independent B phase later
 # changes the literal quota through the normal setter and form.
 helper={**f,'b_quota_bytes':4*1024*1024};save('input.json',helper);local([str(root/'driver'),'seed',str(root)],'original-identity-binding-draft')
 traffic=local([str(bins/'driver'),'traffic-server',str(root)],'controlled-traffic-source',True);until(lambda:(root/'traffic-endpoint.json').exists());traffic_port=json.loads((root/'traffic-endpoint.json').read_text())['port']
 with socket.socket() as s:s.bind(('127.0.0.1',0));controller_port=s.getsockname()[1]
 base='http://127.0.0.1:'+str(controller_port);save('controller-endpoint.json',{'base':base});controller=start_controller('normal-controller-first')
 # Every literal is frozen after binaries/private resources are ready, before
 # that phase's business action; failures retain these exact files.
 phase=materialize('a',f['a_kind']);browser('a-save','a')
 path='/api/v1/nodes/'+f['node_id'];http(path+'/draft','normal-draft','PATCH',json.loads((root/'draft-request.json').read_text()));task=http(path+'/push','normal-push','POST',{})['data']['id']
 def pushed():
  v=http('/api/v1/tasks/'+task,'push-task')['data'];assert v['status'] not in ['failed','cancelled'],v;return v['status']=='succeeded'
 until(pushed,35);snapshot('normal-core-snapshot');probe(f['clients'][0],'a-first-open',True)
 stop_controller(controller,'a-controller-real-exit');controller=None
 for i in range(16):
  if a_usage(node_db('a-depletion-counter-'+str(i)))>=f['quota_bytes']:break
  probe(f['clients'][0],'a-deplete-'+str(i));time.sleep(1.2)
 assert a_usage(node_db('a-exhausted-sql'))>=f['quota_bytes']
 for i,c in enumerate(f['clients']):probe(c,'a-exhausted-deny-'+str(i),False)
 boundary=datetime.datetime.fromisoformat(phase['a_plan']['first_reset_at'].replace('Z','+00:00'))
 until(lambda:now()>=boundary+datetime.timedelta(seconds=3),f['first_reset_offset_seconds']+10)
 observed=snapshot('a-offline-boundary')['node_a_cycle']['value'];assert observed['last_reset_at']==phase['a_plan']['first_reset_at'] and observed['execution']=='complete',observed
 for i,c in enumerate(f['clients']):probe(c,'a-boundary-control-'+str(i),i==0)
 node_db('a-after-boundary-sql');save('a-offline-result.json',observed)
 controller=start_controller('normal-controller-after-A');browser('a-read','a')
 # Relax A through its existing setter for a distinct B depletion, while A's
 # original plan is explicitly closed. Both owners remain independent.
 http(path+'/traffic-policy','B-phase-A-quota','PATCH',{'quota_bytes':4*1024*1024,'reset_policy':None})
 phase=materialize('b',f['b_kind']);client=f['clients'][0];cp='/api/v1/clients/'+client['id']
 manual=http(cp+'/traffic/reset','independent-B-manual-preparation','POST')['data']['id']
 def manual_done():
  v=http('/api/v1/tasks/'+manual,'B-manual-task')['data'];assert v['status'] not in ['failed','cancelled'],v;return v['status']=='succeeded'
 until(manual_done,20);browser('b-save','b')
 probe(client,'b-first-open',True)
 for i in range(16):
  u=http(cp+'/traffic','b-depletion-usage-'+str(i))['data']['usage']
  if u and u['cycle_uplink']+u['cycle_downlink']>=f['b_quota_bytes']:break
  probe(client,'b-deplete-'+str(i));time.sleep(2)
 until(lambda:sum(http(cp+'/traffic','b-exhausted-usage')['data']['usage'][k] for k in ['cycle_uplink','cycle_downlink'])>=f['b_quota_bytes'],40)
 time.sleep(3)
 for i,c in enumerate(f['clients']):probe(c,'b-exhausted-deny-'+str(i),False)
 controller_sql('b-before-boundary');first=phase['b_plan']['first_reset_at']
 def b_due():
  v=http(cp+'/traffic/cycle','b-due-read')['data'];return v['last_cycle'] is not None and v['last_cycle']['reset_at']==first and v['last_cycle']['sync_recorded_at'] is not None
 until(b_due,f['first_reset_offset_seconds']+30);v=http(cp+'/traffic/cycle','b-boundary-result')['data'];assert v['last_cycle']['sync_error'] is None,v
 assert v['last_cycle']['sync']['nodes'][0]['received']['execution']=='complete',v
 for i,c in enumerate(f['clients']):probe(c,'b-boundary-control-'+str(i),i==0)
 node_db('b-after-boundary-node');controller_sql('b-after-boundary');browser('b-read','b')
 # Other current A restriction still wins during this same committed B cycle.
 http(path+'/traffic-policy','current-A-zero','PATCH',{'quota_bytes':0});probe(client,'b-current-A-zero-deny',False)
 http(path+'/traffic-policy','current-A-reopen','PATCH',{'quota_bytes':4*1024*1024});probe(client,'b-current-A-reopened',True)
 # Independently attribute pure reads while normal background owners remain
 # enabled; SQL and SSH events from cadence/polling are classified by stack.
 stop_controller(controller,'normal-before-GET-window');controller=start_controller('observed-GET-window',True)
 until(lambda:http(path,'wait-default-persisted-A')['data']['observation'] is not None,40)
 local(['python3',str(repo/'tools/client-observation-proof/db.py'),str(root),'raw'],'original-persisted-raw')
 local(['python3',str(repo/'tools/client-observation-proof/db.py'),str(root),'snapshot',str(root/'GET-before.json')],'original-full-DB-before-GET')
 trace=root/'trace.jsonl';offset=len(trace.read_text().splitlines());route_events={}
 for route,name,token in [(path,'pure-node-detail','httpapi/nodes.(*GetHandler).HandleGetNode'),(path+'/traffic-policy','pure-A-policy','traffic.(*PolicyService).GetNodePolicy'),(cp+'/traffic/cycle','pure-B-cycle','httpapi/traffic.(*ClientCycleHandler).HandleGetClientCycle'),(cp+'/traffic-policy','pure-B-policy','traffic.(*PolicyService).GetClientPolicy')]:
  start=len(trace.read_text().splitlines());http(route,name)
  route_events[name]=[v for x in trace.read_text().splitlines()[start:] for v in [json.loads(x)] if any(s.endswith(token) for s in v['stack'])]
  assert route_events[name] and all(v['kind']=='sql-query' and v['statement'].lstrip().upper().startswith('SELECT') for v in route_events[name]),route_events[name]
 browser('a-details','a');browser('b-read','b')
 local(['python3',str(repo/'tools/client-observation-proof/db.py'),str(root),'snapshot',str(root/'GET-after.json')],'original-full-DB-after-GET')
 lines=trace.read_text().splitlines()[offset:];(root/'GET-window.raw.jsonl').write_text('\n'.join(lines)+'\n');rows=[json.loads(x) for x in lines]
 read_tokens=['httpapi/nodes.(*GetHandler).HandleGetNode','traffic.(*PolicyService).GetNodePolicy','traffic.(*PolicyService).GetClientPolicy','httpapi/traffic.(*ClientCycleHandler).HandleGetClientCycle']
 gets=[v for v in rows if any(any(s.endswith(k) for k in read_tokens) for s in v['stack'])]
 background=[v for v in rows if any('PollNode' in s or 'CheckClientCycles' in s for s in v['stack'])]
 assert gets and all(v['kind']=='sql-query' and v['statement'].lstrip().upper().startswith('SELECT') for v in gets),gets
 before=json.loads((root/'GET-before.json').read_text());after=json.loads((root/'GET-after.json').read_text());assert before['schema']==after['schema']
 import re
 writes={}
 for v in background:
  if v['kind']!='sql-exec':continue
  m=re.search(r'(?i)\b(?:INSERT\s+(?:OR\s+\w+\s+)?INTO|UPDATE|DELETE\s+FROM)\s+["`]?([a-zA-Z_][a-zA-Z_0-9]*)',v['statement'])
  if m:writes.setdefault(m[1],[]).append(v)
 diffs={}
 for table,old in before['tables'].items():
  new=after['tables'][table]
  if old==new:continue
  assert old['columns']==new['columns']
  changed=[col for index,col in enumerate(old['columns']) if [r[index] for r in old['rows']]!=[r[index] for r in new['rows']]]
  if table=='sqlite_sequence':
   # SQLite advances each AUTOINCREMENT carrier as part of its parent INSERT.
   old_seq={r[0]['value']:r[1]['decimal'] for r in old['rows']};new_seq={r[0]['value']:r[1]['decimal'] for r in new['rows']}
   sequence_parents={name:writes.get(name,[]) for name in old_seq.keys()|new_seq.keys() if old_seq.get(name)!=new_seq.get(name)}
   assert all(v and any(re.match(r'(?is)\s*INSERT\b',e['statement']) for e in v) for v in sequence_parents.values()),('unattributed sequence mutation',sequence_parents)
   related=[e for v in sequence_parents.values() for e in v]
  else:
   assert table in writes,('unattributed table mutation',table)
   related=writes[table]
   # Every changed column is named by that table's real write, except its
   # automatically allocated INTEGER PRIMARY KEY in an actual INSERT.
   schema=next(v[3] for v in before['schema'] if v[0]=='table' and v[1]==table)
   for col in changed:
    assert any(re.search(r'\b'+re.escape(col)+r'\b',e['statement']) for e in related) or re.search(r'(?i)\b'+re.escape(col)+r'\s+INTEGER\s+PRIMARY\s+KEY',schema) and any(re.match(r'(?is)\s*INSERT\b',e['statement']) for e in related),('unattributed column mutation',table,col)
  diffs[table]={'columns':changed,'before_rows':old['rows'],'after_rows':new['rows'],'background_write_events':related}
 independent_node_traffic=[v for v in rows if any(s.endswith('httpapi/traffic.(*NodeTrafficHandler).HandleGetNodeTraffic') for s in v['stack'])]
 unknown_ssh=[v for v in rows if v['kind']=='ssh-run' and v not in background and v not in independent_node_traffic];assert not unknown_ssh,unknown_ssh
 save('GET-attribution.json',{'four_routes':route_events,'GET_events':gets,'independent_background_events':background,'independent_page_NodeTraffic_endpoint':independent_node_traffic,'unclassified_SSH':unknown_ssh,'GET_writes':0,'GET_SSH':0,'same_full_DB':not diffs,'DB_differences':diffs,'unattributed_mutation_tables':[]})
 # Real read failure retains normal A editing; the original helper's rename
 # is explicit test instrumentation, restored before the normal next PID.
 local(['python3',str(repo/'tools/client-observation-proof/db.py'),str(root),'fail'],'original-read-failure');browser('a-read-fail','a')
 local(['python3',str(repo/'tools/client-observation-proof/db.py'),str(root),'recover'],'original-read-recovery');browser('a-details-recovered','a')
 stop_controller(controller,'observed-window-exit');controller=start_controller('normal-after-GET-window')
 # Both normal pages exercise all calendar choices using separate future
 # literals, preserving the runtime boundary oracle above unchanged.
 for kind in ['daily','weekly','monthly']:
  for side in ['a','b']:
   stage=side+'-'+kind;val={**f,side+'_plan':{'kind':kind,'first_reset_at':(now()+datetime.timedelta(hours=2)).replace(microsecond=0).isoformat().replace('+00:00','Z')}};save(stage+'.input.json',val);browser(side+'-'+kind+'-save',stage)
 # Same DB/key, a new normal OS process and browser read actual controls.
 prior=controller.pid;stop_controller(controller,'same-key-old-PID-exit');controller=start_controller('same-key-new-normal-PID');assert controller.pid!=prior
 browser('a-reopen','a-monthly');browser('b-reopen','b-monthly');save('same-key-reopen.json',{'old_pid':prior,'new_pid':controller.pid,'database':str(root/'controller.db'),'key_sha256':hashlib.sha256((root/'secret.key').read_bytes()).hexdigest(),'new_browser':True})
 # The normal state package route carries calendar JSON/progress through the
 # unchanged original recovery generation and reconciliation chain.
 req=urllib.request.Request(base+'/api/v1/backup/controller',method='POST')
 with urllib.request.urlopen(req,timeout=20) as r:package=r.read();(root/'controller-state.tar.gz').write_bytes(package)
 def multipart(path,name):
  mark='calendar'+uuid.uuid4().hex;body=('--'+mark+'\r\nContent-Disposition: form-data; name="file"; filename="controller-state.tar.gz"\r\nContent-Type: application/gzip\r\n\r\n').encode()+package+('\r\n--'+mark+'--\r\n').encode();req=urllib.request.Request(base+path,data=body,method='POST',headers={'Content-Type':'multipart/form-data; boundary='+mark})
  with urllib.request.urlopen(req,timeout=20) as r:raw=r.read();(root/(name+'.http')).write_bytes(raw);return json.loads(raw)
 preview=multipart('/api/v1/restore/controller/preview','restore-preview');assert preview['data']['compatible']
 restored=multipart('/api/v1/restore/controller','normal-restore');tid=restored['data']['id']
 def restore_done():
  try:
   v=http('/api/v1/tasks/'+tid,'restore-task')['data'];return v['status'] in ['succeeded','failed']
  except OSError:return False
 until(restore_done,45);v=http('/api/v1/tasks/'+tid,'restore-final')['data'];assert v['status']=='succeeded',v
 browser('a-restored-read','a-monthly');browser('b-restored-read','b-monthly');controller_sql('restored-carrier')
 snapshot('final-raw-snapshot');node_db('final-node-sql');save('result.json',{'passed':True,'a_offline':observed,'b_cycle':first,'normal_inputs':'input-template.json','private_root':anchor,'restore_task':tid})
except Exception as error:
 save('failure.json',{'type':type(error).__name__,'message':str(error),'at':now().isoformat()})
 raise
finally:
 # Preserve original facts and own files before releasing the private RAM.
 if ssh:
  try:
   if controller and controller.poll() is None:stop_controller(controller,'final-controller-exit')
   remote(ssh,'cat /proof/agent.log','retained-agent-log',False);remote(ssh,'cat /proof/service/core.log /proof/service/service.log','retained-core-log',False)
   remote(ssh,"python3 -c \"import sqlite3; a=sqlite3.connect('/proof/var/state.db'); b=sqlite3.connect('/proof/var/retained.db'); a.backup(b); b.close();a.close()\"",'retain-original-node-db',False)
   with ssh.open_sftp() as s:s.get('/proof/var/retained.db',str(root/'node-state.db'));s.get('/proof/var/active.json',str(root/'node-active.json'))
   remote(ssh,'XUI_PUSH_SERVICE_ROOT=/proof/service systemctl stop xray.service','stop-owned-core',False)
   remote(ssh,'test "$(cat /proof/service/pid)" = 0 && test -z "$(ss -ltnH sport = :'+str(f['inbound_port'])+')" && test -z "$(ss -ltnH sport = :'+f['api_address'].rsplit(':',1)[1]+')"','owned-core-ports-exited')
   if agent_pid:
    remote(ssh,'kill -TERM '+str(agent_pid),'stop-owned-agent',False)
    until(lambda:remote(ssh,'if test ! -e /proc/'+str(agent_pid)+"/stat || test \"$(awk '{print $3}' /proc/"+str(agent_pid)+"/stat)\" = Z; then echo exited; fi",'agent-exit',False).strip()==b'exited',5)
  finally:ssh.close()
 for proc,log in reversed(processes):
  if proc.poll() is None:proc.terminate();proc.wait(timeout=20)
  log.close()
 if host:
  if namespace_pid:
   remote(host,'kill -TERM '+str(namespace_pid),'stop-owned-namespace',False)
   until(lambda:remote(host,'test ! -e /proc/'+str(namespace_pid)+'/stat && echo exited','namespace-exit',False).strip()==b'exited',10)
  if anchor:
   remote(host,'cat '+anchor+'-boot.log','bootstrap-final-log',False)
   remote(host,'rmdir '+anchor+' && rm -- '+anchor+'-boot.sh '+anchor+'-boot.log','release-exact-paths')
   remote(host,'test ! -e '+anchor+' && test ! -e '+anchor+'-boot.sh && test ! -e '+anchor+'-boot.log && test -z "$(ss -ltnH sport = :32660)"','release-paths-ports')
  after=remote(host,normal,'normal-services-after');assert after==preserved
  save('release.json',{'normal_services_unchanged':True,'namespace_exited':True,'anchor_removed':anchor,'owned_local_processes_exited':all(p.poll() is not None for p,_ in processes),'ended':now().isoformat()});host.close()
