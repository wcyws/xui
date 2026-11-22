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
    await click('复制入站');
    for (const label of ['本地复制来源入站','副本入站标签','副本入站端口']) assert.equal(control(label).props.value, '');
    assert.equal(control('本地复制来源入站').findAllByType('option').length, 3);
    assert.equal(button('复制入站到本地草稿').props.disabled, true);
    await change('本地复制来源入站', String(i));
    await change('副本入站标签', i === 0 ? rows[i].tag : '  ');
    for (const invalid of ['', '0','65536','-1','1.5','1e3',' 443']) {
      await change('副本入站端口', invalid);
      assert.equal(button('复制入站到本地草稿').props.disabled, true);
    }
    await change('副本入站端口', '443'); // Duplicate tag/port is the backend's decision.
    const count = submissions.length;
    await click('取消复制入站'); assert.equal(submissions.length, count);
    assert.equal(props.inboundsText, text);
    await click('复制入站'); await change('本地复制来源入站', String(i));
    await change('副本入站标签', '  '); await change('副本入站端口', '00443');
    await click('复制入站到本地草稿');
    const result = parse(submissions.at(-1));
    assert.deepEqual(result.slice(0, -1), rows);
    assert.deepEqual(result.at(-1), { ...rows[i], id: 'inbound-2', tag: '  ', port: parse('443') });
    assert.deepEqual(Object.keys(result.at(-1)), Object.keys(rows[i]));
    for (const token of ['18446744073709551615','1.20e+30','9007199254740993123']) assert.ok(submissions.at(-1).includes(token));
    assert.equal(dialogs().length, 0);
    assert.equal(JSON.stringify(renderer.toJSON()).includes('private-kept'), false);
  }
  await update({ inboundsText: submissions.at(-1) }); await click('复制入站');
  await change('本地复制来源入站', '0'); await change('副本入站标签', 'next'); await change('副本入站端口', '65535');
  await click('复制入站到本地草稿'); assert.equal(parse(submissions.at(-1)).at(-1).id, 'inbound-4');
  // A syntactically readable source is copied whole; this entry does not validate/repair Core arms.
  for (const arm of [undefined, null, [], false, 3, 'text']) {
    const row = { id: 'minimal', tag: 'minimal', protocol: 'vless' };
    if (arm !== undefined) row.transport = arm;
    const original = stringify([row]); await update({ inboundsText: original }); await click('复制入站');
    await change('本地复制来源入站', '0'); await change('副本入站标签', 'copy'); await change('副本入站端口', '1');
    await click('复制入站到本地草稿');
    assert.deepEqual(parse(submissions.at(-1)).at(-1), { ...parse(original)[0], id: 'inbound-1', tag: 'copy', port: parse('1') });
  }
  for (const bad of ['{','null','{}','[null]','[[]]','[{}]','[{"id":"x","tag":7,"protocol":"vless"}]','[]','[{"id":"x","tag":"x","protocol":"unknown"}]']) {
    await update({ inboundsText: bad }); assert.equal(button('复制入站').props.disabled, true); assert.equal(props.inboundsText, bad);
  }
  await update({ inboundsText: text }); await click('复制入站'); await update({ inboundsText: text + ' ' }); assert.equal(dialogs().length, 0);
  await click('复制入站'); await update({ disabled: true }); assert.equal(dialogs().length, 0); assert.equal(button('复制入站').props.disabled, true);
  console.log('复制入站: PASS (two full lossless sources, explicit tag/port, first-free IDs, Cancel, source shape and lifetime)');
} finally { if (renderer) await act(async () => renderer.unmount()); await vite.close(); }
