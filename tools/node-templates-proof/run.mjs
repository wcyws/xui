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
const privateRoot = resolve(repo, ".local/node-templates");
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
const depsParent = resolve(deps, "..");
const taskRoot = opts.deps && depsParent !== privateRoot ? privatePath(depsParent) : privateRoot;
const executions = [];
function privatePath(value) {
  const p = resolve(value);
  assert.ok(
    p.startsWith(privateRoot + "/"),
    "caller input/runtime must stay in assigned .local/node-templates",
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
        GOTMPDIR: resolve(taskRoot, "go-tmp"),
        GOCACHE: resolve(taskRoot, "go-cache"),
        GOMODCACHE: resolve(taskRoot, "go-mod"),
        npm_config_cache: resolve(taskRoot, "npm-cache"),
      },
    });
    child.on("error", reject);
    child.on("exit", (code, signal) => {
      executions.push({exe, args, cwd: repo, exit_code: code, signal, env: {GOTMPDIR: resolve(taskRoot,"go-tmp"),GOCACHE: resolve(taskRoot,"go-cache"),GOMODCACHE: resolve(taskRoot,"go-mod"),npm_config_cache: resolve(taskRoot,"npm-cache")}});
      code === 0 ? resolvePromise() : reject(new Error(`${exe} exited ${code}`));
    });
  });
}
await mkdir(resolve(taskRoot, "go-tmp"), { recursive: true, mode: 0o700 });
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
    const rest = await vite.ssrLoadModule("/src/api/templates.test.ts");
    await rest.testTemplatesREST(assert);
    const page = await vite.ssrLoadModule("/src/pages/TemplatesPage.test.tsx");
    await page.testTemplatesPage(assert, renderer.create, renderer.act);
    await page.testNodeTemplatePage(assert, renderer.create, renderer.act);
    await page.testNodeTemplateReplacementPage(assert, renderer.create, renderer.act);
    console.log(
      "REST lossless/schema/error and Templates late-response/public-controls: PASS",
    );
  } finally {
    delete globalThis.IS_REACT_ACT_ENVIRONMENT;
    await vite.close();
  }
 await command("npm", ["--prefix", "web", "run", "typecheck"]);
} else if (mode === "build") {
  const link = resolve(repo, "web/node_modules");
  assert.equal(await realpath(link), resolve(deps, "web/node_modules"));
  const bin = resolve(taskRoot, "build-bin");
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
      npm_config_cache: resolve(taskRoot, "npm-cache"),
    },
  });
  // The original build script runs unchanged; only its dependency install prefix is private.
  assert.equal(await realpath(link), resolve(deps, "web/node_modules"));
} else if (mode === "proof" || mode === "replace-proof") {
  await proof();
} else
  throw new Error(
    "usage: run.mjs deps|test|build|proof|replace-proof --input private.json --run-dir private/new-run --db private/new.db --key private/new-key --port new-port [--binary normal-build] [--chrome executable]",
  );
await writeFile(resolve(taskRoot,`${mode}-commands.json`),JSON.stringify({runner:process.argv,exit_code:0,executions},null,2),{mode:0o600});
async function proof() {
  const inputPath = privatePath(opts.input),
    run = privatePath(opts["run-dir"]),
    db = privatePath(opts.db),
    key = privatePath(opts.key);
  const port = Number(opts.port),
    binary = resolve(
      opts.controller ?? opts.binary ?? resolve(repo, "web/xpanel-controller"),
    ),
    chrome = opts.chrome ?? "/usr/bin/google-chrome";
  assert.ok(Number.isInteger(port) && port > 1024 && port < 65536);
  await mkdir(run, { recursive: false, mode: 0o700 });
  const literal = await readFile(inputPath, "utf8"),
    i = JSON.parse(literal);
  await writeFile(resolve(run, "input.json"), literal, { mode: 0o600 });
  const prepareArgs = [
    "run",
    "./tools/node-templates-proof/prepare.go",
    "-input",
    inputPath,
    "-db",
    db,
    "-key",
    key,
  ];
  await command(go, [...prepareArgs, ...(mode === "replace-proof" ? ["-mode", "replace-prepare"] : []), "-output", resolve(run, "expected.json")]);
  const { parse, stringify } = await import(
    pathToFileURL(
      resolve(deps, "web/node_modules/lossless-json/lib/esm/index.js"),
    ).href
  );
  const { chromium } = await import(
    pathToFileURL(resolve(deps, "browser/node_modules/playwright/index.mjs"))
      .href
  );
  const config = resolve(run, "controller.json");
  await writeFile(
    config,
    JSON.stringify({
      database: { path: db, busy_timeout: "5s" },
      http: { enabled: true, bind_address: "127.0.0.1", port },
      https: { enabled: false },
      secret_codec: { key_file: key },
    }),
    { mode: 0o600 },
  );
  const controllerEnvironment = { ...process.env };
  for (const name of Object.keys(controllerEnvironment))
    if (name.startsWith("XUI_CONTROLLER_")) delete controllerEnvironment[name];
  const base = `http://127.0.0.1:${port}`;
  let controller,
    browser,
    browserRecord,
    page,
    before,
    stageNumber = 0;
  const records = [],
    commands = [],
    outputs = [],
    controls = [];
  async function stage(name) {
    const output = resolve(
      run,
      `${String(stageNumber++).padStart(2, "0")}-${name}.db.json`,
    );
    await command(go, [...prepareArgs, "-mode", "snapshot", "-output", output]);
    return parse(await readFile(output, "utf8"));
  }
  const row = (s, id) => s.node_drafts.find((x) => x.node_id === id);
  const document = (s, id) => parse(row(s, id).document);
  const snapshot = (s, id) =>
    parse(
      Buffer.from(
        s.templates.find((x) => x.id === id).payload.blob_hex,
        "hex",
      ).toString(),
    );
  function unchanged(a, b, allowed = []) {
    assert.deepEqual(Object.keys(b), Object.keys(a));
    for (const table of Object.keys(a))
      if (!allowed.includes(table))
        assert.deepEqual(b[table], a[table], table + " unchanged");
  }
  function savedChange(a, b, id, want) {
    unchanged(a, b, ["node_drafts"]);
    assert.deepEqual(
      b.node_drafts.filter((x) => x.node_id !== id),
      a.node_drafts.filter((x) => x.node_id !== id),
    );
    const old = row(a, id),
      next = row(b, id);
    assert.equal(
      BigInt(String(next.draft_version)),
      BigInt(String(old.draft_version)) + 1n,
    );
    assert.equal(next.created_at, old.created_at);
    assert.equal(next.last_applied_revision, old.last_applied_revision);
    assert.notEqual(next.updated_at, old.updated_at);
    assert.deepEqual(document(b, id), parse(stringify(want)));
  }
  async function api(path, method = "GET", input, status = 200) {
    const response = await fetch(base + path, {
      method,
      ...(input === undefined
        ? {}
        : {
            headers: { "Content-Type": "application/json" },
            body: stringify(input),
          }),
    });
    const text = await response.text();
    records.push({ method, path, status: response.status, body: text, input });
    assert.equal(response.status, status);
    const body = parse(text);
    assert.ok(body.request_id);
    if (status !== 200) {
      assert.equal(body.ok, false);
      assert.ok(!("data" in body));
    }
    return body;
  }
  async function start() {
    const log = resolve(run, `controller-${records.length}.log`);
    const fs = await import("node:fs");
    const fd = fs.openSync(log, "w", 0o600);
    controller = spawn(binary, ["-config", config], {
      cwd: repo,
      stdio: ["ignore", fd, fd],
      env: controllerEnvironment,
    });
    const processRecord={exe:binary,args:["-config",config],cwd:repo,pid:controller.pid,db,key,browser:chrome,exit_code:null,signal:null};
    executions.push(processRecord);
    controller.once('exit',(code,signal)=>{processRecord.exit_code=code;processRecord.signal=signal;});
    fs.closeSync(fd);
    await new Promise((yes, no) => {
      const limit = Date.now() + 15000;
      const check = async () => {
        if (controller.exitCode !== null)
          return no(new Error("controller exited"));
        try {
          const response = await fetch(base + "/api/v1/templates");
          if (response.ok) return yes();
        } catch {}
        if (Date.now() > limit)
          return no(new Error("controller readiness timeout"));
        setTimeout(check, 100);
      };
      void check();
    });
    browser = await chromium.launch({
      executablePath: chrome,
      headless: true,
      args: ["--no-sandbox"],
    });
    const cdp = await browser.newBrowserCDPSession();
    const { processInfo } = await cdp.send("SystemInfo.getProcessInfo");
    await cdp.detach();
    const browserProcess = processInfo.find(process => process.type === "browser");
    assert.ok(browserProcess, "actual browser PID required");
    browserRecord = {exe: chrome, kind: "browser", pid: browserProcess.id, headless: true, args: ["--no-sandbox"], closed: false};
    executions.push(browserRecord);
    page = await browser.newPage();
    page.setDefaultTimeout(20000);
    page.on("response", async (response) => {
      if (response.url().includes("/api/v1/")) {
        const request = response.request();
        const text = await response.text().catch(() => null);
        records.push({
          method: request.method(),
          path: new URL(response.url()).pathname,
          status: response.status(),
          body: text,
          input: request.postData(),
        });
      }
    });
    page.on("request", (request) => {
      if (request.url().includes("/api/v1/"))
        commands.push({
          method: request.method(),
          path: new URL(request.url()).pathname,
        });
    });
  }
  async function stop() {
    if (browser) {
      await browser.close();
      browserRecord.closed = true;
      const fs = await import("node:fs");
      browserRecord.pid_present_after_close = fs.existsSync(`/proc/${browserRecord.pid}`);
      assert.equal(browserRecord.pid_present_after_close, false, "browser exited");
      browser = null;
    }
    if (controller) {
      controller.kill("SIGTERM");
      await new Promise((yes, no) => {
        if (controller.exitCode !== null) return yes();
        const timer = setTimeout(() => {
          controller.kill("SIGKILL");
          no(new Error("controller did not stop"));
        }, 10000);
        controller.once("exit", () => {
          clearTimeout(timer);
          yes();
        });
      });
      controller = null;
    }
  }
  async function action(label, path, method = "POST", status = 200) {
    const [response] = await Promise.all([
      page.waitForResponse(
        (r) =>
          new URL(r.url()).pathname === path && r.request().method() === method,
      ),
      page.getByRole("button", { name: label, exact: true }).click(),
    ]);
    assert.equal(response.status(), status);
    const body = parse(await response.text());
    assert.ok(body.request_id);
    return body;
  }

  async function basicOpen(node, id) {
    await page.goto(`${base}/nodes/${encodeURIComponent(node)}/xray`);
    const select = page.getByLabel("Existing local inbound", { exact: true });
    await select.waitFor();
    await page.waitForFunction(
      (id) =>
        [
          ...(document.querySelector('[aria-label="Existing local inbound"]')
            ?.options ?? []),
        ].some((x) => x.textContent.startsWith(id + " · ")),
      id,
    );
    const value = await select
      .locator("option")
      .evaluateAll(
        (rows, id) =>
          rows.find((x) => x.textContent.startsWith(id + " · ")).value,
        id,
      );
    await select.selectOption(value);
    await page
      .getByRole("button", { name: "Edit inbound basic fields", exact: true })
      .click();
  }
  async function localEdit(tag, port) {
    controls.push({ action: "original-basic-Submit-local", tag, port });
    await page.getByLabel("Inbound tag", { exact: true }).fill(tag);
    await page.getByLabel("Inbound port", { exact: true }).fill(String(port));
    await page
      .getByRole("button", { name: "Submit to local Draft", exact: true })
      .click();
  }
  async function saveNode(id) {
    controls.push({ action: "original-Save-Draft", node: id });
    return (await action("Save Draft", `/api/v1/nodes/${id}/draft`, "PATCH"))
      .data;
  }
  const clone = x => parse(stringify(x));
  const wantTarget = (source, address) => { const d=clone(source); d.core.api_address=address;return d; };
  async function templatesPage(kind='node') {
    await page.goto(base+'/templates');
    await page.waitForFunction(()=>document.querySelector('[aria-label="Template source Node"]')?.options.length>1);
    await page.getByLabel('Template type',{exact:true}).selectOption(kind);
  }
  async function selectCurrent(id) {
    await page.getByLabel('Current template',{exact:true}).selectOption(id);
    await page.locator('[aria-label="Template preview"]').waitFor();
    await page.waitForFunction(id=>document.querySelector('[aria-label="Template preview"]')?.textContent.includes(id),id);
  }
  async function chooseSource(kind='node',id) {
    const response=page.waitForResponse(r=>new URL(r.url()).pathname===`/api/v1/nodes/${i.source_id}/draft`);
    await page.getByLabel('Template source Node',{exact:true}).selectOption(i.source_id);
    await response;
    if(kind!=='node') {
      const selector=page.getByLabel(`Template source ${kind}`,{exact:true});
      await selector.locator(`option[value="${id}"]`).waitFor({state:'attached'});await selector.selectOption(id);
    }
  }
  async function chooseTarget(id,address) {
    const response=page.waitForResponse(r=>new URL(r.url()).pathname===`/api/v1/nodes/${id}/draft`);
    await page.getByLabel('Template target Node',{exact:true}).selectOption(id);await response;
    if(address!==undefined)await page.getByLabel('Template target APIAddress',{exact:true}).fill(address);
  }
  function safe(v, source, name,version) {
    assert.deepEqual(Object.keys(v).sort(),['id','name','type','schema_version','version','source','created_at','updated_at','counts','environment'].sort());
    assert.deepEqual(Object.keys(v.source).sort(),['node_id','draft_version','saved_at'].sort());
    assert.equal(v.type,'node');assert.equal(v.schema_version,'xui-node-template/v1');assert.equal(v.name,name);assert.equal(String(v.version),String(version));
    assert.equal(v.source.node_id,i.source_id);assert.deepEqual(clone(v.counts),clone({inbounds:source.inbounds.length,outbounds:source.outbounds.length}));
    assert.ok(v.environment.some(x=>x.name==='Core APIAddress'&&x.value===i.source_api_address));
    assert.ok(!stringify(v).includes(i.hy2_auth));assert.ok(!stringify(v).includes(i.vless_uuid));assert.ok(!stringify(v).includes('-transport-secret'));assert.ok(!stringify(v).includes('-inactive'));
  }
  function templateChange(a,b,id) {
    unchanged(a,b,['templates']);assert.deepEqual(b.templates.filter(x=>x.id!==id),a.templates.filter(x=>x.id!==id));
    assert.deepEqual(b.templates.filter(x=>x.id.startsWith(i.fixture_id+'-legacy-')),oracle.legacy);
  }
  function verifyCompiled(compiled,want) {
    const final=typeof compiled.config==='string'?parse(compiled.config):compiled.config;assert.ok(final);
    for(const [kind,tag,portValue] of [['vless',want.inbounds[0].tag,Number(String(want.inbounds[0].port))],['hysteria2',want.inbounds[1].tag,Number(String(want.inbounds[1].port))]]){
      const inbound=final.inbounds.find(x=>x.tag===tag);assert.equal(Number(String(inbound.port)),portValue);assert.equal(inbound.listen,i.listen);assert.ok(inbound.settings.clients.some(x=>kind==='vless'?x.id===i.vless_uuid:x.auth===i.hy2_auth));assert.ok(stringify(inbound).includes(i.stat_identity));
      assert.ok(final.routing.rules.some(x=>x.inboundTag?.includes(tag)&&x.outboundTag===i.outbounds.freedom.tag));if(kind==='vless')assert.equal(inbound.streamSettings.sockopt.dialerProxy,i.outbounds.freedom.tag);
    }
    assert.ok(!stringify(final).includes(String(i.vless.unsaved_port)));assert.ok(stringify(compiled).includes(i.client_id));
    for(const entry of Object.values(i.outbounds))assert.ok(final.outbounds.some(x=>x.tag===entry.tag));
    const out=tag=>final.outbounds.find(x=>x.tag===tag);
    assert.equal(out(i.outbounds.freedom.tag).settings.domainStrategy,'UseIPv4');
    assert.equal(out(i.outbounds.blackhole.tag).settings.response.type,'none');
    for(const entry of [i.outbounds.socks,i.outbounds.http]){
      const settings=out(entry.tag).settings;
      assert.equal(settings.address,i.listen);assert.equal(Number(String(settings.port)),i.vless.port);
      assert.equal(settings.user,i.fixture_id+'-username');assert.equal(settings.pass,i.hy2_auth);
    }
    assert.equal(Number(String(out(i.outbounds.hysteria2.tag).settings.version)),2);
    assert.equal(out(i.outbounds.hysteria2.tag).settings.address,i.listen);
    assert.equal(Number(String(out(i.outbounds.hysteria2.tag).settings.port)),i.hysteria2.port);
    assert.equal(out(i.outbounds.hysteria2.tag).streamSettings.hysteriaSettings.auth,i.hy2_auth);
    assert.equal(out(i.outbounds.hysteria2.tag).streamSettings.tlsSettings.serverName,'fixture.test');
    assert.equal(out(i.outbounds.wireguard.tag).settings.secretKey,want.outbounds[5].wireguard.private_key);
    assert.deepEqual(out(i.outbounds.wireguard.tag).settings.address,want.outbounds[5].wireguard.addresses);
    assert.equal(out(i.outbounds.wireguard.tag).settings.peers[0].preSharedKey,i.hy2_auth);
    assert.equal(out(i.outbounds.wireguard.tag).settings.peers[0].endpoint,want.outbounds[5].wireguard.peers[0].endpoint);
    assert.equal(out(i.outbounds.wireguard.tag).settings.reserved,want.outbounds[5].wireguard.reserved);
    assert.equal(compiled.node_id,i.target_v1_id);assert.equal(compiled.core_type,'xray');assert.equal(compiled.target_version,'26.7.28');assert.equal(compiled.api_address,i.target_v1_api_address);
    assert.deepEqual(compiled.client_identities,[{ClientID:i.client_id,CoreEmail:i.stat_identity}]);
    for(const entry of [i.vless,i.hysteria2]){
      assert.deepEqual(compiled.inbound_bindings.find(x=>x.InboundID===entry.id).ClientIDs,[i.client_id]);
      assert.equal(compiled.trace.inbound[entry.id].length,1);
    }
    for(const entry of Object.values(i.outbounds)){
      assert.equal(compiled.outbound_identities.find(x=>x.OutboundID===entry.id).Tag,entry.tag);
      assert.equal(compiled.trace.outbound[entry.id].length,1);
    }
    assert.equal(compiled.trace.client[i.client_id].length,2);assert.deepEqual(compiled.trace.node[i.target_v1_id],['']);assert.equal(compiled.validation.valid,true);
    assert.deepEqual(want.outbounds.find(x=>x.id===i.outbounds.socks.id).sockopt.dialerProxy,i.outbounds.freedom.tag,'stored SOCKS dialer preserved');
    assert.ok(stringify(final).includes(i.target_v1_api_address.split(':').at(-1)));assert.equal(final.log.loglevel,'warning');assert.equal(String(final.log.witness),'18446744073709551615');
  }

  async function replacement() {
    before=await stage('prepared');
    assert.equal(Object.keys(before).filter(x=>x!=='schema').length,15);
    const expected=parse(await readFile(resolve(run,'expected.json'),'utf8'));
    assert.deepEqual(document(before,i.source_id),expected.source);
    for(const id of [i.target_v1_id,i.retry_target_id]) {
      assert.deepEqual(document(before,id),expected.old);
      assert.ok(row(before,id).last_applied_revision);
      assert.ok(before.node_revisions.some(x=>x.revision_id===row(before,id).last_applied_revision));
      assert.equal(before.node_client_bindings.filter(x=>x.node_id===id).length,0);
      for(const group of ['inbounds','outbounds','core','raw_patch'])assert.notDeepEqual(expected.old[group],expected.source[group]);
    }
    for(const table of ['clients','node_client_bindings','node_revisions','tasks','node_quota_policies','client_quota_policies','client_contribution_watermarks','client_traffic_usage','node_snapshots'])assert.ok(before[table].length>0,table+' nonzero');
    assert.equal(before.node_quota_policies.find(x=>x.node_id===i.source_id).mode,'outbound_only');
    assert.equal(before.node_quota_policies.find(x=>x.node_id===i.target_v1_id).mode,'sum_in_out');
    oracle={input:i,source:clone(expected.source),old:clone(expected.old),v1:wantTarget(expected.source,i.target_v1_api_address),edited:null,schema:before.schema};
    await writeFile(resolve(run,'oracle.json'),stringify(oracle,null,2),{mode:0o600});
    await start();let next=await stage('started');unchanged(before,next);before=next;
    // Create through normal Templates using saved source; an earlier local edit stays local.
    await basicOpen(i.source_id,i.vless.id);await localEdit(i.vless.tag,i.vless.unsaved_port);
    next=await stage('source-unsaved');unchanged(before,next);before=next;
    await templatesPage();await chooseSource();await page.getByLabel('Template name',{exact:true}).fill(i.template_name);
    const path='/api/v1/templates';
    const created=(await action('Create template from saved source',path)).data;safe(created,oracle.source,i.template_name,1);
    next=await stage('template-created');unchanged(before,next,['templates']);assert.equal(next.templates.length,before.templates.length+1);assert.deepEqual(snapshot(next,created.id).document,oracle.source);before=next;
    const endpoint=path+'/'+created.id+'/instantiate';
    await chooseTarget(i.target_v1_id,i.target_v1_api_address);
    await page.getByLabel('Node template action',{exact:true}).selectOption('replace');
    await page.getByRole('button',{name:'Review complete replacement',exact:true}).click();
    const dialog=page.getByRole('dialog',{name:'Replace complete saved configuration'});
    await dialog.waitFor();const confirmation=await dialog.textContent();
    for(const text of [created.id,i.target_v1_id,String(row(before,i.target_v1_id).draft_version),'Inbounds','Outbounds','Core','RawPatch'])assert.ok(confirmation.includes(text));
    controls.push({action:'replacement-review',text:confirmation});
    next=await stage('confirmation-no-write');unchanged(before,next);before=next;
    await page.getByRole('button',{name:'Cancel replacement',exact:true}).click();
    next=await stage('cancel-no-write');unchanged(before,next);before=next;
    assert.equal(commands.filter(x=>x.path===endpoint&&x.method==='POST').length,0);
    await page.getByRole('button',{name:'Review complete replacement',exact:true}).click();
    const first=(await action('Confirm complete replacement and save',endpoint)).data;
    assert.deepEqual(Object.keys(first).sort(),['type','template_id','template_version','draft'].sort());assert.equal(first.type,'node');assert.equal(String(first.template_version),'1');
    next=await stage('complete-replacement');savedChange(before,next,i.target_v1_id,oracle.v1);assert.deepEqual(first.draft.document,oracle.v1);before=next;
    assert.equal(commands.filter(x=>x.path===endpoint&&x.method==='POST').length,1);
    assert.ok((await page.locator('[role="status"]').allTextContents()).join(' ').includes(i.target_v1_id));
    // Source Save and explicit template v2 update leave the saved target independent.
    await basicOpen(i.source_id,i.vless.id);await localEdit(i.vless.edited_tag,i.vless.edited_port);
    const sourceV2=clone(oracle.source);sourceV2.inbounds[0].tag=i.vless.edited_tag;sourceV2.inbounds[0].port=parse(String(i.vless.edited_port));
    await saveNode(i.source_id);next=await stage('source-saved-later');savedChange(before,next,i.source_id,sourceV2);assert.deepEqual(snapshot(next,created.id).document,oracle.source);before=next;
    await templatesPage();await selectCurrent(created.id);await chooseSource();await page.getByLabel('Template name',{exact:true}).fill(i.template_name_v2);
    const updated=(await action('Update current version from saved source',path+'/'+created.id,'PATCH')).data;safe(updated,sourceV2,i.template_name_v2,2);
    next=await stage('template-v2');unchanged(before,next,['templates']);assert.deepEqual(snapshot(next,created.id).document,sourceV2);assert.deepEqual(document(next,i.target_v1_id),oracle.v1);before=next;
    // Both P0 basic controls Submit local, then independently Save.
    oracle.edited=clone(oracle.v1);
    for(const [n,entry] of [i.vless,i.hysteria2].entries()) {
      await basicOpen(i.target_v1_id,entry.id);await localEdit(entry.edited_tag,entry.edited_port);
      next=await stage('target-local-'+n);unchanged(before,next);before=next;
      oracle.edited.inbounds[n].tag=entry.edited_tag;oracle.edited.inbounds[n].port=parse(String(entry.edited_port));
      await saveNode(i.target_v1_id);next=await stage('target-saved-'+n);savedChange(before,next,i.target_v1_id,oracle.edited);before=next;
    }
    oracle.source_v2=sourceV2;
    await writeFile(resolve(run,'oracle.json'),stringify(oracle,null,2),{mode:0o600});
    await page.goto(base+'/clients');await page.getByLabel('Exact Client ID',{exact:true}).fill(i.client_id);await action('Read identity',`/api/v1/clients/${i.client_id}`,'GET');
    await page.getByLabel('Saved Node',{exact:true}).selectOption(i.target_v1_id);
    for(const id of [i.vless.id,i.hysteria2.id]){await page.getByLabel(`Inbound ${id}`,{exact:true}).waitFor();await page.getByLabel(`Inbound ${id}`,{exact:true}).check();}
    await page.getByLabel('Binding enabled',{exact:true}).selectOption('true');
    await action('Save Binding',`/api/v1/clients/${i.client_id}/assign`);
    next=await stage('explicit-clients-binding');unchanged(before,next,['node_client_bindings']);
    const binding=next.node_client_bindings.find(x=>x.node_id===i.target_v1_id&&x.client_id===i.client_id);assert.deepEqual(parse(binding.inbound_ids),[i.vless.id,i.hysteria2.id]);assert.equal(String(binding.enabled),'1');
    assert.deepEqual(next.node_client_bindings.filter(x=>x!==binding),before.node_client_bindings);before=next;
    await stop();next=await stage('shutdown');unchanged(before,next);before=next;
    await start();next=await stage('reopened');unchanged(before,next);before=next;
    for(const entry of [i.vless,i.hysteria2]) {
      await basicOpen(i.target_v1_id,entry.id);assert.equal(await page.getByLabel('Inbound tag',{exact:true}).inputValue(),entry.edited_tag);assert.equal(await page.getByLabel('Inbound port',{exact:true}).inputValue(),String(entry.edited_port));
      controls.push({action:'fresh-controller-browser-read',id:entry.id,tag:entry.edited_tag,port:entry.edited_port});
      await page.getByRole('button',{name:'Cancel basic edit',exact:true}).click();
    }
    await basicOpen(i.target_v1_id,i.vless.id);await localEdit(i.vless.edited_tag,i.vless.unsaved_port);
    next=await stage('reopened-local-unsaved');unchanged(before,next);before=next;
    const compiled=(await action('Compile saved Draft',`/api/v1/nodes/${i.target_v1_id}/draft/compile`)).data;
    await writeFile(resolve(run,'compiled.json'),stringify(compiled,null,2),{mode:0o600});verifyCompiled(compiled,oracle.edited);
    next=await stage('compile-readonly');unchanged(before,next);before=next;
    for(const [label,target,selector,status,code] of [['old-configured',i.retry_target_id,false,409,'CONFLICT'],['disabled-empty-binding',i.binding_target_id,true,409,'CONFLICT'],['now-bound',i.target_v1_id,true,409,'CONFLICT'],['missing',i.missing_target_id,true,404,'NOT_FOUND']]) {
      const rejected=await api(endpoint,'POST',{type:'node',target_node_id:target,api_address:i.retry_api_address,...(selector?{replace_document:true}:{})},status);assert.equal(rejected.error.code,code);
      next=await stage(label+'-zero-write');unchanged(before,next);before=next;
    }
    await templatesPage();await selectCurrent(created.id);await chooseTarget(i.retry_target_id,i.retry_api_address);await page.getByLabel('Node template action',{exact:true}).selectOption('replace');
    await command(go,[...prepareArgs,'-mode','replace-fail-on']);before=await stage('postwrite-trigger-baseline');
    await page.getByRole('button',{name:'Review complete replacement',exact:true}).click();
    const failed=await action('Confirm complete replacement and save',endpoint,'POST',500);
    assert.equal(failed.error.code,'INTERNAL_ERROR');assert.ok(!('data'in failed));assert.ok(!stringify(failed).includes('postwrite_cause'));assert.equal(await page.getByLabel('Template target APIAddress',{exact:true}).inputValue(),i.retry_api_address);assert.ok((await page.locator('[role="alert"]').allTextContents()).join(' ').includes(failed.request_id));
    next=await stage('postwrite-sql-failed');unchanged(before,next);before=next;
    const fs=await import('node:fs'),log=resolve(run,'sql-cause.log'),fd=fs.openSync(log,'w',0o600);
    try {await command(go,['test','./internal/controller/app','-run','^TestNodeTemplateReplacementPostWriteSQLCauseAndRetry$','-count=1','-v'],{stdio:['ignore',fd,fd]});}finally{fs.closeSync(fd);}
    assert.ok((await readFile(log,'utf8')).includes('replace_node_template_postwrite_cause'));
    await command(go,[...prepareArgs,'-mode','fail-off']);next=await stage('trigger-removed');unchanged(before,next,['schema']);assert.deepEqual(next.schema,before.schema.filter(x=>x.name!=='fail_node_template_proof'));before=next;
    await page.getByRole('button',{name:'Review complete replacement',exact:true}).click();
    const retry=(await action('Confirm complete replacement and save',endpoint)).data;assert.equal(String(retry.template_version),'2');
    next=await stage('explicit-retry');savedChange(before,next,i.retry_target_id,wantTarget(sourceV2,i.retry_api_address));before=next;
    await stop();next=await stage('final-shutdown');unchanged(before,next);
    await writeFile(resolve(run,'proof.json'),stringify({result:'PASS',mode:'replace-proof',stages:stageNumber,template_id:created.id,failed_request_id:failed.request_id,db,key,binary,binary_sha256:createHash('sha256').update(await readFile(binary)).digest('hex'),limitations:['Central save/Compile are separate from running state.','Original polling stays enabled; this fixture SSH_AUTH failure does not guarantee production polling cannot independently write.','Original Profile/renderer/HY2Auth limits unchanged.']},null,2),{mode:0o600});
    console.log('normal Templates confirm/cancel, full replacement/preservation, original two-P0 Save/Clients/fresh-process Compile, postwrite SQL rollback/retry: PASS');
  }
  let oracle;
  try {
    if (mode === 'replace-proof') { await replacement(); return; }
    before=await stage('prepared');assert.equal(Object.keys(before).filter(x=>x!=='schema').length,15);
    const expected=parse(await readFile(resolve(run,'expected.json'),'utf8'));
    assert.deepEqual(document(before,i.source_id),expected.source,'independent typed fixture vs saved source');
    assert.ok(BigInt(String(row(before,i.target_v1_id).draft_version))>1n);
    for(const table of ['clients','node_client_bindings','node_revisions','tasks','node_quota_policies','client_quota_policies','client_contribution_watermarks','client_traffic_usage','node_snapshots'])assert.ok(before[table].length>0,table+' nonzero');
    oracle={input:i,source:clone(expected.source),v1:wantTarget(expected.source,i.target_v1_api_address),v2:null,edited:null,legacy:before.templates,schema:before.schema};
    await writeFile(resolve(run,'oracle.json'),stringify(oracle,null,2),{mode:0o600});
    await start();let next=await stage('started');unchanged(before,next);before=next;
    const path='/api/v1/templates';
    // Unsaved source controls must never enter the snapshot.
    await basicOpen(i.source_id,i.vless.id);await localEdit(i.vless.tag,i.vless.unsaved_port);
    next=await stage('source-unsaved-before-create');unchanged(before,next);before=next;
    await templatesPage();await chooseSource();await page.getByLabel('Template name',{exact:true}).fill(i.template_name);
    const created=(await action('Create template from saved source',path)).data;safe(created,oracle.source,i.template_name,1);
    next=await stage('created-v1');templateChange(before,next,created.id);assert.deepEqual(snapshot(next,created.id).document,oracle.source);before=next;
    const list=(await api(path)).data;assert.deepEqual(list.map(x=>x.id),list.map(x=>x.id).sort());assert.deepEqual([...new Set(list.map(x=>x.type))].sort(),['inbound','node','outbound']);
    assert.deepEqual((await api(path+'/'+created.id)).data,created);
    await chooseTarget(i.target_v1_id,i.target_v1_api_address);
    const first=(await action('Instantiate and save node',path+'/'+created.id+'/instantiate')).data;
    assert.deepEqual(Object.keys(first).sort(),['type','template_id','template_version','draft'].sort());assert.equal(first.type,'node');assert.equal(String(first.template_version),'1');
    next=await stage('instance-v1');savedChange(before,next,i.target_v1_id,oracle.v1);assert.deepEqual(first.draft.document,oracle.v1);before=next;
    assert.ok((await page.locator('[role="status"]').allTextContents()).join(' ').includes(String(first.draft.draft_version)));
    // Original source Save is independent; v1 remains frozen.
    await basicOpen(i.source_id,i.vless.id);await localEdit(i.vless.edited_tag,i.vless.edited_port);
    next=await stage('source-local-edit');unchanged(before,next);before=next;
    const sourceV2=clone(oracle.source);sourceV2.inbounds[0].tag=i.vless.edited_tag;sourceV2.inbounds[0].port=parse(String(i.vless.edited_port));
    await saveNode(i.source_id);next=await stage('source-v2-saved');savedChange(before,next,i.source_id,sourceV2);assert.deepEqual(snapshot(next,created.id).document,oracle.source);assert.deepEqual(document(next,i.target_v1_id),oracle.v1);before=next;
    oracle.source_v2=sourceV2;oracle.v2=wantTarget(sourceV2,i.target_v2_api_address);await writeFile(resolve(run,'oracle.json'),stringify(oracle,null,2),{mode:0o600});
    await basicOpen(i.source_id,i.vless.id);await localEdit(i.vless.edited_tag,i.vless.unsaved_port);next=await stage('source-v2-unsaved');unchanged(before,next);before=next;
    await templatesPage();await selectCurrent(created.id);await chooseSource();await page.getByLabel('Template name',{exact:true}).fill(i.template_name_v2);
    const updated=(await action('Update current version from saved source',path+'/'+created.id,'PATCH')).data;safe(updated,sourceV2,i.template_name_v2,2);assert.equal(updated.created_at,created.created_at);
    next=await stage('updated-v2');templateChange(before,next,created.id);assert.deepEqual(snapshot(next,created.id).document,sourceV2);assert.deepEqual(document(next,i.target_v1_id),oracle.v1);before=next;
    await chooseTarget(i.target_v2_id,i.target_v2_api_address);const second=(await action('Instantiate and save node',path+'/'+created.id+'/instantiate')).data;assert.equal(String(second.template_version),'2');
    next=await stage('instance-v2');savedChange(before,next,i.target_v2_id,oracle.v2);assert.deepEqual(second.draft.document,oracle.v2);before=next;
    // Existing target uses the original basic fields and separate Save.
    await basicOpen(i.target_v1_id,i.vless.id);await localEdit(i.vless.edited_tag,i.vless.edited_port);next=await stage('target-local');unchanged(before,next);before=next;
    oracle.edited=clone(oracle.v1);oracle.edited.inbounds[0].tag=i.vless.edited_tag;oracle.edited.inbounds[0].port=parse(String(i.vless.edited_port));
    await writeFile(resolve(run,'oracle.json'),stringify(oracle,null,2),{mode:0o600});await saveNode(i.target_v1_id);
    next=await stage('target-saved');savedChange(before,next,i.target_v1_id,oracle.edited);before=next;
    await basicOpen(i.target_v1_id,i.vless.id);await localEdit(i.vless.edited_tag,i.vless.unsaved_port);next=await stage('target-unsaved');unchanged(before,next);before=next;
    await action('Compile saved Draft',`/api/v1/nodes/${i.target_v1_id}/draft/compile`);
    next=await stage('unbound-compile-readonly');unchanged(before,next);before=next;
    // Original Clients explicitly associates a saved global identity with both P0 IDs.
    await page.goto(base+'/clients');await page.getByLabel('Exact Client ID',{exact:true}).fill(i.client_id);await action('Read identity',`/api/v1/clients/${i.client_id}`,'GET');
    await page.getByLabel('Saved Node',{exact:true}).selectOption(i.target_v1_id);
    for(const id of [i.vless.id,i.hysteria2.id]){await page.getByLabel(`Inbound ${id}`,{exact:true}).waitFor();await page.getByLabel(`Inbound ${id}`,{exact:true}).check();}
    await page.getByLabel('Binding enabled',{exact:true}).selectOption('true');
    const response=page.waitForResponse(r=>r.request().method()==='POST'&&r.url().includes('/clients/')&&r.url().includes('assign'));await page.getByRole('button',{name:'Save Binding',exact:true}).click();assert.equal((await response).status(),200);
    next=await stage('explicit-clients-binding');unchanged(before,next,['node_client_bindings']);
    const binding=next.node_client_bindings.find(x=>x.node_id===i.target_v1_id&&x.client_id===i.client_id);assert.deepEqual(parse(binding.inbound_ids),[i.vless.id,i.hysteria2.id]);assert.equal(String(binding.enabled),'1');
    assert.deepEqual(next.node_client_bindings.filter(x=>x!==binding),before.node_client_bindings);before=next;
    // Fresh normal process/browser on the same DB/key consumes saved identity/config.
    await stop();next=await stage('shutdown');unchanged(before,next);before=next;await start();next=await stage('reopened');unchanged(before,next);before=next;
    await basicOpen(i.target_v1_id,i.vless.id);assert.equal(await page.getByLabel('Inbound tag',{exact:true}).inputValue(),i.vless.edited_tag);assert.equal(await page.getByLabel('Inbound port',{exact:true}).inputValue(),String(i.vless.edited_port));
    controls.push({action:'new-controller-browser-saved-read',tag:i.vless.edited_tag,port:i.vless.edited_port});await page.getByRole('button',{name:'Cancel basic edit',exact:true}).click();
    const compiled=(await action('Compile saved Draft',`/api/v1/nodes/${i.target_v1_id}/draft/compile`)).data;await writeFile(resolve(run,'compiled.json'),stringify(compiled,null,2),{mode:0o600});
    verifyCompiled(compiled,oracle.edited);
    next=await stage('compiled-readonly');unchanged(before,next);before=next;
    await templatesPage();await selectCurrent(created.id);await chooseSource();await page.getByLabel('Template name',{exact:true}).fill(i.template_name_v2);
    const again=(await action('Update current version from saved source',path+'/'+created.id,'PATCH')).data;assert.equal(String(again.version),'3');next=await stage('updated-after-binding');templateChange(before,next,created.id);before=next;
    await page.getByRole('button',{name:'Delete template definition',exact:true}).click();await action('Confirm delete definition',path+'/'+created.id,'DELETE');next=await stage('deleted-definition');templateChange(before,next,created.id);assert.deepEqual(next.templates,oracle.legacy);before=next;
    await api(path+'/'+created.id,'GET',undefined,404);
    // Both old wire arms are exercised without repeating their accepted matrix.
    for(const kind of ['outbound','inbound']){
      await templatesPage(kind);await chooseSource(kind,kind==='outbound'?i.outbounds.freedom.id:i.hysteria2.id);await page.getByLabel('Template name',{exact:true}).fill(kind==='outbound'?i.outbound_template_name:i.inbound_template_name);
      const old=(await action('Create template from saved source',path)).data;assert.equal(old.type,kind);next=await stage('legacy-'+kind+'-created');templateChange(before,next,old.id);before=next;
      await chooseTarget(i.legacy_target_id);await page.getByLabel('Template new tag',{exact:true}).fill(kind==='outbound'?i.outbound_instance_tag:i.inbound_instance_tag);
      if(kind==='inbound'){await page.getByLabel('Template new port',{exact:true}).fill(String(i.inbound_instance_port));await page.getByLabel('Template target default',{exact:true}).selectOption({label:i.outbounds.freedom.id+' · '+i.outbounds.freedom.tag});}
      const result=(await action('Instantiate and save '+kind,path+'/'+old.id+'/instantiate')).data;assert.ok(kind==='outbound'?result.outbound_id:result.inbound_id);assert.ok(!('type'in result));
      const want=clone(document(before,i.legacy_target_id));const value=clone(kind==='outbound'?sourceV2.outbounds[0]:sourceV2.inbounds[1]);value.id=kind==='outbound'?'outbound-1':'inbound-1';value.tag=kind==='outbound'?i.outbound_instance_tag:i.inbound_instance_tag;if(kind==='inbound')value.port=parse(String(i.inbound_instance_port));
      want[kind==='outbound'?'outbounds':'inbounds'].push(value);next=await stage('legacy-'+kind+'-instance');savedChange(before,next,i.legacy_target_id,want);before=next;
      await chooseSource(kind,kind==='outbound'?i.outbounds.freedom.id:i.hysteria2.id);await action('Update current version from saved source',path+'/'+old.id,'PATCH');next=await stage('legacy-'+kind+'-updated');templateChange(before,next,old.id);before=next;
      await page.getByRole('button',{name:'Delete template definition',exact:true}).click();await action('Confirm delete definition',path+'/'+old.id,'DELETE');next=await stage('legacy-'+kind+'-deleted');templateChange(before,next,old.id);assert.deepEqual(next.templates,oracle.legacy);before=next;
    }
    await templatesPage();await chooseSource();await page.getByLabel('Template name',{exact:true}).fill(i.template_name_v2);
    const retry=(await action('Create template from saved source',path)).data;next=await stage('retry-template-created');templateChange(before,next,retry.id);before=next;
    const endpoint=path+'/'+retry.id+'/instantiate';
    for(const [label,target,status,code] of [['configured',i.configured_target_id,409,'CONFLICT'],['binding-empty',i.binding_target_id,409,'CONFLICT'],['applied-empty',i.applied_target_id,409,'CONFLICT'],['missing-target',i.missing_target_id,404,'NOT_FOUND']]){
      const rejected=await api(endpoint,'POST',{type:'node',target_node_id:target,api_address:i.retry_api_address},status);assert.equal(rejected.error.code,code);next=await stage(label+'-zero-write');unchanged(before,next);before=next;
    }
    await chooseTarget(i.retry_target_id,i.retry_api_address);await command(go,[...prepareArgs,'-mode','fail-on']);before=await stage('trigger-baseline');
    const failed=await action('Instantiate and save node',endpoint,'POST',500);assert.equal(failed.error.code,'INTERNAL_ERROR');assert.ok(!('data'in failed));assert.equal(await page.getByLabel('Template target APIAddress',{exact:true}).inputValue(),i.retry_api_address);assert.ok((await page.locator('[role="alert"]').allTextContents()).join(' ').includes(failed.request_id));
    next=await stage('sql-failed');unchanged(before,next);
    // HTTP deliberately hides SQL text. The real root integration also records
    // the retained provider cause and zero direct result in a separate fixture.
    const fs=await import('node:fs'),causeLog=resolve(run,'sql-cause.log'),causeFD=fs.openSync(causeLog,'w',0o600);
    try {await command(go,['test','./internal/controller/app','-run','^TestNodeTemplateRealRootWholeDocumentProfileAndSQLFailure$','-count=1','-v'],{stdio:['ignore',causeFD,causeFD]});}finally{fs.closeSync(causeFD);}
    assert.ok((await readFile(causeLog,'utf8')).includes('node_template_sql_cause'));
    await command(go,[...prepareArgs,'-mode','fail-off']);before=await stage('trigger-removed');
    const retried=(await action('Instantiate and save node',endpoint)).data;assert.equal(retried.type,'node');assert.equal(String(retried.template_version),'1');next=await stage('explicit-retry-saved');savedChange(before,next,i.retry_target_id,wantTarget(sourceV2,i.retry_api_address));before=next;
    await stop();next=await stage('final-shutdown');unchanged(before,next);
    assert.ok(!commands.some(x=>x.path.endsWith('/push')||/ssh-test|bootstrap/.test(x.path)));
    await writeFile(resolve(run,'proof.json'),JSON.stringify({input_sha256:createHash('sha256').update(literal).digest('hex'),binary_sha256:createHash('sha256').update(await readFile(binary)).digest('hex'),template:created,updated,first,second,all_crud:true,original_controls_save:true,explicit_clients_binding:true,new_process_browser_compile:true,sql_rollback:true,all15_tables:true,stages:stageNumber,no_push:true},null,2),{mode:0o600});
    console.log('normal Controller/SQLite/embedded SPA complete node CRUD/version/Save/Clients/reopen Compile/SQL rollback: PASS');
  } finally {
    await writeFile(resolve(run,'http.json'),JSON.stringify({records,commands,controls},null,2),{mode:0o600});
    if(page)await page.screenshot({path:resolve(run,'last-page.png'),fullPage:true}).catch(()=>{});await stop();
    await writeFile(resolve(run,'commands.json'),JSON.stringify({runner:process.argv,executions},null,2),{mode:0o600});
  }
}
