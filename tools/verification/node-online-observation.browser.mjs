import assert from 'node:assert/strict';
import fs from 'node:fs/promises';
import {spawnSync} from 'node:child_process';
import {pathToFileURL} from 'node:url';
const [out,base,label,modulePath,chrome,db]=process.argv.slice(2);
const f=JSON.parse(await fs.readFile(out+'/browser-input.json'));
const {chromium}=await import(pathToFileURL(modulePath));
const browser=await chromium.launch({executablePath:chrome,headless:true,args:['--no-sandbox','--disable-dev-shm-usage']});
const requests=[],responses=[];
try {
 const page=await browser.newPage({viewport:{width:1440,height:1200}});
 page.on('request',r=>{if(r.url().includes('/api/v1/'))requests.push({method:r.method(),path:new URL(r.url()).pathname});});
 page.on('response',r=>{if(new URL(r.url()).pathname===`/api/v1/nodes/${f.node_id}`)responses.push(r);});
 await page.goto(base+'/');
 const card=page.getByRole('article',{name:'Node '+f.alias,exact:true});
 const resources=card.getByRole('region',{name:'最近已保存资源',exact:true});
 const online=card.getByRole('region',{name:'最近采集在线 Client 身份',exact:true});
 if(f.mode==='failure') {
  await resources.getByText('资源读取失败',{exact:true}).waitFor();
  const failed=responses.at(-1);assert.equal(failed.status(),500);
  await fs.writeFile(out+'/'+label+'-failure-http.json',JSON.stringify(await failed.json(),null,2));
  await fs.writeFile(out+'/'+label+'-failure.txt',await card.innerText());
  await page.screenshot({path:out+'/'+label+'-failure.png',fullPage:true});
  const oracle=JSON.parse(await fs.readFile(out+'/reopen-oracle.json'));
  const restored=spawnSync('python3',['-c',"import sqlite3,sys; c=sqlite3.connect(sys.argv[1]); c.execute('UPDATE node_observations SET received_at=? WHERE node_id=?',(sys.argv[2],sys.argv[3])); c.commit()",db,oracle.received_at,f.node_id],{encoding:'utf8'});
  assert.equal(restored.status,0,restored.stderr);
  await resources.getByRole('button',{name:'重读已保存资源',exact:true}).click();
 }
 if(f.mode==='unavailable') await online.getByText(`未取得（${f.reason}）`,{exact:true}).waitFor();
 else await online.getByText('身份数：'+f.expected.length,{exact:true}).waitFor();
 async function verify() {
  const response=responses.at(-1);assert.equal(response.status(),200);
  const envelope=await response.json(),d=envelope.data,o=d.observation;
  assert.equal(o.node_id,f.node_id);
  if(f.mode==='unavailable') {
   assert.equal(o.xray_online.error,f.reason);assert.equal(o.xray_online.value,null);
   assert.equal(o.system.error,null);assert.equal(o.traffic.error,null);
   const text=await online.innerText();assert.ok(!text.includes('身份数：'));
   for(const at of [o.received_at,d.read_at])assert.ok(text.includes(at));
   await fs.writeFile(out+'/'+label+'-browser-detail.json',JSON.stringify(envelope,null,2));return d;
  }
  assert.equal(o.xray_online.error,null);
  assert.deepEqual(o.xray_online.value.client_ids,f.expected);
  const text=await online.innerText();
  for(const at of [o.xray_online.value.observed_at,o.received_at,d.read_at])assert.ok(text.includes(at),at);
  assert.ok(text.includes('xray.stats.GetAllOnlineUsers'));assert.ok(text.includes('非自然人数'));
  const ids=await online.getByRole('listitem').allTextContents();assert.deepEqual(ids,f.expected);
  if(f.mode==='reopen') {
   const oracle=JSON.parse(await fs.readFile(out+'/reopen-oracle.json'));
   assert.equal(o.received_at,oracle.received_at);assert.deepEqual(o.xray_online.value,oracle.online.value);
  }
  await fs.writeFile(out+'/'+label+'-browser-detail.json',JSON.stringify(envelope,null,2));return d;
 }
 const first=await verify();
 if(f.mode==='reopen') {
  const r=await page.waitForResponse(r=>new URL(r.url()).pathname===`/api/v1/nodes/${f.node_id}`&&r.status()===200,{timeout:40000});
  const d=(await r.json()).data;await online.getByText(d.read_at,{exact:true}).waitFor();
  assert.notEqual(first.read_at,d.read_at);assert.equal(first.observation.received_at,d.observation.received_at);await verify();
 }
 assert.ok(requests.length>0&&requests.every(r=>r.method==='GET'),JSON.stringify(requests));
 await fs.writeFile(out+'/'+label+'-browser.txt',await page.locator('main').innerText());
 await page.screenshot({path:out+'/'+label+'-browser.png',fullPage:true});
 await fs.writeFile(out+'/'+label+'-browser-requests.json',JSON.stringify(requests,null,2));
 console.log('Exact IDs, original observed/received/read times and GET-only DOM verified:',label);
}finally{await browser.close();}
