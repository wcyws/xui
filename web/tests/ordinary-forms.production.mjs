// Run from the assigned tree after web/build-production.sh (Node 22.13+, Chromium, playwright-core).
import assert from 'node:assert/strict';
import { spawn } from 'node:child_process';
import { once } from 'node:events';
import { mkdtempSync, mkdirSync, writeFileSync } from 'node:fs';
import { randomBytes, randomUUID } from 'node:crypto';
import { resolve, join } from 'node:path';
import { DatabaseSync } from 'node:sqlite';
import { setTimeout as delay } from 'node:timers/promises';

const { chromium } = await import(process.env.PLAYWRIGHT_MODULE || 'playwright-core');
const port = Number(process.argv[2]);
assert(Number.isInteger(port) && port > 0, 'Supply a free local Controller port.');
const url = 'http://127.0.0.1:' + port;
mkdirSync('.local', { recursive: true });
const directory = mkdtempSync(resolve('.local/ordinary-forms-'));
console.log(directory);
const presets = '/system/command-presets';
const profiles = '/certificate-profiles';
const browser = await chromium.launch({ executablePath: process.env.CHROME });

async function run(width) {
  const dir = join(directory, String(width));
  mkdirSync(dir);
  const save = (file, data) => writeFileSync(join(dir, file), JSON.stringify(data, null, 2));
  const path = join(dir, 'center.db');
  const key = join(dir, 'codec');
  writeFileSync(key, randomBytes(32).toString('base64'), { mode: 0o600 });
  const controller = spawn(resolve('web/xpanel-controller'), [], { cwd: dir, stdio: 'inherit',
    env: { PATH: process.env.PATH, XUI_CONTROLLER_DB_PATH: path, XUI_CONTROLLER_SECRET_KEY_FILE: key,
      XUI_CONTROLLER_HTTP_BIND_ADDRESS: '127.0.0.1', XUI_CONTROLLER_HTTP_PORT: String(port) } });
  const stopped = once(controller, 'exit');
  let db, page;
  const writes = [];
  async function api(route, data, method = data ? 'POST' : 'GET') {
    const response = await fetch(url + '/api/v1' + route, { method,
      headers: { 'Content-Type': 'application/json' }, body: data && JSON.stringify(data) });
    const envelope = await response.json();
    assert(envelope.ok, JSON.stringify({ route, error: envelope.error }));
    return envelope.data;
  }
  try {
    for (let i = 0; i < 100; i++) {
      assert.equal(controller.exitCode, null);
      if (await fetch(url).then(r => r.ok, () => false)) break;
      await delay(100);
    }
    assert.equal(controller.exitCode, null);
    db = new DatabaseSync(path, { readOnly: true });
    const rows = (sql, ...args) => db.prepare(sql).all(...args).map(row => ({ ...row }));
    const credential = await api('/credentials', { name: 'Juniper', type: 'password', username: 'fixture', secret: randomUUID() });
    const nodes = [];
    for (const alias of ['山茶', '青杉']) nodes.push(await api('/nodes', { alias, host: '127.0.0.1', port: 1, credential: credential.id }));
    const provider = await api('/cloudflare/providers', { name: '青杉 DNS', zone_id: 'a'.repeat(32), token: randomUUID() });
    const hosts = [];
    for (const [idx, fqdn] of [[0, 'solo.example.test'], [1, 'east.example.test'], [1, 'west.example.test']]) {
      hosts.push(await api('/hostnames', { node_id: nodes[idx].ID, provider_id: provider.id, fqdn }));
    }
    const fields = { ca_directory: 'https://ca.example.test/dir', account_email: 'ops@example.test',
      certificate_path: '/srv/tls/leaf.pem', private_key_path: '/srv/tls/leaf.key' };
    const otherCert = await api(profiles, { ...fields, name: '保留证书', hostname_id: hosts[2].id });
    const otherCmd = await api(presets, { name: '保留命令', command: 'date' });
    const clients = [];
    for (const id of ['juniper', 'cedar']) clients.push(await api('/clients', { id, name: id, email: id + '@example.test',
      vless_uuid: randomUUID(), hy2_auth: randomUUID(), xray_user_stat_identity: randomUUID() }));
    const policy = id => '/clients/' + id + '/traffic-policy';
    await api(policy('cedar'), { quota_bytes: 61, enabled: true, expires_at: null }, 'PATCH');
    const unaffected = () => ({
      hosts: rows('SELECT * FROM hostnames ORDER BY id'), nodes: rows('SELECT * FROM nodes ORDER BY id'),
      providers: rows('SELECT id,name,zone_id,hex(encrypted_token) AS stored,created_at,updated_at FROM dns_providers'),
      clients: rows('SELECT * FROM clients ORDER BY id'), cert: rows('SELECT * FROM certificate_profiles WHERE id=?', otherCert.id),
      command: rows('SELECT * FROM system_command_presets WHERE id=?', otherCmd.id),
      policy: rows("SELECT * FROM client_quota_policies WHERE client_id='cedar'"),
    });
    const before = unaffected();
    page = await browser.newPage({ viewport: { width, height: 900 } });
    page.setDefaultTimeout(6000);
    page.on('request', r => {
      if (r.method() !== 'GET') writes.push([r.method(), new URL(r.url()).pathname.replace('/api/v1', '')]);
    });
    const field = label => page.getByLabel(label, { exact: true });
    const button = name => page.getByRole('button', { name, exact: true });
    const click = name => button(name).click();
    const value = async (label, expected) => assert.equal(await field(label).inputValue(), expected, label);
    const shot = async name => {
      const bounds = await button(name.action).boundingBox();
      assert(bounds && bounds.x >= 0 && bounds.x + bounds.width <= width + 1, 'Save/return action fits viewport');
      const surface = page.locator('dialog[open], .cert-focus, #client-policy').filter({ visible: true }).first();
      await surface.evaluate(element => element.scrollIntoView({ block: 'start' }));
      await page.screenshot({ path: join(dir, name.file + '.png') });
    };
    async function submit(name, route, method) {
      const [res] = await Promise.all([page.waitForResponse(r => r.url() === url + '/api/v1' + route && r.request().method() === method), click(name)]);
      const body = await res.text();
      writeFileSync(join(dir, writes.length + '-receipt.json'), body);
      assert(res.ok(), body);
      return JSON.parse(body).data;
    }

    await page.goto(url + '/certificates');
    await field('筛选节点').selectOption(nodes[1].ID);
    await page.getByText('域名、DNS 与 TLS 设置', { exact: true }).click();
    await click('Cloudflare 服务商');
    await value('Cloudflare 区域 ID', '');
    assert.match(await field('Cloudflare 区域 ID').getAttribute('placeholder'), /^例如：[a-f0-9]{32}$/);
    await value('Cloudflare 令牌', '');
    assert.equal(await field('Cloudflare 令牌').getAttribute('type'), 'password');
    await page.screenshot({ path: join(dir, 'provider-example.png') });
    await click('返回证书清单');
    await page.getByText('域名、DNS 与 TLS 设置', { exact: true }).click();
    await click('主机名');
    await page.getByRole('listitem').filter({ hasText: hosts[2].fqdn }).getByRole('button').click();
    await value('配置名称', hosts[2].fqdn);
    await value('已保存的主机名', hosts[2].id);
    await click('取消');
    await field('筛选节点').selectOption(nodes[0].ID);
    await click('新建证书配置');
    const hostLabel = '已保存的主机名';
    await value('目标节点', nodes[0].ID);
    await value(hostLabel, hosts[0].id);
    await value('配置名称', hosts[0].fqdn);
    await field('目标节点').selectOption(nodes[1].ID);
    await value(hostLabel, '');
    await value('配置名称', '');
    await field(hostLabel).selectOption(hosts[1].id);
    await value('配置名称', hosts[1].fqdn);
    await field('配置名称').fill('');
    await field(hostLabel).selectOption(hosts[2].id);
    await value('配置名称', '');
    await field('配置名称').fill('取消这份草稿');
    await click('取消');
    await click('新建证书配置');
    await value('配置名称', hosts[0].fqdn);
    const name = '自造网站 ' + width;
    await field('配置名称').fill(name);
    await field('目标节点').selectOption(nodes[1].ID);
    await field(hostLabel).selectOption(hosts[1].id);
    await value('配置名称', name);
    for (const [label, v] of Object.entries({ 'CA 目录 URL': fields.ca_directory, '账户邮箱（可选）': fields.account_email,
      '节点证书文件路径': fields.certificate_path, '节点私钥文件路径': fields.private_key_path })) {
      await value(label, '');
      assert(await field(label).getAttribute('placeholder'));
      await field(label).fill(v);
    }
    await shot({ action: '保存证书配置', file: 'certificate-edit' });
    const cert = await submit('保存证书配置', profiles, 'POST');
    await page.reload();
    await page.getByRole('row').filter({ hasText: name }).getByRole('button', { name: '查看与办理' }).click();
    await page.getByText('已保存的证书设置', { exact: true }).click();
    await page.getByText('主机名与 DNS 服务商', { exact: true }).click();
    for (const v of [cert.id, hosts[1].id, nodes[1].ID, provider.id, provider.name, ...Object.values(fields)]) {
      await page.getByText(v, { exact: true }).waitFor();
    }
    await shot({ action: '返回证书清单', file: 'certificate-reopened' });
    const stored = rows('SELECT * FROM certificate_profiles WHERE id=?', cert.id)[0];
    assert.deepEqual(stored, { ...cert, ...fields, name, node_id: nodes[1].ID, hostname_id: hosts[1].id });
    const safe = await api('/cloudflare/providers');
    assert.deepEqual(Object.keys(safe[0]).sort(), ['created_at','has_token','id','name','updated_at','zone_id']);
    assert.deepEqual(safe, [provider]);
    assert.equal(provider.has_token, true);

    const openCommands = async () => { await click('快捷命令与执行'); await value('选择节点', ''); };
    await page.goto(url + '/system');
    await openCommands();
    await click('新建快捷命令');
    for (const label of ['快捷命令名称', '快捷命令文本']) {
      await value(label, '');
      assert(await field(label).getAttribute('placeholder'));
    }
    await field('快捷命令文本').fill('cancel');
    await click('取消');
    await click('新建快捷命令');
    await value('快捷命令文本', '');
    const cmd = { name: '中心时钟', command: 'date -u' };
    await field('快捷命令名称').fill(cmd.name);
    await field('快捷命令文本').fill(cmd.command);
    const created = await submit('保存快捷命令', presets, 'POST');
    const selectCommand = async n => { await page.getByRole('radio', { name: n, exact: true }).check(); };
    await selectCommand(otherCmd.name);
    await click('编辑快捷命令');
    await value('快捷命令文本', otherCmd.command);
    await click('取消');
    await selectCommand(cmd.name);
    assert(await button('载入编辑框').isDisabled());
    await click('编辑快捷命令');
    await value('快捷命令名称', cmd.name);
    await value('快捷命令文本', cmd.command);
    const changed = { name: '两行记录', command: "printf '春天\\n'\ndate -u" };
    await field('快捷命令名称').fill(changed.name);
    await field('快捷命令文本').fill(changed.command);
    await shot({ action: '更新快捷命令', file: 'command-edit' });
    await submit('更新快捷命令', presets + '/' + created.id, 'PUT');
    await page.reload();
    await openCommands();
    await selectCommand(changed.name);
    assert(await button('载入编辑框').isDisabled());
    await click('编辑快捷命令');
    await value('快捷命令名称', changed.name);
    await value('快捷命令文本', changed.command);
    await shot({ action: '取消', file: 'command-reopened' });
    await click('取消');
    const savedCmd = rows('SELECT * FROM system_command_presets WHERE id=?', created.id)[0];
    assert.deepEqual([savedCmd.created_at, savedCmd.name, savedCmd.command], [created.created_at, changed.name, changed.command]);

    const id = clients[0].id;
    const quota = '客户端额度 B（字节）', enabled = '启用客户端额度 B', cycle = '启用 B 自动周期';
    const openPolicy = async () => {
      await click('选择客户端 ' + id);
      await page.getByRole('link', { name: '设置客户端额度 B' }).click();
      await field(quota).waitFor();
    };
    await page.goto(url + '/clients');
    await openPolicy();
    await value(quota, '');
    await value(enabled, '');
    assert(await field(quota).getAttribute('placeholder'));
    await field(quota).fill('123');
    await click('取消修改');
    await page.getByText('此已有客户端尚未配置策略，请显式初建。').waitFor();
    await value(quota, '');
    const exact = '9223372036854775793', first = '2091-03-07T10:11:12.123456789Z';
    await field(quota).fill(exact);
    await field(enabled).selectOption('true');
    await field(cycle).check();
    await value('B 固定间隔秒', '');
    assert(await field('B 固定间隔秒').getAttribute('placeholder'));
    await field('B 首次重置 UTC').fill(first);
    await field('B 自动周期类型').selectOption('weekly');
    await shot({ action: '保存并同步策略', file: 'policy-edit' });
    async function savePolicy() {
      const reply = await submit('保存并同步策略', policy(id), 'PATCH');
      assert.equal(reply.policy.client_id, id);
      assert.deepEqual(reply.sync.nodes, []);
      await page.getByText('中心策略已重新读取。下方同步结果对应本次保存。').waitFor();
    }
    await savePolicy();
    await page.reload();
    await openPolicy();
    await value(quota, exact);
    await value(enabled, 'true');
    await value('B 自动周期类型', 'weekly');
    await value('B 首次重置 UTC', first);
    await field(cycle).uncheck();
    await field(enabled).selectOption('false');
    await savePolicy();
    await page.reload();
    await openPolicy();
    await value(quota, exact);
    await value(enabled, 'false');
    assert.equal(await field(cycle).isChecked(), false);
    await shot({ action: '保存并同步策略', file: 'policy-reopened' });
    const ledger = rows('SELECT client_id,CAST(quota_bytes AS TEXT) AS bytes,enabled,reset_policy FROM client_quota_policies WHERE client_id=?', id);
    assert.deepEqual(ledger, [{ client_id: id, bytes: exact, enabled: 0, reset_policy: null }]);
    assert.deepEqual(unaffected(), before);
    const counts = Object.fromEntries(['tasks','task_logs','node_client_bindings','certificate_profiles','system_command_presets'].map(table =>
      [table, rows('SELECT count(*) AS n FROM ' + table)[0].n]));
    assert.deepEqual(counts, { tasks: 0, task_logs: 0, node_client_bindings: 0, certificate_profiles: 2, system_command_presets: 2 });
    assert.deepEqual(writes, [['POST', profiles], ['POST', presets], ['PUT', presets + '/' + created.id], ['PATCH', policy(id)], ['PATCH', policy(id)]]);
    save('readback.json', { width, certificate: stored, hostname: hosts[1], safeProvider: provider, command: savedCmd, ledger,
      counts, writes, preserved: ['nodes', 'clients', 'hostnames', 'providers', otherCert.id, otherCmd.id, 'cedar'] });
    console.log('PASS', width);
  } catch (error) {
    if (page) writeFileSync(join(dir, 'last-screen.txt'), await page.locator('body').innerText());
    throw error;
  } finally {
    save('browser-writes.json', writes);
    await page?.close();
    db?.close();
    controller.kill('SIGTERM');
    await stopped;
  }
}
try {
  for (const width of [1440, 390]) await run(width);
} finally {
  await browser.close();
}
