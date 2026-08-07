/**
 * Renders an ordered list of Task log entries with level styling. Reusable
 * wherever task diagnostics are shown.
 */

import type { TaskLogEntry } from '../api';

const LEVEL_CLASS: Record<TaskLogEntry['level'], string> = {
  debug: 'log--debug',
  info: 'log--info',
  warn: 'log--warn',
  error: 'log--error',
};

export interface LogsProps {
  logs: TaskLogEntry[];
  /** Optional max number of entries to render (most recent). */
  limit?: number;
  emptyLabel?: string;
}

export function Logs({ logs, limit, emptyLabel = 'No log entries.' }: LogsProps) {
  const entries = limit ? logs.slice(-limit) : logs;
  if (entries.length === 0) {
    return <p className="muted">{emptyLabel}</p>;
  }
  return (
    <ol className="logs" aria-label="Task log entries">
      {entries.map((entry) => (
        <li key={entry.seq} className={`log ${LEVEL_CLASS[entry.level]}`}>
          <span className="log__seq">{entry.seq}</span>
          <time className="log__time">{entry.at}</time>
          <span className="log__level">{entry.level}</span>
          <span className="log__message">{entry.message}</span>
        </li>
      ))}
    </ol>
  );
}
