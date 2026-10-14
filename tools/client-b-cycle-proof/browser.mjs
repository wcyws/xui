import assert from 'node:assert/strict';
import fs from 'node:fs/promises';
import {pathToFileURL} from 'node:url';
const [root,base,action,modulePath]=process.argv.slice(2);
const f=JSON.parse(await fs.readFile(root+'/input.json'));
const {chromium}=await import(pathToFileURL(modulePath));
const browser=await chromium.launch({executablePath:'/opt/google/chrome/chrome',headless:true,args:['--no-sandbox','--disable-dev-shm-usage']});
try {
 const page=await browser.newPage();const responses=[];
 page.on('response',async r=>{if(r.url().includes('/traffic-policy')||r.url().includes('/traffic/cycle'))responses.push({url:r.url(),status:r.status(),body:await r.text()});});
 await page.goto(base+'/clients');await page.getByLabel('Exact Client ID',{exact:true}).fill(f.client_id);await page.getByRole('button',{name:'Read identity',exact:true}).click();
 const editor=page.getByRole('region',{name:'Client B 策略',exact:true});await editor.getByLabel('B quota bytes',{exact:true}).waitFor();
 if(['save','quota','close','resume'].includes(action)) {
  if(action==='save'){assert.equal(await editor.getByLabel('启用 B 固定自动周期',{exact:true}).isChecked(),false);await editor.getByLabel('B quota bytes',{exact:true}).fill(String(f.quota_bytes));}
  if(action==='quota')await editor.getByLabel('B quota bytes',{exact:true}).fill(String(f.quota_bytes+211));
  if(action==='close')await editor.getByLabel('启用 B 固定自动周期',{exact:true}).uncheck();
  if(action==='save'||action==='resume'){await editor.getByLabel('启用 B 固定自动周期',{exact:true}).check();await editor.getByLabel('B 首次重置 UTC',{exact:true}).fill(f.first_reset_at);await editor.getByLabel('B 固定间隔秒',{exact:true}).fill(String(f.interval_seconds));}
  const response=page.waitForResponse(r=>r.request().method()==='PATCH'&&r.url().endsWith('/traffic-policy'));await editor.getByRole('button',{name:'保存并同步策略',exact:true}).click();const result=await response;assert.equal(result.status(),200);const data=(await result.json()).data;assert.equal(data.saved,true);assert.equal(data.policy.reset_policy===null,action==='close'||action==='quota');await editor.getByRole('region',{name:'策略同步结果',exact:true}).waitFor();
 }else{
  const panel=page.getByRole('region',{name:'Client B 自动周期',exact:true});if(action==='read-fail')await panel.getByText('自动周期读取失败',{exact:true}).waitFor();else await panel.getByText(/^本次读取 /).waitFor();
  await editor.getByLabel('B quota bytes',{exact:true}).fill('1234567');
  if(action==='read-fail'){
   const first=page.waitForResponse(r=>r.url().endsWith('/traffic/cycle'));await panel.getByRole('button',{name:'刷新 B 自动周期',exact:true}).click();assert.equal((await first).status(),500);await panel.getByText('自动周期读取失败',{exact:true}).waitFor();assert.equal(await editor.getByLabel('B quota bytes',{exact:true}).inputValue(),'1234567');
  }else{
   const response=page.waitForResponse(r=>r.url().endsWith('/traffic/cycle'));await panel.getByRole('button',{name:'刷新 B 自动周期',exact:true}).click();assert.equal((await response).status(),200);await panel.getByText(/^本次读取 /).waitFor();assert.equal(await editor.getByLabel('B quota bytes',{exact:true}).inputValue(),'1234567');assert.match(await panel.innerText(),/中心已提交|尚无成功自动周期/);
  }
 }
 await fs.writeFile(root+'/browser-'+action+'.txt',await page.locator('body').innerText());await page.screenshot({path:root+'/browser-'+action+'.png',fullPage:true});await fs.writeFile(root+'/browser-'+action+'.json',JSON.stringify(responses,null,2));
}finally{await browser.close();}
