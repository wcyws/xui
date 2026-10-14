"""Input-driven normal Controller/SPA -> original SSH/Agent/official Core proof."""
import argparse,base64,datetime,hashlib,json,os,pathlib,shlex,shutil,socket,sqlite3,subprocess,time,urllib.request,urllib.error,uuid
import paramiko
os.umask(0o077)
p=argparse.ArgumentParser();p.add_argument('--input',required=True);p.add_argument('--root',required=True);p.add_argument('--core',required=True);p.add_argument('--browser',required=True);p.add_argument('--go',default='/usr/local/go/bin/go');a=p.parse_args()
repo=pathlib.Path(__file__).resolve().parents[2];source=pathlib.Path(__file__).parent;root=pathlib.Path(a.root).resolve()
assert str(root).startswith('/work/xui/.local/pm10-client-b-auto-cycle-2050/'),'task material root required'
root.mkdir(mode=0o700);executions=[];processes=[];ssh=None;remote=None;agent_pid=None;created=[];inbox_owned=False;success=False
UTC=datetime.timezone.utc

def save(name,v): (root/name).write_text(json.dumps(v,indent=2,ensure_ascii=False)+'\n')
def cmd(args,name,env=None,bg=False):
 out=open(root/(name+'.stdout'),'wb');err=open(root/(name+'.stderr'),'wb')
 runenv={**os.environ,'PATH':'/usr/local/go/bin:/usr/local/bin:'+os.environ['PATH'],**(env or {})}
 proc=subprocess.Popen(args,cwd=repo,env=runenv,stdout=out,stderr=err)
 entry={'name':name,'argv':args,'pid':proc.pid,'started_at':datetime.datetime.now(UTC).isoformat()};executions.append(entry);save('executions.json',executions)
 if bg:processes.append((name,proc,out,err,entry));return proc
 code=proc.wait();out.close();err.close();entry['exit']=code;save('executions.json',executions)
 if code:raise RuntimeError(name+': exit '+str(code)+'; see original output')
def remote_cmd(command,name,check=True,stdin=None):
 i,o,e=ssh.exec_command(command)
 if stdin is not None:i.write(stdin);i.flush()
 i.channel.shutdown_write();raw=o.read();error=e.read();code=o.channel.recv_exit_status()
 (root/(name+'.stdout')).write_bytes(raw);(root/(name+'.stderr')).write_bytes(error);executions.append({'name':name,'remote_command':command,'exit':code});save('executions.json',executions)
 if check and code:raise RuntimeError(name+': remote exit '+str(code))
 return raw
def upload(path,data,mode=0o600):
 with ssh.open_sftp() as s:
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
  time.sleep(.2)
 raise RuntimeError('condition deadline')
def wait_at(t):
 while datetime.datetime.now(UTC)<t:time.sleep(.5)
def http(path,name,method='GET',data=None,expected=200):
 headers={} if data is None else {'Content-Type':'application/json'}
 request=urllib.request.Request(base+path,data=None if data is None else json.dumps(data).encode(),method=method,headers=headers)
 try:
  with urllib.request.urlopen(request,timeout=15) as response:status=response.status;raw=response.read()
 except urllib.error.HTTPError as e:status=e.code;raw=e.read()
 (root/(name+'.json')).write_bytes(raw);executions.append({'name':name,'http_method':method,'path':path,'status':status});save('executions.json',executions)
 assert status==expected,(name,status,raw)
 return json.loads(raw)
def browser(action):cmd(['/usr/local/bin/node',str(source/'browser.mjs'),str(root),base,action,a.browser],'browser-'+action)
def sql(statement,name):
 db=sqlite3.connect(root/'controller.db');db.execute('PRAGMA busy_timeout=5000');db.executescript(statement);db.close();save(name+'.json',{'sql':statement})
def read(sqltext,args=()):
 with sqlite3.connect(root/'controller.db') as db:return db.execute(sqltext,args).fetchall()
def view(id,name):return http('/api/v1/clients/'+id+'/traffic/cycle',name)['data']
def usage(id):return read('SELECT * FROM client_traffic_usage WHERE client_id=?',(id,))
def snapshot(name):
 cmd(['python3',str(repo/'tools/client-observation-proof/db.py'),str(root),'snapshot',str(root/(name+'.json'))],'db-'+name);return json.loads((root/(name+'.json')).read_text())
def node_snapshot(name):
 raw=remote_cmd('/usr/local/bin/xnode snapshot --json',name);value=json.loads(raw);assert value['ok'];return value['data']
def node_db(name):
 script='import sqlite3,json;d=sqlite3.connect('+repr(remote+'/var/state.db')+');print(json.dumps({"counters":d.execute("SELECT * FROM traffic_counters ORDER BY scope_type,scope_id").fetchall(),"meta":d.execute("SELECT key,value FROM node_meta ORDER BY key").fetchall()}))'
 return json.loads(remote_cmd('python3 -c '+shlex.quote(script),name))
def probe(client,size,name,allowed):
 args=[str(root/'driver'),'probe',str(root/'helper-input'),profile['host'],str(f['inbound_port']),client['uuid'],f['traffic_target'],str(traffic_port),str(size)]
 r=subprocess.run(args,cwd=repo,capture_output=True);(root/(name+'.stdout')).write_bytes(r.stdout);(root/(name+'.stderr')).write_bytes(r.stderr);executions.append({'name':name,'argv':args,'exit':r.returncode});save('executions.json',executions)
 assert (r.returncode==0)==allowed,(name,r.stdout)
 if allowed:assert ('bytes='+str(size)+' ') in r.stdout.decode()
def stop_agent():
 global agent_pid
 if agent_pid is None:return
 remote_cmd('kill -TERM '+str(agent_pid),'release-agent-signal',False)
 script='import pathlib,time; p=pathlib.Path("/proc/'+str(agent_pid)+'/stat")\nfor _ in range(200):\n if not p.exists() or p.read_text().split()[2]=="Z":break\n time.sleep(.05)\nelse:raise RuntimeError("Agent did not exit")'
 remote_cmd('python3 -c '+shlex.quote(script),'release-agent-wait');agent_pid=None
def ready():
 try:
  with urllib.request.urlopen(base+'/clients',timeout=1) as r:return r.status==200
 except Exception:return False
def start_controller(name,normal=False):
 binary=root/('xpanel-normal' if normal else 'xpanel-observed')
 proc=cmd([str(binary)],name,{'XUI_CONTROLLER_DB_PATH':str(root/'controller.db'),'XUI_CONTROLLER_SECRET_KEY_FILE':str(root/'secret.key'),'XUI_CONTROLLER_HTTP_BIND_ADDRESS':'127.0.0.1','XUI_CONTROLLER_HTTP_PORT':str(f['controller_port']),'XUI_CONTROLLER_HTTPS_ENABLED':'false','XUI_OBSERVATION_PROOF_TRACE':str(root/'trace.jsonl')},True);until(ready);return proc
def stop_controller(proc,name):
 requested=datetime.datetime.now(UTC).isoformat();proc.terminate();code=proc.wait(timeout=15);executions.append({'name':name,'pid':proc.pid,'exit':code,'requested_at':requested,'exited_at':datetime.datetime.now(UTC).isoformat()});save('executions.json',executions);assert code==0
def traces():
 return [json.loads(x) for x in (root/'trace.jsonl').read_text().splitlines() if x]
def complete(id,at):
 try:
  row=read('SELECT last_cycle FROM client_cycle_state WHERE client_id=?',(id,))
  if not row or row[0][0] is None:return False
  c=json.loads(row[0][0]);return c['reset_at']==at and c['sync_recorded_at'] is not None
 except sqlite3.Error:return False

try:
 shutil.copytree(source,root/'entry-source');save('sourcehash.json',{str(q.relative_to(repo)):hashlib.sha256(q.read_bytes()).hexdigest() for q in source.iterdir() if q.is_file()})
 cmd([a.go,'build','-o',str(root/'driver'),'./tools/node-a-cycle-proof'],'build-readonly-reused-driver')
 # A preparation-only command calls the existing F11 repository with an
 # explicit historical/late snapshot. It never implements an automatic cycle.
 helper_source=(repo/'tools/node-a-cycle-proof/main.go').read_text().replace('"context"','"context"\n ct "github.com/wcyws/xui/internal/contracts/traffic"')
 position=helper_source.index('\n\ttx := core.NewTransactor(db)')
 added='\n if os.Args[1]=="ingest" {raw,e:=os.ReadFile(os.Args[3]);must(e);var snapshot ct.TrafficContributionSnapshot;must(json.Unmarshal(raw,&snapshot));out,e:=st.NewContributionRepository(db).IngestClientContributions(ctx,snapshot);must(e);raw,e=json.Marshal(out);must(e);fmt.Println(string(raw));return}\n'
 helper_source=helper_source[:position]+added+helper_source[position:]
 (root/'ingest-original-provider.go').write_text(helper_source);save('ingest-overlay.json',{'Replace':{str(repo/'tools/node-a-cycle-proof/main.go'):str(root/'ingest-original-provider.go')}})
 cmd([a.go,'build','-overlay',str(root/'ingest-overlay.json'),'-o',str(root/'ingest-driver'),'./tools/node-a-cycle-proof'],'build-original-F11-fixture-command')

 cmd([a.go,'build','-o',str(root/'xnode'),'./cmd/xnode'],'build-cli');cmd([a.go,'build','-o',str(root/'xnode-agent'),'./cmd/xnode-agent'],'build-agent')
 cmd(['npm','run','build','--prefix','web'],'normal-web-build')
 # The existing build embeds this generated ignored directory; no product source is modified.
 shutil.copytree(repo/'web/dist',repo/'internal/controller/app/spa/dist',dirs_exist_ok=True)
 cmd([a.go,'build','-o',str(root/'xpanel-normal'),'./cmd/xpanel-controller'],'normal-controller-build')
 cmd(['python3',str(repo/'tools/client-observation-proof/observe.py'),str(root/'overlay')],'readonly-observer')
 cmd([a.go,'build','-overlay',str(root/'overlay/overlay.json'),'-o',str(root/'xpanel-observed'),'./cmd/xpanel-controller'],'observed-normal-controller-build')
 save('binaryhash.json',{name:hashlib.sha256((root/name).read_bytes()).hexdigest() for name in ['driver','xnode','xnode-agent','xpanel-normal','xpanel-observed']})
 save('helper-sourcehash.json',{str(q.relative_to(repo)):hashlib.sha256(q.read_bytes()).hexdigest() for folder in ['tools/node-a-cycle-proof','tools/client-observation-proof'] for q in (repo/folder).iterdir() if q.is_file()})
 save('official-core.json',{'path':a.core,'sha256':hashlib.sha256(pathlib.Path(a.core).read_bytes()).hexdigest(),'version':subprocess.check_output([a.core,'version'],text=True)})
 f=json.loads(pathlib.Path(a.input).read_text());save('input-template.json',f)
 now=datetime.datetime.now(UTC).replace(microsecond=0);anchor=datetime.datetime.fromisoformat(f['first_reset_at'].replace('Z','+00:00')) if 'first_reset_at' in f else now+datetime.timedelta(seconds=f['first_reset_offset_seconds'])
 f['first_reset_at']=anchor.isoformat().replace('+00:00','Z');remote='/tmp/xui-client-b-cycle-2050-'+uuid.uuid4().hex[:10];f['remote_root']=remote
 save('input.json',f);save('oracle.json',{'input_sha256':hashlib.sha256((root/'input.json').read_bytes()).hexdigest(),'anchor':f['first_reset_at'],'interval_seconds':f['interval_seconds'],'core_before_depleted':True,'core_depleted':False,'core_after_cycle':True,'disabled_after_cycle':False,'usage_empty':None,'reset_then_progress_failure':'all rolled back','receipt_failure':'commit true, sync unknown','latest_due_rule':'anchor + floor((now-anchor)/interval)*interval','saved_before_actions':True})
 (root/'secret.key').write_text(base64.b64encode(os.urandom(32)).decode()+'\n')
 profile=json.loads(pathlib.Path(f.get('profile','/work/xui/.local/user-resources/node-test-vm-20261012.json')).read_text());ssh=paramiko.SSHClient();ssh.set_missing_host_key_policy(paramiko.AutoAddPolicy());ssh.connect(profile['host'],port=profile.get('ssh_port') or 22,username=profile['username'],password=profile['password'])
 remote_cmd('cat /etc/os-release; ps -eo pid,user,comm; sha256sum /etc/xui/agent/config.json /etc/xui/preserved-core.json /var/lib/xui/state.db /var/lib/xui/preserved-ledger-restriction.json /var/lib/xui/preserved-identity.json','fresh-before-any-mutation')
 preserved=remote_cmd('find /etc/xui /var/lib/xui -type f -exec sha256sum {} +','preserved-before')
 remote_cmd('test ! -e /etc/systemd/system/xray.service && test ! -e /usr/local/bin/xnode && test ! -e /var/lib/xui/inbox','owned-path-preconditions');inbox_owned=True
 remote_cmd('mkdir -p '+remote+'/bin '+remote+'/var '+remote+'/agent','owned-runtime')
 with ssh.open_sftp() as s:
  for name,path in [('driver',root/'driver'),('xnode',root/'xnode'),('xnode-agent',root/'xnode-agent'),('xray',pathlib.Path(a.core))]:s.put(str(path),remote+'/bin/'+name);s.chmod(remote+'/bin/'+name,0o755)
 # Original helper is only preparation/probe: no A or B automatic plan is seeded.
 clients=[{'id':f['client_id'],'uuid':f['vless_uuid'],'enabled':True,'expires_at':f['expires_at']},{'id':f['denied_client_id'],'uuid':f['denied_uuid'],'enabled':False,'expires_at':None}]
 helper={'node_id':f['node_id'],'clients':clients,'b_quota_bytes':f['quota_bytes'],'inbound_port':f['inbound_port'],'api_address':f['api_address'],'ssh_port':f['ssh_port'],'remote_root':remote,'traffic_target':f['traffic_target']}
 (root/'helper-input').mkdir();(root/'helper-input/secret.key').symlink_to(root/'secret.key');(root/'helper-input/input.json').write_text(json.dumps(helper));upload(remote+'/input.json',json.dumps(helper).encode())
 remote_cmd(remote+'/bin/driver init-node '+remote,'original-init-node')
 config={'traffic_interval':'1s','state_db_path':remote+'/var/state.db','ipc_socket_path':remote+'/agent.sock','core':{'type':'xray','api_address':f['api_address']}};upload(remote+'/agent/config.json',json.dumps(config).encode());upload(remote+'/var/active.json',b'{"outbounds":[{"tag":"prepared-direct","protocol":"freedom"}]}')
 upload(remote+'/start-agent',('#!/bin/sh\nmount --bind '+remote+'/agent /etc/xui/agent\nexec '+remote+'/bin/xnode-agent\n').encode(),0o755)
 remote_cmd('nohup unshare --mount --propagation private '+remote+'/start-agent >'+remote+'/agent.log 2>&1 </dev/null & echo $! >'+remote+'/agent.pid','start-owned-agent');agent_pid=int(remote_cmd('cat '+remote+'/agent.pid','agent-pid'));until(lambda:exists(remote+'/agent.sock'))
 upload('/usr/local/bin/xnode',('#!/bin/sh\nexec nsenter -t '+str(agent_pid)+' -m -- '+remote+'/bin/xnode "$@"\n').encode(),0o755);created.append('/usr/local/bin/xnode')
 upload('/etc/systemd/system/xray.service',('[Unit]\nDescription=XUI B cycle proof owned Core\n[Service]\nType=simple\nExecStart=/usr/bin/env -u xray.location.confdir -u XRAY_LOCATION_CONFDIR -- '+remote+'/bin/xray run -config '+remote+'/var/active.json\n').encode());created.append('/etc/systemd/system/xray.service');remote_cmd('systemctl daemon-reload && systemctl start xray.service','start-owned-core')
 cmd([str(root/'driver'),'seed',str(root/'helper-input')],'original-identity-binding-B-prepare')
 for name in ['controller.db','secret.key','draft-request.json']:
  if name=='secret.key':continue
  shutil.move(root/'helper-input'/name,root/name)
 # Helper's canonical key input points to the new run key; copy before prepare is handled below.
 cmd([str(root/'driver'),'traffic-server',str(root/'helper-input')],'owned-traffic-server',bg=True)
 until(lambda:(root/'helper-input/traffic-endpoint.json').exists());traffic_port=json.loads((root/'helper-input/traffic-endpoint.json').read_text())['port']
 base='http://127.0.0.1:'+str(f['controller_port']);controller=start_controller('controller-initial')
 main={'id':f['client_id'],'uuid':f['vless_uuid']};denied={'id':f['denied_client_id'],'uuid':f['denied_uuid']};fixed={'kind':'fixed','first_reset_at':f['first_reset_at'],'interval_seconds':f['interval_seconds']}
 http('/api/v1/nodes/'+f['node_id']+'/traffic-policy','node-A-policy','PATCH',{'quota_bytes':f['node_quota_bytes'],'node_usage_mode':'outbound_only'})
 browser('save')
 for which in ['denied','empty','orphan']:
  id=f[which+'_client_id']
  if which!='denied':http('/api/v1/clients','create-'+which,'POST',{'id':id,'name':id,'email':id+'@proof.test','vless_uuid':str(uuid.uuid4()),'hy2_auth':id+'-auth','xray_user_stat_identity':id+'@stats.test'},200)
  http('/api/v1/clients/'+id+'/traffic-policy','plan-'+which,'PATCH',{'quota_bytes':f['quota_bytes'],'enabled':which!='denied','reset_policy':fixed})
 http('/api/v1/clients/'+f['orphan_client_id'],'delete-orphan','DELETE')
 http('/api/v1/nodes/'+f['node_id']+'/draft','normal-draft','PATCH',json.loads((root/'draft-request.json').read_text()))
 push=http('/api/v1/nodes/'+f['node_id']+'/push','normal-push','POST',{},202)['data'];task_id=push['id']
 def pushed():
  task=http('/api/v1/tasks/'+task_id,'push-task')['data']
  if task['status'] in ['failed','cancelled']:raise RuntimeError('normal Push failed')
  return task['status']=='succeeded'
 until(pushed,40);node_snapshot('after-normal-push')
 probe(main,f['probe_bytes'],'new-connection-before-depletion',True);probe(denied,f['probe_bytes'],'disabled-before',False)
 probe(main,f['deplete_bytes'],'real-core-depletion',True)
 def depleted():
  u=usage(f['client_id']);return bool(u) and u[0][3]+u[0][4]>=f['quota_bytes']
 until(depleted,45);time.sleep(4);probe(main,f['probe_bytes'],'new-connection-depleted',False)
 # Add an actual offline binding after normal Push. The normal original F12
 # still visits disabled and empty inbound associations without new policy rules.
 offline=http('/api/v1/nodes','create-offline','POST',{'alias':f['offline_node_id'],'host':'127.0.0.1','port':1,'credential':f['node_id']+'-credential'},200)['data']['ID'];save('actual-offline-node.json',{'id':offline})
 http('/api/v1/clients/'+f['client_id']+'/assign','bind-offline','POST',{'node_id':offline,'inbound_ids':[],'enabled':False})
 history={'node_id':f['historical_node_id'],'source':'explicit-history-fixture','node':None,'clients':[{'scope_id':f['client_id'],'uplink_total':f['historical_uplink'],'downlink_total':f['historical_downlink'],'cycle_usage':0,'updated_at':'2020-01-02T03:04:05.123456789Z'}],'inbounds':[],'outbounds':[]};save('history-input.json',history)
 cmd([str(root/'ingest-driver'),'ingest',str(root),str(root/'history-input.json')],'original-F11-history-before-due')
 history_before=read('SELECT * FROM client_contribution_watermarks WHERE node_id=? AND client_id=?',(f['historical_node_id'],f['client_id']));save('history-before.json',history_before)
 before=snapshot('before-first-cycle');node_db('node-before-first-cycle')
 until(lambda:complete(f['client_id'],f['first_reset_at']),max(30,(anchor-datetime.datetime.now(UTC)).total_seconds()+30))
 first=view(f['client_id'],'first-auto-cycle');empty=view(f['empty_client_id'],'first-empty');disabled=view(f['denied_client_id'],'first-disabled')
 assert first['last_cycle']['reset_at']==f['first_reset_at'] and first['last_cycle']['sync_error']['code']=='traffic.client_cycle_sync_failed'
 nodes=first['last_cycle']['sync']['nodes'];good=next(n for n in nodes if n['node_id']==f['node_id']);bad=next(n for n in nodes if n['node_id']==offline)
 assert good['received']['execution']=='complete' and bad['received'] is None and bad['transport_error']=='eligibility.transport_failed'
 assert empty['last_cycle']['usage_present']==False and usage(f['empty_client_id'])==[] and empty['last_cycle']['sync']['nodes']==[]
 assert read('SELECT last_reset_at FROM client_cycle_state WHERE client_id=?',(f['orphan_client_id'],))==[(None,)]
 probe(main,f['probe_bytes'],'new-connection-after-auto-cycle',True);probe(denied,f['probe_bytes'],'disabled-after-auto-cycle',False)
 assert read('SELECT * FROM client_contribution_watermarks WHERE node_id=? AND client_id=?',(f['historical_node_id'],f['client_id']))==history_before
 late={**history,'clients':[{**history['clients'][0],'uplink_total':f['historical_uplink']+f['late_uplink'],'downlink_total':f['historical_downlink']+f['late_downlink'],'updated_at':'2019-01-02T03:04:05.987654321Z'}]};save('late-input.json',late);before_late=usage(f['client_id'])
 cmd([str(root/'ingest-driver'),'ingest',str(root),str(root/'late-input.json')],'original-F11-late-after-due')
 late_usage=usage(f['client_id']);assert late_usage[0][3]>=before_late[0][3]+f['late_uplink'] and late_usage[0][4]>=before_late[0][4]+f['late_downlink'];late_mark=read('SELECT * FROM client_contribution_watermarks WHERE node_id=? AND client_id=?',(f['historical_node_id'],f['client_id']))
 assert late_mark[0][2:4]==(f['historical_uplink']+f['late_uplink'],f['historical_downlink']+f['late_downlink']) and late_mark[0][5]=='2019-01-02T03:04:05.987654321Z'
 original_cycle=view(f['client_id'],'after-late-cycle')
 cmd([str(root/'ingest-driver'),'ingest',str(root),str(root/'late-input.json')],'original-F11-duplicate-after-due');assert view(f['client_id'],'after-duplicate-cycle')['last_cycle']==original_cycle['last_cycle']
 time.sleep(2);assert usage(f['client_id'])[0][3]>=late_usage[0][3] and usage(f['client_id'])[0][4]>=late_usage[0][4]
 save('F11-history-late-order.json',{'before':history_before,'after':late_mark,'history_before_due':True,'late_after_due_survives_same_boundary':True,'late_usage':late_usage,'numbers':{'history':[f['historical_uplink'],f['historical_downlink']],'late':[f['late_uplink'],f['late_downlink']]}})
 after=snapshot('after-first-cycle');node_db('node-after-first-cycle');browser('read')
 save('first-chain.json',{'normal_Start_authority':True,'normal_F11_default_poll':True,'official_Core_new_connection_before_denied_after':True,'disabled_denied':True,'empty_null':True,'orphan_not_candidate':True,'same_cycle_mixed_Node_receipts':True})
 subprocess.run([str(repo/'tools/role-mailbox/role-mailbox'),'report','--role','WORKER-PM10-2050','--kind','checkpoint','--phase','normal-chain','--summary','Maple71 normal embeddedSPA/HTTP→真实Core耗尽拒绝→Start中央周期→原F12同次在线complete/离线transport_failed→新连接恢复及disabled仍拒绝已成立；继续失败/重启/纯读证明。','--evidence',str(root/'first-chain.json')],check=True,stdout=open(root/'checkpoint.stdout','w'))
 # Explicit UI close, quota-only and same recently closed content preserve progress.
 held=view(f['client_id'],'before-close');browser('close');closed=view(f['client_id'],'closed-cycle');assert closed['plan_id'] is None and closed['recent_plan_id']==held['plan_id'] and closed['last_reset_at']==held['last_reset_at']
 browser('quota');quota_view=view(f['client_id'],'quota-only-closed');assert quota_view=={**closed,'read_at':quota_view['read_at']}
 browser('resume');resumed=view(f['client_id'],'same-recent-resumed');assert resumed=={**held,'read_at':resumed['read_at']}
 manual=http('/api/v1/clients/'+f['client_id']+'/traffic/reset','manual-task','POST',{},202)['data'];manual_id=manual['id']
 def manual_done():return http('/api/v1/tasks/'+manual_id,'manual-task-read')['data']['status'] not in ['queued','running']
 until(manual_done,20);manual_view=view(f['client_id'],'manual-preserved-cycle');assert manual_view=={**resumed,'read_at':manual_view['read_at']}
 # Different future content has new progress while the old last_cycle stays historical.
 new_at=(datetime.datetime.now(UTC)+datetime.timedelta(seconds=8)).replace(microsecond=0).isoformat().replace('+00:00','Z');new_fixed={**fixed,'first_reset_at':new_at,'interval_seconds':f['interval_seconds']+7}
 http('/api/v1/clients/'+f['empty_client_id']+'/traffic-policy','different-plan','PATCH',{'reset_policy':new_fixed});changed=view(f['empty_client_id'],'different-plan-history')
 assert changed['last_reset_at'] is None and changed['last_cycle']['plan_id']!=changed['plan_id'] and changed['last_cycle']==empty['last_cycle']
 until(lambda:complete(f['empty_client_id'],new_at),18);view(f['empty_client_id'],'different-plan-complete')
 # Failed central transaction: trigger executes after the cycle UPDATE and
 # aborts the following progress UPDATE. No automatic state is seeded.
 positive={**late,'clients':[{**late['clients'][0],'uplink_total':f['historical_uplink']+2*f['late_uplink'],'downlink_total':f['historical_downlink']+2*f['late_downlink']}]};save('pre-rollback-F11-input.json',positive);cmd([str(root/'ingest-driver'),'ingest',str(root),str(root/'pre-rollback-F11-input.json')],'original-F11-positive-before-rollback');assert usage(f['client_id'])[0][3]+usage(f['client_id'])[0][4]>0
 fail_at=(datetime.datetime.now(UTC)+datetime.timedelta(seconds=5)).replace(microsecond=0).isoformat().replace('+00:00','Z');fail_fixed={**fixed,'first_reset_at':fail_at}
 http('/api/v1/clients/'+f['client_id']+'/traffic-policy','rollback-plan','PATCH',{'reset_policy':fail_fixed});before_fail=usage(f['client_id']);before_state=read('SELECT progress_plan_id,next_reset_at,last_reset_at,last_committed_at,last_cycle FROM client_cycle_state WHERE client_id=?',(f['client_id'],));save('rollback-before.json',{'usage':before_fail,'state':before_state})
 sql("CREATE TRIGGER proof_cycle_abort BEFORE UPDATE ON client_cycle_state WHEN NEW.client_id="+repr(f['client_id'])+" AND NEW.last_reset_at IS NOT OLD.last_reset_at BEGIN SELECT CASE WHEN (SELECT cycle_uplink+cycle_downlink FROM client_traffic_usage WHERE client_id=NEW.client_id)=0 THEN RAISE(ABORT,'proof-after-cycle-update') ELSE RAISE(ABORT,'proof-cycle-not-updated') END; END;",'rollback-trigger')
 until(lambda:(lambda row:bool(row and row[0][0] and json.loads(row[0][0])['phase']=='reset' and json.loads(row[0][0])['reset_at']==fail_at))(read('SELECT last_failure FROM client_cycle_state WHERE client_id=?',(f['client_id'],))),15)
 failed=view(f['client_id'],'rollback-result');assert failed['last_failure']['phase']=='reset' and failed['last_failure']['reset_committed']==False
 assert read('SELECT progress_plan_id,next_reset_at,last_reset_at,last_committed_at,last_cycle FROM client_cycle_state WHERE client_id=?',(f['client_id'],))==before_state
 # Poll may add real late traffic; the previously committed cycle never drops.
 assert usage(f['client_id'])[0][3]>=before_fail[0][3] and usage(f['client_id'])[0][4]>=before_fail[0][4]
 stop_controller(controller,'stop-after-rollback');assert 'proof-after-cycle-update' in (root/'controller-initial.stderr').read_text();snapshot('rollback-after');sql('DROP TRIGGER proof_cycle_abort;','remove-rollback-trigger')
 # Receipt persistence failure after real commit/F12. Keep the first receipt
 # unknown across an ordinary F12 and same-key normal restart.
 sql("CREATE TRIGGER proof_receipt_abort BEFORE UPDATE ON client_cycle_state WHEN NEW.client_id="+repr(f['client_id'])+" AND NEW.last_cycle IS NOT OLD.last_cycle AND json_extract(NEW.last_cycle,'$.sync_recorded_at') IS NOT NULL BEGIN SELECT RAISE(ABORT,'proof-receipt-persist-failed'); END;",'receipt-trigger')
 controller=start_controller('controller-receipt-failure')
 def receipt_failed():
  row=read('SELECT last_failure FROM client_cycle_state WHERE client_id=?',(f['client_id'],));return row and row[0][0] and json.loads(row[0][0])['phase']=='receipt'
 until(receipt_failed,20);pending=view(f['client_id'],'receipt-failed');assert pending['last_cycle']['reset_at']==fail_at and pending['last_cycle']['sync'] is None and pending['last_cycle']['sync_recorded_at'] is None and pending['last_failure']['reset_committed']==True
 http('/api/v1/clients/'+f['client_id']+'/traffic-policy','ordinary-F12-after-receipt-failure','PATCH',{'quota_bytes':f['quota_bytes']});same_pending=view(f['client_id'],'ordinary-F12-unknown');assert same_pending=={**pending,'read_at':same_pending['read_at']}
 stop_controller(controller,'stop-after-receipt-failure');assert 'proof-receipt-persist-failed' in (root/'controller-receipt-failure.stderr').read_text();sql('DROP TRIGGER proof_receipt_abort;','remove-receipt-trigger')
 controller=start_controller('controller-normal-reopen',True);reopen=view(f['client_id'],'normal-samekey-reopen');assert reopen=={**pending,'read_at':reopen['read_at']};browser('reopen');stop_controller(controller,'stop-normal-reopen')
 # Missed boundaries: leave the normal process stopped across two intervals,
 # then its immediate Start check commits only the latest logical boundary.
 wait_at(datetime.datetime.fromisoformat(fail_at.replace('Z','+00:00'))+datetime.timedelta(seconds=2*f['interval_seconds']+3))
 controller=start_controller('controller-missed');now=datetime.datetime.now(UTC);origin=datetime.datetime.fromisoformat(fail_at.replace('Z','+00:00'));latest=origin+datetime.timedelta(seconds=int((now-origin).total_seconds()//f['interval_seconds'])*f['interval_seconds']);latest_text=latest.isoformat().replace('+00:00','Z')
 until(lambda:complete(f['client_id'],latest_text),20);missed=view(f['client_id'],'missed-only-latest');assert missed['next_reset_at']==(latest+datetime.timedelta(seconds=f['interval_seconds'])).isoformat().replace('+00:00','Z')
 # Original real Node poll after reset creates a new current-cycle delta.
 probe(main,f['probe_bytes'],'real-new-delta-after-missed',True);until(lambda:bool(usage(f['client_id'])) and usage(f['client_id'])[0][3]+usage(f['client_id'])[0][4]>0,40)
 delta=usage(f['client_id']);boundary=view(f['client_id'],'repeat-boundary');time.sleep(2);repeat=view(f['client_id'],'repeat-boundary-later');assert repeat['last_cycle']==boundary['last_cycle'] and usage(f['client_id'])[0][3]>=delta[0][3] and usage(f['client_id'])[0][4]>=delta[0][4]
 # GETs have only query traces; loop and default polling are classified by
 # their real call stacks. No quieting of either background driver is needed.
 t0=len(traces());browser('read');http('/api/v1/clients/'+f['client_id']+'/traffic/cycle','bodyless-GET','GET');slice_=traces()[t0:]
 get_events=[e for e in slice_ if any('ClientCycleHandler' in x for x in e['stack'])];assert get_events and all(e['kind']=='sql-query' for e in get_events)
 save('GET-vs-loop-vs-poll.json',{'GET':get_events,'loop':[e for e in traces() if any('ClientCycleService' in x for x in e['stack'])],'poll':[e for e in traces() if any('Poll' in x for x in e['stack'])]})
 # Actual SQL500 and recovery in a new normal browser. Corrupt only the owned
 # receipt field; retain the exact original raw bytes, then restore them.
 old_raw=read('SELECT last_cycle FROM client_cycle_state WHERE client_id=?',(f['client_id'],))[0][0];save('parse-original.json',{'last_cycle':old_raw})
 with sqlite3.connect(root/'controller.db') as db:db.execute('UPDATE client_cycle_state SET last_cycle=? WHERE client_id=?',('!',f['client_id']));db.commit()
 http('/api/v1/clients/'+f['client_id']+'/traffic/cycle','real-parse500',expected=500);browser('read-fail')
 with sqlite3.connect(root/'controller.db') as db:db.execute('UPDATE client_cycle_state SET last_cycle=? WHERE client_id=?',(old_raw,f['client_id']));db.commit()
 view(f['client_id'],'real-parse-recovered');browser('read');stop_controller(controller,'stop-final-controller')
 snapshot('final-DB');cmd(['python3',str(repo/'tools/client-observation-proof/db.py'),str(root),'raw'],'persist-normal-raw')
 node_snapshot('final-node-snapshot');node_db('final-node-db');success=True
 save('result.json',{'success':True,'input':str(root/'input.json'),'oracle':str(root/'oracle.json'),'normal_real_chain':True,'rollback':True,'receipt_unknown_reopen':True,'different_plan_history':True,'same_recent_restore':True,'missed_latest':True,'GET_query_only':True,'limitations':['Clock rollback uses the one targeted injected-clock test; VM clocks are never modified. Historical/late F11 uses explicitly prepared JSON into the original repository, while real Core traffic uses the normal poll/SSH chain.','The trace binary uses read-only observation overlay; same-key reopening also uses the normal binary.']})
except BaseException as e:
 save('failure.json',{'type':type(e).__name__,'message':str(e),'success':False});raise
finally:
 for name,proc,out,err,entry in reversed(processes):
  if proc.poll() is None:
   proc.terminate()
   try:proc.wait(timeout=15)
   except subprocess.TimeoutExpired:proc.kill();proc.wait()
  entry['exit']=proc.returncode;out.close();err.close()
 save('executions.json',executions)
 if ssh is not None:
  try:
   if created:remote_cmd('systemctl stop xray.service','release-owned-core',False)
   stop_agent()
   if remote:
    with ssh.open_sftp() as s:
     for name in ['agent.log','var/state.db']:
      if exists(remote+'/'+name):s.get(remote+'/'+name,str(root/('remote-'+name.replace('/','-'))))
   if remote:
    archive=remote_cmd('tar -cf - --exclude=bin -C '+remote+' .','preserve-owned-remote-materials',False);(root/'remote-materials.tar').write_bytes(archive)
    remote_cmd('python3 -c '+shlex.quote('import shutil;shutil.rmtree('+repr(remote)+')'),'release-owned-isolated-runtime',False)
   for path in reversed(created):remote_cmd('rm -f '+shlex.quote(path),'release-'+path.rsplit('/',1)[1],False)
   if created:remote_cmd('systemctl daemon-reload','release-systemd',False)
   if inbox_owned:remote_cmd('rm -rf /var/lib/xui/inbox','release-owned-inbox',False)
   after_preserved=remote_cmd('find /etc/xui /var/lib/xui -type f -exec sha256sum {} +','preserved-after')
   assert sorted(after_preserved.decode().splitlines())==sorted(preserved.decode().splitlines()),'original files changed'
   remote_cmd('ps -eo pid,user,comm; sha256sum /etc/xui/agent/config.json /etc/xui/preserved-core.json /var/lib/xui/state.db /var/lib/xui/preserved-ledger-restriction.json /var/lib/xui/preserved-identity.json','released-fresh')
   save('release.json',{'VM':'10.1.2.22','own_local_processes_stopped':True,'own_Agent_Core_stopped':True,'five_originals_and_old_key_preserved':True,'original_file_hash_sets_equal':True,'remote_isolated_runtime_removed':remote,'materials_preserved':str(root),'released_to_PM':success,'success':success})
  finally:ssh.close()
