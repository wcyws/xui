import assert from 'node:assert/strict';
import { fileURLToPath } from 'node:url';
import React from 'react';
import { act, create } from 'react-test-renderer';
import { parse } from 'lossless-json';
import { createServer } from 'vite';
const vite = await createServer({ root:fileURLToPath(new URL('..',import.meta.url)), server:{middlewareMode:true}, optimizeDeps:{noDiscovery:true,include:[]}, appType:'custom' });
let renderer;
try {
  const {InboundCreateEditor}=await vite.ssrLoadModule('/src/features/xray/InboundCreateEditor.tsx');
  const submissions=[];let props={inboundsText:'[]',disabled:false,onSubmit:text=>submissions.push(text)};
  await act(async()=>{renderer=create(React.createElement(InboundCreateEditor,props));});
  const control=label=>renderer.root.find(e=>['input','select'].includes(e.type)&&e.props['aria-label']===label);
  const button=label=>renderer.root.findAllByType('button').find(e=>e.children.join('')===label);
  const change=async(label,value)=>act(async()=>control(label).props.onChange({target:{value}}));
  const click=async(label)=>act(async()=>button(label).props.onClick());
  const update=async(patch)=>{props={...props,...patch};await act(async()=>renderer.update(React.createElement(InboundCreateEditor,props)));};
  const dialogs=()=>renderer.root.findAll(e=>e.props.role==='dialog');
  const existing='[ {"id":"inbound-1","tag":"duplicate","protocol":"opaque","unknown":9007199254740993123,"decimal":1.20e+30,"optional":null,"transport":{"Raw":false}}, {"id":"inbound-3","tag":"kept","protocol":"vless"} ]';
  const cases=[['raw','none'],['xhttp','tls'],['ws','none'],['grpc','reality']];
  for(const text of ['[]',existing]) for(const [transport,security] of cases){
    await update({inboundsText:text});await click('添加入站');
    for(const label of ['协议','标签','端口'])assert.equal(control(`新入站${label}`).props.value,'');
    assert.deepEqual(control('新入站协议').findAllByType('option').slice(1).map(e=>e.props.value),['vless','hysteria2']);
    assert.equal(button('将入站加入本地草稿').props.disabled,true);
    await change('新入站协议','vless');
    for(const label of ['传输方式','安全设置','解密参数','流控'])assert.equal(control(`新入站${label}`).props.value,'');
    assert.deepEqual(control('新入站传输方式').findAllByType('option').slice(1).map(e=>e.props.value),['raw','xhttp','ws','grpc']);
    assert.deepEqual(control('新入站安全设置').findAllByType('option').slice(1).map(e=>e.props.value),['none','tls','reality']);
    await change('新入站标签','duplicate');await change('新入站端口','12345');await change('新入站传输方式',transport);await change('新入站安全设置',security);
    assert.equal(button('将入站加入本地草稿').props.disabled,true);await change('新入站解密参数','none');
    const before=submissions.length;await click('取消创建入站');assert.equal(submissions.length,before);
    await click('添加入站');await change('新入站协议','vless');await change('新入站标签','  ');await change('新入站端口','65535');
    await change('新入站传输方式',transport);await change('新入站安全设置',security);await change('新入站解密参数',' none ');
    if(transport==='grpc')await change('新入站流控','xtls-rprx-vision');
    assert.equal(button('将入站加入本地草稿').props.disabled,false);await click('将入站加入本地草稿');
    const rows=parse(submissions.at(-1));assert.deepEqual(rows.slice(0,-1),parse(text));
    assert.deepEqual(rows.at(-1),parse(JSON.stringify({id:text==='[]'?'inbound-1':'inbound-2',tag:'  ',port:65535,protocol:'vless',protocol_config:{decryption:' none ',...(transport==='grpc'?{flow:'xtls-rprx-vision'}:{})},transport:{Kind:transport,[{raw:'Raw',xhttp:'XHTTP',ws:'WS',grpc:'GRPC'}[transport]]:{}},security:{Kind:security,...(security==='none'?{}:{[security==='tls'?'TLS':'Reality']:{}})}})));
    if(text===existing)for(const token of ['9007199254740993123','1.20e+30'])assert.ok(submissions.at(-1).includes(token));
    assert.equal(dialogs().length,0);
  }
  await update({inboundsText:'[]'});await click('添加入站');await change('新入站协议','vless');await change('新入站标签','x');await change('新入站解密参数','none');await change('新入站传输方式','ws');await change('新入站安全设置','reality');await change('新入站端口','1');assert.equal(button('将入站加入本地草稿').props.disabled,true);
  assert.match(JSON.stringify(renderer.toJSON()),/WebSocket 不支持 REALITY/);await change('新入站安全设置','tls');assert.equal(button('将入站加入本地草稿').props.disabled,false);
  for(const port of ['0','65536','1.2','1e3','-1','']){await change('新入站端口',port);assert.equal(button('将入站加入本地草稿').props.disabled,true);}
  await change('新入站协议','hysteria2');await change('新入站端口','1');assert.match(JSON.stringify(renderer.toJSON()),/Hysteria2 版本 2/);await click('将入站加入本地草稿');
  assert.deepEqual(parse(submissions.at(-1))[0],parse('{"id":"inbound-1","tag":"x","port":1,"protocol":"hysteria2","protocol_config":{"version":2},"transport":{"Kind":"hysteria","Hysteria":{"Version":2}},"security":{"Kind":"tls","TLS":{}}}'));
  await update({inboundsText:submissions.at(-1)});await click('添加入站');await change('新入站协议','hysteria2');await change('新入站标签','x');await change('新入站端口','1');await click('将入站加入本地草稿');assert.equal(parse(submissions.at(-1))[1].id,'inbound-2');
  const count=submissions.length;await click('添加入站');await update({inboundsText:props.inboundsText+' '});assert.equal(dialogs().length,0);
  await click('添加入站');await update({disabled:true});assert.equal(dialogs().length,0);assert.equal(button('添加入站').props.disabled,true);await update({disabled:false});
  await update({inboundsText:'[null]'});assert.equal(button('添加入站').props.disabled,true);assert.equal(submissions.length,count);
  console.log('创建入站 component: PASS (empty/existing, four transports/three securities, exact matching arms, fixed HY2, explicit inputs, Cancel, stable IDs/lossless/lifetime)');
} finally {if(renderer)await act(async()=>renderer.unmount());await vite.close();}
