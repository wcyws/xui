/**
 * Persisted Draft workspace plus the existing read-only snapshot/live-task UI.
 * The snapshot reads a node id from the route, loads node detail + the
 * Xray config snapshot from the ApiClient boundary, and renders inbounds /
 * outbounds read-only. The UI never assembles Xray JSON.
 *
 * If the node has a running task, it is observed live via `useWatchTask` so the
 * phase/log presentation components demonstrate streaming behavior.
 */

import { useCallback, useEffect, useMemo, useRef, useState } from 'react';
import { parse, stringify } from 'lossless-json';
import { useApiClient, type ApiError, type DraftImportFormat, type DraftView, type NodeDraft, type DraftPatch, type DraftValidation, type DraftCompilation, type DraftDiff } from '../api';
import { RelayPanel } from '../features/relay/RelayPanel';
import { DraftImport } from '../features/xray/DraftImport';
import { DraftExport } from '../features/xray/DraftExport';
import { CoreVersionPanel } from '../features/xray/CoreVersionPanel';
import { DraftRevisionsPanel } from '../features/xray/DraftRevisionsPanel';
import { InboundRawEditor } from '../features/xray/InboundRawEditor';
import { OutboundVLESSRawEditor } from '../features/xray/OutboundVLESSRawEditor';
import { InboundXHTTPEditor } from '../features/xray/InboundXHTTPEditor';
import { InboundTransportEditor } from '../features/xray/InboundTransportEditor';
import { InboundHysteriaEditor } from '../features/xray/InboundHysteriaEditor';
import { InboundRealityEditor } from '../features/xray/InboundRealityEditor';
import { InboundSockoptEditor } from '../features/xray/InboundSockoptEditor';
import { OutboundSockoptEditor } from '../features/xray/OutboundSockoptEditor';
import { OutboundVLESSConnectionEditor } from '../features/xray/OutboundVLESSConnectionEditor';
import { OutboundVLESSRealityEditor } from '../features/xray/OutboundVLESSRealityEditor';
import { OutboundVLESSTLSEditor } from '../features/xray/OutboundVLESSTLSEditor';
import { OutboundVLESSTransportEditor } from '../features/xray/OutboundVLESSTransportEditor';
import { OutboundVLESSUpstreamEditor } from '../features/xray/OutboundVLESSUpstreamEditor';
import { OutboundVLESSXHTTPEditor } from '../features/xray/OutboundVLESSXHTTPEditor';
import { OutboundMuxEditor } from '../features/xray/OutboundMuxEditor';
import { OutboundBasicEditor } from '../features/xray/OutboundBasicEditor';
import { OutboundCreateEditor } from '../features/xray/OutboundCreateEditor';
import { OutboundCopyEditor } from '../features/xray/OutboundCopyEditor';
import { OutboundDeleteEditor } from '../features/xray/OutboundDeleteEditor';
import { InboundFinalMaskEditor } from '../features/xray/InboundFinalMaskEditor';
import { InboundTLSEditor } from '../features/xray/InboundTLSEditor';
import { InboundBasicEditor } from '../features/xray/InboundBasicEditor';
import { InboundCreateEditor } from '../features/xray/InboundCreateEditor';
import { CrossNodeOutboundCopyEditor } from '../features/xray/CrossNodeOutboundCopyEditor';
import { CrossNodeInboundCopyEditor } from '../features/xray/CrossNodeInboundCopyEditor';
import { InboundCopyEditor } from '../features/xray/InboundCopyEditor';
import { InboundDeleteEditor } from '../features/xray/InboundDeleteEditor';
import { OutboundHysteriaEditor } from '../features/xray/OutboundHysteriaEditor';
import { OutboundHysteriaFinalMaskEditor } from '../features/xray/OutboundHysteriaFinalMaskEditor';
import { OutboundHysteriaTLSEditor } from '../features/xray/OutboundHysteriaTLSEditor';
import { OutboundProxyEditor } from '../features/xray/OutboundProxyEditor';
import { OutboundWireGuardEditor } from '../features/xray/OutboundWireGuardEditor';
import { WarpWizard } from '../features/xray/WarpWizard';
import { CFXHTTPPresetEditor } from '../features/xray/CFXHTTPPresetEditor';
import { OutboundDirectEditor } from '../features/xray/OutboundDirectEditor';
import { DraftDiffPanel } from '../features/xray/DraftDiffPanel';
import { Link, useNavigate, useParams } from 'react-router-dom';
import { useNode, useSystemNodes, useXrayConfig } from '../hooks/useApiData';
import { useWatchTask } from '../hooks/useWatchTask';
import { useTasks } from '../hooks/useApiData';
import { ErrorBlock, EmptyState, Logs, PageHeader, Pill, Spinner, TaskPhases } from '../components';

const draftGroups = ['inbounds', 'outbounds', 'core', 'raw_patch'] as const;
type DraftGroup = typeof draftGroups[number];
type DraftTexts = Record<DraftGroup, string>;
const jsonText = (value: unknown) => stringify(value, null, 2) ?? 'null';
const draftTexts = (draft: NodeDraft): DraftTexts => ({
  inbounds: jsonText(draft.document.inbounds), outbounds: jsonText(draft.document.outbounds),
  core: jsonText(draft.document.core), raw_patch: jsonText(draft.document.raw_patch),
});

function DraftWorkspace({ nodeId }: { nodeId: string | undefined }) {
  const nodes = useSystemNodes();
  const client = useApiClient();
  const navigate = useNavigate();
  const [busy, setBusy] = useState(false);
  const selected = nodes.data?.find((node) => node.id === nodeId);
  return (
    <section className="panel draft-workspace" aria-label="Draft workspace">
      <h2>Draft workspace</h2>
      <p className="muted">Edit the central Draft. Saving and previewing do not apply it to the node.</p>
      {nodes.loading ? <Spinner label="Loading saved nodes…" /> : null}
      {nodes.error ? <ErrorBlock error={nodes.error} title="Failed to load saved nodes" /> : null}
      <label className="draft-node-selector">
        Saved Node
        <select value={selected?.id ?? ''} disabled={busy || nodes.loading || !!nodes.error}
          onChange={(event) => navigate(event.target.value
            ? `/nodes/${encodeURIComponent(event.target.value)}/xray` : '/xray')}>
          <option value="">Select a saved node</option>
          {nodes.data?.map((node) => <option key={node.id} value={node.id}>{node.alias} · {node.host} ({node.id})</option>)}
        </select>
      </label>
      {nodes.data?.length === 0 ? <EmptyState>No saved nodes.</EmptyState> : null}
      {nodeId && nodes.data && !selected ? <EmptyState>Selected node is not in the saved Node list.</EmptyState> : null}
      {selected ? <ApiDraftEditor client={client} nodeId={selected.id} onBusy={setBusy} /> : null}
    </section>
  );
}

function ApiDraftEditor({ client, nodeId, onBusy }: { client: ReturnType<typeof useApiClient>; nodeId: string; onBusy: (busy: boolean) => void }) {
  const target = useRef({ client, nodeId, key: 0 });
  const [coreBusy, setCoreBusy] = useState(false);
  if (target.current.client !== client || target.current.nodeId !== nodeId) {
    target.current = { client, nodeId, key: target.current.key + 1 };
  }
  return <DraftEditor key={target.current.key} nodeId={nodeId} onBusy={onBusy} coreBusy={coreBusy} onCorePending={setCoreBusy} />;
}

function DraftEditor({ nodeId, onBusy, coreBusy, onCorePending }: { nodeId: string; onBusy: (busy: boolean) => void; coreBusy: boolean; onCorePending: (busy: boolean) => void }) {
  const client = useApiClient();
  const [view, setView] = useState<DraftView | null>(null);
  const [texts, setTexts] = useState<DraftTexts | null>(null);
  const [formsEditKey, setFormsEditKey] = useState(0);
  const [pending, setPending] = useState<string | null>('Loading saved Draft');
  const [error, setError] = useState<ApiError | null>(null);
  const [validation, setValidation] = useState<DraftValidation | null>(null);
  const [preview, setPreview] = useState<DraftCompilation | null>(null);
  const [diff, setDiff] = useState<DraftDiff | null>(null);
  const active = useRef(false);
  const importAbort = useRef<AbortController | null>(null);
  const [saved, setSaved] = useState(false);
  const [relayBusy, setRelayBusy] = useState(false);
  const relayPending = useCallback((busy: boolean) => { setRelayBusy(busy); onBusy(busy); }, [onBusy]);
  const [warpBusy, setWarpBusy] = useState(false);
  const warpPending = useCallback((busy: boolean) => setWarpBusy(busy), []);
  const [presetBusy, setPresetBusy] = useState(false);
  const presetPending = useCallback((busy: boolean) => setPresetBusy(busy), []);
  const editorDisabled = !!pending || relayBusy || warpBusy || coreBusy || presetBusy;
  useEffect(() => { onBusy(editorDisabled); }, [editorDisabled, onBusy]);

  function acceptView(next: DraftView) {
    setView(next);
    setTexts(draftTexts(next.draft));
    setSaved(false);
  }
  useEffect(() => {
    let active = true;
    onBusy(true);
    client.getDraft(nodeId).then((result) => {
      if (!active) return;
      if (result.ok) acceptView(result.value);
      else setError(result.error);
      setPending(null);
      onBusy(false);
    });
    return () => { active = false; onBusy(false); };
  }, [client, nodeId, onBusy]);

  useEffect(() => {
    active.current = true;
    return () => { active.current = false; importAbort.current?.abort(); };
  }, []);

  const baseline = view ? draftTexts(view.draft) : null;
  const changed = draftGroups.filter((group) => texts && texts[group] !== baseline?.[group]);
  const edits = useMemo(() => {
    const patch: DraftPatch = {};
    const errors: Partial<Record<DraftGroup, string>> = {};
    if (texts) for (const group of draftGroups) {
      try {
        const value = parse(texts[group]);
        if (texts[group] !== baseline?.[group]) Object.assign(patch, { [group]: value });
      } catch (cause) {
        errors[group] = cause instanceof Error ? cause.message : String(cause);
      }
    }
    return { patch, errors };
  }, [texts, view]);

  function begin(label: string) {
    setPending(label);
    onBusy(true);
    setError(null);
    setValidation(null);
    setPreview(null);
    setDiff(null);
  }
  function finish() { setPending(null); onBusy(false); }
  async function reload() {
    begin('Reading saved Draft');
    const result = await client.getDraft(nodeId);
    if (!active.current) return;
    if (result.ok) acceptView(result.value);
    else setError(result.error);
    finish();
  }
  async function save() {
    begin('Saving Draft');
    const result = await client.patchDraft(nodeId, edits.patch);
    if (!active.current) return;
    if (result.ok && view) {
      acceptView({ ...view, draft: result.value });
      setSaved(true);
    }
    else if (!result.ok) setError(result.error);
    finish();
  }
  async function importDraft(file: File, format: DraftImportFormat) {
    if (editorDisabled || !view || importAbort.current) return;
    begin('Importing and saving Draft');
    importAbort.current = new AbortController();
    const result = await client.importNodeDraft(nodeId, file, importAbort.current.signal, format);
    if (!active.current) return;
    importAbort.current = null;
    if (result.ok) {
      acceptView({ ...view, draft: result.value });
      setSaved(true);
      setFormsEditKey((key) => key + 1);
    } else setError(result.error);
    finish();
  }
  async function restore(revisionId: string) {
    begin('Restoring historical Document');
    const result = await client.restoreDraft(nodeId, revisionId);
    if (!active.current) return false;
    if (result.ok && view) {
      acceptView({ ...view, draft: result.value });
      setSaved(true);
    } else if (!result.ok) setError(result.error);
    finish();
    return result.ok;
  }
  async function validate() {
    begin('Validating saved Draft');
    const result = await client.validateDraft(nodeId);
    if (!active.current) return;
    if (result.ok) setValidation(result.value);
    else setError(result.error);
    finish();
  }
  async function compile() {
    begin('Compiling saved Draft');
    const result = await client.compileDraft(nodeId);
    if (!active.current) return;
    if (result.ok) setPreview(result.value);
    else setError(result.error);
    finish();
  }
  async function compare() {
    begin('Comparing saved Draft');
    const result = await client.diffDraft(nodeId);
    if (!active.current) return;
    if (result.ok) setDiff(result.value);
    else setError(result.error);
    finish();
  }
  function editGroup(group: DraftGroup, value: string) {
    setFormsEditKey((key) => key + 1);
    setTexts((current) => current ? { ...current, [group]: value } : current);
    setValidation(null);
    setPreview(null);
    setDiff(null);
  }
  return (
    <div className="draft-editor">
      <div className="draft-actions">
        <button type="button" disabled={editorDisabled} onClick={reload}>Reload saved Draft</button>
        <button type="button" disabled={editorDisabled || !view || Object.keys(edits.errors).length > 0} onClick={save}>Save Draft</button>
        {view ? <DraftExport client={client} nodeId={nodeId} disabled={editorDisabled} /> : null}
        <button type="button" disabled={editorDisabled || !view} onClick={validate}>Validate saved Draft</button>
        <button type="button" disabled={editorDisabled || !view} onClick={compile}>Compile saved Draft</button>
        <button type="button" disabled={editorDisabled || !view} onClick={compare}>Compare saved Draft with last confirmed applied revision</button>
        <Link className="link-button" to="/deployments">Open explicit Push</Link>
      </div>
      {view ? <DraftImport nodeId={nodeId} disabled={editorDisabled} hasLocalEdits={changed.length > 0} onConfirm={(file, format) => { void importDraft(file, format); }} /> : null}
      {view ? <RelayPanel client={client} view={view} disabled={!!pending || warpBusy || presetBusy || changed.length > 0} onBusy={relayPending} onSaved={acceptView} /> : null}
      {view ? <DraftRevisionsPanel nodeId={nodeId} disabled={editorDisabled} onRestore={restore} /> : null}
      {pending ? <Spinner label={`${pending}…`} /> : null}
      {error ? <>
        <ErrorBlock error={error} title="Draft operation failed" />
        <pre className="draft-json">{jsonText({ code: error.code, request_id: error.requestId, details: error.details })}</pre>
      </> : null}
      {view && texts ? <>
        <CoreVersionPanel client={client} nodeId={nodeId} coreText={texts.core} savedTarget={view.draft.document.core.target_version} disabled={!!pending || relayBusy || warpBusy || coreBusy || presetBusy} onPending={onCorePending} onSubmit={(text) => editGroup('core', text)} />
 <p role="status">{changed.length ? 'Local changes are not saved.' : saved ? 'Central Draft saved; explicit Push is still required.' : 'Central Draft loaded; node application is not confirmed by this workspace.'}</p>
        <p className="muted">Reload replaces local edits. Save replaces only changed groups. Validate and Compile each read the backend saved Draft; they do not save local edits.</p>
        <dl className="kv">
          <dt>node_id</dt><dd className="mono">{view.draft.node_id}</dd>
          <dt>draft_version</dt><dd>{String(view.draft.draft_version)}</dd>
          <dt>created_at</dt><dd>{view.draft.created_at}</dd>
          <dt>updated_at</dt><dd>{view.draft.updated_at}</dd>
          <dt>last_applied_revision</dt><dd className="mono">{view.draft.last_applied_revision || 'None confirmed'}</dd>
        </dl>
        <p className="muted">The last applied identifier does not prove that the current Draft has been applied.</p>
        <CrossNodeInboundCopyEditor client={client} view={view} disabled={editorDisabled} />
        <CrossNodeOutboundCopyEditor client={client} view={view} disabled={editorDisabled} />
        <InboundCreateEditor key={`inbound-create-${formsEditKey}`} inboundsText={texts.inbounds} disabled={editorDisabled}
          onSubmit={(text) => editGroup('inbounds', text)} />
        <CFXHTTPPresetEditor key={`cfxhttp-${formsEditKey}`} client={client} nodeId={nodeId} inboundsText={texts.inbounds}
          outboundsText={texts.outbounds} disabled={!!pending || relayBusy || warpBusy || coreBusy} onPending={presetPending}
          onSubmit={(text) => editGroup('inbounds', text)} />
        <InboundCopyEditor key={`inbound-copy-${formsEditKey}`} inboundsText={texts.inbounds} disabled={editorDisabled}
          onSubmit={(text) => editGroup('inbounds', text)} />
        <InboundDeleteEditor key={`inbound-delete-${formsEditKey}`} nodeId={nodeId} inboundsText={texts.inbounds}
          nodeClients={view.node_clients} disabled={editorDisabled} onSubmit={(text) => editGroup('inbounds', text)} />
        <Link className="link-button" to="/clients">Open Clients to associate saved inbounds</Link>
        <InboundBasicEditor key={`basic-${formsEditKey}`} client={client} inboundsText={texts.inbounds} outboundsText={texts.outbounds} disabled={editorDisabled}
          onSubmit={(value) => editGroup('inbounds', value)} />
        <InboundRawEditor key={`inbound-raw-${formsEditKey}`} inboundsText={texts.inbounds} disabled={editorDisabled}
          onSubmit={(value) => editGroup('inbounds', value)} />
        <OutboundVLESSRawEditor key={`outbound-vless-raw-${formsEditKey}`} outboundsText={texts.outbounds} disabled={editorDisabled}
          onSubmit={(value) => editGroup('outbounds', value)} />
        <InboundXHTTPEditor key={`xhttp-${formsEditKey}`} inboundsText={texts.inbounds} disabled={editorDisabled}
          onSubmit={(value) => editGroup('inbounds', value)} />
        <InboundTransportEditor key={`transport-${formsEditKey}`} inboundsText={texts.inbounds} disabled={editorDisabled}
          onSubmit={(value) => editGroup('inbounds', value)} />
        <InboundHysteriaEditor key={`hysteria-${formsEditKey}`} inboundsText={texts.inbounds} disabled={editorDisabled}
          onSubmit={(value) => editGroup('inbounds', value)} />
        <InboundTLSEditor key={`tls-${formsEditKey}`} inboundsText={texts.inbounds} disabled={editorDisabled}
          onSubmit={(value) => editGroup('inbounds', value)} />
        <InboundRealityEditor key={`reality-${formsEditKey}`} client={client} inboundsText={texts.inbounds} disabled={editorDisabled}
          onSubmit={(value) => editGroup('inbounds', value)} />
        <InboundSockoptEditor key={`sockopt-${formsEditKey}`} inboundsText={texts.inbounds} disabled={editorDisabled}
          onSubmit={(value) => editGroup('inbounds', value)} />
        <InboundFinalMaskEditor key={`finalmask-${formsEditKey}`} inboundsText={texts.inbounds} disabled={editorDisabled}
          onSubmit={(value) => editGroup('inbounds', value)} />
        <WarpWizard key={`warp-${formsEditKey}`} client={client} outboundsText={texts.outbounds}
          disabled={!!pending || relayBusy || coreBusy || presetBusy} onPending={warpPending} onSubmit={(text) => editGroup('outbounds', text)} />
        <OutboundCreateEditor key={`outbound-create-${formsEditKey}`} outboundsText={texts.outbounds} disabled={editorDisabled}
          onSubmit={(text) => editGroup('outbounds', text)} />
        <OutboundCopyEditor key={`outbound-copy-${formsEditKey}`} outboundsText={texts.outbounds} disabled={editorDisabled}
          onSubmit={(text) => editGroup('outbounds', text)} />
        <OutboundDeleteEditor key={`outbound-delete-${formsEditKey}`} nodeId={nodeId} inboundsText={texts.inbounds} outboundsText={texts.outbounds} disabled={editorDisabled}
          onSubmit={(text) => editGroup('outbounds', text)} />
        <OutboundBasicEditor key={`outbound-basic-${formsEditKey}`} outboundsText={texts.outbounds} disabled={editorDisabled}
          onSubmit={(text) => editGroup('outbounds', text)} />
        <OutboundSockoptEditor key={`outbound-sockopt-${formsEditKey}`} outboundsText={texts.outbounds} disabled={editorDisabled}
          onSubmit={(text) => editGroup('outbounds', text)} />
        <OutboundVLESSConnectionEditor key={`outbound-vless-connection-${formsEditKey}`} outboundsText={texts.outbounds} disabled={editorDisabled}
          onSubmit={(text) => editGroup('outbounds', text)} />
        <OutboundVLESSUpstreamEditor key={`outbound-vless-upstream-${formsEditKey}`} outboundsText={texts.outbounds} disabled={editorDisabled}
          onSubmit={(text) => editGroup('outbounds', text)} />
        <OutboundVLESSXHTTPEditor key={`outbound-vless-xhttp-${formsEditKey}`} outboundsText={texts.outbounds} disabled={editorDisabled}
          onSubmit={(text) => editGroup('outbounds', text)} />
        <OutboundVLESSTLSEditor key={`outbound-vless-tls-${formsEditKey}`} outboundsText={texts.outbounds} disabled={editorDisabled}
          onSubmit={(text) => editGroup('outbounds', text)} />
        <OutboundVLESSRealityEditor key={`outbound-vless-reality-${formsEditKey}`} outboundsText={texts.outbounds} disabled={editorDisabled}
          onSubmit={(text) => editGroup('outbounds', text)} />
        <OutboundVLESSTransportEditor key={`outbound-vless-transport-${formsEditKey}`} outboundsText={texts.outbounds} disabled={editorDisabled}
          onSubmit={(text) => editGroup('outbounds', text)} />
        <OutboundMuxEditor key={`outbound-mux-${formsEditKey}`} outboundsText={texts.outbounds} disabled={editorDisabled}
          onSubmit={(text) => editGroup('outbounds', text)} />
        <OutboundProxyEditor key={`proxy-${formsEditKey}`} outboundsText={texts.outbounds} disabled={editorDisabled}
          onSubmit={(value) => editGroup('outbounds', value)} />
        <OutboundDirectEditor key={`direct-${formsEditKey}`} outboundsText={texts.outbounds} disabled={editorDisabled}
          onSubmit={(value) => editGroup('outbounds', value)} />
        <OutboundHysteriaEditor key={`outbound-hysteria-${formsEditKey}`} outboundsText={texts.outbounds} disabled={editorDisabled}
          onSubmit={(value) => editGroup('outbounds', value)} />
        <OutboundHysteriaTLSEditor key={`outbound-hysteria-tls-${formsEditKey}`} outboundsText={texts.outbounds} disabled={editorDisabled}
          onSubmit={(value) => editGroup('outbounds', value)} />
        <OutboundHysteriaFinalMaskEditor key={`outbound-hysteria-finalmask-${formsEditKey}`} outboundsText={texts.outbounds} disabled={editorDisabled}
          onSubmit={(value) => editGroup('outbounds', value)} />
        <OutboundWireGuardEditor key={`wireguard-${formsEditKey}`} outboundsText={texts.outbounds} disabled={editorDisabled}
          onSubmit={(value) => editGroup('outbounds', value)} />
        <div className="draft-groups">
          {draftGroups.map((group) => <label className="draft-group" key={group}>
            <span>{group}{changed.includes(group) ? ' · unsaved' : ''}</span>
            <textarea aria-label={group} spellCheck={false} disabled={editorDisabled} value={texts[group]}
              onChange={(event) => editGroup(group, event.target.value)} />
            {edits.errors[group] ? <span role="alert" className="draft-edit-error">JSON edit error: {edits.errors[group]}</span> : null}
          </label>)}
        </div>
        <p className="muted">Raw patch: present=false/value=null removes it; present=true/value=null is explicit JSON null. Keep provider field names and complete typed groups. Managed clients and bindings are read-only.</p>
        <details><summary>Node clients (read-only, provider order)</summary><pre className="draft-json">{jsonText(view.node_clients)}</pre></details>
      </> : null}
      {validation ? <section aria-label="Saved Draft validation">
        <h3>Saved Draft validation</h3>
        <Pill tone={validation.valid ? 'good' : 'bad'}>{validation.valid ? 'Model validation passed' : 'Model validation failed'}</Pill>
        <p className="muted">Backend read for this request. Model validation does not establish compilation or node application.</p>
        <pre className="draft-json">{jsonText(validation)}</pre>
      </section> : null}
      {preview ? <section aria-label="Compiled Draft preview">
        <h3>Final JSON preview</h3>
        <p className="muted">This request's backend read; no source Draft version is provided. Local edits are not included. No revision or node application was created.</p>
        <pre className="draft-json" aria-label="Final compiled JSON">{jsonText(preview.json)}</pre>
        <details><summary>Complete compiler result, maps, warnings, validation and trace</summary><pre className="draft-json">{jsonText(preview)}</pre></details>
      </section> : null}
      {diff ? <DraftDiffPanel diff={diff} /> : null}
    </div>
  );
}

function findRunningTaskForNode(tasks: ReturnType<typeof useTasks>['data'], nodeId: string) {
  return tasks?.find((t) => t.target === nodeId && t.state === 'running');
}

export function XrayPage() {
  const { nodeId } = useParams<{ nodeId: string }>();
  const node = useNode(nodeId);
  const xray = useXrayConfig(nodeId);
  const tasks = useTasks();
  const runningTaskId = findRunningTaskForNode(tasks.data, nodeId ?? '')?.id;
  const watched = useWatchTask(runningTaskId);

  return (
    <div className="page">
      <PageHeader
        title="Xray"
        subtitle={nodeId ? `Config snapshot for ${nodeId}` : 'Select a node'}
        actions={
          <Link className="link-button" to="/nodes">
            &larr; Nodes
          </Link>
        }
      />

      <DraftWorkspace nodeId={nodeId} />

      {!nodeId ? (
        <EmptyState>No node selected.</EmptyState>
      ) : null}

      {node.loading ? <Spinner label="Loading node…" /> : null}
      {node.error ? <ErrorBlock error={node.error} title="Failed to load node" /> : null}
      {node.data ? (
        <section className="panel">
          <div className="panel__head">
            <h2>{node.data.name}</h2>
            <Pill tone={node.data.online ? 'good' : 'bad'}>
              {node.data.online ? 'online' : 'offline'}
            </Pill>
          </div>
          <dl className="kv">
            <dt>Region</dt>
            <dd>{node.data.region}</dd>
            <dt>Address</dt>
            <dd className="mono">{node.data.address}</dd>
            <dt>Xray</dt>
            <dd>{node.data.xrayVersion ?? '—'}</dd>
            <dt>Last seen</dt>
            <dd>{node.data.lastSeenAt ?? '—'}</dd>
            {node.data.notes ? (
              <>
                <dt>Notes</dt>
                <dd>{node.data.notes}</dd>
              </>
            ) : null}
          </dl>
        </section>
      ) : null}

      {xray.loading ? <Spinner label="Loading Xray config…" /> : null}
      {xray.error ? <ErrorBlock error={xray.error} title="Failed to load Xray config" /> : null}
      {xray.data ? (
        <section className="panel">
          <div className="panel__head">
            <h2>Config snapshot</h2>
            <Pill tone={xray.data.valid ? 'good' : 'bad'}>
              {xray.data.valid ? 'valid' : 'invalid'}
            </Pill>
          </div>
          <p className="muted">
            Applied {xray.data.appliedAt} · {xray.data.ruleCount} routing rules · xray{' '}
            {xray.data.xrayVersion}
          </p>
          <h3>Inbounds ({xray.data.inbounds.length})</h3>
          <table className="config-table">
            <thead>
              <tr>
                <th>Tag</th>
                <th>Protocol</th>
                <th>Port</th>
                <th>Enabled</th>
              </tr>
            </thead>
            <tbody>
              {xray.data.inbounds.map((ib) => (
                <tr key={ib.id}>
                  <td className="mono">{ib.tag}</td>
                  <td>{ib.protocol}</td>
                  <td>{ib.port}</td>
                  <td>
                    <Pill tone={ib.enabled ? 'good' : 'neutral'}>
                      {ib.enabled ? 'on' : 'off'}
                    </Pill>
                  </td>
                </tr>
              ))}
            </tbody>
          </table>
          <h3>Outbounds ({xray.data.outbounds.length})</h3>
          <table className="config-table">
            <thead>
              <tr>
                <th>Tag</th>
                <th>Protocol</th>
                <th>Enabled</th>
              </tr>
            </thead>
            <tbody>
              {xray.data.outbounds.map((ob) => (
                <tr key={ob.id}>
                  <td className="mono">{ob.tag}</td>
                  <td>{ob.protocol}</td>
                  <td>
                    <Pill tone={ob.enabled ? 'good' : 'neutral'}>
                      {ob.enabled ? 'on' : 'off'}
                    </Pill>
                  </td>
                </tr>
              ))}
            </tbody>
          </table>
        </section>
      ) : null}

      {runningTaskId ? (
        <section className="panel">
          <div className="panel__head">
            <h2>Live task {runningTaskId}</h2>
            {watched.task ? <Pill tone="warn">{watched.task.state}</Pill> : null}
          </div>
          {watched.loading && !watched.task ? <Spinner label="Watching task…" /> : null}
          {watched.error ? <ErrorBlock error={watched.error} title="Task failure" /> : null}
          {watched.task ? <TaskPhases task={watched.task} /> : null}
          {watched.task ? <Logs logs={watched.task.logs} limit={20} /> : null}
        </section>
      ) : null}
    </div>
  );
}
