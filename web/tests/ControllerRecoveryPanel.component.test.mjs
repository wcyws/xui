import assert from 'node:assert/strict';
import { fileURLToPath } from 'node:url';
import React from 'react';
import TestRenderer from 'react-test-renderer';
import { createServer } from 'vite';

const vite = await createServer({ root: fileURLToPath(new URL('..', import.meta.url)), server: { middlewareMode: true }, appType: 'custom' });
const savedFetch = globalThis.fetch;
try {
  const { ApiProvider } = await vite.ssrLoadModule('/src/api/context.tsx');
  const { ControllerRecoveryPanel } = await vite.ssrLoadModule('/src/features/system/ControllerRecoveryPanel.tsx');
  const { SystemPage } = await vite.ssrLoadModule('/src/pages/SystemPage.tsx');
  const { restApiClient } = await vite.ssrLoadModule('/src/api/restApiClient.ts');
  const { unavailableApiClient } = await vite.ssrLoadModule('/src/api/unavailableApiClient.ts');
  const { mockApiClient } = await vite.ssrLoadModule('/src/api/mockApiClient.ts');
  const config = { database_path: '/target/controller.db', database_busy_timeout: '5s', http_enabled: true, http_bind_address: '127.0.0.1', http_port: 18343, https_enabled: false, https_bind_address: '', https_port: 443, https_certificate_file: '', https_private_key_file: '' };
  const preview = { manifest: { format: 'xui-controller-v1', created_at: '2026-10-20T04:00:00Z', source_version: 'original-build', database_sha256: 'a'.repeat(64), contains_sensitive_data: true, external_dependencies: ['original external key'] }, source_config: config, target_config: config, compatible: true, key_check: 'verified', verified_encrypted_rows: 2 };
  const task = { id: 'restore-original', kind: 'controller.restore', node_id: null, payload: { outcome: 'queued' }, status: 'queued', phase: '', progress: 0, created_at: '2026-10-20T04:01:00Z', updated_at: '2026-10-20T04:01:00Z' };
  const file = new File(['original package bytes'], 'original.tar.gz', { type: 'application/gzip' });
  const requests = [];
  globalThis.fetch = async (path, options) => {
    requests.push({ path, options });
    if (path === '/api/v1/backup/controller') return new Response(file, { status: 200, headers: { 'Content-Type': 'application/gzip', 'Content-Disposition': 'attachment; filename=original.tar.gz' } });
    assert.deepEqual([...options.body.keys()], ['file']);
    assert.equal(await options.body.get('file').text(), await file.text());
    return new Response(JSON.stringify({ ok: true, request_id: 'request-recovery', data: path.endsWith('/preview') ? preview : task }), { status: path.endsWith('/preview') ? 200 : 202 });
  };
  const downloaded = await restApiClient.backupController();
  assert.equal(downloaded.ok, true);
  assert.equal(await downloaded.value.blob.text(), await file.text());
  assert.equal(downloaded.value.filename, file.name);
  assert.equal(requests[0].options.body, undefined);
  assert.deepEqual((await restApiClient.previewControllerRestore(file)).value, preview);
  assert.deepEqual((await restApiClient.restoreController(file)).value, task);
  for (const source of [unavailableApiClient, mockApiClient]) {
    assert.equal((await source.backupController()).error.cause, 'unreachable');
    assert.equal((await source.previewControllerRestore(file)).error.cause, 'unreachable');
    assert.equal((await source.restoreController(file)).error.cause, 'unreachable');
  }

  const { act } = TestRenderer;
  const deferred = () => { let resolve; const promise = new Promise(r => { resolve = r; }); return { promise, resolve }; };
  const first = deferred();
  const later = deferred();
  let reads = 0;
  const imports = [];
  const source = Object.assign(Object.create(unavailableApiClient), {
    previewControllerRestore: (_file, signal) => { reads += 1; assert.equal(_file, file); source.signal = signal; return (reads === 1 ? first : later).promise; },
    restoreController: async value => { imports.push(value); return { ok: true, value: task }; },
    getTaskRecord: async id => ({ ok: true, value: { ...task, id, status: 'failed', payload: { outcome: 'partial' } } }),
  });
  const view = client => React.createElement(ApiProvider, { client }, React.createElement(ControllerRecoveryPanel));
  let renderer;
  await act(async () => { renderer = TestRenderer.create(view(source)); });
  const button = label => renderer.root.findAllByType('button').find(n => n.children.join('') === label);
  const select = () => act(async () => renderer.root.findByType('input').props.onChange({ target: { files: [file] } }));
  await select();
  await act(async () => { button('预检备份包').props.onClick(); });
  await act(async () => { button('取消预检').props.onClick(); });
  assert.equal(source.signal.aborted, true);
  await act(async () => { first.resolve({ ok: true, value: preview }); });
  assert.equal(button('核对恢复影响'), undefined, 'cancelled late preview must not authorize import');
  await act(async () => { button('预检备份包').props.onClick(); later.resolve({ ok: true, value: preview }); });
  await act(async () => { button('核对恢复影响').props.onClick(); });
  renderer.root.findByProps({ role: 'dialog' });
  assert.match(JSON.stringify(renderer.toJSON()), /手动 B 清零将丢失/);
  const canceledConfirm = button('确认恢复中心').props.onClick;
  await act(async () => { button('取消').props.onClick(); canceledConfirm(); });
  assert.equal(imports.length, 0, 'review cancellation does not import');
  await act(async () => { button('预检备份包').props.onClick(); });
  await act(async () => { button('核对恢复影响').props.onClick(); });
  await act(async () => { const confirm = button('确认恢复中心'); confirm.props.onClick(); confirm.props.onClick(); });
  assert.deepEqual(imports, [file], 'double click admits only the exact original File once');
  await act(async () => { button('回读原恢复任务').props.onClick(); });
  assert.match(JSON.stringify(renderer.toJSON()), /partial/);
  assert.match(JSON.stringify(renderer.toJSON()), /restore-original/);
  await select();
  assert.doesNotMatch(JSON.stringify(renderer.toJSON()), /restore-original/, 'another file must not inherit a previous recovery receipt');
  await act(async () => { renderer.update(view(unavailableApiClient)); });
  assert.doesNotMatch(JSON.stringify(renderer.toJSON()), /restore-original|original-build/);
  await act(async () => { renderer.unmount(); });

  const late = deferred();
  const isolated = Object.assign(Object.create(unavailableApiClient), { previewControllerRestore: () => late.promise });
  await act(async () => { renderer = TestRenderer.create(view(isolated)); });
  await select();
  await act(async () => { button('预检备份包').props.onClick(); renderer.update(view(unavailableApiClient)); });
  await act(async () => { late.resolve({ ok: true, value: preview }); });
  assert.equal(button('核对恢复影响'), undefined, 'source change rejects late authorization');
  await act(async () => { renderer.unmount(); });
  for (const nodes of [[], null]) {
    const client = Object.assign(Object.create(unavailableApiClient), { listNodes: async () => nodes === null ? { ok: false, error: { phase: 'network', cause: 'unreachable', message: 'Nodes unavailable' } } : { ok: true, value: nodes } });
    await act(async () => { renderer = TestRenderer.create(React.createElement(ApiProvider, { client }, React.createElement(SystemPage))); });
    await act(async () => { button('中心备份与恢复').props.onClick(); });
    assert.ok(button('下载中心备份包'), 'Controller 操作 is independent of missing/failed Nodes');
    await act(async () => { renderer.unmount(); });
  }
  process.stdout.write('Controller recovery: real REST bytes/multipart/Task contract, honest unavailable sources, confirmation/cancellation/source isolation and Node independence verified.\n');
} finally {
  globalThis.fetch = savedFetch;
  await vite.close();
}
