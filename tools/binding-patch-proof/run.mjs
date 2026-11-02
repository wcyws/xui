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
const remote = input.remote_root, node = input.nodes[0], otherNode = input.nodes[1], client = input.clients[0];
assert.match(remote,/^\/opt\/xui-binding-patch-2218\/(worker|pm)(\/[^/]+)?$/);
const proof=input.proof;
const branches = n => ['raw','hy2'].filter(branch => n.draft.inbounds.some(inbound =>
  branch==='raw' ? inbound.protocol==='vless' && inbound.transport.Kind==='raw' : inbound.protocol==='hysteria2'));
const rawNodes=input.nodes.map((n,index)=>({n,index})).filter(({n})=>branches(n).includes('raw'));
const forwardPorts=rawNodes.map(({index})=>proof.raw_forward_ports[index]);
assert.ok(proof); assert.equal(proof.control_unit,`xui-binding-patch-${proof.owner}-control.service`);
assert.ok(remote.startsWith(`/opt/xui-binding-patch-2218/${proof.owner}`));
const markerURL = `http://${node.host}:${proof.marker_port}/worker-proof`;
const sshArgs = ['-n', '--', 'ssh', '-i', '/root/.ssh/id_ed25519_ugnas', '-o', 'BatchMode=yes', '-o', 'ConnectTimeout=15',
  '-o', 'StrictHostKeyChecking=yes', '-o', 'HostKeyAlgorithms=ecdsa-sha2-nistp256', '-o',
  'UserKnownHostsFile=/work/xui/.worktrees/pm15-hy2-sudoku-native-2211/.local/hy2-sudoku-native/pm/final3334-closeout/owner-known-hosts', 'root@154.36.144.141'];
const quote = s => "'" + s.replaceAll("'", "'\\''") + "'";
const save = (name, value) => writeFile(resolve(root, name), typeof value === 'string' || Buffer.isBuffer(value) ? value : JSON.stringify(value, null, 2), { mode: 0o600 });
const sleep = ms => new Promise(resolve => setTimeout(resolve, ms));
const beforeCutoff = () => { if (Date.now() >= Date.parse('2026-11-01T16:00:00Z')) throw new Error('source/run cutoff reached'); };
async function ssh(command, options = {}) {
  const result = await exec('sudo', [...sshArgs, command], { maxBuffer: 80 * 1024 * 1024, ...options });
  return result.stdout;
}
async function upload(local, destination) {
  const bytes = await readFile(local);
  await new Promise((resolve, reject) => {
    const child = spawn('sudo', [...sshArgs, `cat > ${quote(destination)}`], { stdio: ['pipe', 'ignore', 'pipe'] });
    let stderr = ''; child.stderr.on('data', data => stderr += data);
    child.on('error', reject); child.on('exit', code => code === 0 ? resolve() : reject(new Error(`upload failed ${code}: ${stderr}`)));
    child.stdin.end(bytes);
  });
}
const base = `http://127.0.0.1:${input.controller_port}`;
let controller, browser, page, tunnel, touched = false, guardUnit = false, inboxMounted = false, markerPID;
const events = [], actions = [];
let generation = 1, remoteStartedAt;
let firstCollectorWindow;
function firstCollectorError(journal) {
  return journal.split('\n').find(line => /\bERROR NODE_TRAFFIC_CYCLE\b/.test(line));
}
async function checkFirstCollectorError(phase) {
  if (!firstCollectorWindow) return;
  const command = `journalctl -u xnode-agent.service --after-cursor ${quote(firstCollectorWindow.cursor)} --no-pager -o short-iso-precise`;
  const journal = await ssh(command);
  await save('first-collector-window-journal.txt',journal);
  const error = firstCollectorError(journal);
  if (error) {
    await save('first-collector-error.json',{phase,cursor:firstCollectorWindow.cursor,first_cycle_error:error,journal_source:command,complete_journal:journal});
    throw new Error('first normal collector error: '+error);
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
async function compare(beforeName,afterName,operation) {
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
        for(let i=0;i<row.length;i++) if(original.columns[i]!=='last_applied_revision'||row[0]!==node.id) assert.deepEqual([match[i],current.storage_types[current.rows.indexOf(match)][i]],[row[i],original.storage_types[original.rows.indexOf(row)][i]]);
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
async function push(name) {
  beforeCutoff();
  if (name==='initial') {
    const cursorOutput=await ssh('journalctl -u xnode-agent.service -n 0 --show-cursor --no-pager');
    const match=cursorOutput.match(/^-- cursor: (.+)$/m); assert.ok(match,'first collector window requires the real journal cursor');
    firstCollectorWindow={cursor:match[1]};
    await save('first-collector-window-start.json',{boundary:'first explicit Push through first target P0 connections',cursor:match[1],original_output:cursorOutput});
  }
  await snapshot(name+'-before-push');
  await page.goto(base + '/deployments');
  await page.locator('#deployment-node').selectOption(node.id);
  const accepted = page.waitForResponse(r => r.url().endsWith(`/nodes/${node.id}/push`) && r.request().method() === 'POST');
  await page.getByRole('button', { name: 'Push saved configuration', exact: true }).click();
  const response = await accepted, wire = await response.json();
  await save(`${name}-push-accepted.json`, { status: response.status(), body: wire });
  assert.equal(response.status(), 202); assert.equal(wire.ok, true); assert.equal(wire.data.status, 'queued');
  let task;
  for (let i=0;i<180;i++) { const r=await api(`/api/v1/tasks/${wire.data.id}`, 'GET', undefined, `${name}-task-${i}`); task=r.body.data; await checkFirstCollectorError(name+'-task-'+i); if (['succeeded','failed'].includes(task.status)) break; await sleep(500); }
  assert.equal(task.status, 'succeeded'); assert.equal(task.phase, 'applied');
  assert.equal(task.payload.outcome, 'applied'); assert.ok(task.payload.receipt);
  const view = await api(`/api/v1/nodes/${node.id}/draft`, 'GET', undefined, name + '-applied');
  assert.equal(view.body.data.draft.last_applied_revision, task.payload.revision_id);
  await save(`${name}-native-snapshot.json`, await ssh('/usr/local/bin/xnode snapshot --json'));
  await snapshot(name+'-after-push'); await compare(name+'-before-push',name+'-after-push','push');
  actions.push({ action: 'explicit_push', name, task: task.id, revision: task.payload.revision_id });
}
async function patch(name, field) {
  beforeCutoff(); if(new URL(page.url()).pathname!=='/clients') await clientsPage(); await snapshot(name + '-before-save');
  const first = await binding(), offset = events.length;
  if (field === 'enabled') await page.getByLabel('Patch Binding enabled', { exact: true }).selectOption(String(expected[name].enabled));
  else {
    const pending = page.getByLabel('Pending Binding inbounds', { exact: true });
    while (await pending.locator('li').count()) await page.getByLabel('Remove Binding inbound entry 1', { exact: true }).click();
    for (const id of expected[name].inbound_ids) await page.getByLabel(`Patch inbound ${id}`, { exact: true }).check();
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
try {
  beforeCutoff();
  await exec(resolve(bins,'prepare'),['-mode','node-history-material','-root',root,'-input',resolve(inputArg)]);
  await snapshot('prepared');
  remoteStartedAt=(await ssh('date -u +"%Y-%m-%d %H:%M:%S UTC"')).trim();
  const canonical = ['/usr/local/bin/xnode','/usr/local/bin/xnode-agent','/etc/xui/agent/config.json','/etc/xui/core/config.json','/etc/systemd/system/xray.service','/etc/systemd/system/xnode-agent.service','/opt/xui/cores/xray/26.7.28/xray'];
  const unitCommand='systemctl show xnode-agent.service xray.service -p ActiveState -p MainPID -p FragmentPath -p DropInPaths -p UnitFileState';
  const mountCommand='stat -c "%n %F %a %u:%g %s %i" /var/lib/xui/inbox; findmnt -rn -T /var/lib/xui/inbox -o TARGET,SOURCE,FSTYPE,OPTIONS';
  await save('canonical-before.sha256',await ssh('sha256sum '+canonical.map(quote).join(' ')));
  await save('units-before.txt',await ssh(unitCommand)); await save('mount-before.txt',await ssh(mountCommand));
  const ports=[...input.nodes.flatMap(n=>[...branches(n).map(branch=>branch==='raw'?n.raw_port:n.hy2_port),n.api_port]),proof.marker_port];
  const fresh=await ssh(unitCommand+'; ss -lntup | awk "NR==1 || /:('+ports.join('|')+') /"; ps -p 602,608,637 -o pid,comm');
  await save('remote-fresh-before.txt',fresh);
  assert.equal((fresh.match(/ActiveState=inactive/g)||[]).length,2); assert.equal((fresh.match(/MainPID=0/g)||[]).length,2);
  assert.doesNotMatch(fresh,/LISTEN|UNCONN/);
  await ssh('test -d /var/lib/xui/inbox && ! mountpoint -q /var/lib/xui/inbox');
  // Refuse reuse of this worker root. All before-images remain here afterwards.
  await ssh(`test ! -e ${quote(remote)} && mkdir -p -m 700 ${quote(remote+'/before')} && tar -cpf ${quote(remote+'/before/canonical.tar')} ${canonical.map(quote).join(' ')}`);
  touched = true;
  await ssh(`mkdir -p -m 700 ${quote(remote+'/bin')} ${quote(remote+'/tls')} ${quote(remote+'/inbox')}; mount --bind ${quote(remote+'/inbox')} /var/lib/xui/inbox`); inboxMounted=true;
  await upload(resolve(bins,'xnode'),remote+'/bin/xnode'); await upload(resolve(bins,'xnode-agent'),remote+'/bin/xnode-agent');
  await upload(resolve(bins,'prepare'),remote+'/bin/prepare');
  await upload(resolve(root,'core-install-plan.json'),remote+'/core-install-plan.json');
  await ssh(`chmod 755 ${quote(remote+'/bin/xnode')} ${quote(remote+'/bin/xnode-agent')} ${quote(remote+'/bin/prepare')}; ${quote(remote+'/bin/xnode')} init -node-id ${quote(node.id)} -root ${quote(remote+'/layout')} -state-db ${quote(remote+'/node.db')} -agent-binary ${quote(remote+'/bin/xnode-agent')} -service-user root -core-type xray -api-address 127.0.0.1:${node.api_port} -json > ${quote(remote+'/init-receipt.json')}`);
  await save('node-init-receipt.json',await ssh(`cat ${quote(remote+'/init-receipt.json')}`));
  await upload(resolve(root,'node-history-seed.py'),remote+'/node-history-seed.py');
  await save('node-history-preparation-receipt.json',await ssh(`python3 ${quote(remote+'/node-history-seed.py')} ${quote(remote+'/node.db')}`));
  await ssh(`cp ${quote(remote+'/bin/xnode')} /usr/local/bin/xnode; cp ${quote(remote+'/layout/etc/xui/agent/config.json')} /etc/xui/agent/config.json; cp ${quote(remote+'/layout/etc/systemd/system/xnode-agent.service')} /etc/systemd/system/xnode-agent.service; systemctl daemon-reload; systemctl start xnode-agent.service`);
  await save('core-install-receipt.json',await ssh(`/usr/local/bin/xnode core install --json < ${quote(remote+'/core-install-plan.json')}`));
  await ssh(`${quote(remote+'/bin/prepare')} -mode bind-core -root ${quote(remote)} -core-binary /opt/xui/cores/xray/26.7.28/xray -core-config /etc/xui/core/config.json`);
  await save('bound-core-unit.txt',await ssh('systemctl show xray.service -p ActiveState -p MainPID -p FragmentPath -p DropInPaths -p UnitFileState'));
  assert.ok(input.tls_certificate_file.startsWith(remote+'/')); assert.ok(input.tls_key_file.startsWith(remote+'/'));
  await ssh(`cp /opt/xui/cores/xray/26.7.28/xray ${quote(remote+'/bin/official-xray')}; openssl req -x509 -newkey rsa:2048 -nodes -days 2 -subj /CN=${quote(input.tls_server_name)} -keyout ${quote(input.tls_key_file)} -out ${quote(input.tls_certificate_file)} >/dev/null 2>&1; chmod 600 ${quote(input.tls_key_file)}`);
  await save('official-xray',await ssh(`cat ${quote(remote+'/bin/official-xray')}`,{encoding:'buffer'})); await chmod(resolve(root,'official-xray'),0o755);
  assert.equal(createHash('sha256').update(await readFile(resolve(root,'official-xray'))).digest('hex'),'64d46afb80adea1bf97a0d467e83f4a9ac1ebd0995891e84bca3f1a1d1affb1d');
  const pin=(await ssh(`openssl x509 -in ${quote(input.tls_certificate_file)} -outform DER | sha256sum`)).split(' ')[0]; await save('tls-leaf-pin.txt',pin);
  await startController(1); await openBrowser(1);
  for (const n of input.nodes) {
    const trust = await api(`/api/v1/nodes/${n.id}/test-ssh`, 'POST', undefined, n.id + '-fresh-ssh');
    assert.equal(trust.status,200); assert.equal(trust.body.ok,true);
    const observedFile=resolve(root,n.id+'-observed-trust.json');
    await exec(resolve(bins,'prepare'),['-mode','trust-read','-root',root,'-node',n.id,'-output',observedFile]);
    const observed=JSON.parse(await readFile(observedFile));
    const confirmed=await api(`/api/v1/nodes/${n.id}/ssh-host-key/confirm`,'POST',observed,n.id+'-explicit-trust-confirm');
    assert.equal(confirmed.status,200); assert.equal(confirmed.body.data.trusted.confirmed,true);
    const draft = JSON.parse(await readFile(resolve(root,n.id+'-draft.json')));
    const r = await api(`/api/v1/nodes/${n.id}/draft`, 'PATCH',draft,n.id+'-setup-draft'); assert.equal(r.status,200);
  }
  const initial = await compile('initial'); const other = await compile('other-node-initial',otherNode);
  await upload(resolve(root,'other-node-initial-full-config.json'),remote+'/other-node-config.json');
  const unit='[Unit]\nDescription=Binding proof explicit other-Node Core control\n[Service]\nExecStart='+remote+'/bin/official-xray run -config '+remote+'/other-node-config.json\n[Install]\nWantedBy=multi-user.target\n';
  await save('other-node-control.service',unit); await upload(resolve(root,'other-node-control.service'),remote+'/other-node-control.service');
  await ssh(`test ! -e /etc/systemd/system/${proof.control_unit} && cp ${quote(remote+'/other-node-control.service')} /etc/systemd/system/${proof.control_unit}; systemctl daemon-reload`); guardUnit=true;
  await ssh(`systemctl start ${proof.control_unit}`);
  await save('other-node-control-setup.json',{source:'explicit native official Core control from original full Compile; no Agent/Push or current management readiness claim',node:otherNode.id});
  const marker='from http.server import BaseHTTPRequestHandler, HTTPServer\nclass Handler(BaseHTTPRequestHandler):\n def do_GET(self):\n  b='+JSON.stringify(proof.marker_body)+'.encode(); self.send_response(200); self.send_header("Content-Length",str(len(b))); self.end_headers(); self.wfile.write(b)\nHTTPServer(("0.0.0.0",'+proof.marker_port+'),Handler).serve_forever()\n';
  await save('marker.py',marker); await upload(resolve(root,'marker.py'),remote+'/marker.py');
  markerPID=(await ssh(`nohup python3 ${quote(remote+'/marker.py')} > ${quote(remote+'/marker.log')} 2>&1 < /dev/null & echo $!`)).trim(); await save('marker-pid.txt',markerPID);
  const forwardArgs=rawNodes.flatMap(({n,index})=>['-L',`127.0.0.1:${proof.raw_forward_ports[index]}:127.0.0.1:${n.raw_port}`]);
  const fs=await import('node:fs'),tunnelLog=fs.openSync(resolve(root,'raw-ssh-forward.log'),'wx',0o600);
  tunnel=spawn('sudo',[...sshArgs.slice(0,-1),'-o','ExitOnForwardFailure=yes',...forwardArgs,'-N',sshArgs.at(-1)],{stdio:['ignore',tunnelLog,tunnelLog]});fs.closeSync(tunnelLog);
  for(const port of forwardPorts) {
    let listening=false;
    for(let i=0;i<50&&!listening;i++) { assert.equal(tunnel.exitCode,null); listening=await new Promise(resolve=>{const socket=net.connect(port,'127.0.0.1',()=>{socket.destroy();resolve(true)});socket.once('error',()=>resolve(false))}); if(!listening) await sleep(100); }
    assert.ok(listening,'original SSH forward did not listen');
  }
  await save('raw-forward-setup.json',{source:'original authenticated SSH TCP forwarding to actual RAW/None Core listeners; no public plaintext VLESS claim',pid:tunnel.pid,ports:forwardPorts,argv:['sudo',...sshArgs.slice(0,-1),'-o','ExitOnForwardFailure=yes',...forwardArgs,'-N',sshArgs.at(-1)]});
  const direct = await ssh(`curl --fail --silent --show-error --max-time 8 --noproxy '*' --write-out '\\n%{http_code}' ${quote(markerURL)}`);
  await save('marker-direct-control.txt',direct.slice(0,-4));
  await save('marker-direct-control.json',{url:markerURL,noproxy:'*',http_status:direct.slice(-3),stdout:direct.slice(0,-4)});
  assert.equal(direct.slice(-3),'200'); assert.equal(direct.slice(0,-4),proof.marker_body);
  await connections('initial',pin,[otherNode]);
  await push('initial'); await connections('initial',pin,[node]);
  await checkFirstCollectorError('initial-P0-window-end'); firstCollectorWindow=undefined;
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
  await clientsPage(); await snapshot('repair-before-save');
  await page.getByLabel('Remove Binding inbound entry 2',{exact:true}).click();
  const repairResponse=page.waitForResponse(r=>r.url().endsWith(`/nodes/${node.id}/clients/${client.id}`)&&r.request().method()==='PATCH');
  await page.getByRole('button',{name:'Save Binding inbounds',exact:true}).click(); assert.equal((await repairResponse).status(),200);
  await page.getByText('Central Binding saved; this change has not been Pushed.',{exact:true}).waitFor();
  const repaired=await binding(); assert.equal(repaired.enabled,false); assert.deepEqual(repaired.inbound_ids,expected.repair.inbound_ids); await snapshot('repair-after-save'); await compare('repair-before-save','repair-after-save','save'); await save('repair-binding.json',repaired); await reopenBinding('repair',repaired); await compile('repair');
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
  await save('result.json',{workflow_complete:true,completed:false,background_verified:false,actions,other_node_management:'unknown: only one canonical Agent; native official Core control proved separately',original_compile_fields:Object.keys(initial)});
} catch(error) {
  await save('failure.json',{message:error.message,stack:error.stack,code:error.code,stdout:error.stdout,stderr:error.stderr,actions});
  if(touched) {
    try {
      await save('original-provider-failure-window.txt',await ssh(`journalctl -u xray.service -u xnode-agent.service -u ${proof.control_unit} --since ${quote(remoteStartedAt)} --no-pager; ss -lntup; ${markerPID ? 'cat '+quote(remote+'/marker.log') : 'true'}`));
      await save('failure-native-snapshot.json',await ssh('/usr/local/bin/xnode snapshot --json'));
    } catch(diagnosticError) { await save('diagnostic-error.json',{message:diagnosticError.message,code:diagnosticError.code,stderr:diagnosticError.stderr}); }
  }
  throw error;
} finally {
  await save('browser-requests.json',events); await save('actions.json',actions);
  if(browser) await browser.close(); await stopController();
  if(tunnel&&tunnel.exitCode===null) { const stopped=new Promise(resolve=>tunnel.once('exit',resolve)); tunnel.kill('SIGTERM'); await stopped; await save('raw-forward-closed.json',{pid:tunnel.pid,exit_code:tunnel.exitCode,signal:tunnel.signalCode,ports:forwardPorts}); }
  if(touched) {
    if(markerPID && /^\d+$/.test(markerPID)) await ssh(`kill ${markerPID}`);
    if(guardUnit) await ssh(`systemctl stop ${proof.control_unit}; mv /etc/systemd/system/${proof.control_unit} `+quote(remote+'/used-control-unit.service'));
    await ssh(`systemctl stop xnode-agent.service xray.service; tar -xpf ${quote(remote+'/before/canonical.tar')} -C /; systemctl daemon-reload`);
    if(inboxMounted) await ssh('umount /var/lib/xui/inbox');
    const afterHashes=await ssh('sha256sum '+['/usr/local/bin/xnode','/usr/local/bin/xnode-agent','/etc/xui/agent/config.json','/etc/xui/core/config.json','/etc/systemd/system/xray.service','/etc/systemd/system/xnode-agent.service','/opt/xui/cores/xray/26.7.28/xray'].map(quote).join(' '));
    await save('canonical-after.sha256',afterHashes); assert.equal(afterHashes,await readFile(resolve(root,'canonical-before.sha256'),'utf8'));
    const afterUnits=await ssh('systemctl show xnode-agent.service xray.service -p ActiveState -p MainPID -p FragmentPath -p DropInPaths -p UnitFileState'); await save('units-after.txt',afterUnits); assert.equal(afterUnits,await readFile(resolve(root,'units-before.txt'),'utf8'));
    const afterMount=await ssh('stat -c "%n %F %a %u:%g %s %i" /var/lib/xui/inbox; findmnt -rn -T /var/lib/xui/inbox -o TARGET,SOURCE,FSTYPE,OPTIONS'); await save('mount-after.txt',afterMount); assert.equal(afterMount,await readFile(resolve(root,'mount-before.txt'),'utf8'));
    await save('remote-restored.txt',await ssh('systemctl show xnode-agent.service xray.service -p ActiveState -p MainPID; sha256sum /usr/local/bin/xnode /usr/local/bin/xnode-agent /etc/xui/agent/config.json /etc/xui/core/config.json /etc/systemd/system/xray.service /etc/systemd/system/xnode-agent.service; ps -p 602,608,637 -o pid,comm'));
  }
}
