import {restApiClient} from './restApiClient';
import {mockApiClient} from './mockApiClient';
import {unavailableApiClient} from './unavailableApiClient';
export async function testClientHistoryREST(assert: any) {
 const original=globalThis.fetch, at='2026-10-16T00:00:00.000000001Z';
 const query={from:'2026-10-16T08:00:00.000000001+08:00',to:'2026-10-17T00:00:00Z',limit:1,cursor:'opaque+/%'};
 const item={event_id:'9007199254740993',client_id:'historical-id',node_id:'original-node',uplink_delta:'9007199254741669',downlink_delta:'0',source:'original',source_updated_at:'2021-01-01T00:00:00.123456789Z',received_at:at};
 const data={from:at,to:query.to,read_at:at,history_migration_at:'2026-10-15T00:00:00Z',items:[item],next_cursor:'real-next'};
 const calls:any[]=[];
 const respond=(value:unknown)=>{globalThis.fetch=async(...args)=>{calls.push(args);return new Response(JSON.stringify({ok:true,request_id:'history-read',data:value}),{status:200});};};
 try {
  respond(data);const result=await restApiClient.getClientTrafficHistory(query);assert.equal(result.ok,true);if(result.ok)assert.deepEqual(result.value,data);
  assert.deepEqual(calls[0],[`/api/v1/traffic/client-history?`+new URLSearchParams({from:query.from,to:query.to,limit:'1',cursor:query.cursor}),{method:'GET',cache:'no-store'}]);
  for(const changed of [{...data,from:'2026-10-16T00:00:00Z'},{...data,history_migration_at:'bad'},{...data,items:[{...item,uplink_delta:9007199254741669}]},{...data,items:[{...item,received_at:query.to}]},{...data,items:[{...item,uplink_delta:'0',downlink_delta:'0'}]}]) {respond(changed);assert.equal((await restApiClient.getClientTrafficHistory(query)).ok,false);}
  respond({...data,items:[],next_cursor:null});assert.equal((await restApiClient.getClientTrafficHistory(query)).ok,true);
  globalThis.fetch=async()=>new Response(JSON.stringify({ok:false,request_id:'failed-history',error:{code:'INTERNAL_ERROR',message:'internal error'}}),{status:500});
  const error=await restApiClient.getClientTrafficHistory(query);assert.equal(error.ok,false);if(!error.ok)assert.equal(error.error.requestId,'failed-history');
  assert.equal((await mockApiClient.getClientTrafficHistory(query)).ok,false);assert.equal((await unavailableApiClient.getClientTrafficHistory(query)).ok,false);
 }finally{globalThis.fetch=original;}
}
