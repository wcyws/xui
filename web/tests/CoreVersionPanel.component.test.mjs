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
 await act(async()=>renderer.unmount()); renderer=null;

 // Replay the actual Controller GET bodies when the Worker proof directory
 // is supplied. The ordinary component test uses explicit equivalent wire
 // fixtures. All requests on this path use the real REST client.
 const {restApiClient}=await vite.ssrLoadModule('/src/api/restApiClient.ts');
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
}finally{if(renderer)await act(async()=>renderer.unmount());globalThis.fetch=originalFetch;delete globalThis.IS_REACT_ACT_ENVIRONMENT;await vite.close()}
