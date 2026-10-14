"""Normal embedded UI / original SSH CLI / user VM Agent and official Core proof."""
import argparse,base64,datetime,hashlib,json,os,pathlib,shlex,shutil,socket,sqlite3,subprocess,time,urllib.request,uuid
import paramiko
os.umask(0o077)
P=argparse.ArgumentParser();P.add_argument('--input',required=True);P.add_argument('--root',required=True);P.add_argument('--core',required=True);P.add_argument('--browser',required=True);P.add_argument('--go',default='/usr/local/go/bin/go');a=P.parse_args()
repo=pathlib.Path(__file__).resolve().parents[2];root=pathlib.Path(a.root).resolve();root.mkdir(mode=0o700)
assert str(root).startswith('/work/xui/.local/pm10-node-a-auto-cycle-2048/'), 'use the task-owned material root'
source=pathlib.Path(__file__).parent;executions=[];processes=[];ssh=None;remote=None;agent_pid=None;created=[];inbox_owned=False
def save(name,v): (root/name).write_text(json.dumps(v,indent=2,ensure_ascii=False)+'\n')
def cmd(args,name,env=None,bg=False):
 log=open(root/(name+'.log'),'wb');p=subprocess.Popen(args,cwd=repo,env={**os.environ,'PATH':'/usr/local/go/bin:/usr/local/bin:'+os.environ['PATH'],**(env or {})},stdout=log,stderr=log)
 if bg:processes.append((name,p,log));executions.append({'name':name,'pid':p.pid,'started_at':datetime.datetime.now(datetime.timezone.utc).isoformat()});save('executions.json',executions);return p
 code=p.wait();log.close();executions.append({'argv':args,'exit':code,'name':name});save('executions.json',executions)
 if code:raise RuntimeError(f'{name}: exit {code}; see original log')
def remote_cmd(command,name,check=True,stdin=None):
 stream,out,err=ssh.exec_command(command)
 if stdin is not None:stream.write(stdin);stream.flush()
 stream.channel.shutdown_write()
 stdout=out.read();stderr=err.read();code=out.channel.recv_exit_status();(root/(name+'.stdout')).write_bytes(stdout);(root/(name+'.stderr')).write_bytes(stderr);executions.append({'remote_command':command,'exit':code,'name':name});save('executions.json',executions)
 if check and code:raise RuntimeError(f'{name}: remote exit {code}')
 return stdout

def upload_bytes(path,data,mode=0o600):
 with ssh.open_sftp() as s:
  with s.file(path,'wb') as f:f.write(data)
  s.chmod(path,mode)
def remote_exists(path):
 with ssh.open_sftp() as s:
  try:s.stat(path);return True
  except FileNotFoundError:return False
def until(fn,seconds=15):
 deadline=time.time()+seconds
 while time.time()<deadline:
  if fn():return
  time.sleep(.2)
 raise RuntimeError('condition deadline')
def get(path,method='GET',data=None):
 request=urllib.request.Request(base+path,data=None if data is None else json.dumps(data).encode(),method=method,headers={'Content-Type':'application/json'})
 with urllib.request.urlopen(request,timeout=15) as r:return json.load(r)
def browser(action):cmd(['/usr/local/bin/node',str(source/'browser.mjs'),str(root),base,action,a.browser],'browser-'+action)
def node_snapshot(name):
 raw=remote_cmd('/usr/local/bin/xnode snapshot --json',name);v=json.loads(raw);assert v['ok'];return v['data']
def counter(name):
 raw=remote_cmd('python3 -c '+shlex.quote("import sqlite3,json;d=sqlite3.connect("+repr(remote+'/var/state.db')+");print(json.dumps({'counters':d.execute('SELECT * FROM traffic_counters ORDER BY scope_type,scope_id').fetchall(),'meta':d.execute('SELECT key,value FROM node_meta ORDER BY key').fetchall()}))"),name);return json.loads(raw)
def node_sql(sql,name):
 script="import sqlite3;d=sqlite3.connect("+repr(remote+'/var/state.db')+");d.executescript("+repr(sql)+");d.close()"
 remote_cmd('python3 -c '+shlex.quote(script),name)
def node_usage(value):return next(row[4] for row in value['counters'] if row[:2]==['node',f['node_id']])
def meta(value,key):return dict(value['meta']).get(key)
def stop_agent(name):
 global agent_pid
 pid=agent_pid;remote_cmd('kill -TERM '+str(pid),name+'-signal')
 # The shell-launched process may remain a zombie until init reaps it.
 script="import pathlib,time,json;pid="+str(pid)+";p=pathlib.Path('/proc')/str(pid)/'stat'\nfor _ in range(100):\n if not p.exists() or p.read_text().split()[2]=='Z':break\n time.sleep(.05)\nelse:raise RuntimeError('Agent did not exit')\nprint(json.dumps({'pid':pid,'stopped':True,'observed_at':time.time()}))"
 remote_cmd('python3 -c '+shlex.quote(script),name+'-wait');agent_pid=None
def start_agent(name):
 global agent_pid
 remote_cmd('nohup unshare --mount --propagation private '+remote+'/start-agent >>'+remote+'/agent.log 2>&1 </dev/null & echo $! >'+remote+'/agent.pid',name)
 agent_pid=int(remote_cmd('cat '+remote+'/agent.pid',name+'-pid').strip());until(lambda:remote_exists(remote+'/agent.sock'))
 wrapper='#!/bin/sh\nexec nsenter -t '+str(agent_pid)+' -m -- '+shlex.quote(remote+'/bin/xnode')+' "$@"\n';upload_bytes('/usr/local/bin/xnode',wrapper.encode(),0o755)
def wait_at(boundary):
 while datetime.datetime.now(datetime.timezone.utc)<boundary:time.sleep(.5)
def traces(offset=0):
 path=root/'trace.jsonl'
 return [json.loads(line) for line in path.read_text().splitlines()[offset:] if line]
def cycle(name):
 v=node_snapshot(name)['node_a_cycle'];assert v['error'] is None;return v['value']
def probe(client,size,name,allowed):
 args=[str(root/'driver'),'probe',str(root),profile['host'],str(f['inbound_port']),client['uuid'],f['traffic_target'],str(traffic_port),str(size)]
 p=subprocess.run(args,cwd=repo,capture_output=True);(root/(name+'.stdout')).write_bytes(p.stdout);(root/(name+'.stderr')).write_bytes(p.stderr);executions.append({'argv':args,'exit':p.returncode,'name':name});save('executions.json',executions)
 assert (p.returncode==0)==allowed,(name,p.stdout.decode())
 if allowed:assert ('bytes='+str(size)+' ') in p.stdout.decode()
def db_snapshot(name):
 cmd(['python3',str(repo/'tools/client-observation-proof/db.py'),str(root),'snapshot',str(root/(name+'.json'))],'db-'+name)
 return json.loads((root/(name+'.json')).read_text())
def stop_controller(p):
 requested=datetime.datetime.now(datetime.timezone.utc).isoformat();p.terminate();code=p.wait(timeout=15)
 executions.append({'name':'stop-controller','pid':p.pid,'exit':code,'requested_at':requested,'exited_at':datetime.datetime.now(datetime.timezone.utc).isoformat()});save('executions.json',executions)
 assert code==0

def start_controller(name):
 p=cmd([str(root/'xpanel-controller')],name,env={'XUI_CONTROLLER_DB_PATH':str(root/'controller.db'),'XUI_CONTROLLER_SECRET_KEY_FILE':str(root/'secret.key'),'XUI_CONTROLLER_HTTP_BIND_ADDRESS':'127.0.0.1','XUI_CONTROLLER_HTTP_PORT':str(controller_port),'XUI_CONTROLLER_HTTPS_ENABLED':'false','XUI_OBSERVATION_PROOF_TRACE':str(root/'trace.jsonl')},bg=True)
 until(lambda:ready(base+'/nodes'));return p

def ready(url):
 try:
  with urllib.request.urlopen(url,timeout=1) as r:return r.status==200
 except Exception:return False
try:
 shutil.copytree(source,root/'entry-source',ignore=shutil.ignore_patterns('__pycache__'));save('source-hashes.json',{str(p.relative_to(repo)):hashlib.sha256(p.read_bytes()).hexdigest() for p in source.iterdir() if p.is_file()})
 print('Build normal production binaries and SPA before materializing input.',flush=True)
 cmd([a.go,'build','-o',str(root/'driver'),'./tools/node-a-cycle-proof'],'build-driver')
 cmd([a.go,'build','-o',str(root/'xnode'),'./cmd/xnode'],'build-cli')
 cmd([a.go,'build','-o',str(root/'xnode-agent'),'./cmd/xnode-agent'],'build-agent')
 cmd(['npm','run','build','--prefix','web'],'web-build');shutil.copytree(repo/'web/dist',repo/'internal/controller/app/spa/dist',dirs_exist_ok=True)
 cmd([a.go,'build','-o',str(root/'xpanel-controller'),'./cmd/xpanel-controller'],'normal-build')
 save('binary-hashes.json',{name:hashlib.sha256((root/name).read_bytes()).hexdigest() for name in ['driver','xnode','xnode-agent','xpanel-controller']});save('official-core.json',{'path':a.core,'sha256':hashlib.sha256(pathlib.Path(a.core).read_bytes()).hexdigest(),'version':subprocess.check_output([a.core,'version'],text=True)})
 # Reuse the existing behavior-preserving SQL/SSH observer, never replace a provider.
 cmd(['python3',str(repo/'tools/client-observation-proof/observe.py'),str(root/'overlay')],'observe-overlay')
 cmd([a.go,'build','-overlay',str(root/'overlay/overlay.json'),'-o',str(root/'xpanel-observed'),'./cmd/xpanel-controller'],'observed-build')
 shutil.copyfile(root/'xpanel-controller',root/'xpanel-normal');shutil.copyfile(root/'xpanel-observed',root/'xpanel-controller')
 f=json.loads(pathlib.Path(a.input).read_text());save('input-template.json',f)
 now=datetime.datetime.now(datetime.timezone.utc).replace(microsecond=0)
 anchor=datetime.datetime.fromisoformat(f['first_reset_at'].replace('Z','+00:00')) if 'first_reset_at' in f else now+datetime.timedelta(seconds=f.pop('first_reset_offset_seconds'))
 f['first_reset_at']=anchor.isoformat().replace('+00:00','Z')
 for c in f['clients']:
  if 'expires_before_first_seconds' in c:c['expires_at']=(anchor-datetime.timedelta(seconds=c.pop('expires_before_first_seconds'))).isoformat().replace('+00:00','Z')
 remote='/tmp/xui-node-a-cycle-'+uuid.uuid4().hex[:10];f['remote_root']=remote;save('input.json',f)
 save('oracle.json',{'input_sha256':hashlib.sha256((root/'input.json').read_bytes()).hexdigest(),'anchor':f['first_reset_at'],'interval_seconds':f['interval_seconds'],'after_A_exhausted':[False,False,False],'after_first_boundary':[True,False,False],'latest_due_rule':'anchor + floor((now-anchor)/interval)*interval','manual_moves_next':False,'same_boundary_clears_new_usage':False,'counter_progress_atomic':True,'saved_before_business_actions':True})
 (root/'secret.key').write_text(base64.b64encode(os.urandom(32)).decode()+'\n')
 profile=json.loads(pathlib.Path('/work/xui/.local/user-resources/node-test-vm-20261012.json').read_text());ssh=paramiko.SSHClient();ssh.set_missing_host_key_policy(paramiko.AutoAddPolicy());ssh.connect(profile['host'],port=profile.get('ssh_port') or 22,username=profile['username'],password=profile['password'])
 remote_cmd("test ! -e /etc/systemd/system/xray.service && test ! -e /etc/systemd/system/xnode-agent.service && test ! -e /usr/local/bin/xnode && test ! -e /var/lib/xui/inbox",'owned-path-preconditions');inbox_owned=True
 preserved=remote_cmd('find /etc/xui /var/lib/xui -type f -exec sha256sum {} +','preserved-before')
 tar=remote_cmd('tar -cf - /etc/xui /var/lib/xui','preserved-before-tar');(root/'preserved-before.tar').write_bytes(tar)
 remote_cmd('mkdir -p '+shlex.quote(remote)+'/bin '+shlex.quote(remote)+'/var '+shlex.quote(remote)+'/agent','remote-dirs')
 with ssh.open_sftp() as s:
  for name,path in [('driver',root/'driver'),('xnode',root/'xnode'),('xnode-agent',root/'xnode-agent'),('xray',pathlib.Path(a.core))]:s.put(str(path),remote+'/bin/'+name);s.chmod(remote+'/bin/'+name,0o755)
 upload_bytes(remote+'/input.json',(root/'input.json').read_bytes())
 remote_cmd(remote+'/bin/driver init-node '+remote,'real-init-node')
 cfg={'traffic_interval':'1s','state_db_path':remote+'/var/state.db','ipc_socket_path':remote+'/agent.sock','core':{'type':'xray','api_address':f['api_address']}}
 upload_bytes(remote+'/agent/config.json',json.dumps(cfg).encode())
 upload_bytes(remote+'/var/active.json',b'{"outbounds":[{"tag":"prepared-direct","protocol":"freedom"}]}')
 # Canonical Agent config is mounted only inside the test Agent namespace.
 script='#!/bin/sh\nmount --bind '+shlex.quote(remote+'/agent')+' /etc/xui/agent\nexec '+shlex.quote(remote+'/bin/xnode-agent')+'\n'
 upload_bytes(remote+'/start-agent',script.encode(),0o755)
 remote_cmd('nohup unshare --mount --propagation private '+remote+'/start-agent >'+remote+'/agent.log 2>&1 </dev/null & echo $! >'+remote+'/agent.pid','start-agent')
 agent_pid=int(remote_cmd('cat '+remote+'/agent.pid','agent-pid').strip());until(lambda:remote_exists(remote+'/agent.sock'))
 wrapper='#!/bin/sh\nexec nsenter -t '+str(agent_pid)+' -m -- '+shlex.quote(remote+'/bin/xnode')+' "$@"\n';upload_bytes('/usr/local/bin/xnode',wrapper.encode(),0o755);created.append('/usr/local/bin/xnode')
 unit='[Unit]\nDescription=XUI cycle proof owned Core\n[Service]\nType=simple\nExecStart=/usr/bin/env -u xray.location.confdir -u XRAY_LOCATION_CONFDIR -- '+remote+'/bin/xray run -config '+remote+'/var/active.json\n'
 upload_bytes('/etc/systemd/system/xray.service',unit.encode());created.append('/etc/systemd/system/xray.service');remote_cmd('systemctl daemon-reload','daemon-reload');remote_cmd('systemctl start xray.service','start-initial-core');remote_cmd(remote+'/bin/driver binding','original-loaded-binding')
 cmd([str(root/'driver'),'seed',str(root)],'seed-identity-binding-B-fixtures')
 traffic=cmd([str(root/'driver'),'traffic-server',str(root)],'traffic-server',bg=True);until(lambda:(root/'traffic-endpoint.json').exists());traffic_port=json.loads((root/'traffic-endpoint.json').read_text())['port']
 with socket.socket() as s:s.bind(('127.0.0.1',0));controller_port=s.getsockname()[1]
 base='http://127.0.0.1:'+str(controller_port);save('controller-endpoint.json',{'base':base})
 controller=start_controller('controller-first')
 print('Normal UI creates explicit plan; original Push establishes live source.',flush=True);browser('save');received=cycle('node-received');assert received['reset_policy']['first_reset_at']==f['first_reset_at'];assert received['last_reset_at'] is None
 path='/api/v1/nodes/'+f['node_id'];draft=json.loads((root/'draft-request.json').read_text());save('draft-response.json',get(path+'/draft','PATCH',draft));task=get(path+'/push','POST',{})['data']['id']
 result={}
 def pushed():
  global result
  result=get('/api/v1/tasks/'+task);return result['data']['status'] in ('succeeded','failed')
 until(pushed,30);save('push-result.json',result);assert result['data']['status']=='succeeded',result
 probe(f['clients'][0],f['probe_bytes'],'before-depletion-open',True)
 stop_controller(controller)
 print('Controller offline; real official-Core traffic exhausts A.',flush=True)
 probe(f['clients'][0],f['deplete_bytes'],'deplete-A',True);time.sleep(4)
 for i,c in enumerate(f['clients']):probe(c,f['probe_bytes'],'exhausted-'+str(i),False)
 save('exhausted-node.json',counter('exhausted-counter'))
 print('Waiting for first literal UTC boundary '+f['first_reset_at'],flush=True)
 while datetime.datetime.now(datetime.timezone.utc)<anchor+datetime.timedelta(seconds=3):time.sleep(1)
 first=cycle('first-boundary');assert first['last_reset_at']==f['first_reset_at'];assert first['execution']=='complete',first
 for i,c in enumerate(f['clients']):probe(c,f['probe_bytes'],'after-boundary-'+str(i),i==0)
 save('first-boundary-counter.json',counter('first-counter'))
 save('first-checkpoint.json',{'ui_plan':received,'offline_due':first,'actual_core_controls':{'open':True,'denied':False,'expiry':False},'remaining':['same-boundary/quota/manual/restart/latest','default-poller/same-key-reopen','rollback/committed-unavailable','release-bytes'],'run':str(root)})
 print('FIRST_REAL_INTEGRATION_CHECKPOINT '+str(root/'first-checkpoint.json'),flush=True)

 # Same-boundary new official-Core usage survives repeated sync/ticks/restart.
 probe(f['clients'][0],f['probe_bytes'],'same-boundary-new-usage',True);time.sleep(2)
 fresh=counter('fresh-usage');assert node_usage(fresh)>0
 controller=start_controller('controller-restored');browser('quota');assert cycle('quota-preserved')['last_reset_at']==first['last_reset_at']
 browser('disable');disabled=cycle('disabled');assert disabled['reset_policy'] is None and disabled['next_reset_at'] is None
 before_resume=counter('before-resume');browser('resume');resumed=cycle('resumed');assert resumed['last_reset_at']==first['last_reset_at'];assert node_usage(counter('after-resume'))>=node_usage(before_resume)
 stop_agent('same-boundary-stop');start_agent('same-boundary-restart');time.sleep(3)
 assert cycle('restart-preserved')['last_reset_at']==first['last_reset_at'];assert node_usage(counter('restart-usage'))>=node_usage(fresh)
 manual=remote_cmd('/usr/local/bin/xnode traffic reset --json','manual-reset',stdin=json.dumps({'node_id':f['node_id']}));manual=json.loads(manual)['data'];assert manual['reset_committed'];assert cycle('manual-plan')['next_reset_at']==resumed['next_reset_at']
 manual_state=counter('manual-counter');assert meta(manual_state,'traffic.node_cycle_epoch')==manual['reset_epoch']
 # Default polling saves its actual original raw BLOB; GETs use that record.
 until(lambda:bool(get(path)['data']['observation']) and get(path)['data']['observation']['node_a_cycle']['value']['last_reset_at']==first['last_reset_at'],45)
 cmd(['python3',str(repo/'tools/client-observation-proof/db.py'),str(root),'raw'],'persist-default-raw')
 before_get=db_snapshot('before-get');offset=len(traces());browser('details');events=traces(offset);after_get=db_snapshot('after-get')
 get_events=[v for v in events if any('NodeGetHandler' in x or 'HandleGetNode' in x or 'NodeHandler' in x for x in v['stack'])];poll_events=[v for v in events if any('PollNode' in x for x in v['stack'])]
 assert get_events and all(v['kind']=='sql-query' and v['statement'].lstrip().upper().startswith('SELECT') for v in get_events)
 assert any(v['kind']=='ssh-run' for v in poll_events) or any(any('PollNode' in x for x in v['stack']) for v in traces())
 if before_get!=after_get:assert poll_events,'state changed without independent default polling'
 save('get-vs-default-poller.json',{'get_events':get_events,'independent_poll_events':poll_events,'same_persistent_state':before_get==after_get,'get_sql_writes':0,'get_ssh_runs':0})
 stop_controller(controller);before_reopen=sqlite3.connect(root/'controller.db').execute('SELECT raw FROM node_observations WHERE node_id=?',(f['node_id'],)).fetchone()[0]
 controller=start_controller('same-key-new-controller');browser('reopen');assert (root/'secret.key').exists();save('same-key-new-process.json',{'controller_pid':controller.pid,'same_db':str(root/'controller.db'),'same_key_sha256':hashlib.sha256((root/'secret.key').read_bytes()).hexdigest(),'saved_raw_sha256':hashlib.sha256(before_reopen).hexdigest(),'new_browser':True});stop_controller(controller)
 # Stop the only Agent across several literal boundaries. Trigger inspects the
 # already-updated real counter and aborts the later progress write.
 probe(f['clients'][0],f['probe_bytes'],'pre-rollback-real-usage',True);time.sleep(2);stop_agent('missed-boundaries-stop');before_failure=counter('before-rollback');assert node_usage(before_failure)>0
 node_sql("CREATE TRIGGER proof_cycle_rollback BEFORE UPDATE ON node_meta WHEN NEW.key='traffic.node_a_cycle' AND json_extract(NEW.value,'$.last_reset_at') IS NOT json_extract(OLD.value,'$.last_reset_at') BEGIN SELECT CASE WHEN (SELECT cycle_usage FROM traffic_counters WHERE scope_type='node' AND scope_id='"+f['node_id']+"')=0 THEN RAISE(ABORT,'proof-after-real-counter-update') ELSE RAISE(ABORT,'proof-counter-not-updated') END; END;",'install-real-progress-failure')
 latest_at=anchor+datetime.timedelta(seconds=3*f['interval_seconds']+3);wait_at(latest_at);start_agent('rollback-agent-start');time.sleep(3)
 stop_agent('rollback-observed-stop')
 rollback=counter('rollback-state');assert rollback['counters']==before_failure['counters'];assert meta(rollback,'traffic.node_a_cycle')==meta(before_failure,'traffic.node_a_cycle')
 log=remote_cmd('tail -15 '+remote+'/agent.log','rollback-original-error');assert b'proof-after-real-counter-update' in log
 node_sql('DROP TRIGGER proof_cycle_rollback;','release-progress-trigger');start_agent('latest-agent-start');time.sleep(3)
 latest=cycle('latest-due');now=datetime.datetime.now(datetime.timezone.utc);expected=anchor+datetime.timedelta(seconds=int((now-anchor).total_seconds())//f['interval_seconds']*f['interval_seconds']);assert latest['last_reset_at']==expected.isoformat().replace('+00:00','Z');assert meta(counter('latest-counter'),'traffic.node_cycle_epoch')==manual['reset_epoch']
 probe(f['clients'][0],f['probe_bytes'],'post-latest-new-usage',True);time.sleep(2)
 # Removing only this run's retained source causes a true source failure;
 # official Core remains live and can create new usage while execution lacks it.
 source_dir=remote+'/var/state.db.bundles';remote_cmd('mv '+source_dir+' '+source_dir+'.proof-held','hold-own-source')
 unavailable_boundary=datetime.datetime.fromisoformat(latest['next_reset_at'].replace('Z','+00:00'));wait_at(unavailable_boundary+datetime.timedelta(seconds=3))
 unavailable=cycle('committed-unavailable');assert unavailable['last_reset_at']==unavailable_boundary.isoformat().replace('+00:00','Z');assert unavailable['last_committed_at'] is not None and unavailable['execution']=='unavailable' and unavailable['failure_phase']=='source'
 probe(f['clients'][0],f['probe_bytes'],'unavailable-real-new-traffic',True)
 stop_agent('unavailable-stop');remote_cmd('mv '+source_dir+'.proof-held '+source_dir,'restore-own-source');start_agent('unavailable-restart');time.sleep(3)
 probe(f['clients'][0],f['probe_bytes'],'restored-window-real-new-traffic',True);time.sleep(2);new=counter('unavailable-new-usage');assert node_usage(new)>0;assert cycle('unavailable-outcome-retained')['execution']=='unavailable';time.sleep(2);assert node_usage(counter('same-boundary-final'))>=node_usage(new)
 stop_agent('final-same-boundary-stop');start_agent('final-same-boundary-restart');time.sleep(3);assert node_usage(counter('final-restart-usage'))>=node_usage(new);assert cycle('final-restart-outcome')['execution']=='unavailable'
 save('result.json',{'normal_ui_received_offline_core':True,'same_boundary_new_usage_retained':True,'quota_close_resume_retains_progress':True,'manual_epoch_next_preserved':True,'default_raw_and_readonly_details':True,'same_key_new_controller_browser':True,'real_counter_then_progress_rollback':True,'missed_boundaries_latest_only':True,'committed_unavailable_separate':True,'remaining':[]})
 print('FULL_CONTRACT_PROOF_COMPLETE '+str(root/'result.json'),flush=True)

finally:
 for name,p,log in reversed(processes):
  if p.poll() is None:p.terminate();p.wait(timeout=15)
  log.close();executions.append({'name':name,'exit':p.returncode,'stopped':True})
 if ssh:
  if agent_pid:stop_agent('release-owned-agent')
  if '/etc/systemd/system/xray.service' in created:remote_cmd('systemctl stop xray.service','stop-owned-core',False)
  if remote:
   remote_cmd('cat '+remote+'/agent.log','agent-original-log',False)
   for filename in ['state.db','state.db-wal','state.db-shm']:
    try:
     with ssh.open_sftp() as s:s.get(remote+'/var/'+filename,str(root/('node-'+filename)))
    except FileNotFoundError:pass
  for path in created:remote_cmd('rm -- '+shlex.quote(path),'remove-owned-'+path.rsplit('/',1)[-1],False)
  if created:remote_cmd('systemctl daemon-reload','release-daemon-reload',False)
  # Production Push uploads are this run's temporary files; preserve all prior bytes.
  if inbox_owned:remote_cmd('rm -rf /var/lib/xui/inbox','remove-owned-inbox',False)
  if remote:remote_cmd('rm -rf -- '+shlex.quote(remote),'remove-owned-runtime',False)
  after=remote_cmd('find /etc/xui /var/lib/xui -type f -exec sha256sum {} +','preserved-after',False)
  if 'preserved' in globals():assert sorted(after.splitlines())==sorted(preserved.splitlines()),'preserved bytes changed'
  ssh.close();save('release.json',{'owned_agent_stopped':True,'owned_core_stopped':True,'temporary_runtime_removed':remote,'original_hashes_equal':True})
 save('executions.json',executions)
