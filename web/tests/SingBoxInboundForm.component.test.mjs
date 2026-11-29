import assert from 'node:assert/strict';
import { readFileSync, writeFileSync } from 'node:fs';
import { join } from 'node:path';
import { fileURLToPath } from 'node:url';
import React from 'react';
import { MemoryRouter } from 'react-router-dom';
import { act, create } from 'react-test-renderer';
import { createServer } from 'vite';

const vite = await createServer({
  root: fileURLToPath(new URL('..', import.meta.url)),
  server: { middlewareMode: true, hmr: false },
  optimizeDeps: { noDiscovery: true, include: [] }, appType: 'custom',
});
const proofDir = process.env.XUI_WS_PROOF_DIR;
const grpcProofDir = process.env.XUI_GRPC_PROOF_DIR;
const tlsProofDir = process.env.XUI_TLS_PROOF_DIR;
const directProofDir = process.env.XUI_DIRECT_FORM_DIR;
const sourceProofDir = process.env.XUI_SOURCE_BIND_FORM_DIR;
const wsTLSProofDir = process.env.XUI_WS_TLS_PROOF_DIR;
const grpcTLSProofDir = process.env.XUI_GRPC_TLS_PROOF_DIR;
const hy2ProofDir = process.env.XUI_HY2_PROOF_DIR;
const path = '/ws-w07/edge+A;v=2';
const serviceName = '  w07-grpc.leaf  ';
let renderer;
try {
  const { SingBoxInboundForm } = await vite.ssrLoadModule('/src/features/xray/SingBoxInboundForm.tsx');
  const submissions = [];
  let props = {
    inboundsText: '[]', outboundsText: '[]', disabled: false,
    onChange: (inbounds, outbounds) => submissions.push({ inbounds: JSON.parse(inbounds), outbounds: JSON.parse(outbounds) }),
  };
  const tree = () => React.createElement(MemoryRouter, null, React.createElement(SingBoxInboundForm, props));
  await act(async () => { renderer = create(tree()); });
  const control = (label, type = 'input') => renderer.root.findAllByType('label')
    .find(node => node.children[0] === label)?.findByType(type);
  const change = async (label, value, type) => act(async () => control(label, type).props.onChange({ target: { value } }));
  const submit = () => renderer.root.findAllByType('button').find(node => node.children.includes('更新本地草稿'));
  const click = async () => { assert.equal(submit().props.disabled, false); await act(async () => submit().props.onClick()); };
  const open = async ({ inbounds, outbounds }) => {
    props = { ...props, inboundsText: JSON.stringify(inbounds), outboundsText: JSON.stringify(outbounds) };
    await act(async () => renderer.update(tree()));
  };
  const tlsOption = () => control('安全方式', 'select').findAllByType('option').find(option => option.props.value === 'tls');

  // #2298: the empty ordinary form chooses the protocol explicitly.
  assert.equal(control('入站协议', 'select').props.value, 'vless');
  await change('入站协议', 'hysteria2', 'select');
  assert.equal(control('传输方式', 'select').props.value, 'hysteria');
  assert.equal(control('传输方式', 'select').props.disabled, true);
  assert.equal(control('安全方式', 'select').props.value, 'tls');
  assert.equal(control('安全方式', 'select').props.disabled, true);
  assert.match(JSON.stringify(renderer.toJSON()), /Hysteria2.*QUIC.*UDP/);
  await change('入站标签', 'cedar-quic');
  await change('监听 IP', '127.0.0.1');
  await change('监听端口', '47491');
  await change('直接出站标签', 'cedar-direct');
  assert.equal(control('证书文件路径').props.value, '');
  assert.equal(control('私钥文件路径').props.value, '');
  assert.equal(submit().props.disabled, true);
  const beforeHY2 = submissions.length;
  await change('证书文件路径', '/srv/w07-2298-cedar/leaf.crt');
  await change('私钥文件路径', '/srv/w07-2298-cedar/leaf.key');
  assert.equal(submissions.length, beforeHY2, 'inputs remain local until explicit update');
  await click();
  const cedar = submissions.at(-1);
  assert.deepEqual(cedar.inbounds[0], {
    id: 'inbound-1', tag: 'cedar-quic', protocol: 'hysteria2', port: 47491, listen: '127.0.0.1',
    default_outbound_id: 'outbound-1', protocol_config: { version: 2 },
    transport: { Kind: 'hysteria', Hysteria: { Version: 2 } },
    security: { Kind: 'tls', TLS: { Certificates: [{ certificateFile: '/srv/w07-2298-cedar/leaf.crt', keyFile: '/srv/w07-2298-cedar/leaf.key' }] } },
  });
  assert.equal(cedar.outbounds[0].protocol, 'freedom');
  if (hy2ProofDir) writeFileSync(join(hy2ProofDir, 'form-hy2-patch.json'), JSON.stringify(cedar), { mode: 0o600 });
  const cedarBound = { ...cedar, inbounds: [{ ...cedar.inbounds[0],
    advertised_address: 'cedar-2298.example.test',
    transport: { Kind: 'hysteria', Hysteria: { Version: 2, UDPIdleTimeout: 60 } },
    security: { Kind: 'tls', TLS: { ServerName: 'cedar-2298.example.test', Certificates: [{ ...cedar.inbounds[0].security.TLS.Certificates[0], usage: 'encipherment' }] } },
  }] };
  await open(cedarBound);
  assert.equal(control('入站协议', 'select').props.disabled, true);
  assert.equal(control('入站协议', 'select').props.value, 'hysteria2');
  assert.equal(control('私钥文件路径').props.value, '/srv/w07-2298-cedar/leaf.key');
  await change('入站标签', 'cedar-edited');
  await click();
  assert.deepEqual(submissions.at(-1), { ...cedarBound, inbounds: [{ ...cedarBound.inbounds[0], tag: 'cedar-edited' }] });
  const hy2 = cedarBound.inbounds[0];
  for (const bad of [
    { ...hy2, protocol_config: { version: 1 } },
    { ...hy2, transport: { Kind: 'hysteria', Hysteria: { Version: 2, UDPIdleTimeout: 42 } } },
    { ...hy2, transport: { Kind: 'hysteria', Hysteria: { Version: 2, Auth: 'different-source' } } },
    { ...hy2, transport: { Kind: 'hysteria', Hysteria: { Version: 2 }, Raw: {} } },
    { ...hy2, security: { Kind: 'none' } },
    { ...hy2, security: { Kind: 'tls', TLS: { ...hy2.security.TLS, ALPN: ['h3'] } } },
    { ...hy2, final_mask: { tcp: [], udp: [], quicParams: {} } },
  ]) {
    const previous = submissions.length;
    await open({ ...cedarBound, inbounds: [bad] });
    assert.equal(submit(), undefined, 'unsupported HY2 must not become an ordinary edit');
    assert.match(JSON.stringify(renderer.toJSON()), /超出.*编辑范围/);
    assert.equal(submissions.length, previous);
  }
  if (process.env.XUI_HY2_REOPEN_FROM) {
    const saved = JSON.parse(readFileSync(process.env.XUI_HY2_REOPEN_FROM, 'utf8')).draft.document;
    await open(saved);
    assert.equal(control('入站协议', 'select').props.value, 'hysteria2');
    assert.equal(control('证书文件路径').props.value, '/srv/w07-2298-cedar/leaf.crt');
    await click();
    assert.deepEqual(submissions.at(-1), { inbounds: saved.inbounds, outbounds: saved.outbounds });
  }
  await open({ inbounds: [], outbounds: [] });
  assert.equal(control('入站协议', 'select').props.value, 'vless');
  console.log('sing-box HY2 ordinary form: VLESS default, explicit HY2/UDP/TLS, local update, no conversion, saved metadata and unsupported values preserved: PASS');

  // #2297: independent ordinary gRPC/TLS input. The router/official target
  // proof consumes the form's actual submissions, not a reconstructed patch.
  const grpcTLSName = 'W2297.Alder/溪谷 +%2F';
  const grpcPublicName = 'alder-2297.example.test';
  await change('入站标签', 'alder-2297');
  await change('监听 IP', '127.0.0.1');
  await change('监听端口', '46297');
  await change('直接出站标签', 'alder-direct');
  await change('域名解析地址族', 'prefer_ipv6', 'select');
  await change('出站源 IP（本节点）', '127.0.0.1');
  await change('安全方式', 'tls', 'select');
  await change('证书文件路径', '/srv/w07-2297/manual.crt');
  await change('私钥文件路径', '/srv/w07-2297/manual.key');
  await click();
  const alderRaw = submissions.at(-1);
  const alderBound = { ...alderRaw, inbounds: [{ ...alderRaw.inbounds[0], advertised_address: grpcPublicName,
    security: { Kind: 'tls', TLS: { ServerName: grpcPublicName, Certificates: [{ certificateFile: '/srv/w07-2297/leaf.crt', keyFile: '/srv/w07-2297/leaf.key' }] } },
  }] };
  if (grpcTLSProofDir) writeFileSync(join(grpcTLSProofDir, 'form-raw-tls-patch.json'), JSON.stringify(alderRaw), { mode: 0o600 });
  await open(alderBound);
  const beforeGRPC = submissions.length;
  await change('传输方式', 'grpc', 'select');
  assert.equal(tlsOption().props.disabled ?? false, false, 'ordinary gRPC must permit the saved TLS choice');
  assert.equal(control('安全方式', 'select').props.value, 'tls');
  assert.equal(control('gRPC 服务名').props.value, '');
  assert.equal(control('证书文件路径').props.value, '/srv/w07-2297/leaf.crt');
  assert.equal(control('私钥文件路径').props.value, '/srv/w07-2297/leaf.key');
  await change('gRPC 服务名', grpcTLSName);
  assert.equal(submissions.length, beforeGRPC);
  await change('证书文件路径', 'relative.crt');
  assert.equal(submit().props.disabled, true);
  await change('证书文件路径', '/srv/w07-2297/leaf.crt');
  await click();
  const alderGRPC = submissions.at(-1);
  assert.deepEqual(alderGRPC, { ...alderBound, inbounds: [{ ...alderBound.inbounds[0], transport: { Kind: 'grpc', GRPC: { ServiceName: grpcTLSName } } }] });
  if (grpcTLSProofDir) writeFileSync(join(grpcTLSProofDir, 'form-grpc-tls-patch.json'), JSON.stringify(alderGRPC), { mode: 0o600 });
  for (const [file, name] of [['empty', ''], ['leading-slash', '/alder'], ['whitespace', ' alder ']]) {
    await open(alderGRPC);
    assert.equal(control('gRPC 服务名').props.value, grpcTLSName);
    assert.equal(control('安全方式', 'select').props.value, 'tls');
    await change('gRPC 服务名', name);
    await click();
    const submitted = submissions.at(-1);
    assert.deepEqual(submitted, { ...alderGRPC, inbounds: [{ ...alderGRPC.inbounds[0], transport: { Kind: 'grpc', GRPC: { ServiceName: name } } }] });
    if (grpcTLSProofDir) writeFileSync(join(grpcTLSProofDir, `form-${file}-grpc-tls-patch.json`), JSON.stringify(submitted), { mode: 0o600 });
    await open(submitted);
    assert.equal(control('gRPC 服务名').props.value, name);
    assert.equal(control('私钥文件路径').props.value, '/srv/w07-2297/leaf.key');
  }
  await open(alderGRPC);
  await change('安全方式', 'none', 'select');
  await change('安全方式', 'tls', 'select');
  await click();
  assert.deepEqual(submissions.at(-1), alderGRPC);
  await change('传输方式', 'raw', 'select');
  await click();
  assert.deepEqual(submissions.at(-1), alderBound);
  console.log('sing-box #2297: ordinary gRPC/TLS, exact nonempty/empty/leading-slash/whitespace service names, local update, explicit security and original bound paths/metadata: PASS');

  await open({ inbounds: [], outbounds: [] });

  // #2296: real ordinary form submits; the production router proof consumes
  // these exact two patches, with an existing same-Node hostname binding.
  const wsTLSPath = '/w2296/saffron+A;v=7';
  await change('入站标签', 'saffron-2296');
  await change('监听 IP', '127.0.0.1');
  await change('监听端口', '45296');
  await change('直接出站标签', 'saffron-direct');
  await change('域名解析地址族', 'prefer_ipv4', 'select');
  await change('出站源 IP（本节点）', '127.0.0.1');
  assert.equal(control('安全方式', 'select').props.value, 'none');
  await change('安全方式', 'tls', 'select');
  await change('证书文件路径', '/srv/w07-2296/manual.crt');
  await change('私钥文件路径', '/srv/w07-2296/manual.key');
  await click();
  const saffronRaw = submissions.at(-1);
  const saffronBound = { ...saffronRaw, inbounds: [{ ...saffronRaw.inbounds[0],
    advertised_address: 'saffron-2296.example.test', security: { Kind: 'tls', TLS: {
      ServerName: 'saffron-2296.example.test', Certificates: [{ certificateFile: '/srv/w07-2296/leaf.crt', keyFile: '/srv/w07-2296/leaf.key' }],
    } },
  }] };
  if (wsTLSProofDir) writeFileSync(join(wsTLSProofDir, 'form-raw-tls-patch.json'), JSON.stringify(saffronRaw), { mode: 0o600 });
  await open(saffronBound);
  await change('传输方式', 'ws', 'select');
  assert.equal(control('WebSocket 路径').props.value, '/');
  assert.equal(tlsOption().props.disabled ?? false, false, 'WebSocket must permit the saved ordinary TLS choice');
  assert.equal(control('安全方式', 'select').props.value, 'tls');
  assert.equal(control('证书文件路径').props.value, '/srv/w07-2296/leaf.crt');
  await change('WebSocket 路径', '/bad?query=1');
  assert.equal(submit().props.disabled, true);
  await change('WebSocket 路径', wsTLSPath);
  await click();
  const saffronWS = submissions.at(-1);
  assert.deepEqual(saffronWS, { ...saffronBound, inbounds: [{ ...saffronBound.inbounds[0], transport: { Kind: 'ws', WS: { Path: wsTLSPath } } }] });
  if (wsTLSProofDir) writeFileSync(join(wsTLSProofDir, 'form-ws-tls-patch.json'), JSON.stringify(saffronWS), { mode: 0o600 });
  await open(saffronWS);
  assert.equal(control('WebSocket 路径').props.value, wsTLSPath);
  assert.equal(control('安全方式', 'select').props.value, 'tls');
  assert.equal(control('私钥文件路径').props.value, '/srv/w07-2296/leaf.key');
  await change('传输方式', 'grpc', 'select');
  assert.equal(tlsOption().props.disabled ?? false, false);
  assert.equal(submit().props.disabled, false);
  assert.equal(control('安全方式', 'select').props.value, 'tls');
  assert.equal(control('私钥文件路径').props.value, '/srv/w07-2296/leaf.key');
  await change('传输方式', 'raw', 'select');
  await click();
  assert.deepEqual(submissions.at(-1), saffronBound);
  await open(submissions.at(-1));
  await open(saffronWS);
  await change('安全方式', 'none', 'select');
  await click();
  assert.deepEqual(submissions.at(-1).inbounds[0].security, { Kind: 'none' });
  assert.deepEqual(submissions.at(-1).inbounds[0].transport, saffronWS.inbounds[0].transport);
  console.log('sing-box #2296: ordinary RAW TLS -> WebSocket TLS -> RAW, literal path, metadata/direct and explicit security retained: PASS');

  if (process.env.XUI_SINGBOX_WS_TLS_ONLY !== '1') {
  await open({ inbounds: [], outbounds: [] });

  await change('入站标签', 'w07-vless');
  await change('监听 IP', '127.0.0.1');
  await change('监听端口', '29281');
  await change('直接出站标签', 'w07-direct');
  assert.equal(control('传输方式', 'select').props.value, 'raw');
  assert.equal(control('WebSocket 路径'), undefined);
  assert.ok(control('域名解析地址族', 'select'), 'ordinary direct DNS family selector is missing');
  assert.equal(control('域名解析地址族', 'select').props.value, '');
  await click();
  const raw = submissions.at(-1);
  assert.equal(raw.inbounds[0].id, 'inbound-1');
  assert.deepEqual(raw.inbounds[0].transport, { Kind: 'raw', Raw: {} });
  assert.equal(raw.inbounds[0].default_outbound_id, raw.outbounds[0].id);
  assert.deepEqual(raw.outbounds[0].freedom, {});

  await open(raw);
  await change('传输方式', 'ws', 'select');
  assert.equal(control('WebSocket 路径').props.value, '/');
  await change('WebSocket 路径', '/ws?ed=2048');
  assert.equal(submit().props.disabled, true);
  await change('WebSocket 路径', path);
  await click();
  const ws = submissions.at(-1);
  assert.deepEqual(ws, { ...raw, inbounds: [{ ...raw.inbounds[0], transport: { Kind: 'ws', WS: { Path: path } } }] });
  if (proofDir) {
    writeFileSync(join(proofDir, 'form-raw-patch.json'), JSON.stringify(raw), { mode: 0o600 });
    writeFileSync(join(proofDir, 'form-ws-patch.json'), JSON.stringify(ws), { mode: 0o600 });
  }

  // A GET of the typed document includes the inactive null arms and WS zero fields.
  const reopened = process.env.XUI_WS_REOPEN_FROM
    ? JSON.parse(readFileSync(process.env.XUI_WS_REOPEN_FROM, 'utf8')).draft.document
    : { ...ws, inbounds: [{ ...ws.inbounds[0], transport: { Kind: 'ws', Raw: null, XHTTP: null, GRPC: null, Hysteria: null,
      WS: { Host: '', Path: path, Headers: null, AcceptProxyProtocol: false, HeartbeatPeriod: 0 } } }] };
  await open(reopened);
  assert.equal(control('传输方式', 'select').props.value, 'ws');
  assert.equal(control('WebSocket 路径').props.value, path);
  await change('传输方式', 'raw', 'select');
  assert.equal(control('WebSocket 路径'), undefined);
  await click();
  assert.equal(submissions.at(-1).inbounds[0].id, raw.inbounds[0].id);
  assert.deepEqual(submissions.at(-1).inbounds[0].transport, { Kind: 'raw', Raw: {} });

  const before = submissions.length;
  await open({ ...reopened, inbounds: [{ ...reopened.inbounds[0], transport: {
    ...reopened.inbounds[0].transport, WS: { ...reopened.inbounds[0].transport.WS, Host: 'unsupported.example.test' },
  } }] });
  assert.match(JSON.stringify(renderer.toJSON()), /超出.*编辑范围/);
  assert.equal(submit(), undefined);
  assert.equal(submissions.length, before);
  console.log('sing-box VLESS form: RAW → WebSocket (initial /), literal path, reload, reverse switch, stable IDs and unsupported Host preserved: PASS');

  // The ordinary transport choice is local until the explicit update. Both
  // text inputs must survive toggling between the supported choices.
  await open(reopened);
  assert.ok(control('传输方式', 'select').findAllByType('option').some(option => option.props.value === 'grpc'), 'ordinary gRPC choice is missing');
  await change('WebSocket 路径', '/ws-pending');
  await change('传输方式', 'grpc', 'select');
  assert.equal(control('gRPC 服务名').props.value, '');
  await change('gRPC 服务名', serviceName);
  await change('传输方式', 'raw', 'select');
  await change('传输方式', 'ws', 'select');
  assert.equal(control('WebSocket 路径').props.value, '/ws-pending');
  await change('传输方式', 'grpc', 'select');
  await change('传输方式', 'grpc', 'select');
  assert.equal(control('gRPC 服务名').props.value, serviceName);
  assert.equal(submissions.length, before);
  await click();
  const grpc = submissions.at(-1);
  assert.deepEqual(grpc, { inbounds: [{ ...reopened.inbounds[0], transport: { Kind: 'grpc', GRPC: { ServiceName: serviceName } } }], outbounds: reopened.outbounds });

  const reopenedGrpc = process.env.XUI_GRPC_REOPEN_FROM
    ? JSON.parse(readFileSync(process.env.XUI_GRPC_REOPEN_FROM, 'utf8')).draft.document
    : { ...grpc, inbounds: [{ ...grpc.inbounds[0], transport: { Kind: 'grpc', Raw: null, XHTTP: null, WS: null, Hysteria: null,
      GRPC: { ServiceName: serviceName, Authority: '', MultiMode: false, IdleTimeout: 0, HealthCheckTimeout: 0,
        PermitWithoutStream: false, InitialWindowsSize: 0, UserAgent: '' } } }] };
  await open(reopenedGrpc);
  assert.equal(control('传输方式', 'select').props.value, 'grpc');
  assert.equal(control('gRPC 服务名').props.value, serviceName);
  assert.equal(control('WebSocket 路径'), undefined);
  await change('gRPC 服务名', '');
  await click();
  const emptyGrpc = submissions.at(-1);
  assert.deepEqual(emptyGrpc, { inbounds: [{ ...reopenedGrpc.inbounds[0], transport: {
    ...reopenedGrpc.inbounds[0].transport, GRPC: { ...reopenedGrpc.inbounds[0].transport.GRPC, ServiceName: '' },
  } }], outbounds: reopenedGrpc.outbounds });
  if (grpcProofDir) {
    writeFileSync(join(grpcProofDir, 'form-raw-patch.json'), JSON.stringify(raw), { mode: 0o600 });
    writeFileSync(join(grpcProofDir, 'form-grpc-patch.json'), JSON.stringify(grpc), { mode: 0o600 });
    writeFileSync(join(grpcProofDir, 'form-empty-grpc-patch.json'), JSON.stringify(emptyGrpc), { mode: 0o600 });
  }
  const reopenedEmpty = process.env.XUI_GRPC_EMPTY_REOPEN_FROM
    ? JSON.parse(readFileSync(process.env.XUI_GRPC_EMPTY_REOPEN_FROM, 'utf8')).draft.document
    : emptyGrpc;
  await open(reopenedEmpty);
  assert.equal(control('gRPC 服务名').props.value, '');
  assert.equal(submit().props.disabled, false);
  await change('传输方式', 'raw', 'select');
  await click();
  assert.deepEqual(submissions.at(-1), { inbounds: [{ ...reopenedEmpty.inbounds[0], transport: { Kind: 'raw', Raw: {} } }], outbounds: reopenedEmpty.outbounds });

  // An existing pair's other saved fields (even a currently unsupported
  // reference/security combination) must not be rewritten by a transport edit.
  const otherFields = { inbounds: [{ ...reopenedGrpc.inbounds[0], default_outbound_id: 'kept-reference',
    security: { Kind: 'tls', TLS: { ServerName: 'kept.example.test' } } }], outbounds: reopenedGrpc.outbounds };
  await open(otherFields);
  assert.match(JSON.stringify(renderer.toJSON()), /安全配置超出.*编辑范围/);
  await change('传输方式', 'ws', 'select');
  await click();
  assert.deepEqual(submissions.at(-1), { inbounds: [{ ...otherFields.inbounds[0], transport: { Kind: 'ws', WS: { Path: '/' } } }], outbounds: otherFields.outbounds });

  const advancedTransport = reopenedGrpc.inbounds[0].transport;
  const beforeUnsupported = submissions.length;
  for (const [key, value] of Object.entries({ Authority: 'advanced.example.test', MultiMode: true, IdleTimeout: 1,
    HealthCheckTimeout: 1, PermitWithoutStream: true, InitialWindowsSize: 1, UserAgent: 'advanced', FutureField: '' })) {
    await open({ ...reopenedGrpc, inbounds: [{ ...reopenedGrpc.inbounds[0], transport: {
      ...advancedTransport, GRPC: { ...advancedTransport.GRPC, [key]: value },
    } }] });
    assert.match(JSON.stringify(renderer.toJSON()), /超出.*编辑范围/, key);
    assert.equal(control('传输方式', 'select'), undefined, key);
    assert.equal(submit(), undefined, key);
  }
  for (const tr of [{ ...advancedTransport, WS: { Path: '/' } }, { ...advancedTransport, FutureArm: null }]) {
    await open({ ...reopenedGrpc, inbounds: [{ ...reopenedGrpc.inbounds[0], transport: tr }] });
    assert.match(JSON.stringify(renderer.toJSON()), /超出.*编辑范围/);
    assert.equal(control('传输方式', 'select'), undefined);
    assert.equal(submit(), undefined);
  }
  for (const savedPath of [process.env.XUI_GRPC_ADVANCED_REOPEN_FROM, process.env.XUI_GRPC_WRONG_ARM_REOPEN_FROM]) {
    if (!savedPath) continue;
    await open(JSON.parse(readFileSync(savedPath, 'utf8')).draft.document);
    assert.match(JSON.stringify(renderer.toJSON()), /超出.*编辑范围/);
    assert.equal(control('传输方式', 'select'), undefined);
    assert.equal(submit(), undefined);
  }
  assert.equal(submissions.length, beforeUnsupported);
  console.log('sing-box VLESS form: exact gRPC service name (including empty), pending WS/gRPC choices, saved-form reload, explicit matching arm switch, unsupported fields/arms preserved: PASS');

  // Separate ordinary RAW/TLS inputs; submit through the real form and keep
  // the original typed carrier and explicit local-update boundary.
  const pairDir = tlsProofDir ?? '/srv/synthetic-w07-tls';
  const manualCert = join(pairDir, 'manual-aster.crt');
  const manualKey = join(pairDir, 'manual-aster.key');
  const boundCert = join(pairDir, 'bound-orchid.crt');
  const boundKey = join(pairDir, 'bound-orchid.key');
  const publicName = 'orchid-2289.example.test';
  await open({ inbounds: [], outbounds: [] });
  await change('入站标签', 'orchid-raw-2289');
  await change('监听 IP', '127.0.0.1');
  await change('监听端口', '31891');
  await change('直接出站标签', 'orchid-direct-2289');
  assert.equal(control('安全方式', 'select').props.value, 'none');
  await click();
  const rawTLSFixture = submissions.at(-1);
  assert.deepEqual(rawTLSFixture.inbounds[0].security, { Kind: 'none' });
  await open(rawTLSFixture);
  const beforeTLS = submissions.length;
  await change('安全方式', 'tls', 'select');
  assert.equal(control('证书文件路径').props.value, '');
  assert.equal(control('私钥文件路径').props.value, '');
  await change('证书文件路径', 'relative.crt');
  await change('私钥文件路径', manualKey);
  assert.equal(submit().props.disabled, true);
  await change('证书文件路径', manualCert);
  await change('传输方式', 'ws', 'select');
  assert.equal(control('安全方式', 'select').props.value, 'tls');
  assert.equal(submit().props.disabled, false);
  await change('传输方式', 'grpc', 'select');
  assert.equal(control('安全方式', 'select').props.value, 'tls');
  assert.equal(submit().props.disabled, false);
  assert.equal(control('私钥文件路径').props.value, manualKey);
  await change('传输方式', 'raw', 'select');
  assert.equal(control('证书文件路径').props.value, manualCert);
  assert.equal(control('私钥文件路径').props.value, manualKey);
  assert.equal(submissions.length, beforeTLS);
  await click();
  const tls = submissions.at(-1);
  assert.deepEqual(tls, { ...rawTLSFixture, inbounds: [{ ...rawTLSFixture.inbounds[0], security: {
    Kind: 'tls', TLS: { Certificates: [{ certificateFile: manualCert, keyFile: manualKey }] },
  } }] });
  if (tlsProofDir) {
    writeFileSync(join(tlsProofDir, 'form-raw-patch.json'), JSON.stringify(rawTLSFixture), { mode: 0o600 });
    writeFileSync(join(tlsProofDir, 'form-tls-patch.json'), JSON.stringify(tls), { mode: 0o600 });
  }
  await open({ inbounds: [], outbounds: [] });
  await change('入站标签', 'orchid-raw-2289');
  await change('监听 IP', '127.0.0.1');
  await change('监听端口', '31891');
  await change('直接出站标签', 'orchid-direct-2289');
  await change('安全方式', 'tls', 'select');
  await change('证书文件路径', manualCert);
  await change('私钥文件路径', manualKey);
  await click();
  assert.deepEqual(submissions.at(-1), tls, 'direct new ordinary TLS and explicit edit use the same typed carrier');

  // Reopen the actual same-database GET from the Go proof if supplied.
  const bound = process.env.XUI_TLS_REOPEN_FROM
    ? JSON.parse(readFileSync(process.env.XUI_TLS_REOPEN_FROM, 'utf8')).draft.document
    : { ...tls, inbounds: [{ ...tls.inbounds[0], advertised_address: publicName, security: { Kind: 'tls', Reality: null, TLS: {
      ServerName: publicName, ALPN: null, MinVersion: '', MaxVersion: '', CipherSuites: '', AllowInsecure: false, Fingerprint: '', RejectUnknownSNI: false,
      DisableSystemRoot: false, EnableSessionResumption: false, CurvePreferences: [], PinnedPeerCertSHA256: '', VerifyPeerCertByName: '', ECHServerKeys: '', ECHConfigList: '',
      Certificates: [{ certificateFile: boundCert, keyFile: boundKey, usage: 'encipherment', ocspStapling: 0, oneTimeLoading: false, buildChain: false }],
    } } }] };
  await open(bound);
  assert.equal(control('传输方式', 'select').props.value, 'raw');
  assert.equal(control('安全方式', 'select').props.value, 'tls');
  assert.equal(control('证书文件路径').props.value, boundCert);
  assert.equal(control('私钥文件路径').props.value, boundKey);
  await change('证书文件路径', boundCert + '.next');
  await click();
  assert.deepEqual(submissions.at(-1), { inbounds: [{ ...bound.inbounds[0], security: { ...bound.inbounds[0].security, TLS: {
    ...bound.inbounds[0].security.TLS, Certificates: [{ ...bound.inbounds[0].security.TLS.Certificates[0], certificateFile: boundCert + '.next' }],
  } } }], outbounds: bound.outbounds });
  assert.equal(submissions.at(-1).inbounds[0].advertised_address, publicName);
  assert.equal(submissions.at(-1).inbounds[0].security.TLS.ServerName, publicName);

  await open(bound);
  await change('传输方式', 'ws', 'select');
  assert.equal(submit().props.disabled, false);
  await change('安全方式', 'none', 'select');
  await click();
  assert.deepEqual(submissions.at(-1).inbounds[0].security, { Kind: 'none' });
  assert.deepEqual(submissions.at(-1).inbounds[0].transport, { Kind: 'ws', WS: { Path: '/' } });

  const ordinaryTLS = bound.inbounds[0].security;
  for (const security of [
    { ...ordinaryTLS, Reality: {} },
    { ...ordinaryTLS, TLS: { ...ordinaryTLS.TLS, ALPN: ['h2'] } },
    { ...ordinaryTLS, TLS: { ...ordinaryTLS.TLS, FutureTLS: '' } },
    { ...ordinaryTLS, TLS: { ...ordinaryTLS.TLS, Certificates: [...ordinaryTLS.TLS.Certificates, ordinaryTLS.TLS.Certificates[0]] } },
    { ...ordinaryTLS, TLS: { ...ordinaryTLS.TLS, Certificates: [{ ...ordinaryTLS.TLS.Certificates[0], usage: 'verify' }] } },
    { ...ordinaryTLS, TLS: { ...ordinaryTLS.TLS, Certificates: [{ ...ordinaryTLS.TLS.Certificates[0], oneTimeLoading: true }] } },
  ]) {
    const unsupported = { inbounds: [{ ...bound.inbounds[0], security }], outbounds: bound.outbounds };
    await open(unsupported);
    assert.match(JSON.stringify(renderer.toJSON()), /安全配置超出.*编辑范围/);
    assert.equal(control('安全方式', 'select'), undefined);
    await change('入站标签', 'explicit-tag-change');
    await click();
    assert.deepEqual(submissions.at(-1).inbounds[0], { ...unsupported.inbounds[0], tag: 'explicit-tag-change' });
  }
  console.log('sing-box RAW TLS form: explicit None/TLS, exact absolute pair, no automatic downgrade, same-node metadata and unsupported safety fields preserved: PASS');

  // Use the same real local-submit seam for the direct DNS choices. These
  // submissions are also inputs to the production HTTP/SQLite proof.
  const saveDirectFixture = (name, submitted) => {
    if (directProofDir) writeFileSync(join(directProofDir, `form-${name}-patch.json`), JSON.stringify(submitted), { mode: 0o600 });
  };
  await open({ inbounds: [], outbounds: [] });
  await change('入站标签', 'w2294-in');
  await change('监听 IP', '127.0.0.1');
  await change('监听端口', '38441');
  await change('直接出站标签', 'w2294-direct');
  const selectFamily = () => control('域名解析地址族', 'select');
  assert.deepEqual(selectFamily().findAllByType('option').map(option => [option.props.value, option.children.join('')]), [
    ['', '默认（节点系统解析，原行为）'], ['ipv4_only', '仅 IPv4（查询 A）'], ['ipv6_only', '仅 IPv6（查询 AAAA）'],
    ['prefer_ipv4', '优先 IPv4（查询两族）'], ['prefer_ipv6', '优先 IPv6（查询两族）'],
  ]);
  const help = JSON.stringify(renderer.toJSON());
  assert.match(help, /节点.*系统 DNS/);
  assert.match(help, /仅.*另一族/);
  assert.match(help, /优先.*另一.*族/);
  assert.match(help, /IP.*不.*换族/);
  assert.match(help, /校验.*不代表.*应用/);
  await click();
  const unsetDirect = submissions.at(-1);
  assert.deepEqual(unsetDirect.outbounds[0].freedom, {});
  saveDirectFixture('unset', unsetDirect);
  await open(unsetDirect);
  for (const strategy of ['ipv4_only', 'ipv6_only', 'prefer_ipv4', 'prefer_ipv6']) {
    const beforeChoice = submissions.length;
    await change('域名解析地址族', strategy, 'select');
    assert.equal(submissions.length, beforeChoice, 'select is local until explicit update');
    await click();
    const selected = submissions.at(-1);
    assert.deepEqual(selected, { ...unsetDirect, outbounds: [{ ...unsetDirect.outbounds[0], freedom: { domain_strategy: strategy } }] });
    saveDirectFixture(strategy, selected);
    await open(selected);
    assert.equal(selectFamily().props.value, strategy, 'reopen keeps exact selected strategy');
  }
  // Clear just the strategy, not the direct outbound or its default reference.
  await change('域名解析地址族', '', 'select');
  await click();
  assert.deepEqual(submissions.at(-1), unsetDirect);
  saveDirectFixture('cleared', submissions.at(-1));

  const unsupportedDirect = {
    inbounds: [{ ...unsetDirect.inbounds[0], advertised_address: 'kept.example.test' }],
    outbounds: [{ ...unsetDirect.outbounds[0], freedom: { redirect: 'kept:1796', domain_strategy: 'UseIPv4' }, send_through: '127.0.0.10' }],
  };
  await open(unsupportedDirect);
  assert.equal(selectFamily().props.value, 'UseIPv4');
  const unsupportedOption = selectFamily().findAllByType('option').find(option => option.props.value === 'UseIPv4');
  assert.ok(unsupportedOption?.props.disabled);
  assert.match(unsupportedOption.children.join(''), /不支持.*UseIPv4/);
  await click();
  assert.deepEqual(submissions.at(-1), unsupportedDirect, 'untouched unsupported value is preserved');
  await change('域名解析地址族', 'prefer_ipv6', 'select');
  await click();
  assert.deepEqual(submissions.at(-1), { ...unsupportedDirect, outbounds: [{ ...unsupportedDirect.outbounds[0],
    freedom: { redirect: 'kept:1796', domain_strategy: 'prefer_ipv6' } }] });
  await open(submissions.at(-1));
  await change('域名解析地址族', '', 'select');
  await click();
  assert.deepEqual(submissions.at(-1), { ...unsupportedDirect, outbounds: [{ ...unsupportedDirect.outbounds[0], freedom: { redirect: 'kept:1796' } }] });

  const advancedShape = { ...unsetDirect, outbounds: [{ ...unsetDirect.outbounds[0], freedom: null }] };
  await open(advancedShape);
  assert.equal(selectFamily(), undefined);
  assert.match(JSON.stringify(renderer.toJSON()), /直接出站.*原值保留/);
  await click();
  assert.deepEqual(submissions.at(-1), advancedShape);

  for (const [file, expected] of [[process.env.XUI_DIRECT_REOPEN_FROM, 'prefer_ipv6'], [process.env.XUI_DIRECT_UNKNOWN_REOPEN_FROM, 'UseIPv4']]) {
    if (!file) continue;
    const saved = JSON.parse(readFileSync(file, 'utf8')).draft.document;
    await open(saved);
    assert.equal(selectFamily().props.value, expected);
    await click();
    assert.deepEqual(submissions.at(-1), { inbounds: saved.inbounds, outbounds: saved.outbounds }, 'HTTP GET reopened and resubmitted without modifying other fields');
  }
  console.log('sing-box direct DNS: exact four choices, default unset, explicit local submit/clear, unsupported/other saved fields preserved: PASS');

  // One source IP uses the same ordinary form and local submission as the
  // existing direct DNS setting. Retain actual form output for the HTTP proof.
  const saveSourceFixture = (name, submitted) => {
    if (sourceProofDir) writeFileSync(join(sourceProofDir, `form-${name}-patch.json`), JSON.stringify(submitted), { mode: 0o600 });
  };
  const sourceLabel = '出站源 IP（本节点）';
  const sourceIP = () => control(sourceLabel);
  await open({ inbounds: [], outbounds: [] });
  await change('入站标签', 'w2295-src-in');
  await change('监听 IP', '127.0.0.1');
  await change('监听端口', '39495');
  await change('直接出站标签', 'w2295-src-direct');
  assert.ok(sourceIP(), 'ordinary direct source IP input is missing');
  assert.equal(sourceIP().props.value, '');
  const sourceHelp = JSON.stringify(renderer.toJSON());
  assert.match(sourceHelp, /所选节点.*本地 IP/);
  assert.match(sourceHelp, /不是中心/);
  assert.match(sourceHelp, /留空.*系统/);
  assert.match(sourceHelp, /同.*地址族.*另一族.*系统/);
  assert.match(sourceHelp, /域名解析.*独立/);
  assert.match(sourceHelp, /保存或.*校验.*不.*地址归属.*实际连接.*NAT/);
  await click();
  const unsetSource = submissions.at(-1);
  assert.ok(!Object.hasOwn(unsetSource.outbounds[0], 'send_through'));
  saveSourceFixture('unset', unsetSource);
  await open(unsetSource);
  for (const [name, source] of [['bound-v4', '192.0.2.53'], ['bound-v6', '2001:0DB8:2295:7:0:0:0:53'], ['missing-v4', '192.0.2.207']]) {
    const beforeInput = submissions.length;
    await change(sourceLabel, source);
    assert.equal(submissions.length, beforeInput, 'source input stays local until explicit update');
    await click();
    const selected = submissions.at(-1);
    assert.deepEqual(selected, { ...unsetSource, outbounds: [{ ...unsetSource.outbounds[0], send_through: source }] });
    saveSourceFixture(name, selected);
    await open(selected);
    assert.equal(sourceIP().props.value, source, 'reopen keeps the exact source text');
    await click();
    assert.deepEqual(submissions.at(-1), selected, 'untouched source and other fields are preserved');
  }
  const missingSource = submissions.at(-1);
  for (const [name, strategy] of [['missing-v4-only', 'ipv4_only'], ['missing-v4-prefer', 'prefer_ipv4']]) {
    await change('域名解析地址族', strategy, 'select');
    await click();
    const selected = submissions.at(-1);
    assert.deepEqual(selected, { ...missingSource, outbounds: [{ ...missingSource.outbounds[0], freedom: { domain_strategy: strategy } }] });
    saveSourceFixture(name, selected);
    await open(selected);
    assert.equal(sourceIP().props.value, '192.0.2.207');
    assert.equal(selectFamily().props.value, strategy);
  }
  await change(sourceLabel, '');
  await change('域名解析地址族', '', 'select');
  await click();
  assert.deepEqual(submissions.at(-1), unsetSource, 'explicit clear deletes only the source and selected resolver keys');
  saveSourceFixture('cleared', submissions.at(-1));

  const advancedSource = {
    inbounds: [{ ...unsetSource.inbounds[0], advertised_address: 'source-kept.example.test' }],
    outbounds: [{ ...unsetSource.outbounds[0], freedom: { redirect: 'keep:39498', domain_strategy: 'prefer_ipv6' }, send_through: '192.0.2.53 ' }],
  };
  await open(advancedSource);
  assert.equal(sourceIP().props.value, '192.0.2.53 ', 'unsupported string is visible without trimming');
  await click();
  assert.deepEqual(submissions.at(-1), advancedSource);
  await change(sourceLabel, '2001:db8:2295:7::99');
  await click();
  assert.deepEqual(submissions.at(-1), { ...advancedSource, outbounds: [{ ...advancedSource.outbounds[0], send_through: '2001:db8:2295:7::99' }] });
  await open(submissions.at(-1));
  await change(sourceLabel, '');
  await click();
  const { send_through: ignored, ...withoutSource } = advancedSource.outbounds[0];
  assert.deepEqual(submissions.at(-1), { ...advancedSource, outbounds: [withoutSource] });

  const emptyKey = { ...unsetSource, outbounds: [{ ...unsetSource.outbounds[0], send_through: '' }] };
  await open(emptyKey);
  await click();
  assert.deepEqual(submissions.at(-1), emptyKey, 'untouched explicit empty string is not rewritten');
  await change(sourceLabel, '192.0.2.53');
  await change(sourceLabel, '');
  await click();
  assert.deepEqual(submissions.at(-1), unsetSource, 'a source explicitly edited back to empty removes the key');

  for (const shape of [null, { ip: '192.0.2.53' }, ['192.0.2.53'], 17, false]) {
    const advanced = { ...unsetSource, outbounds: [{ ...unsetSource.outbounds[0], send_through: shape }] };
    await open(advanced);
    assert.equal(sourceIP(), undefined);
    assert.match(JSON.stringify(renderer.toJSON()), /源 IP.*原值保留.*高级 JSON/);
    await change('直接出站标签', 'w2295-local-tag');
    await click();
    assert.deepEqual(submissions.at(-1), { ...advanced, outbounds: [{ ...advanced.outbounds[0], tag: 'w2295-local-tag' }] });
  }
  await open(unsetSource);
  assert.equal(sourceIP().props.value, '', 'new/reopened draft does not inherit source state');
  for (const [file, expected] of [[process.env.XUI_SOURCE_BIND_REOPEN_FROM, '2001:0DB8:2295:7:0:0:0:53'], [process.env.XUI_SOURCE_BIND_UNKNOWN_REOPEN_FROM, '192.0.2.53 ']]) {
    if (!file) continue;
    const saved = JSON.parse(readFileSync(file, 'utf8')).data.draft.document;
    await open(saved);
    assert.equal(sourceIP().props.value, expected);
    await click();
    assert.deepEqual(submissions.at(-1), { inbounds: saved.inbounds, outbounds: saved.outbounds }, 'actual HTTP GET reopened and submitted without other changes');
  }
  console.log('sing-box direct source IP: local explicit set/clear, exact string reopen, unsupported shapes preserved, DNS independent: PASS');
  }
} finally {
  if (renderer) await act(async () => renderer.unmount());
  await vite.close();
}
