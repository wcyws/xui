import assert from 'node:assert/strict';
import React from 'react';
import { act, create } from 'react-test-renderer';
import { createServer } from 'vite';
import { fileURLToPath } from 'node:url';
const vite=await createServer({root:fileURLToPath(new URL('..',import.meta.url)),server:{middlewareMode:true,hmr:false},optimizeDeps:{noDiscovery:true,include:[]},appType:'custom'});
let renderer;
try{
 globalThis.IS_REACT_ACT_ENVIRONMENT=true;
 const {NodeDetails}=await vite.ssrLoadModule('/src/features/nodes/NodeDetails.tsx');const {ApiProvider}=await vite.ssrLoadModule('/src/api/context.tsx');const {testNodeDetailREST}=await vite.ssrLoadModule('/src/api/node-detail.test.ts');await testNodeDetailREST(assert);
 const pending=[];const a={getNodeDetail:id=>new Promise(resolve=>pending.push({id,resolve,source:'a'}))};const b={getNodeDetail:id=>new Promise(resolve=>pending.push({id,resolve,source:'b'}))};let closed=0;
 const node=id=>({id,alias:id,host:'host',sshPort:22,credentialId:'cred',createdAt:'time',updatedAt:'time'});const view=id=>({ok:true,value:{node:node(id),observation:null,read_at:'read-'+id}});
 const show=async(client,id,selectable=true)=>{await act(async()=>{const tree=React.createElement(ApiProvider,{client},React.createElement(NodeDetails,{node:node(id),selectable,onClose:()=>{closed++;}}));if(renderer)renderer.update(tree);else renderer=create(tree);});};const text=()=>JSON.stringify(renderer.toJSON());
 await show(a,'A');await show(a,'B');await act(async()=>pending[0].resolve(view('old-A')));assert.doesNotMatch(text(),/read-old-A/);
 await show(a,'A');await act(async()=>pending[1].resolve(view('old-B')));assert.doesNotMatch(text(),/read-old-B/);
 await show(b,'A');await show(a,'A');await act(async()=>{pending[2].resolve(view('old-source-a'));pending[3].resolve(view('old-source-b'));});assert.doesNotMatch(text(),/read-old-source/);
 const button=name=>renderer.root.findAllByType('button').find(n=>n.children.includes(name));
 await act(async()=>button('重读已保存观察').props.onClick());await act(async()=>pending[4].resolve(view('old-reload')));assert.doesNotMatch(text(),/read-old-reload/);
 await act(async()=>pending[5].resolve({ok:false,error:{phase:'network',cause:'backend_error',code:'INTERNAL_ERROR',message:'internal error',requestId:'safe-request'}}));assert.match(text(),/safe-request/);
 await act(async()=>button('重读已保存观察').props.onClick());await act(async()=>pending[6].resolve(view('recovered')));assert.match(text(),/read-recovered/);assert.match(text(),/未采集/);
 await act(async()=>button('重读已保存观察').props.onClick());await act(async()=>button('关闭详情').props.onClick());assert.equal(closed,1);await act(async()=>pending[7].resolve(view('closed')));assert.doesNotMatch(text(),/read-closed/);
 await show(a,'C');await act(async()=>renderer.unmount());await act(async()=>pending[8].resolve(view('unmounted')));
 console.log('NodeDetails REST precision and target/source ABA/reread/close/unmount isolation PASS');
}finally{if(renderer)renderer.unmount();await vite.close();}
