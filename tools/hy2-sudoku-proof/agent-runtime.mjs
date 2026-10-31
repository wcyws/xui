// Bounded real-Agent intake. Reuses run.mjs service scripts and prepare.go's
// normal SSH/SFTP/Node setup; never consumes Acer/Willow or an expected file.
import assert from 'node:assert/strict';
import {mkdir, readFile, writeFile, readdir, open, stat, readlink} from 'node:fs/promises';
import {spawn, spawnSync} from 'node:child_process';
import {createServer} from 'node:net';
import {createSocket} from 'node:dgram';
import {createHash, randomUUID} from 'node:crypto';
import {resolve} from 'node:path';

const root = resolve(process.argv[2]);
assert.ok(root.startsWith(resolve('.local/hy2-sudoku-native') + '/'));
assert.ok(Buffer.byteLength(root + '/cm') < 108);
await mkdir(root, {mode: 0o700});
const ports = {ssh: 33421, controller: 33422, api: 33423, hy2: 33424};
const nodeID = 'root-agent-2212', clientID = 'root-agent-client-2212';
const core = resolve('.local/hy2-sudoku-native/deps/xray/xray');
const nodeRoot = root + '/node', active = nodeRoot + '/var/lib/xui/active.json';
const env = {PATH: root + '/service:/usr/local/go/bin:/usr/bin:/bin', HOME: process.env.HOME,
  GODEBUG: 'asyncpreemptoff=1', XUI_STATIC_SERVICE_ROOT: root + '/service',
  XUI_STATIC_UNIT: nodeRoot + '/etc/systemd/system/xray.service', XUI_STATIC_COMMAND_SOCKET: root + '/cm'};
const hash = b => createHash('sha256').update(b).digest('hex');
const save = (name, value) => writeFile(root + '/' + name + '.json', JSON.stringify(value, null, 2) + '\n', {mode: 0o600});
const children = [], native = [];
let server, failure, result, sequence = 0;
async function command(program, args, label, commandEnv = env) {
  const began = new Date().toISOString();
  const c = spawn(program, args, {env: commandEnv, detached: true, stdio: ['ignore', 'pipe', 'pipe']});
  children.push(c);
  let stdout = '', stderr = '';
  c.stdout.on('data', b => stdout += b); c.stderr.on('data', b => stderr += b);
  const end = await new Promise((ok, reject) => {c.once('error', reject); c.once('exit', (status, signal) => ok({status, signal}));});
  const value = {program, args, pid: c.pid, began, ended: new Date().toISOString(), ...end, stdout, stderr};
  await save(label, value); return value;
}
async function checked(program, args, label, commandEnv) {
  const r = await command(program, args, label, commandEnv); assert.equal(r.status, 0, label + ': ' + r.stderr); return r;
}
async function start(program, args, label) {
  const log = await open(root + '/' + label + '.log', 'a', 0o600);
  const c = spawn(program, args, {env, detached: true, stdio: ['ignore', log.fd, log.fd]}); await log.close();
  children.push(c); await save(label + '-start', {program, args, pid: c.pid, began: new Date().toISOString()}); return c;
}
async function stop(c) {
  if (c.exitCode !== null || c.signalCode !== null) return;
  const done = new Promise(ok => c.once('exit', ok)); process.kill(-c.pid, 'SIGTERM'); await done;
}
async function until(check) {
  for (let i = 0; i < 300; i++) {if (await check()) return; await new Promise(ok => setTimeout(ok, 100));}
  throw Error('readiness timeout');
}
async function portsFree() {
  for (const p of Object.values(ports)) await new Promise((ok, reject) => {const s = createServer(); s.once('error', reject); s.listen(p, '127.0.0.1', () => s.close(ok));});
  await new Promise((ok, reject) => {const s = createSocket('udp4'); s.once('error', reject); s.bind(ports.hy2, '127.0.0.1', () => s.close(ok));});
}
async function identity(label) {
  const pid = Number(await readFile(root + '/service/pid', 'utf8'));
  const raw = await readFile('/proc/' + pid + '/stat', 'utf8');
  const fields = raw.slice(raw.lastIndexOf(')') + 1).trim().split(/\s+/);
  const configured = await stat(core), actual = await stat('/proc/' + pid + '/exe');
  const value = {at: new Date().toISOString(), pid, state: fields[0], boot: pid + ':' + fields[19],
    exe: await readlink('/proc/' + pid + '/exe'), same_inode: configured.dev === actual.dev && configured.ino === actual.ino,
    argv: (await readFile('/proc/' + pid + '/cmdline')).toString().split('\0').filter(Boolean)};
  await save(label, value); return value;
}
async function http(path, method, body, label, status = 200) {
  const r = await fetch('http://127.0.0.1:' + ports.controller + '/api/v1' + path,
    {method, headers: {'Content-Type': 'application/json'}, body: body === undefined ? undefined : JSON.stringify(body)});
  const response = await r.json(); await save(label, {at: new Date().toISOString(), path, method, body, status: r.status, response});
  assert.equal(r.status, status, label); assert.equal(response.ok, true, label); return response.data;
}
const binds = ['-b', nodeRoot + '/etc/xui/agent:/etc/xui/agent', '-b', nodeRoot + '/etc/systemd/system:/etc/systemd/system'];
try {
  await portsFree();
  assert.equal(hash(await readFile('.local/hy2-sudoku-native/deps/xray.zip')), '8195d909f1109b8f3d99eefe401a3c451d7bf4af71f24d3815420f77e5dd2a40');
  const version = await checked(core, ['version'], 'core-version');
  assert.ok(version.stdout.includes('26.7.28') && version.stdout.includes('5ca6f4b'));
  await checked('/usr/bin/proot', ['--version'], 'proot-version');
  for (const [binary, pkg] of [['prepare', './tools/hy2-sudoku-proof/prepare.go'], ['xnode', './cmd/xnode'], ['xnode-agent', './cmd/xnode-agent']]) {
    await checked('/usr/local/go/bin/go', ['build', '-o', root + '/' + binary, pkg], 'build-' + binary, {...process.env, CGO_ENABLED: '0'});
  }
  // The normal executable requires its real embedded SPA even when this
  // intake uses only HTTP. Reuse run.mjs's private build/overlay unchanged.
  await checked('npm', ['--prefix', 'web', 'run', 'typecheck'], 'typecheck', process.env);
  const dist = root + '/spa/dist', Replace = {};
  await checked(process.execPath, [resolve('web/node_modules/vite/bin/vite.js'), 'build', resolve('web'), '--outDir', dist, '--emptyOutDir'], 'spa-build', process.env);
  async function assets(dir, relative = '') {
    for (const e of await readdir(dir, {withFileTypes: true})) {
      const path = relative + e.name;
      if (e.isDirectory()) await assets(resolve(dir, e.name), path + '/');
      else Replace[resolve('internal/controller/app/spa/dist', path)] = resolve(dir, e.name);
    }
  }
  await assets(dist); await save('overlay', {Replace});
  await checked('/usr/local/go/bin/go', ['build', '-overlay', root + '/overlay.json', '-o', root + '/controller', './cmd/xpanel-controller'], 'build-controller', {...process.env, CGO_ENABLED: '0'});
  const seed = {node_id: nodeID, node_alias: 'root Agent intake', ports,
    client: {id: clientID, name: 'root Agent intake', email: 'root-agent@display.test', vless_uuid: randomUUID(), hy2_auth: 'root-agent-local-auth', xray_user_stat_identity: 'root-agent@stat.test'},
    runtime_rule: {certificate_subject_x: 'root-agent.xui.test', policy: {client_enabled: true, client_quota_bytes: 1073741824, node_quota_bytes: 1073741824, node_usage_mode: 'sum_in_out'}},
    sources: {x: {inbounds: [{id: 'root-hy2'}]}}};
  await save('input', seed);
  await checked(root + '/prepare', ['init', root, root + '/input.json'], 'prepare-init');
  await checked(root + '/prepare', ['node-init', root, root + '/input.json'], 'prepare-node');
  for (const path of ['etc/xui/agent', 'etc/systemd/system']) await mkdir(nodeRoot + '/' + path, {recursive: true});
  await mkdir(root + '/service/native', {recursive: true});
  const cfg = {traffic_interval: '1s', state_db_path: nodeRoot + '/var/lib/xui/state.db', ipc_socket_path: root + '/s', core: {type: 'xray', api_address: '127.0.0.1:' + ports.api}};
  await writeFile(nodeRoot + '/etc/xui/agent/config.json', JSON.stringify(cfg), {mode: 0o600});
  await writeFile(active, JSON.stringify({outbounds: [{protocol: 'freedom', tag: 'prepared-direct'}]}));
  await save('service/loaded', ['/usr/bin/env', '-u', 'xray.location.confdir', '-u', 'XRAY_LOCATION_CONFDIR', '--', core, 'run', '-config', active]);
  const source = await readFile('tools/hy2-sudoku-proof/run.mjs', 'utf8'), scriptHashes = {};
  for (const [key, dir] of [['serviceScript', 'service/native'], ['proxyScript', 'service']]) {
    const marker = 'const ' + key + ' = `', begin = source.indexOf(marker) + marker.length, end = source.indexOf('`;', begin);
    assert.ok(begin >= marker.length && end > begin);
    let script = Function('apiPort', 'return `' + source.slice(begin, end) + '`')(ports.api);
    scriptHashes[key] = hash(script);
    if (key === 'proxyScript') {
      // Log only this secret-free command boundary. Original request and
      // stdout/stderr/status passthrough stay intact. Missing end is unknown.
      script = script.replace('import json,os,socket,sys', 'import json,os,socket,sys,time');
      script = script.replace("s=socket.socket(socket.AF_UNIX)", "trace=Path(os.environ['XUI_STATIC_SERVICE_ROOT'])/'proxy-events.jsonl'\nbegan=time.time_ns()\ndef record(event,**extra):\n with trace.open('a') as f: f.write(json.dumps(dict(event=event,pid=os.getpid(),ppid=os.getppid(),name=Path(sys.argv[0]).name,args=sys.argv[1:],began_ns=began,at_ns=time.time_ns(),**extra))+'\\n')\nrecord('begin')\ns=socket.socket(socket.AF_UNIX)");
      script = script.replace("r=json.loads(data);sys.stdout.write", "r=json.loads(data);record('response',response=r);sys.stdout.write");
      scriptHashes.proxyWithCapture = hash(script);
    }
    for (const name of ['systemctl', 'busctl']) await writeFile(root + '/' + dir + '/' + name, script, {mode: 0o700});
  }
  await save('source', {head: spawnSync('git', ['rev-parse', 'HEAD'], {encoding: 'utf8'}).stdout.trim(), run_sha256: hash(source), scriptHashes, cfg, env, core_sha256: hash(await readFile(core))});
  server = createServer(socket => {
    let data = ''; socket.on('data', b => data += b); socket.on('end', () => {
      const [name, args] = JSON.parse(data); assert.ok(['systemctl', 'busctl'].includes(name));
      const began = new Date().toISOString(), r = spawnSync(root + '/service/native/' + name, args, {env, encoding: 'utf8'});
      const value = {sequence: ++sequence, began, ended: new Date().toISOString(), name, args, pid: r.pid, status: r.status, signal: r.signal, stdout: r.stdout, stderr: r.stderr};
      native.push(value); socket.end(JSON.stringify({status: r.status ?? 1, stdout: r.stdout, stderr: r.stderr}));
    });
  });
  await new Promise(ok => server.listen(root + '/cm', ok));
  await start('/usr/bin/proot', [...binds, root + '/xnode-agent'], 'agent');
  await until(async () => stat(root + '/s').then(() => true, () => false));
  await start(root + '/prepare', ['ssh', root, root + '/input.json'], 'ssh');
  await until(async () => stat(root + '/ssh-ready').then(() => true, () => false));
  await start(root + '/controller', ['-config', root + '/controller.json'], 'controller');
  await until(async () => fetch('http://127.0.0.1:' + ports.controller + '/api/v1/clients').then(r => r.status === 200, () => false));
  assert.ok(!/SIGSEGV|segmentation fault|ptrace/.test(await readFile(root + '/agent.log', 'utf8')), 'Agent execution precondition failed');
  const document = {inbounds: [{id: 'root-hy2', tag: 'root-hy2', protocol: 'hysteria2', listen: '127.0.0.1', port: ports.hy2, default_outbound_id: 'out', protocol_config: {version: 2},
    transport: {Kind: 'hysteria', Hysteria: {Version: 2}}, security: {Kind: 'tls', TLS: {Certificates: [{certificateFile: nodeRoot + '/var/lib/xui/proof-server.crt', keyFile: nodeRoot + '/var/lib/xui/proof-server.key'}]}},
    final_mask: {udp: [{type: 'sudoku', settings: {password: 'root-agent-mask', ascii: 'prefer_entropy', customTables: ['xpxpvvvv'], paddingMin: 1, paddingMax: 3}}]}}],
    outbounds: [{id: 'out', tag: 'out', protocol: 'freedom'}], core: {core_type: 'xray', target_version: '26.7.28', api_address: cfg.core.api_address}, raw_patch: {present: true, value: {log: {loglevel: 'warning'}}}};
  await http('/nodes/' + nodeID + '/draft', 'PATCH', document, 'save-local-config');
  const task = await http('/nodes/' + nodeID + '/push', 'POST', {}, 'push', 202);
  let applied;
  await until(async () => {applied = await http('/tasks/' + task.id, 'GET', undefined, 'task-current'); return ['succeeded', 'failed'].includes(applied.status);});
  assert.equal(applied.status, 'succeeded'); assert.equal(applied.phase, 'applied');
  await save('task-final', applied);
  const before = await identity('core-before'); assert.ok(before.same_inode);
  const prelude = await readFile(root + '/agent.log', 'utf8');
  const observations = [];
  // Two normal read RPCs may overlap the real one-second collector; six
  // intervals are one bounded intake, with no stress/retry or forced recovery.
  for (let i = 0; i < 6; i++) {
    const reads = await Promise.all([
      command('/usr/bin/proot', [...binds, root + '/xnode', 'snapshot', '--json'], 'snapshot-' + i),
      command('/usr/bin/proot', [...binds, root + '/xnode', 'agent', 'health', '--json'], 'health-' + i),
    ]);
    const snapshot = reads[0].status === 0 ? JSON.parse(reads[0].stdout).data : null;
    const confirmation = snapshot?.runtime_confirmation;
    observations.push({i, core: await identity('core-' + i), confirmation,
      reads: reads.map(r => ({pid: r.pid, began: r.began, ended: r.ended, status: r.status, signal: r.signal}))});
    if (reads.some(r => r.status !== 0) || confirmation?.error || confirmation?.value?.confirmed !== true) break;
    await new Promise(ok => setTimeout(ok, 1000));
  }
  const after = await identity('core-after'), log = await readFile(root + '/agent.log', 'utf8');
  const starts = (await readFile(root + '/service/core.log', 'utf8')).split('\n').filter(l => l.includes('core: Xray') && l.includes('started')).length;
  result = {before, after, observations, core_starts: starts, pre_apply_log_bytes: Buffer.byteLength(prelude),
    execution_errors_anytime: log.split('\n').filter(l => /SIGSEGV|segmentation fault|ptrace/.test(l)),
    agent_errors: log.slice(prelude.length).split('\n').filter(l => /SIGSEGV|segmentation fault|ptrace|NODE_TRAFFIC_UNAVAILABLE|ERROR NODE_TRAFFIC_CYCLE/.test(l)),
    product_or_willow_proof: false, forced_recovery: false};
  await save('agent-runtime-result', result);
  assert.equal(before.boot, after.boot); assert.equal(starts, 1);
  assert.equal(result.agent_errors.length, 0);
  assert.equal(result.execution_errors_anytime.length, 0);
  assert.ok(observations.every(o => o.reads.every(r => r.status === 0)));
  assert.ok(observations.every(o => !o.confirmation.error && o.confirmation.value.confirmed === true), 'real Agent window is unconfirmed');
} catch (error) {
  failure = String(error.stack ?? error); await save('failure', {error: failure});
} finally {
  // Stop only our newly spawned processes, preserving all original artifacts.
  for (const c of [...children].reverse()) await stop(c);
  const pid = await readFile(root + '/service/pid', 'utf8').then(Number, e => {if (e.code === 'ENOENT') return 0; throw e;});
  if (pid) await checked(root + '/service/native/systemctl', ['stop', 'xray.service'], 'cleanup-core');
  if (server) await new Promise(ok => server.close(ok));
  await writeFile(root + '/native-commands.jsonl', native.map(c => JSON.stringify(c)).join('\n') + '\n');
  const state = pid ? await readFile('/proc/' + pid + '/stat', 'utf8').then(b => b.split(') ')[1].split(' ')[0], e => {if (e.code === 'ENOENT') return 'absent'; throw e;}) : 'not-started';
  await portsFree();
  await save('cleanup', {pid, state, children: children.map(c => ({pid: c.pid, exit: c.exitCode, signal: c.signalCode})), ports_released: ports, command_server_closed: true});
}
console.log(JSON.stringify({root, failed: Boolean(failure), core_starts: result?.core_starts, agent_errors: result?.agent_errors}));
if (failure) process.exitCode = 1;
