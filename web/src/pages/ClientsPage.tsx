import { AllClientsExportDialog } from '../features/export/AllClientsExportDialog';
import { SubscriptionExportDialog } from '../features/export/SubscriptionExportDialog';
import { ClientIdentityEditor } from '../features/clients/ClientIdentityEditor';
import { ClientDeletePanel } from '../features/clients/ClientDeletePanel';
import { ClientBindingPatchPanel } from '../features/clients/ClientBindingPatchPanel';
import { ClientUnassignPanel } from '../features/clients/ClientUnassignPanel';
import type { ClientDeleteReport, StaticExportRequest, NodeClientBindingPatch } from '../api/types';
import { ClientResetPanel } from '../features/traffic/ClientResetPanel';
import { ClientSyncPanel } from '../features/traffic/ClientSyncPanel';
import { ClientCyclePanel } from '../features/traffic/ClientCyclePanel';
import { ClientObservationPanel } from '../features/traffic/ClientObservationPanel';
import { ClientTrafficPanel } from '../features/traffic/ClientTrafficPanel';
import { ClientPolicyEditor } from '../features/traffic/ClientPolicyEditor';
import { Fragment, useCallback, useEffect, useMemo, useRef, useState, type FormEvent } from 'react';
import { Link } from 'react-router-dom';
import { ApiProvider, useApiClient, type ApiClient, type ApiError, type CreateClientInput, type GlobalClient, type DraftView, type NodeClientBinding, type ClientPatch, type NodeSummary } from '../api';
import { useNodes } from '../hooks/useApiData';
import { EmptyState, ErrorBlock, PageHeader, Spinner } from '../components';

const identityFields: [keyof CreateClientInput, string][] = [
  ['id', '客户端 ID'], ['name', '显示名称'], ['email', '显示邮箱'],
  ['vless_uuid', 'VLESS UUID'], ['hy2_auth', 'HY2 认证'], ['xray_user_stat_identity', 'Xray 统计标识'],
];
const emptyIdentity: CreateClientInput = { id: '', name: '', email: '', vless_uuid: '', hy2_auth: '', xray_user_stat_identity: '' };

function OperationError({ error }: { error: ApiError | null }) {
  return error ? <>
    <ErrorBlock error={error} title="客户端操作失败" />
    <pre className="draft-json">{JSON.stringify({ code: error.code, request_id: error.requestId, details: error.details }, null, 2)}</pre>
  </> : null;
}

export function ClientsPage() {
  const api = useApiClient();
  const nodes = useNodes();
  const [zipClients, setZIPClients] = useState<StaticExportRequest[]>([]);
  const [zipVersion, setZIPVersion] = useState(0);
  const invalidateZIP = useCallback(() => setZIPVersion(v => v + 1), []);
  const addToZIP = useCallback((input: StaticExportRequest) => {
    invalidateZIP();
    setZIPClients(values => values.some(v => v.client_id === input.client_id) ? values.map(v => v.client_id === input.client_id ? input : v) : [...values, input]);
  }, [invalidateZIP]);
  useEffect(() => { setZIPClients([]); invalidateZIP(); }, [api, invalidateZIP]);
  const identityDrafts = useRef(new Map<string, Required<ClientPatch>>());
  const [input, setInput] = useState(emptyIdentity);
  const [lookupId, setLookupId] = useState('');
  const [identity, setIdentity] = useState<GlobalClient | null>(null);
  const [nodeId, setNodeId] = useState('');
  const [pending, setPending] = useState<string | null>(null);
  const [error, setError] = useState<ApiError | null>(null);
  const [created, setCreated] = useState(false);
  const [deleted, setDeleted] = useState<ClientDeleteReport | null>(null);
  const [list, setList] = useState<GlobalClient[] | null>(null);
  const [listLoading, setListLoading] = useState(true);
  const [listError, setListError] = useState<ApiError | null>(null);
  const [keyword, setKeyword] = useState('');
  const [listSelection, setListSelection] = useState(false);
  const bindingHeading = useRef<HTMLHeadingElement>(null);
  const quotaDetails = useRef<HTMLDetailsElement>(null);
  const listRequest = useRef(0);
  const lifetime = useRef(0);
  const request = useRef(0);
  async function reloadList() {
    invalidateZIP();
    const token = ++listRequest.current;
    setListLoading(true);
    setListError(null);
    const result = await api.listClients();
    if (token !== listRequest.current) return;
    if (result.ok) setList(result.value);
    else setListError(result.error);
    setListLoading(false);
  }
  useEffect(() => {
    setList(null);
    setDeleted(null);
    void reloadList();
    return () => { request.current++; listRequest.current++; lifetime.current++; };
  }, [api]);

  function changeTarget(id: string) {
    invalidateZIP();
    request.current++;
    setLookupId(id);
    setIdentity(null);
    setNodeId('');
    setError(null);
    setPending(null);
    setCreated(false);
    setDeleted(null);
  }
  async function loadIdentity(create: boolean, pickedId?: string) {
    invalidateZIP();
    const currentLifetime = lifetime.current;
    const token = ++request.current;
    setListSelection(pickedId !== undefined);
    const clientId = pickedId ?? lookupId;
    if (pickedId !== undefined) setLookupId(pickedId);
    setIdentity(null);
    setNodeId('');
    setError(null);
    setCreated(false);
    setDeleted(null);
    setPending(create ? '正在创建身份' : '正在读取身份');
    const result = create ? await api.createClient(input) : await api.getClient(clientId);
    if (create && result.ok && currentLifetime === lifetime.current) void reloadList();
    if (token !== request.current) return;
    if (result.ok) {
      setIdentity(result.value);
      setLookupId(result.value.id);
      setCreated(create);
    } else setError(result.error);
    setPending(null);
  }
  // Adapt the public NodePicker's keyword matching to the saved user directory.
  const query = keyword.trim().toLowerCase();
  const visibleClients = list?.filter(client => [client.id, client.name, client.email].some(value => value.toLowerCase().includes(query)));
  const selectedNode = nodes.data?.find(node => node.id === nodeId);
  const identityFeedback = <>
    {pending ? <Spinner label={`${pending}…`} /> : null}
    <OperationError error={error} />
  </>;

  return <div className="page">
    <PageHeader title="用户" />
    <section id="client-list" className="panel client-workspace" aria-label="已保存客户端列表">
      <div className="client-list-toolbar">
        <label>按名称、ID 或邮箱查找
          <input type="search" aria-label="按名称、ID 或邮箱查找" value={keyword} onChange={event => setKeyword(event.target.value)} />
        </label>
        <button type="button" disabled={listLoading} onClick={reloadList}>刷新客户端列表</button>
      </div>
      {listLoading ? <Spinner label="正在读取已保存的客户端…" /> : null}
      <OperationError error={listError} />
      {!listLoading && !listError && list?.length === 0 ? <EmptyState>暂无已保存的客户端。</EmptyState> : null}
      {!listLoading && !listError && !!list?.length && visibleClients?.length === 0 ? <EmptyState>没有匹配的用户。</EmptyState> : null}
      {!listLoading && !listError && !!visibleClients?.length ? <table className="node-table client-list-table">
        <thead><tr><th>ID</th><th>名称</th><th>邮箱</th><th>操作</th></tr></thead>
        <tbody>{visibleClients.map((client) => <tr key={client.id}>
          <td className="mono">{client.id}</td><td>{client.name}</td><td>{client.email}</td>
          <td><button type="button" aria-label={`选择客户端 ${client.id}`} aria-pressed={identity?.id === client.id} onClick={() => {
            void loadIdentity(false, client.id);
            bindingHeading.current?.focus();
          }}>选择</button></td>
        </tr>)}</tbody>
      </table> : null}
    </section>
    <section id="client-binding" className="panel client-workspace" aria-label="节点绑定工作区">
      <div className="client-workspace-heading">
        <h2 ref={bindingHeading} tabIndex={-1}>节点绑定与订阅</h2>
        {identity && <a href="#client-list">返回用户清单</a>}
      </div>
      {listSelection && identityFeedback}
      {identity ? <>
        <div className="client-target">
          <div>
            <span className="muted">当前用户</span>
            <strong>{identity.name}</strong>
            <span className="mono">{identity.id}</span>
            <span>{identity.email}</span>
          </div>
          <div>
            {nodes.loading ? <Spinner label="正在读取已保存的节点…" /> : null}
            {nodes.error ? <OperationError error={nodes.error} /> : null}
            <label className="draft-node-selector">选择节点
              <select aria-label="已保存节点" value={nodeId} disabled={nodes.loading || !!nodes.error} onChange={event => { invalidateZIP(); setNodeId(event.target.value); }}>
                <option value="">请选择已保存的节点</option>
                {nodes.data?.map(node => <option key={node.id} value={node.id}>{node.alias} · {node.host} ({node.id})</option>)}
              </select>
            </label>
            {nodes.data?.length === 0 ? <EmptyState>暂无已保存的节点。</EmptyState> : null}
            {selectedNode && <>
              <strong>{selectedNode.alias}</strong>
              <span>管理地址 {selectedNode.host}</span>
              <span className="mono">{selectedNode.id}</span>
            </>}
          </div>
        </div>
        {nodeId ? <BindingEditor key={JSON.stringify([identity.id, nodeId])} client={identity} nodeId={nodeId} node={selectedNode} onAddToZIP={addToZIP} onInvalidate={invalidateZIP} /> : null}
        <nav className="node-next" aria-label="当前客户端设置">
          <a href="#client-policy" onClick={() => { if (quotaDetails.current) quotaDetails.current.open = true; }}>设置客户端额度 B</a>
          <Link to={nodeId ? `/deployments?node_id=${encodeURIComponent(nodeId)}` : '/deployments'}>前往部署应用</Link>
        </nav>
      </> : !pending && !error ? <p className="muted">从清单选择用户后，可读写节点绑定并导出订阅。</p> : null}
    </section>
    {deleted ? <section className="panel" aria-label="客户端删除结果">
      <h2>客户端 {deleted.client_id} 已删除</h2>
      <p role="status">中心身份已删除。此次操作尚未下发，节点应用情况待核实。</p>
      <p>此次删除涉及以下所有绑定节点，包括已停用的绑定：</p>
      {deleted.affected_node_ids.length === 0 ? <p>删除时没有绑定。</p> : <ul>{deleted.affected_node_ids.map((id) => <li key={id}>
        <span className="mono">{id}</span>{' '}
        <Link to={`/nodes/${encodeURIComponent(id)}/xray`}>编译已保存的配置</Link>{' '}
        <Link to="/deployments">前往部署应用</Link>
      </li>)}</ul>}
    </section> : null}
    <details className="editor-group client-workspace" aria-label="身份工作区">
      <summary>身份管理</summary>
      <p className="muted">请分别填写六项信息。客户端 ID、显示邮箱、协议凭据和统计标识使用各自的值。</p>
      <form aria-label="创建身份" onSubmit={(event) => { event.preventDefault(); return loadIdentity(true); }}>
        <fieldset disabled={!!pending} className="client-fields">
          {identityFields.map(([key, label]) => <label key={key}>{label}
            <input aria-label={label} type={key === 'hy2_auth' ? 'password' : 'text'} value={input[key]} required
              onChange={(event) => setInput({ ...input, [key]: event.target.value })} />
          </label>)}
        </fieldset>
        <button type="submit" disabled={!!pending || identityFields.some(([key]) => input[key] === '')}>创建身份</button>
      </form>
      <form aria-label="读取身份" className="client-lookup" onSubmit={(event) => { event.preventDefault(); return loadIdentity(false); }}>
        <label>完整客户端 ID
          <input aria-label="完整客户端 ID" value={lookupId} required onChange={(event) => changeTarget(event.target.value)} />
        </label>
        <button type="submit" disabled={!!pending || lookupId === ''}>读取身份</button>
      </form>
      {!listSelection && identityFeedback}
      {identity ? <>
        <h3>已保存的身份</h3>
        <p role="status">{created ? '身份已保存到中心，尚未下发到任何节点。' : '已读取中心身份，尚未核对节点应用情况。'}</p>
        <dl className="kv">
          {identityFields.map(([key, label]) => <Fragment key={key}><dt>{label}</dt><dd className="mono">{identity[key]}</dd></Fragment>)}
          <dt>创建时间</dt><dd>{identity.created_at}</dd>
          <dt>更新时间</dt><dd>{identity.updated_at}</dd>
        </dl>
        <div onChangeCapture={invalidateZIP} onSubmitCapture={invalidateZIP}><ClientIdentityEditor key={`identity:${identity.id}`} client={identity} drafts={identityDrafts} onSaved={saved => {
          setIdentity(saved.client);
          setCreated(false);
          void reloadList();
        }} /></div>
        <div onClickCapture={invalidateZIP}><ClientDeletePanel key={`delete:${identity.id}`} client={identity} onDeleted={report => {
          identityDrafts.current.delete(report.client_id);
          request.current++;
          setIdentity(null);
          setLookupId('');
          setNodeId('');
          setError(null);
          setPending(null);
          setCreated(false);
          setDeleted(report);
          void reloadList();
        }} /></div>
      </> : null}
    </details>
    {identity ? <>
      <details className="editor-group" ref={quotaDetails}>
        <summary>客户端额度 B</summary>
        <ClientPolicyEditor key={identity.id} clientId={identity.id} />
      </details>
      <details className="editor-group">
        <summary>用量、同步与周期</summary>
        <ClientTrafficPanel key={`traffic:${identity.id}`} clientId={identity.id} />
        <ClientObservationPanel clientId={identity.id} />
        <ClientSyncPanel clientId={identity.id} />
        <ClientCyclePanel clientId={identity.id} />
        <ClientResetPanel key={`reset:${identity.id}`} clientId={identity.id} />
      </details>
    </> : null}
    <details className="editor-group">
      <summary>批量订阅 ZIP（{zipClients.length}）</summary>
      <AllClientsExportDialog clients={zipClients} version={zipVersion}
        onRemove={id => { invalidateZIP(); setZIPClients(values => values.filter(v => v.client_id !== id)); }}
        onClear={() => { invalidateZIP(); setZIPClients([]); }} />
    </details>
  </div>;
}

function BindingEditor({ client, nodeId, node, onAddToZIP, onInvalidate }: { client: GlobalClient; nodeId: string; node: NodeSummary | undefined; onAddToZIP: (input: StaticExportRequest) => void; onInvalidate: () => void }) {
  const clientId = client.id;
  const api = useApiClient();
  const [view, setView] = useState<DraftView | null>(null);
  const [inboundIds, setInboundIds] = useState<string[]>([]);
  const [enabled, setEnabled] = useState('');
  const [binding, setBinding] = useState<NodeClientBinding | null>(null);
  const [saved, setSaved] = useState(false);
  const [pending, setPending] = useState<string | null>('正在读取绑定');
  const [error, setError] = useState<ApiError | null>(null);
  const [unassigning, setUnassigning] = useState(false);
  const [exporting, setExporting] = useState(false);
  const [readVersion, setReadVersion] = useState(0);
  const busy = useRef(false);
  const request = useRef(0);

  function begin(label: string) {
    onInvalidate();
    setPending(label);
    setError(null);
    setSaved(false);
    busy.current = true;
    return ++request.current;
  }
  async function reload() {
    if (busy.current) return;
    const token = begin('正在读取绑定');
    const result = await api.getDraft(nodeId);
    if (token !== request.current) return;
    if (result.ok) {
      setView(result.value);
      const current = result.value.node_clients.find(({ ClientID, Binding }) =>
        ClientID === clientId && Binding.ClientID === clientId && Binding.NodeID === nodeId)?.Binding;
      setInboundIds(current?.InboundIDs ?? []);
      setEnabled(current ? String(current.Enabled) : '');
      setBinding(current ? { node_id: current.NodeID, client_id: current.ClientID, inbound_ids: current.InboundIDs ?? [],
        enabled: current.Enabled, created_at: current.CreatedAt, updated_at: current.UpdatedAt } : null);
      setReadVersion(version => version + 1);
    } else setError(result.error);
    busy.current = false;
    setPending(null);
  }
  useEffect(() => {
    busy.current = false;
    setView(null); setBinding(null); setInboundIds([]); setEnabled(''); setExporting(false);
    setUnassigning(false);
    void reload();
    return () => { request.current++; };
  }, [api, clientId, nodeId]);

  async function save(event: FormEvent) {
    event.preventDefault();
    if (enabled === '' || busy.current) return;
    const token = begin('正在保存绑定');
    const result = await api.assignClient(clientId, { node_id: nodeId, inbound_ids: inboundIds, enabled: enabled === 'true' });
    if (token !== request.current) return;
    if (result.ok) {
      setBinding(result.value);
      setInboundIds(result.value.inbound_ids);
      setEnabled(String(result.value.enabled));
      setReadVersion(version => version + 1);
      setSaved(true);
    } else setError(result.error);
    busy.current = false;
    setPending(null);
  }
  async function patchBinding(patch: NodeClientBindingPatch) {
    if (busy.current || !binding) return null;
    const token = begin('正在保存绑定字段');
    const result = await api.updateNodeClientBinding(nodeId, clientId, patch);
    if (token !== request.current) return null;
    if (result.ok) { setBinding(result.value); setSaved(true); }
    else setError(result.error);
    busy.current = false;
    setPending(null);
    return result;
  }
  const exportApi = useMemo(() => {
    const consumer = Object.create(api) as ApiClient;
    consumer.exportStaticSubscription = async input => {
      const token = request.current;
      busy.current = true;
      setExporting(true);
      try { return await api.exportStaticSubscription(input); }
      finally {
        if (token === request.current) { busy.current = false; setExporting(false); }
      }
    };
    return consumer;
  }, [api]);
  const inbounds = view?.draft.document.inbounds ?? [];
  const missing = inboundIds.filter((id) => !inbounds.some((inbound) => inbound.id === id));
  return <div className="draft-editor">
    <div className="draft-actions">
      <button type="button" disabled={!!pending || unassigning || exporting} onClick={reload}>重新读取已保存的绑定</button>
    </div>
    {pending ? <Spinner label={`${pending}…`} /> : null}
    <OperationError error={error} />
    {error ? <p>尚未确认保存。编辑内容已保留，请先重新读取绑定，核对中心状态后再决定是否保存。</p> : null}
    {view ? <>
      <p role="status">{saved ? '绑定已保存到中心，尚未下发。' : '已读取中心状态，尚未核对节点应用情况。'}</p>
      {binding ? <>
        <dl className="kv client-binding-summary" aria-label="中心保存的绑定">
          <dt>已保存状态</dt><dd>{binding.enabled ? '启用' : '停用'}</dd>
          <dt>已保存入站</dt><dd className="mono">{binding.inbound_ids.length > 0 ? binding.inbound_ids.join('、') : '无'}</dd>
        </dl>
        <fieldset className="client-subscription" disabled={exporting}><ApiProvider client={exportApi}>
          <SubscriptionExportDialog clientId={clientId} nodeId={nodeId} clientName={client.name} node={node} binding={binding} inbounds={inbounds} identityVersion={client.updated_at} disabled={!!pending || unassigning} onAddToZIP={onAddToZIP} onInvalidate={onInvalidate} />
        </ApiProvider></fieldset>
      </> : <p className="muted">此用户在当前节点上还没有已保存的绑定。</p>}
      <form className="client-binding-form" aria-label="保存绑定" onSubmit={save}>
        <fieldset disabled={!!pending || unassigning || exporting} className="client-binding-fields">
          <legend>已保存草稿中的入站</legend>
          {inbounds.length === 0 ? <EmptyState>此节点还没有可用的已保存入站。</EmptyState> : null}
          {inbounds.map((inbound) => <label className="client-inbound" key={inbound.id}>
            <input type="checkbox" aria-label={`入站 ${inbound.id}`} checked={inboundIds.includes(inbound.id)} onChange={(event) =>
              setInboundIds(event.target.checked ? [...inboundIds, inbound.id] : inboundIds.filter((id) => id !== inbound.id))} />
            {inbound.tag} · {inbound.protocol} ({inbound.id})
          </label>)}
          {missing.map((id) => <label className="client-inbound" key={id}>
            <input type="checkbox" aria-label={`不可用的入站 ${id}`} checked onChange={() => setInboundIds(inboundIds.filter((value) => value !== id))} />
            此草稿中缺少已保存的引用： {id}。请手动移除，或在 Xray 页查看编译错误。
          </label>)}
          <label className="draft-node-selector">绑定启用状态
            <select aria-label="绑定启用状态" value={enabled} required onChange={(event) => setEnabled(event.target.value)}>
              <option value="">请选择启用或停用</option>
              <option value="true">启用</option><option value="false">停用</option>
            </select>
          </label>
        </fieldset>
        <button type="submit" className="button-primary" disabled={!!pending || unassigning || exporting || enabled === '' || missing.length > 0}>保存绑定</button>
      </form>
      <details className="editor-group">
        <summary>绑定详情与进阶操作</summary>
        <Link to={`/nodes/${encodeURIComponent(nodeId)}/xray`}>打开内核配置并编译已保存的草稿</Link>
        {binding ? <>
          <details><summary>已保存的绑定</summary>
            <pre className="draft-json" aria-label="已保存的绑定">{JSON.stringify(binding, null, 2)}</pre>
          </details>
          <ClientBindingPatchPanel key={readVersion} binding={binding} inbounds={inbounds} disabled={!!pending || unassigning || exporting} onSave={patchBinding} />
        </> : null}
        {node ? <ClientUnassignPanel client={client} node={node} disabled={!!pending || exporting || !binding}
          onPending={value => { onInvalidate(); busy.current = value; setUnassigning(value); }} onUnassigned={() => {
            request.current++;
            setBinding(null);
            setSaved(false);
            setView(current => current ? { ...current, node_clients: current.node_clients.filter(item => item.ClientID !== clientId) } : current);
          }} /> : null}
      </details>
    </> : null}
  </div>;
}
