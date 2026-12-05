/** Independent recent-task records page. */

import { useEffect, useRef, useState } from 'react';
import { Link, useLocation, useNavigate, useSearchParams } from 'react-router-dom';
import { nodeWorkspaceUrl } from '../features/nodes/nodeWorkspace';
import type { NodeSummary, TaskRecord } from '../api';
import { useSystemNodes, useTaskRecords } from '../hooks/useApiData';
import { useTaskEvents } from '../hooks/useTaskEvents';
import type { AsyncState } from '../hooks/useAsync';
import { EmptyState, ErrorBlock, PageHeader, Pill, Spinner } from '../components';
import { TableOperationActions } from '../components/TableOperationActions';
import { stateLabel, taskRecordKindLabel } from '../components/taskLabels';

export interface TasksPageViewProps {
  tasks: AsyncState<TaskRecord[]>;
  nodes: AsyncState<NodeSummary[]>;
  selectedTask: TaskRecord | null;
  onSelectTask: (task: TaskRecord, trigger: HTMLButtonElement) => void;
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

function nodeIdentityMessage(nodes: AsyncState<NodeSummary[]>) {
  if (nodes.loading) return '正在读取节点…';
  if (nodes.error) return '节点清单读取失败';
  return '当前清单无匹配节点';
}

function sshAddress(node: NodeSummary) {
  const host = node.host.includes(':') && !node.host.startsWith('[') ? `[${node.host}]` : node.host;
  return `${host}:${node.sshPort}`;
}

function TaskNodeIdentity({ nodeId, nodes }: { nodeId: string; nodes: AsyncState<NodeSummary[]> }) {
  const node = nodes.data?.find(item => item.id === nodeId);
  if (!node) return <p role="status">{nodeIdentityMessage(nodes)}</p>;
  return <dl className="kv task-details" aria-label="任务节点">
    <dt>当前节点名称</dt><dd>{node.alias}</dd>
    <dt>当前 SSH 地址</dt><dd>{sshAddress(node)}</dd>
  </dl>;
}

function TaskStatus({ task }: { task: TaskRecord }) {
  // The Controller can persist a failed task while its business result is partial or unknown.
  const status = task.status === 'failed' && (task.phase === 'unknown' || task.phase === 'partial') ? task.phase : task.status;
  const succeeded = status === 'succeeded' || status === 'success';
  const tone = succeeded ? 'good' : status === 'failed' ? 'bad' : ['unknown', 'partial'].includes(status) ? 'warn' : 'neutral';
  return <Pill tone={tone}>{succeeded ? '成功' : status === 'unknown' ? '结果未知' : stateLabel(status)}</Pill>;
}

function TaskDetails({ taskId, task, nodes, onClose, children, logs }: {
  taskId: string;
  task: TaskRecord | null;
  nodes: AsyncState<NodeSummary[]>;
  onClose: () => void;
  children?: React.ReactNode;
  logs?: React.ReactNode;
}) {
  return (
    <aside className="task-drawer" role="dialog" aria-label={`任务详情 ${taskId}`}>
      <div className="panel__head">
        <h2>任务详情</h2>
        <button className="link-button" type="button" autoFocus onClick={onClose}>
          关闭
        </button>
      </div>
      {task ? <>
        {task.node_id && <TaskNodeIdentity nodeId={task.node_id} nodes={nodes} />}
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
      </> : <p className="mono">{taskId}</p>}
      {logs}
    </aside>
  );
}

export function TasksPageView({
  tasks,
  nodes,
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
        subtitle="节点名称和 SSH 地址来自当前登记。"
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
        <table className="task-table" aria-label="最近任务">
          <thead>
            <tr>
              <th scope="col">类型</th>
              <th scope="col">任务目标</th>
              <th scope="col">状态</th>
              <th scope="col">更新时间</th>
              <th scope="col">操作</th>
            </tr>
          </thead>
          <tbody>
            {tasks.data.map((task) => {
              const node = nodes.data?.find(item => item.id === task.node_id);
              return <tr key={task.id}>
                <td className="task-table__kind">{taskRecordKindLabel(task.kind)}</td>
                <td className="task-table__target">{node ? <>
                  <strong>{node.alias}</strong>
                  <span className="task-table__note mono">{sshAddress(node)}</span>
                </> : <span className="muted">{task.node_id === null ? '未关联节点' : nodeIdentityMessage(nodes)}</span>}</td>
                <td className="task-table__status">
                  <TaskStatus task={task} />
                  <span className="task-table__note">进度 {task.progress}</span>
                </td>
                <td className="task-table__time">
                  <time dateTime={task.updated_at}>{new Date(task.updated_at).toLocaleString('zh-CN')}</time>
                </td>
                <td className="task-table__action">
                  <TableOperationActions actions={[
                    <button key="details" type="button" onClick={event => onSelectTask(task, event.currentTarget)}>查看详情</button>,
                  ]} />
                </td>
              </tr>;
            })}
          </tbody>
        </table>
      ) : null}

      {details ?? (selectedTask ? <TaskDetails taskId={selectedTask.id} task={selectedTask} nodes={nodes} onClose={onCloseDetails} /> : null)}
    </div>
  );
}

function LiveTaskDetails({ taskId, nodes, onClose }: { taskId: string; nodes: AsyncState<NodeSummary[]>; onClose: () => void }) {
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
      <p><a href={`?task_id=${encodeURIComponent(taskId)}`} target="_blank" rel="noopener">在新窗口打开本任务</a></p>
    </div>
  );
  return (
    <section aria-label={`任务事件 ${taskId}`}>
      <TaskDetails taskId={taskId} task={task} nodes={nodes} onClose={onClose} logs={logs}>
        {task?.node_id ? (
          <p><Link className="link-button" to={nodeWorkspaceUrl(task.node_id,'detail',new URLSearchParams(location.state?.fleet))}>{task.kind === 'node.push' ? '查看节点运行确认' : '返回原节点'}</Link></p>
        ) : null}
      </TaskDetails>
    </section>
  );
}

export function TasksPage() {
  const [refreshKey, setRefreshKey] = useState(0);
  const [params, setParams] = useSearchParams();
  const navigate = useNavigate();
  const location = useLocation();
  const taskId = params.get('task_id') ?? undefined;
  const tasks = useTaskRecords(refreshKey);
  const nodes = useSystemNodes(refreshKey);
  const listTrigger = useRef<HTMLButtonElement | null>(null);
  useEffect(() => {
    if (taskId) return;
    listTrigger.current?.focus({ preventScroll: true });
  }, [taskId]);

  const closeDetails = () => {
    if (location.state?.fromTaskList === true) navigate(-1);
    else setParams({}, { replace: true });
  };

  return (
    <TasksPageView
      tasks={tasks}
      nodes={nodes}
      selectedTask={null}
      onSelectTask={(task, trigger) => {
        if (task.id === taskId) return;
        listTrigger.current = trigger;
        setParams({ task_id: task.id }, {
          replace: !!taskId,
          state: { fromTaskList: !taskId || location.state?.fromTaskList === true },
        });
      }}
      onCloseDetails={closeDetails}
      details={taskId ? <LiveTaskDetails taskId={taskId} nodes={nodes} onClose={closeDetails} /> : null}
      onRefresh={() => {
        setRefreshKey((current) => current + 1);
      }}
    />
  );
}
