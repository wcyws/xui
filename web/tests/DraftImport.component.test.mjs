import assert from 'node:assert/strict';
import { fileURLToPath } from 'node:url';
import React from 'react';
import { act, create } from 'react-test-renderer';
import { MemoryRouter, Routes, Route, useNavigate } from 'react-router-dom';
import { createServer } from 'vite';
const vite = await createServer({ root: fileURLToPath(new URL('..', import.meta.url)), server: { middlewareMode: true }, optimizeDeps: { noDiscovery: true, include: [] }, appType: 'custom' });
globalThis.IS_REACT_ACT_ENVIRONMENT = true;
let renderer;
try {
  const { ApiProvider } = await vite.ssrLoadModule('/src/api/context.tsx');
  const { unavailableApiClient } = await vite.ssrLoadModule('/src/api/unavailableApiClient.ts');
  const { XrayPage } = await vite.ssrLoadModule('/src/pages/XrayPage.tsx');
  const { CrossNodeInboundCopyEditor } = await vite.ssrLoadModule('/src/features/xray/CrossNodeInboundCopyEditor.tsx');
  const { CrossNodeOutboundCopyEditor } = await vite.ssrLoadModule('/src/features/xray/CrossNodeOutboundCopyEditor.tsx');
  const { HostnameBindingEditor } = await vite.ssrLoadModule('/src/features/certificates/HostnameBindingEditor.tsx');
  const { TemplatesWorkspace } = await vite.ssrLoadModule('/src/pages/TemplatesPage.tsx');
  const ok = value => ({ ok: true, value });
  const core = { core_type: '', target_version: '', api_address: '' };
  const saved = { node_id: 'worker-A', draft_version: 11, created_at: '2025-03-04T00:00:00Z', updated_at: '2025-03-04T00:00:00Z', last_applied_revision: 'worker-retained', document: { schema_version: 'xui-draft/v1', inbounds: [], outbounds: [], core, raw_patch: { present: false, value: null } } };
  const nullDraft = { ...saved, draft_version: 12, document: { ...saved.document, inbounds: null, outbounds: null, raw_patch: { present: true, value: null } } };
  const nodes = ['worker-A', 'worker-B'].map(id => ({ id, alias: id, host: 'local fixture', sshPort: 1, credentialId: 'fixture', createdAt: saved.created_at, updatedAt: saved.updated_at }));
  const requests = []; let mutations = 0;
  const forbid = () => { mutations++; throw new Error('readonly consumer performed mutation'); };
  const a = Object.assign(Object.create(unavailableApiClient), {
    listNodes: async () => ok(nodes), getDraft: async id => ok({ draft: { ...saved, node_id: id }, node_clients: [] }), listRelays: async () => ok([]), listTaskRecords: async () => ok([]), listRevisions: async () => ok([]),
    importNodeDraft: (id, file, signal, format) => new Promise(resolve => requests.push({ id, file, signal, format, resolve })),
    copyInbound: forbid, copyOutbound: forbid, createRelay: forbid, bindHostnameToInbound: forbid, instantiateTemplate: forbid, createTemplate: forbid, updateTemplate: forbid, deleteTemplate: forbid,
  });
  let navigate, swap;
  function Harness() { const [api, setAPI] = React.useState(a); swap = setAPI; navigate = useNavigate(); return React.createElement(ApiProvider, { client: api }, React.createElement(Routes, null, React.createElement(Route, { path: '/xray', element: React.createElement(XrayPage) }), React.createElement(Route, { path: '/nodes/:nodeId/xray', element: React.createElement(XrayPage) }))); }
  const button = text => renderer.root.findAllByType('button').find(b => b.children.join('') === text);
  const field = label => renderer.root.findAll(n => (n.props['aria-label'] === label || n.type === 'textarea' && n.props.name === label) && ['input','select','textarea'].includes(n.type))[0];
  const change = async (label, value) => { await act(async () => field(label).props.onChange({ target: { value } })); };
  const click = async text => { assert.ok(button(text), text); await act(async () => button(text).props.onClick()); };
  const texts = () => Object.fromEntries(['inbounds','outbounds','core','raw_patch'].map(g => [g, field(g).props.value]));
  const file = new File(['{"literal":"worker-file"}'], 'worker-file.json');
  const yamlFile = new File(['node_id: unrelated-source\ndocument: {inbounds: null, outbounds: null}\n'], 'explicit-yaml.json', { type: 'application/json' });
  const selectFile = async (selected = file) => act(async () => field(field('草稿导入格式').props.value === 'yaml' ? '草稿 YAML 文件' : '草稿 JSON 文件').props.onChange({ target: { files: [selected], value: selected.name } }));
  const mount = async component => { if (renderer) await act(async () => renderer.unmount()); await act(async () => { renderer = create(React.createElement(MemoryRouter, null, component)); }); };
  await act(async () => { renderer = create(React.createElement(MemoryRouter, { initialEntries: ['/nodes/worker-A/xray'] }, React.createElement(Harness))); });
  for (const [group,value] of Object.entries({ inbounds: 'invalid worker local', outbounds: '[{"id":"worker-unsaved"}]', core: '{"local":"worker"}', raw_patch: '{"present":true,"value":"worker"}' })) await change(group,value);
  const local = texts(), before = JSON.stringify(renderer.toJSON()); await selectFile(); assert.match(JSON.stringify(renderer.toJSON()), /本地未保存的修改将被替换/);
  await click('取消导入草稿'); assert.equal(requests.length,0); assert.deepEqual(texts(),local); assert.equal(JSON.stringify(renderer.toJSON()),before);
  assert.equal(field('草稿导入格式').props.value,'json'); await selectFile(); await change('草稿导入格式','yaml'); assert.equal(button('导入并保存草稿'),undefined); assert.deepEqual(texts(),local); assert.equal(requests.length,0); assert.ok(field('草稿 YAML 文件'));
  await selectFile(yamlFile); await change('草稿导入格式','json'); assert.equal(button('导入并保存草稿'),undefined); assert.deepEqual(texts(),local); assert.equal(JSON.stringify(renderer.toJSON()),before);
  await selectFile(); await click('导入并保存草稿'); const request = requests.at(-1); assert.equal(request.id,'worker-A'); assert.equal(request.file,file); assert.equal(request.format,'json'); assert.equal(field('core').props.disabled,true); assert.equal(button('保存草稿').props.disabled,true); assert.equal(field('草稿导入格式').props.disabled,true);
  await act(async () => request.resolve(ok(nullDraft))); assert.equal(field('inbounds').props.value,'null'); assert.equal(field('outbounds').props.value,'null'); assert.match(JSON.stringify(renderer.toJSON()), /中心已保存草稿/); assert.ok(renderer.root.findAll(n => n.props['aria-label']==='加密中转').length); assert.equal(renderer.root.findAll(n => String(n.props['aria-label']).startsWith('中转来源入站 ')).length,0);
  await click('将已保存的入站复制到另一节点'); assert.equal(field('复制来源入站').findAllByType('option').length,1); assert.equal(button('复制并保存至目标').props.disabled,true); await click('取消跨节点复制');
  await click('将已保存的出站复制到另一节点'); assert.equal(field('复制来源出站').findAllByType('option').length,1); assert.equal(button('复制出站并保存到目标节点').props.disabled,true); await click('取消跨节点复制出站');
  await change('草稿导入格式','yaml'); const yamlBefore = JSON.stringify(renderer.toJSON()), yamlTexts=texts(); await selectFile(yamlFile); assert.ok(renderer.root.findAll(n=>n.props['aria-label']==='确认草稿 YAML 导入').length); await click('取消导入草稿'); assert.equal(requests.length,1); assert.deepEqual(texts(),yamlTexts); assert.equal(JSON.stringify(renderer.toJSON()),yamlBefore);
  await selectFile(yamlFile); await click('导入并保存草稿'); const yamlRequest=requests.at(-1); assert.equal(yamlRequest.file,yamlFile); assert.equal(yamlRequest.format,'yaml'); assert.equal(yamlRequest.id,'worker-A'); assert.equal(yamlRequest.signal.aborted,false); assert.equal(field('草稿 YAML 文件').props.disabled,true); assert.equal(field('草稿导入格式').props.disabled,true);
  await act(async()=>yamlRequest.resolve(ok({...nullDraft,draft_version:13}))); assert.deepEqual(texts(),yamlTexts); assert.match(JSON.stringify(renderer.toJSON()),/中心已保存草稿/);
  // Ignored Abort and ABA must not accept old results or errors into the new editor.
  await selectFile(); await click('导入并保存草稿'); const late=requests.at(-1);
  await act(async () => navigate('/nodes/worker-B/xray')); await act(async () => navigate('/nodes/worker-A/xray')); assert.equal(late.signal.aborted,true);
  await act(async () => late.resolve(ok(nullDraft))); assert.equal(field('inbounds').props.value,'[]');
  await selectFile(); await click('导入并保存草稿'); const old=requests.at(-1); const b=Object.create(a); await act(async () => swap(b)); await act(async () => swap(a)); assert.equal(old.signal.aborted,true);
  await act(async () => old.resolve({ ok:false,error:{ phase:'fetch',cause:'backend_error',message:'old import error',code:'OLD' } })); assert.doesNotMatch(JSON.stringify(renderer.toJSON()),/old import error/);
  // Exercise the other result direction for both ABA targets with YAML selected.
  for(const target of ['节点','API']) {
    await change('草稿导入格式','yaml'); await selectFile(yamlFile); await click('导入并保存草稿'); const pending=requests.at(-1); assert.equal(pending.format,'yaml');
    if(target==='节点'){await act(async()=>navigate('/nodes/worker-B/xray'));await act(async()=>navigate('/nodes/worker-A/xray'));}
    else {await act(async()=>swap(b));await act(async()=>swap(a));}
    assert.equal(pending.signal.aborted,true); const current=texts();
    await act(async()=>pending.resolve(target==='节点'?{ok:false,error:{phase:'fetch',cause:'backend_error',message:'late YAML node error',code:'OLD'}}:ok(nullDraft)));
    assert.deepEqual(texts(),current);assert.doesNotMatch(JSON.stringify(renderer.toJSON()),/late YAML node error/);assert.equal(field('草稿导入格式').props.value,'json');
  }
  await change('inbounds','worker failure local'); await selectFile(); await click('导入并保存草稿'); await act(async () => requests.at(-1).resolve({ ok:false,error:{phase:'fetch',cause:'backend_error',message:'safe import error',code:'API_BAD_JSON',requestId:'worker-fail'} })); assert.equal(field('inbounds').props.value,'worker failure local'); assert.match(JSON.stringify(renderer.toJSON()),/safe import error/);
  // A prepared existing editor is invalidated by successful import.
  await change('inbounds','[]'); await click('添加入站'); const createBefore = renderer.root.findAll(n => n.props.role==='dialog').length; assert.ok(createBefore>0);
  await selectFile(); await click('导入并保存草稿'); await act(async () => requests.at(-1).resolve(ok(nullDraft))); assert.equal(renderer.root.findAll(n => n.props.role==='dialog').length,0);
  const readonly = Object.assign(Object.create(a), { getDraft: async id => ok({ draft:{...nullDraft,node_id:id},node_clients:[] }) });
  const inbound = { id:'worker-in',tag:'worker-in',protocol:'vless',port:12443,transport:{Kind:'raw',Raw:{}},security:{Kind:'none'},sockopt:{} };
  const outbound = { id:'worker-out',tag:'worker-out',protocol:'freedom',sockopt:{} };
  for (const required of [false,true]) {
    const source={draft:{...saved,document:{...saved.document,inbounds:[inbound],outbounds:[{...outbound,...(required?{dependency_outbound_id:'dep',sockopt:{dialerProxy:'dial'},vless:{download_settings:{sockopt:{dialerProxy:'download'}}}}:{})}]}},node_clients:[]};
    await mount(React.createElement(CrossNodeOutboundCopyEditor,{client:readonly,view:source,disabled:false})); await click('将已保存的出站复制到另一节点'); await change('复制来源出站','worker-out'); await change('跨节点复制出站目标','worker-B'); await change('目标出站标签','copy-tag'); assert.equal(button('复制出站并保存到目标节点').props.disabled,required);
    if(required) for(const label of ['目标依赖出站','目标拨号代理出站','目标下载拨号代理出站']) assert.equal(field(label).findAllByType('option').length,1);
  }
  await mount(React.createElement(CrossNodeInboundCopyEditor,{client:readonly,view:{draft:{...saved,document:{...saved.document,inbounds:[inbound]}},node_clients:[]},disabled:false})); await click('将已保存的入站复制到另一节点'); await change('复制来源入站','worker-in'); await change('跨节点复制目标','worker-B'); await change('目标入站标签','worker-copy'); await change('目标入站端口','15443'); assert.equal(field('目标默认出站').props.value,'unselected'); assert.equal(button('复制并保存至目标').props.disabled,true); await change('目标默认出站','id:'); assert.equal(button('复制并保存至目标').props.disabled,false);
  await mount(React.createElement(HostnameBindingEditor,{client:readonly,nodeId:'worker-A',hostnames:[],profiles:[],requestPending:false,onRequestPending:()=>{}})); await click('读取已保存的 TLS 目标'); assert.equal(field('绑定入站').findAllByType('option').length,1); assert.equal(field('绑定证书位置').findAllByType('option').length,1); assert.equal(button('预览主机名绑定').props.disabled,true);
  const views = [{id:'worker-template-in',type:'inbound',name:'worker in',version:1,references:{dialer_proxy_required:false}}, {id:'worker-template-out',type:'outbound',name:'worker out',version:1,references:{dependency_required:true,dialer_proxy_required:true,download_dialer_proxy_required:true}}, {id:'worker-template-free',type:'outbound',name:'worker free',version:1,references:{dependency_required:false,dialer_proxy_required:false,download_dialer_proxy_required:false}}];
  for (const v of views) Object.assign(v,{source:{node_id:'worker-A',draft_version:11,saved_at:saved.updated_at,...(v.type==='inbound'?{inbound_id:inbound.id}:{outbound_id:outbound.id})},environment:[],created_at:saved.created_at,updated_at:saved.updated_at,protocol:v.type==='inbound'?'vless':'freedom'});
  const templates=Object.assign(Object.create(readonly),{listTemplates:async()=>ok(views),getTemplate:async id=>ok(views.find(v=>v.id===id))});
  const templateField = label => renderer.root.find(node => ['input', 'select'].includes(node.type) &&
    (node.props['aria-label'] === label || node.parent?.type === 'label' && node.parent.children.includes(label)));
  const templateChange = (label, value) => act(async () => templateField(label).props.onChange({target:{value}}));
  const openTemplate = async name => {
    await click(name); await click('使用此模板');
    assert.equal(templateField('目标节点').props.value,'');
    await templateChange('目标节点','worker-B');
    await templateChange('新标签','worker-template-new');
  };
  const backToTemplates = async () => { await click('返回模板详情'); await click('返回模板清单'); };
  await mount(React.createElement(TemplatesWorkspace,{client:templates}));
  await click('新建模板'); await templateChange('来源节点','worker-A');
  assert.equal(templateField('来源出站').findAllByType('option').length,1);
  await click('返回模板清单');
  // Changing the definition requires an explicit new target read.
  await openTemplate('worker in'); await templateChange('新入站端口','16443');
  assert.equal(templateField('目标默认出站').props.value,'');
  assert.equal(templateField('目标默认出站').findAllByType('option').length,2);
  assert.equal(button('保存到目标草稿').props.disabled,true);
  await templateChange('目标默认出站','__none__');
  assert.equal(button('保存到目标草稿').props.disabled,false);
  await backToTemplates(); await openTemplate('worker out');
  for (const label of ['目标依赖出站','目标拨号代理','目标下载拨号代理']) {
    assert.equal(templateField(label).props.value,'');
    assert.equal(templateField(label).findAllByType('option').length,1);
  }
  assert.equal(button('保存到目标草稿').props.disabled,true);
  await backToTemplates(); await openTemplate('worker free');
  assert.equal(button('保存到目标草稿').props.disabled,false);
  assert.equal(mutations,0);
  console.log('Draft import components: PASS (JSON/YAML choice, format clears only File/confirmation, Cancel/pending/local/saved/Node-API ABA/forms, real read-only null consumers/explicit selections; focused API seams)');
} finally { if(renderer)await act(async()=>renderer.unmount());delete globalThis.IS_REACT_ACT_ENVIRONMENT;await vite.close(); }
