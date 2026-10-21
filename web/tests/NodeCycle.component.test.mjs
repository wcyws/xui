import assert from 'node:assert/strict';
import React from 'react';
import {act,create} from 'react-test-renderer';
import {createServer} from 'vite';
import {fileURLToPath} from 'node:url';
const vite=await createServer({root:fileURLToPath(new URL('..',import.meta.url)),server:{middlewareMode:true,hmr:false},optimizeDeps:{noDiscovery:true,include:[]},appType:'custom'});
let renderer;
try{
 globalThis.IS_REACT_ACT_ENVIRONMENT=true;
 const {testNodeCycleREST}=await vite.ssrLoadModule('/src/api/node-cycle.test.ts');await testNodeCycleREST(assert);
 const {NodeQuotaEditor}=await vite.ssrLoadModule('/src/features/traffic/NodeQuotaEditor.tsx');const {ApiProvider}=await vite.ssrLoadModule('/src/api/context.tsx');
 const saved=[];const node={id:'cycle',alias:'cycle',host:'host',sshPort:22,credentialId:'cred',createdAt:'time',updatedAt:'time'};
 const client={getNodeQuota:async()=>({ok:true,value:{node_id:'cycle',quota_bytes:10,node_usage_mode:'outbound_only',reset_policy:null}}),patchNodeQuota:async(id,patch)=>{saved.push(patch);return {ok:false,error:{phase:'network',cause:'backend_error',code:'INTERNAL_ERROR',message:'internal error',requestId:'failed-save'}};}};
 await act(async()=>{renderer=create(React.createElement(ApiProvider,{client},React.createElement(NodeQuotaEditor,{nodeId:node.id})));});
 const inputs=()=>renderer.root.findAllByType('input');const checkbox=()=>inputs().find(x=>x.props.type==='checkbox');assert.equal(checkbox().props.checked,false);
 const first=()=>inputs().find(x=>x.props['aria-label']==='首次重置 UTC');const interval=()=>inputs().find(x=>x.props['aria-label']==='固定间隔秒');
 await act(async()=>checkbox().props.onChange({target:{checked:true}}));assert.equal(first().props.value,'');assert.equal(interval().props.value,'');
 await act(async()=>{first().props.onChange({target:{value:'2026-12-01T00:00:00Z'}});interval().props.onChange({target:{value:'100'}});});
 await act(async()=>renderer.root.findByType('form').props.onSubmit({preventDefault(){}}));assert.equal(saved.length,1);assert.equal(saved[0].reset_policy.first_reset_at,'2026-12-01T00:00:00Z');assert.equal(first().props.value,'2026-12-01T00:00:00Z');assert.match(JSON.stringify(renderer.toJSON()),/策略操作失败/);
 for(const kind of ['daily','weekly','monthly']) {
  const select=renderer.root.findByProps({'aria-label':'自动周期类型'});
  await act(async()=>select.props.onChange({target:{value:kind}}));assert.equal(inputs().some(x=>x.props['aria-label']==='固定间隔秒'),false);
  await act(async()=>renderer.root.findByType('form').props.onSubmit({preventDefault(){}}));assert.deepEqual(saved.at(-1).reset_policy,{kind,first_reset_at:'2026-12-01T00:00:00Z'});
 }
 console.log('NodeCycle explicit input, failed-save retention, exact saved interval and target PASS');
}finally{if(renderer)renderer.unmount();await vite.close();}
