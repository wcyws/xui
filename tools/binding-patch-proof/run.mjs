import assert from 'node:assert/strict';
import { spawn, execFile } from 'node:child_process';
import { promisify } from 'node:util';
import { readFile, writeFile, mkdir, chmod } from 'node:fs/promises';
import { resolve } from 'node:path';
import { pathToFileURL } from 'node:url';
import { createHash } from 'node:crypto';
import net from 'node:net';

const exec = promisify(execFile);
const [rootArg, inputArg, expectedArg, binArg, browserArg] = process.argv.slice(2);
if (!browserArg) throw new Error('root input.json expected.json binary-directory playwright-module required');
const root = resolve(rootArg), bins = resolve(binArg);
const input = JSON.parse(await readFile(inputArg)), expected = JSON.parse(await readFile(expectedArg));
const { chromium } = await import(pathToFileURL(resolve(browserArg)));
const node=input.nodes[0],otherNode=input.nodes[1],client=input.clients[0],proof=input.proof;
const canonical=JSON.parse(await readFile(proof.canonical_metadata_ref));
assert.equal(input.resource_kind,'pm04-2218-canonical-3585');
assert.deepEqual(input.nodes.map(n=>[n.id,n.host,n.ssh_port,n.server_pin]),canonical.nodes.map(n=>[n.id,n.host,n.ssh_port,n.server_pin]));
assert.ok(canonical.nodes.every(n=>n.owner.state_initialized&&n.owner.start_attempted&&!n.bootstrap_permitted));
assert.equal(proof.marker_uri,canonical.marker.URI);assert.equal(proof.marker_body,canonical.marker.body);
const markerURL=proof.marker_uri;
const branches=n=>['raw','hy2'].filter(branch=>n.draft.inbounds.some(inbound=>branch==='raw'?inbound.protocol==='vless'&&inbound.transport.Kind==='raw':inbound.protocol==='hysteria2'));
const rawNodes=input.nodes.filter(n=>branches(n).includes('raw'));
const forwardPorts=rawNodes.map(n=>proof.raw_forward_ports[input.nodes.indexOf(n)]);
const sshArgs=n=>['-F','/dev/null','-i',input.ssh.private_key_file,'-p',String(n.ssh_port),'-o','BatchMode=yes','-o','IdentitiesOnly=yes','-o','IdentityAgent=none','-o','PreferredAuthentications=publickey','-o','PasswordAuthentication=no','-o','KbdInteractiveAuthentication=no','-o','StrictHostKeyChecking=yes','-o','HostKeyAlgorithms=ssh-ed25519','-o','UserKnownHostsFile='+input.ssh.known_hosts_file,'-o','GlobalKnownHostsFile=/dev/null','-o','ConnectTimeout=15','root@'+n.host];
const quote = s => "'" + s.replaceAll("'", "'\\''") + "'";
const save = (name, value) => writeFile(resolve(root, name), typeof value === 'string' || Buffer.isBuffer(value) ? value : JSON.stringify(value, null, 2), { mode: 0o600 });
const sleep = ms => new Promise(resolve => setTimeout(resolve, ms));
// The old154 source guard remains a refusal; this Task's actual canonical
// metadata is a different source, not an extension of that expired authority.
const beforeCutoff=()=>{if(input.nodes.some(n=>n.host==='154.36.144.141')&&Date.now()>=Date.parse('2026-11-01T16:00:00Z'))throw new Error('old154 source/run cutoff reached');};
async function ssh(command,n=node,options={}) {beforeCutoff();return (await exec('ssh',[...sshArgs(n),command],{maxBuffer:80*1024*1024,...options})).stdout;}
const base = `http://127.0.0.1:${input.controller_port}`;
let controller,browser,page; const tunnels=[],touchedNodes=[];
const events = [], actions = [];
let generation=1;
const firstCollectorWindows=new Map();
function firstCollectorError(journal){return journal.split('\n').find(line=>/\bERROR NODE_TRAFFIC_CYCLE\b/.test(line));}
async function checkFirstCollectorError(phase){
 for(const [id,window] of firstCollectorWindows){
  const n=input.nodes.find(n=>n.id===id);
  const command=`journalctl -u xnode-agent.service --after-cursor ${quote(window.cursor)} --no-pager -o short-iso-precise`;
  const journal=await ssh(command,n);await save(id+'-first-collector-window-journal.txt',journal);
  const error=firstCollectorError(journal);
  if(error){await save(id+'-first-collector-error.json',{phase,node_id:id,cursor:window.cursor,first_cycle_error:error,journal_source:command,complete_journal:journal});throw new Error(id+' first normal collector error: '+error);}
 }
}
async function api(path, method = 'GET', body, label = path.replaceAll('/', '_')) {
  beforeCutoff();
  const response = await fetch(base + path, { method, ...(body === undefined ? {} : { headers: { 'Content-Type': 'application/json' }, body: JSON.stringify(body) }) });
  const text = await response.text(); const data = JSON.parse(text);
  await save(`${label}-response.raw.json`,text);
  await save(`${label}-response.json`, { status: response.status, headers: Object.fromEntries(response.headers), body: data });
  return { status: response.status, body: data };
}
async function startController(number) {
  beforeCutoff();
  const output = await import('node:fs');
  const log = output.openSync(resolve(root, `controller-${number}.log`), 'wx', 0o600);
  await mkdir(resolve(root,'tmp'),{recursive:true,mode:0o700});
  controller = spawn(resolve(bins, 'xpanel-controller'), ['-config', resolve(root, 'controller-config.json')], { env:{...process.env,TMPDIR:resolve(root,'tmp')},stdio: ['ignore', log, log] });
  output.closeSync(log);
  for (let i = 0; i < 100; i++) { try { const r = await fetch(base + '/api/v1/clients'); if (r.ok) { actions.push({ action: 'controller_start', number, pid: controller.pid }); return; } } catch {} await sleep(100); }
  throw new Error('normal Controller did not start');
}
async function stopController() {
  if (!controller || controller.exitCode !== null) return;
  const done = new Promise(resolve => controller.once('exit', resolve)); controller.kill('SIGTERM'); await done;
}
async function openBrowser(number) {
  beforeCutoff();
  browser = await chromium.launchPersistentContext(resolve(root, `browser-profile-${number}`), { executablePath: '/usr/bin/google-chrome', headless: true, args: ['--no-sandbox'] });
  page = await browser.newPage();
  page.on('request', request => events.push({ time: new Date().toISOString(), method: request.method(), url: request.url(), body: request.postData() }));
  page.on('response', async response => { if (response.url().includes('/api/')) { try { await save(`browser-response-${events.length}-${createHash('sha256').update(response.url()).digest('hex').slice(0,8)}.json`, { url: response.url(), status: response.status(), body: await response.text() }); } catch {} } });
}
async function clientsPage() {
  await page.goto(base + '/clients');
  await page.getByRole('button', { name: `Select Client ${client.id}`, exact: true }).click();
  await page.getByLabel('Saved Node', { exact: true }).selectOption(node.id);
  await page.getByLabel('Persisted Binding', { exact: true }).waitFor();
}
async function binding() { return JSON.parse(await page.getByLabel('Persisted Binding', { exact: true }).innerText()); }
async function snapshot(name) { await exec(resolve(bins, 'prepare'), ['-mode', 'snapshot', '-root', root, '-output', resolve(root, `${name}-database.json`)]); }
const backgroundTables=new Set(['client_contribution_history','client_contribution_watermarks','client_traffic_usage','client_sync_state','node_observations','node_snapshots','node_traffic_history','sqlite_sequence']);
async function compare(beforeName,afterName,operation,target=node) {
  const before=JSON.parse(await readFile(resolve(root,beforeName+'-database.json'))),after=JSON.parse(await readFile(resolve(root,afterName+'-database.json')));
  assert.deepEqual(after.schema,before.schema);
  assert.deepEqual(Object.keys(after.tables),Object.keys(before.tables));
  const changes=[];
  for(const [name,original] of Object.entries(before.tables)) {
    const current=after.tables[name]; assert.deepEqual(current.columns,original.columns); assert.deepEqual(current.types,original.types);
    const sorted=table=>table.rows.map((r,i)=>JSON.stringify([r,table.storage_types[i]])).sort();
    if(JSON.stringify(sorted(original))===JSON.stringify(sorted(current))) continue;
    if(backgroundTables.has(name)) { changes.push({table:name,source:'candidate/unverified background change; requires actual polling/source/eligibility evidence',before:original.rows,after:current.rows,before_storage_types:original.storage_types,after_storage_types:current.storage_types}); continue; }
    if(name==='node_client_bindings'&&operation==='save') {
      assert.equal(current.rows.length,original.rows.length);
      for(const row of original.rows) {
        const match=current.rows.find(r=>r[0]===row[0]&&r[1]===row[1]); assert.ok(match);
        assert.deepEqual(current.storage_types[current.rows.indexOf(match)],original.storage_types[original.rows.indexOf(row)]);
        if(row[0]===node.id&&row[1]===client.id) { assert.equal(match[4],row[4]); }
        else assert.deepEqual(match,row);
      }
    } else if(name==='node_drafts'&&operation==='push') {
      assert.equal(current.rows.length,original.rows.length);
      for(const row of original.rows) {
        const match=current.rows.find(r=>r[0]===row[0]); assert.ok(match);
        for(let i=0;i<row.length;i++) if(original.columns[i]!=='last_applied_revision'||row[0]!==target.id) assert.deepEqual([match[i],current.storage_types[current.rows.indexOf(match)][i]],[row[i],original.storage_types[original.rows.indexOf(row)][i]]);
      }
    } else if(['tasks','task_logs','node_revisions'].includes(name)&&operation==='push') {
      for(const [i,row] of original.rows.entries()) assert.ok(sorted(current).includes(JSON.stringify([row,original.storage_types[i]])),'previous immutable/history row changed');
    } else throw new Error('unexpected '+operation+' write to '+name);
    changes.push({table:name,source:'explicit '+operation,before:original.rows,after:current.rows,before_storage_types:original.storage_types,after_storage_types:current.storage_types});
  }
  await save(afterName+'-full-differences.json',changes);
  return changes;
}
async function compile(name, n = node) {
  await snapshot(name+'-before-compile');
  const r = await api(`/api/v1/nodes/${encodeURIComponent(n.id)}/draft/compile`, 'POST', {}, name + '-compile');
  assert.equal(r.status, 200); assert.equal(r.body.ok, true);
  assert.deepEqual(r.body.data,expected[name==='other-node-initial'||name==='other-node-final'?'initial':name].compiled[n.id], 'complete 14-field compiled semantic expectation');
  assert.equal(r.body.data.node_id,n.id); assert.equal(r.body.data.core_type,n.draft.core.core_type);
  assert.equal(r.body.data.target_version,n.draft.core.target_version); assert.equal(r.body.data.api_address,n.draft.core.api_address);
  const memberships=Object.fromEntries(r.body.data.inbound_bindings.map(binding=>[binding.InboundID,[...binding.ClientIDs].sort()]));
  assert.deepEqual(memberships,expected[name==='other-node-initial'||name==='other-node-final'?'initial':name].members[n.id]);
  const selected=[...new Set(Object.values(memberships).flat())].sort();
  assert.deepEqual([...r.body.data.client_identities].sort((a,b)=>a.ClientID.localeCompare(b.ClientID)),selected.map(id=>({ClientID:id,CoreEmail:input.clients.find(c=>c.id===id).xray_user_stat_identity})));
  assert.deepEqual(Object.keys(r.body.data).sort(), ['service_identities','relay_outbounds','node_id','core_type','target_version','api_address','config','json','client_identities','inbound_bindings','outbound_identities','warnings','validation','trace'].sort());
  await save(`${name}-full-config.json`, r.body.data.json); await snapshot(name+'-after-compile'); await compare(name+'-before-compile',name+'-after-compile','compile'); return r.body.data;
}
async function push(name,n=node) {
  beforeCutoff();
  if(name==='initial'||name==='other-node-initial'){
   const output=await ssh('journalctl -u xnode-agent.service -n 0 --show-cursor --no-pager',n);const match=output.match(/^-- cursor: (.+)$/m);assert.ok(match,'real target journal cursor required');firstCollectorWindows.set(n.id,{cursor:match[1]});await save(n.id+'-first-collector-window-start.json',{node_id:n.id,cursor:match[1],original_output:output});
  }
  await snapshot(name+'-before-push');
  await page.goto(base + '/deployments');
  await page.locator('#deployment-node').selectOption(n.id);
  const accepted = page.waitForResponse(r => r.url().endsWith(`/nodes/${n.id}/push`) && r.request().method() === 'POST');
  await page.getByRole('button', { name: 'Push saved configuration', exact: true }).click();
  const response = await accepted, wire = await response.json();
  await save(`${name}-push-accepted.json`, { status: response.status(), body: wire });
  assert.equal(response.status(), 202); assert.equal(wire.ok, true); assert.equal(wire.data.status, 'queued');
  let task;
  for (let i=0;i<180;i++) { const r=await api(`/api/v1/tasks/${wire.data.id}`, 'GET', undefined, `${name}-task-${i}`); task=r.body.data; await checkFirstCollectorError(name+'-task-'+i); if (['succeeded','failed'].includes(task.status)) break; await sleep(500); }
  assert.equal(task.status, 'succeeded'); assert.equal(task.phase, 'applied');
  assert.equal(task.payload.outcome, 'applied'); assert.ok(task.payload.receipt);
  const view = await api(`/api/v1/nodes/${n.id}/draft`, 'GET', undefined, name + '-applied');
  assert.equal(view.body.data.draft.last_applied_revision, task.payload.revision_id);
  const native=await ssh('/usr/local/bin/xnode snapshot --json',n);await save(`${name}-native-snapshot.json`,native);verifyTargetSnapshot(native,n);
  await snapshot(name+'-after-push'); await compare(name+'-before-push',name+'-after-push','push',n);
  actions.push({ action: 'explicit_push', name, node_id:n.id, task: task.id, revision: task.payload.revision_id });
}
async function patch(name, field) {
  beforeCutoff(); if(new URL(page.url()).pathname!=='/clients') await clientsPage(); await snapshot(name + '-before-save');
  const first = await binding(), offset = events.length;
  if (field === 'enabled') await page.getByLabel('Patch Binding enabled', { exact: true }).selectOption(String(expected[name].enabled));
  else {
    // These fixture stages only remove entries from the current ordered
    // array. Matching the wanted subsequence retains duplicate occurrences.
    const wanted=expected[name].inbound_ids;let next=0;const remove=[];
    for(const [i,id] of first.inbound_ids.entries()){if(next<wanted.length&&id===wanted[next])next++;else remove.push(i);}
    assert.equal(next,wanted.length,'declared association action must be deletion-only');
    for(const i of remove.reverse())await page.getByLabel(`Remove Binding inbound entry ${i+1}`,{exact:true}).click();

  }
  const responsePromise = page.waitForResponse(r => r.url().endsWith(`/nodes/${node.id}/clients/${client.id}`) && r.request().method() === 'PATCH');
  await page.getByRole('button', { name: field === 'enabled' ? 'Save Binding enabled' : 'Save Binding inbounds', exact: true }).click();
  const response = await responsePromise; assert.equal(response.status(), 200);
  await page.getByText('Central Binding saved; this change has not been Pushed.', { exact: true }).waitFor();
  const current = await binding(); assert.equal(current.created_at, first.created_at);
  assert.equal(current.enabled, expected[name].enabled); assert.deepEqual(current.inbound_ids, expected[name].inbound_ids);
  const requests = events.slice(offset).filter(e => e.method !== 'GET' && e.url.includes('/api/'));
  assert.equal(requests.length, 1); assert.deepEqual(JSON.parse(requests[0].body), { [field]: expected[name][field] });
  await save(name + '-binding.json', current); await page.screenshot({ path: resolve(root, name + '-page.png'), fullPage: true });
  await snapshot(name + '-after-save'); await compare(name+'-before-save',name+'-after-save','save'); actions.push({ action: 'local_save', name, field });
  return current;
}
async function reopenBinding(name, saved) {
  await browser.close(); browser=null; await stopController();
  generation++; await startController(generation); await openBrowser(generation); await clientsPage();
  const reread=await binding(); assert.deepEqual(reread,saved);
  await save(name+'-new-pid-profile-readback.json',{pid:controller.pid,profile:generation,binding:reread});
}
async function connection(name, n, c, branch, allowed, pin) {
  beforeCutoff();
  const socks = proof.socks_port, prefix = `${name}-${n.id}-${c.id}-${branch}`;
  await checkFirstCollectorError(prefix+'-before');
  const settings = branch === 'raw' ? { address: '127.0.0.1', port: proof.raw_forward_ports[input.nodes.indexOf(n)], id: c.vless_uuid, encryption: 'none' } : { address: n.host, port: n.hy2_port, version: 2 };
  const stream = branch === 'raw' ? { network: 'raw', security: 'none' } : { network: 'hysteria', security: 'tls', hysteriaSettings: { version: 2, auth: c.hy2_auth }, tlsSettings: { serverName: input.tls_server_name, alpn: ['h3'], pinnedPeerCertSha256: pin } };
  await save(prefix + '-client.json', { log: { loglevel: 'warning' }, inbounds: [{ listen: '127.0.0.1', port: socks, protocol: 'socks', settings: { auth: 'noauth', udp: true } }], outbounds: [{ protocol: branch === 'raw' ? 'vless' : 'hysteria', settings, streamSettings: stream }] });
  const fs = await import('node:fs'), fd = fs.openSync(resolve(root, prefix + '-client.log'), 'wx', 0o600);
  const native = spawn(resolve(root, 'official-xray'), ['run', '-config', resolve(root, prefix + '-client.json')], { stdio: ['ignore', fd, fd] }); fs.closeSync(fd);
  try {
    await sleep(700); assert.equal(native.exitCode,null,'official client must be running before any positive/negative proxy check');
    await new Promise((resolve,reject)=>{const socket=net.connect(socks,'127.0.0.1',()=>{socket.end();resolve()});socket.once('error',reject)});
    const curlArgs = ['--silent','--show-error','--max-time','8','--noproxy','','--socks5-hostname',`127.0.0.1:${socks}`,'--write-out','\n%{http_code}',markerURL];
    let result, failure;
    try { result = await exec('curl', curlArgs); } catch (error) { failure = error; }
    const output = result?.stdout ?? failure?.stdout ?? '';
    const body = output.slice(0,-4), httpStatus = output.slice(-3);
    await save(prefix + '-connection.json', { pid: native.pid, allowed, curl_argv: curlArgs, http_status: httpStatus, exit_code: failure?.code ?? 0, stdout: body, stderr: result?.stderr ?? failure?.stderr ?? '' });
    await checkFirstCollectorError(prefix+'-after');
    if (allowed) { assert.equal(failure, undefined); assert.equal(httpStatus,'200'); assert.equal(body, proof.marker_body); } else { assert.ok(failure); assert.notEqual(body, proof.marker_body); }
  } finally { const stopped = new Promise(resolve => native.once('exit', resolve)); if (native.exitCode === null) { native.kill('SIGTERM'); await stopped; } }
}
async function connections(name, pin, nodes = [otherNode,node]) {
  for (const n of nodes) for (const c of [input.clients[1],client]) for (const branch of branches(n)) {
    const allowed = expected[name].availability[n.id][c.id].includes(branch);
    await connection(name,n,c,branch,allowed,pin);
  }
}
const canonicalFiles=['/usr/local/bin/xnode','/usr/local/bin/xnode-agent','/etc/xui/agent/config.json','/opt/xui/cores/xray/26.7.28/xray'];
function verifyTargetSnapshot(raw,n){const wire=JSON.parse(raw);assert.equal(wire.ok,true);assert.equal(wire.data.management_health.value.node_id,n.id);assert.equal(wire.data.traffic.value.node_id,n.id);return wire;}
function verifyOwnerState(raw,n){const split=raw.indexOf('\n');const [inode,uid,gid,mode]=raw.slice(0,split).trim().split(/\s+/);assert.equal(Number(inode),n.canonical.DB_inode);assert.equal(uid,'0');assert.equal(gid,'0');assert.equal(mode,'600');const owner=JSON.parse(raw.slice(split+1));for(const field of ['task_id','node_id','plan_id','state_initialized','start_attempted'])assert.equal(owner[field],n.canonical.owner[field]);}
const ownerState=n=>`stat -c '%i %u %g %a' ${quote(n.canonical.node_db)}; cat /var/lib/xui/bootstrap-input.json`;
try {
 beforeCutoff();
 // This runner consumes an independently prepared Controller fixture and
 // existing canonical endpoints. It never init/bootstrap/seed/rebinds them.
 await snapshot('prepared');
 for(const n of input.nodes){
  const owner=await ssh(ownerState(n),n);await save(n.id+'-owner-before.txt',owner);verifyOwnerState(owner,n);
  await save(n.id+'-canonical-before.sha256',await ssh('sha256sum '+canonicalFiles.map(quote).join(' '),n));
  await save(n.id+'-agent-health-before.json',await ssh('/usr/local/bin/xnode agent health --json',n));
  const snapshotWire=await ssh('/usr/local/bin/xnode snapshot --json',n);await save(n.id+'-snapshot-before.json',snapshotWire);verifyTargetSnapshot(snapshotWire,n);touchedNodes.push(n);
 }
 const fixed=await readFile(resolve(root,'official-xray'));assert.equal(createHash('sha256').update(fixed).digest('hex'),'64d46afb80adea1bf97a0d467e83f4a9ac1ebd0995891e84bca3f1a1d1affb1d');
 const pin=input.tls_leaf_pin;
 // TLS/mapped preparation is a separate explicitly authorized owner step,
 // never implicit normal startup or a qualification bootstrap here.
 for(const n of input.nodes.filter(n=>branches(n).includes('hy2')))await ssh(`test -r ${quote(input.tls_certificate_file)} && test -r ${quote(input.tls_key_file)}`,n);
 await startController(1);await openBrowser(1);
 for(const n of input.nodes){
  const trust=await api(`/api/v1/nodes/${n.id}/test-ssh`,'POST',undefined,n.id+'-fresh-ssh');assert.equal(trust.status,200);assert.equal(trust.body.ok,true);
  const file=resolve(root,n.id+'-observed-trust.json');await exec(resolve(bins,'prepare'),['-mode','trust-read','-root',root,'-node',n.id,'-output',file]);const observed=JSON.parse(await readFile(file));
  const confirmed=await api(`/api/v1/nodes/${n.id}/ssh-host-key/confirm`,'POST',observed,n.id+'-explicit-trust-confirm');assert.equal(confirmed.status,200);assert.equal(confirmed.body.data.trusted.confirmed,true);
  const draft=JSON.parse(await readFile(resolve(root,n.id+'-draft.json')));const r=await api(`/api/v1/nodes/${n.id}/draft`,'PATCH',draft,n.id+'-setup-draft');assert.equal(r.status,200);
 }
 const initial=await compile('initial');const other=await compile('other-node-initial',otherNode);
 // Actual B Push/Agent/Core is the independent other-Node control; no A clone.
 await push('other-node-initial',otherNode);
 const fs=await import('node:fs');
 for(const n of rawNodes){
  const index=input.nodes.indexOf(n);const args=sshArgs(n);const fd=fs.openSync(resolve(root,n.id+'-raw-forward.log'),'wx',0o600);
  const child=spawn('ssh',[...args.slice(0,-1),'-o','ExitOnForwardFailure=yes','-L',`127.0.0.1:${proof.raw_forward_ports[index]}:127.0.0.1:${n.raw_port}`,'-N',args.at(-1)],{stdio:['ignore',fd,fd]});fs.closeSync(fd);tunnels.push({child,node_id:n.id});
 }
 for(const port of forwardPorts){let listening=false;for(let i=0;i<50&&!listening;i++){assert.ok(tunnels.every(t=>t.child.exitCode===null));listening=await new Promise(resolve=>{const socket=net.connect(port,'127.0.0.1',()=>{socket.destroy();resolve(true)});socket.once('error',()=>resolve(false))});if(!listening)await sleep(100);}assert.ok(listening,'actual target RAW forward must listen');}
 for(const n of input.nodes){const direct=await ssh(`curl --fail --silent --show-error --max-time 8 --noproxy '*' --write-out '\n%{http_code}' ${quote(markerURL)}`,n);await save(n.id+'-marker-direct.json',{url:markerURL,http_status:direct.slice(-3),stdout:direct.slice(0,-4)});assert.equal(direct.slice(-3),'200');assert.equal(direct.slice(0,-4),proof.marker_body);}
 await connections('initial',pin,[otherNode]);await checkFirstCollectorError('other-initial-P0-end');firstCollectorWindows.delete(otherNode.id);
 await push('initial');await connections('initial',pin,[node]);await checkFirstCollectorError('initial-P0-end');firstCollectorWindows.delete(node.id);
  await api(`/api/v1/clients/${client.id}/assign`,'POST',{node_id:node.id,inbound_ids:input.legacy,enabled:true},'legacy-full-assign');
  await clientsPage(); assert.equal(await page.getByRole('button',{name:'Save Binding',exact:true}).isDisabled(),true);
  const legacy=await api(`/api/v1/nodes/${node.id}/draft/compile`,'POST',{},'legacy-original-failure'); assert.notEqual(legacy.status,200);
  await page.getByLabel('B quota bytes').fill(proof.b_buffer_quota);
  await page.getByLabel('Edit display name').fill(proof.identity_buffer_name);
  const disabled=await patch('disable','enabled');
  assert.equal(await page.getByLabel('B quota bytes').inputValue(),proof.b_buffer_quota);
  assert.equal(await page.getByLabel('Edit display name').inputValue(),proof.identity_buffer_name);
  await reopenBinding('disable',disabled);
  await compile('disable'); await push('disable'); await connections('disable',pin);
  await reopenBinding('repair',await patch('repair','inbound_ids'));await compile('repair');
  await reopenBinding('reenable',await patch('reenable','enabled')); await compile('reenable'); await push('reenable'); await connections('reenable',pin);
  await reopenBinding('raw_only',await patch('raw_only','inbound_ids')); await compile('raw_only'); await push('raw_only'); await connections('raw_only',pin);
  await clientsPage(); await exec(resolve(bins,'prepare'),['-mode','fault-on','-root',root]); await snapshot('sql-failure-before');
  const original=await binding(); await page.getByLabel('Patch Binding enabled',{exact:true}).selectOption('false');
  const faultResponse=page.waitForResponse(r=>r.url().endsWith(`/nodes/${node.id}/clients/${client.id}`)&&r.request().method()==='PATCH');
  await page.getByRole('button',{name:'Save Binding enabled',exact:true}).click(); const failed=await faultResponse; const failedBody=await failed.json(); assert.equal(failed.status(),500); assert.equal('data' in failedBody,false);
  await page.getByText(/Saving is unconfirmed/).waitFor(); assert.equal(await page.getByLabel('Patch Binding enabled',{exact:true}).inputValue(),'false'); assert.deepEqual(await binding(),original);
  await save('sql-failure-response.json',{status:failed.status(),body:failedBody}); await page.screenshot({path:resolve(root,'sql-failure-page.png'),fullPage:true}); await snapshot('sql-failure-after');
  await compare('sql-failure-before','sql-failure-after','failure');
  await exec(resolve(bins,'prepare'),['-mode','binding-cause','-root',root,'-input',resolve(inputArg),'-key',JSON.parse(await readFile(resolve(root,'controller-config.json'))).secret_codec.key_file,'-output',resolve(root,'sql-failure-supplemental-cause.json')]);
  await exec(resolve(bins,'prepare'),['-mode','fault-off','-root',root]); await page.getByRole('button',{name:'Reload saved Binding',exact:true}).click();
  await reopenBinding('empty',await patch('empty','inbound_ids')); await compile('empty'); await push('empty'); await connections('empty',pin);
  await snapshot('background-before'); await sleep(32000); await snapshot('background-after');
  const backgroundChanges=await compare('background-before','background-after','background'); assert.ok(backgroundChanges.length>0,'normal background did not persist any observation');
  const background=JSON.parse(await readFile(resolve(root,'background-after-database.json')));
  const usage=background.tables.client_traffic_usage; const targetUsage=usage.rows.find(r=>r[usage.columns.indexOf('client_id')]===client.id);
  assert.ok(targetUsage[usage.columns.indexOf('lifetime_uplink')]>client.history.uplink_total||targetUsage[usage.columns.indexOf('lifetime_downlink')]>client.history.downlink_total,'normal traffic never contributed to B');
  const policy=background.tables.client_quota_policies; assert.equal(policy.rows.find(r=>r[policy.columns.indexOf('client_id')]===client.id)[policy.columns.indexOf('enabled')],1);
  for(const body of [{},{enabled:null},{inbound_ids:null},{enabled:'false'},{email:'forbidden'}]) { const r=await api(`/api/v1/nodes/${node.id}/clients/${client.id}`,'PATCH',body,'invalid-'+createHash('sha256').update(JSON.stringify(body)).digest('hex').slice(0,8)); assert.equal(r.status,400); assert.equal('data' in r.body,false); }
  const missing=await api(`/api/v1/nodes/${node.id}/clients/${encodeURIComponent(client.id+'-missing-binding')}`,'PATCH',{enabled:true},'missing-binding'); assert.equal(missing.status,404);
  const otherFinal=await compile('other-node-final',otherNode); assert.deepEqual(otherFinal,other);
  await save('result.json',{workflow_complete:true,completed:false,background_verified:false,actions,other_node_management:'actual independent B Push/fullreceipt/central applied and canonical snapshot; complete traffic/F12 still requires source proof',original_compile_fields:Object.keys(initial)});
} catch(error){
 await save('failure.json',{message:error.message,stack:error.stack,code:error.code,stdout:error.stdout,stderr:error.stderr,actions});
 for(const n of touchedNodes){try{await save(n.id+'-provider-failure-window.txt',await ssh('journalctl -u xray.service -u xnode-agent.service --no-pager -n 250',n));await save(n.id+'-failure-snapshot.json',await ssh('/usr/local/bin/xnode snapshot --json',n));}catch(diagnostic){await save(n.id+'-diagnostic-error.json',{message:diagnostic.message,code:diagnostic.code,stderr:diagnostic.stderr});}}
 throw error;
} finally {
 await save('browser-requests.json',events);await save('actions.json',actions);
 if(browser)await browser.close();await stopController();
 for(const {child,node_id} of tunnels){if(child.exitCode===null){const stopped=new Promise(resolve=>child.once('exit',resolve));child.kill('SIGTERM');await stopped;}await save(node_id+'-forward-closed.json',{pid:child.pid,exit_code:child.exitCode,signal:child.signalCode});}
 for(const n of touchedNodes){
  const hashes=await ssh('sha256sum '+canonicalFiles.map(quote).join(' '),n);await save(n.id+'-canonical-after.sha256',hashes);assert.equal(hashes,await readFile(resolve(root,n.id+'-canonical-before.sha256'),'utf8'));
  const owner=await ssh(ownerState(n),n);await save(n.id+'-owner-after.txt',owner);assert.equal(owner,await readFile(resolve(root,n.id+'-owner-before.txt'),'utf8'));
  await save(n.id+'-exit-health.json',await ssh('/usr/local/bin/xnode agent health --json',n));await save(n.id+'-exit-snapshot.json',await ssh('/usr/local/bin/xnode snapshot --json',n));
 }
 await save('canonical-handback.json',{owner:'PM04-2218',nodes:touchedNodes.map(n=>n.id),SSH_commands_finished:true,local_controller_browser_forwards_closed:true,bootstrap_or_service_stop_or_DB_copy_or_marker_mutation:false,Core_product_changes:'only original explicit Push, preserve receipts/current applied state for PM; no raw config rollback or historical zeroing',normal_product_accepted:false});
}
