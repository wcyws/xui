import assert from 'node:assert/strict';
import { fileURLToPath } from 'node:url';
import React from 'react';
import { renderToStaticMarkup } from 'react-dom/server';
import TestRenderer from 'react-test-renderer';
import { createServer } from 'vite';

const vite = await createServer({
  root: fileURLToPath(new URL('..', import.meta.url)),
  server: { middlewareMode: true },
  appType: 'custom',
});

try {
  const { ApiProvider } = await vite.ssrLoadModule('/src/api/context.tsx');
  const { SystemPage, SystemPageView } = await vite.ssrLoadModule(
    '/src/pages/SystemPage.tsx?component-test',
  );
  const node = {
    id: 'node/alpha',
    alias: 'Alpha',
    host: 'alpha.example',
    sshPort: 22,
    credentialId: 'credential-alpha',
    createdAt: '2026-08-31T01:02:03.000Z',
    updatedAt: '2026-08-31T01:02:03.000Z',
  };
  const kernels = [
    {
      name: 'linux-image-6.1.0-31-amd64',
      version: '6.1.0-31',
      architecture: 'amd64',
    },
    {
      name: 'linux-image-6.1.0-30-arm64',
      version: '6.1.0-30',
      architecture: 'arm64',
    },
  ];
  const readyNodes = { loading: false, error: null, data: [node] };
  const readyKernels = { loading: false, error: null, data: kernels };
  const onOperationChange = () => undefined;

  const readyMarkup = renderToStaticMarkup(
    React.createElement(SystemPageView, {
      nodes: readyNodes,
      kernels: readyKernels,
      nodeAccess: null,
      selectedNodeId: node.id,
      operation: 'kernel-install', onOperationChange,
      onNodeChange: () => undefined,
      onRefresh: () => undefined,
    }),
  );
  assert.match(readyMarkup, /<select[^>]+id="system-node"/);
  assert.match(readyMarkup, /刷新/);
  assert.match(readyMarkup, /<th>名称<\/th>/);
  assert.match(readyMarkup, /<th>版本<\/th>/);
  assert.match(readyMarkup, /<th>架构<\/th>/);
  assert.ok(
    readyMarkup.indexOf('linux-image-6.1.0-31-amd64') <
      readyMarkup.indexOf('linux-image-6.1.0-30-arm64'),
  );
  assert.doesNotMatch(readyMarkup, /Install|Upgrade|Restart|Execute/);

  const emptyMarkup = renderToStaticMarkup(
    React.createElement(SystemPageView, {
      nodes: { loading: false, error: null, data: [] },
      kernels: { loading: false, error: null, data: null },
      nodeAccess: null,
      selectedNodeId: '',
      onOperationChange,
      onNodeChange: () => undefined,
      onRefresh: () => undefined,
    }),
  );
  assert.match(emptyMarkup, /尚未添加节点。/);
  assert.doesNotMatch(emptyMarkup, /system-node|Refresh|kernel-table/);

  const loadingMarkup = renderToStaticMarkup(
    React.createElement(SystemPageView, {
      nodes: readyNodes,
      kernels: { loading: true, error: null, data: null },
      nodeAccess: null,
      selectedNodeId: node.id,
      operation: 'kernel-install', onOperationChange,
      onNodeChange: () => undefined,
      onRefresh: () => undefined,
    }),
  );
  assert.match(loadingMarkup, /正在读取可用内核…/);

  const errorMarkup = renderToStaticMarkup(
    React.createElement(SystemPageView, {
      nodes: readyNodes,
      nodeAccess: null,
      kernels: {
        loading: false,
        data: null,
        error: {
          phase: 'fetch',
          cause: 'backend_error',
          message: 'kernel list failed',
          code: 'KERNEL_LIST_FAILED',
          requestId: 'request-kernel-error',
          details: { source: 'apt' },
        },
      },
      selectedNodeId: node.id,
      operation: 'kernel-install', onOperationChange,
      onNodeChange: () => undefined,
      onRefresh: () => undefined,
    }),
  );
  assert.match(errorMarkup, /可用内核读取失败/);
  assert.match(errorMarkup, /kernel list failed/);

  let kernelCalls = 0;
  const client = {
    listCommandTemplates: async () => ({ ok: true, value: [] }),
    kind: 'rest',
    listCommandPresets: async () => ({ ok: true, value: [] }),
    getKernelDefault: async () => ({ ok: false, error: { phase: 'fetch', cause: 'unavailable', message: 'GRUB unavailable in this fixture' } }),
    getDashboardSummary: async () => ({ ok: true, value: {} }),
    listNodes: async () => ({ ok: true, value: [node] }),
    getPasswordPolicy: async () => ({ ok: true, value: { workspace: true, original: null, latest: null, can_continue: false } }),
    listAvailableKernels: async () => {
      kernelCalls += 1;
      return { ok: true, value: kernels };
    },
    getNode: async () => ({ ok: false, error: { phase: 'unknown', cause: 'unknown', message: 'unused' } }),
    getXrayConfig: async () => ({ ok: false, error: { phase: 'unknown', cause: 'unknown', message: 'unused' } }),
    listTasks: async () => ({ ok: true, value: [] }),
    getTask: async () => ({ ok: false, error: { phase: 'unknown', cause: 'unknown', message: 'unused' } }),
    watchTask: () => () => undefined,
  };
  const { act } = TestRenderer;
  const findButton = (page, name) => page.root.findAllByType('button').find(b => b.children.join('') === name);
  const requests = [];
  let finishPost;
  const liveClient = { ...client, runAptUpdate: (id) => { requests.push(id); return new Promise((r) => { finishPost = r; }); } };
  let renderer;
  await act(async () => { renderer = TestRenderer.create(React.createElement(ApiProvider, { client: liveClient }, React.createElement(SystemPage))); });
  assert.equal(kernelCalls, 0);
  const select = () => renderer.root.findByProps({ id: 'system-node' });
  await act(async () => { select().props.onChange({ target: { value: node.id } }); });
  assert.equal(kernelCalls, 0, 'Choosing a machine alone does not read the kernel tools');
  const open = async (name) => {
    if (!findButton(renderer, name)) await act(async () => findButton(renderer, '返回运维事项').props.onClick());
    await act(async () => findButton(renderer, name).props.onClick());
  };
  await open('刷新软件包索引');
  const aptButton = () => findButton(renderer, '刷新 apt 索引');
  await act(async () => { aptButton().props.onClick(); aptButton().props.onClick(); });
  assert.deepEqual(requests, [node.id]);
  await act(async () => { select().props.onChange({ target: { value: '' } }); });
  const lateAptTask = { id: 'late', kind: 'node.apt.update', node_id: node.id, status: 'queued' };
  await act(async () => { finishPost({ ok: true, value: lateAptTask }); });
  const hasAptAcceptance = page => page.findAllByType('p').some(p =>
    p.children.join('').startsWith('任务已接受：'),
  );
  const hasAptTaskLink = (page, taskId) => {
    const href = `/tasks?task_id=${encodeURIComponent(taskId)}`;
    return page.findAllByType('a').some(a => a.props.href === href);
  };
  assert.equal(hasAptAcceptance(renderer.root), false, 'Late apt result rendered an acceptance message');
  assert.equal(hasAptTaskLink(renderer.root, lateAptTask.id), false, 'Late apt result exposed a navigable Task link');

  let acceptedView;
  await act(async () => {
    acceptedView = TestRenderer.create(React.createElement(SystemPageView, {
      nodes: readyNodes,
      kernels: readyKernels,
      selectedNodeId: node.id,
      operation: 'apt', onOperationChange,
      onNodeChange: () => undefined,
      onRefresh: () => undefined,
      apt: { pending: false, error: null, task: lateAptTask, onStart: () => undefined },
    }));
  });
  assert.equal(hasAptAcceptance(acceptedView.root), true, 'Accepted apt result renders its message');
  assert.equal(hasAptTaskLink(acceptedView.root, lateAptTask.id), true, 'Accepted apt result links to its original Task');
  await act(async () => { acceptedView.unmount(); });

  await act(async () => { select().props.onChange({ target: { value: node.id } }); });
  await act(async () => { aptButton().props.onClick(); });
  assert.deepEqual(requests, [node.id, node.id]);
  let newNodeReads = 0;
  const newClient = { ...liveClient, listNodes: () => {
    newNodeReads += 1;
    return new Promise(() => {});
  } };
  await act(async () => { renderer.update(React.createElement(ApiProvider, { client: newClient }, React.createElement(SystemPage))); });
  assert.equal(newNodeReads, 1);
  const aptStartControl = () => renderer.root.findAllByType('h2')
    .find(heading => heading.children.join('') === '刷新 apt 索引')
    ?.parent.findAllByType('button')[0];
  assert.equal(renderer.root.findAllByProps({ id: 'system-node' }).length, 0);
  assert.equal(aptStartControl(), undefined, 'Apt has no start control while the new Node list is pending');
  assert.deepEqual(requests, [node.id, node.id]);
  const oldSourceTask = { id: 'old-source', kind: 'node.apt.update', node_id: node.id, status: 'queued' };
  await act(async () => { finishPost({ ok: true, value: oldSourceTask }); });
  assert.equal(hasAptAcceptance(renderer.root), false, 'Old source rendered an apt acceptance message');
  assert.equal(hasAptTaskLink(renderer.root, oldSourceTask.id), false, 'Old source exposed its apt Task link');
  assert.equal(aptStartControl(), undefined, 'Settling the old request cannot enable apt without a current Node');
  assert.deepEqual(requests, [node.id, node.id]);
  await act(async () => { renderer.unmount(); });

  // Installation confirmation belongs to the current Node/source/list selection.
  const installs=[]; let resolveInstall; let resolveList;
  const installClient={...client, listNodes:async()=>({ok:true,value:[node,{...node,id:'node/beta',alias:'Beta'}]}), installKernel:(id,pkg)=>{installs.push({id,pkg});return new Promise(r=>{resolveInstall=r})}, runAptUpdate:(id)=>{requests.push(id);return Promise.resolve({ok:true,value:{node_id:id,kind:'node.apt.update',status:'queued',id:'apt'}})}};
  await act(async()=>{renderer=TestRenderer.create(React.createElement(ApiProvider,{client:installClient},React.createElement(SystemPage)))});
  const button=(name)=>renderer.root.findAllByType('button').find(b=>b.children.join('')===name);
  await act(async()=>{select().props.onChange({target:{value:node.id}})});
  await open('安装内核');
  await act(async()=>{button('选择内核').props.onClick();button('核对安装影响')?.props.onClick()});
  await act(async()=>{button('核对安装影响').props.onClick()});
  assert.match(JSON.stringify(renderer.toJSON()),/initramfs.*hooks/);
  await act(async()=>{button('取消').props.onClick()});assert.equal(installs.length,0);
  await act(async()=>{button('核对安装影响').props.onClick()});
  const installConfirm = button('确认安装').props.onClick;
  await act(async () => { button('返回运维事项').props.onClick(); installConfirm(); });
  await open('安装内核');
  assert.equal(button('确认安装'), undefined);
  await act(async () => { await installConfirm(); });
  assert.equal(installs.length, 0);
  if (!button('核对安装影响')) await act(async()=>{button('选择内核').props.onClick()});
  await act(async()=>{button('核对安装影响').props.onClick()});
  await act(async()=>{button('确认安装').props.onClick();button('确认安装').props.onClick()});
  assert.deepEqual(installs,[{id:node.id,pkg:kernels[0]}]);assert.equal(renderer.root.findAllByType('button').filter(b=>b.children.join('')==='正在提交…').every(b=>b.props.disabled),true);
  await act(async()=>{select().props.onChange({target:{value:'node/beta'}});select().props.onChange({target:{value:node.id}})});
  await act(async()=>{resolveInstall({ok:true,value:{id:'old-install',node_id:node.id,kind:'node.kernel.install',status:'queued'}})});
  assert.doesNotMatch(JSON.stringify(renderer.toJSON()),/old-install/);
  await act(async()=>{button('选择内核').props.onClick()});await act(async()=>{button('核对安装影响').props.onClick()});
  await act(async()=>{button('刷新').props.onClick()});assert.equal(button('确认安装'),undefined);
  await act(async()=>{button('选择内核').props.onClick()});await act(async()=>{button('核对安装影响').props.onClick()});
  const sourceB={...installClient,listAvailableKernels:()=>new Promise(r=>{resolveList=r})};
  await act(async()=>{renderer.update(React.createElement(ApiProvider,{client:sourceB},React.createElement(SystemPage)))});
  assert.equal(button('确认安装'),undefined);
  await act(async()=>{select().props.onChange({target:{value:node.id}})});
  assert.equal(button('选择内核'),undefined);
  await act(async()=>{resolveList({ok:false,error:{phase:'fetch',cause:'unknown',message:'actual list failed'}})});
  assert.equal(button('选择内核'),undefined);assert.equal(button('确认安装'),undefined);
  await act(async()=>{renderer.unmount()});

  // A default confirmation freezes one real state, shares the page POST lock
  // and rejects late results after refresh, Node ABA or source changes.
  const top = { entry_id: 'gnulinux-advanced-uuid>gnulinux-6.12.107-advanced-uuid', title: 'Advanced>Debian 107', release: '6.12.107', package: kernels[0] };
  const older = { ...top, entry_id: 'gnulinux-advanced-uuid>gnulinux-6.12.94-advanced-uuid', title: 'Advanced>Debian 94', release: '6.12.94' };
  const defaultState = id => ({ node_id: id, status: 'ready', snapshot: 'a'.repeat(64), installed: [{ ...kernels[0], status: 'installed', release: top.release }], entries: [top, older], default: { selector: '0', entry_id: 'gnulinux-simple-uuid', title: 'Debian', release: top.release, mode: 'fixed' }, next_entry: { selector: 'gnulinux-simple-uuid', entry_id: 'gnulinux-simple-uuid', title: 'Debian', release: top.release, mode: 'once' }, prev_saved_entry: 'gnulinux-simple-uuid', save_default: true, observed_at: '2026-10-12T00:00:00Z' });
  const defaults=[]; const reads=[]; let resolveDefault;
  const defaultClient={...installClient,getKernelDefault:async id=>{reads.push(id);return {ok:true,value:defaultState(id)}},setDefaultKernel:(id,selection)=>{defaults.push({id,selection});return new Promise(resolve=>{resolveDefault=resolve})}};
  await act(async()=>{renderer=TestRenderer.create(React.createElement(ApiProvider,{client:defaultClient},React.createElement(SystemPage)))});
  assert.deepEqual(reads,[]);
  await act(async()=>{select().props.onChange({target:{value:node.id}})});
  assert.deepEqual(reads, []);
  await open('默认启动内核');
  assert.deepEqual(reads,[node.id]);
  const chooseDefault=()=>renderer.root.findAllByType('button').filter(b=>['选择默认项','已选择默认项'].includes(b.children.join('')))[1].props.onClick();
  const reviewDefault=async()=>{await act(async()=>chooseDefault());await act(async()=>button('核对默认启动影响').props.onClick())};
  const dialogText=element=>element.children.map(child=>typeof child==='string'?child:dialogText(child)).join('');
  const assertDefaultDialog=state=>{
    const dialog=renderer.root.findByProps({role:'dialog','aria-label':'确认默认内核'});
    const currentText=dialogText(dialog.findByProps({'data-default-observation':'current'}));
    assert.ok(currentText.includes(state.default.title));assert.ok(currentText.includes('镜像 '+state.default.release));
    assert.ok(currentText.includes('来源：'+state.default.mode+'（'+(state.default.mode==='saved'?'saved_entry 记忆默认':'固定默认')+'）'));
    assert.ok(currentText.includes('选择器： '+state.default.selector));assert.ok(currentText.includes('ID： '+state.default.entry_id));
    const nextText=dialogText(dialog.findByProps({'data-default-observation':'next'}));
    assert.ok(nextText.includes(state.next_entry.title));assert.ok(nextText.includes('镜像 '+state.next_entry.release));
    assert.ok(nextText.includes('选择器： '+state.next_entry.selector));assert.ok(nextText.includes('ID： '+state.next_entry.entry_id));
    assert.ok(dialogText(dialog.findByProps({'data-default-observation':'prev'})).includes('此前保存的启动项：'+state.prev_saved_entry));
  };
  await reviewDefault();assertDefaultDialog(defaultState(node.id));
  await act(async()=>button('取消').props.onClick());assert.equal(defaults.length,0);
  await act(async()=>button('核对默认启动影响').props.onClick());
  await act(async()=>{button('确认设置默认内核').props.onClick();button('确认设置默认内核').props.onClick()});
  assert.deepEqual(defaults,[{id:node.id,selection:{entry_id:older.entry_id,snapshot:'a'.repeat(64)}}]);
  assert.equal(button('刷新').props.disabled,undefined);
  await act(async()=>{select().props.onChange({target:{value:'node/beta'}});select().props.onChange({target:{value:node.id}})});
  await act(async()=>resolveDefault({ok:true,value:{id:'late-default',node_id:node.id,kind:'node.kernel.default',status:'queued'}}));
  assert.doesNotMatch(JSON.stringify(renderer.toJSON()),/late-default/);
  await reviewDefault();await act(async()=>button('刷新').props.onClick());assert.equal(button('确认设置默认内核'),undefined);
  await reviewDefault();await act(async()=>{button('确认设置默认内核').props.onClick();});
  assert.equal(defaults.length,2);
  await act(async()=>resolveDefault({ok:true,value:{id:'accepted-default',node_id:node.id,kind:'node.kernel.default',status:'queued'}}));
  assert.match(JSON.stringify(renderer.toJSON()),/tasks\?task_id=accepted-default/);
  await reviewDefault();
  const savedState=id=>({...defaultState(id),default:{...defaultState(id).default,selector:'gnulinux-simple-uuid',mode:'saved'}});
  const savedDefault={...defaultClient,getKernelDefault:async id=>({ok:true,value:savedState(id)})};
  await act(async()=>renderer.update(React.createElement(ApiProvider,{client:savedDefault},React.createElement(SystemPage))));
  await act(async()=>select().props.onChange({target:{value:node.id}}));
  await reviewDefault();assertDefaultDialog(savedState(node.id));
  await act(async()=>button('取消').props.onClick());assert.equal(defaults.length,2);
  const unavailableDefault={...defaultClient,getKernelDefault:async id=>({ok:true,value:{...defaultState(id),status:'unsupported',reason:'custom_config_unsupported',snapshot:null}})};
  await act(async()=>renderer.update(React.createElement(ApiProvider,{client:unavailableDefault},React.createElement(SystemPage))));
  assert.equal(button('确认设置默认内核'),undefined);
  await act(async()=>select().props.onChange({target:{value:node.id}}));
  assert.equal(button('选择默认项'),undefined);assert.match(JSON.stringify(renderer.toJSON()),/custom_config_unsupported/);
  await act(async()=>renderer.unmount());
  // Reboot confirmation binds the current persisted Node/source/generation,
  // keeps the original Task target, and shares every System mutation's lock.
  const reboots = []; let settleReboot;
  const rebootClient = { ...defaultClient, rebootNode: id => { reboots.push(id); return new Promise(resolve => { settleReboot = resolve; }); } };
  await act(async () => { renderer = TestRenderer.create(React.createElement(ApiProvider, { client: rebootClient }, React.createElement(SystemPage))); });
  assert.equal(button('核对重启影响'), undefined);
  await act(async () => select().props.onChange({ target: { value: node.id } }));
  await open('重启节点');
  await act(async () => button('核对重启影响').props.onClick());
  const rebootDialog = () => renderer.root.findByProps({ role: 'dialog', 'aria-label': '确认重启节点' });
  assert.match(dialogText(rebootDialog()), /node\/alpha/);
  assert.match(dialogText(rebootDialog()), /短暂中断/);
  assert.match(dialogText(rebootDialog()), /既有启动安排/);
  assert.match(dialogText(rebootDialog()), /未知/);
  await act(async () => button('取消').props.onClick());
  assert.deepEqual(reboots, []);
  await act(async () => button('核对重启影响').props.onClick());
  const staleConfirmation = button('确认重启节点').props.onClick;
  await act(async () => button('刷新').props.onClick());
  assert.equal(button('确认重启节点'), undefined);
  await act(async () => staleConfirmation());
  assert.deepEqual(reboots, []);
  await act(async () => button('核对重启影响').props.onClick());
  await act(async () => { button('确认重启节点').props.onClick(); button('确认重启节点').props.onClick(); });
  assert.deepEqual(reboots, [node.id]);
  assert.equal(button('核对默认启动影响'), undefined);
  assert.equal(button('选择内核'), undefined);
  assert.equal(renderer.root.findAllByType('button').filter(b => b.children.join('') === '正在提交…').every(b => b.props.disabled), true);
  await act(async () => settleReboot({ ok: true, value: { id: 'accepted-reboot', node_id: node.id, kind: 'node.reboot', status: 'queued' } }));
  assert.match(JSON.stringify(renderer.toJSON()), /tasks\?task_id=accepted-reboot/);
  await act(async () => button('核对重启影响').props.onClick());
  await act(async () => { button('确认重启节点').props.onClick(); });
  await act(async () => { select().props.onChange({ target: { value: 'node/beta' } }); select().props.onChange({ target: { value: node.id } }); });
  assert.equal(button('核对重启影响').props.disabled, true);
  await act(async () => settleReboot({ ok: true, value: { id: 'late-reboot-aba', node_id: node.id, kind: 'node.reboot', status: 'queued' } }));
  assert.doesNotMatch(JSON.stringify(renderer.toJSON()), /late-reboot-aba/);
  await act(async () => button('核对重启影响').props.onClick());
  await act(async () => { button('确认重启节点').props.onClick(); });
  await act(async () => button('刷新').props.onClick());
  await act(async () => settleReboot({ ok: false, error: { phase: 'network', cause: 'unreachable', message: 'stale response' } }));
  assert.doesNotMatch(JSON.stringify(renderer.toJSON()), /stale response/);
  await act(async () => button('核对重启影响').props.onClick());
  await act(async () => { button('确认重启节点').props.onClick(); });
  await act(async () => renderer.update(React.createElement(ApiProvider, { client: { ...rebootClient } }, React.createElement(SystemPage))));
  assert.equal(button('确认重启节点'), undefined);
  await act(async () => settleReboot({ ok: true, value: { id: 'late-reboot-source', node_id: node.id, kind: 'node.reboot', status: 'queued' } }));
  assert.doesNotMatch(JSON.stringify(renderer.toJSON()), /late-reboot-source/);
  await act(async () => select().props.onChange({ target: { value: node.id } }));
  await act(async () => button('核对重启影响').props.onClick());
  await act(async () => { button('确认重启节点').props.onClick(); });
  await act(async () => renderer.unmount());
  await act(async () => settleReboot({ ok: true, value: { id: 'after-unmount', node_id: node.id, kind: 'node.reboot', status: 'queued' } }));
  assert.equal(reboots.length, 5);
  const upgrades = []; let settleUpgrade;
  const upgradeClient = { ...defaultClient, runSystemUpgrade: (id, mode) => { upgrades.push({ id, mode }); return new Promise(resolve => { settleUpgrade = resolve; }); } };
  await act(async () => { renderer = TestRenderer.create(React.createElement(ApiProvider, { client: upgradeClient }, React.createElement(SystemPage))); });
  await act(async () => select().props.onChange({ target: { value: node.id } }));
  await open('系统包升级');
  const modeSelect = () => renderer.root.findByProps({ id: 'system-upgrade-mode' });
  assert.equal(modeSelect().props.value, ''); assert.equal(button('核对升级影响').props.disabled, true);
  await act(async () => modeSelect().props.onChange({ target: { value: 'upgrade' } }));
  await act(async () => button('核对升级影响').props.onClick());
  const upgradeDialog = () => renderer.root.findByProps({ role: 'dialog', 'aria-label': '确认升级系统包' });
  assert.match(dialogText(upgradeDialog()), /node\/alpha/); assert.match(dialogText(upgradeDialog()), /alpha.example:22/);
  assert.match(dialogText(upgradeDialog()), /不新增或移除包/); assert.match(dialogText(upgradeDialog()), /部分包/);
  await act(async () => button('取消').props.onClick()); assert.deepEqual(upgrades, []);
  await act(async () => button('核对升级影响').props.onClick());
  const staleUpgrade = button('确认升级系统包').props.onClick;
  await act(async () => modeSelect().props.onChange({ target: { value: 'dist-upgrade' } }));
  await act(async () => staleUpgrade()); assert.deepEqual(upgrades, []);
  await act(async () => button('核对升级影响').props.onClick()); assert.match(dialogText(upgradeDialog()), /可能安装新依赖或移除包/);
  await act(async () => { button('确认升级系统包').props.onClick(); button('确认升级系统包').props.onClick(); });
  assert.deepEqual(upgrades, [{ id: node.id, mode: 'dist-upgrade' }]); assert.equal(modeSelect().props.disabled, true); assert.equal(button('核对重启影响'), undefined);
  await act(async () => { select().props.onChange({ target: { value: 'node/beta' } }); select().props.onChange({ target: { value: node.id } }); });
  assert.equal(button('核对升级影响').props.disabled, true);
  await act(async () => settleUpgrade({ ok: true, value: { id: 'late-upgrade', kind: 'node.system.upgrade', node_id: node.id, status: 'queued' } }));
  assert.doesNotMatch(JSON.stringify(renderer.toJSON()), /late-upgrade/);
  await act(async () => modeSelect().props.onChange({ target: { value: 'upgrade' } }));
  await act(async () => button('核对升级影响').props.onClick());
  await act(async () => { button('确认升级系统包').props.onClick(); });
  await act(async () => settleUpgrade({ ok: true, value: { id: 'accepted-upgrade', kind: 'node.system.upgrade', node_id: node.id, status: 'queued' } }));
  assert.match(JSON.stringify(renderer.toJSON()), /tasks\?task_id=accepted-upgrade/);
  await act(async () => button('核对升级影响').props.onClick());
  const preRefresh = button('确认升级系统包').props.onClick;
  await act(async () => button('刷新').props.onClick()); await act(async () => preRefresh()); assert.equal(upgrades.length, 2);
  await act(async () => renderer.unmount());
  const commands = []; let settleCommand;
  const preset = { id: 'existing-preset', name: '已保存', command: "  printf '%s' '引号'\r\n\tprintf last  ",
    created_at: node.createdAt, updated_at: node.updatedAt };
  const commandClient = { ...upgradeClient, listCommandPresets: async () => ({ ok: true, value: [preset] }), runCustomCommand: (id, command) => { commands.push({ id, command }); return new Promise(resolve => { settleCommand = resolve; }); } };
  await act(async () => { renderer = TestRenderer.create(React.createElement(ApiProvider, { client: commandClient }, React.createElement(SystemPage))); });
  await open('自存命令');
  const choosePreset = () => renderer.root.findByProps({ type: 'radio', name: 'command-preset' }).props.onChange();
  await act(async () => choosePreset());
  assert.equal(button('载入编辑框').props.disabled, true);
  await act(async () => select().props.onChange({ target: { value: node.id } }));
  const textarea = () => renderer.root.findByProps({ id: 'custom-command-text' });
  assert.equal(textarea().props.value, ''); assert.equal(button('核对命令与影响').props.disabled, true);
  const commandPanel = () => renderer.root.findByProps({ className: 'panel custom-command' });
  assert.match(dialogText(commandPanel()), /Alpha · alpha\.example:22/);
  assert.ok(!dialogText(commandPanel()).includes(node.id));
  assert.equal(button('载入编辑框').props.disabled, false);
  await act(async () => button('载入编辑框').props.onClick());
  assert.equal(textarea().props.value, preset.command);
  await act(async () => button('核对命令与影响').props.onClick());
  const beforeSameLoad = button('确认执行命令').props.onClick;
  await act(async () => {
    button('载入编辑框').props.onClick();
    beforeSameLoad();
  });
  assert.equal(textarea().props.value, preset.command);
  assert.equal(button('确认执行命令'), undefined);
  assert.deepEqual(commands, []);

  const command = "  printf '%s' '<ordinary> | quote'\n echo err >&2  ";
  await act(async () => textarea().props.onChange({ target: { value: command } }));
  await act(async () => button('核对命令与影响').props.onClick());
  const commandDialog = () => renderer.root.findByProps({ role: 'dialog', 'aria-label': '确认执行命令' });
  assert.equal(commandDialog().findByType('pre').children.join(''), command);
  assert.match(dialogText(commandDialog()), /Alpha · alpha\.example:22/);
  const targetDetails = commandDialog().findByType('details');
  assert.equal(targetDetails.props.open, undefined);
  assert.equal(dialogText(targetDetails.findByType('summary')), '查看完整节点 ID');
  assert.equal(dialogText(targetDetails.findByType('code')), node.id);
  let staleCommand = button('确认执行命令').props.onClick;
  await act(async () => button('取消').props.onClick()); await act(async () => staleCommand()); assert.deepEqual(commands, []);
  await act(async () => button('核对命令与影响').props.onClick()); staleCommand = button('确认执行命令').props.onClick;
  await act(async () => { textarea().props.onChange({ target: { value: 'changed' } }); textarea().props.onChange({ target: { value: command } }); });
  await act(async () => staleCommand()); assert.deepEqual(commands, []);
  await act(async () => button('核对命令与影响').props.onClick()); staleCommand = button('确认执行命令').props.onClick;
  await act(async () => button('刷新').props.onClick()); await act(async () => staleCommand()); assert.deepEqual(commands, []);
  await act(async () => textarea().props.onChange({ target: { value: command } }));
  await act(async () => button('核对命令与影响').props.onClick()); staleCommand = button('确认执行命令').props.onClick;
  await open('重启节点');
  await act(async () => button('核对重启影响').props.onClick()); await act(async () => staleCommand()); assert.deepEqual(commands, []);
  await act(async () => button('取消').props.onClick());
  await open('快捷命令与执行');
  await act(async () => choosePreset());
  await act(async () => button('核对命令与影响').props.onClick());
  const loadBeforeSubmit = button('载入编辑框').props.onClick;
  await act(async () => {
    button('确认执行命令').props.onClick();
    button('确认执行命令').props.onClick();
    loadBeforeSubmit();
  });
  assert.equal(button('载入编辑框').props.disabled, true);
  assert.equal(textarea().props.value, command);
  assert.deepEqual(commands, [{ id: node.id, command }]); assert.equal(textarea().props.disabled, true); assert.equal(button('核对重启影响'), undefined);
  await act(async () => settleCommand({ ok: true, value: { id: 'accepted-command', node_id: node.id, kind: 'node.custom.command', status: 'queued' } }));
  const commandLink = () => renderer.root.findByProps({ href: '/tasks?task_id=accepted-command' });
  assert.equal(dialogText(commandLink()), '查看原命令任务');
  await act(async () => select().props.onChange({ target: { value: 'node/beta' } }));
  assert.match(dialogText(commandPanel()), /Beta · alpha\.example:22/);
  const otherTargetReceipt = dialogText(commandLink().parent);
  assert.match(otherTargetReceipt, /命令任务已受理/);
  assert.doesNotMatch(otherTargetReceipt, /Beta|node\/alpha|node\.custom\.command|accepted-command/);
  await act(async () => select().props.onChange({ target: { value: node.id } }));
  await act(async () => textarea().props.onChange({ target: { value: command } }));
  await act(async () => button('核对命令与影响').props.onClick());
  await act(async () => { button('确认执行命令').props.onClick(); });
  await act(async () => { select().props.onChange({ target: { value: 'node/beta' } }); select().props.onChange({ target: { value: node.id } }); });
  await act(async () => settleCommand({ ok: true, value: { id: 'late-command-aba', node_id: node.id, kind: 'node.custom.command', status: 'queued' } }));
  assert.doesNotMatch(JSON.stringify(renderer.toJSON()), /late-command-aba/); assert.match(JSON.stringify(renderer.toJSON()), /accepted-command/);
  await act(async () => textarea().props.onChange({ target: { value: command } }));
  await act(async () => button('核对命令与影响').props.onClick()); staleCommand = button('确认执行命令').props.onClick;
  await act(async () => renderer.update(React.createElement(ApiProvider, { client: { ...commandClient } }, React.createElement(SystemPage))));
  await act(async () => renderer.update(React.createElement(ApiProvider, { client: commandClient }, React.createElement(SystemPage))));
  await act(async () => staleCommand()); assert.equal(commands.length, 2);
  await act(async () => select().props.onChange({ target: { value: node.id } }));
  await act(async () => textarea().props.onChange({ target: { value: command } }));
  await act(async () => button('核对命令与影响').props.onClick());
  await act(async () => { button('确认执行命令').props.onClick(); });
  const afterUnmountConfirm = button('正在提交…').props.onClick;
  await act(async () => renderer.unmount());
  await act(async () => afterUnmountConfirm());
  await act(async () => settleCommand({ ok: true, value: { id: 'unmounted-command', node_id: node.id, kind: 'node.custom.command', status: 'queued' } }));
  assert.equal(commands.length, 3);
  const tunings = []; let settleTuning;
  const tuningClient = { ...commandClient, applyNetworkTuning: (id, preset) => { tunings.push({ id, preset }); return new Promise(resolve => { settleTuning = resolve; }); } };
  const renderTuning = async (source = tuningClient) => act(async () => { renderer = TestRenderer.create(React.createElement(ApiProvider, { client: source }, React.createElement(SystemPage))); });
  await renderTuning();
  await act(async () => select().props.onChange({ target: { value: node.id } }));
  const presetSelect = () => renderer.root.findByProps({ id: 'network-tuning-preset' });
  await open('单机网络调优');
  const reviewTuning = async () => {
    if (!button('核对网络调优与影响')) await open('单机网络调优');
    await act(async () => presetSelect().props.onChange({ target: { value: 'bbr-fq-tfo' } }));
    await act(async () => button('核对网络调优与影响').props.onClick());
    return button('确认网络调优').props.onClick;
  };
  assert.equal(presetSelect().props.value, ''); assert.equal(button('核对网络调优与影响').props.disabled, true);
  let staleTuning = await reviewTuning();
  const tuningDialog = () => renderer.root.findByProps({ role: 'dialog', 'aria-label': '确认网络调优' });
  const tuningText = dialogText(tuningDialog());
  for (const text of ['node/alpha', 'alpha.example:22', 'net.core.default_qdisc = fq', 'net.ipv4.tcp_congestion_control = bbr', 'net.ipv4.tcp_fastopen = 3', '/etc/sysctl.d/99-xui-network-tuning.conf', '实际权限', '部分生效', '不保证重启后生效']) assert.ok(tuningText.includes(text), text);
  await act(async () => button('取消').props.onClick()); await act(async () => staleTuning()); assert.equal(tunings.length, 0);
  staleTuning = await reviewTuning();
  await act(async () => { presetSelect().props.onChange({ target: { value: '' } }); presetSelect().props.onChange({ target: { value: 'bbr-fq-tfo' } }); });
  await act(async () => staleTuning()); assert.equal(tunings.length, 0);
  staleTuning = await reviewTuning();
  await act(async () => button('刷新').props.onClick()); await act(async () => staleTuning()); assert.equal(tunings.length, 0);
  for (const otherReview of [
    async () => { await open('重启节点'); await act(async () => button('核对重启影响').props.onClick()); },
    async () => { await open('系统包升级'); await act(async () => modeSelect().props.onChange({ target: { value: 'upgrade' } })); await act(async () => button('核对升级影响').props.onClick()); },
    async () => { await open('快捷命令与执行'); await act(async () => textarea().props.onChange({ target: { value: command } })); await act(async () => button('核对命令与影响').props.onClick()); },
    async () => { await open('安装内核'); await act(async () => button('选择内核').props.onClick()); await act(async () => button('核对安装影响').props.onClick()); },
    async () => { await open('默认启动内核'); await act(async () => button('选择默认项').props.onClick()); await act(async () => button('核对默认启动影响').props.onClick()); },
  ]) {
    staleTuning = await reviewTuning(); await otherReview(); await act(async () => staleTuning()); assert.equal(tunings.length, 0);
  }
  for (const [prepare, name] of [
    [async () => { await open('安装内核'); await act(async () => button('选择内核').props.onClick()); await act(async () => button('核对安装影响').props.onClick()); }, '确认安装'],
    [async () => { await open('默认启动内核'); await act(async () => button('选择默认项').props.onClick()); await act(async () => button('核对默认启动影响').props.onClick()); }, '确认设置默认内核'],
    [async () => { await open('重启节点'); await act(async () => button('核对重启影响').props.onClick()); }, '确认重启节点'],
    [async () => { await open('系统包升级'); await act(async () => modeSelect().props.onChange({ target: { value: 'upgrade' } })); await act(async () => button('核对升级影响').props.onClick()); }, '确认升级系统包'],
    [async () => { await open('快捷命令与执行'); await act(async () => textarea().props.onChange({ target: { value: command } })); await act(async () => button('核对命令与影响').props.onClick()); }, '确认执行命令'],
  ]) {
    await prepare();
    const previousConfirm = button(name).props.onClick;
    const counts = [installs.length, defaults.length, reboots.length, upgrades.length, commands.length];
    await reviewTuning(); await act(async () => previousConfirm());
    assert.deepEqual([installs.length, defaults.length, reboots.length, upgrades.length, commands.length], counts, name);
  }
  await reviewTuning();
  await act(async () => { button('确认网络调优').props.onClick(); button('确认网络调优').props.onClick(); });
  assert.deepEqual(tunings, [{ id: node.id, preset: 'bbr-fq-tfo' }]);
  for (const name of ['核对命令与影响', '核对升级影响', '核对重启影响', '选择内核', '选择默认项']) assert.equal(button(name), undefined, name);
  assert.ok(renderer.root.findAllByType('button').filter(b => b.children.join('') === '正在提交…').every(b => b.props.disabled));
  assert.equal(presetSelect().props.disabled, true);
  await act(async () => settleTuning({ ok: true, value: { id: 'accepted-tuning', kind: 'node.network.tuning', node_id: node.id, status: 'queued' } }));
  assert.match(JSON.stringify(renderer.toJSON()), /tasks\?task_id=accepted-tuning/);
  for (const invalidate of [
    async () => act(async () => { select().props.onChange({ target: { value: 'node/beta' } }); select().props.onChange({ target: { value: node.id } }); }),
    async () => act(async () => button('刷新').props.onClick()),
    async () => { await act(async () => renderer.update(React.createElement(ApiProvider, { client: { ...tuningClient } }, React.createElement(SystemPage)))); await act(async () => renderer.update(React.createElement(ApiProvider, { client: tuningClient }, React.createElement(SystemPage)))); },
  ]) {
    await act(async () => select().props.onChange({ target: { value: node.id } })); await reviewTuning();
    await act(async () => { button('确认网络调优').props.onClick(); });
    const count = tunings.length;
    await invalidate(); await act(async () => settleTuning({ ok: true, value: { id: 'late-tuning-' + count, kind: 'node.network.tuning', node_id: node.id, status: 'queued' } }));
    assert.doesNotMatch(JSON.stringify(renderer.toJSON()), /late-tuning/); assert.equal(tunings.length, count);
  }
  await act(async () => select().props.onChange({ target: { value: node.id } })); await reviewTuning();
  await act(async () => { button('确认网络调优').props.onClick(); });
  const unmountedTuning = button('正在提交…').props.onClick;
  const count = tunings.length;
  await act(async () => renderer.unmount()); await act(async () => unmountedTuning());
  await act(async () => settleTuning({ ok: true, value: { id: 'unmounted-tuning', kind: 'node.network.tuning', node_id: node.id, status: 'queued' } }));
  assert.equal(tunings.length, count);
  // Prepare never reserves a POST. A cleanup review is tied to the exact
  // source/Node/list/input generation and shares the existing seven locks.
  const cleanupReads = [], cleanups = [];
  let settleRead, settleCleanup;
  const cleanupClient = { ...tuningClient,
    prepareProviderCleanup: (id, selection, signal) => { cleanupReads.push({ id, selection, signal }); return new Promise(resolve => { settleRead = resolve; }); },
    removeProviderBloat: (id, request) => { cleanups.push({ id, request }); return new Promise(resolve => { settleCleanup = resolve; }); },
  };
  const service = 'fixture@birch.service', packageID = { name: 'fixture-birch', architecture: 'all' };
  const readyCleanup = selection => ({ node_id: node.id, selection, status: 'ready', reasons: [], snapshot: 'b'.repeat(64),
    before: { complete: true, source: 'systemctl/dpkg-query', observed_at: node.createdAt, services: [], packages: [] },
    apt_actions: [{ action: 'remove', ...packageID, version: '3.1.0' }],
  });
  await act(async () => { renderer = TestRenderer.create(React.createElement(ApiProvider, { client: cleanupClient }, React.createElement(SystemPage))); });
  await act(async () => select().props.onChange({ target: { value: node.id } }));
  await open('组件清理');
  const cleanupServiceInput = () => renderer.root.findByProps({ id: 'provider-cleanup-services' });
  const cleanupPackageInput = () => renderer.root.findByProps({ id: 'provider-cleanup-packages' });
  const beginRead = async () => {
    if (!button('准备清理与读取影响')) await open('组件清理');
    await act(async () => { cleanupServiceInput().props.onChange({ target: { value: service } }); cleanupPackageInput().props.onChange({ target: { value: packageID.name + ':all' } }); });
    await act(async () => { button('准备清理与读取影响').props.onClick(); });
    return { settle: settleRead, read: cleanupReads.at(-1) };
  };
  const prepareCleanup = async () => { const r = await beginRead(); await act(async () => r.settle({ ok: true, value: readyCleanup(r.read.selection) })); };
  const reviewCleanup = async () => { await prepareCleanup(); await act(async () => button('核对清理与影响').props.onClick()); return button('确认停止与卸载').props.onClick; };
  let read = await beginRead();
  assert.equal(cleanupServiceInput().props.disabled, false, 'read GET must not hold the POST lock');
  assert.equal(read.read.signal.aborted, false);
  await act(async () => { cleanupServiceInput().props.onChange({ target: { value: 'other.service' } }); cleanupServiceInput().props.onChange({ target: { value: service } }); });
  assert.equal(read.read.signal.aborted, true);
  await act(async () => read.settle({ ok: true, value: readyCleanup(read.read.selection) }));
  assert.equal(button('核对清理与影响'), undefined, 'input ABA must not revive late plan');
  for (const invalidate of [
    async () => act(async () => { select().props.onChange({ target: { value: 'node/beta' } }); select().props.onChange({ target: { value: node.id } }); }),
    async () => act(async () => button('刷新').props.onClick()),
    async () => { await act(async () => renderer.update(React.createElement(ApiProvider, { client: { ...cleanupClient } }, React.createElement(SystemPage)))); await act(async () => renderer.update(React.createElement(ApiProvider, { client: cleanupClient }, React.createElement(SystemPage)))); },
  ]) {
    await act(async () => select().props.onChange({ target: { value: node.id } }));
    read = await beginRead(); await invalidate();
    await act(async () => read.settle({ ok: true, value: readyCleanup(read.read.selection) }));
    assert.equal(button('核对清理与影响'), undefined);
    assert.equal(read.read.signal.aborted, true);
  }
  await act(async () => select().props.onChange({ target: { value: node.id } }));
  let staleCleanup = await reviewCleanup();
  const cleanupDialog = renderer.root.findByProps({ role: 'dialog', 'aria-label': '确认停止与卸载' });
  for (const text of [node.id, node.alias, 'alpha.example:22', service, packageID.name, '3.1.0', '实际权限', 'root', '保留配置', '不禁止自启', 'dpkg 前拒绝', '未知']) assert.ok(dialogText(cleanupDialog).includes(text), text);
  await act(async () => button('取消').props.onClick()); await act(async () => staleCleanup()); assert.equal(cleanups.length, 0);
  staleCleanup = await reviewCleanup(); await prepareCleanup(); await act(async () => staleCleanup()); assert.equal(cleanups.length, 0, 'reprepare invalidates captured confirmation');
  for (const otherReview of [
    async () => { await open('重启节点'); await act(async () => button('核对重启影响').props.onClick()); },
    async () => { await open('系统包升级'); await act(async () => modeSelect().props.onChange({ target: { value: 'upgrade' } })); await act(async () => button('核对升级影响').props.onClick()); },
    async () => { await open('快捷命令与执行'); await act(async () => textarea().props.onChange({ target: { value: command } })); await act(async () => button('核对命令与影响').props.onClick()); },
    async () => { await open('单机网络调优'); await act(async () => presetSelect().props.onChange({ target: { value: 'bbr-fq-tfo' } })); await act(async () => button('核对网络调优与影响').props.onClick()); },
    async () => { await open('安装内核'); await act(async () => button('选择内核').props.onClick()); await act(async () => button('核对安装影响').props.onClick()); },
    async () => { await open('默认启动内核'); await act(async () => button('选择默认项').props.onClick()); await act(async () => button('核对默认启动影响').props.onClick()); },
  ]) {
    staleCleanup = await reviewCleanup(); await otherReview(); await act(async () => staleCleanup()); assert.equal(cleanups.length, 0);
  }
  await reviewCleanup();
  const noOtherWrites = [installs.length, defaults.length, reboots.length, upgrades.length, commands.length, tunings.length, requests.length];
  await act(async () => { button('确认停止与卸载').props.onClick(); button('确认停止与卸载').props.onClick(); });
  assert.deepEqual(cleanups, [{ id: node.id, request: { services: [service], packages: [packageID], snapshot: 'b'.repeat(64) } }]);
  assert.deepEqual([installs.length, defaults.length, reboots.length, upgrades.length, commands.length, tunings.length, requests.length], noOtherWrites);
  assert.ok(renderer.root.findAllByType('button').filter(b => b.children.join('') === '正在提交…').every(b => b.props.disabled));
  for (const name of ['核对命令与影响', '核对升级影响', '核对重启影响', '核对网络调优与影响', '选择内核', '选择默认项']) assert.equal(button(name), undefined, name);
  assert.equal(cleanupServiceInput().props.disabled, true); assert.equal(cleanupPackageInput().props.disabled, true);
  await act(async () => settleCleanup({ ok: true, value: { id: 'accepted-cleanup', node_id: node.id, kind: 'node.provider.cleanup', status: 'queued' } }));
  assert.match(JSON.stringify(renderer.toJSON()), /tasks\?task_id=accepted-cleanup/);
  await reviewCleanup();
  await act(async () => { button('确认停止与卸载').props.onClick(); });
  const finalCount = cleanups.length;
  await act(async () => { renderer.update(React.createElement(ApiProvider, { client: { ...cleanupClient } }, React.createElement(SystemPage))); });
  await act(async () => settleCleanup({ ok: true, value: { id: 'late-cleanup', node_id: node.id, kind: 'node.provider.cleanup', status: 'queued' } }));
  assert.doesNotMatch(JSON.stringify(renderer.toJSON()), /late-cleanup/); assert.equal(cleanups.length, finalCount);
  await act(async () => select().props.onChange({ target: { value: node.id } }));
  read = await beginRead(); await act(async () => renderer.unmount());
  assert.equal(read.read.signal.aborted, true);
  await act(async () => read.settle({ ok: true, value: readyCleanup(read.read.selection) }));
  assert.equal(cleanups.length, finalCount);

  // The two recovery consumers use the existing System request window. Abort,
  // Node unmount and source ABA invalidate results but cannot settle a Promise.
  {
    const deferred = () => { let resolve; const promise = new Promise(r => { resolve = r; }); return { promise, resolve }; };
    const previewRequest = deferred(), ddRequest = deferred(), aptRequest = deferred(), controllerRequest = deferred();
    const calls = { preview: 0, node: 0, controller: 0, apt: 0, dd: 0 };
    const failure = message => ({ ok: false, error: { phase: 'network', cause: 'unreachable', message } });
    const file = new File(['component fixture only'], 'node-original.tar.gz', { type: 'application/gzip' });
    const ddInput = { os_version: '13', target_disk: '/dev/vda', bootstrap: { node_release: 'v0.1.5', core: { type: 'xray', version: '26.9.9', api_address: '127.0.0.1:10085' } }, confirm: true };
    const ddTask = { id: 'shared-dd-accepted', kind: 'node.dd', node_id: node.id, status: 'queued', phase: 'capture', progress: 0, created_at: node.createdAt, updated_at: node.updatedAt,
      payload: { node_id: node.id, root_task_id: 'shared-dd-accepted', installation_id: 'shared-installation', options: ddInput, phase: 'capture', outcome: 'queued', missing_interval: 'fixture has no real cut', continuation: 'explicit_confirmation_required', continue_without_backup: false,
        attempts: Object.fromEntries(['capture', 'freeze', 'prepare', 'reboot', 'bootstrap', 'restore'].map(name => [name, { id: 'shared-dd-accepted', attempted: false, completed: false, outcome: '' }])) } };
    let previewSignal, controllerSignal;
    const source = { ...client,
      listNodes: async () => ({ ok: true, value: [node, { ...node, id: 'node/beta', alias: 'Beta' }] }),
      previewNodeRestore: (id, value, signal) => { calls.preview += 1; assert.equal(id, node.id); assert.equal(value, file); previewSignal = signal; return previewRequest.promise; },
      backupNode: async () => { calls.node += 1; return failure('current-node-download'); },
      backupController: signal => { calls.controller += 1; controllerSignal = signal; return controllerRequest.promise; },
      runAptUpdate: () => { calls.apt += 1; return aptRequest.promise; },
      ddNode: (id, value) => { calls.dd += 1; assert.equal(id, node.id); assert.deepEqual(value, ddInput); return ddRequest.promise; },
    };
    const wrap = api => React.createElement(ApiProvider, { client: api }, React.createElement(SystemPage));
    const view = () => JSON.stringify(renderer.toJSON());
    const selectNode = value => act(async () => select().props.onChange({ target: { value } }));
    const click = name => act(async () => { button(name).props.onClick(); });
    const fillDD = async () => {
      for (const [id, value] of [['dd-os', '13'], ['dd-disk', '/dev/vda'], ['dd-release', 'v0.1.5'], ['dd-core', '26.9.9'], ['dd-api', '127.0.0.1:10085']]) {
        await act(async () => renderer.root.findByProps({ id }).props.onChange({ target: { value } }));
      }
      await act(async () => button('核对重装影响').props.onClick());
    };
    await act(async () => { renderer = TestRenderer.create(wrap(source)); });
    await selectNode(node.id);
    await open('刷新软件包索引');
    const staleApt = aptButton().props.onClick;
    await open('DD 重装');
    await fillDD();
    const staleDD = button('确认 DD').props.onClick;
    await open('节点备份与恢复');
    await act(async () => renderer.root.findByProps({ id: 'node-recovery-file' }).props.onChange({ target: { files: [file] } }));
    await act(async () => {
      const preview = button('预检节点备份包').props.onClick;
      preview(); preview(); staleApt(); staleDD();
    });
    assert.deepEqual(calls, { preview: 1, node: 0, controller: 0, apt: 0, dd: 0 }, 'same-tick contenders send zero API requests');
    assert.equal(button('下载节点备份包').props.disabled, true);
    await click('取消节点预检');
    assert.equal(previewSignal.aborted, true);
    await selectNode('node/beta');
    await click('下载节点备份包');
    await click('中心备份与恢复');
    assert.equal(button('下载中心备份包').props.disabled, true);
    await click('下载中心备份包');
    assert.deepEqual(calls, { preview: 1, node: 0, controller: 0, apt: 0, dd: 0 }, 'Cancel and original Node panel unmount keep the unsettled request window');
    await act(async () => previewRequest.resolve(failure('late-node-preview')));
    assert.doesNotMatch(view(), /late-node-preview/);
    assert.equal(button('下载中心备份包').props.disabled, false);

    await click('节点运维');
    await selectNode(node.id);
    await open('DD 重装');
    await fillDD();
    const confirm = button('确认 DD').props.onClick;
    await act(async () => { confirm(); confirm(); });
    await open('节点备份与恢复');
    assert.equal(button('下载节点备份包').props.disabled, true);
    await click('下载节点备份包');
    await click('中心备份与恢复');
    assert.equal(button('下载中心备份包').props.disabled, true);
    await click('下载中心备份包');
    assert.deepEqual(calls, { preview: 1, node: 0, controller: 0, apt: 0, dd: 1 }, 'DD excludes both recovery consumers and the original System 操作');
    await act(async () => ddRequest.resolve({ ok: true, value: ddTask }));
    assert.doesNotMatch(view(), /shared-dd-accepted/);
    assert.equal(button('下载中心备份包').props.disabled, false, 'a queued background Task does not retain the HTTP request window');
    await click('节点运维');
    await open('刷新软件包索引');
    await click('刷新 apt 索引');
    await open('节点备份与恢复');
    assert.equal(button('下载节点备份包').props.disabled, true);
    await click('下载节点备份包');
    assert.deepEqual(calls, { preview: 1, node: 0, controller: 0, apt: 1, dd: 1 }, 'the original System request excludes both panels and DD');
    await act(async () => aptRequest.resolve(failure('current-apt')));
    await click('下载节点备份包');
    assert.equal(calls.node, 1, 'the next real request is admitted after the Promise settles');

    await selectNode('');
    await click('中心备份与恢复');
    assert.equal(button('下载中心备份包').props.disabled, false, 'Controller recovery does not require a selected Node');
    await act(async () => { const download = button('下载中心备份包').props.onClick; download(); download(); });
    assert.equal(calls.controller, 1);
    await act(async () => renderer.update(wrap({ ...source })));
    await act(async () => renderer.update(wrap(source)));
    assert.equal(controllerSignal.aborted, true);
    await click('下载中心备份包');
    await click('节点运维');
    await selectNode(node.id);
    await open('节点备份与恢复');
    await click('下载节点备份包');
    assert.deepEqual(calls, { preview: 1, node: 1, controller: 1, apt: 1, dd: 1 }, 'source ABA and a new Node choice do not release the original Controller Promise');
    await click('中心备份与恢复');
    assert.equal(button('下载中心备份包').props.disabled, true);
    await act(async () => controllerRequest.resolve(failure('late-controller-download')));
    assert.doesNotMatch(view(), /late-controller-download/);
    assert.equal(button('下载中心备份包').props.disabled, false);
    await act(async () => renderer.unmount());
    console.log('System request window: DD/recovery/System exclusion, Promise settle and late-result isolation verified.');
  }
  console.log('SystemPage component test: PASS');
} finally {
  await vite.close();
}
