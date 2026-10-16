import assert from 'node:assert/strict';
import fs from 'node:fs/promises';
import {spawnSync} from 'node:child_process';
import {pathToFileURL} from 'node:url';
const [out,base,mode,modulePath,chrome,db,python]=process.argv.slice(2);
const f=JSON.parse(await fs.readFile(out+'/fixture.json'));
const {chromium}=await import(pathToFileURL(modulePath));
const browser=await chromium.launch({executablePath:chrome,headless:true,args:['--no-sandbox','--disable-dev-shm-usage']});
const requests=[],responses=[],checks=[];
try{
 const page=await browser.newPage({viewport:{width:1440,height:1100}});
 page.on('request',r=>{if(r.url().includes('/api/v1/'))requests.push({method:r.method(),url:r.url()});});
 page.on('response',r=>{if(r.url().includes('/traffic-history'))responses.push(r);});
 await page.goto(base+'/statistics');
 await page.getByLabel('Node',{exact:true}).selectOption(f.node_id);
 await page.getByLabel('from',{exact:true}).fill(f.from);
 await page.getByLabel('to',{exact:true}).fill(f.to);
 await page.getByLabel('每批点数',{exact:true}).fill('1');
 await page.getByRole('button',{name:'查询历史',exact:true}).click();
 const history=page.getByRole('region',{name:'Node 接收观察历史',exact:true});
 const modeRegion=page.getByRole('region',{name:'中心当前 mode',exact:true});
 const capture=async label=>{await fs.writeFile(out+'/browser-'+label+'.txt',await page.locator('main').innerText());await page.screenshot({path:out+'/browser-'+label+'.png',fullPage:true});};
 if(mode==='failure'){
  await history.getByText('历史读取失败。',{exact:true}).waitFor();
  await history.getByRole('alert').filter({hasText:'INTERNAL_ERROR'}).waitFor();
  await modeRegion.getByText(new RegExp(f.node_usage_mode)).waitFor();
  await capture('range-SQL-failure');
  const restored=spawnSync(python,['-c',"import sqlite3,sys;c=sqlite3.connect(sys.argv[1]);c.execute('ALTER TABLE history_read_fault RENAME TO node_traffic_history');c.commit()",db],{encoding:'utf8'});
  assert.equal(restored.status,0,restored.stderr);
  await history.getByRole('button',{name:'重读当前范围',exact:true}).click();
  checks.push('actual SQLite range read failed; independent current mode stays visible; same-page explicit reread recovers');
 }
 await history.locator('tbody tr').first().waitFor();
 let loaded=1;
 while(await history.getByRole('button',{name:'继续加载',exact:true}).count()){
  await history.getByRole('button',{name:'继续加载',exact:true}).click();
  loaded++;
  await page.waitForFunction(count=>document.querySelectorAll('section[aria-label="Node 接收观察历史"] tbody tr').length>=count,loaded);
 }
 const rows=await history.locator('tbody tr').all();assert.equal(rows.length,f.expected_items.length);
 for(let i=0;i<rows.length;i++){
  const item=f.expected_items[i];
  assert.deepEqual(await rows[i].locator('td').allTextContents(),[item.sample_id,item.source??'—',item.state,item.received_at,item.node?.inbound_total??'—',item.node?.outbound_total??'—',item.node?.cycle_usage??'—',item.node?.updated_at??'—']);
 }
 const plots=await history.locator('svg').all();assert.equal(plots.length,3);
 const available=f.expected_items.filter(i=>i.state==='available');
 for(const plot of plots){
  const points=await plot.locator('circle').all();assert.equal(points.length,available.length);
  const coords=await plot.locator('circle').evaluateAll(nodes=>nodes.map(n=>({x:Number(n.getAttribute('cx')),title:n.querySelector('title').textContent})));
  assert.ok(coords.every(p=>Number.isFinite(p.x)));
  const seconds=at=>Date.parse(at);
  const delta=seconds(f.to)-seconds(f.from);
  for(let i=0;i<coords.length;i++){assert.ok(Math.abs(coords[i].x-(42+(seconds(available[i].received_at)-seconds(f.from))/delta*658))<0.1);assert.ok(coords[i].title.includes(available[i].received_at));}
  assert.equal(await plot.locator('polyline,path').count(),0);
 }
 assert.ok((await history.innerText()).includes('已读完本次快照'));
 const successful=[];
 for(const response of responses){if(response.status()===200){const envelope=await response.json();successful.push({url:response.url(),body:envelope});}}
 assert.ok(successful.length>=f.expected_items.length);
 for(let i=1;i<f.expected_items.length;i++){
  const cursor=new URL(successful[i].url).searchParams.get('cursor');assert.equal(cursor,successful[i-1].body.data.next_cursor);
 }
 await modeRegion.getByText(new RegExp(f.node_usage_mode)).waitFor();
 await capture(mode+'-all-pages');
 // An empty Node has no samples and its independent policy is genuinely missing.
 await page.getByLabel('Node',{exact:true}).selectOption(f.uncollected_id);
 await page.getByRole('button',{name:'查询历史',exact:true}).click();
 await history.getByText('此范围没有接收观察记录；未补零。',{exact:true}).waitFor();
 await modeRegion.getByText('当前策略未配置（404）。',{exact:true}).waitFor();
 await capture(mode+'-empty');
 assert.ok(requests.every(r=>r.method==='GET'));
 checks.push('normal embedded Statistics: exact table/raw integers and original row time; real cursor continuation; actual time-positioned discrete points; no interpolation; independent current saved mode; empty/missing policy separated');
 await fs.writeFile(out+'/browser-'+mode+'-requests.json',JSON.stringify(requests,null,2));
 await fs.writeFile(out+'/browser-'+mode+'-http.json',JSON.stringify(successful,null,2));
 await fs.writeFile(out+'/browser-'+mode+'-checks.json',JSON.stringify(checks,null,2));
 console.log(checks.join('\n'));
}finally{await browser.close();}
