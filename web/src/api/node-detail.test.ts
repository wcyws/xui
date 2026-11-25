import { restApiClient } from './restApiClient';
import { mockApiClient } from './mockApiClient';
import { unavailableApiClient } from './unavailableApiClient';
export async function testNodeDetailREST(assert: any) {
 const previous=globalThis.fetch;const id='node/%2F?#';const at='2026-01-02T03:04:05Z';
 const node={id,alias:'node',host:'localhost',ssh_port:22,credential_id:'cred',created_at:at,updated_at:at};
 const section=<T,>(value: T)=>({value,duration_ns:'9007199254740995',error:null});
 const observation={node_id:id,received_at:at,request_id:'original',schema_version:'snapshot.xui/v1',system:section({memory:{total_bytes:"18446744073709551615",available_bytes:"9007199254740997",used_bytes:"7"}}),xray:section({}),running_config:section(null),certificates:section([]),runtime_confirmation:null,traffic:section({node_id:id,source:'persisted_node_counters',node:null,clients:[{scope_id:'client',uplink_total:'9007199254741217',downlink_total:'117',cycle_usage:'29',updated_at:at}],inbounds:[],outbounds:null})};
 let called:any[]=[];
 const respond=(data: unknown,status=200)=>{globalThis.fetch=async(...args)=>{called.push(args);return new Response(JSON.stringify({ok:true,request_id:'read',data}),{status});};};
 try{
  respond({node,observation,read_at:at});const result=await restApiClient.getNodeDetail(id);assert.equal(result.ok,true);if(result.ok){assert.equal(result.value.observation?.traffic.value.clients?.[0].uplink_total,'9007199254741217');assert.equal(result.value.observation?.system.duration_ns,'9007199254740995');assert.equal(result.value.observation?.system.value.memory?.total_bytes,'18446744073709551615');}
  assert.deepEqual(called[0],['/api/v1/nodes/'+encodeURIComponent(id),{method:'GET',cache:'no-store'}]);
  const online={node_id:id,source:'xray.stats.GetAllOnlineUsers',revision_id:'r',core_type:'xray',core_version:'26.7.28',observed_at:at,client_ids:['c1','c2']};
  for(const client_ids of [[],['c1','c2'],['\uE000-client','\u{10000}-client']]) {respond({node,observation:{...observation,xray_online:section({...online,client_ids})},read_at:at});assert.equal((await restApiClient.getNodeDetail(id)).ok,true);}
  for(const changed of [{node_id:'other'},{client_ids:null},{client_ids:['c1','c1']}]) {respond({node,observation:{...observation,xray_online:section({...online,...changed})},read_at:at});assert.equal((await restApiClient.getNodeDetail(id)).ok,false);}
  respond({node,observation:{...observation,xray_online:{value:null,duration_ns:'1',error:'xray_online.not_enabled'}},read_at:at});assert.equal((await restApiClient.getNodeDetail(id)).ok,true);
  const runtime={node_id:id,source:'sing_box',core_version:'1.14.4'};
  respond({node,observation:{...observation,sing_box_runtime:section(runtime),sing_box_instance_traffic:{value:null,duration_ns:'2',error:'section_failed'}},read_at:at});
  const independent=await restApiClient.getNodeDetail(id);assert.equal(independent.ok,true);if(independent.ok)assert.deepEqual(independent.value.observation?.sing_box_runtime,section(runtime));
  for(const error of ['section_failed','identity_unavailable','generation_mismatch']) {
   respond({node,observation:{...observation,sing_box_runtime:{value:null,duration_ns:'1',error}},read_at:at});assert.equal((await restApiClient.getNodeDetail(id)).ok,true);
  }
  for(const bad of [section({...runtime,node_id:'other'}),section({...runtime,source:'installed'}),section({...runtime,observed_at:at}),section({...runtime,core_version:'v1.14.4'}),
    {...section(runtime),duration_ns:'-1'}, {...section(runtime),duration_ns:'9223372036854775808'}, {value:null,duration_ns:'1',error:'unknown'},
    {value:runtime,duration_ns:'1',error:'identity_unavailable'},null]) {
   respond({node,observation:{...observation,sing_box_runtime:bad},read_at:at});assert.equal((await restApiClient.getNodeDetail(id)).ok,false);
  }
  respond({node,observation:null,read_at:at});assert.equal((await restApiClient.getNodeDetail(id)).ok,true);
  respond({node,observation:{...observation,traffic:section({...observation.traffic.value,clients:[{...observation.traffic.value.clients[0],uplink_total:9007199254741217}]})},read_at:at});assert.equal((await restApiClient.getNodeDetail(id)).ok,false);
  globalThis.fetch=async()=>new Response(JSON.stringify({ok:false,request_id:'original-error',error:{code:'INTERNAL_ERROR',message:'internal error'}}),{status:500});const failed=await restApiClient.getNodeDetail(id);assert.equal(failed.ok,false);if(!failed.ok)assert.equal(failed.error.requestId,'original-error');
  assert.equal((await mockApiClient.getNodeDetail(id)).ok,false);assert.equal((await unavailableApiClient.getNodeDetail(id)).ok,false);
 }finally{globalThis.fetch=previous;}
}
