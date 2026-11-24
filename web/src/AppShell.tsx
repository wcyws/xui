// SPDX-License-Identifier: GPL-3.0-only
// Sidebar route selection and left drawer adapted from MHSanaei/3x-ui
// frontend/src/layouts/AppSidebar.tsx (2730e4d), with XUI routes and native controls.
// Inherited close-on-navigation adaptation also used 1Panel Sidebar/index.vue (e7ef357).
import { useEffect, useRef, useState } from 'react';
import { Link, Outlet, useLocation, useMatch } from 'react-router-dom';
import { ApiProvider } from './api';

const groups = [
  { name: '运行监控', links: [['/', '运行总览'], ['/tasks', '任务记录'], ['/statistics', '用量统计']] },
  { name: '节点管理', links: [['/nodes', '节点工作区'], ['/xray', 'Xray 配置'], ['/deployments', '部署应用']] },
  { name: '配置管理', links: [['/clients', '客户端'], ['/templates', '配置模板'], ['/export', '导出']] },
  { name: '系统运维', links: [['/certificates', '证书管理'], ['/system', '系统维护']] },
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
  const node = useMatch('/nodes/:nodeId/xray');
  const activePath = node ? '/xray' : pathname.replace(/\/$/, '') || '/';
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
          <div className="breadcrumb">{group?.name ?? '管理中心'}<span aria-hidden="true"> / </span>{page}{node && <> · 节点 {node.params.nodeId}</>}</div>
          <Outlet />
        </main>
      </div>
    </ApiProvider>
  );
}
