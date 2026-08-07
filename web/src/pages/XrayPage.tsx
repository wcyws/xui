/**
 * Xray page skeleton. Reads a node id from the route, loads node detail + the
 * Xray config snapshot from the ApiClient boundary, and renders inbounds /
 * outbounds read-only. The UI never assembles Xray JSON.
 *
 * If the node has a running task, it is observed live via `useWatchTask` so the
 * phase/log presentation components demonstrate streaming behavior.
 */

import { Link, useParams } from 'react-router-dom';
import { useNode, useXrayConfig } from '../hooks/useApiData';
import { useWatchTask } from '../hooks/useWatchTask';
import { useTasks } from '../hooks/useApiData';
import { ErrorBlock, EmptyState, Logs, PageHeader, Pill, Spinner, TaskPhases } from '../components';

function findRunningTaskForNode(tasks: ReturnType<typeof useTasks>['data'], nodeId: string) {
  return tasks?.find((t) => t.target === nodeId && t.state === 'running');
}

export function XrayPage() {
  const { nodeId } = useParams<{ nodeId: string }>();
  const node = useNode(nodeId);
  const xray = useXrayConfig(nodeId);
  const tasks = useTasks();
  const runningTaskId = findRunningTaskForNode(tasks.data, nodeId ?? '')?.id;
  const watched = useWatchTask(runningTaskId);

  return (
    <div className="page">
      <PageHeader
        title="Xray"
        subtitle={nodeId ? `Config snapshot for ${nodeId} (mock data)` : 'Select a node'}
        actions={
          <Link className="link-button" to="/nodes">
            &larr; Nodes
          </Link>
        }
      />

      {!nodeId ? (
        <EmptyState>No node selected.</EmptyState>
      ) : null}

      {node.loading ? <Spinner label="Loading node…" /> : null}
      {node.error ? <ErrorBlock error={node.error} title="Failed to load node" /> : null}
      {node.data ? (
        <section className="panel">
          <div className="panel__head">
            <h2>{node.data.name}</h2>
            <Pill tone={node.data.online ? 'good' : 'bad'}>
              {node.data.online ? 'online' : 'offline'}
            </Pill>
          </div>
          <dl className="kv">
            <dt>Region</dt>
            <dd>{node.data.region}</dd>
            <dt>Address</dt>
            <dd className="mono">{node.data.address}</dd>
            <dt>Xray</dt>
            <dd>{node.data.xrayVersion ?? '—'}</dd>
            <dt>Last seen</dt>
            <dd>{node.data.lastSeenAt ?? '—'}</dd>
            {node.data.notes ? (
              <>
                <dt>Notes</dt>
                <dd>{node.data.notes}</dd>
              </>
            ) : null}
          </dl>
        </section>
      ) : null}

      {xray.loading ? <Spinner label="Loading Xray config…" /> : null}
      {xray.error ? <ErrorBlock error={xray.error} title="Failed to load Xray config" /> : null}
      {xray.data ? (
        <section className="panel">
          <div className="panel__head">
            <h2>Config snapshot</h2>
            <Pill tone={xray.data.valid ? 'good' : 'bad'}>
              {xray.data.valid ? 'valid' : 'invalid'}
            </Pill>
          </div>
          <p className="muted">
            Applied {xray.data.appliedAt} · {xray.data.ruleCount} routing rules · xray{' '}
            {xray.data.xrayVersion}
          </p>
          <h3>Inbounds ({xray.data.inbounds.length})</h3>
          <table className="config-table">
            <thead>
              <tr>
                <th>Tag</th>
                <th>Protocol</th>
                <th>Port</th>
                <th>Enabled</th>
              </tr>
            </thead>
            <tbody>
              {xray.data.inbounds.map((ib) => (
                <tr key={ib.id}>
                  <td className="mono">{ib.tag}</td>
                  <td>{ib.protocol}</td>
                  <td>{ib.port}</td>
                  <td>
                    <Pill tone={ib.enabled ? 'good' : 'neutral'}>
                      {ib.enabled ? 'on' : 'off'}
                    </Pill>
                  </td>
                </tr>
              ))}
            </tbody>
          </table>
          <h3>Outbounds ({xray.data.outbounds.length})</h3>
          <table className="config-table">
            <thead>
              <tr>
                <th>Tag</th>
                <th>Protocol</th>
                <th>Enabled</th>
              </tr>
            </thead>
            <tbody>
              {xray.data.outbounds.map((ob) => (
                <tr key={ob.id}>
                  <td className="mono">{ob.tag}</td>
                  <td>{ob.protocol}</td>
                  <td>
                    <Pill tone={ob.enabled ? 'good' : 'neutral'}>
                      {ob.enabled ? 'on' : 'off'}
                    </Pill>
                  </td>
                </tr>
              ))}
            </tbody>
          </table>
        </section>
      ) : null}

      {runningTaskId ? (
        <section className="panel">
          <div className="panel__head">
            <h2>Live task {runningTaskId}</h2>
            {watched.task ? <Pill tone="warn">{watched.task.state}</Pill> : null}
          </div>
          <p className="muted">
            This task is observed live from the mock layer; phases advance on a timer.
          </p>
          {watched.loading && !watched.task ? <Spinner label="Watching task…" /> : null}
          {watched.error ? <ErrorBlock error={watched.error} title="Task failure" /> : null}
          {watched.task ? <TaskPhases task={watched.task} /> : null}
          {watched.task ? <Logs logs={watched.task.logs} limit={20} /> : null}
        </section>
      ) : null}
    </div>
  );
}
