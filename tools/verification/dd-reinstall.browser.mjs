/** DD's actual embedded SPA. Directly adapted from node-recovery.browser.mjs
 * and controller-recovery.browser.mjs; no route mocks or API stand-in clicks.
 * The caller owns Controller/Source and the field grant. Inputs stay read-only.
 */
import assert from 'node:assert/strict';
import fs from 'node:fs/promises';
import path from 'node:path';
import { createHash } from 'node:crypto';
import { pathToFileURL } from 'node:url';

const options = Object.fromEntries(process.argv.slice(2).reduce((pairs, value, index, all) => index % 2 === 0 ? [...pairs, [value.replace(/^--/, ''), all[index + 1]]] : pairs, []));
const inputBytes = await fs.readFile(options.input);
const oracleBytes = await fs.readFile(options.oracle);
const input = JSON.parse(inputBytes), oracle = JSON.parse(oracleBytes);
const { out, base, mode } = options;
assert.equal(input.scenario, oracle.scenario);
assert.equal(input.node_id, oracle.node_id);
assert.ok(['readback', 'cancel', 'readback-cancel', 'confirm', 'changed-key'].includes(mode));
if (mode === 'confirm') assert.equal(oracle.confirm_scene_ready, true, 'confirm needs a separately granted real new-DD or legal latest-failed resume scene');
if (mode === 'changed-key') assert.ok(oracle.trust?.expected_cas, 'changed-key needs a real unconfirmed candidate and its sealed four-field CAS');
const digest = value => createHash('sha256').update(value).digest('hex');
const save = (name, value) => fs.writeFile(path.join(out, name), JSON.stringify(value, null, 2) + '\n', { mode: 0o600 });
const { chromium } = await import(pathToFileURL(options.module));
const browser = await chromium.launch({ executablePath: options.chrome, headless: true, args: ['--no-sandbox', '--disable-dev-shm-usage'] });
const context = await browser.newContext({ viewport: { width: 1440, height: 1100 }, acceptDownloads: true });
const page = await context.newPage();
page.setDefaultTimeout(20000);
const requests = [], responses = [], assets = [], pending = [], errors = [];
let browserPID, passed = false;
const mutating = () => requests.filter(r => !['GET', 'HEAD', 'OPTIONS'].includes(r.method));
const executionPosts = () => requests.filter(r => r.method === 'POST' && /\/(dd|dd\/resume|bootstrap|restore)(\/|$)/.test(r.path));
page.on('pageerror', error => errors.push(String(error)));
page.on('request', request => {
  if (!request.url().includes('/api/v1/')) return;
  const row = { at: new Date().toISOString(), method: request.method(), path: new URL(request.url()).pathname };
  const body = request.postData();
  if (body) row.body = JSON.parse(body);
  requests.push(row);
});
page.on('response', response => {
  const pathname = new URL(response.url()).pathname;
  if (pathname.startsWith('/api/v1/')) {
    pending.push((async () => {
      let body;
      try { if (response.headers()['content-type']?.includes('json')) body = await response.json(); } catch { /* lost responses stay unknown */ }
      responses.push({ at: new Date().toISOString(), method: response.request().method(), path: pathname, status: response.status(), body });
    })());
  } else if (response.url().startsWith(base)) {
    pending.push((async () => {
      let sha256;
      try { sha256 = digest(await response.body()); } catch { /* preserve missing bytes */ }
      assets.push({ path: pathname, status: response.status(), sha256 });
    })());
  }
});
const capture = async label => {
  await fs.writeFile(path.join(out, `browser-${mode}-${label}.txt`), await page.locator('main').innerText(), { mode: 0o600 });
  await page.screenshot({ path: path.join(out, `browser-${mode}-${label}.png`), fullPage: true });
};
const action = async (method, pathname, click, status = 200) => {
  const response = page.waitForResponse(r => r.request().method() === method && new URL(r.url()).pathname === pathname, { timeout: 300000 });
  await click();
  const r = await response;
  assert.equal(r.status(), status);
  const body = await r.json();
  assert.equal(body.ok, status < 400, JSON.stringify(body));
  return body;
};
const openSystem = async () => {
  await page.goto(base + '/system');
  await page.getByLabel('Select a node', { exact: true }).selectOption(input.node_id);
  const panel = page.locator('section.panel').filter({ has: page.getByRole('heading', { name: '重装 Node 系统', exact: true }) });
  await panel.getByText(input.node_id, { exact: false }).first().waitFor();
  return panel;
};
const readTask = async (panel, id) => {
  const expected = oracle.tasks[id];
  assert.ok(expected, 'seal the real original Task before this browser run');
  await panel.getByLabel('原 Task ID', { exact: true }).fill(id);
  const body = await action('GET', '/api/v1/tasks/' + id, () => panel.getByRole('button', { name: '只读刷新原 DD Task', exact: true }).click());
  const task = body.data;
  assert.deepEqual(Object.keys(task).sort(), ['id', 'kind', 'node_id', 'payload', 'status', 'phase', 'progress', 'created_at', 'updated_at'].sort());
  assert.deepEqual(task, expected, 'new browser must read the same original nine-field Task');
  await panel.getByRole('link', { name: id, exact: true }).waitFor();
  const text = await panel.innerText(), result = task.payload;
  for (const value of [id, result.root_task_id, result.installation_id, result.missing_interval]) assert.ok(text.includes(value));
  for (const [name, step] of Object.entries(result.attempts)) {
    assert.ok(text.includes(`${name} · ${step.id} · attempted ${step.attempted} · completed ${step.completed}`));
  }
  await save(`browser-${mode}-task-${id}.json`, task);
  await capture('read-' + id);
  return task;
};
const fillDD = async panel => {
  assert.deepEqual(input.dd, oracle.dd);
  await panel.getByLabel('目标 Debian', { exact: true }).selectOption(input.dd.os_version);
  await panel.getByLabel('整目标盘', { exact: true }).fill(input.dd.target_disk);
  await panel.getByLabel('精确 Node 发行 tag', { exact: true }).fill(input.dd.bootstrap.node_release);
  await panel.getByLabel('Xray 版本', { exact: true }).selectOption(input.dd.bootstrap.core.version);
  await panel.getByLabel('本机 Core API 地址', { exact: true }).fill(input.dd.bootstrap.core.api_address);
};
try {
  // Real Chromium OS PID and its fresh profile, without any personal profile.
  const cdp = await browser.newBrowserCDPSession();
  const { processInfo } = await cdp.send('SystemInfo.getProcessInfo');
  browserPID = processInfo.find(p => p.type === 'browser').id;
  await cdp.detach();
  const argv = (await fs.readFile(`/proc/${browserPID}/cmdline`, 'utf8')).split('\0');
  const storage = await context.storageState();
  assert.deepEqual(storage, { cookies: [], origins: [] });
  await save(`browser-${mode}-binding.json`, { at: new Date().toISOString(), runner_pid: process.pid, Chromium_PID: browserPID, executable: argv[0], profile: argv.find(a => a.startsWith('--user-data-dir=')), browser_version: browser.version(), fresh_context: true, initial_storage: storage, base, mode, input_sha256: digest(inputBytes), oracle_sha256: digest(oracleBytes) });
  if (['readback', 'cancel', 'readback-cancel'].includes(mode)) {
    const panel = await openSystem();
    if (mode !== 'cancel') for (const id of input.task_ids) await readTask(panel, id);
    if (mode !== 'readback') {
      await fillDD(panel);
      await panel.getByRole('button', { name: '核对重装影响', exact: true }).click();
      const dialog = panel.getByRole('dialog', { name: '确认 DD 重装', exact: true });
      await dialog.waitFor();
      const text = await dialog.innerText();
      for (const value of [input.node_id, input.dd.target_disk, input.dd.bootstrap.node_release, '旧 SSH key', '中心身份、Binding、B 和账本保持']) assert.ok(text.includes(value));
      await capture('review-before-cancel');
      await dialog.getByRole('button', { name: '取消 DD', exact: true }).click();
      await dialog.waitFor({ state: 'hidden' });
      await capture('cancelled-zero-DD');
    }
    assert.deepEqual(mutating(), [], 'readback/cancel browser sends zero mutating requests');
  } else if (mode === 'confirm') {
    const panel = await openSystem();
    let endpoint;
    if (input.confirm?.resume_task_id) {
      const task = await readTask(panel, input.confirm.resume_task_id);
      assert.equal(task.status, 'failed');
      await panel.getByRole('button', { name: '核对继续原 DD', exact: true }).click();
      endpoint = '/api/v1/tasks/' + task.id + '/dd/resume';
    } else {
      await fillDD(panel);
      await panel.getByRole('button', { name: '核对重装影响', exact: true }).click();
      endpoint = '/api/v1/nodes/' + input.node_id + '/dd';
    }
    const dialog = panel.getByRole('dialog', { name: '确认 DD 重装', exact: true });
    await capture('actual-confirm-review');
    const accepted = await action('POST', endpoint, () => dialog.getByRole('button', { name: '确认 DD', exact: true }).click(), 202);
    assert.equal(accepted.data.kind, 'node.dd'); assert.equal(accepted.data.node_id, input.node_id);
    assert.equal(accepted.data.status, 'queued');
    await save('browser-confirm-admission.json', accepted);
    assert.equal(executionPosts().length, 1, 'one real normal confirmation, never resend an unknown request');
    assert.deepEqual(executionPosts()[0].body, input.confirm?.resume_task_id ? { confirm: true } : input.dd);
    await capture('one-real-POST202');
  } else {
    await page.goto(base + '/nodes');
    const onboarding = page.getByRole('region', { name: 'Node 添加与管理', exact: true });
    await onboarding.getByLabel('管理已有 Node', { exact: true }).selectOption(input.node_id);
    const management = onboarding.getByRole('region', { name: '已保存 Node 管理', exact: true });
    const testPath = '/api/v1/nodes/' + input.node_id + '/test-ssh';
    const confirmPath = '/api/v1/nodes/' + input.node_id + '/ssh-host-key/confirm';
    const test = () => action('POST', testPath, () => management.getByRole('button', { name: '测试 SSH（fresh）', exact: true }).click(), 409);
    const checkChallenge = async () => {
      const panel = management.getByRole('region', { name: 'SSH 信任确认', exact: true });
      await panel.waitFor();
      const text = await panel.innerText();
      for (const value of [oracle.trust.trusted_fingerprint, oracle.trust.expected_cas.endpoint, oracle.trust.expected_cas.algorithm, oracle.trust.expected_cas.fingerprint]) assert.ok(text.includes(value));
      return panel;
    };
    await test();
    let challenge = await checkChallenge();
    await capture('actual409-candidate');
    await challenge.getByRole('button', { name: '取消确认', exact: true }).click();
    await challenge.waitFor({ state: 'hidden' });
    assert.equal(requests.filter(r => r.path === confirmPath).length, 0);
    await capture('cancel-zero-CAS');
    await test(); challenge = await checkChallenge();
    await action('POST', confirmPath, () => challenge.getByRole('button', { name: '确认此主机密钥', exact: true }).click());
    const cas = requests.filter(r => r.method === 'POST' && r.path === confirmPath);
    assert.equal(cas.length, 1);
    assert.deepEqual(cas[0].body, oracle.trust.expected_cas);
    assert.deepEqual(Object.keys(cas[0].body).sort(), ['expected_version', 'endpoint', 'algorithm', 'fingerprint'].sort());
    await management.getByText('信任已保存，请再次测试 SSH', { exact: true }).waitFor();
    await capture('trust-saved-needs-fresh-test');
    const fresh = await action('POST', testPath, () => management.getByRole('button', { name: '测试 SSH（fresh）', exact: true }).click());
    assert.equal(fresh.data.auth, true); assert.equal(fresh.data.command, true);
    assert.deepEqual(executionPosts(), [], 'saving trust and fresh testing execute no DD/Bootstrap/Restore');
    assert.deepEqual(mutating().map(r => [r.method, r.path]), [
      ['POST', testPath], ['POST', testPath], ['POST', confirmPath], ['POST', testPath],
    ]);
    await capture('fresh-SSH-tested');
  }
  await Promise.all(pending);
  assert.deepEqual(errors, []);
  assert.equal(digest(await fs.readFile(options.input)), digest(inputBytes));
  assert.equal(digest(await fs.readFile(options.oracle)), digest(oracleBytes));
  passed = true;
} catch (error) {
  await save(`browser-${mode}-failure.json`, { error: String(error), stack: error.stack, requests, responses });
  await capture('failure');
  throw error;
} finally {
  await Promise.all(pending);
  await save(`browser-${mode}-requests.json`, requests);
  await save(`browser-${mode}-responses.json`, responses);
  await save(`browser-${mode}-assets.json`, assets);
  await browser.close();
  let process_exists = false;
  try { await fs.stat(`/proc/${browserPID}`); process_exists = true; } catch { /* the owned browser exited */ }
  await save(`browser-${mode}-result.json`, { passed, errors, mode, fresh_browser_context: true, Chromium_PID: browserPID, browser_process_exists_after_close: process_exists, mutating_requests: mutating(), execution_POSTs: executionPosts(), source_background_poll_is_separate: true, input_sha256: digest(inputBytes), oracle_sha256: digest(oracleBytes) });
}
