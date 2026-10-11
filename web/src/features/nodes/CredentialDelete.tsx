import { useEffect, useRef, useState } from 'react';
import { useApiClient } from '../../api';
import type { ApiError, CredentialView } from '../../api';
import { ErrorBlock } from '../../components';

export function CredentialDelete({ credential, onDeleted, onUnchecked, onCancel, onPendingChange }: {
  credential: CredentialView; onDeleted: (id: string, visible: boolean) => void; onUnchecked: () => void;
  onCancel: () => void; onPendingChange: (id: string, pending: boolean) => void;
}) {
  const client = useApiClient();
  const request = useRef(0);
  const inFlight = useRef(false);
  const [pending, setPending] = useState(false);
  const [error, setError] = useState<ApiError | null>(null);
  useEffect(() => {
    setError(null);
    return () => { request.current++; };
  }, [client, credential]);
  const unknown = error && error.cause !== 'backend_error';
  async function remove() {
    if (inFlight.current || unknown) return;
    inFlight.current = true;
    const token = ++request.current;
    setPending(true); setError(null); onPendingChange(credential.id, true);
    const result = await client.deleteCredential(credential.id);
    inFlight.current = false;
    const unchecked = !result.ok && result.error.cause !== 'backend_error' || result.ok && result.value.id !== credential.id;
    // Settlement callbacks retain the source's real lock after local Cancel.
    if (result.ok && !unchecked) onDeleted(credential.id, token === request.current);
    else if (unchecked) onUnchecked();
    onPendingChange(credential.id, false);
    if (token !== request.current) return;
    setPending(false);
    if (!result.ok) setError(result.error);
    else if (unchecked) setError({ phase: 'fetch', cause: 'invalid_response', message: '凭据删除目标不匹配' });
  }
  return <section aria-label="确认删除凭据">
    <h3>确认删除凭据</h3>
    <p>{credential.name} · {credential.type} · {credential.id}</p>
    <p>仅无 Node 引用的凭据可以删除。旧用户名和秘密无法从安全列表恢复。</p>
    {error ? <><ErrorBlock error={error} title={unknown ? '删除结果未知' : '凭据删除失败'} /><p>code: {error.code ?? '—'}</p><p>request_id: {error.requestId ?? '—'}</p></> : null}
    {unknown ? <p>可能已删除，请显式重读凭据列表核清结果。本确认不会重试。</p> : null}
    {pending ? <p role="status">正在删除凭据…</p> : null}
    <button disabled={pending || !!unknown} onClick={remove}>确认删除此凭据</button>
    <button onClick={() => { request.current++; onCancel(); }}>取消凭据删除</button>
    {pending ? <p>取消只关闭本地确认，服务端删除仍待结果。</p> : null}
  </section>;
}
