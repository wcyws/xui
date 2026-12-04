// Resource header, top-labelled fields and footer adapted from 1Panel drawer-pro and
// SSH certification/operate at 283ce138. Copyright 1Panel contributors, GPL-3.0 (LICENSE.1panel).
import { useEffect, useRef, useState } from 'react';
import { parse } from 'lossless-json';
import { Link, useSearchParams } from 'react-router-dom';
import { useApiClient } from '../../api';
import type { ApiError } from '../../api/errors';
import type { CloneNodeInput, CloneNodeResult, CredentialView, NodeQuotaPolicy, NodeDraft, NodeSummary } from '../../api/types';
import { NodeFormModal } from './NodeFormModal';
import { nodeWorkspaceUrl } from './nodeWorkspace';
import { ErrorBlock } from '../../components';

export function NodeClone({ nodes, onCreated, refreshKey = 0, nodesReady = true, deletingNodes = [], onNodePendingChange, credentialRefreshKey = 0, deletingCredentials = [], savingCredentials = [], onSavePendingChange }: { refreshKey?: number; nodesReady?: boolean; deletingNodes?: string[]; onNodePendingChange?: (id: string, pending: boolean) => void; credentialRefreshKey?: number; deletingCredentials?: string[]; savingCredentials?: string[]; onSavePendingChange?: (id: string, pending: boolean) => void; nodes: NodeSummary[]; onCreated: () => void }) {
  const api = useApiClient();
  const [params] = useSearchParams();
  const request = useRef(0);
  const saving = useRef(false);
  const reading = useRef(false);
  const [loadingCredentials, setLoadingCredentials] = useState(true);
  const [source, setSource] = useState('');
  const [input, setInput] = useState<CloneNodeInput>({ alias: '', host: '', port: 22, credential: '', api_address: '' });
  const [open, setOpen] = useState(false);
  const [draft, setDraft] = useState<{version: string; coreVersion: string} | null>(null);
  const [readingSource, setReadingSource] = useState(false);
  const [sourceMessage, setSourceMessage] = useState('');
  const [sourceRead, setSourceRead] = useState(0);
  const currentCredential = useRef(input.credential); currentCredential.current = input.credential;
  const [credentials, setCredentials] = useState<CredentialView[]>([]);
  const [credentialError, setCredentialError] = useState<ApiError | null>(null);
  const [inFlight, setInFlight] = useState(false);
  const [pending, setPending] = useState(false);
  const [confirmation, setConfirmation] = useState<{ policy: NodeQuotaPolicy | null } | null>(null);
  const [result, setResult] = useState<CloneNodeResult | null>(null);
  const [error, setError] = useState<ApiError | null>(null);
  function invalidate() {
    request.current++;
    setPending(false); setConfirmation(null); setResult(null); setError(null);
  }
  useEffect(() => {
    invalidate();
    return () => { request.current++; };
  }, [api]);
  useEffect(() => { request.current++; setPending(false); }, [refreshKey]);
  useEffect(() => {
    if (nodesReady && source && !nodes.some(n => n.id === source)) { invalidate(); setSource(''); }
  }, [nodes, nodesReady, source]);
  const nodeBlocked = !nodesReady || deletingNodes.includes(source);
  useEffect(() => {
    request.current++; setPending(false);
    setCredentials([]); setCredentialError(null); setLoadingCredentials(true);
    let current = true;
    api.listCredentials().then(value => {
      if (!current) return;
      setLoadingCredentials(false);
      if (value.ok) {
        setCredentials(value.value);
        if (!value.value.some(c => c.id === currentCredential.current)) {
          setInput(old => ({ ...old, credential: '' }));
          setConfirmation(null); setResult(null); setError(null);
        }
      } else setCredentialError(value.error);
    });
    return () => { current = false; request.current++; };
  }, [api, credentialRefreshKey]);
  const selected = nodes.find(node => node.id === source);
  useEffect(() => {
    setDraft(null);
    setSourceMessage('');
    setReadingSource(Boolean(open && source));
    if (!open || !source) return;
    const controller = new AbortController();
    async function read() {
      const reply = await api.exportNodeDraft(source, controller.signal);
      if (controller.signal.aborted) return;
      if (!reply.ok) {
        setSourceMessage(reply.error.code === 'NOT_FOUND' ? '此源没有已保存的配置。请先在源节点保存 Xray 草稿，或选择其他源。' : '读取源配置失败。请重新读取或选择其他源。');
        return;
      }
      try {
        const saved = parse(await reply.value.blob.text()) as NodeDraft;
        if (controller.signal.aborted) return;
        const core = saved.document.core;
        if (saved.node_id !== source || typeof core.api_address !== 'string' || typeof core.target_version !== 'string') throw Error();
        if (core.core_type !== 'xray') {
          setSourceMessage(core.core_type === 'sing-box' ? 'sing-box 原生配置暂不支持克隆。请选择 Xray 源，或在目标的 sing-box 工作区配置。' : '源草稿尚无可克隆的 Xray 内核设置。请先在源节点保存内核配置。');
          return;
        }
        setInput(old => ({ ...old, api_address: core.api_address }));
        setDraft({ version: String(saved.draft_version), coreVersion: core.target_version });
        setSourceMessage('');
      } catch {
        if (!controller.signal.aborted) setSourceMessage('无法读取已保存的内核设置。请重新读取或选择其他源。');
      }
    }
    void read().finally(() => { if (!controller.signal.aborted) setReadingSource(false); });
    return () => controller.abort();
  }, [api, open, source, sourceRead]);
  // A private key used by only one node may be a machine-specific onboarding key.
  const reusable = credentials.find(c => c.id === selected?.credentialId &&
    (c.type === 'password' || nodes.some(n => n.id !== source && n.credentialId === c.id)) &&
    !deletingCredentials.includes(c.id) && !savingCredentials.includes(c.id));
  const [credentialEdited, setCredentialEdited] = useState(false);
  useEffect(() => {
    if (!credentialEdited && !loadingCredentials) setInput(old => ({ ...old, credential: reusable?.id ?? '' }));
  }, [source, reusable?.id, credentialEdited, loadingCredentials]);
  function selectSource(id: string) {
    invalidate();
    setDraft(null); setSourceMessage(''); setSource(id); setCredentialEdited(false);
    const node = nodes.find(n => n.id === id);
    setInput({ alias: node ? node.alias + ' 副本' : '', host: '', port: node?.sshPort ?? 22, credential: '', api_address: '' });
  }
  function edit<K extends keyof CloneNodeInput>(key: K, value: CloneNodeInput[K]) {
    invalidate(); setInput(old => ({ ...old, [key]: value }));
  }
  const credential = credentials.find(c => c.id === input.credential);
  const blocked = nodeBlocked || inFlight || loadingCredentials ||
    !!credentialError || !credential || deletingCredentials.includes(input.credential) || savingCredentials.includes(input.credential);
  const ready = !!draft && !!selected && !!input.alias && !!input.host && !!input.api_address &&
    Number.isInteger(input.port) && input.port > 0 && input.port <= 65535;
  async function confirm() {
    if (!ready || blocked || reading.current || saving.current) return;
    invalidate(); const token = request.current; setPending(true);
    setInFlight(true); reading.current = true; onNodePendingChange?.(source, true);
    const value = await api.getNodeQuota(source);
    setInFlight(false); reading.current = false; onNodePendingChange?.(source, false);
    if (token !== request.current) return;
    setPending(false);
    if (value.ok) setConfirmation({ policy: value.value });
    else if (value.error.code === 'NOT_FOUND') setConfirmation({ policy: null });
    else setError(value.error);
  }
  async function create() {
    if (!ready || blocked || reading.current || saving.current || !confirmation) return;
    const token = ++request.current; setPending(true); setError(null); setResult(null);
    const savedCredentialID = input.credential;
    setInFlight(true); saving.current = true; onSavePendingChange?.(savedCredentialID, true);
    onNodePendingChange?.(source, true);
    const value = await api.cloneNode(source, input);
    setInFlight(false); saving.current = false; onSavePendingChange?.(savedCredentialID, false);
    onNodePendingChange?.(source, false);
    if (token !== request.current) return;
    setPending(false); setConfirmation(null);
    if (value.ok) { setResult(value.value); onCreated(); }
    else setError(value.error);
  }
  const modeLabels = { sum_in_out: '收发合计', max_in_out: '收发取大', outbound_only: '仅出站' };
  const policyText = (policy: NodeQuotaPolicy | null) => policy ? `${String(policy.quota_bytes)} 字节 · ${modeLabels[policy.node_usage_mode]}` : '未配置';
  function close() {
    setOpen(false); selectSource('');
  }
  const primary = result ? <Link className="link-button" to={nodeWorkspaceUrl(result.node.ID, 'connection', new URLSearchParams())} onClick={close}>验证新节点连接</Link> :
    <button type="button" className="button-primary" disabled={blocked || !ready} onClick={confirmation ? create : confirm}>
      {pending ? '正在请求…' : confirmation ? '确认创建新节点' : '核对新节点'}
    </button>;
  return <section aria-label="克隆新节点">
    <button type="button" onClick={() => {
      const row = params.get('row');
      selectSource(nodes.find(n => n.id === row)?.id ?? '');
      setOpen(true);
    }}>克隆节点</button>
    <NodeFormModal open={open} title={result ? '已创建 · ' + result.node.Alias : '克隆节点' + (selected ? ' · ' + selected.alias : '')}
      headingId="clone-node-heading" submitting={false} onCancel={close} save={primary}>
      {result ? <div>
        <p role="status">{result.node.Alias} · {result.node.Host}:{result.node.SSHPort} 已保存，尚未应用。</p>
        <p>先验证新机器的连接，再在该节点工作区编辑配置并核对下发。</p>
        {!result.node_policy && <p>下发前请<Link onClick={close} to={`/nodes?quota=${encodeURIComponent(result.node.ID)}#node-quota`}>设置新节点额度</Link>。</p>}
        <details><summary>查看克隆记录</summary>
          <p>源版本 {String(result.source.draft_version)} · {result.source.saved_at}；新草稿版本 {String(result.draft.draft_version)}；额度 {policyText(result.node_policy)}。</p>
          <p>新节点 {result.node.ID}</p><Link to="/clients">关联已有用户身份</Link>
        </details>
      </div> : <div className="node-onboarding">
        <label>源节点<select aria-label="克隆来源节点" disabled={!nodesReady || saving.current} value={source} onChange={e => selectSource(e.target.value)}>
          <option value="">{nodesReady && nodes.length === 0 ? '暂无已登记节点' : '选择要复制的节点'}</option>
          {nodes.map(n => <option key={n.id} value={n.id} disabled={deletingNodes.includes(n.id)}>{n.alias} · {n.host}:{n.sshPort}</option>)}
        </select></label>
        {readingSource && <p role="status">正在读取源配置…</p>}
        {sourceMessage && <p role="status">{sourceMessage}</p>}
        {source && !draft && sourceMessage && !readingSource && <button type="button" onClick={() => setSourceRead(n => n + 1)}>重新读取源配置</button>}
        {draft && <>
          <p>Xray {draft.coreVersion || '（未选版本）'} · 源草稿版本 {draft.version}</p>
          <label>新名称<input aria-label="新节点名称" value={input.alias} onChange={e => edit('alias', e.target.value)} /></label>
          <label>新机器 SSH 地址<input aria-label="新节点主机地址" placeholder="例如 192.0.2.20" value={input.host} onChange={e => edit('host', e.target.value)} /></label>
          <label>已有 SSH 凭据<select aria-label="新节点凭据" disabled={loadingCredentials || !!credentialError} value={input.credential} onChange={e => { setCredentialEdited(true); edit('credential', e.target.value); }}>
            <option value="">{loadingCredentials ? '正在读取凭据…' : '选择适用于新机器的凭据'}</option>
            {credentials.map(c => <option key={c.id} value={c.id} disabled={deletingCredentials.includes(c.id) || savingCredentials.includes(c.id)}>{c.name} · {c.type === 'password' ? '密码' : '私钥'}</option>)}
          </select></label>
          {!loadingCredentials && !credentialError && !credentials.length && <p>请返回节点清单，在“管理 SSH 凭据”中添加新机器的登录凭据。</p>}
          {credentialError && <ErrorBlock error={credentialError} title="凭据读取失败，请返回清单重读凭据" />}
          {!loadingCredentials && credentials.length > 0 && !input.credential && <p>请选择能登录新机器的凭据；源机器的专用密钥需单独核对。</p>}
          <details open={!input.api_address || undefined}><summary>连接设置 · SSH {input.port}</summary>
            <label>SSH 端口<input aria-label="新节点 SSH 端口" type="number" min="1" max="65535" value={input.port || ''} onChange={e => edit('port', Number(e.target.value))} /></label>
            <label>内核 API 地址<input aria-label="新节点内核 API 地址" placeholder="例如 127.0.0.1:10085" value={input.api_address} onChange={e => edit('api_address', e.target.value)} /></label>
          </details>
        </>}
        {confirmation && <div aria-label="确认克隆">
          <strong>{input.alias} · {input.host}:{input.port}</strong>
          <p>使用 {credential?.name}，内核 API {input.api_address}。复制当前保存的源配置与额度（{policyText(confirmation.policy)}），仅保存到中心。</p>
        </div>}
        {error && <div role="alert"><ErrorBlock error={error} title="克隆失败" /><p>{error.code} {error.requestId}</p>
          {error.code === 'INVALID_ARGUMENT' && <p>请核对输入与源配置。内部中转等不支持的协议组合可改选其他 Xray 源。</p>}
        </div>}
      </div>}
    </NodeFormModal>
  </section>;
}
