import assert from 'node:assert/strict';
import { spawn, spawnSync } from 'node:child_process';
import { readFile, writeFile, mkdir, access, copyFile, cp, symlink } from 'node:fs/promises';
import { appendFileSync } from 'node:fs';
import { resolve } from 'node:path';
import { createHash } from 'node:crypto';
import { pathToFileURL } from 'node:url';

const [mode, rootArgument, baseArgument, fixtureArgument, oracleArgument, caseArgument] = process.argv.slice(2);
let veBrowserNumber=0;
const generationProof = mode?.startsWith('vg-') ?? false;
if(generationProof)process.umask(0o077);
const encryptionProof = generationProof || (mode?.startsWith('ve-') ?? false);
const vePrefix = generationProof ? 'vg-' : 've-';
const veTaskRoot = generationProof ? '.local/vless-encryption-generation' : '.local/pm15-vless-encryption-2171';
const veInputPath = encryptionProof && fixtureArgument ? resolve(fixtureArgument) : null;
const veInput = veInputPath ? JSON.parse(await readFile(veInputPath, 'utf8')) : null;
const veCase = veInput?.cases.find(c => c.case_id === caseArgument);
const veOraclePath = encryptionProof && oracleArgument ? resolve(oracleArgument) : null;
const veShort = generationProof ? process.env.XUI_VG_SHORT_ROOT : process.env.XUI_VE_SHORT_ROOT ?? (veCase?.ports.ssh===32271 ? '/tmp/xui-ve-2171-pm' : '/tmp/xui-ve-2171-worker');
if (generationProof) assert.ok(['/work/xui/.local/vg2174w','/work/xui/.local/vg2174p'].includes(veShort));
if (encryptionProof && !generationProof) assert.ok(['/tmp/xui-ve-2171-worker','/tmp/xui-ve-2171-pm'].includes(veShort));
const veSocketRoot = generationProof ? resolve(veShort, 'uds') : veShort;
const vgTemplate = generationProof && veOraclePath ? JSON.parse(await readFile(veOraclePath, 'utf8')) : null;
let vgExpected = null;
let veOracle = !generationProof && veOraclePath ? JSON.parse(await readFile(veOraclePath, 'utf8')).cases[caseArgument] : null;
if (encryptionProof && !['ve-deps','vg-deps'].includes(mode)) {
 assert.equal(veInput?.schema, generationProof ? 'xui-vless-generation/v1' : 'xui-ve-proof/v1'); assert.ok(veCase && (generationProof ? vgTemplate : veOracle), 'explicit fixture/oracle/case required');
 if(generationProof){assert.equal(vgTemplate.schema,'xui-vless-generation-expected/v1');assert.equal(vgTemplate.case_id,caseArgument);assert.equal(veCase.core_version,'26.7.28');}
}
const allClientsProof = mode?.startsWith('all-clients-') ?? false;
const fixturePath = allClientsProof && fixtureArgument ? resolve(fixtureArgument) : null;
const fixture = fixturePath ? JSON.parse(await readFile(fixturePath, 'utf8')) : null;
const nativeProof = mode?.startsWith('native-') ?? false;
const fileProof = mode?.startsWith('file-') ?? false;
const transportProof = mode?.startsWith('transport-') ?? false;
const base = baseArgument ?? (allClientsProof ? 'http://127.0.0.1:21986' : nativeProof ? 'http://127.0.0.1:21984' : fileProof ? 'http://127.0.0.1:21982' : transportProof ? 'http://127.0.0.1:21980' : 'http://127.0.0.1:21978');
const root = resolve(rootArgument ?? (allClientsProof ? '.local/all-clients-export/p1' : nativeProof ? '.local/xray-client-json/p1' : fileProof ? '.local/subscription-file-import/proof' : transportProof ? '.local/vless-transport-links-1980/proof' : '.local/static-links-1978/proof'));
if (nativeProof) assert.ok(root.startsWith(resolve('.local/xray-client-json') + '/'), 'native materials must stay in this task directory');
if (fileProof) assert.ok(root.startsWith(resolve('.local/subscription-file-import') + '/'), 'file materials must stay in this task directory');
if (transportProof) assert.ok(root.startsWith(resolve('.local/vless-transport-links-1980') + '/'), 'transport materials must stay in this task directory');
if (allClientsProof) assert.ok(root.startsWith(resolve('.local/all-clients-export') + '/'), 'batch materials stay in this task directory');
const deps = resolve(encryptionProof ? veTaskRoot+'/deps' : allClientsProof ? '.local/all-clients-export/deps' : nativeProof ? '.local/xray-client-json/deps' : fileProof ? '.local/subscription-file-import/deps' : transportProof ? '.local/vless-transport-links-1980/deps' : '.local/static-links-1978/deps');
const vgProotCommit='25dc6a3134891f98a79f57ce1c2c1b23ff15cad1';
const vgProot=resolve(deps,'proot-'+vgProotCommit,'src/proot');
const nodeID = encryptionProof ? veCase?.node_id : allClientsProof ? fixture?.node_id : nativeProof ? 'xray-client-node-1984' : fileProof ? 'subscription-file-node-1982' : transportProof ? 'vless-transport-node-1980' : 'static-proof-node-1978';
const apiPort = encryptionProof ? veCase?.ports.api : allClientsProof ? 23286 : nativeProof ? 23284 : fileProof ? 23282 : transportProof ? 23380 : 23278;
const markerPort = encryptionProof ? veCase?.ports.marker : allClientsProof ? 23386 : nativeProof ? 23384 : fileProof ? 23382 : transportProof ? 23480 : 23378;

// Private build overlay adds observation only; production main, root and poll
// are otherwise preserved. No SQL values or credentials enter this trace.
const traceHarness = `
var staticTraceMu sync.Mutex
func staticTrace(value any) {
 staticTraceMu.Lock();defer staticTraceMu.Unlock()
 b:=make([]byte,64);n:=runtime.Stack(b,false);fields:=strings.Fields(string(b[:n]));value.(map[string]any)["goroutine"]=fields[1]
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
 if r.URL.Path!="/api/v1/subscriptions/export" && r.URL.Path!="/api/v1/subscriptions/export/all-clients"{handler.ServeHTTP(w,r);return}
 staticTrace(map[string]any{"kind":"export_begin","at":time.Now().UTC()});handler.ServeHTTP(w,r)
 staticTrace(map[string]any{"kind":"export_end","at":time.Now().UTC()})
}))}
`;

const browserScript = "import { chromium } from '../deps/browser/node_modules/playwright/index.mjs';\nimport assert from 'node:assert/strict';\nimport {readFile,writeFile} from 'node:fs/promises';\nconst root=process.argv[2];const req=JSON.parse(await readFile(root+'/request.json','utf8'));\nconst browser=await chromium.launch({executablePath:'/usr/bin/google-chrome',headless:true,args:['--no-sandbox']});const page=await browser.newPage({acceptDownloads:true});page.setDefaultTimeout(30000);\nconst exports=[];page.on('response',async r=>{if(r.url().endsWith('/subscriptions/export')) exports.push(await r.json())});\nawait page.goto('http://127.0.0.1:21978/clients');await page.getByRole('button',{name:'Select Client static-proof-client',exact:true}).click();await page.getByLabel('Saved Node',{exact:true}).selectOption('static-proof-node-1978');\nawait page.getByRole('button',{name:'Export static links',exact:true}).click();\nfor(const s of req.selection){await page.getByLabel('Export host '+s.inbound_id,{exact:true}).fill(s.advertised.host);await page.getByLabel('Export port '+s.inbound_id,{exact:true}).fill(String(s.advertised.port));await page.getByLabel('Export sni '+s.inbound_id,{exact:true}).fill(s.tls.server_name);await page.getByLabel('Export pin '+s.inbound_id,{exact:true}).fill(s.tls.pin_sha256);}\nawait page.getByRole('button',{name:'Preview static links',exact:true}).click();await page.getByLabel('Preview URI vless-proof-1978',{exact:true}).waitFor();\nconst [download]=await Promise.all([page.waitForEvent('download'),page.getByRole('button',{name:'Download xui-links.txt',exact:true}).click()]);await download.saveAs(root+'/browser-links.txt');\nassert.equal(exports.length,1);const bytes=await readFile(root+'/browser-links.txt');assert.equal(bytes.toString(),exports[0].data.artifact.content);assert.equal(bytes.toString(),(await Promise.all(req.selection.map(s=>page.getByLabel('Preview URI '+s.inbound_id,{exact:true}).textContent()))).join('\\n')+'\\n');\nawait writeFile(root+'/browser-response.json',JSON.stringify(exports[0],null,2));await page.getByLabel('Export port vless-proof-1978',{exact:true}).fill('23079');assert.equal(await page.getByRole('button',{name:'Download xui-links.txt',exact:true}).isDisabled(),true);\nawait page.getByLabel('Export source',{exact:true}).selectOption('saved_draft');assert.equal(await page.getByRole('button',{name:'Download xui-links.txt',exact:true}).isDisabled(),true);\nawait page.getByRole('button',{name:'Save Binding',exact:true}).click();await page.getByRole('dialog',{name:'Static links export'}).waitFor({state:'hidden'});\nawait writeFile(root+'/browser-proof.json',JSON.stringify({download:download.suggestedFilename(),bytes:bytes.length,export_posts:exports.length,artifact_matches_preview_and_blob:true,input_change_invalidates:true,source_change_invalidates:true,binding_save_invalidates:true},null,2));\nconsole.log('embedded SPA/Clients/default-applied/preview/Blob same bytes/one POST/invalidates: PASS');await browser.close();\n";
const v2rayNProgram = "using ServiceLib;\nvar root=Path.GetFullPath(args[0]);\nDirectory.SetCurrentDirectory(root);\nvar data=Path.Combine(root,\"v2rayn-data\");Directory.CreateDirectory(data);\nEnvironment.SetEnvironmentVariable(\"XDG_DATA_HOME\",data);\nEnvironment.SetEnvironmentVariable(Global.LocalAppData,\"1\");\nvar uri=File.ReadAllLines(Path.Combine(root,\"browser-links.txt\"))[0];\nvar node=VLESSFmt.Resolve(uri,out var message) ?? throw new Exception(message);\nif(node.Password!=\"11111111-1111-4111-8111-111111111111\"||node.Address!=\"127.0.0.1\"||node.Port!=23078||node.GetProtocolExtra().Flow!=\"xtls-rprx-vision\"||node.StreamSecurity!=\"tls\"||node.Sni!=\"static-links-1978.xui.test\"||node.Alpn!=\"http/1.1\"||node.CertSha==\"\") throw new Exception(\"literal consumed profile mismatch\");\nnode.IndexId=\"static-proof\";\nif(!AppManager.Instance.InitApp())throw new Exception(\"InitApp failed\");\nvar config=AppManager.Instance.Config;\nconfig.Inbound[0].LocalPort=23478;\nconfig.GuiItem.EnableStatistics=false;\nconfig.GuiItem.DisplayRealTimeSpeed=false;\nvar built=await CoreConfigContextBuilder.Build(config,node);\nif(!built.Success)throw new Exception(\"CoreConfigContextBuilder failed\");\nvar generated=new CoreConfigV2rayService(built.Context).GenerateClientConfigContent();\nif(!generated.Success)throw new Exception(generated.Msg);\nvar text=generated.Data?.ToString()??throw new Exception(\"empty generated config\");\nFile.WriteAllText(Path.Combine(root,\"v2rayN-config.json\"),text);\nFile.WriteAllText(Path.Combine(root,\"v2rayN-profile.json\"),JsonUtils.Serialize(node));\nConsole.WriteLine(\"pinned v2rayN VLESSFmt.Resolve -> InitApp/real Config -> CoreConfigContextBuilder.Build -> GenerateClientConfigContent: PASS\");\n";
const hysteriaTest = "package cmd\nimport (\n \"context\"\n \"encoding/json\"\n \"io\"\n \"net\"\n \"net/http\"\n \"os\"\n \"path/filepath\"\n \"strings\"\n \"testing\"\n \"time\"\n \"github.com/apernet/hysteria/core/v2/client\"\n)\nfunc TestStaticProof1978(t *testing.T) {\n root:=os.Getenv(\"STATIC_PROOF_ROOT\");if root==\"\" {t.Fatal(\"STATIC_PROOF_ROOT required\")}\n data,err:=os.ReadFile(filepath.Join(root,\"browser-links.txt\"));if err!=nil{t.Fatal(err)}\n lines:=strings.Split(strings.TrimSuffix(string(data),\"\\n\"),\"\\n\")\n c:=clientConfig{Server:lines[1],TLS:clientConfigTLS{CA:filepath.Join(root,\"proof-ca.crt\")}}\n cfg,err:=c.Config();if err!=nil{t.Fatal(err)}\n if c.Auth!=\"proof:%41:@/?#+ 空格/用户\"||c.Obfs.Salamander.Password!=\" psk:%41+ 空格/用户 \"||c.Server!=\"127.0.0.1:23178\"||c.TLS.SNI!=\"static-links-1978.xui.test\"||c.TLS.Insecure||c.TLS.PinSHA256==\"\" {t.Fatal(\"literal consumed HY2 fields mismatch\")}\n b,_:=json.Marshal(map[string]any{\"auth\":c.Auth,\"password\":c.Obfs.Salamander.Password,\"server\":c.Server,\"sni\":c.TLS.SNI,\"insecure\":c.TLS.Insecure,\"pin\":c.TLS.PinSHA256,\"obfs\":c.Obfs.Type,\"extra_ca\":c.TLS.CA});os.WriteFile(filepath.Join(root,\"hysteria-consumed.json\"),b,0600)\n hy,_,err:=client.NewClient(cfg);if err!=nil{t.Fatal(err)};defer hy.Close()\n httpc:=http.Client{Timeout:10*time.Second,Transport:&http.Transport{DialContext:func(_ context.Context,_,address string)(net.Conn,error){return hy.TCP(address)}}}\n response,err:=httpc.Get(\"http://127.0.0.1:23378/marker\");if err!=nil{t.Fatal(err)};defer response.Body.Close();marker,err:=io.ReadAll(response.Body);if err!=nil||string(marker)!=\"xui-static-links-proof-1978\"{t.Fatal(\"marker mismatch\",err)}\n os.WriteFile(filepath.Join(root,\"hysteria-marker.txt\"),marker,0600)\n t.Log(\"official server URI -> Config -> client.NewClient -> real marker PASS; extra private CA trust disclosed\")\n}\n";

if (mode === 've-receipt') { await vePersistentReceipt(); await veBinaryReceipt(); await writeFile(resolve(root,'receipt-completion.json'),JSON.stringify({...await veCapacity('receipt-complete'),read_existing_source_originals:true},null,2)); process.exit(0); }
if (mode === 'vg-deps') { await veDependencies(); process.exit(0); }
if (mode === 'vg-proof') { await serve(); process.exit(0); }
if (mode === 've-proof') { await serve(); }
if (mode === 've-deps') { await veDependencies(); process.exit(0); }
if (mode === 've-seam') { await veSeam(); process.exit(0); }
if (mode === 'all-clients-deps') { await allClientsWebDependencies(); await nativeDependencies(); process.exit(0); }
if (mode === 'all-clients-source-receipt') { await allClientsPersistentSourceReceipt(); process.exit(0); }
if (mode === 'all-clients-test-ui') { await testUI(); process.exit(0); }
if (mode === 'all-clients-proof') { assert.ok(fixture, 'private fixture input required'); await serve(); }
if (mode === 'native-deps') { await nativeDependencies(); process.exit(0); }
if (mode === 'native-test-ui') { await testUI(); process.exit(0); }
if (mode === 'native-proof') { await serve(); }
if (mode === 'native-prepare') { await command('/usr/local/go/bin/go', ['run', './tools/static-links-proof/prepare.go', 'native-prepare', root]); process.exit(0); }
if (mode === 'file-deps') { await dependencies(); process.exit(0); }
if (mode === 'file-test-ui') { await testUI(); process.exit(0); }
if (mode === 'file-request') { await fileRequest(); process.exit(0); }
if (mode === 'file-consumers') { await fileConsumers(); process.exit(0); }
if (mode === 'file-proof') { await serve(); }
if (mode === 'transport-deps') { await dependencies(); process.exit(0); }
if (mode === 'transport-test-ui') { await testUI(); process.exit(0); }
if (mode === 'transport-consumers') { await transportConsumers(); process.exit(0); }
if (mode === 'transport-browser') { await transportBrowserProof(); process.exit(0); }
if (mode === 'transport-request') { await transportRequest(); process.exit(0); }
if (mode === 'transport-prepare') { await command('/usr/local/go/bin/go', ['run', './tools/static-links-proof/prepare.go', 'transport-prepare', root]); process.exit(0); }
if (mode === 'transport-proof') { await serve(); }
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
  const veBudget = encryptionProof ? await veCapacity('before-production') : null;
  if (allClientsProof) await assertAllClientsPortsFree();
  if (nativeProof) await assertNativePortsFree();
  if (transportProof) await assertTransportPortsFree();
  if (fileProof) {
    await assertFilePortsFree();
    await writeFile(root+'.ports-before.json',JSON.stringify({tcp_ports:[21882,21982,23082,23182,23282,23382,23482],udp_port:23182,bind_checks_passed:true,checked_at:new Date().toISOString()},null,2));
  }
  const children = [];
  const stopped = new Promise(r => { process.once('SIGTERM', r); process.once('SIGINT', r); });
  const run = (program, args, options = {}) => {
    const r = spawnSync(program, args, { stdio: 'inherit', ...options });
    if(encryptionProof) console.log(JSON.stringify({program,args,exit:r.status}));
    assert.equal(r.status, 0, `${program} failed`);
  };
  const start = async (program, args, name, options = {}) => {
    const { open } = await import('node:fs/promises');
    const log = await open(resolve(root, `${name}.log`), 'a', 0o600);
    const child = spawn(program, args, { ...options, detached: true, stdio: ['ignore', log.fd, log.fd] });
    children.push(child);
    if(encryptionProof) await writeFile(resolve(root,`${name}-${child.pid}.pid.json`),JSON.stringify({pid:child.pid,uid:process.getuid(),program,args,purpose:name,at:new Date().toISOString()}));
    await log.close();
    return child;
  };
  const waitFor = async fn => {
    for (let i = 0; i < 300; i++) { if (await fn()) return; await new Promise(r => setTimeout(r, 100)); }
    throw new Error('fixture did not become ready');
  };
  const exists = async path => { try { await access(path); return true; } catch { return false; } };
  if (mode !== 'proof-identity' && !nativeProof && !allClientsProof && !encryptionProof) {
    await command('npm', ['run', 'build'], { cwd: resolve('web') });
    await cp(resolve('web/dist'), resolve('internal/controller/app/spa/dist'), { recursive: true });
    await command('/usr/local/go/bin/go', ['build', '-o', resolve('web/xpanel-controller'), './cmd/xpanel-controller']);
  }
  run('/usr/local/go/bin/go', ['run', './tools/static-links-proof/prepare.go', ...(encryptionProof ? [vePrefix+'prepare'] : allClientsProof ? ['all-clients-prepare'] : nativeProof ? ['native-prepare'] : fileProof ? ['file-prepare'] : transportProof ? ['transport-prepare'] : mode === 'proof-identity' ? ['identity'] : []), root, ...(encryptionProof ? [veInputPath,veCase.case_id] : allClientsProof ? [fixturePath] : [])]);
  if (encryptionProof) {
    await writeFile(resolve(root,'capacity.json'),JSON.stringify(veBudget,null,2));
    await veSourceReceipt();
    await copyFile(veInputPath,resolve(root,'input.json'));await copyFile(veOraclePath,resolve(root,'oracle.json'));
    if(generationProof){const target=resolve(veTaskRoot,veShort.endsWith('vg2174w')?'.':'short');await mkdir(target,{recursive:true,mode:0o700});const {readlink}=await import('node:fs/promises');try{assert.equal(await readlink(veShort),target)}catch(e){if(e.code!=='ENOENT')throw e;await symlink(target,veShort)}await mkdir(veSocketRoot,{recursive:true,mode:0o700});for(const name of ['s','cm'])assert.ok(Buffer.byteLength(resolve(target,'uds',name))<108,'expanded UDS path must fit the kernel and proot');}
    else await mkdir(veShort,{recursive:true,mode:0o700});
    const {chmod,stat}=await import('node:fs/promises');
    if(generationProof)assert.equal((await stat(veShort)).mode&0o007,0,'task directory must remain private; preserve its assigned ACL');else await chmod(veShort,0o700);
  }
  if (allClientsProof || nativeProof || transportProof || fileProof) {
    await copyFile(resolve(deps, 'versions.json'), resolve(root, 'versions.json'));
    const crt = await readFile(resolve(root, 'node/var/lib/xui/proof-server.crt'), 'utf8');
    const der = Buffer.from(crt.replace(/-----[^-]+-----/g, '').replace(/\s/g, ''), 'base64');
    const literal = JSON.parse(await readFile(resolve(root, 'expected.json'), 'utf8'));
    assert.equal(createHash('sha256').update(der).digest('hex'), literal.pin_sha256);
  }
  const gitHead = spawnSync('git', ['rev-parse', 'HEAD'], { encoding: 'utf8' }); assert.equal(gitHead.status, 0);
  const gitStatus = spawnSync('git', ['status', '--porcelain'], { encoding: 'utf8' }); assert.equal(gitStatus.status, 0);
  await writeFile(resolve(root, 'proof-head.json'), JSON.stringify({ head: gitHead.stdout.trim(), tracked_status: gitStatus.stdout, mode, started_at: new Date().toISOString() }, null, 2));
  for (const name of ['xnode', 'xnode-agent']) run('/usr/local/go/bin/go', ['build', '-o', resolve(root, name), `./cmd/${name}`], { env: { ...process.env, CGO_ENABLED: '0' } });
  run('/usr/local/go/bin/go', ['build', '-o', resolve(root, 'prepare'), './tools/static-links-proof/prepare.go']);
  run(resolve(root, 'prepare'), [encryptionProof ? vePrefix+'node-init' : allClientsProof ? 'all-clients-node-init' : nativeProof ? 'native-node-init' : fileProof ? 'file-node-init' : transportProof ? 'transport-node-init' : 'node-init', root, ...(encryptionProof ? [veInputPath,veCase.case_id] : allClientsProof ? [fixturePath] : [])]);
  const nodeRoot = resolve(root, 'node');
  await mkdir(resolve(nodeRoot, 'etc/xui/agent'), { recursive: true });
  const cfg = { traffic_interval: '1s', state_db_path: resolve(nodeRoot, 'var/lib/xui/state.db'), ipc_socket_path: encryptionProof ? resolve(veSocketRoot,'s') : resolve(nodeRoot, 's'), core: { type: 'xray', api_address: `127.0.0.1:${apiPort}` } };
  await writeFile(resolve(nodeRoot, 'etc/xui/agent/config.json'), JSON.stringify(cfg), { mode: 0o600 });
  await mkdir(resolve(root, 'service/native'), { recursive: true });
  const core = encryptionProof ? resolve(deps, veCase.core_version, 'xray') : resolve(deps, 'xray/xray');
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
   s=socket.create_connection(('127.0.0.1',${apiPort}),.05);s.close();(r/'pid').write_text(str(process.pid));sys.exit(0)
  except OSError: time.sleep(.01)
 process.kill();sys.exit(9)
else: sys.exit(11)
`;
  const env = { ...process.env, GODEBUG: 'asyncpreemptoff=1', PATH: `${resolve(deps, 'proot-25dc6a3134891f98a79f57ce1c2c1b23ff15cad1/src')}:${resolve(root, 'service')}:/usr/local/go/bin:${process.env.PATH}`, XUI_STATIC_SERVICE_ROOT: resolve(root, 'service'), XUI_STATIC_UNIT: resolve(nodeRoot, 'etc/systemd/system/xray.service'), XUI_STATIC_COMMAND_SOCKET: encryptionProof ? resolve(veSocketRoot,'cm') : resolve(root, 'cm') };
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
      const began = new Date().toISOString();
      const command = spawnSync(resolve(root, 'service/native', name), args, { env, encoding: 'utf8' });
      if(generationProof)appendFileSync(resolve(root,'service-commands.jsonl'),JSON.stringify({began,ended:new Date().toISOString(),name,args,status:command.status,signal:command.signal,stdout:command.stdout,stderr:command.stderr})+'\n');
      socket.end(JSON.stringify({ status: command.status ?? 1, stdout: command.stdout, stderr: command.stderr }));
    });
  });
  const binds = ['-b', `${resolve(nodeRoot, 'etc/xui/agent')}:/etc/xui/agent`, '-b', `${resolve(nodeRoot, 'etc/systemd/system')}:/etc/systemd/system`];
  const originalMain = resolve('cmd/xpanel-controller/main.go');
  const tracedMain = resolve(root, 'controller-trace.go');
  const mainSource=await readFile(originalMain,'utf8');
  const imports=['encoding/json','net/http','runtime','sync','modernc.org/sqlite'].filter(name=>!mainSource.includes('"'+name+'"')).map(name=>' "'+name+'"').join('\n');
  let traceSource=mainSource.replace('import (','import (\n'+imports);
  const currentStart='go func(c *app.Controller) { finished <- app.StartController(generationCtx, c) }(controller)';
  if(traceSource.includes(currentStart))traceSource=traceSource.replace(currentStart,'controller.HTTPServer = staticTraceServer{controller.HTTPServer}\n'+currentStart);
  else {assert.ok(traceSource.includes('return app.StartController(ctx, controller)'));traceSource=traceSource.replace('return app.StartController(ctx, controller)','controller.HTTPServer = staticTraceServer{controller.HTTPServer}\n return app.StartController(ctx, controller)');}
  await writeFile(tracedMain,traceSource+traceHarness);
  const replace = { [originalMain]: tracedMain };
  if (nativeProof || allClientsProof || encryptionProof) {
    // Keep generated SPA assets in this task; overlay the standard embed staging.
    await command('npm', ['run', 'typecheck'], { cwd: resolve('web') });
    const dist = resolve(deps, 'spa/dist');
    await command(process.execPath, [resolve('web/node_modules/vite/bin/vite.js'), 'build', '--outDir', dist, '--emptyOutDir'], { cwd: resolve('web') });
    const { readdir } = await import('node:fs/promises');
    async function assets(directory, relative = '') {
      for (const entry of await readdir(directory, { withFileTypes: true })) {
        const path = relative + entry.name;
        if (entry.isDirectory()) await assets(resolve(directory, entry.name), path + '/');
        else replace[resolve('internal/controller/app/spa/dist', path)] = resolve(directory, entry.name);
      }
    }
    await assets(dist);
  }
  if (encryptionProof) {const productionReplace={...replace};delete productionReplace[originalMain];await writeFile(resolve(root,'normal-overlay.json'),JSON.stringify({Replace:productionReplace}));await command('/usr/local/go/bin/go',['build','-overlay',resolve(root,'normal-overlay.json'),'-o',resolve(root,'controller'),'./cmd/xpanel-controller']);}
  const overlay = resolve(root, 'overlay.json'); await writeFile(overlay, JSON.stringify({ Replace: replace }));
  if(!generationProof)await command('/usr/local/go/bin/go', ['build', '-overlay', overlay, '-o', resolve(root, 'controller-trace'), './cmd/xpanel-controller']);
  env.XUI_STATIC_TRACE = resolve(root, 'db-trace.jsonl');
  let marker;
  try {
    if(encryptionProof) await writeFile(resolve(root,'capacity-before-run.json'),JSON.stringify(await veCapacity('before-run'),null,2));
    await new Promise(r => commandServer.listen(env.XUI_STATIC_COMMAND_SOCKET, r));
    await start(generationProof?vgProot:'proot', [...binds, resolve(root, 'xnode-agent')], 'agent', { env });
    await waitFor(() => exists(cfg.ipc_socket_path));
    await start(resolve(root, 'prepare'), [encryptionProof ? vePrefix+'ssh' : allClientsProof ? 'all-clients-ssh' : nativeProof ? 'native-ssh' : fileProof ? 'file-ssh' : transportProof ? 'transport-ssh' : 'ssh', root, ...(encryptionProof ? [veInputPath,veCase.case_id] : allClientsProof ? [fixturePath] : [])], 'ssh', { env });
    await waitFor(() => exists(resolve(root, 'ssh-ready')));
    const { createServer } = await import('node:http');
    marker = createServer((req, res) => {
      if (encryptionProof && req.url === '/marker') {
        if(generationProof){appendFileSync(resolve(root,'marker-events.jsonl'),JSON.stringify({event:'request',at:new Date().toISOString(),remote_port:req.socket.remotePort})+'\n');res.once('finish',()=>appendFileSync(resolve(root,'marker-events.jsonl'),JSON.stringify({event:'finish',at:new Date().toISOString(),remote_port:req.socket.remotePort})+'\n'));}
        res.end(veCase.marker);return;
      }
      if ((nativeProof || allClientsProof) && ['/marker/vless', '/marker/hy2'].includes(req.url)) {
        const name = req.url.split('/').at(-1);
        writeFile(resolve(root, `marker-server-${name}.json`), JSON.stringify({ url: req.url, at: new Date().toISOString(), remote: req.socket.remoteAddress }));
        res.end(allClientsProof ? `xui-all-clients-1986-${name}` : `xui-xray-client-json-1984-${name}`); return;
      }
      if (transportProof && ['/marker/ws', '/marker/grpc', '/marker/xhttp'].includes(req.url)) {
        const name = req.url.split('/').at(-1);
        writeFile(resolve(root, `marker-server-${name}.json`), JSON.stringify({ url: req.url, at: new Date().toISOString(), remote: req.socket.remoteAddress }));
        res.end(`xui-vless-transport-proof-1980-${name}`); return;
      }
      if (req.url !== '/marker') { res.writeHead(404);res.end();return; } res.end(fileProof ? 'xui-subscription-file-proof-1982' : 'xui-static-links-proof-1978');
    });
    if(generationProof)marker.on('connection',socket=>appendFileSync(resolve(root,'marker-events.jsonl'),JSON.stringify({event:'connection',at:new Date().toISOString(),remote_port:socket.remotePort})+'\n'));
    await new Promise(r => marker.listen(markerPort, '127.0.0.1', r));
    let controllerProcess = await start(resolve(root, generationProof ? 'controller' : 'controller-trace'), ['-config', resolve(root, 'controller.json')], 'controller', { env });
    await waitFor(async () => { try { return (await fetch(`${base}/api/v1/clients`)).status === 200; } catch { return false; } });
    const before = await (await fetch(`${base}/api/v1/subscriptions/export`, { method: 'POST', headers: { 'Content-Type': 'application/json' }, body: await readFile(resolve(root, 'request.json'), 'utf8') })).json();
    if (allClientsProof || nativeProof || fileProof) await writeFile(resolve(root,'before-applied-response.json'),JSON.stringify(before,null,2));
    assert.equal(before.data.artifact, null);assert.equal(before.data.rows[0].source, null);
    if(generationProof) {
      await vgBrowserSave('x');
      await new Promise((ok,reject)=>{controllerProcess.once('exit',ok);controllerProcess.once('error',reject);process.kill(-controllerProcess.pid,'SIGTERM')});
      const previousPID=controllerProcess.pid;
      controllerProcess=await start(resolve(root,'controller'),['-config',resolve(root,'controller.json')],'controller-reopened',{env});
      assert.notEqual(controllerProcess.pid,previousPID);
      await waitFor(async()=>{try{return (await fetch(`${base}/api/v1/clients`)).status===200}catch{return false}});
      await vgReread();
    }
    else if (encryptionProof) await veBrowserSave('x');
    const accepted = generationProof ? await vgBrowserPush() : await (await fetch(`${base}/api/v1/nodes/${nodeID}/push`, { method: 'POST', headers: { 'Content-Type': 'application/json' }, body: '{}' })).json();
    await writeFile(resolve(root, 'push-accepted.json'), JSON.stringify(accepted, null, 2));
    assert.equal(accepted.ok, true);
    const taskID = accepted.data.id;
    let task;
    await waitFor(async () => { task = await (await fetch(`${base}/api/v1/tasks/${encodeURIComponent(taskID)}`)).json();return ['succeeded', 'failed'].includes(task.data.status); });
    await writeFile(resolve(root, 'push-result.json'), JSON.stringify(task, null, 2));
    assert.equal(task.data.status, 'succeeded', JSON.stringify(task.data.payload));
    if (!nativeProof && !allClientsProof && !encryptionProof) {
    const probe = await start(process.execPath, ['tools/static-links-proof/run.mjs', fileProof ? 'file-request' : transportProof ? 'transport-request' : 'request', root, base], 'request');
    assert.equal(await new Promise(r => probe.once('exit', r)), 0);
    }
    console.log('normal Controller/Node/SSH/SFTP/CLI/UDS/Agent/Push: PASS; fixture running', root);
    console.log('Private proot isolates canonical Agent config/unit paths; native service-command server controls actual Core/proc/API. Not host systemd/Bootstrap proof.');
    if (encryptionProof) {
      const stop = async p => {if(p.exitCode!==null||p.signalCode!==null)return;process.kill(-p.pid,'SIGTERM');await new Promise(r=>p.once('exit',r));};
      if(generationProof){
        await veBrowserExport('x','applied','browser-x');
        const first=await veTraffic(resolve(root,'browser-x.json'),'blob-first',start,stop);assert.equal(first.status,0);assert.equal(first.stdout,veCase.marker);
        await writeFile(resolve(root,'first-seam.json'),JSON.stringify({random_response:true,original_basic_save_compile:true,web_push:taskID,blob_sha256:createHash('sha256').update(await readFile(resolve(root,'browser-x.json'))).digest('hex'),core:veCase.core_version,marker:true}));
        console.log('vg first real random Basic/Save/Compile/web Push/Blob/Core marker: PASS');
        await veNativeConsumption(start,stop);
        await vgBrowserSave('y');
        await veBrowserExport('x','applied','after-save-applied-x');await veBrowserExport('y','saved_draft','after-save-draft-y');
        await vgCoreObservation('after-save-y');
        await writeFile(resolve(root,'production-proof.json'),JSON.stringify({case_id:veCase.case_id,normal_controller:true,web_push:taskID,new_controller_pid:controllerProcess.pid,source_separation:true}));
      } else {
      await veBrowserExport('x','applied','browser-x');
      await veNativeConsumption(start,stop);
      await veBrowserSave('y');
      await veBrowserExport('x','applied','after-save-applied-x');
      await veBrowserExport('y','saved_draft','after-save-draft-y');
      await veFormatProof();
      await stop(controllerProcess);
      controllerProcess=await start(resolve(root,'controller-trace'),['-config',resolve(root,'controller.json')],'controller-reopened',{env});
      await waitFor(async()=>{try{return (await fetch(`${base}/api/v1/clients`)).status===200}catch{return false}});
      await veBrowserExport('x','applied','reopened-applied-x');
      await veBrowserExport('y','saved_draft','reopened-draft-y');
      await veBlockedProof();
      await writeFile(resolve(root,'production-proof.json'),JSON.stringify({case_id:veCase.case_id,normal_save_compile_binding:true,original_push_task:taskID,push_status:task.data.status,original_blob_consumed:true,source_separation:true,new_controller_pid:controllerProcess.pid,new_browser_per_read:true,db_key_reused:true},null,2));
      }
    }
    else if (allClientsProof) { await allClientsBrowserProof(); await nativeConsumers(); }
    else if (nativeProof) { await nativeBrowserProof(); await nativeConsumers(); }
    else if (fileProof) { await fileBrowserProof(); await fileConsumers(); }
    else if (transportProof) { await transportBrowserProof(); await transportConsumers(); }
    else if (mode === 'proof') { await browserProof(); await consumers(); await identityProof(false); }
    else if (mode === 'proof-identity') { await identityProof(true); }
    else { await stopped; }
    if (!generationProof && (mode === 'proof' || allClientsProof || nativeProof || transportProof || fileProof || encryptionProof)) await waitFor(async () => (await readFile(env.XUI_STATIC_TRACE, 'utf8')).split('\n').filter(Boolean).map(v => JSON.parse(v)).some(v => v.kind === 'write' && v.stack.some(s => s.includes('NodeSnapshotPoller).PollNode'))));
    marker.close();
  } finally {
    marker?.close();
    commandServer.close();
    for (const child of children.reverse()) { try { process.kill(-child.pid, 'SIGTERM'); } catch (error) { if (error.code !== 'ESRCH') throw error; } }
    try { const pid = Number(await readFile(resolve(root, 'service/pid'), 'utf8'));if (pid) process.kill(pid, 'SIGTERM'); } catch {}
    await Promise.all(children.map(child => child.exitCode !== null || child.signalCode !== null ? undefined : new Promise(r => child.once('exit', r))));
    if(encryptionProof) await writeFile(resolve(root,'process-cleanup.json'),JSON.stringify({at:new Date().toISOString(),...await veCapacity('process-cleanup'),children:children.map(c=>({pid:c.pid,exit:c.exitCode,signal:c.signalCode}))},null,2));
  }
  if(generationProof){
    await command(resolve(root,'prepare'),['vg-receipt',root,veInputPath,veCase.case_id]);
    await vgPersistentReceipt();await veBinaryReceipt();
    await writeFile(resolve(root,'cleanup.json'),JSON.stringify({...await veCapacity('after-production'),children:children.map(c=>({pid:c.pid,exit:c.exitCode,signal:c.signalCode}))},null,2));return;
  }
  const trace = (await readFile(env.XUI_STATIC_TRACE, 'utf8')).trim().split('\n').map(v => JSON.parse(v));
  const writes = trace.filter(v => v.kind === 'write');
  assert.ok(!writes.some(v => v.stack.some(s => s.includes('/controller/export.') || s.includes('/httpapi/export.'))));
  assert.equal(trace.filter(v => v.kind === 'export_begin').length, trace.filter(v => v.kind === 'export_end').length);
  const requestGoroutines = new Set(trace.filter(v => v.kind === 'export_begin').map(v => v.goroutine));
  const spans = trace.filter(v => v.kind === 'export_begin').map(begin => ({ begin, end: trace.find(v => v.kind === 'export_end' && v.goroutine === begin.goroutine && v.at >= begin.at) }));
  assert.ok(spans.every(v => v.end));
  assert.ok(!writes.some(v => spans.some(s => v.goroutine === s.begin.goroutine && v.at >= s.begin.at && v.at <= s.end.at)), 'export HTTP goroutine must perform zero row writes during each request');
  const pollWrites = writes.filter(v => v.stack.some(s => s.includes('NodeSnapshotPoller).PollNode')));
  if (mode === 'proof' || allClientsProof || nativeProof || transportProof || fileProof || encryptionProof) assert.ok(pollWrites.length > 0, 'production polling must remain active and independently visible');
  assert.ok((await readFile(resolve(root, 'controller.log'), 'utf8')).includes('CONTROLLER_TRAFFIC_SYNC'), 'original production poll must execute');
  await writeFile(resolve(root, 'db-trace-summary.json'), JSON.stringify({ export_requests: trace.filter(v => v.kind === 'export_begin').length, export_stack_writes: 0, export_http_goroutine_writes: 0, export_goroutines: [...requestGoroutines], production_poll_writes: pollWrites.length, poll_tables: [...new Set(pollWrites.map(v => v.table))], total_writes: writes.length, row_data_recorded: false }, null, 2));
  if (encryptionProof) {
    await command(resolve(root,'prepare'),['ve-receipt',root,veInputPath,veCase.case_id]);
    await vePersistentReceipt();
    await veBinaryReceipt();
    await writeFile(resolve(root,'cleanup.json'),JSON.stringify({...await veCapacity('after-production'),children:children.map(c=>({pid:c.pid,exit:c.exitCode,signal:c.signalCode}))},null,2));
  }
  if (mode === 'proof') await command(process.execPath, ['tools/static-links-proof/run.mjs', 'proof-identity', root + '-identity', base]);
  if (allClientsProof) {
    await allClientsPersistentSourceReceipt();
    await assertAllClientsPortsFree();
    await writeFile(resolve(root, 'ports-released.json'), JSON.stringify({tcp_ports:[21886,21986,23086,23186,23286,23386,23486,23586],udp_port:23186,bind_checks_passed:true,children:children.map(c=>({pid:c.pid,exit:c.exitCode,signal:c.signalCode})),finished_at:new Date().toISOString()},null,2));
  }
  if (nativeProof) {
    await nativePersistentSourceReceipt();
    await assertNativePortsFree();
    await writeFile(resolve(root, 'ports-released.json'), JSON.stringify({tcp_ports:[21884,21984,23084,23184,23284,23384,23484,23584],udp_port:23184,bind_checks_passed:true,children:children.map(c=>({pid:c.pid,exit:c.exitCode,signal:c.signalCode})),finished_at:new Date().toISOString()},null,2));
  }
  if (fileProof) {
    await filePersistentSourceReceipt();
    await assertFilePortsFree();
    await writeFile(resolve(root,'ports-released.json'),JSON.stringify({tcp_ports:[21882,21982,23082,23182,23282,23382,23482],udp_port:23182,bind_checks_passed:true,finished_at:new Date().toISOString()},null,2));
  }
  process.exit(0);
}

async function command(program, args, options = {}) {
  const child = spawn(program, args, { stdio: 'inherit', ...options });
  const status = await new Promise((r, reject) => { child.once('error', reject); child.once('exit', r); });
  if(encryptionProof) console.log(JSON.stringify({program,args,exit:status}));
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
  if (!transportProof && !fileProof) await archive('apernet/hysteria', 'ca8fbd874fd6ca82413948de6dc5924405e103e1', resolve(deps, 'hysteria'));
  const xrayZip = resolve(deps, 'xray.zip'); await download('https://github.com/XTLS/Xray-core/releases/download/v26.7.28/Xray-linux-64.zip', xrayZip);
  assert.equal(createHash('sha256').update(await readFile(xrayZip)).digest('hex'), '8195d909f1109b8f3d99eefe401a3c451d7bf4af71f24d3815420f77e5dd2a40');
  await mkdir(resolve(deps, 'xray'), { recursive: true }); await command('unzip', ['-o', xrayZip, '-d', resolve(deps, 'xray')]);
  const installer = resolve(deps, 'dotnet-install.sh'); await download('https://dot.net/v1/dotnet-install.sh', installer);
  try { await access(resolve(deps, 'dotnet/dotnet')); } catch { await mkdir(resolve(deps, 'tmp'), { recursive: true }); await command('bash', [installer, '--version', '10.0.401', '--install-dir', resolve(deps, 'dotnet'), '--no-path'], { env: { ...process.env, TMPDIR: resolve(deps, 'tmp') } }); }
  await mkdir(resolve(deps, 'browser'), { recursive: true });
  await command('npm', ['install', '--prefix', resolve(deps, 'browser'), '--no-save', 'playwright@1.64.0']);
  await command(resolve(deps, 'xray/xray'), ['version']); await command(resolve(deps, 'dotnet/dotnet'), ['--version']);
  await writeFile(resolve(deps, 'versions.json'), JSON.stringify({ xray: { version: '26.7.28', commit: '5ca6f4b7d4dc20a881d4330e498892697627ec0c', zip_sha256: '8195d909f1109b8f3d99eefe401a3c451d7bf4af71f24d3815420f77e5dd2a40' }, v2rayN: { version: '7.25.4', commit: '7d6a967c18c697f28dc6917122ed3a4993fcf336' }, hysteria: transportProof || fileProof ? null : { version: 'app/v2.13.0', commit: 'ca8fbd874fd6ca82413948de6dc5924405e103e1' }, proot_commit: '25dc6a3134891f98a79f57ce1c2c1b23ff15cad1', dotnet_sdk: '10.0.401', browser: '/usr/bin/google-chrome' }, null, 2));
}
async function browserProof() {
  const path = resolve(root, 'browser-proof.mjs'); await writeFile(path, browserScript, { mode: 0o600 });
  await command(process.execPath, [path, root]);
}
async function testUI() {
  const { createServer } = await import(pathToFileURL(resolve('web/node_modules/vite/dist/node/index.js')));
  const renderer = await import(pathToFileURL(resolve('web/node_modules/react-test-renderer/index.js')));
  const vite = await createServer({ root: resolve('web'), server: { middlewareMode: true }, optimizeDeps: { noDiscovery: true, include: [] }, appType: 'custom' });
  try { if (allClientsProof) { const { testAddToZIPInput } = await vite.ssrLoadModule('/src/features/export/SubscriptionExportDialog.test.tsx'); await testAddToZIPInput(assert, renderer); const { testAllClientsExportDialog } = await vite.ssrLoadModule('/src/features/export/AllClientsExportDialog.test.tsx'); await testAllClientsExportDialog(assert, renderer); const { testStaticExportAllClients } = await vite.ssrLoadModule('/src/api/staticExportAllClients.test.ts'); await testStaticExportAllClients(assert); } const { testStaticExportDialog } = await vite.ssrLoadModule('/src/features/export/SubscriptionExportDialog.test.tsx'); await testStaticExportDialog(assert, renderer); if (nativeProof) { const { testStaticExportXray } = await vite.ssrLoadModule('/src/api/staticExportXray.test.ts'); await testStaticExportXray(assert); } console.log('component Blob/no-repeat/stale-input/Save/client/node token: PASS'); }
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

async function assertTransportPortsFree() {
  const { createServer } = await import('node:net');
  const ports = [21880, 21980, 23080, 23180, 23280, 23380, 23480, 23580, 23680, 23780];
  for (const port of ports) {
    const server = createServer();
    await new Promise((ok, reject) => { server.once('error', reject); server.listen(port, '127.0.0.1', ok); });
    await new Promise(ok => server.close(ok));
  }
}
async function transportRequest() {
  const input = JSON.parse(await readFile(resolve(root, 'request.json'), 'utf8'));
  const expected = JSON.parse(await readFile(resolve(root, 'expected.json'), 'utf8'));
  const response = await fetch(`${base}/api/v1/subscriptions/export`, { method: 'POST', headers: { 'Content-Type': 'application/json' }, body: JSON.stringify(input) });
  const body = await response.text();
  await writeFile(resolve(root, 'response-raw.json'), body);
  assert.equal(response.status, 200);
  const envelope = JSON.parse(body);
  assert.equal(envelope.ok, true);
  await assertTransportResult(envelope.data, expected);
  await writeFile(resolve(root, 'response.json'), JSON.stringify(envelope, null, 2));
  console.log('three final applied transport URIs/independent literal decoded values: PASS');
}
async function assertTransportResult(result, expected) {
  assert.equal(result.rows.length, 3);
  assert.ok(result.artifact);
  assert.equal(result.artifact.filename, 'xui-links.txt');
  assert.equal(result.artifact.media_type, 'text/plain; charset=utf-8');
  assert.equal(result.artifact.content, result.rows.map(v => v.uri).join('\n') + '\n');
  assert.ok(!result.artifact.content.startsWith('\ufeff'));
  const revision = result.rows[0].source.revision_id;
  for (let i = 0; i < 3; i++) {
    const row = result.rows[i], want = expected.rows[i];
    assert.equal(row.node_id, expected.node_id);assert.equal(row.inbound_id, want.id);
    assert.equal(row.source.kind, 'applied');assert.equal(row.source.unapplied, false);assert.equal(row.source.revision_id, revision);
    assert.equal(row.status, 'exportable');assert.equal(row.identity.changed_since_source, false);
    assert.equal(row.binding.present, true);assert.equal(row.binding.enabled, true);assert.equal(row.binding.selected, true);
    assert.equal(row.center_b.eligible, true);assert.equal(row.runtime.state, 'observed_allow');
    assert.equal(row.runtime.node_a.allowed, true);assert.equal(row.runtime.client_b.eligible, true);
    assert.equal(row.runtime.decision.client_allowed, true);
    assert.equal(row.endpoint.listen_port, want.port);assert.equal(row.endpoint.advertised_port, want.port);
    const uri = new URL(row.uri), q = uri.searchParams;
    assert.equal(decodeURIComponent(uri.username), expected.vless_uuid);assert.equal(uri.hostname, expected.host);assert.equal(Number(uri.port), want.port);
    assert.equal(q.get('encryption'), 'none');assert.equal(q.get('type'), want.type);assert.equal(q.get('security'), 'tls');
    assert.equal(q.get('sni'), expected.server_name);assert.equal(q.get('pcs'), expected.pin_sha256);assert.equal(q.get('alpn'), want.alpn.join(','));
    assert.equal(q.has('flow'), false);
    for (const field of ['host', 'path', 'mode', 'serviceName', 'authority']) if (want[field] !== undefined) assert.equal(q.get(field), want[field]);
    if (want.extra) assert.deepEqual(JSON.parse(q.get('extra')), want.extra);
  }
}
async function transportBrowserProof() {
  const browserModule = pathToFileURL(resolve(deps, 'browser/node_modules/playwright/index.mjs')).href;
  const script = `import { chromium } from ${JSON.stringify(browserModule)};
import assert from 'node:assert/strict';
import {readFile,writeFile} from 'node:fs/promises';
const root=process.argv[2],base=process.argv[3];const req=JSON.parse(await readFile(root+'/request.json','utf8'));
const browser=await chromium.launch({executablePath:'/usr/bin/google-chrome',headless:true,args:['--no-sandbox']});
try {
 const page=await browser.newPage({acceptDownloads:true});page.setDefaultTimeout(30000);
 const responses=[];const posts=[];
 page.on('request',r=>{if(r.url().endsWith('/subscriptions/export'))posts.push(r.postData())});
 page.on('response',r=>{if(r.url().endsWith('/subscriptions/export'))responses.push(r)});
 await page.goto(base+'/clients');await page.getByRole('button',{name:'Select Client vless-transport-client-1980',exact:true}).click();
 await page.getByLabel('Saved Node',{exact:true}).selectOption('vless-transport-node-1980');
 await page.getByRole('button',{name:'Export static links',exact:true}).click();
 assert.equal(await page.getByLabel('Export source',{exact:true}).inputValue(),'applied');
 for(const s of req.selection){for(const [name,value]of [['host',s.advertised.host],['port',String(s.advertised.port)],['sni',s.tls.server_name],['pin',s.tls.pin_sha256]])await page.getByLabel('Export '+name+' '+s.inbound_id,{exact:true}).fill(value);}
 await page.getByRole('button',{name:'Preview static links',exact:true}).click();
 for(const s of req.selection)await page.getByLabel('Preview URI '+s.inbound_id,{exact:true}).waitFor();
 const [download]=await Promise.all([page.waitForEvent('download'),page.getByRole('button',{name:'Download xui-links.txt',exact:true}).click()]);
 await download.saveAs(root+'/browser-links.txt');assert.equal(posts.length,1);assert.equal(responses.length,1);
 const response=await responses[0].text();const body=JSON.parse(response);const bytes=await readFile(root+'/browser-links.txt');
 const preview=await Promise.all(req.selection.map(s=>page.getByLabel('Preview URI '+s.inbound_id,{exact:true}).textContent()));
 assert.equal(bytes.toString(),body.data.artifact.content);assert.equal(bytes.toString(),preview.join('\\n')+'\\n');
 await writeFile(root+'/browser-request-raw.json',posts[0]);await writeFile(root+'/browser-response-raw.json',response);
 await writeFile(root+'/browser-response.json',JSON.stringify(body,null,2));await writeFile(root+'/browser-preview.json',JSON.stringify(preview,null,2));
 await page.getByLabel('Export port ws-proof-1980',{exact:true}).fill('23081');assert.equal(await page.getByRole('button',{name:'Download xui-links.txt',exact:true}).isDisabled(),true);
 await page.getByLabel('Export source',{exact:true}).selectOption('saved_draft');assert.equal(await page.getByRole('button',{name:'Download xui-links.txt',exact:true}).isDisabled(),true);
 await page.getByRole('button',{name:'Save Binding',exact:true}).click();await page.getByRole('dialog',{name:'Static links export'}).waitFor({state:'hidden'});
 await writeFile(root+'/browser-proof.json',JSON.stringify({download:download.suggestedFilename(),bytes:bytes.length,export_posts:posts.length,artifact_matches_preview_and_blob:true,input_change_invalidates:true,source_change_invalidates:true,binding_save_invalidates:true},null,2));
} finally {await browser.close();}
`;
  const scriptPath=resolve(root,'browser-proof.mjs');await writeFile(scriptPath,script);await command(process.execPath,[scriptPath,root,base]);
  const expected=JSON.parse(await readFile(resolve(root,'expected.json'),'utf8'));
  const result=JSON.parse(await readFile(resolve(root,'browser-response.json'),'utf8'));
  await assertTransportResult(result.data,expected);
  const bytes=await readFile(resolve(root,'browser-links.txt'));
  await writeFile(resolve(root,'artifact-sha256.json'),JSON.stringify({bytes:bytes.length,sha256:createHash('sha256').update(bytes).digest('hex')},null,2));
  console.log('normal Clients/default applied/three previews/same Blob/one POST: PASS');
}
function transportV2rayNProgram() { return `using ServiceLib;
using System.Text.Json.Nodes;
var root=Path.GetFullPath(args[0]);var index=int.Parse(args[1]);
Directory.SetCurrentDirectory(root);
var data=Path.Combine(root,"v2rayn-data-"+index);Directory.CreateDirectory(data);
Environment.SetEnvironmentVariable("XDG_DATA_HOME",data);Environment.SetEnvironmentVariable(Global.LocalAppData,"1");
var expected=JsonNode.Parse(File.ReadAllText(Path.Combine(root,"expected.json")))!;
var want=expected["rows"]![index]!;
var uri=File.ReadAllLines(Path.Combine(root,"browser-links.txt"))[index];
var node=VLESSFmt.Resolve(uri,out var message)??throw new Exception(message);
var transport=node.GetTransportExtra();
if(node.Password!="22222222-2222-4222-8222-222222222222"||node.Address!="127.0.0.1"||node.Port!=want["port"]!.GetValue<int>()||node.Network!=want["type"]!.GetValue<string>()||node.StreamSecurity!="tls"||node.Sni!="vless-transport-1980.xui.test"||node.Alpn!=string.Join(",",want["alpn"]!.AsArray().Select(x=>x!.GetValue<string>()))||node.CertSha!=expected["pin_sha256"]!.GetValue<string>()||!string.IsNullOrEmpty(node.GetProtocolExtra().Flow))throw new Exception("literal source/parsed profile mismatch");
if(index==0&&(transport.Host!="vless-transport-1980.xui.test"||transport.Path!="/ws1980"))throw new Exception("WS mismatch");
if(index==1&&(transport.GrpcServiceName!="grpc1980"||transport.GrpcAuthority!="vless-transport-1980.xui.test"||transport.GrpcMode!="multi"))throw new Exception("gRPC mismatch");
if(index==2&&(transport.Host!="vless-transport-1980.xui.test"||transport.Path!="/xhttp1980"||transport.XhttpMode!="packet-up"||!JsonNode.DeepEquals(JsonNode.Parse(transport.XhttpExtra!),want["extra"])))throw new Exception("effective XHTTP extra mismatch");
node.IndexId="transport-proof-1980-"+index;
if(!AppManager.Instance.InitApp())throw new Exception("InitApp failed");
var config=AppManager.Instance.Config;
config.Inbound[0].LocalPort=expected["socks_ports"]![index]!.GetValue<int>();config.GuiItem.EnableStatistics=false;config.GuiItem.DisplayRealTimeSpeed=false;
File.WriteAllText(Path.Combine(root,"v2rayN-local-config-"+index+".json"),JsonUtils.Serialize(config));
if(index==0) {
 var probe=VLESSFmt.Resolve("vless://22222222-2222-4222-8222-222222222222@127.0.0.1:23080?encryption=none&type=ws&security=none&host=inside%20%2541%2B%20%E7%94%A8%E6%88%B7&path=%2Finside%20%2541%2B%20%E7%94%A8%E6%88%B7#literal%20%2541%2B%20%E7%94%A8%E6%88%B7",out var probeMsg)??throw new Exception(probeMsg);
 if(probe.GetTransportExtra().Host!="inside %41+ 用户"||probe.GetTransportExtra().Path!="/inside %41+ 用户"||probe.Remarks!="literal %41+ 用户")throw new Exception("one decode changed literal values");
 probe.IndexId="literal-decode-1980";
 var probeBuilt=await CoreConfigContextBuilder.Build(config,probe);if(!probeBuilt.Success)throw new Exception("literal probe context failed");
 var probeGenerated=new CoreConfigV2rayService(probeBuilt.Context).GenerateClientConfigContent();if(!probeGenerated.Success)throw new Exception("literal probe generation failed");
 File.WriteAllText(Path.Combine(root,"v2rayN-literal-config.json"),probeGenerated.Data!.ToString());
 var trim=VLESSFmt.Resolve("vless://22222222-2222-4222-8222-222222222222@127.0.0.1:23080?encryption=none&type=ws&security=none&host=%20trim%20&path=%20%2Ftrim%20",out var trimMsg)??throw new Exception(trimMsg);
 if(trim.GetTransportExtra().Host!=" trim "||trim.GetTransportExtra().Path!=" /trim ")throw new Exception("trim probe parse mismatch");
 trim.IndexId="literal-trim-1980";
 var trimBuilt=await CoreConfigContextBuilder.Build(config,trim);if(!trimBuilt.Success)throw new Exception("trim probe context failed");
 var trimGenerated=new CoreConfigV2rayService(trimBuilt.Context).GenerateClientConfigContent();if(!trimGenerated.Success)throw new Exception("trim probe generation failed");
 File.WriteAllText(Path.Combine(root,"v2rayN-trim-config.json"),trimGenerated.Data!.ToString());
}
var built=await CoreConfigContextBuilder.Build(config,node);if(!built.Success)throw new Exception("ContextBuilder validation failed");
var generated=new CoreConfigV2rayService(built.Context).GenerateClientConfigContent();if(!generated.Success)throw new Exception(generated.Msg);
File.WriteAllText(Path.Combine(root,"v2rayN-config-"+index+".json"),generated.Data?.ToString()??throw new Exception("empty generated config"));
File.WriteAllText(Path.Combine(root,"v2rayN-profile-"+index+".json"),JsonUtils.Serialize(node));
Console.WriteLine("original Resolve -> InitApp/real Config -> ContextBuilder.Build -> GenerateClientConfigContent transport "+index+": PASS");
`; }
async function transportConsumers() {
  const project=resolve(deps,'v2rayN/v2rayN/TransportProofRuntime');await mkdir(project,{recursive:true});
  await writeFile(resolve(project,'Program.cs'),transportV2rayNProgram());
  await writeFile(resolve(project,'TransportProof.csproj'),'<Project Sdk="Microsoft.NET.Sdk"><PropertyGroup><OutputType>Exe</OutputType></PropertyGroup><ItemGroup><ProjectReference Include="../ServiceLib/ServiceLib.csproj" /></ItemGroup></Project>');
  await copyFile(resolve(project,'../ServiceLib/GlobalUsings.cs'),resolve(project,'GlobalUsings.cs'));
  const dotnet=resolve(deps,'dotnet/dotnet');
  const dotnetEnv={...process.env,DOTNET_CLI_HOME:resolve(deps,'dotnet-home'),NUGET_PACKAGES:resolve(deps,'nuget'),TMPDIR:resolve(deps,'tmp')};
  await mkdir(dotnetEnv.TMPDIR,{recursive:true});
  await command(dotnet,['build',resolve(project,'TransportProof.csproj'),'-o',resolve(project,'bin/proof')],{env:dotnetEnv});
  const expected=JSON.parse(await readFile(resolve(root,'expected.json'),'utf8'));
  const names=['ws','grpc','xhttp'];const materials=[];
  await writeFile(resolve(root,'consumer-literal-inputs.json'),JSON.stringify({decode:{host:'inside %41+ 用户',path:'/inside %41+ 用户',label:'literal %41+ 用户'},trim:{parsed_host:' trim ',parsed_path:' /trim ',generated_host:'trim',generated_path:'/trim'}},null,2));
  for(let i=0;i<3;i++) {
    await command(dotnet,[resolve(project,'bin/proof/TransportProof.dll'),root,String(i)],{env:dotnetEnv});
    const config=JSON.parse(await readFile(resolve(root,`v2rayN-config-${i}.json`),'utf8'));
    if(i===0) {
      const literal=JSON.parse(await readFile(resolve(root,'v2rayN-literal-config.json'),'utf8')).outbounds.find(v=>v.tag==='proxy').streamSettings.wsSettings;
      assert.equal(literal.host,'inside %41+ 用户');assert.equal(literal.path,'/inside %41+ 用户');
      const trim=JSON.parse(await readFile(resolve(root,'v2rayN-trim-config.json'),'utf8')).outbounds.find(v=>v.tag==='proxy').streamSettings.wsSettings;
      assert.equal(trim.host,'trim');assert.equal(trim.path,'/trim');
    }
    const want=expected.rows[i];const out=config.outbounds.find(v=>v.tag==='proxy');
    assert.equal(out.settings.id,expected.vless_uuid);assert.equal(out.settings.address,expected.host);assert.equal(out.settings.port,want.port);
    assert.equal(out.streamSettings.security,'tls');assert.equal(out.streamSettings.tlsSettings.serverName,expected.server_name);
    assert.deepEqual(out.streamSettings.tlsSettings.alpn,want.alpn);assert.equal(out.streamSettings.tlsSettings.pinnedPeerCertSha256,expected.pin_sha256);
    const stream=out.streamSettings;
    if(i===0){assert.equal(stream.network,'ws');assert.equal(stream.wsSettings.host,want.host);assert.equal(stream.wsSettings.path,want.path);}
    if(i===1){
      assert.equal(stream.network,'grpc');const grpc=stream.grpcSettings;assert.equal(grpc.serviceName,want.serviceName);assert.equal(grpc.authority,want.authority);assert.equal(grpc.multiMode,true);
      const local=JSON.parse(await readFile(resolve(root,`v2rayN-local-config-${i}.json`),'utf8'));
      for(const [wire,key]of [['idle_timeout','IdleTimeout'],['health_check_timeout','HealthCheckTimeout'],['permit_without_stream','PermitWithoutStream'],['initial_windows_size','InitialWindowsSize']])assert.equal(grpc[wire],local.GrpcItem[key]);
      assert.equal(grpc.idle_timeout,60);assert.equal(grpc.health_check_timeout,20);
      assert.notEqual(grpc.idle_timeout,expected.server_grpc_tuning.idle_timeout);assert.notEqual(grpc.health_check_timeout,expected.server_grpc_tuning.health_check_timeout);
    }
    if(i===2){assert.equal(stream.network,'xhttp');assert.equal(stream.xhttpSettings.host,want.host);assert.equal(stream.xhttpSettings.path,want.path);assert.equal(stream.xhttpSettings.mode,want.mode);assert.deepEqual(stream.xhttpSettings.extra,want.extra);}
    const {open}=await import('node:fs/promises');const log=await open(resolve(root,`v2rayN-xray-${names[i]}.log`),'a',0o600);
    const xray=spawn(resolve(deps,'xray/xray'),['run','-config',resolve(root,`v2rayN-config-${i}.json`)],{stdio:['ignore',log.fd,log.fd],env:{...process.env,SSL_CERT_FILE:resolve(root,'proof-ca.crt')}});await log.close();
    try {
      await new Promise(r=>setTimeout(r,500));
      await command('curl',['-fsS','--max-time','15','--noproxy','','--proxy',`socks5h://127.0.0.1:${expected.socks_ports[i]}`,`http://127.0.0.1:23480/marker/${names[i]}`,'-o',resolve(root,`v2rayN-marker-${names[i]}.txt`)]);
      assert.equal(await readFile(resolve(root,`v2rayN-marker-${names[i]}.txt`),'utf8'),expected.marker+'-'+names[i]);
    } finally {xray.kill('SIGTERM');await new Promise(r=>xray.exitCode!==null||xray.signalCode!==null?r():xray.once('exit',r));}
    materials.push({transport:names[i],input_file:'browser-links.txt',line:i+1,config:`v2rayN-config-${i}.json`,marker:`v2rayN-marker-${names[i]}.txt`,extra_private_ca:resolve(root,'proof-ca.crt')});
  }
  await writeFile(resolve(root,'consumer-results.json'),JSON.stringify(materials,null,2));
  console.log('same downloaded file -> original pinned v2rayN full chain -> Xray -> three real markers: PASS; private CA trust supplied separately');
}

async function assertFilePortsFree() {
  const { createServer } = await import('node:net');
  const { createSocket } = await import('node:dgram');
  const ports = [21882, 21982, 23082, 23182, 23282, 23382, 23482];
  for (const port of ports) {
    const server = createServer();
    await new Promise((ok, reject) => { server.once('error', reject); server.listen(port, '127.0.0.1', ok); });
    await new Promise(ok => server.close(ok));
  }
  const udp = createSocket('udp4');
  await new Promise((ok, reject) => { udp.once('error', reject); udp.bind(23182, '127.0.0.1', ok); });
  await new Promise(ok => udp.close(ok));
  assert.ok(Buffer.byteLength(resolve(root, 'node/s')) < 108 && Buffer.byteLength(resolve(root, 'cm')) < 108, 'fixture UDS paths must fit Linux sockaddr_un');
}
async function assertFileResult(result, expected) {
  assert.equal(result.rows.length, 2);
  assert.equal(result.artifact.filename, expected.filename);
  assert.equal(result.artifact.media_type, expected.media_type);
  assert.match(result.artifact.content, /^[A-Za-z0-9+/]+={0,2}$/);
  const bytes = Buffer.from(result.artifact.content, 'base64');
  assert.equal(bytes.toString('base64'), result.artifact.content);
  assert.equal(bytes.toString('utf8'), result.rows.map(r => r.uri).join('\n') + '\n');
  for (let i = 0; i < 2; i++) {
    const row = result.rows[i];
    assert.equal(row.node_id, expected.node_id);assert.equal(row.inbound_id, expected.inbound_ids[i]);
    assert.equal(row.label, expected.node_alias + ' / ' + expected.inbound_ids[i]);
    assert.equal(row.status, 'exportable');assert.equal(row.source.kind, 'applied');assert.equal(row.source.unapplied, false);
    assert.equal(row.source.revision_id, result.rows[0].source.revision_id);assert.ok(row.source.revision_id);
    assert.equal(row.identity.changed_since_source, false);
    assert.equal(row.binding.present && row.binding.enabled && row.binding.selected, true);
    assert.equal(row.center_b.eligible, true);assert.equal(row.center_a.quota_bytes, 1073741824);
    assert.equal(row.runtime.state, 'observed_allow');assert.equal(row.runtime.revision_id, row.source.revision_id);
    const uri = new URL(row.uri);const q = uri.searchParams;
    assert.equal(uri.hostname, expected.host);assert.equal(decodeURIComponent(uri.hash.slice(1)), row.label);
    assert.equal(decodeURIComponent(uri.username + (uri.password ? ':' + uri.password : '')), i === 0 ? expected.vless_uuid : expected.hy2_auth);
    assert.equal(Number(uri.port), i === 0 ? expected.vless_port : expected.hy2_port);
    assert.equal(row.endpoint.listen_port, i === 0 ? expected.vless_port : expected.hy2_port);
    assert.equal(q.get('sni'), expected.server_name);
    if (i === 0) {
      assert.equal(q.get('flow'), expected.vless_flow);assert.equal(q.get('type'), 'tcp');assert.equal(q.get('encryption'), 'none');
      assert.equal(q.get('security'), 'tls');assert.equal(q.get('alpn'), 'http/1.1');assert.equal(q.get('pcs'), expected.pin_sha256);
    } else {
      assert.equal(q.get('insecure'), '0');assert.equal(q.get('alpn'), 'h3');assert.equal(q.get('obfs'), 'salamander');
      assert.equal(q.get('obfs-password'), expected.salamander_password);assert.equal(q.get('pinSHA256'), expected.pin_sha256);
    }
  }
}
async function fileRequest() {
  const request = JSON.parse(await readFile(resolve(root, 'request.json'), 'utf8'));
  const expected = JSON.parse(await readFile(resolve(root, 'expected.json'), 'utf8'));
  const response = await fetch(`${base}/api/v1/subscriptions/export`, { method: 'POST', headers: { 'Content-Type': 'application/json' }, body: JSON.stringify(request) });
  const body = await response.text();await writeFile(resolve(root, 'response-raw.json'), body);
  assert.equal(response.status, 200);const envelope = JSON.parse(body);assert.equal(envelope.ok, true);
  await assertFileResult(envelope.data, expected);
  console.log('normal HTTP applied/Base64 complete list and literal source fields: PASS');
}
async function fileBrowserProof() {
  const script = `import assert from 'node:assert/strict';
import {chromium} from '../deps/browser/node_modules/playwright/index.mjs';
import {readFile,writeFile} from 'node:fs/promises';
const [root,base]=process.argv.slice(2);const req=JSON.parse(await readFile(root+'/request.json','utf8'));
const browser=await chromium.launch({executablePath:'/usr/bin/google-chrome',headless:true,args:['--no-sandbox']});
try {
 const page=await browser.newPage({acceptDownloads:true});page.setDefaultTimeout(30000);
 const exports=[];page.on('response',async r=>{if(r.url().endsWith('/subscriptions/export'))exports.push({request:r.request().postDataJSON(),response:await r.json()});});
 await page.goto(base+'/clients');await page.getByRole('button',{name:'Select Client subscription-file-client-1982',exact:true}).click();
 await page.getByLabel('Saved Node',{exact:true}).selectOption('subscription-file-node-1982');await page.getByRole('button',{name:'Export static links',exact:true}).click();
 assert.equal(await page.getByLabel('Export format',{exact:true}).inputValue(),'raw');
 await page.getByLabel('Export format',{exact:true}).selectOption('base64');
 for(const s of req.selection){await page.getByLabel('Export host '+s.inbound_id,{exact:true}).fill(s.advertised.host);await page.getByLabel('Export port '+s.inbound_id,{exact:true}).fill(String(s.advertised.port));await page.getByLabel('Export sni '+s.inbound_id,{exact:true}).fill(s.tls.server_name);await page.getByLabel('Export pin '+s.inbound_id,{exact:true}).fill(s.tls.pin_sha256);}
 await page.getByRole('button',{name:'Preview static links',exact:true}).click();await page.getByLabel('Preview URI vless-file-1982',{exact:true}).waitFor();
 const previews=await Promise.all(req.selection.map(s=>page.getByLabel('Preview URI '+s.inbound_id,{exact:true}).textContent()));
 const [download]=await Promise.all([page.waitForEvent('download'),page.getByRole('button',{name:'Download xui-subscription-base64.txt',exact:true}).click()]);
 await download.saveAs(root+'/browser-subscription.txt');const bytes=await readFile(root+'/browser-subscription.txt');
 assert.equal(exports.length,1);assert.equal(exports[0].request.format,'base64');assert.equal(bytes.toString('utf8'),exports[0].response.data.artifact.content);
 assert.equal(Buffer.from(bytes.toString('utf8'),'base64').toString('utf8'),previews.join('\\n')+'\\n');assert.equal(download.suggestedFilename(),'xui-subscription-base64.txt');
 await writeFile(root+'/browser-request.json',JSON.stringify(exports[0].request,null,2));await writeFile(root+'/browser-response.json',JSON.stringify(exports[0].response,null,2));await writeFile(root+'/browser-preview.json',JSON.stringify(previews,null,2));
 await page.getByLabel('Export format',{exact:true}).selectOption('raw');assert.equal(await page.getByRole('button',{name:'Download xui-links.txt',exact:true}).isDisabled(),true);
 await page.getByLabel('Export source',{exact:true}).selectOption('saved_draft');assert.equal(await page.getByRole('button',{name:'Download xui-links.txt',exact:true}).isDisabled(),true);
 await page.getByRole('button',{name:'Save Binding',exact:true}).click();await page.getByRole('dialog',{name:'Static links export'}).waitFor({state:'hidden'});
 await writeFile(root+'/browser-proof.json',JSON.stringify({export_posts:exports.length,default_format:'raw',selected_format:'base64',download:download.suggestedFilename(),bytes:bytes.length,same_response_blob:true,decoded_preview_with_final_lf:true,format_source_binding_save_invalidate:true},null,2));
} finally {await browser.close();}
`;
  const path = resolve(root, 'file-browser-proof.mjs');await writeFile(path, script);
  await command(process.execPath, [path, root, base]);
  const expected = JSON.parse(await readFile(resolve(root, 'expected.json'), 'utf8'));
  const result = JSON.parse(await readFile(resolve(root, 'browser-response.json'), 'utf8')).data;
  await assertFileResult(result, expected);
  const blob = await readFile(resolve(root, 'browser-subscription.txt'));
  const decoded = Buffer.from(blob.toString('utf8'), 'base64');
  await writeFile(resolve(root, 'decoded-for-verification.txt'), decoded); // Verification only; import consumes original Blob.
  await writeFile(resolve(root, 'artifact-sha256.json'), JSON.stringify({file:'browser-subscription.txt',bytes:blob.length,sha256:createHash('sha256').update(blob).digest('hex'),decoded_bytes:decoded.length,decoded_sha256:createHash('sha256').update(decoded).digest('hex')},null,2));
  console.log('embedded SPA original Clients dialog -> one Base64 POST/preview/same Blob: PASS');
}
function fileV2rayNProgram() { return `using ServiceLib;
var root=Path.GetFullPath(args[0]);var phase=args[1];Directory.SetCurrentDirectory(root);
var data=Path.Combine(root,"v2rayn-data");Directory.CreateDirectory(data);
Environment.SetEnvironmentVariable("XDG_DATA_HOME",data);Environment.SetEnvironmentVariable(Global.LocalAppData,"1");
if(!AppManager.Instance.InitApp())throw new Exception("original InitApp failed");
var config=AppManager.Instance.Config;
if(phase=="import") {
 if((await AppManager.Instance.ProfileItems(""))!.Count!=0)throw new Exception("consumer database must be new");
 var text=File.ReadAllText(Path.Combine(root,"browser-subscription.txt"),Encoding.UTF8);
 var count=await ConfigHandler.AddBatchServers(config,text,"",false);
 if(count!=2)throw new Exception("original bulk import count: "+count);
 File.WriteAllText(Path.Combine(root,"v2rayN-import.json"),JsonUtils.Serialize(new {count,input="browser-subscription.txt",input_sha256=Convert.ToHexString(System.Security.Cryptography.SHA256.HashData(Encoding.UTF8.GetBytes(text))).ToLowerInvariant(),db=Utils.GetConfigPath("guiNDB.db"),config_directory=Utils.GetConfigPath()}));
} else if(phase=="generate") {
 var profiles=(await AppManager.Instance.ProfileItems(""))!;
 if(profiles.Count!=2||profiles.Any(p=>string.IsNullOrEmpty(p.IndexId))||profiles.Select(p=>p.IndexId).Distinct().Count()!=2)throw new Exception("actual persisted profile count/IDs mismatch");
 File.WriteAllText(Path.Combine(root,"v2rayN-persisted-profiles.json"),JsonUtils.Serialize(profiles));
 var node=profiles.Single(p=>p.ConfigType==EConfigType.VLESS);
 if(node.Password!="33333333-3333-4333-8333-333333333333"||node.Address!="127.0.0.1"||node.Port!=23082||node.GetProtocolExtra().Flow!="xtls-rprx-vision"||node.GetProtocolExtra().VlessEncryption!="none"||node.Sni!="subscription-file-1982.xui.test"||node.Alpn!="http/1.1")throw new Exception("persisted VLESS fields mismatch");
 var hy=profiles.Single(p=>p.ConfigType==EConfigType.Hysteria2);
 if(hy.Password!="file:%41:@/?#+ 空格/用户"||hy.GetProtocolExtra().SalamanderPass!="file-psk:%41+ 空格/用户"||hy.Address!="127.0.0.1"||hy.Port!=23182||hy.Alpn!=""||!hy.GetAllowInsecure())throw new Exception("persisted HY2 fields/original conversion mismatch");
 config.Inbound[0].LocalPort=23482;config.GuiItem.EnableStatistics=false;config.GuiItem.DisplayRealTimeSpeed=false;
 File.WriteAllText(Path.Combine(root,"v2rayN-local-config.json"),JsonUtils.Serialize(config));
 var built=await CoreConfigContextBuilder.Build(config,node);if(!built.Success)throw new Exception("original persisted Profile ContextBuilder failed");
 var generated=new CoreConfigV2rayService(built.Context).GenerateClientConfigContent();if(!generated.Success)throw new Exception(generated.Msg);
 File.WriteAllText(Path.Combine(root,"v2rayN-config.json"),generated.Data?.ToString()??throw new Exception("empty generated config"));
} else throw new Exception("unknown proof phase");
await SQLiteHelper.Instance.DisposeDbConnectionAsync();
Console.WriteLine("original v2rayN "+phase+" process complete");
`; }
async function fileConsumers() {
  await fileOriginalConsumerReceipt('original-consumer-before.json');
  const project = resolve(deps, 'v2rayN/v2rayN/SubscriptionFileProofRuntime');await mkdir(project, {recursive:true});
  await writeFile(resolve(project,'Program.cs'),fileV2rayNProgram());
  await writeFile(resolve(project,'SubscriptionFileProof.csproj'),'<Project Sdk="Microsoft.NET.Sdk"><PropertyGroup><OutputType>Exe</OutputType></PropertyGroup><ItemGroup><ProjectReference Include="../ServiceLib/ServiceLib.csproj" /></ItemGroup></Project>');
  await copyFile(resolve(project,'../ServiceLib/GlobalUsings.cs'),resolve(project,'GlobalUsings.cs'));
  const dotnet=resolve(deps,'dotnet/dotnet');
  const env={...process.env,DOTNET_CLI_HOME:resolve(deps,'dotnet-home'),NUGET_PACKAGES:resolve(deps,'nuget'),TMPDIR:resolve(deps,'tmp')};await mkdir(env.TMPDIR,{recursive:true});
  await command(dotnet,['build',resolve(project,'SubscriptionFileProof.csproj'),'-o',resolve(project,'bin/proof'),'--disable-build-servers','/p:UseSharedCompilation=false'],{env});
  const dll=resolve(project,'bin/proof/SubscriptionFileProof.dll');
  await command(dotnet,[dll,root,'import'],{env}); // Original import process must have exited successfully before SQLite verification.
  const imported=JSON.parse(await readFile(resolve(root,'v2rayN-import.json'),'utf8'));
  const sqliteProof=`import sqlite3,json,sys,hashlib
from pathlib import Path
p=Path(sys.argv[1]);d=json.loads((p/'v2rayN-import.json').read_text())
with sqlite3.connect('file:'+d['db']+'?mode=ro',uri=True) as db:
 db.row_factory=sqlite3.Row
 rows=[dict(r) for r in db.execute('select * from ProfileItem')]
assert len(rows)==2 and len({r['IndexId'] for r in rows})==2 and all(r['IndexId'] for r in rows)
config=Path(d['config_directory'])/'guiNConfig.json';config_bytes=config.read_bytes()
assert isinstance(json.loads(config_bytes),dict)
(p/'v2rayN-sqlite-readback.json').write_text(json.dumps(rows,ensure_ascii=False,indent=2))
(p/'v2rayN-persistence.json').write_text(json.dumps({'db':d['db'],'db_bytes':Path(d['db']).stat().st_size,'db_sha256':hashlib.sha256(Path(d['db']).read_bytes()).hexdigest(),'count':len(rows),'config_file':str(config),'config_bytes':len(config_bytes),'config_sha256':hashlib.sha256(config_bytes).hexdigest(),'import_process_exited':True},indent=2))
`;
  await command('python3',['-c',sqliteProof,root]);
  const blob=await readFile(resolve(root,'browser-subscription.txt'));
  assert.equal(imported.input_sha256,createHash('sha256').update(blob).digest('hex'));assert.equal(imported.count,2);
  await command(dotnet,[dll,root,'generate'],{env});
  const expected=JSON.parse(await readFile(resolve(root,'expected.json'),'utf8'));
  const profiles=JSON.parse(await readFile(resolve(root,'v2rayN-sqlite-readback.json'),'utf8'));
  const vless=profiles.find(p=>p.Password===expected.vless_uuid),hy=profiles.find(p=>p.Password===expected.hy2_auth);
  assert.ok(vless&&hy);assert.equal(vless.Port,expected.vless_port);assert.equal(hy.Port,expected.hy2_port);
  for(const [p,id] of [[vless,'vless-file-1982'],[hy,'hy2-file-1982']]) {assert.equal(p.Address,expected.host);assert.equal(p.Remarks,expected.node_alias+' / '+id);assert.equal(p.Sni,expected.server_name);assert.equal(p.CertSha,expected.pin_sha256);}
  assert.equal(JSON.parse(hy.ProtoExtra).SalamanderPass,expected.salamander_password);assert.equal(hy.Alpn,'');assert.equal(hy.AllowInsecure,'true');
  const config=JSON.parse(await readFile(resolve(root,'v2rayN-config.json'),'utf8'));const out=config.outbounds.find(v=>v.tag==='proxy');
  assert.equal(out.settings.id,expected.vless_uuid);assert.equal(out.settings.address,expected.host);assert.equal(out.settings.port,expected.vless_port);assert.equal(out.settings.flow,expected.vless_flow);assert.equal(out.settings.encryption,'none');
  assert.equal(out.streamSettings.security,'tls');assert.equal(out.streamSettings.tlsSettings.serverName,expected.server_name);assert.deepEqual(out.streamSettings.tlsSettings.alpn,expected.vless_alpn);assert.equal(out.streamSettings.tlsSettings.pinnedPeerCertSha256,expected.pin_sha256);
  const {open}=await import('node:fs/promises');const log=await open(resolve(root,'v2rayN-xray.log'),'a',0o600);
  const xray=spawn(resolve(deps,'xray/xray'),['run','-config',resolve(root,'v2rayN-config.json')],{stdio:['ignore',log.fd,log.fd],env:{...process.env,SSL_CERT_FILE:resolve(root,'proof-ca.crt')}});await log.close();
  try {
    await new Promise(r=>setTimeout(r,500));
    await command('curl',['-fsS','--max-time','15','--noproxy','','--proxy',`socks5h://127.0.0.1:${expected.socks_port}`,expected.marker_url,'-o',resolve(root,'v2rayN-marker.txt')]);
    assert.equal(await readFile(resolve(root,'v2rayN-marker.txt'),'utf8'),expected.marker);
  } finally {xray.kill('SIGTERM');await new Promise(r=>xray.exitCode!==null||xray.signalCode!==null?r():xray.once('exit',r));}
  await writeFile(resolve(root,'consumer-results.json'),JSON.stringify({input:'browser-subscription.txt',input_sha256:imported.input_sha256,original_bulk_count:2,persisted_count:2,vless_index_id:vless.IndexId,generated_from_persisted_profile:true,marker:expected.marker,extra_private_ca:resolve(root,'proof-ca.crt'),hy2_limitations:{trim_auth_psk:true,source_alpn:'h3',persisted_alpn:hy.Alpn,source_insecure:'0',persisted_allow_insecure:hy.AllowInsecure,pin:hy.CertSha}},null,2));
  await fileOriginalConsumerReceipt('original-consumer-after.json');
  console.log('complete same Blob -> original AddBatchServers -> real SQLite two Profiles -> persisted VLESS original generator/Xray marker: PASS');
}

async function fileOriginalConsumerReceipt(filename) {
  const script = `import tarfile,hashlib,json,sys
from pathlib import Path
a=Path(sys.argv[1]);tree=Path(sys.argv[2]);out=Path(sys.argv[3]);files=[]
with tarfile.open(a) as archive:
 for m in archive.getmembers():
  if not m.isfile(): continue
  rel='/'.join(m.name.split('/')[1:]);original=archive.extractfile(m).read();current=(tree/rel).read_bytes()
  assert current==original,rel
  files.append({'path':rel,'sha256':hashlib.sha256(current).hexdigest()})
out.write_text(json.dumps({'commit':'7d6a967c18c697f28dc6917122ed3a4993fcf336','count':len(files),'all_original_files_unchanged':True,'archive_sha256':hashlib.sha256(a.read_bytes()).hexdigest(),'files':files},indent=2))
`;
  await command('python3',['-c',script,resolve(deps,'2dust_v2rayN.tar.gz'),resolve(deps,'v2rayN'),resolve(root,filename)]);
}

async function filePersistentSourceReceipt() {
  const script = `import sqlite3,json,sys
from pathlib import Path
p=Path(sys.argv[1]);expected=json.loads((p/'expected.json').read_text());result=json.loads((p/'browser-response.json').read_text())['data'];revision=result['rows'][0]['source']['revision_id']
with sqlite3.connect('file:'+str(p/'controller.db')+'?mode=ro',uri=True) as db:
 db.row_factory=sqlite3.Row
 binding=dict(db.execute('select * from node_client_bindings where node_id=? and client_id=?',(expected['node_id'],'subscription-file-client-1982')).fetchone())
 frozen=dict(db.execute('select * from node_revisions where revision_id=?',(revision,)).fetchone())
 task=dict(db.execute('select * from tasks where id=?',(json.loads((p/'push-result.json').read_text())['data']['id'],)).fetchone())
assert binding['enabled']==1 and json.loads(binding['inbound_ids'])==expected['inbound_ids']
assert frozen['node_id']==expected['node_id'] and task['status']=='success' and json.loads(task['payload'])['revision_id']==revision
(p/'persistent-source-readback.json').write_text(json.dumps({'binding':binding,'revision':frozen,'push_task':task},ensure_ascii=False,indent=2))
`;
  await command('python3',['-c',script,root]);
}

async function nativeDependencies() {
  await mkdir(deps, { recursive: true });
  const proot = resolve(deps, 'proot-25dc6a3134891f98a79f57ce1c2c1b23ff15cad1');
  try { await access(resolve(proot, 'src/proot')); } catch {
    const tar = resolve(deps, 'proot.tar.gz');
    await command('curl', ['-fL', 'https://codeload.github.com/proot-me/proot/tar.gz/25dc6a3134891f98a79f57ce1c2c1b23ff15cad1', '-o', tar]);
    await mkdir(proot, { recursive: true });
    await command('tar', ['-xzf', tar, '--strip-components=1', '-C', proot]);
    await command('make', ['-C', resolve(proot, 'src'), '-j4']);
  }
  const zip = resolve(deps, 'xray.zip');
  try { await access(zip); } catch { await command('curl', ['-fL', 'https://github.com/XTLS/Xray-core/releases/download/v26.7.28/Xray-linux-64.zip', '-o', zip]); }
  const zipHash = createHash('sha256').update(await readFile(zip)).digest('hex');
  assert.equal(zipHash, '8195d909f1109b8f3d99eefe401a3c451d7bf4af71f24d3815420f77e5dd2a40');
  await mkdir(resolve(deps, 'xray'), { recursive: true });
  await command('unzip', ['-o', zip, '-d', resolve(deps, 'xray')]);
  const version = spawnSync(resolve(deps, 'xray/xray'), ['version'], { encoding: 'utf8' });
  assert.equal(version.status, 0); assert.ok(version.stdout.includes('Xray 26.7.28')); console.log(version.stdout);
  await mkdir(resolve(deps, 'browser'), { recursive: true });
  await command('npm', ['install', '--prefix', resolve(deps, 'browser'), '--no-save', 'playwright@1.64.0']);
  await writeFile(resolve(deps, 'versions.json'), JSON.stringify({ xray: { version: '26.7.28', commit: '5ca6f4b7d4dc20a881d4330e498892697627ec0c', zip_sha256: zipHash, binary_sha256: createHash('sha256').update(await readFile(resolve(deps, 'xray/xray'))).digest('hex'), version_output: version.stdout }, proot_commit: '25dc6a3134891f98a79f57ce1c2c1b23ff15cad1', browser: '/usr/bin/google-chrome', native_consumer: 'original Blob file directly to Xray; no external generator' }, null, 2));
}
async function assertNativePortsFree() {
  const { createServer } = await import('node:net'); const { createSocket } = await import('node:dgram');
  for (const port of [21884,21984,23084,23184,23284,23384,23484,23584]) {
    const server = createServer();
    await new Promise((ok,reject) => { server.once('error',reject); server.listen(port,'127.0.0.1',ok); });
    await new Promise(ok=>server.close(ok));
  }
  const udp = createSocket('udp4');
  await new Promise((ok,reject)=>{udp.once('error',reject);udp.bind(23184,'127.0.0.1',ok);}); await new Promise(ok=>udp.close(ok));
  assert.ok(Buffer.byteLength(resolve(root,'node/s'))<108 && Buffer.byteLength(resolve(root,'cm'))<108,'use a short new task root for Linux UDS');
}
async function nativeBrowserProof() {
  const { chromium } = await import(pathToFileURL(resolve(deps,'browser/node_modules/playwright/index.mjs')));
  const browser = await chromium.launch({executablePath:'/usr/bin/google-chrome',headless:true,args:['--no-sandbox']});
  const page = await browser.newPage({acceptDownloads:true}); page.setDefaultTimeout(30000);
  const expected = JSON.parse(await readFile(resolve(root,'expected.json'),'utf8'));
  let posts=0;page.on('request',r=>{if(r.url().endsWith('/subscriptions/export'))posts++;});
  try {
    await page.goto(base+'/clients');
    await page.getByRole('button',{name:'Select Client xray-client-client-1984',exact:true}).click();
    await page.getByLabel('Saved Node',{exact:true}).selectOption('xray-client-node-1984');
    await page.getByRole('button',{name:'Export static links',exact:true}).click();
    await page.getByLabel('Export format',{exact:true}).selectOption('xray_json');
    assert.equal(await page.getByLabel('Local SOCKS port',{exact:true}).inputValue(),'');
    assert.equal(await page.getByRole('button',{name:'Preview static links',exact:true}).isDisabled(),true);
    await page.getByLabel('Local SOCKS port',{exact:true}).fill('23484');
    for (const [id,port] of [['vless-json-1984',23084],['hy2-json-1984',23184]]) {
      await page.getByLabel(`Export host ${id}`,{exact:true}).fill('127.0.0.1');
      await page.getByLabel(`Export port ${id}`,{exact:true}).fill(String(port));
    }
    assert.equal(await page.getByRole('button',{name:'Preview static links',exact:true}).isDisabled(),true);
    const proofs=[];
    for(const name of ['vless','hy2']) {
      const input=JSON.parse(await readFile(resolve(root,`request-${name}.json`),'utf8'));const selection=input.selection[0];
      for(const id of ['vless-json-1984','hy2-json-1984'])await page.getByLabel(`Export inbound ${id}`,{exact:true}).setChecked(id===selection.inbound_id);
      await page.getByLabel('Local SOCKS port',{exact:true}).fill(String(input.local_socks_port));
      for(const [field,value] of [['host',selection.advertised.host],['port',String(selection.advertised.port)],['sni',selection.tls.server_name],['pin',selection.tls.pin_sha256??'']])await page.getByLabel(`Export ${field} ${selection.inbound_id}`,{exact:true}).fill(value);
      const previous=posts;
      const [response]=await Promise.all([page.waitForResponse(r=>r.url().endsWith('/subscriptions/export')),page.getByRole('button',{name:'Preview static links',exact:true}).click()]);
      assert.equal(response.status(),200);const envelope=await response.json();assert.equal(envelope.ok,true);
      const sent=response.request().postDataJSON();assert.deepEqual(sent,input);
      const result=envelope.data;assert.equal(result.rows.length,1);const row=result.rows[0];
      assert.equal(row.inbound_id,selection.inbound_id);assert.equal(row.source.kind,'applied');assert.equal(row.source.unapplied,false);assert.equal(row.status,'exportable');assert.equal(row.binding.present,true);assert.equal(row.binding.enabled,true);assert.equal(row.binding.selected,true);
      assert.equal(result.artifact.filename,'xui-xray-client.json');assert.equal(result.artifact.media_type,'application/json');
      assert.deepEqual(JSON.parse(result.artifact.content),expected.configs[name]);
      await page.getByLabel('Xray client JSON preview',{exact:true}).waitFor();
      const preview=await page.getByLabel('Xray client JSON preview',{exact:true}).textContent();assert.equal(preview,result.artifact.content);
      assert.equal(await page.getByLabel(`Preview URI ${selection.inbound_id}`,{exact:true}).textContent(),row.uri);
      const [download]=await Promise.all([page.waitForEvent('download'),page.getByRole('button',{name:'Download xui-xray-client.json',exact:true}).click()]);
      const filename=resolve(root,`browser-${name}.json`);await download.saveAs(filename);const blob=await readFile(filename);
      assert.equal(download.suggestedFilename(),'xui-xray-client.json');assert.equal(blob.toString(),preview);assert.equal(posts-previous,1);
      await writeFile(resolve(root,`browser-${name}-response.json`),JSON.stringify(envelope,null,2));
      await writeFile(resolve(root,`browser-${name}-request.json`),JSON.stringify(sent,null,2));
      await writeFile(resolve(root,`preview-${name}.txt`),preview);
      proofs.push({name,filename,suggested_filename:download.suggestedFilename(),bytes:blob.length,sha256:createHash('sha256').update(blob).digest('hex'),export_posts:posts-previous,preview_artifact_blob_equal:true,runtime:row.runtime.state,revision:row.source.revision_id});
      await page.getByLabel('Local SOCKS port',{exact:true}).fill(String(input.local_socks_port+1));assert.equal(await page.getByRole('button',{name:'Download xui-xray-client.json',exact:true}).isDisabled(),true);
    }
    await writeFile(resolve(root,'browser-proof.json'),JSON.stringify({proofs,total_export_posts:posts,port_initially_blank:true,multi_selection_rejected:true,port_change_invalidates:true},null,2));

    console.log('normal Clients -> one POST per selected connection -> full JSON preview and original Blob: PASS');
  } finally { await browser.close(); }
}
async function nativeConsumers() {
  const expected=JSON.parse(await readFile(resolve(root,'expected.json'),'utf8'));const results=[];
  for(const name of ['vless','hy2']) {
    const file=resolve(root,allClientsProof ? `extracted/client-${name==='vless'?'0001':'0002'}/xui-xray-client.json` : `browser-${name}.json`);const bytes=await readFile(file);const hash=createHash('sha256').update(bytes).digest('hex');
    assert.deepEqual(JSON.parse(bytes),expected.configs[name]);
    const binary=resolve(deps,'xray/xray');
    const test=spawnSync(binary,['run','-test','-config',file],{encoding:'utf8'});
    await writeFile(resolve(root,`${name}-config-test.log`),test.stdout+test.stderr);assert.equal(test.status,0);
    const env={...process.env};delete env.SSL_CERT_FILE;delete env.SSL_CERT_DIR;
    if(name==='vless')env.SSL_CERT_FILE=resolve(root,'proof-ca.crt');
    const {open}=await import('node:fs/promises');const log=await open(resolve(root,`${name}-xray.log`),'a',0o600);
    const child=spawn(binary,['run','-config',file],{env,stdio:['ignore',log.fd,log.fd]});await log.close();
    const exit=new Promise(r=>child.once('exit',r));
    try {
      const port=expected.configs[name].inbounds[0].port;
      const {createConnection}=await import('node:net');let ready=false;
      for(let i=0;i<100&&!ready;i++) {
        ready=await new Promise(r=>{const s=createConnection({host:'127.0.0.1',port});s.once('connect',()=>{s.destroy();r(true);});s.once('error',()=>r(false));});
        if(!ready)await new Promise(r=>setTimeout(r,50));
      }
      assert.equal(ready,true);
      await command('curl',['-fsS','--max-time','15','--noproxy','','--proxy',`socks5h://127.0.0.1:${port}`,`http://127.0.0.1:${markerPort}/marker/${name}`,'-o',resolve(root,`${name}-marker.txt`)]);
      assert.equal(await readFile(resolve(root,`${name}-marker.txt`),'utf8'),allClientsProof ? `xui-all-clients-1986-${name}` : `xui-xray-client-json-1984-${name}`);
      assert.equal(createHash('sha256').update(await readFile(file)).digest('hex'),hash);
      results.push({name,file,sha256_before:hash,sha256_after:hash,config_test_exit:test.status,argv:[binary,'run','-config',file],extra_ca:name==='vless'?env.SSL_CERT_FILE:null,leaf_pin:name==='hy2',marker:allClientsProof ? `xui-all-clients-1986-${name}` : `xui-xray-client-json-1984-${name}`,pid:child.pid});
    } finally {child.kill('SIGTERM');await exit;}
    Object.assign(results[results.length-1],{run_exit:child.exitCode,run_signal:child.signalCode});
  }
  await writeFile(resolve(root,'native-consumption.json'),JSON.stringify({results,source_files_unmodified:true,children_stopped:true},null,2));
  console.log('original two Blob files directly to fixed Xray config-test/run and separate SOCKS markers: PASS');
}
async function nativePersistentSourceReceipt() {
  const script=`import json,sqlite3,sys\nfrom pathlib import Path\nr=Path(sys.argv[1]);db=sqlite3.connect('file:'+str(r/'controller.db')+'?mode=ro',uri=True);db.row_factory=sqlite3.Row\ndraft=dict(db.execute('select * from node_drafts where node_id=?',('xray-client-node-1984',)).fetchone());revision=draft['last_applied_revision'];row=dict(db.execute('select * from node_revisions where revision_id=?',(revision,)).fetchone());\nprint(json.dumps({'node_id':draft['node_id'],'revision_id':revision,'draft_version':draft['draft_version'],'revision_present':bool(row),'receipt':json.loads((r/'push-result.json').read_text()),'source_kind':'normal Push immutable revision; read-only receipt'},ensure_ascii=False))`;
  const result=spawnSync('python3',['-c',script,root],{encoding:'utf8'});await writeFile(resolve(root,'persistent-source.log'),result.stdout+result.stderr);assert.equal(result.status,0);await writeFile(resolve(root,'persistent-source.json'),result.stdout);
}

async function assertAllClientsPortsFree() {
  const { createServer } = await import('node:net'); const { createSocket } = await import('node:dgram');
  for (const port of [21886,21986,23086,23186,23286,23386,23486,23586]) {
    const server = createServer();
    await new Promise((ok,reject) => { server.once('error',reject); server.listen(port,'127.0.0.1',ok); });
    await new Promise(ok=>server.close(ok));
  }
  const udp = createSocket('udp4');
  await new Promise((ok,reject)=>{udp.once('error',reject);udp.bind(23186,'127.0.0.1',ok);}); await new Promise(ok=>udp.close(ok));
  assert.ok(Buffer.byteLength(resolve(root,'node/s'))<108 && Buffer.byteLength(resolve(root,'cm'))<108,'use a short new task root for Linux UDS');
}
async function verifyBatchZIP(envelope, filename, directory) {
  const data=envelope.data;assert.equal(envelope.ok,true);assert.equal(data.clients.length,2);
  assert.equal(data.artifact.filename,'xui-all-clients.zip');assert.equal(data.artifact.media_type,'application/zip');assert.equal(data.artifact.encoding,'base64');
  const responsePath=resolve(root,filename+'.response.json');await writeFile(responsePath,JSON.stringify(envelope,null,2));
  const script=`import base64,hashlib,json,sys,zipfile,io\nfrom pathlib import Path\nr=Path(sys.argv[1]);data=json.loads((r/sys.argv[2]).read_text())['data'];blob=(r/sys.argv[3]).read_bytes();assert blob==base64.b64decode(data['artifact']['content'],validate=True)\nz=zipfile.ZipFile(io.BytesIO(blob));assert z.namelist()==[c['entry_name'] for c in data['clients']];assert len(z.infolist())==2\nresults=[]\nfor c in data['clients']:\n b=z.read(c['entry_name']);assert b==c['result']['artifact']['content'].encode('utf-8');p=r/sys.argv[4]/c['entry_name'];p.parent.mkdir(parents=True,exist_ok=True);p.write_bytes(b);results.append({'client_id':c['client_id'],'entry_name':c['entry_name'],'bytes':len(b),'sha256':hashlib.sha256(b).hexdigest(),'original_content_equal':True})\nprint(json.dumps({'entries':results,'zip_sha256':hashlib.sha256(blob).hexdigest(),'standard_zip_reader':True}))`;
  const result=spawnSync('python3',['-c',script,root,filename+'.response.json',filename,directory],{encoding:'utf8'});
  await writeFile(resolve(root,filename+'.verify.log'),result.stdout+result.stderr);assert.equal(result.status,0);await writeFile(resolve(root,filename+'.verify.json'),result.stdout);
}
async function allClientsBrowserProof() {
  const { chromium } = await import(pathToFileURL(resolve(deps,'browser/node_modules/playwright/index.mjs')));
  const browser=await chromium.launch({executablePath:'/usr/bin/google-chrome',headless:true,args:['--no-sandbox']});
  const page=await browser.newPage({acceptDownloads:true});page.setDefaultTimeout(30000);
  const expected=JSON.parse(await readFile(resolve(root,'expected.json'),'utf8'));
  const batch=JSON.parse(await readFile(resolve(root,'batch-request.json'),'utf8'));
  let batchPosts=0,singlePosts=0;page.on('request',r=>{if(r.url().endsWith('/subscriptions/export/all-clients'))batchPosts++;if(r.url().endsWith('/subscriptions/export'))singlePosts++;});
  try {
    await page.goto(base+'/clients');
    const liveClients=await (await fetch(base+'/api/v1/clients')).json();assert.equal(liveClients.ok,true);
    for(const input of fixture.clients) {const current=liveClients.data.find(c=>c.id===input.id);for(const key of Object.keys(input))assert.equal(current[key],input[key]);}
    await writeFile(resolve(root,'clients-readback.json'),JSON.stringify(liveClients,null,2));
    const add=async input=>{
      await page.getByRole('button',{name:`Select Client ${input.client_id}`,exact:true}).click();
      await page.getByLabel('Saved Node',{exact:true}).selectOption(nodeID);
      await page.getByRole('button',{name:'Export static links',exact:true}).click();
      await page.getByLabel('Export format',{exact:true}).selectOption(input.format);
      await page.getByLabel('Local SOCKS port',{exact:true}).fill(String(input.local_socks_port));
      for(const id of ['vless-zip-1986','hy2-zip-1986'])await page.getByLabel(`Export inbound ${id}`,{exact:true}).setChecked(id===input.selection[0].inbound_id);
      const selection=input.selection[0];
      for(const [key,value] of [['host',selection.advertised.host],['port',String(selection.advertised.port)],['sni',selection.tls.server_name],['pin',selection.tls.pin_sha256??'']])await page.getByLabel(`Export ${key} ${selection.inbound_id}`,{exact:true}).fill(value);
      await page.getByRole('button',{name:'Add to ZIP',exact:true}).click();
    };
    await add(batch.clients[0]);await add(batch.clients[1]);assert.equal(batchPosts,0);assert.equal(singlePosts,0);
    await page.getByRole('button',{name:'Open Client ZIP',exact:true}).click();
    const [response]=await Promise.all([page.waitForResponse(r=>r.url().endsWith('/subscriptions/export/all-clients')),page.getByRole('button',{name:'Preview Client ZIP',exact:true}).click()]);
    assert.equal(response.status(),200);const envelope=await response.json();assert.deepEqual(response.request().postDataJSON(),batch);
    for(let i=0;i<2;i++) {
      const c=envelope.data.clients[i],name=i===0?'vless':'hy2';assert.equal(c.client_id,fixture.clients[i].id);assert.equal(c.entry_name,`client-000${i+1}/xui-xray-client.json`);assert.equal(c.result.rows.length,1);
      const row=c.result.rows[0];assert.equal(row.source.kind,'applied');assert.equal(row.source.unapplied,false);assert.equal(row.status,'exportable');assert.equal(row.binding.present,true);assert.equal(row.binding.enabled,true);assert.equal(row.binding.selected,true);assert.equal(row.identity.changed_since_source,false);assert.equal(row.center_b.eligible,true);
      assert.deepEqual(JSON.parse(c.result.artifact.content),expected.configs[name]);
      assert.equal(c.result.artifact.content.includes(fixture.clients[1-i].vless_uuid),false);assert.equal(c.result.artifact.content.includes(fixture.clients[1-i].hy2_auth),false);
      await page.getByLabel(`ZIP file preview ${c.client_id}`,{exact:true}).waitFor();assert.equal(await page.getByLabel(`ZIP file preview ${c.client_id}`,{exact:true}).textContent(),c.result.artifact.content);assert.equal(await page.getByLabel(`ZIP URI ${c.client_id} ${row.inbound_id}`,{exact:true}).textContent(),row.uri);
    }
    const [download]=await Promise.all([page.waitForEvent('download'),page.getByRole('button',{name:'Download xui-all-clients.zip',exact:true}).click()]);
    assert.equal(download.suggestedFilename(),'xui-all-clients.zip');await download.saveAs(resolve(root,'browser.zip'));assert.equal(batchPosts,1);assert.equal(singlePosts,0);
    await verifyBatchZIP(envelope,'browser.zip','extracted');
    await writeFile(resolve(root,'browser-batch-request.json'),JSON.stringify(response.request().postDataJSON(),null,2));
    // Replacing an existing Client preserves order and invalidates the old ZIP.
    await add(batch.clients[0]);assert.equal(await page.getByRole('button',{name:'Download xui-all-clients.zip',exact:true}).isDisabled(),true);
    assert.equal(await page.getByRole('button',{name:`Remove ${fixture.clients[0].id} from ZIP`,exact:true}).count(),1);
    const summaries=await page.getByLabel('Client ZIP collection',{exact:true}).locator(':scope > article > p:first-child').allTextContents();assert.equal(summaries[0].startsWith(fixture.clients[0].id),true);assert.equal(summaries[1].startsWith(fixture.clients[1].id),true);
    await page.getByRole('button',{name:'Preview Client ZIP',exact:true}).click();
    await page.waitForFunction(()=>!Array.from(document.querySelectorAll('button')).find(b=>b.textContent==='Download xui-all-clients.zip').disabled);
    await page.getByRole('button',{name:'Save Client identity',exact:true}).click();
    assert.equal(await page.getByRole('button',{name:'Download xui-all-clients.zip',exact:true}).isDisabled(),true);
    await page.waitForFunction(()=>!Array.from(document.querySelectorAll('button')).find(b=>b.textContent==='Save Client identity').disabled);
    await page.getByRole('button',{name:`Remove ${fixture.clients[0].id} from ZIP`,exact:true}).click();
    await page.getByRole('button',{name:'Clear ZIP collection',exact:true}).click();assert.equal(await page.getByRole('button',{name:'Preview Client ZIP',exact:true}).isDisabled(),true);
    await writeFile(resolve(root,'browser-proof.json'),JSON.stringify({fixture_id:fixture.fixture_id,batch_posts:batchPosts,single_posts:singlePosts,add_performed_no_post:true,full_per_client_preview:true,zip_blob_original_bytes:true,replace_preserves_order:true,replace_invalidates:true,identity_save_invalidates:true,remove_clear:true},null,2));
    console.log('normal Clients two persisted identities -> one batch POST -> full original previews/ZIP Blob/standard unzip: PASS');
    // Different original inner formats stay unchanged inside the same ZIP.
    const mixed={clients:batch.clients.map((c,i)=>({...c,format:i===0?'raw':'base64'}))};
    const mixedResponse=await fetch(base+'/api/v1/subscriptions/export/all-clients',{method:'POST',headers:{'Content-Type':'application/json'},body:JSON.stringify(mixed)});assert.equal(mixedResponse.status,200);const mixedEnvelope=await mixedResponse.json();
    await writeFile(resolve(root,'mixed.zip'),Buffer.from(mixedEnvelope.data.artifact.content,'base64'));await verifyBatchZIP(mixedEnvelope,'mixed.zip','mixed-extracted');
    for(let i=0;i<2;i++) {const r=mixedEnvelope.data.clients[i].result;const raw=i===0?r.artifact.content:Buffer.from(r.artifact.content,'base64').toString();assert.equal(raw,r.rows.map(row=>row.uri).join('\n')+'\n');const u=new URL(r.rows[0].uri);assert.equal(decodeURIComponent(u.username),i===0?fixture.clients[i].vless_uuid:fixture.clients[i].hy2_auth);}
  } finally { await browser.close(); }
}
async function allClientsWebDependencies() {
  const directory = resolve('.local/all-clients-export/web-deps');
  await mkdir(directory, { recursive: true });
  await copyFile('web/package.json', resolve(directory, 'package.json'));
  await copyFile('web/package-lock.json', resolve(directory, 'package-lock.json'));
  await command('npm', ['ci', '--prefix', directory]);
  try { await access('web/node_modules'); } catch { await symlink(resolve(directory, 'node_modules'), 'web/node_modules'); }
}
async function allClientsPersistentSourceReceipt() {
  const script = `import base64,json,sqlite3,sys
from pathlib import Path
r=Path(sys.argv[1]);fixture=json.loads((r/'expected.json').read_text())['fixture']
db=sqlite3.connect('file:'+str(r/'controller.db')+'?mode=ro',uri=True);db.row_factory=sqlite3.Row
draft=dict(db.execute('select * from node_drafts where node_id=?',(fixture['node_id'],)).fetchone())
revision=draft['last_applied_revision'];assert revision
row=dict(db.execute('select * from node_revisions where revision_id=?',(revision,)).fetchone());assert row['node_id']==fixture['node_id']
frozen=json.loads(row['frozen']);compiled=frozen['Compiled']
assert json.loads(base64.b64decode(compiled['JSON']))==compiled['Config']
assert compiled['NodeID']==fixture['node_id']
identities={c['ClientID']:c['CoreEmail'] for c in compiled['ClientIdentities']}
source_clients={c['ID']:c for c in frozen['Clients']}
inbounds={c['tag']:c for c in compiled['Config']['inbounds']}
assert len(fixture['clients'])==len(identities)==len(source_clients)==2
assert len(compiled['InboundBindings'])==2
assert len({c['vless_uuid'] for c in fixture['clients']})==len({c['hy2_auth'] for c in fixture['clients']})==len({c['xray_user_stat_identity'] for c in fixture['clients']})==2
members=[]
for c in fixture['clients']:
    client_id=c['id'];stat=c['xray_user_stat_identity'];source=source_clients[client_id]
    assert source['VLESSUUID']==c['vless_uuid'] and source['HY2Auth']==c['hy2_auth'] and source['XrayUserStatIdentity']==stat
    assert identities[client_id]==stat
    binding=next(b for b in frozen['Bindings'] if b['ClientID']==client_id)
    assert binding['NodeID']==fixture['node_id'] and binding['Enabled'] is True
    assert set(binding['InboundIDs'])=={b['InboundID'] for b in compiled['InboundBindings']}
    for b in compiled['InboundBindings']:
        assert b['ClientIDs']==[v['id'] for v in fixture['clients']]
        inbound=inbounds[b['Tag']];assert inbound['protocol']==b['Protocol']
        clients=inbound['settings']['clients'];assert len(clients)==2
        member=next(v for v in clients if v['email']==stat)
        if b['Protocol']=='vless': assert member['id']==c['vless_uuid']
        elif b['Protocol']=='hysteria': assert member['auth']==c['hy2_auth']
        else: raise AssertionError('unexpected fixture protocol')
        members.append({'client_id':client_id,'inbound_id':b['InboundID'],'tag':b['Tag'],'protocol':b['Protocol'],'source_stat_identity':stat,'own_original_auth_matches':True})
print(json.dumps({'node_id':draft['node_id'],'revision_id':revision,'draft_version':draft['draft_version'],'source_kind':'normal Push immutable revision; read-only receipt','frozen_compiled_json_matches':True,'client_identities':compiled['ClientIdentities'],'inbound_bindings':compiled['InboundBindings'],'members':members,'stat_only_in_source_mapping':True},ensure_ascii=False))`;
  const result=spawnSync('python3',['-c',script,root],{encoding:'utf8'});
  await writeFile(resolve(root,'persistent-source.log'),result.stdout+result.stderr);assert.equal(result.status,0);
  await writeFile(resolve(root,'persistent-source.json'),result.stdout);
}


// External VE input and oracle are independent. This stage exercises the
// original final-source/F04/F06 seam before building the normal-browser proof.
async function veCapacity(stage) {
 const { freemem } = await import('node:os');
 const { statfs } = await import('node:fs/promises');
 const disk = await statfs(resolve(veTaskRoot));
 const available = Number((await readFile('/proc/meminfo','utf8')).match(/MemAvailable:\s+(\d+)/)[1])*1024;
 assert.ok(available >= 3*1024**3 && disk.bavail*disk.bsize >= 5*1024**3, 'VE resource budget unavailable');
 const {createServer} = await import('node:net');
 const ports=[...new Set([...Object.values(veCase.ports),veCase.ports.ssh+6,veCase.ports.ssh+7])];
 for (const port of ports) { const server=createServer();await new Promise((ok,reject)=>{server.once('error',reject);server.listen(port,'127.0.0.1',ok)});await new Promise(ok=>server.close(ok)); }
 const {createSocket}=await import('node:dgram');
 for(const port of ports){const socket=createSocket('udp4');await new Promise((ok,reject)=>{socket.once('error',reject);socket.bind(port,'127.0.0.1',ok)});await new Promise(ok=>socket.close(ok));}
 const {createConnection}=await import('node:net');
 const {unlink}=await import('node:fs/promises');
 for(const path of [resolve(veSocketRoot,'s'),resolve(veSocketRoot,'cm')]) {
  const listening=await new Promise((ok,reject)=>{const sock=createConnection(path,()=>{sock.destroy();ok(true)});sock.once('error',e=>['ENOENT','ECONNREFUSED'].includes(e.code)?ok(false):reject(e))});
  assert.equal(listening,false,'task UDS already listening');
  try {await unlink(path)}catch(e){if(e.code!=='ENOENT')throw e}
 }
 assert.ok(root.startsWith(resolve(veTaskRoot)+'/'));
 return {stage,at:new Date().toISOString(),available_memory:available,free_memory:freemem(),disk_free:disk.bavail*disk.bsize,ports,udp_bindable_ports:ports,uds:[resolve(veSocketRoot,'s'),resolve(veSocketRoot,'cm')],pid:process.pid,uid:process.getuid(),purpose:'private VE proof; stop tracked processes before next case',build_ram_budget:3*1024**3,runtime_ram_budget:1536*1024**2,disk_budget:5*1024**3};
}
async function veCapture(program,args,name,options={}) {
 const child=spawn(program,args,{...options,stdio:['ignore','pipe','pipe']});
 let stdout='',stderr='';child.stdout.on('data',b=>stdout+=b);child.stderr.on('data',b=>stderr+=b);
 const status=await new Promise((ok,reject)=>{child.once('error',reject);child.once('exit',ok)});
 const result={stdout,stderr,status,signal:child.signalCode};
 await writeFile(resolve(root,name+'.stdout'),result.stdout??'');await writeFile(resolve(root,name+'.stderr'),result.stderr??'');
 await writeFile(resolve(root,name+'.command.json'),JSON.stringify({program,args,status:result.status,signal:result.signal,error:result.error?.message,at:new Date().toISOString()},null,2));
 return result;
}
async function veTraffic(nativeFile, prefix, launch, stop) {
 if(generationProof)await vgCoreObservation(prefix+'-before');
 if(generationProof){const direct=await veCapture('curl',['--fail','--silent','--show-error','--max-time','5','--noproxy','*',`http://127.0.0.1:${veCase.ports.marker}/marker`],prefix+'-direct-marker');assert.equal(direct.status,0);assert.equal(direct.stdout,veCase.marker);}
 const child=await launch(resolve(deps,veCase.core_version,'xray'),['run','-config',nativeFile],prefix);
 await veWaitPort(veCase.ports.socks);
 let observer,loop,maxLoopGap=0,lastTick=Date.now();
 if(generationProof){
  await veCapture(resolve(deps,veCase.core_version,'xray'),['api','inbounduser',`--server=127.0.0.1:${veCase.ports.api}`,`-tag=${veCase.document.inbounds.find(i=>i.id===veCase.inbound_id).tag}`],prefix+'-users-before');
  observer=await launch('python3',['-u','-c',`import datetime,subprocess,time
while True:
 print(datetime.datetime.now(datetime.timezone.utc).isoformat(),flush=True)
 subprocess.run(['ss','-tinp',${JSON.stringify(`( sport = :${veCase.ports.socks} or dport = :${veCase.ports.socks} or sport = :${veCase.ports.inbound} or dport = :${veCase.ports.inbound} or sport = :${veCase.ports.marker} or dport = :${veCase.ports.marker} )`)}])
 time.sleep(.1)
`],prefix+'-connections');
  loop=setInterval(()=>{const now=Date.now();maxLoopGap=Math.max(maxLoopGap,now-lastTick);lastTick=now;},50);
 }
 let result;
 try{result=await veCapture('curl',['--fail','--silent','--show-error',...(generationProof?['--verbose','--trace-time']:[]),'--max-time','5','--noproxy','','--proxy',`socks5h://127.0.0.1:${veCase.ports.socks}`,`http://127.0.0.1:${veCase.ports.marker}/marker`],prefix+'-curl');}
 finally{if(generationProof){clearInterval(loop);await stop(observer);await writeFile(resolve(root,prefix+'-event-loop.json'),JSON.stringify({max_tick_gap_ms:Math.max(maxLoopGap,Date.now()-lastTick),interval_ms:50}));}}
 if(generationProof)await veCapture(resolve(deps,veCase.core_version,'xray'),['api','inbounduser',`--server=127.0.0.1:${veCase.ports.api}`,`-tag=${veCase.document.inbounds.find(i=>i.id===veCase.inbound_id).tag}`],prefix+'-users-after');
 if(generationProof)await vgCoreObservation(prefix+'-after');
 await stop(child);return result;
}
async function vgCoreObservation(label) {
 const pid=Number(await readFile(resolve(root,'service/pid'),'utf8'));
 let stat=null;try{stat=await readFile(`/proc/${pid}/stat`,'utf8')}catch(e){if(e.code!=='ENOENT')throw e}
 await writeFile(resolve(root,label+'-core.json'),JSON.stringify({at:new Date().toISOString(),pid,stat}));
 assert.ok(pid>0&&stat&&!stat.split(') ')[1].startsWith('Z'),'the actual service Core must still be running');
}
async function veWaitPort(port) {
 for(let n=0;n<100;n++) {try{const {createConnection}=await import('node:net');await new Promise((ok,reject)=>{const s=createConnection({host:'127.0.0.1',port},()=>{s.end();ok()});s.once('error',reject)});return}catch{await new Promise(r=>setTimeout(r,50))}}
 throw Error('VE port did not become ready: '+port);
}
async function veSeam() {
 const capacity=await veCapacity('before-seam');
 await command('/usr/local/go/bin/go',['run','./tools/static-links-proof/prepare.go','ve-prepare',root,veInputPath,veCase.case_id]);
 await writeFile(resolve(root,'capacity.json'),JSON.stringify(capacity,null,2));
 await copyFile(veInputPath,resolve(root,'input.json'));await copyFile(veOraclePath,resolve(root,'oracle.json'));
 const nativeFile=resolve(root,'seam-native.json');const nativeBytes=await readFile(nativeFile);
 assert.deepEqual(JSON.parse(nativeBytes),veOracle.x.native);
 const children=[];
 const launch=async (program,args,name)=>{const {open}=await import('node:fs/promises');const log=await open(resolve(root,name+'.log'),'a',0o600);const p=spawn(program,args,{stdio:['ignore',log.fd,log.fd],detached:true});await log.close();children.push(p);await writeFile(resolve(root,name+'.pid.json'),JSON.stringify({pid:p.pid,uid:process.getuid(),program,args,purpose:name}));return p};
 const stop=async p=>{if(p.exitCode!==null||p.signalCode!==null)return;process.kill(-p.pid,'SIGTERM');await new Promise(r=>p.once('exit',r))};
 const {createServer}=await import('node:http');let hits=0;
 const marker=createServer((req,res)=>{assert.equal(req.url,'/marker');hits++;res.end(veCase.marker)});
 try {
  await new Promise(r=>marker.listen(veCase.ports.marker,'127.0.0.1',r));
  await launch(resolve(deps,veCase.core_version,'xray'),['run','-config',resolve(root,'prepared-core.json')],'server');
  await veWaitPort(veCase.ports.inbound);
  const good=await veTraffic(nativeFile,'original',launch,stop);assert.equal(good.status,0);assert.equal(good.stdout,veOracle.marker);
  const wrong=JSON.parse(nativeBytes);wrong.outbounds[0].settings.encryption=veCase.wrong_public_encryption;
  await writeFile(resolve(root,'wrong-native.json'),JSON.stringify(wrong,null,2)+'\n');await copyFile(resolve(root,'wrong-native.json'),nativeFile);
  const beforeWrong=hits;const bad=await veTraffic(nativeFile,'wrong-public',launch,stop);assert.notEqual(bad.status,0);assert.equal(hits,beforeWrong);
  await writeFile(nativeFile,nativeBytes);const restored=await veTraffic(nativeFile,'restored',launch,stop);assert.equal(restored.status,0);assert.equal(restored.stdout,veOracle.marker);assert.deepEqual(await readFile(nativeFile),nativeBytes);
  await writeFile(resolve(root,'seam-proof.json'),JSON.stringify({case_id:veCase.case_id,core:veCase.core_version,original_status:good.status,wrong_status:bad.status,restored_status:restored.status,marker_hits:hits,native_sha256:createHash('sha256').update(nativeBytes).digest('hex'),only_public_key_changed:true,oracle_matches:true,scope:'real Compiled.JSON final through original F04/F06 native; direct Core server, normal Push/browser proof follows'},null,2));
 } finally {for(const p of children.reverse())await stop(p);await new Promise(r=>marker.close(r));await writeFile(resolve(root,'cleanup.json'),JSON.stringify({...await veCapacity('after-seam'),children:children.map(p=>({pid:p.pid,exit:p.exitCode,signal:p.signalCode}))},null,2))}
}

async function veDependencies() {
 await mkdir(deps,{recursive:true});
 if(generationProof)await vgProotDependency();
 const web=resolve(deps,'web');await mkdir(web,{recursive:true});
 for(const f of ['package.json','package-lock.json'])await copyFile(resolve('web',f),resolve(web,f));
 await command('npm',['ci','--prefix',web]);
 try{await access('web/node_modules')}catch{await symlink(resolve(web,'node_modules'),'web/node_modules')}
 await command('npm',['install','--prefix',resolve(deps,'browser'),'--no-save','playwright@1.64.0']);
 const versions={};
 for(const [version,commit,hash] of [['26.7.28','5ca6f4b7d4dc20a881d4330e498892697627ec0c','8195d909f1109b8f3d99eefe401a3c451d7bf4af71f24d3815420f77e5dd2a40'],['26.9.9','52a412d9e2f5c2a5142b1b4e2ab3771dacb8b120','1eb9175d0f0a8f8149c9230a7fc5ae66ce332ed20a53155ce61fe62e3f58b7df']]) {
  if(generationProof && version!=='26.7.28')continue;
  const directory=resolve(deps,version);await mkdir(directory,{recursive:true});const zip=resolve(directory,'xray.zip');
  try{await access(zip)}catch{await command('curl',['-fL',`https://github.com/XTLS/Xray-core/releases/download/v${version}/Xray-linux-64.zip`,'-o',zip])}
  assert.equal(createHash('sha256').update(await readFile(zip)).digest('hex'),hash);
  try{await access(resolve(directory,'xray'))}catch{await command('unzip',['-q',zip,'xray','-d',directory])}
  const result=spawnSync(resolve(directory,'xray'),['version'],{encoding:'utf8'});assert.equal(result.status,0);assert.ok(result.stdout.includes(version)&&result.stdout.includes(commit.slice(0,7)));
  versions[version]={commit,zip_sha256:hash,binary_sha256:createHash('sha256').update(await readFile(resolve(directory,'xray'))).digest('hex'),version_output:result.stdout};
 }
 const proot=spawnSync('proot',['--version'],{encoding:'utf8'});assert.equal(proot.status,0);
 const chrome=spawnSync('/usr/bin/google-chrome',['--version'],{encoding:'utf8'});assert.equal(chrome.status,0);
 await writeFile(resolve(deps,'versions.json'),JSON.stringify({xray:versions,proot:proot.stdout,chrome:chrome.stdout,playwright:'1.64.0'},null,2));
}
async function veWithBrowser(label,fn) {
 const {chromium}=await import(pathToFileURL(resolve(deps,'browser/node_modules/playwright/index.mjs')));
 const profile=resolve(root,`profile-${++veBrowserNumber}-${label}`);
 const context=await chromium.launchPersistentContext(profile,{executablePath:'/usr/bin/google-chrome',headless:true,acceptDownloads:true,args:['--no-sandbox'],env:{...process.env,TMPDIR:veShort}});
 const page=context.pages()[0]??await context.newPage();page.setDefaultTimeout(30000);
 try{return await fn(page)}finally{await context.close()}
}
async function veRecordResponse(response,name,expectedStatus=200) {
 const text=await response.text();await writeFile(resolve(root,name+'-response.json'),text);
 await writeFile(resolve(root,name+'-request.json'),JSON.stringify({url:response.url(),method:response.request().method(),body:response.request().postDataJSON(),http_status:response.status()},null,2));
 assert.equal(response.status(),expectedStatus);const value=JSON.parse(text);assert.equal(value.ok,true);return value.data;
}
async function veBrowserSave(which) {
 return veWithBrowser('save-'+which,async page=>{
  const id=veCase.node_id;const doc=structuredClone(veCase.document);
  const inbound=doc.inbounds.find(i=>i.id===veCase.inbound_id);inbound.protocol_config.decryption=veCase['decryption_'+which];
  await page.goto(base+`/nodes/${encodeURIComponent(id)}/xray`);
  await page.getByLabel('inbounds',{exact:true}).fill(JSON.stringify(doc.inbounds,null,2));
  const [saveResponse]=await Promise.all([page.waitForResponse(r=>r.url().endsWith(`/nodes/${encodeURIComponent(id)}/draft`)&&r.request().method()==='PATCH'),page.getByRole('button',{name:'Save Draft',exact:true}).click()]);
  const saved=await veRecordResponse(saveResponse,'save-'+which);
  assert.equal(saved.document.inbounds.find(i=>i.id===inbound.id).protocol_config.decryption,veCase['decryption_'+which]);
  assert.deepEqual(saveResponse.request().postDataJSON().inbounds,doc.inbounds);
  const [compiledResponse]=await Promise.all([page.waitForResponse(r=>r.url().endsWith('/draft/compile')),page.getByRole('button',{name:'Compile saved Draft',exact:true}).click()]);
  const compiled=await veRecordResponse(compiledResponse,'compile-'+which);
  const final=compiled.config.inbounds.find(i=>i.tag===inbound.tag);assert.equal(final.settings.decryption,veCase['decryption_'+which]);
  assert.deepEqual(compiled.json,compiled.config);assert.ok(compiled.inbound_bindings.some(b=>b.InboundID===inbound.id&&b.ClientIDs.includes(veCase.client.id)));
  if(which==='x') {
   await page.goto(base+'/clients');await page.getByRole('button',{name:'Select Client '+veCase.client.id,exact:true}).click();await page.getByLabel('Saved Node',{exact:true}).selectOption(id);
   await page.getByLabel('Inbound '+inbound.id,{exact:true}).setChecked(true);await page.getByLabel('Binding enabled',{exact:true}).selectOption('true');
   const [bindingResponse]=await Promise.all([page.waitForResponse(r=>r.url().endsWith('/assign')&&r.request().method()==='POST'),page.getByRole('button',{name:'Save Binding',exact:true}).click()]);
   const binding=await veRecordResponse(bindingResponse,'binding-save');assert.equal(binding.enabled,true);assert.deepEqual(binding.inbound_ids,[inbound.id]);assert.equal(binding.node_id,id);assert.equal(binding.client_id,veCase.client.id);
  }
 });
}
async function veConfigureExport(page,source,format) {
 await page.goto(base+'/clients');await page.getByRole('button',{name:'Select Client '+veCase.client.id,exact:true}).click();await page.getByLabel('Saved Node',{exact:true}).selectOption(veCase.node_id);
 await page.getByRole('button',{name:'Export static links',exact:true}).click();await page.getByLabel('Export source',{exact:true}).selectOption(source);await page.getByLabel('Export format',{exact:true}).selectOption(format);
 if(format==='xray_json')await page.getByLabel('Local SOCKS port',{exact:true}).fill(String(veCase.ports.socks));
 await page.getByLabel('Export host '+veCase.inbound_id,{exact:true}).fill('127.0.0.1');await page.getByLabel('Export port '+veCase.inbound_id,{exact:true}).fill(String(veCase.ports.inbound));
}
function veAssertPublic(result,which,source) {
 assert.equal(result.rows.length,1);const row=result.rows[0];assert.equal(row.status,'exportable');assert.equal(row.source.kind,source);assert.equal(row.source.unapplied,source==='saved_draft');
 assert.equal(row.binding.present,true);assert.equal(row.binding.enabled,true);assert.equal(row.binding.selected,true);assert.equal(row.center_b.eligible,true);assert.ok(row.center_a.quota_bytes>0);
 assert.equal(new URL(row.uri).searchParams.get('encryption'),veOracle[which].encryption);
 const publicText=JSON.stringify(result);
 for(const key of [...veCase.decryption_x.split('.').slice(3),...veCase.decryption_y.split('.').slice(3)].filter(s=>s.length>=20))assert.ok(!publicText.includes(key),'server private key/seed leaked');
 assert.ok(!publicText.includes(veCase.decryption_x)&&!publicText.includes(veCase.decryption_y));
}
async function veBrowserExport(which,source,label) {
 return veWithBrowser(label,async page=>{
  let posts=0;page.on('request',r=>{if(r.url().endsWith('/subscriptions/export'))posts++});
  await veConfigureExport(page,source,'xray_json');
  const [response]=await Promise.all([page.waitForResponse(r=>r.url().endsWith('/subscriptions/export')),page.getByRole('button',{name:'Preview static links',exact:true}).click()]);
  const result=await veRecordResponse(response,label);veAssertPublic(result,which,source);assert.deepEqual(JSON.parse(result.artifact.content),veOracle[which].native);
  await page.getByLabel('Xray client JSON preview',{exact:true}).waitFor();assert.equal(await page.getByLabel('Xray client JSON preview',{exact:true}).textContent(),result.artifact.content);
  const [download]=await Promise.all([page.waitForEvent('download'),page.getByRole('button',{name:'Download xui-xray-client.json',exact:true}).click()]);await download.saveAs(resolve(root,label+'.json'));assert.equal((await readFile(resolve(root,label+'.json'))).toString(),result.artifact.content);assert.equal(posts,1);
  await writeFile(resolve(root,label+'-proof.json'),JSON.stringify({posts,source,which,runtime:result.rows[0].runtime.state,revision:result.rows[0].source.revision_id,profile:veBrowserNumber,preview_blob_original:true},null,2));
  return result;
 });
}
async function veNativeConsumption(start,stop) {
 const path=resolve(root,'browser-x.json'),original=await readFile(path);
 const first=await veTraffic(path,'blob-original',start,stop);assert.equal(first.status,0);assert.equal(first.stdout,veOracle.marker);
 const wrong=JSON.parse(original);wrong.outbounds[0].settings.encryption=veCase.wrong_public_encryption;const wrongPath=resolve(root,'blob-wrong-native.json');await writeFile(wrongPath,JSON.stringify(wrong,null,2)+'\n');
 if(!generationProof)await copyFile(wrongPath,path);
 const bad=await veTraffic(generationProof?wrongPath:path,'blob-wrong-public',start,stop);assert.notEqual(bad.status,0);
 if(generationProof)assert.deepEqual(await readFile(path),original);else await writeFile(path,original);
 const restored=await veTraffic(path,'blob-restored',start,stop);assert.equal(restored.status,0);assert.equal(restored.stdout,veOracle.marker);assert.deepEqual(await readFile(path),original);
 await writeFile(resolve(root,'blob-consumption.json'),JSON.stringify({sha256:createHash('sha256').update(original).digest('hex'),original_exit:first.status,wrong_exit:bad.status,restored_exit:restored.status,only_public_encryption_changed:true,original_blob_restored:true},null,2));
}
async function veHTTP(path,request,name) {
 const response=await fetch(base+path,{method:'POST',headers:{'Content-Type':'application/json'},body:JSON.stringify(request)});
 const value=await response.json();await writeFile(resolve(root,name+'.json'),JSON.stringify({request,http_status:response.status,envelope:value},null,2));assert.equal(response.status,200);assert.equal(value.ok,true);return value.data;
}
async function veFormatProof() {
 const req=JSON.parse(await readFile(resolve(root,'request.json'),'utf8'));
 for(const format of ['raw','base64']) {
  const result=await veHTTP('/api/v1/subscriptions/export',{...req,format},'format-'+format);veAssertPublic(result,'x','applied');
  const actual=format==='raw'?result.artifact.content:Buffer.from(result.artifact.content,'base64').toString();assert.equal(actual,result.rows.map(r=>r.uri).join('\n')+'\n');
 }
 await veWithBrowser('zip',async page=>{
  await veConfigureExport(page,'applied','xray_json');await page.getByRole('button',{name:'Add to ZIP',exact:true}).click();await page.getByRole('button',{name:'Open Client ZIP',exact:true}).click();
  const [response]=await Promise.all([page.waitForResponse(r=>r.url().endsWith('/subscriptions/export/all-clients')),page.getByRole('button',{name:'Preview Client ZIP',exact:true}).click()]);
  const data=await veRecordResponse(response,'zip');assert.equal(data.clients.length,1);veAssertPublic(data.clients[0].result,'x','applied');
  const [download]=await Promise.all([page.waitForEvent('download'),page.getByRole('button',{name:'Download xui-all-clients.zip',exact:true}).click()]);await download.saveAs(resolve(root,'browser.zip'));
  assert.deepEqual(await readFile(resolve(root,'browser.zip')),Buffer.from(data.artifact.content,'base64'));
  const result=await veCapture('python3',['-c',`import json,sys,zipfile,pathlib
r=pathlib.Path(sys.argv[1]);d=json.loads((r/'zip-response.json').read_text())['data'];z=zipfile.ZipFile(r/'browser.zip');assert z.namelist()==[c['entry_name'] for c in d['clients']]
for c in d['clients']:
 b=z.read(c['entry_name']);assert b==c['result']['artifact']['content'].encode();p=r/'zip-extracted'/c['entry_name'];p.parent.mkdir(parents=True,exist_ok=True);p.write_bytes(b)
print('standard ZIP reader: every entry equals same-response artifact bytes')`,root],'zip-reader');assert.equal(result.status,0);
 });
}
async function veBlockedProof() {
 await veWithBrowser('blocked-binding',async page=>{
  await page.goto(base+'/clients');await page.getByRole('button',{name:'Select Client '+veCase.client.id,exact:true}).click();await page.getByLabel('Saved Node',{exact:true}).selectOption(veCase.node_id);await page.getByLabel('Binding enabled',{exact:true}).selectOption('false');
  const [response]=await Promise.all([page.waitForResponse(r=>r.url().endsWith('/assign')),page.getByRole('button',{name:'Save Binding',exact:true}).click()]);await veRecordResponse(response,'blocked-binding');
 });
 const req=JSON.parse(await readFile(resolve(root,'request.json'),'utf8'));
 for(const format of ['raw','base64','xray_json']) {
  const r=await veHTTP('/api/v1/subscriptions/export',{...req,format},'blocked-'+format);assert.equal(r.artifact,null);assert.equal(r.rows[0].uri,null);assert.equal(r.rows[0].status,'blocked');assert.ok(r.rows[0].reasons.some(v=>v.code==='binding_disabled'));
 }
 const zip=await veHTTP('/api/v1/subscriptions/export/all-clients',{clients:[req]},'blocked-zip');assert.equal(zip.artifact,null);assert.equal(zip.clients[0].result.artifact,null);
}
async function vePersistentReceipt() {
 const applied=JSON.parse(await readFile(resolve(root,'persistent-applied.json'),'utf8'));
 const saved=JSON.parse(await readFile(resolve(root,'persistent-saved.json'),'utf8'));
 assert.equal(applied.Reason,'');assert.ok(applied.RevisionID);assert.equal(saved.Draft.last_applied_revision,applied.RevisionID);
 const x=applied.Frozen,y=saved;const inbound=veCase.document.inbounds.find(i=>i.id===veCase.inbound_id);
 for(const [name,frozen] of [['x',x],['y',y]]) {
  assert.deepEqual(JSON.parse(Buffer.from(frozen.Compiled.JSON,'base64')),frozen.Compiled.Config);
  assert.equal(frozen.Compiled.Config.inbounds.find(i=>i.tag===inbound.tag).settings.decryption,veCase['decryption_'+name]);
  assert.equal(frozen.Draft.document.inbounds.find(i=>i.id===inbound.id).protocol_config.decryption,veCase['decryption_'+name]);
  const binding=frozen.Bindings.find(b=>b.ClientID===veCase.client.id);assert.equal(binding.NodeID,veCase.node_id);assert.deepEqual(binding.InboundIDs,[veCase.inbound_id]);
  const members=frozen.Compiled.Config.inbounds.find(i=>i.tag===inbound.tag).settings.clients;
  if(binding.Enabled){const member=members.find(c=>c.email===veCase.client.xray_user_stat_identity);assert.ok(member);assert.equal(member.id,veCase.client.vless_uuid)}else assert.deepEqual(members,[]);
 }
 assert.equal(x.Bindings.find(b=>b.ClientID===veCase.client.id).Enabled,true);assert.equal(y.Bindings.find(b=>b.ClientID===veCase.client.id).Enabled,false);
 const compiledY=JSON.parse(await readFile(resolve(root,'compile-y-response.json'),'utf8')).data;
 const yMember=compiledY.config.inbounds.find(i=>i.tag===inbound.tag).settings.clients.find(c=>c.email===veCase.client.xray_user_stat_identity);assert.ok(yMember);assert.equal(yMember.id,veCase.client.vless_uuid);
 const calls=(await readFile(resolve(root,'transport.jsonl'),'utf8')).trim().split('\n').map(v=>JSON.parse(v));
 const pushes=calls.filter(v=>v.kind==='exec'&&v.command.startsWith('xnode deploy apply --json --bundle '));assert.equal(pushes.length,1,'only the original explicit Push may deploy');
 const key=await readFile(resolve(root,'secret-key'),'utf8');assert.equal(key,veCase.secret_key_base64+'\n');
 await writeFile(resolve(root,'persistent-proof.json'),JSON.stringify({revision:applied.RevisionID,applied_version:x.Draft.draft_version,saved_version:y.Draft.draft_version,immutable_applied_x:true,saved_draft_y:true,applied_binding_enabled:true,current_binding_disabled:true,explicit_deploy_commands:pushes.length,db_key_sha256:createHash('sha256').update(key).digest('hex'),source_json_config_equal:true,original_member_stat_uuid:true},null,2));
}
async function veBinaryReceipt() {
 const binaries={};for(const name of (generationProof ? ['controller','xnode','xnode-agent','prepare'] : ['controller','controller-trace','xnode','xnode-agent','prepare'])){const b=await readFile(resolve(root,name));binaries[name]={bytes:b.length,sha256:createHash('sha256').update(b).digest('hex')}}
 const files={};for(const [name,path] of [['input',veInputPath],['oracle',veOraclePath]])files[name]=createHash('sha256').update(await readFile(path)).digest('hex');
 await writeFile(resolve(root,'binary-manifest.json'),JSON.stringify({binaries,files,versions:JSON.parse(await readFile(resolve(deps,'versions.json'),'utf8'))},null,2));
 if(generationProof){const selected=JSON.parse(await readFile(resolve(deps,'fixed-proot.json'),'utf8'));assert.equal(selected.binary,vgProot);assert.equal(selected.binary_sha256,createHash('sha256').update(await readFile(vgProot)).digest('hex'));await writeFile(resolve(root,'selected-proot.json'),JSON.stringify(selected,null,2));}
}

async function vgProotDependency() {
 const source=resolve(deps,'proot-'+vgProotCommit),archive=resolve(deps,'proot-'+vgProotCommit+'.tar.gz');
 const url='https://codeload.github.com/proot-me/proot/tar.gz/'+vgProotCommit;
 try{await access(vgProot)}catch{
  await command('curl',['-fL',url,'-o',archive]);await mkdir(source,{recursive:true});
  await command('tar',['-xzf',archive,'--strip-components=1','-C',source]);await command('make',['-C',resolve(source,'src'),'-j4']);
 }
 const version=spawnSync(vgProot,['--version'],{encoding:'utf8'});assert.equal(version.status,0);
 await writeFile(resolve(deps,'fixed-proot.json'),JSON.stringify({source_commit:vgProotCommit,url,archive,archive_sha256:createHash('sha256').update(await readFile(archive)).digest('hex'),binary:vgProot,binary_sha256:createHash('sha256').update(await readFile(vgProot)).digest('hex'),version:version.stdout,build:['make','-C',resolve(source,'src'),'-j4']},null,2));
}

async function veSourceReceipt() {
 const files=generationProof ? ['web/src/features/xray/InboundBasicEditor.tsx','web/src/pages/XrayPage.tsx','web/tests/InboundBasicEditor.component.test.mjs','web/tests/XrayPage.component.test.mjs','tools/static-links-proof/prepare.go','tools/static-links-proof/run.mjs','tools/static-links-proof/vless_generation_oracle.go'] : ['internal/controller/export/vless.go','internal/controller/export/vless_encryption.go','internal/controller/export/vless_encryption_test.go','tools/static-links-proof/prepare.go','tools/static-links-proof/run.mjs'];
 const hashes={};await mkdir(resolve(root,'source'),{recursive:true});
 for(const file of files){const bytes=await readFile(file);hashes[file]=createHash('sha256').update(bytes).digest('hex');await writeFile(resolve(root,'source',file.replaceAll('/','__')),bytes)}
 await writeFile(resolve(root,'source-receipt.json'),JSON.stringify(hashes,null,2));
}

// #2174 keeps the original server/SSH/CLI/UDS/Agent/Core scaffold. Only its
// authored fixture, real Basic interaction and browser Push differ from #2171.
async function vgSnapshot(label) {
 const script = `import sqlite3,json,base64,sys
c=sqlite3.connect('file:'+sys.argv[1]+'?mode=ro',uri=True);c.execute('BEGIN')
def cell(x):return {'blob_base64':base64.b64encode(x).decode()} if isinstance(x,bytes) else x
schema=c.execute("SELECT type,name,tbl_name,sql FROM sqlite_master ORDER BY type,name").fetchall();out={'schema':schema,'tables':{}}
for (t,) in c.execute("SELECT name FROM sqlite_master WHERE type='table' ORDER BY name").fetchall():
 q='"'+t.replace('"','""')+'"';cols=[x[1] for x in c.execute('PRAGMA table_info('+q+')')];rows=[[cell(x) for x in row] for row in c.execute('SELECT * FROM '+q)];rows.sort(key=lambda x:json.dumps(x,sort_keys=True));out['tables'][t]={'columns':cols,'rows':rows}
print(json.dumps(out,sort_keys=True))`;
 const result=await veCapture('python3',['-c',script,resolve(root,'controller.db')],'db-'+label);
 assert.equal(result.status,0);return JSON.parse(result.stdout);
}
async function vgCompareDB(before,label,save=false) {
 const after=await vgSnapshot(label),poll=[];
 assert.deepEqual(after.schema,before.schema);
 // PollNode writes only these observation columns through snapshots/{upsert,
 // observation,traffic_history}.go. Record cell/append deltas, never exempt a
 // whole table, another Node, an existing history row, or the traffic ledger.
 for(const [table,old] of Object.entries(before.tables)){
  const current=after.tables[table];
  if(JSON.stringify(current)===JSON.stringify(old))continue;
  assert.deepEqual(current.columns,old.columns);
  if(['node_snapshots','node_observations'].includes(table)){
   const node=old.columns.indexOf('node_id');assert.ok(node>=0);
   assert.deepEqual(current.rows.filter(r=>r[node]!==veCase.node_id),old.rows.filter(r=>r[node]!==veCase.node_id));
   const previous=old.rows.filter(r=>r[node]===veCase.node_id),next=current.rows.filter(r=>r[node]===veCase.node_id);
   assert.ok(previous.length<=1);assert.equal(next.length,1);
   const allowed=table==='node_snapshots'?['state','observed_at']:['received_at','raw'];
   assert.deepEqual([...old.columns].sort(),['node_id',...allowed].sort());
   const changes=[];
   for(let i=0;i<old.columns.length;i++)if(!previous.length||JSON.stringify(previous[0][i])!==JSON.stringify(next[0][i])){
    assert.ok(allowed.includes(old.columns[i])||(!previous.length&&old.columns[i]==='node_id'));
    changes.push({column:old.columns[i],before:previous[0]?.[i]??null,after:next[0][i]});
   }
   poll.push({table,node_id:veCase.node_id,operation:previous.length?'update':'insert',changes});continue;
  }
  if(table==='node_traffic_history'){
   assert.deepEqual([...old.columns].sort(),['sample_id','node_id','received_at','raw'].sort());
   const id=old.columns.indexOf('sample_id'),node=old.columns.indexOf('node_id');
   const oldIDs=new Set(old.rows.map(r=>r[id]));
   assert.deepEqual(current.rows.filter(r=>oldIDs.has(r[id])),old.rows);
   const added=current.rows.filter(r=>!oldIDs.has(r[id]));assert.ok(added.length>0);
   for(const row of added){assert.equal(row[node],veCase.node_id);assert.ok(row[id]>Math.max(0,...oldIDs));}
   poll.push({table,operation:'append',columns:current.columns,rows:added});continue;
  }
  if(table==='sqlite_sequence'){
   const name=old.columns.indexOf('name'),seq=old.columns.indexOf('seq');
   assert.deepEqual(current.rows.filter(r=>r[name]!=='node_traffic_history'),old.rows.filter(r=>r[name]!=='node_traffic_history'));
   const next=current.rows.find(r=>r[name]==='node_traffic_history');assert.ok(next);
   const history=after.tables.node_traffic_history,id=history.columns.indexOf('sample_id');
   assert.equal(next[seq],Math.max(...history.rows.map(r=>r[id])));
   poll.push({table,name:'node_traffic_history',column:'seq',before:old.rows.find(r=>r[name]==='node_traffic_history')?.[seq]??null,after:next[seq]});continue;
  }
  if(save && table==='node_drafts'){
   assert.deepEqual(current.columns,old.columns);assert.equal(current.rows.length,old.rows.length);
   const col=Object.fromEntries(old.columns.map((x,i)=>[x,i]));
   for(let r=0;r<old.rows.length;r++){
    if(old.rows[r][col.node_id]!==veCase.node_id){assert.deepEqual(current.rows[r],old.rows[r]);continue;}
    const changed=old.columns.filter((_,i)=>JSON.stringify(old.rows[r][i])!==JSON.stringify(current.rows[r][i]));
    assert.deepEqual(changed.sort(),['document','draft_version','updated_at']);
    assert.equal(current.rows[r][col.draft_version],old.rows[r][col.draft_version]+1);
    const oldDoc=JSON.parse(old.rows[r][col.document]),newDoc=JSON.parse(current.rows[r][col.document]);
    oldDoc.inbounds.find(i=>i.id===veCase.inbound_id).protocol_config.decryption=newDoc.inbounds.find(i=>i.id===veCase.inbound_id).protocol_config.decryption;
    assert.deepEqual(newDoc,oldDoc,'Save preserves every other typed persistent field');
   }
  }else assert.deepEqual(current,old,'unexpected persistent mutation: '+table);
 }
 await writeFile(resolve(root,'db-'+label+'-comparison.json'),JSON.stringify({save,draft_columns:save?['document','draft_version','updated_at']:[],independent_poll_changes:poll},null,2));
 return after;
}
async function vgOpen(page) {
 await page.goto(base+`/nodes/${encodeURIComponent(veCase.node_id)}/xray`);
 await page.getByLabel('Existing local inbound',{exact:true}).selectOption('0');
 await page.getByRole('button',{name:'Edit inbound basic fields',exact:true}).click();
}
function vgCheckCompile(compiled,which) {
 const config=(vgExpected??vgTemplate)['compiled_config_'+which];
 assert.deepEqual(compiled.config,config);assert.deepEqual(compiled.json,config);
 assert.deepEqual(Object.keys(compiled).sort(),['service_identities','relay_outbounds','node_id','core_type','target_version','api_address','config','json','client_identities','inbound_bindings','outbound_identities','warnings','validation','trace'].sort());
 assert.equal(compiled.node_id,veCase.node_id);assert.equal(compiled.core_type,'xray');assert.equal(compiled.target_version,veCase.core_version);assert.equal(compiled.api_address,veCase.document.core.api_address);
 assert.deepEqual(compiled.client_identities,[{ClientID:veCase.client.id,CoreEmail:veCase.client.xray_user_stat_identity}]);
 const inbound=veCase.document.inbounds[0],outbound=veCase.document.outbounds[0];
 assert.deepEqual(compiled.inbound_bindings,[{ServiceIDs:null,InboundID:inbound.id,Tag:inbound.tag,Protocol:'vless',ClientIDs:[veCase.client.id]}]);
 assert.deepEqual(compiled.outbound_identities,[{OutboundID:outbound.id,Tag:outbound.tag,Protocol:'freedom'}]);
 assert.equal(compiled.service_identities,null);assert.equal(compiled.relay_outbounds,null);
 assert.equal(compiled.warnings,null);assert.deepEqual(compiled.validation,{valid:true,findings:[]});
 assert.deepEqual(compiled.trace,{node:{[veCase.node_id]:['']},inbound:{[inbound.id]:['/inbounds/1']},outbound:{[outbound.id]:['/outbounds/0']},client:{[veCase.client.id]:['/inbounds/1/settings/clients/0']}});
}
async function vgCompile(page,which,label) {
 const before=await vgSnapshot(label+'-before');
 const [response]=await Promise.all([page.waitForResponse(r=>r.url().endsWith('/draft/compile')),page.getByRole('button',{name:'Compile saved Draft',exact:true}).click()]);
 const compiled=await veRecordResponse(response,label);vgCheckCompile(compiled,which);await vgCompareDB(before,label+'-after');return compiled;
}
async function vgGenerate(page,label) {
 const button=page.getByRole('button',{name:'Generate X25519 VLESS Encryption',exact:true});
 const [response]=await Promise.all([page.waitForResponse(r=>r.url().endsWith('/security/reality/keypair')),button.click()]);
 assert.equal(response.request().method(),'POST');assert.equal(response.request().postData(),null);assert.equal(new URL(response.url()).search,'');assert.equal(response.headers()['cache-control'],'no-store');
 const envelope=await response.json();assert.equal(response.status(),200);assert.equal(envelope.ok,true);assert.ok(envelope.request_id);
 await writeFile(resolve(root,label+'-response.json'),JSON.stringify(envelope,null,2),{mode:0o600});
 await writeFile(resolve(root,label+'-request.json'),JSON.stringify({url:response.url(),method:'POST',body:null,status:response.status(),cache_control:response.headers()['cache-control'],request_id:envelope.request_id}));
 const value='mlkem768x25519plus.native.600s.'+envelope.data.private_key;
 await page.getByLabel('decryption value',{exact:true}).waitFor();assert.equal(await page.getByLabel('decryption value',{exact:true}).inputValue(),value);
 assert.equal(await page.getByLabel('decryption value',{exact:true}).getAttribute('type'),'password');return envelope;
}
async function vgBrowserSave(which) {
 return veWithBrowser('basic-save-'+which,async page=>{
  let generations=0;page.on('request',r=>{if(r.url().endsWith('/security/reality/keypair'))generations++});
  await vgOpen(page);
  const before=await vgSnapshot('basic-'+which+'-before'),initialTexts={};
  for(const group of ['inbounds','outbounds','core','raw_patch'])initialTexts[group]=await page.getByLabel(group,{exact:true}).inputValue();
  if(which==='x'){
   await vgGenerate(page,'cancelled-generation');assert.equal(generations,1);
   for(const group of Object.keys(initialTexts))assert.equal(await page.getByLabel(group,{exact:true}).inputValue(),initialTexts[group]);
   await page.getByRole('button',{name:'Cancel basic edit',exact:true}).click();await vgCompareDB(before,'generation-cancel');
   await page.getByRole('button',{name:'Edit inbound basic fields',exact:true}).click();
   await vgGenerate(page,'generation-x');assert.equal(generations,2);
   const result=await veCapture('/usr/local/go/bin/go',['run',resolve(veInputPath,'../oracle.go'),resolve(root,'generation-x-response.json'),veOraclePath,resolve(root,'expected.json')],'independent-oracle');assert.equal(result.status,0);
   vgExpected=JSON.parse(await readFile(resolve(root,'expected.json'),'utf8'));veCase.decryption_x=vgExpected.decryption_x;
   veOracle={x:{native:vgExpected.native_x,encryption:vgExpected.native_x.outbounds[0].settings.encryption},y:{native:vgExpected.native_y,encryption:vgExpected.native_y.outbounds[0].settings.encryption},marker:vgExpected.marker};
  }else{
   await page.getByLabel('decryption action',{exact:true}).selectOption('set');await page.getByLabel('decryption value',{exact:true}).fill(veCase.decryption_y);assert.equal(generations,0);
  }
  await vgCompareDB(before,'generated-'+which);
  await page.getByRole('button',{name:'Submit to local Draft',exact:true}).click();
  const expectedLocal=JSON.parse(initialTexts.inbounds);expectedLocal.find(i=>i.id===veCase.inbound_id).protocol_config.decryption=veCase['decryption_'+which];
  assert.deepEqual(JSON.parse(await page.getByLabel('inbounds',{exact:true}).inputValue()),expectedLocal);
  for(const group of ['outbounds','core','raw_patch'])assert.equal(await page.getByLabel(group,{exact:true}).inputValue(),initialTexts[group]);
  await vgCompareDB(before,'submitted-'+which);
  // Compile saved source before Save proves generation/Submit did not persist.
  await vgCompile(page,which==='x'?'initial':'x','unsaved-compile-'+which);
  const [response]=await Promise.all([page.waitForResponse(r=>r.url().endsWith('/draft')&&r.request().method()==='PATCH'),page.getByRole('button',{name:'Save Draft',exact:true}).click()]);
  const saved=await veRecordResponse(response,'save-'+which);assert.equal(saved.document.inbounds.find(i=>i.id===veCase.inbound_id).protocol_config.decryption,veCase['decryption_'+which]);
  await vgCompareDB(before,'saved-'+which,true);await vgCompile(page,which,'compile-'+which);
  await writeFile(resolve(root,'basic-save-'+which+'-proof.json'),JSON.stringify({generations,original_basic_submit:true,local_only_before_save:true,save_version:saved.draft_version,other_values_preserved:true}));
 });
}
async function vgBrowserPush() {
 return veWithBrowser('explicit-push',async page=>{
  await page.goto(base+'/deployments');await page.getByLabel('Select a node',{exact:true}).selectOption(veCase.node_id);
  const [response]=await Promise.all([page.waitForResponse(r=>r.url().endsWith('/push')&&r.request().method()==='POST'),page.getByRole('button',{name:'Push saved configuration',exact:true}).click()]);
  const task=await veRecordResponse(response,'web-push',202);assert.deepEqual(response.request().postDataJSON(),{});
  const panel=page.getByRole('region',{name:'Saved Push Task '+task.id,exact:true});
  for(let n=0;n<100;n++){
   const [read]=await Promise.all([page.waitForResponse(r=>r.url().endsWith('/tasks/'+task.id)),panel.getByRole('button',{name:'Refresh',exact:true}).click()]);
   const result=await read.json();if(['succeeded','failed'].includes(result.data.status)){
    await writeFile(resolve(root,'web-push-result.json'),JSON.stringify(result,null,2));assert.equal(result.data.status,'succeeded');assert.equal(result.data.phase,'applied');await panel.getByText('Application completed.',{exact:true}).waitFor();return {ok:true,data:task};
   }await page.waitForTimeout(100);
  }throw Error('explicit Push result did not finish');
 });
}
async function vgReread() {
 return veWithBrowser('same-db-controls',async page=>{
  const before=await vgSnapshot('reread-before');await vgOpen(page);
  assert.equal(await page.getByLabel('decryption action',{exact:true}).inputValue(),'keep');
  await page.getByLabel('decryption action',{exact:true}).selectOption('set');assert.equal(await page.getByLabel('decryption value',{exact:true}).inputValue(),veCase.decryption_x);assert.equal(await page.getByLabel('decryption value',{exact:true}).getAttribute('type'),'password');
  assert.equal(await page.getByLabel('Inbound tag',{exact:true}).inputValue(),veCase.document.inbounds[0].tag);
  await page.getByRole('button',{name:'Cancel basic edit',exact:true}).click();await vgCompareDB(before,'reread-after');await vgCompile(page,'x','reopened-compile-x');
  await writeFile(resolve(root,'reread-proof.json'),JSON.stringify({same_db_key:true,new_profile:true,actual_password_control:true,cancel_without_save:true}));
 });
}
async function vgPersistentReceipt() {
 const agent=await readFile(resolve(root,'agent.log'),'utf8');assert.doesNotMatch(agent,/signal: (segmentation fault|aborted)|phase=recovery|recovery_restored=/,'service observation must not trigger Core recovery');
 const service=(await readFile(resolve(root,'service-commands.jsonl'),'utf8')).trim().split('\n').map(s=>JSON.parse(s));
 assert.ok(service.every(c=>!c.signal));
 assert.deepEqual(service.filter(c=>c.name==='systemctl'&&['stop','daemon-reload','start','restart'].includes(c.args[0])).map(c=>c.args[0]),['stop','daemon-reload','start'],'only the original Push may install/start Core');
 const observations=[];for(const label of ['blob-first-before','blob-first-after','blob-original-before','blob-original-after','blob-wrong-public-before','blob-wrong-public-after','blob-restored-before','blob-restored-after','after-save-y'])observations.push(JSON.parse(await readFile(resolve(root,label+'-core.json'),'utf8')));
 assert.equal(new Set(observations.map(o=>o.pid)).size,1,'Core must stay the same through Blob controls and Save-only Y');
 await writeFile(resolve(root,'service-observation-proof.json'),JSON.stringify({no_signal_fault_or_recovery:true,service_commands:service.length,only_original_push_installs:true,core_pid:observations[0].pid,core_observations:observations.length}));
 const applied=JSON.parse(await readFile(resolve(root,'persistent-applied.json'),'utf8')),saved=JSON.parse(await readFile(resolve(root,'persistent-saved.json'),'utf8'));
 assert.equal(applied.Reason,'');assert.equal(saved.Draft.last_applied_revision,applied.RevisionID);
 assert.deepEqual(applied.Frozen.Compiled.Config,vgExpected.compiled_config_x);assert.deepEqual(saved.Compiled.Config,vgExpected.compiled_config_y);
 for(const frozen of [applied.Frozen,saved]){
  assert.deepEqual(JSON.parse(Buffer.from(frozen.Compiled.JSON,'base64')),frozen.Compiled.Config);
  const binding=frozen.Bindings.find(b=>b.ClientID===veCase.client.id);assert.equal(binding.Enabled,true);assert.deepEqual(binding.InboundIDs,veCase.binding.inbound_ids);
 }
 const calls=(await readFile(resolve(root,'transport.jsonl'),'utf8')).trim().split('\n').map(v=>JSON.parse(v));assert.equal(calls.filter(v=>v.kind==='exec'&&v.command.startsWith('xnode deploy apply --json --bundle ')).length,1);
 const seal=JSON.parse(await readFile(resolve(veInputPath,'../seal.json'),'utf8'));
 const sealed=seal.sha256??seal.files;
 assert.ok(sealed&&Object.keys(sealed).length>0,'original Worker or PM seal entries required');
 for(const [file,hash] of Object.entries(sealed))assert.equal(createHash('sha256').update(await readFile(resolve(veInputPath,'..',file))).digest('hex'),hash,'sealed intake changed');
 const templateHash=createHash('sha256').update(await readFile(veOraclePath)).digest('hex');
 assert.equal(templateHash,createHash('sha256').update(await readFile(resolve(root,'oracle.json'))).digest('hex'),'active template changed since pre-API copy');
 const originalTemplate=Object.entries(sealed).find(([file])=>resolve(veInputPath,'..',file)===veOraclePath);
 if(originalTemplate)assert.equal(templateHash,originalTemplate[1]);
 else {
  const revision=JSON.parse(await readFile(resolve(veInputPath,'../..','template-v2-seal.json'),'utf8'));
  assert.equal(veOraclePath,revision.new_template.path);assert.equal(templateHash,revision.new_template.sha256);
  assert.equal(createHash('sha256').update(await readFile(resolve(veInputPath,'../seal.json'))).digest('hex'),revision.original_seal_sha256);
 }
 await writeFile(resolve(root,'persistent-proof.json'),JSON.stringify({applied_x_revision:applied.RevisionID,saved_y_unapplied:true,one_web_push:true,bindings_and_original_identity_preserved:true,sealed_intake_unchanged:true,original_seal_format:seal.sha256?'sha256':'files',active_template_path:veOraclePath,active_template_sha256:templateHash,expected_sha256:createHash('sha256').update(await readFile(resolve(root,'expected.json'))).digest('hex')}));
}
