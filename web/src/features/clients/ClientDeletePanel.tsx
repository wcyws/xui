import { useEffect, useRef, useState } from 'react';
import { useApiClient, type ApiError, type GlobalClient } from '../../api';
import type { ClientDeleteReport } from '../../api/types';
import { ErrorBlock, Spinner } from '../../components';

export function ClientDeletePanel({ client, onDeleted }: {
  client: GlobalClient;
  onDeleted: (report: ClientDeleteReport) => void;
}) {
  const api = useApiClient();
  const [confirmation, setConfirmation] = useState<Pick<GlobalClient, 'id' | 'name' | 'email'> | null>(null);
  const [pending, setPending] = useState(false);
  const [error, setError] = useState<ApiError | null>(null);
  const request = useRef(0);
  const inFlight = useRef(false);
  useEffect(() => {
    setConfirmation(null);
    setPending(false);
    setError(null);
    inFlight.current = false;
    return () => { request.current++; };
  }, [api, client.id]);

  async function confirm() {
    if (!confirmation || inFlight.current) return;
    const target = confirmation.id;
    const token = ++request.current;
    inFlight.current = true;
    setPending(true);
    setError(null);
    const result = await api.deleteClient(target);
    if (token !== request.current) return;
    inFlight.current = false;
    setPending(false);
    if (result.ok) onDeleted(result.value);
    else setError(result.error);
  }
  const uncertain = error && (error.phase === 'network' || error.cause === 'invalid_response');
  return <section className="panel client-workspace" aria-label="Delete Client identity">
    <h2>Delete selected Client</h2>
    {confirmation ? <>
      <div role="group" aria-label="Confirm Client deletion">
        <p>Delete this global identity and all its node Bindings?</p>
        <dl className="kv">
          <dt>Client ID</dt><dd className="mono">{confirmation.id}</dd>
          <dt>Name</dt><dd>{confirmation.name}</dd>
          <dt>Email</dt><dd>{confirmation.email}</dd>
        </dl>
        <p>Traffic history, cycle usage and policies are retained. Central deletion does not change running nodes until an explicit Push.</p>
        <button type="button" disabled={pending} onClick={confirm}>Confirm deletion</button>{' '}
        <button type="button" disabled={pending} onClick={() => { setConfirmation(null); setError(null); }}>Cancel deletion</button>
      </div>
    </> : <button type="button" onClick={() => {
      setConfirmation({ id: client.id, name: client.name, email: client.email });
      setError(null);
    }}>Delete Client</button>}
    {pending ? <Spinner label="Deleting Client…" /> : null}
    {error ? <>
      <ErrorBlock error={error} title="Client deletion request failed" />
      <pre className="draft-json">{JSON.stringify({ code: error.code, request_id: error.requestId }, null, 2)}</pre>
      {uncertain ? <p role="status">The deletion result has not been checked. Use Read identity or Refresh Clients to explicitly check central state before deciding what to do next.</p> : null}
    </> : null}
  </section>;
}
