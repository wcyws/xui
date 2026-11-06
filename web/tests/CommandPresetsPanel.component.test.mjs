import assert from 'node:assert/strict';
import { fileURLToPath } from 'node:url';
import React from 'react';
import TestRenderer from 'react-test-renderer';
import { createServer } from 'vite';

const vite = await createServer({
  root: fileURLToPath(new URL('..', import.meta.url)),
  server: { middlewareMode: true },
  appType: 'custom',
});
const { act } = TestRenderer;
const ok = value => ({ ok: true, value });
const failed = message => ({ ok: false, error: { phase: 'network', cause: 'unreachable', message } });
const deferred = () => {
  let resolve;
  const promise = new Promise(done => { resolve = done; });
  return { promise, resolve };
};

try {
  const { ApiProvider } = await vite.ssrLoadModule('/src/api/context.tsx');
  const { CommandPresetsPanel } = await vite.ssrLoadModule('/src/features/system/CommandPresetsPanel.tsx');
  const saved = { id: 'selected/exact', name: "  'saved' ", command: "printf '前'\r\n\tprintf \"tail\"" };
  const edited = { name: "  'renamed' ", command: "echo 'edit'\ntrue  " };
  const other = { id: 'other', name: 'other-saved-name', command: 'echo other' };
  const calls = [];
  const copies = [];
  let rows = [saved];
  let update = deferred();
  let list = async () => ok(rows);
  const client = {
    listCommandPresets: () => list(),
    createCommandPreset: async input => {
      calls.push(['create', input]);
      rows = [...rows, other];
      return ok(other);
    },
    updateCommandPreset: (id, input) => {
      calls.push(['update', id, input]);
      return update.promise;
    },
    deleteCommandPreset: async id => {
      calls.push(['delete', id]);
      rows = rows.filter(row => row.id !== id);
      return ok({ preset_id: id });
    },
  };
  const wrap = api => React.createElement(ApiProvider, { client: api },
    React.createElement(CommandPresetsPanel, { onLoad: command => copies.push(command) }));
  let renderer;
  await act(async () => { renderer = TestRenderer.create(wrap(client)); });
  const button = text => renderer.root.findAllByType('button').find(b => b.children.includes(text));
  const click = async text => act(async () => { button(text).props.onClick(); });
  const pick = async (index = 0) => act(async () => renderer.root.findAllByType('input')[index].props.onChange());
  const view = () => JSON.stringify(renderer.toJSON());
  const field = id => renderer.root.findByProps({ id: 'command-preset-' + id });
  const fill = async input => act(async () => {
    field('name').props.onChange({ target: { value: input.name } });
    field('text').props.onChange({ target: { value: input.command } });
  });

  await pick();
  assert.deepEqual(copies, []);
  await click('编辑快捷命令');
  await fill(edited);
  await click('载入编辑框');
  assert.deepEqual(copies, [saved.command]);
  await click('更新快捷命令');
  assert.deepEqual(calls, [['update', saved.id, edited]]);
  await act(async () => update.resolve(failed('update outcome unknown')));
  assert.equal(field('name').props.value, edited.name);
  assert.equal(field('text').props.value, edited.command);
  assert.match(view(), /update outcome unknown/);

  // A re-read invalidates the old write, including its notice and selection.
  update = deferred();
  await click('更新快捷命令');
  await click('重新读取快捷命令');
  await act(async () => update.resolve(ok({ id: saved.id, ...edited })));
  assert.doesNotMatch(view(), /快捷命令已更新|renamed/);
  assert.equal(button('载入编辑框').props.disabled, true);

  // A -> B -> A rejects both old-source results, even with the same A client.
  await pick();
  await click('编辑快捷命令');
  update = deferred();
  await click('更新快捷命令');
  const lateB = deferred();
  await act(async () => renderer.update(wrap({ ...client, listCommandPresets: () => lateB.promise })));
  await act(async () => renderer.update(wrap(client)));
  await act(async () => {
    update.resolve(ok({ id: saved.id, ...edited }));
    lateB.resolve(ok([{ id: 'late-b', name: 'stale B row', command: 'false' }]));
  });
  assert.doesNotMatch(view(), /快捷命令已更新|renamed|stale B row/);
  assert.equal(button('载入编辑框').props.disabled, true);

  await click('新建快捷命令');
  const newInput = { name: other.name, command: other.command };
  await fill(newInput);
  await click('保存快捷命令');
  assert.deepEqual(calls.at(-1), ['create', newInput]);
  assert.match(view(), /other-saved-name/);
  await pick();
  await click('删除快捷命令');
  assert.match(view(), /selected\/exact/);
  const beforeCancel = calls.length;
  await click('取消删除');
  assert.equal(calls.length, beforeCancel);
  await click('删除快捷命令');
  await click('确认删除');
  assert.deepEqual(calls.at(-1), ['delete', saved.id]);
  assert.match(view(), /other-saved-name/);
  assert.doesNotMatch(view(), /'saved'/);

  const lateRead = deferred();
  list = () => lateRead.promise;
  await click('重新读取快捷命令');
  const staleLoad = button('载入编辑框').props.onClick;
  await act(async () => renderer.unmount());
  await act(async () => { lateRead.resolve(ok([saved])); staleLoad(); });
  assert.deepEqual(copies, [saved.command]);
  console.log('Command preset component: PASS');
} finally {
  await vite.close();
}
