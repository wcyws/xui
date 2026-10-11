import assert from 'node:assert/strict';
import { fileURLToPath } from 'node:url';
import React from 'react';
import { act, create } from 'react-test-renderer';
import { createServer } from 'vite';

const vite = await createServer({ root: fileURLToPath(new URL('..', import.meta.url)), server: { middlewareMode: true, hmr: false }, optimizeDeps: { noDiscovery: true, include: [] }, appType: 'custom' });
const originalFetch = globalThis.fetch;
let renderer;
try {
  globalThis.IS_REACT_ACT_ENVIRONMENT = true;
  const { NodesPage } = await vite.ssrLoadModule('/src/pages/NodesPage.tsx');
  const { ApiProvider } = await vite.ssrLoadModule('/src/api/context.tsx');
  const { restApiClient } = await vite.ssrLoadModule('/src/api/restApiClient.ts');
  const timestamp = '2026-10-03T01:02:03Z';
  let finishCredentialSave, delayCredentialSave = false, credentialFailure = null, credentialListFailure = false, finishCredentialList, delayCredentialList = false;
  const credential = { id: 'credential/one', name: 'private', type: 'private_key', updated_at: timestamp };
  const first = { id: 'node/one', alias: 'one', host: 'saved.example', ssh_port: 2222, credential_id: credential.id, created_at: timestamp, updated_at: timestamp };
  const second = { ...first, id: 'node/two', alias: 'two' };
  let nodes = [second];
  const trusted = { endpoint: null, algorithm: 'ssh-ed25519', fingerprint: 'SHA256:old', version: '9007199254740993', confirmed: false };
  const observed = { endpoint: 'saved.example:2222', algorithm: 'ssh-ed25519', fingerprint: 'SHA256:new' };
  const details = { type: 'ssh_trust_confirmation_required', node_id: first.id, trusted, observed };
  let conflict = true, failCredential = true, finishTest;
  let delayed = false, failTask = false, finishSave, delayedSave = false, finishList, delayedList = false;
  let task = { id: 'task/exact', kind: 'node.bootstrap', node_id: first.id, status: 'queued', phase: 'queued', progress: 0, payload: { opaque: true }, created_at: timestamp, updated_at: timestamp };
  const calls = [];
  const response = (data, status = 200) => new Response(JSON.stringify({ ok: true, request_id: 'success', data }), { status });
  globalThis.fetch = async (path, options) => {
    calls.push([path, options]);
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
    if (options.method === 'PATCH') {
      if (delayedSave) return new Promise(resolve => { finishSave = resolve; });
      const patch = JSON.parse(options.body);
      nodes = nodes.map(n => n.id === first.id ? { ...n, ...patch } : n);
      const n = nodes.find(n => n.id === first.id);
      return response({ ID: n.id, Alias: n.alias, Host: n.host, SSHPort: n.ssh_port, CredentialID: n.credential_id, CreatedAt: timestamp, UpdatedAt: timestamp });
    }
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
  const button = (label) => renderer.root.findAllByType('button').find((b) => b.children.includes(label));
  const exactTask = () => {
    const receipt=renderer.root.findByProps({'aria-label':'本次 Bootstrap Task'});
    const fields=Object.fromEntries(receipt.findAllByType('dt').map(dt=>[dt.children.join(''),dt.parent.findByType('dd').children.join('')]));
    assert.equal(fields.id,task.id); assert.equal(fields.node_id,first.id);
  };
  const change = async (label, value) => { await act(async () => { control(label).props.onChange({ target: { value } }); }); };
  const click = async (label) => { assert.notEqual(button(label).props.disabled, true); await act(async () => { await button(label).props.onClick(); }); };
  await act(async () => { renderer = create(React.createElement(ApiProvider, { client: restApiClient }, React.createElement(NodesPage))); });
  assert.equal(calls.length, 3); // list plus two independent safe credential consumers
  await change('凭据名称', 'private'); await change('凭据类型', 'private_key'); await change('SSH 用户名', 'root'); await change('SSH secret', 'UTF-8 私钥\nline');
  await click('保存新凭据');
  assert.equal(control('SSH secret').props.value, 'UTF-8 私钥\nline');
  assert.match(markup(), /credential-failure|UNAVAILABLE/);
  failCredential = false; await click('保存新凭据');
  assert.deepEqual(JSON.parse(calls.at(-1)[1].body), { name: 'private', type: 'private_key', username: 'root', secret: 'UTF-8 私钥\nline' });
  assert.equal(control('SSH secret').props.value, '');
  await change('Node 名称', 'one'); await change('SSH 地址', first.host); await change('SSH 端口', '2222');
  await click('创建 Node');
  assert.deepEqual(JSON.parse(calls.find(([p,o]) => p === '/api/v1/nodes' && o.method === 'POST')[1].body), { alias: 'one', host: first.host, port: 2222, credential: credential.id });
  assert.equal(control('管理已有 Node').props.value, first.id);
  await change('SSH 地址', 'unsaved.example'); // Existing management still uses saved Node.
  await click('测试 SSH（fresh）');
  assert.match(markup(), /旧地址未记录|SHA256:old|SHA256:new/);
  const beforeCancel = calls.length;
  await click('取消确认'); assert.equal(calls.length, beforeCancel);
  await click('测试 SSH（fresh）');
  const beforeConfirm = calls.length;
  await click('确认此主机密钥');
  assert.equal(calls.length, beforeConfirm + 1); // no automatic test/install
  assert.deepEqual(JSON.parse(calls.at(-1)[1].body), { expected_version: trusted.version, ...observed });
  assert.match(markup(), /信任已保存，请再次测试 SSH/);
  assert.equal(button('开始 Bootstrap').props.disabled, true);
  await click('测试 SSH（fresh）');
  await change('Node release', 'v0.1.3'); await change('Core type', 'xray'); await change('Core version', '26.7.28');
  assert.equal(button('开始 Bootstrap').props.disabled, true);
  await change('Core API 地址', '127.0.0.1:19085');
  const beforeBootstrap = calls.length;
  await click('开始 Bootstrap'); assert.equal(calls.length, beforeBootstrap + 1);
  assert.deepEqual(JSON.parse(calls.at(-1)[1].body), { node_release: 'v0.1.3', core: { type: 'xray', version: '26.7.28', api_address: '127.0.0.1:19085' } });
  assert.doesNotMatch(markup(), /本次管理基础安装完成（managed）/);
  task = { ...task, status: 'failed', phase: 'unknown', payload: { outcome: 'unknown' } };
  await click('读取本次 Task'); assert.match(markup(), /结果未知；不要自动重放安装/);
  task = { ...task, status: 'failed', phase: 'probe' }; await click('读取本次 Task'); assert.match(markup(), /本次安装失败/);
  task = { ...task, status: 'succeeded', phase: 'completed' }; await click('读取本次 Task'); assert.match(markup(), /本次管理基础安装完成（managed）/);
  const beforeEdit = calls.length;
  await change('Core API 地址', '127.0.0.1:19086');
  assert.equal(calls.length, beforeEdit);
  assert.doesNotMatch(markup(), /本次管理基础安装完成（managed）/);
  assert.match(markup(), /task\/exact/);
  await click('读取本次 Task'); assert.match(markup(), /本次管理基础安装完成（managed）/);
  failTask = true; await click('读取本次 Task');
  assert.doesNotMatch(markup(), /本次管理基础安装完成（managed）/);
  assert.match(markup(), /task-failure/);
  failTask = false;
  // Same-ID credential edit is local; old Task retains its original association.
  await click('编辑此凭据'); assert.equal(button('编辑此 Node').props.disabled,true);
  assert.equal(button('测试 SSH（fresh）').props.disabled,true); assert.equal(control('替换 SSH secret').props.value,'');
  await change('编辑凭据名称','renamed safe'); const nameStart=calls.length; await click('保存凭据修改');
  assert.deepEqual(JSON.parse(calls[nameStart][1].body),{name:'renamed safe'});
  assert.equal(control('Core API 地址').props.value,'127.0.0.1:19086'); assert.match(markup(),/\\"auth\\": true/);
  exactTask();
  await click('编辑此凭据'); await change('替换 SSH 用户名','replacement'); await change('替换 SSH secret','raw 秘密\n');
  credentialFailure='failed'; await click('保存凭据修改');
  assert.equal(control('替换 SSH secret').props.value,'raw 秘密\n'); assert.equal(control('Core API 地址').props.value,'127.0.0.1:19086');
  assert.match(markup(),/credential-update-failure/); assert.match(markup(),/\\"auth\\": true/);
  credentialFailure='unknown'; const unknownStart=calls.length; await click('保存凭据修改'); assert.equal(calls.length,unknownStart+1);
  assert.match(markup(),/可能已保存/); assert.equal(control('替换 SSH secret').props.value,'raw 秘密\n');
  assert.equal(control('Core API 地址').props.value,''); assert.equal(button('开始 Bootstrap').props.disabled,true);
  assert.doesNotMatch(markup(),/SSH 测试完成/); exactTask();
  credentialFailure=null; credentialListFailure=true; await click('保存凭据修改');
  assert.match(markup(),/凭据已持久保存/); assert.match(markup(),/凭据列表重读失败/);assert.equal(button('创建 Node').props.disabled,true);const rejectedCreate=calls.length;await act(async()=>button('创建 Node').props.onClick());assert.equal(calls.length,rejectedCreate); assert.equal(control('SSH 凭据').props.value,credential.id); assert.match(markup(),/已保存凭据/); assert.equal(button('编辑此凭据').props.disabled,true);
  credentialListFailure=false; await click('重读凭据列表'); await click('编辑此凭据'); assert.equal(control('替换 SSH secret').props.value,''); await click('取消凭据编辑');
  conflict=true; await click('测试 SSH（fresh）'); assert.match(markup(),/SHA256:new/);
  await click('编辑此凭据'); await change('替换 SSH secret','new'); await click('保存凭据修改'); assert.doesNotMatch(markup(),/SHA256:new/);
  conflict=false; delayed=true; await act(async()=>{button('测试 SSH（fresh）').props.onClick();}); assert.equal(button('编辑此凭据').props.disabled,true);
  await act(async()=>finishTest()); delayed=false;
  await change('Node release','v0.1.3'); await change('Core type','xray'); await change('Core version','26.7.28'); await change('Core API 地址','127.0.0.1:19086');
  // A hidden editor cannot release the real server PATCH lock or resurrect old auth.
  for (const [hide,outcome] of [['cancel','success'],['reread','unknown'],['cancel','failure'],['target','failure'],['cancel','name']]) {
    await change('管理已有 Node',first.id); await change('SSH 凭据',credential.id);
    await click('测试 SSH（fresh）');await change('Node release','v0.1.3');await change('Core type','xray');await change('Core version','26.7.28');await change('Core API 地址','pending-preserved');
    await click('编辑此凭据');await change(outcome==='name'?'编辑凭据名称':'替换 SSH secret',outcome==='name'?'pending rename':'inflight secret');delayCredentialSave=true;
    const start=calls.length;await act(async()=>{button('保存凭据修改').props.onClick();});assert.equal(calls.length,start+1);
    if(hide==='cancel')await click('取消凭据编辑');
    else if(hide==='reread')await click('重读凭据列表');
    else await change('管理已有 Node',second.id);
    assert.equal(renderer.root.findAllByProps({'aria-label':'编辑已有凭据'}).length,0);
    assert.equal(button('测试 SSH（fresh）').props.disabled,true);assert.equal(button('开始 Bootstrap').props.disabled,true);assert.equal(button('编辑此凭据').props.disabled,true);assert.equal(button('编辑此 Node').props.disabled,true);assert.equal(calls.filter(([p])=>p.endsWith('/test-ssh')||p.endsWith('/bootstrap')).length,calls.slice(0,start).filter(([p])=>p.endsWith('/test-ssh')||p.endsWith('/bootstrap')).length);
    const result=(outcome==='success'||outcome==='name')?response({...credential,name:'late must not display'}):new Response(JSON.stringify({ok:false,request_id:'late-result',error:{code:'INVALID_ARGUMENT',message:'late rejected'}}),{status:outcome==='unknown'?502:400});
    // Unknown uses a malformed safe response rather than a definite backend rejection.
    await act(async()=>finishCredentialSave(outcome==='unknown'?new Response('broken',{status:200}):result));delayCredentialSave=false;
    assert.equal(button('测试 SSH（fresh）').props.disabled,false);assert.doesNotMatch(markup(),/late must not display|inflight secret/);
    if(outcome==='success'||outcome==='unknown'){assert.equal(control('Core API 地址').props.value,'');assert.doesNotMatch(markup(),/SSH 测试完成/);}else if(hide==='cancel'){assert.equal(control('Core API 地址').props.value,'pending-preserved');assert.equal(button('开始 Bootstrap').props.disabled,false);}exactTask();
  }
  await change('管理已有 Node',first.id);await click('测试 SSH（fresh）');await change('Node release','v0.1.3');await change('Core type','xray');await change('Core version','26.7.28');await change('Core API 地址','127.0.0.1:19086');
  // Existing accepted Task stays on its original Node after metadata Saves.
  await click('编辑此 Node');
  assert.equal(button('测试 SSH（fresh）').props.disabled, true);
  await change('编辑 Node 名称', 'saved alias'); await click('保存 Node 修改');
  assert.match(markup(), /管理目标：.*saved alias/);
  assert.match(markup(), /task\/exact/);
  assert.equal(control('Core API 地址').props.value, '127.0.0.1:19086');
  await click('测试 SSH（fresh）');
  conflict = true; await click('测试 SSH（fresh）'); assert.match(markup(), /SHA256:new/);
  await click('编辑此 Node'); await change('编辑 SSH 地址', 'changed.example'); await click('保存 Node 修改');
  assert.doesNotMatch(markup(), /SHA256:new|SSH 测试完成/);
  assert.equal(control('Core API 地址').props.value, '');
  assert.equal(button('开始 Bootstrap').props.disabled, true);
  assert.match(markup(), /task\/exact/);
  // A late request cannot attach its result to a different selected Node.
  delayed = true;
  let pending;
  await act(async () => { pending = button('测试 SSH（fresh）').props.onClick(); });
  assert.equal(button('编辑此 Node').props.disabled, true);
  await change('管理已有 Node', second.id);
  await act(async () => { finishTest(); await pending; });
  assert.doesNotMatch(markup(), /late Linux|本次管理基础安装完成（managed）/);
  assert.equal(button('开始 Bootstrap').props.disabled, true);
  assert.match(markup(), /task\/exact|原目标/);
  assert.equal(calls.filter(([p]) => p.endsWith('/bootstrap')).length, 1);
  // Actual page Refresh invalidates the editor while a server Save is in flight.
  delayedSave = true; await change('管理已有 Node', first.id); await click('编辑此 Node');
  await change('编辑 Node 名称', 'late save');
  await act(async () => { button('保存 Node 修改').props.onClick(); });
  await click('刷新 Node 列表');
  assert.equal(renderer.root.findAllByProps({ 'aria-label': '编辑已有 Node' }).length, 1);
  assert.equal(control('编辑 Node 名称').props.value, 'late save');
  assert.equal(button('保存 Node 修改').props.disabled, true);
  await change('编辑 Node 名称', 'new edit');
  await act(async () => finishSave(response({ ID: first.id, Alias: 'late save', Host: 'old', SSHPort: 22, CredentialID: credential.id, CreatedAt: timestamp, UpdatedAt: timestamp })));
  assert.equal(control('编辑 Node 名称').props.value, 'new edit');
  assert.doesNotMatch(markup(), /管理目标：.*late save/);
  await click('取消 Node 编辑');
  // Public page API replacement: pending/failed B cannot consume A targets,
  // credentials or management prerequisites, including a late A list response.
  delayed = false; delayedSave = false;
  await click('测试 SSH（fresh）'); assert.match(markup(), /SHA256:new/);
  await change('Node release', 'v0.1.3'); await change('Core type', 'xray');
  await change('Core version', '26.7.28'); await change('Core API 地址', 'old-api-input');
  await change('SSH 凭据', credential.id);
  await change('Clone source Node', first.id); await change('Clone new alias', 'clone');
  await change('Clone new host', 'clone.example'); await change('Clone credential', credential.id);
  await change('Clone Core APIAddress', '127.0.0.1:9000');
  assert.equal(button('克隆新节点').props.disabled, false);
  delayedList = true; await click('刷新 Node 列表');
  assert.equal(button('编辑此 Node').props.disabled, true); // pending list preserves inputs but cannot supply actions
  assert.equal(control('Core API 地址').props.value, 'old-api-input');
  let finishBList;
  const bCredentialReads = [];
  const bCalls = [];
  const bCredential = { ...credential, id: 'credential/B', name: 'safe B' };
  const bNode = { id: first.id, alias: 'owned by B', host: 'b.example', sshPort: 24, credentialId: bCredential.id, createdAt: timestamp, updatedAt: timestamp };
  const alternate = {
    ...restApiClient,
    listNodes: () => { bCalls.push(['list']); return new Promise(resolve => { finishBList = resolve; }); },
    listCredentials: () => { bCalls.push(['credentials']); return new Promise(resolve => { bCredentialReads.push(resolve); }); },
    updateNode: async (id, patch) => {
      bCalls.push(['save', id, patch]);
      return { ok: true, value: { ID: bNode.id, Alias: patch.alias, Host: bNode.host, SSHPort: bNode.sshPort, CredentialID: bCredential.id, CreatedAt: timestamp, UpdatedAt: timestamp } };
    },
    testNodeSSH: async id => { bCalls.push(['test', id]); return { ok: true, value: { auth: true, command: true } }; },
    getNodeQuota: async id => { bCalls.push(['quota', id]); return { ok: false, error: { code: 'NOT_FOUND', message: 'absent' } }; },
  };
  await act(async () => renderer.update(React.createElement(ApiProvider, { client: alternate }, React.createElement(NodesPage))));
  const noOldTargets = () => {
    assert.equal(button('编辑此 Node'), undefined);
    assert.equal(button('测试 SSH（fresh）'), undefined);
    assert.equal(button('克隆新节点').props.disabled, true);
    for (const label of ['管理已有 Node', 'Clone source Node', 'SSH 凭据', 'Clone credential']) {
      assert.equal(control(label).findAllByType('option').length, 1, label);
      assert.equal(control(label).props.value, '', label);
    }
    assert.equal(renderer.root.findAllByProps({ 'aria-label': '编辑已有 Node' }).length, 0);
    assert.doesNotMatch(markup(), /SHA256:new|old-api-input|saved alias/);
    assert.match(markup(), /task\/exact|原目标/);
    assert.equal(bCalls.some(([kind]) => ['save', 'test', 'quota'].includes(kind)), false);
  };
  noOldTargets(); assert.equal(button('刷新 Node 列表').props.disabled, true);
  assert.match(markup(), /正在读取凭据/);
  await act(async () => finishList(response([{ ...first, alias: 'late API A' }, second])));
  noOldTargets(); assert.doesNotMatch(markup(), /late API A/);
  await act(async () => finishBList({ ok: false, error: { phase: 'fetch', cause: 'unavailable', code: 'UNAVAILABLE', message: 'B list failed' } }));
  noOldTargets(); assert.match(markup(), /B list failed/);
  assert.equal(button('刷新 Node 列表').props.disabled, false);
  // Only B's subsequent real successful list permits a new explicit selection.
  await click('刷新 Node 列表'); noOldTargets();
  await act(async () => finishBList({ ok: true, value: [bNode] }));
  assert.equal(control('管理已有 Node').findAllByType('option').length, 2);
  await act(async () => bCredentialReads.splice(0).forEach(resolve => resolve({ ok: true, value: [bCredential] })));
  for (const label of ['SSH 凭据', 'Clone credential']) {
    assert.equal(control(label).findAllByType('option').length, 2);
    assert.equal(control(label).findAllByType('option')[1].props.value, bCredential.id);
    assert.equal(control(label).props.value, '');
  }
  await change('管理已有 Node', bNode.id);
  for (const label of ['Node release', 'Core type', 'Core version', 'Core API 地址']) assert.equal(control(label).props.value, '', label);
  assert.equal(button('开始 Bootstrap').props.disabled, true);
  assert.doesNotMatch(markup(), /SHA256:new|old-api-input|late API A/);
  assert.match(markup(), /task\/exact|原目标/);
  await click('编辑此 Node');
  assert.equal(button('保存 Node 修改').props.disabled, true); // B's credentials still loading
  // The latest consumer is the editor; resolve its safe list, then save B's Node.
  await act(async () => bCredentialReads.shift()({ ok: true, value: [bCredential] }));
  await change('编辑 Node 名称', 'saved to B'); await click('保存 Node 修改');
  assert.deepEqual(bCalls.filter(([kind]) => kind === 'save'), [['save', bNode.id, { alias: 'saved to B' }]]);
  assert.match(markup(), /管理目标：.*saved to B/);
  assert.equal(control('Core API 地址').props.value, '');
  assert.match(markup(), /task\/exact|原目标/);

  await act(async () => finishBList({ ok: true, value: [{ ...bNode, alias: 'saved to B' }] }));
  await click('测试 SSH（fresh）'); assert.match(markup(), /SSH 测试完成/);
  await change('Node release', 'v0.1.3'); await change('Core type', 'xray');
  await change('Core version', '26.7.28'); await change('Core API 地址', 'b-api-input');
  assert.equal(button('开始 Bootstrap').props.disabled, false);
  const third = { ...alternate, listNodes: async () => ({ ok: true, value: [bNode] }), listCredentials: async () => ({ ok: true, value: [bCredential] }) };
  await act(async () => renderer.update(React.createElement(ApiProvider, { client: third }, React.createElement(NodesPage))));
  assert.equal(control('管理已有 Node').props.value, '');
  await change('管理已有 Node', bNode.id);
  for (const label of ['Node release', 'Core type', 'Core version', 'Core API 地址']) assert.equal(control(label).props.value, '', label);
  assert.doesNotMatch(markup(), /SSH 测试完成|b-api-input/);
  assert.equal(button('开始 Bootstrap').props.disabled, true);
  assert.match(markup(), /task\/exact|原目标/);

  // A different credential Save cannot invalidate this Node's authentication UI.
  const unrelated={...bCredential,id:'unrelated-credential'};
  const unrelatedAPI={...third,listCredentials:async()=>({ok:true,value:[bCredential,unrelated]}),updateCredential:async(id,patch)=>({ok:true,value:{...unrelated,name:'unrelated saved'}})};
  await act(async()=>renderer.update(React.createElement(ApiProvider,{client:unrelatedAPI},React.createElement(NodesPage))));
  await change('管理已有 Node',bNode.id);await click('测试 SSH（fresh）');await change('Node release','v0.1.3');await change('Core type','xray');await change('Core version','26.7.28');await change('Core API 地址','unrelated-preserved');
  await change('SSH 凭据',unrelated.id);await click('编辑此凭据');await change('替换 SSH secret','unrelated new secret');
  assert.equal(button('测试 SSH（fresh）').props.disabled,false);await click('保存凭据修改');assert.equal(control('Core API 地址').props.value,'unrelated-preserved');assert.equal(button('开始 Bootstrap').props.disabled,false);exactTask();
  // Old API Save settlement cannot unlock or invalidate a new source, even A→B→A.
  let lateAPI;
  const oldAPI={...third,listCredentials:async()=>({ok:true,value:[bCredential]}),updateCredential:async()=>new Promise(resolve=>{lateAPI=resolve;})};
  await act(async()=>renderer.update(React.createElement(ApiProvider,{client:oldAPI},React.createElement(NodesPage))));
  await change('管理已有 Node',bNode.id);await change('SSH 凭据',bCredential.id);await click('编辑此凭据');await change('替换 SSH secret','old source secret');await act(async()=>{button('保存凭据修改').props.onClick();});
  await act(async()=>renderer.update(React.createElement(ApiProvider,{client:third},React.createElement(NodesPage))));
  await act(async()=>renderer.update(React.createElement(ApiProvider,{client:oldAPI},React.createElement(NodesPage))));
  await change('管理已有 Node',bNode.id);await click('测试 SSH（fresh）');await change('Node release','v0.1.3');await change('Core type','xray');await change('Core version','26.7.28');await change('Core API 地址','new-source-preserved');
  await act(async()=>lateAPI({ok:true,value:{...bCredential,name:'late old API'}}));assert.equal(control('Core API 地址').props.value,'new-source-preserved');assert.equal(button('开始 Bootstrap').props.disabled,false);assert.doesNotMatch(markup(),/late old API|old source secret/);
  // A/history state stays local across credential refresh and edit.
  const isolated = { ...third,
    listCredentials: async()=> delayCredentialList ? new Promise(resolve=>{finishCredentialList=resolve;}) : {ok:true,value:[bCredential]},
    getNodeQuota: async()=>({ok:true,value:{node_id:bNode.id,quota_bytes:'12',node_usage_mode:'sum_in_out'}}),
    getNodeTraffic: async()=>({ok:false,error:{phase:'fetch',cause:'backend_error',code:'UNAVAILABLE',message:'traffic unavailable'}}),
    updateCredential: async(id,patch)=>({ok:true,value:{...bCredential,...patch}}),
  };
  await act(async()=>renderer.update(React.createElement(ApiProvider,{client:isolated},React.createElement(NodesPage))));
  const aButton=renderer.root.findAllByType('button').find(b=>b.children[0]==='编辑 A · '); await act(async()=>aButton.props.onClick());
  await change('A quota bytes','789'); await change('SSH 凭据',bCredential.id); await click('编辑此凭据');
  await change('替换 SSH secret','local secret'); await click('重读凭据列表');
  assert.equal(renderer.root.findAllByProps({'aria-label':'编辑已有凭据'}).length,0);assert.equal(control('A quota bytes').props.value,'789');
  exactTask();
  delayCredentialList=true; await act(async()=>{button('重读凭据列表').props.onClick();});const stale=finishCredentialList;
  assert.equal(button('创建 Node').props.disabled,true);const pendingCreate=calls.length;await act(async()=>button('创建 Node').props.onClick());assert.equal(calls.length,pendingCreate);
  delayCredentialList=false;await click('重读凭据列表');await act(async()=>stale({ok:true,value:[{...bCredential,name:'late stale credential'}]}));
  assert.doesNotMatch(markup(),/late stale credential/);assert.equal(control('A quota bytes').props.value,'789');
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
  await act(async () => renderer.update(React.createElement(ApiProvider, { client: deletionAPI }, React.createElement(NodesPage))));
  await change('管理已有 Node', bNode.id); await click('测试 SSH（fresh）');
  await change('Node release', 'v0.1.3'); await change('Core type', 'xray'); await change('Core version', '26.7.28'); await change('Core API 地址', 'delete-input-preserved');
  await change('A quota bytes', '789');
  const aBeforeDelete = renderer.root.findByProps({ 'aria-label': 'A quota bytes' }).parent.parent;
  await change('SSH 凭据', disposable.id); await click('删除此凭据'); await click('取消凭据删除');
  await click('删除此凭据'); await click('确认删除此凭据'); assert.match(markup(), /delete-refusal/); exactTask();
  assert.equal(control('Core API 地址').props.value, 'delete-input-preserved'); assert.equal(button('开始 Bootstrap').props.disabled, false);
  refuseDelete = false; await click('确认删除此凭据'); exactTask();
  assert.equal(control('Core API 地址').props.value, 'delete-input-preserved'); assert.equal(button('开始 Bootstrap').props.disabled, false); assert.match(markup(), /SSH 测试完成/);
  assert.equal(control('A quota bytes').props.value, '789'); assert.equal(control('A quota bytes').parent.parent, aBeforeDelete);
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
  await act(async () => renderer.update(React.createElement(ApiProvider, { client: trustDeletionAPI }, React.createElement(NodesPage))));
  await change('管理已有 Node', bNode.id); await click('测试 SSH（fresh）');
  await change('Node release', 'v0.1.3'); await change('Core type', 'xray'); await change('Core version', '26.7.28'); await change('Core API 地址', 'trust-delete-input'); await change('A quota bytes', '790');
  const trustBefore = renderer.root.findByProps({ 'aria-label': 'SSH 信任确认' });
  const trustMarkup = JSON.stringify(trustBefore.findAllByType('dd').map(x => x.children));
  const preservedChallenge = () => {
    const current = renderer.root.findByProps({ 'aria-label': 'SSH 信任确认' });
    assert.equal(current, trustBefore); assert.equal(JSON.stringify(current.findAllByType('dd').map(x => x.children)), trustMarkup);
    assert.equal(button('确认此主机密钥').props.disabled, false); exactTask();
    assert.equal(control('Core API 地址').props.value, 'trust-delete-input'); assert.equal(control('A quota bytes').props.value, '790');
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
} finally {
  if (renderer) await act(async () => renderer.unmount());
  globalThis.fetch = originalFetch;
  await vite.close();
}
