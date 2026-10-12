import type { ApiError, TaskRecord } from '../../api';
import type { NodeSummary } from '../../api/types';
import { ErrorBlock } from '../../components';

export interface NodeRebootControl {
  pending: boolean;
  confirming: boolean;
  error: ApiError | null;
  task: TaskRecord | null;
  onReview: () => void;
  onCancel: () => void;
  onConfirm: () => void;
}

export function NodeRebootPanel({ node, control }: { node: NodeSummary | undefined; control: NodeRebootControl }) {
  return <>
    {node ? <section className="panel node-reboot">
      <h2>重启 Node</h2>
      <p>{node.alias} · {node.id} · {node.host}:{node.sshPort}</p>
      <p>标准重启会暂时断开节点连接，并按节点既有启动安排重新启动。请先核对上方持久默认、next_entry 和 prev_saved_entry。</p>
      <button type="button" disabled={control.pending} onClick={control.onReview}>核对重启影响</button>
      {control.confirming ? <div role="dialog" aria-label="确认重启 Node">
        <p>目标节点：{node.alias} · <span className="mono">{node.id} · {node.host}:{node.sshPort}</span></p>
        <p>将执行一次标准系统重启，遵守关机 inhibitor；连接和服务会短暂中断。重启沿用既有启动安排，实际运行内核以新启动后的任务观察为准。</p>
        <p>任务接受、命令退出和 SSH 恢复均不等于新启动完成。未确认结果保留为 unknown，页面不会自动重发；新系统信息也不保证 Core、配置或额度执行已就绪。</p>
        <button type="button" disabled={control.pending} onClick={control.onCancel}>取消</button>
        <button type="button" disabled={control.pending} onClick={control.onConfirm}>{control.pending ? '正在提交…' : '确认重启 Node'}</button>
      </div> : null}
    </section> : null}
    {control.error ? <section className="panel"><ErrorBlock error={control.error} title="未确认重启任务接受" /><p>结果可能未知；先查看原 Tasks，页面不会自动重发。</p></section> : null}
    {control.task ? <section className="panel"><p>重启任务已接受：{control.task.node_id} · {control.task.kind}</p><a href={`/tasks?task_id=${encodeURIComponent(control.task.id)}`}>查看原重启任务 {control.task.id}</a><p>以原任务的新 boot_id 和完整系统信息判断结果；实际运行内核与持久启动安排分别记录。</p></section> : null}
  </>;
}
