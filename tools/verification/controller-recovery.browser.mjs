/** Normal embedded SPA only: actual controls, downloads, multipart and Task reads. */
import assert from 'node:assert/strict';
import fs from 'node:fs/promises';
import path from 'node:path';
import { pathToFileURL } from 'node:url';
import { createHash } from 'node:crypto';

const options = Object.fromEntries(process.argv.slice(2).reduce((pairs, value, index, all) => index % 2 === 0 ? [...pairs, [value.replace(/^--/, ''), all[index + 1]]] : pairs, []));
const { out, base, mode, module: modulePath, chrome } = options;
const input = JSON.parse(await fs.readFile(options.input, 'utf8'));
const oracle = JSON.parse(await fs.readFile(options.oracle, 'utf8'));
const fixture = JSON.parse(await fs.readFile(path.join(out, 'browser-input.json'), 'utf8'));
const { chromium } = await import(pathToFileURL(modulePath));
const browser = await chromium.launch({ executablePath: chrome, headless: true, args: ['--no-sandbox', '--disable-dev-shm-usage'] });
const requests = [], responses = [], pending = [], errors = [];
const save = async (name, value) => fs.writeFile(path.join(out, name), JSON.stringify(value, null, 2) + '\n', { mode: 0o600 });
const page = await browser.newPage({ viewport: { width: 1440, height: 1100 }, acceptDownloads: true });
page.setDefaultTimeout(20000);
page.on('pageerror', error => errors.push(String(error)));
page.on('request', request => { if (request.url().includes('/api/v1/')) requests.push({ at: new Date().toISOString(), method: request.method(), path: new URL(request.url()).pathname }); });
page.on('response', response => {
  if (response.url().includes('/api/v1/')) pending.push((async () => {
    let body;
    try { if (response.headers()['content-type']?.includes('json')) body = await response.json(); } catch { /* a disconnected response remains recorded */ }
    responses.push({ at: new Date().toISOString(), method: response.request().method(), path: new URL(response.url()).pathname, status: response.status(), body });
  })());
});
const capture = async label => {
  await fs.writeFile(path.join(out, `browser-${mode}-${label}.txt`), await page.locator('main').innerText(), { mode: 0o600 });
  await page.screenshot({ path: path.join(out, `browser-${mode}-${label}.png`), fullPage: true });
};
const action = async (method, suffix, click) => {
  const response = page.waitForResponse(r => r.request().method() === method && new URL(r.url()).pathname === suffix);
  await click();
  const r = await response;
  const body = await r.json();
  assert.equal(body.ok, true, JSON.stringify(body));
  return body.data;
};
const openClient = async () => {
  await page.goto(base + '/clients');
  await page.getByLabel('Exact Client ID', { exact: true }).fill(fixture.client_id);
  await action('GET', '/api/v1/clients/' + fixture.client_id, () => page.getByRole('button', { name: 'Read identity', exact: true }).click());
  await page.getByLabel('Edit display name', { exact: true }).waitFor();
};
try {
  if (mode === 'identities') {
    await page.goto(base + '/system');
    await page.getByText('No nodes registered.', { exact: true }).waitFor();
    assert.equal(await page.getByRole('button', { name: '下载 Controller 备份包', exact: true }).isEnabled(), true);
    await capture('no-node-controller-available');
    await page.goto(base + '/nodes');
    const onboarding = page.getByRole('region', { name: 'Node 添加与管理', exact: true });
    await onboarding.locator('summary').filter({ hasText: /^创建凭据$/ }).click();
    await onboarding.getByLabel('凭据名称', { exact: true }).fill(input.credential_name);
    await onboarding.getByLabel('凭据类型', { exact: true }).selectOption('private_key');
    await onboarding.getByLabel('SSH 用户名', { exact: true }).fill('root');
    await onboarding.getByLabel('SSH secret', { exact: true }).fill(await fs.readFile(fixture.ssh_key_file, 'utf8'));
    const credential = await action('POST', '/api/v1/credentials', () => onboarding.getByRole('button', { name: '保存新凭据', exact: true }).click());
    await onboarding.getByLabel('SSH 凭据', { exact: true }).selectOption(credential.id);
    await onboarding.getByLabel('Node 名称', { exact: true }).fill(input.node_alias);
    await onboarding.getByLabel('SSH 地址', { exact: true }).fill(fixture.node_host);
    await onboarding.getByLabel('SSH 端口', { exact: true }).fill(String(input.remote_ssh_port));
    const node = await action('POST', '/api/v1/nodes', () => onboarding.getByRole('button', { name: '创建 Node', exact: true }).click());
    await page.goto(base + '/clients');
    const form = page.getByRole('form', { name: 'Create identity', exact: true });
    for (const [label, value] of Object.entries({ 'Client ID': fixture.client_id, 'Display name': input.client_name, 'Display email': fixture.client_id + '@proof.test', 'VLESS UUID': fixture.client_uuid, 'HY2 auth': fixture.hy2_auth, 'Xray stat identity': fixture.client_id + '@stats.test' })) await form.getByLabel(label, { exact: true }).fill(value);
    const client = await action('POST', '/api/v1/clients', () => form.getByRole('button', { name: 'Create identity', exact: true }).click());
    await save('browser-created.json', { node_id: node.ID, credential_id: credential.id, client_id: client.id });
    await capture('saved-identity');
  } else if (mode === 'configuration') {
    await page.goto(base + '/nodes/' + fixture.node_id + '/xray');
    for (const group of ['inbounds', 'outbounds', 'core', 'raw_patch']) await page.getByRole('textbox', { name: group, exact: true }).fill(JSON.stringify(fixture.draft[group]));
    await action('PATCH', '/api/v1/nodes/' + fixture.node_id + '/draft', () => page.getByRole('button', { name: 'Save Draft', exact: true }).click());
    await capture('saved-draft');
    await openClient();
    await page.getByLabel('Saved Node', { exact: true }).selectOption(fixture.node_id);
    await page.getByLabel('Inbound recovery-inbound', { exact: true }).check();
    await page.getByLabel('Binding enabled', { exact: true }).selectOption('true');
    await action('POST', '/api/v1/clients/' + fixture.client_id + '/assign', () => page.getByRole('button', { name: 'Save Binding', exact: true }).click());
    const policy = page.getByRole('region', { name: 'Client B 策略', exact: true });
    await policy.getByLabel('B quota bytes', { exact: true }).fill(input.quota_bytes);
    await policy.getByLabel('B enabled', { exact: true }).selectOption('true');
    await policy.getByLabel('启用 B 固定自动周期', { exact: true }).check();
    await policy.getByLabel('B 首次重置 UTC', { exact: true }).fill(fixture.fixed_policy.first_reset_at);
    await policy.getByLabel('B 固定间隔秒', { exact: true }).fill(input.fixed_interval_seconds);
    await action('PATCH', '/api/v1/clients/' + fixture.client_id + '/traffic-policy', () => policy.getByRole('button', { name: '保存并同步策略', exact: true }).click());
    await capture('saved-binding-policy');
    await page.goto(base + '/certificates');
    await page.getByLabel('Provider name', { exact: true }).fill(input.controller_name);
    await page.getByLabel('Cloudflare zone ID', { exact: true }).fill(fixture.cf_zone);
    await page.getByLabel('Cloudflare token', { exact: true }).fill(fixture.cf_token);
    await action('POST', '/api/v1/cloudflare/providers', () => page.getByRole('button', { name: 'Save provider', exact: true }).click());
    await capture('saved-encrypted-provider');
  } else if (mode === 'export') {
    await page.goto(base + '/system');
    const downloadPromise = page.waitForEvent('download');
    await page.getByRole('button', { name: '下载 Controller 备份包', exact: true }).click();
    const download = await downloadPromise;
    const packagePath = path.join(out, 'original-download.tar.gz');
    await download.saveAs(packagePath);
    assert.equal(await download.failure(), null);
    const bytes = await fs.readFile(packagePath);
    await save('download-sha256.json', { path: packagePath, suggested_filename: download.suggestedFilename(), bytes: bytes.length, sha256: createHash('sha256').update(bytes).digest('hex'), source: 'normal System download control / original response bytes' });
    await capture('original-download');
  } else if (mode === 'mutate') {
    await openClient();
    await page.getByLabel('Edit display name', { exact: true }).fill(input.client_after);
    await action('PATCH', '/api/v1/clients/' + fixture.client_id, () => page.getByRole('button', { name: 'Save Client identity', exact: true }).click());
    await action('POST', '/api/v1/clients/' + fixture.client_id + '/traffic/reset', () => page.getByRole('button', { name: '重置 B 本周期', exact: true }).click()).then(task => save('browser-manual-reset-admission.json', task));
    // The Python coordinator waits for this original Task's actual terminal
    // result before disabling B. No second reset is submitted.
    await capture('post-backup-manual-reset');
  } else if (mode === 'disable') {
    await openClient();
    // A future plan still acquires the original B write lock every second.
    // Explicitly close this post-backup center plan through the normal UI;
    // R1-A must restore the original downloaded future plan unchanged.
    assert.equal(await page.getByLabel('启用 B 固定自动周期', { exact: true }).isChecked(), true);
    await page.getByLabel('启用 B 固定自动周期', { exact: true }).uncheck();
    await page.getByLabel('B enabled', { exact: true }).selectOption('false');
    await action('PATCH', '/api/v1/clients/' + fixture.client_id + '/traffic-policy', () => page.getByRole('button', { name: '保存并同步策略', exact: true }).click());
    await capture('post-backup-disabled');
  } else if (mode === 'preview') {
    await page.goto(base + '/system');
    await page.getByLabel('选择原 Controller 备份包', { exact: true }).setInputFiles(path.join(out, 'original-download.tar.gz'));
    await action('POST', '/api/v1/restore/controller/preview', () => page.getByRole('button', { name: '预检备份包', exact: true }).click());
    await page.getByRole('button', { name: '核对恢复影响', exact: true }).click();
    await page.getByRole('dialog', { name: '确认恢复 Controller', exact: true }).waitFor();
    await capture('r1-confirmation');
    await page.getByRole('button', { name: '取消', exact: true }).click();
    assert.equal(requests.some(r => r.path === '/api/v1/restore/controller'), false, 'preview/cancel must not import');
  } else if (mode === 'restore') {
    await page.goto(base + '/system');
    await page.getByLabel('选择原 Controller 备份包', { exact: true }).setInputFiles(path.join(out, 'original-download.tar.gz'));
    await action('POST', '/api/v1/restore/controller/preview', () => page.getByRole('button', { name: '预检备份包', exact: true }).click());
    await page.getByRole('button', { name: '核对恢复影响', exact: true }).click();
    if (fixture.coordinated_restore) {
      await save('browser-restore-ready.json', { at: new Date().toISOString() });
      const deadline = Date.now() + 60000;
      while (true) {
        try { await fs.access(path.join(out, 'browser-restore-release.json')); break; } catch { /* bounded external observation coordination */ }
        if (Date.now() > deadline) throw new Error('original holder observation did not release confirmation');
        await page.waitForTimeout(25);
      }
    }
    const admitted = await action('POST', '/api/v1/restore/controller', () => page.getByRole('button', { name: '确认恢复 Controller', exact: true }).click());
    await save('restore-admission.json', { ok: true, data: admitted });
    let terminal;
    const deadline = Date.now() + 60000;
    while (Date.now() < deadline) {
      await page.waitForTimeout(300);
      const response = page.waitForResponse(r => new URL(r.url()).pathname === '/api/v1/tasks/' + admitted.id, { timeout: 3000 }).catch(() => null);
      await page.getByRole('button', { name: '回读原恢复任务', exact: true }).click();
      const r = await response;
      if (r?.ok()) {
        const body = await r.json();
        if (body.ok && !['queued', 'running'].includes(body.data.status)) { terminal = body.data; break; }
      }
    }
    assert.ok(terminal, 'same original Task must remain readable after replacement');
    assert.equal(terminal.id, admitted.id); assert.equal(terminal.created_at, admitted.created_at);
    assert.equal(Object.keys(terminal).length, 9);
    await save('browser-terminal-task.json', terminal);
    await capture('same-task-terminal');
    assert.equal(requests.filter(r => r.path === '/api/v1/restore/controller').length, 1, 'no automatic mutation retry');
  } else if (mode === 'inspect') {
    await openClient();
    assert.equal(await page.getByLabel('Edit display name', { exact: true }).inputValue(), oracle.expected_restored_literals.client_name);
    assert.equal(await page.getByLabel('B quota bytes', { exact: true }).inputValue(), oracle.expected_restored_literals.quota_bytes);
    assert.equal(await page.getByLabel('B enabled', { exact: true }).inputValue(), 'true');
    assert.equal(await page.getByLabel('B 固定间隔秒', { exact: true }).inputValue(), oracle.expected_restored_literals.fixed_interval_seconds);
    await page.getByLabel('Saved Node', { exact: true }).selectOption(fixture.node_id);
    assert.equal(await page.getByLabel('Inbound recovery-inbound', { exact: true }).isChecked(), true);
    assert.equal(await page.getByLabel('Binding enabled', { exact: true }).inputValue(), 'true');
    await capture('fresh-browser-restored-client-policy-binding');
    await page.goto(base + '/nodes/' + fixture.node_id + '/xray');
    assert.match(await page.getByRole('textbox', { name: 'inbounds', exact: true }).inputValue(), new RegExp(oracle.expected_restored_literals.inbound_tag));
    assert.match(await page.getByRole('textbox', { name: 'outbounds', exact: true }).inputValue(), new RegExp(oracle.expected_restored_literals.outbound_tag));
    await capture('fresh-browser-restored-draft');
    await page.goto(base + '/nodes');
    const onboarding = page.getByRole('region', { name: 'Node 添加与管理', exact: true });
    await onboarding.getByLabel('SSH 凭据', { exact: true }).selectOption(fixture.credential_id);
    assert.match(await onboarding.getByLabel('SSH 凭据', { exact: true }).locator('option:checked').innerText(), new RegExp(oracle.expected_restored_literals.credential_name));
    const row = page.locator('.node-table tr').filter({ hasText: fixture.node_id });
    await row.waitFor();
    assert.equal(await row.locator('td').nth(4).innerText(), oracle.expected_restored_literals.node_alias);
    await capture('fresh-browser-restored-node-credential');
    await page.goto(base + '/certificates');
    await page.getByText(input.controller_name + ' · zone', { exact: false }).waitFor();
    await capture('fresh-browser-encrypted-provider');
  } else throw new Error('Unknown browser mode: ' + mode);
  assert.deepEqual(errors, []);
} finally {
  await Promise.allSettled(pending);
  await save(`browser-${mode}-requests.json`, requests);
  await save(`browser-${mode}-http.json`, responses);
  await save(`browser-${mode}-errors.json`, errors);
  await browser.close();
}
