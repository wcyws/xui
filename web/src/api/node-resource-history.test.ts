import {restApiClient} from './restApiClient';
import {mockApiClient} from './mockApiClient';
import {unavailableApiClient} from './unavailableApiClient';
export async function testResourceHistoryREST(assert:any) {
 const before=globalThis.fetch, id='node/%?#',at='2026-10-16T00:00:00.000000001Z';
 const query={resource:'system' as const,from:'2026-10-16T08:00:00.000000001+08:00',to:'2026-10-17T00:00:00Z',limit:1,cursor:'opaque+/%'};
 const system={cpu:{usage_percent:0,sample_interval_ms:100},load:null,memory:{total_bytes:'18446744073709551615',available_bytes:'0',used_bytes:'9007199254741329'},swap:null,disk:null,network:[],uptime:null,kernel:null,unavailable:{load:'unavailable'}};
 const data={node_id:id,resource:'system',from:at,to:query.to,read_at:at,items:[{sample_id:'9007199254740993',received_at:at,section:{value:system,duration_ns:'9007199254741329',error:null}}],next_cursor:'next'};
 let calls:any[]=[];
 const respond=(data:unknown)=>{globalThis.fetch=async(...args)=>{calls.push(args);return new Response(JSON.stringify({ok:true,request_id:'read',data}),{status:200});};};
 try{
  respond(data);const result=await restApiClient.getNodeResourceHistory(id,query);assert.equal(result.ok,true);if(result.ok)assert.deepEqual(result.value,data);
  assert.deepEqual(calls[0],[`/api/v1/nodes/${encodeURIComponent(id)}/resource-history?`+new URLSearchParams({resource:'system',from:query.from,to:query.to,limit:'1',cursor:query.cursor}),{method:'GET',cache:'no-store'}]);
  for(const invalid of [{...data,resource:'xray'},{...data,node_id:'wrong'},{...data,from:'2026-10-16T00:00:00Z'},{...data,items:[{...data.items[0],section:{...data.items[0].section,value:{...system,memory:{...system.memory,used_bytes:9007199254741329}}}}]},{...data,items:[{...data.items[0],section:{...data.items[0].section,value:{...system,network:{}}}}]},{...data,items:[{...data.items[0],received_at:query.to}]}]){respond(invalid);assert.equal((await restApiClient.getNodeResourceHistory(id,query)).ok,false);}
  respond({...data,items:[],next_cursor:null});assert.equal((await restApiClient.getNodeResourceHistory(id,query)).ok,true);
  const xray={runtime:{pid:0,rss_bytes:'9007199254741553',started_at:at,exit_status:0},version:null,automatic_restart_count:'0',listeners:[],unavailable:null};
  respond({...data,resource:'xray',items:[{...data.items[0],section:{value:xray,duration_ns:'0',error:'section_failed'}}]});assert.equal((await restApiClient.getNodeResourceHistory(id,{...query,resource:'xray'})).ok,true);
  const online={node_id:id,source:'xray.stats.GetAllOnlineUsers',revision_id:'original-r',core_type:'xray',core_version:'26.7.28',observed_at:at,client_ids:['original-client']};
  const onlineQuery={...query,resource:'xray_online' as const};
  const onlinePage=(section:unknown)=>({...data,resource:'xray_online',items:[{...data.items[0],section}]});
  for(const section of [null,{value:online,duration_ns:'-9007199254741329',error:null},{value:{...online,client_ids:[]},duration_ns:'0',error:null},{value:null,duration_ns:'0',error:'xray_online.invalid'},{value:null,duration_ns:'123',error:'xray_online.read_failed'}]) {
   respond(onlinePage(section));assert.equal((await restApiClient.getNodeResourceHistory(id,onlineQuery)).ok,true);
  }
  for(const section of [{value:{...online,node_id:'wrong'},duration_ns:'1',error:null},{value:{...online,client_ids:null},duration_ns:'1',error:null},{value:{...online,client_ids:['same','same']},duration_ns:'1',error:null},{value:null,duration_ns:'1',error:null},{value:online,duration_ns:'1',error:'xray_online.read_failed'},{value:null,duration_ns:'1',error:'private-key'},{value:online,duration_ns:'9223372036854775808',error:null}]) {
   respond(onlinePage(section));assert.equal((await restApiClient.getNodeResourceHistory(id,onlineQuery)).ok,false);
  }
  respond(onlinePage(null));assert.equal((await restApiClient.getNodeResourceHistory(id,query)).ok,false);
  globalThis.fetch=async()=>new Response(JSON.stringify({ok:false,request_id:'failed-read',error:{code:'INTERNAL_ERROR',message:'internal error'}}),{status:500});const failed=await restApiClient.getNodeResourceHistory(id,query);assert.equal(failed.ok,false);if(!failed.ok)assert.equal(failed.error.requestId,'failed-read');
  assert.equal((await mockApiClient.getNodeResourceHistory(id,query)).ok,false);assert.equal((await unavailableApiClient.getNodeResourceHistory(id,query)).ok,false);
 }finally{globalThis.fetch=before;}
}
