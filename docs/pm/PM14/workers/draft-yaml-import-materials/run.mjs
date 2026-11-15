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
 const parent = process.env.XUI_DRAFT_IMPORT_PARENT_NETNS, namespace = readlinkSync('/proc/self/ns/net'), user = userInfo();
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

function localPorts(input, requested) {
 const sshPorts=new Set([input.target.SSHPort,input.other.SSHPort].map(Number));
 const candidates=[18080,18081,18082,18083,18084].filter(port=>!sshPorts.has(port));
 const http=requested===undefined?candidates[0]:Number(requested);
 assert.ok(Number.isInteger(http)&&http>=1&&http<=65535&&!sshPorts.has(http),'HTTP port must differ from both fixture SSHPorts');
 const cdp=candidates.find(port=>port!==http);assert.ok(cdp,'distinct local CDP port');
 return {http,cdp,fixture_ssh_ports:[...sshPorts]};
}

function processIdentity(pid, isolation) {
 const namespace=readlinkSync(`/proc/${pid}/ns/net`), status=readFileSync(`/proc/${pid}/status`,'utf8');
 const uid=Number(status.match(/^Uid:\s+(\d+)/m)[1]);
 assert.equal(namespace,isolation.namespace,'child shares the isolated namespace');assert.equal(uid,isolation.uid,'child runs as capi');
 return {namespace,uid};
}

const repo = resolve(dirname(fileURLToPath(import.meta.url)), '../../../../..');
const require = createRequire(resolve(repo, 'web/package.json'));
const { parse, stringify, isLosslessNumber } = require('lossless-json');
const opts = Object.fromEntries(process.argv.slice(2).reduce((a, v, i, all) => i % 2 === 0 ? [...a, [v.replace(/^--/, ''), all[i + 1]]] : a, []));
for (const k of ['input','expected','primary','nullable','edits','root','setup','binary']) assert.ok(opts[k], `--${k} is required`);
for (const k of Object.keys(opts)) if (k !== 'port') opts[k] = resolve(opts[k]);
const inputBytes = await readFile(opts.input), expectedBytes = await readFile(opts.expected), primaryBytes = await readFile(opts.primary), nullableBytes = await readFile(opts.nullable), editsBytes = await readFile(opts.edits);
const input = parse(inputBytes.toString()), edits = parse(editsBytes.toString()), expected = parse(expectedBytes.toString());
// These checks run before even the read-only setup mode, and before creating a DB/root.
const isolation=networkIsolation(), ports=localPorts(input,opts.port);
await assert.rejects(access(opts.root), { code: 'ENOENT' }, 'root must not exist before any setup mode');
const hash = b => createHash('sha256').update(b).digest('hex');
const hashes = Object.fromEntries(['input','expected','primary','nullable','edits'].map((k,i) => [k, hash([inputBytes,expectedBytes,primaryBytes,nullableBytes,editsBytes][i])]));
const sourceHead=spawnSync('git',['rev-parse','HEAD'],{cwd:repo,encoding:'utf8'});assert.equal(sourceHead.status,0,'source HEAD');
const sourceFacts={source_head:sourceHead.stdout.trim(),head_argv:['git','rev-parse','HEAD'],setup_sha256:hash(await readFile(opts.setup)),binary_sha256:hash(await readFile(opts.binary)),runner_sha256:hash(await readFile(fileURLToPath(import.meta.url))),environment:Object.fromEntries(['HOME','CODEX_HOME','PATH','GOCACHE','GOMODCACHE','GOTMPDIR','GOFLAGS','GOPROXY','GOSUMDB','GOTOOLCHAIN'].map(k=>[k,process.env[k]??null]))};
let controller, chrome, socket, seq = 0, calls = new Map(), captures = [], processes = [], httpPort=ports.http, compileCount = 0;
const operationLog = [], numericEvidence = [], compileBoundaries = [];
let phase = 'read external sources', prepared;
const delay = ms => new Promise(r => setTimeout(r,ms));
const until = async (test, label) => { const end=Date.now()+25000; while(Date.now()<end){const v=await test();if(v)return v;await delay(100);}throw new Error(`Timed out: ${label}`); };
// JSON objects have unordered members. Compare every key/value while retaining
// array order and exact numeric text; YAML's mature maps can reorder raw keys.
const canonical = v => v === null || typeof v !== 'object' || isLosslessNumber(v) ? v : Array.isArray(v) ? v.map(canonical) : Object.fromEntries(Object.keys(v).sort().map(k=>[k,canonical(v[k])]));
const equal = (a,b,label) => assert.equal(stringify(canonical(a)), stringify(canonical(b)), label);
const exec = (args, name) => { const r=spawnSync(opts.setup,args,{cwd:repo,encoding:'utf8'}); operationLog.push({name,argv:[opts.setup,...args],exit:r.status,stderr:r.stderr}); assert.equal(r.status,0,name);return parse(r.stdout.trim()); };
const typedDocuments = exec(['--mode','expected','--expected',opts.expected], 'read original typed Document values without dropping raw constraints').documents;
const versionKeys={initial_target:'initial',imported:'after_primary_import',edited:'after_explicit_edit_save',nullable:'after_nullable_import',restored:'after_restore_save'};
const snapshot = async name => { const s=exec(['--mode','snapshot','--root',opts.root,'--input',opts.input],name);await writeFile(resolve(opts.root,`${name}.json`), stringify(s,null,2));return s; };
function numberTokens(value, tokens=new Set()) {if(isLosslessNumber(value)||typeof value==='number')tokens.add(String(value));else if(value&&typeof value==='object')for(const child of Object.values(value))numberTokens(child,tokens);return tokens;}
for(const token of expected.numeric_tokens){
 assert.equal(typeof token,'string','numeric_tokens original string member');
 // Never parse YAML with lossless-json or manufacture expected from a reader.
 const files=Object.entries({primary:input.primary,nullable:input.nullable}).filter(([,v])=>numberTokens(v).has(token)).map(([name])=>name);
 assert.ok(files.length||[input.initial_target,input.initial_other,...Object.values(typedDocuments)].some(v=>numberTokens(v).has(token))||Object.values(expected.versions).some(v=>String(v)===token),'numeric token has an applicable original literal/value/version');numericEvidence.push({token,files,stages:[]});
}
function checkNumbers(d,stage){for(const item of numericEvidence){const inDocument=numberTokens(typedDocuments[stage]).has(item.token),version=stage==='initial_other'?input.initial_other.draft_version:expected.versions[versionKeys[stage]],inVersion=String(version)===item.token;if(inDocument)assert.ok(numberTokens(d.document).has(item.token),`${stage} saved numeric token ${item.token}`);if(inVersion)assert.equal(String(d.draft_version),item.token,`${stage} exact numeric version`);if(inDocument||inVersion)item.stages.push(stage);}}
for(const key of ['other_draft','node_A','applied'])assert.equal(typeof expected.preserve[key],'string',`original preserve.${key} description`);
assert.equal(typeof expected.metadata.updated_at_rule,'string','original UpdatedAt rule');
assert.equal(typeof expected.compile.nullable_before_explicit_restore_error,'string','original optional failure code');
const compileFields=['node_id','core_type','target_version','api_address','config','json','client_identities','service_identities','relay_outbounds','inbound_bindings','outbound_identities','warnings','validation','trace'];
assert.deepEqual([...expected.compile.required_fields].sort(),[...compileFields].sort(),'exact original 14 fields');
const compileResponses={edited:expected.compile.full_responses.edited??expected.compile.full_responses.after_explicit_edit_save,restored:expected.compile.full_responses.restored??expected.compile.full_responses.after_restore_save};
for(const stage of ['edited','restored']){const full=compileResponses[stage];assert.deepEqual(Object.keys(full).sort(),[...compileFields].sort(),`${stage} complete prewritten response`);equal(full.config,full.json,`${stage} prewritten Config/json`);}
function unchanged(before,after){equal(before.drafts[input.other.ID],after.drafts[input.other.ID],'other complete six-field Draft preserved');equal(before.drafts[input.target.ID].last_applied_revision,after.drafts[input.target.ID].last_applied_revision,'applied pointer preserved');equal(before.state.tables.traffic_counters,after.state.tables.traffic_counters,'local A fixture preserved');for(const table of expected.preserve.tables){assert.ok(Object.hasOwn(before.state.tables,table),`sealed preserved table ${table}`);}equal(before.state.schema,after.state.schema,'schema preserved');for(const [table,value] of Object.entries(before.state.tables)){
 if(table!=='node_drafts'){equal(value,after.state.tables[table],`independent table ${table}`);continue;}
 const id=value.columns.indexOf('node_id');const allowed=['document','draft_version','updated_at'].map(c=>value.columns.indexOf(c));
 const original=value.rows,actual=after.state.tables[table].rows;assert.equal(original.length,actual.length,'Draft row count');
 for(const row of original){const got=actual.find(r=>r[id]===row[id]);assert.ok(got,'Draft still exists');for(let c=0;c<row.length;c++)if(row[id]!==input.target.ID||!allowed.includes(c))equal(row[c],got[c],`Draft ${row[id]} ${value.columns[c]} preserved`);}
}}
function fixtureMarkers(before){
 const row=(table,key)=>{const t=before.state.tables[table];const r=t.rows.find(row=>Object.entries(key).every(([k,v])=>row[t.columns.indexOf(k)]===v));assert.ok(r,`nonempty fixture ${table}`);return Object.fromEntries(t.columns.map((k,i)=>[k,r[i]]));};
 const a=input.a_marker,b=input.b_marker;
 for(const [kind,id] of [['node',a.node_id],['client',a.client_id]]){const r=row('traffic_counters',{scope_type:kind,scope_id:id});equal(r.uplink_total,a.uplink,'A fixture uplink');equal(r.downlink_total,a.downlink,'A fixture downlink');}
 const u=row('client_traffic_usage',{client_id:b.client_id});for(const [k,v]of Object.entries({lifetime_uplink:b.uplink,lifetime_downlink:b.downlink,cycle_uplink:b.uplink,cycle_downlink:b.downlink}))equal(u[k],v,`B fixture ${k}`);
 const w=row('client_contribution_watermarks',{node_id:a.node_id,client_id:a.client_id});equal(w.uplink_high_watermark,a.uplink,'watermark uplink');equal(w.downlink_high_watermark,a.downlink,'watermark downlink');
 const h=row('client_contribution_history',{node_id:a.node_id,client_id:b.client_id});equal(h.uplink_delta,b.uplink,'immutable history uplink');equal(h.downlink_delta,b.downlink,'immutable history downlink');
}
function checkDraft(d,stage,start,end){assert.deepEqual(Object.keys(d).sort(),['node_id','draft_version','document','created_at','updated_at','last_applied_revision'].sort(),'complete saved six fields');checkNumbers(d,stage);assert.ok(Object.hasOwn(expected.versions,versionKeys[stage]),`sealed version key ${versionKeys[stage]}`);equal(d.document,typedDocuments[stage],`${stage} full typed Document`);assert.equal(String(d.draft_version),String(expected.versions[versionKeys[stage]]),`${stage} exact version`);assert.equal(d.node_id,expected.metadata.node_id);assert.equal(d.created_at,expected.metadata.created_at);assert.equal(d.last_applied_revision,expected.metadata.last_applied_revision);if(stage==='initial_target')assert.equal(d.updated_at,input.initial_target.updated_at,'initial saved UpdatedAt');if(start){const time=Date.parse(d.updated_at);assert.ok(time>=start-2&&time<=end+2,'actual writer UpdatedAt in operation interval');}}
async function stop(p){if(!p||p.exitCode!==null)return;const done=new Promise((r,j)=>{p.once('exit',(code,signal)=>r({code,signal}));p.once('error',j)});p.kill('SIGTERM');const result=await Promise.race([done,delay(10000).then(()=>{throw new Error(`Process ${p.pid} failed to stop`);})]);processes.push({pid:p.pid,stopped:result});}
async function cdp(method,params={}){const id=++seq;return new Promise((resolve,reject)=>{const timer=setTimeout(()=>{calls.delete(id);reject(new Error(`CDP timeout ${method}`));},20000);calls.set(id,{resolve:v=>{clearTimeout(timer);resolve(v)},reject:e=>{clearTimeout(timer);reject(e)}});socket.send(JSON.stringify({id,method,params}));});}
async function evaluate(expression){const r=await cdp('Runtime.evaluate',{expression,awaitPromise:true,returnByValue:true});if(r.exceptionDetails)throw new Error(r.exceptionDetails.text+': '+(r.exceptionDetails.exception?.description??''));return r.result.value;}
const field = label => `document.querySelector('[aria-label='+${JSON.stringify(JSON.stringify(label))}+']')`;
const button = label => `Array.from(document.querySelectorAll('button')).find(b=>b.textContent.trim()===${JSON.stringify(label)})`;
const change = (label,value) => evaluate(`(()=>{const e=${field(label)};if(!e)throw Error('missing '+${JSON.stringify(label)});Object.getOwnPropertyDescriptor(e instanceof HTMLTextAreaElement?HTMLTextAreaElement.prototype:e instanceof HTMLSelectElement?HTMLSelectElement.prototype:HTMLInputElement.prototype,'value').set.call(e,${JSON.stringify(value)});e.dispatchEvent(new Event('input',{bubbles:true}));e.dispatchEvent(new Event('change',{bubbles:true}));})()`);
const click = label => evaluate(`(()=>{const e=${button(label)};if(!e||e.disabled)throw Error('disabled/missing '+${JSON.stringify(label)});e.click();})()`);
const textValues = () => evaluate(`Object.fromEntries(['inbounds','outbounds','core','raw_patch'].map(k=>[k,document.querySelector('textarea[aria-label="'+k+'"]').value]))`);
async function ready(){await until(()=>evaluate(`!!${field('inbounds')} && !${field('inbounds')}?.disabled && !!${button('Save Draft')} && !${button('Save Draft')}.disabled`),'Draft workspace ready');}
async function upload(path){const format=await evaluate(`${field('Draft import format')}.value`);if(format!=='yaml')await change('Draft import format','yaml');const {root}=await cdp('DOM.getDocument');const {nodeId}=await cdp('DOM.querySelector',{nodeId:root.nodeId,selector:'input[aria-label="Draft YAML file"]'});assert.ok(nodeId);await cdp('DOM.setFileInputFiles',{nodeId,files:[path]});await until(()=>evaluate(`!!document.querySelector('[aria-label="Confirm Draft YAML import"]')&&!!${button('Import and save Draft')}`),'explicit YAML File confirmation');}
async function browserHTTP(){return evaluate('globalThis.__draftImportHTTP');}
async function getDraft(){const raw=await evaluate(`fetch(${JSON.stringify(`/api/v1/nodes/${encodeURIComponent(input.target.ID)}/draft`)}).then(r=>r.text())`);const env=parse(raw);assert.equal(env.ok,true,'real GET');return env.data.draft;}
async function start(label){
 const config=resolve(opts.root,'controller.json');controller=spawn(opts.binary,['-config',config],{cwd:repo,stdio:['ignore','pipe','pipe'],env:{...process.env}});
 // Config owns the key; remove an inherited env override rather than supply an invalid empty value.
 processes.push({kind:'controller',pid:controller.pid,label});let log='';controller.stdout.on('data',b=>log+=b);controller.stderr.on('data',b=>log+=b);controller.on('exit',()=>{void writeFile(resolve(opts.root,`controller-${label}.log`),log)});
 Object.assign(processes.at(-1),processIdentity(controller.pid,isolation));
 await until(async()=>{try{return (await fetch(`http://127.0.0.1:${httpPort}/api/v1/nodes`)).status===200;}catch{return false;}},'normal Controller listener');
 const profile=resolve(opts.root,`chrome-${label}`);await mkdir(profile,{mode:0o700});chrome=spawn('/usr/bin/google-chrome',['--headless=new','--no-sandbox','--disable-dev-shm-usage','--no-first-run','--no-default-browser-check',`--remote-debugging-port=${ports.cdp}`,`--user-data-dir=${profile}`,'about:blank'],{stdio:['ignore','pipe','pipe']});processes.push({kind:'chrome',pid:chrome.pid,label});let chromeLog='';chrome.stderr.on('data',b=>chromeLog+=b);chrome.on('exit',()=>{void writeFile(resolve(opts.root,`chrome-${label}.log`),chromeLog)});
 Object.assign(processes.at(-1),processIdentity(chrome.pid,isolation));
 const pages=await until(async()=>{try{const response=await fetch(`http://127.0.0.1:${ports.cdp}/json/list`);if(!response.ok)return false;const pages=await response.json();return pages.some(p=>p.type==='page')?pages:false;}catch{return false;}},'Chrome CDP');
 socket=new WebSocket(pages.find(p=>p.type==='page').webSocketDebuggerUrl);await new Promise((r,j)=>{socket.onopen=r;socket.onerror=j;});
 socket.onmessage=async event=>{const m=JSON.parse(event.data);if(m.id){const p=calls.get(m.id);if(!p)return;calls.delete(m.id);m.error?p.reject(new Error(JSON.stringify(m.error))):p.resolve(m.result);return;}
  if(m.method==='Network.requestWillBeSent'&&m.params.request.url.includes('/api/v1/')){const r=m.params.request;captures.push({id:m.params.requestId,url:r.url,method:r.method,headers:r.headers,postData:r.postData,process:label});if(r.method==='POST'){const item=captures.at(-1);try{item.postData=(await cdp('Network.getRequestPostData',{requestId:m.params.requestId})).postData;}catch(e){item.requestReadError=e.message;}}}
  if(m.method==='Network.responseReceived'){const item=captures.findLast(c=>c.id===m.params.requestId&&c.process===label);if(item)item.status=m.params.response.status;}
  if(m.method==='Network.loadingFinished'){const item=captures.findLast(c=>c.id===m.params.requestId&&c.process===label);if(item){try{const b=await cdp('Network.getResponseBody',{requestId:m.params.requestId});item.body=b.base64Encoded?Buffer.from(b.body,'base64').toString():b.body;}catch(e){item.responseReadError=e.message;}}}
 };
 await cdp('Page.enable');await cdp('Network.enable',{maxTotalBufferSize:10485760,maxResourceBufferSize:2097152,maxPostDataSize:1048576});
 // A passive observer calls the same native fetch with the exact original args.
 // It reads the File and clones actual responses; no result is fabricated and
 // no request, endpoint, body or application state is replaced.
 await cdp('Page.addScriptToEvaluateOnNewDocument',{source:`(()=>{const nativeFetch=window.fetch;window.__draftImportHTTP=[];window.fetch=function(...args){const [url,init]=args;const item={url:new URL(String(url),location.href).href,method:init?.method??'GET',content_type:new Headers(init?.headers).get('Content-Type')};window.__draftImportHTTP.push(item);const body=init?.body;if(body instanceof Blob)body.text().then(text=>item.postData=text);else if(typeof body==='string')item.postData=body;const promise=nativeFetch.apply(this,args);promise.then(response=>{item.status=response.status;response.clone().text().then(text=>item.body=text).catch(e=>item.readError=String(e));},e=>item.error=String(e));return promise;};})();`});await cdp('Page.navigate',{url:`http://127.0.0.1:${httpPort}/nodes/${encodeURIComponent(input.target.ID)}/xray`});await ready();
}
async function close(){socket?.close();socket=null;await stop(chrome);chrome=null;await stop(controller);controller=null;}
async function compareTexts(d){const t=await textValues();for(const group of ['inbounds','outbounds','core','raw_patch'])equal(parse(t[group]),d[group],`actual ${group} textarea`);}
async function compile(stage){const savedBefore=await snapshot(`before-compile-${stage}`);const before=(await browserHTTP()).length;await click('Compile saved Draft');const entry=await until(async()=>(await browserHTTP()).slice(before).find(c=>c.url.endsWith('/draft/compile')&&c.body),'original full Compile response');const result=parse(entry.body);await writeFile(resolve(opts.root,`compile-${++compileCount}.json`),entry.body);assert.equal(result.ok,true,'normal original Compile');const c=result.data;
 assert.deepEqual(Object.keys(c).sort(),[...expected.compile.required_fields].sort(),'complete original 14 fields');for(const key of ['node_id','core_type','target_version','api_address'])assert.equal(c[key],expected.compile[key]);equal(c.config,c.json,'Config and final JSON');assert.equal(c.validation.valid,true);
 const ci=c.client_identities.find(row=>row.ClientID===expected.compile.selected_client_id);assert.ok(ci,'sealed selected Client identity');assert.equal(ci.CoreEmail,expected.compile.stat_identity);
 const ib=c.inbound_bindings.find(row=>row.InboundID===expected.compile.inbound_id);assert.ok(ib,'sealed inbound identity');assert.ok(ib.ClientIDs.includes(expected.compile.selected_client_id),'selected Client binding');
 assert.deepEqual(c.outbound_identities.map(row=>row.OutboundID).sort(),[...expected.compile.outbound_ids].sort(),'sealed outbound IDs');
 const inbound=c.config.inbounds.find(row=>row.tag===ib.Tag);assert.ok(inbound.settings.clients.some(row=>row.email===expected.compile.stat_identity),'compiled stat identity');
 const source=typedDocuments[stage].inbounds.find(row=>row.id===expected.compile.inbound_id);assert.ok(source,'sealed source inbound');if(source.default_outbound_id){const target=c.outbound_identities.find(row=>row.OutboundID===source.default_outbound_id);assert.ok(target,'sealed default outbound');assert.ok(c.config.routing.rules.some(row=>row.inboundTag?.includes(ib.Tag)&&row.outboundTag===target.Tag),'compiled source route mapping');}
 for(const key of ['service_identities','relay_outbounds']){assert.deepEqual(expected.compile[key],[],'sealed no-member array');assert.ok(c[key]===null||Array.isArray(c[key]),`original ${key} null/array boundary`);if(c[key]!==null)equal(c[key],expected.compile[key],`original ${key} no members`);}
 equal(c,compileResponses[stage],`${stage} complete prewritten 14-field Compile response`);equal(await snapshot(`after-compile-${stage}`),savedBefore,'Compile leaves all six fields/schema/29 tables/columns/rows/BLOB unchanged');compileBoundaries.push({stage,service_identities:c.service_identities,relay_outbounds:c.relay_outbounds,complete_response_compared:true});await ready();return c;}
let result;
try {
 phase='new fixture';prepared=exec(['--mode','setup','--root',opts.root,'--input',opts.input,'--expected',opts.expected],'new independent fixture');
 await writeFile(resolve(opts.root,'fixture-preparation.json'),stringify(prepared,null,2));
 await writeFile(resolve(opts.root,'sources.json'),JSON.stringify({argv:process.argv,hashes,...sourceFacts},null,2));
 await writeFile(resolve(opts.root,'network-isolation.json'),JSON.stringify({...isolation,ports},null,2));
 // The caller's exact external files are preserved; no expected is made from output.
 for(const [k,b] of Object.entries({input:inputBytes,expected:expectedBytes,primary:primaryBytes,nullable:nullableBytes,edits:editsBytes}))await writeFile(resolve(opts.root,`${k}.original.${k==='primary'||k==='nullable'?'yaml':'json'}`),b,{mode:0o600});
 await writeFile(resolve(opts.root,'controller.json'),JSON.stringify({database:{path:resolve(opts.root,'controller.sqlite3'),busy_timeout:'5s'},http:{enabled:true,bind_address:'127.0.0.1',port:httpPort},https:{enabled:false},secret_codec:{key_file:resolve(opts.root,'secret.key')}},null,2),{mode:0o600});
 // Avoid inheriting a caller's secret override; the newly prepared key is explicit.
 delete process.env.XUI_CONTROLLER_SECRET_KEY;delete process.env.XUI_CONTROLLER_SECRET_KEY_FILE;
 for(const key of ['HTTP_ENABLED','HTTP_BIND_ADDRESS','HTTP_PORT','HTTPS_ENABLED','HTTPS_BIND_ADDRESS','HTTPS_PORT'])delete process.env[`XUI_CONTROLLER_${key}`];
 phase='initial GET and fixture';await start('first');const before=await snapshot('before');assert.equal(Object.keys(before.state.tables).length,29,'complete original 29 tables');for(const table of expected.preserve.tables)assert.ok(Object.hasOwn(before.state.tables,table),`sealed preserved table ${table}`);fixtureMarkers(before);equal(before.drafts[input.target.ID],{...input.initial_target,document:typedDocuments.initial_target},'initial complete target six fields');equal(before.drafts[input.other.ID],{...input.initial_other,document:typedDocuments.initial_other},'initial complete other six fields');checkDraft(before.drafts[input.target.ID],'initial_target');equal(before.drafts[input.other.ID].document,typedDocuments.initial_other,'other initial');checkNumbers(before.drafts[input.other.ID],'initial_other');
 phase='cancel';for(const [g,t] of Object.entries(edits.invalid_texts))await change(g,t);const local=await textValues();const posts=captures.filter(c=>c.method==='POST'&&c.url.endsWith('/draft/import')).length;
 await upload(opts.primary);await click('Cancel Draft import');const canceledTexts=await textValues(),canceled=await snapshot('cancel');const cancelActual={import_POST_count:captures.filter(c=>c.method==='POST'&&c.url.endsWith('/draft/import')).length-posts,DB_changes:stringify(canceled.state)===stringify(before.state)?0:1,local_text_changes:Object.keys(local).filter(k=>local[k]!==canceledTexts[k]).length};for(const key of ['import_POST_count','DB_changes','local_text_changes'])assert.equal(String(cancelActual[key]),String(expected.cancel[key]),`sealed cancel ${key}`);equal(canceledTexts,local,'Cancel keeps exact four local texts');equal(canceled.state,before.state,'Cancel zero DB writes');await writeFile(resolve(opts.root,'cancel-constraints.json'),stringify({expected:expected.cancel,actual:cancelActual},null,2));
 phase='primary File import';await upload(opts.primary);const startTime=Date.now();await click('Import and save Draft');await until(()=>evaluate(`!!${field('inbounds')}&&!${field('inbounds')}.disabled`),'import saved result');checkDraft(await getDraft(),'imported',startTime,Date.now());await compareTexts(typedDocuments.imported);
 const request=await until(async()=>(await browserHTTP()).findLast(c=>c.url.endsWith('/draft/import')&&c.body&&c.postData),'primary request bytes');equal(request.postData,primaryBytes.toString(),'POST original File bytes');assert.equal(request.content_type,'application/yaml');assert.equal(request.status,200);await writeFile(resolve(opts.root,'browser-first-http.json'),JSON.stringify(await browserHTTP(),null,2));const imported=await snapshot('imported');assert.equal(parse(request.body).ok,true);equal(parse(request.body).data,imported.drafts[input.target.ID],'complete six-field actual import return and same DB GET');unchanged(before,imported);
 phase='same DB/key reopen';await close();await start('reopened');checkDraft(await getDraft(),'imported');equal(await getDraft(),imported.drafts[input.target.ID],'same DB/key new PID/profile complete six-field GET');await compareTexts(typedDocuments.imported);const reopened=await snapshot('reopened');equal(imported.state,reopened.state,'same DB/key reopen and GET zero DB writes');unchanged(imported,reopened);
 // The original Basic Submit must produce the entire sealed local value before
 // Save; no subsequent text overwrite can mask a form losing unchanged fields.
 phase='original Basic Submit';const index=await evaluate(`Array.from(${field('Existing local inbound')}.options).find(o=>o.textContent.startsWith(${JSON.stringify(edits.edit_inbound_id)}+' · '))?.value`);assert.ok(index!==undefined);await change('Existing local inbound',index);await click('Edit inbound basic fields');await until(()=>evaluate(`!!${field('Inbound tag')}`),'original Basic form');await change('Inbound tag',edits.edit_tag);await click('Submit to local Draft');
 await compareTexts(typedDocuments.edited);equal((await snapshot('basic-local')).state,reopened.state,'Basic Submit is local and leaves the complete DB unchanged');
 assert.equal(Object.keys(edits.edited_texts??{}).length,0,'Basic Submit must produce the whole sealed edited Document without a text overwrite');
 phase='edited Save and Compile';const editStart=Date.now();await click('Save Draft');await ready();checkDraft(await getDraft(),'edited',editStart,Date.now());await compareTexts(typedDocuments.edited);await compile('edited');unchanged(before,await snapshot('edited'));
 phase='nullable File import';const nullHTTPStart=(await browserHTTP()).length;await upload(opts.nullable);const nullStart=Date.now();await click('Import and save Draft');await until(()=>evaluate(`${field('inbounds')}?.value==='null'&&!${field('inbounds')}.disabled`),'null saved text');checkDraft(await getDraft(),'nullable',nullStart,Date.now());await compareTexts(typedDocuments.nullable);const nullRequest=await until(async()=>(await browserHTTP()).slice(nullHTTPStart).find(c=>c.url.endsWith('/draft/import')&&c.body&&c.postData),'nullable original File request');equal(nullRequest.postData,nullableBytes.toString(),'nullable POST original File bytes');assert.equal(nullRequest.content_type,'application/yaml');assert.equal(nullRequest.status,200);assert.equal(parse(nullRequest.body).ok,true);const nullableSaved=await snapshot('nullable-saved');equal(parse(nullRequest.body).data,nullableSaved.drafts[input.target.ID],'nullable complete saved six-field import return');await writeFile(resolve(opts.root,'browser-null-import-http.json'),JSON.stringify(await browserHTTP(),null,2));
 phase='nullable read-only consumers';assert.equal(await evaluate(`document.querySelectorAll('[aria-label^="Relay source inbound "]').length`),0,'real Relay renders empty sources');
 await click('Copy saved inbound to another node');await change('Cross-node copy target',input.other.ID);assert.equal(await evaluate(`${field('Saved inbound copy source')}.options.length`),1);await click('Cancel cross-node copy');
 await click('Copy saved outbound to another node');await change('Cross-node outbound copy target',input.other.ID);assert.equal(await evaluate(`${field('Saved outbound copy source')}.options.length`),1);await click('Cancel cross-node outbound copy');
 // Real Certificates, Clients and Templates routes only read saved targets/selections.
 await cdp('Page.navigate',{url:`http://127.0.0.1:${httpPort}/certificates`});await until(()=>evaluate(`!!${button('Read saved TLS targets')}`),'Certificates normal page');
 await change('Target Node',input.target.ID);await click('Read saved TLS targets');await until(()=>evaluate(`!${button('Read saved TLS targets')}.closest('fieldset').disabled`),'saved TLS read');assert.equal(await evaluate(`${field('Binding inbound')}.options.length`),1);
 const selectedBinding=input.bindings.find(binding=>binding.NodeID===input.target.ID&&binding.ClientID===expected.compile.selected_client_id);assert.ok(selectedBinding,'sealed selected target Binding');
 await cdp('Page.navigate',{url:`http://127.0.0.1:${httpPort}/clients`});await until(()=>evaluate(`!!${field('Exact Client ID')}`),'Clients normal page');await change('Exact Client ID',expected.compile.selected_client_id);await click('Read identity');
 await until(()=>evaluate(`!!${field('Saved Node')}&&!${field('Saved Node')}.disabled&&Array.from(${field('Saved Node')}.options).some(o=>o.value===${JSON.stringify(input.target.ID)})`),'saved Client identity and Node options');await change('Saved Node',input.target.ID);
 await until(()=>evaluate(`!!${button('Save Binding')}&&!${button('Reload saved Binding')}.disabled`),'automatic saved Binding read');
 const clientDraftRequest=await until(async()=>(await browserHTTP()).find(c=>c.url.endsWith(`/api/v1/nodes/${encodeURIComponent(input.target.ID)}/draft`)&&c.body),'Clients automatic DraftView GET');const clientDraft=parse(clientDraftRequest.body);assert.equal(clientDraft.ok,true);checkDraft(clientDraft.data.draft,'nullable');assert.equal(clientDraft.data.draft.document.inbounds,null,'Clients saved inbounds remain null');
 const savedBinding=clientDraft.data.node_clients.find(client=>client.ClientID===expected.compile.selected_client_id)?.Binding;assert.ok(savedBinding,'original selected saved Binding');equal(savedBinding.InboundIDs,selectedBinding.InboundIDs,'original saved inbound references');
 for(const id of selectedBinding.InboundIDs){const unavailable=field(`Unavailable inbound ${id}`);assert.equal(await evaluate(`${unavailable}?.checked`),true,`original unavailable inbound ${id} stays checked`);assert.ok(await evaluate(`${unavailable}.closest('label').textContent.includes(${JSON.stringify(`Saved reference unavailable in this Draft: ${id}.`)})`),`missing explanation for ${id}`);}
 assert.equal(await evaluate(`${button('Save Binding')}.disabled`),true,'missing references disable Save Binding');
 await cdp('Page.navigate',{url:`http://127.0.0.1:${httpPort}/templates`});await until(()=>evaluate(`!!${field('Template source Node')}&&${field('Template source Node')}.options.length>1`),'Templates normal page');await change('Template source Node',input.target.ID);await change('Template target Node',input.target.ID);await until(()=>evaluate(`!document.body.textContent.includes('Reading saved target Draft')`),'null target selection');assert.equal(await evaluate(`${field('Template source outbound')}.options.length`),1);
 await writeFile(resolve(opts.root,'null-consumers.png'),Buffer.from((await cdp('Page.captureScreenshot')).data,'base64'));
 await writeFile(resolve(opts.root,'browser-null-http.json'),JSON.stringify(await browserHTTP(),null,2));const nullable=await snapshot('nullable');equal(nullable.state,nullableSaved.state,'all five nullable consumers and Clients only read complete DB state');unchanged(before,nullable);checkDraft(nullable.drafts[input.target.ID],'nullable');
 assert.equal(captures.filter(c=>c.method!=='GET'&&!/\/draft(?:\/import|\/compile)?$/.test(new URL(c.url).pathname)).length,0,'no Copy/Relay/certificate/Client Binding/template mutation');
 phase='explicit text restore Save and Compile';await cdp('Page.navigate',{url:`http://127.0.0.1:${httpPort}/nodes/${encodeURIComponent(input.target.ID)}/xray`});await ready();for(const [g,t]of Object.entries(edits.restored_texts))await change(g,t);const restoreStart=Date.now();await click('Save Draft');await ready();checkDraft(await getDraft(),'restored',restoreStart,Date.now());await compareTexts(typedDocuments.restored);await compile('restored');unchanged(before,await snapshot('restored'));
 await writeFile(resolve(opts.root,'browser-restored-http.json'),JSON.stringify(await browserHTTP(),null,2));await close();for(const k of ['input','expected','primary','nullable','edits'])assert.equal(hash(await readFile(opts[k])),hashes[k],'original source unchanged');
 assert.equal(compileCount,2,'exactly the two intended Compile stages');phase='complete';result={status:'passed',phase,unconsumed:prepared.unconsumed,original_constraints:{metadata:expected.metadata,cancel:expected.cancel,preserve:expected.preserve},numericEvidence,compileBoundaries,optional_failure:{expected_code:expected.compile.nullable_before_explicit_restore_error,status:'not executed'},normal_embedded_controller:true,normal_browser:true,processes,hashes,checks:['cancel zero POST/DB/exact local','File bytes/full typed target/version/metadata','same DB/key new PID/profile readback','original form/text Save/full14 Compile','null GET/four texts/real read-only consumers','all schema/tables/rows/BLOBs/independent state'],limits:['A/applied are fixtures, no Node/Core/Agent/SSH','conditional Templates selectors are focused component evidence','typed normalization differs from authored lexical JSON','PM independent acceptance remains separate']};
} catch(e) { result={status:'failed',phase,error:e.stack,processes,hashes,numericEvidence,compileBoundaries,optional_failure:{expected_code:expected.compile.nullable_before_explicit_restore_error,status:'not executed'}};try{if(socket)await writeFile(resolve(opts.root,'failure-browser-http.json'),JSON.stringify(await browserHTTP(),null,2));if(prepared)await snapshot('failure-state');}catch(evidence){result.evidence_error=evidence.stack;}process.exitCode=1;try{if(socket)await writeFile(resolve(opts.root,'failure.png'),Buffer.from((await cdp('Page.captureScreenshot')).data,'base64'));}catch{}try{await close()}catch(cleanup){result.cleanup=cleanup.stack;} }
finally {try{await access(opts.root);await writeFile(resolve(opts.root,'result.json'),JSON.stringify(result,null,2));await writeFile(resolve(opts.root,'operations.json'),JSON.stringify(operationLog,null,2));await writeFile(resolve(opts.root,'http.json'),JSON.stringify(captures,null,2));}catch{}console.log(JSON.stringify(result));}
