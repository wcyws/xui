import assert from 'node:assert/strict';
import { randomBytes } from 'node:crypto';
import fs from 'node:fs/promises';
import path from 'node:path';
import { pathToFileURL } from 'node:url';

// Usage: node web/tests/ui-first-console.browser.mjs BASE_URL OUT INPUT_JSON PLAYWRIGHT_MODULE
// Use an embedded production Controller with a new DB/key on loopback.
// INPUT_JSON defines credentialName, nodeAlias, sshPort, targetVersion, apiPort,
// inboundTag and inboundPort. No Node is needed for this saved-draft preview.
const [base, out, inputPath, playwrightPath] = process.argv.slice(2);
assert.ok(base && out && inputPath && playwrightPath, 'BASE_URL OUT INPUT_JSON PLAYWRIGHT_MODULE required');
assert.equal(new URL(base).hostname, '127.0.0.1');
process.umask(0o077);
const input = JSON.parse(await fs.readFile(inputPath, 'utf8'));
const { chromium } = await import(pathToFileURL(path.resolve(playwrightPath)));
await fs.mkdir(out, { mode: 0o700 });
const write = (name, value) => fs.writeFile(path.join(out, name), JSON.stringify(value, null, 2) + '\n');
await write('input.json', input);

const core = { core_type: 'xray', target_version: input.targetVersion, api_address: `127.0.0.1:${input.apiPort}` };
const emptyCore = { core_type: '', target_version: '', api_address: '' };
const pages = [
  ['/', '运行总览'], ['/tasks', '任务记录'], ['/statistics', '用量统计'], ['/nodes', '节点工作区'],
  ['/xray', 'Xray 配置'], ['/deployments', '部署应用'], ['/clients', '客户端'],
  ['/templates', '配置模板'], ['/export', '导出'], ['/certificates', '证书管理'], ['/system', '系统维护'],
];
const requests = [];
const pageErrors = [];
const browser = await chromium.launch({ headless: true });
const desktop = await browser.newContext({ viewport: { width: 1440, height: 960 } });
const mobile = await browser.newContext({ viewport: { width: 390, height: 844 }, isMobile: true, hasTouch: true });
const page = await desktop.newPage();
const narrow = await mobile.newPage();
for (const tab of [page, narrow]) {
  tab.setDefaultTimeout(10000);
  tab.on('pageerror', error => pageErrors.push(error.message));
  tab.on('request', req => {
    const pathname = new URL(req.url()).pathname;
    if (pathname.startsWith('/api/v1/')) requests.push({ method: req.method(), path: pathname });
  });
}
const nodesPath = '/api/v1/nodes';
const credentialsPath = '/api/v1/credentials';
const cardsPath = '/api/v1/dashboard/nodes';
const writes = () => requests.filter(request => request.method !== 'GET');
const button = (name, tab = page) => tab.getByRole('button', { name, exact: true });
const summary = (name, tab = page) => tab.locator('summary').filter({ hasText: new RegExp(`^${name}$`) });
const screenshot = (name, tab = page) => tab.screenshot({ path: path.join(out, name + '.png') });
const observe = (tab, method, pathname) => tab.waitForResponse(response =>
  response.request().method() === method && new URL(response.url()).pathname === pathname);
async function responseData(pending, filename) {
  const response = await pending;
  const body = await response.json();
  await write(filename, { status: response.status(), body });
  assert.equal(response.status(), 200, JSON.stringify(body));
  assert.equal(body.ok, true);
  assert.ok(body.request_id);
  return body.data;
}
async function read(tab, pathname, filename) {
  const response = await tab.request.get(base + pathname);
  return responseData(Promise.resolve(response), filename);
}
async function noHorizontalScroll(tab) {
  const viewport = await tab.evaluate(() => ({ width: innerWidth, scroll: document.documentElement.scrollWidth }));
  assert.ok(viewport.scroll <= viewport.width, JSON.stringify(viewport));
}
function activeLink(tab) {
  return tab.getByRole('navigation', { name: '主导航' }).locator('[aria-current=page]');
}
async function checkCore(form, expected) {
  assert.equal(await form.getByLabel('内核类型').inputValue(), expected.core_type);
  assert.equal(await form.getByLabel('Xray 目标版本').inputValue(), expected.target_version);
  assert.equal(await form.getByLabel('内核 API 地址').inputValue(), expected.api_address);
}

try {
  const initialReads = [
    responseData(observe(page, 'GET', nodesPath), 'empty-nodes.json'),
    responseData(observe(page, 'GET', credentialsPath), 'empty-credentials.json'),
    responseData(observe(page, 'GET', cardsPath), 'empty-management.json'),
  ];
  await page.goto(base + '/nodes');
  assert.deepEqual(await Promise.all(initialReads), [[], [], []]);
  assert.deepEqual(await page.getByRole('navigation', { name: '主导航' }).getByRole('link').evaluateAll(links =>
    links.map(link => [link.getAttribute('href'), link.textContent])), pages);
  assert.equal(await activeLink(page).textContent(), '节点工作区');
  await page.getByText('还没有节点。添加节点时可选择已有 SSH 凭据，也可新建凭据。', { exact: true }).waitFor();
  await screenshot('desktop-empty');

  await narrow.goto(base + '/nodes');
  const toggle = button('打开菜单', narrow);
  await toggle.focus();
  await narrow.keyboard.press('Enter');
  const drawer = narrow.getByRole('dialog', { name: '导航菜单' });
  await drawer.waitFor();
  assert.equal(await toggle.getAttribute('aria-expanded'), 'true');
  assert.equal(await activeLink(narrow).textContent(), '节点工作区');
  assert.deepEqual(await drawer.getByRole('link').evaluateAll(links =>
    links.slice(1).map(link => [link.getAttribute('href'), link.textContent])), pages);
  await screenshot('mobile-drawer', narrow);
  await narrow.keyboard.press('Escape');
  await drawer.waitFor({ state: 'hidden' });
  await narrow.waitForFunction(() => document.getElementById('primary-nav-drawer').open === false);
  assert.equal(await toggle.evaluate(element => element === document.activeElement), true);
  await toggle.press('Enter');
  await button('关闭菜单', narrow).press('Enter');
  await drawer.waitFor({ state: 'hidden' });
  await toggle.press('Enter');
  await drawer.getByRole('link', { name: 'Xray 配置', exact: true }).press('Enter');
  await narrow.waitForURL(base + '/xray');
  await drawer.waitFor({ state: 'hidden' });
  assert.equal(await narrow.locator('main').evaluate(element => element === document.activeElement), true);
  await toggle.press('Enter');
  assert.equal(await activeLink(narrow).textContent(), 'Xray 配置');
  await drawer.getByRole('link', { name: '节点工作区', exact: true }).press('Enter');
  await narrow.waitForURL(base + '/nodes');
  assert.deepEqual(writes(), []);

  await button('添加节点').click();
  const dialog = page.getByRole('dialog', { name: '添加节点' });
  await dialog.waitFor();
  await screenshot('desktop-add-dialog');
  await button('取消').click();
  await dialog.waitFor({ state: 'hidden' });
  assert.deepEqual(writes(), []);
  await button('添加节点').click();
  await summary('创建凭据').click();
  await dialog.getByLabel('凭据名称', { exact: true }).fill(input.credentialName);
  await dialog.getByLabel('SSH 用户名', { exact: true }).fill('local-proof-user');
  await dialog.getByLabel('SSH 密码', { exact: true }).fill(randomBytes(24).toString('base64url'));
  const credentialResponse = observe(page, 'POST', credentialsPath);
  await button('保存新凭据').click();
  const credential = await responseData(credentialResponse, 'credential-create.json');
  assert.equal(credential.name, input.credentialName);
  assert.equal(credential.type, 'password');
  assert.deepEqual(Object.keys(credential).sort(), ['id', 'name', 'type', 'updated_at']);
  assert.equal(await dialog.getByLabel('SSH 密码', { exact: true }).inputValue(), '');
  assert.equal(await dialog.getByLabel('SSH 凭据', { exact: true }).inputValue(), credential.id);
  await button('重读凭据列表').click();
  await dialog.locator('option').filter({ hasText: input.credentialName }).waitFor({ state: 'attached' });
  assert.equal(await dialog.getByLabel('SSH 凭据', { exact: true }).inputValue(), credential.id);
  assert.deepEqual(await read(page, credentialsPath, 'credentials-readback.json'), [credential]);

  await dialog.getByLabel('节点名称', { exact: true }).fill(input.nodeAlias);
  await dialog.getByLabel('SSH 地址', { exact: true }).fill('127.0.0.1');
  await dialog.getByLabel('SSH 端口', { exact: true }).fill(String(input.sshPort));
  const nodeResponse = observe(page, 'POST', nodesPath);
  const listResponse = observe(page, 'GET', nodesPath);
  const managementResponse = observe(page, 'GET', cardsPath);
  const detailResponse = page.waitForResponse(response => response.request().method() === 'GET' &&
    /^\/api\/v1\/nodes\/[^/]+$/.test(new URL(response.url()).pathname));
  await button('创建节点').click();
  const node = await responseData(nodeResponse, 'node-create.json');
  assert.deepEqual((await nodeResponse).request().postDataJSON(),
    { alias: input.nodeAlias, host: '127.0.0.1', port: input.sshPort, credential: credential.id });
  const listed = await responseData(listResponse, 'nodes-readback.json');
  assert.deepEqual(listed, [{ id: node.ID, alias: input.nodeAlias, host: '127.0.0.1', ssh_port: input.sshPort,
    credential_id: credential.id, created_at: node.CreatedAt, updated_at: node.UpdatedAt }]);
  const cards = await responseData(managementResponse, 'management-readback.json');
  assert.equal(cards.length, 1);
  assert.equal(cards[0].node_id, node.ID);
  assert.deepEqual(cards[0].management, { state: 'unavailable', observed_at: null });
  const detail = await responseData(detailResponse, 'node-detail-readback.json');
  assert.equal(detail.node.id, node.ID);
  assert.equal(detail.observation, null);
  await dialog.waitFor({ state: 'hidden' });
  const row = page.getByRole('row').filter({ hasText: node.ID });
  await row.getByText('不可用', { exact: true }).waitFor();
  await row.getByText('尚无已保存观察', { exact: true }).waitFor();
  assert.match(await row.innerText(), /无观测时间/);
  assert.equal(await page.getByLabel('选择管理节点').inputValue(), node.ID);
  await page.getByRole('heading', { name: `管理目标：${input.nodeAlias}` }).waitFor();
  assert.equal(await button('测试 SSH 连接').isEnabled(), true);
  assert.equal(await button('开始初始化').isEnabled(), false);

  await narrow.reload();
  const mobileRow = narrow.getByRole('row').filter({ hasText: node.ID });
  await mobileRow.getByText('不可用', { exact: true }).waitFor();
  await mobileRow.getByText('尚无已保存观察', { exact: true }).waitFor();
  assert.equal(await mobileRow.evaluate(element => getComputedStyle(element).flexDirection), 'column');
  await noHorizontalScroll(narrow);
  await mobileRow.getByText('更多操作', { exact: true }).click();
  await mobileRow.getByRole('button', { name: `设置节点额度 · ${node.ID}`, exact: true }).waitFor();
  await screenshot('mobile-node', narrow);
  await narrow.goto(`${base}/nodes?detail=${encodeURIComponent(node.ID)}&quota=${encodeURIComponent(node.ID)}#node-quota`);
  await narrow.getByRole('region', { name: '节点已保存详情' }).waitFor();
  await narrow.getByRole('region', { name: '节点额度 A 策略' }).waitFor();
  await narrow.getByRole('button', { name: '关闭详情', exact: true }).click();
  assert.equal(new URL(narrow.url()).searchParams.get('quota'), node.ID);
  await button('管理 SSH 凭据', narrow).click();
  const credentials = narrow.getByRole('dialog', { name: '管理 SSH 凭据' });
  await credentials.getByLabel('SSH 凭据', { exact: true }).selectOption(credential.id);
  assert.equal(await credentials.getByRole('button', { name: '编辑此凭据', exact: true }).isEnabled(), true);
  await button('取消', narrow).click();
  await credentials.waitFor({ state: 'hidden' });
  await mobileRow.getByRole('button', { name: '管理节点', exact: true }).click();
  await narrow.getByRole('heading', { name: `管理目标：${input.nodeAlias}` }).waitFor();
  await screenshot('desktop-node');
  assert.deepEqual(writes(), [{ method: 'POST', path: credentialsPath }, { method: 'POST', path: nodesPath }]);

  const draftPath = `${nodesPath}/${encodeURIComponent(node.ID)}/draft`;
  const firstRead = observe(page, 'GET', draftPath);
  await row.getByRole('link', { name: 'Xray 配置', exact: true }).click();
  const { draft: before } = await responseData(firstRead, 'draft-before.json');
  assert.equal(before.node_id, node.ID);
  assert.equal(before.draft_version, 1);
  assert.deepEqual(before.document.core, emptyCore);
  const form = page.getByRole('group', { name: '内核配置', exact: true });
  await checkCore(form, emptyCore);
  await form.getByLabel('内核类型').selectOption('xray');
  await form.getByLabel('Xray 目标版本').fill(core.target_version);
  await form.getByLabel('内核 API 地址').fill(core.api_address);
  assert.deepEqual((await read(page, draftPath, 'draft-before-save.json')).draft, before);
  await page.getByText('本地修改尚未保存。', { exact: true }).waitFor();
  await screenshot('desktop-core');

  // Preserve the first real integration before starting the save/compile proof.
  await write('first-connection.json', { nodeId: node.ID, credentialId: credential.id,
    draftVersion: before.draft_version, management: cards[0].management, requests });
  console.log(JSON.stringify({ checkpoint: 'first-connection', nodeId: node.ID, out }));

  await summary('入站配置').click();
  await button('添加入站').click();
  const inboundForm = page.getByRole('dialog', { name: '添加入站' });
  await inboundForm.getByLabel('新入站协议').selectOption('vless');
  await inboundForm.getByLabel('新入站标签').fill(input.inboundTag);
  await inboundForm.getByLabel('新入站端口').fill(String(input.inboundPort));
  await inboundForm.getByLabel('新入站传输方式').selectOption('raw');
  await inboundForm.getByLabel('新入站安全设置').selectOption('none');
  await inboundForm.getByLabel('新入站解密参数').fill('none');
  await button('将入站加入本地草稿').click();
  const basic = page.getByRole('region', { name: '入站基础编辑器' });
  await basic.getByLabel('已有本地入站').selectOption('0');
  await basic.getByRole('button', { name: '编辑入站基础设置', exact: true }).click();
  await basic.getByLabel('入站监听地址').fill('127.0.0.1');
  await basic.getByRole('button', { name: '提交到本地草稿', exact: true }).click();
  assert.equal(writes().length, 2);
  const patchResponse = observe(page, 'PATCH', draftPath);
  await button('保存草稿').click();
  const saved = await responseData(patchResponse, 'draft-save.json');
  const patch = (await patchResponse).request().postDataJSON();
  await write('draft-patch.json', patch);
  assert.deepEqual(Object.keys(patch).sort(), ['core', 'inbounds']);
  assert.deepEqual(patch.core, core);
  assert.equal(saved.node_id, node.ID);
  assert.equal(saved.draft_version, 2);
  assert.deepEqual(saved.document.core, core);
  assert.deepEqual(saved.document.raw_patch, before.document.raw_patch);
  assert.deepEqual(saved.document.outbounds, before.document.outbounds);
  assert.equal(saved.document.inbounds.length, 1);
  assert.equal(saved.document.inbounds[0].tag, input.inboundTag);
  assert.equal(saved.last_applied_revision, before.last_applied_revision);
  await page.getByText('草稿已保存到中心。应用到节点前，请手动下发。', { exact: true }).waitFor();

  const reopened = observe(narrow, 'GET', draftPath);
  await mobileRow.getByRole('link', { name: 'Xray 配置', exact: true }).click();
  const reopenedData = await responseData(reopened, 'draft-reopened.json');
  assert.deepEqual(reopenedData.draft, saved);
  assert.deepEqual(reopenedData.node_clients ?? [], []);
  await checkCore(narrow.getByRole('group', { name: '内核配置', exact: true }), core);
  await noHorizontalScroll(narrow);
  await screenshot('mobile-core-reopened', narrow);

  const compileResponse = observe(narrow, 'POST', draftPath + '/compile');
  await button('编译已保存草稿', narrow).click();
  const compiled = await responseData(compileResponse, 'compile.json');
  assert.deepEqual((await compileResponse).request().postDataJSON(), {});
  assert.equal(compiled.node_id, node.ID);
  assert.equal(compiled.core_type, core.core_type);
  assert.equal(compiled.target_version, core.target_version);
  assert.equal(compiled.api_address, core.api_address);
  assert.deepEqual(compiled.config, compiled.json);
  const preview = narrow.getByLabel('最终编译 JSON', { exact: true });
  assert.deepEqual(JSON.parse(await preview.innerText()), compiled.json);
  const api = compiled.json.inbounds.find(item => item.tag === 'xui-api');
  const business = compiled.json.inbounds.find(item => item.tag === input.inboundTag);
  assert.deepEqual([api.protocol, api.listen, api.port], ['dokodemo-door', '127.0.0.1', input.apiPort]);
  assert.deepEqual([business.protocol, business.listen, business.port], ['vless', '127.0.0.1', input.inboundPort]);
  assert.deepEqual(business.settings.clients ?? [], []);
  assert.deepEqual((await read(narrow, draftPath, 'draft-after-compile.json')).draft, saved);
  assert.deepEqual(writes(), [
    { method: 'POST', path: credentialsPath }, { method: 'POST', path: nodesPath },
    { method: 'PATCH', path: draftPath }, { method: 'POST', path: draftPath + '/compile' },
  ]);
  await narrow.getByRole('link', { name: '前往部署应用', exact: true }).click();
  await narrow.waitForURL(base + '/deployments?node_id=' + encodeURIComponent(node.ID));
  await narrow.waitForFunction(id => document.getElementById('deployment-node')?.value === id, node.ID);
  await screenshot('mobile-deploy-handoff', narrow);
  assert.equal(writes().length, 4);
  assert.deepEqual(pageErrors, []);
  await write('result.json', { nodeId: node.ID, credentialId: credential.id, draftVersion: saved.draft_version,
    api: { listen: api.listen, port: api.port }, inbound: { tag: business.tag, listen: business.listen, port: business.port },
    management: cards[0].management, observation: detail.observation, deploymentUrl: narrow.url(), requestWrites: writes() });
  console.log(JSON.stringify({ passed: true, nodeId: node.ID, draftVersion: saved.draft_version, out }));
} finally {
  await write('requests.json', requests);
  await write('page-errors.json', pageErrors);
  await browser.close();
}
