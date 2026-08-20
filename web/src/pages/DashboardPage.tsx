/**
 * Dashboard page. It renders only the readiness, provenance, and freshness
 * fields proven by the Dashboard summary REST contract.
 */

import { ErrorBlock, PageHeader, Pill, Spinner } from '../components';
import { useDashboardSummary } from '../hooks/useApiData';

export function DashboardPage() {
  const summary = useDashboardSummary();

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
    </div>
  );
}
