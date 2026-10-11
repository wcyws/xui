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
    if (result.ok) { setQuota(String(result.value.quota_bytes)); setMode(result.value.node_usage_mode); setReady(true); setMessage('中心策略已读取；远端执行状态未查询。'); }
    else if (result.error.code === 'NOT_FOUND') { setQuota(''); setMode('sum_in_out'); setReady(true); setMessage('此已有 Node 尚未配置策略，请显式初建。'); }
    else setError(result.error);
    setPending(false);
  }
  useEffect(() => { void reload(); return () => { request.current++; }; }, [api, nodeId]);
  useEffect(() => { if (blocked) { request.current++; setPending(false); } }, [blocked]);
  function edit() { request.current++; setReceipt(null); setMessage(''); setError(null); setPending(false); }
  const valid = /^\d+$/.test(quota) && BigInt(quota) <= 9223372036854775807n;
  async function save(event: FormEvent) {
    event.preventDefault(); if (blocked || inFlight.current.some(r => r.api === api && r.nodeId === nodeId) || !valid) return;
    const token = begin();
    inFlight.current.push({ api, nodeId, token }); onPendingChange?.(nodeId, true);
    const result = await api.patchNodeQuota(nodeId, { quota_bytes: new LosslessNumber(BigInt(quota).toString()), node_usage_mode: mode });
    inFlight.current = inFlight.current.filter(r => r.token !== token); onPendingChange?.(nodeId, false);
    if (token !== request.current) return;
    if (result.ok) { setReceipt(result.value); setQuota(String(result.value.policy.quota_bytes)); setMode(result.value.policy.node_usage_mode); }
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
      <p>额度 0 表示耗尽。修改模式仅影响后续增量，保留历史及当前周期计数。</p>
      <button type="submit" disabled={blocked || pending || busy || !valid}>保存并同步策略</button>
    </form> : null}
    {receipt ? <PolicyResults value={receipt} /> : null}
  </section>;
}
