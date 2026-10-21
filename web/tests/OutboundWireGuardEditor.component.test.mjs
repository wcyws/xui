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
  const { OutboundWireGuardEditor } = await vite.ssrLoadModule('/src/features/xray/OutboundWireGuardEditor.tsx');
  const input = `[
    {"id":"opaque/wg ?","tag":"wg","protocol":"wireguard","send_through":null,"dependency_outbound_id":"kept",
     "wireguard":{"private_key":"original-private","addresses":["old-one","old-two"],
       "peers":[{"endpoint":"old-one:1","public_key":"pub-one","pre_shared_key":"original-psk","unknown":1.20e+30},
         {"endpoint":"old-two:2","public_key":"pub-two","pre_shared_key":null,"unknown":9007199254740993123}],
       "reserved":"AQID","mtu":0,"interface":"hint","workers":2.370,"unknown":{"nil":null,"empty":[]}},
     "socks":{"password":"kept-other-arm"},"mux":{"enabled":false}},
    {"id":"empty","tag":"empty","protocol":"wireguard","wireguard":{}},
    {"id":"nulls","tag":"nulls","protocol":"wireguard","wireguard":{"private_key":null,"addresses":null,"peers":null,"reserved":null,"mtu":null}},
    {"id":"other","tag":"other","protocol":"freedom","freedom":{}}
  ]`;
  const submissions = [];
  let props = { outboundsText: input, disabled: false, onSubmit: text => submissions.push(text) };
  await act(async () => { renderer = create(React.createElement(OutboundWireGuardEditor, props)); });
  const root = () => renderer.root;
  const scope = group => group ? root().find(e => e.type === 'fieldset' && e.props['aria-label'] === group) : root();
  const control = (label, group) => scope(group).find(e => ['input', 'select'].includes(e.type) && e.props['aria-label'] === label);
  const button = label => root().findAllByType('button').find(e => e.props['aria-label'] === label || e.children.includes(label));
  const change = async (label, value, group) => { await act(async () => control(label, group).props.onChange({ target: { value } })); };
  const click = async label => { assert.equal(button(label).props.disabled ?? false, false, label); await act(async () => button(label).props.onClick()); };
  const open = async (index = 0) => { await change('Existing local WireGuard outbound', String(index)); await click('Edit outbound WireGuard fields'); };
  const set = async (name, value, group) => { await change(`${name} action`, 'set', group); await change(`${name} value`, value, group); };
  const update = async patch => { props = { ...props, ...patch }; await act(async () => renderer.update(React.createElement(OutboundWireGuardEditor, props))); };
  const submitted = () => parse(submissions.at(-1));
  const dialogs = () => root().findAll(e => e.props.role === 'dialog');
  const submit = 'Submit WireGuard to local Draft', cancel = 'Cancel WireGuard edit';
  assert.equal(control('Existing local WireGuard outbound').props.value, '');
  assert.equal(control('Existing local WireGuard outbound').findAllByType('option').length, 4);
  assert.equal(button('Edit outbound WireGuard fields').props.disabled, true);
  await open(); await click(submit); assert.equal(submissions.at(-1), input);
  await open(); await set('private_key', 'cancelled'); await click(cancel); assert.equal(submissions.length, 1);
  await open(); await change('addresses action', 'use'); await change('peers action', 'use'); await click(submit); assert.equal(submissions.at(-1), input);

  await open(); await change('peers action', 'use');
  const originals = root().findAll(e => e.type === 'span' && e.props.className === 'muted xhttp-original').map(e => JSON.stringify(e.children.map(c => typeof c === 'string' ? c : c.children)));
  assert.ok(originals.every(text => !text.includes('original-private') && !text.includes('original-psk')));
  await set('private_key', ' private raw '); assert.equal(control('private_key value').props.type, 'password');
  await set('pre_shared_key', ' psk raw ', 'Peer 1'); assert.equal(control('pre_shared_key value', 'Peer 1').props.type, 'password');
  await set('endpoint', ' endpoint raw ', 'Peer 1'); await set('public_key', '', 'Peer 1');
  await change('pre_shared_key action', 'unset', 'Peer 2');
  await change('addresses action', 'use'); await change('addresses row 1', ' duplicate '); await change('addresses row 2', ' duplicate ');
  await click('Add addresses row'); assert.equal(control('addresses row 3').props.value, '');
  await set('reserved', ' 0 ,\t255, 17\r\n'); await set('mtu', '-2147483648');
  await change('private_key action', 'keep'); await change('private_key action', 'set');
  await change('peers action', 'unset'); await change('peers action', 'use');
  assert.equal(control('pre_shared_key value', 'Peer 1').props.value, ' psk raw ');
  await change('addresses action', 'keep'); await change('addresses action', 'use');
  assert.equal(control('addresses row 2').props.value, ' duplicate ');
  assert.deepEqual(root().findAllByType('summary').map(e => e.children.join('')), ['Peers', 'Reserved bytes and MTU']);
  assert.equal(control('mtu value').props.value, '-2147483648');
  await click(submit);
  const expected = parse(input), value = expected[0].wireguard;
  Object.assign(value, { private_key: ' private raw ', addresses: [' duplicate ', ' duplicate ', ''], reserved: 'AP8R', mtu: parse('-2147483648') });
  Object.assign(value.peers[0], { endpoint: ' endpoint raw ', public_key: '', pre_shared_key: ' psk raw ' }); delete value.peers[1].pre_shared_key;
  assert.deepEqual(submitted(), expected);
  for (const token of ['1.20e+30', '9007199254740993123', '2.370']) assert.ok(submissions.at(-1).includes(token));
  assert.equal(root().findAll(e => e.props['aria-label'] === 'interface action' || e.props['aria-label'] === 'workers action').length, 0);

  // Removing an earlier entry retains edited values and presence on stable rows.
  await open(); await change('addresses action', 'use'); await change('addresses row 2', 'second stays'); await click('Add addresses row');
  await change('addresses row 3', 'third stays'); await click('Remove addresses row 1');
  assert.equal(control('addresses row 1').props.value, 'second stays'); assert.equal(control('addresses row 2').props.value, 'third stays');
  await change('peers action', 'use'); await set('endpoint', 'second edited', 'Peer 2'); await change('pre_shared_key action', 'unset', 'Peer 2');
  await click('Add peer'); await set('public_key', 'third edited', 'Peer 3'); await click('Remove peer 1');
  assert.equal(control('endpoint value', 'Peer 1').props.value, 'second edited'); assert.equal(control('public_key value', 'Peer 2').props.value, 'third edited');
  await click(submit);
  assert.deepEqual(submitted()[0].wireguard.addresses, ['second stays', 'third stays']);
  assert.deepEqual(submitted()[0].wireguard.peers, parse('[{"endpoint":"second edited","public_key":"pub-two","unknown":9007199254740993123},{"public_key":"third edited"}]'));

  for (const index of [1, 2]) {
    await open(index); await click(submit); assert.equal(submissions.at(-1), input);
    await open(index); await change('addresses action', 'use'); await change('peers action', 'use'); await click(submit);
    assert.deepEqual(submitted()[index].wireguard.addresses, []); assert.deepEqual(submitted()[index].wireguard.peers, []);
    await open(index); for (const name of ['private_key', 'addresses', 'peers', 'reserved', 'mtu']) await change(`${name} action`, 'unset');
    await click(submit); assert.deepEqual(submitted()[index].wireguard, {});
  }
  await open(); await change('addresses action', 'use'); await click('Remove addresses row 1'); await click('Remove addresses row 1');
  await change('peers action', 'use'); await click('Remove peer 1'); await click('Remove peer 1'); await click(submit);
  assert.deepEqual(submitted()[0].wireguard.addresses, []); assert.deepEqual(submitted()[0].wireguard.peers, []);
  await open(1);
  for (const invalid of [' ', '1,2', '1,,3', '+1,2,3', '-1,2,3', '1.0,2,3', '1e1,2,3', '256,2,3', '1,2,3,4', '\u00a01,2,3']) {
    await set('reserved', invalid); assert.equal(button(submit).props.disabled, true, 'bad byte representation');
  }
  await change('reserved action', 'keep'); assert.equal(button(submit).props.disabled, false);
  await change('reserved action', 'set'); assert.equal(control('reserved value').props.value, '\u00a01,2,3');
  await set('reserved', ''); await click(submit); assert.equal(submitted()[1].wireguard.reserved, '');
  await open(1); await set('reserved', '000,255,1'); await click(submit); assert.equal(submitted()[1].wireguard.reserved, 'AP8B');
  await open(1);
  for (const invalid of ['-2147483649', '2147483648', '1.0', '1e2', '+1', '01', ' 1', '1\n']) {
    await set('mtu', invalid); assert.equal(button(submit).props.disabled, true, 'bad int32 representation');
  }
  for (const valid of ['-0', '-1', '2147483647']) {
    await set('mtu', valid); assert.equal(button(submit).props.disabled, false); await click(submit);
    assert.equal(String(submitted()[1].wireguard.mtu), valid); await open(1);
  }
  await click(cancel);
  for (const original of ['', 'AQI=', 'AQIDBA==', 'AQID\r\n', 'invalid!']) {
    const rows = parse(input); rows[0].wireguard.reserved = original;
    const text = stringify(rows); await update({ outboundsText: text }); await open();
    if (original === 'invalid!') assert.ok(root().findAll(e => e.props.role === 'alert').length > 0);
    await click(submit); assert.equal(submissions.at(-1), text);
    await open(); await set('reserved', '0,255,1'); await click(submit); assert.equal(submitted()[0].wireguard.reserved, 'AP8B');
    await open(); await change('reserved action', 'unset'); await click(submit); assert.equal(Object.hasOwn(submitted()[0].wireguard, 'reserved'), false);
  }
  await update({ outboundsText: input }); await open(); await set('private_key', 'stale');
  await change('Existing local WireGuard outbound', '1'); assert.equal(dialogs().length, 0);
  for (const patch of [{ outboundsText: input + ' ' }, { disabled: true }]) {
    await update({ outboundsText: input, disabled: false }); await open(); await update(patch); assert.equal(dialogs().length, 0);
  }
  const beforeBad = submissions.length;
  for (const text of ['{', 'null', '{}', '[null]', '[{"id":5,"tag":"bad","protocol":"wireguard"}]']) {
    await update({ outboundsText: text, disabled: false }); assert.equal(button('Edit outbound WireGuard fields').props.disabled, true);
  }
  for (const [member, malformed] of [['wireguard', null], ['wireguard', []], ['addresses', [null]], ['addresses', {}],
    ['peers', [null]], ['peers', [1]], ['peers', {}], ['reserved', [1,2,3]], ['reserved', 0]]) {
    const rows = parse(input); if (member === 'wireguard') rows[0].wireguard = malformed; else rows[0].wireguard[member] = malformed;
    await update({ outboundsText: stringify(rows), disabled: false }); await change('Existing local WireGuard outbound', '0');
    assert.equal(button('Edit outbound WireGuard fields').props.disabled, true); assert.equal(dialogs().length, 0);
  }
  assert.equal(submissions.length, beforeBad);
  for (const original of [{}, { no_kernel_tun: null, domain_strategy: null }, { no_kernel_tun: false, domain_strategy: 'unknown strategy' }]) {
    const rows = parse(input); Object.assign(rows[0].wireguard, original);
    const text = stringify(rows);
    await update({ outboundsText: text, disabled: false }); await open(); await click(submit);
    assert.equal(submissions.at(-1), text);
    await open(); await set('no_kernel_tun', 'false'); await set('domain_strategy', ' ForceIPv4v6 '); await click(submit);
    assert.equal(submitted()[0].wireguard.no_kernel_tun, false);
    assert.equal(submitted()[0].wireguard.domain_strategy, ' ForceIPv4v6 ');
    assert.equal(submitted()[0].wireguard.interface, 'hint');
    assert.ok(submissions.at(-1).includes('9007199254740993123'));
    await open(); await change('no_kernel_tun action', 'unset'); await change('domain_strategy action', 'unset'); await click(submit);
    assert.equal(Object.hasOwn(submitted()[0].wireguard, 'no_kernel_tun'), false);
    assert.equal(Object.hasOwn(submitted()[0].wireguard, 'domain_strategy'), false);
  }
  console.log('OutboundWireGuardEditor public interactions: PASS (five groups, stable lists, Base64 bytes/int32, presence/tokens, hidden secrets, no-op/cancel and shapes/lifecycle)');
} finally {
  if (renderer) await act(async () => renderer.unmount());
  delete globalThis.IS_REACT_ACT_ENVIRONMENT;
  await vite.close();
}
