import { stateLabel } from './taskLabels';
/**
 * Compact card summarizing a single Task: header (kind/target/state) plus the
 * phase stepper. Used on the Dashboard and Nodes pages.
 */

import type { Task, TaskState } from '../api';
import { Pill } from './Common';
import { TaskPhases } from './TaskPhases';

const STATE_TONE: Record<TaskState, 'neutral' | 'good' | 'warn' | 'bad'> = {
  queued: 'neutral',
  running: 'warn',
  succeeded: 'good',
  failed: 'bad',
  canceled: 'neutral',
};

const KIND_LABEL: Record<Task['kind'], string> = {
  node_provision: '节点初始化',
  xray_apply: '应用 Xray 配置',
  xray_restart: '重启 Xray',
  certificate_renew: '续签证书',
  system_update: '系统更新',
};

export interface TaskCardProps {
  task: Task;
  /** Show the most recent log tail inline. */
  showLogs?: boolean;
}

export function TaskCard({ task, showLogs = false }: TaskCardProps) {
  return (
    <article className="task-card">
      <header className="task-card__head">
        <div>
          <span className="task-card__kind">{KIND_LABEL[task.kind]}</span>
          <span className="task-card__target">目标 {task.target}</span>
        </div>
        <Pill tone={STATE_TONE[task.state]}>{stateLabel(task.state)}</Pill>
      </header>
      <div className="task-card__meta">
        <span>任务 {task.id}</span>
        <span>进度 {task.progress}/{task.phases.length}</span>
        <time>更新时间 {task.updatedAt}</time>
      </div>
      <TaskPhases task={task} />
      {showLogs ? (
        <details className="task-card__logs">
          <summary>日志（{task.logs.length}）</summary>
          <ol className="logs">
            {task.logs.map((entry) => (
              <li key={entry.seq} className={`log log--${entry.level}`}>
                <span className="log__seq">{entry.seq}</span>
                <time className="log__time">{entry.at}</time>
                <span className="log__level">{entry.level}</span>
                <span className="log__message">{entry.message}</span>
              </li>
            ))}
          </ol>
        </details>
      ) : null}
    </article>
  );
}
