/**
 * Dashboard page skeleton. Consumes the dashboard summary + task list from the
 * ApiClient boundary and renders counts plus a list of recent tasks using the
 * shared presentation components.
 */

import { Link } from 'react-router-dom';
import { useDashboardSummary, useTasks } from '../hooks/useApiData';
import { ErrorBlock, PageHeader, Spinner, TaskCard } from '../components';

function StatCard({ label, value, tone = 'neutral' }: { label: string; value: number | string; tone?: string }) {
  return (
    <div className={`stat-card stat-card--${tone}`}>
      <div className="stat-card__value">{value}</div>
      <div className="stat-card__label">{label}</div>
    </div>
  );
}

export function DashboardPage() {
  const summary = useDashboardSummary();
  const tasks = useTasks();

  return (
    <div className="page">
      <PageHeader
        title="Dashboard"
        subtitle="Fleet overview and recent activity (mock data)"
      />

      {summary.loading ? <Spinner label="Loading summary…" /> : null}
      {summary.error ? (
        <ErrorBlock error={summary.error} title="Failed to load summary" />
      ) : null}
      {summary.data ? (
        <section className="stat-grid" aria-label="Fleet summary">
          <StatCard label="Nodes online" value={`${summary.data.nodeOnline}/${summary.data.nodeTotal}`} tone="good" />
          <StatCard label="Degraded" value={summary.data.nodeDegraded} tone={summary.data.nodeDegraded ? 'warn' : 'neutral'} />
          <StatCard label="Offline" value={summary.data.nodeOffline} tone={summary.data.nodeOffline ? 'bad' : 'neutral'} />
          <StatCard label="Inbounds" value={summary.data.inboundTotal} />
          <StatCard label="Running tasks" value={summary.data.runningTasks} tone={summary.data.runningTasks ? 'warn' : 'neutral'} />
          <StatCard label="Recent failures" value={summary.data.recentFailures} tone={summary.data.recentFailures ? 'bad' : 'neutral'} />
        </section>
      ) : null}

      <section className="panel" aria-label="Recent tasks">
        <div className="panel__head">
          <h2>Recent tasks</h2>
          <Link className="panel__link" to="/nodes">View nodes &rarr;</Link>
        </div>
        {tasks.loading ? <Spinner label="Loading tasks…" /> : null}
        {tasks.error ? <ErrorBlock error={tasks.error} title="Failed to load tasks" /> : null}
        {tasks.data ? (
          <div className="task-grid">
            {tasks.data.map((task) => (
              <TaskCard key={task.id} task={task} />
            ))}
          </div>
        ) : null}
      </section>
    </div>
  );
}
