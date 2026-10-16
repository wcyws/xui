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
 page.on('response',r=>{if(r.url().includes('/resource-history'))responses.push(r);});
 await page.goto(base+'/statistics');
 const region=page.getByRole('region',{name:'Node 资源接收观察历史',exact:true});
 await page.getByLabel('Node',{exact:true}).selectOption(f.node_id);
 assert.equal(requests.filter(r=>r.url.includes('/resource-history')).length,0);
 await page.getByLabel('资源 from',{exact:true}).fill(f.from);await page.getByLabel('资源 to',{exact:true}).fill(f.to);await page.getByLabel('资源每批点数',{exact:true}).fill(String(f.limit));
 const capture=async label=>{await page.locator('.statistics-table').evaluateAll(nodes=>nodes.forEach(n=>{n.scrollLeft=0;}));await fs.writeFile(out+'/browser-'+label+'.txt',await page.locator('main').innerText());await page.screenshot({path:out+'/browser-'+label+'.png',fullPage:true});};
 const click=async name=>region.getByRole('button',{name,exact:true}).click();
 for(const resource of ['system','xray']){
  await page.getByLabel('资源',{exact:true}).selectOption(resource);await click('查询资源历史');
  await region.locator('tbody tr').first().waitFor();
  const expected=f.expected[resource].items;
  if(mode==='failure' && resource==='system'){
   const before=await region.locator('tbody').innerText();
   sql('ALTER TABLE node_traffic_history RENAME TO resource_history_read_fault');renamed=true;
   await click('继续加载资源');await region.getByText('资源续读失败；已加载事实保留，本次快照尚未读完。',{exact:true}).waitFor();
   await region.getByRole('alert').filter({hasText:'INTERNAL_ERROR'}).waitFor();assert.equal(await region.locator('tbody').innerText(),before);assert.ok((await region.innerText()).includes('还有记录'));
   const failed=responses.at(-1);assert.equal(failed.status(),500);const body=await failed.json();assert.equal(body.ok,false);assert.equal(body.error.code,'INTERNAL_ERROR');assert.ok(body.request_id);assert.equal(body.data,undefined);assert.ok(!JSON.stringify(body).includes('resource_history_read_fault'));
   await fs.writeFile(out+'/browser-failure-http.json',JSON.stringify(body,null,2));await capture('continuation-SQL-failure');
   sql('ALTER TABLE resource_history_read_fault RENAME TO node_traffic_history');renamed=false;
   await click('重试资源继续加载');await region.locator('tbody tr').nth(1).waitFor();checks.push({sql_failure:'actual missing range table → safe500; first page and unread cursor retained; explicit retry restores same page'});
  }
  let loaded=await region.locator('tbody tr').count();
  while(await region.getByRole('button',{name:'继续加载资源',exact:true}).count()){
   await click('继续加载资源');loaded++;await region.locator('tbody tr').nth(loaded-1).waitFor();
  }
  const rows=await region.locator('tbody tr').all();assert.equal(rows.length,expected.length);
  for(let index=0;index<rows.length;index++){
   const item=expected[index],row=rows[index],section=item.section;
   const cells=await row.locator('td').allTextContents();assert.deepEqual(cells.slice(0,4),[item.sample_id,item.received_at,section.duration_ns+' ns',section.error??'成功']);
   assert.equal(section.error,null);await row.locator('summary').click();
   const field=async(label,expected)=>{const div=row.locator('dl > div').filter({has:page.locator('dt',{hasText:label})});const actual=await div.locator('dd').innerText();assert.equal(actual,expected,label);checks.push({resource,sample_id:item.sample_id,field:label,actual});};
   const v=section.value;
   if(resource==='system'){
    await field('CPU busy',`${v.cpu.usage_percent} % · ${v.cpu.sample_interval_ms} ms`);
    await field('Load 1',`${v.load.load1} / ${v.load.load5} / ${v.load.load15}`);
    await field('Memory total',`${v.memory.total_bytes} / ${v.memory.available_bytes} / ${v.memory.used_bytes} B`);
    await field('Swap total',`${v.swap.total_bytes} / ${v.swap.free_bytes} / ${v.swap.used_bytes} B`);
    await field('Disk path',`${v.disk.path} · ${v.disk.total_bytes} / ${v.disk.free_bytes} / ${v.disk.used_bytes} B`);
    await field('Uptime',v.uptime.seconds);await field('Kernel release',v.kernel.release);
    const network=row.locator('dl > div').filter({has:page.locator('dt',{hasText:'逐网卡累计'})});
    assert.deepEqual(await network.locator('li').allTextContents(),v.network.map(n=>`${n.name} · RX ${n.received_bytes} B · TX ${n.sent_bytes} B`));
   }else{
    await field('Runtime PID',`${v.runtime.pid} / ${v.runtime.rss_bytes} B`);await field('Runtime started_at',v.runtime.started_at);await field('Runtime exit_status',String(v.runtime.exit_status));await field('Version',v.version);await field('Automatic restart count',v.automatic_restart_count);
    const listeners=row.locator('dl > div').filter({has:page.locator('dt',{hasText:'Listeners protocol'})});
    if(v.listeners.length===0)assert.equal(await listeners.locator('dd').innerText(),'成功空集合');else assert.deepEqual(await listeners.locator('li').allTextContents(),v.listeners.map(l=>`${l.protocol} / ${l.address} / ${l.port}`));
   }
  }
  // Exercise every normal metric option against original safe values. No resampling.
  const select=page.getByLabel('资源指标',{exact:true});
  const options=await select.locator('option').evaluateAll(nodes=>nodes.map(n=>({id:n.value,label:n.textContent})));
  const value=(item,id)=>{const v=item.section.value;if(resource==='xray')return id==='rss'?v.runtime.rss_bytes:v.automatic_restart_count;if(id==='cpu')return String(v.cpu.usage_percent);if(id.startsWith('load'))return String(v.load[id]);if(id==='uptime')return v.uptime.seconds;if(id.startsWith('RX:')||id.startsWith('TX:')){const n=v.network.find(n=>n.name===id.slice(3));return n?.[id.startsWith('RX:')?'received_bytes':'sent_bytes']??null;}const [group,key]=id.split('.');return v[group]?.[key]??null;};
  for(const option of options){
   await select.selectOption(option.id);
   const points=await region.locator('svg circle').evaluateAll(nodes=>nodes.map(n=>({sample:n.getAttribute('data-sample-id'),x:Number(n.getAttribute('cx')),title:n.querySelector('title').textContent})));
   const available=expected.filter(i=>value(i,option.id)!==null);assert.equal(points.length,available.length);
   for(let i=0;i<points.length;i++){
    const item=available[i],actual=value(item,option.id);assert.equal(points[i].sample,item.sample_id);assert.ok(points[i].title.includes(item.received_at));assert.ok(points[i].title.includes(': '+actual+' '));
    assert.ok(Math.abs(points[i].x-(42+(Date.parse(item.received_at)-Date.parse(f.from))/(Date.parse(f.to)-Date.parse(f.from))*658))<.1);
   }
   assert.equal(await region.locator('svg polyline,svg path').count(),0);checks.push({resource,metric:option.id,points});
  }
  assert.ok((await region.innerText()).includes('已读完本次快照'));await capture(mode+'-'+resource);
 }
 // Existing traffic and current mode remain independently usable on this same page.
 await page.getByLabel('from',{exact:true}).fill(f.from);await page.getByLabel('to',{exact:true}).fill(f.to);await page.getByLabel('每批点数',{exact:true}).fill('1');await page.getByRole('button',{name:'查询历史',exact:true}).click();
 const traffic=page.getByRole('region',{name:'Node 接收观察历史',exact:true});await traffic.locator('tbody tr').first().waitFor();
 await page.getByRole('region',{name:'中心当前 mode',exact:true}).getByText('当前策略未配置（404）。',{exact:true}).waitFor();
 assert.equal(await region.locator('tbody tr').count(),f.expected.xray.items.length);checks.push({regression:'independent resource result survives normal traffic query; current policy genuinely absent404'});
 await page.getByLabel('Node',{exact:true}).selectOption(f.uncollected_id);await click('查询资源历史');await region.getByText('此范围没有资源接收记录（含尚未采集 Node）；未补零。',{exact:true}).waitFor();await capture(mode+'-uncollected');
 await page.getByLabel('Node',{exact:true}).selectOption(f.node_id);await page.getByLabel('资源 from',{exact:true}).fill('2000-01-01T00:00:00Z');await page.getByLabel('资源 to',{exact:true}).fill('2000-01-02T00:00:00Z');await click('查询资源历史');await region.getByText('此范围没有资源接收记录（含尚未采集 Node）；未补零。',{exact:true}).waitFor();await capture(mode+'-empty-range');
 assert.ok(requests.every(r=>r.method==='GET'));
 const http=[];for(const response of responses)http.push({url:response.url(),status:response.status(),body:await response.json()});
 const full=http.filter(r=>r.status===200&&r.body.data.node_id===f.node_id&&r.body.data.from===f.expected.system.from&&r.body.data.to===f.expected.system.to);
 for(const resource of ['system','xray']){
  const pages=full.filter(r=>r.body.data.resource===resource);assert.equal(pages.length,f.expected[resource].items.length);
  assert.equal(new URL(pages[0].url).searchParams.get('cursor'),null);
  for(let i=1;i<pages.length;i++)assert.equal(new URL(pages[i].url).searchParams.get('cursor'),pages[i-1].body.data.next_cursor);
 }
 await fs.writeFile(out+'/browser-'+mode+'-requests.json',JSON.stringify(requests,null,2));await fs.writeFile(out+'/browser-'+mode+'-http.json',JSON.stringify(http,null,2));await fs.writeFile(out+'/browser-'+mode+'-checks.json',JSON.stringify(checks,null,2));
 console.log(mode+': exact resource fields and every metric, real cursors/time positions, empty/uncollected, traffic/mode regression and GET-only verified');
}finally{if(renamed)sql('ALTER TABLE resource_history_read_fault RENAME TO node_traffic_history');await browser.close();}
