import { stateLabel } from '../../components/taskLabels';
import type { PolicyNodeResult, NodeQuotaSave, ClientTrafficSave } from '../../api/types';

export function NodeResult({ result }: { result: PolicyNodeResult }) {
  const r = result.received;
  const complete = r?.saved && r.applicability === 'applicable' && r.execution === 'complete' && r.enforcement?.complete && !!r.enforcement.core_boot_id;
  return <li>
    <strong>{result.node_id}</strong>
    {!r ? <p>远端回执未知，不能确认节点保存或执行。</p> : <>
      <p>节点 {r.saved ? '已保存' : '未保存'} · 适用：{stateLabel(r.applicability)} · 执行：{stateLabel(r.execution)}</p>
      {complete ? <p>本次限制执行完成</p> : r.applicability === 'not_applicable' ? <p>已保存资格，当前配置没有该成员</p> : <p>尚未确认本次限制执行完成</p>}
      {r.failure_phase ? <p>失败阶段：{stateLabel(r.failure_phase)}</p> : null}
      <details><summary>本次执行与恢复报告</summary><pre>{JSON.stringify({ enforcement: r.enforcement, recovery: r.recovery }, null, 2)}</pre></details>
    </>}
    {result.transport_error ? <p>远端传输/协议错误：{result.transport_error}</p> : null}
  </li>;
}
export function PolicyResults({ value }: { value: NodeQuotaSave | ClientTrafficSave }) {
  const nodes = 'nodes' in value.sync ? value.sync.nodes : [value.sync];
  return <section aria-label="策略同步结果">
    <p role="status">中心已保存；各节点结果如下。</p>
    {'node_usage_mode' in value.policy ? <p>中心自动周期：{value.policy.reset_policy ? `${value.policy.reset_policy.kind} · 首 UTC ${value.policy.reset_policy.first_reset_at}${value.policy.reset_policy.kind === 'fixed' ? ' · 间隔 ' + value.policy.reset_policy.interval_seconds + ' 秒' : ''}` : '关闭'}；本次节点已保存回执只证明收到，不证明未来清零或施限。</p> : null}
    {value.sync_error ? <p role="alert">策略同步未全部完成：{value.sync_error.code}</p> : null}
    {'failure_phase' in value.sync && value.sync.failure_phase ? <p>同步失败阶段：{stateLabel(value.sync.failure_phase)}</p> : null}
    {nodes.length === 0 ? <p>{value.sync_error ? '目标节点未确认，执行未知。' : '中心已保存，暂无绑定节点，未执行'}</p> : <ul>{nodes.map((node) => <NodeResult key={node.node_id} result={node} />)}</ul>}
  </section>;
}
