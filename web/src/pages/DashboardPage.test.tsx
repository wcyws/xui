// @ts-nocheck -- executed by the repository's Vite SSR/component test harness.
import assert from 'node:assert/strict';
import React from 'react';
import { act, create } from 'react-test-renderer';
import { ApiProvider } from '../api/context';
import { unavailableApiClient } from '../api/unavailableApiClient';
import { DashboardPage } from './DashboardPage';

export async function runDashboardProbeTests() {
 const ok=value=>({ok:true,value});
 const card={node_id:'node',alias:'Two ingresses',management:{state:'ready',observed_at:'2026-10-16T00:00:00Z'},candidates:[{inbound_id:'one',label:'First',client_ids:['existing']},{inbound_id:'two',label:'Second',client_ids:['existing']}],selections:[]};
 let reads=0,posts=0,puts=0,resolvePost;const timers=[];
 const original=setInterval;globalThis.setInterval=(fn,ms)=>{timers.push({fn,ms});return 1;};
 const client={...unavailableApiClient,getNodeQuota:id=>unavailableApiClient.getNodeQuota(id),getDashboardSummary:async()=>({ok:false,error:{code:'UNAVAILABLE',message:'summary missing'}}),getNodeDetail:id=>unavailableApiClient.getNodeDetail(id),getNodeHealthCards:async()=>{reads++;return ok([structuredClone(card)]);},putProbeSelections:async(_id,s)=>{puts++;assert.equal(s[0].client_id,'existing');return ok([]);},probeNode:()=>{posts++;return new Promise(resolve=>resolvePost=resolve);}};
 let renderer;
 try {
  await act(async()=>{renderer=create(<ApiProvider client={client}><DashboardPage/></ApiProvider>);});
  const text=()=>JSON.stringify(renderer.toJSON());
  const button=label=>renderer.root.findAllByType('button').find(x=>x.children.join('')===label);
  const click=async label=>act(async()=>{button(label).props.onClick();});
  assert.match(text(),/Two ingresses/);assert.match(text(),/Not selected/);assert.equal(posts,0);assert.equal(puts,0);
  assert.equal(timers[0].ms,30000);await act(async()=>timers[0].fn());assert.equal(reads,2);assert.equal(posts,0);
  await click('Choose monitored connections');
  const check=renderer.root.findAllByType('input').find(x=>x.props.type==='checkbox');
  await act(async()=>check.props.onChange({target:{checked:true}}));
  const select=renderer.root.findByType('select');assert.equal(select.props.value,'');assert.equal(button('Save monitoring choices').props.disabled,true);
  await click('Cancel');assert.equal(puts,0);
  await click('Check selected connections now');assert.equal(posts,1);
  const next={...client,getNodeHealthCards:async()=>ok([{...card,alias:'New source'}])};
  await act(async()=>renderer.update(<ApiProvider client={next}><DashboardPage/></ApiProvider>));
  await act(async()=>resolvePost(ok({id:'old-task',kind:'node.probe',status:'queued',phase:'queued'})));
  assert.match(text(),/New source/);assert.doesNotMatch(text(),/old-task/);
  console.log('Dashboard probe behavior PASS: independent cards, 30s GET only, explicit selection/cancel, late source isolation');
 } finally {if(renderer)await act(async()=>renderer.unmount());globalThis.setInterval=original;}
}
