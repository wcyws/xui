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
  const { InboundXHTTPEditor } = await vite.ssrLoadModule('/src/features/xray/InboundXHTTPEditor.tsx');
  const input = `[
    {"id":" inbound/opaque ? ","tag":"xhttp-original","protocol":"vless","port":443,
      "protocol_config":{"big":9007199254740993123,"decimal":2.370,"nil":null,"flag":false},
      "transport":{"Kind":"xhttp","Raw":null,"XHTTP":{"Mode":null,"Host":"","Path":null,"Headers":{},
        "XPaddingObfsMode":false,"XPaddingBytes":0,"SessionIDLength":"+008-+004","ScMaxBufferedPosts":9223372036854775807,
        "NoSSEHeader":false,"ServerMaxHeaderBytes":0,"XPaddingKey":"kept-obfs-key","ScStreamUpServerSecs":"80-20",
        "unknown":{"huge":9007199254740993124,"empty":"","flag":false}}},
      "security":{"Kind":"none","TLS":null},"sockopt":{"mark":0},"final_mask":{"quicParams":null},
      "xmux":{"maxConcurrency":"16-32","maxConnections":"3","hKeepAlivePeriod":-9223372036854775808,"unknown":null},
      "profile_refs":[{"profile_id":"original"}],"ui_only_fields":{"label":"keep"}},
    {"id":"second","tag":"second","protocol":"vless","port":8443,"transport":{"Kind":"xhttp","XHTTP":{}},"xmux":null},
    {"id":"ws","tag":"ws","protocol":"vless","transport":{"Kind":"ws","WS":{}}},
    {"id":"hy2","tag":"hy2","protocol":"hysteria2","transport":{"Kind":"xhttp","XHTTP":{}}}
  ]`;
  const submissions = [];
  let props = { inboundsText: input, disabled: false, onSubmit: (text) => submissions.push(text) };
  await act(async () => { renderer = create(React.createElement(InboundXHTTPEditor, props)); });
  const markup = () => JSON.stringify(renderer.toJSON());
  const control = (label) => renderer.root.find((entry) => ['input', 'select'].includes(entry.type) && entry.props['aria-label'] === label);
  const button = (label) => renderer.root.findAllByType('button').find((entry) => entry.children.includes(label) || entry.props['aria-label'] === label);
  const change = async (label, value) => { await act(async () => { control(label).props.onChange({ target: { value } }); }); };
  const click = async (label) => { assert.equal(button(label).props.disabled ?? false, false); await act(async () => { button(label).props.onClick(); }); };
  const open = async (index = 0) => { await change('Existing local XHTTP inbound', String(index)); await click('Edit inbound XHTTP fields'); };
  const set = async (name, value, type) => {
    await change(`${name} action`, 'set');
    if (type) await change(`${name} type`, type);
    await change(`${name} value`, value);
  };
  const update = async (patch) => { props = { ...props, ...patch }; await act(async () => { renderer.update(React.createElement(InboundXHTTPEditor, props)); }); };
  const dialogs = () => renderer.root.findAll((entry) => entry.props.role === 'dialog');
  assert.equal(control('Existing local XHTTP inbound').findAllByType('option').length, 3);
  await open();
  assert.equal(renderer.root.findAllByType('select').filter((entry) => entry.props['aria-label']?.endsWith(' action')).length, 33);
  assert.match(markup(), /Original:|absent|null|9223372036854775807|-9223372036854775808|Client request headers/);
  await click('Submit XHTTP to local Draft');
  assert.equal(submissions.at(-1), input); // Keep is byte-for-byte no-op, including null Mode and conflicting XMUX.
  await open(); await set('Host', 'cancelled'); await click('Cancel XHTTP edit');
  assert.equal(submissions.length, 1);
  await open(); await set('Mode', 'stream-one'); await set('XPaddingObfsMode', 'false');
  await click('Submit XHTTP to local Draft');
  const modeOnly = parse(input); modeOnly[0].transport.XHTTP.Mode = 'stream-one';
  assert.equal(stringify(parse(submissions.at(-1))), stringify(modeOnly));
  assert.match(submissions.at(-1), /kept-obfs-key|80-20|9223372036854775807|2\.370/);

  const strings = { Host: ' host.example ', Path: '/new/path?', Mode: 'packet-up', XPaddingKey: 'x-padding',
    XPaddingHeader: 'X-Padding-New', XPaddingPlacement: 'header', XPaddingMethod: 'tokenish',
    SessionIDPlacement: 'header', SessionIDKey: 'X-Session', SessionIDTable: 'Base62',
    SeqPlacement: 'query', SeqKey: 'seq', UplinkDataPlacement: 'header', UplinkDataKey: 'X-Data', UplinkHTTPMethod: 'gEt' };
  const ranges = { XPaddingBytes: ['160-128', 'text'], SessionIDLength: ['+008-+004', 'text'],
    UplinkChunkSize: ['-2147483648', 'integer'], ScMaxEachPostBytes: ['2147483647', 'integer'],
    ScMinPostsIntervalMs: ['-7--19', 'text'], ScStreamUpServerSecs: ['', 'text'] };
  const xmux = { maxConcurrency: '32-16', maxConnections: '', cMaxReuseTimes: '-3--9',
    hMaxRequestTimes: 'original illegal text', hMaxReusableSecs: '+001-+000', hKeepAlivePeriod: '9223372036854775807' };
  await open();
  for (const [name, value] of Object.entries(strings)) await set(name, value);
  for (const [name, [value, type]] of Object.entries(ranges)) await set(name, value, type);
  for (const [name, value] of Object.entries({ XPaddingObfsMode: 'true', NoGRPCHeader: 'false', NoSSEHeader: 'true',
    ScMaxBufferedPosts: '-9223372036854775808', ServerMaxHeaderBytes: '-2147483648', ...xmux })) await set(name, value);
  await change('Headers action', 'set');
  await click('Add header'); await change('Headers key 1', 'Custom'); await change('Headers value 1', '');
  await click('Add header'); await change('Headers key 2', 'Second'); await change('Headers value 2', ' value ');
  await click('Submit XHTTP to local Draft');
  const all = parse(submissions.at(-1)), expected = parse(input), x = expected[0].transport.XHTTP;
  Object.assign(x, strings, { XPaddingObfsMode: true, NoGRPCHeader: false, NoSSEHeader: true,
    ScMaxBufferedPosts: parse('-9223372036854775808'), ServerMaxHeaderBytes: parse('-2147483648'), Headers: { Custom: '', Second: ' value ' } });
  for (const [name, [value, type]] of Object.entries(ranges)) x[name] = type === 'text' ? value : parse(value);
  Object.assign(expected[0].xmux, xmux, { hKeepAlivePeriod: parse(xmux.hKeepAlivePeriod) });
  assert.deepEqual(all, expected); // Only the 33 explicit fields in one target differ.
  assert.equal(stringify(all[1]), stringify(parse(input)[1]));
  assert.equal(all[0].transport.XHTTP.SessionIDLength, '+008-+004');
  assert.equal(all[0].transport.XHTTP.ScMinPostsIntervalMs, '-7--19');
  assert.equal(Object.hasOwn(all[0].transport.XHTTP, 'xmux'), false);

  await open();
  await set('Host', ''); await change('Path action', 'unset'); await change('NoSSEHeader action', 'unset');
  await change('XPaddingKey action', 'unset'); await change('maxConcurrency action', 'unset');
  await change('Headers action', 'set'); // no rows remain after explicit removal => {}
  await click('Submit XHTTP to local Draft');
  const unset = parse(input);
  for (const name of ['Path', 'NoSSEHeader', 'XPaddingKey']) delete unset[0].transport.XHTTP[name];
  delete unset[0].xmux.maxConcurrency;
  assert.equal(stringify(parse(submissions.at(-1))), stringify(unset));
  assert.equal(parse(submissions.at(-1))[0].xmux.maxConnections, '3');
  await open(); await change('SessionIDKey action', 'unset'); await set('Host', '');
  await click('Submit XHTTP to local Draft'); assert.equal(submissions.at(-1), input); // unset absent and same-value Set preserve text.
  await open(); await change('Headers action', 'set'); await click('Add header');
  await change('Headers key 1', 'hOsT'); await change('Headers value 1', 'backend-rejects');
  await click('Submit XHTTP to local Draft');
  assert.equal(parse(submissions.at(-1))[0].transport.XHTTP.Headers.hOsT, 'backend-rejects'); // Real backend combination checks stay there.
  await open(); await change('Headers action', 'set'); await click('Add header'); await click('Remove header 1');
  await click('Submit XHTTP to local Draft'); assert.equal(submissions.at(-1), input);

  // Only edited representations are checked; signed endpoints, reverse/zero and exact int64 boundaries are expressible.
  await open(1);
  for (const [name, invalids, valids, type] of [
    ['XPaddingBytes', ['1.2', '1e2', '{}', '2147483648', '+1', '01', '1\n', ''], ['0', '-0', '-2147483648', '2147483647'], 'integer'],
    ['SessionIDLength', ['1.2', '{}', '1e2', '2147483648-1', '1--2147483649', ' 1-2 ', '1-2\n'], ['', '+000', '0-0', '9-2', '-7--19', '+2147483647--2147483648'], 'text'],
    ['ScMaxBufferedPosts', ['9223372036854775808', '-9223372036854775809', '1e3', '1.5', '+1', '01', ''], ['-9223372036854775808', '9223372036854775807', '0'], null],
    ['hKeepAlivePeriod', ['9223372036854775808', '1.5'], ['-9223372036854775808', '9223372036854775807'], null],
    ['ServerMaxHeaderBytes', ['2147483648', '-2147483649', '1e2'], ['-2147483648', '2147483647', '0'], null],
  ]) {
    for (const value of invalids) { await set(name, value, type); assert.equal(button('Submit XHTTP to local Draft').props.disabled, true, `${name}: ${value}`); }
    for (const value of valids) { await set(name, value, type); assert.equal(button('Submit XHTTP to local Draft').props.disabled, false, `${name}: ${value}`); }
    await change(`${name} action`, 'keep');
  }
  await set('NoGRPCHeader', 'false'); await set('Mode', ''); await set('XPaddingBytes', '0', 'integer');
  await set('hKeepAlivePeriod', '-9223372036854775808');
  await click('Submit XHTTP to local Draft');
  const created = parse(submissions.at(-1))[1];
  assert.equal(stringify(created.xmux), '{"hKeepAlivePeriod":-9223372036854775808}');
  assert.equal(stringify(created.transport.XHTTP), '{"Mode":"","XPaddingBytes":0,"NoGRPCHeader":false}');
  await open(1); await change('maxConnections action', 'unset');
  await click('Submit XHTTP to local Draft'); assert.equal(submissions.at(-1), input); // Does not replace null XMUX with {}.
  const absent = parse(input); delete absent[1].xmux;
  await update({ inboundsText: stringify(absent) }); await open(1); await set('maxConnections', '');
  await click('Submit XHTTP to local Draft'); assert.equal(stringify(parse(submissions.at(-1))[1].xmux), '{"maxConnections":""}');

  await update({ inboundsText: input });
  await open(); await set('Host', 'stale'); await change('Existing local XHTTP inbound', '1');
  assert.equal(dialogs().length, 0);
  for (const patch of [{ inboundsText: input + ' ' }, { disabled: true }]) {
    await update({ inboundsText: input, disabled: false }); await open(); await update(patch);
    assert.equal(dialogs().length, 0);
  }
  const beforeBad = submissions.length;
  for (const value of ['{', 'null', '{}', '[null]', '[{"id":4,"tag":"bad","protocol":"vless"}]']) {
    await update({ inboundsText: value, disabled: false }); assert.match(markup(), /Cannot edit XHTTP fields/);
    assert.equal(control('Existing local XHTTP inbound').props.disabled, true);
  }
  for (const malformed of [{ XHTTP: null }, { XHTTP: [] }, { XHTTP: 5 }, { xmux: [] }, { xmux: false }, { xmux: 0 }]) {
    const bad = parse(input);
    if (Object.hasOwn(malformed, 'XHTTP')) bad[0].transport.XHTTP = malformed.XHTTP;
    else bad[0].xmux = malformed.xmux;
    await update({ inboundsText: stringify(bad), disabled: false }); await change('Existing local XHTTP inbound', '0');
    assert.match(markup(), /Cannot edit XHTTP fields/); assert.equal(button('Edit inbound XHTTP fields').props.disabled, true);
  }
  // Unknown/illegal fields keep their value until an explicit user Set/Unset.
  const unknown = parse(input); unknown[0].transport.XHTTP.Headers = ['bad']; unknown[0].transport.XHTTP.UplinkChunkSize = {};
  unknown[0].transport.XHTTP.Mode = 'unsupported';
  await update({ inboundsText: stringify(unknown) }); await open(); await click('Submit XHTTP to local Draft');
  assert.equal(submissions.at(-1), stringify(unknown));
  assert.equal(submissions.length, beforeBad + 1);
  console.log('InboundXHTTPEditor public interactions: PASS (33 fields, Keep/Set/Unset, exact range/int64/presence, sibling XMUX, only target, no-op/cancel, JSON/shape and stale input isolation)');
} finally {
  if (renderer) await act(async () => renderer.unmount());
  delete globalThis.IS_REACT_ACT_ENVIRONMENT;
  await vite.close();
}
