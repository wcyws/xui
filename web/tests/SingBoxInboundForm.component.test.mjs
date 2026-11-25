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
const path = '/ws-w07/edge+A;v=2';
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
} finally {
  if (renderer) await act(async () => renderer.unmount());
  await vite.close();
}
