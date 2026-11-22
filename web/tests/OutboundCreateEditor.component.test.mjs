import assert from 'node:assert/strict';
import { fileURLToPath } from 'node:url';
import React from 'react';
import { act, create } from 'react-test-renderer';
import { parse } from 'lossless-json';
import { createServer } from 'vite';
const vite = await createServer({root:fileURLToPath(new URL('..',import.meta.url)),server:{middlewareMode:true},optimizeDeps:{noDiscovery:true,include:[]},appType:'custom'});
let renderer;
try {
 const {OutboundCreateEditor}=await vite.ssrLoadModule('/src/features/xray/OutboundCreateEditor.tsx');
 const submissions=[];let props={outboundsText:'[]',disabled:false,onSubmit:text=>submissions.push(text)};
 await act(async()=>{renderer=create(React.createElement(OutboundCreateEditor,props));});
 const control=label=>renderer.root.find(e=>['input','select'].includes(e.type)&&e.props['aria-label']===label);
 const button=label=>renderer.root.findAllByType('button').find(e=>e.children.join('')===label);
 const change=async(label,value)=>act(async()=>control(label).props.onChange({target:{value}}));
 const click=async(label)=>act(async()=>button(label).props.onClick());
 const update=async(patch)=>{props={...props,...patch};await act(async()=>renderer.update(React.createElement(OutboundCreateEditor,props)));};
 const dialogs=()=>renderer.root.findAll(e=>e.props.role==='dialog');
 const protocols=['freedom','blackhole','socks','http','hysteria2','wireguard'];
 const existing='[ {"id":"outbound-1","tag":"duplicate","protocol":"vless","vless":null,"freedom":false,"unknown":9007199254740993123,"decimal":1.20e+30,"optional":null}, {"id":"outbound-3","tag":"kept","protocol":"opaque","opaque":[]} ]';
 for(const text of ['[]',existing])for(const protocol of protocols){
  await update({outboundsText:text});await click('添加出站');
  assert.equal(control('新出站协议').props.value,'');assert.equal(control('新出站标签').props.value,'');
  assert.deepEqual(control('新出站协议').findAllByType('option').slice(1).map(e=>e.props.value),[...protocols,'vless']);
  assert.equal(button('将出站加入本地草稿').props.disabled,true);
  await change('新出站标签','duplicate');assert.equal(button('将出站加入本地草稿').props.disabled,true);
  await change('新出站协议',protocol);assert.equal(button('将出站加入本地草稿').props.disabled,false);
  const before=submissions.length;await click('取消创建出站');assert.equal(submissions.length,before);
  await click('添加出站');assert.equal(control('新出站标签').props.value,'');await change('新出站协议',protocol);
  assert.equal(button('将出站加入本地草稿').props.disabled,true);await change('新出站标签','  ');await click('将出站加入本地草稿');
  const rows=parse(submissions.at(-1)), original=parse(text);assert.deepEqual(rows.slice(0,-1),original);
  assert.deepEqual(rows.at(-1),parse(JSON.stringify({id:text==='[]'?'outbound-1':'outbound-2',tag:'  ',protocol,[protocol]:protocol==='hysteria2'?{version:2,transport:{Kind:'hysteria',Hysteria:{Version:2}},security:{Kind:'tls',TLS:{}}}:{}})));
  assert.equal(dialogs().length,0);if(text===existing)for(const token of ['9007199254740993123','1.20e+30'])assert.ok(submissions.at(-1).includes(token));
 }

 const arms={raw:'Raw',xhttp:'XHTTP',ws:'WS',grpc:'GRPC'};
 for(const text of ['[]',existing])for(const transport of Object.keys(arms))for(const security of ['none','tls','reality']){
  await update({outboundsText:text});await click('添加出站');await change('新出站协议','vless');await change('新出站标签','  ');
  for(const label of ['新 VLESS 传输方式','新 VLESS 安全方式'])assert.equal(control(label).props.value,'');
  assert.equal(button('将出站加入本地草稿').props.disabled,true);
  await change('新 VLESS 传输方式',transport);assert.equal(button('将出站加入本地草稿').props.disabled,true);
  await change('新 VLESS 安全方式',security);
  if(transport==='ws'&&security==='reality'){
   assert.equal(button('将出站加入本地草稿').props.disabled,true);assert.ok(renderer.root.findAll(e=>e.props.role==='alert').length);
   await change('新 VLESS 安全方式','tls');assert.equal(control('新 VLESS 传输方式').props.value,'ws');
   await change('新 VLESS 安全方式','reality');await change('新 VLESS 传输方式','grpc');assert.equal(control('新 VLESS 安全方式').props.value,'reality');
   await click('取消创建出站');continue;
  }
  assert.equal(button('将出站加入本地草稿').props.disabled,false);
  const n=submissions.length;await click('取消创建出站');assert.equal(submissions.length,n);assert.equal(props.outboundsText,text);
  await click('添加出站');await change('新出站协议','vless');await change('新出站标签','  ');await change('新 VLESS 传输方式',transport);await change('新 VLESS 安全方式',security);await click('将出站加入本地草稿');
  const result=parse(submissions.at(-1));assert.deepEqual(result.slice(0,-1),parse(text));
  assert.deepEqual(result.at(-1),{id:text==='[]'?'outbound-1':'outbound-2',tag:'  ',protocol:'vless',vless:{transport:{Kind:transport,[arms[transport]]:{}},security:{Kind:security,...(security==='none'?{}:{[security==='tls'?'TLS':'Reality']:{}})}}});
 }
 await update({outboundsText:'[]'});for(let i=1;i<=6;i++){await click('添加出站');await change('新出站协议','freedom');await change('新出站标签','duplicate');await click('将出站加入本地草稿');await update({outboundsText:submissions.at(-1)});assert.equal(parse(props.outboundsText).at(-1).id,`outbound-${i}`);}
 const count=submissions.length;await click('添加出站');await update({outboundsText:props.outboundsText+' '});assert.equal(dialogs().length,0);
 await click('添加出站');await update({disabled:true});assert.equal(dialogs().length,0);assert.equal(button('添加出站').props.disabled,true);await update({disabled:false});
 for(const bad of ['{','null','{}','[null]','[[]]','[{}]','[{"id":"x","tag":7,"protocol":"http"}]','[{"id":false,"tag":"x","protocol":"http"}]','[{"id":"x","tag":"x","protocol":null}]']){
  await update({outboundsText:bad});assert.equal(button('添加出站').props.disabled,true);assert.equal(dialogs().length,0);assert.ok(renderer.root.findAll(e=>e.props.role==='alert').length);assert.equal(props.outboundsText,bad);
 }
 assert.equal(submissions.length,count);
 console.log('Outbound creation component: PASS (six original arms plus VLESS matching arms from empty/existing, explicit three selections/tag and WS+REALITY corrections, Cancel, first-free stable IDs, duplicate/whitespace tags, lossless and lifetime)');
}finally{if(renderer)await act(async()=>renderer.unmount());await vite.close();}
