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
    importNodeDraft: (id, file, signal) => new Promise(resolve => requests.push({ id, file, signal, resolve })),
    copyInbound: forbid, copyOutbound: forbid, createRelay: forbid, bindHostnameToInbound: forbid, instantiateTemplate: forbid, createTemplate: forbid, updateTemplate: forbid, deleteTemplate: forbid,
  });
  let navigate, swap;
  function Harness() { const [api, setAPI] = React.useState(a); swap = setAPI; navigate = useNavigate(); return React.createElement(ApiProvider, { client: api }, React.createElement(Routes, null, React.createElement(Route, { path: '/xray', element: React.createElement(XrayPage) }), React.createElement(Route, { path: '/nodes/:nodeId/xray', element: React.createElement(XrayPage) }))); }
  const button = text => renderer.root.findAllByType('button').find(b => b.children.join('') === text);
  const field = label => renderer.root.findAll(n => n.props['aria-label'] === label && ['input','select','textarea'].includes(n.type))[0];
  const change = async (label, value) => { await act(async () => field(label).props.onChange({ target: { value } })); };
  const click = async text => { assert.ok(button(text), text); await act(async () => button(text).props.onClick()); };
  const texts = () => Object.fromEntries(['inbounds','outbounds','core','raw_patch'].map(g => [g, field(g).props.value]));
  const file = new File(['{"literal":"worker-file"}'], 'worker-file.json');
  const selectFile = async () => act(async () => field('Draft JSON file').props.onChange({ target: { files: [file], value: file.name } }));
  const mount = async component => { if (renderer) await act(async () => renderer.unmount()); await act(async () => { renderer = create(React.createElement(MemoryRouter, null, component)); }); };
  await act(async () => { renderer = create(React.createElement(MemoryRouter, { initialEntries: ['/nodes/worker-A/xray'] }, React.createElement(Harness))); });
  for (const [group,value] of Object.entries({ inbounds: 'invalid worker local', outbounds: '[{"id":"worker-unsaved"}]', core: '{"local":"worker"}', raw_patch: '{"present":true,"value":"worker"}' })) await change(group,value);
  const local = texts(), before = JSON.stringify(renderer.toJSON()); await selectFile(); assert.match(JSON.stringify(renderer.toJSON()), /unsaved local edits will be replaced/);
  await click('Cancel Draft import'); assert.equal(requests.length,0); assert.deepEqual(texts(),local); assert.equal(JSON.stringify(renderer.toJSON()),before);
  await selectFile(); await click('Import and save Draft'); const request = requests.at(-1); assert.equal(request.id,'worker-A'); assert.equal(request.file,file); assert.equal(field('core').props.disabled,true); assert.equal(button('Save Draft').props.disabled,true);
  await act(async () => request.resolve(ok(nullDraft))); assert.equal(field('inbounds').props.value,'null'); assert.equal(field('outbounds').props.value,'null'); assert.match(JSON.stringify(renderer.toJSON()), /Central Draft saved/); assert.ok(renderer.root.findAll(n => n.props['aria-label']==='Encrypted Relay').length); assert.equal(renderer.root.findAll(n => String(n.props['aria-label']).startsWith('Relay source inbound ')).length,0);
  await click('Copy saved inbound to another node'); assert.equal(field('Saved inbound copy source').findAllByType('option').length,1); assert.equal(button('Copy and save to target').props.disabled,true); await click('Cancel cross-node copy');
  await click('Copy saved outbound to another node'); assert.equal(field('Saved outbound copy source').findAllByType('option').length,1); assert.equal(button('Copy and save outbound to target').props.disabled,true); await click('Cancel cross-node outbound copy');
  // Ignored Abort and ABA must not accept old results or errors into the new editor.
  await selectFile(); await click('Import and save Draft'); const late=requests.at(-1);
  await act(async () => navigate('/nodes/worker-B/xray')); await act(async () => navigate('/nodes/worker-A/xray')); assert.equal(late.signal.aborted,true);
  await act(async () => late.resolve(ok(nullDraft))); assert.equal(field('inbounds').props.value,'[]');
  await selectFile(); await click('Import and save Draft'); const old=requests.at(-1); const b=Object.create(a); await act(async () => swap(b)); await act(async () => swap(a)); assert.equal(old.signal.aborted,true);
  await act(async () => old.resolve({ ok:false,error:{ phase:'fetch',cause:'backend_error',message:'old import error',code:'OLD' } })); assert.doesNotMatch(JSON.stringify(renderer.toJSON()),/old import error/);
  await change('inbounds','worker failure local'); await selectFile(); await click('Import and save Draft'); await act(async () => requests.at(-1).resolve({ ok:false,error:{phase:'fetch',cause:'backend_error',message:'safe import error',code:'API_BAD_JSON',requestId:'worker-fail'} })); assert.equal(field('inbounds').props.value,'worker failure local'); assert.match(JSON.stringify(renderer.toJSON()),/safe import error/);
  // A prepared existing editor is invalidated by successful import.
  await change('inbounds','[]'); await click('Add inbound'); const createBefore = renderer.root.findAll(n => n.props.role==='dialog').length; assert.ok(createBefore>0);
  await selectFile(); await click('Import and save Draft'); await act(async () => requests.at(-1).resolve(ok(nullDraft))); assert.equal(renderer.root.findAll(n => n.props.role==='dialog').length,0);
  const readonly = Object.assign(Object.create(a), { getDraft: async id => ok({ draft:{...nullDraft,node_id:id},node_clients:[] }) });
  const inbound = { id:'worker-in',tag:'worker-in',protocol:'vless',port:12443,transport:{Kind:'raw',Raw:{}},security:{Kind:'none'},sockopt:{} };
  const outbound = { id:'worker-out',tag:'worker-out',protocol:'freedom',sockopt:{} };
  for (const required of [false,true]) {
    const source={draft:{...saved,document:{...saved.document,inbounds:[inbound],outbounds:[{...outbound,...(required?{dependency_outbound_id:'dep',sockopt:{dialerProxy:'dial'},vless:{download_settings:{sockopt:{dialerProxy:'download'}}}}:{})}]}},node_clients:[]};
    await mount(React.createElement(CrossNodeOutboundCopyEditor,{client:readonly,view:source,disabled:false})); await click('Copy saved outbound to another node'); await change('Saved outbound copy source','worker-out'); await change('Cross-node outbound copy target','worker-B'); await change('Cross-node outbound copied tag','copy-tag'); assert.equal(button('Copy and save outbound to target').props.disabled,required);
    if(required) for(const label of ['Target dependency outbound','Target dialer proxy outbound','Target download dialer proxy outbound']) assert.equal(field(label).findAllByType('option').length,1);
  }
  await mount(React.createElement(CrossNodeInboundCopyEditor,{client:readonly,view:{draft:{...saved,document:{...saved.document,inbounds:[inbound]}},node_clients:[]},disabled:false})); await click('Copy saved inbound to another node'); await change('Saved inbound copy source','worker-in'); await change('Cross-node copy target','worker-B'); await change('Cross-node copied tag','worker-copy'); await change('Cross-node copied port','15443'); assert.equal(field('Target default outbound').props.value,'unselected'); assert.equal(button('Copy and save to target').props.disabled,true); await change('Target default outbound','id:'); assert.equal(button('Copy and save to target').props.disabled,false);
  await mount(React.createElement(HostnameBindingEditor,{client:readonly,nodeId:'worker-A',hostnames:[],profiles:[],requestPending:false,onRequestPending:()=>{}})); await click('Read saved TLS targets'); assert.equal(field('Binding inbound').findAllByType('option').length,1); assert.equal(field('Binding certificate position').findAllByType('option').length,1); assert.equal(button('Preview hostname binding').props.disabled,true);
  const views = [{id:'worker-template-in',type:'inbound',name:'worker in',version:1,references:{dialer_proxy_required:false}}, {id:'worker-template-out',type:'outbound',name:'worker out',version:1,references:{dependency_required:true,dialer_proxy_required:true,download_dialer_proxy_required:true}}, {id:'worker-template-free',type:'outbound',name:'worker free',version:1,references:{dependency_required:false,dialer_proxy_required:false,download_dialer_proxy_required:false}}];
  for (const v of views) Object.assign(v,{source:{node_id:'worker-A',draft_version:11,saved_at:saved.updated_at},environment:[],created_at:saved.created_at,updated_at:saved.updated_at,protocol:v.type==='inbound'?'vless':'freedom'});
  const templates=Object.assign(Object.create(readonly),{listTemplates:async()=>ok(views),getTemplate:async id=>ok(views.find(v=>v.id===id))});
  await mount(React.createElement(TemplatesWorkspace,{client:templates})); await change('Template source Node','worker-A'); assert.equal(field('Template source outbound').findAllByType('option').length,1);
  // Selecting a differently typed template resets target; each target is explicitly reread.
  await change('Current template','worker-template-in'); await change('Template target Node','worker-B'); await change('Template new tag','worker-template-new'); await change('Template new port','16443'); assert.equal(field('Template target default').props.value,''); assert.equal(field('Template target default').findAllByType('option').length,2); assert.equal(button('Instantiate and save inbound').props.disabled,true); await change('Template target default','__none__'); assert.equal(button('Instantiate and save inbound').props.disabled,false);
  await change('Current template','worker-template-out'); await change('Template target Node','worker-B'); await change('Template new tag','worker-template-new'); for(const label of ['Template target dependency','Template target dialer','Template target download dialer']) {assert.equal(field(label).props.value,'');assert.equal(field(label).findAllByType('option').length,1);} assert.equal(button('Instantiate and save outbound').props.disabled,true);
  await change('Current template','worker-template-free'); await change('Template target Node','worker-B'); await change('Template new tag','worker-template-new'); assert.equal(button('Instantiate and save outbound').props.disabled,false); assert.equal(mutations,0);
  console.log('Draft import components: PASS (cancel/pending/local/saved/ABA/source/forms, real Relay/Copy/Hostname/Templates null consumers, explicit/required selections; transport seams only)');
} finally { if(renderer)await act(async()=>renderer.unmount());delete globalThis.IS_REACT_ACT_ENVIRONMENT;await vite.close(); }
