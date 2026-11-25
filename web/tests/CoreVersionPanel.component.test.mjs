import assert from 'node:assert/strict';
import {fileURLToPath} from 'node:url';
import React from 'react';
import {MemoryRouter} from 'react-router-dom';
import {act,create} from 'react-test-renderer';
import {createServer} from 'vite';
const vite=await createServer({root:fileURLToPath(new URL('..',import.meta.url)),server:{middlewareMode:true},optimizeDeps:{noDiscovery:true,include:[]},appType:'custom'});
let renderer;
try {
 globalThis.IS_REACT_ACT_ENVIRONMENT=true;
 const {CoreVersionPanel}=await vite.ssrLoadModule('/src/features/xray/CoreVersionPanel.tsx');
 const {submitCoreVersion}=await vite.ssrLoadModule('/src/features/xray/coreVersionFields.ts');
 const core='{"core_type":"xray","target_version":"26.7.28","api_address":"127.0.0.1:32511","extra":900719925474099312345,"decimal":2.370}';
 const versions={ok:true,value:{versions:[{version:'26.7.28',tag:'v26.7.28',prerelease:true},{version:'26.9.9',tag:'v26.9.9',prerelease:true},{version:'26.11.9',tag:'v26.11.9',prerelease:false}],read_at:'fixed-read'}};
 const changed=submitCoreVersion(core,'v26.11.9',versions.value.versions);
 assert.match(changed,/900719925474099312345/);assert.match(changed,/2\.370/);assert.match(changed,/127.0.0.1:32511/);assert.match(changed,/26\.11\.9/);
 assert.throws(()=>submitCoreVersion(core,'v26.11.10',versions.value.versions));
 const requests=[],busy=[],submits=[];let resolveVersions,resolvePost,resolveOfficial;
 const client={getCoreVersions:()=>new Promise(r=>resolveVersions=r),getOfficialCoreVersions:()=>new Promise(r=>resolveOfficial=r),installCore:(node,version)=>{requests.push({node,version});return new Promise(r=>resolvePost=r)}};
 let props={client,nodeId:'worker-fir-node',coreText:core,savedTarget:'26.7.28',disabled:false,onSubmit:s=>submits.push(s),onPending:b=>busy.push(b)};
 const tree=()=>React.createElement(MemoryRouter,null,React.createElement(CoreVersionPanel,props));
 await act(async()=>{renderer=create(tree())});
 const button=label=>renderer.root.findAllByType('button').find(n=>n.children.includes(label));
 const click=async label=>{assert.equal(button(label).props.disabled??false,false,label);await act(async()=>{button(label).props.onClick()})};
 const select=async value=>{await act(async()=>renderer.root.findByProps({'aria-label':'目标版本'}).props.onChange({target:{value}}))};
 const markup=()=>JSON.stringify(renderer.toJSON());
 await select('26.11.9');await act(async()=>resolveVersions(versions));
 await click('核对内核安装');await click('取消安装');assert.equal(requests.length,0);
 await click('将目标版本加入本地草稿');assert.equal(submits.length,1);assert.equal(submits[0],changed);assert.equal(requests.length,0);
 await click('核对内核安装');await select('26.7.28');await select('26.9.9');assert.equal(button('确认安装'),undefined);
 await click('核对内核安装');await click('确认安装');assert.deepEqual(requests,[{node:'worker-fir-node',version:'26.9.9'}]);assert.deepEqual(busy,[true]);assert.equal(button('核对内核安装').props.disabled,true);
 await select('26.7.28');await select('26.9.9');assert.deepEqual(busy,[true]);
 await act(async()=>resolvePost({ok:true,value:{id:'late-old-task',status:'queued',phase:'probe',payload:{}}}));assert.deepEqual(busy,[true,false]);assert.doesNotMatch(markup(),/late-old-task/);
 await click('核对内核安装');await click('刷新官方版本');await select('26.7.28');await select('26.9.9');await act(async()=>resolveOfficial({ok:true,value:{repository:'late-page',versions:[],read_at:'old'}}));assert.doesNotMatch(markup(),/late-page/);assert.equal(button('确认安装'),undefined);
 await click('核对内核安装');await click('确认安装');const post=resolvePost;
 await act(async()=>{props={...props,nodeId:'worker-fir-other',client:{...client}};renderer.update(tree())});
 await act(async()=>{props={...props,nodeId:'worker-fir-node',client};renderer.update(tree());resolveVersions(versions)});
 await act(async()=>post({ok:true,value:{id:'ABA-task',status:'queued',phase:'probe',payload:{}}}));assert.doesNotMatch(markup(),/ABA-task/);
 await act(async()=>resolveVersions(versions));
 await click('核对内核安装');await click('确认安装');
 await act(async()=>resolvePost({ok:true,value:{id:'exact/task',status:'queued',phase:'probe',payload:{}}}));
 const taskLink=renderer.root.findAllByType('a').find(n=>n.children.includes('打开原安装任务'));
 assert.equal(taskLink?.props.href,'/tasks?task_id=exact%2Ftask');
 // Pending ends only at the original POST settle, even after unmount.
 await select('26.9.9');await click('核对内核安装');await click('确认安装');const finalPost=resolvePost;assert.equal(busy.at(-1),true);
 await act(async()=>renderer.unmount());renderer=null;assert.equal(busy.at(-1),true);await act(async()=>finalPost({ok:true,value:{id:'closed-task'}}));assert.equal(busy.at(-1),false);
 const singboxVersions={versions:[{version:'1.14.4',tag:'v1.14.4',prerelease:false}],read_at:'2026-11-25T03:08:00Z'};
 const installTask={id:'singbox-task',node_id:'existing-node',kind:'node.core.install',status:'queued',phase:'probe',payload:{}};
 const singboxRequests=[];
 const runtimeObservation={received_at:'2026-11-25T03:09:00Z',xray:{error:null,value:{runtime:{pid:91},version:'26.7.28'}},running_config:{value:null}};
 const singboxClient={
   getCoreVersions:async selected=>({ok:true,value:selected==='sing-box'?singboxVersions:versions.value}),
   installCore:async(node,version,selected)=>{singboxRequests.push({node,version,core:selected});return {ok:true,value:installTask}},
   getTaskRecord:async id=>({ok:true,value:{...installTask,id,status:'succeeded',phase:'complete',payload:{core_type:'sing-box',actual_version:'1.14.4',outcome:'reused',installed:false,binary_path:'/opt/xui/cores/sing-box/1.14.4/sing-box'}}}),
   getNodeDetail:async()=>({ok:true,value:{observation:runtimeObservation,read_at:'2026-11-25T03:09:02Z'}}),
 };
 props={...props,client:singboxClient,nodeId:'existing-node',core:'sing-box',coreText:'{"core_type":"sing-box","target_version":"1.14.4","api_address":"127.0.0.1:9090"}',savedTarget:'26.7.28',savedCore:'xray'};
 await act(async()=>{renderer=create(tree())});
 await select('1.14.4'); await click('核对内核安装'); await click('取消安装'); assert.equal(singboxRequests.length,0);
 await click('核对内核安装'); await click('确认安装');
 assert.deepEqual(singboxRequests,[{node:'existing-node',version:'1.14.4',core:'sing-box'}]);
 await click('读取安装任务'); assert.match(markup(),/同版复用/); assert.match(markup(),/singbox-task/);
 await click('读取节点已保存的观测'); assert.match(markup(),/Xray 26\.7\.28/);
 console.log('CoreVersionPanel cancellation, lossless local Submit, selection/API/Node ABA and settled POST: PASS');
}finally{if(renderer)await act(async()=>renderer.unmount());delete globalThis.IS_REACT_ACT_ENVIRONMENT;await vite.close()}
