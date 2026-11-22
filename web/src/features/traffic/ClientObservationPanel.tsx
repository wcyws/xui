import { useEffect, useRef, useState } from 'react';
import { useApiClient, type ApiError } from '../../api';
import type { ClientObservation, ObservedClientB } from '../../api/types';
import { EmptyState, ErrorBlock, Spinner } from '../../components';

function BValue({ value, reason }: { value: ObservedClientB | null; reason: string | null }) {
  return value ? <span>{value.eligible ? '允许' : '禁止'} · 原因： {value.reason || '（空）'} · 到期时间： {value.expires_at ?? '永不过期'}</span>
    : <span>未知 · {reason}</span>;
}

export function ClientObservationPanel({ clientId }: { clientId: string }) {
  const api = useApiClient();
  const request = useRef(0);
  const [data, setData] = useState<ClientObservation | null>(null);
  const [loading, setLoading] = useState(true);
  const [error, setError] = useState<ApiError | null>(null);
  async function refresh() {
    const token = ++request.current;
    setData(null); setError(null); setLoading(true);
    const result = await api.getClientObservation(clientId);
    if (token !== request.current) return;
    if (result.ok) setData(result.value); else setError(result.error);
    setLoading(false);
  }
  useEffect(() => { void refresh(); return () => { request.current++; }; }, [api, clientId]);
  return <section className="panel" aria-label="客户端额度 B 观测">
    <div className="draft-actions"><h2>客户端额度 B 观测 · {clientId}</h2>
      <button type="button" disabled={loading} onClick={refresh}>刷新额度 B 观测</button></div>
    <p>节点值来自最近持久历史观察；相同或不同仅比较这些值，不能确认当前在线、同步或执行。</p>
    {loading ? <Spinner label="正在读取额度 B 观测…" /> : null}
    {error ? <><ErrorBlock error={error} title="额度 B 观测读取失败" /><pre>{JSON.stringify({ code: error.code, request_id: error.requestId }, null, 2)}</pre></> : null}
    {data ? <>
      <h3>中心当前额度 B</h3>
      <BValue value={data.center_b.value} reason={data.center_b.unknown_reason} />
      <p className="mono">中心读取时间： {data.center_b.read_at}</p>
      <h3>当前绑定 · 节点最近保存的额度 B</h3>
      {data.nodes.length === 0 ? <EmptyState>暂无绑定</EmptyState> : data.nodes.map(n => <article key={n.node_id}>
        <h4>{n.node_alias} · {n.node_id}</h4><p>绑定： {n.binding_enabled ? '启用' : '停用'}</p>
        <BValue value={n.value} reason={n.unknown_reason} />
        <dl className="kv"><dt>节点观测时间</dt><dd className="mono">{n.observed_at ?? '未知'}</dd>
          <dt>中心接收时间</dt><dd className="mono">{n.received_at ?? '未知'}</dd>
          <dt>节点读取时间</dt><dd className="mono">{n.read_at}</dd><dt>比较</dt><dd>{n.comparison}</dd></dl>
      </article>)}
    </> : null}
  </section>;
}
