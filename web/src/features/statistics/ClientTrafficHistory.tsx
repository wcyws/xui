import {useEffect, useRef, useState, type FormEvent} from 'react';
import {useApiClient} from '../../api/context';
import type {ClientTrafficHistory as History, ClientTrafficHistoryQuery} from '../../api';
import type {ApiError} from '../../api/errors';

type Query = Omit<ClientTrafficHistoryQuery, 'cursor'>;
type State = {generation: number; query: Query; data: History | null; error: ApiError | null; loading: boolean; pages: {readAt: string; count: number}[]};

export function ClientTrafficHistory() {
 const api = useApiClient();
 const [from, setFrom] = useState(''), [to, setTo] = useState(''), [limit, setLimit] = useState('200');
 const [clientId, setClientId] = useState('');
 const generation = useRef(0);
 const identity = useRef({api, from, to, limit});
 if (identity.current.api !== api || identity.current.from !== from || identity.current.to !== to || identity.current.limit !== limit) {
  generation.current++; identity.current = {api, from, to, limit};
 }
 const [state, setState] = useState<State | null>(null);
 useEffect(() => () => {generation.current++;}, []);
 const current = state?.generation === generation.current ? state : null;
 function invalidate() {generation.current++; setState(null); setClientId('');}
 async function load(query: Query, cursor?: string) {
  const token = ++generation.current;
  const previous = cursor ? current?.data ?? null : null;
  const pages = cursor ? current?.pages ?? [] : [];
  if (!cursor) setClientId('');
  setState({generation: token, query, data: previous, error: null, loading: true, pages});
  const result = await api.getClientTrafficHistory({...query, ...(cursor ? {cursor} : {})});
  if (token !== generation.current) return;
  if (!result.ok) {setState({generation: token, query, data: previous, error: result.error, loading: false, pages}); return;}
  setState({generation: token, query, data: previous ? {...result.value, items: [...previous.items, ...result.value.items]} : result.value, error: null, loading: false, pages: [...pages, {readAt: result.value.read_at, count: result.value.items.length}]});
 }
 function submit(e: FormEvent) {e.preventDefault(); void load({from, to, limit: Number(limit)});}
 const data = current?.data;
 const candidates = [...new Set(data?.items.map(i => i.client_id) ?? [])].sort();
 const selected = candidates.includes(clientId) ? clientId : '';
 const rows = selected ? data?.items.filter(i => i.client_id === selected) ?? [] : [];
 const totals = {uplink: 0n, downlink: 0n};
 const clients = new Map<string, {uplink: bigint; downlink: bigint}>();
 const nodes = new Map<string, {uplink: bigint; downlink: bigint}>();
 for (const item of data?.items ?? []) {
  const up = BigInt(item.uplink_delta), down = BigInt(item.downlink_delta);
  totals.uplink += up; totals.downlink += down;
  for (const [groups, id] of [[clients, item.client_id], [nodes, item.node_id]] as const) {
   const sum = groups.get(id) ?? {uplink: 0n, downlink: 0n};
   sum.uplink += up; sum.downlink += down; groups.set(id, sum);
  }
 }
 const incomplete = !!data?.next_cursor || !!current?.loading || !!current?.error;
 const coverage = incomplete ? '已加载小计、未读完' : '本范围、本次记录上界内全部已记录中央 B 入账合计/分组';
 const uplink = rows.reduce((sum, i) => sum + BigInt(i.uplink_delta), 0n);
 const downlink = rows.reduce((sum, i) => sum + BigInt(i.downlink_delta), 0n);
 return <section aria-label="全局用户 B 中央入账历史" className="panel client-traffic-history">
  <h2>全局用户 B 中央入账历史</h2>
  <p>独立查询全部 Client 的中央正入账记录，无需选择 Node。UTC [from,to) 右端不含；received_at 是原 F11 中央接收时间，source_updated_at 是来源行时间，read_at 仅本页读完成。</p>
  <p>仅含启用后实际记录的正新增，启用前不可恢复；不补零点。晚到用量按中央接收范围查询，不是 Node 发生期消费或当前 B cycle；读完记录也不证明未上报节点已追平、当前在线或限制已执行。</p>
  <form onSubmit={submit} className="statistics-query" aria-label="B 入账历史查询">
   <label>B from (UTC RFC3339)<input aria-label="B from" required value={from} onChange={e => {invalidate(); setFrom(e.target.value);}} placeholder="2026-10-16T00:00:00Z"/></label>
   <label>B to (UTC RFC3339，右端不含)<input aria-label="B to" required value={to} onChange={e => {invalidate(); setTo(e.target.value);}} placeholder="2026-10-17T00:00:00Z"/></label>
   <label>B 每批记录数<input aria-label="B 每批记录数" type="number" min="1" max="500" required value={limit} onChange={e => {invalidate(); setLimit(e.target.value);}}/></label>
   <button type="submit">查询 B 入账历史</button>
  </form>
  {!current ? <p>输入独立范围后显式查询；候选只从已加载页发现，不是当前或全量用户清单。</p> : <>
   <p>完整范围 [{data?.from ?? current.query.from}, {data?.to ?? current.query.to})；每批 {current.query.limit} 条。</p>
   <button onClick={() => void load(current.query)}>重读 B 当前范围</button>
   {current.loading && <p role="status">正在读取 B 入账历史…</p>}
   {current.error && <><p>{data ? 'B 续读失败；保留已加载事实及 cursor，本次记录上界尚未读完。' : 'B 入账历史读取失败。'}</p><p role="alert">{current.error.code ?? current.error.cause}：{current.error.message} {current.error.requestId ? `request_id=${current.error.requestId}` : ''}</p></>}
   {data && <>
    <p>本库 history_migration_at：{data.history_migration_at}（UTC 秒精度迁移记录，不是 writer 精确启用或首笔时间）。本页 read_at：{data.read_at}</p>
    <p>已加载全体事件 {data.items.length} 条；首个接收时间：{data.items[0]?.received_at ?? '—'}；最后接收时间：{data.items.at(-1)?.received_at ?? '—'}；{incomplete ? '还有记录，尚未读完' : '已读完本次记录上界'}。</p>
    <p>已加载页覆盖：{current.pages.map((page, index) => `第 ${index + 1} 页 ${page.count} 条，read_at ${page.readAt}`).join('；')}。</p>
    {data.items.length === 0 ? <p>此范围没有已记录的正新增；不表示实际没有流量，也不判断当前 Client 是否存在。</p> : <>
     <section aria-label="中央 B 入账总览">
      <h3>{coverage}</h3>
      <p>同一查询的已加载原事件，每事件在每种视图恰计一次；按原 ID 字符串升序显示全部组，不是人数或当前身份清单。</p>
      <p aria-label="全体中央 B 合计">全体：上传 {totals.uplink.toString()} B，下载 {totals.downlink.toString()} B。</p>
      {([[clients, '按原 ClientID 分组', 'client_id'], [nodes, '按来源 NodeID 分组', 'node_id']] as const).map(([groups, caption, field]) => <div className="statistics-table" key={field}><table>
       <caption>{caption}（B）— {coverage}</caption>
       <thead><tr><th>{field}</th><th>上传 (B)</th><th>下载 (B)</th></tr></thead>
       <tbody>{[...groups.keys()].sort().map(id => <tr key={id}><td>{id}</td><td>{groups.get(id)!.uplink.toString()}</td><td>{groups.get(id)!.downlink.toString()}</td></tr>)}</tbody>
      </table></div>)}
      <p>来源 Node 分组仅为这些中央 B 入账的来源贡献，不是 Node A、接口总流量、服务商账单或 Node 实际发生期消费。</p>
     </section>
     <label>已加载页发现的 Client（{candidates.length} 个原 ID）<select aria-label="已加载页发现的 Client" value={selected} onChange={e => setClientId(e.target.value)}><option value="">请选择 ClientID</option>{candidates.map(id => <option key={id} value={id}>{id}</option>)}</select></label>
     {!selected ? <p>请选择已加载页发现的原 ClientID；后页可发现新 ID。</p> : <>
      <p>{incomplete ? '已加载入账增量小计' : '本范围、本次记录上界内的已记录入账增量合计'}：Client {selected}，上传 {uplink.toString()} B，下载 {downlink.toString()} B。</p>
      <div className="statistics-table"><table><caption>所选 Client 跨 Node 精确入账增量（B）与来源时间</caption><thead><tr>{['event_id','client_id','node_id','uplink_delta (B)','downlink_delta (B)','source','source_updated_at (UTC)','received_at (UTC)'].map(h => <th key={h}>{h}</th>)}</tr></thead><tbody>
       {rows.map(i => <tr key={i.event_id}><td>{i.event_id}</td><td>{i.client_id}</td><td>{i.node_id}</td><td>{i.uplink_delta}</td><td>{i.downlink_delta}</td><td>{i.source}</td><td>{i.source_updated_at}</td><td>{i.received_at}</td></tr>)}
      </tbody></table></div>
     </>}
    </>}
    {data.next_cursor && <button disabled={current.loading} onClick={() => void load(current.query, data.next_cursor!)}>{current.error ? '重试 B 继续加载' : '继续加载 B'}</button>}
   </>}
  </>}
 </section>;
}
