// @ts-nocheck -- executed by the repository's Vite SSR/component test harness.
import assert from 'node:assert/strict';
import React from 'react';
import { act, create } from 'react-test-renderer';
import { ApiProvider } from '../api/context';
import { unavailableApiClient } from '../api/unavailableApiClient';
import { DashboardPage } from './DashboardPage';

export async function runDashboardProbeTests() {
 const ok=value=>({ok:true,value});
 const card={node_id:'node',alias:'Two ingresses',management:{state:'ready',observed_at:'2026-10-16T00:00:00Z'},candidates:[{inbound_id:'one',label:'First',client_ids:['existing']},{inbound_id:'two',label:'Second',client_ids:['existing']}],selections:[]};
 let reads=0,posts=0,puts=0,resolvePost;const timers=[];
 const original=setInterval;globalThis.setInterval=(fn,ms)=>{timers.push({fn,ms});return 1;};
 const client={...unavailableApiClient,getNodeQuota:id=>unavailableApiClient.getNodeQuota(id),getDashboardSummary:async()=>({ok:false,error:{code:'UNAVAILABLE',message:'summary missing'}}),getNodeDetail:id=>unavailableApiClient.getNodeDetail(id),getNodeHealthCards:async()=>{reads++;return ok([structuredClone(card)]);},putProbeSelections:async(_id,s)=>{puts++;assert.equal(s[0].client_id,'existing');return ok([]);},probeNode:()=>{posts++;return new Promise(resolve=>resolvePost=resolve);}};
 let renderer;
 try {
  await act(async()=>{renderer=create(<ApiProvider client={client}><DashboardPage/></ApiProvider>);});
  const text=()=>JSON.stringify(renderer.toJSON());
  const button=label=>renderer.root.findAllByType('button').find(x=>x.children.join('')===label);
  const click=async label=>act(async()=>{button(label).props.onClick();});
  assert.match(text(),/Two ingresses/);assert.match(text(),/未选择/);assert.equal(posts,0);assert.equal(puts,0);
  assert.equal(timers[0].ms,30000);await act(async()=>timers[0].fn());assert.equal(reads,2);assert.equal(posts,0);
  await click('设置代理检查');
  const check=renderer.root.findAllByType('input').find(x=>x.props.type==='checkbox');
  await act(async()=>check.props.onChange({target:{checked:true}}));
  const select=renderer.root.findByType('select');assert.equal(select.props.value,'');assert.equal(button('保存监测设置').props.disabled,true);
  await click('取消');assert.equal(puts,0);
  await click('立即检查所选连接');assert.equal(posts,1);
  const next={...client,getNodeHealthCards:async()=>ok([{...card,alias:'New source'}])};
  await act(async()=>renderer.update(<ApiProvider client={next}><DashboardPage/></ApiProvider>));
  await act(async()=>resolvePost(ok({id:'old-task',kind:'node.probe',status:'queued',phase:'queued'})));
  assert.match(text(),/New source/);assert.doesNotMatch(text(),/old-task/);

  const attempt = '2026-11-24T17:39:00Z';
  const observed = '2026-11-24T17:39:06Z';
  const due = '2026-11-24T17:49:00Z';
  const selection = { node_id: card.node_id, inbound_id: 'one', client_id: 'existing',
    advertised: { host: 'edge.example', port: 443 }, tls: { server_name: '' } };
  const record = { selection, version: 'stored-selection', next_due: due, attempt_at: attempt, result: null };
  let result = null;
  const withResult = { ...client, getNodeHealthCards: async () => ok([{ ...card, selections: [{ ...record, result }] }]) };
  await act(async () => renderer.update(<ApiProvider client={withResult}><DashboardPage /></ApiProvider>));
  assert.match(text(), /等待读取样本/);
  assert.match(text(), /未选择，尚未检查/);
  for (const [state, reason, label, explanation] of [
    ['unavailable', 'source_timeout', '不可用', '读取节点运行状态超时'],
    ['unavailable', 'source_cancelled', '不可用', '已取消读取节点运行状态'],
    ['unavailable', 'source_unavailable', '不可用', '检查来源不可用'],
    ['unavailable', 'runtime_unknown', '不可用', '节点运行状态尚未确认'],
    ['unavailable', 'official_client_unavailable', '不可用', '官方检查客户端不可用'],
    ['unavailable', 'local_listener_unavailable', '不可用', '本地监听不可用'],
    ['unavailable', 'client_config_unavailable', '不可用', '检查客户端配置不可用'],
    ['unavailable', 'client_start_failed', '不可用', '客户端启动失败'],
    ['unavailable', 'client_start_timeout', '不可用', '等待客户端就绪超时'],
    ['unavailable', 'check_cancelled', '不可用', '检查已取消'],
    ['unavailable', 'local_proxy_unavailable', '不可用', '本地代理不可用'],
    ['success', 'http_204', '成功', '收到 HTTP 204 响应'],
    ['failed', 'proxy_https_request_failed', '失败', '代理 HTTPS 请求失败'],
    ['failed', 'target_http_503', '失败', '目标返回 HTTP 503'],
    ['blocked', 'center_client_quota_exhausted', '已阻止', '中心客户端额度 B 已用尽'],
    ['blocked', 'runtime_client_ineligible', '已阻止', '节点端客户端额度 B 不可用'],
    ['blocked', 'runtime_client_blocked', '已阻止', '节点端客户端访问受限'],
    ['unavailable', 'no_applied_revision', '不可用', '尚无已应用的修订版本'],
    ['stale', 'http_204', '已过期', '收到 HTTP 204 响应'],
    ['unavailable', 'future_diagnostic', '不可用', ''],
    ['unavailable', 'constructor', '不可用', ''],
  ]) {
    result = { ...selection, selection_version: record.version, attempt_at: attempt, observed_at: observed,
      revision_id: reason === 'no_applied_revision' ? '' : 'stored-applied-revision', vantage: 'controller', state, reason };
    await act(async () => timers[0].fn());
    const row = renderer.root.findAllByType('p').find(p => p.children.some(child => typeof child === 'string' && child.includes('代理：')));
    assert.ok(row, reason);
    assert.equal(row.findByType('strong').children.join(''), label, reason);
    const rowText = row.children.filter(child => typeof child === 'string').join('');
    if (explanation) assert.ok(rowText.includes(explanation), reason);
    else assert.equal(rowText, '代理：  · ', reason);
    assert.equal(row.findByType('code').children.join(''), reason);
    assert.ok(text().includes(observed) && text().includes(due), reason);
    if (result.revision_id) assert.ok(text().includes(result.revision_id), reason);
    assert.doesNotMatch(text(), /等待读取样本/);
  }
  assert.equal(posts, 1);
  assert.equal(puts, 0);
  console.log('Dashboard probe behavior PASS: diagnostic labels and original codes, independent cards, 30s GET only, explicit selection/cancel, late source isolation');
 } finally {if(renderer)await act(async()=>renderer.unmount());globalThis.setInterval=original;}
}
