/** Nodes page: render every persisted node returned by the production API. */

import { useEffect, useState } from 'react';
import { NodeOnboarding } from '../features/nodes/NodeOnboarding';
import { NodeClone } from '../features/nodes/NodeClone';
import { NodeQuotaEditor } from '../features/traffic/NodeQuotaEditor';
import { NodeTrafficPanel } from '../features/traffic/NodeTrafficPanel';
import { NodeResetPanel } from '../features/traffic/NodeResetPanel';
import { useAsync } from '../hooks/useAsync';
import { useApiClient } from '../api';
import type { CreatedNode, NodeSummary } from '../api';
import { ErrorBlock, EmptyState, PageHeader, Spinner } from '../components';

export function NodesPage() {
  const [refreshKey, setRefreshKey] = useState(0);
  const client = useApiClient();
  const { loading, error, data } = useAsync(client, async c => {
    const result = await c.listNodes();
    return result.ok ? { ok: true as const, value: { client: c, nodes: result.value } } : result;
  }, [client, refreshKey]);
  const [source, setSource] = useState({ client, nodes: [] as NodeSummary[], generation: 0 });
  // A new API must supply its own targets. Keep same-API refreshes local so
  // alias-only saves preserve the existing management connection and inputs.
  if (source.client !== client) setSource({ client, nodes: [], generation: source.generation + 1 });
  const nodes = source.client === client ? source.nodes : [];
  useEffect(() => {
    if (data?.client === client) setSource(old => ({ ...old, nodes: data.nodes }));
  }, [client, data]);
  const updated = (saved: CreatedNode) => {
    setSource(old => ({ ...old, nodes: old.nodes.map(node => node.id === saved.ID ? { id: saved.ID, alias: saved.Alias, host: saved.Host, sshPort: saved.SSHPort, credentialId: saved.CredentialID, createdAt: saved.CreatedAt, updatedAt: saved.UpdatedAt } : node) }));
    setRefreshKey(old => old + 1);
  };
  const [selected, setSelected] = useState('');

  return (
    <div className="page">
      <PageHeader title="Nodes" subtitle="Persisted node records" />
      <button disabled={loading} onClick={() => setRefreshKey((old) => old + 1)}>刷新 Node 列表</button>
      <NodeOnboarding nodes={nodes} refreshKey={refreshKey} onUpdated={updated} onCreated={() => setRefreshKey((old) => old + 1)} />
      <NodeClone key={source.generation} nodes={nodes} onCreated={() => setRefreshKey((old) => old + 1)} />

      {loading ? <Spinner label="Loading nodes…" /> : null}
      {error ? <ErrorBlock error={error} title="Failed to load nodes" /> : null}

      {nodes.length === 0 ? (
        <EmptyState>No nodes registered.</EmptyState>
      ) : null}

      {nodes.length > 0 ? (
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
            {nodes.map((node) => (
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
      {selected && nodes.some((n) => n.id === selected) ? <NodeQuotaEditor key={selected} nodeId={selected} /> : null}
      {selected && nodes.some((n) => n.id === selected) ? <>
        <NodeTrafficPanel key={selected} nodeId={selected} />
        <NodeResetPanel nodeId={selected} />
      </> : null}
    </div>
  );
}
