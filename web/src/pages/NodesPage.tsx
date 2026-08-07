/**
 * Nodes page skeleton. Lists nodes from the ApiClient boundary with health
 * badges and links into the per-node Xray view.
 */

import { Link } from 'react-router-dom';
import { useNodes } from '../hooks/useApiData';
import type { NodeHealth } from '../api';
import { ErrorBlock, EmptyState, PageHeader, Pill, Spinner } from '../components';

const HEALTH_TONE: Record<NodeHealth, 'good' | 'warn' | 'bad'> = {
  healthy: 'good',
  degraded: 'warn',
  offline: 'bad',
};

export function NodesPage() {
  const { loading, error, data } = useNodes();

  return (
    <div className="page">
      <PageHeader title="Nodes" subtitle="Fleet nodes and health (mock data)" />

      {loading ? <Spinner label="Loading nodes…" /> : null}
      {error ? <ErrorBlock error={error} title="Failed to load nodes" /> : null}

      {data && data.length === 0 ? (
        <EmptyState>No nodes registered.</EmptyState>
      ) : null}

      {data && data.length > 0 ? (
        <table className="node-table">
          <thead>
            <tr>
              <th>Name</th>
              <th>Region</th>
              <th>Address</th>
              <th>Xray</th>
              <th>Inbounds</th>
              <th>Latency</th>
              <th>Health</th>
              <th aria-label="actions" />
            </tr>
          </thead>
          <tbody>
            {data.map((node) => (
              <tr key={node.id}>
                <td>
                  <Link to={`/nodes/${node.id}/xray`}>{node.name}</Link>
                </td>
                <td>{node.region}</td>
                <td className="mono">{node.address}</td>
                <td>{node.xrayVersion ?? '—'}</td>
                <td>{node.inboundCount}</td>
                <td>{node.latencyMs != null ? `${node.latencyMs} ms` : '—'}</td>
                <td>
                  <Pill tone={HEALTH_TONE[node.health]}>
                    {node.online ? node.health : 'offline'}
                  </Pill>
                </td>
                <td>
                  <Link className="link-button" to={`/nodes/${node.id}/xray`}>
                    Xray
                  </Link>
                </td>
              </tr>
            ))}
          </tbody>
        </table>
      ) : null}
    </div>
  );
}
