import assert from 'node:assert/strict';
import fs from 'node:fs/promises';
import {spawnSync} from 'node:child_process';
import {pathToFileURL} from 'node:url';
const [out,base,mode,modulePath,chrome,db,python]=process.argv.slice(2);
const f=JSON.parse(await fs.readFile(out+'/fixture.json'));
const {chromium}=await import(pathToFileURL(modulePath));
const browser=await chromium.launch({executablePath:chrome,headless:true,args:['--no-sandbox','--disable-dev-shm-usage']});
const requests=[],responses=[],checks=[];
let renamed=false;
const sql=statement=>{const r=spawnSync(python,['-c','import sqlite3,sys;c=sqlite3.connect(sys.argv[1]);c.execute(sys.argv[2]);c.commit()',db,statement],{encoding:'utf8'});assert.equal(r.status,0,r.stderr);};
try{
 const page=await browser.newPage({viewport:{width:1440,height:1100}});
 page.on('request',r=>{if(r.url().includes('/api/v1/'))requests.push({method:r.method(),url:r.url()});});
 page.on('response',r=>{if(r.url().includes('/scope-history'))responses.push(r);});
 page.on('pageerror',error=>checks.push({pageerror:String(error)}));
 await page.goto(base+'/statistics');
 const region=page.getByRole('region',{name:'Node scope 接收观察历史',exact:true});
 const select=region.getByLabel('已加载页发现的对象',{exact:true});
 const click=async name=>region.getByRole('button',{name,exact:true}).click();
 const capture=async label=>{
  await page.locator('.statistics-table').evaluateAll(nodes=>nodes.forEach(n=>{n.scrollLeft=0;}));
  await fs.writeFile(out+'/browser-'+mode+'-'+label+'.txt',await page.locator('main').innerText());
  await page.screenshot({path:out+'/browser-'+mode+'-'+label+'.png',fullPage:true});
 };
 await page.getByLabel('Node',{exact:true}).selectOption(f.node_id);
 assert.equal(requests.filter(r=>r.url.includes('/scope-history')).length,0);
 await region.getByLabel('scope from',{exact:true}).fill(f.from);
 await region.getByLabel('scope to',{exact:true}).fill(f.to);
 await region.getByLabel('scope 每批点数',{exact:true}).fill(String(f.limit));
 const loaded=async n=>{await region.locator('tbody tr').nth(n-1).waitFor();};
 const candidates=async()=>select.locator('option').evaluateAll(nodes=>nodes.map(n=>n.value).filter(Boolean));
 for(const scope of ['client','inbound','outbound']){
  const expected=f.expected[scope].items;
  await region.getByLabel('scope',{exact:true}).selectOption(scope);await click('查询 scope 历史');await loaded(1);
  const initial=await candidates();assert.deepEqual(initial,expected[0].rows.map(r=>r.scope_id));
  assert.equal(await select.inputValue(),'');assert.equal(await region.locator('circle').count(),0);
  const oldId=expected[0].rows.find(r=>!expected[1].rows.some(s=>s.scope_id===r.scope_id)).scope_id;
  const newId=expected[1].rows.find(r=>!expected[0].rows.some(s=>s.scope_id===r.scope_id)).scope_id;
  await select.selectOption(oldId);
  if(mode==='failure' && scope==='client'){
   const before=await region.locator('tbody').innerText();
   sql('ALTER TABLE node_traffic_history RENAME TO scope_history_read_fault');renamed=true;
   await click('继续加载 scope');await region.getByText('scope 续读失败；已加载事实和 cursor 保留，本次快照尚未读完。',{exact:true}).waitFor();
   assert.equal(await region.locator('tbody').innerText(),before);await region.getByRole('alert').filter({hasText:'INTERNAL_ERROR'}).waitFor();
   const failed=responses.at(-1);assert.equal(failed.status(),500);const body=await failed.json();assert.equal(body.ok,false);assert.equal(body.data,undefined);assert.equal(body.error.code,'INTERNAL_ERROR');assert.ok(body.request_id);assert.ok(!JSON.stringify(body).includes('scope_history_read_fault'));
   await fs.writeFile(out+'/browser-failure-http.json',JSON.stringify(body,null,2));await capture('SQL-failure');
   sql('ALTER TABLE scope_history_read_fault RENAME TO node_traffic_history');renamed=false;await click('重试 scope 继续加载');
  }else await click('继续加载 scope');
  await loaded(2);assert.ok((await region.innerText()).includes('已读完本次快照'));
  assert.equal(await select.inputValue(),oldId);assert.ok((await candidates()).includes(newId));assert.ok((await candidates()).includes(oldId));
  const missingCells=await region.locator('tbody tr').nth(1).locator('td').allTextContents();
  assert.ok(missingCells[3].includes('该接收点缺少所选 scope_id 行'));assert.deepEqual(missingCells.slice(5),['—','—','—','—']);
  assert.equal(await region.locator('circle').count(),3); // only the true zero first row, no fake second point
  await capture(scope+'-missing-historical-id');
  const ids=[...new Set(expected.flatMap(i=>i.rows.map(r=>r.scope_id)))];
  assert.deepEqual(await candidates(),ids);
  for(const id of ids){
   await select.selectOption(id);
   const actualRows=await region.locator('tbody tr').all();assert.equal(actualRows.length,expected.length);
   for(let index=0;index<expected.length;index++){
    const item=expected[index],row=item.rows.find(r=>r.scope_id===id),cells=await actualRows[index].locator('td').allTextContents();
    assert.deepEqual(cells.slice(0,3),[item.sample_id,item.received_at,item.source]);assert.equal(cells[4],id);
    if(row)assert.deepEqual(cells.slice(5),[row.uplink_total,row.downlink_total,row.cycle_usage,row.updated_at]);
    else {assert.ok(cells[3].includes('该接收点缺少所选 scope_id 行'));assert.deepEqual(cells.slice(5),['—','—','—','—']);}
    checks.push({scope,scope_id:id,sample_id:item.sample_id,DOM:cells});
   }
   const plots=await region.locator('svg').all();assert.equal(plots.length,3);
   for(const [index,lane] of ['uplink_total','downlink_total','cycle_usage'].entries()){
    const points=await plots[index].locator('circle').evaluateAll(nodes=>nodes.map(n=>({sample:n.getAttribute('data-sample-id'),x:Number(n.getAttribute('cx')),y:Number(n.getAttribute('cy')),title:n.querySelector('title').textContent})));
    const available=expected.filter(i=>i.rows.some(r=>r.scope_id===id));assert.equal(points.length,available.length);
    for(let i=0;i<points.length;i++){
     const item=available[i],row=item.rows.find(r=>r.scope_id===id);
     assert.equal(points[i].sample,item.sample_id);assert.ok(points[i].title.includes(item.received_at));assert.ok(points[i].title.includes(lane+': '+row[lane]+' B'));assert.ok(points[i].title.includes(row.updated_at));
     assert.ok(Math.abs(points[i].x-(42+(Date.parse(item.received_at)-Date.parse(f.from))/(Date.parse(f.to)-Date.parse(f.from))*658))<.0001);
     if(row[lane]==='0')assert.equal(points[i].y,150);
    }
    checks.push({scope,scope_id:id,lane,points});
   }
   assert.equal(await region.locator('svg path,svg polyline').count(),0);
  }
  await capture(scope+'-exact-values');
  // An explicit reread must send a fresh cursorless page and clear old pages.
  const count=responses.length;await click('重读 scope 当前范围');
  await region.getByText('还有记录',{exact:false}).waitFor();
  assert.equal(await region.locator('tbody tr').count(),1);assert.equal(await select.inputValue(),'');
  assert.equal(responses.length,count+1);assert.equal(new URL(responses.at(-1).url()).searchParams.has('cursor'),false);
  await click('继续加载 scope');await loaded(2);assert.ok((await region.innerText()).includes('已读完本次快照'));
 }
 if(mode==='live'){
  // Query a short exact range to visibly separate actual 30s reception positions.
  const [first,second]=f.expected.client.items;
  const end=new Date(Date.parse(second.received_at)+1000).toISOString();
  await region.getByLabel('scope',{exact:true}).selectOption('client');await region.getByLabel('scope from',{exact:true}).fill(first.received_at);await region.getByLabel('scope to',{exact:true}).fill(end);await click('查询 scope 历史');await loaded(1);await click('继续加载 scope');await loaded(2);
  await select.selectOption(first.rows[0].scope_id);
  const xs=await region.locator('svg').first().locator('circle').evaluateAll(nodes=>nodes.map(n=>Number(n.getAttribute('cx'))));assert.equal(xs[0],42);assert.ok(xs[1]>600);await capture('actual-receive-time');
  // Existing Node and resource panels still work without erasing scope state.
  await page.getByLabel('from',{exact:true}).fill(f.from);await page.getByLabel('to',{exact:true}).fill(f.to);await page.getByRole('button',{name:'查询历史',exact:true}).click();
  await page.getByRole('region',{name:'Node 接收观察历史',exact:true}).locator('tbody tr').first().waitFor();
  await page.getByLabel('资源 from',{exact:true}).fill(f.from);await page.getByLabel('资源 to',{exact:true}).fill(f.to);await page.getByRole('button',{name:'查询资源历史',exact:true}).click();
  await page.getByRole('region',{name:'Node 资源接收观察历史',exact:true}).locator('tbody tr').first().waitFor();assert.equal(await region.locator('tbody tr').count(),2);await capture('normal-independent-panels');
 }
 await page.getByLabel('Node',{exact:true}).selectOption(f.uncollected_id);await click('查询 scope 历史');await region.getByText('此范围没有 scope 接收记录（含尚未采集 Node）；未补零。',{exact:true}).waitFor();await capture('uncollected');
 await page.getByLabel('Node',{exact:true}).selectOption(f.node_id);await region.getByLabel('scope from',{exact:true}).fill('2000-01-01T00:00:00Z');await region.getByLabel('scope to',{exact:true}).fill('2000-01-02T00:00:00Z');await click('查询 scope 历史');await region.getByText('此范围没有 scope 接收记录（含尚未采集 Node）；未补零。',{exact:true}).waitFor();await capture('empty-range');
 assert.ok(requests.every(r=>r.method==='GET'));assert.ok(!checks.some(c=>c.pageerror));
 // The actual wire cursor must be reused, including after a failed continuation.
 for(const scope of ['client','inbound','outbound']){
  const pages=[];for(const response of responses){if(response.status()===200){const body=await response.json();if(body.data.scope===scope&&body.data.from===f.expected[scope].from&&body.data.to===f.expected[scope].to)pages.push({url:response.url(),data:body.data});}}
  assert.ok(pages.length>=4);assert.equal(new URL(pages[1].url).searchParams.get('cursor'),pages[0].data.next_cursor);assert.equal(new URL(pages[2].url).searchParams.get('cursor'),null);
 }
 console.log(mode+': external input exact rows/IDs/time, normal discovery/new and missing IDs/zero, true continuation/reread/retry, GET-only and reopen verified');
}finally{
 if(renamed)sql('ALTER TABLE scope_history_read_fault RENAME TO node_traffic_history');
 const http=[];for(const response of responses){try{http.push({url:response.url(),status:response.status(),body:await response.json()});}catch(error){http.push({error:String(error)});}}
 await fs.writeFile(out+'/browser-'+mode+'-requests.json',JSON.stringify(requests,null,2));await fs.writeFile(out+'/browser-'+mode+'-http.json',JSON.stringify(http,null,2));await fs.writeFile(out+'/browser-'+mode+'-checks.json',JSON.stringify(checks,null,2));
 await browser.close();
}
