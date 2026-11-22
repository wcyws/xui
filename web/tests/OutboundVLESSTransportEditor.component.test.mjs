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
  const { OutboundVLESSTransportEditor } = await vite.ssrLoadModule('/src/features/xray/OutboundVLESSTransportEditor.tsx');
  const source = `[
    {"id":" opaque/ws ? ","tag":"ws-original","protocol":"vless","port":443,
      "transport":{"Kind":"ws","WS":{"Host":"","Path":null,"Headers":{"Host":" legacy ","X-Keep":""},
        "AcceptProxyProtocol":false,"HeartbeatPeriod":0,"unknown":{"big":9007199254740993123,"decimal":2.370,"exponent":1.20e+30}}},
      "protocol_config":{"decryption":"none","null":null},"xmux":null,"security":{"Kind":"none","TLS":null}},
    {"id":"grpc","tag":"grpc-original","protocol":"vless","port":8443,
      "transport":{"Kind":"grpc","WS":null,"GRPC":{"ServiceName":"/service/Tun|TunMulti","Authority":null,"MultiMode":false,
        "IdleTimeout":-7,"HealthCheckTimeout":0,"InitialWindowsSize":-2147483648,"UserAgent":"","unknown":9223372036854775807}},"profile_refs":[]},
    {"id":"empty-ws","tag":"empty","protocol":"vless","transport":{"Kind":"ws","WS":{}}},
    {"id":"xhttp","tag":"xhttp","protocol":"vless","transport":{"Kind":"xhttp","XHTTP":{"Mode":"auto"}}},
    {"id":"hy2","tag":"hy2","protocol":"hysteria2","transport":{"Kind":"ws","WS":{}}}
  ]`;
  const input = '  ' + stringify(parse(source).map(({ transport, ...row }) => ({ ...row,
    vless: { id: 'private-upstream', address: 'kept.test', port: 443, encryption: 'none', level: 0,
      transport, security: { Kind: 'tls', TLS: { ServerName: 'kept.test' } } } })), null, 2) + '\n';
  const submissions = [];
  let props = { outboundsText: input, disabled: false, onSubmit: (text) => submissions.push(text) };
  await act(async () => { renderer = create(React.createElement(OutboundVLESSTransportEditor, props)); });
  const markup = () => JSON.stringify(renderer.toJSON());
  const control = (label) => renderer.root.find((entry) => ['input', 'select'].includes(entry.type) && entry.props['aria-label'] === label);
  const button = (label) => renderer.root.findAllByType('button').find((entry) => entry.children.includes(label) || entry.props['aria-label'] === label);
  const change = async (label, value) => { await act(async () => { control(label).props.onChange({ target: { value } }); }); };
  const click = async (label) => { assert.equal(button(label).props.disabled ?? false, false); await act(async () => { button(label).props.onClick(); }); };
  const open = async (index = 0) => { await change('已有本地VLESS WebSocket 或 gRPC 出站', String(index)); await click('编辑出站 VLESS 传输 设置'); };
  const set = async (name, value) => { await change(`${name} 操作`, 'set'); await change(`${name} 值`, value); };
  const update = async (patch) => { props = { ...props, ...patch }; await act(async () => { renderer.update(React.createElement(OutboundVLESSTransportEditor, props)); }); };
  const dialogs = () => renderer.root.findAll((entry) => entry.props.role === 'dialog');
  assert.equal(control('已有本地VLESS WebSocket 或 gRPC 出站').props.value, '');
  assert.equal(control('已有本地VLESS WebSocket 或 gRPC 出站').findAllByType('option').length, 4);
  assert.equal(button('编辑出站 VLESS 传输 设置').props.disabled, true);
  await open();
  assert.equal(renderer.root.findAllByType('select').filter((entry) => entry.props['aria-label']?.endsWith('操作')).length, 5);
  assert.match(markup(), /只读|null|false|0|legacy/);
  await click('提交 VLESS 传输 到本地草稿'); assert.equal(submissions.at(-1), input);
  await open(); await set('Host', 'cancelled'); await click('取消编辑 VLESS 传输'); assert.equal(submissions.length, 1);
  await open(); await set('Host', ''); await set('HeartbeatPeriod', '0'); await click('提交 VLESS 传输 到本地草稿');
  assert.equal(submissions.at(-1), input);
  await open(2); await change('Path 操作', 'unset'); await click('提交 VLESS 传输 到本地草稿'); assert.equal(submissions.at(-1), input);

  await open(); await set('Host', ' host.example '); await set('Path', ''); await set('AcceptProxyProtocol', 'true');
  await set('HeartbeatPeriod', '4294967295'); await change('Headers 操作', 'set');
  await click('添加请求头'); await change('请求头名称 3', ''); await change('请求头值 3', ' empty key ');
  await click('添加请求头'); await change('请求头名称 4', 'Host'); await change('请求头值 4', ' duplicate-last ');
  const advanced = renderer.root.findAllByType('details')[0];
  assert.equal(advanced.findAllByType('select').filter((entry) => entry.props['aria-label']?.endsWith('操作')).length, 3); // Native details keep mounted field state while collapsed.
  await click('提交 VLESS 传输 到本地草稿');
  const expectedWS = parse(input);
  Object.assign(expectedWS[0].vless.transport.WS, { Host: ' host.example ', Path: '', AcceptProxyProtocol: true,
    HeartbeatPeriod: parse('4294967295'), Headers: { Host: ' duplicate-last ', 'X-Keep': '', '': ' empty key ' } });
  assert.deepEqual(parse(submissions.at(-1)), expectedWS);
  assert.match(submissions.at(-1), /9007199254740993123|2\.370|1\.20e\+30|9223372036854775807/);
  await open(); await change('Headers 操作', 'set'); await click('移除请求头 2'); await click('移除请求头 1');
  await change('Path 操作', 'unset'); await click('提交 VLESS 传输 到本地草稿');
  const emptyHeaders = parse(input); emptyHeaders[0].vless.transport.WS.Headers = {}; delete emptyHeaders[0].vless.transport.WS.Path;
  assert.deepEqual(parse(submissions.at(-1)), emptyHeaders);

  await open(1);
  assert.equal(renderer.root.findAllByType('select').filter((entry) => entry.props['aria-label']?.endsWith('操作')).length, 8);
  assert.match(markup(), /absent|null|-2147483648|compilation outputs 0|signed int32/i);
  await click('提交 VLESS 传输 到本地草稿'); assert.equal(submissions.at(-1), input);
  await open(1);
  for (const [name, value] of Object.entries({ ServiceName: '/ new /Tun|Multi', Authority: '', MultiMode: 'true',
    IdleTimeout: '-2147483648', HealthCheckTimeout: '2147483647', PermitWithoutStream: 'false', InitialWindowsSize: '-9', UserAgent: ' agent ' })) await set(name, value);
  await click('提交 VLESS 传输 到本地草稿');
  const expectedGRPC = parse(input);
  Object.assign(expectedGRPC[1].vless.transport.GRPC, { ServiceName: '/ new /Tun|Multi', Authority: '', MultiMode: true,
    IdleTimeout: parse('-2147483648'), HealthCheckTimeout: parse('2147483647'), PermitWithoutStream: false,
    InitialWindowsSize: parse('-9'), UserAgent: ' agent ' });
  assert.deepEqual(parse(submissions.at(-1)), expectedGRPC);
  await open(1); await change('Authority 操作', 'unset'); await change('MultiMode 操作', 'unset');
  await click('提交 VLESS 传输 到本地草稿');
  const unset = parse(input); delete unset[1].vless.transport.GRPC.Authority; delete unset[1].vless.transport.GRPC.MultiMode;
  assert.deepEqual(parse(submissions.at(-1)), unset);

  for (const [index, name, invalids, valids] of [
    [2, 'HeartbeatPeriod', ['-0', '-1', '4294967296', '', '01', '+1', '1.0', '1e2', ' 1', '1\n'], ['0', '4294967295']],
    [1, 'IdleTimeout', ['2147483648', '-2147483649', '+1', '01', '1.2', '1e2', '', '1\n'], ['-2147483648', '-0', '0', '2147483647']],
  ]) {
    await open(index);
    for (const value of invalids) { await set(name, value); assert.equal(button('提交 VLESS 传输 到本地草稿').props.disabled, true, `${name}: ${value}`); }
    for (const value of valids) { await set(name, value); assert.equal(button('提交 VLESS 传输 到本地草稿').props.disabled, false, `${name}: ${value}`); }
    await click('取消编辑 VLESS 传输');
  }
  await open(2); await change('AcceptProxyProtocol 操作', 'set');
  assert.equal(button('提交 VLESS 传输 到本地草稿').props.disabled, true);
  await change('AcceptProxyProtocol 值', 'false'); await set('HeartbeatPeriod', '0'); await change('Headers 操作', 'set');
  await click('提交 VLESS 传输 到本地草稿');
  assert.equal(stringify(parse(submissions.at(-1))[2].vless.transport.WS), '{"Headers":{},"AcceptProxyProtocol":false,"HeartbeatPeriod":0}');

  await open(); await set('Host', 'stale'); await change('已有本地VLESS WebSocket 或 gRPC 出站', '1'); assert.equal(dialogs().length, 0);
  for (const patch of [{ outboundsText: input + ' ' }, { disabled: true }]) {
    await update({ outboundsText: input, disabled: false }); await open(); await update(patch); assert.equal(dialogs().length, 0);
  }
  const beforeBad = submissions.length;
  for (const value of ['{', 'null', '{}', '[null]', '[{"id":4,"tag":"bad","protocol":"vless"}]']) {
    await update({ outboundsText: value, disabled: false }); assert.match(markup(), /无法编辑VLESS 传输设置/);
    assert.equal(control('已有本地VLESS WebSocket 或 gRPC 出站').props.disabled, true);
  }
  for (const [index, arm] of [[0, 'WS'], [1, 'GRPC']]) for (const malformed of [null, [], 5, false, 'bad', undefined]) {
    const bad = parse(input); bad[index].vless.transport[arm] = malformed;
    await update({ outboundsText: stringify(bad), disabled: false }); await change('已有本地VLESS WebSocket 或 gRPC 出站', String(index));
    assert.match(markup(), /须包含已有/); assert.equal(button('编辑出站 VLESS 传输 设置').props.disabled, true);
  }
  const unknown = parse(input); unknown[0].vless.transport.WS.Headers = ['bad']; unknown[0].vless.transport.WS.HeartbeatPeriod = parse('-0');
  unknown[0].vless.transport.GRPC = { unknown: true };
  await update({ outboundsText: stringify(unknown) }); await open(); await click('提交 VLESS 传输 到本地草稿');
  assert.equal(submissions.at(-1), stringify(unknown));
  assert.equal(submissions.length, beforeBad + 1);
  const beforeSourceChecks = submissions.length;
  for (const source of [undefined, null, '']) for (const id of [undefined, null, '']) {
    const rows = parse(input); rows[0].vless.service_uuid = source; rows[0].vless.id = id;
    await update({ outboundsText: stringify(rows) }); await open(); await set('Host', 'explicit');
    await click('提交 VLESS 传输 到本地草稿'); rows[0].vless.transport.WS.Host = 'explicit';
    assert.deepEqual(parse(submissions.at(-1)), parse(stringify(rows)));
  }
  for (const source of ['internal-secret', 1, false, {}, []]) {
    const rows = parse(input); rows[0].vless.service_uuid = source;
    await update({ outboundsText: stringify(rows) }); await change('已有本地VLESS WebSocket 或 gRPC 出站', '0');
    assert.equal(button('编辑出站 VLESS 传输 设置').props.disabled, true);
    assert.doesNotMatch(markup(), /internal-secret|private-upstream/);
  }
  assert.equal(submissions.length, beforeSourceChecks + 9);
  console.log('OutboundVLESSTransportEditor public interactions: PASS (WS5/gRPC8, Keep/Set/Unset, map/bool/uint32/int32, tokens/presence, no-op/cancel and target/text/pending isolation)');
} finally {
  if (renderer) await act(async () => renderer.unmount());
  delete globalThis.IS_REACT_ACT_ENVIRONMENT;
  await vite.close();
}
