import { stringify } from 'lossless-json';
import { useEffect, useRef, useState } from 'react';
import { useApiClient, type ApiError } from '../../api';
import type { AllClientsExportResult, StaticExportRequest } from '../../api/types';
import { ErrorBlock, Spinner } from '../../components';

export function AllClientsExportDialog({ clients, version, onRemove, onClear }: {
  clients: StaticExportRequest[]; version: number; onRemove: (id: string) => void; onClear: () => void;
}) {
  const api = useApiClient();
  const [open, setOpen] = useState(false);
  const [result, setResult] = useState<AllClientsExportResult | null>(null);
  const [error, setError] = useState<ApiError | null>(null);
  const [pending, setPending] = useState(false);
  const request = useRef(0);
  useEffect(() => {
    request.current++; setResult(null); setError(null); setPending(false);
    return () => { request.current++; };
  }, [api, clients, version]);
  async function preview() {
    const token = ++request.current;
    setPending(true); setResult(null); setError(null);
    const response = await api.exportAllClients({ clients });
    if (token !== request.current) return;
    if (response.ok) setResult(response.value); else setError(response.error);
    setPending(false);
  }
  function download() {
    if (!result?.artifact) return;
    const artifact = result.artifact;
    const bytes = Uint8Array.from(atob(artifact.content), c => c.charCodeAt(0));
    const url = URL.createObjectURL(new Blob([bytes], { type: artifact.media_type }));
    const a = document.createElement('a'); a.href = url; a.download = artifact.filename; a.click(); URL.revokeObjectURL(url);
  }
  return <section className="panel" aria-label="Client ZIP collection">
    <h2>Client ZIP ({clients.length})</h2>
    <p>Add each saved Client's connections from Export static links. Adding the same Client replaces its request in place.</p>
    {clients.map(client => <article key={client.client_id}>
      <p>{client.client_id} · {client.source ?? 'applied'} · {client.format}</p>
      <p>{client.selection.map(s => `${s.node_id} / ${s.inbound_id} → ${s.endpoint_source === 'hostname_binding' ? `Hostname binding (${client.source ?? 'applied'}) · public port ${s.advertised.port}` : `${s.advertised.host}:${s.advertised.port}`}`).join('; ')}</p>
      <button type="button" onClick={() => onRemove(client.client_id)}>Remove {client.client_id} from ZIP</button>
    </article>)}
    <button type="button" disabled={clients.length === 0} onClick={() => setOpen(true)}>Open Client ZIP</button>
    <button type="button" disabled={clients.length === 0} onClick={onClear}>Clear ZIP collection</button>
    {open ? <section role="dialog" aria-label="All Clients ZIP export">
      <button type="button" disabled={clients.length === 0 || pending} onClick={preview}>Preview Client ZIP</button>
      <button type="button" disabled={!result?.artifact || pending} onClick={download}>Download xui-all-clients.zip</button>
      <button type="button" onClick={() => { request.current++; setPending(false); setResult(null); setError(null); setOpen(false); }}>Close Client ZIP</button>
      {pending ? <Spinner label="Reading Client ZIP sources…" /> : null}
      {error ? <ErrorBlock error={error} title="Client ZIP export failed" /> : null}
      {result && !result.artifact ? <p role="status">ZIP unavailable: every selected connection must be exportable. Review each Client below.</p> : null}
      {result?.clients.map(client => <article key={client.client_id} aria-label={`ZIP result ${client.client_id}`}>
        <h3>{client.client_id} · {client.entry_name ?? 'No file available'}</h3>
        {client.result.rows.map(row => <article key={row.inbound_id}>
          <h4>{row.label} · {row.status}</h4>
          <p>Source: {row.source?.kind ?? 'absent'}; {row.source?.unapplied ? 'unapplied' : row.source?.revision_id ?? 'no revision'}. Node runtime: {row.runtime.state}.</p>
          <p>Identity changed since source: {String(row.identity.changed_since_source)}. Current Binding: {row.binding.present ? `${row.binding.enabled ? 'enabled' : 'disabled'}; ${row.binding.selected ? 'assigned' : 'unassigned'}` : 'absent'}.</p>
          <p>Center Client B: {String(row.center_b.eligible)} {row.center_b.reason}. Center Node A: {row.center_a ? `${row.center_a.quota_bytes} (${row.center_a.usage_mode})` : 'unknown'}.</p>
          <details><summary>Source and observed facts</summary><pre>{stringify({ source: row.source, endpoint: row.endpoint, identity: row.identity, binding: row.binding, center_b: row.center_b, center_a: row.center_a, runtime: row.runtime }, null, 2)}</pre></details>
          {row.reasons.map((reason, i) => <p key={i}>{reason.code}{reason.path ? ` · ${reason.path}` : ''}: {reason.message}</p>)}
          {row.uri ? <pre aria-label={`ZIP URI ${client.client_id} ${row.inbound_id}`}>{row.uri}</pre> : null}
        </article>)}
        {client.result.artifact ? <pre aria-label={`ZIP file preview ${client.client_id}`}>{client.result.artifact.content}</pre> : null}
      </article>)}
    </section> : null}
  </section>;
}
