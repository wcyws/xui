// React adaptation of 1Panel-dev/1Panel node-drawer/index.vue, a2d00b6.
// Copyright 1Panel contributors. GPL-3.0, see LICENSE.1panel.
import { useState } from 'react';
import { Link } from 'react-router-dom';
import { useApiClient, type NodeSummary } from '../../api';
import { useAsync } from '../../hooks/useAsync';
import { stateLabel } from '../../components/taskLabels';
import { ErrorBlock } from '../../components';
import { nodeWorkspaceUrl } from './nodeWorkspace';

export function NodePicker({ nodes, current, back, onClose, view = 'connection' }: {
  nodes: NodeSummary[]; current: string; back: URLSearchParams; onClose: () => void; view?: 'connection' | 'system';
}) {
  const client = useApiClient();
  const health = useAsync(client, c => c.getNodeHealthCards(), [client]);
  const [keyword, setKeyword] = useState('');
  const query = keyword.trim().toLowerCase();
  const groups = new Map<string, NodeSummary[]>();
  const cards = new Map(health.data?.map(card => [card.node_id, card.management]));
  for (const node of nodes) {
    const card = cards.get(node.id);
    const label = card?.observed_at ? stateLabel(card.state) : health.loading ? '正在读取' : '无状态观察';
    if (![node.alias, node.host, label].some(v => v.toLowerCase().includes(query))) continue;
    const items = groups.get(label) ?? [];
    items.push(node);
    groups.set(label, items);
  }
  return <section className="node-picker" aria-label="选择目标机器">
    <label>按名称或地址查找<input type="search" autoFocus value={keyword} onChange={e => setKeyword(e.target.value)} /></label>
    {health.error && <ErrorBlock title="管理状态读取失败" error={health.error} />}
    {[...groups].map(([label, items]) => <section key={label}>
      <h3>{label} · {items.length}</h3>
      {items.map(node => <Link key={node.id} to={nodeWorkspaceUrl(node.id, view, back)} onClick={onClose} aria-current={current === node.id ? 'true' : undefined}>
        <strong>{node.alias}</strong><span>{node.host}:{node.sshPort}</span>{current === node.id && <small>当前节点</small>}
      </Link>)}
    </section>)}
    {!groups.size && <p>没有匹配的节点。</p>}
  </section>;
}
