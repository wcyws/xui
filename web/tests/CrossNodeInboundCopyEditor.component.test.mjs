import assert from 'node:assert/strict';
import { fileURLToPath } from 'node:url';
import React from 'react';
import { act, create } from 'react-test-renderer';
import { MemoryRouter } from 'react-router-dom';
import { createServer } from 'vite';
const vite=await createServer({root:fileURLToPath(new URL('..',import.meta.url)),server:{middlewareMode:true},optimizeDeps:{noDiscovery:true,include:[]},appType:'custom'});
let renderer;
try {
 const {CrossNodeInboundCopyEditor}=await vite.ssrLoadModule('/src/features/xray/CrossNodeInboundCopyEditor.tsx');
 const source={draft:{node_id:'source',document:{inbounds:[{id:'vless',tag:'saved',port:443,protocol:'vless',listen:'127.0.0.9',sockopt:{interface:'eth-copy',dialerProxy:'egress-copy'},security:{TLS:{Certificates:[{certificateFile:'/certs/copy.pem',keyFile:'/certs/copy-key.pem'}],ECHServerKeys:'secret-ech'},Reality:{Target:'cover.example.test:443',PrivateKey:'must-not-display'}},transport:{WS:{Headers:{Authorization:'secret-header'}},Hysteria:{Auth:'secret-auth',Masquerade:{Type:'file',Dir:'/srv/copy-cover',URL:'https://user:secret-url@example.test',Content:'secret-content',Headers:{Authorization:'secret-masquerade-header'}}}}}] }},node_clients:[{ClientID:'existing',Binding:{Enabled:false,InboundIDs:['vless']}},{ClientID:'new',Binding:{Enabled:true,InboundIDs:['vless']}}]};
 source.draft.document.inbounds.push({...source.draft.document.inbounds[0],id:'vless-url',security:{Reality:{Target:'https://user:secret-reality-url@cover.example.test/path'}}});
 const target={draft:{document:{outbounds:[{id:'out',tag:'target-out'}]}},node_clients:[{ClientID:'existing',Binding:{Enabled:true,InboundIDs:['old']}}]};
 const calls=[];let resolveCopy;
 const client={listNodes:async()=>({ok:true,value:[{id:'source',alias:'Source'},{id:'target',alias:'Target'}]}),getDraft:async()=>({ok:true,value:target}),copyInbound:(...args)=>{calls.push(args);return new Promise(r=>resolveCopy=r)}};
 let props={client,view:source,disabled:false};
 const render=()=>React.createElement(MemoryRouter,{},React.createElement(CrossNodeInboundCopyEditor,props));
 await act(async()=>{renderer=create(render())});
 const find=(label)=>renderer.root.find(n=>n.props['aria-label']===label);
 const button=(text)=>renderer.root.findAllByType('button').find(n=>n.children.join('')===text);
 const click=async(text)=>{await act(async()=>button(text).props.onClick())};
 const change=async(label,value)=>{await act(async()=>find(label).props.onChange({target:{value}}))};
 await click('Copy saved inbound to another node');
 await change('Saved inbound copy source','vless');await change('Cross-node copy target','target');
 await change('Cross-node copied tag','copied');await change('Cross-node copied port','15443');
 assert.equal(button('Copy and save to target').props.disabled,true);
 await change('Target default outbound','id:out');await change('New binding new','false');
 assert.equal(button('Copy and save to target').props.disabled,false);
 const summary = JSON.stringify(renderer.toJSON());
 for (const value of ['127.0.0.9','eth-copy','egress-copy','/certs/copy.pem','/certs/copy-key.pem','cover.example.test:443','/srv/copy-cover']) assert.ok(summary.includes(value),value);
 assert.ok(summary.includes('Confirm these saved values in the target environment'));
 for (const secret of ['must-not-display','secret-ech','secret-header','secret-auth','secret-url','secret-content','secret-masquerade-header']) assert.equal(summary.includes(secret),false,secret);
 assert.ok(summary.includes('Configured; inspect in the original editor'));
 await change('Saved inbound copy source','vless-url');
 assert.equal(JSON.stringify(renderer.toJSON()).includes('secret-reality-url'),false);
 assert.ok(JSON.stringify(renderer.toJSON()).includes('REALITY target URL'));
 await change('Saved inbound copy source','vless');await change('New binding new','false');

 await click('Copy and save to target');
 assert.deepEqual(calls,[['source','vless',{target_node_id:'target',tag:'copied',port:15443,default_outbound_id:'out',binding_defaults:{new:false}}]]);
 await act(async()=>resolveCopy({ok:false,error:{phase:'fetch',cause:'backend',message:'Conflict',code:'CONFLICT',requestId:'request-copy'}}));
 assert.equal(find('Cross-node copied tag').props.value,'copied');assert.equal(find('New binding new').props.value,'false');assert.ok(JSON.stringify(renderer.toJSON()).includes('request-copy'));
 await click('Copy and save to target');await click('Cancel cross-node copy');
 await act(async()=>resolveCopy({ok:true,value:{draft:{node_id:'target'},inbound_id:'inbound-3',bindings:[]}}));
 assert.equal(renderer.root.findAll(n=>n.props.role==='dialog').length,0);
 // A target read completing after a newer selection cannot replace that selection.
 let resolveOldTarget;
 props={...props,client:{...client,getDraft:id=>id==='old'?new Promise(r=>resolveOldTarget=r):Promise.resolve({ok:true,value:target})}};
 await act(async()=>renderer.update(render()));await click('Copy saved inbound to another node');
 await change('Cross-node copy target','old');await change('Cross-node copy target','target');
 await act(async()=>resolveOldTarget({ok:true,value:{...target,draft:{document:{outbounds:[{id:'stale',tag:'stale'}]}}}}));
 assert.equal(find('Cross-node copy target').props.value,'target');assert.equal(JSON.stringify(renderer.toJSON()).includes('id:stale'),false);
 await change('Saved inbound copy source','vless');await change('Cross-node copied tag','saved-copy');await change('Cross-node copied port','15444');
 await change('Target default outbound','id:');await change('New binding new','true');
 await click('Copy and save to target');
 assert.deepEqual(calls.at(-1)[2],{target_node_id:'target',tag:'saved-copy',port:15444,default_outbound_id:'',binding_defaults:{new:true}});
 await act(async()=>resolveCopy({ok:true,value:{draft:{node_id:'target'},inbound_id:'inbound-3',bindings:[]}}));
 assert.ok(renderer.root.findAllByType('a').some(n=>n.props.href==='/nodes/target/xray'));
 assert.ok(JSON.stringify(renderer.toJSON()).includes('This operation did not Push'));
 // Parent pending, a saved-view refresh and API replacement invalidate the old form.
 for(const update of [{disabled:true},{disabled:false,view:{...source}},{client:{...client}}]){
  props={...props,...update};await act(async()=>renderer.update(render()));
  assert.equal(renderer.root.findAll(n=>n.props.role==='dialog').length,0);
  if(!props.disabled)await click('Copy saved inbound to another node');
 }
 console.log('cross-node copy selections, errors, cancellation, target races and parent lifetime: PASS');
} finally {if(renderer)await act(async()=>renderer.unmount());await vite.close();}
