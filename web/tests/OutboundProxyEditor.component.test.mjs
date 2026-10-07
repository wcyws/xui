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
  const { OutboundProxyEditor } = await vite.ssrLoadModule('/src/features/xray/OutboundProxyEditor.tsx');
  const input = `[
    {"id":" opaque/socks ? ","tag":"socks-old","protocol":"socks","send_through":null,"dependency_outbound_id":"kept",
      "socks":{"address":"old.example","port":1080,"username":"","password":"hidden-secret","user_level":0,
        "unknown":{"big":9007199254740993123,"decimal":2.370,"exponent":1.20e+30}},"http":{"port":0},"mux":{"enabled":false}},
    {"id":"http","tag":"http-old","protocol":"http","http":{"address":null,"port":0,"username":null,"user_level":4294967295}},
    {"id":"empty","tag":"empty","protocol":"socks","socks":{}},
    {"id":"direct","tag":"direct","protocol":"freedom","freedom":{"user_level":0}}
  ]`;
  const submissions = [];
  let props = { outboundsText: input, disabled: false, onSubmit: text => submissions.push(text) };
  await act(async () => { renderer = create(React.createElement(OutboundProxyEditor, props)); });
  const markup = () => JSON.stringify(renderer.toJSON());
  const control = label => renderer.root.find(entry => ['input', 'select'].includes(entry.type) && entry.props['aria-label'] === label);
  const button = label => renderer.root.findAllByType('button').find(entry => entry.children.includes(label));
  const change = async (label, value) => { await act(async () => control(label).props.onChange({ target: { value } })); };
  const click = async label => { assert.equal(button(label).props.disabled ?? false, false); await act(async () => button(label).props.onClick()); };
  const open = async (index = 0) => { await change('Existing local SOCKS5 or HTTP outbound', String(index)); await click('Edit outbound proxy fields'); };
  const set = async (name, value) => { await change(`${name} action`, 'set'); await change(`${name} value`, value); };
  const update = async patch => { props = { ...props, ...patch }; await act(async () => renderer.update(React.createElement(OutboundProxyEditor, props))); };
  const dialogs = () => renderer.root.findAll(entry => entry.props.role === 'dialog');
  assert.equal(control('Existing local SOCKS5 or HTTP outbound').props.value, '');
  assert.equal(control('Existing local SOCKS5 or HTTP outbound').findAllByType('option').length, 4);
  assert.equal(button('Edit outbound proxy fields').props.disabled, true);
  await open();
  assert.equal(renderer.root.findAllByType('select').filter(entry => entry.props['aria-label']?.endsWith(' action')).length, 5);
  assert.match(markup(), /stored value \(hidden\)|send_through|dependency_outbound_id|read-only/);
  assert.doesNotMatch(markup(), /hidden-secret/);
  await change('password action', 'set');
  assert.equal(control('password value').props.type, 'password'); assert.equal(control('password value').props.value, 'hidden-secret');
  await change('password action', 'keep'); await click('Submit proxy to local Draft'); assert.equal(submissions.at(-1), input);
  await open(); await set('address', 'cancelled'); await click('Cancel proxy edit'); assert.equal(submissions.length, 1);
  await open(2); await change('port action', 'unset'); await click('Submit proxy to local Draft'); assert.equal(submissions.at(-1), input);
  for (const index of [0, 1]) {
    await open(index);
    for (const [name, value] of Object.entries({ address: ' host.example ', port: '65535', username: ' user ', password: ' pass ', user_level: '4294967295' })) await set(name, value);
    await change('address action', 'keep'); await change('address action', 'set'); assert.equal(control('address value').props.value, ' host.example ');
    assert.equal(renderer.root.findByType('details').findAllByType('input').length, 3);
    await click('Submit proxy to local Draft');
    const expected = parse(input); Object.assign(expected[index][expected[index].protocol], { address: ' host.example ', port: parse('65535'), username: ' user ', password: ' pass ', user_level: parse('4294967295') });
    assert.deepEqual(parse(submissions.at(-1)), expected);
    for (const token of ['9007199254740993123', '2.370', '1.20e+30']) assert.ok(submissions.at(-1).includes(token));
    await open(index);
    for (const name of ['address', 'port', 'username', 'password', 'user_level']) await change(`${name} action`, 'unset');
    await click('Submit proxy to local Draft');
    const unset = parse(input); for (const name of ['address', 'port', 'username', 'password', 'user_level']) delete unset[index][unset[index].protocol][name];
    assert.deepEqual(parse(submissions.at(-1)), unset);
  }
  for (const [name, invalids, valids] of [
    ['port', ['0', '65536', '-1', '+1', '01', '1e2', '1.0', '1\n', ' 1', ''], ['1', '65535']],
    ['user_level', ['4294967296', '-0', '-1', '+1', '01', '1e2', '1.0', '1\n', ' 1', ''], ['0', '4294967295']],
  ]) {
    await open(2);
    for (const value of invalids) { await set(name, value); assert.equal(button('Submit proxy to local Draft').props.disabled, true, `${name}: ${value}`); }
    for (const value of valids) { await set(name, value); assert.equal(button('Submit proxy to local Draft').props.disabled, false); }
    await click('Cancel proxy edit');
  }
  await open(1); await set('username', 'unpaired'); await set('address', '');
  assert.equal(button('Submit proxy to local Draft').props.disabled, false); // Backend owns business validation; unchanged zero/null fields are kept.
  await click('Submit proxy to local Draft');
  const unpaired = parse(input); unpaired[1].http.username = 'unpaired'; unpaired[1].http.address = '';
  assert.deepEqual(parse(submissions.at(-1)), unpaired);
  await open(); await set('address', 'stale'); await change('Existing local SOCKS5 or HTTP outbound', '1'); assert.equal(dialogs().length, 0);
  for (const patch of [{ outboundsText: input + ' ' }, { disabled: true }]) {
    await update({ outboundsText: input, disabled: false }); await open(); await update(patch); assert.equal(dialogs().length, 0);
  }
  const beforeBad = submissions.length;
  for (const text of ['{', 'null', '{}', '[null]', '[{"id":5,"tag":"bad","protocol":"http"}]']) {
    await update({ outboundsText: text, disabled: false }); assert.match(markup(), /Cannot edit proxy fields/);
    assert.equal(control('Existing local SOCKS5 or HTTP outbound').props.disabled, true);
  }
  for (const index of [0, 1]) for (const malformed of [null, [], 5, false, 'bad', undefined]) {
    const bad = parse(input); bad[index][bad[index].protocol] = malformed;
    await update({ outboundsText: stringify(bad), disabled: false }); await change('Existing local SOCKS5 or HTTP outbound', String(index));
    assert.match(markup(), /must be an object/); assert.equal(button('Edit outbound proxy fields').props.disabled, true);
  }
  assert.equal(submissions.length, beforeBad);
  console.log('OutboundProxyEditor public interactions: PASS (two protocols, five fields, exact tokens/presence, Keep/Set/Unset, hidden password, ranges, no-op/cancel and target/text/pending isolation)');
} finally {
  if (renderer) await act(async () => renderer.unmount());
  delete globalThis.IS_REACT_ACT_ENVIRONMENT;
  await vite.close();
}
