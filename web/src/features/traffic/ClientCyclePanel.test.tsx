import React from 'react';
// @ts-expect-error The existing renderer test dependency has no declaration package.
import {act,create} from 'react-test-renderer';
import {ApiProvider} from '../../api/context';
import {unavailableApiClient} from '../../api/unavailableApiClient';
import {ClientCyclePanel} from './ClientCyclePanel';
export async function testClientCyclePanel(assert: any){
 let finish: any;const reads: string[]=[];const at='2030-01-02T03:04:05.123456789Z';
 const view=(id: string)=>({ok:true as const,value:{client_id:id,reset_policy:null,plan_id:null,recent_plan_id:'a'.repeat(64),next_reset_at:null,last_reset_at:at,last_committed_at:at,last_cycle:{client_id:id,plan_id:'a'.repeat(64),reset_at:at,committed_at:at,usage_present:false,sync:null,sync_recorded_at:null,sync_error:null},last_failure:null,read_at:at}});
 const api={...unavailableApiClient,getClientCycle:async(id: string)=>{reads.push(id);return reads.length===1 ? new Promise<any>(r=>finish=r) : view(id);}};
 let renderer: any;const render=(id: string)=>React.createElement(ApiProvider,{client:api,children:React.createElement(ClientCyclePanel,{clientId:id})});
 (globalThis as typeof globalThis & {IS_REACT_ACT_ENVIRONMENT:boolean}).IS_REACT_ACT_ENVIRONMENT=true;
 await act(async()=>{renderer=create(render('A'));});
 await act(async()=>{renderer.update(render('B'));});await act(async()=>finish(view('A')));
 let text=JSON.stringify(renderer.toJSON());assert.match(text,/Client B 自动周期 · /);assert.match(text,/历史计划成功周期/);assert.match(text,/收据未记录/);assert.doesNotMatch(text,/"A"/);
 const refresh=renderer.root.findAllByType('button')[0];await act(async()=>refresh.props.onClick());assert.deepEqual(reads,['A','B','B']);
 await act(async()=>renderer.unmount());
}
