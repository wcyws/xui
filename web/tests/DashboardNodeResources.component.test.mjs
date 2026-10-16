import assert from 'node:assert/strict';
import React from 'react';
import {act, create} from 'react-test-renderer';
import {createServer} from 'vite';
import {fileURLToPath} from 'node:url';
const vite = await createServer({root:fileURLToPath(new URL('..',import.meta.url)),server:{middlewareMode:true,hmr:false},optimizeDeps:{noDiscovery:true,include:[]},appType:'custom'});
const ok = value => ({ok:true,value});
const failure = {ok:false,error:{phase:'network',cause:'backend_error',message:'real read failed',code:'INTERNAL_ERROR',requestId:'safe-read-id'}};
const node = id => ({id,alias:id,host:'host',sshPort:22,credentialId:'cred',createdAt:'2026-10-16T00:00:00Z',updatedAt:'2026-10-16T00:00:00Z'});
const section = value => ({value,duration_ns:'9007199254741217',error:null});
function detail(id='A') { return {node:node(id),read_at:'2026-10-16T01:00:00.123456789Z',observation:{node_id:id,received_at:'2026-10-15T01:00:00.987654321Z',schema_version:'snapshot.xui/v1',request_id:'collector',system:section({cpu:{usage_percent:0,sample_interval_ms:100},load:{load1:0.125,load5:0.25,load15:0.5},memory:{used_bytes:'9007199254741217',available_bytes:'0',total_bytes:'18446744073709551615'},swap:{total_bytes:'0',free_bytes:'0',used_bytes:'0'},disk:{path:'/',used_bytes:'12',free_bytes:'13',total_bytes:'25'},network:[{name:'lo',received_bytes:'9007199254741217',sent_bytes:'0'},{name:'veth0',received_bytes:'1',sent_bytes:'18446744073709551615'}],uptime:{seconds:'18446744073709551615'},kernel:{release:'kernel-exact'},unavailable:null}),xray:section({runtime:{pid:0,rss_bytes:'0',started_at:'2026-10-14T00:00:00Z',exit_status:0},version:'26.7.28',automatic_restart_count:'0',listeners:[],unavailable:null}),running_config:section(null),traffic:section({node_id:id,source:'node',node:null,clients:[],inbounds:[],outbounds:[]}),certificates:section([]),runtime_confirmation:null}}; }
const flatten = n => typeof n==='string'||typeof n==='number' ? String(n) : !n ? '' : (Array.isArray(n)?n:n.children??[]).map(flatten).join(' ');
let renderer;
const text = () => flatten(renderer.toJSON()).replace(/\s+/g,' ');
const click = async name => act(async()=>renderer.root.findAllByType('button').find(b=>flatten(b.children).replace(/\s+/g,' ')===name).props.onClick());
try {
 globalThis.IS_REACT_ACT_ENVIRONMENT=true;
 const {NodeResources} = await vite.ssrLoadModule('/src/features/dashboard/NodeResources.tsx');
 const {DashboardPage} = await vite.ssrLoadModule('/src/pages/DashboardPage.tsx');
 const {ApiProvider} = await vite.ssrLoadModule('/src/api/context.tsx');
 const {unavailableApiClient} = await vite.ssrLoadModule('/src/api/unavailableApiClient.ts');
 const {restApiClient} = await vite.ssrLoadModule('/src/api/restApiClient.ts');
 const show = async (client,id='A',refreshKey=0) => act(async()=>{
  const tree=React.createElement(ApiProvider,{client:client.getNodeQuota ? client : Object.assign(client,{getNodeQuota:unavailableApiClient.getNodeQuota})},React.createElement(NodeResources,{nodeId:id,refreshKey}));
  if(renderer)renderer.update(tree);else renderer=create(tree);
 });
 // Public REST seam feeds the public component; exact wire strings/units stay visible.
 const originalFetch=globalThis.fetch;
 try {
  let wire=detail(); wire.node={id:'A',alias:'A',host:'host',ssh_port:22,credential_id:'cred',created_at:node('A').createdAt,updated_at:node('A').updatedAt};
  const requests=[];
  globalThis.fetch=async(url,init)=>{requests.push({url,init});return new Response(JSON.stringify({ok:true,request_id:'http-read',data:wire}),{status:200});};
  await show(restApiClient);
  for(const expected of ['9007199254741217','18446744073709551615','0 % · 采样 100 ms','0.125 / 0.25 / 0.5','12 / 13 / 25 B','0 / 0 / 0 B','lo','veth0','RX','TX','18446744073709551615 s','kernel-exact','0 · 0 B','26.7.28','2026-10-14T00:00:00Z','exit_status','仅自动重启','空集合','987654321Z','123456789Z','9007199254741217 ns','非原子']) assert.ok(text().includes(expected),expected);
  const detailRequest=requests.find(r=>r.url==='/api/v1/nodes/A');
  assert.equal(detailRequest.init.method,'GET');assert.equal(detailRequest.init.cache,'no-store');assert.equal(detailRequest.init.body,undefined);
  for(const mode of ['http','network','invalid']) {
   globalThis.fetch=async()=>{if(mode==='network')throw Error('offline');return new Response(mode==='http'?JSON.stringify({ok:false,request_id:'failed-http',error:{code:'INTERNAL_ERROR',message:'storage failed'}}):'invalid',{status:mode==='http'?500:200});};
   await click('重读已保存资源');assert.match(text(),/资源读取失败/);assert.doesNotMatch(text(),/未采集|9007199254741217/);
  }
 } finally { globalThis.fetch=originalFetch; }
 // The same detail GET supplies the optional identity observation.
 for(const ids of [[],['worker-client-one','worker-client-two']]) {
  const d=detail();d.observation.xray_online=section({node_id:'A',source:'xray.stats.GetAllOnlineUsers',revision_id:'online-r',core_type:'xray',core_version:'26.7.28',observed_at:'2026-10-15T00:00:00.123Z',client_ids:ids});
  await show({getNodeDetail:async()=>ok(d)});assert.ok(text().includes(`身份数： ${ids.length}`));
  for(const id of ids)assert.ok(text().includes(id));
  for(const at of ['2026-10-15T00:00:00.123Z',d.observation.received_at,d.read_at])assert.ok(text().includes(at));
 }
 for(const reason of ['not_enabled','read_failed','identity_unknown','generation_changed']) {
  const d=detail();d.observation.xray_online={value:null,duration_ns:'1',error:'xray_online.'+reason};
  await show({getNodeDetail:async()=>ok(d)});assert.ok(text().includes('xray_online.'+reason));assert.doesNotMatch(text(),/身份数：/);assert.match(text(),/kernel-exact/);
 }
 await show({getNodeDetail:async()=>ok(detail())});assert.match(text(),/旧记录缺少在线观察段/);assert.doesNotMatch(text(),/身份数：/);
 // Whole-section failure cannot leak defaults; independent success is retained.
 for(const name of ['system','xray']) {
  const d=detail();d.observation[name].error='section_failed';
  await show({getNodeDetail:async()=>ok(d)});
  assert.match(text(),/段采集失败： section_failed/);
  assert.ok(!text().includes(name==='system'?'kernel-exact':'26.7.28'));
  assert.ok(text().includes(name==='system'?'26.7.28':'kernel-exact'));
 }
 for(const group of ['system','xray']) for(const key of Object.keys(detail().observation[group].value).filter(k=>k!=='unavailable')) {
  const d=detail();d.observation[group].value[key]=null;d.observation[group].value.unavailable={[key]:'unavailable'};
  await show({getNodeDetail:async()=>ok(d)});assert.match(text(),/未取得（unavailable）/);
 }
 await show({getNodeDetail:async()=>ok({...detail(),observation:null})});assert.match(text(),/未采集/);assert.match(text(),/123456789Z/);
 // Explicit/periodic reread, Node and source ABA, deletion/unmount reject late replies.
 const pending=[];const client=source=>({getNodeDetail:id=>new Promise(resolve=>pending.push({source,id,resolve}))});const a=client('a'),b=client('b');
 await show(a);await show(b);await show(a);
 await act(async()=>{pending[0].resolve(ok({...detail(),read_at:'old-source-a'}));pending[1].resolve(ok({...detail(),read_at:'old-source-b'}));});assert.doesNotMatch(text(),/old-source/);
 await act(async()=>pending[2].resolve(ok({...detail(),read_at:'current-source'})));assert.match(text(),/current-source/);
 await show(b);await show(a);assert.doesNotMatch(text(),/current-source/);
 await show(a,'B');await show(a,'A');
 await click('重读已保存资源');await show(a,'A',1);
 await act(async()=>{for(const p of pending.slice(3,-1))p.resolve(ok({...detail(p.id),read_at:'late-'+p.id}));});assert.doesNotMatch(text(),/late-/);
 await act(async()=>pending.at(-1).resolve(failure));assert.match(text(),/safe-read-id/);
 await click('重读已保存资源');await act(async()=>pending.at(-1).resolve(ok(detail())));assert.match(text(),/9007199254741217/);
 await click('重读已保存资源');await act(async()=>renderer.unmount());await act(async()=>pending.at(-1).resolve(ok(detail())));renderer=null;
 // Normal Dashboard: all cards, independent requests and errors; original controls remain.
 const interval=globalThis.setInterval;const clear=globalThis.clearInterval;const timers=[];
 globalThis.setInterval=(fn,ms)=>{timers.push({fn,ms});return 1;};globalThis.clearInterval=()=>{};
 try {
  const calls=[];let cards=Array.from({length:7},(_,i)=>({node_id:'node-'+i,alias:'Card '+i,management:{state:'ready',observed_at:'health-time'},candidates:[],selections:[]}));
  const mutations=[];let defer=false;const delayed=[];
  const c={...unavailableApiClient,getNodeQuota:id=>unavailableApiClient.getNodeQuota(id),getDashboardSummary:async()=>failure,getNodeHealthCards:async()=>ok(cards),getNodeDetail:id=>{calls.push(id);if(defer)return new Promise(resolve=>delayed.push({id,resolve}));return Promise.resolve(id==='node-1'?failure:id==='node-2'?ok({...detail(id),observation:null}):ok(detail(id)));},probeNode:async id=>{mutations.push(id);return failure;}};
  await act(async()=>{renderer=create(React.createElement(ApiProvider,{client:c},React.createElement(DashboardPage)));});
  assert.equal(calls.length,7);assert.match(text(),/Card 6/);assert.match(text(),/资源读取失败/);assert.match(text(),/未采集/);assert.match(text(),/Management:.*ready/);assert.match(text(),/9007199254741217/);assert.equal(mutations.length,0);
  assert.equal(timers[0].ms,30000);await act(async()=>timers[0].fn());assert.equal(calls.length,14);assert.equal(mutations.length,0);
  await click('Choose monitored connections');assert.match(text(),/Save monitoring choices/);await click('Cancel');assert.equal(mutations.length,0);
  await click('Check selected connections now');assert.equal(mutations.length,1);
  defer=true;await act(async()=>timers[0].fn());cards=cards.slice(1);await act(async()=>timers[0].fn());
  await act(async()=>delayed.filter(p=>p.id==='node-0').forEach(p=>p.resolve(ok({...detail(p.id),read_at:'deleted-node-late'}))));assert.doesNotMatch(text(),/Card 0|deleted-node-late/);
  // Returning to A while its new card list is pending must not revive A's old cards.
  const cardReads=[];let hold=false;
  const sourceA={...c,getNodeHealthCards:()=>hold?new Promise(resolve=>cardReads.push(resolve)):Promise.resolve(ok(cards))};
  const sourceB={...c,getNodeHealthCards:()=>new Promise(resolve=>cardReads.push(resolve))};
  const update=async client=>act(async()=>renderer.update(React.createElement(ApiProvider,{client},React.createElement(DashboardPage))));
  await update(sourceA);assert.match(text(),/Card 6/);
  hold=true;await update(sourceB);await update(sourceA);assert.doesNotMatch(text(),/Card 6/);
  await act(async()=>cardReads[0](ok([{...cards[0],alias:'stale-source-B'}])));assert.doesNotMatch(text(),/stale-source-B|Card 6/);
  await act(async()=>cardReads[1](ok(cards)));assert.match(text(),/Card 6/);
  await act(async()=>renderer.unmount());renderer=null;
 } finally {globalThis.setInterval=interval;globalThis.clearInterval=clear;}
 const {runDashboardProbeTests}=await vite.ssrLoadModule('/src/pages/DashboardPage.test.tsx');await runDashboardProbeTests();
 console.log('Dashboard resources PASS: full fields/units/precision, REST errors, sections/unknown/zero, per-Node isolation, source/Node ABA/refresh/unmount, 30s GET and original controls');
} finally {if(renderer)await act(async()=>renderer.unmount());await vite.close();}
