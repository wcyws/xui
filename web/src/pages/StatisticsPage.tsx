import { ClientTrafficHistory } from '../features/statistics/ClientTrafficHistory';
import { NodeScopeHistory } from '../features/statistics/NodeScopeHistory';
import { NodeResourceHistory } from '../features/statistics/NodeResourceHistory';
import { useEffect, useRef, useState, type FormEvent } from 'react';
import { useApiClient } from '../api/context';
import type { NodeSummary, NodeTrafficHistory, NodeTrafficHistoryQuery, NodeQuotaPolicy } from '../api';
import type { ApiError, Result } from '../api/errors';
import { PageHeader } from '../components';
import { TrafficHistoryChart } from '../features/statistics/NodeTrafficHistory';

type Source = object;
type Query = Omit<NodeTrafficHistoryQuery, 'cursor'> & { nodeId: string };
type HistoryState = { source: Source; query: Query; data: NodeTrafficHistory | null; error: ApiError | null; loading: boolean };
const modeNames: Record<string, string> = {sum_in_out: '双向合计', max_in_out: '双向较大值', outbound_only: '仅出站'};
function ReadError({ error }: { error: ApiError }) { return <p role="alert">{error.code ?? error.cause}：{error.message} {error.requestId ? `request_id=${error.requestId}` : ''}</p>; }

export function StatisticsPage() {
 const api = useApiClient();
 // A fresh object per source transition also isolates A → B → A before effects.
 const sourceRef = useRef({api, token: {} as Source});
 const generation = useRef(0);
 if (sourceRef.current.api !== api) { sourceRef.current = {api, token: {}}; generation.current++; }
 const source = sourceRef.current.token;
 const [list, setList] = useState<{source: Source; result: Result<NodeSummary[]>} | null>(null);
 const [listRetry, setListRetry] = useState(0);
 const [nodeId, setNodeId] = useState('');
 const [from, setFrom] = useState('');
 const [to, setTo] = useState('');
 const [limit, setLimit] = useState('200');
 const [history, setHistory] = useState<HistoryState | null>(null);
 const [modeRetry, setModeRetry] = useState(0);
 const [mode, setMode] = useState<{source: Source; nodeId: string; result: Result<NodeQuotaPolicy>} | null>(null);
 useEffect(() => {
  let live = true;
  setList(null);
  api.listNodes().then(result => { if (live) setList({source, result}); });
  return () => { live = false; };
 }, [api, source, listRetry]);
 useEffect(() => () => { generation.current++; }, []);
 const nodes = list?.source === source && list.result.ok ? list.result.value : null;
 const selected = nodes?.find(n => n.id === nodeId);
 useEffect(() => {
  let live = true;
  setMode(null);
  if (selected) api.getNodeQuota(selected.id).then(result => { if (live) setMode({source, nodeId: selected.id, result}); });
  return () => {live = false;};
 }, [api, source, selected?.id, modeRetry]);
 const current = history?.source === source && selected && history.query.nodeId === nodeId ? history : null;
 const currentMode = mode?.source === source && selected && mode.nodeId === nodeId ? mode : null;
 function invalidate() { generation.current++; setHistory(null); }
 function changeNode(value: string) { invalidate(); setMode(null); setNodeId(value); }
 async function load(query: Query, cursor?: string) {
  const token = ++generation.current;
  const previous = cursor ? current?.data ?? null : null;
  setHistory({source, query, data: previous, error: null, loading: true});
  const result = await api.getNodeTrafficHistory(query.nodeId, {from: query.from, to: query.to, limit: query.limit, ...(cursor ? {cursor} : {})});
  if (token !== generation.current || sourceRef.current.token !== source) return;
  if (!result.ok) { setHistory({source, query, data: previous, error: result.error, loading: false}); return; }
  setHistory({source, query, data: previous ? {...result.value, items: [...previous.items, ...result.value.items]} : result.value, error: null, loading: false});
 }
 function submit(event: FormEvent) {
  event.preventDefault();
  if (selected) void load({nodeId, from, to, limit: Number(limit)});
 }
 const data = current?.data;
 return <div className="page statistics-page">
  <PageHeader title="Statistics" subtitle="Node 接收观察历史" />
  <p>中心接收观察时间不是 Node 采样时间；行 updated_at 不是统一快照时间。结果时间为 UTC，输入需带时区；范围 [from, to) 右端不含。</p>
  <p>三项原累计 / cycle 用量不是区间消费或速率；cycle 下降不解释为某次 reset。当前 mode 不回算历史，不据历史点判断当前在线、ready 或施限。</p>
  {!nodes && list?.source === source && !list.result.ok ? <><ReadError error={list.result.error} /><button onClick={() => {invalidate(); setListRetry(n => n+1);}}>重读 Node 列表</button></> : null}
  {!nodes && !(list?.source === source) ? <p>正在读取 Node 列表…</p> : null}
  {nodes?.length === 0 ? <p>尚无 Node。</p> : null}
  <form onSubmit={submit} className="statistics-query">
   <label>Node<select aria-label="Node" value={selected ? nodeId : ''} onChange={e => changeNode(e.target.value)}><option value="">请选择 Node</option>{nodes?.map(n => <option key={n.id} value={n.id}>{n.alias} ({n.id})</option>)}</select></label>
   <label>from (UTC RFC3339)<input aria-label="from" required placeholder="2026-10-16T00:00:00Z" value={from} onChange={e => {invalidate(); setFrom(e.target.value);}} /></label>
   <label>to (UTC RFC3339，右端不含)<input aria-label="to" required placeholder="2026-10-17T00:00:00Z" value={to} onChange={e => {invalidate(); setTo(e.target.value);}} /></label>
   <label>每批点数<input aria-label="每批点数" type="number" min="1" max="500" required value={limit} onChange={e => {invalidate(); setLimit(e.target.value);}} /></label>
   <button type="submit" disabled={!selected}>查询历史</button>
  </form>
  <section aria-label="中心当前 mode" className="panel">
   <h2>中心当前保存设置；历史点当时 mode 未记录</h2>
   {!selected ? <p>请选择 Node。</p> : !currentMode ? <p>正在读取当前 mode…</p> : currentMode.result.ok ? <p>{modeNames[currentMode.result.value.node_usage_mode]} ({currentMode.result.value.node_usage_mode})</p> : <>{currentMode.result.error.code === 'NOT_FOUND' ? <p>当前策略未配置（404）。</p> : <p>当前 mode 读取失败。</p>}<ReadError error={currentMode.result.error} /></>}
   <button disabled={!selected} onClick={() => setModeRetry(n => n+1)}>重读当前 mode</button>
  </section>
  <section aria-label="Node 接收观察历史" className="panel">
   <h2>历史观察</h2>
   {!current ? <p>选择 Node 和时间范围后显式查询；本页面只读中心记录。</p> : <>
    <p>所查范围 [{data?.from ?? current.query.from}, {data?.to ?? current.query.to})，Node {current.query.nodeId}，每批 {current.query.limit} 点。</p>
    <button onClick={() => void load(current.query)}>重读当前范围</button>
    {current.loading ? <p role="status">正在读取历史…</p> : null}
    {current.error ? <><p>{data ? '续读失败；保留已加载点，本次快照尚未读完。' : '历史读取失败。'}</p><ReadError error={current.error} /></> : null}
    {data ? <>
     <p>本次页读取完成 read_at：{data.read_at}</p>
     <p>已加载 {data.items.length} 点；首个接收时间：{data.items[0]?.received_at ?? '—'}；最后接收时间：{data.items[data.items.length-1]?.received_at ?? '—'}；{data.next_cursor ? '还有记录' : '已读完本次快照'}。</p>
     {data.items.length === 0 ? <p>此范围没有接收观察记录；未补零。</p> : <>
      <TrafficHistoryChart data={data} />
      <div className="statistics-table"><table><caption>精确原始计量（B）与逐行时间</caption><thead><tr>{['sample_id','source','state','received_at (UTC)','inbound_total (B)','outbound_total (B)','cycle_usage (B)','row updated_at (UTC)'].map(h => <th key={h}>{h}</th>)}</tr></thead><tbody>
       {data.items.map(item => <tr key={item.sample_id}><td>{item.sample_id}</td><td>{item.source ?? '—'}</td><td>{item.state}</td><td>{item.received_at}</td><td>{item.node?.inbound_total ?? '—'}</td><td>{item.node?.outbound_total ?? '—'}</td><td>{item.node?.cycle_usage ?? '—'}</td><td>{item.node?.updated_at ?? '—'}</td></tr>)}
      </tbody></table></div>
      <p>available：可用原值（含真实 0）；traffic_error：流量段失败；source_mismatch：来源不可消费；node_missing：来源合法但缺 Node 行。</p>
     </>}
     {data.next_cursor ? <button disabled={current.loading} onClick={() => void load(current.query, data.next_cursor!)}>{current.error ? '重试继续加载' : '继续加载'}</button> : null}
    </> : null}
   </>}
  </section>
  <ClientTrafficHistory />
  <NodeResourceHistory nodeId={selected?.id ?? null} />
  <NodeScopeHistory nodeId={selected?.id ?? null} />
 </div>;
}
