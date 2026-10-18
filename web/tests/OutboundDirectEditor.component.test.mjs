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
  const { OutboundDirectEditor } = await vite.ssrLoadModule('/src/features/xray/OutboundDirectEditor.tsx');
  const input = `[
    {"id":"opaque/direct ?","tag":"direct","protocol":"freedom","send_through":null,"dependency_outbound_id":"kept",
     "freedom":{"domain_strategy":null,"redirect":"","user_level":0,"proxy_protocol":4294967295,
       "fragment":{"packets":"old","length":{"from":0,"to":0,"unknown":1.20e+30},"interval":null,"extra":[]},
       "noises":[{"type":"unknown","packet":null,"apply_to":"","delay":{"from":-1,"to":2},"extra":2.370},{"type":"hex","packet":"aa","apply_to":"ipv4","delay":null}],
       "final_rules":[{"unknown":9007199254740993123}],"unknown":{"empty":{},"nil":null}},"blackhole":{"response":{"type":"http"}}},
    {"id":"block","tag":"block","protocol":"blackhole","blackhole":{"response":{"type":"unknown","extra":false}},"freedom":{"redirect":"untouched"}},
    {"id":"empty","tag":"empty","protocol":"freedom","freedom":{}},
    {"id":"absent","tag":"absent","protocol":"blackhole","blackhole":{}},
    {"id":"proxy","tag":"proxy","protocol":"socks","socks":{}}
  ]`;
  const submissions = [];
  let props = { outboundsText: input, disabled: false, onSubmit: text => submissions.push(text) };
  await act(async () => { renderer = create(React.createElement(OutboundDirectEditor, props)); });
  const root = () => renderer.root;
  const scope = name => name ? root().find(e => e.type === 'fieldset' && e.props['aria-label'] === name) : root();
  const control = (label, group) => scope(group).find(e => ['input', 'select'].includes(e.type) && e.props['aria-label'] === label);
  const button = label => root().findAllByType('button').find(e => e.props['aria-label'] === label || e.children.includes(label));
  const change = async (label, value, group) => { await act(async () => control(label, group).props.onChange({ target: { value } })); };
  const click = async label => { assert.equal(button(label).props.disabled ?? false, false, label); await act(async () => button(label).props.onClick()); };
  const open = async (index = 0) => { await change('Existing local Freedom or Blackhole outbound', String(index)); await click('Edit outbound direct fields'); };
  const set = async (name, value, group) => { await change(`${name} action`, 'set', group); await change(`${name} value`, value, group); };
  const update = async patch => { props = { ...props, ...patch }; await act(async () => renderer.update(React.createElement(OutboundDirectEditor, props))); };
  const submitted = () => parse(submissions.at(-1));
  const dialogs = () => root().findAll(e => e.props.role === 'dialog');
  const submit = 'Submit direct to local Draft', cancel = 'Cancel direct edit';
  assert.equal(control('Existing local Freedom or Blackhole outbound').props.value, '');
  assert.equal(control('Existing local Freedom or Blackhole outbound').findAllByType('option').length, 5);
  assert.equal(button('Edit outbound direct fields').props.disabled, true);
  await open(); await click(submit); assert.equal(submissions.at(-1), input);
  await open(); await set('redirect', 'cancelled'); await click(cancel); assert.equal(submissions.length, 1);
  await open(); await change('fragment action', 'use'); await change('fragment.length action', 'use'); await change('noises action', 'use');
  await change('noise 1.delay action', 'use'); await click(submit); assert.equal(submissions.at(-1), input);

  await open();
  const common = { domain_strategy: ' UseIP ', redirect: ' host:443 ', user_level: '4294967295', proxy_protocol: '0' };
  for (const [name, value] of Object.entries(common)) await set(name, value);
  await change('fragment action', 'use'); await set('packets', ' tlshello ');
  const ranges = { length: ['-2147483648', '2147483647'], interval: ['0', '0'], max_split: ['99', '-99'] };
  for (const [name, values] of Object.entries(ranges)) {
    await change(`fragment.${name} action`, 'use');
    await set('from', values[0], `fragment.${name}`); await set('to', values[1], `fragment.${name}`);
  }
  await change('noises action', 'use');
  const noiseValues = [{ type: ' custom ', packet: '', apply_to: ' ipv6 ', from: '-2147483648', to: '2147483647' },
    { type: 'str', packet: ' packet two ', apply_to: '', from: '0', to: '-1' }];
  for (let i = 0; i < 2; i++) {
    const group = `Noise ${i + 1}`, values = noiseValues[i];
    for (const name of ['type', 'packet', 'apply_to']) await set(name, values[name], group);
    await change(`noise ${i + 1}.delay action`, 'use', group);
    for (const name of ['from', 'to']) await set(name, values[name], `noise ${i + 1}.delay`);
  }
  await change('type action', 'keep', 'Noise 1'); await change('type action', 'set', 'Noise 1');
  assert.equal(control('packet value', 'Noise 1').props.value, '');
  await change('noises action', 'keep'); await change('noises action', 'use');
  assert.equal(control('packet value', 'Noise 2').props.value, ' packet two ');
  await click(submit);
  const expected = parse(input), f = expected[0].freedom;
  Object.assign(f, common, { user_level: parse(common.user_level), proxy_protocol: parse(common.proxy_protocol) });
  f.fragment.packets = ' tlshello ';
  for (const [name, values] of Object.entries(ranges)) f.fragment[name] = { ...(f.fragment[name] ?? {}), from: parse(values[0]), to: parse(values[1]) };
  for (let i = 0; i < 2; i++) Object.assign(f.noises[i], { type: noiseValues[i].type, packet: noiseValues[i].packet,
    apply_to: noiseValues[i].apply_to, delay: { from: parse(noiseValues[i].from), to: parse(noiseValues[i].to) } });
  assert.deepEqual(submitted(), expected);
  for (const token of ['9007199254740993123', '2.370', '1.20e+30']) assert.ok(submissions.at(-1).includes(token));

  // Stable local row identity keeps every edit when an earlier row is removed.
  await open(); await change('noises action', 'use');
  await set('packet', 'second stays', 'Noise 2'); await change('noise 2.delay action', 'use', 'Noise 2');
  await set('from', '17', 'noise 2.delay'); await click('Add noise');
  await set('type', 'hex', 'Noise 3'); await set('packet', 'third stays', 'Noise 3');
  await click('Remove noise 1');
  assert.equal(control('packet value', 'Noise 1').props.value, 'second stays');
  assert.equal(control('from value', 'noise 1.delay').props.value, '17');
  assert.equal(control('packet value', 'Noise 2').props.value, 'third stays');
  await click(submit);
  assert.deepEqual(submitted()[0].freedom.noises, parse('[{"type":"hex","packet":"second stays","apply_to":"ipv4","delay":{"from":17}},{"type":"hex","packet":"third stays"}]'));

  // Parent Keep/Unset ignores inactive errors and preserves their staged edits.
  await open(); await change('fragment action', 'use'); await change('fragment.length action', 'use');
  await set('from', '2147483648', 'fragment.length'); assert.equal(button(submit).props.disabled, true);
  await change('fragment.length action', 'keep'); assert.equal(button(submit).props.disabled, false);
  await change('fragment.length action', 'use'); assert.equal(control('from value', 'fragment.length').props.value, '2147483648');
  await change('fragment action', 'unset'); assert.equal(button(submit).props.disabled, false);
  await change('fragment action', 'use'); assert.equal(button(submit).props.disabled, true);
  await change('fragment action', 'keep'); await click(submit); assert.equal(submissions.at(-1), input);
  for (const [name, invalid, valid] of [['user_level', '4294967296', '0'], ['proxy_protocol', '1e2', '4294967295']]) {
    await open(2); await set(name, invalid); assert.equal(button(submit).props.disabled, true);
    await set(name, valid); assert.equal(button(submit).props.disabled, false); await click(submit);
    assert.equal(String(submitted()[2].freedom[name]), valid);
  }
  await open(2); await change('fragment action', 'use'); await change('fragment.interval action', 'use');
  for (const invalid of ['-2147483649', '2147483648', '1.0', '1e2', '+1', '01', ' 1', '1\n']) {
    await set('to', invalid, 'fragment.interval'); assert.equal(button(submit).props.disabled, true, invalid);
  }
  await set('to', '-2147483648', 'fragment.interval'); await click(submit);
  assert.deepEqual(submitted()[2].freedom.fragment, parse('{"interval":{"to":-2147483648}}'));
  await open(); await change('fragment action', 'use'); await change('fragment.length action', 'use');
  await change('from action', 'unset', 'fragment.length'); await change('packets action', 'unset'); await click(submit);
  assert.deepEqual(submitted()[0].freedom.fragment.length, parse('{"to":0,"unknown":1.20e+30}'));
  assert.equal(Object.hasOwn(submitted()[0].freedom.fragment, 'packets'), false);
  await open(); await change('noises action', 'use'); await change('packet action', 'unset', 'Noise 1');
  await change('noise 1.delay action', 'unset', 'Noise 1'); await click(submit);
  assert.deepEqual(submitted()[0].freedom.noises[0], parse('{"type":"unknown","apply_to":"","extra":2.370}'));
  await open(); for (const name of Object.keys(common)) await change(`${name} action`, 'unset');
  await change('fragment action', 'unset'); await change('noises action', 'unset'); await click(submit);
  assert.deepEqual(submitted()[0].freedom, parse('{"final_rules":[{"unknown":9007199254740993123}],"unknown":{"empty":{},"nil":null}}'));
  await open(); await change('noises action', 'use'); await click('Remove noise 1'); await click('Remove noise 1'); await click(submit);
  assert.deepEqual(submitted()[0].freedom.noises, []);
  const nullable = parse(input); nullable[2].freedom = { fragment: null, noises: null };
  await update({ outboundsText: stringify(nullable) }); await open(2); await change('fragment action', 'use'); await change('noises action', 'use'); await click(submit);
  assert.deepEqual(submitted()[2].freedom, { fragment: {}, noises: [] });
  await update({ outboundsText: input });

  // Complete final_rules controls share the original Direct Submit.
  await open(); await change('final_rules action', 'use'); await click(submit); assert.equal(submissions.at(-1), input);
  await open(); await change('final_rules action', 'use'); await click('Add final rule');
  await set('action', ' unknown ', 'Final rule 2');
  for (const name of ['network', 'ip']) {
    await change(`${name} action`, 'use', 'Final rule 2');
    for (const value of ['', ' duplicate ', ' duplicate ']) {
      await act(async () => scope('Final rule 2').findAllByType('button').find(e => e.children.join('') === `Add ${name} row`).props.onClick());
      const rows = scope('Final rule 2').findAll(e => e.type === 'input' && e.props['aria-label']?.startsWith(`${name} row `));
      await change(`${name} row ${rows.length}`, value, 'Final rule 2');
    }
    await act(async () => scope('Final rule 2').findAllByType('button').find(e => e.props['aria-label'] === `Remove ${name} row 1`).props.onClick());
    assert.equal(control(`${name} row 1`, 'Final rule 2').props.value, ' duplicate ');
  }
  await change('port action', 'use', 'Final rule 2');
  for (let i = 1; i <= 2; i++) {
    await act(async () => scope('Final rule 2').findAllByType('button').find(e => e.children.includes('Add port')).props.onClick());
    await set('from', i === 1 ? '0' : '4294967295', `Final rule 2 port ${i}`);
    await set('to', i === 1 ? '4294967295' : '0', `Final rule 2 port ${i}`);
  }
  await change('block_delay action', 'use', 'Final rule 2');
  await set('from', '-2147483648', 'Final rule 2 block_delay'); await set('to', '2147483647', 'Final rule 2 block_delay');
  await click('Remove final rule 1');
  assert.equal(control('action value', 'Final rule 1').props.value, ' unknown ');
  assert.equal(control('from value', 'Final rule 1 port 2').props.value, '4294967295');
  await act(async () => scope('Final rule 1').findAllByType('button').find(e => e.props['aria-label'] === 'Remove port 1').props.onClick());
  assert.equal(control('from value', 'Final rule 1 port 1').props.value, '4294967295');
  await change('final_rules action', 'keep'); await change('final_rules action', 'use');
  assert.equal(control('from value', 'Final rule 1 block_delay').props.value, '-2147483648');
  await click(submit);
  const finalExpected = parse(input); finalExpected[0].freedom.final_rules = parse('[{"action":" unknown ","network":[" duplicate "," duplicate "],"ip":[" duplicate "," duplicate "],"port":[{"from":4294967295,"to":0}],"block_delay":{"from":-2147483648,"to":2147483647}}]');
  assert.deepEqual(submitted(), finalExpected);
  // Add supplies only {}; no action, endpoints or optional member defaults.
  await open(2); await change('final_rules action', 'use'); await click('Add final rule'); await click(submit);
  assert.deepEqual(submitted()[2].freedom.final_rules, [{}]);
  await open(); await change('final_rules action', 'use'); await set('action', '', 'Final rule 1');
  await change('port action', 'use', 'Final rule 1');
  await act(async () => scope('Final rule 1').findAllByType('button').find(e => e.children.includes('Add port')).props.onClick());
  for (const bad of ['4294967296', '-1', '+1', '01', '1.0', '1e2', ' 1', '1\n']) {
    await set('from', bad, 'Final rule 1 port 1'); assert.equal(button(submit).props.disabled, true, bad);
  }
  await change('port action', 'keep', 'Final rule 1'); assert.equal(button(submit).props.disabled, false);
  await change('port action', 'use', 'Final rule 1'); assert.equal(button(submit).props.disabled, true);
  await change('final_rules action', 'unset'); assert.equal(button(submit).props.disabled, false);
  await change('final_rules action', 'use'); assert.equal(button(submit).props.disabled, true);
  await change('final_rules action', 'keep'); await click(submit); assert.equal(submissions.at(-1), input);
  await open(); await change('final_rules action', 'use'); await change('block_delay action', 'use', 'Final rule 1');
  await set('to', '2147483648', 'Final rule 1 block_delay'); assert.equal(button(submit).props.disabled, true);
  await change('block_delay action', 'unset', 'Final rule 1'); assert.equal(button(submit).props.disabled, false);
  await change('block_delay action', 'use', 'Final rule 1'); assert.equal(control('to value', 'Final rule 1 block_delay').props.value, '2147483648');
  await set('to', '-2147483648', 'Final rule 1 block_delay'); await change('action action', 'unset', 'Final rule 1'); await click(submit);
  assert.deepEqual(submitted()[0].freedom.final_rules, parse('[{"unknown":9007199254740993123,"block_delay":{"to":-2147483648}}]'));
  await open(); await change('final_rules action', 'use'); await set('action', 'cancel', 'Final rule 1');
  const beforeFinalCancel = submissions.length; await click(cancel); assert.equal(submissions.length, beforeFinalCancel);
  for (const original of [undefined, null, []]) {
    const rows = parse(input); rows[2].freedom.final_rules = original; const text = stringify(rows);
    await update({ outboundsText: text }); await open(2); await click(submit); assert.equal(submissions.at(-1), text);
    await open(2); await change('final_rules action', 'use'); await click(submit); assert.deepEqual(submitted()[2].freedom.final_rules, []);
    await open(2); await change('final_rules action', 'unset'); await click(submit); assert.equal(Object.hasOwn(submitted()[2].freedom, 'final_rules'), false);
  }
  const nestedPresence = parse(input); nestedPresence[2].freedom.final_rules = [{ action: null, network: null, ip: null, port: null, block_delay: null, unknown: parse('2.370') }];
  const nestedText = stringify(nestedPresence); await update({ outboundsText: nestedText }); await open(2); await change('final_rules action', 'use');
  for (const member of ['network', 'ip', 'port', 'block_delay']) await change(`${member} action`, 'use', 'Final rule 1');
  await click(submit); assert.deepEqual(submitted()[2].freedom.final_rules, parse('[{"action":null,"network":[],"ip":[],"port":[],"block_delay":{},"unknown":2.370}]'));
  await open(2); await change('final_rules action', 'use');
  for (const member of ['action', 'network', 'ip', 'port', 'block_delay']) await change(`${member} action`, 'unset', 'Final rule 1');
  await click(submit); assert.deepEqual(submitted()[2].freedom.final_rules, parse('[{"unknown":2.370}]'));
  const unusual = parse(input); unusual[2].freedom.final_rules = [{ action: null, port: [{ from: parse('1e2'), to: null, unknown: false }], block_delay: {} }];
  const unusualText = stringify(unusual); await update({ outboundsText: unusualText }); await open(2); await change('final_rules action', 'use');
  await change('port action', 'use', 'Final rule 1'); await change('block_delay action', 'use', 'Final rule 1'); await click(submit); assert.equal(submissions.at(-1), unusualText);
  await update({ outboundsText: input });

  for (const index of [1, 3]) {
    await open(index); await change('response action', 'use'); await change('response.type action', 'set');
    assert.equal(button(submit).props.disabled, true); assert.ok(!control('response.type value').findAllByType('option').some(e => e.props.value === 'custom'));
    await change('response.type value', 'http'); await change('response action', 'keep'); assert.equal(button(submit).props.disabled, false);
    await change('response action', 'use'); assert.equal(control('response.type value').props.value, 'http'); await click(submit);
    assert.deepEqual(submitted()[index].blackhole.response, index === 1 ? { type: 'http', extra: false } : { type: 'http' });
    await open(index); await change('response action', 'use'); await set('response.type', 'none'); await click(submit);
    assert.equal(submitted()[index].blackhole.response.type, 'none');
    await open(index); await change('response action', 'use'); await change('response.type action', 'unset'); await click(submit);
    assert.deepEqual(submitted()[index].blackhole.response, index === 1 ? { extra: false } : {});
    await open(index); await change('response action', 'unset'); await click(submit); assert.equal(Object.hasOwn(submitted()[index].blackhole, 'response'), false);
  }
  for (const response of [undefined, null, {}, { type: null }, { type: '' }]) {
    const rows = parse(input); rows[3].blackhole.response = response;
    const text = stringify(rows); await update({ outboundsText: text }); await open(3); await click(submit); assert.equal(submissions.at(-1), text);
  }
  await update({ outboundsText: input }); await open(); await set('redirect', 'stale');
  await change('Existing local Freedom or Blackhole outbound', '1'); assert.equal(dialogs().length, 0);
  for (const patch of [{ outboundsText: input + ' ' }, { disabled: true }]) {
    await update({ outboundsText: input, disabled: false }); await open(); await update(patch); assert.equal(dialogs().length, 0);
  }
  const beforeBad = submissions.length;
  for (const text of ['{', 'null', '{}', '[null]', '[{"id":5,"tag":"bad","protocol":"freedom"}]']) {
    await update({ outboundsText: text, disabled: false }); assert.equal(button('Edit outbound direct fields').props.disabled, true);
  }
  for (const [index, path, malformed] of [
    [0, ['freedom', 'final_rules'], {}], [0, ['freedom', 'final_rules'], [null]],
    [0, ['freedom', 'final_rules'], [{ network: [1] }]], [0, ['freedom', 'final_rules'], [{ ip: 'bad' }]],
    [0, ['freedom', 'final_rules'], [{ port: [null] }]], [0, ['freedom', 'final_rules'], [{ block_delay: [] }]],
    [0, ['freedom'], null], [1, ['blackhole'], []], [0, ['freedom', 'fragment'], 1],
    [0, ['freedom', 'fragment', 'length'], '1-2'], [0, ['freedom', 'fragment', 'interval'], []],
    [0, ['freedom', 'fragment', 'max_split'], false], [0, ['freedom', 'noises'], {}],
    [0, ['freedom', 'noises'], [null]], [0, ['freedom', 'noises'], [{ delay: 'bad' }]], [1, ['blackhole', 'response'], false],
  ]) {
    const rows = parse(input); let parent = rows[index]; for (const key of path.slice(0, -1)) parent = parent[key]; parent[path.at(-1)] = malformed;
    await update({ outboundsText: stringify(rows), disabled: false }); await change('Existing local Freedom or Blackhole outbound', String(index));
    assert.equal(button('Edit outbound direct fields').props.disabled, true); assert.equal(dialogs().length, 0);
  }
  assert.equal(submissions.length, beforeBad);
  console.log('OutboundDirectEditor public interactions: PASS (complete fields, nested/list/member presence, exact integers/tokens, stable noises/final_rules, complete final_rules presence/gating, no-op/cancel, shapes and lifecycle)');
} finally {
  if (renderer) await act(async () => renderer.unmount());
  delete globalThis.IS_REACT_ACT_ENVIRONMENT;
  await vite.close();
}
