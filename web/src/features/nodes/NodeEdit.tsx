import { useEffect, useRef, useState } from 'react';
import { useApiClient } from '../../api';
import type { ApiError, CreatedNode, CredentialView, NodeSummary, NodeUpdatePatch } from '../../api';
import { credentialLabel } from './CredentialEdit';
import { ErrorBlock } from '../../components';

export function NodeEdit({ node, onSaved, onCancel, refreshKey = 0, blocked = false, onNodePendingChange, credentialRefreshKey = 0, deletingCredentials = [], savingCredentials = [], onSavePendingChange }: {
  refreshKey?: number; blocked?: boolean; onNodePendingChange?: (id: string, pending: boolean) => void;
  credentialRefreshKey?: number; deletingCredentials?: string[]; savingCredentials?: string[]; onSavePendingChange?: (id: string, pending: boolean) => void;
  node: NodeSummary; onSaved: (node: CreatedNode) => void; onCancel: () => void;
}) {
  const client = useApiClient();
  const request = useRef(0);
  const credentialRequest = useRef(0);
  const saving = useRef(false);
  const [alias, setAlias] = useState(node.alias);
  const [host, setHost] = useState(node.host);
  const [port, setPort] = useState(String(node.sshPort));
  const [credential, setCredential] = useState(node.credentialId);
  const [credentials, setCredentials] = useState<CredentialView[]>([]);
  const [loading, setLoading] = useState(true);
  const [credentialError, setCredentialError] = useState<ApiError | null>(null);
  const [pending, setPending] = useState(false);
  const [error, setError] = useState<ApiError | null>(null);
  useEffect(() => {
    ++request.current;
    setAlias(node.alias); setHost(node.host); setPort(String(node.sshPort)); setCredential(node.credentialId);
    setPending(false); setError(null); setCredentials([]); setCredentialError(null); setLoading(true);
    return () => { request.current++; };
  }, [client, node.id, node.alias, node.host, node.sshPort, node.credentialId]);
  useEffect(() => { request.current++; setPending(false); return () => { request.current++; }; }, [client, node, refreshKey]);
  useEffect(() => {
    request.current++;
    const token = ++credentialRequest.current;
    setPending(false);
    setCredentials([]); setCredentialError(null); setLoading(true);
    client.listCredentials().then(result => {
      if (token !== credentialRequest.current) return;
      setLoading(false);
      if (result.ok) {
        setCredentials(result.value);
        setCredential(old => result.value.some(c => c.id === old) ? old : '');
      } else setCredentialError(result.error);
    });
    return () => { credentialRequest.current++; };
  }, [client, node.id, credentialRefreshKey]);
  const patch: NodeUpdatePatch = {};
  if (alias !== node.alias) patch.alias = alias;
  if (host !== node.host) patch.host = host;
  if (Number(port) !== node.sshPort) patch.ssh_port = Number(port);
  if (credential !== node.credentialId) patch.credential_id = credential;
  const changed = Object.keys(patch).length > 0;
  const valid = !!alias && !!host && !!credential && !!port && Number.isInteger(Number(port)) && Number(port) >= 1 && Number(port) <= 65535;
  async function save() {
    if (blocked || !changed || !valid || pending || saving.current || loading || credentialError || (deletingCredentials.includes(credential) || savingCredentials.includes(credential)) || !credentials.some(c => c.id === credential)) return;
    const token = ++request.current;
    saving.current = true;
    const savedCredentialID = credential;
    onSavePendingChange?.(savedCredentialID, true);
    onNodePendingChange?.(node.id, true);
    setPending(true); setError(null);
    const result = await client.updateNode(node.id, patch);
    saving.current = false; onSavePendingChange?.(savedCredentialID, false);
    onNodePendingChange?.(node.id, false);
    if (token !== request.current) return;
    setPending(false);
    if (!result.ok) { setError(result.error); return; }
    if (result.value.ID !== node.id) { setError({ phase: 'fetch', cause: 'invalid_response', message: '节点保存目标不匹配' }); return; }
    onSaved(result.value);
  }
  return <section aria-label="编辑已有节点">
    <h3>编辑目标：{node.alias}</h3>
    <p>已保存地址 {node.host}:{node.sshPort}</p>
    {credentialError ? <ErrorBlock error={credentialError} title="凭据读取失败" /> : null}
    {error ? <><ErrorBlock error={error} title="节点保存失败" /><p>错误码： {error.code ?? '—'}</p><p>请求 ID： {error.requestId ?? '—'}</p></> : null}
    <fieldset disabled={pending}>
      <label>名称 <input aria-label="编辑节点名称" value={alias} onChange={e => setAlias(e.target.value)} /></label>
      <label>SSH 地址 <input aria-label="编辑 SSH 地址" value={host} onChange={e => setHost(e.target.value)} /></label>
      <label>SSH 端口 <input aria-label="编辑 SSH 端口" type="number" min="1" max="65535" step="1" value={port} onChange={e => setPort(e.target.value)} /></label>
      <label>已有凭据 <select aria-label="编辑 SSH 凭据" disabled={loading || !!credentialError} value={credential} onChange={e => setCredential(e.target.value)}>
        <option value="">请选择已有凭据</option>
        {credentials.map(c => <option key={c.id} value={c.id} disabled={deletingCredentials.includes(c.id)}>{credentialLabel(c, credentials)}</option>)}
      </select></label>
      {!loading && !credentialError && credentials.length === 0 && <p>请返回节点清单，通过「管理 SSH 凭据」新建登录凭据。</p>}
      <button disabled={blocked || pending || saving.current || loading || !!credentialError || !valid || !changed || (deletingCredentials.includes(credential) || savingCredentials.includes(credential)) || !credentials.some(c => c.id === credential)} onClick={save}>保存节点修改</button>
    </fieldset>
    {pending ? <p role="status">正在保存节点…</p> : null}
    <button onClick={() => { request.current++; credentialRequest.current++; onCancel(); }}>取消节点编辑</button>
    <p>保存仅修改中心节点元数据。保存后可在下方输入本次密码并选择「复核 SSH 认证」。</p>
  </section>;
}
