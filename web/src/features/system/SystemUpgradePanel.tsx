import type { ApiError, TaskRecord } from '../../api';
import type { NodeSummary, SystemUpgradeMode } from '../../api/types';
import { ErrorBlock } from '../../components';

export interface SystemUpgradeControl {
  mode: SystemUpgradeMode | '';
  pending: boolean;
  confirming: boolean;
  error: ApiError | null;
  task: TaskRecord | null;
  onMode: (mode: SystemUpgradeMode | '') => void;
  onReview: () => void;
  onCancel: () => void;
  onConfirm: () => void;
}

export function SystemUpgradePanel({ node, control }: { node: NodeSummary | undefined; control: SystemUpgradeControl }) {
  return <>
    {node ? <section className="panel system-upgrade">
      <h2>升级系统包</h2>
      <p>{node.alias} · {node.id} · {node.host}:{node.sshPort}</p>
      <label htmlFor="system-upgrade-mode">升级模式</label>
      <select id="system-upgrade-mode" value={control.mode} disabled={control.pending} onChange={event => control.onMode(event.target.value as SystemUpgradeMode | '')}>
        <option value="">明确选择模式</option>
        <option value="upgrade">upgrade — 保留需要新增或移除依赖的包</option>
        <option value="dist-upgrade">dist-upgrade — 允许安装或移除依赖</option>
      </select>
      <p>使用当前软件源和已有索引，不是发行版跨版本迁移。请先确认索引正确；索引刷新须单独操作。</p>
      <button type="button" disabled={control.pending || !control.mode} onClick={control.onReview}>核对升级影响</button>
      {control.confirming ? <div role="dialog" aria-label="确认升级系统包">
        <p>目标节点：{node.alias} · <span className="mono">{node.id} · {node.host}:{node.sshPort}</span></p>
        <p>本次模式：<strong>{control.mode}</strong>。{control.mode === 'upgrade' ? '不新增或移除包；需要改变依赖的包会保留。' : '可能安装新依赖或移除包。'}</p>
        <p>保留用户修改的配置，使用 debconf 已配置的默认答案。标准包脚本和 hooks 的服务动作可能中断连接或业务；失败也可能已经改变部分包。</p>
        <p>不会自动刷新索引、重试或重启。202 只表示任务接受；实际退出、dpkg 包变化和有来源的内核重启提示见原 Tasks。提示可能早已存在，重启仍需另行确认。</p>
        <button type="button" disabled={control.pending} onClick={control.onCancel}>取消</button>
        <button type="button" disabled={control.pending} onClick={control.onConfirm}>{control.pending ? '正在提交…' : '确认升级系统包'}</button>
      </div> : null}
    </section> : null}
    {control.error ? <section className="panel"><ErrorBlock error={control.error} title="未确认升级任务接受" /><p>结果可能未知；先查看原 Tasks，页面不会自动重发。</p></section> : null}
    {control.task ? <section className="panel"><p>升级任务已接受：{control.task.node_id} · {control.task.kind}</p><a href={`/tasks?task_id=${encodeURIComponent(control.task.id)}`}>查看原升级任务 {control.task.id}</a><p>真实阶段、包变化、退出码和重启提示保存在原任务与日志中。</p></section> : null}
  </>;
}
