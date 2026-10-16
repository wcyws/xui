import { useEffect, useRef, useState } from 'react';
import { useApiClient } from '../api';
import type { NodeHealthCard, TaskRecord } from '../api/types';
import { ProbeSelections } from '../components/ProbeSelections';
import { NodeResources } from '../features/dashboard/NodeResources';
/**
 * Dashboard summary, per-Node management/proxy checks, and recently saved
 * system/Xray/traffic observations and central A settings through existing REST contracts.
 */

import { ErrorBlock, PageHeader, Pill, Spinner } from '../components';
import { useDashboardSummary } from '../hooks/useApiData';

export function DashboardPage() {
  const [refreshKey, refresh] = useState(0);
  useEffect(() => { const timer = setInterval(() => refresh(v => v + 1), 30000); return () => clearInterval(timer); }, []);
  const summary = useDashboardSummary(refreshKey);

  return (
    <div className="page">
      <PageHeader
        title="Dashboard"
        subtitle="Readiness, provenance, and freshness"
      />

      {summary.loading ? <Spinner label="Loading dashboard…" /> : null}
      {summary.error ? (
        <ErrorBlock error={summary.error} title="Dashboard unavailable" />
      ) : null}
      {summary.data ? (
        <section className="panel" aria-label="Dashboard summary">
          <div className="panel__head">
            <h2>Readiness</h2>
            <Pill tone={summary.data.state === 'ready' ? 'good' : 'warn'}>
              {summary.data.state === 'ready' ? 'Ready' : 'Not ready'}
            </Pill>
          </div>
          <dl className="kv">
            <dt>Generated at</dt>
            <dd>{summary.data.generatedAt}</dd>
            <dt>Source</dt>
            <dd className="mono">{summary.data.source.kind}</dd>
            <dt>Observed at</dt>
            <dd>{summary.data.source.observedAt}</dd>
          </dl>
        </section>
      ) : null}
      <HealthCards refreshKey={refreshKey} onRefresh={() => refresh(v => v + 1)} />
    </div>
  );
}

function HealthCards({ refreshKey, onRefresh }: { refreshKey: number; onRefresh: () => void }) {
  const client = useApiClient();
  const source = useRef({ client, generation: 0 });
  if (source.current.client !== client) source.current = { client, generation: source.current.generation + 1 };
  const generation = source.current.generation;
  const [state, setState] = useState<{ generation: number; cards: NodeHealthCard[]; error: string } | null>(null);
  useEffect(() => {
    let active = true;
    void client.getNodeHealthCards().then(result => {
      if (active && source.current.generation === generation) setState({ generation, cards: result.ok ? result.value : [], error: result.ok ? '' : result.error.message });
    });
    return () => { active = false; };
  }, [client, generation, refreshKey]);
  if (!state || state.generation !== generation) return <p>Loading node health…</p>;
  return <section aria-label="Node health">
    <h2>Management health and proxy checks</h2>
    <p>Proxy results cover only each selected ingress and user, from this Controller to https://www.google.com/generate_204. A failed request does not identify a Node configuration fault.</p>
    {state.error && <p role="alert">{state.error}</p>}
    {state.cards.map(card => <HealthCard key={card.node_id} card={card} refreshKey={refreshKey} onRefresh={onRefresh} />)}
  </section>;
}
function HealthCard({ card, refreshKey, onRefresh }: { card: NodeHealthCard; refreshKey: number; onRefresh: () => void }) {
  const client = useApiClient();
  const [pending, setPending] = useState(false);
  const [task, setTask] = useState<TaskRecord | null>(null);
  const [error, setError] = useState('');
  const token = useRef(0);
  useEffect(() => () => { token.current++; }, [client, card.node_id]);
  const selectionVersion = card.selections.map(s => s.version).join(',');
  useEffect(() => { token.current++; setTask(null); setError(''); setPending(false); }, [selectionVersion]);
  useEffect(() => {
    if (!task || (task.status !== 'queued' && task.status !== 'running')) return;
    let active = true;
    const timer = setTimeout(() => {
      void client.getTaskRecord(task.id).then(result => {
        if (!active) return;
        if (!result.ok) { setError(result.error.message); return; }
        setTask(result.value);
        if (result.value.status !== 'queued' && result.value.status !== 'running') onRefresh();
      });
    }, 1000);
    return () => { active = false; clearTimeout(timer); };
  }, [client, task, onRefresh]);
  async function probe() {
    const current = ++token.current; setPending(true); setError('');
    const result = await client.probeNode(card.node_id);
    if (current !== token.current) return;
    setPending(false);
    if (result.ok) setTask(result.value); else setError(result.error.message);
  }
  return <article className="panel" aria-label={`Node ${card.alias}`}>
    <h3>{card.alias} <small>{card.node_id}</small></h3>
    <p>Management: <strong>{card.management.state}</strong> · Observed {card.management.observed_at ?? 'unavailable'}</p>
    <NodeResources nodeId={card.node_id} refreshKey={refreshKey} />
    {card.candidates.length === 0 && <p>No saved ingresses configured.</p>}
    {card.candidates.map(candidate => {
      const record = card.selections.find(s => s.selection.inbound_id === candidate.inbound_id);
      const result = record?.result;
      return <div key={candidate.inbound_id}>
        <h4>{candidate.label} ({candidate.inbound_id})</h4>
        {!record ? <p>Not selected — not checked</p> : <>
          <p>User {record.selection.client_id} · {record.selection.advertised.host}:{record.selection.advertised.port}</p>
          <p>Proxy: <strong>{result?.state ?? 'not checked'}</strong> · {result?.reason ?? 'Awaiting sample'}</p>
          <p>Observed {result?.observed_at ?? '—'} · Source revision {result?.revision_id || 'unavailable'} · Next automatic check {record.next_due}</p>
        </>}
      </div>;
    })}
    {card.selections.filter(s => !card.candidates.some(c => c.inbound_id === s.selection.inbound_id)).map(s => <p key={s.version}>Saved ingress {s.selection.inbound_id} no longer in current Draft: {s.result?.state ?? 'not checked'}</p>)}
    <ProbeSelections card={card} onSaved={() => { token.current++; setTask(null); onRefresh(); }} />
    <button type="button" disabled={pending || task?.status === 'queued' || task?.status === 'running'} onClick={() => void probe()}>Check selected connections now</button>
    {task && <p>Task <a href={`/tasks?task=${encodeURIComponent(task.id)}`}>{task.id}</a>: {task.status} / {task.phase}</p>}
    {error && <p role="alert">{error}</p>}
  </article>;
}
