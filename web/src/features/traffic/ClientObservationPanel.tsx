import { useEffect, useRef, useState } from 'react';
import { useApiClient, type ApiError } from '../../api';
import type { ClientObservation, ObservedClientB } from '../../api/types';
import { EmptyState, ErrorBlock, Spinner } from '../../components';

function BValue({ value, reason }: { value: ObservedClientB | null; reason: string | null }) {
  return value ? <span>{value.eligible ? 'Allow' : 'Deny'} · reason: {value.reason || '(empty)'} · expiry: {value.expires_at ?? 'No expiry'}</span>
    : <span>Unknown · {reason}</span>;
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
  return <section className="panel" aria-label="Client B observation">
    <div className="draft-actions"><h2>Client B observation · {clientId}</h2>
      <button type="button" disabled={loading} onClick={refresh}>Refresh B observation</button></div>
    <p>节点值来自最近持久历史观察；相同或不同仅比较这些值，不能确认当前在线、同步或执行。</p>
    {loading ? <Spinner label="Reading B observation…" /> : null}
    {error ? <><ErrorBlock error={error} title="B observation read failed" /><pre>{JSON.stringify({ code: error.code, request_id: error.requestId }, null, 2)}</pre></> : null}
    {data ? <>
      <h3>Center current B</h3>
      <BValue value={data.center_b.value} reason={data.center_b.unknown_reason} />
      <p className="mono">Center read_at: {data.center_b.read_at}</p>
      <h3>Current Bindings · last persisted Node B</h3>
      {data.nodes.length === 0 ? <EmptyState>No current Bindings</EmptyState> : data.nodes.map(n => <article key={n.node_id}>
        <h4>{n.node_alias} · {n.node_id}</h4><p>Binding: {n.binding_enabled ? 'enabled' : 'disabled'}</p>
        <BValue value={n.value} reason={n.unknown_reason} />
        <dl className="kv"><dt>Node observed_at</dt><dd className="mono">{n.observed_at ?? 'Unknown'}</dd>
          <dt>Controller received_at</dt><dd className="mono">{n.received_at ?? 'Unknown'}</dd>
          <dt>Node read_at</dt><dd className="mono">{n.read_at}</dd><dt>Comparison</dt><dd>{n.comparison}</dd></dl>
      </article>)}
    </> : null}
  </section>;
}
