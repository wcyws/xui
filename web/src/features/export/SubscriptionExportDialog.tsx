import { stringify } from 'lossless-json';
import { useEffect, useRef, useState } from 'react';
import { useApiClient } from '../../api';
import type { ApiError } from '../../api';
import type { StaticExportRequest, StaticExportResult, NodeClientBinding, DraftInbound } from '../../api/types';
import { ErrorBlock, Spinner } from '../../components';

type Connection = { id: string; selected: boolean; endpointSource: 'manual' | 'hostname_binding'; host: string; port: string; sni: string; pin: string; sid: string; explicitSid: boolean };
export function SubscriptionExportDialog({ clientId, nodeId, binding, inbounds, identityVersion, disabled = false, onAddToZIP, onInvalidate }: {
  clientId: string; nodeId: string; binding: NodeClientBinding; inbounds: DraftInbound[]; identityVersion: string; disabled?: boolean;
  onAddToZIP?: (input: StaticExportRequest) => void; onInvalidate?: () => void;
}) {
  const api = useApiClient();
  const [open, setOpen] = useState(false);
  const [source, setSource] = useState<'applied' | 'saved_draft'>('applied');
  const [format, setFormat] = useState<StaticExportRequest['format']>('raw');
  const [localSOCKSPort, setLocalSOCKSPort] = useState('');
  const [connections, setConnections] = useState<Connection[]>([]);
  const [result, setResult] = useState<StaticExportResult | null>(null);
  const [error, setError] = useState<ApiError | null>(null);
  const [pending, setPending] = useState(false);
  const request = useRef(0);
  const bindingVersion = JSON.stringify(binding);
  const inboundsVersion = stringify(inbounds);
  function invalidate() { request.current++; setResult(null); setError(null); setPending(false); onInvalidate?.(); }
  useEffect(() => {
    invalidate(); setOpen(false); setSource('applied'); setFormat('raw'); setLocalSOCKSPort('');
    setConnections(binding.inbound_ids.map(id => ({ id, selected: true, endpointSource: 'manual', host: '', port: '', sni: '', pin: '', sid: '', explicitSid: false })));
    return () => { request.current++; };
  }, [api, clientId, nodeId, bindingVersion, identityVersion, disabled, inboundsVersion]);
  function change(index: number, patch: Partial<Connection>) { invalidate(); setConnections(values => values.map((v, i) => i === index ? { ...v, ...patch } : v)); }
  function exportInput(): StaticExportRequest {
    return { client_id: clientId, source, format, ...(format === 'xray_json' ? { local_socks_port: Number(localSOCKSPort) } : {}), selection: connections.filter(c => c.selected).map(c => ({
      node_id: nodeId, inbound_id: c.id, ...(c.endpointSource === 'hostname_binding' ? { endpoint_source: c.endpointSource } : {}), advertised: { host: c.endpointSource === 'manual' ? c.host : '', port: Number(c.port) },
      tls: { server_name: c.endpointSource === 'manual' ? c.sni : '', ...(c.pin ? { pin_sha256: c.pin } : {}), ...(c.explicitSid ? { reality_short_id: c.sid } : {}) },
    })) };
  }
  async function preview() {
    const token = ++request.current;
    setPending(true); setError(null); setResult(null);
    const response = await api.exportStaticSubscription(exportInput());
    if (token !== request.current) return;
    if (response.ok) setResult(response.value); else setError(response.error);
    setPending(false);
  }
  function download() {
    if (!result?.artifact) return;
    const artifact = result.artifact;
    const url = URL.createObjectURL(new Blob([artifact.content], { type: artifact.media_type }));
    const a = document.createElement('a'); a.href = url; a.download = artifact.filename; a.click(); URL.revokeObjectURL(url);
  }
  const selected = connections.filter(c => c.selected);
  const cannotPreview = pending || selected.length === 0 || format === 'xray_json' && (selected.length !== 1 || !/^\d+$/.test(localSOCKSPort) || Number(localSOCKSPort) < 1 || Number(localSOCKSPort) > 65535) || selected.some(c => c.endpointSource === 'manual' && !c.host || !/^\d+$/.test(c.port) || Number(c.port) < 1 || Number(c.port) > 65535);
  return <>
    <button type="button" disabled={disabled || binding.inbound_ids.length === 0} onClick={() => { invalidate(); setOpen(true); }}>Export static links</button>
    {open ? <section className="panel" role="dialog" aria-label="Static links export">
      <h3>Static links for {clientId} · {nodeId}</h3>
      <p>Choose saved Binding inbounds and explicitly select the address mode. Preview reads saved state; downloaded links do not apply configuration.</p>
      <label>Configuration source <select aria-label="Export source" value={source} onChange={e => { invalidate(); setSource(e.target.value as typeof source); }}>
        <option value="applied">Last applied revision</option><option value="saved_draft">Saved Draft (unapplied)</option>
      </select></label>
      <label>Export format <select aria-label="Export format" value={format} onChange={e => { invalidate(); setFormat(e.target.value as typeof format); }}>
        <option value="raw">Raw links</option><option value="base64">Base64 subscription file</option><option value="xray_json">Xray client JSON</option>
      </select></label>
      {format === 'xray_json' ? <>
        <label>Local SOCKS port <input aria-label="Local SOCKS port" value={localSOCKSPort} onChange={e => { invalidate(); setLocalSOCKSPort(e.target.value); }} /></label>
        <p>GECKO, Sudoku and header-custom connections require this JSON file and have no standard share URI. Select one connection. Xray listens on 127.0.0.1 with unauthenticated SOCKS and UDP enabled. An exact leaf certificate pin establishes trust in Xray; without a pin, normal CA and server name verification apply. Official Hysteria URI clients require CA and server name verification in addition to a pin.</p>
      </> : null}
      <p>Base64 encodes the complete links file. Additional certificate trust is supplied in your client.</p>
      {connections.map((c, i) => <fieldset key={c.id}>
        <legend>{inbounds.find(v => v.id === c.id)?.tag ?? c.id} ({c.id})</legend>
        <label><input type="checkbox" aria-label={`Export inbound ${c.id}`} checked={c.selected} onChange={e => change(i, { selected: e.target.checked })} />Include this inbound</label>
        <label>Address mode<select aria-label={`Export address mode ${c.id}`} value={c.endpointSource} onChange={e => change(i, { endpointSource: e.target.value as Connection['endpointSource'] })}>
          <option value="manual">Manual address and SNI</option><option value="hostname_binding">Hostname binding from selected configuration source</option>
        </select></label>
        {c.endpointSource === 'hostname_binding' ? <p>Preview reads the address and SNI from the selected {source === 'applied' ? 'applied revision' : 'saved Draft'}. Enter the public port explicitly.</p> : null}
        {(['host', 'port', 'sni', 'pin', 'sid'] as const).filter(field => c.endpointSource === 'manual' || field !== 'host' && field !== 'sni').map(field => <label key={field}>
          {{ host: 'Advertised host', port: 'Advertised port', sni: 'TLS server name', pin: 'Optional leaf SHA256 pin', sid: 'REALITY short ID' }[field]}
          <input aria-label={`Export ${field} ${c.id}`} value={c[field]} onChange={e => change(i, { [field]: e.target.value })} />
        </label>)}
        <label><input type="checkbox" aria-label={`Explicit short ID ${c.id}`} checked={c.explicitSid} onChange={e => change(i, { explicitSid: e.target.checked })} />Use explicit REALITY short ID (may be empty)</label>
      </fieldset>)}
      <button type="button" disabled={cannotPreview} onClick={preview}>Preview static links</button>
      {onAddToZIP ? <button type="button" disabled={cannotPreview || disabled} onClick={() => { onAddToZIP(exportInput()); invalidate(); setOpen(false); }}>Add to ZIP</button> : null}
      <button type="button" disabled={!result?.artifact || pending} onClick={download}>Download {result?.artifact?.filename ?? (format === 'xray_json' ? 'xui-xray-client.json' : format === 'base64' ? 'xui-subscription-base64.txt' : 'xui-links.txt')}</button>
      <button type="button" onClick={() => { invalidate(); setOpen(false); }}>Close export</button>
      {pending ? <Spinner label="Reading static link sources…" /> : null}
      {error ? <ErrorBlock error={error} title="Static export failed" /> : null}
      {format === 'xray_json' && result?.artifact ? <pre aria-label="Xray client JSON preview">{result.artifact.content}</pre> : null}
      {result?.rows.map(row => <article key={row.inbound_id}>
        <h4>{row.label} · {row.status}</h4>
        <p>Source: {row.source?.kind ?? 'absent'}; {row.source?.unapplied ? 'unapplied' : row.source?.revision_id ?? 'no revision'}. Node runtime: {row.runtime.state}.</p>
        <p>Identity changed since source: {String(row.identity.changed_since_source)}. Current Binding: {row.binding.present ? `${row.binding.enabled ? 'enabled' : 'disabled'}; ${row.binding.selected ? 'assigned' : 'unassigned'}` : 'absent'}.</p>
        <p>Center Client B: {String(row.center_b.eligible)} {row.center_b.reason}. Center Node A: {row.center_a ? `${row.center_a.quota_bytes} (${row.center_a.usage_mode})` : 'unknown'}.</p>
        <details><summary>Source and observed facts</summary><pre className="draft-json">{stringify({ source: row.source, endpoint: row.endpoint, identity: row.identity, binding: row.binding, center_b: row.center_b, center_a: row.center_a, runtime: row.runtime }, null, 2)}</pre></details>
        {row.reasons.map((reason, i) => <p key={i}>{reason.code}{reason.path ? ` · ${reason.path}` : ''}: {reason.message}</p>)}
        {row.uri ? <pre aria-label={`Preview URI ${row.inbound_id}`}>{row.uri}</pre> : null}
      </article>)}
    </section> : null}
  </>;
}
