import assert from 'node:assert/strict';
import { spawn, spawnSync } from 'node:child_process';
import { readFile, writeFile, mkdir, access } from 'node:fs/promises';
import { resolve, dirname } from 'node:path';
import { fileURLToPath } from 'node:url';
import { createRequire } from 'node:module';
import { createHash } from 'node:crypto';
import { createServer } from 'node:net';

const repo = resolve(dirname(fileURLToPath(import.meta.url)), '../../../../..');
const require = createRequire(resolve(repo, 'web/package.json'));
const { parse, stringify } = require('lossless-json');
const opts = Object.fromEntries(process.argv.slice(2).reduce((a, v, i, all) => i % 2 === 0 ? [...a, [v.replace(/^--/, ''), all[i + 1]]] : a, []));
for (const k of ['input','expected','primary','nullable','edits','root','setup','binary']) assert.ok(opts[k], `--${k} is required`);
for (const k of Object.keys(opts)) if (k !== 'port') opts[k] = resolve(opts[k]);
const inputBytes = await readFile(opts.input), expectedBytes = await readFile(opts.expected), primaryBytes = await readFile(opts.primary), nullableBytes = await readFile(opts.nullable), editsBytes = await readFile(opts.edits);
const input = parse(inputBytes.toString()), edits = parse(editsBytes.toString());
const hash = b => createHash('sha256').update(b).digest('hex');
const hashes = Object.fromEntries(['input','expected','primary','nullable','edits'].map((k,i) => [k, hash([inputBytes,expectedBytes,primaryBytes,nullableBytes,editsBytes][i])]));
let controller, chrome, socket, seq = 0, calls = new Map(), captures = [], processes = [], httpPort, compileCount = 0;
const operationLog = [];
const delay = ms => new Promise(r => setTimeout(r,ms));
const until = async (test, label) => { const end=Date.now()+25000; while(Date.now()<end){const v=await test();if(v)return v;await delay(100);}throw new Error(`Timed out: ${label}`); };
const equal = (a,b,label) => assert.equal(stringify(a), stringify(b), label);
const exec = (args, name) => { const r=spawnSync(opts.setup,args,{cwd:repo,encoding:'utf8'}); operationLog.push({name,argv:[opts.setup,...args],exit:r.status,stderr:r.stderr}); assert.equal(r.status,0,name);return parse(r.stdout.trim()); };
const expected = exec(['--mode','expected','--expected',opts.expected], 'read original typed expectations');
const snapshot = async name => { const s=exec(['--mode','snapshot','--root',opts.root,'--input',opts.input],name);await writeFile(resolve(opts.root,`${name}.json`), stringify(s,null,2));return s; };
function unchanged(before,after){equal(before.state.schema,after.state.schema,'schema preserved');for(const [table,value] of Object.entries(before.state.tables)){
 if(table!=='node_drafts'){equal(value,after.state.tables[table],`independent table ${table}`);continue;}
 const id=value.columns.indexOf('node_id');const allowed=['document','draft_version','updated_at'].map(c=>value.columns.indexOf(c));
 const original=value.rows,actual=after.state.tables[table].rows;assert.equal(original.length,actual.length,'Draft row count');
 for(const row of original){const got=actual.find(r=>r[id]===row[id]);assert.ok(got,'Draft still exists');for(let c=0;c<row.length;c++)if(row[id]!==input.target.ID||!allowed.includes(c))equal(row[c],got[c],`Draft ${row[id]} ${value.columns[c]} preserved`);}
}}
function checkDraft(d,stage,start,end){equal(d.document,expected.documents[stage],`${stage} full typed Document`);assert.equal(String(d.draft_version),String(expected.versions[stage]),`${stage} exact version`);assert.equal(d.node_id,expected.metadata.NodeID);assert.equal(d.created_at,expected.metadata.CreatedAt);assert.equal(d.last_applied_revision,expected.metadata.LastAppliedRevision);if(start){const time=Date.parse(d.updated_at);assert.ok(time>=start-2&&time<=end+2,'actual writer UpdatedAt in operation interval');}}
async function stop(p){if(!p||p.exitCode!==null)return;const done=new Promise((r,j)=>{p.once('exit',(code,signal)=>r({code,signal}));p.once('error',j)});p.kill('SIGTERM');const result=await Promise.race([done,delay(10000).then(()=>{throw new Error(`Process ${p.pid} failed to stop`);})]);processes.push({pid:p.pid,stopped:result});}
async function cdp(method,params={}){const id=++seq;return new Promise((resolve,reject)=>{const timer=setTimeout(()=>{calls.delete(id);reject(new Error(`CDP timeout ${method}`));},20000);calls.set(id,{resolve:v=>{clearTimeout(timer);resolve(v)},reject:e=>{clearTimeout(timer);reject(e)}});socket.send(JSON.stringify({id,method,params}));});}
async function evaluate(expression){const r=await cdp('Runtime.evaluate',{expression,awaitPromise:true,returnByValue:true});if(r.exceptionDetails)throw new Error(r.exceptionDetails.text+': '+(r.exceptionDetails.exception?.description??''));return r.result.value;}
const field = label => `document.querySelector('[aria-label='+${JSON.stringify(JSON.stringify(label))}+']')`;
const button = label => `Array.from(document.querySelectorAll('button')).find(b=>b.textContent.trim()===${JSON.stringify(label)})`;
const change = (label,value) => evaluate(`(()=>{const e=${field(label)};if(!e)throw Error('missing '+${JSON.stringify(label)});Object.getOwnPropertyDescriptor(e instanceof HTMLTextAreaElement?HTMLTextAreaElement.prototype:e instanceof HTMLSelectElement?HTMLSelectElement.prototype:HTMLInputElement.prototype,'value').set.call(e,${JSON.stringify(value)});e.dispatchEvent(new Event('input',{bubbles:true}));e.dispatchEvent(new Event('change',{bubbles:true}));})()`);
const click = label => evaluate(`(()=>{const e=${button(label)};if(!e||e.disabled)throw Error('disabled/missing '+${JSON.stringify(label)});e.click();})()`);
const textValues = () => evaluate(`Object.fromEntries(['inbounds','outbounds','core','raw_patch'].map(k=>[k,document.querySelector('textarea[aria-label="'+k+'"]').value]))`);
async function ready(){await until(()=>evaluate(`!!${field('inbounds')} && !${field('inbounds')}?.disabled && !!${button('Save Draft')} && !${button('Save Draft')}.disabled`),'Draft workspace ready');}
async function upload(path){const {root}=await cdp('DOM.getDocument');const {nodeId}=await cdp('DOM.querySelector',{nodeId:root.nodeId,selector:'input[aria-label="Draft JSON file"]'});assert.ok(nodeId);await cdp('DOM.setFileInputFiles',{nodeId,files:[path]});await until(()=>evaluate(`!!${button('Import and save Draft')}`),'file confirmation');}
async function browserHTTP(){return evaluate('globalThis.__draftImportHTTP');}
async function getDraft(){const raw=await evaluate(`fetch(${JSON.stringify(`/api/v1/nodes/${encodeURIComponent(input.target.ID)}/draft`)}).then(r=>r.text())`);const env=parse(raw);assert.equal(env.ok,true,'real GET');return env.data.draft;}
async function start(label){
 const config=resolve(opts.root,'controller.json');controller=spawn(opts.binary,['-config',config],{cwd:repo,stdio:['ignore','pipe','pipe'],env:{...process.env}});
 // Config owns the key; remove an inherited env override rather than supply an invalid empty value.
 processes.push({kind:'controller',pid:controller.pid,label});let log='';controller.stdout.on('data',b=>log+=b);controller.stderr.on('data',b=>log+=b);controller.on('exit',()=>{void writeFile(resolve(opts.root,`controller-${label}.log`),log)});
 await until(async()=>{try{return (await fetch(`http://127.0.0.1:${httpPort}/api/v1/nodes`)).status===200;}catch{return false;}},'normal Controller listener');
 const profile=resolve(opts.root,`chrome-${label}`);await mkdir(profile,{mode:0o700});chrome=spawn('/usr/bin/google-chrome',['--headless=new','--no-sandbox','--disable-dev-shm-usage','--no-first-run','--no-default-browser-check','--remote-debugging-port=0',`--user-data-dir=${profile}`,'about:blank'],{stdio:['ignore','pipe','pipe']});processes.push({kind:'chrome',pid:chrome.pid,label});let chromeLog='';chrome.stderr.on('data',b=>chromeLog+=b);chrome.on('exit',()=>{void writeFile(resolve(opts.root,`chrome-${label}.log`),chromeLog)});
 const port=await until(async()=>{try{return (await readFile(resolve(profile,'DevToolsActivePort'),'utf8')).split('\n')[0]}catch{return false;}},'Chrome CDP');
 const pages=await (await fetch(`http://127.0.0.1:${port}/json/list`)).json();socket=new WebSocket(pages.find(p=>p.type==='page').webSocketDebuggerUrl);await new Promise((r,j)=>{socket.onopen=r;socket.onerror=j;});
 socket.onmessage=async event=>{const m=JSON.parse(event.data);if(m.id){const p=calls.get(m.id);if(!p)return;calls.delete(m.id);m.error?p.reject(new Error(JSON.stringify(m.error))):p.resolve(m.result);return;}
  if(m.method==='Network.requestWillBeSent'&&m.params.request.url.includes('/api/v1/')){const r=m.params.request;captures.push({id:m.params.requestId,url:r.url,method:r.method,postData:r.postData,process:label});if(r.method==='POST'){const item=captures.at(-1);try{item.postData=(await cdp('Network.getRequestPostData',{requestId:m.params.requestId})).postData;}catch(e){item.requestReadError=e.message;}}}
  if(m.method==='Network.responseReceived'){const item=captures.findLast(c=>c.id===m.params.requestId&&c.process===label);if(item)item.status=m.params.response.status;}
  if(m.method==='Network.loadingFinished'){const item=captures.findLast(c=>c.id===m.params.requestId&&c.process===label);if(item){try{const b=await cdp('Network.getResponseBody',{requestId:m.params.requestId});item.body=b.base64Encoded?Buffer.from(b.body,'base64').toString():b.body;}catch(e){item.responseReadError=e.message;}}}
 };
 await cdp('Page.enable');await cdp('Network.enable',{maxTotalBufferSize:10485760,maxResourceBufferSize:2097152,maxPostDataSize:1048576});
 // A passive observer calls the same native fetch with the exact original args.
 // It reads the File and clones actual responses; no result is fabricated and
 // no request, endpoint, body or application state is replaced.
 await cdp('Page.addScriptToEvaluateOnNewDocument',{source:`(()=>{const nativeFetch=window.fetch;window.__draftImportHTTP=[];window.fetch=function(...args){const [url,init]=args;const item={url:new URL(String(url),location.href).href,method:init?.method??'GET'};window.__draftImportHTTP.push(item);const body=init?.body;if(body instanceof Blob)body.text().then(text=>item.postData=text);else if(typeof body==='string')item.postData=body;const promise=nativeFetch.apply(this,args);promise.then(response=>{item.status=response.status;response.clone().text().then(text=>item.body=text).catch(e=>item.readError=String(e));},e=>item.error=String(e));return promise;};})();`});await cdp('Page.navigate',{url:`http://127.0.0.1:${httpPort}/nodes/${encodeURIComponent(input.target.ID)}/xray`});await ready();
}
async function close(){socket?.close();socket=null;await stop(chrome);chrome=null;await stop(controller);controller=null;}
async function compareTexts(d){const t=await textValues();for(const group of ['inbounds','outbounds','core','raw_patch'])equal(parse(t[group]),d[group],`actual ${group} textarea`);}
async function compile(){const before=(await browserHTTP()).length;await click('Compile saved Draft');const entry=await until(async()=>(await browserHTTP()).slice(before).find(c=>c.url.endsWith('/draft/compile')&&c.body),'original full Compile response');const result=parse(entry.body);await writeFile(resolve(opts.root,`compile-${++compileCount}.json`),entry.body);assert.equal(result.ok,true,'normal original Compile');const c=result.data;
 assert.deepEqual(Object.keys(c).sort(),[...expected.compile.fields].sort(),'complete original 14 fields');for(const key of ['node_id','core_type','target_version','api_address'])assert.equal(c[key],expected.compile[key]);equal(c.config,c.json,'Config and final JSON');assert.equal(c.validation.valid,true);
 assert.deepEqual(c.inbound_bindings.map(x=>x.Tag).sort(),[...expected.compile.inbound_tags].sort());assert.deepEqual(c.outbound_identities.map(x=>x.Tag).sort(),[...expected.compile.outbound_tags].sort());assert.deepEqual(c.client_identities.map(x=>x.ClientID).sort(),[...expected.compile.client_ids].sort());assert.equal(c.service_identities?.length??0,Number(expected.compile.service_identities));assert.equal(c.relay_outbounds?.length??0,Number(expected.compile.relay_outbounds));await ready();return c;}
let result;
try {
 exec(['--mode','setup','--root',opts.root,'--input',opts.input,'--expected',opts.expected],'new independent fixture');
 await writeFile(resolve(opts.root,'sources.json'),JSON.stringify({argv:process.argv,hashes},null,2));
 // The caller's exact external files are preserved; no expected is made from output.
 for(const [k,b] of Object.entries({input:inputBytes,expected:expectedBytes,primary:primaryBytes,nullable:nullableBytes,edits:editsBytes}))await writeFile(resolve(opts.root,`${k}.original.json`),b,{mode:0o600});
 const portServer=createServer();await new Promise(r=>portServer.listen(0,'127.0.0.1',r));httpPort=opts.port?Number(opts.port):portServer.address().port;await new Promise(r=>portServer.close(r));
 await writeFile(resolve(opts.root,'controller.json'),JSON.stringify({database:{path:resolve(opts.root,'controller.sqlite3'),busy_timeout:'5s'},http:{enabled:true,bind_address:'127.0.0.1',port:httpPort},https:{enabled:false},secret_codec:{key_file:resolve(opts.root,'secret.key')}},null,2),{mode:0o600});
 // Avoid inheriting a caller's secret override; the newly prepared key is explicit.
 delete process.env.XUI_CONTROLLER_SECRET_KEY;delete process.env.XUI_CONTROLLER_SECRET_KEY_FILE;
 await start('first');const before=await snapshot('before');checkDraft(before.drafts[input.target.ID],'initial_target');equal(before.drafts[input.other.ID].document,expected.documents.initial_other,'other initial');
 for(const [g,t] of Object.entries(edits.invalid_texts))await change(g,t);const local=await textValues();const posts=captures.filter(c=>c.method==='POST'&&c.url.endsWith('/draft/import')).length;
 await upload(opts.primary);await click('Cancel Draft import');equal(await textValues(),local,'Cancel keeps exact four local texts');assert.equal(captures.filter(c=>c.method==='POST'&&c.url.endsWith('/draft/import')).length,posts);equal((await snapshot('cancel')).state,before.state,'Cancel zero DB writes');
 await upload(opts.primary);const startTime=Date.now();await click('Import and save Draft');await until(()=>evaluate(`!!${field('inbounds')}&&!${field('inbounds')}.disabled`),'import saved result');checkDraft(await getDraft(),'imported',startTime,Date.now());await compareTexts(expected.documents.imported);
 const request=await until(async()=>(await browserHTTP()).findLast(c=>c.url.endsWith('/draft/import')&&c.body&&c.postData),'primary request bytes');equal(request.postData,primaryBytes.toString(),'POST original File bytes');await writeFile(resolve(opts.root,'browser-first-http.json'),JSON.stringify(await browserHTTP(),null,2));const imported=await snapshot('imported');unchanged(before,imported);
 await close();await start('reopened');checkDraft(await getDraft(),'imported');await compareTexts(expected.documents.imported);unchanged(imported,await snapshot('reopened'));
 // Explicit original form edit, then original Save. Remaining complete text edits
 // are caller authored; no renderer/helper modifies or creates an oracle.
 const index=await evaluate(`Array.from(${field('Existing local inbound')}.options).find(o=>o.textContent.startsWith(${JSON.stringify(edits.edit_inbound_id)}+' · '))?.value`);assert.ok(index!==undefined);await change('Existing local inbound',index);await click('Edit inbound basic fields');await until(()=>evaluate(`!!${field('Inbound tag')}`),'original Basic form');await change('Inbound tag',edits.edit_tag);await click('Submit to local Draft');
 for(const [g,t] of Object.entries(edits.edited_texts??{}))await change(g,t);
 const editStart=Date.now();await click('Save Draft');await ready();checkDraft(await getDraft(),'edited',editStart,Date.now());await compareTexts(expected.documents.edited);await compile();unchanged(before,await snapshot('edited'));
 await upload(opts.nullable);const nullStart=Date.now();await click('Import and save Draft');await until(()=>evaluate(`${field('inbounds')}?.value==='null'&&!${field('inbounds')}.disabled`),'null saved text');checkDraft(await getDraft(),'nullable',nullStart,Date.now());await compareTexts(expected.documents.nullable);
 assert.equal(await evaluate(`document.querySelectorAll('[aria-label^="Relay source inbound "]').length`),0,'real Relay renders empty sources');
 await click('Copy saved inbound to another node');await change('Cross-node copy target',input.other.ID);assert.equal(await evaluate(`${field('Saved inbound copy source')}.options.length`),1);await click('Cancel cross-node copy');
 await click('Copy saved outbound to another node');await change('Cross-node outbound copy target',input.other.ID);assert.equal(await evaluate(`${field('Saved outbound copy source')}.options.length`),1);await click('Cancel cross-node outbound copy');
 // Real Certificates and Templates routes only read saved targets/selections.
 await cdp('Page.navigate',{url:`http://127.0.0.1:${httpPort}/certificates`});await until(()=>evaluate(`!!${button('Read saved TLS targets')}`),'Certificates normal page');
 await change('Target Node',input.target.ID);await click('Read saved TLS targets');await until(()=>evaluate(`!${button('Read saved TLS targets')}.closest('fieldset').disabled`),'saved TLS read');assert.equal(await evaluate(`${field('Binding inbound')}.options.length`),1);
 await cdp('Page.navigate',{url:`http://127.0.0.1:${httpPort}/templates`});await until(()=>evaluate(`!!${field('Template source Node')}&&${field('Template source Node')}.options.length>1`),'Templates normal page');await change('Template source Node',input.target.ID);await change('Template target Node',input.target.ID);await until(()=>evaluate(`!document.body.textContent.includes('Reading saved target Draft')`),'null target selection');assert.equal(await evaluate(`${field('Template source outbound')}.options.length`),1);
 await writeFile(resolve(opts.root,'null-consumers.png'),Buffer.from((await cdp('Page.captureScreenshot')).data,'base64'));
 await writeFile(resolve(opts.root,'browser-null-http.json'),JSON.stringify(await browserHTTP(),null,2));const nullable=await snapshot('nullable');unchanged(before,nullable);checkDraft(nullable.drafts[input.target.ID],'nullable');
 assert.equal(captures.filter(c=>c.method!=='GET'&&!/\/draft(?:\/import|\/compile)?$/.test(new URL(c.url).pathname)).length,0,'no Copy/Relay/certificate/template mutation');
 await cdp('Page.navigate',{url:`http://127.0.0.1:${httpPort}/nodes/${encodeURIComponent(input.target.ID)}/xray`});await ready();for(const [g,t]of Object.entries(edits.restored_texts))await change(g,t);const restoreStart=Date.now();await click('Save Draft');await ready();checkDraft(await getDraft(),'restored',restoreStart,Date.now());await compareTexts(expected.documents.restored);await compile();unchanged(before,await snapshot('restored'));
 await writeFile(resolve(opts.root,'browser-restored-http.json'),JSON.stringify(await browserHTTP(),null,2));await close();for(const k of ['input','expected','primary','nullable','edits'])assert.equal(hash(await readFile(opts[k])),hashes[k],'original source unchanged');
 result={status:'passed',normal_embedded_controller:true,normal_browser:true,processes,hashes,checks:['cancel zero POST/DB/exact local','File bytes/full typed target/version/metadata','same DB/key new PID/profile readback','original form/text Save/full14 Compile','null GET/four texts/real read-only consumers','all schema/tables/rows/BLOBs/independent state'],limits:['A/applied are fixtures, no Node/Core/Agent/SSH','conditional Templates selectors are focused component evidence','typed normalization differs from authored lexical JSON','PM independent acceptance remains separate']};
} catch(e) { result={status:'failed',error:e.stack,processes,hashes};process.exitCode=1;try{if(socket)await writeFile(resolve(opts.root,'failure.png'),Buffer.from((await cdp('Page.captureScreenshot')).data,'base64'));}catch{}try{await close()}catch(cleanup){result.cleanup=cleanup.stack;} }
finally {try{await access(opts.root);await writeFile(resolve(opts.root,'result.json'),JSON.stringify(result,null,2));await writeFile(resolve(opts.root,'operations.json'),JSON.stringify(operationLog,null,2));await writeFile(resolve(opts.root,'http.json'),JSON.stringify(captures,null,2));}catch{}console.log(JSON.stringify(result));}
