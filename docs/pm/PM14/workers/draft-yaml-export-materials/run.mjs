// Reuses the accepted JSON import namespace/CDP/process units and JSON export
// normal four-text Save and original attachment flow; no route/API stubs.
import assert from 'node:assert/strict';
import { spawn, spawnSync } from 'node:child_process';
import { readFile, writeFile, mkdir, access } from 'node:fs/promises';
import { readFileSync, readlinkSync } from 'node:fs';
import { userInfo } from 'node:os';
import { resolve, dirname } from 'node:path';
import { fileURLToPath } from 'node:url';
import { createRequire } from 'node:module';
import { createHash } from 'node:crypto';

function networkIsolation() {
 const parent = process.env.XUI_DRAFT_YAML_EXPORT_PARENT_NETNS, namespace = readlinkSync('/proc/self/ns/net'), user = userInfo();
 assert.ok(parent && parent !== namespace, 'start in a fresh network namespace using the README command');
 assert.equal(user.username, 'capi', 'namespace runner must return to capi');
 assert.equal(process.env.HOME, user.homedir, 'preserve the capi HOME');
 const ip = args => {const r=spawnSync('ip',['-j',...args],{encoding:'utf8'});assert.equal(r.status,0,`ip ${args.join(' ')}`);return JSON.parse(r.stdout);};
 const links=ip(['link','show']), addresses=ip(['address','show']), routes=[...ip(['-4','route','show','table','all']),...ip(['-6','route','show','table','all'])];
 assert.equal(links.length,1,'only one network interface');assert.equal(links[0].ifname,'lo');assert.ok(links[0].flags.includes('UP'),'loopback must be up');
 assert.equal(addresses.length,1);assert.equal(addresses[0].ifname,'lo');
 for(const address of addresses[0].addr_info)assert.ok(address.local==='127.0.0.1'||address.local==='::1','only loopback addresses');
 for(const route of routes){assert.equal(route.dev,'lo','no outward route');assert.ok(!route.gateway && route.dst!=='default','no gateway or default route');}
 const listeners=Object.fromEntries(['tcp','tcp6'].map(name=>[name,readFileSync(`/proc/net/${name}`,'utf8').trim().split('\n').slice(1).filter(line=>line.trim().split(/\s+/)[3]==='0A')]));
 for(const rows of Object.values(listeners))assert.equal(rows.length,0,'fresh namespace has no TCP/SSH listener');
 return {parent,namespace,pid:process.pid,uid:user.uid,gid:user.gid,username:user.username,home:process.env.HOME,codex_home:process.env.CODEX_HOME,links,addresses,routes,listeners};
}

function processIdentity(pid, isolation) {
 const namespace=readlinkSync(`/proc/${pid}/ns/net`), status=readFileSync(`/proc/${pid}/status`,'utf8');
 const uid=Number(status.match(/^Uid:\s+(\d+)/m)[1]);
 assert.equal(namespace,isolation.namespace,'child shares the isolated namespace');assert.equal(uid,isolation.uid,'child runs as capi');
 return {namespace,uid};
}


const repo = resolve(dirname(fileURLToPath(import.meta.url)), '../../../../..');
const { parse, stringify } = createRequire(resolve(repo, 'web/package.json'))('lossless-json');
const opts = Object.fromEntries(process.argv.slice(2).reduce((a,v,i,all)=>i%2===0?[...a,[v.replace(/^--/,''),all[i+1]]]:a,[]));
for(const key of ['input','expected','root','setup','binary','python']) assert.ok(opts[key], `--${key} required`);
for(const key of Object.keys(opts)) opts[key]=resolve(opts[key]);
const inputBytes=await readFile(opts.input), expectedBytes=await readFile(opts.expected);
const input=parse(inputBytes.toString()), expected=parse(expectedBytes.toString());
assert.equal(typeof input.initial_draft_version,'string'); assert.equal(typeof expected.expected_saved_version,'string');
assert.deepEqual(Object.keys(expected).sort(),['node_id','expected_saved_version','created_at','initial_updated_at','last_applied_revision','document','unsaved_texts','unsaved_form','rules'].sort());
assert.deepEqual(Object.keys(input.unsaved_texts).sort(),['inbounds','outbounds','core','raw_patch'].sort());
const isolation=networkIsolation(); // Before root/DB/setup, not a substitute for product proof.
const ports={http:18080,cdp:18081,fixture_ssh:1}; assert.equal(new Set(Object.values(ports)).size,3);
const hash=b=>createHash('sha256').update(b).digest('hex');
const processes=[],commands=[],captures=[],downloads=[],pageErrors=[];
let controller,chrome,socket,seq=0,calls=new Map(),phase='setup',result,prepared=false;
const writes=[];
const delay=ms=>new Promise(r=>setTimeout(r,ms));
const until=async(test,label)=>{const end=Date.now()+25000;while(Date.now()<end){const v=await test();if(v)return v;await delay(100);}throw Error(`Timed out: ${label}`);};
const write=(name,value)=>writeFile(resolve(opts.root,name),JSON.stringify(value,null,2)+'\n',{mode:0o600});
const exec=(binary,args,label)=>{const r=spawnSync(binary,args,{cwd:repo,encoding:'utf8'});commands.push({label,argv:[binary,...args],exit:r.status,signal:r.signal}); if(prepared){writes.push(writeFile(resolve(opts.root,label+'.stdout.txt'),r.stdout??''));writes.push(writeFile(resolve(opts.root,label+'.stderr.txt'),r.stderr??''));} assert.equal(r.status,0,`${label}: ${r.stderr}`);return r.stdout;};
const snapshot=async label=>{const body=exec(opts.setup,['--mode','snapshot','--root',opts.root],label);await writeFile(resolve(opts.root,`database-${label}.json`),body,{mode:0o600});return parse(body);};
async function cdp(method,params={}){const id=++seq;return new Promise((resolve,reject)=>{const timer=setTimeout(()=>{calls.delete(id);reject(new Error(`CDP timeout ${method}`));},20000);calls.set(id,{resolve:v=>{clearTimeout(timer);resolve(v)},reject:e=>{clearTimeout(timer);reject(e)}});socket.send(JSON.stringify({id,method,params}));});}
async function evaluate(expression){const r=await cdp('Runtime.evaluate',{expression,awaitPromise:true,returnByValue:true});if(r.exceptionDetails)throw new Error(r.exceptionDetails.text+': '+(r.exceptionDetails.exception?.description??''));return r.result.value;}
const field = label => `document.querySelector('[aria-label='+${JSON.stringify(JSON.stringify(label))}+']')`;
const button = label => `Array.from(document.querySelectorAll('button')).find(b=>b.textContent.trim()===${JSON.stringify(label)})`;
const change = (label,value) => evaluate(`(()=>{const e=${field(label)};if(!e)throw Error('missing '+${JSON.stringify(label)});Object.getOwnPropertyDescriptor(e instanceof HTMLTextAreaElement?HTMLTextAreaElement.prototype:e instanceof HTMLSelectElement?HTMLSelectElement.prototype:HTMLInputElement.prototype,'value').set.call(e,${JSON.stringify(value)});e.dispatchEvent(new Event('input',{bubbles:true}));e.dispatchEvent(new Event('change',{bubbles:true}));})()`);
const click = label => evaluate(`(()=>{const e=${button(label)};if(!e||e.disabled)throw Error('disabled/missing '+${JSON.stringify(label)});e.click();})()`);
const textValues = () => evaluate(`Object.fromEntries(['inbounds','outbounds','core','raw_patch'].map(k=>[k,document.querySelector('textarea[aria-label="'+k+'"]').value]))`);
async function ready(){await until(()=>evaluate(`!!${field('inbounds')} && !${field('inbounds')}?.disabled && !!${button('Save Draft')} && !${button('Save Draft')}.disabled`),'Draft workspace ready');}

const browserHTTP=()=>evaluate('globalThis.__draftYAMLHTTP');
const ui=()=>evaluate(`({texts:Object.fromEntries(['inbounds','outbounds','core','raw_patch'].map(k=>[k,document.querySelector('textarea[aria-label="'+k+'"]').value])),form:{fields:Array.from(document.querySelectorAll('[role="dialog"][aria-label="Edit inbound basic fields"] input,[role="dialog"][aria-label="Edit inbound basic fields"] select,[role="dialog"][aria-label="Edit inbound basic fields"] textarea')).map(e=>({label:e.getAttribute('aria-label'),type:e.type,value:e.value,checked:e.checked??null})),open:!!document.querySelector('[role="dialog"][aria-label="Edit inbound basic fields"]'),tag:document.querySelector('[aria-label="Inbound tag"]')?.value??null,inbound_id:(()=>{const s=document.querySelector('[aria-label="Existing local inbound"]');return s&&s.value!==''?s.selectedOptions[0].textContent.split(' · ')[0]:null;})()},local_status:document.querySelector('.draft-editor')?.textContent.includes('Local changes are not saved')??false})`);
async function capture(label){await write(label+'-ui.json',await ui());await writeFile(resolve(opts.root,label+'-dom.html'),await evaluate('document.documentElement.outerHTML'));await writeFile(resolve(opts.root,label+'.png'),Buffer.from((await cdp('Page.captureScreenshot',{captureBeyondViewport:true})).data,'base64'));}
async function stop(p){if(!p)return;const row=processes.find(x=>x.pid===p.pid);if(p.exitCode!==null||p.signalCode!==null){Object.assign(row,{exited:true,exit_code:p.exitCode,exit_signal:p.signalCode});return;}
 const done=new Promise((r,j)=>{p.once('exit',(code,signal)=>r({code,signal}));p.once('error',j)});p.kill('SIGTERM');
 let timer;const stopped=await Promise.race([done,new Promise((_,j)=>{timer=setTimeout(()=>j(Error(`own PID ${p.pid} shutdown timeout`)),10000)})]).finally(()=>clearTimeout(timer));
 Object.assign(row,{exited:true,exit_code:stopped.code,exit_signal:stopped.signal,stopped_at:new Date().toISOString()});assert.ok(stopped.code===0||stopped.signal==='SIGTERM','normal process exit');
}
async function close(){socket?.close();socket=null;await stop(chrome);chrome=null;await stop(controller);controller=null;await Promise.all(writes);}
async function start(label){
 controller=spawn(opts.binary,['-config',resolve(opts.root,'controller.json')],{cwd:repo,stdio:['ignore','pipe','pipe'],env:{...process.env}});
 processes.push({kind:'controller',pid:controller.pid,label,...processIdentity(controller.pid,isolation)});let log='';controller.stdout.on('data',b=>log+=b);controller.stderr.on('data',b=>log+=b);controller.on('exit',()=>writes.push(writeFile(resolve(opts.root,`controller-${label}.log`),log)));
 await until(async()=>{if(controller.exitCode!==null)throw Error('Controller exited');try{return(await fetch(`http://127.0.0.1:${ports.http}/xray`)).status===200;}catch{return false;}},'embedded SPA listener');
 const profile=resolve(opts.root,`chrome-${label}`);await mkdir(profile,{mode:0o700});
 chrome=spawn('/usr/bin/google-chrome',['--headless=new','--no-sandbox','--disable-dev-shm-usage','--no-first-run','--no-default-browser-check',`--remote-debugging-port=${ports.cdp}`,`--user-data-dir=${profile}`,'about:blank'],{stdio:['ignore','pipe','pipe']});
 processes.push({kind:'chrome',pid:chrome.pid,label,profile,...processIdentity(chrome.pid,isolation)});let logChrome='';chrome.stderr.on('data',b=>logChrome+=b);chrome.on('exit',()=>writes.push(writeFile(resolve(opts.root,`chrome-${label}.log`),logChrome)));
 const pages=await until(async()=>{try{const r=await fetch(`http://127.0.0.1:${ports.cdp}/json/list`);if(!r.ok)return false;const p=await r.json();return p.some(x=>x.type==='page')?p:false;}catch{return false;}},'Chrome CDP');
 socket=new WebSocket(pages.find(x=>x.type==='page').webSocketDebuggerUrl);await new Promise((r,j)=>{socket.onopen=r;socket.onerror=j;});
 socket.onmessage=event=>{const m=JSON.parse(event.data);if(m.id){const p=calls.get(m.id);if(!p)return;calls.delete(m.id);m.error?p.reject(Error(JSON.stringify(m.error))):p.resolve(m.result);return;}
  if(m.method==='Browser.downloadWillBegin')downloads.push({...m.params,label});
  if(m.method==='Runtime.exceptionThrown')pageErrors.push({...m.params,label});
  if(m.method==='Network.requestWillBeSent'&&m.params.request.url.includes('/api/v1/')){const r=m.params.request;captures.push({id:m.params.requestId,url:r.url,method:r.method,postData:r.postData,label});}
  if(m.method==='Network.responseReceived'){const row=captures.findLast(x=>x.id===m.params.requestId&&x.label===label);if(row)Object.assign(row,{status:m.params.response.status,headers:m.params.response.headers});}
  if(m.method==='Network.loadingFinished'){const row=captures.findLast(x=>x.id===m.params.requestId&&x.label===label);if(row)writes.push((async()=>{try{const b=await cdp('Network.getResponseBody',{requestId:m.params.requestId});row.inspector_body=b.body;row.inspector_base64=b.base64Encoded;}catch(e){row.inspector_error=e.message;}})());}
 };
 await cdp('Page.enable');await cdp('Runtime.enable');await cdp('Network.enable',{maxTotalBufferSize:10485760,maxResourceBufferSize:2097152,maxPostDataSize:1048576});
 // Original native arguments and Promise are untouched; response.clone only
 // observes original bytes. CDP eviction errors stay in inspector evidence.
 await cdp('Page.addScriptToEvaluateOnNewDocument',{source:`(()=>{const nativeFetch=window.fetch;window.__draftYAMLHTTP=[];window.fetch=function(...args){const [url,init]=args;const item={url:new URL(String(url),location.href).href,method:init?.method??'GET'};window.__draftYAMLHTTP.push(item);if(typeof init?.body==='string')item.postData=init.body;const promise=nativeFetch.apply(this,args);promise.then(response=>{item.status=response.status;item.headers=Object.fromEntries(response.headers);response.clone().arrayBuffer().then(buffer=>item.body_base64=btoa(Array.from(new Uint8Array(buffer),b=>String.fromCharCode(b)).join(''))).catch(e=>item.readError=String(e));},e=>item.error=String(e));return promise;};})();`});
 await cdp('Page.navigate',{url:`http://127.0.0.1:${ports.http}/xray`});
 await until(()=>evaluate('!!document.querySelector(".draft-node-selector select")&&!document.querySelector(".draft-node-selector select").disabled'),'normal saved Node list');
 await evaluate(`(()=>{const s=document.querySelector('.draft-node-selector select');Object.getOwnPropertyDescriptor(HTMLSelectElement.prototype,'value').set.call(s,${JSON.stringify(input.node_id)});s.dispatchEvent(new Event('change',{bubbles:true}));})()`);
 await ready();await capture(label+'-loaded');
}
async function download(label,format){
 const prefix=label+'-'+format, folder=resolve(opts.root,prefix);await mkdir(folder,{mode:0o700});
 await cdp('Browser.setDownloadBehavior',{behavior:'allow',downloadPath:folder,eventsEnabled:true});
 await capture(prefix+'-before');await snapshot(prefix+'-before');
 const before=(await browserHTTP()).length;
 await click('Download saved Draft '+format.toUpperCase());
 const entry=await until(async()=>(await browserHTTP()).slice(before).find(x=>x.method==='GET'&&x.url.endsWith('/draft/export'+(format==='yaml'?'?format=yaml':''))&&x.body_base64),'actual native export HTTP bytes');
 assert.equal(entry.status,200);const filename='xui-node-draft.'+format;
 const file=resolve(folder,filename);await until(async()=>{try{await access(file);return true;}catch{return false;}},'actual Chrome attachment');
 await until(()=>evaluate(`!${button('Download saved Draft '+format.toUpperCase())}.disabled`),'export pending ends');
 const bytes=await readFile(file),httpBytes=Buffer.from(entry.body_base64,'base64');assert.ok(bytes.equals(httpBytes),'HTTP bytes = original downloaded file');
 const event=downloads.findLast(x=>x.label===label&&x.suggestedFilename===filename);if(event)assert.equal(event.suggestedFilename,filename);
 await writeFile(resolve(opts.root,prefix+'.http-body'),httpBytes,{mode:0o600});await write(prefix+'-download.json',{filename,actual_file:file,bytes:bytes.length,sha256:hash(bytes),http_sha256:hash(httpBytes),headers:entry.headers,event:event??null});
 await capture(prefix+'-after');await snapshot(prefix+'-after');
}
try {
 const args=['--input',opts.input,'--root',opts.root,'--node-port',String(ports.fixture_ssh)];if(opts['key-file'])args.push('--key-file',opts['key-file']);
 const setupResult=spawnSync(opts.setup,args,{cwd:repo,encoding:'utf8'});prepared=true;commands.push({label:'setup',argv:[opts.setup,...args],exit:setupResult.status});
 await writeFile(resolve(opts.root,'setup-fixture.stdout.txt'),setupResult.stdout??'');await writeFile(resolve(opts.root,'setup-fixture.stderr.txt'),setupResult.stderr??'');assert.equal(setupResult.status,0,setupResult.stderr);
 await write('network-isolation.json',{...isolation,ports});await write('sources.json',{argv:process.argv,input_sha256:hash(inputBytes),expected_sha256:hash(expectedBytes),binary_sha256:hash(await readFile(opts.binary)),setup_sha256:hash(await readFile(opts.setup)),git_head:spawnSync('git',['rev-parse','HEAD'],{cwd:repo,encoding:'utf8'}).stdout.trim()});
 await writeFile(resolve(opts.root,'input.original.json'),inputBytes,{mode:0o600});await writeFile(resolve(opts.root,'expected.original.json'),expectedBytes,{mode:0o600});
 await write('controller.json',{database:{path:resolve(opts.root,'controller.sqlite3'),busy_timeout:'5s'},http:{enabled:true,bind_address:'127.0.0.1',port:ports.http},https:{enabled:false},secret_codec:{key_file:resolve(opts.root,'controller.key')}});
 delete process.env.XUI_CONTROLLER_SECRET_KEY;delete process.env.XUI_CONTROLLER_SECRET_KEY_FILE;for(const name of ['HTTP_ENABLED','HTTP_BIND_ADDRESS','HTTP_PORT','HTTPS_ENABLED','HTTPS_BIND_ADDRESS','HTTPS_PORT'])delete process.env['XUI_CONTROLLER_'+name];
 await snapshot('setup');phase='first normal Save';await start('first');
 for(const g of ['inbounds','outbounds','core','raw_patch'])await change(g,stringify(input.document[g],null,2));await capture('first-authored');
 const count=(await browserHTTP()).length;await click('Save Draft');
 const patch=await until(async()=>(await browserHTTP()).slice(count).find(x=>x.method==='PATCH'&&x.url.endsWith('/draft')&&x.body_base64),'one real Save response');assert.equal(patch.status,200);await ready();
 await until(()=>evaluate("document.body.textContent.includes('Central Draft saved; explicit Push is still required.')"),'saved status');await capture('first-saved');await snapshot('saved');
 for(const [g,text] of Object.entries(input.unsaved_texts)){assert.equal(typeof text,'string');await change(g,text);}
 const index=parse(input.unsaved_texts.inbounds).findIndex(x=>x.id===input.unsaved_form.inbound_id);assert.ok(index>=0);await change('Existing local inbound',String(index));await click('Edit inbound basic fields');await until(()=>evaluate(`!!${field('Inbound tag')}`),'real Basic dialog');await change('Inbound tag',input.unsaved_form.tag);
 phase='first JSON/YAML downloads';await download('first','json');await download('first','yaml');await write('first-native-http.json',await browserHTTP());await close();await snapshot('first-stopped');
 phase='same DB/key new PID/profile';await start('reopened');await download('reopened','json');await download('reopened','yaml');await write('reopened-native-http.json',await browserHTTP());await close();await snapshot('reopened-stopped');
 await write('processes.json',processes);assert.equal(pageErrors.length,0,'no browser page errors');phase='independent full-value verification';
 const report=exec(opts.python,[resolve(dirname(fileURLToPath(import.meta.url)),'verify.py'),'--input',opts.input,'--expected',opts.expected,'--root',opts.root],'verify');
 result={result:'PASS',phase,verification:JSON.parse(report),limits:'Worker delivered only, PM independent acceptance pending; no Compile/Push/Node/Core/SSH/VM/NAS'};
} catch(e){result={result:'FAIL',phase,error:e.stack};process.exitCode=1;if(socket){try{await write('failure-native-http.json',await browserHTTP());await capture('failure');}catch(error){result.capture_error=error.stack;}}if(prepared){try{await snapshot('failure')}catch(error){result.snapshot_error=error.stack;}}}
finally {
 if(prepared){try{await close()}catch(e){result??={result:'FAIL',phase};result.cleanup_error=e.stack;process.exitCode=1;}await Promise.all(writes);await write('processes.json',processes);await write('commands.json',commands);await write('inspector-http.json',captures);await write('browser-download-events.json',downloads);await write('page-errors.json',pageErrors);
 const listeners=Object.fromEntries(['tcp','tcp6'].map(name=>[name,readFileSync(`/proc/net/${name}`,'utf8').trim().split('\n').slice(1).filter(line=>line.trim().split(/\s+/)[3]==='0A')]));const alive=processes.filter(p=>!p.exited);await write('cleanup.json',{namespace:isolation.namespace,parent:isolation.parent,own_processes_alive:alive,listeners,namespace_cleanup:'unnamed unshare namespace released after this runner exits; host checks runner exit and absence of all child PIDs',zero_ssh:'only lo; no initial listener; distinct HTTP/CDP/fixtureSSHPort; no SSH listener was created; production resolver/dialer/polling unchanged'});if(alive.length||Object.values(listeners).some(x=>x.length)){result??={result:'FAIL',phase};result.cleanup_error='own process/listener remains';process.exitCode=1;}await write('result.json',result);console.log(JSON.stringify(result));}
}
