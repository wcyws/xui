/** System page: select a persisted node and read its available kernels. */

import { useState } from 'react';
import { useAvailableKernels, useNodes } from '../hooks/useApiData';
import type { AsyncState } from '../hooks/useAsync';
import type { KernelPackage, NodeSummary } from '../api/types';
import { EmptyState, ErrorBlock, PageHeader, Spinner } from '../components';

export interface SystemPageViewProps {
  nodes: AsyncState<NodeSummary[]>;
  kernels: AsyncState<KernelPackage[] | null>;
  selectedNodeId: string;
  onNodeChange: (nodeId: string) => void;
  onRefresh: () => void;
}

export function SystemPageView({
  nodes,
  kernels,
  selectedNodeId,
  onNodeChange,
  onRefresh,
}: SystemPageViewProps) {
  const selectedNode = nodes.data?.find((node) => node.id === selectedNodeId);

  return (
    <div className="page">
      <PageHeader
        title="System"
        subtitle="Read-only available Debian kernels"
        actions={
          selectedNodeId ? (
            <button className="link-button" type="button" onClick={onRefresh}>
              Refresh
            </button>
          ) : null
        }
      />

      {nodes.loading ? <Spinner label="Loading nodes…" /> : null}
      {nodes.error ? <ErrorBlock error={nodes.error} title="Failed to load nodes" /> : null}

      {nodes.data && nodes.data.length === 0 ? (
        <EmptyState>No nodes registered.</EmptyState>
      ) : null}

      {nodes.data && nodes.data.length > 0 ? (
        <section className="panel">
          <div className="panel__head">
            <h2>Node</h2>
          </div>
          <label htmlFor="system-node">Select a node</label>
          <select
            id="system-node"
            value={selectedNodeId}
            onChange={(event) => onNodeChange(event.target.value)}
          >
            <option value="">Choose a node</option>
            {nodes.data.map((node) => (
              <option key={node.id} value={node.id}>
                {node.alias} ({node.id})
              </option>
            ))}
          </select>
        </section>
      ) : null}

      {nodes.data && nodes.data.length > 0 && !selectedNodeId ? (
        <EmptyState>Select a node to view available kernels.</EmptyState>
      ) : null}

      {selectedNodeId && kernels.loading ? (
        <Spinner label="Loading available kernels…" />
      ) : null}
      {selectedNodeId && kernels.error ? (
        <ErrorBlock error={kernels.error} title="Failed to load available kernels" />
      ) : null}

      {selectedNodeId && kernels.data && kernels.data.length === 0 ? (
        <EmptyState>No available kernels.</EmptyState>
      ) : null}

      {selectedNodeId && selectedNode && kernels.data && kernels.data.length > 0 ? (
        <section className="panel">
          <div className="panel__head">
            <h2>Available kernels for {selectedNode.alias}</h2>
          </div>
          <table className="kernel-table">
            <thead>
              <tr>
                <th>Name</th>
                <th>Version</th>
                <th>Architecture</th>
              </tr>
            </thead>
            <tbody>
              {kernels.data.map((kernel) => (
                <tr key={`${kernel.name}-${kernel.version}-${kernel.architecture}`}>
                  <td className="mono">{kernel.name}</td>
                  <td>{kernel.version}</td>
                  <td>{kernel.architecture}</td>
                </tr>
              ))}
            </tbody>
          </table>
        </section>
      ) : null}
    </div>
  );
}

export function SystemPage() {
  const nodes = useNodes();
  const [selectedNodeId, setSelectedNodeId] = useState('');
  const [refreshKey, setRefreshKey] = useState(0);
  const kernels = useAvailableKernels(selectedNodeId || undefined, refreshKey);

  return (
    <SystemPageView
      nodes={nodes}
      kernels={kernels}
      selectedNodeId={selectedNodeId}
      onNodeChange={setSelectedNodeId}
      onRefresh={() => setRefreshKey((current) => current + 1)}
    />
  );
}
