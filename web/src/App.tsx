import { createBrowserRouter, Link, Navigate, RouterProvider, useParams } from 'react-router-dom';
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
  return <>
    {node ? <NodeWorkspaceNav node={node} nodes={list.data ?? []} view={view} /> : <div className="panel"><Link to="/nodes">返回节点清单</Link><p>{list.error?.message ?? (list.loading ? '正在读取节点…' : '节点不存在')}</p></div>}
    {node && (view === 'system' ? <SystemPage key={node.id} nodeId={node.id} /> : <XrayPage key={node.id} />)}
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
