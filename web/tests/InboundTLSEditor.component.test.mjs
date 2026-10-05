import assert from 'node:assert/strict';
import { fileURLToPath } from 'node:url';
import React from 'react';
import { act, create } from 'react-test-renderer';
import { parse, stringify } from 'lossless-json';
import { createServer } from 'vite';
const vite = await createServer({root:fileURLToPath(new URL('..',import.meta.url)),server:{middlewareMode:true},optimizeDeps:{noDiscovery:true,include:[]},appType:'custom'});
let renderer;
try {
  const {InboundTLSEditor} = await vite.ssrLoadModule('/src/features/xray/InboundTLSEditor.tsx');
  const input = `[
    {"id":" opaque/id ? ","tag":"original","protocol":"vless","transport":{"Kind":"raw","Raw":{}},"security":{"Kind":"tls","TLS":{"ALPN":["h2","","h2"],"MinVersion":"1.2","MaxVersion":null,"AllowInsecure":false,"DisableSystemRoot":null,"Certificates":[{"certificateFile":"a","ocspStapling":0,"oneTimeLoading":false,"unknown":9007199254740993123},{"keyFile":"b","buildChain":null}],"unknown":{"decimal":2.370,"exponent":1.20e+30}},"Reality":null}},
    {"id":"hy2","tag":"hy2","protocol":"hysteria2","transport":{"Kind":"hysteria","Hysteria":{"Version":2}},"security":{"Kind":"tls","TLS":{}}},
    {"id":"null","tag":"null","protocol":"vless","transport":{"Kind":"ws"},"security":{"Kind":"tls","TLS":{"Certificates":null}}},
    {"id":"empty","tag":"empty","protocol":"vless","transport":{"Kind":"grpc"},"security":{"Kind":"tls","TLS":{"Certificates":[],"ALPN":7.00}}},
    {"id":"other","tag":"other","protocol":"vless","transport":{"Kind":"raw"},"security":{"Kind":"none","TLS":null}}
  ]`;
  const submissions=[];let props={inboundsText:input,disabled:false,onSubmit:text=>submissions.push(text)};
  await act(async()=>{renderer=create(React.createElement(InboundTLSEditor,props));});
  const control=label=>renderer.root.find(entry=>['input','select','textarea'].includes(entry.type)&&entry.props['aria-label']===label);
  const button=label=>renderer.root.findAllByType('button').find(entry=>entry.props['aria-label']===label||entry.children.join('')===label);
  const change=async(label,value)=>{await act(async()=>{control(label).props.onChange({target:{value}});});};
  const click=async(label)=>{assert.equal(button(label).props.disabled??false,false);await act(async()=>{button(label).props.onClick();});};
  const open=async(index=0)=>{await change('Existing local TLS inbound',String(index));await click('Edit inbound TLS fields');};
  const set=async(name,value)=>{await change(`${name} action`,'set');await change(`${name} value`,value);};
  const update=async(patch)=>{props={...props,...patch};await act(async()=>{renderer.update(React.createElement(InboundTLSEditor,props));});};
  const dialogs=()=>renderer.root.findAll(entry=>entry.props.role==='dialog');
  assert.equal(control('Existing local TLS inbound').findAllByType('option').length,5);
  assert.equal(button('Edit inbound TLS fields').props.disabled,true);
  for(const index of [0,1,2,3]) {
    await open(index);assert.equal(control('Certificates action').props.value,'keep');
    await click('Submit TLS to local Draft');assert.equal(submissions.at(-1),input);
    await open(index);await change('Certificates action','use');await click('Submit TLS to local Draft');
    if(index===1||index===2){const expected=parse(input);expected[index].security.TLS.Certificates=[];assert.deepEqual(parse(submissions.at(-1)),expected);}
    else assert.equal(submissions.at(-1),input);
  }
  await open();await set('MinVersion','cancelled');await click('Cancel TLS edit');assert.equal(dialogs().length,0);
  await open();assert.equal(renderer.root.findAllByType('select').filter(e=>e.props['aria-label']?.endsWith(' action')).length,16);
  for(const [name,value] of Object.entries({ServerName:' sni ',MinVersion:'1.3',MaxVersion:'1.3',CipherSuites:'cipher',AllowInsecure:'true',Fingerprint:' arbitrary ',RejectUnknownSNI:'false',DisableSystemRoot:'true',EnableSessionResumption:'true',PinnedPeerCertSHA256:'one,two',VerifyPeerCertByName:' raw name ',ECHServerKeys:'private-test-value',ECHConfigList:'config'})) await set(name,value);
  assert.equal(control('ECHServerKeys value').props.type,'password');
  for(const name of ['ALPN','CurvePreferences']){
    await change(`${name} action`,'set');
    if(name==='ALPN') {await click('Remove ALPN row 2');await click('Add ALPN row');}
    else for(let i=0;i<3;i++)await click('Add CurvePreferences row');
    for(const [i,value] of ['',' same, unsplit ',' same, unsplit '].entries())await change(`${name} row ${i+1}`,value);
  }
  await change('Certificates action','use');
  await click('Remove certificate 1'); // Keep edits bound to the remaining original entry.
  let certificate=renderer.root.find(entry=>entry.type==='fieldset');
  const cchange=async(label,value)=>{await act(async()=>{certificate.find(entry=>entry.props['aria-label']===label).props.onChange({target:{value}});});certificate=renderer.root.find(entry=>entry.type==='fieldset');};
  for(const [name,value] of Object.entries({certificateFile:' cert path ',keyFile:' key path ',usage:'issue',ocspStapling:'18446744073709551615',oneTimeLoading:'false',buildChain:'true'})){await cchange(`${name} action`,'set');await cchange(`${name} value`,value);}
  await change('Certificates action','keep');await change('Certificates action','use');
  assert.equal(control('ocspStapling value').props.value,'18446744073709551615');
  await click('Add certificate');await click('Submit TLS to local Draft');
  const expected=parse(input),tls=expected[0].security.TLS;
  Object.assign(tls,{ServerName:' sni ',MinVersion:'1.3',MaxVersion:'1.3',CipherSuites:'cipher',AllowInsecure:true,Fingerprint:' arbitrary ',RejectUnknownSNI:false,DisableSystemRoot:true,EnableSessionResumption:true,PinnedPeerCertSHA256:'one,two',VerifyPeerCertByName:' raw name ',ECHServerKeys:'private-test-value',ECHConfigList:'config',ALPN:['',' same, unsplit ',' same, unsplit '],CurvePreferences:['',' same, unsplit ',' same, unsplit '],Certificates:[{certificateFile:' cert path ',keyFile:' key path ',usage:'issue',ocspStapling:parse('18446744073709551615'),oneTimeLoading:false,buildChain:true},{}]});
  assert.deepEqual(parse(submissions.at(-1)),expected);
  for(const token of ['2.370','1.20e+30','7.00','18446744073709551615'])assert.ok(submissions.at(-1).includes(token));
  await open();await change('Certificates action','use');await click('Remove certificate 2');
  await set('ocspStapling','18446744073709551615');
  for(const invalid of ['18446744073709551616','-1','+1','01','1.0','1e2',' 1','1\n']){
    await change('ocspStapling value',invalid);assert.equal(button('Submit TLS to local Draft').props.disabled,true);
  }
  await change('Certificates action','keep');assert.equal(button('Submit TLS to local Draft').props.disabled,false);
  await click('Submit TLS to local Draft');assert.equal(submissions.at(-1),input);
  await open(1);await change('Certificates action','use');await click('Add certificate');
  for(const [name,value] of Object.entries({certificateFile:'',keyFile:'',usage:'',ocspStapling:'0',oneTimeLoading:'false',buildChain:'false'}))await set(name,value);
  await click('Submit TLS to local Draft');assert.deepEqual(parse(submissions.at(-1))[1].security.TLS.Certificates,[{certificateFile:'',keyFile:'',usage:'',ocspStapling:parse('0'),oneTimeLoading:false,buildChain:false}]);
  await open(3);await change('ALPN action','set');await click('Submit TLS to local Draft');assert.deepEqual(parse(submissions.at(-1))[3].security.TLS.ALPN,[]);
  for(const index of [0,1,2,3]){
    await open(index);await change('Certificates action','unset');await click('Submit TLS to local Draft');
    const expected=parse(input);delete expected[index].security.TLS.Certificates;assert.deepEqual(parse(submissions.at(-1)),expected);
  }
  await open();for(const name of ['ALPN','MinVersion','MaxVersion','AllowInsecure','DisableSystemRoot'])await change(`${name} action`,'unset');await click('Submit TLS to local Draft');
  const removed=parse(input);for(const name of ['ALPN','MinVersion','MaxVersion','AllowInsecure','DisableSystemRoot'])delete removed[0].security.TLS[name];assert.deepEqual(parse(submissions.at(-1)),removed);
  await open();await set('MinVersion','1.2');await set('AllowInsecure','false');await click('Submit TLS to local Draft');assert.equal(submissions.at(-1),input);
  await open();await set('MinVersion','stale');await update({disabled:true});assert.equal(dialogs().length,0);
  await update({disabled:false});await open();await update({inboundsText:input+' '});assert.equal(dialogs().length,0);
  await open();await change('Existing local TLS inbound','1');assert.equal(dialogs().length,0);
  for(const bad of ['{','null','[{}]',input.replace('"TLS":{"ALPN"','"TLS":[]{,"ALPN"'),input.replace('"Certificates":[{"certificateFile":"a"','"Certificates":[null,{"certificateFile":"a"')]){
    await update({inboundsText:bad});
    if(renderer.root.findAll(entry=>entry.props['aria-label']==='Existing local TLS inbound').length&&control('Existing local TLS inbound').findAllByType('option').length>1)await change('Existing local TLS inbound','0');
    assert.equal(dialogs().length,0);assert.equal(button('Edit inbound TLS fields').props.disabled,true);
  }
  console.log('Inbound TLS component: PASS (TLS16/certificate6/rows/uint64/presence/local lifetime)');
} finally {if(renderer)await act(async()=>renderer.unmount());await vite.close();}
