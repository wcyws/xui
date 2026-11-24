import { stateLabel } from '../components/taskLabels';
/** Independent recent-task records page. */

import { useState } from 'react';
import { Link, useSearchParams } from 'react-router-dom';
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

function TaskDetails({ task, onClose, children }: { task: TaskRecord; onClose: () => void; children?: React.ReactNode }) {
  return (
    <aside className="task-drawer" role="dialog" aria-label={`任务详情 ${task.id}`}>
      <div className="panel__head">
        <h2>任务详情</h2>
        <button className="link-button" type="button" onClick={onClose}>
          关闭
        </button>
      </div>
      {children}
      <dl className="kv task-details">
        <dt>任务 ID</dt>
        <dd className="mono">{task.id}</dd>
        <dt>类型</dt>
        <dd>{stateLabel(task.kind)}</dd>
        <dt>节点 ID</dt>
        <dd>{task.node_id ?? '—'}</dd>
        <dt>状态</dt>
        <dd>{stateLabel(task.status)}</dd>
        <dt>阶段</dt>
        <dd>{stateLabel(task.phase)}</dd>
        <dt>进度</dt>
        <dd>{task.progress}</dd>
        <dt>任务数据</dt>
        <dd>
          <pre className="task-payload">{JSON.stringify(task.payload, null, 2)}</pre>
        </dd>
        <dt>创建时间</dt>
        <dd>{task.created_at}</dd>
        <dt>更新时间</dt>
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
        title="任务记录"
        subtitle="查看最近的任务、执行阶段和持久化日志。"
        actions={
          <button className="link-button" type="button" onClick={onRefresh}>
            刷新
          </button>
        }
      />

      {tasks.loading ? <Spinner label="正在读取任务…" /> : null}
      {tasks.error ? <ErrorBlock error={tasks.error} title="任务列表读取失败" /> : null}

      {tasks.data && tasks.data.length === 0 ? (
        <EmptyState>暂无任务记录。</EmptyState>
      ) : null}

      {tasks.data && tasks.data.length > 0 ? (
        <table className="task-table">
          <thead>
            <tr>
              <th>类型</th>
              <th>节点</th>
              <th>状态</th>
              <th>阶段</th>
              <th>进度</th>
              <th>更新时间</th>
              <th>创建时间</th>
              <th>ID</th>
            </tr>
          </thead>
          <tbody>
            {tasks.data.map((task) => (
              <tr key={task.id}>
                <td>{stateLabel(task.kind)}</td>
                <td>{task.node_id ?? '—'}</td>
                <td>{stateLabel(task.status)}</td>
                <td>{stateLabel(task.phase)}</td>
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
  const task = events.task;
  return (
    <section className="task-live-details" aria-label={`任务事件 ${taskId}`}>
      {task ? <TaskDetails task={task} onClose={onClose}>
        {task.kind === 'node.push' && task.node_id ? (
          <p><Link className="link-button" to={`/nodes?detail=${encodeURIComponent(task.node_id)}`}>查看节点运行确认</Link></p>
        ) : null}
      </TaskDetails> :
        <div className="panel__head"><h2>任务 {taskId}</h2><button type="button" className="link-button" onClick={onClose}>关闭</button></div>}
      <div className="task-log-panel">
        <h2>任务日志</h2>
        {events.loading ? <Spinner label="正在读取任务事件…" /> : null}
        {events.error ? <ErrorBlock error={events.error} title="任务事件读取失败或连接已断开" /> : null}
        {events.error ? <button type="button" className="link-button" onClick={events.reconnect}>重新连接</button> : null}
        {!events.loading && !events.error && events.logs.length === 0 ? <EmptyState>本页暂无日志。</EmptyState> : null}
        {events.ended ? <p>任务已结束，订阅已关闭。</p> : null}
        {events.page ? <p>本页已达到日志数量上限。</p> : null}
        {events.logs.length > 0 ? <ol className="task-logs">
          {events.logs.map((log) => <li key={log.sequence} data-sequence={log.sequence}>
            <div className="task-log-meta"><time>{log.created_at}</time><span>#{log.sequence}</span><span>{log.stream}</span><span>{log.source}</span></div>
            <pre>{log.message}</pre>
          </li>)}
        </ol> : null}
        {events.page ? <button type="button" className="link-button" onClick={events.nextPage}>下一页日志</button> : null}
        {events.page || events.ended ? <button type="button" className="link-button" onClick={events.replay}>从头读取</button> : null}
        <p><a href={`?task_id=${encodeURIComponent(taskId)}`}>在新窗口打开本任务</a></p>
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
