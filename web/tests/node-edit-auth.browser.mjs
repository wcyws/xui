import assert from 'node:assert/strict';
import { pathToFileURL } from 'node:url';

const [base, module, node, password, fingerprint] = process.argv.slice(2);
assert.equal(new URL(base).hostname, '127.0.0.1');
const { chromium } = await import(pathToFileURL(module));
const browser = await chromium.launch({ headless: true });
try {
  const page = await browser.newPage();
  const mutations = [];
  page.on('request', r => {
    if (['POST', 'PATCH'].includes(r.method())) mutations.push({ path: new URL(r.url()).pathname, method: r.method(), body: r.postDataJSON() });
  });
  await page.goto(base + '/nodes');
  await page.getByLabel('选择管理节点').selectOption(node);
  const click = name => page.getByRole('button', { name, exact: true }).click();
  await click('编辑此节点');
  await page.getByLabel('编辑 SSH 地址').fill('127.0.0.1');
  await click('保存节点修改');
  await page.getByText('节点已持久保存：' + node, { exact: true }).waitFor();
  const input = page.getByLabel('本次登录密码（可选）');
  await input.fill(password);
  await click('复核 SSH 认证');
  const challenge = page.getByRole('region', { name: 'SSH 信任确认' });
  await challenge.getByText(fingerprint, { exact: true }).first().waitFor();
  await click('确认此主机密钥');
  await page.getByText('信任已保存，请再次测试 SSH', { exact: true }).waitFor();
  assert.equal(await input.inputValue(), '');
  assert.equal(mutations.length, 3);
  assert.deepEqual(mutations[0].body, { host: '127.0.0.1' });
  assert.equal(mutations[2].body.fingerprint, fingerprint);
  await input.fill(password);
  await click('复核 SSH 认证');
  const checks = page.getByRole('list', { name: '认证复核结果' });
  await checks.getByText(/已存私钥：登录成功/).waitFor();
  await checks.getByText(/本次密码：登录成功/).waitFor();
  await input.fill('wrong');
  await click('复核 SSH 认证');
  await checks.getByText(/本次密码：此认证方式未获接受/).waitFor();
  await checks.getByText(/已存私钥：登录成功/).waitFor();
  assert.deepEqual(mutations.map(m => m.method+' '+m.path.slice(('/api/v1/nodes/'+node).length)), [
    'PATCH ', 'POST /verify-auth', 'POST /ssh-host-key/confirm', 'POST /verify-auth', 'POST /verify-auth',
  ]);
  assert.equal(await input.inputValue(), '');
} finally {
  await browser.close();
}
