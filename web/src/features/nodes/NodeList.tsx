// SPDX-License-Identifier: GPL-3.0-only
// Toolbar, status dot, grouped actions and responsive rows adapted from
// MHSanaei/3x-ui frontend/src/pages/nodes/NodeList.{tsx,css} (2730e4d).
import { Link } from 'react-router-dom';
import type { ApiError, NodeSummary } from '../../api';
import type { NodeHealthCard } from '../../api/types';
import { EmptyState, ErrorBlock, Spinner } from '../../components';
import { stateLabel } from '../../components/taskLabels';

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

export function NodeList({
  nodes, nodesReady, loading, error, management, managementLoading, managementError, deletingNodes, busyNodes,
  managementBlocked, onAdd, onCredentials, onRefresh, onManage, onDetails, onQuota, onDelete,
}: {
  nodes: NodeSummary[];
  nodesReady: boolean;
  loading: boolean;
  error: ApiError | null;
  management: Map<string, Management>;
  managementLoading: boolean;
  managementError: ApiError | null;
  deletingNodes: string[];
  busyNodes: string[];
  managementBlocked: boolean;
  onAdd: () => void;
  onCredentials: () => void;
  onRefresh: () => void;
  onManage: (id: string) => void;
  onDetails: (id: string) => void;
  onQuota: (id: string) => void;
  onDelete: (node: NodeSummary) => void;
}) {
  return <section className="panel node-list" aria-labelledby="saved-nodes">
    <div className="node-list__toolbar">
      <h2 id="saved-nodes">节点列表</h2>
      <div className="node-list__actions">
        <button type="button" className="button-primary" onClick={onAdd}>添加节点</button>
        <button type="button" onClick={onCredentials}>管理 SSH 凭据</button>
        <button type="button" disabled={loading} onClick={onRefresh}>刷新节点列表</button>
      </div>
    </div>
    {loading ? <Spinner label="正在读取节点…" /> : null}
    {error ? <ErrorBlock error={error} title="节点列表读取失败" /> : null}
    {managementError ? <ErrorBlock error={managementError} title="管理状态读取失败" /> : null}
    {!loading && !error && nodes.length === 0 ? (
      <EmptyState>还没有节点。添加节点时可选择已有 SSH 凭据，也可新建凭据。</EmptyState>
    ) : null}
    {nodes.length > 0 ? <>
      <p className="node-list__source muted">管理状态与时间来自中心保存的节点观察。</p>
      <table className="node-table node-directory">
        <thead><tr><th>节点</th><th>SSH 管理地址</th><th>管理状态</th><th>操作</th></tr></thead>
        <tbody>
          {nodes.map(node => {
            const blocked = !nodesReady || deletingNodes.includes(node.id);
            return <tr key={node.id}>
              <td>
                <strong>{node.alias}</strong><span className="node-list__secondary mono">{node.id}</span>
                <details className="node-list__metadata"><summary>保存信息</summary>
                  <dl>
                    <dt>凭据 ID</dt><dd>{node.credentialId}</dd>
                    <dt>创建时间</dt><dd>{node.createdAt}</dd>
                    <dt>更新时间</dt><dd>{node.updatedAt}</dd>
                  </dl>
                </details>
              </td>
              <td className="mono">{node.host}:{node.sshPort}</td>
              <td><ManagementStatus management={management.get(node.id)} loading={managementLoading} failed={!!managementError} /></td>
              <td>
                <div className="node-list__actions">
                  <button type="button" disabled={blocked || managementBlocked} onClick={() => onManage(node.id)}>管理节点</button>
                  {!blocked && <Link className="link-button" to={`/nodes/${encodeURIComponent(node.id)}/xray`}>Xray 配置</Link>}
                  <details className="node-list__more">
                    <summary>更多操作</summary>
                    <div className="node-list__more-actions">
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
