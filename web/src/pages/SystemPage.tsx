/** System page: select a persisted node and read its available kernels. */

import { useEffect, useRef, useState } from 'react';
import { useAvailableKernels, useSystemNodes } from '../hooks/useApiData';
import { useApiClient } from '../api';
import type { ApiClient } from '../api/ApiClient';
import type { ApiError, TaskRecord } from '../api';
import type { AsyncState } from '../hooks/useAsync';
import type { KernelPackage, NodeSummary } from '../api/types';
import { EmptyState, ErrorBlock, PageHeader, Spinner } from '../components';

export interface SystemPageViewProps {
  nodes: AsyncState<NodeSummary[]>;
  kernels: AsyncState<KernelPackage[] | null>;
  selectedNodeId: string;
  onNodeChange: (nodeId: string) => void;
  onRefresh: () => void;
  apt?: { pending: boolean; error: ApiError | null; task: TaskRecord | null; onStart: () => void };
}

export function SystemPageView({
  nodes,
  kernels,
  selectedNodeId,
  onNodeChange,
  onRefresh,
  apt,
}: SystemPageViewProps) {
  const selectedNode = nodes.data?.find((node) => node.id === selectedNodeId);

  return (
    <div className="page">
      <PageHeader
        title="System"
        subtitle="Debian apt indexes and available kernels"
        actions={
          selectedNode && !nodes.loading && !nodes.error ? (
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

      {selectedNode && !nodes.loading && !nodes.error && apt ? (
        <section className="panel">
          <h2>刷新 apt 索引</h2>
          <p>{selectedNode.alias} · {selectedNode.id} · {selectedNode.host}:{selectedNode.sshPort}</p>
          <p>显式刷新此节点的 apt 软件包索引。执行结果和警告见原任务；随后可手动 Refresh 读取内核列表。</p>
          <button type="button" disabled={apt.pending} onClick={apt.onStart}>{apt.pending ? '正在提交…' : '刷新 apt 索引'}</button>
          {apt.error ? <><ErrorBlock error={apt.error} title="未确认任务接受" /><p>结果可能未知；页面不会自动重发。请先检查原 Tasks，再自行决定。</p></> : null}
        </section>
      ) : null}
      {apt?.task ? <section className="panel"><p>任务已接受：{apt.task.node_id} · {apt.task.kind}</p><a href={`/tasks?task_id=${encodeURIComponent(apt.task.id)}`}>查看原任务 {apt.task.id}</a><p>接受不等于执行完成；Task 中保留实际输出和结果。</p></section> : null}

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
  const client = useApiClient();
  const nodes = useSystemNodes();
  const [selection, setSelection] = useState({ source: client, id: '' });
  const selectedNodeId = selection.source === client ? selection.id : '';
  const [refreshKey, setRefreshKey] = useState(0);
  const selectedNode = !nodes.loading && !nodes.error ? nodes.data?.find((n) => n.id === selectedNodeId) : undefined;
  const kernels = useAvailableKernels(selectedNode?.id, refreshKey);
  const [aptState, setAptState] = useState<{ source: ApiClient; pending: boolean; error: ApiError | null; task: TaskRecord | null }>(() => ({ source: client, pending: false, error: null, task: null }));
  const current = useRef({ client, selectedNodeId, mounted: true, generation: 0 });
  if (current.current.client !== client || current.current.selectedNodeId !== selectedNodeId) {
    current.current = { client, selectedNodeId, mounted: true, generation: current.current.generation + 1 };
  }
  const pending = useRef(false);
  useEffect(() => { current.current.mounted = true; return () => { current.current.mounted = false; }; }, []);
  const start = async () => {
    if (!selectedNode || pending.current) return;
    pending.current = true;
    const generation = current.current.generation;
    const target = selectedNode.id;
    setAptState({ source: client, pending: true, error: null, task: aptState.source === client ? aptState.task : null });
    const result = await client.runAptUpdate(target);
    pending.current = false;
    if (!current.current.mounted || current.current.client !== client || current.current.generation !== generation) {
      if (current.current.mounted) setAptState((s) => ({ ...s, pending: false }));
      return;
    }
    const accepted = result.ok && result.value.node_id === target && result.value.kind === 'node.apt.update' && result.value.status === 'queued';
    setAptState((s) => ({ source: client, pending: false, task: accepted ? result.value : s.task, error: result.ok ? accepted ? null : { phase: 'fetch', cause: 'invalid_response', message: 'Apt Task response is invalid' } : result.error }));
  };

  return (
    <SystemPageView
      nodes={nodes}
      kernels={kernels}
      selectedNodeId={selectedNodeId}
      onNodeChange={(id) => { setSelection({ source: client, id }); setAptState((s) => ({ ...s, error: null })); }}
      onRefresh={() => setRefreshKey((current) => current + 1)}
      apt={{ pending: aptState.pending, error: aptState.source === client ? aptState.error : null, task: aptState.source === client ? aptState.task : null, onStart: start }}
    />
  );
}
