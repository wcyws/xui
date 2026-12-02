import {useEffect, useRef, useState, type FormEvent} from 'react';
import {useApiClient} from '../../api/context';
import type {HistoryScope, NodeScopeHistory as History, NodeScopeHistoryQuery, NodeScopeHistoryItem} from '../../api';
import type {ApiError} from '../../api/errors';
import {NodeScopeHistoryChart} from './NodeScopeHistoryChart';

type Query = NodeScopeHistoryQuery & {nodeId: string};
type State = {generation: number; query: Query; data: History | null; error: ApiError | null; loading: boolean};
const scopeNames: Record<HistoryScope, string> = { client: '客户端', inbound: '入站', outbound: '出站' };
function itemState(item: NodeScopeHistoryItem, scopeId: string) {
 if (item.state === 'traffic_error') return 'traffic_error：流量段失败';
 if (item.state === 'source_mismatch') return 'source_mismatch：来源不可消费';
 if (item.state === 'scope_unavailable') return 'scope_unavailable：该范围数组不可用（null）';
 if (!scopeId) return item.rows?.length === 0 ? '成功空数组：本点该范围没有行；请选择 scope_id' : '请选择 scope_id';
 if (!item.rows?.some(r => r.scope_id === scopeId)) return '该接收点缺少所选 scope_id 行' + (item.rows?.length === 0 ? '；成功空数组：本点该范围没有行' : '');
 return 'available：原行可用（含真实 0）';
}
export function NodeScopeHistory({nodeId}: {nodeId: string | null}) {
 const api = useApiClient();
 const [scope, setScope] = useState<HistoryScope>('client');
 const [from, setFrom] = useState(''), [to, setTo] = useState(''), [limit, setLimit] = useState('200');
 const [scopeId, setScopeId] = useState('');
 const generation = useRef(0);
 const identity = useRef({api, nodeId, scope, from, to, limit});
 if (identity.current.api !== api || identity.current.nodeId !== nodeId || identity.current.scope !== scope || identity.current.from !== from || identity.current.to !== to || identity.current.limit !== limit) {
  generation.current++; identity.current = {api, nodeId, scope, from, to, limit};
 }
 const [state, setState] = useState<State | null>(null);
 useEffect(() => () => {generation.current++;}, []);
 const current = state?.generation === generation.current ? state : null;
 function invalidate() {generation.current++; setState(null); setScopeId('');}
 async function load(query: Query, cursor?: string) {
  const token = ++generation.current;
  const previous = cursor ? current?.data ?? null : null;
  if (!cursor) setScopeId('');
  setState({generation: token, query, data: previous, error: null, loading: true});
  const result = await api.getNodeScopeHistory(query.nodeId, {scope: query.scope, from: query.from, to: query.to, limit: query.limit, ...(cursor ? {cursor} : {})});
  if (token !== generation.current) return;
  if (!result.ok) {setState({generation: token, query, data: previous, error: result.error, loading: false}); return;}
  setState({generation: token, query, data: previous ? {...result.value, items: [...previous.items, ...result.value.items]} : result.value, error: null, loading: false});
 }
 function submit(e: FormEvent) {e.preventDefault(); if (nodeId) void load({nodeId, scope, from, to, limit: Number(limit)});}
 const data = current?.data;
 const candidates = [...new Set(data?.items.flatMap(i => i.state === 'available' ? i.rows?.map(r => r.scope_id) ?? [] : []) ?? [])];
 const selected = candidates.includes(scopeId) ? scopeId : '';
 return <section aria-label="节点范围接收观察历史" className="panel scope-history">
  <h2>查询节点明细</h2>
  <p className="muted">按中心接收时间筛选所选节点，结束时间不含。</p>
  <form onSubmit={submit} className="statistics-query" aria-label="范围历史查询">
   <label>明细维度<select aria-label="范围" value={scope} onChange={e => {invalidate(); setScope(e.target.value as HistoryScope);}}>{(['client','inbound','outbound'] as const).map(s => <option key={s} value={s}>{scopeNames[s]}</option>)}</select></label>
   <label>范围起始时间（UTC RFC3339）<input aria-label="范围起始时间" required value={from} onChange={e => {invalidate(); setFrom(e.target.value);}} placeholder="2026-10-16T00:00:00Z"/></label>
   <label>范围结束时间（UTC RFC3339，右端不含）<input aria-label="范围结束时间" required value={to} onChange={e => {invalidate(); setTo(e.target.value);}} placeholder="2026-10-17T00:00:00Z"/></label>
   <label>范围每批点数<input aria-label="范围每批点数" type="number" min="1" max="500" required value={limit} onChange={e => {invalidate(); setLimit(e.target.value);}}/></label>
   <button className="button-primary" type="submit" disabled={!nodeId}>查询明细历史</button>
  </form>
  {current && <>
   <p>所查范围 {current.query.scope}；节点 {current.query.nodeId}；完整范围 [{data?.from ?? current.query.from}, {data?.to ?? current.query.to})；每批 {current.query.limit} 点。</p>
   <button onClick={() => void load(current.query)}>重读范围当前范围</button>
   {current.loading && <p role="status">正在读取范围历史…</p>}
   {current.error && <><p>{data ? '范围续读失败；已加载事实和 cursor 保留，本次快照尚未读完。' : '范围历史读取失败。'}</p><p role="alert">{current.error.code ?? current.error.cause}：{current.error.message} {current.error.requestId ? `request_id=${current.error.requestId}` : ''}</p></>}
   {data && <>
    <p>本次页读取完成 read_at：{data.read_at}</p>
    <p>已加载 {data.items.length} 个接收点；首个接收时间：{data.items[0]?.received_at ?? '—'}；最后接收时间：{data.items.at(-1)?.received_at ?? '—'}；{data.next_cursor ? '还有记录' : '已读完本次快照'}。</p>
    {data.items.length === 0 ? <p>此范围没有范围接收记录（含尚未采集节点）；未补零。</p> : <>
     <label>已加载页发现的对象（{candidates.length} 个原 scope_id）<select aria-label="已加载页发现的对象" value={selected} onChange={e => setScopeId(e.target.value)}><option value="">请选择 scope_id</option>{candidates.map(id => <option key={id} value={id}>{id}</option>)}</select></label>
     {!selected ? <p>请选择已加载页发现的 scope_id；候选仅来自已加载 available rows，后页可发现新对象。</p> : <NodeScopeHistoryChart data={data} scopeId={selected}/>}
     <div className="statistics-table"><table><caption>所选原 scope_id 的精确计量（B）与每个接收点状态</caption><thead><tr>{['sample_id','接收时间（UTC）','source','state','所选 scope_id','上行总量（B）','下行总量（B）','周期用量（B）','记录更新时间（UTC）'].map(h => <th key={h}>{h}</th>)}</tr></thead><tbody>
      {data.items.map(item => {
       const row = item.state === 'available' ? item.rows?.find(r => r.scope_id === selected) : null;
       return <tr key={item.sample_id}><td>{item.sample_id}</td><td>{item.received_at}</td><td>{item.source ?? '—'}</td><td>{itemState(item, selected)}</td><td>{selected || '—'}</td><td>{row?.uplink_total ?? '—'}</td><td>{row?.downlink_total ?? '—'}</td><td>{row?.cycle_usage ?? '—'}</td><td>{row?.updated_at ?? '—'}</td></tr>;
      })}
     </tbody></table></div>
    </>}
    {data.next_cursor && <button disabled={current.loading} onClick={() => void load(current.query, data.next_cursor!)}>{current.error ? '重试范围继续加载' : '继续加载范围'}</button>}
   </>}
  </>}
  <details><summary>明细与计量说明</summary>
   <p>received_at 是中心接收时间，updated_at 来自节点原计量行，read_at 是本页读取完成时间。</p>
   <p>客户端显示节点本地周期用量，中央 B 入账请查看全局用户入账。入站和出站显示原累计与周期计量。缺行不补零，历史保留当时的原 ID，不按当前绑定筛选。原计量无法推算区间消费、速率、账单、余额、人数或当前运行和施限状态。</p>
  </details>
 </section>;
}
