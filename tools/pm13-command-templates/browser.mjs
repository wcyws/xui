import assert from 'node:assert/strict';
import { isDeepStrictEqual } from 'node:util';
import fs from 'node:fs/promises';
import path from 'node:path';
import { pathToFileURL } from 'node:url';
const [root, base, action, caseId, suffix = ''] = process.argv.slice(2);
const { chromium } = await import(pathToFileURL(process.env.COMMAND_TEMPLATES_PLAYWRIGHT).href);
const bundle=JSON.parse(await fs.readFile(path.join(root,'sealed.json'),'utf8'));
const input=bundle.input.cases.find(c=>c.id===caseId), expected=bundle.expected.cases[caseId];
const browser=await chromium.launch({executablePath:process.env.COMMAND_TEMPLATES_CHROMIUM,headless:true,args:['--no-sandbox']});
const page=await browser.newPage(), requests=[];
const save=async(name,value)=>fs.writeFile(path.join(root,name),JSON.stringify(value,null,2)+'\n');
// Project the exact request schema before adding it to any retained collection.
// Private parameters never enter the capture, including malformed diagnostics.
page.on('request',r=>{
 if(r.method()!=='POST'||!r.url().includes('/command-templates/'))return;
 let body;try{body=JSON.parse(r.postData());}catch{throw new Error('template request capture schema invalid');}
 assert.deepEqual(Object.keys(body).sort(),['params','template_version']);
 const names=input.template_id==='journal-unit'?['lines','unit']:['password','url','username'];
 assert.deepEqual(Object.keys(body.params).sort(),names);
 const params={};for(const name of names)if(name!=='password')params[name]=body.params[name];
 requests.push({url:r.url(),body:{template_version:body.template_version,params}});
});
try {
 if(action==='submit'||action==='cancel'){
  await page.goto(base+'/system');
  assert.equal(await page.locator('#system-node').inputValue(),'');
  assert.equal(await page.locator('#command-template').inputValue(),'');
  await page.locator('#system-node').selectOption(bundle.input.node_id);
  await page.locator('#command-template').selectOption(input.template_id);
  for(const[name,value]of Object.entries(input.params))await page.locator('#template-'+name).fill(value);
  const previewResponse=page.waitForResponse(r=>r.request().method()==='POST'&&r.url().endsWith('/preview'));
  await page.getByRole('button',{name:'核对模板命令',exact:true}).click();
  const response=await previewResponse, envelope=await response.json();
  assert.equal(response.status(),200);assert.equal(response.headers()['cache-control'],'no-store');assert.ok(envelope.request_id);
  assert.equal(Object.keys(envelope.data).length,9);assert.ok(isDeepStrictEqual(envelope.data,expected.preview),'public preview differs from independent expected');
  const dialog=page.getByRole('dialog',{name:'确认模板命令'});await dialog.waitFor();
  assert.deepEqual(await dialog.locator('pre').allTextContents(),[expected.preview.display_command,expected.preview.display_stdin]);
  const text=await dialog.textContent();for(const value of [bundle.input.node_id,bundle.input.node_alias,'10.1.2.23',expected.preview.ssh_username,expected.preview.effect,expected.preview.output_policy])assert.ok(text.includes(value));
  if(input.params.password)assert.ok(!text.includes(input.params.password));
  await fs.writeFile(path.join(root,caseId+'-'+action+'-review.html'),await dialog.evaluate(e=>e.outerHTML));
  if(action==='cancel'){
   await dialog.getByRole('button',{name:'取消模板执行',exact:true}).click();
   assert.equal(requests.filter(r=>r.url.endsWith('/run')).length,0);
  }else{
   const accepted=page.waitForResponse(r=>r.request().method()==='POST'&&r.url().endsWith('/run'));
   // One actual browser click; the focused test covers same-tick contenders.
   await dialog.getByRole('button',{name:'确认执行模板',exact:true}).click();
   const runResponse=await accepted, task=await runResponse.json();
   assert.equal(runResponse.status(),202);assert.equal(runResponse.headers()['cache-control'],'no-store');assert.ok(task.request_id);
   assert.equal(Object.keys(task.data).length,9);assert.equal(Object.keys(task.data.payload).length,12);
   assert.deepEqual(Object.keys(task.data.payload.params).sort(),input.template_id==='journal-unit'?['lines','unit']:['url','username']);
   if(input.params.password)assert.ok(!JSON.stringify(task).includes(input.params.password),'private response rejected before capture');
   assert.equal(task.data.node_id,bundle.input.node_id);assert.equal(task.data.kind,'node.command.template');assert.equal(task.data.status,'queued');
   assert.equal(requests.filter(r=>r.url.endsWith('/run')).length,1);
   await page.getByRole('link',{name:'查看原模板任务 '+task.data.id,exact:true}).waitFor();
   await save(caseId+'-accepted.json',task);
  }
  if(input.params.password)assert.equal(await page.locator('#template-password').inputValue(),'');
  // Full-page capture is only taken after the private input has cleared.
  await fs.writeFile(path.join(root,caseId+'-'+action+'-dom.html'),await page.content());
 }else if(action==='read'){
  const accepted=JSON.parse(await fs.readFile(path.join(root,caseId+'-accepted.json'),'utf8')),id=accepted.data.id;
  await page.goto(base+'/tasks?task_id='+encodeURIComponent(id));
  await page.locator('.task-payload').waitFor();
  await page.waitForFunction(()=>document.querySelector('.task-log-panel')?.textContent.includes('Subscription closed.'));
  const payload=JSON.parse(await page.locator('.task-payload').textContent());
  const logs=await page.locator('.task-logs li').evaluateAll(items=>items.map(item=>({sequence:item.dataset.sequence,stream:item.querySelector('.task-log-meta span:nth-of-type(2)').textContent,source:item.querySelector('.task-log-meta span:nth-of-type(3)').textContent,message:item.querySelector('pre').textContent})));
  await save(caseId+suffix+'-tasks-dom.json',{id,payload,logs});
  await fs.writeFile(path.join(root,caseId+suffix+'-tasks-dom.html'),await page.content());
  assert.equal(requests.length,0);
 }else throw new Error('unknown browser action');
 await save(caseId+suffix+'-'+action+'-http.json',{requests});
} finally {await browser.close();}
