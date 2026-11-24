import assert from 'node:assert/strict';
import {fileURLToPath} from 'node:url';
import {createServer} from 'vite';
import React from 'react';
import {act,create} from 'react-test-renderer';
import {MemoryRouter} from 'react-router-dom';
const vite=await createServer({root:fileURLToPath(new URL('../../../',import.meta.url)),server:{middlewareMode:true},optimizeDeps:{noDiscovery:true,include:[]},appType:'custom'});
let renderer;
try {
 globalThis.IS_REACT_ACT_ENVIRONMENT=true;
 const {DNSRecordsManager}=await vite.ssrLoadModule('/src/features/certificates/DNSRecordsManager.tsx');
 const facts={node_id:'n',provider_id:'p',hostname_id:'h',fqdn:'explicit.invalid',zone_id:'z',zone_name:'invalid',read_at:'2026-10-26T00:00:00Z',records:[{id:'first',name:'explicit.invalid',type:'A',content:'192.0.2.123',ttl:300,proxied:false,proxiable:true},{id:'second',name:'explicit.invalid',type:'A',content:'192.0.2.121',ttl:300,proxied:false,proxiable:true}]};
 const requests=[],pending=[];let resolveRead,resolvePost;
 const client={getDNSRecords:()=>new Promise(r=>resolveRead=r),upsertDNSRecord:(h,input)=>{requests.push({h,input});return new Promise(r=>resolvePost=r);},setDNSProxy:()=>{throw new Error('unexpected proxy');}};
 let props={client,nodeId:'n',nodes:[{id:'n',alias:'Node'}],providers:[{id:'p',name:'CF',zone_id:'z'}],hostnames:[{id:'h',node_id:'n',provider_id:'p',fqdn:'explicit.invalid'}],onRequestPending:value=>pending.push(value)};
 const render=()=>React.createElement(MemoryRouter,null,React.createElement(DNSRecordsManager,props));
 await act(async()=>{renderer=create(render());});
 const root=()=>renderer.root;
 const control=label=>root().find(n=>['select','input'].includes(n.type) && n.props['aria-label']===label);
 const button=name=>root().findAllByType('button').find(n=>n.children.includes(name));
 const click=async name=>{assert.equal(button(name).props.disabled??false,false,name);await act(async()=>{button(name).props.onClick();});};
 const change=async(label,value)=>act(async()=>control(label).props.onChange({target:{value}}));
 const markup=()=>JSON.stringify(renderer.toJSON());
 const update=async patch=>{props={...props,...patch};await act(async()=>renderer.update(render()));};
 await change('DNS 记录服务商','p');await change('DNS 记录主机名','h');await click('读取当前 DNS 记录');
 // Late GET after target/provider/source changes must not authorize a record.
 await change('DNS 记录主机名','');await act(async()=>resolveRead({ok:true,value:facts}));assert(!markup().includes('目标 DNS 记录'));
 await change('DNS 记录主机名','h');await click('读取当前 DNS 记录');await act(async()=>resolveRead({ok:true,value:facts}));
 assert.equal(control('目标 DNS 记录').props.value,'');
 await change('目标 DNS 记录','second');await change('DNS 地址','192.0.2.122');await click('核对 DNS 地址和 TTL 修改');
 await click('取消 DNS 变更');assert.equal(requests.length,0);assert(!markup().includes('role":"dialog'));
 await click('核对 DNS 地址和 TTL 修改');await change('DNS TTL（秒）','600');assert(!markup().includes('role":"dialog'));
 await click('核对 DNS 地址和 TTL 修改');
 const confirm=button('确认 DNS 变更').props.onClick;
 await act(async()=>{confirm();confirm();});assert.equal(requests.length,1);assert.equal(requests[0].input.record_id,'second');assert.deepEqual(pending,[true]);
 // Source changes invalidate the late accepted Task but keep the shared actual
 // POST barrier. API keyed-remount parent passes requestPending to new form.
 await update({client:{...client},requestPending:true});
 await change('DNS 记录主机名','h');assert.equal(button('读取当前 DNS 记录').props.disabled,true);
 await act(async()=>resolvePost({ok:true,value:{id:'late-task',node_id:'n',kind:'cloudflare.dns.upsert',status:'queued',phase:'',progress:0,payload:null}}));
 assert(!markup().includes('late-task'));assert.deepEqual(pending,[true,false]);
 await update({requestPending:false});await click('读取当前 DNS 记录');await act(async()=>resolveRead({ok:true,value:facts}));await change('目标 DNS 记录','second');assert.equal(button('核对 DNS 地址和 TTL 修改').props.disabled,false);
 await click('核对 DNS 地址和 TTL 修改');await act(async()=>renderer.unmount());assert.equal(requests.length,1);
 console.log('explicit second ID; Cancel zero POST; input/source/target/unmount invalidation; single in-flight POST and late-result isolation passed');
} finally {if(renderer)await act(async()=>renderer.unmount());await vite.close();}
