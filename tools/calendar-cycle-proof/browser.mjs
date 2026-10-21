import assert from 'node:assert/strict';
import fs from 'node:fs/promises';
import {pathToFileURL} from 'node:url';
const [root,base,action,modulePath,inputPath]=process.argv.slice(2);
const f=JSON.parse(await fs.readFile(inputPath));
const {chromium}=await import(pathToFileURL(modulePath));
const browser=await chromium.launch({executablePath:'/opt/google/chrome/chrome',headless:true,args:['--no-sandbox','--disable-dev-shm-usage']});
const responses=[];const pending=[];
try {
 const page=await browser.newPage();
 page.on('response',r=>{if(r.url().includes('/api/v1/'))pending.push(r.text().then(body=>responses.push({method:r.request().method(),url:r.url(),status:r.status(),body})));});
 const side=action.startsWith('a')?'a':'b';
 if(side==='a'){
  await page.goto(base+'/nodes');await page.getByRole('button',{name:'编辑 A · '+f.node_id,exact:true}).click();
 }else{
  await page.goto(base+'/clients');await page.getByLabel('Exact Client ID',{exact:true}).fill(f.clients[0].id);await page.getByRole('button',{name:'Read identity',exact:true}).click();
 }
 const panel=page.getByRole('region',{name:side==='a'?'Node A 策略':'Client B 策略',exact:true});
 const quota=panel.getByLabel(side==='a'?'A quota bytes':'B quota bytes',{exact:true});await quota.waitFor();
 const enabled=panel.getByLabel(side==='a'?'启用自动周期':'启用 B 自动周期',{exact:true});
 const kind=panel.getByLabel(side==='a'?'自动周期类型':'B 自动周期类型',{exact:true});
 const first=panel.getByLabel(side==='a'?'首次重置 UTC':'B 首次重置 UTC',{exact:true});
 const expected=f[side+'_plan'];
 if(action.endsWith('save')) {
  await quota.fill(String(side==='a'?f.quota_bytes:f.b_quota_bytes));
  if(side==='a')await panel.getByLabel('Node usage mode',{exact:true}).selectOption('outbound_only');
  else {await panel.getByLabel('B enabled',{exact:true}).selectOption('true');await panel.getByLabel('B expires at',{exact:true}).fill('');}
  await enabled.check();await kind.selectOption(expected.kind);await first.fill(expected.first_reset_at);
  assert.equal(await panel.getByLabel(side==='a'?'固定间隔秒':'B 固定间隔秒',{exact:true}).count(),0);
  const response=page.waitForResponse(r=>r.request().method()==='PATCH'&&r.url().endsWith('/traffic-policy'));
  await panel.getByRole('button',{name:'保存并同步策略',exact:true}).click();const result=await response;
  assert.equal(result.status(),200);const data=(await result.json()).data;assert.equal(data.saved,true);assert.deepEqual(data.policy.reset_policy,expected);
  await panel.getByRole('region',{name:'策略同步结果',exact:true}).waitFor();
  assert.match(await panel.innerText(),new RegExp(expected.kind));assert.doesNotMatch(await panel.innerText(),/undefined/);
 }
 if(action.includes('details')||action==='a-read-fail') {
  await quota.fill('1234567');await page.getByRole('button',{name:'详情 · '+f.node_id,exact:true}).click();
  const details=page.getByRole('region',{name:'Node 已保存详情',exact:true});
  if(action==='a-read-fail')await details.getByText('详情读取失败',{exact:true}).waitFor();
  else {await details.getByText('中心最近收到时间：',{exact:false}).waitFor();await details.getByRole('region',{name:'Node A 自动周期（历史观察）',exact:true}).waitFor();assert.doesNotMatch(await details.innerText(),/undefined/);}
  assert.equal(await quota.inputValue(),'1234567');
  await fs.writeFile(root+'/browser-'+action+'.txt',await page.locator('body').innerText());await page.screenshot({path:root+'/browser-'+action+'.png',fullPage:true});await Promise.all(pending);await fs.writeFile(root+'/browser-'+action+'.json',JSON.stringify(responses,null,2));console.log(action,'independent detail retained editing PASS');
 } else {
 const read=page.waitForResponse(r=>r.request().method()==='GET'&&r.url().endsWith('/traffic-policy'));
 await panel.getByRole('button',{name:side==='a'?'重新读取中心 A':'重新读取中心 B',exact:true}).click();await read;
 await kind.waitFor();assert.equal(await enabled.isChecked(),true);assert.equal(await kind.inputValue(),expected.kind);assert.equal(await first.inputValue(),expected.first_reset_at);
 if(side==='b') {
  const cycle=page.getByRole('region',{name:'Client B 自动周期',exact:true});
  const refresh=page.waitForResponse(r=>r.url().endsWith('/traffic/cycle')&&r.request().method()==='GET');await cycle.getByRole('button',{name:'刷新 B 自动周期',exact:true}).click();assert.equal((await refresh).status(),200);
 }
 await fs.writeFile(root+'/browser-'+action+'.txt',await page.locator('body').innerText());
 await page.screenshot({path:root+'/browser-'+action+'.png',fullPage:true});
 await Promise.all(pending);await fs.writeFile(root+'/browser-'+action+'.json',JSON.stringify(responses,null,2));
 console.log(action,expected,'normal controls save/read PASS');
 }
}finally{await browser.close();}
