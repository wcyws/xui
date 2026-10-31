// Reuses the normal production/proot/service-command bridge and browser flows
// from tools/static-links-proof/run.mjs; no historical fixture/dependency access.
import assert from 'node:assert/strict';
import {readFile,writeFile,mkdir,open,readdir,appendFile,stat,readlink} from 'node:fs/promises';
import {spawn,spawnSync} from 'node:child_process';
import {resolve} from 'node:path';
import {pathToFileURL} from 'node:url';
import {createHash,randomBytes,randomUUID} from 'node:crypto';
import {createServer as netServer} from 'node:net';
import {createSocket} from 'node:dgram';
import {createServer as httpServer} from 'node:http';
const [mode,inputArgument,expectedArgument,rootArgument]=process.argv.slice(2);
const deps=resolve('.local/hy2-sudoku-native/deps'),go='/usr/local/go/bin/go';
const hash=b=>createHash('sha256').update(b).digest('hex');
async function command(program,args,name,options={}) {
 const result=spawnSync(program,args,{encoding:'utf8',...options});
 if(name)await writeFile(name,JSON.stringify({program,args,exit:result.status,signal:result.signal,stdout:result.stdout,stderr:result.stderr},null,2));
 assert.equal(result.status,0,`${program}: ${result.stderr?.slice(-1500)}`);return result;
}
async function dependencies(){
 await mkdir(deps,{recursive:true});
 await command('npm',['ci','--prefix','web'],resolve(deps,'web-install.json'));
 await command('npm',['install','--prefix',resolve(deps,'browser'),'--no-save','playwright@1.64.0'],resolve(deps,'browser-install.json'));
 await command('curl',['-fL','https://github.com/XTLS/Xray-core/releases/download/v26.7.28/Xray-linux-64.zip','-o',resolve(deps,'xray.zip')],resolve(deps,'download.json'));
 await installCore();
}
async function installCore(){
 assert.equal(hash(await readFile(resolve(deps,'xray.zip'))),'8195d909f1109b8f3d99eefe401a3c451d7bf4af71f24d3815420f77e5dd2a40');
 await mkdir(resolve(deps,'xray'),{recursive:true});await command('unzip',['-o',resolve(deps,'xray.zip'),'-d',resolve(deps,'xray')],resolve(deps,'unzip.json'));
 const v=await command(resolve(deps,'xray/xray'),['version'],resolve(deps,'core-version.json'));assert.ok(v.stdout.includes('Xray 26.7.28'));
 await command('proot',['--version'],resolve(deps,'proot-version.json'));
}
if(mode==='deps'){await dependencies();process.exit(0)}
if(mode==='install-core'){await installCore();process.exit(0)}
if(mode==='test-ui'){
 const {createServer}=await import(pathToFileURL(resolve('web/node_modules/vite/dist/node/index.js')));
 const server=await createServer({root:resolve('web'),server:{middlewareMode:true},appType:'custom'});
 const renderer=(await import(pathToFileURL(resolve('web/node_modules/react-test-renderer/index.js')))).default;
 try{for(const [file,fn] of [['SubscriptionExportDialog.test.tsx','testStaticExportDialog'],['AllClientsExportDialog.test.tsx','testAllClientsExportDialog']]){
  const mod=await server.ssrLoadModule('/src/features/export/'+file);await mod[fn](assert,renderer);console.log(file+' PASS');
 }}finally{await server.close()}process.exit(0);
}
assert.ok(['run','normal-native'].includes(mode),'run|normal-native INPUT EXPECTED NEW_RUN_ROOT');
const root=resolve(rootArgument);assert.ok(root.startsWith(resolve('.local/hy2-sudoku-native')+'/'));
await mkdir(root,{recursive:false,mode:0o700});
const inputBytes=await readFile(resolve(inputArgument)),expectedBytes=await readFile(resolve(expectedArgument));
const input=JSON.parse(inputBytes),expected=JSON.parse(expectedBytes);assert.equal(input.fixture_id,expected.fixture_id);
await writeFile(resolve(root,'input-original.json'),inputBytes,{mode:0o600});await writeFile(resolve(root,'expected-original.json'),expectedBytes,{mode:0o600});
await writeFile(resolve(root,'source-seal.json'),JSON.stringify({input_sha256:hash(inputBytes),expected_sha256:hash(expectedBytes),at:new Date().toISOString()},null,2));
const ports=input.ports,apiPort=ports.api,base=`http://127.0.0.1:${ports.controller}`;
const nodeID=input.node_id,clientID=input.client.id,inboundID=input.sources.x.inbounds[0].id;
const native=mode==='normal-native' ? await (await import('./normal-native.mjs')).normalNative(root,input,ports,deps) : null;
async function gate(label){if(native)await native.gate(label)}
const runtimeInput=structuredClone(input);
// A second explicit temporary identity is required only for the ZIP consumer.
// Seal it before DB creation; it does not replace the primary fixture identity.
runtimeInput.zip_client={...input.client,id:clientID+'-zip',name:input.client.name+' ZIP',vless_uuid:randomUUID(),hy2_auth:'zip:'+randomBytes(16).toString('hex'),xray_user_stat_identity:input.client.xray_user_stat_identity+'-zip'};
if(!runtimeInput.secret_key_base64)runtimeInput.secret_key_base64=randomBytes(32).toString('base64');
await writeFile(resolve(root,'runtime-seed.json'),JSON.stringify(runtimeInput,null,2)+'\n',{mode:0o600});
const seedPath=resolve(root,'runtime-seed.json');
const children=[];let marker,commandServer,controller;let markerEvents=[];let browserNumber=0;
async function portsFree(){
 for(const p of Object.values(ports))await new Promise((ok,reject)=>{const s=netServer();s.once('error',reject);s.listen(p,'127.0.0.1',()=>s.close(ok))});
 await new Promise((ok,reject)=>{const s=createSocket('udp4');s.once('error',reject);s.bind(ports.hy2,'127.0.0.1',()=>s.close(ok))});
}
async function start(program,args,label,env){
 const log=await open(resolve(root,label+'.log'),'a',0o600);
 const c=spawn(program,args,{detached:true,stdio:['ignore',log.fd,log.fd],env});await log.close();children.push(c);
 const procStat=await readFile(`/proc/${c.pid}/stat`,'utf8');
 await writeFile(resolve(root,`${label}-${c.pid}.pid.json`),JSON.stringify({pid:c.pid,program,args,starttime:procStat.slice(procStat.lastIndexOf(') ')+2).split(' ')[19],exe:await readlink(`/proc/${c.pid}/exe`),cwd:await readlink(`/proc/${c.pid}/cwd`),at:new Date().toISOString()}));return c;
}
async function stop(c){if(!c||c.exitCode!==null||c.signalCode!==null)return;const ended=new Promise(ok=>c.once('exit',ok));process.kill(-c.pid,'SIGTERM');await ended;}
async function waitFor(fn){for(let n=0;n<300;n++){if(await fn())return;await new Promise(ok=>setTimeout(ok,100))}throw Error('readiness timeout')}
async function ready(){try{return(await fetch(base+'/api/v1/clients')).status===200}catch{return false}}
async function record(response,name,status=200){
 const body=await response.text();await writeFile(resolve(root,name+'-response.json'),body);
 const headers=await response.headersArray();
 await writeFile(resolve(root,name+'-request.json'),JSON.stringify({url:response.url(),method:response.request().method(),body:response.request().postData(),http_status:response.status(),response_headers:headers},null,2));
 assert.equal(headers.find(h=>h.name.toLowerCase()==='x-request-id')?.value,JSON.parse(body).request_id);
 assert.equal(response.status(),status);const value=JSON.parse(body);assert.equal(value.ok,true);return value.data;
}
async function browser(label,fn){
 const {chromium}=await import(pathToFileURL(resolve(deps,'browser/node_modules/playwright/index.mjs')));
 const ctx=await chromium.launchPersistentContext(resolve(root,'p'+(++browserNumber)),{executablePath:resolve(root,'chrome'),headless:true,acceptDownloads:true,args:['--no-sandbox'],env:{...process.env,TMPDIR:'t',XUI_Sudoku_RUN_ROOT:root}});
 const page=ctx.pages()[0];page.setDefaultTimeout(30000);
 try{return await fn(page)}catch(error){await page.screenshot({path:resolve(root,label+'-failure.png')});throw error}finally{await ctx.close()}
}
let sources,configs;
async function save(which){return browser('save-'+which,async page=>{
 await page.goto(base+`/nodes/${encodeURIComponent(nodeID)}/xray`);
 const doc=sources[which],initial=structuredClone(doc);
 initial.inbounds[0].final_mask.udp=[{type:'sudoku',settings:{}}];
 assert.notDeepEqual(initial.inbounds[0].final_mask.udp,doc.inbounds[0].final_mask.udp,'edit must start before the sealed target');
 await writeFile(resolve(root,'form-starting-document-'+which+'.json'),JSON.stringify(initial,null,2));
 for(const group of ['inbounds','outbounds','core','raw_patch'])await page.getByLabel(group,{exact:true}).fill(JSON.stringify(initial[group],null,2));
 assert.deepEqual(JSON.parse(await page.getByLabel('inbounds',{exact:true}).inputValue()),initial.inbounds);
 if(which==='x'){
  const [r]=await Promise.all([page.waitForResponse(r=>r.url().endsWith('/draft')&&r.request().method()==='PATCH'),page.getByRole('button',{name:'Save Draft',exact:true}).click()]);
  const baseline=await record(r,'save-existing-hy2');assert.deepEqual(baseline.document,initial);
 }
 await page.getByLabel('Existing local FinalMask inbound',{exact:true}).selectOption('0');
 await page.getByRole('button',{name:'Edit inbound FinalMask fields',exact:true}).click();
 const form=page.getByRole('dialog',{name:'Edit inbound FinalMask fields',exact:true});
 await form.getByLabel('final_mask action',{exact:true}).selectOption('use');
 await form.getByLabel('udp action',{exact:true}).selectOption('use');
 const mask=form.getByRole('group',{name:'UDP mask 1',exact:true});
 await mask.getByLabel('type action',{exact:true}).selectOption('set');await mask.getByLabel('type value',{exact:true}).fill('sudoku');
 await mask.getByLabel('settings action',{exact:true}).selectOption('set');
 assert.deepEqual(JSON.parse(await mask.getByLabel('settings value',{exact:true}).inputValue()),{});
 await writeFile(resolve(root,'form-before-edit-'+which+'.json'),JSON.stringify({settings:await mask.getByLabel('settings value',{exact:true}).inputValue(),differs_from_sealed_target:true,original_form:await form.textContent()},null,2));
 await mask.getByLabel('settings value',{exact:true}).fill(JSON.stringify(doc.inbounds[0].final_mask.udp[0].settings,null,2));
 await writeFile(resolve(root,'finalmask-controls-'+which+'.json'),JSON.stringify({original_form:await form.textContent(),settings:await mask.getByLabel('settings value',{exact:true}).inputValue()},null,2));
 await page.screenshot({path:resolve(root,'finalmask-controls-'+which+'.png')});
 await form.getByRole('button',{name:'Submit FinalMask to local Draft',exact:true}).click();
 assert.deepEqual(JSON.parse(await page.getByLabel('inbounds',{exact:true}).inputValue()),doc.inbounds);
 const [response]=await Promise.all([page.waitForResponse(r=>r.url().endsWith('/draft')&&r.request().method()==='PATCH'),page.getByRole('button',{name:'Save Draft',exact:true}).click()]);
 const saved=await record(response,'save-'+which);assert.deepEqual(saved.document,doc);return saved;
})}
async function rereadCompile(){return browser('reopen-x',async page=>{
 const [readback]=await Promise.all([page.waitForResponse(r=>r.url().endsWith('/draft')&&r.request().method()==='GET'),page.goto(base+`/nodes/${encodeURIComponent(nodeID)}/xray`)]);
 const view=await record(readback,'reopened-draft'),saved=view.draft;assert.deepEqual(saved.document,sources.x);
 const shown={schema_version:saved.document.schema_version};for(const group of ['inbounds','outbounds','core','raw_patch'])shown[group]=JSON.parse(await page.getByLabel(group,{exact:true}).inputValue());assert.deepEqual(shown,sources.x);
 await writeFile(resolve(root,'reopened-document.json'),JSON.stringify(shown,null,2));
 await page.getByLabel('Existing local FinalMask inbound',{exact:true}).selectOption('0');await page.getByRole('button',{name:'Edit inbound FinalMask fields',exact:true}).click();
 const form=page.getByRole('dialog',{name:'Edit inbound FinalMask fields',exact:true});await form.getByLabel('final_mask action',{exact:true}).selectOption('use');await form.getByLabel('udp action',{exact:true}).selectOption('use');
 const mask=form.getByRole('group',{name:'UDP mask 1',exact:true});await mask.getByLabel('settings action',{exact:true}).selectOption('set');
 const settings=await mask.getByLabel('settings value',{exact:true}).inputValue();assert.deepEqual(JSON.parse(settings),sources.x.inbounds[0].final_mask.udp[0].settings);
 await writeFile(resolve(root,'reopened-finalmask-controls.json'),JSON.stringify({form:await form.textContent(),settings},null,2));await page.screenshot({path:resolve(root,'reopened-finalmask-controls.png')});await form.getByRole('button',{name:'Cancel FinalMask edit',exact:true}).click();
 const [response]=await Promise.all([page.waitForResponse(r=>r.url().endsWith('/draft/compile')),page.getByRole('button',{name:'Compile saved Draft',exact:true}).click()]);
 const compiled=await record(response,'reopened-compile-x');const final=compiled.config.inbounds.find(v=>v.tag===sources.x.inbounds[0].tag);
 assert.equal(final.settings.version,2);assert.equal(final.streamSettings.hysteriaSettings.version,2);
 assert.deepEqual(final.streamSettings.finalmask.udp,sources.x.inbounds[0].final_mask.udp);assert.ok(final.settings.clients.some(v=>v.auth===input.client.hy2_auth));
 await writeFile(resolve(root,'reread-proof.json'),JSON.stringify({same_db_key:true,new_controller:true,new_browser:true,full_document:true,original_finalmask_controls:true,compile_read_saved:true}));
})}
async function push(){return browser('push',async page=>{
 await page.goto(base+'/deployments');await page.getByLabel('Select a node',{exact:true}).selectOption(nodeID);
 const [response]=await Promise.all([page.waitForResponse(r=>r.url().endsWith('/push')&&r.request().method()==='POST'),page.getByRole('button',{name:'Push saved configuration',exact:true}).click()]);
 const task=await record(response,'push',202);let result;
 let reads=0;await waitFor(async()=>{const r=await fetch(base+'/api/v1/tasks/'+task.id);const raw=await r.text();await writeFile(resolve(root,`push-task-read-${++reads}.json`),JSON.stringify({url:r.url,status:r.status,headers:[...r.headers],raw},null,2));assert.equal(r.status,200);result=JSON.parse(raw);return ['succeeded','failed'].includes(result.data.status)});
 await writeFile(resolve(root,'push-result.json'),JSON.stringify(result,null,2));assert.equal(result.data.status,'succeeded');assert.equal(result.data.phase,'applied');return task.id;
})}
async function configure(page,source,format,id=clientID,navigate=true){
 if(navigate)await page.goto(base+'/clients');await page.getByRole('button',{name:'Select Client '+id,exact:true}).click();await page.getByLabel('Saved Node',{exact:true}).selectOption(nodeID);
 await page.getByRole('button',{name:'Export static links',exact:true}).click();await page.getByLabel('Export source',{exact:true}).selectOption(source);await page.getByLabel('Export format',{exact:true}).selectOption(format);
 if(format==='xray_json')await page.getByLabel('Local SOCKS port',{exact:true}).fill(String(ports.socks));
 await page.getByLabel('Export address mode '+inboundID,{exact:true}).selectOption('hostname_binding');await page.getByLabel('Export port '+inboundID,{exact:true}).fill(String(ports.hy2));await page.getByLabel('Export pin '+inboundID,{exact:true}).fill(JSON.parse(await readFile(resolve(root,'leaf-pin.json'))).sha256);
}
async function exportNative(source,which,label){return browser(label,async page=>{
 let posts=0;page.on('request',r=>{if(r.url().endsWith('/subscriptions/export'))posts++});await configure(page,source,'xray_json');
 const [response]=await Promise.all([page.waitForResponse(r=>r.url().endsWith('/subscriptions/export')),page.getByRole('button',{name:'Preview static links',exact:true}).click()]);
 const result=await record(response,label);const row=result.rows[0];assert.equal(row.status,'exportable');assert.equal(row.uri,null);assert.equal(row.source.kind,source);assert.equal(row.source.unapplied,source==='saved_draft');assert.equal(row.binding.enabled,true);assert.equal(row.center_b.eligible,true);assert.ok(row.reasons.some(v=>v.code==='standard_uri_unavailable'));
 assert.deepEqual(JSON.parse(result.artifact.content),configs[which]);assert.ok(result.artifact.content.endsWith('\n')&&!result.artifact.content.endsWith('\n\n'));assert.equal(result.artifact.filename,'xui-xray-client.json');assert.equal(result.artifact.media_type,'application/json');
 assert.equal(await page.getByLabel('Xray client JSON preview',{exact:true}).textContent(),result.artifact.content);
 const [download]=await Promise.all([page.waitForEvent('download'),page.getByRole('button',{name:'Download xui-xray-client.json',exact:true}).click()]);await download.saveAs(resolve(root,label+'.json'));assert.equal((await readFile(resolve(root,label+'.json'))).toString(),result.artifact.content);assert.equal(posts,1);
 await writeFile(resolve(root,label+'-proof.json'),JSON.stringify({posts,original_preview_blob:true,uri:null,source:row.source,runtime:row.runtime},null,2));return result;
})}
async function http(path,body,label){const r=await fetch(base+'/api/v1'+path,{method:'POST',headers:{'Content-Type':'application/json'},body:JSON.stringify(body)});const text=await r.text();await writeFile(resolve(root,label+'-http.json'),JSON.stringify({path,body,status:r.status,headers:[...r.headers],raw:text,response:JSON.parse(text)},null,2));assert.equal(r.status,200);return JSON.parse(text).data}
async function nativeHTTP(path,body,label,secret=false){
 const r=await fetch(base+'/api/v1'+path,{method:'PATCH',headers:{'Content-Type':'application/json'},body:JSON.stringify(body)});const raw=await r.text();
 await writeFile(resolve(root,label+'-http.json'),JSON.stringify({path,method:'PATCH',body:secret?'[credential request redacted]':body,status:r.status,headers:[...r.headers],raw},null,2));assert.equal(r.status,200);assert.equal(JSON.parse(raw).ok,true);
}
async function blocked(enabled){return browser('binding-'+enabled,async page=>{
 await page.goto(base+'/clients');await page.getByRole('button',{name:'Select Client '+clientID,exact:true}).click();await page.getByLabel('Saved Node',{exact:true}).selectOption(nodeID);await page.getByLabel('Binding enabled',{exact:true}).selectOption(String(enabled));
 const [r]=await Promise.all([page.waitForResponse(r=>r.url().endsWith('/assign')&&r.request().method()==='POST'),page.getByRole('button',{name:'Save Binding',exact:true}).click()]);await record(r,'binding-'+enabled);
})}
async function formatAndZIP(){
 const pin=JSON.parse(await readFile(resolve(root,'leaf-pin.json'))).sha256;
 const request={client_id:clientID,source:'applied',format:'xray_json',local_socks_port:ports.socks,selection:[{node_id:nodeID,inbound_id:inboundID,endpoint_source:'hostname_binding',advertised:{host:'',port:ports.hy2},tls:{server_name:'',pin_sha256:pin}}]};
 for(const format of ['raw','base64']){
  await gate(format+'-before');
  const r=await http('/subscriptions/export',{...request,format},format);assert.equal(r.artifact,null);assert.equal(r.rows[0].status,'unsupported');assert.ok(r.rows[0].reasons.some(v=>v.code==='unsupported_parameter'&&v.path.endsWith('.streamSettings.finalmask.udp[0].type')));
 }
 await gate('manual-before');const manual=structuredClone(request);delete manual.selection[0].endpoint_source;manual.selection[0].advertised={host:input.manual_endpoint.host,port:input.manual_endpoint.port};manual.selection[0].tls.server_name=input.manual_endpoint.server_name;
 const result=await http('/subscriptions/export',manual,'manual');assert.ok(result.artifact);const literal=structuredClone(configs.applied_x);literal.outbounds[0].settings.address=input.manual_endpoint.host;literal.outbounds[0].settings.port=input.manual_endpoint.port;literal.outbounds[0].streamSettings.tlsSettings.serverName=input.manual_endpoint.server_name;assert.deepEqual(JSON.parse(result.artifact.content),literal);
 await gate('binding-before');await blocked(false);const denied=await http('/subscriptions/export',request,'blocked');assert.equal(denied.artifact,null);assert.equal(denied.rows[0].status,'blocked');assert.ok(denied.rows[0].reasons.some(v=>v.code==='binding_disabled'));await blocked(true);
 await gate('zip-before');await browser('zip',async page=>{
  for(const [index,id] of [clientID,runtimeInput.zip_client.id].entries()){await configure(page,'applied','xray_json',id,index===0);await page.getByRole('button',{name:'Add to ZIP',exact:true}).click()}
  await page.getByRole('button',{name:'Open Client ZIP',exact:true}).click();const [r]=await Promise.all([page.waitForResponse(r=>r.url().endsWith('/export/all-clients')),page.getByRole('button',{name:'Preview Client ZIP',exact:true}).click()]);
  const value=await record(r,'zip');assert.ok(value.artifact);assert.equal(value.clients.length,2);for(const c of value.clients){assert.equal(c.result.rows[0].uri,null);assert.ok(c.result.artifact);assert.equal(await page.getByLabel('ZIP file preview '+c.client_id,{exact:true}).textContent(),c.result.artifact.content)}
  const [download]=await Promise.all([page.waitForEvent('download'),page.getByRole('button',{name:'Download xui-all-clients.zip',exact:true}).click()]);await download.saveAs(resolve(root,'blob.zip'));assert.deepEqual(await readFile(resolve(root,'blob.zip')),Buffer.from(value.artifact.content,'base64'));
  for(const c of value.clients){const e=await command('unzip',['-p',resolve(root,'blob.zip'),c.entry_name],resolve(root,'zip-'+c.client_id+'.json'));assert.equal(e.stdout,c.result.artifact.content)}
 });
 await gate('zip-null-before');const partial=await http('/subscriptions/export/all-clients',{clients:[request,{...request,client_id:runtimeInput.zip_client.id,format:'raw'}]},'zip-null');assert.equal(partial.artifact,null);assert.ok(partial.clients[0].result.artifact);assert.equal(partial.clients[1].result.artifact,null);
}
async function traffic(path,payload,label,env){
 if(native)return native.traffic(path,payload,label);
 await command(resolve(deps,'xray/xray'),['run','-test','-config',path],resolve(root,label+'-config-test.json'));
 const child=await start(resolve(deps,'xray/xray'),['run','-config',path],label,env);
 try{await waitFor(async()=>{try{await new Promise((ok,reject)=>{const s=netServer();s.once('error',reject);s.listen(ports.socks,'127.0.0.1',()=>s.close(ok))});return false}catch{return true}});
 const body=resolve(root,label+'-payload.txt');await writeFile(body,payload);
 const args=['--silent','--show-error','--max-time','8','--socks5-hostname',`127.0.0.1:${ports.socks}`,'--data-binary','@'+body,`http://127.0.0.1:${ports.marker}/marker`];
 const r=await new Promise((ok,reject)=>{
  const c=spawn('curl',args);
  let stdout='',stderr='';c.stdout.on('data',b=>stdout+=b);c.stderr.on('data',b=>stderr+=b);c.once('error',reject);c.once('exit',status=>ok({status,stdout,stderr}));
 });
 await writeFile(resolve(root,label+'-curl.json'),JSON.stringify({program:'curl',args,exit:r.status,stdout:r.stdout,stderr:r.stderr},null,2));return r;
 }finally{await stop(child)}
}

async function run(){
 await portsFree();await writeFile(resolve(root,'ports-before.json'),JSON.stringify(ports));
 if(native)await native.reuseBuild('prepare','build-prepare');else await command(go,['build','-o',resolve(root,'prepare'),'./tools/hy2-sudoku-proof/prepare.go'],resolve(root,'build-prepare.json'));
 await command(resolve(root,'prepare'),['init',root,seedPath],resolve(root,'init.json'));
 const leaf=JSON.parse(await readFile(resolve(root,'leaf-pin.json'))).sha256;
 const tokenReplace=JSON.stringify(input.sources).replaceAll(input.runtime_rule.server_certificate_file_token,native ? native.remoteRoot+'/node/var/lib/xui/proof-server.crt' : resolve(root,'node/var/lib/xui/proof-server.crt')).replaceAll(input.runtime_rule.server_key_file_token,native ? native.remoteRoot+'/node/var/lib/xui/proof-server.key' : resolve(root,'node/var/lib/xui/proof-server.key'));
 sources=JSON.parse(tokenReplace);configs=JSON.parse(JSON.stringify(expected.configs).replaceAll(input.runtime_rule.leaf_pin_token,leaf));
 // Explicit fixture-only loopback marker permission declared in runtime_rule.
 for(const doc of Object.values(sources)){const rule=input.runtime_rule.server_marker_allow;const port=Number(rule.port);doc.outbounds[0].freedom={final_rules:[{action:rule.action,network:[rule.network],ip:rule.ip,port:[{from:port,to:port}]}]}}
 await writeFile(resolve(root,'runtime-sources.json'),JSON.stringify(sources,null,2));
 // Canonicalize only existing typed wire zero fields before any Save. No
 // protocol/version/Tag is supplied here, and no exporter output is consumed.
 await command(resolve(root,'prepare'),['document-wire',root,resolve(root,'runtime-sources.json')],resolve(root,'document-wire-command.json'));
 sources=JSON.parse(await readFile(resolve(root,'document-wire.json')));
await writeFile(resolve(root,'expected-resolved.json'),JSON.stringify(configs,null,2));
 for(const binary of ['xnode','xnode-agent'])if(native)await native.reuseBuild(binary,'build-'+binary);else await command(go,['build','-o',resolve(root,binary),'./cmd/'+binary],resolve(root,'build-'+binary+'.json'),{env:{...process.env,CGO_ENABLED:'0'}});
 await command(resolve(root,'prepare'),['node-init',root,seedPath],resolve(root,'node-init.json'));
 let env={...process.env};
 if(!native){
 const nodeRoot=resolve(root,'node');await mkdir(resolve(nodeRoot,'etc/xui/agent'),{recursive:true});await mkdir(resolve(root,'service/native'),{recursive:true});await mkdir(resolve(root,'t'),{recursive:true});
 await writeFile(resolve(root,'chrome'),'#!/bin/sh\ncd "$XUI_Sudoku_RUN_ROOT"\nexec /usr/bin/google-chrome "$@"\n',{mode:0o700});
 const cfg={traffic_interval:'1s',state_db_path:resolve(nodeRoot,'var/lib/xui/state.db'),ipc_socket_path:resolve(root,'s'),core:{type:'xray',api_address:`127.0.0.1:${apiPort}`}};
 await writeFile(resolve(nodeRoot,'etc/xui/agent/config.json'),JSON.stringify(cfg));
 const active=resolve(nodeRoot,'var/lib/xui/active.json'),core=resolve(deps,'xray/xray');
 await writeFile(active,JSON.stringify({outbounds:[{protocol:'freedom',tag:'prepared-direct'}]}));
 await writeFile(resolve(root,'service/loaded.json'),JSON.stringify(['/usr/bin/env','-u','xray.location.confdir','-u','XRAY_LOCATION_CONFDIR','--',core,'run','-config',active]));
  const serviceScript = `#!/usr/bin/python3
import json,os,shlex,signal,socket,subprocess,sys,time
from pathlib import Path
r=Path(os.environ['XUI_STATIC_SERVICE_ROOT']);a=sys.argv[1:]
def pid(): return int((r/'pid').read_text()) if (r/'pid').exists() else 0
if Path(sys.argv[0]).name=='busctl':
 if 'call' in a: print(json.dumps({'type':'o','data':['/org/freedesktop/systemd1/unit/xray_2eservice']}))
 elif 'get-property' in a and a[-1]=='ExecStart':
  argv=json.loads((r/'loaded.json').read_text());print(json.dumps({'type':'a(sasbttttuii)','data':[[argv[0],argv,False,0,0,0,0,pid(),0,0]]}))
 else: sys.exit(11)
 sys.exit(0)
cmd=a[0]
if cmd=='-q' and len(a)>1 and a[1]=='is-active': cmd=a[1]
if cmd=='restart':
 subprocess.run([sys.argv[0],'stop'],check=True)
 sys.exit(subprocess.call([sys.argv[0],'start']))
if cmd=='daemon-reload':
 unit=Path(os.environ['XUI_STATIC_UNIT']).read_text()
 argv=shlex.split(next(line.removeprefix('ExecStart=') for line in unit.splitlines() if line.startswith('ExecStart=')))
 (r/'loaded.json').write_text(json.dumps(argv))
elif cmd=='show':
 if '--property=FragmentPath' in a: print('FragmentPath=/etc/systemd/system/xray.service\\nDropInPaths=')
 else: print('MainPID=%d\\nExecMainStartTimestamp=n/a\\nExecMainStatus=0'%pid())
elif cmd=='is-active':
 print('active' if pid() else 'inactive');sys.exit(0 if pid() else 3)
elif cmd=='stop':
 old=pid()
 if old:
  try: os.kill(old,signal.SIGTERM)
  except ProcessLookupError: pass
  for n in range(200):
   p=Path('/proc/%d/stat'%old)
   if not p.exists() or p.read_text().split(') ')[1].startswith('Z'): break
   time.sleep(.01)
 (r/'pid').write_text('0')
elif cmd=='start':
 argv=json.loads((r/'loaded.json').read_text());log=(r/'core.log').open('ab')
 process=subprocess.Popen(argv,stdout=log,stderr=log,start_new_session=True)
 for n in range(300):
  if process.poll() is not None: sys.exit(9)
  try:
   s=socket.create_connection(('127.0.0.1',${apiPort}),.05);s.close();(r/'pid').write_text(str(process.pid));sys.exit(0)
  except OSError: time.sleep(.01)
 process.kill();sys.exit(9)
else: sys.exit(11)
`;

 env={...process.env,GODEBUG:'asyncpreemptoff=1',PATH:resolve(root,'service')+':/usr/local/go/bin:'+process.env.PATH,XUI_STATIC_SERVICE_ROOT:resolve(root,'service'),XUI_STATIC_UNIT:resolve(nodeRoot,'etc/systemd/system/xray.service'),XUI_STATIC_COMMAND_SOCKET:resolve(root,'cm')};
 delete env.SSL_CERT_FILE;delete env.SSL_CERT_DIR;
  const proxyScript = `#!/usr/bin/python3
import json,os,socket,sys
from pathlib import Path
s=socket.socket(socket.AF_UNIX);s.connect(os.environ['XUI_STATIC_COMMAND_SOCKET']);s.sendall(json.dumps([Path(sys.argv[0]).name,sys.argv[1:]]).encode());s.shutdown(socket.SHUT_WR)
data=b''
while True:
 b=s.recv(65536)
 if not b: break
 data+=b
r=json.loads(data);sys.stdout.write(r['stdout']);sys.stderr.write(r['stderr']);sys.exit(r['status'])
`;

 for(const name of ['systemctl','busctl']){await writeFile(resolve(root,'service/native',name),serviceScript,{mode:0o700});await writeFile(resolve(root,'service',name),proxyScript,{mode:0o700})}
 commandServer=netServer(socket=>{let data='';socket.on('data',chunk=>data+=chunk);socket.on('end',()=>{const [name,args]=JSON.parse(data);assert.ok(['systemctl','busctl'].includes(name));const began=new Date().toISOString();const r=spawnSync(resolve(root,'service/native',name),args,{env,encoding:'utf8'});appendFile(resolve(root,'service-commands.jsonl'),JSON.stringify({began,ended:new Date().toISOString(),name,args,pid:r.pid,status:r.status,signal:r.signal,stdout:r.stdout,stderr:r.stderr})+'\n');socket.end(JSON.stringify({status:r.status??1,stdout:r.stdout,stderr:r.stderr}))})});
 await new Promise(ok=>commandServer.listen(env.XUI_STATIC_COMMAND_SOCKET,ok));
 }
 await mkdir(resolve(root,'t'),{recursive:true});
 await writeFile(resolve(root,'chrome'),'#!/bin/sh\ncd "$XUI_Sudoku_RUN_ROOT"\nexec /usr/bin/google-chrome "$@"\n',{mode:0o700});
 if(native)await native.reuseBuild('controller','controller-build');else {
 await command('npm',['run','typecheck'],resolve(root,'typecheck.json'),{cwd:resolve('web')});
 const dist=resolve(root,'spa/dist');await command(process.execPath,[resolve('web/node_modules/vite/bin/vite.js'),'build','--outDir',dist,'--emptyOutDir'],resolve(root,'spa-build.json'),{cwd:resolve('web')});
 const Replace={};async function assets(dir,relative=''){for(const e of await readdir(dir,{withFileTypes:true})){const path=relative+e.name;if(e.isDirectory())await assets(resolve(dir,e.name),path+'/');else Replace[resolve('internal/controller/app/spa/dist',path)]=resolve(dir,e.name)}}await assets(dist);
 await writeFile(resolve(root,'overlay.json'),JSON.stringify({Replace}));await command(go,['build','-overlay',resolve(root,'overlay.json'),'-o',resolve(root,'controller'),'./cmd/xpanel-controller'],resolve(root,'controller-build.json'));
 }
 if(!native){
 const nodeRoot=resolve(root,'node'),cfg={ipc_socket_path:resolve(root,'s')};
 const binds=['-b',resolve(nodeRoot,'etc/xui/agent')+':/etc/xui/agent','-b',resolve(nodeRoot,'etc/systemd/system')+':/etc/systemd/system'];
 await start('proot',[...binds,resolve(root,'xnode-agent')],'agent',env);await waitFor(async()=>{try{await stat(cfg.ipc_socket_path);return true}catch{return false}});
 await start(resolve(root,'prepare'),['ssh',root,seedPath],'ssh',env);await waitFor(async()=>{try{await readFile(resolve(root,'ssh-ready'));return true}catch{return false}});
 marker=httpServer((req,res)=>{let body='';req.on('data',b=>body+=b);req.on('end',()=>{const e={at:new Date().toISOString(),url:req.url,body,remote_port:req.socket.remotePort};markerEvents.push(e);appendFile(resolve(root,'marker-events.jsonl'),JSON.stringify(e)+'\n');res.end('Sudoku-REPLY:'+body)})});await new Promise(ok=>marker.listen(ports.marker,'127.0.0.1',ok));
 }else await native.setup();
 controller=await start(resolve(root,'controller'),['-config',resolve(root,'controller.json')],'controller',env);await waitFor(ready);
 if(native){
  await nativeHTTP('/credentials/sudoku-credential-'+nodeID,await native.credential(),'credential-patch',true);
  await nativeHTTP('/nodes/'+nodeID,{host:'154.36.144.141',ssh_port:22,credential_id:'sudoku-credential-'+nodeID},'node-patch');
 }
 await http('/clients',runtimeInput.zip_client,'zip-client-create');
 await http('/clients/'+runtimeInput.zip_client.id+'/assign',{node_id:nodeID,inbound_ids:[inboundID],enabled:true},'zip-binding');
 // Use the normal independent policy HTTP owner for the second Client.
 const policyResponse=await fetch(base+'/api/v1/clients/'+runtimeInput.zip_client.id+'/traffic-policy',{method:'PATCH',headers:{'Content-Type':'application/json'},body:JSON.stringify({quota_bytes:input.runtime_rule.policy.client_quota_bytes,enabled:input.runtime_rule.policy.client_enabled})});
 await writeFile(resolve(root,'zip-policy.json'),await policyResponse.text());assert.equal(policyResponse.status,200);
 await save('x');const firstPID=controller.pid;await stop(controller);controller=await start(resolve(root,'controller'),['-config',resolve(root,'controller.json')],'controller-reopened',env);await waitFor(ready);assert.notEqual(controller.pid,firstPID);await rereadCompile();
 const taskID=await push();await gate('push-applied');await exportNative('applied','applied_x','blob-x');
 const file=resolve(root,'blob-x.json'),original=await readFile(file);
 const good=await traffic(file,input.payloads.first,'first',env);assert.equal(good.status,0);assert.equal(good.stdout,'Sudoku-REPLY:'+input.payloads.first);
 const wrong=JSON.parse(original);wrong.outbounds[0].streamSettings.finalmask.udp[0].settings.password+='-wrong';const wrongPath=resolve(root,'wrong-psk.json');await writeFile(wrongPath,JSON.stringify(wrong,null,2)+'\n');
 const before=markerEvents.length;const bad=await traffic(wrongPath,input.payloads.first,'wrong',env);assert.notEqual(bad.status,0);if(native)assert.equal(bad.markers_after,bad.markers_before);else assert.equal(markerEvents.length,before);
 const restored=await traffic(file,input.payloads.restore,'restored',env);assert.equal(restored.status,0);assert.equal(restored.stdout,'Sudoku-REPLY:'+input.payloads.restore);assert.deepEqual(await readFile(file),original);
 await writeFile(resolve(root,'core-proof.json'),JSON.stringify({original_sha256:hash(original),after_sha256:hash(await readFile(file)),good_exit:good.status,wrong_exit:bad.status,wrong_new_marker:false,restore_exit:restored.status,bidirectional_payloads:true,marker_requests:native?restored.markers_after:markerEvents.length},null,2));
 await gate('save-y-before');await save('y');await gate('save-y-after');await exportNative('applied','applied_x','applied-after-y');await gate('applied-after-y');await exportNative('saved_draft','saved_y','saved-y');await gate('saved-y');await formatAndZIP();await gate('formats-finished');
 await writeFile(resolve(root,'product-proof.json'),JSON.stringify({task_id:taskID,save_reopen_compile_push:true,blob_core_bidirectional:true,applied_x_saved_y:true,raw_base64_unsupported:true,binding_blocked:true,zip_same_artifact_bytes:true,new_controller_pids:[firstPID,controller.pid],independent_expected:true},null,2));
}
let failure;
try{await run()}catch(e){failure=e;await writeFile(resolve(root,'failure.json'),JSON.stringify({message:e.message,stack:e.stack},null,2))}finally{
 marker?.close();commandServer?.close();for(const c of [...children].reverse())await stop(c);
 if(native)await native.cleanup();
 try{const pid=Number(await readFile(resolve(root,'service/pid'),'utf8'));if(pid)process.kill(pid,'SIGTERM')}catch(e){if(e.code!=='ENOENT'&&e.code!=='ESRCH')throw e}
 await waitFor(async()=>{try{await portsFree();return true}catch{return false}});
 await writeFile(resolve(root,'cleanup.json'),JSON.stringify({ports_released:true,children:children.map(c=>({pid:c.pid,exit:c.exitCode,signal:c.signalCode})),at:new Date().toISOString()},null,2));
}
if(failure)throw failure;console.log('Complete normal Sudoku integration evidence: '+root);
