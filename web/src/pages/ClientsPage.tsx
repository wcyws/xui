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
  async function loadIdentity(create: boolean, clientId = lookupId) {
    invalidateZIP();
    const currentLifetime = lifetime.current;
    const token = ++request.current;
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
  return <div className="page">
    <PageHeader title="客户端" subtitle="创建、读取或编辑全局身份，并管理各节点独立的入站绑定。" />
    <section className="panel" aria-label="已保存客户端列表">
      <div className="draft-actions">
        <h2>已保存的客户端</h2>
        <button type="button" disabled={listLoading} onClick={reloadList}>刷新客户端列表</button>
      </div>
      <p className="muted">首次分配访问权限时，先创建或选择身份。在“节点绑定”中选择节点、已保存的业务入站和绑定启用状态。保存绑定后，请在“客户端额度 B 流量策略”中填写额度并选择启用或停用，再前往部署应用。</p>
      {listLoading ? <Spinner label="正在读取已保存的客户端…" /> : null}
      <OperationError error={listError} />
      {!listLoading && !listError && list?.length === 0 ? <EmptyState>暂无已保存的客户端。</EmptyState> : null}
      {!listLoading && !listError && list && list.length > 0 ? <table className="node-table">
        <thead><tr><th>ID</th><th>名称</th><th>邮箱</th><th>操作</th></tr></thead>
        <tbody>{list.map((client) => <tr key={client.id}>
          <td className="mono">{client.id}</td><td>{client.name}</td><td>{client.email}</td>
          <td><button type="button" aria-label={`选择客户端 ${client.id}`} onClick={() => {
            changeTarget(client.id);
            void loadIdentity(false, client.id);
          }}>选择</button></td>
        </tr>)}</tbody>
      </table> : null}
    </section>
    {identity && <nav className="node-next" aria-label="当前客户端设置"><a href="#client-binding">设置节点绑定</a><a href="#client-policy">设置客户端额度 B</a><a href="/deployments">前往部署应用</a></nav>}
    <AllClientsExportDialog clients={zipClients} version={zipVersion}
      onRemove={id => { invalidateZIP(); setZIPClients(values => values.filter(v => v.client_id !== id)); }}
      onClear={() => { invalidateZIP(); setZIPClients([]); }} />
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
    <section className="panel client-workspace" aria-label="身份工作区">
      <h2>全局身份</h2>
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
      {pending ? <Spinner label={`${pending}…`} /> : null}
      <OperationError error={error} />
      {identity ? <>
        <h3>已保存的身份</h3>
        <p role="status">{created ? '身份已保存到中心，尚未下发到任何节点。' : '已读取中心身份，尚未核对节点应用情况。'}</p>
        <dl className="kv">
          {identityFields.map(([key, label]) => <Fragment key={key}><dt>{label}</dt><dd className="mono">{identity[key]}</dd></Fragment>)}
          <dt>创建时间</dt><dd>{identity.created_at}</dd>
          <dt>更新时间</dt><dd>{identity.updated_at}</dd>
        </dl>
      </> : null}
    </section>
    {identity ? <div onChangeCapture={invalidateZIP} onSubmitCapture={invalidateZIP}><ClientIdentityEditor key={`identity:${identity.id}`} client={identity} drafts={identityDrafts} onSaved={(saved) => {
      setIdentity(saved.client);
      setCreated(false);
      void reloadList();
    }} /></div> : null}
    {identity ? <div onClickCapture={invalidateZIP}><ClientDeletePanel key={`delete:${identity.id}`} client={identity} onDeleted={(report) => {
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
    }} /></div> : null}
    {identity ? <ClientResetPanel key={`reset:${identity.id}`} clientId={identity.id} /> : null}
    {identity ? <ClientSyncPanel clientId={identity.id} /> : null}
    {identity ? <ClientCyclePanel clientId={identity.id} /> : null}
    {identity ? <ClientObservationPanel clientId={identity.id} /> : null}
    {identity ? <ClientTrafficPanel key={`traffic:${identity.id}`} clientId={identity.id} /> : null}
    {identity ? <ClientPolicyEditor key={identity.id} clientId={identity.id} /> : null}
    {identity ? <section id="client-binding" className="panel client-workspace" aria-label="节点绑定工作区">
      <h2>节点绑定</h2>
      <p className="muted">每个节点分别保存完整入站列表和启用状态。此处修改仅保存到中心。</p>
      {nodes.loading ? <Spinner label="正在读取已保存的节点…" /> : null}
      {nodes.error ? <OperationError error={nodes.error} /> : null}
      <label className="draft-node-selector">已保存节点
        <select aria-label="已保存节点" value={nodeId} disabled={nodes.loading || !!nodes.error} onChange={(event) => { invalidateZIP(); setNodeId(event.target.value); }}>
          <option value="">请选择已保存的节点</option>
          {nodes.data?.map((node) => <option key={node.id} value={node.id}>{node.alias} · {node.host} ({node.id})</option>)}
        </select>
      </label>
      {nodes.data?.length === 0 ? <EmptyState>暂无已保存的节点。</EmptyState> : null}
      {nodeId ? <BindingEditor key={JSON.stringify([identity.id, nodeId])} client={identity} nodeId={nodeId} node={nodes.data?.find((node) => node.id === nodeId)} onAddToZIP={addToZIP} onInvalidate={invalidateZIP} /> : null}
    </section> : null}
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
      const current = result.value.node_clients.find((client) => client.ClientID === clientId)?.Binding;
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
      <Link className="link-button" to={`/nodes/${encodeURIComponent(nodeId)}/xray`}>打开 Xray 工作区编译已保存的配置</Link>
    </div>
    {pending ? <Spinner label={`${pending}…`} /> : null}
    <OperationError error={error} />
    {error ? <p>尚未确认保存。编辑内容已保留，请先重新读取绑定，核对中心状态后再决定是否保存。</p> : null}
    {view ? <>
      <p role="status">{saved ? '绑定已保存到中心，尚未下发。' : '已读取中心状态，尚未核对节点应用情况。'}</p>
      <p className="muted">编译独立读取已保存状态。请在 Xray 工作区重新编译以查看此绑定。</p>
      <form aria-label="保存绑定" onSubmit={save}>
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
        <button type="submit" disabled={!!pending || unassigning || exporting || enabled === '' || missing.length > 0}>保存绑定</button>
      </form>
      {binding ? <ClientBindingPatchPanel key={readVersion} binding={binding} inbounds={inbounds} disabled={!!pending || unassigning || exporting} onSave={patchBinding} /> : null}
      {binding ? <fieldset disabled={exporting}><ApiProvider client={exportApi}>
        <SubscriptionExportDialog clientId={clientId} nodeId={nodeId} binding={binding} inbounds={inbounds} identityVersion={client.updated_at} disabled={!!pending || unassigning} onAddToZIP={onAddToZIP} onInvalidate={onInvalidate} />
      </ApiProvider></fieldset> : null}
      {binding ? <details open><summary>已保存的绑定</summary>
        <pre className="draft-json" aria-label="已保存的绑定">{JSON.stringify(binding, null, 2)}</pre>
      </details> : null}
      {node ? <ClientUnassignPanel client={client} node={node} disabled={!!pending || exporting || !binding}
        onPending={value => { onInvalidate(); busy.current = value; setUnassigning(value); }} onUnassigned={() => {
          request.current++;
          setBinding(null);
          setSaved(false);
          setView((current) => current ? { ...current, node_clients: current.node_clients.filter((item) => item.ClientID !== clientId) } : current);
        }} /> : null}
    </> : null}
  </div>;
}
