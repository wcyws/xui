import { Link } from 'react-router-dom';
import { stateLabel } from '../../components/taskLabels';
import type { PolicyNodeResult, PolicyReceipt, NodeQuotaSave, ClientTrafficSave } from '../../api/types';

const saveExecutionLabels: Partial<Record<PolicyReceipt['execution'], string>> = {
  partial: '部分完成',
  error: '失败',
};

const saveFailurePhaseLabels: Record<string, string> = {
  eligibility: '判定客户端资格',
  bindings: '读取节点绑定',
  synchronize: '同步客户端资格到节点',
  owner: '节点处理策略请求',
  save: '保存到节点',
  source: '核对业务配置来源',
  unavailable: '准备执行流量限制',
  accounting: '获取可恢复流量计量',
  collection: '采集流量',
  pairing: '核对当前运行状态',
  evaluate: '计算流量限制',
  enforcement: '执行流量限制',
  recovery: '恢复运行配置',
};

function saveFailurePhaseLabel(phase: string) {
  return Object.hasOwn(saveFailurePhaseLabels, phase) ? saveFailurePhaseLabels[phase] : stateLabel(phase);
}

function PolicySaveGuidance({ result }: { result: PolicyNodeResult }) {
  const receipt = result.received;
  if (!receipt) {
    return result.transport_error ? <p>请到<Link to="/nodes">节点工作区</Link>，在“选择管理节点”中选该节点，再点击“测试 SSH 连接”。若测试通过，请检查该节点的管理组件。</p> : null;
  }
  if (receipt.saved && receipt.failure_phase === 'accounting' && receipt.execution === 'unavailable') {
    return <p>当前 sing-box 缺少可恢复流量计量，无法执行本次额度限制。</p>;
  }
  if (receipt.saved && receipt.failure_phase === 'source' && receipt.execution === 'unavailable') {
    return <>
      <p>业务配置来源核对失败。</p>
      <p>如果这个节点从未成功下发过业务配置，请打开<Link to={'/deployments?node_id=' + encodeURIComponent(result.node_id)}>此节点的部署应用</Link>，核对机器、内核版本和最终配置，再点击“确认应用到此节点”。在“最近受理的任务”刷新结果、打开原任务详情与日志，也可到<Link to="/tasks">任务记录</Link>按同一任务 ID 查找。</p>
      <p>如果此前已成功下发，请先在<Link to="/tasks">任务记录</Link>核对该节点最近的部署结果和运行版本，再查看本次执行与恢复报告。</p>
    </>;
  }
  if (receipt.execution === 'partial' || receipt.execution === 'error' || receipt.execution === 'unavailable') {
    return <p>请核对该节点的失败阶段，并查看“本次执行与恢复报告”。</p>;
  }
  return null;
}

export function NodeResult({ result, policySave }: { result: PolicyNodeResult; policySave?: 'quota' | 'eligibility' }) {
  const r = result.received;
  const complete = r?.saved && r.applicability === 'applicable' && r.execution === 'complete' && r.enforcement?.complete && !!r.enforcement.core_boot_id;
  const execution = r && ((policySave ? saveExecutionLabels[r.execution] : undefined) ?? stateLabel(r.execution));
  return <li>
    <strong>{result.node_id}</strong>
    {!r ? <p>远端回执未知，不能确认节点保存或执行。</p> : <>
      <p>节点 {r.saved ? '已保存' : '未保存'}{policySave === 'eligibility' ? '客户端资格' : ''} · 适用：{stateLabel(r.applicability)} · 执行：{execution}</p>
      {complete ? <p>本次限制执行完成</p> : r.applicability === 'not_applicable' ? <p>已保存资格，当前配置没有该成员</p> : <p>尚未确认本次限制执行完成</p>}
      {r.failure_phase ? <p>失败阶段：{policySave ? saveFailurePhaseLabel(r.failure_phase) : stateLabel(r.failure_phase)}</p> : null}
      <details><summary>本次执行与恢复报告</summary><pre>{JSON.stringify({ enforcement: r.enforcement, recovery: r.recovery }, null, 2)}</pre></details>
    </>}
    {result.transport_error ? <p>{policySave ? '同步错误码' : '远端传输/协议错误'}：{result.transport_error}</p> : null}
    {policySave ? <PolicySaveGuidance result={result} /> : null}
  </li>;
}
export function PolicyResults({ value }: { value: NodeQuotaSave | ClientTrafficSave }) {
  const { sync } = value;
  const isClientPolicy = 'nodes' in sync;
  const nodes = isClientPolicy ? sync.nodes : [sync];
  const reset = value.policy.reset_policy;
  return <section aria-label="策略同步结果">
    <p role="status">中心已保存{isClientPolicy ? '额度 B' : ''}。</p>
    {'node_usage_mode' in value.policy ? <p>中心自动周期：{reset ? `${reset.kind} · 首 UTC ${reset.first_reset_at}` : '关闭'}{reset?.kind === 'fixed' ? ` · 间隔 ${reset.interval_seconds} 秒` : null}。未来清零与施限以节点实际执行结果为准。</p> : null}
    {value.sync_error ? <p role="alert">策略同步未全部完成：{value.sync_error.code}</p> : null}
    {isClientPolicy && sync.failure_phase ? <p>同步失败阶段：{saveFailurePhaseLabel(sync.failure_phase)}</p> : null}
    {nodes.length === 0 ? <p>{value.sync_error ? '目标节点未确认，执行未知。' : '中心已保存，暂无绑定节点，未执行'}</p> : <ul>{nodes.map((node) => <NodeResult key={node.node_id} result={node} policySave={isClientPolicy ? 'eligibility' : 'quota'} />)}</ul>}
  </section>;
}
