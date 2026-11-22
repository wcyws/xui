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
 const fill=async()=>{await change('system-node',node.id);await change('command-template',template.id);for(const[n,v]of Object.entries(input))await change('template-'+n,v);};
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
 const templateEdits=[
   {name:'selecting a template', prepare:async()=>{}, edit:selectJournal},
   {name:'editing a parameter', prepare:selectJournal, edit:editLines},
 ];
 const remainingConfirmations=[];
 for(const {name,prepare,edit} of templateEdits){
   const writes=[];
   const previewRequests=[];
   const source={
     ...api,
     listCommandTemplates:async()=>ok([journal,template]),
     previewCommandTemplate:async(nodeID,templateID,request)=>{
       previewRequests.push({nodeID,templateID,request});
       return ok({...preview(),template_id:journal.id,template_version:'1',params:journalParams,display_command:'journalctl',display_stdin:''});
     },
     rebootNode:()=>writes.push('reboot'),
     runCommandTemplate:()=>writes.push('run'),
   };
   await act(async()=>{renderer=TestRenderer.create(wrap(source));});
   await change('system-node',node.id);
   await prepare();
   await act(async()=>button('核对重启影响').props.onClick());
   const rebootDialog={role:'dialog','aria-label':'确认重启 Node'};
   assert.equal(renderer.root.findAllByProps(rebootDialog).length,1,name);
   const oldConfirm=button('确认重启 Node');
   assert.equal(oldConfirm.props.disabled,false,name);
   const staleConfirm=oldConfirm.props.onClick;
   await edit();
   const remaining=renderer.root.findAllByProps(rebootDialog).length;
   remainingConfirmations.push({name,dialogs:remaining,enabled:button('确认重启 Node')?.props.disabled===false});
   if(remaining===0) await act(async()=>staleConfirm());
   assert.deepEqual(previewRequests,[],name);
   assert.deepEqual(writes,[],name);
   await change('template-unit',journalParams.unit);
   if(field('template-lines').props.value!==journalParams.lines) await editLines();
   assert.equal(button('核对模板命令').props.disabled,false,name);
   await act(async()=>button('核对模板命令').props.onClick());
   assert.deepEqual(previewRequests,[{nodeID:node.id,templateID:journal.id,request:{template_version:'1',params:journalParams}}],name);
   assert.equal(button('确认执行模板').props.disabled,false,name);
   await act(async()=>button('取消模板执行').props.onClick());
   assert.equal(button('确认执行模板'),undefined,name);
   assert.deepEqual(writes,[],name);
   await act(async()=>renderer.unmount());
 }
 assert.deepEqual(remainingConfirmations,templateEdits.map(({name})=>({name,dialogs:0,enabled:false})));

 const click=async name=>act(async()=>button(name).props.onClick());
 const kernel={name:'linux-image-fixture',version:'1',architecture:'amd64'};
 const entry={entry_id:'fixture-entry',title:'Fixture kernel',release:'fixture',package:kernel};
 const templatePreview={...preview(),template_id:journal.id,template_version:'1',params:journalParams,display_command:'journalctl',display_stdin:''};
 const editCases=[
   ['确认升级系统包',async()=>{await change('system-upgrade-mode','upgrade');await click('核对升级影响');},'system-upgrade-mode','upgrade',templateEdits],
   ['确认安装',async()=>{await click('选择内核');await click('核对安装影响');},null,null,templateEdits,'已选择'],
   ['确认设置默认内核',async()=>{await click('选择默认项');await click('核对默认启动影响');},null,null,templateEdits,'已选择默认项'],
   ['确认执行命令',async()=>{await change('custom-command-text','true');await click('核对命令与影响');},'custom-command-text','true',[templateEdits[1]]],
   ['确认网络调优',async()=>{await change('network-tuning-preset','bbr-fq-tfo');await click('核对网络调优与影响');},'network-tuning-preset','bbr-fq-tfo',[templateEdits[1]]],
   ['确认停止与卸载',async()=>{await change('provider-cleanup-services','fixture.service');await click('准备清理与读取影响');await click('核对清理与影响');},'provider-cleanup-services','fixture.service',[templateEdits[1]]],
   ['确认 DD',async()=>{
     for(const [id,value] of [['dd-os','13'],['dd-disk','/dev/test-fixture'],['dd-release','v0.1.5'],['dd-core','26.9.9'],['dd-api','127.0.0.1:10085']]) await change(id,value);
     await click('核对重装影响');
   },'dd-disk','/dev/test-fixture',[templateEdits[1]]],
 ];
 const staleReviews=[];
 const enabledReviews=[];
 for(const [confirm,open,retainedField,retainedValue,edits,retainedSelection] of editCases){
   for(const {name,prepare,edit} of edits){
     const label=confirm+' / '+name;
     const writes=[];
     const rejectWrite=operation=>()=>{writes.push(operation);throw new Error('Unexpected component write: '+operation);};
     const previews=[];
     const source={
       ...api,
       listCommandTemplates:async()=>ok([journal,template]),
       listAvailableKernels:async()=>ok([kernel]),
       getKernelDefault:async id=>ok({node_id:id,status:'ready',snapshot:'a'.repeat(64),installed:[],entries:[entry],default:null,next_entry:null}),
       prepareProviderCleanup:async (id,selection)=>ok({node_id:id,selection,status:'ready',reasons:[],snapshot:'b'.repeat(64),before:{},apt_actions:[]}),
       previewCommandTemplate:async (id,kind,request)=>{previews.push({id,kind,request});return ok(templatePreview);},
       runSystemUpgrade:rejectWrite('upgrade'),
       installKernel:rejectWrite('install'),
       setDefaultKernel:rejectWrite('set default'),
       runCustomCommand:rejectWrite('command'),
       applyNetworkTuning:rejectWrite('tuning'),
       removeProviderBloat:rejectWrite('cleanup'),
       ddNode:rejectWrite('DD'),
       resumeNodeDD:rejectWrite('resume DD'),
       rebootNode:rejectWrite('reboot'),
       runCommandTemplate:rejectWrite('template'),
     };
     await act(async()=>{renderer=TestRenderer.create(wrap(source));});
     await change('system-node',node.id);
     await prepare();
     if(name==='editing a parameter') await change('template-unit',journalParams.unit);
     await open();
     const old=button(confirm);
     assert.equal(old.props.disabled,false,label);
     const captured=old.props.onClick;
     await act(()=>{
       // Trigger both in the same update so clearing the rendered dialog alone cannot pass.
       const id=name==='selecting a template'?'command-template':'template-lines';
       field(id).props.onChange({target:{value:id==='command-template'?journal.id:journalParams.lines}});
       void captured().catch(error=>assert.match(error.message,/^Unexpected component write:/));
     });
     if(button(confirm)?.props.disabled===false) enabledReviews.push(label);
     if(button(confirm) || writes.length) staleReviews.push({label,visible:!!button(confirm),writes});
     if(retainedField) assert.equal(field(retainedField).props.value,retainedValue,label);
     if(retainedSelection) assert.ok(button(retainedSelection),label);
     if(!writes.length){
       if(name==='selecting a template'){
         await change('template-unit',journalParams.unit);
         await change('template-lines',journalParams.lines);
       }
       assert.equal(field('template-unit').props.value,journalParams.unit,label);
       assert.equal(field('template-lines').props.value,journalParams.lines,label);
       assert.deepEqual(previews,[],label);
       await click('核对模板命令');
       assert.deepEqual(previews,[{id:node.id,kind:journal.id,request:{template_version:'1',params:journalParams}}],label);
       await click('取消模板执行');
       assert.equal(button('确认执行模板'),undefined,label);
       assert.deepEqual(writes,[],label);
     }
     await act(async()=>renderer.unmount());
   }
 }
 assert.deepEqual(enabledReviews,[]);
 assert.deepEqual(staleReviews,[]);

 const otherPreset={id:'preset-other',name:'Other shortcut',command:'echo other'};
 const savedPreset={id:'preset-selected',name:'Selected shortcut',command:'echo selected'};
 let presetReads=0;
 const deleteReviewWrites=[];
 const unexpectedWrite=operation=>async()=>{
   deleteReviewWrites.push(operation);
   return {ok:false,error:{phase:'network',cause:'unreachable',message:'Unexpected write in review test'}};
 };
 const presetClient={
   ...api,
   listCommandPresets:async()=>{presetReads+=1;return ok([otherPreset,savedPreset]);},
   deleteCommandPreset:unexpectedWrite('delete'),
   runCommandTemplate:unexpectedWrite('run'),
 };
 await act(async()=>{renderer=TestRenderer.create(wrap(presetClient));});
 const presetRadios=()=>renderer.root.findAllByType('input').filter(i=>i.props.name==='command-preset');
 await act(async()=>presetRadios()[1].props.onChange());
 const selectDelete=button('删除快捷命令').props.onClick;

 const oldTemplateConfirm=await review();
 assert.equal(button('确认删除'),undefined);
 assert.equal(button('确认执行模板').props.disabled,false);
 await click('删除快捷命令');
 const deleteDialog=renderer.root.findByProps({role:'dialog','aria-label':'确认删除快捷命令'});
 assert.deepEqual(deleteDialog.findByType('p').children,[savedPreset.name,' · ',savedPreset.id]);
 assert.equal(button('确认删除').props.disabled,false);
 assert.equal(Boolean(button('确认执行模板')),false,'Opening delete review must close the existing template confirmation');
 await act(async()=>oldTemplateConfirm());
 await click('取消删除');
 assert.equal(button('确认删除'),undefined);
 assert.equal(button('确认执行模板'),undefined);

 const sameUpdateConfirm=await review();
 let staleRun;
 await act(()=>{
   selectDelete();
   staleRun=sameUpdateConfirm();
 });
 await act(async()=>staleRun);
 assert.equal(button('确认执行模板'),undefined);
 await click('取消删除');

 const settlePendingPreview=await begin();
 assert.ok(button('正在核对…'));
 await click('删除快捷命令');
 await click('取消删除');
 await act(async()=>settlePendingPreview(ok(preview())));
 assert.equal(button('确认执行模板'),undefined,'A preview started before delete review must stay invalid after cancellation');
 assert.deepEqual(presetRadios().map(r=>r.props.checked),[false,true]);
 assert.ok(view().includes(savedPreset.name) && view().includes(savedPreset.command));
 assert.equal(presetReads,1);
 await review();
 await click('取消模板执行');
 assert.equal(button('确认执行模板'),undefined);
 assert.deepEqual(deleteReviewWrites,[]);

 await fill();
 await click('编辑快捷命令');
 await change('command-preset-name','Unsaved preset name');
 await change('command-preset-text','echo unsaved');
 await click('删除快捷命令');
 const reverseDelete=renderer.root.findByProps({role:'dialog','aria-label':'确认删除快捷命令'});
 assert.deepEqual(reverseDelete.findByType('p').children,[savedPreset.name,' · ',savedPreset.id]);
 const deleteConfirm=button('确认删除');
 assert.equal(deleteConfirm.props.disabled,false);
 const staleDelete=deleteConfirm.props.onClick;
 const startTemplateReview=button('核对模板命令').props.onClick;
 const readsBeforeReverse=reads.length;
 let pendingTemplateReview;
 await act(()=>{
   pendingTemplateReview=startTemplateReview();
   staleDelete();
 });
 assert.deepEqual({
   deletionVisible:Boolean(button('确认删除')),
   writes:deleteReviewWrites,
 },{deletionVisible:false,writes:[]},'Starting template review must revoke the existing deletion in the same update');
 assert.equal(reads.length,readsBeforeReverse+1);
 assert.ok(button('正在核对…'));
 await act(async()=>staleDelete());
 assert.deepEqual(deleteReviewWrites,[],'The captured delete cannot run while the preview is pending');
 await act(async()=>{settleRead(ok(preview()));await pendingTemplateReview;});
 assert.equal(button('确认执行模板').props.disabled,false);
 await click('取消模板执行');
 assert.equal(Boolean(button('确认删除')),false);
 assert.deepEqual(presetRadios().map(r=>r.props.checked),[false,true]);
 assert.equal(field('command-preset-name').props.value,'Unsaved preset name');
 assert.equal(field('command-preset-text').props.value,'echo unsaved');
 assert.equal(presetReads,1);

 await click('删除快捷命令');
 const reopenedDelete=renderer.root.findByProps({role:'dialog','aria-label':'确认删除快捷命令'});
 assert.deepEqual(reopenedDelete.findByType('p').children,[savedPreset.name,' · ',savedPreset.id]);
 assert.equal(button('确认删除').props.disabled,false);
 await act(async()=>staleDelete());
 assert.deepEqual(deleteReviewWrites,[],'Reopening the same record must not revive the earlier confirmation');
 await click('取消删除');
 assert.equal(Boolean(button('确认删除')),false);
 assert.ok(view().includes(savedPreset.name) && view().includes(savedPreset.command));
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
 assert.equal(field('system-node').findAllByType('option')[1].children.join(''), 'Juniper (Juniper-node)');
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
 assert.equal(field('system-node').props.value,'');assert.equal(field('command-template').props.value,'');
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
 async()=>act(async()=>button('Refresh').props.onClick()),
 async()=>{await act(async()=>renderer.update(wrap({...api})));await act(async()=>renderer.update(wrap(api)));},
 async()=>act(async()=>button('核对重启影响').props.onClick()),
 ]){const settle=await begin();await invalidate();await act(async()=>settle(ok(preview())));assert.equal(button('确认执行模板'),undefined);}
 confirm=await review();const oldRefresh=button('Refresh').props.onClick;
 await act(async()=>{confirm();confirm();});assert.equal(runs.length,1);assert.deepEqual(runs[0],{n:node.id,id:template.id,input:{template_version:'2',params:input}});
 assert.equal(field('template-password').props.value,'');assert.equal((button('刷新 apt 索引')??button('正在提交…')).props.disabled,true);assert.equal(button('下载 Controller 备份包').props.disabled,true);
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
