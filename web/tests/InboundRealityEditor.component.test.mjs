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
  const submissions=[];let pending=[];const client={generateRealityKeyPair:signal=>new Promise(resolve=>pending.push({signal,resolve})),generateRealityShortID:signal=>new Promise(resolve=>pending.push({signal,resolve}))};let props={client,inboundsText:input,disabled:false,onSubmit:text=>submissions.push(text)};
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

  await update({inboundsText:input});await open();await set('Target','untouched manual edit');
  const beforeGenerate=submissions.length;
  await click('Generate REALITY key pair');assert.equal(button('Generate REALITY key pair').props.disabled,true);assert.equal(button('Submit REALITY to local Draft').props.disabled,true);
  await act(async()=>pending.at(-1).resolve({ok:true,value:{private_key:'generated-private',public_key:'generated-public'}}));
  assert.equal(submissions.length,beforeGenerate);assert.equal(control('Target value').props.value,'untouched manual edit');
  assert.equal(control('PrivateKey action').props.value,'set');assert.equal(control('PrivateKey value').props.value,'generated-private');assert.equal(control('PrivateKey value').props.type,'password');assert.equal(control('PublicKey value').props.value,'generated-public');
  await click('Generate REALITY key pair');await act(async()=>pending.at(-1).resolve({ok:false,error:{phase:'fetch',cause:'backend_error',code:'INTERNAL_ERROR',requestId:'safe-request',message:'Internal server error'}}));
  assert.equal(control('PrivateKey value').props.value,'generated-private');assert.equal(control('Target value').props.value,'untouched manual edit');assert.ok(JSON.stringify(renderer.toJSON()).includes('safe-request'));
  await click('Generate REALITY key pair');const stale=pending.at(-1);await set('SpiderX','manual wins');assert.equal(stale.signal.aborted,true);
  await click('Generate REALITY key pair');const fresh=pending.at(-1);await act(async()=>stale.resolve({ok:true,value:{private_key:'stale',public_key:'stale'}}));assert.equal(button('Generate REALITY key pair').props.disabled,true);
  await act(async()=>fresh.resolve({ok:true,value:{private_key:'fresh',public_key:'fresh-public'}}));assert.equal(control('PrivateKey value').props.value,'fresh');assert.equal(control('SpiderX value').props.value,'manual wins');
  await click('Generate REALITY key pair');const staleFailure=pending.at(-1);await set('SpiderX','manual wins');await click('Generate REALITY key pair');const currentRequest=pending.at(-1);await act(async()=>staleFailure.resolve({ok:false,error:{message:'stale failure'}}));assert.equal(button('Generate REALITY key pair').props.disabled,true);assert.ok(!JSON.stringify(renderer.toJSON()).includes('stale failure'));await act(async()=>currentRequest.resolve({ok:true,value:{private_key:'fresh',public_key:'fresh-public'}}));
  await click('Submit REALITY to local Draft');const generated=parse(input);Object.assign(generated[0].security.Reality,{Target:'untouched manual edit',PrivateKey:'fresh',PublicKey:'fresh-public',SpiderX:'manual wins'});assert.deepEqual(parse(submissions.at(-1)),generated);
  for(const invalidate of [async()=>click('Cancel REALITY edit'),async()=>change('Existing local REALITY inbound','1'),async()=>update({inboundsText:input+' '}),async()=>update({disabled:true}),async()=>update({client:{...client}})]){
    await update({inboundsText:input,disabled:false,client});await open();await click('Generate REALITY key pair');const old=pending.at(-1);await invalidate();assert.equal(old.signal.aborted,true);await act(async()=>old.resolve({ok:true,value:{private_key:'late-private',public_key:'late-public'}}));assert.equal(dialogs().length,0);assert.ok(!JSON.stringify(renderer.toJSON()).includes('late-private'));
  }
  // Server-list generation consumes the effective action, preserves exact rows and other edits.
  const add = 'Generate and add one server ShortID';
  const generatedShortID = '0123456789abcdef';
  const finishShortID = async () => act(async()=>pending.at(-1).resolve({ok:true,value:{short_id:generatedShortID}}));
  const listInput=parse(input);listInput[0].security.Reality.ShortIDs=['',' same, unsplit ',' same, unsplit '];
  for(const action of ['keep','set','unset']) {
    await update({inboundsText:stringify(listInput),disabled:false,client});await open();
    await set('Target','other manual edit');await set('ShortID','client manual edit');
    await change('ShortIDs action','set');await change('ShortIDs row 2','manual server row');
    await change('ShortIDs action',action);
    const before=submissions.length;await click(add);
    assert.equal(button('Generate REALITY key pair').props.disabled,true);assert.equal(button(add).props.disabled,true);assert.equal(button('Submit REALITY to local Draft').props.disabled,true);
    await finishShortID();assert.equal(submissions.length,before);
    const expectedRows=action==='keep'?['',' same, unsplit ',' same, unsplit ']:action==='set'?['','manual server row',' same, unsplit ']:[];
    assert.equal(control('ShortIDs action').props.value,'set');
    assert.deepEqual(renderer.root.findAll(e=>e.type==='input'&&/^ShortIDs row /.test(e.props['aria-label']??'')).map(e=>e.props.value),[...expectedRows,generatedShortID]);
    assert.equal(control('Target value').props.value,'other manual edit');assert.equal(control('ShortID value').props.value,'client manual edit');
    await click('Submit REALITY to local Draft');const expected=parse(stringify(listInput));Object.assign(expected[0].security.Reality,{ShortIDs:[...expectedRows,generatedShortID],Target:'other manual edit',ShortID:'client manual edit'});assert.deepEqual(parse(submissions.at(-1)),expected);
  }
  for(const original of [undefined,null]) {
    const source=parse(input);if(original===undefined)delete source[0].security.Reality.ShortIDs;else source[0].security.Reality.ShortIDs=original;
    await update({inboundsText:stringify(source)});await open();await click(add);await finishShortID();assert.equal(control('ShortIDs row 1').props.value,generatedShortID);await click('Cancel REALITY edit');
  }
  const malformed=parse(input);malformed[0].security.Reality.ShortIDs=['kept',42];
  await update({inboundsText:stringify(malformed)});await open();assert.equal(button(add).props.disabled,true);
  await change('ShortIDs action','unset');await click(add);await finishShortID();assert.equal(control('ShortIDs row 1').props.value,generatedShortID);await click('Cancel REALITY edit');
  await update({inboundsText:stringify(listInput)});await open();await set('Target','failure keeps this');await click(add);
  await act(async()=>pending.at(-1).resolve({ok:false,error:{message:'ShortID failure',code:'INTERNAL_ERROR',requestId:'short-id-failure'}}));
  assert.equal(control('Target value').props.value,'failure keeps this');assert.equal(control('ShortIDs action').props.value,'keep');assert.ok(JSON.stringify(renderer.toJSON()).includes('short-id-failure'));
  await click(add);const staleShortID=pending.at(-1);await set('ShortID','manual wins');assert.equal(staleShortID.signal.aborted,true);
  await click('Generate REALITY key pair');const freshPair=pending.at(-1);await act(async()=>staleShortID.resolve({ok:true,value:{short_id:'late-short-id'}}));assert.equal(button(add).props.disabled,true);assert.equal(control('ShortIDs action').props.value,'keep');
  await act(async()=>freshPair.resolve({ok:true,value:{private_key:'fresh-pair-private',public_key:'fresh-pair-public'}}));
  await click(add);const staleShortFailure=pending.at(-1);await set('Target','new edit');await click(add);const freshShort=pending.at(-1);
  await act(async()=>staleShortFailure.resolve({ok:false,error:{message:'late short failure'}}));assert.equal(button(add).props.disabled,true);assert.ok(!JSON.stringify(renderer.toJSON()).includes('late short failure'));
  await act(async()=>freshShort.resolve({ok:true,value:{short_id:generatedShortID}}));await click('Cancel REALITY edit');
  await open();const beforeCancel=submissions.length;await click(add);const cancelledShort=pending.at(-1);await click('Cancel REALITY edit');await open(1);
  assert.equal(cancelledShort.signal.aborted,true);await act(async()=>cancelledShort.resolve({ok:true,value:{short_id:'cancelled-late'}}));assert.equal(control('ShortIDs action').props.value,'keep');assert.equal(submissions.length,beforeCancel);
  console.log('REALITY component: PASS (nine fields, presence, strings, hidden key, lossless local edits, cancellation and invalidation)');
} finally {if(renderer)await act(async()=>renderer.unmount());await vite.close();}
