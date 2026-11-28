import { stateLabel, taskFieldLabels } from '../components/taskLabels';
/**
 * Explicit saved-configuration Push and manual exact-ID Task reads, alongside
 * the existing rich task history. Revision/compile/rollback remain deferred.
 */

import { Fragment, useEffect, useState } from 'react';
import { Link, useSearchParams } from 'react-router-dom';
import { useApiClient, type ApiError, type TaskRecord } from '../api';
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

function SavedConfigPush() {
  const client = useApiClient();
  const nodes = useSystemNodes();
  const [params] = useSearchParams();
  const requestedId = params.get('node_id') ?? '';
  const [selectedNodeId, setSelectedNodeId] = useState(requestedId);
  useEffect(() => { setSelectedNodeId(requestedId); }, [requestedId]);
  const [task, setTask] = useState<TaskRecord | null>(null);
  const [hasRefreshed, setHasRefreshed] = useState(false);
  const [busy, setBusy] = useState<'push' | 'refresh' | null>(null);
  const [pushFailure, setPushFailure] = useState<{ nodeId: string; error: ApiError } | null>(null);
  const [refreshError, setRefreshError] = useState<ApiError | null>(null);
  const selectedNode = nodes.data?.find((node) => node.id === selectedNodeId);
  const pushError = pushFailure && pushFailure.nodeId === selectedNode?.id ? pushFailure.error : null;
  const pushDetails = pushError?.details;
  const prerequisitesUnavailable = pushError?.cause === 'backend_error' && pushError.code === 'UNAVAILABLE' &&
    typeof pushDetails === 'object' && pushDetails !== null && 'reason' in pushDetails &&
    pushDetails.reason === 'sing_box_push_prerequisites';

  async function push() {
    if (!selectedNode || busy) return;
    setBusy('push');
    setPushFailure(null);
    const result = await client.pushNodeConfig(selectedNode.id);
    if (result.ok) {
      setTask(result.value);
      setHasRefreshed(false);
      setRefreshError(null);
    } else {
      setPushFailure({ nodeId: selectedNode.id, error: result.error });
    }
    setBusy(null);
  }

  async function refresh() {
    if (!task || busy) return;
    setBusy('refresh');
    setRefreshError(null);
    const result = await client.getTaskRecord(task.id);
    if (result.ok) {
      setTask(result.value);
      setHasRefreshed(true);
    } else {
      setRefreshError(result.error);
    }
    setBusy(null);
  }

  return (
    <section className="panel" aria-label="下发已保存配置">
      <div className="panel__head"><h2>下发已保存配置</h2></div>
      <p>将中心已保存的配置应用到所选节点，替换该节点的本地配置。</p>
      <div className="setup-note">
        <strong>Xray 首次下发准备</strong>
        <ol>
          <li>在<a href={selectedNode ? `/nodes?quota=${encodeURIComponent(selectedNode.id)}#node-quota` : '/nodes#saved-nodes'}>节点工作区设置额度与计量方式</a>。</li>
          <li>在<a href={selectedNode ? `/nodes/${encodeURIComponent(selectedNode.id)}/xray` : '/xray'}>内核配置</a>中填写与初始化一致的内核版本和 API 地址，添加业务入站后保存草稿。</li>
          <li>如需授权客户端，请在<a href="/clients">客户端</a>创建或选择身份，保存该身份与此节点业务入站的绑定。在同一客户端的“客户端额度 B 流量策略”中填写额度、选择启用或停用，保存后回到本页下发。</li>
        </ol>
        <p>sing-box 支持保存、编译及官方校验。业务下发需等待可恢复流量计量、节点实际施限及运行确认。</p>
      </div>
      {nodes.loading ? <Spinner label="正在读取节点…" /> : null}
      {nodes.error ? <RequestError error={nodes.error} title="节点列表读取失败" /> : null}
      {nodes.data && nodes.data.length === 0 ? <EmptyState>尚未添加节点。</EmptyState> : null}
      {selectedNodeId && nodes.data && !selectedNode ? <p role="status">节点 {selectedNodeId} 不在当前已保存列表。</p> : null}
      {nodes.data && nodes.data.length > 0 ? (
        <>
          <label htmlFor="deployment-node">选择节点</label>
          <select
            id="deployment-node"
            value={selectedNode?.id ?? ''}
            disabled={busy !== null}
            onChange={(event) => setSelectedNodeId(event.target.value)}
          >
            <option value="">请选择节点</option>
            {nodes.data.map((node) => (
              <option key={node.id} value={node.id}>{node.alias} ({node.id})</option>
            ))}
          </select>
          <button className="link-button" type="button" disabled={!selectedNode || busy !== null} onClick={push}>
            下发已保存配置
          </button>
        </>
      ) : null}
      {busy === 'push' ? <Spinner label="正在提交下发请求…" /> : null}
      {pushError ? (
        <>
          <RequestError
            error={pushError}
            title={pushError.cause === 'backend_error' ? '下发请求被拒绝' : '应用结果未知'}
          />
          {prerequisitesUnavailable && selectedNode ? (
            <p>中心没有为这次请求创建下发任务。<Link to={`/nodes/${encodeURIComponent(selectedNode.id)}/xray`}>返回该节点校验已保存草稿</Link>。</p>
          ) : null}
        </>
      ) : null}
      {task ? (
        <section aria-label={`配置下发任务 ${task.id}`}>
          <div className="panel__head">
            <h3>最近受理的任务</h3>
            <button className="link-button" type="button" disabled={busy !== null} onClick={refresh}>刷新</button>
          </div>
          <p role="status">
            {!hasRefreshed ? '下发请求已受理，尚未确认应用成功。请刷新查看结果。'
              : task.status === 'succeeded' && task.phase === 'applied' ? '配置已应用。'
                : task.status === 'failed' && task.phase === 'unknown' ? '应用结果未知。'
                  : `任务状态：${stateLabel(task.status)}，阶段：${stateLabel(task.phase)}`}
          </p>
          <p><Link to={`/tasks?task_id=${encodeURIComponent(task.id)}`}>查看原任务详情与日志</Link></p>
          {busy === 'refresh' ? <Spinner label="正在刷新任务…" /> : null}
          {refreshError ? <RequestError error={refreshError} title="刷新失败，显示上次读取的任务结果" /> : null}
          <dl className="kv task-details">
            {(['id', 'kind', 'node_id', 'status', 'phase', 'progress', 'created_at', 'updated_at'] as const).map((field) => (
              <Fragment key={field}><dt>{taskFieldLabels[field]}</dt><dd>{field === 'kind' || field === 'status' || field === 'phase' ? stateLabel(task[field]) : task[field] ?? '—'}</dd></Fragment>
            ))}
            <dt>任务数据</dt>
            <dd><pre className="task-payload">{JSON.stringify(task.payload, null, 2)}</pre></dd>
          </dl>
        </section>
      ) : null}
    </section>
  );
}

export function DeploymentsPage() {
  const { loading, error, data } = useTasks();

  return (
    <div className="page">
      <PageHeader
        title="部署应用"
        subtitle="将中心已保存配置下发到节点，并查看该次下发结果。"
      />

      <div className="setup-note">
        <Link to="/tasks">任务记录</Link>
        <p>在最近 20 条任务中，按“下发节点配置”、节点 ID 和时间查找，核对并点击任务 ID。超出最近 20 条时，可打开此前收藏的原任务详情链接。</p>
        <p>下方部署记录读取失败时，仍可从任务记录查找原任务。任务详情只记录该次下发的结果。要了解节点当前运行情况，请另查“运行总览”的节点健康与最近观察。</p>
      </div>

      <SavedConfigPush />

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
    </div>
  );
}
