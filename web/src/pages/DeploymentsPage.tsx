/**
 * Deployments page. Read-only task history from the ApiClient boundary: each
 * task shows its target, overall state, phases/progress, and logs. Revision /
 * push / rollback actions are deferred until their real APIs exist.
 */

import { useTasks } from '../hooks/useApiData';
import { ErrorBlock, EmptyState, Logs, PageHeader, Spinner, TaskCard } from '../components';

export function DeploymentsPage() {
  const { loading, error, data } = useTasks();

  return (
    <div className="page">
      <PageHeader
        title="Deployments"
        subtitle="Deployment task history (mock data)"
      />

      {loading ? <Spinner label="Loading deployments…" /> : null}
      {error ? <ErrorBlock error={error} title="Failed to load deployments" /> : null}

      {data && data.length === 0 ? (
        <EmptyState>No deployment tasks recorded.</EmptyState>
      ) : null}

      {data && data.length > 0
        ? data.map((task) => (
            <section className="panel" key={task.id} aria-label={`Deployment task ${task.id}`}>
              <TaskCard task={task} />
              <Logs logs={task.logs} />
            </section>
          ))
        : null}
    </div>
  );
}
