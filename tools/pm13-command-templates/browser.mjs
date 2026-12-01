import assert from 'node:assert/strict';
import { isDeepStrictEqual } from 'node:util';
import fs from 'node:fs/promises';
import path from 'node:path';
import { pathToFileURL } from 'node:url';
const [root, base, action, caseId, suffix = ''] = process.argv.slice(2);
const { chromium } = await import(pathToFileURL(process.env.COMMAND_TEMPLATES_PLAYWRIGHT).href);
const bundle=JSON.parse(await fs.readFile(path.join(root,'sealed.json'),'utf8'));
const input=bundle.input.cases.find(c=>c.id===caseId), expected=bundle.expected.cases[caseId];
const invalidatesReview = action === 'edit-parameter' || action === 'switch-node';
const taskFieldLabels = process.env.COMMAND_TEMPLATES_TASK_LANGUAGE === 'zh-CN'
 ? { id: '任务 ID', end: '任务已结束，订阅已关闭。' }
 : { id: 'id', end: 'Subscription closed.' };
const nodeHost = process.env.COMMAND_TEMPLATES_NODE_HOST ?? bundle.input.node_host;
const nodePort = Number(process.env.COMMAND_TEMPLATES_NODE_PORT);
if (action !== 'read') {
 assert.ok(nodeHost, 'expected node host is required for preview');
 assert.ok(Number.isInteger(nodePort) && nodePort > 0 && nodePort <= 65535, 'expected node SSH port is missing or invalid');
}
const browser=await chromium.launch({executablePath:process.env.COMMAND_TEMPLATES_CHROMIUM,headless:true,args:['--no-sandbox']});
const page=await browser.newPage(), requests=[];
const save=async(name,value)=>fs.writeFile(path.join(root,name),JSON.stringify(value,null,2)+'\n');
const taskListLimit = 20;
async function taskIDs() {
 const response = await page.request.get(base + '/api/v1/tasks?limit=' + taskListLimit);
 const tasks = (await response.json()).data;
 assert.ok(response.ok() && Array.isArray(tasks), 'could not read task list');
 return tasks.map(task => task.id);
}

async function followJournalTask({ id, status, link }) {
 const timeout = 10_000;
 const runCount = () => requests.filter(request => new URL(request.url).pathname.endsWith('/run')).length;
 const observed = { accepted_id: id, accepted_http_status: status, system_url: page.url() };
 try {
  try {
   assert.ok(typeof id === 'string' && id, 'journal accepted response lacks a Task ID');
   await link.waitFor({ timeout });
   observed.href = await link.getAttribute('href', { timeout });
  } finally {
   await fs.writeFile(path.join(root, 'journal-submit-dom.html'), await page.content());
  }
  const href = '/tasks?task_id=' + encodeURIComponent(id);
  const taskURL = new URL(href, base).href;
  assert.equal(observed.href, href, 'journal Task link differs from the accepted ID');
  observed.task_ids_before = await taskIDs();
  observed.run_requests_before = runCount();
  assert.ok(observed.task_ids_before.length < taskListLimit && observed.task_ids_before.includes(id),
    'journal Task must be present in the complete pre-navigation list');
  assert.equal(observed.run_requests_before, 1, 'journal must have exactly its original run before navigation');
  await Promise.all([
   page.waitForURL(url => url.href !== observed.system_url, { timeout, waitUntil: 'commit' }),
   link.click({ timeout }),
  ]);
  observed.landed_url = page.url();
  assert.equal(observed.landed_url, taskURL, 'journal Task link landed outside the expected URL');
  const detailID = page.locator(
   `aside.task-drawer dl.task-details > dt:text-is(${JSON.stringify(taskFieldLabels.id)}) + dd:visible`,
  );
  await detailID.first().waitFor({ timeout });
  observed.detail_ids = await detailID.allTextContents();
  observed.task_ids_after = await taskIDs();
  assert.equal(page.url(), taskURL, 'journal Task page left the expected URL during readback');
  assert.deepEqual(observed.detail_ids, [id], 'journal Task details differ from the accepted ID');
  assert.deepEqual([...observed.task_ids_after].sort(), [...observed.task_ids_before].sort(), 'journal navigation changed the Task list');
  assert.equal(runCount(), observed.run_requests_before, 'journal navigation sent another run');
 } finally {
  observed.final_url = page.url();
  observed.run_requests_after = runCount();
  await save('journal-submit-link-http.json', observed);
 }
}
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
 if(action==='submit'||action==='cancel'||invalidatesReview){
  let journalTask;
  await page.goto(base+'/system');
  const nodeSelect = page.locator('#system-node');
  assert.equal(await nodeSelect.inputValue(),'');
  assert.equal(await page.locator('#command-template').inputValue(),'');
  await nodeSelect.selectOption(bundle.input.node_id);
  const before = invalidatesReview ? await taskIDs() : null;
  await page.locator('#command-template').selectOption(input.template_id);
  for(const[name,value]of Object.entries(input.params))await page.locator('#template-'+name).fill(value);
  const previewResponse=page.waitForResponse(r=>r.request().method()==='POST'&&r.url().endsWith('/preview'));
  await page.getByRole('button',{name:'核对模板命令',exact:true}).click();
  const response=await previewResponse, envelope=await response.json();
  assert.equal(response.status(),200);assert.equal(response.headers()['cache-control'],'no-store');assert.ok(envelope.request_id);
  assert.equal(Object.keys(envelope.data).length,9);assert.ok(isDeepStrictEqual(envelope.data,expected.preview),'public preview differs from independent expected');
  assert.equal(requests.find(r=>r.url.endsWith('/preview'))?.body.template_version, expected.preview.template_version);
  const dialog=page.getByRole('dialog',{name:'确认模板命令'});await dialog.waitFor();
  assert.deepEqual(await dialog.locator('pre').allTextContents(),[expected.preview.display_command,expected.preview.display_stdin]);
  const text=await dialog.textContent();for(const value of [bundle.input.node_id,bundle.input.node_alias,expected.preview.ssh_username,expected.preview.effect,expected.preview.output_policy])assert.ok(text.includes(value));
  const target = dialog.locator('p').first();
  const expectedTarget = `目标：${bundle.input.node_alias} · ${bundle.input.node_id} · ${nodeHost}:${nodePort} `;
  assert.ok(await target.isVisible() && (await target.textContent()) === expectedTarget, 'preview target row differs from expected Node endpoint');
  const reviewHTML = await dialog.evaluate(element => element.outerHTML);
  if (input.params.password) assert.ok(!text.includes(input.params.password) && !reviewHTML.includes(input.params.password), 'private value reached preview');
  await fs.writeFile(path.join(root,caseId+'-'+action+'-review.html'),reviewHTML);
  if(action==='cancel'){
   await dialog.getByRole('button',{name:'取消模板执行',exact:true}).click();
   assert.equal(requests.filter(r=>r.url.endsWith('/run')).length,0);
  }else if(invalidatesReview){
   const confirm = page.getByRole('button', {name:'确认执行模板',exact:true});
   assert.ok(await confirm.isEnabled(), 'original confirmation was unavailable');
   const reviewClosed = async () => {
    await dialog.waitFor({state:'detached'});
    assert.equal(await confirm.count(), 0, 'old confirmation is still available');
   };
   let editedParameter;
   if (action === 'edit-parameter') {
    const name = input.template_id === 'journal-unit' ? 'lines' : 'username';
    const original = input.params[name];
    const changed = name === 'lines' ? (original === '1' ? '2' : '1') : `${original} edited`;
    const field = page.locator(`#template-${name}`);
    await field.fill(changed);
    assert.equal(await field.inputValue(), changed);
    await reviewClosed();
    await field.fill(original);
    assert.equal(await field.inputValue(), original);
    editedParameter = name;
   } else {
    const nextNode = bundle.input.preserved_node_id;
    assert.ok(nextNode && nextNode !== bundle.input.node_id, 'a different saved node is required');
    await nodeSelect.selectOption(nextNode);
    assert.equal(await nodeSelect.inputValue(), nextNode);
   }
   await reviewClosed();
   const after = await taskIDs();
   assert.deepEqual(after, before, 'task list changed after invalidating the preview');
   assert.equal(requests.filter(r=>r.url.endsWith('/preview')).length, 1);
   assert.equal(requests.filter(r=>r.url.endsWith('/run')).length, 0);
   await save(caseId+'-'+action+'-invalidation.json', {
    action, preview_status: response.status(), selected_node_id: await nodeSelect.inputValue(),
    edited_parameter: editedParameter,
    old_confirmation_available: false, run_requests: 0, task_ids_before: before, task_ids_after: after,
   });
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
   assert.equal(task.data.payload.template_version, expected.preview.template_version);
   assert.equal(requests.find(r=>r.url.endsWith('/run'))?.body.template_version, expected.preview.template_version);
   assert.equal(requests.filter(r=>r.url.endsWith('/run')).length,1);
   const link = page.getByRole('link',{name:'查看原模板任务 '+task.data.id,exact:true});
   if (action === 'submit' && caseId === 'journal') {
    journalTask = { id: task.data.id, status: runResponse.status(), link };
   } else {
    await link.waitFor();
   }
   await save(caseId+'-accepted.json',task);
  }
  if (!invalidatesReview && input.params.password) assert.equal(await page.locator('#template-password').inputValue(),'');
  // Full-page capture is only taken after the private input has cleared.
  if (journalTask) await followJournalTask(journalTask);
  else if (!invalidatesReview) await fs.writeFile(path.join(root,caseId+'-'+action+'-dom.html'),await page.content());
 }else if(action==='read'){
  const accepted=JSON.parse(await fs.readFile(path.join(root,caseId+'-accepted.json'),'utf8')),id=accepted.data.id;
  await page.goto(base+'/tasks?task_id='+encodeURIComponent(id));
  await page.locator('.task-payload').waitFor();
  await page.locator('.task-log-panel').getByText(taskFieldLabels.end, { exact: true }).waitFor();
  const payload=JSON.parse(await page.locator('.task-payload').textContent());
  const logs=await page.locator('.task-logs li').evaluateAll(items=>items.map(item=>({sequence:item.dataset.sequence,stream:item.querySelector('.task-log-meta span:nth-of-type(2)').textContent,source:item.querySelector('.task-log-meta span:nth-of-type(3)').textContent,message:item.querySelector('pre').textContent})));
  await save(caseId+suffix+'-tasks-dom.json',{id,payload,logs});
  await fs.writeFile(path.join(root,caseId+suffix+'-tasks-dom.html'),await page.content());
  assert.equal(requests.length,0);
 }else throw new Error('unknown browser action');
 await save(caseId+suffix+'-'+action+'-http.json',{requests});
} finally {await browser.close();}
