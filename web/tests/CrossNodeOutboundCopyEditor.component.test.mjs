import assert from 'node:assert/strict';
import {fileURLToPath} from 'node:url';
import React from 'react';
import {act,create} from 'react-test-renderer';
import {MemoryRouter} from 'react-router-dom';
import {createServer} from 'vite';
const vite=await createServer({root:fileURLToPath(new URL('..',import.meta.url)),server:{middlewareMode:true},optimizeDeps:{noDiscovery:true,include:[]},appType:'custom'});
let renderer;
try {
 const {CrossNodeOutboundCopyEditor}=await vite.ssrLoadModule('/src/features/xray/CrossNodeOutboundCopyEditor.tsx');
 const source={draft:{node_id:'source',document:{outbounds:[{id:'hy',tag:'saved',protocol:'hysteria2',dependency_outbound_id:'same-id',send_through:'192.0.2.9',sockopt:{dialerProxy:'old-dialer',interface:'eth-copy'},hysteria2:{address:'hy.example.test',port:443,transport:{Hysteria:{Auth:'secret-auth'}},security:{TLS:{ServerName:'hy.example.test',Certificates:[{certificateFile:'/fixture/a.pem',keyFile:'/fixture/key.pem'}]}}},vless:{service_uuid:'hidden-inactive'}},{id:'http',tag:'http',protocol:'http',sockopt:{},http:{address:'https://user:secret-url@upstream.example.test',password:'secret-password'}},{id:'vless',tag:'vless',protocol:'vless'}]}},node_clients:[]};
 const target={draft:{node_id:'target',document:{outbounds:[{id:'same-id',tag:'target-dep',protocol:'freedom'},{id:'dial-id',tag:'target-dial',protocol:'socks'}]}},node_clients:[]};
 const calls=[];let resolveCopy;
 const client={listNodes:async()=>({ok:true,value:[{id:'source',alias:'Source'},{id:'target',alias:'Target'}]}),getDraft:async()=>({ok:true,value:target}),copyOutbound:(...args)=>{calls.push(args);return new Promise(r=>resolveCopy=r)}};
 let props={client,view:source,disabled:false};const render=()=>React.createElement(MemoryRouter,{},React.createElement(CrossNodeOutboundCopyEditor,props));
 await act(async()=>{renderer=create(render())});
 const find=label=>renderer.root.find(n=>n.props['aria-label']===label);
 const button=text=>renderer.root.findAllByType('button').find(n=>n.children.join('')===text);
 const click=async text=>{await act(async()=>button(text).props.onClick())};
 const change=async(label,value)=>{await act(async()=>find(label).props.onChange({target:{value}}))};
 await click('Copy saved outbound to another node');
 assert.equal(find('Saved outbound copy source').findAllByType('option').some(o=>o.props.value==='vless'),false);
 await change('Saved outbound copy source','hy');await change('Cross-node outbound copy target','target');await change('Cross-node outbound copied tag',' copied ');
 assert.equal(button('Copy and save outbound to target').props.disabled,true);
 assert.equal(find('Target dependency outbound').props.value,'');assert.equal(find('Target dialer proxy outbound').props.value,'');
 await change('Target dependency outbound','same-id');await change('Target dialer proxy outbound','dial-id');
 const summary=JSON.stringify(renderer.toJSON());
 for(const value of ['192.0.2.9','eth-copy','hy.example.test','/fixture/a.pem','/fixture/key.pem','implicit default outbound','upstream authentication']) assert.ok(summary.includes(value),value);
 for(const secret of ['secret-auth','hidden-inactive'])assert.equal(summary.includes(secret),false);
 await click('Copy and save outbound to target');
 assert.deepEqual(calls.at(-1),['source','hy',{target_node_id:'target',tag:' copied ',dependency_outbound_id:'same-id',dialer_proxy_outbound_id:'dial-id'}]);
 await act(async()=>resolveCopy({ok:false,error:{phase:'fetch',cause:'backend',code:'CONFLICT',requestId:'copy-request',message:'Conflict'}}));
 assert.equal(find('Cross-node outbound copied tag').props.value,' copied ');assert.equal(find('Target dependency outbound').props.value,'same-id');assert.equal(find('Target dialer proxy outbound').props.value,'dial-id');assert.ok(JSON.stringify(renderer.toJSON()).includes('copy-request'));
 await change('Saved outbound copy source','http');assert.ok(JSON.stringify(renderer.toJSON()).includes('Source has no reference; kept empty'));
 assert.equal(JSON.stringify(renderer.toJSON()).includes('secret-url'),false);assert.equal(JSON.stringify(renderer.toJSON()).includes('secret-password'),false);
 await change('Saved outbound copy source','hy');assert.equal(find('Target dependency outbound').props.value,'');assert.equal(find('Target dialer proxy outbound').props.value,'');
 await change('Target dependency outbound','same-id');await change('Target dialer proxy outbound','dial-id');
 await click('Copy and save outbound to target');await click('Cancel cross-node outbound copy');
 await act(async()=>resolveCopy({ok:true,value:{draft:{node_id:'target'},outbound_id:'outbound-3'}}));
 assert.equal(renderer.root.findAll(n=>n.props.role==='dialog').length,0);
 // Old target reads and copy replies cannot survive target, API, view or parent pending changes.
 let resolveOldTarget;props={...props,client:{...client,getDraft:id=>id==='old'?new Promise(r=>resolveOldTarget=r):Promise.resolve({ok:true,value:target})}};
 await act(async()=>renderer.update(render()));await click('Copy saved outbound to another node');
 await change('Cross-node outbound copy target','old');await change('Cross-node outbound copy target','target');
 await act(async()=>resolveOldTarget({ok:true,value:{draft:{document:{outbounds:[{id:'stale',tag:'stale'}]}}}}));
 assert.equal(JSON.stringify(renderer.toJSON()).includes('stale'),false);
 await change('Saved outbound copy source','http');await change('Cross-node outbound copied tag','copy-http');await click('Copy and save outbound to target');
 await act(async()=>resolveCopy({ok:true,value:{draft:{node_id:'target'},outbound_id:'outbound-3'}}));
 assert.ok(renderer.root.findAllByType('a').some(n=>n.props.href==='/nodes/target/xray'));assert.ok(JSON.stringify(renderer.toJSON()).includes('outbound-3'));
 for(const update of [{disabled:true},{disabled:false,view:{...source}},{client:{...client}}]){
  props={...props,...update};await act(async()=>renderer.update(render()));assert.equal(renderer.root.findAll(n=>n.props.role==='dialog').length,0);
  if(!props.disabled)await click('Copy saved outbound to another node');
 }
 console.log('outbound copy explicit mappings, hidden secrets, failure retention and lifetime passed');
}finally{if(renderer)await act(async()=>renderer.unmount());await vite.close();}
