import { stateLabel, taskFieldLabels } from '../components/taskLabels';
/**
 * Explicit saved-configuration Push and manual exact-ID Task reads, alongside
 * the existing rich task history. Revision/compile/rollback remain deferred.
 */

import { Fragment, useEffect, useRef, useState } from 'react';
import { stringify } from 'lossless-json';
import { NodeDeploymentResults } from '../features/nodes/NodeDeploymentResults';
import { Link, useSearchParams } from 'react-router-dom';
import { useApiClient, type ApiError, type TaskRecord, type PushReview, type NodeSummary } from '../api';
import { useSystemNodes, useTasks } from '../hooks/useApiData';
import { ErrorBlock, EmptyState, Logs, PageHeader, Spinner, TaskCard } from '../components';

function RequestError({ error, title }: { error: ApiError; title: string }) {
  return (
    <div>
      <ErrorBlock error={error} title={title} />
      <dl className="kv">
        {error.code ? <><dt>错误码</dt><dd>{error.code}</dd></> : null}
        {error.requestId ? <><dt>请求 ID</dt><dd>{error.requestId}</dd></> : null}
        {error.details !== undefined ? (
          <><dt>详情</dt><dd><pre>{JSON.stringify(error.details, null, 2)}</pre></dd></>
        ) : null}
      </dl>
    </div>
  );
}

function ReviewConfig({ node, onAccepted }: { node: NodeSummary; onAccepted: (task: TaskRecord) => void }) {
  const client = useApiClient();
  const active = useRef(false);
  useEffect(() => { active.current = true; return () => { active.current = false; }; }, []);
  const [review, setReview] = useState<PushReview | null>(null);
  const [busy, setBusy] = useState<'review' | 'push' | null>(null);
  const [failure, setFailure] = useState<{ error: ApiError; title: string } | null>(null);

  async function reviewConfig() {
    setFailure(null);
    setBusy('review');
    const result = await client.reviewPush(node.id);
    if (!active.current) return;
    setBusy(null);
    if (result.ok) setReview(result.value);
    else setFailure({ error: result.error, title: '读取下发配置失败' });
  }

  async function confirm() {
    if (!review || busy) return;
    setBusy('push');
    const result = await client.pushNodeConfig(review.node_id, review.digest);
    if (!active.current) return;
    setBusy(null);
    setReview(null);
    if (result.ok) onAccepted(result.value);
    else setFailure({ error: result.error, title: result.error.code === 'CONFLICT' ? '配置已变化，请重新核对'
      : result.error.cause === 'backend_error' ? '下发请求被拒绝' : '应用结果未知' });
  }

  const details = failure?.error.details;
  const prerequisitesUnavailable = failure?.error.code === 'UNAVAILABLE' &&
    typeof details === 'object' && details !== null && 'reason' in details && details.reason === 'sing_box_push_prerequisites';
  return <>
    {review ? <section aria-label="快速部署核对">
      <h3>核对将下发的 Core JSON</h3>
      <p>{node.alias} · {node.host}:{node.sshPort} · {review.node_id}</p>
      <p>{review.core_type} {review.target_version}</p>
      <pre className="draft-json">{stringify(review.json, null, 2)}</pre>
      <p>确认后将替换该节点的本地配置。</p>
      <div className="cert-actions">
        <button className="button-primary" type="button" disabled={busy !== null} onClick={confirm}>确认应用到此节点</button>
        <button type="button" disabled={busy !== null} onClick={() => setReview(null)}>取消下发</button>
      </div>
    </section> : <button className="button-primary" type="button" disabled={busy !== null} onClick={reviewConfig}>核对下发配置</button>}
    {busy && <Spinner label={busy === 'push' ? '正在提交下发请求…' : '正在读取下发配置…'} />}
    {failure && <RequestError {...failure} />}
    {prerequisitesUnavailable && <p>中心没有为这次请求创建下发任务。<Link to={`/nodes/${encodeURIComponent(node.id)}/xray`}>返回该节点校验已保存草稿</Link>。</p>}
  </>;
}

function SavedConfigPush() {
  const client = useApiClient();
  const nodes = useSystemNodes();
  const [params, setParams] = useSearchParams();
  const selectedNodeId = params.get('node_id') ?? '';
  const selectedNode = nodes.data?.find(node => node.id === selectedNodeId);
  const [task, setTask] = useState<TaskRecord | null>(null);
  const [hasRefreshed, setHasRefreshed] = useState(false);
  const [refreshing, setRefreshing] = useState(false);
  const taskId = useRef('');
  const [refreshError, setRefreshError] = useState<ApiError | null>(null);
  function accepted(record: TaskRecord) {
    taskId.current = record.id;
    setTask(record);
    setHasRefreshed(false);
    setRefreshError(null);
    setRefreshing(false);
  }

  async function refresh() {
    if (!task || refreshing) return;
    setRefreshing(true);
    setRefreshError(null);
    const result = await client.getTaskRecord(task.id);
    if (taskId.current !== task.id) return;
    if (result.ok) {
      setTask(result.value);
      setHasRefreshed(true);
    } else {
      setRefreshError(result.error);
    }
    setRefreshing(false);
  }

  return (
    <>
    <section className="panel" aria-label="下发已保存配置">
      <div className="panel__head"><h2>下发已保存配置</h2></div>

      {nodes.loading ? <Spinner label="正在读取节点…" /> : null}
      {nodes.error ? <RequestError error={nodes.error} title="节点列表读取失败" /> : null}
      {nodes.data && nodes.data.length === 0 ? <EmptyState>尚未添加节点。</EmptyState> : null}
      {selectedNodeId && nodes.data && !selectedNode ? <p role="status">节点 {selectedNodeId} 不在当前已保存列表。</p> : null}
      {nodes.data && nodes.data.length > 0 ? (
        <div className="statistics-target">
          <label htmlFor="deployment-node">选择节点</label>
          <select
            id="deployment-node"
            value={selectedNode?.id ?? ''}
            onChange={(event) => {
              const next = new URLSearchParams(params);
              if (event.target.value) next.set('node_id', event.target.value);
              else next.delete('node_id');
              setParams(next);
            }}
          >
            <option value="">请选择节点</option>
            {nodes.data.map((node) => (
              <option key={node.id} value={node.id}>{node.alias} · {node.host}:{node.sshPort} · {node.id}</option>
            ))}
          </select>
        </div>
      ) : null}
      {selectedNode && <ReviewConfig key={selectedNode.id} node={selectedNode} onAccepted={accepted} />}
      <details className="cert-disclosure">
        <summary>首次下发准备</summary>
        <ol>
          <li>在<a href={selectedNode ? `/nodes?quota=${encodeURIComponent(selectedNode.id)}#node-quota` : '/nodes#saved-nodes'}>节点工作区设置额度与计量方式</a>。</li>
          <li>在<a href={selectedNode ? `/nodes/${encodeURIComponent(selectedNode.id)}/xray` : '/xray'}>内核配置</a>中填写与初始化一致的内核版本和 API 地址，添加业务入站后保存草稿。</li>
          <li>如需授权客户端，请在<a href="/clients">客户端</a>创建或选择身份，保存该身份与此节点业务入站的绑定。在同一客户端的“客户端额度 B 流量策略”中填写额度、选择启用或停用，保存后回到本页下发。</li>
        </ol>
        <p>sing-box 节点需使用支持持久计量的管理组件。下发后在同一任务确认实际运行版本、配置修订和额度执行。</p>
      </details>
      {task ? (
        <section aria-label={`配置下发任务 ${task.id}`}>
          <div className="panel__head">
            <h3>最近受理的任务</h3>
            <button className="link-button" type="button" disabled={refreshing} onClick={refresh}>刷新</button>
          </div>
          <p>受理节点：{task.node_id ?? '—'}</p>
          <p role="status">
            {!hasRefreshed ? '下发请求已受理，尚未确认应用成功。请刷新查看结果。'
              : task.status === 'succeeded' && task.phase === 'applied' ? '配置已应用。'
                : task.status === 'failed' && task.phase === 'unknown' ? '应用结果未知。'
                  : `任务状态：${stateLabel(task.status)}，阶段：${stateLabel(task.phase)}`}
          </p>
          <p><Link to={`/tasks?task_id=${encodeURIComponent(task.id)}`}>查看原任务详情与日志</Link></p>
          {refreshing ? <Spinner label="正在刷新任务…" /> : null}
          {refreshError ? <RequestError error={refreshError} title="刷新失败，显示上次读取的任务结果" /> : null}
          <details><summary>查看任务数据</summary>
          <dl className="kv task-details">
            {(['id', 'kind', 'node_id', 'status', 'phase', 'progress', 'created_at', 'updated_at'] as const).map((field) => (
              <Fragment key={field}><dt>{taskFieldLabels[field]}</dt><dd>{field === 'kind' || field === 'status' || field === 'phase' ? stateLabel(task[field]) : task[field] ?? '—'}</dd></Fragment>
            ))}
            <dt>任务数据</dt>
            <dd><pre className="task-payload">{JSON.stringify(task.payload, null, 2)}</pre></dd>
          </dl>
          </details>
        </section>
      ) : null}
    </section>
      {selectedNode && client.kind === 'rest' && <>
        <NodeDeploymentResults key={selectedNode.id + ':' + (task?.id ?? '')} nodeId={selectedNode.id} />
        <Link to="/dashboard">到运行总览查看「{selectedNode.alias}」的代理检查</Link>
      </>}
    </>
  );
}

function RichHistory() {
  const { loading, error, data } = useTasks();

  return (
    <>
      {loading ? <Spinner label="正在读取部署记录…" /> : null}
      {error ? <ErrorBlock error={error} title="部署记录读取失败" /> : null}

      {data && data.length === 0 ? (
        <EmptyState>暂无部署任务记录。</EmptyState>
      ) : null}

      {data && data.length > 0
        ? data.map((task) => (
            <section className="panel" key={task.id} aria-label={`部署任务 ${task.id}`}>
              <TaskCard task={task} />
              <Logs logs={task.logs} />
            </section>
          ))
        : null}
    </>
  );
}

export function DeploymentsPage() {
  const client = useApiClient();
  return (
    <div className="page statistics-page">
      <PageHeader title="部署应用" actions={<Link to="/tasks">任务记录</Link>} />
      <SavedConfigPush />
      {client.kind !== 'rest' && <RichHistory />}
    </div>
  );
}
