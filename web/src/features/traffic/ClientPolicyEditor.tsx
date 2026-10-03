import { useEffect, useRef, useState, type FormEvent } from 'react';
import { LosslessNumber } from 'lossless-json';
import { useApiClient, type ApiError, type ClientTrafficSave } from '../../api';
import { ErrorBlock } from '../../components';
import { PolicyResults } from './PolicyResults';

export function ClientPolicyEditor({ clientId }: { clientId: string }) {
  const api = useApiClient();
  const [quota, setQuota] = useState('');
  const [enabled, setEnabled] = useState('');
  const [expiry, setExpiry] = useState('');
  const [ready, setReady] = useState(false);
  const [pending, setPending] = useState(false);
  const [error, setError] = useState<ApiError | null>(null);
  const [receipt, setReceipt] = useState<ClientTrafficSave | null>(null);
  const [message, setMessage] = useState('');
  const request = useRef(0);
  function begin() { setReceipt(null); setError(null); setMessage(''); setPending(true); return ++request.current; }
  async function reload() {
    const token = begin(); setReady(false);
    const result = await api.getClientTrafficPolicy(clientId);
    if (token !== request.current) return;
    if (result.ok) { setQuota(String(result.value.quota_bytes)); setEnabled(String(result.value.enabled)); setExpiry(result.value.expires_at ?? ''); setReady(true); setMessage('中心策略已读取；远端执行状态未查询。'); }
    else if (result.error.code === 'NOT_FOUND') { setQuota(''); setEnabled(''); setExpiry(''); setReady(true); setMessage('此已有 Client 尚未配置策略，请显式初建。'); }
    else setError(result.error);
    setPending(false);
  }
  useEffect(() => { void reload(); return () => { request.current++; }; }, [api, clientId]);
  function edit() { request.current++; setReceipt(null); setMessage(''); setError(null); setPending(false); }
  const valid = /^\d+$/.test(quota) && BigInt(quota) <= 9223372036854775807n;
  async function save(event: FormEvent) {
    event.preventDefault(); if (!valid || enabled === '') return;
    const token = begin();
    const result = await api.patchClientTrafficPolicy(clientId, { quota_bytes: new LosslessNumber(BigInt(quota).toString()), enabled: enabled === 'true', expires_at: expiry === '' ? null : expiry });
    if (token !== request.current) return;
    if (result.ok) { setReceipt(result.value); setQuota(String(result.value.policy.quota_bytes)); setEnabled(String(result.value.policy.enabled)); setExpiry(result.value.policy.expires_at ?? ''); }
    else { setError(result.error); setMessage('本次保存或执行未确认；重新读取仅核中心事实，不自动重发。'); }
    setPending(false);
  }
  return <section className="panel" aria-label="Client B 策略">
    <h2>Client B 流量策略 · {clientId}</h2>
    <button type="button" onClick={reload} disabled={pending}>重新读取中心 B</button>
    {message ? <p role="status">{message}</p> : null}
    {error ? <ErrorBlock error={error} title="策略操作失败" /> : null}
    {ready ? <form aria-label="保存 Client B" onSubmit={save}>
      <label>跨节点用户额度（bytes）<input aria-label="B quota bytes" inputMode="numeric" value={quota} disabled={pending} onChange={(e) => { edit(); setQuota(e.target.value); }} /></label>
      <label>B enabled<select aria-label="B enabled" value={enabled} disabled={pending} required onChange={(e) => { edit(); setEnabled(e.target.value); }}>
        <option value="">明确选择启用或停用</option><option value="true">启用</option><option value="false">停用</option>
      </select></label>
      <label>到期时间（RFC3339，留空无到期）<input aria-label="B expires at" value={expiry} disabled={pending} placeholder="2026-12-31T00:00:00.123456789Z" onChange={(e) => { edit(); setExpiry(e.target.value); }} /></label>
      <p>B enabled 与 Node Binding enabled 独立；额度 0 不可用。</p>
      <button type="submit" disabled={pending || !valid || enabled === ''}>保存并同步策略</button>
    </form> : null}
    {receipt ? <PolicyResults value={receipt} /> : null}
  </section>;
}
