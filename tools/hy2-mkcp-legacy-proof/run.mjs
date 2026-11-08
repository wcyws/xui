// Normal Controller/SPA export materials. An explicit fresh PM resource grant
// adds the existing SSH, Agent/systemd Push and applied consumption path.
import assert from 'node:assert/strict';
import {readFile,writeFile,mkdir,open,readdir,readlink,copyFile} from 'node:fs/promises';
import {spawn,spawnSync} from 'node:child_process';
import {resolve} from 'node:path';
import {pathToFileURL} from 'node:url';
import {createHash} from 'node:crypto';
import {createServer as netServer} from 'node:net';
import {normalNative,remoteNative} from './normal-native.mjs';
process.umask(0o077);
const [mode,inputPath,expectedPath,rootPath,depsPath,providerPath]=process.argv.slice(2);
assert.ok(['build','run'].includes(mode) && [7,8].includes(process.argv.length),'build|run INPUT EXPECTED NEW_ROOT DEPS [PM_RESOURCE]');
const root=resolve(rootPath),deps=resolve(depsPath),go='/usr/local/go/bin/go';
// Chrome's Unix singleton socket cannot fit this assigned worktree's deep
// absolute TMPDIR. This descriptor names the same caller-owned directory.
const browserTemp=mode==='run'?await open(resolve(deps,'tmp'),'r'):null;
process.env.TMPDIR=browserTemp?`/proc/${process.pid}/fd/${browserTemp.fd}`:resolve(deps,'tmp');
const {parse:losslessParse,stringify,LosslessNumber}=await import(pathToFileURL(resolve(deps,'web/node_modules/lossless-json/lib/esm/index.js')));
const number=s=>Number.isSafeInteger(Number(s))?Number(s):new LosslessNumber(s);
const parse=raw=>losslessParse(String(raw),undefined,number);
const clone=value=>parse(stringify(value));
const resolveTokens=(data,tokens)=>losslessParse(stringify(data),(_key,value)=>typeof value==='string' && Object.hasOwn(tokens,value)?tokens[value]:value,number);
const hash=b=>createHash('sha256').update(b).digest('hex');
const buildEnv={...process.env,CGO_ENABLED:'0',GOCACHE:resolve(deps,'go-cache'),GOMODCACHE:resolve(deps,'go-mod'),GOTMPDIR:resolve(deps,'go-tmp'),TMPDIR:resolve(deps,'tmp'),NPM_CONFIG_CACHE:resolve(deps,'npm-cache')};
async function command(program,args,name,options={}) {
 const began=new Date().toISOString(),r=spawnSync(program,args,{encoding:'utf8',maxBuffer:32*1024*1024,env:buildEnv,...options});
 await writeFile(name,stringify({program,args,began,ended:new Date().toISOString(),exit:r.status,signal:r.signal,stdout:r.stdout,stderr:r.stderr},null,2));
 assert.equal(r.status,0,r.stderr?.slice(-1500));return r;
}
if(mode==='build')await mkdir(root,{recursive:false,mode:0o700});
const inputBytes=await readFile(resolve(inputPath)),expectedBytes=await readFile(resolve(expectedPath));
const input=parse(inputBytes),expected=parse(expectedBytes);
assert.equal(input.fixture_id,expected.fixture_id);assert.equal(input.schema,'xui-hy2-mkcp-legacy-proof/v1');assert.equal(expected.schema,'xui-hy2-mkcp-legacy-oracle/v1');
assert.deepEqual(Object.keys(expected.native).sort(),['x','y','zip_x']);assert.deepEqual(Object.keys(expected.compile).sort(),['x','y']);
for(const value of Object.values(expected.compile))assert.equal(Object.keys(value).length,14);
for(const [name,b] of [['input-original.json',inputBytes],['expected-original.json',expectedBytes]])if(mode==='build')await writeFile(resolve(root,name),b);else assert.deepEqual(await readFile(resolve(root,name)),b);
for(const [name,e] of Object.entries(expected.payloads)){const b=await readFile(resolve(inputPath,'..',name));assert.equal(hash(b),e.sha256);assert.equal(b.length,e.bytes);if(mode==='build')await writeFile(resolve(root,name),b);else assert.deepEqual(await readFile(resolve(root,name)),b)}
if(mode==='build')await writeFile(resolve(root,'input-seal.json'),stringify({input_sha256:hash(inputBytes),expected_sha256:hash(expectedBytes),at:new Date().toISOString()}));
const ports=input.ports,base=`http://127.0.0.1:${ports.controller}`,nodeID=input.node_id,clientID=input.client.id,inboundID=input.sources.x.inbounds[0].id;
const native=providerPath?await remoteNative(root,input,resolve(providerPath),deps):await normalNative(root,input,expected);
let sources,configs,compileExpected,controller,browserNumber=0,pushPending=false;
const children=[],trafficAttempts=[];
async function waitFor(fn){for(let n=0;n<300;n++){if(await fn())return;await new Promise(ok=>setTimeout(ok,100))}throw Error('readiness timeout')}
async function ready(){try{return(await fetch(base+'/api/v1/clients')).status===200}catch{return false}}
async function start(label){
 const program=resolve(root,'controller'),args=['-config',resolve(root,'controller.json')],log=await open(resolve(root,label+'.log'),'a',0o600);
 const c=spawn(program,args,{detached:true,stdio:['ignore',log.fd,log.fd]});await log.close();children.push(c);
 const s=await readFile(`/proc/${c.pid}/stat`,'utf8');await writeFile(resolve(root,label+'-pid.json'),stringify({pid:c.pid,program,args,starttime:s.slice(s.lastIndexOf(') ')+2).split(' ')[19],exe:await readlink(`/proc/${c.pid}/exe`),cwd:await readlink(`/proc/${c.pid}/cwd`),at:new Date().toISOString()}));await waitFor(ready);return c;
}
async function stop(c){if(!c||c.exitCode!==null||c.signalCode!==null)return;const ended=new Promise(ok=>c.once('exit',ok));process.kill(-c.pid,'SIGTERM');await ended}
async function record(response,name,status=200){
 const body=await response.text(),headers=await response.headersArray();await writeFile(resolve(root,name+'-response.json'),body);
 await writeFile(resolve(root,name+'-request.json'),stringify({url:response.url(),method:response.request().method(),body:response.request().postData(),http_status:response.status(),response_headers:headers},null,2));
 assert.equal(headers.find(h=>h.name.toLowerCase()==='x-request-id')?.value,parse(body).request_id);assert.equal(response.status(),status);const v=parse(body);assert.equal(v.ok,true);return v.data;
}
async function browser(label,fn){
 const {chromium}=await import(pathToFileURL(resolve(deps,'browser/node_modules/playwright/index.mjs')));
 const ctx=await chromium.launchPersistentContext(resolve(root,'profile-'+(++browserNumber)),{executablePath:'/usr/bin/google-chrome',headless:true,acceptDownloads:true,env:{...buildEnv,TMPDIR:process.env.TMPDIR,XDG_CONFIG_HOME:resolve(root,'chrome-config'),XDG_CACHE_HOME:resolve(root,'chrome-cache')},args:['--no-sandbox','--disable-crash-reporter','--disable-breakpad']});
 const page=ctx.pages()[0];page.setDefaultTimeout(30000);
 try{return await fn(page)}catch(e){await page.screenshot({path:resolve(root,label+'-failure.png')});throw e}finally{await ctx.close()}
}
async function finalMaskForm(page) {
 await page.getByLabel('Existing local FinalMask inbound',{exact:true}).selectOption('0');
 await page.getByRole('button',{name:'Edit inbound FinalMask fields',exact:true}).click();
 const form=page.getByRole('dialog',{name:'Edit inbound FinalMask fields',exact:true});
 await form.getByLabel('final_mask action',{exact:true}).selectOption('use');
 await form.getByLabel('udp action',{exact:true}).selectOption('use');
 return form;
}
const maskControl=(form,index)=>form.getByRole('group',{name:'UDP mask '+(index+1),exact:true});
async function save(which){return browser('save-'+which,async page=>{
 await page.goto(base+`/nodes/${encodeURIComponent(nodeID)}/xray`);
 const doc=sources[which],initial=clone(doc);
 initial.inbounds[0].final_mask.udp=[];
 await writeFile(resolve(root,'form-starting-document-'+which+'.json'),stringify(initial,null,2));
 for(const group of ['inbounds','outbounds','core','raw_patch'])await page.getByLabel(group,{exact:true}).fill(stringify(initial[group],null,2));
 const form=await finalMaskForm(page);
 const target=doc.inbounds[0].final_mask.udp;
 assert.equal(await form.getByRole('group',{name:/^UDP mask [0-9]+$/}).count(),0);
 for(const [index,member] of target.entries()){
  await form.getByRole('button',{name:'Add UDP mask',exact:true}).click();
  const mask=maskControl(form,index);
  await mask.getByLabel('type action',{exact:true}).selectOption('set');
  await mask.getByLabel('type value',{exact:true}).fill(member.type);
  if(Object.hasOwn(member,'settings')){
   await mask.getByLabel('settings action',{exact:true}).selectOption('set');
   await mask.getByLabel('settings value',{exact:true}).fill(stringify(member.settings,null,2));
  }
 }
 await page.screenshot({path:resolve(root,'finalmask-controls-'+which+'.png')});
 await form.getByRole('button',{name:'Submit FinalMask to local Draft',exact:true}).click();
 assert.deepEqual(parse(await page.getByLabel('inbounds',{exact:true}).inputValue()),doc.inbounds);
 const [response]=await Promise.all([page.waitForResponse(r=>r.url().endsWith('/draft')&&r.request().method()==='PATCH'),page.getByRole('button',{name:'Save Draft',exact:true}).click()]);
 const saved=await record(response,'save-'+which);assert.deepEqual(saved.document,doc);return saved;
})}
async function rereadCompile(which){return browser('reopen-'+which,async page=>{
 const [readback]=await Promise.all([page.waitForResponse(r=>r.url().endsWith('/draft')&&r.request().method()==='GET'),page.goto(base+`/nodes/${encodeURIComponent(nodeID)}/xray`)]);
 const view=await record(readback,'reopened-draft-'+which),saved=view.draft;assert.deepEqual(saved.document,sources[which]);
 const shown={schema_version:saved.document.schema_version};for(const group of ['inbounds','outbounds','core','raw_patch'])shown[group]=parse(await page.getByLabel(group,{exact:true}).inputValue());assert.deepEqual(shown,sources[which]);
 await writeFile(resolve(root,'reopened-document-'+which+'.json'),stringify(shown,null,2));
 const form=await finalMaskForm(page);
 const members=sources[which].inbounds[0].final_mask.udp;
 assert.equal(await form.getByRole('group',{name:/^UDP mask [0-9]+$/}).count(),members.length);
 const controls=[];
 for(const [index,member] of members.entries()){
  const mask=maskControl(form,index);
  await mask.getByLabel('type action',{exact:true}).selectOption('set');
  await mask.getByLabel('settings action',{exact:true}).selectOption('set');
  const type=await mask.getByLabel('type value',{exact:true}).inputValue();
  const settings=await mask.getByLabel('settings value',{exact:true}).inputValue();
  assert.equal(type,member.type);
  assert.deepEqual(parse(settings),member.settings);
  controls.push({type,settings});
 }
 await writeFile(resolve(root,'reopened-finalmask-controls-'+which+'.json'),stringify(controls,null,2));
 await page.screenshot({path:resolve(root,'reopened-finalmask-controls-'+which+'.png')});
 await form.getByRole('button',{name:'Cancel FinalMask edit',exact:true}).click();
 const [response]=await Promise.all([page.waitForResponse(r=>r.url().endsWith('/draft/compile')),page.getByRole('button',{name:'Compile saved Draft',exact:true}).click()]);
 const compiled=await record(response,'reopened-compile-'+which);
 const source=sources[which].inbounds[0],kind=source.transport.Kind;
 // The full fourteen-field Compile oracle was authored before product output.
 assert.equal(kind,'hysteria');assert.equal(source.protocol_config.version,2);assert.equal(source.transport.Hysteria.Version,2);
 assert.deepEqual(compiled,compileExpected[which]);
 await writeFile(resolve(root,'compiled-server-'+which+'.json'),stringify(compiled.json,null,2)+'\n');
 await writeFile(resolve(root,'reread-proof-'+which+'.json'),stringify({same_db_key:true,new_controller:true,new_browser:true,full_document:true,original_finalmask_controls:true,compile_read_saved:true}));
})}
async function configure(page,source,format,id=clientID,navigate=true){
 if(navigate)await page.goto(base+'/clients');await page.getByRole('button',{name:'Select Client '+id,exact:true}).click();await page.getByLabel('Saved Node',{exact:true}).selectOption(nodeID);
 await page.getByRole('button',{name:'Export static links',exact:true}).click();await page.getByLabel('Export source',{exact:true}).selectOption(source);await page.getByLabel('Export format',{exact:true}).selectOption(format);
 if(format==='xray_json')await page.getByLabel('Local SOCKS port',{exact:true}).fill(String(ports.socks));
 await page.getByLabel('Export address mode '+inboundID,{exact:true}).selectOption('hostname_binding');await page.getByLabel('Export port '+inboundID,{exact:true}).fill(String(ports.hy2));await page.getByLabel('Export pin '+inboundID,{exact:true}).fill(parse(await readFile(resolve(root,'leaf-pin.json'))).sha256);
}
async function exportNative(source,which,label){return browser(label,async page=>{
 let posts=0;page.on('request',r=>{if(r.url().endsWith('/subscriptions/export'))posts++});await configure(page,source,'xray_json');
 const [response]=await Promise.all([page.waitForResponse(r=>r.url().endsWith('/subscriptions/export')),page.getByRole('button',{name:'Preview static links',exact:true}).click()]);
 const result=await record(response,label);const row=result.rows[0];assert.equal(row.status,'exportable');assert.equal(row.uri,null);assert.equal(row.source.kind,source);assert.equal(row.source.unapplied,source==='saved_draft');assert.equal(row.binding.enabled,true);assert.equal(row.center_b.eligible,true);assert.ok(row.reasons.some(v=>v.code==='standard_uri_unavailable'));
 assert.deepEqual(parse(result.artifact.content),configs[which]);assert.ok(result.artifact.content.endsWith('\n')&&!result.artifact.content.endsWith('\n\n'));assert.equal(result.artifact.filename,'xui-xray-client.json');assert.equal(result.artifact.media_type,'application/json');
 assert.equal(await page.getByLabel('Xray client JSON preview',{exact:true}).textContent(),result.artifact.content);
 const [download]=await Promise.all([page.waitForEvent('download'),page.getByRole('button',{name:'Download xui-xray-client.json',exact:true}).click()]);await download.saveAs(resolve(root,label+'.json'));assert.equal((await readFile(resolve(root,label+'.json'))).toString(),result.artifact.content);assert.equal(posts,1);
 await writeFile(resolve(root,label+'-proof.json'),stringify({posts,original_preview_blob:true,uri:null,source:row.source,runtime:row.runtime},null,2));return result;
})}
async function http(path,body,label){const r=await fetch(base+'/api/v1'+path,{method:'POST',headers:{'Content-Type':'application/json'},body:stringify(body)});const text=await r.text();await writeFile(resolve(root,label+'-http.json'),stringify({path,body,status:r.status,headers:[...r.headers],raw:text,response:parse(text)},null,2));assert.equal(r.status,200);return parse(text).data}
async function nativeHTTP(path,body,label){
 const r=await fetch(base+'/api/v1'+path,{method:'PATCH',headers:{'Content-Type':'application/json'},body:stringify(body)});const raw=await r.text();
 await writeFile(resolve(root,label+'-http.json'),stringify({path,method:'PATCH',body,status:r.status,headers:[...r.headers],raw},null,2));assert.equal(r.status,200);assert.equal(parse(raw).ok,true);
}
async function blocked(enabled){return browser('binding-'+enabled,async page=>{
 await page.goto(base+'/clients');await page.getByRole('button',{name:'Select Client '+clientID,exact:true}).click();await page.getByLabel('Saved Node',{exact:true}).selectOption(nodeID);await page.getByLabel('Binding enabled',{exact:true}).selectOption(String(enabled));
 const [r]=await Promise.all([page.waitForResponse(r=>r.url().endsWith('/assign')&&r.request().method()==='POST'),page.getByRole('button',{name:'Save Binding',exact:true}).click()]);await record(r,'binding-'+enabled);
})}

function exportRequest(source='saved_draft',id=clientID,format='xray_json') {return {client_id:id,source,format,local_socks_port:ports.socks,selection:[{node_id:nodeID,inbound_id:inboundID,endpoint_source:'hostname_binding',advertised:{host:'',port:ports.hy2},tls:{server_name:'',pin_sha256:configs.x.outbounds[0].streamSettings.tlsSettings.pinnedPeerCertSha256}}]}}
async function qualifications(source='saved_draft'){
 for(const format of ['raw','base64']) {
  const value=await browser(format,async page=>{
   await configure(page,source,format);const [r]=await Promise.all([page.waitForResponse(r=>r.url().endsWith('/subscriptions/export')),page.getByRole('button',{name:'Preview static links',exact:true}).click()]);return record(r,format);
  });assert.equal(value.artifact,null);assert.equal(value.rows[0].uri,null);assert.equal(value.rows[0].status,'unsupported');assert.ok(value.rows[0].reasons.some(r=>r.code==='unsupported_parameter'&&r.path.endsWith('.streamSettings.finalmask.udp')));
 }
 await blocked(false);const denied=await http('/subscriptions/export',exportRequest(source),'binding-blocked');assert.equal(denied.artifact,null);assert.equal(denied.rows[0].status,'blocked');assert.ok(denied.rows[0].reasons.some(r=>r.code==='binding_disabled'));await blocked(true);

 const mixed=await http('/subscriptions/export/all-clients',{clients:[exportRequest(source),exportRequest(source,input.zip_client.id,'raw')]},'mixed-null');assert.equal(mixed.artifact,null);assert.ok(mixed.clients[0].result.artifact);assert.equal(mixed.clients[1].result.artifact,null);
}

async function zipOriginals(source='saved_draft'){
 await browser('zip',async page=>{
  let posts=0;page.on('request',r=>{if(r.url().endsWith('/subscriptions/export/all-clients'))posts++});
  for(const [index,id] of [clientID,input.zip_client.id].entries()){await configure(page,source,'xray_json',id,index===0);await page.getByRole('button',{name:'Add to ZIP',exact:true}).click()}
  await page.getByRole('button',{name:'Open Client ZIP',exact:true}).click();
  const [r]=await Promise.all([page.waitForResponse(r=>r.url().endsWith('/export/all-clients')),page.getByRole('button',{name:'Preview Client ZIP',exact:true}).click()]);const value=await record(r,'zip');assert.equal(value.artifact.filename,'xui-all-clients.zip');
  assert.equal(value.artifact.media_type,'application/zip');
  assert.equal(value.artifact.encoding,'base64');
  assert.deepEqual(value.clients.map(c=>c.client_id),[clientID,input.zip_client.id]);
  for(const [index,c] of value.clients.entries()){
   assert.equal(c.result.rows[0].uri,null);assert.deepEqual(parse(c.result.artifact.content),configs[index===0?'x':'zip_x']);assert.equal(await page.getByLabel('ZIP file preview '+c.client_id,{exact:true}).textContent(),c.result.artifact.content);
  }
  const [d]=await Promise.all([page.waitForEvent('download'),page.getByRole('button',{name:'Download xui-all-clients.zip',exact:true}).click()]);await d.saveAs(resolve(root,'blob.zip'));assert.deepEqual(await readFile(resolve(root,'blob.zip')),Buffer.from(value.artifact.content,'base64'));
  const listing=await command('unzip',['-Z1',resolve(root,'blob.zip')],resolve(root,'zip-entries.json'));
  assert.deepEqual(listing.stdout.trimEnd().split('\n'),value.clients.map(c=>c.entry_name));
  for(const [index,c] of value.clients.entries()){
   assert.equal(c.entry_name,`client-000${index+1}/xui-xray-client.json`);
   const args=['-p',resolve(root,'blob.zip'),c.entry_name];
   const entry=spawnSync('unzip',args);
   await writeFile(resolve(root,'zip-entry-'+index+'.json'),stringify({
    program:'unzip',args,exit:entry.status,signal:entry.signal,stderr:entry.stderr.toString(),sha256:hash(entry.stdout),
   }));
   assert.equal(entry.status,0);
   assert.deepEqual(entry.stdout,Buffer.from(c.result.artifact.content));
   await writeFile(resolve(root,'zip-entry-'+index+'-original.json'),entry.stdout);
  }assert.equal(posts,1);
 });
}

async function sourceFiles(){
 const r=spawnSync('git',['-c','safe.directory='+resolve('.'),'ls-files','-z'],{encoding:'utf8'});assert.equal(r.status,0);
 const files={};for(const p of r.stdout.split('\0').filter(p=>p&&(/\.go$/.test(p)||p.startsWith('web/')||p.startsWith('tools/hy2-mkcp-legacy-proof/')||['go.mod','go.sum'].includes(p))))files[p]=hash(await readFile(resolve(p)));return files;
}
async function build(){
 const files=await sourceFiles(),revision=spawnSync('git',['-c','safe.directory='+resolve('.'),'rev-parse','HEAD'],{encoding:'utf8'});assert.equal(revision.status,0);
 const head=revision.stdout.trim();
 // Dependencies and copied SPA sources stay in this task's private directory.
 for(const [p,sha] of Object.entries(files))if(p.startsWith('web/'))assert.equal(hash(await readFile(resolve(deps,p))),sha,'Copied SPA source differs: '+p);
 await command('npm',['run','typecheck'],resolve(root,'typecheck.json'),{cwd:resolve(deps,'web')});
 const dist=resolve(root,'spa/dist');await command(process.execPath,[resolve(deps,'web/node_modules/vite/bin/vite.js'),'build','--outDir',dist,'--emptyOutDir'],resolve(root,'spa-build.json'),{cwd:resolve(deps,'web')});
 const Replace={};async function assets(dir,relative=''){for(const e of await readdir(dir,{withFileTypes:true})){const p=relative+e.name;if(e.isDirectory())await assets(resolve(dir,e.name),p+'/');else Replace[resolve('internal/controller/app/spa/dist',p)]=resolve(dir,e.name)}}await assets(dist);
 await writeFile(resolve(root,'overlay.json'),stringify({Replace}));
 for(const [binary,pkg] of [['prepare','./tools/hy2-udp-mask-chain-proof/prepare.go'],...(providerPath?[['xnode','./cmd/xnode'],['xnode-agent','./cmd/xnode-agent']]:[]),['controller','./cmd/xpanel-controller']]){
  const args=['build',...(binary==='controller'?['-overlay',resolve(root,'overlay.json')]:[]),'-o',resolve(root,binary),pkg];await command(go,args,resolve(root,'build-'+binary+'.json'),{env:buildEnv});
 }
 await copyFile(resolve(deps,'xray'),resolve(root,'xray'));assert.equal(hash(await readFile(resolve(root,'xray'))),'64d46afb80adea1bf97a0d467e83f4a9ac1ebd0995891e84bca3f1a1d1affb1d');
 await copyFile(resolve(deps,'official-core.zip'),resolve(root,'official-core.zip'));assert.equal(hash(await readFile(resolve(root,'official-core.zip'))),'8195d909f1109b8f3d99eefe401a3c451d7bf4af71f24d3815420f77e5dd2a40');
 await command(resolve(root,'xray'),['version'],resolve(root,'official-core-version.json'));
 const binaries={};for(const n of ['prepare',...(providerPath?['xnode','xnode-agent']:[]),'controller','xray'])binaries[n]={sha256:hash(await readFile(resolve(root,n))),build_info:n==='xray'?null:(await command(go,['version','-m',resolve(root,n)],resolve(root,'build-info-'+n+'.json'))).stdout};
 let fixtureProvider;
 if(providerPath)fixtureProvider=resolve(providerPath);
 else{
  await command('ssh-keygen',['-q','-t','ed25519','-N','','-f',resolve(root,'local-fixture-key')],resolve(root,'fixture-key-command.json'));
  fixtureProvider=resolve(root,'local-fixture-provider.json');
  await writeFile(fixtureProvider,stringify({host:'127.0.0.1',ssh_port:52337,user:'capi',key_path:resolve(root,'local-fixture-key')}));
 }
 await command(resolve(root,'prepare'),['init',root,resolve(root,'input-original.json'),fixtureProvider],resolve(root,'fixture-init.json'));
 const leaf=parse(await readFile(resolve(root,'leaf-pin.json'))).sha256;
 const certificates={
  [input.runtime_rule.server_certificate_file_token]:(native.remoteRoot??root)+'/node/var/lib/xui/proof-server.crt',
  [input.runtime_rule.server_key_file_token]:(native.remoteRoot??root)+'/node/var/lib/xui/proof-server.key',
 };
 sources=resolveTokens(input.sources,certificates);
 await writeFile(resolve(root,'runtime-sources.json'),stringify(sources,null,2));await command(resolve(root,'prepare'),['document-wire',root,resolve(root,'runtime-sources.json')],resolve(root,'document-wire-command.json'));
 configs=resolveTokens(expected.native,{[input.runtime_rule.leaf_pin_token]:leaf});
 compileExpected=resolveTokens(expected.compile,certificates);
 await writeFile(resolve(root,'expected-compile-resolved.json'),stringify(compileExpected,null,2));
 await writeFile(resolve(root,'expected-resolved.json'),stringify(configs,null,2));
 assert.deepEqual(await sourceFiles(),files);await writeFile(resolve(root,'build-seal.json'),stringify({head,files,binaries,resource_sha256:native.resourceHash??null,overlay_assets:Replace,document_sha256:hash(await readFile(resolve(root,'document-wire.json'))),expected_sha256:hash(await readFile(resolve(root,'expected-resolved.json'))),compile_sha256:hash(await readFile(resolve(root,'expected-compile-resolved.json'))),at:new Date().toISOString()},null,2));
}
async function runLocal(){
 const seal=parse(await readFile(resolve(root,'build-seal.json')));assert.deepEqual(await sourceFiles(),seal.files);
 for(const [n,v] of Object.entries(seal.binaries))assert.equal(hash(await readFile(resolve(root,n))),v.sha256);
 for(const [name,key] of [['document-wire.json','document_sha256'],['expected-resolved.json','expected_sha256'],['expected-compile-resolved.json','compile_sha256']])assert.equal(hash(await readFile(resolve(root,name))),seal[key]);
 sources=parse(await readFile(resolve(root,'document-wire.json')));configs=parse(await readFile(resolve(root,'expected-resolved.json')));compileExpected=parse(await readFile(resolve(root,'expected-compile-resolved.json')));
 await new Promise((ok,reject)=>{const s=netServer();s.once('error',reject);s.listen(ports.controller,'127.0.0.1',()=>s.close(ok))});
 controller=await start('controller');await save('x');const firstPID=controller.pid;
 await stop(controller);controller=await start('controller-reopened-x');assert.notEqual(firstPID,controller.pid);await rereadCompile('x');
 const first=await exportNative('saved_draft','x','blob-x');
 assert.equal(first.rows[0].runtime.state,'unapplied');assert.equal(first.rows[0].source.revision_id,null);
 const original=await readFile(resolve(root,'blob-x.json'));
 await native.setup(resolve(root,'compiled-server-x.json'));
 await native.traffic(resolve(root,'blob-x.json'),'first',true);
 await zipOriginals();await native.traffic(resolve(root,'zip-entry-1-original.json'),'zip-client-b',true);
 const control=input.negative_control,member=input.sources.x.inbounds[0].final_mask.udp[control.index];
 assert.equal(control.kind,'wrong_mkcp_aes_value');assert.equal(member.type,'mkcp-legacy');assert.equal(member.settings.header??'','');
 assert.equal(typeof member.settings.value,'string');assert.notEqual(member.settings.value,'');assert.equal(typeof control.value,'string');assert.notEqual(control.value,member.settings.value);
 const wrong=clone(parse(original));wrong.outbounds[0].streamSettings.finalmask.udp[control.index].settings.value=control.value;
 await writeFile(resolve(root,'wrong-aes-value.json'),stringify(wrong,null,2)+'\n');
 await native.traffic(resolve(root,'wrong-aes-value.json'),'wrong-aes-value',false);
 await native.traffic(resolve(root,'blob-x.json'),'restored',true);assert.deepEqual(await readFile(resolve(root,'blob-x.json')),original);
 await qualifications();
 const noApplied=await http('/subscriptions/export',exportRequest('applied'),'no-applied');assert.equal(noApplied.artifact,null);assert.ok(noApplied.rows[0].reasons.some(r=>r.code==='no_applied_revision'));
 await nativeHTTP('/clients/'+clientID,input.identity_y,'identity-y');await save('y');
 const previous=controller.pid;await stop(controller);controller=await start('controller-reopened-y');assert.notEqual(previous,controller.pid);await rereadCompile('y');await exportNative('saved_draft','y','blob-y');
 await writeFile(resolve(root,'local-checkpoint.json'),stringify({first_controller_pid:firstPID,final_controller_pid:controller.pid,source:'saved_draft',original_blob_sha256:hash(original),full_14_field_compile_x_y:true,local_bidirectional_original_blob_and_zip:true,remaining:['explicit single Push six applied stages','Clients applied JSON/ZIP','runtime confirmation','PM independent final acceptance']},null,2));
}
async function productTrust(){return browser('product-trust',async page=>{
 await page.goto(base+'/nodes');await page.getByLabel('管理已有 Node',{exact:true}).selectOption(nodeID);
 for(let n=1;n<=2;n++){
  const [r]=await Promise.all([page.waitForResponse(r=>r.url().endsWith('/test-ssh')&&r.request().method()==='POST'),page.getByRole('button',{name:'测试 SSH（fresh）',exact:true}).click()]);
  const raw=await r.text();await writeFile(resolve(root,'trust-fresh-'+n+'.json'),stringify({url:r.url(),status:r.status(),headers:await r.headersArray(),raw},null,2));
  if(n===1&&r.status()===409){
   const form=page.getByLabel('SSH 信任确认',{exact:true});await form.waitFor();assert.ok((await form.textContent()).includes(native.hostKeyFingerprint));
   const [confirmed]=await Promise.all([page.waitForResponse(r=>r.url().endsWith('/ssh-host-key/confirm')&&r.request().method()==='POST'),form.getByRole('button',{name:'确认此主机密钥',exact:true}).click()]);await record(confirmed,'trust-confirm');
  }else{const v=parse(raw);assert.equal(r.status(),200);assert.equal(v.ok,true);for(const step of ['dns','connect','auth','command'])assert.equal(v.data[step],true)}
 }
})}
async function pushRemote(){return browser('push',async page=>{
 await page.goto(base+'/deployments');await page.getByLabel('Select a node',{exact:true}).selectOption(nodeID);
 let posts=0;page.on('request',r=>{if(r.url().endsWith('/push')&&r.method()==='POST'){pushPending=true;posts++}});
 const [r]=await Promise.all([page.waitForResponse(r=>r.url().endsWith('/push')&&r.request().method()==='POST'),page.getByRole('button',{name:'Push saved configuration',exact:true}).click()]);
 const task=await record(r,'push',202);let result,reads=0;
 await waitFor(async()=>{
  const response=await fetch(base+'/api/v1/tasks/'+task.id),raw=await response.text();await writeFile(resolve(root,`push-task-read-${++reads}.json`),stringify({url:response.url,status:response.status,headers:[...response.headers],raw},null,2));
  assert.equal(response.status,200);result=parse(raw);return ['succeeded','failed','canceled','interrupted'].includes(result.data.status);
 });
 pushPending=false;assert.equal(posts,1);await writeFile(resolve(root,'push-result.json'),stringify(result,null,2));
 assert.equal(result.data.status,'succeeded');assert.equal(result.data.phase,'applied');
 const p=result.data.payload,receipt=p.receipt;assert.equal(p.outcome,'applied');assert.equal(p.revision_id,task.payload.revision_id);assert.equal(receipt.ok,true);
 const a=receipt.data.apply,e=receipt.data.enforcement;assert.equal(a.runningRevisionId,p.revision_id);assert.equal(a.runtimeState,'applied');assert.equal(e.Complete,true);assert.ok(e.CoreBootID);
 assert.deepEqual(a.stages.map(v=>v.name),['validate','check-config','apply-config','reconcile-limits','apply-policy','record']);
 for(const stage of a.stages){assert.equal(stage.status,'succeeded');assert.equal(stage.detail.revision_id,p.revision_id)}
 assert.equal(a.stages[1].detail.binary_sha256,'64d46afb80adea1bf97a0d467e83f4a9ac1ebd0995891e84bca3f1a1d1affb1d');
 const events=await fetch(base+'/api/v1/tasks/'+task.id+'/events');await writeFile(resolve(root,'push-events.txt'),await events.text());return result.data;
})}
async function trafficRemote(path,label,success){
 trafficAttempts.push(label);const original=await readFile(path),v=await native.traffic(path,label);assert.equal(v.blob_sha256,hash(original));assert.deepEqual(await readFile(path),original);
 if(success){assert.equal(v.curl.status,0);assert.equal(v.response.bytes,expected.payloads['expected-download.bin'].bytes);assert.equal(v.response.sha256,expected.payloads['expected-download.bin'].sha256);assert.equal(v.markers_after,v.markers_before+1);assert.equal(v.markers[0].upload_match,true);assert.equal(v.markers[0].sha256,expected.payloads['upload.bin'].sha256)}
 else{assert.notEqual(v.curl.status,0);assert.equal(v.markers_after,v.markers_before)}
 return v;
}
async function runRemote(){
 const seal=parse(await readFile(resolve(root,'build-seal.json')));assert.deepEqual(await sourceFiles(),seal.files);assert.equal(native.resourceHash,seal.resource_sha256);
 for(const [n,v] of Object.entries(seal.binaries))assert.equal(hash(await readFile(resolve(root,n))),v.sha256);
 for(const [name,key] of [['document-wire.json','document_sha256'],['expected-resolved.json','expected_sha256'],['expected-compile-resolved.json','compile_sha256']])assert.equal(hash(await readFile(resolve(root,name))),seal[key]);
 sources=parse(await readFile(resolve(root,'document-wire.json')));configs=parse(await readFile(resolve(root,'expected-resolved.json')));compileExpected=parse(await readFile(resolve(root,'expected-compile-resolved.json')));
 await new Promise((ok,reject)=>{const s=netServer();s.once('error',reject);s.listen(ports.controller,'127.0.0.1',()=>s.close(ok))});
 await native.setup();controller=await start('controller');await productTrust();await save('x');const firstPID=controller.pid;
 await stop(controller);controller=await start('controller-reopened-x');assert.notEqual(firstPID,controller.pid);await rereadCompile('x');
 const task=await pushRemote(),applied=await native.gate('push-applied'),confirmation=applied.snapshot.data.runtime_confirmation;
 assert.equal(confirmation.error,null);assert.equal(confirmation.value.confirmed,true);assert.equal(confirmation.value.node_id,nodeID);assert.equal(confirmation.value.revision_id,task.payload.revision_id);assert.equal(confirmation.value.core_boot_id,task.payload.receipt.data.enforcement.CoreBootID);
 const first=await exportNative('applied','x','blob-x');assert.equal(first.rows[0].source.revision_id,task.payload.revision_id);assert.equal(first.rows[0].runtime.state,'observed_allow');
 const blob=resolve(root,'blob-x.json'),original=await readFile(blob);await trafficRemote(blob,'first',true);await zipOriginals('applied');await trafficRemote(resolve(root,'zip-entry-1-original.json'),'zip-client-b',true);
 const control=input.negative_control,member=input.sources.x.inbounds[0].final_mask.udp[control.index];
 assert.equal(control.kind,'wrong_mkcp_aes_value');assert.equal(member.type,'mkcp-legacy');assert.equal(member.settings.header??'','');assert.equal(typeof member.settings.value,'string');assert.notEqual(member.settings.value,'');assert.equal(typeof control.value,'string');assert.notEqual(control.value,member.settings.value);
 const wrong=clone(parse(original));wrong.outbounds[0].streamSettings.finalmask.udp[control.index].settings.value=control.value;const wrongPath=resolve(root,'wrong-aes-value.json');await writeFile(wrongPath,stringify(wrong,null,2)+'\n');
 await trafficRemote(wrongPath,'wrong-aes-value',false);await trafficRemote(blob,'restored',true);assert.deepEqual(await readFile(blob),original);
 await nativeHTTP('/clients/'+clientID,input.identity_y,'identity-y');await save('y');const previous=controller.pid;await stop(controller);controller=await start('controller-reopened-y');assert.notEqual(previous,controller.pid);await rereadCompile('y');
 const stillApplied=await native.gate('after-y');assert.equal(stillApplied.snapshot.data.runtime_confirmation.value.revision_id,task.payload.revision_id);
 const history=await exportNative('applied','x','applied-after-y');assert.equal(history.rows[0].identity.changed_since_source,true);assert.equal(history.rows[0].source.revision_id,task.payload.revision_id);
 await exportNative('saved_draft','y','blob-y');await qualifications('applied');await native.gate('finished');
 await writeFile(resolve(root,'product-proof.json'),stringify({task_id:task.id,revision_id:task.payload.revision_id,first_controller_pid:firstPID,final_controller_pid:controller.pid,original_blob_sha256:hash(original),full_14_field_compile_x_y:true,original_blob_and_second_zip_bidirectional:true,source_y_save_only:true,applied_x_historical_identity_preserved:true,single_explicit_push:true},null,2));
}
async function remoteComparisons(){
 const comparisons=[],required=['first','zip-client-b','restored'];
 for(const label of required)for(const [suffix,wanted] of [['payload','upload.bin'],['response','expected-download.bin']]){
  const path='remote-evidence/consumer/'+label+'-'+suffix+'.bin',actual=await readFile(resolve(root,path)),expectedBytes=await readFile(resolve(root,wanted));comparisons.push({path,bytes:actual.length,sha256:hash(actual),equal:actual.equals(expectedBytes)});
 }
 const markers=(await readFile(resolve(root,'remote-evidence/marker-events.jsonl'),'utf8')).trim().split('\n').filter(Boolean).map(line=>parse(line));
 for(let i=0;i<markers.length;i++){const path='remote-evidence/marker-upload-'+i+'.bin',b=await readFile(resolve(root,path));comparisons.push({path,bytes:b.length,sha256:hash(b),equal:b.equals(await readFile(resolve(root,'upload.bin')))})}
 const exact=required.every(label=>trafficAttempts.includes(label))&&comparisons.every(v=>v.equal)&&markers.length===required.length&&markers.every(v=>v.upload_match&&v.sha256===expected.payloads['upload.bin'].sha256&&v.response_sha256===expected.payloads['expected-download.bin'].sha256);
 await writeFile(resolve(root,'remote-exact-bytes.json'),stringify({comparisons,marker_count:markers.length,exact_download_comparisons:exact},null,2));assert.equal(exact,true);return exact;
}
if(mode==='build'){await build();console.log('Build sealed; no remote write: '+root)}else{
 let failure;try{await (providerPath?runRemote():runLocal())}catch(e){failure=e;await writeFile(resolve(root,'failure.json'),stringify({at:new Date().toISOString(),message:e.message,stack:e.stack},null,2))}finally{
  if(pushPending){await writeFile(resolve(root,'pending-push.json'),stringify({controller_pid:controller.pid,action:'Resolve the original Push request/Task before stopping or writing'}));throw failure}
  for(const c of [...children].reverse())await stop(c);
  try{await native.cleanup()}catch(e){await writeFile(resolve(root,'cleanup-failure.json'),stringify({message:e.message,stack:e.stack}));throw e}
  let exact=false;if(providerPath&&!failure)exact=await remoteComparisons();
  await browserTemp.close();
  await writeFile(resolve(root,'controller-cleanup.json'),stringify({children:children.map(c=>({pid:c.pid,exit:c.exitCode,signal:c.signalCode})),local_material_completed:!failure,full_normal_material_completed:!!providerPath&&!failure&&exact,full_normal_acceptance:false},null,2));
 }
 if(failure)throw failure;console.log((providerPath?'Normal product materials complete: ':'Local checkpoint materials complete: ')+root);
}
