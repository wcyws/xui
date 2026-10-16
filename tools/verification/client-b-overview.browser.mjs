import assert from 'node:assert/strict';
import fs from 'node:fs/promises';
import {spawnSync} from 'node:child_process';
import {pathToFileURL} from 'node:url';
const [out,base,mode,modulePath,chrome,db,python]=process.argv.slice(2);
const f=JSON.parse(await fs.readFile(out+'/fixture.json'));
const {chromium}=await import(pathToFileURL(modulePath));
const browser=await chromium.launch({executablePath:chrome,headless:true,args:['--no-sandbox','--disable-dev-shm-usage']});
const requests=[],wire=[],checks=[],errors=[];
let renamed=false;
const sql=statement=>{const r=spawnSync(python,['-c','import sqlite3,sys;c=sqlite3.connect(sys.argv[1]);c.execute(sys.argv[2]);c.commit()',db,statement],{encoding:'utf8'});assert.equal(r.status,0,r.stderr);};
try {
 const page=await browser.newPage({viewport:{width:1440,height:1100}});
 page.on('request',r=>{if(r.url().includes('/api/v1/'))requests.push({method:r.method(),url:r.url()});});
 page.on('pageerror',e=>errors.push(String(e)));
 await page.goto(base+'/statistics');
 const region=page.getByRole('region',{name:'全局用户 B 中央入账历史',exact:true});
 const select=region.getByLabel('已加载页发现的 Client',{exact:true});
 const click=name=>region.getByRole('button',{name,exact:true}).click();
 const request=async name=>{
  const [response]=await Promise.all([page.waitForResponse(r=>r.url().includes('/traffic/client-history')),click(name)]);
  const body=await response.json();wire.push({url:response.url(),status:response.status(),body});
  return {body,status:response.status(),url:response.url()};
 };
 const table=name=>region.getByRole('table').filter({has:page.locator('caption').filter({hasText:name})});
 const groups=(items,field)=>[...new Set(items.map(i=>i[field]))].sort().map(id=>{
  const rows=items.filter(i=>i[field]===id);return [id,rows.reduce((s,i)=>s+BigInt(i.uplink_delta),0n).toString(),rows.reduce((s,i)=>s+BigInt(i.downlink_delta),0n).toString()];
 });
 const cells=async name=>Promise.all((await table(name).locator('tbody tr').all()).map(r=>r.locator('td').allTextContents()));
 const verify=async(items,incomplete)=>{
  await region.getByText(`已加载全体事件 ${items.length} 条；`,{exact:false}).waitFor();
  const up=items.reduce((s,i)=>s+BigInt(i.uplink_delta),0n),down=items.reduce((s,i)=>s+BigInt(i.downlink_delta),0n);
  assert.equal(await region.getByLabel('全体中央 B 合计',{exact:true}).innerText(),`全体：上传 ${up} B，下载 ${down} B。`);
  for(const [field,name] of [['client_id','按原 ClientID 分组'],['node_id','按来源 NodeID 分组']]){
   const want=groups(items,field);assert.deepEqual(await cells(name),want);
   assert.equal(want.reduce((s,r)=>s+BigInt(r[1]),0n),up);assert.equal(want.reduce((s,r)=>s+BigInt(r[2]),0n),down);
  }
  const text=await region.innerText();
  assert.ok(text.includes(incomplete?'已加载小计、未读完':'本范围、本次记录上界内全部已记录中央 B 入账合计/分组'));
  if(incomplete)assert.ok(!text.includes('全部已记录中央 B 入账合计/分组'));
  assert.deepEqual(await select.locator('option').evaluateAll(ns=>ns.map(n=>n.value).filter(Boolean)),[...new Set(items.map(i=>i.client_id))].sort());
  checks.push({loaded:items.length,incomplete,total:[up.toString(),down.toString()],clients:groups(items,'client_id'),nodes:groups(items,'node_id')});
 };
 const capture=async label=>{await fs.writeFile(`${out}/browser-${mode}-${label}.txt`,await page.locator('main').innerText());await page.screenshot({path:`${out}/browser-${mode}-${label}.png`,fullPage:true});};
 const details=async items=>{
  for(const id of [f.client_id,f.later_client_id]){
   const n=requests.length;await select.selectOption(id);assert.equal(requests.length,n);
   const want=items.filter(i=>i.client_id===id).map(i=>[i.event_id,i.client_id,i.node_id,i.uplink_delta,i.downlink_delta,i.source,i.source_updated_at,i.received_at]);
   assert.deepEqual(await cells('所选 Client 跨 Node'),want);checks.push({selected:id,details:want});
  }
 };
 assert.equal(await page.getByLabel('Node',{exact:true}).inputValue(),'');
 assert.equal(requests.filter(r=>r.url.includes('/traffic/client-history')).length,0);
 await region.getByLabel('B from',{exact:true}).fill(f.from);await region.getByLabel('B to',{exact:true}).fill(f.to);await region.getByLabel('B 每批记录数',{exact:true}).fill(String(f.limit));
 let expected=mode==='live'?f.expected:JSON.parse(await fs.readFile(out+'/reread-http-history.json'));
 let response=await request('查询 B 入账历史');assert.equal(response.status,200);
 let loaded=[...response.body.data.items],cursor=response.body.data.next_cursor;
 await verify(loaded,true);await select.selectOption(f.client_id);await capture('partial');
 if(mode==='live'){
  await fs.writeFile(out+'/browser-fixed-upper-ready.json',JSON.stringify({cursor,loaded}));
  const deadline=Date.now()+55000;
  while(true){try{await fs.access(out+'/new-event-ready.json');break;}catch{assert.ok(Date.now()<deadline,'new event timeout');await new Promise(r=>setTimeout(r,100));}}
 }
 if(mode==='failure'){
  const before=[await cells('按原 ClientID'),await cells('按来源 NodeID'),await cells('所选 Client 跨 Node')];
  sql('ALTER TABLE client_contribution_history RENAME TO client_history_read_fault');renamed=true;
  response=await request('继续加载 B');assert.equal(response.status,500);assert.equal(new URL(response.url).searchParams.get('cursor'),cursor);
  await region.getByText('B 续读失败；保留已加载事实及 cursor，本次记录上界尚未读完。',{exact:true}).waitFor();
  assert.equal(response.body.ok,false);assert.equal(response.body.data,undefined);assert.equal(response.body.error.code,'INTERNAL_ERROR');assert.ok(response.body.request_id);assert.ok(!JSON.stringify(response.body).includes('client_history_read_fault'));
  assert.deepEqual([await cells('按原 ClientID'),await cells('按来源 NodeID'),await cells('所选 Client 跨 Node')],before);assert.equal(await select.inputValue(),f.client_id);await verify(loaded,true);await capture('SQL-failure');
  sql('ALTER TABLE client_history_read_fault RENAME TO client_contribution_history');renamed=false;
 }
 let retry=mode==='failure';
 while(cursor){
  response=await request(retry?'重试 B 继续加载':'继续加载 B');retry=false;assert.equal(response.status,200);
  assert.equal(new URL(response.url).searchParams.get('cursor'),cursor);
  loaded.push(...response.body.data.items);cursor=response.body.data.next_cursor;
  await verify(loaded,!!cursor);assert.equal(await select.inputValue(),f.client_id);
 }
 assert.deepEqual(loaded,expected.items);await details(loaded);await capture('complete');
 if(mode==='live'){
  expected=JSON.parse(await fs.readFile(out+'/reread-http-history.json'));
  response=await request('重读 B 当前范围');assert.equal(new URL(response.url).searchParams.has('cursor'),false);
  loaded=[...response.body.data.items];cursor=response.body.data.next_cursor;await verify(loaded,true);assert.equal(await select.inputValue(),'');
  assert.equal(await table('所选 Client 跨 Node').count(),0);
  while(cursor){response=await request('继续加载 B');assert.equal(new URL(response.url).searchParams.get('cursor'),cursor);loaded.push(...response.body.data.items);cursor=response.body.data.next_cursor;await verify(loaded,!!cursor);}
  assert.deepEqual(loaded,expected.items);assert.equal(new Set(loaded.map(i=>i.event_id)).size,loaded.length);await details(loaded);await capture('reread-complete');
 }
 assert.ok(requests.every(r=>r.method==='GET'));assert.deepEqual(errors,[]);
 console.log(`${mode}: normal embedded SPA exact three views/every loaded prefix, original detail and true paging PASS`);
} finally {
 if(renamed)sql('ALTER TABLE client_history_read_fault RENAME TO client_contribution_history');
 await fs.writeFile(`${out}/browser-${mode}-requests.json`,JSON.stringify(requests,null,2));await fs.writeFile(`${out}/browser-${mode}-http.json`,JSON.stringify(wire,null,2));await fs.writeFile(`${out}/browser-${mode}-checks.json`,JSON.stringify({checks,errors},null,2));await browser.close();
}
