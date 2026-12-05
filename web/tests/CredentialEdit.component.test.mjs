import assert from 'node:assert/strict';
import React from 'react';
import { act, create } from 'react-test-renderer';
import { createServer } from 'vite';
import { fileURLToPath } from 'node:url';
const vite = await createServer({ root: fileURLToPath(new URL('..', import.meta.url)), server: { middlewareMode: true, hmr: false }, optimizeDeps: { noDiscovery: true, include: [] }, appType: 'custom' });
let renderer;
try {
  const { testCredentialUpdateREST } = await vite.ssrLoadModule('/src/api/credential-update.test.ts'); await testCredentialUpdateREST(assert);
  const { CredentialEdit } = await vite.ssrLoadModule('/src/features/nodes/CredentialEdit.tsx');
  const { ApiProvider } = await vite.ssrLoadModule('/src/api/context.tsx');
  const first = { id: 'credential/one?#', name: 'safe one', type: 'password', updated_at: '2026-10-11T00:00:00Z' };
  const second = { ...first, id: 'credential/two', name: 'safe two' };
  let finish, delayed = false, failure = null, saved = [], invalidated = [], calls = [], cancelled = 0;
  const api = { kind: 'rest', updateCredential: async (id, patch) => { calls.push([id, patch]); return delayed ? new Promise(resolve => { finish = resolve; }) : failure ? { ok: false, error: failure } : { ok: true, value: { ...first, ...Object.fromEntries(Object.entries(patch).filter(([k]) => ['name', 'type'].includes(k))) } }; } };
  const tree = (credential = first, client = api) => React.createElement(ApiProvider, { client }, React.createElement(CredentialEdit, { credential, onSaved: v => saved.push(v), onCancel: () => cancelled++, onAuthChanged: id => invalidated.push(id), onPendingChange: () => {} }));
  const button = label => renderer.root.findAllByType('button').find(b => b.children.includes(label));
  const control = label => renderer.root.findByProps({ 'aria-label': label });
  const change = async (label,value) => act(async () => control(label).props.onChange({ target: { value } }));
  const click = async label => act(async () => button(label).props.onClick());
  const mount = async () => act(async () => { renderer = create(tree()); });
  await mount();
  assert.match(JSON.stringify(renderer.toJSON()), /编辑凭据 · safe one/);
  assert.equal(renderer.root.findAllByType('dialog').length, 1);
  assert.equal(control('替换 SSH 用户名').props.value,''); assert.equal(control('替换 SSH secret').props.value,'');
  assert.equal(button('保存凭据修改').props.disabled,true); await click('保存凭据修改'); assert.equal(calls.length,0);
  await change('替换 SSH secret','cancel'); await click('取消凭据编辑'); assert.equal(calls.length,0); assert.equal(control('替换 SSH secret').props.value,'');
  await act(async () => renderer.unmount()); await mount();
  await change('编辑凭据名称','next'); await click('保存凭据修改'); assert.deepEqual(calls.at(-1),[first.id,{name:'next'}]); assert.equal(invalidated.length,0);
  await change('编辑凭据类型','private_key'); await change('替换 SSH 用户名',' 用户 '); await change('替换 SSH secret',' PEM 私钥\n');
  failure = { phase:'fetch',cause:'backend_error',code:'INVALID_ARGUMENT',requestId:'literal-failure',message:'failed' }; await click('保存凭据修改');
  assert.equal(control('替换 SSH secret').props.value,' PEM 私钥\n'); assert.equal(control('替换 SSH 用户名').props.value,' 用户 '); assert.equal(invalidated.length,0);
  assert.match(JSON.stringify(renderer.toJSON()),/错误码：.*INVALID_ARGUMENT/); assert.match(JSON.stringify(renderer.toJSON()),/请求 ID：.*literal-failure/);
  failure = { phase:'network',cause:'unreachable',message:'unknown' }; const count=calls.length; await click('保存凭据修改'); assert.equal(calls.length,count+1);
  assert.match(JSON.stringify(renderer.toJSON()),/可能已保存/); assert.equal(control('替换 SSH secret').props.value,' PEM 私钥\n'); assert.deepEqual(invalidated,[first.id]);
  await act(async () => {}); assert.equal(calls.length,count+1);
  failure = null; await click('保存凭据修改'); assert.equal(control('替换 SSH secret').props.value,''); assert.equal(control('替换 SSH 用户名').props.value,'');
  for (const event of ['cancel','target','reread','api','unmount']) {
    await act(async () => renderer.unmount()); await mount(); delayed=true;
    await change('替换 SSH secret','late secret'); await act(async () => { button('保存凭据修改').props.onClick(); }); const n=saved.length;
    if(event==='cancel') {
      assert.equal(button('取消凭据编辑').props.disabled, true);
      await click('返回凭据清单');
    }
    else if(event==='target')await act(async()=>renderer.update(tree(second)));
    else if(event==='reread')await act(async()=>renderer.update(tree({...first})));
    else if(event==='api')await act(async()=>renderer.update(tree(first,{...api})));
    else await act(async()=>renderer.unmount());
    await act(async()=>finish({ok:true,value:first})); assert.equal(saved.length,n);
    if(event!=='unmount')assert.equal(control('替换 SSH secret').props.value,''); delayed=false;
  }
  console.log('Credential PATCH, input/error/unknown and late-save lifecycle checks passed');
} finally { if(renderer)await act(async()=>renderer.unmount()); await vite.close(); }
