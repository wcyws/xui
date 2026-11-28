import assert from 'node:assert/strict';
import fs from 'node:fs/promises';
import path from 'node:path';
import { pathToFileURL } from 'node:url';

// node web/tests/probe-card.browser.mjs BASE_URL OUT INPUT_JSON PLAYWRIGHT_MODULE
// Use an independent loopback Controller with the node, candidate and bound client prepared.
// Input: nodeId, inboundId, clientId, host, port; optional serverName, realityShortId,
// pinSha256, optionally expectedTaskStatus, expectedTaskPhase, expectedProbeState,
// expectedProbeReason and expectedProbeRevision.
// PLAYWRIGHT_CHROMIUM_EXECUTABLE_PATH can select an existing Chromium binary.
const [base, out, inputPath, playwrightPath] = process.argv.slice(2);
assert.ok(base && out && inputPath && playwrightPath, 'BASE_URL OUT INPUT_JSON PLAYWRIGHT_MODULE required');
const controller = new URL(base);
assert.ok(['http:', 'https:'].includes(controller.protocol) && controller.hostname === '127.0.0.1');
const { origin } = controller;
process.umask(0o077);
const input = JSON.parse(await fs.readFile(inputPath, 'utf8'));
const { nodeId, inboundId, clientId, host, port, serverName = '', realityShortId, pinSha256 } = input;
assert.ok(nodeId && inboundId && clientId && host && Number.isInteger(port), 'nodeId, inboundId, clientId, host and integer port required');
const selection = { node_id: nodeId, inbound_id: inboundId, client_id: clientId, advertised: { host, port },
  tls: { server_name: serverName, reality_short_id: realityShortId, pin_sha256: pinSha256 } };
await fs.mkdir(out, { mode: 0o700 });
const write = (name, value) => fs.writeFile(path.join(out, name), JSON.stringify(value, null, 2) + '\n');
await write('input.json', input);

const { chromium } = await import(pathToFileURL(path.resolve(playwrightPath)));
const browser = await chromium.launch({ headless: true, executablePath: process.env.PLAYWRIGHT_CHROMIUM_EXECUTABLE_PATH });
const writes = [];
const cardsPath = '/api/v1/dashboard/nodes';
const nodePath = `/api/v1/nodes/${encodeURIComponent(nodeId)}`;
const settingsPath = `${nodePath}/probe-selections`;
const probePath = `${nodePath}/probe`;
const screenshot = (locator, name) => locator.screenshot({ path: path.join(out, `${name}.png`) });
const button = (scope, name) => scope.getByRole('button', { name, exact: true });
const observe = (tab, method, pathname) => tab.waitForResponse(response => {
  const url = new URL(response.url());
  return url.origin === origin && url.pathname === pathname && response.request().method() === method;
});

async function recordResponse(response, name, expectedStatus) {
  const body = await response.text();
  await fs.writeFile(path.join(out, `${name}.body`), body);
  await write(`${name}.status.json`, { status: response.status() });
  assert.equal(response.status(), expectedStatus, body);
  const envelope = JSON.parse(body);
  assert.equal(envelope.ok, true);
  return envelope.data;
}

async function openCard(tab, name) {
  const response = observe(tab, 'GET', cardsPath);
  await tab.goto(`${origin}/`);
  const rows = await recordResponse(await response, name, 200);
  const row = rows.find(value => value.node_id === nodeId);
  assert.ok(row, `missing node ${nodeId}`);
  const card = tab.getByRole('article', { name: `节点 ${row.alias}`, exact: true })
    .filter({ has: tab.getByText(nodeId, { exact: true }) });
  await card.getByRole('heading', { name: row.alias, exact: true }).waitFor();
  return { card, row };
}

async function checkLayout(tab, card) {
  const mainAction = button(card, '立即检查所选连接');
  await mainAction.waitFor();
  const rect = await mainAction.boundingBox();
  const cardRect = await card.boundingBox();
  assert.ok(rect && cardRect && rect.y - cardRect.y < 160, 'manual check must be near the top of its card');
  const overview = await tab.getByRole('region', { name: '跨节点最近已保存在线身份总览' }).boundingBox();
  assert.ok(overview && cardRect.y < overview.y, 'the node card must precede the cross-node overview');
  assert.equal(await tab.evaluate(() => document.documentElement.scrollWidth <= innerWidth), true);
}

try {
  const desktop = await browser.newContext({ viewport: { width: 1440, height: 960 } });
  const mobile = await browser.newContext({ viewport: { width: 390, height: 844 }, isMobile: true, hasTouch: true });
  const page = await desktop.newPage();
  const narrow = await mobile.newPage();
  for (const tab of [page, narrow]) {
    tab.setDefaultTimeout(10000);
    tab.on('request', request => {
      const pathname = new URL(request.url()).pathname;
      if (pathname.startsWith('/api/v1/') && request.method() !== 'GET') {
        writes.push({ method: request.method(), path: pathname, body: request.postData() });
      }
    });
  }

  const { card, row } = await openCard(page, 'before-cards');
  const candidate = row.candidates.find(value => value.inbound_id === inboundId);
  assert.ok(candidate?.client_ids.includes(clientId), 'the selected inbound and existing client must be available');
  await button(card, '设置代理检查').click();
  const candidateLabel = `${candidate.label} (${inboundId})`;
  const fields = card.locator('fieldset > div').filter({ has: page.getByRole('checkbox', { name: candidateLabel, exact: true }) });
  await fields.getByRole('checkbox', { name: candidateLabel, exact: true }).check();
  await fields.getByRole('combobox', { name: /^已有客户端连接/ }).selectOption(clientId);
  await fields.getByLabel('对外主机地址', { exact: true }).fill(host);
  await fields.getByLabel('对外端口', { exact: true }).fill(String(port));
  await fields.getByLabel('TLS / REALITY 服务器名称', { exact: true }).fill(serverName);
  const shortIdBox = fields.getByRole('checkbox', { name: 'REALITY 短 ID（可留空）', exact: true });
  await shortIdBox.setChecked(realityShortId !== undefined);
  if (realityShortId !== undefined) await fields.getByLabel('REALITY 短 ID', { exact: true }).fill(realityShortId);
  const pin = fields.getByLabel('TLS 叶证书 SHA256 指纹（可选）', { exact: true });
  if (pinSha256 !== undefined || await pin.inputValue()) await pin.fill(pinSha256 ?? '');

  const [saveResponse] = await Promise.all([observe(page, 'PUT', settingsPath), button(card, '保存监测设置').click()]);
  const saveReceipt = recordResponse(saveResponse, 'save', 200);
  const [, checkedResponse, saved] = await Promise.all([
    button(card, '设置代理检查').waitFor().then(() => button(card, '立即检查所选连接').click()),
    observe(page, 'POST', probePath),
    saveReceipt,
  ]);
  const accepted = await recordResponse(checkedResponse, 'accepted', 202);
  const chosen = saved.find(value => value.selection.inbound_id === inboundId);
  const before = row.selections.find(value => value.selection.inbound_id === inboundId);
  assert.deepEqual(chosen?.selection, JSON.parse(JSON.stringify(selection)));
  assert.ok(chosen.version && chosen.version !== before?.version, 'choose an input that saves a new selection version');
  assert.ok(accepted.id);
  assert.equal(accepted.node_id, nodeId);
  assert.equal(accepted.kind, 'node.probe');

  const href = `/tasks?task_id=${encodeURIComponent(accepted.id)}`;
  const taskPath = `/api/v1/tasks/${encodeURIComponent(accepted.id)}`;
  const link = card.getByRole('link', { name: accepted.id, exact: true });
  await link.waitFor();
  assert.equal(await link.getAttribute('href'), href);
  if (input.expectedTaskPhase === 'checks_not_successful') {
    await card.getByText('检查未成功').waitFor({ timeout: 45000 });
  }
  await screenshot(card, 'card-desktop-task');
  const [detailResponse, events] = await Promise.all([
    observe(page, 'GET', taskPath),
    observe(page, 'GET', `${taskPath}/events`),
    link.click(),
    page.waitForURL(`${origin}${href}`),
  ]);
  const dialog = page.getByRole('dialog', { name: `任务详情 ${accepted.id}`, exact: true });
  await dialog.waitFor();
  const detail = await recordResponse(detailResponse, 'task-detail', 200);
  assert.deepEqual([detail.id, detail.node_id, detail.kind], [accepted.id, nodeId, 'node.probe']);
  assert.equal(await dialog.getByText(nodeId, { exact: true }).count(), 1);
  await write('task-events.status.json', { status: events.status() });
  assert.equal(events.status(), 200);
  const taskRegion = page.getByRole('region', { name: `任务事件 ${accepted.id}`, exact: true });
  await taskRegion.getByText('任务已结束，订阅已关闭。', { exact: true }).waitFor({ timeout: 45000 });
  // The SPA closes its stream after the terminal event. Read the same persisted
  // events through the original endpoint for the raw transcript.
  const replay = await page.request.get(events.url(), { timeout: 10000 });
  const stream = await replay.text();
  await fs.writeFile(path.join(out, 'task-events.sse'), stream);
  await write('task-events-replay.status.json', { status: replay.status() });
  assert.equal(replay.status(), 200);
  const lastTaskEvent = [...stream.matchAll(/^event: task\r?\ndata: (.+)$/gm)].at(-1);
  assert.ok(lastTaskEvent, 'original task event missing');
  const lastTask = JSON.parse(lastTaskEvent[1]);
  assert.deepEqual([lastTask.id, lastTask.node_id, lastTask.kind], [accepted.id, nodeId, 'node.probe']);
  assert.ok(['succeeded', 'failed'].includes(lastTask.status));
  const taskView = await dialog.locator('dd').allTextContents();
  const logs = [...stream.matchAll(/^event: log\r?\ndata: (.+)$/gm)].map(line => JSON.parse(line[1]));
  const displayedLogs = await taskRegion.locator('.task-logs pre').allTextContents();
  await write('task-ui.json', { fields: taskView, logs: displayedLogs });
  if (input.expectedTaskStatus !== undefined) assert.equal(lastTask.status, input.expectedTaskStatus);
  if (input.expectedTaskPhase !== undefined) assert.equal(lastTask.phase, input.expectedTaskPhase);
  assert.equal(taskView[3], lastTask.status === 'succeeded' ? '成功' : '失败');
  if (logs.length === 0) await taskRegion.getByText('本页暂无日志。', { exact: true }).waitFor();
  assert.deepEqual(displayedLogs, logs.map(log => log.message));
  await screenshot(taskRegion, 'task-desktop');

  const { card: desktopCard } = await openCard(page, 'after-cards-desktop');
  await checkLayout(page, desktopCard);
  await screenshot(desktopCard, 'card-desktop');
  const { card: narrowCard, row: narrowRow } = await openCard(narrow, 'after-cards-mobile');
  const readback = narrowRow.selections.find(value => value.selection.inbound_id === inboundId);
  assert.equal(readback?.version, chosen.version);
  assert.deepEqual(readback.selection, chosen.selection);
  const probeResult = readback.result;
  if (probeResult) {
    assert.deepEqual([probeResult.selection_version, probeResult.node_id, probeResult.inbound_id, probeResult.client_id, probeResult.advertised],
      [chosen.version, nodeId, inboundId, clientId, selection.advertised]);
  }
  if (input.expectedProbeState !== undefined) assert.equal(probeResult?.state, input.expectedProbeState);
  if (input.expectedProbeReason !== undefined) assert.equal(probeResult?.reason, input.expectedProbeReason);
  if (input.expectedProbeRevision !== undefined) assert.equal(probeResult?.revision_id, input.expectedProbeRevision);
  const entry = narrowCard.getByRole('listitem', { name: `入口 ${inboundId}`, exact: true });
  await entry.getByText(clientId, { exact: true }).waitFor();
  const observed = probeResult?.observed_at;
  if (observed) await entry.getByText(observed, { exact: true }).waitFor();
  await checkLayout(narrow, narrowCard);
  await screenshot(narrowCard, 'card-mobile');
  await entry.getByText('检查证据', { exact: true }).click();
  await entry.getByText(`${host}:${port}`, { exact: true }).waitFor();
  if (probeResult?.reason) await entry.getByText(probeResult.reason, { exact: true }).waitFor();
  if (probeResult?.revision_id) await entry.getByText(probeResult.revision_id, { exact: true }).waitFor();
  await entry.getByText(readback.next_due, { exact: true }).waitFor();
  await screenshot(narrowCard, 'card-mobile-evidence');

  assert.deepEqual(writes.map(({ method, path }) => [method, path]), [['PUT', settingsPath], ['POST', probePath]]);
  assert.equal(writes[1].body, null);
  await write('result.json', { nodeId, inboundId, clientId, selectionVersion: chosen.version, task: lastTask, logCount: logs.length,
    probeResult, scope: 'One saved selection and the original manual Task in the supplied Controller. The card result is the latest stored observation for that selection.' });
  console.log(JSON.stringify({ nodeId, taskId: accepted.id, status: lastTask.status, phase: lastTask.phase, probeResult, out }));
} finally {
  await write('writes.json', writes);
  await browser.close();
}
