import assert from 'node:assert/strict';
import React from 'react';
import {act, create} from 'react-test-renderer';
import {createServer} from 'vite';
import {fileURLToPath} from 'node:url';
const vite=await createServer({root:fileURLToPath(new URL('..',import.meta.url)),server:{middlewareMode:true,hmr:false},optimizeDeps:{noDiscovery:true,include:[]},appType:'custom'});
const ok=value=>({ok:true,value});
const error=(code='INTERNAL_ERROR',cause='backend_error')=>({ok:false,error:{phase:'fetch',cause,code,message:'safe read failure',requestId:'request-'+code}});
const section=value=>({value,duration_ns:'9007199254741223',error:null});
const received='2026-10-15T01:02:03.987654321Z',read='2026-10-16T02:03:04.123456789Z',updated='2026-10-14T03:04:05.111222333Z';
function detail(id='A') {
 const row=scope_id=>({scope_id,uplink_total:'9007199254741217',downlink_total:'0',cycle_usage:'37',updated_at:updated});
 return {node:{id,alias:id,host:'host',ssh_port:22,credential_id:'cred',created_at:read,updated_at:read},read_at:read,observation:{node_id:id,received_at:received,schema_version:'snapshot.xui/v1',request_id:'material',system:section({cpu:null,load:null,memory:null,swap:null,disk:null,network:null,uptime:null,kernel:{release:'surviving-kernel'},unavailable:null}),xray:section({runtime:null,version:'26.7.28',automatic_restart_count:null,listeners:[],unavailable:null}),traffic:section({node_id:id,source:'sqlite-node-counters',node:{inbound_total:'9007199254741219',outbound_total:'0',cycle_usage:'93',updated_at:updated},inbounds:[row('in-z'),row('in-a')],outbounds:[row('out-z'),row('out-a')],clients:[row('historical-unbound-z'),row('historical-unbound-a')]}),running_config:section(null),certificates:section([]),runtime_confirmation:null}};
}
const flat=n=>typeof n==='string'||typeof n==='number'?String(n):!n?'':(Array.isArray(n)?n:n.children??[]).map(flat).join(' ');
let renderer; const text=()=>flat(renderer.toJSON()).replace(/\s+/g,' ');
const click=async label=>act(async()=>renderer.root.findAllByType('button').find(b=>flat(b.children)===label).props.onClick());
const originalFetch=globalThis.fetch;
try {
 globalThis.IS_REACT_ACT_ENVIRONMENT=true;
 const {NodeResources}=await vite.ssrLoadModule('/src/features/dashboard/NodeResources.tsx');
 const {ApiProvider}=await vite.ssrLoadModule('/src/api/context.tsx');
 const {restApiClient}=await vite.ssrLoadModule('/src/api/restApiClient.ts');
 const show=async(client,id='A',refreshKey=0)=>act(async()=>{const tree=React.createElement(ApiProvider,{client},React.createElement(NodeResources,{nodeId:id,refreshKey}));if(renderer)renderer.update(tree);else renderer=create(tree);});
 let d=detail(),mode='outbound_only',quota='9007199254741879',detailFailure=null,quotaFailure=null,quotaPending=null; const requests=[];
 globalThis.fetch=async(url,init)=>{
  requests.push({url,method:init.method,body:init.body});
  if(url.endsWith('/traffic-policy')) {
   if(quotaPending)return quotaPending;
   if(quotaFailure==='network')throw Error('offline');
   if(quotaFailure==='invalid')return new Response('invalid');
   if(quotaFailure)return new Response(JSON.stringify({ok:false,request_id:'request-'+quotaFailure,error:{code:quotaFailure,message:'safe policy error'}}),{status:quotaFailure==='NOT_FOUND'?404:500});
   return new Response('{"ok":true,"request_id":"policy-read","data":{"node_id":"A","quota_bytes":'+quota+',"node_usage_mode":"'+mode+'","reset_policy":null}}');
  }
  if(detailFailure)return new Response(JSON.stringify({ok:false,request_id:'detail-error',error:{code:'INTERNAL_ERROR',message:'safe observation error'}}),{status:500});
  return new Response(JSON.stringify({ok:true,request_id:'detail-read',data:d}));
 };
 await show(restApiClient);
 for(const expected of ['9007199254741879 B','9007199254741219 B','9007199254741217 B','93 B','37 B','0 B',received,read,updated,'sqlite-node-counters','9007199254741223 ns','outbound_only','历史贡献','不是中心 B','surviving-kernel'])assert.ok(text().includes(expected),expected);
 for(const scope of ['inbounds','outbounds','clients']) {
  const region=renderer.root.findAllByType('section').find(n=>n.props['aria-label']==='流量 '+scope);
  const rows=region.findByType('tbody').findAllByType('tr');
  assert.deepEqual(rows.map(r=>flat(r.findAllByType('td')[0].children)),d.observation.traffic.value[scope].map(r=>r.scope_id));
 }
 for(const next of ['max_in_out','sum_in_out','outbound_only']){mode=next;await click('重读中心 A 设置');assert.ok(text().includes(next));}
 quota='0';await click('重读中心 A 设置');assert.match(text(),/0 B/);assert.match(text(),/0 为 0，非无限/);
 // Each request/error/recovery is independent from the other successful region.
 detailFailure=true;await click('重读已保存流量');assert.match(text(),/流量读取失败/);assert.match(text(),/中心 A node_usage_mode/);assert.doesNotMatch(text(),/93 B|未采集/);
 detailFailure=null;await click('重读已保存流量');assert.match(text(),/93 B/);
 for(const kind of ['NOT_FOUND','INTERNAL_ERROR','network','invalid']) {
  quotaFailure=kind;await click('重读中心 A 设置');assert.match(text(),/93 B/);assert.match(text(),/surviving-kernel/);
  if(kind==='NOT_FOUND'){assert.match(text(),/中心 A 设置未配置（404）/);assert.match(text(),/request-NOT_FOUND/);}else {assert.match(text(),/中心 A 设置读取失败/);assert.doesNotMatch(text(),/中心 A 设置未配置/);}
 }
 quotaFailure=null;quota='9007199254741879';await click('重读中心 A 设置');assert.match(text(),/9007199254741879 B/);
 let release;quotaPending=new Promise(resolve=>release=resolve);await click('重读中心 A 设置');assert.match(text(),/正在读取中心 A 设置/);assert.match(text(),/93 B/);quotaPending=null;await act(async()=>release(new Response('{"ok":true,"request_id":"resumed","data":{"node_id":"A","quota_bytes":0,"node_usage_mode":"sum_in_out"}}')));
 d.observation.traffic.value.node=null;d.observation.traffic.value.inbounds=[];d.observation.traffic.value.outbounds=null;
 await click('重读已保存流量');assert.match(text(),/Node counter 未取得/);assert.match(text(),/空集合（当次成功观察）/);assert.match(text(),/未取得（未知）/);assert.match(text(),/historical-unbound-z/);
 d.observation.traffic.error='section_failed';await click('重读已保存流量');assert.match(text(),/流量段采集失败/);assert.doesNotMatch(text(),/historical-unbound-z|37 B/);assert.match(text(),/surviving-kernel/);assert.match(text(),/node_usage_mode/);
 d.observation=null;await click('重读已保存流量');assert.match(text(),/中心没有该 Node 的流量观察/);assert.match(text(),/node_usage_mode/);
 assert.ok(requests.every(r=>r.method==='GET'&&r.body===undefined&&(/^\/api\/v1\/nodes\/A(?:\/traffic-policy)?$/).test(r.url)),JSON.stringify(requests));
 // Both read paths isolate API A→B→A, Node A→B→A, manual/timed refresh and unmount.
 const pending=[];const source=name=>({getNodeDetail:id=>new Promise(resolve=>pending.push({name,id,kind:'detail',resolve})),getNodeQuota:id=>new Promise(resolve=>pending.push({name,id,kind:'quota',resolve}))});
 const a=source('a'),b=source('b');
 await show(a);await show(b);await show(a);await show(a,'B');await show(a,'A');await click('重读已保存流量');await click('重读中心 A 设置');await show(a,'A',1);
 const respond=(p,late)=>p.resolve(ok(p.kind==='detail'?{...detail(p.id),read_at:late?'late-old-observation':read}:{node_id:p.id,quota_bytes:late?'111111111111111':'222222222222222',node_usage_mode:'sum_in_out'}));
 await act(async()=>pending.slice(0,-2).forEach(p=>respond(p,true)));assert.doesNotMatch(text(),/late-old-observation|111111111111111|93 B/);
 await act(async()=>respond(pending.slice(-2).find(p=>p.kind==='quota'),false));assert.match(text(),/222222222222222 B/);assert.match(text(),/正在读取已保存流量/);assert.doesNotMatch(text(),/93 B/);
 await act(async()=>respond(pending.slice(-2).find(p=>p.kind==='detail'),false));assert.match(text(),/93 B/);
 await show(b);await show(a);assert.doesNotMatch(text(),/222222222222222|93 B/);
 await act(async()=>renderer.unmount());renderer=null;await act(async()=>pending.forEach(p=>respond(p,true)));
 console.log('Dashboard traffic/quota PASS: public REST/component four scopes, exact integers/times/units/order, zero/null/empty/section/read failures and independent recovery, GET only, source/Node ABA/manual/timer/unmount isolation');
} finally {globalThis.fetch=originalFetch;if(renderer)await act(async()=>renderer.unmount());await vite.close();}
