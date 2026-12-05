import React from 'react';
import { MemoryRouter } from 'react-router-dom';
import { ApiProvider } from '../../api/context';
import type { ApiClient } from '../../api/ApiClient';
import { unavailableApiClient } from '../../api/unavailableApiClient';
import type { CloneNodeResult, CredentialView, NodeQuotaPolicy } from '../../api/types';
import type { Result } from '../../api/errors';
import { NodeClone } from './NodeClone';

export async function testNodeClone(assert: any, create: (element: React.ReactElement) => any, act: any) {
  let resolveQuota: (v: Result<NodeQuotaPolicy>) => void = () => {};
  let resolveClone: (v: Result<CloneNodeResult>) => void = () => {};
  let calls = 0, created = 0;
  let credentials: CredentialView[] = [{ id: 'credential', name: 'existing', type: 'password', updated_at: '2026-10-10T00:00:00Z' }];
  let delayRead = false, failRead = false, finishRead: (v: Result<CredentialView[]>) => void = () => {};
  const client: ApiClient = { ...unavailableApiClient,
    exportNodeDraft: async id => ({ ok: true, value: { filename: 'xui-node-draft.json', blob: new Blob([JSON.stringify({ node_id: id, draft_version: 3, document: { core: { core_type: 'xray', target_version: '26.7.28', api_address: '127.0.0.1:17102' } } })]) } }),
    listCredentials: async () => delayRead ? new Promise(resolve => { finishRead = resolve; }) : failRead ? { ok: false, error: { phase: 'fetch', cause: 'backend_error', message: 'list failed' } } : { ok: true, value: [...credentials] },
    getNodeQuota: async () => new Promise(resolve => { resolveQuota = resolve; }),
    cloneNode: async () => { calls++; return new Promise(resolve => { resolveClone = resolve; }); },
  };
  const nodes = [{ id: 'source', alias: 'saved', credentialId: 'credential', host: '127.0.0.1', sshPort: 22 }, { id: 'other', alias: 'other', sshPort: 2202, credentialId: 'another' }] as any;
  const tree = (api: ApiClient, refresh = 0) => <MemoryRouter><ApiProvider client={api}><NodeClone credentialRefreshKey={refresh} nodes={nodes} onCreated={() => { created++; }} /></ApiProvider></MemoryRouter>;
  let renderer: any;
  await act(async () => { renderer = create(tree(client)); });
  const root = () => renderer.root;
  const control = (name: string) => root().findByProps({ 'aria-label': name });
  const button = (name: string) => root().findAllByType('button').find((b: any) => b.children.join('') === name);
  const text = () => JSON.stringify(renderer.toJSON());
  async function edit(name: string, value: string) { await act(async () => { control(name).props.onChange({ target: { value } }); }); }
  async function open() { await act(async () => { button('克隆节点').props.onClick(); }); }
  async function fill() {
    await open(); await edit('克隆来源节点', 'source');
    assert.equal(control('新节点名称').props.value, 'saved 副本');
    assert.equal(control('新节点凭据').props.value, 'credential');
    await edit('新节点主机地址', '127.0.0.62');
  }
  await fill(); await edit('新节点名称', 'new'); await edit('新节点主机地址', '127.0.0.62'); await edit('新节点凭据', 'credential'); await edit('新节点内核 API 地址', '127.0.0.1:17102');
  async function confirm() { await act(async () => { button('核对新节点').props.onClick(); }); await act(async () => { resolveQuota({ ok: true, value: { node_id: 'source', quota_bytes: 0, node_usage_mode: 'outbound_only' } }); }); }
  await confirm(); assert.equal(calls, 0); assert.ok(text().includes('0 字节'));
  await act(async () => { button('取消').props.onClick(); }); assert.equal(calls, 0); assert.equal(button('确认创建新节点'), undefined);
  await fill(); await act(async () => { button('核对新节点').props.onClick(); }); const oldQuota = resolveQuota;
  await edit('克隆来源节点', 'other'); await act(async () => { oldQuota({ ok: true, value: { node_id: 'source', quota_bytes: 100, node_usage_mode: 'sum_in_out' } }); }); assert.equal(button('确认创建新节点'), undefined);
  await edit('克隆来源节点', 'source'); await edit('新节点主机地址', '127.0.0.62'); await confirm(); await act(async () => { button('确认创建新节点').props.onClick(); }); const oldClone = resolveClone;
  await edit('新节点名称', 'changed'); await act(async () => { oldClone({ ok: true, value: { node: { ID: 'late-node' } } as any }); }); assert.equal(created, 0); assert.ok(!text().includes('late-node'));
  await confirm(); await act(async () => { button('确认创建新节点').props.onClick(); });
  await act(async () => { resolveClone({ ok: false, error: { phase: 'fetch', cause: 'backend', message: 'failed', code: 'INTERNAL_ERROR', requestId: 'safe-request' } as any }); }); assert.equal(control('新节点名称').props.value, 'changed'); assert.ok(text().includes('safe-request'));
  await confirm(); await act(async () => { button('确认创建新节点').props.onClick(); }); const cancelled = resolveClone;
  await act(async () => { button('取消').props.onClick(); cancelled({ ok: true, value: { node: { ID: 'cancelled' } } as any }); }); assert.equal(created, 0);
  await fill(); await act(async () => { button('核对新节点').props.onClick(); }); await act(async () => { resolveQuota({ ok: false, error: { phase: 'fetch', cause: 'backend', message: 'quota unavailable', code: 'INTERNAL_ERROR' } as any }); }); assert.equal(button('确认创建新节点'), undefined);
  await confirm(); await act(async () => { button('确认创建新节点').props.onClick(); }); const oldAPI = resolveClone;
  await act(async () => { renderer.update(tree({ ...client })); oldAPI({ ok: true, value: { node: { ID: 'old-api' } } as any }); }); assert.equal(created, 0);
  await act(async () => { renderer.unmount(); });
  await act(async () => { renderer = create(tree(client)); });
  await fill(); await edit('新节点名称', 'surviving-input'); await edit('新节点主机地址', '127.0.0.62'); await edit('新节点凭据', 'credential'); await edit('新节点内核 API 地址', '127.0.0.1:17102');
  await confirm(); assert.ok(button('确认创建新节点'));
  delayRead = true; await act(async () => renderer.update(tree(client, 1)));
  assert.equal(button('确认创建新节点').props.disabled, true); const beforeRead = calls;
  await act(async () => { button('确认创建新节点').props.onClick(); }); assert.equal(calls, beforeRead);
  await act(async () => finishRead({ ok: true, value: credentials })); delayRead = false;
  assert.equal(button('确认创建新节点').props.disabled, false); assert.equal(control('新节点名称').props.value, 'surviving-input');
  failRead = true; await act(async () => renderer.update(tree(client, 2)));
  assert.ok(button('确认创建新节点')); assert.equal(button('确认创建新节点').props.disabled, true);
  failRead = false; await act(async () => renderer.update(tree(client, 3)));
  await act(async () => { button('确认创建新节点').props.onClick(); });
  const savedResult = { node: { ID: 'saved-clone' }, draft: { draft_version: 2 }, source: { node_id: 'source', draft_version: 1, saved_at: 'saved-time' }, node_policy: null } as any;
  await act(async () => resolveClone({ ok: true, value: savedResult })); assert.equal(created, 1); assert.match(text(), /saved-clone/);
  await act(async () => renderer.update(tree(client, 4))); assert.match(text(), /saved-clone/);
  // Credential-only rereads invalidate pending quota/save completions without
  // discarding an already accepted surviving confirmation or result.
  await fill(); await edit('新节点名称', 'surviving-input'); await act(async () => { button('核对新节点').props.onClick(); }); const lateQuota = resolveQuota;
  await act(async () => renderer.update(tree(client, 5)));
  await act(async () => lateQuota({ ok: true, value: { node_id: 'source', quota_bytes: 999, node_usage_mode: 'sum_in_out' } }));
  assert.equal(button('确认创建新节点'), undefined);
  await confirm(); await act(async () => { button('确认创建新节点').props.onClick(); }); const lateSave = resolveClone;
  await act(async () => renderer.update(tree(client, 6)));
  await act(async () => lateSave({ ok: true, value: { ...savedResult, node: { ID: 'late-refresh-save' } } }));
  assert.equal(created, 1); assert.doesNotMatch(text(), /late-refresh-save/); assert.ok(button('确认创建新节点'));
  credentials = []; await act(async () => renderer.update(tree(client, 7)));
  assert.equal(control('新节点凭据').props.value, ''); assert.equal(button('确认创建新节点'), undefined); assert.equal(button('核对新节点').props.disabled, true); assert.equal(control('新节点名称').props.value, 'surviving-input');
  credentials = [{ id: 'credential', name: 'existing', type: 'password', updated_at: '2026-10-10T00:00:00Z' }];
  await act(async () => renderer.update(tree(client, 8))); await edit('新节点凭据', 'credential');
  await confirm(); await act(async () => { button('确认创建新节点').props.onClick(); });
  await act(async () => resolveClone({ ok: false, error: { phase: 'fetch', cause: 'backend_error', code: 'INTERNAL_ERROR', requestId: 'preserved-clone-error', message: 'failed' } }));
  await act(async () => renderer.update(tree(client, 9))); assert.match(text(), /preserved-clone-error/);
  await act(async () => { renderer.unmount(); });
}
