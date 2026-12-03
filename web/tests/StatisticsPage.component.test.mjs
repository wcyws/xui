import assert from 'node:assert/strict';
import React from 'react';
import {act,create} from 'react-test-renderer';
import {createServer} from 'vite';
import {fileURLToPath} from 'node:url';
import {MemoryRouter, useNavigate} from 'react-router-dom';
const vite=await createServer({root:fileURLToPath(new URL('..',import.meta.url)),server:{middlewareMode:true,hmr:false},optimizeDeps:{noDiscovery:true,include:[]},appType:'custom'});
let renderer;
try{
 globalThis.IS_REACT_ACT_ENVIRONMENT=true;
 const {StatisticsPage}=await vite.ssrLoadModule('/src/pages/StatisticsPage.tsx');
 const {ApiProvider}=await vite.ssrLoadModule('/src/api/context.tsx');
 const {testTrafficHistoryREST}=await vite.ssrLoadModule('/src/api/node-traffic-history.test.ts');await testTrafficHistoryREST(assert);
 const histories=[],modes=[];
 const nodes=['A','B'].map(id=>({id,alias:id,host:'host',sshPort:22,credentialId:'c',createdAt:'time',updatedAt:'time'}));
 const client=name=>({listNodes:async()=>({ok:true,value:nodes}),getNodeQuota:id=>new Promise(resolve=>modes.push({name,id,resolve})),getNodeTrafficHistory:(id,q)=>new Promise(resolve=>histories.push({name,id,q,resolve}))});
 const a=client('a'),b=client('b');
 let navigate;
 function NavigateProbe() { navigate = useNavigate(); return null; }
 const show=async api=>act(async()=>{
  const tree=React.createElement(MemoryRouter,{initialEntries:['/statistics?node_id=B'],future:{v7_startTransition:true,v7_relativeSplatPath:true}},
   React.createElement(NavigateProbe),React.createElement(ApiProvider,{client:api},React.createElement(StatisticsPage)));
  if(renderer)renderer.update(tree);else renderer=create(tree);
 });
 const text=()=>JSON.stringify(renderer.toJSON());
 const input=label=>renderer.root.findAll(n=>n.props['aria-label']===label)[0];
 const change=async(label,value)=>act(async()=>input(label).props.onChange({target:{value}}));
 const button=name=>renderer.root.findAllByType('button').find(n=>n.children.includes(name));
 const click=async name=>act(async()=>button(name).props.onClick());
 const query=async()=>act(async()=>renderer.root.findAllByType('form')[0].props.onSubmit({preventDefault(){}}));
 const at='2026-10-16T00:00:00Z',to='2026-10-16T00:00:10Z';
 const page=(tag,id='A',cursor=null)=>({ok:true,value:{node_id:id,from:at,to,read_at:tag,items:[{sample_id:tag,received_at:at,source:'persisted_node_counters',state:'available',node:{inbound_total:'9007199254741329',outbound_total:'223',cycle_usage:'0',updated_at:'2021-06-07T08:09:10.123456789Z'}}],next_cursor:cursor}});
 await show(a);assert.equal(histories.length,0);assert.equal(input('节点').props.value,'B');
 await change('节点','A');await change('起始时间',at.slice(0,-1));await change('结束时间',to.slice(0,-1));await change('每批点数','1');await query();
 assert.deepEqual(histories.at(-1).q,{from:at,to,limit:1});
 await click('精确输入时间');assert.equal(input('起始时间').props.value,at);
 await act(async()=>histories.at(-1).resolve(page('p1','A','actual-cursor')));
 assert.match(text(),/9007199254741329/);assert.match(text(),/还有记录/);
 const circles=renderer.root.findAllByType('circle');assert.equal(circles.length,3);assert.equal(circles[0].props.cx,42);
 await click('继续加载');assert.equal(histories.at(-1).q.cursor,'actual-cursor');
 await act(async()=>histories.at(-1).resolve({ok:false,error:{phase:'fetch',cause:'backend_error',code:'INTERNAL_ERROR',message:'internal error',requestId:'retry-same-cursor'}}));
 assert.match(text(),/续读失败/);assert.match(text(),/p1/);
 await click('重试继续加载');assert.equal(histories.at(-1).q.cursor,'actual-cursor');await act(async()=>histories.at(-1).resolve(page('p2')));assert.match(text(),/已加载 2 点|已加载.*2/);assert.equal(renderer.root.findAllByType('circle').length,6);
 // Reread starts a new snapshot; the late preceding page cannot fill it.
 await click('重读当前范围');const old=histories.at(-1);await click('重读当前范围');const fresh=histories.at(-1);assert.equal(fresh.q.cursor,undefined);await act(async()=>old.resolve(page('late-reread')));assert.doesNotMatch(text(),/late-reread/);await act(async()=>fresh.resolve(page('fresh')));
 await click('重读当前范围');const oldA=histories.at(-1);await change('节点','B');await query();const oldB=histories.at(-1);await change('节点','A');await query();await act(async()=>{oldA.resolve(page('late-A'));oldB.resolve(page('late-B','B'));});assert.doesNotMatch(text(),/late-A|late-B/);
 const pendingRange=histories.at(-1);await change('起始时间','2026-10-16T00:00:01Z');await act(async()=>pendingRange.resolve(page('late-range')));assert.doesNotMatch(text(),/late-range/);
 await change('起始时间',at);await query();const pendingLimit=histories.at(-1);await change('每批点数','2');await act(async()=>pendingLimit.resolve(page('late-limit')));assert.doesNotMatch(text(),/late-limit/);
 await query();const sourceA=histories.at(-1);await show(b);await show(a);await act(async()=>sourceA.resolve(page('late-source-A')));assert.doesNotMatch(text(),/late-source-A/);
 // Browser history and pasted links can change the same mounted page without the picker.
 await query();const beforeURL=histories.at(-1);
 await act(async()=>navigate('/statistics?node_id=B&view=scopes'));
 assert.equal(input('节点').props.value,'B');
 assert.equal(renderer.root.findAllByType('a').find(a=>a.children.includes('节点明细')).props['aria-current'],'page');
 await act(async()=>navigate(-1));
 assert.equal(input('节点').props.value,'A');
 await act(async()=>beforeURL.resolve(page('late-url-ABA')));assert.doesNotMatch(text(),/late-url-ABA/);
 // Independent current mode failure never hides an available history.
 await query();await act(async()=>histories.at(-1).resolve(page('mode-independent')));await act(async()=>modes.at(-1).resolve({ok:false,error:{phase:'not_found',cause:'not_found',code:'NOT_FOUND',message:'missing'}}));assert.match(text(),/当前策略未配置/);assert.match(text(),/mode-independent/);
 await click('重读当前模式');await act(async()=>modes.at(-1).resolve({ok:false,error:{phase:'fetch',cause:'backend_error',code:'INTERNAL_ERROR',message:'internal error'}}));assert.match(text(),/当前模式读取失败/);assert.match(text(),/mode-independent/);
 await click('重读当前模式');await act(async()=>modes.at(-1).resolve({ok:true,value:{node_id:'A',quota_bytes:'0',node_usage_mode:'outbound_only'}}));assert.match(text(),/outbound_only/);assert.match(text(),/mode-independent/);
 await change('起始时间','2026-10-16T08:00:00.123456789+08:00');await query();
 assert.equal(histories.at(-1).q.from,'2026-10-16T08:00:00.123456789+08:00');
 await click('重读当前范围');const unmounted=histories.at(-1);await act(async()=>renderer.unmount());await act(async()=>unmounted.resolve(page('after-unmount')));
 console.log('Statistics REST exact integers/keyset and Node/range/limit/source ABA/reread/unmount isolation PASS');
}finally{if(renderer)renderer.unmount();await vite.close();}
