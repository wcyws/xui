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
  ['id', 'Client ID'], ['name', 'Display name'], ['email', 'Display email'],
  ['vless_uuid', 'VLESS UUID'], ['hy2_auth', 'HY2 auth'], ['xray_user_stat_identity', 'Xray stat identity'],
];
const emptyIdentity: CreateClientInput = { id: '', name: '', email: '', vless_uuid: '', hy2_auth: '', xray_user_stat_identity: '' };

function OperationError({ error }: { error: ApiError | null }) {
  return error ? <>
    <ErrorBlock error={error} title="Client operation failed" />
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
    setPending(create ? 'Creating identity' : 'Reading identity');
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
  return <>
    <PageHeader title="Clients" subtitle="Create, read or edit a global identity, then manage its independent node and inbound bindings." />
    <section className="panel" aria-label="Saved Client list">
      <div className="draft-actions">
        <h2>Saved Clients</h2>
        <button type="button" disabled={listLoading} onClick={reloadList}>Refresh Clients</button>
      </div>
      <p className="muted">Select a saved Client to read its complete identity and manage its independent Binding and B policy.</p>
      {listLoading ? <Spinner label="Loading saved Clients…" /> : null}
      <OperationError error={listError} />
      {!listLoading && !listError && list?.length === 0 ? <EmptyState>No saved Clients.</EmptyState> : null}
      {!listLoading && !listError && list && list.length > 0 ? <table className="node-table">
        <thead><tr><th>ID</th><th>Name</th><th>Email</th><th>Action</th></tr></thead>
        <tbody>{list.map((client) => <tr key={client.id}>
          <td className="mono">{client.id}</td><td>{client.name}</td><td>{client.email}</td>
          <td><button type="button" aria-label={`Select Client ${client.id}`} onClick={() => {
            changeTarget(client.id);
            void loadIdentity(false, client.id);
          }}>Select</button></td>
        </tr>)}</tbody>
      </table> : null}
    </section>
    <AllClientsExportDialog clients={zipClients} version={zipVersion}
      onRemove={id => { invalidateZIP(); setZIPClients(values => values.filter(v => v.client_id !== id)); }}
      onClear={() => { invalidateZIP(); setZIPClients([]); }} />
    {deleted ? <section className="panel" aria-label="Client deletion result">
      <h2>Client {deleted.client_id} deleted</h2>
      <p role="status">Central identity deleted. This workspace did not Push; node application has not been checked.</p>
      <p>This deletion affected all bound nodes, including disabled bindings:</p>
      {deleted.affected_node_ids.length === 0 ? <p>No Bindings at this deletion.</p> : <ul>{deleted.affected_node_ids.map((id) => <li key={id}>
        <span className="mono">{id}</span>{' '}
        <Link to={`/nodes/${encodeURIComponent(id)}/xray`}>Compile saved state</Link>{' '}
        <Link to="/deployments">Open explicit Push</Link>
      </li>)}</ul>}
    </section> : null}
    <section className="panel client-workspace" aria-label="Identity workspace">
      <h2>Global identity</h2>
      <p className="muted">Fill all six fields explicitly. Client ID, display email, protocol credentials and statistics identity are separate values.</p>
      <form aria-label="Create identity" onSubmit={(event) => { event.preventDefault(); return loadIdentity(true); }}>
        <fieldset disabled={!!pending} className="client-fields">
          {identityFields.map(([key, label]) => <label key={key}>{label}
            <input aria-label={label} type={key === 'hy2_auth' ? 'password' : 'text'} value={input[key]} required
              onChange={(event) => setInput({ ...input, [key]: event.target.value })} />
          </label>)}
        </fieldset>
        <button type="submit" disabled={!!pending || identityFields.some(([key]) => input[key] === '')}>Create identity</button>
      </form>
      <form aria-label="Read identity" className="client-lookup" onSubmit={(event) => { event.preventDefault(); return loadIdentity(false); }}>
        <label>Exact Client ID
          <input aria-label="Exact Client ID" value={lookupId} required onChange={(event) => changeTarget(event.target.value)} />
        </label>
        <button type="submit" disabled={!!pending || lookupId === ''}>Read identity</button>
      </form>
      {pending ? <Spinner label={`${pending}…`} /> : null}
      <OperationError error={error} />
      {identity ? <>
        <h3>Persisted identity</h3>
        <p role="status">{created ? 'Central identity saved; it has not been Pushed to any node by this workspace.' : 'Central identity loaded; node application has not been checked.'}</p>
        <dl className="kv">
          {identityFields.map(([key, label]) => <Fragment key={key}><dt>{label}</dt><dd className="mono">{identity[key]}</dd></Fragment>)}
          <dt>created_at</dt><dd>{identity.created_at}</dd>
          <dt>updated_at</dt><dd>{identity.updated_at}</dd>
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
    {identity ? <section className="panel client-workspace" aria-label="Node binding workspace">
      <h2>Node Binding</h2>
      <p className="muted">Each node has its own complete inbound selection and enabled value. Saving here only changes central state.</p>
      {nodes.loading ? <Spinner label="Loading saved nodes…" /> : null}
      {nodes.error ? <OperationError error={nodes.error} /> : null}
      <label className="draft-node-selector">Saved Node
        <select aria-label="Saved Node" value={nodeId} disabled={nodes.loading || !!nodes.error} onChange={(event) => { invalidateZIP(); setNodeId(event.target.value); }}>
          <option value="">Select a saved node</option>
          {nodes.data?.map((node) => <option key={node.id} value={node.id}>{node.alias} · {node.host} ({node.id})</option>)}
        </select>
      </label>
      {nodes.data?.length === 0 ? <EmptyState>No saved nodes.</EmptyState> : null}
      {nodeId ? <BindingEditor key={JSON.stringify([identity.id, nodeId])} client={identity} nodeId={nodeId} node={nodes.data?.find((node) => node.id === nodeId)} onAddToZIP={addToZIP} onInvalidate={invalidateZIP} /> : null}
    </section> : null}
  </>;
}

function BindingEditor({ client, nodeId, node, onAddToZIP, onInvalidate }: { client: GlobalClient; nodeId: string; node: NodeSummary | undefined; onAddToZIP: (input: StaticExportRequest) => void; onInvalidate: () => void }) {
  const clientId = client.id;
  const api = useApiClient();
  const [view, setView] = useState<DraftView | null>(null);
  const [inboundIds, setInboundIds] = useState<string[]>([]);
  const [enabled, setEnabled] = useState('');
  const [binding, setBinding] = useState<NodeClientBinding | null>(null);
  const [saved, setSaved] = useState(false);
  const [pending, setPending] = useState<string | null>('Reading saved Binding');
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
    const token = begin('Reading saved Binding');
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
    const token = begin('Saving Binding');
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
    const token = begin('Saving Binding field');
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
      <button type="button" disabled={!!pending || unassigning || exporting} onClick={reload}>Reload saved Binding</button>
      <Link className="link-button" to={`/nodes/${encodeURIComponent(nodeId)}/xray`}>Open Xray workspace to compile saved state</Link>
    </div>
    {pending ? <Spinner label={`${pending}…`} /> : null}
    <OperationError error={error} />
    {error ? <p>Saving is unconfirmed. Your edit is retained. Reload saved Binding to check central state before explicitly saving again.</p> : null}
    {view ? <>
      <p role="status">{saved ? 'Central Binding saved; this change has not been Pushed.' : 'Central state loaded; node application has not been checked.'}</p>
      <p className="muted">Compile reads saved state separately. Recompile explicitly in the Xray workspace to see this binding.</p>
      <form aria-label="Save binding" onSubmit={save}>
        <fieldset disabled={!!pending || unassigning || exporting} className="client-binding-fields">
          <legend>Saved Draft inbounds</legend>
          {inbounds.length === 0 ? <EmptyState>No saved inbounds are available for this node.</EmptyState> : null}
          {inbounds.map((inbound) => <label className="client-inbound" key={inbound.id}>
            <input type="checkbox" aria-label={`Inbound ${inbound.id}`} checked={inboundIds.includes(inbound.id)} onChange={(event) =>
              setInboundIds(event.target.checked ? [...inboundIds, inbound.id] : inboundIds.filter((id) => id !== inbound.id))} />
            {inbound.tag} · {inbound.protocol} ({inbound.id})
          </label>)}
          {missing.map((id) => <label className="client-inbound" key={id}>
            <input type="checkbox" aria-label={`Unavailable inbound ${id}`} checked onChange={() => setInboundIds(inboundIds.filter((value) => value !== id))} />
            Saved reference unavailable in this Draft: {id}. Remove it explicitly or inspect the compiler error in Xray.
          </label>)}
          <label className="draft-node-selector">Binding enabled
            <select aria-label="Binding enabled" value={enabled} required onChange={(event) => setEnabled(event.target.value)}>
              <option value="">Choose enabled or disabled</option>
              <option value="true">Enabled</option><option value="false">Disabled</option>
            </select>
          </label>
        </fieldset>
        <button type="submit" disabled={!!pending || unassigning || exporting || enabled === '' || missing.length > 0}>Save Binding</button>
      </form>
      {binding ? <ClientBindingPatchPanel key={readVersion} binding={binding} inbounds={inbounds} disabled={!!pending || unassigning || exporting} onSave={patchBinding} /> : null}
      {binding ? <fieldset disabled={exporting}><ApiProvider client={exportApi}>
        <SubscriptionExportDialog clientId={clientId} nodeId={nodeId} binding={binding} inbounds={inbounds} identityVersion={client.updated_at} disabled={!!pending || unassigning} onAddToZIP={onAddToZIP} onInvalidate={onInvalidate} />
      </ApiProvider></fieldset> : null}
      {binding ? <details open><summary>Persisted Binding</summary>
        <pre className="draft-json" aria-label="Persisted Binding">{JSON.stringify(binding, null, 2)}</pre>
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
