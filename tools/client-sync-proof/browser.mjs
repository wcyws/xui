import assert from 'node:assert/strict';
import {fileURLToPath, pathToFileURL} from 'node:url';
import path from 'node:path';
import fs from 'node:fs';
const repo=path.resolve(path.dirname(fileURLToPath(import.meta.url)),'../..');
if(process.argv[2]==='--tests') {
 const {createServer}=await import(pathToFileURL(path.join(repo,'web/node_modules/vite/dist/node/index.js')));
 const vite=await createServer({root:path.join(repo,'web'),server:{middlewareMode:true},optimizeDeps:{noDiscovery:true,include:[]},appType:'custom'});
 try {
  const rest=await vite.ssrLoadModule('/src/api/client-sync.test.ts');await rest.testClientSyncREST(assert);
  const component=await vite.ssrLoadModule('/src/features/traffic/ClientSyncPanel.test.tsx');await component.testClientSyncPanel(assert);
  console.log('Client sync REST and component assertions passed');
 }finally{await vite.close();}
 } else {
 const [root,base,action,modulePath,chrome]=process.argv.slice(2);
 const f=JSON.parse(fs.readFileSync(root+'/input.json','utf8'));
 const {chromium}=await import(pathToFileURL(modulePath));
 // Chromium's singleton socket has a Unix path limit. This short descriptor
 // path still writes exclusively inside the assigned run directory.
 fs.mkdirSync(root+'/browser-tmp',{recursive:true});
 const tmpFD=fs.openSync(root+'/browser-tmp','r');
 process.env.TMPDIR='/proc/'+process.pid+'/fd/'+tmpFD;
 const browser=await chromium.launch({executablePath:chrome,headless:true,args:['--no-sandbox','--disable-dev-shm-usage']});
 const label=action+'-'+Date.now();const events=[];
 try {
  const page=await browser.newPage();page.setDefaultTimeout(20000);
  page.on('response',async response=>{if(response.url().startsWith(base+'/api/'))events.push({at:Date.now(),method:response.request().method(),url:response.url(),status:response.status(),body:await response.text()});});
  await page.goto(base+'/clients');
  await page.getByLabel('Exact Client ID',{exact:true}).fill(f.client_id);
  await page.getByRole('button',{name:'Read identity',exact:true}).click();
  const panel=page.getByRole('region',{name:'Client B 最近同步尝试',exact:true});
  const editor=page.getByRole('region',{name:'Client B 策略',exact:true});
  await editor.getByLabel('B quota bytes',{exact:true}).waitFor();
  if(action==='save') {
   await editor.getByLabel('B quota bytes',{exact:true}).fill(String(f.quota_bytes));
   await editor.getByLabel('B enabled',{exact:true}).selectOption('true');
   await editor.getByLabel('B expires at',{exact:true}).fill(f.expires_at);
   const response=page.waitForResponse(r=>r.request().method()==='PATCH' && r.url().endsWith('/traffic-policy'));
   await editor.getByRole('button',{name:'保存并同步策略',exact:true}).click();
   const result=await response;assert.equal(result.status(),200);const data=(await result.json()).data;assert.equal(data.saved,true);assert.equal(data.policy.expires_at,f.expires_at);
   await editor.getByRole('region',{name:'策略同步结果',exact:true}).waitFor();
  }
  if(action==='read-fail') await panel.getByText('同步尝试读取失败',{exact:true}).waitFor();
  else await panel.getByText(/^本次读取 /).waitFor();
  // Three independent original unsaved editors must survive panel refresh.
  await page.getByLabel('Edit display name',{exact:true}).fill('unsaved '+f.label);
  await editor.getByLabel('B quota bytes',{exact:true}).fill('1234567');
  await page.getByLabel('Saved Node',{exact:true}).selectOption(f.node_id);
  await page.getByLabel('Binding enabled',{exact:true}).waitFor();
  await page.getByLabel('Binding enabled',{exact:true}).selectOption('false');
  const response=page.waitForResponse(r=>r.url().endsWith('/traffic/sync'));
  await panel.getByRole('button',{name:'刷新 B 同步尝试',exact:true}).click();const read=await response;
  assert.equal(read.status(),action==='read-fail'?500:200);
  if(action==='read-fail') await panel.getByText('同步尝试读取失败',{exact:true}).waitFor();
  else {
   await panel.getByText(/^本次读取 /).waitFor();
   const data=(await read.json()).data;
   if(action==='unknown') {assert.equal(data.last_attempt.sync,null);assert.match(await panel.innerText(),/那次结果未记录/);}
   if(action==='save') assert.ok(data.last_attempt);
  }
  assert.equal(await page.getByLabel('Edit display name',{exact:true}).inputValue(),'unsaved '+f.label);
  assert.equal(await editor.getByLabel('B quota bytes',{exact:true}).inputValue(),'1234567');
  assert.equal(await page.getByLabel('Binding enabled',{exact:true}).inputValue(),'false');
  fs.writeFileSync(root+'/browser-'+label+'.txt',await page.locator('body').innerText());
  await page.screenshot({path:root+'/browser-'+label+'.png',fullPage:true});
 }finally {
  fs.writeFileSync(root+'/browser-'+label+'.json',JSON.stringify(events,null,2));await browser.close();fs.closeSync(tmpFD);
 }
}
