import type { ApiError, TaskRecord } from '../../api';
import type { CleanupPlan, NodeSummary } from '../../api/types';
import { ErrorBlock } from '../../components';

export interface ProviderCleanupControl {
  services: string;
  packages: string;
  reading: boolean;
  pending: boolean;
  plan: CleanupPlan | null;
  confirming: boolean;
  error: ApiError | null;
  task: TaskRecord | null;
  onServices: (value: string) => void;
  onPackages: (value: string) => void;
  onPrepare: () => void;
  onReview: () => void;
  onCancel: () => void;
  onConfirm: () => void;
}

export function ProviderCleanupPanel({ node, control }: { node: NodeSummary | undefined; control: ProviderCleanupControl }) {
  const plan = control.plan;
  return <>
    {node ? <section className="panel provider-cleanup">
      <h2>停止服务与卸载软件包</h2>
      <p>{node.alias} · {node.id} · {node.host}:{node.sshPort}</p>
      <label htmlFor="provider-cleanup-services">完整服务名称，每行一个 .service</label>
      <textarea id="provider-cleanup-services" rows={3} value={control.services} disabled={control.pending} onChange={event => control.onServices(event.target.value)} />
      <label htmlFor="provider-cleanup-packages">准确软件包，每行一个 name:architecture</label>
      <textarea id="provider-cleanup-packages" rows={3} value={control.packages} disabled={control.pending} onChange={event => control.onPackages(event.target.value)} />
      <p>服务和包可独立选择，每类最多 16 项。仅处理明确输入，不自动添加依赖或选择厂商组件。</p>
      <button type="button" disabled={control.pending || control.reading || !(control.services || control.packages)} onClick={control.onPrepare}>{control.reading ? '正在读取实际影响…' : '准备清理与读取影响'}</button>
      {plan ? <div className="cleanup-plan">
        <p>准备状态：<strong>{plan.status}</strong></p>
        {plan.reasons.length ? <ul>{plan.reasons.map((reason, index) => <li key={index}>{reason}</li>)}</ul> : null}
        <p>实际 APT 计划：</p>
        <pre className="cleanup-apt-actions">{JSON.stringify(plan.apt_actions, null, 2)}</pre>
        <p>实际前态与已知 stop 传播：</p>
        <pre className="cleanup-before">{JSON.stringify(plan.before, null, 2)}</pre>
        <button type="button" disabled={control.pending || control.reading || plan.status !== 'ready'} onClick={control.onReview}>核对清理与影响</button>
      </div> : null}
      {control.confirming && plan ? <div role="dialog" aria-label="确认停止与卸载">
        <p>目标节点：{node.alias} · {node.id} · {node.host}:{node.sshPort}</p>
        <p>使用此节点已保存 SSH 账号的实际权限，可能需要 root；不会自动 sudo。</p>
        <p>具体 stop 服务：</p><pre>{plan.selection.services.join('\n') || '无'}</pre>
        <p>具体 remove 软件包与实际 APT 动作（版本、架构）：</p><pre>{JSON.stringify(plan.apt_actions, null, 2)}</pre>
        <p>实际前态、包提供的 unit 与已知传播影响：</p><pre>{JSON.stringify(plan.before, null, 2)}</pre>
        <p>stop 只停止当前服务，不禁止自启；socket、timer 或外部管理可能再次启动。remove 保留配置，标准 unit、维护脚本和 hooks 可能产生服务动作，失败可能部分改变，断连结果可能未知。</p>
        <p>不执行 disable、mask、purge、autoremove、upgrade 或 reboot；不自动回滚、重试，不以系统操作结果判断 Core、配置或额度就绪。实际 APT 求解改变会在 dpkg 前拒绝，需重新准备和确认。</p>
        <button type="button" disabled={control.pending} onClick={control.onCancel}>取消</button>
        <button type="button" disabled={control.pending || control.reading} onClick={control.onConfirm}>{control.pending ? '正在提交…' : '确认停止与卸载'}</button>
      </div> : null}
    </section> : null}
    {control.error ? <section className="panel"><ErrorBlock error={control.error} title="未确认清理结果" /><p>先查看原 Tasks；页面不会自动重发。</p></section> : null}
    {control.task ? <section className="panel"><p>清理任务已接受：{control.task.node_id} · {control.task.kind}</p><a href={`/tasks?task_id=${encodeURIComponent(control.task.id)}`}>查看原清理任务 {control.task.id}</a><p>202 只表示接受。停止后与卸载后的实际状态、退出及部分或未知结果保存在原任务和日志。</p></section> : null}
  </>;
}
