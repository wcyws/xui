/**
 * App shell: top-level layout + nav + routed content. Routes are defined here.
 *
 * Wave 3-5 pages are registered as empty placeholder slots so the nav is
 * complete, but their content is intentionally not implemented in this
 * milestone (see PlaceholderPage).
 */

import { NavLink, Outlet } from 'react-router-dom';
import { ApiProvider } from './api';

const NAV_ITEMS: { to: string; label: string }[] = [
  { to: '/', label: 'Dashboard' },
  { to: '/nodes', label: 'Nodes' },
  { to: '/xray', label: 'Xray' },
  // Reserved Wave 3-5 slots (placeholders only).
  { to: '/clients', label: 'Clients' },
  { to: '/templates', label: 'Templates' },
  { to: '/export', label: 'Export' },
  { to: '/deployments', label: 'Deployments' },
  { to: '/statistics', label: 'Statistics' },
  { to: '/certificates', label: 'Certificates' },
  { to: '/system', label: 'System' },
];

export function AppShell() {
  return (
    <ApiProvider>
      <div className="app">
        <aside className="app__sidebar">
          <div className="app__brand">XUI</div>
          <nav className="app__nav" aria-label="Primary">
            {NAV_ITEMS.map((item) => (
              <NavLink
                key={item.to}
                to={item.to}
                end={item.to === '/'}
                className={({ isActive }) =>
                  `app__nav-link${isActive ? ' app__nav-link--active' : ''}`
                }
              >
                {item.label}
              </NavLink>
            ))}
          </nav>
          <div className="app__sidebar-footer">
            <span className="pill pill--neutral">API unavailable</span>
          </div>
        </aside>
        <main className="app__main">
          <Outlet />
        </main>
      </div>
    </ApiProvider>
  );
}
