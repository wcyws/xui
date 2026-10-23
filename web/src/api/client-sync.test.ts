import { restApiClient } from './restApiClient';
import { mockApiClient } from './mockApiClient';
import { unavailableApiClient } from './unavailableApiClient';
export async function testClientSyncREST(assert: any) {
 const old=globalThis.fetch, id='exact/%2F?#', at='2026-10-23T01:02:03.123456789Z',hash='a'.repeat(64);
 const initial={client_id:id,center_b:{value:{eligible:true,reason:'',expires_at:'2028-04-11T19:23:47.123456781Z'},unknown_reason:null,read_at:at},current_target_node_ids:['current'],last_attempt:{attempt_id:'registered',attempted_at:at,eligibility:{client_id:id,policy_id:hash,eligible:true,reason:'',expires_at:'2028-04-11T19:23:47.123456781Z'},target_node_ids:['old'],sync:{client_id:id,policy_id:hash,nodes:[{node_id:'old',received:null,transport_error:'eligibility.transport_failed'}],failure_phase:'synchronize'},sync_recorded_at:at,sync_error:{code:'traffic.policy_sync_failed',message:'policy synchronization failed'}},eligibility_comparison:'same',targets_comparison:'different',read_at:at};
 const respond=(data:any)=>{globalThis.fetch=async(path,options)=>{assert.equal(path,'/api/v1/clients/'+encodeURIComponent(id)+'/traffic/sync');assert.deepEqual(options,{method:'GET',cache:'no-store'});return new Response(JSON.stringify({ok:true,request_id:'read',data}));};};
 try {
  respond(initial);let result=await restApiClient.getClientSync(id);assert.equal(result.ok,true);if(result.ok)assert.deepEqual(result.value,initial);
  for(const mutate of [(v:any)=>delete v.last_attempt.target_node_ids,(v:any)=>v.client_id='other',(v:any)=>v.last_attempt.eligibility.client_id='other',(v:any)=>v.last_attempt.sync.nodes[0].node_id='other',(v:any)=>v.last_attempt.sync_recorded_at=null,(v:any)=>v.last_attempt.sync.nodes[0].transport_error='raw error',(v:any)=>v.last_attempt.sync_error.code='SQL error',(v:any)=>v.last_attempt.eligibility.expires_at='2028-02-30T00:00:00Z']) {
   const value=structuredClone(initial);mutate(value);respond(value);assert.equal((await restApiClient.getClientSync(id)).ok,false);
  }
  const unknown=structuredClone(initial);unknown.last_attempt.sync=null as any;unknown.last_attempt.sync_recorded_at=null as any;unknown.last_attempt.sync_error=null as any;respond(unknown);assert.equal((await restApiClient.getClientSync(id)).ok,true);
  const none={...initial,last_attempt:null,eligibility_comparison:'unknown',targets_comparison:'unknown'};respond(none);assert.equal((await restApiClient.getClientSync(id)).ok,true);
  const empty=structuredClone(initial);empty.last_attempt.target_node_ids=[];empty.last_attempt.sync.nodes=[];empty.current_target_node_ids=[];empty.targets_comparison='same';respond(empty);assert.equal((await restApiClient.getClientSync(id)).ok,true);
  globalThis.fetch=async()=>new Response(JSON.stringify({ok:false,request_id:'sql-read',error:{code:'INTERNAL_ERROR',message:'internal error'}}),{status:500});result=await restApiClient.getClientSync(id);assert.equal(result.ok,false);if(!result.ok)assert.equal(result.error.requestId,'sql-read');
  globalThis.fetch=async()=>{throw Error('offline');};result=await restApiClient.getClientSync(id);assert.equal(result.ok,false);if(!result.ok)assert.equal(result.error.phase,'network');
  assert.equal((await mockApiClient.getClientSync(id)).ok,false);assert.equal((await unavailableApiClient.getClientSync(id)).ok,false);
 }finally{globalThis.fetch=old;}
}
