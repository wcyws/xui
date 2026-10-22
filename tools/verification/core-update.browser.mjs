/** Parameterized original Xray workspace + original Task/Node readback. */
import assert from 'node:assert/strict';
import fs from 'node:fs/promises';
import path from 'node:path';
import {pathToFileURL} from 'node:url';
const o=Object.fromEntries(process.argv.slice(2).reduce((a,v,i,all)=>i%2?a:[...a,[v.replace(/^--/,''),all[i+1]]],[]));
const input=JSON.parse(await fs.readFile(o.input,'utf8'));
const fixture=JSON.parse(await fs.readFile(path.join(o.out,'browser-input.json'),'utf8'));
const {chromium}=await import(pathToFileURL(o.module));
// Chromium's singleton Unix socket needs a short spelling of the same owned
// local output directory. This process remains alive until browser cleanup.
process.chdir(o.out);process.env.TMPDIR='/proc/'+process.pid+'/cwd';
const browser=await chromium.launch({executablePath:o.chrome,headless:true,args:['--no-sandbox','--disable-dev-shm-usage']});
const page=await browser.newPage({viewport:{width:1440,height:1100}});page.setDefaultTimeout(30000);
const requests=[],errors=[];page.on('pageerror',e=>errors.push(String(e)));
page.on('request',r=>{if(r.url().includes('/api/v1/'))requests.push({method:r.method(),path:new URL(r.url()).pathname})});
const save=async(name,v)=>fs.writeFile(path.join(o.out,name),JSON.stringify(v,null,2)+'\n',{mode:0o600});
const route='/api/v1/nodes/'+encodeURIComponent(fixture.node_id);
const capture=async name=>{await fs.writeFile(path.join(o.out,'browser-'+name+'.txt'),await page.locator('main').innerText(),{mode:0o600});await page.screenshot({path:path.join(o.out,'browser-'+name+'.png'),fullPage:true})};
const action=async(method,url,click)=>{const promise=page.waitForResponse(r=>r.request().method()===method&&new URL(r.url()).pathname===url);await click();const r=await promise;const v=await r.json();assert.equal(v.ok,true);return v.data};
try{
 await page.goto(o.base+'/nodes/'+encodeURIComponent(fixture.node_id)+'/xray');
 const version=page.getByLabel('Target version',{exact:true});await version.waitFor();
 await page.getByText(/Supported targets:.*26.9.9/).waitFor();
 if(o.mode==='install-save'){
  const before={};for(const group of ['inbounds','outbounds','core','raw_patch'])before[group]=await page.getByRole('textbox',{name:group,exact:true}).inputValue();
  await version.fill('26.9.9');await page.getByRole('button',{name:'Review Core installation',exact:true}).click();await page.getByRole('button',{name:'Cancel installation',exact:true}).click();
  assert.equal(requests.filter(r=>r.method==='POST'&&r.path.endsWith('/core/install')).length,0);await capture('cancel-zero-post');
  await page.getByRole('button',{name:'Review Core installation',exact:true}).click();
  const accepted=await action('POST',route+'/core/install',()=>page.getByRole('button',{name:'Confirm installation',exact:true}).click());assert.equal(accepted.status,'queued');await save('browser-install-accepted.json',accepted);
  // Read only the accepted original Task; no second POST on timeout/unknown.
  let task=accepted;const deadline=Date.now()+120000;
  while(['queued','running'].includes(task.status)&&Date.now()<deadline){await page.getByRole('button',{name:'Read installation Task',exact:true}).waitFor();task=await action('GET','/api/v1/tasks/'+accepted.id,()=>page.getByRole('button',{name:'Read installation Task',exact:true}).click());if(['queued','running'].includes(task.status))await new Promise(r=>setTimeout(r,200));}
  await save('browser-install-terminal.json',task);assert.equal(task.status,'succeeded');
  const read=async(url,name)=>{const r=await page.request.get(o.base+url);const raw=await r.text();if(name)await fs.writeFile(path.join(o.out,name),raw,{mode:0o600});const v=JSON.parse(raw);assert.equal(v.ok,true);return v.data};
  const installedDraft=await read(route+'/draft','browser-installed-before-submit-draft.json');
  const installedNode=await read(route);await save('browser-installed-before-submit-node.json',installedNode);
  assert.equal(JSON.parse(before.core).target_version,installedDraft.draft.document.core.target_version);
  await page.getByRole('button',{name:'Submit target to local Draft',exact:true}).click();
  for(const group of ['inbounds','outbounds','raw_patch'])assert.equal(await page.getByRole('textbox',{name:group,exact:true}).inputValue(),before[group]);
  const changed=JSON.parse(await page.getByRole('textbox',{name:'core',exact:true}).inputValue()),old=JSON.parse(before.core);old.target_version='26.9.9';assert.deepEqual(changed,old);
  const localDraft=await read(route+'/draft','browser-local-submit-before-save-draft.json');assert.deepEqual(localDraft,installedDraft);
  const saved=await action('PATCH',route+'/draft',()=>page.getByRole('button',{name:'Save Draft',exact:true}).click());await save('browser-save-result.json',saved);
  assert.equal(requests.filter(r=>r.method==='POST'&&r.path.endsWith('/push')).length,0);assert.equal(requests.filter(r=>r.method==='POST'&&r.path.endsWith('/core/install')).length,1);
  await capture('explicit-install-local-submit-save');
 }else if(o.mode==='readback'){
  const core=JSON.parse(await page.getByRole('textbox',{name:'core',exact:true}).inputValue());assert.equal(core.target_version,'26.9.9');
  const detail=await action('GET',route,()=>page.getByRole('button',{name:'Read saved Node observation',exact:true}).click());await save('browser-reopen-detail.json',detail);await capture('same-db-key-readback');
 }else throw new Error('unknown browser mode');
 assert.deepEqual(errors,[]);
}finally{await save('browser-'+o.mode+'-requests.json',requests);await save('browser-'+o.mode+'-errors.json',errors);await browser.close()}
