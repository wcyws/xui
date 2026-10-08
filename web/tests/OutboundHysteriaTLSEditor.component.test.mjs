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
  const { OutboundHysteriaTLSEditor } = await vite.ssrLoadModule('/src/features/xray/OutboundHysteriaTLSEditor.tsx');
  const input = `[
    {"id":" opaque/hy2 ? ","tag":"kept","protocol":"hysteria2","send_through":null,"dependency_outbound_id":"kept",
     "hysteria2":{"version":null,"address":"old.example","port":443,"transport":{"Kind":null,"Hysteria":{"Version":1.20e+30,"Auth":"untouched-secret","UDPIdleTimeout":0}},
      "security":{"Kind":"tls","TLS":{"ServerName":null,"ALPN":["", "h3", "h3"],"MinVersion":"","MaxVersion":"1.3","CipherSuites":null,"AllowInsecure":false,"Fingerprint":"","DisableSystemRoot":false,"EnableSessionResumption":null,"CurvePreferences":[],"PinnedPeerCertSHA256":"old-pin","VerifyPeerCertByName":null,"ECHConfigList":"old-ech","RejectUnknownSNI":true,"ECHServerKeys":17,"Certificates":"unrelated-bad-shape","unknown":{"big":9007199254740993123,"decimal":2.370}}},"final_mask":{"kept":0}},"mux":{"enabled":false}},
    {"id":"empty","tag":"empty","protocol":"hysteria2","hysteria2":{"security":{"Kind":"tls","TLS":{}}}},
    {"id":"other","tag":"other","protocol":"freedom","freedom":{"user_level":0}}
  ]`;
  const names = ['ServerName','ALPN','Fingerprint','PinnedPeerCertSHA256','VerifyPeerCertByName','DisableSystemRoot','AllowInsecure','MinVersion','MaxVersion','CipherSuites','EnableSessionResumption','CurvePreferences','ECHConfigList'];
  const values = {ServerName:' name , unchanged ',ALPN:['','h3','h3'],Fingerprint:'',PinnedPeerCertSHA256:' raw,pin ',VerifyPeerCertByName:' raw,name ',DisableSystemRoot:true,AllowInsecure:true,MinVersion:'1.2',MaxVersion:'1.3',CipherSuites:' suite ',EnableSessionResumption:true,CurvePreferences:['X25519','','X25519'],ECHConfigList:' raw ech '};
  const submissions=[];
  let props={outboundsText:input,disabled:false,onSubmit:text=>submissions.push(text)};
  await act(async()=>{renderer=create(React.createElement(OutboundHysteriaTLSEditor,props));});
  const control=label=>renderer.root.find(e=>['input','select'].includes(e.type)&&e.props['aria-label']===label);
  const button=label=>renderer.root.findAllByType('button').find(e=>e.children.join('')===label);
  const change=async(label,value)=>{await act(async()=>control(label).props.onChange({target:{value}}));};
  const click=async label=>{assert.equal(button(label).props.disabled??false,false);await act(async()=>button(label).props.onClick());};
  const open=async(index=0)=>{await change('Existing local Hysteria2 TLS outbound',String(index));await click('Edit outbound Hysteria2 TLS fields');};
  const update=async patch=>{props={...props,...patch};await act(async()=>renderer.update(React.createElement(OutboundHysteriaTLSEditor,props)));};
  const dialogs=()=>renderer.root.findAll(e=>e.props.role==='dialog');
  const set=async(name,value)=>{
    await change(`${name} action`,'set');
    if(Array.isArray(value)){
      while(renderer.root.findAll(e=>e.type==='input'&&e.props['aria-label']?.startsWith(`${name} row `)).length) await act(async()=>renderer.root.find(e=>e.type==='button'&&e.props['aria-label']===`Remove ${name} row 1`).props.onClick());
      for(const [i,row] of value.entries()){await click(`Add ${name} row`);await change(`${name} row ${i+1}`,row);}
    }else await change(`${name} value`,String(value));
  };
  assert.equal(control('Existing local Hysteria2 TLS outbound').props.value,'');
  await open();
  assert.deepEqual(renderer.root.findAllByType('select').filter(e=>e.props['aria-label']?.endsWith(' action')).map(e=>e.props['aria-label']),names.map(n=>`${n} action`));
  assert.match(JSON.stringify(renderer.toJSON()),/1.20e\+30|read-only|None|Hex SHA256/);
  assert.doesNotMatch(JSON.stringify(renderer.toJSON()),/untouched-secret|Certificates action|RejectUnknownSNI action|ECHServerKeys action/);
  await click('Submit Hysteria2 TLS to local Draft');assert.equal(submissions.at(-1),input);
  await open();await set('ServerName','cancelled');await click('Cancel Hysteria2 TLS edit');assert.equal(submissions.length,1);
  await open(1);for(const n of names)await change(`${n} action`,'unset');await click('Submit Hysteria2 TLS to local Draft');assert.equal(submissions.at(-1),input);
  await open();
  for(const [name,value] of Object.entries(values))await set(name,value);
  await change('ServerName action','keep');await change('ServerName action','set');assert.equal(control('ServerName value').props.value,values.ServerName);
  await click('Submit Hysteria2 TLS to local Draft');
  const expected=parse(input);Object.assign(expected[0].hysteria2.security.TLS,values);
  assert.deepEqual(parse(submissions.at(-1)),expected);
  for(const token of ['9007199254740993123','2.370','1.20e+30'])assert.ok(submissions.at(-1).includes(token));
  assert.deepEqual(Object.keys(parse(submissions.at(-1))[0].hysteria2.security.TLS),Object.keys(expected[0].hysteria2.security.TLS));
  await open();for(const n of names)await change(`${n} action`,'unset');await click('Submit Hysteria2 TLS to local Draft');
  const unset=parse(input);for(const n of names)delete unset[0].hysteria2.security.TLS[n];assert.deepEqual(parse(submissions.at(-1)),unset);
  await open();await set('ALPN',[]);await set('CurvePreferences',[]);await set('AllowInsecure',false);await click('Submit Hysteria2 TLS to local Draft');
  const empty=parse(input);Object.assign(empty[0].hysteria2.security.TLS,{ALPN:[],CurvePreferences:[],AllowInsecure:false});assert.deepEqual(parse(submissions.at(-1)),empty);
  for(const value of [undefined,null,'',false,0,[],{}]){
    const rows=parse(input);rows[0].hysteria2.security.TLS.ServerName=value;const text=stringify(rows);
    await update({outboundsText:text});await open();await set('ECHConfigList','changed');await click('Submit Hysteria2 TLS to local Draft');
    rows[0].hysteria2.security.TLS.ECHConfigList='changed';assert.deepEqual(parse(submissions.at(-1)),parse(stringify(rows)));
  }
  await update({outboundsText:input});await open();await change('Existing local Hysteria2 TLS outbound','1');assert.equal(dialogs().length,0);
  for(const patch of [{outboundsText:input+' '},{disabled:true}]){await update({outboundsText:input,disabled:false});await open();await update(patch);assert.equal(dialogs().length,0);}
  const beforeBad=submissions.length;
  for(const text of ['{','null','{}','[null]']){await update({outboundsText:text,disabled:false});assert.match(JSON.stringify(renderer.toJSON()),/Cannot edit Hysteria2 TLS fields/);}
  for(const target of ['hysteria2','security','TLS','Kind'])for(const malformed of [null,[],3,'bad',undefined]){
    const rows=parse(input);
    if(target==='hysteria2')rows[0].hysteria2=malformed;
    else if(target==='security')rows[0].hysteria2.security=malformed;
    else rows[0].hysteria2.security[target]=malformed;
    await update({outboundsText:stringify(rows),disabled:false});await change('Existing local Hysteria2 TLS outbound','0');
    assert.equal(button('Edit outbound Hysteria2 TLS fields').props.disabled,true);
  }
  assert.equal(submissions.length,beforeBad);
  console.log('OutboundHysteriaTLSEditor: PASS (thirteen fields, exact strings/lists/presence/tokens, Keep/Set/Unset, cancel/no-op, relevant shape and stale isolation)');
}finally{
  if(renderer)await act(async()=>renderer.unmount());
  delete globalThis.IS_REACT_ACT_ENVIRONMENT;await vite.close();
}
