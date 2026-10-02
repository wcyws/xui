/**
 * Explicit saved-configuration Push and manual exact-ID Task reads, alongside
 * the existing rich task history. Revision/compile/rollback remain deferred.
 */

import { Fragment, useState } from 'react';
import { useApiClient, type ApiError, type TaskRecord } from '../api';
import { useNodes, useTasks } from '../hooks/useApiData';
import { ErrorBlock, EmptyState, Logs, PageHeader, Spinner, TaskCard } from '../components';

function RequestError({ error, title }: { error: ApiError; title: string }) {
  return (
    <div>
      <ErrorBlock error={error} title={title} />
      <dl className="kv">
        {error.code ? <><dt>code</dt><dd>{error.code}</dd></> : null}
        {error.requestId ? <><dt>request_id</dt><dd>{error.requestId}</dd></> : null}
        {error.details !== undefined ? (
          <><dt>details</dt><dd><pre>{JSON.stringify(error.details, null, 2)}</pre></dd></>
        ) : null}
      </dl>
    </div>
  );
}

function SavedConfigPush() {
  const client = useApiClient();
  const nodes = useNodes();
  const [selectedNodeId, setSelectedNodeId] = useState('');
  const [task, setTask] = useState<TaskRecord | null>(null);
  const [hasRefreshed, setHasRefreshed] = useState(false);
  const [busy, setBusy] = useState<'push' | 'refresh' | null>(null);
  const [pushError, setPushError] = useState<ApiError | null>(null);
  const [refreshError, setRefreshError] = useState<ApiError | null>(null);
  const selectedNode = nodes.data?.find((node) => node.id === selectedNodeId);

  async function push() {
    if (!selectedNode || busy) return;
    setBusy('push');
    setPushError(null);
    const result = await client.pushNodeConfig(selectedNode.id);
    if (result.ok) {
      setTask(result.value);
      setHasRefreshed(false);
      setRefreshError(null);
    } else {
      setPushError(result.error);
    }
    setBusy(null);
  }

  async function refresh() {
    if (!task || busy) return;
    setBusy('refresh');
    setRefreshError(null);
    const result = await client.getTaskRecord(task.id);
    if (result.ok) {
      setTask(result.value);
      setHasRefreshed(true);
    } else {
      setRefreshError(result.error);
    }
    setBusy(null);
  }

  return (
    <section className="panel" aria-label="Saved configuration Push">
      <div className="panel__head"><h2>Push saved configuration</h2></div>
      <p>Apply the centrally saved configuration to the selected node. This replaces its local configuration.</p>
      {nodes.loading ? <Spinner label="Loading nodes…" /> : null}
      {nodes.error ? <RequestError error={nodes.error} title="Failed to load nodes" /> : null}
      {nodes.data && nodes.data.length === 0 ? <EmptyState>No nodes registered.</EmptyState> : null}
      {nodes.data && nodes.data.length > 0 ? (
        <>
          <label htmlFor="deployment-node">Select a node</label>
          <select
            id="deployment-node"
            value={selectedNodeId}
            disabled={busy !== null}
            onChange={(event) => setSelectedNodeId(event.target.value)}
          >
            <option value="">Choose a node</option>
            {nodes.data.map((node) => (
              <option key={node.id} value={node.id}>{node.alias} ({node.id})</option>
            ))}
          </select>
          <button className="link-button" type="button" disabled={!selectedNode || busy !== null} onClick={push}>
            Push saved configuration
          </button>
        </>
      ) : null}
      {busy === 'push' ? <Spinner label="Submitting Push…" /> : null}
      {pushError ? (
        <RequestError
          error={pushError}
          title={pushError.cause === 'backend_error' ? 'Push request rejected' : 'Application result unknown'}
        />
      ) : null}
      {task ? (
        <section aria-label={`Saved Push Task ${task.id}`}>
          <div className="panel__head">
            <h3>Last accepted Task</h3>
            <button className="link-button" type="button" disabled={busy !== null} onClick={refresh}>Refresh</button>
          </div>
          <p role="status">
            {!hasRefreshed ? 'Push accepted; application is not yet confirmed. Refresh to read the result.'
              : task.status === 'succeeded' && task.phase === 'applied' ? 'Application completed.'
                : task.status === 'failed' && task.phase === 'unknown' ? 'Application result unknown.'
                  : `Task status: ${task.status}; phase: ${task.phase}`}
          </p>
          {busy === 'refresh' ? <Spinner label="Refreshing Task…" /> : null}
          {refreshError ? <RequestError error={refreshError} title="Refresh failed; showing last Task response" /> : null}
          <dl className="kv task-details">
            {(['id', 'kind', 'node_id', 'status', 'phase', 'progress', 'created_at', 'updated_at'] as const).map((field) => (
              <Fragment key={field}><dt>{field}</dt><dd>{task[field] ?? '—'}</dd></Fragment>
            ))}
            <dt>payload</dt>
            <dd><pre className="task-payload">{JSON.stringify(task.payload, null, 2)}</pre></dd>
          </dl>
        </section>
      ) : null}
    </section>
  );
}

export function DeploymentsPage() {
  const { loading, error, data } = useTasks();

  return (
    <div className="page">
      <PageHeader
        title="Deployments"
        subtitle="Saved configuration Push and deployment task history"
      />

      <SavedConfigPush />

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
