import { useEffect, useRef, useState } from 'react';
import { Link } from 'react-router-dom';
import { useApiClient } from '../../api';
import type { ApiError } from '../../api/errors';
import type { CloneNodeInput, CloneNodeResult, CredentialView, NodeQuotaPolicy, NodeSummary } from '../../api/types';
import { ErrorBlock } from '../../components';

export function NodeClone({ nodes, onCreated, refreshKey = 0, nodesReady = true, deletingNodes = [], onNodePendingChange, credentialRefreshKey = 0, deletingCredentials = [], savingCredentials = [], onSavePendingChange }: { refreshKey?: number; nodesReady?: boolean; deletingNodes?: string[]; onNodePendingChange?: (id: string, pending: boolean) => void; credentialRefreshKey?: number; deletingCredentials?: string[]; savingCredentials?: string[]; onSavePendingChange?: (id: string, pending: boolean) => void; nodes: NodeSummary[]; onCreated: () => void }) {
  const api = useApiClient();
  const request = useRef(0);
  const saving = useRef(false);
  const reading = useRef(false);
  const [loadingCredentials, setLoadingCredentials] = useState(true);
  const [source, setSource] = useState('');
  const [input, setInput] = useState<CloneNodeInput>({ alias: '', host: '', port: 22, credential: '', api_address: '' });
  const currentCredential = useRef(input.credential); currentCredential.current = input.credential;
  const [credentials, setCredentials] = useState<CredentialView[]>([]);
  const [credentialError, setCredentialError] = useState<ApiError | null>(null);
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
  function edit<K extends keyof CloneNodeInput>(key: K, value: CloneNodeInput[K]) {
    invalidate(); setInput(old => ({ ...old, [key]: value }));
  }
  async function confirm() {
    if (nodeBlocked || !nodes.some(n => n.id === source) || reading.current || saving.current || loadingCredentials || credentialError || (deletingCredentials.includes(input.credential) || savingCredentials.includes(input.credential)) || !credentials.some(c => c.id === input.credential)) return;
    invalidate(); const token = request.current; setPending(true);
    reading.current = true; onNodePendingChange?.(source, true);
    const value = await api.getNodeQuota(source);
    reading.current = false; onNodePendingChange?.(source, false);
    if (token !== request.current) return;
    setPending(false);
    if (value.ok) setConfirmation({ policy: value.value });
    else if (value.error.code === 'NOT_FOUND') setConfirmation({ policy: null });
    else setError(value.error);
  }
  async function create() {
    if (nodeBlocked || !nodes.some(n => n.id === source) || !confirmation || reading.current || saving.current || loadingCredentials || credentialError || (deletingCredentials.includes(input.credential) || savingCredentials.includes(input.credential)) || !credentials.some(c => c.id === input.credential)) return;
    const token = ++request.current; setPending(true); setError(null); setResult(null);
    const savedCredentialID = input.credential;
    saving.current = true; onSavePendingChange?.(savedCredentialID, true);
    onNodePendingChange?.(source, true);
    const value = await api.cloneNode(source, input);
    saving.current = false; onSavePendingChange?.(savedCredentialID, false);
    onNodePendingChange?.(source, false);
    if (token !== request.current) return;
    setPending(false); setConfirmation(null);
    if (value.ok) { setResult(value.value); onCreated(); }
    else setError(value.error);
  }
  const selected = nodes.find(node => node.id === source);
  const policyText = (policy: NodeQuotaPolicy | null) => policy ? `${String(policy.quota_bytes)} bytes · ${policy.node_usage_mode}` : '未配置';
  return <section aria-label="克隆新 Node">
    <h2>克隆新节点</h2>
    <p>选择已保存配置的源节点，填写新节点连接信息。仅中心保存；文件、证书和上游地址的适用性请在 Xray 工作区核查。</p>
    {credentialError ? <ErrorBlock error={credentialError} title="凭据读取失败" /> : null}
    {error ? <div role="alert"><ErrorBlock error={error} title="克隆失败" /><p>{error.code} {error.requestId}</p></div> : null}
    <label>源节点 <select aria-label="Clone source Node" disabled={!nodesReady} value={source} onChange={e => { invalidate(); setSource(e.target.value); }}>
      <option value="">请选择已保存的源 Node</option>
      {nodes.map(node => <option key={node.id} value={node.id} disabled={deletingNodes.includes(node.id)}>{node.alias} · {node.host}:{node.sshPort} · {node.id}</option>)}
    </select></label>
    <label>新名称 <input aria-label="Clone new alias" value={input.alias} onChange={e => edit('alias', e.target.value)} /></label>
    <label>新 SSH 地址 <input aria-label="Clone new host" value={input.host} onChange={e => edit('host', e.target.value)} /></label>
    <label>新 SSH 端口 <input aria-label="Clone SSH port" type="number" min="1" max="65535" value={input.port} onChange={e => edit('port', Number(e.target.value))} /></label>
    <label>已有凭据 <select aria-label="Clone credential" disabled={loadingCredentials || !!credentialError} value={input.credential} onChange={e => edit('credential', e.target.value)}>
      <option value="">请选择已有凭据</option>
      {credentials.map(credential => <option key={credential.id} value={credential.id} disabled={deletingCredentials.includes(credential.id)}>{credential.name} · {credential.type} · {credential.id}</option>)}
    </select></label>
    <label>新 Core API 地址 <input aria-label="Clone Core APIAddress" value={input.api_address} onChange={e => edit('api_address', e.target.value)} /></label>
    <button disabled={nodeBlocked || pending || reading.current || saving.current || loadingCredentials || !!credentialError || (deletingCredentials.includes(input.credential) || savingCredentials.includes(input.credential)) || !credentials.some(c => c.id === input.credential) || !selected || !input.alias || !input.host || !input.credential || !input.api_address || !Number.isInteger(input.port) || input.port < 1 || input.port > 65535} onClick={confirm}>克隆新节点</button>
    <button onClick={invalidate}>取消克隆</button>
    {pending ? <p role="status">正在请求…</p> : null}
    {confirmation && selected ? <div aria-label="确认克隆">
      <p>源：{selected.alias} · {source}；新节点：{input.alias} · {input.host}:{input.port} · 凭据 {input.credential} · Core API {input.api_address}</p>
      <p>源 A：{policyText(confirmation.policy)}</p>
      <p>复制源已保存的 A quota/mode，0 表示耗尽、缺失仍缺失；仅中心保存，不表示限制已同步。以克隆成功结果中的实际源保存版本和 A 为准。</p>
      <button disabled={nodeBlocked || pending || reading.current || saving.current || loadingCredentials || !!credentialError || (deletingCredentials.includes(input.credential) || savingCredentials.includes(input.credential)) || !credentials.some(c => c.id === input.credential)} onClick={create}>确认克隆新节点</button>
    </div> : null}
    {result ? <div>
      <p role="status">新 Node 已保存：{result.node.ID}；Draft 版本 {String(result.draft.draft_version)}；源 {result.source.node_id} 保存版本 {String(result.source.draft_version)} · {result.source.saved_at}；A：{policyText(result.node_policy)}。尚未应用。</p>
      <Link to={`/nodes/${encodeURIComponent(result.node.ID)}/xray`}>打开新 Node Xray 工作区</Link>{' '}
      <Link to="/clients">打开 Clients，明确关联已有身份</Link>
    </div> : null}
  </section>;
}
