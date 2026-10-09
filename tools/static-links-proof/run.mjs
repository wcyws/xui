import assert from 'node:assert/strict';
import { spawn, spawnSync } from 'node:child_process';
import { readFile, writeFile, mkdir, access, copyFile, cp } from 'node:fs/promises';
import { resolve } from 'node:path';
import { createHash } from 'node:crypto';
import { pathToFileURL } from 'node:url';

const [mode, rootArgument, base = 'http://127.0.0.1:21978'] = process.argv.slice(2);
const root = resolve(rootArgument ?? '.local/static-links-1978/proof');
const deps = resolve('.local/static-links-1978/deps');

// Private build overlay adds observation only; production main, root and poll
// are otherwise preserved. No SQL values or credentials enter this trace.
const traceHarness = `
var staticTraceMu sync.Mutex
func staticTrace(value any) {
 staticTraceMu.Lock();defer staticTraceMu.Unlock()
 f,err:=os.OpenFile(os.Getenv("XUI_STATIC_TRACE"),os.O_CREATE|os.O_APPEND|os.O_WRONLY,0600);if err!=nil{panic(err)};defer f.Close()
 if err=json.NewEncoder(f).Encode(value);err!=nil{panic(err)}
}
func init(){sqlite.RegisterConnectionHook(func(conn sqlite.ExecQuerierContext,_ string)error{
 hook,ok:=conn.(sqlite.HookRegisterer);if !ok{return errors.New("SQLite pre-update hook unavailable")}
 hook.RegisterPreUpdateHook(func(data sqlite.SQLitePreUpdateData){
  pcs:=make([]uintptr,64);n:=runtime.Callers(2,pcs);frames:=runtime.CallersFrames(pcs[:n]);names:=[]string{}
  for {frame,more:=frames.Next();names=append(names,frame.Function);if !more{break}}
  staticTrace(map[string]any{"kind":"write","at":time.Now().UTC(),"table":data.TableName,"op":data.Op,"stack":names})
 });return nil
})}
type staticTraceServer struct{ app.HTTPServer }
func(s staticTraceServer)Start(ctx context.Context,handler http.Handler)error{return s.HTTPServer.Start(ctx,http.HandlerFunc(func(w http.ResponseWriter,r *http.Request){
 if r.URL.Path!="/api/v1/subscriptions/export"{handler.ServeHTTP(w,r);return}
 staticTrace(map[string]any{"kind":"export_begin","at":time.Now().UTC()});handler.ServeHTTP(w,r)
 staticTrace(map[string]any{"kind":"export_end","at":time.Now().UTC()})
}))}
`;

const browserScript = "import { chromium } from '../deps/browser/node_modules/playwright/index.mjs';\nimport assert from 'node:assert/strict';\nimport {readFile,writeFile} from 'node:fs/promises';\nconst root=process.argv[2];const req=JSON.parse(await readFile(root+'/request.json','utf8'));\nconst browser=await chromium.launch({executablePath:'/usr/bin/google-chrome',headless:true,args:['--no-sandbox']});const page=await browser.newPage({acceptDownloads:true});page.setDefaultTimeout(30000);\nconst exports=[];page.on('response',async r=>{if(r.url().endsWith('/subscriptions/export')) exports.push(await r.json())});\nawait page.goto('http://127.0.0.1:21978/clients');await page.getByRole('button',{name:'Select Client static-proof-client',exact:true}).click();await page.getByLabel('Saved Node',{exact:true}).selectOption('static-proof-node-1978');\nawait page.getByRole('button',{name:'Export static links',exact:true}).click();\nfor(const s of req.selection){await page.getByLabel('Export host '+s.inbound_id,{exact:true}).fill(s.advertised.host);await page.getByLabel('Export port '+s.inbound_id,{exact:true}).fill(String(s.advertised.port));await page.getByLabel('Export sni '+s.inbound_id,{exact:true}).fill(s.tls.server_name);await page.getByLabel('Export pin '+s.inbound_id,{exact:true}).fill(s.tls.pin_sha256);}\nawait page.getByRole('button',{name:'Preview static links',exact:true}).click();await page.getByLabel('Preview URI vless-proof-1978',{exact:true}).waitFor();\nconst [download]=await Promise.all([page.waitForEvent('download'),page.getByRole('button',{name:'Download xui-links.txt',exact:true}).click()]);await download.saveAs(root+'/browser-links.txt');\nassert.equal(exports.length,1);const bytes=await readFile(root+'/browser-links.txt');assert.equal(bytes.toString(),exports[0].data.artifact.content);assert.equal(bytes.toString(),(await Promise.all(req.selection.map(s=>page.getByLabel('Preview URI '+s.inbound_id,{exact:true}).textContent()))).join('\\n')+'\\n');\nawait writeFile(root+'/browser-response.json',JSON.stringify(exports[0],null,2));await page.getByLabel('Export port vless-proof-1978',{exact:true}).fill('23079');assert.equal(await page.getByRole('button',{name:'Download xui-links.txt',exact:true}).isDisabled(),true);\nawait page.getByLabel('Export source',{exact:true}).selectOption('saved_draft');assert.equal(await page.getByRole('button',{name:'Download xui-links.txt',exact:true}).isDisabled(),true);\nawait page.getByRole('button',{name:'Save Binding',exact:true}).click();await page.getByRole('dialog',{name:'Static links export'}).waitFor({state:'hidden'});\nawait writeFile(root+'/browser-proof.json',JSON.stringify({download:download.suggestedFilename(),bytes:bytes.length,export_posts:exports.length,artifact_matches_preview_and_blob:true,input_change_invalidates:true,source_change_invalidates:true,binding_save_invalidates:true},null,2));\nconsole.log('embedded SPA/Clients/default-applied/preview/Blob same bytes/one POST/invalidates: PASS');await browser.close();\n";
const v2rayNProgram = "using ServiceLib;\nvar root=Path.GetFullPath(args[0]);\nDirectory.SetCurrentDirectory(root);\nvar data=Path.Combine(root,\"v2rayn-data\");Directory.CreateDirectory(data);\nEnvironment.SetEnvironmentVariable(\"XDG_DATA_HOME\",data);\nEnvironment.SetEnvironmentVariable(Global.LocalAppData,\"1\");\nvar uri=File.ReadAllLines(Path.Combine(root,\"browser-links.txt\"))[0];\nvar node=VLESSFmt.Resolve(uri,out var message) ?? throw new Exception(message);\nif(node.Password!=\"11111111-1111-4111-8111-111111111111\"||node.Address!=\"127.0.0.1\"||node.Port!=23078||node.GetProtocolExtra().Flow!=\"xtls-rprx-vision\"||node.StreamSecurity!=\"tls\"||node.Sni!=\"static-links-1978.xui.test\"||node.Alpn!=\"http/1.1\"||node.CertSha==\"\") throw new Exception(\"literal consumed profile mismatch\");\nnode.IndexId=\"static-proof\";\nif(!AppManager.Instance.InitApp())throw new Exception(\"InitApp failed\");\nvar config=AppManager.Instance.Config;\nconfig.Inbound[0].LocalPort=23478;\nconfig.GuiItem.EnableStatistics=false;\nconfig.GuiItem.DisplayRealTimeSpeed=false;\nvar built=await CoreConfigContextBuilder.Build(config,node);\nif(!built.Success)throw new Exception(\"CoreConfigContextBuilder failed\");\nvar generated=new CoreConfigV2rayService(built.Context).GenerateClientConfigContent();\nif(!generated.Success)throw new Exception(generated.Msg);\nvar text=generated.Data?.ToString()??throw new Exception(\"empty generated config\");\nFile.WriteAllText(Path.Combine(root,\"v2rayN-config.json\"),text);\nFile.WriteAllText(Path.Combine(root,\"v2rayN-profile.json\"),JsonUtils.Serialize(node));\nConsole.WriteLine(\"pinned v2rayN VLESSFmt.Resolve -> InitApp/real Config -> CoreConfigContextBuilder.Build -> GenerateClientConfigContent: PASS\");\n";
const hysteriaTest = "package cmd\nimport (\n \"context\"\n \"encoding/json\"\n \"io\"\n \"net\"\n \"net/http\"\n \"os\"\n \"path/filepath\"\n \"strings\"\n \"testing\"\n \"time\"\n \"github.com/apernet/hysteria/core/v2/client\"\n)\nfunc TestStaticProof1978(t *testing.T) {\n root:=os.Getenv(\"STATIC_PROOF_ROOT\");if root==\"\" {t.Fatal(\"STATIC_PROOF_ROOT required\")}\n data,err:=os.ReadFile(filepath.Join(root,\"browser-links.txt\"));if err!=nil{t.Fatal(err)}\n lines:=strings.Split(strings.TrimSuffix(string(data),\"\\n\"),\"\\n\")\n c:=clientConfig{Server:lines[1],TLS:clientConfigTLS{CA:filepath.Join(root,\"proof-ca.crt\")}}\n cfg,err:=c.Config();if err!=nil{t.Fatal(err)}\n if c.Auth!=\"proof:%41:@/?#+ 空格/用户\"||c.Obfs.Salamander.Password!=\" psk:%41+ 空格/用户 \"||c.Server!=\"127.0.0.1:23178\"||c.TLS.SNI!=\"static-links-1978.xui.test\"||c.TLS.Insecure||c.TLS.PinSHA256==\"\" {t.Fatal(\"literal consumed HY2 fields mismatch\")}\n b,_:=json.Marshal(map[string]any{\"auth\":c.Auth,\"password\":c.Obfs.Salamander.Password,\"server\":c.Server,\"sni\":c.TLS.SNI,\"insecure\":c.TLS.Insecure,\"pin\":c.TLS.PinSHA256,\"obfs\":c.Obfs.Type,\"extra_ca\":c.TLS.CA});os.WriteFile(filepath.Join(root,\"hysteria-consumed.json\"),b,0600)\n hy,_,err:=client.NewClient(cfg);if err!=nil{t.Fatal(err)};defer hy.Close()\n httpc:=http.Client{Timeout:10*time.Second,Transport:&http.Transport{DialContext:func(_ context.Context,_,address string)(net.Conn,error){return hy.TCP(address)}}}\n response,err:=httpc.Get(\"http://127.0.0.1:23378/marker\");if err!=nil{t.Fatal(err)};defer response.Body.Close();marker,err:=io.ReadAll(response.Body);if err!=nil||string(marker)!=\"xui-static-links-proof-1978\"{t.Fatal(\"marker mismatch\",err)}\n os.WriteFile(filepath.Join(root,\"hysteria-marker.txt\"),marker,0600)\n t.Log(\"official server URI -> Config -> client.NewClient -> real marker PASS; extra private CA trust disclosed\")\n}\n";

if (mode === 'deps') { await dependencies(); process.exit(0); }
if (mode === 'test-ui') { await testUI(); process.exit(0); }
if (mode === 'consumers') { await consumers(); process.exit(0); }
if (mode === 'browser') { await browserProof(); process.exit(0); }
if (mode === 'prepare') {
  const result = spawnSync('/usr/local/go/bin/go', ['run', './tools/static-links-proof/prepare.go', root], { stdio: 'inherit' });
  process.exit(result.status ?? 1);
}
if (mode === 'serve' || mode === 'proof' || mode === 'proof-identity') { await serve(); }
if (mode !== 'request') throw new Error('usage: node tools/static-links-proof/run.mjs deps|test-ui|prepare|request|serve|proof|browser|consumers [NEW_PRIVATE_ROOT] [BASE_URL]');
if (mode === 'request') {
const request = JSON.parse(await readFile(resolve(root, 'request.json'), 'utf8'));
const expected = JSON.parse(await readFile(resolve(root, 'expected.json'), 'utf8'));
const response = await fetch(`${base}/api/v1/subscriptions/export`, { method: 'POST', headers: { 'Content-Type': 'application/json' }, body: JSON.stringify(request) });
assert.equal(response.status, 200);
const envelope = await response.json();
assert.equal(envelope.ok, true);
const result = envelope.data;
assert.equal(result.rows.length, 2);
for (const row of result.rows) {
  assert.equal(row.node_id, expected.node_id);
  assert.equal(row.source.kind, expected.source);
  assert.equal(row.source.unapplied, false);
  assert.equal(row.status, 'exportable');
}
assert.equal(result.artifact.filename, expected.filename);
assert.equal(result.artifact.media_type, expected.media_type);
assert.equal(result.artifact.content, result.rows.map(row => row.uri).join('\n') + '\n');
assert.equal(result.artifact.content.charCodeAt(0) === 0xfeff, false);
await writeFile(resolve(root, 'response.json'), JSON.stringify(envelope, null, 2) + '\n', { mode: 0o600 });
await writeFile(resolve(root, expected.filename), result.artifact.content, { mode: 0o600 });
console.log('real HTTP rows/artifact byte contract: PASS; browser and real clients still required');

}
async function serve() {
  const children = [];
  const stopped = new Promise(r => { process.once('SIGTERM', r); process.once('SIGINT', r); });
  const run = (program, args, options = {}) => {
    const r = spawnSync(program, args, { stdio: 'inherit', ...options });
    assert.equal(r.status, 0, `${program} failed`);
  };
  const start = async (program, args, name, options = {}) => {
    const { open } = await import('node:fs/promises');
    const log = await open(resolve(root, `${name}.log`), 'a', 0o600);
    const child = spawn(program, args, { ...options, detached: true, stdio: ['ignore', log.fd, log.fd] });
    children.push(child);
    await log.close();
    return child;
  };
  const waitFor = async fn => {
    for (let i = 0; i < 300; i++) { if (await fn()) return; await new Promise(r => setTimeout(r, 100)); }
    throw new Error('fixture did not become ready');
  };
  const exists = async path => { try { await access(path); return true; } catch { return false; } };
  if (mode !== 'proof-identity') {
    await command('npm', ['run', 'build'], { cwd: resolve('web') });
    await cp(resolve('web/dist'), resolve('internal/controller/app/spa/dist'), { recursive: true });
    await command('/usr/local/go/bin/go', ['build', '-o', resolve('web/xpanel-controller'), './cmd/xpanel-controller']);
  }
  run('/usr/local/go/bin/go', ['run', './tools/static-links-proof/prepare.go', ...(mode === 'proof-identity' ? ['identity'] : []), root]);
  const gitHead = spawnSync('git', ['rev-parse', 'HEAD'], { encoding: 'utf8' }); assert.equal(gitHead.status, 0);
  const gitStatus = spawnSync('git', ['status', '--porcelain'], { encoding: 'utf8' }); assert.equal(gitStatus.status, 0);
  await writeFile(resolve(root, 'proof-head.json'), JSON.stringify({ head: gitHead.stdout.trim(), tracked_status: gitStatus.stdout, mode, started_at: new Date().toISOString() }, null, 2));
  for (const name of ['xnode', 'xnode-agent']) run('/usr/local/go/bin/go', ['build', '-o', resolve(root, name), `./cmd/${name}`], { env: { ...process.env, CGO_ENABLED: '0' } });
  run('/usr/local/go/bin/go', ['build', '-o', resolve(root, 'prepare'), './tools/static-links-proof/prepare.go']);
  run(resolve(root, 'prepare'), ['node-init', root]);
  const nodeRoot = resolve(root, 'node');
  await mkdir(resolve(nodeRoot, 'etc/xui/agent'), { recursive: true });
  const cfg = { traffic_interval: '1s', state_db_path: resolve(nodeRoot, 'var/lib/xui/state.db'), ipc_socket_path: resolve(nodeRoot, 's'), core: { type: 'xray', api_address: '127.0.0.1:23278' } };
  await writeFile(resolve(nodeRoot, 'etc/xui/agent/config.json'), JSON.stringify(cfg), { mode: 0o600 });
  await mkdir(resolve(root, 'service/native'), { recursive: true });
  const core = resolve(deps, 'xray/xray');
  const active = resolve(nodeRoot, 'var/lib/xui/active.json');
  await writeFile(active, JSON.stringify({ outbounds: [{ protocol: 'freedom', tag: 'prepared-direct' }] }), { mode: 0o600 });
  await writeFile(resolve(root, 'service/loaded.json'), JSON.stringify(['/usr/bin/env', '-u', 'xray.location.confdir', '-u', 'XRAY_LOCATION_CONFDIR', '--', core, 'run', '-config', active]), { mode: 0o600 });
  const serviceScript = `#!/usr/bin/python3
import json,os,shlex,signal,socket,subprocess,sys,time
from pathlib import Path
r=Path(os.environ['XUI_STATIC_SERVICE_ROOT']);a=sys.argv[1:]
def pid(): return int((r/'pid').read_text()) if (r/'pid').exists() else 0
if Path(sys.argv[0]).name=='busctl':
 if 'call' in a: print(json.dumps({'type':'o','data':['/org/freedesktop/systemd1/unit/xray_2eservice']}))
 elif 'get-property' in a and a[-1]=='ExecStart':
  argv=json.loads((r/'loaded.json').read_text());print(json.dumps({'type':'a(sasbttttuii)','data':[[argv[0],argv,False,0,0,0,0,pid(),0,0]]}))
 else: sys.exit(11)
 sys.exit(0)
cmd=a[0]
if cmd=='restart':
 subprocess.run([sys.argv[0],'stop'],check=True)
 sys.exit(subprocess.call([sys.argv[0],'start']))
if cmd=='daemon-reload':
 unit=Path(os.environ['XUI_STATIC_UNIT']).read_text()
 argv=shlex.split(next(line.removeprefix('ExecStart=') for line in unit.splitlines() if line.startswith('ExecStart=')))
 (r/'loaded.json').write_text(json.dumps(argv))
elif cmd=='show':
 if '--property=FragmentPath' in a: print('FragmentPath=/etc/systemd/system/xray.service\\nDropInPaths=')
 else: print('MainPID=%d\\nExecMainStartTimestamp=n/a\\nExecMainStatus=0'%pid())
elif cmd=='is-active':
 print('active' if pid() else 'inactive');sys.exit(0 if pid() else 3)
elif cmd=='stop':
 old=pid()
 if old:
  try: os.kill(old,signal.SIGTERM)
  except ProcessLookupError: pass
  for n in range(200):
   p=Path('/proc/%d/stat'%old)
   if not p.exists() or p.read_text().split(') ')[1].startswith('Z'): break
   time.sleep(.01)
 (r/'pid').write_text('0')
elif cmd=='start':
 argv=json.loads((r/'loaded.json').read_text());log=(r/'core.log').open('ab')
 process=subprocess.Popen(argv,stdout=log,stderr=log,start_new_session=True)
 for n in range(300):
  if process.poll() is not None: sys.exit(9)
  try:
   s=socket.create_connection(('127.0.0.1',23278),.05);s.close();(r/'pid').write_text(str(process.pid));sys.exit(0)
  except OSError: time.sleep(.01)
 process.kill();sys.exit(9)
else: sys.exit(11)
`;
  const env = { ...process.env, GODEBUG: 'asyncpreemptoff=1', PATH: `${resolve(deps, 'proot-25dc6a3134891f98a79f57ce1c2c1b23ff15cad1/src')}:${resolve(root, 'service')}:/usr/local/go/bin:${process.env.PATH}`, XUI_STATIC_SERVICE_ROOT: resolve(root, 'service'), XUI_STATIC_UNIT: resolve(nodeRoot, 'etc/systemd/system/xray.service'), XUI_STATIC_COMMAND_SOCKET: resolve(root, 'cm') };
  const proxyScript = `#!/usr/bin/python3
import json,os,socket,sys
from pathlib import Path
s=socket.socket(socket.AF_UNIX);s.connect(os.environ['XUI_STATIC_COMMAND_SOCKET']);s.sendall(json.dumps([Path(sys.argv[0]).name,sys.argv[1:]]).encode());s.shutdown(socket.SHUT_WR)
data=b''
while True:
 b=s.recv(65536)
 if not b: break
 data+=b
r=json.loads(data);sys.stdout.write(r['stdout']);sys.stderr.write(r['stderr']);sys.exit(r['status'])
`;
  for (const name of ['systemctl', 'busctl']) {
    await writeFile(resolve(root, 'service/native', name), serviceScript, { mode: 0o700 });
    await writeFile(resolve(root, 'service', name), proxyScript, { mode: 0o700 });
  }
  const { createServer: createNetServer } = await import('node:net');
  const commandServer = createNetServer(socket => {
    let data = '';
    socket.on('data', chunk => { data += chunk; });
    socket.on('end', () => {
      const [name, args] = JSON.parse(data);
      assert.ok(['systemctl', 'busctl'].includes(name));
      const command = spawnSync(resolve(root, 'service/native', name), args, { env, encoding: 'utf8' });
      socket.end(JSON.stringify({ status: command.status ?? 1, stdout: command.stdout, stderr: command.stderr }));
    });
  });
  await new Promise(r => commandServer.listen(env.XUI_STATIC_COMMAND_SOCKET, r));
  const binds = ['-b', `${resolve(nodeRoot, 'etc/xui/agent')}:/etc/xui/agent`, '-b', `${resolve(nodeRoot, 'etc/systemd/system')}:/etc/systemd/system`];
  const originalMain = resolve('cmd/xpanel-controller/main.go');
  const tracedMain = resolve(root, 'controller-trace.go');
  await writeFile(tracedMain, (await readFile(originalMain, 'utf8')).replace('import (', 'import (\n "encoding/json"\n "net/http"\n "runtime"\n "sync"\n "modernc.org/sqlite"').replace('return app.StartController(ctx, controller)', 'controller.HTTPServer = staticTraceServer{controller.HTTPServer}\n return app.StartController(ctx, controller)') + traceHarness);
  const overlay = resolve(root, 'overlay.json'); await writeFile(overlay, JSON.stringify({ Replace: { [originalMain]: tracedMain } }));
  await command('/usr/local/go/bin/go', ['build', '-overlay', overlay, '-o', resolve(root, 'controller-trace'), './cmd/xpanel-controller']);
  env.XUI_STATIC_TRACE = resolve(root, 'db-trace.jsonl');
  try {
    await start('proot', [...binds, resolve(root, 'xnode-agent')], 'agent', { env });
    await waitFor(() => exists(cfg.ipc_socket_path));
    await start(resolve(root, 'prepare'), ['ssh', root], 'ssh', { env });
    await waitFor(() => exists(resolve(root, 'ssh-ready')));
    const { createServer } = await import('node:http');
    const marker = createServer((req, res) => { if (req.url !== '/marker') { res.writeHead(404);res.end();return; } res.end('xui-static-links-proof-1978'); });
    await new Promise(r => marker.listen(23378, '127.0.0.1', r));
    await start(resolve(root, 'controller-trace'), ['-config', resolve(root, 'controller.json')], 'controller', { env });
    await waitFor(async () => { try { return (await fetch(`${base}/api/v1/clients`)).status === 200; } catch { return false; } });
    const before = await (await fetch(`${base}/api/v1/subscriptions/export`, { method: 'POST', headers: { 'Content-Type': 'application/json' }, body: await readFile(resolve(root, 'request.json'), 'utf8') })).json();
    assert.equal(before.data.artifact, null);assert.equal(before.data.rows[0].source, null);
    const accepted = await (await fetch(`${base}/api/v1/nodes/static-proof-node-1978/push`, { method: 'POST', headers: { 'Content-Type': 'application/json' }, body: '{}' })).json();
    await writeFile(resolve(root, 'push-accepted.json'), JSON.stringify(accepted, null, 2));
    assert.equal(accepted.ok, true);
    const taskID = accepted.data.id;
    let task;
    await waitFor(async () => { task = await (await fetch(`${base}/api/v1/tasks/${encodeURIComponent(taskID)}`)).json();return ['succeeded', 'failed'].includes(task.data.status); });
    await writeFile(resolve(root, 'push-result.json'), JSON.stringify(task, null, 2));
    assert.equal(task.data.status, 'succeeded', JSON.stringify(task.data.payload));
    const probe = await start(process.execPath, ['tools/static-links-proof/run.mjs', 'request', root, base], 'request');
    assert.equal(await new Promise(r => probe.once('exit', r)), 0);
    console.log('normal Controller/Node/SSH/SFTP/CLI/UDS/Agent/Push: PASS; fixture running', root);
    console.log('Private proot isolates canonical Agent config/unit paths; native service-command server controls actual Core/proc/API. Not host systemd/Bootstrap proof.');
    if (mode === 'proof') { await browserProof(); await consumers(); await identityProof(false); }
    else if (mode === 'proof-identity') { await identityProof(true); }
    else { await stopped; }
    if (mode === 'proof') await waitFor(async () => (await readFile(env.XUI_STATIC_TRACE, 'utf8')).split('\n').filter(Boolean).map(v => JSON.parse(v)).some(v => v.kind === 'write' && v.stack.some(s => s.includes('NodeSnapshotPoller).PollNode'))));
    marker.close();
  } finally {
    commandServer.close();
    for (const child of children.reverse()) { try { process.kill(-child.pid, 'SIGTERM'); } catch (error) { if (error.code !== 'ESRCH') throw error; } }
    try { const pid = Number(await readFile(resolve(root, 'service/pid'), 'utf8'));if (pid) process.kill(pid, 'SIGTERM'); } catch {}
  }
  await Promise.all(children.map(child => child.exitCode !== null || child.signalCode !== null ? undefined : new Promise(r => child.once('exit', r))));
  const trace = (await readFile(env.XUI_STATIC_TRACE, 'utf8')).trim().split('\n').map(v => JSON.parse(v));
  const writes = trace.filter(v => v.kind === 'write');
  assert.ok(!writes.some(v => v.stack.some(s => s.includes('/controller/export.') || s.includes('/httpapi/export.'))));
  assert.equal(trace.filter(v => v.kind === 'export_begin').length, trace.filter(v => v.kind === 'export_end').length);
  const pollWrites = writes.filter(v => v.stack.some(s => s.includes('NodeSnapshotPoller).PollNode')));
  if (mode === 'proof') assert.ok(pollWrites.length > 0, 'production polling must remain active and independently visible');
  assert.ok((await readFile(resolve(root, 'controller.log'), 'utf8')).includes('CONTROLLER_TRAFFIC_SYNC'), 'original production poll must execute');
  await writeFile(resolve(root, 'db-trace-summary.json'), JSON.stringify({ export_requests: trace.filter(v => v.kind === 'export_begin').length, export_stack_writes: 0, production_poll_writes: pollWrites.length, poll_tables: [...new Set(pollWrites.map(v => v.table))], total_writes: writes.length, row_data_recorded: false }, null, 2));
  if (mode === 'proof') await command(process.execPath, ['tools/static-links-proof/run.mjs', 'proof-identity', root + '-identity', base]);
  process.exit(0);
}

async function command(program, args, options = {}) {
  const child = spawn(program, args, { stdio: 'inherit', ...options });
  const status = await new Promise((r, reject) => { child.once('error', reject); child.once('exit', r); });
  assert.equal(status, 0, `${program} failed`);
}
async function dependencies() {
  await mkdir(deps, { recursive: true });
  const download = async (url, path) => { try { await access(path); } catch { await command('curl', ['-fL', '--retry', '2', url, '-o', path]); } };
  const archive = async (name, commit, dir) => {
    try { await access(dir); return; } catch {}
    const file = resolve(deps, name.replace('/', '_') + '.tar.gz');
    await download(`https://codeload.github.com/${name}/tar.gz/${commit}`, file);
    await mkdir(dir, { recursive: true });
    await command('tar', ['-xzf', file, '--strip-components=1', '-C', dir]);
  };
  const proot = resolve(deps, 'proot-25dc6a3134891f98a79f57ce1c2c1b23ff15cad1');
  await archive('proot-me/proot', '25dc6a3134891f98a79f57ce1c2c1b23ff15cad1', proot);
  await command('make', ['-C', resolve(proot, 'src'), '-j4']);
  await archive('2dust/v2rayN', '7d6a967c18c697f28dc6917122ed3a4993fcf336', resolve(deps, 'v2rayN'));
  await archive('apernet/hysteria', 'ca8fbd874fd6ca82413948de6dc5924405e103e1', resolve(deps, 'hysteria'));
  const xrayZip = resolve(deps, 'xray.zip'); await download('https://github.com/XTLS/Xray-core/releases/download/v26.7.28/Xray-linux-64.zip', xrayZip);
  assert.equal(createHash('sha256').update(await readFile(xrayZip)).digest('hex'), '8195d909f1109b8f3d99eefe401a3c451d7bf4af71f24d3815420f77e5dd2a40');
  await mkdir(resolve(deps, 'xray'), { recursive: true }); await command('unzip', ['-o', xrayZip, '-d', resolve(deps, 'xray')]);
  const installer = resolve(deps, 'dotnet-install.sh'); await download('https://dot.net/v1/dotnet-install.sh', installer);
  try { await access(resolve(deps, 'dotnet/dotnet')); } catch { await command('bash', [installer, '--version', '10.0.401', '--install-dir', resolve(deps, 'dotnet'), '--no-path']); }
  await mkdir(resolve(deps, 'browser'), { recursive: true });
  await command('npm', ['install', '--prefix', resolve(deps, 'browser'), '--no-save', 'playwright@1.64.0']);
  await command(resolve(deps, 'xray/xray'), ['version']); await command(resolve(deps, 'dotnet/dotnet'), ['--version']);
  await writeFile(resolve(deps, 'versions.json'), JSON.stringify({ xray: { version: '26.7.28', commit: '5ca6f4b7d4dc20a881d4330e498892697627ec0c', zip_sha256: '8195d909f1109b8f3d99eefe401a3c451d7bf4af71f24d3815420f77e5dd2a40' }, v2rayN: { version: '7.25.4', commit: '7d6a967c18c697f28dc6917122ed3a4993fcf336' }, hysteria: { version: 'app/v2.13.0', commit: 'ca8fbd874fd6ca82413948de6dc5924405e103e1' }, proot_commit: '25dc6a3134891f98a79f57ce1c2c1b23ff15cad1', dotnet_sdk: '10.0.401', browser: '/usr/bin/google-chrome' }, null, 2));
}
async function browserProof() {
  const path = resolve(root, 'browser-proof.mjs'); await writeFile(path, browserScript, { mode: 0o600 });
  await command(process.execPath, [path, root]);
}
async function testUI() {
  const { createServer } = await import(pathToFileURL(resolve('web/node_modules/vite/dist/node/index.js')));
  const renderer = await import(pathToFileURL(resolve('web/node_modules/react-test-renderer/index.js')));
  const vite = await createServer({ root: resolve('web'), server: { middlewareMode: true }, optimizeDeps: { noDiscovery: true, include: [] }, appType: 'custom' });
  try { const { testStaticExportDialog } = await vite.ssrLoadModule('/src/features/export/SubscriptionExportDialog.test.tsx'); await testStaticExportDialog(assert, renderer); console.log('component Blob/no-repeat/stale-input/Save/client/node token: PASS'); }
  finally { await vite.close(); }
}
async function consumers() {
  const project = resolve(deps, 'v2rayN/v2rayN/StaticProofRuntime'); await mkdir(project, { recursive: true });
  await writeFile(resolve(project, 'Program.cs'), v2rayNProgram);
  await writeFile(resolve(project, 'StaticProof.csproj'), '<Project Sdk="Microsoft.NET.Sdk"><PropertyGroup><OutputType>Exe</OutputType></PropertyGroup><ItemGroup><ProjectReference Include="../ServiceLib/ServiceLib.csproj" /></ItemGroup></Project>');
  await copyFile(resolve(project, '../ServiceLib/GlobalUsings.cs'), resolve(project, 'GlobalUsings.cs'));
  const dotnet = resolve(deps, 'dotnet/dotnet');
  await command(dotnet, ['build', resolve(project, 'StaticProof.csproj'), '-o', resolve(project, 'bin/proof')]);
  await command(dotnet, [resolve(project, 'bin/proof/StaticProof.dll'), root]);
  const config = JSON.parse(await readFile(resolve(root, 'v2rayN-config.json'), 'utf8'));
  const expected = JSON.parse(await readFile(resolve(root, 'expected.json'), 'utf8'));
  const out = config.outbounds.find(v => v.tag === 'proxy');
  assert.equal(out.settings.id, expected.vless_uuid); assert.equal(out.settings.address, expected.host); assert.equal(out.settings.port, expected.vless_port);
  assert.equal(out.settings.flow, expected.vless_flow); assert.equal(out.streamSettings.security, 'tls'); assert.equal(out.streamSettings.tlsSettings.serverName, expected.server_name);
  assert.deepEqual(out.streamSettings.tlsSettings.alpn, expected.vless_alpn); assert.equal(out.streamSettings.tlsSettings.pinnedPeerCertSha256, expected.pin_sha256);
  const { open } = await import('node:fs/promises'); const log = await open(resolve(root, 'v2rayN-xray.log'), 'a', 0o600);
  const xray = spawn(resolve(deps, 'xray/xray'), ['run', '-config', resolve(root, 'v2rayN-config.json')], { stdio: ['ignore', log.fd, log.fd] }); await log.close();
  try {
    await new Promise(r => setTimeout(r, 500));
    await command('curl', ['-fsS', '--max-time', '10', '--noproxy', '', '--proxy', 'socks5h://127.0.0.1:23478', expected.marker_url, '-o', resolve(root, 'v2rayN-marker.txt')]);
    assert.equal(await readFile(resolve(root, 'v2rayN-marker.txt'), 'utf8'), expected.marker);
  } finally { xray.kill('SIGTERM'); }
  await writeFile(resolve(deps, 'hysteria/app/cmd/static_proof_test.go'), hysteriaTest);
  await command('/usr/local/go/bin/go', ['test', './cmd', '-run', '^TestStaticProof1978$', '-count=1', '-v'], { cwd: resolve(deps, 'hysteria/app'), env: { ...process.env, STATIC_PROOF_ROOT: root, PATH: `/usr/local/go/bin:${process.env.PATH}` } });
  assert.equal(await readFile(resolve(root, 'hysteria-marker.txt'), 'utf8'), expected.marker);
  console.log('same Blob file -> real v2rayN/Xray and official HY2 Config/client -> literal marker: PASS. HY2 has extra private CA trust.');
}
async function identityProof(compilable) {
  const input = JSON.parse(await readFile(resolve(root, 'request.json'), 'utf8'));
  const call = async (path, method, body) => {
    const response = await fetch(base + path, { method, headers: { 'Content-Type': 'application/json' }, body: JSON.stringify(body) });
    return [response.status, await response.json()];
  };
  assert.equal((await call('/api/v1/clients/static-proof-client', 'PATCH', { vless_uuid: '22222222-2222-4222-8222-222222222222', hy2_auth: 'changed:%41+ 用户' }))[0], 200);
  const applied = await call('/api/v1/subscriptions/export', 'POST', input);
  assert.equal(applied[0], 200); assert.ok(applied[1].data.rows.every(r => r.identity.changed_since_source)); assert.ok(applied[1].data.artifact.content.includes('11111111-1111-4111-8111-111111111111'));
  const saved = await call('/api/v1/subscriptions/export', 'POST', { ...input, source: 'saved_draft' });
  if (compilable) {
    assert.equal(saved[0], 200); assert.equal(saved[1].ok, true);
    assert.ok(saved[1].data.artifact.content.includes('22222222-2222-4222-8222-222222222222'));
    assert.ok(saved[1].data.artifact.content.includes('changed%3A%2541%2B%20'));
    assert.ok(saved[1].data.rows.every((r, i) => r.source.unapplied && r.source.revision_id === null && r.source.draft_version === applied[1].data.rows[i].source.draft_version));
  } else assert.equal(saved[0], 500); // Existing managed-credential raw-patch invariant, never bypassed.
  await writeFile(resolve(root, 'identity-applied.json'), JSON.stringify(applied, null, 2)); await writeFile(resolve(root, 'identity-saved_draft.json'), JSON.stringify(saved, null, 2));
  console.log(compilable ? 'separate real normal-Push fixture: same DraftVersion, applied old auth, saved new UUID/HY2 auth and unapplied: PASS' : 'original array patch conflicts after identity edit -> saved compile fails, applied old auth remains: PASS');
}
