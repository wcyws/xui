import assert from 'node:assert/strict';
import { pathToFileURL } from 'node:url';

const [base, module, node, source, root, plan, widthArg] = process.argv.slice(2);
const width = Number(widthArg);
assert.ok(base && module && node && source && root && plan && width > 0,
  'Expected center URL, Playwright module path, Node ID, successful DD Task ID, DD root, installation plan and width');
const { chromium } = await import(pathToFileURL(module));
const browser = await chromium.launch();
try {
  const open = async () => {
    const page = await browser.newPage({ viewport: { width, height: 900 } });
    await page.goto(new URL('/nodes?node=' + encodeURIComponent(node), base).href);
    const region = page.getByRole('region', { name: '原节点接入与密码登录' });
    await region.getByText('核对 DD 安装来源', { exact: true }).click();
    await region.getByText('安装归属 ' + root + ' · 计划 ' + plan, { exact: true }).waitFor();
    assert.ok(await region.getByRole('link', { name: source, exact: true }).count() > 0);
    assert.ok(await region.getByRole('link', { name: root, exact: true }).count() > 0);
    return { page, region };
  };
  const initial = await open();
  assert.equal(new URL(initial.page.url()).searchParams.get('node'), node);
  const [response] = await Promise.all([
    initial.page.waitForResponse(r => r.request().method() === 'POST' && r.url().endsWith('/onboarding/password-policy')),
    initial.region.getByRole('button', { name: '核验并关闭 SSH 密码登录' }).click(),
  ]);
  assert.equal(response.status(), 202);
  const { data: task } = await response.json();
  assert.equal(task.node_id, node);
  assert.equal(task.kind, 'node.onboard.password-policy');
  assert.equal(task.payload.source_task, source);
  console.log(JSON.stringify({ accepted: task.id, source, root, node, width }));
  await initial.region.getByText('已关闭', { exact: true }).waitFor({ timeout: 120000 });
  await initial.page.close();
  const fresh = await open();
  await fresh.region.getByRole('link', { name: '任务 ' + task.id, exact: true }).click();
  const details = fresh.page.getByRole('dialog', { name: '任务详情 ' + task.id });
  await details.getByText('任务原始数据', { exact: true }).click();
  const result = JSON.parse(await details.locator('pre.task-payload').innerText());
  assert.equal(result.source_task, source);
  assert.equal(result.dd_installation.root_task_id, root);
  assert.deepEqual(result.observed_marker, { node_id: node, task_id: root, plan_id: plan });
  assert.equal(result.key, 'verified');
  assert.equal(result.recovery, 'verified');
  assert.equal(result.password, 'disabled');
  console.log(JSON.stringify({ reopened: task.id, node, key: result.key, recovery: result.recovery, password: result.password }));
} finally {
  await browser.close();
}
