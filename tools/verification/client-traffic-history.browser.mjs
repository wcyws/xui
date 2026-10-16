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
 page.on('response',r=>{if(r.url().includes('/traffic/client-history'))responses.push(r);});
 page.on('pageerror',e=>checks.push({pageerror:String(e)}));
 await page.goto(base+'/statistics');
 const region=page.getByRole('region',{name:'全局用户 B 中央入账历史',exact:true});
 const select=region.getByLabel('已加载页发现的 Client',{exact:true});
 const click=async name=>region.getByRole('button',{name,exact:true}).click();
 const query=async()=>click('查询 B 入账历史');
 const ready=async()=>region.getByText('本库 history_migration_at：',{exact:false}).waitFor();
 const candidates=async()=>select.locator('option').evaluateAll(ns=>ns.map(n=>n.value).filter(Boolean));
 const capture=async label=>{await fs.writeFile(out+'/browser-'+mode+'-'+label+'.txt',await page.locator('main').innerText());await page.screenshot({path:out+'/browser-'+mode+'-'+label+'.png',fullPage:true});};
 // The normal Node selector remains empty: B has no dependency on it.
 assert.equal(await page.getByLabel('Node',{exact:true}).inputValue(),'');
 assert.equal(requests.filter(r=>r.url.includes('/traffic/client-history')).length,0);
 await region.getByLabel('B from',{exact:true}).fill(f.from);await region.getByLabel('B to',{exact:true}).fill(f.to);await region.getByLabel('B 每批记录数',{exact:true}).fill(String(f.limit));
 await query();await ready();
 assert.deepEqual(await candidates(),[f.expected.items[0].client_id]);
 await select.selectOption(f.client_id);
 assert.ok((await region.innerText()).includes('已加载入账增量小计'));
 assert.ok(!(await region.innerText()).includes('增量合计：'));
 const firstBody=await region.locator('tbody').innerText();
 if(mode==='failure'){
  sql('ALTER TABLE client_contribution_history RENAME TO client_history_read_fault');renamed=true;
  await click('继续加载 B');await region.getByText('B 续读失败；保留已加载事实及 cursor，本次记录上界尚未读完。',{exact:true}).waitFor();
  assert.equal(await region.locator('tbody').innerText(),firstBody);
  await region.getByRole('alert').filter({hasText:'INTERNAL_ERROR'}).waitFor();
  const failed=responses.at(-1);assert.equal(failed.status(),500);const body=await failed.json();assert.equal(body.ok,false);assert.equal(body.data,undefined);assert.equal(body.error.code,'INTERNAL_ERROR');assert.ok(body.request_id);assert.ok(!JSON.stringify(body).includes('client_history_read_fault'));
  await fs.writeFile(out+'/browser-failure-http.json',JSON.stringify(body,null,2));await capture('SQL-failure');
  sql('ALTER TABLE client_history_read_fault RENAME TO client_contribution_history');renamed=false;await click('重试 B 继续加载');
 }else await click('继续加载 B');
 // Each actual response supplies the next cursor. Keep the historical Client
 // selected while a later page discovers the other Client.
 for(let loaded=2;loaded<=f.expected.items.length;loaded++){
  await region.getByText(`已加载全体事件 ${loaded} 条；`,{exact:false}).waitFor();
  assert.equal(await select.inputValue(),f.client_id);
  const ids=[...new Set(f.expected.items.slice(0,loaded).map(i=>i.client_id))];assert.deepEqual(await candidates(),ids);
  if(loaded<f.expected.items.length){assert.ok((await region.innerText()).includes('已加载入账增量小计'));await click('继续加载 B');}
 }
 assert.ok((await candidates()).includes(f.later_client_id));
 assert.ok((await region.innerText()).includes('本范围、本次记录上界内的已记录入账增量合计'));
 for(const id of [f.client_id,f.later_client_id]){
  const n=requests.length;await select.selectOption(id);assert.equal(requests.length,n);
  const expected=f.expected.items.filter(i=>i.client_id===id);
  const actual=await region.locator('tbody tr').all();assert.equal(actual.length,expected.length);
  for(let i=0;i<expected.length;i++){
   const item=expected[i],cells=await actual[i].locator('td').allTextContents();
   assert.deepEqual(cells,[item.event_id,item.client_id,item.node_id,item.uplink_delta,item.downlink_delta,item.source,item.source_updated_at,item.received_at]);checks.push({client_id:id,event_id:item.event_id,DOM:cells});
  }
  const up=expected.reduce((s,e)=>s+BigInt(e.uplink_delta),0n),down=expected.reduce((s,e)=>s+BigInt(e.downlink_delta),0n);
  assert.ok((await region.innerText()).includes(`上传 ${up} B，下载 ${down} B`));
  checks.push({client_id:id,uplink_total:up.toString(),downlink_total:down.toString(),nodes:[...new Set(expected.map(i=>i.node_id))]});await capture(id===f.client_id?'cross-node-exact-history':'later-client-zero-direction');
 }
 // Verify every continuation used the actual preceding wire cursor, including
 // the failed continuation and explicit recovery using that same cursor.
 const wire=[];for(const r of responses)wire.push({url:r.url(),status:r.status(),body:await r.json()});
 let cursor=null;
 for(const r of wire){const params=new URL(r.url).searchParams;assert.equal(params.get('cursor'),cursor);if(r.status===200)cursor=r.body.data.next_cursor;}
 assert.equal(cursor,null);
 await click('重读 B 当前范围');await region.getByText('已加载全体事件 1 条；',{exact:false}).waitFor();assert.equal(await select.inputValue(),'');
 assert.equal(new URL(responses.at(-1).url()).searchParams.has('cursor'),false);assert.equal(await select.locator('option').count(),2);
 await capture('reread-fresh-upper');
 await region.getByLabel('B from',{exact:true}).fill(f.empty_range.from);await region.getByLabel('B to',{exact:true}).fill(f.empty_range.to);await query();
 await region.getByText('此范围没有已记录的正新增；不表示实际没有流量，也不判断当前 Client 是否存在。',{exact:true}).waitFor();assert.equal(await region.locator('table').count(),0);await capture('empty-pre-history');
 assert.ok(requests.every(r=>r.method==='GET'));assert.ok(!checks.some(c=>c.pageerror));
 console.log(mode+': normal embedded Statistics independent of Node; exact cross-Node bytes/original IDs/time, true cursor/Client discovery/loaded subtotal/completeness, explicit retry/reread/empty and fresh browser verified');
}finally{
 if(renamed)sql('ALTER TABLE client_history_read_fault RENAME TO client_contribution_history');
 const wire=[];for(const r of responses){try{wire.push({url:r.url(),status:r.status(),body:await r.json()});}catch(e){wire.push({error:String(e)});}}
 await fs.writeFile(out+'/browser-'+mode+'-requests.json',JSON.stringify(requests,null,2));await fs.writeFile(out+'/browser-'+mode+'-http.json',JSON.stringify(wire,null,2));await fs.writeFile(out+'/browser-'+mode+'-checks.json',JSON.stringify(checks,null,2));await browser.close();
}
