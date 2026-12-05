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
  const [resetEnabled, setResetEnabled] = useState(false);
  const [resetKind, setResetKind] = useState<'fixed' | 'daily' | 'weekly' | 'monthly'>('fixed');
  const [firstReset, setFirstReset] = useState('');
  const [interval, setInterval] = useState('');
  const [resetDirty, setResetDirty] = useState(false);
  function loadReset(p: ClientTrafficSave['policy']) { const r=p.reset_policy; setResetEnabled(!!r); setFirstReset(r?.first_reset_at ?? ''); setResetKind(r?.kind ?? 'fixed'); setInterval(r?.kind === 'fixed' ? String(r.interval_seconds) : ''); setResetDirty(false); }
  function loadPolicy(policy: ClientTrafficSave['policy']) {
    setQuota(String(policy.quota_bytes));
    setEnabled(String(policy.enabled));
    setExpiry(policy.expires_at ?? '');
    loadReset(policy);
  }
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
    if (result.ok) { loadPolicy(result.value); setReady(true); setMessage('中心策略已读取；远端执行状态未查询。'); }
    else if (result.error.code === 'NOT_FOUND') { setQuota(''); setEnabled(''); setExpiry(''); setResetEnabled(false); setResetKind('fixed'); setFirstReset(''); setInterval(''); setResetDirty(false); setReady(true); setMessage('此已有客户端尚未配置策略，请显式初建。'); }
    else setError(result.error);
    setPending(false);
  }
  useEffect(() => { void reload(); return () => { request.current++; }; }, [api, clientId]);
  function edit() { request.current++; setReceipt(null); setMessage(''); setError(null); setPending(false); }
  const valid = /^\d+$/.test(quota) && BigInt(quota) <= 9223372036854775807n;
  const resetValid = !resetEnabled || (/(?:Z|\+00:00)$/.test(firstReset) && Number.isFinite(Date.parse(firstReset)) && (resetKind !== 'fixed' || /^\d+$/.test(interval) && BigInt(interval) > 0n && BigInt(interval) <= 9223372036854775807n));
  async function save(event: FormEvent) {
    event.preventDefault(); if (!valid || !resetValid || enabled === '') return;
    const token = begin();
    const result = await api.patchClientTrafficPolicy(clientId, { quota_bytes: new LosslessNumber(BigInt(quota).toString()), enabled: enabled === 'true', expires_at: expiry === '' ? null : expiry, ...(resetDirty ? {reset_policy: resetEnabled ? (resetKind === 'fixed' ? { kind: resetKind, first_reset_at: firstReset, interval_seconds: new LosslessNumber(BigInt(interval).toString()) } : { kind: resetKind, first_reset_at: firstReset }) : null} : {}) });
    if (token !== request.current) return;
    if (result.ok) {
      setReceipt(result.value);
      loadPolicy(result.value.policy);
      const readback = await api.getClientTrafficPolicy(clientId);
      if (token !== request.current) return;
      if (readback.ok) {
        loadPolicy(readback.value);
        setMessage('中心策略已重新读取。下方同步结果对应本次保存。');
      } else {
        setError(readback.error);
        setMessage('中心已保存，自动读取中心策略失败。');
      }
    } else {
      setError(result.error);
      setMessage('本次保存或执行未确认；重新读取仅核中心事实，不自动重发。');
    }
    setPending(false);
  }
  return <section id="client-policy" className="panel" aria-label="客户端额度 B 策略">
    <h2>客户端额度 B 流量策略 · {clientId}</h2>
    <button type="button" onClick={reload} disabled={pending}>重新读取中心 B</button>
    {message ? <p role="status">{message}</p> : null}
    {error ? <ErrorBlock error={error} title="策略操作失败" /> : null}
    {ready ? <form aria-label="保存客户端额度 B" onSubmit={save}>
      <div className="client-fields">
        <label>跨节点用户额度（字节）<input aria-label="客户端额度 B（字节）" inputMode="numeric" placeholder="例如：1073741824" value={quota} disabled={pending} onChange={(e) => { edit(); setQuota(e.target.value); }} /></label>
        <label>启用客户端额度 B<select aria-label="启用客户端额度 B" value={enabled} disabled={pending} required onChange={(e) => { edit(); setEnabled(e.target.value); }}>
          <option value="">明确选择启用或停用</option><option value="true">启用</option><option value="false">停用</option>
        </select></label>
        <label>到期时间（RFC3339，留空无到期）<input aria-label="客户端额度 B 到期时间" value={expiry} disabled={pending} placeholder="2026-12-31T00:00:00.123456789Z" onChange={(e) => { edit(); setExpiry(e.target.value); }} /></label>
      </div>
      <label><input type="checkbox" aria-label="启用 B 自动周期" checked={resetEnabled} disabled={pending} onChange={e => {edit();setResetDirty(true);setResetEnabled(e.target.checked);}} />启用 B 自动周期</label>
      {resetEnabled ? <div className="client-fields">
        <label>周期类型<select aria-label="B 自动周期类型" value={resetKind} disabled={pending}
          onChange={e => { edit(); setResetDirty(true); setResetKind(e.target.value as typeof resetKind); }}>
          <option value="fixed">fixed · 固定秒数</option><option value="daily">daily · 每 UTC 日</option>
          <option value="weekly">weekly · 每七日</option><option value="monthly">monthly · 每月</option>
        </select></label>
        <label>首次重置（UTC）<input aria-label="B 首次重置 UTC" value={firstReset} disabled={pending} placeholder="例如：2030-01-01T00:00:00Z"
          onChange={e => { edit(); setResetDirty(true); setFirstReset(e.target.value); }} /></label>
        {resetKind === 'fixed' ? <label>固定间隔（秒）<input aria-label="B 固定间隔秒" inputMode="numeric" placeholder="例如：86400" value={interval} disabled={pending}
          onChange={e => { edit(); setResetDirty(true); setInterval(e.target.value); }} /></label>
          : <p>按首 UTC 的完整时刻延续；daily 每日，weekly 保首日星期，monthly 保首日月日，短月取月底、长月恢复原日。相位：{firstReset || '请明确输入首 UTC'}。</p>}
      </div> : <p>自动周期关闭；恢复相同最近计划保留已提交进度。</p>}
      <details><summary>额度与周期说明</summary>
        <p>保存不清零；新计划首次 UTC 必须在未来。中心运行时自动检查，清零后仍按其他有效限制判断。</p>
        <p>客户端策略与节点绑定分别控制启用状态。额度为 0 时无法使用流量。</p>
      </details>
      <button type="button" disabled={pending} onClick={reload}>取消修改</button>
      <button type="submit" className="button-primary" disabled={pending || !valid || !resetValid || enabled === ''}>保存并同步策略</button>
    </form> : null}
    {receipt ? <><p>中心 B 自动周期：{receipt.policy.reset_policy ? `${receipt.policy.reset_policy.kind} · 首 UTC ${receipt.policy.reset_policy.first_reset_at}${receipt.policy.reset_policy.kind === 'fixed' ? ' · 间隔 ' + receipt.policy.reset_policy.interval_seconds + ' 秒' : ''}` : '关闭'}</p><PolicyResults value={receipt} /></> : null}
  </section>;
}
