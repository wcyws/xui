// SPDX-License-Identifier: GPL-3.0-only
// The inherited mobile drawer uses MHSanaei/3x-ui AppSidebar.tsx (2730e4d)
// and 1Panel Sidebar/index.vue (e7ef357) for dismissal and focus behavior.
// Global navigation; selected-node sections adapt Portainer EnvironmentSidebar
// in NodeWorkspaceNav. Existing drawer keyboard and focus behavior is retained.
import { useEffect, useRef, useState } from 'react';
import { Link, Outlet, useLocation, useMatch } from 'react-router-dom';
import { ApiProvider } from './api';

const groups = [
  { name: '工作台', links: [['/nodes', '节点'], ['/dashboard', '运行总览'], ['/clients', '用户'], ['/templates', '配置模板']] },
  { name: '证书与运维', links: [['/certificates', '证书管理'], ['/system', '系统维护']] },
  { name: '任务与用量', links: [['/tasks', '任务记录'], ['/statistics', '用量统计']] },
  { name: '配置工具', links: [['/xray', '内核配置'], ['/deployments', '部署应用'], ['/export', '导出']] },
];

function Navigation({ activePath, onNavigate }: { activePath: string; onNavigate?: () => void }) {
  return <nav className="app__nav" aria-label="主导航">
    {groups.map(group => <div className="nav-group" key={group.name}>
      <h2>{group.name}</h2>
      {group.links.map(([path, label]) => <Link key={path} to={path} onClick={onNavigate}
        className="app__nav-link" aria-current={activePath === path ? 'page' : undefined}>{label}</Link>)}
    </div>)}
  </nav>;
}

function Brand({ onNavigate }: { onNavigate?: () => void }) {
  return <Link to="/" className="app__brand" onClick={onNavigate}>
    <span aria-hidden="true" className="brand-mark">X</span>XUI <span className="brand-name">管理中心</span>
  </Link>;
}

export function AppShell() {
  const { pathname } = useLocation();
  const node = useMatch('/nodes/:nodeId/:tool');
  const activePath = node ? '/nodes' : pathname.replace(/\/$/, '') || '/';
  const group = groups.find(item => item.links.some(([path]) => path === activePath));
  const page = group?.links.find(([path]) => path === activePath)?.[1] ?? '页面未找到';
  const [drawerOpen, setDrawerOpen] = useState(false);
  const drawer = useRef<HTMLDialogElement>(null);
  const closeButton = useRef<HTMLButtonElement>(null);
  const main = useRef<HTMLElement>(null);
  useEffect(() => { document.title = page + ' · XUI 管理中心'; }, [page]);
  useEffect(() => {
    const mobile = window.matchMedia('(max-width: 820px)');
    function closeOnDesktop(event: MediaQueryListEvent) {
      if (!event.matches && drawer.current?.open) drawer.current.close();
    }
    mobile.addEventListener('change', closeOnDesktop);
    return () => mobile.removeEventListener('change', closeOnDesktop);
  }, []);

  function closeDrawer() {
    drawer.current?.close();
  }
  function navigateFromDrawer() {
    closeDrawer();
    main.current?.focus();
  }

  return (
    <ApiProvider>
      <div className="app">
        <a className="skip-link" href="#main-content">跳到主要内容</a>
        <aside className="app__sidebar">
          <div className="brand-row">
            <Brand />
            <button type="button" className="menu-toggle" aria-expanded={drawerOpen} aria-controls="primary-nav-drawer" onClick={() => {
              drawer.current?.showModal();
              setDrawerOpen(true);
              closeButton.current?.focus();
            }}>打开菜单</button>
          </div>
          <Navigation activePath={activePath} />
        </aside>
        <dialog ref={drawer} id="primary-nav-drawer" className="app__drawer" aria-label="导航菜单" onClose={() => setDrawerOpen(false)}>
          <div className="drawer-header">
            <Brand onNavigate={navigateFromDrawer} />
            <button ref={closeButton} type="button" className="drawer-close" onClick={closeDrawer}>关闭菜单</button>
          </div>
          <Navigation activePath={activePath} onNavigate={navigateFromDrawer} />
        </dialog>
        <main id="main-content" className="app__main" tabIndex={-1} ref={main}>
          <div className="breadcrumb">{group?.name ?? '管理中心'}<span aria-hidden="true"> / </span>{page}{node && ' / 节点工作区'}</div>
          <Outlet />
        </main>
      </div>
    </ApiProvider>
  );
}
