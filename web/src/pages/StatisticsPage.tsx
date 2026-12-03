// Adapts the RouterButton and single content area from 1Panel host/monitor/index.vue
// and components/router-button/index.vue (e7ef3574). Copyright 1Panel contributors.
// GPL-3.0, see ../LICENSE.1panel.
import { useEffect, useRef, useState, type FormEvent } from 'react';
import { Link, useSearchParams } from 'react-router-dom';
import { useApiClient } from '../api/context';
import type { NodeSummary, NodeTrafficHistory, NodeTrafficHistoryQuery, NodeQuotaPolicy } from '../api';
import type { ApiError, Result } from '../api/errors';
import { PageHeader } from '../components';
import { ClientTrafficHistory } from '../features/statistics/ClientTrafficHistory';
import { NodeResourceHistory } from '../features/statistics/NodeResourceHistory';
import { NodeScopeHistory } from '../features/statistics/NodeScopeHistory';
import { TrafficHistoryChart } from '../features/statistics/NodeTrafficHistory';

type Query = Omit<NodeTrafficHistoryQuery, 'cursor'> & { nodeId: string };
type HistoryState = { generation: number; query: Query; data: NodeTrafficHistory | null; error: ApiError | null; loading: boolean };
const views = [
  ['', '节点用量'],
  ['resources', '系统与内核'],
  ['scopes', '节点明细'],
  ['clients', '全局用户入账'],
] as const;
const modeNames: Record<string, string> = { sum_in_out: '双向合计', max_in_out: '双向较大值', outbound_only: '仅出站' };
const stateNames = {
  available: '已采集',
  traffic_error: '流量采集失败',
  source_mismatch: '计量来源不符',
  node_missing: '缺少节点计量行',
};
const trafficColumns = ['记录编号', '来源', '采集状态', '中心接收时间', '累计入站（B）', '累计出站（B）', '本周期用量（B）', '计量行更新时间'];

function ReadError({ error }: { error: ApiError }) {
  return <p role="alert">{error.code ?? error.cause}：{error.message} {error.requestId ? `request_id=${error.requestId}` : ''}</p>;
}

function pickerValue(value: string) {
  return /^\d{4}-\d{2}-\d{2}T\d{2}:\d{2}:\d{2}Z$/.test(value) ? value.slice(0, -1) : '';
}

function readPickerTime(value: string) {
  return value ? `${value}${value.length === 16 ? ':00' : ''}Z` : '';
}

function TrafficRows({ data }: { data: NodeTrafficHistory }) {
  return <div className="statistics-table statistics-traffic-table">
    <table role="table">
      <caption>节点计量原值</caption>
      <thead role="rowgroup"><tr role="row">{trafficColumns.map(label => <th role="columnheader" scope="col" key={label}>{label}</th>)}</tr></thead>
      <tbody role="rowgroup">
        {data.items.map(item => <tr role="row" key={item.sample_id}>
          {[
            item.sample_id,
            item.source ?? '—',
            <span>{stateNames[item.state]}<small className="node-list__secondary">{item.state}</small></span>,
            item.received_at,
            item.node?.inbound_total ?? '—',
            item.node?.outbound_total ?? '—',
            item.node?.cycle_usage ?? '—',
            item.node?.updated_at ?? '—',
          ].map((value, index) => <td role="cell" data-label={trafficColumns[index]} key={trafficColumns[index]}>{value}</td>)}
        </tr>)}
      </tbody>
    </table>
  </div>;
}

export function StatisticsPage() {
  const api = useApiClient();
  const [params, setParams] = useSearchParams();
  const nodeId = params.get('node_id') ?? '';
  const view = views.find(([key]) => key === params.get('view'))?.[0] ?? '';
  // A fresh object per source transition isolates A → B → A before effects.
  const sourceRef = useRef({ api, token: {} });
  if (sourceRef.current.api !== api) sourceRef.current = { api, token: {} };
  const source = sourceRef.current.token;
  const [list, setList] = useState<{ source: object; result: Result<NodeSummary[]> } | null>(null);
  const [listRetry, setListRetry] = useState(0);
  const [from, setFrom] = useState('');
  const [to, setTo] = useState('');
  const [limit, setLimit] = useState('200');
  const [precise, setPrecise] = useState(false);
  const [history, setHistory] = useState<HistoryState | null>(null);
  const [modeRetry, setModeRetry] = useState(0);
  const generation = useRef(0);
  useEffect(() => {
    let live = true;
    setList(null);
    api.listNodes().then(result => { if (live) setList({ source, result }); });
    return () => { live = false; };
  }, [api, source, listRetry]);
  useEffect(() => () => { generation.current++; }, []);

  const nodes = list?.source === source && list.result.ok ? list.result.value : null;
  const selected = nodes?.find(node => node.id === nodeId);
  const selectedId = selected?.id;
  const targetRef = useRef({ source, nodeId: selectedId });
  if (targetRef.current.source !== source || targetRef.current.nodeId !== selectedId) {
    targetRef.current = { source, nodeId: selectedId };
    generation.current++;
  }
  const target = targetRef.current;
  const [mode, setMode] = useState<{ target: typeof target; result: Result<NodeQuotaPolicy> } | null>(null);
  useEffect(() => {
    let live = true;
    setMode(null);
    if (target.nodeId) api.getNodeQuota(target.nodeId).then(result => { if (live) setMode({ target, result }); });
    return () => { live = false; };
  }, [api, target, modeRetry]);

  const current = history?.generation === generation.current && selected ? history : null;
  const currentMode = mode?.target === target ? mode.result : null;
  function invalidate() { generation.current++; setHistory(null); }
  function changeNode(value: string) {
    invalidate();
    const next = new URLSearchParams(params);
    if (value) next.set('node_id', value);
    else next.delete('node_id');
    setParams(next);
  }
  function changeTime(setTime: (value: string) => void, value: string) {
    invalidate();
    setTime(precise ? value : readPickerTime(value));
  }
  async function load(query: Query, cursor?: string) {
    const request = ++generation.current;
    const previous = cursor ? current?.data ?? null : null;
    setHistory({ generation: request, query, data: previous, error: null, loading: true });
    const result = await api.getNodeTrafficHistory(query.nodeId, { from: query.from, to: query.to, limit: query.limit, ...(cursor ? { cursor } : {}) });
    if (request !== generation.current) return;
    if (!result.ok) {
      setHistory({ generation: request, query, data: previous, error: result.error, loading: false });
      return;
    }
    setHistory({ generation: request, query, data: previous ? { ...result.value, items: [...previous.items, ...result.value.items] } : result.value, error: null, loading: false });
  }
  function submit(event: FormEvent) {
    event.preventDefault();
    if (selected) void load({ nodeId: selected.id, from, to, limit: Number(limit) });
  }
  const data = current?.data;
  const nextCursor = data?.next_cursor;
  const canUsePicker = [from, to].every(value => !value || pickerValue(value));

  return <div className="page statistics-page">
    <PageHeader title="用量统计" actions={<Link to="/dashboard">返回运行总览</Link>} />
    <nav className="statistics-nav" aria-label="用量分项">
      {views.map(([key, label]) => {
        const next = new URLSearchParams(params);
        if (key) next.set('view', key);
        else next.delete('view');
        return <Link key={key} to={{ search: next.toString() }} aria-current={view === key ? 'page' : undefined}>{label}</Link>;
      })}
    </nav>
    {view !== 'clients' && <section className="panel statistics-target" aria-label="查询节点">
      <label>查询节点
        <select aria-label="节点" value={selected?.id ?? ''} onChange={event => changeNode(event.target.value)}>
          <option value="">请选择节点</option>
          {nodes?.map(node => <option key={node.id} value={node.id}>{node.alias} · {node.host}:{node.sshPort}</option>)}
        </select>
      </label>
      {selected && <p className="muted mono">SSH {selected.host}:{selected.sshPort}</p>}
      {list?.source === source && !list.result.ok && <div><ReadError error={list.result.error} /><button type="button" onClick={() => { invalidate(); setListRetry(value => value + 1); }}>重读节点列表</button></div>}
      {list?.source !== source && <p role="status">正在读取节点列表…</p>}
      {nodes?.length === 0 && <p>尚无节点。</p>}
      {nodes && nodeId && !selected && <p role="status">此链接的节点已不在清单中，请选择要查询的节点。</p>}
    </section>}
    <div hidden={view !== ''}>
      <section className="panel statistics-traffic" aria-label="节点接收用量历史">
        <div className="panel__head">
          <h2>按时段查用量</h2>
          <button type="button" aria-pressed={precise} disabled={precise && !canUsePicker} onClick={() => setPrecise(value => !value)}>精确输入时间</button>
        </div>
        <p className="muted">按中心接收时间查询，包含起始时间，结束时间不含。</p>
        <form onSubmit={submit} className="statistics-query" aria-label="节点用量查询">
          <label>起始时间（UTC）
            <input aria-label="起始时间" type={precise ? 'text' : 'datetime-local'} step="1" required placeholder="2026-10-16T00:00:00Z"
              value={precise ? from : pickerValue(from)} onChange={event => changeTime(setFrom, event.target.value)} />
          </label>
          <label>结束时间（UTC）
            <input aria-label="结束时间" type={precise ? 'text' : 'datetime-local'} step="1" required placeholder="2026-10-17T00:00:00Z"
              value={precise ? to : pickerValue(to)} onChange={event => changeTime(setTo, event.target.value)} />
          </label>
          <label>每批点数<input aria-label="每批点数" type="number" min="1" max="500" required value={limit} onChange={event => { invalidate(); setLimit(event.target.value); }} /></label>
          <button className="button-primary" type="submit" disabled={!selected}>查询历史</button>
        </form>
        {precise && <p className="muted">时间格式为 RFC3339，例如 2026-10-16T08:00:00+08:00，支持小数秒。日期选择器采用 UTC 整秒。</p>}
        {current && <>
          <div className="panel__head statistics-result"><h3>接收记录</h3><button type="button" onClick={() => void load(current.query)}>重读当前范围</button></div>
          <p>接收范围（UTC） <time>{data?.from ?? current.query.from}</time> 至 <time>{data?.to ?? current.query.to}</time>（结束不含）</p>
          {current.loading && <p role="status">正在读取历史…</p>}
          {current.error && <><p>{data ? '续读失败；保留已加载点，本次快照尚未读完。' : '历史读取失败。'}</p><ReadError error={current.error} /></>}
          {data && <>
            <p>已加载 {data.items.length} 点 · {data.next_cursor ? '还有记录' : '已读完本次快照'}</p>
            {data.items.length === 0 ? <p>此时段没有接收记录。节点可能尚未采集。</p> : <TrafficRows data={data} />}
            {nextCursor && <button className="statistics-more" type="button" disabled={current.loading}
              onClick={() => void load(current.query, nextCursor)}>{current.error ? '重试继续加载' : '继续加载'}</button>}
            <details>
              <summary>接收时间与趋势</summary>
              <p>首个接收时间 {data.items[0]?.received_at ?? '—'} · 最后接收时间 {data.items.at(-1)?.received_at ?? '—'}</p>
              <p>本页读取时间（read_at） {data.read_at}</p>
              {data.items.length > 0 && <TrafficHistoryChart data={data} />}
            </details>
          </>}
        </>}
        <details>
          <summary>时间与计量说明</summary>
          {selected && <p>节点 ID <code>{selected.id}</code></p>}
          <p>中心接收时间用于筛选，计量行更新时间来自节点原记录。页面保留原累计入站、累计出站和本周期字节数。区间消费、速率、重置和当前运行状态无法由这些记录确定。</p>
          <p>可用计量保留真实 0。缺少节点计量行、来源不符和流量采集失败的接收点不显示数值。</p>
        </details>
        <details aria-label="中心当前模式">
          <summary>中心当前计量模式</summary>
          <p>历史点当时的模式未记录。</p>
          {!selected ? <p>请选择节点。</p> : !currentMode ? <p>正在读取当前模式…</p> : currentMode.ok
            ? <p>{modeNames[currentMode.value.node_usage_mode]} ({currentMode.value.node_usage_mode})</p>
            : <><p>{currentMode.error.code === 'NOT_FOUND' ? '当前策略未配置（404）。' : '当前模式读取失败。'}</p><ReadError error={currentMode.error} /></>}
          <button type="button" disabled={!selected} onClick={() => setModeRetry(value => value + 1)}>重读当前模式</button>
        </details>
      </section>
    </div>
    {/* Preserve each form and its loaded pages while showing one section at a time. */}
    <div hidden={view !== 'resources'}><NodeResourceHistory nodeId={selectedId ?? null} /></div>
    <div hidden={view !== 'scopes'}><NodeScopeHistory nodeId={selectedId ?? null} /></div>
    <div hidden={view !== 'clients'}><ClientTrafficHistory /></div>
  </div>;
}
