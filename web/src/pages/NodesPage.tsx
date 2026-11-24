/** Nodes page: render every persisted node returned by the production API. */

import { useEffect, useRef, useState } from 'react';
import { useSearchParams } from 'react-router-dom';
import { NodeOnboarding } from '../features/nodes/NodeOnboarding';
import { NodeClone } from '../features/nodes/NodeClone';
import { NodeDetails } from '../features/nodes/NodeDetails';
import { NodeDelete } from '../features/nodes/NodeDelete';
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
  const currentSource = useRef({ client, generation: 0 });
  if (currentSource.current.client !== client) currentSource.current = { client, generation: currentSource.current.generation + 1 };
  const generation = currentSource.current.generation;
  const currentRefresh = useRef(refreshKey); currentRefresh.current = refreshKey;
  const [uncheckedList, setUncheckedList] = useState<{ client: typeof client; generation: number; refreshKey: number } | null>(null);
  const active = useRef(true);
  useEffect(() => { active.current = true; return () => { active.current = false; }; }, []);
  const { loading, error, data } = useAsync(client, async c => {
    const result = await c.listNodes();
    return result.ok ? { ok: true as const, value: { client: c, generation, refreshKey, nodes: result.value } } : result;
  }, [client, refreshKey]);
  const [source, setSource] = useState({ client, nodes: [] as NodeSummary[], generation: 0 });
  // A new API must supply its own targets. Keep same-API refreshes local so
  // alias-only saves preserve the existing management connection and inputs.
  if (source.client !== client) setSource({ client, nodes: [], generation });
  const nodes = source.client === client ? source.nodes : [];
  useEffect(() => {
    if (data?.client === client && data.generation === generation && data.refreshKey === refreshKey) setSource(old => ({ ...old, nodes: data.nodes }));
  }, [client, data, generation, refreshKey]);
  const nodesReady = !loading && !error && data?.client === client && data.generation === generation && data.refreshKey === refreshKey && !(uncheckedList?.client === client && uncheckedList.generation === generation && uncheckedList.refreshKey === refreshKey);
  const updated = (saved: CreatedNode) => {
    setSource(old => ({ ...old, nodes: old.nodes.map(node => node.id === saved.ID ? { id: saved.ID, alias: saved.Alias, host: saved.Host, sshPort: saved.SSHPort, credentialId: saved.CredentialID, createdAt: saved.CreatedAt, updatedAt: saved.UpdatedAt } : node) }));
    setRefreshKey(old => old + 1);
  };
  const [selected, setSelected] = useState(() => typeof window === 'undefined' ? '' : new URLSearchParams(window.location.search).get('quota') ?? '');
  const quotaVisible = nodes.some(node => node.id === selected);
  useEffect(() => {
    if (quotaVisible && typeof document !== 'undefined') document.getElementById('node-quota')?.focus();
  }, [selected, quotaVisible]);
  const [params, setParams] = useSearchParams();
  const requestedDetailId = params.get('detail');
  const [detailTarget, setDetailTarget] = useState<{client: typeof client; generation: number; id: string} | null>(null);
  const linkedDetailNode = requestedDetailId && nodesReady ? data.nodes.find(n => n.id === requestedDetailId) : undefined;
  const manualDetailNode = detailTarget?.client === client && detailTarget.generation === generation
    ? (nodesReady ? data.nodes : nodes).find(n => n.id === detailTarget.id)
    : undefined;
  const detailNode = requestedDetailId ? linkedDetailNode : manualDetailNode;
  useEffect(() => {
    if (requestedDetailId) setDetailTarget(null);
  }, [requestedDetailId]);
  useEffect(() => {
    if (linkedDetailNode && typeof document !== 'undefined') document.getElementById('node-details')?.focus();
  }, [linkedDetailNode]);
  const selectDetail = (id: string | null) => {
    setDetailTarget(id === null ? null : { client, generation, id });
    if (requestedDetailId) {
      const next = new URLSearchParams(params);
      next.delete('detail');
      setParams(next, { replace: true });
    }
  };
  const [nodeDeletion, setNodeDeletion] = useState<{ client: typeof client; generation: number; node: NodeSummary } | null>(null);
  const [deleted, setDeleted] = useState<{ client: typeof client; generation: number; id: string } | null>(null);
  const [nodeRequests, setNodeRequests] = useState<{ client: typeof client; id: string; kind: string }[]>([]);
  const pendingNode = (id: string, pending: boolean, kind: string) => {
    if (!active.current) return;
    setNodeRequests(old => {
      if (pending) return [...old, { client, id, kind }];
      const index = old.findIndex(w => w.client === client && w.id === id && w.kind === kind);
      return old.filter((_, i) => i !== index);
    });
  };
  const currentDeletion = nodeDeletion?.client === client && nodeDeletion.generation === generation ? nodeDeletion : null;
  const deletingNodes = [...nodeRequests.filter(w => w.client === client && w.kind === 'delete').map(w => w.id), ...(currentDeletion ? [currentDeletion.node.id] : [])];
  const busyNodes = nodeRequests.filter(w => w.client === client && w.kind !== 'delete').map(w => w.id);
  const nodeDeleted = (id: string) => {
    if (!active.current || currentSource.current.client !== client) return;
    if (currentSource.current.generation !== generation) { deletionUnchecked(); return; }
    setSource(old => ({ ...old, nodes: old.nodes.filter(node => node.id !== id) }));
    setSelected(old => old === id ? '' : old);
    setNodeDeletion(old => old === currentDeletion ? null : old);
    setDeleted({ client, generation, id });
    setRefreshKey(old => old + 1);
  };
  const deletionUnchecked = () => {
    if (active.current && currentSource.current.client === client) setUncheckedList({ client, generation: currentSource.current.generation, refreshKey: currentRefresh.current });
  };
  const [credentialRefreshKey, setCredentialRefreshKey] = useState(0);
  const [deleteTarget, setDeleteTarget] = useState<{ client: typeof client; id: string } | null>(null);
  const [credentialWrites, setCredentialWrites] = useState<{ client: typeof client; id: string; kind: 'delete' | 'save' }[]>([]);
  const deleting = [...credentialWrites.filter(w => w.client === client && w.kind === 'delete').map(w => w.id), ...(deleteTarget?.client === client ? [deleteTarget.id] : [])];
  const saving = credentialWrites.filter(w => w.client === client && w.kind === 'save').map(w => w.id);
  const pendingCredential = (id: string, pending: boolean, kind: 'delete' | 'save') => {
    setCredentialWrites(old => pending ? [...old, { client, id, kind }] : old.filter(w => !(w.client === client && w.id === id && w.kind === kind)));
  };

  return (
    <div className="page">
      <PageHeader title="节点工作区" subtitle="在中心保存 SSH 凭据，接入节点并验证连接。" actions={
        <button disabled={loading} onClick={() => setRefreshKey(old => old + 1)}>刷新节点列表</button>
      } />
      <p className="setup-note">首次接入时，先验证 SSH 并按需初始化，再到<a href="#saved-nodes">节点列表</a>选择“设置节点额度”，填写额度并选择计量方式。随后填写 Xray 内核配置、添加业务入站并保存草稿。如需绑定客户端，还需保存该身份的节点绑定和客户端额度 B。</p>
      <NodeOnboarding nodesReady={nodesReady} deletingNodes={deletingNodes} editingNodes={nodeRequests.filter(w => w.client === client && w.kind === 'edit').map(w => w.id)} managementNodes={nodeRequests.filter(w => w.client === client && w.kind === 'management').map(w => w.id)} onNodePendingChange={pendingNode} deletingCredentials={deleting} savingCredentials={saving} onDeleteTargetChange={id => setDeleteTarget(id ? { client, id } : null)} onDeletePendingChange={(id, pending) => pendingCredential(id, pending, 'delete')} onSavePendingChange={(id, pending) => pendingCredential(id, pending, 'save')} credentialRefreshKey={credentialRefreshKey} onCredentialsChanged={() => setCredentialRefreshKey(v => v + 1)} nodes={nodes} refreshKey={refreshKey} onUpdated={updated} onCreated={() => setRefreshKey((old) => old + 1)} />
      <details className="panel"><summary>从已有节点克隆</summary>
      <NodeClone key={source.generation} refreshKey={refreshKey} nodesReady={nodesReady} deletingNodes={deletingNodes} onNodePendingChange={(id, pending) => pendingNode(id, pending, 'clone')} credentialRefreshKey={credentialRefreshKey} deletingCredentials={deleting} savingCredentials={saving} onSavePendingChange={(id, pending) => pendingCredential(id, pending, 'save')} nodes={nodes} onCreated={() => setRefreshKey((old) => old + 1)} />

      </details>
      {deleted?.client === client && deleted.generation === generation ? <p role="status">节点已删除：{deleted.id}。列表读取结果如下。</p> : null}
      {uncheckedList?.client === client && uncheckedList.generation === generation && uncheckedList.refreshKey === refreshKey ? <p role="status">节点删除结果需核清；请显式刷新节点列表后再操作。</p> : null}
      {currentDeletion && nodes.some(n => n.id === currentDeletion.node.id) ? <NodeDelete key={JSON.stringify([generation, currentDeletion.node.id])} node={currentDeletion.node} refreshKey={refreshKey} blocked={!nodesReady || busyNodes.includes(currentDeletion.node.id) || nodeRequests.some(w => w.client === client && w.id === currentDeletion.node.id && w.kind === 'delete')} onPendingChange={(id, pending) => pendingNode(id, pending, 'delete')} onDeleted={nodeDeleted} onUnchecked={deletionUnchecked} onReread={() => setRefreshKey(old => old + 1)} onCancel={() => setNodeDeletion(null)} /> : null}

      {loading ? <Spinner label="正在读取节点…" /> : null}
      {error ? <ErrorBlock error={error} title="节点列表读取失败" /> : null}
      {requestedDetailId && nodesReady && !linkedDetailNode ? (
        <p role="status">节点 {requestedDetailId} 不可选：当前已保存的节点列表中没有此 ID。</p>
      ) : null}

      {!loading && !error && nodes.length === 0 ? (
        <EmptyState>还没有节点。请先选择或创建凭据，再添加节点。</EmptyState>
      ) : null}

      <h2 id="saved-nodes">节点列表</h2>
      {nodes.length > 0 ? (
        <table className="node-table">
          <thead>
            <tr>
              <th>ID</th><th>流量策略</th><th>删除</th><th>详情</th>
              <th>名称</th>
              <th>主机地址</th>
              <th>SSH 端口</th>
              <th>凭据 ID</th>
              <th>创建时间</th>
              <th>更新时间</th>
            </tr>
          </thead>
          <tbody>
            {nodes.map((node) => (
              <tr key={node.id}>
                <td className="mono">{node.id}</td><td><button disabled={!nodesReady || deletingNodes.includes(node.id)} onClick={() => { if (nodesReady && !deletingNodes.includes(node.id)) setSelected(node.id); }}>设置节点额度 · {node.id}</button></td>
                <td><button disabled={!nodesReady || deletingNodes.includes(node.id) || busyNodes.includes(node.id)} onClick={() => { if (nodesReady && !deletingNodes.includes(node.id) && !busyNodes.includes(node.id)) setNodeDeletion({ client, generation, node }); }}>删除节点 · {node.id}</button></td>
                <td><button disabled={!nodesReady} onClick={() => { if (nodesReady) selectDetail(node.id); }}>详情 · {node.id}</button></td>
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
      {detailNode ? <NodeDetails node={detailNode} selectable={nodesReady} onClose={() => selectDetail(null)} /> : null}
      {selected && nodes.some((n) => n.id === selected) ? <NodeQuotaEditor key={selected} nodeId={selected} blocked={!nodesReady || deletingNodes.includes(selected)} onPendingChange={(id, pending) => pendingNode(id, pending, 'quota')} /> : null}
      {selected && nodes.some((n) => n.id === selected) ? <NodeTrafficPanel key={JSON.stringify(['traffic', selected])} nodeId={selected} blocked={!nodesReady || deletingNodes.includes(selected)} onPendingChange={(id, pending) => pendingNode(id, pending, 'traffic')} /> : null}
      <NodeResetPanel nodeId={selected} blocked={!selected || !nodes.some(n => n.id === selected) || !nodesReady || deletingNodes.includes(selected)} onPendingChange={(id, pending) => pendingNode(id, pending, 'reset')} />
    </div>
  );
}
