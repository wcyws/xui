import assert from 'node:assert/strict';
import fs from 'node:fs/promises';
import path from 'node:path';
import { pathToFileURL } from 'node:url';

const [root, base, action, label] = process.argv.slice(2);
const { chromium } = await import(pathToFileURL(process.env.NETWORK_TUNING_PLAYWRIGHT).href);
const input = JSON.parse(await fs.readFile(path.join(root, 'input.json'), 'utf8'));
const browser = await chromium.launch({ executablePath: process.env.NETWORK_TUNING_CHROMIUM, headless: true, args: ['--no-sandbox'] });
const page = await browser.newPage();
const requests = [];
const writes = [];
page.on('request', request => {
  requests.push({ method: request.method(), url: request.url(), body: request.postData() });
  if (request.method() === 'POST') writes.push(request.url());
});
const save = async (name, data) => fs.writeFile(path.join(root, `${label}-${name}.json`), JSON.stringify(data, null, 2) + '\n');
try {
  if (action === 'cancel' || action === 'submit') {
    await page.goto(`${base}/system`);
    await page.locator('#system-node').selectOption(input.node_id);
    const selection = page.locator('#network-tuning-preset');
    await selection.waitFor();
    assert.equal(await selection.inputValue(), '');
    await selection.selectOption(input.preset);
    await page.getByRole('button', { name: '核对网络调优与影响', exact: true }).click();
    const dialog = page.getByRole('dialog', { name: '确认网络调优', exact: true });
    const text = await dialog.textContent();
    for (const value of [input.node_id, input.node_alias, '10.1.2.22:22', input.persistence_path, '实际权限', '部分生效', '不保证重启后生效', '0x1', '0x2']) assert.ok(text.includes(value), value);
    assert.equal(await dialog.locator('pre').textContent(), Object.entries(input.expected_settings).map(([key, value]) => `${key} = ${value}`).join('\n'));
    await fs.writeFile(path.join(root, `${label}-${action}-review.html`), await page.content());
    if (action === 'cancel') {
      await dialog.getByRole('button', { name: '取消', exact: true }).click();
      assert.equal(writes.length, 0);
    } else {
      const responsePromise = page.waitForResponse(response => response.request().method() === 'POST' && response.url().endsWith('/system/tuning'));
      await dialog.getByRole('button', { name: '确认网络调优', exact: true }).click();
      const response = await responsePromise;
      const body = await response.json();
      await save('accepted', body);
      await save('response', { status: response.status(), headers: response.headers(), body });
      assert.equal(response.status(), 202);
      assert.equal(response.headers()['cache-control'], 'no-store');
      assert.equal(body.ok, true); assert.ok(body.request_id);
      assert.equal(Object.keys(body.data).length, 9);
      assert.equal(body.data.node_id, input.node_id);
      assert.equal(body.data.kind, 'node.network.tuning');
      assert.equal(body.data.status, 'queued'); assert.equal(body.data.phase, ''); assert.equal(body.data.progress, 0);
      assert.equal(body.data.payload.preset, input.preset);
      assert.deepEqual(body.data.payload.settings, input.expected_settings);
      assert.equal(body.data.payload.outcome, 'queued'); assert.deepEqual(body.data.payload.stages, []);
      await page.getByRole('link', { name: `查看原网络调优任务 ${body.data.id}`, exact: true }).waitFor();
      assert.equal(writes.length, 1);
      assert.deepEqual(JSON.parse(requests.find(r => r.method === 'POST').body), { preset: input.preset });
    }
    await fs.writeFile(path.join(root, `${label}-${action}-dom.html`), await page.content());
  } else if (action === 'read') {
    const accepted = JSON.parse(await fs.readFile(path.join(root, `${label}-accepted.json`), 'utf8'));
    const id = accepted.data.id;
    await page.goto(`${base}/tasks?task_id=${encodeURIComponent(id)}`);
    await page.locator('.task-payload').waitFor();
    await page.waitForFunction(() => document.querySelector('.task-log-panel')?.textContent.includes('Subscription closed.'));
    const logs = await page.locator('.task-logs li').evaluateAll(items => items.map(item => ({
      sequence: item.dataset.sequence,
      stream: item.querySelector('.task-log-meta span:nth-of-type(2)').textContent,
      source: item.querySelector('.task-log-meta span:nth-of-type(3)').textContent,
      message: item.querySelector('pre').textContent,
    })));
    const payload = JSON.parse(await page.locator('.task-payload').textContent());
    await save('tasks-dom', { id, payload, logs });
    await fs.writeFile(path.join(root, `${label}-tasks-dom.html`), await page.content());
    assert.equal(writes.length, 0);
    assert.ok(requests.some(r => r.url.includes(`/tasks/${encodeURIComponent(id)}/events`)));
  } else throw new Error('unknown browser action');
  await save(`${action}-http`, requests);
} finally {
  await browser.close();
}
