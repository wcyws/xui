import { useEffect, useRef, useState, type FormEvent, type MutableRefObject } from 'react';
import { Link } from 'react-router-dom';
import { useApiClient, type ApiError, type GlobalClient, type ClientPatch, type ClientUpdate } from '../../api';
import { ErrorBlock, Spinner } from '../../components';

type IdentityInput = Required<ClientPatch>;
const fields: [keyof IdentityInput, string][] = [
  ['name', 'Edit display name'], ['email', 'Edit display email'], ['vless_uuid', 'Edit VLESS UUID'], ['hy2_auth', 'Edit HY2 auth'],
];

export function ClientIdentityEditor({ client, drafts, onSaved }: {
  client: GlobalClient;
  drafts: MutableRefObject<Map<string, IdentityInput>>;
  onSaved: (saved: ClientUpdate) => void;
}) {
  const api = useApiClient();
  const [input, setInput] = useState<IdentityInput>(() => drafts.current.get(client.id) ?? {
    name: client.name, email: client.email, vless_uuid: client.vless_uuid, hy2_auth: client.hy2_auth,
  });
  const [pending, setPending] = useState(false);
  const [error, setError] = useState<ApiError | null>(null);
  const [saved, setSaved] = useState<ClientUpdate | null>(null);
  const request = useRef(0);
  useEffect(() => {
    setPending(false);
    setError(null);
    setSaved(null);
    return () => { request.current++; };
  }, [api, client.id]);

  function edit(key: keyof IdentityInput, value: string) {
    const next = { ...input, [key]: value };
    drafts.current.set(client.id, next);
    setInput(next);
    setSaved(null);
    setError(null);
  }
  async function save(event: FormEvent) {
    event.preventDefault();
    if (pending) return;
    const token = ++request.current;
    setPending(true);
    setError(null);
    setSaved(null);
    const result = await api.updateClient(client.id, input);
    if (token !== request.current) return;
    if (result.ok) {
      const persisted = result.value.client;
      const next = { name: persisted.name, email: persisted.email, vless_uuid: persisted.vless_uuid, hy2_auth: persisted.hy2_auth };
      drafts.current.delete(client.id);
      setInput(next);
      setSaved(result.value);
      onSaved(result.value);
    } else setError(result.error);
    setPending(false);
  }
  const uncertain = error && (error.phase === 'network' || error.cause === 'invalid_response');
  return <section className="panel client-workspace" aria-label="Edit Client identity">
    <h2>Edit selected Client identity</h2>
    <p className="muted">Save the four identity fields centrally. Client ID, statistics identity and creation time remain unchanged.</p>
    <dl className="kv">
      <dt>Client ID</dt><dd className="mono">{client.id}</dd>
      <dt>Xray stat identity</dt><dd className="mono">{client.xray_user_stat_identity}</dd>
      <dt>created_at</dt><dd>{client.created_at}</dd>
    </dl>
    <form aria-label="Save Client identity" onSubmit={save}>
      <fieldset disabled={pending} className="client-fields">
        {fields.map(([key, label]) => <label key={key}>{label}
          <input aria-label={label} type={key === 'hy2_auth' ? 'password' : 'text'} value={input[key]} required
            onChange={(event) => edit(key, event.target.value)} />
        </label>)}
      </fieldset>
      <button type="submit" disabled={pending || fields.some(([key]) => input[key] === '')}>Save Client identity</button>
    </form>
    {pending ? <Spinner label="Saving Client identity…" /> : null}
    {error ? <>
      <ErrorBlock error={error} title="Client identity save request failed" />
      <pre className="draft-json">{JSON.stringify({ code: error.code, request_id: error.requestId }, null, 2)}</pre>
      {uncertain ? <p role="status">The save result has not been checked. Use Read identity to explicitly reread central state before deciding what to do next.</p> : null}
    </> : null}
    {saved ? <>
      <p role="status">Central identity saved. This workspace did not Push this save; subsequent node operation has not been checked.</p>
      <p>This save affected all bound nodes, including disabled bindings:</p>
      {saved.affected_node_ids.length === 0 ? <p>No bound nodes at this save.</p> : <ul>{saved.affected_node_ids.map((id) => <li key={id}>
        <span className="mono">{id}</span>{' '}
        <Link to={`/nodes/${encodeURIComponent(id)}/xray`}>Compile saved state</Link>{' '}
        <Link to="/deployments">Open explicit Push</Link>
      </li>)}</ul>}
    </> : <p className="muted">Central identity loaded; node application has not been checked. Recompile and Push explicitly after saving.</p>}
  </section>;
}
