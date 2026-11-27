import { useEffect, useRef, useState, type FormEvent } from 'react';
import { LosslessNumber } from 'lossless-json';
import { useApiClient, type ApiError, type NodeQuotaSave } from '../../api';
import type { NodeUsageMode } from '../../api/types';
import { ErrorBlock } from '../../components';
import { PolicyResults } from './PolicyResults';

export function NodeQuotaEditor({ nodeId, blocked = false, onPendingChange, onSaved }: {
  nodeId: string;
  blocked?: boolean;
  onPendingChange?: (id: string, pending: boolean) => void;
  onSaved?: (id: string) => void;
}) {
  const api = useApiClient();
  const [quota, setQuota] = useState('');
  const [mode, setMode] = useState<NodeUsageMode | ''>('');
  const [resetEnabled, setResetEnabled] = useState(false);
  const [resetKind, setResetKind] = useState<'fixed' | 'daily' | 'weekly' | 'monthly'>('fixed');
  const [firstReset, setFirstReset] = useState('');
  const [interval, setInterval] = useState('');
  const [resetDirty, setResetDirty] = useState(false);
  function loadReset(p: NodeQuotaSave['policy']) { const r = p.reset_policy; setResetEnabled(!!r); setFirstReset(r?.first_reset_at ?? ''); setResetKind(r?.kind ?? 'fixed'); setInterval(r?.kind === 'fixed' ? String(r.interval_seconds) : ''); setResetDirty(false); }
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
    else if (result.error.code === 'NOT_FOUND') { setQuota(''); setMode(''); setResetEnabled(false); setResetKind('fixed'); setFirstReset(''); setInterval(''); setResetDirty(false); setReady(true); setMessage('此已有节点尚未配置策略，请显式初建。'); }
    else setError(result.error);
    setPending(false);
  }
  useEffect(() => { void reload(); return () => { request.current++; }; }, [api, nodeId]);
  useEffect(() => { if (blocked) { request.current++; setPending(false); } }, [blocked]);
  function edit() { request.current++; setReceipt(null); setMessage(''); setError(null); setPending(false); }
  const valid = /^\d+$/.test(quota) && BigInt(quota) <= 9223372036854775807n;
  const resetValid = !resetEnabled || (/(?:Z|\+00:00)$/.test(firstReset) && Number.isFinite(Date.parse(firstReset)) && (resetKind !== 'fixed' || /^\d+$/.test(interval) && BigInt(interval) > 0n && BigInt(interval) <= 9223372036854775807n));
  async function save(event: FormEvent) {
    event.preventDefault(); if (blocked || inFlight.current.some(r => r.api === api && r.nodeId === nodeId) || !valid || !mode || !resetValid) return;
    const token = begin();
    inFlight.current.push({ api, nodeId, token }); onPendingChange?.(nodeId, true);
    const result = await api.patchNodeQuota(nodeId, { quota_bytes: new LosslessNumber(BigInt(quota).toString()), node_usage_mode: mode, ...(resetDirty ? { reset_policy: resetEnabled ? (resetKind === 'fixed' ? { kind: resetKind, first_reset_at: firstReset, interval_seconds: new LosslessNumber(BigInt(interval).toString()) } : { kind: resetKind, first_reset_at: firstReset }) : null } : {}) });
    inFlight.current = inFlight.current.filter(r => r.token !== token); onPendingChange?.(nodeId, false);
    if (result.ok && result.value.policy.node_id === nodeId) onSaved?.(nodeId);
    if (token !== request.current) return;
    if (result.ok) { setReceipt(result.value); setQuota(String(result.value.policy.quota_bytes)); setMode(result.value.policy.node_usage_mode); loadReset(result.value.policy); }
    else { setError(result.error); setMessage('本次保存或执行未确认；重新读取仅核中心事实，不自动重发。'); }
    setPending(false);
  }
  return <section id="node-quota" tabIndex={-1} className="panel" aria-label="节点额度 A 策略">
    <h2>节点额度 A 流量策略 · {nodeId}</h2>
    <button type="button" onClick={reload} disabled={blocked || pending || busy}>重新读取中心 A</button>
    {message ? <p role="status">{message}</p> : null}
    {error ? <ErrorBlock error={error} title="策略操作失败" /> : null}
    {ready ? <form aria-label="保存节点额度 A" onSubmit={save}>
      <label>节点额度（字节）<input aria-label="节点额度 A（字节）" inputMode="numeric" value={quota} disabled={pending} onChange={(e) => { edit(); setQuota(e.target.value); }} /></label>
      <label>计量模式<select aria-label="节点计量方式" value={mode} disabled={pending} onChange={(e) => { edit(); setMode(e.target.value as NodeUsageMode); }}>
        <option value="" disabled>请选择计量方式</option><option value="sum_in_out">收发流量之和</option><option value="max_in_out">收发流量中的较大值</option><option value="outbound_only">仅计出站流量</option>
      </select></label>
      <label><input type="checkbox" aria-label="启用自动周期" checked={resetEnabled} disabled={pending} onChange={e => { edit(); setResetDirty(true); setResetEnabled(e.target.checked); }} />启用自动周期</label>
      {resetEnabled ? <><label>周期类型<select aria-label="自动周期类型" value={resetKind} disabled={pending} onChange={e => { edit(); setResetDirty(true); setResetKind(e.target.value as typeof resetKind); }}><option value="fixed">fixed · 固定秒数</option><option value="daily">daily · 每 UTC 日</option><option value="weekly">weekly · 每七日</option><option value="monthly">monthly · 每月</option></select></label><label>首次重置（UTC）<input aria-label="首次重置 UTC" placeholder="YYYY-MM-DDTHH:mm:ssZ" value={firstReset} disabled={pending} onChange={e => { edit(); setResetDirty(true); setFirstReset(e.target.value); }} /></label>{resetKind === 'fixed' ? <label>固定间隔（秒）<input aria-label="固定间隔秒" inputMode="numeric" value={interval} disabled={pending} onChange={e => { edit(); setResetDirty(true); setInterval(e.target.value); }} /></label> : <p>按首 UTC 的完整时刻延续；daily 每日，weekly 保首日星期，monthly 保首日月日，短月取月底、长月恢复原日。相位：{firstReset || '请明确输入首 UTC'}。</p>}</> : <p>自动周期关闭；已提交的最近计划进度保留，恢复相同计划继续原边界。</p>}
      <p>保存计划不清零；新计划的首次 UTC 必须在未来。节点收到后在本地执行，中心离线仍生效。</p>
      <p>额度 0 表示耗尽。修改模式仅影响后续增量，保留历史及当前周期计数。</p>
      <button type="submit" disabled={blocked || pending || busy || !valid || !mode || !resetValid}>保存并同步策略</button>
    </form> : null}
    {receipt ? <PolicyResults value={receipt} /> : null}
  </section>;
}
