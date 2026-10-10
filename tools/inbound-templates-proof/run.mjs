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
const privateRoot = resolve(repo, ".local/inbound-templates");
const args = process.argv.slice(2);
const mode = args[0]?.startsWith("--") ? "proof" : args.shift();
const opts = {};
for (let n = 0; n < args.length; n += 2) {
  assert.ok(args[n].startsWith("--") && args[n + 1], "paired flags required");
  opts[args[n].slice(2)] = args[n + 1];
}
const go = opts.go ?? "/usr/local/go/bin/go";
const deps = resolve(privateRoot, "deps");
function privatePath(value) {
  const p = resolve(value);
  assert.ok(
    p.startsWith(privateRoot + "/"),
    "caller input/runtime must stay in assigned .local/inbound-templates",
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
    child.on("exit", (code) =>
      code === 0
        ? resolvePromise()
        : reject(new Error(`${exe} exited ${code}`)),
    );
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
      await symlink("../.local/inbound-templates/deps/web/node_modules", link);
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
    console.log(
      "REST lossless/schema/error and Templates late-response/public-controls: PASS",
    );
  } finally {
    delete globalThis.IS_REACT_ACT_ENVIRONMENT;
    await vite.close();
  }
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
    "./tools/inbound-templates-proof/prepare.go",
    "-input",
    inputPath,
    "-db",
    db,
    "-key",
    key,
  ];
  await command(go, [...prepareArgs, "-output", resolve(run, "expected.json")]);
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

  async function templates(type = "inbound") {
    await page.goto(base + "/templates");
    await page.getByLabel("Template type", { exact: true }).waitFor();
    await page.waitForFunction(
      () =>
        document.querySelector('[aria-label="Template source Node"]')?.options
          .length > 1,
    );
    await page.getByLabel("Template type", { exact: true }).selectOption(type);
  }
  async function chooseSource(id, type = "inbound") {
    await page
      .getByLabel("Template source Node", { exact: true })
      .selectOption(i.source_id);
    const select = page.getByLabel(`Template source ${type}`, { exact: true });
    await select
      .locator(`option[value="${id}"]`)
      .waitFor({ state: "attached" });
    await select.selectOption(id);
  }
  async function chooseTarget() {
    await page
      .getByLabel("Template target Node", { exact: true })
      .selectOption(i.target_id);
    await page.waitForFunction(
      (id) =>
        [
          ...(document.querySelector('[aria-label="Template target default"]')
            ?.options ?? []),
        ].some((x) => x.textContent.startsWith(id + " · ")),
      i.refs.default_id,
    );
  }
  async function instanceFields(p, version, dialer) {
    await page
      .getByLabel("Template new tag", { exact: true })
      .fill(p[`tag_v${version}`]);
    await page
      .getByLabel("Template new port", { exact: true })
      .fill(String(p[`port_v${version}`]));
    await page
      .getByLabel("Template target default", { exact: true })
      .selectOption({ label: i.refs.default_id + " · " + i.refs.default_tag });
    if (dialer)
      await page
        .getByLabel("Template target dialer", { exact: true })
        .selectOption(i.refs.dialer_id);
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
  function newConfig(original, p, version, id, dialer) {
    return {
      ...original,
      id,
      tag: p[`tag_v${version}`],
      port: p[`port_v${version}`],
      default_outbound_id: i.refs.default_id,
      sockopt: {
        ...original.sockopt,
        dialerProxy: dialer ? i.refs.dialer_tag : "",
      },
    };
  }
  function safe(view, p, protocol, version) {
    assert.equal(view.type, "inbound");
    assert.equal(view.schema_version, "xui-inbound-template/v1");
    assert.equal(view.name, p.template_name);
    assert.equal(view.protocol, protocol);
    assert.equal(String(view.version), String(version));
    assert.deepEqual(
      Object.keys(view.source).sort(),
      ["node_id", "inbound_id", "draft_version", "saved_at"].sort(),
    );
    assert.deepEqual(Object.keys(view.references), ["dialer_proxy_required"]);
    assert.equal(view.source.node_id, i.source_id);
    assert.equal(view.source.inbound_id, p.source_inbound_id);
    assert.ok(!stringify(view).includes(i.hy2_auth));
    assert.ok(!stringify(view).includes("source-dialer-secret"));
    assert.ok(!stringify(view).includes("opaque-transport-auth"));
    assert.deepEqual(view.environment.slice(0, 2), [
      { name: "Listen", value: i.listen },
      { name: "Sockopt interface", value: i.interface },
    ]);
  }
  try {
    before = await stage("prepared");
    assert.equal(Object.keys(before).filter((x) => x !== "schema").length, 15);
    assert.equal(before.templates.length, 6);
    for (const table of [
      "clients",
      "node_client_bindings",
      "node_revisions",
      "tasks",
      "node_quota_policies",
      "client_quota_policies",
      "client_contribution_watermarks",
      "client_traffic_usage",
      "node_snapshots",
    ])
      assert.ok(before[table].length > 0, table + " nonzero");
    const oracle = {
      input: i,
      ids: {
        vless_v1: "inbound-3",
        vless_v2: "inbound-5",
        hysteria2_v1: "inbound-6",
        hysteria2_v2: "inbound-7",
        retry: "inbound-8",
      },
      source: document(before, i.source_id),
      target: document(before, i.target_id),
      legacy: before.templates,
    };
    await writeFile(resolve(run, "oracle.json"), stringify(oracle, null, 2), {
      mode: 0o600,
    });
    await start();
    const started = await stage("started");
    unchanged(before, started);
    before = started;
    const targetPath = `/api/v1/nodes/${i.target_id}/draft`;
    const templatesPath = "/api/v1/templates";
    for (const [protocol, ids] of [
      ["vless", ["inbound-3", "inbound-5"]],
      ["hysteria2", ["inbound-6", "inbound-7"]],
    ]) {
      const p = i[protocol],
        dialer = protocol === "vless";
      await templates();
      await chooseSource(p.source_inbound_id);
      await page
        .getByLabel("Template name", { exact: true })
        .fill(p.template_name);
      const created = (
        await action("Create template from saved source", templatesPath)
      ).data;
      safe(created, p, protocol, 1);
      let next = await stage(protocol + "-created");
      unchanged(before, next, ["templates"]);
      assert.deepEqual(
        next.templates.filter((x) => x.id !== created.id),
        before.templates,
      );
      const original = document(before, i.source_id).inbounds.find(
        (x) => x.id === p.source_inbound_id,
      );
      assert.deepEqual(snapshot(next, created.id).inbound, original);
      before = next;
      const listed = (await api(templatesPath)).data;
      assert.ok(
        listed.some((x) => x.type === "outbound") &&
          listed.some((x) => x.id === created.id),
      );
      assert.deepEqual(
        listed.map((x) => x.id),
        listed.map((x) => x.id).sort(),
      );
      assert.deepEqual(
        (await api(templatesPath + "/" + created.id)).data,
        created,
      );
      // Source changes remain independent, through original actual controls and Save.
      await basicOpen(i.source_id, p.source_inbound_id);
      await localEdit(i.template_prefix + "-source-" + protocol, p.port_v2);
      next = await stage(protocol + "-source-local");
      unchanged(before, next);
      const sourceSaved = await saveNode(i.source_id);
      const wantSource = {
        ...document(before, i.source_id),
        inbounds: document(before, i.source_id).inbounds.map((x) =>
          x.id === p.source_inbound_id ? { ...x, port: p.port_v2 } : x,
        ),
      };
      next = await stage(protocol + "-source-saved");
      savedChange(before, next, i.source_id, wantSource);
      assert.deepEqual(snapshot(next, created.id).inbound, original);
      before = next;
      await basicOpen(i.source_id, p.source_inbound_id);
      await localEdit(
        i.template_prefix + "-source-" + protocol,
        p.unsaved_port,
      );
      next = await stage(protocol + "-source-unsaved");
      unchanged(before, next);
      await templates();
      await page
        .getByLabel("Current template", { exact: true })
        .selectOption(created.id);
      await page
        .getByRole("heading", { name: p.template_name, exact: true })
        .waitFor();
      await chooseTarget();
      await instanceFields(p, 1, dialer);
      const first = (
        await action(
          "Instantiate and save inbound",
          templatesPath + "/" + created.id + "/instantiate",
        )
      ).data;
      assert.deepEqual(
        Object.keys(first).sort(),
        ["template_id", "template_version", "inbound_id", "draft"].sort(),
      );
      assert.equal(first.inbound_id, ids[0]);
      assert.equal(String(first.template_version), "1");
      const firstConfig = newConfig(original, p, 1, ids[0], dialer);
      let want = {
        ...document(before, i.target_id),
        inbounds: [...document(before, i.target_id).inbounds, firstConfig],
      };
      next = await stage(protocol + "-instance-v1");
      savedChange(before, next, i.target_id, want);
      assert.deepEqual(first.draft.document, parse(stringify(want)));
      before = next;
      await chooseSource(p.source_inbound_id);
      await page
        .getByLabel("Template name", { exact: true })
        .fill(p.template_name);
      const updated = (
        await action(
          "Update current version from saved source",
          templatesPath + "/" + created.id,
          "PATCH",
        )
      ).data;
      safe(updated, p, protocol, 2);
      assert.equal(updated.created_at, created.created_at);
      next = await stage(protocol + "-updated");
      unchanged(before, next, ["templates"]);
      assert.deepEqual(
        next.templates.filter((x) => x.id !== created.id),
        before.templates.filter((x) => x.id !== created.id),
      );
      assert.deepEqual(
        snapshot(next, created.id).inbound,
        sourceSaved.document.inbounds.find((x) => x.id === p.source_inbound_id),
      );
      before = next;
      await instanceFields(p, 2, dialer);
      const second = (
        await action(
          "Instantiate and save inbound",
          templatesPath + "/" + created.id + "/instantiate",
        )
      ).data;
      assert.equal(second.inbound_id, ids[1]);
      assert.equal(String(second.template_version), "2");
      const secondConfig = newConfig(
        { ...original, port: p.port_v2 },
        p,
        2,
        ids[1],
        dialer,
      );
      want = {
        ...document(before, i.target_id),
        inbounds: [...document(before, i.target_id).inbounds, secondConfig],
      };
      next = await stage(protocol + "-instance-v2");
      savedChange(before, next, i.target_id, want);
      assert.deepEqual(second.draft.document, parse(stringify(want)));
      before = next;
      // Original editor Submit is local; its Save is a separate single Draft update.
      await basicOpen(i.target_id, ids[1]);
      assert.equal(
        await page.getByLabel("Inbound port", { exact: true }).inputValue(),
        String(p.port_v2),
      );
      await localEdit(p.edited_tag, p.edited_port);
      next = await stage(protocol + "-target-local");
      unchanged(before, next);
      await saveNode(i.target_id);
      want = {
        ...document(before, i.target_id),
        inbounds: document(before, i.target_id).inbounds.map((x) =>
          x.id === ids[1]
            ? { ...x, tag: p.edited_tag, port: p.edited_port }
            : x,
        ),
      };
      next = await stage(protocol + "-target-saved");
      savedChange(before, next, i.target_id, want);
      before = next;
      await basicOpen(i.target_id, ids[1]);
      await localEdit(p.edited_tag, p.unsaved_port);
      next = await stage(protocol + "-target-unsaved");
      unchanged(before, next);
      outputs.push({ protocol, template: updated, first, second, ids });
    }
    // Only the original Clients form adds explicit membership to an existing identity.
    await page.goto(base + "/clients");
    await page.getByLabel("Exact Client ID", { exact: true }).fill(i.client_id);
    await action("Read identity", `/api/v1/clients/${i.client_id}`, "GET");
    await page
      .getByLabel("Saved Node", { exact: true })
      .selectOption(i.target_id);
    await page.getByLabel("Inbound inbound-7", { exact: true }).waitFor();
    for (const id of ["inbound-3", "inbound-5", "inbound-6", "inbound-7"])
      await page.getByLabel(`Inbound ${id}`, { exact: true }).check();
    await page
      .getByLabel("Binding enabled", { exact: true })
      .selectOption("true");
    const bindingResponse = page.waitForResponse(
      (r) =>
        r.request().method() === "POST" &&
        r.url().includes("/clients/") &&
        r.url().includes("assign"),
    );
    await page
      .getByRole("button", { name: "Save Binding", exact: true })
      .click();
    const bindingHTTP = await bindingResponse;
    assert.equal(bindingHTTP.status(), 200);
    let next = await stage("explicit-binding");
    unchanged(before, next, ["node_client_bindings"]);
    const binding = next.node_client_bindings.find(
      (x) => x.node_id === i.target_id && x.client_id === i.client_id,
    );
    const oldBinding = before.node_client_bindings.find(
      (x) => x.node_id === i.target_id && x.client_id === i.client_id,
    );
    assert.deepEqual(parse(binding.inbound_ids), [
      "inbound-1",
      "inbound-3",
      "inbound-5",
      "inbound-6",
      "inbound-7",
    ]);
    assert.equal(String(binding.enabled), "1");
    assert.equal(binding.created_at, oldBinding.created_at);
    assert.deepEqual(
      next.node_client_bindings.filter((x) => x !== binding),
      before.node_client_bindings.filter((x) => x !== oldBinding),
    );
    before = next;
    // Delete only definitions after membership; instances and explicit Binding stay.
    for (const out of outputs) {
      await templates();
      await page
        .getByLabel("Current template", { exact: true })
        .selectOption(out.template.id);
      await page
        .getByRole("button", {
          name: "Delete template definition",
          exact: true,
        })
        .click();
      await action(
        "Confirm delete definition",
        templatesPath + "/" + out.template.id,
        "DELETE",
      );
      next = await stage(out.protocol + "-deleted");
      unchanged(before, next, ["templates"]);
      assert.deepEqual(
        next.templates,
        before.templates.filter((x) => x.id !== out.template.id),
      );
      before = next;
      await api(templatesPath + "/" + out.template.id, "GET", undefined, 404);
    }
    // One original four-field outbound CRUD/instantiate compatibility flow.
    await templates("outbound");
    await chooseSource(i.outbound.source_outbound_id, "outbound");
    await page
      .getByLabel("Template name", { exact: true })
      .fill(i.outbound.template_name);
    const old = (
      await action("Create template from saved source", templatesPath)
    ).data;
    assert.equal(old.type, "outbound");
    next = await stage("outbound-created");
    unchanged(before, next, ["templates"]);
    assert.deepEqual(
      next.templates.filter((x) => x.id !== old.id),
      before.templates,
    );
    before = next;
    await page
      .getByLabel("Template target Node", { exact: true })
      .selectOption(i.target_id);
    await page
      .getByLabel("Template new tag", { exact: true })
      .fill(i.outbound.tag);
    const oldInst = (
      await action(
        "Instantiate and save outbound",
        templatesPath + "/" + old.id + "/instantiate",
      )
    ).data;
    assert.ok(oldInst.outbound_id && !("inbound_id" in oldInst));
    const oldSource = document(before, i.source_id).outbounds.find(
      (x) => x.id === i.outbound.source_outbound_id,
    );
    const expectedOld = {
      ...oldSource,
      id: oldInst.outbound_id,
      tag: i.outbound.tag,
      sockopt: { ...oldSource.sockopt, dialerProxy: "" },
    };
    const wantOld = {
      ...document(before, i.target_id),
      outbounds: [...document(before, i.target_id).outbounds, expectedOld],
    };
    next = await stage("outbound-instance");
    savedChange(before, next, i.target_id, wantOld);
    before = next;
    await chooseSource(i.outbound.source_outbound_id, "outbound");
    await action(
      "Update current version from saved source",
      templatesPath + "/" + old.id,
      "PATCH",
    );
    next = await stage("outbound-updated");
    unchanged(before, next, ["templates"]);
    before = next;
    await page
      .getByRole("button", { name: "Delete template definition", exact: true })
      .click();
    await action(
      "Confirm delete definition",
      templatesPath + "/" + old.id,
      "DELETE",
    );
    next = await stage("outbound-deleted");
    unchanged(before, next, ["templates"]);
    assert.deepEqual(next.templates, oracle.legacy);
    before = next;
    // Fresh normal process and fresh browser, same actual DB/key.
    await stop();
    next = await stage("shutdown");
    unchanged(before, next);
    before = next;
    await start();
    next = await stage("reopened");
    unchanged(before, next);
    before = next;
    for (const protocol of ["vless", "hysteria2"]) {
      const p = i[protocol],
        id = protocol === "vless" ? "inbound-5" : "inbound-7";
      await basicOpen(i.target_id, id);
      assert.equal(
        await page.getByLabel("Inbound tag", { exact: true }).inputValue(),
        p.edited_tag,
      );
      assert.equal(
        await page.getByLabel("Inbound port", { exact: true }).inputValue(),
        String(p.edited_port),
      );
      controls.push({
        action: "fresh-process-browser-basic-read",
        protocol,
        tag: await page.getByLabel("Inbound tag", { exact: true }).inputValue(),
        port: await page
          .getByLabel("Inbound port", { exact: true })
          .inputValue(),
      });
      await page
        .getByRole("button", { name: "Cancel basic edit", exact: true })
        .click();
    }
    const compiled = (
      await action(
        "Compile saved Draft",
        `/api/v1/nodes/${i.target_id}/draft/compile`,
      )
    ).data;
    await writeFile(
      resolve(run, "compiled.json"),
      stringify(compiled, null, 2),
      { mode: 0o600 },
    );
    next = await stage("compiled-readonly");
    unchanged(before, next);
    before = next;
    const final = compiled.config;
    assert.ok(final, "actual compiled config carrier");
    const configJSON = typeof final === "string" ? parse(final) : final;
    for (const protocol of ["vless", "hysteria2"]) {
      const p = i[protocol],
        v = configJSON.inbounds.find((x) => x.tag === p.edited_tag);
      assert.equal(Number(String(v.port)), p.edited_port);
      assert.equal(v.listen, i.listen);
      assert.ok(
        v.settings.clients.some((x) =>
          protocol === "vless" ? x.id === i.vless_uuid : x.auth === i.hy2_auth,
        ),
      );
      assert.ok(stringify(v).includes(i.stat_identity));
      assert.ok(!stringify(v).includes(String(p.unsaved_port)));
      assert.ok(
        configJSON.routing.rules.some(
          (x) =>
            x.inboundTag?.includes(p.edited_tag) &&
            x.outboundTag === i.refs.default_tag,
        ),
      );
      if (protocol === "vless")
        assert.equal(v.streamSettings.sockopt.dialerProxy, i.refs.dialer_tag);
    }
    assert.ok(stringify(compiled).includes(i.client_id));
    // Actual SQL ABORT in target SaveTx, baseline includes installed trigger.
    await templates();
    await chooseSource(i.vless.source_inbound_id);
    await page
      .getByLabel("Template name", { exact: true })
      .fill(i.vless.template_name);
    const retry = (
      await action("Create template from saved source", templatesPath)
    ).data;
    next = await stage("retry-template");
    unchanged(before, next, ["templates"]);
    before = next;
    await chooseTarget();
    await page
      .getByLabel("Template new tag", { exact: true })
      .fill(i.template_prefix + "-retry");
    await page
      .getByLabel("Template new port", { exact: true })
      .fill(String(i.vless.unsaved_port));
    await page
      .getByLabel("Template target default", { exact: true })
      .selectOption({ label: i.refs.default_id + " · " + i.refs.default_tag });
    await page
      .getByLabel("Template target dialer", { exact: true })
      .selectOption(i.refs.dialer_id);
    await command(go, [...prepareArgs, "-mode", "fail-on"]);
    before = await stage("trigger-baseline");
    const failed = await action(
      "Instantiate and save inbound",
      templatesPath + "/" + retry.id + "/instantiate",
      "POST",
      500,
    );
    assert.equal(failed.error.code, "INTERNAL_ERROR");
    assert.equal(
      await page.getByLabel("Template new tag", { exact: true }).inputValue(),
      i.template_prefix + "-retry",
    );
    assert.equal(
      await page.getByLabel("Template new port", { exact: true }).inputValue(),
      String(i.vless.unsaved_port),
    );
    assert.ok(
      (await page.locator('[role="alert"]').allTextContents())
        .join(" ")
        .includes(failed.request_id),
    );
    next = await stage("sql-failed");
    unchanged(before, next);
    await command(go, [...prepareArgs, "-mode", "fail-off"]);
    before = await stage("trigger-removed");
    const retried = (
      await action(
        "Instantiate and save inbound",
        templatesPath + "/" + retry.id + "/instantiate",
      )
    ).data;
    assert.equal(retried.inbound_id, "inbound-8");
    const retryConfig = {
      ...oracle.source.inbounds[0],
      id: "inbound-8",
      tag: i.template_prefix + "-retry",
      port: i.vless.unsaved_port,
      default_outbound_id: i.refs.default_id,
      sockopt: {
        ...oracle.source.inbounds[0].sockopt,
        dialerProxy: i.refs.dialer_tag,
      },
    };
    let want = {
      ...document(before, i.target_id),
      inbounds: [...document(before, i.target_id).inbounds, retryConfig],
    };
    next = await stage("explicit-retry-saved");
    savedChange(before, next, i.target_id, want);
    before = next;
    const conflict = {
      type: "inbound",
      target_node_id: i.target_id,
      tag: i.vless.edited_tag,
      port: i.hysteria2.unsaved_port,
      default_outbound_id: i.refs.default_id,
      dialer_proxy_outbound_id: i.refs.dialer_id,
    };
    await api(
      templatesPath + "/" + retry.id + "/instantiate",
      "POST",
      conflict,
      409,
    );
    next = await stage("conflict-readonly");
    unchanged(before, next);
    before = next;
    const endpoint = templatesPath + "/" + retry.id + "/instantiate";
    const valid = {
      type: "inbound",
      target_node_id: i.target_id,
      tag: i.template_prefix + "-unused",
      port: i.hysteria2.unsaved_port,
      default_outbound_id: i.refs.default_id,
      dialer_proxy_outbound_id: i.refs.dialer_id,
    };
    for (const [label, body, status, code] of [
      ["port-conflict", { ...valid, port: i.existing_port }, 409, "CONFLICT"],
      [
        "missing-target",
        { ...valid, target_node_id: i.target_id + "-absent" },
        404,
        "NOT_FOUND",
      ],
      [
        "missing-default",
        { ...valid, default_outbound_id: i.refs.default_id + "-absent" },
        400,
        "INVALID_ARGUMENT",
      ],
      [
        "missing-dialer",
        { ...valid, dialer_proxy_outbound_id: i.refs.dialer_id + "-absent" },
        404,
        "NOT_FOUND",
      ],
      [
        "mixed",
        { ...valid, dependency_outbound_id: 3 },
        400,
        "INVALID_ARGUMENT",
      ],
      [
        "null",
        { ...valid, default_outbound_id: null },
        400,
        "INVALID_ARGUMENT",
      ],
      ["range", { ...valid, port: 65536 }, 400, "INVALID_ARGUMENT"],
      ["typed", { ...valid, port: "1" }, 400, "API_BAD_JSON"],
    ]) {
      const result = await api(endpoint, "POST", body, status);
      assert.equal(result.error.code, code);
      next = await stage(label + "-readonly");
      unchanged(before, next);
      before = next;
    }
    await api(
      templatesPath,
      "POST",
      {
        type: "inbound",
        name: i.template_prefix + "-absent",
        source_node_id: i.source_id + "-absent",
        source_inbound_id: i.vless.source_inbound_id,
      },
      404,
    );
    next = await stage("missing-source-readonly");
    unchanged(before, next);
    before = next;
    await stop();
    next = await stage("final-shutdown");
    unchanged(before, next);
    assert.ok(
      !commands.some(
        (x) => x.path.endsWith("/push") || /ssh-test|bootstrap/.test(x.path),
      ),
    );
    await writeFile(
      resolve(run, "proof.json"),
      JSON.stringify(
        {
          input_sha256: createHash("sha256").update(literal).digest("hex"),
          binary_sha256: createHash("sha256")
            .update(await readFile(binary))
            .digest("hex"),
          outputs,
          all_crud: true,
          original_controls_save: true,
          explicit_clients_binding: true,
          new_process_browser_compile: true,
          sql_rollback: true,
          all15_tables: true,
          no_push: true,
        },
        null,
        2,
      ),
      { mode: 0o600 },
    );
    console.log(
      "normal Controller/SQLite/embedded SPA two P0 templates, original Save/Clients, reopen Compile and SQL rollback: PASS",
    );
  } finally {
    await writeFile(
      resolve(run, "http.json"),
      JSON.stringify({ records, commands, controls }, null, 2),
      { mode: 0o600 },
    );
    if (page)
      await page
        .screenshot({ path: resolve(run, "last-page.png"), fullPage: true })
        .catch(() => {});
    await stop();
  }
}
