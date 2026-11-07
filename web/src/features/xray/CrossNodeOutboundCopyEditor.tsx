import { Fragment, useEffect, useRef, useState } from 'react';
import { Link } from 'react-router-dom';
import type { ApiClient, ApiError, CopyOutboundResult, DraftView, DraftOutbound, NodeSummary } from '../../api';
import { ErrorBlock, Spinner } from '../../components';
import { readVLESSUpstreamObjects } from './outboundVLESSUpstreamFields';
import { type ProxyOutbound } from './outboundProxyFields';

const copyProtocols = ['freedom', 'blackhole', 'socks', 'http', 'hysteria2', 'wireguard'];
function canCopy(row: DraftOutbound) {
  if (copyProtocols.includes(row.protocol)) return true;
  if (row.protocol !== 'vless') return false;
  try { readVLESSUpstreamObjects(row as unknown as ProxyOutbound); return true; }
  catch { return false; }
}

function CopyForm({ client, view, onCancel }: { client: ApiClient; view: DraftView; onCancel: () => void }) {
  const [nodes, setNodes] = useState<NodeSummary[]>([]);
  const [sourceId, setSourceId] = useState('');
  const [targetId, setTargetId] = useState('');
  const [targetView, setTargetView] = useState<DraftView | null>(null);
  const [tag, setTag] = useState('');
  const [dependency, setDependency] = useState('');
  const [dialer, setDialer] = useState('');
  const [downloadDialer, setDownloadDialer] = useState('');
  const [loading, setLoading] = useState(false);
  const [pending, setPending] = useState(false);
  const [error, setError] = useState<ApiError | null>(null);
  const [saved, setSaved] = useState<CopyOutboundResult | null>(null);
  const active = useRef(false);
  const generation = useRef(0);
  useEffect(() => {
    active.current = true;
    client.listNodes().then((result) => {
      if (!active.current) return;
      if (result.ok) setNodes(result.value.filter((node) => node.id !== view.draft.node_id));
      else setError(result.error);
    });
    return () => { active.current = false; generation.current++; };
  }, [client, view]);
  const source = (view.draft.document.outbounds ?? []).find((row) => row.id === sourceId);
  const needsDependency = !!source?.dependency_outbound_id;
  const needsDialer = !!source?.sockopt?.dialerProxy;
  const needsDownloadDialer = !!source?.vless?.download_settings?.sockopt?.dialerProxy;
  // Only named non-sensitive carrier members enter this summary. Never dump an arm.
  const environmentValues: [string, string | number | undefined][] = [
    ['send_through', source?.send_through], ['Sockopt interface', source?.sockopt?.interface],
  ];
  if (source?.protocol === 'socks' || source?.protocol === 'http') {
    const arm = source[source.protocol];
    environmentValues.push(['Upstream address', arm?.address], ['Upstream port', arm?.port === undefined ? undefined : String(arm.port)]);
  }
  if (source?.protocol === 'hysteria2') {
    const arm = source.hysteria2;
    environmentValues.push(['Upstream address', arm?.address], ['Upstream port', arm?.port === undefined ? undefined : String(arm.port)], ['TLS serverName', arm?.security?.TLS?.ServerName]);
    arm?.security?.TLS?.Certificates?.forEach((certificate, index) => environmentValues.push(
      [`Certificate ${index + 1} certificateFile`, certificate.certificateFile], [`Certificate ${index + 1} keyFile`, certificate.keyFile]));
  }
  if (source?.protocol === 'vless') {
    const arm = source.vless;
    environmentValues.push(['Upstream address', arm?.address], ['Upstream port', arm?.port === undefined ? undefined : String(arm.port)],
      ['TLS serverName', arm?.security?.TLS?.ServerName], ['REALITY serverName', arm?.security?.Reality?.ServerName]);
    arm?.security?.TLS?.Certificates?.forEach((certificate, index) => environmentValues.push(
      [`Certificate ${index + 1} certificateFile`, certificate.certificateFile], [`Certificate ${index + 1} keyFile`, certificate.keyFile]));
  }
  const download = source?.vless?.download_settings;
  if (download) {
    environmentValues.push(['Download address', download.address], ['Download port', String(download.port)],
      ['Download Sockopt interface', download.sockopt?.interface], ['Download TLS serverName', download.security?.TLS?.ServerName],
      ['Download REALITY serverName', download.security?.Reality?.ServerName]);
    download.security?.TLS?.Certificates?.forEach((certificate, index) => environmentValues.push(
      [`Download certificate ${index + 1} certificateFile`, certificate.certificateFile], [`Download certificate ${index + 1} keyFile`, certificate.keyFile]));
  }
  if (source?.protocol === 'wireguard') {
    environmentValues.push(['WireGuard interface (stored hint)', source.wireguard?.interface]);
    source.wireguard?.addresses?.forEach((address, index) => environmentValues.push([`WireGuard address ${index + 1}`, address]));
    source.wireguard?.peers?.forEach((peer, index) => environmentValues.push([`WireGuard endpoint ${index + 1}`, peer.endpoint]));
  }
  async function selectTarget(id: string) {
    const request = ++generation.current;
    setTargetId(id); setTargetView(null); setDependency(''); setDialer(''); setDownloadDialer(''); setError(null); setSaved(null); setLoading(!!id);
    if (!id) return;
    const result = await client.getDraft(id);
    if (!active.current || generation.current !== request) return;
    if (result.ok) setTargetView(result.value);
    else setError(result.error);
    setLoading(false);
  }
  async function submit() {
    if (!source || !targetView) return;
    const request = ++generation.current;
    setPending(true); setError(null); setSaved(null);
    const result = await client.copyOutbound(view.draft.node_id, sourceId, {
      target_node_id: targetId, tag, dependency_outbound_id: needsDependency ? dependency : '', dialer_proxy_outbound_id: needsDialer ? dialer : '',
      ...(needsDownloadDialer ? { download_dialer_proxy_outbound_id: downloadDialer } : {}),
    });
    if (!active.current || generation.current !== request) return;
    if (result.ok) setSaved(result.value);
    else setError(result.error);
    setPending(false);
  }
  const blocked = pending || !!saved;
  return <div role="dialog" aria-label="Cross-node outbound copy" className="inbound-xhttp-form">
    <label>Saved source<select aria-label="Saved outbound copy source" disabled={blocked} value={sourceId} onChange={(event) => {
      setSourceId(event.target.value); setDependency(''); setDialer(''); setDownloadDialer(''); setError(null); setSaved(null);
    }}>
      <option value="">Select a saved outbound</option>
      {(view.draft.document.outbounds ?? []).filter(canCopy).map((row) =>
        <option key={row.id} value={row.id}>{row.id} · {row.tag} · {row.protocol}</option>)}
    </select></label>
    <label>Target Node<select aria-label="Cross-node outbound copy target" disabled={blocked} value={targetId} onChange={(event) => { void selectTarget(event.target.value); }}>
      <option value="">Select another saved Node</option>
      {nodes.map((node) => <option key={node.id} value={node.id}>{node.alias} ({node.id})</option>)}
    </select></label>
    {loading ? <Spinner label="Reading target saved Draft…" /> : null}
    <label>New tag<input aria-label="Cross-node outbound copied tag" disabled={blocked} value={tag} onChange={(event) => setTag(event.target.value)} /></label>
    {source ? <>
      {needsDependency ? <label>Target dependency outbound<select aria-label="Target dependency outbound" disabled={!targetView || blocked} value={dependency} onChange={(event) => setDependency(event.target.value)}>
        <option value="">Select a target outbound explicitly</option>
        {(targetView?.draft.document.outbounds ?? []).map((row, index) => <option key={index} value={row.id}>{row.id} · {row.tag} · {row.protocol}</option>)}
      </select></label> : <p>Dependency: Source has no reference; kept empty</p>}
      {needsDialer ? <label>Target dialer proxy outbound<select aria-label="Target dialer proxy outbound" disabled={!targetView || blocked} value={dialer} onChange={(event) => setDialer(event.target.value)}>
        <option value="">Select a target outbound explicitly</option>
        {(targetView?.draft.document.outbounds ?? []).map((row, index) => <option key={index} value={row.id}>{row.id} · {row.tag} · {row.protocol}</option>)}
      </select></label> : <p>Dialer: Source has no reference; kept empty</p>}
      {needsDownloadDialer ? <label>Target download dialer proxy outbound<select aria-label="Target download dialer proxy outbound" disabled={!targetView || blocked} value={downloadDialer} onChange={(event) => setDownloadDialer(event.target.value)}>
        <option value="">Select a target outbound explicitly</option>
        {(targetView?.draft.document.outbounds ?? []).map((row, index) => <option key={index} value={row.id}>{row.id} · {row.tag} · {row.protocol}</option>)}
      </select></label> : <p>Download dialer: Source has no reference; kept empty</p>}
      <p className="muted">Confirm reuse of the saved upstream authentication and connection settings. Sensitive values are hidden; inspect them in the original editor. Source IP, interfaces, upstreams and certificate/key files must fit the target environment. Files and networks are not checked or deployed.</p>
      <section aria-label="Saved outbound environment values"><dl className="kv">
        {environmentValues.filter(([, value]) => value !== undefined && value !== '').map(([label, value]) =>
          <Fragment key={label}><dt>{label}</dt><dd>{typeof value === 'string' && /:\/\/|[@?#]/.test(value) ? 'Configured; value hidden. Inspect in the original editor.' : value}</dd></Fragment>)}
      </dl></section>
    </> : null}
    <p className="muted">Copy adds an outbound. Existing explicit routes are kept. Canonical sorting may change the implicit default outbound; choose a target inbound route explicitly.</p>
    {error ? <><ErrorBlock error={error} title="Cross-node outbound copy failed" /><p role="alert">{error.code} · {error.requestId}</p></> : null}
    {saved ? <p role="status">Target central Draft saved ({saved.outbound_id}). This operation did not Push. <Link to={`/nodes/${encodeURIComponent(saved.draft.node_id)}/xray`}>Open target saved Draft to edit or Compile</Link></p> : null}
    <div className="draft-actions">
      <button type="button" disabled={blocked || loading || !source || !targetView || !tag || (needsDependency && !dependency) || (needsDialer && !dialer) || (needsDownloadDialer && !downloadDialer)} onClick={() => { void submit(); }}>Copy and save outbound to target</button>
      <button type="button" onClick={onCancel}>Cancel cross-node outbound copy</button>
    </div>
  </div>;
}

export function CrossNodeOutboundCopyEditor({ client, view, disabled }: { client: ApiClient; view: DraftView; disabled: boolean }) {
  const [opened, setOpened] = useState<DraftView | null>(null);
  useEffect(() => { setOpened(null); }, [client, view, disabled]);
  return <section className="inbound-xhttp" aria-label="Cross-node saved outbound copy">
    <h3>Copy saved outbound to another node</h3>
    <p className="muted">Only saved source values participate. Unsaved local edits are kept. This command saves the target centrally; it does not Push.</p>
    <button type="button" disabled={disabled} onClick={() => setOpened(view)}>Copy saved outbound to another node</button>
    {opened === view && !disabled ? <CopyForm client={client} view={view} onCancel={() => setOpened(null)} /> : null}
  </section>;
}
