import assert from 'node:assert/strict';
import { fileURLToPath } from 'node:url';
import React from 'react';
import { act, create } from 'react-test-renderer';
import { parse, stringify } from 'lossless-json';
import { createServer } from 'vite';
const vite = await createServer({root:fileURLToPath(new URL('..',import.meta.url)),server:{middlewareMode:true},optimizeDeps:{noDiscovery:true,include:[]},appType:'custom'});
let renderer;
try {
  const {OutboundDeleteEditor}=await vite.ssrLoadModule('/src/features/xray/OutboundDeleteEditor.tsx');
  const protocols=['freedom','blackhole','socks','http','hysteria2','wireguard'];
  const {readVLESSUpstreamObjects}=await vite.ssrLoadModule('/src/features/xray/outboundVLESSUpstreamFields.ts');
  const {isDeleteProtocol}=await vite.ssrLoadModule('/src/features/xray/outboundDeleteFields.ts');
  const ordinary=(kind,security='none')=>({id:`ordinary-${kind}`,tag:`ordinary-tag-${kind}`,protocol:'vless',vless:{
    id:'hidden-upstream',transport:{Kind:kind,[{raw:'Raw',xhttp:'XHTTP',ws:'WS',grpc:'GRPC'}[kind]]:{}},
    security:{Kind:security,...(security==='none'?{}:{[security==='tls'?'TLS':'Reality']:{}})}}});
  // Exactly the mature reader boundary, including repairable credentials and combinations.
  for(const kind of ['raw','xhttp','ws','grpc']) for(const security of ['none','tls','reality']) {
    for(const service of [undefined,null,'']) for(const id of [undefined,null,'','hidden-upstream']) {
      const row=ordinary(kind,security);row.vless.service_uuid=service;row.vless.id=id;
      readVLESSUpstreamObjects(row);assert.equal(isDeleteProtocol(row),true);
    }
  }
  const excluded=[...['private',false,7,{},[]].map(service_uuid=>({...ordinary('raw'),vless:{...ordinary('raw').vless,service_uuid}})),
    ...[undefined,null,false,7,[],{}].map(vless=>({...ordinary('raw'),vless})),
    ...[null,[],{Kind:'raw',Raw:null},{Kind:'ws',Raw:{}},{Kind:'unknown',Unknown:{}}].map(transport=>({...ordinary('raw'),vless:{...ordinary('raw').vless,transport}})),
    ...[null,[],{Kind:'tls',TLS:null},{Kind:'reality',TLS:{}},{Kind:'unknown'}].map(security=>({...ordinary('raw'),vless:{...ordinary('raw').vless,security}}))];
  for(const row of excluded){assert.throws(()=>readVLESSUpstreamObjects(row));assert.equal(isDeleteProtocol(row),false);}
  const rows=parse(`[${protocols.map((protocol,i)=>`{"id":"id-${i}","tag":"tag-${i}","protocol":"${protocol}","${protocol}":{"secret":"hidden","large":18446744073709551615,"decimal":1.20e+30,"nil":null},"dependency_outbound_id":null,"sockopt":null,"unknown":9007199254740993123,"inactive":false}`).join(',')},{"id":"internal","tag":"internal","protocol":"vless","vless":{"service_uuid":"private"}},{"id":"ordinary-vless","tag":"ordinary-vless","protocol":"vless","vless":{"id":"authored","transport":{"Kind":"ws","WS":{}},"security":{"Kind":"tls","TLS":{}}}},{"id":"opaque","tag":"opaque","protocol":"unknown"}]`);
  rows.splice(7,1,...['raw','xhttp','ws','grpc'].map((kind,i)=>ordinary(kind,['none','tls','tls','reality'][i])));
  const candidates=rows.map((row,i)=>isDeleteProtocol(row)?i:null).filter(i=>i!==null);
  const text=stringify(rows,null,2),submissions=[];
  let props={nodeId:'node / actual',inboundsText:'[{}]',outboundsText:text,disabled:false,onSubmit:value=>submissions.push(value)};
  await act(async()=>{renderer=create(React.createElement(OutboundDeleteEditor,props));});
  const control=()=>renderer.root.find(e=>e.type==='select'&&e.props['aria-label']==='Local outbound delete target');
  const button=label=>renderer.root.findAllByType('button').find(e=>e.children.join('')===label);
  const click=async label=>act(async()=>button(label).props.onClick());
  const select=async i=>act(async()=>control().props.onChange({target:{value:String(i)}}));
  const update=async patch=>{props={...props,...patch};await act(async()=>renderer.update(React.createElement(OutboundDeleteEditor,props)));};
  const alerts=()=>JSON.stringify(renderer.toJSON());
  const dialogs=()=>renderer.root.findAll(e=>e.props.role==='dialog');
  for(const i of candidates) {
    await click('Delete outbound');assert.equal(control().props.value,'');assert.equal(control().findAllByType('option').length,11);
    assert.equal(button('Review outbound deletion').props.disabled,true);await select(i);
    const n=submissions.length;await click('Review outbound deletion');
    const markup=JSON.stringify(renderer.toJSON());assert.ok(markup.includes(props.nodeId));assert.ok(markup.includes(rows[i].id));assert.ok(markup.includes(rows[i].tag));
    assert.ok(!markup.includes('hidden')&&!markup.includes('private')&&!markup.includes('service_uuid'));
    await click('Cancel outbound deletion');assert.equal(submissions.length,n);assert.equal(props.outboundsText,text);
    await click('Delete outbound');await select(i);assert.equal(submissions.length,n);await click('Review outbound deletion');await click('Confirm deletion to local Draft');
    assert.equal(submissions.length,n+1);assert.deepEqual(parse(submissions.at(-1)),rows.filter((_,j)=>j!==i));
    for(const token of ['18446744073709551615','1.20e+30','9007199254740993123'])assert.ok(submissions.at(-1).includes(token));assert.equal(dialogs().length,0);
  }
  const target={...ordinary('raw'),id:' id ',tag:' tag ',dependency_outbound_id:17,sockopt:42};
  const survivor={id:'keep',tag:'keep',protocol:'vless',opaque:{default_outbound_id:target.id},vless:{sockopt:{dialerProxy:target.tag}}};
  const blocked=async(ins,outs,paths,index=0)=>{
    await update({inboundsText:stringify(ins),outboundsText:stringify(outs)});await click('Delete outbound');await select(index);
    assert.equal(button('Review outbound deletion').props.disabled,true);for(const path of paths)assert.ok(alerts().includes(path),path);
    await click('Cancel outbound deletion');
  };
  await blocked([{default_outbound_id:target.id,sockopt:{dialerProxy:target.tag}}],[target,{...survivor,dependency_outbound_id:target.id,sockopt:{dialerProxy:target.tag}}],['inbounds[0].default_outbound_id','inbounds[0].sockopt.dialerProxy','outbounds[1].dependency_outbound_id','outbounds[1].sockopt.dialerProxy']);
  const download = value => ({...survivor,vless:{download_settings:{sockopt:{dialerProxy:value}}}});
  const downloadPath = 'outbounds[1].vless.download_settings.sockopt.dialerProxy';
  await blocked([{default_outbound_id:target.id,sockopt:{dialerProxy:target.tag}}],
    [target,{...download(target.tag),dependency_outbound_id:target.id,sockopt:{dialerProxy:target.tag,penetrate:true}}],
    ['inbounds[0].default_outbound_id','inbounds[0].sockopt.dialerProxy','outbounds[1].dependency_outbound_id','outbounds[1].sockopt.dialerProxy',downloadPath]);
  // Saved typed carriers count regardless of protocol, active transport or penetrate.
  for(const protocol of ['vless','freedom','unknown']) {
    await blocked([], [target,{...download(target.tag),protocol,sockopt:{penetrate:true},
      vless:{transport:{Kind:'raw'},download_settings:{sockopt:{dialerProxy:target.tag}}}}], [downloadPath]);
  }
  await blocked([], [survivor,target,download(target.tag)], ['outbounds[2].vless.download_settings.sockopt.dialerProxy'],1);
  for(const value of [false,7,[],{}]) await blocked([], [target,download(value)], [downloadPath]);
  for(const [part,path] of [['vless','outbounds[1].vless'],['download_settings','outbounds[1].vless.download_settings'],['sockopt','outbounds[1].vless.download_settings.sockopt']]) {
    for(const value of [false,7,[],'text']) {
      const row=download(target.tag);
      if(part==='vless') row.vless=value;
      else if(part==='download_settings') row.vless.download_settings=value;
      else row.vless.download_settings.sockopt=value;
      await blocked([], [target,row], [path]);
    }
  }
  const allowed=async row=>{
    const own={...target,vless:{...target.vless,download_settings:{sockopt:{dialerProxy:target.tag}}}};
    const n=submissions.length;await update({inboundsText:'[]',outboundsText:stringify([own,row])});
    await click('Delete outbound');await select(0);assert.equal(button('Review outbound deletion').props.disabled,false);
    await click('Review outbound deletion');await click('Confirm deletion to local Draft');
    assert.equal(submissions.length,n+1);assert.deepEqual(parse(submissions.at(-1)),parse(stringify([row])));
  };
  for(const value of [undefined,null,'',target.id,'tag']) await allowed(download(value));
  for(const value of [undefined,null]) {
    await allowed({...survivor,vless:value});
    await allowed({...survivor,vless:{download_settings:value}});
    await allowed({...survivor,vless:{download_settings:{sockopt:value}}});
  }
  await allowed({...survivor,vless:{download_settings:{opaque:{sockopt:{dialerProxy:target.tag}},
    download_settings:{sockopt:{dialerProxy:target.tag}}}},opaque:{vless:{download_settings:{sockopt:{dialerProxy:target.tag}}}}});
  for(const value of [undefined,null,'']) {
    await update({inboundsText:stringify([{default_outbound_id:value,sockopt:{dialerProxy:value},port:'unvalidated',protocol:17}]),outboundsText:stringify([target,{...survivor,dependency_outbound_id:value,sockopt:{dialerProxy:value}}])});
    await click('Delete outbound');await select(0);assert.equal(button('Review outbound deletion').props.disabled,false);await click('Review outbound deletion');await click('Confirm deletion to local Draft');
  }
  // ID and tag have separate exact namespaces; whitespace is never normalized.
  await update({inboundsText:stringify([{default_outbound_id:target.tag,sockopt:{dialerProxy:target.id}}]),outboundsText:stringify([target,{...survivor,dependency_outbound_id:'id',sockopt:{dialerProxy:'tag'}}])});
  await click('Delete outbound');await select(0);assert.equal(button('Review outbound deletion').props.disabled,false);await click('Review outbound deletion');await click('Confirm deletion to local Draft');
  for(const value of [false,7,[],{}]) {
    await blocked([{default_outbound_id:value}],[target,survivor],['inbounds[0].default_outbound_id']);
    await blocked([{}],[target,{...survivor,dependency_outbound_id:value}],['outbounds[1].dependency_outbound_id']);
    await blocked([{sockopt:{dialerProxy:value}}],[target,survivor],['inbounds[0].sockopt.dialerProxy']);
    await blocked([{}],[target,{...survivor,sockopt:{dialerProxy:value}}],['outbounds[1].sockopt.dialerProxy']);
  }
  for(const value of [false,7,[], 'text']) {
    await blocked([{sockopt:value}],[target,survivor],['inbounds[0].sockopt']);
    await blocked([{}],[target,{...survivor,sockopt:value}],['outbounds[1].sockopt']);
  }
  for(const field of ['id','tag']) {
    await blocked([{}],[{...target,[field]:''},survivor],[`outbounds[0].${field}`]);
    await blocked([{}],[target,{...survivor,[field]:target[field]}],[`outbounds[0].${field}`,`outbounds[1].${field}`]);
  }
  await update({inboundsText:'[{}]',outboundsText:stringify([target,survivor,survivor])});await click('Delete outbound');await select(0);assert.equal(button('Review outbound deletion').props.disabled,false);await click('Cancel outbound deletion');
  for(const inboundsText of ['{','null','{}','[null]','[[]]','[1]']) {await update({inboundsText});assert.equal(button('Delete outbound').props.disabled,true);}
  for(const outboundsText of ['{','null','{}','[null]','[[]]','[{}]','[{"id":"x","tag":7,"protocol":"http"}]','[]',stringify([survivor])]) {await update({inboundsText:'[]',outboundsText});assert.equal(button('Delete outbound').props.disabled,true);}
  for(const patch of [{nodeId:'new'},{inboundsText:'[] '},{outboundsText:text+' '},{disabled:true}]) {
    await update({nodeId:'node',inboundsText:'[]',outboundsText:text,disabled:false});await click('Delete outbound');await select(0);await click('Review outbound deletion');await update(patch);assert.equal(dialogs().length,0);
  }
  console.log('Outbound deletion: PASS (original six and mature ordinary four candidates, explicit single object/final confirmation/Cancel, complete lossless survivors, all exact reference locations, minimal shapes and lifetime)');
} finally {if(renderer)await act(async()=>renderer.unmount());await vite.close();}
