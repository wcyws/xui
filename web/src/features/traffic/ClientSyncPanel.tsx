import { useEffect, useRef, useState } from 'react';
import { useApiClient, type ApiError, type ClientSync } from '../../api';
import { ErrorBlock, Spinner } from '../../components';
import { NodeResult } from './PolicyResults';

export function ClientSyncPanel({ clientId }: { clientId: string }) {
  const api = useApiClient();
  const request = useRef(0);
  const [value, setValue] = useState<ClientSync | null>(null);
  const [error, setError] = useState<ApiError | null>(null);
  const [pending, setPending] = useState(false);
  async function refresh() {
    const token = ++request.current;
    setPending(true); setValue(null); setError(null);
    const result = await api.getClientSync(clientId);
    if (token !== request.current) return;
    if (result.ok) setValue(result.value); else setError(result.error);
    setPending(false);
  }
  useEffect(() => { void refresh(); return () => { request.current++; }; }, [api, clientId]);
  const a = value?.last_attempt;
  const eligibility = (e: {eligible: boolean; reason: string; expires_at: string | null} | null) => e
    ? `${e.eligible ? '允许' : '拒绝'} · 原因 ${e.reason || '无'} · 到期 ${e.expires_at ?? '无到期'}` : '未知';
  return <section className="panel" aria-label="Client B 最近同步尝试">
    <h2>Client B 最近同步尝试 · {clientId}</h2>
    <button type="button" disabled={pending} onClick={refresh}>刷新 B 同步尝试</button>
    {pending ? <Spinner label="读取 B 同步尝试" /> : null}
    {error ? <ErrorBlock error={error} title="同步尝试读取失败" /> : null}
    {value ? <>
      <p>中心当前资格：{eligibility(value.center_b.value)} · {value.center_b.unknown_reason} · 判定读取 {value.center_b.read_at}</p>
      <p>当前候选节点：{value.current_target_node_ids.join('、') || '空集合'}</p>
      {a ? <section aria-label="最近成功登记的历史尝试">
        <h3>最近成功登记的历史尝试</h3>
        <p>尝试 {a.attempt_id} · 登记 {a.attempted_at}</p>
        <p>那次资格：{eligibility(a.eligibility)} · 内容 {a.eligibility?.policy_id ?? '未知'}</p>
        <p>那次完整候选：{a.target_node_ids === null ? '未知' : a.target_node_ids.join('、') || '空集合，未执行'}</p>
        {a.sync === null ? <p>那次结果未记录，保存与执行未知；本次读取不重新执行。</p> : <>
          <p>结果记录时间：{a.sync_recorded_at}</p>
          {a.sync_error ? <p role="alert">那次同步未全部完成：{a.sync_error.code}</p> : null}
          {a.sync.failure_phase ? <p>同步失败阶段：{a.sync.failure_phase}</p> : null}
          {a.sync.nodes.length ? <ul>{a.sync.nodes.map(n => <NodeResult key={n.node_id} result={n} />)}</ul> : <p>没有逐节点执行结果。</p>}
        </>}
      </section> : <p>尚无成功登记的同步尝试。</p>}
      <p>资格比较：{value.eligibility_comparison} · 候选集合比较：{value.targets_comparison}</p>
      <p>本次读取 {value.read_at}。比较仅限资格内容和候选集合；历史 same/complete 不能确认当前在线、配置或全局执行。登记失败的调用不在这份有限历史中。</p>
    </> : null}
  </section>;
}
