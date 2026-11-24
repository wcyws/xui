import assert from 'node:assert/strict';
import { fileURLToPath } from 'node:url';
import React from 'react';
import { MemoryRouter } from 'react-router-dom';
import { act, create } from 'react-test-renderer';
import { parse, stringify } from 'lossless-json';
import { createServer } from 'vite';

const timestamp = '2026-10-27T00:00:00Z';
const host = {id:'h',node_id:'n',provider_id:'provider',fqdn:'proxy.test',created_at:timestamp,updated_at:timestamp};
const profiles = ['first','chosen'].map(id=>({id,name:id,hostname_id:host.id,node_id:'n',certificate_path:`/node/${id}.pem`,private_key_path:`/node/${id}.key`,ca_directory:'https://ca.test',account_email:null,created_at:timestamp,updated_at:timestamp}));
const typed = input => ({node_id:'n',hostname_id:input.hostname_id,profile_id:input.profile_id,fqdn:host.fqdn,
  inbound:{id:input.inbound_id,tag:input.tag,protocol:'vless',port:input.port,listen:input.listen,
    default_outbound_id:input.default_outbound_id,protocol_config:{decryption:input.decryption},
    transport:{Kind:'xhttp',XHTTP:{Host:host.fqdn,Path:input.path,Mode:input.mode}},
    security:{Kind:'tls',TLS:{ALPN:input.alpn,MinVersion:input.min_version,MaxVersion:input.max_version,Certificates:[{certificateFile:'/node/chosen.pem',keyFile:'/node/chosen.key',usage:'encipherment'}]}},sockopt:{},final_mask:{},xmux:{}}});
const deferred = () => {let resolve;const promise=new Promise(r=>resolve=r);return {promise,resolve};};

export async function runPresetPageTest(vite) {
  const {XrayPage}=await vite.ssrLoadModule('/src/pages/XrayPage.tsx');
  const {ApiProvider}=await vite.ssrLoadModule('/src/api/context.tsx');
  const {restApiClient}=await vite.ssrLoadModule('/src/api/restApiClient.ts');
  const {Routes,Route}=await import('react-router-dom');
  const original=globalThis.fetch,calls=[];
  let pendingBuild=null;
  const stored={node_id:'n',draft_version:1,created_at:timestamp,updated_at:timestamp,last_applied_revision:'',document:{schema_version:'xui-draft/v1',inbounds:[{id:'old',tag:'old',protocol:'vless',port:1234,protocol_config:{decryption:'none'},transport:{Kind:'raw',Raw:{}},security:{Kind:'none'},sockopt:{},final_mask:{},xmux:{}}],outbounds:[{id:'direct',tag:'direct',protocol:'freedom',freedom:{}}],core:{core_type:'xray',target_version:'26.7.28',api_address:'127.0.0.1:10085'},raw_patch:{present:false,value:null}}};
  globalThis.fetch=async(path,options={})=>{
    calls.push([path,options]);let data;
    if(path==='/api/v1/nodes')data=[{id:'n',alias:'n',host:'ssh.test',ssh_port:22,credential_id:'c',created_at:timestamp,updated_at:timestamp}];
    else if(path.startsWith('/api/v1/hostnames?'))data=[host];
    else if(path.startsWith('/api/v1/certificate-profiles?'))data=profiles;
    else if(path==='/api/v1/nodes/n/draft'&&options.method==='PATCH'){Object.assign(stored.document,parse(options.body));stored.draft_version++;data=stored;}
    else if(path==='/api/v1/nodes/n/draft')data={draft:stored,node_clients:[]};
    else if(path==='/api/v1/nodes/n/revisions')data=[];
    else if(path==='/api/v1/relays')data=[];
    else if(path==='/api/v1/nodes/n/cfxhttp-preset'){if(pendingBuild)await pendingBuild.promise;data=typed(parse(options.body));}
    else return new Response(stringify({ok:false,request_id:'unavailable',error:{code:'UNAVAILABLE',message:'Unavailable'}}),{status:503});
    return new Response(stringify({ok:true,request_id:'page-test',data}));
  };
  let r;
  try {
    await act(async()=>{r=create(React.createElement(ApiProvider,{client:restApiClient},React.createElement(MemoryRouter,{initialEntries:['/nodes/n/xray']},React.createElement(Routes,null,React.createElement(Route,{path:'/nodes/:nodeId/xray',element:React.createElement(XrayPage)})))));});
    const button=n=>r.root.findAllByType('button').find(x=>x.children.join('')===n);
    const field=n=>r.root.find(x=>['input','select','textarea'].includes(x.type)&&x.props['aria-label']===n);
    const click=async n=>act(async()=>button(n).props.onClick());
    const change=async(n,v)=>act(async()=>field(n).props.onChange({target:{value:v}}));
    const open=async()=>{await click('准备 Cloudflare XHTTP 入站');await change('Cloudflare XHTTP 主机名','h');await change('Cloudflare XHTTP 证书配置','chosen');for(const [k,v]of Object.entries({inbound_id:'new',tag:'new',port:'443',path:'/cf',decryption:'secret'}))await change(`Cloudflare XHTTP ${k}`,v);};
    // Relevant original Submit, including no-op, invalidates this preparation.
    await open();
    await click('生成 Cloudflare XHTTP 预设');assert.ok(button('将 Cloudflare XHTTP 加入本地草稿'));
    await change('已有本地入站','0');await click('编辑入站基础设置');await click('提交到本地草稿');assert.equal(r.root.findAll(x=>x.props['aria-label']==='准备 Cloudflare XHTTP 入站'&&x.props.role==='dialog').length,0);
    await open();pendingBuild=deferred();
    let task;await act(async()=>{task=button('生成 Cloudflare XHTTP 预设').props.onClick();});
    for(const name of ['保存草稿','重新读取已保存草稿','添加入站','准备 WARP 出站'])assert.equal(button(name).props.disabled,true,name);
    assert.equal(button('取消准备 Cloudflare XHTTP 预设').props.disabled,undefined);
    await click('取消准备 Cloudflare XHTTP 预设');await act(async()=>pendingBuild.resolve());pendingBuild=null;await task;
    assert.equal(field('inbounds').props.value.includes('"id": "new"'),false);
    await open();await click('生成 Cloudflare XHTTP 预设');await click('将 Cloudflare XHTTP 加入本地草稿');
    assert.deepEqual(parse(field('inbounds').props.value).map(x=>x.id),['old','new']);assert.equal(stored.document.inbounds.length,1);
    await click('保存草稿');assert.deepEqual(stored.document.inbounds.map(x=>x.id),['old','new']);
    assert.equal(calls.filter(([,o])=>o.method==='PATCH').length,1);
    assert.deepEqual(Object.keys(parse(calls.find(([,o])=>o.method==='PATCH')[1].body)),['inbounds']);
    console.log('Cloudflare XHTTP Page: PASS (original no-op Submit, shared mutual exclusion, stale Cancel, complete-list Save)');
  } finally {if(r)await act(async()=>r.unmount());globalThis.fetch=original;}
}

async function runComponent() {
  const vite=await createServer({root:fileURLToPath(new URL('..',import.meta.url)),server:{middlewareMode:true},optimizeDeps:{noDiscovery:true,include:[]},appType:'custom'});
  let renderer;
  try {
    const {CFXHTTPPresetEditor}=await vite.ssrLoadModule('/src/features/xray/CFXHTTPPresetEditor.tsx');
    const calls=[],submissions=[],busy=[];let buildWait=null,keyWait=null;
    const client={listCertificateHostnames:async()=>({ok:true,value:[host,{...host,id:'wrong',node_id:'other'}]}),listCertificateProfiles:async()=>({ok:true,value:profiles}),generateRealityKeyPair:async signal=>{calls.push(['keypair',signal]);return keyWait?keyWait.promise:{ok:true,value:{private_key:'private',public_key:'public'}};},buildCFXHTTPPreset:async(node,input,signal)=>{calls.push(['build',node,input,signal]);return buildWait?buildWait.promise:{ok:true,value:typed(input)};}};
    let props={client,nodeId:'n',inboundsText:'[{"id":"old","tag":"old","protocol":"vless","transport":{},"big":9007199254740993123,"decimal":1.20e+30,"optional":null}]',outboundsText:'[{"id":"direct","tag":"direct","protocol":"freedom"}]',disabled:false,onPending:v=>busy.push(v),onSubmit:v=>submissions.push(v)};
    const render=()=>React.createElement(MemoryRouter,null,React.createElement(CFXHTTPPresetEditor,props));
    await act(async()=>{renderer=create(render());});
    const button=n=>renderer.root.findAllByType('button').find(x=>x.children.join('')===n);
    const control=n=>renderer.root.find(x=>['input','select','textarea'].includes(x.type)&&x.props['aria-label']===n);
    const change=async(n,v)=>act(async()=>control(n).props.onChange({target:{value:v}}));
    const click=async n=>act(async()=>button(n).props.onClick());
    const update=async patch=>{props={...props,...patch};await act(async()=>renderer.update(render()));};
    const fill=async()=>{await click('准备 Cloudflare XHTTP 入站');assert.equal(control('Cloudflare XHTTP 主机名').props.value,'');assert.equal(control('Cloudflare XHTTP 证书配置').props.value,'');assert.equal(control('Cloudflare XHTTP 主机名').findAllByType('option').length,2);await change('Cloudflare XHTTP 主机名','h');await change('Cloudflare XHTTP 证书配置','chosen');for(const[k,v]of Object.entries({inbound_id:'new',tag:'new',port:'443',path:'/cf',decryption:'manual secret'}))await change(`Cloudflare XHTTP ${k}`,v);};
    await fill();await click('生成 Cloudflare XHTTP 预设');assert.equal(control('Cloudflare XHTTP decryption').props.type,'password');assert.ok(!JSON.stringify(renderer.toJSON()).includes('public_key'));
    const request=calls.at(-1);assert.equal(request[2].profile_id,'chosen');assert.equal(request[2].port,443);
    await click('取消准备 Cloudflare XHTTP 预设');assert.equal(submissions.length,0);
    await fill();await click('生成 Cloudflare XHTTP 预设');await change('Cloudflare XHTTP 主机名','h');assert.equal(control('Cloudflare XHTTP 证书配置').props.value,'');assert.equal(button('将 Cloudflare XHTTP 加入本地草稿'),undefined);
    await change('Cloudflare XHTTP 证书配置','chosen');await click('为 Cloudflare XHTTP 生成 X25519 VLESS Encryption 密钥');assert.equal(control('Cloudflare XHTTP decryption').props.value,'mlkem768x25519plus.native.600s.private');
    await click('生成 Cloudflare XHTTP 预设');await click('将 Cloudflare XHTTP 加入本地草稿');assert.deepEqual(parse(submissions.at(-1)).slice(0,-1),parse(props.inboundsText));for(const token of ['9007199254740993123','1.20e+30'])assert.ok(submissions.at(-1).includes(token));
    await fill();keyWait=deferred();let task;await act(async()=>{task=button('为 Cloudflare XHTTP 生成 X25519 VLESS Encryption 密钥').props.onClick();});const old=calls.at(-1)[1];await change('Cloudflare XHTTP path','/new');await act(async()=>keyWait.resolve({ok:true,value:{private_key:'late',public_key:'late'}}));await task;keyWait=null;assert.equal(old.aborted,true);assert.equal(control('Cloudflare XHTTP decryption').props.value,'manual secret');
    buildWait=deferred();await act(async()=>{task=button('生成 Cloudflare XHTTP 预设').props.onClick();});const oldBuild=calls.at(-1);await update({disabled:true});await update({disabled:false});await fill();await act(async()=>buildWait.resolve({ok:true,value:typed(oldBuild[2])}));await task;buildWait=null;assert.equal(button('将 Cloudflare XHTTP 加入本地草稿'),undefined);
    for(const patch of [{inboundsText:props.inboundsText+' '},{outboundsText:props.outboundsText+' '},{nodeId:'other'},{client:{...client}}]){await update(patch);assert.equal(renderer.root.findAll(x=>x.props.role==='dialog').length,0);await click('准备 Cloudflare XHTTP 入站');}
    assert.equal(busy.at(-1),false);
    console.log('Cloudflare XHTTP component: PASS (explicit source, pending lifetime, original keypair, complete lossless Add)');
  } finally {if(renderer)await act(async()=>renderer.unmount());await vite.close();}
}
if(process.argv[1]===fileURLToPath(import.meta.url))await runComponent();
