import { Fragment, useEffect, useRef, useState } from 'react';
import { Link } from 'react-router-dom';
import type { ApiClient, ApiError, CopyInboundResult, DraftView, NodeSummary } from '../../api';
import { ErrorBlock, Spinner } from '../../components';

function CopyForm({ client, view, onCancel }: { client: ApiClient; view: DraftView; onCancel: () => void }) {
  const [nodes, setNodes] = useState<NodeSummary[]>([]);
  const [sourceId, setSourceId] = useState('');
  const [targetId, setTargetId] = useState('');
  const [targetView, setTargetView] = useState<DraftView | null>(null);
  const [tag, setTag] = useState('');
  const [port, setPort] = useState('');
  // null is unselected; the empty string is an explicit no-mapping choice.
  const [outbound, setOutbound] = useState<string | null>(null);
  const [choices, setChoices] = useState<Record<string, string>>({});
  const [loading, setLoading] = useState(false);
  const [pending, setPending] = useState(false);
  const [error, setError] = useState<ApiError | null>(null);
  const [saved, setSaved] = useState<CopyInboundResult | null>(null);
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

  const members = view.node_clients.filter((member) => member.Binding.InboundIDs?.includes(sourceId));
  const existing = new Map(targetView?.node_clients.map((member) => [member.ClientID, member.Binding]));
  const newMembers = members.filter((member) => !existing.has(member.ClientID));
  const source = (view.draft.document.inbounds ?? []).find((inbound) => inbound.id === sourceId);
  // These are saved wire fields, not an object/configuration dump.
  const masquerade = (source?.transport?.Hysteria as {
    Masquerade?: { Type?: string; Dir?: string; URL?: string; Content?: string; Headers?: Record<string, string> };
  } | null | undefined)?.Masquerade;
  const realityTarget = source?.security?.Reality?.Target;
  const targetHasURL = realityTarget && /:\/\/|[@?#]/.test(realityTarget);
  const environmentValues: [string, string | undefined][] = [
    ['Listen', source?.listen],
    ['Sockopt interface', source?.sockopt?.interface],
    ['Sockopt dialerProxy', source?.sockopt?.dialerProxy],
    ['Masquerade type', masquerade?.Type],
    ['Masquerade file directory', masquerade?.Dir],
    ['REALITY target', targetHasURL ? undefined : realityTarget],
  ];
  source?.security?.TLS?.Certificates?.forEach((certificate, index) => {
    environmentValues.push([`Certificate ${index + 1} certificateFile`, certificate.certificateFile],
      [`Certificate ${index + 1} keyFile`, certificate.keyFile]);
  });
  const hiddenValues: [string, unknown][] = [
    ['REALITY target URL', targetHasURL],
    ['REALITY private key', source?.security?.Reality?.PrivateKey],
    ['TLS ECH server keys', source?.security?.TLS?.ECHServerKeys],
    ['Hysteria authentication', source?.transport?.Hysteria?.Auth],
    ['WebSocket headers', source?.transport?.WS?.Headers],
    ['Masquerade URL', masquerade?.URL],
    ['Masquerade content', masquerade?.Content],
    ['Masquerade headers', masquerade?.Headers],
  ];
  const validPort = /^\d+$/.test(port) && Number(port) >= 1 && Number(port) <= 65535;
  async function selectTarget(id: string) {
    const request = ++generation.current;
    setTargetId(id); setTargetView(null); setOutbound(null); setChoices({}); setError(null); setSaved(null);
    setLoading(!!id);
    if (!id) return;
    const result = await client.getDraft(id);
    if (!active.current || generation.current !== request) return;
    if (result.ok) setTargetView(result.value);
    else setError(result.error);
    setLoading(false);
  }
  async function submit() {
    if (!targetView || outbound === null) return;
    const request = ++generation.current;
    const bindingDefaults = Object.fromEntries(newMembers.map((member) => [member.ClientID, choices[member.ClientID] === 'true']));
    setPending(true); setError(null); setSaved(null);
    const result = await client.copyInbound(view.draft.node_id, sourceId, {
      target_node_id: targetId, tag, port: Number(port), default_outbound_id: outbound, binding_defaults: bindingDefaults,
    });
    if (!active.current || generation.current !== request) return;
    if (result.ok) setSaved(result.value);
    else setError(result.error);
    setPending(false);
  }
  return <div role="dialog" aria-label="Cross-node inbound copy" className="inbound-xhttp-form">
    <label>Saved source<select aria-label="Saved inbound copy source" disabled={pending || !!saved} value={sourceId} onChange={(event) => {
      setSourceId(event.target.value); setChoices({}); setError(null); setSaved(null);
    }}>
      <option value="">Select a saved inbound</option>
      {(view.draft.document.inbounds ?? []).filter((inbound) => inbound.protocol === 'vless' || inbound.protocol === 'hysteria2')
        .map((inbound) => <option key={inbound.id} value={inbound.id}>{inbound.id} · {inbound.tag} · {inbound.protocol}</option>)}
    </select></label>
    <label>Target Node<select aria-label="Cross-node copy target" disabled={pending || !!saved} value={targetId} onChange={(event) => { void selectTarget(event.target.value); }}>
      <option value="">Select another saved Node</option>
      {nodes.map((node) => <option key={node.id} value={node.id}>{node.alias} ({node.id})</option>)}
    </select></label>
    {loading ? <Spinner label="Reading target saved Draft and bindings…" /> : null}
    <label>New tag<input aria-label="Cross-node copied tag" disabled={pending || !!saved} value={tag} onChange={(event) => setTag(event.target.value)} /></label>
    <label>New port<input aria-label="Cross-node copied port" disabled={pending || !!saved} inputMode="numeric" value={port} onChange={(event) => setPort(event.target.value)} /></label>
    <label>Target outbound<select aria-label="Target default outbound" disabled={!targetView || pending || !!saved} value={outbound === null ? 'unselected' : `id:${outbound}`} onChange={(event) => setOutbound(event.target.value === 'unselected' ? null : event.target.value.slice(3))}>
      <option value="unselected">Select a target outbound or no mapping</option>
      <option value="id:">No explicit mapping</option>
      {(targetView?.draft.document.outbounds ?? []).map((row) => <option key={row.id} value={`id:${row.id}`}>{row.id} · {row.tag}</option>)}
    </select></label>
    <p className="muted">All saved source members, including disabled members, are copied as references to the same Global Clients. The target node-level Enabled state determines compilation for all their target inbounds.</p>
    {source && targetView ? <ul>{members.map((member) => {
      const binding = existing.get(member.ClientID);
      return <li key={member.ClientID}>
        {member.ClientID} — source {member.Binding.Enabled ? 'Enabled' : 'Disabled'}; {binding
          ? `existing target ${binding.Enabled ? 'Enabled' : 'Disabled'} (kept)`
          : <label>New target state<select aria-label={`New binding ${member.ClientID}`} disabled={pending || !!saved} value={choices[member.ClientID] ?? ''}
            onChange={(event) => setChoices((current) => ({ ...current, [member.ClientID]: event.target.value }))}>
            <option value="">Choose Enabled or Disabled</option><option value="true">Enabled</option><option value="false">Disabled</option>
          </select></label>}
      </li>;
    })}</ul> : null}
    {source ? <p className="muted">Full saved {source.protocol} configuration will be copied. Confirm that listen addresses, interfaces, certificate paths, masquerade and REALITY targets fit the target environment. Sensitive values are hidden. Files and keys are not deployed. Profile references are retained; unavailable Profiles can still fail Compile.</p> : null}
    {source ? <section aria-label="Saved target environment values">
      <p>Confirm these saved values in the target environment:</p>
      <dl className="kv">
        {environmentValues.filter(([, value]) => value !== undefined && value !== '').map(([label, value]) =>
          <Fragment key={label}><dt>{label}</dt><dd>{value}</dd></Fragment>)}
        {hiddenValues.filter(([, value]) => !!value).map(([label]) =>
          <Fragment key={label}><dt>{label}</dt><dd>Configured; inspect in the original editor. Value hidden.</dd></Fragment>)}
      </dl>
    </section> : null}
    {error ? <><ErrorBlock error={error} title="Cross-node copy failed" /><p role="alert">{error.code} · {error.requestId}</p></> : null}
    {saved ? <p role="status">Target central Draft and bindings saved ({saved.inbound_id}). This operation did not Push. <Link to={`/nodes/${encodeURIComponent(saved.draft.node_id)}/xray`}>Open target saved Draft to edit or Compile</Link></p> : null}
    <div className="draft-actions">
      <button type="button" disabled={pending || !!saved || loading || !source || !targetView || !tag || !validPort || outbound === null || newMembers.some((member) => !choices[member.ClientID])}
        onClick={() => { void submit(); }}>Copy and save to target</button>
      <button type="button" onClick={onCancel}>Cancel cross-node copy</button>
    </div>
  </div>;
}

export function CrossNodeInboundCopyEditor({ client, view, disabled }: { client: ApiClient; view: DraftView; disabled: boolean }) {
  const [opened, setOpened] = useState<DraftView | null>(null);
  useEffect(() => { setOpened(null); }, [client, view, disabled]);
  return <section className="inbound-xhttp" aria-label="Cross-node saved inbound copy">
    <h3>Copy saved inbound to another node</h3>
    <p className="muted">Only the source saved in the center participates. Unsaved local edits are kept and are not saved by this command. Copy saves the target Draft and bindings together; it does not Push.</p>
    <button type="button" disabled={disabled} onClick={() => setOpened(view)}>Copy saved inbound to another node</button>
    {opened === view && !disabled ? <CopyForm client={client} view={view} onCancel={() => setOpened(null)} /> : null}
  </section>;
}
