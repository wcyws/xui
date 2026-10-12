/** Independent recent-task records page. */

import { useState } from 'react';
import { useSearchParams } from 'react-router-dom';
import type { TaskRecord } from '../api';
import { useTaskRecords } from '../hooks/useApiData';
import { useTaskEvents } from '../hooks/useTaskEvents';
import type { AsyncState } from '../hooks/useAsync';
import { EmptyState, ErrorBlock, PageHeader, Spinner } from '../components';

export interface TasksPageViewProps {
  tasks: AsyncState<TaskRecord[]>;
  selectedTask: TaskRecord | null;
  onSelectTask: (task: TaskRecord) => void;
  onCloseDetails: () => void;
  onRefresh: () => void;
  details?: React.ReactNode;
}

function TaskDetails({ task, onClose }: { task: TaskRecord; onClose: () => void }) {
  return (
    <aside className="task-drawer" role="dialog" aria-label={`Task details ${task.id}`}>
      <div className="panel__head">
        <h2>Task details</h2>
        <button className="link-button" type="button" onClick={onClose}>
          Close
        </button>
      </div>
      <dl className="kv task-details">
        <dt>id</dt>
        <dd className="mono">{task.id}</dd>
        <dt>kind</dt>
        <dd>{task.kind}</dd>
        <dt>node_id</dt>
        <dd>{task.node_id ?? '—'}</dd>
        <dt>status</dt>
        <dd>{task.status}</dd>
        <dt>phase</dt>
        <dd>{task.phase}</dd>
        <dt>progress</dt>
        <dd>{task.progress}</dd>
        <dt>payload</dt>
        <dd>
          <pre className="task-payload">{JSON.stringify(task.payload, null, 2)}</pre>
        </dd>
        <dt>created_at</dt>
        <dd>{task.created_at}</dd>
        <dt>updated_at</dt>
        <dd>{task.updated_at}</dd>
      </dl>
    </aside>
  );
}

export function TasksPageView({
  tasks,
  selectedTask,
  onSelectTask,
  onCloseDetails,
  onRefresh,
  details,
}: TasksPageViewProps) {
  return (
    <div className="page">
      <PageHeader
        title="Tasks"
        subtitle="Recent task records"
        actions={
          <button className="link-button" type="button" onClick={onRefresh}>
            Refresh
          </button>
        }
      />

      {tasks.loading ? <Spinner label="Loading tasks…" /> : null}
      {tasks.error ? <ErrorBlock error={tasks.error} title="Failed to load tasks" /> : null}

      {tasks.data && tasks.data.length === 0 ? (
        <EmptyState>No tasks recorded.</EmptyState>
      ) : null}

      {tasks.data && tasks.data.length > 0 ? (
        <table className="task-table">
          <thead>
            <tr>
              <th>Kind</th>
              <th>Node</th>
              <th>Status</th>
              <th>Phase</th>
              <th>Progress</th>
              <th>Updated at</th>
              <th>Created at</th>
              <th>ID</th>
            </tr>
          </thead>
          <tbody>
            {tasks.data.map((task) => (
              <tr key={task.id}>
                <td>{task.kind}</td>
                <td>{task.node_id ?? '—'}</td>
                <td>{task.status}</td>
                <td>{task.phase}</td>
                <td>{task.progress}</td>
                <td>{task.updated_at}</td>
                <td>{task.created_at}</td>
                <td>
                  <button
                    className="link-button task-table__id"
                    type="button"
                    onClick={() => onSelectTask(task)}
                  >
                    {task.id}
                  </button>
                </td>
              </tr>
            ))}
          </tbody>
        </table>
      ) : null}

      {details ?? (selectedTask ? <TaskDetails task={selectedTask} onClose={onCloseDetails} /> : null)}
    </div>
  );
}

function LiveTaskDetails({ taskId, onClose }: { taskId: string; onClose: () => void }) {
  const events = useTaskEvents(taskId);
  return (
    <section className="task-live-details" aria-label={`Task events ${taskId}`}>
      {events.task ? <TaskDetails task={events.task} onClose={onClose} /> :
        <div className="panel__head"><h2>Task {taskId}</h2><button type="button" className="link-button" onClick={onClose}>Close</button></div>}
      <div className="task-log-panel">
        <h2>Persistent task logs</h2>
        {events.loading ? <Spinner label="Loading task events…" /> : null}
        {events.error ? <ErrorBlock error={events.error} title="Task events read failed or disconnected" /> : null}
        {events.error ? <button type="button" className="link-button" onClick={events.reconnect}>Reconnect</button> : null}
        {!events.loading && !events.error && events.logs.length === 0 ? <EmptyState>No recorded logs on this page.</EmptyState> : null}
        {events.ended ? <p>Task finished. Subscription closed.</p> : null}
        {events.page ? <p>This page has reached its log limit.</p> : null}
        {events.logs.length > 0 ? <ol className="task-logs">
          {events.logs.map((log) => <li key={log.sequence} data-sequence={log.sequence}>
            <div className="task-log-meta"><time>{log.created_at}</time><span>#{log.sequence}</span><span>{log.stream}</span><span>{log.source}</span></div>
            <pre>{log.message}</pre>
          </li>)}
        </ol> : null}
        {events.page ? <button type="button" className="link-button" onClick={events.nextPage}>Next log page</button> : null}
        {events.page || events.ended ? <button type="button" className="link-button" onClick={events.replay}>Read from start</button> : null}
        <p><a href={`?task_id=${encodeURIComponent(taskId)}`}>Open this task in a new browser</a></p>
      </div>
    </section>
  );
}

export function TasksPage() {
  const [refreshKey, setRefreshKey] = useState(0);
  const [params, setParams] = useSearchParams();
  const taskId = params.get('task_id') ?? undefined;
  const tasks = useTaskRecords(refreshKey);

  return (
    <TasksPageView
      tasks={tasks}
      selectedTask={null}
      onSelectTask={(task) => setParams({ task_id: task.id })}
      onCloseDetails={() => setParams({})}
      details={taskId ? <LiveTaskDetails taskId={taskId} onClose={() => setParams({})} /> : null}
      onRefresh={() => {
        setRefreshKey((current) => current + 1);
      }}
    />
  );
}
