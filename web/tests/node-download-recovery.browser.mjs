import assert from 'node:assert/strict';
import { pathToFileURL } from 'node:url';

const [base, module, node, original, password, legacyNode] = process.argv.slice(2);
assert.equal(new URL(base).hostname, '127.0.0.1');
const { chromium } = await import(pathToFileURL(module));
const browser = await chromium.launch({ headless: true });
try {
  const open = async (id = node) => {
    const page = await browser.newPage();
    await page.goto(base + '/nodes');
    await page.getByLabel('选择管理节点').selectOption(id);
    return page;
  };
  const legacy = await open(legacyNode);
  await legacy.getByText(/缺少首次接入时的凭据 ID 或 SSH 公钥指纹/).waitFor();
  assert.equal(await legacy.getByRole('button', {name: '继续下载并安装管理组件'}).count(), 0);
  await legacy.close();
  const page = await open();
  await page.getByRole('link', {name: original, exact: true}).first().waitFor();
  const recovery = page.getByRole('region', {name: '组件下载失败后的继续操作'});
  const submit = recovery.getByRole('button', {name: '继续下载并安装管理组件'});
  await submit.waitFor();
  assert.equal(await submit.isDisabled(), true);
  await page.getByLabel('本次登录密码（可选）').fill(password);
  await page.getByRole('button', {name:'复核 SSH 认证'}).click();
  const checks = page.getByRole('list', {name:'认证复核结果'});
  await checks.getByText('已存私钥：此认证方式未获接受').waitFor();
  await checks.getByText('本次密码：登录成功').waitFor();
  await recovery.getByLabel('继续安装使用的当前 root 密码').fill(password);
  const [response] = await Promise.all([
    page.waitForResponse(r => r.request().method() === 'POST' && r.url().endsWith('/onboarding/download-recovery')),
    submit.click(),
  ]);
  assert.equal(response.status(), 202);
  const {data: task} = await response.json();
  assert.notEqual(task.id, original);
  assert.equal(task.payload.after_task, original);
  const receipt = recovery.getByRole('region', {name:'本次接入结果'});
  await receipt.getByText('节点已下载固定版本资产并完成摘要校验。', {exact:true}).waitFor();
  await receipt.getByText('已关闭', {exact:true}).waitFor();
  await page.close();
  const fresh = await open();
  await fresh.getByRole('link', {name:'任务 '+task.id, exact:true}).waitFor();
  assert.equal(await fresh.getByRole('button', {name:'继续下载并安装管理组件'}).count(), 0);
  await fresh.getByRole('button', {name:'测试 SSH 连接', exact:true}).click();
  await fresh.getByText('SSH 测试完成。', {exact:true}).waitFor();
} finally {
  await browser.close();
}
