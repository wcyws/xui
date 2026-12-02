import assert from 'node:assert/strict';
import { randomUUID } from 'node:crypto';
import { mkdir, writeFile } from 'node:fs/promises';
import path from 'node:path';
import { pathToFileURL } from 'node:url';

// Run against an isolated loopback production Controller. The node has no SSH or Agent.
const [base, output, playwrightModule] = process.argv.slice(2);
assert.equal(new URL(base).hostname, '127.0.0.1');
process.umask(0o077);
await mkdir(output, { recursive: true });
const { chromium } = await import(pathToFileURL(path.resolve(playwrightModule)));
async function api(endpoint, method = 'GET', body) {
  const response = await fetch(base + '/api/v1' + endpoint, {
    method, headers: { 'Content-Type': 'application/json' }, body: JSON.stringify(body),
  });
  const envelope = await response.json();
  assert.ok(envelope.ok, endpoint + ' ' + response.status);
  return envelope.data;
}

const id = 'w07-' + randomUUID().slice(0, 8);
const alias = '本地测试 ' + id;
const credential = await api('/credentials', 'POST', { name: id, type: 'password', username: id, secret: randomUUID() });
const { ID: node } = await api('/nodes', 'POST', { alias, host: '127.0.0.1', port: 1, credential: credential.id });
const target = '/nodes/' + node;
const endpoint = base + '/api/v1' + target;
const browser = await chromium.launch();
try {
  const page = await browser.newPage({ viewport: { width: 1280, height: 900 } });
  page.setDefaultTimeout(10000);
  const button = name => page.getByRole('button', { name, exact: true });
  const label = name => page.getByLabel(new RegExp('^' + name)).filter({ visible: true });
  const snapshot = name => page.screenshot({ path: path.join(output, name + '.png') });
  async function clickAndRead(name, url) {
    const response = page.waitForResponse(r => r.url() === url);
    await button(name).click();
    return response;
  }

  await page.goto(base + '/nodes');
  await page.locator('a[href="' + target + '/xray"]').click();
  await page.getByRole('heading', { name: alias + ' · 内核配置' }).waitFor();
  await label('首次配置内核').selectOption('sing-box');
  assert.equal(await label('目标 sing-box 版本').inputValue(), '');
  const installed = await clickAndRead('读取此节点已安装版本', endpoint + '/core/installed?core=sing-box');
  assert.equal(installed.status(), 503);
  await page.getByText('版本核验失败', { exact: true }).waitFor();
  assert.equal(await label('目标 sing-box 版本').inputValue(), '');
  await label('目标 sing-box 版本').selectOption('1.14.6');
  await label('节点管理 API 地址').fill('127.0.0.1:19851');
  assert.equal(await label('入站标签').inputValue(), 'vless-in');
  assert.equal(await label('直接出站标签').inputValue(), 'direct');
  await label('入站协议').selectOption('hysteria2');
  await button('安全').click();
  assert.equal(await label('安全方式').inputValue(), 'tls');
  await button('传输').click();
  assert.equal(await label('传输方式').isDisabled(), true);
  assert.equal(await button('使用这组设置').isDisabled(), true);
  await button('协议').click();
  await label('入站协议').selectOption('vless');
  await button('安全').click();
  await label('安全方式').selectOption('none');
  await button('基本设置').click();
  await label('监听端口').fill('35351');
  await snapshot('desktop-first');
  await button('使用这组设置').click();
  await button('协议').click();
  await label('直接出站标签').fill('direct-local');
  await button('传输').click();
  await label('传输方式').selectOption('ws');
  await label('WebSocket 路径').fill('/w07-local');
  await button('安全').click();
  assert.equal(await label('安全方式').inputValue(), 'none');
  await button('更新本地草稿').click();
  await button('保存草稿').click();
  await page.getByText('草稿已保存到中心。', { exact: false }).waitFor();
  await page.reload();
  assert.equal(await label('sing-box 目标版本').inputValue(), '1.14.6');
  const saved = (await api(target + '/draft')).draft.document;
  assert.equal(saved.inbounds[0].port, 35351);
  assert.equal(saved.inbounds[0].transport.WS.Path, '/w07-local');
  assert.equal(saved.outbounds[0].tag, 'direct-local');
  assert.equal(saved.inbounds[0].default_outbound_id, saved.outbounds[0].id);
  await button('高级').click();
  await page.getByText('高级 JSON 编辑', { exact: true }).click();
  assert.deepEqual(JSON.parse(await label('内核配置（core）').inputValue()), saved.core);
  const download = page.waitForEvent('download');
  await button('下载已保存的 YAML 草稿').click();
  const yaml = path.join(output, 'saved.yaml');
  await (await download).saveAs(yaml);
  await label('草稿导入格式').selectOption('yaml');
  await label('草稿 YAML 文件').setInputFiles(yaml);
  await button('导入并保存草稿').click();
  await page.getByText('草稿已保存到中心。', { exact: false }).waitFor();
  assert.deepEqual((await api(target + '/draft')).draft.document, saved);

  const uuid = randomUUID();
  await api('/clients', 'POST', { id, name: id, email: id + '@example.test', vless_uuid: uuid,
    hy2_auth: randomUUID(), xray_user_stat_identity: id + '@stats.test' });
  await api('/clients/' + id + '/assign', 'POST', { node_id: node, inbound_ids: [saved.inbounds[0].id], enabled: true });
  await page.setViewportSize({ width: 390, height: 844 });
  await button('传输').click();
  assert.equal(await label('WebSocket 路径').inputValue(), '/w07-local');
  await snapshot('mobile-transport');
  const width = await page.evaluate(() => [innerWidth, document.documentElement.scrollWidth]);
  assert.deepEqual(width, [390, 390]);
  const review = page.getByRole('region', { name: '快速部署核对' });
  const readReview = async () => {
    const response = await clickAndRead('快速部署 · 核对配置', endpoint + '/push/review');
    const { data } = await response.json();
    assert.equal(data.node_id, node);
    assert.equal(data.target_version, '1.14.6');
    const shown = JSON.parse(await review.locator('pre').innerText());
    assert.deepEqual(shown, data.json);
    assert.equal(shown.inbounds[0].listen_port, 35351);
    assert.equal(shown.inbounds[0].transport.path, '/w07-local');
    assert.equal(shown.outbounds[0].tag, 'direct-local');
    return shown;
  };
  assert.equal((await readReview()).inbounds[0].users[0].uuid, uuid);
  await button('取消下发').click();
  await readReview();
  const replacement = randomUUID();
  await api('/clients/' + id, 'PATCH', { vless_uuid: replacement });
  assert.equal((await clickAndRead('确认应用到此节点', endpoint + '/push/confirm')).status(), 409);
  await page.getByText('配置已变化，请重新核对', { exact: true }).waitFor();
  assert.equal((await readReview()).inbounds[0].users[0].uuid, replacement);
  const refused = await clickAndRead('确认应用到此节点', endpoint + '/push/confirm');
  assert.equal(refused.status(), 503);
  assert.match((await refused.json()).error.message, /sing-box.*计量/);
  const tasks = await api('/tasks?limit=100');
  assert.ok(!(tasks.items ?? tasks).some(t => t.node_id === node && t.kind === 'node.push'));
  await writeFile(path.join(output, 'result.json'), JSON.stringify({ node, alias, width, installed: installed.status(),
    saved_reopened: true, yaml_roundtrip: true, reviewed_identity: true, stale_confirm: 409, ineligible_confirm: 503, push_tasks: 0 }, null, 2));
} finally {
  await browser.close();
}
