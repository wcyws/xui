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
  await page.getByLabel('选择节点', { exact: true }).selectOption(input.node_id);
  const panel = page.locator('section.panel').filter({ has: page.getByRole('heading', { name: '重装节点系统', exact: true }) });
  await panel.getByText(input.node_id, { exact: false }).first().waitFor();
  return panel;
};
const readTask = async (panel, id) => {
  const expected = oracle.tasks[id];
  assert.ok(expected, 'seal the real original Task before this browser run');
  await panel.getByLabel('原任务 ID', { exact: true }).fill(id);
  const body = await action('GET', '/api/v1/tasks/' + encodeURIComponent(id), () => panel.getByRole('button', { name: '只读刷新原 DD 任务', exact: true }).click());
  const task = body.data;
  assert.deepEqual(Object.keys(task).sort(), ['id', 'kind', 'node_id', 'payload', 'status', 'phase', 'progress', 'created_at', 'updated_at'].sort());
  assert.deepEqual(task, expected, 'new browser must read the same original nine-field Task');
  await panel.getByRole('link', { name: id, exact: true }).waitFor();
  const text = await panel.innerText(), result = expected.payload;
  const { os_version, target_disk, bootstrap } = result.options;
  const target = `目标 Debian ${os_version} · ${target_disk} · ${bootstrap.node_release} · Xray ${bootstrap.core.version}`;
  const phase = `${id} · ${expected.status} · ${result.phase} · ${result.outcome} · ${expected.progress}%`;
  const association = `原根任务 ${result.root_task_id} · 本次安装 ${result.installation_id}`;
  for (const value of [target, phase, association, result.missing_interval]) assert.ok(text.includes(value), value);
  if (result.final_package) {
    assert.ok(text.includes(`最终包 SHA256：${result.final_package.sha256}`));
  }
  if (result.final_system) {
    const final = result.final_system;
    assert.ok(text.includes(`最终系统：Debian ${final.os_version} · ${final.architecture} · 启动 ${final.boot_id} · 安装 ${final.installation_id}`));
  } else {
    assert.ok(text.includes('尚未证明本次最终系统'));
  }
  for (const [name, step] of Object.entries(result.attempts)) {
    assert.ok(text.includes(`${name} · ${step.id} · 已尝试 ${step.attempted} · 已完成 ${step.completed} · ${step.outcome || '未执行'}`));
  }
  await save(`browser-${mode}-task-${id}.json`, task);
  await capture('read-' + id);
  return task;
};
const fillDD = async panel => {
  assert.deepEqual(input.dd, oracle.dd);
  await panel.getByLabel('目标 Debian', { exact: true }).selectOption(input.dd.os_version);
  await panel.getByLabel('整目标盘', { exact: true }).fill(input.dd.target_disk);
  await panel.getByLabel('Xray 版本', { exact: true }).selectOption(input.dd.bootstrap.core.version);
  const release = panel.getByLabel('精确节点发行 tag', { exact: true });
  if (input.dd.bootstrap.core.version === '26.11.9') {
    assert.equal(await release.isEditable(), false);
    assert.equal(await release.inputValue(), oracle.dd.bootstrap.node_release);
  } else {
    await release.fill(input.dd.bootstrap.node_release);
  }
  await panel.getByLabel('本机内核 API 地址', { exact: true }).fill(input.dd.bootstrap.core.api_address);
};
const inspectStartReview = async dialog => {
  const { os_version, target_disk, bootstrap } = oracle.dd;
  const text = await dialog.innerText();
  for (const value of [oracle.node_id, `Debian ${os_version}`, `整盘 ${target_disk}`, bootstrap.node_release, `Xray ${bootstrap.core.version}`, bootstrap.core.api_address, '旧 SSH key', '中心身份、绑定、B 和账本保持']) assert.ok(text.includes(value), value);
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
      await inspectStartReview(dialog);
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
      endpoint = '/api/v1/tasks/' + encodeURIComponent(task.id) + '/dd/resume';
    } else {
      await fillDD(panel);
      await panel.getByRole('button', { name: '核对重装影响', exact: true }).click();
      endpoint = '/api/v1/nodes/' + encodeURIComponent(input.node_id) + '/dd';
    }
    const dialog = panel.getByRole('dialog', { name: '确认 DD 重装', exact: true });
    if (!input.confirm?.resume_task_id) await inspectStartReview(dialog);
    await capture('actual-confirm-review');
    const accepted = await action('POST', endpoint, () => dialog.getByRole('button', { name: '确认 DD', exact: true }).click(), 202);
    assert.equal(accepted.data.kind, 'node.dd'); assert.equal(accepted.data.node_id, input.node_id);
    assert.equal(accepted.data.status, 'queued');
    await save('browser-confirm-admission.json', accepted);
    assert.equal(executionPosts().length, 1, 'one real normal confirmation, never resend an unknown request');
    assert.deepEqual(executionPosts()[0].body, input.confirm?.resume_task_id ? { confirm: true } : input.dd);
    if (!input.confirm?.resume_task_id) {
      assert.deepEqual(accepted.data.payload.options, oracle.dd);
      assert.equal(accepted.data.payload.root_task_id, accepted.data.id);
    }
    await panel.getByRole('link', { name: accepted.data.id, exact: true }).waitFor();
    await capture('one-real-POST202');
  } else {
    await page.goto(base + '/nodes');
    const onboarding = page.getByRole('region', { name: '节点接入', exact: true });
    await onboarding.getByLabel('选择管理节点', { exact: true }).selectOption(input.node_id);
    const management = onboarding.getByRole('region', { name: '已保存节点管理', exact: true });
    const nodePath = '/api/v1/nodes/' + encodeURIComponent(input.node_id);
    const testPath = nodePath + '/test-ssh';
    const confirmPath = nodePath + '/ssh-host-key/confirm';
    const testButton = management.getByRole('button', { name: '测试 SSH 连接', exact: true });
    const test = () => action('POST', testPath, () => testButton.click(), 409);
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
    const fresh = await action('POST', testPath, () => testButton.click());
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
