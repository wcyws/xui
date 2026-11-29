import assert from 'node:assert/strict';
import { readFileSync } from 'node:fs';
import { fileURLToPath } from 'node:url';
import React from 'react';
import { MemoryRouter, Routes, Route, useNavigate } from 'react-router-dom';
import { act, create } from 'react-test-renderer';
import { parse, stringify } from 'lossless-json';
import { createServer } from 'vite';

const vite = await createServer({
  root: fileURLToPath(new URL('..', import.meta.url)),
  server: { middlewareMode: true, hmr: false },
  optimizeDeps: { noDiscovery: true, include: [] }, appType: 'custom',
});
const originalFetch = globalThis.fetch;
let renderer;
try {
  globalThis.IS_REACT_ACT_ENVIRONMENT = true;
  const { XrayPage } = await vite.ssrLoadModule('/src/pages/XrayPage.tsx');
  const { ApiProvider } = await vite.ssrLoadModule('/src/api/context.tsx');
  const { restApiClient } = await vite.ssrLoadModule('/src/api/restApiClient.ts');
  if (process.env.XUI_SINGBOX_TLS_ONLY === '1') {
    // Only HTTP transport is simulated here; when supplied, the readback and
    // three validation outcomes are actual router/SQLite/SSH proof artifacts.
    const timestamp = '2026-11-25T08:12:34Z';
    const targetProof = process.env.XUI_TLS_TARGET_PROOF_DIR;
    const proof = name => parse(readFileSync(`${targetProof}/${name}`, 'utf8'));
    const view = targetProof ? proof('draft-view.json') : process.env.XUI_TLS_REOPEN_FROM ? parse(readFileSync(process.env.XUI_TLS_REOPEN_FROM, 'utf8')) : {
      draft: { node_id: 'tls-page-node', draft_version: 7, created_at: timestamp, updated_at: timestamp, last_applied_revision: '',
        document: { schema_version: 'xui-draft/v1', core: { core_type: 'sing-box', target_version: '1.14.4', api_address: '127.0.0.1:23110' },
          inbounds: [{ id: 'ib-orchid', tag: 'orchid-page', protocol: 'vless', port: 23109, listen: '127.0.0.1', default_outbound_id: 'ob-orchid',
            protocol_config: { decryption: 'none' }, advertised_address: 'orchid-page.example.test', transport: { Kind: 'raw', Raw: {} },
            security: { Kind: 'tls', TLS: { ServerName: 'orchid-page.example.test', Certificates: [{ certificateFile: '/srv/node-orchid/page.crt', keyFile: '/srv/node-orchid/page.key', usage: 'encipherment' }] } } }],
          outbounds: [{ id: 'ob-orchid', tag: 'orchid-direct', protocol: 'freedom' }], raw_patch: { present: false, value: null } } }, node_clients: [],
    };
    let stored = view.draft;
    const nodeId = stored.node_id;
    const path = `/api/v1/nodes/${encodeURIComponent(nodeId)}/draft`;
    const validationError = process.env.XUI_TLS_VALIDATE_ERROR_FROM ? parse(readFileSync(process.env.XUI_TLS_VALIDATE_ERROR_FROM, 'utf8')) : {
      code: 'UNAVAILABLE', message: 'TLS 证书与私钥路径指向目标节点文件，本次未能在所选节点执行 sing-box 1.14.4 官方校验。',
    };
    const calls = [];
    const response = (data, status = 200) => new Response(stringify(data), { status });
    const envelope = data => ({ ok: true, request_id: 'tls-page-proof', data });
    const passed = targetProof ? proof('paired-response.json') : envelope({ valid: true, findings: [] });
    const rejected = targetProof ? proof('wrong-key-response.json') : envelope({ valid: false, findings: [{
      severity: 'error', code: 'singbox.config_rejected', path: 'config', message: '所选节点的 sing-box 1.14.4 官方校验拒绝本次编译配置。',
    }] });
    const unavailable = targetProof ? proof('missing-binary-response.json') : { ok: false, request_id: 'tls-node-check-unavailable', error: validationError };
    let validationResponse = passed;
    globalThis.fetch = async (url, options) => {
      calls.push([url, options]);
      if (url === '/api/v1/nodes') return response(envelope([{ id: nodeId, alias: 'Orchid', host: 'example.test', ssh_port: 22,
        credential_id: 'fixture', created_at: timestamp, updated_at: timestamp }]));
      if (url === '/api/v1/core/versions?core=sing-box') return response(envelope({ versions: [], read_at: timestamp }));
      if (url === path && options.method === 'GET') return response(envelope({ draft: stored, node_clients: view.node_clients }));
      if (url === path && options.method === 'PATCH') {
        stored = { ...stored, draft_version: Number(stored.draft_version) + 1, document: { ...stored.document, ...parse(options.body) } };
        return response(envelope(stored));
      }
      assert.equal(url, `${path}/validate`);
      assert.equal(options.method, 'POST');
      assert.equal(options.body, '{}');
      return response(validationResponse, validationResponse.ok ? 200 : 503);
    };
    const mount = async () => act(async () => {
      renderer = create(React.createElement(ApiProvider, { client: restApiClient },
        React.createElement(MemoryRouter, { initialEntries: [`/nodes/${encodeURIComponent(nodeId)}/xray`], future: { v7_startTransition: true, v7_relativeSplatPath: true } },
          React.createElement(Routes, null, React.createElement(Route, { path: '/nodes/:nodeId/xray', element: React.createElement(XrayPage) })))));
    });
    const control = (label, type = 'input') => renderer.root.findAllByType('label').find(row => row.children[0] === label)?.findByType(type);
    const button = label => renderer.root.findAllByType('button').find(row => row.children.includes(label));
    const click = async label => {
      assert.equal(button(label).props.disabled ?? false, false, label);
      await act(async () => { await button(label).props.onClick(); });
    };
    await mount();
    const original = stored.document.inbounds[0];
    const originalCert = original.security.TLS.Certificates[0];
    const hy2 = original.protocol === 'hysteria2';
    assert.equal(control('入站协议', 'select').props.value, original.protocol);
    assert.equal(control('入站协议', 'select').props.disabled, true);
    assert.equal(control('传输方式', 'select').props.value, original.transport.Kind);
    if (original.transport.Kind === 'ws') assert.equal(control('WebSocket 路径').props.value, original.transport.WS.Path);
    if (original.transport.Kind === 'grpc') assert.equal(control('gRPC 服务名').props.value, original.transport.GRPC.ServiceName);
    assert.equal(control('安全方式', 'select').props.value, 'tls');
    if (hy2) {
      assert.equal(control('传输方式', 'select').props.disabled, true);
      assert.equal(control('安全方式', 'select').props.disabled, true);
      assert.match(JSON.stringify(renderer.toJSON()), /Hysteria2.*QUIC.*UDP/);
    }
    assert.equal(control('证书文件路径').props.value, originalCert.certificateFile);
    assert.equal(control('私钥文件路径').props.value, originalCert.keyFile);
    const count = calls.length;
    const nextCert = originalCert.certificateFile + '.edited';
    await act(async () => control('证书文件路径').props.onChange({ target: { value: nextCert } }));
    assert.equal(calls.length, count);
    await click('更新本地草稿');
    assert.equal(calls.length, count);
    assert.equal(stored.document.inbounds[0].security.TLS.Certificates[0].certificateFile, originalCert.certificateFile);
    await click('保存草稿');
    assert.equal(calls.at(-1)[0], path);
    assert.equal(calls.at(-1)[1].method, 'PATCH');
    const expected = [{ ...original, security: { ...original.security, TLS: { ...original.security.TLS, Certificates: [{ ...originalCert, certificateFile: nextCert }] } } }];
    assert.deepEqual(Object.keys(parse(calls.at(-1)[1].body)), ['inbounds']);
    assert.equal(stringify(stored.document.inbounds), stringify(expected));
    await act(async () => renderer.unmount());
    await mount();
    assert.equal(control('安全方式', 'select').props.value, 'tls');
    assert.equal(control('证书文件路径').props.value, nextCert);
    assert.equal(control('私钥文件路径').props.value, originalCert.keyFile);
    const markup = () => JSON.stringify(renderer.toJSON());
    assert.doesNotMatch(markup(), /节点读取失败|Xray 配置读取失败/);
    assert.match(markup(), /仅保存引用，不上传证书或私钥/);
    assert.match(markup(), /保存草稿后.*校验已保存草稿.*所选节点/);
    assert.doesNotMatch(markup(), /节点侧官方校验暂不可用/);

    // Replay the exact production saved state and actual responses, even if
    // the page's previous readback has become stale. A local form edit must
    // not be sent as the validation input or decide the execution location.
    if (targetProof) stored = view.draft;
    const saved = stringify(stored);
    const afterSave = calls.length;
    if (hy2) {
      await act(async () => control('证书文件路径').props.onChange({ target: { value: nextCert + '.unsaved' } }));
    } else {
      await act(async () => control('安全方式', 'select').props.onChange({ target: { value: 'none' } }));
    }
    await click('更新本地草稿');
    assert.equal(calls.length, afterSave);
    await click('校验已保存草稿');
    assert.match(markup(), /草稿校验通过/);
    assert.match(markup(), /后端本次读取的已保存目标版本.*TLS.*所选节点.*无 TLS.*中心/);
    assert.doesNotMatch(markup(), /sing-box 1\.14\.[45] 官方校验通过/);
    assert.doesNotMatch(markup(), /所选节点官方校验通过|草稿操作失败/);
    validationResponse = rejected;
    await click('校验已保存草稿');
    assert.match(markup(), /sing-box 官方校验拒绝/);
    assert.ok(markup().includes(rejected.data.findings[0].message));
    assert.doesNotMatch(markup(), /草稿校验通过|草稿操作失败/);
    validationResponse = unavailable;
    await click('校验已保存草稿');
    assert.match(markup(), /草稿操作失败/);
    assert.ok(markup().includes(unavailable.error.message));
    assert.doesNotMatch(markup(), /草稿校验通过|模型校验通过|sing-box 官方校验拒绝/);
    assert.equal(renderer.root.findAll(entry => entry.props['aria-label'] === '已保存草稿校验').length, 0);
    validationResponse = passed;
    await click('校验已保存草稿');
    assert.match(markup(), /草稿校验通过/);
    assert.doesNotMatch(markup(), /草稿操作失败/);
    assert.equal(button('编译已保存草稿').props.disabled, false);
    assert.equal(stringify(stored), saved);
    console.log(`sing-box ${original.transport.Kind} TLS page: Save/reopen, saved-only validation → pass/reject/unavailable/pass with stale results cleared (HTTP transport simulated${targetProof ? ', actual production response artifacts' : ''}): PASS`);
  } else if (process.env.XUI_DRAFT_EXPORT_ONLY === '1') {
    const { runDraftExportPageTest } = await import('./DraftExport.component.test.mjs');
    await runDraftExportPageTest(vite);
  } else if (process.env.XUI_CFXHTTP_ONLY === '1') {
    const {runPresetPageTest}=await import('./CFXHTTPPresetEditor.component.test.mjs');
    await runPresetPageTest(vite);
  } else {
  const timestamp = '2026-10-03T01:02:03Z';
  const nodeId = 'node/alpha ?';
  const path = `/api/v1/nodes/${encodeURIComponent(nodeId)}/draft`;
  const calls = [];
  const nodes = [{ id: nodeId, alias: 'Alpha', host: 'example.test', ssh_port: 22,
    credential_id: 'credential', created_at: timestamp, updated_at: timestamp }];
  if (process.env.XUI_WARP_ONLY === '1') nodes.push({ ...nodes[0], id: 'warp-beta', alias: 'Beta' });
  let stored = parse(`{
    "node_id":"${nodeId}","draft_version":4,"created_at":"${timestamp}","updated_at":"${timestamp}",
    "last_applied_revision":"old-applied-id",
    "document":{"schema_version":"xui-draft/v1",
      "inbounds":[{"id":"ib-a","tag":"input","protocol":"vless","port":443,
        "profile_refs":[{"profile_id":"original-profile"}],"protocol_config":{"decryption":"none"},
        "transport":{"Kind":"ws","Raw":null,"WS":{"Host":"keep.test","Path":"/kept","Headers":{"Custom":"Keep"},"AcceptProxyProtocol":false}},
        "security":{"Kind":"none","TLS":null,"Reality":null},"sockopt":{"mark":0,"tcpFastOpen":false},
        "final_mask":{"tcp":[],"udp":[],"quicParams":null},"xmux":{"hKeepAlivePeriod":0}}],
      "outbounds":[{"id":"ob-a","tag":"direct","protocol":"freedom","freedom":{"user_level":0},"mux":{"enabled":false}}],
      "core":{"core_type":"xray","target_version":"explicit","api_address":"127.0.0.1:19085"},
      "raw_patch":{"present":true,"value":{"big":9007199254740993123,"decimal":2.370,"zero":0,"flag":false,"nil":null}}}}
  `);
  const nodeClients = [{ ClientID: 'client-a', XrayUserStatIdentity: 'stable-stat',
    Binding: { NodeID: nodeId, ClientID: 'client-a', InboundIDs: ['ib-a'], Enabled: true,
      CreatedAt: timestamp, UpdatedAt: timestamp } }];
  const runtime = { applied: 'old-applied-id', tasks: [], revisions: [], clients: nodeClients, quota: 42 };
  const runtimeBefore = stringify(runtime);
  const envelope = (data) => ({ ok: true, request_id: 'req-draft', data });
  const response = (body, status = 200) => new Response(stringify(body), { status });
  const backendError = { ok: false, request_id: 'req-failure', error: { code: 'INTERNAL_ERROR',
    message: 'Profile resolver failed', details: { path: 'profile_refs', phase: 'resolve' } } };
  let pairRequests=[];
  let deferPair=false, failPair=false;
  let shortIDRequests=[], deferShortID=false;
  let failSave = false;
  let failXHTTPTransport = false;
  let deferSave = false, finishSave;
  let failRead = false, failRestore = false;
  let failCompile = false;
  let finishCompile;
  let deferCompile = false;
  let deferWarp = false, failWarp = false;
  const warpRequests = [];
  const warpParameters = {
    account: { device_id: 'private-device', access_token: 'private-token', private_key: 'source-private', license_key: '', client_id: 'AQID' },
    wireguard: { private_key: 'source-private', addresses: ['172.16.0.8/32'],
      peers: [{ endpoint: 'actual.test:2408', public_key: 'actual-peer' }], reserved: 'AQID', mtu: 1420,
      no_kernel_tun: true, domain_strategy: 'ForceIPv4v6' },
  };
  let report = { valid: false, findings: [{ severity: 'error', code: 'model.invalid',
    message: 'model failed', object_id: 'ib-a', object_type: 'inbound', path: 'inbounds[0].tag' }] };
  const compiled = () => ({ node_id: nodeId, core_type: 'xray', target_version: 'explicit',
    api_address: '127.0.0.1:19085', config: { persisted: stored.document.raw_patch.value },
    json: { persisted: stored.document.raw_patch.value },
    client_identities: [{ ClientID: 'client-a', CoreEmail: 'stable-stat' }],
    inbound_bindings: [{ InboundID: 'ib-a', Tag: 'input', Protocol: 'vless', ClientIDs: ['client-a'] }],
    outbound_identities: [{ OutboundID: 'ob-a', Tag: 'direct', Protocol: 'freedom' }],
    service_identities: null, relay_outbounds: null,
    warnings: [{ code: 'warning', message: 'keep warning', object_id: 'ib-a', path: 'path-original' }],
    validation: { valid: true, findings: [] }, trace: { 'ib-a': { field: ['/inbounds/0'] } },
  });
  globalThis.fetch = async (url, options) => {
    calls.push([url, options]);
    if (url === '/api/v1/warp/generate' || url === '/api/v1/warp/import') {
      const result = () => failWarp ? response({ ok: false, request_id: 'warp-import-denied',
        error: { code: 'UNAVAILABLE', message: 'WARP import: http (HTTP 401)' } }, 503) : response(envelope(warpParameters));
      const row = { url, body: JSON.parse(options.body), signal: options.signal, resolve: null };
      warpRequests.push(row);
      if (deferWarp) return new Promise(resolve => { row.resolve = () => resolve(result()); });
      return result();
    }
    if (process.env.XUI_WARP_ONLY === '1' && url === '/api/v1/nodes/warp-beta/draft') {
      return response(envelope({ draft: { ...stored, node_id: 'warp-beta' }, node_clients: [] }));
    }
    if (url === '/api/v1/security/reality/short-id') {
      assert.equal(options.method,'POST');assert.equal(Object.hasOwn(options,'body'),false);
      if(deferShortID)return new Promise(resolve=>shortIDRequests.push({signal:options.signal,resolve:()=>resolve(response(envelope({short_id:'fedcba9876543210'})))}));
      return response(envelope({short_id:'0123456789abcdef'}));
    }
    if (url === '/api/v1/security/reality/keypair') {
      assert.equal(options.method,'POST');assert.equal(Object.hasOwn(options,'body'),false);
      if(deferPair)return new Promise(resolve=>pairRequests.push({signal:options.signal,resolve:(success=true)=>resolve(success?response(envelope({private_key:'late-private',public_key:'late-public'})):response(backendError,500))}));
      if(failPair)return response(backendError,500);
      return response(envelope({private_key:'api-private',public_key:'api-public'}));
    }
    if (url === '/api/v1/core/versions') return response(envelope({ versions: [{ version: '26.7.28', tag: 'v26.7.28', source_commit: 'old', prerelease: true, release_id: 360920780 }, { version: '26.9.9', tag: 'v26.9.9', source_commit: 'new', prerelease: true, release_id: 385102732 }], read_at: timestamp }));
    if (url === '/api/v1/nodes') return response(envelope(nodes));
    if (url === path && options.method === 'GET') {
      return failRead ? response(backendError, 500) : response(envelope({ draft: stored, node_clients: nodeClients }));
    }
    if (url === path && options.method === 'PATCH') {
      if (deferSave) return new Promise((resolve) => { finishSave = () => resolve(response(envelope(stored))); });
      if (failXHTTPTransport) throw new Error('XHTTP save connection lost');
      if (failSave) return response(backendError, 500);
      const patch = parse(options.body);
      stored = { ...stored, document: { ...stored.document, ...patch },
        draft_version: Number(stored.draft_version) + 1, updated_at: '2026-10-03T02:03:04Z' };
      return response(envelope(stored));
    }
    if (url === path.replace(/\/draft$/, '/revisions')) return response(envelope([{ revision_id: 'original-history', node_id: nodeId, draft_version: 3, created_at: timestamp }]));
    if (url === `${path}/restore`) return failRestore ? response(backendError, 500) : response(envelope(stored));
    if (url === `${path}/diff`) return response(envelope({ node_id: nodeId, status: 'no_applied_revision', changed: null, applied: null,
      current: { node_id: nodeId, draft_version: stored.draft_version, updated_at: timestamp }, business_changes: [], json_changes: [] }));
    assert.equal(options.method, 'POST');
    assert.equal(options.body, '{}');
    if (url === `${path}/validate`) return response(envelope(report));
    assert.equal(url, `${path}/compile`);
    if (deferCompile) return new Promise((resolve) => { finishCompile = () => resolve(response(envelope(compiled()))); });
    return failCompile ? response(backendError, 500) : response(envelope(compiled()));
  };
  let navigate, swapClient;
  function Navigation() { navigate = useNavigate(); return null; }
  function Harness({ route }) {
    const [client, setClient] = React.useState(restApiClient);
    swapClient = setClient;
    return React.createElement(ApiProvider, { client },
      React.createElement(MemoryRouter, { initialEntries: [route], future: { v7_startTransition: true, v7_relativeSplatPath: true } },
        React.createElement(Navigation), React.createElement(Routes, null,
          React.createElement(Route, { path: '/xray', element: React.createElement(XrayPage) }),
          React.createElement(Route, { path: '/nodes/:nodeId/xray', element: React.createElement(XrayPage) }))));
  }
  const mount = async (route = '/xray') => {
    await act(async () => { renderer = create(React.createElement(Harness, { route })); });
  };
  const markup = () => JSON.stringify(renderer.toJSON());
  const button = (label) => renderer.root.findAllByType('button').find((entry) => entry.children.includes(label));
  const area = (group) => renderer.root.findAllByType('textarea').find((entry) => entry.props.name === group);
  const edit = async (group, value) => { await act(async () => { area(group).props.onChange({ target: { value } }); }); };
  const click = async (label) => {
    assert.equal(button(label).props.disabled ?? false, false);
    await act(async () => { await button(label).props.onClick(); });
  };
  await mount();
  assert.deepEqual(calls, [['/api/v1/nodes', { method: 'GET' }]]);
  await act(async () => { renderer.root.findAllByType('select').find((entry) => entry.props['aria-label'] === '已保存节点').props.onChange({ target: { value: nodeId } }); });
  assert.deepEqual(calls[1], [path, { method: 'GET', signal: undefined }]);
  assert.doesNotMatch(markup(), /节点读取失败|Xray 配置读取失败/);
  assert.match(markup(), /old-applied-id/);
  assert.match(markup(), /stable-stat/);
  assert.match(area('raw_patch').props.value, /9007199254740993123/);
  assert.match(area('raw_patch').props.value, /2\.370/);
  assert.match(area('inbounds').props.value, /"Kind"|"Custom"|"original-profile"/);
  assert.doesNotMatch(markup(), /online|region|xrayVersion/);
  const coreVersion = () => renderer.root.findByProps({ 'aria-label': 'Xray 目标版本' });
  assert.equal(coreVersion().props.value, 'explicit');
  assert.deepEqual(renderer.root.findAllByType('a').filter(link => link.children.includes('前往部署应用'))
    .map(link => link.props.href), Array(2).fill(`/deployments?node_id=${encodeURIComponent(nodeId)}`));

  if (process.env.XUI_CORE_SETTINGS_ONLY === '1') {
    const before = { ...stored.document.core };
    const originalCore = area('core').props.value;
    await edit('core', '{');
    assert.match(markup(), /请先在“高级 JSON 编辑”中修正内核配置/);
    assert.equal(button('保存草稿').props.disabled, true);
    await edit('core', originalCore);
    const count = calls.length;
    await act(async () => coreVersion().props.onChange({ target: { value: '26.9.9' } }));
    const expectedCore = { ...before, target_version: '26.9.9' };
    assert.deepEqual(parse(area('core').props.value), expectedCore);
    assert.equal(calls.length, count);
    failSave = true;
    await click('保存草稿');
    assert.match(markup(), /INTERNAL_ERROR|req-failure/);
    assert.deepEqual(stored.document.core, before);
    assert.equal(coreVersion().props.value, '26.9.9');
    failSave = false;
    await click('保存草稿');
    assert.deepEqual(parse(calls.at(-1)[1].body), { core: expectedCore });
    assert.deepEqual(stored.document.core, expectedCore);
    await click('重新读取已保存草稿');
    assert.equal(coreVersion().props.value, '26.9.9');
    failRead = true;
    await click('重新读取已保存草稿');
    assert.match(markup(), /草稿操作失败.*req-failure/);
    failRead = false;
    await click('重新读取已保存草稿');
    assert.doesNotMatch(markup(), /草稿操作失败/);
    const snapshotClient = Object.assign(Object.create(restApiClient), {
      getNode: async id => ({ ok: true, value: { ...nodes[0], id, name: '节点快照 Alpha', address: 'example.test', region: '', online: true, health: 'healthy', inboundCount: 0 } }),
      getXrayConfig: async () => ({ ok: false, error: { phase: 'network', cause: 'unreachable', message: '快照来源读取失败' } }),
    });
    await act(async () => swapClient(snapshotClient));
    assert.match(markup(), /节点快照 Alpha/);
    assert.match(markup(), /Xray 配置读取失败.*快照来源读取失败/);
    await act(async () => swapClient(restApiClient));
    assert.doesNotMatch(markup(), /节点快照 Alpha|Xray 配置读取失败/);
    await act(async () => renderer.unmount());
    stored.document.core = { core_type: '', target_version: '', api_address: '' };
    await mount(`/nodes/${encodeURIComponent(nodeId)}/xray`);
    assert.equal(coreVersion().props.value, '');
    assert.deepEqual(parse(area('core').props.value), stored.document.core);
    console.log('Xray core form: PASS (shared text, local-only, failed save, complete core PATCH, empty and saved readback)');
  } else if (process.env.XUI_WARP_ONLY === '1') {
    stored.document.inbounds.push({ id: 'warp-reality', tag: 'warp-reality', protocol: 'vless', port: 8443,
      protocol_config: { decryption: 'none' }, transport: { Kind: 'raw', Raw: {} },
      security: { Kind: 'reality', Reality: { Target: 'keep.test:443', PrivateKey: 'kept-private', ServerNames: ['keep.test'], ShortIDs: ['aabb'] } } });
    stored.document.outbounds.push({ id: 'outbound-2', tag: 'ordinary-wg', protocol: 'wireguard',
      wireguard: { private_key: 'ordinary-private', addresses: null, peers: [], reserved: null, mtu: parse('1.00e+3'),
        no_kernel_tun: false, domain_strategy: '', interface: 'keep-interface', workers: 7 }, unknown: parse('9007199254740993123') });
    await click('重新读取已保存草稿');
    const textValues = () => Object.fromEntries(['inbounds', 'outbounds', 'core', 'raw_patch'].map(g => [g, area(g).props.value]));
    const baselineTexts = textValues(), baselineStored = stringify(stored);
    const control = label => renderer.root.find(n => ['input', 'select'].includes(n.type) && n.props['aria-label'] === label);
    const change = async (label, value) => { await act(async () => { control(label).props.onChange({ target: { value } }); }); };
    const startClick = async label => {
      assert.equal(button(label).props.disabled ?? false, false, label);
      await act(async () => { button(label).props.onClick(); });
    };
    const prepare = async () => {
      await click('准备 WARP 出站'); await change('WARP 账户来源', 'generate'); await startClick('生成 WARP 参数');
    };
    const basicNoop = async () => {
      await change('已有本地入站', '0'); await click('编辑入站基础设置'); await click('提交到本地草稿');
    };
    const reality = async () => { await change('已有本地REALITY 入站', '1'); await click('编辑入站 REALITY 设置'); };
    deferWarp = true;
    await prepare();
    assert.equal(warpRequests.at(-1).signal.aborted, false, 'own pending must not self-cancel');
    assert.equal(button('保存草稿').props.disabled, true);
    assert.equal(area('outbounds').props.disabled, true);
    assert.equal(renderer.root.findAllByType('select').find(n => n.props['aria-label'] === '已保存节点').props.disabled, true);
    await click('取消准备 WARP');
    assert.equal(warpRequests.at(-1).signal.aborted, true);
    await act(async () => warpRequests.at(-1).resolve());
    assert.equal(button('将 WARP 加入本地草稿'), undefined); assert.deepEqual(textValues(), baselineTexts);

    for (const sourceChange of ['node', 'api']) {
      await prepare(); const request = warpRequests.at(-1);
      if (sourceChange === 'node') {
        await act(async () => navigate('/nodes/warp-beta/xray'));
        await act(async () => navigate('/nodes/'+encodeURIComponent(nodeId)+'/xray'));
      } else {
        await act(async () => swapClient(Object.create(restApiClient)));
        await act(async () => swapClient(restApiClient));
      }
      assert.equal(request.signal.aborted, true, sourceChange+' ABA abort');
      await act(async () => request.resolve());
      assert.equal(button('将 WARP 加入本地草稿'), undefined); assert.deepEqual(textValues(), baselineTexts);
    }
    deferWarp = false;
    await prepare(); assert.ok(button('将 WARP 加入本地草稿'));
    await basicNoop(); assert.equal(button('将 WARP 加入本地草稿'), undefined); assert.deepEqual(textValues(), baselineTexts);
    await prepare(); await click('重新读取已保存草稿');
    assert.equal(button('将 WARP 加入本地草稿'), undefined); assert.deepEqual(textValues(), baselineTexts);
    await click('读取修订历史'); await change('历史修订', 'original-history');
    await prepare(); await click('恢复所选配置文档'); await click('确认恢复');
    assert.equal(button('将 WARP 加入本地草稿'), undefined); assert.deepEqual(textValues(), baselineTexts);
    await prepare(); await edit('core', baselineTexts.core+' '); await edit('core', baselineTexts.core);
    assert.ok(button('将 WARP 加入本地草稿'), 'independent core edits keep preparation');
    await edit('outbounds', baselineTexts.outbounds+' '); await edit('outbounds', baselineTexts.outbounds);
    assert.equal(button('将 WARP 加入本地草稿'), undefined); assert.deepEqual(textValues(), baselineTexts);

    // Both original async consumers are invalidated through the page lock
    // when WARP starts, and through the same formsEditKey when WARP adds.
    deferPair = true; deferShortID = true;
    for (const [label, requests] of [['生成 REALITY 密钥对', pairRequests], ['生成并添加一个服务端短 ID', shortIDRequests]]) {
      await reality(); await startClick(label); const old = requests.at(-1);
      deferWarp = true; await prepare();
      assert.equal(old.signal.aborted, true, label+' versus WARP pending');
      await act(async () => old.resolve()); await act(async () => warpRequests.at(-1).resolve());
      assert.ok(button('将 WARP 加入本地草稿')); assert.deepEqual(textValues(), baselineTexts);
      await reality(); await startClick(label); const stale = requests.at(-1);
      await change('WARP 出站标签', 'page-warp'); await click('将 WARP 加入本地草稿');
      assert.equal(stale.signal.aborted, true, label+' versus WARP Add');
      const addedTexts = textValues(); await act(async () => stale.resolve()); assert.deepEqual(textValues(), addedTexts);
      const rows = parse(addedTexts.outbounds);
      assert.deepEqual(rows.slice(0, -1), parse(baselineTexts.outbounds));
      assert.equal(rows.at(-1).id, 'outbound-1'); assert.equal(rows.at(-1).tag, 'page-warp');
      assert.deepEqual(rows.at(-1).wireguard, parse(stringify(warpParameters.wireguard)));
      assert.equal(addedTexts.inbounds, baselineTexts.inbounds); assert.equal(addedTexts.core, baselineTexts.core); assert.equal(addedTexts.raw_patch, baselineTexts.raw_patch);
      assert.equal(stringify(stored), baselineStored, 'Prepare/Add must not Save');
      await click('重新读取已保存草稿'); deferWarp = false;
    }
    await click('准备 WARP 出站'); await change('WARP 账户来源', 'import');
    for (const [key, value] of Object.entries({ device_id: ' exact device ', access_token: ' invalid token ', private_key: ' explicit private ' })) await change('WARP '+key, value);
    failWarp = true; await startClick('导入 WARP 参数');
    assert.deepEqual(warpRequests.at(-1).body, { device_id: ' exact device ', access_token: ' invalid token ', private_key: ' explicit private ' });
    assert.equal(control('WARP access_token').props.value, ' invalid token '); assert.match(markup(), /warp-import-denied/);
    assert.deepEqual(textValues(), baselineTexts); assert.equal(stringify(stored), baselineStored);
    await click('取消准备 WARP'); failWarp = false;
    await prepare(); await change('WARP 出站标签', 'final-page-warp'); await click('将 WARP 加入本地草稿');
    const unsaved = textValues(); failSave = true; await click('保存草稿');
    assert.deepEqual(textValues(), unsaved); assert.equal(stringify(stored), baselineStored); assert.match(markup(), /req-failure/);
    failSave = false; await click('保存草稿');
    assert.deepEqual(stored.document.outbounds.slice(0, -1), parse(baselineTexts.outbounds));
    assert.equal(stringify(stored.document.inbounds), stringify(parse(baselineTexts.inbounds))); assert.deepEqual(stored.document.core, parse(baselineTexts.core));
    assert.deepEqual(stored.document.raw_patch, parse(baselineTexts.raw_patch));
    assert.equal(stored.draft_version, 5); assert.equal(stringify(runtime), runtimeBefore);
    assert.equal(calls.some(([url]) => /\/push$|\/warp\/delete/.test(url)), false);
    console.log('WARP public parent Page: PASS (stable pending, two reciprocal REALITY guards, cancel/Node-API ABA/no-op/reload/restore/text, exact invalid-token error, lossless Add and failed Save retention)');
  } else if (process.env.XUI_CROSS_NODE_VLESS_COPY_ONLY === '1') {
    stored.document.outbounds.push({id:'saved-xhttp',tag:'saved-xhttp',protocol:'vless',dependency_outbound_id:'old-dep',sockopt:{dialerProxy:'old-parent'},vless:{address:'saved.example',port:9443,id:'saved-account',encryption:'none',transport:{Kind:'xhttp',XHTTP:{}},security:{Kind:'tls',TLS:{}},download_settings:{sockopt:{dialerProxy:'old-download'}}}});
    await click('重新读取已保存草稿');
    const saved=area('outbounds').props.value;await edit('outbounds',saved.replace('saved.example','unsaved-local.example'));
    const local=area('outbounds').props.value;const target={...stored,node_id:'different-target',document:{...stored.document,outbounds:['dep','parent','download'].map(id=>({id,tag:id,protocol:'freedom'}))}};
    const original=globalThis.fetch;let posted=0;
    globalThis.fetch=async(url,options)=>{
      if(url==='/api/v1/nodes')return response(envelope([...nodes,{...nodes[0],id:target.node_id}]));
      if(url==='/api/v1/nodes/different-target/draft')return response(envelope({draft:target,node_clients:[]}));
      if(url.endsWith('/outbounds/saved-xhttp/copy')){posted++;calls.push([url,options]);assert.deepEqual(JSON.parse(options.body),{target_node_id:target.node_id,tag:'page-complete',dependency_outbound_id:'dep',dialer_proxy_outbound_id:'parent',download_dialer_proxy_outbound_id:'download'});return response(envelope({draft:target,outbound_id:'outbound-1'}));}
      return original(url,options);
    };
    const before=calls.length;await click('将已保存的出站复制到另一节点');
    const change=async(label,value)=>act(async()=>renderer.root.find(n=>n.props['aria-label']===label).props.onChange({target:{value}}));
    await change('复制来源出站','saved-xhttp');await change('跨节点复制出站目标',target.node_id);await change('目标出站标签','page-complete');
    await change('目标依赖出站','dep');await change('目标拨号代理出站','parent');
    assert.equal(button('复制出站并保存到目标节点').props.disabled,true);
    await change('目标下载拨号代理出站','download');await click('复制出站并保存到目标节点');
    assert.equal(posted,1);assert.equal(area('outbounds').props.value,local);assert.equal(stored.document.outbounds.at(-1).vless.address,'saved.example');assert.equal(calls.slice(before).filter(([,o])=>o.method==='PATCH').length,0);
    assert.ok(renderer.root.findAllByType('a').some(n=>n.props.href==='/nodes/different-target/xray'));
    console.log('cross-node VLESS saved-source Page: PASS');
  } else   if (process.env.XUI_DIALING_SOCKOPT_ONLY === '1') {
    // Three current consumers, one reciprocal editor and both existing async guards.
    stored.document.inbounds.push({ id:'final-reality',tag:'final-reality',protocol:'vless',port:8443,protocol_config:{decryption:'none'},transport:{Kind:'raw',Raw:{}},security:{Kind:'reality',Reality:{Target:'keep.test:443',PrivateKey:'hidden',ServerNames:['keep.test'],ShortIDs:['aabb']}} });
    stored.document.outbounds.push(...['socks','http','wireguard'].map(protocol=>({id:'dial-'+protocol,tag:'dial-'+protocol,protocol,[protocol]:{opaque:'kept'},sockopt:{mark:parse('83')}})));
    await click('重新读取已保存草稿');
    const dialog = name => renderer.root.findAll(e=>e.props.role==='dialog'&&e.props['aria-label']===name);
    const control = (scope,label) => scope.find(e=>['input','select'].includes(e.type)&&e.props['aria-label']===label);
    const change = async (scope,label,value) => act(async()=>control(scope,label).props.onChange({target:{value}}));
    const select = async (label,index) => change(renderer.root,label,String(index));
    let targetIndex=1;const open = async () => {await select('已有本地Sockopt 出站',targetIndex);await click('编辑出站 Sockopt 设置');};
    const direct=()=>dialog('编辑出站 Sockopt 设置');
    const use = async () => change(direct()[0],'sockopt action','use');
    const set = async value => {await use();await change(direct()[0],'mark action','set');await change(direct()[0],'mark value',value);};
    const openBasic = async () => {await select('已有本地入站',0);await click('编辑入站基础设置');};
    const openReality = async () => {await select('已有本地REALITY 入站',1);await click('编辑入站 REALITY 设置');};
    const texts=()=>Object.fromEntries(['inbounds','outbounds','core','raw_patch'].map(g=>[g,area(g).props.value]));
    for(targetIndex of [1,2,3]) {
    const before=texts();const noHttp=calls.length;
    await open();await set('99');await click('取消编辑 Sockopt');assert.deepEqual(texts(),before);
    await open();await use();await click('提交 Sockopt 到本地草稿');assert.deepEqual(texts(),before);
    await open();await set('99');await openBasic();await click('提交到本地草稿');assert.equal(direct().length,0);assert.deepEqual(texts(),before);
    await openBasic();await open();await use();await click('提交 Sockopt 到本地草稿');assert.equal(dialog('编辑入站基础设置').length,0);assert.deepEqual(texts(),before);assert.equal(calls.length,noHttp);
    for(const [kind,label,requests] of [['pair','生成 REALITY 密钥对',pairRequests],['short','生成并添加一个服务端短 ID',shortIDRequests]]) {
      await openReality();if(kind==='pair')deferPair=true;else deferShortID=true;
      await act(async()=>{button(label).props.onClick();});const request=requests.at(-1);
      await open();await use();await click('提交 Sockopt 到本地草稿');assert.equal(request.signal.aborted,true);await act(async()=>request.resolve());deferPair=false;deferShortID=false;assert.deepEqual(texts(),before);
    }
    await click('编译已保存草稿');await click('与最近确认应用的版本比较');
    await open();await set('-83');
    const submitCalls=calls.length;await click('提交 Sockopt 到本地草稿');assert.equal(calls.length,submitCalls);assert.doesNotMatch(markup(),/Final JSON preview|No confirmed applied revision/);
    const local=texts();const expected=parse(before.outbounds);expected[targetIndex].sockopt.mark=parse('-83');assert.deepEqual(parse(local.outbounds),expected);
    for(const g of ['inbounds','core','raw_patch'])assert.equal(local[g],before[g]);
    failSave=true;await click('保存草稿');assert.deepEqual(texts(),local);assert.deepEqual(stored.document.outbounds,parse(before.outbounds));assert.match(markup(),/INTERNAL_ERROR/);failSave=false;await click('保存草稿');assert.deepEqual(Object.keys(parse(calls.filter(([,o])=>o.method==='PATCH').at(-1)[1].body)),['outbounds']);
    for(const g of ['inbounds','outbounds']){await open();await set('99');await edit(g,area(g).props.value);assert.equal(direct().length,0);}
    await open();for(const g of ['core','raw_patch'])await edit(g,area(g).props.value);assert.equal(direct().length,1);await click('取消编辑 Sockopt');
    for(const label of ['保存草稿','重新读取已保存草稿','校验已保存草稿','编译已保存草稿']){await open();await set('99');await click(label);assert.equal(direct().length,0);}
    await open();await set('99');await select('已有本地Sockopt 出站','');assert.equal(direct().length,0);
    await click('读取修订历史');await select('历史修订','original-history');await click('恢复所选配置文档');await open();await click('确认恢复');assert.equal(direct().length,0);
    deferCompile=true;await open();await act(async()=>{button('编译已保存草稿').props.onClick();});assert.equal(direct().length,0);assert.equal(button('编辑出站 Sockopt 设置').props.disabled,true);await act(async()=>finishCompile());deferCompile=false;
    }
    targetIndex=1;await open();nodes.push({...nodes[0],id:'second-node'});await act(async()=>navigate('/nodes/second-node/xray'));assert.equal(direct().length,0);
    await act(async()=>navigate(`/nodes/${encodeURIComponent(nodeId)}/xray`));await open();await act(async()=>swapClient(Object.create(restApiClient)));assert.equal(direct().length,0);assert.equal(stringify(runtime),runtimeBefore);
    console.log('Dialing Sockopt Page: PASS (HTTP simulated; three targets same Sockopt Submit/no-op, one reciprocal entry, both REALITY guards, Save failure retention and original lifetimes)');
  } else if (process.env.XUI_FREEDOM_FINAL_RULES_ONLY === '1') {
    // Only the affected Direct chain and one existing entry; no historical field matrix.
    stored.document.inbounds.push({ id:'final-reality',tag:'final-reality',protocol:'vless',port:8443,protocol_config:{decryption:'none'},transport:{Kind:'raw',Raw:{}},security:{Kind:'reality',Reality:{Target:'keep.test:443',PrivateKey:'hidden',ServerNames:['keep.test'],ShortIDs:['aabb']}} });
    stored.document.outbounds[0].freedom.final_rules=parse('[{"action":"allow","network":["tcp"],"port":[{"from":53,"to":53}],"ip":["192.0.2.0/24"],"block_delay":{"from":1,"to":2}}]');
    await click('重新读取已保存草稿');
    const dialog = name => renderer.root.findAll(e=>e.props.role==='dialog'&&e.props['aria-label']===name);
    const control = (scope,label) => scope.find(e=>['input','select'].includes(e.type)&&e.props['aria-label']===label);
    const change = async (scope,label,value) => act(async()=>control(scope,label).props.onChange({target:{value}}));
    const select = async (label,index) => change(renderer.root,label,String(index));
    const open = async () => {await select('已有本地Freedom 或 Blackhole 出站',0);await click('编辑出站 直连 设置');};
    const direct=()=>dialog('编辑出站 直连 设置');
    const use = async () => change(direct()[0],'final_rules action','use');
    const rule=()=>direct()[0].find(e=>e.type==='fieldset'&&e.props['aria-label']==='最终规则 1');
    const set = async value => {await use();await change(rule(),'action action','set');await change(rule(),'action value',value);};
    const openBasic = async () => {await select('已有本地入站',0);await click('编辑入站基础设置');};
    const openReality = async () => {await select('已有本地REALITY 入站',1);await click('编辑入站 REALITY 设置');};
    const texts=()=>Object.fromEntries(['inbounds','outbounds','core','raw_patch'].map(g=>[g,area(g).props.value]));
    const before=texts();const noHttp=calls.length;
    await open();await set('cancelled');await click('取消编辑 直连');assert.deepEqual(texts(),before);
    await open();await use();await click('提交 直连 到本地草稿');assert.deepEqual(texts(),before);
    await open();await set('stale');await openBasic();await click('提交到本地草稿');assert.equal(direct().length,0);assert.deepEqual(texts(),before);
    await openBasic();await open();await use();await click('提交 直连 到本地草稿');assert.equal(dialog('编辑入站基础设置').length,0);assert.deepEqual(texts(),before);assert.equal(calls.length,noHttp);
    for(const [kind,label,requests] of [['pair','生成 REALITY 密钥对',pairRequests],['short','生成并添加一个服务端短 ID',shortIDRequests]]) {
      await openReality();if(kind==='pair')deferPair=true;else deferShortID=true;
      await act(async()=>{button(label).props.onClick();});const request=requests.at(-1);
      await open();await use();await click('提交 直连 到本地草稿');assert.equal(request.signal.aborted,true);await act(async()=>request.resolve());deferPair=false;deferShortID=false;assert.deepEqual(texts(),before);
    }
    await click('编译已保存草稿');await click('与最近确认应用的版本比较');
    await open();await set(' unknown final 操作 ');await change(direct()[0],'redirect action','set');await change(direct()[0],'redirect value',' shared-direct:443 ');
    const submitCalls=calls.length;await click('提交 直连 到本地草稿');assert.equal(calls.length,submitCalls);assert.doesNotMatch(markup(),/Final JSON preview|No confirmed applied revision/);
    const local=texts();const expected=parse(before.outbounds);expected[0].freedom.final_rules[0].action=' unknown final 操作 ';expected[0].freedom.redirect=' shared-direct:443 ';assert.deepEqual(parse(local.outbounds),expected);
    for(const g of ['inbounds','core','raw_patch'])assert.equal(local[g],before[g]);
    failSave=true;await click('保存草稿');assert.deepEqual(texts(),local);assert.deepEqual(stored.document.outbounds,parse(before.outbounds));assert.match(markup(),/INTERNAL_ERROR/);failSave=false;await click('保存草稿');assert.deepEqual(Object.keys(parse(calls.filter(([,o])=>o.method==='PATCH').at(-1)[1].body)),['outbounds']);
    for(const g of ['inbounds','outbounds']){await open();await set('stale');await edit(g,area(g).props.value);assert.equal(direct().length,0);}
    await open();for(const g of ['core','raw_patch'])await edit(g,area(g).props.value);assert.equal(direct().length,1);await click('取消编辑 直连');
    for(const label of ['保存草稿','重新读取已保存草稿','校验已保存草稿','编译已保存草稿']){await open();await set('stale');await click(label);assert.equal(direct().length,0);}
    await open();await set('stale');await select('已有本地Freedom 或 Blackhole 出站','');assert.equal(direct().length,0);
    await click('读取修订历史');await select('历史修订','original-history');await click('恢复所选配置文档');await open();await click('确认恢复');assert.equal(direct().length,0);
    deferCompile=true;await open();await act(async()=>{button('编译已保存草稿').props.onClick();});assert.equal(direct().length,0);assert.equal(button('编辑出站 直连 设置').props.disabled,true);await act(async()=>finishCompile());deferCompile=false;
    await open();nodes.push({...nodes[0],id:'second-node'});await act(async()=>navigate('/nodes/second-node/xray'));assert.equal(direct().length,0);
    await act(async()=>navigate(`/nodes/${encodeURIComponent(nodeId)}/xray`));await open();await act(async()=>swapClient(Object.create(restApiClient)));assert.equal(direct().length,0);assert.equal(stringify(runtime),runtimeBefore);
    console.log('Freedom final_rules Page: PASS (HTTP simulated; same Direct Submit/no-op, one reciprocal entry, both REALITY guards, Save failure retention and original lifetimes)');
  } else {

  // The page consumes a saved source while keeping unsaved local text on success.
  const pageFetch = globalThis.fetch;
  const copyTarget = { ...stored, node_id: 'copy-target' };
  globalThis.fetch = async (url, options) => {
    if (url === '/api/v1/nodes') return response(envelope([...nodes, { ...nodes[0], id: 'copy-target' }]));
    if (url === '/api/v1/nodes/copy-target/draft') return response(envelope({ draft: copyTarget, node_clients: [] }));
    if (url.endsWith('/inbounds/ib-a/copy')) {
      calls.push([url, options]);
      assert.deepEqual(JSON.parse(options.body), { target_node_id: 'copy-target', tag: 'page-copy', port: 15443, default_outbound_id: 'ob-a', binding_defaults: { 'client-a': false } });
      return response(envelope({ draft: copyTarget, inbound_id: 'inbound-1', bindings: [] }));
    }
    return pageFetch(url, options);
  };
  const savedText = area('inbounds').props.value;
  const unsavedCopyText = savedText.replace('input', 'unsaved-page-input');
  await edit('inbounds', unsavedCopyText);
  const beforeCrossCopy = calls.length;
  await click('将已保存的入站复制到另一节点');
  const crossChange = async (label, value) => { await act(async () => renderer.root.find(n => n.props['aria-label'] === label).props.onChange({ target: { value } })); };
  await crossChange('复制来源入站', 'ib-a');await crossChange('跨节点复制目标', 'copy-target');
  await crossChange('目标入站标签', 'page-copy');await crossChange('目标入站端口', '15443');
  await crossChange('目标默认出站', 'id:ob-a');await crossChange('新绑定 client-a', 'false');
  await click('复制并保存至目标');
  assert.equal(area('inbounds').props.value, unsavedCopyText);
  assert.equal(calls.slice(beforeCrossCopy).filter(([, options]) => options.method === 'PATCH').length, 0);
  assert.ok(renderer.root.findAllByType('a').some(n => n.props.href === '/nodes/copy-target/xray'));
  await click('取消跨节点复制');await edit('inbounds', savedText);globalThis.fetch = pageFetch;
  const beforeOutboundText=area('outbounds').props.value;
  const localOutboundMarker=beforeOutboundText.replace('direct','unsaved-outbound-marker');
  await edit('outbounds',localOutboundMarker);
  globalThis.fetch=async(url,options)=>{
    if(url==='/api/v1/nodes')return response(envelope([...nodes,{...nodes[0],id:'copy-target'}]));
    if(url==='/api/v1/nodes/copy-target/draft')return response(envelope({draft:copyTarget,node_clients:[]}));
    if(url.endsWith('/outbounds/ob-a/copy')){
      assert.deepEqual(JSON.parse(options.body),{target_node_id:'copy-target',tag:'page-outbound',dependency_outbound_id:'',dialer_proxy_outbound_id:''});
      return response(envelope({draft:copyTarget,outbound_id:'outbound-1'}));
    }
    return pageFetch(url,options);
  };
  await click('将已保存的出站复制到另一节点');
  await crossChange('复制来源出站','ob-a');await crossChange('跨节点复制出站目标','copy-target');await crossChange('目标出站标签','page-outbound');
  await click('复制出站并保存到目标节点');
  assert.equal(area('outbounds').props.value,localOutboundMarker);
  await click('取消跨节点复制出站');await edit('outbounds',beforeOutboundText);globalThis.fetch=pageFetch;


  const basicControl = (label) => renderer.root.find((entry) => ['input', 'select'].includes(entry.type) && entry.props['aria-label'] === label);
  const basicChange = async (label, value) => { await act(async () => { basicControl(label).props.onChange({ target: { value } }); }); };
  const openBasic = async (index) => { await basicChange('已有本地入站', String(index)); await click('编辑入站基础设置'); };
  const basicDialog = () => renderer.root.findAll((entry) => entry.props.role === 'dialog' && entry.props['aria-label'] === '编辑入站基础设置');
  if (process.env.XUI_INBOUND_DELETE_ONLY === '1' || process.env.XUI_VLESS_FINALMASK_ONLY === '1' || process.env.XUI_OUTBOUND_COMBINATION_ONLY === '1' || process.env.XUI_VLESS_XHTTP_ONLY === '1' || process.env.XUI_VLESS_REALITY_ONLY === '1' || process.env.XUI_VLESS_TLS_ONLY === '1' || process.env.XUI_VLESS_TRANSPORT_ONLY === '1' || process.env.XUI_VLESS_UPSTREAM_ONLY === '1' || process.env.XUI_OUTBOUND_DELETE_ONLY === '1' || process.env.XUI_COMBINATION_ONLY === '1' || process.env.XUI_OUTBOUND_COPY_ONLY === '1' || process.env.XUI_VLESS_COPY_ONLY === '1' || process.env.XUI_INBOUND_COPY_ONLY === '1') {
    // Prepared carriers exercise shared lifetime, without replaying old field matrices.
    const base = {id:'',tag:'',protocol:'vless',port:443,protocol_config:{decryption:'none'},transport:{Kind:'raw',Raw:{}},security:{Kind:'none'}};
    stored.document.inbounds.push(
      {...base,id:'xh',tag:'xh',transport:{Kind:'xhttp',XHTTP:{}}},
      {...base,id:'real',tag:'real',security:{Kind:'reality',Reality:{Target:'keep.test:443',PrivateKey:'hidden-original',ServerNames:['keep.test'],ShortIDs:['aabb']}}},
      {...base,id:'hy',tag:'hy',protocol:'hysteria2',protocol_config:{version:2},transport:{Kind:'hysteria',Hysteria:{Version:2}},security:{Kind:'tls',TLS:{}}});
    stored.document.outbounds.push(
      {id:'ou',tag:'ordinary',protocol:'vless',vless:{id:'upstream',address:'old',port:443,encryption:'none',transport:{Kind:'grpc',GRPC:{}},security:{Kind:'tls',TLS:{}}}},
      {id:'oraw',tag:'ordinary-raw',protocol:'vless',vless:{id:'raw-upstream',address:'kept',port:443,encryption:'none',transport:{Kind:'raw',Raw:{}},security:{Kind:'none'}}},
      {id:'or',tag:'ordinary-reality',protocol:'vless',vless:{id:'upstream-reality',address:'kept',port:443,encryption:'none',transport:{Kind:'xhttp',XHTTP:{}},security:{Kind:'reality',Reality:{}}}},
      {id:'socks',tag:'socks',protocol:'socks',socks:{}},
      {id:'wg',tag:'wg',protocol:'wireguard',wireguard:{}},
      {id:'oh',tag:'oh',protocol:'hysteria2',hysteria2:{version:2,transport:{Kind:'hysteria',Hysteria:{Version:2}},security:{Kind:'tls',TLS:{}}}},
      {id:'ov',tag:'ov',protocol:'vless',vless:{service_uuid:'internal',transport:{Kind:'raw',Raw:{}},security:{Kind:'reality',Reality:{}}}});
    await click('重新读取已保存草稿');
    const dlg = label => renderer.root.findAll(e=>e.props.role==='dialog'&&e.props['aria-label']===label);
    const select = async (label,id,group='inbounds') => {
      const index=parse(area(group).props.value).findIndex(row=>row.id===id);assert.ok(index>=0);
      await basicChange(label,String(index));
    };
    const existing = (label,editLabel,id,group='inbounds') => async()=>{await select(label,id,group);await click(editLabel);};
    const openCombination=()=>openBasic(0);
    const setTransport=kind=>basicChange('入站传输',kind);
    const others=[
      [existing('已有本地XHTTP 入站','编辑入站 XHTTP 设置','xh'),'提交 XHTTP 到本地草稿','编辑入站 XHTTP 设置'],
      [existing('已有本地WebSocket 或 gRPC 入站','编辑入站 传输 设置','ib-a'),'提交 传输 到本地草稿','编辑入站 传输 设置'],
      [existing('已有本地Hysteria 入站','编辑入站 Hysteria 设置','hy'),'提交 Hysteria 到本地草稿','编辑入站 Hysteria 设置'],
      [existing('已有本地TLS 入站','编辑入站 TLS 设置','hy'),'提交 TLS 到本地草稿','编辑入站 TLS 设置'],
      [existing('已有本地REALITY 入站','编辑入站 REALITY 设置','real'),'提交 REALITY 到本地草稿','编辑入站 REALITY 设置'],
      [existing('已有本地Sockopt 入站','编辑入站 Sockopt 设置','ib-a'),'提交 Sockopt 到本地草稿','编辑入站 Sockopt 设置'],
      [existing('已有本地FinalMask 入站','编辑入站 FinalMask 设置','ib-a'),'提交 FinalMask 到本地草稿','编辑入站 FinalMask 设置'],
      [existing('已有本地SOCKS5 或 HTTP 出站','编辑出站 代理 设置','socks','outbounds'),'提交 代理 到本地草稿','编辑出站 代理 设置'],
      [existing('已有本地Freedom 或 Blackhole 出站','编辑出站 直连 设置','ob-a','outbounds'),'提交 直连 到本地草稿','编辑出站 直连 设置'],
      [existing('已有本地WireGuard 出站','编辑出站 WireGuard 设置','wg','outbounds'),'提交 WireGuard 到本地草稿','编辑出站 WireGuard 设置'],
      [existing('已有本地Hysteria2 出站','编辑出站 Hysteria2 设置','oh','outbounds'),'提交 Hysteria2 到本地草稿','编辑出站 Hysteria2 设置'],
      [existing('已有本地Hysteria2 TLS 出站','编辑出站 Hysteria2 TLS 设置','oh','outbounds'),'提交 Hysteria2 TLS 到本地草稿','编辑出站 Hysteria2 TLS 设置'],
      [existing('已有本地FinalMask 出站','编辑出站 FinalMask 设置','oh','outbounds'),'提交 Hysteria2 FinalMask 到本地草稿','编辑出站 Hysteria2 FinalMask fields'],
      [existing('已有本地Sockopt 出站','编辑出站 Sockopt 设置','ov','outbounds'),'提交 Sockopt 到本地草稿','编辑出站 Sockopt 设置'],
      [existing('已有本地Mux 出站','编辑出站 Mux 设置','ov','outbounds'),'提交 Mux 到本地草稿','编辑出站 Mux 设置'],
      [existing('已有本地VLESS 连接 出站','编辑出站 VLESS 连接 设置','ov','outbounds'),'提交 VLESS 连接 到本地草稿','编辑出站 VLESS 连接 设置'],
      [existing('已有本地基础 出站','编辑出站基础设置','ob-a','outbounds'),'提交 出站基础设置 到本地草稿','编辑出站基础设置'],
      [async()=>{await click('添加出站');await basicChange('新出站协议','freedom');await basicChange('新出站标签','added');},'将出站加入本地草稿','添加出站'],
      [async()=>{await click('添加入站');for(const [k,v] of Object.entries({'New inbound protocol':'vless','New inbound tag':'added','New inbound port':'2345','New inbound transport':'raw','New inbound security':'none','New inbound decryption':'none'}))await basicChange(k,v);},'将入站加入本地草稿','添加入站'],
    ];
    assert.equal(others.length,19);
    if (process.env.XUI_INBOUND_DELETE_ONLY === '1') {
      const deletion=()=>dlg('删除入站');
      const open=async()=>{await click('删除入站');assert.equal(basicControl('要删除的本地入站').props.value,'');await select('要删除的本地入站','ib-a');await click('核对要删除的入站');};
      const remove=()=>click('确认从本地草稿删除入站');
      const originals=[[existing('已有本地VLESS RAW 出站','编辑出站 VLESS RAW 设置','oraw','outbounds'),'提交 VLESS RAW 到本地草稿','编辑出站 VLESS RAW 设置'],[existing('已有本地RAW 入站','编辑入站 RAW 设置','real'),'提交 入站 RAW 到本地草稿','编辑入站 RAW 设置'],[existing('已有本地VLESS XHTTP 出站','编辑出站 VLESS XHTTP 设置','or','outbounds'),'提交 VLESS XHTTP 到本地草稿','编辑出站 VLESS XHTTP 设置'],[existing('已有本地VLESS REALITY 出站','编辑出站 VLESS REALITY 设置','or','outbounds'),'提交 VLESS REALITY 到本地草稿','编辑出站 VLESS REALITY 设置'],[existing('已有本地VLESS TLS 出站','编辑出站 VLESS TLS 设置','ou','outbounds'),'提交 VLESS TLS 到本地草稿','编辑出站 VLESS TLS 设置'],[existing('已有本地VLESS WebSocket 或 gRPC 出站','编辑出站 VLESS 传输 设置','ou','outbounds'),'提交 VLESS 传输 到本地草稿','编辑出站 VLESS 传输 设置'],[existing('已有本地VLESS 上游 出站','编辑出站 VLESS 上游 设置','ou','outbounds'),'提交 VLESS 上游 到本地草稿','编辑出站 VLESS 上游 设置'],[()=>openBasic(0),'提交到本地草稿','编辑入站基础设置'],...others,
        [existing('已有本地FinalMask 出站','编辑出站 FinalMask 设置','ov','outbounds'),'提交 VLESS FinalMask 到本地草稿','编辑出站 VLESS FinalMask fields'],
        [async()=>{await click('复制出站');await select('本地复制来源出站','ob-a','outbounds');await basicChange('出站副本标签','copy-out');},'复制出站到本地草稿','复制出站'],
        [async()=>{await click('复制入站');await select('本地复制来源入站','ib-a');await basicChange('副本入站标签','copy-in');await basicChange('副本入站端口','8443');},'复制入站到本地草稿','复制入站'],
        [async()=>{await click('删除出站');await select('要删除的本地出站','ob-a','outbounds');await click('核对要删除的出站');},'确认从本地草稿删除','删除出站']];
      const baseline=Object.fromEntries(['inbounds','outbounds','core','raw_patch'].map(g=>[g,area(g).props.value]));
      const reset=async()=>{await edit('inbounds',baseline.inbounds);await edit('outbounds',baseline.outbounds);};
      const submit=async(label,dialog)=>act(async()=>dlg(dialog)[0].findAllByType('button').find(e=>e.children.join('')===label).props.onClick());
      const start=calls.length;
      await others[4][0]();await open();await click('取消删除入站');assert.equal(dlg(others[4][2]).length,1);await click('取消编辑 REALITY');
      for(const [openOther,label,dialog] of originals) {
        await open();await openOther();await submit(label,dialog);assert.equal(deletion().length,0,label);
        await reset();await openOther();await open();await remove();assert.equal(dlg(dialog).length,0,dialog);
        assert.deepEqual(parse(area('inbounds').props.value),parse(baseline.inbounds).filter(r=>r.id!=='ib-a'));
        for(const g of ['outbounds','core','raw_patch'])assert.equal(area(g).props.value,baseline[g]);
        await reset();
      }
      assert.equal(calls.length,start,'all related old/new Submit including no-op are HTTP-free');
      for(const [kind,label,requests] of [['pair','生成 REALITY 密钥对',pairRequests],['short','生成并添加一个服务端短 ID',shortIDRequests]]) {
        await others[4][0]();if(kind==='pair')deferPair=true;else deferShortID=true;
        await act(async()=>{button(label).props.onClick();});const request=requests.at(-1);
        await open();await remove();const local=area('inbounds').props.value;
        assert.equal(request.signal.aborted,true);await act(async()=>request.resolve());assert.equal(area('inbounds').props.value,local);
        assert.equal(dlg('编辑入站 REALITY 设置').length,0);assert.doesNotMatch(local,/late-private|fedcba9876543210/);
        if(kind==='pair')deferPair=false;else deferShortID=false;await reset();
      }
      await click('校验已保存草稿');await click('编译已保存草稿');await click('与最近确认应用的版本比较');
      await open();await remove();assert.doesNotMatch(markup(),/Final JSON preview|Model validation failed/);
      const local=area('inbounds').props.value;failSave=true;await click('保存草稿');
      assert.equal(area('inbounds').props.value,local);assert.deepEqual(parse(stringify(stored.document.inbounds)),parse(baseline.inbounds));assert.match(markup(),/INTERNAL_ERROR/);assert.match(markup(),/req-failure/);failSave=false;
      await click('保存草稿');assert.deepEqual(stored.document.inbounds,parse(local));assert.deepEqual(Object.keys(parse(calls.filter(([,o])=>o.method==='PATCH').at(-1)[1].body)),['inbounds']);
      const remaining=async()=>{await click('删除入站');await select('要删除的本地入站','hy');await click('核对要删除的入站');};
      for(const g of ['inbounds','outbounds']){await remaining();await edit(g,area(g).props.value);assert.equal(deletion().length,0);}
      await remaining();for(const g of ['core','raw_patch'])await edit(g,area(g).props.value);assert.equal(deletion().length,1);await click('取消删除入站');
      for(const label of ['保存草稿','重新读取已保存草稿','校验已保存草稿','编译已保存草稿']){await remaining();await click(label);assert.equal(deletion().length,0);}
      deferCompile=true;await remaining();await act(async()=>{button('编译已保存草稿').props.onClick();});assert.equal(deletion().length,0);assert.equal(button('删除入站').props.disabled,true);await act(async()=>finishCompile());deferCompile=false;
      await click('读取修订历史');await basicChange('历史修订','original-history');await click('恢复所选配置文档');await remaining();await click('确认恢复');assert.equal(deletion().length,0);
      await remaining();nodes.push({...nodes[0],id:'second-node'});await act(async()=>navigate('/nodes/second-node/xray'));assert.equal(deletion().length,0);
      await act(async()=>navigate(`/nodes/${encodeURIComponent(nodeId)}/xray`));await remaining();await act(async()=>swapClient(Object.create(restApiClient)));assert.equal(deletion().length,0);
      assert.equal(stringify(runtime),runtimeBefore);
      console.log('删除入站 Page: PASS (HTTP simulated, '+originals.length+' reciprocal Submit/no-op entries, two generation guards, original Save/failure/text/Node/API/pending/reload/restore)');
    } else if (process.env.XUI_OUTBOUND_COMBINATION_ONLY === '1') {
      const combination=()=>dlg('编辑出站基础设置');
      const open=existing('已有本地基础 出站','编辑出站基础设置','ou','outbounds');
      const changeCombination=async(label,value)=>act(async()=>combination()[0].find(e=>['select','input'].includes(e.type)&&e.props['aria-label']===label).props.onChange({target:{value}}));
      const set=kind=>changeCombination('出站传输',kind);
      const submitNew=()=>click('提交 出站基础设置 到本地草稿');
      const originals=[[existing('已有本地VLESS RAW 出站','编辑出站 VLESS RAW 设置','oraw','outbounds'),'提交 VLESS RAW 到本地草稿','编辑出站 VLESS RAW 设置'],[existing('已有本地RAW 入站','编辑入站 RAW 设置','real'),'提交 入站 RAW 到本地草稿','编辑入站 RAW 设置'],[existing('已有本地VLESS XHTTP 出站','编辑出站 VLESS XHTTP 设置','or','outbounds'),'提交 VLESS XHTTP 到本地草稿','编辑出站 VLESS XHTTP 设置'],[existing('已有本地VLESS REALITY 出站','编辑出站 VLESS REALITY 设置','or','outbounds'),'提交 VLESS REALITY 到本地草稿','编辑出站 VLESS REALITY 设置'],[existing('已有本地VLESS TLS 出站','编辑出站 VLESS TLS 设置','ou','outbounds'),'提交 VLESS TLS 到本地草稿','编辑出站 VLESS TLS 设置'],[existing('已有本地VLESS WebSocket 或 gRPC 出站','编辑出站 VLESS 传输 设置','ou','outbounds'),'提交 VLESS 传输 到本地草稿','编辑出站 VLESS 传输 设置'],[existing('已有本地VLESS 上游 出站','编辑出站 VLESS 上游 设置','ou','outbounds'),'提交 VLESS 上游 到本地草稿','编辑出站 VLESS 上游 设置'],[()=>openBasic(0),'提交到本地草稿','编辑入站基础设置'],...others.filter(([,label])=>label!=='提交 出站基础设置 到本地草稿'),
        [existing('已有本地FinalMask 出站','编辑出站 FinalMask 设置','ov','outbounds'),'提交 VLESS FinalMask 到本地草稿','编辑出站 VLESS FinalMask fields'],
        [async()=>{await click('复制出站');await select('本地复制来源出站','ob-a','outbounds');await basicChange('出站副本标签','copy-out');},'复制出站到本地草稿','复制出站'],
        [async()=>{await click('复制入站');await select('本地复制来源入站','ib-a');await basicChange('副本入站标签','copy-in');await basicChange('副本入站端口','8443');},'复制入站到本地草稿','复制入站'],
        [async()=>{await click('删除出站');await select('要删除的本地出站','ob-a','outbounds');await click('核对要删除的出站');},'确认从本地草稿删除','删除出站']];
      const baseline=Object.fromEntries(['inbounds','outbounds','core','raw_patch'].map(g=>[g,area(g).props.value]));
      const start=calls.length;
      await open();await set('xhttp');await click('取消编辑 出站基础设置');assert.equal(area('outbounds').props.value,baseline.outbounds);
      for(const [openOther,label,dialog] of originals) {
        await open();await set('xhttp');await openOther();await act(async()=>{const submit=dlg(dialog)[0].findAllByType('button').find(e=>e.children.join('')===label);assert.ok(submit,label);submit.props.onClick();});assert.equal(combination().length,0,label);
        await edit('inbounds',baseline.inbounds);await edit('outbounds',baseline.outbounds);
        await openOther();await open();await set('xhttp');await set('grpc');await submitNew();assert.equal(dlg(dialog).length,0,dialog);assert.equal(area('outbounds').props.value,baseline.outbounds);
      }
      assert.equal(calls.length,start);
      for(const [kind,label,requests] of [['pair','生成 REALITY 密钥对',pairRequests],['short','生成并添加一个服务端短 ID',shortIDRequests]]) {
        await others[4][0]();if(kind==='pair')deferPair=true;else deferShortID=true;
        await act(async()=>{button(label).props.onClick();});const request=requests.at(-1);
        await open();await set('xhttp');await submitNew();assert.equal(request.signal.aborted,true);await act(async()=>request.resolve());assert.equal(area('inbounds').props.value,baseline.inbounds);assert.equal(dlg('编辑入站 REALITY 设置').length,0);
        if(kind==='pair')deferPair=false;else deferShortID=false;
        await edit('outbounds',baseline.outbounds);
      }
      await click('编译已保存草稿');await open();await set('xhttp');await changeCombination('出站安全','reality');await changeCombination('tag 操作','set');await changeCombination('tag 值','ordinary-new');await submitNew();assert.doesNotMatch(markup(),/最终 JSON 预览/);
      const local=area('outbounds').props.value;for(const g of ['inbounds','core','raw_patch'])assert.equal(area(g).props.value,baseline[g]);
      failSave=true;await click('保存草稿');assert.equal(area('outbounds').props.value,local);assert.match(markup(),/INTERNAL_ERROR/);failSave=false;await click('保存草稿');assert.deepEqual(Object.keys(parse(calls.filter(([,o])=>o.method==='PATCH').at(-1)[1].body)),['outbounds']);
      for(const g of ['inbounds','outbounds']){await open();await edit(g,area(g).props.value);assert.equal(combination().length,0);}
      await open();for(const g of ['core','raw_patch'])await edit(g,area(g).props.value);assert.equal(combination().length,1);await click('取消编辑 出站基础设置');
      for(const label of ['保存草稿','重新读取已保存草稿','校验已保存草稿','编译已保存草稿']){await open();await click(label);assert.equal(combination().length,0);}
      await click('读取修订历史');await basicChange('历史修订','original-history');await click('恢复所选配置文档');await open();await click('确认恢复');assert.equal(combination().length,0);
      deferCompile=true;await open();await act(async()=>{button('编译已保存草稿').props.onClick();});assert.equal(combination().length,0);assert.equal(button('编辑出站基础设置').props.disabled,true);await act(async()=>finishCompile());deferCompile=false;
      await open();nodes.push({...nodes[0],id:'second-node'});await act(async()=>navigate('/nodes/second-node/xray'));assert.equal(combination().length,0);
      await act(async()=>navigate(`/nodes/${encodeURIComponent(nodeId)}/xray`));await open();await act(async()=>swapClient(Object.create(restApiClient)));assert.equal(combination().length,0);
      assert.equal(stringify(runtime),runtimeBefore);
      console.log('Outbound combinations Page: PASS (HTTP simulated, '+originals.length+' reciprocal Submit/no-op entries, actual changes cancel both REALITY guards, local/Save failure/text/pending/reload/restore/Node/API)');
    } else if (process.env.XUI_VLESS_XHTTP_ONLY === '1') {
      const upstream=()=>dlg('编辑出站 VLESS XHTTP 设置');
      const open=existing('已有本地VLESS XHTTP 出站','编辑出站 VLESS XHTTP 设置','or','outbounds');
      const changeUpstream=async(label,value)=>act(async()=>upstream()[0].find(e=>['select','input'].includes(e.type)&&e.props['aria-label']===label).props.onChange({target:{value}}));
      const set=async value=>{await changeUpstream('Host 操作','set');await changeUpstream('Host 值',value);};
      const submitNew=()=>click('提交 VLESS XHTTP 到本地草稿');
      const originals=[[existing('已有本地VLESS REALITY 出站','编辑出站 VLESS REALITY 设置','or','outbounds'),'提交 VLESS REALITY 到本地草稿','编辑出站 VLESS REALITY 设置'],[existing('已有本地VLESS TLS 出站','编辑出站 VLESS TLS 设置','ou','outbounds'),'提交 VLESS TLS 到本地草稿','编辑出站 VLESS TLS 设置'],[existing('已有本地VLESS WebSocket 或 gRPC 出站','编辑出站 VLESS 传输 设置','ou','outbounds'),'提交 VLESS 传输 到本地草稿','编辑出站 VLESS 传输 设置'],[existing('已有本地VLESS 上游 出站','编辑出站 VLESS 上游 设置','ou','outbounds'),'提交 VLESS 上游 到本地草稿','编辑出站 VLESS 上游 设置'],[()=>openBasic(0),'提交到本地草稿','编辑入站基础设置'],...others,
        [existing('已有本地FinalMask 出站','编辑出站 FinalMask 设置','ov','outbounds'),'提交 VLESS FinalMask 到本地草稿','编辑出站 VLESS FinalMask fields'],
        [async()=>{await click('复制出站');await select('本地复制来源出站','ob-a','outbounds');await basicChange('出站副本标签','copy-out');},'复制出站到本地草稿','复制出站'],
        [async()=>{await click('复制入站');await select('本地复制来源入站','ib-a');await basicChange('副本入站标签','copy-in');await basicChange('副本入站端口','8443');},'复制入站到本地草稿','复制入站'],
        [async()=>{await click('删除出站');await select('要删除的本地出站','ob-a','outbounds');await click('核对要删除的出站');},'确认从本地草稿删除','删除出站']];
      assert.equal(originals.length,28);
      const baseline=Object.fromEntries(['inbounds','outbounds','core','raw_patch'].map(g=>[g,area(g).props.value]));
      const start=calls.length;
      await open();await set('cancel');await click('取消编辑 VLESS XHTTP');assert.equal(area('outbounds').props.value,baseline.outbounds);
      for(const [openOther,label,dialog] of originals) {
        await open();await set('stale');await openOther();await act(async()=>dlg(dialog)[0].findAllByType('button').find(e=>e.children.join('')===label).props.onClick());assert.equal(upstream().length,0,label);
        await edit('inbounds',baseline.inbounds);await edit('outbounds',baseline.outbounds);
        await openOther();await open();await submitNew();assert.equal(dlg(dialog).length,0,dialog);assert.equal(area('outbounds').props.value,baseline.outbounds);
      }
      assert.equal(calls.length,start);
      for(const [kind,label,requests] of [['pair','生成 REALITY 密钥对',pairRequests],['short','生成并添加一个服务端短 ID',shortIDRequests]]) {
        await others[4][0]();if(kind==='pair')deferPair=true;else deferShortID=true;
        await act(async()=>{button(label).props.onClick();});const request=requests.at(-1);
        await open();await submitNew();assert.equal(request.signal.aborted,true);await act(async()=>request.resolve());assert.equal(area('inbounds').props.value,baseline.inbounds);assert.equal(dlg('编辑入站 REALITY 设置').length,0);
        if(kind==='pair')deferPair=false;else deferShortID=false;
      }
      await click('编译已保存草稿');await open();await set('authored');await submitNew();assert.doesNotMatch(markup(),/最终 JSON 预览/);
      const local=area('outbounds').props.value;for(const g of ['inbounds','core','raw_patch'])assert.equal(area(g).props.value,baseline[g]);
      failSave=true;await click('保存草稿');assert.equal(area('outbounds').props.value,local);assert.match(markup(),/INTERNAL_ERROR/);failSave=false;await click('保存草稿');assert.deepEqual(Object.keys(parse(calls.filter(([,o])=>o.method==='PATCH').at(-1)[1].body)),['outbounds']);
      for(const g of ['inbounds','outbounds']){await open();await edit(g,area(g).props.value);assert.equal(upstream().length,0);}
      await open();for(const g of ['core','raw_patch'])await edit(g,area(g).props.value);assert.equal(upstream().length,1);await click('取消编辑 VLESS XHTTP');
      for(const label of ['保存草稿','重新读取已保存草稿','校验已保存草稿','编译已保存草稿']){await open();await click(label);assert.equal(upstream().length,0);}
      await click('读取修订历史');await basicChange('历史修订','original-history');await click('恢复所选配置文档');await open();await click('确认恢复');assert.equal(upstream().length,0);
      deferCompile=true;await open();await act(async()=>{button('编译已保存草稿').props.onClick();});assert.equal(upstream().length,0);assert.equal(button('编辑出站 VLESS XHTTP 设置').props.disabled,true);await act(async()=>finishCompile());deferCompile=false;
      await open();nodes.push({...nodes[0],id:'second-node'});await act(async()=>navigate('/nodes/second-node/xray'));assert.equal(upstream().length,0);
      await act(async()=>navigate(`/nodes/${encodeURIComponent(nodeId)}/xray`));await open();await act(async()=>swapClient(Object.create(restApiClient)));assert.equal(upstream().length,0);
      assert.equal(stringify(runtime),runtimeBefore);
      console.log('VLESS XHTTP Page: PASS (HTTP simulated, 28 existing reciprocal Submit/no-op entries, both generation guards, original local/Save failure, text/pending/reload/restore/Node/API)');
    } else if (process.env.XUI_VLESS_REALITY_ONLY === '1') {
      const upstream=()=>dlg('编辑出站 VLESS REALITY 设置');
      const open=existing('已有本地VLESS REALITY 出站','编辑出站 VLESS REALITY 设置','or','outbounds');
      const changeUpstream=async(label,value)=>act(async()=>upstream()[0].find(e=>['select','input'].includes(e.type)&&e.props['aria-label']===label).props.onChange({target:{value}}));
      const set=async value=>{await changeUpstream('ServerName 操作','set');await changeUpstream('ServerName 值',value);};
      const submitNew=()=>click('提交 VLESS REALITY 到本地草稿');
      const originals=[[existing('已有本地VLESS TLS 出站','编辑出站 VLESS TLS 设置','ou','outbounds'),'提交 VLESS TLS 到本地草稿','编辑出站 VLESS TLS 设置'],[existing('已有本地VLESS WebSocket 或 gRPC 出站','编辑出站 VLESS 传输 设置','ou','outbounds'),'提交 VLESS 传输 到本地草稿','编辑出站 VLESS 传输 设置'],[existing('已有本地VLESS 上游 出站','编辑出站 VLESS 上游 设置','ou','outbounds'),'提交 VLESS 上游 到本地草稿','编辑出站 VLESS 上游 设置'],[()=>openBasic(0),'提交到本地草稿','编辑入站基础设置'],...others,
        [existing('已有本地FinalMask 出站','编辑出站 FinalMask 设置','ov','outbounds'),'提交 VLESS FinalMask 到本地草稿','编辑出站 VLESS FinalMask fields'],
        [async()=>{await click('复制出站');await select('本地复制来源出站','ob-a','outbounds');await basicChange('出站副本标签','copy-out');},'复制出站到本地草稿','复制出站'],
        [async()=>{await click('复制入站');await select('本地复制来源入站','ib-a');await basicChange('副本入站标签','copy-in');await basicChange('副本入站端口','8443');},'复制入站到本地草稿','复制入站'],
        [async()=>{await click('删除出站');await select('要删除的本地出站','ob-a','outbounds');await click('核对要删除的出站');},'确认从本地草稿删除','删除出站']];
      assert.equal(originals.length,27);
      const baseline=Object.fromEntries(['inbounds','outbounds','core','raw_patch'].map(g=>[g,area(g).props.value]));
      const start=calls.length;
      await open();await set('cancel');await click('取消编辑 VLESS REALITY');assert.equal(area('outbounds').props.value,baseline.outbounds);
      for(const [openOther,label,dialog] of originals) {
        await open();await set('stale');await openOther();await act(async()=>dlg(dialog)[0].findAllByType('button').find(e=>e.children.join('')===label).props.onClick());assert.equal(upstream().length,0,label);
        await edit('inbounds',baseline.inbounds);await edit('outbounds',baseline.outbounds);
        await openOther();await open();await submitNew();assert.equal(dlg(dialog).length,0,dialog);assert.equal(area('outbounds').props.value,baseline.outbounds);
      }
      assert.equal(calls.length,start);
      for(const [kind,label,requests] of [['pair','生成 REALITY 密钥对',pairRequests],['short','生成并添加一个服务端短 ID',shortIDRequests]]) {
        await others[4][0]();if(kind==='pair')deferPair=true;else deferShortID=true;
        await act(async()=>{button(label).props.onClick();});const request=requests.at(-1);
        await open();await submitNew();assert.equal(request.signal.aborted,true);await act(async()=>request.resolve());assert.equal(area('inbounds').props.value,baseline.inbounds);assert.equal(dlg('编辑入站 REALITY 设置').length,0);
        if(kind==='pair')deferPair=false;else deferShortID=false;
      }
      await click('编译已保存草稿');await open();await set('authored');await submitNew();assert.doesNotMatch(markup(),/最终 JSON 预览/);
      const local=area('outbounds').props.value;for(const g of ['inbounds','core','raw_patch'])assert.equal(area(g).props.value,baseline[g]);
      failSave=true;await click('保存草稿');assert.equal(area('outbounds').props.value,local);assert.match(markup(),/INTERNAL_ERROR/);failSave=false;await click('保存草稿');assert.deepEqual(Object.keys(parse(calls.filter(([,o])=>o.method==='PATCH').at(-1)[1].body)),['outbounds']);
      for(const g of ['inbounds','outbounds']){await open();await edit(g,area(g).props.value);assert.equal(upstream().length,0);}
      await open();for(const g of ['core','raw_patch'])await edit(g,area(g).props.value);assert.equal(upstream().length,1);await click('取消编辑 VLESS REALITY');
      for(const label of ['保存草稿','重新读取已保存草稿','校验已保存草稿','编译已保存草稿']){await open();await click(label);assert.equal(upstream().length,0);}
      await click('读取修订历史');await basicChange('历史修订','original-history');await click('恢复所选配置文档');await open();await click('确认恢复');assert.equal(upstream().length,0);
      deferCompile=true;await open();await act(async()=>{button('编译已保存草稿').props.onClick();});assert.equal(upstream().length,0);assert.equal(button('编辑出站 VLESS REALITY 设置').props.disabled,true);await act(async()=>finishCompile());deferCompile=false;
      await open();nodes.push({...nodes[0],id:'second-node'});await act(async()=>navigate('/nodes/second-node/xray'));assert.equal(upstream().length,0);
      await act(async()=>navigate(`/nodes/${encodeURIComponent(nodeId)}/xray`));await open();await act(async()=>swapClient(Object.create(restApiClient)));assert.equal(upstream().length,0);
      assert.equal(stringify(runtime),runtimeBefore);
      console.log('VLESS REALITY Page: PASS (HTTP simulated, 27 existing reciprocal Submit/no-op entries, both generation guards, original local/Save failure, text/pending/reload/restore/Node/API)');
    } else if (process.env.XUI_VLESS_TLS_ONLY === '1') {
      const upstream=()=>dlg('编辑出站 VLESS TLS 设置');
      const open=existing('已有本地VLESS TLS 出站','编辑出站 VLESS TLS 设置','ou','outbounds');
      const changeUpstream=async(label,value)=>act(async()=>upstream()[0].find(e=>['select','input'].includes(e.type)&&e.props['aria-label']===label).props.onChange({target:{value}}));
      const set=async value=>{await changeUpstream('ServerName 操作','set');await changeUpstream('ServerName 值',value);};
      const submitNew=()=>click('提交 VLESS TLS 到本地草稿');
      const originals=[[existing('已有本地VLESS WebSocket 或 gRPC 出站','编辑出站 VLESS 传输 设置','ou','outbounds'),'提交 VLESS 传输 到本地草稿','编辑出站 VLESS 传输 设置'],[existing('已有本地VLESS 上游 出站','编辑出站 VLESS 上游 设置','ou','outbounds'),'提交 VLESS 上游 到本地草稿','编辑出站 VLESS 上游 设置'],[()=>openBasic(0),'提交到本地草稿','编辑入站基础设置'],...others,
        [existing('已有本地FinalMask 出站','编辑出站 FinalMask 设置','ov','outbounds'),'提交 VLESS FinalMask 到本地草稿','编辑出站 VLESS FinalMask fields'],
        [async()=>{await click('复制出站');await select('本地复制来源出站','ob-a','outbounds');await basicChange('出站副本标签','copy-out');},'复制出站到本地草稿','复制出站'],
        [async()=>{await click('复制入站');await select('本地复制来源入站','ib-a');await basicChange('副本入站标签','copy-in');await basicChange('副本入站端口','8443');},'复制入站到本地草稿','复制入站'],
        [async()=>{await click('删除出站');await select('要删除的本地出站','ob-a','outbounds');await click('核对要删除的出站');},'确认从本地草稿删除','删除出站']];
      assert.equal(originals.length,26);
      const baseline=Object.fromEntries(['inbounds','outbounds','core','raw_patch'].map(g=>[g,area(g).props.value]));
      const start=calls.length;
      await open();await set('cancel');await click('取消编辑 VLESS TLS');assert.equal(area('outbounds').props.value,baseline.outbounds);
      for(const [openOther,label,dialog] of originals) {
        await open();await set('stale');await openOther();await act(async()=>dlg(dialog)[0].findAllByType('button').find(e=>e.children.join('')===label).props.onClick());assert.equal(upstream().length,0,label);
        await edit('inbounds',baseline.inbounds);await edit('outbounds',baseline.outbounds);
        await openOther();await open();await submitNew();assert.equal(dlg(dialog).length,0,dialog);assert.equal(area('outbounds').props.value,baseline.outbounds);
      }
      assert.equal(calls.length,start);
      for(const [kind,label,requests] of [['pair','生成 REALITY 密钥对',pairRequests],['short','生成并添加一个服务端短 ID',shortIDRequests]]) {
        await others[4][0]();if(kind==='pair')deferPair=true;else deferShortID=true;
        await act(async()=>{button(label).props.onClick();});const request=requests.at(-1);
        await open();await submitNew();assert.equal(request.signal.aborted,true);await act(async()=>request.resolve());assert.equal(area('inbounds').props.value,baseline.inbounds);assert.equal(dlg('编辑入站 REALITY 设置').length,0);
        if(kind==='pair')deferPair=false;else deferShortID=false;
      }
      await click('编译已保存草稿');await open();await set('authored');await submitNew();assert.doesNotMatch(markup(),/最终 JSON 预览/);
      const local=area('outbounds').props.value;for(const g of ['inbounds','core','raw_patch'])assert.equal(area(g).props.value,baseline[g]);
      failSave=true;await click('保存草稿');assert.equal(area('outbounds').props.value,local);assert.match(markup(),/INTERNAL_ERROR/);failSave=false;await click('保存草稿');assert.deepEqual(Object.keys(parse(calls.filter(([,o])=>o.method==='PATCH').at(-1)[1].body)),['outbounds']);
      for(const g of ['inbounds','outbounds']){await open();await edit(g,area(g).props.value);assert.equal(upstream().length,0);}
      await open();for(const g of ['core','raw_patch'])await edit(g,area(g).props.value);assert.equal(upstream().length,1);await click('取消编辑 VLESS TLS');
      for(const label of ['保存草稿','重新读取已保存草稿','校验已保存草稿','编译已保存草稿']){await open();await click(label);assert.equal(upstream().length,0);}
      await click('读取修订历史');await basicChange('历史修订','original-history');await click('恢复所选配置文档');await open();await click('确认恢复');assert.equal(upstream().length,0);
      deferCompile=true;await open();await act(async()=>{button('编译已保存草稿').props.onClick();});assert.equal(upstream().length,0);assert.equal(button('编辑出站 VLESS TLS 设置').props.disabled,true);await act(async()=>finishCompile());deferCompile=false;
      await open();nodes.push({...nodes[0],id:'second-node'});await act(async()=>navigate('/nodes/second-node/xray'));assert.equal(upstream().length,0);
      await act(async()=>navigate(`/nodes/${encodeURIComponent(nodeId)}/xray`));await open();await act(async()=>swapClient(Object.create(restApiClient)));assert.equal(upstream().length,0);
      assert.equal(stringify(runtime),runtimeBefore);
      console.log('VLESS TLS Page: PASS (HTTP simulated, 26 existing reciprocal Submit/no-op entries, both generation guards, original local/Save failure, text/pending/reload/restore/Node/API)');
    } else if (process.env.XUI_VLESS_TRANSPORT_ONLY === '1') {
      const upstream=()=>dlg('编辑出站 VLESS 传输 设置');
      const open=existing('已有本地VLESS WebSocket 或 gRPC 出站','编辑出站 VLESS 传输 设置','ou','outbounds');
      const changeUpstream=async(label,value)=>act(async()=>upstream()[0].find(e=>['select','input'].includes(e.type)&&e.props['aria-label']===label).props.onChange({target:{value}}));
      const set=async value=>{await changeUpstream('ServiceName 操作','set');await changeUpstream('ServiceName 值',value);};
      const submitNew=()=>click('提交 VLESS 传输 到本地草稿');
      const originals=[[existing('已有本地VLESS 上游 出站','编辑出站 VLESS 上游 设置','ou','outbounds'),'提交 VLESS 上游 到本地草稿','编辑出站 VLESS 上游 设置'],[()=>openBasic(0),'提交到本地草稿','编辑入站基础设置'],...others,
        [existing('已有本地FinalMask 出站','编辑出站 FinalMask 设置','ov','outbounds'),'提交 VLESS FinalMask 到本地草稿','编辑出站 VLESS FinalMask fields'],
        [async()=>{await click('复制出站');await select('本地复制来源出站','ob-a','outbounds');await basicChange('出站副本标签','copy-out');},'复制出站到本地草稿','复制出站'],
        [async()=>{await click('复制入站');await select('本地复制来源入站','ib-a');await basicChange('副本入站标签','copy-in');await basicChange('副本入站端口','8443');},'复制入站到本地草稿','复制入站'],
        [async()=>{await click('删除出站');await select('要删除的本地出站','ob-a','outbounds');await click('核对要删除的出站');},'确认从本地草稿删除','删除出站']];
      assert.equal(originals.length,25);
      const baseline=Object.fromEntries(['inbounds','outbounds','core','raw_patch'].map(g=>[g,area(g).props.value]));
      const start=calls.length;
      await open();await set('cancel');await click('取消编辑 VLESS 传输');assert.equal(area('outbounds').props.value,baseline.outbounds);
      for(const [openOther,label,dialog] of originals) {
        await open();await set('stale');await openOther();await act(async()=>dlg(dialog)[0].findAllByType('button').find(e=>e.children.join('')===label).props.onClick());assert.equal(upstream().length,0,label);
        await edit('inbounds',baseline.inbounds);await edit('outbounds',baseline.outbounds);
        await openOther();await open();await submitNew();assert.equal(dlg(dialog).length,0,dialog);assert.equal(area('outbounds').props.value,baseline.outbounds);
      }
      assert.equal(calls.length,start);
      for(const [kind,label,requests] of [['pair','生成 REALITY 密钥对',pairRequests],['short','生成并添加一个服务端短 ID',shortIDRequests]]) {
        await others[4][0]();if(kind==='pair')deferPair=true;else deferShortID=true;
        await act(async()=>{button(label).props.onClick();});const request=requests.at(-1);
        await open();await submitNew();assert.equal(request.signal.aborted,true);await act(async()=>request.resolve());assert.equal(area('inbounds').props.value,baseline.inbounds);assert.equal(dlg('编辑入站 REALITY 设置').length,0);
        if(kind==='pair')deferPair=false;else deferShortID=false;
      }
      await click('编译已保存草稿');await open();await set('authored');await submitNew();assert.doesNotMatch(markup(),/最终 JSON 预览/);
      const local=area('outbounds').props.value;for(const g of ['inbounds','core','raw_patch'])assert.equal(area(g).props.value,baseline[g]);
      failSave=true;await click('保存草稿');assert.equal(area('outbounds').props.value,local);assert.match(markup(),/INTERNAL_ERROR/);failSave=false;await click('保存草稿');assert.deepEqual(Object.keys(parse(calls.filter(([,o])=>o.method==='PATCH').at(-1)[1].body)),['outbounds']);
      for(const g of ['inbounds','outbounds']){await open();await edit(g,area(g).props.value);assert.equal(upstream().length,0);}
      await open();for(const g of ['core','raw_patch'])await edit(g,area(g).props.value);assert.equal(upstream().length,1);await click('取消编辑 VLESS 传输');
      for(const label of ['保存草稿','重新读取已保存草稿','校验已保存草稿','编译已保存草稿']){await open();await click(label);assert.equal(upstream().length,0);}
      await click('读取修订历史');await basicChange('历史修订','original-history');await click('恢复所选配置文档');await open();await click('确认恢复');assert.equal(upstream().length,0);
      deferCompile=true;await open();await act(async()=>{button('编译已保存草稿').props.onClick();});assert.equal(upstream().length,0);assert.equal(button('编辑出站 VLESS 传输 设置').props.disabled,true);await act(async()=>finishCompile());deferCompile=false;
      await open();nodes.push({...nodes[0],id:'second-node'});await act(async()=>navigate('/nodes/second-node/xray'));assert.equal(upstream().length,0);
      await act(async()=>navigate(`/nodes/${encodeURIComponent(nodeId)}/xray`));await open();await act(async()=>swapClient(Object.create(restApiClient)));assert.equal(upstream().length,0);
      assert.equal(stringify(runtime),runtimeBefore);
      console.log('VLESS transport Page: PASS (HTTP simulated, 25 existing reciprocal Submit/no-op entries, both generation guards, original local/Save failure, text/pending/reload/restore/Node/API)');
    } else if (process.env.XUI_VLESS_FINALMASK_ONLY === '1') {
      const upstream=()=>dlg('编辑出站 VLESS FinalMask fields');
      const open=existing('已有本地FinalMask 出站','编辑出站 FinalMask 设置','ou','outbounds');
      const changeUpstream=async(label,value)=>act(async()=>upstream()[0].find(e=>['select','input','textarea'].includes(e.type)&&e.props['aria-label']===label).props.onChange({target:{value}}));
      const set=async value=>{await changeUpstream('final_mask 操作','use');await changeUpstream('quicParams 操作','use');await changeUpstream('congestion 操作','set');await changeUpstream('congestion 值',value);};
      const submitNew=()=>click('提交 VLESS FinalMask 到本地草稿');
      const originals=[[existing('已有本地VLESS RAW 出站','编辑出站 VLESS RAW 设置','oraw','outbounds'),'提交 VLESS RAW 到本地草稿','编辑出站 VLESS RAW 设置'],[existing('已有本地RAW 入站','编辑入站 RAW 设置','real'),'提交 入站 RAW 到本地草稿','编辑入站 RAW 设置'],[existing('已有本地VLESS XHTTP 出站','编辑出站 VLESS XHTTP 设置','or','outbounds'),'提交 VLESS XHTTP 到本地草稿','编辑出站 VLESS XHTTP 设置'],[existing('已有本地VLESS REALITY 出站','编辑出站 VLESS REALITY 设置','or','outbounds'),'提交 VLESS REALITY 到本地草稿','编辑出站 VLESS REALITY 设置'],[existing('已有本地VLESS TLS 出站','编辑出站 VLESS TLS 设置','ou','outbounds'),'提交 VLESS TLS 到本地草稿','编辑出站 VLESS TLS 设置'],[existing('已有本地VLESS WebSocket 或 gRPC 出站','编辑出站 VLESS 传输 设置','ou','outbounds'),'提交 VLESS 传输 到本地草稿','编辑出站 VLESS 传输 设置'],[existing('已有本地VLESS 上游 出站','编辑出站 VLESS 上游 设置','ou','outbounds'),'提交 VLESS 上游 到本地草稿','编辑出站 VLESS 上游 设置'],[()=>openBasic(0),'提交到本地草稿','编辑入站基础设置'],...others,
        [existing('已有本地FinalMask 出站','编辑出站 FinalMask 设置','ov','outbounds'),'提交 VLESS FinalMask 到本地草稿','编辑出站 VLESS FinalMask fields'],
        [async()=>{await click('复制出站');await select('本地复制来源出站','ob-a','outbounds');await basicChange('出站副本标签','copy-out');},'复制出站到本地草稿','复制出站'],
        [async()=>{await click('复制入站');await select('本地复制来源入站','ib-a');await basicChange('副本入站标签','copy-in');await basicChange('副本入站端口','8443');},'复制入站到本地草稿','复制入站'],
        [async()=>{await click('删除出站');await select('要删除的本地出站','ob-a','outbounds');await click('核对要删除的出站');},'确认从本地草稿删除','删除出站']];
      assert.equal(originals.length,31);
      const baseline=Object.fromEntries(['inbounds','outbounds','core','raw_patch'].map(g=>[g,area(g).props.value]));
      const start=calls.length;
      await open();await set('cancel');await click('取消 VLESS FinalMask 编辑');assert.equal(area('outbounds').props.value,baseline.outbounds);
      for(const [openOther,label,dialog] of originals) {
        await open();await set('stale');await openOther();await act(async()=>dlg(dialog)[0].findAllByType('button').find(e=>e.children.join('')===label).props.onClick());assert.equal(upstream().length,0,label);
        await edit('inbounds',baseline.inbounds);await edit('outbounds',baseline.outbounds);
        await openOther();await open();await submitNew();assert.equal(dlg(dialog).length,0,dialog);assert.equal(area('outbounds').props.value,baseline.outbounds);
      }
      assert.equal(calls.length,start);
      for(const [kind,label,requests] of [['pair','生成 REALITY 密钥对',pairRequests],['short','生成并添加一个服务端短 ID',shortIDRequests]]) {
        await others[4][0]();if(kind==='pair')deferPair=true;else deferShortID=true;
        await act(async()=>{button(label).props.onClick();});const request=requests.at(-1);
        await open();await submitNew();assert.equal(request.signal.aborted,true);await act(async()=>request.resolve());assert.equal(area('inbounds').props.value,baseline.inbounds);assert.equal(dlg('编辑入站 REALITY 设置').length,0);
        if(kind==='pair')deferPair=false;else deferShortID=false;
      }
      await click('编译已保存草稿');await open();await set('authored');await submitNew();assert.doesNotMatch(markup(),/最终 JSON 预览/);
      const local=area('outbounds').props.value;for(const g of ['inbounds','core','raw_patch'])assert.equal(area(g).props.value,baseline[g]);
      failSave=true;await click('保存草稿');assert.equal(area('outbounds').props.value,local);assert.match(markup(),/INTERNAL_ERROR/);failSave=false;await click('保存草稿');assert.deepEqual(Object.keys(parse(calls.filter(([,o])=>o.method==='PATCH').at(-1)[1].body)),['outbounds']);
      for(const g of ['inbounds','outbounds']){await open();await edit(g,area(g).props.value);assert.equal(upstream().length,0);}
      await open();for(const g of ['core','raw_patch'])await edit(g,area(g).props.value);assert.equal(upstream().length,1);await click('取消 VLESS FinalMask 编辑');
      for(const label of ['保存草稿','重新读取已保存草稿','校验已保存草稿','编译已保存草稿']){await open();await click(label);assert.equal(upstream().length,0);}
      await click('读取修订历史');await basicChange('历史修订','original-history');await click('恢复所选配置文档');await open();await click('确认恢复');assert.equal(upstream().length,0);
      deferCompile=true;await open();await act(async()=>{button('编译已保存草稿').props.onClick();});assert.equal(upstream().length,0);assert.equal(button('编辑出站 FinalMask 设置').props.disabled,true);await act(async()=>finishCompile());deferCompile=false;
      await open();nodes.push({...nodes[0],id:'second-node'});await act(async()=>navigate('/nodes/second-node/xray'));assert.equal(upstream().length,0);
      await act(async()=>navigate(`/nodes/${encodeURIComponent(nodeId)}/xray`));await open();await act(async()=>swapClient(Object.create(restApiClient)));assert.equal(upstream().length,0);
      assert.equal(stringify(runtime),runtimeBefore);
      console.log('Ordinary VLESS FinalMask Page: PASS (HTTP simulated, 31 existing reciprocal Submit/no-op entries, both generation guards, original local/Save failure, text/pending/reload/restore/Node/API)');
    } else if (process.env.XUI_VLESS_UPSTREAM_ONLY === '1') {
      const upstream=()=>dlg('编辑出站 VLESS 上游 设置');
      const open=existing('已有本地VLESS 上游 出站','编辑出站 VLESS 上游 设置','ou','outbounds');
      const changeUpstream=async(label,value)=>act(async()=>upstream()[0].find(e=>['select','input'].includes(e.type)&&e.props['aria-label']===label).props.onChange({target:{value}}));
      const set=async value=>{await changeUpstream('address 操作','set');await changeUpstream('address 值',value);};
      const submitNew=()=>click('提交 VLESS 上游 到本地草稿');
      const originals=[[()=>openBasic(0),'提交到本地草稿','编辑入站基础设置'],...others,
        [existing('已有本地FinalMask 出站','编辑出站 FinalMask 设置','ov','outbounds'),'提交 VLESS FinalMask 到本地草稿','编辑出站 VLESS FinalMask fields'],
        [async()=>{await click('复制出站');await select('本地复制来源出站','ob-a','outbounds');await basicChange('出站副本标签','copy-out');},'复制出站到本地草稿','复制出站'],
        [async()=>{await click('复制入站');await select('本地复制来源入站','ib-a');await basicChange('副本入站标签','copy-in');await basicChange('副本入站端口','8443');},'复制入站到本地草稿','复制入站'],
        [async()=>{await click('删除出站');await select('要删除的本地出站','ob-a','outbounds');await click('核对要删除的出站');},'确认从本地草稿删除','删除出站']];
      assert.equal(originals.length,24);
      const baseline=Object.fromEntries(['inbounds','outbounds','core','raw_patch'].map(g=>[g,area(g).props.value]));
      const start=calls.length;
      await open();await set('cancel');await click('取消编辑 VLESS 上游');assert.equal(area('outbounds').props.value,baseline.outbounds);
      for(const [openOther,label,dialog] of originals) {
        await open();await set('stale');await openOther();await act(async()=>dlg(dialog)[0].findAllByType('button').find(e=>e.children.join('')===label).props.onClick());assert.equal(upstream().length,0,label);
        await edit('inbounds',baseline.inbounds);await edit('outbounds',baseline.outbounds);
        await openOther();await open();await submitNew();assert.equal(dlg(dialog).length,0,dialog);assert.equal(area('outbounds').props.value,baseline.outbounds);
      }
      assert.equal(calls.length,start);
      for(const [kind,label,requests] of [['pair','生成 REALITY 密钥对',pairRequests],['short','生成并添加一个服务端短 ID',shortIDRequests]]) {
        await others[4][0]();if(kind==='pair')deferPair=true;else deferShortID=true;
        await act(async()=>{button(label).props.onClick();});const request=requests.at(-1);
        await open();await submitNew();assert.equal(request.signal.aborted,true);await act(async()=>request.resolve());assert.equal(area('inbounds').props.value,baseline.inbounds);assert.equal(dlg('编辑入站 REALITY 设置').length,0);
        if(kind==='pair')deferPair=false;else deferShortID=false;
      }
      await click('编译已保存草稿');await open();await set('authored');await submitNew();assert.doesNotMatch(markup(),/最终 JSON 预览/);
      const local=area('outbounds').props.value;for(const g of ['inbounds','core','raw_patch'])assert.equal(area(g).props.value,baseline[g]);
      failSave=true;await click('保存草稿');assert.equal(area('outbounds').props.value,local);assert.match(markup(),/INTERNAL_ERROR/);failSave=false;await click('保存草稿');assert.deepEqual(Object.keys(parse(calls.filter(([,o])=>o.method==='PATCH').at(-1)[1].body)),['outbounds']);
      for(const g of ['inbounds','outbounds']){await open();await edit(g,area(g).props.value);assert.equal(upstream().length,0);}
      await open();for(const g of ['core','raw_patch'])await edit(g,area(g).props.value);assert.equal(upstream().length,1);await click('取消编辑 VLESS 上游');
      for(const label of ['保存草稿','重新读取已保存草稿','校验已保存草稿','编译已保存草稿']){await open();await click(label);assert.equal(upstream().length,0);}
      await click('读取修订历史');await basicChange('历史修订','original-history');await click('恢复所选配置文档');await open();await click('确认恢复');assert.equal(upstream().length,0);
      deferCompile=true;await open();await act(async()=>{button('编译已保存草稿').props.onClick();});assert.equal(upstream().length,0);assert.equal(button('编辑出站 VLESS 上游 设置').props.disabled,true);await act(async()=>finishCompile());deferCompile=false;
      await open();nodes.push({...nodes[0],id:'second-node'});await act(async()=>navigate('/nodes/second-node/xray'));assert.equal(upstream().length,0);
      await act(async()=>navigate(`/nodes/${encodeURIComponent(nodeId)}/xray`));await open();await act(async()=>swapClient(Object.create(restApiClient)));assert.equal(upstream().length,0);
      assert.equal(stringify(runtime),runtimeBefore);
      console.log('VLESS upstream Page: PASS (HTTP simulated, 24 existing reciprocal Submit/no-op entries, both generation guards, original local/Save failure, text/pending/reload/restore/Node/API)');
    } else if (process.env.XUI_OUTBOUND_DELETE_ONLY === '1') {
      const deletion=()=>dlg('删除出站');
      const openDelete=async()=>{await click('删除出站');await select('要删除的本地出站','oraw','outbounds');await click('核对要删除的出站');};
      const remove=()=>click('确认从本地草稿删除');
      const originals=[[()=>openBasic(0),'提交到本地草稿','编辑入站基础设置'],...others,
        [existing('已有本地FinalMask 出站','编辑出站 FinalMask 设置','ov','outbounds'),'提交 VLESS FinalMask 到本地草稿','编辑出站 VLESS FinalMask fields'],
        [async()=>{await click('复制出站');await select('本地复制来源出站','ob-a','outbounds');await basicChange('出站副本标签','copy-out');},'复制出站到本地草稿','复制出站'],
        [async()=>{await click('复制入站');await select('本地复制来源入站','ib-a');await basicChange('副本入站标签','copy-in');await basicChange('副本入站端口','8443');},'复制入站到本地草稿','复制入站']];
      assert.equal(originals.length,23);
      const submit=async(label,dialog)=>act(async()=>dlg(dialog)[0].findAllByType('button').find(e=>e.children.join('')===label).props.onClick());
      const baseline=Object.fromEntries(['inbounds','outbounds','core','raw_patch'].map(g=>[g,area(g).props.value]));
      const startCalls=calls.length;
      const downloadSource={id:'delete-download-source',tag:'download-source',protocol:'vless',vless:{id:'upstream-account',
        transport:{Kind:'xhttp',XHTTP:{Mode:'packet-up'}},security:{Kind:'none'},
        download_settings:{address:'download.test',port:443,transport:{Kind:'xhttp',XHTTP:{}},security:{Kind:'none'},sockopt:{dialerProxy:'ordinary-raw'}}}};
      const retained={id:'delete-retained',tag:'retained-tag',protocol:'freedom',freedom:{user_level:0}};
      const downloadRows=[...parse(baseline.outbounds),retained,downloadSource];
      const referencedInbounds=parse(baseline.inbounds);referencedInbounds[0].default_outbound_id='oraw';
      await edit('inbounds',stringify(referencedInbounds,null,2));
      await edit('outbounds',stringify(downloadRows,null,2));
      await click('删除出站');await select('要删除的本地出站','oraw','outbounds');
      assert.equal(button('核对要删除的出站').props.disabled,true);
      assert.match(markup(),/inbounds\[0\]\.default_outbound_id/);
      assert.match(markup(),/outbounds\[.*\]\.vless\.download_设置\.sockopt\.dialer代理/);
      assert.equal(button('确认从本地草稿删除'),undefined);
      const blockedText=area('outbounds').props.value;await click('取消删除出站');assert.equal(area('outbounds').props.value,blockedText);
      await openBasic(0);await basicChange('入站默认出站',String(downloadRows.findIndex(row=>row.id===retained.id)));await click('提交到本地草稿');
      referencedInbounds[0].default_outbound_id=retained.id;
      assert.deepEqual(parse(area('inbounds').props.value),referencedInbounds);
      await select('已有本地VLESS XHTTP 出站',downloadSource.id,'outbounds');await click('编辑出站 VLESS XHTTP 设置');
      const downloadChange=async(label,value)=>act(async()=>dlg('编辑出站 VLESS XHTTP 设置')[0].find(e=>e.props['aria-label']===label).props.onChange({target:{value}}));
      await downloadChange('download_settings 操作','use');
      const socketScope=()=>dlg('编辑出站 VLESS XHTTP 设置')[0].find(e=>e.props['aria-label']==='下载 Sockopt');
      const socketChange=async(label,value)=>act(async()=>socketScope().find(e=>e.props['aria-label']===label).props.onChange({target:{value}}));
      await socketChange('sockopt 操作','use');await socketChange('dialerProxy 操作','set');await socketChange('dialerProxy 值',retained.tag);
      await click('提交 VLESS XHTTP 到本地草稿');
      const editedDownload=parse(stringify(downloadRows));editedDownload.at(-1).vless.download_settings.sockopt.dialerProxy=retained.tag;
      assert.deepEqual(parse(area('outbounds').props.value),editedDownload);
      await click('删除出站');assert.equal(basicControl('要删除的本地出站').props.value,'');
      await select('要删除的本地出站','oraw','outbounds');assert.equal(button('核对要删除的出站').props.disabled,false);
      await click('核对要删除的出站');await remove();
      assert.deepEqual(parse(area('outbounds').props.value),editedDownload.filter(row=>row.id!=='oraw'));
      for(const g of ['core','raw_patch'])assert.equal(area(g).props.value,baseline[g]);
      assert.deepEqual(parse(area('inbounds').props.value),referencedInbounds);
      assert.equal(calls.length,startCalls,'blocked deletion, explicit download edit and final single deletion are HTTP-free');
      await edit('inbounds',baseline.inbounds);await edit('outbounds',baseline.outbounds);
      await others[4][0]();await openDelete();await click('取消删除出站');assert.equal(dlg(others[4][2]).length,1);await click('取消编辑 REALITY');
      for(const [openOther,label,dialog] of originals) {
        await openDelete();await openOther();await submit(label,dialog);assert.equal(deletion().length,0,label);
        await edit('inbounds',baseline.inbounds);await edit('outbounds',baseline.outbounds);
        await openOther();await openDelete();await remove();assert.equal(dlg(dialog).length,0,dialog);
        assert.deepEqual(parse(area('outbounds').props.value),parse(baseline.outbounds).filter(row=>row.id!=='oraw'));
        for(const g of ['inbounds','core','raw_patch'])assert.equal(area(g).props.value,baseline[g]);
        await edit('outbounds',baseline.outbounds);
      }
      assert.equal(calls.length,startCalls,'Deletion and related local Submit/no-op stay HTTP-free');
      for(const [kind,label,requests] of [['pair','生成 REALITY 密钥对',pairRequests],['short','生成并添加一个服务端短 ID',shortIDRequests]]) {
        await others[4][0]();if(kind==='pair')deferPair=true;else deferShortID=true;
        await act(async()=>{button(label).props.onClick();});const request=requests.at(-1);
        await openDelete();await remove();const local=area('outbounds').props.value;
        assert.equal(request.signal.aborted,true);await act(async()=>request.resolve());assert.equal(area('outbounds').props.value,local);assert.equal(dlg('编辑入站 REALITY 设置').length,0);
        assert.doesNotMatch(area('inbounds').props.value,/late-private|fedcba9876543210/);if(kind==='pair')deferPair=false;else deferShortID=false;await edit('outbounds',baseline.outbounds);
      }
      await click('校验已保存草稿');await click('编译已保存草稿');await click('与最近确认应用的版本比较');
      await openDelete();await remove();assert.doesNotMatch(markup(),/Final JSON preview|Model validation failed/);
      const local=area('outbounds').props.value;failSave=true;await click('保存草稿');assert.equal(area('outbounds').props.value,local);assert.deepEqual(parse(stringify(stored.document.outbounds)),parse(baseline.outbounds));assert.match(markup(),/INTERNAL_ERROR/);assert.match(markup(),/req-failure/);failSave=false;
      await click('保存草稿');assert.deepEqual(stored.document.outbounds,parse(local));assert.deepEqual(Object.keys(parse(calls.filter(([,o])=>o.method==='PATCH').at(-1)[1].body)),['outbounds']);
      // Keep a remaining candidate for each lifetime check.
      const openRemaining=async()=>{await click('删除出站');await select('要删除的本地出站','socks','outbounds');await click('核对要删除的出站');};
      for(const g of ['inbounds','outbounds']){await openRemaining();await edit(g,area(g).props.value);assert.equal(deletion().length,0);}
      await openRemaining();for(const g of ['core','raw_patch'])await edit(g,area(g).props.value);assert.equal(deletion().length,1);await click('取消删除出站');
      for(const label of ['保存草稿','重新读取已保存草稿','校验已保存草稿','编译已保存草稿']){await openRemaining();await click(label);assert.equal(deletion().length,0);}
      deferCompile=true;await openRemaining();await act(async()=>{button('编译已保存草稿').props.onClick();});assert.equal(deletion().length,0);assert.equal(button('删除出站').props.disabled,true);await act(async()=>finishCompile());deferCompile=false;
      await click('读取修订历史');await basicChange('历史修订','original-history');await click('恢复所选配置文档');await openRemaining();await click('确认恢复');assert.equal(deletion().length,0);
      await openRemaining();nodes.push({...nodes[0],id:'second-node'});await act(async()=>navigate('/nodes/second-node/xray'));assert.equal(deletion().length,0);
      await act(async()=>navigate(`/nodes/${encodeURIComponent(nodeId)}/xray`));await openRemaining();await act(async()=>swapClient(Object.create(restApiClient)));assert.equal(deletion().length,0);
      assert.equal(stringify(runtime),runtimeBefore);
      console.log('Ordinary VLESS deletion Page: PASS (HTTP simulated, 23 related entries/reciprocal no-op invalidation, two guards, three texts, Save failure and lifecycle)');
    } else if (process.env.XUI_INBOUND_COPY_ONLY === '1') {
      const copyDialog=()=>dlg('复制入站');
      const openCopy=async()=>{await click('复制入站');await select('本地复制来源入站','ib-a');await basicChange('副本入站标签','copy-local');await basicChange('副本入站端口','8443');};
      const originals=[[()=>openBasic(0),'提交到本地草稿','编辑入站基础设置'],...others, [existing('已有本地FinalMask 出站','编辑出站 FinalMask 设置','ov','outbounds'),'提交 VLESS FinalMask 到本地草稿','编辑出站 VLESS FinalMask fields'], [async()=>{await click('复制出站');await select('本地复制来源出站','ob-a','outbounds');await basicChange('出站副本标签','copy-out');},'复制出站到本地草稿','复制出站']];
      assert.equal(originals.length,22);
      const submit=async(label,dialog)=>{assert.equal(dlg(dialog).length,1,label);await act(async()=>dlg(dialog)[0].findAllByType('button').find(e=>e.children.join('')===label).props.onClick());};
      const baseline=Object.fromEntries(['inbounds','outbounds','core','raw_patch'].map(g=>[g,area(g).props.value]));
      const startCalls=calls.length;
      await others[4][0]();await openCopy();await click('取消复制入站');assert.equal(dlg(others[4][2]).length,1);await click('取消编辑 REALITY');
      assert.equal(area('inbounds').props.value,baseline.inbounds);
      for(const [openOther,label,dialog] of originals) {
        await openCopy();await openOther();await submit(label,dialog);assert.equal(copyDialog().length,0,label);
        await openOther();await openCopy();const before=parse(area('inbounds').props.value);await click('复制入站到本地草稿');
        assert.equal(dlg(dialog).length,0,dialog);assert.deepEqual(parse(area('inbounds').props.value).slice(0,-1),before);
        await edit('inbounds',baseline.inbounds);await edit('outbounds',baseline.outbounds);
      }
      assert.equal(calls.length,startCalls,'Copy and every original local Submit are HTTP-free');
      for(const [kind,label,requests] of [['pair','生成 REALITY 密钥对',pairRequests],['short','生成并添加一个服务端短 ID',shortIDRequests]]) {
        await others[4][0]();if(kind==='pair')deferPair=true;else deferShortID=true;
        await act(async()=>{button(label).props.onClick();});const request=requests.at(-1);
        await openCopy();await click('复制入站到本地草稿');const local=area('inbounds').props.value;
        assert.equal(request.signal.aborted,true);await act(async()=>request.resolve());assert.equal(area('inbounds').props.value,local);assert.equal(dlg('编辑入站 REALITY 设置').length,0);
        assert.doesNotMatch(area('inbounds').props.value,/late-private|fedcba9876543210/);if(kind==='pair')deferPair=false;else deferShortID=false;
      }
      // Independent edits use the existing form in each direction.
      const source=parse(baseline.inbounds)[0];const copied=parse(area('inbounds').props.value).at(-1);
      await existing('已有本地入站','编辑入站基础设置',copied.id)();await basicChange('入站标签','copy-edited');await click('提交到本地草稿');
      assert.deepEqual(parse(area('inbounds').props.value)[0],source);
      await existing('已有本地入站','编辑入站基础设置',source.id)();await basicChange('入站标签','source-edited');await click('提交到本地草稿');
      assert.equal(parse(area('inbounds').props.value).at(-1).tag,'copy-edited');
      for(const g of ['outbounds','core','raw_patch'])assert.equal(area(g).props.value,baseline[g]);
      const local=area('inbounds').props.value;failSave=true;await openCopy();await click('保存草稿');assert.equal(copyDialog().length,0);assert.equal(area('inbounds').props.value,local);assert.equal(stored.document.inbounds[0].tag,source.tag);failSave=false;
      await click('保存草稿');assert.deepEqual(stored.document.inbounds,parse(local));
      for(const g of ['inbounds','outbounds']){await openCopy();await edit(g,area(g).props.value);assert.equal(copyDialog().length,0);}
      await openCopy();for(const g of ['core','raw_patch'])await edit(g,area(g).props.value);assert.equal(copyDialog().length,1);await click('取消复制入站');
      for(const label of ['保存草稿','重新读取已保存草稿','校验已保存草稿','编译已保存草稿']){await openCopy();await click(label);assert.equal(copyDialog().length,0);}
      deferCompile=true;await openCopy();await act(async()=>{button('编译已保存草稿').props.onClick();});assert.equal(copyDialog().length,0);assert.equal(button('复制入站').props.disabled,true);await act(async()=>finishCompile());deferCompile=false;
      await click('读取修订历史');await basicChange('历史修订','original-history');await click('恢复所选配置文档');await openCopy();await click('确认恢复');assert.equal(copyDialog().length,0);
      await openCopy();nodes.push({...nodes[0],id:'second-node'});await act(async()=>navigate('/nodes/second-node/xray'));assert.equal(copyDialog().length,0);
      await act(async()=>navigate(`/nodes/${encodeURIComponent(nodeId)}/xray`));await openCopy();await act(async()=>swapClient(Object.create(restApiClient)));assert.equal(copyDialog().length,0);
      assert.equal(stringify(runtime),runtimeBefore);
      console.log('复制入站 Page: PASS (HTTP simulated, 22 reciprocal entries/no-ops, two guards, independent editing, Save retention, text/core/raw/pending/restore/Node/API)');
    } else if (process.env.XUI_OUTBOUND_COPY_ONLY === '1' || process.env.XUI_VLESS_COPY_ONLY === '1') {
      const copyDialog=()=>dlg('复制出站');
      const sourceID=process.env.XUI_VLESS_COPY_ONLY === '1'?'ou':'ob-a';
      const openCopy=async()=>{await click('复制出站');await select('本地复制来源出站',sourceID,'outbounds');await basicChange('出站副本标签','copy-local');};
      const originals=[[()=>openBasic(0),'提交到本地草稿','编辑入站基础设置'],...others];
      if(process.env.XUI_VLESS_COPY_ONLY === '1') originals.push(
        [existing('已有本地VLESS 上游 出站','编辑出站 VLESS 上游 设置','ou','outbounds'),'提交 VLESS 上游 到本地草稿','编辑出站 VLESS 上游 设置'],
        [existing('已有本地VLESS TLS 出站','编辑出站 VLESS TLS 设置','ou','outbounds'),'提交 VLESS TLS 到本地草稿','编辑出站 VLESS TLS 设置'],
        [existing('已有本地VLESS WebSocket 或 gRPC 出站','编辑出站 VLESS 传输 设置','ou','outbounds'),'提交 VLESS 传输 到本地草稿','编辑出站 VLESS 传输 设置'],
        [existing('已有本地VLESS XHTTP 出站','编辑出站 VLESS XHTTP 设置','or','outbounds'),'提交 VLESS XHTTP 到本地草稿','编辑出站 VLESS XHTTP 设置'],
        [existing('已有本地VLESS REALITY 出站','编辑出站 VLESS REALITY 设置','or','outbounds'),'提交 VLESS REALITY 到本地草稿','编辑出站 VLESS REALITY 设置'],
        [existing('已有本地VLESS RAW 出站','编辑出站 VLESS RAW 设置','oraw','outbounds'),'提交 VLESS RAW 到本地草稿','编辑出站 VLESS RAW 设置'],
        [existing('已有本地FinalMask 出站','编辑出站 FinalMask 设置','ou','outbounds'),'提交 VLESS FinalMask 到本地草稿','编辑出站 VLESS FinalMask fields']);
      const submit=async(label,dialog)=>{assert.equal(dlg(dialog).length,1,label);await act(async()=>dlg(dialog)[0].findAllByType('button').find(e=>e.children.join('')===label).props.onClick());};
      const baseline=Object.fromEntries(['inbounds','outbounds','core','raw_patch'].map(g=>[g,area(g).props.value]));
      const startCalls=calls.length;
      await others[4][0]();await openCopy();await click('取消复制出站');assert.equal(dlg(others[4][2]).length,1);await click('取消编辑 REALITY');
      assert.equal(area('outbounds').props.value,baseline.outbounds);
      for(const [openOther,label,dialog] of originals) {
        await openCopy();await openOther();await submit(label,dialog);assert.equal(copyDialog().length,0,label);
        await openOther();await openCopy();const before=parse(area('outbounds').props.value);await click('复制出站到本地草稿');
        assert.equal(dlg(dialog).length,0,dialog);assert.deepEqual(parse(area('outbounds').props.value).slice(0,-1),before);
        await edit('inbounds',baseline.inbounds);await edit('outbounds',baseline.outbounds);
      }
      assert.equal(calls.length,startCalls,'Copy and every original local Submit are HTTP-free');
      for(const [kind,label,requests] of [['pair','生成 REALITY 密钥对',pairRequests],['short','生成并添加一个服务端短 ID',shortIDRequests]]) {
        await others[4][0]();if(kind==='pair')deferPair=true;else deferShortID=true;
        await act(async()=>{button(label).props.onClick();});const request=requests.at(-1);
        await openCopy();await click('复制出站到本地草稿');const local=area('outbounds').props.value;
        assert.equal(request.signal.aborted,true);await act(async()=>request.resolve());assert.equal(area('outbounds').props.value,local);assert.equal(dlg('编辑入站 REALITY 设置').length,0);
        assert.doesNotMatch(area('inbounds').props.value,/late-private|fedcba9876543210/);if(kind==='pair')deferPair=false;else deferShortID=false;
      }
      // Independent edits use the existing form in each direction.
      const sourceIndex=parse(baseline.outbounds).findIndex(row=>row.id===sourceID);const source=parse(baseline.outbounds)[sourceIndex];const copied=parse(area('outbounds').props.value).at(-1);
      await existing('已有本地基础 出站','编辑出站基础设置',copied.id,'outbounds')();await basicChange('tag 操作','set');await basicChange('tag 值','copy-edited');await click('提交 出站基础设置 到本地草稿');
      assert.deepEqual(parse(area('outbounds').props.value)[sourceIndex],source);
      await existing('已有本地基础 出站','编辑出站基础设置',source.id,'outbounds')();await basicChange('tag 操作','set');await basicChange('tag 值','source-edited');await click('提交 出站基础设置 到本地草稿');
      assert.equal(parse(area('outbounds').props.value).at(-1).tag,'copy-edited');
      for(const g of ['inbounds','core','raw_patch'])assert.equal(area(g).props.value,baseline[g]);
      const local=area('outbounds').props.value;failSave=true;await openCopy();await click('保存草稿');assert.equal(copyDialog().length,0);assert.equal(area('outbounds').props.value,local);assert.equal(stored.document.outbounds[sourceIndex].tag,source.tag);failSave=false;
      await click('保存草稿');assert.deepEqual(stored.document.outbounds,parse(local));
      for(const g of ['inbounds','outbounds']){await openCopy();await edit(g,area(g).props.value);assert.equal(copyDialog().length,0);}
      await openCopy();for(const g of ['core','raw_patch'])await edit(g,area(g).props.value);assert.equal(copyDialog().length,1);await click('取消复制出站');
      for(const label of ['保存草稿','重新读取已保存草稿','校验已保存草稿','编译已保存草稿']){await openCopy();await click(label);assert.equal(copyDialog().length,0);}
      deferCompile=true;await openCopy();await act(async()=>{button('编译已保存草稿').props.onClick();});assert.equal(copyDialog().length,0);assert.equal(button('复制出站').props.disabled,true);await act(async()=>finishCompile());deferCompile=false;
      await click('读取修订历史');await basicChange('历史修订','original-history');await click('恢复所选配置文档');await openCopy();await click('确认恢复');assert.equal(copyDialog().length,0);
      await openCopy();nodes.push({...nodes[0],id:'second-node'});await act(async()=>navigate('/nodes/second-node/xray'));assert.equal(copyDialog().length,0);
      await act(async()=>navigate(`/nodes/${encodeURIComponent(nodeId)}/xray`));await openCopy();await act(async()=>swapClient(Object.create(restApiClient)));assert.equal(copyDialog().length,0);
      assert.equal(stringify(runtime),runtimeBefore);
      console.log('复制出站 Page: PASS (HTTP simulated, '+originals.length+' reciprocal entries/no-ops, two guards, independent editing, Save retention, text/core/raw/pending/restore/Node/API)');
    } else {
    for(const [openOther,submit,label] of others) {
      const original=area('inbounds').props.value;
      await openCombination();await setTransport('grpc');await openOther();await click(submit);
      assert.equal(basicDialog().length,0,label);
      if(!submit.startsWith('添加'))assert.equal(area('inbounds').props.value,original);
      await openOther();await openCombination();await click('提交到本地草稿');assert.equal(dlg(label).length,0,label);
      await click('重新读取已保存草稿');
    }
    const realityOpen=others[4][0];
    for(const [kind,label,requests] of [['pair','生成 REALITY 密钥对',pairRequests],['short','生成并添加一个服务端短 ID',shortIDRequests]]) {
      await realityOpen();if(kind==='pair')deferPair=true;else deferShortID=true;
      await act(async()=>{button(label).props.onClick();});const request=requests.at(-1);
      await openCombination();await setTransport('grpc');await click('提交到本地草稿');
      const local=area('inbounds').props.value;assert.equal(request.signal.aborted,true);
      await act(async()=>request.resolve());assert.equal(area('inbounds').props.value,local);assert.equal(dlg('编辑入站 REALITY 设置').length,0);
      if(kind==='pair')deferPair=false;else deferShortID=false;await click('重新读取已保存草稿');
    }
    // One original Submit carries both axes, common fields and protocol fields.
    const original=stored.document.inbounds[0],untouched=Object.fromEntries(['outbounds','core','raw_patch'].map(g=>[g,area(g).props.value]));
    await openCombination();await setTransport('grpc');await basicChange('入站安全','tls');await basicChange('入站标签','edited');
    await basicChange('flow 操作','set');await basicChange('flow 值','explicit-flow');const n=calls.length;
    await click('提交到本地草稿');assert.equal(calls.length,n);
    const row=parse(area('inbounds').props.value)[0];
    assert.deepEqual(row,{...original,tag:'edited',protocol_config:{...original.protocol_config,flow:'explicit-flow'},transport:{Kind:'grpc',GRPC:{}},security:{Kind:'tls',TLS:{}}});
    for(const [g,value] of Object.entries(untouched))assert.equal(area(g).props.value,value);
    const local=area('inbounds').props.value;failSave=true;await click('保存草稿');assert.equal(area('inbounds').props.value,local);assert.deepEqual(stored.document.inbounds[0],original);failSave=false;
    await click('保存草稿');assert.deepEqual(stored.document.inbounds[0],row);
    for(const g of ['inbounds','outbounds']){await openCombination();await setTransport('raw');await edit(g,area(g).props.value);assert.equal(basicDialog().length,0);}
    await openCombination();await setTransport('raw');for(const g of ['core','raw_patch'])await edit(g,area(g).props.value);assert.equal(basicDialog().length,1);await click('取消基础设置修改');
    for(const label of ['保存草稿','重新读取已保存草稿','校验已保存草稿','编译已保存草稿']){await openCombination();await setTransport('raw');await click(label);assert.equal(basicDialog().length,0);}
    await click('读取修订历史');await basicChange('历史修订','original-history');await click('恢复所选配置文档');
    await openCombination();await setTransport('raw');await click('确认恢复');assert.equal(basicDialog().length,0);
    await openCombination();await setTransport('raw');await basicChange('已有本地入站','1');assert.equal(basicDialog().length,0);
    await openCombination();await setTransport('raw');nodes.push({...nodes[0],id:'second-node'});await act(async()=>navigate('/nodes/second-node/xray'));assert.equal(basicDialog().length,0);
    await act(async()=>navigate(`/nodes/${encodeURIComponent(nodeId)}/xray`));await openCombination();await setTransport('raw');await act(async()=>swapClient(Object.create(restApiClient)));assert.equal(basicDialog().length,0);
    assert.equal(stringify(runtime),runtimeBefore);
    console.log('VLESS combination original Basic: PASS (HTTP simulated common submit, 19 reciprocal entry lifetimes, two generators, Save failure and target/text/Node/API/pending/restore)');
    }
  } else {
  const localInbounds = parse(area('inbounds').props.value);
  localInbounds[0].protocol_config.local = parse('9007199254740993124');
  localInbounds[0].protocol_config.decimal = parse('2.370');
  localInbounds.push({ id: 'hy2-existing', tag: 'hy2-old', protocol: 'hysteria2', port: 8443,
    listen: null, default_outbound_id: null, protocol_config: { version: 2, keep: null },
    transport: parse('{"Kind":"hysteria","Hysteria":{"Version":2,"UDPIdleTimeout":0,"Masquerade":null}}') });
  localInbounds.push(parse(`{"id":"xhttp-local","tag":"xhttp-current","protocol":"vless","port":7443,
    "transport":{"Kind":"xhttp","XHTTP":{"Mode":"packet-up","Host":"old.host","Path":"/old",
      "XPaddingKey":"kept-obfs","XPaddingObfsMode":false,"SessionIDLength":"+008-+004","ScMaxBufferedPosts":9223372036854775807,
      "NoSSEHeader":false,"ServerMaxHeaderBytes":0,"unknown":{"big":9007199254740993127}}},
    "xmux":{"maxConcurrency":"16-32","maxConnections":"3","hKeepAlivePeriod":-9223372036854775808},
    "protocol_config":{"decryption":"none"},"security":{"Kind":"none","TLS":null},"sockopt":{"mark":0}}`));
  localInbounds.push(parse(`{"id":"grpc-local","tag":"grpc-current","protocol":"vless","port":7444,
    "transport":{"Kind":"grpc","GRPC":{"ServiceName":"old-service","Authority":null,"MultiMode":false,
      "IdleTimeout":0,"HealthCheckTimeout":-2,"PermitWithoutStream":false,"InitialWindowsSize":0,"UserAgent":""}},
    "protocol_config":{"decryption":"none","exponent":1.20e+30},"security":{"Kind":"none","TLS":null}}`));
  const localOutbounds = parse(area('outbounds').props.value);
  localOutbounds.push({ id: ' local/block ? ', tag: 'block-local', protocol: 'blackhole' });
  await edit('inbounds', stringify(localInbounds, null, 2));
  await edit('outbounds', stringify(localOutbounds, null, 2));
  const beforeForm = Object.fromEntries(['inbounds', 'outbounds', 'core', 'raw_patch'].map((group) => [group, area(group).props.value]));
  const noRequests = calls.length;
  await openBasic(0);
  await basicChange('入站标签', 'cancel-this');
  await click('取消基础设置修改');
  assert.equal(area('inbounds').props.value, beforeForm.inbounds);
  await openBasic(0);
  await basicChange('入站标签', ' input-new ');
  await basicChange('入站监听地址', '127.0.0.2');
  await basicChange('入站端口', '1443');
  await basicChange('入站默认出站', '1');
  await basicChange('decryption 操作', 'set');
  await basicChange('decryption 值', ' synthetic-decryption ');
  await basicChange('flow 操作', 'set');
  await basicChange('flow 值', 'xtls-rprx-vision');
  await edit('core', '{'); // Other groups remain independent, even invalid.
  assert.equal(basicDialog().length, 1);
  await click('提交到本地草稿');
  assert.equal(calls.length, noRequests);
  assert.equal(button('保存草稿').props.disabled, true);
  assert.equal(area('core').props.value, '{');
  assert.equal(area('outbounds').props.value, beforeForm.outbounds);
  assert.equal(area('raw_patch').props.value, beforeForm.raw_patch);
  const expectedLocal = parse(beforeForm.inbounds);
  Object.assign(expectedLocal[0], { tag: ' input-new ', listen: '127.0.0.2', port: 1443, default_outbound_id: ' local/block ? ' });
  Object.assign(expectedLocal[0].protocol_config, { decryption: ' synthetic-decryption ', flow: 'xtls-rprx-vision' });
  assert.equal(stringify(parse(area('inbounds').props.value)), stringify(expectedLocal));
  await edit('core', beforeForm.core);
  failSave = true;
  const committedLocal = area('inbounds').props.value;
  await click('保存草稿');
  assert.equal(area('inbounds').props.value, committedLocal);
  assert.equal(area('outbounds').props.value, beforeForm.outbounds);
  assert.equal(stored.document.inbounds[0].tag, 'input');
  assert.match(markup(), /本地修改尚未保存/);
  failSave = false;
  await openBasic(0);
  await basicChange('入站标签', 'stale-on-save');
  await click('保存草稿'); // Save starts by invalidating the open form.
  assert.equal(basicDialog().length, 0);
  assert.deepEqual(Object.keys(parse(calls.at(-1)[1].body)), ['inbounds', 'outbounds']);
  assert.equal(stringify(stored.document.inbounds), stringify(expectedLocal));
  assert.equal(stored.document.inbounds[0].default_outbound_id, ' local/block ? ');
  assert.equal(stringify(stored.document.inbounds[0].protocol_config), stringify(expectedLocal[0].protocol_config));
  const afterVlessVersion = Number(stored.draft_version);
  await openBasic(1);
  await basicChange('入站标签', 'hy2-new');
  await basicChange('入站端口', '9443');
  await click('提交到本地草稿');
  await click('保存草稿');
  assert.deepEqual(Object.keys(parse(calls.at(-1)[1].body)), ['inbounds']);
  assert.equal(Number(stored.draft_version), afterVlessVersion + 1);
  assert.equal(stored.document.inbounds[1].listen, null);
  assert.equal(stored.document.inbounds[1].default_outbound_id, null);
  assert.equal(stored.document.inbounds[1].tag, 'hy2-new');
  assert.equal(stringify(stored.document.inbounds[0]), stringify(expectedLocal[0]));
  await click('重新读取已保存草稿');
  assert.match(area('inbounds').props.value, /hy2-new|input-new|9007199254740993124|2\.370/);
  assert.equal(stringify(runtime), runtimeBefore);
  await click('读取修订历史');
  await act(async () => { renderer.root.findAllByType('select').find((entry) => entry.props['aria-label'] === '历史修订').props.onChange({ target: { value: 'original-history' } }); });
  await click('恢复所选配置文档');
  await openBasic(0);
  await basicChange('入站标签', 'stale-before-restore');
  failRestore = true;
  const beforeRestore = area('inbounds').props.value;
  await click('确认恢复');
  assert.equal(basicDialog().length, 0);
  assert.equal(area('inbounds').props.value, beforeRestore);
  failRestore = false;
  await click('确认恢复');
  assert.equal(area('inbounds').props.value, beforeRestore);
  const openXHTTP = async () => { await basicChange('已有本地XHTTP 入站', '2'); await click('编辑入站 XHTTP 设置'); };
  const changeInDialog = async (dialog, label, value) => {
    await act(async () => { renderer.root.find((entry) => entry.props.role === 'dialog' && entry.props['aria-label'] === dialog)
      .find((entry) => ['input', 'select', 'textarea'].includes(entry.type) && entry.props['aria-label'] === label).props.onChange({ target: { value } }); });
  };
  const xhttpSet = async (name, value, type) => {
    await changeInDialog('编辑入站 XHTTP 设置', `${name} 操作`, 'set');
    if (type) await changeInDialog('编辑入站 XHTTP 设置', `${name} 类型`, type);
    await changeInDialog('编辑入站 XHTTP 设置', `${name} 值`, value);
  };
  const xhttpDialog = () => renderer.root.findAll((entry) => entry.props.role === 'dialog' && entry.props['aria-label'] === '编辑入站 XHTTP 设置');
  const xhttpBefore = Object.fromEntries(['inbounds', 'outbounds', 'core', 'raw_patch'].map((group) => [group, area(group).props.value]));
  const xhttpCalls = calls.length;
  await openXHTTP(); await xhttpSet('Host', 'cancelled'); await click('取消编辑 XHTTP');
  assert.equal(area('inbounds').props.value, xhttpBefore.inbounds);
  await openXHTTP(); await click('提交 XHTTP 到本地草稿');
  assert.equal(area('inbounds').props.value, xhttpBefore.inbounds);
  await openXHTTP(); await xhttpSet('Host', 'new.host'); await xhttpSet('Path', '/form/new');
  await xhttpSet('XPaddingBytes', '160-128', 'text'); await xhttpSet('XPaddingObfsMode', 'true');
  await xhttpSet('XPaddingKey', 'new-padding'); await xhttpSet('SessionIDPlacement', 'header');
  await xhttpSet('SessionIDKey', 'X-Form-Session'); await xhttpSet('hMaxRequestTimes', '900-600');
  await xhttpSet('hKeepAlivePeriod', '9223372036854775807');
  await edit('core', '{'); // unrelated invalid text survives a form submission
  assert.equal(xhttpDialog().length, 1);
  await click('提交 XHTTP 到本地草稿');
  assert.equal(calls.length, xhttpCalls); // no implicit request from form
  assert.equal(button('保存草稿').props.disabled, true);
  assert.equal(area('core').props.value, '{');
  for (const group of ['outbounds', 'raw_patch']) assert.equal(area(group).props.value, xhttpBefore[group]);
  const expectedXHTTP = parse(xhttpBefore.inbounds);
  Object.assign(expectedXHTTP[2].transport.XHTTP, { Host: 'new.host', Path: '/form/new', XPaddingBytes: '160-128',
    XPaddingObfsMode: true, XPaddingKey: 'new-padding', SessionIDPlacement: 'header', SessionIDKey: 'X-Form-Session' });
  Object.assign(expectedXHTTP[2].xmux, { hMaxRequestTimes: '900-600', hKeepAlivePeriod: parse('9223372036854775807') });
  assert.deepEqual(parse(area('inbounds').props.value), expectedXHTTP);
  await edit('core', xhttpBefore.core);
  failXHTTPTransport = true;
  const submittedXHTTP = area('inbounds').props.value, beforeFailedSave = stringify(stored);
  await click('保存草稿'); // real restApiClient's fetch rejection path, transport simulated
  assert.match(markup(), /Draft request is unreachable|本地修改尚未保存/);
  assert.equal(area('inbounds').props.value, submittedXHTTP);
  assert.equal(stringify(stored), beforeFailedSave);
  assert.deepEqual(Object.keys(parse(calls.at(-1)[1].body)), ['inbounds']);
  failXHTTPTransport = false;
  await openXHTTP(); await xhttpSet('Host', 'stale-on-save');
  await click('保存草稿');
  assert.equal(xhttpDialog().length, 0);
  assert.deepEqual(stored.document.inbounds, expectedXHTTP);
  assert.equal(stored.document.inbounds[2].xmux.maxConcurrency, '16-32');
  assert.equal(stored.document.inbounds[2].xmux.maxConnections, '3'); // no auto healing of original conflict
  assert.match(area('inbounds').props.value, /9223372036854775807|9007199254740993127|\+008-\+004/);
  await click('重新读取已保存草稿');
  assert.deepEqual(parse(area('inbounds').props.value), expectedXHTTP);
  await click('校验已保存草稿'); await click('编译已保存草稿');
  await click('与最近确认应用的版本比较');
  await openXHTTP(); await xhttpSet('模式', 'stream-one'); await xhttpSet('XPaddingObfsMode', 'false');
  await click('提交 XHTTP 到本地草稿');
  assert.doesNotMatch(markup(), /Final JSON preview|Model validation failed|No centrally confirmed applied revision/);
  assert.equal(parse(area('inbounds').props.value)[2].transport.XHTTP.SessionIDKey, 'X-Form-Session');
  await openXHTTP(); await xhttpSet('Host', 'stale-before-basic');
  await openBasic(0); await basicChange('入站标签', 'basic-after-xhttp'); await click('提交到本地草稿');
  assert.equal(xhttpDialog().length, 0);
  await openXHTTP(); await xhttpSet('Host', 'stale-before-history');
  await click('恢复所选配置文档'); await click('确认恢复');
  assert.equal(xhttpDialog().length, 0);
  assert.deepEqual(parse(area('inbounds').props.value), expectedXHTTP);
  await openXHTTP(); await xhttpSet('Host', 'stale-before-reload'); await click('重新读取已保存草稿');
  assert.equal(xhttpDialog().length, 0);
  assert.equal(stringify(runtime), runtimeBefore);
  const openTransport = async (index = 0) => {
    await basicChange('已有本地WebSocket 或 gRPC 入站', String(index));
    await click('编辑入站 传输 设置');
  };
  const transportDialog = () => renderer.root.findAll((entry) => entry.props.role === 'dialog' && entry.props['aria-label'] === '编辑入站 传输 设置');
  const transportSet = async (name, value) => { await changeInDialog('编辑入站 传输 设置', `${name} 操作`, 'set'); await changeInDialog('编辑入站 传输 设置', `${name} 值`, value); };
  const transportBefore = Object.fromEntries(['inbounds', 'outbounds', 'core', 'raw_patch'].map((group) => [group, area(group).props.value]));
  const beforeTransportRequests = calls.length;
  await openTransport(); await transportSet('Host', 'cancelled'); await click('取消编辑 传输');
  await openTransport(); await click('提交 传输 到本地草稿');
  assert.equal(area('inbounds').props.value, transportBefore.inbounds);
  await openTransport(); await transportSet('Host', ' ws.new '); await transportSet('Path', '/ws/new');
  await transportSet('AcceptProxyProtocol', 'true'); await transportSet('HeartbeatPeriod', '4294967295');
  await basicChange('请求头操作', 'set'); await basicChange('请求头名称 1', 'Host'); await basicChange('请求头值 1', ' legacy-host ');
  await click('编译已保存草稿'); // Pending invalidates the unsubmitted form; no automatic Save.
  assert.equal(transportDialog().length, 0);
  assert.equal(stored.document.inbounds[0].transport.WS.Host, 'keep.test');
  await openTransport(); await transportSet('Host', ' ws.new '); await transportSet('Path', '/ws/new');
  await transportSet('AcceptProxyProtocol', 'true'); await transportSet('HeartbeatPeriod', '4294967295');
  await basicChange('请求头操作', 'set'); await basicChange('请求头名称 1', 'Host'); await basicChange('请求头值 1', ' legacy-host ');
  await edit('core', '{');
  assert.equal(transportDialog().length, 1);
  await click('提交 传输 到本地草稿');
  assert.equal(area('core').props.value, '{');
  assert.equal(button('保存草稿').props.disabled, true);
  assert.doesNotMatch(markup(), /最终 JSON 预览/);
  await edit('core', transportBefore.core);
  await openTransport(3);
  for (const [name, value] of Object.entries({ ServiceName: '/new/service/Tun|Multi', Authority: '', MultiMode: 'true',
    IdleTimeout: '-2147483648', HealthCheckTimeout: '2147483647', PermitWithoutStream: 'false', InitialWindowsSize: '-9', UserAgent: ' user-agent ' })) await transportSet(name, value);
  await click('提交 传输 到本地草稿');
  const expectedTransports = parse(transportBefore.inbounds);
  Object.assign(expectedTransports[0].transport.WS, { Host: ' ws.new ', Path: '/ws/new', Headers: { Host: ' legacy-host ' },
    AcceptProxyProtocol: true, HeartbeatPeriod: parse('4294967295') });
  Object.assign(expectedTransports[3].transport.GRPC, { ServiceName: '/new/service/Tun|Multi', Authority: '', MultiMode: true,
    IdleTimeout: parse('-2147483648'), HealthCheckTimeout: parse('2147483647'), PermitWithoutStream: false,
    InitialWindowsSize: parse('-9'), UserAgent: ' user-agent ' });
  assert.deepEqual(parse(area('inbounds').props.value), expectedTransports);
  assert.equal(calls.length, beforeTransportRequests + 1); // Only the explicit Compile above.
  for (const group of ['outbounds', 'core', 'raw_patch']) assert.equal(area(group).props.value, transportBefore[group]);
  const submittedTransport = area('inbounds').props.value, savedBeforeTransport = stringify(stored);
  failSave = true;
  await click('保存草稿');
  assert.equal(area('inbounds').props.value, submittedTransport);
  assert.equal(stringify(stored), savedBeforeTransport);
  assert.match(markup(), /本地修改尚未保存|INTERNAL_ERROR/);
  failSave = false;
  await openTransport(); await transportSet('Host', 'stale-on-save'); await click('保存草稿');
  assert.equal(transportDialog().length, 0);
  assert.deepEqual(Object.keys(parse(calls.at(-1)[1].body)), ['inbounds']);
  assert.deepEqual(stored.document.inbounds, expectedTransports);
  assert.match(calls.at(-1)[1].body, /1\.20e\+30|2\.370|9007199254740993124|-2147483648|4294967295/);
  await click('重新读取已保存草稿'); assert.deepEqual(parse(area('inbounds').props.value), expectedTransports);
  await click('与最近确认应用的版本比较');
  await openTransport(); await transportSet('Path', '/unsaved'); await click('提交 传输 到本地草稿');
  assert.doesNotMatch(markup(), /No centrally confirmed applied revision/);
  await openTransport(); await transportSet('Host', 'stale-basic'); await openBasic(0);
  await basicChange('入站标签', 'transport-basic'); await click('提交到本地草稿'); assert.equal(transportDialog().length, 0);
  await openTransport(); await transportSet('Host', 'stale-xhttp'); await openXHTTP(); await xhttpSet('Path', '/temporary');
  await click('提交 XHTTP 到本地草稿'); assert.equal(transportDialog().length, 0);
  await openTransport(); await transportSet('Host', 'stale-text'); await edit('inbounds', area('inbounds').props.value + ' ');
  assert.equal(transportDialog().length, 0);
  await openTransport(); await transportSet('Host', 'stale-restore'); await click('恢复所选配置文档'); await click('确认恢复');
  assert.equal(transportDialog().length, 0); assert.deepEqual(parse(area('inbounds').props.value), expectedTransports);
  await openTransport(); await transportSet('Host', 'stale-reload'); await click('重新读取已保存草稿'); assert.equal(transportDialog().length, 0);
  assert.equal(stringify(runtime), runtimeBefore);
  console.log('WS/gRPC form -> same local text -> original REST Save consumer: PASS (HTTP simulated, SQL/Core production acceptance remains PM-owned)');
  const hysteriaDialog = () => renderer.root.findAll((entry) => entry.props.role === 'dialog' && entry.props['aria-label'] === '编辑入站 Hysteria 设置');
  const openHysteria = async () => { await basicChange('已有本地Hysteria 入站', '1'); await click('编辑入站 Hysteria 设置'); };
  const hysteriaChange = async (label, value) => { await changeInDialog('编辑入站 Hysteria 设置', label, value); };
  const hysteriaSet = async (name, value) => {
    if (name !== 'UDPIdleTimeout') await hysteriaChange('伪装操作', 'use');
    await hysteriaChange(`${name} 操作`, 'set'); await hysteriaChange(`${name} 值`, value);
  };
  const hysteriaBefore = Object.fromEntries(['inbounds', 'outbounds', 'core', 'raw_patch'].map((group) => [group, area(group).props.value]));
  const beforeHysteriaRequests = calls.length;
  await openHysteria(); await click('提交 Hysteria 到本地草稿');
  assert.equal(area('inbounds').props.value, hysteriaBefore.inbounds);
  await openHysteria(); await hysteriaSet('UDPIdleTimeout', '31'); await click('取消编辑 Hysteria');
  assert.equal(area('inbounds').props.value, hysteriaBefore.inbounds);
  await click('编译已保存草稿');
  await click('校验已保存草稿');
  await click('与最近确认应用的版本比较');
  await openHysteria(); await hysteriaChange('伪装操作', 'use');
  for (const [name, value] of Object.entries({ UDPIdleTimeout: '31', Type: 'StRiNg', Content: 'from form\nsecond line\n',
    StatusCode: '209', Dir: ' /prepared ', URL: 'https://prepared.test/', RewriteHost: 'false', Insecure: 'true' })) await hysteriaSet(name, value);
  await hysteriaChange('请求头操作', 'set'); await click('添加请求头');
  await hysteriaChange('请求头名称 1', 'X-Form'); await hysteriaChange('请求头值 1', ' body ');
  await click('提交 Hysteria 到本地草稿');
  assert.doesNotMatch(markup(), /Final JSON preview|Model validation failed|No centrally confirmed applied revision/);
  assert.equal(calls.length, beforeHysteriaRequests + 3); // Only the explicit read actions, never form HTTP.
  const expectedHysteria = parse(hysteriaBefore.inbounds);
  expectedHysteria[1].transport.Hysteria.UDPIdleTimeout = parse('31');
  expectedHysteria[1].transport.Hysteria.Masquerade = { Type: 'StRiNg', Content: 'from form\nsecond line\n', Headers: { 'X-Form': ' body ' },
    StatusCode: parse('209'), Dir: ' /prepared ', URL: 'https://prepared.test/', RewriteHost: false, Insecure: true };
  assert.deepEqual(parse(area('inbounds').props.value), expectedHysteria);
  for (const group of ['outbounds', 'core', 'raw_patch']) assert.equal(area(group).props.value, hysteriaBefore[group]);
  const hysteriaSubmitted = area('inbounds').props.value, persistedBeforeHysteria = stringify(stored);
  failSave = true; await click('保存草稿'); failSave = false;
  assert.equal(area('inbounds').props.value, hysteriaSubmitted);
  assert.equal(stringify(stored), persistedBeforeHysteria);
  assert.deepEqual(Object.keys(parse(calls.at(-1)[1].body)), ['inbounds']);
  await openHysteria(); await hysteriaSet('Content', 'stale-save'); await click('保存草稿');
  assert.equal(hysteriaDialog().length, 0);
  assert.deepEqual(stored.document.inbounds, expectedHysteria);
  assert.equal(stored.last_applied_revision, 'old-applied-id');
  await click('重新读取已保存草稿'); assert.deepEqual(parse(area('inbounds').props.value), expectedHysteria);
  await click('编译已保存草稿'); assert.equal(calls.at(-1)[1].body, '{}');
  await openHysteria(); await hysteriaSet('Content', 'stale-basic'); await openBasic(0); await click('提交到本地草稿');
  assert.equal(hysteriaDialog().length, 0); // An original form no-op also invalidates the Hysteria session.
  await openHysteria(); await openXHTTP(); await click('提交 XHTTP 到本地草稿'); assert.equal(hysteriaDialog().length, 0);
  await openHysteria(); await openTransport(); await click('提交 传输 到本地草稿'); assert.equal(hysteriaDialog().length, 0);
  await openHysteria(); await edit('inbounds', area('inbounds').props.value + ' '); assert.equal(hysteriaDialog().length, 0);
  await openHysteria(); await click('恢复所选配置文档'); await click('确认恢复'); assert.equal(hysteriaDialog().length, 0);
  await openHysteria(); await click('重新读取已保存草稿'); assert.equal(hysteriaDialog().length, 0);
  await act(async () => renderer.unmount()); await mount(`/nodes/${encodeURIComponent(nodeId)}/xray`);
  assert.deepEqual(parse(area('inbounds').props.value), expectedHysteria);
  assert.equal(stringify(runtime), runtimeBefore);
  console.log('Hysteria form -> same local text -> original REST Save consumer: PASS (HTTP simulated; real SQL/Compile/Core production acceptance remains PM-owned)');
  let savedBasicVersion = Number(stored.draft_version);
  const tlsDialog = () => renderer.root.findAll((entry) => entry.props.role === 'dialog' && entry.props['aria-label'] === '编辑入站 TLS 设置');
  const openTLS = async () => { await basicChange('已有本地TLS 入站', String(parse(area('inbounds').props.value).findIndex(row=>row.security?.Kind==='tls'))); await click('编辑入站 TLS 设置'); };
  const tlsChange = async (label, value) => { await act(async () => { tlsDialog()[0].find(entry => entry.props['aria-label'] === label).props.onChange({target:{value}}); }); };
  const tlsSet = async (name,value) => { await tlsChange(`${name} 操作`,'set'); await tlsChange(`${name} 值`,value); };
  const tlsSeed=parse(area('inbounds').props.value);tlsSeed[1].security={Kind:'tls',TLS:{},Reality:null};
  await edit('inbounds',stringify(tlsSeed,null,2));await click('保存草稿');
  const tlsBefore = Object.fromEntries(['inbounds','outbounds','core','raw_patch'].map(name=>[name,area(name).props.value]));
  calls.length=0;
  await openTLS(); await tlsSet('MinVersion','1.3'); await tlsSet('MaxVersion','1.3');
  await click('提交 TLS 到本地草稿');
  const expectedTLS=parse(tlsBefore.inbounds); Object.assign(expectedTLS[1].security.TLS,{MinVersion:'1.3',MaxVersion:'1.3'});
  assert.deepEqual(parse(area('inbounds').props.value),expectedTLS);
  for(const group of ['outbounds','core','raw_patch'])assert.equal(area(group).props.value,tlsBefore[group]);
  assert.equal(calls.length,0);
  failSave=true; const submittedTLS=area('inbounds').props.value; await click('保存草稿');
  assert.equal(area('inbounds').props.value,submittedTLS);assert.deepEqual(parse(tlsBefore.inbounds),stored.document.inbounds);
  failSave=false;await click('保存草稿'); assert.deepEqual(stored.document.inbounds,expectedTLS);
  const tlsPatch=calls.filter(([,o])=>o.method==='PATCH').at(-1);assert.deepEqual(Object.keys(parse(tlsPatch[1].body)),['inbounds']);
  await openBasic(0);await openTLS();await click('提交到本地草稿');assert.equal(tlsDialog().length,0);
  await openHysteria();await openTLS();await click('提交 Hysteria 到本地草稿');assert.equal(tlsDialog().length,0);
  await openTLS();await edit('inbounds',area('inbounds').props.value+' ');assert.equal(tlsDialog().length,0);
  await openTLS();await click('重新读取已保存草稿');assert.equal(tlsDialog().length,0);
  savedBasicVersion=Number(stored.draft_version);
  const realityDialog = () => renderer.root.findAll(entry => entry.props.role === 'dialog' && entry.props['aria-label'] === '编辑入站 REALITY 设置');
  const openReality = async () => { await basicChange('已有本地REALITY 入站',String(parse(area('inbounds').props.value).findIndex(row=>row.protocol==='vless'&&row.security?.Kind==='reality')));await click('编辑入站 REALITY 设置'); };
  const realitySet = async (name,value) => { await act(async()=>{realityDialog()[0].find(entry=>entry.props['aria-label']===`${name} 操作`).props.onChange({target:{value:'set'}});});await act(async()=>{realityDialog()[0].find(entry=>entry.props['aria-label']===`${name} 值`).props.onChange({target:{value}});}); };
  const realitySeed=parse(area('inbounds').props.value);realitySeed.push({...realitySeed[1],id:'reality-existing',tag:'reality-existing',protocol:'vless',transport:{Kind:'raw',Raw:{}},security:{Kind:'reality',Reality:{Target:'original',PrivateKey:'private',ShortIDs:['aa']},TLS:null}});
  await edit('inbounds',stringify(realitySeed,null,2));await click('保存草稿');
  const realityBefore=Object.fromEntries(['inbounds','outbounds','core','raw_patch'].map(name=>[name,area(name).props.value]));
  await click('校验已保存草稿');await click('编译已保存草稿');await click('与最近确认应用的版本比较');
  await openReality();await realitySet('Target','explicit-target');await realitySet('Fingerprint',' stored fp ');const localBeforePair=area('inbounds').props.value;await click('生成 REALITY 密钥对');assert.equal(area('inbounds').props.value,localBeforePair);assert.equal(realityDialog()[0].find(e=>e.props['aria-label']==='PrivateKey 值').props.value,'api-private');await click('生成并添加一个服务端短 ID');assert.equal(area('inbounds').props.value,localBeforePair);await click('提交 REALITY 到本地草稿');
  const expectedReality=parse(realityBefore.inbounds);Object.assign(expectedReality.at(-1).security.Reality,{Target:'explicit-target',Fingerprint:' stored fp ',PrivateKey:'api-private',PublicKey:'api-public',ShortIDs:['aa','0123456789abcdef']});
  assert.deepEqual(parse(area('inbounds').props.value),expectedReality);for(const group of ['outbounds','core','raw_patch'])assert.equal(area(group).props.value,realityBefore[group]);
  assert.equal(renderer.root.findAll(entry=>entry.props['aria-label']==='已编译草稿预览').length,0);assert.equal(renderer.root.findAll(entry=>entry.props['aria-label']==='已保存草稿校验').length,0);
  failSave=true;const realitySubmitted=area('inbounds').props.value;await click('保存草稿');assert.equal(area('inbounds').props.value,realitySubmitted);assert.deepEqual(stored.document.inbounds,parse(realityBefore.inbounds));
  failSave=false;await click('保存草稿');assert.deepEqual(stored.document.inbounds,expectedReality);assert.deepEqual(Object.keys(parse(calls.filter(([,o])=>o.method==='PATCH').at(-1)[1].body)),['inbounds']);
  for(const openOriginal of [()=>openBasic(0),openXHTTP,openTransport,openHysteria,openTLS]){
    await openOriginal();await openReality();deferPair=true;await act(async()=>{button('生成 REALITY 密钥对').props.onClick();});const oldPair=pairRequests.at(-1);const originalSubmit=renderer.root.findAllByType('button').find(entry=>['提交到本地草稿','提交 XHTTP 到本地草稿','提交 传输 到本地草稿','提交 Hysteria 到本地草稿','提交 TLS 到本地草稿'].includes(entry.children.join('')));await act(async()=>originalSubmit.props.onClick());assert.equal(oldPair.signal.aborted,true);await act(async()=>oldPair.resolve());deferPair=false;assert.equal(realityDialog().length,0);assert.doesNotMatch(area('inbounds').props.value,/late-private/);
  }
  await openReality();await edit('inbounds',area('inbounds').props.value+' ');assert.equal(realityDialog().length,0);
  await click('读取修订历史');await act(async()=>{renderer.root.find(entry=>entry.props['aria-label']==='历史修订').props.onChange({target:{value:'original-history'}});});
  await openReality();await click('恢复所选配置文档');await click('确认恢复');assert.equal(realityDialog().length,0);
  await openReality();await click('重新读取已保存草稿');assert.equal(realityDialog().length,0);
  savedBasicVersion=Number(stored.draft_version);
  console.log('REALITY form -> same local -> original REST Save and original-form invalidation: PASS (HTTP simulated)');
  console.log('TLS form -> same local text -> original REST Save: PASS (component HTTP simulated)');

  // #2174 failure/lifetime integration; real successful generation is vg-proof.
  const vgBaseline = Object.fromEntries(['inbounds','outbounds','core','raw_patch'].map(g=>[g,area(g).props.value]));
  const vgStored = stringify(stored);
  await openBasic(0); await basicChange('decryption 操作','set'); await basicChange('decryption 值','manual-encryption-kept');
  await basicChange('flow 操作','set'); await basicChange('flow 值','manual-flow-kept');
  failPair=true; await click('生成 X25519 VLESS Encryption'); failPair=false;
  assert.match(markup(),/Profile resolver failed.*INTERNAL_ERROR.*req-failure/);
  assert.equal(basicControl('decryption 值').props.value,'manual-encryption-kept');
  assert.equal(basicControl('flow 值').props.value,'manual-flow-kept');
  for(const [g,value] of Object.entries(vgBaseline))assert.equal(area(g).props.value,value);
  await click('提交到本地草稿'); const vgLocal=area('inbounds').props.value;
  const vgExpected=parse(vgBaseline.inbounds);Object.assign(vgExpected[0].protocol_config,{decryption:'manual-encryption-kept',flow:'manual-flow-kept'});
  assert.deepEqual(parse(vgLocal),vgExpected);
  failSave=true;await click('保存草稿');failSave=false;
  assert.equal(area('inbounds').props.value,vgLocal);assert.equal(stringify(stored),vgStored);
  for(const g of ['outbounds','core','raw_patch'])assert.equal(area(g).props.value,vgBaseline[g]);
  await click('重新读取已保存草稿');
  const beginVG = async () => {await openBasic(0);deferPair=true;await act(async()=>{button('生成 X25519 VLESS Encryption').props.onClick();});return pairRequests.at(-1);};
  const finishVG = async (request,success=true) => {assert.equal(request.signal.aborted,true);await act(async()=>request.resolve(success));deferPair=false;assert.equal(basicDialog().length,0);assert.doesNotMatch(markup(),/late-private|req-failure/);};
  for(const [action,success] of [['重新读取已保存草稿',true],['编译已保存草稿',false],['确认恢复',true],['noop-tls',false]]){
    const request=await beginVG();
    if(action==='noop-tls'){await openTLS();await click('提交 TLS 到本地草稿');}
    else {if(action==='确认恢复')await click('恢复所选配置文档');await click(action);}
    await finishVG(request,success);assert.equal(area('inbounds').props.value,vgBaseline.inbounds);
  }
  const pendingVG=await beginVG();deferSave=true;let vgSave;
  await act(async()=>{vgSave=button('保存草稿').props.onClick();});
  assert.equal(button('保存草稿').props.disabled,true);await finishVG(pendingVG,false);
  await act(async()=>{finishSave();await vgSave;});deferSave=false;
  const apiVG=await beginVG();await act(async()=>swapClient(Object.create(restApiClient)));await finishVG(apiVG);
  await act(async()=>swapClient(restApiClient));
  const nodeVG=await beginVG();await act(async()=>navigate('/nodes/vg-other-node/xray'));await finishVG(nodeVG,false);
  await act(async()=>navigate(`/nodes/${encodeURIComponent(nodeId)}/xray`));
  // Basic Submit and byte-exact no-op continue to invalidate both REALITY guards.
  for(const [kind,label,requests] of [['pair','生成 REALITY 密钥对',pairRequests],['short','生成并添加一个服务端短 ID',shortIDRequests]]){
    await openReality();if(kind==='pair')deferPair=true;else deferShortID=true;
    await act(async()=>{button(label).props.onClick();});const request=requests.at(-1);
    const before=area('inbounds').props.value;await openBasic(0);await click('提交到本地草稿');
    assert.equal(request.signal.aborted,true);await act(async()=>request.resolve());deferPair=false;deferShortID=false;
    assert.equal(area('inbounds').props.value,before);assert.equal(realityDialog().length,0);
  }
  await click('读取修订历史');await act(async()=>{renderer.root.find(e=>e.props['aria-label']==='历史修订').props.onChange({target:{value:'original-history'}});});
  savedBasicVersion=Number(stored.draft_version);
  console.log('VLESS generation failure/Save-local retention, pending/no-op/Node/API late-result isolation and both REALITY guards: PASS (only failure/late generation HTTP simulated)');

  const openSockopt = async () => { await basicChange('已有本地Sockopt 入站','0'); await click('编辑入站 Sockopt 设置'); };
  const sockoptDialog = () => renderer.root.findAll(e=>e.props.role==='dialog'&&e.props['aria-label']==='编辑入站 Sockopt 设置');
  const sockoptChange = async (label,value) => changeInDialog('编辑入站 Sockopt 设置',label,value);
  const sockoptSet = async (name,value) => { await sockoptChange(`${name} 操作`,'set'); await sockoptChange(`${name} 值`,value); };
  const sockoptBefore = Object.fromEntries(['inbounds','outbounds','core','raw_patch'].map(group=>[group,area(group).props.value]));
  const sockoptCalls = calls.length;
  await openSockopt();await sockoptChange('sockopt 操作','use');await sockoptSet('mark','-2147483648');await click('取消编辑 Sockopt');
  assert.equal(area('inbounds').props.value,sockoptBefore.inbounds);assert.equal(calls.length,sockoptCalls);
  for(const openOriginal of [()=>openBasic(0),openXHTTP,openTransport,openHysteria,openTLS,openReality]){
    await openOriginal();await openSockopt();
    const originalSubmit=renderer.root.findAllByType('button').find(e=>['提交到本地草稿','提交 XHTTP 到本地草稿','提交 传输 到本地草稿','提交 Hysteria 到本地草稿','提交 TLS 到本地草稿','提交 REALITY 到本地草稿'].includes(e.children.join('')));
    await act(async()=>originalSubmit.props.onClick());assert.equal(sockoptDialog().length,0);
  }
  await openSockopt();await sockoptChange('sockopt 操作','use');await sockoptSet('mark','-2147483648');
  await click('提交 Sockopt 到本地草稿');const sockoptSubmitted=area('inbounds').props.value;
  const expectedSockopt=parse(sockoptBefore.inbounds);expectedSockopt[0].sockopt.mark=parse('-2147483648');assert.deepEqual(parse(sockoptSubmitted),expectedSockopt);
  for(const group of ['outbounds','core','raw_patch'])assert.equal(area(group).props.value,sockoptBefore[group]);assert.equal(calls.length,sockoptCalls);
  failSave=true;await click('保存草稿');assert.equal(area('inbounds').props.value,sockoptSubmitted);assert.deepEqual(stored.document.inbounds,parse(sockoptBefore.inbounds));
  failSave=false;await click('保存草稿');assert.deepEqual(stored.document.inbounds,expectedSockopt);assert.deepEqual(Object.keys(parse(calls.filter(([,o])=>o.method==='PATCH').at(-1)[1].body)),['inbounds']);
  await openSockopt();await edit('inbounds',area('inbounds').props.value+' ');assert.equal(sockoptDialog().length,0);
  await openSockopt();await click('重新读取已保存草稿');assert.equal(sockoptDialog().length,0);
  await openSockopt();await click('读取修订历史');await act(async()=>renderer.root.find(e=>e.props['aria-label']==='历史修订').props.onChange({target:{value:'original-history'}}));
  await click('恢复所选配置文档');await click('确认恢复');assert.equal(sockoptDialog().length,0);
  savedBasicVersion=Number(stored.draft_version);
  console.log('Sockopt form -> original local/REST Save, failure/other-form/no-op/reload/restore: PASS (HTTP simulated)');

  const finalMaskDialog = () => renderer.root.findAll(e=>e.props.role==='dialog'&&e.props['aria-label']==='编辑入站 FinalMask 设置');
  const openFinalMask = async (index=0) => { await basicChange('已有本地FinalMask 入站',String(index));await click('编辑入站 FinalMask 设置'); };
  const finalMaskChange = (label,value) => changeInDialog('编辑入站 FinalMask 设置',label,value);
  const finalMaskSet = async (name,value) => { await finalMaskChange(`${name} 操作`,'set');await finalMaskChange(`${name} 值`,value); };
  const fmBefore=Object.fromEntries(['inbounds','outbounds','core','raw_patch'].map(group=>[group,area(group).props.value]));
  const fmCalls=calls.length;
  await openFinalMask();await finalMaskChange('final_mask 操作','use');await finalMaskChange('quicParams 操作','use');await finalMaskSet('initStreamReceiveWindow','9007199254740993123');await click('取消编辑 FinalMask');
  assert.equal(area('inbounds').props.value,fmBefore.inbounds);assert.equal(calls.length,fmCalls);
  for(const [openOriginal,label] of [[()=>openBasic(0),'提交到本地草稿'],[openXHTTP,'提交 XHTTP 到本地草稿'],[openTransport,'提交 传输 到本地草稿'],[openHysteria,'提交 Hysteria 到本地草稿'],[openTLS,'提交 TLS 到本地草稿'],[openReality,'提交 REALITY 到本地草稿'],[openSockopt,'提交 Sockopt 到本地草稿']]){
    await openOriginal();await openFinalMask();await click(label);assert.equal(finalMaskDialog().length,0);assert.equal(area('inbounds').props.value,fmBefore.inbounds);
  }
  for(const [openOriginal,dialogLabel] of [[()=>openBasic(0),'编辑入站基础设置'],[openXHTTP,'编辑入站 XHTTP 设置'],[openTransport,'编辑入站 传输 设置'],[openHysteria,'编辑入站 Hysteria 设置'],[openTLS,'编辑入站 TLS 设置'],[openReality,'编辑入站 REALITY 设置'],[openSockopt,'编辑入站 Sockopt 设置']]){
    await openOriginal();await openFinalMask();await click('提交 FinalMask 到本地草稿');assert.equal(renderer.root.findAll(e=>e.props.role==='dialog'&&e.props['aria-label']===dialogLabel).length,0,`${dialogLabel} remains open after FinalMask no-op`);
  }
  await click('校验已保存草稿');await click('编译已保存草稿');await click('与最近确认应用的版本比较');
  await openReality();await openFinalMask();await click('提交 FinalMask 到本地草稿');assert.equal(realityDialog().length,0);
  assert.doesNotMatch(markup(),/Final JSON preview|Model validation failed|No centrally confirmed applied revision/);
  await openFinalMask();await finalMaskChange('final_mask 操作','use');await finalMaskChange('quicParams 操作','use');await finalMaskSet('initStreamReceiveWindow','9007199254740993123');await click('提交 FinalMask 到本地草稿');
  const fmExpected=parse(fmBefore.inbounds);fmExpected[0].final_mask.quicParams={initStreamReceiveWindow:parse('9007199254740993123')};
  assert.deepEqual(parse(area('inbounds').props.value),fmExpected);for(const group of ['outbounds','core','raw_patch'])assert.equal(area(group).props.value,fmBefore[group]);
  assert.equal(calls.slice(fmCalls).some(([,o])=>o.method==='PATCH'),false);
  await click('保存草稿');assert.deepEqual(stored.document.inbounds,fmExpected);assert.deepEqual(Object.keys(parse(calls.filter(([,o])=>o.method==='PATCH').at(-1)[1].body)),['inbounds']);
  await openFinalMask();await edit('inbounds',area('inbounds').props.value+' ');assert.equal(finalMaskDialog().length,0);
  await openFinalMask();await click('重新读取已保存草稿');assert.equal(finalMaskDialog().length,0);
  await openFinalMask();await click('读取修订历史');await act(async()=>renderer.root.find(e=>e.props['aria-label']==='历史修订').props.onChange({target:{value:'original-history'}}));
  await click('恢复所选配置文档');await click('确认恢复');assert.equal(finalMaskDialog().length,0);
  await openFinalMask();await basicChange('已有本地FinalMask 入站','1');assert.equal(finalMaskDialog().length,0);
  savedBasicVersion=Number(stored.draft_version);
  console.log('FinalMask form -> original local/REST Save and preview/Diff/other-form/no-op/text/reload/restore invalidation: PASS (HTTP simulated)');
  const proxyDialog = () => renderer.root.findAll(entry => entry.props.role === 'dialog' && entry.props['aria-label'] === '编辑出站 代理 设置');
  const openProxy = async () => {
    const index = parse(area('outbounds').props.value).findIndex(row => row.protocol === 'socks');
    await basicChange('已有本地SOCKS5 或 HTTP 出站', String(index)); await click('编辑出站 代理 设置');
  };
  const proxySet = async (name, value) => {
    await changeInDialog('编辑出站 代理 设置', `${name} 操作`, 'set');
    await changeInDialog('编辑出站 代理 设置', `${name} 值`, value);
  };
  const proxies = parse(area('outbounds').props.value);
  proxies.push({ id: 'socks-existing', tag: 'socks-original', protocol: 'socks', socks: { address: 'old.example', port: 1080, user_level: 0 } });
  proxies.push({ id: 'http-existing', tag: 'http-original', protocol: 'http', http: { address: 'old-http.example', port: 8080, user_level: 0 } });
  await edit('outbounds', stringify(proxies, null, 2));
  await click('保存草稿');
  const otherTexts = Object.fromEntries(['inbounds', 'core', 'raw_patch'].map(group => [group, area(group).props.value]));
  await openProxy(); await proxySet('address', 'new.example'); await proxySet('port', '65535');
  await proxySet('username', 'upstream-user'); await proxySet('password', 'upstream-secret'); await proxySet('user_level', '4294967295');
  await click('编译已保存草稿'); assert.equal(proxyDialog().length, 0); // Original pending action discards open form edits.
  await openProxy(); await proxySet('address', 'new.example'); await proxySet('port', '65535');
  await proxySet('username', 'upstream-user'); await proxySet('password', 'upstream-secret'); await proxySet('user_level', '4294967295');
  const localBeforeProxy = calls.length;
  await click('提交 代理 到本地草稿'); assert.equal(calls.length, localBeforeProxy);
  assert.doesNotMatch(markup(), /最终 JSON 预览/);
  for (const [group, text] of Object.entries(otherTexts)) assert.equal(area(group).props.value, text);
  const submittedProxy = area('outbounds').props.value;
  failSave = true; await click('保存草稿'); assert.equal(area('outbounds').props.value, submittedProxy);
  failSave = false; await click('保存草稿'); assert.deepEqual(Object.keys(parse(calls.at(-1)[1].body)), ['outbounds']);
  assert.deepEqual(parse(area('outbounds').props.value).find(row => row.protocol === 'socks').socks,
    parse('{"address":"new.example","port":65535,"user_level":4294967295,"username":"upstream-user","password":"upstream-secret"}'));
  const originals = [
    [() => openBasic(0), '提交到本地草稿', '编辑入站基础设置'],
    [openXHTTP, '提交 XHTTP 到本地草稿', '编辑入站 XHTTP 设置'],
    [openTransport, '提交 传输 到本地草稿', '编辑入站 传输 设置'],
    [openHysteria, '提交 Hysteria 到本地草稿', '编辑入站 Hysteria 设置'],
    [openTLS, '提交 TLS 到本地草稿', '编辑入站 TLS 设置'],
    [openReality, '提交 REALITY 到本地草稿', '编辑入站 REALITY 设置'],
    [openSockopt, '提交 Sockopt 到本地草稿', '编辑入站 Sockopt 设置'],
    [openFinalMask, '提交 FinalMask 到本地草稿', '编辑入站 FinalMask 设置'],
  ];
  for (const [openOriginal, submit, dialogLabel] of originals) {
    await openProxy(); await proxySet('address', 'stale-proxy'); await openOriginal();
    await click(submit); assert.equal(proxyDialog().length, 0, `${submit} no-op must invalidate proxy`);
    await openOriginal(); await openProxy(); await click('提交 代理 到本地草稿');
    assert.equal(renderer.root.findAll(entry => entry.props.role === 'dialog' && entry.props['aria-label'] === dialogLabel).length, 0,
      `Proxy no-op must invalidate ${dialogLabel}`);
    assert.equal(area('outbounds').props.value, submittedProxy);
  }
  await openReality(); deferPair = true; await act(async () => { button('生成 REALITY 密钥对').props.onClick(); });
  const proxyPair = pairRequests.at(-1); await openProxy(); await click('提交 代理 到本地草稿');
  assert.equal(proxyPair.signal.aborted, true); await act(async () => proxyPair.resolve()); deferPair = false;
  assert.doesNotMatch(area('inbounds').props.value, /late-private/);
  for (const group of ['inbounds', 'outbounds']) {
    await openProxy(); await proxySet('address', 'stale-text'); await edit(group, area(group).props.value);
    assert.equal(proxyDialog().length, 0, `${group} no-op manual edit invalidates proxy`);
  }
  await openProxy(); await edit('core', area('core').props.value); await edit('raw_patch', area('raw_patch').props.value);
  assert.equal(proxyDialog().length, 1); await click('取消编辑 代理');
  for (const action of ['保存草稿', '重新读取已保存草稿']) {
    await openProxy(); await proxySet('address', 'stale-action'); await click(action); assert.equal(proxyDialog().length, 0);
  }
  await openProxy(); await click('恢复所选配置文档'); await click('确认恢复'); assert.equal(proxyDialog().length, 0);
  savedBasicVersion = Number(stored.draft_version);
  console.log('Outbound proxy -> original local/Save, all eight forms reciprocal no-op and generation/text/pending/reload/restore isolation: PASS (HTTP simulated)');

  const directDialog = () => renderer.root.findAll(e => e.props.role === 'dialog' && e.props['aria-label'] === '编辑出站 直连 设置');
  const openDirect = async (protocol = 'freedom') => {
    const index = parse(area('outbounds').props.value).findIndex(row => row.protocol === protocol && (protocol !== 'blackhole' || row.id === 'blackhole-existing'));
    await basicChange('已有本地Freedom 或 Blackhole 出站', String(index));
    assert.ok(index >= 0, `Missing ${protocol} in current local text`);
    assert.equal(button('编辑出站 直连 设置').props.disabled, false, markup().match(/Cannot edit direct fields[^\]]*/)?.[0]);
    await click('编辑出站 直连 设置');
  };
  const directChange = (label, value) => changeInDialog('编辑出站 直连 设置', label, value);
  const directSet = async (name, value) => { await directChange(`${name} 操作`, 'set'); await directChange(`${name} 值`, value); };
  const directRows = parse(area('outbounds').props.value);
  directRows.push({ id: 'blackhole-existing', tag: 'block', protocol: 'blackhole', blackhole: { response: { type: 'none' } } });
  await edit('outbounds', stringify(directRows, null, 2)); await click('保存草稿');
  const beforeDirect = Object.fromEntries(['inbounds', 'outbounds', 'core', 'raw_patch'].map(group => [group, area(group).props.value]));
  await openDirect(); await directSet('redirect', 'cancelled-direct'); await click('取消编辑 直连');
  assert.equal(area('outbounds').props.value, beforeDirect.outbounds);
  await click('编译已保存草稿'); await click('与最近确认应用的版本比较');
  await openDirect(); await directSet('redirect', ' authored:443 '); await directSet('user_level', '4294967295');
  const httpBeforeDirect = calls.length;
  await click('提交 直连 到本地草稿'); assert.equal(calls.length, httpBeforeDirect);
  assert.doesNotMatch(markup(), /Final JSON preview|No confirmed applied revision/);
  const submittedDirect = area('outbounds').props.value;
  const expectedDirect = parse(beforeDirect.outbounds); expectedDirect.find(row => row.protocol === 'freedom').freedom.redirect = ' authored:443 ';
  expectedDirect.find(row => row.protocol === 'freedom').freedom.user_level = parse('4294967295');
  assert.deepEqual(parse(submittedDirect), expectedDirect);
  for (const group of ['inbounds', 'core', 'raw_patch']) assert.equal(area(group).props.value, beforeDirect[group]);
  failSave = true; await click('保存草稿'); assert.equal(area('outbounds').props.value, submittedDirect);
  assert.deepEqual(stored.document.outbounds, parse(beforeDirect.outbounds));
  failSave = false; await click('保存草稿'); assert.deepEqual(Object.keys(parse(calls.at(-1)[1].body)), ['outbounds']);
  for (const [openOriginal, submitLabel, dialogLabel] of [...originals, [openProxy, '提交 代理 到本地草稿', '编辑出站 代理 设置']]) {
    await openDirect(); await directSet('redirect', 'stale-direct'); await openOriginal(); await click(submitLabel);
    assert.equal(directDialog().length, 0, `${submitLabel} no-op must invalidate direct`);
    await openOriginal(); await openDirect(); await click('提交 直连 到本地草稿');
    assert.equal(renderer.root.findAll(e => e.props.role === 'dialog' && e.props['aria-label'] === dialogLabel).length, 0,
      `Direct no-op must invalidate ${dialogLabel}`);
    assert.equal(area('outbounds').props.value, submittedDirect);
  }
  await openReality(); deferPair = true; await act(async () => { button('生成 REALITY 密钥对').props.onClick(); });
  const directPair = pairRequests.at(-1); await openDirect(); await click('提交 直连 到本地草稿');
  assert.equal(directPair.signal.aborted, true); await act(async () => directPair.resolve()); deferPair = false;
  for (const group of ['inbounds', 'outbounds']) {
    await openDirect(); await directSet('redirect', 'stale-text-direct'); await edit(group, area(group).props.value); assert.equal(directDialog().length, 0);
  }
  await openDirect(); await edit('core', area('core').props.value); await edit('raw_patch', area('raw_patch').props.value);
  assert.equal(directDialog().length, 1); await click('取消编辑 直连');
  await openDirect('blackhole'); await directChange('response 操作', 'use'); await directSet('response.type', 'http');
  await click('提交 直连 到本地草稿'); await click('保存草稿');
  assert.equal(stored.document.outbounds.find(row => row.id === 'blackhole-existing').blackhole.response.type, 'http');
  for (const action of ['校验已保存草稿', '编译已保存草稿', '保存草稿', '重新读取已保存草稿']) {
    await openDirect(); await directSet('redirect', 'stale-action-direct'); await click(action); assert.equal(directDialog().length, 0);
  }
  await openDirect(); await click('恢复所选配置文档'); await click('确认恢复'); assert.equal(directDialog().length, 0);
  savedBasicVersion = Number(stored.draft_version);
  console.log('Outbound direct -> original local/Save and failure retention; all nine old forms reciprocal no-op, generation/text/pending/reload/restore isolation: PASS (HTTP simulated)');

  const wireGuardDialog = () => renderer.root.findAll(e => e.props.role === 'dialog' && e.props['aria-label'] === '编辑出站 WireGuard 设置');
  const wireGuardRow = { id: 'wg-existing', tag: 'wg-kept', protocol: 'wireguard', wireguard: {
    private_key: 'stored-private', addresses: ['old-address'], peers: [{ endpoint: 'old:1', public_key: 'stored-public' }],
    reserved: 'AQID', mtu: 1400, interface: 'hint-kept', workers: parse('2.370'), unknown: parse('9007199254740993123'),
  } };
  const wgRows = parse(area('outbounds').props.value); wgRows.push(wireGuardRow);
  await edit('outbounds', stringify(wgRows, null, 2)); await click('保存草稿');
  const openWireGuard = async () => {
    const index = parse(area('outbounds').props.value).findIndex(row => row.id === 'wg-existing');
    await basicChange('已有本地WireGuard 出站', String(index)); await click('编辑出站 WireGuard 设置');
  };
  const wireGuardChange = (label, value) => changeInDialog('编辑出站 WireGuard 设置', label, value);
  const wireGuardSet = async (name, value) => { await wireGuardChange(`${name} 操作`, 'set'); await wireGuardChange(`${name} 值`, value); };
  const wgBefore = Object.fromEntries(['inbounds','outbounds','core','raw_patch'].map(group => [group, area(group).props.value]));
  await openWireGuard(); await wireGuardSet('private_key', 'cancelled-private'); await click('取消编辑 WireGuard');
  assert.equal(area('outbounds').props.value, wgBefore.outbounds);
  await openWireGuard(); await wireGuardSet('private_key', 'authored-private'); await wireGuardSet('reserved', '0,255,1'); await wireGuardSet('mtu', '-1');
  await wireGuardChange('addresses 操作', 'use'); await wireGuardChange('addresses 行 1', ' raw address ');
  await wireGuardChange('peers 操作', 'use'); await wireGuardSet('endpoint', '');
  const beforeWGCalls = calls.length;
  await click('提交 WireGuard 到本地草稿'); assert.equal(calls.length, beforeWGCalls);
  const submittedWireGuard = area('outbounds').props.value, wgExpected = parse(wgBefore.outbounds);
  Object.assign(wgExpected.at(-1).wireguard, { private_key: 'authored-private', reserved: 'AP8B', mtu: parse('-1'), addresses: [' raw address '] });
  wgExpected.at(-1).wireguard.peers[0].endpoint = '';
  assert.deepEqual(parse(submittedWireGuard), wgExpected);
  for (const group of ['inbounds','core','raw_patch']) assert.equal(area(group).props.value, wgBefore[group]);
  failSave = true; await click('保存草稿'); assert.equal(area('outbounds').props.value, submittedWireGuard);
  assert.deepEqual(stored.document.outbounds, parse(wgBefore.outbounds));
  failSave = false; await click('保存草稿'); assert.deepEqual(Object.keys(parse(calls.at(-1)[1].body)), ['outbounds']);
  const originalForms = [...originals, [openProxy, '提交 代理 到本地草稿', '编辑出站 代理 设置'],
    [openDirect, '提交 直连 到本地草稿', '编辑出站 直连 设置']];
  for (const [openOriginal, submitLabel, dialogLabel] of originalForms) {
    await openWireGuard(); await wireGuardSet('private_key', 'stale-private'); await openOriginal(); await click(submitLabel);
    assert.equal(wireGuardDialog().length, 0, `${submitLabel} no-op must invalidate WireGuard`);
    await openOriginal(); await openWireGuard(); await click('提交 WireGuard 到本地草稿');
    assert.equal(renderer.root.findAll(e => e.props.role === 'dialog' && e.props['aria-label'] === dialogLabel).length, 0,
      `WireGuard no-op must invalidate ${dialogLabel}`);
    assert.equal(area('outbounds').props.value, submittedWireGuard);
  }
  await openReality(); deferPair = true; await act(async () => { button('生成 REALITY 密钥对').props.onClick(); });
  const wgPair = pairRequests.at(-1); await openWireGuard(); await click('提交 WireGuard 到本地草稿');
  assert.equal(wgPair.signal.aborted, true); await act(async () => wgPair.resolve()); deferPair = false;
  for (const group of ['inbounds','outbounds']) {
    await openWireGuard(); await wireGuardSet('mtu', '99'); await edit(group, area(group).props.value); assert.equal(wireGuardDialog().length, 0);
  }
  await openWireGuard(); await edit('core', area('core').props.value); await edit('raw_patch', area('raw_patch').props.value);
  assert.equal(wireGuardDialog().length, 1); await click('取消编辑 WireGuard');
  for (const action of ['保存草稿','编译已保存草稿','重新读取已保存草稿']) {
    await openWireGuard(); await wireGuardSet('private_key', 'stale-action-private'); await click(action); assert.equal(wireGuardDialog().length, 0);
  }
  await openWireGuard(); await click('恢复所选配置文档'); await click('确认恢复'); assert.equal(wireGuardDialog().length, 0);
  assert.equal(stringify(runtime), runtimeBefore);
  savedBasicVersion = Number(stored.draft_version);
  console.log('WireGuard -> original local/Save and failure retention; all 10 original forms reciprocal no-op, generation/text/pending/reload/restore isolation: PASS (HTTP simulated)');

  const outboundHYDialog = () => renderer.root.findAll(e => e.props.role === 'dialog' && e.props['aria-label'] === '编辑出站 Hysteria2 设置');
  const hyRows = parse(area('outbounds').props.value); hyRows.push({id:'hy2-existing',tag:'hy2-kept',protocol:'hysteria2',hysteria2:{version:2,address:'old.example',port:443,transport:{Kind:'hysteria',Hysteria:{Version:2,UDPIdleTimeout:60,Auth:'hidden-upstream'}},security:{Kind:'tls',TLS:{}}}});
  await edit('outbounds', stringify(hyRows,null,2)); await click('保存草稿');
  const openOutboundHY = async () => {
    const index=parse(area('outbounds').props.value).findIndex(row=>row.id==='hy2-existing');
    await basicChange('已有本地Hysteria2 出站',String(index)); await click('编辑出站 Hysteria2 设置');
  };
  const hySet = async (name,value) => { await changeInDialog('编辑出站 Hysteria2 设置',`${name} 操作`,'set'); await changeInDialog('编辑出站 Hysteria2 设置',`${name} 值`,value); };
  const beforeHY=Object.fromEntries(['inbounds','outbounds','core','raw_patch'].map(group=>[group,area(group).props.value]));
  await openOutboundHY(); await hySet('Auth','cancelled'); await click('取消编辑 Hysteria2'); assert.equal(area('outbounds').props.value,beforeHY.outbounds);
  await openOutboundHY(); for(const [name,value] of Object.entries({address:'new.example',port:'8443',Auth:' raw upstream ',UDPIdleTimeout:'0'})) await hySet(name,value);
  const hyCalls=calls.length; await click('提交 Hysteria2 到本地草稿'); assert.equal(calls.length,hyCalls);
  const submittedHY=area('outbounds').props.value, expectedHY=parse(beforeHY.outbounds), endpointHY=expectedHY.at(-1).hysteria2;
  Object.assign(endpointHY,{address:'new.example',port:parse('8443')}); Object.assign(endpointHY.transport.Hysteria,{Auth:' raw upstream ',UDPIdleTimeout:parse('0')});
  assert.deepEqual(parse(submittedHY),expectedHY); for(const group of ['inbounds','core','raw_patch']) assert.equal(area(group).props.value,beforeHY[group]);
  failSave=true; await click('保存草稿'); assert.equal(area('outbounds').props.value,submittedHY);
  failSave=false; await click('保存草稿'); assert.deepEqual(Object.keys(parse(calls.at(-1)[1].body)),['outbounds']);
  for(const [openOriginal,submitLabel,dialogLabel] of [...originalForms,[openWireGuard,'提交 WireGuard 到本地草稿','编辑出站 WireGuard 设置']]) {
    await openOutboundHY(); await hySet('Auth','stale'); await openOriginal(); await click(submitLabel); assert.equal(outboundHYDialog().length,0,submitLabel);
    await openOriginal(); await openOutboundHY(); await click('提交 Hysteria2 到本地草稿');
    assert.equal(renderer.root.findAll(e=>e.props.role==='dialog'&&e.props['aria-label']===dialogLabel).length,0,dialogLabel);
    assert.equal(area('outbounds').props.value,submittedHY);
  }
  await openReality(); deferPair=true; await act(async()=>{button('生成 REALITY 密钥对').props.onClick();});
  const hyPair=pairRequests.at(-1); await openOutboundHY(); await click('提交 Hysteria2 到本地草稿');
  assert.equal(hyPair.signal.aborted,true); await act(async()=>hyPair.resolve()); deferPair=false;
  await openReality(); deferShortID=true; await act(async()=>{button('生成并添加一个服务端短 ID').props.onClick();});
  const hyShortID=shortIDRequests.at(-1); await openOutboundHY(); await click('提交 Hysteria2 到本地草稿');
  assert.equal(hyShortID.signal.aborted,true); await act(async()=>hyShortID.resolve()); deferShortID=false;
  assert.doesNotMatch(area('inbounds').props.value,/fedcba9876543210/);
  for(const group of ['inbounds','outbounds']) { await openOutboundHY(); await hySet('Auth','stale-text'); await edit(group,area(group).props.value); assert.equal(outboundHYDialog().length,0); }
  await openOutboundHY(); await edit('core',area('core').props.value); await edit('raw_patch',area('raw_patch').props.value); assert.equal(outboundHYDialog().length,1); await click('取消编辑 Hysteria2');
  for(const action of ['保存草稿','编译已保存草稿','重新读取已保存草稿']) { await openOutboundHY(); await hySet('Auth','stale-action'); await click(action); assert.equal(outboundHYDialog().length,0); }
  await openOutboundHY(); await click('恢复所选配置文档'); await click('确认恢复'); assert.equal(outboundHYDialog().length,0);
  savedBasicVersion=Number(stored.draft_version);
  console.log('Hysteria2 outbound -> local/Save, twelve forms reciprocal no-op, original generation/text/pending/reload/restore: PASS (HTTP simulated)');

  const outboundTLSDlg = () => renderer.root.findAll(e => e.props.role === 'dialog' && e.props['aria-label'] === '编辑出站 Hysteria2 TLS 设置');
  const openOutboundTLS = async () => {
    const index = parse(area('outbounds').props.value).findIndex(row => row.id === 'hy2-existing');
    await basicChange('已有本地Hysteria2 TLS 出站', String(index)); await click('编辑出站 Hysteria2 TLS 设置');
  };
  const outboundTLSSet = async (name, value) => {
    await changeInDialog('编辑出站 Hysteria2 TLS 设置', `${name} 操作`, 'set');
    await changeInDialog('编辑出站 Hysteria2 TLS 设置', `${name} 值`, String(value));
  };
  const tlsOutBefore = Object.fromEntries(['inbounds','outbounds','core','raw_patch'].map(group => [group,area(group).props.value]));
  await openOutboundTLS(); await outboundTLSSet('ServerName','cancelled'); await click('取消编辑 Hysteria2 TLS');
  assert.equal(area('outbounds').props.value,tlsOutBefore.outbounds);
  await openOutboundTLS(); await outboundTLSSet('ServerName',' authored name '); await outboundTLSSet('AllowInsecure',true);
  await outboundTLSSet('PinnedPeerCertSHA256',' authored pin ');
  const tlsOutCalls = calls.length; await click('提交 Hysteria2 TLS 到本地草稿'); assert.equal(calls.length,tlsOutCalls);
  const submittedOutboundTLS = area('outbounds').props.value, expectedOutboundTLS = parse(tlsOutBefore.outbounds);
  Object.assign(expectedOutboundTLS.at(-1).hysteria2.security.TLS,{ServerName:' authored name ',AllowInsecure:true,PinnedPeerCertSHA256:' authored pin '});
  assert.deepEqual(parse(submittedOutboundTLS),expectedOutboundTLS);
  for(const group of ['inbounds','core','raw_patch']) assert.equal(area(group).props.value,tlsOutBefore[group]);
  failSave = true; await click('保存草稿'); assert.equal(area('outbounds').props.value,submittedOutboundTLS);
  failSave = false; await click('保存草稿'); assert.deepEqual(Object.keys(parse(calls.at(-1)[1].body)),['outbounds']);
  for(const [openOriginal,submitLabel,dialogLabel] of [...originalForms,[openWireGuard,'提交 WireGuard 到本地草稿','编辑出站 WireGuard 设置'],[openOutboundHY,'提交 Hysteria2 到本地草稿','编辑出站 Hysteria2 设置']]) {
    await openOutboundTLS(); await outboundTLSSet('ServerName','stale'); await openOriginal(); await click(submitLabel);
    assert.equal(outboundTLSDlg().length,0,`${submitLabel} no-op must invalidate outbound TLS`);
    await openOriginal(); await openOutboundTLS(); await click('提交 Hysteria2 TLS 到本地草稿');
    assert.equal(renderer.root.findAll(e=>e.props.role==='dialog'&&e.props['aria-label']===dialogLabel).length,0,dialogLabel);
    assert.equal(area('outbounds').props.value,submittedOutboundTLS);
  }
  for(const [deferName,generate,requests] of [['pair','生成 REALITY 密钥对',pairRequests],['short','生成并添加一个服务端短 ID',shortIDRequests]]) {
    await openReality(); if(deferName==='pair')deferPair=true;else deferShortID=true;
    await act(async()=>{button(generate).props.onClick();});const request=requests.at(-1);
    await openOutboundTLS();await click('提交 Hysteria2 TLS 到本地草稿');assert.equal(request.signal.aborted,true);
    await act(async()=>request.resolve());if(deferName==='pair')deferPair=false;else deferShortID=false;
  }
  assert.doesNotMatch(area('inbounds').props.value,/late-private|fedcba9876543210/);
  for(const group of ['inbounds','outbounds']){await openOutboundTLS();await outboundTLSSet('ServerName','stale-text');await edit(group,area(group).props.value);assert.equal(outboundTLSDlg().length,0);}
  await openOutboundTLS();await edit('core',area('core').props.value);await edit('raw_patch',area('raw_patch').props.value);
  assert.equal(outboundTLSDlg().length,1);await click('取消编辑 Hysteria2 TLS');
  for(const action of ['保存草稿','编译已保存草稿','重新读取已保存草稿']){await openOutboundTLS();await outboundTLSSet('ServerName','stale-action');await click(action);assert.equal(outboundTLSDlg().length,0);}
  await openOutboundTLS();await click('恢复所选配置文档');await click('确认恢复');assert.equal(outboundTLSDlg().length,0);
  savedBasicVersion=Number(stored.draft_version);
  console.log('Hysteria2 outbound TLS -> local/Save, thirteen forms reciprocal no-op, original generation/text/pending/reload/restore: PASS (HTTP simulated)');

  const outboundFMDlg = () => renderer.root.findAll(e => e.props.role === 'dialog' && e.props['aria-label'] === '编辑出站 Hysteria2 FinalMask fields');
  const openOutboundFM = async () => {
    const index = parse(area('outbounds').props.value).findIndex(row => row.id === 'hy2-existing');
    await basicChange('已有本地FinalMask 出站', String(index)); await click('编辑出站 FinalMask 设置');
  };
  const outboundFMChange = (name,value) => changeInDialog('编辑出站 Hysteria2 FinalMask fields',name,value);
  const outboundFMSet = async value => {
    await outboundFMChange('final_mask 操作','use');await outboundFMChange('quicParams 操作','use');
    await outboundFMChange('congestion 操作','set');await outboundFMChange('congestion 值',value);
  };
  const fmOutBefore = Object.fromEntries(['inbounds','outbounds','core','raw_patch'].map(group=>[group,area(group).props.value]));
  await openOutboundFM();await outboundFMSet('cancelled');await click('取消 Hysteria2 FinalMask 编辑');assert.equal(area('outbounds').props.value,fmOutBefore.outbounds);
  await click('编译已保存草稿');await click('与最近确认应用的版本比较');
  await openOutboundFM();await outboundFMSet('bbr');const outFMCalls=calls.length;
  await click('提交 Hysteria2 FinalMask 到本地草稿');assert.equal(calls.length,outFMCalls);
  assert.equal(renderer.root.findAll(e=>e.props['aria-label']==='已编译草稿预览'||e.props['aria-label']==='Draft versus applied revision').length,0);
  const submittedOutboundFM=area('outbounds').props.value,expectedOutboundFM=parse(fmOutBefore.outbounds);
  expectedOutboundFM.at(-1).hysteria2.final_mask={quicParams:{congestion:'bbr'}};
  assert.deepEqual(parse(submittedOutboundFM),expectedOutboundFM);
  for(const group of ['inbounds','core','raw_patch'])assert.equal(area(group).props.value,fmOutBefore[group]);
  failSave=true;await click('保存草稿');assert.equal(area('outbounds').props.value,submittedOutboundFM);
  failSave=false;await click('保存草稿');assert.deepEqual(Object.keys(parse(calls.at(-1)[1].body)),['outbounds']);
  for(const [openOriginal,submitLabel,dialogLabel] of [...originalForms,
    [openWireGuard,'提交 WireGuard 到本地草稿','编辑出站 WireGuard 设置'],
    [openOutboundHY,'提交 Hysteria2 到本地草稿','编辑出站 Hysteria2 设置'],
    [openOutboundTLS,'提交 Hysteria2 TLS 到本地草稿','编辑出站 Hysteria2 TLS 设置']]){
    await openOutboundFM();await outboundFMSet('stale');await openOriginal();await click(submitLabel);
    assert.equal(outboundFMDlg().length,0,`${submitLabel} no-op must invalidate outbound FinalMask`);
    await openOriginal();await openOutboundFM();await click('提交 Hysteria2 FinalMask 到本地草稿');
    assert.equal(renderer.root.findAll(e=>e.props.role==='dialog'&&e.props['aria-label']===dialogLabel).length,0,dialogLabel);
    assert.equal(area('outbounds').props.value,submittedOutboundFM);
  }
  for(const [deferName,generate,requests] of [['pair','生成 REALITY 密钥对',pairRequests],['short','生成并添加一个服务端短 ID',shortIDRequests]]){
    await openReality();if(deferName==='pair')deferPair=true;else deferShortID=true;
    await act(async()=>{button(generate).props.onClick();});const request=requests.at(-1);
    await openOutboundFM();await click('提交 Hysteria2 FinalMask 到本地草稿');assert.equal(request.signal.aborted,true);
    await act(async()=>request.resolve());if(deferName==='pair')deferPair=false;else deferShortID=false;
  }
  assert.doesNotMatch(area('inbounds').props.value,/late-private|fedcba9876543210/);
  for(const group of ['inbounds','outbounds']){await openOutboundFM();await outboundFMSet('stale-text');await edit(group,area(group).props.value);assert.equal(outboundFMDlg().length,0);}
  await openOutboundFM();await edit('core',area('core').props.value);await edit('raw_patch',area('raw_patch').props.value);
  assert.equal(outboundFMDlg().length,1);await click('取消 Hysteria2 FinalMask 编辑');
  for(const action of ['保存草稿','编译已保存草稿','重新读取已保存草稿']){await openOutboundFM();await outboundFMSet('stale-action');await click(action);assert.equal(outboundFMDlg().length,0);}
  await openOutboundFM();await click('恢复所选配置文档');await click('确认恢复');assert.equal(outboundFMDlg().length,0);
  savedBasicVersion=Number(stored.draft_version);
  console.log('Hysteria2 outbound nested FinalMask -> local/Save, fourteen forms reciprocal no-op, generation/text/pending/reload/restore: PASS (HTTP simulated)');

  const outboundSODlg = () => renderer.root.findAll(e => e.props.role === 'dialog' && e.props['aria-label'] === '编辑出站 Sockopt 设置');
  const openOutboundSO = async () => {
    const index = parse(area('outbounds').props.value).findIndex(row => row.id === 'hy2-existing');
    await basicChange('已有本地Sockopt 出站', String(index)); await click('编辑出站 Sockopt 设置');
  };
  const outboundSOChange = (name, value) => changeInDialog('编辑出站 Sockopt 设置', name, value);
  const outboundSOSet = async value => {
    await outboundSOChange('sockopt 操作', 'use'); await outboundSOChange('mark 操作', 'set'); await outboundSOChange('mark 值', value);
  };
  const submitOutboundSO = async () => { await act(async () => outboundSODlg()[0].findAllByType('button').find(e => e.children.join('') === '提交 Sockopt 到本地草稿').props.onClick()); };
  const openFreedomSO = async () => {
    const index = parse(area('outbounds').props.value).findIndex(row => row.protocol === 'freedom');
    await basicChange('已有本地Sockopt 出站', String(index)); await click('编辑出站 Sockopt 设置');
  };
  const beforeOutboundSO = Object.fromEntries(['inbounds','outbounds','core','raw_patch'].map(group => [group, area(group).props.value]));
  await openFreedomSO(); await outboundSOSet('111'); await click('取消编辑 Sockopt'); assert.equal(area('outbounds').props.value, beforeOutboundSO.outbounds);
  await click('编译已保存草稿'); await click('与最近确认应用的版本比较');
  await openFreedomSO(); await outboundSOSet('-2147483648'); const outboundSOCalls = calls.length;
  await submitOutboundSO(); assert.equal(calls.length, outboundSOCalls);
  assert.equal(renderer.root.findAll(e => e.props['aria-label'] === '已编译草稿预览' || e.props['aria-label'] === 'Draft versus applied revision').length, 0);
  const submittedOutboundSO = area('outbounds').props.value, expectedOutboundSO = parse(beforeOutboundSO.outbounds);
  expectedOutboundSO.find(row => row.protocol === 'freedom').sockopt = { ...expectedOutboundSO.find(row => row.protocol === 'freedom').sockopt, mark: parse('-2147483648') };
  assert.deepEqual(parse(submittedOutboundSO), expectedOutboundSO);
  for (const group of ['inbounds','core','raw_patch']) assert.equal(area(group).props.value, beforeOutboundSO[group]);
  failSave = true; await click('保存草稿'); assert.equal(area('outbounds').props.value, submittedOutboundSO); assert.deepEqual(stored.document.outbounds, parse(beforeOutboundSO.outbounds));
  failSave = false; await click('保存草稿'); assert.deepEqual(Object.keys(parse(calls.at(-1)[1].body)), ['outbounds']);
  const beforeSONoops = calls.length;
  for (const [openOriginal, submitLabel, dialogLabel] of [...originalForms,
    [openWireGuard,'提交 WireGuard 到本地草稿','编辑出站 WireGuard 设置'],
    [openOutboundHY,'提交 Hysteria2 到本地草稿','编辑出站 Hysteria2 设置'],
    [openOutboundTLS,'提交 Hysteria2 TLS 到本地草稿','编辑出站 Hysteria2 TLS 设置'],
    [openOutboundFM,'提交 Hysteria2 FinalMask 到本地草稿','编辑出站 Hysteria2 FinalMask fields']]) {
    await openFreedomSO(); await outboundSOSet('222'); await openOriginal(); await click(submitLabel);
    assert.equal(outboundSODlg().length, 0, `${submitLabel} no-op must invalidate outbound Sockopt`);
    await openOriginal(); await openFreedomSO(); await submitOutboundSO();
    assert.equal(renderer.root.findAll(e => e.props.role === 'dialog' && e.props['aria-label'] === dialogLabel).length, 0, `Sockopt no-op invalidates ${dialogLabel}`);
    assert.equal(area('outbounds').props.value, submittedOutboundSO);
  }
  assert.equal(calls.length, beforeSONoops, 'form no-ops send no HTTP');
  for (const [deferName, generate, requests] of [['pair','生成 REALITY 密钥对',pairRequests],['short','生成并添加一个服务端短 ID',shortIDRequests]]) {
    await openReality(); if (deferName === 'pair') deferPair = true; else deferShortID = true;
    await act(async () => { button(generate).props.onClick(); }); const request = requests.at(-1);
    await openFreedomSO(); await submitOutboundSO(); assert.equal(request.signal.aborted, true);
    await act(async () => request.resolve()); if (deferName === 'pair') deferPair = false; else deferShortID = false;
  }
  assert.doesNotMatch(area('inbounds').props.value, /late-private|fedcba9876543210/);
  for (const group of ['inbounds','outbounds']) { await openFreedomSO(); await outboundSOSet('333'); await edit(group, area(group).props.value); assert.equal(outboundSODlg().length, 0); }
  await openFreedomSO(); await edit('core', area('core').props.value); await edit('raw_patch', area('raw_patch').props.value);
  assert.equal(outboundSODlg().length, 1); await click('取消编辑 Sockopt');
  for (const action of ['保存草稿','编译已保存草稿','重新读取已保存草稿']) { await openFreedomSO(); await outboundSOSet('444'); await click(action); assert.equal(outboundSODlg().length, 0); }
  await openFreedomSO(); await click('恢复所选配置文档'); await click('确认恢复'); assert.equal(outboundSODlg().length, 0);
  savedBasicVersion = Number(stored.draft_version);
  console.log('Outbound Sockopt -> original local/Save failure retention, fifteen forms reciprocal no-op, generation/text/pending/reload/restore: PASS (HTTP simulated)');

  const muxDlg = () => renderer.root.findAll(e => e.props.role === 'dialog' && e.props['aria-label'] === '编辑出站 Mux 设置');
  const openMux = async () => {
    const index = parse(area('outbounds').props.value).findIndex(row => row.id === 'hy2-existing');
    await basicChange('已有本地Mux 出站', String(index)); await click('编辑出站 Mux 设置');
  };
  const muxChange = (name, value) => changeInDialog('编辑出站 Mux 设置', name, value);
  const muxSet = async value => { await muxChange('Mux 操作','use'); await muxChange('concurrency 操作','set'); await muxChange('concurrency 值',value); };
  const beforeMux = Object.fromEntries(['inbounds','outbounds','core','raw_patch'].map(group => [group,area(group).props.value]));
  await openMux(); await muxSet('123'); await click('取消编辑 Mux'); assert.equal(area('outbounds').props.value,beforeMux.outbounds);
  await click('校验已保存草稿'); await click('编译已保存草稿'); await click('与最近确认应用的版本比较');
  await openMux(); await muxSet('-32768'); const muxCalls = calls.length; await click('提交 Mux 到本地草稿'); assert.equal(calls.length,muxCalls);
  assert.equal(renderer.root.findAll(e => ['已编译草稿预览','Draft versus applied revision','已保存草稿校验'].includes(e.props['aria-label'])).length,0);
  const submittedMux = area('outbounds').props.value, expectedMux = parse(beforeMux.outbounds);
  expectedMux.find(row => row.id === 'hy2-existing').mux = {...expectedMux.find(row => row.id === 'hy2-existing').mux,concurrency:parse('-32768')};
  assert.deepEqual(parse(submittedMux),expectedMux);
  for(const group of ['inbounds','core','raw_patch'])assert.equal(area(group).props.value,beforeMux[group]);
  failSave=true;await click('保存草稿');assert.equal(area('outbounds').props.value,submittedMux);assert.deepEqual(stored.document.outbounds,parse(beforeMux.outbounds));
  failSave=false;await click('保存草稿');assert.deepEqual(Object.keys(parse(calls.at(-1)[1].body)),['outbounds']);
  const beforeMuxNoops=calls.length;
  const muxOriginals=[...originalForms,
    [openWireGuard,'提交 WireGuard 到本地草稿','编辑出站 WireGuard 设置'],
    [openOutboundHY,'提交 Hysteria2 到本地草稿','编辑出站 Hysteria2 设置'],
    [openOutboundTLS,'提交 Hysteria2 TLS 到本地草稿','编辑出站 Hysteria2 TLS 设置'],
    [openOutboundFM,'提交 Hysteria2 FinalMask 到本地草稿','编辑出站 Hysteria2 FinalMask fields'],
    [openOutboundSO,'提交 Sockopt 到本地草稿','编辑出站 Sockopt 设置']];
  assert.equal(muxOriginals.length,15);
  for(const [openOriginal,submitLabel,dialogLabel] of muxOriginals){
    await openMux();await muxSet('222');await openOriginal();
    const originalDlg=renderer.root.find(e=>e.props.role==='dialog'&&e.props['aria-label']===dialogLabel);
    await act(async()=>originalDlg.findAllByType('button').find(e=>e.children.join('')===submitLabel).props.onClick());
    assert.equal(muxDlg().length,0,`${submitLabel} no-op invalidates Mux`);
    await openOriginal();await openMux();await click('提交 Mux 到本地草稿');
    assert.equal(renderer.root.findAll(e=>e.props.role==='dialog'&&e.props['aria-label']===dialogLabel).length,0,`Mux no-op invalidates ${dialogLabel}`);
    assert.equal(area('outbounds').props.value,submittedMux);
  }
  assert.equal(calls.length,beforeMuxNoops,'no-op forms send no HTTP');
  for(const [deferName,generate,requests] of [['pair','生成 REALITY 密钥对',pairRequests],['short','生成并添加一个服务端短 ID',shortIDRequests]]){
    await openReality();if(deferName==='pair')deferPair=true;else deferShortID=true;
    await act(async()=>{button(generate).props.onClick();});const request=requests.at(-1);
    await openMux();await click('提交 Mux 到本地草稿');assert.equal(request.signal.aborted,true);
    await act(async()=>request.resolve());if(deferName==='pair')deferPair=false;else deferShortID=false;
  }
  assert.doesNotMatch(area('inbounds').props.value,/late-private|fedcba9876543210/);
  for(const group of ['inbounds','outbounds']){await openMux();await muxSet('333');await edit(group,area(group).props.value);assert.equal(muxDlg().length,0);}
  await openMux();await edit('core',area('core').props.value);await edit('raw_patch',area('raw_patch').props.value);assert.equal(muxDlg().length,1);await click('取消编辑 Mux');
  for(const action of ['保存草稿','编译已保存草稿','重新读取已保存草稿']){await openMux();await muxSet('444');await click(action);assert.equal(muxDlg().length,0);}
  await openMux();await click('恢复所选配置文档');await click('确认恢复');assert.equal(muxDlg().length,0);
  savedBasicVersion=Number(stored.draft_version);
  console.log('Mux -> local/Save failure retention, all sixteen forms reciprocal no-op, both stale generators, text/pending/reload/restore: PASS (HTTP simulated)');

  const vlessDlg = () => renderer.root.findAll(e => e.props.role === 'dialog' && e.props['aria-label'] === '编辑出站 VLESS 连接 设置');
  const vlessRows = parse(area('outbounds').props.value);
  vlessRows.push({id:'vless-existing',tag:'relay',protocol:'vless',vless:{address:'old.test',port:443,encryption:'none',service_uuid:'internal-kept',transport:{Kind:'raw'},security:{Kind:'reality',Reality:{PublicKey:'kept'}}}});
  await edit('outbounds',stringify(vlessRows,null,2)); await click('保存草稿');
  const openVLESS = async () => { const index=parse(area('outbounds').props.value).findIndex(r=>r.id==='vless-existing'); await basicChange('已有本地VLESS 连接 出站',String(index));await click('编辑出站 VLESS 连接 设置'); };
  const vlessSet = async value => {await changeInDialog('编辑出站 VLESS 连接 设置','address 操作','set');await changeInDialog('编辑出站 VLESS 连接 设置','address 值',value);};
  const beforeVLESS = Object.fromEntries(['inbounds','outbounds','core','raw_patch'].map(group=>[group,area(group).props.value]));
  await openVLESS();await vlessSet('cancel');await click('取消编辑 VLESS 连接');assert.equal(area('outbounds').props.value,beforeVLESS.outbounds);
  await click('编译已保存草稿');await openVLESS();await vlessSet('new.test');const vlessCalls=calls.length;await click('提交 VLESS 连接 到本地草稿');assert.equal(calls.length,vlessCalls);
  assert.equal(renderer.root.findAll(e=>e.props['aria-label']==='已编译草稿预览').length,0);
  const submittedVLESS=area('outbounds').props.value,expectedVLESS=parse(beforeVLESS.outbounds);expectedVLESS.at(-1).vless.address='new.test';assert.deepEqual(parse(submittedVLESS),expectedVLESS);
  for(const group of ['inbounds','core','raw_patch'])assert.equal(area(group).props.value,beforeVLESS[group]);
  failSave=true;await click('保存草稿');assert.equal(area('outbounds').props.value,submittedVLESS);failSave=false;await click('保存草稿');assert.deepEqual(Object.keys(parse(calls.at(-1)[1].body)),['outbounds']);
  const originalsVLESS=[...muxOriginals,[openMux,'提交 Mux 到本地草稿','编辑出站 Mux 设置']];assert.equal(originalsVLESS.length,16);
  const vlessNoopCalls=calls.length;
  for(const [openOriginal,submitLabel,dialogLabel] of originalsVLESS){
    await openVLESS();await vlessSet('stale');await openOriginal();const dlg=renderer.root.find(e=>e.props.role==='dialog'&&e.props['aria-label']===dialogLabel);
    await act(async()=>dlg.findAllByType('button').find(e=>e.children.join('')===submitLabel).props.onClick());assert.equal(vlessDlg().length,0,submitLabel);
    await openOriginal();await openVLESS();await click('提交 VLESS 连接 到本地草稿');assert.equal(renderer.root.findAll(e=>e.props.role==='dialog'&&e.props['aria-label']===dialogLabel).length,0,dialogLabel);assert.equal(area('outbounds').props.value,submittedVLESS);
  }
  assert.equal(calls.length,vlessNoopCalls);
  for(const [deferName,generate,requests] of [['pair','生成 REALITY 密钥对',pairRequests],['short','生成并添加一个服务端短 ID',shortIDRequests]]){
    await openReality();if(deferName==='pair')deferPair=true;else deferShortID=true;await act(async()=>{button(generate).props.onClick();});const request=requests.at(-1);
    await openVLESS();await click('提交 VLESS 连接 到本地草稿');assert.equal(request.signal.aborted,true);await act(async()=>request.resolve());if(deferName==='pair')deferPair=false;else deferShortID=false;
  }
  assert.doesNotMatch(area('inbounds').props.value,/late-private|fedcba9876543210/);
  for(const group of ['inbounds','outbounds']){await openVLESS();await vlessSet('stale');await edit(group,area(group).props.value);assert.equal(vlessDlg().length,0);}
  await openVLESS();await edit('core',area('core').props.value);await edit('raw_patch',area('raw_patch').props.value);assert.equal(vlessDlg().length,1);await click('取消编辑 VLESS 连接');
  for(const action of ['保存草稿','编译已保存草稿','重新读取已保存草稿']){await openVLESS();await vlessSet('stale');await click(action);assert.equal(vlessDlg().length,0);}
  await openVLESS();await click('恢复所选配置文档');await click('确认恢复');assert.equal(vlessDlg().length,0);
  savedBasicVersion=Number(stored.draft_version);
  console.log('VLESS connection -> original local/Save, seventeen forms reciprocal no-op and both stale generation guards: PASS (HTTP simulated)');

  const vlessFMDialog=()=>renderer.root.findAll(e=>e.props.role==='dialog'&&e.props['aria-label']==='编辑出站 VLESS FinalMask fields');
  const openVLESSFM=async()=>{const index=parse(area('outbounds').props.value).findIndex(r=>r.id==='vless-existing');await basicChange('已有本地FinalMask 出站',String(index));await click('编辑出站 FinalMask 设置');};
  const setVLESSFM=async value=>{for(const name of ['final_mask','quicParams'])await changeInDialog('编辑出站 VLESS FinalMask fields',`${name} 操作`,'use');await changeInDialog('编辑出站 VLESS FinalMask fields','congestion 操作','set');await changeInDialog('编辑出站 VLESS FinalMask fields','congestion 值',value);};
  const beforeVLESSFM=area('outbounds').props.value;
  await openVLESSFM();await setVLESSFM('cancelled');await click('取消 VLESS FinalMask 编辑');assert.equal(area('outbounds').props.value,beforeVLESSFM);
  await click('编译已保存草稿');await openVLESSFM();await setVLESSFM('reno');await click('提交 VLESS FinalMask 到本地草稿');
  assert.equal(renderer.root.findAll(e=>e.props['aria-label']==='已编译草稿预览').length,0);
  const submittedVLESSFM=area('outbounds').props.value,expectedFM=parse(beforeVLESSFM);expectedFM.find(r=>r.id==='vless-existing').vless.final_mask={quicParams:{congestion:'reno'}};assert.deepEqual(parse(submittedVLESSFM),expectedFM);
  failSave=true;await click('保存草稿');assert.equal(area('outbounds').props.value,submittedVLESSFM);failSave=false;await click('保存草稿');assert.deepEqual(Object.keys(parse(calls.at(-1)[1].body)),['outbounds']);
  for(const [openOriginal,submitLabel,dialogLabel] of [...originalsVLESS,[openVLESS,'提交 VLESS 连接 到本地草稿','编辑出站 VLESS 连接 设置']]){
    await openVLESSFM();await setVLESSFM('stale');await openOriginal();const dlg=renderer.root.find(e=>e.props.role==='dialog'&&e.props['aria-label']===dialogLabel);
    await act(async()=>dlg.findAllByType('button').find(e=>e.children.join('')===submitLabel).props.onClick());assert.equal(vlessFMDialog().length,0,submitLabel);
    await openOriginal();await openVLESSFM();await click('提交 VLESS FinalMask 到本地草稿');assert.equal(renderer.root.findAll(e=>e.props.role==='dialog'&&e.props['aria-label']===dialogLabel).length,0,dialogLabel);assert.equal(area('outbounds').props.value,submittedVLESSFM);
  }
  for(const [deferName,generate,requests] of [['pair','生成 REALITY 密钥对',pairRequests],['short','生成并添加一个服务端短 ID',shortIDRequests]]){
    await openReality();if(deferName==='pair')deferPair=true;else deferShortID=true;await act(async()=>{button(generate).props.onClick();});const request=requests.at(-1);
    await openVLESSFM();await click('提交 VLESS FinalMask 到本地草稿');assert.equal(request.signal.aborted,true);await act(async()=>request.resolve());if(deferName==='pair')deferPair=false;else deferShortID=false;
  }
  assert.doesNotMatch(area('inbounds').props.value,/late-private|fedcba9876543210/);
  for(const group of ['inbounds','outbounds']){await openVLESSFM();await setVLESSFM('stale');await edit(group,area(group).props.value);assert.equal(vlessFMDialog().length,0);}
  for(const action of ['保存草稿','编译已保存草稿','重新读取已保存草稿']){await openVLESSFM();await setVLESSFM('stale');await click(action);assert.equal(vlessFMDialog().length,0);}
  await openVLESSFM();await click('恢复所选配置文档');await click('确认恢复');assert.equal(vlessFMDialog().length,0);
  savedBasicVersion=Number(stored.draft_version);
  console.log('VLESS FinalMask same entry -> nested local/Save failure retention, all seventeen editors reciprocal no-op and both generation guards: PASS (HTTP simulated)');

  const outboundBasicDlg=()=>renderer.root.findAll(e=>e.props.role==='dialog'&&e.props['aria-label']==='编辑出站基础设置');
  const openOutboundBasic=async()=>{const index=parse(area('outbounds').props.value).findIndex(r=>r.id==='vless-existing');await basicChange('已有本地基础 出站',String(index));await click('编辑出站基础设置');};
  const setOutboundBasic=async value=>{await changeInDialog('编辑出站基础设置','tag 操作','set');await changeInDialog('编辑出站基础设置','tag 值',value);};
  const basicBefore=Object.fromEntries(['inbounds','outbounds','core','raw_patch'].map(group=>[group,area(group).props.value]));
  await openOutboundBasic();await setOutboundBasic('cancel');await click('取消编辑 出站基础设置');assert.equal(area('outbounds').props.value,basicBefore.outbounds);
  await click('校验已保存草稿');await click('编译已保存草稿');await click('与最近确认应用的版本比较');
  await openOutboundBasic();await setOutboundBasic(' renamed relay ');const basicCalls=calls.length;await click('提交 出站基础设置 到本地草稿');assert.equal(calls.length,basicCalls);
  const submittedBasic=area('outbounds').props.value,expectedBasic=parse(basicBefore.outbounds);expectedBasic.find(r=>r.id==='vless-existing').tag=' renamed relay ';assert.deepEqual(parse(submittedBasic),expectedBasic);
  for(const group of ['inbounds','core','raw_patch'])assert.equal(area(group).props.value,basicBefore[group]);
  assert.equal(renderer.root.findAll(e=>['已编译草稿预览','Draft versus applied revision','已保存草稿校验'].includes(e.props['aria-label'])).length,0);
  failSave=true;await click('保存草稿');assert.equal(area('outbounds').props.value,submittedBasic);assert.deepEqual(stored.document.outbounds,parse(basicBefore.outbounds));failSave=false;await click('保存草稿');assert.deepEqual(Object.keys(parse(calls.at(-1)[1].body)),['outbounds']);
  const basicOriginals=[...originalsVLESS,[openVLESS,'提交 VLESS 连接 到本地草稿','编辑出站 VLESS 连接 设置']];assert.equal(basicOriginals.length,17);
  const noopsBefore=calls.length;
  for(const [openOriginal,submitLabel,dialogLabel] of basicOriginals){
    await openOutboundBasic();await setOutboundBasic('stale');await openOriginal();const dlg=renderer.root.find(e=>e.props.role==='dialog'&&e.props['aria-label']===dialogLabel);
    await act(async()=>dlg.findAllByType('button').find(e=>e.children.join('')===submitLabel).props.onClick());assert.equal(outboundBasicDlg().length,0,submitLabel);
    await openOriginal();await openOutboundBasic();await click('提交 出站基础设置 到本地草稿');assert.equal(renderer.root.findAll(e=>e.props.role==='dialog'&&e.props['aria-label']===dialogLabel).length,0,dialogLabel);assert.equal(area('outbounds').props.value,submittedBasic);
  }
  // VLESS and HY2 share the original FinalMask entry; also exercise its VLESS selection.
  await openOutboundBasic();await openVLESSFM();await click('提交 VLESS FinalMask 到本地草稿');assert.equal(outboundBasicDlg().length,0);
  await openVLESSFM();await openOutboundBasic();await click('提交 出站基础设置 到本地草稿');assert.equal(vlessFMDialog().length,0);
  assert.equal(calls.length,noopsBefore);
  for(const [deferName,generate,requests] of [['pair','生成 REALITY 密钥对',pairRequests],['short','生成并添加一个服务端短 ID',shortIDRequests]]){
    await openReality();if(deferName==='pair')deferPair=true;else deferShortID=true;await act(async()=>{button(generate).props.onClick();});const request=requests.at(-1);
    await openOutboundBasic();await click('提交 出站基础设置 到本地草稿');assert.equal(request.signal.aborted,true);await act(async()=>request.resolve());if(deferName==='pair')deferPair=false;else deferShortID=false;
  }
  assert.doesNotMatch(area('inbounds').props.value,/late-private|fedcba9876543210/);
  for(const group of ['inbounds','outbounds']){await openOutboundBasic();await setOutboundBasic('stale');await edit(group,area(group).props.value);assert.equal(outboundBasicDlg().length,0);}
  await openOutboundBasic();await edit('core',area('core').props.value);await edit('raw_patch',area('raw_patch').props.value);assert.equal(outboundBasicDlg().length,1);await click('取消编辑 出站基础设置');
  for(const action of ['保存草稿','校验已保存草稿','编译已保存草稿','重新读取已保存草稿']){await openOutboundBasic();await setOutboundBasic('stale');await click(action);assert.equal(outboundBasicDlg().length,0);}
  await openOutboundBasic();await click('恢复所选配置文档');await click('确认恢复');assert.equal(outboundBasicDlg().length,0);
  savedBasicVersion=Number(stored.draft_version);
  console.log('Outbound basic -> original local/Save failure retention, eighteen editors reciprocal no-op, both generation guards and text/pending/reload/restore: PASS (HTTP simulated)');

  const createDlg=()=>renderer.root.findAll(e=>e.props.role==='dialog'&&e.props['aria-label']==='添加出站');
  const openCreate=async()=>{await click('添加出站');await basicChange('新出站协议','vless');await basicChange('新出站标签','created-local');await basicChange('新 VLESS 传输方式','raw');await basicChange('新 VLESS 安全方式','none');};
  const createOriginals=[...basicOriginals,[openOutboundBasic,'提交 出站基础设置 到本地草稿','编辑出站基础设置']];
  const creationBefore=Object.fromEntries(['inbounds','outbounds','core','raw_patch'].map(group=>[group,area(group).props.value]));
  const creationCalls=calls.length;await openReality();await openCreate();await click('取消创建出站');
  assert.equal(realityDialog().length,1,'open/Cancel must not invalidate valid editors');await click('取消编辑 REALITY');
  assert.equal(area('outbounds').props.value,creationBefore.outbounds);assert.equal(calls.length,creationCalls);
  for(const [openOriginal,submitLabel,dialogLabel] of createOriginals){
    await openCreate();await openOriginal();const dlg=renderer.root.find(e=>e.props.role==='dialog'&&e.props['aria-label']===dialogLabel);
    await act(async()=>dlg.findAllByType('button').find(e=>e.children.join('')===submitLabel).props.onClick());assert.equal(createDlg().length,0,submitLabel);
    await openOriginal();await openCreate();const before=parse(area('outbounds').props.value);await click('将出站加入本地草稿');
    assert.equal(renderer.root.findAll(e=>e.props.role==='dialog'&&e.props['aria-label']===dialogLabel).length,0,dialogLabel);
    assert.deepEqual(parse(area('outbounds').props.value).slice(0,-1),before);
  }
  assert.equal(calls.length,creationCalls,'all local additions and no-ops send no HTTP');
  assert.equal(area('inbounds').props.value,creationBefore.inbounds);
  for(const group of ['core','raw_patch'])assert.equal(area(group).props.value,creationBefore[group]);
  for(const [deferName,generate,requests] of [['pair','生成 REALITY 密钥对',pairRequests],['short','生成并添加一个服务端短 ID',shortIDRequests]]){
    await openReality();if(deferName==='pair')deferPair=true;else deferShortID=true;await act(async()=>{button(generate).props.onClick();});const request=requests.at(-1);
    await openCreate();await click('将出站加入本地草稿');assert.equal(request.signal.aborted,true);await act(async()=>request.resolve());if(deferName==='pair')deferPair=false;else deferShortID=false;
    assert.equal(realityDialog().length,0);assert.doesNotMatch(area('inbounds').props.value,/late-private|fedcba9876543210/);
  }
  for(const group of ['inbounds','outbounds']){await openCreate();await edit(group,area(group).props.value);assert.equal(createDlg().length,0);}
  await openCreate();await edit('core',area('core').props.value);await edit('raw_patch',area('raw_patch').props.value);assert.equal(createDlg().length,1);await click('取消创建出站');
  const submittedCreation=area('outbounds').props.value;failSave=true;await openCreate();await click('保存草稿');assert.equal(createDlg().length,0);assert.equal(area('outbounds').props.value,submittedCreation);failSave=false;
  for(const action of ['校验已保存草稿','编译已保存草稿','重新读取已保存草稿','保存草稿']){await openCreate();await click(action);assert.equal(createDlg().length,0);}
  await openCreate();await click('恢复所选配置文档');await click('确认恢复');assert.equal(createDlg().length,0);
  savedBasicVersion=Number(stored.draft_version);
  console.log('Creation -> local append/original Save failure retention, reciprocal editor invalidation, both generators, text/pending/reload/restore: PASS (HTTP simulated)');

  const inboundCreateDlg=()=>renderer.root.findAll(e=>e.props.role==='dialog'&&e.props['aria-label']==='添加入站');
  const openInboundCreate=async()=>{await click('添加入站');await basicChange('新入站协议','vless');await basicChange('新入站标签','created-inbound');await basicChange('新入站端口','12345');await basicChange('新入站传输方式','raw');await basicChange('新入站安全设置','none');await basicChange('新入站解密参数','none');};
  const inboundBefore=Object.fromEntries(['inbounds','outbounds','core','raw_patch'].map(group=>[group,area(group).props.value]));
  const inboundCalls=calls.length;await openReality();await openInboundCreate();await click('取消创建入站');assert.equal(realityDialog().length,1);await click('取消编辑 REALITY');
  assert.equal(area('inbounds').props.value,inboundBefore.inbounds);
  for(const [openOriginal,submitLabel,dialogLabel] of createOriginals){
    await openInboundCreate();await openOriginal();const dlg=renderer.root.find(e=>e.props.role==='dialog'&&e.props['aria-label']===dialogLabel);
    await act(async()=>dlg.findAllByType('button').find(e=>e.children.join('')===submitLabel).props.onClick());assert.equal(inboundCreateDlg().length,0,submitLabel);
    await openOriginal();await openInboundCreate();const before=parse(area('inbounds').props.value);await click('将入站加入本地草稿');
    assert.equal(renderer.root.findAll(e=>e.props.role==='dialog'&&e.props['aria-label']===dialogLabel).length,0,dialogLabel);assert.deepEqual(parse(area('inbounds').props.value).slice(0,-1),before);
  }
  await openCreate();await openInboundCreate();await click('将入站加入本地草稿');assert.equal(createDlg().length,0);
  await openInboundCreate();await openCreate();await click('将出站加入本地草稿');assert.equal(inboundCreateDlg().length,0);
  assert.equal(calls.length,inboundCalls,'creation and all reciprocal local submits are HTTP-free');
  for(const group of ['core','raw_patch'])assert.equal(area(group).props.value,inboundBefore[group]);
  for(const [deferName,generate,requests] of [['pair','生成 REALITY 密钥对',pairRequests],['short','生成并添加一个服务端短 ID',shortIDRequests]]){
    await openReality();if(deferName==='pair')deferPair=true;else deferShortID=true;await act(async()=>{button(generate).props.onClick();});const request=requests.at(-1);
    await openInboundCreate();await click('将入站加入本地草稿');assert.equal(request.signal.aborted,true);await act(async()=>request.resolve());if(deferName==='pair')deferPair=false;else deferShortID=false;
    assert.equal(realityDialog().length,0);assert.doesNotMatch(area('inbounds').props.value,/late-private|fedcba9876543210/);
  }
  const newLocal=area('inbounds').props.value;failSave=true;await openInboundCreate();await click('保存草稿');assert.equal(inboundCreateDlg().length,0);assert.equal(area('inbounds').props.value,newLocal);failSave=false;
  await click('保存草稿');assert.deepEqual(stored.document.inbounds,parse(newLocal));
  for(const group of ['inbounds','outbounds']){await openInboundCreate();await edit(group,area(group).props.value);assert.equal(inboundCreateDlg().length,0);}
  await openInboundCreate();await edit('core',area('core').props.value);await edit('raw_patch',area('raw_patch').props.value);assert.equal(inboundCreateDlg().length,1);await click('取消创建入站');
  for(const action of ['校验已保存草稿','编译已保存草稿','重新读取已保存草稿','保存草稿']){await openInboundCreate();await click(action);assert.equal(inboundCreateDlg().length,0);}
  await openInboundCreate();await click('恢复所选配置文档');await click('确认恢复');assert.equal(inboundCreateDlg().length,0);
  savedBasicVersion=Number(stored.draft_version);
  assert.ok(renderer.root.findAll(e=>e.props.to==='/clients').length);
  console.log('创建入站 -> original local/Save failure retention, twenty entries reciprocal invalidation, both generators and original lifetime: PASS (HTTP simulated)');

  // VLESS uses the original Basic lifetime and Submit, including no-op invalidation.
  const setBasicFlow = async (value) => { await changeInDialog('编辑入站基础设置','flow 操作','set'); await changeInDialog('编辑入站基础设置','flow 值',value); };
  const persistedBeforeNewProtocol=stringify(stored.document),requestsBeforeNewProtocol=calls.length;
  await openInboundCreate();await click('将入站加入本地草稿');
  const newlyAdded=parse(area('inbounds').props.value),newIndex=newlyAdded.length-1;
  await openBasic(newIndex);await setBasicFlow('new-unsaved-flow');await click('提交到本地草稿');
  newlyAdded[newIndex].protocol_config.flow='new-unsaved-flow';
  assert.deepEqual(parse(area('inbounds').props.value),newlyAdded);
  assert.equal(stringify(stored.document),persistedBeforeNewProtocol);assert.equal(calls.length,requestsBeforeNewProtocol);
  await click('重新读取已保存草稿');
  for (const [openOther, submitOther, dialogOther] of [
    [openXHTTP,'提交 XHTTP 到本地草稿','编辑入站 XHTTP 设置'],
    [openOutboundBasic,'提交 出站基础设置 到本地草稿','编辑出站基础设置'],
  ]) {
    const before = area('inbounds').props.value;
    await openBasic(0); await setBasicFlow('stale-protocol'); await openOther(); await click(submitOther);
    assert.equal(basicDialog().length,0); assert.equal(area('inbounds').props.value,before);
    await openOther(); await openBasic(0); await click('提交到本地草稿');
    assert.equal(renderer.root.findAll(e=>e.props.role==='dialog'&&e.props['aria-label']===dialogOther).length,0);
    assert.equal(area('inbounds').props.value,before);
  }
  for (const [kind,generate,requests] of [['pair','生成 REALITY 密钥对',pairRequests],['short','生成并添加一个服务端短 ID',shortIDRequests]]) {
    await openReality(); if(kind==='pair')deferPair=true;else deferShortID=true;
    await act(async()=>{button(generate).props.onClick();}); const request=requests.at(-1);
    await openBasic(0); await setBasicFlow('explicit-protocol'); await click('提交到本地草稿');
    const local=area('inbounds').props.value; assert.equal(request.signal.aborted,true);
    await act(async()=>request.resolve()); assert.equal(area('inbounds').props.value,local); assert.equal(realityDialog().length,0);
    if(kind==='pair')deferPair=false;else deferShortID=false;
  }
  const protocolLocal = area('inbounds').props.value;
  await openBasic(0); await setBasicFlow('independent-core-raw');
  await edit('core',area('core').props.value); await edit('raw_patch',area('raw_patch').props.value);
  assert.equal(basicDialog().length,1); await click('取消基础设置修改'); assert.equal(area('inbounds').props.value,protocolLocal);
  for (const group of ['inbounds','outbounds']) {
    await openBasic(0);await setBasicFlow('stale-text');await edit(group,area(group).props.value);assert.equal(basicDialog().length,0);
  }
  await click('重新读取已保存草稿');
  console.log('VLESS protocol original Basic -> common Submit/Save failure retention and original reciprocal no-op/text/generator guards: PASS (HTTP simulated)');

  const downloadRow={id:'worker-download-test',tag:'worker-download-test',protocol:'vless',vless:{address:'upload.test',port:443,id:'ordinary-id',encryption:'none',transport:{Kind:'xhttp',XHTTP:{Mode:'packet-up'}},security:{Kind:'none'}}};
  const downloadRows=parse(area('outbounds').props.value);downloadRows.push(downloadRow);await edit('outbounds',stringify(downloadRows,null,2));await click('保存草稿');
  const downloadDlg=()=>renderer.root.findAll(e=>e.props.role==='dialog'&&e.props['aria-label']==='编辑出站 VLESS XHTTP 设置');
  const openDownload=async()=>{const index=parse(area('outbounds').props.value).findIndex(r=>r.id===downloadRow.id);await basicChange('已有本地VLESS XHTTP 出站',String(index));await click('编辑出站 VLESS XHTTP 设置');};
  const setDownload=async value=>{await changeInDialog('编辑出站 VLESS XHTTP 设置','download_settings 操作','use');await changeInDialog('编辑出站 VLESS XHTTP 设置','address 操作','set');await changeInDialog('编辑出站 VLESS XHTTP 设置','address 值',value);};
  const downloadBefore=area('outbounds').props.value;
  await openDownload();await setDownload('cancel.test');await click('取消编辑 VLESS XHTTP');assert.equal(area('outbounds').props.value,downloadBefore);
  await click('编译已保存草稿');await openDownload();await setDownload('explicit.download.test');const downloadCalls=calls.length;await click('提交 VLESS XHTTP 到本地草稿');assert.equal(calls.length,downloadCalls);assert.doesNotMatch(markup(),/最终 JSON 预览/);
  const downloadSubmitted=area('outbounds').props.value;assert.equal(parse(downloadSubmitted).at(-1).vless.download_settings.address,'explicit.download.test');assert.equal(stored.document.outbounds.at(-1).vless.download_settings,undefined);
  failSave=true;await click('保存草稿');assert.equal(area('outbounds').props.value,downloadSubmitted);failSave=false;await click('保存草稿');assert.deepEqual(Object.keys(parse(calls.at(-1)[1].body)),['outbounds']);
  const downloadOriginals=[...basicOriginals,[openOutboundBasic,'提交 出站基础设置 到本地草稿','编辑出站基础设置'],[openCreate,'将出站加入本地草稿','添加出站']];
  const downloadNoopsBefore=calls.length;
  for(const [openOther,submitOther,dialogOther] of downloadOriginals){
    await openDownload();await setDownload('stale.download.test');await openOther();await click(submitOther);assert.equal(downloadDlg().length,0,submitOther);
    // Creation is a real addition; reload it before checking the reciprocal no-op.
    if(openOther===openCreate)await click('重新读取已保存草稿');
    await openOther();await openDownload();await click('提交 VLESS XHTTP 到本地草稿');assert.equal(renderer.root.findAll(e=>e.props.role==='dialog'&&e.props['aria-label']===dialogOther).length,0,dialogOther);assert.equal(area('outbounds').props.value,downloadSubmitted);
  }
  assert.equal(calls.length,downloadNoopsBefore+1,'only explicit creation reload sends HTTP');
  for(const [kind,generate,requests] of [['pair','生成 REALITY 密钥对',pairRequests],['short','生成并添加一个服务端短 ID',shortIDRequests]]){
    await openReality();if(kind==='pair')deferPair=true;else deferShortID=true;await act(async()=>{button(generate).props.onClick();});const request=requests.at(-1);
    await openDownload();await click('提交 VLESS XHTTP 到本地草稿');assert.equal(request.signal.aborted,true);await act(async()=>request.resolve());assert.equal(realityDialog().length,0);assert.doesNotMatch(area('inbounds').props.value,/late-private|fedcba9876543210/);if(kind==='pair')deferPair=false;else deferShortID=false;
  }
  for(const group of ['inbounds','outbounds']){await openDownload();await setDownload('stale-text.test');await edit(group,area(group).props.value);assert.equal(downloadDlg().length,0);}
  await openDownload();await edit('core',area('core').props.value);await edit('raw_patch',area('raw_patch').props.value);assert.equal(downloadDlg().length,1);await click('取消编辑 VLESS XHTTP');
  for(const action of ['保存草稿','编译已保存草稿','重新读取已保存草稿']){await openDownload();await setDownload('stale-action.test');await click(action);assert.equal(downloadDlg().length,0);}
  await openDownload();await click('恢复所选配置文档');await click('确认恢复');assert.equal(downloadDlg().length,0);savedBasicVersion=Number(stored.draft_version);
  console.log('独立 XHTTP 下载 -> original local/Save failure, reciprocal no-op, two REALITY guards and text/Save/Compile/reload/restore lifetime: PASS (HTTP simulated)');










  await click('校验已保存草稿');
  assert.match(markup(), /模型校验失败/);
  assert.match(markup(), /model.invalid|inbounds\[0\].tag/);
  assert.doesNotMatch(markup(), /模型校验通过/);
  await click('编译已保存草稿');
  assert.match(markup(), /最终 JSON 预览/);
  assert.match(markup(), /9007199254740993123/);
  assert.match(markup(), /Complete compiler result/);

  // A local basic submission invalidates the original saved-only result panels.
  await openBasic(0);
  await setBasicFlow('result-invalidated');
  await click('提交到本地草稿');
  assert.doesNotMatch(markup(), /Final JSON preview|Model validation failed/);
  await click('与最近确认应用的版本比较');
  assert.match(markup(), /No centrally confirmed applied revision/);
  await openBasic(0);
  await setBasicFlow('result-invalidated-again');
  await click('提交到本地草稿');
  assert.doesNotMatch(markup(), /No centrally confirmed applied revision/);
  await click('重新读取已保存草稿');

  const core = area('core').props.value;
  await edit('core', '{');
  assert.match(markup(), /JSON 编辑错误/);
  assert.doesNotMatch(markup(), /Final JSON preview|Model validation passed/);
  assert.equal(button('保存草稿').props.disabled, true);
  assert.match(markup(), /请先在“高级 JSON 编辑”中修正内核配置/);
  const callCount = calls.length;
  await edit('core', core);
  await act(async () => coreVersion().props.onChange({ target: { value: 'edited-version' } }));
  assert.deepEqual(parse(area('core').props.value), {
    core_type: 'xray', target_version: 'edited-version', api_address: '127.0.0.1:19085',
  });
  assert.equal(calls.length, callCount);
  // Validating dirty text must read saved Draft with {}, never save it first.
  await click('校验已保存草稿');
  assert.equal(calls.length, callCount + 1);
  assert.equal(calls.at(-1)[0], `${path}/validate`);
  assert.equal(stored.document.core.target_version, 'explicit');

  failSave = true;
  await click('保存草稿');
  assert.match(markup(), /Draft operation failed|INTERNAL_ERROR|req-failure|resolve/);
  assert.match(area('core').props.value, /edited-version/);
  assert.match(markup(), /本地修改尚未保存/);
  assert.equal(Number(stored.draft_version), savedBasicVersion);
  failSave = false;
  await click('保存草稿');
  assert.deepEqual(Object.keys(parse(calls.at(-1)[1].body)), ['core']);
  assert.equal(stored.document.core.target_version, 'edited-version');
  assert.equal(Number(stored.draft_version), savedBasicVersion + 1);
  assert.match(markup(), /2026-10-03T02:03:04Z/);
  assert.doesNotMatch(markup(), /本地修改尚未保存/);
  assert.equal(stored.last_applied_revision, 'old-applied-id');
  await click('重新读取已保存草稿');
  assert.deepEqual(calls.at(-1), [path, { method: 'GET', signal: undefined }]);
  assert.match(area('core').props.value, /edited-version/);
  assert.equal(coreVersion().props.value, 'edited-version');
  assert.match(area('raw_patch').props.value, /9007199254740993123/);

  const inbound = parse(area('inbounds').props.value);
  inbound[0].port = 444;
  const originalTransport = stringify(inbound[0].transport);
  await edit('inbounds', stringify(inbound, null, 2));
  await click('保存草稿');
  assert.deepEqual(Object.keys(parse(calls.at(-1)[1].body)), ['inbounds']);
  assert.equal(stringify(stored.document.inbounds[0].transport), originalTransport);
  assert.equal(stored.document.inbounds[0].profile_refs[0].profile_id, 'original-profile');
  assert.equal(stringify(stored.document.raw_patch.value), '{"big":9007199254740993123,"decimal":2.370,"zero":0,"flag":false,"nil":null}');

  for (const rawText of ['{"present":true,"value":null}', '{"present":false,"value":null}',
    '{"present":true,"value":{"big":9007199254740993123,"flag":false,"zero":0,"nil":null}}']) {
    await edit('raw_patch', rawText);
    await click('保存草稿');
    assert.deepEqual(Object.keys(parse(calls.at(-1)[1].body)), ['raw_patch']);
    assert.equal(calls.at(-1)[1].body, `{"raw_patch":${rawText}}`);
    await click('重新读取已保存草稿');
    assert.equal(stringify(parse(area('raw_patch').props.value)), rawText);
  }
  await edit('outbounds', '[]');
  await click('保存草稿');
  assert.equal(calls.at(-1)[1].body, '{"outbounds":[]}');
  await click('保存草稿');
  assert.equal(calls.at(-1)[1].body, '{}');

  report = { valid: true, findings: [{ severity: 'warning', code: 'warning', message: 'kept warning', path: 'kept.path' }] };
  await click('校验已保存草稿');
  assert.match(markup(), /Model validation passed|kept.path/);
  deferCompile = true;
  let pendingCompile;
  await act(async () => { pendingCompile = button('编译已保存草稿').props.onClick(); });
  assert.equal(renderer.root.findAllByType('select').find((entry) => entry.props['aria-label'] === '已保存节点').props.disabled, true);
  assert.equal(area('core').props.disabled, true);
  assert.equal(button('保存草稿').props.disabled, true);
  await act(async () => { finishCompile(); await pendingCompile; });
  deferCompile = false;
  assert.match(markup(), /最终 JSON 预览/);
  assert.equal(renderer.root.findAllByType('select').find((entry) => entry.props['aria-label'] === '已保存节点').props.disabled, false);
  failCompile = true;
  await click('编译已保存草稿');
  assert.match(markup(), /Profile resolver failed/);
  assert.doesNotMatch(markup(), /最终 JSON 预览/);
  failCompile = false;
  await click('编译已保存草稿');
  assert.match(markup(), /最终 JSON 预览/);
  await edit('core', '{}');
  assert.doesNotMatch(markup(), /最终 JSON 预览/);
  failRead = true;
  await click('重新读取已保存草稿');
  assert.equal(area('core').props.value, '{}');
  assert.match(markup(), /本地修改尚未保存/);
  failRead = false;
  await click('重新读取已保存草稿');
  assert.match(area('core').props.value, /edited-version/);

  assert.equal(stringify(runtime), runtimeBefore);
  assert.equal(stored.last_applied_revision, runtime.applied);
  assert.equal(calls.some(([url]) => /push|clients|traffic|apply/.test(url)), false);
  // A remount on the existing Node route reads persisted values, without browser cache.
  await act(async () => renderer.unmount());
  await mount(`/nodes/${encodeURIComponent(nodeId)}/xray`);
  assert.match(area('core').props.value, /edited-version/);
  assert.match(area('raw_patch').props.value, /9007199254740993123/);
  assert.doesNotMatch(markup(), /节点读取失败|Xray 配置读取失败/);
  await act(async () => renderer.unmount());

  stored.document.outbounds = parse(submittedProxy);
  stored.document.outbounds.push(wireGuardRow);
  stored.document.outbounds.push(expectedHY.at(-1));
  stored.document.outbounds.push(vlessRows.at(-1));
  stored.document.outbounds.push(parse(downloadSubmitted).at(-1));
  // Old Save cannot claim success for another Node/API target or release its pending controls.
  nodes.push({ ...nodes[0], id: 'second-node', alias: 'Second' });
  await mount(`/nodes/${encodeURIComponent(nodeId)}/xray`);
  await openProxy(); await proxySet('address', 'stale-node-proxy');
  await openDirect(); await directSet('redirect', 'stale-node-direct');
  await openOutboundBasic();await setOutboundBasic('stale-node-basic');
  await openCreate();await openInboundCreate();
  await openWireGuard(); await wireGuardSet('private_key', 'stale-node-private');
  await openOutboundHY(); await hySet('Auth','stale-node-outbound-auth');
  await openOutboundTLS();await outboundTLSSet('ServerName','stale-node-outbound-tls');
  await openOutboundFM();await outboundFMSet('stale-node-outbound-finalmask');
  await openOutboundSO(); await outboundSOSet('123');
  await openMux(); await muxSet('123');
  await openVLESS(); await vlessSet('stale-node-vless');
  await openDownload(); await setDownload('stale-node-download.test');
  await openHysteria(); await hysteriaSet('Content', 'stale-node-hysteria');
  await openTLS();await tlsSet('MinVersion','stale-node-tls');
  await openReality();await realitySet('Target','stale-node-reality');deferPair=true;await act(async()=>{button('生成 REALITY 密钥对').props.onClick();});const nodePair=pairRequests.at(-1);
  await openTransport(); await transportSet('Host', 'stale-node-transport');
  await openXHTTP(); await xhttpSet('Host', 'stale-node-xhttp');
  await openSockopt();await sockoptChange('sockopt 操作','use');await sockoptSet('mark','123');
  await openFinalMask();await finalMaskChange('final_mask 操作','use');await finalMaskChange('quicParams 操作','use');await finalMaskSet('congestion','stale-node-finalmask');
  await openBasic(0);
  await setBasicFlow('stale-node-form');
  await act(async () => { navigate('/nodes/second-node/xray'); });assert.equal(nodePair.signal.aborted,true);await act(async()=>nodePair.resolve());deferPair=false;
  assert.equal(proxyDialog().length, 0);
  assert.equal(createDlg().length,0);
  assert.equal(inboundCreateDlg().length,0);
  assert.equal(outboundBasicDlg().length,0);
  assert.equal(wireGuardDialog().length, 0);
  assert.equal(outboundSODlg().length,0); assert.equal(muxDlg().length,0);assert.equal(vlessDlg().length,0);assert.equal(downloadDlg().length,0);
  assert.equal(outboundHYDialog().length,0);assert.equal(outboundTLSDlg().length,0);assert.equal(outboundFMDlg().length,0);
  assert.equal(directDialog().length, 0);
  assert.equal(basicDialog().length, 0);assert.equal(sockoptDialog().length,0);
  assert.equal(finalMaskDialog().length,0);
  assert.equal(xhttpDialog().length, 0);
  await act(async () => { navigate(`/nodes/${encodeURIComponent(nodeId)}/xray`); });
  assert.equal(transportDialog().length, 0);
  assert.equal(hysteriaDialog().length, 0);
  await openProxy(); await proxySet('address', 'stale-pending-proxy');
  await openDirect(); await directSet('redirect', 'stale-pending-direct');
  await openOutboundBasic();await setOutboundBasic('stale-pending-basic');
  await openCreate();await openInboundCreate();
  await openWireGuard(); await wireGuardSet('private_key', 'stale-pending-private');
  await openOutboundHY(); await hySet('Auth','stale-pending-outbound-auth');
  await openOutboundTLS();await outboundTLSSet('ServerName','stale-pending-outbound-tls');
  await openOutboundFM();await outboundFMSet('stale-pending-outbound-finalmask');
  await openOutboundSO(); await outboundSOSet('456');
  await openMux(); await muxSet('456');
  await openVLESS(); await vlessSet('stale-pending-vless');
  await openDownload(); await setDownload('stale-pending-download.test');
  await openHysteria(); await hysteriaSet('Content', 'stale-pending-hysteria');
  assert.equal(tlsDialog().length,0);assert.equal(realityDialog().length,0);await openTLS();await tlsSet('MinVersion','stale-pending-tls');
  await openReality();await realitySet('Target','stale-pending-reality');deferPair=true;await act(async()=>{button('生成 REALITY 密钥对').props.onClick();});const pendingPair=pairRequests.at(-1);
  await openTransport(); await transportSet('Host', 'stale-pending-transport');
  await openXHTTP(); await xhttpSet('Host', 'stale-pending-xhttp');
  await openSockopt();await sockoptChange('sockopt 操作','use');await sockoptSet('mark','456');
  await openFinalMask();await finalMaskChange('final_mask 操作','use');await finalMaskChange('quicParams 操作','use');await finalMaskSet('congestion','stale-pending-finalmask');
  deferSave = true;
  let oldSave;
  await act(async () => { oldSave = button('保存草稿').props.onClick(); });
  assert.equal(createDlg().length,0);
  assert.equal(inboundCreateDlg().length,0);
  assert.equal(button('添加入站').props.disabled,true);
  assert.equal(basicControl('已有本地基础 出站').props.disabled,true);assert.equal(outboundBasicDlg().length,0);assert.equal(basicControl('已有本地WireGuard 出站').props.disabled, true); assert.equal(wireGuardDialog().length, 0);
  assert.equal(basicControl('已有本地Hysteria2 出站').props.disabled,true);assert.equal(outboundHYDialog().length,0);assert.equal(basicControl('已有本地Hysteria2 TLS 出站').props.disabled,true);assert.equal(basicControl('已有本地FinalMask 出站').props.disabled,true);assert.equal(outboundTLSDlg().length,0);
  assert.equal(basicControl('已有本地SOCKS5 或 HTTP 出站').props.disabled, true); assert.equal(proxyDialog().length, 0);
  assert.equal(basicControl('已有本地Freedom 或 Blackhole 出站').props.disabled, true); assert.equal(directDialog().length, 0);
  assert.equal(basicControl('已有本地VLESS 连接 出站').props.disabled,true);assert.equal(vlessDlg().length,0);assert.equal(downloadDlg().length,0);
  assert.equal(basicControl('已有本地Mux 出站').props.disabled,true); assert.equal(muxDlg().length,0);assert.equal(vlessDlg().length,0);assert.equal(downloadDlg().length,0);
  assert.equal(basicControl('已有本地Sockopt 出站').props.disabled,true);assert.equal(outboundSODlg().length,0);
  assert.equal(basicControl('已有本地Sockopt 入站').props.disabled,true);assert.equal(sockoptDialog().length,0);
  assert.equal(basicControl('已有本地FinalMask 入站').props.disabled,true);assert.equal(finalMaskDialog().length,0);
  assert.equal(basicControl('已有本地入站').props.disabled, true);
  assert.equal(basicControl('已有本地XHTTP 入站').props.disabled, true);
  assert.equal(basicControl('已有本地WebSocket 或 gRPC 入站').props.disabled, true);
  assert.equal(basicControl('已有本地Hysteria 入站').props.disabled, true);
  assert.equal(basicControl('已有本地TLS 入站').props.disabled,true);assert.equal(tlsDialog().length,0);assert.equal(realityDialog().length,0);assert.equal(basicControl('已有本地REALITY 入站').props.disabled,true);
  assert.equal(hysteriaDialog().length, 0);
  assert.equal(transportDialog().length, 0);
  assert.equal(xhttpDialog().length, 0);
  assert.equal(pendingPair.signal.aborted,true);await act(async()=>pendingPair.resolve());deferPair=false;
  let finishNewRead;
  const newClient = Object.assign(Object.create(restApiClient), { generateRealityKeyPair:signal=>restApiClient.generateRealityKeyPair(signal), getDraft: () => new Promise((resolve) => { finishNewRead = () => resolve({ ok: true, value: { draft: stored, node_clients: nodeClients } }); }) });
  await act(async () => { swapClient(newClient); });
  assert.match(markup(), /正在加载已保存草稿/);
  await act(async () => { finishSave(); await oldSave; });
  assert.match(markup(), /正在加载已保存草稿/);
  assert.equal(button('保存草稿').props.disabled, true);
  assert.doesNotMatch(markup(), /中心已保存草稿; explicit Push/);
  await act(async () => { finishNewRead(); });
  assert.match(markup(), /Central Draft loaded/);
  deferSave = false;
  await openBasic(0);
  await setBasicFlow('api-stale-form');
  await openProxy(); await proxySet('address', 'stale-api-proxy');
  await openDirect(); await directSet('redirect', 'stale-api-direct');
  await openOutboundBasic();await setOutboundBasic('stale-api-basic');
  await openCreate();await openInboundCreate();
  await openWireGuard(); await wireGuardSet('private_key', 'stale-api-private');
  await openOutboundHY(); await hySet('Auth','stale-api-outbound-auth');
  await openOutboundTLS();await outboundTLSSet('ServerName','stale-api-outbound-tls');
  await openOutboundFM();await outboundFMSet('stale-api-outbound-finalmask');
  await openOutboundSO(); await outboundSOSet('789');
  await openMux(); await muxSet('789');
  await openVLESS(); await vlessSet('stale-api-vless');
  await openDownload(); await setDownload('stale-api-download.test');
  await openHysteria(); await hysteriaSet('Content', 'api-stale-hysteria');
  await openSockopt();await sockoptChange('sockopt 操作','use');await sockoptSet('mark','789');
  await openFinalMask();await finalMaskChange('final_mask 操作','use');await finalMaskChange('quicParams 操作','use');await finalMaskSet('congestion','api-stale-finalmask');
  await openTLS();await tlsSet('MinVersion','api-stale-tls');
  await openReality();await realitySet('Target','api-stale-reality');deferPair=true;await act(async()=>{button('生成 REALITY 密钥对').props.onClick();});const apiPair=pairRequests.at(-1);
  await openTransport(); await transportSet('Host', 'api-stale-transport');
  await openXHTTP(); await xhttpSet('Host', 'api-stale-xhttp');
  await act(async () => { swapClient(restApiClient); });assert.equal(apiPair.signal.aborted,true);await act(async()=>apiPair.resolve());deferPair=false;
  assert.equal(basicDialog().length, 0);
  assert.equal(transportDialog().length, 0);
  assert.equal(sockoptDialog().length,0);
  assert.equal(finalMaskDialog().length,0);assert.doesNotMatch(area('inbounds').props.value,/stale-finalmask/);
  assert.equal(proxyDialog().length, 0); assert.doesNotMatch(area('outbounds').props.value, /stale-api-proxy/);
  assert.equal(createDlg().length,0);
  assert.equal(inboundCreateDlg().length,0);
  assert.equal(outboundBasicDlg().length,0);
  assert.equal(wireGuardDialog().length, 0); assert.doesNotMatch(area('outbounds').props.value, /stale-api-private/);
  assert.equal(outboundSODlg().length,0); assert.equal(muxDlg().length,0);assert.equal(vlessDlg().length,0);assert.equal(downloadDlg().length,0);
  assert.equal(outboundHYDialog().length,0);assert.equal(outboundTLSDlg().length,0);assert.equal(outboundFMDlg().length,0);assert.doesNotMatch(area('outbounds').props.value,/stale-api-outbound-auth/);
  assert.equal(directDialog().length, 0); assert.doesNotMatch(area('outbounds').props.value, /stale-api-direct/);
  assert.doesNotMatch(area('inbounds').props.value, /api-stale-form|api-stale-xhttp|api-stale-transport|api-stale-hysteria/);
  assert.equal(xhttpDialog().length, 0);
  assert.equal(hysteriaDialog().length, 0);assert.equal(tlsDialog().length,0);assert.equal(realityDialog().length,0);
  await act(async () => renderer.unmount());
  stored = { ...stored, document: { schema_version: 'xui-draft/v1', inbounds: [], outbounds: [],
    core: { core_type: '', target_version: '', api_address: '' }, raw_patch: { present: false, value: null } } };
  await mount(`/nodes/${encodeURIComponent(nodeId)}/xray`);
  assert.equal(area('inbounds').props.value, '[]');
  assert.equal(area('outbounds').props.value, '[]');
  assert.equal(stringify(parse(area('core').props.value)), '{"core_type":"","target_version":"","api_address":""}');
  assert.equal(stringify(parse(area('raw_patch').props.value)), '{"present":false,"value":null}');
  assert.equal(stringify(runtime), runtimeBefore);
  console.log('XrayPage component behavior: PASS (REST transport simulated; production acceptance belongs to PM)');
  }
  }
  }
} finally {
  if (renderer) await act(async () => renderer.unmount());
  globalThis.fetch = originalFetch;
  delete globalThis.IS_REACT_ACT_ENVIRONMENT;
  await vite.close();
}
