import { useEffect, useRef, useState } from 'react';
import { useApiClient } from '../../api';
import type { ApiError, CredentialUpdatePatch, CredentialView } from '../../api';
import { ErrorBlock } from '../../components';

export function CredentialEdit({ credential, onSaved, onCancel, onAuthChanged }: {
  credential: CredentialView; onSaved: (value: CredentialView) => void;
  onCancel: () => void; onAuthChanged: (id: string) => void;
}) {
  const client = useApiClient();
  const request = useRef(0);
  const inFlightAuth = useRef<string | null>(null);
  const [name, setName] = useState(credential.name);
  const [type, setType] = useState(credential.type);
  const [username, setUsername] = useState('');
  const [secret, setSecret] = useState('');
  const [pending, setPending] = useState(false);
  const [error, setError] = useState<ApiError | null>(null);
  useEffect(() => {
    setName(credential.name); setType(credential.type); setUsername(''); setSecret(''); setPending(false); setError(null);
    return () => { request.current++; if (inFlightAuth.current) onAuthChanged(inFlightAuth.current); inFlightAuth.current = null; };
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
    if (!changed || pending) return;
    const token = ++request.current;
    setPending(true); setError(null); inFlightAuth.current = authChanged ? credential.id : null;
    const result = await client.updateCredential(credential.id, patch);
    if (token !== request.current) return;
    setPending(false); inFlightAuth.current = null;
    if (!result.ok) {
      setError(result.error);
      if (authChanged && result.error.cause !== 'backend_error') onAuthChanged(credential.id);
      return;
    }
    if (result.value.id !== credential.id) {
      setError({ phase: 'fetch', cause: 'invalid_response', message: '凭据保存目标不匹配' });
      if (authChanged) onAuthChanged(credential.id);
      return;
    }
    setUsername(''); setSecret('');
    if (authChanged) onAuthChanged(credential.id);
    onSaved(result.value);
  }
  return <section aria-label="编辑已有凭据">
    <h3>编辑凭据：{credential.name}</h3>
    <p>{credential.type} · {credential.id}</p>
    <p>用户名和秘密仅用于新替换；留空保持原值。保存后通过原入口显式测试 SSH。</p>
    {error ? <><ErrorBlock error={error} title={unknown ? '保存结果未知' : '凭据保存失败'} /><p>code: {error.code ?? '—'}</p><p>request_id: {error.requestId ?? '—'}</p></> : null}
    {unknown ? <p>可能已保存。本次输入保留，请明确重读或自行决定再次保存。</p> : null}
    <fieldset disabled={pending}>
      <label>名称 <input aria-label="编辑凭据名称" value={name} onChange={e => setName(e.target.value)} /></label>
      <label>类型 <select aria-label="编辑凭据类型" value={type} onChange={e => setType(e.target.value as CredentialView['type'])}><option value="password">password</option><option value="private_key">private_key</option></select></label>
      <label>新用户名 <input aria-label="替换 SSH 用户名" autoComplete="off" value={username} onChange={e => setUsername(e.target.value)} /></label>
      <label>{type === 'password' ? '新密码' : '新私钥'} {type === 'password'
        ? <input aria-label="替换 SSH secret" type="password" autoComplete="new-password" value={secret} onChange={e => setSecret(e.target.value)} />
        : <textarea aria-label="替换 SSH secret" autoComplete="off" value={secret} onChange={e => setSecret(e.target.value)} />}</label>
      <button disabled={pending || !changed} onClick={save}>保存凭据修改</button>
    </fieldset>
    {pending ? <p role="status">正在保存凭据…</p> : null}
    <button onClick={() => { request.current++; if (inFlightAuth.current) onAuthChanged(inFlightAuth.current); inFlightAuth.current = null; setUsername(''); setSecret(''); onCancel(); }}>取消凭据编辑</button>
  </section>;
}
