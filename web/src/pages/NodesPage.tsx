/** Nodes page: render every persisted node returned by the production API. */

import { useState } from 'react';
import { NodeQuotaEditor } from '../features/traffic/NodeQuotaEditor';
import { useNodes } from '../hooks/useApiData';
import { ErrorBlock, EmptyState, PageHeader, Spinner } from '../components';

export function NodesPage() {
  const { loading, error, data } = useNodes();
  const [selected, setSelected] = useState('');

  return (
    <div className="page">
      <PageHeader title="Nodes" subtitle="Persisted node records" />

      {loading ? <Spinner label="Loading nodes…" /> : null}
      {error ? <ErrorBlock error={error} title="Failed to load nodes" /> : null}

      {data && data.length === 0 ? (
        <EmptyState>No nodes registered.</EmptyState>
      ) : null}

      {data && data.length > 0 ? (
        <table className="node-table">
          <thead>
            <tr>
              <th>ID</th><th>Traffic policy</th>
              <th>Alias</th>
              <th>Host</th>
              <th>SSH port</th>
              <th>Credential ID</th>
              <th>Created at</th>
              <th>Updated at</th>
            </tr>
          </thead>
          <tbody>
            {data.map((node) => (
              <tr key={node.id}>
                <td className="mono">{node.id}</td><td><button onClick={() => setSelected(node.id)}>编辑 A · {node.id}</button></td>
                <td>{node.alias}</td>
                <td className="mono">{node.host}</td>
                <td>{node.sshPort}</td>
                <td className="mono">{node.credentialId}</td>
                <td>{node.createdAt}</td>
                <td>{node.updatedAt}</td>
              </tr>
            ))}
          </tbody>
        </table>
      ) : null}
      {selected && data?.some((n) => n.id === selected) ? <NodeQuotaEditor key={selected} nodeId={selected} /> : null}
    </div>
  );
}
