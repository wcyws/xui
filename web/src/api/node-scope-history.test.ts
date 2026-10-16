import {restApiClient} from './restApiClient';
import {mockApiClient} from './mockApiClient';
import {unavailableApiClient} from './unavailableApiClient';
export async function testScopeHistoryREST(assert: any) {
 const original = globalThis.fetch, id = 'node/%?#', at = '2026-10-16T00:00:00.000000001Z';
 const query = {scope: 'client' as const, from: '2026-10-16T08:00:00.000000001+08:00', to: '2026-10-17T00:00:00Z', limit: 1, cursor: 'opaque+/%'};
 const row = {scope_id: 'unbound-original', uplink_total: '9007199254741669', downlink_total: '0', cycle_usage: '3', updated_at: '2021-01-01T00:00:00.123456789Z'};
 const item = {sample_id: '9007199254740993', received_at: at, source: 'persisted_node_counters', state: 'available', rows: [row]};
 const data = {node_id: id, scope: 'client', from: at, to: query.to, read_at: at, items: [item], next_cursor: 'real-next'};
 const calls: any[] = [];
 const respond = (data: unknown) => {globalThis.fetch = async (...args) => {calls.push(args); return new Response(JSON.stringify({ok:true, request_id:'read', data}), {status:200});};};
 try {
  respond(data); const result = await restApiClient.getNodeScopeHistory(id, query); assert.equal(result.ok, true); if (result.ok) assert.deepEqual(result.value, data);
  assert.deepEqual(calls[0], [`/api/v1/nodes/${encodeURIComponent(id)}/scope-history?` + new URLSearchParams({scope:query.scope, from:query.from, to:query.to, limit:'1', cursor:query.cursor}), {method:'GET', cache:'no-store'}]);
  for (const changed of [{...data,scope:'inbound'}, {...data,node_id:'wrong'}, {...data,from:'2026-10-16T00:00:00Z'}, {...data,items:[{...item,received_at:query.to}]}, {...data,items:[{...item,rows:[{...row,uplink_total:9007199254741669}]}]}, {...data,items:[{...item,rows:[{...row,updated_at:'bad'}]}]}, {...data,items:[{...item,state:'scope_unavailable'}]}, {...data,items:[{...item,state:'traffic_error',rows:null}]}]) {respond(changed); assert.equal((await restApiClient.getNodeScopeHistory(id,query)).ok,false);}
  for (const i of [{...item,rows:[]}, {...item,state:'scope_unavailable',rows:null}, {...item,state:'traffic_error',source:null,rows:null}, {...item,state:'source_mismatch',source:null,rows:null}]) {respond({...data,items:[i]}); assert.equal((await restApiClient.getNodeScopeHistory(id,query)).ok,true);}
  respond({...data,items:[],next_cursor:null}); assert.equal((await restApiClient.getNodeScopeHistory(id,query)).ok,true);
  globalThis.fetch = async () => new Response(JSON.stringify({ok:false,request_id:'failed-read',error:{code:'INTERNAL_ERROR',message:'internal error'}}),{status:500});
  const failure = await restApiClient.getNodeScopeHistory(id,query); assert.equal(failure.ok,false); if(!failure.ok) assert.equal(failure.error.requestId,'failed-read');
  assert.equal((await mockApiClient.getNodeScopeHistory(id,query)).ok,false); assert.equal((await unavailableApiClient.getNodeScopeHistory(id,query)).ok,false);
 } finally {globalThis.fetch = original;}
}
