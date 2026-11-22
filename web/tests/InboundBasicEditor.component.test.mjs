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
  const open = async (index) => { await change('已有本地入站', String(index)); await click('编辑入站基础设置'); };
  const update = async (patch) => { props = { ...props, ...patch }; await act(async () => { renderer.update(React.createElement(InboundBasicEditor, props)); }); };
  const dialog = () => renderer.root.findAll((entry) => entry.props.role === 'dialog');
  // #2174: only failure/late results are simulated here. The successful
  // random response -> pending Set -> Submit/Save chain is the real vg-proof.
  const failedGeneration = { ok: false, error: { code: 'INTERNAL_ERROR', message: 'Generation failed safely', requestId: 'vg-failure' } };
  const lateGeneration = { ok: true, value: { private_key: 'late-private', public_key: 'late-public' } };
  await open(0);
  await change('入站标签', 'explicit-before-failure');
  await change('decryption 操作', 'set'); await change('decryption 值', 'manual-before-failure');
  await change('flow 操作', 'set'); await change('flow 值', 'kept-flow');
  await click('生成 X25519 VLESS Encryption');
  assert.equal(requests.length, 1);
  assert.equal(button('生成 X25519 VLESS Encryption').props.disabled, true);
  assert.equal(button('提交到本地草稿').props.disabled, true);
  assert.equal(button('取消基础设置修改').props.disabled ?? false, false);
  assert.equal(submissions.length, 0);
  await act(async () => requests.at(-1).resolve(failedGeneration));
  assert.match(markup(), /Generation failed safely.*INTERNAL_ERROR.*vg-failure/);
  assert.equal(control('入站标签').props.value, 'explicit-before-failure');
  assert.equal(control('decryption 值').props.value, 'manual-before-failure');
  assert.equal(control('decryption 值').props.type, 'password');
  assert.equal(control('flow 值').props.value, 'kept-flow');
  await click('提交到本地草稿');
  const failedSubmit = parse(input);
  failedSubmit[0].tag = 'explicit-before-failure';
  Object.assign(failedSubmit[0].protocol_config, { decryption: 'manual-before-failure', flow: 'kept-flow' });
  assert.deepEqual(parse(submissions.at(-1)), failedSubmit);
  for (const [label, value] of [['入站标签', 'kept-manual'], ['flow 操作', 'set'], ['入站传输', 'grpc']]) {
    await open(0); await click('生成 X25519 VLESS Encryption'); const request = requests.at(-1);
    await change(label, value); assert.equal(request.signal.aborted, true);
    assert.equal(button('提交到本地草稿').props.disabled, false);
    await act(async () => request.resolve(lateGeneration));
    assert.equal(control(label).props.value, value);
    assert.equal(control('decryption 操作').props.value, 'keep');
    assert.doesNotMatch(markup(), /late-private|Generation failed safely/);
    await click('取消基础设置修改');
  }
  const invalidations = [
    [() => click('取消基础设置修改'), failedGeneration],
    [() => change('已有本地入站', '1'), lateGeneration],
    [() => update({ client: { ...generationClient } }), failedGeneration],
    [() => update({ inboundsText: input + ' ' }), lateGeneration],
    [() => update({ outboundsText: outbounds + ' ' }), failedGeneration],
    [() => update({ disabled: true }), lateGeneration],
  ];
  for (const [invalidate, result] of invalidations) {
    await update({ inboundsText: input, outboundsText: outbounds, disabled: false, client: generationClient });
    await open(0); await click('生成 X25519 VLESS Encryption'); const request = requests.at(-1);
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
    await open(0); await change('入站传输', kind);
    assert.doesNotMatch(markup(), /private-certificate-path|private-reality-key|Security:/);
    await click('提交到本地草稿');
    const expected = parse(combinationText);
    expected[0].transport = { Kind: kind, [arm]: {}, unknown: parse('{"nil":null,"decimal":2.370}') };
    assert.deepEqual(parse(submissions.at(-1)), expected);
    assert.match(submissions.at(-1), /900719925474099312[34]|2\.370/);
  }
  const fromWS = combinationText.replace('"Kind":"raw"', '"Kind":"ws"');
  await update({ inboundsText: fromWS }); await open(0); await change('入站传输','raw'); await click('提交到本地草稿');
  const rawExpected = parse(fromWS); rawExpected[0].transport = { Kind:'raw', Raw:{}, unknown:parse('{"nil":null,"decimal":2.370}') };
  assert.deepEqual(parse(submissions.at(-1)), rawExpected);
  await update({ inboundsText: combinationText });
  for (const [kind, arm] of [['none',null],['reality','Reality']]) {
    await open(0); await change('入站安全',kind);
    assert.doesNotMatch(markup(), /private-certificate-path|private-reality-key|Transport:/);
    await click('提交到本地草稿');
    const expected = parse(combinationText); expected[0].security = { Kind:kind, unknown:parse('9007199254740993124'), ...(arm ? {[arm]:{}} : {}) };
    assert.deepEqual(parse(submissions.at(-1)), expected);
  }
  await open(0); await change('入站传输','grpc'); await change('入站安全','none');
  await change('入站传输','raw'); await change('入站安全','tls');
  assert.equal(renderer.root.findAll(e=>e.props.role==='status').length,0);
  await click('提交到本地草稿'); assert.equal(submissions.at(-1),combinationText);
  await open(0); await change('入站传输','ws'); await change('入站安全','reality');
  assert.equal(button('提交到本地草稿').props.disabled,true);
  assert.match(markup(),/REALITY 不兼容 WebSocket/);
  assert.equal(control('入站传输').props.value,'ws'); assert.equal(control('入站安全').props.value,'reality');
  await change('入站传输','grpc'); await click('提交到本地草稿');
  const corrected = parse(combinationText);
  corrected[0].transport={Kind:'grpc',GRPC:{},unknown:parse('{"nil":null,"decimal":2.370}')};
  corrected[0].security={Kind:'reality',Reality:{},unknown:parse('9007199254740993124')};
  assert.deepEqual(parse(submissions.at(-1)), corrected);
  const existingIncompatible = combinationText.replace('"Kind":"raw"','"Kind":"ws"').replace('"Kind":"tls"','"Kind":"reality"');
  await update({inboundsText:existingIncompatible}); await open(0); await change('入站标签','basic-allowed'); await click('提交到本地草稿');
  const basicAllowed = parse(existingIncompatible); basicAllowed[0].tag='basic-allowed';
  assert.deepEqual(parse(submissions.at(-1)), basicAllowed);
  for (const group of ['transport','security']) for (const shape of ['absent','null','[]','9007199254740993125','"original"','{}','{"Kind":"unknown"}']) {
    const expected = parse(combinationText); delete expected[0][group]; if(shape!=='absent')expected[0][group]=parse(shape);
    const text=stringify(expected); await update({inboundsText:text}); await open(0);
    assert.match(markup(),/组合无法编辑|传输与安全必须/);
    assert.equal(renderer.root.findAll(e=>e.props['aria-label']==='入站传输'||e.props['aria-label']==='入站安全').length,0);
    await change('入站标签','basic-and-protocol-allowed'); await change('flow 操作','set'); await change('flow 值','edited-flow');
    await click('提交到本地草稿'); expected[0].tag='basic-and-protocol-allowed'; expected[0].protocol_config.flow='edited-flow';
    assert.deepEqual(parse(submissions.at(-1)), expected);
  }
  await update({inboundsText:combinationText});await open(0);await change('入站传输','grpc');await change('入站安全','none');
  const cancelCount=submissions.length;await click('取消基础设置修改');assert.equal(submissions.length,cancelCount);
  await open(1);assert.equal(renderer.root.findAll(e=>e.props['aria-label']==='入站传输').length,0);await click('提交到本地草稿');
  assert.equal(submissions.at(-1),combinationText);
  submissions.length=0; await update({inboundsText:input});
  // Original Basic is the public seam: one Submit carries both field groups.
  await open(0);
  await change('入站标签', 'common-submit');
  await change('入站监听地址', '127.0.0.3');
  await change('入站端口', '2443');
  await change('入站默认出站', '0');
  await change('decryption 操作', 'set');
  await change('decryption 值', ' synthetic-decryption ');
  assert.equal(control('decryption 值').props.type, 'password');
  await change('flow 操作', 'set');
  await change('flow 值', 'xtls-rprx-vision');
  await change('入站传输', 'grpc');
  await change('入站安全', 'tls');
  assert.match(markup(), /ws → grpc/);
  assert.match(markup(), /none → tls/);
  assert.match(markup(), /清除.*原有参数.*对应表单.*保存/i);
  assert.equal(submissions.length, 0);
  await click('提交到本地草稿');
  const together = parse(input);
  Object.assign(together[0], { tag: 'common-submit', listen: '127.0.0.3', port: 2443, default_outbound_id: ' direct/opaque ? ' });
  Object.assign(together[0].protocol_config, { decryption: ' synthetic-decryption ', flow: 'xtls-rprx-vision' });
  together[0].transport = { Kind: 'grpc', GRPC: {} };
  together[0].security = { Kind: 'tls', TLS: {} };
  assert.equal(stringify(parse(submissions.at(-1))), stringify(together));
  await open(0);
  await change('flow 操作', 'unset'); // absent Unset is a byte-exact no-op
  await click('提交到本地草稿');
  assert.equal(submissions.at(-1), input);
  await open(0);
  await change('decryption 操作', 'set');
  await change('decryption 值', 'cancelled-protocol');
  const beforeCancel = submissions.length;
  await click('取消基础设置修改');
  assert.equal(submissions.length, beforeCancel);
  const unusual = input.replace('"huge":9007199254740993123', '"decryption":null,"flow":9007199254740993124,"huge":9007199254740993123');
  await update({ inboundsText: unusual });
  await open(0);
  await click('提交到本地草稿');
  assert.equal(submissions.at(-1), unusual); // Keep retains invalid/unknown original values
  await open(0);
  await change('decryption 操作', 'set');
  await change('decryption 值', '');
  await change('flow 操作', 'set');
  await change('flow 值', '  unknown-flow  ');
  await change('flow 操作', 'keep');
  await change('flow 操作', 'set');
  assert.equal(control('flow 值').props.value, '  unknown-flow  ');
  await click('提交到本地草稿');
  const replaced = parse(unusual); Object.assign(replaced[0].protocol_config, { decryption: '', flow: '  unknown-flow  ' });
  assert.equal(stringify(parse(submissions.at(-1))), stringify(replaced));
  const storedStrings = stringify(replaced, null, 2);
  await update({ inboundsText: storedStrings });
  await open(0);
  await change('decryption 操作', 'set');
  await change('flow 操作', 'set');
  await click('提交到本地草稿');
  assert.equal(submissions.at(-1), storedStrings); // explicit same strings do not reformat
  await open(0);
  await change('flow 操作', 'unset');
  await click('提交到本地草稿');
  delete replaced[0].protocol_config.flow;
  assert.equal(stringify(parse(submissions.at(-1))), stringify(replaced));
  const secretInput = storedStrings.replace('"decryption": ""', '"decryption": "synthetic-stored-decryption"');
  await update({ inboundsText: secretInput });
  await open(0);
  assert.doesNotMatch(markup(), /synthetic-stored-decryption/);
  assert.match(markup(), /已保存的值（已隐藏）/);
  await change('decryption 操作', 'set');
  assert.equal(control('decryption 值').props.value, 'synthetic-stored-decryption');
  assert.equal(control('decryption 值').props.type, 'password');
  await click('取消基础设置修改');
  for (const shape of ['absent', 'null', '[]', '9007199254740993125', '"original"']) {
    const rows = parse(input); delete rows[0].protocol_config;
    const text = shape === 'absent' ? stringify(rows) : stringify(rows).replace('"port":0', `"port":0,"protocol_config":${shape}`);
    await update({ inboundsText: text }); await open(0);
    assert.match(markup(), /protocol_config 必须是对象/);
    assert.equal(button('生成 X25519 VLESS Encryption'), undefined);
    assert.equal(renderer.root.findAll(e => e.props['aria-label'] === 'decryption 操作').length, 0);
    await change('入站标签', 'basic-still-works'); await click('提交到本地草稿');
    const expected = parse(text); expected[0].tag = 'basic-still-works';
    assert.equal(stringify(parse(submissions.at(-1))), stringify(expected));
  }
  await update({ inboundsText: input }); await open(1);
  assert.equal(button('生成 X25519 VLESS Encryption'), undefined);
  assert.equal(renderer.root.findAll(e => e.props['aria-label'] === 'flow 操作').length, 0);
  await click('取消基础设置修改');
  submissions.length = 0;
  assert.equal(control('已有本地入站').findAllByType('option').length, 3);
  assert.match(markup(), /inbound\/opaque|hysteria2/);
  await open(0);
  assert.match(markup(), /本地出站中缺失/);
  assert.equal(control('入站默认出站').props.value, 'missing');
  assert.equal(control('入站监听地址').props.value, '');
  await click('提交到本地草稿');
  assert.equal(submissions.at(-1), input); // No-op retains even formatting and absent fields.
  await open(0);
  await change('入站标签', 'cancelled');
  await click('取消基础设置修改');
  assert.equal(submissions.length, 1);
  await open(0);
  await change('入站标签', ' tag stays spaced ');
  await click('提交到本地草稿'); // Unedited port=0 and dangling default are backend concerns.
  const expected = parse(input); expected[0].tag = ' tag stays spaced ';
  assert.equal(stringify(parse(submissions.at(-1))), stringify(expected));
  assert.equal(Object.hasOwn(parse(submissions.at(-1))[0], 'listen'), false);
  assert.match(submissions.at(-1), /9007199254740993123|2\.370/);
  await open(0);
  for (const invalid of ['0', '65536', '1.5', '', '-1']) {
    // '0' is unchanged and therefore valid; other edits must be bounded integers.
    await change('入站端口', invalid);
    assert.equal(button('提交到本地草稿').props.disabled, invalid !== '0');
  }
  await change('入站端口', '443');
  await change('入站监听地址', '127.0.0.2');
  await change('入站标签', 'new-tag');
  await change('入站默认出站', '0');
  await click('提交到本地草稿');
  const changed = parse(input); Object.assign(changed[0], { tag: 'new-tag', port: 443, listen: '127.0.0.2', default_outbound_id: ' direct/opaque ? ' });
  assert.equal(stringify(parse(submissions.at(-1))), stringify(changed));
  await open(1);
  await click('提交到本地草稿');
  assert.equal(submissions.at(-1), input); // explicit null remains null on untouched fields.
  await open(1);
  await change('入站端口', '9443');
  await click('提交到本地草稿');
  const hy2 = parse(submissions.at(-1));
  assert.equal(hy2[1].listen, null); assert.equal(hy2[1].default_outbound_id, null);
  assert.equal(stringify(hy2[0]), stringify(parse(input)[0]));
  await open(0);
  await change('入站默认出站', '');
  await click('提交到本地草稿');
  assert.equal(parse(submissions.at(-1))[0].default_outbound_id, '');

  await open(0);
  await change('入站标签', 'stale');
  await change('已有本地入站', '1');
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
    assert.match(markup(), /无法编辑基础设置/);
    assert.equal(control('已有本地入站').props.disabled, true);
    assert.equal(button('编辑入站基础设置').props.disabled, true);
  }
  assert.equal(submissions.length, before);
  console.log('InboundBasicEditor public interactions: PASS (lossless two-P0 edits, no-op/cancel, real ID choices, invalid JSON/shape and stale form isolation)');
} finally {
  if (renderer) await act(async () => renderer.unmount());
  delete globalThis.IS_REACT_ACT_ENVIRONMENT;
  await vite.close();
}
