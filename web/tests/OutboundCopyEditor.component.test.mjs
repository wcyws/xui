import assert from 'node:assert/strict';
import { fileURLToPath } from 'node:url';
import React from 'react';
import { act, create } from 'react-test-renderer';
import { parse, stringify } from 'lossless-json';
import { createServer } from 'vite';
const vite = await createServer({root:fileURLToPath(new URL('..',import.meta.url)),server:{middlewareMode:true},optimizeDeps:{noDiscovery:true,include:[]},appType:'custom'});
let renderer;
try {
  const {OutboundCopyEditor}=await vite.ssrLoadModule('/src/features/xray/OutboundCopyEditor.tsx');
  const protocols=['freedom','blackhole','socks','http','hysteria2','wireguard'];
  const rows=parse(`[${protocols.map((protocol,i)=>`{"id":"source-${i}","tag":"${protocol}-source","protocol":"${protocol}","${protocol}":{"auth":"private-kept","peers":[{"endpoint":"first"},{"endpoint":"second"}],"nested":{"large":18446744073709551615,"decimal":1.20e+30,"nil":null}},"send_through":null,"dependency_outbound_id":"outbound-1","sockopt":{"tcpFastOpen":false,"happyEyeballs":{"tryDelayMs":18446744073709551615}},"mux":{"enabled":false},"xmux":null,"vless":{"service_uuid":"inactive-private"},"inactive-arm":null,"freedom-other":false,"unknown":9007199254740993123}`).join(',')}, {"id":"outbound-1","tag":"internal","protocol":"vless","vless":{"service_uuid":"hidden"}}, {"id":"ordinary-vless","tag":"ordinary-vless","protocol":"vless","vless":{"id":"authored","transport":{"Kind":"ws","WS":{}},"security":{"Kind":"tls","TLS":{}}}},{"id":"outbound-3","tag":"opaque","protocol":"unknown"}]`);
  const text=stringify(rows,null,2),submissions=[];let props={outboundsText:text,disabled:false,onSubmit:value=>submissions.push(value)};
  await act(async()=>{renderer=create(React.createElement(OutboundCopyEditor,props));});
  const control=label=>renderer.root.find(e=>['input','select'].includes(e.type)&&e.props['aria-label']===label);
  const button=label=>renderer.root.findAllByType('button').find(e=>e.children.join('')===label);
  const change=async(label,value)=>act(async()=>control(label).props.onChange({target:{value}}));
  const click=async label=>act(async()=>button(label).props.onClick());
  const update=async patch=>{props={...props,...patch};await act(async()=>renderer.update(React.createElement(OutboundCopyEditor,props)));};
  const dialogs=()=>renderer.root.findAll(e=>e.props.role==='dialog');
  for(let i=0;i<6;i++) {
    await click('Copy outbound');
    assert.equal(control('Copied outbound tag').props.value,'');assert.equal(control('Local outbound copy source').props.value,'');
    assert.equal(control('Local outbound copy source').findAllByType('option').length,8);
    assert.equal(button('Copy outbound to local Draft').props.disabled,true);
    await change('Local outbound copy source',String(i));assert.equal(button('Copy outbound to local Draft').props.disabled,true);
    await change('Copied outbound tag','  ');const n=submissions.length;await click('Cancel outbound copy');assert.equal(submissions.length,n);
    assert.equal(props.outboundsText,text);await click('Copy outbound');await change('Local outbound copy source',String(i));await change('Copied outbound tag',i===0?rows[i].tag:'  ');
    await click('Copy outbound to local Draft');const result=parse(submissions.at(-1));
    assert.deepEqual(result.slice(0,-1),rows);assert.deepEqual(result.at(-1),{...rows[i],id:'outbound-2',tag:i===0?rows[i].tag:'  '});
    assert.deepEqual(Object.keys(result.at(-1)),Object.keys(rows[i]));
    for(const token of ['18446744073709551615','1.20e+30','9007199254740993123'])assert.ok(submissions.at(-1).includes(token));
    assert.equal(dialogs().length,0);assert.equal(JSON.stringify(renderer.toJSON()).includes('private-kept'),false);
  }
  const {copyOutbound,isCopyProtocol}=await vite.ssrLoadModule('/src/features/xray/outboundCopyFields.ts');
  const {isDeleteProtocol}=await vite.ssrLoadModule('/src/features/xray/outboundDeleteFields.ts');
  const {submitVLESSUpstreamFields}=await vite.ssrLoadModule('/src/features/xray/outboundVLESSUpstreamFields.ts');
  for(const [transport,security] of [['raw','none'],['xhttp','tls'],['ws','tls'],['grpc','reality']]) {
    const ordinary={...rows[7],vless:{...rows[7].vless,transport:{Kind:transport,[{raw:'Raw',xhttp:'XHTTP',ws:'WS',grpc:'GRPC'}[transport]]:{opaque:parse('1.20e+30')}},security:{Kind:security,...(security==='none'?{}:{[security==='tls'?'TLS':'Reality']:{opaque:null}})},final_mask:{tcp:[{type:'fragment',settings:{large:parse('18446744073709551615'),flag:false,nil:null}},{type:'xmc',settings:null}],udp:[]},download_settings:{opaque:[null,false]},level:parse('4294967295')}};
    assert.equal(isDeleteProtocol(ordinary),false);
    for(const credential of ['absent',null,''])for(const upstreamID of ['absent',null,'','private-upstream']) {
      const source=parse(stringify(ordinary));
      if(credential!=='absent')source.vless.service_uuid=credential;
      if(upstreamID==='absent')delete source.vless.id;else source.vless.id=upstreamID;
      const original=stringify([source,rows[6],rows[8]],null,2);await update({outboundsText:original});
      await click('Copy outbound');assert.equal(control('Local outbound copy source').findAllByType('option').length,2);
      await change('Local outbound copy source','0');await change('Copied outbound tag','explicit-copy');await click('Cancel outbound copy');assert.equal(props.outboundsText,original);
      await click('Copy outbound');await change('Local outbound copy source','0');await change('Copied outbound tag','explicit-copy');await click('Copy outbound to local Draft');
      const copied=parse(submissions.at(-1));assert.deepEqual(copied,[source,rows[6],rows[8],{...source,id:'outbound-2',tag:'explicit-copy'}]);
      assert.equal(isDeleteProtocol(copied.at(-1)),false);
      const repaired=parse(submitVLESSUpstreamFields(submissions.at(-1),3,{...Object.fromEntries(['address','port','encryption','flow','level'].map(k=>[k,{action:'keep',text:''}])),id:{action:'set',text:'explicit-repaired'}}));
      assert.deepEqual(repaired.slice(0,3),copied.slice(0,3));assert.equal(repaired.at(-1).vless.id,'explicit-repaired');
      assert.deepEqual(parse(copyOutbound(original,0,'explicit-copy')),copied);
    }
  }
  const base=parse(stringify(rows[7]));
  const invalid=[...['internal',false,0,{},[]].map(service_uuid=>({...base,vless:{...base.vless,service_uuid}})),
    ...[undefined,null,[],false,3,'bad'].map(vless=>({...base,vless})),
    ...[{Kind:'unknown',Raw:{}},{Kind:'raw',Raw:null},{Kind:'ws',WS:[]},null,[],{Kind:3,Raw:{}}].map(transport=>({...base,vless:{...base.vless,transport}})),
    ...[{Kind:'tls',TLS:null},{Kind:'reality',Reality:[]},{Kind:'unknown'},null,[],{Kind:3}].map(security=>({...base,vless:{...base.vless,security}}))];
  for(const source of invalid){
    assert.equal(isCopyProtocol(source),false);assert.throws(()=>copyOutbound(stringify([source]),0,'new'));
    const original=stringify([source]);await update({outboundsText:original});assert.equal(button('Copy outbound').props.disabled,true);assert.equal(props.outboundsText,original);
  }
  await update({outboundsText:text});
  await update({outboundsText:submissions.at(-1)});await click('Copy outbound');await change('Local outbound copy source','0');await change('Copied outbound tag','another');await click('Copy outbound to local Draft');assert.equal(parse(submissions.at(-1)).at(-1).id,'outbound-4');
  for(const bad of [undefined,null,[],false,3,'text']) {
    const row={id:'bad',tag:'bad',protocol:'http'};if(bad!==undefined)row.http=bad;
    const original=JSON.stringify([row]);await update({outboundsText:original});await click('Copy outbound');await change('Local outbound copy source','0');await change('Copied outbound tag','new');
    assert.equal(button('Copy outbound to local Draft').props.disabled,true);assert.ok(renderer.root.findAll(e=>e.props.role==='alert').length);assert.equal(props.outboundsText,original);await click('Cancel outbound copy');
  }
  for(const bad of ['{','null','{}','[null]','[[]]','[{}]','[{"id":"x","tag":7,"protocol":"http"}]','[]','[{"id":"x","tag":"x","protocol":"vless","vless":{}}]']) {
    await update({outboundsText:bad});assert.equal(button('Copy outbound').props.disabled,true);assert.equal(props.outboundsText,bad);
  }
  await update({outboundsText:text});await click('Copy outbound');await update({outboundsText:text+' '});assert.equal(dialogs().length,0);
  await click('Copy outbound');await update({disabled:true});assert.equal(dialogs().length,0);assert.equal(button('Copy outbound').props.disabled,true);
  console.log('Outbound copy: PASS (six original and four ordinary VLESS configurations, source/id gates, exact tokens/order/presence, explicit source/tag, IDs, Cancel, arm/row shapes and lifetime)');
} finally {if(renderer)await act(async()=>renderer.unmount());await vite.close();}
