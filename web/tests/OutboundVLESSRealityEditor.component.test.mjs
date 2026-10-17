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
  const { OutboundVLESSRealityEditor } = await vite.ssrLoadModule('/src/features/xray/OutboundVLESSRealityEditor.tsx');
  const input = `[
    {"id":"ordinary","tag":"kept","protocol":"vless","send_through":null,"dependency_outbound_id":"kept",
     "vless":{"address":"old.example","port":443,"transport":{"Kind":"grpc","GRPC":{"ServiceName":"kept","IdleTimeout":1.20e+30},"Raw":{"keep":false},"XHTTP":{"extra":{"big":9007199254740993123}},"WS":{"Headers":{"Host":"untouched"}}},
      "security":{"Kind":"reality","TLS":{"Certificates":"unrelated-bad-shape"},"Reality":{"Fingerprint":null,"ServerName":"","PublicKey":"old-public","ShortID":"aabb","SpiderX":"/old","Target":"secret-server-target","ServerNames":["secret-server-name"],"PrivateKey":"secret-server-private","ShortIDs":["secret-server-short"],"unknown":{"big":9007199254740993123,"decimal":2.370,"flag":false,"zero":0,"nil":null}}},"final_mask":{"kept":0}},"mux":{"enabled":false},"hysteria2":{"opaque":null},"wireguard":{"opaque":0},"socks":{"opaque":false},"http":{"opaque":[]},"freedom":{"opaque":{}},"blackhole":{"opaque":""}},
    {"id":"empty","tag":"empty","protocol":"vless","vless":{"transport":{"Kind":"xhttp","XHTTP":{}},"security":{"Kind":"reality","Reality":{}}}},
    {"id":"other","tag":"other","protocol":"freedom","freedom":{"user_level":0}}
  ]`;
  const names = ['Fingerprint','ServerName','PublicKey','ShortID','SpiderX'];
  const values = {Fingerprint:' unrecognized fingerprint ',ServerName:' name , unchanged ',PublicKey:' raw public ',ShortID:' not hex ',SpiderX:''};
  const submissions=[];
  let props={outboundsText:input,disabled:false,onSubmit:text=>submissions.push(text)};
  await act(async()=>{renderer=create(React.createElement(OutboundVLESSRealityEditor,props));});
  const control=label=>renderer.root.find(e=>['input','select'].includes(e.type)&&e.props['aria-label']===label);
  const button=label=>renderer.root.findAllByType('button').find(e=>e.children.join('')===label);
  const change=async(label,value)=>{await act(async()=>control(label).props.onChange({target:{value}}));};
  const click=async label=>{assert.equal(button(label).props.disabled??false,false);await act(async()=>button(label).props.onClick());};
  const open=async(index=0)=>{await change('Existing local VLESS REALITY outbound',String(index));await click('Edit outbound VLESS REALITY fields');};
  const update=async patch=>{props={...props,...patch};await act(async()=>renderer.update(React.createElement(OutboundVLESSRealityEditor,props)));};
  const dialogs=()=>renderer.root.findAll(e=>e.props.role==='dialog');
  const set=async(name,value)=>{await change(`${name} action`,'set');await change(`${name} value`,value);};
  assert.equal(control('Existing local VLESS REALITY outbound').props.value,'');
  await open();
  assert.deepEqual(renderer.root.findAllByType('select').filter(e=>e.props['aria-label']?.endsWith(' action')).map(e=>e.props['aria-label']),names.map(n=>`${n} action`));
  assert.match(JSON.stringify(renderer.toJSON()),/read-only/);
  assert.doesNotMatch(JSON.stringify(renderer.toJSON()),/secret-server|Target action|ServerNames action|PrivateKey action|ShortIDs action|Generate/);
  await click('Submit VLESS REALITY to local Draft');assert.equal(submissions.at(-1),input);
  await open();await set('PublicKey','old-public');await click('Submit VLESS REALITY to local Draft');assert.equal(submissions.at(-1),input);
  await open();await set('ServerName','cancelled');await click('Cancel VLESS REALITY edit');assert.equal(submissions.length,2);
  await open(1);for(const n of names)await change(`${n} action`,'unset');await click('Submit VLESS REALITY to local Draft');assert.equal(submissions.at(-1),input);
  await open();
  for(const [name,value] of Object.entries(values))await set(name,value);
  await change('ServerName action','keep');await change('ServerName action','set');assert.equal(control('ServerName value').props.value,values.ServerName);
  await click('Submit VLESS REALITY to local Draft');
  const expected=parse(input);Object.assign(expected[0].vless.security.Reality,values);
  assert.deepEqual(parse(submissions.at(-1)),expected);
  for(const token of ['9007199254740993123','2.370','1.20e+30'])assert.ok(submissions.at(-1).includes(token));
  assert.deepEqual(Object.keys(parse(submissions.at(-1))[0].vless.security.Reality),Object.keys(expected[0].vless.security.Reality));
  await open();for(const n of names)await change(`${n} action`,'unset');await click('Submit VLESS REALITY to local Draft');
  const unset=parse(input);for(const n of names)delete unset[0].vless.security.Reality[n];assert.deepEqual(parse(submissions.at(-1)),unset);
  for(const value of [undefined,null,'',false,0,[],{}]){
    const rows=parse(input);rows[0].vless.security.Reality.ServerName=value;const text=stringify(rows);
    await update({outboundsText:text});await open();await set('PublicKey','changed');await click('Submit VLESS REALITY to local Draft');
    rows[0].vless.security.Reality.PublicKey='changed';assert.deepEqual(parse(submissions.at(-1)),parse(stringify(rows)));
  }
  await update({outboundsText:input});await open();await change('Existing local VLESS REALITY outbound','1');assert.equal(dialogs().length,0);
  for(const patch of [{outboundsText:input+' '},{disabled:true}]){await update({outboundsText:input,disabled:false});await open();await update(patch);assert.equal(dialogs().length,0);}
  const beforeBad=submissions.length;
  for(const text of ['{','null','{}','[null]']){await update({outboundsText:text,disabled:false});assert.match(JSON.stringify(renderer.toJSON()),/Cannot edit VLESS REALITY fields/);}
  for(const target of ['vless','transport','security','Reality','Kind'])for(const malformed of [null,[],3,'bad',undefined]){
    const rows=parse(input);
    if(target==='vless')rows[0].vless=malformed;
    else if(target==='transport')rows[0].vless.transport=malformed;
    else if(target==='security')rows[0].vless.security=malformed;
    else rows[0].vless.security[target]=malformed;
    await update({outboundsText:stringify(rows),disabled:false});await change('Existing local VLESS REALITY outbound','0');
    assert.equal(button('Edit outbound VLESS REALITY fields').props.disabled,true);
  }
  assert.equal(submissions.length,beforeBad);
  for(const [kind,arm] of Object.entries({xhttp:'XHTTP',grpc:'GRPC'})) {
    const rows=parse(input);rows[0].vless.transport={Kind:kind,[arm]:{},other:{keep:parse('2.370')}};
    for(const source of [undefined,null,'']) for(const id of [undefined,null,'','ordinary']) {
      rows[0].vless.service_uuid=source;rows[0].vless.id=id;
      const text=stringify(rows);await update({outboundsText:text});await open();await set('ServerName','edited');await click('Submit VLESS REALITY to local Draft');
      const expected=parse(text);expected[0].vless.security.Reality.ServerName='edited';assert.deepEqual(parse(submissions.at(-1)),expected);
    }
  }
  for(const source of ['internal',false,0,[],{}]) {
    const rows=parse(input);rows[0].vless.service_uuid=source;rows[0].vless.id='conflict';
    await update({outboundsText:stringify(rows)});await change('Existing local VLESS REALITY outbound','0');assert.equal(button('Edit outbound VLESS REALITY fields').props.disabled,true);
  }
  for(const security of [{Kind:'none'},{Kind:'tls',TLS:{}},{Kind:[],Reality:{}}]) {
    const rows=parse(input);rows[0].vless.security=security;await update({outboundsText:stringify(rows)});await change('Existing local VLESS REALITY outbound','0');assert.equal(button('Edit outbound VLESS REALITY fields').props.disabled,true);
  }
  for(const transport of [{Kind:'raw',Raw:{}},{Kind:'ws',WS:{}},{Kind:'xhttp',XHTTP:[]},{Kind:'grpc',GRPC:null},{Kind:'grpc'},{Kind:[],Raw:{}}]) {
    const rows=parse(input);rows[0].vless.transport=transport;await update({outboundsText:stringify(rows)});await change('Existing local VLESS REALITY outbound','0');assert.equal(button('Edit outbound VLESS REALITY fields').props.disabled,true);
  }
  console.log('OutboundVLESSRealityEditor: PASS (five original fields, exact strings/presence/tokens, ordinary XHTTP/gRPC and original source gates, Keep/Set/Unset, cancel/no-op, relevant shape and stale isolation)');
}finally{
  if(renderer)await act(async()=>renderer.unmount());
  delete globalThis.IS_REACT_ACT_ENVIRONMENT;await vite.close();
}
