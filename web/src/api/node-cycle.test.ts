import { restApiClient } from './restApiClient';
export async function testNodeCycleREST(assert: any) {
 const old = globalThis.fetch;const at='2026-10-14T12:00:00Z';
 const node={id:'cycle',alias:'cycle',host:'host',ssh_port:22,credential_id:'cred',created_at:at,updated_at:at};
 const section=(value: unknown)=>({value,duration_ns:'1',error:null});
 const plan={kind:'fixed',first_reset_at:at,interval_seconds:'9007199254740995'};
 const cycle={node_id:'cycle',observed_at:at,reset_policy:plan,plan_id:'plan',next_reset_at:at,last_reset_at:at,last_committed_at:at,execution:'unavailable',failure_phase:'source'};
 const observation={node_id:'cycle',received_at:at,request_id:'original',schema_version:'snapshot.xui/v1',system:section({}),xray:section({}),running_config:section(null),certificates:section([]),traffic:section({node_id:'cycle',source:'persisted_node_counters',node:null,clients:[],inbounds:[],outbounds:[]}),runtime_confirmation:null,node_a_cycle:section(cycle)};
 try {
  globalThis.fetch=async()=>new Response(JSON.stringify({ok:true,request_id:'read',data:{node,observation,read_at:at}}));
  const result=await restApiClient.getNodeDetail('cycle');assert.equal(result.ok,true);
  if(result.ok) assert.equal(result.value.observation?.node_a_cycle?.value?.reset_policy?.interval_seconds,plan.interval_seconds);
  globalThis.fetch=async()=>new Response(JSON.stringify({ok:true,request_id:'read',data:{node,observation:{...observation,node_a_cycle:section({...cycle,node_id:'wrong'})},read_at:at}}));
  assert.equal((await restApiClient.getNodeDetail('cycle')).ok,false);
 }finally{globalThis.fetch=old;}
}
