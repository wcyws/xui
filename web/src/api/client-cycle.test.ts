import { restApiClient } from './restApiClient';
import { mockApiClient } from './mockApiClient';
import { unavailableApiClient } from './unavailableApiClient';
export async function testClientCycleREST(assert: any) {
 const old=globalThis.fetch,id='exact/%2F?#',at='2030-01-02T03:04:05.123456789Z',plan='a'.repeat(64);
 const value={client_id:id,reset_policy:{kind:'fixed',first_reset_at:at,interval_seconds:9007199254740995n.toString()},plan_id:plan,recent_plan_id:plan,next_reset_at:at,last_reset_at:at,last_committed_at:at,last_cycle:{client_id:id,plan_id:plan,reset_at:at,committed_at:at,usage_present:false,sync:{client_id:id,policy_id:'',nodes:[],failure_phase:'eligibility'},sync_recorded_at:at,sync_error:{code:'traffic.client_cycle_sync_failed',message:'client cycle synchronization failed'}},last_failure:null,read_at:at};
 const raw=()=>JSON.stringify(value).replace('"interval_seconds":"9007199254740995"','"interval_seconds":9007199254740995');
 const respond=(body: string)=>{globalThis.fetch=async(path,options)=>{assert.equal(path,'/api/v1/clients/'+encodeURIComponent(id)+'/traffic/cycle');assert.deepEqual(options,{method:'GET',cache:'no-store'});return new Response('{"ok":true,"request_id":"cycle-read","data":'+body+'}');};};
 try {
  respond(raw());const good=await restApiClient.getClientCycle(id);assert.equal(good.ok,true);if(good.ok){const p=good.value.reset_policy;assert.equal(p?.kind,'fixed');if(p?.kind==='fixed') assert.equal(String(p.interval_seconds),'9007199254740995');assert.equal(good.value.last_reset_at,at);}
  for(const kind of ['daily','weekly','monthly']) {
   const v={...value,reset_policy:{kind,first_reset_at:at}};respond(JSON.stringify(v));const calendar=await restApiClient.getClientCycle(id);assert.equal(calendar.ok,true);if(calendar.ok) assert.deepEqual(calendar.value.reset_policy,v.reset_policy);
   for(const extra of [{interval_seconds:0},{interval_seconds:null},{weekday:1}]) {respond(JSON.stringify({...v,reset_policy:{...v.reset_policy,...extra}}));assert.equal((await restApiClient.getClientCycle(id)).ok,false);}
  }
  for(const mutate of [(v:any)=>v.client_id='wrong',(v:any)=>v.last_cycle.client_id='wrong',(v:any)=>v.last_cycle.sync.client_id='wrong',(v:any)=>v.last_cycle.sync_recorded_at=null,(v:any)=>v.reset_policy.interval_seconds='61',(v:any)=>delete v.last_failure,(v:any)=>v.last_cycle.sync=null,(v:any)=>v.last_reset_at='2030-02-30T00:00:00Z']){const v=JSON.parse(raw());mutate(v);respond(JSON.stringify(v));assert.equal((await restApiClient.getClientCycle(id)).ok,false);}
  const pending=JSON.parse(raw());pending.reset_policy=null;pending.plan_id=null;pending.next_reset_at=null;pending.last_cycle.sync=null;pending.last_cycle.sync_recorded_at=null;pending.last_cycle.sync_error=null;respond(JSON.stringify(pending));assert.equal((await restApiClient.getClientCycle(id)).ok,true);
  globalThis.fetch=async()=>new Response(JSON.stringify({ok:false,request_id:'cycle-failed',error:{code:'INTERNAL_ERROR',message:'internal error'}}),{status:500});const fail=await restApiClient.getClientCycle(id);assert.equal(fail.ok,false);if(!fail.ok)assert.equal(fail.error.requestId,'cycle-failed');
  assert.equal((await mockApiClient.getClientCycle(id)).ok,false);assert.equal((await unavailableApiClient.getClientCycle(id)).ok,false);
 }finally{globalThis.fetch=old;}
}
