import { useEffect, useRef, useState, type FormEvent } from 'react';
import { LosslessNumber } from 'lossless-json';
import { useApiClient, type ApiError, type NodeQuotaSave } from '../../api';
import type { NodeUsageMode } from '../../api/types';
import { ErrorBlock } from '../../components';
import { PolicyResults } from './PolicyResults';

export function NodeQuotaEditor({ nodeId, blocked = false, onPendingChange }: { nodeId: string; blocked?: boolean; onPendingChange?: (id: string, pending: boolean) => void }) {
  const api = useApiClient();
  const [quota, setQuota] = useState('');
  const [mode, setMode] = useState<NodeUsageMode>('sum_in_out');
  const [resetEnabled, setResetEnabled] = useState(false);
  const [firstReset, setFirstReset] = useState('');
  const [interval, setInterval] = useState('');
  const [resetDirty, setResetDirty] = useState(false);
  function loadReset(p: NodeQuotaSave['policy']) { const r = p.reset_policy; setResetEnabled(!!r); setFirstReset(r?.first_reset_at ?? ''); setInterval(r ? String(r.interval_seconds) : ''); setResetDirty(false); }
  const [ready, setReady] = useState(false);
  const [pending, setPending] = useState(false);
  const [error, setError] = useState<ApiError | null>(null);
  const [receipt, setReceipt] = useState<NodeQuotaSave | null>(null);
  const [message, setMessage] = useState('');
  const request = useRef(0);
  const inFlight = useRef<{ api: typeof api; nodeId: string; token: number }[]>([]);
  const busy = inFlight.current.some(r => r.api === api && r.nodeId === nodeId);
  function begin() { setReceipt(null); setError(null); setMessage(''); setPending(true); return ++request.current; }
  async function reload() {
    if (blocked || inFlight.current.some(r => r.api === api && r.nodeId === nodeId)) return;
    const token = begin(); setReady(false);
    inFlight.current.push({ api, nodeId, token }); onPendingChange?.(nodeId, true);
    const result = await api.getNodeQuota(nodeId);
    inFlight.current = inFlight.current.filter(r => r.token !== token); onPendingChange?.(nodeId, false);
    if (token !== request.current) return;
    if (result.ok) { setQuota(String(result.value.quota_bytes)); setMode(result.value.node_usage_mode); loadReset(result.value); setReady(true); setMessage('中心策略已读取；远端执行状态未查询。'); }
    else if (result.error.code === 'NOT_FOUND') { setQuota(''); setMode('sum_in_out'); setResetEnabled(false); setFirstReset(''); setInterval(''); setResetDirty(false); setReady(true); setMessage('此已有 Node 尚未配置策略，请显式初建。'); }
    else setError(result.error);
    setPending(false);
  }
  useEffect(() => { void reload(); return () => { request.current++; }; }, [api, nodeId]);
  useEffect(() => { if (blocked) { request.current++; setPending(false); } }, [blocked]);
  function edit() { request.current++; setReceipt(null); setMessage(''); setError(null); setPending(false); }
  const valid = /^\d+$/.test(quota) && BigInt(quota) <= 9223372036854775807n;
  const resetValid = !resetEnabled || (/^\d+$/.test(interval) && BigInt(interval) > 0n && BigInt(interval) <= 9223372036854775807n && /(?:Z|\+00:00)$/.test(firstReset) && Number.isFinite(Date.parse(firstReset)));
  async function save(event: FormEvent) {
    event.preventDefault(); if (blocked || inFlight.current.some(r => r.api === api && r.nodeId === nodeId) || !valid || !resetValid) return;
    const token = begin();
    inFlight.current.push({ api, nodeId, token }); onPendingChange?.(nodeId, true);
    const result = await api.patchNodeQuota(nodeId, { quota_bytes: new LosslessNumber(BigInt(quota).toString()), node_usage_mode: mode, ...(resetDirty ? { reset_policy: resetEnabled ? { kind: 'fixed' as const, first_reset_at: firstReset, interval_seconds: new LosslessNumber(BigInt(interval).toString()) } : null } : {}) });
    inFlight.current = inFlight.current.filter(r => r.token !== token); onPendingChange?.(nodeId, false);
    if (token !== request.current) return;
    if (result.ok) { setReceipt(result.value); setQuota(String(result.value.policy.quota_bytes)); setMode(result.value.policy.node_usage_mode); loadReset(result.value.policy); }
    else { setError(result.error); setMessage('本次保存或执行未确认；重新读取仅核中心事实，不自动重发。'); }
    setPending(false);
  }
  return <section className="panel" aria-label="Node A 策略">
    <h2>Node A 流量策略 · {nodeId}</h2>
    <button type="button" onClick={reload} disabled={blocked || pending || busy}>重新读取中心 A</button>
    {message ? <p role="status">{message}</p> : null}
    {error ? <ErrorBlock error={error} title="策略操作失败" /> : null}
    {ready ? <form aria-label="保存 Node A" onSubmit={save}>
      <label>节点额度（bytes）<input aria-label="A quota bytes" inputMode="numeric" value={quota} disabled={pending} onChange={(e) => { edit(); setQuota(e.target.value); }} /></label>
      <label>计量模式<select aria-label="Node usage mode" value={mode} disabled={pending} onChange={(e) => { edit(); setMode(e.target.value as NodeUsageMode); }}>
        <option value="sum_in_out">sum_in_out</option><option value="max_in_out">max_in_out</option><option value="outbound_only">outbound_only</option>
      </select></label>
      <label><input type="checkbox" aria-label="启用固定自动周期" checked={resetEnabled} disabled={pending} onChange={e => { edit(); setResetDirty(true); setResetEnabled(e.target.checked); }} />启用固定自动周期</label>
      {resetEnabled ? <><label>首次重置（UTC）<input aria-label="首次重置 UTC" placeholder="YYYY-MM-DDTHH:mm:ssZ" value={firstReset} disabled={pending} onChange={e => { edit(); setResetDirty(true); setFirstReset(e.target.value); }} /></label><label>固定间隔（秒）<input aria-label="固定间隔秒" inputMode="numeric" value={interval} disabled={pending} onChange={e => { edit(); setResetDirty(true); setInterval(e.target.value); }} /></label></> : <p>自动周期关闭；已提交的最近计划进度保留，恢复相同计划继续原边界。</p>}
      <p>保存计划不清零；新计划的首次 UTC 必须在未来。Node 收到后在本地执行，中心离线仍生效。</p>
      <p>额度 0 表示耗尽。修改模式仅影响后续增量，保留历史及当前周期计数。</p>
      <button type="submit" disabled={blocked || pending || busy || !valid || !resetValid}>保存并同步策略</button>
    </form> : null}
    {receipt ? <PolicyResults value={receipt} /> : null}
  </section>;
}
