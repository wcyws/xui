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
  const requests = [];
  const generationClient = { generateRealityKeyPair: signal => new Promise(resolve => requests.push({ signal, resolve })) };
  let props = { client: generationClient, inboundsText: input, outboundsText: outbounds, disabled: false,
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
  // #2174: only failure/late results are simulated here. The successful
  // random response -> pending Set -> Submit/Save chain is the real vg-proof.
  const failedGeneration = { ok: false, error: { code: 'INTERNAL_ERROR', message: 'Generation failed safely', requestId: 'vg-failure' } };
  const lateGeneration = { ok: true, value: { private_key: 'late-private', public_key: 'late-public' } };
  await open(0);
  await change('Inbound tag', 'explicit-before-failure');
  await change('decryption action', 'set'); await change('decryption value', 'manual-before-failure');
  await change('flow action', 'set'); await change('flow value', 'kept-flow');
  await click('Generate X25519 VLESS Encryption');
  assert.equal(requests.length, 1);
  assert.equal(button('Generate X25519 VLESS Encryption').props.disabled, true);
  assert.equal(button('Submit to local Draft').props.disabled, true);
  assert.equal(button('Cancel basic edit').props.disabled ?? false, false);
  assert.equal(submissions.length, 0);
  await act(async () => requests.at(-1).resolve(failedGeneration));
  assert.match(markup(), /Generation failed safely.*INTERNAL_ERROR.*vg-failure/);
  assert.equal(control('Inbound tag').props.value, 'explicit-before-failure');
  assert.equal(control('decryption value').props.value, 'manual-before-failure');
  assert.equal(control('decryption value').props.type, 'password');
  assert.equal(control('flow value').props.value, 'kept-flow');
  await click('Submit to local Draft');
  const failedSubmit = parse(input);
  failedSubmit[0].tag = 'explicit-before-failure';
  Object.assign(failedSubmit[0].protocol_config, { decryption: 'manual-before-failure', flow: 'kept-flow' });
  assert.deepEqual(parse(submissions.at(-1)), failedSubmit);
  for (const [label, value] of [['Inbound tag', 'kept-manual'], ['flow action', 'set'], ['Inbound transport', 'grpc']]) {
    await open(0); await click('Generate X25519 VLESS Encryption'); const request = requests.at(-1);
    await change(label, value); assert.equal(request.signal.aborted, true);
    assert.equal(button('Submit to local Draft').props.disabled, false);
    await act(async () => request.resolve(lateGeneration));
    assert.equal(control(label).props.value, value);
    assert.equal(control('decryption action').props.value, 'keep');
    assert.doesNotMatch(markup(), /late-private|Generation failed safely/);
    await click('Cancel basic edit');
  }
  const invalidations = [
    [() => click('Cancel basic edit'), failedGeneration],
    [() => change('Existing local inbound', '1'), lateGeneration],
    [() => update({ client: { ...generationClient } }), failedGeneration],
    [() => update({ inboundsText: input + ' ' }), lateGeneration],
    [() => update({ outboundsText: outbounds + ' ' }), failedGeneration],
    [() => update({ disabled: true }), lateGeneration],
  ];
  for (const [invalidate, result] of invalidations) {
    await update({ inboundsText: input, outboundsText: outbounds, disabled: false, client: generationClient });
    await open(0); await click('Generate X25519 VLESS Encryption'); const request = requests.at(-1);
    await invalidate(); assert.equal(request.signal.aborted, true); assert.equal(dialog().length, 0);
    await act(async () => request.resolve(result));
    assert.equal(dialog().length, 0); assert.doesNotMatch(markup(), /late-private|Generation failed safely/);
  }
  await update({ inboundsText: input, outboundsText: outbounds, disabled: false, client: generationClient });
  submissions.length = 0;
  // Combination changes replace only explicitly changed known arms.
  const combinationText = `[{"id":"combination","tag":"existing","protocol":"vless","port":443,
    "protocol_config":{"decryption":"none","flow":"kept-flow","huge":9007199254740993123},
    "transport":{"Kind":"raw","Raw":{"original":true},"XHTTP":null,"WS":[],"GRPC":false,"Hysteria":7,"unknown":{"nil":null,"decimal":2.370}},
    "security":{"Kind":"tls","TLS":{"Certificates":[{"keyFile":"private-certificate-path"}]},"Reality":{"PrivateKey":"private-reality-key"},"unknown":9007199254740993124},
    "sockopt":{"mark":0},"xmux":{"hKeepAlivePeriod":0},"final_mask":{"quicParams":null},"profile_refs":[],"ui_only_fields":{"keep":null}},
    {"id":"neighbor","tag":"neighbor","protocol":"hysteria2","port":8443,"transport":{"Kind":"hysteria","Hysteria":{"Version":2}},"security":{"Kind":"tls","TLS":{}}}]`;
  await update({ inboundsText: combinationText });
  for (const [kind, arm] of [['xhttp','XHTTP'], ['ws','WS'], ['grpc','GRPC']]) {
    await open(0); await change('Inbound transport', kind);
    assert.doesNotMatch(markup(), /private-certificate-path|private-reality-key|Security:/);
    await click('Submit to local Draft');
    const expected = parse(combinationText);
    expected[0].transport = { Kind: kind, [arm]: {}, unknown: parse('{"nil":null,"decimal":2.370}') };
    assert.deepEqual(parse(submissions.at(-1)), expected);
    assert.match(submissions.at(-1), /900719925474099312[34]|2\.370/);
  }
  const fromWS = combinationText.replace('"Kind":"raw"', '"Kind":"ws"');
  await update({ inboundsText: fromWS }); await open(0); await change('Inbound transport','raw'); await click('Submit to local Draft');
  const rawExpected = parse(fromWS); rawExpected[0].transport = { Kind:'raw', Raw:{}, unknown:parse('{"nil":null,"decimal":2.370}') };
  assert.deepEqual(parse(submissions.at(-1)), rawExpected);
  await update({ inboundsText: combinationText });
  for (const [kind, arm] of [['none',null],['reality','Reality']]) {
    await open(0); await change('Inbound security',kind);
    assert.doesNotMatch(markup(), /private-certificate-path|private-reality-key|Transport:/);
    await click('Submit to local Draft');
    const expected = parse(combinationText); expected[0].security = { Kind:kind, unknown:parse('9007199254740993124'), ...(arm ? {[arm]:{}} : {}) };
    assert.deepEqual(parse(submissions.at(-1)), expected);
  }
  await open(0); await change('Inbound transport','grpc'); await change('Inbound security','none');
  await change('Inbound transport','raw'); await change('Inbound security','tls');
  assert.equal(renderer.root.findAll(e=>e.props.role==='status').length,0);
  await click('Submit to local Draft'); assert.equal(submissions.at(-1),combinationText);
  await open(0); await change('Inbound transport','ws'); await change('Inbound security','reality');
  assert.equal(button('Submit to local Draft').props.disabled,true);
  assert.match(markup(),/REALITY 不兼容 WebSocket/);
  assert.equal(control('Inbound transport').props.value,'ws'); assert.equal(control('Inbound security').props.value,'reality');
  await change('Inbound transport','grpc'); await click('Submit to local Draft');
  const corrected = parse(combinationText);
  corrected[0].transport={Kind:'grpc',GRPC:{},unknown:parse('{"nil":null,"decimal":2.370}')};
  corrected[0].security={Kind:'reality',Reality:{},unknown:parse('9007199254740993124')};
  assert.deepEqual(parse(submissions.at(-1)), corrected);
  const existingIncompatible = combinationText.replace('"Kind":"raw"','"Kind":"ws"').replace('"Kind":"tls"','"Kind":"reality"');
  await update({inboundsText:existingIncompatible}); await open(0); await change('Inbound tag','basic-allowed'); await click('Submit to local Draft');
  const basicAllowed = parse(existingIncompatible); basicAllowed[0].tag='basic-allowed';
  assert.deepEqual(parse(submissions.at(-1)), basicAllowed);
  for (const group of ['transport','security']) for (const shape of ['absent','null','[]','9007199254740993125','"original"','{}','{"Kind":"unknown"}']) {
    const expected = parse(combinationText); delete expected[0][group]; if(shape!=='absent')expected[0][group]=parse(shape);
    const text=stringify(expected); await update({inboundsText:text}); await open(0);
    assert.match(markup(),/Combination is not editable/);
    assert.equal(renderer.root.findAll(e=>e.props['aria-label']==='Inbound transport'||e.props['aria-label']==='Inbound security').length,0);
    await change('Inbound tag','basic-and-protocol-allowed'); await change('flow action','set'); await change('flow value','edited-flow');
    await click('Submit to local Draft'); expected[0].tag='basic-and-protocol-allowed'; expected[0].protocol_config.flow='edited-flow';
    assert.deepEqual(parse(submissions.at(-1)), expected);
  }
  await update({inboundsText:combinationText});await open(0);await change('Inbound transport','grpc');await change('Inbound security','none');
  const cancelCount=submissions.length;await click('Cancel basic edit');assert.equal(submissions.length,cancelCount);
  await open(1);assert.equal(renderer.root.findAll(e=>e.props['aria-label']==='Inbound transport').length,0);await click('Submit to local Draft');
  assert.equal(submissions.at(-1),combinationText);
  submissions.length=0; await update({inboundsText:input});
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
    assert.equal(button('Generate X25519 VLESS Encryption'), undefined);
    assert.equal(renderer.root.findAll(e => e.props['aria-label'] === 'decryption action').length, 0);
    await change('Inbound tag', 'basic-still-works'); await click('Submit to local Draft');
    const expected = parse(text); expected[0].tag = 'basic-still-works';
    assert.equal(stringify(parse(submissions.at(-1))), stringify(expected));
  }
  await update({ inboundsText: input }); await open(1);
  assert.equal(button('Generate X25519 VLESS Encryption'), undefined);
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
