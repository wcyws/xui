import type { ApiError, TaskRecord } from '../../api';
import type { NodeSummary } from '../../api/types';
import { ErrorBlock } from '../../components';

export interface CustomCommandControl {
  command: string;
  pending: boolean;
  confirming: boolean;
  error: ApiError | null;
  task: TaskRecord | null;
  onCommand: (command: string) => void;
  onReview: () => void;
  onCancel: () => void;
  onConfirm: () => void;
}

export function CustomCommandPanel({ node, control }: { node: NodeSummary | undefined; control: CustomCommandControl }) {
  const host = node?.host;
  const sshHost = host?.includes(':') && !host.startsWith('[') ? `[${host}]` : host;

  return <>
    {node ? <section className="panel custom-command">
      <h2>执行命令</h2>
      <p>{node.alias} · {sshHost}:{node.sshPort}</p>
      <label htmlFor="custom-command-text">完整命令</label>
      <textarea id="custom-command-text" rows={6} value={control.command} disabled={control.pending} onChange={event => control.onCommand(event.target.value)} />
      <p>以已保存 SSH 账号的实际权限和 shell 执行一次；非交互，标准输入为空。命令可能改变服务、文件或连接。</p>
      <button type="button" disabled={control.pending || !control.command.trim() || control.command.includes('\0')} onClick={control.onReview}>核对命令与影响</button>
      {control.confirming ? <div role="dialog" aria-label="确认执行命令">
        <p>目标节点：{node.alias} · {sshHost}:{node.sshPort}</p>
        <p>将执行以下完整命令：</p>
        <pre style={{ whiteSpace: 'pre-wrap', overflowWrap: 'anywhere' }}>{control.command}</pre>
        <p>使用该 SSH 账号的权限，不提供交互输入。命令可能中断服务或连接；失败或退出未知时也可能已经产生效果。</p>
        <details>
          <summary>查看完整节点 ID</summary>
          <code className="mono" style={{ overflowWrap: 'anywhere' }}>{node.id}</code>
        </details>
        <button type="button" disabled={control.pending} onClick={control.onCancel}>取消</button>
        <button type="button" disabled={control.pending} onClick={control.onConfirm}>{control.pending ? '正在提交…' : '确认执行命令'}</button>
      </div> : null}
    </section> : null}
    {control.error ? <section className="panel"><ErrorBlock error={control.error} title="未确认命令任务接受" /><p>结果可能未知；先查看原任务记录，页面不会自动重发。</p></section> : null}
    {control.task ? <section className="panel">
      <p>命令任务已受理</p>
      <a href={`/tasks?task_id=${encodeURIComponent(control.task.id)}`}>查看原命令任务</a>
    </section> : null}
  </>;
}
