import assert from 'node:assert/strict';
import fs from 'node:fs/promises';
import path from 'node:path';
import { pathToFileURL } from 'node:url';

const [root, base, stage] = process.argv.slice(2);
const { chromium } = await import(pathToFileURL(process.env.PRESET_PLAYWRIGHT).href);
const input = JSON.parse(await fs.readFile(path.join(root, 'input.json'), 'utf8'));
const browser = await chromium.launch({
  executablePath: process.env.PRESET_CHROMIUM, headless: true, args: ['--no-sandbox'],
});
const page = await browser.newPage();
const collection = '/api/v1/system/command-presets';
const requests = [];
const responses = [];
const pendingBodies = [];
const guarded = [];
const isCommand = pathname => /^\/api\/v1\/nodes\/[^/]+\/commands$/.test(pathname);
const commandPosts = () => requests.filter(request => request.method === 'POST' && isCommand(request.path)).length;
const save = (name, value) => fs.writeFile(path.join(root, name), JSON.stringify(value, null, 2) + '\n');

page.on('request', request => {
  const pathname = new URL(request.url()).pathname;
  if (pathname.startsWith('/api/v1/')) {
    requests.push({ method: request.method(), path: pathname, body: request.postData() });
  }
});
page.on('response', response => {
  const pathname = new URL(response.url()).pathname;
  if (!pathname.startsWith('/api/v1/')) return;
  const entry = {
    method: response.request().method(), path: pathname, status: response.status(), headers: response.headers(),
  };
  responses.push(entry);
  if (pathname === collection || pathname.startsWith(collection + '/')) {
    pendingBodies.push(response.text().then(body => { entry.body = body; }));
  }
});
// A failed regression cannot reach the execution endpoint during this local run.
await page.route('**/api/v1/nodes/*/commands', route => {
  guarded.push({ method: route.request().method(), body: route.request().postData() });
  return route.abort();
});

const library = page.getByRole('region', { name: '自存快捷命令' });
const button = label => library.getByRole('button', { name: label, exact: true });
const nameField = page.locator('#command-preset-name');
const textField = page.locator('#command-preset-text');
const editor = page.locator('#custom-command-text');
const review = page.getByRole('dialog', { name: '确认执行命令' });
const domRows = () => library.locator('li').evaluateAll(rows => rows.map(row => ({
  name: row.querySelector('label span').textContent, command: row.querySelector('pre').textContent,
})));
const viewText = ({ name, command }) => ({ name, command });

async function select(name) {
  const index = (await domRows()).findIndex(row => row.name === name);
  assert.notEqual(index, -1, name);
  await library.getByRole('radio').nth(index).check();
}

async function mutate(method, target, status, action, input) {
  const pending = page.waitForResponse(response => response.request().method() === method &&
    new URL(response.url()).pathname === target);
  await action.click();
  const response = await pending;
  const body = await response.json();
  assert.equal(response.status(), status);
  assert.equal(response.headers()['cache-control'], 'no-store');
  assert.ok(body.request_id);
  assert.equal(response.headers()['x-request-id'], body.request_id);
  assert.equal(body.ok, true);
  if (input) {
    assert.deepEqual(JSON.parse(response.request().postData()), input);
    assert.deepEqual(Object.keys(body.data).sort(), ['command', 'created_at', 'id', 'name', 'updated_at']);
    assert.deepEqual(viewText(body.data), input);
  } else {
    assert.equal(response.request().postData(), null);
  }
  return body.data;
}

async function openReview(node, expected) {
  await page.getByRole('button', { name: '核对命令与影响', exact: true }).click();
  const command = await review.locator('pre').textContent();
  const target = await review.textContent();
  assert.equal(command, expected);
  assert.ok(target.includes(node.alias) && target.includes(node.id) && target.includes(`${node.host}:${node.port}`), target);
  return { command, target, textarea: await editor.inputValue() };
}

async function cancelReview() {
  const before = commandPosts();
  await review.getByRole('button', { name: '取消', exact: true }).click();
  await review.waitFor({ state: 'hidden' });
  const after = commandPosts();
  assert.equal(before, 0);
  assert.equal(after, 0);
  return { before, after };
}

try {
  await page.goto(base + '/system');
  await library.waitFor();
  if (stage === 'save' || stage === 'update') {
    await page.getByText('No nodes registered.', { exact: true }).waitFor();
    assert.equal(await button('载入编辑框').isDisabled(), true);
    const creating = stage === 'save';
    const expected = creating ? input.create : input.update;
    let target = collection;
    if (creating) {
      await button('新建快捷命令').click();
    } else {
      await library.getByRole('radio').first().waitFor();
      assert.deepEqual(await domRows(), [input.create]);
      await select(input.create.name);
      await button('编辑快捷命令').click();
      assert.equal(await nameField.inputValue(), input.create.name);
      assert.equal(await textField.inputValue(), input.create.command);
      const created = JSON.parse(await fs.readFile(path.join(root, 'save-dom.json'), 'utf8')).record;
      target += '/' + encodeURIComponent(created.id);
    }
    await nameField.fill(expected.name);
    await textField.fill(expected.command);
    const fields = { name: await nameField.inputValue(), command: await textField.inputValue() };
    assert.deepEqual(fields, expected);
    const record = await mutate(creating ? 'POST' : 'PUT', target, creating ? 201 : 200,
      button(creating ? '保存快捷命令' : '更新快捷命令'), expected);
    await library.getByRole('radio').first().waitFor();
    const rows = await domRows();
    assert.deepEqual(rows, [expected]);
    assert.equal(commandPosts(), 0);
    await save(stage + '-dom.json', { without_node: true, fields, record, rows, command_posts: 0 });
  } else if (stage === 'reopen') {
    const node = JSON.parse(await fs.readFile(path.join(root, 'node.json'), 'utf8'));
    const [updated, other] = JSON.parse(await fs.readFile(path.join(root, 'expected-reopen.json'), 'utf8'));
    await library.getByRole('radio').nth(1).waitFor();
    const reopened = await domRows();
    const expectedRows = [updated, other].sort((a, b) => Buffer.compare(Buffer.from(a.name), Buffer.from(b.name)));
    assert.deepEqual(reopened, expectedRows.map(viewText));

    await select(other.name);
    assert.equal(await button('载入编辑框').isDisabled(), true);
    await page.locator('#system-node').selectOption(node.id);
    await editor.waitFor();
    const beforeLoad = await editor.inputValue();
    assert.equal(beforeLoad, '');
    await button('载入编辑框').click();
    const originalLineEndings = await openReview(node, other.command);
    assert.equal(originalLineEndings.textarea, other.command.replace(/\r\n?/g, '\n'));
    await cancelReview();

    // Delete the loaded record and compare both the surviving library and copy.
    const deletion = library.getByRole('dialog', { name: '确认删除快捷命令' });
    await button('删除快捷命令').click();
    assert.ok((await deletion.textContent()).includes(other.id));
    const deleteCount = () => requests.filter(request => request.method === 'DELETE').length;
    const deleteBefore = deleteCount();
    await deletion.getByRole('button', { name: '取消删除', exact: true }).click();
    await deletion.waitFor({ state: 'hidden' });
    assert.equal(deleteCount(), deleteBefore);
    await button('删除快捷命令').click();
    const deleted = await mutate('DELETE', collection + '/' + encodeURIComponent(other.id), 200,
      deletion.getByRole('button', { name: '确认删除', exact: true }));
    assert.deepEqual(deleted, { preset_id: other.id });
    assert.equal(deleteCount(), deleteBefore + 1);
    await library.getByRole('radio').first().waitFor();
    const afterDelete = await domRows();
    assert.deepEqual(afterDelete, [input.update]);
    const afterDeleteReview = await openReview(node, other.command);
    await cancelReview();

    await select(updated.name);
    assert.equal(await editor.inputValue(), afterDeleteReview.textarea);
    await button('载入编辑框').click();
    assert.equal(await editor.inputValue(), input.update.command);
    const firstReview = await openReview(node, input.update.command);
    await button('载入编辑框').click();
    await review.waitFor({ state: 'hidden' });
    const sameLoad = { dialog_visible: await review.isVisible(), textarea: await editor.inputValue() };
    assert.deepEqual(sameLoad, { dialog_visible: false, textarea: input.update.command });

    const reopenedReview = await openReview(node, input.update.command);
    const cancel = await cancelReview();
    await editor.fill(input.edited_command);
    const editedReview = await openReview(node, input.edited_command);
    const editedCancel = await cancelReview();
    assert.deepEqual(await domRows(), [input.update]);
    assert.equal(commandPosts(), 0);
    assert.equal(guarded.length, 0);
    await save(stage + '-dom.json', {
      reopened, before_load: beforeLoad, original_line_endings: originalLineEndings,
      after_delete: afterDelete, after_delete_review: afterDeleteReview, deleted,
      first_review: firstReview, same_load: sameLoad, reopened_review: reopenedReview,
      cancel, edited_review: editedReview, edited_cancel: editedCancel,
      command_posts: commandPosts(), guarded_commands: guarded.length,
    });
  } else {
    throw new Error('Unknown browser proof stage');
  }
} finally {
  await fs.writeFile(path.join(root, stage + '-dom.html'), await page.content());
  await Promise.all(pendingBodies);
  await save(stage + '-http.json', { requests, responses, guarded });
  await browser.close();
}
