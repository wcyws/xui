import React from 'react';
import { ApiProvider } from '../../api';
import { unavailableApiClient } from '../../api/unavailableApiClient';
import { SubscriptionExportDialog } from './SubscriptionExportDialog';
import type { StaticExportRequest, StaticExportResult, NodeClientBinding } from '../../api/types';
import type { ApiClient } from '../../api/ApiClient';

// The tracked proof runner executes this using existing Vite SSR/renderer.
export async function testStaticExportDialog(assert: { equal: (actual: unknown, expected: unknown) => void }, renderer: { create: (element: React.ReactElement) => any; act: (fn: () => unknown) => Promise<void> }) {
  const { create, act } = renderer;
  const calls: StaticExportRequest[] = [];
  let resolve: ((value: any) => void) | undefined;
  const api: ApiClient = { ...unavailableApiClient, exportStaticSubscription: input => { calls.push(input); return new Promise(r => { resolve = r; }); } };
  const binding: NodeClientBinding = { node_id: 'node', client_id: 'client', inbound_ids: ['missing-from-draft'], enabled: true, created_at: '2026-10-09T00:00:00Z', updated_at: '2026-10-09T00:00:00Z' };
  let props = { clientId: 'client', nodeId: 'node', binding, inbounds: [], identityVersion: 'old' };
  const view = () => <ApiProvider client={api}><SubscriptionExportDialog {...props} /></ApiProvider>;
  let tree: any;
  await act(() => { tree = create(view()); });
  const button = (name: string) => tree.root.findAllByType('button').find((v: any) => v.children.join('') === name);
  const input = (name: string) => tree.root.find((v: any) => v.type === 'input' && v.props['aria-label'] === name);
  const click = async (name: string) => { assert.equal(button(name).props.disabled ?? false, false); await act(() => { button(name).props.onClick(); }); };
  const change = async (name: string, value: string) => { await act(() => { input(name).props.onChange({ target: { value } }); }); };
  const ready = async () => { await click('Export static links'); await change('Export host missing-from-draft', 'explicit.test'); await change('Export port missing-from-draft', '443'); };
  const result: StaticExportResult = { rows: [], artifact: { filename: 'xui-links.txt', media_type: 'text/plain; charset=utf-8', content: 'literal-link\n' } };
  await ready(); await click('Preview static links');
  assert.equal(calls[0].source, 'applied'); assert.equal(calls[0].selection[0].inbound_id, 'missing-from-draft');
  await act(() => { resolve!({ ok: true, value: result }); });
  assert.equal(button('Download xui-links.txt').props.disabled, false);
  let blob: Blob | undefined; let clicked = false;
  const oldURL = URL.createObjectURL, oldRevoke = URL.revokeObjectURL, oldDoc = globalThis.document;
  URL.createObjectURL = value => { blob = value as Blob; return 'blob:test'; }; URL.revokeObjectURL = () => {};
  Object.defineProperty(globalThis, 'document', { configurable: true, value: { createElement: () => ({ click: () => { clicked = true; } }) } });
  await click('Download xui-links.txt'); assert.equal(clicked, true); assert.equal(await blob!.text(), result.artifact!.content); assert.equal(calls.length, 1);
  URL.createObjectURL = oldURL; URL.revokeObjectURL = oldRevoke; Object.defineProperty(globalThis, 'document', { configurable: true, value: oldDoc });
  assert.equal(calls[0].format, 'raw');
  const format = async (value: 'raw' | 'base64') => { await act(() => { tree.root.find((v: any) => v.type === 'select' && v.props['aria-label'] === 'Export format').props.onChange({ target: { value } }); }); };
  await click('Preview static links'); const lateRaw = resolve!;
  await format('base64');
  await act(() => { lateRaw({ ok: true, value: result }); });
  assert.equal(button('Download xui-subscription-base64.txt').props.disabled, true);
  await click('Preview static links'); assert.equal(calls.at(-1)!.format, 'base64');
  const base64Result: StaticExportResult = { rows: [], artifact: { filename: 'xui-subscription-base64.txt', media_type: 'text/plain; charset=utf-8', content: 'bGl0ZXJhbC1saW5rCg==' } };
  await act(() => { resolve!({ ok: true, value: base64Result }); });
  const beforeDownload = calls.length;
  URL.createObjectURL = value => { blob = value as Blob; return 'blob:file'; }; URL.revokeObjectURL = () => {};
  Object.defineProperty(globalThis, 'document', { configurable: true, value: { createElement: () => ({ click: () => {} }) } });
  await click('Download xui-subscription-base64.txt'); assert.equal(await blob!.text(), base64Result.artifact!.content); assert.equal(calls.length, beforeDownload);
  URL.createObjectURL = oldURL; URL.revokeObjectURL = oldRevoke; Object.defineProperty(globalThis, 'document', { configurable: true, value: oldDoc });
  await click('Preview static links'); const lateBase64 = resolve!;
  await format('raw'); await act(() => { lateBase64({ ok: true, value: base64Result }); });
  assert.equal(button('Download xui-links.txt').props.disabled, true);
  await change('Export port missing-from-draft', '444'); assert.equal(button('Download xui-links.txt').props.disabled, true);
  await click('Preview static links'); const late = resolve!;
  await change('Export host missing-from-draft', 'new.test'); await act(() => { late({ ok: true, value: result }); }); assert.equal(button('Download xui-links.txt').props.disabled, true);
  await click('Preview static links'); const oldSource = resolve!;
  await act(() => { tree.root.find((v: any) => v.type === 'select' && v.props['aria-label'] === 'Export source').props.onChange({ target: { value: 'saved_draft' } }); });
  await act(() => { oldSource({ ok: true, value: result }); }); assert.equal(button('Download xui-links.txt').props.disabled, true);
  await click('Preview static links'); const oldSelection = resolve!;
  await act(() => { input('Export inbound missing-from-draft').props.onChange({ target: { checked: false } }); });
  await act(() => { oldSelection({ ok: true, value: result }); }); assert.equal(button('Download xui-links.txt').props.disabled, true);
  await act(() => { input('Export inbound missing-from-draft').props.onChange({ target: { checked: true } }); });
  for (const patch of [{ identityVersion: 'saved' }, { binding: { ...binding, updated_at: '2026-10-09T00:00:01Z' } }, { clientId: 'other' }, { nodeId: 'other' }]) {
    await click('Preview static links'); const pending = resolve!; props = { ...props, ...patch }; await act(() => { tree.update(view()); });
    await act(() => { pending({ ok: true, value: result }); }); assert.equal(tree.root.findAll((v: any) => v.props.role === 'dialog').length, 0); await ready();
  }
  // Three transport rows share one persisted Client-Node Binding and Blob.
  props = { ...props, clientId: 'client', nodeId: 'node', binding: { ...binding, inbound_ids: ['ws', 'grpc', 'xhttp'] } };
  await act(() => { tree.update(view()); });
  await click('Export static links');
  for (const [i, id] of ['ws', 'grpc', 'xhttp'].entries()) {
    await change('Export host ' + id, '127.0.0.1'); await change('Export port ' + id, String(23080 + i));
  }
  const previousCalls = calls.length;
  await click('Preview static links');
  assert.equal(calls[previousCalls].selection.map(s => s.inbound_id).join(','), 'ws,grpc,xhttp');
  const three = { rows: [], artifact: { filename: 'xui-links.txt', media_type: 'text/plain; charset=utf-8', content: 'vless://ws\nvless://grpc\nvless://xhttp\n' } };
  await act(() => { resolve!({ ok: true, value: three }); });
  URL.createObjectURL = value => { blob = value as Blob; return 'blob:three'; }; URL.revokeObjectURL = () => {};
  Object.defineProperty(globalThis, 'document', { configurable: true, value: { createElement: () => ({ click: () => {} }) } });
  await click('Download xui-links.txt'); assert.equal(await blob!.text(), three.artifact.content); assert.equal(calls.length, previousCalls + 1);
  URL.createObjectURL = oldURL; URL.revokeObjectURL = oldRevoke; Object.defineProperty(globalThis, 'document', { configurable: true, value: oldDoc });
  // Native requires an explicit single persisted selection and local port.
  await act(() => { tree.root.find((v: any) => v.type === 'select' && v.props['aria-label'] === 'Export format').props.onChange({ target: { value: 'xray_json' } }); });
  assert.equal(input('Local SOCKS port').props.value, '');
  assert.equal(button('Preview static links').props.disabled, true);
  await change('Local SOCKS port', '23484');
  assert.equal(button('Preview static links').props.disabled, true);
  for (const id of ['grpc', 'xhttp']) await act(() => { input('Export inbound ' + id).props.onChange({ target: { checked: false } }); });
  for (const invalid of ['', '0', '65536', '1.5']) { await change('Local SOCKS port', invalid); assert.equal(button('Preview static links').props.disabled, true); }
  await change('Local SOCKS port', '23484'); await click('Preview static links');
  assert.equal(calls.at(-1)!.format, 'xray_json'); assert.equal(calls.at(-1)!.local_socks_port, 23484); assert.equal(calls.at(-1)!.selection.length, 1);
  const native: StaticExportResult = { rows: [{ node_id: 'node', inbound_id: 'hy2', protocol: 'hysteria', label: 'GECKO', source: null,
    endpoint: { advertised_host: 'edge.test', advertised_port: 443, listen: null, listen_port: null },
    identity: { changed_since_source: false, read_at: '2026-10-28T00:00:00Z' }, binding: { present: true, enabled: true, selected: true, read_at: '2026-10-28T00:00:00Z' },
    center_b: { eligible: true, reason: '', expires_at: null, read_at: '2026-10-28T00:00:00Z' }, center_a: null,
    runtime: { state: 'unknown', revision_id: null, core_type: null, core_version: null, observed_at: null, read_at: '2026-10-28T00:00:00Z', node_a: null, client_b: null, decision: null },
    status: 'exportable', uri: null, reasons: [{ code: 'standard_uri_unavailable', message: 'GECKO requires native JSON' }] }], artifact: { filename: 'xui-xray-client.json', media_type: 'application/json', content: '{"literal":9007199254740993}\n' } };
  await act(() => { resolve!({ ok: true, value: native }); });
  assert.equal(tree.root.find((v: any) => v.type === 'pre' && v.props['aria-label'] === 'Xray client JSON preview').children.join(''), native.artifact!.content);
  URL.createObjectURL = value => { blob = value as Blob; return 'blob:native'; }; URL.revokeObjectURL = () => {};
  Object.defineProperty(globalThis, 'document', { configurable: true, value: { createElement: () => ({ click: () => {} }) } });
  const beforeNativeDownload = calls.length;
  await click('Download xui-xray-client.json'); assert.equal(await blob!.text(), native.artifact!.content); assert.equal(blob!.type, 'application/json'); assert.equal(calls.length, beforeNativeDownload);
  URL.createObjectURL = oldURL; URL.revokeObjectURL = oldRevoke; Object.defineProperty(globalThis, 'document', { configurable: true, value: oldDoc });
  await click('Preview static links'); const latePort = resolve!;
  await change('Local SOCKS port', '23584'); await act(() => { latePort({ ok: true, value: native }); });
  assert.equal(button('Download xui-xray-client.json').props.disabled, true);
  await click('Preview static links'); const lateNative = resolve!;
  await format('raw'); await act(() => { lateNative({ ok: true, value: native }); });
  assert.equal(button('Download xui-links.txt').props.disabled, true);
  await act(() => { tree.unmount(); });
}

export async function testAddToZIPInput(assert: { equal: (actual: unknown, expected: unknown) => void }, renderer: { create: (element: React.ReactElement) => any; act: (fn: () => unknown) => Promise<void> }) {
  const { create, act } = renderer;
  let added: StaticExportRequest | undefined, posts = 0, invalidations = 0;
  const api: ApiClient = { ...unavailableApiClient, exportStaticSubscription: async () => { posts++; return unavailableApiClient.exportStaticSubscription({ client_id: 'a', format: 'raw', selection: [] }); } };
  const binding: NodeClientBinding = { node_id: 'n', client_id: 'a', inbound_ids: ['v'], enabled: true, created_at: '2026-10-09T00:00:00Z', updated_at: '2026-10-09T00:00:00Z' };
  let tree: any;
  await act(() => { tree = create(<ApiProvider client={api}><SubscriptionExportDialog clientId="a" nodeId="n" binding={binding} inbounds={[]} identityVersion="saved" onAddToZIP={input => { added = input; }} onInvalidate={() => { invalidations++; }} /></ApiProvider>); });
  const button = (label: string) => tree.root.findAllByType('button').find((v: any) => v.children.join('') === label);
  await act(() => { button('Export static links').props.onClick(); });
  assert.equal(button('Add to ZIP').props.disabled, true);
  for (const [name, value] of [['host', 'edge.test'], ['port', '443']]) await act(() => { tree.root.find((v: any) => v.type === 'input' && v.props['aria-label'] === `Export ${name} v`).props.onChange({ target: { value } }); });
  assert.equal(button('Add to ZIP').props.disabled, false);
  await act(() => { button('Add to ZIP').props.onClick(); });
  assert.equal(added!.client_id, 'a'); assert.equal(added!.source, 'applied'); assert.equal(added!.format, 'raw'); assert.equal(added!.selection[0].inbound_id, 'v'); assert.equal(added!.selection[0].advertised.host, 'edge.test'); assert.equal(posts, 0); assert.equal(invalidations > 0, true);
  await act(() => { tree.unmount(); });
}
