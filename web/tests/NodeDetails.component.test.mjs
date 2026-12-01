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

 const observedAt = '2026-10-02T01:02:03.123456789Z';
 const receivedAt = '2026-10-02T01:02:14.987654321Z';
 const readAt = '2026-10-03T04:05:06.654321987Z';
 const section = (value, error = null) => ({ value, error, duration_ns: '9007199254740995' });
 const observation = {
  node_id: 'C', received_at: receivedAt, request_id: 'saved-observation', schema_version: 'snapshot.xui/v1',
  system: section({}), xray: section({}), running_config: section({ running_revision_id: 'different-running-row' }),
  traffic: section({ node_id: 'C', source: 'persisted_node_counters', node: null, clients: [], inbounds: [], outbounds: [] }),
  certificates: section([]),
 };
 const unconfirmed = {
  node_id: 'C', revision_id: '', core_type: '', core_version: '', observed_at: observedAt,
  confirmed: false, reason: 'window_invalid', limits: null,
 };
 const confirmed = {
  ...unconfirmed, confirmed: true, reason: '', revision_id: 'saved-confirmed-revision', core_type: 'xray', core_version: '26.7.28',
  limits: {
   node_usage_mode: 'sum_in_out', node_quota_bytes: '9223372036854775807', node_cycle_usage: '9007199254741217',
   client_eligibilities: [{ client_id: 'saved-client', eligible: false, reason: 'disabled', expires_at: null }],
   decisions: [{ scope: { type: 'node', id: 'C' }, allowed: true, reason: '' }],
  },
 };
 renderer = undefined;
 await show(a, 'C');
 const latest = () => pending.at(-1);
 const settle = value => act(async () => latest().resolve({ ok: true, value: { node: node('C'), observation: value, read_at: readAt } }));
 const reread = async () => {
  const count = pending.length;
  await act(async () => button('重读已保存观察').props.onClick());
  assert.equal(pending.length, count + 1);
  assert.equal(latest().id, 'C');
 };
 const runtime = () => renderer.root.findByProps({ 'aria-label': '采集时运行确认' });
 const toText = entry => typeof entry === 'string' ? entry : entry.children.map(toText).join('');
 await settle(null);
 assert.match(toText(runtime()), /中心没有该节点的完整观察/);
 await reread();
 await settle({ ...observation, runtime_confirmation: null });
 assert.match(toText(runtime()), /缺少运行确认段/);
 await reread();
 await settle({ ...observation, runtime_confirmation: section(null, 'section_failed') });
 assert.match(toText(runtime()), /段采集失败：section_failed/);
 assert.doesNotMatch(toText(runtime()), /采集时已确认|采集时未确认/);
 await reread();
 await settle({ ...observation, runtime_confirmation: section(null) });
 assert.match(toText(runtime()), /运行确认段没有值/);
 assert.doesNotMatch(toText(runtime()), /采集时已确认|采集时未确认/);
 await reread();
 await settle({ ...observation, runtime_confirmation: section(unconfirmed) });
 const fields = () => Object.fromEntries(runtime().findByProps({ className: 'kv' }).findAllByType('dt').map((term, index) => [toText(term), toText(term.parent.findAllByType('dd')[index])]));
 assert.deepEqual(fields(), { '节点确认结果': '采集时未确认', '采集时刻（UTC）': observedAt, '运行修订': '未取得', '原因': '运行窗口已失效（window_invalid）' });
 assert.doesNotMatch(toText(runtime()), /different-running-row/);
 await reread();
 await settle({ ...observation, runtime_confirmation: section(confirmed) });
 assert.deepEqual(fields(), { '节点确认结果': '采集时已确认', '采集时刻（UTC）': observedAt, '运行修订': 'saved-confirmed-revision', '原因': '—' });
 const originalFields = toText(runtime().findByType('details'));
 for (const original of ['node_idC', 'revision_idsaved-confirmed-revision', 'core_typexray', 'core_version26.7.28', `observed_at${observedAt}`, 'confirmedtrue', '9223372036854775807', '9007199254741217', 'saved-client', 'disabled', 'allowedtrue']) {
  assert.ok(originalFields.includes(original), `missing saved field ${original}`);
 }
 assert.equal(runtime().findByType('time').props.dateTime, observedAt);
 assert.match(text(), new RegExp(`中心最近收到时间：.*${receivedAt}`));
 assert.match(text(), new RegExp(`本次中心读取完成时间：.*${readAt}`));
 assert.match(text(), /different-running-row/);
 assert.doesNotMatch(toText(runtime()), /different-running-row/);
 console.log('NodeDetails saved observation: distinct availability, confirmed false/true, exact UTC and original fields PASS');
}finally{if(renderer)renderer.unmount();await vite.close();}
