/**
 * The selected node's persisted Draft workspace. Explicit clients that supply
 * the rich snapshot APIs can also display the read-only node and Xray panels.
 *
 * If the node has a running task, it is observed live via `useWatchTask` so the
 * phase/log presentation components demonstrate streaming behavior.
 */

import { useCallback, useEffect, useMemo, useRef, useState } from 'react';
import { parse, stringify } from 'lossless-json';
import { restApiClient, useApiClient, type ApiError, type DraftImportFormat, type DraftView, type NodeDraft, type DraftPatch, type DraftValidation, type DraftCompilation, type DraftDiff, type PushReview } from '../api';
import { EditorTabs, tabForValidationPath, type EditorTab } from '../features/xray/EditorTabs';
import { FirstCoreSetup } from '../features/xray/FirstCoreSetup';
import { RelayPanel } from '../features/relay/RelayPanel';
import { DraftImport } from '../features/xray/DraftImport';
import { DraftExport } from '../features/xray/DraftExport';
import { CoreSettingsForm, readCore } from '../features/xray/CoreSettingsForm';
import { SingBoxInboundForm } from '../features/xray/SingBoxInboundForm';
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
import { Link, useLocation, useNavigate, useParams } from 'react-router-dom';
import { useNode, useSystemNodes, useXrayConfig } from '../hooks/useApiData';
import { useWatchTask } from '../hooks/useWatchTask';
import { useTasks } from '../hooks/useApiData';
import { ErrorBlock, EmptyState, Logs, PageHeader, Pill, Spinner, TaskPhases } from '../components';

const draftGroups = ['inbounds', 'outbounds', 'core', 'raw_patch'] as const;
const draftGroupLabels = { inbounds: '入站', outbounds: '出站', core: '内核配置', raw_patch: '原始补丁' };
type DraftGroup = typeof draftGroups[number];
type DraftTexts = Record<DraftGroup, string>;
const jsonText = (value: unknown) => stringify(value, null, 2) ?? 'null';
const draftTexts = (draft: NodeDraft): DraftTexts => ({
  inbounds: jsonText(draft.document.inbounds), outbounds: jsonText(draft.document.outbounds),
  core: jsonText(draft.document.core), raw_patch: jsonText(draft.document.raw_patch),
});

function DraftWorkspace({ nodes, nodeId, onCoreRead }: { nodes: ReturnType<typeof useSystemNodes>; nodeId: string | undefined; onCoreRead: (type: string) => void }) {
  const client = useApiClient();
  const navigate = useNavigate();
  const [busy, setBusy] = useState(false);
  const selected = nodes.data?.find((node) => node.id === nodeId);
  return (
    <section className="panel draft-workspace" aria-label="节点配置草稿">
      <h2>配置草稿</h2>
      {nodes.loading ? <Spinner label="正在读取已保存的节点…" /> : null}
      {nodes.error ? <ErrorBlock error={nodes.error} title="已保存节点读取失败" /> : null}
      <label className="draft-node-selector">
        已保存节点
        <select aria-label="已保存节点" value={selected?.id ?? ''} disabled={busy || nodes.loading || !!nodes.error}
          onChange={(event) => navigate(event.target.value
            ? `/nodes/${encodeURIComponent(event.target.value)}/xray` : '/xray')}>
          <option value="">请选择已保存的节点</option>
          {nodes.data?.map((node) => <option key={node.id} value={node.id}>{node.alias} · {node.host}:{node.sshPort}</option>)}
        </select>
      </label>
      {nodes.data?.length === 0 ? <EmptyState>暂无已保存的节点。</EmptyState> : null}
      {nodeId && nodes.data && !selected ? <EmptyState>在已保存节点列表中找不到所选节点。</EmptyState> : null}
      {selected ? <ApiDraftEditor client={client} nodeId={selected.id} targetLabel={selected.alias + ' · ' + selected.host + ':' + selected.sshPort} onBusy={setBusy} onCoreRead={onCoreRead} /> : null}
    </section>
  );
}

function ApiDraftEditor({ client, nodeId, targetLabel, onBusy, onCoreRead }: { client: ReturnType<typeof useApiClient>; nodeId: string; targetLabel: string; onBusy: (busy: boolean) => void; onCoreRead: (type: string) => void }) {
  const target = useRef({ client, nodeId, key: 0 });
  const [coreBusy, setCoreBusy] = useState(false);
  if (target.current.client !== client || target.current.nodeId !== nodeId) {
    target.current = { client, nodeId, key: target.current.key + 1 };
  }
  return <DraftEditor key={target.current.key} nodeId={nodeId} targetLabel={targetLabel} onBusy={onBusy} coreBusy={coreBusy} onCorePending={setCoreBusy} onCoreRead={onCoreRead} />;
}

function DraftEditor({ nodeId, targetLabel, onBusy, coreBusy, onCorePending, onCoreRead }: { nodeId: string; targetLabel: string; onBusy: (busy: boolean) => void; coreBusy: boolean; onCorePending: (busy: boolean) => void; onCoreRead: (type: string) => void }) {
  const client = useApiClient();
  const [view, setView] = useState<DraftView | null>(null);
  const [texts, setTexts] = useState<DraftTexts | null>(null);
  const [formsEditKey, setFormsEditKey] = useState(0);
  const [pending, setPending] = useState<string | null>('正在加载已保存草稿');
  const [error, setError] = useState<ApiError | null>(null);
  const [validation, setValidation] = useState<DraftValidation | null>(null);
  const [preview, setPreview] = useState<DraftCompilation | null>(null);
  const [diff, setDiff] = useState<DraftDiff | null>(null);
  const active = useRef(false);
  const importAbort = useRef<AbortController | null>(null);
  const navigate = useNavigate();
  const location = useLocation();
  const [firstCore, setFirstCore] = useState<'xray' | 'sing-box'>('xray');
  const [activeTab, setActiveTab] = useState<EditorTab>('basic');
  const [confirmUnknown, setConfirmUnknown] = useState(false);
  const [review, setReview] = useState<PushReview | null>(null);
  const [saved, setSaved] = useState(false);
  const [relayBusy, setRelayBusy] = useState(false);
  const relayPending = useCallback((busy: boolean) => { setRelayBusy(busy); onBusy(busy); }, [onBusy]);
  const [warpBusy, setWarpBusy] = useState(false);
  const warpPending = useCallback((busy: boolean) => setWarpBusy(busy), []);
  const [presetBusy, setPresetBusy] = useState(false);
  const presetPending = useCallback((busy: boolean) => setPresetBusy(busy), []);
  const editorDisabled = !!pending || relayBusy || warpBusy || coreBusy || presetBusy;
  const savedSingBox = view?.draft.document.core.core_type === 'sing-box';
  const localCore = texts ? readCore(texts.core) : null;
  const emptyDraft = view && texts && !localCore?.core_type && !localCore?.target_version && !localCore?.api_address &&
    texts.inbounds === '[]' && texts.outbounds === '[]' && !view.draft.document.raw_patch.present;
  const firstSingBox = !!emptyDraft && firstCore === 'sing-box';
  const singBox = firstSingBox || (localCore ? localCore.core_type === 'sing-box' : savedSingBox);
  useEffect(() => { onBusy(editorDisabled); }, [editorDisabled, onBusy]);

  function acceptView(next: DraftView) {
    setReview(null);
    setView(next);
    setTexts(draftTexts(next.draft));
    setSaved(false);
    onCoreRead(next.draft.document.core.core_type);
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
    setConfirmUnknown(false);
    setReview(null);
    setPending(label);
    onBusy(true);
    setError(null);
    setValidation(null);
    setPreview(null);
    setDiff(null);
  }
  function finish() { setPending(null); onBusy(false); }
  async function reload() {
    begin('正在读取已保存草稿');
    const result = await client.getDraft(nodeId);
    if (!active.current) return;
    if (result.ok) acceptView(result.value);
    else setError(result.error);
    finish();
  }
  async function save() {
    begin('正在保存草稿');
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
    begin('正在导入并保存草稿');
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
    begin('正在恢复历史配置文档');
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
    begin('正在校验已保存草稿');
    const result = await client.validateDraft(nodeId);
    if (!active.current) return;
    if (result.ok) {
      setValidation(result.value);
      const finding = result.value.findings?.find(item => item.severity === 'error');
      if (finding) {
        const tab = tabForValidationPath(finding.path ?? '');
        setActiveTab(tab);
      }
    }
    else setError(result.error);
    finish();
  }
  async function compile() {
    begin('正在编译已保存草稿');
    const result = await client.compileDraft(nodeId);
    if (!active.current) return;
    if (result.ok) setPreview(result.value);
    else setError(result.error);
    finish();
  }
  async function reviewPush() {
    begin('正在读取将下发的配置');
    const result = await client.reviewPush(nodeId);
    if (!active.current) return;
    if (result.ok) setReview(result.value);
    else setError(result.error);
    finish();
  }
  async function confirmPush() {
    if (!review) return;
    begin('正在提交已核对配置');
    const result = await client.pushNodeConfig(nodeId, review.digest);
    if (!active.current) return;
    finish();
    if (result.ok) navigate('/tasks?task_id=' + encodeURIComponent(result.value.id), { state: { fleet: location.search } });
    else { setConfirmUnknown(result.error.cause !== 'backend_error'); setError(result.error); }
  }
  async function compare() {
    begin('正在比较已保存草稿');
    const result = await client.diffDraft(nodeId);
    if (!active.current) return;
    if (result.ok) setDiff(result.value);
    else setError(result.error);
    finish();
  }
  function editGroup(group: DraftGroup, value: string) {
    setReview(null);
    setFormsEditKey((key) => key + 1);
    setTexts((current) => current ? { ...current, [group]: value } : current);
    setValidation(null);
    setPreview(null);
    setDiff(null);
  }
  const coreForm = texts && <CoreSettingsForm coreText={texts.core} disabled={editorDisabled} onChange={text => editGroup('core', text)} />;
  return (
    <div className="draft-editor" onChangeCapture={() => setReview(null)}>
      <EditorTabs activeTab={activeTab} onChange={tab => { setReview(null); setActiveTab(tab); }} disabled={editorDisabled} />
      {emptyDraft ?
        <FirstCoreSetup core={firstCore} onCoreChange={setFirstCore} activeTab={activeTab} client={client} nodeId={nodeId} disabled={editorDisabled} onChange={(ins, outs, core) => {
          editGroup('inbounds', ins); editGroup('outbounds', outs); editGroup('core', jsonText(core));
        }} /> : null}
      <div hidden={activeTab !== 'basic'} className="advanced-shell">
      {!localCore?.core_type && !localCore?.target_version
        ? <details><summary>手动选择其他内核或配置</summary>{coreForm}</details> : coreForm}
      {view ? <details className="setup-note">
        <summary>首次部署前</summary>
        <ol>
          <li><Link to={`/nodes?quota=${encodeURIComponent(nodeId)}#node-quota`}>设置此节点的额度与计量方式</Link>。</li>
          <li>在“协议”中编辑入站，或使用首次配置的默认设置，然后保存草稿。</li>
          <li>分配访问权限时，在<Link to="/clients">客户端</Link>保存同一节点的入站绑定和客户端额度 B。</li>
        </ol>
      </details> : null}
      </div>
      <div className="draft-actions">
        <button type="button" disabled={editorDisabled} onClick={reload}>重新读取已保存草稿</button>
        <button type="button" disabled={editorDisabled || !view || !changed.length || Object.keys(edits.errors).length > 0} onClick={save}>保存草稿</button>
        <button type="button" disabled={editorDisabled || !view || changed.length > 0 || !localCore?.target_version} onClick={reviewPush}>快速部署 · 核对配置</button>
      </div>
      <div hidden={activeTab !== 'advanced'}>
      <div className="draft-actions">
        {view ? <DraftExport client={client} nodeId={nodeId} disabled={editorDisabled} /> : null}
        <button type="button" disabled={editorDisabled || !view} onClick={validate}>校验已保存草稿</button>
        <button type="button" disabled={editorDisabled || !view} onClick={compile}>编译已保存草稿</button>
        <button type="button" disabled={editorDisabled || !view} onClick={compare}>与最近确认应用的版本比较</button>
        <Link className="link-button" to={`/deployments?node_id=${encodeURIComponent(nodeId)}`}>前往部署应用</Link>
      </div>
      {savedSingBox ? <p className="muted">校验按后端本次读取的已保存目标版本执行。使用 TLS 的 sing-box 草稿由所选节点上的同版官方程序校验，无 TLS 的 sing-box 草稿由中心的同版官方程序校验。</p> : null}
      {view ? <DraftImport nodeId={nodeId} disabled={editorDisabled} hasLocalEdits={changed.length > 0} onConfirm={(file, format) => { void importDraft(file, format); }} /> : null}
      {view && !singBox ? <RelayPanel client={client} view={view} disabled={!!pending || warpBusy || presetBusy || changed.length > 0} onBusy={relayPending} onSaved={acceptView} /> : null}
      {view ? <DraftRevisionsPanel nodeId={nodeId} disabled={editorDisabled} onRestore={restore} /> : null}
      </div>
      {review ? <section className="advanced-panel" aria-label="快速部署核对">
        <h3>核对将下发的 Core JSON</h3>
        <p>目标节点 {targetLabel} · {review.core_type} {review.target_version}</p>
        <pre className="draft-json">{jsonText(review.json)}</pre>
        <button type="button" disabled={editorDisabled} onClick={confirmPush}>确认应用到此节点</button>
        <button type="button" disabled={editorDisabled} onClick={() => setReview(null)}>取消下发</button>
      </section> : null}
      {pending ? <Spinner label={`${pending}…`} /> : null}
      {error ? <>
        <ErrorBlock error={error} title={confirmUnknown ? '下发受理结果未知，请查看任务记录' : error.code === 'CONFLICT' ? '配置已变化，请重新核对' : '草稿操作失败'} />
        <pre className="draft-json">{jsonText({ code: error.code, request_id: error.requestId, details: error.details })}</pre>
      </> : null}
      {view && texts ? <>
        <details hidden={activeTab !== 'basic'} className="editor-group"><summary>内核版本</summary>
        <CoreVersionPanel key={singBox ? 'sing-box' : 'xray'} core={singBox ? 'sing-box' : 'xray'} client={client} nodeId={nodeId} coreText={texts.core} savedCore={view.draft.document.core.core_type} savedTarget={view.draft.document.core.target_version} disabled={!!pending || relayBusy || warpBusy || coreBusy || presetBusy} onPending={onCorePending} onSubmit={(text) => editGroup('core', text)} />
        </details>
        <p role="status">{changed.length ? '本地修改尚未保存。' : saved ? '草稿已保存到中心。应用到节点前，请手动下发。' : '已读取中心草稿，尚未确认节点已应用。'}</p>
        <details hidden={activeTab !== 'advanced'}><summary>草稿详细信息</summary>
        <p className="muted">重新读取会替换本地修改。保存只替换已修改的分组。校验和编译独立读取中心已保存草稿，不会保存本地修改。</p>
        <dl className="kv">
          <dt>节点 ID</dt><dd className="mono">{view.draft.node_id}</dd>
          <dt>已保存内核</dt><dd>{view.draft.document.core.core_type || '未设置'}</dd>
          <dt>已保存目标版本</dt><dd>{view.draft.document.core.target_version || '未设置'}</dd>
          <dt>草稿版本</dt><dd>{String(view.draft.draft_version)}</dd>
          <dt>创建时间</dt><dd>{view.draft.created_at}</dd>
          <dt>更新时间</dt><dd>{view.draft.updated_at}</dd>
          <dt>最近应用的修订</dt><dd className="mono">{view.draft.last_applied_revision || '尚未确认'}</dd>
        </dl>
        <p className="muted">最近应用的修订标识仅记录上次应用，当前草稿的应用情况需单独核对。</p>
        </details>
        {singBox ? <div hidden={firstSingBox || !['protocol', 'stream', 'security'].includes(activeTab)}><SingBoxInboundForm activeTab={activeTab} inboundsText={texts.inbounds} outboundsText={texts.outbounds} disabled={editorDisabled}
          onChange={(inbounds, outbounds) => { editGroup('inbounds', inbounds); editGroup('outbounds', outbounds); }} /></div> : <>
        <details hidden={activeTab !== 'advanced'} className="editor-group"><summary>跨节点复制</summary>
        <CrossNodeInboundCopyEditor client={client} view={view} disabled={editorDisabled} />
        <CrossNodeOutboundCopyEditor client={client} view={view} disabled={editorDisabled} />
        </details>
        <div className="advanced-panel" hidden={activeTab !== 'protocol'}>
        <InboundCreateEditor key={`inbound-create-${formsEditKey}`} inboundsText={texts.inbounds} apiAddress={localCore?.api_address} disabled={editorDisabled}
          onSubmit={(text) => editGroup('inbounds', text)} />
        <CFXHTTPPresetEditor key={`cfxhttp-${formsEditKey}`} client={client} nodeId={nodeId} inboundsText={texts.inbounds}
          outboundsText={texts.outbounds} disabled={!!pending || relayBusy || warpBusy || coreBusy} onPending={presetPending}
          onSubmit={(text) => editGroup('inbounds', text)} />
        <InboundCopyEditor key={`inbound-copy-${formsEditKey}`} inboundsText={texts.inbounds} disabled={editorDisabled}
          onSubmit={(text) => editGroup('inbounds', text)} />
        <InboundDeleteEditor key={`inbound-delete-${formsEditKey}`} nodeId={nodeId} inboundsText={texts.inbounds}
          nodeClients={view.node_clients} disabled={editorDisabled} onSubmit={(text) => editGroup('inbounds', text)} />
        <Link className="link-button" to="/clients">前往客户端页关联已保存的入站</Link> · <Link to={`/deployments?node_id=${encodeURIComponent(nodeId)}`}>前往部署应用</Link>
        <InboundBasicEditor key={`basic-${formsEditKey}`} client={client} inboundsText={texts.inbounds} outboundsText={texts.outbounds} disabled={editorDisabled}
          onSubmit={(value) => editGroup('inbounds', value)} />
        </div>
        <div className="advanced-panel" hidden={activeTab !== 'stream'}>
        <InboundRawEditor key={`inbound-raw-${formsEditKey}`} inboundsText={texts.inbounds} disabled={editorDisabled}
          onSubmit={(value) => editGroup('inbounds', value)} />
        <OutboundVLESSRawEditor key={`outbound-vless-raw-${formsEditKey}`} outboundsText={texts.outbounds} disabled={editorDisabled}
          onSubmit={(value) => editGroup('outbounds', value)} />
        <InboundXHTTPEditor key={`xhttp-${formsEditKey}`} inboundsText={texts.inbounds} disabled={editorDisabled}
          onSubmit={(value) => editGroup('inbounds', value)} />
        <InboundTransportEditor key={`transport-${formsEditKey}`} inboundsText={texts.inbounds} disabled={editorDisabled}
          onSubmit={(value) => editGroup('inbounds', value)} />
        </div>
        <div className="advanced-panel" hidden={activeTab !== 'protocol'}>
        <InboundHysteriaEditor key={`hysteria-${formsEditKey}`} inboundsText={texts.inbounds} disabled={editorDisabled}
          onSubmit={(value) => editGroup('inbounds', value)} />
        </div>
        <div className="advanced-panel" hidden={activeTab !== 'security'}>
        <InboundTLSEditor key={`tls-${formsEditKey}`} inboundsText={texts.inbounds} disabled={editorDisabled}
          onSubmit={(value) => editGroup('inbounds', value)} />
        <InboundRealityEditor key={`reality-${formsEditKey}`} client={client} inboundsText={texts.inbounds} disabled={editorDisabled}
          onSubmit={(value) => editGroup('inbounds', value)} />
        </div>
        <div className="advanced-panel" hidden={activeTab !== 'stream'}>
        <InboundSockoptEditor key={`sockopt-${formsEditKey}`} inboundsText={texts.inbounds} disabled={editorDisabled}
          onSubmit={(value) => editGroup('inbounds', value)} />
        <InboundFinalMaskEditor key={`finalmask-${formsEditKey}`} inboundsText={texts.inbounds} disabled={editorDisabled}
          onSubmit={(value) => editGroup('inbounds', value)} />
        </div>
        <details hidden={activeTab !== 'advanced'}><summary>WARP 出站</summary>
        <WarpWizard key={`warp-${formsEditKey}`} client={client} outboundsText={texts.outbounds}
          disabled={!!pending || relayBusy || coreBusy || presetBusy} onPending={warpPending} onSubmit={(text) => editGroup('outbounds', text)} />
        </details>
        <details hidden={activeTab !== 'advanced'} className="editor-group"><summary>出站配置</summary>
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
        </details>
        </>}
        <details hidden={activeTab !== 'advanced'} className="editor-group"><summary>高级 JSON 编辑</summary>
        <div className="draft-groups">
          {draftGroups.map((group) => <label className="draft-group" key={group}>
            <span>{draftGroupLabels[group]}（{group}）{changed.includes(group) ? ' · 未保存' : ''}</span>
            <textarea name={group} aria-label={`${draftGroupLabels[group]}（${group}）`} spellCheck={false} disabled={editorDisabled} value={texts[group]}
              onChange={(event) => editGroup(group, event.target.value)} />
            {edits.errors[group] ? <span role="alert" className="draft-edit-error">JSON 编辑错误： {edits.errors[group]}</span> : null}
          </label>)}
        </div>
        <p className="muted">原始补丁中，present=false/value=null 会移除补丁，present=true/value=null 表示显式 JSON null。请保留原字段名和完整类型分组。受管理的客户端与绑定为只读。</p>
        </details>
        <details hidden={activeTab !== 'protocol'}><summary>节点客户端（只读，按来源顺序）</summary><pre className="draft-json">{jsonText(view.node_clients)}</pre></details>
      </> : null}
      {validation ? <section aria-label="已保存草稿校验">
        <h3>已保存草稿校验</h3>
        <Pill tone={validation.valid ? 'good' : 'bad'}>{!validation.valid && validation.findings?.some((finding) => finding.code === 'singbox.config_rejected')
          ? 'sing-box 官方校验拒绝'
          : (validation.valid ? '草稿校验通过' : '草稿校验失败')}</Pill>
        <p className="muted">本次校验读取后端已保存状态。编译与节点应用需另行确认。</p>
        <pre className="draft-json">{jsonText(validation)}</pre>
      </section> : null}
      {preview ? <section aria-label="已编译草稿预览">
        <h3>最终 JSON 预览</h3>
        {preview.core_type === 'sing-box' ? <p>本次编译目标 <strong>sing-box {preview.target_version}</strong></p> : null}
        <p className="muted">本次编译读取后端保存值，未提供来源草稿版本。本地修改未参与，也未创建修订或应用到节点。</p>
        <pre className="draft-json" aria-label="最终编译 JSON">{jsonText(preview.json)}</pre>
        <details><summary>完整编译结果、映射、警告、校验与跟踪</summary><pre className="draft-json">{jsonText(preview)}</pre></details>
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
  const nodes = useSystemNodes();
  const selected = nodes.data?.find(node => node.id === nodeId);
  const client = useApiClient();
  const [savedCore, setSavedCore] = useState<{ nodeId: string | undefined; type: string } | null>(null);
  const onCoreRead = useCallback((type: string) => setSavedCore({ nodeId, type }), [nodeId]);
  const singBox = savedCore?.nodeId === nodeId && savedCore?.type === 'sing-box';
  // The REST implementations of these two rich APIs have no provider.
  const readNodeSnapshot = client.getNode !== restApiClient.getNode;
  const readXraySnapshot = !singBox && client.getXrayConfig !== restApiClient.getXrayConfig;
  const node = useNode(readNodeSnapshot ? nodeId : undefined);
  const xray = useXrayConfig(readXraySnapshot ? nodeId : undefined);
  const tasks = useTasks();
  const runningTaskId = findRunningTaskForNode(tasks.data, nodeId ?? '')?.id;
  const watched = useWatchTask(runningTaskId);

  return (
    <div className="page">
      <PageHeader
        title={selected ? `${selected.alias} · 内核配置` : '节点内核配置'}
        subtitle={selected ? selected.host : '选择节点'}
        actions={
          <Link className="link-button" to="/nodes">
            ← 返回节点
          </Link>
        }
      />

      <DraftWorkspace nodes={nodes} nodeId={nodeId} onCoreRead={onCoreRead} />

      {!nodeId ? (
        <EmptyState>尚未选择节点。</EmptyState>
      ) : null}

      {readNodeSnapshot && node.loading ? <Spinner label="正在读取节点…" /> : null}
      {readNodeSnapshot && node.error ? <ErrorBlock error={node.error} title="节点读取失败" /> : null}
      {readNodeSnapshot && node.data ? (
        <section className="panel">
          <div className="panel__head">
            <h2>{node.data.name}</h2>
            <Pill tone={node.data.online ? 'good' : 'bad'}>
              {node.data.online ? 'online' : 'offline'}
            </Pill>
          </div>
          <dl className="kv">
            <dt>区域</dt>
            <dd>{node.data.region}</dd>
            <dt>地址</dt>
            <dd className="mono">{node.data.address}</dd>
            {!singBox ? <><dt>Xray 配置</dt><dd>{node.data.xrayVersion ?? '—'}</dd></> : null}
            <dt>最近在线时间</dt>
            <dd>{node.data.lastSeenAt ?? '—'}</dd>
            {node.data.notes ? (
              <>
                <dt>备注</dt>
                <dd>{node.data.notes}</dd>
              </>
            ) : null}
          </dl>
        </section>
      ) : null}

      {readXraySnapshot && xray.loading ? <Spinner label="正在读取 Xray 配置…" /> : null}
      {readXraySnapshot && xray.error ? <ErrorBlock error={xray.error} title="Xray 配置读取失败" /> : null}
      {readXraySnapshot && xray.data ? (
        <section className="panel">
          <div className="panel__head">
            <h2>配置快照</h2>
            <Pill tone={xray.data.valid ? 'good' : 'bad'}>
              {xray.data.valid ? 'valid' : 'invalid'}
            </Pill>
          </div>
          <p className="muted">
            已应用 {xray.data.appliedAt} · {xray.data.ruleCount} 条路由规则 · Xray{' '}
            {xray.data.xrayVersion}
          </p>
          <h3>入站（{xray.data.inbounds.length})</h3>
          <table className="config-table">
            <thead>
              <tr>
                <th>标签</th>
                <th>协议</th>
                <th>端口</th>
                <th>启用</th>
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
                      {ib.enabled ? '启用' : '停用'}
                    </Pill>
                  </td>
                </tr>
              ))}
            </tbody>
          </table>
          <h3>出站（{xray.data.outbounds.length})</h3>
          <table className="config-table">
            <thead>
              <tr>
                <th>标签</th>
                <th>协议</th>
                <th>启用</th>
              </tr>
            </thead>
            <tbody>
              {xray.data.outbounds.map((ob) => (
                <tr key={ob.id}>
                  <td className="mono">{ob.tag}</td>
                  <td>{ob.protocol}</td>
                  <td>
                    <Pill tone={ob.enabled ? 'good' : 'neutral'}>
                      {ob.enabled ? '启用' : '停用'}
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
            <h2>当前任务 {runningTaskId}</h2>
            {watched.task ? <Pill tone="warn">{watched.task.state}</Pill> : null}
          </div>
          {watched.loading && !watched.task ? <Spinner label="正在跟踪任务…" /> : null}
          {watched.error ? <ErrorBlock error={watched.error} title="任务失败" /> : null}
          {watched.task ? <TaskPhases task={watched.task} /> : null}
          {watched.task ? <Logs logs={watched.task.logs} limit={20} /> : null}
        </section>
      ) : null}
    </div>
  );
}
