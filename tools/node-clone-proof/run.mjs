import assert from "node:assert/strict";
import { spawn } from "node:child_process";
import {
  readFile,
  writeFile,
  mkdir,
  copyFile,
  symlink,
  realpath,
} from "node:fs/promises";
import { resolve } from "node:path";
import { pathToFileURL, fileURLToPath } from "node:url";
import { createHash } from "node:crypto";
const repo = resolve(fileURLToPath(new URL("../..", import.meta.url)));
const privateRoot = resolve(repo, ".local/node-clone");
const args = process.argv.slice(2);
const positionalMode = args[0]?.startsWith("--") ? "proof" : args.shift();
const opts = {};
for (let n = 0; n < args.length; n += 2) {
  assert.ok(args[n].startsWith("--") && args[n + 1], "paired flags required");
  opts[args[n].slice(2)] = args[n + 1];
}
const mode = opts.mode ?? positionalMode;
const go = opts.go ?? "/usr/local/go/bin/go";
const deps = resolve(opts.deps ?? resolve(privateRoot, "deps"));
const executions = [];
function privatePath(value) {
  const p = resolve(value);
  assert.ok(
    p.startsWith(privateRoot + "/"),
    "caller input/runtime must stay in assigned .local/node-clone",
  );
  return p;
}
async function command(exe, args, options = {}) {
  return await new Promise((resolvePromise, reject) => {
    const child = spawn(exe, args, {
      cwd: repo,
      stdio: "inherit",
      ...options,
      env: {
        ...process.env,
        ...options.env,
        PATH: options.env?.PATH ?? "/usr/local/go/bin:" + process.env.PATH,
        GOTMPDIR: resolve(privateRoot, "go-tmp"),
        GOCACHE: resolve(privateRoot, "go-cache"),
        GOMODCACHE: resolve(privateRoot, "go-mod"),
        npm_config_cache: resolve(privateRoot, "npm-cache"),
      },
    });
    child.on("error", reject);
    child.on("exit", (code, signal) => {
      executions.push({exe, args, cwd: repo, exit_code: code, signal});
      code === 0 ? resolvePromise() : reject(new Error(`${exe} exited ${code}`));
    });
  });
}
await mkdir(resolve(privateRoot, "go-tmp"), { recursive: true, mode: 0o700 });
if (mode === "deps") {
  await mkdir(resolve(deps, "web"), { recursive: true });
  for (const f of ["package.json", "package-lock.json"])
    await copyFile(resolve(repo, "web", f), resolve(deps, "web", f));
  await command("npm", ["--prefix", resolve(deps, "web"), "ci"]);
  const link = resolve(repo, "web/node_modules");
  try {
    assert.equal(
      await realpath(link),
      resolve(deps, "web/node_modules"),
      "existing deps must belong to this task",
    );
  } catch (e) {
    if (e.code === "ENOENT")
      await symlink(resolve(deps,"web/node_modules"), link);
    else throw e;
  }
  await mkdir(resolve(deps, "browser"), { recursive: true });
  await command("npm", [
    "--prefix",
    resolve(deps, "browser"),
    "install",
    "--no-audit",
    "--no-fund",
    "playwright@1.56.1",
  ]);
} else if (mode === "test") {
  const web = await import(
    pathToFileURL(resolve(deps, "web/node_modules/vite/dist/node/index.js"))
      .href
  );
  const renderer = await import(
    pathToFileURL(
      resolve(deps, "web/node_modules/react-test-renderer/index.js"),
    ).href
  );
  globalThis.IS_REACT_ACT_ENVIRONMENT = true;
  const vite = await web.createServer({
    root: resolve(repo, "web"),
    server: { middlewareMode: true },
    optimizeDeps: { noDiscovery: true, include: [] },
    appType: "custom",
  });
  try {
    const rest = await vite.ssrLoadModule("/src/api/node-clone.test.ts");
    await rest.testNodeCloneREST(assert);
    const page = await vite.ssrLoadModule("/src/features/nodes/NodeClone.test.tsx");
    await page.testNodeClone(assert, renderer.create, renderer.act);
    console.log("Node clone REST and page input/cancel/source/client late-response checks: PASS");
  } finally {
    delete globalThis.IS_REACT_ACT_ENVIRONMENT;
    await vite.close();
  }
 await command("npm", ["--prefix", "web", "run", "typecheck"]);
} else if (mode === "build") {
  const link = resolve(repo, "web/node_modules");
  assert.equal(await realpath(link), resolve(deps, "web/node_modules"));
  const bin = resolve(privateRoot, "build-bin");
  await mkdir(bin, { recursive: true });
  const npmCLI = await realpath("/usr/local/bin/npm");
  await writeFile(
    resolve(bin, "npm"),
    '#!/usr/bin/env node\nconst {spawnSync}=require("node:child_process");const a=process.argv.slice(2);if(a[0]==="--prefix"&&a[1]==="web"&&a[2]==="ci")a[1]=' +
      JSON.stringify(resolve(deps, "web")) +
      ";const r=spawnSync(process.execPath,[" +
      JSON.stringify(npmCLI) +
      ',...a],{stdio:"inherit",env:process.env});process.exit(r.status??1);\n',
    { mode: 0o700 },
  );
  await command("bash", ["web/build-production.sh"], {
    env: {
      ...process.env,
      PATH: bin + ":/usr/local/go/bin:" + process.env.PATH,
      npm_config_cache: resolve(privateRoot, "npm-cache"),
    },
  });
  // The original build script runs unchanged; only its dependency install prefix is private.
  assert.equal(await realpath(link), resolve(deps, "web/node_modules"));
} else if (mode === "proof") {
  await proof();
} else
  throw new Error(
    "usage: run.mjs deps|test|build|proof --input private.json --run-dir private/new-run --db private/new.db --key private/new-key --port new-port [--binary normal-build] [--chrome executable]",
  );
await writeFile(resolve(privateRoot,`${mode}-commands.json`),JSON.stringify({runner:process.argv,exit_code:0,executions},null,2),{mode:0o600});
async function proof() {
  const inputPath=privatePath(opts.input), run=privatePath(opts['run-dir']), db=privatePath(opts.db), key=privatePath(opts.key);
  const port=Number(opts.port), binary=resolve(opts.controller??opts.binary??resolve(repo,'web/xpanel-controller')), chrome=opts.chrome??'/usr/bin/google-chrome';
  assert.ok(Number.isInteger(port)&&port>1024&&port<65536);
  await mkdir(run,{recursive:false,mode:0o700});
  const literal=await readFile(inputPath,'utf8'), i=JSON.parse(literal);
  await writeFile(resolve(run,'input.json'),literal,{mode:0o600});
  const prepareArgs=['run','./tools/node-clone-proof/prepare.go','-input',inputPath,'-db',db,'-key',key];
  await command(go,[...prepareArgs,'-output',resolve(run,'expected.json')]);
  const {parse,stringify}=await import(pathToFileURL(resolve(deps,'web/node_modules/lossless-json/lib/esm/index.js')).href);
  const {chromium}=await import(pathToFileURL(resolve(deps,'browser/node_modules/playwright/index.mjs')).href);
  const clone=x=>parse(stringify(x));
  const config=resolve(run,'controller.json');
  await writeFile(config,JSON.stringify({database:{path:db,busy_timeout:'5s'},http:{enabled:true,bind_address:'127.0.0.1',port},https:{enabled:false},secret_codec:{key_file:key}}),{mode:0o600});
  const controllerEnv={...process.env};for(const k of Object.keys(controllerEnv))if(k.startsWith('XUI_CONTROLLER_'))delete controllerEnv[k];
  const base=`http://127.0.0.1:${port}`;
  let controller,browser,page,before,stageNumber=0;
  const records=[],requests=[],controls=[];
  async function stage(name){const path=resolve(run,`${String(stageNumber++).padStart(2,'0')}-${name}.db.json`);await command(go,[...prepareArgs,'-mode','snapshot','-output',path]);return parse(await readFile(path,'utf8'));}
  const row=(s,id)=>s.node_drafts.find(x=>x.node_id===id);
  const document=(s,id)=>parse(row(s,id).document);
  function unchanged(a,b,allowed=[]){assert.deepEqual(Object.keys(b),Object.keys(a));for(const t of Object.keys(a))if(!allowed.includes(t))assert.deepEqual(b[t],a[t],t+' unchanged');}
  function savedChange(a,b,id,want){unchanged(a,b,['node_drafts']);assert.deepEqual(b.node_drafts.filter(x=>x.node_id!==id),a.node_drafts.filter(x=>x.node_id!==id));const old=row(a,id),n=row(b,id);assert.equal(BigInt(String(n.draft_version)),BigInt(String(old.draft_version))+1n);assert.equal(n.created_at,old.created_at);assert.equal(n.last_applied_revision,old.last_applied_revision);assert.deepEqual(document(b,id),want);}
  async function api(path,method='GET',input,status=200){const response=await fetch(base+path,{method,...(input===undefined?{}:{headers:{'Content-Type':'application/json'},body:stringify(input)})});const text=await response.text();records.push({method,path,input,status:response.status,body:text});assert.equal(response.status,status);const body=parse(text);assert.ok(body.request_id);if(status!==200){assert.equal(body.ok,false);assert.ok(!('data'in body));}return body;}
  async function start(){const fs=await import('node:fs'),log=resolve(run,`controller-${records.length}.log`),fd=fs.openSync(log,'w',0o600);controller=spawn(binary,['-config',config],{cwd:repo,stdio:['ignore',fd,fd],env:controllerEnv});fs.closeSync(fd);const execution={exe:binary,args:['-config',config],pid:controller.pid,db,key,cwd:repo,exit_code:null,signal:null};executions.push(execution);controller.once('exit',(code,signal)=>{execution.exit_code=code;execution.signal=signal;});await new Promise((yes,no)=>{const deadline=Date.now()+15000;const check=async()=>{if(controller.exitCode!==null)return no(new Error('Controller exited'));try{if((await fetch(base+'/api/v1/nodes')).ok)return yes();}catch{}if(Date.now()>deadline)return no(new Error('Controller readiness timeout'));setTimeout(check,100);};void check();});browser=await chromium.launch({executablePath:chrome,headless:true,args:['--no-sandbox']});page=await browser.newPage();page.setDefaultTimeout(20000);page.on('request',r=>{if(r.url().includes('/api/v1/'))requests.push({method:r.method(),path:new URL(r.url()).pathname,input:r.postData()});});page.on('response',async r=>{if(r.url().includes('/api/v1/'))records.push({method:r.request().method(),path:new URL(r.url()).pathname,status:r.status(),input:r.request().postData(),body:await r.text().catch(()=>null)});});}
  async function stop(){if(browser){await browser.close();browser=null;}if(controller){controller.kill('SIGTERM');await new Promise((yes,no)=>{if(controller.exitCode!==null)return yes();const timer=setTimeout(()=>{controller.kill('SIGKILL');no(new Error('Controller shutdown timeout'));},10000);controller.once('exit',()=>{clearTimeout(timer);yes();});});controller=null;}}
  async function action(label,path,method='POST',status=200){const [response]=await Promise.all([page.waitForResponse(r=>new URL(r.url()).pathname===path&&r.request().method()===method),page.getByRole('button',{name:label,exact:true}).click()]);assert.equal(response.status(),status);const body=parse(await response.text());assert.ok(body.request_id);if(status!==200)assert.ok(!('data'in body));return body;}
  async function basicOpen(node,id){await page.goto(`${base}/nodes/${encodeURIComponent(node)}/xray`);const select=page.getByLabel('Existing local inbound',{exact:true});await select.waitFor();await page.waitForFunction(id=>[...(document.querySelector('[aria-label="Existing local inbound"]')?.options??[])].some(x=>x.textContent.startsWith(id+' · ')),id);const value=await select.locator('option').evaluateAll((rows,id)=>rows.find(x=>x.textContent.startsWith(id+' · ')).value,id);await select.selectOption(value);await page.getByRole('button',{name:'Edit inbound basic fields',exact:true}).click();}
  async function localEdit(tag,port){controls.push({action:'original-basic-local-edit',tag,port});await page.getByLabel('Inbound tag',{exact:true}).fill(tag);await page.getByLabel('Inbound port',{exact:true}).fill(String(port));await page.getByRole('button',{name:'Submit to local Draft',exact:true}).click();}
  async function saveNode(id){controls.push({action:'original-Save-Draft',id});return(await action('Save Draft',`/api/v1/nodes/${id}/draft`,'PATCH')).data;}
  async function fillClone(source,request){await page.goto(base+'/nodes');await page.getByLabel('Clone source Node',{exact:true}).waitFor();await page.waitForFunction(id=>[...(document.querySelector('[aria-label="Clone source Node"]')?.options??[])].some(x=>x.value===id),source);await page.getByLabel('Clone source Node',{exact:true}).selectOption(source);await page.getByLabel('Clone new alias',{exact:true}).fill(request.alias);await page.getByLabel('Clone new host',{exact:true}).fill(request.host);await page.getByLabel('Clone SSH port',{exact:true}).fill(String(request.port));await page.getByLabel('Clone credential',{exact:true}).selectOption(request.credential);await page.getByLabel('Clone Core APIAddress',{exact:true}).fill(request.api_address);await page.getByRole('button',{name:'克隆新节点',exact:true}).click();}
  const wantDoc=(source,address)=>{const d=clone(source);d.core.api_address=address;return d;};
  function createdChange(a,b,data,request,source,wantPolicy){const id=data.node.ID;assert.ok(id&&!a.nodes.some(x=>x.id===id));assert.deepEqual(Object.keys(data).sort(),['node','draft','source','node_policy'].sort());assert.deepEqual(Object.keys(data.source).sort(),['node_id','draft_version','saved_at'].sort());assert.equal(data.source.node_id,source);assert.equal(String(data.source.draft_version),String(row(a,source).draft_version));assert.equal(data.source.saved_at,row(a,source).updated_at);unchanged(a,b,['nodes','node_drafts','node_quota_policies']);assert.deepEqual(b.nodes.filter(x=>x.id!==id),a.nodes);assert.deepEqual(b.node_drafts.filter(x=>x.node_id!==id),a.node_drafts);assert.deepEqual(b.node_quota_policies.filter(x=>x.node_id!==id),a.node_quota_policies);assert.equal(b.nodes.length,a.nodes.length+1);assert.equal(b.node_drafts.length,a.node_drafts.length+1);const n=b.nodes.find(x=>x.id===id);assert.equal(n.alias,request.alias);assert.equal(n.host,request.host);assert.equal(Number(String(n.ssh_port)),request.port);assert.equal(n.credential_id,request.credential);assert.deepEqual(clone(data.node),clone({ID:id,Alias:n.alias,Host:n.host,SSHPort:request.port,CredentialID:n.credential_id,CreatedAt:n.created_at,UpdatedAt:n.updated_at}));assert.equal(String(row(b,id).draft_version),'2');assert.equal(row(b,id).last_applied_revision,'');assert.notEqual(row(b,id).created_at,row(a,source).created_at);assert.deepEqual(document(b,id),wantDoc(document(a,source),request.api_address));assert.deepEqual(data.draft.document,document(b,id));assert.equal(data.draft.node_id,id);if(wantPolicy===null){assert.equal(data.node_policy,null);assert.ok(!b.node_quota_policies.some(x=>x.node_id===id));}else{assert.deepEqual(clone(data.node_policy),clone({node_id:id,quota_bytes:wantPolicy.quota_bytes,node_usage_mode:wantPolicy.node_usage_mode}));const p=b.node_quota_policies.find(x=>x.node_id===id);assert.equal(String(p.quota_bytes),String(wantPolicy.quota_bytes));assert.equal(p.mode,wantPolicy.node_usage_mode);}return id;}
  let oracle,first,id;
  try{
    before=await stage('prepared');assert.equal(Object.keys(before).filter(x=>x!=='schema').length,15);
    for(const t of ['clients','node_client_bindings','node_revisions','tasks','node_quota_policies','client_quota_policies','client_contribution_watermarks','client_traffic_usage','node_snapshots','node_ssh_host_keys','templates'])assert.ok(before[t].length>0,t+' nonzero');
    const expected=parse(await readFile(resolve(run,'expected.json'),'utf8'));assert.deepEqual(document(before,i.source_id),expected.source);
    oracle={source:clone(expected.source),clone:wantDoc(expected.source,i.clone.api_address),edited:null,policy:{quota_bytes:parse(String(i.source_quota)),node_usage_mode:i.source_mode},initial:before};
    await writeFile(resolve(run,'oracle.json'),stringify(oracle,null,2),{mode:0o600});
    await start();let next=await stage('started');unchanged(before,next);before=next;
    await basicOpen(i.source_id,i.vless.id);await localEdit(i.vless.tag,i.vless.unsaved_port);next=await stage('source-unsaved-local');unchanged(before,next);before=next;
    await fillClone(i.source_id,i.clone);await page.getByText(String(i.source_quota),{exact:false}).first().waitFor();await page.getByText(i.source_mode,{exact:false}).first().waitFor();next=await stage('clone-confirmation');unchanged(before,next);before=next;
    first=(await action('确认克隆新节点',`/api/v1/nodes/${i.source_id}/clone`)).data;
    next=await stage('new-node-full-draft-independent-a');id=createdChange(before,next,first,i.clone,i.source_id,oracle.policy);assert.deepEqual(document(next,id),oracle.clone);before=next;
    assert.ok((await page.locator('[role="status"]').allTextContents()).join(' ').includes(id));
    assert.deepEqual((await api(`/api/v1/nodes/${id}/traffic-policy`)).data,first.node_policy);next=await stage('cloned-a-get-readonly');unchanged(before,next);before=next;
    await basicOpen(i.source_id,i.vless.id);await localEdit(i.vless.edited_tag,i.vless.edited_port);await saveNode(i.source_id);const sourceV2=clone(oracle.source);sourceV2.inbounds[0].tag=i.vless.edited_tag;sourceV2.inbounds[0].port=parse(String(i.vless.edited_port));next=await stage('source-later-save');savedChange(before,next,i.source_id,sourceV2);assert.deepEqual(document(next,id),oracle.clone);before=next;
    const policyResult=(await api(`/api/v1/nodes/${i.source_id}/traffic-policy`,'PATCH',{quota_bytes:parse(String(i.source_quota_v2)),node_usage_mode:i.source_mode_v2})).data;assert.equal(policyResult.saved,true);next=await stage('source-later-explicit-policy-save-sync');unchanged(before,next,['node_quota_policies']);assert.deepEqual(next.node_quota_policies.filter(x=>x.node_id!==i.source_id),before.node_quota_policies.filter(x=>x.node_id!==i.source_id));assert.deepEqual(document(next,id),oracle.clone);assert.deepEqual((await api(`/api/v1/nodes/${id}/traffic-policy`)).data,first.node_policy);before=next;
    for(const [name,source,request,want] of [['zero',i.zero_source_id,i.zero_clone,{quota_bytes:parse('0'),node_usage_mode:'outbound_only'}],['missing',i.missing_policy_source_id,i.missing_policy_clone,null]]){const data=(await api(`/api/v1/nodes/${source}/clone`,'POST',request)).data;next=await stage(name+'-policy-new-node');const created=createdChange(before,next,data,request,source,want);before=next;if(want===null)assert.equal((await api(`/api/v1/nodes/${created}/traffic-policy`,'GET',undefined,404)).error.code,'NOT_FOUND');else assert.deepEqual((await api(`/api/v1/nodes/${created}/traffic-policy`)).data,data.node_policy);next=await stage(name+'-policy-get');unchanged(before,next);before=next;}
    await basicOpen(id,i.vless.id);await localEdit(i.vless.edited_tag,i.vless.edited_port);next=await stage('clone-original-local-edit');unchanged(before,next);before=next;
    oracle.edited=clone(oracle.clone);oracle.edited.inbounds[0].tag=i.vless.edited_tag;oracle.edited.inbounds[0].port=parse(String(i.vless.edited_port));await saveNode(id);next=await stage('clone-original-save');savedChange(before,next,id,oracle.edited);before=next;
    await page.goto(base+'/clients');await page.getByLabel('Exact Client ID',{exact:true}).fill(i.client_id);await action('Read identity',`/api/v1/clients/${i.client_id}`,'GET');await page.getByLabel('Saved Node',{exact:true}).selectOption(id);for(const inbound of [i.vless.id,i.hysteria2.id]){await page.getByLabel(`Inbound ${inbound}`,{exact:true}).waitFor();await page.getByLabel(`Inbound ${inbound}`,{exact:true}).check();}await page.getByLabel('Binding enabled',{exact:true}).selectOption('true');await action('Save Binding',`/api/v1/clients/${i.client_id}/assign`);next=await stage('original-clients-explicit-association');unchanged(before,next,['node_client_bindings']);const binding=next.node_client_bindings.find(x=>x.node_id===id);assert.equal(binding.client_id,i.client_id);assert.deepEqual(parse(binding.inbound_ids),[i.vless.id,i.hysteria2.id]);assert.equal(String(binding.enabled),'1');assert.deepEqual(next.node_client_bindings.filter(x=>x.node_id!==id),before.node_client_bindings);before=next;
    await stop();next=await stage('first-shutdown');unchanged(before,next);before=next;await start();next=await stage('same-db-key-reopened');unchanged(before,next);before=next;
    await basicOpen(id,i.vless.id);assert.equal(await page.getByLabel('Inbound tag',{exact:true}).inputValue(),i.vless.edited_tag);assert.equal(await page.getByLabel('Inbound port',{exact:true}).inputValue(),String(i.vless.edited_port));controls.push({action:'fresh-controller-browser-read',id,tag:i.vless.edited_tag,port:i.vless.edited_port});await page.getByRole('button',{name:'Cancel basic edit',exact:true}).click();
    const compiled=(await action('Compile saved Draft',`/api/v1/nodes/${id}/draft/compile`)).data;await writeFile(resolve(run,'compiled.json'),stringify(compiled,null,2),{mode:0o600});const final=typeof compiled.config==='string'?parse(compiled.config):compiled.config;
    for(const [kind,tag,portValue]of[['vless',i.vless.edited_tag,i.vless.edited_port],['hysteria2',i.hysteria2.tag,i.hysteria2.port]]){const inbound=final.inbounds.find(x=>x.tag===tag);assert.equal(Number(String(inbound.port)),portValue);assert.equal(inbound.listen,i.listen);assert.ok(inbound.settings.clients.some(x=>kind==='vless'?x.id===i.vless_uuid:x.auth===i.hy2_auth));assert.ok(stringify(inbound).includes(i.stat_identity));assert.ok(final.routing.rules.some(x=>x.inboundTag?.includes(tag)&&x.outboundTag===i.outbounds.freedom.tag));if(kind==='vless')assert.equal(inbound.streamSettings.sockopt.dialerProxy,i.outbounds.freedom.tag);}
    for(const entry of Object.values(i.outbounds))assert.ok(final.outbounds.some(x=>x.tag===entry.tag));const out=tag=>final.outbounds.find(x=>x.tag===tag);
    assert.equal(out(i.outbounds.freedom.tag).settings.domainStrategy,'UseIPv4');assert.equal(out(i.outbounds.blackhole.tag).settings.response.type,'none');for(const entry of[i.outbounds.socks,i.outbounds.http]){assert.equal(out(entry.tag).settings.address,i.listen);assert.equal(Number(String(out(entry.tag).settings.port)),i.vless.port);assert.equal(out(entry.tag).settings.user,i.fixture_id+'-username');assert.equal(out(entry.tag).settings.pass,i.hy2_auth);}
    assert.equal(Number(String(out(i.outbounds.hysteria2.tag).settings.version)),2);assert.equal(out(i.outbounds.hysteria2.tag).streamSettings.hysteriaSettings.auth,i.hy2_auth);assert.equal(out(i.outbounds.hysteria2.tag).settings.address,i.listen);assert.equal(Number(String(out(i.outbounds.hysteria2.tag).settings.port)),i.hysteria2.port);assert.equal(out(i.outbounds.hysteria2.tag).streamSettings.tlsSettings.serverName,'fixture.test');
    assert.equal(out(i.outbounds.wireguard.tag).settings.secretKey,oracle.edited.outbounds[5].wireguard.private_key);assert.deepEqual(out(i.outbounds.wireguard.tag).settings.address,oracle.edited.outbounds[5].wireguard.addresses);assert.equal(out(i.outbounds.wireguard.tag).settings.peers[0].preSharedKey,i.hy2_auth);assert.equal(out(i.outbounds.wireguard.tag).settings.peers[0].endpoint,oracle.edited.outbounds[5].wireguard.peers[0].endpoint);assert.equal(out(i.outbounds.wireguard.tag).settings.reserved,oracle.edited.outbounds[5].wireguard.reserved);
    assert.equal(compiled.node_id,id);assert.equal(compiled.core_type,'xray');assert.equal(compiled.target_version,'26.7.28');assert.equal(compiled.api_address,i.clone.api_address);assert.deepEqual(compiled.client_identities,[{ClientID:i.client_id,CoreEmail:i.stat_identity}]);for(const entry of[i.vless,i.hysteria2]){assert.deepEqual(compiled.inbound_bindings.find(x=>x.InboundID===entry.id).ClientIDs,[i.client_id]);assert.equal(compiled.trace.inbound[entry.id].length,1);}assert.ok(stringify(final.log).includes('18446744073709551615'));next=await stage('fresh-saved-compile-pure');unchanged(before,next);before=next;
    for(const[name,source,request,status,code]of[['missing-draft',i.missing_draft_source_id,i.retry_clone,404,'NOT_FOUND'],['bad-credential',i.source_id,{...i.retry_clone,credential:i.fixture_id+'-missing-credential'},404,'NOT_FOUND'],['unsupported-active',i.unsupported_source_id,i.retry_clone,400,'INVALID_ARGUMENT']]){assert.equal((await api(`/api/v1/nodes/${source}/clone`,'POST',request,status)).error.code,code);next=await stage(name+'-zero-write');unchanged(before,next);before=next;}
    await fillClone(i.source_id,i.retry_clone);await command(go,[...prepareArgs,'-mode','fail-on']);before=await stage('after-node-trigger-installed');const failed=await action('确认克隆新节点',`/api/v1/nodes/${i.source_id}/clone`,'POST',500);assert.equal(failed.error.code,'INTERNAL_ERROR');assert.equal(await page.getByLabel('Clone new alias',{exact:true}).inputValue(),i.retry_clone.alias);assert.equal(await page.getByLabel('Clone Core APIAddress',{exact:true}).inputValue(),i.retry_clone.api_address);assert.ok((await page.locator('[role="alert"]').allTextContents()).join(' ').includes(failed.request_id));next=await stage('new-node-written-then-sql-abort-zero-partial');unchanged(before,next);
    await command(go,[...prepareArgs,'-mode','fail-off']);before=await stage('trigger-removed');await page.getByRole('button',{name:'克隆新节点',exact:true}).click();const retried=(await action('确认克隆新节点',`/api/v1/nodes/${i.source_id}/clone`)).data;next=await stage('explicit-retry-full-create');createdChange(before,next,retried,i.retry_clone,i.source_id,{quota_bytes:parse(String(i.source_quota_v2)),node_usage_mode:i.source_mode_v2});before=next;
    await stop();next=await stage('final-shutdown');unchanged(before,next);assert.ok(!requests.some(x=>x.path.endsWith('/push')||x.path.endsWith('/test-ssh')||x.path.includes('/bootstrap')));
    await writeFile(resolve(run,'oracle.json'),stringify(oracle,null,2),{mode:0o600});await writeFile(resolve(run,'proof.json'),JSON.stringify({input_sha256:createHash('sha256').update(literal).digest('hex'),binary_sha256:createHash('sha256').update(await readFile(binary)).digest('hex'),first_node:id,clone_result:first,original_controls_save:true,explicit_existing_client_binding:true,new_process_browser_compile:true,source_saved_only:true,independent_a_zero_missing:true,after_node_insert_sql_rollback:true,explicit_retry:true,all15_tables_and_schema:true,stages:stageNumber,no_automatic_ssh_bootstrap_compile_push:true,polling:'unchanged production scheduler; fixture private key cannot authenticate; all snapshots included'},null,2),{mode:0o600});console.log('normal Nodes/new Node/full Document/independent A/original Save-Clients/fresh Controller-browser Compile/after-Node SQL rollback: PASS');
  }finally{await writeFile(resolve(run,'http.json'),JSON.stringify({records,requests,controls},null,2),{mode:0o600});if(page)await page.screenshot({path:resolve(run,'last-page.png'),fullPage:true}).catch(()=>{});await stop();await writeFile(resolve(run,'commands.json'),JSON.stringify({runner:process.argv,executions},null,2),{mode:0o600});}
}
