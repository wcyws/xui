// Same production Controller/SPA and private fixture; only SSH prerequisites.
// Adapted from this directory's run.mjs productTrust/browser/start controls.
import assert from 'node:assert/strict';
import {readFile,writeFile,mkdir,copyFile,open,readlink} from 'node:fs/promises';
import {spawn,spawnSync} from 'node:child_process';
import {resolve} from 'node:path';
import {pathToFileURL} from 'node:url';
import {createHash} from 'node:crypto';
const [binaryPath,fixturePath,rootPath,providerPath]=process.argv.slice(2);
const root=resolve(rootPath),fixture=resolve(fixturePath);
assert.ok(root.startsWith(resolve('.local/vless-tcp-sudoku-native/ssh-diagnosis-successor')+'/'));
await mkdir(root,{mode:0o700});
const sha=b=>createHash('sha256').update(b).digest('hex');
const provider=JSON.parse(await readFile(providerPath));
assert.equal(provider.resource,'154.36.144.141:22');
const host='154.36.144.141';
assert.equal(provider.ssh_user,'root');
assert.equal(sha(await readFile(provider.known_hosts_path)),provider.known_hosts_sha256);
const input=JSON.parse(await readFile(resolve(fixture,'input-original.json')));
const nodeID=input.node_id,base=`http://127.0.0.1:${input.ports.controller}`;
const save=(n,v)=>writeFile(resolve(root,n+'.json'),JSON.stringify(v,null,2)+'\n',{mode:0o600});
const original={};
for(const n of ['controller.db','secret-key']) {
 const b=await readFile(resolve(fixture,n));original[n]=sha(b);
 await copyFile(resolve(fixture,n),resolve(root,n));assert.equal(sha(await readFile(resolve(root,n))),original[n]);
}
const config=JSON.parse(await readFile(resolve(fixture,'controller.json')));
config.database.path=resolve(root,'controller.db');config.secret_codec.key_file=resolve(root,'secret-key');
await save('controller',config);await save('fixture-copy-seal',{fixture,original,binary:resolve(binaryPath),binary_sha256:sha(await readFile(binaryPath)),nodeID,at:new Date().toISOString()});
const options=['-i',provider.private_key_path,'-o','BatchMode=yes','-o','IdentitiesOnly=yes','-o','ConnectTimeout=15','-o','StrictHostKeyChecking=yes','-o','UpdateHostKeys=no','-o','HostKeyAlgorithms='+provider.host_key_algorithm,'-o','UserKnownHostsFile='+provider.known_hosts_path];
const quote=s=>"'"+s.replaceAll("'","'\\''")+"'";
// Read metadata only. No remote setup, new root, services or key mutations.
const inventory=String.raw`import pathlib,hashlib,json,os,subprocess
def meta(p):
 s=p.stat();return dict(sha256=hashlib.sha256(p.read_bytes()).hexdigest(),mode=s.st_mode&0o7777,uid=s.st_uid,gid=s.st_gid,mtime_ns=s.st_mtime_ns)
keys=[pathlib.Path('/root/.ssh/authorized_keys'),*sorted(pathlib.Path('/etc/ssh').glob('ssh_host_*_key*'))]
print(json.dumps(dict(keys={str(p):meta(p) for p in keys},services=subprocess.check_output(['systemctl','show','xray.service','xnode-agent.service','-p','Id','-p','MainPID','-p','ActiveState','-p','UnitFileState'],text=True),listeners=subprocess.check_output(['ss','-H','-lntup'],text=True),own_root_pids=[p.name for p in pathlib.Path('/proc').iterdir() if p.name.isdecimal() and (p/'cmdline').exists() and any(a.startswith(b'/opt/w15-2215-maple-r1/') for a in (p/'cmdline').read_bytes().split(b'\0'))],canonical_socket=pathlib.Path('/run/xui/agent.sock').exists())))`;
const observe=()=>spawnSync('sudo',['-n','--','ssh',...options,provider.ssh_user+'@'+host,'python3 -c '+quote(inventory)],{encoding:'utf8',maxBuffer:1024*1024});
const before=observe();
await save('remote-before',{at:new Date().toISOString(),exit:before.status,signal:before.signal,metadata:before.status===0?JSON.parse(before.stdout):null});assert.equal(before.status,0);
assert.deepEqual(JSON.parse(before.stdout).own_root_pids,[]);
const log=await open(resolve(root,'controller.log'),'wx',0o600);
const c=spawn(resolve(binaryPath),['-config',resolve(root,'controller.json')],{detached:true,stdio:['ignore',log.fd,log.fd]});await log.close();
let ctx;const requests=[];
try {
 await save('controller-pid',{pid:c.pid,exe:await readlink(`/proc/${c.pid}/exe`),cwd:await readlink(`/proc/${c.pid}/cwd`),at:new Date().toISOString()});
 for(let n=0;;n++) {try {if((await fetch(base+'/api/v1/clients')).status===200)break;}catch{}assert.ok(n<100);await new Promise(ok=>setTimeout(ok,100));}
 // Original order: normal polling starts before the explicit credential PATCH.
 const key=spawnSync('sudo',['-n','--','cat',provider.private_key_path],{encoding:'utf8'});assert.equal(key.status,0);
 const r=await fetch(base+'/api/v1/credentials/w15-credential-'+nodeID,{method:'PATCH',headers:{'Content-Type':'application/json'},body:JSON.stringify({type:'private_key',username:provider.ssh_user,secret:key.stdout})});
 const raw=await r.text();await save('credential-patch-http',{status:r.status,headers:[...r.headers],raw,body:'[credential request redacted]'});assert.equal(r.status,200);
 const {chromium}=await import(pathToFileURL(resolve(fixture,'../deps/browser/node_modules/playwright/index.mjs')));
 ctx=await chromium.launchPersistentContext(resolve(root,'profile'),{executablePath:'/usr/bin/google-chrome',headless:true,args:['--no-sandbox']});
 const page=ctx.pages()[0];page.setDefaultTimeout(10000);
 await page.goto(base+'/nodes');await page.getByLabel('管理已有 Node',{exact:true}).selectOption(nodeID);
 let successes=0,confirmed=false;
 for(let n=1;n<=3&&successes<2;n++) {
  const [response]=await Promise.all([page.waitForResponse(r=>r.url().endsWith('/test-ssh')&&r.request().method()==='POST'),page.getByRole('button',{name:'测试 SSH（fresh）',exact:true}).click()]);
  const raw=await response.text(),value=JSON.parse(raw),headers=await response.headersArray();
  const item={at:new Date().toISOString(),url:response.url(),method:'POST',status:response.status(),headers,raw};requests.push(item);await save('trust-fresh-'+n,item);
  assert.equal(headers.find(h=>h.name.toLowerCase()==='x-request-id').value,value.request_id);
  if(response.status()===409) {
   assert.equal(confirmed,false,'one explicit trust confirmation maximum');confirmed=true;
   const form=page.getByLabel('SSH 信任确认',{exact:true});await form.waitFor();
   assert.ok((await form.textContent()).includes(provider.host_key_fingerprint));
   const [confirm]=await Promise.all([page.waitForResponse(r=>r.url().endsWith('/ssh-host-key/confirm')&&r.request().method()==='POST'),form.getByRole('button',{name:'确认此主机密钥',exact:true}).click()]);
   await save('trust-confirm-'+n,{at:new Date().toISOString(),request:JSON.parse(confirm.request().postData()),status:confirm.status(),headers:await confirm.headersArray(),raw:await confirm.text()});assert.equal(confirm.status(),200);
   continue;
  }
  await page.screenshot({path:resolve(root,'fresh-'+n+'.png')});
  assert.equal(response.status(),200,'explicit fresh SSH must succeed');assert.equal(value.ok,true);assert.equal(value.data.auth,true);assert.equal(value.data.command,true);successes++;
 }
 assert.equal(successes,2,'two actual 200/auth+command successes required');
 await save('verdict',{state:'green',requests:requests.length,successful_fresh:successes,product_complete:false});console.log('SSH_FRESH_LOOP green');
} catch(e) {
 await save('verdict',{state:'red',requests:requests.length,assertion:e instanceof assert.AssertionError?e.message:'runner failure; inspect private control',product_complete:false});
 console.log('SSH_FRESH_LOOP red; HTTP '+requests.map(r=>r.status).join(','));process.exitCode=1;
} finally {
 if(ctx)await ctx.close();
 if(c.exitCode===null&&c.signalCode===null){const ended=new Promise(ok=>c.once('exit',ok));process.kill(-c.pid,'SIGTERM');await ended;}
 const after=observe();await save('remote-after',{at:new Date().toISOString(),exit:after.status,signal:after.signal,metadata:after.status===0?JSON.parse(after.stdout):null});
 const remoteComparison=after.status===0?Object.fromEntries(Object.keys(JSON.parse(before.stdout)).map(k=>[k,JSON.stringify(JSON.parse(before.stdout)[k])===JSON.stringify(JSON.parse(after.stdout)[k])])):null;
 await save('control',{pid:c.pid,exit:c.exitCode,signal:c.signalCode,browser_closed:true,remote_observed_metadata_equal:remoteComparison,remote_unobserved_state:'not assessed',known_hosts_unchanged:sha(await readFile(provider.known_hosts_path))===provider.known_hosts_sha256,original_fixture_unchanged:Object.fromEntries(await Promise.all(Object.entries(original).map(async([n,h])=>[n,sha(await readFile(resolve(fixture,n)))===h]))),at:new Date().toISOString()});
}
