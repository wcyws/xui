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
  const { OutboundVLESSXHTTPEditor } = await vite.ssrLoadModule('/src/features/xray/OutboundVLESSXHTTPEditor.tsx');
  const inboundInput = `[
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
  const input = stringify(parse(inboundInput).map((row) => {
    const { transport, security, ...rest } = row;
    return { ...rest, vless: { id: 'ordinary-auth', address: 'upstream.example', port: parse('443'), encryption: 'none',
      transport, security: security ?? { Kind: 'none' }, unknown: parse('9.020e+30') } };
  }));
  const submissions = [];
  let props = { outboundsText: input, disabled: false, onSubmit: (text) => submissions.push(text) };
  await act(async () => { renderer = create(React.createElement(OutboundVLESSXHTTPEditor, props)); });
  const markup = () => JSON.stringify(renderer.toJSON());
  const control = (label) => renderer.root.find((entry) => ['input', 'select'].includes(entry.type) && entry.props['aria-label'] === label);
  const button = (label) => renderer.root.findAllByType('button').find((entry) => entry.children.includes(label) || entry.props['aria-label'] === label);
  const change = async (label, value) => { await act(async () => { control(label).props.onChange({ target: { value } }); }); };
  const click = async (label) => { assert.equal(button(label).props.disabled ?? false, false); await act(async () => { button(label).props.onClick(); }); };
  const open = async (index = 0) => { await change('已有本地VLESS XHTTP 出站', String(index)); await click('编辑出站 VLESS XHTTP 设置'); };
  const set = async (name, value, type) => {
    await change(`${name} 操作`, 'set');
    if (type) await change(`${name} 类型`, type);
    await change(`${name} 值`, value);
  };
  const update = async (patch) => { props = { ...props, ...patch }; await act(async () => { renderer.update(React.createElement(OutboundVLESSXHTTPEditor, props)); }); };
  const dialogs = () => renderer.root.findAll((entry) => entry.props.role === 'dialog');
  assert.equal(control('已有本地VLESS XHTTP 出站').findAllByType('option').length, 3);
  await open();
  assert.equal(renderer.root.findAllByType('select').filter((entry) => entry.props['aria-label']?.endsWith('操作')).length, 34);
  assert.match(markup(), /原值:|absent|null|9223372036854775807|-9223372036854775808|Client request headers/);
  await click('提交 VLESS XHTTP 到本地草稿');
  assert.equal(submissions.at(-1), input); // Keep is byte-for-byte no-op, including null Mode and conflicting XMUX.
  await open(); await set('Host', 'cancelled'); await click('取消编辑 VLESS XHTTP');
  assert.equal(submissions.length, 1);
  await open(); await set('Mode', 'stream-one'); await set('XPaddingObfsMode', 'false');
  await click('提交 VLESS XHTTP 到本地草稿');
  const modeOnly = parse(input); modeOnly[0].vless.transport.XHTTP.Mode = 'stream-one';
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
  await change('Headers 操作', 'set');
  await click('添加请求头'); await change('请求头名称 1', 'Custom'); await change('请求头值 1', '');
  await click('添加请求头'); await change('请求头名称 2', 'Second'); await change('请求头值 2', ' value ');
  await click('提交 VLESS XHTTP 到本地草稿');
  const all = parse(submissions.at(-1)), expected = parse(input), x = expected[0].vless.transport.XHTTP;
  Object.assign(x, strings, { XPaddingObfsMode: true, NoGRPCHeader: false, NoSSEHeader: true,
    ScMaxBufferedPosts: parse('-9223372036854775808'), ServerMaxHeaderBytes: parse('-2147483648'), Headers: { Custom: '', Second: ' value ' } });
  for (const [name, [value, type]] of Object.entries(ranges)) x[name] = type === 'text' ? value : parse(value);
  Object.assign(expected[0].xmux, xmux, { hKeepAlivePeriod: parse(xmux.hKeepAlivePeriod) });
  assert.deepEqual(all, expected); // Only the 33 explicit fields in one target differ.
  assert.equal(stringify(all[1]), stringify(parse(input)[1]));
  assert.equal(all[0].vless.transport.XHTTP.SessionIDLength, '+008-+004');
  assert.equal(all[0].vless.transport.XHTTP.ScMinPostsIntervalMs, '-7--19');
  assert.equal(Object.hasOwn(all[0].vless.transport.XHTTP, 'xmux'), false);

  await open();
  await set('Host', ''); await change('Path 操作', 'unset'); await change('NoSSEHeader 操作', 'unset');
  await change('XPaddingKey 操作', 'unset'); await change('maxConcurrency 操作', 'unset');
  await change('Headers 操作', 'set'); // no rows remain after explicit removal => {}
  await click('提交 VLESS XHTTP 到本地草稿');
  const unset = parse(input);
  for (const name of ['Path', 'NoSSEHeader', 'XPaddingKey']) delete unset[0].vless.transport.XHTTP[name];
  delete unset[0].xmux.maxConcurrency;
  assert.equal(stringify(parse(submissions.at(-1))), stringify(unset));
  assert.equal(parse(submissions.at(-1))[0].xmux.maxConnections, '3');
  await open(); await change('SessionIDKey 操作', 'unset'); await set('Host', '');
  await click('提交 VLESS XHTTP 到本地草稿'); assert.equal(submissions.at(-1), input); // unset absent and same-value Set preserve text.
  await open(); await change('Headers 操作', 'set'); await click('添加请求头');
  await change('请求头名称 1', 'hOsT'); await change('请求头值 1', 'backend-rejects');
  await click('提交 VLESS XHTTP 到本地草稿');
  assert.equal(parse(submissions.at(-1))[0].vless.transport.XHTTP.Headers.hOsT, 'backend-rejects'); // Real backend combination checks stay there.
  await open(); await change('Headers 操作', 'set'); await click('添加请求头'); await click('移除请求头 1');
  await click('提交 VLESS XHTTP 到本地草稿'); assert.equal(submissions.at(-1), input);

  // Only edited representations are checked; signed endpoints, reverse/zero and exact int64 boundaries are expressible.
  await open(1);
  for (const [name, invalids, valids, type] of [
    ['XPaddingBytes', ['1.2', '1e2', '{}', '2147483648', '+1', '01', '1\n', ''], ['0', '-0', '-2147483648', '2147483647'], 'integer'],
    ['SessionIDLength', ['1.2', '{}', '1e2', '2147483648-1', '1--2147483649', ' 1-2 ', '1-2\n'], ['', '+000', '0-0', '9-2', '-7--19', '+2147483647--2147483648'], 'text'],
    ['ScMaxBufferedPosts', ['9223372036854775808', '-9223372036854775809', '1e3', '1.5', '+1', '01', ''], ['-9223372036854775808', '9223372036854775807', '0'], null],
    ['hKeepAlivePeriod', ['9223372036854775808', '1.5'], ['-9223372036854775808', '9223372036854775807'], null],
    ['ServerMaxHeaderBytes', ['2147483648', '-2147483649', '1e2'], ['-2147483648', '2147483647', '0'], null],
  ]) {
    for (const value of invalids) { await set(name, value, type); assert.equal(button('提交 VLESS XHTTP 到本地草稿').props.disabled, true, `${name}: ${value}`); }
    for (const value of valids) { await set(name, value, type); assert.equal(button('提交 VLESS XHTTP 到本地草稿').props.disabled, false, `${name}: ${value}`); }
    await change(`${name} 操作`, 'keep');
  }
  await set('NoGRPCHeader', 'false'); await set('Mode', ''); await set('XPaddingBytes', '0', 'integer');
  await set('hKeepAlivePeriod', '-9223372036854775808');
  await click('提交 VLESS XHTTP 到本地草稿');
  const created = parse(submissions.at(-1))[1];
  assert.equal(stringify(created.xmux), '{"hKeepAlivePeriod":-9223372036854775808}');
  assert.equal(stringify(created.vless.transport.XHTTP), '{"Mode":"","XPaddingBytes":0,"NoGRPCHeader":false}');
  await open(1); await change('maxConnections 操作', 'unset');
  await click('提交 VLESS XHTTP 到本地草稿'); assert.equal(submissions.at(-1), input); // Does not replace null XMUX with {}.
  const absent = parse(input); delete absent[1].xmux;
  await update({ outboundsText: stringify(absent) }); await open(1); await set('maxConnections', '');
  await click('提交 VLESS XHTTP 到本地草稿'); assert.equal(stringify(parse(submissions.at(-1))[1].xmux), '{"maxConnections":""}');

  await update({ outboundsText: input });
  await open(); await set('Host', 'stale'); await change('已有本地VLESS XHTTP 出站', '1');
  assert.equal(dialogs().length, 0);
  for (const patch of [{ outboundsText: input + ' ' }, { disabled: true }]) {
    await update({ outboundsText: input, disabled: false }); await open(); await update(patch);
    assert.equal(dialogs().length, 0);
  }
  const beforeBad = submissions.length;
  for (const value of ['{', 'null', '{}', '[null]', '[{"id":4,"tag":"bad","protocol":"vless"}]']) {
    await update({ outboundsText: value, disabled: false }); assert.match(markup(), /无法编辑VLESS XHTTP设置/);
    assert.equal(control('已有本地VLESS XHTTP 出站').props.disabled, true);
  }
  for (const malformed of [{ XHTTP: null }, { XHTTP: [] }, { XHTTP: 5 }, { xmux: [] }, { xmux: false }, { xmux: 0 }]) {
    const bad = parse(input);
    if (Object.hasOwn(malformed, 'XHTTP')) bad[0].vless.transport.XHTTP = malformed.XHTTP;
    else bad[0].xmux = malformed.xmux;
    await update({ outboundsText: stringify(bad), disabled: false }); await change('已有本地VLESS XHTTP 出站', '0');
    assert.match(markup(), /无法编辑VLESS XHTTP设置/); assert.equal(button('编辑出站 VLESS XHTTP 设置').props.disabled, true);
  }
  // Unknown/illegal fields keep their value until an explicit user Set/Unset.
  const unknown = parse(input); unknown[0].vless.transport.XHTTP.Headers = ['bad']; unknown[0].vless.transport.XHTTP.UplinkChunkSize = {};
  unknown[0].vless.transport.XHTTP.Mode = 'unsupported';
  await update({ outboundsText: stringify(unknown) }); await open(); await click('提交 VLESS XHTTP 到本地草稿');
  assert.equal(submissions.at(-1), stringify(unknown));
  assert.equal(submissions.length, beforeBad + 1);
  // Ordinary empty id is recoverable in the original upstream editor; this editor adds no auth gate.
  for (const source of [undefined, null, '']) for (const id of [undefined, null, '']) {
    const rows = parse(input);
    if (source === undefined) delete rows[0].vless.service_uuid; else rows[0].vless.service_uuid = source;
    if (id === undefined) delete rows[0].vless.id; else rows[0].vless.id = id;
    const text = stringify(rows); await update({ outboundsText: text }); await open();
    await click('提交 VLESS XHTTP 到本地草稿'); assert.equal(submissions.at(-1), text);
  }
  for (const source of ['internal-secret', false, 3, [], {}]) for (const id of [undefined, 'ordinary']) {
    const rows = parse(input); rows[0].vless.service_uuid = source; rows[0].vless.id = id;
    await update({ outboundsText: stringify(rows) }); await change('已有本地VLESS XHTTP 出站', '0');
    assert.equal(button('编辑出站 VLESS XHTTP 设置').props.disabled, true);
    assert.doesNotMatch(markup(), /internal-secret/);
  }
  for (const value of [undefined, null, [], 3, 'bad']) {
    const rows = parse(input); rows[0].vless.security = value;
    await update({ outboundsText: stringify(rows) }); await change('已有本地VLESS XHTTP 出站', '0');
    assert.equal(button('编辑出站 VLESS XHTTP 设置').props.disabled, true);
  }
  await update({ outboundsText: input }); await open();
  assert.doesNotMatch(markup(), /on this inbound|Inbound SSE/);
  assert.match(markup(), /客户端上传分块大小和服务端上传包大小上限/);
  await change('Headers 操作', 'set'); await click('添加请求头'); await click('添加请求头');
  await change('请求头名称 1', 'Repeated'); await change('请求头值 1', 'first');
  await change('请求头名称 2', 'Repeated'); await change('请求头值 2', 'last');
  await click('提交 VLESS XHTTP 到本地草稿');
  assert.deepEqual(parse(submissions.at(-1))[0].vless.transport.XHTTP.Headers, { Repeated: 'last' });
  // The download subform submits through the same existing editor and lossless text.
  await update({outboundsText: input}); await open();
  await change('download_settings 操作','use');
  const downloadScope=()=>renderer.root.find(e=>e.props['aria-label']==='独立 XHTTP 下载' && e.type==='details');
  const dcontrol=(label)=>downloadScope().find(e=>['input','select','textarea'].includes(e.type) && e.props['aria-label']===label);
  const dchange=async(label,value)=>{await act(async()=>dcontrol(label).props.onChange({target:{value}}));};
  const dset=async(name,value,type)=>{await dchange(name==='类型'?'类型操作':name+' 操作','set');if(type)await dchange(name+' 类型',type);await dchange(name==='类型'?'类型值':name+' 值',value);};
  await dset('address','download.example');await dset('port','24443');
  await dchange('XHTTP 操作','use');await dset('Mode','stream-one');await dset('XPaddingBytes','001-003','text');
  await dchange('security 操作','use');await dset('类型','tls');await dchange('TLS 操作','use');await dset('ServerName','download.example');
  await dchange('Reality 操作','use');await dset('PublicKey','kept-even-with-tls');
  await dchange('sockopt 操作','use');await dset('tcpFastOpen','false');await dchange('happyEyeballs 操作','use');await dset('tryDelayMs','18446744073709551615');
  await dchange('final_mask 操作','use');await dchange('quicParams 操作','use');await dset('maxIncomingStreams','9223372036854775807');
  await dchange('xmux 操作','use');await dset('maxConnections','4');await dset('hKeepAlivePeriod','-9223372036854775808');
  await click('提交 VLESS XHTTP 到本地草稿');
  const ds=parse(submissions.at(-1));const leaf=ds[0].vless.download_settings;
  assert.equal(leaf.address,'download.example');assert.equal(leaf.transport.XHTTP.Mode,'stream-one');assert.equal(leaf.transport.XHTTP.XPaddingBytes,'001-003');
  assert.equal(leaf.security.Reality.PublicKey,'kept-even-with-tls');assert.equal(leaf.security.Kind,'tls');
  assert.equal(String(leaf.sockopt.happyEyeballs.tryDelayMs),'18446744073709551615');assert.equal(String(leaf.xmux.hKeepAlivePeriod),'-9223372036854775808');
  const unchanged=parse(submissions.at(-1));delete unchanged[0].vless.download_settings;assert.deepEqual(unchanged,parse(input));
  const savedText=submissions.at(-1);await update({outboundsText:savedText});await open();await click('提交 VLESS XHTTP 到本地草稿');assert.equal(submissions.at(-1),savedText);
  await open();await change('download_settings 操作','unset');await click('取消编辑 VLESS XHTTP');assert.equal(submissions.at(-1),savedText);
  await open();await change('download_settings 操作','unset');await click('提交 VLESS XHTTP 到本地草稿');assert.equal(Object.hasOwn(parse(submissions.at(-1))[0].vless,'download_settings'),false);
  // Existing {} and null do not acquire defaults during Keep/no-op.
  for(const value of [null,{}]) {const rows=parse(input);rows[0].vless.download_settings=value;const text=stringify(rows);await update({outboundsText:text});await open();await click('提交 VLESS XHTTP 到本地草稿');assert.equal(submissions.at(-1),text);}
  const emptyRows = parse(input); emptyRows[0].vless.download_settings = {};
  await update({ outboundsText: stringify(emptyRows) }); await open(); await dchange('download_settings 操作', 'use');
  await click('提交 VLESS XHTTP 到本地草稿');
  const onlyStructure = parse(submissions.at(-1));
  assert.deepEqual(onlyStructure[0].vless.download_settings, { transport: { Kind: 'xhttp', XHTTP: {} } }, 'Use creates fixed structure without endpoint/security/field defaults');
  // The original typed Save expands {} to empty strings, zero and null arms.
  const savedEmptyDownload = { address: '', port: 0,
    transport: { Kind: '', Raw: null, XHTTP: null, WS: null, GRPC: null, Hysteria: null },
    security: { Kind: '', TLS: null, Reality: null } };
  // An empty saved download must recover through actual controls without a Kind JSON edit.
  for (const original of [savedEmptyDownload, {}, { transport: null }, { transport: {} }, { transport: { Kind: null, XHTTP: null } },
    { transport: { Kind: null, XHTTP: { Headers: { 'X-Kept': 'value' }, NoSSEHeader: false }, Raw: {} }, retained: { zero: 0 } },
    { transport: { Kind: 'xhttp', XHTTP: { Headers: { 'X-Kept': 'value' }, NoSSEHeader: false } } }]) {
    const rows = parse(input); rows[0].vless.download_settings = original;
    const text = stringify(rows); await update({ outboundsText: text }); await open();
    await click('提交 VLESS XHTTP 到本地草稿'); assert.equal(submissions.at(-1), text, 'Keep preserves incomplete transport text');
    await open(); await dchange('download_settings 操作', 'use');
    await dset('address', 'recovered.download.example'); await dset('port', '24443');
    await dchange('XHTTP 操作', 'use'); await dset('Mode', 'packet-up');
    await dchange('security 操作', 'use'); await dset('类型', 'none');
    await click('提交 VLESS XHTTP 到本地草稿');
    const actual = parse(submissions.at(-1));
    const expected = parse(text);
    expected[0].vless.download_settings = { ...original, address: 'recovered.download.example', port: 24443,
      transport: { ...(original.transport ?? {}), Kind: 'xhttp', XHTTP: { ...(original.transport?.XHTTP ?? {}), Mode: 'packet-up' } },
      security: { ...original.security, Kind: 'none' } };
    assert.equal(actual[0].vless.download_settings.transport.Kind, 'xhttp', 'explicit Use supplies fixed XHTTP Kind');
    assert.deepEqual(actual, parse(stringify(expected)), 'recovery changes only explicit fields and fixed structure; retained arms/values stay');
  }
  for (const kind of ['raw', 'ws']) {
    const rows = parse(input); rows[0].vless.download_settings = { ...savedEmptyDownload,
      transport: { ...savedEmptyDownload.transport, Kind: kind } };
    await update({ outboundsText: stringify(rows) }); await change('已有本地VLESS XHTTP 出站', '0');
    assert.equal(button('编辑出站 VLESS XHTTP 设置').props.disabled, true, `nonempty ${kind} download Kind remains rejected`);
    assert.match(markup(), /download_settings 的传输必须是 XHTTP/);
  }
  console.log('Empty download explicit Use recovery: PASS (fixed XHTTP Kind/structure, actual endpoint/XHTTP/security controls, Keep text and retained arms/values)');
  console.log('OutboundVLESSXHTTPEditor public interactions: PASS (33 fields, Keep/Set/Unset, exact range/int64/presence, sibling XMUX, only target, no-op/cancel, JSON/shape and stale input isolation)');
} finally {
  if (renderer) await act(async () => renderer.unmount());
  delete globalThis.IS_REACT_ACT_ENVIRONMENT;
  await vite.close();
}
