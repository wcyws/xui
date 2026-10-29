// PM3184: one private Go-source observation, derived from the existing intake.
import assert from 'node:assert/strict';
import {readFile, writeFile, mkdir, stat, open} from 'node:fs/promises';
import {spawn, spawnSync} from 'node:child_process';
import {createHash} from 'node:crypto';
import {resolve} from 'node:path';

const cwd = resolve('.'), runID = 'go3180-r1';
assert.equal(process.argv.length, 3);
const root = resolve(process.argv[2]);
assert.equal(root, resolve('.local/hy2-sudoku-native/' + runID));
const sourceRoot = root + '-source';
for (const path of [root, sourceRoot]) {
  assert.equal(await stat(path).then(() => true, e => {if (e.code === 'ENOENT') return false; throw e;}), false, 'existing attempt: ' + path);
}
await mkdir(sourceRoot, {mode: 0o700});
const hash = bytes => createHash('sha256').update(bytes).digest('hex');
const save = (path, value) => writeFile(path, JSON.stringify(value, null, 2) + '\n', {mode: 0o600});
function once(source, before, after) {
  assert.equal(source.split(before).length, 2, 'non-unique source anchor: ' + before);
  return source.replace(before, after);
}
function checked(program, args) {
  const r = spawnSync(program, args, {encoding: 'utf8'});
  assert.equal(r.status, 0, program + ': ' + r.stderr);
  return {program, args, status: r.status, signal: r.signal, stdout: r.stdout, stderr: r.stderr};
}
const git = args => checked('git', ['-c', 'safe.directory=' + cwd, ...args]).stdout.trim();
const paths = [
  'tools/hy2-sudoku-proof/go-source.mjs', 'tools/hy2-sudoku-proof/agent-runtime.mjs',
  'tools/hy2-sudoku-proof/run.mjs', 'tools/hy2-sudoku-proof/prepare.go',
  'internal/node/xray/runtime_status.go', 'internal/node/xray/loaded_core.go',
  'internal/node/deploy/apply_service.go', 'internal/node/ipc/deployment/apply_handler.go',
  'internal/node/ipc/common/handle_command.go', 'internal/contracts/command/command.go',
  'internal/node/agent/run.go', 'internal/node/agent/traffic_runtime.go', 'internal/node/agent/node_cycle.go',
  'go.mod', 'go.sum', 'web/package.json', 'web/package-lock.json',
  '/usr/local/go/src/os/exec/exec.go', '/usr/local/go/src/cmd/go/alldocs.go',
];
const originals = {}, snapshots = [];
for (const path of paths) {
  const bytes = await readFile(path), target = sourceRoot + '/original/' + path.replace(/^\//, '');
  await mkdir(resolve(target, '..'), {recursive: true, mode: 0o700});
  await writeFile(target, bytes, {mode: 0o600});
  originals[path] = bytes.toString();
  snapshots.push({path: resolve(path), snapshot: target, sha256: hash(bytes)});
}

let runtime = once(originals['internal/node/xray/runtime_status.go'], '\t"context"', '\t"context"\n\t"encoding/json"\n\t"errors"\n\t"runtime"');
runtime = once(runtime, '\treturn exec.CommandContext(ctx, name, args...).Output()', `\tcmd := exec.CommandContext(ctx, name, args...)
\tout, err := cmd.Output()
\tstack := pm3180Stack()
\tif strings.Contains(stack, "(*ApplyService).Apply(") && strings.Contains(stack, "(*RuntimeStatusProvider).GetLoadedCore(") {
\t\trecord := map[string]any{"event": "output", "name": name, "args": args, "path": cmd.Path,
\t\t\t"stdout": out, "stdout_length": len(out), "error": pm3180Error(err), "ctx_error": pm3180Error(ctx.Err()), "stack": stack}
\t\tif cmd.Process != nil { record["child_pid"] = cmd.Process.Pid }
\t\tif state := cmd.ProcessState; state != nil {
\t\t\trecord["process_state"] = map[string]any{"pid": state.Pid(), "string": state.String(), "exited": state.Exited(),
\t\t\t\t"success": state.Success(), "exit_code": state.ExitCode(), "sys": fmt.Sprintf("%v", state.Sys())}
\t\t}
\t\tpm3180Record(record)
\t}
\treturn out, err`);
runtime += `
// Private build observation only. No payload, context propagation or request state.
func pm3180Stack() string {
\tbuf := make([]byte, 4096)
\tfor { n := runtime.Stack(buf, false); if n < len(buf) { return string(buf[:n]) }; buf = make([]byte, len(buf)*2) }
}
func pm3180Error(err error) any {
\tif err == nil { return nil }
\tvalue := map[string]any{"type": fmt.Sprintf("%T", err), "message": err.Error()}
\tvar exit *exec.ExitError
\tif errors.As(err, &exit) { value["exit_stderr"] = exit.Stderr; value["exit_stderr_length"] = len(exit.Stderr) }
\tif many, ok := err.(interface { Unwrap() []error }); ok {
\t\tchildren := []any{}; for _, child := range many.Unwrap() { children = append(children, pm3180Error(child)) }; value["unwrap"] = children
\t} else if child := errors.Unwrap(err); child != nil { value["unwrap"] = pm3180Error(child) }
\treturn value
}
func pm3180Record(value map[string]any) {
\tvalue["source"] = "pm3180-go-side"
\tvalue["run_id"] = "go3180-r1"
\tvalue["agent_pid"] = os.Getpid()
\tvalue["at"] = time.Now().UTC()
\t// An observation write failure leaves missing evidence; business returns stay original.
\t_ = json.NewEncoder(os.Stderr).Encode(value)
}
func PM3180ApplyRecord(event, requestID, failurePhase string, err error) {
\tpm3180Record(map[string]any{"event": event, "request_id": requestID, "failure_phase": failurePhase,
\t\t"error": pm3180Error(err), "stack": pm3180Stack()})
}
`;
let handler = once(originals['internal/node/ipc/deployment/apply_handler.go'],
  '\t\tresult, applyErr := provider.Apply(ctx, payload.BundlePath)',
  '\t\txray.PM3180ApplyRecord("apply-begin", request.RequestID, "", nil)\n' +
  '\t\tresult, applyErr := provider.Apply(ctx, payload.BundlePath)\n' +
  '\t\txray.PM3180ApplyRecord("apply-end", request.RequestID, result.Outcome.RunningRecord.FailurePhase, applyErr)');
for (const [name, value] of [['runtime_status.go', runtime], ['apply_handler.go', handler]]) {
  await writeFile(sourceRoot + '/' + name, value, {mode: 0o600});
  checked('/usr/local/go/bin/gofmt', ['-w', sourceRoot + '/' + name]);
  const original = name === 'runtime_status.go' ? 'internal/node/xray/' + name : 'internal/node/ipc/deployment/' + name;
  const diff = spawnSync('diff', ['-u', sourceRoot + '/original/' + original, sourceRoot + '/' + name], {encoding: 'utf8'});
  assert.equal(diff.status, 1, 'expected one observation diff');
  await writeFile(sourceRoot + '/' + name + '.diff', diff.stdout, {mode: 0o600});
}
const Replace = {
  [resolve('internal/node/xray/runtime_status.go')]: sourceRoot + '/runtime_status.go',
  [resolve('internal/node/ipc/deployment/apply_handler.go')]: sourceRoot + '/apply_handler.go',
};
assert.equal(Object.keys(Replace).length, 2);
await save(sourceRoot + '/go-overlay.json', {Replace});

let entry = originals['tools/hy2-sudoku-proof/agent-runtime.mjs'];
entry = once(entry, "['build', '-o', root + '/' + binary, pkg]",
  "['build', ...(binary === 'xnode-agent' ? ['-overlay', " + JSON.stringify(sourceRoot + '/go-overlay.json') + "] : []), '-o', root + '/' + binary, pkg]");
entry = once(entry, "spawnSync('git', ['rev-parse', 'HEAD']", "spawnSync('git', ['-c', 'safe.directory=' + resolve('.'), 'rev-parse', 'HEAD']");
const begin = "  assert.equal(applied.status, 'succeeded'); assert.equal(applied.phase, 'applied');";
const end = "  assert.ok(observations.every(o => !o.confirmation.error && o.confirmation.value.confirmed === true), 'real Agent window is unconfirmed');";
assert.equal(entry.split(begin).length, 2); assert.equal(entry.split(end).length, 2);
entry = entry.slice(0, entry.indexOf(begin)) + "  await save('task-final', applied);\n" + entry.slice(entry.indexOf(end) + end.length);
await writeFile(sourceRoot + '/agent-entry.mjs', entry, {mode: 0o600});
checked(process.execPath, ['--check', sourceRoot + '/agent-entry.mjs']);
const entryDiff = spawnSync('diff', ['-u', sourceRoot + '/original/tools/hy2-sudoku-proof/agent-runtime.mjs', sourceRoot + '/agent-entry.mjs'], {encoding: 'utf8'});
assert.equal(entryDiff.status, 1);
await writeFile(sourceRoot + '/agent-entry.mjs.diff', entryDiff.stdout, {mode: 0o600});
const core = resolve('.local/hy2-sudoku-native/deps/xray/xray');
const zipHash = hash(await readFile('.local/hy2-sudoku-native/deps/xray.zip'));
assert.equal(zipHash, '8195d909f1109b8f3d99eefe401a3c451d7bf4af71f24d3815420f77e5dd2a40');
const versions = [checked('/usr/local/go/bin/go', ['version']), checked(process.execPath, ['--version']),
  checked('npm', ['--version']), checked('/usr/bin/proot', ['--version']), checked(core, ['version'])];
assert.ok(versions[0].stdout.includes('go1.25.0'));
assert.ok(versions[4].stdout.includes('26.7.28') && versions[4].stdout.includes('5ca6f4b'));
await stat('web/node_modules/vite/bin/vite.js');
const generated = [];
for (const name of ['runtime_status.go', 'apply_handler.go', 'go-overlay.json', 'agent-entry.mjs']) {
  generated.push({path: sourceRoot + '/' + name, sha256: hash(await readFile(sourceRoot + '/' + name))});
}
await save(sourceRoot + '/manifest.json', {at: new Date().toISOString(), run_id: runID, cwd,
  head: git(['rev-parse', 'HEAD']), branch: git(['branch', '--show-current']), dirty: git(['status', '--porcelain=v1']),
  command: ['node', 'tools/hy2-sudoku-proof/go-source.mjs', process.argv[2]],
  entry_command: [process.execPath, sourceRoot + '/agent-entry.mjs', root],
  agent_build_command: ['/usr/local/go/bin/go', 'build', '-overlay', sourceRoot + '/go-overlay.json', '-o', root + '/xnode-agent', './cmd/xnode-agent'],
  snapshots, generated, overlay: {Replace}, versions, core: {path: core, zip_sha256: zipHash, binary_sha256: hash(await readFile(core))},
  association: 'same Agent PID, sole Apply begin/end and exact ApplyService.Apply + GetLoadedCore stack; child PID equals proxy PID; complete serial proxy/native sequence and exact response bytes required',
  private_agent_compilation_changed: true, product_or_willow_proof: false});

const log = await open(sourceRoot + '/entry-console.log', 'a', 0o600), began = new Date().toISOString();
const child = spawn(process.execPath, [sourceRoot + '/agent-entry.mjs', root], {stdio: ['ignore', log.fd, log.fd]});
await log.close();
await save(sourceRoot + '/outer-exit.json', {run_id: runID, wrapper_pid: process.pid, entry_pid: child.pid, began, status: null, signal: null, state: 'running'});
const closed = await new Promise(ok => {child.once('error', error => ok({status: null, signal: null, error: String(error)})); child.once('close', (status, signal) => ok({status, signal}));});
await save(sourceRoot + '/outer-exit.json', {run_id: runID, wrapper_pid: process.pid, entry_pid: child.pid, began, ended: new Date().toISOString(), state: 'closed', ...closed});
console.log(JSON.stringify({root, ...closed}));
process.exitCode = closed.status ?? 1;
