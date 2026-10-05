import assert from 'node:assert/strict';
import { fileURLToPath } from 'node:url';
import React from 'react';
import { act, create } from 'react-test-renderer';
import { parse, stringify } from 'lossless-json';
import { createServer } from 'vite';
const vite = await createServer({root:fileURLToPath(new URL('..',import.meta.url)),server:{middlewareMode:true},optimizeDeps:{noDiscovery:true,include:[]},appType:'custom'});
let renderer;
try {
  const {InboundRealityEditor} = await vite.ssrLoadModule('/src/features/xray/InboundRealityEditor.tsx');
  const input=`[
    {"id":" opaque/id ? ","tag":"original","protocol":"vless","transport":{"Kind":"raw","Raw":{}},"security":{"Kind":"reality","Reality":{"Target":" old target ","ServerNames":["sni","","sni"],"PrivateKey":"secret-original","ShortIDs":null,"Fingerprint":7.00,"ServerName":"","PublicKey":null,"ShortID":"old","unknown":{"big":9007199254740993123,"decimal":2.370,"exponent":1.20e+30}},"TLS":null},"protocol_config":{"kept":false}},
    {"id":"empty","tag":"empty","protocol":"vless","transport":{"Kind":"ws"},"security":{"Kind":"reality","Reality":{}}},
    {"id":"other","tag":"other","protocol":"hysteria2","security":{"Kind":"tls","TLS":{}}}
  ]`;
  const submissions=[];let props={inboundsText:input,disabled:false,onSubmit:text=>submissions.push(text)};
  await act(async()=>{renderer=create(React.createElement(InboundRealityEditor,props));});
  const control=label=>renderer.root.find(entry=>['input','select','textarea'].includes(entry.type)&&entry.props['aria-label']===label);
  const button=label=>renderer.root.findAllByType('button').find(entry=>entry.props['aria-label']===label||entry.children.join('')===label);
  const change=async(label,value)=>{await act(async()=>{control(label).props.onChange({target:{value}});});};
  const click=async(label)=>{assert.equal(button(label).props.disabled??false,false);await act(async()=>{button(label).props.onClick();});};
  const open=async(index=0)=>{await change('Existing local REALITY inbound',String(index));await click('Edit inbound REALITY fields');};
  const set=async(name,value)=>{await change(`${name} action`,'set');await change(`${name} value`,value);};
  const update=async(patch)=>{props={...props,...patch};await act(async()=>{renderer.update(React.createElement(InboundRealityEditor,props));});};
  const dialogs=()=>renderer.root.findAll(e=>e.props.role==='dialog');
  await open();assert.ok(!JSON.stringify(renderer.toJSON()).includes('secret-original'));
  assert.equal(renderer.root.findAllByType('select').filter(e=>e.props['aria-label']?.endsWith(' action')).length,9);
  await click('Submit REALITY to local Draft');assert.equal(submissions.at(-1),input);
  await open();await set('Target','cancelled');const count=submissions.length;await click('Cancel REALITY edit');assert.equal(submissions.length,count);
  await open();
  const values={Target:' target, unchanged whitespace ',PrivateKey:'secret-new',Fingerprint:' arbitrary fp ',ServerName:' arbitrary sni ',PublicKey:'public',ShortID:' single id ',SpiderX:' /raw '};
  for(const [name,value] of Object.entries(values))await set(name,value);
  assert.equal(control('PrivateKey value').props.type,'password');
  for(const name of ['ServerNames','ShortIDs']){
    await change(`${name} action`,'set');
    if(name==='ServerNames')await click('Remove ServerNames row 2');else for(let i=0;i<2;i++)await click('Add ShortIDs row');
    await click(`Add ${name} row`);
    for(const [i,value] of ['', ' same, unsplit ', ' same, unsplit '].entries())await change(`${name} row ${i+1}`,value);
    await change(`${name} action`,'keep');await change(`${name} action`,'set');assert.equal(control(`${name} row 2`).props.value,' same, unsplit ');
  }
  await click('Submit REALITY to local Draft');const expected=parse(input);Object.assign(expected[0].security.Reality,values,{ServerNames:['',' same, unsplit ',' same, unsplit '],ShortIDs:['',' same, unsplit ',' same, unsplit ']});
  assert.deepEqual(parse(submissions.at(-1)),expected);for(const token of ['9007199254740993123','2.370','1.20e+30'])assert.ok(submissions.at(-1).includes(token));
  await open();for(const name of Object.keys(values).concat(['ServerNames','ShortIDs']))await change(`${name} action`,'unset');await click('Submit REALITY to local Draft');
  const unset=parse(input);for(const name of Object.keys(values).concat(['ServerNames','ShortIDs']))delete unset[0].security.Reality[name];assert.deepEqual(parse(submissions.at(-1)),unset);
  await open(1);await change('ServerNames action','set');await change('ShortIDs action','set');await set('Target','');await click('Submit REALITY to local Draft');
  const empty=parse(input);Object.assign(empty[1].security.Reality,{ServerNames:[],ShortIDs:[],Target:''});assert.deepEqual(parse(submissions.at(-1)),empty);
  // An invalid original member remains opaque until explicitly replaced; no business validation of target/shortIds.
  const invalid=parse(input);invalid[0].security.Reality.PrivateKey={opaque:'secret-shape'};invalid[0].security.Reality.ServerNames=42;
  await update({inboundsText:stringify(invalid)});await open();assert.ok(!JSON.stringify(renderer.toJSON()).includes('secret-shape'));await click('Submit REALITY to local Draft');assert.equal(submissions.at(-1),props.inboundsText);
  await open();await change('ServerNames action','set');assert.equal(renderer.root.findAllByType('input').length,0);await click('Submit REALITY to local Draft');assert.deepEqual(parse(submissions.at(-1))[0].security.Reality.ServerNames,[]);
  await update({inboundsText:input});await open();await update({disabled:true});assert.equal(dialogs().length,0);await update({disabled:false});assert.equal(dialogs().length,0);
  await open();await update({inboundsText:input+' '});assert.equal(dialogs().length,0);await open();await change('Existing local REALITY inbound','1');assert.equal(dialogs().length,0);
  for(const arm of [null,[],7]){const bad=parse(input);bad[0].security.Reality=arm;await update({inboundsText:stringify(bad)});await change('Existing local REALITY inbound','0');assert.equal(button('Edit inbound REALITY fields').props.disabled,true);assert.ok(renderer.root.findAll(e=>e.props.role==='alert').length);}
  for(const bad of ['{','{}','[null]','[{"id":1,"tag":"t","protocol":"vless"}]']){await update({inboundsText:bad});assert.equal(dialogs().length,0);assert.ok(renderer.root.findAll(e=>e.props.role==='alert').length);}
  console.log('REALITY component: PASS (nine fields, presence, strings, hidden key, lossless local edits, cancellation and invalidation)');
} finally {if(renderer)await act(async()=>renderer.unmount());await vite.close();}
