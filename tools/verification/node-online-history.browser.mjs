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
const sql=statement=>{
 const r=spawnSync(python,['-c','import sqlite3,sys;c=sqlite3.connect(sys.argv[1]);c.execute(sys.argv[2]);c.commit()',db,statement],{encoding:'utf8'});
 assert.equal(r.status,0,r.stderr);
};
try{
 const page=await browser.newPage({viewport:{width:1500,height:1100}});
 page.on('request',r=>{if(r.url().includes('/api/v1/'))requests.push({method:r.method(),url:r.url()});});
 page.on('response',r=>{if(r.url().includes('/resource-history'))responses.push(r);});
 await page.goto(base+'/statistics');
 const region=page.getByRole('region',{name:'Node 资源接收观察历史',exact:true});
 await page.getByLabel('Node',{exact:true}).selectOption(f.node_id);
 assert.equal(responses.length,0,'no initial resource query');
 await page.getByLabel('资源',{exact:true}).selectOption('xray_online');
 await page.getByLabel('资源 from',{exact:true}).fill(f.from);
 await page.getByLabel('资源 to',{exact:true}).fill(f.to);
 await page.getByLabel('资源每批点数',{exact:true}).fill(String(f.limit));
 const click=async name=>region.getByRole('button',{name,exact:true}).click();
 const capture=async label=>{
  await fs.writeFile(out+'/browser-'+mode+'-'+label+'.txt',await page.locator('main').innerText());
  await page.screenshot({path:out+'/browser-'+mode+'-'+label+'.png',fullPage:true});
 };
 await click('查询资源历史');await region.locator('tbody tr').first().waitFor();
 const first=await responses[0].json();assert.equal(first.data.resource,'xray_online');assert.equal(first.data.items.length,1);assert.ok(first.data.next_cursor);
 if(mode==='failure-recovery'){
  const original=await region.locator('tbody').innerText();
  const pageReadAt=first.data.read_at;
  sql('ALTER TABLE node_traffic_history RENAME TO online_history_read_fault');renamed=true;
  await click('继续加载资源');
  await region.getByText('资源续读失败；已加载事实保留，本次快照尚未读完。',{exact:true}).waitFor();
  await region.getByRole('alert').filter({hasText:'INTERNAL_ERROR'}).waitFor();
  assert.equal(await region.locator('tbody').innerText(),original);
  assert.ok((await region.innerText()).includes('还有记录'));
  assert.ok((await region.innerText()).includes(pageReadAt));
  const failure=responses.at(-1);assert.equal(failure.status(),500);
  const body=await failure.json();assert.equal(body.ok,false);assert.equal(body.error.code,'INTERNAL_ERROR');assert.ok(body.request_id);assert.equal(body.data,undefined);assert.ok(!JSON.stringify(body).includes('online_history_read_fault'));
  await fs.writeFile(out+'/browser-failure-safe500.json',JSON.stringify(body,null,2));await capture('actual-SQL500');
  sql('ALTER TABLE online_history_read_fault RENAME TO node_traffic_history');renamed=false;
  await click('重试资源继续加载');await region.locator('tbody tr').nth(1).waitFor();
  const lastRequest=new URL(requests.filter(r=>r.url.includes('/resource-history')).at(-1).url);
  assert.equal(lastRequest.searchParams.get('cursor'),first.data.next_cursor);
  checks.push({failure:'actual SQL500 keeps first point, read_at and cursor; same page explicit retry succeeds'});
 }
 const finish=async()=>{
  let loaded=await region.locator('tbody tr').count();
  while(await region.getByRole('button',{name:'继续加载资源',exact:true}).count()){
   await click('继续加载资源');loaded++;await region.locator('tbody tr').nth(loaded-1).waitFor();
  }
  assert.ok((await region.innerText()).includes('已读完本次快照'));
 };
 await finish();
 const success=[];
 for(const response of responses)if(response.status()===200)success.push({url:response.url(),data:(await response.json()).data});
 for(let i=1;i<success.length;i++)assert.equal(new URL(success[i].url).searchParams.get('cursor'),success[i-1].data.next_cursor);
 let items=success.flatMap(r=>r.data.items);
 if(mode==='live'){
  assert.ok(items.some(i=>i.section?.error===null&&i.section.value?.client_ids.includes(f.client_id)),'normal UI must include held identity');
  await capture('held-flow');
  // The stream remains held by the parent while a default scheduler interval
  // passes. An explicit reread takes a new ceiling; no product timer is added.
  await new Promise(resolve=>setTimeout(resolve,33000));
  const previousMax=items.reduce((max,i)=>BigInt(i.sample_id)>max?BigInt(i.sample_id):max,0n);
  await click('重读资源当前范围');await region.locator('tbody tr').first().waitFor();
  const rereadStart=responses.length-1;
  assert.equal(new URL(responses[rereadStart].url()).searchParams.get('cursor'),null);
  await finish();
  const reread=[];
  for(const response of responses.slice(rereadStart))if(response.status()===200)reread.push(...(await response.json()).data.items);
  assert.ok(reread.some(i=>BigInt(i.sample_id)>previousMax),'explicit reread must obtain a later actual sample ceiling');
  checks.push({original_sample_ids:items.map(i=>i.sample_id),reread_sample_ids:reread.map(i=>i.sample_id),new_ceiling:true});
  items=reread;
 }else{
  assert.deepEqual(items,f.expected,'normal browser receives exact original safe points after recovery/reopen');
 }
 const rows=await region.locator('tbody tr').all();assert.equal(rows.length,items.length);
 for(let index=0;index<rows.length;index++){
  const item=items[index],row=rows[index],section=item.section;
  const cells=await row.locator('td').allTextContents();
  assert.equal(cells[0],item.sample_id);assert.equal(cells[1],item.received_at);
  if(section===null){assert.ok(cells[3].includes('缺在线段'));continue;}
  assert.equal(cells[2],section.duration_ns+' ns');
  if(section.error!==null){assert.equal(cells[3],section.error);assert.equal(await row.locator('summary').count(),0);continue;}
  const v=section.value;assert.equal(cells[3],'成功');assert.equal(cells[4],String(v.client_ids.length));await row.locator('summary').click();
  const field=async(label,expected)=>{
   const div=row.locator('dl > div').filter({has:page.locator('dt',{hasText:label})});
   const actual=await div.locator('dd').innerText();assert.equal(actual,expected,label);
  };
  await field('Node ID',v.node_id);await field('在线 Client 身份数',String(v.client_ids.length));await field('Source',v.source);await field('Revision ID',v.revision_id);await field('Core type / version',v.core_type+' / '+v.core_version);await field('Node observed_at',v.observed_at);
  const list=row.locator('dl > div').filter({has:page.locator('dt',{hasText:'全部原 ClientID'})});
  if(v.client_ids.length)assert.deepEqual(await list.locator('li').allTextContents(),v.client_ids);else assert.equal(await list.locator('dd').innerText(),'可信成功空集合（0 个身份）');
  checks.push({sample_id:item.sample_id,client_ids:v.client_ids,observed_at:v.observed_at,received_at:item.received_at,duration_ns:section.duration_ns});
 }
 const points=await region.locator('svg circle').evaluateAll(nodes=>nodes.map(n=>({id:n.getAttribute('data-sample-id'),x:Number(n.getAttribute('cx')),y:Number(n.getAttribute('cy')),title:n.querySelector('title').textContent})));
 const available=items.filter(i=>i.section?.error===null&&i.section.value!==null);
 assert.equal(points.length,available.length);
 for(let i=0;i<points.length;i++){
  const item=available[i],point=points[i];assert.equal(point.id,item.sample_id);assert.ok(point.title.includes(': '+item.section.value.client_ids.length+' 身份'));assert.ok(point.title.includes(item.received_at));
  assert.ok(Math.abs(point.x-(42+(Date.parse(item.received_at)-Date.parse(f.from))/(Date.parse(f.to)-Date.parse(f.from))*658))<.1);
  if(item.section.value.client_ids.length===0)assert.equal(point.y,150);
 }
 assert.equal(await region.locator('svg path,svg polyline').count(),0);
 checks.push({points});await capture('full-history');
 if(mode!=='live'){
  await page.getByLabel('Node',{exact:true}).selectOption(f.uncollected_id);await click('查询资源历史');await region.getByText('此范围没有资源接收记录（含尚未采集 Node）；未补零。',{exact:true}).waitFor();await capture('uncollected');
  await page.getByLabel('Node',{exact:true}).selectOption(f.node_id);await page.getByLabel('资源 from',{exact:true}).fill('2000-01-01T00:00:00Z');await page.getByLabel('资源 to',{exact:true}).fill('2000-01-02T00:00:00Z');await click('查询资源历史');await region.getByText('此范围没有资源接收记录（含尚未采集 Node）；未补零。',{exact:true}).waitFor();await capture('empty-range');
 }
 assert.ok(requests.every(r=>r.method==='GET'));
 const http=[];for(const response of responses)http.push({url:response.url(),status:response.status(),body:await response.json()});
 await fs.writeFile(out+'/browser-'+mode+'-requests.json',JSON.stringify(requests,null,2));
 await fs.writeFile(out+'/browser-'+mode+'-http.json',JSON.stringify(http,null,2));
 await fs.writeFile(out+'/browser-'+mode+'-checks.json',JSON.stringify(checks,null,2));
 console.log(mode+': normal Statistics original IDs/count/three times/real cursors/discrete coordinates/read recovery/reopen verified');
}finally{
 if(renamed)sql('ALTER TABLE online_history_read_fault RENAME TO node_traffic_history');
 await browser.close();
}
