/** Actual embedded SPA controls and original HTTP responses; no route mocks. */
import assert from 'node:assert/strict';
import fs from 'node:fs/promises';
import path from 'node:path';
import { createHash } from 'node:crypto';
import { pathToFileURL } from 'node:url';

const options = Object.fromEntries(process.argv.slice(2).reduce((pairs, value, index, all) => index % 2 === 0 ? [...pairs, [value.replace(/^--/, ''), all[index + 1]]] : pairs, []));
const input = JSON.parse(await fs.readFile(options.input, 'utf8'));
const oracle = JSON.parse(await fs.readFile(options.oracle, 'utf8'));
assert.equal(input.scenario, oracle.scenario);
const { out, base, mode } = options;
const fixture = JSON.parse(await fs.readFile(path.join(out, 'materialized-input.json'), 'utf8'));
const { chromium } = await import(pathToFileURL(options.module));
const browser = await chromium.launch({ executablePath: options.chrome, headless: true, args: ['--no-sandbox', '--disable-dev-shm-usage'] });
const page = await browser.newPage({ viewport: { width: 1440, height: 1100 }, acceptDownloads: true });
page.setDefaultTimeout(20000);
const requests = [], responses = [], pending = [], errors = [];
const save = (name, value) => fs.writeFile(path.join(out, name), JSON.stringify(value, null, 2) + '\n', { mode: 0o600 });
const digest = value => createHash('sha256').update(value).digest('hex');
page.on('pageerror', error => errors.push(String(error)));
page.on('request', request => {
  if (!request.url().includes('/api/v1/')) return;
  const row = { method: request.method(), path: new URL(request.url()).pathname };
  if (row.method === 'POST' && row.path.includes('/restore')) {
    const body = request.postDataBuffer();
    if (body) {
      const offset = body.indexOf('\r\n\r\n') + 4;
      pending.push((async () => {
        const file = await fs.readFile(path.join(out, 'original-download.tar.gz'));
        assert.equal(digest(body.subarray(offset, offset + file.length)), digest(file), 'preview and confirmation must send the same original file bytes');
        row.original_file_sha256 = digest(file);
      })());
    }
  }
  requests.push(row);
});
page.on('response', response => {
  if (!response.url().includes('/api/v1/')) return;
  pending.push((async () => {
    let body;
    try { if (response.headers()['content-type']?.includes('json')) body = await response.json(); } catch { /* retain missing response as unknown */ }
    responses.push({ method: response.request().method(), path: new URL(response.url()).pathname, status: response.status(), body });
  })());
});
const nodePath = '/api/v1/nodes/' + fixture.node_id;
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
  assert.equal(body.ok, true, JSON.stringify(body));
  return body.data;
};
try {
  await page.goto(base + '/system');
  await page.getByLabel('Select a node', { exact: true }).selectOption(fixture.node_id);
  const panel = page.getByRole('region', { name: 'Node 备份与恢复', exact: true });
  await panel.getByText(fixture.node_id, { exact: false }).first().waitFor();
  if (mode === 'export') {
    const downloadEvent = page.waitForEvent('download', { timeout: 300000 });
    await panel.getByRole('button', { name: '下载 Node 备份包', exact: true }).click();
    const download = await downloadEvent;
    const file = path.join(out, 'original-download.tar.gz');
    await download.saveAs(file); assert.equal(await download.failure(), null);
    await fs.chmod(file, 0o600);
    const bytes = await fs.readFile(file);
    await save('browser-original-download.json', { path: file, bytes: bytes.length, sha256: digest(bytes), suggested_filename: download.suggestedFilename() });
    await capture('downloaded');
  } else if (mode === 'preview-cancel' || mode === 'restore') {
    await panel.getByLabel('选择原 Node 备份包', { exact: true }).setInputFiles(path.join(out, 'original-download.tar.gz'));
    const preview = await action('POST', nodePath + '/restore/preview', () => panel.getByRole('button', { name: '预检 Node 备份包', exact: true }).click());
    assert.equal(preview.target_node_id, fixture.node_id); assert.equal(preview.compatible, true);
    await panel.getByRole('button', { name: '核对 Node 恢复影响', exact: true }).click();
    const dialog = panel.getByRole('dialog', { name: '确认恢复 Node', exact: true });
    await dialog.waitFor();
    assert.equal(await dialog.getByRole('button', { name: '确认恢复 Node', exact: true }).isEnabled(), false);
    await capture('confirmation');
    if (mode === 'preview-cancel') {
      await dialog.getByRole('button', { name: '取消', exact: true }).click();
      assert.equal(requests.filter(r => r.method === 'POST' && r.path === nodePath + '/restore').length, 0);
      await capture('cancelled-zero-import');
    } else {
      await dialog.getByLabel('已核对目标准备，并停用将被替代的旧实例', { exact: true }).check();
      const accepted = await action('POST', nodePath + '/restore', () => dialog.getByRole('button', { name: '确认恢复 Node', exact: true }).click(), 202);
      await save('browser-same-node-admission.json', accepted);
      let terminal;
      const deadline = Date.now() + 90000;
      while (Date.now() < deadline) {
        const value = await action('GET', '/api/v1/tasks/' + accepted.id, () => panel.getByRole('button', { name: '回读原 Node 恢复任务', exact: true }).click());
        assert.equal(value.id, accepted.id); assert.equal(value.node_id, fixture.node_id); assert.equal(value.created_at, accepted.created_at);
        if (!['queued', 'running'].includes(value.status)) { terminal = value; break; }
        await page.waitForTimeout(300);
      }
      assert.ok(terminal, 'the same original Task must become readable');
      assert.equal(terminal.status, 'succeeded'); assert.equal(terminal.payload.outcome, 'complete');
      await save('browser-same-node-terminal.json', terminal);
      const receipt = await action('GET', nodePath + '/restore/' + accepted.id + '/state', () => panel.getByRole('button', { name: '只读核对此次 Node 恢复', exact: true }).click());
      assert.equal(receipt.restore_id, accepted.id); assert.equal(receipt.package_sha256, preview.package_sha256); assert.equal(receipt.outcome, 'complete');
      assert.equal(requests.filter(r => r.method === 'POST' && r.path === nodePath + '/restore').length, 1);
      await capture('same-task-and-actual-state');
    }
  } else throw new Error('unknown normal browser mode');
  await Promise.all(pending); assert.deepEqual(errors, []);
  await save('browser-' + mode + '-result.json', { passed: true, errors, requests, responses, fresh_browser_context: true });
} finally {
  await save('browser-' + mode + '-requests.json', requests);
  await browser.close();
}
