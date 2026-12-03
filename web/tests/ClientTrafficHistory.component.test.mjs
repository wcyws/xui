import assert from 'node:assert/strict';
import React from 'react';
import {act,create} from 'react-test-renderer';
import {createServer} from 'vite';
import {fileURLToPath} from 'node:url';
import {MemoryRouter} from 'react-router-dom';
const vite=await createServer({root:fileURLToPath(new URL('..',import.meta.url)),server:{middlewareMode:true,hmr:false},optimizeDeps:{noDiscovery:true,include:[]},appType:'custom'});
let renderer;
try{
 globalThis.IS_REACT_ACT_ENVIRONMENT=true;
 const {ClientTrafficHistory}=await vite.ssrLoadModule('/src/features/statistics/ClientTrafficHistory.tsx');
 const {StatisticsPage}=await vite.ssrLoadModule('/src/pages/StatisticsPage.tsx');
 const {ApiProvider}=await vite.ssrLoadModule('/src/api/context.tsx');
 const {testClientHistoryREST}=await vite.ssrLoadModule('/src/api/client-traffic-history.test.ts');await testClientHistoryREST(assert);
 const requests=[],client=name=>({getClientTrafficHistory:q=>new Promise(resolve=>requests.push({name,q,resolve}))});const a=client('a'),b=client('b');
 const show=async(api=a,component=ClientTrafficHistory)=>act(async()=>{const content=React.createElement(ApiProvider,{client:api},React.createElement(component));const tree=component===StatisticsPage?React.createElement(MemoryRouter,{initialEntries:['/statistics?view=clients'],future:{v7_startTransition:true,v7_relativeSplatPath:true}},content):content;if(renderer)renderer.update(tree);else renderer=create(tree);});
 const text=()=>JSON.stringify(renderer.toJSON());
 const plain=n=>typeof n==='string'?n:Array.isArray(n)?n.map(plain).join(''):n?.children?.map(plain).join('')??'';
 const table=caption=>renderer.root.findAllByType('table').find(n=>plain(n.findByType('caption')).startsWith(caption));
 const values=caption=>table(caption).findByType('tbody').children.map(row=>row.findAllByType('td').map(plain));
 const overview=(all,clients,nodes)=>{assert.equal(plain(renderer.root.findByProps({'aria-label':'全体中央 B 合计'})),all);assert.deepEqual(values('按原 ClientID'),clients);assert.deepEqual(values('按来源 NodeID'),nodes);};
 const change=async(label,value)=>act(async()=>renderer.root.findAll(n=>n.props['aria-label']===label)[0].props.onChange({target:{value}}));
 const click=async name=>act(async()=>renderer.root.findAllByType('button').find(n=>n.children.includes(name)).props.onClick());
 const query=async()=>act(async()=>renderer.root.findAll(n=>n.props['aria-label']==='B 入账历史查询')[0].props.onSubmit({preventDefault(){}}));
 const from='2026-10-16T00:00:00Z',to='2026-10-17T00:00:00Z';
 const row=(id,client='old-id',node='node-a',up='9007199254741669',down='0')=>({event_id:id,client_id:client,node_id:node,uplink_delta:up,downlink_delta:down,source:'original',source_updated_at:'2021-01-01T00:00:00.123456789Z',received_at:from});
 const page=(items,cursor=null)=>({ok:true,value:{from,to,history_migration_at:from,read_at:from,items,next_cursor:cursor}});
 const resolve=async result=>act(async()=>requests.at(-1).resolve(result));
 await show();assert.equal(requests.length,0);await change('客户端用量起始时间',from);await change('客户端用量结束时间',to);await change('B 每批记录数','1');await query();await resolve(page([row('1')],'cursor-1'));
 overview('全体：上传 9007199254741669 B，下载 0 B。',[['old-id','9007199254741669','0']],[['node-a','9007199254741669','0']]);
 await change('已加载页发现的客户端','old-id');assert.match(text(),/已加载入账增量小计/);assert.match(text(),/9007199254741669/);const count=requests.length;
 await change('已加载页发现的客户端','');await change('已加载页发现的客户端','old-id');assert.equal(requests.length,count);
 await click('继续加载 B');assert.match(text(),/已加载小计、未读完/);assert.equal(requests.at(-1).q.cursor,'cursor-1');await resolve({ok:false,error:{cause:'backend_error',code:'INTERNAL_ERROR',message:'internal error'}});assert.match(text(),/B 续读失败/);assert.match(text(),/9007199254741669/);assert.doesNotMatch(text(),/增量合计/);overview('全体：上传 9007199254741669 B，下载 0 B。',[['old-id','9007199254741669','0']],[['node-a','9007199254741669','0']]);
 await click('重试 B 继续加载');assert.equal(requests.at(-1).q.cursor,'cursor-1');await resolve(page([row('2','new-id','node-b','7')],'cursor-2'));overview('全体：上传 9007199254741676 B，下载 0 B。',[['new-id','7','0'],['old-id','9007199254741669','0']],[['node-a','9007199254741669','0'],['node-b','7','0']]);assert.match(text(),/new-id/);assert.equal(renderer.root.findAllByType('select')[0].props.value,'old-id');
 await click('继续加载 B');await resolve(page([row('3','old-id','node-b','11','13')]));assert.match(text(),/9007199254741680/);assert.match(text(),/本范围、本次记录上界内的已记录入账增量合计/);assert.equal(table('所选客户端').findByType('tbody').children.length,2);overview('全体：上传 9007199254741687 B，下载 13 B。',[['new-id','7','0'],['old-id','9007199254741680','13']],[['node-a','9007199254741669','0'],['node-b','18','13']]);assert.match(text(),/本范围、本次记录上界内全部已记录中央 B 入账合计/);assert.match(text(),/第 3 页 1 条/);
 await click('重读 B 当前范围');const stale=requests.at(-1);await click('重读 B 当前范围');assert.equal(requests.at(-1).q.cursor,undefined);await act(async()=>stale.resolve(page([row('late-reread')])));assert.doesNotMatch(text(),/late-reread/);await resolve(page([row('fresh','fresh-client','fresh-node','0','9007199254741777')]));overview('全体：上传 0 B，下载 9007199254741777 B。',[['fresh-client','0','9007199254741777']],[['fresh-node','0','9007199254741777']]);assert.doesNotMatch(text(),/node-a|new-id|第 2 页/);
 for(const [label,value,restore] of [['客户端用量起始时间','2026-10-16T01:00:00Z',from],['客户端用量结束时间','2026-10-18T00:00:00Z',to],['B 每批记录数','2','1']]){await query();const old=requests.at(-1);await change(label,value);await change(label,restore);await act(async()=>old.resolve(page([row('late-input')])));assert.doesNotMatch(text(),/late-input/);}
 await query();const old=requests.at(-1);await show(b);await show(a);await act(async()=>old.resolve(page([row('late-source')])));assert.doesNotMatch(text(),/late-source/);
 await query();await resolve(page([]));assert.match(text(),/此范围没有已记录的正新增/);assert.equal(renderer.root.findAllByType('table').length,0);
 await query();const unmounted=requests.at(-1);await act(async()=>renderer.unmount());renderer=null;await act(async()=>unmounted.resolve(page([row('after-unmount')])));
 // Production page mounts the independent panel even while Node list is
 // pending, failed or empty; it must not need a Node to submit this query.
 for(const listNodes of [()=>new Promise(()=>{}),async()=>({ok:false,error:{cause:'backend_error',code:'INTERNAL_ERROR',message:'list error'}}),async()=>({ok:true,value:[]})]){
  await show({...a,listNodes},StatisticsPage);assert.equal(renderer.root.findAll(n=>n.props['aria-label']==='全局用户 B 中央入账历史').length,1);await change('客户端用量起始时间',from);await change('客户端用量结束时间',to);const n=requests.length;await query();assert.equal(requests.length,n+1);await resolve(page([]));await act(async()=>renderer.unmount());renderer=null;
 }
 console.log('Client B REST/exact bytes, cross-Node subtotal/completeness, discovery, cursor recovery, ABA/range/reread/unmount and independent normal page PASS');
}finally{if(renderer)renderer.unmount();await vite.close();}
