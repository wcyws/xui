import assert from 'node:assert/strict';
import { fileURLToPath } from 'node:url';
import React from 'react';
import { act, create } from 'react-test-renderer';
import { parse, stringify } from 'lossless-json';
import { createServer } from 'vite';

const vite = await createServer({ root: fileURLToPath(new URL('..', import.meta.url)),
  server: { middlewareMode: true }, optimizeDeps: { noDiscovery: true, include: [] }, appType: 'custom' });
let renderer;
try {
  globalThis.IS_REACT_ACT_ENVIRONMENT = true;
  const { InboundBasicEditor } = await vite.ssrLoadModule('/src/features/xray/InboundBasicEditor.tsx');
  const input = `[
    {"id":" inbound/opaque ? ","tag":"vless-original","protocol":"vless","port":0,
      "default_outbound_id":" missing/outbound ","protocol_config":{"huge":9007199254740993123,"decimal":2.370,"flag":false,"nil":null},
      "transport":{"Kind":"ws","WS":{"Headers":{"Keep":"original"}}},"security":{"Kind":"none","TLS":null},
      "sockopt":{"mark":0},"final_mask":{"quicParams":null},"xmux":{"hKeepAlivePeriod":0},
      "profile_refs":[{"profile_id":"missing-profile"}],"ui_only_fields":{"label":"kept"}},
    {"id":"hy2","tag":"hy2-original","protocol":"hysteria2","port":8443,"listen":null,"default_outbound_id":null,
      "protocol_config":{"version":2,"nil":null}},
    {"id":"other","tag":"other","protocol":"other","port":12}
  ]`;
  const outbounds = '[{"id":" direct/opaque ? ","tag":"actual-direct","protocol":"freedom"},{"id":"block","tag":"actual-block","protocol":"blackhole"}]';
  let props = { inboundsText: input, outboundsText: outbounds, disabled: false,
    onSubmit: (text) => submissions.push(text) };
  const submissions = [];
  await act(async () => { renderer = create(React.createElement(InboundBasicEditor, props)); });
  const markup = () => JSON.stringify(renderer.toJSON());
  const control = (label) => renderer.root.find((entry) => ['input', 'select'].includes(entry.type) && entry.props['aria-label'] === label);
  const button = (label) => renderer.root.findAllByType('button').find((entry) => entry.children.includes(label));
  const change = async (label, value) => { await act(async () => { control(label).props.onChange({ target: { value } }); }); };
  const click = async (label) => { assert.equal(button(label).props.disabled ?? false, false); await act(async () => { button(label).props.onClick(); }); };
  const open = async (index) => { await change('Existing local inbound', String(index)); await click('Edit inbound basic fields'); };
  const update = async (patch) => { props = { ...props, ...patch }; await act(async () => { renderer.update(React.createElement(InboundBasicEditor, props)); }); };
  const dialog = () => renderer.root.findAll((entry) => entry.props.role === 'dialog');
  // Original Basic is the public seam: one Submit carries both field groups.
  await open(0);
  await change('Inbound tag', 'common-submit');
  await change('Inbound listen', '127.0.0.3');
  await change('Inbound port', '2443');
  await change('Inbound default outbound', '0');
  await change('decryption action', 'set');
  await change('decryption value', ' synthetic-decryption ');
  assert.equal(control('decryption value').props.type, 'password');
  await change('flow action', 'set');
  await change('flow value', 'xtls-rprx-vision');
  await change('Inbound transport', 'grpc');
  await change('Inbound security', 'tls');
  assert.match(markup(), /ws → grpc/);
  assert.match(markup(), /none → tls/);
  assert.match(markup(), /clear.*parameters.*complete.*existing.*forms.*not saved/i);
  assert.equal(submissions.length, 0);
  await click('Submit to local Draft');
  const together = parse(input);
  Object.assign(together[0], { tag: 'common-submit', listen: '127.0.0.3', port: 2443, default_outbound_id: ' direct/opaque ? ' });
  Object.assign(together[0].protocol_config, { decryption: ' synthetic-decryption ', flow: 'xtls-rprx-vision' });
  together[0].transport = { Kind: 'grpc', GRPC: {} };
  together[0].security = { Kind: 'tls', TLS: {} };
  assert.equal(stringify(parse(submissions.at(-1))), stringify(together));
  await open(0);
  await change('flow action', 'unset'); // absent Unset is a byte-exact no-op
  await click('Submit to local Draft');
  assert.equal(submissions.at(-1), input);
  await open(0);
  await change('decryption action', 'set');
  await change('decryption value', 'cancelled-protocol');
  const beforeCancel = submissions.length;
  await click('Cancel basic edit');
  assert.equal(submissions.length, beforeCancel);
  const unusual = input.replace('"huge":9007199254740993123', '"decryption":null,"flow":9007199254740993124,"huge":9007199254740993123');
  await update({ inboundsText: unusual });
  await open(0);
  await click('Submit to local Draft');
  assert.equal(submissions.at(-1), unusual); // Keep retains invalid/unknown original values
  await open(0);
  await change('decryption action', 'set');
  await change('decryption value', '');
  await change('flow action', 'set');
  await change('flow value', '  unknown-flow  ');
  await change('flow action', 'keep');
  await change('flow action', 'set');
  assert.equal(control('flow value').props.value, '  unknown-flow  ');
  await click('Submit to local Draft');
  const replaced = parse(unusual); Object.assign(replaced[0].protocol_config, { decryption: '', flow: '  unknown-flow  ' });
  assert.equal(stringify(parse(submissions.at(-1))), stringify(replaced));
  const storedStrings = stringify(replaced, null, 2);
  await update({ inboundsText: storedStrings });
  await open(0);
  await change('decryption action', 'set');
  await change('flow action', 'set');
  await click('Submit to local Draft');
  assert.equal(submissions.at(-1), storedStrings); // explicit same strings do not reformat
  await open(0);
  await change('flow action', 'unset');
  await click('Submit to local Draft');
  delete replaced[0].protocol_config.flow;
  assert.equal(stringify(parse(submissions.at(-1))), stringify(replaced));
  const secretInput = storedStrings.replace('"decryption": ""', '"decryption": "synthetic-stored-decryption"');
  await update({ inboundsText: secretInput });
  await open(0);
  assert.doesNotMatch(markup(), /synthetic-stored-decryption/);
  assert.match(markup(), /stored value \(hidden\)/);
  await change('decryption action', 'set');
  assert.equal(control('decryption value').props.value, 'synthetic-stored-decryption');
  assert.equal(control('decryption value').props.type, 'password');
  await click('Cancel basic edit');
  for (const shape of ['absent', 'null', '[]', '9007199254740993125', '"original"']) {
    const rows = parse(input); delete rows[0].protocol_config;
    const text = shape === 'absent' ? stringify(rows) : stringify(rows).replace('"port":0', `"port":0,"protocol_config":${shape}`);
    await update({ inboundsText: text }); await open(0);
    assert.match(markup(), /Protocol parameters are not editable/);
    assert.equal(renderer.root.findAll(e => e.props['aria-label'] === 'decryption action').length, 0);
    await change('Inbound tag', 'basic-still-works'); await click('Submit to local Draft');
    const expected = parse(text); expected[0].tag = 'basic-still-works';
    assert.equal(stringify(parse(submissions.at(-1))), stringify(expected));
  }
  await update({ inboundsText: input }); await open(1);
  assert.equal(renderer.root.findAll(e => e.props['aria-label'] === 'flow action').length, 0);
  await click('Cancel basic edit');
  submissions.length = 0;
  assert.equal(control('Existing local inbound').findAllByType('option').length, 3);
  assert.match(markup(), /inbound\/opaque|hysteria2/);
  await open(0);
  assert.match(markup(), /missing from local outbounds/);
  assert.equal(control('Inbound default outbound').props.value, 'missing');
  assert.equal(control('Inbound listen').props.value, '');
  await click('Submit to local Draft');
  assert.equal(submissions.at(-1), input); // No-op retains even formatting and absent fields.
  await open(0);
  await change('Inbound tag', 'cancelled');
  await click('Cancel basic edit');
  assert.equal(submissions.length, 1);
  await open(0);
  await change('Inbound tag', ' tag stays spaced ');
  await click('Submit to local Draft'); // Unedited port=0 and dangling default are backend concerns.
  const expected = parse(input); expected[0].tag = ' tag stays spaced ';
  assert.equal(stringify(parse(submissions.at(-1))), stringify(expected));
  assert.equal(Object.hasOwn(parse(submissions.at(-1))[0], 'listen'), false);
  assert.match(submissions.at(-1), /9007199254740993123|2\.370/);
  await open(0);
  for (const invalid of ['0', '65536', '1.5', '', '-1']) {
    // '0' is unchanged and therefore valid; other edits must be bounded integers.
    await change('Inbound port', invalid);
    assert.equal(button('Submit to local Draft').props.disabled, invalid !== '0');
  }
  await change('Inbound port', '443');
  await change('Inbound listen', '127.0.0.2');
  await change('Inbound tag', 'new-tag');
  await change('Inbound default outbound', '0');
  await click('Submit to local Draft');
  const changed = parse(input); Object.assign(changed[0], { tag: 'new-tag', port: 443, listen: '127.0.0.2', default_outbound_id: ' direct/opaque ? ' });
  assert.equal(stringify(parse(submissions.at(-1))), stringify(changed));
  await open(1);
  await click('Submit to local Draft');
  assert.equal(submissions.at(-1), input); // explicit null remains null on untouched fields.
  await open(1);
  await change('Inbound port', '9443');
  await click('Submit to local Draft');
  const hy2 = parse(submissions.at(-1));
  assert.equal(hy2[1].listen, null); assert.equal(hy2[1].default_outbound_id, null);
  assert.equal(stringify(hy2[0]), stringify(parse(input)[0]));
  await open(0);
  await change('Inbound default outbound', '');
  await click('Submit to local Draft');
  assert.equal(parse(submissions.at(-1))[0].default_outbound_id, '');

  await open(0);
  await change('Inbound tag', 'stale');
  await change('Existing local inbound', '1');
  assert.equal(dialog().length, 0);
  for (const patch of [{ inboundsText: input + ' ' }, { outboundsText: outbounds + ' ' }, { disabled: true }]) {
    await update({ inboundsText: input, outboundsText: outbounds, disabled: false });
    await open(0); await update(patch); assert.equal(dialog().length, 0);
  }
  const before = submissions.length;
  for (const patch of [ { inboundsText: '{' }, { inboundsText: '{}' },
    { inboundsText: '[{"id":"x","tag":"x","protocol":"vless","port":"443"}]' },
    { inboundsText: '[{"id":"x","tag":"x","protocol":"vless","port":443,"listen":{}}]' },
    { outboundsText: '{' }, { outboundsText: 'null' }, { outboundsText: '[{"tag":"missing-id","protocol":"freedom"}]' } ]) {
    await update({ inboundsText: input, outboundsText: outbounds, disabled: false, ...patch });
    assert.match(markup(), /Cannot edit basic fields/);
    assert.equal(control('Existing local inbound').props.disabled, true);
    assert.equal(button('Edit inbound basic fields').props.disabled, true);
  }
  assert.equal(submissions.length, before);
  console.log('InboundBasicEditor public interactions: PASS (lossless two-P0 edits, no-op/cancel, real ID choices, invalid JSON/shape and stale form isolation)');
} finally {
  if (renderer) await act(async () => renderer.unmount());
  delete globalThis.IS_REACT_ACT_ENVIRONMENT;
  await vite.close();
}
