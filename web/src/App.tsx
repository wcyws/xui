import { useState } from 'react';
import { createBrowserRouter, Link, Navigate, RouterProvider, useParams } from 'react-router-dom';
import { useApiClient } from './api';
import { useAsync } from './hooks/useAsync';
import { useSystemNodes } from './hooks/useApiData';
import { NodeWorkspaceNav } from './features/nodes/NodeWorkspaceNav';
import { AppShell } from './AppShell';
import {
  ClientsPage,
  CertificatesPage,
  DashboardPage,
  DeploymentsPage,
  NodesPage,
  NotFoundPage,
  PlaceholderPage,
  SystemPage,
  StatisticsPage,
  TasksPage,
  TemplatesPage,
  XrayPage,
} from './pages';

function NodeTool({view}: {view:'core' | 'system'}) {
  const {nodeId} = useParams();
  const list = useSystemNodes();
  const node = list.data?.find(n => n.id === nodeId);
  const client = useApiClient();
  const [revision, setRevision] = useState(0);
  const access = useAsync(client, async c => {
    const policy = nodeId ? await c.getPasswordPolicy(nodeId) : null;
    return {ok:true as const, value:{id:nodeId,client:c,policy}};
  }, [client,nodeId,revision]);
  const current = access.data?.client === client && access.data.id === nodeId ? access.data.policy : null;
  if (node && (access.error || current?.ok === false)) return <section className="panel"><h1>{node.alias}</h1><p role="alert">节点接入资格读取失败。</p><button onClick={() => setRevision(n => n + 1)}>重新读取接入资格</button></section>;
  if (node && !current) return <p role="status">{access.error?.message ?? '正在读取接入资格…'}</p>;
  if (node && (!current?.ok || !current.value.workspace)) return <section className="panel"><h1>{node.alias}</h1><p>此节点待完成接入。</p><Link to={'/nodes?node='+encodeURIComponent(node.id)}>打开连接与接入</Link></section>;
  return <>
    {node ? <NodeWorkspaceNav node={node} nodes={list.data ?? []} view={view} /> : <div className="panel"><Link to="/nodes">返回节点清单</Link><p>{list.error?.message ?? (list.loading ? '正在读取节点…' : '节点不存在')}</p></div>}
    {node && (view === 'system' ? <SystemPage nodeId={node.id} /> : <XrayPage key={node.id} />)}
  </>;
}

const router = createBrowserRouter([
  {
    path: '/',
    element: <AppShell />,
    children: [
      { index: true, element: <Navigate to="/nodes" replace /> },
      { path: 'dashboard', element: <DashboardPage /> },
      { path: 'nodes', element: <NodesPage /> },
      { path: 'nodes/:nodeId/xray', element: <NodeTool view="core" /> },
      { path: 'xray', element: <XrayPage /> },
      { path: 'clients', element: <ClientsPage /> },
      { path: 'templates', element: <TemplatesPage /> },
      { path: 'export', element: <PlaceholderPage /> },
      { path: 'deployments', element: <DeploymentsPage /> },
      { path: 'tasks', element: <TasksPage /> },
      { path: 'statistics', element: <StatisticsPage /> },
      { path: 'certificates', element: <CertificatesPage /> },
      { path: 'system', element: <SystemPage /> },
      { path: 'nodes/:nodeId/system', element: <NodeTool view="system" /> },
      { path: '*', element: <NotFoundPage /> },
    ],
  },
]);

export function App() {
  return <RouterProvider router={router} />;
}
