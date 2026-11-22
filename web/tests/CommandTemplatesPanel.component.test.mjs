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
 const template={id:'https-basic-status',version:'1',name:'HTTPS',parameters:['url','username','password'].map(name=>({name,label:name,type:'string',required:true,secret:name==='password',help:''})),effect:'request',output_policy:'status'};
 const reads=[],runs=[]; let settleRead,settleRun;
 const ok=value=>({ok:true,value});
 const api={listNodes:async()=>ok([node,{...node,id:'other'}]),listAvailableKernels:async()=>ok([]),getKernelDefault:async()=>({ok:false,error:{phase:'fetch',cause:'unavailable',message:'fixture'}}),listCommandPresets:async()=>ok([]),listCommandTemplates:async()=>ok([template]),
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
 const preview=()=>({node_id:node.id,template_id:template.id,template_version:'1',params:{url:input.url,username:input.username},display_command:'fixed curl',display_stdin:'public <secret>',effect:'from Node to HTTPS',output_policy:'status only',ssh_username:'actual-login'});
 const review=async()=>{const settle=await begin();await act(async()=>settle(ok(preview())));return button('确认执行模板').props.onClick;};

 const journal={
   ...template,id:'journal-unit',name:'Journal',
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
       return ok({...preview(),template_id:journal.id,params:journalParams,display_command:'journalctl',display_stdin:''});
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

 await act(async()=>{renderer=TestRenderer.create(wrap(api));});
 assert.equal(field('system-node').props.value,'');assert.equal(field('command-template').props.value,'');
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
 await act(async()=>{confirm();confirm();});assert.equal(runs.length,1);assert.deepEqual(runs[0],{n:node.id,id:template.id,input:{template_version:'1',params:input}});
 assert.equal(field('template-password').props.value,'');assert.equal((button('刷新 apt 索引')??button('正在提交…')).props.disabled,true);assert.equal(button('下载 Controller 备份包').props.disabled,true);
 await act(async()=>oldRefresh());await act(async()=>settleRun(ok({id:'late-task',node_id:node.id,kind:'node.command.template',status:'queued'})));assert.ok(!view().includes('late-task'));assert.equal(runs.length,1);
 await review();await act(async()=>{button('确认执行模板').props.onClick();});await act(async()=>settleRun(ok({id:'accepted-task',node_id:node.id,kind:'node.command.template',status:'queued'})));assert.ok(view().includes('accepted-task'));assert.equal(field('template-password').props.value,'');
 const settle=await begin();await act(async()=>renderer.unmount());await act(async()=>settle(ok(preview())));assert.equal(runs.length,2);
 console.log('Command templates System/confirm/account/ABA/pending/secret: PASS');
} finally {await vite.close();}
