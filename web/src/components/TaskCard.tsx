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
  node_provision: 'Node provision',
  xray_apply: 'Xray apply',
  xray_restart: 'Xray restart',
  certificate_renew: 'Certificate renew',
  system_update: 'System update',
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
          <span className="task-card__target">on {task.target}</span>
        </div>
        <Pill tone={STATE_TONE[task.state]}>{task.state}</Pill>
      </header>
      <div className="task-card__meta">
        <span>task {task.id}</span>
        <span>progress {task.progress}/{task.phases.length}</span>
        <time>updated {task.updatedAt}</time>
      </div>
      <TaskPhases task={task} />
      {showLogs ? (
        <details className="task-card__logs">
          <summary>logs ({task.logs.length})</summary>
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
