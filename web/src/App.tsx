import { createBrowserRouter, RouterProvider } from 'react-router-dom';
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

const router = createBrowserRouter([
  {
    path: '/',
    element: <AppShell />,
    children: [
      { index: true, element: <DashboardPage /> },
      { path: 'nodes', element: <NodesPage /> },
      { path: 'nodes/:nodeId/xray', element: <XrayPage /> },
      { path: 'xray', element: <XrayPage /> },
      { path: 'clients', element: <ClientsPage /> },
      { path: 'templates', element: <TemplatesPage /> },
      { path: 'export', element: <PlaceholderPage /> },
      { path: 'deployments', element: <DeploymentsPage /> },
      { path: 'tasks', element: <TasksPage /> },
      { path: 'statistics', element: <StatisticsPage /> },
      { path: 'certificates', element: <CertificatesPage /> },
      { path: 'system', element: <SystemPage /> },
      { path: '*', element: <NotFoundPage /> },
    ],
  },
]);

export function App() {
  return <RouterProvider router={router} />;
}
