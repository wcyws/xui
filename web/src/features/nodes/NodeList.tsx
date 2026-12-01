// SPDX-License-Identifier: GPL-3.0-only
// Toolbar, status dot, grouped actions and responsive rows adapted from
// MHSanaei/3x-ui frontend/src/pages/nodes/NodeList.{tsx,css} (2730e4d).
// Traffic and action placement follow Komari (11332f51e4ca) and
// Remnawave (20fabab0d788), using XUI's saved observation and routes.
import { Link } from 'react-router-dom';
import { useApiClient, type ApiError, type NodeQuotaPolicy, type NodeSummary, type Result, type SavedNodeDetail } from '../../api';
import type { NodeHealthCard } from '../../api/types';
import { useAsync } from '../../hooks/useAsync';
import { EmptyState, ErrorBlock, Spinner } from '../../components';
import { stateLabel } from '../../components/taskLabels';
import { isHistoricalObservation, SingBoxInstanceTraffic } from './SingBoxInstanceTraffic';

type Management = NodeHealthCard['management'];

function ManagementStatus({ management, loading, failed }: {
  management?: Management;
  loading: boolean;
  failed: boolean;
}) {
  const state = management?.state;
  const label = state ? stateLabel(state) : loading ? '正在读取' : failed ? '未取得' : '未知';
  return <>
    <span className="node-list__status">
      <span aria-hidden="true" className="node-list__dot" data-state={state} />{label}
    </span>
    <span className="node-list__secondary">
      {management?.observed_at
        ? <time dateTime={management.observed_at}>{management.observed_at}</time>
        : '无观测时间'}
    </span>
  </>;
}

function NodeTrafficCell({ id, readable, refreshKey }: { id: string; readable: boolean; refreshKey: number }) {
  const client = useApiClient();
  const query = useAsync(client, async source => {
    const result: Result<SavedNodeDetail> | null = readable ? await source.getNodeDetail(id) : null;
    return { ok: true, value: { source, refreshKey, result } };
  }, [client, id, readable, refreshKey]);

  if (!readable) return <span className="muted">等待节点列表确认</span>;
  const read = query.data?.source === client && query.data.refreshKey === refreshKey ? query.data.result : null;
  const error = query.error ?? (read?.ok === false ? read.error : null);
  if (error) {
    return <details className="node-list__metadata">
      <summary>用量读取失败</summary>
      <ErrorBlock title="节点详情读取失败" error={error} />
      <span className="node-list__secondary">{[error.code, error.requestId].filter(Boolean).join(' · ')}</span>
    </details>;
  }
  if (!read?.ok) return <span className="muted">正在读取用量…</span>;

  const { node, observation, read_at } = read.value;
  if (node.id !== id || (observation && observation.node_id !== id)) return <span>节点观察来源不匹配</span>;
  if (!observation) return <span className="muted">尚无已保存观察</span>;

  const { traffic, received_at, schema_version, sing_box_instance_traffic } = observation;
  const delayed = isHistoricalObservation(received_at, read_at);
  const counts = traffic.value.node;
  return <>
    <SingBoxInstanceTraffic section={sing_box_instance_traffic} />
    {traffic.error !== null ? <span>{sing_box_instance_traffic !== undefined ? '持久' : ''}流量段采集失败 · {traffic.error}</span>
      : traffic.value.node_id !== id || traffic.value.source !== 'persisted_node_counters' ? <span>节点计数来源不匹配</span>
        : !counts ? <span className="muted">已保存观察缺少节点计数</span>
          : <dl className="node-traffic">
            <div><dt>累计入流量</dt><dd>{counts.inbound_total} B</dd></div>
            <div><dt>累计出流量</dt><dd>{counts.outbound_total} B</dd></div>
            <div><dt>本周期用量</dt><dd>{counts.cycle_usage} B</dd></div>
            <div><dt>计数更新（UTC）</dt><dd><time dateTime={counts.updated_at}>{counts.updated_at}</time></dd></div>
          </dl>}
    <span className="node-list__secondary">
      <span title={`${schema_version} · ${observation.node_id}`}>{delayed ? '历史观察（超过 90 秒）' : '已保存观察'}</span>
      <br />中心接收（UTC） <time dateTime={received_at}>{received_at}</time>
    </span>
  </>;
}

function NodeQuotaCell({ id, readable, refreshKey, quotaRevision }: {
  id: string; readable: boolean; refreshKey: number; quotaRevision: number;
}) {
  const client = useApiClient();
  const query = useAsync(client, async source => {
    const result: Result<NodeQuotaPolicy> | null = readable ? await source.getNodeQuota(id) : null;
    return { ok: true, value: { source, id, refreshKey, quotaRevision, result } };
  }, [client, id, readable, refreshKey, quotaRevision]);

  const current = query.data;
  const read = current?.source === client && current.id === id && current.refreshKey === refreshKey && current.quotaRevision === quotaRevision
    ? current.result : null;
  const error = query.error ?? (read?.ok === false ? read.error : null);
  const value = !readable ? '等待节点列表确认'
    : error ? error.code === 'NOT_FOUND' ? '未取得（未配置）' : '未取得（读取失败）'
      : !read?.ok ? '正在读取…'
        : read.value.node_id !== id ? '未取得（节点策略来源不匹配）'
          : `${String(read.value.quota_bytes)} B`;
  return <dl className="node-traffic" aria-label="中心额度 A">
    <div><dt>中心额度 A</dt><dd>{value}</dd></div>
  </dl>;
}

export function NodeList({
  nodes, nodesReady, confirmedNodes, refreshKey, quotaRevisions, loading, error, management, managementLoading, managementError, deletingNodes, busyNodes,
  managementBlocked, onOnboard, onAdd, onCredentials, onRefresh, onManage, onDetails, onQuota, onDelete,
}: {
  nodes: NodeSummary[];
  nodesReady: boolean;
  confirmedNodes: NodeSummary[];
  refreshKey: number;
  quotaRevisions: ReadonlyMap<string, number>;
  loading: boolean;
  error: ApiError | null;
  management: Map<string, Management>;
  managementLoading: boolean;
  managementError: ApiError | null;
  deletingNodes: string[];
  busyNodes: string[];
  managementBlocked: boolean;
  onOnboard: () => void;
  onAdd: () => void;
  onCredentials: () => void;
  onRefresh: () => void;
  onManage: (id: string) => void;
  onDetails: (id: string) => void;
  onQuota: (id: string) => void;
  onDelete: (node: NodeSummary) => void;
}) {
  const confirmedIds = new Set(confirmedNodes.map(node => node.id));
  return <section className="panel node-list" aria-labelledby="saved-nodes">
    <div className="node-list__toolbar">
      <h2 id="saved-nodes">节点列表</h2>
      <div className="node-list__actions">
        <button type="button" className="button-primary" onClick={onOnboard}>接入 Debian 节点</button>
        <button type="button" onClick={onAdd}>添加节点</button>
        <button type="button" onClick={onCredentials}>管理 SSH 凭据</button>
        <button type="button" disabled={loading} onClick={onRefresh}>刷新节点列表</button>
      </div>
    </div>
    {loading ? <Spinner label="正在读取节点…" /> : null}
    {error ? <ErrorBlock error={error} title="节点列表读取失败" /> : null}
    {managementError ? <ErrorBlock error={managementError} title="管理状态读取失败" /> : null}
    {!loading && !error && nodes.length === 0 ? (
      <EmptyState>还没有节点。首次接入 Debian 节点只需 IP 和 root 密码。</EmptyState>
    ) : null}
    {nodes.length > 0 ? <>
      <p className="node-list__source muted">管理状态和代理用量来自中心保存的节点观察，各自显示原时间。中心额度 A 来自中心当前保存的设置，0 为 0，不表示节点已执行。</p>
      <table className="node-table node-directory">
        <thead><tr><th scope="col">节点</th><th scope="col">管理状态</th><th scope="col">代理业务用量</th><th scope="col">操作</th></tr></thead>
        <tbody>
          {nodes.map(node => {
            const blocked = !nodesReady || deletingNodes.includes(node.id);
            return <tr key={node.id}>
              <td>
                <strong>{node.alias}</strong><span className="node-list__secondary mono">{node.id}</span>
                <span className="node-list__secondary mono">SSH {node.host}:{node.sshPort}</span>
                <details className="node-list__metadata"><summary>保存信息</summary>
                  <dl>
                    <dt>凭据 ID</dt><dd>{node.credentialId}</dd>
                    <dt>创建时间</dt><dd>{node.createdAt}</dd>
                    <dt>更新时间</dt><dd>{node.updatedAt}</dd>
                  </dl>
                </details>
              </td>
              <td className="node-list__management"><ManagementStatus management={management.get(node.id)} loading={managementLoading} failed={!!managementError} /></td>
              <td aria-label="代理业务用量">
                <NodeTrafficCell id={node.id} readable={confirmedIds.has(node.id)} refreshKey={refreshKey} />
                <NodeQuotaCell id={node.id} readable={confirmedIds.has(node.id)} refreshKey={refreshKey} quotaRevision={quotaRevisions.get(node.id) ?? 0} />
              </td>
              <td>
                <div className="node-list__actions">
                  <button type="button" disabled={blocked || managementBlocked} onClick={() => onManage(node.id)}>管理节点</button>
                  {!blocked && <Link className="link-button" to={`/nodes/${encodeURIComponent(node.id)}/xray`}>内核配置</Link>}
                  <details className="node-list__more">
                    <summary>更多操作</summary>
                    <div className="node-list__more-actions">
                      {!blocked && <Link className="link-button" to={`/deployments?node_id=${encodeURIComponent(node.id)}`}>部署应用</Link>}
                      <button type="button" disabled={!nodesReady} onClick={() => onDetails(node.id)}>详情 · {node.id}</button>
                      <button type="button" disabled={blocked} onClick={() => onQuota(node.id)}>设置节点额度 · {node.id}</button>
                      <button type="button" className="danger" disabled={blocked || busyNodes.includes(node.id)} onClick={() => onDelete(node)}>删除节点 · {node.id}</button>
                    </div>
                  </details>
                </div>
              </td>
            </tr>;
          })}
        </tbody>
      </table>
    </> : null}
  </section>;
}
