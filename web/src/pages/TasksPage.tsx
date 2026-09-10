/** Independent recent-task records page. */

import { useState } from 'react';
import type { TaskRecord } from '../api';
import { useTaskRecords } from '../hooks/useApiData';
import type { AsyncState } from '../hooks/useAsync';
import { EmptyState, ErrorBlock, PageHeader, Spinner } from '../components';

export interface TasksPageViewProps {
  tasks: AsyncState<TaskRecord[]>;
  selectedTask: TaskRecord | null;
  onSelectTask: (task: TaskRecord) => void;
  onCloseDetails: () => void;
  onRefresh: () => void;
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

      {selectedTask ? <TaskDetails task={selectedTask} onClose={onCloseDetails} /> : null}
    </div>
  );
}

export function TasksPage() {
  const [refreshKey, setRefreshKey] = useState(0);
  const [selectedTask, setSelectedTask] = useState<TaskRecord | null>(null);
  const tasks = useTaskRecords(refreshKey);

  return (
    <TasksPageView
      tasks={tasks}
      selectedTask={selectedTask}
      onSelectTask={setSelectedTask}
      onCloseDetails={() => setSelectedTask(null)}
      onRefresh={() => {
        setSelectedTask(null);
        setRefreshKey((current) => current + 1);
      }}
    />
  );
}
