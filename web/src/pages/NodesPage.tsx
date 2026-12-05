import { useEffect, useRef, useState } from 'react';
import { Link, useSearchParams } from 'react-router-dom';
import { NodeOnboarding } from '../features/nodes/NodeOnboarding';
import { NodeClone } from '../features/nodes/NodeClone';
import { NodeDetails } from '../features/nodes/NodeDetails';
import { NodeDelete } from '../features/nodes/NodeDelete';
import { NodeWorkspaceNav } from '../features/nodes/NodeWorkspaceNav';
import { NodeDeploymentResults } from '../features/nodes/NodeDeploymentResults';
import { fleetParams } from '../features/nodes/nodeWorkspace';
import { NodeList } from '../features/nodes/NodeList';
import { NodeQuotaEditor } from '../features/traffic/NodeQuotaEditor';
import { NodeTrafficPanel } from '../features/traffic/NodeTrafficPanel';
import { NodeResetPanel } from '../features/traffic/NodeResetPanel';
import { useAsync } from '../hooks/useAsync';
import { useApiClient } from '../api';
import type { CreatedNode, NodeSummary, PasswordPolicyState } from '../api';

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
  const accessQuery = useAsync(client, async c => {
    const entries = await Promise.all(nodes.map(async node => [node.id, await c.getPasswordPolicy(node.id)] as const));
    const states = new Map<string, PasswordPolicyState>();
    const failures = new Set<string>();
    for (const [id, result] of entries) {
      if (result.ok) states.set(id, result.value);
      else failures.add(id);
    }
    return {ok:true as const, value:{client:c, nodes, refreshKey, states, failures}};
  }, [client, source.nodes, refreshKey]);
  const access = accessQuery.data?.client === client && accessQuery.data.nodes === nodes && accessQuery.data.refreshKey === refreshKey
    ? accessQuery.data.states : new Map<string,PasswordPolicyState>();
  const policyRead = accessQuery.data?.client === client && accessQuery.data.nodes === nodes && accessQuery.data.refreshKey === refreshKey ? accessQuery.data : null;
  const retryAccess = () => setRefreshKey(old => old + 1);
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
  const [quotaTarget, setQuotaTarget] = useState<{ client: typeof client; id: string } | null>(null);
  const selectedPolicy = access.get(selected);
  useEffect(() => {
    if (selectedPolicy) setQuotaTarget(selectedPolicy.workspace ? { client, id: selected } : null);
  }, [client, selected, selectedPolicy]);
  const quotaVisible = !!selected && quotaTarget?.client === client && quotaTarget.id === selected && selectedPolicy?.workspace !== false;
  useEffect(() => {
    if (quotaVisible && typeof document !== 'undefined') document.getElementById('node-quota')?.focus();
  }, [selected, quotaVisible]);
  const requestedDetailId = params.get('detail');
  const workspaceId = requestedDetailId ?? params.get('node');
  const workspace = nodes.find(n => n.id === workspaceId);
  const view = requestedDetailId ? 'detail' : params.get('tab') === 'results' ? 'results' : 'connection';
  const restored = useRef('');
  useEffect(() => {
    if (workspaceId) { restored.current = ''; return; }
    const row = params.get('row');
    if (!row || !nodesReady || restored.current === row || typeof document === 'undefined') return;
    const target = document.getElementById('fleet-' + row);
    if (!target) return;
    restored.current = row;
    target.focus({preventScroll:true});
    const y = params.get('y');
    if (y !== null) window.scrollTo(0, Number(y));
    else target.scrollIntoView({block:'nearest'});
  }, [workspaceId, params, nodesReady]);
  const linkedDetailNode = requestedDetailId && nodesReady ? data.nodes.find(n => n.id === requestedDetailId) : undefined;
  useEffect(() => {
    if (linkedDetailNode && typeof document !== 'undefined') document.getElementById('node-details')?.focus({ preventScroll: true });
  }, [linkedDetailNode?.id]);
  function openDetail(id: string) {
    if (!nodesReady) return;
    const next = fleetParams(params);
    next.set('detail', id);
    next.set('row', id);
    if (typeof window !== 'undefined') next.set('y', String(window.scrollY));
    setParams(next);
  }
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
  const quotaBlocked = !nodesReady || !selectedPolicy?.workspace || deletingNodes.includes(selected);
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
      {workspaceId ? workspace ? <NodeWorkspaceNav node={workspace} nodes={nodes} view={view} managed={!!access.get(workspace.id)?.workspace} /> :
        <section className="panel"><Link to={'/nodes?' + fleetParams(params)}>← 返回节点清单</Link><p role="status">{error?.message ?? (nodesReady ? '当前节点列表中没有此目标。' : '正在读取节点…')}</p></section>
        : null}
      {(accessQuery.error || (workspaceId ? policyRead?.failures.has(workspaceId) : policyRead?.failures.size)) ? <p role="alert">节点接入资格读取失败。<button onClick={retryAccess}>重新读取接入资格</button></p> : null}
      {workspace && view !== 'connection' && access.get(workspace.id)?.workspace === false && <section className="panel"><p>请从连接页面核对该节点的接入状态。</p><Link to={'/nodes?node='+encodeURIComponent(workspace.id)}>打开连接与接入</Link></section>}
      {workspace && access.get(workspace.id)?.workspace && view === 'results' && <NodeDeploymentResults key={workspace.id} nodeId={workspace.id} />}
      <NodeOnboarding
        access={access} nodes={nodes} nodesReady={nodesReady} refreshKey={refreshKey} deletingNodes={deletingNodes}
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
          <div hidden={!!workspaceId}><NodeList access={access} {...actions} nodes={nodes} nodesReady={nodesReady} confirmedNodes={nodesReady ? data.nodes : []}
            refreshKey={refreshKey} quotaRevisions={quotaRevisions} loading={loading} error={error}
            management={management} managementLoading={!managementResult && !managementError} managementError={managementError}
            deletingNodes={deletingNodes} busyNodes={busyNodes}
            onRefresh={() => setRefreshKey(old => old + 1)}
            onQuota={id => { if (nodesReady && !deletingNodes.includes(id)) setSelected(id); }}
            onDelete={node => { if (nodesReady && !deletingNodes.includes(node.id) && !busyNodes.includes(node.id)) setNodeDeletion({ client, generation, node }); }}
            onDetails={openDetail} /></div>
          <div hidden={!!workspaceId}>
            <NodeClone key={source.generation} refreshKey={refreshKey} nodesReady={nodesReady} deletingNodes={deletingNodes}
              onNodePendingChange={(id, pending) => pendingNode(id, pending, 'clone')} credentialRefreshKey={credentialRefreshKey}
              deletingCredentials={deleting} savingCredentials={saving} onSavePendingChange={(id, pending) => pendingCredential(id, pending, 'save')}
              nodes={nodes} onCreated={() => setRefreshKey(old => old + 1)} />
          </div>
          {deleted?.client === client && deleted.generation === generation ? <p role="status">节点登记已移除。同地址重新接入可沿用原信任，选择新凭据后可在凭据管理中移除无引用的旧凭据。</p> : null}
          {uncheckedList?.client === client && uncheckedList.generation === generation && uncheckedList.refreshKey === refreshKey ? <p role="status">节点删除结果需核清；请显式刷新节点列表后再操作。</p> : null}
          {currentDeletion && nodes.some(n => n.id === currentDeletion.node.id) ? <div className="panel" id="node-delete" tabIndex={-1}>
            <NodeDelete key={JSON.stringify([generation, currentDeletion.node.id])} node={currentDeletion.node} refreshKey={refreshKey} blocked={!nodesReady || busyNodes.includes(currentDeletion.node.id) || nodeRequests.some(w => w.client === client && w.id === currentDeletion.node.id && w.kind === 'delete')} onPendingChange={(id, pending) => pendingNode(id, pending, 'delete')} onDeleted={nodeDeleted} onUnchecked={deletionUnchecked} onReread={() => setRefreshKey(old => old + 1)} onCancel={() => setNodeDeletion(null)} />
          </div> : null}
          {requestedDetailId && nodesReady && !linkedDetailNode ? (
            <p role="status">节点 {requestedDetailId} 不可选：当前已保存的节点列表中没有此 ID。</p>
          ) : null}
          {linkedDetailNode && access.get(linkedDetailNode.id)?.workspace ? <NodeDetails node={linkedDetailNode} selectable={nodesReady} onClose={() => { const next = new URLSearchParams(params); next.delete('detail'); setParams(next, { replace:true }); }} /> : null}
        </>} />
      {quotaVisible ? <NodeQuotaEditor key={selected} nodeId={selected} blocked={quotaBlocked} onPendingChange={(id, pending) => pendingNode(id, pending, 'quota')} onSaved={quotaSaved} /> : null}
      {quotaVisible ? <NodeTrafficPanel key={JSON.stringify(['traffic', selected])} nodeId={selected} blocked={quotaBlocked} onPendingChange={(id, pending) => pendingNode(id, pending, 'traffic')} /> : null}
      {quotaVisible && <div><NodeResetPanel nodeId={selected} blocked={quotaBlocked} onPendingChange={(id, pending) => pendingNode(id, pending, 'reset')} /></div>}
    </div>
  );
}
