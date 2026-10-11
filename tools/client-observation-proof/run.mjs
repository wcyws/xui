import assert from 'node:assert/strict';
import {spawn} from 'node:child_process';
import fs from 'node:fs/promises';
import path from 'node:path';
import net from 'node:net';
import {fileURLToPath} from 'node:url';
import {createHash,randomBytes} from 'node:crypto';
process.umask(0o077);
const repo=path.resolve(fileURLToPath(new URL('../..',import.meta.url)));const source=path.join(repo,'tools/client-observation-proof');
const opts={};for(let i=2;i<process.argv.length;i+=2)opts[process.argv[i].slice(2)]=process.argv[i+1];
const root=path.resolve(opts.root);assert.ok(root.startsWith(repo+'/.local/'),'run root must stay inside assigned .local');const go=opts.go??'/usr/local/go/bin/go';const core=path.resolve(opts.core);const browserModule=path.resolve(opts.browser);
const hash=b=>createHash('sha256').update(b).digest('hex');
await fs.mkdir(root,{recursive:false,mode:0o700});
const inputBytes=await fs.readFile(path.resolve(opts.input));const f=JSON.parse(inputBytes);await fs.writeFile(root+'/input.json',inputBytes,{mode:0o600});
const oracle={history:{node_id:f.historical_node_id,uplink:f.historical_uplink,downlink:f.historical_downlink},center:{eligible:true,reason:'',expires_at:f.expires_at},observed:{eligible:true,reason:'',expires_at:f.expires_at},nodes:[{node_id:f.node_id,binding_enabled:true,comparison:'same'},{node_id:f.unobserved_node_id,binding_enabled:false,value:null,unknown_reason:'observation_missing',comparison:'unknown'}].sort((a,b)=>a.node_id.localeCompare(b.node_id)),phases:{binding_disabled:{node_id:f.node_id,binding_enabled:false,comparison:'same'},center_different:{comparison:'different'}},center_disabled:{eligible:false,reason:'disabled',expires_at:f.expires_at},input_sha256:hash(inputBytes)};
await fs.writeFile(root+'/oracle.json',JSON.stringify(oracle,null,2),{mode:0o600});
const keyPath=path.resolve(opts.key??root+'/secret.key');assert.ok(keyPath.startsWith(repo+'/.local/'),'key must stay inside assigned .local');
await fs.writeFile(keyPath,randomBytes(32).toString('base64')+'\n',{mode:0o600,flag:'wx'});
if(keyPath!==root+'/secret.key')await fs.symlink(keyPath,root+'/secret.key');
const executions=[];
async function command(exe,args,{env={},background=false,name='command'}={}){
 const log=await fs.open(root+'/'+name+'.log','a',0o600);
 const child=spawn(exe,args,{cwd:repo,env:{...process.env,PATH:'/usr/local/go/bin:'+process.env.PATH,...env},stdio:['ignore',log.fd,log.fd]});
 const completion=new Promise((resolve,reject)=>{child.on('error',reject);child.on('exit',(code,signal)=>{executions.push({exe,args,exit:code,signal,name});log.close();code===0?resolve():reject(new Error(name+' exit '+code+' signal '+signal));});});
 // Register all completion handlers immediately, including long-lived processes.
 completion.catch(()=>{});
 if(background){return {child,completion,name};}await completion;
}
async function stop(p){p.child.kill('SIGTERM');await p.completion;}
async function until(fn,ms=10000){const deadline=Date.now()+ms;while(Date.now()<deadline){if(await fn())return;await new Promise(r=>setTimeout(r,100));}throw new Error('condition timed out');}
async function port(){const s=net.createServer();await new Promise(r=>s.listen(0,'127.0.0.1',r));const p=s.address().port;await new Promise(r=>s.close(r));return p;}
const trace=root+'/trace.jsonl';let controller,node;
const endpoint='/api/v1/clients/'+encodeURIComponent(f.client_id)+'/observation';let base;
async function request(url,options={}){const r=await fetch(base+url,options);const text=await r.text();let body;try{body=JSON.parse(text);}catch{}return {status:r.status,headers:Object.fromEntries(r.headers),body,text};}
async function snapshot(name){await command('python3',[source+'/db.py',root,'snapshot',root+'/'+name+'.json'],{name:'db-'+name});return JSON.parse(await fs.readFile(root+'/'+name+'.json'));}
async function records(){try{return (await fs.readFile(trace,'utf8')).trim().split('\n').filter(Boolean).map(JSON.parse);}catch(e){if(e.code==='ENOENT')return [];throw e;}}
async function reads(name,action){const before=await snapshot(name+'-before');const start=(await records()).length;const result=await action();const entries=(await records()).slice(start);const after=await snapshot(name+'-after');assert.deepEqual(before,after,name+' changed database');const get=entries.filter(e=>e.stack.some(x=>x.includes('GetClientObservation')||x.includes('HandleGetClientObservation')));assert.ok(get.length>0,'GET SQL trace absent');assert.ok(get.every(e=>e.kind==='sql-query'),'GET wrote or SSH');assert.equal(entries.filter(e=>e.kind==='ssh-run'&&e.stack.some(x=>x.includes('GetClientObservation'))).length,0);await fs.writeFile(root+'/'+name+'-proof.json',JSON.stringify({result,get_trace:get,all_trace:entries,db_identical:true},null,2),{mode:0o600});return result;}
function check(v){assert.equal(v.client_id,f.client_id);assert.deepEqual(v.center_b.value,oracle.center);assert.equal(v.center_b.unknown_reason,null);assert.equal(v.nodes.length,2);for(let i=0;i<v.nodes.length;i++){const want=oracle.nodes[i],n=v.nodes[i];for(const k of Object.keys(want))assert.deepEqual(n[k],want[k]);if(n.node_id===f.node_id){assert.deepEqual(n.value,oracle.observed);assert.ok(n.observed_at&&n.received_at);}}}
async function start(name,normal=false){controller=await command(root+(normal?'/xpanel-controller':'/xpanel-observed'),[],{background:true,name,env:{XUI_CONTROLLER_DB_PATH:root+'/controller.db',XUI_CONTROLLER_SECRET_KEY_FILE:root+'/secret.key',XUI_CONTROLLER_HTTP_BIND_ADDRESS:'127.0.0.1',XUI_CONTROLLER_HTTP_PORT:String(new URL(base).port),XUI_CONTROLLER_HTTPS_ENABLED:'false',XUI_OBSERVATION_PROOF_TRACE:trace}});await until(async()=>{try{return (await fetch(base+'/clients')).ok}catch{return false}});await new Promise(r=>setTimeout(r,800));}
try{
 await command(go,['build','-o',root+'/driver','./tools/client-observation-proof'],{name:'build-driver'});
 await command('python3',[source+'/observe.py',root+'/overlay'],{name:'overlay'});
 await command('npm',['--prefix','web','run','build'],{name:'web-build'});await fs.cp(repo+'/web/dist',repo+'/internal/controller/app/spa/dist',{recursive:true});
 await command(go,['build','-o',root+'/xpanel-controller','./cmd/xpanel-controller'],{name:'normal-build'});
 await command(go,['build','-overlay',root+'/overlay/overlay.json','-o',root+'/xpanel-observed','./cmd/xpanel-controller'],{name:'observed-build'});
 node=await command('sudo',['-n','--',root+'/driver','node',root,core],{background:true,name:'node'});
 await until(async()=>{try{await fs.access(root+'/node-ready');return true}catch{return false}},20000);
 await command('sudo',['-n','chown','-R',String(process.getuid())+':'+String(process.getgid()),root],{name:'node-owner'});
 await command(root+'/driver',['seed',root],{name:'seed'});
 await snapshot('before-default-polling');
 base='http://127.0.0.1:'+await port();await start('controller-first');
 const initial=await request(endpoint);assert.equal(initial.status,200);await fs.writeFile(root+'/initial-unknown.json',JSON.stringify(initial,null,2));assert.equal(initial.body.data.nodes.find(n=>n.node_id===f.node_id).value,null);
 const draft=await fs.readFile(root+'/draft-request.json','utf8');let result=await request('/api/v1/nodes/'+encodeURIComponent(f.node_id)+'/draft',{method:'PATCH',headers:{'Content-Type':'application/json'},body:draft});assert.equal(result.status,200,result.text);
 result=await request('/api/v1/nodes/'+encodeURIComponent(f.node_id)+'/push',{method:'POST',headers:{'Content-Type':'application/json'},body:'{}'});assert.equal(result.status,202,result.text);const task=result.body.data.id;
 await until(async()=>{result=await request('/api/v1/tasks/'+task);return result.body.data.status==='succeeded'||result.body.data.status==='failed'},20000);assert.equal(result.body.data.status,'succeeded',result.text);await fs.writeFile(root+'/push-result.json',JSON.stringify(result,null,2),{mode:0o600});
 await until(async()=>{result=await request(endpoint);return result.body?.data?.nodes.find(n=>n.node_id===f.node_id)?.value?.eligible===true},45000);
 await snapshot('after-default-polling');
 await stop(node);node=null;await new Promise(r=>setTimeout(r,300));
 await command('sudo',['-n','chown','-R',String(process.getuid())+':'+String(process.getgid()),root],{name:'raw-owner'});
 await command('python3',[source+'/db.py',root,'raw'],{name:'raw'});const raw=await fs.readFile(root+'/persisted-raw.json');const meta=JSON.parse(await fs.readFile(root+'/persisted-meta.json'));const producer=JSON.parse(raw);assert.equal(producer.data.runtime_confirmation.value.confirmed,true);assert.equal(producer.data.runtime_confirmation.value.node_id,f.node_id);assert.deepEqual(producer.data.runtime_confirmation.value.limits.client_eligibilities.find(e=>e.client_id===f.client_id),{client_id:f.client_id,...oracle.observed});
 const files=(await fs.readdir(root)).filter(x=>/^raw-\d+\.json$/.test(x));const match=[];for(const file of files)if(hash(await fs.readFile(root+'/'+file))===hash(raw))match.push(file);assert.ok(match.length>0,'stored BLOB differs from original SSH stdout');await fs.writeFile(root+'/producer-source.json',JSON.stringify({raw_sha256:hash(raw),original_ssh_stdout:match,received_at:meta.received_at,producer_source_commit:'4c30039b7297209aaf362e5349d8e71b5c344424',core_sha256:hash(await fs.readFile(core)),boundary:'Actual Node Apply/Agent/Core/SSH stdout, default complete poller persisted original bytes. Local SSH and isolated system manager; no host daemon/bootstrap or old matrix.'},null,2));
 const ledger=await request('/api/v1/clients/'+encodeURIComponent(f.client_id)+'/traffic');assert.equal(ledger.status,200);assert.equal(ledger.body.data.watermarks.length,1);assert.equal(ledger.body.data.watermarks[0].node_id,f.historical_node_id);assert.equal(ledger.body.data.usage.lifetime_uplink,f.historical_uplink);assert.equal(ledger.body.data.usage.lifetime_downlink,f.historical_downlink);await fs.writeFile(root+'/original-traffic.json',JSON.stringify(ledger,null,2));
 const first=await reads('get-first',async()=>{const r=await request(endpoint);assert.equal(r.status,200);assert.equal(r.headers['cache-control'],'no-store');check(r.body.data);const n=r.body.data.nodes.find(n=>n.node_id===f.node_id);assert.equal(n.observed_at,producer.data.runtime_confirmation.value.observed_at);assert.equal(n.received_at,meta.received_at);assert.notEqual(n.read_at,n.observed_at);return r;});
 await reads('browser-first',()=>command('node',[source+'/browser.mjs',root,base,'first',browserModule],{name:'browser-first'}));
 await command(root+'/driver',['binding-disabled',root],{name:'disable-binding'});await reads('binding-disabled',async()=>{const r=await request(endpoint);assert.equal(r.body.data.nodes.find(n=>n.node_id===f.node_id).binding_enabled,false);assert.equal(r.body.data.nodes.find(n=>n.node_id===f.node_id).comparison,'same');return r;});
 oracle.nodes.find(n=>n.node_id===f.node_id).binding_enabled=false;
 await command(root+'/driver',['center-disabled',root],{name:'disable-center'});await reads('center-different',async()=>{const r=await request(endpoint);assert.deepEqual(r.body.data.center_b.value,oracle.center_disabled);assert.deepEqual(r.body.data.nodes.find(n=>n.node_id===f.node_id).value,oracle.observed);assert.equal(r.body.data.nodes.find(n=>n.node_id===f.node_id).comparison,'different');return r;});await command(root+'/driver',['center-enabled',root],{name:'enable-center'});
 await command('python3',[source+'/db.py',root,'fail'],{name:'install-read-failure'});await reads('get-failure',async()=>{await command(root+'/driver',['read-cause',root],{name:'actual-read-cause'});const r=await request(endpoint);assert.equal(r.status,500);assert.equal(r.body.ok,false);assert.equal(r.body.error.code,'INTERNAL_ERROR');assert.equal(r.body.data,undefined);return r;});await command('python3',[source+'/db.py',root,'recover'],{name:'manual-recovery'});await reads('get-recovery',async()=>{const r=await request(endpoint);check(r.body.data);return r;});
 await command('node',[source+'/browser.mjs',root,base,'failure',browserModule],{name:'browser-failure'});
 await stop(controller);controller=null;await start('controller-reopen');await reads('reopened',async()=>{const r=await request(endpoint);check(r.body.data);assert.notEqual(r.body.data.center_b.read_at,first.body.data.center_b.read_at);assert.equal(r.body.data.nodes.find(n=>n.node_id===f.node_id).observed_at,first.body.data.nodes.find(n=>n.node_id===f.node_id).observed_at);return r;});
 await reads('browser-reopen',()=>command('node',[source+'/browser.mjs',root,base,'reopen',browserModule],{name:'browser-reopen'}));
 await reads('empty',async()=>{const r=await request('/api/v1/clients/'+encodeURIComponent(f.empty_client_id)+'/observation');assert.deepEqual(r.body.data.nodes,[]);assert.equal(r.body.data.center_b.value,null);assert.equal(r.body.data.center_b.unknown_reason,'client_policy_missing');return r;});
 await stop(controller);controller=null;await start('normal-controller',true);const normalRead=await request(endpoint);check(normalRead.body.data);await fs.writeFile(root+'/normal-read.json',JSON.stringify(normalRead,null,2));await command('node',[source+'/browser.mjs',root,base,'normal',browserModule],{name:'browser-normal'});await stop(controller);controller=null;
 const entries=await records();const polling=entries.filter(e=>e.stack.some(x=>x.includes('pollNodes')||x.includes('PollNode')));assert.ok(polling.some(e=>e.kind==='ssh-run'),'default polling SSH absent');assert.ok(polling.some(e=>e.kind==='sql-exec'),'default polling write absent');
 await fs.writeFile(root+'/default-polling-classification.json',JSON.stringify({entries:polling,boundary:'All tables retained; writes/SSH attributed to original default polling stacks. New GET stacks contain queries only.'},null,2));
 const savedOracle=JSON.parse(await fs.readFile(root+'/oracle.json'));await fs.writeFile(root+'/oracle-hash.json',JSON.stringify({sha256:hash(await fs.readFile(root+'/oracle.json')),input_sha256:hash(inputBytes),constructed_before_actions:true}));assert.deepEqual(savedOracle.history,{node_id:f.historical_node_id,uplink:f.historical_uplink,downlink:f.historical_downlink});
 await fs.writeFile(root+'/result.json',JSON.stringify({input_sha256:hash(inputBytes),original_raw_sha256:hash(raw),tables:Object.keys((await snapshot('final')).tables).length,normal_cmd:true,embedded_browser:true,new_process_same_key:true,genuine_read_failure_recovered:true,get_zero_write_zero_ssh:true,executions},null,2));
 console.log('Client observation production proof completed: '+root);
}finally{
 for(const p of [controller,node])if(p){p.child.kill('SIGTERM');try{await p.completion}catch{}}
 await fs.writeFile(root+'/executions.json',JSON.stringify(executions,null,2),{mode:0o600});
 // Node preparation uses root only for chroot. Restore all retained materials to
 // the invoking user's ownership without changing their contents.
 await command('sudo',['-n','chown','-R',String(process.getuid())+':'+String(process.getgid()),root],{name:'restore-owner'});
}
