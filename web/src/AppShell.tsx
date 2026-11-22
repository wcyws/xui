import { useEffect, useRef, useState } from 'react';
import { Link, Outlet, useLocation, useMatch } from 'react-router-dom';
import { ApiProvider } from './api';

// Route-derived selection and mobile close-on-navigation adapted from 3x-ui
// AppSidebar.tsx (2730e4d) and 1Panel Sidebar/index.vue (e7ef357), both GPL-3.0.
const groups = [
  { name: '运行监控', links: [['/', '运行总览'], ['/tasks', '任务记录'], ['/statistics', '用量统计']] },
  { name: '节点管理', links: [['/nodes', '节点工作区'], ['/xray', 'Xray 配置'], ['/deployments', '部署应用']] },
  { name: '配置管理', links: [['/clients', '客户端'], ['/templates', '配置模板'], ['/export', '导出']] },
  { name: '系统运维', links: [['/certificates', '证书管理'], ['/system', '系统维护']] },
];

export function AppShell() {
  const { pathname } = useLocation();
  const node = useMatch('/nodes/:nodeId/xray');
  const activePath = node ? '/xray' : pathname.replace(/\/$/, '') || '/';
  const group = groups.find(item => item.links.some(([path]) => path === activePath));
  const page = group?.links.find(([path]) => path === activePath)?.[1] ?? '页面未找到';
  const [open, setOpen] = useState(false);
  const menu = useRef<HTMLButtonElement>(null);
  const main = useRef<HTMLElement>(null);
  useEffect(() => { document.title = page + ' · XUI 管理中心'; }, [page]);
  function navigate() {
    setOpen(false);
    if (open) main.current?.focus();
  }
  return (
    <ApiProvider>
      <div className="app" onKeyDown={event => {
        if (event.key === 'Escape' && open) { setOpen(false); menu.current?.focus(); }
      }}>
        <a className="skip-link" href="#main-content">跳到主要内容</a>
        <aside className="app__sidebar">
          <div className="brand-row">
            <Link to="/" className="app__brand" onClick={navigate}><span aria-hidden="true" className="brand-mark">X</span>XUI <span className="brand-name">管理中心</span></Link>
            <button ref={menu} type="button" className="menu-toggle" aria-expanded={open} aria-controls="primary-nav" onClick={() => setOpen(!open)}>{open ? '关闭菜单' : '打开菜单'}</button>
          </div>
          <nav id="primary-nav" className={'app__nav' + (open ? ' is-open' : '')} aria-label="主导航">
            {groups.map(group => <div className="nav-group" key={group.name}>
              <h2>{group.name}</h2>
              {group.links.map(([path, label]) => <Link key={path} to={path} onClick={navigate}
                className="app__nav-link" aria-current={activePath === path ? 'page' : undefined}>{label}</Link>)}
            </div>)}
          </nav>
        </aside>
        <main id="main-content" className="app__main" tabIndex={-1} ref={main}>
          <div className="breadcrumb">{group?.name ?? '管理中心'}<span aria-hidden="true"> / </span>{page}{node && <> · 节点 {node.params.nodeId}</>}</div>
          <Outlet />
        </main>
      </div>
    </ApiProvider>
  );
}
