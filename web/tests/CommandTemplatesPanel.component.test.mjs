import assert from 'node:assert/strict';
import { fileURLToPath } from 'node:url';
import React from 'react';
import TestRenderer from 'react-test-renderer';
import { createServer } from 'vite';
const vite = await createServer({ root:fileURLToPath(new URL('..',import.meta.url)), server:{middlewareMode:true},appType:'custom' });
try {
 const { ApiProvider } = await vite.ssrLoadModule('/src/api/context.tsx');
 const { SystemPage } = await vite.ssrLoadModule('/src/pages/SystemPage.tsx?templates');
 const node={id:'Juniper-node',alias:'Juniper',host:'fixture.test',sshPort:22,credentialId:'credential-ref',createdAt:'2026-11-15T00:00:00Z',updatedAt:'2026-11-15T00:00:00Z'};
 const template={id:'https-basic-status',version:'2',name:'HTTPS',parameters:['url','username','password'].map(name=>({name,label:name,type:'string',required:true,secret:name==='password',help:''})),effect:'request',output_policy:'status'};
 const reads=[],runs=[]; let settleRead,settleRun;
 const ok=value=>({ok:true,value});
 const api={listNodes:async()=>ok([{...node},{...node,id:'other'}]),listAvailableKernels:async()=>ok([]),getKernelDefault:async()=>({ok:false,error:{phase:'fetch',cause:'unavailable',message:'fixture'}}),listCommandPresets:async()=>ok([]),listCommandTemplates:async()=>ok([template]),
 previewCommandTemplate:(n,id,input)=>{reads.push({n,id,input:structuredClone(input)});return new Promise(r=>settleRead=r);},
 runCommandTemplate:(n,id,input)=>{runs.push({n,id,input:structuredClone(input)});return new Promise(r=>settleRun=r);}};
 const wrap=source=>React.createElement(ApiProvider,{client:source},React.createElement(SystemPage));
 const act=TestRenderer.act; let renderer;
 const button=name=>renderer.root.findAllByType('button').find(b=>b.children.join('')===name);
 const field=id=>renderer.root.findByProps({id});
 const change=async(id,value)=>act(async()=>field(id).props.onChange({target:{value}}));
 const view=()=>JSON.stringify(renderer.toJSON());
 const input={url:'https://fixture.test/?q="raw"',username:' Basic\\用户 ',password:' secret"\\独立 '};
 const fill=async()=>{await selectNode();await showTemplates();await change('command-template',template.id);for(const[n,v]of Object.entries(input))await change('template-'+n,v);};
 const begin=async()=>{await fill();await act(async()=>{button('核对模板命令').props.onClick();});return settleRead;};
 const preview=()=>({node_id:node.id,template_id:template.id,template_version:'2',params:{url:input.url,username:input.username},display_command:'fixed curl',display_stdin:'public <secret>',effect:'from Node to HTTPS',output_policy:'status only',ssh_username:'actual-login'});
 const review=async()=>{const settle=await begin();await act(async()=>settle(ok(preview())));return button('确认执行模板').props.onClick;};

 const journal={
   ...template,id:'journal-unit',version:'1',name:'Journal',
   parameters:['unit','lines'].map(name=>({name,label:name,type:'string',required:true,secret:false,help:''})),
 };
 const journalParams={unit:'fixture.service',lines:'3'};
 const selectJournal=()=>change('command-template',journal.id);
 const editLines=()=>change('template-lines',journalParams.lines);
 const click=async name=>act(async()=>button(name).props.onClick());
 const selectNode=async()=>{if(field('system-node').props.value!==node.id) await change('system-node',node.id);};
 const open=async name=>{
   if(!button(name)) await click('返回运维事项');
   await click(name);
 };
 const showTemplates=async()=>{
   if(!renderer.root.findAllByProps({id:'command-template'}).length) await open('受控命令模板');
 };
 const mount=async source=>act(async()=>{renderer=TestRenderer.create(wrap(source));});
 const writes=[];
 const unexpectedWrite=operation=>async()=>{writes.push(operation);return ok(null);};
 const savedPreset={id:'preset-selected',name:'Selected shortcut',command:'echo selected'};
 const presetClient={...api,listCommandPresets:async()=>ok([savedPreset]),
   rebootNode:unexpectedWrite('reboot'),deleteCommandPreset:unexpectedWrite('delete'),runCommandTemplate:unexpectedWrite('template')};
 await mount(presetClient);
 await selectNode();
 await open('重启节点');
 await click('核对重启影响');
 const staleReboot=button('确认重启节点').props.onClick;
 await act(async()=>{button('返回运维事项').props.onClick();await staleReboot();});
 await showTemplates();
 const staleTemplate=await review();
 await act(async()=>{button('返回运维事项').props.onClick();await staleTemplate();});
 await open('快捷命令与执行');
 await act(async()=>renderer.root.findByProps({type:'radio',name:'command-preset'}).props.onChange());
 await click('删除快捷命令');
 assert.deepEqual(renderer.root.findByProps({role:'dialog','aria-label':'确认删除快捷命令'}).findByType('p').children,
   [savedPreset.name,' · ',savedPreset.id]);
 const staleDelete=button('确认删除').props.onClick;
 await act(async()=>{button('返回运维事项').props.onClick();staleDelete();});
 await showTemplates();
 assert.equal(field('template-password').props.value,'');
 await act(async()=>{await staleTemplate();staleDelete();});
 assert.deepEqual(writes,[]);
 const delayedPreview=await begin();
 await open('快捷命令与执行');
 await showTemplates();
 await act(async()=>delayedPreview(ok(preview())));
 assert.equal(button('确认执行模板'),undefined,'A preview from a closed operation cannot revive the confirmation');
 await act(async()=>renderer.unmount());

 const savedTarget = { ...node, alias: 'Saved Node B', host: 'saved-b.example.test', sshPort: 29547 };
 const listError = { phase: 'network', cause: 'unreachable', message: 'Saved Node list could not be read' };
 const targetPreviews = [], targetRuns = [];
 let nodeReads = 0;
 let readNodes = async () => ok([node]);
 const targetClient = {
   ...api,
   listNodes: () => { nodeReads += 1; return readNodes(); },
   previewCommandTemplate: async (nodeId, templateId) => {
     targetPreviews.push([nodeId, templateId]);
     return ok(preview());
   },
   runCommandTemplate: async nodeId => {
     targetRuns.push(nodeId);
     return { ok: false, error: listError };
   },
 };
 await act(async () => { renderer = TestRenderer.create(wrap(targetClient)); });
 await fill();
 readNodes = async () => ok([{ ...node, id: 'other' }, savedTarget]);
 await click('核对模板命令');
 const freshDialog = renderer.root.findByProps({ role: 'dialog', 'aria-label': '确认模板命令' });
 const [targetRow, loginRow] = freshDialog.findAllByType('p');
 assert.equal(targetRow.children.join(''), '目标：Saved Node B · Juniper-node · saved-b.example.test:29547 ');
 assert.ok(loginRow.children.join('').includes(preview().ssh_username));
 assert.equal(field('system-node').props.value, node.id);
 assert.equal(field('system-node').findAllByType('option')[1].children.join(''), 'Juniper · fixture.test:22 · Juniper-node');
 assert.equal(nodeReads, 2);
 const oldTargetConfirm = button('确认执行模板').props.onClick;

 for (const [result, message] of [
   [{ ok: false, error: listError }, listError.message],
   [ok([{ ...node, id: 'other' }]), 'Selected Node is no longer saved'],
 ]) {
   readNodes = async () => result;
   await click('核对模板命令');
   assert.equal(button('确认执行模板'), undefined);
   assert.equal(button('核对模板命令').props.disabled, false);
   assert.ok(view().includes(message));
   assert.equal(field('template-username').props.value, input.username);
   assert.equal(field('template-password').props.value, '');
 }
 await act(async () => oldTargetConfirm());

 let settleNodes, pendingTargetReview;
 readNodes = () => new Promise(resolve => { settleNodes = resolve; });
 await act(async () => { pendingTargetReview = button('核对模板命令').props.onClick(); });
 assert.ok(button('正在核对…').props.disabled);
 await change('template-username', 'edited during target read');
 await act(async () => { settleNodes(ok([savedTarget])); await pendingTargetReview; });
 assert.equal(button('确认执行模板'), undefined);
 assert.equal(field('template-username').props.value, 'edited during target read');
 assert.deepEqual(targetPreviews, [[node.id, template.id]]);
 assert.deepEqual(targetRuns, []);
 await act(async () => renderer.unmount());

 await act(async()=>{renderer=TestRenderer.create(wrap(api));});
 assert.equal(field('system-node').props.value,'');await selectNode();await showTemplates();assert.equal(field('command-template').props.value,'');
 const settleWrongVersion = await begin();
 assert.deepEqual(reads.at(-1), { n: node.id, id: template.id, input: { template_version: '2', params: input } });
 await act(async () => settleWrongVersion(ok({ ...preview(), template_version: '1' })));
 assert.equal(button('确认执行模板'), undefined);
 assert.equal(runs.length, 0);
 let confirm=await review();
 assert.equal(field('template-password').props.type,'password');
 const dialog=renderer.root.findByProps({role:'dialog','aria-label':'确认模板命令'});
 const dialogText=JSON.stringify(dialog.toJSON?.()??dialog.children.map(c=>typeof c==='string'?c:c.props.children));
 for(const text of ['actual-login','SSH 登录账号','HTTPS Basic 用户名',node.alias,node.host,preview().display_stdin])assert.ok(dialogText.includes(text),text);
 assert.ok(!dialogText.includes(input.password));
 await act(async()=>button('取消模板执行').props.onClick());await act(async()=>confirm());assert.equal(runs.length,0);assert.equal(field('template-password').props.value,'');
 // Parameter ABA, re-read, Node/source ABA and other operations cannot revive a late preview.
 for(const invalidate of [
 async()=>{await change('template-username','changed');await change('template-username',input.username);},
 async()=>{await act(async()=>{button('正在核对…').props.onClick();});},
 async()=>{await change('system-node','other');await change('system-node',node.id);},
 async()=>act(async()=>button('刷新').props.onClick()),
 async()=>{await act(async()=>renderer.update(wrap({...api})));await act(async()=>renderer.update(wrap(api)));},
 async()=>open('重启节点'),
 ]){const settle=await begin();await invalidate();await act(async()=>settle(ok(preview())));assert.equal(button('确认执行模板'),undefined);}
 confirm=await review();const oldRefresh=button('刷新').props.onClick;
 await act(async()=>{confirm();confirm();});assert.equal(runs.length,1);assert.deepEqual(runs[0],{n:node.id,id:template.id,input:{template_version:'2',params:input}});
 assert.equal(field('template-password').props.value,'');assert.equal(button('核对模板命令').props.disabled,true);
 await act(async()=>oldRefresh());await act(async()=>settleRun(ok({id:'late-task',node_id:node.id,kind:'node.command.template',status:'queued'})));assert.ok(!view().includes('late-task'));assert.equal(runs.length,1);
 await review();await act(async()=>{button('确认执行模板').props.onClick();});await act(async()=>settleRun(ok({id:'accepted-task',node_id:node.id,kind:'node.command.template',status:'queued'})));assert.ok(view().includes('accepted-task'));assert.equal(field('template-password').props.value,'');
 const settle=await begin();await act(async()=>renderer.unmount());await act(async()=>settle(ok(preview())));assert.equal(runs.length,2);

 const acceptedJournal = { id: 'accepted /journal A?', node_id: node.id, kind: 'node.command.template', status: 'queued' };
 const unknownJournal = { ok: false, error: { phase: 'network', cause: 'unreachable', message: 'Template response was not received' } };
 const journalPreviews = [], journalRuns = [];
 let journalResult = unknownJournal;
 const attributionClient = {
   ...api,
   listCommandTemplates: async () => ok([journal]),
   previewCommandTemplate: async (id, templateId, request) => {
     journalPreviews.push([id, templateId, request]);
     return ok({ ...preview(), template_id: templateId, template_version: '1', params: request.params, display_command: 'journalctl', display_stdin: '' });
   },
   runCommandTemplate: async (id, templateId, request) => {
     journalRuns.push([id, templateId, request]);
     return journalResult;
   },
 };
 const submitJournal = async unit => {
   await change('template-unit', unit);
   await click('核对模板命令');
   await click('确认执行模板');
 };
 await act(async () => { renderer = TestRenderer.create(wrap(attributionClient)); });
 await change('system-node', node.id);
 await showTemplates();
 await selectJournal();
 await editLines();
 const templatePanel = renderer.root.findByProps({ 'aria-label': '受控命令模板' });
 const outcome = () => ({
   hints: templatePanel.findAllByProps({ className: 'error-block__title' }).map(title => title.children.join('')),
   links: templatePanel.findAllByType('a').map(link => [link.children.join(''), link.props.href]),
 });
 const acceptedLink = [['查看原模板任务 ' + acceptedJournal.id, '/tasks?task_id=accepted%20%2Fjournal%20A%3F']];
 await submitJournal('first-unknown.service');
 assert.deepEqual(outcome(), { hints: ['未确认模板结果'], links: [] });
 journalResult = ok(acceptedJournal);
 await submitJournal('accepted-a.service');
 assert.deepEqual(outcome(), { hints: [], links: acceptedLink });
 const acceptanceText = () => templatePanel.findAllByType('a')[0].parent.children[0];
 assert.equal(acceptanceText(), '任务已接受：');
 journalResult = unknownJournal;
 await submitJournal('unknown-b.service');
 assert.equal(field('template-unit').props.value, 'unknown-b.service');
 assert.equal(button('确认执行模板'), undefined);
 assert.deepEqual(outcome(), { hints: ['未确认模板结果'], links: acceptedLink });
 assert.equal(acceptanceText(), '先前任务已接受：');
 const expectedJournalRequests = ['first-unknown.service', 'accepted-a.service', 'unknown-b.service'].map(unit =>
   [node.id, journal.id, { template_version: journal.version, params: { ...journalParams, unit } }]);
 assert.deepEqual(journalPreviews, expectedJournalRequests);
 assert.deepEqual(journalRuns, expectedJournalRequests);
 await act(async () => { renderer.unmount(); });

 console.log('Command templates System/confirm/account/ABA/pending/secret: PASS');
} finally {await vite.close();}
