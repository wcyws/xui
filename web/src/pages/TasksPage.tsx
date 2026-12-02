import { stateLabel } from '../components/taskLabels';
/** Independent recent-task records page. */

import { useState } from 'react';
import { Link, useLocation, useSearchParams } from 'react-router-dom';
import { nodeWorkspaceUrl } from '../features/nodes/nodeWorkspace';
import type { TaskRecord } from '../api';
import { useSystemNodes, useTaskRecords } from '../hooks/useApiData';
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

function asRecord(value: unknown): Record<string, unknown> | undefined {
  if (value !== null && typeof value === 'object' && !Array.isArray(value)) {
    return value as Record<string, unknown>;
  }
}

function nonemptyString(value: unknown) {
  return typeof value === 'string' && value.length > 0 ? value : undefined;
}

function recordedNodeAllowance(value: unknown, nodeId: string | null, running: string | undefined) {
  const report = asRecord(value);
  if (!nodeId || !running || report?.NodeID !== nodeId || report.RevisionID !== running || !Array.isArray(report.Recorded)) return;
  for (const entry of report.Recorded) {
    const row = asRecord(entry);
    const scope = asRecord(row?.Scope);
    if (scope?.Type === 'node' && scope.ID === nodeId && typeof row?.Allowed === 'boolean') return row.Allowed;
  }
}

function PushTaskResult({ task }: { task: TaskRecord }) {
  const payload = asRecord(task.payload);
  const target = nonemptyString(payload?.revision_id);
  const receipt = asRecord(payload?.receipt);
  const requestId = nonemptyString(receipt?.request_id);
  const data = asRecord(receipt?.data);
  const failurePhase = nonemptyString(data?.failure_phase);
  const apply = asRecord(data?.apply);
  const matchesTask = task.node_id && apply?.nodeId === task.node_id &&
    (!target || !apply.revisionId || apply.revisionId === target);
  const running = matchesTask ? nonemptyString(apply.runningRevisionId) : undefined;
  const allowed = recordedNodeAllowance(data?.enforcement, task.node_id, running);

  return (
    <section aria-label="本次下发结果">
      <h3>本次下发结果与节点回执</h3>
      <dl className="kv task-details">
        <dt>下发目标修订</dt><dd>{target ?? '未取得'}</dd>
        <dt>节点回执请求 ID</dt><dd>{requestId ?? '未取得'}</dd>
        {failurePhase ? <>
          <dt>回执失败阶段</dt><dd>{stateLabel(failurePhase)}</dd>
        </> : null}
        <dt>当次实际运行修订</dt><dd>{running ?? '回执未确认'}</dd>
        <dt>节点额度执行判断</dt><dd>{allowed === undefined ? '未取得匹配的节点级执行记录' : `${allowed ? '允许' : '限制'}（来自本次回执的节点级执行记录）`}</dd>
      </dl>
    </section>
  );
}

function TaskNodeIdentity({ nodeId }: { nodeId: string }) {
  const nodes = useSystemNodes();
  const node = nodes.data?.find(item => item.id === nodeId);
  if (!node) {
    return <p role="status">{nodes.loading ? '正在读取任务节点…' : nodes.error ? '未能读取节点名称与地址。' : '当前节点清单中没有此任务的节点。'}</p>;
  }
  const host = node.host.includes(':') && !node.host.startsWith('[') ? `[${node.host}]` : node.host;
  return <dl className="kv" aria-label="任务节点">
    <dt>节点名称</dt><dd>{node.alias}</dd>
    <dt>SSH 地址</dt><dd>{host}:{node.sshPort}</dd>
  </dl>;
}

function TaskDetails({ task, onClose, children, logs }: { task: TaskRecord; onClose: () => void; children?: React.ReactNode; logs?: React.ReactNode }) {
  return (
    <aside className="task-drawer" role="dialog" aria-label={`任务详情 ${task.id}`}>
      <div className="panel__head">
        <h2>任务详情</h2>
        <button className="link-button" type="button" onClick={onClose}>
          关闭
        </button>
      </div>
      {task.node_id && <TaskNodeIdentity key={task.node_id} nodeId={task.node_id} />}
      {task.kind === 'node.push' ? <PushTaskResult task={task} /> : null}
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
        <dt>创建时间</dt>
        <dd>{task.created_at}</dd>
        <dt>更新时间</dt>
        <dd>{task.updated_at}</dd>
      </dl>
      <details key={task.id}>
        <summary>任务原始数据</summary>
        <pre className="task-payload">{JSON.stringify(task.payload, null, 2)}</pre>
      </details>
      {logs}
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
  const location = useLocation();
  const task = events.task;
  const logs = (
    <div className="task-log-panel">
      {events.loading ? <Spinner label="正在读取任务事件…" /> : null}
      {events.error ? <ErrorBlock error={events.error} title="任务事件读取失败或连接已断开" /> : null}
      {events.error ? <button type="button" className="link-button" onClick={events.reconnect}>重新连接</button> : null}
      {events.ended ? <p>任务已结束，订阅已关闭。</p> : null}
      {events.page ? <p>本页已达到日志数量上限。</p> : null}
      <details key={taskId}>
        <summary>详细日志（{events.logs.length} 条）</summary>
        {!events.loading && !events.error && events.logs.length === 0 ? <EmptyState>本页暂无日志。</EmptyState> : null}
        {events.logs.length > 0 ? <ol className="task-logs">
          {events.logs.map((log) => <li key={log.sequence} data-sequence={log.sequence}>
            <div className="task-log-meta"><time>{log.created_at}</time><span>#{log.sequence}</span><span>{log.stream}</span><span>{log.source}</span></div>
            <pre>{log.message}</pre>
          </li>)}
        </ol> : null}
        {events.page ? <button type="button" className="link-button" onClick={events.nextPage}>下一页日志</button> : null}
        {events.page || events.ended ? <button type="button" className="link-button" onClick={events.replay}>从头读取</button> : null}
      </details>
      <p><a href={`?task_id=${encodeURIComponent(taskId)}`}>在新窗口打开本任务</a></p>
    </div>
  );
  return (
    <section className="task-live-details" aria-label={`任务事件 ${taskId}`}>
      {task ? <TaskDetails task={task} onClose={onClose} logs={logs}>
        {task.node_id ? (
          <p><Link className="link-button" to={nodeWorkspaceUrl(task.node_id,'detail',new URLSearchParams(location.state?.fleet))}>{task.kind === 'node.push' ? '查看节点运行确认' : '返回原节点'}</Link></p>
        ) : null}
      </TaskDetails> : <>
        <div className="panel__head"><h2>任务 {taskId}</h2><button type="button" className="link-button" onClick={onClose}>关闭</button></div>
        {logs}
      </>}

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
