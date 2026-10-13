import assert from 'node:assert/strict';
import fs from 'node:fs/promises';
import path from 'node:path';
import { pathToFileURL } from 'node:url';

const [root, base, action, label] = process.argv.slice(2);
const { chromium } = await import(pathToFileURL(process.env.PROVIDER_CLEANUP_PLAYWRIGHT).href);
const input = JSON.parse(await fs.readFile(path.join(root, 'input.json'), 'utf8'));
const selection = label.startsWith('partial') ? { services: [input.failure_service], packages: [{ name: input.failure_package, architecture: input.architecture }] }
  : label.startsWith('unknown') ? { services: [input.unknown_service], packages: [] }
  : { services: [input.success_service], packages: [input.success_package, ...(action === 'blocked' ? [] : [input.dependent_package])].map(name => ({ name, architecture: input.architecture })) };
const browser = await chromium.launch({ executablePath: process.env.PROVIDER_CLEANUP_CHROMIUM, headless: true, args: ['--no-sandbox'] });
const page = await browser.newPage();
const requests = [];
page.on('request', request => requests.push({ method: request.method(), url: request.url(), body: request.postData() }));
const save = (name, data) => fs.writeFile(path.join(root, `${label}-${name}.json`), JSON.stringify(data, null, 2) + '\n');
try {
  if (['blocked', 'cancel', 'submit'].includes(action)) {
    await page.goto(`${base}/system`);
    await page.locator('#system-node').selectOption(input.node_id);
    const services = page.locator('#provider-cleanup-services');
    const packages = page.locator('#provider-cleanup-packages');
    await services.waitFor();
    assert.equal(await services.inputValue(), ''); assert.equal(await packages.inputValue(), '');
    await services.fill(selection.services.join('\n'));
    await packages.fill(selection.packages.map(p => `${p.name}:${p.architecture}`).join('\n'));
    const preparation = page.waitForResponse(response => response.request().method() === 'GET' && response.url().includes('/system/services/remove?'));
    await page.getByRole('button', { name: '准备清理与读取影响', exact: true }).click();
    const response = await preparation;
    const planEnvelope = await response.json();
    await save(`${action}-prepare-response`, { status: response.status(), headers: response.headers(), body: planEnvelope });
    assert.equal(response.status(), 200, JSON.stringify(planEnvelope));
    assert.equal(planEnvelope.ok, true);
    assert.equal(planEnvelope.data.node_id, input.node_id);
    assert.deepEqual(planEnvelope.data.selection, selection);
    const plan = planEnvelope.data;
    await page.locator('.cleanup-plan').waitFor();
    assert.equal(requests.filter(r => r.method === 'POST').length, 0);
    if (action === 'blocked') {
      assert.equal(plan.status, 'blocked'); assert.equal(plan.snapshot, null);
      assert.ok(plan.apt_actions.some(a => a.name === input.dependent_package && a.action === 'remove'));
      assert.ok(plan.reasons.some(reason => reason.includes(input.dependent_package)));
      assert.equal(await page.getByRole('button', { name: '核对清理与影响', exact: true }).isDisabled(), true);
    } else {
      assert.equal(plan.status, 'ready', JSON.stringify(plan));
      assert.equal(plan.before.complete, true);
      if (selection.packages.length) {
        assert.equal(plan.before.services[0].provided_by.name, selection.packages[0].name);
        assert.equal(plan.before.services[0].unit_file_exists, true);
      }
      await page.getByRole('button', { name: '核对清理与影响', exact: true }).click();
      const dialog = page.getByRole('dialog', { name: '确认停止与卸载', exact: true });
      const text = await dialog.textContent();
      for (const token of [input.node_id, input.node_alias, '10.1.2.22:22', '实际权限', 'root', '保留配置', '不禁止自启', '部分改变', '未知', ...selection.services, ...selection.packages.map(p => p.name)]) assert.ok(text.includes(token), token);
      await fs.writeFile(path.join(root, `${label}-${action}-review.html`), await page.content());
      if (action === 'cancel') {
        await dialog.getByRole('button', { name: '取消', exact: true }).click();
        assert.equal(await page.getByRole('dialog').count(), 0);
        assert.equal(await page.locator('.cleanup-plan').count(), 0);
        assert.equal(requests.filter(r => r.method === 'POST').length, 0);
      } else {
        const accepted = page.waitForResponse(response => response.request().method() === 'POST' && response.url().endsWith('/system/services/remove'));
        await dialog.getByRole('button', { name: '确认停止与卸载', exact: true }).click();
        const response = await accepted;
        const body = await response.json();
        await save('accepted', body);
        await save('response', { status: response.status(), headers: response.headers(), body });
        assert.equal(response.status(), 202); assert.equal(response.headers()['cache-control'], 'no-store');
        assert.equal(body.ok, true); assert.ok(body.request_id);
        assert.equal(Object.keys(body.data).length, 9); assert.equal(body.data.node_id, input.node_id);
        assert.equal(body.data.kind, 'node.provider.cleanup'); assert.equal(body.data.status, 'queued');
        assert.equal(body.data.phase, ''); assert.equal(body.data.progress, 0);
        assert.deepEqual(body.data.payload.selection, selection); assert.equal(body.data.payload.snapshot, plan.snapshot);
        assert.deepEqual(body.data.payload.stages, []);
        await page.getByRole('link', { name: `查看原清理任务 ${body.data.id}`, exact: true }).waitFor();
        assert.equal(requests.filter(r => r.method === 'POST').length, 1);
        assert.deepEqual(JSON.parse(requests.find(r => r.method === 'POST').body), { ...selection, snapshot: plan.snapshot });
      }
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
      created_at: item.querySelector('.task-log-meta time').textContent,
    })));
    const payload = JSON.parse(await page.locator('.task-payload').textContent());
    await save('tasks-dom', { id, payload, logs });
    await fs.writeFile(path.join(root, `${label}-tasks-dom.html`), await page.content());
    assert.equal(requests.filter(r => r.method === 'POST').length, 0);
    assert.ok(requests.some(r => r.url.includes(`/tasks/${encodeURIComponent(id)}/events`)));
  } else throw new Error('unknown browser action');
  await save(`${action}-http`, requests);
} finally {
  await browser.close();
}
