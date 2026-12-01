// @ts-nocheck -- executed by the repository's Vite SSR/component test harness.
import assert from 'node:assert/strict';
import React from 'react';
import { act, create } from 'react-test-renderer';
import { ApiProvider } from '../api/context';
import { unavailableApiClient } from '../api/unavailableApiClient';
import { restApiClient } from '../api/restApiClient';
import { DashboardPage } from './DashboardPage';

async function checkSavedSelectionTask(renderer, tick, click, button) {
  const nodeId = 'race-node';
  const selection = { node_id: nodeId, inbound_id: 'entry-race', client_id: 'client-race',
    advertised: { host: 'old.example', port: 5443 }, tls: { server_name: '' } };
  const saved = { ...selection, advertised: { host: 'saved.example', port: 5443 } };
  const record = (selection, version) => ({ selection, version, result: null, attempt_at: null,
    next_due: '2026-11-28T12:50:00Z' });
  const card = { node_id: nodeId, alias: 'Race node', management: { state: 'ready', observed_at: null },
    candidates: [{ inbound_id: 'entry-race', label: 'Race ingress', client_ids: ['client-race'] }] };
  const taskId = '5c41d7e1fdcd409d905870c460883d08';
  const task = { id: taskId, kind: 'node.probe', node_id: nodeId, status: 'queued', phase: 'queued',
    progress: 0, payload: {}, created_at: '2026-11-28T12:40:00Z', updated_at: '2026-11-28T12:40:00Z' };
  const response = (data, status = 200) => new Response(JSON.stringify({ ok: true, data, request_id: 'race' }), { status });
  const directory = '/api/v1/dashboard/nodes';
  const selections = `/api/v1/nodes/${nodeId}/probe-selections`;
  const probe = `/api/v1/nodes/${nodeId}/probe`;
  const href = `/tasks?task_id=${taskId}`;
  const savedRecords = [record(saved, 'v2')];
  const writes = [];
  let records = [record(selection, 'v1')];
  let deferRead = false, resolveRead, resolvePost;
  const originalFetch = globalThis.fetch;
  globalThis.fetch = async (url, init) => {
    if (init.method !== 'GET') writes.push([init.method, url, init.body]);
    if (url === directory) {
      if (deferRead) return new Promise(resolve => { resolveRead = resolve; });
      return response([{ ...card, selections: records }]);
    }
    if (url === selections && init.method === 'PUT') return response(savedRecords);
    if (url === probe && init.method === 'POST') return new Promise(resolve => { resolvePost = resolve; });
    return new Response('{}', { status: 503 });
  };
  try {
    await act(async () => renderer.update(<ApiProvider client={restApiClient}><DashboardPage /></ApiProvider>));
    await act(async () => tick());
    await click('设置代理检查');
    const host = renderer.root.findByProps({ value: 'old.example' });
    await act(async () => host.props.onChange({ target: { value: 'saved.example' } }));
    deferRead = true;
    await click('保存监测设置');
    assert.ok(resolveRead, 'the directory read triggered by Save is waiting');
    await click('立即检查所选连接');
    assert.deepEqual(writes, [['PUT', selections, JSON.stringify({ selections: [saved] })], ['POST', probe, undefined]]);
    assert.equal(button('立即检查所选连接').props.disabled, true);
    records = savedRecords;
    deferRead = false;
    await act(async () => resolveRead(response([{ ...card, selections: records }])));
    await act(async () => resolvePost(response(task, 202)));
    assert.equal(renderer.root.findAllByProps({ href }).length, 1, 'the same saved version keeps the original POST Task');
    await act(async () => tick());
    assert.equal(renderer.root.findAllByProps({ href }).length, 1, 'periodic reads of that version keep the displayed link');

    records = [record({ ...selection, advertised: { host: 'later.example', port: 5443 } }, 'v3')];
    await act(async () => tick());
    assert.equal(renderer.root.findAllByProps({ href }).length, 0, 'a later selection change clears the old link');
    await click('立即检查所选连接');
    records = [];
    await act(async () => tick());
    const staleId = '8327a3a451d54d9fb85cca0bb043d94d';
    await act(async () => resolvePost(response({ ...task, id: staleId }, 202)));
    assert.equal(renderer.root.findAllByProps({ href: `/tasks?task_id=${staleId}` }).length, 0,
      'a late acceptance for a superseded selection stays isolated');
    console.log('Dashboard save/probe race PASS: new saved version, exact 202 Task link, same-version reads and later selection isolation');
  } finally { globalThis.fetch = originalFetch; }
}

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
    const entry = renderer.root.findByProps({ 'aria-label': '入口 one' });
    assert.equal(entry.findAllByType('span').find(span => span.props.className?.startsWith('pill ')).children.join(''), label, reason);
    const rawReason = entry.findByType('code');
    assert.equal(rawReason.parent.children.filter(child => typeof child === 'string').join(''), explanation ? `${explanation} · ` : '', reason);
    assert.equal(rawReason.children.join(''), reason);
    assert.ok(text().includes(observed) && text().includes(due), reason);
    if (result.revision_id) assert.ok(text().includes(result.revision_id), reason);
    assert.doesNotMatch(text(), /等待读取样本/);
  }
  assert.equal(posts, 1);
  assert.equal(puts, 0);
  console.log('Dashboard probe behavior PASS: diagnostic labels and original codes, independent cards, 30s GET only, explicit selection/cancel, late source isolation');

  // #2302: exercise the Dashboard through the original REST client, with only
  // the HTTP response boundary supplied by fresh, independent fixtures.
  const originalFetch = globalThis.fetch;
  try {
    const nodeId = 'probe-2302';
    const first = { node_id: nodeId, inbound_id: 'entry-a', client_id: 'client-a',
      advertised: { host: 'a.example', port: 5443 }, tls: { server_name: 'a.example', reality_short_id: '', pin_sha256: 'a'.repeat(64) } };
    const stale = { node_id: nodeId, inbound_id: 'entry-b-deleted', client_id: 'client-b',
      advertised: { host: 'b.example', port: 2443 }, tls: { server_name: 'b.example' } };
    const last = { node_id: nodeId, inbound_id: 'entry-c', client_id: 'client-c',
      advertised: { host: 'c.example', port: 8443 }, tls: { server_name: 'c.example', reality_short_id: 'a1b2' } };
    const records = [first, stale, last].map((selection, i) => ({ ...record, selection, version: `probe-2302-${i}` }));
    let savedCard = { ...card, node_id: nodeId, selections: records, candidates: [
      { inbound_id: last.inbound_id, label: 'Last', client_ids: [last.client_id] },
      { inbound_id: first.inbound_id, label: 'First', client_ids: [first.client_id] },
    ] };
    const writes = [];
    const path = `/api/v1/nodes/${nodeId}/probe-selections`;
    let acceptedRecords = null, cardReads = 0;
    const response = (status, body) => new Response(JSON.stringify({ request_id: 'probe-2302-response', ...body }), { status });
    globalThis.fetch = async (url, init) => {
      if (init.method !== 'GET') writes.push({ url, method: init.method, body: init.body && JSON.parse(init.body) });
      if (url === '/api/v1/dashboard/nodes' && init.method === 'GET') {
        cardReads++;
        return response(200, { ok: true, data: [savedCard] });
      }
      if (url === path && init.method === 'PUT') {
        if (acceptedRecords === null) return response(400, { ok: false, error: { code: 'INVALID_ARGUMENT', message: 'select an existing inbound and bound client' } });
        savedCard = { ...savedCard, selections: acceptedRecords };
        return response(200, { ok: true, data: savedCard.selections });
      }
      return response(503, { ok: false, error: { code: 'UNAVAILABLE', message: 'observation unavailable' } });
    };
    const put = selections => ({ url: path, method: 'PUT', body: { selections } });
    const labelText = label => label.children.filter(child => typeof child === 'string').join('');
    const staleCheckbox = () => {
      const label = renderer.root.findAllByType('label').find(item => labelText(item).includes(stale.inbound_id));
      assert.ok(label, '已保存但离开当前草稿的入口必须有显式取消控件');
      assert.match(labelText(label), /已保存.*不在当前草稿.*取消勾选.*保存后停止监测/);
      const checkbox = label.findByProps({ type: 'checkbox' });
      assert.equal(checkbox.props.checked, true);
      return checkbox;
    };
    const uncheckStale = async () => act(async () => staleCheckbox().props.onChange({ target: { checked: false } }));
    const save = async () => {
      assert.equal(button('保存监测设置').props.disabled, false);
      await click('保存监测设置');
    };
    await act(async () => renderer.update(<ApiProvider client={restApiClient}><DashboardPage /></ApiProvider>));
    assert.match(text(), /entry-b-deleted/);
    await click('设置代理检查');
    staleCheckbox();
    const beforeRefresh = cardReads;
    await act(async () => timers[0].fn());
    assert.equal(cardReads, beforeRefresh + 1);
    await uncheckStale();
    await click('取消');
    assert.deepEqual(writes, []);
    await click('设置代理检查');
    staleCheckbox();
    // Untouched stale selection is not silently dropped; the original Save
    // still sends every stored value and surfaces the HTTP rejection.
    await save();
    assert.deepEqual(writes, [put([first, stale, last])]);
    assert.match(text(), /select an existing inbound and bound client/);
    await uncheckStale();
    assert.equal(writes.length, 1);
    acceptedRecords = [records[0], records[2]];
    const beforeSave = cardReads;
    await save();
    assert.deepEqual(writes, [put([first, stale, last]), put([first, last])]);
    assert.ok(cardReads > beforeSave);
    assert.ok(button('设置代理检查'));
    assert.doesNotMatch(text(), /entry-b-deleted/);

    // A separate GET fixture has only the stale saved selection left.
    savedCard = { ...savedCard, candidates: [], selections: [records[1]] };
    await act(async () => timers[0].fn());
    await click('设置代理检查');
    await uncheckStale();
    assert.equal(writes.length, 2);
    acceptedRecords = [];
    await save();
    assert.deepEqual(writes, [put([first, stale, last]), put([first, last]), put([])]);
    assert.ok(button('设置代理检查'));
    assert.doesNotMatch(text(), /entry-b-deleted/);
    console.log('Dashboard stale probe selection PASS: explicit deselection, cancel/refresh GET-only, exact retained order and values, original PUT rejection, empty replacement');
  } finally { globalThis.fetch = originalFetch; }
  await checkSavedSelectionTask(renderer, timers[0].fn, click, button);
 } finally {if(renderer)await act(async()=>renderer.unmount());globalThis.setInterval=original;}
}
