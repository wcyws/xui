import React from 'react';
import { ApiProvider } from '../../api';
import { unavailableApiClient } from '../../api/unavailableApiClient';
import { SubscriptionExportDialog } from './SubscriptionExportDialog';
import type { StaticExportRequest, StaticExportResult, NodeClientBinding, DraftInbound } from '../../api/types';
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
  const ready = async () => { await click('导出静态链接'); await change('对外主机地址 · missing-from-draft', 'explicit.test'); await change('对外端口 · missing-from-draft', '443'); };
  const result: StaticExportResult = { rows: [], artifact: { filename: 'xui-links.txt', media_type: 'text/plain; charset=utf-8', content: 'literal-link\n' } };
  await ready();
  const uriTrust = () => {
    const markup = JSON.stringify(tree.toJSON());
    assert.equal(/官方 Hysteria URI.*CA 和服务器名称.*还必须匹配该指纹/.test(markup), true);
    assert.equal(/私有 CA.*客户端另行明确配置/.test(markup), true);
  };
  uriTrust(); await click('预览静态链接');
  assert.equal(calls[0].source, 'applied'); assert.equal(calls[0].selection[0].inbound_id, 'missing-from-draft');
  await act(() => { resolve!({ ok: true, value: result }); });
  assert.equal(button('下载 xui-links.txt').props.disabled, false);
  let blob: Blob | undefined; let clicked = false;
  const oldURL = URL.createObjectURL, oldRevoke = URL.revokeObjectURL, oldDoc = globalThis.document;
  URL.createObjectURL = value => { blob = value as Blob; return 'blob:test'; }; URL.revokeObjectURL = () => {};
  Object.defineProperty(globalThis, 'document', { configurable: true, value: { createElement: () => ({ click: () => { clicked = true; } }) } });
  await click('下载 xui-links.txt'); assert.equal(clicked, true); assert.equal(await blob!.text(), result.artifact!.content); assert.equal(calls.length, 1);
  URL.createObjectURL = oldURL; URL.revokeObjectURL = oldRevoke; Object.defineProperty(globalThis, 'document', { configurable: true, value: oldDoc });
  assert.equal(calls[0].format, 'raw');
  const format = async (value: 'raw' | 'base64') => { await act(() => { tree.root.find((v: any) => v.type === 'select' && v.props['aria-label'] === '导出格式').props.onChange({ target: { value } }); }); };
  await click('预览静态链接'); const lateRaw = resolve!;
  await format('base64');
  uriTrust();
  await act(() => { lateRaw({ ok: true, value: result }); });
  assert.equal(button('下载 xui-subscription-base64.txt').props.disabled, true);
  await click('预览静态链接'); assert.equal(calls.at(-1)!.format, 'base64');
  const base64Result: StaticExportResult = { rows: [], artifact: { filename: 'xui-subscription-base64.txt', media_type: 'text/plain; charset=utf-8', content: 'bGl0ZXJhbC1saW5rCg==' } };
  await act(() => { resolve!({ ok: true, value: base64Result }); });
  const beforeDownload = calls.length;
  URL.createObjectURL = value => { blob = value as Blob; return 'blob:file'; }; URL.revokeObjectURL = () => {};
  Object.defineProperty(globalThis, 'document', { configurable: true, value: { createElement: () => ({ click: () => {} }) } });
  await click('下载 xui-subscription-base64.txt'); assert.equal(await blob!.text(), base64Result.artifact!.content); assert.equal(calls.length, beforeDownload);
  URL.createObjectURL = oldURL; URL.revokeObjectURL = oldRevoke; Object.defineProperty(globalThis, 'document', { configurable: true, value: oldDoc });
  await click('预览静态链接'); const lateBase64 = resolve!;
  await format('raw'); await act(() => { lateBase64({ ok: true, value: base64Result }); });
  assert.equal(button('下载 xui-links.txt').props.disabled, true);
  await change('对外端口 · missing-from-draft', '444'); assert.equal(button('下载 xui-links.txt').props.disabled, true);
  await click('预览静态链接'); const late = resolve!;
  await change('对外主机地址 · missing-from-draft', 'new.test'); await act(() => { late({ ok: true, value: result }); }); assert.equal(button('下载 xui-links.txt').props.disabled, true);
  await click('预览静态链接'); const oldSource = resolve!;
  await act(() => { tree.root.find((v: any) => v.type === 'select' && v.props['aria-label'] === '导出来源').props.onChange({ target: { value: 'saved_draft' } }); });
  await act(() => { oldSource({ ok: true, value: result }); }); assert.equal(button('下载 xui-links.txt').props.disabled, true);
  await click('预览静态链接'); const oldSelection = resolve!;
  await act(() => { input('导出入站 missing-from-draft').props.onChange({ target: { checked: false } }); });
  await act(() => { oldSelection({ ok: true, value: result }); }); assert.equal(button('下载 xui-links.txt').props.disabled, true);
  await act(() => { input('导出入站 missing-from-draft').props.onChange({ target: { checked: true } }); });
  for (const patch of [{ identityVersion: 'saved' }, { binding: { ...binding, updated_at: '2026-10-09T00:00:01Z' } }, { clientId: 'other' }, { nodeId: 'other' }]) {
    await click('预览静态链接'); const pending = resolve!; props = { ...props, ...patch }; await act(() => { tree.update(view()); });
    await act(() => { pending({ ok: true, value: result }); }); assert.equal(tree.root.findAll((v: any) => v.props.role === 'dialog').length, 0); await ready();
  }
  // Three transport rows share one persisted Client-Node Binding and Blob.
  props = { ...props, clientId: 'client', nodeId: 'node', binding: { ...binding, inbound_ids: ['ws', 'grpc', 'xhttp'] } };
  await act(() => { tree.update(view()); });
  await click('导出静态链接');
  for (const [i, id] of ['ws', 'grpc', 'xhttp'].entries()) {
    await change('对外主机地址 · ' + id, '127.0.0.1'); await change('对外端口 · ' + id, String(23080 + i));
  }
  const previousCalls = calls.length;
  await click('预览静态链接');
  assert.equal(calls[previousCalls].selection.map(s => s.inbound_id).join(','), 'ws,grpc,xhttp');
  const three = { rows: [], artifact: { filename: 'xui-links.txt', media_type: 'text/plain; charset=utf-8', content: 'vless://ws\nvless://grpc\nvless://xhttp\n' } };
  await act(() => { resolve!({ ok: true, value: three }); });
  URL.createObjectURL = value => { blob = value as Blob; return 'blob:three'; }; URL.revokeObjectURL = () => {};
  Object.defineProperty(globalThis, 'document', { configurable: true, value: { createElement: () => ({ click: () => {} }) } });
  await click('下载 xui-links.txt'); assert.equal(await blob!.text(), three.artifact.content); assert.equal(calls.length, previousCalls + 1);
  URL.createObjectURL = oldURL; URL.revokeObjectURL = oldRevoke; Object.defineProperty(globalThis, 'document', { configurable: true, value: oldDoc });
  // Native requires an explicit single persisted selection and local port.
  await act(() => { tree.root.find((v: any) => v.type === 'select' && v.props['aria-label'] === '导出格式').props.onChange({ target: { value: 'xray_json' } }); });
  assert.equal(/Xray 匹配该指纹即可独立验证.*未指定指纹时按 CA 和服务器名称验证/.test(JSON.stringify(tree.toJSON())), true);
  assert.equal(input('本地 SOCKS 端口').props.value, '');
  assert.equal(button('预览静态链接').props.disabled, true);
  await change('本地 SOCKS 端口', '23484');
  assert.equal(button('预览静态链接').props.disabled, true);
  for (const id of ['grpc', 'xhttp']) await act(() => { input('导出入站 ' + id).props.onChange({ target: { checked: false } }); });
  for (const invalid of ['', '0', '65536', '1.5']) { await change('本地 SOCKS 端口', invalid); assert.equal(button('预览静态链接').props.disabled, true); }
  await change('本地 SOCKS 端口', '23484'); await click('预览静态链接');
  assert.equal(calls.at(-1)!.format, 'xray_json'); assert.equal(calls.at(-1)!.local_socks_port, 23484); assert.equal(calls.at(-1)!.selection.length, 1);
  const native: StaticExportResult = { rows: [{ node_id: 'node', inbound_id: 'hy2', protocol: 'hysteria', label: 'GECKO', source: null,
    endpoint: { advertised_host: 'edge.test', advertised_port: 443, listen: null, listen_port: null },
    identity: { changed_since_source: false, read_at: '2026-10-28T00:00:00Z' }, binding: { present: true, enabled: true, selected: true, read_at: '2026-10-28T00:00:00Z' },
    center_b: { eligible: true, reason: '', expires_at: null, read_at: '2026-10-28T00:00:00Z' }, center_a: null,
    runtime: { state: 'unknown', revision_id: null, core_type: null, core_version: null, observed_at: null, read_at: '2026-10-28T00:00:00Z', node_a: null, client_b: null, decision: null },
    status: 'exportable', uri: null, reasons: [
      { code: 'node_policy_missing', message: 'Center Node A policy is unknown' },
      { code: 'standard_uri_unavailable', path: 'compiled.inbounds[0].streamSettings.finalmask.udp', message: 'GECKO requires native JSON' },
    ] }], artifact: { filename: 'xui-xray-client.json', media_type: 'application/json', content: '{"literal":9007199254740993}\n' } };
  const originalNative = JSON.stringify(native);
  const expectReason = (code: string, text: string) => assert.equal(tree.root.findAllByType('p').map((v: any) => v.children.join('')).find((message: string) => message.startsWith(code)), text);
  await act(() => { resolve!({ ok: true, value: native }); });
  expectReason('node_policy_missing', 'node_policy_missing: 中心节点额度 A 策略未知');
  expectReason('standard_uri_unavailable', 'standard_uri_unavailable · compiled.inbounds[0].streamSettings.finalmask.udp: GECKO requires native JSON');
  assert.equal(tree.root.findByType('h4').children.join(''), 'GECKO · 可导出');
  assert.equal(tree.root.find((v: any) => v.type === 'pre' && v.props['aria-label'] === 'Xray 客户端 JSON 预览').children.join(''), native.artifact!.content);
  URL.createObjectURL = value => { blob = value as Blob; return 'blob:native'; }; URL.revokeObjectURL = () => {};
  Object.defineProperty(globalThis, 'document', { configurable: true, value: { createElement: () => ({ click: () => {} }) } });
  const beforeNativeDownload = calls.length;
  await click('下载 xui-xray-client.json'); assert.equal(await blob!.text(), native.artifact!.content); assert.equal(blob!.type, 'application/json'); assert.equal(calls.length, beforeNativeDownload);
  URL.createObjectURL = oldURL; URL.revokeObjectURL = oldRevoke; Object.defineProperty(globalThis, 'document', { configurable: true, value: oldDoc });
  assert.equal(JSON.stringify(native), originalNative);
  for (const example of [
    { status: 'blocked', statusLabel: '已阻止', reason: { code: 'server_name_required', message: 'Explicit TLS server name is required' }, text: 'server_name_required: 需要填写明确 TLS / REALITY 服务器名称（SNI）' },
    { status: 'unsupported', statusLabel: '暂不支持', reason: { code: 'unsupported_parameter', path: 'compiled.inbounds[0].tls', message: 'This source parameter cannot be represented by the selected static client format' }, text: 'unsupported_parameter · compiled.inbounds[0].tls: 所选静态格式无法完整表示该配置参数' },
    { status: 'blocked', statusLabel: '已阻止', reason: { code: 'no_applied_revision', message: 'Selected configuration source is unavailable' }, text: 'no_applied_revision: 此节点尚无已应用版本' },
  ] as const) {
    await click('预览静态链接');
    const rejected: StaticExportResult = { rows: [{ ...native.rows[0], status: example.status, uri: null, reasons: [example.reason] }], artifact: null };
    const original = JSON.stringify(rejected);
    await act(() => { resolve!({ ok: true, value: rejected }); });
    expectReason(example.reason.code, example.text);
    assert.equal(tree.root.findByType('h4').children.join(''), `GECKO · ${example.statusLabel}`);
    assert.equal(button('下载 xui-xray-client.json').props.disabled, true);
    assert.equal(tree.root.findAll((v: any) => v.props['aria-label'] === 'Xray 客户端 JSON 预览' || v.props['aria-label'] === 'URI 预览 hy2').length, 0);
    assert.equal(JSON.stringify(rejected), original);
  }
  await click('预览静态链接'); const latePort = resolve!;
  await change('本地 SOCKS 端口', '23584'); await act(() => { latePort({ ok: true, value: native }); });
  assert.equal(button('下载 xui-xray-client.json').props.disabled, true);
  await click('预览静态链接'); const lateNative = resolve!;
  await format('raw'); await act(() => { lateNative({ ok: true, value: native }); });
  assert.equal(button('下载 xui-links.txt').props.disabled, true);
  await act(() => { tree.unmount(); });
}

// The #2298 opt-in proof supplies actual production router responses and their
// matching requests. Only the HTTP transport is simulated here; the normal
// dialog must download those exact bytes without rebuilding them or re-POSTing.
export async function testSingBoxHY2Downloads(
  assert: { equal: (actual: unknown, expected: unknown) => void; deepEqual: (actual: unknown, expected: unknown) => void },
  renderer: { create: (element: React.ReactElement) => any; act: (fn: () => unknown) => Promise<void> },
  binding: NodeClientBinding, inbounds: DraftInbound[],
  proofs: { request: StaticExportRequest; result: StaticExportResult }[],
) {
  const { create, act } = renderer;
  const calls: StaticExportRequest[] = [];
  const first = proofs[0].request;
  const selected = first.selection[0];
  const api: ApiClient = { ...unavailableApiClient, exportStaticSubscription: async input => {
    calls.push(input);
    const proof = proofs.find(p => p.request.format === input.format)!;
    assert.deepEqual(input, proof.request);
    return { ok: true, value: proof.result };
  } };
  let tree: any;
  await act(() => { tree = create(<ApiProvider client={api}><SubscriptionExportDialog clientId={first.client_id}
    nodeId={selected.node_id} binding={binding} inbounds={inbounds} identityVersion="original" /></ApiProvider>); });
  const button = (name: string) => tree.root.findAllByType('button').find((v: any) => v.children.join('') === name);
  const control = (type: string, name: string) => tree.root.find((v: any) => v.type === type && v.props['aria-label'] === name);
  const click = async (name: string) => { assert.equal(button(name).props.disabled ?? false, false); await act(() => button(name).props.onClick()); };
  const change = async (type: string, name: string, value: string) => { await act(() => control(type, name).props.onChange({ target: { value } })); };
  let blob: Blob | undefined;
  const oldURL = URL.createObjectURL, oldRevoke = URL.revokeObjectURL, oldDoc = globalThis.document;
  try {
    URL.createObjectURL = value => { blob = value as Blob; return 'blob:hy2'; };
    URL.revokeObjectURL = () => {};
    Object.defineProperty(globalThis, 'document', { configurable: true, value: { createElement: () => ({ click: () => {} }) } });
    await click('导出静态链接');
    await change('select', '导出来源', 'saved_draft');
    await change('input', '对外主机地址 · ' + selected.inbound_id, selected.advertised.host);
    await change('input', '对外端口 · ' + selected.inbound_id, String(selected.advertised.port));
    await change('input', 'TLS 服务器名称 · ' + selected.inbound_id, selected.tls.server_name);
    await change('input', '叶证书 SHA256 指纹（可选） · ' + selected.inbound_id, selected.tls.pin_sha256!);
    for (const proof of proofs) {
      await change('select', '导出格式', proof.request.format);
      if (proof.request.format === 'xray_json') await change('input', '本地 SOCKS 端口', String(proof.request.local_socks_port));
      const before = calls.length;
      await click('预览静态链接');
      assert.equal(calls.length, before + 1);
      const artifact = proof.result.artifact!;
      await click('下载 ' + artifact.filename);
      assert.equal(await blob!.text(), artifact.content);
      assert.equal(blob!.type, artifact.media_type);
      assert.equal(calls.length, before + 1);
    }
  } finally {
    URL.createObjectURL = oldURL; URL.revokeObjectURL = oldRevoke;
    Object.defineProperty(globalThis, 'document', { configurable: true, value: oldDoc });
    await act(() => tree.unmount());
  }
}

export async function testAddToZIPInput(assert: { equal: (actual: unknown, expected: unknown) => void }, renderer: { create: (element: React.ReactElement) => any; act: (fn: () => unknown) => Promise<void> }) {
  const { create, act } = renderer;
  let added: StaticExportRequest | undefined, posts = 0, invalidations = 0;
  const api: ApiClient = { ...unavailableApiClient, exportStaticSubscription: async () => { posts++; return unavailableApiClient.exportStaticSubscription({ client_id: 'a', format: 'raw', selection: [] }); } };
  const binding: NodeClientBinding = { node_id: 'n', client_id: 'a', inbound_ids: ['v'], enabled: true, created_at: '2026-10-09T00:00:00Z', updated_at: '2026-10-09T00:00:00Z' };
  let tree: any;
  await act(() => { tree = create(<ApiProvider client={api}><SubscriptionExportDialog clientId="a" nodeId="n" binding={binding} inbounds={[]} identityVersion="saved" onAddToZIP={input => { added = input; }} onInvalidate={() => { invalidations++; }} /></ApiProvider>); });
  const button = (label: string) => tree.root.findAllByType('button').find((v: any) => v.children.join('') === label);
  await act(() => { button('导出静态链接').props.onClick(); });
  assert.equal(button('加入 ZIP').props.disabled, true);
  for (const [name, value] of [['对外主机地址', 'edge.test'], ['对外端口', '443']]) await act(() => { tree.root.find((v: any) => v.type === 'input' && v.props['aria-label'] === `${name} · v`).props.onChange({ target: { value } }); });
  assert.equal(button('加入 ZIP').props.disabled, false);
  await act(() => { button('加入 ZIP').props.onClick(); });
  assert.equal(added!.client_id, 'a'); assert.equal(added!.source, 'applied'); assert.equal(added!.format, 'raw'); assert.equal(added!.selection[0].inbound_id, 'v'); assert.equal(added!.selection[0].advertised.host, 'edge.test'); assert.equal(posts, 0); assert.equal(invalidations > 0, true);
  await act(() => { tree.unmount(); });
}
