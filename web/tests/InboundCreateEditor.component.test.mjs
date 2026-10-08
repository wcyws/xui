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
    await update({inboundsText:text});await click('Add inbound');
    for(const label of ['protocol','tag','port'])assert.equal(control(`New inbound ${label}`).props.value,'');
    assert.deepEqual(control('New inbound protocol').findAllByType('option').slice(1).map(e=>e.props.value),['vless','hysteria2']);
    assert.equal(button('Add inbound to local Draft').props.disabled,true);
    await change('New inbound protocol','vless');
    for(const label of ['transport','security','decryption','flow'])assert.equal(control(`New inbound ${label}`).props.value,'');
    assert.deepEqual(control('New inbound transport').findAllByType('option').slice(1).map(e=>e.props.value),['raw','xhttp','ws','grpc']);
    assert.deepEqual(control('New inbound security').findAllByType('option').slice(1).map(e=>e.props.value),['none','tls','reality']);
    await change('New inbound tag','duplicate');await change('New inbound port','12345');await change('New inbound transport',transport);await change('New inbound security',security);
    assert.equal(button('Add inbound to local Draft').props.disabled,true);await change('New inbound decryption','none');
    const before=submissions.length;await click('Cancel inbound creation');assert.equal(submissions.length,before);
    await click('Add inbound');await change('New inbound protocol','vless');await change('New inbound tag','  ');await change('New inbound port','65535');
    await change('New inbound transport',transport);await change('New inbound security',security);await change('New inbound decryption',' none ');
    if(transport==='grpc')await change('New inbound flow','xtls-rprx-vision');
    assert.equal(button('Add inbound to local Draft').props.disabled,false);await click('Add inbound to local Draft');
    const rows=parse(submissions.at(-1));assert.deepEqual(rows.slice(0,-1),parse(text));
    assert.deepEqual(rows.at(-1),parse(JSON.stringify({id:text==='[]'?'inbound-1':'inbound-2',tag:'  ',port:65535,protocol:'vless',protocol_config:{decryption:' none ',...(transport==='grpc'?{flow:'xtls-rprx-vision'}:{})},transport:{Kind:transport,[{raw:'Raw',xhttp:'XHTTP',ws:'WS',grpc:'GRPC'}[transport]]:{}},security:{Kind:security,...(security==='none'?{}:{[security==='tls'?'TLS':'Reality']:{}})}})));
    if(text===existing)for(const token of ['9007199254740993123','1.20e+30'])assert.ok(submissions.at(-1).includes(token));
    assert.equal(dialogs().length,0);
  }
  await update({inboundsText:'[]'});await click('Add inbound');await change('New inbound protocol','vless');await change('New inbound tag','x');await change('New inbound decryption','none');await change('New inbound transport','ws');await change('New inbound security','reality');await change('New inbound port','1');assert.equal(button('Add inbound to local Draft').props.disabled,true);
  assert.match(JSON.stringify(renderer.toJSON()),/WebSocket cannot use REALITY/);await change('New inbound security','tls');assert.equal(button('Add inbound to local Draft').props.disabled,false);
  for(const port of ['0','65536','1.2','1e3','-1','']){await change('New inbound port',port);assert.equal(button('Add inbound to local Draft').props.disabled,true);}
  await change('New inbound protocol','hysteria2');await change('New inbound port','1');assert.match(JSON.stringify(renderer.toJSON()),/Hysteria2 version 2/);await click('Add inbound to local Draft');
  assert.deepEqual(parse(submissions.at(-1))[0],parse('{"id":"inbound-1","tag":"x","port":1,"protocol":"hysteria2","protocol_config":{"version":2},"transport":{"Kind":"hysteria","Hysteria":{"Version":2}},"security":{"Kind":"tls","TLS":{}}}'));
  await update({inboundsText:submissions.at(-1)});await click('Add inbound');await change('New inbound protocol','hysteria2');await change('New inbound tag','x');await change('New inbound port','1');await click('Add inbound to local Draft');assert.equal(parse(submissions.at(-1))[1].id,'inbound-2');
  const count=submissions.length;await click('Add inbound');await update({inboundsText:props.inboundsText+' '});assert.equal(dialogs().length,0);
  await click('Add inbound');await update({disabled:true});assert.equal(dialogs().length,0);assert.equal(button('Add inbound').props.disabled,true);await update({disabled:false});
  await update({inboundsText:'[null]'});assert.equal(button('Add inbound').props.disabled,true);assert.equal(submissions.length,count);
  console.log('Inbound creation component: PASS (empty/existing, four transports/three securities, exact matching arms, fixed HY2, explicit inputs, Cancel, stable IDs/lossless/lifetime)');
} finally {if(renderer)await act(async()=>renderer.unmount());await vite.close();}
