import { restApiClient } from './restApiClient';
import { mockApiClient } from './mockApiClient';
import { unavailableApiClient } from './unavailableApiClient';
import type { ClientObservation } from './types';
export async function testClientObservationREST(assert: any) {
 const previous=globalThis.fetch;const id='exact/%2F?#';const at='2026-10-10T01:02:03.000000004Z';
 const value: ClientObservation={client_id:id,center_b:{value:{eligible:true,reason:'',expires_at:null},unknown_reason:null,read_at:at},nodes:[{node_id:'n',node_alias:'Node',binding_enabled:false,value:{eligible:true,reason:'',expires_at:null},unknown_reason:null,observed_at:at,received_at:at,read_at:at,comparison:'same'}]};
 const calls:any[]=[];
 const respond=(v:unknown,status=200)=>{globalThis.fetch=async(...args)=>{calls.push(args);return new Response(JSON.stringify({ok:true,request_id:'original-read',data:v}),{status});};};
 try {
  respond(value);const good=await restApiClient.getClientObservation(id);assert.equal(good.ok,true);if(good.ok)assert.equal(good.value.nodes[0].observed_at,at);
  assert.deepEqual(calls[0],['/api/v1/clients/'+encodeURIComponent(id)+'/observation',{method:'GET',cache:'no-store'}]);
  for(const mutate of [(v:any)=>{v.client_id='wrong';},(v:any)=>{delete v.center_b.value.expires_at;},(v:any)=>{delete v.nodes[0].received_at;},(v:any)=>{v.nodes[0].value.eligible=false;},(v:any)=>{v.nodes[0].observed_at='2026-02-30T01:02:03Z';},(v:any)=>{v.nodes[0].unknown_reason='other';},(v:any)=>{v.nodes[0].comparison='unknown';}]){const v=structuredClone(value);mutate(v);respond(v);assert.equal((await restApiClient.getClientObservation(id)).ok,false);}
  respond({...value,center_b:{value:null,unknown_reason:'client_policy_missing',read_at:at},nodes:[]});assert.equal((await restApiClient.getClientObservation(id)).ok,true);
  globalThis.fetch=async()=>new Response(JSON.stringify({ok:false,request_id:'original-failure',error:{code:'INTERNAL_ERROR',message:'internal error'}}),{status:500});const failed=await restApiClient.getClientObservation(id);assert.equal(failed.ok,false);if(!failed.ok){assert.equal(failed.error.requestId,'original-failure');assert.equal(failed.error.code,'INTERNAL_ERROR');}
  globalThis.fetch=async()=>{throw new Error('connection lost');};assert.equal((await restApiClient.getClientObservation(id)).ok,false);
  assert.equal((await mockApiClient.getClientObservation(id)).ok,false);assert.equal((await unavailableApiClient.getClientObservation(id)).ok,false);
 } finally {globalThis.fetch=previous;}
}
