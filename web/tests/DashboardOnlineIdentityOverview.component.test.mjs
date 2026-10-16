import assert from 'node:assert/strict';
import React from 'react';
import { act, create } from 'react-test-renderer';
import { createServer } from 'vite';
import { fileURLToPath } from 'node:url';

const vite = await createServer({root:fileURLToPath(new URL('..',import.meta.url)),server:{middlewareMode:true,hmr:false},optimizeDeps:{noDiscovery:true,include:[]},appType:'custom'});
globalThis.IS_REACT_ACT_ENVIRONMENT = true;
const ok = value => ({ok:true,value});
const failure = {ok:false,error:{phase:'network',cause:'backend_error',message:'storage read failed',code:'INTERNAL_ERROR',requestId:'read-fault'}};
const card = id => ({node_id:id,alias:'Alias '+id,management:{state:'ready',observed_at:'health'},candidates:[],selections:[]});
const section = value => ({value,duration_ns:'1',error:null});
function detail(id, ids) {
  return {node:{id,alias:'Alias '+id},read_at:'2026-10-17T02:03:04.123456789Z',observation:{node_id:id,received_at:'2026-10-17T01:02:03.987654321Z',system:section({network:null}),xray:section({listeners:null}),traffic:section({node_id:id,source:'node',node:null,clients:[],inbounds:[],outbounds:[]}),xray_online:section({node_id:id,source:'xray.stats.GetAllOnlineUsers',revision_id:'revision-'+id,core_type:'xray',core_version:'26.7.28',observed_at:`2026-10-17T00:00:0${id==='A'?1:2}.123456789Z`,client_ids:ids})}};
}
const flatten = n => typeof n === 'string' || typeof n === 'number' ? String(n) : !n ? '' : (Array.isArray(n)?n:n.children??[]).map(flatten).join(' ');
let renderer;
const originalInterval = globalThis.setInterval, originalClear = globalThis.clearInterval;
const timers = [];
globalThis.setInterval = (fn,ms) => {timers.push({fn,ms});return 1;};
globalThis.clearInterval = () => {};
try {
  const {DashboardPage} = await vite.ssrLoadModule('/src/pages/DashboardPage.tsx');
  const {ApiProvider} = await vite.ssrLoadModule('/src/api/context.tsx');
  const {unavailableApiClient} = await vite.ssrLoadModule('/src/api/unavailableApiClient.ts');
  const pending=[], directories=[]; let holdDirectory=false; let cards=[card('A'),card('B')];
  const calls=[];
  function client(source) {return {...unavailableApiClient,
    getNodeQuota:async()=>failure,
    getDashboardSummary:async()=>failure,
    getNodeHealthCards:()=>holdDirectory?new Promise(resolve=>directories.push({source,resolve})):Promise.resolve(ok(cards)),
    getNodeDetail:id=>{calls.push({source,id});return new Promise(resolve=>pending.push({source,id,resolve}));},
  };}
  const a=client('a'),b=client('b');
  const show=async c=>act(async()=>{
    const tree=React.createElement(ApiProvider,{client:c},React.createElement(DashboardPage));
    if(renderer)renderer.update(tree);else renderer=create(tree);
  });
  const overview=()=>renderer.root.findAllByType('section').find(s=>s.props['aria-label']==='跨 Node 最近已保存在线身份总览');
  const text=()=>flatten(overview()).replace(/\s+/g,' ');
  const resolve=async(p,value)=>act(async()=>p.resolve(value));
  const tick=async()=>act(async()=>timers[0].fn());
  const article=id=>renderer.root.findAllByType('article').find(s=>s.props['aria-label']==='Node Alias '+id);
  const click=async(id,label)=>act(async()=>article(id).findAllByType('button').find(n=>flatten(n.children)===label).props.onClick());
  await show(a); assert.equal(calls.length,2);assert.match(text(),/不可用/);assert.doesNotMatch(text(),/去重身份总数/);
  const idsA=['Shared',' A ','a'],idsB=['Shared','B'];
  await resolve(pending[0],ok(detail('A',idsA)));assert.match(text(),/成功覆盖： 1 \/ 2/);assert.match(text(),/已取得来源去重身份数\s*： 3/);
  await resolve(pending[1],ok(detail('B',idsB)));assert.match(text(),/去重身份总数\s*： 4/);assert.equal(calls.length,2);
  const shared=overview().findAllByType('table').find(t=>t.props['aria-label']==='ClientID Shared 的全部来源');
  assert.equal(shared.findAllByType('tbody')[0].findAllByType('tr').length,2);
  for(const id of ['A','B']) for(const value of ['revision-'+id,detail(id,[]).observation.xray_online.value.observed_at,detail(id,[]).observation.received_at,detail(id,[]).read_at]) assert.ok(flatten(shared).includes(value));
  assert.ok(overview().findAllByType('strong').some(n=>n.children[0]===' A '));
  // Both original detail buttons update the overview; A-policy reread does not.
  await click('A','重读中心 A 设置');assert.equal(calls.length,2);
  await click('A','重读已保存资源');assert.equal(calls.length,3);assert.doesNotMatch(text(),/去重身份总数/);
  await resolve(pending.at(-1),failure);assert.match(text(),/read-fault/);assert.match(text(),/已取得来源去重身份数\s*： 2/);
  await click('A','重读已保存流量');assert.equal(calls.length,4);
  await resolve(pending.at(-1),ok(detail('A',[])));assert.match(text(),/去重身份总数\s*： 2/);
  assert.equal(timers[0].ms,30000);await tick();assert.equal(calls.length,6);assert.doesNotMatch(text(),/去重身份总数/);
  await resolve(pending.at(-2),ok(detail('A',[])));assert.match(text(),/无法确定跨 Node 去重总数/);assert.doesNotMatch(text(),/身份总数\s*： 0/);
  await resolve(pending.at(-1),ok(detail('B',[])));assert.match(text(),/去重身份总数\s*： 0/);assert.match(text(),/全部来源本次成功观察为空/);
  // Missing observation, old segment, safe section failure and null remain unavailable.
  for(const kind of ['missing','old','failed','null']) {
    await tick();const d=detail('A',[]);
    if(kind==='missing')d.observation=null;
    else if(kind==='old')delete d.observation.xray_online;
    else d.observation.xray_online={value:null,duration_ns:'1',error:kind==='failed'?'xray_online.read_failed':null};
    await resolve(pending.at(-2),ok(d));await resolve(pending.at(-1),failure);
    assert.match(text(),/不可用/);assert.doesNotMatch(text(),/去重身份总数|身份数\s*： 0/);
  }
  // The old successful directory cannot claim completeness while its reread is pending/failed.
  holdDirectory=true;await tick();assert.match(text(),/正在读取 Node 目录/);assert.doesNotMatch(text(),/成功覆盖/);
  await resolve(pending.at(-2),ok(detail('A',idsA)));await resolve(pending.at(-1),ok(detail('B',idsB)));assert.doesNotMatch(text(),/去重身份总数/);
  await resolve(directories.at(-1),failure);assert.match(text(),/Node 目录读取失败/);assert.doesNotMatch(text(),/成功覆盖|去重身份总数/);
  await tick();await resolve(directories.at(-1),ok([]));assert.match(text(),/没有配置 Node/);assert.doesNotMatch(text(),/身份总数\s*： 0/);
  await tick();await resolve(directories.at(-1),ok(cards));assert.match(text(),/没有成功来源/);
  // Removed/re-added Node, new refresh and source A-B-A must reject all prior replies.
  const old=pending.slice(-2);await tick();await resolve(directories.at(-1),ok([card('B')]));
  await resolve(old[0],ok(detail('A',['removed-late'])));assert.doesNotMatch(text(),/removed-late|Alias A/);
  await tick();await resolve(directories.at(-1),ok(cards));assert.doesNotMatch(text(),/removed-late/);
  await show(b);await show(a);assert.match(text(),/正在读取 Node 目录/);
  await resolve(directories.at(-2),ok([card('B')]));assert.doesNotMatch(text(),/Alias B/);
  await resolve(directories.at(-1),ok(cards));const fresh=pending.slice(-2);
  await act(async()=>{for(const p of pending.slice(0,-2))p.resolve(ok(detail(p.id,['all-late'])));});assert.doesNotMatch(text(),/all-late/);
  await resolve(fresh[0],ok(detail('A',['fresh'])));await resolve(fresh[1],ok(detail('B',['fresh'])));assert.match(text(),/去重身份总数\s*： 1/);
  await click('A','重读已保存资源');const abandoned=pending.at(-1);await act(async()=>renderer.unmount());renderer=null;
  await resolve(abandoned,ok(detail('A',['unmounted-late'])));
  console.log('Dashboard online overview PASS: exact union/all sources/times, complete/partial/empty/missing/error/directory, shared GET/manual/A/30s, Node and API ABA/late/unmount');
} finally {
  if(renderer)await act(async()=>renderer.unmount());
  globalThis.setInterval=originalInterval;globalThis.clearInterval=originalClear;await vite.close();
}
