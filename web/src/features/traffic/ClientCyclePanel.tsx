import { useEffect, useRef, useState } from 'react';
import { useApiClient, type ApiError, type ClientCycle } from '../../api';
import { ErrorBlock, Spinner } from '../../components';

export function ClientCyclePanel({clientId}: {clientId: string}) {
 const api=useApiClient(); const request=useRef(0);
 const [value,setValue]=useState<ClientCycle|null>(null);
 const [error,setError]=useState<ApiError|null>(null);
 const [pending,setPending]=useState(false);
 async function refresh() {
  const token=++request.current;setPending(true);setValue(null);setError(null);
  const result=await api.getClientCycle(clientId);
  if(token!==request.current)return;
  if(result.ok)setValue(result.value);else setError(result.error);
  setPending(false);
 }
 useEffect(()=>{void refresh();return()=>{request.current++;};},[api,clientId]);
 const cycle=value?.last_cycle;
 const current=cycle && value?.plan_id===cycle.plan_id;
 return <section className="panel" aria-label="Client B 自动周期">
  <h2>Client B 自动周期 · {clientId}</h2>
  <button type="button" disabled={pending} onClick={refresh}>刷新 B 自动周期</button>
  {pending ? <Spinner label="读取 B 自动周期"/> : null}
  {error ? <ErrorBlock error={error} title="自动周期读取失败"/> : null}
  {value ? <>
   <p>当前计划：{value.reset_policy ? `${value.reset_policy.kind} · 首 UTC ${value.reset_policy.first_reset_at}${value.reset_policy.kind === 'fixed' ? ' · 间隔 ' + value.reset_policy.interval_seconds + ' 秒' : ''}` : '关闭或未配置'}</p>
   <p>当前计划 ID：{value.plan_id ?? '无'} · 最近可复用计划：{value.recent_plan_id ?? '无'}</p>
   <p>下一边界：{value.next_reset_at ?? '无'} · 最近计划成功边界：{value.last_reset_at ?? '尚未发生'} · 提交记录时间：{value.last_committed_at ?? '尚未发生'}</p>
   {cycle ? <section aria-label="最近自动周期结果">
    <h3>{current ? '当前计划最近成功周期' : '历史计划成功周期'}</h3>
    <p>计划 {cycle.plan_id} · 边界 {cycle.reset_at} · 中心已提交 {cycle.committed_at}</p>
    <p>{cycle.usage_present ? '当时存在用量行，本周期已清零。' : '当时无用量行，空周期已提交，未创建用量。'}</p>
    {cycle.sync===null ? <p>那次同步收据未记录，执行未知；本次读取不重新执行。</p> : <>
     <p>那次同步记录时间：{cycle.sync_recorded_at} · 内容 {cycle.sync.policy_id}</p>
     {cycle.sync_error ? <p role="alert">同步未全部完成：{cycle.sync_error.code}</p> : null}
     {cycle.sync.failure_phase ? <p>同步阶段：{cycle.sync.failure_phase}</p> : null}
     {cycle.sync.nodes.length===0 ? <p>{cycle.sync_error ? '目标节点未确认，执行未知。' : '无绑定节点，未执行。'}</p> : <ul>{cycle.sync.nodes.map(n=><li key={n.node_id}>
      <strong>{n.node_id}</strong>
      {n.received ? <><p>Node {n.received.saved ? '已保存' : '未保存'} · 适用 {n.received.applicability} · 执行 {n.received.execution}</p>
       <details><summary>那次执行与恢复报告</summary><pre>{JSON.stringify({enforcement:n.received.enforcement,recovery:n.received.recovery},null,2)}</pre></details></> : <p>远端保存与执行未知。</p>}
      {n.transport_error ? <p>传输/协议错误：{n.transport_error}</p> : null}
     </li>)}</ul>}
    </>}
   </section> : <p>尚无成功自动周期。</p>}
   {value.last_failure ? <p role="alert">{value.last_failure.plan_id===value.plan_id ? '当前计划失败' : '历史计划失败'} · 计划 {value.last_failure.plan_id} · 边界 {value.last_failure.reset_at} · 尝试 {value.last_failure.attempted_at} · 提交 {value.last_failure.reset_committed===null ? '未知' : value.last_failure.reset_committed ? '已确认' : '未提交'} · {value.last_failure.phase} · {value.last_failure.code}</p> : null}
   <p>本次读取 {value.read_at}。历史提交与那次收据不能确认当前在线或执行；其他有效限制仍须满足。</p>
  </> : null}
 </section>;
}
