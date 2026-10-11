import assert from 'node:assert/strict';
import fs from 'node:fs/promises';
import {spawnSync} from 'node:child_process';
import {pathToFileURL} from 'node:url';
const [root,base,mode,modulePath]=process.argv.slice(2);
const f=JSON.parse(await fs.readFile(root+'/input.json'));
const {chromium}=await import(pathToFileURL(modulePath));
const browser=await chromium.launch({executablePath:'/opt/google/chrome/chrome',headless:true,args:['--no-sandbox','--disable-dev-shm-usage']});
try{
 const page=await browser.newPage();const responses=[];page.on('response',async r=>{if(r.url().endsWith('/observation'))responses.push({url:r.url(),status:r.status(),body:await r.json()});});
 await page.goto(base+'/clients');await page.getByLabel('Exact Client ID',{exact:true}).fill(f.client_id);await page.getByRole('button',{name:'Read identity',exact:true}).click();
 const panel=page.getByRole('region',{name:'Client B observation',exact:true});await panel.getByText('Center current B',{exact:true}).waitFor();let text=await panel.innerText();
 assert.ok(text.includes(f.expires_at));assert.ok(text.includes(f.node_id));assert.ok(text.includes('same'));assert.ok(text.includes('observation_missing'));assert.ok(text.includes('不能确认当前在线'));
 const input=page.getByLabel('Edit display name',{exact:true});await input.fill('preserved-'+mode);
 await panel.getByRole('button',{name:'Refresh B observation',exact:true}).click();await panel.getByText('Center current B',{exact:true}).waitFor();assert.equal(await input.inputValue(),'preserved-'+mode);
 if(mode==='failure'){
  const db=(mode,output)=>{const r=spawnSync('python3',[new URL('./db.py',import.meta.url).pathname,root,mode,...(output?[root+'/'+output]:[])],{encoding:'utf8'});assert.equal(r.status,0,r.stderr);};
  db('fail');db('snapshot','browser-failure-before.json');
  await panel.getByRole('button',{name:'Refresh B observation',exact:true}).click();await panel.getByText('B observation read failed',{exact:true}).waitFor();
  assert.ok((await panel.innerText()).includes('INTERNAL_ERROR'));assert.ok(!(await panel.innerText()).includes('Center current B'));
  assert.equal(await input.inputValue(),'preserved-'+mode);db('snapshot','browser-failure-after.json');
  assert.deepEqual(JSON.parse(await fs.readFile(root+'/browser-failure-before.json')),JSON.parse(await fs.readFile(root+'/browser-failure-after.json')));
  db('recover');await panel.getByRole('button',{name:'Refresh B observation',exact:true}).click();await panel.getByText('Center current B',{exact:true}).waitFor();assert.equal(await input.inputValue(),'preserved-'+mode);
 }
 await fs.writeFile(root+'/browser-'+mode+'.txt',await panel.innerText());await page.screenshot({path:root+'/browser-'+mode+'.png',fullPage:true});await fs.writeFile(root+'/browser-'+mode+'.json',JSON.stringify(responses,null,2));
}finally{await browser.close();}
