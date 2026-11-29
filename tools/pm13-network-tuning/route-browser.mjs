import assert from 'node:assert/strict';
import fs from 'node:fs/promises';
import path from 'node:path';
import { pathToFileURL } from 'node:url';

const [root, base, action, inputPath] = process.argv.slice(2);
assert.ok(root && base && action === 'preview' && inputPath, 'Usage: route-browser.mjs NEW_EVIDENCE_DIR CONTROLLER_URL preview INPUT.json');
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
  await preview.waitFor();
  const display = await preview.evaluate(element => ({
    text: element.innerText,
    targets: Array.from(element.querySelectorAll('[data-route-node]'), node => ({
      id: node.dataset.routeNode,
      text: node.innerText,
      settings: node.querySelector('pre')?.textContent ?? null,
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
    if (target.settings === null) assert.equal(target.apply_button, false);
  }
  for (const text of ['tcpfit', '单流', '执行条件', 'FQ', 'SSH']) assert.ok(display.text.includes(text), text);
}

try {
  await save('input', input);
  await page.goto(new URL('/system', base).href);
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
} finally {
  await save('browser-requests', requests);
  await browser.close();
}
