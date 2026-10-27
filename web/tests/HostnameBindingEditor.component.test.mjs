import assert from 'node:assert/strict';
import {fileURLToPath} from 'node:url';
import React from 'react';
import {act, create} from 'react-test-renderer';
import {createServer} from 'vite';

const vite = await createServer({root:fileURLToPath(new URL('..',import.meta.url)),server:{middlewareMode:true},optimizeDeps:{noDiscovery:true,include:[]},appType:'custom'});
let tree;
const originalFetch=globalThis.fetch;
try {
  const {HostnameBindingEditor}=await vite.ssrLoadModule('/src/features/certificates/HostnameBindingEditor.tsx');
  const {SubscriptionExportDialog}=await vite.ssrLoadModule('/src/features/export/SubscriptionExportDialog.tsx');
  const {AllClientsExportDialog}=await vite.ssrLoadModule('/src/features/export/AllClientsExportDialog.tsx');
  const {testStaticExportDialog}=await vite.ssrLoadModule('/src/features/export/SubscriptionExportDialog.test.tsx');
  const {ApiProvider}=await vite.ssrLoadModule('/src/api/context.tsx');
  const {restApiClient}=await vite.ssrLoadModule('/src/api/restApiClient.ts');
  const {unavailableApiClient}=await vite.ssrLoadModule('/src/api/unavailableApiClient.ts');
  const timestamp='2026-10-27T00:00:00Z';
  const host={id:'h',node_id:'n',fqdn:'bound.test'}, profiles=[{id:'chosen',name:'Chosen',node_id:'n',hostname_id:'h',certificate_path:'/chosen.pem',private_key_path:'/chosen.key'}];
  const stored={node_id:'n',draft_version:2,created_at:timestamp,updated_at:timestamp,last_applied_revision:'old',document:{schema_version:'xui-draft/v1',inbounds:[{id:'in',tag:'tag',protocol:'vless',port:443,transport:{Kind:'raw',Raw:{}},security:{Kind:'tls',TLS:{ServerName:'old.test',Certificates:[{certificateFile:'/old.pem',keyFile:'/old.key',usage:'encipherment'},{certificateFile:'/verify.pem',usage:'verify'}]}},sockopt:{},final_mask:{},xmux:{}},{id:'none',tag:'none',protocol:'vless',port:444,transport:{Kind:'raw',Raw:{}},security:{Kind:'none'}}],outbounds:[],core:{core_type:'xray',target_version:'26.7.28',api_address:'127.0.0.1:9999'},raw_patch:{present:false,value:null}}};
  let pending=false, resolveSave, resolveRead, calls=[];
  const api={...unavailableApiClient,getDraft:async()=>({ok:true,value:{draft:stored,node_clients:[]}}),bindHostnameToInbound:(...args)=>{calls.push(args);return new Promise(r=>{resolveSave=r;});}};
  let props={client:api,nodeId:'n',hostnames:[host],profiles,requestPending:false,onRequestPending:value=>{pending=value;props={...props,requestPending:value};tree.update(view());}};
  const view=()=>React.createElement(HostnameBindingEditor,props);
  const button=name=>tree.root.findAllByType('button').find(x=>x.children.join('')===name);
  const control=name=>tree.root.find(x=>['input','select'].includes(x.type)&&x.props['aria-label']===name);
  const click=async name=>act(async()=>{button(name).props.onClick();});
  const change=async(name,value)=>act(async()=>{control(name).props.onChange({target:{value}});});
  const dialog=()=>tree.root.findAll(x=>x.props.role==='dialog');
  const ready=async()=>{await click('Read saved TLS targets');await change('Binding inbound','in');await change('Binding hostname','h');await change('Binding profile','chosen');await change('Binding certificate position','0');await click('Preview hostname binding');};
  await act(async()=>{tree=create(view());});
  await ready();assert.equal(dialog().length,1);
  assert.equal(control('Binding inbound').findAllByType('option').some(x=>x.props.value==='none'),false);
  assert.equal(control('Binding certificate position').findAllByType('option').find(x=>x.props.value===1).props.disabled,true);
  await click('Cancel hostname binding');assert.equal(calls.length,0);assert.equal(dialog().length,0);
  await click('Preview hostname binding');await change('Binding certificate position','2');assert.equal(dialog().length,0);await click('Preview hostname binding');
  await click('Save hostname binding');assert.equal(pending,true);assert.equal(tree.root.findByType('fieldset').props.disabled,true);
  assert.deepEqual(calls[0],['n','in',{hostname_id:'h',profile_id:'chosen',certificate_index:2}]);
  const before=JSON.stringify(stored);
  await act(async()=>resolveSave({ok:false,error:{code:'INTERNAL_ERROR',message:'Save failed'}}));
  assert.equal(pending,false);assert.equal(dialog().length,1);assert.equal(JSON.stringify(stored),before);assert(JSON.stringify(tree.toJSON()).includes('Save failed'));
  await click('Save hostname binding');const late=resolveSave;
  props={...props,nodeId:'other'};await act(async()=>tree.update(view()));assert.equal(dialog().length,0);assert.equal(pending,true);
  await act(async()=>late({ok:true,value:stored}));assert.equal(pending,false);assert(!JSON.stringify(tree.toJSON()).includes('Hostname binding saved'));
  props={...props,nodeId:'n'};await act(async()=>tree.update(view()));await ready();
  for (const patch of [{hostnames:[{...host,fqdn:'changed.test'}]},{profiles:[{...profiles[0],certificate_path:'/new.pem'}]},{client:{...api}}]) {
    props={...props,...patch};await act(async()=>tree.update(view()));assert.equal(dialog().length,0);await ready();
  }
  props={...props,client:{...api,getDraft:()=>new Promise(r=>{resolveRead=r;})}};await act(async()=>tree.update(view()));
  await click('Read saved TLS targets');props={...props,nodeId:'other'};await act(async()=>tree.update(view()));
  await act(async()=>resolveRead({ok:true,value:{draft:stored,node_clients:[]}}));assert.equal(control('Binding inbound').findAllByType('option').length,1);
  await act(async()=>tree.unmount());

  // Exercise the original REST adapter, including escaped IDs, exact index and the returned full saved value.
  const transportCalls=[];
  globalThis.fetch=async(...args)=>{transportCalls.push(args);return new Response(JSON.stringify({ok:true,request_id:'save',data:{...stored,node_id:'n /?'}}));};
  const input={hostname_id:'h',profile_id:'chosen',certificate_index:0};
  const actual=await restApiClient.bindHostnameToInbound('n /?','in /?',input);
  assert.equal(actual.ok,true);assert.equal(actual.value.document.inbounds[0].tag,'tag');
  assert.equal(transportCalls[0][0],'/api/v1/nodes/n%20%2F%3F/inbounds/in%20%2F%3F/hostname-binding');
  assert.deepEqual(JSON.parse(transportCalls[0][1].body),input);assert.equal(transportCalls[0][1].cache,'no-store');
  globalThis.fetch=async()=>new Response(JSON.stringify({ok:false,request_id:'failure',error:{code:'INVALID_ARGUMENT',message:'Invalid selection'}}),{status:400});
  assert.equal((await restApiClient.bindHostnameToInbound('n','in',input)).error.code,'INVALID_ARGUMENT');

  // Extend original export tests with the new explicit mode; retain original source/format/Blob proofs.
  await testStaticExportDialog(assert,{create,act});
  let resolveExport, exports=[],invalidations=0,added=[];
  const exportApi={...unavailableApiClient,exportStaticSubscription:input=>{exports.push(input);return new Promise(r=>resolveExport=r);}};
  const binding={node_id:'n',client_id:'c',inbound_ids:['in'],enabled:true,created_at:timestamp,updated_at:timestamp};
  let exportProps={clientId:'c',nodeId:'n',binding,inbounds:stored.document.inbounds,identityVersion:'v1',onInvalidate:()=>invalidations++,onAddToZIP:input=>added.push(input)};
  const exportView=()=>React.createElement(ApiProvider,{client:exportApi},React.createElement(SubscriptionExportDialog,exportProps));
  await act(async()=>{tree=create(exportView());});await click('Export static links');
  for (const [field,value] of [['host','manual.test'],['sni','manual-sni.test'],['port','38443']]) await change(`Export ${field} in`,value);
  await click('Preview static links');const lateManual=resolveExport, beforeInvalidation=invalidations;
  await change('Export address mode in','hostname_binding');await act(async()=>lateManual({ok:true,value:{rows:[],artifact:{filename:'old.txt',media_type:'text/plain',content:'old'}}}));
  assert.equal(button('Download xui-links.txt').props.disabled,true);assert(invalidations>beforeInvalidation);
  assert.equal(tree.root.findAll(x=>x.props['aria-label']==='Export host in').length,0);
  await click('Preview static links');assert.deepEqual(exports.at(-1).selection[0],{node_id:'n',inbound_id:'in',endpoint_source:'hostname_binding',advertised:{host:'',port:38443},tls:{server_name:''}});
  const lateBinding=resolveExport;await change('Export source','saved_draft');await act(async()=>lateBinding({ok:true,value:{rows:[],artifact:{filename:'old.txt',media_type:'text/plain',content:'old'}}}));assert.equal(button('Download xui-links.txt').props.disabled,true);
  await change('Export address mode in','manual');assert.equal(control('Export host in').props.value,'manual.test');assert.equal(control('Export sni in').props.value,'manual-sni.test');assert.equal(control('Export port in').props.value,'38443');
  await change('Export address mode in','hostname_binding');await click('Add to ZIP');assert.equal(added[0].source,'saved_draft');assert.equal(added[0].selection[0].endpoint_source,'hostname_binding');assert.equal(added[0].selection[0].advertised.host,'');
  await act(async()=>tree.unmount());
  let resolveZIP;
  const zipApi={...exportApi,exportAllClients:()=>new Promise(r=>resolveZIP=r)};
  let zipProps={clients:added,version:1,onRemove:()=>{},onClear:()=>{}};
  const zipView=()=>React.createElement(ApiProvider,{client:zipApi},React.createElement(AllClientsExportDialog,zipProps));
  await act(async()=>{tree=create(zipView());});
  assert(JSON.stringify(tree.toJSON()).includes('Hostname binding (saved_draft) · public port 38443'));
  await click('Open Client ZIP');await click('Preview Client ZIP');
  const oldZIP=resolveZIP;zipProps={...zipProps,version:2};await act(async()=>tree.update(zipView()));
  await act(async()=>oldZIP({ok:true,value:{clients:[],artifact:{filename:'xui-all-clients.zip',media_type:'application/zip',content:'b2xk'}}}));
  assert.equal(button('Download xui-all-clients.zip').props.disabled,true);
  console.log('Hostname binding API/components: PASS (Cancel/index/failure, source/API/Node invalidation, late responses, original buffers and Blob chain)');
} finally {
  if(tree)await act(async()=>tree.unmount());globalThis.fetch=originalFetch;await vite.close();
}
