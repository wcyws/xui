import assert from 'node:assert/strict';
import { createHash, timingSafeEqual } from 'node:crypto';
import { appendFile, readFile, writeFile } from 'node:fs/promises';
import { createServer } from 'node:https';
import { join } from 'node:path';
import { pathToFileURL } from 'node:url';

const [mode, root, ...args] = process.argv.slice(2);
const file = name => join(root, name);
const readJSON = async name => JSON.parse(await readFile(file(name), 'utf8'));
const save = (name, value) => writeFile(file(name), JSON.stringify(value, null, 2) + '\n');
const spec = await readJSON('input.json');
const password = process.env.W16_TEST_RECEIVER_PASSWORD;
assert.ok(password);
const button = (page, name) => page.getByRole('button', { name, exact: true });
const emptyTaskList = base => api(base, '/tasks?limit=20');
const shellQuote = value => "'" + value.replaceAll("'", "'\"'\"'") + "'";

if (mode === 'receive') {
  const [port, cert, key] = args;
  const expected = Buffer.from('Basic ' + Buffer.from(`${spec.nodes[1].basic_username}:${password}`).toString('base64'));
  createServer({ cert: await readFile(cert), key: await readFile(key) }, async (request, response) => {
    const supplied = Buffer.from(request.headers.authorization ?? '');
    const authorized = supplied.length === expected.length && timingSafeEqual(supplied, expected);
    const status = request.method === 'GET' && request.url === spec.nodes[1].request && authorized ? 200 : 401;
    await appendFile(file('receiver-requests.jsonl'), JSON.stringify({ method: request.method, path: request.url, status }) + '\n');
    response.writeHead(status).end();
  }).listen(Number(port), '127.0.0.1');
} else {
  assert.equal(mode, 'run');
  const { chromium } = await import(pathToFileURL(args[0]).href);
  const browser = await chromium.launch({ executablePath: args[1] });
  try {
    await prove(browser, await readJSON('runtime.json'));
  } finally {
    await browser.close();
  }
}

async function api(base, path, options) {
  const response = await fetch(base + '/api/v1' + path, { signal: AbortSignal.timeout(8000), ...options });
  assert.equal(response.status, 200, path);
  return (await response.json()).data;
}

async function readTerminal(base, id) {
  const deadline = Date.now() + 25000;
  while (Date.now() < deadline) {
    // A recovery replaces the same listener after the initial 202.
    const response = await fetch(`${base}/api/v1/tasks/${id}`, { signal: AbortSignal.timeout(3000) }).catch(() => null);
    if (response?.ok) {
      const task = (await response.json()).data;
      if (['succeeded', 'failed'].includes(task.status)) return task;
    }
    await new Promise(resolve => setTimeout(resolve, 250));
  }
  throw new Error(`No terminal readback for ${id}`);
}

async function prove(browser, runtime) {
  const { main_base: base, restore_base: restoreBase, nodes, recovery, receiver_port: receiverPort } = runtime;
  const [desktopNode, mobileNode] = nodes;
  const [desktopInput, mobileInput] = spec.nodes;
  const desktop = { width: 1440, height: 1000 };
  const mobile = { width: 390, height: 844 };
  const opens = [];
  const posts = [];
  const command = `printf '%s\\n' ${shellQuote(desktopInput.marker)} > /root/ops-marker; cat /root/ops-marker; printf '%s\\n' ${shellQuote(desktopInput.stderr)} >&2`;
  const url = `https://127.0.0.1:${receiverPort}${mobileInput.request}`;

  async function newPage(viewport) {
    const context = await browser.newContext({ viewport, acceptDownloads: true });
    context.setDefaultTimeout(12000);
    const page = await context.newPage();
    page.on('request', request => {
      if (request.method() === 'POST') posts.push(new URL(request.url()).pathname);
    });
    return page;
  }

  async function showNode(page, target, tag) {
    await page.goto(base + '/nodes');
    await page.getByRole('searchbox', { name: '筛选节点' }).fill(target.alias);
    const row = page.getByRole('row').filter({ has: page.getByRole('link', { name: target.alias, exact: true }) });
    await row.getByText('更多操作', { exact: true }).click();
    await row.getByRole('link', { name: '节点运维', exact: true }).click();
    await page.getByRole('heading', { name: target.alias, exact: true }).waitFor();
    await page.getByRole('heading', { name: '运维事项', exact: true }).waitFor();
    assert.equal(new URL(page.url()).pathname, `/nodes/${target.id}/system`);
    assert.equal(new URL(page.url()).searchParams.get('q'), target.alias);
    await page.screenshot({ path: file(`${tag}-workspace.png`), fullPage: true });
  }

  async function accept(page, path, confirm, tag) {
    const response = page.waitForResponse(value => value.request().method() === 'POST' && new URL(value.url()).pathname === path);
    await confirm.click();
    const reply = await response;
    const body = await reply.json();
    await save(`${tag}-accepted.json`, { status: reply.status(), path, body });
    assert.equal(reply.status(), 202);
    assert.equal(body.data.status, 'queued');
    return body.data;
  }

  async function readOriginal(page, server, task, tag, linkPrefix, viewport, expected) {
    const current = await readTerminal(server, task.id);
    const wire = await fetch(`${server}/api/v1/tasks/${task.id}/events?after=0`, { signal: AbortSignal.timeout(8000) });
    assert.equal(wire.status, 200);
    const sse = await wire.text();
    await writeFile(file(`${tag}.sse`), sse);
    await save(`${tag}-task.json`, current);
    const link = page.getByRole('link', {
      name: linkPrefix === '查看原命令任务' ? /^查看原命令任务$/ : new RegExp(`^${linkPrefix} ${task.id}$`),
    });
    const href = await link.getAttribute('href');
    assert.equal(href, `/tasks?task_id=${task.id}`);
    await link.click();
    for (const [index, view] of [page, await newPage(viewport)].entries()) {
      if (index) await view.goto(server + href);
      const details = view.getByRole('dialog', { name: `任务详情 ${task.id}`, exact: true });
      const meta = details.locator('.task-details dd');
      await meta.first().waitFor();
      const identity = task.node_id ? await details.locator('[aria-label="任务节点"]').innerText() : '';
      await details.getByText('任务原始数据', { exact: true }).click();
      await details.getByText(/详细日志/).click();
      await details.getByText('任务已结束，订阅已关闭。', { exact: true }).waitFor();
      const fields = await meta.allTextContents();
      const payload = JSON.parse(await details.locator('.task-payload').textContent());
      const logs = await details.locator('.task-logs li pre').allTextContents();
      await save(`${tag}-dom-${index}.json`, { fields, identity, payload, logs });
      assert.equal(fields[0], task.id);
      assert.equal(fields[2], expected.node ?? '—');
      assert.equal(fields[3], expected.status === 'succeeded' ? '成功' : '失败');
      assert.equal(payload.outcome, expected.outcome);
      for (const line of expected.logs ?? []) assert.ok(logs.includes(line), `${tag} missing DOM log ${JSON.stringify(line)}`);
      if (expected.identity) assert.ok(identity.includes(expected.identity));
      if (index) {
        await view.screenshot({ path: file(`${tag}-task.png`), fullPage: true });
        await view.context().close();
      }
    }

    const events = sse.split('\n\n').filter(Boolean).map(event => [event.match(/^event: (.*)$/m)?.[1], JSON.parse(event.match(/^data: (.*)$/m)[1])]);
    const taskEvents = events.filter(([name]) => name === 'task');
    assert.ok(taskEvents.length > 0);
    for (const [, item] of taskEvents) {
      assert.equal(item.id, task.id);
      assert.equal(item.kind, expected.kind);
      assert.equal(item.node_id, expected.node);
      assert.equal(item.created_at, task.created_at);
    }
    assert.equal(events.at(-1)[0], 'end');
    const logs = events.filter(([name]) => name === 'log').map(([, event]) => event);
    for (const event of logs) assert.equal(event.task_id, task.id);
    for (const line of expected.logs ?? []) assert.ok(logs.some(event => event.message === line));
    assert.equal(current.id, task.id);
    assert.equal(current.created_at, task.created_at);
    assert.equal(current.kind, expected.kind);
    assert.equal(current.node_id, expected.node);
    assert.equal(current.status, expected.status);
    assert.equal(current.payload.outcome, expected.outcome);
    if (expected.status === 'succeeded') {
      assert.equal(current.payload.exit_code, 0);
      assert.equal(current.payload.output_complete, true);
    }
    opens.push({ tag, id: task.id, logs: logs.length, status: current.status, outcome: current.payload.outcome });
    return current;
  }

  const desk = await newPage(desktop);
  await showNode(desk, desktopNode, 'desktop');
  await desk.getByRole('link', { name: /返回节点清单/ }).click();
  assert.equal(await desk.getByRole('searchbox', { name: '筛选节点' }).inputValue(), desktopInput.alias);
  await desk.getByRole('link', { name: desktopInput.alias, exact: true }).click();
  await desk.getByRole('link', { name: '节点运维', exact: true }).click();
  await button(desk, '快捷命令与执行').click();
  await button(desk, '新建快捷命令').click();
  await desk.getByLabel('快捷命令名称').fill(desktopInput.marker);
  await desk.getByLabel('快捷命令文本').fill(command);
  await button(desk, '保存快捷命令').click();
  await desk.getByRole('radio', { name: desktopInput.marker }).check();
  await button(desk, '载入编辑框').click();
  assert.equal(await desk.getByLabel('完整命令').inputValue(), command);
  await button(desk, '核对命令与影响').click();
  await button(desk, '取消').click();
  await button(desk, '核对命令与影响').click();
  await button(desk, '返回运维事项').click();
  await button(desk, '快捷命令与执行').click();
  assert.equal(await button(desk, '确认执行命令').count(), 0);
  await button(desk, '核对命令与影响').click();
  await button(desk, '切换节点').click();
  await desk.getByRole('searchbox', { name: '按名称或地址查找' }).fill(mobileInput.alias);
  await desk.getByRole('region', { name: '选择目标机器' }).getByRole('link', { name: new RegExp(mobileInput.alias) }).click();
  await desk.getByRole('heading', { name: mobileInput.alias, exact: true }).waitFor();
  assert.equal(await button(desk, '确认执行命令').count(), 0);
  assert.equal(await desk.getByLabel('完整命令').inputValue(), '');
  await showNode(desk, desktopNode, 'desktop');
  await button(desk, '快捷命令与执行').click();
  await desk.getByRole('radio', { name: desktopInput.marker }).check();
  await button(desk, '载入编辑框').click();
  assert.deepEqual(await emptyTaskList(base), []);
  await button(desk, '核对命令与影响').click();
  const commandDialog = desk.getByRole('dialog', { name: '确认执行命令' });
  const commandReview = await commandDialog.innerText();
  for (const part of [desktopNode.alias, `127.0.0.1:${desktopNode.port}`, command, '命令可能中断服务或连接']) {
    assert.ok(commandReview.includes(part), part);
  }
  assert.ok(!commandReview.includes(desktopNode.id));
  await commandDialog.getByText('查看完整节点 ID', { exact: true }).click();
  assert.ok((await commandDialog.innerText()).includes(desktopNode.id));
  await desk.screenshot({ path: file('desktop-confirm.png'), fullPage: true });
  const originalCommand = await accept(desk, `/api/v1/nodes/${desktopNode.id}/commands`, button(desk, '确认执行命令'), 'desktop');
  assert.equal(originalCommand.node_id, desktopNode.id);
  const desktopTask = await readOriginal(desk, base, originalCommand, 'desktop', '查看原命令任务', desktop, {
    node: desktopNode.id, identity: desktopInput.alias, kind: 'node.custom.command', status: 'succeeded', outcome: 'completed',
    logs: [desktopInput.marker + '\n', desktopInput.stderr + '\n'],
  });
  assert.equal(desktopTask.payload.command, command);
  const marker = await readFile(join(desktopNode.root, 'root/ops-marker'), 'utf8');
  const otherMarker = await readFile(join(mobileNode.root, 'root/ops-marker'), 'utf8').catch(error => {
    if (error.code === 'ENOENT') return null;
    throw error;
  });
  await save('desktop-machine.json', { observed: marker, non_target: otherMarker });
  assert.equal(marker, desktopInput.marker + '\n');
  assert.equal(otherMarker, null);

  // Persist the first operation before starting the separate mobile and center flows.
  await save('desktop-checkpoint.json', opens[0]);

  const phone = await newPage(mobile);
  await showNode(phone, mobileNode, 'mobile');
  await button(phone, '受控命令模板').click();
  await phone.getByLabel('选择模板').selectOption('https-basic-status');
  await phone.getByLabel('HTTPS URL').fill(url);
  await phone.getByLabel('公开用户名').fill(mobileInput.basic_username);
  await phone.getByLabel('一次性密码').fill(password);
  await button(phone, '核对模板命令').click();
  await button(phone, '取消模板执行').click();
  assert.equal(await phone.getByLabel('一次性密码').inputValue(), '');
  assert.equal((await emptyTaskList(base)).length, 1);
  await phone.getByLabel('一次性密码').fill(password);
  await button(phone, '核对模板命令').click();
  const templateDialog = phone.getByRole('dialog', { name: '确认模板命令' });
  const review = await templateDialog.innerText();
  for (const part of [mobileInput.alias, mobileNode.id, `127.0.0.1:${mobileNode.port}`, url, '<secret>', 'root Agent']) assert.ok(review.includes(part), part);
  assert.ok(!review.includes(password));
  await phone.getByLabel('一次性密码').blur();
  await templateDialog.screenshot({ path: file('mobile-confirm.png') });
  const templatePath = `/api/v1/nodes/${mobileNode.id}/command-templates/https-basic-status/run`;
  const originalTemplate = await accept(phone, templatePath, button(phone, '确认执行模板'), 'mobile');
  const mobileTask = await readOriginal(phone, base, originalTemplate, 'mobile', '查看原模板任务', mobile, {
    node: mobileNode.id, identity: mobileInput.alias, kind: 'node.command.template', status: 'succeeded', outcome: 'completed', logs: ['200\n'],
  });
  assert.equal(mobileTask.payload.params.url, url);
  assert.equal(mobileTask.payload.params.username, mobileInput.basic_username);
  assert.ok(!JSON.stringify(mobileTask).includes(password));
  const receiver = (await readFile(file('receiver-requests.jsonl'), 'utf8')).trim().split('\n').map(line => JSON.parse(line));
  assert.deepEqual(receiver, [{ method: 'GET', path: mobileInput.request, status: 200 }]);

  const maintenance = await newPage(mobile);
  await maintenance.goto(restoreBase + '/nodes');
  await button(maintenance, '打开菜单').click();
  await maintenance.getByRole('dialog', { name: '导航菜单' }).getByRole('link', { name: '系统维护' }).click();
  await button(maintenance, 'TCP 线路调优').click();
  await maintenance.getByLabel('线路拓扑').waitFor();
  assert.equal(await maintenance.getByLabel('选择节点', { exact: true }).count(), 0);
  await button(maintenance, '中心备份与恢复').click();
  const download = maintenance.waitForEvent('download');
  await button(maintenance, '下载中心备份包').click();
  const attachment = await download;
  const packagePath = file(attachment.suggestedFilename());
  await attachment.saveAs(packagePath);
  const packageBytes = await readFile(packagePath);
  const packageHash = createHash('sha256').update(packageBytes).digest('hex');
  await save('original-attachment.json', { name: attachment.suggestedFilename(), sha256: packageHash });
  await api(restoreBase, `/nodes/${recovery.id}`, {
    method: 'PATCH', headers: { 'Content-Type': 'application/json' }, body: JSON.stringify({ alias: spec.recovery.edited_alias }),
  });
  const afterEdit = await api(restoreBase, '/nodes');
  await save('recovery-before-restore.json', afterEdit);
  assert.equal(afterEdit.find(node => node.id === recovery.id).alias, spec.recovery.edited_alias);
  await maintenance.evaluate(() => {
    const files = [];
    const originalFetch = window.fetch;
    window.fetch = function (input, init) {
      const upload = init?.body instanceof FormData && init.body.get('file');
      if (typeof input === 'string' && input.startsWith('/api/v1/restore/controller') && upload instanceof File) {
        files.push(upload.arrayBuffer().then(bytes => ({ path: input, name: upload.name, bytes: Array.from(new Uint8Array(bytes)) })));
      }
      return originalFetch.call(this, input, init);
    };
    window.restoreFiles = files;
  });
  await maintenance.getByLabel('选择原中心备份包').setInputFiles(packagePath);
  await button(maintenance, '预检备份包').click();
  await button(maintenance, '核对恢复影响').click();
  const preflight = maintenance.getByRole('region', { name: '中心备份与恢复' });
  await preflight.getByText('预检结果', { exact: true }).waitFor();
  const databaseHash = await preflight.locator('.controller-recovery-preview code').textContent();
  await button(maintenance.getByRole('dialog', { name: '确认恢复中心' }), '取消').click();
  assert.deepEqual(await emptyTaskList(restoreBase), []);
  await button(maintenance, '预检备份包').click();
  await button(maintenance, '核对恢复影响').click();
  const restoreDialog = maintenance.getByRole('dialog', { name: '确认恢复中心' });
  const restoreReview = await restoreDialog.innerText();
  for (const part of ['整个备份状态', '备份后的中心编辑', '本机 A/到期', '整轮补账', 'partial/unknown']) assert.ok(restoreReview.includes(part), part);
  await restoreDialog.screenshot({ path: file('center-confirm.png') });
  const originalRestore = await accept(maintenance, '/api/v1/restore/controller', button(restoreDialog, '确认恢复中心'), 'center');
  assert.equal(originalRestore.node_id, null);
  const uploads = (await maintenance.evaluate(() => Promise.all(window.restoreFiles))).map(upload => ({
    path: upload.path, name: upload.name, sha256: createHash('sha256').update(Buffer.from(upload.bytes)).digest('hex'),
  }));
  await save('center-upload-check.json', uploads);
  await readTerminal(restoreBase, originalRestore.id);
  await button(maintenance, '回读原恢复任务').click();
  await maintenance.getByText('备份数据库：已装入', { exact: true }).waitFor();
  await maintenance.getByText('恢复结果：部分完成', { exact: true }).waitFor();
  await button(maintenance, '回读原恢复任务').blur();
  await preflight.screenshot({ path: file('center-outcome.png') });
  const center = await readOriginal(maintenance, restoreBase, originalRestore, 'center', '查看原恢复任务', mobile, {
    node: null, kind: 'controller.restore', status: 'failed', outcome: 'partial',
  });
  const afterRestore = await api(restoreBase, '/nodes');
  await save('recovery-after-restore.json', afterRestore);
  assert.equal(afterRestore.find(node => node.id === recovery.id).alias, spec.recovery.alias);
  assert.equal(afterRestore.find(node => node.id === recovery.live_id).alias, spec.recovery.live_alias);
  assert.equal(center.payload.database_installed, true);
  assert.equal(center.payload.source.manifest.database_sha256, databaseHash);
  assert.deepEqual(Object.fromEntries(center.payload.reconciliation.nodes.map(node => [node.node_id, node.outcome])), {
    [recovery.id]: 'unknown', [recovery.live_id]: 'complete',
  });
  await save('browser-writes.json', posts);
  assert.deepEqual(uploads, ['/api/v1/restore/controller/preview', '/api/v1/restore/controller/preview', '/api/v1/restore/controller']
    .map(path => ({ path, name: attachment.suggestedFilename(), sha256: packageHash })));
  for (const path of [`/api/v1/nodes/${desktopNode.id}/commands`, templatePath, '/api/v1/restore/controller']) {
    assert.equal(posts.filter(post => post === path).length, 1, path);
  }
  assert.equal((await emptyTaskList(restoreBase)).length, 1);
  assert.equal((await emptyTaskList(base)).length, 2);
  await save('result.json', { tasks: opens, package_sha256: packageHash });
}
