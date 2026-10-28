import assert from 'node:assert/strict';
import {createHash} from 'node:crypto';
import {mkdir, readFile, writeFile, readlink, stat} from 'node:fs/promises';
import {createServer} from 'node:net';
import {spawn, spawnSync} from 'node:child_process';
import {resolve} from 'node:path';

// A bounded running-process counterexample, independent of all product fixtures.
const root = resolve(process.argv[2]), apiPort = 33423;
assert.ok(root.startsWith(resolve('.local/hy2-sudoku-native') + '/'));
assert.ok(Buffer.byteLength(root + '/cm') < 108);
await mkdir(root, {mode: 0o700});
const hash = b => createHash('sha256').update(b).digest('hex');
const save = (name, value) => writeFile(root + '/' + name + '.json', JSON.stringify(value, null, 2) + '\n');
const core = resolve('.local/hy2-sudoku-native/deps/xray/xray'), active = root + '/active.json';
const env = {PATH: root + '/service:/usr/local/go/bin:/usr/bin:/bin', GODEBUG: 'asyncpreemptoff=1',
  XUI_STATIC_SERVICE_ROOT: root + '/service', XUI_STATIC_UNIT: root + '/node/etc/systemd/system/xray.service', XUI_STATIC_COMMAND_SOCKET: root + '/cm'};
const commands = [];
let server, corePID = 0, result, failure;

async function command(program, args, label, commandEnv = env) {
  const began = new Date().toISOString();
  const child = spawn(program, args, {env: commandEnv, detached: true, stdio: ['ignore', 'pipe', 'pipe']});
  let stdout = '', stderr = '';
  child.stdout.on('data', b => stdout += b); child.stderr.on('data', b => stderr += b);
  const end = await new Promise((ok, reject) => {child.once('error', reject); child.once('exit', (exit, signal) => ok({exit, signal}));});
  const record = {program, args, pid: child.pid, began, ended: new Date().toISOString(), ...end, stdout, stderr};
  await save(label, record);
  return record;
}
async function portFree() {
  await new Promise((ok, reject) => {const s = createServer(); s.once('error', reject); s.listen(apiPort, '127.0.0.1', () => s.close(ok));});
}
async function identity(label) {
  const base = '/proc/' + corePID, raw = await readFile(base + '/stat', 'utf8');
  const fields = raw.slice(raw.lastIndexOf(')') + 1).trim().split(/\s+/);
  const cmdline = await readFile(base + '/cmdline'), environ = await readFile(base + '/environ');
  const wanted = await stat(core), actual = await stat(base + '/exe');
  const value = {pid: corePID, state: fields[0], boot_id: corePID + ':' + fields[19], exe: await readlink(base + '/exe'),
    same_binary_inode: wanted.dev === actual.dev && wanted.ino === actual.ino,
    argv: cmdline.toString().split('\0').filter(Boolean), environ: environ.toString().split('\0').filter(Boolean)};
  // This Core receives only the explicit, secret-free env above.
  await writeFile(root + '/' + label + '-cmdline.raw', cmdline);
  await writeFile(root + '/' + label + '-environ.raw', environ);
  await writeFile(root + '/' + label + '-stat.raw', raw);
  await save(label, value); return value;
}

try {
  await portFree();
  assert.equal(hash(await readFile('.local/hy2-sudoku-native/deps/xray.zip')), '8195d909f1109b8f3d99eefe401a3c451d7bf4af71f24d3815420f77e5dd2a40');
  for (const path of ['service/native', 'node/etc/xui/agent', 'node/etc/systemd/system']) await mkdir(root + '/' + path, {recursive: true});
  const version = await command(core, ['version'], 'core-version');
  assert.equal(version.exit, 0); assert.ok(version.stdout.includes('Xray 26.7.28') && version.stdout.includes('5ca6f4b'));
  assert.equal((await command('/usr/bin/proot', ['--version'], 'proot-version')).exit, 0);
  const source = await readFile('tools/hy2-sudoku-proof/run.mjs', 'utf8');
  const scriptHashes = {};
  for (const [key, directory] of [['serviceScript', 'service/native'], ['proxyScript', 'service']]) {
    const marker = 'const ' + key + ' = `', begin = source.indexOf(marker) + marker.length, end = source.indexOf('`;', begin);
    assert.ok(begin >= marker.length && end > begin);
    let script = Function('apiPort', 'return `' + source.slice(begin, end) + '`')(apiPort);
    scriptHashes[key] = hash(script);
    if (key === 'proxyScript') {
      // Capture the original IPC response before its unchanged stdout/stderr/
      // exit passthrough. Actual exec failure remains in the production caller.
      const passthrough = "r=json.loads(data);sys.stdout.write(r['stdout']);sys.stderr.write(r['stderr']);sys.exit(r['status'])";
      assert.ok(script.includes(passthrough));
      script = script.replace(passthrough, "r=json.loads(data)\nwith (Path(os.environ['XUI_STATIC_SERVICE_ROOT'])/'proxy-results.jsonl').open('a') as f: f.write(json.dumps({'pid':os.getpid(),'name':Path(sys.argv[0]).name,'args':sys.argv[1:],'response':r})+'\\n')\nsys.stdout.write(r['stdout']);sys.stderr.write(r['stderr']);sys.exit(r['status'])");
      scriptHashes.proxyWithResponseCapture = hash(script);
    }
    for (const name of ['systemctl', 'busctl']) await writeFile(root + '/' + directory + '/' + name, script, {mode: 0o700});
  }
  await save('source', {head: spawnSync('git', ['rev-parse', 'HEAD'], {encoding: 'utf8'}).stdout.trim(),
    run_mjs_sha256: hash(source), scriptHashes, core_sha256: hash(await readFile(core)), env, apiPort});
  await writeFile(active, JSON.stringify({log: {loglevel: 'warning'}, inbounds: [{listen: '127.0.0.1', port: apiPort, protocol: 'socks', settings: {auth: 'noauth', udp: false}}], outbounds: [{protocol: 'freedom', tag: 'runtime-direct'}]}, null, 2) + '\n');
  assert.equal((await command(core, ['run', '-test', '-config', active], 'core-config-test')).exit, 0);
  await writeFile(root + '/service/loaded.json', JSON.stringify(['/usr/bin/env', '-u', 'xray.location.confdir', '-u', 'XRAY_LOCATION_CONFDIR', '--', core, 'run', '-config', active]));
  await writeFile(root + '/service/pid', '0');
  server = createServer(socket => {
    let data = ''; socket.on('data', chunk => data += chunk);
    socket.on('end', () => {
      const [name, args] = JSON.parse(data); assert.ok(['systemctl', 'busctl'].includes(name));
      const began = new Date().toISOString(), r = spawnSync(root + '/service/native/' + name, args, {env, encoding: 'utf8'});
      const record = {began, ended: new Date().toISOString(), name, args, pid: r.pid, status: r.status, signal: r.signal, stdout: r.stdout, stderr: r.stderr};
      commands.push(record);
      socket.end(JSON.stringify({status: r.status ?? 1, stdout: r.stdout, stderr: r.stderr}));
    });
  });
  await new Promise(ok => server.listen(root + '/cm', ok));
  assert.equal((await command(root + '/service/systemctl', ['start', 'xray.service'], 'start-proxy')).exit, 0);
  corePID = Number(await readFile(root + '/service/pid', 'utf8')); assert.ok(corePID > 0);
  const before = await identity('core-before');
  assert.ok(before.same_binary_inode); assert.deepEqual(before.argv, [core, 'run', '-config', active]);
  const build = await command('/usr/local/go/bin/go', ['build', '-o', root + '/probe', './tools/hy2-sudoku-proof/runtime-probe'], 'probe-build', {...process.env, CGO_ENABLED: '0'});
  assert.equal(build.exit, 0);
  const args = [core, active, before.boot_id];
  const proot = await command('/usr/bin/proot', ['-b', root + '/node/etc/xui/agent:/etc/xui/agent', '-b', root + '/node/etc/systemd/system:/etc/systemd/system', root + '/probe', ...args], 'proot-read');
  const middle = await identity('core-after-proot');
  const direct = await command(root + '/probe', args, 'direct-read');
  const after = await identity('core-after');
  const starts = (await readFile(root + '/service/core.log', 'utf8')).split('\n').filter(line => line.includes('core: Xray') && line.includes('started')).length;
  result = {proot_exit: proot.exit, proot_signal: proot.signal, direct_exit: direct.exit, direct_signal: direct.signal,
    core_pid: corePID, before_boot: before.boot_id, middle_boot: middle.boot_id, after_boot: after.boot_id,
    stable_core: before.boot_id === middle.boot_id && before.boot_id === after.boot_id, core_starts: starts,
    native_records: commands.length, unexpected_native: commands.filter(c => c.status !== 0 || c.signal !== null),
    product_or_willow_proof: false, recovery_or_retry_invoked: false};
  await save('runtime-result', result);
  assert.equal(starts, 1); assert.ok(result.stable_core); assert.equal(direct.exit, 0); assert.equal(proot.exit, 0);
} catch (error) {
  failure = String(error.stack ?? error); await save('failure', {error: failure});
} finally {
  // Control our original PID through the untraced existing native service tool.
  if (corePID) assert.equal((await command(root + '/service/native/systemctl', ['stop', 'xray.service'], 'stop-native')).exit, 0);
  if (server) await new Promise(ok => server.close(ok));
  await writeFile(root + '/native-commands.jsonl', commands.map(c => JSON.stringify(c)).join('\n') + '\n');
  const remaining = corePID ? await stat('/proc/' + corePID).then(() => true, e => {if (e.code === 'ENOENT') return false; throw e;}) : false;
  // A stopped orphan may briefly be a zombie; retain its actual state.
  const finalState = remaining ? (await readFile('/proc/' + corePID + '/stat', 'utf8')).split(') ')[1].split(' ')[0] : 'absent';
  await portFree();
  await save('cleanup', {core_pid: corePID, process_state: finalState, core_not_running: ['absent', 'Z'].includes(finalState), tcp_port_released: apiPort, command_server_closed: true});
  assert.ok(['absent', 'Z'].includes(finalState));
}
console.log(JSON.stringify({root, ...result, failed: Boolean(failure)}));
if (failure) process.exitCode = 1;
