import React from 'react';
import { ApiProvider } from '../../api';
import { unavailableApiClient } from '../../api/unavailableApiClient';
import { AllClientsExportDialog } from './AllClientsExportDialog';
import type { AllClientsExportResult, StaticExportRequest } from '../../api/types';
import type { ApiClient } from '../../api/ApiClient';

export async function testAllClientsExportDialog(assert: { equal: (actual: unknown, expected: unknown) => void }, renderer: { create: (element: React.ReactElement) => any; act: (fn: () => unknown) => Promise<void> }) {
  const { create, act } = renderer;
  let calls = 0, resolve: ((value: any) => void) | undefined;
  const api: ApiClient = { ...unavailableApiClient, exportAllClients: () => { calls++; return new Promise(r => { resolve = r; }); } };
  let clients: StaticExportRequest[] = [{ client_id: 'a', format: 'raw', selection: [] }, { client_id: 'b', format: 'base64', selection: [] }], version = 0, tree: any;
  const view = (client = api) => <ApiProvider client={client}><AllClientsExportDialog clients={clients} version={version} onRemove={id => { clients = clients.filter(v => v.client_id !== id); tree.update(view()); }} onClear={() => { clients = []; tree.update(view()); }} /></ApiProvider>;
  await act(() => { tree = create(view()); });
  const button = (label: string) => tree.root.findAllByType('button').find((v: any) => v.children.join('') === label);
  const click = async (label: string) => { assert.equal(button(label).props.disabled ?? false, false); await act(() => { button(label).props.onClick(); }); };
  const bytes = Uint8Array.from([80, 75, 3, 4, 0, 255, 128, 10]);
  const result: AllClientsExportResult = { clients: [{ client_id: 'a', entry_name: 'client-0001/xui-links.txt', result: { rows: [], artifact: { filename: 'xui-links.txt', media_type: 'text/plain; charset=utf-8', content: '原文本\n' } } }], artifact: { filename: 'xui-all-clients.zip', media_type: 'application/zip', encoding: 'base64', content: btoa(String.fromCharCode(...bytes)) } };
  await click('Open Client ZIP'); await click('Preview Client ZIP'); await act(() => { resolve!({ ok: true, value: result }); });
  assert.equal(tree.root.find((v: any) => v.props['aria-label'] === 'ZIP file preview a').children.join(''), '原文本\n');
  let blob: Blob | undefined;
  const oldURL = URL.createObjectURL, oldRevoke = URL.revokeObjectURL, oldDoc = globalThis.document;
  URL.createObjectURL = value => { blob = value as Blob; return 'blob:test'; }; URL.revokeObjectURL = () => {};
  Object.defineProperty(globalThis, 'document', { configurable: true, value: { createElement: () => ({ click: () => {} }) } });
  try { await click('Download xui-all-clients.zip'); assert.equal(blob!.type, 'application/zip'); assert.equal(Array.from(new Uint8Array(await blob!.arrayBuffer())).join(','), Array.from(bytes).join(',')); assert.equal(calls, 1); }
  finally { URL.createObjectURL = oldURL; URL.revokeObjectURL = oldRevoke; Object.defineProperty(globalThis, 'document', { configurable: true, value: oldDoc }); }
  await click('Preview Client ZIP'); const late = resolve!;
  await act(() => { version++; tree.update(view()); }); await act(() => { late({ ok: true, value: result }); }); assert.equal(button('Download xui-all-clients.zip').props.disabled, true);
  await click('Preview Client ZIP'); await act(() => { resolve!({ ok: true, value: { ...result, artifact: null } }); }); assert.equal(button('Download xui-all-clients.zip').props.disabled, true);
  await click('Preview Client ZIP'); const oldAPIResponse = resolve!;
  await act(() => { tree.update(view(unavailableApiClient)); });
  await act(() => { oldAPIResponse({ ok: true, value: result }); });
  assert.equal(button('Download xui-all-clients.zip').props.disabled, true);
  await act(() => { tree.update(view()); });
  await click('Preview Client ZIP'); const unmountedResponse = resolve!;
  await act(() => { tree.unmount(); });
  await act(() => { unmountedResponse({ ok: true, value: result }); });
  await act(() => { tree = create(view()); }); await click('Open Client ZIP');
  await click('Remove a from ZIP'); assert.equal(clients.length, 1); await click('Clear ZIP collection'); assert.equal(button('Preview Client ZIP').props.disabled, true);
  await act(() => { tree.unmount(); });
}
