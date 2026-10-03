import { ClientPolicyEditor } from '../features/traffic/ClientPolicyEditor';
import { Fragment, useEffect, useRef, useState, type FormEvent } from 'react';
import { Link } from 'react-router-dom';
import { useApiClient, type ApiError, type CreateClientInput, type GlobalClient, type DraftView, type NodeClientBinding } from '../api';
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
  const [input, setInput] = useState(emptyIdentity);
  const [lookupId, setLookupId] = useState('');
  const [identity, setIdentity] = useState<GlobalClient | null>(null);
  const [nodeId, setNodeId] = useState('');
  const [pending, setPending] = useState<string | null>(null);
  const [error, setError] = useState<ApiError | null>(null);
  const [created, setCreated] = useState(false);
  const request = useRef(0);
  useEffect(() => () => { request.current++; }, [api]);

  function changeTarget(id: string) {
    request.current++;
    setLookupId(id);
    setIdentity(null);
    setNodeId('');
    setError(null);
    setPending(null);
    setCreated(false);
  }
  async function loadIdentity(event: FormEvent, create: boolean) {
    event.preventDefault();
    const token = ++request.current;
    setIdentity(null);
    setNodeId('');
    setError(null);
    setCreated(false);
    setPending(create ? 'Creating identity' : 'Reading identity');
    const result = create ? await api.createClient(input) : await api.getClient(lookupId);
    if (token !== request.current) return;
    if (result.ok) {
      setIdentity(result.value);
      setLookupId(result.value.id);
      setCreated(create);
    } else setError(result.error);
    setPending(null);
  }
  return <>
    <PageHeader title="Clients" subtitle="Create or read a global identity, then save its independent node and inbound bindings." />
    <section className="panel client-workspace" aria-label="Identity workspace">
      <h2>Global identity</h2>
      <p className="muted">Fill all six fields explicitly. Client ID, display email, protocol credentials and statistics identity are separate values.</p>
      <form aria-label="Create identity" onSubmit={(event) => loadIdentity(event, true)}>
        <fieldset disabled={!!pending} className="client-fields">
          {identityFields.map(([key, label]) => <label key={key}>{label}
            <input aria-label={label} type={key === 'hy2_auth' ? 'password' : 'text'} value={input[key]} required
              onChange={(event) => setInput({ ...input, [key]: event.target.value })} />
          </label>)}
        </fieldset>
        <button type="submit" disabled={!!pending || identityFields.some(([key]) => input[key] === '')}>Create identity</button>
      </form>
      <form aria-label="Read identity" className="client-lookup" onSubmit={(event) => loadIdentity(event, false)}>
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
    {identity ? <ClientPolicyEditor key={identity.id} clientId={identity.id} /> : null}
    {identity ? <section className="panel client-workspace" aria-label="Node binding workspace">
      <h2>Node Binding</h2>
      <p className="muted">Each node has its own complete inbound selection and enabled value. Saving here only changes central state.</p>
      {nodes.loading ? <Spinner label="Loading saved nodes…" /> : null}
      {nodes.error ? <OperationError error={nodes.error} /> : null}
      <label className="draft-node-selector">Saved Node
        <select aria-label="Saved Node" value={nodeId} disabled={nodes.loading || !!nodes.error} onChange={(event) => setNodeId(event.target.value)}>
          <option value="">Select a saved node</option>
          {nodes.data?.map((node) => <option key={node.id} value={node.id}>{node.alias} · {node.host} ({node.id})</option>)}
        </select>
      </label>
      {nodes.data?.length === 0 ? <EmptyState>No saved nodes.</EmptyState> : null}
      {nodeId ? <BindingEditor key={JSON.stringify([identity.id, nodeId])} clientId={identity.id} nodeId={nodeId} /> : null}
    </section> : null}
  </>;
}

function BindingEditor({ clientId, nodeId }: { clientId: string; nodeId: string }) {
  const api = useApiClient();
  const [view, setView] = useState<DraftView | null>(null);
  const [inboundIds, setInboundIds] = useState<string[]>([]);
  const [enabled, setEnabled] = useState('');
  const [binding, setBinding] = useState<NodeClientBinding | null>(null);
  const [saved, setSaved] = useState(false);
  const [pending, setPending] = useState<string | null>('Reading saved Binding');
  const [error, setError] = useState<ApiError | null>(null);
  const request = useRef(0);

  function begin(label: string) {
    setPending(label);
    setError(null);
    setSaved(false);
    setBinding(null);
    return ++request.current;
  }
  async function reload() {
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
    } else setError(result.error);
    setPending(null);
  }
  useEffect(() => {
    void reload();
    return () => { request.current++; };
  }, [api, clientId, nodeId]);

  async function save(event: FormEvent) {
    event.preventDefault();
    if (enabled === '') return;
    const token = begin('Saving Binding');
    const result = await api.assignClient(clientId, { node_id: nodeId, inbound_ids: inboundIds, enabled: enabled === 'true' });
    if (token !== request.current) return;
    if (result.ok) {
      setBinding(result.value);
      setInboundIds(result.value.inbound_ids);
      setEnabled(String(result.value.enabled));
      setSaved(true);
    } else setError(result.error);
    setPending(null);
  }
  const inbounds = view?.draft.document.inbounds ?? [];
  const missing = inboundIds.filter((id) => !inbounds.some((inbound) => inbound.id === id));
  return <div className="draft-editor">
    <div className="draft-actions">
      <button type="button" disabled={!!pending} onClick={reload}>Reload saved Binding</button>
      <Link className="link-button" to={`/nodes/${encodeURIComponent(nodeId)}/xray`}>Open Xray workspace to compile saved state</Link>
    </div>
    {pending ? <Spinner label={`${pending}…`} /> : null}
    <OperationError error={error} />
    {view ? <>
      <p role="status">{saved ? 'Central Binding saved; this change has not been Pushed.' : 'Central state loaded; node application has not been checked.'}</p>
      <p className="muted">Compile reads saved state separately. Recompile explicitly in the Xray workspace to see this binding.</p>
      <form aria-label="Save binding" onSubmit={save}>
        <fieldset disabled={!!pending} className="client-binding-fields">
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
        <button type="submit" disabled={!!pending || enabled === '' || missing.length > 0}>Save Binding</button>
      </form>
      {binding ? <details open><summary>Persisted Binding</summary>
        <pre className="draft-json" aria-label="Persisted Binding">{JSON.stringify(binding, null, 2)}</pre>
      </details> : null}
    </> : null}
  </div>;
}
