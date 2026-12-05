import { stateLabel, taskFieldLabels } from '../../components/taskLabels';
import { useEffect, useLayoutEffect, useRef, useState, type ReactNode } from 'react';
import { Link, useSearchParams } from 'react-router-dom';
import { useApiClient, isEditAuthChecks, sshTrustChallenge } from '../../api';
import type { ApiError, EditAuthCheck, RecoveryTarget, CredentialView, CreatedNode, PasswordPolicyState, CreateCredentialInput, NodeSummary, Result, SSHTestResult, SSHTrustRequired, TaskRecord } from '../../api';
import type { CoreVersions, OfficialCoreVersions, VersionedCore } from '../../api/types';
import { ErrorBlock } from '../../components';
import { OfficialCoreVersionList } from '../../components/OfficialCoreVersionList';
import { TableOperationActions } from '../../components/TableOperationActions';
import { CredentialDelete } from './CredentialDelete';
import { CredentialEdit, credentialDisambiguator, credentialLabel, credentialTypeLabel } from './CredentialEdit';
import { NodeEdit } from './NodeEdit';
import { ManagedOnboarding, ManagedReceipt, SavedPasswordPolicy } from './ManagedOnboarding';
import { NodeFormModal } from './NodeFormModal';
import { SSHTrustConfirmation } from './SSHTrustConfirmation';
import { nodeWorkspaceUrl } from './nodeWorkspace';

const newCredential: CreateCredentialInput = { name: '', type: 'password', username: 'root', secret: '' };

export function NodeOnboarding({ access, nodes, onCreated, onUpdated, nodesReady = true, deletingNodes = [], editingNodes = [], managementNodes = [], onNodePendingChange, refreshKey = 0, credentialRefreshKey = 0, deletingCredentials = [], deletingCredentialRequests = [], savingCredentials = [], onDeleteTargetChange, onDeletePendingChange, onSavePendingChange, onCredentialsChanged, renderList }: {
  access?: ReadonlyMap<string, PasswordPolicyState>;
  nodesReady?: boolean; deletingNodes?: string[]; editingNodes?: string[]; managementNodes?: string[];
  onNodePendingChange?: (id: string, pending: boolean, kind: string) => void;
  credentialRefreshKey?: number; deletingCredentials?: string[]; deletingCredentialRequests?: string[]; savingCredentials?: string[];
  onDeleteTargetChange?: (id: string | null) => void; onDeletePendingChange?: (id: string, pending: boolean) => void;
  onSavePendingChange?: (id: string, pending: boolean) => void; onCredentialsChanged?: () => void;
  nodes: NodeSummary[]; onCreated: () => void; onUpdated?: (node: CreatedNode) => void; refreshKey?: number;
  renderList: (actions: {
    onOnboard: () => void; onCredentials: () => void; onManage: (id: string) => void; managementBlocked: boolean;
  }) => ReactNode;
}) {
  const client = useApiClient();
  const [credentials, setCredentials] = useState<CredentialView[]>([]);
  const [loadingCredentials, setLoadingCredentials] = useState(true);
  const [credential, setCredential] = useState('');
  const [input, setInput] = useState<CreateCredentialInput>(newCredential);
  const creatingCredentialRequest = useRef(false);
  const [creatingCredential, setCreatingCredential] = useState(false);
  const [alias, setAlias] = useState('');
  const [host, setHost] = useState('');
  const [port, setPort] = useState('22');
  const [params, setParams] = useSearchParams();
  const selected = params.get('node') ?? params.get('detail') ?? '';
  const connectionView = !!selected && !params.has('detail') && params.get('tab') !== 'results';
  const [formMode, setFormMode] = useState<'onboard' | 'add' | 'credentials' | null>(null);
  const [onboardingTask, setOnboardingTask] = useState<TaskRecord | null>(null);
  const [retry, setRetry] = useState<{node:NodeSummary; after?: string} | null>(null);
  const managementPanel = useRef<HTMLElement>(null);
  const addedNode = useRef('');
  const [editing, setEditing] = useState(false);
  const [editingCredential, setEditingCredential] = useState<CredentialView | null>(null);
  const [deletingCredential, setDeletingCredential] = useState<CredentialView | null>(null);
  const [credentialTargetLabel, setCredentialTargetLabel] = useState('');
  const [credentialError, setCredentialError] = useState<ApiError | null>(null);
  const [savedCredential, setSavedCredential] = useState<CredentialView | null>(null);
  const [credentialNotice, setCredentialNotice] = useState('');
  const [authRevision, setAuthRevision] = useState(0);
  const [credentialSaves, setCredentialSaves] = useState<{ source: typeof client; ids: string[] }>({ source: client, ids: [] });
  const pendingCredentials = credentialSaves.source === client ? credentialSaves.ids : [];
  const credentialRequest = useRef(0);
  const currentSource = useRef(client);
  const sourceGeneration = useRef(0);
  if (currentSource.current !== client) { currentSource.current = client; sourceGeneration.current++; }
  const sourceToken = sourceGeneration.current;
  const [managementBusy, setManagementBusy] = useState(false);
  useEffect(() => { setEditing(false); }, [client, selected]);
  const previousClient = useRef(client);
  useEffect(() => {
    if (previousClient.current !== client) {
      previousClient.current = client;
      setParams(current => { const next = new URLSearchParams(current); next.delete('node'); next.delete('tab'); return next; }, {replace:true});
    }
    setOnboardingTask(null); setRetry(null); setFormMode(null); setManagementBusy(false); setInstalling(false);
    addedNode.current = '';
  }, [client]);
  const [acceptedTask, setAcceptedTask] = useState<TaskRecord | null>(null);
  const [installing, setInstalling] = useState(false);
  const [receiptRevision, setReceiptRevision] = useState(0);
  const [busy, setBusy] = useState(false);
  const [error, setError] = useState<ApiError | null>(null);
  const [message, setMessage] = useState('');
  const active = useRef(true);
  useEffect(() => { active.current = true; return () => { active.current = false; }; }, []);
  async function readCredentials(preserveNodeEdit = false) {
    const token = ++credentialRequest.current;
    if (!preserveNodeEdit) {
      setEditingCredential(null);
      setEditing(false);
    }
    setCredentials([]);
    setLoadingCredentials(true);
    setCredentialError(null);
    const result = await client.listCredentials();
    if (token !== credentialRequest.current) return;
    setLoadingCredentials(false);
    if (result.ok) {
      setCredentials(result.value);
      setCredential(old => result.value.some(c => c.id === old) ? old : '');
    } else setCredentialError(result.error);
  }
  useEffect(() => {
    setCredentialSaves({ source: client, ids: [] });
    creatingCredentialRequest.current = false;
    setBusy(false); setCreatingCredential(false);
    setSavedCredential(null); setCredentialNotice(''); setCredential(''); setInput(newCredential);
    readCredentials();
    return () => { credentialRequest.current++; };
  }, [client]);
  useEffect(() => {
    if (credentialRefreshKey) readCredentials(true);
  }, [credentialRefreshKey]);
  useEffect(() => {
    setDeletingCredential(null); onDeleteTargetChange?.(null);
  }, [client]);
  const currentDeletion = useRef(deletingCredential); currentDeletion.current = deletingCredential;
  const closeDelete = () => { setDeletingCredential(null); onDeleteTargetChange?.(null); };
  function refreshCredentialConsumers() {
    if (onCredentialsChanged) onCredentialsChanged();
    else void readCredentials(true);
  }
  const createCredential = async () => {
    if (creatingCredentialRequest.current || busy || !input.name || !input.username || !input.secret) return;
    creatingCredentialRequest.current = true;
    setBusy(true); setError(null); setCredentialNotice('');
    const result = await client.createCredential(input);
    if (!active.current || currentSource.current !== client || sourceGeneration.current !== sourceToken) return;
    creatingCredentialRequest.current = false;
    setBusy(false);
    if (!result.ok) { setError(result.error); return; }
    setSavedCredential(result.value); setCredential(result.value.id);
    setInput(newCredential); setCreatingCredential(false);
    setCredentialNotice('凭据已持久保存。');
    refreshCredentialConsumers();
  };
  const createNode = async () => {
    if (busy || credentialBlocked) return;
    const savedCredentialID = credential;
    onSavePendingChange?.(savedCredentialID, true);
    setBusy(true); setError(null); setMessage('');
    const result = await client.createNode({ alias, host, port: Number(port), credential });
    onSavePendingChange?.(savedCredentialID, false);
    if (!active.current || currentSource.current !== client || sourceGeneration.current !== sourceToken) return;
    setBusy(false);
    if (!result.ok) { setError(result.error); return; }
    addedNode.current = result.value.ID;
    selectNode(result.value.ID);
    setFormMode(null);
    setInput(old => ({ ...old, secret: '' }));
    setMessage(`节点已持久保存：${result.value.ID}。请显式测试 SSH。`);
    onCreated();
  };
  const node = nodes.find((n) => n.id === selected);
  useEffect(() => {
    if (nodesReady && node && addedNode.current === node.id) {
      addedNode.current = '';
      managementPanel.current?.focus({ preventScroll: true });
    }
  }, [nodesReady, node]);

  function selectNode(id: string) {
    setEditing(false);
    setEditingCredential(null);
    setManagementBusy(false);
    const next = new URLSearchParams(params);
    next.delete('detail'); next.delete('tab'); next.delete('quota');
    if (id) next.set('node', id); else next.delete('node');
    if (!selected) {
      next.set('row', id);
      if (typeof window !== 'undefined') next.set('y', String(window.scrollY));
    }
    setParams(next);
  }
  function openForm(mode: 'onboard' | 'add' | 'credentials') {
    setError(null);
    setMessage('');
    if (mode === 'credentials') setCredentialNotice('');
    setFormMode(mode);
  }
  function cancelForm() {
    setFormMode(null);
    setCreatingCredential(false);
    setEditingCredential(null);
    closeDelete();
    setInput(newCredential);
    setError(null);
  }
  const selectedCredential = credentials.find(c => c.id === credential);
  const credentialBlocked = loadingCredentials || !!credentialError || !selectedCredential ||
    deletingCredentials.includes(credential) || savingCredentials.includes(credential) ||
    pendingCredentials.includes(credential) || editingCredential?.id === credential;
  const formPending = busy || (!!editingCredential && pendingCredentials.includes(editingCredential.id)) ||
    (!!deletingCredential && deletingCredentialRequests.includes(deletingCredential.id));
  function refreshCredentials() {
    if (formPending) return;
    closeDelete();
    setEditingCredential(null);
    refreshCredentialConsumers();
  }
  const currentNode = useRef(node); currentNode.current = node;
  const authChanged = (id: string) => { if (active.current && currentSource.current === client && sourceToken === sourceGeneration.current && currentNode.current?.credentialId === id) { setAuthRevision(v => v + 1); setReceiptRevision(v => v + 1); } };
  const credentialPending = (id: string, pending: boolean) => {
    onSavePendingChange?.(id, pending);
    if (!active.current || currentSource.current !== client || sourceToken !== sourceGeneration.current) return;
    setCredentialSaves(old => ({ source: client, ids: pending ? [...(old.source === client ? old.ids : []), id] : old.ids.filter(value => value !== id) }));
  };
  const credentialSaved = (value: CredentialView) => {
    setSavedCredential(value); setEditingCredential(null);
    setCredentialNotice('凭据已持久保存。');
    refreshCredentialConsumers();
  };
  const credentialDeleted = (id: string, visible: boolean) => {
    if (!active.current || currentSource.current !== client) return;
    if (sourceToken !== sourceGeneration.current) { onCredentialsChanged?.(); return; }
    setCredentials(old => old.filter(c => c.id !== id));
    setCredential(old => old === id ? '' : old);
    setSavedCredential(old => old?.id === id ? null : old);
    setEditingCredential(old => old?.id === id ? null : old);
    const target = currentDeletion.current;
    if (visible && target?.id === id) { setSavedCredential(null); closeDelete(); setCredentialNotice(`凭据已删除：${target.name}。`); }
    refreshCredentialConsumers();
  };
  const deletionUnchecked = () => {
    if (!active.current || currentSource.current !== client) return;
    refreshCredentialConsumers();
  };
  const original = node && access?.get(node.id)?.original;
  const visibleReceipt = onboardingTask?.node_id === selected ? onboardingTask :
    original?.phase === 'environment_check' && original.status === 'failed' ? original : null;
  const credentialDialogOpen = creatingCredential || !!editingCredential || !!deletingCredential;
  const registration = formMode === 'add';
  const credentialParentOpen = !credentialDialogOpen && (registration || formMode === 'credentials');
  const confirmableCredentials = !loadingCredentials && !credentialError;
  const savedNotice = savedCredential && !!credentialError;
  function chooseCredential(id: string) {
    if (id !== credential) setCredentialNotice('');
    setCredential(id);
  }
  function blockedCredential(id: string) {
    return !confirmableCredentials || busy || deletingCredentials.includes(id) || savingCredentials.includes(id) ||
      pendingCredentials.includes(id) || (node?.credentialId === id && (managementBusy || installing));
  }
  function startCreateCredential() {
    if (formPending) return;
    setInput(newCredential); setError(null); setCredentialNotice(''); setCreatingCredential(true);
  }
  function startEditCredential(value: CredentialView) {
    if (blockedCredential(value.id) || editing) return;
    setCredential(value.id); setCredentialTargetLabel(credentialLabel(value, credentials));
    setCredentialNotice(''); setEditingCredential(value);
  }
  function startDeleteCredential(value: CredentialView) {
    if (blockedCredential(value.id) || editingCredential) return;
    setCredential(value.id); setCredentialTargetLabel(credentialLabel(value, credentials));
    setCredentialNotice(''); setDeletingCredential(value); onDeleteTargetChange?.(value.id);
  }
  function credentialActions(value: CredentialView) {
    const blocked = blockedCredential(value.id);
    return <TableOperationActions actions={[
      <button type="button" key="edit" disabled={blocked || editing || !!editingCredential} onClick={() => startEditCredential(value)}>编辑此凭据</button>,
      <button type="button" key="delete" className="danger" disabled={blocked || !!editingCredential} onClick={() => startDeleteCredential(value)}>删除此凭据</button>,
    ]} />;
  }
  return <>
    <div hidden={formMode === 'onboard'}>{renderList({
      onOnboard: () => { setRetry(null); openForm('onboard'); },
      onCredentials: () => openForm('credentials'),
      onManage: (id) => {
        if (!nodesReady || busy || installing || deletingNodes.includes(id)) return;
        if (id !== selected) selectNode(id);
        managementPanel.current?.focus({ preventScroll: true });
      },
      managementBlocked: busy || installing,
    })}</div>
    {formMode === 'onboard' && <ManagedOnboarding retry={retry} credentials={credentials.filter(c => c.type === 'private_key' && !deletingCredentials.includes(c.id) && !savingCredentials.includes(c.id))}
      onRegister={() => openForm('add')} onCancel={cancelForm} onAccepted={task => {
      if (!active.current || currentSource.current !== client || sourceGeneration.current !== sourceToken || !task.node_id) return;
      setOnboardingTask(task);
      selectNode(task.node_id);
      setFormMode(null);
      onCreated();
      readCredentials();
    }} />}
    {formMode !== 'onboard' && visibleReceipt && connectionView && <ManagedReceipt key={visibleReceipt.id} accepted={visibleReceipt} />}
    <NodeFormModal open={credentialParentOpen} title={registration ? '添加节点' : '管理 SSH 凭据'}
      submitting={formPending} onCancel={cancelForm} cancelLabel={formMode === 'credentials' ? '关闭凭据管理' : '取消'} save={formMode !== 'credentials' ? (
        <button type="button" className="button-primary" disabled={!registration || busy || credentialBlocked || !alias || !host || !port}
          onClick={createNode}>创建节点</button>
      ) : null}>
      <div className="node-onboarding">
        {error && !creatingCredential ? <><ErrorBlock error={error} title="节点管理请求失败" /><p>{error.code} {error.requestId}</p></> : null}
        {formMode && message ? <p role="status">{message}</p> : null}
        {savedNotice ? <p role="status" aria-label="已保存凭据">凭据已持久保存：{credentialLabel(savedCredential, credentials)}</p> :
          credentialNotice && <p role="status">{credentialNotice}</p>}
        {credentialError && <ErrorBlock error={credentialError} title="凭据列表重读失败" />}
        <div className="node-list__actions">
          <button type="button" className={registration ? undefined : 'button-primary'} disabled={formPending} onClick={startCreateCredential}>新建凭据</button>
          <button type="button" disabled={formPending} onClick={refreshCredentials}>重读凭据列表</button>
        </div>
        {loadingCredentials ? <p role="status">正在读取凭据…</p> : null}
        {confirmableCredentials && credentials.length === 0 && <p className="credential-empty">还没有 SSH 凭据。请选择「新建凭据」。</p>}
        <fieldset hidden={!registration} disabled={formPending || !confirmableCredentials}>
          <legend>已保存的登录凭据</legend>
          <label>选择凭据 <select aria-label="SSH 凭据" value={credential} onChange={e => chooseCredential(e.target.value)}>
            <option value="">请选择凭据</option>
            {savedCredential?.id === credential && !selectedCredential && <option value={savedCredential.id}>{credentialLabel(savedCredential, credentials)}（已保存，待列表重读）</option>}
            {credentials.map(c => <option key={c.id} value={c.id} disabled={blockedCredential(c.id)}>{credentialLabel(c, credentials)}</option>)}
          </select></label>
          {formMode !== 'credentials' && selectedCredential && credentialActions(selectedCredential)}
          {formMode !== 'credentials' && !selectedCredential && <div className="node-list__actions">
            <button type="button" disabled>编辑此凭据</button>
            <button type="button" disabled>删除此凭据</button>
          </div>}
        </fieldset>
        {!registration && credentials.length > 0 && <CredentialList items={credentials} selected={credential} onSelect={chooseCredential} rowActions={credentialActions} />}
        <fieldset disabled={busy} hidden={!registration}>
          <legend>节点连接信息</legend>
          <label>节点名称 <input aria-label="节点名称" placeholder="上海节点" value={alias} onChange={(e) => setAlias(e.target.value)} /></label>
          <div className="node-form-modal__endpoint">
            <label>SSH 地址 <input aria-label="SSH 地址" placeholder="192.0.2.10" value={host} onChange={(e) => setHost(e.target.value)} /></label>
            <label>SSH 端口 <input aria-label="SSH 端口" type="number" min="1" max="65535" value={port} onChange={(e) => setPort(e.target.value)} /></label>
          </div>
        </fieldset>
      </div>
    </NodeFormModal>
    {creatingCredential && <NodeFormModal open headingId="credential-create-title" title="新建 SSH 凭据" submitting={busy}
      onCancel={() => { setCreatingCredential(false); setInput(newCredential); setError(null); }}
      save={<button type="button" className="button-primary" disabled={busy || !input.name || !input.username || !input.secret} onClick={createCredential}>保存新凭据</button>}>
      <div className="node-onboarding">
        {error && <ErrorBlock error={error} title={error.cause === 'backend_error' ? '凭据创建失败' : '创建结果未知，请先重读凭据清单'} />}
        <fieldset className="credential-fields" disabled={busy}>
          <label>凭据名称 <input aria-label="凭据名称" placeholder="例如 上海节点维护凭据" value={input.name} onChange={e => setInput({ ...input, name: e.target.value })} /></label>
          <label>凭据类型 <select aria-label="凭据类型" value={input.type} onChange={e => setInput({ ...input, type: e.target.value as CreateCredentialInput['type'], secret: '' })}><option value="password">密码</option><option value="private_key">私钥</option></select></label>
          <label>SSH 用户名 <input aria-label="SSH 用户名" autoComplete="off" value={input.username} onChange={e => setInput({ ...input, username: e.target.value })} /></label>
          <label>{input.type === 'password' ? 'SSH 密码' : 'SSH 私钥'} {input.type === 'password'
            ? <input aria-label="SSH 密码" type="password" autoComplete="new-password" placeholder="输入目标节点的 SSH 密码" value={input.secret} onChange={e => setInput({ ...input, secret: e.target.value })} />
            : <textarea aria-label="SSH 私钥" autoComplete="off" spellCheck={false} placeholder="-----BEGIN OPENSSH PRIVATE KEY-----" value={input.secret} onChange={e => setInput({ ...input, secret: e.target.value })} />}</label>
        </fieldset>
        {busy && <p role="status">正在保存凭据…</p>}
      </div>
    </NodeFormModal>}
    {deletingCredential && <CredentialDelete credential={deletingCredential} identity={credentialTargetLabel}
      connectionUrl={id => nodeWorkspaceUrl(id, 'connection', params)} onOpenConnection={cancelForm}
      onCancel={closeDelete} onDeleted={credentialDeleted} onUnchecked={deletionUnchecked} onPendingChange={onDeletePendingChange ?? (() => {})} />}
    {editingCredential && <CredentialEdit credential={editingCredential} identity={credentialTargetLabel} onCancel={() => setEditingCredential(null)}
      onSaved={credentialSaved} onAuthChanged={authChanged} onPendingChange={credentialPending} />}
    <section className="node-onboarding panel" aria-label="节点接入" tabIndex={-1} ref={managementPanel}
      hidden={formMode === 'onboard' || !connectionView || !node}>
      <h2>连接管理</h2>
      {!formMode && message ? <p role="status">{message}</p> : null}
      <details><summary>连接诊断</summary>{node && <p>节点 ID：{node.id} · 凭据 ID：{node.credentialId}</p>}<label>选择管理节点 <select aria-label="选择管理节点" disabled={!nodesReady || busy || installing} value={selected} onChange={(e) => selectNode(e.target.value)}>
        <option value="">请选择节点</option>
        {nodes.map((n) => <option key={n.id} value={n.id} disabled={deletingNodes.includes(n.id)}>{n.alias} · {n.host}:{n.sshPort}</option>)}
      </select></label></details>
      {node && access?.get(node.id)?.workspace && <details><summary>额度与配置</summary><nav className="node-next" aria-label="所选节点的后续配置">
        <a href={`/nodes?quota=${encodeURIComponent(node.id)}#node-quota`}>设置此节点的额度与计量方式</a>
        <Link to={`/nodes/${encodeURIComponent(node.id)}/xray`}>编辑此节点的内核配置</Link>
      </nav></details>}
      {node && access?.get(node.id)?.workspace === false && (() => {
        const task = access.get(node.id)?.original;
        if (task && (task.status !== 'failed' || !['password_login','key_login'].includes(task.phase))) return null;
        return <button type="button" className="button-primary" disabled={!nodesReady || busy || installing || editing}
          onClick={() => { setRetry({node, after:task?.id}); openForm('onboard'); }}>{task ? '更正认证并重试接入' : '接入此节点'}</button>;
      })()}
      {node ? <button disabled={!nodesReady || deletingNodes.includes(node.id) || editingNodes.includes(node.id) || managementNodes.includes(node.id) || busy || installing || managementBusy || pendingCredentials.includes(node.credentialId) || editing || !!editingCredential} onClick={() => { if (nodesReady && !deletingNodes.includes(node.id) && !editingNodes.includes(node.id) && !managementNodes.includes(node.id)) setEditing(true); }}>编辑此节点</button> : null}
      {node && editing ? <NodeEdit key={node.id} refreshKey={refreshKey} blocked={!nodesReady || deletingNodes.includes(node.id) || editingNodes.includes(node.id) || managementNodes.includes(node.id)} onNodePendingChange={(id, pending) => onNodePendingChange?.(id, pending, 'edit')} credentialRefreshKey={credentialRefreshKey} deletingCredentials={deletingCredentials} savingCredentials={savingCredentials} onSavePendingChange={onSavePendingChange} node={node} onCancel={() => setEditing(false)} onSaved={saved => { setEditing(false); setMessage(`节点已持久保存：${saved.ID}`); onUpdated?.(saved); }} /> : null}
      {node && connectionView ? <PersistedNodeManagement displayedTask={visibleReceipt?.id} key={JSON.stringify([node.id, node.host, node.sshPort, node.credentialId])} node={node} credentialVersion={credentials.find(c => c.id === node.credentialId)?.updated_at} refreshKey={refreshKey} authRevision={authRevision} editing={!nodesReady || deletingNodes.includes(node.id) || editingNodes.includes(node.id) || managementNodes.includes(node.id) || editing || editingCredential?.id === node.credentialId || pendingCredentials.includes(node.credentialId)} onNodePendingChange={(id, pending) => onNodePendingChange?.(id, pending, 'management')} onBusyChange={setManagementBusy} onEdit={() => setReceiptRevision((value) => value + 1)} onBootstrapStart={() => { setAcceptedTask(null); setInstalling(true); }} onBootstrapEnd={(task) => { if (active.current && currentSource.current === client && sourceGeneration.current === sourceToken) { setInstalling(false); if (task) setAcceptedTask(task); } }} /> : null}
      {acceptedTask ? <div hidden={acceptedTask.node_id !== selected}><BootstrapTaskReceipt key={`${selected}/${receiptRevision}/${acceptedTask.id}`} accepted={acceptedTask} /></div> : null}
    </section>
  </>;
}

// List and current-row selection adapted from 1Panel node-drawer and SSH
// certification/index at 283ce138. Copyright 1Panel contributors, GPL-3.0 (LICENSE.1panel).
function CredentialList({ items, selected, onSelect, rowActions }: {
  items: CredentialView[]; selected: string; onSelect: (id: string) => void;
  rowActions: (credential: CredentialView) => ReactNode;
}) {
  return <table className="credential-list" aria-label="已保存的 SSH 凭据">
    <thead><tr><th scope="col">名称</th><th scope="col">类型</th><th scope="col">最近更新</th><th scope="col">操作</th></tr></thead>
    <tbody>{items.map(item => {
      const identity = credentialDisambiguator(item, items);
      return <tr key={item.id} data-current={item.id === selected || undefined}>
        <td><button type="button" className="link-button credential-name" aria-pressed={item.id === selected} onClick={() => onSelect(item.id)}>
          {item.name}{identity && <small> · {identity}</small>}
        </button></td>
        <td>{credentialTypeLabel[item.type]}</td>
        <td><time dateTime={item.updated_at}>{new Intl.DateTimeFormat('zh-CN', { dateStyle: 'medium', timeStyle: 'medium', hour12: false }).format(new Date(item.updated_at))}</time></td>
        <td>{rowActions(item)}</td>
      </tr>;
    })}</tbody>
  </table>;
}

const editAuthStatus: Record<EditAuthCheck['status'], string> = {
  verified: '登录成功，只读命令 true 已成功执行', unreachable: '无法连接对端', not_offered: '对端未提供此认证方式',
  rejected: '此认证方式未获接受', additional_auth_required: '对端还要求其他认证', handshake_failed: 'SSH 握手未完成',
  not_required: '对端未要求此认证方式，未验证', command_failed: '已登录，只读命令未成功完成',
};

function PersistedNodeManagement({ displayedTask, node, credentialVersion, authRevision, refreshKey, editing, onNodePendingChange, onBusyChange, onEdit, onBootstrapStart, onBootstrapEnd }: { displayedTask?: string; node: NodeSummary; credentialVersion?: string; authRevision: number; refreshKey: number; editing: boolean; onNodePendingChange: (id: string, pending: boolean) => void; onBusyChange: (busy: boolean) => void; onEdit: () => void; onBootstrapStart: () => void; onBootstrapEnd: (task: TaskRecord | null) => void }) {
  const client = useApiClient();
  const request = useRef(0);
  useEffect(() => {
    request.current++; setBusy(false); onBusyChange(false); setTest(null); setChallenge(null); setError(null); setMessage('');
    setRelease(null); setCore('xray'); setVersion(null); setAPI('127.0.0.1:10085');
    return () => { request.current++; };
  }, [client, authRevision]);
  useEffect(() => { request.current++; setBusy(false); onBusyChange(false); }, [refreshKey]);
  const [busy, setBusy] = useState(false);
  const [error, setError] = useState<ApiError | null>(null);
  const [test, setTest] = useState<SSHTestResult | null>(null);
  const [sshChallenge, setChallenge] = useState<SSHTrustRequired | null>(null);
  const [message, setMessage] = useState('');
  const [releaseChoice, setRelease] = useState<string | null>('');
  const [core, setCore] = useState<'' | VersionedCore>('');
  const [versionChoice, setVersion] = useState<string | null>('');
  const [api, setAPI] = useState('');
  const [catalogRevision, setCatalogRevision] = useState(0);
  const [bootstrapCatalog, setBootstrapCatalog] = useState<{ client: typeof client; core: VersionedCore; result: Result<CoreVersions> } | null>(null);
  useEffect(() => {
    let current = true;
    setBootstrapCatalog(null);
    if (core) {
      client.getCoreVersions(core, 'bootstrap').then(result => {
        if (current) setBootstrapCatalog({ client, core, result });
      });
    }
    return () => { current = false; };
  }, [client, core, catalogRevision]);
  const catalogRead = bootstrapCatalog?.core === core && bootstrapCatalog.client === client ? bootstrapCatalog.result : null;
  // The original form remains available while the new Node release is checked.
  const bootstrapVersions = Object.entries(catalogRead?.ok && catalogRead.value.bootstrap
    ? catalogRead.value.bootstrap
    : core === 'xray' ? { '26.7.28': { node_release: '', available: true } } : {}).map(([version, entry]) => ({ version, ...entry }));
  const nodeReleases = new Map(bootstrapVersions.filter(item => item.node_release).map(item => [item.node_release, item.available]));
  const preferred = catalogRead?.ok ? catalogRead.value.versions.findLast(item =>
    !item.prerelease && bootstrapVersions.some(pair => pair.version === item.version && pair.available && pair.node_release)) : undefined;
  const recommendedPair = bootstrapVersions.find(pair => pair.version === preferred?.version);
  const nodeAssets = 'https://github.com/wcyws/xui/releases';
  const missingAssets = bootstrapVersions.filter(item => item.node_release && !item.available);
  const release = releaseChoice ?? recommendedPair?.node_release ?? '';
  const version = versionChoice ?? recommendedPair?.version ?? '';
  const selectedVersion = bootstrapVersions.find(item => item.version === version);
  const canBootstrap = !busy && !editing && !!test?.command && test.auth && !!core && !!release && !!api &&
    nodeReleases.get(release) !== false && !!selectedVersion?.available &&
    (!selectedVersion.node_release || selectedVersion.node_release === release);
  const [password, setPassword] = useState('');
  const [checks, setChecks] = useState<EditAuthCheck[]>([]);
  const [verifyError, setVerifyError] = useState<ApiError | null>(null);
  const challenge = sshChallenge ?? (verifyError && sshTrustChallenge(verifyError, node.id));
  const [recoveryTarget, setRecoveryTarget] = useState<RecoveryTarget>();
  const [verifiedTarget, setVerifiedTarget] = useState<RecoveryTarget>();
  const [trustRevision, setTrustRevision] = useState(0);
  const verifyRevision = useRef(0);
  useLayoutEffect(() => {
    verifyRevision.current++;
    setVerifiedTarget(undefined);
    setPassword(''); setChecks([]); setVerifyError(null);
  }, [client, credentialVersion, authRevision, refreshKey]);
  const testSSH = async (verifyAuth = false) => {
    if (busy || editing || (verifyAuth && !credentialVersion)) return;
    const token = ++request.current;
    setBusy(true); onBusyChange(true); onNodePendingChange(node.id, true); setTest(null); setChallenge(null); setError(null); setMessage('');
    const revision = verifyRevision.current;
    setChecks([]); setPassword(''); setVerifyError(null); setVerifiedTarget(undefined);
    const result = verifyAuth && credentialVersion
      ? await client.verifyNodeAuth(node.id, { host: node.host, ssh_port: node.sshPort, credential_id: node.credentialId,
          credential_updated_at: credentialVersion, ...(recoveryTarget ? { trust_version: recoveryTarget.trust_version } : {}), ...(password ? { password } : {}) })
      : await client.testNodeSSH(node.id);
    onNodePendingChange(node.id, false);
    if (token !== request.current) return;
    setBusy(false); onBusyChange(false);
    if (verifyAuth && revision !== verifyRevision.current) return;
    if (result.ok) {
      if (Array.isArray(result.value)) {
        setChecks(result.value);
        if (recoveryTarget && recoveryTarget.host === node.host && recoveryTarget.ssh_port === node.sshPort &&
          recoveryTarget.credential_id === node.credentialId && recoveryTarget.credential_updated_at === credentialVersion &&
          (recoveryTarget.login_method === 'publickey'
            ? result.value.length === 1 && result.value[0].source === 'saved' && result.value[0].method === 'publickey' && result.value[0].status === 'verified'
            : result.value.some(c => c.source === 'saved' && c.method === 'publickey' && ['rejected', 'not_offered', 'verified'].includes(c.status)) &&
              result.value.some(c => c.source === 'provided' && c.method === 'password' && c.status === 'verified'))) setVerifiedTarget(recoveryTarget);
      }
      else { setTest(result.value); setMessage('SSH 测试完成。'); }
    } else if (verifyAuth) {
      setVerifyError(result.error);
      const prior = (result.error.details as { checks?: unknown } | undefined)?.checks;
      if (isEditAuthChecks(prior)) setChecks(prior);
    } else {
      setError(result.error); setChallenge(sshTrustChallenge(result.error, node.id));
    }
  };
  const confirm = async () => {
    const token = ++request.current;
    if (!challenge || busy || editing) return;
    setBusy(true); onBusyChange(true); onNodePendingChange(node.id, true); setError(null); setMessage('');
    const result = await client.confirmHostKey(node.id, { expected_version: challenge.trusted.version, ...challenge.observed });
    onNodePendingChange(node.id, false);
    if (token !== request.current) return;
    setBusy(false); onBusyChange(false); setChallenge(null); setVerifyError(null); setTest(null);
    if (result.ok) { setVerifiedTarget(undefined); setTrustRevision(n => n + 1); setMessage('信任已保存，请再次测试 SSH'); }
    else { setError(result.error); setMessage('请再次显式测试 SSH，取得当前候选。'); }
  };
  const bootstrap = async () => {
    if (!canBootstrap || !core) return;
    const token = ++request.current;
    setBusy(true); onBusyChange(true); onNodePendingChange(node.id, true); setError(null); setMessage(''); onBootstrapStart();
    const result = await client.bootstrapNode(node.id, { node_release: release, core: { type: core, version, api_address: api } });
    onNodePendingChange(node.id, false);
    onBootstrapEnd(token === request.current && result.ok ? result.value : null);
    if (token !== request.current) return;
    setBusy(false); onBusyChange(false);
    if (result.ok) { setMessage('初始化已接受，尚未确认管理安装完成。'); }
    else setError(result.error);
  };
  return <section aria-label="已保存节点管理">
    {busy ? <p role="status">请求处理中…</p> : null}
    {error ? <><ErrorBlock error={error} title="管理动作失败" /><p>{error.code} {error.requestId}</p></> : null}
    {message ? <p role="status">{message}</p> : null}
    <SavedPasswordPolicy displayedTask={displayedTask} key={node.id} node={node} blocked={busy || editing} refreshKey={refreshKey} targetRevision={JSON.stringify([trustRevision, credentialVersion, authRevision])} onTarget={setRecoveryTarget} verified={verifiedTarget} />
    <button disabled={busy || editing} onClick={() => testSSH()}>测试 SSH 连接</button>
    <details><summary>复核已保存节点的认证</summary><fieldset aria-label="复核已保存节点的认证" disabled={busy || editing || !credentialVersion}>
      <label>本次登录密码（可选） <input type="password" autoComplete="new-password" value={password}
        onChange={e => { setPassword(e.target.value); setChecks([]); setVerifiedTarget(undefined); }} /></label>
      <button onClick={() => testSSH(true)}>复核 SSH 认证</button>
    </fieldset></details>
    {verifyError && <ErrorBlock error={verifyError} title="认证复核失败" />}
    {checks.length > 0 && <ul aria-label="认证复核结果">{checks.map(c => <li key={c.source}>
      {c.source === 'provided' ? '本次密码' : c.method === 'publickey' ? '已存私钥' : '已存密码'}：{editAuthStatus[c.status]}
    </li>)}</ul>}
    {test ? <pre>{JSON.stringify(test, null, 2)}</pre> : null}
    {challenge ? <SSHTrustConfirmation challenge={challenge} busy={busy || editing} onConfirm={confirm} onCancel={() => { setChallenge(null); setVerifyError(null); setMessage('已取消确认，信任未更改。'); }} /> : null}
    <details><summary>手动初始化管理环境</summary>
    <fieldset disabled={busy || editing}>
      <legend>初始化管理环境</legend>
      <p>节点组件提供中心使用的管理服务与命令行工具；代理内核负责运行代理。默认组合来自项目支持清单与可用的节点安装资产。系统会拒绝覆盖无法识别的已有安装。</p>
      <label>节点组件版本 <select aria-label="节点组件版本" value={release} onChange={(e) => {
        setRelease(e.target.value);
        if (selectedVersion?.node_release && selectedVersion.node_release !== e.target.value) setVersion('');
        onEdit();
      }}>
        <option value="">请选择精确版本</option>
        {core !== 'sing-box' ? <><option value="v0.1.6">v0.1.6</option><option value="v0.1.3">v0.1.3</option></> : null}
        {[...nodeReleases].map(([tag, available]) => <option key={tag} value={tag} disabled={!available}>{tag}{available ? '' : '（暂不可用）'}</option>)}
      </select></label>
      <label>内核类型 <select aria-label="内核类型" value={core} onChange={(e) => {
        const type = e.target.value as typeof core;
        setCore(type);
        if (type === 'sing-box' || core === 'sing-box') setRelease(type ? null : '');
        setVersion(type ? null : '');
        if (!releaseChoice && type === 'xray') setRelease(null);
        onEdit();
      }}><option value="">请选择内核</option><option value="xray">xray</option><option value="sing-box">sing-box</option></select></label>
      <label>内核版本 <select aria-label="内核版本" value={version} onChange={(e) => {
        const nextVersion = e.target.value;
        const nextPair = bootstrapVersions.find(item => item.version === nextVersion);
        setVersion(nextVersion);
        if (core === 'sing-box' && nextPair?.node_release && nextPair.node_release !== release) setRelease('');
        onEdit();
      }}>
        <option value="">请选择精确版本</option>
        {bootstrapVersions.map(item => <option key={item.version} value={item.version}
          disabled={!item.available || (core !== 'sing-box' && !!item.node_release && item.node_release !== release)}>
          {item.version}{item.node_release ? `（需 ${item.node_release}${item.available ? '' : '，组件暂不可用'}）` : ''}
        </option>)}
      </select></label>
      {core && !catalogRead && <p role="status">正在核对节点安装资产…</p>}
      {catalogRead && (!recommendedPair || missingAssets.length > 0) && <div className="setup-note">
        {catalogRead.ok ? <p>{recommendedPair ? '部分版本的节点安装资产未通过本次核验。' : '当前未取得可用的推荐组合。'}</p> :
          <ErrorBlock error={catalogRead.error} title="节点安装资产核验失败" />}
        {missingAssets.length > 0 && <ul>{missingAssets.map(item => <li key={item.version}>
          {core} {item.version} 需要节点组件 <a href={nodeAssets + '/tag/' + encodeURIComponent(item.node_release)}>{item.node_release}</a>
        </li>)}</ul>}
        <div className="node-next">
          <a href={nodeAssets}>打开 XUI 节点组件发布页</a>
          <button type="button" onClick={() => { setBootstrapCatalog(null); setCatalogRevision(value => value + 1); }}>重新核对安装版本</button>
        </div>
      </div>}
      <label>内核 API 地址 <input aria-label="内核 API 地址" value={api} onChange={(e) => { setAPI(e.target.value); onEdit(); }} /></label>
      <button disabled={!canBootstrap} onClick={bootstrap}>开始初始化</button>
    </fieldset>
    {core ? <CoreVersionReadback key={core} core={core} catalog={catalogRead?.ok ? catalogRead.value : null} /> : null}</details>

  </section>;
}

function CoreVersionReadback({ core, catalog }: { core: VersionedCore; catalog: CoreVersions | null }) {
  const client = useApiClient();
  const [read, setRead] = useState(0);
  const [response, setResponse] = useState<{ client: typeof client; read: number; result: Result<OfficialCoreVersions> } | null>(null);
  useEffect(() => {
    if (read === 0) return;
    let current = true;
    void client.getOfficialCoreVersions(core).then(result => {
      if (current) setResponse({ client, read, result });
    });
    return () => { current = false; };
  }, [client, core, read]);
  const result = response?.client === client && response.read === read ? response.result : null;
  const pending = read > 0 && !result;

  return <section aria-label="内核版本核对">
    {catalog ? <p>项目支持的 {core} 版本：{catalog.versions.map(version => version.tag).join('、')} · 清单读取时间 <time>{catalog.read_at}</time></p> : null}
    <p>官方发布列表用于核对上游版本。此页面的安装选项仍以 XUI 的节点组件配对和资产核验为准。</p>
    <button type="button" disabled={pending} onClick={() => setRead(read + 1)}>刷新官方版本</button>
    {pending ? <p role="status">正在读取官方版本…</p> : null}
    {result?.ok ? <OfficialCoreVersionList observation={result.value} /> : null}
    {result?.ok === false ? <ErrorBlock error={result.error} title="官方版本读取失败" /> : null}
  </section>;
}

function BootstrapTaskReceipt({ accepted }: { accepted: TaskRecord }) {
  const client = useApiClient();
  const request = useRef(0);
  const [task, setTask] = useState(accepted);
  const [read, setRead] = useState(false);
  const [busy, setBusy] = useState(false);
  const [error, setError] = useState<ApiError | null>(null);
  useEffect(() => { request.current++; setBusy(false); setRead(false); setError(null); return () => { request.current++; }; }, [client]);
  const refreshTask = async () => {
    if (!task || busy) return;
    const token = ++request.current;
    setBusy(true); setError(null); setRead(false);
    const result = await client.getTaskRecord(task.id);
    if (token !== request.current) return;
    setBusy(false);
    if (result.ok && result.value.id === accepted.id && result.value.kind === accepted.kind && result.value.node_id === accepted.node_id) { setTask(result.value); setRead(true); }
    else setError(result.ok ? { phase: 'fetch', cause: 'invalid_response', message: '任务目标不匹配' } : result.error);
  };
  return <section aria-label="本次初始化任务">
      <h3>已接受任务 · 原目标 {accepted.node_id}</h3>
      {error ? <><ErrorBlock error={error} title="任务读取失败" /><p>{error.code} {error.requestId}</p></> : null}
      <button disabled={busy} onClick={refreshTask}>读取本次任务</button>
      <p>{!read ? '已接受；请手动读取本次任务。' : task.phase === 'unknown' ? '结果未知；不要自动重放安装。' : task.status === 'succeeded' && task.phase === 'completed' ? '本次管理基础安装完成（已纳管）；不代表业务配置已应用。' : task.status === 'failed' ? '本次安装失败；保留真实阶段与结果。' : '尚未确认管理安装完成。'}</p>
      <dl>{(['id', 'kind', 'node_id', 'status', 'phase', 'progress', 'created_at', 'updated_at', 'payload'] as const).map((field) => <div key={field}><dt>{taskFieldLabels[field]}</dt><dd>{field === 'payload' ? <pre>{JSON.stringify(task.payload, null, 2)}</pre> : field === 'status' || field === 'phase' ? stateLabel(task[field]) : String(task[field] ?? '—')}</dd></div>)}</dl>
    </section>;
}
