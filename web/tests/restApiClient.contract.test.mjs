import assert from 'node:assert/strict';
import { fileURLToPath } from 'node:url';
import { createServer } from 'vite';

const vite = await createServer({
  root: fileURLToPath(new URL('..', import.meta.url)),
  server: { middlewareMode: true },
  appType: 'custom',
});

try {
  if (process.env.XUI_COMMAND_TEMPLATES_ONLY === '1') {
    const { restApiClient } = await vite.ssrLoadModule('/src/api/restApiClient.ts?command-templates');
    const calls = [], node = 'node /?', id = 'https-basic-status';
    const input = { template_version: '2', params: { url: 'https://example.test/?quoted="x"', username: ' Basic\\ 用户 ', password: ' secret"\\值 ' } };
    const preview = { node_id: node, template_id: id, template_version: '2', params: { url: input.params.url, username: input.params.username }, display_command: 'curl fixed', display_stdin: '<secret>', effect: 'request', output_policy: 'status', ssh_username: 'ssh-login' };
    const response = (data, status=200) => { globalThis.fetch = async (...args) => { calls.push(args); return new Response(JSON.stringify({ ok: true, request_id: 'templates', data }), { status }); }; };
    const catalog = { templates: [
      { id: 'journal-unit', version: '1', name: '读取准确服务日志', parameters: [
        { name: 'unit', label: '准确服务 ID', type: 'string', required: true, secret: false, help: '完整 .service ID；不接受路径、通配或空实例。' },
        { name: 'lines', label: '日志条数', type: 'integer', required: true, secret: false, help: '十进制字符串 1–200，无前导零。' },
      ], effect: '只读所选 Node 的准确服务日志；不安装、重启、清理或修改 Core/Draft。经当前 SSH 账号交给 root Agent 非交互执行。', output_policy: '原 stdout/stderr 和实际进程退出；无日志不证明服务存在或运行。' },
      { id: 'https-basic-status', version: '2', name: '读取 HTTPS 状态', parameters: [
        { name: 'url', label: 'HTTPS URL', type: 'string', required: true, secret: false, help: '公开绝对 HTTPS URL，有 host、无 userinfo；按原值消费。' },
        { name: 'username', label: '公开用户名', type: 'string', required: true, secret: false, help: '非空 UTF-8；无冒号或 ASCII 控制字符。' },
        { name: 'password', label: '一次性密码', type: 'string', required: true, secret: true, help: '非空 UTF-8；无 ASCII 控制字符，保留引号、反斜杠和空格。' },
      ], effect: '请求由所选 Node 发往所示公开 HTTPS URL，Basic 凭据交给该目标。正常 TLS 验证，不跟随重定向；连接/总时限 10/30 秒。经当前 SSH 账号交给 root Agent 非交互执行。', output_policy: '只显示 HTTP 状态和真实进程退出；正文/headers 不显示，401 与 curl exit 0 分列。' },
    ] };
    response(catalog);
    assert.deepEqual(await restApiClient.listCommandTemplates(), { ok: true, value: catalog.templates });
    assert.deepEqual(calls, [['/api/v1/system/command-templates', { method: 'GET' }]]);
    response({ templates: [
      { ...catalog.templates[0], parameters: [{ ...catalog.templates[0].parameters[0], extra: true }, catalog.templates[0].parameters[1]] },
      catalog.templates[1],
    ] });
    const extraParameter = await restApiClient.listCommandTemplates();
    assert.equal(extraParameter.ok, false);
    assert.equal(extraParameter.error.cause, 'invalid_response');
    assert.equal(calls.length, 2);
    response({ templates: [catalog.templates[0], { ...catalog.templates[1], version: '1' }] });
    assert.equal((await restApiClient.listCommandTemplates()).ok, false);
    calls.length = 0;
    response(preview); assert.deepEqual(await restApiClient.previewCommandTemplate(node,id,input), { ok:true,value:preview });
    assert.equal(calls[0][0], '/api/v1/nodes/node%20%2F%3F/command-templates/https-basic-status/preview');
    assert.deepEqual(JSON.parse(calls[0][1].body), input); assert.equal(calls[0][1].headers['Content-Type'], 'application/json');
    for (const changed of [{ ...preview, template_version: '1' }, { ...preview, ssh_username: null }, { ...preview, ssh_username: '' }, { ...preview, extra: true }, { ...preview, params: { ...input.params } }, { ...preview, params: { ...preview.params, username:'changed' } }]) { response(changed); assert.equal((await restApiClient.previewCommandTemplate(node,id,input)).ok,false); }
    const task = { id:'task-once', kind:'node.command.template', node_id:node, status:'queued', phase:'', progress:0, payload:{}, created_at:'2026-11-15T00:00:00Z', updated_at:'2026-11-15T00:00:00Z' };
    response(task,202); assert.deepEqual(await restApiClient.runCommandTemplate(node,id,input),{ok:true,value:task});
    assert.deepEqual(JSON.parse(calls.at(-1)[1].body), input);
    response(task,200); assert.equal((await restApiClient.runCommandTemplate(node,id,input)).ok,false);
    globalThis.fetch = async () => { throw new Error(input.params.password); };
    assert.ok(!JSON.stringify(await restApiClient.runCommandTemplate(node,id,input)).includes(input.params.password));
    console.log('Command templates REST exact catalog/preview/account/run: PASS');
  } else {
  const { testCommandPresets } = await vite.ssrLoadModule('/src/api/command-presets.test.ts');
  await testCommandPresets(assert);
  console.log('Command preset REST: PASS');
  const { restApiClient } = await vite.ssrLoadModule('/src/api/restApiClient.ts?contract-test');
  if (process.env.XUI_CFXHTTP_ONLY === '1') {
    const {parse,stringify}=await import('lossless-json');
    const calls=[],input={hostname_id:'h',profile_id:'chosen',inbound_id:'new',tag:'new',listen:'::',port:443,default_outbound_id:'direct',decryption:'secret',flow:'',path:'/cf',mode:'auto',alpn:['h2','http/1.1'],min_version:'1.2',max_version:'1.3'};
    const data={node_id:'node /?',hostname_id:'h',profile_id:'chosen',fqdn:'proxy.test',inbound:{id:'new',tag:'new',protocol:'vless',port:443,protocol_config:{decryption:'secret'},transport:{Kind:'xhttp',XHTTP:{Host:'proxy.test',Path:'/cf',Mode:'auto'}},security:{Kind:'tls',TLS:{Certificates:[{certificateFile:'/chosen.pem',keyFile:'/chosen.key',usage:'encipherment'}]}},sockopt:{},final_mask:{},xmux:{}}};
    const signal=new AbortController().signal;
    globalThis.fetch=async(...args)=>{calls.push(args);return new Response(stringify({ok:true,request_id:'preset',data}));};
    const result=await restApiClient.buildCFXHTTPPreset(data.node_id,input,signal);
    assert.equal(result.ok,true);assert.deepEqual(result.value,parse(stringify(data)));assert.equal(calls[0][0],'/api/v1/nodes/node%20%2F%3F/cfxhttp-preset');assert.deepEqual(parse(calls[0][1].body),parse(stringify(input)));assert.equal(calls[0][1].cache,'no-store');assert.equal(calls[0][1].signal,signal);
    globalThis.fetch=async()=>new Response(stringify({ok:false,request_id:'actual-failure',error:{code:'INVALID_ARGUMENT',message:'Invalid argument'}}),{status:400});
    const failure=await restApiClient.buildCFXHTTPPreset(data.node_id,input);assert.equal(failure.error.code,'INVALID_ARGUMENT');assert.equal(failure.error.requestId,'actual-failure');
    globalThis.fetch=async()=>new Response(stringify({ok:true,request_id:'wrong-source',data:{...data,profile_id:'first'}}));assert.equal((await restApiClient.buildCFXHTTPPreset(data.node_id,input)).ok,false);
    const {unavailableApiClient}=await vite.ssrLoadModule('/src/api/unavailableApiClient.ts');assert.equal((await unavailableApiClient.buildCFXHTTPPreset(data.node_id,input)).ok,false);
    console.log('CF XHTTP REST: PASS (exact source/POST/lossless value, original common errors/no-store/signal)');
  } else {
  {
    const path = '/api/v1/dashboard/summary';
    const generatedAt = '2026-12-05T02:00:00.123456789Z';
    const observedAt = '2026-12-05T01:59:45Z';
    const source = { kind: 'persisted_node_snapshots', observed_at: observedAt };
    const calls = [];
    const response = (status, body) => {
      globalThis.fetch = async (...args) => {
        calls.push(args);
        return new Response(body, { status });
      };
    };
    const success = { ok: true, request_id: 'summary-200', data: { state: 'ready', generated_at: generatedAt, source } };
    for (const state of ['ready', 'not_ready']) {
      response(200, JSON.stringify({ ...success, data: { ...success.data, state } }));
      assert.deepEqual(await restApiClient.getDashboardSummary(), {
        ok: true, value: { state, generatedAt, source: { kind: source.kind, observedAt } },
      });
    }

    const failure = { ok: false, request_id: 'summary-503', error: { code: 'UNAVAILABLE', message: 'persisted dashboard summary is unavailable' } };
    response(503, JSON.stringify(failure));
    assert.deepEqual(await restApiClient.getDashboardSummary(), {
      ok: false, error: { phase: 'fetch', cause: 'backend_error', code: failure.error.code,
        message: failure.error.message, requestId: failure.request_id },
    });

    const invalid = { ok: false, error: { phase: 'fetch', cause: 'invalid_response', message: 'Dashboard unavailable' } };
    for (const [status, body] of [
      [503, '{'],
      [503, JSON.stringify({ ...failure, request_id: '' })],
      [503, JSON.stringify({ ...failure, error: { ...failure.error, message: '' } })],
      [503, JSON.stringify({ ...failure, error: { ...failure.error, code: 'INTERNAL' } })],
      [503, JSON.stringify(success)],
      [200, JSON.stringify({ ...success, data: { ...success.data, source: { ...source, observed_at: 'invalid' } } })],
      [200, JSON.stringify(failure)],
      [502, JSON.stringify(failure)],
    ]) {
      response(status, body);
      assert.deepEqual(await restApiClient.getDashboardSummary(), invalid);
    }

    globalThis.fetch = async (...args) => {
      calls.push(args);
      throw new TypeError('fetch rejected');
    };
    assert.deepEqual(await restApiClient.getDashboardSummary(), {
      ok: false, error: { phase: 'network', cause: 'unreachable', message: 'Dashboard unavailable' },
    });
    assert.deepEqual(calls, Array.from({ length: 12 }, () => [path, { method: 'GET' }]));
    console.log('Dashboard summary REST: PASS (200 ready/not_ready, 503 UNAVAILABLE, invalid and rejected fetch)');
  }
  {
    const calls = [], nodeId = 'dd/exact %2F', timestamp = '2026-10-24T00:00:00Z';
    const input = { os_version: '13', target_disk: '/dev/vda', bootstrap: { node_release: 'v0.1.5', core: { type: 'xray', version: '26.9.9', api_address: '127.0.0.1:10085' } }, confirm: true };
    const task = { id: 'dd-task', node_id: nodeId, kind: 'node.dd', status: 'queued', phase: 'capture', progress: 0, payload: { node_id: nodeId, root_task_id: 'dd-task', installation_id: 'dd-installation', options: input }, created_at: timestamp, updated_at: timestamp };
    const respond = (data, status = 202) => { globalThis.fetch = async (...args) => { calls.push(args); return new Response(JSON.stringify({ ok: true, request_id: 'dd-response', data }), { status }); }; };
    respond(task); assert.deepEqual(await restApiClient.ddNode(nodeId, input), { ok: true, value: task });
    assert.equal(calls.at(-1)[0], '/api/v1/nodes/dd%2Fexact%20%252F/dd'); assert.deepEqual(JSON.parse(calls.at(-1)[1].body), input);
    for (const changed of [{ ...task, kind: 'node.bootstrap' }, { ...task, node_id: 'other' }, { ...task, extra: true }, { ...task, payload: { ...task.payload, root_task_id: 'other' } }, { ...task, payload: { ...task.payload, options: { ...input, target_disk: '/dev/other' } } }]) {
      const before = calls.length; respond(changed); assert.equal((await restApiClient.ddNode(nodeId, input)).ok, false); assert.equal(calls.length, before + 1);
    }
    const linked = { ...task, id: 'dd-resumed', payload: { ...task.payload, previous_task_id: 'old /dd' } };
    for (const resume of [{ confirm: true }, { confirm: true, continue_without_backup: true }]) {
      respond(linked); assert.deepEqual(await restApiClient.resumeNodeDD('old /dd', resume), { ok: true, value: linked });
      assert.equal(calls.at(-1)[0], '/api/v1/tasks/old%20%2Fdd/dd/resume'); assert.deepEqual(JSON.parse(calls.at(-1)[1].body), resume);
    }
    respond({ ...linked, payload: { ...linked.payload, previous_task_id: 'other' } }); assert.equal((await restApiClient.resumeNodeDD('old /dd', { confirm: true })).ok, false);
    respond(task, 200); assert.equal((await restApiClient.ddNode(nodeId, input)).ok, false);
    const before = calls.length;
    globalThis.fetch = async (...args) => { calls.push(args); throw new Error('private raw transport cause'); };
    const unknown = await restApiClient.ddNode(nodeId, input); assert.equal(unknown.ok, false); assert.equal(calls.length, before + 1); assert.ok(!JSON.stringify(unknown).includes('private raw transport cause'));
    const { unavailableApiClient } = await vite.ssrLoadModule('/src/api/unavailableApiClient.ts');
    const { mockApiClient } = await vite.ssrLoadModule('/src/api/mockApiClient.ts');
    for (const client of [unavailableApiClient, mockApiClient]) {
      assert.equal((await client.ddNode(nodeId, input)).ok, false); assert.equal((await client.resumeNodeDD('old /dd', { confirm: true })).ok, false);
    }
  }
  {
    const signal = new AbortController().signal, calls = [];
    const account = { device_id: 'device /?', access_token: ' token ', private_key: ' private ', license_key: '', client_id: 'AQID' };
    const parameters = { account, wireguard: { private_key: account.private_key, addresses: ['172.16.0.8/32'],
      peers: [{ public_key: 'peer', endpoint: 'actual.example:2408' }], reserved: 'AQID', mtu: 1420, no_kernel_tun: true, domain_strategy: 'ForceIPv4v6' } };
    globalThis.fetch = async (...args) => { calls.push(args); return new Response(JSON.stringify({ ok: true, request_id: 'warp-success', data: parameters })); };
    assert.deepEqual(await restApiClient.generateWARPParameters(signal), { ok: true, value: parameters });
    const input = { device_id: account.device_id, access_token: account.access_token, private_key: account.private_key };
    assert.deepEqual(await restApiClient.importWARPParameters(input, signal), { ok: true, value: parameters });
    assert.deepEqual(calls, [['/api/v1/warp/generate', { method: 'POST', signal, headers: { 'Content-Type': 'application/json' }, body: '{}' }],
      ['/api/v1/warp/import', { method: 'POST', signal, headers: { 'Content-Type': 'application/json' }, body: JSON.stringify(input) }]]);
    globalThis.fetch = async () => new Response(JSON.stringify({ ok: false, request_id: 'warp-failure', error: { code: 'UNAVAILABLE', message: 'WARP import: http (HTTP 403)' } }), { status: 503 });
    const failed = await restApiClient.importWARPParameters(input);
    assert.equal(failed.error.code, 'UNAVAILABLE'); assert.equal(failed.error.requestId, 'warp-failure');
    globalThis.fetch = async () => { throw new DOMException('secret raw cause', 'AbortError'); };
    const cancelled = await restApiClient.generateWARPParameters(signal);
    assert.equal(cancelled.error.cause, 'aborted'); assert.ok(!JSON.stringify(cancelled).includes('secret raw cause'));
    const { mockApiClient } = await vite.ssrLoadModule('/src/api/mockApiClient.ts');
    const { unavailableApiClient } = await vite.ssrLoadModule('/src/api/unavailableApiClient.ts');
    for (const client of [mockApiClient, unavailableApiClient]) {
      assert.equal((await client.generateWARPParameters()).ok, false);
      assert.equal((await client.importWARPParameters(input)).ok, false);
    }
  }
  {
    const calls = [], versions = { versions: [{ version: '26.7.28', tag: 'v26.7.28', source_commit: 'old', prerelease: true, release_id: 360920780 }, { version: '26.9.9', tag: 'v26.9.9', source_commit: 'new', prerelease: true, release_id: 385102732 }], read_at: '2026-10-21T00:00:00Z' };
    globalThis.fetch = async (...args) => { calls.push(args); return new Response(JSON.stringify({ ok: true, request_id: 'core-list', data: versions })); };
    assert.deepEqual(await restApiClient.getCoreVersions(), { ok: true, value: versions });
    assert.equal(calls[0][0], '/api/v1/core/versions');
    const singBox = { versions: [{ version: '1.14.4', tag: 'v1.14.4', source_commit: 'sing-box', prerelease: false, release_id: 421998786 }], read_at: versions.read_at };
    globalThis.fetch = async (...args) => { calls.push(args); return new Response(JSON.stringify({ ok: true, request_id: 'core-list-sing-box', data: singBox })); };
    assert.deepEqual(await restApiClient.getCoreVersions('sing-box'), { ok: true, value: singBox });
    assert.equal(calls.at(-1)[0], '/api/v1/core/versions?core=sing-box');
    const official = { repository: 'SagerNet/sing-box', versions: [
      { tag: 'v1.15.0-alpha.13', prerelease: true, published_at: versions.read_at, supported: false },
      { tag: 'v1.14.4', prerelease: false, published_at: versions.read_at, supported: true },
    ], read_at: versions.read_at };
    globalThis.fetch = async (...args) => { calls.push(args); return new Response(JSON.stringify({ ok: true, request_id: 'core-official-sing-box', data: official })); };
    assert.deepEqual(await restApiClient.getOfficialCoreVersions('sing-box'), { ok: true, value: official });
    assert.equal(calls.at(-1)[0], '/api/v1/core/versions/official?core=sing-box');
    assert.equal((await restApiClient.getOfficialCoreVersions('xray')).ok, false);
    const task = { id: 'core-task', kind: 'node.core.install', node_id: 'worker/fir', payload: { version: '26.9.9' }, status: 'queued', phase: '', progress: 0, created_at: '2026-10-21T00:00:00Z', updated_at: '2026-10-21T00:00:00Z' };
    globalThis.fetch = async (...args) => { calls.push(args); return new Response(JSON.stringify({ ok: true, request_id: 'core-install', data: task }), { status: 202 }); };
    assert.deepEqual(await restApiClient.installCore(task.node_id, '26.9.9'), { ok: true, value: task });
    assert.equal(calls.at(-1)[0], '/api/v1/nodes/worker%2Ffir/core/install');assert.deepEqual(JSON.parse(calls.at(-1)[1].body), { version: '26.9.9' });
    const singBoxTask = { ...task, payload: { core_type: 'sing-box', version: '1.14.4' } };
    globalThis.fetch = async (...args) => { calls.push(args); return new Response(JSON.stringify({ ok: true, request_id: 'sing-box-install', data: singBoxTask }), { status: 202 }); };
    assert.deepEqual(await restApiClient.installCore(task.node_id, '1.14.4', 'sing-box'), { ok: true, value: singBoxTask });
    assert.equal(calls.at(-1)[0], '/api/v1/nodes/worker%2Ffir/core/install?core=sing-box');
    assert.deepEqual(JSON.parse(calls.at(-1)[1].body), { version: '1.14.4' });
    globalThis.fetch = async () => new Response(JSON.stringify({ ok: true, request_id: 'bad-core', data: { ...task, node_id: 'other' } }), { status: 202 });
    assert.equal((await restApiClient.installCore(task.node_id, '26.9.9')).ok, false);

    const installed = {
      node_id: task.node_id, core: 'xray', architecture: 'amd64', read_at: versions.read_at,
      files: [
        { path: '/opt/xui/cores/xray/26.7.28/xray', source: 'versioned', expected_version: '26.7.28', actual_version: null, state: 'missing', sha256: null },
        { path: '/opt/xui/cores/xray/26.9.9/xray', source: 'versioned', expected_version: '26.9.9', actual_version: '26.9.9', state: 'verified', sha256: 'c4ae6798c38e0e5343b192406746333cd0ba7ff3eb984f8c4b9939dcb68c3f8a' },
      ],
      legacy_xray_path: { state: 'unconfirmed', path: null },
    };
    const installedReply = data => new Response(JSON.stringify({ ok: true, request_id: 'installed-read', data }));
    globalThis.fetch = async (...args) => { calls.push(args); return installedReply(installed); };
    assert.deepEqual(await restApiClient.getInstalledCoreFiles(task.node_id, 'xray'), { ok: true, value: installed });
    assert.deepEqual(calls.at(-1), ['/api/v1/nodes/worker%2Ffir/core/installed?core=xray', { method: 'GET', cache: 'no-store' }]);
    const native = { ...installed, core: 'sing-box', files: [{ path: '/opt/xui/cores/sing-box/1.14.4/sing-box', source: 'versioned', expected_version: '1.14.4', actual_version: '1.14.4', state: 'verified', sha256: '1264361b5f8868c8768f7555d3e77e20118bf503c41ac08bb290a0d99056aa3a' }], legacy_xray_path: null };
    globalThis.fetch = async (...args) => { calls.push(args); return installedReply(native); };
    assert.deepEqual(await restApiClient.getInstalledCoreFiles(task.node_id, 'sing-box'), { ok: true, value: native });
    assert.equal(calls.at(-1)[0], '/api/v1/nodes/worker%2Ffir/core/installed?core=sing-box');
    for (const wrong of [
      { ...installed, node_id: 'other' },
      { ...installed, core: 'sing-box' },
      { ...installed, files: [{ ...installed.files[0], actual_version: '26.7.28' }, installed.files[1]] },
      { ...installed, files: [installed.files[0], { ...installed.files[1], actual_version: '26.11.9' }] },
      { ...installed, legacy_xray_path: { state: 'resolved', path: '/opt/xui/legacy core/xray' } },
      { ...installed, files: [] },
    ]) {
      globalThis.fetch = async () => installedReply(wrong);
      assert.equal((await restApiClient.getInstalledCoreFiles(task.node_id, 'xray')).ok, false);
    }
    globalThis.fetch = async () => new Response(JSON.stringify({ ok: false, request_id: 'installed-unavailable', error: { code: 'UNAVAILABLE', message: '本次未能核验所选节点已安装文件。' } }), { status: 503 });
    const unavailableInstalled = await restApiClient.getInstalledCoreFiles(task.node_id, 'xray');
    assert.equal(unavailableInstalled.error.code, 'UNAVAILABLE');
    assert.equal(unavailableInstalled.error.requestId, 'installed-unavailable');
    for (const [module, name] of [['/src/api/unavailableApiClient.ts', 'unavailableApiClient'], ['/src/api/mockApiClient.ts', 'mockApiClient']]) {
      const client = (await vite.ssrLoadModule(module))[name];
      assert.equal((await client.getInstalledCoreFiles(task.node_id, 'xray')).ok, false);
    }

    const nodeId = 'observed-xray';
    const at = versions.read_at;
    const section = value => ({ value, duration_ns: '1', error: null });
    const node = { id: nodeId, alias: 'node', host: 'localhost', ssh_port: 22, credential_id: 'cred', created_at: at, updated_at: at };
    const online = { node_id: nodeId, source: 'xray.stats.GetAllOnlineUsers', revision_id: 'r-26119',
      core_type: 'xray', core_version: '26.11.9', observed_at: at, client_ids: [] };
    const observation = { node_id: nodeId, received_at: at, request_id: 'observed', schema_version: 'snapshot.xui/v1',
      system: section({}), xray: section({}), running_config: section(null), runtime_confirmation: null, certificates: section([]),
      traffic: section({ node: null, clients: [], inbounds: [], outbounds: [] }) };
    for (const [coreVersion, accepted] of [['26.7.28', true], ['26.9.9', true], ['26.11.9', true], ['v26.11.9', false]]) {
      globalThis.fetch = async () => new Response(JSON.stringify({ ok: true, request_id: 'node-online',
        data: { node, observation: { ...observation, xray_online: section({ ...online, core_version: coreVersion }) }, read_at: at } }));
      assert.equal((await restApiClient.getNodeDetail(nodeId)).ok, accepted);
    }
  }
  if (process.env.XUI_CORE_UPDATE_ONLY === '1') {
    console.log('Core versions REST contract: PASS (catalog/official/install and selected installed-file GET/no-store/state/identity)');
  } else if (process.env.XUI_WARP_ONLY === '1') {
    console.log('WARP REST contract: PASS (two exact POSTs, same-response typed values, safe error/request_id, abort and honest unavailable)');
  } else if (process.env.XUI_VLESS_TEMPLATES_ONLY === '1') {
    const { testTemplatesREST } = await vite.ssrLoadModule('/src/api/templates.test.ts');
    await testTemplatesREST(assert);
    console.log('VLESS templates REST: PASS');
  } else if (process.env.XUI_CROSS_NODE_VLESS_COPY_ONLY === '1') {
    const { parse, stringify } = await import('lossless-json');
    const draft = parse('{"node_id":"target /?","draft_version":3,"created_at":"2026-10-18T00:00:00Z","updated_at":"2026-10-18T00:00:00Z","last_applied_revision":"","document":{"schema_version":"xui-draft/v1","inbounds":[],"outbounds":[],"core":{"core_type":"xray","target_version":"explicit","api_address":"127.0.0.1:19085"},"raw_patch":{"present":true,"value":{"integer":9007199254740993123,"nil":null}}}}');
    const calls = [];
    globalThis.fetch = async (...args) => { calls.push(args); return new Response(stringify({ok:true,request_id:'cross-node',data:{draft,outbound_id:'outbound-4'}})); };
    for (const download of [false, true]) {
      const input = {target_node_id:draft.node_id,tag:' exact ',dependency_outbound_id:'dependency',dialer_proxy_outbound_id:'parent',...(download ? {download_dialer_proxy_outbound_id:'download'} : {})};
      const result = await restApiClient.copyOutbound('source /?', 'saved /?', input);
      assert.equal(result.ok,true);assert.equal(stringify(result.value.draft),stringify(draft));
      assert.equal(calls.at(-1)[0],'/api/v1/nodes/source%20%2F%3F/outbounds/saved%20%2F%3F/copy');
      assert.deepEqual(JSON.parse(calls.at(-1)[1].body),input);
    }
    globalThis.fetch = async (...args) => {calls.push(args);return new Response(JSON.stringify({ok:false,request_id:'download-failure',error:{code:'INVALID_ARGUMENT',message:'Invalid argument'}}),{status:400});};
    const failure=await restApiClient.copyOutbound('source','saved',{target_node_id:draft.node_id,tag:'new',dependency_outbound_id:'dep',dialer_proxy_outbound_id:'parent',download_dialer_proxy_outbound_id:''});
    assert.equal(failure.error.code,'INVALID_ARGUMENT');assert.equal(failure.error.requestId,'download-failure');assert.equal(calls.length,3);
    console.log('cross-node VLESS REST contract: PASS');
  } else {
  {
  const signal = new AbortController().signal;
  let keyCalls=[];
  globalThis.fetch=async(...args)=>{keyCalls.push(args);return new Response(JSON.stringify({ok:true,request_id:'pair-request',data:{private_key:'private',public_key:'public'}}));};
  assert.deepEqual(await restApiClient.generateRealityKeyPair(signal),{ok:true,value:{private_key:'private',public_key:'public'}});
  assert.deepEqual(keyCalls,[['/api/v1/security/reality/keypair',{method:'POST',signal}]]);
  globalThis.fetch=async()=>new Response(JSON.stringify({ok:false,request_id:'failed-pair',error:{code:'INTERNAL_ERROR',message:'Internal server error',details:{safe:'detail'}}}),{status:500});
  const pairFailure=await restApiClient.generateRealityKeyPair();assert.equal(pairFailure.ok,false);assert.equal(pairFailure.error.code,'INTERNAL_ERROR');assert.equal(pairFailure.error.requestId,'failed-pair');assert.deepEqual(pairFailure.error.details,{safe:'detail'});
  for(const body of ['bad-json',JSON.stringify({ok:true,request_id:'bad',data:{private_key:'private',public_key:''}})]){globalThis.fetch=async()=>new Response(body);assert.equal((await restApiClient.generateRealityKeyPair()).error.cause,'invalid_response');}
  globalThis.fetch=async()=>{throw new Error('private raw cause')};assert.equal((await restApiClient.generateRealityKeyPair()).error.cause,'unreachable');
  const cancelled=new AbortController();cancelled.abort();assert.equal((await restApiClient.generateRealityKeyPair(cancelled.signal)).error.cause,'aborted');
  const {mockApiClient}=await vite.ssrLoadModule('/src/api/mockApiClient.ts');const {unavailableApiClient}=await vite.ssrLoadModule('/src/api/unavailableApiClient.ts');
  assert.equal((await mockApiClient.generateRealityKeyPair()).ok,false);assert.equal((await unavailableApiClient.generateRealityKeyPair()).ok,false);
  }
  {
  const signal = new AbortController().signal;
  let shortIDCalls=[];
  globalThis.fetch=async(...args)=>{shortIDCalls.push(args);return new Response(JSON.stringify({ok:true,request_id:'short-id-request',data:{short_id:'0123456789abcdef'}}));};
  assert.deepEqual(await restApiClient.generateRealityShortID(signal),{ok:true,value:{short_id:'0123456789abcdef'}});
  assert.deepEqual(shortIDCalls,[['/api/v1/security/reality/short-id',{method:'POST',signal}]]);
  globalThis.fetch=async()=>new Response(JSON.stringify({ok:false,request_id:'failed-short-id',error:{code:'INTERNAL_ERROR',message:'Internal server error',details:{safe:'detail'}}}),{status:500});
  const shortIDFailure=await restApiClient.generateRealityShortID();assert.equal(shortIDFailure.ok,false);assert.equal(shortIDFailure.error.code,'INTERNAL_ERROR');assert.equal(shortIDFailure.error.requestId,'failed-short-id');assert.deepEqual(shortIDFailure.error.details,{safe:'detail'});
  for(const body of ['bad-json',JSON.stringify({ok:true,request_id:'bad',data:{short_id:''}})]){globalThis.fetch=async()=>new Response(body);assert.equal((await restApiClient.generateRealityShortID()).error.cause,'invalid_response');}
  globalThis.fetch=async()=>{throw new Error('private raw cause')};assert.equal((await restApiClient.generateRealityShortID()).error.cause,'unreachable');
  const cancelled=new AbortController();cancelled.abort();assert.equal((await restApiClient.generateRealityShortID(cancelled.signal)).error.cause,'aborted');
  const {mockApiClient}=await vite.ssrLoadModule('/src/api/mockApiClient.ts');const {unavailableApiClient}=await vite.ssrLoadModule('/src/api/unavailableApiClient.ts');
  assert.equal((await mockApiClient.generateRealityShortID()).ok,false);assert.equal((await unavailableApiClient.generateRealityShortID()).ok,false);
  }
  const timestamp = '2026-08-31T01:02:03.000Z';
  const calls = [];

  const row = (id, alias, host, sshPort, credentialId) => ({
    id,
    alias,
    host,
    ssh_port: sshPort,
    credential_id: credentialId,
    created_at: timestamp,
    updated_at: timestamp,
    online: false,
    health: 'offline',
    region: 'forbidden',
  });

  const setFetch = (body, status = 200, networkFailure = false) => {
    calls.length = 0;
    globalThis.fetch = async (...args) => {
      calls.push(args);
      if (networkFailure) throw new TypeError('socket unreachable');
      return new Response(
        typeof body === 'string' ? body : JSON.stringify(body),
        { status, headers: { 'content-type': 'application/json' } },
      );
    };
  };

  {
    const target = 'node/exact one';
    const rebootTask = { id: 'original-reboot', node_id: target, kind: 'node.reboot', payload: { exit_code: null, outcome: 'queued' }, status: 'queued', phase: '', progress: 0, created_at: timestamp, updated_at: timestamp };
    setFetch({ ok: true, request_id: 'reboot-accepted', data: rebootTask }, 202);
    assert.deepEqual(await restApiClient.rebootNode(target), { ok: true, value: rebootTask });
    assert.deepEqual(calls, [['/api/v1/nodes/node%2Fexact%20one/system/reboot', { method: 'POST' }]]);
    for (const bad of [{ ...rebootTask, kind: 'node.push' }, { ...rebootTask, node_id: 'other' }, { ...rebootTask, status: 'succeeded' }, { ...rebootTask, extra: true }, { ...rebootTask, updated_at: '' }]) {
      setFetch({ ok: true, request_id: 'reboot-invalid', data: bad }, 202);
      assert.equal((await restApiClient.rebootNode(target)).error.cause, 'invalid_response');
    }
    setFetch({ ok: true, request_id: 'reboot-not-202', data: rebootTask }, 200);
    assert.equal((await restApiClient.rebootNode(target)).error.cause, 'invalid_response');
    setFetch({ ok: false, request_id: 'reboot-unavailable', error: { code: 'UNAVAILABLE', message: 'actual dispatcher unavailable' } }, 503);
    assert.equal((await restApiClient.rebootNode(target)).error.requestId, 'reboot-unavailable');
    setFetch('bad JSON');
    assert.equal((await restApiClient.rebootNode(target)).error.cause, 'invalid_response');
    setFetch(null, 200, true);
    assert.equal((await restApiClient.rebootNode(target)).error.cause, 'unreachable');
    const { mockApiClient } = await vite.ssrLoadModule('/src/api/mockApiClient.ts');
    const { unavailableApiClient } = await vite.ssrLoadModule('/src/api/unavailableApiClient.ts');
    assert.equal((await mockApiClient.rebootNode(target)).ok, false);
    assert.equal((await unavailableApiClient.rebootNode(target)).ok, false);
  }

  const assertOneBodylessGet = () => {
    assert.equal(calls.length, 1);
    assert.equal(calls[0][0], '/api/v1/nodes');
    assert.deepEqual(calls[0][1], { method: 'GET' });
    assert.equal(new URL(calls[0][0], 'http://same-origin').search, '');
    assert.equal(Object.hasOwn(calls[0][1], 'body'), false);
  };

  // Cleanup prepare is a separate, cancellable GET; only the final exact
  // selection and snapshot can become the original queued Task response.
  {
    const target = 'node/exact one';
    const signal = new AbortController().signal;
    const selection = { services: ['fixture@one.service'], packages: [{ name: 'fixture-main', architecture: 'all' }] };
    const installed = { ...selection.packages[0], version: '3.1.0', status: 'installed' };
    const plan = { node_id: target, selection, status: 'ready', reasons: [], snapshot: 'a'.repeat(64),
      before: { observed_at: timestamp, source: 'systemctl/dpkg-query', complete: true, packages: [installed], services: [
        { id: selection.services[0], load_state: 'loaded', active_state: 'active', sub_state: 'running', main_pid: 123,
          result: 'success', unit_file_state: 'enabled', fragment_path: '/lib/systemd/system/fixture@one.service', unit_file_exists: true, provided_by: installed, stop_targets: [] },
      ] }, apt_actions: [{ action: 'remove', name: installed.name, architecture: installed.architecture, version: installed.version }] };
    setFetch({ ok: true, request_id: 'cleanup-prepare', data: plan });
    assert.deepEqual(await restApiClient.prepareProviderCleanup(target, selection, signal), { ok: true, value: plan });
    assert.deepEqual(calls, [['/api/v1/nodes/node%2Fexact%20one/system/services/remove?service=fixture%40one.service&package=fixture-main%3Aall', { method: 'GET', signal }]]);
    for (const invalid of [{ ...plan, node_id: 'other' }, { ...plan, selection: { ...selection, services: ['other.service'] } }, { ...plan, snapshot: null },
      { ...plan, before: { ...plan.before, complete: false } }, { ...plan, before: { ...plan.before, services: [{ ...plan.before.services[0], unit_file_exists: 'true' }] } }]) {
      setFetch({ ok: true, request_id: 'bad-plan', data: invalid });
      assert.equal((await restApiClient.prepareProviderCleanup(target, selection)).error.cause, 'invalid_response');
    }
    for (const status of ['blocked', 'unsupported']) {
      const refused = { ...plan, status, snapshot: null, reasons: ['actual environment refused'] };
      setFetch({ ok: true, request_id: status, data: refused });
      assert.deepEqual(await restApiClient.prepareProviderCleanup(target, selection), { ok: true, value: refused });
    }
    const request = { ...selection, snapshot: plan.snapshot };
    const task = { id: 'original-cleanup', node_id: target, kind: 'node.provider.cleanup', status: 'queued', phase: '', progress: 0, payload: { outcome: 'queued', ...request }, created_at: timestamp, updated_at: timestamp };
    setFetch({ ok: true, request_id: 'cleanup-accepted', data: task }, 202);
    assert.deepEqual(await restApiClient.removeProviderBloat(target, request), { ok: true, value: task });
    assert.deepEqual(calls, [['/api/v1/nodes/node%2Fexact%20one/system/services/remove', { method: 'POST', headers: { 'Content-Type': 'application/json' }, body: JSON.stringify(request) }]]);
    for (const invalid of [{ ...task, kind: 'node.apt.update' }, { ...task, node_id: 'other' }, { ...task, status: 'succeeded' }, { ...task, progress: 100 }, { ...task, extra: true }]) {
      setFetch({ ok: true, request_id: 'bad-cleanup-task', data: invalid }, 202);
      assert.equal((await restApiClient.removeProviderBloat(target, request)).error.cause, 'invalid_response');
    }
    setFetch({ ok: true, request_id: 'not-202', data: task });
    assert.equal((await restApiClient.removeProviderBloat(target, request)).error.cause, 'invalid_response');
    setFetch({ ok: false, request_id: 'cleanup-refused', error: { code: 'UNAVAILABLE', message: 'actual dispatcher unavailable' } }, 503);
    assert.equal((await restApiClient.removeProviderBloat(target, request)).error.requestId, 'cleanup-refused');
    const { mockApiClient } = await vite.ssrLoadModule('/src/api/mockApiClient.ts');
    const { unavailableApiClient } = await vite.ssrLoadModule('/src/api/unavailableApiClient.ts');
    for (const source of [mockApiClient, unavailableApiClient]) {
      assert.equal((await source.prepareProviderCleanup(target, selection)).ok, false);
      assert.equal((await source.removeProviderBloat(target, request)).ok, false);
    }
  }

  const assertOneBodylessKernelGet = (path) => {
    assert.equal(calls.length, 1);
    assert.equal(calls[0][0], path);
    assert.deepEqual(calls[0][1], { method: 'GET' });
    assert.equal(new URL(calls[0][0], 'http://same-origin').search, '');
    assert.equal(Object.hasOwn(calls[0][1], 'body'), false);
  };

  const assertOneBodylessTaskGet = () => {
    assert.equal(calls.length, 1);
    assert.equal(calls[0][0], '/api/v1/tasks?limit=20');
    assert.deepEqual(calls[0][1], { method: 'GET' });
    assert.equal(new URL(calls[0][0], 'http://same-origin').search, '?limit=20');
    assert.equal(Object.hasOwn(calls[0][1], 'body'), false);
  };

  setFetch({
    ok: true,
    request_id: 'req-success',
    data: [
      row('node-alpha', 'Alpha', 'alpha.example', 22, 'cred-alpha'),
      row('node-zulu', 'Zulu', 'zulu.example', 2222, 'cred-zulu'),
    ],
  });
  let result = await restApiClient.listNodes();
  assert.deepEqual(result, {
    ok: true,
    value: [
      {
        id: 'node-alpha',
        alias: 'Alpha',
        host: 'alpha.example',
        sshPort: 22,
        credentialId: 'cred-alpha',
        createdAt: timestamp,
        updatedAt: timestamp,
      },
      {
        id: 'node-zulu',
        alias: 'Zulu',
        host: 'zulu.example',
        sshPort: 2222,
        credentialId: 'cred-zulu',
        createdAt: timestamp,
        updatedAt: timestamp,
      },
    ],
  });
  assert.deepEqual(Object.keys(result.value[0]), [
    'id',
    'alias',
    'host',
    'sshPort',
    'credentialId',
    'createdAt',
    'updatedAt',
  ]);
  assertOneBodylessGet();

  setFetch({ ok: true, request_id: 'req-empty', data: [] });
  result = await restApiClient.listNodes();
  assert.deepEqual(result, { ok: true, value: [] });
  assertOneBodylessGet();

  setFetch({
    ok: false,
    request_id: 'req-backend',
    error: {
      code: 'NODE_LIST_FAILED',
      message: 'read failed',
      details: { phase: 'query', source: 'sqlite' },
    },
  }, 503);
  result = await restApiClient.listNodes();
  assert.deepEqual(result, {
    ok: false,
    error: {
      phase: 'fetch',
      cause: 'backend_error',
      message: 'read failed',
      code: 'NODE_LIST_FAILED',
      requestId: 'req-backend',
      details: { phase: 'query', source: 'sqlite' },
    },
  });
  assertOneBodylessGet();

  for (const body of [
    'not-json',
    { ok: true, request_id: 'req-bad-envelope', data: {} },
    { ok: true, request_id: 'req-bad-row', data: [{ id: 'node-bad' }] },
  ]) {
    setFetch(body);
    result = await restApiClient.listNodes();
    assert.deepEqual(result, {
      ok: false,
      error: { phase: 'fetch', cause: 'invalid_response', message: 'Node list response is invalid' },
    });
    assertOneBodylessGet();
  }

  setFetch(null, 200, true);
  result = await restApiClient.listNodes();
  assert.deepEqual(result, {
    ok: false,
    error: { phase: 'network', cause: 'unreachable', message: 'Node list request is unreachable' },
  });
  assertOneBodylessGet();

  setFetch({
    ok: true,
    request_id: 'req-kernels',
    data: [
      {
        name: 'linux-image-6.1.0-31-amd64',
        version: '6.1.0-31',
        architecture: 'amd64',
        package: 'ignored',
      },
      {
        name: 'linux-image-6.1.0-30-arm64',
        version: '6.1.0-30',
        architecture: 'arm64',
      },
    ],
  });
  result = await restApiClient.listAvailableKernels('node/alpha one');
  assert.deepEqual(result, {
    ok: true,
    value: [
      {
        name: 'linux-image-6.1.0-31-amd64',
        version: '6.1.0-31',
        architecture: 'amd64',
      },
      {
        name: 'linux-image-6.1.0-30-arm64',
        version: '6.1.0-30',
        architecture: 'arm64',
      },
    ],
  });
  assert.deepEqual(Object.keys(result.value[0]), ['name', 'version', 'architecture']);
  assertOneBodylessKernelGet('/api/v1/nodes/node%2Falpha%20one/system/kernels');

  setFetch({ ok: true, request_id: 'req-kernels-empty', data: [] });
  result = await restApiClient.listAvailableKernels('node-empty');
  assert.deepEqual(result, { ok: true, value: [] });
  assertOneBodylessKernelGet('/api/v1/nodes/node-empty/system/kernels');

  setFetch({
    ok: false,
    request_id: 'req-kernels-backend',
    error: {
      code: 'KERNEL_LIST_FAILED',
      message: 'kernel read failed',
      details: { phase: 'query', source: 'apt' },
    },
  }, 503);
  result = await restApiClient.listAvailableKernels('node-backend');
  assert.deepEqual(result, {
    ok: false,
    error: {
      phase: 'fetch',
      cause: 'backend_error',
      message: 'kernel read failed',
      code: 'KERNEL_LIST_FAILED',
      requestId: 'req-kernels-backend',
      details: { phase: 'query', source: 'apt' },
    },
  });
  assertOneBodylessKernelGet('/api/v1/nodes/node-backend/system/kernels');

  for (const body of [
    'not-json',
    { ok: true, request_id: 'req-kernels-bad-envelope', data: {} },
    { ok: true, request_id: 'req-kernels-bad-row', data: [{ name: 'linux-image-bad' }] },
  ]) {
    setFetch(body);
    result = await restApiClient.listAvailableKernels('node-invalid');
    assert.deepEqual(result, {
      ok: false,
      error: {
        phase: 'fetch',
        cause: 'invalid_response',
        message: 'Kernel list response is invalid',
      },
    });
    assertOneBodylessKernelGet('/api/v1/nodes/node-invalid/system/kernels');
  }

  setFetch(null, 200, true);
  result = await restApiClient.listAvailableKernels('node-network');
  assert.deepEqual(result, {
    ok: false,
    error: {
      phase: 'network',
      cause: 'unreachable',
      message: 'Kernel list request is unreachable',
    },
  });
  assertOneBodylessKernelGet('/api/v1/nodes/node-network/system/kernels');

  const task = {
    id: 'task-opaque-1',
    kind: 'node_provision',
    node_id: null,
    status: 'running',
    phase: 'apply',
    progress: 37,
    payload: { target: 'must-stay-opaque', nested: { value: true } },
    created_at: timestamp,
    updated_at: timestamp,
    ignored: 'not part of the contract',
  };
  setFetch({ ok: true, request_id: 'req-tasks', data: [task] });
  result = await restApiClient.listTaskRecords();
  assert.deepEqual(result, {
    ok: true,
    value: [
      {
        id: 'task-opaque-1',
        kind: 'node_provision',
        node_id: null,
        status: 'running',
        phase: 'apply',
        progress: 37,
        payload: { target: 'must-stay-opaque', nested: { value: true } },
        created_at: timestamp,
        updated_at: timestamp,
      },
    ],
  });
  assert.deepEqual(Object.keys(result.value[0]), [
    'id',
    'kind',
    'node_id',
    'status',
    'phase',
    'progress',
    'payload',
    'created_at',
    'updated_at',
  ]);
  assertOneBodylessTaskGet();

  const queuedTask = {
    id: 'task-queued-1',
    kind: 'node_provision',
    node_id: 'node-alpha',
    status: 'queued',
    phase: '',
    progress: 0,
    payload: { requested_by: 'test' },
    created_at: timestamp,
    updated_at: timestamp,
  };
  setFetch({ ok: true, request_id: 'req-tasks-queued', data: [queuedTask] });
  result = await restApiClient.listTaskRecords();
  assert.deepEqual(result, {
    ok: true,
    value: [queuedTask],
  });
  assertOneBodylessTaskGet();

  setFetch({
    ok: false,
    request_id: 'req-tasks-backend',
    error: { code: 'TASK_LIST_FAILED', message: 'task read failed' },
  }, 503);
  result = await restApiClient.listTaskRecords();
  assert.deepEqual(result, {
    ok: false,
    error: {
      phase: 'fetch',
      cause: 'backend_error',
      message: 'task read failed',
      code: 'TASK_LIST_FAILED',
      requestId: 'req-tasks-backend',
    },
  });
  assertOneBodylessTaskGet();

  setFetch(null, 200, true);
  result = await restApiClient.listTaskRecords();
  assert.deepEqual(result, {
    ok: false,
    error: {
      phase: 'network',
      cause: 'unreachable',
      message: 'Task list request is unreachable',
    },
  });
  assertOneBodylessTaskGet();

  const nodeId = 'node/alpha ?';
  const accepted = { ...queuedTask, id: 'task/accepted ?', kind: 'opaque.kind', payload: null };
  setFetch({ ok: true, request_id: 'req-push', data: accepted }, 202);
  result = await restApiClient.pushNodeConfig(nodeId);
  assert.deepEqual(result, { ok: true, value: accepted });
  assert.deepEqual(calls, [[`/api/v1/nodes/${encodeURIComponent(nodeId)}/push`, {
    method: 'POST', headers: { 'Content-Type': 'application/json' }, body: '{}',
  }]]);

  const aptTask = { ...accepted, kind: 'node.apt.update', node_id: nodeId };
  setFetch({ ok: true, request_id: 'apt-accepted', data: aptTask }, 202);
  assert.deepEqual(await restApiClient.runAptUpdate(nodeId), { ok: true, value: aptTask });
  assert.deepEqual(calls, [[`/api/v1/nodes/${encodeURIComponent(nodeId)}/system/apt-update`, { method: 'POST' }]]);
  for (const bad of [{ ...aptTask, status: 'succeeded' }, { ...aptTask, node_id: 'other' }, { ...aptTask, kind: 'node.push' }, { ...aptTask, extra: 'field' }]) {
    setFetch({ ok: true, request_id: 'apt-invalid', data: bad }, 202);
    assert.equal((await restApiClient.runAptUpdate(nodeId)).error.cause, 'invalid_response');
    assert.equal(calls.length, 1);
  }
  setFetch(null, 200, true);
  assert.equal((await restApiClient.runAptUpdate(nodeId)).error.cause, 'unreachable');
  assert.equal(calls.length, 1);

  const finalTask = { ...accepted, status: 'succeeded', phase: 'applied', progress: 109 };
  setFetch({ ok: true, request_id: 'req-task-get', data: finalTask });
  result = await restApiClient.getTaskRecord(accepted.id);
  assert.deepEqual(result, { ok: true, value: finalTask });
  assert.deepEqual(calls, [[`/api/v1/tasks/${encodeURIComponent(accepted.id)}`, { method: 'GET' }]]);

  const unknownTask = { ...accepted, status: 'failed', phase: 'unknown', payload: { outcome: 'opaque' } };
  setFetch({ ok: true, request_id: 'req-task-unknown', data: unknownTask });
  assert.deepEqual(await restApiClient.getTaskRecord(accepted.id), { ok: true, value: unknownTask });
  assert.equal(calls.length, 1);

  const backendBody = {
    ok: false, request_id: 'req-operation-error',
    error: { code: 'UNAVAILABLE', message: 'provider unavailable', details: { phase: 'prepare' } },
  };
  for (const invoke of [
    () => restApiClient.pushNodeConfig(nodeId),
    () => restApiClient.getTaskRecord(accepted.id),
  ]) {
    setFetch(backendBody, 503);
    assert.deepEqual(await invoke(), {
      ok: false,
      error: {
        phase: 'fetch', cause: 'backend_error', message: backendBody.error.message,
        code: backendBody.error.code, requestId: backendBody.request_id, details: backendBody.error.details,
      },
    });
    assert.equal(calls.length, 1);
  }

  // An absent/invalid acceptance cannot prove that the Node failed or succeeded.
  for (const [body, status, networkFailure] of [
    [null, 202, true], ['invalid JSON', 202, false],
    [{ ok: true, request_id: 'req-wrong-status', data: accepted }, 200, false],
  ]) {
    setFetch(body, status, networkFailure);
    result = await restApiClient.pushNodeConfig(nodeId);
    assert.equal(result.ok, false);
    assert.match(result.error.message, /result is unknown/);
    assert.equal(calls.length, 1);
  }

  setFetch({ ok: true, request_id: 'req-other-id', data: { ...finalTask, id: 'other-task' } });
  result = await restApiClient.getTaskRecord(accepted.id);
  assert.equal(result.ok, false);
  assert.equal(result.error.cause, 'invalid_response');
  assert.equal(calls.length, 1);

  const { mockApiClient } = await vite.ssrLoadModule('/src/api/mockApiClient.ts');
  const { unavailableApiClient } = await vite.ssrLoadModule('/src/api/unavailableApiClient.ts');
  calls.length = 0;
  for (const client of [mockApiClient, unavailableApiClient]) {
    assert.equal((await client.pushNodeConfig(nodeId)).ok, false);
    assert.equal((await client.getTaskRecord(accepted.id)).ok, false);
  }
  assert.equal(calls.length, 0);

  const { parse, stringify } = await import('lossless-json');
  const draft = parse(`{
    "node_id":"${nodeId}","draft_version":1,"created_at":"${timestamp}","updated_at":"${timestamp}",
    "last_applied_revision":"previously-applied",
    "document":{"schema_version":"xui-draft/v1","inbounds":[],"outbounds":[],
      "core":{"core_type":"","target_version":"","api_address":""},
      "raw_patch":{"present":true,"value":{"big":9007199254740993123,"decimal":2.370,"zero":0,"flag":false,"nil":null}}}}
  `);
  const draftView = { draft, node_clients: [{
    ClientID: 'client-a', XrayUserStatIdentity: 'stat-a',
    Binding: { NodeID: nodeId, ClientID: 'client-a', InboundIDs: ['ib-a'], Enabled: false,
      CreatedAt: timestamp, UpdatedAt: timestamp },
  }] };
  setFetch(stringify({ ok: true, request_id: 'draft-read', data: draftView }));
  result = await restApiClient.getDraft(nodeId);
  assert.equal(result.ok, true);
  assert.equal(stringify(result.value), stringify(draftView));
  assert.deepEqual(calls, [[`/api/v1/nodes/${encodeURIComponent(nodeId)}/draft`, { method: 'GET' }]]);
  const revisionId = 'opaque/revision ?';
  const summary = { revision_id: revisionId, node_id: nodeId, draft_version: 1, created_at: timestamp };
  setFetch({ ok: true, request_id: 'revision-list', data: [summary] });
  result = await restApiClient.listRevisions(nodeId);
  assert.equal(result.ok, true);
  assert.equal(result.value[0].revision_id, revisionId);
  assert.deepEqual(Object.keys(result.value[0]), ['revision_id', 'node_id', 'draft_version', 'created_at']);
  assert.deepEqual(calls, [[`/api/v1/nodes/${encodeURIComponent(nodeId)}/revisions`, { method: 'GET' }]]);
  setFetch({ ok: true, request_id: 'revision-empty', data: [] });
  assert.deepEqual(await restApiClient.listRevisions(nodeId), { ok: true, value: [] });
  setFetch(stringify({ ok: true, request_id: 'revision-restore', data: draft }));
  result = await restApiClient.restoreDraft(nodeId, revisionId);
  assert.equal(result.ok, true);
  assert.equal(stringify(result.value), stringify(draft));
  assert.deepEqual(calls, [[`/api/v1/nodes/${encodeURIComponent(nodeId)}/draft/restore`, {
    method: 'POST', headers: { 'Content-Type': 'application/json' }, body: JSON.stringify({ revision_id: revisionId }),
  }]]);
  const rawValue = draft.document.raw_patch.value;
  assert.equal(stringify(rawValue), '{"big":9007199254740993123,"decimal":2.370,"zero":0,"flag":false,"nil":null}');
  for (const patch of [
    {}, { core: {} }, { inbounds: [], outbounds: [] },
    { raw_patch: { present: false, value: null } },
    { raw_patch: { present: true, value: null } },
    { raw_patch: { present: true, value: rawValue } },
  ]) {
    setFetch(stringify({ ok: true, request_id: 'draft-save', data: draft }));
    result = await restApiClient.patchDraft(nodeId, patch);
    assert.equal(result.ok, true);
    assert.equal(stringify(result.value), stringify(draft));
    assert.deepEqual(calls, [[`/api/v1/nodes/${encodeURIComponent(nodeId)}/draft`, {
      method: 'PATCH', headers: { 'Content-Type': 'application/json' }, body: stringify(patch),
    }]]);
  }
  const invalidReport = { valid: false, findings: [{ severity: 'error', code: 'graph.invalid',
    message: 'unknown outbound', object_id: 'ib-a', object_type: 'inbound', path: 'inbounds[0]' }] };
  setFetch({ ok: true, request_id: 'draft-validation', data: invalidReport });
  assert.deepEqual(await restApiClient.validateDraft(nodeId), { ok: true, value: invalidReport });
  assert.deepEqual(calls, [[`/api/v1/nodes/${encodeURIComponent(nodeId)}/draft/validate`, {
    method: 'POST', headers: { 'Content-Type': 'application/json' }, body: '{}',
  }]]);
  const compilation = {
    service_identities: null, relay_outbounds: null,
    node_id: nodeId, core_type: 'xray', target_version: 'explicit', api_address: '127.0.0.1:19085',
    config: rawValue, json: rawValue,
    client_identities: [{ ClientID: 'client-a', CoreEmail: 'stat-a' }],
    inbound_bindings: [{ InboundID: 'ib-a', Tag: 'tag-a', Protocol: 'vless', ClientIDs: ['client-a'] }],
    outbound_identities: [{ OutboundID: 'ob-a', Tag: 'direct', Protocol: 'freedom' }],
    warnings: [{ code: 'warning', message: 'keep', object_id: 'ib-a', path: 'raw_patch' }],
    validation: { valid: true, findings: null }, trace: { 'ib-a': { field: ['/inbounds/0'] } },
  };
  setFetch(stringify({ ok: true, request_id: 'draft-compile', data: compilation }));
  result = await restApiClient.compileDraft(nodeId);
  assert.equal(result.ok, true);
  assert.equal(stringify(result.value), stringify(compilation));
  assert.deepEqual(calls, [[`/api/v1/nodes/${encodeURIComponent(nodeId)}/draft/compile`, {
    method: 'POST', headers: { 'Content-Type': 'application/json' }, body: '{}',
  }]]);
  for (const invoke of [() => restApiClient.getDraft(nodeId), () => restApiClient.patchDraft(nodeId, {}),
    () => restApiClient.validateDraft(nodeId), () => restApiClient.compileDraft(nodeId),
    () => restApiClient.listRevisions(nodeId), () => restApiClient.restoreDraft(nodeId, revisionId)]) {
    setFetch(backendBody, 503);
    assert.deepEqual(await invoke(), { ok: false, error: { phase: 'fetch', cause: 'backend_error',
      message: backendBody.error.message, code: backendBody.error.code,
      requestId: backendBody.request_id, details: backendBody.error.details } });
    assert.equal(calls.length, 1);
    setFetch('invalid JSON');
    assert.equal((await invoke()).error.cause, 'invalid_response');
    assert.equal(calls.length, 1);
    setFetch(null, 200, true);
    assert.equal((await invoke()).error.cause, 'unreachable');
    assert.equal(calls.length, 1);
  }
  calls.length = 0;
  for (const client of [mockApiClient, unavailableApiClient]) {
    for (const method of ['getDraft', 'patchDraft', 'validateDraft', 'compileDraft', 'listRevisions', 'restoreDraft']) {
      assert.equal((await client[method](nodeId, {})).ok, false);
    }
  }
  assert.equal(calls.length, 0);

  const clientInput = { id: 'client/exact ?', name: ' Name ', email: 'display@test',
    vless_uuid: '11111111-1111-4111-8111-111111111111', hy2_auth: 'auth', xray_user_stat_identity: 'separate-stat' };
  const globalClient = { ...clientInput, created_at: timestamp, updated_at: timestamp };
  const secondGlobalClient = { ...globalClient, id: 'client-zulu', name: 'Zulu', email: 'zulu@test',
    vless_uuid: 'uuid-zulu', hy2_auth: 'auth-zulu', xray_user_stat_identity: 'stat-zulu',
    created_at: '2026-10-04T01:02:03.123456789Z', updated_at: '2026-10-04T02:03:04.987654321Z' };
  for (const data of [[], [globalClient, secondGlobalClient]]) {
    setFetch({ ok: true, request_id: 'client-list', data });
    assert.deepEqual(await restApiClient.listClients(), { ok: true, value: data });
    assert.deepEqual(calls, [['/api/v1/clients', { method: 'GET' }]]);
  }
  const incompleteGlobalClient = { ...globalClient };
  delete incompleteGlobalClient.hy2_auth;
  for (const data of [null, { items: [globalClient] }, [globalClient, incompleteGlobalClient]]) {
    setFetch({ ok: true, request_id: 'client-list-invalid', data });
    assert.equal((await restApiClient.listClients()).error.cause, 'invalid_response');
  }
  setFetch({ ok: true, request_id: 'client-create', data: globalClient });
  assert.deepEqual(await restApiClient.createClient(clientInput), { ok: true, value: globalClient });
  assert.deepEqual(calls, [['/api/v1/clients', { method: 'POST', headers: { 'Content-Type': 'application/json' }, body: JSON.stringify(clientInput) }]]);
  const clientPath = `/api/v1/clients/${encodeURIComponent(clientInput.id)}`;
  setFetch({ ok: true, request_id: 'client-read', data: globalClient });
  assert.deepEqual(await restApiClient.getClient(clientInput.id), { ok: true, value: globalClient });
  assert.deepEqual(calls, [[clientPath, { method: 'GET' }]]);
  const assignment = { node_id: nodeId, inbound_ids: [], enabled: false };
  const binding = { ...assignment, client_id: clientInput.id, created_at: timestamp, updated_at: timestamp };
  setFetch({ ok: true, request_id: 'binding-save', data: binding });
  assert.deepEqual(await restApiClient.assignClient(clientInput.id, assignment), { ok: true, value: binding });
  assert.deepEqual(calls, [[`${clientPath}/assign`, { method: 'POST', headers: { 'Content-Type': 'application/json' }, body: JSON.stringify(assignment) }]]);
  for (const patch of [{ enabled: false }, { inbound_ids: [] }, { inbound_ids: ['second', 'first', 'first'], enabled: true }]) {
    setFetch({ ok: true, request_id: 'binding-patch', data: binding });
    assert.deepEqual(await restApiClient.updateNodeClientBinding(nodeId, clientInput.id, patch), { ok: true, value: binding });
    assert.deepEqual(calls, [[`/api/v1/nodes/${encodeURIComponent(nodeId)}/clients/${encodeURIComponent(clientInput.id)}`,
      { method: 'PATCH', headers: { 'Content-Type': 'application/json' }, body: JSON.stringify(patch) }]]);
  }
  for (const bad of [{ ...binding, node_id: 'other' }, { ...binding, client_id: 'other' }, { ...binding, created_at: undefined }, { ...binding, inbound_ids: null }]) {
    setFetch({ ok: true, request_id: 'binding-patch', data: bad });
    assert.equal((await restApiClient.updateNodeClientBinding(nodeId, clientInput.id, { enabled: false })).error.cause, 'invalid_response');
  }
  setFetch(null, 200, true);
  assert.equal((await restApiClient.updateNodeClientBinding(nodeId, clientInput.id, { enabled: false })).error.cause, 'unreachable');
  setFetch(backendBody, 503);
  assert.equal((await restApiClient.updateNodeClientBinding(nodeId, clientInput.id, { inbound_ids: [] })).error.code, backendBody.error.code);
  for (const client of [mockApiClient, unavailableApiClient]) assert.equal((await client.updateNodeClientBinding(nodeId, clientInput.id, { enabled: false })).ok, false);
  for (const invoke of [() => restApiClient.listClients(), () => restApiClient.createClient(clientInput), () => restApiClient.getClient(clientInput.id), () => restApiClient.assignClient(clientInput.id, assignment)]) {
    setFetch(backendBody, 503);
    assert.deepEqual(await invoke(), { ok: false, error: { phase: 'fetch', cause: 'backend_error',
      message: backendBody.error.message, code: backendBody.error.code, requestId: backendBody.request_id, details: backendBody.error.details } });
    setFetch('invalid JSON');
    assert.equal((await invoke()).error.cause, 'invalid_response');
    setFetch(null, 200, true);
    assert.equal((await invoke()).error.cause, 'unreachable');
  }
  for (const client of [mockApiClient, unavailableApiClient]) {
    assert.equal((await client.listClients()).ok, false);
    assert.equal((await client.createClient(clientInput)).ok, false);
    assert.equal((await client.getClient(clientInput.id)).ok, false);
    assert.equal((await client.assignClient(clientInput.id, assignment)).ok, false);
  }

  const { LosslessNumber } = await import('lossless-json');
  const aPolicy = '{"node_id":"node/one","quota_bytes":9223372036854775807,"node_usage_mode":"sum_in_out"}';
  setFetch('{"ok":true,"request_id":"policy","data":' + aPolicy + '}');
  const aRead = await restApiClient.getNodeQuota('node/one');
  assert.equal(aRead.ok, true);
  assert.equal(String(aRead.value.quota_bytes), '9223372036854775807');
  setFetch('{"ok":true,"request_id":"policy","data":{"saved":true,"policy":' + aPolicy + ',"sync":{"node_id":"node/one","policy_id":"id","received":null,"transport_error":"policy.transport_failed"},"sync_error":{"code":"traffic.policy_sync_failed","message":"policy synchronization failed"}}}');
  const aSaved = await restApiClient.patchNodeQuota('node/one', { quota_bytes: new LosslessNumber('9223372036854775807') });
  assert.equal(aSaved.ok, true);
  assert.equal(aSaved.value.sync.received, null);
  assert.equal(aSaved.value.sync_error.code, 'traffic.policy_sync_failed');
  assert.equal(calls.at(-1)[1].body, '{"quota_bytes":9223372036854775807}');
  const expiry = '2030-01-02T03:04:05.123456789Z';
  const bPolicy = { client_id: 'client', quota_bytes: 1, enabled: false, expires_at: expiry, reset_policy: null };
  setFetch({ ok: true, request_id: 'policy', data: { saved: true, policy: bPolicy, sync: { client_id: 'client', policy_id: 'id', nodes: [] } } });
  const bSaved = await restApiClient.patchClientTrafficPolicy('client', { enabled: false, expires_at: expiry });
  assert.equal(bSaved.value.policy.expires_at, expiry);
  assert.equal(calls.at(-1)[1].body, JSON.stringify({ enabled: false, expires_at: expiry }));
  await restApiClient.patchClientTrafficPolicy('client', { expires_at: null });
  assert.equal(calls.at(-1)[1].body, '{"expires_at":null}');
  await restApiClient.patchClientTrafficPolicy('client', { enabled: true });
  assert.equal(calls.at(-1)[1].body, '{"enabled":true}');
  for (const client of [mockApiClient, unavailableApiClient]) {
    assert.equal((await client.getNodeQuota('node')).ok, false);
    assert.equal((await client.patchNodeQuota('node', {})).ok, false);
    assert.equal((await client.getClientTrafficPolicy('client')).ok, false);
    assert.equal((await client.patchClientTrafficPolicy('client', {})).ok, false);
  }


  const credentialInput = { name: 'ssh', type: 'private_key', username: 'root', secret: 'UTF-8 key\nline' };
  const credentialView = { id: 'credential/one', name: 'ssh', type: 'private_key', updated_at: timestamp };
  setFetch({ ok: true, request_id: 'credential', data: credentialView });
  assert.deepEqual(await restApiClient.createCredential(credentialInput), { ok: true, value: credentialView });
  assert.deepEqual(calls, [['/api/v1/credentials', { method: 'POST', headers: { 'Content-Type': 'application/json' }, body: JSON.stringify(credentialInput) }]]);
  setFetch({ ok: true, request_id: 'credentials', data: [credentialView] });
  assert.deepEqual(await restApiClient.listCredentials(), { ok: true, value: [credentialView] });
  assert.deepEqual(calls, [['/api/v1/credentials', { method: 'GET' }]]);
  const createdNode = { ID: 'node/one', Alias: 'one', Host: 'host', SSHPort: 22, CredentialID: credentialView.id, CreatedAt: timestamp, UpdatedAt: timestamp };
  const nodeInput = { alias: 'one', host: 'host', port: 22, credential: credentialView.id };
  setFetch({ ok: true, request_id: 'node', data: createdNode });
  assert.deepEqual(await restApiClient.createNode(nodeInput), { ok: true, value: createdNode });
  assert.equal(calls[0][1].body, JSON.stringify(nodeInput));
  const sshResult = { dns: true, connect: true, auth: true, command: true, uname: 'Linux', os_release: 'debian' };
  setFetch({ ok: true, request_id: 'ssh', data: sshResult });
  assert.deepEqual(await restApiClient.testNodeSSH('node/one'), { ok: true, value: sshResult });
  assert.deepEqual(calls, [['/api/v1/nodes/node%2Fone/test-ssh', { method: 'POST' }]]);
  const trustInput = { expected_version: '9007199254740993', endpoint: 'host:22', algorithm: 'ssh-ed25519', fingerprint: 'SHA256:example' };
  const confirmedTrust = { node_id: 'node/one', trusted: { endpoint: trustInput.endpoint, algorithm: trustInput.algorithm, fingerprint: trustInput.fingerprint, version: '9007199254740994', confirmed: true } };
  setFetch({ ok: true, request_id: 'trust', data: confirmedTrust });
  assert.deepEqual(await restApiClient.confirmHostKey('node/one', trustInput), { ok: true, value: confirmedTrust });
  assert.equal(calls[0][1].body, JSON.stringify(trustInput));
  for (const client of [mockApiClient, unavailableApiClient]) {
    for (const call of [() => client.listCredentials(), () => client.createCredential(credentialInput), () => client.createNode(nodeInput), () => client.testNodeSSH('node/one'), () => client.confirmHostKey('node/one', trustInput), () => client.bootstrapNode('node/one', { node_release: 'v0.1.3', core: { type: 'xray', version: '26.7.28', api_address: '127.0.0.1:19085' } })]) assert.equal((await call()).ok, false);
  }

  // Ledger uses lossless response.text and exact int64 wire integers.
  const ledgerId = 'client /?#';
  const ledgerRaw = `{"ok":true,"request_id":"ledger-request","data":{"client_id":"${ledgerId}","usage":{"lifetime_uplink":9007199254740993,"lifetime_downlink":9223372036854775807,"cycle_uplink":1024,"cycle_downlink":0,"received_at":"2026-10-04T00:00:00.123456789Z"},"watermarks":[{"node_id":"historical-unbound","uplink_high_watermark":9007199254740993,"downlink_high_watermark":0,"source":"persisted_node_counters","source_updated_at":"2020-01-02T00:00:00.987654321Z","received_at":"2026-10-04T00:00:00.123456789Z"}]}}`;
  calls.length = 0;
  globalThis.fetch = async (...args) => {
    calls.push(args);
    return { status: 200, text: async () => ledgerRaw, json: () => { throw new Error('ledger must not use response.json'); } };
  };
  const ledgerResult = await restApiClient.getClientTraffic(ledgerId);
  assert.equal(ledgerResult.ok, true);
  assert.equal(String(ledgerResult.value.usage.lifetime_uplink), '9007199254740993');
  assert.equal(String(ledgerResult.value.usage.lifetime_downlink), '9223372036854775807');
  assert.equal(String(ledgerResult.value.watermarks[0].uplink_high_watermark), '9007199254740993');
  assert.equal(ledgerResult.value.watermarks[0].source_updated_at, '2020-01-02T00:00:00.987654321Z');
  assert.deepEqual(calls, [[`/api/v1/clients/${encodeURIComponent(ledgerId)}/traffic`, { method: 'GET' }]]);
  for (const data of [
    { client_id: ledgerId, usage: null, watermarks: [] },
    { client_id: ledgerId, usage: { lifetime_uplink: 0, lifetime_downlink: 0, cycle_uplink: 0, cycle_downlink: 0, received_at: timestamp }, watermarks: [] },
  ]) {
    setFetch({ ok: true, request_id: 'ledger', data });
    const r = await restApiClient.getClientTraffic(ledgerId);
    assert.equal(r.ok, true);
    assert.equal(r.value.usage === null, data.usage === null);
    assert.deepEqual(r.value.watermarks, []);
  }
  for (const raw of [
    ledgerRaw.replace('9007199254740993', '"9007199254740993"'),
    ledgerRaw.replace('9007199254740993', '9223372036854775808'),
    ledgerRaw.replace('9007199254740993', '-1'),
    ledgerRaw.replace('9007199254740993', '1.5'),
    ledgerRaw.replace('2026-10-04T00:00:00.123456789Z', '2026-02-30T00:00:00Z'),
    ledgerRaw.replace('"cycle_downlink":0,', ''),
    ledgerRaw.replace('"client_id":"client /?#"', '"client_id":"other"'),
    JSON.stringify({ ok: true, request_id: 'ledger', data: { client_id: ledgerId, usage: null } }),
  ]) {
    setFetch(raw);
    const r = await restApiClient.getClientTraffic(ledgerId);
    assert.equal(r.ok, false);
    assert.equal(r.error.phase, 'fetch');
    assert.equal(r.error.cause, 'invalid_response');
  }
  setFetch({ ok: false, request_id: 'ledger-error', error: { code: 'NOT_FOUND', message: 'Client missing', details: { phase: 'lookup' } } }, 404);
  const ledgerError = await restApiClient.getClientTraffic(ledgerId);
  assert.equal(ledgerError.error.code, 'NOT_FOUND');
  assert.equal(ledgerError.error.requestId, 'ledger-error');
  assert.deepEqual(ledgerError.error.details, { phase: 'lookup' });
  setFetch(null, 200, true);
  const ledgerNetwork = await restApiClient.getClientTraffic(ledgerId);
  assert.equal(ledgerNetwork.error.phase, 'network');
  assert.equal(ledgerNetwork.error.cause, 'unreachable');
  for (const client of [mockApiClient, unavailableApiClient]) assert.equal((await client.getClientTraffic(ledgerId)).ok, false);

  const resetId = 'client /?#';
  const resetTask = { id: 'reset-task', kind: 'client.traffic.reset', node_id: null, status: 'queued', phase: '', progress: 0, created_at: timestamp, updated_at: timestamp,
    payload: { client_id: resetId, outcome: 'queued', reset_committed: null, usage_present: null, sync: null } };
  setFetch({ ok: true, request_id: 'reset', data: resetTask }, 202);
  assert.equal((await restApiClient.resetClientTraffic(resetId)).ok, true);
  assert.deepEqual(calls, [[`/api/v1/clients/${encodeURIComponent(resetId)}/traffic/reset`, { method: 'POST' }]]);
  setFetch({ ok: true, request_id: 'reset', data: { ...resetTask, payload: { ...resetTask.payload, client_id: 'other' } } }, 202);
  assert.equal((await restApiClient.resetClientTraffic(resetId)).ok, false);
  setFetch({ ok: false, request_id: 'reset-error', error: { code: 'UNAVAILABLE', message: 'Reset unavailable' } }, 503);
  assert.equal((await restApiClient.resetClientTraffic(resetId)).error.code, 'UNAVAILABLE');
  setFetch(null, 202, true);
  const lostReset = await restApiClient.resetClientTraffic(resetId);
  assert.equal(lostReset.error.cause, 'unreachable');
  assert.match(lostReset.error.message, /unknown/);
  for (const client of [mockApiClient, unavailableApiClient]) assert.equal((await client.resetClientTraffic(resetId)).ok, false);

  const nodeTrafficId = 'node /?#';
  const nodeTraffic = { node_id: nodeTrafficId, source: 'persisted_node_counters', read_at: timestamp, node: null,
    clients: [{ scope_id: 'client', uplink_total: 7, downlink_total: 11, cycle_usage: 18, updated_at: timestamp }], inbounds: [], outbounds: [] };
  setFetch({ ok: true, request_id: 'node-read', data: nodeTraffic });
  const observed = await restApiClient.getNodeTraffic(nodeTrafficId);
  assert.equal(observed.ok, true); assert.equal(observed.value.node, null); assert.equal(observed.value.clients.length, 1);
  assert.deepEqual(calls, [[`/api/v1/nodes/${encodeURIComponent(nodeTrafficId)}/traffic`, { method: 'GET' }]]);
  setFetch({ ok: true, request_id: 'node-read', data: { ...nodeTraffic, source: 'live_stats' } });
  assert.equal((await restApiClient.getNodeTraffic(nodeTrafficId)).ok, false);
  const nodeResetTask = { ...resetTask, kind: 'node.traffic.reset', node_id: nodeTrafficId, payload: { node_id: nodeTrafficId, outcome: 'queued', received: null } };
  setFetch({ ok: true, request_id: 'node-reset', data: nodeResetTask }, 202);
  assert.equal((await restApiClient.resetNodeTraffic(nodeTrafficId)).ok, true);
  assert.deepEqual(calls, [[`/api/v1/nodes/${encodeURIComponent(nodeTrafficId)}/traffic/reset`, { method: 'POST' }]]);
  setFetch({ ok: true, request_id: 'node-reset', data: { ...nodeResetTask, node_id: 'other' } }, 202);
  assert.equal((await restApiClient.resetNodeTraffic(nodeTrafficId)).ok, false);
  for (const client of [mockApiClient, unavailableApiClient]) {
    assert.equal((await client.getNodeTraffic(nodeTrafficId)).ok, false);
    assert.equal((await client.resetNodeTraffic(nodeTrafficId)).ok, false);
  }

  const updateId = 'client /?#';
  const updatedIdentity = { id: updateId, name: 'Updated', email: 'display@example.com', vless_uuid: 'update-fixture-vless',
    hy2_auth: 'update-fixture-hy2', xray_user_stat_identity: 'stable-stat', created_at: timestamp, updated_at: timestamp };
  const identityUpdate = { client: updatedIdentity, affected_node_ids: ['node-a', 'node-z'] };
  const patch = { name: updatedIdentity.name, email: updatedIdentity.email, vless_uuid: updatedIdentity.vless_uuid, hy2_auth: updatedIdentity.hy2_auth };
  setFetch({ ok: true, request_id: 'identity-update', data: identityUpdate });
  assert.deepEqual(await restApiClient.updateClient(updateId, { ...patch, id: 'ignored', xray_user_stat_identity: 'ignored' }), { ok: true, value: identityUpdate });
  assert.deepEqual(calls, [[`/api/v1/clients/${encodeURIComponent(updateId)}`, { method: 'PATCH', headers: { 'Content-Type': 'application/json' }, body: JSON.stringify(patch) }]]);
  setFetch({ ok: true, request_id: 'identity-update', data: { ...identityUpdate, affected_node_ids: [] } });
  assert.equal((await restApiClient.updateClient(updateId, { name: 'Partial' })).ok, true);
  assert.equal(calls[0][1].body, '{"name":"Partial"}');
  for (const data of [{ ...identityUpdate, client: { ...updatedIdentity, id: 'other' } }, { ...identityUpdate, affected_node_ids: null }, updatedIdentity]) {
    setFetch({ ok: true, request_id: 'identity-update', data });
    assert.equal((await restApiClient.updateClient(updateId, patch)).error.cause, 'invalid_response');
  }
  setFetch({ ok: false, request_id: 'identity-conflict', error: { code: 'CONFLICT', message: 'Protocol identity already exists' } }, 409);
  const conflictUpdate = await restApiClient.updateClient(updateId, patch);
  assert.equal(conflictUpdate.error.code, 'CONFLICT');
  assert.equal(conflictUpdate.error.requestId, 'identity-conflict');
  setFetch(null, 200, true);
  assert.equal((await restApiClient.updateClient(updateId, patch)).error.cause, 'unreachable');
  assert.equal(calls.length, 1, 'identity save must not retry');
  for (const client of [mockApiClient, unavailableApiClient]) assert.equal((await client.updateClient(updateId, patch)).ok, false);
  const unassignNodeId = 'node /?#';
  const unassignReport = { client_id: updateId, affected_node_ids: [unassignNodeId] };
  setFetch({ ok: true, request_id: 'unassign-success', data: unassignReport });
  assert.deepEqual(await restApiClient.unassignClient(updateId, unassignNodeId), { ok: true, value: unassignReport });
  assert.deepEqual(calls, [[`/api/v1/clients/${encodeURIComponent(updateId)}/bindings/${encodeURIComponent(unassignNodeId)}`, { method: 'DELETE' }]]);
  for (const data of [{ ...unassignReport, client_id: 'other' }, { ...unassignReport, affected_node_ids: [] },
    { ...unassignReport, affected_node_ids: ['other'] }, { ...unassignReport, affected_node_ids: [unassignNodeId, 'other'] }]) {
    setFetch({ ok: true, request_id: 'unassign-invalid', data });
    assert.equal((await restApiClient.unassignClient(updateId, unassignNodeId)).error.cause, 'invalid_response');
  }
  setFetch({ ok: false, request_id: 'unassign-missing', error: { code: 'NOT_FOUND', message: 'Binding missing' } }, 404);
  const unassignMissing = await restApiClient.unassignClient(updateId, unassignNodeId);
  assert.equal(unassignMissing.error.code, 'NOT_FOUND');
  assert.equal(unassignMissing.error.requestId, 'unassign-missing');
  setFetch(null, 200, true);
  assert.equal((await restApiClient.unassignClient(updateId, unassignNodeId)).error.cause, 'unreachable');
  assert.equal(calls.length, 1, 'unassign must not retry');
  for (const client of [mockApiClient, unavailableApiClient]) assert.equal((await client.unassignClient(updateId, unassignNodeId)).ok, false);

  const copyInput = { target_node_id: draft.node_id, tag: 'copied', port: 15443, default_outbound_id: '', binding_defaults: { 'new-client': false } };
  const copyResponse = { draft, inbound_id: 'inbound-3', bindings: [] };
  setFetch(stringify({ok:true,request_id:'copy-result',data:copyResponse}));
  const copied = await restApiClient.copyInbound('source /?', 'inbound /?', copyInput);
  assert.equal(copied.ok, true);
  assert.equal(calls[0][0], '/api/v1/nodes/source%20%2F%3F/inbounds/inbound%20%2F%3F/copy');
  assert.deepEqual(JSON.parse(calls[0][1].body), copyInput);
  assert.equal(calls[0][1].method, 'POST');
  assert.equal(stringify(copied.value.draft), stringify(draft));
  setFetch({ok:false,request_id:'copy-conflict',error:{code:'CONFLICT',message:'Target conflict'}},409);
  const failedCopy=await restApiClient.copyInbound('source','inbound',copyInput);
  assert.equal(failedCopy.error.code,'CONFLICT');assert.equal(failedCopy.error.requestId,'copy-conflict');assert.equal(calls.length,1);
  for(const client of [mockApiClient,unavailableApiClient]) assert.equal((await client.copyInbound('source','inbound',copyInput)).ok,false);
  const downloadInput={target_node_id:draft.node_id,tag:'download-copy',dependency_outbound_id:'dep',dialer_proxy_outbound_id:'parent',download_dialer_proxy_outbound_id:'download'};
  setFetch(stringify({ok:true,request_id:'download-result',data:{draft,outbound_id:'outbound-9'}}));
  assert.equal((await restApiClient.copyOutbound('source','xhttp',downloadInput)).ok,true);assert.deepEqual(JSON.parse(calls[0][1].body),downloadInput);
  const outboundInput = { target_node_id: draft.node_id, tag: ' exact tag ', dependency_outbound_id: 'dep', dialer_proxy_outbound_id: 'dial' };
  setFetch(stringify({ok:true,request_id:'copy-outbound-result',data:{draft,outbound_id:'outbound-4'}}));
  const outboundResult = await restApiClient.copyOutbound('source /?', 'outbound /?', outboundInput);
  assert.equal(outboundResult.ok,true);
  assert.equal(calls[0][0],'/api/v1/nodes/source%20%2F%3F/outbounds/outbound%20%2F%3F/copy');
  assert.deepEqual(JSON.parse(calls[0][1].body),outboundInput);
  assert.equal(stringify(outboundResult.value.draft),stringify(draft));
  setFetch({ok:false,request_id:'outbound-conflict',error:{code:'CONFLICT',message:'Conflict'}},409);
  const outboundFailure=await restApiClient.copyOutbound('source','saved',outboundInput);
  assert.equal(outboundFailure.error.code,'CONFLICT');assert.equal(outboundFailure.error.requestId,'outbound-conflict');
  setFetch(stringify({ok:true,request_id:'wrong-target',data:{draft:{...draft,node_id:'other'},outbound_id:'outbound-4'}}));
  assert.equal((await restApiClient.copyOutbound('source','saved',outboundInput)).error.cause,'invalid_response');
  for(const client of [mockApiClient,unavailableApiClient]) assert.equal((await client.copyOutbound('source','saved',outboundInput)).ok,false);
  {
    const selection={name:'linux-image-6.12.107+deb13-cloud-amd64',version:'6.12.107-1',architecture:'amd64'};
    const task={id:'kernel-task',kind:'node.kernel.install',node_id:'node/exact',payload:{package:selection},status:'queued',phase:'',progress:0,created_at:timestamp,updated_at:timestamp};
    setFetch({ok:true,request_id:'kernel-request',data:task},202);const installedTask=await restApiClient.installKernel('node/exact',selection); assert.equal(installedTask.ok,true); assert.equal(installedTask.value.id,task.id); assert.equal(installedTask.value.kind,task.kind); assert.deepEqual(installedTask.value.payload,task.payload);
    assert.equal(calls[0][0],'/api/v1/nodes/node%2Fexact/system/kernel/install');assert.equal(calls[0][1].method,'POST');assert.deepEqual(JSON.parse(calls[0][1].body),selection);
    for(const modified of [{...task,kind:'node.apt.update'},{...task,node_id:'other'},{...task,status:'succeeded'}]) {setFetch({ok:true,request_id:'kernel-request',data:modified},202);assert.equal((await restApiClient.installKernel('node/exact',selection)).error.cause,'invalid_response')}
    setFetch({ok:true,request_id:'kernel-request',data:task},200);assert.equal((await restApiClient.installKernel('node/exact',selection)).ok,false);
    for(const client of [mockApiClient,unavailableApiClient]) assert.equal((await client.installKernel('node/exact',selection)).ok,false);
  }
  {
    const {mockApiClient}=await vite.ssrLoadModule('/src/api/mockApiClient.ts');
    const {unavailableApiClient}=await vite.ssrLoadModule('/src/api/unavailableApiClient.ts');
    const pkg={name:'linux-image-6.12.94+deb13-cloud-amd64',version:'6.12.94-1',architecture:'amd64'};
    const entry={entry_id:'gnulinux-advanced-uuid>gnulinux-6.12.94+deb13-cloud-amd64-advanced-uuid',title:'Advanced>Debian 94',release:'6.12.94+deb13-cloud-amd64',package:pkg};
    const state={node_id:'node/exact',status:'ready',snapshot:'a'.repeat(64),installed:[{...pkg,status:'installed',release:entry.release}],entries:[entry],default:{selector:'0',entry_id:entry.entry_id,title:entry.title,release:entry.release,mode:'fixed'},next_entry:null,prev_saved_entry:null,save_default:false,observed_at:timestamp};
    setFetch({ok:true,request_id:'default-read',data:state});assert.deepEqual(await restApiClient.getKernelDefault('node/exact'),{ok:true,value:state});
    assert.deepEqual(calls,[['/api/v1/nodes/node%2Fexact/system/kernel/default',{method:'GET'}]]);
    for(const malformed of [{...state,node_id:'other'},{...state,snapshot:null},{...state,default:null},{...state,next_entry:{...state.default,mode:'other'}},{...state,installed:[{...pkg,status:'available',release:entry.release}]}]){
      setFetch({ok:true,request_id:'invalid-default',data:malformed});assert.equal((await restApiClient.getKernelDefault('node/exact')).error.cause,'invalid_response');
    }
    const unsupported={...state,status:'unsupported',reason:'custom_config_unsupported',snapshot:null,default:null};
    setFetch({ok:true,request_id:'unsupported-default',data:unsupported});assert.deepEqual(await restApiClient.getKernelDefault('node/exact'),{ok:true,value:unsupported});
    const task={id:'default-task',node_id:'node/exact',kind:'node.kernel.default',status:'queued',phase:'queued',progress:0,payload:{opaque:true},created_at:timestamp,updated_at:timestamp};
    const selection={entry_id:entry.entry_id,snapshot:state.snapshot};
    setFetch({ok:true,request_id:'default-write',data:task},202);assert.deepEqual(await restApiClient.setDefaultKernel('node/exact',selection),{ok:true,value:task});
    assert.deepEqual(calls,[['/api/v1/nodes/node%2Fexact/system/kernel/default',{method:'POST',headers:{'Content-Type':'application/json'},body:JSON.stringify(selection)}]]);
    for(const malformed of [{...task,kind:'node.kernel.install'},{...task,node_id:'other'},{...task,status:'succeeded'}]){
      setFetch({ok:true,request_id:'default-write',data:malformed},202);assert.equal((await restApiClient.setDefaultKernel('node/exact',selection)).error.cause,'invalid_response');
    }
    setFetch({ok:true,request_id:'default-write',data:task},200);assert.equal((await restApiClient.setDefaultKernel('node/exact',selection)).ok,false);
    setFetch({ok:false,request_id:'default-error',error:{code:'UNAVAILABLE',message:'actual SSH unavailable'}},503);
    const failure=await restApiClient.getKernelDefault('node/exact');assert.equal(failure.error.requestId,'default-error');assert.equal(failure.error.code,'UNAVAILABLE');
    for(const client of [mockApiClient,unavailableApiClient]){assert.equal((await client.getKernelDefault('node/exact')).ok,false);assert.equal((await client.setDefaultKernel('node/exact',selection)).ok,false);}
  }
  {
    const task = { id: 'upgrade-task', kind: 'node.system.upgrade', node_id: 'node/exact %2F', payload: { opaque: true }, status: 'queued', phase: '', progress: 0, created_at: timestamp, updated_at: timestamp };
    for (const mode of ['upgrade', 'dist-upgrade']) {
      setFetch({ ok: true, request_id: 'upgrade-request', data: task }, 202);
      assert.deepEqual(await restApiClient.runSystemUpgrade(task.node_id, mode), { ok: true, value: task });
      assert.equal(calls[0][0], '/api/v1/nodes/node%2Fexact%20%252F/system/upgrade'); assert.equal(calls.length, 1);
      assert.deepEqual(JSON.parse(calls[0][1].body), { mode });
    }
    for (const modified of [{ ...task, node_id: 'other' }, { ...task, kind: 'node.apt.update' }, { ...task, status: 'succeeded' }, { ...task, phase: 'completed' }, { ...task, progress: 100 }, { ...task, extra: true }]) {
      setFetch({ ok: true, request_id: 'upgrade-request', data: modified }, 202); assert.equal((await restApiClient.runSystemUpgrade(task.node_id, 'upgrade')).error.cause, 'invalid_response');
    }
    setFetch({ ok: true, request_id: 'upgrade-request', data: task }, 200); assert.equal((await restApiClient.runSystemUpgrade(task.node_id, 'upgrade')).ok, false);
    for (const client of [mockApiClient, unavailableApiClient]) assert.equal((await client.runSystemUpgrade(task.node_id, 'upgrade')).ok, false);
  }
  {
    const command = "  printf '%s' 'quoted | text'\nprintf err >&2  ";
    const task = { id: 'command-task', kind: 'node.custom.command', node_id: 'node/exact %2F', payload: { opaque: true }, status: 'queued', phase: '', progress: 0, created_at: timestamp, updated_at: timestamp };
    setFetch({ ok: true, request_id: 'command-request', data: task }, 202);
    assert.deepEqual(await restApiClient.runCustomCommand(task.node_id, command), { ok: true, value: task });
    assert.deepEqual(calls, [['/api/v1/nodes/node%2Fexact%20%252F/commands', { method: 'POST', headers: { 'Content-Type': 'application/json' }, body: JSON.stringify({ command }) }]]);
    for (const modified of [{ ...task, node_id: 'other' }, { ...task, kind: 'node.apt.update' }, { ...task, status: 'running' }, { ...task, phase: 'completed' }, { ...task, progress: 100 }, { ...task, extra: true }]) {
      setFetch({ ok: true, request_id: 'command-request', data: modified }, 202);
      assert.equal((await restApiClient.runCustomCommand(task.node_id, command)).error.cause, 'invalid_response');
    }
    setFetch({ ok: true, request_id: 'command-request', data: task }, 200);
    assert.equal((await restApiClient.runCustomCommand(task.node_id, command)).ok, false);
    for (const client of [mockApiClient, unavailableApiClient]) assert.equal((await client.runCustomCommand(task.node_id, command)).ok, false);
  }
  {
    const task = { id: 'tuning-task', kind: 'node.network.tuning', node_id: 'node/exact %2F', payload: { opaque: true }, status: 'queued', phase: '', progress: 0, created_at: timestamp, updated_at: timestamp };
    setFetch({ ok: true, request_id: 'tuning-request', data: task }, 202);
    assert.deepEqual(await restApiClient.applyNetworkTuning(task.node_id, 'bbr-fq-tfo'), { ok: true, value: task });
    assert.deepEqual(calls, [['/api/v1/nodes/node%2Fexact%20%252F/system/tuning', { method: 'POST', headers: { 'Content-Type': 'application/json' }, body: JSON.stringify({ preset: 'bbr-fq-tfo' }) }]]);
    for (const modified of [{ ...task, node_id: 'other' }, { ...task, kind: 'node.custom.command' }, { ...task, status: 'running' }, { ...task, phase: 'applied' }, { ...task, progress: 100 }, { ...task, extra: true }]) {
      setFetch({ ok: true, request_id: 'tuning-request', data: modified }, 202);
      assert.equal((await restApiClient.applyNetworkTuning(task.node_id, 'bbr-fq-tfo')).error.cause, 'invalid_response');
      assert.equal(calls.length, 1);
    }
    setFetch({ ok: true, request_id: 'tuning-request', data: task }, 200);
    assert.equal((await restApiClient.applyNetworkTuning(task.node_id, 'bbr-fq-tfo')).ok, false);
    setFetch({ ok: false, request_id: 'tuning-failure', error: { code: 'UNAVAILABLE', message: 'actual runtime unavailable' } }, 503);
    const failed = await restApiClient.applyNetworkTuning(task.node_id, 'bbr-fq-tfo');
    assert.equal(failed.error.code, 'UNAVAILABLE'); assert.equal(failed.error.requestId, 'tuning-failure'); assert.equal(calls.length, 1);
    for (const client of [mockApiClient, unavailableApiClient]) assert.equal((await client.applyNetworkTuning(task.node_id, 'bbr-fq-tfo')).ok, false);
  }
  console.log('restApiClient contract test: PASS');
  }
  }
  }
} finally {
  await vite.close();
}
