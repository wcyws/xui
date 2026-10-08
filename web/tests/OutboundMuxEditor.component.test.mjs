import assert from 'node:assert/strict';
import { fileURLToPath } from 'node:url';
import React from 'react';
import { act, create } from 'react-test-renderer';
import { parse } from 'lossless-json';
import { createServer } from 'vite';
const vite = await createServer({root:fileURLToPath(new URL('..',import.meta.url)),server:{middlewareMode:true},optimizeDeps:{noDiscovery:true,include:[]},appType:'custom'});
let renderer;
try {
 const {OutboundMuxEditor}=await vite.ssrLoadModule('/src/features/xray/OutboundMuxEditor.tsx');
 const protocols=['freedom','blackhole','vless','hysteria2','socks','http','wireguard'];
 const input=`[ ${protocols.map((protocol,i)=>`{"id":"id-${i}","tag":"tag-${i}","protocol":"${protocol}","send_through":"kept","dependency_outbound_id":null,"${protocol}":{"opaque":1.20e+30},"sockopt":{"mark":0},"xmux":{"maxConnections":"2"},"mux":{"enabled":false,"concurrency":0,"xudpConcurrency":null,"xudpProxyUDP443":" unknown ","opaque":9007199254740993123},"other":2.370}`).join(', ')}, {"id":"absent","tag":"a","protocol":"vless"}, {"id":"null","tag":"n","protocol":"hysteria2","mux":null}, {"id":"empty","tag":"e","protocol":"freedom","mux":{}}, {"id":"excluded","tag":"x","protocol":"other"} ]`;
 const submissions=[];let props={outboundsText:input,disabled:false,onSubmit:text=>submissions.push(text)};
 await act(async()=>{renderer=create(React.createElement(OutboundMuxEditor,props));});
 const control=label=>renderer.root.find(e=>['input','select','textarea'].includes(e.type)&&e.props['aria-label']===label);
 const button=label=>renderer.root.findAllByType('button').find(e=>e.children.join('')===label);
 const change=async(label,value)=>act(async()=>control(label).props.onChange({target:{value}}));
 const click=async(label)=>{assert.equal(button(label).props.disabled??false,false);await act(async()=>button(label).props.onClick());};
 const open=async(index=0)=>{await change('Existing local Mux outbound',String(index));await click('Edit outbound Mux fields');};
 const use=async()=>change('mux action','use');
 const set=async(name,value)=>{await change(`${name} action`,'set');await change(`${name} value`,value);};
 const update=async(patch)=>{props={...props,...patch};await act(async()=>renderer.update(React.createElement(OutboundMuxEditor,props)));};
 const dialogs=()=>renderer.root.findAll(e=>e.props.role==='dialog');
 assert.equal(control('Existing local Mux outbound').findAllByType('option').length,11);
 for(let index=0;index<10;index++){
  await open(index);await click('Submit Mux to local Draft');assert.equal(submissions.at(-1),input);
  await open(index);await use();await click('Submit Mux to local Draft');
  if(index===7||index===8){const e=parse(input);e[index].mux={};assert.deepEqual(parse(submissions.at(-1)),e);}else assert.equal(submissions.at(-1),input);
 }
 for(let index=0;index<7;index++){
  await open(index);await use();
  for(const [name,value] of Object.entries({enabled:index%2?'false':'true',concurrency:'-32768',xudpConcurrency:'32767',xudpProxyUDP443:['reject','allow','skip','', ' arbitrary '][index%5]}))await set(name,value);
  await click('Submit Mux to local Draft');const e=parse(input);Object.assign(e[index].mux,{enabled:index%2===0,concurrency:parse('-32768'),xudpConcurrency:parse('32767'),xudpProxyUDP443:['reject','allow','skip','', ' arbitrary '][index%5]});
  assert.deepEqual(parse(submissions.at(-1)),e);for(const token of ['1.20e+30','2.370','9007199254740993123'])assert.ok(submissions.at(-1).includes(token));
 }
 await open();await use();await set('enabled','false');await set('concurrency','0');await click('Submit Mux to local Draft');assert.equal(submissions.at(-1),input);
 const beforeCancel=submissions.length;await open();await use();await set('concurrency','123');await click('Cancel Mux edit');assert.equal(submissions.length,beforeCancel);assert.equal(dialogs().length,0);
 await open();await use();await set('concurrency','123');await change('concurrency action','unset');await change('concurrency action','set');assert.equal(control('concurrency value').props.value,'123');
 await change('mux action','keep');await use();assert.equal(control('concurrency value').props.value,'123');
 const group=renderer.root.findByType('details');await act(async()=>group.props.onToggle?.({target:{open:false}}));assert.equal(control('concurrency value').props.value,'123');
 for(const name of ['concurrency','xudpConcurrency']){
  for(const invalid of ['32768','-32769','+1',' 1','1 ','1\n','01','-01','1.0','1e2','']){await set(name,invalid);assert.equal(button('Submit Mux to local Draft').props.disabled,true);}
  for(const valid of ['-32768','32767','-1','0','17']){await set(name,valid);assert.equal(button('Submit Mux to local Draft').props.disabled,false);}
  await change(`${name} action`,'keep');
 }
 await change('mux action','keep');await click('Submit Mux to local Draft');assert.equal(submissions.at(-1),input);
 for(const name of ['enabled','concurrency','xudpConcurrency','xudpProxyUDP443']){
  await open();await use();await change(`${name} action`,'unset');await click('Submit Mux to local Draft');const e=parse(input);delete e[0].mux[name];assert.deepEqual(parse(submissions.at(-1)),e);
 }
 for(const index of [0,7,8,9]){await open(index);await change('mux action','unset');await click('Submit Mux to local Draft');const e=parse(input);delete e[index].mux;assert.deepEqual(parse(submissions.at(-1)),e);if(index===7)assert.equal(submissions.at(-1),input);}
 const invalidScalar='[{"id":"bad-scalar","tag":"b","protocol":"vless","mux":{"enabled":null,"concurrency":1.20e+30,"xudpConcurrency":"bad","xudpProxyUDP443":false}}]';
 await update({outboundsText:invalidScalar});await open();await use();await click('Submit Mux to local Draft');assert.equal(submissions.at(-1),invalidScalar);
 await update({outboundsText:input});await open();await update({disabled:true});assert.equal(dialogs().length,0);await update({disabled:false});await open();await update({outboundsText:input+' '});assert.equal(dialogs().length,0);await open();await change('Existing local Mux outbound','1');assert.equal(dialogs().length,0);
 for(const bad of ['{','null','[{}]',...['7.0','[]','false','"bad"'].map(s=>`[{"id":"bad","tag":"bad","protocol":"vless","mux":${s}}]`)]){
  await update({outboundsText:bad});if(control('Existing local Mux outbound').findAllByType('option').length>1)await change('Existing local Mux outbound','0');assert.equal(dialogs().length,0);assert.equal(button('Edit outbound Mux fields').props.disabled,true);
 }
 console.log('Outbound Mux component: PASS (seven targets, four fields, int16 bounds, policy, presence/tokens/actions/cancel/noop/shape/lifetime)');
}finally{if(renderer)await act(async()=>renderer.unmount());await vite.close();}
