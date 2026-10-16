import assert from 'node:assert/strict';
import React from 'react';
import {act,create} from 'react-test-renderer';
import {createServer} from 'vite';
import {fileURLToPath} from 'node:url';
const vite=await createServer({root:fileURLToPath(new URL('..',import.meta.url)),server:{middlewareMode:true,hmr:false},optimizeDeps:{noDiscovery:true,include:[]},appType:'custom'});
let renderer;
try{
 globalThis.IS_REACT_ACT_ENVIRONMENT=true;
 const {NodeScopeHistory}=await vite.ssrLoadModule('/src/features/statistics/NodeScopeHistory.tsx');
 const {ApiProvider}=await vite.ssrLoadModule('/src/api/context.tsx');
 const {testScopeHistoryREST}=await vite.ssrLoadModule('/src/api/node-scope-history.test.ts'); await testScopeHistoryREST(assert);
 const requests=[], client=name=>({getNodeScopeHistory:(id,q)=>new Promise(resolve=>requests.push({name,id,q,resolve}))}); const a=client('a'),b=client('b');
 const show=async(api=a,nodeId='A')=>act(async()=>{const tree=React.createElement(ApiProvider,{client:api},React.createElement(NodeScopeHistory,{nodeId}));if(renderer)renderer.update(tree);else renderer=create(tree);});
 const text=()=>JSON.stringify(renderer.toJSON());
 const change=async(label,value)=>act(async()=>renderer.root.findAll(n=>n.props['aria-label']===label)[0].props.onChange({target:{value}}));
 const click=async name=>act(async()=>renderer.root.findAllByType('button').find(n=>n.children.includes(name)).props.onClick());
 const query=async()=>act(async()=>renderer.root.findByType('form').props.onSubmit({preventDefault(){}}));
 const at='2026-10-16T00:00:00Z',to='2026-10-16T00:00:10Z';
 const row=id=>({scope_id:id,uplink_total:'9007199254741669',downlink_total:'0',cycle_usage:'3',updated_at:'2021-01-01T00:00:00.123456789Z'});
 const page=(tag,scope='client',rows=[row('historical-1'),row('historical-2')],cursor=null)=>({ok:true,value:{node_id:'A',scope,from:at,to,read_at:at,items:[{sample_id:tag,received_at:tag==='1'?'2026-10-16T00:00:02Z':'2026-10-16T00:00:08Z',source:'persisted_node_counters',state:'available',rows}],next_cursor:cursor}});
 const resolve=async result=>act(async()=>requests.at(-1).resolve(result));
 await show();assert.equal(requests.length,0);await change('scope from',at);await change('scope to',to);await change('scope 每批点数','1');await query();await resolve(page('1','client',undefined,'real-cursor'));
 assert.match(text(),/已加载页发现的对象/);await change('已加载页发现的对象','historical-2');assert.match(text(),/9007199254741669/);assert.match(text(),/2021-01-01T00:00:00.123456789Z/);
 assert.equal(renderer.root.findAllByType('circle').length,3);assert.equal(renderer.root.findAllByType('circle')[0].props.cx,173.6);assert.equal(renderer.root.findAllByType('circle')[1].props.cy,150);
 await click('继续加载 scope');assert.equal(requests.at(-1).q.cursor,'real-cursor');await resolve({ok:false,error:{cause:'backend_error',code:'INTERNAL_ERROR',message:'internal error'}});assert.match(text(),/scope 续读失败/);assert.match(text(),/9007199254741669/);
 await click('重试 scope 继续加载');assert.equal(requests.at(-1).q.cursor,'real-cursor');await resolve(page('2','client',[row('historical-1'),row('new-3')]));
 assert.match(text(),/new-3/);assert.match(text(),/historical-2/);assert.match(text(),/该接收点缺少所选 scope_id 行/);assert.equal(renderer.root.findAllByType('circle').length,3);
 await change('已加载页发现的对象','new-3');assert.equal(renderer.root.findAllByType('circle')[0].props.cx,568.4);
 assert.equal(renderer.root.findAllByType('polyline').length,0);assert.equal(renderer.root.findAllByType('path').length,0);
 await click('重读 scope 当前范围');const old=requests.at(-1);await click('重读 scope 当前范围');assert.equal(requests.at(-1).q.cursor,undefined);await act(async()=>old.resolve(page('late-reread')));assert.doesNotMatch(text(),/late-reread/);await resolve(page('fresh'));
 for(const [label,value,restore] of [['scope from','2026-10-16T00:00:01Z',at],['scope to','2026-10-16T00:00:11Z',to],['scope 每批点数','2','1'],['scope','inbound','client']]){await query();const stale=requests.at(-1);await change(label,value);await change(label,restore);await act(async()=>stale.resolve(page('late-input')));assert.doesNotMatch(text(),/late-input/);}
 await query();const oldNode=requests.at(-1);await show(a,'B');await show(a,'A');await act(async()=>oldNode.resolve(page('late-node')));assert.doesNotMatch(text(),/late-node/);
 await query();const oldSource=requests.at(-1);await show(b);await show(a);await act(async()=>oldSource.resolve(page('late-source')));assert.doesNotMatch(text(),/late-source/);
 for(const scope of ['client','inbound','outbound']){await change('scope',scope);await query();await resolve(page('empty-scope',scope,[]));assert.match(text(),/成功空数组/);assert.equal(renderer.root.findAllByType('circle').length,0);}
 for(const state of ['scope_unavailable','traffic_error','source_mismatch']){await query();const p=page(state,'outbound',null);p.value.items[0].state=state;await resolve(p);assert.match(text(),new RegExp(state));assert.doesNotMatch(text(),/9007199254741669/);assert.equal(renderer.root.findAllByType('circle').length,0);}
 await query();const empty=page('empty','outbound');empty.value.items=[];await resolve(empty);assert.match(text(),/此范围没有 scope 接收记录/);
 await query();const unmounted=requests.at(-1);await act(async()=>renderer.unmount());renderer=null;await act(async()=>unmounted.resolve(page('after-unmount')));
 console.log('Scope REST precision/nullable relations and component discovery/missing/zero/keyset/retry/ABA/reread/unmount PASS');
}finally{if(renderer)renderer.unmount();await vite.close();}
