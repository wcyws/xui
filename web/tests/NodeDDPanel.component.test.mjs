import assert from 'node:assert/strict';
import { fileURLToPath } from 'node:url';
import React from 'react';
import TestRenderer from 'react-test-renderer';
import { createServer } from 'vite';

const vite = await createServer({ root: fileURLToPath(new URL('..', import.meta.url)), server: { middlewareMode: true }, appType: 'custom' });
const { act } = TestRenderer;
try {
  const { ApiProvider } = await vite.ssrLoadModule('/src/api/context.tsx');
  const { SystemPage } = await vite.ssrLoadModule('/src/pages/SystemPage.tsx');
  const node = { id: 'dd /alpha', alias: 'DD Alpha', host: 'alpha.invalid', sshPort: 22, credentialId: 'cred-alpha', createdAt: '2026-10-24T00:00:00Z', updatedAt: '2026-10-24T00:00:00Z' };
  const input = { os_version: '13', target_disk: '/dev/vda', bootstrap: { node_release: 'v0.1.5', core: { type: 'xray', version: '26.9.9', api_address: '127.0.0.1:10085' } }, confirm: true };
  const task = (id, patch = {}) => ({ id, kind: 'node.dd', node_id: node.id, status: 'queued', phase: 'capture', progress: 0, created_at: node.createdAt, updated_at: node.updatedAt,
    payload: { node_id: node.id, root_task_id: id, installation_id: 'installation-alpha', options: input, phase: 'capture', outcome: 'queued', missing_interval: 'last cut and stop are separate', continuation: 'explicit_confirmation_required', continue_without_backup: false,
      attempts: Object.fromEntries(['capture', 'freeze', 'prepare', 'reboot', 'bootstrap', 'restore'].map(name => [name, { id, attempted: false, completed: false, outcome: '' }])) }, ...patch });
  let listed = [node], renderer, settle, finishRead;
  const posts = [], reads = [], apt = [];
  const failure = { ok: false, error: { phase: 'network', cause: 'unreachable', message: 'isolated unavailable' } };
  const client = { kind: 'rest', listNodes: async () => ({ ok: true, value: listed }), listAvailableKernels: async () => ({ ok: true, value: [] }), getKernelDefault: async () => failure,
    listCommandPresets: async () => ({ ok: true, value: [] }),
    listCommandTemplates: async () => ({ ok: true, value: [] }),
    ddNode: (id, value) => { posts.push({ id, value }); return new Promise(resolve => { settle = resolve; }); },
    resumeNodeDD: (id, value) => { posts.push({ resume: id, value }); return new Promise(resolve => { settle = resolve; }); },
    getTaskRecord: id => { reads.push(id); return new Promise(resolve => { finishRead = resolve; }); },
    runAptUpdate: async id => { apt.push(id); return failure; } };
  const wrap = source => React.createElement(ApiProvider, { client: source }, React.createElement(SystemPage));
  const mount = async (source = client) => { await act(async () => { renderer = TestRenderer.create(wrap(source)); }); };
  const field = id => renderer.root.findByProps({ id });
  const button = text => renderer.root.findAllByType('button').find(b => b.children.join('') === text);
  const change = async (id, value) => { await act(async () => field(id).props.onChange({ target: { value } })); };
  const choose = async () => {
    await change('system-node', node.id);
    if (button('DD 重装')) await click('DD 重装');
  };
  const fill = async () => { for (const [id, value] of [['dd-os', '13'], ['dd-disk', '/dev/vda'], ['dd-release', 'v0.1.5'], ['dd-core', '26.9.9'], ['dd-api', '127.0.0.1:10085']]) await change(id, value); };
  const click = async text => { await act(async () => { button(text).props.onClick(); }); };
  const view = () => JSON.stringify(renderer.toJSON());

  await mount();
  assert.equal(posts.length, 0); assert.equal(reads.length, 0);
  await choose(); await fill(); await click('核对重装影响');
  assert.match(view(), /整盘.*\/dev\/vda/);
  const staleConfirm = button('确认 DD').props.onClick;
  await click('取消 DD');
  await act(async () => staleConfirm());
  assert.equal(posts.length, 0, 'Cancel and stale confirm send zero DD requests');
  await click('核对重装影响');
  const confirm = button('确认 DD').props.onClick, cancel = button('取消 DD').props.onClick;
  await act(async () => { confirm(); confirm(); cancel(); });
  assert.deepEqual(posts, [{ id: node.id, value: input }]); assert.equal(apt.length, 0);
  assert.equal(button('正在提交 DD…').props.disabled, true);
  assert.equal(button('取消 DD').props.disabled, true, 'POST keeps the shared page gate until settled');
  await click('返回运维事项'); await click('刷新软件包索引');
  assert.equal(button('正在提交…').props.disabled, true);
  await act(async () => button('正在提交…').props.onClick());
  assert.equal(apt.length, 0);
  await click('返回运维事项');
  await change('system-node', ''); await choose();
  assert.equal(field('dd-disk').props.value, '', 'ABA does not revive old inputs');
  await act(async () => settle({ ok: true, value: task('late-post') }));
  assert.doesNotMatch(view(), /late-post/);
  assert.equal(button('核对重装影响').props.disabled, true, 'DD requires new inputs after the machine changed');

  // A fresh list and refresh invalidate a reviewed target, even with the same ID.
  await fill(); await click('核对重装影响');
  const oldReview = button('确认 DD').props.onClick;
  listed = [{ ...node, host: 'new-endpoint.invalid', updatedAt: '2026-10-24T00:01:00Z' }];
  await click('刷新');
  await act(async () => oldReview());
  assert.equal(posts.length, 1);
  assert.doesNotMatch(view(), /确认 DD 重装/);

  await change('dd-task-id', 'original-unknown'); await click('只读刷新原 DD 任务');
  const unknown = task('original-unknown', { status: 'failed' });
  unknown.payload.attempts.prepare = { id: 'installation-alpha', attempted: true, completed: false, outcome: 'unknown' };
  unknown.payload.phase = 'prepare'; unknown.payload.outcome = 'unknown';
  await act(async () => finishRead({ ok: true, value: unknown }));
  assert.equal(posts.length, 1); assert.deepEqual(reads, ['original-unknown']);
  assert.match(view(), /尚未证明本次最终系统/);
  assert.equal(renderer.root.findAllByProps({ id: 'dd-without-backup' }).length, 0);
  await click('核对继续原 DD'); await click('取消 DD');
  assert.equal(posts.length, 1);
  await click('核对继续原 DD'); await click('确认 DD');
  assert.deepEqual(posts.at(-1), { resume: 'original-unknown', value: { confirm: true } });
  const continued = task('continued'); continued.payload.root_task_id = 'original-unknown'; continued.payload.previous_task_id = 'original-unknown';
  await act(async () => settle({ ok: true, value: continued }));
  assert.match(view(), /continued/);
  assert.equal(unknown.payload.attempts.prepare.outcome, 'unknown', 'original unknown history is preserved');

  // Loss confirmation is offered only for a known capture failure with no destruction.
  await change('dd-task-id', 'capture-failed'); await click('只读刷新原 DD 任务');
  const capture = task('capture-failed', { status: 'failed' }); capture.payload.attempts.capture.outcome = 'failed'; capture.payload.outcome = 'failed';
  await act(async () => finishRead({ ok: true, value: capture }));
  assert.equal(button('核对继续原 DD').props.disabled, true);
  await act(async () => field('dd-without-backup').props.onChange({ target: { checked: true } }));
  await click('核对继续原 DD'); await click('确认 DD');
  assert.deepEqual(posts.at(-1), { resume: 'capture-failed', value: { confirm: true, continue_without_backup: true } });
  await act(async () => settle(failure));

  // Late read and POST results cannot cross API source or unmount boundaries.
  await change('dd-task-id', 'late-read'); await click('只读刷新原 DD 任务');
  const other = { ...client, listNodes: async () => ({ ok: true, value: [node] }) };
  await act(async () => renderer.update(wrap(other)));
  await act(async () => finishRead({ ok: true, value: task('late-read') }));
  assert.doesNotMatch(view(), /late-read/);
  await choose(); await fill(); await click('核对重装影响'); await click('确认 DD');
  const beforeUnmount = posts.length;
  await act(async () => renderer.unmount());
  await act(async () => settle({ ok: true, value: task('unmounted-post') }));
  assert.equal(posts.length, beforeUnmount);

  await mount(); await choose(); await fill(); await click('核对重装影响');
  const legacyConfirm = button('确认 DD').props.onClick;
  await change('dd-core', '26.11.9');
  assert.equal(field('dd-release').props.value, 'v0.1.7-pm07.3');
  assert.equal(field('dd-release').props.readOnly, true);
  await act(async () => legacyConfirm());
  assert.equal(posts.length, beforeUnmount);
  await click('核对重装影响');
  const dialog = renderer.root.findByProps({ role: 'dialog' });
  assert.match(dialog.findAllByType('p')[0].children.join(''), /v0\.1\.7-pm07\.3 · Xray 26\.11\.9 · API 127\.0\.0\.1:10085/);
  await click('取消 DD');
  assert.equal(posts.length, beforeUnmount);
  await change('dd-core', '26.7.28');
  assert.equal(field('dd-release').props.value, 'v0.1.5');
  assert.equal(field('dd-release').props.readOnly, false);
  await change('dd-core', '26.11.9');
  await click('核对重装影响'); await click('确认 DD');
  const firstContact = { ...input, bootstrap: { ...input.bootstrap, node_release: 'v0.1.7-pm07.3', core: { ...input.bootstrap.core, version: '26.11.9' } } };
  assert.deepEqual(posts.slice(beforeUnmount), [{ id: node.id, value: firstContact }]);
  const accepted = task('first-contact');
  accepted.payload.options = firstContact;
  await act(async () => settle({ ok: true, value: accepted }));
  assert.equal(field('dd-task-id').props.value, accepted.id);
  await act(async () => renderer.unmount());
  await mount(); await choose();
  await change('dd-task-id', accepted.id); await click('只读刷新原 DD 任务');
  await act(async () => finishRead({ ok: true, value: accepted }));
  assert.equal(reads.at(-1), accepted.id);
  assert.ok(renderer.root.findAllByType('p').some(p => p.children.join('').includes('v0.1.7-pm07.3 · Xray 26.11.9')));
  assert.equal(posts.length, beforeUnmount + 1);
  await act(async () => renderer.unmount());
  console.log('Node DD System consumer: PASS (legacy flows and exact first-contact select, confirm, readback)');
} finally { await vite.close(); }
