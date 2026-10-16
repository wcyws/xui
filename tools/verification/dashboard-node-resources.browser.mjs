// Used by dashboard-node-resources.py; all HTTP requests go to the normal Controller.
import assert from 'node:assert/strict';
import fs from 'node:fs/promises';
import {spawnSync} from 'node:child_process';
import {pathToFileURL} from 'node:url';
const [out,base,mode,modulePath,chrome,db] = process.argv.slice(2);
const fixture=JSON.parse(await fs.readFile(out+'/fixture.json'));
const {chromium}=await import(pathToFileURL(modulePath));
const browser=await chromium.launch({executablePath:chrome,headless:true,args:['--no-sandbox','--disable-dev-shm-usage']});
const requests=[],responses=[],checks=[];
try {
 const page=await browser.newPage({viewport:{width:1440,height:1200}});
 page.on('request',r=>{if(r.url().includes('/api/v1/')) requests.push({method:r.method(),path:new URL(r.url()).pathname});});
 page.on('response',r=>{if(new URL(r.url()).pathname===`/api/v1/nodes/${fixture.node_id}`) responses.push(r);});
 await page.goto(base+'/');
 const main=page.getByRole('article',{name:'Node '+fixture.alias,exact:true});
 const empty=page.getByRole('article',{name:'Node '+fixture.uncollected_alias,exact:true});
 const panel=main.getByRole('region',{name:'最近已保存资源',exact:true});
 await empty.getByText('未采集：中心没有该 Node 的完整观察。',{exact:true}).waitFor();
 if(mode==='failure') {
  await panel.getByText('资源读取失败',{exact:true}).waitFor();
  assert.ok((await panel.innerText()).includes('INTERNAL_ERROR'));
  assert.ok(!(await panel.innerText()).includes('未采集'));
  await main.getByRole('button',{name:'Check selected connections now',exact:true}).waitFor();
  assert.ok((await main.innerText()).includes('Management:'));
  await fs.writeFile(out+'/browser-failure.txt',await page.locator('main').innerText());
  await page.screenshot({path:out+'/browser-failure.png',fullPage:true});
  const failed=responses.at(-1);assert.equal(failed.status(),500);await fs.writeFile(out+'/browser-failure-http.json',JSON.stringify(await failed.json(),null,2));
  const restored=spawnSync('python3',['-c',"import sqlite3,sys; c=sqlite3.connect(sys.argv[1]); c.execute('UPDATE node_observations SET received_at=? WHERE node_id=?',(sys.argv[2],sys.argv[3])); c.commit()",db,fixture.saved.received_at,fixture.node_id],{encoding:'utf8'});
  assert.equal(restored.status,0,restored.stderr);
  await panel.getByRole('button',{name:'重读已保存资源',exact:true}).click();
  checks.push('real SQLite receive-time read failure isolated; same-page explicit reread recovery');
 }
 await panel.getByText('中心最近收到时间：',{exact:false}).waitFor();
 async function verify() {
  const response=responses.at(-1);assert.equal(response.status(),200);const envelope=await response.json();const d=envelope.data;
  const o=d.observation;assert.ok(o);assert.equal(o.node_id,fixture.node_id);
  if(mode!=='live') {assert.deepEqual(o.system,fixture.saved.system);assert.deepEqual(o.xray,fixture.saved.xray);assert.equal(o.received_at,fixture.saved.received_at);}
  for(const summary of ['更多系统资源','更多 Xray 资源']) {const details=panel.locator('details').filter({has:page.locator('summary',{hasText:summary})});await details.evaluate(e=>{e.open=true;});}
  const text=await panel.innerText();assert.ok(text.includes(o.received_at));assert.ok(text.includes(d.read_at));assert.ok(text.includes('历史观察'));
  async function field(label,expected) {const div=panel.locator('dl > div').filter({has:page.locator('dt',{hasText:label})});const shown=await div.locator('dd').innerText();assert.equal(shown,expected,label);checks.push(label+': '+expected);}
  const s=o.system.value,x=o.xray.value;
  assert.equal(o.system.error,null);assert.equal(o.xray.error,null);
  await field('CPU busy',`${s.cpu.usage_percent} % · 采样 ${s.cpu.sample_interval_ms} ms`);
  await field('Load 1',`${s.load.load1} / ${s.load.load5} / ${s.load.load15}`);
  await field('Memory used',`${s.memory.used_bytes} / ${s.memory.available_bytes} / ${s.memory.total_bytes} B`);
  await field('根 Disk',`${s.disk.path} · ${s.disk.used_bytes} / ${s.disk.free_bytes} / ${s.disk.total_bytes} B`);
  await field('Swap total',`${s.swap.total_bytes} / ${s.swap.free_bytes} / ${s.swap.used_bytes} B`);
  await field('Uptime',`${s.uptime.seconds} s`);await field('Kernel release',s.kernel.release);
  for(const n of s.network) assert.ok(text.includes(`${n.name} · RX ${n.received_bytes} B · TX ${n.sent_bytes} B`));
  await field('Xray PID',`${x.runtime.pid} · ${x.runtime.rss_bytes} B`);await field('Xray version',x.version);
  await field('Runtime started_at',x.runtime.started_at);await field('Runtime exit_status',String(x.runtime.exit_status));
  await field('Automatic restart count',x.automatic_restart_count);
  for(const l of x.listeners) assert.ok(text.includes(`${l.protocol} / ${l.address} / ${l.port}`));
  if(x.listeners.length===0)await field('Listeners protocol','空集合（当次采集结果）');
  assert.ok(text.includes(o.system.duration_ns+' ns'));assert.ok(text.includes(o.xray.duration_ns+' ns'));
  await fs.writeFile(out+'/browser-'+mode+'-detail.json',JSON.stringify(envelope,null,2));
  return d;
 }
 const first=await verify();
 if(mode==='reopen') {
  // Observe the original real 30s timer; no synthetic dispatch or mocked clock.
  const next=page.waitForResponse(r=>new URL(r.url()).pathname===`/api/v1/nodes/${fixture.node_id}`&&r.status()===200,{timeout:40000});
  const r=await next;const d=(await r.json()).data;
  await panel.getByText(d.read_at,{exact:true}).waitFor();
  assert.notEqual(first.read_at,d.read_at);assert.equal(d.observation.received_at,first.observation.received_at);
  await verify();checks.push('original real 30-second refresh advanced read_at and kept original received_at/resources');
 }
 assert.ok(requests.length>0);assert.ok(requests.every(r=>r.method==='GET'),JSON.stringify(requests));
 await fs.writeFile(out+'/browser-'+mode+'.txt',await page.locator('main').innerText());
 await page.screenshot({path:out+'/browser-'+mode+'.png',fullPage:true});
 await fs.writeFile(out+'/browser-'+mode+'-checks.json',JSON.stringify({checks,requests},null,2));
 console.log(mode+': concrete DOM fields, times, independent uncollected card and GET-only requests verified');
} finally {await browser.close();}
