import { useEffect, useRef, useState } from 'react';
import { Link } from 'react-router-dom';
import { useApiClient, type ApiError, type GlobalClient, type NodeSummary } from '../../api';
import type { ClientDeleteReport } from '../../api/types';
import { ErrorBlock, Spinner } from '../../components';

export function ClientUnassignPanel({ client, node, disabled, onPending, onUnassigned }: {
  client: GlobalClient;
  node: NodeSummary;
  disabled: boolean;
  onPending: (pending: boolean) => void;
  onUnassigned: (report: ClientDeleteReport) => void;
}) {
  const api = useApiClient();
  const [confirmation, setConfirmation] = useState(false);
  const [pending, setPending] = useState(false);
  const [report, setReport] = useState<ClientDeleteReport | null>(null);
  const [error, setError] = useState<ApiError | null>(null);
  const request = useRef(0);
  const inFlight = useRef(false);
  useEffect(() => {
    setConfirmation(false);
    setPending(false);
    setReport(null);
    setError(null);
    inFlight.current = false;
    return () => { request.current++; };
  }, [api, client.id, node.id]);
  useEffect(() => {
    if (!disabled) setReport(null);
  }, [disabled]);

  async function confirm() {
    if (!confirmation || disabled || inFlight.current) return;
    const token = ++request.current;
    inFlight.current = true;
    setPending(true);
    onPending(true);
    setError(null);
    const result = await api.unassignClient(client.id, node.id);
    if (token !== request.current) return;
    inFlight.current = false;
    setPending(false);
    onPending(false);
    if (result.ok) {
      setReport(result.value);
      setConfirmation(false);
      onUnassigned(result.value);
    } else setError(result.error);
  }
  const uncertain = error && (error.phase === 'network' || error.cause === 'invalid_response');
  return <section aria-label="Unassign Client from Node">
    <h3>Unassign from this Node</h3>
    {confirmation ? <div role="group" aria-label="Confirm Node unassignment">
      <p>Only remove this Client's Binding from this Node?</p>
      <dl className="kv">
        <dt>Client ID</dt><dd className="mono">{client.id}</dd>
        <dt>Name</dt><dd>{client.name}</dd>
        <dt>Email</dt><dd>{client.email}</dd>
        <dt>Node ID</dt><dd className="mono">{node.id}</dd>
        <dt>Node alias</dt><dd>{node.alias}</dd>
        <dt>Node host</dt><dd>{node.host}</dd>
      </dl>
      <p>The global identity, other Bindings, Draft and traffic history are retained. Running nodes change only after an explicit Push.</p>
      <button type="button" disabled={pending || disabled} onClick={confirm}>Confirm unassignment</button>{' '}
      <button type="button" disabled={pending} onClick={() => { setConfirmation(false); setError(null); }}>Cancel unassignment</button>
    </div> : <button type="button" disabled={disabled || pending} onClick={() => {
      setConfirmation(true);
      setReport(null);
      setError(null);
    }}>Unassign from this Node</button>}
    {pending ? <Spinner label="Unassigning Client…" /> : null}
    {error ? <>
      <ErrorBlock error={error} title="Client unassignment request failed" />
      <pre className="draft-json">{JSON.stringify({ code: error.code, request_id: error.requestId }, null, 2)}</pre>
      {uncertain ? <p role="status">The unassignment result has not been checked. Use Reload saved Binding to explicitly check central state before deciding what to do next.</p> : null}
    </> : null}
    {report ? <>
      <p role="status">Central Binding removed for Client {report.client_id} from Node {report.affected_node_ids[0]}. This change has not been Pushed; node application has not been checked.</p>
      <Link className="link-button" to={`/nodes/${encodeURIComponent(node.id)}/xray`}>Open Xray workspace to compile saved state</Link>{' '}
      <Link className="link-button" to="/deployments">Open Deployments for an explicit Push</Link>
    </> : null}
  </section>;
}
