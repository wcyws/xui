import {createRequire} from 'node:module';
import fs from 'node:fs';
import path from 'node:path';
import assert from 'node:assert/strict';
const [runArg,base='http://127.0.0.1:47812',mode='local']=process.argv.slice(2);
assert(['local','external','reopen','reopen-local'].includes(mode));
const run=path.resolve(runArg);
const require=createRequire(path.join(run,'browser-deps/package.json'));
const {chromium}=require('playwright');
const input=JSON.parse(fs.readFileSync(path.join(run,'input.json')));
if(mode==='external') assert.equal(input.hostname,'worker-dns-2192.frt.cc.cd','external Worker target is frozen');
const seed=JSON.parse(fs.readFileSync(path.join(run,'seed.json')));
const browser=await chromium.launch({headless:true});
const page=await browser.newPage({viewport:{width:1440,height:1100}});
const traces=[]; let posts=0;
page.on('request',r=>{if(r.method()==='POST' && r.url().includes('/dns-records')) {posts++;traces.push({method:r.method(),path:new URL(r.url()).pathname,body:r.postDataJSON()});}});
page.on('pageerror',e=>traces.push({pageerror:e.message}));
async function api(url){const r=await fetch(base+url);assert.equal(r.status,200);const e=await r.json();assert.equal(e.ok,true);return e.data;}
const dns=()=>page.getByRole('region',{name:'Cloudflare DNS records'});
async function target(providerId,hostnameId){
 await page.goto(base+'/certificates');
 await page.getByLabel('Target Node',{exact:true}).selectOption(seed.node_id);
 await page.getByLabel('DNS records provider',{exact:true}).selectOption(providerId);
 await page.getByLabel('DNS records hostname',{exact:true}).selectOption(hostnameId);
 await refresh();
}
async function refresh(){await page.getByRole('button',{name:'Read current DNS records',exact:true}).click();await page.getByLabel('DNS record target',{exact:true}).waitFor();}
async function fill(typ,content,ttl,proxied=false){
 if(await page.getByLabel('DNS record type',{exact:true}).isEnabled()) await page.getByLabel('DNS record type',{exact:true}).selectOption(typ);
 await page.getByLabel('DNS address',{exact:true}).fill(content);
 await page.getByLabel('DNS TTL seconds',{exact:true}).fill(String(ttl));
 await page.getByLabel('DNS proxied',{exact:true}).setChecked(proxied);
}
async function finish(want='success'){
 const response=page.waitForResponse(r=>r.request().method()==='POST' && r.url().includes('/dns-records'));
 await page.getByRole('button',{name:'Confirm DNS change',exact:true}).click();
 const r=await response;assert.equal(r.status(),202);const accepted=(await r.json()).data;
 assert.equal(accepted.node_id,seed.node_id);assert.equal(accepted.status,'queued');
 let task;
 for(let i=0;i<100;i++) { task=await api('/api/v1/tasks/'+encodeURIComponent(accepted.id));if(!['queued','running'].includes(task.status))break;await new Promise(resolve=>setTimeout(resolve,100)); }
 traces.push({task});fs.writeFileSync(path.join(run,'task-receipts.json'),JSON.stringify(traces,null,2));
 assert.equal(task.payload.outcome,want);assert.equal(task.progress,want==='success'?100:0);
 await page.getByRole('button',{name:'Read DNS Task',exact:true}).click();
 await page.waitForFunction(want=>document.querySelector('[aria-label="DNS Task"] pre')?.textContent.includes('"outcome": "'+want+'"'),want);
 assert((await page.getByRole('region',{name:'DNS Task'}).innerText()).includes(want));
 assert.equal(await page.getByRole('link',{name:'Open exact DNS Task'}).getAttribute('href'),'/tasks?task_id='+encodeURIComponent(task.id));
 return task;
}
try {
 if(mode==='reopen' || mode==='reopen-local') {
  const proof=JSON.parse(fs.readFileSync(path.join(run,'browser-proof.json')));
  await target(proof.provider_id,proof.hostname_id);
  const live=await api('/api/v1/hostnames/'+proof.hostname_id+'/dns-records');
  assert.deepEqual(live.records,proof.final_records);
  for(const old of proof.tasks){const t=await api('/api/v1/tasks/'+old.id);assert.deepEqual(t,old);}
  let interrupted=null;
  if(mode==='reopen-local') {
    interrupted=await api('/api/v1/tasks/dns-proof-interrupted');
    assert.equal(interrupted.payload.outcome,'unknown');assert.equal(interrupted.payload.phase,'process_interrupted');
    assert.deepEqual(interrupted.payload.mutation,proof.tasks[0].payload.mutation);
  }
  await page.goto(base+'/tasks?task_id='+proof.tasks[0].id);await page.getByText(proof.tasks[0].id,{exact:false}).first().waitFor();
  await page.screenshot({path:path.join(run,'reopen.png'),fullPage:true});
  fs.writeFileSync(path.join(run,'reopen-proof.json'),JSON.stringify({interrupted,historical_tasks:proof.tasks.length,live,posts},null,2));
  assert.equal(posts,0);
 } else {
  // Normal Certificates page saves encrypted provider/hostname; token is cleared
  // before any screenshot or report. The token file itself is never copied out.
  await page.goto(base+'/certificates');
  await page.getByLabel('Target Node',{exact:true}).selectOption(seed.node_id);
  await page.getByLabel('Provider name',{exact:true}).fill(input.provider_name);
  await page.getByLabel('Cloudflare zone ID',{exact:true}).fill(input.zone_id);
  await page.getByLabel('Cloudflare token',{exact:true}).evaluate((el,value)=>{Object.getOwnPropertyDescriptor(HTMLInputElement.prototype,'value').set.call(el,value);el.dispatchEvent(new Event('input',{bubbles:true}));},fs.readFileSync(path.join(run,'cf-token'),'utf8').trimEnd());
  await page.getByRole('button',{name:'Save provider',exact:true}).click();
  await page.getByText('Provider saved in the center.',{exact:true}).waitFor();
  const provider_id=(await api('/api/v1/cloudflare/providers')).find(p=>p.name===input.provider_name).id;
  await page.getByLabel('DNS provider',{exact:true}).selectOption(provider_id);
  await page.getByLabel('Explicit hostname',{exact:true}).fill(input.hostname);
  await page.getByRole('button',{name:'Save hostname',exact:true}).click();
  await page.getByText('Hostname saved in the center.',{exact:true}).waitFor();
  const hostname_id=(await api('/api/v1/hostnames')).find(h=>h.node_id===seed.node_id && h.fqdn===input.hostname).id;
  await target(provider_id,hostname_id);
  const before=await api('/api/v1/hostnames/'+hostname_id+'/dns-records');assert.equal(before.records.length,0,'fixed hostname occupied: stop with zero write');
  await page.getByLabel('DNS record target',{exact:true}).selectOption('new');await fill('A',input.a_initial,input.ttl_initial);
  await page.getByRole('button',{name:'Review new DNS record',exact:true}).click();
  const initialPosts=posts;
  await page.getByRole('button',{name:'Cancel DNS change',exact:true}).click();assert.equal(posts,initialPosts);assert.equal(await page.getByRole('dialog',{name:'Confirm DNS change'}).count(),0);
  // Any input edit invalidates confirmation even if subsequently restored.
  await page.getByRole('button',{name:'Review new DNS record',exact:true}).click();
  await page.getByLabel('DNS address',{exact:true}).fill(input.a_updated);assert.equal(await page.getByRole('dialog',{name:'Confirm DNS change'}).count(),0);
  await page.getByLabel('DNS address',{exact:true}).fill(input.a_initial);
  const tasks=[];
  async function create(type,ip){await page.getByLabel('DNS record target',{exact:true}).selectOption('new');await fill(type,ip,input.ttl_initial);await page.getByRole('button',{name:'Review new DNS record',exact:true}).click();const t=await finish();tasks.push(t);fs.writeFileSync(path.join(run,'own-record-ids.json'),JSON.stringify(tasks.filter(t=>t.payload.operation==='create' && t.payload.mutation).map(t=>t.payload.mutation.id)));await refresh();return t.payload.mutation.id;}
  const survivor=await create('A',input.a_survivor);
  if(mode==='external') {
   // Explicit duplicate after the first create: at most one additional record
   // could be created if the real API contradicts the expected rejection.
   await page.getByLabel('DNS record target',{exact:true}).selectOption('new');await fill('A',input.a_survivor,input.ttl_initial);await page.getByRole('button',{name:'Review new DNS record',exact:true}).click();tasks.push(await finish('failed'));await refresh();
  }
  const a=await create('A',input.a_initial),aaaa=await create('AAAA',input.aaaa_initial);
  async function update(id,type,ip){await page.getByLabel('DNS record target',{exact:true}).selectOption(id);await fill(type,ip,input.ttl_updated);await page.getByRole('button',{name:'Review DNS address/TTL update',exact:true}).click();tasks.push(await finish());await refresh();}
  await update(a,'A',input.a_updated);await update(aaaa,'AAAA',input.aaaa_updated);
  for(const proxy of [true,false]) {await page.getByLabel('DNS record target',{exact:true}).selectOption(a);await page.getByLabel('DNS proxied',{exact:true}).setChecked(proxy);await page.getByRole('button',{name:'Review proxy change only',exact:true}).click();tasks.push(await finish());await refresh();}
  // Local-only failure injection. External mode never uses the protocol peer.
  if(mode==='local') {
   fs.writeFileSync(path.join(run,'peer-control.json'),JSON.stringify({reject_next_write:true}));
   await page.getByLabel('DNS record target',{exact:true}).selectOption(a);await page.getByLabel('DNS proxied',{exact:true}).setChecked(true);await page.getByRole('button',{name:'Review proxy change only',exact:true}).click();tasks.push(await finish('failed'));
   fs.writeFileSync(path.join(run,'peer-control.json'),JSON.stringify({drop_next_write:true}));
   await page.getByRole('button',{name:'Review proxy change only',exact:true}).click();tasks.push(await finish('unknown'));await refresh();
  }
  const final=await api('/api/v1/hostnames/'+hostname_id+'/dns-records');
  assert.equal(final.records.length,3);assert.equal(final.records.find(r=>r.id===survivor).content,input.a_survivor);assert.equal(final.records.find(r=>r.id===aaaa).content,input.aaaa_updated);
  assert.equal(posts,tasks.length);
  await page.screenshot({path:path.join(run,'dns-page.png'),fullPage:true});
  await page.goto(base+'/tasks?task_id='+tasks[0].id);await page.getByText(tasks[0].id,{exact:false}).first().waitFor();
  await page.screenshot({path:path.join(run,'tasks-page.png'),fullPage:true});
  fs.writeFileSync(path.join(run,'browser-proof.json'),JSON.stringify({scope:mode==='local'?'local protocol peer only':'authorized Cloudflare API only; propagation/connectivity untested',provider_id,hostname_id,node_id:seed.node_id,own_record_ids:[a,survivor,aaaa],before,final_records:final.records,tasks,posts,cancel_posts:0},null,2));
 }
 fs.writeFileSync(path.join(run,'browser-trace.json'),JSON.stringify(traces,null,2));
 console.log(JSON.stringify({mode,posts,scope:mode==='local'?'local SDK/production SPA/SQLite only':mode}));
} finally {await browser.close();}
