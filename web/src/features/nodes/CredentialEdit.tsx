// SPDX-License-Identifier: GPL-3.0-only
// Separate resource form adapted from 1Panel SSH certification/operate
// at 283ce138. Copyright 1Panel contributors, see ../../LICENSE.1panel.
import { useEffect, useRef, useState } from 'react';
import { useApiClient } from '../../api';
import type { ApiError, CredentialUpdatePatch, CredentialView } from '../../api';
import { ErrorBlock } from '../../components';
import { NodeFormModal } from './NodeFormModal';

export const credentialTypeLabel = { password: '密码', private_key: '私钥' } as const;

export function credentialDisambiguator(credential: CredentialView, items: CredentialView[]) {
  const peers = items.filter(item => item.name === credential.name);
  if (peers.length < 2) return '';
  const suffix = credential.id.slice(-8);
  return peers.filter(item => item.id.endsWith(suffix)).length > 1 ? credential.id : suffix;
}

export function credentialLabel(credential: CredentialView, items: CredentialView[]) {
  return [credential.name, credentialTypeLabel[credential.type], credentialDisambiguator(credential, items)].filter(Boolean).join(' · ');
}

export function CredentialEdit({ credential, identity, onSaved, onCancel, onAuthChanged, onPendingChange }: {
  identity?: string;
  credential: CredentialView; onSaved: (value: CredentialView) => void;
  onCancel: () => void; onAuthChanged: (id: string) => void; onPendingChange: (id: string, pending: boolean) => void;
}) {
  const client = useApiClient();
  const request = useRef(0);
  const inFlight = useRef(false);
  const [name, setName] = useState(credential.name);
  const [type, setType] = useState(credential.type);
  const [username, setUsername] = useState('');
  const [secret, setSecret] = useState('');
  const [pending, setPending] = useState(false);
  const [error, setError] = useState<ApiError | null>(null);
  useEffect(() => {
    setName(credential.name); setType(credential.type); setUsername(''); setSecret(''); setPending(false); setError(null);
    return () => { request.current++; };
  }, [client, credential]);
  const patch: CredentialUpdatePatch = {};
  if (name !== credential.name) patch.name = name;
  if (type !== credential.type) patch.type = type;
  if (username !== '') patch.username = username;
  if (secret !== '') patch.secret = secret;
  const authChanged = patch.type !== undefined || patch.username !== undefined || patch.secret !== undefined;
  const changed = Object.keys(patch).length > 0;
  const unknown = error && error.cause !== 'backend_error';
  async function save() {
    if (!changed || inFlight.current) return;
    inFlight.current = true;
    const token = ++request.current;
    setPending(true); setError(null); onPendingChange(credential.id, true);
    const result = await client.updateCredential(credential.id, patch);
    inFlight.current = false;
    if (authChanged && (result.ok || result.error.cause !== 'backend_error')) onAuthChanged(credential.id);
    onPendingChange(credential.id, false);
    if (token !== request.current) return;
    setPending(false);
    if (!result.ok) {
      setError(result.error);
      return;
    }
    if (result.value.id !== credential.id) {
      setError({ phase: 'fetch', cause: 'invalid_response', message: '凭据保存目标不匹配' });
      return;
    }
    setUsername(''); setSecret('');
    onSaved(result.value);
  }
  function cancel() {
    request.current++; setUsername(''); setSecret(''); onCancel();
  }
  return <NodeFormModal open headingId="credential-edit-title" title={`编辑凭据 · ${identity ?? credential.name}`}
    submitting={pending} cancelLabel="取消凭据编辑" onCancel={cancel}
    save={<button type="button" className="button-primary" disabled={pending || !changed} onClick={save}>保存凭据修改</button>}>
    <section className="node-onboarding" aria-label="编辑已有凭据">
      <p className="muted">用户名和认证内容留空时保留原值。更换认证后可从节点连接页复核 SSH。</p>
      {error ? <div><ErrorBlock error={error} title={unknown ? '保存结果未知' : '凭据保存失败'} /><p>错误码：{error.code ?? '—'} · 请求 ID：{error.requestId ?? '—'}</p></div> : null}
      {unknown ? <p>可能已保存。本次输入保留，请先重读凭据清单。</p> : null}
      <fieldset className="credential-fields" disabled={pending}>
        <label>名称 <input aria-label="编辑凭据名称" value={name} onChange={e => setName(e.target.value)} /></label>
        <label>类型 <select aria-label="编辑凭据类型" value={type} onChange={e => setType(e.target.value as CredentialView['type'])}><option value="password">密码</option><option value="private_key">私钥</option></select></label>
        <label>新用户名 <input aria-label="替换 SSH 用户名" placeholder="例如 root" autoComplete="off" value={username} onChange={e => setUsername(e.target.value)} /></label>
        <label>{type === 'password' ? '新密码' : '新私钥'} <textarea aria-label="替换 SSH secret" className={type === 'password' ? 'credential-password' : undefined} autoComplete="off" spellCheck={false}
          placeholder={type === 'password' ? '输入新 SSH 密码' : '-----BEGIN OPENSSH PRIVATE KEY-----'} value={secret} onChange={e => setSecret(e.target.value)} /></label>
      </fieldset>
      {pending ? <div><p role="status">正在保存凭据。返回清单后，本次保存仍待结果。</p><button type="button" onClick={cancel}>返回凭据清单</button></div> : null}
    </section>
  </NodeFormModal>;
}
