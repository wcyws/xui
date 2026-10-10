import React from 'react';
import { MemoryRouter } from 'react-router-dom';
import { ApiProvider } from '../../api/context';
import type { ApiClient } from '../../api/ApiClient';
import { unavailableApiClient } from '../../api/unavailableApiClient';
import type { CloneNodeResult, NodeQuotaPolicy } from '../../api/types';
import type { Result } from '../../api/errors';
import { NodeClone } from './NodeClone';

export async function testNodeClone(assert: any, create: (element: React.ReactElement) => any, act: any) {
  let resolveQuota: (v: Result<NodeQuotaPolicy>) => void = () => {};
  let resolveClone: (v: Result<CloneNodeResult>) => void = () => {};
  let calls = 0, created = 0;
  const client: ApiClient = { ...unavailableApiClient,
    listCredentials: async () => ({ ok: true, value: [{ id: 'credential', name: 'existing', type: 'password', updated_at: '2026-10-10T00:00:00Z' }] }),
    getNodeQuota: async () => new Promise(resolve => { resolveQuota = resolve; }),
    cloneNode: async () => { calls++; return new Promise(resolve => { resolveClone = resolve; }); },
  };
  const nodes = [{ id: 'source', alias: 'saved', host: '127.0.0.1', sshPort: 22 }, { id: 'other', alias: 'other' }] as any;
  const tree = (api: ApiClient) => <MemoryRouter><ApiProvider client={api}><NodeClone nodes={nodes} onCreated={() => { created++; }} /></ApiProvider></MemoryRouter>;
  let renderer: any;
  await act(async () => { renderer = create(tree(client)); });
  const root = () => renderer.root;
  const control = (name: string) => root().findByProps({ 'aria-label': name });
  const button = (name: string) => root().findAllByType('button').find((b: any) => b.children.join('') === name);
  const text = () => JSON.stringify(renderer.toJSON());
  async function edit(name: string, value: string) { await act(async () => { control(name).props.onChange({ target: { value } }); }); }
  await edit('Clone source Node', 'source'); await edit('Clone new alias', 'new'); await edit('Clone new host', '127.0.0.62'); await edit('Clone credential', 'credential'); await edit('Clone Core APIAddress', '127.0.0.1:17102');
  async function confirm() { await act(async () => { button('克隆新节点').props.onClick(); }); await act(async () => { resolveQuota({ ok: true, value: { node_id: 'source', quota_bytes: 0, node_usage_mode: 'outbound_only' } }); }); }
  await confirm(); assert.equal(calls, 0); assert.ok(text().includes('0 bytes'));
  await act(async () => { button('取消克隆').props.onClick(); }); assert.equal(calls, 0); assert.equal(button('确认克隆新节点'), undefined);
  await act(async () => { button('克隆新节点').props.onClick(); }); const oldQuota = resolveQuota;
  await edit('Clone source Node', 'other'); await act(async () => { oldQuota({ ok: true, value: { node_id: 'source', quota_bytes: 100, node_usage_mode: 'sum_in_out' } }); }); assert.equal(button('确认克隆新节点'), undefined);
  await edit('Clone source Node', 'source'); await confirm(); await act(async () => { button('确认克隆新节点').props.onClick(); }); const oldClone = resolveClone;
  await edit('Clone new alias', 'changed'); await act(async () => { oldClone({ ok: true, value: { node: { ID: 'late-node' } } as any }); }); assert.equal(created, 0); assert.ok(!text().includes('late-node'));
  await confirm(); await act(async () => { button('确认克隆新节点').props.onClick(); });
  await act(async () => { resolveClone({ ok: false, error: { phase: 'fetch', cause: 'backend', message: 'failed', code: 'INTERNAL_ERROR', requestId: 'safe-request' } as any }); }); assert.equal(control('Clone new alias').props.value, 'changed'); assert.ok(text().includes('safe-request'));
  await confirm(); await act(async () => { button('确认克隆新节点').props.onClick(); }); const cancelled = resolveClone;
  await act(async () => { button('取消克隆').props.onClick(); cancelled({ ok: true, value: { node: { ID: 'cancelled' } } as any }); }); assert.equal(created, 0);
  await act(async () => { button('克隆新节点').props.onClick(); }); await act(async () => { resolveQuota({ ok: false, error: { phase: 'fetch', cause: 'backend', message: 'quota unavailable', code: 'INTERNAL_ERROR' } as any }); }); assert.equal(button('确认克隆新节点'), undefined);
  await confirm(); await act(async () => { button('确认克隆新节点').props.onClick(); }); const oldAPI = resolveClone;
  await act(async () => { renderer.update(tree({ ...client })); oldAPI({ ok: true, value: { node: { ID: 'old-api' } } as any }); }); assert.equal(created, 0);
  await act(async () => { renderer.unmount(); });
}
