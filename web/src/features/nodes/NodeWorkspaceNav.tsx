// Altered from Portainer CE EnvironmentSidebar.tsx and EnvironmentCard.tsx
// (505380c8, zlib). The URL selects one XUI Node for all local actions.
import { useState } from 'react';
import { NodePicker } from './NodePicker';
import { Link, useSearchParams } from 'react-router-dom';
import type { NodeSummary } from '../../api';
import { fleetParams, nodeWorkspaceUrl } from './nodeWorkspace';

export function NodeWorkspaceNav({ node, nodes, view, managed = true }: {
  managed?: boolean; node: NodeSummary; nodes: NodeSummary[]; view: 'connection' | 'core' | 'results' | 'system' | 'detail';
}) {
  const [picking, setPicking] = useState(false);
  const [params] = useSearchParams();
  const back = fleetParams(params);
  if (!back.has('row')) back.set('row', node.id);
  return <header className="workspace-header">
    <Link to={'/nodes?' + back.toString()}>← 返回节点清单</Link>
    <div className="workspace-target"><h1>{node.alias}</h1>
      <button type="button" aria-expanded={picking} onClick={() => setPicking(!picking)}>切换节点</button>
    </div>
    <span className="mono">{node.host}:{node.sshPort}</span>
    {picking && <NodePicker current={node.id} nodes={nodes} back={back} view={view === 'system' ? 'system' : 'connection'} onClose={() => setPicking(false)} />}
    <nav aria-label={node.alias + '的节点操作'}>
      {([['connection','连接'], ['detail','运行确认'], ['core','内核配置与快速部署'], ['results','部署结果'], ['system','节点运维']] as const)
        .filter(([key]) => managed || key === 'connection').map(([key, label]) => <Link key={key} to={nodeWorkspaceUrl(node.id, key, back)} aria-current={view === key ? 'page' : undefined}>{label}</Link>)}
    </nav>
  </header>;
}
