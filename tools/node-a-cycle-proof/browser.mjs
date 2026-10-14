import assert from 'node:assert/strict';
import fs from 'node:fs/promises';
import {pathToFileURL} from 'node:url';
const [root,base,action,modulePath]=process.argv.slice(2);
const f=JSON.parse(await fs.readFile(root+'/input.json'));
const {chromium}=await import(pathToFileURL(modulePath));
const browser=await chromium.launch({executablePath:'/opt/google/chrome/chrome',headless:true,args:['--no-sandbox','--disable-dev-shm-usage']});
try {
 const page=await browser.newPage();const responses=[];
 page.on('response',async r=>{if(r.url().includes('/traffic-policy') || r.url().endsWith('/nodes/'+f.node_id)){responses.push({url:r.url(),status:r.status(),body:await r.json()});}});
 await page.goto(base+'/nodes');
 if(action==='details'||action==='reopen') {
  await page.getByRole('button',{name:'详情 · '+f.node_id,exact:true}).click();
  const panel=page.getByRole('region',{name:'Node 已保存详情',exact:true});
  await panel.getByText('中心最近收到时间：',{exact:false}).waitFor();
  const reread=page.waitForResponse(r=>r.request().method()==='GET'&&r.url().endsWith('/api/v1/nodes/'+f.node_id));
  await panel.getByRole('button',{name:'重读已保存观察',exact:true}).click();
  await reread;
  await panel.getByRole('region',{name:'Node A 自动周期（历史观察）',exact:true}).waitFor();
  assert.match(await panel.innerText(),/Node A 自动周期/);
 } else {
  await page.getByRole('button',{name:'编辑 A · '+f.node_id,exact:true}).click();
  const panel=page.getByRole('region',{name:'Node A 策略',exact:true});
  await panel.getByLabel('A quota bytes',{exact:true}).waitFor();
  if(action==='save') {assert.equal(await panel.getByLabel('启用固定自动周期',{exact:true}).isChecked(),false);await panel.getByLabel('A quota bytes',{exact:true}).fill(String(f.quota_bytes));await panel.getByLabel('Node usage mode',{exact:true}).selectOption('outbound_only');}
  if(action==='disable') await panel.getByLabel('启用固定自动周期',{exact:true}).uncheck();
  if(action==='save'||action==='resume') {await panel.getByLabel('启用固定自动周期',{exact:true}).check();await panel.getByLabel('首次重置 UTC',{exact:true}).fill(f.first_reset_at);await panel.getByLabel('固定间隔秒',{exact:true}).fill(String(f.interval_seconds));}
  if(action==='quota') await panel.getByLabel('A quota bytes',{exact:true}).fill(String(f.quota_bytes+199));
  const response=page.waitForResponse(r=>r.request().method()==='PATCH'&&r.url().endsWith('/traffic-policy'));
  await panel.getByRole('button',{name:'保存并同步策略',exact:true}).click();
  const result=await response;assert.equal(result.status(),200);const data=(await result.json()).data;assert.equal(data.saved,true);
  assert.equal(data.policy.reset_policy===null,action==='disable');
  if(action!=='disable'){assert.equal(data.policy.reset_policy.first_reset_at,f.first_reset_at);assert.equal(String(data.policy.reset_policy.interval_seconds),String(f.interval_seconds));}
  await panel.getByRole('region',{name:'策略同步结果',exact:true}).waitFor();
 }
 await fs.writeFile(root+'/browser-'+action+'.txt',await page.locator('body').innerText());
 await page.screenshot({path:root+'/browser-'+action+'.png',fullPage:true});
 await fs.writeFile(root+'/browser-'+action+'.json',JSON.stringify(responses,null,2));
} finally {await browser.close();}
