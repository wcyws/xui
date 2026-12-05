// Run with a freshly built embedded Controller, Node 22.13+ and playwright-core.
import assert from 'node:assert/strict';
import { spawn } from 'node:child_process';
import { once } from 'node:events';
import { mkdtempSync, mkdirSync, writeFileSync } from 'node:fs';
import { randomBytes, randomUUID } from 'node:crypto';
import { resolve, join } from 'node:path';
import { DatabaseSync } from 'node:sqlite';
import { setTimeout as delay } from 'node:timers/promises';

const { chromium } = await import(process.env.PLAYWRIGHT_MODULE || 'playwright-core');
const [host, port, ...widths] = process.argv.slice(2);
assert(host && port && widths.length, 'Supply the local LAN address, a free port and viewport widths.');
const url = 'http://' + host + ':' + port + '/clients';
mkdirSync('.local', { recursive: true });
const directory = mkdtempSync(resolve('.local/client-form-'));
const database = join(directory, 'controller.db');
const key = join(directory, 'codec');
writeFileSync(key, randomBytes(32).toString('base64'), { mode: 0o600 });
const controller = spawn(resolve('web/xpanel-controller'), [], {
  env: { PATH: process.env.PATH, XUI_CONTROLLER_HTTP_BIND_ADDRESS: host, XUI_CONTROLLER_HTTP_PORT: port,
    XUI_CONTROLLER_SECRET_KEY_FILE: key, XUI_CONTROLLER_DB_PATH: database }, stdio: 'ignore',
});
const stopped = once(controller, 'exit');
let browser;
let db;
try {
  for (let i = 0; i < 100; i++) {
    if (controller.exitCode !== null) throw new Error('Isolated Controller exited during startup');
    if (await fetch(url).then(r => r.ok, () => false)) break;
    await delay(100);
  }
  db = new DatabaseSync(database, { readOnly: true });
  browser = await chromium.launch({ executablePath: process.env.CHROME, args: ['--no-proxy-server'] });
  for (const width of widths.map(Number)) {
    const page = await browser.newPage({ viewport: { width, height: 900 } });
    await page.goto(url);
    assert.equal(await page.evaluate(() => window.isSecureContext), false);
    const list = page.getByRole('region', { name: '已保存客户端列表' });
    const dialog = page.getByRole('dialog', { name: '创建用户' });
    const field = label => dialog.getByLabel(label, { exact: true });
    const technical = ['客户端 ID', 'VLESS UUID', 'HY2 认证', 'Xray 统计标识'];
    const issued = new Set();
    async function open() {
      await list.getByRole('button', { name: '创建用户' }).click();
      const bounds = await dialog.boundingBox();
      assert(bounds && bounds.x >= 0 && bounds.x + bounds.width <= width + 1);
      assert.equal(await field('显示邮箱').inputValue(), '');
      assert.equal(await field('客户端 ID').isVisible(), false);
      const values = await Promise.all(technical.map(label => field(label).inputValue()));
      assert(values.every(value => value.length > 0 && !issued.has(value)) && new Set(values).size === 4);
      for (const value of values) issued.add(value);
      assert(/^[a-f0-9]{8}-[a-f0-9]{4}-4[a-f0-9]{3}-[89ab][a-f0-9]{3}-[a-f0-9]{12}$/.test(values[1]), 'expected UUIDv4');
      return values;
    }
    const rows = () => db.prepare('SELECT count(*) AS n FROM clients').get().n;
    const before = rows();
    await open();
    await dialog.getByRole('button', { name: '取消' }).click();
    assert.equal(rows(), before);
    for (const round of [1, 2]) {
      const defaults = await open();
      const local = 'sample-' + width + '-' + round;
      const email = local + '@example.test';
      await field('显示邮箱').fill(email);
      assert.equal(await field('显示名称').inputValue(), local);
      let name = local;
      if (round === 1) {
        name = '自造用户 ' + width;
        await field('显示名称').fill(name);
        await field('显示邮箱').fill('draft@example.test');
        await field('显示邮箱').fill(email);
        assert.equal(await field('显示名称').inputValue(), name);
      }
      await dialog.getByText('身份与协议设置', { exact: true }).click();
      assert(await field('VLESS UUID').getAttribute('type') === 'password' && await field('HY2 认证').getAttribute('type') === 'password');
      for (const [index, label] of technical.entries()) assert(await field(label).inputValue() === defaults[index]);
      const values = round === 1 ? defaults : [randomUUID(), randomUUID(), randomBytes(16).toString('hex'), randomUUID()];
      if (round === 2) for (const [index, label] of technical.entries()) await field(label).fill(values[index]);
      const [id, vless, hy2, stat] = values;
      const stored = () => db.prepare('SELECT * FROM clients WHERE id = ?').get(id);
      function verifyRow(row, expectedName) {
        assert(row && row.id === id && row.name === expectedName && row.email === email, 'display identity mismatch');
        assert(row.vless_uuid === vless && row.hy2_auth === hy2 && row.xray_user_stat_identity === stat, 'stored auth or stat mismatch');
      }
      assert.equal(rows(), before + round - 1);
      await dialog.getByRole('button', { name: '创建用户' }).click();
      await dialog.waitFor({ state: 'detached' });
      await page.getByText('用户 ' + name + '（' + id + '）已保存到中心，尚未下发到任何节点。').waitFor();
      const original = stored();
      verifyRow(original, name);
      async function reopen() {
        await page.reload();
        await list.getByRole('button', { name: '选择客户端 ' + id, exact: true }).click();
        await page.getByRole('link', { name: '编辑用户身份' }).click();
        const editor = page.getByRole('region', { name: '编辑客户端身份', exact: true });
        assert(await editor.getByLabel('编辑显示邮箱').inputValue() === email);
        await editor.getByText('协议认证', { exact: true }).click();
        for (const [label, value] of [['编辑 VLESS UUID', vless], ['编辑 HY2 认证信息', hy2]]) {
          const auth = editor.getByLabel(label, { exact: true });
          assert(await auth.getAttribute('type') === 'password' && await auth.inputValue() === value, 'masked readback mismatch');
        }
        const visible = await page.locator('body').innerText();
        assert(!visible.includes(vless) && !visible.includes(hy2), 'credential in visible text');
        return editor;
      }
      const editor = await reopen();
      assert(await editor.getByLabel('编辑显示名称').inputValue() === name);
      name += ' 已编辑';
      await editor.getByLabel('编辑显示名称').fill(name);
      await editor.getByRole('button', { name: '保存客户端身份' }).click();
      await editor.getByText('身份已保存到中心。此次保存尚未下发，节点运行状态待核实。').waitFor();
      verifyRow(stored(), name);
      assert.equal(stored().created_at, original.created_at);
      assert(await (await reopen()).getByLabel('编辑显示名称').inputValue() === name);
    }
    await page.close();
    console.log(JSON.stringify({ width, created: rows() - before, edited: 2, httpSecureContext: false,
      cancelWrites: 0, persistedFieldsVerified: 6, directory }));
  }
} finally {
  await browser?.close();
  db?.close();
  controller.kill('SIGTERM');
  await stopped;
}
