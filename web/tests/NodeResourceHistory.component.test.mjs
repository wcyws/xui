import assert from 'node:assert/strict';
import React from 'react';
import {act,create} from 'react-test-renderer';
import {createServer} from 'vite';
import {fileURLToPath} from 'node:url';
const vite=await createServer({root:fileURLToPath(new URL('..',import.meta.url)),server:{middlewareMode:true,hmr:false},optimizeDeps:{noDiscovery:true,include:[]},appType:'custom'});
let renderer;
try{
 globalThis.IS_REACT_ACT_ENVIRONMENT=true;
 const {NodeResourceHistory}=await vite.ssrLoadModule('/src/features/statistics/NodeResourceHistory.tsx');
 const {ApiProvider}=await vite.ssrLoadModule('/src/api/context.tsx');
 const {testResourceHistoryREST}=await vite.ssrLoadModule('/src/api/node-resource-history.test.ts');await testResourceHistoryREST(assert);
 const requests=[],client=name=>({getNodeResourceHistory:(id,q)=>new Promise(resolve=>requests.push({name,id,q,resolve}))});const a=client('a'),b=client('b');
 const show=async(api=a,nodeId='A')=>act(async()=>{const tree=React.createElement(ApiProvider,{client:api},React.createElement(NodeResourceHistory,{nodeId}));if(renderer)renderer.update(tree);else renderer=create(tree);});
 const text=()=>JSON.stringify(renderer.toJSON());
 const change=async(label,value)=>act(async()=>renderer.root.findAll(n=>n.props['aria-label']===label)[0].props.onChange({target:{value}}));
 const click=async name=>act(async()=>renderer.root.findAllByType('button').find(n=>n.children.includes(name)).props.onClick());
 const query=async()=>act(async()=>renderer.root.findByType('form').props.onSubmit({preventDefault(){}}));
 const at='2026-10-16T00:00:00Z',to='2026-10-16T00:00:10Z';
 const system={cpu:{usage_percent:0,sample_interval_ms:100},load:{load1:1,load5:5,load15:15},memory:{total_bytes:'18446744073709551615',available_bytes:'0',used_bytes:'9007199254741329'},swap:{total_bytes:'0',free_bytes:'0',used_bytes:'0'},disk:{path:'/',total_bytes:'0',free_bytes:'0',used_bytes:'0'},network:[{name:'lo',received_bytes:'9007199254741329',sent_bytes:'0'}],uptime:{seconds:'0'},kernel:null,unavailable:{kernel:'unavailable'}};
 const xray={runtime:{pid:0,rss_bytes:'9007199254741553',started_at:at,exit_status:0},version:null,automatic_restart_count:'0',listeners:[],unavailable:{version:'unavailable'}};
 const page=(tag,resource='system',cursor=null,value=resource==='system'?system:xray)=>({ok:true,value:{node_id:'A',resource,from:at,to,read_at:tag,items:[{sample_id:tag,received_at:'2026-10-16T00:00:02Z',section:{value,duration_ns:'9007199254741329',error:null}}],next_cursor:cursor}});
 const resolve=async result=>act(async()=>requests.at(-1).resolve(result));
 await show();assert.equal(requests.length,0);await change('资源 from',at);await change('资源 to',to);await change('资源每批点数','1');await query();await resolve(page('1','system','real-cursor'));
 assert.match(text(),/18446744073709551615/);assert.match(text(),/9007199254741329/);assert.match(text(),/未取得/);assert.equal(renderer.root.findAllByType('circle')[0].props.cx,173.6);assert.equal(renderer.root.findAllByType('circle')[0].props.cy,150);
 await change('资源指标','RX:lo');assert.match(JSON.stringify(renderer.root.findByType('title').children),/9007199254741329/);
 await click('继续加载资源');assert.equal(requests.at(-1).q.cursor,'real-cursor');await resolve({ok:false,error:{cause:'backend_error',code:'INTERNAL_ERROR',message:'internal error'}});assert.match(text(),/资源续读失败/);assert.match(text(),/18446744073709551615/);
 await click('重试资源继续加载');assert.equal(requests.at(-1).q.cursor,'real-cursor');await resolve(page('2'));assert.equal(renderer.root.findAllByType('circle').length,2);
 await click('重读资源当前范围');const old=requests.at(-1);await click('重读资源当前范围');assert.equal(requests.at(-1).q.cursor,undefined);await act(async()=>old.resolve(page('late-reread')));assert.doesNotMatch(text(),/late-reread/);await resolve(page('fresh'));
 for(const [label,value,restore] of [['资源 from','2026-10-16T00:00:01Z',at],['资源每批点数','2','1'],['资源','xray','system']]){await query();const stale=requests.at(-1);await change(label,value);await change(label,restore);await act(async()=>stale.resolve(page('late-input')));assert.doesNotMatch(text(),/late-input/);}
 await query();const oldNode=requests.at(-1);await show(a,'B');await show(a,'A');await act(async()=>oldNode.resolve(page('late-node')));assert.doesNotMatch(text(),/late-node/);
 await query();const oldSource=requests.at(-1);await show(b);await show(a);await act(async()=>oldSource.resolve(page('late-source')));assert.doesNotMatch(text(),/late-source/);
 await change('资源','xray');await query();await resolve(page('x1','xray'));assert.match(text(),/9007199254741553/);assert.match(text(),/成功空集合/);await change('资源指标','restart');assert.match(JSON.stringify(renderer.root.findByType('title').children),/: 0 次/);
 await query();const failed=page('failed','xray');failed.value.items[0].section.error='section_failed';await resolve(failed);assert.equal(renderer.root.findAllByType('circle').length,0);assert.doesNotMatch(text(),/9007199254741553/);assert.match(text(),/段采集失败/);
 await query();await resolve({...page('empty','xray'),value:{...page('empty','xray').value,items:[]}});assert.match(text(),/此范围没有资源接收记录/);
 await query();const unmounted=requests.at(-1);await act(async()=>renderer.unmount());await act(async()=>unmounted.resolve(page('after-unmount')));
 console.log('Resource history REST shape/precision and component metrics/availability/keyset/source ABA/input/reread/unmount PASS');
}finally{if(renderer)renderer.unmount();await vite.close();}
