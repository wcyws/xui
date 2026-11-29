import assert from 'node:assert/strict';
import fs from 'node:fs/promises';
import path from 'node:path';
import { pathToFileURL } from 'node:url';

const [root, base, action, inputPath] = process.argv.slice(2);
assert.ok(root && base && ['preview', 'apply', 'restore'].includes(action) && inputPath,
  'Usage: route-browser.mjs NEW_EVIDENCE_DIR CONTROLLER_URL preview|apply|restore INPUT.json');
const { chromium } = await import(pathToFileURL(process.env.NETWORK_TUNING_PLAYWRIGHT).href);
const input = JSON.parse(await fs.readFile(inputPath, 'utf8'));
await fs.mkdir(root, { mode: 0o700 });
const save = (name, value) => fs.writeFile(path.join(root, `${name}.json`), JSON.stringify(value, null, 2) + '\n');
const browser = await chromium.launch({
  executablePath: process.env.NETWORK_TUNING_CHROMIUM,
  headless: true,
  args: ['--no-sandbox'],
});
const page = await browser.newPage();
const requests = [];
const previewPath = '/api/v1/system/route-tuning/preview';
page.on('request', request => {
  requests.push({ method: request.method(), url: request.url(), body: request.postData() });
});
const section = page.getByRole('region', { name: 'TCP 线路调优', exact: true });
const preview = section.getByRole('region', { name: 'TCP 线路预览结果', exact: true });

async function listTasks() {
  const response = await page.request.get(new URL('/api/v1/tasks?limit=20', base).href, { maxRedirects: 0 });
  return { status: response.status(), body: await response.json() };
}

async function configure(plan) {
  await section.locator('#route-topology').selectOption(plan.mode);
  await section.locator('#route-client-mbps').fill(String(plan.client_mbps));
  await section.locator('#route-window').selectOption(plan.client_window.kind);
  if (plan.client_window.kind === 'exact') {
    await section.locator('#route-window-bytes').fill(String(plan.client_window.bytes));
  }
  for (const [role, node] of Object.entries({ relay: plan.relay, server: plan.server })) {
    if (!node) continue;
    await section.locator(`#route-${role}-node`).selectOption(node.node_id);
    await section.locator(`#route-${role}-port`).fill(String(node.port_mbps));
    await section.locator(`#route-${role}-memory`).fill(String(node.memory_mib));
    await section.locator(`#route-${role}-congestion`).selectOption(node.congestion);
  }
  for (const [id, hop] of Object.entries({ first: plan.first_hop, second: plan.second_hop })) {
    if (!hop) continue;
    await section.locator(`#route-${id}-rtt`).fill(String(hop.rtt_ms));
    await section.locator(`#route-${id}-loss`).fill(String(hop.loss_percent));
  }
}

async function capturePreview(name) {
  const responsePromise = page.waitForResponse(response => response.request().method() === 'POST' &&
    new URL(response.url()).pathname === previewPath);
  await section.getByRole('button', { name: '预览线路九项参数', exact: true }).click();
  const response = await responsePromise;
  const wire = { status: response.status(), headers: response.headers(), body: await response.json() };
  await save(`${name}-response`, wire);
  if (wire.status !== 200) throw new Error(`Preview returned HTTP ${wire.status}`);
  await preview.waitFor();
  const display = await preview.evaluate(element => ({
    text: element.innerText,
    targets: Array.from(element.querySelectorAll('[data-route-node]'), node => ({
      id: node.dataset.routeNode,
      text: node.innerText,
      settings: node.querySelector('pre')?.textContent ?? null,
      directions: Array.from(node.querySelectorAll('p'), p => p.innerText).filter(text => text.includes('BDP 依据测量段')),
      apply_button: Array.from(node.querySelectorAll('button')).some(button => button.textContent === '核对并应用此节点'),
    })),
  }));
  await save(`${name}-display`, display);
  await fs.writeFile(path.join(root, `${name}-system.html`), await page.content());
  return { wire, display };
}

function assertPreview({ wire, display }) {
  assert.equal(wire.status, 200);
  assert.equal(wire.headers['cache-control'], 'no-store');
  assert.equal(wire.body.ok, true);
  const plan = wire.body.data;
  assert.ok(plan.preview_id);
  assert.equal(plan.mode, input.input.mode);
  assert.deepEqual(plan.client_window, input.input.client_window);
  const actual = Object.fromEntries(plan.targets.map(target => [target.node_id, target.settings]));
  assert.deepEqual(actual, input.expected.settings_by_node);
  if (input.expected.links) assert.deepEqual(plan.links, input.expected.links);
  if ('window_max_mbps' in input.expected) assert.equal(plan.window_max_mbps, input.expected.window_max_mbps);
  const settings = text => text === null ? null : Object.fromEntries(text.split('\n').map(line => line.split(' = ')));
  assert.deepEqual(Object.fromEntries(display.targets.map(target => [target.id, settings(target.settings)])), input.expected.settings_by_node);
  for (const target of display.targets) {
    assert.equal(target.apply_button, target.settings !== null);
    if (input.expected.endpoint_directions?.[target.id]) {
      assert.equal(target.directions.length, 2);
      for (let i = 0; i < 2; i++) assert.ok(target.directions[i].startsWith(input.expected.endpoint_directions[target.id][i]));
    }
  }
  for (const text of ['tcpfit', '单流', '执行条件', 'FQ', 'SSH']) assert.ok(display.text.includes(text), text);
}

const taskURL = id => `/api/v1/tasks/${encodeURIComponent(id)}`;
const routeURL = nodeId => `/api/v1/nodes/${encodeURIComponent(nodeId)}/system/route-tuning`;
const restoreURL = (nodeId, id) => `${routeURL(nodeId)}/${encodeURIComponent(id)}/restore`;
const writeRequests = () => requests.filter(request => request.method === 'POST' && new URL(request.url).pathname !== previewPath);

async function waitForWire(method, pathname, perform, evidenceName) {
  const expected = page.waitForResponse(response => response.request().method() === method &&
    new URL(response.url()).pathname === pathname);
  await perform();
  const response = await expected;
  const record = { status: response.status(), headers: response.headers(), body: await response.json() };
  await save(evidenceName, record);
  return record;
}

async function readWireTask(id) {
  const response = await page.request.get(new URL(taskURL(id), base).href, { maxRedirects: 0 });
  return { status: response.status(), body: await response.json() };
}

async function captureResult(wire) {
  const id = wire.body?.data?.id;
  if (wire.status !== 202 || typeof id !== 'string') throw new Error(`Submission returned HTTP ${wire.status}, Task ID ${id}`);
  const shown = section.getByRole('region', { name: '线路任务结果', exact: true });
  const link = shown.getByRole('link', { name: `查看线路任务 ${id}`, exact: true });
  await link.waitFor();
  await save('accepted-system-display', { text: await shown.innerText(), link: await link.getAttribute('href') });
  await link.click();
  const details = page.getByRole('region', { name: `任务事件 ${id}`, exact: true });
  await details.locator('.task-payload').waitFor();
  try {
    await details.getByText('任务已结束，订阅已关闭。', { exact: true }).waitFor({ timeout: input.task_timeout_ms ?? 90000 });
  } finally {
    const observations = await details.evaluate(element => ({
      text: element.innerText,
      payload: element.querySelector('.task-payload')?.textContent ?? null,
      logs: [...element.querySelectorAll('.task-logs li')].map(li => ({
        sequence: li.dataset.sequence,
        stream: li.querySelector('.task-log-meta span:nth-of-type(2)')?.textContent,
        source: li.querySelector('.task-log-meta span:nth-of-type(3)')?.textContent,
        message: li.querySelector('pre')?.textContent,
      })),
    }));
    await save('tasks-display', { id, ...observations });
    await fs.writeFile(path.join(root, 'tasks.html'), await page.content());
    await save('task-response', await readWireTask(id));
  }
  return id;
}

function assertAccepted(wire, nodeId, kind, originalId) {
  const t = wire.body.data;
  assert.equal(wire.headers['cache-control'], 'no-store');
  assert.equal(wire.body.ok, true);
  assert.ok(wire.body.request_id);
  assert.equal(Object.keys(t).length, 9);
  assert.equal(t.node_id, nodeId);
  assert.equal(t.kind, `node.network.route-tuning.${kind}`);
  assert.equal(t.status, 'queued');
  assert.equal(t.phase, '');
  assert.equal(t.progress, 0);
  assert.equal(t.payload.original_task_id, originalId);
  assert.equal(t.payload.outcome, 'queued');
}

function normalize(values) {
  return Object.fromEntries(Object.entries(values).map(([key, value]) => [key, value?.trim().split(/\s+/).join(' ') ?? null]));
}

async function assertOutcome(id, nodeId, expected) {
  const response = JSON.parse(await fs.readFile(path.join(root, 'task-response.json'), 'utf8'));
  const shown = JSON.parse(await fs.readFile(path.join(root, 'tasks-display.json'), 'utf8'));
  const row = response.body.data;
  assert.equal(response.status, 200);
  assert.equal(row.id, id);
  assert.equal(shown.id, id);
  assert.equal(row.node_id, nodeId);
  const result = row.payload;
  assert.deepEqual(JSON.parse(shown.payload), result);
  assert.equal(result.outcome, expected.outcome);
  if ('status' in expected) assert.equal(row.status, expected.status);
  const stage = result.stages.at(0);
  assert.ok(stage && shown.logs.some(log => log.source === 'node.network.tuning' && log.message.includes(stage.name)));
  if ('before_values' in expected) assert.deepEqual(result.before === null ? null : normalize(result.before.values),
    expected.before_values === null ? null : normalize(expected.before_values));
  if ('after_values' in expected) assert.deepEqual(result.after === null ? null : normalize(result.after.values),
    expected.after_values === null ? null : normalize(expected.after_values));
  if ('before_file' in expected) assert.deepEqual(result.persistence.before, expected.before_file);
  if ('after_file' in expected) assert.deepEqual(result.persistence.after, expected.after_file);
  assert.ok(requests.some(request => new URL(request.url).pathname === `${taskURL(id)}/events`));
}

async function runPreview() {
  const before = await listTasks();
  await save('tasks-before', before);
  await configure(input.input);
  const first = await capturePreview('first');
  await section.getByRole('button', { name: '取消线路预览', exact: true }).click();
  await preview.waitFor({ state: 'hidden' });
  const second = await capturePreview('second');
  const rtt = section.locator('#route-first-rtt');
  await rtt.fill(String(input.input.first_hop.rtt_ms + 1));
  await preview.waitFor({ state: 'hidden' });
  await rtt.fill(String(input.input.first_hop.rtt_ms));
  const after = await listTasks();
  await save('tasks-after', after);
  await save('final-display', { preview_visible: await preview.isVisible(), text: await section.innerText() });

  assertPreview(first);
  assertPreview(second);
  assert.equal(before.status, 200);
  assert.deepEqual(after.body.data, before.body.data);
  assert.equal(await preview.isVisible(), false);
  const posts = requests.filter(request => request.method === 'POST');
  assert.equal(posts.length, 2);
  for (const request of posts) {
    assert.equal(new URL(request.url).pathname, previewPath);
    assert.deepEqual(JSON.parse(request.body), input.input);
  }
  assert.ok(requests.every(request => new URL(request.url).origin === new URL(base).origin));
}

async function runApply() {
  const nodeId = input.target_node_id;
  assert.ok(nodeId && input.expected.settings_by_node[nodeId], 'Apply requires one explicit target_node_id with expected settings');
  await configure(input.input);
  const observed = await capturePreview('apply-preview');
  const target = preview.locator(`[data-route-node=${JSON.stringify(nodeId)}]`);
  const review = target.getByRole('button', { name: '核对并应用此节点', exact: true });
  const dialog = preview.getByRole('dialog', { name: '确认应用线路参数' });
  await review.click();
  await save('cancelled-confirmation', { text: await dialog.innerText() });
  await dialog.getByRole('button', { name: '取消', exact: true }).click();
  await dialog.waitFor({ state: 'hidden' });
  assert.equal(writeRequests().length, 0);
  await review.click();
  await save('apply-confirmation', { text: await dialog.innerText() });
  const wire = await waitForWire('POST', routeURL(nodeId),
    () => dialog.getByRole('button', { name: '确认应用此节点', exact: true }).click(), 'apply-response');
  const id = await captureResult(wire);
  assertPreview(observed);
  assertAccepted(wire, nodeId, 'apply');
  assert.deepEqual(wire.body.data.payload.settings, input.expected.settings_by_node[nodeId]);
  assert.equal(writeRequests().length, 1);
  assert.deepEqual(JSON.parse(writeRequests()[0].body), { input: input.input, preview_id: observed.wire.body.data.preview_id });
  await assertOutcome(id, nodeId, input.expected);
}

async function runRestore() {
  const { target_node_id: nodeId, original_task_id: originalId, expected } = input;
  assert.ok(nodeId && originalId, 'Restore requires target_node_id and original_task_id');
  const prior = await readWireTask(originalId);
  await save('original-before', prior);
  await section.locator('#route-restore-node').selectOption(nodeId);
  await section.locator('#route-original-task').fill(originalId);
  const endpoint = restoreURL(nodeId, originalId);
  const read = () => waitForWire('GET', endpoint,
    () => section.getByRole('button', { name: '核对原值与文件', exact: true }).click(), 'restore-preview-response');
  const dialog = section.getByRole('dialog', { name: '确认恢复线路参数' });
  const first = await read();
  if (first.status !== 200) throw new Error(`Restore preview returned HTTP ${first.status}`);
  await dialog.waitFor();
  await save('cancelled-confirmation', { text: await dialog.innerText() });
  await dialog.getByRole('button', { name: '取消', exact: true }).click();
  await dialog.waitFor({ state: 'hidden' });
  assert.equal(writeRequests().length, 0);
  const previewed = await read();
  const restoredSettings = await dialog.locator('pre').first().textContent();
  const fileBase64 = previewed.body.data?.original_file?.state === 'owned' ? await dialog.locator('pre').nth(2).textContent() : null;
  const reviewText = await dialog.innerText();
  await save('restore-confirmation', { text: reviewText, settings: restoredSettings, file_base64: fileBase64 });
  await fs.writeFile(path.join(root, 'restore-system.html'), await page.content());
  const wire = await waitForWire('POST', endpoint,
    () => dialog.getByRole('button', { name: '确认恢复此节点', exact: true }).click(), 'restore-response');
  const id = await captureResult(wire);
  const originalAfter = await readWireTask(originalId);
  await save('original-after', originalAfter);
  assert.equal(previewed.body.data.node_id, nodeId);
  assert.equal(previewed.body.data.original_task_id, originalId);
  assert.deepEqual(normalize(previewed.body.data.settings), normalize(expected.original_values));
  assert.deepEqual(normalize(Object.fromEntries(restoredSettings.split('\n').map(line => line.split(' = ')))), normalize(expected.original_values));
  assert.deepEqual(previewed.body.data.original_file, expected.original_file);
  if (expected.original_file.state === 'absent') assert.ok(reviewText.includes('文件缺失'));
  else assert.equal(fileBase64, expected.original_file.content_base64);
  assertAccepted(wire, nodeId, 'restore', originalId);
  assert.equal(writeRequests().length, 1);
  assert.deepEqual(JSON.parse(writeRequests()[0].body), { preview_id: previewed.body.data.preview_id });
  assert.deepEqual(originalAfter.body.data, prior.body.data);
  await assertOutcome(id, nodeId, expected);
}

try {
  await save('input', input);
  await page.goto(new URL('/system', base).href);
  if (action === 'preview') await runPreview();
  if (action === 'apply') await runApply();
  if (action === 'restore') await runRestore();
  assert.ok(requests.every(request => new URL(request.url).origin === new URL(base).origin));
} finally {
  await save('browser-requests', requests);
  await browser.close();
}
