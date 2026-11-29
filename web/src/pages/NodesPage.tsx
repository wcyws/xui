/** Nodes page: render every persisted node returned by the production API. */

// List before the focused form adapted from MHSanaei/3x-ui
// frontend/src/pages/nodes/NodesPage.tsx (2730e4d), using the original XUI APIs.
import { useEffect, useRef, useState } from 'react';
import { useSearchParams } from 'react-router-dom';
import { NodeOnboarding } from '../features/nodes/NodeOnboarding';
import { NodeClone } from '../features/nodes/NodeClone';
import { NodeDetails } from '../features/nodes/NodeDetails';
import { NodeDelete } from '../features/nodes/NodeDelete';
import { NodeList } from '../features/nodes/NodeList';
import { NodeQuotaEditor } from '../features/traffic/NodeQuotaEditor';
import { NodeTrafficPanel } from '../features/traffic/NodeTrafficPanel';
import { NodeResetPanel } from '../features/traffic/NodeResetPanel';
import { useAsync } from '../hooks/useAsync';
import { useApiClient } from '../api';
import type { CreatedNode, NodeSummary } from '../api';
import { PageHeader } from '../components';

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
  const managementQuery = useAsync(client, async c => {
    const result = await c.getNodeHealthCards();
    return { ok: true as const, value: { generation, refreshKey, result } };
  }, [client, refreshKey]);
  const managementResult = managementQuery.data?.generation === generation && managementQuery.data.refreshKey === refreshKey
    ? managementQuery.data.result : null;
  const management = new Map(managementResult?.ok
    ? managementResult.value.map(card => [card.node_id, card.management] as const) : []);
  const managementError = managementResult?.ok === false ? managementResult.error : managementQuery.error;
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
  const [params, setParams] = useSearchParams();
  const requestedQuotaId = params.get('quota');
  const [selected, setSelected] = useState(requestedQuotaId ?? '');
  const [quotaRevisions, setQuotaRevisions] = useState(() => new Map<string, number>());
  const quotaSaved = (id: string) => {
    if (!active.current || currentSource.current.generation !== generation) return;
    setQuotaRevisions(old => new Map(old).set(id, (old.get(id) ?? 0) + 1));
  };
  useEffect(() => {
    setSelected(requestedQuotaId ?? '');
  }, [requestedQuotaId]);
  const quotaVisible = nodes.some(node => node.id === selected);
  useEffect(() => {
    if (quotaVisible && typeof document !== 'undefined') document.getElementById('node-quota')?.focus();
  }, [selected, quotaVisible]);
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
    if (detailNode && typeof document !== 'undefined') document.getElementById('node-details')?.focus();
  }, [detailNode?.id]);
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
  useEffect(() => {
    if (currentDeletion && typeof document !== 'undefined') document.getElementById('node-delete')?.focus();
  }, [currentDeletion]);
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
  const deletingCredentialRequests = credentialWrites.filter(w => w.client === client && w.kind === 'delete').map(w => w.id);
  const deleting = [...deletingCredentialRequests, ...(deleteTarget?.client === client ? [deleteTarget.id] : [])];
  const saving = credentialWrites.filter(w => w.client === client && w.kind === 'save').map(w => w.id);
  const pendingCredential = (id: string, pending: boolean, kind: 'delete' | 'save') => {
    setCredentialWrites(old => pending ? [...old, { client, id, kind }] : old.filter(w => !(w.client === client && w.id === id && w.kind === kind)));
  };

  return (
    <div className="page">
      <PageHeader title="节点工作区" />
      <NodeOnboarding
        nodes={nodes} nodesReady={nodesReady} refreshKey={refreshKey} deletingNodes={deletingNodes}
        editingNodes={nodeRequests.filter(w => w.client === client && w.kind === 'edit').map(w => w.id)}
        managementNodes={nodeRequests.filter(w => w.client === client && w.kind === 'management').map(w => w.id)}
        onNodePendingChange={pendingNode}
        deletingCredentials={deleting} deletingCredentialRequests={deletingCredentialRequests}
        savingCredentials={saving} credentialRefreshKey={credentialRefreshKey}
        onDeleteTargetChange={id => setDeleteTarget(id ? { client, id } : null)}
        onDeletePendingChange={(id, pending) => pendingCredential(id, pending, 'delete')}
        onSavePendingChange={(id, pending) => pendingCredential(id, pending, 'save')}
        onCredentialsChanged={() => setCredentialRefreshKey(v => v + 1)}
        onUpdated={updated} onCreated={() => setRefreshKey(old => old + 1)}
        renderList={actions => <>
          <NodeList {...actions} nodes={nodes} nodesReady={nodesReady} confirmedNodes={nodesReady ? data.nodes : []}
            refreshKey={refreshKey} quotaRevisions={quotaRevisions} loading={loading} error={error}
            management={management} managementLoading={!managementResult && !managementError} managementError={managementError}
            deletingNodes={deletingNodes} busyNodes={busyNodes}
            onRefresh={() => setRefreshKey(old => old + 1)}
            onQuota={id => { if (nodesReady && !deletingNodes.includes(id)) setSelected(id); }}
            onDelete={node => { if (nodesReady && !deletingNodes.includes(node.id) && !busyNodes.includes(node.id)) setNodeDeletion({ client, generation, node }); }}
            onDetails={id => { if (nodesReady) selectDetail(id); }} />
          {deleted?.client === client && deleted.generation === generation ? <p role="status">节点已删除：{deleted.id}。列表读取结果如下。</p> : null}
          {uncheckedList?.client === client && uncheckedList.generation === generation && uncheckedList.refreshKey === refreshKey ? <p role="status">节点删除结果需核清；请显式刷新节点列表后再操作。</p> : null}
          {currentDeletion && nodes.some(n => n.id === currentDeletion.node.id) ? <div className="panel" id="node-delete" tabIndex={-1}>
            <NodeDelete key={JSON.stringify([generation, currentDeletion.node.id])} node={currentDeletion.node} refreshKey={refreshKey} blocked={!nodesReady || busyNodes.includes(currentDeletion.node.id) || nodeRequests.some(w => w.client === client && w.id === currentDeletion.node.id && w.kind === 'delete')} onPendingChange={(id, pending) => pendingNode(id, pending, 'delete')} onDeleted={nodeDeleted} onUnchecked={deletionUnchecked} onReread={() => setRefreshKey(old => old + 1)} onCancel={() => setNodeDeletion(null)} />
          </div> : null}
          {requestedDetailId && nodesReady && !linkedDetailNode ? (
            <p role="status">节点 {requestedDetailId} 不可选：当前已保存的节点列表中没有此 ID。</p>
          ) : null}
          {detailNode ? <NodeDetails node={detailNode} selectable={nodesReady} onClose={() => selectDetail(null)} /> : null}
        </>} />
      <details className="panel"><summary>从已有节点克隆</summary>
        <NodeClone key={source.generation} refreshKey={refreshKey} nodesReady={nodesReady} deletingNodes={deletingNodes}
          onNodePendingChange={(id, pending) => pendingNode(id, pending, 'clone')} credentialRefreshKey={credentialRefreshKey}
          deletingCredentials={deleting} savingCredentials={saving} onSavePendingChange={(id, pending) => pendingCredential(id, pending, 'save')}
          nodes={nodes} onCreated={() => setRefreshKey(old => old + 1)} />
      </details>
      {selected && nodes.some((n) => n.id === selected) ? <NodeQuotaEditor key={selected} nodeId={selected} blocked={!nodesReady || deletingNodes.includes(selected)} onPendingChange={(id, pending) => pendingNode(id, pending, 'quota')} onSaved={quotaSaved} /> : null}
      {selected && nodes.some((n) => n.id === selected) ? <NodeTrafficPanel key={JSON.stringify(['traffic', selected])} nodeId={selected} blocked={!nodesReady || deletingNodes.includes(selected)} onPendingChange={(id, pending) => pendingNode(id, pending, 'traffic')} /> : null}
      <NodeResetPanel nodeId={selected} blocked={!selected || !nodes.some(n => n.id === selected) || !nodesReady || deletingNodes.includes(selected)} onPendingChange={(id, pending) => pendingNode(id, pending, 'reset')} />
    </div>
  );
}
