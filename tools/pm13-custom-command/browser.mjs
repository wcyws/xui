import assert from 'node:assert/strict';
import fs from 'node:fs/promises';
import path from 'node:path';
import { pathToFileURL } from 'node:url';

const [root, base, action, caseId] = process.argv.slice(2);
const { chromium } = await import(pathToFileURL(process.env.CUSTOM_COMMAND_PLAYWRIGHT).href);
const manifest = JSON.parse(await fs.readFile(path.join(root, 'input.json'), 'utf8'));
const browser = await chromium.launch({ executablePath: process.env.CUSTOM_COMMAND_CHROMIUM, headless: true, args: ['--no-sandbox'] });
const page = await browser.newPage();
const requests = [];
const responses = [];
page.on('request', request => {
  if (request.method() === 'POST') requests.push({ url: request.url(), body: request.postData() });
});
page.on('response', async response => {
  if (response.request().method() === 'POST' && response.url().endsWith('/commands')) {
    responses.push({ status: response.status(), headers: response.headers(), body: await response.json() });
  }
});
try {
  if (action === 'submit' || action === 'cancel') {
    const input = manifest.cases.find(c => c.id === caseId);
    assert.ok(input);
    await page.goto(`${base}/system`);
    await page.locator('#system-node').selectOption('custom-command-proof-node');
    await page.locator('#custom-command-text').waitFor();
    assert.equal(await page.locator('#custom-command-text').inputValue(), '');
    await page.locator('#custom-command-text').fill(input.command);
    await page.getByRole('button', { name: '核对命令与影响', exact: true }).click();
    const dialog = page.getByRole('dialog', { name: '确认执行命令' });
    assert.equal(await dialog.locator('pre').textContent(), input.command);
    assert.ok((await dialog.textContent()).includes(manifest.node_alias));
    await fs.writeFile(path.join(root, `${caseId}-${action}-review.html`), await page.content());
    if (action === 'cancel') {
      await dialog.getByRole('button', { name: '取消', exact: true }).click();
      assert.equal(requests.length, 0);
    } else {
      const accepted = page.waitForResponse(r => r.request().method() === 'POST' && r.url().endsWith('/commands'));
      await dialog.getByRole('button', { name: '确认执行命令', exact: true }).click();
      const response = await accepted;
      const envelope = await response.json();
      assert.equal(response.status(), 202);
      assert.equal(response.headers()['cache-control'], 'no-store');
      assert.ok(envelope.request_id);
      assert.equal(Object.keys(envelope.data).length, 9);
      assert.equal(envelope.data.kind, 'node.custom.command');
      assert.equal(envelope.data.node_id, 'custom-command-proof-node');
      assert.equal(envelope.data.status, 'queued');
      assert.equal(envelope.data.payload.command, input.command);
      const link = page.getByRole('link', { name: '查看原命令任务', exact: true });
      assert.equal(await link.getAttribute('href'), `/tasks?task_id=${encodeURIComponent(envelope.data.id)}`);
      assert.equal(requests.filter(r => r.url.endsWith('/commands')).length, 1);
      await fs.writeFile(path.join(root, `${caseId}-accepted.json`), JSON.stringify(envelope, null, 2));
    }
    await fs.writeFile(path.join(root, `${caseId}-${action}-dom.html`), await page.content());
  } else if (action === 'read') {
    const accepted = JSON.parse(await fs.readFile(path.join(root, `${caseId}-accepted.json`), 'utf8'));
    const id = accepted.data.id;
    await page.goto(`${base}/tasks?task_id=${encodeURIComponent(id)}`);
    await page.locator('.task-payload').waitFor();
    await page.waitForFunction(() => document.querySelector('.task-payload')?.textContent.includes('"outcome": "unknown"') || document.querySelector('.task-log-panel')?.textContent.includes('Subscription closed.'));
    // A new browser opens the unchanged original Task consumer, which obtains
    // its current row and logs through independent GET/SSE.
    await page.waitForFunction(() => document.querySelector('.task-log-panel')?.textContent.includes('Subscription closed.'));
    const logs = await page.locator('.task-logs li').evaluateAll(items => items.map(item => ({
      sequence: item.dataset.sequence,
      stream: item.querySelector('.task-log-meta span:nth-of-type(2)').textContent,
      source: item.querySelector('.task-log-meta span:nth-of-type(3)').textContent,
      message: item.querySelector('pre').textContent,
    })));
    const payload = JSON.parse(await page.locator('.task-payload').textContent());
    assert.equal(requests.length, 0);
    await fs.writeFile(path.join(root, `${caseId}-tasks-dom.html`), await page.content());
    await fs.writeFile(path.join(root, `${caseId}-tasks-dom.json`), JSON.stringify({ id, payload, logs }, null, 2));
  } else throw new Error('unknown action');
  await fs.writeFile(path.join(root, `${caseId}-${action}-http.json`), JSON.stringify({ requests, responses }, null, 2));
} finally {
  await browser.close();
}
