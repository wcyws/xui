/**
 * Route table. Dashboard/Nodes/Xray/Clients/Deployments/Tasks/System/NotFound are
 * implemented; the remaining Wave 3-5 pages are reserved placeholder slots.
 */

import { createBrowserRouter, RouterProvider } from 'react-router-dom';
import { AppShell } from './AppShell';
import {
  ClientsPage,
  DashboardPage,
  DeploymentsPage,
  NodesPage,
  NotFoundPage,
  PlaceholderPage,
  SystemPage,
  TasksPage,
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
      // Reserved Wave 3-5 slots: reachable but intentionally empty.
      { path: 'templates', element: <PlaceholderPage title="Templates" wave="Wave 3" /> },
      { path: 'export', element: <PlaceholderPage title="Export" wave="Wave 4" /> },
      { path: 'deployments', element: <DeploymentsPage /> },
      { path: 'tasks', element: <TasksPage /> },
      { path: 'statistics', element: <PlaceholderPage title="Statistics" wave="Wave 4" /> },
      { path: 'certificates', element: <PlaceholderPage title="Certificates" wave="Wave 5" /> },
      { path: 'system', element: <SystemPage /> },
      { path: '*', element: <NotFoundPage /> },
    ],
  },
]);

export function App() {
  return <RouterProvider router={router} />;
}
