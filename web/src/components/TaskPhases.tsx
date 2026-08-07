/**
 * Renders the ordered phases of a Task as a vertical stepper. Reusable across
 * Dashboard, Nodes, and Xray pages.
 */

import type { Task, TaskPhase, TaskPhaseStatus } from '../api';

const STATUS_LABEL: Record<TaskPhaseStatus, string> = {
  pending: 'Pending',
  running: 'Running',
  succeeded: 'Succeeded',
  failed: 'Failed',
  skipped: 'Skipped',
};

function PhaseRow({ phase }: { phase: TaskPhase }) {
  return (
    <li className={`phase phase--${phase.status}`}>
      <span className="phase__dot" aria-hidden />
      <div className="phase__body">
        <div className="phase__head">
          <span className="phase__label">{phase.label}</span>
          <span className={`phase__status phase__status--${phase.status}`}>
            {STATUS_LABEL[phase.status]}
          </span>
        </div>
        {phase.message ? <div className="phase__message">{phase.message}</div> : null}
        {(phase.startedAt || phase.endedAt) && (
          <div className="phase__times">
            {phase.startedAt ? <time>{phase.startedAt}</time> : null}
            {phase.endedAt ? <span> &rarr; </span> : null}
            {phase.endedAt ? <time>{phase.endedAt}</time> : null}
          </div>
        )}
      </div>
    </li>
  );
}

export interface TaskPhasesProps {
  task: Task;
}

export function TaskPhases({ task }: TaskPhasesProps) {
  if (task.phases.length === 0) {
    return <p className="muted">No phases reported.</p>;
  }
  return (
    <section className="task-phases" aria-label={`Phases for task ${task.id}`}>
      <ol className="phase-list">
        {task.phases.map((phase) => (
          <PhaseRow key={phase.id} phase={phase} />
        ))}
      </ol>
    </section>
  );
}
