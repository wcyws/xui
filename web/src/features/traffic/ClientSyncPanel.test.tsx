import React from 'react';
// @ts-expect-error Existing renderer dependency has no declaration package.
import {act,create} from 'react-test-renderer';
import {ApiProvider} from '../../api/context';
import {unavailableApiClient} from '../../api/unavailableApiClient';
import {ClientSyncPanel} from './ClientSyncPanel';
export async function testClientSyncPanel(assert: any) {
 (globalThis as any).IS_REACT_ACT_ENVIRONMENT=true;
 const at='2026-10-23T01:02:03.123456789Z';
 const view=(id:string,attempt:string|null=null)=>({ok:true as const,value:{client_id:id,center_b:{value:null,unknown_reason:'client_policy_missing' as const,read_at:at},current_target_node_ids:[],last_attempt:attempt===null ? null : {attempt_id:attempt,attempted_at:at,eligibility:null,target_node_ids:null,sync:null,sync_recorded_at:null,sync_error:null},eligibility_comparison:'unknown' as const,targets_comparison:'unknown' as const,read_at:at}});
 const pending:Array<(v:any)=>void>=[],calls:string[]=[];
 const api={...unavailableApiClient,getClientSync:async(id:string)=>{calls.push(id);return new Promise<any>(r=>pending.push(r));}};
 let renderer:any;
 const render=(id:string,client=api)=>React.createElement(ApiProvider,{client,children:React.createElement(ClientSyncPanel,{clientId:id})});
 await act(async()=>{renderer=create(render('A'));});assert.match(JSON.stringify(renderer.toJSON()),/读取 B 同步尝试/);
 await act(async()=>renderer.update(render('B')));await act(async()=>renderer.update(render('A')));
 await act(async()=>pending[0](view('A','stale-A')));assert.doesNotMatch(JSON.stringify(renderer.toJSON()),/stale-A/);
 await act(async()=>pending[2](view('A','latest-A')));assert.match(JSON.stringify(renderer.toJSON()),/latest-A/);assert.match(JSON.stringify(renderer.toJSON()),/那次结果未记录/);
 await act(async()=>pending[1](view('B','stale-B')));assert.doesNotMatch(JSON.stringify(renderer.toJSON()),/stale-B/);
 const refresh=()=>renderer.root.findAllByType('button')[0].props.onClick();
 await act(async()=>{void refresh();});assert.doesNotMatch(JSON.stringify(renderer.toJSON()),/latest-A/);
 await act(async()=>pending[3]({ok:false,error:{source:'fetch',code:'INTERNAL_ERROR',message:'failed',requestId:'read-failed'}}));assert.match(JSON.stringify(renderer.toJSON()),/同步尝试读取失败/);
 await act(async()=>{void refresh();});await act(async()=>pending[4](view('A')));assert.match(JSON.stringify(renderer.toJSON()),/尚无成功登记/);
 await act(async()=>renderer.update(render('A',{...api})));await act(async()=>renderer.update(render('A',api)));
 await act(async()=>pending[5](view('A','stale-api')));assert.doesNotMatch(JSON.stringify(renderer.toJSON()),/stale-api/);
 await act(async()=>renderer.unmount());await act(async()=>pending[6](view('A','unmounted')));
 assert.deepEqual(calls,['A','B','A','A','A','A','A']);
}
