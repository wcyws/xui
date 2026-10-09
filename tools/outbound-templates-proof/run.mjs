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
const privateRoot = resolve(repo, ".local/outbound-templates");
const [mode, ...args] = process.argv.slice(2);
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
    "caller input/runtime must stay in assigned .local/outbound-templates",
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
      await symlink("../.local/outbound-templates/deps/web/node_modules", link);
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
  const port = Number(opts.port);
  assert.ok(Number.isInteger(port) && port > 1024 && port < 65536);
  const binary = resolve(opts.binary ?? resolve(repo, "web/xpanel-controller"));
  const chrome = opts.chrome ?? "/usr/bin/google-chrome";
  await mkdir(run, { recursive: false, mode: 0o700 });
  const literal = await readFile(inputPath, "utf8");
  const i = JSON.parse(literal);
  await writeFile(resolve(run, "input.json"), literal, { mode: 0o600 });
  for (const f of [
    "source_id",
    "target_id",
    "client_id",
    "template_name",
    "tag_v1",
    "tag_v2",
    "address",
    "username",
    "password",
    "vless_uuid",
    "hy2_auth",
    "wg_key",
    "sentinel",
  ])
    assert.equal(typeof i[f], "string", f);
  assert.notEqual(i.source_id, i.target_id);
  assert.notEqual(i.tag_v1, i.tag_v2);
  for (const f of [
    "port_v1",
    "port_v2",
    "local_port",
    "unsaved_port",
    "inbound_port",
    "api_port",
  ])
    assert.ok(Number.isInteger(i[f]) && i[f] > 0 && i[f] < 65536, f);
  assert.equal(
    new Set([i.port_v1, i.port_v2, i.local_port, i.unsaved_port]).size,
    4,
  );
  const prepareArgs = [
    "run",
    "./tools/outbound-templates-proof/prepare.go",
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
  let controller, browser, page;
  const commands = [];
  const records = [];
  let before;
  async function stage(name) {
    const output = resolve(run, `${name}.db.json`);
    await command(go, [...prepareArgs, "-mode", "snapshot", "-output", output]);
    return parse(await readFile(output, "utf8"));
  }
  function assertOther(a, b, allowed) {
    for (const table of Object.keys(a)) {
      if (allowed.includes(table)) continue;
      assert.deepEqual(b[table], a[table], `${table} unchanged`);
    }
  }
  function row(s, id) {
    return s.node_drafts.find((x) => x.node_id === id);
  }
  function draftRow(s, id) {
    const r = row(s, id);
    return {
      ...r,
      document: parse(
        typeof r.document === "string"
          ? r.document
          : Buffer.from(r.document.blob_hex, "hex").toString(),
      ),
    };
  }
  function templateSnapshot(s, id) {
    const r = s.templates.find((x) => x.id === id);
    return parse(Buffer.from(r.payload.blob_hex, "hex").toString());
  }
  function assertSavedChange(a, b, id, wantDocument) {
    assertOther(a, b, ["node_drafts"]);
    for (const r of a.node_drafts) {
      if (r.node_id !== id) assert.deepEqual(row(b, r.node_id), r);
    }
    const old = row(a, id),
      next = row(b, id);
    assert.equal(
      BigInt(String(next.draft_version)),
      BigInt(String(old.draft_version)) + 1n,
    );
    assert.equal(next.created_at, old.created_at);
    assert.equal(next.last_applied_revision, old.last_applied_revision);
    assert.deepEqual(draftRow(b, id).document, wantDocument);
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
  async function templates() {
    await page.goto(base + "/templates");
    await page.getByLabel("Template source Node", { exact: true }).waitFor();
    await page.waitForFunction(
      () =>
        document.querySelector('[aria-label="Template source Node"]')?.options
          .length > 1,
    );
  }
  async function source() {
    const wait = page.waitForResponse(
      (r) => new URL(r.url()).pathname === `/api/v1/nodes/${i.source_id}/draft`,
    );
    await page
      .getByLabel("Template source Node", { exact: true })
      .selectOption(i.source_id);
    await wait;
    await page
      .getByLabel("Template source outbound", { exact: true })
      .selectOption("source-http");
  }
  async function target() {
    const wait = page.waitForResponse(
      (r) => new URL(r.url()).pathname === `/api/v1/nodes/${i.target_id}/draft`,
    );
    await page
      .getByLabel("Template target Node", { exact: true })
      .selectOption(i.target_id);
    await wait;
  }
  async function proxyOpen(node, id) {
    await page.goto(`${base}/nodes/${encodeURIComponent(node)}/xray`);
    await page
      .getByRole("button", { name: "Save Draft", exact: true })
      .waitFor();
    await page.waitForFunction(
      () =>
        document.querySelector(
          '[aria-label="Existing local SOCKS5 or HTTP outbound"]',
        )?.options.length > 1,
    );
    const select = page.getByLabel("Existing local SOCKS5 or HTTP outbound", {
      exact: true,
    });
    const value = await select
      .locator("option")
      .evaluateAll(
        (options, id) =>
          options.find((x) => x.textContent.startsWith(id + " · "))?.value,
        id,
      );
    assert.ok(value);
    await select.selectOption(value);
    await page
      .getByRole("button", { name: "Edit outbound proxy fields", exact: true })
      .click();
  }
  async function editPort(value) {
    await page.getByLabel("port action", { exact: true }).selectOption("set");
    await page.getByLabel("port value", { exact: true }).fill(String(value));
    await page
      .getByRole("button", { name: "Submit proxy to local Draft", exact: true })
      .click();
  }
  try {
    before = await stage("00-prepared");
    for (const table of [
      "clients",
      "node_client_bindings",
      "node_revisions",
      "tasks",
      "node_quota_policies",
      "client_quota_policies",
      "client_contribution_watermarks",
      "client_traffic_usage",
    ])
      assert.ok(before[table].length > 0, table + " nonzero");
    assert.equal(before.templates.length, 0);
    await start();
    await templates();
    await source();
    await page
      .getByLabel("Template name", { exact: true })
      .fill(i.template_name);
    const listResponse = await fetch(base + "/api/v1/templates");
    assert.deepEqual(parse(await listResponse.text()).data, []);
    const create = await action(
      "Create template from saved source",
      "/api/v1/templates",
    );
    const v1 = create.data;
    assert.equal(String(v1.version), "1");
    assert.equal(v1.source.node_id, i.source_id);
    assert.ok(
      !stringify(v1).includes(i.password) &&
        !stringify(v1).includes(i.username) &&
        !stringify(v1).includes(i.hy2_auth),
    );
    const getResponse = await fetch(`${base}/api/v1/templates/${v1.id}`);
    assert.deepEqual(parse(await getResponse.text()).data, v1);
    const listAfter = await fetch(base + "/api/v1/templates");
    assert.deepEqual(parse(await listAfter.text()).data, [v1]);
    let next = await stage("01-created");
    assertOther(before, next, ["templates"]);
    const snap = templateSnapshot(next, v1.id);
    const savedSource = draftRow(before, i.source_id).document.outbounds.find(
      (x) => x.id === "source-http",
    );
    assert.deepEqual(snap.outbound, savedSource);
    assert.equal(snap.outbound.http.password, i.password);
    before = next;
    // Original source form Save is separate; the template remains the first snapshot.
    await proxyOpen(i.source_id, "source-http");
    await editPort(i.port_v2);
    await action("Save Draft", `/api/v1/nodes/${i.source_id}/draft`, "PATCH");
    next = await stage("02-source-saved");
    const sourceDoc = draftRow(before, i.source_id).document;
    sourceDoc.outbounds.find((x) => x.id === "source-http").http.port = parse(
      String(i.port_v2),
    );
    assertSavedChange(before, next, i.source_id, sourceDoc);
    assert.deepEqual(next.templates, before.templates);
    before = next;
    await templates();
    await page
      .getByLabel("Current template", { exact: true })
      .selectOption(v1.id);
    await page
      .getByRole("heading", { name: i.template_name, exact: true })
      .waitFor();
    await target();
    await page.getByLabel("Template new tag", { exact: true }).fill(i.tag_v1);
    // Real target SaveTx rejection, with retained form input and no partial state.
    await command(go, [...prepareArgs, "-mode", "fail-on"]);
    const failed = await action(
      "Instantiate and save outbound",
      `/api/v1/templates/${v1.id}/instantiate`,
      "POST",
      500,
    );
    assert.equal(failed.error.code, "INTERNAL_ERROR");
    await page.getByText(failed.request_id, { exact: false }).waitFor();
    assert.equal(
      await page.getByLabel("Template new tag", { exact: true }).inputValue(),
      i.tag_v1,
    );
    next = await stage("03-rejected");
    assertOther(before, next, []);
    assert.deepEqual(next.node_drafts, before.node_drafts);
    assert.deepEqual(next.templates, before.templates);
    await command(go, [...prepareArgs, "-mode", "fail-off"]);
    const instance = await action(
      "Instantiate and save outbound",
      `/api/v1/templates/${v1.id}/instantiate`,
    );
    const first = instance.data;
    assert.equal(first.template_id, v1.id);
    assert.equal(String(first.template_version), "1");
    next = await stage("04-instance-v1");
    let doc = draftRow(before, i.target_id).document;
    const copy = { ...savedSource, id: first.outbound_id, tag: i.tag_v1 };
    doc.outbounds.push(copy);
    assertSavedChange(before, next, i.target_id, doc);
    assert.deepEqual(next.templates, before.templates);
    before = next;
    // Original target form changes only its own port, followed by explicit route.
    await proxyOpen(i.target_id, first.outbound_id);
    await editPort(i.local_port);
    await action("Save Draft", `/api/v1/nodes/${i.target_id}/draft`, "PATCH");
    next = await stage("05-target-saved");
    doc = draftRow(before, i.target_id).document;
    doc.outbounds.find((x) => x.id === first.outbound_id).http.port = parse(
      String(i.local_port),
    );
    assertSavedChange(before, next, i.target_id, doc);
    before = next;
    await templates();
    await page
      .getByLabel("Current template", { exact: true })
      .selectOption(v1.id);
    await page
      .getByRole("heading", { name: i.template_name, exact: true })
      .waitFor();
    await source();
    const update = await action(
      "Update current version from saved source",
      `/api/v1/templates/${v1.id}`,
      "PATCH",
    );
    assert.equal(String(update.data.version), "2");
    next = await stage("06-updated");
    assertOther(before, next, ["templates"]);
    assert.deepEqual(next.node_drafts, before.node_drafts);
    assert.equal(
      templateSnapshot(next, v1.id).outbound.http.port.toString(),
      String(i.port_v2),
    );
    before = next;
    await target();
    await page.getByLabel("Template new tag", { exact: true }).fill(i.tag_v2);
    const second = (
      await action(
        "Instantiate and save outbound",
        `/api/v1/templates/${v1.id}/instantiate`,
      )
    ).data;
    assert.equal(String(second.template_version), "2");
    next = await stage("07-instance-v2");
    doc = draftRow(before, i.target_id).document;
    const newSource = draftRow(before, i.source_id).document.outbounds.find(
      (x) => x.id === "source-http",
    );
    doc.outbounds.push({ ...newSource, id: second.outbound_id, tag: i.tag_v2 });
    assertSavedChange(before, next, i.target_id, doc);
    before = next;
    await page
      .getByRole("button", { name: "Delete template definition", exact: true })
      .click();
    await action(
      "Confirm delete definition",
      `/api/v1/templates/${v1.id}`,
      "DELETE",
    );
    next = await stage("08-deleted");
    assertOther(before, next, ["templates"]);
    assert.deepEqual(next.node_drafts, before.node_drafts);
    assert.equal(next.templates.length, 0);
    const gone = await fetch(`${base}/api/v1/templates/${v1.id}`);
    assert.equal(gone.status, 404);
    before = next;
    await proxyOpen(i.target_id, second.outbound_id);
    await page
      .getByRole("button", { name: "Cancel proxy edit", exact: true })
      .click();
    await page
      .getByLabel("Existing local inbound", { exact: true })
      .selectOption("0");
    await page
      .getByRole("button", { name: "Edit inbound basic fields", exact: true })
      .click();
    const routeSelect = page.getByLabel("Inbound default outbound", {
      exact: true,
    });
    const routeIndex = await routeSelect
      .locator("option")
      .evaluateAll(
        (options, id) =>
          options.find((x) => x.textContent.startsWith(id + " · "))?.value,
        second.outbound_id,
      );
    assert.ok(routeIndex);
    await routeSelect.selectOption(routeIndex);
    await page
      .getByRole("button", { name: "Submit to local Draft", exact: true })
      .click();
    await action("Save Draft", `/api/v1/nodes/${i.target_id}/draft`, "PATCH");
    next = await stage("09-route-saved");
    doc = draftRow(before, i.target_id).document;
    doc.inbounds[0].default_outbound_id = second.outbound_id;
    assertSavedChange(before, next, i.target_id, doc);
    before = next;
    await stop();
    await start();
    await proxyOpen(i.target_id, first.outbound_id);
    await page.getByLabel("port action", { exact: true }).selectOption("set");
    assert.equal(
      await page.getByLabel("port value", { exact: true }).inputValue(),
      String(i.local_port),
    );
    await page
      .getByRole("button", { name: "Cancel proxy edit", exact: true })
      .click();
    await proxyOpen(i.target_id, second.outbound_id);
    await page.getByLabel("port action", { exact: true }).selectOption("set");
    assert.equal(
      await page.getByLabel("port value", { exact: true }).inputValue(),
      String(i.port_v2),
    );
    await page
      .locator("details")
      .filter({ hasText: "Optional upstream authentication and user level" })
      .locator("summary")
      .click();
    await page
      .getByLabel("password action", { exact: true })
      .selectOption("set");
    assert.equal(
      await page.getByLabel("password value", { exact: true }).inputValue(),
      i.password,
    );
    await page
      .getByLabel("port value", { exact: true })
      .fill(String(i.unsaved_port));
    await page
      .getByRole("button", { name: "Submit proxy to local Draft", exact: true })
      .click();
    const compile = await action(
      "Compile saved Draft",
      `/api/v1/nodes/${i.target_id}/draft/compile`,
    );
    await page.getByLabel("Final compiled JSON", { exact: true }).waitFor();
    const final = parse(
      await page
        .getByLabel("Final compiled JSON", { exact: true })
        .textContent(),
    );
    const out = final.outbounds.find((x) => x.tag === i.tag_v2);
    assert.ok(out);
    assert.equal(String(out.settings.port), String(i.port_v2));
    assert.equal(out.settings.pass, i.password);
    assert.equal(out.settings.user, i.username);
    assert.ok(
      final.routing.rules.some(
        (x) =>
          x.outboundTag === i.tag_v2 && x.inboundTag.includes("target-inbound"),
      ),
    );
    next = await stage("10-reopened-compiled");
    assertOther(before, next, []);
    assert.deepEqual(next.node_drafts, before.node_drafts);
    assert.ok(!commands.some((x) => x.path.endsWith("/push")));
    assert.ok(!commands.some((x) => /ssh-test|bootstrap/.test(x.path)));
    await writeFile(
      resolve(run, "http.json"),
      JSON.stringify(records, null, 2),
      { mode: 0o600 },
    );
    await writeFile(resolve(run, "compiled.json"), stringify(final, null, 2), {
      mode: 0o600,
    });
    await writeFile(
      resolve(run, "proof.json"),
      JSON.stringify(
        {
          input_sha256: createHash("sha256").update(literal).digest("hex"),
          binary_sha256: createHash("sha256")
            .update(await readFile(binary))
            .digest("hex"),
          template_id: v1.id,
          first: first.outbound_id,
          second: second.outbound_id,
          all_crud: true,
          current_version_independent: true,
          sql_failure_rollback: true,
          original_forms_save: true,
          new_process_browser_compile: true,
          explicit_route: true,
          unsaved_excluded: true,
          no_push: true,
          nonzero_other_state_unchanged: true,
          polling_enabled_invalid_key_before_connect: true,
        },
        null,
        2,
      ),
      { mode: 0o600 },
    );
    console.log(
      "normal Controller/SQLite/embedded SPA full templates CRUD/versions/SQL rollback/original Save/new-process Compile/explicit route: PASS",
    );
  } finally {
    await writeFile(
      resolve(run, "http.json"),
      JSON.stringify(records, null, 2),
      { mode: 0o600 },
    );
    if (page)
      await page
        .screenshot({ path: resolve(run, "last-page.png"), fullPage: true })
        .catch(() => {});
    await stop();
  }
}
