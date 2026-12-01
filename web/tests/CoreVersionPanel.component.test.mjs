import assert from 'node:assert/strict';
import {readFileSync} from 'node:fs';
import {join} from 'node:path';
import {fileURLToPath} from 'node:url';
import React from 'react';
import {MemoryRouter} from 'react-router-dom';
import {act,create} from 'react-test-renderer';
import {createServer} from 'vite';
const vite=await createServer({root:fileURLToPath(new URL('..',import.meta.url)),server:{middlewareMode:true},optimizeDeps:{noDiscovery:true,include:[]},appType:'custom'});
let renderer;
const originalFetch=globalThis.fetch;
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
 const singboxVersions={versions:[{version:'1.14.3',tag:'v1.14.3',prerelease:false},{version:'1.14.4',tag:'v1.14.4',prerelease:false},{version:'1.14.5',tag:'v1.14.5',prerelease:false}],read_at:'2026-11-25T03:08:00Z'};
 const installTask={id:'singbox-task',node_id:'existing-node',kind:'node.core.install',status:'queued',phase:'probe',payload:{}};
 const singboxRequests=[];
 const runtimeObservation={received_at:'2026-11-25T03:09:00Z',xray:{error:null,value:{runtime:{pid:91},version:'26.7.28'}},running_config:{value:null}};
 const singboxClient={
   getCoreVersions:async selected=>({ok:true,value:selected==='sing-box'?singboxVersions:versions.value}),
   installCore:async(node,version,selected)=>{singboxRequests.push({node,version,core:selected});return {ok:true,value:version==='1.14.3'?{...installTask,id:'singbox-1143-task'}:installTask}},
   getTaskRecord:async id=>{const installed=id==='singbox-1143-task',version=installed?'1.14.3':'1.14.4';return {ok:true,value:{...installTask,id,status:'succeeded',phase:'complete',payload:{core_type:'sing-box',actual_version:version,outcome:installed?'installed':'reused',installed,binary_path:`/opt/xui/cores/sing-box/${version}/sing-box`}}}},
   getNodeDetail:async()=>({ok:true,value:{observation:runtimeObservation,read_at:'2026-11-25T03:09:02Z'}}),
 };
 props={...props,client:singboxClient,nodeId:'existing-node',core:'sing-box',coreText:'{"core_type":"sing-box","target_version":"1.14.4","api_address":"127.0.0.1:9090"}',savedTarget:'26.7.28',savedCore:'xray'};
 await act(async()=>{renderer=create(tree())});
 const beforeSingboxSubmits=submits.length;
 await select('v1.14.3');
 assert.equal(button('将目标版本加入本地草稿').props.disabled,true);
 assert.throws(()=>submitCoreVersion(props.coreText,'1.14.3',singboxVersions.versions,'sing-box'));
 assert.throws(()=>submitCoreVersion(props.coreText,'v1.14.3',singboxVersions.versions,'sing-box'));
 await click('核对内核安装'); await click('取消安装'); assert.equal(singboxRequests.length,0);
 await click('核对内核安装'); await click('确认安装');
 assert.deepEqual(singboxRequests,[{node:'existing-node',version:'1.14.3',core:'sing-box'}]);
 assert.equal(renderer.root.findAllByType('a').find(n=>n.children.includes('打开原安装任务'))?.props.href,'/tasks?task_id=singbox-1143-task');
 await click('读取安装任务'); assert.match(markup(),/新安装/);
 assert.equal(submits.length,beforeSingboxSubmits);
 await select('1.14.4'); await click('将目标版本加入本地草稿');
 assert.equal(submits.length,beforeSingboxSubmits+1);
 assert.equal(JSON.parse(submits.at(-1)).target_version,'1.14.4');
 await click('核对内核安装'); await click('取消安装'); assert.equal(singboxRequests.length,1);
 await click('核对内核安装'); await click('确认安装');
 assert.deepEqual(singboxRequests,[{node:'existing-node',version:'1.14.3',core:'sing-box'},{node:'existing-node',version:'1.14.4',core:'sing-box'}]);
 await click('读取安装任务'); assert.match(markup(),/同版复用/);
 await select('v1.14.5'); await click('将目标版本加入本地草稿');
 assert.equal(submits.length,beforeSingboxSubmits+2);
 assert.deepEqual(JSON.parse(submits.at(-1)),{core_type:'sing-box',target_version:'1.14.5',api_address:'127.0.0.1:9090'});
 assert.equal(singboxRequests.length,2);
 assert.ok(renderer.root.findAllByType('p').some(p=>p.children.filter(x=>typeof x==='string').join('').includes('历史安装任务 singbox-task')));
 assert.match(markup(),/不代表现存文件/);
 await click('读取节点已保存的观测'); assert.match(markup(),/Xray 26\.7\.28/);
 console.log('CoreVersionPanel cancellation, lossless local Submit, selection/API/Node ABA and settled POST: PASS');
 await act(async()=>renderer.unmount()); renderer=null;

 const managementRelease='management-v0.1.7-pm07.17';
 const managementTask={id:'same/management-task',node_id:'existing-node',kind:'node.management.update',status:'queued',phase:'queued',payload:{}};
 const managementRequests=[], managementReads=[];
 let settleManagement;
 const managementClient={...singboxClient,
  getCoreVersions:async()=>({ok:true,value:{...singboxVersions,
    versions:[...singboxVersions.versions,{version:'1.14.6',tag:'v1.14.6',prerelease:false}],
    management_update:{node_release:managementRelease,source_node_release:'v0.1.7-pm07.16'}}}),
  updateNodeManagement:(node,tag)=>{managementRequests.push({node,tag});return new Promise(resolve=>{settleManagement=resolve})},
  getTaskRecord:async id=>{managementReads.push(id);return {ok:true,value:{...managementTask,status:'failed',phase:'unknown',payload:{outcome:'unknown'}}}},
 };
 props={...props,client:singboxClient,nodeId:'existing-node'};
 await act(async()=>{renderer=create(tree())});
 assert.equal(button('核对节点管理更新'),undefined);
 await act(async()=>{props={...props,client:managementClient};renderer.update(tree())});
 await click('核对节点管理更新');
 assert.match(markup(),/existing-node.*CLI 与 Agent.*v0\.1\.7-pm07\.16.*management-v0\.1\.7-pm07\.17/);
 await click('取消管理更新'); assert.equal(managementRequests.length,0);
 await click('核对节点管理更新');
 const oldConfirm=button('确认更新管理组件').props.onClick;
 await act(async()=>{props={...props,nodeId:'another-node'};renderer.update(tree())});
 await act(async()=>{oldConfirm()}); assert.equal(managementRequests.length,0);
 await act(async()=>{props={...props,nodeId:'existing-node'};renderer.update(tree())});
 await click('核对节点管理更新');
 const confirm=button('确认更新管理组件').props.onClick;
 await act(async()=>{confirm();confirm()});
 assert.deepEqual(managementRequests,[{node:'existing-node',tag:managementRelease}]);
 await act(async()=>settleManagement({ok:true,value:managementTask}));
 assert.equal(renderer.root.findAllByType('a').find(n=>n.children.includes('打开原管理更新任务'))?.props.href,'/tasks?task_id=same%2Fmanagement-task');
 await click('读取管理更新任务');
 assert.deepEqual(managementReads,['same/management-task']); assert.match(markup(),/结果未知/);
 await click('核对节点管理更新');await click('确认更新管理组件');const lateManagement=settleManagement;
 await act(async()=>{props={...props,nodeId:'another-node'};renderer.update(tree())});
 await act(async()=>{props={...props,nodeId:'existing-node'};renderer.update(tree())});
 await act(async()=>lateManagement({ok:true,value:{...managementTask,id:'late-management'}}));
 assert.doesNotMatch(markup(),/late-management/);
 await select('v1.14.6'); await click('将目标版本加入本地草稿');
 assert.deepEqual(JSON.parse(submits.at(-1)),{core_type:'sing-box',target_version:'1.14.6',api_address:'127.0.0.1:9090'});
 assert.equal(singboxRequests.length,2);
 await click('核对内核安装'); await click('确认安装');
 assert.deepEqual(singboxRequests.at(-1),{node:'existing-node',version:'1.14.6',core:'sing-box'});
 await act(async()=>renderer.unmount()); renderer=null;
 console.log('Management update uses current Node, Cancel sends zero commands, one confirm binds the exact Task, and 1.14.6 uses the original install: PASS');

 const {restApiClient}=await vite.ssrLoadModule('/src/api/restApiClient.ts');
 const existingTarget='management-v0.1.7-pm07.18';
 const choiceFixture={read_at:'2026-11-28T03:00:00Z',versions:[
  {version:'1.14.6',tag:'v1.14.6',source_commit:'a713aee3058f97f3facc98e85244a3e73c82dca1',prerelease:false,release_id:460843657},
 ],management_update:{node_release:managementRelease,source_node_release:'v0.1.7-pm07.16'},management_updates:[
  {node_release:managementRelease,source_node_release:'v0.1.7-pm07.16',core_version:'1.14.5'},
  {node_release:existingTarget,source_node_release:'v0.1.7-pm07.7',core_version:'1.14.4'},
 ]};
 const postBodies=[];
 globalThis.fetch=async (path,options)=>{
  const ok=data=>JSON.stringify({ok:true,request_id:'management-choice',data});
  if(path==='/api/v1/core/versions?core=sing-box') return new Response(ok(choiceFixture));
  assert.equal(options.method,'POST');
  postBodies.push([path,options.body]);
  return new Response(ok({...managementTask,progress:0,created_at:choiceFixture.read_at,updated_at:choiceFixture.read_at}),{status:202});
 };
 props={...props,client:restApiClient,nodeId:'existing-node'};
 await act(async()=>{renderer=create(tree())});
 const managementSelect=()=>renderer.root.findByProps({'aria-label':'节点管理组件更新'}).findByType('select');
 const chooseManagement=async tag=>{await act(async()=>managementSelect().props.onChange({target:{value:tag}}))};
 assert.deepEqual(managementSelect().findAllByType('option').map(option=>option.props.value),['',managementRelease,existingTarget]);
 assert.equal(button('核对节点管理更新').props.disabled,true);
 await chooseManagement(existingTarget); await click('核对节点管理更新');
 assert.match(markup(),/existing-node.*CLI 与 Agent.*v0\.1\.7-pm07\.7.*management-v0\.1\.7-pm07\.18/);
 const confirmation=renderer.root.findByProps({'aria-label':'确认节点管理组件更新'});
 assert.ok(confirmation.findAllByType('p').some(p=>p.children.join('').includes('所需运行版本：sing-box 1.14.4')));
 await click('取消管理更新'); assert.deepEqual(postBodies,[]);
 await click('核对节点管理更新'); const discarded=button('确认更新管理组件').props.onClick;
 await chooseManagement(managementRelease); await chooseManagement(existingTarget);
 await click('核对节点管理更新');
 await act(async()=>discarded()); assert.deepEqual(postBodies,[]);
 await click('确认更新管理组件');
 assert.deepEqual(postBodies,[['/api/v1/nodes/existing-node/management/update',JSON.stringify({node_release:existingTarget})]]);
 assert.equal(renderer.root.findAllByType('a').find(n=>n.children.includes('打开原管理更新任务'))?.props.href,'/tasks?task_id=same%2Fmanagement-task');
 await act(async()=>renderer.unmount()); renderer=null;
 console.log('Explicit .7 / 1.14.4 selection, cancel, stale confirmation and exact .18 REST POST: PASS');

 // Replay the actual Controller GET bodies when the Worker proof directory
 // is supplied. The ordinary component test uses explicit equivalent wire
 // fixtures. All requests on this path use the real REST client.
 const proofDir=process.env.XUI_RUNTIME_VERSION_EVIDENCE;
 const captured=name=>proofDir?readFileSync(join(proofDir,name+'.get.json'),'utf8'):null;
 const firstCapture=captured('fir-instance-failed');
 const at='2026-11-23T08:15:29.123456789Z',received='2026-11-25T03:09:00Z',read='2026-11-25T03:09:02Z';
 const target=firstCapture?JSON.parse(firstCapture).data.node:{id:'panel-fir-runtime',alias:'版本节点',host:'localhost',ssh_port:22,credential_id:'fixture',created_at:at,updated_at:at};
 const section=(value,error=null)=>({value,duration_ns:'201',error});
 const runtime=section({node_id:target.id,source:'sing_box',core_version:'1.14.4'});
 const instance=section({node_id:target.id,source:'sing-box.clash.connections',core_version:'1.14.4',observed_at:at,upload_bytes:'9007199254741033',download_bytes:'61923'});
 const failed=section(null,'section_failed');
 const observation={node_id:target.id,received_at:received,request_id:'runtime-fixture',schema_version:'snapshot.xui/v1',system:section({}),xray:section({runtime:null,version:null}),running_config:section(null),certificates:section([]),runtime_confirmation:null,traffic:section({node_id:'',source:'',node:null,clients:null,inbounds:null,outbounds:null},'section_failed')};
 const envelope=data=>JSON.stringify({ok:true,request_id:'version-fixture-read',data});
 const fixture=(runtimeSection,instanceSection)=>envelope({node:target,observation:{...observation,sing_box_runtime:runtimeSection,sing_box_instance_traffic:instanceSection},read_at:read});
 let body=firstCapture??fixture(runtime,failed),httpStatus=200,hold=false;
 const delayed=[];
 globalThis.fetch=async(path,options)=>{
  assert.equal(options.method,'GET');
  if(path==='/api/v1/core/versions?core=sing-box') return new Response(envelope({read_at:read,versions:[{version:'1.14.4',tag:'v1.14.4',source_commit:'c005f35300ce76427dc285481ec5695f5b179cd2',release_id:421998786,prerelease:false}]}));
  assert.match(path,/^\/api\/v1\/nodes\//);assert.equal(options.cache,'no-store');
  if(hold)return new Promise(resolve=>delayed.push({path,resolve}));
  return new Response(body,{status:httpStatus});
 };
 props={...props,client:restApiClient,nodeId:target.id};
 await act(async()=>{renderer=create(tree())});
 const content=entry=>typeof entry==='string'?entry:entry.children.map(content).join('');
 const runtimeView=()=>renderer.root.findByProps({'aria-label':'sing-box 运行版本观察'});
 const readObservation=async(name,runtimeSection,instanceSection)=>{
  body=captured(name)??fixture(runtimeSection,instanceSection);
  await click('读取节点已保存的观测');
  return JSON.parse(body).data;
 };
 for(const [name,trafficSection] of [['fir-instance-failed',failed],['fir-instance-missing',null]]){
  const detail=await readObservation(name,runtime,trafficSection);
  assert.match(content(renderer.root),/采样时运行版本：sing-box 1\.14\.4/);
  assert.match(content(runtimeView()),/采样时运行版本：sing-box 1\.14\.4/);
  assert.match(content(runtimeView()),/来源：独立受管运行观察/);
  assert.match(content(runtimeView()),/未记录节点采样时刻/);
  assert.equal(runtimeView().findAllByType('time').length,0);
  assert.ok(content(renderer.root).includes(detail.observation.received_at)&&content(renderer.root).includes(detail.read_at));
 }
 let detail=await readObservation('fir-generation-conflict',section(null,'generation_mismatch'),instance);
 assert.match(content(runtimeView()),/采样时运行版本：未取得/);
 assert.match(content(runtimeView()),/代际不一致/);
 assert.match(content(runtimeView()),/实例流量观察：sing-box 1\.14\.4/);
 assert.ok(content(runtimeView()).includes(detail.observation.sing_box_instance_traffic.value.observed_at));
 assert.match(markup(),/9007199254741033/);
 detail=await readObservation('fir-legacy-instance-only',undefined,instance);
 assert.match(content(runtimeView()),/来源：实例流量观察/);
 assert.match(content(runtimeView()),/采样时运行版本：sing-box 1\.14\.4/);
 assert.ok(content(runtimeView()).includes(detail.observation.sing_box_instance_traffic.value.observed_at));
 await readObservation('fir-identity-wrong-target',section(null,'identity_unavailable'),failed);
 assert.match(content(runtimeView()),/采样时运行版本：未取得/);
 assert.match(content(runtimeView()),/节点归属不可确认/);
 await readObservation('fir-runtime-failure',failed,failed);
 assert.match(content(runtimeView()),/独立受管运行观察失败/);
 const good=firstCapture??fixture(runtime,failed);
 const historical=JSON.parse(good);
 historical.data.read_at=new Date(Date.parse(historical.data.observation.received_at)+91_000).toISOString();
 body=JSON.stringify(historical);await click('读取节点已保存的观测');
 assert.match(content(renderer.root),/历史观察（超过 90 秒）/);
 assert.match(content(runtimeView()),/来源：独立受管运行观察/);
 // A new read owns its result. Neither a failed read nor an older overlapping
 // or ABA response can show the previous saved version as the new read.
 const readError=JSON.stringify({ok:false,request_id:'read-failed',error:{code:'INTERNAL_ERROR',message:'read failed'}});
 body=readError;httpStatus=500;await click('读取节点已保存的观测');
 assert.match(content(renderer.root),/内核版本操作失败/);
 assert.equal(renderer.root.findAllByProps({'aria-label':'sing-box 运行版本观察'}).length,0);
 httpStatus=200;body=good;await click('读取节点已保存的观测');
 hold=true;await click('读取节点已保存的观测');await click('读取节点已保存的观测');
 const [older,newer]=delayed.splice(0);assert.ok(older&&newer);
 await act(async()=>newer.resolve(new Response(readError,{status:500})));
 await act(async()=>older.resolve(new Response(good)));
 assert.equal(renderer.root.findAllByProps({'aria-label':'sing-box 运行版本观察'}).length,0);
 await click('读取节点已保存的观测');const oldNode=delayed.shift();
 await act(async()=>{props={...props,nodeId:'other-node'};renderer.update(tree())});
 await act(async()=>{props={...props,nodeId:target.id};renderer.update(tree())});
 await act(async()=>oldNode.resolve(new Response(good)));
 assert.equal(renderer.root.findAllByProps({'aria-label':'sing-box 运行版本观察'}).length,0);
 hold=false;
 await act(async()=>{props={...props,nodeId:'other-node'};renderer.update(tree())});
 await click('读取节点已保存的观测'); // Exact response is for the old Node.
 assert.match(content(renderer.root),/内核版本操作失败/);
 assert.equal(renderer.root.findAllByProps({'aria-label':'sing-box 运行版本观察'}).length,0);
 await act(async()=>{props={...props,nodeId:target.id};renderer.update(tree())});
 await click('读取节点已保存的观测');
 assert.match(content(runtimeView()),/来源：独立受管运行观察/);
 console.log(`CoreVersionPanel normal REST: runtime version/source/time, independent conflict and old instance, errors and latest-read/selection ownership PASS${proofDir?' (actual captured GET bodies replayed)':''}`);
 await act(async()=>renderer.unmount()); renderer=null;

 // Normal installed-file read via the real REST client. Replay the actual
 // production HTTP bodies from the two independently prepared SSH targets.
 const installedProof=process.env.XUI_INSTALLED_CORE_EVIDENCE;
 const savedIds=installedProof?JSON.parse(readFileSync(join(installedProof,'selected.json'),'utf8')):{node_a:'installed-a',node_b:'installed-b'};
 const nodeA=savedIds.node_a,nodeB=savedIds.node_b;
 const installedRow=(selected,version,state,actual=null,sha256=null)=>({path:`/opt/xui/cores/${selected}/${version}/${selected}`,source:'versioned',expected_version:version,actual_version:actual,state,sha256});
 const olderHash='c4ae6798c38e0e5343b192406746333cd0ba7ff3eb984f8c4b9939dcb68c3f8a';
 const newestHash='e87bce586acdb9136aa5b1f1d9c8db9f1ea1d145b6d86368c7f6f662f9f6a66d';
 const installedBody=(name,node,selected,files,legacy_xray_path)=>installedProof?readFileSync(join(installedProof,name+'.get.json'),'utf8'):
  envelope({node_id:node,core:selected,architecture:'amd64',read_at:read,files,legacy_xray_path});
 const ax=installedBody('node-a-xray',nodeA,'xray',[
  installedRow('xray','26.7.28','missing'),installedRow('xray','26.9.9','verified','26.9.9',olderHash),installedRow('xray','26.11.9','verified','26.11.9',newestHash),
  {path:'/opt/xui/legacy core/xray',source:'loaded_xray',expected_version:null,actual_version:'26.9.9',state:'verified',sha256:olderHash},
 ],{state:'resolved',path:'/opt/xui/legacy core/xray'});
 const as=installedBody('node-a-singbox',nodeA,'sing-box',[installedRow('sing-box','1.14.4','verified','1.14.4','1264361b5f8868c8768f7555d3e77e20118bf503c41ac08bb290a0d99056aa3a')],null);
 const bx=installedBody('node-b-xray',nodeB,'xray',[installedRow('xray','26.7.28','missing'),installedRow('xray','26.9.9','unconfirmed'),installedRow('xray','26.11.9','unconfirmed')],{state:'unconfirmed',path:null});
 const bs=installedBody('node-b-singbox',nodeB,'sing-box',[installedRow('sing-box','1.14.4','missing')],null);
 const installedURL=(id,selected)=>`/api/v1/nodes/${encodeURIComponent(id)}/core/installed?core=${selected}`;
 const bodies=new Map([[installedURL(nodeA,'xray'),ax],[installedURL(nodeA,'sing-box'),as],[installedURL(nodeB,'xray'),bx],[installedURL(nodeB,'sing-box'),bs]]);
 const installedCalls=[];let installedHold=false,overrideInstalled=null;
 const installedDelayed=[];
 globalThis.fetch=async(path,options)=>{
  assert.equal(options.method,'GET');
  if(path.startsWith('/api/v1/core/versions?core=')){
   const list=path.endsWith('sing-box')?singboxVersions.versions:versions.value.versions;
   return new Response(envelope({read_at:read,versions:list.map((v,i)=>({...v,source_commit:'fixed',release_id:i+1}))}));
  }
  assert.ok(bodies.has(path),path);assert.equal(options.cache,'no-store');installedCalls.push(path);
  if(installedHold)return new Promise(resolve=>installedDelayed.push({path,resolve}));
  if(overrideInstalled)return new Response(overrideInstalled.body,{status:overrideInstalled.status});
  return new Response(bodies.get(path));
 };
 props={...props,client:restApiClient,nodeId:nodeA,core:'xray',coreText:core,savedTarget:'26.7.28',savedCore:'xray'};
 const submittedBefore=submits.length,busyBefore=busy.length;
 await act(async()=>{renderer=create(tree())});
 const installedButton='读取所选节点已安装文件';
 const installedView=()=>renderer.root.findAllByProps({'aria-label':'所选节点已安装文件'})[0];
 const installedText=()=>installedView()?content(installedView()):'';
 const switchSelection=async change=>act(async()=>{props={...props,...change};renderer.update(tree())});
 assert.equal(installedView(),undefined);assert.equal(installedCalls.length,0);
 await click(installedButton);
 const rows=installedView().findAllByType('li').map(content);
 assert.equal(rows.length,4);assert.match(rows[0],/缺失/);assert.doesNotMatch(rows[0],/已核验官方文件/);
 assert.match(rows[1],/已核验官方文件：Xray 26\.9\.9/);assert.match(rows[2],/已核验官方文件：Xray 26\.11\.9/);
 assert.match(rows[3],/\/opt\/xui\/legacy core\/xray/);assert.match(rows[3],/已核验官方文件：Xray 26\.9\.9/);
 assert.ok(installedText().includes(nodeA)&&installedText().includes('amd64')&&installedText().includes(JSON.parse(ax).data.read_at));
 assert.match(installedText(),/不是整机所有文件/);assert.match(installedText(),/不是.*运行/);
 await switchSelection({core:'sing-box'});assert.equal(installedView(),undefined);
 await click(installedButton);assert.match(installedText(),/已核验官方文件：sing-box 1\.14\.4/);assert.doesNotMatch(installedText(),/旧加载路径/);
 await switchSelection({nodeId:nodeB});assert.equal(installedView(),undefined);
 await click(installedButton);assert.match(installedText(),/缺失/);assert.doesNotMatch(installedText(),/已核验官方文件/);
 await switchSelection({core:'xray'});await click(installedButton);
 assert.match(installedText(),/旧加载路径未确认/);assert.match(installedText(),/未确认/);assert.doesNotMatch(installedText(),/已核验官方文件/);
 await act(async()=>renderer.unmount());renderer=null;
 await act(async()=>{renderer=create(tree())});assert.equal(installedView(),undefined);
 await click(installedButton);assert.ok(installedText().includes(nodeB));
 await switchSelection({nodeId:nodeA});await click(installedButton);
 const unavailableBody=installedProof?readFileSync(join(installedProof,'disconnected.get.json'),'utf8'):JSON.stringify({ok:false,request_id:'installed-unavailable',error:{code:'UNAVAILABLE',message:'本次未能核验所选节点已安装文件。'}});
 installedHold=true;
 await click(installedButton);assert.equal(installedView(),undefined);
 await click(installedButton);
 const [staleInstalled,newInstalled]=installedDelayed.splice(0);
 await act(async()=>newInstalled.resolve(new Response(unavailableBody,{status:503})));
 await act(async()=>staleInstalled.resolve(new Response(ax)));
 assert.equal(installedView(),undefined);assert.match(content(renderer.root),/所选节点已安装文件不可用/);
 // Node/core/client ABA all clear ownership, even if a prior result returns.
 for(const change of [{nodeId:nodeB},{core:'sing-box'},{client:Object.create(restApiClient)}]){
  await click(installedButton);const stale=installedDelayed.shift();const original=props;
  await switchSelection(change);await switchSelection(original);
  await act(async()=>stale.resolve(new Response(ax)));
  assert.equal(installedView(),undefined);
 }
 installedHold=false;
 await switchSelection({nodeId:nodeB});
 overrideInstalled={body:ax,status:200};await click(installedButton);
 assert.equal(installedView(),undefined);assert.match(content(renderer.root),/所选节点已安装文件不可用/);
 overrideInstalled=null;await click(installedButton);assert.ok(installedText().includes(nodeB));
 assert.equal(submits.length,submittedBefore);assert.equal(busy.length,busyBefore);
 console.log(`CoreVersionPanel normal REST: selected installed files, read-only separate state, reopen/switch/ABA/errors PASS${installedProof?' (actual captured GET bodies replayed)':''}`);
}finally{if(renderer)await act(async()=>renderer.unmount());globalThis.fetch=originalFetch;delete globalThis.IS_REACT_ACT_ENVIRONMENT;await vite.close()}
