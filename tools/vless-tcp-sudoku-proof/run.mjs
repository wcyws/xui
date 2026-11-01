// Normal Controller/SPA -> SSH-SFTP/CLI -> canonical Agent/Task -> official Core.
// Browser/form/Blob control functions are adapted from hy2-sudoku-proof source;
// no historical runner, build, fixture or receipt is imported.
import assert from 'node:assert/strict';
import {readFile,writeFile,mkdir,open,readdir,readlink,copyFile} from 'node:fs/promises';
import {spawn,spawnSync} from 'node:child_process';
import {resolve} from 'node:path';
import {pathToFileURL} from 'node:url';
import {createHash} from 'node:crypto';
import {createServer as netServer} from 'node:net';
import {normalNative} from './normal-native.mjs';
const [mode,inputPath,expectedPath,rootPath,providerPath]=process.argv.slice(2);
const privateRoot=resolve('.local/vless-tcp-sudoku-native'),deps=resolve(privateRoot,'deps'),go='/usr/local/go/bin/go';
const hash=b=>createHash('sha256').update(b).digest('hex');
async function command(program,args,name,options={}) {
 const began=new Date().toISOString(),r=spawnSync(program,args,{encoding:'utf8',maxBuffer:32*1024*1024,...options});
 await writeFile(name,JSON.stringify({program,args,began,ended:new Date().toISOString(),exit:r.status,signal:r.signal,stdout:r.stdout,stderr:r.stderr},null,2));
 assert.equal(r.status,0,r.stderr?.slice(-1500));return r;
}
assert.ok(['build','run'].includes(mode),'build|run INPUT EXPECTED NEW_ROOT PROVIDER');
const root=resolve(rootPath);assert.ok(root.startsWith(privateRoot+'/'));
if(mode==='build')await mkdir(root,{recursive:false,mode:0o700});
const inputBytes=await readFile(resolve(inputPath)),expectedBytes=await readFile(resolve(expectedPath)),input=JSON.parse(inputBytes),expected=JSON.parse(expectedBytes);assert.equal(input.fixture_id,expected.fixture_id);
for(const [name,b] of [['input-original.json',inputBytes],['expected-original.json',expectedBytes]])if(mode==='build')await writeFile(resolve(root,name),b,{mode:0o600});else assert.deepEqual(await readFile(resolve(root,name)),b);
for(const [name,e] of Object.entries(expected.payloads)){const b=await readFile(resolve(inputPath,'..',name));assert.equal(hash(b),e.sha256);assert.equal(b.length,e.bytes);if(mode==='build')await writeFile(resolve(root,name),b,{mode:0o600});else assert.deepEqual(await readFile(resolve(root,name)),b)}
if(mode==='build')await writeFile(resolve(root,'input-seal.json'),JSON.stringify({input_sha256:hash(inputBytes),expected_sha256:hash(expectedBytes),at:new Date().toISOString()}));
const ports=input.ports,base=`http://127.0.0.1:${ports.controller}`,nodeID=input.node_id,clientID=input.client.id,inboundID=input.sources.x.inbounds[0].id;
const native=await normalNative(root,input,providerPath);const gate=label=>native.gate(label);
let sources,configs,controller,browserNumber=0;const children=[],trafficAttempts=[];
async function waitFor(fn){for(let n=0;n<300;n++){if(await fn())return;await new Promise(ok=>setTimeout(ok,100))}throw Error('readiness timeout')}
async function ready(){try{return(await fetch(base+'/api/v1/clients')).status===200}catch{return false}}
async function start(label){
 const program=resolve(root,'controller'),args=['-config',resolve(root,'controller.json')],log=await open(resolve(root,label+'.log'),'a',0o600);
 const c=spawn(program,args,{detached:true,stdio:['ignore',log.fd,log.fd]});await log.close();children.push(c);
 const s=await readFile(`/proc/${c.pid}/stat`,'utf8');await writeFile(resolve(root,label+'-pid.json'),JSON.stringify({pid:c.pid,program,args,starttime:s.slice(s.lastIndexOf(') ')+2).split(' ')[19],exe:await readlink(`/proc/${c.pid}/exe`),cwd:await readlink(`/proc/${c.pid}/cwd`),at:new Date().toISOString()}));await waitFor(ready);return c;
}
async function stop(c){if(!c||c.exitCode!==null||c.signalCode!==null)return;const ended=new Promise(ok=>c.once('exit',ok));process.kill(-c.pid,'SIGTERM');await ended}
async function record(response,name,status=200){
 const body=await response.text(),headers=await response.headersArray();await writeFile(resolve(root,name+'-response.json'),body);
 await writeFile(resolve(root,name+'-request.json'),JSON.stringify({url:response.url(),method:response.request().method(),body:response.request().postData(),http_status:response.status(),response_headers:headers},null,2));
 assert.equal(headers.find(h=>h.name.toLowerCase()==='x-request-id')?.value,JSON.parse(body).request_id);assert.equal(response.status(),status);const v=JSON.parse(body);assert.equal(v.ok,true);return v.data;
}
async function browser(label,fn){
 const {chromium}=await import(pathToFileURL(resolve(deps,'browser/node_modules/playwright/index.mjs')));
 const ctx=await chromium.launchPersistentContext(resolve(root,'profile-'+(++browserNumber)),{executablePath:'/usr/bin/google-chrome',headless:true,acceptDownloads:true,args:['--no-sandbox']});
 const page=ctx.pages()[0];page.setDefaultTimeout(30000);
 try{return await fn(page)}catch(e){await page.screenshot({path:resolve(root,label+'-failure.png')});throw e}finally{await ctx.close()}
}
async function save(which){return browser('save-'+which,async page=>{
 await page.goto(base+`/nodes/${encodeURIComponent(nodeID)}/xray`);
 const doc=sources[which],initial=structuredClone(doc);
 initial.inbounds[0].final_mask.tcp=[{type:'sudoku',settings:{}}];
 assert.notDeepEqual(initial.inbounds[0].final_mask.tcp,doc.inbounds[0].final_mask.tcp,'edit must start before the sealed target');
 await writeFile(resolve(root,'form-starting-document-'+which+'.json'),JSON.stringify(initial,null,2));
 for(const group of ['inbounds','outbounds','core','raw_patch'])await page.getByLabel(group,{exact:true}).fill(JSON.stringify(initial[group],null,2));
 assert.deepEqual(JSON.parse(await page.getByLabel('inbounds',{exact:true}).inputValue()),initial.inbounds);
 if(which==='x'){
  const [r]=await Promise.all([page.waitForResponse(r=>r.url().endsWith('/draft')&&r.request().method()==='PATCH'),page.getByRole('button',{name:'Save Draft',exact:true}).click()]);
  const baseline=await record(r,'save-empty-tcp');assert.deepEqual(baseline.document,initial);
 }
 await page.getByLabel('Existing local FinalMask inbound',{exact:true}).selectOption('0');
 await page.getByRole('button',{name:'Edit inbound FinalMask fields',exact:true}).click();
 const form=page.getByRole('dialog',{name:'Edit inbound FinalMask fields',exact:true});
 await form.getByLabel('final_mask action',{exact:true}).selectOption('use');
 await form.getByLabel('tcp action',{exact:true}).selectOption('use');
 const mask=form.getByRole('group',{name:'TCP mask 1',exact:true});
 await mask.getByLabel('type action',{exact:true}).selectOption('set');await mask.getByLabel('type value',{exact:true}).fill('sudoku');
 await mask.getByLabel('settings action',{exact:true}).selectOption('set');
 assert.deepEqual(JSON.parse(await mask.getByLabel('settings value',{exact:true}).inputValue()),{});
 await writeFile(resolve(root,'form-before-edit-'+which+'.json'),JSON.stringify({settings:await mask.getByLabel('settings value',{exact:true}).inputValue(),differs_from_sealed_target:true,original_form:await form.textContent()},null,2));
 await mask.getByLabel('settings value',{exact:true}).fill(JSON.stringify(doc.inbounds[0].final_mask.tcp[0].settings,null,2));
 await writeFile(resolve(root,'finalmask-controls-'+which+'.json'),JSON.stringify({original_form:await form.textContent(),settings:await mask.getByLabel('settings value',{exact:true}).inputValue()},null,2));
 await page.screenshot({path:resolve(root,'finalmask-controls-'+which+'.png')});
 await form.getByRole('button',{name:'Submit FinalMask to local Draft',exact:true}).click();
 assert.deepEqual(JSON.parse(await page.getByLabel('inbounds',{exact:true}).inputValue()),doc.inbounds);
 const [response]=await Promise.all([page.waitForResponse(r=>r.url().endsWith('/draft')&&r.request().method()==='PATCH'),page.getByRole('button',{name:'Save Draft',exact:true}).click()]);
 const saved=await record(response,'save-'+which);assert.deepEqual(saved.document,doc);return saved;
})}
async function rereadCompile(which){return browser('reopen-'+which,async page=>{
 const [readback]=await Promise.all([page.waitForResponse(r=>r.url().endsWith('/draft')&&r.request().method()==='GET'),page.goto(base+`/nodes/${encodeURIComponent(nodeID)}/xray`)]);
 const view=await record(readback,'reopened-draft-'+which),saved=view.draft;assert.deepEqual(saved.document,sources[which]);
 const shown={schema_version:saved.document.schema_version};for(const group of ['inbounds','outbounds','core','raw_patch'])shown[group]=JSON.parse(await page.getByLabel(group,{exact:true}).inputValue());assert.deepEqual(shown,sources[which]);
 await writeFile(resolve(root,'reopened-document-'+which+'.json'),JSON.stringify(shown,null,2));
 await page.getByLabel('Existing local FinalMask inbound',{exact:true}).selectOption('0');await page.getByRole('button',{name:'Edit inbound FinalMask fields',exact:true}).click();
 const form=page.getByRole('dialog',{name:'Edit inbound FinalMask fields',exact:true});await form.getByLabel('final_mask action',{exact:true}).selectOption('use');await form.getByLabel('tcp action',{exact:true}).selectOption('use');
 const mask=form.getByRole('group',{name:'TCP mask 1',exact:true});await mask.getByLabel('settings action',{exact:true}).selectOption('set');
 const settings=await mask.getByLabel('settings value',{exact:true}).inputValue();assert.deepEqual(JSON.parse(settings),sources[which].inbounds[0].final_mask.tcp[0].settings);
 await writeFile(resolve(root,'reopened-finalmask-controls-'+which+'.json'),JSON.stringify({form:await form.textContent(),settings},null,2));await page.screenshot({path:resolve(root,'reopened-finalmask-controls-'+which+'.png')});await form.getByRole('button',{name:'Cancel FinalMask edit',exact:true}).click();
 const [response]=await Promise.all([page.waitForResponse(r=>r.url().endsWith('/draft/compile')),page.getByRole('button',{name:'Compile saved Draft',exact:true}).click()]);
 const compiled=await record(response,'reopened-compile-'+which);const final=compiled.config.inbounds.find(v=>v.tag===sources[which].inbounds[0].tag);
 assert.equal(final.protocol,'vless');assert.equal(final.settings.decryption,'none');assert.equal(final.streamSettings.network,'tcp');
 assert.deepEqual(final.streamSettings.finalmask.tcp,sources[which].inbounds[0].final_mask.tcp);assert.ok(final.settings.clients.some(v=>v.id===(which==='x'?input.client.vless_uuid:input.identity_y.vless_uuid)));
 assert.deepEqual(final.settings.clients.map(v=>v.id),[which==='x'?input.client.vless_uuid:input.identity_y.vless_uuid,input.zip_client.vless_uuid]);
 await writeFile(resolve(root,'reread-proof-'+which+'.json'),JSON.stringify({same_db_key:true,new_controller:true,new_browser:true,full_document:true,original_finalmask_controls:true,compile_read_saved:true}));
})}
async function push(){return browser('push',async page=>{
 await page.goto(base+'/deployments');await page.getByLabel('Select a node',{exact:true}).selectOption(nodeID);
 const [response]=await Promise.all([page.waitForResponse(r=>r.url().endsWith('/push')&&r.request().method()==='POST'),page.getByRole('button',{name:'Push saved configuration',exact:true}).click()]);
 const task=await record(response,'push',202);let result,reads=0;
 await waitFor(async()=>{const r=await fetch(base+'/api/v1/tasks/'+task.id);const raw=await r.text();await writeFile(resolve(root,`push-task-read-${++reads}.json`),JSON.stringify({url:r.url,status:r.status,headers:[...r.headers],raw},null,2));assert.equal(r.status,200);result=JSON.parse(raw);return ['succeeded','failed'].includes(result.data.status)});
 await writeFile(resolve(root,'push-result.json'),JSON.stringify(result,null,2));assert.equal(result.data.status,'succeeded');assert.equal(result.data.phase,'applied');
 const p=result.data.payload,receipt=p.receipt;assert.equal(p.outcome,'applied');assert.equal(p.revision_id,task.payload.revision_id);assert.equal(receipt.ok,true);
 const a=receipt.data.apply,e=receipt.data.enforcement;assert.equal(a.runningRevisionId,p.revision_id);assert.equal(a.runtimeState,'applied');assert.equal(e.Complete,true);assert.ok(e.CoreBootID);
 assert.deepEqual(a.stages.map(v=>v.name),['validate','check-config','apply-config','reconcile-limits','apply-policy','record']);
 for(const stage of a.stages){assert.equal(stage.status,'succeeded');assert.equal(stage.detail.revision_id,p.revision_id)}
 assert.equal(a.stages[1].detail.binary_sha256,'64d46afb80adea1bf97a0d467e83f4a9ac1ebd0995891e84bca3f1a1d1affb1d');
 const events=await fetch(base+'/api/v1/tasks/'+task.id+'/events');await writeFile(resolve(root,'push-events.txt'),await events.text());
 return result.data;
})}
async function configure(page,source,format,id=clientID,navigate=true){
 if(navigate)await page.goto(base+'/clients');await page.getByRole('button',{name:'Select Client '+id,exact:true}).click();await page.getByLabel('Saved Node',{exact:true}).selectOption(nodeID);
 await page.getByRole('button',{name:'Export static links',exact:true}).click();await page.getByLabel('Export source',{exact:true}).selectOption(source);await page.getByLabel('Export format',{exact:true}).selectOption(format);
 if(format==='xray_json')await page.getByLabel('Local SOCKS port',{exact:true}).fill(String(ports.socks));
 await page.getByLabel('Export address mode '+inboundID,{exact:true}).selectOption('hostname_binding');await page.getByLabel('Export port '+inboundID,{exact:true}).fill(String(ports.vless));await page.getByLabel('Export pin '+inboundID,{exact:true}).fill(JSON.parse(await readFile(resolve(root,'leaf-pin.json'))).sha256);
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

async function productTrust(){return browser('product-trust',async page=>{
 await page.goto(base+'/nodes');await page.getByLabel('管理已有 Node',{exact:true}).selectOption(nodeID);
 for(let n=1;n<=2;n++) {
  const [r]=await Promise.all([page.waitForResponse(r=>r.url().endsWith('/test-ssh')&&r.request().method()==='POST'),page.getByRole('button',{name:'测试 SSH（fresh）',exact:true}).click()]);
  const raw=await r.text();await writeFile(resolve(root,'trust-fresh-'+n+'.json'),JSON.stringify({url:r.url(),status:r.status(),headers:await r.headersArray(),raw},null,2));
  if(r.status()===409) {
   const form=page.getByLabel('SSH 信任确认',{exact:true});await form.waitFor();
   assert.ok((await form.textContent()).includes('SHA256:uCvYa8SBg6yGuosLY2AFjUvVExeHNmuIPffRRVrtQSw'));
   const [confirmed]=await Promise.all([page.waitForResponse(r=>r.url().endsWith('/ssh-host-key/confirm')&&r.request().method()==='POST'),form.getByRole('button',{name:'确认此主机密钥',exact:true}).click()]);
   await record(confirmed,'trust-confirm');
  } else {const v=JSON.parse(raw);assert.equal(r.status(),200);assert.equal(v.ok,true);assert.equal(v.data.auth,true);assert.equal(v.data.command,true)}
 }
})}

function exportRequest(source='applied',id=clientID,format='xray_json') {return {client_id:id,source,format,local_socks_port:ports.socks,selection:[{node_id:nodeID,inbound_id:inboundID,endpoint_source:'hostname_binding',advertised:{host:'',port:ports.vless},tls:{server_name:'',pin_sha256:configs.applied_x.outbounds[0].streamSettings.tlsSettings.pinnedPeerCertSha256}}]}}
async function formatAndZIP(){
 for(const format of ['raw','base64']) {
  const value=await browser(format,async page=>{
   await configure(page,'applied',format);const [r]=await Promise.all([page.waitForResponse(r=>r.url().endsWith('/subscriptions/export')),page.getByRole('button',{name:'Preview static links',exact:true}).click()]);return record(r,format);
  });assert.equal(value.artifact,null);assert.equal(value.rows[0].uri,null);assert.equal(value.rows[0].status,'unsupported');assert.ok(value.rows[0].reasons.some(r=>r.code==='unsupported_parameter'&&r.path.endsWith('.streamSettings.finalmask')));
 }
 const manual=exportRequest();delete manual.selection[0].endpoint_source;manual.selection[0].advertised={host:input.manual_endpoint.host,port:input.manual_endpoint.port};manual.selection[0].tls.server_name=input.manual_endpoint.server_name;
 const manualValue=await http('/subscriptions/export',manual,'manual');assert.deepEqual(JSON.parse(manualValue.artifact.content),configs.manual);
 await blocked(false);const denied=await http('/subscriptions/export',exportRequest(),'binding-blocked');assert.equal(denied.artifact,null);assert.equal(denied.rows[0].status,'blocked');assert.ok(denied.rows[0].reasons.some(r=>r.code==='binding_disabled'));await blocked(true);
 await browser('zip',async page=>{
  let posts=0;page.on('request',r=>{if(r.url().endsWith('/subscriptions/export/all-clients'))posts++});
  for(const [index,id] of [clientID,input.zip_client.id].entries()){await configure(page,'applied','xray_json',id,index===0);await page.getByRole('button',{name:'Add to ZIP',exact:true}).click()}
  await page.getByRole('button',{name:'Open Client ZIP',exact:true}).click();
  const [r]=await Promise.all([page.waitForResponse(r=>r.url().endsWith('/export/all-clients')),page.getByRole('button',{name:'Preview Client ZIP',exact:true}).click()]);const value=await record(r,'zip');assert.ok(value.artifact);assert.equal(value.clients.length,2);
  for(const [index,c] of value.clients.entries()){
   assert.equal(c.result.rows[0].uri,null);assert.deepEqual(JSON.parse(c.result.artifact.content),configs[index===0?'applied_x':'applied_zip']);assert.equal(await page.getByLabel('ZIP file preview '+c.client_id,{exact:true}).textContent(),c.result.artifact.content);
  }
  const [d]=await Promise.all([page.waitForEvent('download'),page.getByRole('button',{name:'Download xui-all-clients.zip',exact:true}).click()]);await d.saveAs(resolve(root,'blob.zip'));assert.deepEqual(await readFile(resolve(root,'blob.zip')),Buffer.from(value.artifact.content,'base64'));
  for(const [index,c] of value.clients.entries()){
   const file=await command('unzip',['-p',resolve(root,'blob.zip'),c.entry_name],resolve(root,'zip-entry-'+index+'.json'));assert.equal(file.stdout,c.result.artifact.content);await writeFile(resolve(root,'zip-entry-'+index+'-original.json'),file.stdout);
  }assert.equal(posts,1);
 });
 const mixed=await http('/subscriptions/export/all-clients',{clients:[exportRequest(),exportRequest('applied',input.zip_client.id,'raw')]},'mixed-null');assert.equal(mixed.artifact,null);assert.ok(mixed.clients[0].result.artifact);assert.equal(mixed.clients[1].result.artifact,null);
}

async function sourceFiles(){
 const r=spawnSync('git',['ls-files','-z'],{encoding:'utf8'});assert.equal(r.status,0);
 const files={};for(const p of r.stdout.split('\0').filter(p=>p&&(/\.go$/.test(p)||p.startsWith('web/')||p.startsWith('tools/vless-tcp-sudoku-proof/')||['go.mod','go.sum'].includes(p))))files[p]=hash(await readFile(resolve(p)));return files;
}
async function build(){
 const files=await sourceFiles(),head=spawnSync('git',['rev-parse','HEAD'],{encoding:'utf8'}).stdout.trim();
 // Dependencies and copied SPA sources stay in this task's private directory.
 for(const [p,sha] of Object.entries(files))if(p.startsWith('web/'))assert.equal(hash(await readFile(resolve(deps,p))),sha,'Copied SPA source differs: '+p);
 await command('npm',['run','typecheck'],resolve(root,'typecheck.json'),{cwd:resolve(deps,'web')});
 const dist=resolve(root,'spa/dist');await command(process.execPath,[resolve(deps,'web/node_modules/vite/bin/vite.js'),'build','--outDir',dist,'--emptyOutDir'],resolve(root,'spa-build.json'),{cwd:resolve(deps,'web')});
 const Replace={};async function assets(dir,relative=''){for(const e of await readdir(dir,{withFileTypes:true})){const p=relative+e.name;if(e.isDirectory())await assets(resolve(dir,e.name),p+'/');else Replace[resolve('internal/controller/app/spa/dist',p)]=resolve(dir,e.name)}}await assets(dist);
 await writeFile(resolve(root,'overlay.json'),JSON.stringify({Replace}));
 for(const [binary,pkg] of [['prepare','./tools/vless-tcp-sudoku-proof/prepare.go'],['xnode','./cmd/xnode'],['xnode-agent','./cmd/xnode-agent'],['controller','./cmd/xpanel-controller']]){
  const args=['build',...(binary==='controller'?['-overlay',resolve(root,'overlay.json')]:[]),'-o',resolve(root,binary),pkg];await command(go,args,resolve(root,'build-'+binary+'.json'),{env:{...process.env,CGO_ENABLED:'0'}});
 }
 await copyFile(resolve(deps,'xray'),resolve(root,'xray'));assert.equal(hash(await readFile(resolve(root,'xray'))),'64d46afb80adea1bf97a0d467e83f4a9ac1ebd0995891e84bca3f1a1d1affb1d');
 await command(resolve(root,'xray'),['version'],resolve(root,'official-core-version.json'));
 const binaries={};for(const n of ['prepare','xnode','xnode-agent','controller','xray'])binaries[n]={sha256:hash(await readFile(resolve(root,n))),build_info:n==='xray'?null:(await command(go,['version','-m',resolve(root,n)],resolve(root,'build-info-'+n+'.json'))).stdout};
 await command(resolve(root,'prepare'),['init',root,resolve(root,'input-original.json')],resolve(root,'fixture-init.json'));
 const leaf=JSON.parse(await readFile(resolve(root,'leaf-pin.json'))).sha256;
 sources=JSON.parse(JSON.stringify(input.sources).replaceAll(input.runtime_rule.server_certificate_file_token,native.remoteRoot+'/node/var/lib/xui/proof-server.crt').replaceAll(input.runtime_rule.server_key_file_token,native.remoteRoot+'/node/var/lib/xui/proof-server.key'));
 await writeFile(resolve(root,'runtime-sources.json'),JSON.stringify(sources,null,2));await command(resolve(root,'prepare'),['document-wire',root,resolve(root,'runtime-sources.json')],resolve(root,'document-wire-command.json'));
 configs=JSON.parse(JSON.stringify(expected.configs).replaceAll(input.runtime_rule.leaf_pin_token,leaf));await writeFile(resolve(root,'expected-resolved.json'),JSON.stringify(configs,null,2));
 assert.deepEqual(await sourceFiles(),files);await writeFile(resolve(root,'build-seal.json'),JSON.stringify({head,files,binaries,overlay_assets:Replace,document_sha256:hash(await readFile(resolve(root,'document-wire.json'))),expected_sha256:hash(await readFile(resolve(root,'expected-resolved.json'))),at:new Date().toISOString()},null,2));
}
async function traffic(path,label,success){
 trafficAttempts.push(label);
 const v=await native.traffic(path,label);if(success){assert.equal(v.curl.status,0);assert.equal(v.response.sha256,expected.payloads['expected-download.bin'].sha256);assert.equal(v.markers_after,v.markers_before+1)}else {assert.notEqual(v.curl.status,0);assert.equal(v.markers_after,v.markers_before)}return v;
}
async function run(){
 const seal=JSON.parse(await readFile(resolve(root,'build-seal.json')));assert.deepEqual(await sourceFiles(),seal.files);for(const [n,v] of Object.entries(seal.binaries))assert.equal(hash(await readFile(resolve(root,n))),v.sha256);
 assert.equal(hash(await readFile(resolve(root,'document-wire.json'))),seal.document_sha256);assert.equal(hash(await readFile(resolve(root,'expected-resolved.json'))),seal.expected_sha256);
 sources=JSON.parse(await readFile(resolve(root,'document-wire.json')));configs=JSON.parse(await readFile(resolve(root,'expected-resolved.json')));
 await new Promise((ok,reject)=>{const s=netServer();s.once('error',reject);s.listen(ports.controller,'127.0.0.1',()=>s.close(ok))});
 await native.setup();controller=await start('controller');await nativeHTTP('/credentials/w15-credential-'+nodeID,await native.credential(),'credential-patch',true);await productTrust();
 await save('x');const firstPID=controller.pid;await stop(controller);controller=await start('controller-reopened-x');assert.notEqual(firstPID,controller.pid);await rereadCompile('x');
 const task=await push();await gate('push-applied');const first=await exportNative('applied','applied_x','blob-x');assert.equal(first.rows[0].source.revision_id,task.payload.revision_id);
 const blob=resolve(root,'blob-x.json'),original=await readFile(blob);await traffic(blob,'first',true);
 const wrong=JSON.parse(original);wrong.outbounds[0].streamSettings.finalmask.tcp[0].settings.password+='-wrong-only';const back=structuredClone(wrong);back.outbounds[0].streamSettings.finalmask.tcp[0].settings.password=JSON.parse(original).outbounds[0].streamSettings.finalmask.tcp[0].settings.password;assert.deepEqual(back,JSON.parse(original));
 const wrongPath=resolve(root,'wrong-mask.json');await writeFile(wrongPath,JSON.stringify(wrong,null,2)+'\n');await traffic(wrongPath,'wrong-only',false);await traffic(blob,'restored',true);assert.deepEqual(await readFile(blob),original);
 await gate('before-y');await nativeHTTP('/clients/'+clientID,input.identity_y,'identity-y');await save('y');const previous=controller.pid;await stop(controller);controller=await start('controller-reopened-y');assert.notEqual(previous,controller.pid);await rereadCompile('y');await gate('after-y');
 const history=await exportNative('applied','applied_x','applied-after-y');assert.equal(history.rows[0].identity.changed_since_source,true);assert.equal(history.rows[0].source.revision_id,task.payload.revision_id);await exportNative('saved_draft','saved_y','saved-y');
 assert.deepEqual(await readFile(blob),original);await traffic(blob,'client-a-after-y',true);assert.deepEqual(await readFile(blob),original);
 await writeFile(resolve(root,'client-a-after-y-proof.json'),JSON.stringify({original_blob_sha256:hash(original),after_blob_sha256:hash(await readFile(blob)),historical_uuid:JSON.parse(original).outbounds[0].settings.id,current_uuid:input.identity_y.vless_uuid,source_revision:task.payload.revision_id},null,2));
 await formatAndZIP();await traffic(resolve(root,'zip-entry-1-original.json'),'zip-client-b',true);await gate('finished');
 await writeFile(resolve(root,'product-proof.json'),JSON.stringify({task_id:task.id,revision_id:task.payload.revision_id,first_controller_pid:firstPID,final_controller_pid:controller.pid,original_blob_sha256:hash(original),expected_source:'presealed literal',source_y_save_only:true,original_same_response_blob_zip:true},null,2));
}
if(mode==='build') {await build();console.log('Fresh build sealed; no remote write: '+root)}
else {
 let failure;try{await run()}catch(e){failure=e;await writeFile(resolve(root,'failure.json'),JSON.stringify({at:new Date().toISOString(),message:e.message,stack:e.stack},null,2))}finally{
  for(const c of [...children].reverse())await stop(c);
  try{await native.cleanup()}catch(e){await writeFile(resolve(root,'cleanup-failure.json'),JSON.stringify({message:e.message,stack:e.stack}));throw e}
  const comparisons=[];
  async function compareFile(path,expectedFile,attempted){
   try{
    const actual=await readFile(resolve(root,path)),wanted=await readFile(resolve(root,expectedFile));
    const equal=actual.equals(wanted);comparisons.push({path,attempted,state:equal?'equal':'different',bytes:actual.length,sha256:hash(actual),expected_sha256:hash(wanted),equal});
   }catch(e){comparisons.push({path,attempted,state:e.code==='ENOENT'?(attempted?'missing':'not_executed'):'read_error',error:e.code??e.message,equal:null})}
  }
  const required=['first','restored','client-a-after-y','zip-client-b'];
  for(const label of required){
   await compareFile('remote-evidence/consumer/'+label+'-payload.bin','upload.bin',trafficAttempts.includes(label));
   await compareFile('remote-evidence/consumer/'+label+'-response.bin','expected-download.bin',trafficAttempts.includes(label));
  }
  const events=await readFile(resolve(root,'remote-evidence/marker-events.jsonl'),'utf8').catch(e=>e.code==='ENOENT'?'':Promise.reject(e));
  const markers=events.trim().split('\n').filter(Boolean).map(line=>JSON.parse(line));
  for(let i=0;i<Math.max(required.length,markers.length);i++)await compareFile('remote-evidence/marker-upload-'+i+'.bin','upload.bin',i<markers.length);
  const exact=required.every(label=>trafficAttempts.includes(label))&&comparisons.every(v=>v.equal===true)&&markers.length===required.length&&markers.every(v=>v.upload_match===true&&v.sha256===expected.payloads['upload.bin'].sha256&&v.response_sha256===expected.payloads['expected-download.bin'].sha256);
  await writeFile(resolve(root,'cleanup.json'),JSON.stringify({at:new Date().toISOString(),children:children.map(c=>({pid:c.pid,exit:c.exitCode,signal:c.signalCode})),remote_restoration:'remote-final-control.json',traffic_attempts:trafficAttempts,required_successful_traffic:required,comparisons,marker_count:markers.length,exact_download_comparisons:exact,product_run_completed:!failure},null,2));
  if(!failure)assert.equal(exact,true,'Required original upload/response files must exist and match every byte');
 }
 if(failure)throw failure;console.log('Normal product evidence complete: '+root);
}
