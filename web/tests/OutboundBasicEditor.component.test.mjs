import assert from 'node:assert/strict';
import { fileURLToPath } from 'node:url';
import React from 'react';
import { act, create } from 'react-test-renderer';
import { parse } from 'lossless-json';
import { createServer } from 'vite';
const vite = await createServer({root:fileURLToPath(new URL('..',import.meta.url)),server:{middlewareMode:true},optimizeDeps:{noDiscovery:true,include:[]},appType:'custom'});
let renderer;
try {
 const {OutboundBasicEditor}=await vite.ssrLoadModule('/src/features/xray/OutboundBasicEditor.tsx');
 const protocols=['freedom','blackhole','vless','hysteria2','socks','http','wireguard'];
 const input=`[ ${protocols.map((p,i)=>`{"id":"id-${i}","tag":"tag-${i}","protocol":"${p}",${i===1?'':`"send_through":${i===2?'null':'" original "'},`} "dependency_outbound_id":null,"${p}":{"opaque":1.20e+30,"service_uuid":"internal-kept"},"sockopt":{"mark":0},"xmux":null,"mux":{"enabled":false},"unknown":9007199254740993123,"decimal":2.370}`).join(', ')}, {"id":"excluded","tag":"x","protocol":"other"} ]`;
 const submissions=[];let props={outboundsText:input,disabled:false,onSubmit:text=>submissions.push(text)};
 await act(async()=>{renderer=create(React.createElement(OutboundBasicEditor,props));});
 const control=label=>renderer.root.find(e=>['input','select'].includes(e.type)&&e.props['aria-label']===label);
 const button=label=>renderer.root.findAllByType('button').find(e=>e.children.join('')===label);
 const change=async(label,value)=>act(async()=>control(label).props.onChange({target:{value}}));
 const click=async(label)=>act(async()=>button(label).props.onClick());
 const open=async(index=0)=>{await change('Existing local basic outbound',String(index));await click('Edit outbound basic fields');};
 const set=async(name,value)=>{await change(`${name} action`,'set');await change(`${name} value`,value);};
 const submit=()=>click('Submit outbound basic to local Draft');
 const update=async(patch)=>{props={...props,...patch};await act(async()=>renderer.update(React.createElement(OutboundBasicEditor,props)));};
 const dialogs=()=>renderer.root.findAll(e=>e.props.role==='dialog');
 assert.equal(control('Existing local basic outbound').findAllByType('option').length,8);
 for(let i=0;i<7;i++){
  await open(i);assert.deepEqual(control('tag action').findAllByType('option').map(e=>e.props.value),['keep','set']);
  assert.deepEqual(control('send_through action').findAllByType('option').map(e=>e.props.value),['keep','set','unset']);
  assert.ok(!JSON.stringify(renderer.toJSON()).includes('internal-kept'));await submit();assert.equal(submissions.at(-1),input);
  await open(i);await set('tag',' changed tag ');await set('send_through',' arbitrary source ');await submit();
  const e=parse(input);e[i].tag=' changed tag ';e[i].send_through=' arbitrary source ';assert.deepEqual(parse(submissions.at(-1)),e);
  for(const token of ['1.20e+30','2.370','9007199254740993123'])assert.ok(submissions.at(-1).includes(token));
  await open(i);await set('tag','');await set('send_through','');await submit();e[i].tag='';e[i].send_through='';assert.deepEqual(parse(submissions.at(-1)),e);
  await open(i);await change('send_through action','unset');await submit();const unset=parse(input);delete unset[i].send_through;assert.deepEqual(parse(submissions.at(-1)),unset);if(i===1)assert.equal(submissions.at(-1),input);
 }
 await open();await set('tag','tag-0');await set('send_through',' original ');await submit();assert.equal(submissions.at(-1),input);
 const count=submissions.length;await open();await set('tag','cancel');await click('Cancel outbound basic edit');assert.equal(submissions.length,count);assert.equal(dialogs().length,0);
 await open();await set('tag',' remembered ');await change('tag action','keep');await change('tag action','set');assert.equal(control('tag value').props.value,' remembered ');
 await set('send_through',' remembered source ');await change('send_through action','unset');await change('send_through action','set');assert.equal(control('send_through value').props.value,' remembered source ');
 await change('Existing local basic outbound','1');assert.equal(dialogs().length,0);
 await open();await update({disabled:true});assert.equal(dialogs().length,0);await update({disabled:false});await open();await update({outboundsText:input+' '});assert.equal(dialogs().length,0);
 for(const bad of ['{','null','[{}]',...['7.0','[]','{}','false'].map(s=>`[{"id":"bad","tag":${s},"protocol":"vless"}]`),...['7.0','[]','{}','false'].map(s=>`[{"id":"bad","tag":"bad","protocol":"vless","send_through":${s}}]`)]){
  await update({outboundsText:bad});if(control('Existing local basic outbound').findAllByType('option').length>1)await change('Existing local basic outbound','0');assert.equal(dialogs().length,0);assert.equal(button('Edit outbound basic fields').props.disabled,true);
 }
 // Unrelated protocol arms/unknown values are never examined or repaired.
 const opaque='[ {"id":"opaque","tag":"opaque","protocol":"vless","vless":false,"unknown":{"tag":"opaque","big":18446744073709551615}} ]';
 await update({outboundsText:opaque});await open();await set('tag','new');await submit();const e=parse(opaque);e[0].tag='new';assert.deepEqual(parse(submissions.at(-1)),e);
 console.log('Outbound basic component: PASS (seven protocols, required tag actions, original strings, optional presence, lossless, Cancel/noop, selected shape and lifetime)');
}finally{if(renderer)await act(async()=>renderer.unmount());await vite.close();}
