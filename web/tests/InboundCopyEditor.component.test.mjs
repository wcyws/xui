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
  const { InboundCopyEditor } = await vite.ssrLoadModule('/src/features/xray/InboundCopyEditor.tsx');
  const rows = parse(`[${['vless','hysteria2'].map((protocol, i) => `{
    "id":"source-${i}","tag":"source-${protocol}","protocol":"${protocol}","port":443,
    "listen":null,"default_outbound_id":"kept-route","profile_refs":[],
    "protocol_config":{"decryption":"private-kept","flow":null,"version":2},
    "transport":{"Kind":"raw","Raw":{},"XHTTP":{"Path":"/kept","opaque":1.20e+30},"WS":null,"GRPC":{},"Hysteria":{"Version":2}},
    "security":{"Kind":"reality","TLS":{"Certificates":[{"keyFile":"first"},{"keyFile":"second"}]},"Reality":{"PrivateKey":"private-kept","ShortIDs":["bb","aa"]}},
    "sockopt":{"tcpFastOpen":false,"happyEyeballs":{"tryDelayMs":18446744073709551615}},
    "final_mask":{"udp":[{"type":"opaque","settings":{"null":null,"big":9007199254740993123}}]},
    "xmux":null,"unknown":false}`).join(',')},
    {"id":"inbound-1","tag":"other","protocol":"unknown"},
    {"id":"inbound-3","tag":"other-3","protocol":"unknown"}]`);
  const text = stringify(rows, null, 2), submissions = [];
  let props = { inboundsText: text, disabled: false, onSubmit: value => submissions.push(value) };
  await act(async () => { renderer = create(React.createElement(InboundCopyEditor, props)); });
  const control = label => renderer.root.find(e => ['input','select'].includes(e.type) && e.props['aria-label'] === label);
  const button = label => renderer.root.findAllByType('button').find(e => e.children.join('') === label);
  const change = async (label, value) => act(async () => control(label).props.onChange({ target: { value } }));
  const click = async label => act(async () => button(label).props.onClick());
  const update = async patch => { props = { ...props, ...patch }; await act(async () => renderer.update(React.createElement(InboundCopyEditor, props))); };
  const dialogs = () => renderer.root.findAll(e => e.props.role === 'dialog');
  for (let i = 0; i < 2; i++) {
    await click('Copy inbound');
    for (const label of ['Local inbound copy source','Copied inbound tag','Copied inbound port']) assert.equal(control(label).props.value, '');
    assert.equal(control('Local inbound copy source').findAllByType('option').length, 3);
    assert.equal(button('Copy inbound to local Draft').props.disabled, true);
    await change('Local inbound copy source', String(i));
    await change('Copied inbound tag', i === 0 ? rows[i].tag : '  ');
    for (const invalid of ['', '0','65536','-1','1.5','1e3',' 443']) {
      await change('Copied inbound port', invalid);
      assert.equal(button('Copy inbound to local Draft').props.disabled, true);
    }
    await change('Copied inbound port', '443'); // Duplicate tag/port is the backend's decision.
    const count = submissions.length;
    await click('Cancel inbound copy'); assert.equal(submissions.length, count);
    assert.equal(props.inboundsText, text);
    await click('Copy inbound'); await change('Local inbound copy source', String(i));
    await change('Copied inbound tag', '  '); await change('Copied inbound port', '00443');
    await click('Copy inbound to local Draft');
    const result = parse(submissions.at(-1));
    assert.deepEqual(result.slice(0, -1), rows);
    assert.deepEqual(result.at(-1), { ...rows[i], id: 'inbound-2', tag: '  ', port: parse('443') });
    assert.deepEqual(Object.keys(result.at(-1)), Object.keys(rows[i]));
    for (const token of ['18446744073709551615','1.20e+30','9007199254740993123']) assert.ok(submissions.at(-1).includes(token));
    assert.equal(dialogs().length, 0);
    assert.equal(JSON.stringify(renderer.toJSON()).includes('private-kept'), false);
  }
  await update({ inboundsText: submissions.at(-1) }); await click('Copy inbound');
  await change('Local inbound copy source', '0'); await change('Copied inbound tag', 'next'); await change('Copied inbound port', '65535');
  await click('Copy inbound to local Draft'); assert.equal(parse(submissions.at(-1)).at(-1).id, 'inbound-4');
  // A syntactically readable source is copied whole; this entry does not validate/repair Core arms.
  for (const arm of [undefined, null, [], false, 3, 'text']) {
    const row = { id: 'minimal', tag: 'minimal', protocol: 'vless' };
    if (arm !== undefined) row.transport = arm;
    const original = stringify([row]); await update({ inboundsText: original }); await click('Copy inbound');
    await change('Local inbound copy source', '0'); await change('Copied inbound tag', 'copy'); await change('Copied inbound port', '1');
    await click('Copy inbound to local Draft');
    assert.deepEqual(parse(submissions.at(-1)).at(-1), { ...parse(original)[0], id: 'inbound-1', tag: 'copy', port: parse('1') });
  }
  for (const bad of ['{','null','{}','[null]','[[]]','[{}]','[{"id":"x","tag":7,"protocol":"vless"}]','[]','[{"id":"x","tag":"x","protocol":"unknown"}]']) {
    await update({ inboundsText: bad }); assert.equal(button('Copy inbound').props.disabled, true); assert.equal(props.inboundsText, bad);
  }
  await update({ inboundsText: text }); await click('Copy inbound'); await update({ inboundsText: text + ' ' }); assert.equal(dialogs().length, 0);
  await click('Copy inbound'); await update({ disabled: true }); assert.equal(dialogs().length, 0); assert.equal(button('Copy inbound').props.disabled, true);
  console.log('Inbound copy: PASS (two full lossless sources, explicit tag/port, first-free IDs, Cancel, source shape and lifetime)');
} finally { if (renderer) await act(async () => renderer.unmount()); await vite.close(); }
