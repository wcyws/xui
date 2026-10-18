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
  await update({outboundsText:text});await click('Add outbound');
  assert.equal(control('New outbound protocol').props.value,'');assert.equal(control('New outbound tag').props.value,'');
  assert.deepEqual(control('New outbound protocol').findAllByType('option').slice(1).map(e=>e.props.value),[...protocols,'vless']);
  assert.equal(button('Add outbound to local Draft').props.disabled,true);
  await change('New outbound tag','duplicate');assert.equal(button('Add outbound to local Draft').props.disabled,true);
  await change('New outbound protocol',protocol);assert.equal(button('Add outbound to local Draft').props.disabled,false);
  const before=submissions.length;await click('Cancel outbound creation');assert.equal(submissions.length,before);
  await click('Add outbound');assert.equal(control('New outbound tag').props.value,'');await change('New outbound protocol',protocol);
  assert.equal(button('Add outbound to local Draft').props.disabled,true);await change('New outbound tag','  ');await click('Add outbound to local Draft');
  const rows=parse(submissions.at(-1)), original=parse(text);assert.deepEqual(rows.slice(0,-1),original);
  assert.deepEqual(rows.at(-1),parse(JSON.stringify({id:text==='[]'?'outbound-1':'outbound-2',tag:'  ',protocol,[protocol]:protocol==='hysteria2'?{version:2,transport:{Kind:'hysteria',Hysteria:{Version:2}},security:{Kind:'tls',TLS:{}}}:{}})));
  assert.equal(dialogs().length,0);if(text===existing)for(const token of ['9007199254740993123','1.20e+30'])assert.ok(submissions.at(-1).includes(token));
 }

 const arms={raw:'Raw',xhttp:'XHTTP',ws:'WS',grpc:'GRPC'};
 for(const text of ['[]',existing])for(const transport of Object.keys(arms))for(const security of ['none','tls','reality']){
  await update({outboundsText:text});await click('Add outbound');await change('New outbound protocol','vless');await change('New outbound tag','  ');
  for(const label of ['New VLESS transport','New VLESS security'])assert.equal(control(label).props.value,'');
  assert.equal(button('Add outbound to local Draft').props.disabled,true);
  await change('New VLESS transport',transport);assert.equal(button('Add outbound to local Draft').props.disabled,true);
  await change('New VLESS security',security);
  if(transport==='ws'&&security==='reality'){
   assert.equal(button('Add outbound to local Draft').props.disabled,true);assert.ok(renderer.root.findAll(e=>e.props.role==='alert').length);
   await change('New VLESS security','tls');assert.equal(control('New VLESS transport').props.value,'ws');
   await change('New VLESS security','reality');await change('New VLESS transport','grpc');assert.equal(control('New VLESS security').props.value,'reality');
   await click('Cancel outbound creation');continue;
  }
  assert.equal(button('Add outbound to local Draft').props.disabled,false);
  const n=submissions.length;await click('Cancel outbound creation');assert.equal(submissions.length,n);assert.equal(props.outboundsText,text);
  await click('Add outbound');await change('New outbound protocol','vless');await change('New outbound tag','  ');await change('New VLESS transport',transport);await change('New VLESS security',security);await click('Add outbound to local Draft');
  const result=parse(submissions.at(-1));assert.deepEqual(result.slice(0,-1),parse(text));
  assert.deepEqual(result.at(-1),{id:text==='[]'?'outbound-1':'outbound-2',tag:'  ',protocol:'vless',vless:{transport:{Kind:transport,[arms[transport]]:{}},security:{Kind:security,...(security==='none'?{}:{[security==='tls'?'TLS':'Reality']:{}})}}});
 }
 await update({outboundsText:'[]'});for(let i=1;i<=6;i++){await click('Add outbound');await change('New outbound protocol','freedom');await change('New outbound tag','duplicate');await click('Add outbound to local Draft');await update({outboundsText:submissions.at(-1)});assert.equal(parse(props.outboundsText).at(-1).id,`outbound-${i}`);}
 const count=submissions.length;await click('Add outbound');await update({outboundsText:props.outboundsText+' '});assert.equal(dialogs().length,0);
 await click('Add outbound');await update({disabled:true});assert.equal(dialogs().length,0);assert.equal(button('Add outbound').props.disabled,true);await update({disabled:false});
 for(const bad of ['{','null','{}','[null]','[[]]','[{}]','[{"id":"x","tag":7,"protocol":"http"}]','[{"id":false,"tag":"x","protocol":"http"}]','[{"id":"x","tag":"x","protocol":null}]']){
  await update({outboundsText:bad});assert.equal(button('Add outbound').props.disabled,true);assert.equal(dialogs().length,0);assert.ok(renderer.root.findAll(e=>e.props.role==='alert').length);assert.equal(props.outboundsText,bad);
 }
 assert.equal(submissions.length,count);
 console.log('Outbound creation component: PASS (six original arms plus VLESS matching arms from empty/existing, explicit three selections/tag and WS+REALITY corrections, Cancel, first-free stable IDs, duplicate/whitespace tags, lossless and lifetime)');
}finally{if(renderer)await act(async()=>renderer.unmount());await vite.close();}
