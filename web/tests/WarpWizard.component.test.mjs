import assert from 'node:assert/strict';
import { fileURLToPath } from 'node:url';
import { createServer } from 'vite';
import { parse, stringify } from 'lossless-json';
import React from 'react';
import { act, create } from 'react-test-renderer';

const vite = await createServer({ root: fileURLToPath(new URL('..', import.meta.url)),
  server: { middlewareMode: true }, optimizeDeps: { noDiscovery: true, include: [] }, appType: 'custom' });
let renderer;
const originalDocument = globalThis.document;
const originalCreateURL = URL.createObjectURL, originalRevokeURL = URL.revokeObjectURL;
try {
  const { appendWARPOutbound } = await vite.ssrLoadModule('/src/features/xray/warpFields.ts');
  const input = '[{"id":"outbound-1","tag":"kept","protocol":"wireguard","wireguard":{"private_key":"kept","mtu":1.00e+3},"unknown":9007199254740993123},{"id":"outbound-3","tag":"other","protocol":"freedom","freedom":{}}]';
  const prepared = { private_key: 'same-response', addresses: ['172.16.0.8/32'],
    peers: [{ public_key: 'response-peer', endpoint: 'response.example:2408' }],
    reserved: 'AQID', mtu: 1420, no_kernel_tun: true, domain_strategy: 'ForceIPv4v6' };
  const output = appendWARPOutbound(input, ' explicit tag ', prepared);
  const rows = parse(output);
  assert.deepEqual(rows.slice(0, 2), parse(input));
  assert.equal(rows[2].id, 'outbound-2'); assert.equal(rows[2].tag, ' explicit tag ');
  assert.equal(rows[2].protocol, 'wireguard');
  assert.equal(stringify(rows[2].wireguard), stringify(prepared));
  assert.ok(output.includes('9007199254740993123') && output.includes('1.00e+3'));
  assert.deepEqual(Object.keys(rows[2]), ['id', 'tag', 'protocol', 'wireguard']);
  globalThis.IS_REACT_ACT_ENVIRONMENT = true;
  const { WarpWizard } = await vite.ssrLoadModule('/src/features/xray/WarpWizard.tsx');
  const account = { device_id: 'secret-device', access_token: 'secret-token', private_key: 'same-response', license_key: '', client_id: 'AQID' };
  const value = { account, wireguard: prepared };
  let deferred = false, failure = false;
  const requests = [], submitted = [], busy = [];
  const prepare = (source, input, signal) => {
    const outcome = () => failure ? { ok: false, error: { phase: 'backend', cause: 'response', message: 'WARP import: http (HTTP 403)', code: 'UNAVAILABLE', requestId: 'failed-import' } } : { ok: true, value };
    if (deferred) return new Promise(resolve => requests.push({ source, input, signal, resolve: () => resolve(outcome()) }));
    requests.push({ source, input, signal }); return Promise.resolve(outcome());
  };
  const client = { generateWARPParameters: signal => prepare('generate', null, signal), importWARPParameters: (input, signal) => prepare('import', input, signal) };
  let props = { client, outboundsText: input, disabled: false, onSubmit: text => submitted.push(text), onPending: state => busy.push(state) };
  await act(async () => { renderer = create(React.createElement(WarpWizard, props)); });
  const root = () => renderer.root;
  const button = name => root().findAllByType('button').find(row => row.children.includes(name));
  const control = label => root().find(row => ['input', 'select'].includes(row.type) && row.props['aria-label'] === label);
  const click = async name => { assert.equal(button(name).props.disabled ?? false, false, name); await act(async () => { button(name).props.onClick(); }); };
  const change = async (label, next) => { await act(async () => control(label).props.onChange({ target: { value: next } })); };
  const update = async patch => { props = { ...props, ...patch }; await act(async () => renderer.update(React.createElement(WarpWizard, props))); };
  const open = () => click('Prepare WARP outbound');
  const markup = () => JSON.stringify(renderer.toJSON());
  await open(); await click('Generate WARP parameters');
  assert.equal(submitted.length, 0); assert.ok(!markup().includes('secret-token') && !markup().includes('secret-device') && !markup().includes('same-response'));
  let downloaded, clicked = false, revoked;
  URL.createObjectURL = blob => { downloaded = blob; return 'blob:warp-original'; };
  URL.revokeObjectURL = url => { revoked = url; };
  globalThis.document = { createElement: name => { assert.equal(name, 'a'); return { click() { clicked = true; } }; } };
  await click('Download WARP account original');
  assert.equal(clicked, true); assert.equal(revoked, 'blob:warp-original'); assert.deepEqual(JSON.parse(await downloaded.text()), account);
  await change('WARP outbound tag', ' authored warp '); await click('Add WARP to local Draft');
  assert.equal(parse(submitted[0])[2].tag, ' authored warp '); assert.equal(submitted.length, 1);

  await open(); await change('WARP account source', 'import');
  for (const [key, raw] of Object.entries({ device_id: ' device ', access_token: ' token ', private_key: ' private ' })) await change('WARP '+key, raw);
  assert.equal(control('WARP access_token').props.type, 'password'); assert.equal(control('WARP private_key').props.type, 'password');
  failure = true; await click('Import WARP parameters');
  assert.deepEqual(requests.at(-1).input, { device_id: ' device ', access_token: ' token ', private_key: ' private ' });
  assert.equal(control('WARP access_token').props.value, ' token '); assert.ok(markup().includes('failed-import'));
  assert.equal(submitted.length, 1); await click('Cancel WARP preparation'); failure = false;

  deferred = true;
  for (const invalidation of ['cancel', 'source', 'input', 'text', 'disabled', 'api']) {
    await update({ client, outboundsText: input, disabled: false }); await open();
    await change('WARP account source', invalidation === 'input' ? 'import' : 'generate');
    if (invalidation === 'input') {
      for (const key of ['device_id', 'access_token', 'private_key']) await change('WARP '+key, 'original');
      await click('Import WARP parameters');
    } else await click('Generate WARP parameters');
    const request = requests.at(-1);
    if (invalidation === 'cancel') await click('Cancel WARP preparation');
    if (invalidation === 'source') await change('WARP account source', 'import');
    if (invalidation === 'input') await change('WARP device_id', 'changed');
    if (invalidation === 'text') { await update({ outboundsText: input+' ' }); await update({ outboundsText: input }); }
    if (invalidation === 'disabled') { await update({ disabled: true }); await update({ disabled: false }); }
    if (invalidation === 'api') { await update({ client: { ...client } }); await update({ client }); }
    assert.equal(request.signal.aborted, true, invalidation);
    await act(async () => request.resolve()); assert.equal(submitted.length, 1);
    assert.equal(button('Add WARP to local Draft'), undefined);
    if (button('Cancel WARP preparation')) await click('Cancel WARP preparation');
  }
  await open(); await change('WARP account source', 'generate'); await click('Generate WARP parameters');
  const outstanding = requests.at(-1);
  await act(async () => renderer.unmount()); renderer = null;
  assert.equal(outstanding.signal.aborted, true); await act(async () => outstanding.resolve());
  assert.equal(busy.at(-1), false); assert.ok(busy.includes(true));
  console.log('WARP public component/mapping: PASS (same-response download, explicit local Add, exact import/error retention, cancel/input/source/text/API/pending/unmount guards and lossless original values)');
} finally {
  if (renderer) await act(async () => renderer.unmount());
  globalThis.document = originalDocument;
  URL.createObjectURL = originalCreateURL; URL.revokeObjectURL = originalRevokeURL;
  delete globalThis.IS_REACT_ACT_ENVIRONMENT;
  await vite.close();
}
