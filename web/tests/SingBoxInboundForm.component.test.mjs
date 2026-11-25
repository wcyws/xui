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

  await change('入站标签', 'w07-vless');
  await change('监听 IP', '127.0.0.1');
  await change('监听端口', '29281');
  await change('直接出站标签', 'w07-direct');
  assert.equal(control('传输方式', 'select').props.value, 'raw');
  assert.equal(control('WebSocket 路径'), undefined);
  await click();
  const raw = submissions.at(-1);
  assert.equal(raw.inbounds[0].id, 'inbound-1');
  assert.deepEqual(raw.inbounds[0].transport, { Kind: 'raw', Raw: {} });
  assert.equal(raw.inbounds[0].default_outbound_id, raw.outbounds[0].id);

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
} finally {
  if (renderer) await act(async () => renderer.unmount());
  await vite.close();
}
