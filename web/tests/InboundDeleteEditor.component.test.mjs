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
  const { InboundDeleteEditor } = await vite.ssrLoadModule('/src/features/xray/InboundDeleteEditor.tsx');
  const rows = parse(`[{"id":" v ","tag":" v-tag ","protocol":"vless","security":{"secret":"hidden-key"},"unknown":null},
    {"id":"h","tag":"h-tag","protocol":"hysteria2","advanced":{"big":18446744073709551615,"decimal":1.20e+30,"false":false,"zero":0,"list":[null,{},[]]}},
    {"id":"other","tag":"other-tag","protocol":"unknown","opaque":{"id":" v ","secret":"hidden-opaque"}}]`);
  const text = stringify(rows, null, 2), submissions = [];
  const nodeClients = [true, false].map((Enabled, i) => ({ ClientID: `client-${i}`, XrayUserStatIdentity: 'hidden-stat',
    Binding: { NodeID: 'node', ClientID: `client-${i}`, InboundIDs: [' v ', 'h'], Enabled } }));
  nodeClients.push({ ClientID: 'unrelated', Binding: { InboundIDs: null, Enabled: true } });
  let props = { nodeId: 'actual-node', inboundsText: text, nodeClients, disabled: false, onSubmit: value => submissions.push(value) };
  await act(async () => { renderer = create(React.createElement(InboundDeleteEditor, props)); });
  const button = name => renderer.root.findAllByType('button').find(e => e.children.join('') === name);
  const click = name => act(async () => button(name).props.onClick());
  const select = value => act(async () => renderer.root.findByType('select').props.onChange({ target: { value: String(value) } }));
  const update = async patch => { props = { ...props, ...patch }; await act(async () => renderer.update(React.createElement(InboundDeleteEditor, props))); };
  const markup = () => JSON.stringify(renderer.toJSON());
  const dialogs = () => renderer.root.findAll(e => e.props.role === 'dialog');
  for (const index of [0, 1]) {
    await click('Delete inbound');
    assert.equal(renderer.root.findByType('select').props.value, '');
    assert.equal(renderer.root.findAllByType('option').length, 3);
    assert.equal(button('Review inbound deletion').props.disabled, true);
    await select(index); assert.equal(button('Review inbound deletion').props.disabled, false);
    assert.match(markup(), /client-0/); assert.match(markup(), /client-1/);
    assert.match(markup(), /false/); assert.match(markup(), /not an atomic snapshot/);
    assert.doesNotMatch(markup(), /hidden-key|hidden-opaque|hidden-stat|unrelated/);
    const count = submissions.length;
    await click('Review inbound deletion');
    assert.ok(markup().includes(rows[index].tag)); assert.match(markup(), /actual-node/);
    assert.equal(submissions.length, count);
    await select(1 - index); assert.equal(button('Confirm inbound deletion to local Draft'), undefined);
    await click('Cancel inbound deletion'); assert.equal(submissions.length, count);
    await click('Delete inbound'); await select(index); await click('Review inbound deletion');
    await click('Confirm inbound deletion to local Draft');
    assert.equal(submissions.length, count + 1); assert.deepEqual(parse(submissions.at(-1)), rows.filter((_, i) => i !== index));
    if (index === 0) for (const token of ['18446744073709551615', '1.20e+30']) assert.ok(submissions.at(-1).includes(token));
    assert.equal(dialogs().length, 0); assert.equal(props.inboundsText, text);
    assert.deepEqual(props.nodeClients, nodeClients);
  }
  for (const field of ['id', 'tag']) for (const conflict of [false, true]) {
    const changed = parse(text);
    if (conflict) changed[2][field] = changed[0][field]; else changed[0][field] = '';
    await update({ inboundsText: stringify(changed) }); await click('Delete inbound'); await select(0);
    assert.equal(button('Review inbound deletion').props.disabled, true);
    assert.ok(markup().includes(`inbounds[0].${field}`));
    if (conflict) assert.ok(markup().includes(`inbounds[2].${field}`));
    await click('Cancel inbound deletion');
  }
  await update({ inboundsText: stringify([rows[0], rows[1], rows[1]]), nodeClients: [] });
  await click('Delete inbound'); await select(0);
  assert.equal(button('Review inbound deletion').props.disabled, false);
  assert.match(markup(), /No matching Bindings/); assert.match(markup(), /No matches do not guarantee/);
  await click('Cancel inbound deletion');
  for (const inboundsText of ['{', 'null', '{}', '[null]', '[[]]', '[{}]', '[]', stringify([rows[2]])]) {
    await update({ inboundsText }); assert.equal(button('Delete inbound').props.disabled, true);
  }
  for (const patch of [{ nodeId: 'changed' }, { inboundsText: text + ' ' }, { disabled: true }]) {
    await update({ nodeId: 'actual-node', inboundsText: text, disabled: false });
    await click('Delete inbound'); await select(0); await click('Review inbound deletion');
    await update(patch); assert.equal(dialogs().length, 0);
  }
  console.log('Inbound deletion: PASS (two P0, explicit selection/final confirmation/Cancel, lossless single removal, safe disabled Binding view, identity ambiguity, existing lifetime)');
} finally { if (renderer) await act(async () => renderer.unmount()); await vite.close(); }
