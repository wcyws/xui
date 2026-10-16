import {restApiClient} from './restApiClient';
import {mockApiClient} from './mockApiClient';
import {unavailableApiClient} from './unavailableApiClient';
export async function testTrafficHistoryREST(assert: any) {
 const before=globalThis.fetch,id='node/%2F?#',at='2026-10-16T00:00:00Z';
 const query={from:at,to:'2026-10-17T00:00:00Z',limit:1,cursor:'opaque+/%'};
 const data={node_id:id,from:at,to:query.to,read_at:at,items:[{sample_id:'9007199254740993',received_at:at,source:'persisted_node_counters',state:'available',node:{inbound_total:'9007199254741329',outbound_total:'223',cycle_usage:'0',updated_at:'2021-06-07T08:09:10.123456789Z'}}],next_cursor:'next-original'};
 let calls: any[]=[];
 const respond=(data: unknown,status=200)=>{globalThis.fetch=async(...args)=>{calls.push(args);return new Response(JSON.stringify({ok:true,request_id:'read',data}),{status});};};
 try{
  respond(data);const result=await restApiClient.getNodeTrafficHistory(id,query);assert.equal(result.ok,true);if(result.ok)assert.deepEqual(result.value,data);
  const params=new URLSearchParams({from:query.from,to:query.to,limit:'1',cursor:query.cursor});
  assert.deepEqual(calls[0],['/api/v1/nodes/'+encodeURIComponent(id)+'/traffic-history?'+params,{method:'GET',cache:'no-store'}]);
  respond({...data,items:[] ,next_cursor:null});assert.equal((await restApiClient.getNodeTrafficHistory(id,query)).ok,true);
  respond({...data,items:[{...data.items[0],node:{...data.items[0].node,inbound_total:9007199254741329}}]});assert.equal((await restApiClient.getNodeTrafficHistory(id,query)).ok,false);
  respond({...data,items:[{...data.items[0],state:'traffic_error'}]});assert.equal((await restApiClient.getNodeTrafficHistory(id,query)).ok,false);
  globalThis.fetch=async()=>new Response(JSON.stringify({ok:false,request_id:'read-failure',error:{code:'INTERNAL_ERROR',message:'internal error'}}),{status:500});
  const failed=await restApiClient.getNodeTrafficHistory(id,query);assert.equal(failed.ok,false);if(!failed.ok)assert.equal(failed.error.requestId,'read-failure');
  assert.equal((await mockApiClient.getNodeTrafficHistory(id,query)).ok,false);assert.equal((await unavailableApiClient.getNodeTrafficHistory(id,query)).ok,false);
 }finally{globalThis.fetch=before;}
}
