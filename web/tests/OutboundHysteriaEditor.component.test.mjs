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
  const { OutboundHysteriaEditor } = await vite.ssrLoadModule('/src/features/xray/OutboundHysteriaEditor.tsx');
  const input = `[
    {"id":" opaque/hy2 ? ","tag":"kept","protocol":"hysteria2","send_through":null,"dependency_outbound_id":"kept",
     "hysteria2":{"version":null,"address":"old.example","port":443,"transport":{"Kind":"hysteria","Hysteria":{"Version":1.20e+30,"Auth":"hidden-secret","UDPIdleTimeout":0,"Masquerade":null}},"security":{"Kind":null,"TLS":{"ServerName":"kept"}},"unknown":{"big":9007199254740993123,"decimal":2.370}},"mux":{"enabled":false}},
    {"id":"empty","tag":"empty","protocol":"hysteria2","hysteria2":{"transport":{"Kind":"hysteria","Hysteria":{}}}},
    {"id":"other","tag":"other","protocol":"freedom","freedom":{"user_level":0}}
  ]`;
  const submissions = [];
  let props = { outboundsText: input, disabled: false, onSubmit: text => submissions.push(text) };
  await act(async () => { renderer = create(React.createElement(OutboundHysteriaEditor, props)); });
  const markup = () => JSON.stringify(renderer.toJSON());
  const control = label => renderer.root.find(entry => ['input','select'].includes(entry.type) && entry.props['aria-label'] === label);
  const button = label => renderer.root.findAllByType('button').find(entry => entry.children.includes(label));
  const change = async (label,value) => { await act(async () => control(label).props.onChange({target:{value}})); };
  const click = async label => { assert.equal(button(label).props.disabled ?? false,false); await act(async () => button(label).props.onClick()); };
  const open = async (index=0) => { await change('已有本地Hysteria2 出站',String(index)); await click('编辑出站 Hysteria2 设置'); };
  const set = async (name,value) => { await change(`${name} 操作`,'set'); await change(`${name} 值`,value); };
  const update = async patch => { props={...props,...patch}; await act(async () => renderer.update(React.createElement(OutboundHysteriaEditor,props))); };
  const dialogs = () => renderer.root.findAll(entry => entry.props.role === 'dialog');
  assert.equal(control('已有本地Hysteria2 出站').props.value,'');
  assert.equal(control('已有本地Hysteria2 出站').findAllByType('option').length,3);
  await open();
  assert.equal(renderer.root.findAllByType('select').filter(entry => entry.props['aria-label']?.endsWith('操作')).length,4);
  assert.match(markup(),/已保存的值（已隐藏）|只读|1.20e\+30/); assert.doesNotMatch(markup(),/hidden-secret/);
  await change('Auth 操作','set'); assert.equal(control('Auth 值').props.type,'password'); assert.equal(control('Auth 值').props.value,'hidden-secret');
  await change('Auth 操作','keep'); await click('提交 Hysteria2 到本地草稿'); assert.equal(submissions.at(-1),input);
  await open(); await set('Auth','cancelled'); await click('取消编辑 Hysteria2'); assert.equal(submissions.length,1);
  await open(1); await change('Auth 操作','unset'); await click('提交 Hysteria2 到本地草稿'); assert.equal(submissions.at(-1),input);
  await open();
  for (const [name,value] of Object.entries({address:' host.example ',port:'65535',Auth:' raw secret ',UDPIdleTimeout:'4294967295'})) await set(name,value);
  await change('Auth 操作','keep'); await change('Auth 操作','set'); assert.equal(control('Auth 值').props.value,' raw secret ');
  await click('提交 Hysteria2 到本地草稿');
  const expected=parse(input); Object.assign(expected[0].hysteria2,{address:' host.example ',port:parse('65535')});
  Object.assign(expected[0].hysteria2.transport.Hysteria,{Auth:' raw secret ',UDPIdleTimeout:parse('4294967295')});
  assert.deepEqual(parse(submissions.at(-1)),expected);
  for (const token of ['9007199254740993123','2.370','1.20e+30']) assert.ok(submissions.at(-1).includes(token));
  await open(); for (const name of ['address','port','Auth','UDPIdleTimeout']) await change(`${name} 操作`,'unset'); await click('提交 Hysteria2 到本地草稿');
  const unset=parse(input); delete unset[0].hysteria2.address; delete unset[0].hysteria2.port;
  delete unset[0].hysteria2.transport.Hysteria.Auth; delete unset[0].hysteria2.transport.Hysteria.UDPIdleTimeout;
  assert.deepEqual(parse(submissions.at(-1)),unset);
  for (const [name,invalids,valids] of [
    ['port',['0','65536','1e2','1.0','01',' 1'],['1','65535']],
    ['UDPIdleTimeout',['4294967296','-1','1e2','1.0','01',' 1'],['0','1','4294967295']],
  ]) {
    await open(1);
    for (const value of invalids) { await set(name,value); assert.equal(button('提交 Hysteria2 到本地草稿').props.disabled,true); }
    for (const value of valids) { await set(name,value); assert.equal(button('提交 Hysteria2 到本地草稿').props.disabled,false); }
    await click('取消编辑 Hysteria2');
  }
  for (const auth of [undefined,null,'']) {
    const rows=parse(input); rows[0].hysteria2.transport.Hysteria.Auth=auth;
    const text=stringify(rows); await update({outboundsText:text}); await open(); await set('address','changed'); await click('提交 Hysteria2 到本地草稿');
    rows[0].hysteria2.address='changed'; assert.deepEqual(parse(submissions.at(-1)),parse(stringify(rows)));
  }
  await update({outboundsText:input}); await open(); await change('已有本地Hysteria2 出站','1'); assert.equal(dialogs().length,0);
  for (const patch of [{outboundsText:input+' '},{disabled:true}]) {
    await update({outboundsText:input,disabled:false}); await open(); await update(patch); assert.equal(dialogs().length,0);
  }
  const beforeBad=submissions.length;
  for (const text of ['{','null','{}','[null]']) {
    await update({outboundsText:text,disabled:false}); assert.match(markup(),/无法编辑Hysteria2设置/);
  }
  for (const target of ['arm','transport','Hysteria','Kind']) for (const malformed of [null,[],3,'bad',undefined]) {
    const bad=parse(input);
    if (target==='arm') bad[0].hysteria2=malformed;
    else if (target==='transport') bad[0].hysteria2.transport=malformed;
    else bad[0].hysteria2.transport[target]=malformed;
    await update({outboundsText:stringify(bad),disabled:false}); await change('已有本地Hysteria2 出站','0');
    assert.equal(button('编辑出站 Hysteria2 设置').props.disabled,true);
  }
  assert.equal(submissions.length,beforeBad);
  console.log('OutboundHysteriaEditor: PASS (four fields, hidden Auth, exact tokens/presence, Keep/Set/Unset, cancel/no-op, shape and stale isolation)');
} finally {
  if (renderer) await act(async () => renderer.unmount());
  delete globalThis.IS_REACT_ACT_ENVIRONMENT; await vite.close();
}
