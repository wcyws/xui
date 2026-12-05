import assert from 'node:assert/strict';
import { fileURLToPath } from 'node:url';
import React from 'react';
import { act, create } from 'react-test-renderer';
import { createMemoryRouter, MemoryRouter, RouterProvider } from 'react-router-dom';
import { createServer } from 'vite';

const vite = await createServer({ root: fileURLToPath(new URL('..', import.meta.url)), server: { middlewareMode: true, hmr: false }, optimizeDeps: { noDiscovery: true, include: [] }, appType: 'custom' });
const originalFetch = globalThis.fetch;
let renderer;
try {
  globalThis.IS_REACT_ACT_ENVIRONMENT = true;
  const { NodesPage } = await vite.ssrLoadModule('/src/pages/NodesPage.tsx');
  const { ApiProvider } = await vite.ssrLoadModule('/src/api/context.tsx');
  const { restApiClient } = await vite.ssrLoadModule('/src/api/restApiClient.ts');
  const page = client => React.createElement(ApiProvider, { client }, React.createElement(MemoryRouter, null, React.createElement(NodesPage)));
  const timestamp = '2026-10-03T01:02:03Z';
  let finishCredentialSave, delayCredentialSave = false, credentialFailure = null, credentialListFailure = false, finishCredentialList, delayCredentialList = false;
  const credential = { id: 'credential/one', name: 'private', type: 'private_key', updated_at: timestamp };
  const first = { id: 'node/one', alias: 'one', host: 'saved.example', ssh_port: 2222, credential_id: credential.id, created_at: timestamp, updated_at: timestamp };
  const second = { ...first, id: 'node/two', alias: 'two' };
  let nodes = [second];
  const trusted = { endpoint: null, algorithm: 'ssh-ed25519', fingerprint: 'SHA256:old', version: '9007199254740993', confirmed: false };
  const observed = { endpoint: 'saved.example:2222', algorithm: 'ssh-ed25519', fingerprint: 'SHA256:new' };
  const details = { type: 'ssh_trust_confirmation_required', node_id: first.id, trusted, observed };
  let conflict = true, failCredential = true, finishTest, finishVerification;
  let delayed = false, failTask = false, finishSave, delayedSave = false, finishList, delayedList = false;
  let failManagement = false;
  let task = { id: 'task/exact', kind: 'node.bootstrap', node_id: first.id, status: 'queued', phase: 'queued', progress: 0, payload: { opaque: true }, created_at: timestamp, updated_at: timestamp };
  const calls = [];
  const bootstrapVersions = { versions: [
    { version: '26.7.28', tag: 'v26.7.28', source_commit: 'legacy', prerelease: true, release_id: 360920780 },
    { version: '26.11.9', tag: 'v26.11.9', source_commit: 'candidate', prerelease: false, release_id: 438773896 },
  ], read_at: timestamp, bootstrap: {
    '26.7.28': { node_release: '', available: true },
    '26.11.9': { node_release: 'v0.1.7-pm07.2', available: false },
  } };
  const singBoxVersions = {
    versions: [
      { version: '1.14.4', tag: 'v1.14.4', source_commit: 'previous', prerelease: false, release_id: 421998786 },
      { version: '1.14.5', tag: 'v1.14.5', source_commit: 'candidate', prerelease: false, release_id: 459694537 },
      { version: '1.14.6', tag: 'v1.14.6', source_commit: 'stable', prerelease: false, release_id: 460843657 },
    ], read_at: timestamp, bootstrap: {
      '1.14.4': { node_release: 'v0.1.7-pm07.13', available: true },
      '1.14.5': { node_release: 'v0.1.7-pm07.16', available: false },
      '1.14.6': { node_release: 'bootstrap-v0.1.7-pm07.24', available: true },
    },
  };
  let finishXrayOfficial;
  const managedPolicy = { workspace: true, original: null, latest: null, can_continue: false };
  const response = (data, status = 200) => new Response(JSON.stringify({ ok: true, request_id: 'success', data }), { status });
  globalThis.fetch = async (path, options) => {
    calls.push([path, options]);
    if (nodes.some(n => path === '/api/v1/nodes/' + encodeURIComponent(n.id) + '/onboarding/password-policy')) return response(managedPolicy);
    if (path === '/api/v1/nodes/' + encodeURIComponent(first.id) + '/draft/export') {
      return new Response(JSON.stringify({ node_id: first.id, draft_version: 2, document: {
        schema_version: 'xui-draft/v1', core: { core_type: 'xray', target_version: '26.7.28', api_address: '127.0.0.1:19085' },
      } }), { headers: { 'Content-Type': 'application/json', 'Content-Disposition': 'attachment; filename=xui-node-draft.json' } });
    }
    if (path === '/api/v1/core/versions?core=xray&bootstrap=true') return response(bootstrapVersions);
    if (path === '/api/v1/core/versions?core=sing-box&bootstrap=true') return response(singBoxVersions);
    if (path === '/api/v1/core/versions/official?core=xray') return new Promise(resolve => { finishXrayOfficial = resolve; });
    if (path === '/api/v1/core/versions/official?core=sing-box') return response({ repository: 'SagerNet/sing-box', read_at: timestamp,
      versions: [
        { tag: 'v1.14.4', prerelease: false, published_at: timestamp, supported: true },
        { tag: 'v1.15.0-alpha.13', prerelease: true, published_at: timestamp, supported: false },
      ],
    });
    if (path === '/api/v1/dashboard/nodes') {
      assert.equal(options.method, 'GET');
      if (failManagement) return new Response(JSON.stringify({ ok: false, request_id: 'management-read-failed',
        error: { code: 'UNAVAILABLE', message: 'saved management read failed' } }), { status: 503 });
      return response([
        { node_id: second.id, alias: 'different health alias', management: { state: 'not_ready', observed_at: timestamp }, candidates: [], selections: [] },
        { node_id: 'other', alias: second.alias, management: { state: 'ready', observed_at: timestamp }, candidates: [], selections: [] },
      ]);
    }
    if (path === '/api/v1/credentials') {
      if (options.method === 'GET') return delayCredentialList ? new Promise(resolve => { finishCredentialList = resolve; }) : credentialListFailure ? new Response(JSON.stringify({ok:false,request_id:'list-failure',error:{code:'UNAVAILABLE',message:'read failed'}}),{status:503}) : response(failCredential ? [] : [credential]);
      if (failCredential) return new Response(JSON.stringify({ ok: false, request_id: 'credential-failure', error: { code: 'UNAVAILABLE', message: 'save failed' } }), { status: 503 });
      return response(credential);
    }
    if (path.startsWith('/api/v1/credentials/') && options.method === 'PATCH') {
      if (delayCredentialSave) return new Promise(resolve => { finishCredentialSave = resolve; });
      if (credentialFailure === 'unknown') throw new Error('lost response');
      if (credentialFailure) return new Response(JSON.stringify({ok:false,request_id:'credential-update-failure',error:{code:'INVALID_ARGUMENT',message:'failed'}}),{status:400});
      Object.assign(credential,Object.fromEntries(Object.entries(JSON.parse(options.body)).filter(([k])=>['name','type'].includes(k)))); return response(credential);
    }
    if (path === '/api/v1/nodes') {
      if (options.method === 'GET') return delayedList ? new Promise(resolve => { finishList = resolve; }) : response(nodes);
      nodes = [first, second];
      return response({ ID: first.id, Alias: first.alias, Host: first.host, SSHPort: first.ssh_port, CredentialID: first.credential_id, CreatedAt: timestamp, UpdatedAt: timestamp });
    }
    const detailNode = nodes.find(node => path === '/api/v1/nodes/' + encodeURIComponent(node.id));
    if (options.method === 'GET' && detailNode) {
      assert.equal(options.cache, 'no-store');
      return response({ node: detailNode, observation: null, read_at: timestamp });
    }
    if (options.method === 'GET' && nodes.some(node => path === '/api/v1/nodes/' + encodeURIComponent(node.id) + '/traffic-policy')) {
      return new Response(JSON.stringify({ ok: false, request_id: 'policy-missing', error: { code: 'NOT_FOUND', message: 'policy not found' } }), { status: 404 });
    }
    if (options.method === 'PATCH') {
      if (delayedSave) return new Promise(resolve => { finishSave = resolve; });
      const patch = JSON.parse(options.body);
      nodes = nodes.map(n => n.id === first.id ? { ...n, ...patch } : n);
      const n = nodes.find(n => n.id === first.id);
      return response({ ID: n.id, Alias: n.alias, Host: n.host, SSHPort: n.ssh_port, CredentialID: n.credential_id, CreatedAt: timestamp, UpdatedAt: timestamp });
    }
    if (path.endsWith('/verify-auth')) return new Promise(resolve => { finishVerification = resolve; });
    if (path.endsWith('/test-ssh')) {
      if (delayed) return new Promise((resolve) => { finishTest = () => resolve(response({ dns: true, connect: true, auth: true, command: true, uname: 'late Linux', os_release: 'debian' })); });
      if (conflict) return new Response(JSON.stringify({ ok: false, request_id: 'trust-request', error: { code: 'CONFLICT', message: 'confirm trust', details } }), { status: 409 });
      return response({ dns: true, connect: true, auth: true, command: true, uname: 'Linux', os_release: 'debian' });
    }
    if (path.endsWith('/confirm')) { conflict = false; return response({ node_id: first.id, trusted: { ...trusted, ...observed, version: '9007199254740994', confirmed: true } }); }
    if (path.endsWith('/bootstrap')) return response(task, 202);
    assert.equal(path, '/api/v1/tasks/task%2Fexact');
    if (failTask) return new Response(JSON.stringify({ ok: false, request_id: 'task-failure', error: { code: 'UNAVAILABLE', message: 'read failed' } }), { status: 503 });
    return response(task);
  };
  const markup = () => JSON.stringify(renderer.toJSON());
  const control = (label) => renderer.root.findByProps({ 'aria-label': label });
  const button = (label) => {
    const scope = label === '取消' ? renderer.root.findByProps({ 'aria-labelledby': 'node-form-title' }) : renderer.root;
    const buttons = scope.findAllByType('button').filter(b => b.children.join('') === label);
    if (buttons.length > 1 && ['编辑此凭据', '删除此凭据'].includes(label)) {
      const row = renderer.root.findAllByType('tr').find(r => r.props['data-current']);
      return row?.findAllByType('button').find(b => b.children.join('') === label) ?? buttons[0];
    }
    return buttons[0];
  };
  const exactTask = () => {
    const receipt=renderer.root.findByProps({'aria-label':'本次初始化任务'});
    const fields=Object.fromEntries(receipt.findAllByType('dt').map(dt=>[dt.children.join(''),dt.parent.findByType('dd').children.join('')]));
    assert.equal(fields['任务 ID'],task.id); assert.equal(fields['节点 ID'],first.id);
  };
  const change = async (label, value) => { await act(async () => { control(label).props.onChange({ target: { value } }); }); };
  const click = async (label) => { assert.notEqual(button(label).props.disabled, true); await act(async () => { await button(label).props.onClick(); }); };
  await act(async () => { renderer = create(page(restApiClient)); });
  const listedNode = '/api/v1/nodes/' + encodeURIComponent(second.id);
  assert.deepEqual(calls.map(([path, options]) => [options.method, path]), [
    '/api/v1/credentials', '/api/v1/credentials', '/api/v1/nodes', '/api/v1/dashboard/nodes',
    listedNode, listedNode + '/traffic-policy', listedNode + '/onboarding/password-policy',
  ].map(path => ['GET', path]));
  const nodeRow = id => renderer.root.findAllByType('tr').find(row =>
    row.findAllByType('span').some(span => span.children.join('') === id));
  assert.match(JSON.stringify(nodeRow(second.id).findByType('time').props), /2026-10-03T01:02:03Z/);
  assert.equal(nodeRow(second.id).findByProps({ 'data-state': 'not_ready' }).type, 'span');
  assert.match(markup(), /尚无已保存观察/);
  assert.doesNotMatch(markup(), /different health alias/);
  failManagement = true;
  await click('刷新节点列表');
  assert.match(markup(), /管理状态读取失败|未取得/);
  assert.ok(nodeRow(second.id));
  assert.equal(nodeRow(second.id).findAllByType('time').length, 0);
  failManagement = false;
  await click('刷新节点列表');
  const beforeForm = calls.length;
  await click('接入节点');
  await click('仅登记连接资料（不安装）');
  assert.equal(renderer.root.findByProps({ id: 'node-form-title' }).children.join(''), '添加节点');
  await click('取消');
  await click('接入节点');
  await click('仅登记连接资料（不安装）');
  assert.equal(calls.length, beforeForm);
  await click('新建凭据');
  assert.match(markup(), /新建 SSH 凭据/);
  await change('凭据名称', 'private'); await change('凭据类型', 'private_key'); await change('SSH 用户名', 'root'); await change('SSH 私钥', 'UTF-8 私钥\nline');
  await click('保存新凭据');
  assert.equal(control('SSH 私钥').props.value, 'UTF-8 私钥\nline');
  assert.match(markup(), /credential-failure|UNAVAILABLE/);
  failCredential = false; await click('保存新凭据');
  const credentialPost = calls.find(([path, options]) => path === '/api/v1/credentials' && options.method === 'POST' && JSON.parse(options.body).secret === 'UTF-8 私钥\nline');
  assert.deepEqual(JSON.parse(credentialPost[1].body), { name: 'private', type: 'private_key', username: 'root', secret: 'UTF-8 私钥\nline' });
  assert.equal(renderer.root.findAllByProps({ 'aria-label': 'SSH 私钥' }).length, 0);
  await change('节点名称', 'one'); await change('SSH 地址', first.host); await change('SSH 端口', '2222');
  await click('创建节点');
  assert.deepEqual(JSON.parse(calls.find(([p,o]) => p === '/api/v1/nodes' && o.method === 'POST')[1].body), { alias: 'one', host: first.host, port: 2222, credential: credential.id });
  assert.equal(control('选择管理节点').props.value, first.id);
  await change('SSH 地址', 'unsaved.example'); // Existing management still uses saved Node.
  await click('测试 SSH 连接');
  assert.match(markup(), /旧地址未记录|SHA256:old|SHA256:new/);
  const beforeCancel = calls.length;
  await click('取消确认'); assert.equal(calls.length, beforeCancel);
  await click('测试 SSH 连接');
  const beforeConfirm = calls.length;
  await click('确认此主机密钥');
  assert.equal(calls.length, beforeConfirm + 1); // no automatic test/install
  assert.deepEqual(JSON.parse(calls.at(-1)[1].body), { expected_version: trusted.version, ...observed });
  assert.match(markup(), /信任已保存，请再次测试 SSH/);
  assert.equal(button('开始初始化').props.disabled, true);
  await click('测试 SSH 连接');
  assert.deepEqual(control('节点组件版本').findAllByType('option').map(option => option.props.value), ['', 'v0.1.6', 'v0.1.3', 'v0.1.7-pm07.2']);
  await change('节点组件版本', 'v0.1.6'); await change('内核类型', 'xray'); await change('内核版本', '26.7.28');
  assert.equal(control('内核版本').findByProps({ value: '26.11.9' }).props.disabled, true);
  assert.equal(control('节点组件版本').findByProps({ value: 'v0.1.7-pm07.2' }).props.disabled, true);
  assert.equal(control('内核 API 地址').props.value, '127.0.0.1:10085');
  await change('内核 API 地址', ''); assert.equal(button('开始初始化').props.disabled, true);
  await change('内核 API 地址', '127.0.0.1:19085');
  const beforeBootstrap = calls.length;
  await click('开始初始化'); assert.equal(calls.length, beforeBootstrap + 1);
  assert.deepEqual(JSON.parse(calls.at(-1)[1].body), { node_release: 'v0.1.6', core: { type: 'xray', version: '26.7.28', api_address: '127.0.0.1:19085' } });
  assert.doesNotMatch(markup(), /本次管理基础安装完成（已纳管）/);
  task = { ...task, status: 'failed', phase: 'unknown', payload: { outcome: 'unknown' } };
  await click('读取本次任务'); assert.match(markup(), /结果未知；不要自动重放安装/);
  task = { ...task, status: 'failed', phase: 'probe' }; await click('读取本次任务'); assert.match(markup(), /本次安装失败/);
  task = { ...task, status: 'succeeded', phase: 'completed' }; await click('读取本次任务'); assert.match(markup(), /本次管理基础安装完成（已纳管）/);
  const beforeEdit = calls.length;
  await change('内核 API 地址', '127.0.0.1:19086');
  assert.equal(calls.length, beforeEdit);
  assert.doesNotMatch(markup(), /本次管理基础安装完成（已纳管）/);
  assert.match(markup(), /task\/exact/);
  await click('读取本次任务'); assert.match(markup(), /本次管理基础安装完成（已纳管）/);
  failTask = true; await click('读取本次任务');
  assert.doesNotMatch(markup(), /本次管理基础安装完成（已纳管）/);
  assert.match(markup(), /task-failure/);
  failTask = false;
  // Same-ID credential edit is local; old Task retains its original association.
  await click('编辑此凭据'); assert.equal(button('编辑此节点').props.disabled,true);
  assert.equal(button('测试 SSH 连接').props.disabled,true); assert.equal(control('替换 SSH secret').props.value,'');
  await change('编辑凭据名称','renamed safe'); const nameStart=calls.length; await click('保存凭据修改');
  assert.deepEqual(JSON.parse(calls[nameStart][1].body),{name:'renamed safe'});
  assert.equal(control('内核 API 地址').props.value,'127.0.0.1:19086'); assert.match(markup(),/\\"auth\\": true/);
  exactTask();
  await click('编辑此凭据'); await change('替换 SSH 用户名','replacement'); await change('替换 SSH secret','raw 秘密\n');
  credentialFailure='failed'; await click('保存凭据修改');
  assert.equal(control('替换 SSH secret').props.value,'raw 秘密\n'); assert.equal(control('内核 API 地址').props.value,'127.0.0.1:19086');
  assert.match(markup(),/credential-update-failure/); assert.match(markup(),/\\"auth\\": true/);
  credentialFailure='unknown'; const unknownStart=calls.length; await click('保存凭据修改'); assert.equal(calls.length,unknownStart+1);
  assert.match(markup(),/可能已保存/); assert.equal(control('替换 SSH secret').props.value,'raw 秘密\n');
  assert.equal(control('内核 API 地址').props.value,'127.0.0.1:10085'); assert.equal(button('开始初始化').props.disabled,true);
  assert.doesNotMatch(markup(),/SSH 测试完成/); exactTask();
  credentialFailure=null; credentialListFailure=true; await click('保存凭据修改');
  assert.match(markup(),/凭据已持久保存/); assert.match(markup(),/凭据列表重读失败/);assert.equal(button('创建节点').props.disabled,true);const rejectedCreate=calls.length;await act(async()=>button('创建节点').props.onClick());assert.equal(calls.length,rejectedCreate); assert.equal(control('SSH 凭据').props.value,credential.id); assert.match(markup(),/已保存凭据/); assert.equal(button('编辑此凭据').props.disabled,true);
  credentialListFailure=false; await click('重读凭据列表'); await click('编辑此凭据'); assert.equal(control('替换 SSH secret').props.value,''); await click('取消凭据编辑');
  // A credential reread invalidates even a late verification of the same displayed version.
  await act(async () => { button('复核 SSH 认证').props.onClick(); });
  await click('重读凭据列表');
  await act(async () => finishVerification(response([{ source: 'saved', method: 'publickey', status: 'verified' }])));
  assert.equal(renderer.root.findAllByProps({ 'aria-label': '认证复核结果' }).length, 0);
  conflict=true; await click('测试 SSH 连接'); assert.match(markup(),/SHA256:new/);
  await click('编辑此凭据'); await change('编辑凭据名称', 'candidate preserved'); await click('保存凭据修改');
  assert.match(markup(), /SHA256:new/);
  await click('编辑此凭据'); await change('替换 SSH secret','new'); await click('保存凭据修改'); assert.doesNotMatch(markup(),/SHA256:new/);
  conflict=false; delayed=true; await act(async()=>{button('测试 SSH 连接').props.onClick();}); assert.equal(button('编辑此凭据').props.disabled,true);
  await act(async()=>finishTest()); delayed=false;
  await change('节点组件版本','v0.1.3'); await change('内核类型','xray'); await change('内核版本','26.7.28'); await change('内核 API 地址','127.0.0.1:19086');
  // A hidden editor cannot release the real server PATCH lock or resurrect old auth.
  for (const [hide,outcome] of [['cancel','success'],['reread','unknown'],['cancel','failure'],['target','failure'],['cancel','name']]) {
    await change('选择管理节点',first.id); await change('SSH 凭据',credential.id);
    await click('测试 SSH 连接');await change('节点组件版本','v0.1.3');await change('内核类型','xray');await change('内核版本','26.7.28');await change('内核 API 地址','pending-preserved');
    await click('编辑此凭据');await change(outcome==='name'?'编辑凭据名称':'替换 SSH secret',outcome==='name'?'pending rename':'inflight secret');delayCredentialSave=true;
    const start=calls.length;await act(async()=>{button('保存凭据修改').props.onClick();});assert.equal(calls.length,start+1);
    if(hide==='cancel')await click('返回凭据清单');
    else if(hide==='reread') {
      const panel = renderer.root.findByProps({ 'aria-label': '编辑已有凭据' });
      assert.equal(button('重读凭据列表').props.disabled, true);
      await act(async () => button('重读凭据列表').props.onClick());
      assert.equal(renderer.root.findByProps({ 'aria-label': '编辑已有凭据' }), panel);
      assert.equal(calls.length, start + 1);
      await click('返回凭据清单');
    }
    else await change('选择管理节点',second.id);
    assert.equal(renderer.root.findAllByProps({'aria-label':'编辑已有凭据'}).length,0);
    assert.equal(button('测试 SSH 连接').props.disabled,true);assert.equal(button('开始初始化').props.disabled,true);assert.equal(button('编辑此凭据').props.disabled,true);assert.equal(button('编辑此节点').props.disabled,true);assert.equal(calls.filter(([p])=>p.endsWith('/test-ssh')||p.endsWith('/bootstrap')).length,calls.slice(0,start).filter(([p])=>p.endsWith('/test-ssh')||p.endsWith('/bootstrap')).length);
    const result=(outcome==='success'||outcome==='name')?response({...credential,name:'late must not display'}):new Response(JSON.stringify({ok:false,request_id:'late-result',error:{code:'INVALID_ARGUMENT',message:'late rejected'}}),{status:outcome==='unknown'?502:400});
    // Unknown uses a malformed safe response rather than a definite backend rejection.
    await act(async()=>finishCredentialSave(outcome==='unknown'?new Response('broken',{status:200}):result));delayCredentialSave=false;
    assert.equal(button('测试 SSH 连接').props.disabled,false);assert.doesNotMatch(markup(),/late must not display|inflight secret/);
    if(outcome==='success'||outcome==='unknown'){assert.equal(control('内核 API 地址').props.value,'127.0.0.1:10085');assert.doesNotMatch(markup(),/SSH 测试完成/);}else if(hide==='cancel'){assert.equal(control('内核 API 地址').props.value,'pending-preserved');assert.equal(button('开始初始化').props.disabled,false);}exactTask();
  }
  await change('选择管理节点',first.id);await click('测试 SSH 连接');await change('节点组件版本','v0.1.3');await change('内核类型','xray');await change('内核版本','26.7.28');await change('内核 API 地址','127.0.0.1:19086');
  // Existing accepted Task stays on its original Node after metadata Saves.
  await click('编辑此节点');
  assert.equal(button('测试 SSH 连接').props.disabled, true);
  await change('编辑节点名称', 'saved alias'); await click('保存节点修改');
  assert.equal(renderer.root.findByProps({ className: 'workspace-target' }).findByType('h1').children.join(''), 'saved alias');
  assert.match(markup(), /task\/exact/);
  assert.equal(control('内核 API 地址').props.value, '127.0.0.1:19086');
  await click('测试 SSH 连接');
  conflict = true; await click('测试 SSH 连接'); assert.match(markup(), /SHA256:new/);
  await click('编辑此节点'); await change('编辑 SSH 地址', 'changed.example'); await click('保存节点修改');
  assert.doesNotMatch(markup(), /SHA256:new|SSH 测试完成/);
  assert.equal(control('内核 API 地址').props.value, '127.0.0.1:10085');
  assert.equal(button('开始初始化').props.disabled, true);
  assert.match(markup(), /task\/exact/);
  // A late request cannot attach its result to a different selected Node.
  delayed = true;
  let pending;
  await act(async () => { pending = button('测试 SSH 连接').props.onClick(); });
  assert.equal(button('编辑此节点').props.disabled, true);
  await change('选择管理节点', second.id);
  await act(async () => { finishTest(); await pending; });
  assert.doesNotMatch(markup(), /late Linux|本次管理基础安装完成（已纳管）/);
  assert.equal(button('开始初始化').props.disabled, true);
  assert.match(markup(), /task\/exact|原目标/);
  assert.equal(calls.filter(([p]) => p.endsWith('/bootstrap')).length, 1);
  await change('内核类型', '');
  const beforeVersionRead = calls.length;
  await change('内核类型', 'xray');
  await click('刷新官方版本');
  await change('内核类型', 'sing-box');
  await click('刷新官方版本');
  await act(async () => finishXrayOfficial(response({ repository: 'XTLS/Xray-core', read_at: timestamp, versions: [] })));
  assert.match(markup(), /SagerNet\/sing-box/);
  assert.match(markup(), /v1\.15\.0-alpha\.13.*预发布版.*不支持的目标/);
  assert.doesNotMatch(markup(), /XTLS\/Xray-core/);
  assert.equal(control('内核版本').props.value, '1.14.6');
  assert.equal(control('节点组件版本').props.value, 'bootstrap-v0.1.7-pm07.24');
  assert.equal(control('内核版本').findByProps({ value: '1.14.5' }).props.disabled, true);
  assert.equal(control('节点组件版本').findByProps({ value: 'v0.1.7-pm07.16' }).props.disabled, true);
  assert.deepEqual(calls.slice(beforeVersionRead).map(([path, options]) => [path, options.method]), [
    ['/api/v1/core/versions?core=xray&bootstrap=true', 'GET'], ['/api/v1/core/versions/official?core=xray', 'GET'],
    ['/api/v1/core/versions?core=sing-box&bootstrap=true', 'GET'], ['/api/v1/core/versions/official?core=sing-box', 'GET'],
  ]);
  singBoxVersions.bootstrap['1.14.5'].available = true;
  delayed = false;
  conflict = false;
  await change('选择管理节点', first.id);
  await click('测试 SSH 连接');
  await change('内核类型', 'sing-box');
  await change('内核 API 地址', '127.0.0.1:27499');
  assert.equal(control('内核版本').findByProps({ value: '1.14.5' }).props.disabled, false);
  await change('内核版本', '1.14.5');
  assert.equal(button('开始初始化').props.disabled, true);
  await change('节点组件版本', 'v0.1.7-pm07.13');
  assert.equal(control('内核版本').props.value, '');
  assert.equal(button('开始初始化').props.disabled, true);
  await change('节点组件版本', 'v0.1.7-pm07.16');
  await change('内核版本', '1.14.5');
  assert.equal(button('开始初始化').props.disabled, false);
  conflict = true;
  // Actual page Refresh invalidates the editor while a server Save is in flight.
  delayedSave = true; await change('选择管理节点', first.id); await click('编辑此节点');
  await change('编辑节点名称', 'late save');
  await act(async () => { button('保存节点修改').props.onClick(); });
  await click('刷新节点列表');
  assert.equal(renderer.root.findAllByProps({ 'aria-label': '编辑已有节点' }).length, 1);
  assert.equal(control('编辑节点名称').props.value, 'late save');
  assert.equal(button('保存节点修改').props.disabled, true);
  await change('编辑节点名称', 'new edit');
  await act(async () => finishSave(response({ ID: first.id, Alias: 'late save', Host: 'old', SSHPort: 22, CredentialID: credential.id, CreatedAt: timestamp, UpdatedAt: timestamp })));
  assert.equal(control('编辑节点名称').props.value, 'new edit');
  assert.notEqual(renderer.root.findByProps({ className: 'workspace-target' }).findByType('h1').children.join(''), 'late save');
  await click('取消节点编辑');
  // Public page API replacement: pending/failed B cannot consume A targets,
  // credentials or management prerequisites, including a late A list response.
  delayed = false; delayedSave = false;
  await click('测试 SSH 连接'); assert.match(markup(), /SHA256:new/);
  await change('节点组件版本', 'v0.1.3'); await change('内核类型', 'xray');
  await change('内核版本', '26.7.28'); await change('内核 API 地址', 'old-api-input');
  await change('SSH 凭据', credential.id);
  await click('克隆节点');
  if (control('克隆来源节点').props.value !== first.id) await change('克隆来源节点', first.id); await change('新节点名称', 'clone');
  await change('新节点主机地址', 'clone.example'); await change('新节点凭据', credential.id);
  await change('新节点内核 API 地址', '127.0.0.1:9000');
  assert.equal(button('核对新节点').props.disabled, false);
  delayedList = true; await click('刷新节点列表');
  assert.equal(button('编辑此节点').props.disabled, true); // pending list preserves inputs but cannot supply actions
  assert.equal(control('内核 API 地址').props.value, 'old-api-input');
  let finishBList;
  const bCredentialReads = [];
  const bCalls = [];
  const bCredential = { ...credential, id: 'credential/B', name: 'safe B' };
  const bNode = { id: first.id, alias: 'owned by B', host: 'b.example', sshPort: 24, credentialId: bCredential.id, createdAt: timestamp, updatedAt: timestamp };
  const alternate = {
    ...restApiClient,
    exportNodeDraft: async id => ({ ok: true, value: { filename: 'xui-node-draft.json', blob: new Blob([JSON.stringify({ node_id: id, draft_version: 1,
      document: { core: { core_type: 'xray', api_address: '127.0.0.1:10085', target_version: '26.7.28' } } })]) } }),
    getPasswordPolicy: async () => ({ok:true, value:managedPolicy}),
    getCoreVersions: async () => ({ ok: true, value: bootstrapVersions }),
    listNodes: () => { bCalls.push(['list']); return new Promise(resolve => { finishBList = resolve; }); },
    listCredentials: () => { bCalls.push(['credentials']); return new Promise(resolve => { bCredentialReads.push(resolve); }); },
    getNodeDetail: async id => ({ ok: true, value: { node: { ...bNode, id }, observation: null, read_at: timestamp } }),
    updateNode: async (id, patch) => {
      bCalls.push(['save', id, patch]);
      return { ok: true, value: { ID: bNode.id, Alias: patch.alias, Host: bNode.host, SSHPort: bNode.sshPort, CredentialID: bCredential.id, CreatedAt: timestamp, UpdatedAt: timestamp } };
    },
    testNodeSSH: async id => { bCalls.push(['test', id]); return { ok: true, value: { auth: true, command: true } }; },
    getNodeQuota: async id => { bCalls.push(['quota', id]); return { ok: false, error: { code: 'NOT_FOUND', message: 'absent' } }; },
  };
  await act(async () => renderer.update(page(alternate)));
  const noOldTargets = () => {
    assert.equal(renderer.root.findAllByProps({ 'aria-label': '新节点凭据' }).length, 0);
    assert.equal(button('编辑此节点'), undefined);
    assert.equal(button('测试 SSH 连接'), undefined);
    assert.equal(button('核对新节点').props.disabled, true);
    for (const label of ['选择管理节点', '克隆来源节点', 'SSH 凭据']) {
      assert.equal(control(label).findAllByType('option').length, 1, label);
      assert.equal(control(label).props.value, '', label);
    }
    assert.equal(renderer.root.findAllByProps({ 'aria-label': '编辑已有节点' }).length, 0);
    assert.doesNotMatch(markup(), /SHA256:new|old-api-input|saved alias/);
    assert.match(markup(), /task\/exact|原目标/);
    assert.equal(bCalls.some(([kind]) => ['save', 'test', 'quota'].includes(kind)), false);
  };
  noOldTargets(); assert.equal(button('刷新节点列表').props.disabled, true);
  assert.match(markup(), /正在读取凭据/);
  await act(async () => finishList(response([{ ...first, alias: 'late API A' }, second])));
  noOldTargets(); assert.doesNotMatch(markup(), /late API A/);
  await act(async () => finishBList({ ok: false, error: { phase: 'fetch', cause: 'unavailable', code: 'UNAVAILABLE', message: 'B list failed' } }));
  noOldTargets(); assert.match(markup(), /B list failed/);
  assert.equal(button('刷新节点列表').props.disabled, false);
  // Only B's subsequent real successful list permits a new explicit selection.
  await click('刷新节点列表'); noOldTargets();
  await act(async () => finishBList({ ok: true, value: [bNode] }));
  assert.equal(control('选择管理节点').findAllByType('option').length, 2);
  await act(async () => bCredentialReads.splice(0).forEach(resolve => resolve({ ok: true, value: [bCredential] })));
  await click('克隆节点');
  if (control('克隆来源节点').props.value !== bNode.id) await change('克隆来源节点', bNode.id);
  for (const label of ['SSH 凭据', '新节点凭据']) {
    assert.equal(control(label).findAllByType('option').length, 2);
    assert.equal(control(label).findAllByType('option')[1].props.value, bCredential.id);
    assert.equal(control(label).props.value, '');
  }
  await change('选择管理节点', bNode.id);
  for (const label of ['节点组件版本', '内核类型', '内核版本', '内核 API 地址']) assert.equal(control(label).props.value, label === '内核类型' ? 'xray' : label === '内核 API 地址' ? '127.0.0.1:10085' : '', label);
  assert.equal(button('开始初始化').props.disabled, true);
  assert.doesNotMatch(markup(), /SHA256:new|old-api-input|late API A/);
  assert.match(markup(), /task\/exact|原目标/);
  await click('编辑此节点');
  assert.equal(button('保存节点修改').props.disabled, true); // B's credentials still loading
  // The latest consumer is the editor; resolve its safe list, then save B's Node.
  await act(async () => bCredentialReads.shift()({ ok: true, value: [bCredential] }));
  await change('编辑节点名称', 'saved to B'); await click('保存节点修改');
  assert.deepEqual(bCalls.filter(([kind]) => kind === 'save'), [['save', bNode.id, { alias: 'saved to B' }]]);
  assert.equal(renderer.root.findByProps({ className: 'workspace-target' }).findByType('h1').children.join(''), 'saved to B');
  assert.equal(control('内核 API 地址').props.value, '127.0.0.1:10085');
  assert.match(markup(), /task\/exact|原目标/);

  await act(async () => finishBList({ ok: true, value: [{ ...bNode, alias: 'saved to B' }] }));
  await click('测试 SSH 连接'); assert.match(markup(), /SSH 测试完成/);
  await change('节点组件版本', 'v0.1.3'); await change('内核类型', 'xray');
  await change('内核版本', '26.7.28'); await change('内核 API 地址', 'b-api-input');
  assert.equal(button('开始初始化').props.disabled, false);
  const third = { ...alternate, listNodes: async () => ({ ok: true, value: [bNode] }), listCredentials: async () => ({ ok: true, value: [bCredential] }) };
  await act(async () => renderer.update(page(third)));
  assert.equal(control('选择管理节点').props.value, '');
  await change('选择管理节点', bNode.id);
  for (const label of ['节点组件版本', '内核类型', '内核版本', '内核 API 地址']) assert.equal(control(label).props.value, label === '内核类型' ? 'xray' : label === '内核 API 地址' ? '127.0.0.1:10085' : '', label);
  assert.doesNotMatch(markup(), /SSH 测试完成|b-api-input/);
  assert.equal(button('开始初始化').props.disabled, true);
  assert.match(markup(), /task\/exact|原目标/);

  // A different credential Save cannot invalidate this Node's authentication UI.
  const unrelated={...bCredential,id:'unrelated-credential'};
  const unrelatedAPI={...third,listCredentials:async()=>({ok:true,value:[bCredential,unrelated]}),updateCredential:async(id,patch)=>({ok:true,value:{...unrelated,name:'unrelated saved'}})};
  await act(async()=>renderer.update(page(unrelatedAPI)));
  await change('选择管理节点',bNode.id);await click('测试 SSH 连接');await change('节点组件版本','v0.1.3');await change('内核类型','xray');await change('内核版本','26.7.28');await change('内核 API 地址','unrelated-preserved');
  await change('SSH 凭据',unrelated.id);await click('编辑此凭据');await change('替换 SSH secret','unrelated new secret');
  assert.equal(button('测试 SSH 连接').props.disabled,false);await click('保存凭据修改');assert.equal(control('内核 API 地址').props.value,'unrelated-preserved');assert.equal(button('开始初始化').props.disabled,false);exactTask();
  // Old API Save settlement cannot unlock or invalidate a new source, even A→B→A.
  let lateAPI;
  const oldAPI={...third,listCredentials:async()=>({ok:true,value:[bCredential]}),updateCredential:async()=>new Promise(resolve=>{lateAPI=resolve;})};
  await act(async()=>renderer.update(page(oldAPI)));
  await change('选择管理节点',bNode.id);await change('SSH 凭据',bCredential.id);await click('编辑此凭据');await change('替换 SSH secret','old source secret');await act(async()=>{button('保存凭据修改').props.onClick();});
  await act(async()=>renderer.update(page(third)));
  await act(async()=>renderer.update(page(oldAPI)));
  await change('选择管理节点',bNode.id);await click('测试 SSH 连接');await change('节点组件版本','v0.1.3');await change('内核类型','xray');await change('内核版本','26.7.28');await change('内核 API 地址','new-source-preserved');
  await act(async()=>lateAPI({ok:true,value:{...bCredential,name:'late old API'}}));assert.equal(control('内核 API 地址').props.value,'new-source-preserved');assert.equal(button('开始初始化').props.disabled,false);assert.doesNotMatch(markup(),/late old API|old source secret/);
  // A/history state stays local across credential refresh and edit.
  const isolated = { ...third,
    listCredentials: async()=> delayCredentialList ? new Promise(resolve=>{finishCredentialList=resolve;}) : {ok:true,value:[bCredential]},
    getNodeQuota: async()=>({ok:true,value:{node_id:bNode.id,quota_bytes:'12',node_usage_mode:'sum_in_out'}}),
    getNodeTraffic: async()=>({ok:false,error:{phase:'fetch',cause:'backend_error',code:'UNAVAILABLE',message:'traffic unavailable'}}),
    updateCredential: async(id,patch)=>({ok:true,value:{...bCredential,...patch}}),
  };
  await act(async()=>renderer.update(page(isolated)));
  const aButton=renderer.root.findAllByType('button').find(b=>b.children[0]==='设置节点额度'); await act(async()=>aButton.props.onClick());
  await change('节点额度 A（字节）','789'); await change('SSH 凭据',bCredential.id); await click('编辑此凭据');
  await change('替换 SSH secret','local secret'); await click('重读凭据列表');
  assert.equal(renderer.root.findAllByProps({'aria-label':'编辑已有凭据'}).length,0);assert.equal(control('节点额度 A（字节）').props.value,'789');
  exactTask();
  delayCredentialList=true; await act(async()=>{button('重读凭据列表').props.onClick();});const stale=finishCredentialList;
  assert.equal(button('创建节点').props.disabled,true);const pendingCreate=calls.length;await act(async()=>button('创建节点').props.onClick());assert.equal(calls.length,pendingCreate);
  delayCredentialList=false;await click('重读凭据列表');await act(async()=>stale({ok:true,value:[{...bCredential,name:'late stale credential'}]}));
  assert.doesNotMatch(markup(),/late stale credential/);assert.equal(control('节点额度 A（字节）').props.value,'789');
  // Deleting an unrelated credential preserves the accepted Task, management
  // prerequisites and independent A/history subtree. This is interaction proof.
  const disposable = { ...bCredential, id: 'delete/unreferenced', name: 'delete safe' };
  let deleteList = [bCredential, disposable], refuseDelete = true;
  const deletionAPI = { ...isolated,
    listCredentials: async () => ({ ok: true, value: [...deleteList] }),
    deleteCredential: async id => {
      if (refuseDelete) return { ok: false, error: { phase: 'fetch', cause: 'backend_error', code: 'INTERNAL_ERROR', requestId: 'delete-refusal', message: 'internal error' } };
      deleteList = deleteList.filter(c => c.id !== id); return { ok: true, value: { id } };
    },
  };
  await act(async () => renderer.update(page(deletionAPI)));
  await change('选择管理节点', bNode.id); await click('测试 SSH 连接');
  await change('节点组件版本', 'v0.1.3'); await change('内核类型', 'xray'); await change('内核版本', '26.7.28'); await change('内核 API 地址', 'delete-input-preserved');
  await change('节点额度 A（字节）', '789');
  const aBeforeDelete = renderer.root.findByProps({ 'aria-label': '节点额度 A（字节）' }).parent.parent;
  await change('SSH 凭据', disposable.id); await click('删除此凭据'); await click('取消凭据删除');
  await click('删除此凭据'); await click('确认删除此凭据'); assert.match(markup(), /delete-refusal/); exactTask();
  assert.equal(control('内核 API 地址').props.value, 'delete-input-preserved'); assert.equal(button('开始初始化').props.disabled, false);
  refuseDelete = false; await click('确认删除此凭据'); exactTask();
  assert.equal(control('内核 API 地址').props.value, 'delete-input-preserved'); assert.equal(button('开始初始化').props.disabled, false); assert.match(markup(), /SSH 测试完成/);
  assert.equal(control('节点额度 A（字节）').props.value, '789'); assert.equal(control('节点额度 A（字节）').parent.parent, aBeforeDelete);
  // A current typed trust challenge must also survive credential-only reads
  // and deletion. Its original version/candidate remain the explicit confirm input.
  const trustDisposable = { ...disposable, id: 'delete/trust-unrelated' };
  deleteList = [bCredential, trustDisposable]; refuseDelete = true;
  const deleteChallenge = { type: 'ssh_trust_confirmation_required', node_id: bNode.id,
    trusted: { endpoint: 'old-trust.example:2227', algorithm: 'ssh-ed25519', fingerprint: 'SHA256:delete-old', version: '9007199254741099', confirmed: false },
    observed: { endpoint: 'new-trust.example:2228', algorithm: 'ssh-ed25519', fingerprint: 'SHA256:delete-candidate' },
  };
  const confirmations = [];
  const trustDeletionAPI = { ...deletionAPI,
    testNodeSSH: async () => ({ ok: false, error: { phase: 'fetch', cause: 'backend_error', code: 'CONFLICT', requestId: 'typed-trust-request', message: 'confirm trust', details: deleteChallenge } }),
    confirmHostKey: async (id, input) => { confirmations.push({ id, input }); return { ok: true, value: { node_id: id, trusted: { ...deleteChallenge.trusted, ...deleteChallenge.observed, confirmed: true } } }; },
  };
  await act(async () => renderer.update(page(trustDeletionAPI)));
  await change('选择管理节点', bNode.id); await click('测试 SSH 连接');
  await change('节点组件版本', 'v0.1.3'); await change('内核类型', 'xray'); await change('内核版本', '26.7.28'); await change('内核 API 地址', 'trust-delete-input'); await change('节点额度 A（字节）', '790');
  const trustBefore = renderer.root.findByProps({ 'aria-label': 'SSH 信任确认' });
  const trustMarkup = JSON.stringify(trustBefore.findAllByType('dd').map(x => x.children));
  const preservedChallenge = () => {
    const current = renderer.root.findByProps({ 'aria-label': 'SSH 信任确认' });
    assert.equal(current, trustBefore); assert.equal(JSON.stringify(current.findAllByType('dd').map(x => x.children)), trustMarkup);
    assert.equal(button('确认此主机密钥').props.disabled, false); exactTask();
    assert.equal(control('内核 API 地址').props.value, 'trust-delete-input'); assert.equal(control('节点额度 A（字节）').props.value, '790');
    assert.deepEqual(confirmations, []);
  };
  await change('SSH 凭据', trustDisposable.id); await click('删除此凭据'); await click('取消凭据删除'); preservedChallenge();
  await click('删除此凭据'); await click('确认删除此凭据'); assert.match(markup(), /delete-refusal/); preservedChallenge();
  await click('重读凭据列表'); preservedChallenge();
  refuseDelete = false; await click('删除此凭据'); await click('确认删除此凭据'); preservedChallenge();
  await click('重读凭据列表'); preservedChallenge();
  await click('确认此主机密钥');
  assert.deepEqual(confirmations, [{ id: bNode.id, input: { expected_version: deleteChallenge.trusted.version, ...deleteChallenge.observed } }]);
  console.log('NodesPage component: PASS (exact wire, errors, confirmation/retest, manual Task, target switch, pending/failed API source isolation)');

  const modalCredential = { ...bCredential, name: 'modal original' };
  const spareCredential = { ...bCredential, id: 'credential/modal-spare', name: 'modal spare' };
  const spareNode = { ...bNode, id: 'node/modal-spare', credentialId: spareCredential.id };
  let modalList = [modalCredential, spareCredential];
  let finishModalPatch, finishModalDelete;
  let modalReads = 0;
  const modalWrites = [];
  const modalAPI = {
    ...isolated,
    listNodes: async () => ({ ok: true, value: [bNode, spareNode] }),
    listCredentials: async () => { modalReads++; return { ok: true, value: modalList }; },
    updateCredential: (id, patch) => {
      modalWrites.push(['PATCH', id, patch]);
      return new Promise(resolve => { finishModalPatch = resolve; });
    },
    deleteCredential: id => {
      modalWrites.push(['DELETE', id]);
      return new Promise(resolve => { finishModalDelete = resolve; });
    },
  };
  await act(async () => renderer.update(page(modalAPI)));
  await change('选择管理节点', bNode.id);
  await click('管理 SSH 凭据');
  const modalRow = renderer.root.findAllByType('tr').find(row => row.findAllByType('button').some(b => b.children.join('') === modalCredential.name));
  await act(async () => modalRow.findAllByType('button').find(b => b.children.join('') === modalCredential.name).props.onClick());
  await click('编辑此凭据');
  await change('替换 SSH 用户名', 'modal-update');
  const nodeForm = () => renderer.root.findByProps({ 'aria-labelledby': 'node-form-title' });
  const pressEscape = title => renderer.root.findByProps({ 'aria-labelledby': title }).props.onCancel({ preventDefault() {} });
  const checkOuterActions = async (label, dialogTitle) => {
    const panel = renderer.root.findByProps({ 'aria-label': label });
    const edit = label === '编辑已有凭据';
    const heading = edit ? 'credential-edit-title' : 'credential-delete-title';
    const cancel = edit ? '取消凭据编辑' : '取消凭据删除';
    const readsBefore = modalReads;
    assert.equal(button(cancel).props.disabled, true);
    assert.equal(button('重读凭据列表').props.disabled, true);
    await act(async () => { button(cancel).props.onClick(); pressEscape(heading); button('重读凭据列表').props.onClick(); });
    assert.equal(renderer.root.findByProps({ id: 'node-form-title' }).children.join(''), dialogTitle);
    assert.equal(renderer.root.findByProps({ 'aria-label': label }), panel);
    assert.equal(modalReads, readsBefore);
  };
  await act(async () => { void button('保存凭据修改').props.onClick(); });
  await checkOuterActions('编辑已有凭据', '管理 SSH 凭据');
  assert.equal(button('测试 SSH 连接').props.disabled, true);
  assert.deepEqual(modalWrites, [['PATCH', modalCredential.id, { username: 'modal-update' }]]);
  const savedByModal = { ...modalCredential, name: 'modal saved result' };
  modalList = [savedByModal, spareCredential];
  await act(async () => finishModalPatch({ ok: true, value: savedByModal }));
  assert.match(markup(), /凭据已持久保存/);
  assert.equal(button('测试 SSH 连接').props.disabled, false);
  await click('重读凭据列表');
  await click('关闭凭据管理');

  await change('选择管理节点', spareNode.id);
  await click('接入节点');
  await click('仅登记连接资料（不安装）');
  await change('节点名称', 'modal node');
  await change('SSH 地址', 'modal.example');
  await change('SSH 凭据', spareCredential.id);
  assert.equal(button('创建节点').props.disabled, false);
  await click('删除此凭据');
  assert.notEqual(button('取消').props.disabled, true, 'opening confirmation alone does not lock the modal');
  await act(async () => { void button('确认删除此凭据').props.onClick(); });
  await checkOuterActions('确认删除凭据', '添加节点');
  assert.equal(button('创建节点').props.disabled, true);
  await act(async () => button('创建节点').props.onClick());
  assert.equal(modalWrites.length, 2);
  await act(async () => finishModalDelete({ ok: false, error: {
    phase: 'fetch', cause: 'backend_error', code: 'INTERNAL_ERROR', requestId: 'modal-delete-receipt', message: 'refused',
  } }));
  assert.match(markup(), /modal-delete-receipt/);
  assert.notEqual(button('取消').props.disabled, true);
  await change('选择管理节点', bNode.id);
  await act(async () => { void button('确认删除此凭据').props.onClick(); });
  await checkOuterActions('确认删除凭据', '添加节点');
  assert.equal(button('测试 SSH 连接').props.disabled, false);
  modalList = [savedByModal];
  await act(async () => finishModalDelete({ ok: true, value: { id: spareCredential.id } }));
  assert.match(markup(), new RegExp('凭据已删除：' + spareCredential.name));
  assert.equal(control('SSH 凭据').props.value, '');
  assert.equal(button('测试 SSH 连接').props.disabled, false);
  await click('取消');
  assert.deepEqual(modalWrites, [
    ['PATCH', modalCredential.id, { username: 'modal-update' }],
    ['DELETE', spareCredential.id], ['DELETE', spareCredential.id],
  ]);
  console.log('Node credentials modal: pending PATCH/DELETE keep inner component and response until settlement');

  await act(async () => renderer.unmount());
  const router = createMemoryRouter([{ path: '/nodes', element: React.createElement(NodesPage) }], {
    initialEntries: ['/nodes?detail=node%2Fone&quota=node%2Ftwo'],
  });
  const lists = [];
  const reads = [];
  const linkedClient = source => ({
    getPasswordPolicy: async () => ({ok:true, value:managedPolicy}),
    listNodes: () => new Promise(resolve => lists.push(resolve)),
    listCredentials: async () => ({ ok: true, value: [] }),
    getNodeHealthCards: async () => ({ ok: true, value: [] }),
    getNodeQuota: async () => ({ ok: false, error: { code: 'NOT_FOUND', message: 'absent' } }),
    getNodeTraffic: async () => ({ ok: false, error: { code: 'NOT_FOUND', message: 'absent' } }),
    getNodeDetail: id => new Promise(resolve => reads.push({ source, id, resolve })),
  });
  const a = linkedClient('A');
  const b = linkedClient('B');
  const other = { ...bNode, id: second.id, alias: 'other saved node' };
  const readTargets = (source, id) => reads.filter(read => read.source === source && read.id === id);
  const resolveList = value => act(async () => lists.shift()(value));
  const listed = (...nodes) => resolveList({ ok: true, value: nodes });
  const resolveDetails = (source, node, marker) => act(async () => {
    for (const read of readTargets(source, node.id).filter(read => !read.settled)) {
      read.settled = true;
      read.resolve({ ok: true, value: { node, observation: null, read_at: marker } });
    }
  });
  const linkedPage = client => React.createElement(ApiProvider, { client }, React.createElement(RouterProvider, { router }));
  const detailsPanels = () => renderer.root.findAllByProps({ 'aria-label': '节点已保存详情' });
  const statusText = () => renderer.root.findAllByProps({ role: 'status' }).map(status => status.children.join('')).join(' ');
  await act(async () => { renderer = create(linkedPage(a)); });
  assert.match(markup(), /正在读取节点/);
  assert.equal(reads.length, 0);
  await resolveList({ ok: false, error: { phase: 'fetch', cause: 'backend_error', message: 'list fixture failed' } });
  assert.match(markup(), /节点列表读取失败/);
  assert.equal(reads.length, 0);
  await click('刷新节点列表');
  await listed(other);
  assert.match(statusText(), /节点 node\/one 不可选/);
  assert.equal(renderer.root.findAllByProps({ id: 'node-quota' }).length, 1);
  assert.equal(detailsPanels().length, 0);
  assert.equal(readTargets('A', first.id).length, 0);
  assert.equal(readTargets('A', other.id).length, 1);

  await click('刷新节点列表');
  await listed(other, bNode);
  assert.equal(readTargets('A', first.id).length, 2); // row and linked panel have independent reads
  await act(async () => renderer.update(linkedPage(b)));
  assert.match(markup(), /正在读取节点/);
  assert.equal(detailsPanels().length, 0);
  await resolveDetails('A', bNode, 'late A detail');
  assert.doesNotMatch(markup(), /late A detail/);
  assert.equal(readTargets('B', first.id).length, 0);
  await listed(other, bNode);
  assert.equal(readTargets('B', first.id).length, 2);
  assert.equal(readTargets('B', other.id).length, 1);
  await act(async () => nodeRow(other.id).findAllByType('button').find(b => b.children.includes('详情')).props.onClick());
  assert.equal(router.state.location.search, '?detail=node%2Ftwo&row=node%2Ftwo');
  assert.equal(readTargets('B', other.id).length, 2);
  await resolveDetails('B', bNode, 'late linked detail');
  await resolveDetails('B', other, 'manual other detail');
  assert.doesNotMatch(markup(), /late linked detail/);
  assert.match(markup(), /manual other detail/);

  await act(async () => router.navigate('/nodes?detail=missing'));
  assert.match(statusText(), /节点 missing 不可选/);
  assert.equal(detailsPanels().length, 0);
  await act(async () => router.navigate('/nodes'));
  assert.equal(detailsPanels().length, 0);
  await act(async () => router.navigate('/nodes?detail=node%2Fone'));
  assert.equal(readTargets('B', first.id).length, 3);
  await click('关闭详情');
  assert.equal(router.state.location.search, '');
  await resolveDetails('B', bNode, 'late closed detail');
  assert.equal(detailsPanels().length, 0);
  await click('刷新节点列表');
  await listed(other, bNode);
  assert.equal(readTargets('B', first.id).length, 4); // row reread only
  assert.equal(detailsPanels().length, 0);

  await act(async () => router.navigate('/nodes?detail=node%2Fone'));
  assert.equal(readTargets('B', first.id).length, 5);
  await click('刷新节点列表');
  assert.equal(detailsPanels().length, 0);
  await resolveDetails('B', bNode, 'late removed detail');
  await listed(other);
  assert.match(statusText(), /节点 node\/one 不可选/);
  assert.equal(detailsPanels().length, 0);
  assert.equal(readTargets('B', first.id).length, 5);
  router.dispose();
  console.log('NodesPage component: current saved list gates linked detail, changing source/target and closing isolate reads PASS');

  await act(async () => renderer.unmount());
  const trafficNodes = [first, second, ...['missing', 'failed', 'error', 'wrong'].map(suffix => ({ ...first, id: `node/${suffix}` }))];
  const trafficReadAt = '2026-11-24T03:43:00Z';
  const countTime = '2026-11-24T03:39:10.123456789Z';
  const section = value => ({ value, error: null, duration_ns: '1000' });
  function trafficObservation(node, counts, receivedAt = '2026-11-24T03:42:47.251Z') {
    return { node_id: node.id, schema_version: 'snapshot.xui/v1', received_at: receivedAt, request_id: 'fixture-observation',
      system: section({}), xray: section({}), running_config: section(null), certificates: section([]), runtime_confirmation: null,
      traffic: section({ node_id: node.id, source: 'persisted_node_counters', node: counts, clients: [], inbounds: [], outbounds: [] }) };
  }
  const counts = { inbound_total: '9007199254740993123', outbound_total: '37', cycle_usage: '18', updated_at: countTime };
  const oldReceivedAt = '2026-11-24T03:40:00.001Z';
  const fixtureDetails = {
    [first.id]: trafficObservation(first, counts, oldReceivedAt),
    [second.id]: trafficObservation(second, { ...counts, inbound_total: '0', outbound_total: '0', cycle_usage: '0' }),
    'node/missing': trafficObservation(trafficNodes[2], null),
    'node/failed': { ...trafficObservation(trafficNodes[3], counts),
      traffic: { ...trafficObservation(trafficNodes[3], counts).traffic, error: 'traffic.read_failed' } },
    'node/wrong': trafficObservation(trafficNodes[5], counts),
  };
  fixtureDetails['node/wrong'].traffic.value.node_id = second.id;
  let holdFirst = false, finishPreviousTraffic;
  let finishPreviousQuota;
  const quotaValues = { [first.id]: '9223372036854775789', [second.id]: '0', 'node/error': '314159' };
  const quotaResponse = (id, bytes) => new Response(`{"ok":true,"request_id":"quota-read","data":{"node_id":${JSON.stringify(id)},"quota_bytes":${bytes},"node_usage_mode":"sum_in_out"}}`);
  const savedQuota = '9223372036854775697';
  const firstPolicyPath = '/api/v1/nodes/' + encodeURIComponent(first.id) + '/traffic-policy';
  let rejectQuotaSave = true;
  const trafficCalls = [];
  globalThis.fetch = async (path, options) => {
    trafficCalls.push([path, options]);
    if (trafficNodes.some(n => path === '/api/v1/nodes/' + encodeURIComponent(n.id) + '/onboarding/password-policy')) return response(managedPolicy);
    if (path === '/api/v1/nodes') return response(trafficNodes);
    if (path === '/api/v1/dashboard/nodes' || path === '/api/v1/credentials') return response([]);
    const quotaNode = trafficNodes.find(node => path === '/api/v1/nodes/' + encodeURIComponent(node.id) + '/traffic-policy');
    if (quotaNode) {
      if (path === firstPolicyPath && options.method === 'PATCH') {
        assert.equal(options.body, `{"quota_bytes":${savedQuota},"node_usage_mode":"sum_in_out"}`);
        if (rejectQuotaSave) return new Response(JSON.stringify({ ok: false, request_id: 'quota-rejected',
          error: { code: 'INVALID_ARGUMENT', message: 'quota save rejected' } }), { status: 400 });
        quotaValues[first.id] = savedQuota;
        return new Response(`{"ok":true,"request_id":"quota-saved","data":{"saved":true,"policy":{"node_id":${JSON.stringify(first.id)},"quota_bytes":${savedQuota},"node_usage_mode":"sum_in_out"},"sync":{"node_id":${JSON.stringify(first.id)},"policy_id":"policy-id","received":null,"transport_error":"policy.transport_failed"},"sync_error":{"code":"traffic.policy_sync_failed","message":"sync failed"}}}`);
      }
      assert.equal(options.method, 'GET');
      if (quotaNode.id === 'node/missing') return new Response(JSON.stringify({ ok: false, request_id: 'quota-missing', error: { code: 'NOT_FOUND', message: 'policy not found' } }), { status: 404 });
      if (quotaNode.id === 'node/failed') return new Response(JSON.stringify({ ok: false, request_id: 'quota-failed', error: { code: 'UNAVAILABLE', message: 'policy read failed' } }), { status: 503 });
      if (quotaNode.id === 'node/wrong') return quotaResponse(second.id, '987654321');
      if (quotaNode.id === first.id && holdFirst) return new Promise(resolve => { finishPreviousQuota = resolve; });
      return quotaResponse(quotaNode.id, quotaValues[quotaNode.id]);
    }
    const target = trafficNodes.find(node => path === '/api/v1/nodes/' + encodeURIComponent(node.id));
    assert.ok(target, path);
    assert.deepEqual(options, { method: 'GET', cache: 'no-store' });
    if (target.id === 'node/error') return new Response(JSON.stringify({ ok: false, request_id: 'detail-503',
      error: { code: 'UNAVAILABLE', message: 'saved record unavailable' } }), { status: 503 });
    if (target.id === first.id && holdFirst) return new Promise(resolve => { finishPreviousTraffic = resolve; });
    return response({ node: target, observation: fixtureDetails[target.id], read_at: trafficReadAt });
  };
  await act(async () => { renderer = create(page(restApiClient)); });
  const textContent = entry => typeof entry === 'string' ? entry : entry.children.map(textContent).join(' ');
  const renderedTraffic = id => textContent(nodeRow(id).findByProps({ 'aria-label': '代理业务用量' })).replace(/\s+/g, ' ');
  assert.match(renderedTraffic(first.id), /9007199254740993123 B.*37 B.*18 B/);
  assert.match(renderedTraffic(first.id), /计数更新（UTC）.*123456789Z.*历史观察（超过 90 秒）.*中心接收（UTC）.*03:40:00\.001Z/);
  assert.deepEqual(nodeRow(second.id).findByProps({ 'aria-label': '代理业务用量' }).findAllByType('dd').slice(0, 3)
    .map(entry => entry.children.join('')), ['0 B', '0 B', '0 B']);
  assert.doesNotMatch(renderedTraffic(second.id), /历史观察|9007199254740993123/);
  assert.match(renderedTraffic('node/missing'), /已保存观察缺少节点计数/);
  assert.match(renderedTraffic('node/failed'), /流量段采集失败.*traffic.read_failed/);
  assert.doesNotMatch(renderedTraffic('node/failed'), /9007199254740993123/);
  assert.match(renderedTraffic('node/error'), /用量读取失败.*UNAVAILABLE.*detail-503/);
  assert.match(renderedTraffic('node/wrong'), /节点计数来源不匹配/);
  assert.doesNotMatch(renderedTraffic('node/wrong'), /9007199254740993123/);
  const renderedQuota = id => textContent(nodeRow(id).findByProps({ 'aria-label': '中心额度 A' })).replace(/\s+/g, ' ');
  assert.match(renderedQuota(first.id), /中心额度 A.*9223372036854775789 B/);
  assert.match(renderedQuota(second.id), /中心额度 A.*0 B/);
  assert.match(renderedQuota('node/missing'), /未取得.*未配置/);
  assert.match(renderedQuota('node/failed'), /未取得.*读取失败/);
  assert.match(renderedQuota('node/error'), /314159 B/);
  assert.match(renderedQuota('node/wrong'), /未取得.*来源不匹配/);
  assert.doesNotMatch(renderedQuota('node/wrong'), /987654321/);
  assert.equal(trafficCalls.filter(([path]) => trafficNodes.some(n => path === '/api/v1/nodes/' + encodeURIComponent(n.id))).length, trafficNodes.length);

  holdFirst = true;
  await click('刷新节点列表');
  assert.match(renderedTraffic(first.id), /正在读取用量/);
  assert.match(renderedQuota(first.id), /正在读取/);
  holdFirst = false;
  fixtureDetails[first.id] = trafficObservation(first, { ...counts, cycle_usage: '42' });
  quotaValues[first.id] = '9007199254740995';
  await click('刷新节点列表');
  await act(async () => finishPreviousTraffic(response({ node: first, read_at: trafficReadAt,
    observation: trafficObservation(first, { ...counts, cycle_usage: '99' }) })));
  await act(async () => finishPreviousQuota(quotaResponse(first.id, '999')));
  assert.match(renderedTraffic(first.id), /42 B/);
  assert.doesNotMatch(renderedTraffic(first.id), /99 B/);
  assert.match(renderedQuota(first.id), /9007199254740995 B/);
  assert.doesNotMatch(renderedQuota(first.id), /999 B|9223372036854775789/);
  assert.equal(trafficCalls.every(([, options]) => options.method === 'GET'), true);
  console.log('Node list traffic and center quota: exact current/old/zero values and separate errors, mismatched and late responses PASS');

  await act(async () => nodeRow(first.id).findAllByType('button').find(b => b.children.includes('设置节点额度')).props.onClick());
  await change('节点额度 A（字节）', savedQuota);
  const quotaForm = () => control('保存节点额度 A');
  const submitQuota = () => act(async () => quotaForm().props.onSubmit({ preventDefault() {} }));
  const beforeRejectedSave = trafficCalls.length;
  await submitQuota();
  assert.deepEqual(trafficCalls.slice(beforeRejectedSave).map(([path, options]) => [path, options.method]), [[firstPolicyPath, 'PATCH']]);
  assert.match(renderedQuota(first.id), /9007199254740995 B/);
  assert.match(markup(), /策略操作失败/);

  rejectQuotaSave = false;
  const beforeConfirmedSave = trafficCalls.length;
  await submitQuota();
  assert.match(renderedQuota(first.id), /9223372036854775697 B/);
  assert.match(renderedQuota(second.id), /0 B/);
  assert.match(renderedTraffic(first.id), /42 B/);
  assert.match(markup(), /中心已保存/);
  assert.match(markup(), /远端回执未知，不能确认节点保存或执行/);
  assert.deepEqual(trafficCalls.slice(beforeConfirmedSave).map(([path, options]) => [path, options.method]), [
    [firstPolicyPath, 'PATCH'], [firstPolicyPath, 'GET'],
  ]);
  console.log('A center-confirmed quota save refreshes only its node row, even when remote sync fails');
} finally {
  if (renderer) await act(async () => renderer.unmount());
  globalThis.fetch = originalFetch;
  await vite.close();
}
