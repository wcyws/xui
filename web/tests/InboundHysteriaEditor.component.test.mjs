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
  const { InboundHysteriaEditor } = await vite.ssrLoadModule('/src/features/xray/InboundHysteriaEditor.tsx');
  const input = `[
    {"id":" opaque/hy2 ? ","tag":"original","protocol":"hysteria2","port":443,
      "transport":{"Kind":"hysteria","Hysteria":{"Version":2,"UDPIdleTimeout":0,"Masquerade":{
        "Type":"StRiNg","Dir":null,"URL":"","RewriteHost":false,"Insecure":null,"Content":"","Headers":{},"StatusCode":0,
        "unknown":{"big":9007199254740993123,"decimal":2.370,"exponent":1.20e+30}}},"WS":null},
      "protocol_config":{"version":2,"keep":null},"xmux":null,"security":{"Kind":"tls","TLS":{"unknown":9223372036854775807}}},
    {"id":"absent","tag":"absent","protocol":"hysteria2","transport":{"Kind":"hysteria","Hysteria":{}}},
    {"id":"null","tag":"null","protocol":"hysteria2","transport":{"Kind":"hysteria","Hysteria":{"Version":null,"UDPIdleTimeout":null,"Masquerade":null}}},
    {"id":"empty","tag":"empty","protocol":"hysteria2","transport":{"Kind":"hysteria","Hysteria":{"Version":3.00,"Masquerade":{}}}},
    {"id":"ws","tag":"ws","protocol":"vless","transport":{"Kind":"ws","WS":{}}},
    {"id":"wrong","tag":"wrong","protocol":"hysteria2","transport":{"Kind":"ws","WS":{}}}
  ]`;
  const submissions = [];
  let props = { inboundsText: input, disabled: false, onSubmit: (text) => submissions.push(text) };
  await act(async () => { renderer = create(React.createElement(InboundHysteriaEditor, props)); });
  const markup = () => JSON.stringify(renderer.toJSON());
  const control = (label) => renderer.root.find((entry) => ['input', 'select', 'textarea'].includes(entry.type) && entry.props['aria-label'] === label);
  const button = (label) => renderer.root.findAllByType('button').find((entry) => entry.children.includes(label) || entry.props['aria-label'] === label);
  const change = async (label, value) => { await act(async () => { control(label).props.onChange({ target: { value } }); }); };
  const click = async (label) => { assert.equal(button(label).props.disabled ?? false, false); await act(async () => { button(label).props.onClick(); }); };
  const open = async (index = 0) => { await change('已有本地Hysteria 入站', String(index)); await click('编辑入站 Hysteria 设置'); };
  const set = async (name, value) => { await change(`${name} 操作`, 'set'); await change(`${name} 值`, value); };
  const update = async (patch) => { props = { ...props, ...patch }; await act(async () => { renderer.update(React.createElement(InboundHysteriaEditor, props)); }); };
  const dialogs = () => renderer.root.findAll((entry) => entry.props.role === 'dialog');
  const version = () => {
    const label = renderer.root.findAllByType('dt').find((entry) => entry.children.includes('版本（只读）'));
    return label.parent.findAllByType('dd').at(-1).findByType('code').children.join('');
  };
  assert.equal(control('已有本地Hysteria 入站').props.value, '');
  assert.equal(control('已有本地Hysteria 入站').findAllByType('option').length, 5);
  assert.equal(button('编辑入站 Hysteria 设置').props.disabled, true);
  for (const [index, originalVersion] of [[0, '2'], [1, 'absent'], [2, 'null'], [3, '3.00']]) {
    await open(index); assert.equal(version(), originalVersion);
    assert.equal(renderer.root.findAll((entry) => entry.props['aria-label'] === 'Version 值').length, 0);
    assert.equal(control('伪装操作').props.value, 'keep');
    await click('提交 Hysteria 到本地草稿'); assert.equal(submissions.at(-1), input);
    await open(index); await change('伪装操作', 'use'); await click('提交 Hysteria 到本地草稿');
    if (index === 1 || index === 2) {
      const expected = parse(input); expected[index].transport.Hysteria.Masquerade = {};
      assert.deepEqual(parse(submissions.at(-1)), expected);
    } else assert.equal(submissions.at(-1), input);
  }
  await open(); await change('伪装操作', 'use'); await set('Content', 'cancelled\nbody');
  await click('取消编辑 Hysteria'); assert.equal(dialogs().length, 0);
  await open(); await change('伪装操作', 'use');
  assert.equal(renderer.root.findAllByType('select').filter((entry) => entry.props['aria-label']?.endsWith('操作')).length, 10);
  for (const [name, value] of Object.entries({ UDPIdleTimeout: '4294967295', Type: 'PrOxY', Dir: ' /prepared directory ',
    URL: 'https://upstream.test/path', RewriteHost: 'true', Insecure: 'false', Content: 'line one\nline two\n', StatusCode: '-2147483648' })) await set(name, value);
  assert.equal(control('Content 值').type, 'textarea');
  await change('Headers 操作', 'set');
  await click('添加请求头'); await change('请求头名称 1', ''); await change('请求头值 1', ' blank key ');
  await click('添加请求头'); await change('请求头名称 2', 'X-Response'); await change('请求头值 2', 'first');
  await click('添加请求头'); await change('请求头名称 3', 'X-Response'); await change('请求头值 3', ' last ');
  const group = renderer.root.findAllByType('details')[0];
  assert.equal(group.findAllByType('select').filter((entry) => entry.props['aria-label']?.endsWith('操作')).length, 3);
  await change('Type 值', 'StRiNg'); await change('Type 值', 'PrOxY'); // Never clears other response groups.
  await change('伪装操作', 'keep'); await change('伪装操作', 'use');
  assert.equal(control('Content 值').props.value, 'line one\nline two\n');
  await click('提交 Hysteria 到本地草稿');
  const expected = parse(input);
  expected[0].transport.Hysteria.UDPIdleTimeout = parse('4294967295');
  Object.assign(expected[0].transport.Hysteria.Masquerade, { Type: 'PrOxY', Dir: ' /prepared directory ', URL: 'https://upstream.test/path',
    RewriteHost: true, Insecure: false, Content: 'line one\nline two\n', StatusCode: parse('-2147483648'), Headers: { '': ' blank key ', 'X-Response': ' last ' } });
  assert.deepEqual(parse(submissions.at(-1)), expected);
  for (const token of ['9007199254740993123', '2.370', '1.20e+30', '9223372036854775807', '3.00']) assert.ok(submissions.at(-1).includes(token));

  await open(); await change('伪装操作', 'use'); await set('Type', 'StRiNg'); await set('Content', '');
  await set('RewriteHost', 'false'); await set('StatusCode', '0'); await click('提交 Hysteria 到本地草稿');
  assert.equal(submissions.at(-1), input); // Set the same empty/false/zero values is no-op.
  await open(); await change('伪装操作', 'use'); await set('StatusCode', 'invalid');
  assert.equal(button('提交 Hysteria 到本地草稿').props.disabled, true);
  await change('伪装操作', 'keep'); await set('UDPIdleTimeout', '0');
  assert.equal(button('提交 Hysteria 到本地草稿').props.disabled, false);
  await click('提交 Hysteria 到本地草稿'); assert.equal(submissions.at(-1), input); // Keep ignores member inputs.
  for (const index of [0, 1, 2, 3]) {
    await open(index); await change('伪装操作', 'unset'); await click('提交 Hysteria 到本地草稿');
    if (index === 1) assert.equal(submissions.at(-1), input);
    else { const removed = parse(input); delete removed[index].transport.Hysteria.Masquerade; assert.deepEqual(parse(submissions.at(-1)), removed); }
  }
  await open(); await change('伪装操作', 'use');
  for (const name of ['Type', 'Dir', 'URL', 'RewriteHost', 'Insecure', 'Content', 'Headers', 'StatusCode']) await change(`${name} 操作`, 'unset');
  await change('UDPIdleTimeout 操作', 'unset'); await click('提交 Hysteria 到本地草稿');
  const removed = parse(input); delete removed[0].transport.Hysteria.UDPIdleTimeout;
  for (const name of ['Type', 'Dir', 'URL', 'RewriteHost', 'Insecure', 'Content', 'Headers', 'StatusCode']) delete removed[0].transport.Hysteria.Masquerade[name];
  assert.deepEqual(parse(submissions.at(-1)), removed);
  await open(1); await change('伪装操作', 'use'); await change('Headers 操作', 'set');
  await set('Content', ''); await set('Type', ''); await set('RewriteHost', 'false'); await set('Insecure', 'false'); await set('StatusCode', '0');
  await click('提交 Hysteria 到本地草稿');
  assert.equal(stringify(parse(submissions.at(-1))[1].transport.Hysteria.Masquerade), '{"Type":"","Content":"","Headers":{},"StatusCode":0,"RewriteHost":false,"Insecure":false}');

  for (const [name, invalids, valids] of [
    ['UDPIdleTimeout', ['-0', '-1', '4294967296', '', '01', '+1', '1.0', '1e2', ' 1', '1\n'], ['0', '1', '601', '4294967295']],
    ['StatusCode', ['2147483648', '-2147483649', '+1', '01', '1.2', '1e2', '', '1\n'], ['-2147483648', '-0', '0', '99', '999', '2147483647']],
  ]) {
    await open(1); await change('伪装操作', 'use');
    for (const value of invalids) { await set(name, value); assert.equal(button('提交 Hysteria 到本地草稿').props.disabled, true, `${name}: ${value}`); }
    for (const value of valids) { await set(name, value); assert.equal(button('提交 Hysteria 到本地草稿').props.disabled, false, `${name}: ${value}`); }
    await click('取消编辑 Hysteria');
  }
  const illegalMembers = parse(input); Object.assign(illegalMembers[0].transport.Hysteria.Masquerade, { Type: 'unknown', Headers: [], StatusCode: parse('1.20e+30') });
  illegalMembers[0].transport.Hysteria.Version = 'bad';
  await update({ inboundsText: stringify(illegalMembers) }); await open(); assert.equal(version(), '"bad"');
  await change('伪装操作', 'use'); await click('提交 Hysteria 到本地草稿');
  assert.equal(submissions.at(-1), stringify(illegalMembers));
  await update({ inboundsText: input }); await open(); await set('UDPIdleTimeout', '31');
  await change('已有本地Hysteria 入站', '1'); assert.equal(dialogs().length, 0);
  for (const patch of [{ inboundsText: input + ' ' }, { disabled: true }]) {
    await update({ inboundsText: input, disabled: false }); await open(); await update(patch); assert.equal(dialogs().length, 0);
  }
  const beforeBad = submissions.length;
  for (const value of ['{', 'null', '{}', '[null]', '[{"id":4,"tag":"bad","protocol":"hysteria2"}]']) {
    await update({ inboundsText: value, disabled: false }); assert.match(markup(), /无法编辑Hysteria设置/);
    assert.equal(control('已有本地Hysteria 入站').props.disabled, true);
  }
  for (const malformed of [null, [], 5, false, 'bad', undefined]) {
    const bad = parse(input); bad[0].transport.Hysteria = malformed;
    await update({ inboundsText: stringify(bad), disabled: false }); await change('已有本地Hysteria 入站', '0');
    assert.match(markup(), /必须是对象/); assert.equal(button('编辑入站 Hysteria 设置').props.disabled, true);
  }
  for (const malformed of [[], 5, false, 'bad']) {
    const bad = parse(input); bad[0].transport.Hysteria.Masquerade = malformed;
    await update({ inboundsText: stringify(bad) }); await change('已有本地Hysteria 入站', '0');
    assert.match(markup(), /必须是对象、缺失或 null/); assert.equal(button('编辑入站 Hysteria 设置').props.disabled, true);
  }
  assert.equal(submissions.length, beforeBad);
  console.log('InboundHysteriaEditor public interactions: PASS (timeout/eight fields, readonly real Version, object/member presence, exact tokens, multiline/map, no-op/cancel/type/collapse and text/target/pending isolation)');
} finally {
  if (renderer) await act(async () => renderer.unmount());
  delete globalThis.IS_REACT_ACT_ENVIRONMENT;
  await vite.close();
}
