import assert from 'node:assert/strict';
import { fileURLToPath } from 'node:url';
import React from 'react';
import { MemoryRouter, Routes, Route, useNavigate } from 'react-router-dom';
import { act, create } from 'react-test-renderer';
import { parse, stringify } from 'lossless-json';
import { createServer } from 'vite';

const vite = await createServer({
  root: fileURLToPath(new URL('..', import.meta.url)),
  server: { middlewareMode: true },
  optimizeDeps: { noDiscovery: true, include: [] }, appType: 'custom',
});
const originalFetch = globalThis.fetch;
let renderer;
try {
  globalThis.IS_REACT_ACT_ENVIRONMENT = true;
  const { XrayPage } = await vite.ssrLoadModule('/src/pages/XrayPage.tsx');
  const { ApiProvider } = await vite.ssrLoadModule('/src/api/context.tsx');
  const { restApiClient } = await vite.ssrLoadModule('/src/api/restApiClient.ts');
  if (process.env.XUI_DRAFT_EXPORT_ONLY === '1') {
    const { runDraftExportPageTest } = await import('./DraftExport.component.test.mjs');
    await runDraftExportPageTest(vite);
  } else if (process.env.XUI_CFXHTTP_ONLY === '1') {
    const {runPresetPageTest}=await import('./CFXHTTPPresetEditor.component.test.mjs');
    await runPresetPageTest(vite);
  } else {
  const timestamp = '2026-10-03T01:02:03Z';
  const nodeId = 'node/alpha ?';
  const path = `/api/v1/nodes/${encodeURIComponent(nodeId)}/draft`;
  const calls = [];
  const nodes = [{ id: nodeId, alias: 'Alpha', host: 'example.test', ssh_port: 22,
    credential_id: 'credential', created_at: timestamp, updated_at: timestamp }];
  if (process.env.XUI_WARP_ONLY === '1') nodes.push({ ...nodes[0], id: 'warp-beta', alias: 'Beta' });
  let stored = parse(`{
    "node_id":"${nodeId}","draft_version":4,"created_at":"${timestamp}","updated_at":"${timestamp}",
    "last_applied_revision":"old-applied-id",
    "document":{"schema_version":"xui-draft/v1",
      "inbounds":[{"id":"ib-a","tag":"input","protocol":"vless","port":443,
        "profile_refs":[{"profile_id":"original-profile"}],"protocol_config":{"decryption":"none"},
        "transport":{"Kind":"ws","Raw":null,"WS":{"Host":"keep.test","Path":"/kept","Headers":{"Custom":"Keep"},"AcceptProxyProtocol":false}},
        "security":{"Kind":"none","TLS":null,"Reality":null},"sockopt":{"mark":0,"tcpFastOpen":false},
        "final_mask":{"tcp":[],"udp":[],"quicParams":null},"xmux":{"hKeepAlivePeriod":0}}],
      "outbounds":[{"id":"ob-a","tag":"direct","protocol":"freedom","freedom":{"user_level":0},"mux":{"enabled":false}}],
      "core":{"core_type":"xray","target_version":"explicit","api_address":"127.0.0.1:19085"},
      "raw_patch":{"present":true,"value":{"big":9007199254740993123,"decimal":2.370,"zero":0,"flag":false,"nil":null}}}}
  `);
  const nodeClients = [{ ClientID: 'client-a', XrayUserStatIdentity: 'stable-stat',
    Binding: { NodeID: nodeId, ClientID: 'client-a', InboundIDs: ['ib-a'], Enabled: true,
      CreatedAt: timestamp, UpdatedAt: timestamp } }];
  const runtime = { applied: 'old-applied-id', tasks: [], revisions: [], clients: nodeClients, quota: 42 };
  const runtimeBefore = stringify(runtime);
  const envelope = (data) => ({ ok: true, request_id: 'req-draft', data });
  const response = (body, status = 200) => new Response(stringify(body), { status });
  const backendError = { ok: false, request_id: 'req-failure', error: { code: 'INTERNAL_ERROR',
    message: 'Profile resolver failed', details: { path: 'profile_refs', phase: 'resolve' } } };
  let pairRequests=[];
  let deferPair=false, failPair=false;
  let shortIDRequests=[], deferShortID=false;
  let failSave = false;
  let failXHTTPTransport = false;
  let deferSave = false, finishSave;
  let failRead = false, failRestore = false;
  let failCompile = false;
  let finishCompile;
  let deferCompile = false;
  let deferWarp = false, failWarp = false;
  const warpRequests = [];
  const warpParameters = {
    account: { device_id: 'private-device', access_token: 'private-token', private_key: 'source-private', license_key: '', client_id: 'AQID' },
    wireguard: { private_key: 'source-private', addresses: ['172.16.0.8/32'],
      peers: [{ endpoint: 'actual.test:2408', public_key: 'actual-peer' }], reserved: 'AQID', mtu: 1420,
      no_kernel_tun: true, domain_strategy: 'ForceIPv4v6' },
  };
  let report = { valid: false, findings: [{ severity: 'error', code: 'model.invalid',
    message: 'model failed', object_id: 'ib-a', object_type: 'inbound', path: 'inbounds[0].tag' }] };
  const compiled = () => ({ node_id: nodeId, core_type: 'xray', target_version: 'explicit',
    api_address: '127.0.0.1:19085', config: { persisted: stored.document.raw_patch.value },
    json: { persisted: stored.document.raw_patch.value },
    client_identities: [{ ClientID: 'client-a', CoreEmail: 'stable-stat' }],
    inbound_bindings: [{ InboundID: 'ib-a', Tag: 'input', Protocol: 'vless', ClientIDs: ['client-a'] }],
    outbound_identities: [{ OutboundID: 'ob-a', Tag: 'direct', Protocol: 'freedom' }],
    service_identities: null, relay_outbounds: null,
    warnings: [{ code: 'warning', message: 'keep warning', object_id: 'ib-a', path: 'path-original' }],
    validation: { valid: true, findings: [] }, trace: { 'ib-a': { field: ['/inbounds/0'] } },
  });
  globalThis.fetch = async (url, options) => {
    calls.push([url, options]);
    if (url === '/api/v1/warp/generate' || url === '/api/v1/warp/import') {
      const result = () => failWarp ? response({ ok: false, request_id: 'warp-import-denied',
        error: { code: 'UNAVAILABLE', message: 'WARP import: http (HTTP 401)' } }, 503) : response(envelope(warpParameters));
      const row = { url, body: JSON.parse(options.body), signal: options.signal, resolve: null };
      warpRequests.push(row);
      if (deferWarp) return new Promise(resolve => { row.resolve = () => resolve(result()); });
      return result();
    }
    if (process.env.XUI_WARP_ONLY === '1' && url === '/api/v1/nodes/warp-beta/draft') {
      return response(envelope({ draft: { ...stored, node_id: 'warp-beta' }, node_clients: [] }));
    }
    if (url === '/api/v1/security/reality/short-id') {
      assert.equal(options.method,'POST');assert.equal(Object.hasOwn(options,'body'),false);
      if(deferShortID)return new Promise(resolve=>shortIDRequests.push({signal:options.signal,resolve:()=>resolve(response(envelope({short_id:'fedcba9876543210'})))}));
      return response(envelope({short_id:'0123456789abcdef'}));
    }
    if (url === '/api/v1/security/reality/keypair') {
      assert.equal(options.method,'POST');assert.equal(Object.hasOwn(options,'body'),false);
      if(deferPair)return new Promise(resolve=>pairRequests.push({signal:options.signal,resolve:(success=true)=>resolve(success?response(envelope({private_key:'late-private',public_key:'late-public'})):response(backendError,500))}));
      if(failPair)return response(backendError,500);
      return response(envelope({private_key:'api-private',public_key:'api-public'}));
    }
    if (url === '/api/v1/core/versions') return response(envelope({ versions: [{ version: '26.7.28', tag: 'v26.7.28', source_commit: 'old', prerelease: true, release_id: 360920780 }, { version: '26.9.9', tag: 'v26.9.9', source_commit: 'new', prerelease: true, release_id: 385102732 }], read_at: timestamp }));
    if (url === '/api/v1/nodes') return response(envelope(nodes));
    if (url === path && options.method === 'GET') {
      return failRead ? response(backendError, 500) : response(envelope({ draft: stored, node_clients: nodeClients }));
    }
    if (url === path && options.method === 'PATCH') {
      if (deferSave) return new Promise((resolve) => { finishSave = () => resolve(response(envelope(stored))); });
      if (failXHTTPTransport) throw new Error('XHTTP save connection lost');
      if (failSave) return response(backendError, 500);
      const patch = parse(options.body);
      stored = { ...stored, document: { ...stored.document, ...patch },
        draft_version: Number(stored.draft_version) + 1, updated_at: '2026-10-03T02:03:04Z' };
      return response(envelope(stored));
    }
    if (url === path.replace(/\/draft$/, '/revisions')) return response(envelope([{ revision_id: 'original-history', node_id: nodeId, draft_version: 3, created_at: timestamp }]));
    if (url === `${path}/restore`) return failRestore ? response(backendError, 500) : response(envelope(stored));
    if (url === `${path}/diff`) return response(envelope({ node_id: nodeId, status: 'no_applied_revision', changed: null, applied: null,
      current: { node_id: nodeId, draft_version: stored.draft_version, updated_at: timestamp }, business_changes: [], json_changes: [] }));
    assert.equal(options.method, 'POST');
    assert.equal(options.body, '{}');
    if (url === `${path}/validate`) return response(envelope(report));
    assert.equal(url, `${path}/compile`);
    if (deferCompile) return new Promise((resolve) => { finishCompile = () => resolve(response(envelope(compiled()))); });
    return failCompile ? response(backendError, 500) : response(envelope(compiled()));
  };
  let navigate, swapClient;
  function Navigation() { navigate = useNavigate(); return null; }
  function Harness({ route }) {
    const [client, setClient] = React.useState(restApiClient);
    swapClient = setClient;
    return React.createElement(ApiProvider, { client },
      React.createElement(MemoryRouter, { initialEntries: [route], future: { v7_startTransition: true, v7_relativeSplatPath: true } },
        React.createElement(Navigation), React.createElement(Routes, null,
          React.createElement(Route, { path: '/xray', element: React.createElement(XrayPage) }),
          React.createElement(Route, { path: '/nodes/:nodeId/xray', element: React.createElement(XrayPage) }))));
  }
  const mount = async (route = '/xray') => {
    await act(async () => { renderer = create(React.createElement(Harness, { route })); });
  };
  const markup = () => JSON.stringify(renderer.toJSON());
  const button = (label) => renderer.root.findAllByType('button').find((entry) => entry.children.includes(label));
  const area = (group) => renderer.root.findAllByType('textarea').find((entry) => entry.props['aria-label'] === group);
  const edit = async (group, value) => { await act(async () => { area(group).props.onChange({ target: { value } }); }); };
  const click = async (label) => {
    assert.equal(button(label).props.disabled ?? false, false);
    await act(async () => { await button(label).props.onClick(); });
  };
  await mount();
  assert.deepEqual(calls, [['/api/v1/nodes', { method: 'GET' }]]);
  await act(async () => { renderer.root.findAllByType('select').find((entry) => !entry.props['aria-label']).props.onChange({ target: { value: nodeId } }); });
  assert.deepEqual(calls[1], [path, { method: 'GET' }]);
  assert.match(markup(), /Draft workspace|Failed to load Xray config|old-applied-id|stable-stat/);
  assert.match(area('raw_patch').props.value, /9007199254740993123/);
  assert.match(area('raw_patch').props.value, /2\.370/);
  assert.match(area('inbounds').props.value, /"Kind"|"Custom"|"original-profile"/);
  assert.doesNotMatch(markup(), /online|region|xrayVersion/);


  if (process.env.XUI_WARP_ONLY === '1') {
    stored.document.inbounds.push({ id: 'warp-reality', tag: 'warp-reality', protocol: 'vless', port: 8443,
      protocol_config: { decryption: 'none' }, transport: { Kind: 'raw', Raw: {} },
      security: { Kind: 'reality', Reality: { Target: 'keep.test:443', PrivateKey: 'kept-private', ServerNames: ['keep.test'], ShortIDs: ['aabb'] } } });
    stored.document.outbounds.push({ id: 'outbound-2', tag: 'ordinary-wg', protocol: 'wireguard',
      wireguard: { private_key: 'ordinary-private', addresses: null, peers: [], reserved: null, mtu: parse('1.00e+3'),
        no_kernel_tun: false, domain_strategy: '', interface: 'keep-interface', workers: 7 }, unknown: parse('9007199254740993123') });
    await click('Reload saved Draft');
    const textValues = () => Object.fromEntries(['inbounds', 'outbounds', 'core', 'raw_patch'].map(g => [g, area(g).props.value]));
    const baselineTexts = textValues(), baselineStored = stringify(stored);
    const control = label => renderer.root.find(n => ['input', 'select'].includes(n.type) && n.props['aria-label'] === label);
    const change = async (label, value) => { await act(async () => { control(label).props.onChange({ target: { value } }); }); };
    const startClick = async label => {
      assert.equal(button(label).props.disabled ?? false, false, label);
      await act(async () => { button(label).props.onClick(); });
    };
    const prepare = async () => {
      await click('Prepare WARP outbound'); await change('WARP account source', 'generate'); await startClick('Generate WARP parameters');
    };
    const basicNoop = async () => {
      await change('Existing local inbound', '0'); await click('Edit inbound basic fields'); await click('Submit to local Draft');
    };
    const reality = async () => { await change('Existing local REALITY inbound', '1'); await click('Edit inbound REALITY fields'); };
    deferWarp = true;
    await prepare();
    assert.equal(warpRequests.at(-1).signal.aborted, false, 'own pending must not self-cancel');
    assert.equal(button('Save Draft').props.disabled, true);
    assert.equal(area('outbounds').props.disabled, true);
    assert.equal(renderer.root.findAllByType('select').find(n => !n.props['aria-label']).props.disabled, true);
    await click('Cancel WARP preparation');
    assert.equal(warpRequests.at(-1).signal.aborted, true);
    await act(async () => warpRequests.at(-1).resolve());
    assert.equal(button('Add WARP to local Draft'), undefined); assert.deepEqual(textValues(), baselineTexts);

    for (const sourceChange of ['node', 'api']) {
      await prepare(); const request = warpRequests.at(-1);
      if (sourceChange === 'node') {
        await act(async () => navigate('/nodes/warp-beta/xray'));
        await act(async () => navigate('/nodes/'+encodeURIComponent(nodeId)+'/xray'));
      } else {
        await act(async () => swapClient(Object.create(restApiClient)));
        await act(async () => swapClient(restApiClient));
      }
      assert.equal(request.signal.aborted, true, sourceChange+' ABA abort');
      await act(async () => request.resolve());
      assert.equal(button('Add WARP to local Draft'), undefined); assert.deepEqual(textValues(), baselineTexts);
    }
    deferWarp = false;
    await prepare(); assert.ok(button('Add WARP to local Draft'));
    await basicNoop(); assert.equal(button('Add WARP to local Draft'), undefined); assert.deepEqual(textValues(), baselineTexts);
    await prepare(); await click('Reload saved Draft');
    assert.equal(button('Add WARP to local Draft'), undefined); assert.deepEqual(textValues(), baselineTexts);
    await click('Load revision history'); await change('Historical revision', 'original-history');
    await prepare(); await click('Restore selected Document'); await click('Confirm restore');
    assert.equal(button('Add WARP to local Draft'), undefined); assert.deepEqual(textValues(), baselineTexts);
    await prepare(); await edit('core', baselineTexts.core+' '); await edit('core', baselineTexts.core);
    assert.ok(button('Add WARP to local Draft'), 'independent core edits keep preparation');
    await edit('outbounds', baselineTexts.outbounds+' '); await edit('outbounds', baselineTexts.outbounds);
    assert.equal(button('Add WARP to local Draft'), undefined); assert.deepEqual(textValues(), baselineTexts);

    // Both original async consumers are invalidated through the page lock
    // when WARP starts, and through the same formsEditKey when WARP adds.
    deferPair = true; deferShortID = true;
    for (const [label, requests] of [['Generate REALITY key pair', pairRequests], ['Generate and add one server ShortID', shortIDRequests]]) {
      await reality(); await startClick(label); const old = requests.at(-1);
      deferWarp = true; await prepare();
      assert.equal(old.signal.aborted, true, label+' versus WARP pending');
      await act(async () => old.resolve()); await act(async () => warpRequests.at(-1).resolve());
      assert.ok(button('Add WARP to local Draft')); assert.deepEqual(textValues(), baselineTexts);
      await reality(); await startClick(label); const stale = requests.at(-1);
      await change('WARP outbound tag', 'page-warp'); await click('Add WARP to local Draft');
      assert.equal(stale.signal.aborted, true, label+' versus WARP Add');
      const addedTexts = textValues(); await act(async () => stale.resolve()); assert.deepEqual(textValues(), addedTexts);
      const rows = parse(addedTexts.outbounds);
      assert.deepEqual(rows.slice(0, -1), parse(baselineTexts.outbounds));
      assert.equal(rows.at(-1).id, 'outbound-1'); assert.equal(rows.at(-1).tag, 'page-warp');
      assert.deepEqual(rows.at(-1).wireguard, parse(stringify(warpParameters.wireguard)));
      assert.equal(addedTexts.inbounds, baselineTexts.inbounds); assert.equal(addedTexts.core, baselineTexts.core); assert.equal(addedTexts.raw_patch, baselineTexts.raw_patch);
      assert.equal(stringify(stored), baselineStored, 'Prepare/Add must not Save');
      await click('Reload saved Draft'); deferWarp = false;
    }
    await click('Prepare WARP outbound'); await change('WARP account source', 'import');
    for (const [key, value] of Object.entries({ device_id: ' exact device ', access_token: ' invalid token ', private_key: ' explicit private ' })) await change('WARP '+key, value);
    failWarp = true; await startClick('Import WARP parameters');
    assert.deepEqual(warpRequests.at(-1).body, { device_id: ' exact device ', access_token: ' invalid token ', private_key: ' explicit private ' });
    assert.equal(control('WARP access_token').props.value, ' invalid token '); assert.match(markup(), /warp-import-denied/);
    assert.deepEqual(textValues(), baselineTexts); assert.equal(stringify(stored), baselineStored);
    await click('Cancel WARP preparation'); failWarp = false;
    await prepare(); await change('WARP outbound tag', 'final-page-warp'); await click('Add WARP to local Draft');
    const unsaved = textValues(); failSave = true; await click('Save Draft');
    assert.deepEqual(textValues(), unsaved); assert.equal(stringify(stored), baselineStored); assert.match(markup(), /req-failure/);
    failSave = false; await click('Save Draft');
    assert.deepEqual(stored.document.outbounds.slice(0, -1), parse(baselineTexts.outbounds));
    assert.equal(stringify(stored.document.inbounds), stringify(parse(baselineTexts.inbounds))); assert.deepEqual(stored.document.core, parse(baselineTexts.core));
    assert.deepEqual(stored.document.raw_patch, parse(baselineTexts.raw_patch));
    assert.equal(stored.draft_version, 5); assert.equal(stringify(runtime), runtimeBefore);
    assert.equal(calls.some(([url]) => /\/push$|\/warp\/delete/.test(url)), false);
    console.log('WARP public parent Page: PASS (stable pending, two reciprocal REALITY guards, cancel/Node-API ABA/no-op/reload/restore/text, exact invalid-token error, lossless Add and failed Save retention)');
  } else if (process.env.XUI_CROSS_NODE_VLESS_COPY_ONLY === '1') {
    stored.document.outbounds.push({id:'saved-xhttp',tag:'saved-xhttp',protocol:'vless',dependency_outbound_id:'old-dep',sockopt:{dialerProxy:'old-parent'},vless:{address:'saved.example',port:9443,id:'saved-account',encryption:'none',transport:{Kind:'xhttp',XHTTP:{}},security:{Kind:'tls',TLS:{}},download_settings:{sockopt:{dialerProxy:'old-download'}}}});
    await click('Reload saved Draft');
    const saved=area('outbounds').props.value;await edit('outbounds',saved.replace('saved.example','unsaved-local.example'));
    const local=area('outbounds').props.value;const target={...stored,node_id:'different-target',document:{...stored.document,outbounds:['dep','parent','download'].map(id=>({id,tag:id,protocol:'freedom'}))}};
    const original=globalThis.fetch;let posted=0;
    globalThis.fetch=async(url,options)=>{
      if(url==='/api/v1/nodes')return response(envelope([...nodes,{...nodes[0],id:target.node_id}]));
      if(url==='/api/v1/nodes/different-target/draft')return response(envelope({draft:target,node_clients:[]}));
      if(url.endsWith('/outbounds/saved-xhttp/copy')){posted++;calls.push([url,options]);assert.deepEqual(JSON.parse(options.body),{target_node_id:target.node_id,tag:'page-complete',dependency_outbound_id:'dep',dialer_proxy_outbound_id:'parent',download_dialer_proxy_outbound_id:'download'});return response(envelope({draft:target,outbound_id:'outbound-1'}));}
      return original(url,options);
    };
    const before=calls.length;await click('Copy saved outbound to another node');
    const change=async(label,value)=>act(async()=>renderer.root.find(n=>n.props['aria-label']===label).props.onChange({target:{value}}));
    await change('Saved outbound copy source','saved-xhttp');await change('Cross-node outbound copy target',target.node_id);await change('Cross-node outbound copied tag','page-complete');
    await change('Target dependency outbound','dep');await change('Target dialer proxy outbound','parent');
    assert.equal(button('Copy and save outbound to target').props.disabled,true);
    await change('Target download dialer proxy outbound','download');await click('Copy and save outbound to target');
    assert.equal(posted,1);assert.equal(area('outbounds').props.value,local);assert.equal(stored.document.outbounds.at(-1).vless.address,'saved.example');assert.equal(calls.slice(before).filter(([,o])=>o.method==='PATCH').length,0);
    assert.ok(renderer.root.findAllByType('a').some(n=>n.props.href==='/nodes/different-target/xray'));
    console.log('cross-node VLESS saved-source Page: PASS');
  } else   if (process.env.XUI_DIALING_SOCKOPT_ONLY === '1') {
    // Three current consumers, one reciprocal editor and both existing async guards.
    stored.document.inbounds.push({ id:'final-reality',tag:'final-reality',protocol:'vless',port:8443,protocol_config:{decryption:'none'},transport:{Kind:'raw',Raw:{}},security:{Kind:'reality',Reality:{Target:'keep.test:443',PrivateKey:'hidden',ServerNames:['keep.test'],ShortIDs:['aabb']}} });
    stored.document.outbounds.push(...['socks','http','wireguard'].map(protocol=>({id:'dial-'+protocol,tag:'dial-'+protocol,protocol,[protocol]:{opaque:'kept'},sockopt:{mark:parse('83')}})));
    await click('Reload saved Draft');
    const dialog = name => renderer.root.findAll(e=>e.props.role==='dialog'&&e.props['aria-label']===name);
    const control = (scope,label) => scope.find(e=>['input','select'].includes(e.type)&&e.props['aria-label']===label);
    const change = async (scope,label,value) => act(async()=>control(scope,label).props.onChange({target:{value}}));
    const select = async (label,index) => change(renderer.root,label,String(index));
    let targetIndex=1;const open = async () => {await select('Existing local Sockopt outbound',targetIndex);await click('Edit outbound Sockopt fields');};
    const direct=()=>dialog('Edit outbound Sockopt fields');
    const use = async () => change(direct()[0],'sockopt action','use');
    const set = async value => {await use();await change(direct()[0],'mark action','set');await change(direct()[0],'mark value',value);};
    const openBasic = async () => {await select('Existing local inbound',0);await click('Edit inbound basic fields');};
    const openReality = async () => {await select('Existing local REALITY inbound',1);await click('Edit inbound REALITY fields');};
    const texts=()=>Object.fromEntries(['inbounds','outbounds','core','raw_patch'].map(g=>[g,area(g).props.value]));
    for(targetIndex of [1,2,3]) {
    const before=texts();const noHttp=calls.length;
    await open();await set('99');await click('Cancel Sockopt edit');assert.deepEqual(texts(),before);
    await open();await use();await click('Submit Sockopt to local Draft');assert.deepEqual(texts(),before);
    await open();await set('99');await openBasic();await click('Submit to local Draft');assert.equal(direct().length,0);assert.deepEqual(texts(),before);
    await openBasic();await open();await use();await click('Submit Sockopt to local Draft');assert.equal(dialog('Edit inbound basic fields').length,0);assert.deepEqual(texts(),before);assert.equal(calls.length,noHttp);
    for(const [kind,label,requests] of [['pair','Generate REALITY key pair',pairRequests],['short','Generate and add one server ShortID',shortIDRequests]]) {
      await openReality();if(kind==='pair')deferPair=true;else deferShortID=true;
      await act(async()=>{button(label).props.onClick();});const request=requests.at(-1);
      await open();await use();await click('Submit Sockopt to local Draft');assert.equal(request.signal.aborted,true);await act(async()=>request.resolve());deferPair=false;deferShortID=false;assert.deepEqual(texts(),before);
    }
    await click('Compile saved Draft');await click('Compare saved Draft with last confirmed applied revision');
    await open();await set('-83');
    const submitCalls=calls.length;await click('Submit Sockopt to local Draft');assert.equal(calls.length,submitCalls);assert.doesNotMatch(markup(),/Final JSON preview|No confirmed applied revision/);
    const local=texts();const expected=parse(before.outbounds);expected[targetIndex].sockopt.mark=parse('-83');assert.deepEqual(parse(local.outbounds),expected);
    for(const g of ['inbounds','core','raw_patch'])assert.equal(local[g],before[g]);
    failSave=true;await click('Save Draft');assert.deepEqual(texts(),local);assert.deepEqual(stored.document.outbounds,parse(before.outbounds));assert.match(markup(),/INTERNAL_ERROR/);failSave=false;await click('Save Draft');assert.deepEqual(Object.keys(parse(calls.filter(([,o])=>o.method==='PATCH').at(-1)[1].body)),['outbounds']);
    for(const g of ['inbounds','outbounds']){await open();await set('99');await edit(g,area(g).props.value);assert.equal(direct().length,0);}
    await open();for(const g of ['core','raw_patch'])await edit(g,area(g).props.value);assert.equal(direct().length,1);await click('Cancel Sockopt edit');
    for(const label of ['Save Draft','Reload saved Draft','Validate saved Draft','Compile saved Draft']){await open();await set('99');await click(label);assert.equal(direct().length,0);}
    await open();await set('99');await select('Existing local Sockopt outbound','');assert.equal(direct().length,0);
    await click('Load revision history');await select('Historical revision','original-history');await click('Restore selected Document');await open();await click('Confirm restore');assert.equal(direct().length,0);
    deferCompile=true;await open();await act(async()=>{button('Compile saved Draft').props.onClick();});assert.equal(direct().length,0);assert.equal(button('Edit outbound Sockopt fields').props.disabled,true);await act(async()=>finishCompile());deferCompile=false;
    }
    targetIndex=1;await open();nodes.push({...nodes[0],id:'second-node'});await act(async()=>navigate('/nodes/second-node/xray'));assert.equal(direct().length,0);
    await act(async()=>navigate(`/nodes/${encodeURIComponent(nodeId)}/xray`));await open();await act(async()=>swapClient(Object.create(restApiClient)));assert.equal(direct().length,0);assert.equal(stringify(runtime),runtimeBefore);
    console.log('Dialing Sockopt Page: PASS (HTTP simulated; three targets same Sockopt Submit/no-op, one reciprocal entry, both REALITY guards, Save failure retention and original lifetimes)');
  } else if (process.env.XUI_FREEDOM_FINAL_RULES_ONLY === '1') {
    // Only the affected Direct chain and one existing entry; no historical field matrix.
    stored.document.inbounds.push({ id:'final-reality',tag:'final-reality',protocol:'vless',port:8443,protocol_config:{decryption:'none'},transport:{Kind:'raw',Raw:{}},security:{Kind:'reality',Reality:{Target:'keep.test:443',PrivateKey:'hidden',ServerNames:['keep.test'],ShortIDs:['aabb']}} });
    stored.document.outbounds[0].freedom.final_rules=parse('[{"action":"allow","network":["tcp"],"port":[{"from":53,"to":53}],"ip":["192.0.2.0/24"],"block_delay":{"from":1,"to":2}}]');
    await click('Reload saved Draft');
    const dialog = name => renderer.root.findAll(e=>e.props.role==='dialog'&&e.props['aria-label']===name);
    const control = (scope,label) => scope.find(e=>['input','select'].includes(e.type)&&e.props['aria-label']===label);
    const change = async (scope,label,value) => act(async()=>control(scope,label).props.onChange({target:{value}}));
    const select = async (label,index) => change(renderer.root,label,String(index));
    const open = async () => {await select('Existing local Freedom or Blackhole outbound',0);await click('Edit outbound direct fields');};
    const direct=()=>dialog('Edit outbound direct fields');
    const use = async () => change(direct()[0],'final_rules action','use');
    const rule=()=>direct()[0].find(e=>e.type==='fieldset'&&e.props['aria-label']==='Final rule 1');
    const set = async value => {await use();await change(rule(),'action action','set');await change(rule(),'action value',value);};
    const openBasic = async () => {await select('Existing local inbound',0);await click('Edit inbound basic fields');};
    const openReality = async () => {await select('Existing local REALITY inbound',1);await click('Edit inbound REALITY fields');};
    const texts=()=>Object.fromEntries(['inbounds','outbounds','core','raw_patch'].map(g=>[g,area(g).props.value]));
    const before=texts();const noHttp=calls.length;
    await open();await set('cancelled');await click('Cancel direct edit');assert.deepEqual(texts(),before);
    await open();await use();await click('Submit direct to local Draft');assert.deepEqual(texts(),before);
    await open();await set('stale');await openBasic();await click('Submit to local Draft');assert.equal(direct().length,0);assert.deepEqual(texts(),before);
    await openBasic();await open();await use();await click('Submit direct to local Draft');assert.equal(dialog('Edit inbound basic fields').length,0);assert.deepEqual(texts(),before);assert.equal(calls.length,noHttp);
    for(const [kind,label,requests] of [['pair','Generate REALITY key pair',pairRequests],['short','Generate and add one server ShortID',shortIDRequests]]) {
      await openReality();if(kind==='pair')deferPair=true;else deferShortID=true;
      await act(async()=>{button(label).props.onClick();});const request=requests.at(-1);
      await open();await use();await click('Submit direct to local Draft');assert.equal(request.signal.aborted,true);await act(async()=>request.resolve());deferPair=false;deferShortID=false;assert.deepEqual(texts(),before);
    }
    await click('Compile saved Draft');await click('Compare saved Draft with last confirmed applied revision');
    await open();await set(' unknown final action ');await change(direct()[0],'redirect action','set');await change(direct()[0],'redirect value',' shared-direct:443 ');
    const submitCalls=calls.length;await click('Submit direct to local Draft');assert.equal(calls.length,submitCalls);assert.doesNotMatch(markup(),/Final JSON preview|No confirmed applied revision/);
    const local=texts();const expected=parse(before.outbounds);expected[0].freedom.final_rules[0].action=' unknown final action ';expected[0].freedom.redirect=' shared-direct:443 ';assert.deepEqual(parse(local.outbounds),expected);
    for(const g of ['inbounds','core','raw_patch'])assert.equal(local[g],before[g]);
    failSave=true;await click('Save Draft');assert.deepEqual(texts(),local);assert.deepEqual(stored.document.outbounds,parse(before.outbounds));assert.match(markup(),/INTERNAL_ERROR/);failSave=false;await click('Save Draft');assert.deepEqual(Object.keys(parse(calls.filter(([,o])=>o.method==='PATCH').at(-1)[1].body)),['outbounds']);
    for(const g of ['inbounds','outbounds']){await open();await set('stale');await edit(g,area(g).props.value);assert.equal(direct().length,0);}
    await open();for(const g of ['core','raw_patch'])await edit(g,area(g).props.value);assert.equal(direct().length,1);await click('Cancel direct edit');
    for(const label of ['Save Draft','Reload saved Draft','Validate saved Draft','Compile saved Draft']){await open();await set('stale');await click(label);assert.equal(direct().length,0);}
    await open();await set('stale');await select('Existing local Freedom or Blackhole outbound','');assert.equal(direct().length,0);
    await click('Load revision history');await select('Historical revision','original-history');await click('Restore selected Document');await open();await click('Confirm restore');assert.equal(direct().length,0);
    deferCompile=true;await open();await act(async()=>{button('Compile saved Draft').props.onClick();});assert.equal(direct().length,0);assert.equal(button('Edit outbound direct fields').props.disabled,true);await act(async()=>finishCompile());deferCompile=false;
    await open();nodes.push({...nodes[0],id:'second-node'});await act(async()=>navigate('/nodes/second-node/xray'));assert.equal(direct().length,0);
    await act(async()=>navigate(`/nodes/${encodeURIComponent(nodeId)}/xray`));await open();await act(async()=>swapClient(Object.create(restApiClient)));assert.equal(direct().length,0);assert.equal(stringify(runtime),runtimeBefore);
    console.log('Freedom final_rules Page: PASS (HTTP simulated; same Direct Submit/no-op, one reciprocal entry, both REALITY guards, Save failure retention and original lifetimes)');
  } else {

  // The page consumes a saved source while keeping unsaved local text on success.
  const pageFetch = globalThis.fetch;
  const copyTarget = { ...stored, node_id: 'copy-target' };
  globalThis.fetch = async (url, options) => {
    if (url === '/api/v1/nodes') return response(envelope([...nodes, { ...nodes[0], id: 'copy-target' }]));
    if (url === '/api/v1/nodes/copy-target/draft') return response(envelope({ draft: copyTarget, node_clients: [] }));
    if (url.endsWith('/inbounds/ib-a/copy')) {
      calls.push([url, options]);
      assert.deepEqual(JSON.parse(options.body), { target_node_id: 'copy-target', tag: 'page-copy', port: 15443, default_outbound_id: 'ob-a', binding_defaults: { 'client-a': false } });
      return response(envelope({ draft: copyTarget, inbound_id: 'inbound-1', bindings: [] }));
    }
    return pageFetch(url, options);
  };
  const savedText = area('inbounds').props.value;
  const unsavedCopyText = savedText.replace('input', 'unsaved-page-input');
  await edit('inbounds', unsavedCopyText);
  const beforeCrossCopy = calls.length;
  await click('Copy saved inbound to another node');
  const crossChange = async (label, value) => { await act(async () => renderer.root.find(n => n.props['aria-label'] === label).props.onChange({ target: { value } })); };
  await crossChange('Saved inbound copy source', 'ib-a');await crossChange('Cross-node copy target', 'copy-target');
  await crossChange('Cross-node copied tag', 'page-copy');await crossChange('Cross-node copied port', '15443');
  await crossChange('Target default outbound', 'id:ob-a');await crossChange('New binding client-a', 'false');
  await click('Copy and save to target');
  assert.equal(area('inbounds').props.value, unsavedCopyText);
  assert.equal(calls.slice(beforeCrossCopy).filter(([, options]) => options.method === 'PATCH').length, 0);
  assert.ok(renderer.root.findAllByType('a').some(n => n.props.href === '/nodes/copy-target/xray'));
  await click('Cancel cross-node copy');await edit('inbounds', savedText);globalThis.fetch = pageFetch;
  const beforeOutboundText=area('outbounds').props.value;
  const localOutboundMarker=beforeOutboundText.replace('direct','unsaved-outbound-marker');
  await edit('outbounds',localOutboundMarker);
  globalThis.fetch=async(url,options)=>{
    if(url==='/api/v1/nodes')return response(envelope([...nodes,{...nodes[0],id:'copy-target'}]));
    if(url==='/api/v1/nodes/copy-target/draft')return response(envelope({draft:copyTarget,node_clients:[]}));
    if(url.endsWith('/outbounds/ob-a/copy')){
      assert.deepEqual(JSON.parse(options.body),{target_node_id:'copy-target',tag:'page-outbound',dependency_outbound_id:'',dialer_proxy_outbound_id:''});
      return response(envelope({draft:copyTarget,outbound_id:'outbound-1'}));
    }
    return pageFetch(url,options);
  };
  await click('Copy saved outbound to another node');
  await crossChange('Saved outbound copy source','ob-a');await crossChange('Cross-node outbound copy target','copy-target');await crossChange('Cross-node outbound copied tag','page-outbound');
  await click('Copy and save outbound to target');
  assert.equal(area('outbounds').props.value,localOutboundMarker);
  await click('Cancel cross-node outbound copy');await edit('outbounds',beforeOutboundText);globalThis.fetch=pageFetch;


  const basicControl = (label) => renderer.root.find((entry) => ['input', 'select'].includes(entry.type) && entry.props['aria-label'] === label);
  const basicChange = async (label, value) => { await act(async () => { basicControl(label).props.onChange({ target: { value } }); }); };
  const openBasic = async (index) => { await basicChange('Existing local inbound', String(index)); await click('Edit inbound basic fields'); };
  const basicDialog = () => renderer.root.findAll((entry) => entry.props.role === 'dialog' && entry.props['aria-label'] === 'Edit inbound basic fields');
  if (process.env.XUI_INBOUND_DELETE_ONLY === '1' || process.env.XUI_VLESS_FINALMASK_ONLY === '1' || process.env.XUI_OUTBOUND_COMBINATION_ONLY === '1' || process.env.XUI_VLESS_XHTTP_ONLY === '1' || process.env.XUI_VLESS_REALITY_ONLY === '1' || process.env.XUI_VLESS_TLS_ONLY === '1' || process.env.XUI_VLESS_TRANSPORT_ONLY === '1' || process.env.XUI_VLESS_UPSTREAM_ONLY === '1' || process.env.XUI_OUTBOUND_DELETE_ONLY === '1' || process.env.XUI_COMBINATION_ONLY === '1' || process.env.XUI_OUTBOUND_COPY_ONLY === '1' || process.env.XUI_VLESS_COPY_ONLY === '1' || process.env.XUI_INBOUND_COPY_ONLY === '1') {
    // Prepared carriers exercise shared lifetime, without replaying old field matrices.
    const base = {id:'',tag:'',protocol:'vless',port:443,protocol_config:{decryption:'none'},transport:{Kind:'raw',Raw:{}},security:{Kind:'none'}};
    stored.document.inbounds.push(
      {...base,id:'xh',tag:'xh',transport:{Kind:'xhttp',XHTTP:{}}},
      {...base,id:'real',tag:'real',security:{Kind:'reality',Reality:{Target:'keep.test:443',PrivateKey:'hidden-original',ServerNames:['keep.test'],ShortIDs:['aabb']}}},
      {...base,id:'hy',tag:'hy',protocol:'hysteria2',protocol_config:{version:2},transport:{Kind:'hysteria',Hysteria:{Version:2}},security:{Kind:'tls',TLS:{}}});
    stored.document.outbounds.push(
      {id:'ou',tag:'ordinary',protocol:'vless',vless:{id:'upstream',address:'old',port:443,encryption:'none',transport:{Kind:'grpc',GRPC:{}},security:{Kind:'tls',TLS:{}}}},
      {id:'oraw',tag:'ordinary-raw',protocol:'vless',vless:{id:'raw-upstream',address:'kept',port:443,encryption:'none',transport:{Kind:'raw',Raw:{}},security:{Kind:'none'}}},
      {id:'or',tag:'ordinary-reality',protocol:'vless',vless:{id:'upstream-reality',address:'kept',port:443,encryption:'none',transport:{Kind:'xhttp',XHTTP:{}},security:{Kind:'reality',Reality:{}}}},
      {id:'socks',tag:'socks',protocol:'socks',socks:{}},
      {id:'wg',tag:'wg',protocol:'wireguard',wireguard:{}},
      {id:'oh',tag:'oh',protocol:'hysteria2',hysteria2:{version:2,transport:{Kind:'hysteria',Hysteria:{Version:2}},security:{Kind:'tls',TLS:{}}}},
      {id:'ov',tag:'ov',protocol:'vless',vless:{service_uuid:'internal',transport:{Kind:'raw',Raw:{}},security:{Kind:'reality',Reality:{}}}});
    await click('Reload saved Draft');
    const dlg = label => renderer.root.findAll(e=>e.props.role==='dialog'&&e.props['aria-label']===label);
    const select = async (label,id,group='inbounds') => {
      const index=parse(area(group).props.value).findIndex(row=>row.id===id);assert.ok(index>=0);
      await basicChange(label,String(index));
    };
    const existing = (label,editLabel,id,group='inbounds') => async()=>{await select(label,id,group);await click(editLabel);};
    const openCombination=()=>openBasic(0);
    const setTransport=kind=>basicChange('Inbound transport',kind);
    const others=[
      [existing('Existing local XHTTP inbound','Edit inbound XHTTP fields','xh'),'Submit XHTTP to local Draft','Edit inbound XHTTP fields'],
      [existing('Existing local WebSocket or gRPC inbound','Edit inbound transport fields','ib-a'),'Submit transport to local Draft','Edit inbound transport fields'],
      [existing('Existing local Hysteria inbound','Edit inbound Hysteria fields','hy'),'Submit Hysteria to local Draft','Edit inbound Hysteria fields'],
      [existing('Existing local TLS inbound','Edit inbound TLS fields','hy'),'Submit TLS to local Draft','Edit inbound TLS fields'],
      [existing('Existing local REALITY inbound','Edit inbound REALITY fields','real'),'Submit REALITY to local Draft','Edit inbound REALITY fields'],
      [existing('Existing local Sockopt inbound','Edit inbound Sockopt fields','ib-a'),'Submit Sockopt to local Draft','Edit inbound Sockopt fields'],
      [existing('Existing local FinalMask inbound','Edit inbound FinalMask fields','ib-a'),'Submit FinalMask to local Draft','Edit inbound FinalMask fields'],
      [existing('Existing local SOCKS5 or HTTP outbound','Edit outbound proxy fields','socks','outbounds'),'Submit proxy to local Draft','Edit outbound proxy fields'],
      [existing('Existing local Freedom or Blackhole outbound','Edit outbound direct fields','ob-a','outbounds'),'Submit direct to local Draft','Edit outbound direct fields'],
      [existing('Existing local WireGuard outbound','Edit outbound WireGuard fields','wg','outbounds'),'Submit WireGuard to local Draft','Edit outbound WireGuard fields'],
      [existing('Existing local Hysteria2 outbound','Edit outbound Hysteria2 fields','oh','outbounds'),'Submit Hysteria2 to local Draft','Edit outbound Hysteria2 fields'],
      [existing('Existing local Hysteria2 TLS outbound','Edit outbound Hysteria2 TLS fields','oh','outbounds'),'Submit Hysteria2 TLS to local Draft','Edit outbound Hysteria2 TLS fields'],
      [existing('Existing local FinalMask outbound','Edit outbound FinalMask fields','oh','outbounds'),'Submit Hysteria2 FinalMask to local Draft','Edit outbound Hysteria2 FinalMask fields'],
      [existing('Existing local Sockopt outbound','Edit outbound Sockopt fields','ov','outbounds'),'Submit Sockopt to local Draft','Edit outbound Sockopt fields'],
      [existing('Existing local Mux outbound','Edit outbound Mux fields','ov','outbounds'),'Submit Mux to local Draft','Edit outbound Mux fields'],
      [existing('Existing local VLESS connection outbound','Edit outbound VLESS connection fields','ov','outbounds'),'Submit VLESS connection to local Draft','Edit outbound VLESS connection fields'],
      [existing('Existing local basic outbound','Edit outbound basic fields','ob-a','outbounds'),'Submit outbound basic to local Draft','Edit outbound basic fields'],
      [async()=>{await click('Add outbound');await basicChange('New outbound protocol','freedom');await basicChange('New outbound tag','added');},'Add outbound to local Draft','Add outbound'],
      [async()=>{await click('Add inbound');for(const [k,v] of Object.entries({'New inbound protocol':'vless','New inbound tag':'added','New inbound port':'2345','New inbound transport':'raw','New inbound security':'none','New inbound decryption':'none'}))await basicChange(k,v);},'Add inbound to local Draft','Add inbound'],
    ];
    assert.equal(others.length,19);
    if (process.env.XUI_INBOUND_DELETE_ONLY === '1') {
      const deletion=()=>dlg('Delete inbound');
      const open=async()=>{await click('Delete inbound');assert.equal(basicControl('Local inbound delete target').props.value,'');await select('Local inbound delete target','ib-a');await click('Review inbound deletion');};
      const remove=()=>click('Confirm inbound deletion to local Draft');
      const originals=[[existing('Existing local VLESS RAW outbound','Edit outbound VLESS RAW fields','oraw','outbounds'),'Submit VLESS RAW to local Draft','Edit outbound VLESS RAW fields'],[existing('Existing local RAW inbound','Edit inbound RAW fields','real'),'Submit inbound RAW to local Draft','Edit inbound RAW fields'],[existing('Existing local VLESS XHTTP outbound','Edit outbound VLESS XHTTP fields','or','outbounds'),'Submit VLESS XHTTP to local Draft','Edit outbound VLESS XHTTP fields'],[existing('Existing local VLESS REALITY outbound','Edit outbound VLESS REALITY fields','or','outbounds'),'Submit VLESS REALITY to local Draft','Edit outbound VLESS REALITY fields'],[existing('Existing local VLESS TLS outbound','Edit outbound VLESS TLS fields','ou','outbounds'),'Submit VLESS TLS to local Draft','Edit outbound VLESS TLS fields'],[existing('Existing local VLESS WebSocket or gRPC outbound','Edit outbound VLESS transport fields','ou','outbounds'),'Submit VLESS transport to local Draft','Edit outbound VLESS transport fields'],[existing('Existing local VLESS upstream outbound','Edit outbound VLESS upstream fields','ou','outbounds'),'Submit VLESS upstream to local Draft','Edit outbound VLESS upstream fields'],[()=>openBasic(0),'Submit to local Draft','Edit inbound basic fields'],...others,
        [existing('Existing local FinalMask outbound','Edit outbound FinalMask fields','ov','outbounds'),'Submit VLESS FinalMask to local Draft','Edit outbound VLESS FinalMask fields'],
        [async()=>{await click('Copy outbound');await select('Local outbound copy source','ob-a','outbounds');await basicChange('Copied outbound tag','copy-out');},'Copy outbound to local Draft','Copy outbound'],
        [async()=>{await click('Copy inbound');await select('Local inbound copy source','ib-a');await basicChange('Copied inbound tag','copy-in');await basicChange('Copied inbound port','8443');},'Copy inbound to local Draft','Copy inbound'],
        [async()=>{await click('Delete outbound');await select('Local outbound delete target','ob-a','outbounds');await click('Review outbound deletion');},'Confirm deletion to local Draft','Delete outbound']];
      const baseline=Object.fromEntries(['inbounds','outbounds','core','raw_patch'].map(g=>[g,area(g).props.value]));
      const reset=async()=>{await edit('inbounds',baseline.inbounds);await edit('outbounds',baseline.outbounds);};
      const submit=async(label,dialog)=>act(async()=>dlg(dialog)[0].findAllByType('button').find(e=>e.children.join('')===label).props.onClick());
      const start=calls.length;
      await others[4][0]();await open();await click('Cancel inbound deletion');assert.equal(dlg(others[4][2]).length,1);await click('Cancel REALITY edit');
      for(const [openOther,label,dialog] of originals) {
        await open();await openOther();await submit(label,dialog);assert.equal(deletion().length,0,label);
        await reset();await openOther();await open();await remove();assert.equal(dlg(dialog).length,0,dialog);
        assert.deepEqual(parse(area('inbounds').props.value),parse(baseline.inbounds).filter(r=>r.id!=='ib-a'));
        for(const g of ['outbounds','core','raw_patch'])assert.equal(area(g).props.value,baseline[g]);
        await reset();
      }
      assert.equal(calls.length,start,'all related old/new Submit including no-op are HTTP-free');
      for(const [kind,label,requests] of [['pair','Generate REALITY key pair',pairRequests],['short','Generate and add one server ShortID',shortIDRequests]]) {
        await others[4][0]();if(kind==='pair')deferPair=true;else deferShortID=true;
        await act(async()=>{button(label).props.onClick();});const request=requests.at(-1);
        await open();await remove();const local=area('inbounds').props.value;
        assert.equal(request.signal.aborted,true);await act(async()=>request.resolve());assert.equal(area('inbounds').props.value,local);
        assert.equal(dlg('Edit inbound REALITY fields').length,0);assert.doesNotMatch(local,/late-private|fedcba9876543210/);
        if(kind==='pair')deferPair=false;else deferShortID=false;await reset();
      }
      await click('Validate saved Draft');await click('Compile saved Draft');await click('Compare saved Draft with last confirmed applied revision');
      await open();await remove();assert.doesNotMatch(markup(),/Final JSON preview|Model validation failed/);
      const local=area('inbounds').props.value;failSave=true;await click('Save Draft');
      assert.equal(area('inbounds').props.value,local);assert.deepEqual(parse(stringify(stored.document.inbounds)),parse(baseline.inbounds));assert.match(markup(),/INTERNAL_ERROR/);assert.match(markup(),/req-failure/);failSave=false;
      await click('Save Draft');assert.deepEqual(stored.document.inbounds,parse(local));assert.deepEqual(Object.keys(parse(calls.filter(([,o])=>o.method==='PATCH').at(-1)[1].body)),['inbounds']);
      const remaining=async()=>{await click('Delete inbound');await select('Local inbound delete target','hy');await click('Review inbound deletion');};
      for(const g of ['inbounds','outbounds']){await remaining();await edit(g,area(g).props.value);assert.equal(deletion().length,0);}
      await remaining();for(const g of ['core','raw_patch'])await edit(g,area(g).props.value);assert.equal(deletion().length,1);await click('Cancel inbound deletion');
      for(const label of ['Save Draft','Reload saved Draft','Validate saved Draft','Compile saved Draft']){await remaining();await click(label);assert.equal(deletion().length,0);}
      deferCompile=true;await remaining();await act(async()=>{button('Compile saved Draft').props.onClick();});assert.equal(deletion().length,0);assert.equal(button('Delete inbound').props.disabled,true);await act(async()=>finishCompile());deferCompile=false;
      await click('Load revision history');await basicChange('Historical revision','original-history');await click('Restore selected Document');await remaining();await click('Confirm restore');assert.equal(deletion().length,0);
      await remaining();nodes.push({...nodes[0],id:'second-node'});await act(async()=>navigate('/nodes/second-node/xray'));assert.equal(deletion().length,0);
      await act(async()=>navigate(`/nodes/${encodeURIComponent(nodeId)}/xray`));await remaining();await act(async()=>swapClient(Object.create(restApiClient)));assert.equal(deletion().length,0);
      assert.equal(stringify(runtime),runtimeBefore);
      console.log('Inbound deletion Page: PASS (HTTP simulated, '+originals.length+' reciprocal Submit/no-op entries, two generation guards, original Save/failure/text/Node/API/pending/reload/restore)');
    } else if (process.env.XUI_OUTBOUND_COMBINATION_ONLY === '1') {
      const combination=()=>dlg('Edit outbound basic fields');
      const open=existing('Existing local basic outbound','Edit outbound basic fields','ou','outbounds');
      const changeCombination=async(label,value)=>act(async()=>combination()[0].find(e=>['select','input'].includes(e.type)&&e.props['aria-label']===label).props.onChange({target:{value}}));
      const set=kind=>changeCombination('Outbound transport',kind);
      const submitNew=()=>click('Submit outbound basic to local Draft');
      const originals=[[existing('Existing local VLESS RAW outbound','Edit outbound VLESS RAW fields','oraw','outbounds'),'Submit VLESS RAW to local Draft','Edit outbound VLESS RAW fields'],[existing('Existing local RAW inbound','Edit inbound RAW fields','real'),'Submit inbound RAW to local Draft','Edit inbound RAW fields'],[existing('Existing local VLESS XHTTP outbound','Edit outbound VLESS XHTTP fields','or','outbounds'),'Submit VLESS XHTTP to local Draft','Edit outbound VLESS XHTTP fields'],[existing('Existing local VLESS REALITY outbound','Edit outbound VLESS REALITY fields','or','outbounds'),'Submit VLESS REALITY to local Draft','Edit outbound VLESS REALITY fields'],[existing('Existing local VLESS TLS outbound','Edit outbound VLESS TLS fields','ou','outbounds'),'Submit VLESS TLS to local Draft','Edit outbound VLESS TLS fields'],[existing('Existing local VLESS WebSocket or gRPC outbound','Edit outbound VLESS transport fields','ou','outbounds'),'Submit VLESS transport to local Draft','Edit outbound VLESS transport fields'],[existing('Existing local VLESS upstream outbound','Edit outbound VLESS upstream fields','ou','outbounds'),'Submit VLESS upstream to local Draft','Edit outbound VLESS upstream fields'],[()=>openBasic(0),'Submit to local Draft','Edit inbound basic fields'],...others.filter(([,label])=>label!=='Submit outbound basic to local Draft'),
        [existing('Existing local FinalMask outbound','Edit outbound FinalMask fields','ov','outbounds'),'Submit VLESS FinalMask to local Draft','Edit outbound VLESS FinalMask fields'],
        [async()=>{await click('Copy outbound');await select('Local outbound copy source','ob-a','outbounds');await basicChange('Copied outbound tag','copy-out');},'Copy outbound to local Draft','Copy outbound'],
        [async()=>{await click('Copy inbound');await select('Local inbound copy source','ib-a');await basicChange('Copied inbound tag','copy-in');await basicChange('Copied inbound port','8443');},'Copy inbound to local Draft','Copy inbound'],
        [async()=>{await click('Delete outbound');await select('Local outbound delete target','ob-a','outbounds');await click('Review outbound deletion');},'Confirm deletion to local Draft','Delete outbound']];
      const baseline=Object.fromEntries(['inbounds','outbounds','core','raw_patch'].map(g=>[g,area(g).props.value]));
      const start=calls.length;
      await open();await set('xhttp');await click('Cancel outbound basic edit');assert.equal(area('outbounds').props.value,baseline.outbounds);
      for(const [openOther,label,dialog] of originals) {
        await open();await set('xhttp');await openOther();await act(async()=>{const submit=dlg(dialog)[0].findAllByType('button').find(e=>e.children.join('')===label);assert.ok(submit,label);submit.props.onClick();});assert.equal(combination().length,0,label);
        await edit('inbounds',baseline.inbounds);await edit('outbounds',baseline.outbounds);
        await openOther();await open();await set('xhttp');await set('grpc');await submitNew();assert.equal(dlg(dialog).length,0,dialog);assert.equal(area('outbounds').props.value,baseline.outbounds);
      }
      assert.equal(calls.length,start);
      for(const [kind,label,requests] of [['pair','Generate REALITY key pair',pairRequests],['short','Generate and add one server ShortID',shortIDRequests]]) {
        await others[4][0]();if(kind==='pair')deferPair=true;else deferShortID=true;
        await act(async()=>{button(label).props.onClick();});const request=requests.at(-1);
        await open();await set('xhttp');await submitNew();assert.equal(request.signal.aborted,true);await act(async()=>request.resolve());assert.equal(area('inbounds').props.value,baseline.inbounds);assert.equal(dlg('Edit inbound REALITY fields').length,0);
        if(kind==='pair')deferPair=false;else deferShortID=false;
        await edit('outbounds',baseline.outbounds);
      }
      await click('Compile saved Draft');await open();await set('xhttp');await changeCombination('Outbound security','reality');await changeCombination('tag action','set');await changeCombination('tag value','ordinary-new');await submitNew();assert.doesNotMatch(markup(),/Final JSON preview/);
      const local=area('outbounds').props.value;for(const g of ['inbounds','core','raw_patch'])assert.equal(area(g).props.value,baseline[g]);
      failSave=true;await click('Save Draft');assert.equal(area('outbounds').props.value,local);assert.match(markup(),/INTERNAL_ERROR/);failSave=false;await click('Save Draft');assert.deepEqual(Object.keys(parse(calls.filter(([,o])=>o.method==='PATCH').at(-1)[1].body)),['outbounds']);
      for(const g of ['inbounds','outbounds']){await open();await edit(g,area(g).props.value);assert.equal(combination().length,0);}
      await open();for(const g of ['core','raw_patch'])await edit(g,area(g).props.value);assert.equal(combination().length,1);await click('Cancel outbound basic edit');
      for(const label of ['Save Draft','Reload saved Draft','Validate saved Draft','Compile saved Draft']){await open();await click(label);assert.equal(combination().length,0);}
      await click('Load revision history');await basicChange('Historical revision','original-history');await click('Restore selected Document');await open();await click('Confirm restore');assert.equal(combination().length,0);
      deferCompile=true;await open();await act(async()=>{button('Compile saved Draft').props.onClick();});assert.equal(combination().length,0);assert.equal(button('Edit outbound basic fields').props.disabled,true);await act(async()=>finishCompile());deferCompile=false;
      await open();nodes.push({...nodes[0],id:'second-node'});await act(async()=>navigate('/nodes/second-node/xray'));assert.equal(combination().length,0);
      await act(async()=>navigate(`/nodes/${encodeURIComponent(nodeId)}/xray`));await open();await act(async()=>swapClient(Object.create(restApiClient)));assert.equal(combination().length,0);
      assert.equal(stringify(runtime),runtimeBefore);
      console.log('Outbound combinations Page: PASS (HTTP simulated, '+originals.length+' reciprocal Submit/no-op entries, actual changes cancel both REALITY guards, local/Save failure/text/pending/reload/restore/Node/API)');
    } else if (process.env.XUI_VLESS_XHTTP_ONLY === '1') {
      const upstream=()=>dlg('Edit outbound VLESS XHTTP fields');
      const open=existing('Existing local VLESS XHTTP outbound','Edit outbound VLESS XHTTP fields','or','outbounds');
      const changeUpstream=async(label,value)=>act(async()=>upstream()[0].find(e=>['select','input'].includes(e.type)&&e.props['aria-label']===label).props.onChange({target:{value}}));
      const set=async value=>{await changeUpstream('Host action','set');await changeUpstream('Host value',value);};
      const submitNew=()=>click('Submit VLESS XHTTP to local Draft');
      const originals=[[existing('Existing local VLESS REALITY outbound','Edit outbound VLESS REALITY fields','or','outbounds'),'Submit VLESS REALITY to local Draft','Edit outbound VLESS REALITY fields'],[existing('Existing local VLESS TLS outbound','Edit outbound VLESS TLS fields','ou','outbounds'),'Submit VLESS TLS to local Draft','Edit outbound VLESS TLS fields'],[existing('Existing local VLESS WebSocket or gRPC outbound','Edit outbound VLESS transport fields','ou','outbounds'),'Submit VLESS transport to local Draft','Edit outbound VLESS transport fields'],[existing('Existing local VLESS upstream outbound','Edit outbound VLESS upstream fields','ou','outbounds'),'Submit VLESS upstream to local Draft','Edit outbound VLESS upstream fields'],[()=>openBasic(0),'Submit to local Draft','Edit inbound basic fields'],...others,
        [existing('Existing local FinalMask outbound','Edit outbound FinalMask fields','ov','outbounds'),'Submit VLESS FinalMask to local Draft','Edit outbound VLESS FinalMask fields'],
        [async()=>{await click('Copy outbound');await select('Local outbound copy source','ob-a','outbounds');await basicChange('Copied outbound tag','copy-out');},'Copy outbound to local Draft','Copy outbound'],
        [async()=>{await click('Copy inbound');await select('Local inbound copy source','ib-a');await basicChange('Copied inbound tag','copy-in');await basicChange('Copied inbound port','8443');},'Copy inbound to local Draft','Copy inbound'],
        [async()=>{await click('Delete outbound');await select('Local outbound delete target','ob-a','outbounds');await click('Review outbound deletion');},'Confirm deletion to local Draft','Delete outbound']];
      assert.equal(originals.length,28);
      const baseline=Object.fromEntries(['inbounds','outbounds','core','raw_patch'].map(g=>[g,area(g).props.value]));
      const start=calls.length;
      await open();await set('cancel');await click('Cancel VLESS XHTTP edit');assert.equal(area('outbounds').props.value,baseline.outbounds);
      for(const [openOther,label,dialog] of originals) {
        await open();await set('stale');await openOther();await act(async()=>dlg(dialog)[0].findAllByType('button').find(e=>e.children.join('')===label).props.onClick());assert.equal(upstream().length,0,label);
        await edit('inbounds',baseline.inbounds);await edit('outbounds',baseline.outbounds);
        await openOther();await open();await submitNew();assert.equal(dlg(dialog).length,0,dialog);assert.equal(area('outbounds').props.value,baseline.outbounds);
      }
      assert.equal(calls.length,start);
      for(const [kind,label,requests] of [['pair','Generate REALITY key pair',pairRequests],['short','Generate and add one server ShortID',shortIDRequests]]) {
        await others[4][0]();if(kind==='pair')deferPair=true;else deferShortID=true;
        await act(async()=>{button(label).props.onClick();});const request=requests.at(-1);
        await open();await submitNew();assert.equal(request.signal.aborted,true);await act(async()=>request.resolve());assert.equal(area('inbounds').props.value,baseline.inbounds);assert.equal(dlg('Edit inbound REALITY fields').length,0);
        if(kind==='pair')deferPair=false;else deferShortID=false;
      }
      await click('Compile saved Draft');await open();await set('authored');await submitNew();assert.doesNotMatch(markup(),/Final JSON preview/);
      const local=area('outbounds').props.value;for(const g of ['inbounds','core','raw_patch'])assert.equal(area(g).props.value,baseline[g]);
      failSave=true;await click('Save Draft');assert.equal(area('outbounds').props.value,local);assert.match(markup(),/INTERNAL_ERROR/);failSave=false;await click('Save Draft');assert.deepEqual(Object.keys(parse(calls.filter(([,o])=>o.method==='PATCH').at(-1)[1].body)),['outbounds']);
      for(const g of ['inbounds','outbounds']){await open();await edit(g,area(g).props.value);assert.equal(upstream().length,0);}
      await open();for(const g of ['core','raw_patch'])await edit(g,area(g).props.value);assert.equal(upstream().length,1);await click('Cancel VLESS XHTTP edit');
      for(const label of ['Save Draft','Reload saved Draft','Validate saved Draft','Compile saved Draft']){await open();await click(label);assert.equal(upstream().length,0);}
      await click('Load revision history');await basicChange('Historical revision','original-history');await click('Restore selected Document');await open();await click('Confirm restore');assert.equal(upstream().length,0);
      deferCompile=true;await open();await act(async()=>{button('Compile saved Draft').props.onClick();});assert.equal(upstream().length,0);assert.equal(button('Edit outbound VLESS XHTTP fields').props.disabled,true);await act(async()=>finishCompile());deferCompile=false;
      await open();nodes.push({...nodes[0],id:'second-node'});await act(async()=>navigate('/nodes/second-node/xray'));assert.equal(upstream().length,0);
      await act(async()=>navigate(`/nodes/${encodeURIComponent(nodeId)}/xray`));await open();await act(async()=>swapClient(Object.create(restApiClient)));assert.equal(upstream().length,0);
      assert.equal(stringify(runtime),runtimeBefore);
      console.log('VLESS XHTTP Page: PASS (HTTP simulated, 28 existing reciprocal Submit/no-op entries, both generation guards, original local/Save failure, text/pending/reload/restore/Node/API)');
    } else if (process.env.XUI_VLESS_REALITY_ONLY === '1') {
      const upstream=()=>dlg('Edit outbound VLESS REALITY fields');
      const open=existing('Existing local VLESS REALITY outbound','Edit outbound VLESS REALITY fields','or','outbounds');
      const changeUpstream=async(label,value)=>act(async()=>upstream()[0].find(e=>['select','input'].includes(e.type)&&e.props['aria-label']===label).props.onChange({target:{value}}));
      const set=async value=>{await changeUpstream('ServerName action','set');await changeUpstream('ServerName value',value);};
      const submitNew=()=>click('Submit VLESS REALITY to local Draft');
      const originals=[[existing('Existing local VLESS TLS outbound','Edit outbound VLESS TLS fields','ou','outbounds'),'Submit VLESS TLS to local Draft','Edit outbound VLESS TLS fields'],[existing('Existing local VLESS WebSocket or gRPC outbound','Edit outbound VLESS transport fields','ou','outbounds'),'Submit VLESS transport to local Draft','Edit outbound VLESS transport fields'],[existing('Existing local VLESS upstream outbound','Edit outbound VLESS upstream fields','ou','outbounds'),'Submit VLESS upstream to local Draft','Edit outbound VLESS upstream fields'],[()=>openBasic(0),'Submit to local Draft','Edit inbound basic fields'],...others,
        [existing('Existing local FinalMask outbound','Edit outbound FinalMask fields','ov','outbounds'),'Submit VLESS FinalMask to local Draft','Edit outbound VLESS FinalMask fields'],
        [async()=>{await click('Copy outbound');await select('Local outbound copy source','ob-a','outbounds');await basicChange('Copied outbound tag','copy-out');},'Copy outbound to local Draft','Copy outbound'],
        [async()=>{await click('Copy inbound');await select('Local inbound copy source','ib-a');await basicChange('Copied inbound tag','copy-in');await basicChange('Copied inbound port','8443');},'Copy inbound to local Draft','Copy inbound'],
        [async()=>{await click('Delete outbound');await select('Local outbound delete target','ob-a','outbounds');await click('Review outbound deletion');},'Confirm deletion to local Draft','Delete outbound']];
      assert.equal(originals.length,27);
      const baseline=Object.fromEntries(['inbounds','outbounds','core','raw_patch'].map(g=>[g,area(g).props.value]));
      const start=calls.length;
      await open();await set('cancel');await click('Cancel VLESS REALITY edit');assert.equal(area('outbounds').props.value,baseline.outbounds);
      for(const [openOther,label,dialog] of originals) {
        await open();await set('stale');await openOther();await act(async()=>dlg(dialog)[0].findAllByType('button').find(e=>e.children.join('')===label).props.onClick());assert.equal(upstream().length,0,label);
        await edit('inbounds',baseline.inbounds);await edit('outbounds',baseline.outbounds);
        await openOther();await open();await submitNew();assert.equal(dlg(dialog).length,0,dialog);assert.equal(area('outbounds').props.value,baseline.outbounds);
      }
      assert.equal(calls.length,start);
      for(const [kind,label,requests] of [['pair','Generate REALITY key pair',pairRequests],['short','Generate and add one server ShortID',shortIDRequests]]) {
        await others[4][0]();if(kind==='pair')deferPair=true;else deferShortID=true;
        await act(async()=>{button(label).props.onClick();});const request=requests.at(-1);
        await open();await submitNew();assert.equal(request.signal.aborted,true);await act(async()=>request.resolve());assert.equal(area('inbounds').props.value,baseline.inbounds);assert.equal(dlg('Edit inbound REALITY fields').length,0);
        if(kind==='pair')deferPair=false;else deferShortID=false;
      }
      await click('Compile saved Draft');await open();await set('authored');await submitNew();assert.doesNotMatch(markup(),/Final JSON preview/);
      const local=area('outbounds').props.value;for(const g of ['inbounds','core','raw_patch'])assert.equal(area(g).props.value,baseline[g]);
      failSave=true;await click('Save Draft');assert.equal(area('outbounds').props.value,local);assert.match(markup(),/INTERNAL_ERROR/);failSave=false;await click('Save Draft');assert.deepEqual(Object.keys(parse(calls.filter(([,o])=>o.method==='PATCH').at(-1)[1].body)),['outbounds']);
      for(const g of ['inbounds','outbounds']){await open();await edit(g,area(g).props.value);assert.equal(upstream().length,0);}
      await open();for(const g of ['core','raw_patch'])await edit(g,area(g).props.value);assert.equal(upstream().length,1);await click('Cancel VLESS REALITY edit');
      for(const label of ['Save Draft','Reload saved Draft','Validate saved Draft','Compile saved Draft']){await open();await click(label);assert.equal(upstream().length,0);}
      await click('Load revision history');await basicChange('Historical revision','original-history');await click('Restore selected Document');await open();await click('Confirm restore');assert.equal(upstream().length,0);
      deferCompile=true;await open();await act(async()=>{button('Compile saved Draft').props.onClick();});assert.equal(upstream().length,0);assert.equal(button('Edit outbound VLESS REALITY fields').props.disabled,true);await act(async()=>finishCompile());deferCompile=false;
      await open();nodes.push({...nodes[0],id:'second-node'});await act(async()=>navigate('/nodes/second-node/xray'));assert.equal(upstream().length,0);
      await act(async()=>navigate(`/nodes/${encodeURIComponent(nodeId)}/xray`));await open();await act(async()=>swapClient(Object.create(restApiClient)));assert.equal(upstream().length,0);
      assert.equal(stringify(runtime),runtimeBefore);
      console.log('VLESS REALITY Page: PASS (HTTP simulated, 27 existing reciprocal Submit/no-op entries, both generation guards, original local/Save failure, text/pending/reload/restore/Node/API)');
    } else if (process.env.XUI_VLESS_TLS_ONLY === '1') {
      const upstream=()=>dlg('Edit outbound VLESS TLS fields');
      const open=existing('Existing local VLESS TLS outbound','Edit outbound VLESS TLS fields','ou','outbounds');
      const changeUpstream=async(label,value)=>act(async()=>upstream()[0].find(e=>['select','input'].includes(e.type)&&e.props['aria-label']===label).props.onChange({target:{value}}));
      const set=async value=>{await changeUpstream('ServerName action','set');await changeUpstream('ServerName value',value);};
      const submitNew=()=>click('Submit VLESS TLS to local Draft');
      const originals=[[existing('Existing local VLESS WebSocket or gRPC outbound','Edit outbound VLESS transport fields','ou','outbounds'),'Submit VLESS transport to local Draft','Edit outbound VLESS transport fields'],[existing('Existing local VLESS upstream outbound','Edit outbound VLESS upstream fields','ou','outbounds'),'Submit VLESS upstream to local Draft','Edit outbound VLESS upstream fields'],[()=>openBasic(0),'Submit to local Draft','Edit inbound basic fields'],...others,
        [existing('Existing local FinalMask outbound','Edit outbound FinalMask fields','ov','outbounds'),'Submit VLESS FinalMask to local Draft','Edit outbound VLESS FinalMask fields'],
        [async()=>{await click('Copy outbound');await select('Local outbound copy source','ob-a','outbounds');await basicChange('Copied outbound tag','copy-out');},'Copy outbound to local Draft','Copy outbound'],
        [async()=>{await click('Copy inbound');await select('Local inbound copy source','ib-a');await basicChange('Copied inbound tag','copy-in');await basicChange('Copied inbound port','8443');},'Copy inbound to local Draft','Copy inbound'],
        [async()=>{await click('Delete outbound');await select('Local outbound delete target','ob-a','outbounds');await click('Review outbound deletion');},'Confirm deletion to local Draft','Delete outbound']];
      assert.equal(originals.length,26);
      const baseline=Object.fromEntries(['inbounds','outbounds','core','raw_patch'].map(g=>[g,area(g).props.value]));
      const start=calls.length;
      await open();await set('cancel');await click('Cancel VLESS TLS edit');assert.equal(area('outbounds').props.value,baseline.outbounds);
      for(const [openOther,label,dialog] of originals) {
        await open();await set('stale');await openOther();await act(async()=>dlg(dialog)[0].findAllByType('button').find(e=>e.children.join('')===label).props.onClick());assert.equal(upstream().length,0,label);
        await edit('inbounds',baseline.inbounds);await edit('outbounds',baseline.outbounds);
        await openOther();await open();await submitNew();assert.equal(dlg(dialog).length,0,dialog);assert.equal(area('outbounds').props.value,baseline.outbounds);
      }
      assert.equal(calls.length,start);
      for(const [kind,label,requests] of [['pair','Generate REALITY key pair',pairRequests],['short','Generate and add one server ShortID',shortIDRequests]]) {
        await others[4][0]();if(kind==='pair')deferPair=true;else deferShortID=true;
        await act(async()=>{button(label).props.onClick();});const request=requests.at(-1);
        await open();await submitNew();assert.equal(request.signal.aborted,true);await act(async()=>request.resolve());assert.equal(area('inbounds').props.value,baseline.inbounds);assert.equal(dlg('Edit inbound REALITY fields').length,0);
        if(kind==='pair')deferPair=false;else deferShortID=false;
      }
      await click('Compile saved Draft');await open();await set('authored');await submitNew();assert.doesNotMatch(markup(),/Final JSON preview/);
      const local=area('outbounds').props.value;for(const g of ['inbounds','core','raw_patch'])assert.equal(area(g).props.value,baseline[g]);
      failSave=true;await click('Save Draft');assert.equal(area('outbounds').props.value,local);assert.match(markup(),/INTERNAL_ERROR/);failSave=false;await click('Save Draft');assert.deepEqual(Object.keys(parse(calls.filter(([,o])=>o.method==='PATCH').at(-1)[1].body)),['outbounds']);
      for(const g of ['inbounds','outbounds']){await open();await edit(g,area(g).props.value);assert.equal(upstream().length,0);}
      await open();for(const g of ['core','raw_patch'])await edit(g,area(g).props.value);assert.equal(upstream().length,1);await click('Cancel VLESS TLS edit');
      for(const label of ['Save Draft','Reload saved Draft','Validate saved Draft','Compile saved Draft']){await open();await click(label);assert.equal(upstream().length,0);}
      await click('Load revision history');await basicChange('Historical revision','original-history');await click('Restore selected Document');await open();await click('Confirm restore');assert.equal(upstream().length,0);
      deferCompile=true;await open();await act(async()=>{button('Compile saved Draft').props.onClick();});assert.equal(upstream().length,0);assert.equal(button('Edit outbound VLESS TLS fields').props.disabled,true);await act(async()=>finishCompile());deferCompile=false;
      await open();nodes.push({...nodes[0],id:'second-node'});await act(async()=>navigate('/nodes/second-node/xray'));assert.equal(upstream().length,0);
      await act(async()=>navigate(`/nodes/${encodeURIComponent(nodeId)}/xray`));await open();await act(async()=>swapClient(Object.create(restApiClient)));assert.equal(upstream().length,0);
      assert.equal(stringify(runtime),runtimeBefore);
      console.log('VLESS TLS Page: PASS (HTTP simulated, 26 existing reciprocal Submit/no-op entries, both generation guards, original local/Save failure, text/pending/reload/restore/Node/API)');
    } else if (process.env.XUI_VLESS_TRANSPORT_ONLY === '1') {
      const upstream=()=>dlg('Edit outbound VLESS transport fields');
      const open=existing('Existing local VLESS WebSocket or gRPC outbound','Edit outbound VLESS transport fields','ou','outbounds');
      const changeUpstream=async(label,value)=>act(async()=>upstream()[0].find(e=>['select','input'].includes(e.type)&&e.props['aria-label']===label).props.onChange({target:{value}}));
      const set=async value=>{await changeUpstream('ServiceName action','set');await changeUpstream('ServiceName value',value);};
      const submitNew=()=>click('Submit VLESS transport to local Draft');
      const originals=[[existing('Existing local VLESS upstream outbound','Edit outbound VLESS upstream fields','ou','outbounds'),'Submit VLESS upstream to local Draft','Edit outbound VLESS upstream fields'],[()=>openBasic(0),'Submit to local Draft','Edit inbound basic fields'],...others,
        [existing('Existing local FinalMask outbound','Edit outbound FinalMask fields','ov','outbounds'),'Submit VLESS FinalMask to local Draft','Edit outbound VLESS FinalMask fields'],
        [async()=>{await click('Copy outbound');await select('Local outbound copy source','ob-a','outbounds');await basicChange('Copied outbound tag','copy-out');},'Copy outbound to local Draft','Copy outbound'],
        [async()=>{await click('Copy inbound');await select('Local inbound copy source','ib-a');await basicChange('Copied inbound tag','copy-in');await basicChange('Copied inbound port','8443');},'Copy inbound to local Draft','Copy inbound'],
        [async()=>{await click('Delete outbound');await select('Local outbound delete target','ob-a','outbounds');await click('Review outbound deletion');},'Confirm deletion to local Draft','Delete outbound']];
      assert.equal(originals.length,25);
      const baseline=Object.fromEntries(['inbounds','outbounds','core','raw_patch'].map(g=>[g,area(g).props.value]));
      const start=calls.length;
      await open();await set('cancel');await click('Cancel VLESS transport edit');assert.equal(area('outbounds').props.value,baseline.outbounds);
      for(const [openOther,label,dialog] of originals) {
        await open();await set('stale');await openOther();await act(async()=>dlg(dialog)[0].findAllByType('button').find(e=>e.children.join('')===label).props.onClick());assert.equal(upstream().length,0,label);
        await edit('inbounds',baseline.inbounds);await edit('outbounds',baseline.outbounds);
        await openOther();await open();await submitNew();assert.equal(dlg(dialog).length,0,dialog);assert.equal(area('outbounds').props.value,baseline.outbounds);
      }
      assert.equal(calls.length,start);
      for(const [kind,label,requests] of [['pair','Generate REALITY key pair',pairRequests],['short','Generate and add one server ShortID',shortIDRequests]]) {
        await others[4][0]();if(kind==='pair')deferPair=true;else deferShortID=true;
        await act(async()=>{button(label).props.onClick();});const request=requests.at(-1);
        await open();await submitNew();assert.equal(request.signal.aborted,true);await act(async()=>request.resolve());assert.equal(area('inbounds').props.value,baseline.inbounds);assert.equal(dlg('Edit inbound REALITY fields').length,0);
        if(kind==='pair')deferPair=false;else deferShortID=false;
      }
      await click('Compile saved Draft');await open();await set('authored');await submitNew();assert.doesNotMatch(markup(),/Final JSON preview/);
      const local=area('outbounds').props.value;for(const g of ['inbounds','core','raw_patch'])assert.equal(area(g).props.value,baseline[g]);
      failSave=true;await click('Save Draft');assert.equal(area('outbounds').props.value,local);assert.match(markup(),/INTERNAL_ERROR/);failSave=false;await click('Save Draft');assert.deepEqual(Object.keys(parse(calls.filter(([,o])=>o.method==='PATCH').at(-1)[1].body)),['outbounds']);
      for(const g of ['inbounds','outbounds']){await open();await edit(g,area(g).props.value);assert.equal(upstream().length,0);}
      await open();for(const g of ['core','raw_patch'])await edit(g,area(g).props.value);assert.equal(upstream().length,1);await click('Cancel VLESS transport edit');
      for(const label of ['Save Draft','Reload saved Draft','Validate saved Draft','Compile saved Draft']){await open();await click(label);assert.equal(upstream().length,0);}
      await click('Load revision history');await basicChange('Historical revision','original-history');await click('Restore selected Document');await open();await click('Confirm restore');assert.equal(upstream().length,0);
      deferCompile=true;await open();await act(async()=>{button('Compile saved Draft').props.onClick();});assert.equal(upstream().length,0);assert.equal(button('Edit outbound VLESS transport fields').props.disabled,true);await act(async()=>finishCompile());deferCompile=false;
      await open();nodes.push({...nodes[0],id:'second-node'});await act(async()=>navigate('/nodes/second-node/xray'));assert.equal(upstream().length,0);
      await act(async()=>navigate(`/nodes/${encodeURIComponent(nodeId)}/xray`));await open();await act(async()=>swapClient(Object.create(restApiClient)));assert.equal(upstream().length,0);
      assert.equal(stringify(runtime),runtimeBefore);
      console.log('VLESS transport Page: PASS (HTTP simulated, 25 existing reciprocal Submit/no-op entries, both generation guards, original local/Save failure, text/pending/reload/restore/Node/API)');
    } else if (process.env.XUI_VLESS_FINALMASK_ONLY === '1') {
      const upstream=()=>dlg('Edit outbound VLESS FinalMask fields');
      const open=existing('Existing local FinalMask outbound','Edit outbound FinalMask fields','ou','outbounds');
      const changeUpstream=async(label,value)=>act(async()=>upstream()[0].find(e=>['select','input','textarea'].includes(e.type)&&e.props['aria-label']===label).props.onChange({target:{value}}));
      const set=async value=>{await changeUpstream('final_mask action','use');await changeUpstream('quicParams action','use');await changeUpstream('congestion action','set');await changeUpstream('congestion value',value);};
      const submitNew=()=>click('Submit VLESS FinalMask to local Draft');
      const originals=[[existing('Existing local VLESS RAW outbound','Edit outbound VLESS RAW fields','oraw','outbounds'),'Submit VLESS RAW to local Draft','Edit outbound VLESS RAW fields'],[existing('Existing local RAW inbound','Edit inbound RAW fields','real'),'Submit inbound RAW to local Draft','Edit inbound RAW fields'],[existing('Existing local VLESS XHTTP outbound','Edit outbound VLESS XHTTP fields','or','outbounds'),'Submit VLESS XHTTP to local Draft','Edit outbound VLESS XHTTP fields'],[existing('Existing local VLESS REALITY outbound','Edit outbound VLESS REALITY fields','or','outbounds'),'Submit VLESS REALITY to local Draft','Edit outbound VLESS REALITY fields'],[existing('Existing local VLESS TLS outbound','Edit outbound VLESS TLS fields','ou','outbounds'),'Submit VLESS TLS to local Draft','Edit outbound VLESS TLS fields'],[existing('Existing local VLESS WebSocket or gRPC outbound','Edit outbound VLESS transport fields','ou','outbounds'),'Submit VLESS transport to local Draft','Edit outbound VLESS transport fields'],[existing('Existing local VLESS upstream outbound','Edit outbound VLESS upstream fields','ou','outbounds'),'Submit VLESS upstream to local Draft','Edit outbound VLESS upstream fields'],[()=>openBasic(0),'Submit to local Draft','Edit inbound basic fields'],...others,
        [existing('Existing local FinalMask outbound','Edit outbound FinalMask fields','ov','outbounds'),'Submit VLESS FinalMask to local Draft','Edit outbound VLESS FinalMask fields'],
        [async()=>{await click('Copy outbound');await select('Local outbound copy source','ob-a','outbounds');await basicChange('Copied outbound tag','copy-out');},'Copy outbound to local Draft','Copy outbound'],
        [async()=>{await click('Copy inbound');await select('Local inbound copy source','ib-a');await basicChange('Copied inbound tag','copy-in');await basicChange('Copied inbound port','8443');},'Copy inbound to local Draft','Copy inbound'],
        [async()=>{await click('Delete outbound');await select('Local outbound delete target','ob-a','outbounds');await click('Review outbound deletion');},'Confirm deletion to local Draft','Delete outbound']];
      assert.equal(originals.length,31);
      const baseline=Object.fromEntries(['inbounds','outbounds','core','raw_patch'].map(g=>[g,area(g).props.value]));
      const start=calls.length;
      await open();await set('cancel');await click('Cancel VLESS FinalMask edit');assert.equal(area('outbounds').props.value,baseline.outbounds);
      for(const [openOther,label,dialog] of originals) {
        await open();await set('stale');await openOther();await act(async()=>dlg(dialog)[0].findAllByType('button').find(e=>e.children.join('')===label).props.onClick());assert.equal(upstream().length,0,label);
        await edit('inbounds',baseline.inbounds);await edit('outbounds',baseline.outbounds);
        await openOther();await open();await submitNew();assert.equal(dlg(dialog).length,0,dialog);assert.equal(area('outbounds').props.value,baseline.outbounds);
      }
      assert.equal(calls.length,start);
      for(const [kind,label,requests] of [['pair','Generate REALITY key pair',pairRequests],['short','Generate and add one server ShortID',shortIDRequests]]) {
        await others[4][0]();if(kind==='pair')deferPair=true;else deferShortID=true;
        await act(async()=>{button(label).props.onClick();});const request=requests.at(-1);
        await open();await submitNew();assert.equal(request.signal.aborted,true);await act(async()=>request.resolve());assert.equal(area('inbounds').props.value,baseline.inbounds);assert.equal(dlg('Edit inbound REALITY fields').length,0);
        if(kind==='pair')deferPair=false;else deferShortID=false;
      }
      await click('Compile saved Draft');await open();await set('authored');await submitNew();assert.doesNotMatch(markup(),/Final JSON preview/);
      const local=area('outbounds').props.value;for(const g of ['inbounds','core','raw_patch'])assert.equal(area(g).props.value,baseline[g]);
      failSave=true;await click('Save Draft');assert.equal(area('outbounds').props.value,local);assert.match(markup(),/INTERNAL_ERROR/);failSave=false;await click('Save Draft');assert.deepEqual(Object.keys(parse(calls.filter(([,o])=>o.method==='PATCH').at(-1)[1].body)),['outbounds']);
      for(const g of ['inbounds','outbounds']){await open();await edit(g,area(g).props.value);assert.equal(upstream().length,0);}
      await open();for(const g of ['core','raw_patch'])await edit(g,area(g).props.value);assert.equal(upstream().length,1);await click('Cancel VLESS FinalMask edit');
      for(const label of ['Save Draft','Reload saved Draft','Validate saved Draft','Compile saved Draft']){await open();await click(label);assert.equal(upstream().length,0);}
      await click('Load revision history');await basicChange('Historical revision','original-history');await click('Restore selected Document');await open();await click('Confirm restore');assert.equal(upstream().length,0);
      deferCompile=true;await open();await act(async()=>{button('Compile saved Draft').props.onClick();});assert.equal(upstream().length,0);assert.equal(button('Edit outbound FinalMask fields').props.disabled,true);await act(async()=>finishCompile());deferCompile=false;
      await open();nodes.push({...nodes[0],id:'second-node'});await act(async()=>navigate('/nodes/second-node/xray'));assert.equal(upstream().length,0);
      await act(async()=>navigate(`/nodes/${encodeURIComponent(nodeId)}/xray`));await open();await act(async()=>swapClient(Object.create(restApiClient)));assert.equal(upstream().length,0);
      assert.equal(stringify(runtime),runtimeBefore);
      console.log('Ordinary VLESS FinalMask Page: PASS (HTTP simulated, 31 existing reciprocal Submit/no-op entries, both generation guards, original local/Save failure, text/pending/reload/restore/Node/API)');
    } else if (process.env.XUI_VLESS_UPSTREAM_ONLY === '1') {
      const upstream=()=>dlg('Edit outbound VLESS upstream fields');
      const open=existing('Existing local VLESS upstream outbound','Edit outbound VLESS upstream fields','ou','outbounds');
      const changeUpstream=async(label,value)=>act(async()=>upstream()[0].find(e=>['select','input'].includes(e.type)&&e.props['aria-label']===label).props.onChange({target:{value}}));
      const set=async value=>{await changeUpstream('address action','set');await changeUpstream('address value',value);};
      const submitNew=()=>click('Submit VLESS upstream to local Draft');
      const originals=[[()=>openBasic(0),'Submit to local Draft','Edit inbound basic fields'],...others,
        [existing('Existing local FinalMask outbound','Edit outbound FinalMask fields','ov','outbounds'),'Submit VLESS FinalMask to local Draft','Edit outbound VLESS FinalMask fields'],
        [async()=>{await click('Copy outbound');await select('Local outbound copy source','ob-a','outbounds');await basicChange('Copied outbound tag','copy-out');},'Copy outbound to local Draft','Copy outbound'],
        [async()=>{await click('Copy inbound');await select('Local inbound copy source','ib-a');await basicChange('Copied inbound tag','copy-in');await basicChange('Copied inbound port','8443');},'Copy inbound to local Draft','Copy inbound'],
        [async()=>{await click('Delete outbound');await select('Local outbound delete target','ob-a','outbounds');await click('Review outbound deletion');},'Confirm deletion to local Draft','Delete outbound']];
      assert.equal(originals.length,24);
      const baseline=Object.fromEntries(['inbounds','outbounds','core','raw_patch'].map(g=>[g,area(g).props.value]));
      const start=calls.length;
      await open();await set('cancel');await click('Cancel VLESS upstream edit');assert.equal(area('outbounds').props.value,baseline.outbounds);
      for(const [openOther,label,dialog] of originals) {
        await open();await set('stale');await openOther();await act(async()=>dlg(dialog)[0].findAllByType('button').find(e=>e.children.join('')===label).props.onClick());assert.equal(upstream().length,0,label);
        await edit('inbounds',baseline.inbounds);await edit('outbounds',baseline.outbounds);
        await openOther();await open();await submitNew();assert.equal(dlg(dialog).length,0,dialog);assert.equal(area('outbounds').props.value,baseline.outbounds);
      }
      assert.equal(calls.length,start);
      for(const [kind,label,requests] of [['pair','Generate REALITY key pair',pairRequests],['short','Generate and add one server ShortID',shortIDRequests]]) {
        await others[4][0]();if(kind==='pair')deferPair=true;else deferShortID=true;
        await act(async()=>{button(label).props.onClick();});const request=requests.at(-1);
        await open();await submitNew();assert.equal(request.signal.aborted,true);await act(async()=>request.resolve());assert.equal(area('inbounds').props.value,baseline.inbounds);assert.equal(dlg('Edit inbound REALITY fields').length,0);
        if(kind==='pair')deferPair=false;else deferShortID=false;
      }
      await click('Compile saved Draft');await open();await set('authored');await submitNew();assert.doesNotMatch(markup(),/Final JSON preview/);
      const local=area('outbounds').props.value;for(const g of ['inbounds','core','raw_patch'])assert.equal(area(g).props.value,baseline[g]);
      failSave=true;await click('Save Draft');assert.equal(area('outbounds').props.value,local);assert.match(markup(),/INTERNAL_ERROR/);failSave=false;await click('Save Draft');assert.deepEqual(Object.keys(parse(calls.filter(([,o])=>o.method==='PATCH').at(-1)[1].body)),['outbounds']);
      for(const g of ['inbounds','outbounds']){await open();await edit(g,area(g).props.value);assert.equal(upstream().length,0);}
      await open();for(const g of ['core','raw_patch'])await edit(g,area(g).props.value);assert.equal(upstream().length,1);await click('Cancel VLESS upstream edit');
      for(const label of ['Save Draft','Reload saved Draft','Validate saved Draft','Compile saved Draft']){await open();await click(label);assert.equal(upstream().length,0);}
      await click('Load revision history');await basicChange('Historical revision','original-history');await click('Restore selected Document');await open();await click('Confirm restore');assert.equal(upstream().length,0);
      deferCompile=true;await open();await act(async()=>{button('Compile saved Draft').props.onClick();});assert.equal(upstream().length,0);assert.equal(button('Edit outbound VLESS upstream fields').props.disabled,true);await act(async()=>finishCompile());deferCompile=false;
      await open();nodes.push({...nodes[0],id:'second-node'});await act(async()=>navigate('/nodes/second-node/xray'));assert.equal(upstream().length,0);
      await act(async()=>navigate(`/nodes/${encodeURIComponent(nodeId)}/xray`));await open();await act(async()=>swapClient(Object.create(restApiClient)));assert.equal(upstream().length,0);
      assert.equal(stringify(runtime),runtimeBefore);
      console.log('VLESS upstream Page: PASS (HTTP simulated, 24 existing reciprocal Submit/no-op entries, both generation guards, original local/Save failure, text/pending/reload/restore/Node/API)');
    } else if (process.env.XUI_OUTBOUND_DELETE_ONLY === '1') {
      const deletion=()=>dlg('Delete outbound');
      const openDelete=async()=>{await click('Delete outbound');await select('Local outbound delete target','oraw','outbounds');await click('Review outbound deletion');};
      const remove=()=>click('Confirm deletion to local Draft');
      const originals=[[()=>openBasic(0),'Submit to local Draft','Edit inbound basic fields'],...others,
        [existing('Existing local FinalMask outbound','Edit outbound FinalMask fields','ov','outbounds'),'Submit VLESS FinalMask to local Draft','Edit outbound VLESS FinalMask fields'],
        [async()=>{await click('Copy outbound');await select('Local outbound copy source','ob-a','outbounds');await basicChange('Copied outbound tag','copy-out');},'Copy outbound to local Draft','Copy outbound'],
        [async()=>{await click('Copy inbound');await select('Local inbound copy source','ib-a');await basicChange('Copied inbound tag','copy-in');await basicChange('Copied inbound port','8443');},'Copy inbound to local Draft','Copy inbound']];
      assert.equal(originals.length,23);
      const submit=async(label,dialog)=>act(async()=>dlg(dialog)[0].findAllByType('button').find(e=>e.children.join('')===label).props.onClick());
      const baseline=Object.fromEntries(['inbounds','outbounds','core','raw_patch'].map(g=>[g,area(g).props.value]));
      const startCalls=calls.length;
      const downloadSource={id:'delete-download-source',tag:'download-source',protocol:'vless',vless:{id:'upstream-account',
        transport:{Kind:'xhttp',XHTTP:{Mode:'packet-up'}},security:{Kind:'none'},
        download_settings:{address:'download.test',port:443,transport:{Kind:'xhttp',XHTTP:{}},security:{Kind:'none'},sockopt:{dialerProxy:'ordinary-raw'}}}};
      const retained={id:'delete-retained',tag:'retained-tag',protocol:'freedom',freedom:{user_level:0}};
      const downloadRows=[...parse(baseline.outbounds),retained,downloadSource];
      const referencedInbounds=parse(baseline.inbounds);referencedInbounds[0].default_outbound_id='oraw';
      await edit('inbounds',stringify(referencedInbounds,null,2));
      await edit('outbounds',stringify(downloadRows,null,2));
      await click('Delete outbound');await select('Local outbound delete target','oraw','outbounds');
      assert.equal(button('Review outbound deletion').props.disabled,true);
      assert.match(markup(),/inbounds\[0\]\.default_outbound_id/);
      assert.match(markup(),/outbounds\[.*\]\.vless\.download_settings\.sockopt\.dialerProxy/);
      assert.equal(button('Confirm deletion to local Draft'),undefined);
      const blockedText=area('outbounds').props.value;await click('Cancel outbound deletion');assert.equal(area('outbounds').props.value,blockedText);
      await openBasic(0);await basicChange('Inbound default outbound',String(downloadRows.findIndex(row=>row.id===retained.id)));await click('Submit to local Draft');
      referencedInbounds[0].default_outbound_id=retained.id;
      assert.deepEqual(parse(area('inbounds').props.value),referencedInbounds);
      await select('Existing local VLESS XHTTP outbound',downloadSource.id,'outbounds');await click('Edit outbound VLESS XHTTP fields');
      const downloadChange=async(label,value)=>act(async()=>dlg('Edit outbound VLESS XHTTP fields')[0].find(e=>e.props['aria-label']===label).props.onChange({target:{value}}));
      await downloadChange('download_settings action','use');
      const socketScope=()=>dlg('Edit outbound VLESS XHTTP fields')[0].find(e=>e.props['aria-label']==='Download Sockopt');
      const socketChange=async(label,value)=>act(async()=>socketScope().find(e=>e.props['aria-label']===label).props.onChange({target:{value}}));
      await socketChange('sockopt action','use');await socketChange('dialerProxy action','set');await socketChange('dialerProxy value',retained.tag);
      await click('Submit VLESS XHTTP to local Draft');
      const editedDownload=parse(stringify(downloadRows));editedDownload.at(-1).vless.download_settings.sockopt.dialerProxy=retained.tag;
      assert.deepEqual(parse(area('outbounds').props.value),editedDownload);
      await click('Delete outbound');assert.equal(basicControl('Local outbound delete target').props.value,'');
      await select('Local outbound delete target','oraw','outbounds');assert.equal(button('Review outbound deletion').props.disabled,false);
      await click('Review outbound deletion');await remove();
      assert.deepEqual(parse(area('outbounds').props.value),editedDownload.filter(row=>row.id!=='oraw'));
      for(const g of ['core','raw_patch'])assert.equal(area(g).props.value,baseline[g]);
      assert.deepEqual(parse(area('inbounds').props.value),referencedInbounds);
      assert.equal(calls.length,startCalls,'blocked deletion, explicit download edit and final single deletion are HTTP-free');
      await edit('inbounds',baseline.inbounds);await edit('outbounds',baseline.outbounds);
      await others[4][0]();await openDelete();await click('Cancel outbound deletion');assert.equal(dlg(others[4][2]).length,1);await click('Cancel REALITY edit');
      for(const [openOther,label,dialog] of originals) {
        await openDelete();await openOther();await submit(label,dialog);assert.equal(deletion().length,0,label);
        await edit('inbounds',baseline.inbounds);await edit('outbounds',baseline.outbounds);
        await openOther();await openDelete();await remove();assert.equal(dlg(dialog).length,0,dialog);
        assert.deepEqual(parse(area('outbounds').props.value),parse(baseline.outbounds).filter(row=>row.id!=='oraw'));
        for(const g of ['inbounds','core','raw_patch'])assert.equal(area(g).props.value,baseline[g]);
        await edit('outbounds',baseline.outbounds);
      }
      assert.equal(calls.length,startCalls,'Deletion and related local Submit/no-op stay HTTP-free');
      for(const [kind,label,requests] of [['pair','Generate REALITY key pair',pairRequests],['short','Generate and add one server ShortID',shortIDRequests]]) {
        await others[4][0]();if(kind==='pair')deferPair=true;else deferShortID=true;
        await act(async()=>{button(label).props.onClick();});const request=requests.at(-1);
        await openDelete();await remove();const local=area('outbounds').props.value;
        assert.equal(request.signal.aborted,true);await act(async()=>request.resolve());assert.equal(area('outbounds').props.value,local);assert.equal(dlg('Edit inbound REALITY fields').length,0);
        assert.doesNotMatch(area('inbounds').props.value,/late-private|fedcba9876543210/);if(kind==='pair')deferPair=false;else deferShortID=false;await edit('outbounds',baseline.outbounds);
      }
      await click('Validate saved Draft');await click('Compile saved Draft');await click('Compare saved Draft with last confirmed applied revision');
      await openDelete();await remove();assert.doesNotMatch(markup(),/Final JSON preview|Model validation failed/);
      const local=area('outbounds').props.value;failSave=true;await click('Save Draft');assert.equal(area('outbounds').props.value,local);assert.deepEqual(parse(stringify(stored.document.outbounds)),parse(baseline.outbounds));assert.match(markup(),/INTERNAL_ERROR/);assert.match(markup(),/req-failure/);failSave=false;
      await click('Save Draft');assert.deepEqual(stored.document.outbounds,parse(local));assert.deepEqual(Object.keys(parse(calls.filter(([,o])=>o.method==='PATCH').at(-1)[1].body)),['outbounds']);
      // Keep a remaining candidate for each lifetime check.
      const openRemaining=async()=>{await click('Delete outbound');await select('Local outbound delete target','socks','outbounds');await click('Review outbound deletion');};
      for(const g of ['inbounds','outbounds']){await openRemaining();await edit(g,area(g).props.value);assert.equal(deletion().length,0);}
      await openRemaining();for(const g of ['core','raw_patch'])await edit(g,area(g).props.value);assert.equal(deletion().length,1);await click('Cancel outbound deletion');
      for(const label of ['Save Draft','Reload saved Draft','Validate saved Draft','Compile saved Draft']){await openRemaining();await click(label);assert.equal(deletion().length,0);}
      deferCompile=true;await openRemaining();await act(async()=>{button('Compile saved Draft').props.onClick();});assert.equal(deletion().length,0);assert.equal(button('Delete outbound').props.disabled,true);await act(async()=>finishCompile());deferCompile=false;
      await click('Load revision history');await basicChange('Historical revision','original-history');await click('Restore selected Document');await openRemaining();await click('Confirm restore');assert.equal(deletion().length,0);
      await openRemaining();nodes.push({...nodes[0],id:'second-node'});await act(async()=>navigate('/nodes/second-node/xray'));assert.equal(deletion().length,0);
      await act(async()=>navigate(`/nodes/${encodeURIComponent(nodeId)}/xray`));await openRemaining();await act(async()=>swapClient(Object.create(restApiClient)));assert.equal(deletion().length,0);
      assert.equal(stringify(runtime),runtimeBefore);
      console.log('Ordinary VLESS deletion Page: PASS (HTTP simulated, 23 related entries/reciprocal no-op invalidation, two guards, three texts, Save failure and lifecycle)');
    } else if (process.env.XUI_INBOUND_COPY_ONLY === '1') {
      const copyDialog=()=>dlg('Copy inbound');
      const openCopy=async()=>{await click('Copy inbound');await select('Local inbound copy source','ib-a');await basicChange('Copied inbound tag','copy-local');await basicChange('Copied inbound port','8443');};
      const originals=[[()=>openBasic(0),'Submit to local Draft','Edit inbound basic fields'],...others, [existing('Existing local FinalMask outbound','Edit outbound FinalMask fields','ov','outbounds'),'Submit VLESS FinalMask to local Draft','Edit outbound VLESS FinalMask fields'], [async()=>{await click('Copy outbound');await select('Local outbound copy source','ob-a','outbounds');await basicChange('Copied outbound tag','copy-out');},'Copy outbound to local Draft','Copy outbound']];
      assert.equal(originals.length,22);
      const submit=async(label,dialog)=>{assert.equal(dlg(dialog).length,1,label);await act(async()=>dlg(dialog)[0].findAllByType('button').find(e=>e.children.join('')===label).props.onClick());};
      const baseline=Object.fromEntries(['inbounds','outbounds','core','raw_patch'].map(g=>[g,area(g).props.value]));
      const startCalls=calls.length;
      await others[4][0]();await openCopy();await click('Cancel inbound copy');assert.equal(dlg(others[4][2]).length,1);await click('Cancel REALITY edit');
      assert.equal(area('inbounds').props.value,baseline.inbounds);
      for(const [openOther,label,dialog] of originals) {
        await openCopy();await openOther();await submit(label,dialog);assert.equal(copyDialog().length,0,label);
        await openOther();await openCopy();const before=parse(area('inbounds').props.value);await click('Copy inbound to local Draft');
        assert.equal(dlg(dialog).length,0,dialog);assert.deepEqual(parse(area('inbounds').props.value).slice(0,-1),before);
        await edit('inbounds',baseline.inbounds);await edit('outbounds',baseline.outbounds);
      }
      assert.equal(calls.length,startCalls,'Copy and every original local Submit are HTTP-free');
      for(const [kind,label,requests] of [['pair','Generate REALITY key pair',pairRequests],['short','Generate and add one server ShortID',shortIDRequests]]) {
        await others[4][0]();if(kind==='pair')deferPair=true;else deferShortID=true;
        await act(async()=>{button(label).props.onClick();});const request=requests.at(-1);
        await openCopy();await click('Copy inbound to local Draft');const local=area('inbounds').props.value;
        assert.equal(request.signal.aborted,true);await act(async()=>request.resolve());assert.equal(area('inbounds').props.value,local);assert.equal(dlg('Edit inbound REALITY fields').length,0);
        assert.doesNotMatch(area('inbounds').props.value,/late-private|fedcba9876543210/);if(kind==='pair')deferPair=false;else deferShortID=false;
      }
      // Independent edits use the existing form in each direction.
      const source=parse(baseline.inbounds)[0];const copied=parse(area('inbounds').props.value).at(-1);
      await existing('Existing local inbound','Edit inbound basic fields',copied.id)();await basicChange('Inbound tag','copy-edited');await click('Submit to local Draft');
      assert.deepEqual(parse(area('inbounds').props.value)[0],source);
      await existing('Existing local inbound','Edit inbound basic fields',source.id)();await basicChange('Inbound tag','source-edited');await click('Submit to local Draft');
      assert.equal(parse(area('inbounds').props.value).at(-1).tag,'copy-edited');
      for(const g of ['outbounds','core','raw_patch'])assert.equal(area(g).props.value,baseline[g]);
      const local=area('inbounds').props.value;failSave=true;await openCopy();await click('Save Draft');assert.equal(copyDialog().length,0);assert.equal(area('inbounds').props.value,local);assert.equal(stored.document.inbounds[0].tag,source.tag);failSave=false;
      await click('Save Draft');assert.deepEqual(stored.document.inbounds,parse(local));
      for(const g of ['inbounds','outbounds']){await openCopy();await edit(g,area(g).props.value);assert.equal(copyDialog().length,0);}
      await openCopy();for(const g of ['core','raw_patch'])await edit(g,area(g).props.value);assert.equal(copyDialog().length,1);await click('Cancel inbound copy');
      for(const label of ['Save Draft','Reload saved Draft','Validate saved Draft','Compile saved Draft']){await openCopy();await click(label);assert.equal(copyDialog().length,0);}
      deferCompile=true;await openCopy();await act(async()=>{button('Compile saved Draft').props.onClick();});assert.equal(copyDialog().length,0);assert.equal(button('Copy inbound').props.disabled,true);await act(async()=>finishCompile());deferCompile=false;
      await click('Load revision history');await basicChange('Historical revision','original-history');await click('Restore selected Document');await openCopy();await click('Confirm restore');assert.equal(copyDialog().length,0);
      await openCopy();nodes.push({...nodes[0],id:'second-node'});await act(async()=>navigate('/nodes/second-node/xray'));assert.equal(copyDialog().length,0);
      await act(async()=>navigate(`/nodes/${encodeURIComponent(nodeId)}/xray`));await openCopy();await act(async()=>swapClient(Object.create(restApiClient)));assert.equal(copyDialog().length,0);
      assert.equal(stringify(runtime),runtimeBefore);
      console.log('Inbound copy Page: PASS (HTTP simulated, 22 reciprocal entries/no-ops, two guards, independent editing, Save retention, text/core/raw/pending/restore/Node/API)');
    } else if (process.env.XUI_OUTBOUND_COPY_ONLY === '1' || process.env.XUI_VLESS_COPY_ONLY === '1') {
      const copyDialog=()=>dlg('Copy outbound');
      const sourceID=process.env.XUI_VLESS_COPY_ONLY === '1'?'ou':'ob-a';
      const openCopy=async()=>{await click('Copy outbound');await select('Local outbound copy source',sourceID,'outbounds');await basicChange('Copied outbound tag','copy-local');};
      const originals=[[()=>openBasic(0),'Submit to local Draft','Edit inbound basic fields'],...others];
      if(process.env.XUI_VLESS_COPY_ONLY === '1') originals.push(
        [existing('Existing local VLESS upstream outbound','Edit outbound VLESS upstream fields','ou','outbounds'),'Submit VLESS upstream to local Draft','Edit outbound VLESS upstream fields'],
        [existing('Existing local VLESS TLS outbound','Edit outbound VLESS TLS fields','ou','outbounds'),'Submit VLESS TLS to local Draft','Edit outbound VLESS TLS fields'],
        [existing('Existing local VLESS WebSocket or gRPC outbound','Edit outbound VLESS transport fields','ou','outbounds'),'Submit VLESS transport to local Draft','Edit outbound VLESS transport fields'],
        [existing('Existing local VLESS XHTTP outbound','Edit outbound VLESS XHTTP fields','or','outbounds'),'Submit VLESS XHTTP to local Draft','Edit outbound VLESS XHTTP fields'],
        [existing('Existing local VLESS REALITY outbound','Edit outbound VLESS REALITY fields','or','outbounds'),'Submit VLESS REALITY to local Draft','Edit outbound VLESS REALITY fields'],
        [existing('Existing local VLESS RAW outbound','Edit outbound VLESS RAW fields','oraw','outbounds'),'Submit VLESS RAW to local Draft','Edit outbound VLESS RAW fields'],
        [existing('Existing local FinalMask outbound','Edit outbound FinalMask fields','ou','outbounds'),'Submit VLESS FinalMask to local Draft','Edit outbound VLESS FinalMask fields']);
      const submit=async(label,dialog)=>{assert.equal(dlg(dialog).length,1,label);await act(async()=>dlg(dialog)[0].findAllByType('button').find(e=>e.children.join('')===label).props.onClick());};
      const baseline=Object.fromEntries(['inbounds','outbounds','core','raw_patch'].map(g=>[g,area(g).props.value]));
      const startCalls=calls.length;
      await others[4][0]();await openCopy();await click('Cancel outbound copy');assert.equal(dlg(others[4][2]).length,1);await click('Cancel REALITY edit');
      assert.equal(area('outbounds').props.value,baseline.outbounds);
      for(const [openOther,label,dialog] of originals) {
        await openCopy();await openOther();await submit(label,dialog);assert.equal(copyDialog().length,0,label);
        await openOther();await openCopy();const before=parse(area('outbounds').props.value);await click('Copy outbound to local Draft');
        assert.equal(dlg(dialog).length,0,dialog);assert.deepEqual(parse(area('outbounds').props.value).slice(0,-1),before);
        await edit('inbounds',baseline.inbounds);await edit('outbounds',baseline.outbounds);
      }
      assert.equal(calls.length,startCalls,'Copy and every original local Submit are HTTP-free');
      for(const [kind,label,requests] of [['pair','Generate REALITY key pair',pairRequests],['short','Generate and add one server ShortID',shortIDRequests]]) {
        await others[4][0]();if(kind==='pair')deferPair=true;else deferShortID=true;
        await act(async()=>{button(label).props.onClick();});const request=requests.at(-1);
        await openCopy();await click('Copy outbound to local Draft');const local=area('outbounds').props.value;
        assert.equal(request.signal.aborted,true);await act(async()=>request.resolve());assert.equal(area('outbounds').props.value,local);assert.equal(dlg('Edit inbound REALITY fields').length,0);
        assert.doesNotMatch(area('inbounds').props.value,/late-private|fedcba9876543210/);if(kind==='pair')deferPair=false;else deferShortID=false;
      }
      // Independent edits use the existing form in each direction.
      const sourceIndex=parse(baseline.outbounds).findIndex(row=>row.id===sourceID);const source=parse(baseline.outbounds)[sourceIndex];const copied=parse(area('outbounds').props.value).at(-1);
      await existing('Existing local basic outbound','Edit outbound basic fields',copied.id,'outbounds')();await basicChange('tag action','set');await basicChange('tag value','copy-edited');await click('Submit outbound basic to local Draft');
      assert.deepEqual(parse(area('outbounds').props.value)[sourceIndex],source);
      await existing('Existing local basic outbound','Edit outbound basic fields',source.id,'outbounds')();await basicChange('tag action','set');await basicChange('tag value','source-edited');await click('Submit outbound basic to local Draft');
      assert.equal(parse(area('outbounds').props.value).at(-1).tag,'copy-edited');
      for(const g of ['inbounds','core','raw_patch'])assert.equal(area(g).props.value,baseline[g]);
      const local=area('outbounds').props.value;failSave=true;await openCopy();await click('Save Draft');assert.equal(copyDialog().length,0);assert.equal(area('outbounds').props.value,local);assert.equal(stored.document.outbounds[sourceIndex].tag,source.tag);failSave=false;
      await click('Save Draft');assert.deepEqual(stored.document.outbounds,parse(local));
      for(const g of ['inbounds','outbounds']){await openCopy();await edit(g,area(g).props.value);assert.equal(copyDialog().length,0);}
      await openCopy();for(const g of ['core','raw_patch'])await edit(g,area(g).props.value);assert.equal(copyDialog().length,1);await click('Cancel outbound copy');
      for(const label of ['Save Draft','Reload saved Draft','Validate saved Draft','Compile saved Draft']){await openCopy();await click(label);assert.equal(copyDialog().length,0);}
      deferCompile=true;await openCopy();await act(async()=>{button('Compile saved Draft').props.onClick();});assert.equal(copyDialog().length,0);assert.equal(button('Copy outbound').props.disabled,true);await act(async()=>finishCompile());deferCompile=false;
      await click('Load revision history');await basicChange('Historical revision','original-history');await click('Restore selected Document');await openCopy();await click('Confirm restore');assert.equal(copyDialog().length,0);
      await openCopy();nodes.push({...nodes[0],id:'second-node'});await act(async()=>navigate('/nodes/second-node/xray'));assert.equal(copyDialog().length,0);
      await act(async()=>navigate(`/nodes/${encodeURIComponent(nodeId)}/xray`));await openCopy();await act(async()=>swapClient(Object.create(restApiClient)));assert.equal(copyDialog().length,0);
      assert.equal(stringify(runtime),runtimeBefore);
      console.log('Outbound copy Page: PASS (HTTP simulated, '+originals.length+' reciprocal entries/no-ops, two guards, independent editing, Save retention, text/core/raw/pending/restore/Node/API)');
    } else {
    for(const [openOther,submit,label] of others) {
      const original=area('inbounds').props.value;
      await openCombination();await setTransport('grpc');await openOther();await click(submit);
      assert.equal(basicDialog().length,0,label);
      if(!submit.startsWith('Add'))assert.equal(area('inbounds').props.value,original);
      await openOther();await openCombination();await click('Submit to local Draft');assert.equal(dlg(label).length,0,label);
      await click('Reload saved Draft');
    }
    const realityOpen=others[4][0];
    for(const [kind,label,requests] of [['pair','Generate REALITY key pair',pairRequests],['short','Generate and add one server ShortID',shortIDRequests]]) {
      await realityOpen();if(kind==='pair')deferPair=true;else deferShortID=true;
      await act(async()=>{button(label).props.onClick();});const request=requests.at(-1);
      await openCombination();await setTransport('grpc');await click('Submit to local Draft');
      const local=area('inbounds').props.value;assert.equal(request.signal.aborted,true);
      await act(async()=>request.resolve());assert.equal(area('inbounds').props.value,local);assert.equal(dlg('Edit inbound REALITY fields').length,0);
      if(kind==='pair')deferPair=false;else deferShortID=false;await click('Reload saved Draft');
    }
    // One original Submit carries both axes, common fields and protocol fields.
    const original=stored.document.inbounds[0],untouched=Object.fromEntries(['outbounds','core','raw_patch'].map(g=>[g,area(g).props.value]));
    await openCombination();await setTransport('grpc');await basicChange('Inbound security','tls');await basicChange('Inbound tag','edited');
    await basicChange('flow action','set');await basicChange('flow value','explicit-flow');const n=calls.length;
    await click('Submit to local Draft');assert.equal(calls.length,n);
    const row=parse(area('inbounds').props.value)[0];
    assert.deepEqual(row,{...original,tag:'edited',protocol_config:{...original.protocol_config,flow:'explicit-flow'},transport:{Kind:'grpc',GRPC:{}},security:{Kind:'tls',TLS:{}}});
    for(const [g,value] of Object.entries(untouched))assert.equal(area(g).props.value,value);
    const local=area('inbounds').props.value;failSave=true;await click('Save Draft');assert.equal(area('inbounds').props.value,local);assert.deepEqual(stored.document.inbounds[0],original);failSave=false;
    await click('Save Draft');assert.deepEqual(stored.document.inbounds[0],row);
    for(const g of ['inbounds','outbounds']){await openCombination();await setTransport('raw');await edit(g,area(g).props.value);assert.equal(basicDialog().length,0);}
    await openCombination();await setTransport('raw');for(const g of ['core','raw_patch'])await edit(g,area(g).props.value);assert.equal(basicDialog().length,1);await click('Cancel basic edit');
    for(const label of ['Save Draft','Reload saved Draft','Validate saved Draft','Compile saved Draft']){await openCombination();await setTransport('raw');await click(label);assert.equal(basicDialog().length,0);}
    await click('Load revision history');await basicChange('Historical revision','original-history');await click('Restore selected Document');
    await openCombination();await setTransport('raw');await click('Confirm restore');assert.equal(basicDialog().length,0);
    await openCombination();await setTransport('raw');await basicChange('Existing local inbound','1');assert.equal(basicDialog().length,0);
    await openCombination();await setTransport('raw');nodes.push({...nodes[0],id:'second-node'});await act(async()=>navigate('/nodes/second-node/xray'));assert.equal(basicDialog().length,0);
    await act(async()=>navigate(`/nodes/${encodeURIComponent(nodeId)}/xray`));await openCombination();await setTransport('raw');await act(async()=>swapClient(Object.create(restApiClient)));assert.equal(basicDialog().length,0);
    assert.equal(stringify(runtime),runtimeBefore);
    console.log('VLESS combination original Basic: PASS (HTTP simulated common submit, 19 reciprocal entry lifetimes, two generators, Save failure and target/text/Node/API/pending/restore)');
    }
  } else {
  const localInbounds = parse(area('inbounds').props.value);
  localInbounds[0].protocol_config.local = parse('9007199254740993124');
  localInbounds[0].protocol_config.decimal = parse('2.370');
  localInbounds.push({ id: 'hy2-existing', tag: 'hy2-old', protocol: 'hysteria2', port: 8443,
    listen: null, default_outbound_id: null, protocol_config: { version: 2, keep: null },
    transport: parse('{"Kind":"hysteria","Hysteria":{"Version":2,"UDPIdleTimeout":0,"Masquerade":null}}') });
  localInbounds.push(parse(`{"id":"xhttp-local","tag":"xhttp-current","protocol":"vless","port":7443,
    "transport":{"Kind":"xhttp","XHTTP":{"Mode":"packet-up","Host":"old.host","Path":"/old",
      "XPaddingKey":"kept-obfs","XPaddingObfsMode":false,"SessionIDLength":"+008-+004","ScMaxBufferedPosts":9223372036854775807,
      "NoSSEHeader":false,"ServerMaxHeaderBytes":0,"unknown":{"big":9007199254740993127}}},
    "xmux":{"maxConcurrency":"16-32","maxConnections":"3","hKeepAlivePeriod":-9223372036854775808},
    "protocol_config":{"decryption":"none"},"security":{"Kind":"none","TLS":null},"sockopt":{"mark":0}}`));
  localInbounds.push(parse(`{"id":"grpc-local","tag":"grpc-current","protocol":"vless","port":7444,
    "transport":{"Kind":"grpc","GRPC":{"ServiceName":"old-service","Authority":null,"MultiMode":false,
      "IdleTimeout":0,"HealthCheckTimeout":-2,"PermitWithoutStream":false,"InitialWindowsSize":0,"UserAgent":""}},
    "protocol_config":{"decryption":"none","exponent":1.20e+30},"security":{"Kind":"none","TLS":null}}`));
  const localOutbounds = parse(area('outbounds').props.value);
  localOutbounds.push({ id: ' local/block ? ', tag: 'block-local', protocol: 'blackhole' });
  await edit('inbounds', stringify(localInbounds, null, 2));
  await edit('outbounds', stringify(localOutbounds, null, 2));
  const beforeForm = Object.fromEntries(['inbounds', 'outbounds', 'core', 'raw_patch'].map((group) => [group, area(group).props.value]));
  const noRequests = calls.length;
  await openBasic(0);
  await basicChange('Inbound tag', 'cancel-this');
  await click('Cancel basic edit');
  assert.equal(area('inbounds').props.value, beforeForm.inbounds);
  await openBasic(0);
  await basicChange('Inbound tag', ' input-new ');
  await basicChange('Inbound listen', '127.0.0.2');
  await basicChange('Inbound port', '1443');
  await basicChange('Inbound default outbound', '1');
  await basicChange('decryption action', 'set');
  await basicChange('decryption value', ' synthetic-decryption ');
  await basicChange('flow action', 'set');
  await basicChange('flow value', 'xtls-rprx-vision');
  await edit('core', '{'); // Other groups remain independent, even invalid.
  assert.equal(basicDialog().length, 1);
  await click('Submit to local Draft');
  assert.equal(calls.length, noRequests);
  assert.equal(button('Save Draft').props.disabled, true);
  assert.equal(area('core').props.value, '{');
  assert.equal(area('outbounds').props.value, beforeForm.outbounds);
  assert.equal(area('raw_patch').props.value, beforeForm.raw_patch);
  const expectedLocal = parse(beforeForm.inbounds);
  Object.assign(expectedLocal[0], { tag: ' input-new ', listen: '127.0.0.2', port: 1443, default_outbound_id: ' local/block ? ' });
  Object.assign(expectedLocal[0].protocol_config, { decryption: ' synthetic-decryption ', flow: 'xtls-rprx-vision' });
  assert.equal(stringify(parse(area('inbounds').props.value)), stringify(expectedLocal));
  await edit('core', beforeForm.core);
  failSave = true;
  const committedLocal = area('inbounds').props.value;
  await click('Save Draft');
  assert.equal(area('inbounds').props.value, committedLocal);
  assert.equal(area('outbounds').props.value, beforeForm.outbounds);
  assert.equal(stored.document.inbounds[0].tag, 'input');
  assert.match(markup(), /Local changes are not saved/);
  failSave = false;
  await openBasic(0);
  await basicChange('Inbound tag', 'stale-on-save');
  await click('Save Draft'); // Save starts by invalidating the open form.
  assert.equal(basicDialog().length, 0);
  assert.deepEqual(Object.keys(parse(calls.at(-1)[1].body)), ['inbounds', 'outbounds']);
  assert.equal(stringify(stored.document.inbounds), stringify(expectedLocal));
  assert.equal(stored.document.inbounds[0].default_outbound_id, ' local/block ? ');
  assert.equal(stringify(stored.document.inbounds[0].protocol_config), stringify(expectedLocal[0].protocol_config));
  const afterVlessVersion = Number(stored.draft_version);
  await openBasic(1);
  await basicChange('Inbound tag', 'hy2-new');
  await basicChange('Inbound port', '9443');
  await click('Submit to local Draft');
  await click('Save Draft');
  assert.deepEqual(Object.keys(parse(calls.at(-1)[1].body)), ['inbounds']);
  assert.equal(Number(stored.draft_version), afterVlessVersion + 1);
  assert.equal(stored.document.inbounds[1].listen, null);
  assert.equal(stored.document.inbounds[1].default_outbound_id, null);
  assert.equal(stored.document.inbounds[1].tag, 'hy2-new');
  assert.equal(stringify(stored.document.inbounds[0]), stringify(expectedLocal[0]));
  await click('Reload saved Draft');
  assert.match(area('inbounds').props.value, /hy2-new|input-new|9007199254740993124|2\.370/);
  assert.equal(stringify(runtime), runtimeBefore);
  await click('Load revision history');
  await act(async () => { renderer.root.findAllByType('select').find((entry) => entry.props['aria-label'] === 'Historical revision').props.onChange({ target: { value: 'original-history' } }); });
  await click('Restore selected Document');
  await openBasic(0);
  await basicChange('Inbound tag', 'stale-before-restore');
  failRestore = true;
  const beforeRestore = area('inbounds').props.value;
  await click('Confirm restore');
  assert.equal(basicDialog().length, 0);
  assert.equal(area('inbounds').props.value, beforeRestore);
  failRestore = false;
  await click('Confirm restore');
  assert.equal(area('inbounds').props.value, beforeRestore);
  const openXHTTP = async () => { await basicChange('Existing local XHTTP inbound', '2'); await click('Edit inbound XHTTP fields'); };
  const changeInDialog = async (dialog, label, value) => {
    await act(async () => { renderer.root.find((entry) => entry.props.role === 'dialog' && entry.props['aria-label'] === dialog)
      .find((entry) => ['input', 'select', 'textarea'].includes(entry.type) && entry.props['aria-label'] === label).props.onChange({ target: { value } }); });
  };
  const xhttpSet = async (name, value, type) => {
    await changeInDialog('Edit inbound XHTTP fields', `${name} action`, 'set');
    if (type) await changeInDialog('Edit inbound XHTTP fields', `${name} type`, type);
    await changeInDialog('Edit inbound XHTTP fields', `${name} value`, value);
  };
  const xhttpDialog = () => renderer.root.findAll((entry) => entry.props.role === 'dialog' && entry.props['aria-label'] === 'Edit inbound XHTTP fields');
  const xhttpBefore = Object.fromEntries(['inbounds', 'outbounds', 'core', 'raw_patch'].map((group) => [group, area(group).props.value]));
  const xhttpCalls = calls.length;
  await openXHTTP(); await xhttpSet('Host', 'cancelled'); await click('Cancel XHTTP edit');
  assert.equal(area('inbounds').props.value, xhttpBefore.inbounds);
  await openXHTTP(); await click('Submit XHTTP to local Draft');
  assert.equal(area('inbounds').props.value, xhttpBefore.inbounds);
  await openXHTTP(); await xhttpSet('Host', 'new.host'); await xhttpSet('Path', '/form/new');
  await xhttpSet('XPaddingBytes', '160-128', 'text'); await xhttpSet('XPaddingObfsMode', 'true');
  await xhttpSet('XPaddingKey', 'new-padding'); await xhttpSet('SessionIDPlacement', 'header');
  await xhttpSet('SessionIDKey', 'X-Form-Session'); await xhttpSet('hMaxRequestTimes', '900-600');
  await xhttpSet('hKeepAlivePeriod', '9223372036854775807');
  await edit('core', '{'); // unrelated invalid text survives a form submission
  assert.equal(xhttpDialog().length, 1);
  await click('Submit XHTTP to local Draft');
  assert.equal(calls.length, xhttpCalls); // no implicit request from form
  assert.equal(button('Save Draft').props.disabled, true);
  assert.equal(area('core').props.value, '{');
  for (const group of ['outbounds', 'raw_patch']) assert.equal(area(group).props.value, xhttpBefore[group]);
  const expectedXHTTP = parse(xhttpBefore.inbounds);
  Object.assign(expectedXHTTP[2].transport.XHTTP, { Host: 'new.host', Path: '/form/new', XPaddingBytes: '160-128',
    XPaddingObfsMode: true, XPaddingKey: 'new-padding', SessionIDPlacement: 'header', SessionIDKey: 'X-Form-Session' });
  Object.assign(expectedXHTTP[2].xmux, { hMaxRequestTimes: '900-600', hKeepAlivePeriod: parse('9223372036854775807') });
  assert.deepEqual(parse(area('inbounds').props.value), expectedXHTTP);
  await edit('core', xhttpBefore.core);
  failXHTTPTransport = true;
  const submittedXHTTP = area('inbounds').props.value, beforeFailedSave = stringify(stored);
  await click('Save Draft'); // real restApiClient's fetch rejection path, transport simulated
  assert.match(markup(), /Draft request is unreachable|Local changes are not saved/);
  assert.equal(area('inbounds').props.value, submittedXHTTP);
  assert.equal(stringify(stored), beforeFailedSave);
  assert.deepEqual(Object.keys(parse(calls.at(-1)[1].body)), ['inbounds']);
  failXHTTPTransport = false;
  await openXHTTP(); await xhttpSet('Host', 'stale-on-save');
  await click('Save Draft');
  assert.equal(xhttpDialog().length, 0);
  assert.deepEqual(stored.document.inbounds, expectedXHTTP);
  assert.equal(stored.document.inbounds[2].xmux.maxConcurrency, '16-32');
  assert.equal(stored.document.inbounds[2].xmux.maxConnections, '3'); // no auto healing of original conflict
  assert.match(area('inbounds').props.value, /9223372036854775807|9007199254740993127|\+008-\+004/);
  await click('Reload saved Draft');
  assert.deepEqual(parse(area('inbounds').props.value), expectedXHTTP);
  await click('Validate saved Draft'); await click('Compile saved Draft');
  await click('Compare saved Draft with last confirmed applied revision');
  await openXHTTP(); await xhttpSet('Mode', 'stream-one'); await xhttpSet('XPaddingObfsMode', 'false');
  await click('Submit XHTTP to local Draft');
  assert.doesNotMatch(markup(), /Final JSON preview|Model validation failed|No centrally confirmed applied revision/);
  assert.equal(parse(area('inbounds').props.value)[2].transport.XHTTP.SessionIDKey, 'X-Form-Session');
  await openXHTTP(); await xhttpSet('Host', 'stale-before-basic');
  await openBasic(0); await basicChange('Inbound tag', 'basic-after-xhttp'); await click('Submit to local Draft');
  assert.equal(xhttpDialog().length, 0);
  await openXHTTP(); await xhttpSet('Host', 'stale-before-history');
  await click('Restore selected Document'); await click('Confirm restore');
  assert.equal(xhttpDialog().length, 0);
  assert.deepEqual(parse(area('inbounds').props.value), expectedXHTTP);
  await openXHTTP(); await xhttpSet('Host', 'stale-before-reload'); await click('Reload saved Draft');
  assert.equal(xhttpDialog().length, 0);
  assert.equal(stringify(runtime), runtimeBefore);
  const openTransport = async (index = 0) => {
    await basicChange('Existing local WebSocket or gRPC inbound', String(index));
    await click('Edit inbound transport fields');
  };
  const transportDialog = () => renderer.root.findAll((entry) => entry.props.role === 'dialog' && entry.props['aria-label'] === 'Edit inbound transport fields');
  const transportSet = async (name, value) => { await changeInDialog('Edit inbound transport fields', `${name} action`, 'set'); await changeInDialog('Edit inbound transport fields', `${name} value`, value); };
  const transportBefore = Object.fromEntries(['inbounds', 'outbounds', 'core', 'raw_patch'].map((group) => [group, area(group).props.value]));
  const beforeTransportRequests = calls.length;
  await openTransport(); await transportSet('Host', 'cancelled'); await click('Cancel transport edit');
  await openTransport(); await click('Submit transport to local Draft');
  assert.equal(area('inbounds').props.value, transportBefore.inbounds);
  await openTransport(); await transportSet('Host', ' ws.new '); await transportSet('Path', '/ws/new');
  await transportSet('AcceptProxyProtocol', 'true'); await transportSet('HeartbeatPeriod', '4294967295');
  await basicChange('Headers action', 'set'); await basicChange('Headers key 1', 'Host'); await basicChange('Headers value 1', ' legacy-host ');
  await click('Compile saved Draft'); // Pending invalidates the unsubmitted form; no automatic Save.
  assert.equal(transportDialog().length, 0);
  assert.equal(stored.document.inbounds[0].transport.WS.Host, 'keep.test');
  await openTransport(); await transportSet('Host', ' ws.new '); await transportSet('Path', '/ws/new');
  await transportSet('AcceptProxyProtocol', 'true'); await transportSet('HeartbeatPeriod', '4294967295');
  await basicChange('Headers action', 'set'); await basicChange('Headers key 1', 'Host'); await basicChange('Headers value 1', ' legacy-host ');
  await edit('core', '{');
  assert.equal(transportDialog().length, 1);
  await click('Submit transport to local Draft');
  assert.equal(area('core').props.value, '{');
  assert.equal(button('Save Draft').props.disabled, true);
  assert.doesNotMatch(markup(), /Final JSON preview/);
  await edit('core', transportBefore.core);
  await openTransport(3);
  for (const [name, value] of Object.entries({ ServiceName: '/new/service/Tun|Multi', Authority: '', MultiMode: 'true',
    IdleTimeout: '-2147483648', HealthCheckTimeout: '2147483647', PermitWithoutStream: 'false', InitialWindowsSize: '-9', UserAgent: ' user-agent ' })) await transportSet(name, value);
  await click('Submit transport to local Draft');
  const expectedTransports = parse(transportBefore.inbounds);
  Object.assign(expectedTransports[0].transport.WS, { Host: ' ws.new ', Path: '/ws/new', Headers: { Host: ' legacy-host ' },
    AcceptProxyProtocol: true, HeartbeatPeriod: parse('4294967295') });
  Object.assign(expectedTransports[3].transport.GRPC, { ServiceName: '/new/service/Tun|Multi', Authority: '', MultiMode: true,
    IdleTimeout: parse('-2147483648'), HealthCheckTimeout: parse('2147483647'), PermitWithoutStream: false,
    InitialWindowsSize: parse('-9'), UserAgent: ' user-agent ' });
  assert.deepEqual(parse(area('inbounds').props.value), expectedTransports);
  assert.equal(calls.length, beforeTransportRequests + 1); // Only the explicit Compile above.
  for (const group of ['outbounds', 'core', 'raw_patch']) assert.equal(area(group).props.value, transportBefore[group]);
  const submittedTransport = area('inbounds').props.value, savedBeforeTransport = stringify(stored);
  failSave = true;
  await click('Save Draft');
  assert.equal(area('inbounds').props.value, submittedTransport);
  assert.equal(stringify(stored), savedBeforeTransport);
  assert.match(markup(), /Local changes are not saved|INTERNAL_ERROR/);
  failSave = false;
  await openTransport(); await transportSet('Host', 'stale-on-save'); await click('Save Draft');
  assert.equal(transportDialog().length, 0);
  assert.deepEqual(Object.keys(parse(calls.at(-1)[1].body)), ['inbounds']);
  assert.deepEqual(stored.document.inbounds, expectedTransports);
  assert.match(calls.at(-1)[1].body, /1\.20e\+30|2\.370|9007199254740993124|-2147483648|4294967295/);
  await click('Reload saved Draft'); assert.deepEqual(parse(area('inbounds').props.value), expectedTransports);
  await click('Compare saved Draft with last confirmed applied revision');
  await openTransport(); await transportSet('Path', '/unsaved'); await click('Submit transport to local Draft');
  assert.doesNotMatch(markup(), /No centrally confirmed applied revision/);
  await openTransport(); await transportSet('Host', 'stale-basic'); await openBasic(0);
  await basicChange('Inbound tag', 'transport-basic'); await click('Submit to local Draft'); assert.equal(transportDialog().length, 0);
  await openTransport(); await transportSet('Host', 'stale-xhttp'); await openXHTTP(); await xhttpSet('Path', '/temporary');
  await click('Submit XHTTP to local Draft'); assert.equal(transportDialog().length, 0);
  await openTransport(); await transportSet('Host', 'stale-text'); await edit('inbounds', area('inbounds').props.value + ' ');
  assert.equal(transportDialog().length, 0);
  await openTransport(); await transportSet('Host', 'stale-restore'); await click('Restore selected Document'); await click('Confirm restore');
  assert.equal(transportDialog().length, 0); assert.deepEqual(parse(area('inbounds').props.value), expectedTransports);
  await openTransport(); await transportSet('Host', 'stale-reload'); await click('Reload saved Draft'); assert.equal(transportDialog().length, 0);
  assert.equal(stringify(runtime), runtimeBefore);
  console.log('WS/gRPC form -> same local text -> original REST Save consumer: PASS (HTTP simulated, SQL/Core production acceptance remains PM-owned)');
  const hysteriaDialog = () => renderer.root.findAll((entry) => entry.props.role === 'dialog' && entry.props['aria-label'] === 'Edit inbound Hysteria fields');
  const openHysteria = async () => { await basicChange('Existing local Hysteria inbound', '1'); await click('Edit inbound Hysteria fields'); };
  const hysteriaChange = async (label, value) => { await changeInDialog('Edit inbound Hysteria fields', label, value); };
  const hysteriaSet = async (name, value) => {
    if (name !== 'UDPIdleTimeout') await hysteriaChange('Masquerade action', 'use');
    await hysteriaChange(`${name} action`, 'set'); await hysteriaChange(`${name} value`, value);
  };
  const hysteriaBefore = Object.fromEntries(['inbounds', 'outbounds', 'core', 'raw_patch'].map((group) => [group, area(group).props.value]));
  const beforeHysteriaRequests = calls.length;
  await openHysteria(); await click('Submit Hysteria to local Draft');
  assert.equal(area('inbounds').props.value, hysteriaBefore.inbounds);
  await openHysteria(); await hysteriaSet('UDPIdleTimeout', '31'); await click('Cancel Hysteria edit');
  assert.equal(area('inbounds').props.value, hysteriaBefore.inbounds);
  await click('Compile saved Draft');
  await click('Validate saved Draft');
  await click('Compare saved Draft with last confirmed applied revision');
  await openHysteria(); await hysteriaChange('Masquerade action', 'use');
  for (const [name, value] of Object.entries({ UDPIdleTimeout: '31', Type: 'StRiNg', Content: 'from form\nsecond line\n',
    StatusCode: '209', Dir: ' /prepared ', URL: 'https://prepared.test/', RewriteHost: 'false', Insecure: 'true' })) await hysteriaSet(name, value);
  await hysteriaChange('Headers action', 'set'); await click('Add header');
  await hysteriaChange('Headers key 1', 'X-Form'); await hysteriaChange('Headers value 1', ' body ');
  await click('Submit Hysteria to local Draft');
  assert.doesNotMatch(markup(), /Final JSON preview|Model validation failed|No centrally confirmed applied revision/);
  assert.equal(calls.length, beforeHysteriaRequests + 3); // Only the explicit read actions, never form HTTP.
  const expectedHysteria = parse(hysteriaBefore.inbounds);
  expectedHysteria[1].transport.Hysteria.UDPIdleTimeout = parse('31');
  expectedHysteria[1].transport.Hysteria.Masquerade = { Type: 'StRiNg', Content: 'from form\nsecond line\n', Headers: { 'X-Form': ' body ' },
    StatusCode: parse('209'), Dir: ' /prepared ', URL: 'https://prepared.test/', RewriteHost: false, Insecure: true };
  assert.deepEqual(parse(area('inbounds').props.value), expectedHysteria);
  for (const group of ['outbounds', 'core', 'raw_patch']) assert.equal(area(group).props.value, hysteriaBefore[group]);
  const hysteriaSubmitted = area('inbounds').props.value, persistedBeforeHysteria = stringify(stored);
  failSave = true; await click('Save Draft'); failSave = false;
  assert.equal(area('inbounds').props.value, hysteriaSubmitted);
  assert.equal(stringify(stored), persistedBeforeHysteria);
  assert.deepEqual(Object.keys(parse(calls.at(-1)[1].body)), ['inbounds']);
  await openHysteria(); await hysteriaSet('Content', 'stale-save'); await click('Save Draft');
  assert.equal(hysteriaDialog().length, 0);
  assert.deepEqual(stored.document.inbounds, expectedHysteria);
  assert.equal(stored.last_applied_revision, 'old-applied-id');
  await click('Reload saved Draft'); assert.deepEqual(parse(area('inbounds').props.value), expectedHysteria);
  await click('Compile saved Draft'); assert.equal(calls.at(-1)[1].body, '{}');
  await openHysteria(); await hysteriaSet('Content', 'stale-basic'); await openBasic(0); await click('Submit to local Draft');
  assert.equal(hysteriaDialog().length, 0); // An original form no-op also invalidates the Hysteria session.
  await openHysteria(); await openXHTTP(); await click('Submit XHTTP to local Draft'); assert.equal(hysteriaDialog().length, 0);
  await openHysteria(); await openTransport(); await click('Submit transport to local Draft'); assert.equal(hysteriaDialog().length, 0);
  await openHysteria(); await edit('inbounds', area('inbounds').props.value + ' '); assert.equal(hysteriaDialog().length, 0);
  await openHysteria(); await click('Restore selected Document'); await click('Confirm restore'); assert.equal(hysteriaDialog().length, 0);
  await openHysteria(); await click('Reload saved Draft'); assert.equal(hysteriaDialog().length, 0);
  await act(async () => renderer.unmount()); await mount(`/nodes/${encodeURIComponent(nodeId)}/xray`);
  assert.deepEqual(parse(area('inbounds').props.value), expectedHysteria);
  assert.equal(stringify(runtime), runtimeBefore);
  console.log('Hysteria form -> same local text -> original REST Save consumer: PASS (HTTP simulated; real SQL/Compile/Core production acceptance remains PM-owned)');
  let savedBasicVersion = Number(stored.draft_version);
  const tlsDialog = () => renderer.root.findAll((entry) => entry.props.role === 'dialog' && entry.props['aria-label'] === 'Edit inbound TLS fields');
  const openTLS = async () => { await basicChange('Existing local TLS inbound', String(parse(area('inbounds').props.value).findIndex(row=>row.security?.Kind==='tls'))); await click('Edit inbound TLS fields'); };
  const tlsChange = async (label, value) => { await act(async () => { tlsDialog()[0].find(entry => entry.props['aria-label'] === label).props.onChange({target:{value}}); }); };
  const tlsSet = async (name,value) => { await tlsChange(`${name} action`,'set'); await tlsChange(`${name} value`,value); };
  const tlsSeed=parse(area('inbounds').props.value);tlsSeed[1].security={Kind:'tls',TLS:{},Reality:null};
  await edit('inbounds',stringify(tlsSeed,null,2));await click('Save Draft');
  const tlsBefore = Object.fromEntries(['inbounds','outbounds','core','raw_patch'].map(name=>[name,area(name).props.value]));
  calls.length=0;
  await openTLS(); await tlsSet('MinVersion','1.3'); await tlsSet('MaxVersion','1.3');
  await click('Submit TLS to local Draft');
  const expectedTLS=parse(tlsBefore.inbounds); Object.assign(expectedTLS[1].security.TLS,{MinVersion:'1.3',MaxVersion:'1.3'});
  assert.deepEqual(parse(area('inbounds').props.value),expectedTLS);
  for(const group of ['outbounds','core','raw_patch'])assert.equal(area(group).props.value,tlsBefore[group]);
  assert.equal(calls.length,0);
  failSave=true; const submittedTLS=area('inbounds').props.value; await click('Save Draft');
  assert.equal(area('inbounds').props.value,submittedTLS);assert.deepEqual(parse(tlsBefore.inbounds),stored.document.inbounds);
  failSave=false;await click('Save Draft'); assert.deepEqual(stored.document.inbounds,expectedTLS);
  const tlsPatch=calls.filter(([,o])=>o.method==='PATCH').at(-1);assert.deepEqual(Object.keys(parse(tlsPatch[1].body)),['inbounds']);
  await openBasic(0);await openTLS();await click('Submit to local Draft');assert.equal(tlsDialog().length,0);
  await openHysteria();await openTLS();await click('Submit Hysteria to local Draft');assert.equal(tlsDialog().length,0);
  await openTLS();await edit('inbounds',area('inbounds').props.value+' ');assert.equal(tlsDialog().length,0);
  await openTLS();await click('Reload saved Draft');assert.equal(tlsDialog().length,0);
  savedBasicVersion=Number(stored.draft_version);
  const realityDialog = () => renderer.root.findAll(entry => entry.props.role === 'dialog' && entry.props['aria-label'] === 'Edit inbound REALITY fields');
  const openReality = async () => { await basicChange('Existing local REALITY inbound',String(parse(area('inbounds').props.value).findIndex(row=>row.protocol==='vless'&&row.security?.Kind==='reality')));await click('Edit inbound REALITY fields'); };
  const realitySet = async (name,value) => { await act(async()=>{realityDialog()[0].find(entry=>entry.props['aria-label']===`${name} action`).props.onChange({target:{value:'set'}});});await act(async()=>{realityDialog()[0].find(entry=>entry.props['aria-label']===`${name} value`).props.onChange({target:{value}});}); };
  const realitySeed=parse(area('inbounds').props.value);realitySeed.push({...realitySeed[1],id:'reality-existing',tag:'reality-existing',protocol:'vless',transport:{Kind:'raw',Raw:{}},security:{Kind:'reality',Reality:{Target:'original',PrivateKey:'private',ShortIDs:['aa']},TLS:null}});
  await edit('inbounds',stringify(realitySeed,null,2));await click('Save Draft');
  const realityBefore=Object.fromEntries(['inbounds','outbounds','core','raw_patch'].map(name=>[name,area(name).props.value]));
  await click('Validate saved Draft');await click('Compile saved Draft');await click('Compare saved Draft with last confirmed applied revision');
  await openReality();await realitySet('Target','explicit-target');await realitySet('Fingerprint',' stored fp ');const localBeforePair=area('inbounds').props.value;await click('Generate REALITY key pair');assert.equal(area('inbounds').props.value,localBeforePair);assert.equal(realityDialog()[0].find(e=>e.props['aria-label']==='PrivateKey value').props.value,'api-private');await click('Generate and add one server ShortID');assert.equal(area('inbounds').props.value,localBeforePair);await click('Submit REALITY to local Draft');
  const expectedReality=parse(realityBefore.inbounds);Object.assign(expectedReality.at(-1).security.Reality,{Target:'explicit-target',Fingerprint:' stored fp ',PrivateKey:'api-private',PublicKey:'api-public',ShortIDs:['aa','0123456789abcdef']});
  assert.deepEqual(parse(area('inbounds').props.value),expectedReality);for(const group of ['outbounds','core','raw_patch'])assert.equal(area(group).props.value,realityBefore[group]);
  assert.equal(renderer.root.findAll(entry=>entry.props['aria-label']==='Compiled Draft preview').length,0);assert.equal(renderer.root.findAll(entry=>entry.props['aria-label']==='Saved Draft validation').length,0);
  failSave=true;const realitySubmitted=area('inbounds').props.value;await click('Save Draft');assert.equal(area('inbounds').props.value,realitySubmitted);assert.deepEqual(stored.document.inbounds,parse(realityBefore.inbounds));
  failSave=false;await click('Save Draft');assert.deepEqual(stored.document.inbounds,expectedReality);assert.deepEqual(Object.keys(parse(calls.filter(([,o])=>o.method==='PATCH').at(-1)[1].body)),['inbounds']);
  for(const openOriginal of [()=>openBasic(0),openXHTTP,openTransport,openHysteria,openTLS]){
    await openOriginal();await openReality();deferPair=true;await act(async()=>{button('Generate REALITY key pair').props.onClick();});const oldPair=pairRequests.at(-1);const originalSubmit=renderer.root.findAllByType('button').find(entry=>['Submit to local Draft','Submit XHTTP to local Draft','Submit transport to local Draft','Submit Hysteria to local Draft','Submit TLS to local Draft'].includes(entry.children.join('')));await act(async()=>originalSubmit.props.onClick());assert.equal(oldPair.signal.aborted,true);await act(async()=>oldPair.resolve());deferPair=false;assert.equal(realityDialog().length,0);assert.doesNotMatch(area('inbounds').props.value,/late-private/);
  }
  await openReality();await edit('inbounds',area('inbounds').props.value+' ');assert.equal(realityDialog().length,0);
  await click('Load revision history');await act(async()=>{renderer.root.find(entry=>entry.props['aria-label']==='Historical revision').props.onChange({target:{value:'original-history'}});});
  await openReality();await click('Restore selected Document');await click('Confirm restore');assert.equal(realityDialog().length,0);
  await openReality();await click('Reload saved Draft');assert.equal(realityDialog().length,0);
  savedBasicVersion=Number(stored.draft_version);
  console.log('REALITY form -> same local -> original REST Save and original-form invalidation: PASS (HTTP simulated)');
  console.log('TLS form -> same local text -> original REST Save: PASS (component HTTP simulated)');

  // #2174 failure/lifetime integration; real successful generation is vg-proof.
  const vgBaseline = Object.fromEntries(['inbounds','outbounds','core','raw_patch'].map(g=>[g,area(g).props.value]));
  const vgStored = stringify(stored);
  await openBasic(0); await basicChange('decryption action','set'); await basicChange('decryption value','manual-encryption-kept');
  await basicChange('flow action','set'); await basicChange('flow value','manual-flow-kept');
  failPair=true; await click('Generate X25519 VLESS Encryption'); failPair=false;
  assert.match(markup(),/Profile resolver failed.*INTERNAL_ERROR.*req-failure/);
  assert.equal(basicControl('decryption value').props.value,'manual-encryption-kept');
  assert.equal(basicControl('flow value').props.value,'manual-flow-kept');
  for(const [g,value] of Object.entries(vgBaseline))assert.equal(area(g).props.value,value);
  await click('Submit to local Draft'); const vgLocal=area('inbounds').props.value;
  const vgExpected=parse(vgBaseline.inbounds);Object.assign(vgExpected[0].protocol_config,{decryption:'manual-encryption-kept',flow:'manual-flow-kept'});
  assert.deepEqual(parse(vgLocal),vgExpected);
  failSave=true;await click('Save Draft');failSave=false;
  assert.equal(area('inbounds').props.value,vgLocal);assert.equal(stringify(stored),vgStored);
  for(const g of ['outbounds','core','raw_patch'])assert.equal(area(g).props.value,vgBaseline[g]);
  await click('Reload saved Draft');
  const beginVG = async () => {await openBasic(0);deferPair=true;await act(async()=>{button('Generate X25519 VLESS Encryption').props.onClick();});return pairRequests.at(-1);};
  const finishVG = async (request,success=true) => {assert.equal(request.signal.aborted,true);await act(async()=>request.resolve(success));deferPair=false;assert.equal(basicDialog().length,0);assert.doesNotMatch(markup(),/late-private|req-failure/);};
  for(const [action,success] of [['Reload saved Draft',true],['Compile saved Draft',false],['Confirm restore',true],['noop-tls',false]]){
    const request=await beginVG();
    if(action==='noop-tls'){await openTLS();await click('Submit TLS to local Draft');}
    else {if(action==='Confirm restore')await click('Restore selected Document');await click(action);}
    await finishVG(request,success);assert.equal(area('inbounds').props.value,vgBaseline.inbounds);
  }
  const pendingVG=await beginVG();deferSave=true;let vgSave;
  await act(async()=>{vgSave=button('Save Draft').props.onClick();});
  assert.equal(button('Save Draft').props.disabled,true);await finishVG(pendingVG,false);
  await act(async()=>{finishSave();await vgSave;});deferSave=false;
  const apiVG=await beginVG();await act(async()=>swapClient(Object.create(restApiClient)));await finishVG(apiVG);
  await act(async()=>swapClient(restApiClient));
  const nodeVG=await beginVG();await act(async()=>navigate('/nodes/vg-other-node/xray'));await finishVG(nodeVG,false);
  await act(async()=>navigate(`/nodes/${encodeURIComponent(nodeId)}/xray`));
  // Basic Submit and byte-exact no-op continue to invalidate both REALITY guards.
  for(const [kind,label,requests] of [['pair','Generate REALITY key pair',pairRequests],['short','Generate and add one server ShortID',shortIDRequests]]){
    await openReality();if(kind==='pair')deferPair=true;else deferShortID=true;
    await act(async()=>{button(label).props.onClick();});const request=requests.at(-1);
    const before=area('inbounds').props.value;await openBasic(0);await click('Submit to local Draft');
    assert.equal(request.signal.aborted,true);await act(async()=>request.resolve());deferPair=false;deferShortID=false;
    assert.equal(area('inbounds').props.value,before);assert.equal(realityDialog().length,0);
  }
  await click('Load revision history');await act(async()=>{renderer.root.find(e=>e.props['aria-label']==='Historical revision').props.onChange({target:{value:'original-history'}});});
  savedBasicVersion=Number(stored.draft_version);
  console.log('VLESS generation failure/Save-local retention, pending/no-op/Node/API late-result isolation and both REALITY guards: PASS (only failure/late generation HTTP simulated)');

  const openSockopt = async () => { await basicChange('Existing local Sockopt inbound','0'); await click('Edit inbound Sockopt fields'); };
  const sockoptDialog = () => renderer.root.findAll(e=>e.props.role==='dialog'&&e.props['aria-label']==='Edit inbound Sockopt fields');
  const sockoptChange = async (label,value) => changeInDialog('Edit inbound Sockopt fields',label,value);
  const sockoptSet = async (name,value) => { await sockoptChange(`${name} action`,'set'); await sockoptChange(`${name} value`,value); };
  const sockoptBefore = Object.fromEntries(['inbounds','outbounds','core','raw_patch'].map(group=>[group,area(group).props.value]));
  const sockoptCalls = calls.length;
  await openSockopt();await sockoptChange('sockopt action','use');await sockoptSet('mark','-2147483648');await click('Cancel Sockopt edit');
  assert.equal(area('inbounds').props.value,sockoptBefore.inbounds);assert.equal(calls.length,sockoptCalls);
  for(const openOriginal of [()=>openBasic(0),openXHTTP,openTransport,openHysteria,openTLS,openReality]){
    await openOriginal();await openSockopt();
    const originalSubmit=renderer.root.findAllByType('button').find(e=>['Submit to local Draft','Submit XHTTP to local Draft','Submit transport to local Draft','Submit Hysteria to local Draft','Submit TLS to local Draft','Submit REALITY to local Draft'].includes(e.children.join('')));
    await act(async()=>originalSubmit.props.onClick());assert.equal(sockoptDialog().length,0);
  }
  await openSockopt();await sockoptChange('sockopt action','use');await sockoptSet('mark','-2147483648');
  await click('Submit Sockopt to local Draft');const sockoptSubmitted=area('inbounds').props.value;
  const expectedSockopt=parse(sockoptBefore.inbounds);expectedSockopt[0].sockopt.mark=parse('-2147483648');assert.deepEqual(parse(sockoptSubmitted),expectedSockopt);
  for(const group of ['outbounds','core','raw_patch'])assert.equal(area(group).props.value,sockoptBefore[group]);assert.equal(calls.length,sockoptCalls);
  failSave=true;await click('Save Draft');assert.equal(area('inbounds').props.value,sockoptSubmitted);assert.deepEqual(stored.document.inbounds,parse(sockoptBefore.inbounds));
  failSave=false;await click('Save Draft');assert.deepEqual(stored.document.inbounds,expectedSockopt);assert.deepEqual(Object.keys(parse(calls.filter(([,o])=>o.method==='PATCH').at(-1)[1].body)),['inbounds']);
  await openSockopt();await edit('inbounds',area('inbounds').props.value+' ');assert.equal(sockoptDialog().length,0);
  await openSockopt();await click('Reload saved Draft');assert.equal(sockoptDialog().length,0);
  await openSockopt();await click('Load revision history');await act(async()=>renderer.root.find(e=>e.props['aria-label']==='Historical revision').props.onChange({target:{value:'original-history'}}));
  await click('Restore selected Document');await click('Confirm restore');assert.equal(sockoptDialog().length,0);
  savedBasicVersion=Number(stored.draft_version);
  console.log('Sockopt form -> original local/REST Save, failure/other-form/no-op/reload/restore: PASS (HTTP simulated)');

  const finalMaskDialog = () => renderer.root.findAll(e=>e.props.role==='dialog'&&e.props['aria-label']==='Edit inbound FinalMask fields');
  const openFinalMask = async (index=0) => { await basicChange('Existing local FinalMask inbound',String(index));await click('Edit inbound FinalMask fields'); };
  const finalMaskChange = (label,value) => changeInDialog('Edit inbound FinalMask fields',label,value);
  const finalMaskSet = async (name,value) => { await finalMaskChange(`${name} action`,'set');await finalMaskChange(`${name} value`,value); };
  const fmBefore=Object.fromEntries(['inbounds','outbounds','core','raw_patch'].map(group=>[group,area(group).props.value]));
  const fmCalls=calls.length;
  await openFinalMask();await finalMaskChange('final_mask action','use');await finalMaskChange('quicParams action','use');await finalMaskSet('initStreamReceiveWindow','9007199254740993123');await click('Cancel FinalMask edit');
  assert.equal(area('inbounds').props.value,fmBefore.inbounds);assert.equal(calls.length,fmCalls);
  for(const [openOriginal,label] of [[()=>openBasic(0),'Submit to local Draft'],[openXHTTP,'Submit XHTTP to local Draft'],[openTransport,'Submit transport to local Draft'],[openHysteria,'Submit Hysteria to local Draft'],[openTLS,'Submit TLS to local Draft'],[openReality,'Submit REALITY to local Draft'],[openSockopt,'Submit Sockopt to local Draft']]){
    await openOriginal();await openFinalMask();await click(label);assert.equal(finalMaskDialog().length,0);assert.equal(area('inbounds').props.value,fmBefore.inbounds);
  }
  for(const [openOriginal,dialogLabel] of [[()=>openBasic(0),'Edit inbound basic fields'],[openXHTTP,'Edit inbound XHTTP fields'],[openTransport,'Edit inbound transport fields'],[openHysteria,'Edit inbound Hysteria fields'],[openTLS,'Edit inbound TLS fields'],[openReality,'Edit inbound REALITY fields'],[openSockopt,'Edit inbound Sockopt fields']]){
    await openOriginal();await openFinalMask();await click('Submit FinalMask to local Draft');assert.equal(renderer.root.findAll(e=>e.props.role==='dialog'&&e.props['aria-label']===dialogLabel).length,0,`${dialogLabel} remains open after FinalMask no-op`);
  }
  await click('Validate saved Draft');await click('Compile saved Draft');await click('Compare saved Draft with last confirmed applied revision');
  await openReality();await openFinalMask();await click('Submit FinalMask to local Draft');assert.equal(realityDialog().length,0);
  assert.doesNotMatch(markup(),/Final JSON preview|Model validation failed|No centrally confirmed applied revision/);
  await openFinalMask();await finalMaskChange('final_mask action','use');await finalMaskChange('quicParams action','use');await finalMaskSet('initStreamReceiveWindow','9007199254740993123');await click('Submit FinalMask to local Draft');
  const fmExpected=parse(fmBefore.inbounds);fmExpected[0].final_mask.quicParams={initStreamReceiveWindow:parse('9007199254740993123')};
  assert.deepEqual(parse(area('inbounds').props.value),fmExpected);for(const group of ['outbounds','core','raw_patch'])assert.equal(area(group).props.value,fmBefore[group]);
  assert.equal(calls.slice(fmCalls).some(([,o])=>o.method==='PATCH'),false);
  await click('Save Draft');assert.deepEqual(stored.document.inbounds,fmExpected);assert.deepEqual(Object.keys(parse(calls.filter(([,o])=>o.method==='PATCH').at(-1)[1].body)),['inbounds']);
  await openFinalMask();await edit('inbounds',area('inbounds').props.value+' ');assert.equal(finalMaskDialog().length,0);
  await openFinalMask();await click('Reload saved Draft');assert.equal(finalMaskDialog().length,0);
  await openFinalMask();await click('Load revision history');await act(async()=>renderer.root.find(e=>e.props['aria-label']==='Historical revision').props.onChange({target:{value:'original-history'}}));
  await click('Restore selected Document');await click('Confirm restore');assert.equal(finalMaskDialog().length,0);
  await openFinalMask();await basicChange('Existing local FinalMask inbound','1');assert.equal(finalMaskDialog().length,0);
  savedBasicVersion=Number(stored.draft_version);
  console.log('FinalMask form -> original local/REST Save and preview/Diff/other-form/no-op/text/reload/restore invalidation: PASS (HTTP simulated)');
  const proxyDialog = () => renderer.root.findAll(entry => entry.props.role === 'dialog' && entry.props['aria-label'] === 'Edit outbound proxy fields');
  const openProxy = async () => {
    const index = parse(area('outbounds').props.value).findIndex(row => row.protocol === 'socks');
    await basicChange('Existing local SOCKS5 or HTTP outbound', String(index)); await click('Edit outbound proxy fields');
  };
  const proxySet = async (name, value) => {
    await changeInDialog('Edit outbound proxy fields', `${name} action`, 'set');
    await changeInDialog('Edit outbound proxy fields', `${name} value`, value);
  };
  const proxies = parse(area('outbounds').props.value);
  proxies.push({ id: 'socks-existing', tag: 'socks-original', protocol: 'socks', socks: { address: 'old.example', port: 1080, user_level: 0 } });
  proxies.push({ id: 'http-existing', tag: 'http-original', protocol: 'http', http: { address: 'old-http.example', port: 8080, user_level: 0 } });
  await edit('outbounds', stringify(proxies, null, 2));
  await click('Save Draft');
  const otherTexts = Object.fromEntries(['inbounds', 'core', 'raw_patch'].map(group => [group, area(group).props.value]));
  await openProxy(); await proxySet('address', 'new.example'); await proxySet('port', '65535');
  await proxySet('username', 'upstream-user'); await proxySet('password', 'upstream-secret'); await proxySet('user_level', '4294967295');
  await click('Compile saved Draft'); assert.equal(proxyDialog().length, 0); // Original pending action discards open form edits.
  await openProxy(); await proxySet('address', 'new.example'); await proxySet('port', '65535');
  await proxySet('username', 'upstream-user'); await proxySet('password', 'upstream-secret'); await proxySet('user_level', '4294967295');
  const localBeforeProxy = calls.length;
  await click('Submit proxy to local Draft'); assert.equal(calls.length, localBeforeProxy);
  assert.doesNotMatch(markup(), /Final JSON preview/);
  for (const [group, text] of Object.entries(otherTexts)) assert.equal(area(group).props.value, text);
  const submittedProxy = area('outbounds').props.value;
  failSave = true; await click('Save Draft'); assert.equal(area('outbounds').props.value, submittedProxy);
  failSave = false; await click('Save Draft'); assert.deepEqual(Object.keys(parse(calls.at(-1)[1].body)), ['outbounds']);
  assert.deepEqual(parse(area('outbounds').props.value).find(row => row.protocol === 'socks').socks,
    parse('{"address":"new.example","port":65535,"user_level":4294967295,"username":"upstream-user","password":"upstream-secret"}'));
  const originals = [
    [() => openBasic(0), 'Submit to local Draft', 'Edit inbound basic fields'],
    [openXHTTP, 'Submit XHTTP to local Draft', 'Edit inbound XHTTP fields'],
    [openTransport, 'Submit transport to local Draft', 'Edit inbound transport fields'],
    [openHysteria, 'Submit Hysteria to local Draft', 'Edit inbound Hysteria fields'],
    [openTLS, 'Submit TLS to local Draft', 'Edit inbound TLS fields'],
    [openReality, 'Submit REALITY to local Draft', 'Edit inbound REALITY fields'],
    [openSockopt, 'Submit Sockopt to local Draft', 'Edit inbound Sockopt fields'],
    [openFinalMask, 'Submit FinalMask to local Draft', 'Edit inbound FinalMask fields'],
  ];
  for (const [openOriginal, submit, dialogLabel] of originals) {
    await openProxy(); await proxySet('address', 'stale-proxy'); await openOriginal();
    await click(submit); assert.equal(proxyDialog().length, 0, `${submit} no-op must invalidate proxy`);
    await openOriginal(); await openProxy(); await click('Submit proxy to local Draft');
    assert.equal(renderer.root.findAll(entry => entry.props.role === 'dialog' && entry.props['aria-label'] === dialogLabel).length, 0,
      `Proxy no-op must invalidate ${dialogLabel}`);
    assert.equal(area('outbounds').props.value, submittedProxy);
  }
  await openReality(); deferPair = true; await act(async () => { button('Generate REALITY key pair').props.onClick(); });
  const proxyPair = pairRequests.at(-1); await openProxy(); await click('Submit proxy to local Draft');
  assert.equal(proxyPair.signal.aborted, true); await act(async () => proxyPair.resolve()); deferPair = false;
  assert.doesNotMatch(area('inbounds').props.value, /late-private/);
  for (const group of ['inbounds', 'outbounds']) {
    await openProxy(); await proxySet('address', 'stale-text'); await edit(group, area(group).props.value);
    assert.equal(proxyDialog().length, 0, `${group} no-op manual edit invalidates proxy`);
  }
  await openProxy(); await edit('core', area('core').props.value); await edit('raw_patch', area('raw_patch').props.value);
  assert.equal(proxyDialog().length, 1); await click('Cancel proxy edit');
  for (const action of ['Save Draft', 'Reload saved Draft']) {
    await openProxy(); await proxySet('address', 'stale-action'); await click(action); assert.equal(proxyDialog().length, 0);
  }
  await openProxy(); await click('Restore selected Document'); await click('Confirm restore'); assert.equal(proxyDialog().length, 0);
  savedBasicVersion = Number(stored.draft_version);
  console.log('Outbound proxy -> original local/Save, all eight forms reciprocal no-op and generation/text/pending/reload/restore isolation: PASS (HTTP simulated)');

  const directDialog = () => renderer.root.findAll(e => e.props.role === 'dialog' && e.props['aria-label'] === 'Edit outbound direct fields');
  const openDirect = async (protocol = 'freedom') => {
    const index = parse(area('outbounds').props.value).findIndex(row => row.protocol === protocol && (protocol !== 'blackhole' || row.id === 'blackhole-existing'));
    await basicChange('Existing local Freedom or Blackhole outbound', String(index));
    assert.ok(index >= 0, `Missing ${protocol} in current local text`);
    assert.equal(button('Edit outbound direct fields').props.disabled, false, markup().match(/Cannot edit direct fields[^\]]*/)?.[0]);
    await click('Edit outbound direct fields');
  };
  const directChange = (label, value) => changeInDialog('Edit outbound direct fields', label, value);
  const directSet = async (name, value) => { await directChange(`${name} action`, 'set'); await directChange(`${name} value`, value); };
  const directRows = parse(area('outbounds').props.value);
  directRows.push({ id: 'blackhole-existing', tag: 'block', protocol: 'blackhole', blackhole: { response: { type: 'none' } } });
  await edit('outbounds', stringify(directRows, null, 2)); await click('Save Draft');
  const beforeDirect = Object.fromEntries(['inbounds', 'outbounds', 'core', 'raw_patch'].map(group => [group, area(group).props.value]));
  await openDirect(); await directSet('redirect', 'cancelled-direct'); await click('Cancel direct edit');
  assert.equal(area('outbounds').props.value, beforeDirect.outbounds);
  await click('Compile saved Draft'); await click('Compare saved Draft with last confirmed applied revision');
  await openDirect(); await directSet('redirect', ' authored:443 '); await directSet('user_level', '4294967295');
  const httpBeforeDirect = calls.length;
  await click('Submit direct to local Draft'); assert.equal(calls.length, httpBeforeDirect);
  assert.doesNotMatch(markup(), /Final JSON preview|No confirmed applied revision/);
  const submittedDirect = area('outbounds').props.value;
  const expectedDirect = parse(beforeDirect.outbounds); expectedDirect.find(row => row.protocol === 'freedom').freedom.redirect = ' authored:443 ';
  expectedDirect.find(row => row.protocol === 'freedom').freedom.user_level = parse('4294967295');
  assert.deepEqual(parse(submittedDirect), expectedDirect);
  for (const group of ['inbounds', 'core', 'raw_patch']) assert.equal(area(group).props.value, beforeDirect[group]);
  failSave = true; await click('Save Draft'); assert.equal(area('outbounds').props.value, submittedDirect);
  assert.deepEqual(stored.document.outbounds, parse(beforeDirect.outbounds));
  failSave = false; await click('Save Draft'); assert.deepEqual(Object.keys(parse(calls.at(-1)[1].body)), ['outbounds']);
  for (const [openOriginal, submitLabel, dialogLabel] of [...originals, [openProxy, 'Submit proxy to local Draft', 'Edit outbound proxy fields']]) {
    await openDirect(); await directSet('redirect', 'stale-direct'); await openOriginal(); await click(submitLabel);
    assert.equal(directDialog().length, 0, `${submitLabel} no-op must invalidate direct`);
    await openOriginal(); await openDirect(); await click('Submit direct to local Draft');
    assert.equal(renderer.root.findAll(e => e.props.role === 'dialog' && e.props['aria-label'] === dialogLabel).length, 0,
      `Direct no-op must invalidate ${dialogLabel}`);
    assert.equal(area('outbounds').props.value, submittedDirect);
  }
  await openReality(); deferPair = true; await act(async () => { button('Generate REALITY key pair').props.onClick(); });
  const directPair = pairRequests.at(-1); await openDirect(); await click('Submit direct to local Draft');
  assert.equal(directPair.signal.aborted, true); await act(async () => directPair.resolve()); deferPair = false;
  for (const group of ['inbounds', 'outbounds']) {
    await openDirect(); await directSet('redirect', 'stale-text-direct'); await edit(group, area(group).props.value); assert.equal(directDialog().length, 0);
  }
  await openDirect(); await edit('core', area('core').props.value); await edit('raw_patch', area('raw_patch').props.value);
  assert.equal(directDialog().length, 1); await click('Cancel direct edit');
  await openDirect('blackhole'); await directChange('response action', 'use'); await directSet('response.type', 'http');
  await click('Submit direct to local Draft'); await click('Save Draft');
  assert.equal(stored.document.outbounds.find(row => row.id === 'blackhole-existing').blackhole.response.type, 'http');
  for (const action of ['Validate saved Draft', 'Compile saved Draft', 'Save Draft', 'Reload saved Draft']) {
    await openDirect(); await directSet('redirect', 'stale-action-direct'); await click(action); assert.equal(directDialog().length, 0);
  }
  await openDirect(); await click('Restore selected Document'); await click('Confirm restore'); assert.equal(directDialog().length, 0);
  savedBasicVersion = Number(stored.draft_version);
  console.log('Outbound direct -> original local/Save and failure retention; all nine old forms reciprocal no-op, generation/text/pending/reload/restore isolation: PASS (HTTP simulated)');

  const wireGuardDialog = () => renderer.root.findAll(e => e.props.role === 'dialog' && e.props['aria-label'] === 'Edit outbound WireGuard fields');
  const wireGuardRow = { id: 'wg-existing', tag: 'wg-kept', protocol: 'wireguard', wireguard: {
    private_key: 'stored-private', addresses: ['old-address'], peers: [{ endpoint: 'old:1', public_key: 'stored-public' }],
    reserved: 'AQID', mtu: 1400, interface: 'hint-kept', workers: parse('2.370'), unknown: parse('9007199254740993123'),
  } };
  const wgRows = parse(area('outbounds').props.value); wgRows.push(wireGuardRow);
  await edit('outbounds', stringify(wgRows, null, 2)); await click('Save Draft');
  const openWireGuard = async () => {
    const index = parse(area('outbounds').props.value).findIndex(row => row.id === 'wg-existing');
    await basicChange('Existing local WireGuard outbound', String(index)); await click('Edit outbound WireGuard fields');
  };
  const wireGuardChange = (label, value) => changeInDialog('Edit outbound WireGuard fields', label, value);
  const wireGuardSet = async (name, value) => { await wireGuardChange(`${name} action`, 'set'); await wireGuardChange(`${name} value`, value); };
  const wgBefore = Object.fromEntries(['inbounds','outbounds','core','raw_patch'].map(group => [group, area(group).props.value]));
  await openWireGuard(); await wireGuardSet('private_key', 'cancelled-private'); await click('Cancel WireGuard edit');
  assert.equal(area('outbounds').props.value, wgBefore.outbounds);
  await openWireGuard(); await wireGuardSet('private_key', 'authored-private'); await wireGuardSet('reserved', '0,255,1'); await wireGuardSet('mtu', '-1');
  await wireGuardChange('addresses action', 'use'); await wireGuardChange('addresses row 1', ' raw address ');
  await wireGuardChange('peers action', 'use'); await wireGuardSet('endpoint', '');
  const beforeWGCalls = calls.length;
  await click('Submit WireGuard to local Draft'); assert.equal(calls.length, beforeWGCalls);
  const submittedWireGuard = area('outbounds').props.value, wgExpected = parse(wgBefore.outbounds);
  Object.assign(wgExpected.at(-1).wireguard, { private_key: 'authored-private', reserved: 'AP8B', mtu: parse('-1'), addresses: [' raw address '] });
  wgExpected.at(-1).wireguard.peers[0].endpoint = '';
  assert.deepEqual(parse(submittedWireGuard), wgExpected);
  for (const group of ['inbounds','core','raw_patch']) assert.equal(area(group).props.value, wgBefore[group]);
  failSave = true; await click('Save Draft'); assert.equal(area('outbounds').props.value, submittedWireGuard);
  assert.deepEqual(stored.document.outbounds, parse(wgBefore.outbounds));
  failSave = false; await click('Save Draft'); assert.deepEqual(Object.keys(parse(calls.at(-1)[1].body)), ['outbounds']);
  const originalForms = [...originals, [openProxy, 'Submit proxy to local Draft', 'Edit outbound proxy fields'],
    [openDirect, 'Submit direct to local Draft', 'Edit outbound direct fields']];
  for (const [openOriginal, submitLabel, dialogLabel] of originalForms) {
    await openWireGuard(); await wireGuardSet('private_key', 'stale-private'); await openOriginal(); await click(submitLabel);
    assert.equal(wireGuardDialog().length, 0, `${submitLabel} no-op must invalidate WireGuard`);
    await openOriginal(); await openWireGuard(); await click('Submit WireGuard to local Draft');
    assert.equal(renderer.root.findAll(e => e.props.role === 'dialog' && e.props['aria-label'] === dialogLabel).length, 0,
      `WireGuard no-op must invalidate ${dialogLabel}`);
    assert.equal(area('outbounds').props.value, submittedWireGuard);
  }
  await openReality(); deferPair = true; await act(async () => { button('Generate REALITY key pair').props.onClick(); });
  const wgPair = pairRequests.at(-1); await openWireGuard(); await click('Submit WireGuard to local Draft');
  assert.equal(wgPair.signal.aborted, true); await act(async () => wgPair.resolve()); deferPair = false;
  for (const group of ['inbounds','outbounds']) {
    await openWireGuard(); await wireGuardSet('mtu', '99'); await edit(group, area(group).props.value); assert.equal(wireGuardDialog().length, 0);
  }
  await openWireGuard(); await edit('core', area('core').props.value); await edit('raw_patch', area('raw_patch').props.value);
  assert.equal(wireGuardDialog().length, 1); await click('Cancel WireGuard edit');
  for (const action of ['Save Draft','Compile saved Draft','Reload saved Draft']) {
    await openWireGuard(); await wireGuardSet('private_key', 'stale-action-private'); await click(action); assert.equal(wireGuardDialog().length, 0);
  }
  await openWireGuard(); await click('Restore selected Document'); await click('Confirm restore'); assert.equal(wireGuardDialog().length, 0);
  assert.equal(stringify(runtime), runtimeBefore);
  savedBasicVersion = Number(stored.draft_version);
  console.log('WireGuard -> original local/Save and failure retention; all 10 original forms reciprocal no-op, generation/text/pending/reload/restore isolation: PASS (HTTP simulated)');

  const outboundHYDialog = () => renderer.root.findAll(e => e.props.role === 'dialog' && e.props['aria-label'] === 'Edit outbound Hysteria2 fields');
  const hyRows = parse(area('outbounds').props.value); hyRows.push({id:'hy2-existing',tag:'hy2-kept',protocol:'hysteria2',hysteria2:{version:2,address:'old.example',port:443,transport:{Kind:'hysteria',Hysteria:{Version:2,UDPIdleTimeout:60,Auth:'hidden-upstream'}},security:{Kind:'tls',TLS:{}}}});
  await edit('outbounds', stringify(hyRows,null,2)); await click('Save Draft');
  const openOutboundHY = async () => {
    const index=parse(area('outbounds').props.value).findIndex(row=>row.id==='hy2-existing');
    await basicChange('Existing local Hysteria2 outbound',String(index)); await click('Edit outbound Hysteria2 fields');
  };
  const hySet = async (name,value) => { await changeInDialog('Edit outbound Hysteria2 fields',`${name} action`,'set'); await changeInDialog('Edit outbound Hysteria2 fields',`${name} value`,value); };
  const beforeHY=Object.fromEntries(['inbounds','outbounds','core','raw_patch'].map(group=>[group,area(group).props.value]));
  await openOutboundHY(); await hySet('Auth','cancelled'); await click('Cancel Hysteria2 edit'); assert.equal(area('outbounds').props.value,beforeHY.outbounds);
  await openOutboundHY(); for(const [name,value] of Object.entries({address:'new.example',port:'8443',Auth:' raw upstream ',UDPIdleTimeout:'0'})) await hySet(name,value);
  const hyCalls=calls.length; await click('Submit Hysteria2 to local Draft'); assert.equal(calls.length,hyCalls);
  const submittedHY=area('outbounds').props.value, expectedHY=parse(beforeHY.outbounds), endpointHY=expectedHY.at(-1).hysteria2;
  Object.assign(endpointHY,{address:'new.example',port:parse('8443')}); Object.assign(endpointHY.transport.Hysteria,{Auth:' raw upstream ',UDPIdleTimeout:parse('0')});
  assert.deepEqual(parse(submittedHY),expectedHY); for(const group of ['inbounds','core','raw_patch']) assert.equal(area(group).props.value,beforeHY[group]);
  failSave=true; await click('Save Draft'); assert.equal(area('outbounds').props.value,submittedHY);
  failSave=false; await click('Save Draft'); assert.deepEqual(Object.keys(parse(calls.at(-1)[1].body)),['outbounds']);
  for(const [openOriginal,submitLabel,dialogLabel] of [...originalForms,[openWireGuard,'Submit WireGuard to local Draft','Edit outbound WireGuard fields']]) {
    await openOutboundHY(); await hySet('Auth','stale'); await openOriginal(); await click(submitLabel); assert.equal(outboundHYDialog().length,0,submitLabel);
    await openOriginal(); await openOutboundHY(); await click('Submit Hysteria2 to local Draft');
    assert.equal(renderer.root.findAll(e=>e.props.role==='dialog'&&e.props['aria-label']===dialogLabel).length,0,dialogLabel);
    assert.equal(area('outbounds').props.value,submittedHY);
  }
  await openReality(); deferPair=true; await act(async()=>{button('Generate REALITY key pair').props.onClick();});
  const hyPair=pairRequests.at(-1); await openOutboundHY(); await click('Submit Hysteria2 to local Draft');
  assert.equal(hyPair.signal.aborted,true); await act(async()=>hyPair.resolve()); deferPair=false;
  await openReality(); deferShortID=true; await act(async()=>{button('Generate and add one server ShortID').props.onClick();});
  const hyShortID=shortIDRequests.at(-1); await openOutboundHY(); await click('Submit Hysteria2 to local Draft');
  assert.equal(hyShortID.signal.aborted,true); await act(async()=>hyShortID.resolve()); deferShortID=false;
  assert.doesNotMatch(area('inbounds').props.value,/fedcba9876543210/);
  for(const group of ['inbounds','outbounds']) { await openOutboundHY(); await hySet('Auth','stale-text'); await edit(group,area(group).props.value); assert.equal(outboundHYDialog().length,0); }
  await openOutboundHY(); await edit('core',area('core').props.value); await edit('raw_patch',area('raw_patch').props.value); assert.equal(outboundHYDialog().length,1); await click('Cancel Hysteria2 edit');
  for(const action of ['Save Draft','Compile saved Draft','Reload saved Draft']) { await openOutboundHY(); await hySet('Auth','stale-action'); await click(action); assert.equal(outboundHYDialog().length,0); }
  await openOutboundHY(); await click('Restore selected Document'); await click('Confirm restore'); assert.equal(outboundHYDialog().length,0);
  savedBasicVersion=Number(stored.draft_version);
  console.log('Hysteria2 outbound -> local/Save, twelve forms reciprocal no-op, original generation/text/pending/reload/restore: PASS (HTTP simulated)');

  const outboundTLSDlg = () => renderer.root.findAll(e => e.props.role === 'dialog' && e.props['aria-label'] === 'Edit outbound Hysteria2 TLS fields');
  const openOutboundTLS = async () => {
    const index = parse(area('outbounds').props.value).findIndex(row => row.id === 'hy2-existing');
    await basicChange('Existing local Hysteria2 TLS outbound', String(index)); await click('Edit outbound Hysteria2 TLS fields');
  };
  const outboundTLSSet = async (name, value) => {
    await changeInDialog('Edit outbound Hysteria2 TLS fields', `${name} action`, 'set');
    await changeInDialog('Edit outbound Hysteria2 TLS fields', `${name} value`, String(value));
  };
  const tlsOutBefore = Object.fromEntries(['inbounds','outbounds','core','raw_patch'].map(group => [group,area(group).props.value]));
  await openOutboundTLS(); await outboundTLSSet('ServerName','cancelled'); await click('Cancel Hysteria2 TLS edit');
  assert.equal(area('outbounds').props.value,tlsOutBefore.outbounds);
  await openOutboundTLS(); await outboundTLSSet('ServerName',' authored name '); await outboundTLSSet('AllowInsecure',true);
  await outboundTLSSet('PinnedPeerCertSHA256',' authored pin ');
  const tlsOutCalls = calls.length; await click('Submit Hysteria2 TLS to local Draft'); assert.equal(calls.length,tlsOutCalls);
  const submittedOutboundTLS = area('outbounds').props.value, expectedOutboundTLS = parse(tlsOutBefore.outbounds);
  Object.assign(expectedOutboundTLS.at(-1).hysteria2.security.TLS,{ServerName:' authored name ',AllowInsecure:true,PinnedPeerCertSHA256:' authored pin '});
  assert.deepEqual(parse(submittedOutboundTLS),expectedOutboundTLS);
  for(const group of ['inbounds','core','raw_patch']) assert.equal(area(group).props.value,tlsOutBefore[group]);
  failSave = true; await click('Save Draft'); assert.equal(area('outbounds').props.value,submittedOutboundTLS);
  failSave = false; await click('Save Draft'); assert.deepEqual(Object.keys(parse(calls.at(-1)[1].body)),['outbounds']);
  for(const [openOriginal,submitLabel,dialogLabel] of [...originalForms,[openWireGuard,'Submit WireGuard to local Draft','Edit outbound WireGuard fields'],[openOutboundHY,'Submit Hysteria2 to local Draft','Edit outbound Hysteria2 fields']]) {
    await openOutboundTLS(); await outboundTLSSet('ServerName','stale'); await openOriginal(); await click(submitLabel);
    assert.equal(outboundTLSDlg().length,0,`${submitLabel} no-op must invalidate outbound TLS`);
    await openOriginal(); await openOutboundTLS(); await click('Submit Hysteria2 TLS to local Draft');
    assert.equal(renderer.root.findAll(e=>e.props.role==='dialog'&&e.props['aria-label']===dialogLabel).length,0,dialogLabel);
    assert.equal(area('outbounds').props.value,submittedOutboundTLS);
  }
  for(const [deferName,generate,requests] of [['pair','Generate REALITY key pair',pairRequests],['short','Generate and add one server ShortID',shortIDRequests]]) {
    await openReality(); if(deferName==='pair')deferPair=true;else deferShortID=true;
    await act(async()=>{button(generate).props.onClick();});const request=requests.at(-1);
    await openOutboundTLS();await click('Submit Hysteria2 TLS to local Draft');assert.equal(request.signal.aborted,true);
    await act(async()=>request.resolve());if(deferName==='pair')deferPair=false;else deferShortID=false;
  }
  assert.doesNotMatch(area('inbounds').props.value,/late-private|fedcba9876543210/);
  for(const group of ['inbounds','outbounds']){await openOutboundTLS();await outboundTLSSet('ServerName','stale-text');await edit(group,area(group).props.value);assert.equal(outboundTLSDlg().length,0);}
  await openOutboundTLS();await edit('core',area('core').props.value);await edit('raw_patch',area('raw_patch').props.value);
  assert.equal(outboundTLSDlg().length,1);await click('Cancel Hysteria2 TLS edit');
  for(const action of ['Save Draft','Compile saved Draft','Reload saved Draft']){await openOutboundTLS();await outboundTLSSet('ServerName','stale-action');await click(action);assert.equal(outboundTLSDlg().length,0);}
  await openOutboundTLS();await click('Restore selected Document');await click('Confirm restore');assert.equal(outboundTLSDlg().length,0);
  savedBasicVersion=Number(stored.draft_version);
  console.log('Hysteria2 outbound TLS -> local/Save, thirteen forms reciprocal no-op, original generation/text/pending/reload/restore: PASS (HTTP simulated)');

  const outboundFMDlg = () => renderer.root.findAll(e => e.props.role === 'dialog' && e.props['aria-label'] === 'Edit outbound Hysteria2 FinalMask fields');
  const openOutboundFM = async () => {
    const index = parse(area('outbounds').props.value).findIndex(row => row.id === 'hy2-existing');
    await basicChange('Existing local FinalMask outbound', String(index)); await click('Edit outbound FinalMask fields');
  };
  const outboundFMChange = (name,value) => changeInDialog('Edit outbound Hysteria2 FinalMask fields',name,value);
  const outboundFMSet = async value => {
    await outboundFMChange('final_mask action','use');await outboundFMChange('quicParams action','use');
    await outboundFMChange('congestion action','set');await outboundFMChange('congestion value',value);
  };
  const fmOutBefore = Object.fromEntries(['inbounds','outbounds','core','raw_patch'].map(group=>[group,area(group).props.value]));
  await openOutboundFM();await outboundFMSet('cancelled');await click('Cancel Hysteria2 FinalMask edit');assert.equal(area('outbounds').props.value,fmOutBefore.outbounds);
  await click('Compile saved Draft');await click('Compare saved Draft with last confirmed applied revision');
  await openOutboundFM();await outboundFMSet('bbr');const outFMCalls=calls.length;
  await click('Submit Hysteria2 FinalMask to local Draft');assert.equal(calls.length,outFMCalls);
  assert.equal(renderer.root.findAll(e=>e.props['aria-label']==='Compiled Draft preview'||e.props['aria-label']==='Draft versus applied revision').length,0);
  const submittedOutboundFM=area('outbounds').props.value,expectedOutboundFM=parse(fmOutBefore.outbounds);
  expectedOutboundFM.at(-1).hysteria2.final_mask={quicParams:{congestion:'bbr'}};
  assert.deepEqual(parse(submittedOutboundFM),expectedOutboundFM);
  for(const group of ['inbounds','core','raw_patch'])assert.equal(area(group).props.value,fmOutBefore[group]);
  failSave=true;await click('Save Draft');assert.equal(area('outbounds').props.value,submittedOutboundFM);
  failSave=false;await click('Save Draft');assert.deepEqual(Object.keys(parse(calls.at(-1)[1].body)),['outbounds']);
  for(const [openOriginal,submitLabel,dialogLabel] of [...originalForms,
    [openWireGuard,'Submit WireGuard to local Draft','Edit outbound WireGuard fields'],
    [openOutboundHY,'Submit Hysteria2 to local Draft','Edit outbound Hysteria2 fields'],
    [openOutboundTLS,'Submit Hysteria2 TLS to local Draft','Edit outbound Hysteria2 TLS fields']]){
    await openOutboundFM();await outboundFMSet('stale');await openOriginal();await click(submitLabel);
    assert.equal(outboundFMDlg().length,0,`${submitLabel} no-op must invalidate outbound FinalMask`);
    await openOriginal();await openOutboundFM();await click('Submit Hysteria2 FinalMask to local Draft');
    assert.equal(renderer.root.findAll(e=>e.props.role==='dialog'&&e.props['aria-label']===dialogLabel).length,0,dialogLabel);
    assert.equal(area('outbounds').props.value,submittedOutboundFM);
  }
  for(const [deferName,generate,requests] of [['pair','Generate REALITY key pair',pairRequests],['short','Generate and add one server ShortID',shortIDRequests]]){
    await openReality();if(deferName==='pair')deferPair=true;else deferShortID=true;
    await act(async()=>{button(generate).props.onClick();});const request=requests.at(-1);
    await openOutboundFM();await click('Submit Hysteria2 FinalMask to local Draft');assert.equal(request.signal.aborted,true);
    await act(async()=>request.resolve());if(deferName==='pair')deferPair=false;else deferShortID=false;
  }
  assert.doesNotMatch(area('inbounds').props.value,/late-private|fedcba9876543210/);
  for(const group of ['inbounds','outbounds']){await openOutboundFM();await outboundFMSet('stale-text');await edit(group,area(group).props.value);assert.equal(outboundFMDlg().length,0);}
  await openOutboundFM();await edit('core',area('core').props.value);await edit('raw_patch',area('raw_patch').props.value);
  assert.equal(outboundFMDlg().length,1);await click('Cancel Hysteria2 FinalMask edit');
  for(const action of ['Save Draft','Compile saved Draft','Reload saved Draft']){await openOutboundFM();await outboundFMSet('stale-action');await click(action);assert.equal(outboundFMDlg().length,0);}
  await openOutboundFM();await click('Restore selected Document');await click('Confirm restore');assert.equal(outboundFMDlg().length,0);
  savedBasicVersion=Number(stored.draft_version);
  console.log('Hysteria2 outbound nested FinalMask -> local/Save, fourteen forms reciprocal no-op, generation/text/pending/reload/restore: PASS (HTTP simulated)');

  const outboundSODlg = () => renderer.root.findAll(e => e.props.role === 'dialog' && e.props['aria-label'] === 'Edit outbound Sockopt fields');
  const openOutboundSO = async () => {
    const index = parse(area('outbounds').props.value).findIndex(row => row.id === 'hy2-existing');
    await basicChange('Existing local Sockopt outbound', String(index)); await click('Edit outbound Sockopt fields');
  };
  const outboundSOChange = (name, value) => changeInDialog('Edit outbound Sockopt fields', name, value);
  const outboundSOSet = async value => {
    await outboundSOChange('sockopt action', 'use'); await outboundSOChange('mark action', 'set'); await outboundSOChange('mark value', value);
  };
  const submitOutboundSO = async () => { await act(async () => outboundSODlg()[0].findAllByType('button').find(e => e.children.join('') === 'Submit Sockopt to local Draft').props.onClick()); };
  const openFreedomSO = async () => {
    const index = parse(area('outbounds').props.value).findIndex(row => row.protocol === 'freedom');
    await basicChange('Existing local Sockopt outbound', String(index)); await click('Edit outbound Sockopt fields');
  };
  const beforeOutboundSO = Object.fromEntries(['inbounds','outbounds','core','raw_patch'].map(group => [group, area(group).props.value]));
  await openFreedomSO(); await outboundSOSet('111'); await click('Cancel Sockopt edit'); assert.equal(area('outbounds').props.value, beforeOutboundSO.outbounds);
  await click('Compile saved Draft'); await click('Compare saved Draft with last confirmed applied revision');
  await openFreedomSO(); await outboundSOSet('-2147483648'); const outboundSOCalls = calls.length;
  await submitOutboundSO(); assert.equal(calls.length, outboundSOCalls);
  assert.equal(renderer.root.findAll(e => e.props['aria-label'] === 'Compiled Draft preview' || e.props['aria-label'] === 'Draft versus applied revision').length, 0);
  const submittedOutboundSO = area('outbounds').props.value, expectedOutboundSO = parse(beforeOutboundSO.outbounds);
  expectedOutboundSO.find(row => row.protocol === 'freedom').sockopt = { ...expectedOutboundSO.find(row => row.protocol === 'freedom').sockopt, mark: parse('-2147483648') };
  assert.deepEqual(parse(submittedOutboundSO), expectedOutboundSO);
  for (const group of ['inbounds','core','raw_patch']) assert.equal(area(group).props.value, beforeOutboundSO[group]);
  failSave = true; await click('Save Draft'); assert.equal(area('outbounds').props.value, submittedOutboundSO); assert.deepEqual(stored.document.outbounds, parse(beforeOutboundSO.outbounds));
  failSave = false; await click('Save Draft'); assert.deepEqual(Object.keys(parse(calls.at(-1)[1].body)), ['outbounds']);
  const beforeSONoops = calls.length;
  for (const [openOriginal, submitLabel, dialogLabel] of [...originalForms,
    [openWireGuard,'Submit WireGuard to local Draft','Edit outbound WireGuard fields'],
    [openOutboundHY,'Submit Hysteria2 to local Draft','Edit outbound Hysteria2 fields'],
    [openOutboundTLS,'Submit Hysteria2 TLS to local Draft','Edit outbound Hysteria2 TLS fields'],
    [openOutboundFM,'Submit Hysteria2 FinalMask to local Draft','Edit outbound Hysteria2 FinalMask fields']]) {
    await openFreedomSO(); await outboundSOSet('222'); await openOriginal(); await click(submitLabel);
    assert.equal(outboundSODlg().length, 0, `${submitLabel} no-op must invalidate outbound Sockopt`);
    await openOriginal(); await openFreedomSO(); await submitOutboundSO();
    assert.equal(renderer.root.findAll(e => e.props.role === 'dialog' && e.props['aria-label'] === dialogLabel).length, 0, `Sockopt no-op invalidates ${dialogLabel}`);
    assert.equal(area('outbounds').props.value, submittedOutboundSO);
  }
  assert.equal(calls.length, beforeSONoops, 'form no-ops send no HTTP');
  for (const [deferName, generate, requests] of [['pair','Generate REALITY key pair',pairRequests],['short','Generate and add one server ShortID',shortIDRequests]]) {
    await openReality(); if (deferName === 'pair') deferPair = true; else deferShortID = true;
    await act(async () => { button(generate).props.onClick(); }); const request = requests.at(-1);
    await openFreedomSO(); await submitOutboundSO(); assert.equal(request.signal.aborted, true);
    await act(async () => request.resolve()); if (deferName === 'pair') deferPair = false; else deferShortID = false;
  }
  assert.doesNotMatch(area('inbounds').props.value, /late-private|fedcba9876543210/);
  for (const group of ['inbounds','outbounds']) { await openFreedomSO(); await outboundSOSet('333'); await edit(group, area(group).props.value); assert.equal(outboundSODlg().length, 0); }
  await openFreedomSO(); await edit('core', area('core').props.value); await edit('raw_patch', area('raw_patch').props.value);
  assert.equal(outboundSODlg().length, 1); await click('Cancel Sockopt edit');
  for (const action of ['Save Draft','Compile saved Draft','Reload saved Draft']) { await openFreedomSO(); await outboundSOSet('444'); await click(action); assert.equal(outboundSODlg().length, 0); }
  await openFreedomSO(); await click('Restore selected Document'); await click('Confirm restore'); assert.equal(outboundSODlg().length, 0);
  savedBasicVersion = Number(stored.draft_version);
  console.log('Outbound Sockopt -> original local/Save failure retention, fifteen forms reciprocal no-op, generation/text/pending/reload/restore: PASS (HTTP simulated)');

  const muxDlg = () => renderer.root.findAll(e => e.props.role === 'dialog' && e.props['aria-label'] === 'Edit outbound Mux fields');
  const openMux = async () => {
    const index = parse(area('outbounds').props.value).findIndex(row => row.id === 'hy2-existing');
    await basicChange('Existing local Mux outbound', String(index)); await click('Edit outbound Mux fields');
  };
  const muxChange = (name, value) => changeInDialog('Edit outbound Mux fields', name, value);
  const muxSet = async value => { await muxChange('mux action','use'); await muxChange('concurrency action','set'); await muxChange('concurrency value',value); };
  const beforeMux = Object.fromEntries(['inbounds','outbounds','core','raw_patch'].map(group => [group,area(group).props.value]));
  await openMux(); await muxSet('123'); await click('Cancel Mux edit'); assert.equal(area('outbounds').props.value,beforeMux.outbounds);
  await click('Validate saved Draft'); await click('Compile saved Draft'); await click('Compare saved Draft with last confirmed applied revision');
  await openMux(); await muxSet('-32768'); const muxCalls = calls.length; await click('Submit Mux to local Draft'); assert.equal(calls.length,muxCalls);
  assert.equal(renderer.root.findAll(e => ['Compiled Draft preview','Draft versus applied revision','Saved Draft validation'].includes(e.props['aria-label'])).length,0);
  const submittedMux = area('outbounds').props.value, expectedMux = parse(beforeMux.outbounds);
  expectedMux.find(row => row.id === 'hy2-existing').mux = {...expectedMux.find(row => row.id === 'hy2-existing').mux,concurrency:parse('-32768')};
  assert.deepEqual(parse(submittedMux),expectedMux);
  for(const group of ['inbounds','core','raw_patch'])assert.equal(area(group).props.value,beforeMux[group]);
  failSave=true;await click('Save Draft');assert.equal(area('outbounds').props.value,submittedMux);assert.deepEqual(stored.document.outbounds,parse(beforeMux.outbounds));
  failSave=false;await click('Save Draft');assert.deepEqual(Object.keys(parse(calls.at(-1)[1].body)),['outbounds']);
  const beforeMuxNoops=calls.length;
  const muxOriginals=[...originalForms,
    [openWireGuard,'Submit WireGuard to local Draft','Edit outbound WireGuard fields'],
    [openOutboundHY,'Submit Hysteria2 to local Draft','Edit outbound Hysteria2 fields'],
    [openOutboundTLS,'Submit Hysteria2 TLS to local Draft','Edit outbound Hysteria2 TLS fields'],
    [openOutboundFM,'Submit Hysteria2 FinalMask to local Draft','Edit outbound Hysteria2 FinalMask fields'],
    [openOutboundSO,'Submit Sockopt to local Draft','Edit outbound Sockopt fields']];
  assert.equal(muxOriginals.length,15);
  for(const [openOriginal,submitLabel,dialogLabel] of muxOriginals){
    await openMux();await muxSet('222');await openOriginal();
    const originalDlg=renderer.root.find(e=>e.props.role==='dialog'&&e.props['aria-label']===dialogLabel);
    await act(async()=>originalDlg.findAllByType('button').find(e=>e.children.join('')===submitLabel).props.onClick());
    assert.equal(muxDlg().length,0,`${submitLabel} no-op invalidates Mux`);
    await openOriginal();await openMux();await click('Submit Mux to local Draft');
    assert.equal(renderer.root.findAll(e=>e.props.role==='dialog'&&e.props['aria-label']===dialogLabel).length,0,`Mux no-op invalidates ${dialogLabel}`);
    assert.equal(area('outbounds').props.value,submittedMux);
  }
  assert.equal(calls.length,beforeMuxNoops,'no-op forms send no HTTP');
  for(const [deferName,generate,requests] of [['pair','Generate REALITY key pair',pairRequests],['short','Generate and add one server ShortID',shortIDRequests]]){
    await openReality();if(deferName==='pair')deferPair=true;else deferShortID=true;
    await act(async()=>{button(generate).props.onClick();});const request=requests.at(-1);
    await openMux();await click('Submit Mux to local Draft');assert.equal(request.signal.aborted,true);
    await act(async()=>request.resolve());if(deferName==='pair')deferPair=false;else deferShortID=false;
  }
  assert.doesNotMatch(area('inbounds').props.value,/late-private|fedcba9876543210/);
  for(const group of ['inbounds','outbounds']){await openMux();await muxSet('333');await edit(group,area(group).props.value);assert.equal(muxDlg().length,0);}
  await openMux();await edit('core',area('core').props.value);await edit('raw_patch',area('raw_patch').props.value);assert.equal(muxDlg().length,1);await click('Cancel Mux edit');
  for(const action of ['Save Draft','Compile saved Draft','Reload saved Draft']){await openMux();await muxSet('444');await click(action);assert.equal(muxDlg().length,0);}
  await openMux();await click('Restore selected Document');await click('Confirm restore');assert.equal(muxDlg().length,0);
  savedBasicVersion=Number(stored.draft_version);
  console.log('Mux -> local/Save failure retention, all sixteen forms reciprocal no-op, both stale generators, text/pending/reload/restore: PASS (HTTP simulated)');

  const vlessDlg = () => renderer.root.findAll(e => e.props.role === 'dialog' && e.props['aria-label'] === 'Edit outbound VLESS connection fields');
  const vlessRows = parse(area('outbounds').props.value);
  vlessRows.push({id:'vless-existing',tag:'relay',protocol:'vless',vless:{address:'old.test',port:443,encryption:'none',service_uuid:'internal-kept',transport:{Kind:'raw'},security:{Kind:'reality',Reality:{PublicKey:'kept'}}}});
  await edit('outbounds',stringify(vlessRows,null,2)); await click('Save Draft');
  const openVLESS = async () => { const index=parse(area('outbounds').props.value).findIndex(r=>r.id==='vless-existing'); await basicChange('Existing local VLESS connection outbound',String(index));await click('Edit outbound VLESS connection fields'); };
  const vlessSet = async value => {await changeInDialog('Edit outbound VLESS connection fields','address action','set');await changeInDialog('Edit outbound VLESS connection fields','address value',value);};
  const beforeVLESS = Object.fromEntries(['inbounds','outbounds','core','raw_patch'].map(group=>[group,area(group).props.value]));
  await openVLESS();await vlessSet('cancel');await click('Cancel VLESS connection edit');assert.equal(area('outbounds').props.value,beforeVLESS.outbounds);
  await click('Compile saved Draft');await openVLESS();await vlessSet('new.test');const vlessCalls=calls.length;await click('Submit VLESS connection to local Draft');assert.equal(calls.length,vlessCalls);
  assert.equal(renderer.root.findAll(e=>e.props['aria-label']==='Compiled Draft preview').length,0);
  const submittedVLESS=area('outbounds').props.value,expectedVLESS=parse(beforeVLESS.outbounds);expectedVLESS.at(-1).vless.address='new.test';assert.deepEqual(parse(submittedVLESS),expectedVLESS);
  for(const group of ['inbounds','core','raw_patch'])assert.equal(area(group).props.value,beforeVLESS[group]);
  failSave=true;await click('Save Draft');assert.equal(area('outbounds').props.value,submittedVLESS);failSave=false;await click('Save Draft');assert.deepEqual(Object.keys(parse(calls.at(-1)[1].body)),['outbounds']);
  const originalsVLESS=[...muxOriginals,[openMux,'Submit Mux to local Draft','Edit outbound Mux fields']];assert.equal(originalsVLESS.length,16);
  const vlessNoopCalls=calls.length;
  for(const [openOriginal,submitLabel,dialogLabel] of originalsVLESS){
    await openVLESS();await vlessSet('stale');await openOriginal();const dlg=renderer.root.find(e=>e.props.role==='dialog'&&e.props['aria-label']===dialogLabel);
    await act(async()=>dlg.findAllByType('button').find(e=>e.children.join('')===submitLabel).props.onClick());assert.equal(vlessDlg().length,0,submitLabel);
    await openOriginal();await openVLESS();await click('Submit VLESS connection to local Draft');assert.equal(renderer.root.findAll(e=>e.props.role==='dialog'&&e.props['aria-label']===dialogLabel).length,0,dialogLabel);assert.equal(area('outbounds').props.value,submittedVLESS);
  }
  assert.equal(calls.length,vlessNoopCalls);
  for(const [deferName,generate,requests] of [['pair','Generate REALITY key pair',pairRequests],['short','Generate and add one server ShortID',shortIDRequests]]){
    await openReality();if(deferName==='pair')deferPair=true;else deferShortID=true;await act(async()=>{button(generate).props.onClick();});const request=requests.at(-1);
    await openVLESS();await click('Submit VLESS connection to local Draft');assert.equal(request.signal.aborted,true);await act(async()=>request.resolve());if(deferName==='pair')deferPair=false;else deferShortID=false;
  }
  assert.doesNotMatch(area('inbounds').props.value,/late-private|fedcba9876543210/);
  for(const group of ['inbounds','outbounds']){await openVLESS();await vlessSet('stale');await edit(group,area(group).props.value);assert.equal(vlessDlg().length,0);}
  await openVLESS();await edit('core',area('core').props.value);await edit('raw_patch',area('raw_patch').props.value);assert.equal(vlessDlg().length,1);await click('Cancel VLESS connection edit');
  for(const action of ['Save Draft','Compile saved Draft','Reload saved Draft']){await openVLESS();await vlessSet('stale');await click(action);assert.equal(vlessDlg().length,0);}
  await openVLESS();await click('Restore selected Document');await click('Confirm restore');assert.equal(vlessDlg().length,0);
  savedBasicVersion=Number(stored.draft_version);
  console.log('VLESS connection -> original local/Save, seventeen forms reciprocal no-op and both stale generation guards: PASS (HTTP simulated)');

  const vlessFMDialog=()=>renderer.root.findAll(e=>e.props.role==='dialog'&&e.props['aria-label']==='Edit outbound VLESS FinalMask fields');
  const openVLESSFM=async()=>{const index=parse(area('outbounds').props.value).findIndex(r=>r.id==='vless-existing');await basicChange('Existing local FinalMask outbound',String(index));await click('Edit outbound FinalMask fields');};
  const setVLESSFM=async value=>{for(const name of ['final_mask','quicParams'])await changeInDialog('Edit outbound VLESS FinalMask fields',`${name} action`,'use');await changeInDialog('Edit outbound VLESS FinalMask fields','congestion action','set');await changeInDialog('Edit outbound VLESS FinalMask fields','congestion value',value);};
  const beforeVLESSFM=area('outbounds').props.value;
  await openVLESSFM();await setVLESSFM('cancelled');await click('Cancel VLESS FinalMask edit');assert.equal(area('outbounds').props.value,beforeVLESSFM);
  await click('Compile saved Draft');await openVLESSFM();await setVLESSFM('reno');await click('Submit VLESS FinalMask to local Draft');
  assert.equal(renderer.root.findAll(e=>e.props['aria-label']==='Compiled Draft preview').length,0);
  const submittedVLESSFM=area('outbounds').props.value,expectedFM=parse(beforeVLESSFM);expectedFM.find(r=>r.id==='vless-existing').vless.final_mask={quicParams:{congestion:'reno'}};assert.deepEqual(parse(submittedVLESSFM),expectedFM);
  failSave=true;await click('Save Draft');assert.equal(area('outbounds').props.value,submittedVLESSFM);failSave=false;await click('Save Draft');assert.deepEqual(Object.keys(parse(calls.at(-1)[1].body)),['outbounds']);
  for(const [openOriginal,submitLabel,dialogLabel] of [...originalsVLESS,[openVLESS,'Submit VLESS connection to local Draft','Edit outbound VLESS connection fields']]){
    await openVLESSFM();await setVLESSFM('stale');await openOriginal();const dlg=renderer.root.find(e=>e.props.role==='dialog'&&e.props['aria-label']===dialogLabel);
    await act(async()=>dlg.findAllByType('button').find(e=>e.children.join('')===submitLabel).props.onClick());assert.equal(vlessFMDialog().length,0,submitLabel);
    await openOriginal();await openVLESSFM();await click('Submit VLESS FinalMask to local Draft');assert.equal(renderer.root.findAll(e=>e.props.role==='dialog'&&e.props['aria-label']===dialogLabel).length,0,dialogLabel);assert.equal(area('outbounds').props.value,submittedVLESSFM);
  }
  for(const [deferName,generate,requests] of [['pair','Generate REALITY key pair',pairRequests],['short','Generate and add one server ShortID',shortIDRequests]]){
    await openReality();if(deferName==='pair')deferPair=true;else deferShortID=true;await act(async()=>{button(generate).props.onClick();});const request=requests.at(-1);
    await openVLESSFM();await click('Submit VLESS FinalMask to local Draft');assert.equal(request.signal.aborted,true);await act(async()=>request.resolve());if(deferName==='pair')deferPair=false;else deferShortID=false;
  }
  assert.doesNotMatch(area('inbounds').props.value,/late-private|fedcba9876543210/);
  for(const group of ['inbounds','outbounds']){await openVLESSFM();await setVLESSFM('stale');await edit(group,area(group).props.value);assert.equal(vlessFMDialog().length,0);}
  for(const action of ['Save Draft','Compile saved Draft','Reload saved Draft']){await openVLESSFM();await setVLESSFM('stale');await click(action);assert.equal(vlessFMDialog().length,0);}
  await openVLESSFM();await click('Restore selected Document');await click('Confirm restore');assert.equal(vlessFMDialog().length,0);
  savedBasicVersion=Number(stored.draft_version);
  console.log('VLESS FinalMask same entry -> nested local/Save failure retention, all seventeen editors reciprocal no-op and both generation guards: PASS (HTTP simulated)');

  const outboundBasicDlg=()=>renderer.root.findAll(e=>e.props.role==='dialog'&&e.props['aria-label']==='Edit outbound basic fields');
  const openOutboundBasic=async()=>{const index=parse(area('outbounds').props.value).findIndex(r=>r.id==='vless-existing');await basicChange('Existing local basic outbound',String(index));await click('Edit outbound basic fields');};
  const setOutboundBasic=async value=>{await changeInDialog('Edit outbound basic fields','tag action','set');await changeInDialog('Edit outbound basic fields','tag value',value);};
  const basicBefore=Object.fromEntries(['inbounds','outbounds','core','raw_patch'].map(group=>[group,area(group).props.value]));
  await openOutboundBasic();await setOutboundBasic('cancel');await click('Cancel outbound basic edit');assert.equal(area('outbounds').props.value,basicBefore.outbounds);
  await click('Validate saved Draft');await click('Compile saved Draft');await click('Compare saved Draft with last confirmed applied revision');
  await openOutboundBasic();await setOutboundBasic(' renamed relay ');const basicCalls=calls.length;await click('Submit outbound basic to local Draft');assert.equal(calls.length,basicCalls);
  const submittedBasic=area('outbounds').props.value,expectedBasic=parse(basicBefore.outbounds);expectedBasic.find(r=>r.id==='vless-existing').tag=' renamed relay ';assert.deepEqual(parse(submittedBasic),expectedBasic);
  for(const group of ['inbounds','core','raw_patch'])assert.equal(area(group).props.value,basicBefore[group]);
  assert.equal(renderer.root.findAll(e=>['Compiled Draft preview','Draft versus applied revision','Saved Draft validation'].includes(e.props['aria-label'])).length,0);
  failSave=true;await click('Save Draft');assert.equal(area('outbounds').props.value,submittedBasic);assert.deepEqual(stored.document.outbounds,parse(basicBefore.outbounds));failSave=false;await click('Save Draft');assert.deepEqual(Object.keys(parse(calls.at(-1)[1].body)),['outbounds']);
  const basicOriginals=[...originalsVLESS,[openVLESS,'Submit VLESS connection to local Draft','Edit outbound VLESS connection fields']];assert.equal(basicOriginals.length,17);
  const noopsBefore=calls.length;
  for(const [openOriginal,submitLabel,dialogLabel] of basicOriginals){
    await openOutboundBasic();await setOutboundBasic('stale');await openOriginal();const dlg=renderer.root.find(e=>e.props.role==='dialog'&&e.props['aria-label']===dialogLabel);
    await act(async()=>dlg.findAllByType('button').find(e=>e.children.join('')===submitLabel).props.onClick());assert.equal(outboundBasicDlg().length,0,submitLabel);
    await openOriginal();await openOutboundBasic();await click('Submit outbound basic to local Draft');assert.equal(renderer.root.findAll(e=>e.props.role==='dialog'&&e.props['aria-label']===dialogLabel).length,0,dialogLabel);assert.equal(area('outbounds').props.value,submittedBasic);
  }
  // VLESS and HY2 share the original FinalMask entry; also exercise its VLESS selection.
  await openOutboundBasic();await openVLESSFM();await click('Submit VLESS FinalMask to local Draft');assert.equal(outboundBasicDlg().length,0);
  await openVLESSFM();await openOutboundBasic();await click('Submit outbound basic to local Draft');assert.equal(vlessFMDialog().length,0);
  assert.equal(calls.length,noopsBefore);
  for(const [deferName,generate,requests] of [['pair','Generate REALITY key pair',pairRequests],['short','Generate and add one server ShortID',shortIDRequests]]){
    await openReality();if(deferName==='pair')deferPair=true;else deferShortID=true;await act(async()=>{button(generate).props.onClick();});const request=requests.at(-1);
    await openOutboundBasic();await click('Submit outbound basic to local Draft');assert.equal(request.signal.aborted,true);await act(async()=>request.resolve());if(deferName==='pair')deferPair=false;else deferShortID=false;
  }
  assert.doesNotMatch(area('inbounds').props.value,/late-private|fedcba9876543210/);
  for(const group of ['inbounds','outbounds']){await openOutboundBasic();await setOutboundBasic('stale');await edit(group,area(group).props.value);assert.equal(outboundBasicDlg().length,0);}
  await openOutboundBasic();await edit('core',area('core').props.value);await edit('raw_patch',area('raw_patch').props.value);assert.equal(outboundBasicDlg().length,1);await click('Cancel outbound basic edit');
  for(const action of ['Save Draft','Validate saved Draft','Compile saved Draft','Reload saved Draft']){await openOutboundBasic();await setOutboundBasic('stale');await click(action);assert.equal(outboundBasicDlg().length,0);}
  await openOutboundBasic();await click('Restore selected Document');await click('Confirm restore');assert.equal(outboundBasicDlg().length,0);
  savedBasicVersion=Number(stored.draft_version);
  console.log('Outbound basic -> original local/Save failure retention, eighteen editors reciprocal no-op, both generation guards and text/pending/reload/restore: PASS (HTTP simulated)');

  const createDlg=()=>renderer.root.findAll(e=>e.props.role==='dialog'&&e.props['aria-label']==='Add outbound');
  const openCreate=async()=>{await click('Add outbound');await basicChange('New outbound protocol','vless');await basicChange('New outbound tag','created-local');await basicChange('New VLESS transport','raw');await basicChange('New VLESS security','none');};
  const createOriginals=[...basicOriginals,[openOutboundBasic,'Submit outbound basic to local Draft','Edit outbound basic fields']];
  const creationBefore=Object.fromEntries(['inbounds','outbounds','core','raw_patch'].map(group=>[group,area(group).props.value]));
  const creationCalls=calls.length;await openReality();await openCreate();await click('Cancel outbound creation');
  assert.equal(realityDialog().length,1,'open/Cancel must not invalidate valid editors');await click('Cancel REALITY edit');
  assert.equal(area('outbounds').props.value,creationBefore.outbounds);assert.equal(calls.length,creationCalls);
  for(const [openOriginal,submitLabel,dialogLabel] of createOriginals){
    await openCreate();await openOriginal();const dlg=renderer.root.find(e=>e.props.role==='dialog'&&e.props['aria-label']===dialogLabel);
    await act(async()=>dlg.findAllByType('button').find(e=>e.children.join('')===submitLabel).props.onClick());assert.equal(createDlg().length,0,submitLabel);
    await openOriginal();await openCreate();const before=parse(area('outbounds').props.value);await click('Add outbound to local Draft');
    assert.equal(renderer.root.findAll(e=>e.props.role==='dialog'&&e.props['aria-label']===dialogLabel).length,0,dialogLabel);
    assert.deepEqual(parse(area('outbounds').props.value).slice(0,-1),before);
  }
  assert.equal(calls.length,creationCalls,'all local additions and no-ops send no HTTP');
  assert.equal(area('inbounds').props.value,creationBefore.inbounds);
  for(const group of ['core','raw_patch'])assert.equal(area(group).props.value,creationBefore[group]);
  for(const [deferName,generate,requests] of [['pair','Generate REALITY key pair',pairRequests],['short','Generate and add one server ShortID',shortIDRequests]]){
    await openReality();if(deferName==='pair')deferPair=true;else deferShortID=true;await act(async()=>{button(generate).props.onClick();});const request=requests.at(-1);
    await openCreate();await click('Add outbound to local Draft');assert.equal(request.signal.aborted,true);await act(async()=>request.resolve());if(deferName==='pair')deferPair=false;else deferShortID=false;
    assert.equal(realityDialog().length,0);assert.doesNotMatch(area('inbounds').props.value,/late-private|fedcba9876543210/);
  }
  for(const group of ['inbounds','outbounds']){await openCreate();await edit(group,area(group).props.value);assert.equal(createDlg().length,0);}
  await openCreate();await edit('core',area('core').props.value);await edit('raw_patch',area('raw_patch').props.value);assert.equal(createDlg().length,1);await click('Cancel outbound creation');
  const submittedCreation=area('outbounds').props.value;failSave=true;await openCreate();await click('Save Draft');assert.equal(createDlg().length,0);assert.equal(area('outbounds').props.value,submittedCreation);failSave=false;
  for(const action of ['Validate saved Draft','Compile saved Draft','Reload saved Draft','Save Draft']){await openCreate();await click(action);assert.equal(createDlg().length,0);}
  await openCreate();await click('Restore selected Document');await click('Confirm restore');assert.equal(createDlg().length,0);
  savedBasicVersion=Number(stored.draft_version);
  console.log('Creation -> local append/original Save failure retention, reciprocal editor invalidation, both generators, text/pending/reload/restore: PASS (HTTP simulated)');

  const inboundCreateDlg=()=>renderer.root.findAll(e=>e.props.role==='dialog'&&e.props['aria-label']==='Add inbound');
  const openInboundCreate=async()=>{await click('Add inbound');await basicChange('New inbound protocol','vless');await basicChange('New inbound tag','created-inbound');await basicChange('New inbound port','12345');await basicChange('New inbound transport','raw');await basicChange('New inbound security','none');await basicChange('New inbound decryption','none');};
  const inboundBefore=Object.fromEntries(['inbounds','outbounds','core','raw_patch'].map(group=>[group,area(group).props.value]));
  const inboundCalls=calls.length;await openReality();await openInboundCreate();await click('Cancel inbound creation');assert.equal(realityDialog().length,1);await click('Cancel REALITY edit');
  assert.equal(area('inbounds').props.value,inboundBefore.inbounds);
  for(const [openOriginal,submitLabel,dialogLabel] of createOriginals){
    await openInboundCreate();await openOriginal();const dlg=renderer.root.find(e=>e.props.role==='dialog'&&e.props['aria-label']===dialogLabel);
    await act(async()=>dlg.findAllByType('button').find(e=>e.children.join('')===submitLabel).props.onClick());assert.equal(inboundCreateDlg().length,0,submitLabel);
    await openOriginal();await openInboundCreate();const before=parse(area('inbounds').props.value);await click('Add inbound to local Draft');
    assert.equal(renderer.root.findAll(e=>e.props.role==='dialog'&&e.props['aria-label']===dialogLabel).length,0,dialogLabel);assert.deepEqual(parse(area('inbounds').props.value).slice(0,-1),before);
  }
  await openCreate();await openInboundCreate();await click('Add inbound to local Draft');assert.equal(createDlg().length,0);
  await openInboundCreate();await openCreate();await click('Add outbound to local Draft');assert.equal(inboundCreateDlg().length,0);
  assert.equal(calls.length,inboundCalls,'creation and all reciprocal local submits are HTTP-free');
  for(const group of ['core','raw_patch'])assert.equal(area(group).props.value,inboundBefore[group]);
  for(const [deferName,generate,requests] of [['pair','Generate REALITY key pair',pairRequests],['short','Generate and add one server ShortID',shortIDRequests]]){
    await openReality();if(deferName==='pair')deferPair=true;else deferShortID=true;await act(async()=>{button(generate).props.onClick();});const request=requests.at(-1);
    await openInboundCreate();await click('Add inbound to local Draft');assert.equal(request.signal.aborted,true);await act(async()=>request.resolve());if(deferName==='pair')deferPair=false;else deferShortID=false;
    assert.equal(realityDialog().length,0);assert.doesNotMatch(area('inbounds').props.value,/late-private|fedcba9876543210/);
  }
  const newLocal=area('inbounds').props.value;failSave=true;await openInboundCreate();await click('Save Draft');assert.equal(inboundCreateDlg().length,0);assert.equal(area('inbounds').props.value,newLocal);failSave=false;
  await click('Save Draft');assert.deepEqual(stored.document.inbounds,parse(newLocal));
  for(const group of ['inbounds','outbounds']){await openInboundCreate();await edit(group,area(group).props.value);assert.equal(inboundCreateDlg().length,0);}
  await openInboundCreate();await edit('core',area('core').props.value);await edit('raw_patch',area('raw_patch').props.value);assert.equal(inboundCreateDlg().length,1);await click('Cancel inbound creation');
  for(const action of ['Validate saved Draft','Compile saved Draft','Reload saved Draft','Save Draft']){await openInboundCreate();await click(action);assert.equal(inboundCreateDlg().length,0);}
  await openInboundCreate();await click('Restore selected Document');await click('Confirm restore');assert.equal(inboundCreateDlg().length,0);
  savedBasicVersion=Number(stored.draft_version);
  assert.ok(renderer.root.findAll(e=>e.props.to==='/clients').length);
  console.log('Inbound creation -> original local/Save failure retention, twenty entries reciprocal invalidation, both generators and original lifetime: PASS (HTTP simulated)');

  // VLESS uses the original Basic lifetime and Submit, including no-op invalidation.
  const setBasicFlow = async (value) => { await changeInDialog('Edit inbound basic fields','flow action','set'); await changeInDialog('Edit inbound basic fields','flow value',value); };
  const persistedBeforeNewProtocol=stringify(stored.document),requestsBeforeNewProtocol=calls.length;
  await openInboundCreate();await click('Add inbound to local Draft');
  const newlyAdded=parse(area('inbounds').props.value),newIndex=newlyAdded.length-1;
  await openBasic(newIndex);await setBasicFlow('new-unsaved-flow');await click('Submit to local Draft');
  newlyAdded[newIndex].protocol_config.flow='new-unsaved-flow';
  assert.deepEqual(parse(area('inbounds').props.value),newlyAdded);
  assert.equal(stringify(stored.document),persistedBeforeNewProtocol);assert.equal(calls.length,requestsBeforeNewProtocol);
  await click('Reload saved Draft');
  for (const [openOther, submitOther, dialogOther] of [
    [openXHTTP,'Submit XHTTP to local Draft','Edit inbound XHTTP fields'],
    [openOutboundBasic,'Submit outbound basic to local Draft','Edit outbound basic fields'],
  ]) {
    const before = area('inbounds').props.value;
    await openBasic(0); await setBasicFlow('stale-protocol'); await openOther(); await click(submitOther);
    assert.equal(basicDialog().length,0); assert.equal(area('inbounds').props.value,before);
    await openOther(); await openBasic(0); await click('Submit to local Draft');
    assert.equal(renderer.root.findAll(e=>e.props.role==='dialog'&&e.props['aria-label']===dialogOther).length,0);
    assert.equal(area('inbounds').props.value,before);
  }
  for (const [kind,generate,requests] of [['pair','Generate REALITY key pair',pairRequests],['short','Generate and add one server ShortID',shortIDRequests]]) {
    await openReality(); if(kind==='pair')deferPair=true;else deferShortID=true;
    await act(async()=>{button(generate).props.onClick();}); const request=requests.at(-1);
    await openBasic(0); await setBasicFlow('explicit-protocol'); await click('Submit to local Draft');
    const local=area('inbounds').props.value; assert.equal(request.signal.aborted,true);
    await act(async()=>request.resolve()); assert.equal(area('inbounds').props.value,local); assert.equal(realityDialog().length,0);
    if(kind==='pair')deferPair=false;else deferShortID=false;
  }
  const protocolLocal = area('inbounds').props.value;
  await openBasic(0); await setBasicFlow('independent-core-raw');
  await edit('core',area('core').props.value); await edit('raw_patch',area('raw_patch').props.value);
  assert.equal(basicDialog().length,1); await click('Cancel basic edit'); assert.equal(area('inbounds').props.value,protocolLocal);
  for (const group of ['inbounds','outbounds']) {
    await openBasic(0);await setBasicFlow('stale-text');await edit(group,area(group).props.value);assert.equal(basicDialog().length,0);
  }
  await click('Reload saved Draft');
  console.log('VLESS protocol original Basic -> common Submit/Save failure retention and original reciprocal no-op/text/generator guards: PASS (HTTP simulated)');

  const downloadRow={id:'worker-download-test',tag:'worker-download-test',protocol:'vless',vless:{address:'upload.test',port:443,id:'ordinary-id',encryption:'none',transport:{Kind:'xhttp',XHTTP:{Mode:'packet-up'}},security:{Kind:'none'}}};
  const downloadRows=parse(area('outbounds').props.value);downloadRows.push(downloadRow);await edit('outbounds',stringify(downloadRows,null,2));await click('Save Draft');
  const downloadDlg=()=>renderer.root.findAll(e=>e.props.role==='dialog'&&e.props['aria-label']==='Edit outbound VLESS XHTTP fields');
  const openDownload=async()=>{const index=parse(area('outbounds').props.value).findIndex(r=>r.id===downloadRow.id);await basicChange('Existing local VLESS XHTTP outbound',String(index));await click('Edit outbound VLESS XHTTP fields');};
  const setDownload=async value=>{await changeInDialog('Edit outbound VLESS XHTTP fields','download_settings action','use');await changeInDialog('Edit outbound VLESS XHTTP fields','address action','set');await changeInDialog('Edit outbound VLESS XHTTP fields','address value',value);};
  const downloadBefore=area('outbounds').props.value;
  await openDownload();await setDownload('cancel.test');await click('Cancel VLESS XHTTP edit');assert.equal(area('outbounds').props.value,downloadBefore);
  await click('Compile saved Draft');await openDownload();await setDownload('explicit.download.test');const downloadCalls=calls.length;await click('Submit VLESS XHTTP to local Draft');assert.equal(calls.length,downloadCalls);assert.doesNotMatch(markup(),/Final JSON preview/);
  const downloadSubmitted=area('outbounds').props.value;assert.equal(parse(downloadSubmitted).at(-1).vless.download_settings.address,'explicit.download.test');assert.equal(stored.document.outbounds.at(-1).vless.download_settings,undefined);
  failSave=true;await click('Save Draft');assert.equal(area('outbounds').props.value,downloadSubmitted);failSave=false;await click('Save Draft');assert.deepEqual(Object.keys(parse(calls.at(-1)[1].body)),['outbounds']);
  const downloadOriginals=[...basicOriginals,[openOutboundBasic,'Submit outbound basic to local Draft','Edit outbound basic fields'],[openCreate,'Add outbound to local Draft','Add outbound']];
  const downloadNoopsBefore=calls.length;
  for(const [openOther,submitOther,dialogOther] of downloadOriginals){
    await openDownload();await setDownload('stale.download.test');await openOther();await click(submitOther);assert.equal(downloadDlg().length,0,submitOther);
    // Creation is a real addition; reload it before checking the reciprocal no-op.
    if(openOther===openCreate)await click('Reload saved Draft');
    await openOther();await openDownload();await click('Submit VLESS XHTTP to local Draft');assert.equal(renderer.root.findAll(e=>e.props.role==='dialog'&&e.props['aria-label']===dialogOther).length,0,dialogOther);assert.equal(area('outbounds').props.value,downloadSubmitted);
  }
  assert.equal(calls.length,downloadNoopsBefore+1,'only explicit creation reload sends HTTP');
  for(const [kind,generate,requests] of [['pair','Generate REALITY key pair',pairRequests],['short','Generate and add one server ShortID',shortIDRequests]]){
    await openReality();if(kind==='pair')deferPair=true;else deferShortID=true;await act(async()=>{button(generate).props.onClick();});const request=requests.at(-1);
    await openDownload();await click('Submit VLESS XHTTP to local Draft');assert.equal(request.signal.aborted,true);await act(async()=>request.resolve());assert.equal(realityDialog().length,0);assert.doesNotMatch(area('inbounds').props.value,/late-private|fedcba9876543210/);if(kind==='pair')deferPair=false;else deferShortID=false;
  }
  for(const group of ['inbounds','outbounds']){await openDownload();await setDownload('stale-text.test');await edit(group,area(group).props.value);assert.equal(downloadDlg().length,0);}
  await openDownload();await edit('core',area('core').props.value);await edit('raw_patch',area('raw_patch').props.value);assert.equal(downloadDlg().length,1);await click('Cancel VLESS XHTTP edit');
  for(const action of ['Save Draft','Compile saved Draft','Reload saved Draft']){await openDownload();await setDownload('stale-action.test');await click(action);assert.equal(downloadDlg().length,0);}
  await openDownload();await click('Restore selected Document');await click('Confirm restore');assert.equal(downloadDlg().length,0);savedBasicVersion=Number(stored.draft_version);
  console.log('Independent XHTTP download -> original local/Save failure, reciprocal no-op, two REALITY guards and text/Save/Compile/reload/restore lifetime: PASS (HTTP simulated)');










  await click('Validate saved Draft');
  assert.match(markup(), /Model validation failed/);
  assert.match(markup(), /model.invalid|inbounds\[0\].tag/);
  assert.doesNotMatch(markup(), /Model validation passed/);
  await click('Compile saved Draft');
  assert.match(markup(), /Final JSON preview/);
  assert.match(markup(), /9007199254740993123/);
  assert.match(markup(), /Complete compiler result/);

  // A local basic submission invalidates the original saved-only result panels.
  await openBasic(0);
  await setBasicFlow('result-invalidated');
  await click('Submit to local Draft');
  assert.doesNotMatch(markup(), /Final JSON preview|Model validation failed/);
  await click('Compare saved Draft with last confirmed applied revision');
  assert.match(markup(), /No centrally confirmed applied revision/);
  await openBasic(0);
  await setBasicFlow('result-invalidated-again');
  await click('Submit to local Draft');
  assert.doesNotMatch(markup(), /No centrally confirmed applied revision/);
  await click('Reload saved Draft');

  const core = area('core').props.value;
  await edit('core', '{');
  assert.match(markup(), /JSON edit error/);
  assert.doesNotMatch(markup(), /Final JSON preview|Model validation passed/);
  assert.equal(button('Save Draft').props.disabled, true);
  const callCount = calls.length;
  await edit('core', core.replace('explicit', 'edited-version'));
  assert.equal(calls.length, callCount);
  // Validating dirty text must read saved Draft with {}, never save it first.
  await click('Validate saved Draft');
  assert.equal(calls.length, callCount + 1);
  assert.equal(calls.at(-1)[0], `${path}/validate`);
  assert.equal(stored.document.core.target_version, 'explicit');

  failSave = true;
  await click('Save Draft');
  assert.match(markup(), /Draft operation failed|INTERNAL_ERROR|req-failure|resolve/);
  assert.match(area('core').props.value, /edited-version/);
  assert.match(markup(), /Local changes are not saved/);
  assert.equal(Number(stored.draft_version), savedBasicVersion);
  failSave = false;
  await click('Save Draft');
  assert.deepEqual(Object.keys(parse(calls.at(-1)[1].body)), ['core']);
  assert.equal(stored.document.core.target_version, 'edited-version');
  assert.equal(Number(stored.draft_version), savedBasicVersion + 1);
  assert.match(markup(), /2026-10-03T02:03:04Z/);
  assert.doesNotMatch(markup(), /Local changes are not saved/);
  assert.equal(stored.last_applied_revision, 'old-applied-id');
  await click('Reload saved Draft');
  assert.deepEqual(calls.at(-1), [path, { method: 'GET' }]);
  assert.match(area('core').props.value, /edited-version/);
  assert.match(area('raw_patch').props.value, /9007199254740993123/);

  const inbound = parse(area('inbounds').props.value);
  inbound[0].port = 444;
  const originalTransport = stringify(inbound[0].transport);
  await edit('inbounds', stringify(inbound, null, 2));
  await click('Save Draft');
  assert.deepEqual(Object.keys(parse(calls.at(-1)[1].body)), ['inbounds']);
  assert.equal(stringify(stored.document.inbounds[0].transport), originalTransport);
  assert.equal(stored.document.inbounds[0].profile_refs[0].profile_id, 'original-profile');
  assert.equal(stringify(stored.document.raw_patch.value), '{"big":9007199254740993123,"decimal":2.370,"zero":0,"flag":false,"nil":null}');

  for (const rawText of ['{"present":true,"value":null}', '{"present":false,"value":null}',
    '{"present":true,"value":{"big":9007199254740993123,"flag":false,"zero":0,"nil":null}}']) {
    await edit('raw_patch', rawText);
    await click('Save Draft');
    assert.deepEqual(Object.keys(parse(calls.at(-1)[1].body)), ['raw_patch']);
    assert.equal(calls.at(-1)[1].body, `{"raw_patch":${rawText}}`);
    await click('Reload saved Draft');
    assert.equal(stringify(parse(area('raw_patch').props.value)), rawText);
  }
  await edit('outbounds', '[]');
  await click('Save Draft');
  assert.equal(calls.at(-1)[1].body, '{"outbounds":[]}');
  await click('Save Draft');
  assert.equal(calls.at(-1)[1].body, '{}');

  report = { valid: true, findings: [{ severity: 'warning', code: 'warning', message: 'kept warning', path: 'kept.path' }] };
  await click('Validate saved Draft');
  assert.match(markup(), /Model validation passed|kept.path/);
  deferCompile = true;
  let pendingCompile;
  await act(async () => { pendingCompile = button('Compile saved Draft').props.onClick(); });
  assert.equal(renderer.root.findAllByType('select').find((entry) => !entry.props['aria-label']).props.disabled, true);
  assert.equal(area('core').props.disabled, true);
  assert.equal(button('Save Draft').props.disabled, true);
  await act(async () => { finishCompile(); await pendingCompile; });
  deferCompile = false;
  assert.match(markup(), /Final JSON preview/);
  assert.equal(renderer.root.findAllByType('select').find((entry) => !entry.props['aria-label']).props.disabled, false);
  failCompile = true;
  await click('Compile saved Draft');
  assert.match(markup(), /Profile resolver failed/);
  assert.doesNotMatch(markup(), /Final JSON preview/);
  failCompile = false;
  await click('Compile saved Draft');
  assert.match(markup(), /Final JSON preview/);
  await edit('core', '{}');
  assert.doesNotMatch(markup(), /Final JSON preview/);
  failRead = true;
  await click('Reload saved Draft');
  assert.equal(area('core').props.value, '{}');
  assert.match(markup(), /Local changes are not saved/);
  failRead = false;
  await click('Reload saved Draft');
  assert.match(area('core').props.value, /edited-version/);

  assert.equal(stringify(runtime), runtimeBefore);
  assert.equal(stored.last_applied_revision, runtime.applied);
  assert.equal(calls.some(([url]) => /push|clients|traffic|apply/.test(url)), false);
  // A remount on the existing Node route reads persisted values, without browser cache.
  await act(async () => renderer.unmount());
  await mount(`/nodes/${encodeURIComponent(nodeId)}/xray`);
  assert.match(area('core').props.value, /edited-version/);
  assert.match(area('raw_patch').props.value, /9007199254740993123/);
  assert.match(markup(), /Failed to load Xray config/);
  await act(async () => renderer.unmount());

  stored.document.outbounds = parse(submittedProxy);
  stored.document.outbounds.push(wireGuardRow);
  stored.document.outbounds.push(expectedHY.at(-1));
  stored.document.outbounds.push(vlessRows.at(-1));
  stored.document.outbounds.push(parse(downloadSubmitted).at(-1));
  // Old Save cannot claim success for another Node/API target or release its pending controls.
  nodes.push({ ...nodes[0], id: 'second-node', alias: 'Second' });
  await mount(`/nodes/${encodeURIComponent(nodeId)}/xray`);
  await openProxy(); await proxySet('address', 'stale-node-proxy');
  await openDirect(); await directSet('redirect', 'stale-node-direct');
  await openOutboundBasic();await setOutboundBasic('stale-node-basic');
  await openCreate();await openInboundCreate();
  await openWireGuard(); await wireGuardSet('private_key', 'stale-node-private');
  await openOutboundHY(); await hySet('Auth','stale-node-outbound-auth');
  await openOutboundTLS();await outboundTLSSet('ServerName','stale-node-outbound-tls');
  await openOutboundFM();await outboundFMSet('stale-node-outbound-finalmask');
  await openOutboundSO(); await outboundSOSet('123');
  await openMux(); await muxSet('123');
  await openVLESS(); await vlessSet('stale-node-vless');
  await openDownload(); await setDownload('stale-node-download.test');
  await openHysteria(); await hysteriaSet('Content', 'stale-node-hysteria');
  await openTLS();await tlsSet('MinVersion','stale-node-tls');
  await openReality();await realitySet('Target','stale-node-reality');deferPair=true;await act(async()=>{button('Generate REALITY key pair').props.onClick();});const nodePair=pairRequests.at(-1);
  await openTransport(); await transportSet('Host', 'stale-node-transport');
  await openXHTTP(); await xhttpSet('Host', 'stale-node-xhttp');
  await openSockopt();await sockoptChange('sockopt action','use');await sockoptSet('mark','123');
  await openFinalMask();await finalMaskChange('final_mask action','use');await finalMaskChange('quicParams action','use');await finalMaskSet('congestion','stale-node-finalmask');
  await openBasic(0);
  await setBasicFlow('stale-node-form');
  await act(async () => { navigate('/nodes/second-node/xray'); });assert.equal(nodePair.signal.aborted,true);await act(async()=>nodePair.resolve());deferPair=false;
  assert.equal(proxyDialog().length, 0);
  assert.equal(createDlg().length,0);
  assert.equal(inboundCreateDlg().length,0);
  assert.equal(outboundBasicDlg().length,0);
  assert.equal(wireGuardDialog().length, 0);
  assert.equal(outboundSODlg().length,0); assert.equal(muxDlg().length,0);assert.equal(vlessDlg().length,0);assert.equal(downloadDlg().length,0);
  assert.equal(outboundHYDialog().length,0);assert.equal(outboundTLSDlg().length,0);assert.equal(outboundFMDlg().length,0);
  assert.equal(directDialog().length, 0);
  assert.equal(basicDialog().length, 0);assert.equal(sockoptDialog().length,0);
  assert.equal(finalMaskDialog().length,0);
  assert.equal(xhttpDialog().length, 0);
  await act(async () => { navigate(`/nodes/${encodeURIComponent(nodeId)}/xray`); });
  assert.equal(transportDialog().length, 0);
  assert.equal(hysteriaDialog().length, 0);
  await openProxy(); await proxySet('address', 'stale-pending-proxy');
  await openDirect(); await directSet('redirect', 'stale-pending-direct');
  await openOutboundBasic();await setOutboundBasic('stale-pending-basic');
  await openCreate();await openInboundCreate();
  await openWireGuard(); await wireGuardSet('private_key', 'stale-pending-private');
  await openOutboundHY(); await hySet('Auth','stale-pending-outbound-auth');
  await openOutboundTLS();await outboundTLSSet('ServerName','stale-pending-outbound-tls');
  await openOutboundFM();await outboundFMSet('stale-pending-outbound-finalmask');
  await openOutboundSO(); await outboundSOSet('456');
  await openMux(); await muxSet('456');
  await openVLESS(); await vlessSet('stale-pending-vless');
  await openDownload(); await setDownload('stale-pending-download.test');
  await openHysteria(); await hysteriaSet('Content', 'stale-pending-hysteria');
  assert.equal(tlsDialog().length,0);assert.equal(realityDialog().length,0);await openTLS();await tlsSet('MinVersion','stale-pending-tls');
  await openReality();await realitySet('Target','stale-pending-reality');deferPair=true;await act(async()=>{button('Generate REALITY key pair').props.onClick();});const pendingPair=pairRequests.at(-1);
  await openTransport(); await transportSet('Host', 'stale-pending-transport');
  await openXHTTP(); await xhttpSet('Host', 'stale-pending-xhttp');
  await openSockopt();await sockoptChange('sockopt action','use');await sockoptSet('mark','456');
  await openFinalMask();await finalMaskChange('final_mask action','use');await finalMaskChange('quicParams action','use');await finalMaskSet('congestion','stale-pending-finalmask');
  deferSave = true;
  let oldSave;
  await act(async () => { oldSave = button('Save Draft').props.onClick(); });
  assert.equal(createDlg().length,0);
  assert.equal(inboundCreateDlg().length,0);
  assert.equal(button('Add inbound').props.disabled,true);
  assert.equal(basicControl('Existing local basic outbound').props.disabled,true);assert.equal(outboundBasicDlg().length,0);assert.equal(basicControl('Existing local WireGuard outbound').props.disabled, true); assert.equal(wireGuardDialog().length, 0);
  assert.equal(basicControl('Existing local Hysteria2 outbound').props.disabled,true);assert.equal(outboundHYDialog().length,0);assert.equal(basicControl('Existing local Hysteria2 TLS outbound').props.disabled,true);assert.equal(basicControl('Existing local FinalMask outbound').props.disabled,true);assert.equal(outboundTLSDlg().length,0);
  assert.equal(basicControl('Existing local SOCKS5 or HTTP outbound').props.disabled, true); assert.equal(proxyDialog().length, 0);
  assert.equal(basicControl('Existing local Freedom or Blackhole outbound').props.disabled, true); assert.equal(directDialog().length, 0);
  assert.equal(basicControl('Existing local VLESS connection outbound').props.disabled,true);assert.equal(vlessDlg().length,0);assert.equal(downloadDlg().length,0);
  assert.equal(basicControl('Existing local Mux outbound').props.disabled,true); assert.equal(muxDlg().length,0);assert.equal(vlessDlg().length,0);assert.equal(downloadDlg().length,0);
  assert.equal(basicControl('Existing local Sockopt outbound').props.disabled,true);assert.equal(outboundSODlg().length,0);
  assert.equal(basicControl('Existing local Sockopt inbound').props.disabled,true);assert.equal(sockoptDialog().length,0);
  assert.equal(basicControl('Existing local FinalMask inbound').props.disabled,true);assert.equal(finalMaskDialog().length,0);
  assert.equal(basicControl('Existing local inbound').props.disabled, true);
  assert.equal(basicControl('Existing local XHTTP inbound').props.disabled, true);
  assert.equal(basicControl('Existing local WebSocket or gRPC inbound').props.disabled, true);
  assert.equal(basicControl('Existing local Hysteria inbound').props.disabled, true);
  assert.equal(basicControl('Existing local TLS inbound').props.disabled,true);assert.equal(tlsDialog().length,0);assert.equal(realityDialog().length,0);assert.equal(basicControl('Existing local REALITY inbound').props.disabled,true);
  assert.equal(hysteriaDialog().length, 0);
  assert.equal(transportDialog().length, 0);
  assert.equal(xhttpDialog().length, 0);
  assert.equal(pendingPair.signal.aborted,true);await act(async()=>pendingPair.resolve());deferPair=false;
  let finishNewRead;
  const newClient = Object.assign(Object.create(restApiClient), { generateRealityKeyPair:signal=>restApiClient.generateRealityKeyPair(signal), getDraft: () => new Promise((resolve) => { finishNewRead = () => resolve({ ok: true, value: { draft: stored, node_clients: nodeClients } }); }) });
  await act(async () => { swapClient(newClient); });
  assert.match(markup(), /Loading saved Draft/);
  await act(async () => { finishSave(); await oldSave; });
  assert.match(markup(), /Loading saved Draft/);
  assert.equal(button('Save Draft').props.disabled, true);
  assert.doesNotMatch(markup(), /Central Draft saved; explicit Push/);
  await act(async () => { finishNewRead(); });
  assert.match(markup(), /Central Draft loaded/);
  deferSave = false;
  await openBasic(0);
  await setBasicFlow('api-stale-form');
  await openProxy(); await proxySet('address', 'stale-api-proxy');
  await openDirect(); await directSet('redirect', 'stale-api-direct');
  await openOutboundBasic();await setOutboundBasic('stale-api-basic');
  await openCreate();await openInboundCreate();
  await openWireGuard(); await wireGuardSet('private_key', 'stale-api-private');
  await openOutboundHY(); await hySet('Auth','stale-api-outbound-auth');
  await openOutboundTLS();await outboundTLSSet('ServerName','stale-api-outbound-tls');
  await openOutboundFM();await outboundFMSet('stale-api-outbound-finalmask');
  await openOutboundSO(); await outboundSOSet('789');
  await openMux(); await muxSet('789');
  await openVLESS(); await vlessSet('stale-api-vless');
  await openDownload(); await setDownload('stale-api-download.test');
  await openHysteria(); await hysteriaSet('Content', 'api-stale-hysteria');
  await openSockopt();await sockoptChange('sockopt action','use');await sockoptSet('mark','789');
  await openFinalMask();await finalMaskChange('final_mask action','use');await finalMaskChange('quicParams action','use');await finalMaskSet('congestion','api-stale-finalmask');
  await openTLS();await tlsSet('MinVersion','api-stale-tls');
  await openReality();await realitySet('Target','api-stale-reality');deferPair=true;await act(async()=>{button('Generate REALITY key pair').props.onClick();});const apiPair=pairRequests.at(-1);
  await openTransport(); await transportSet('Host', 'api-stale-transport');
  await openXHTTP(); await xhttpSet('Host', 'api-stale-xhttp');
  await act(async () => { swapClient(restApiClient); });assert.equal(apiPair.signal.aborted,true);await act(async()=>apiPair.resolve());deferPair=false;
  assert.equal(basicDialog().length, 0);
  assert.equal(transportDialog().length, 0);
  assert.equal(sockoptDialog().length,0);
  assert.equal(finalMaskDialog().length,0);assert.doesNotMatch(area('inbounds').props.value,/stale-finalmask/);
  assert.equal(proxyDialog().length, 0); assert.doesNotMatch(area('outbounds').props.value, /stale-api-proxy/);
  assert.equal(createDlg().length,0);
  assert.equal(inboundCreateDlg().length,0);
  assert.equal(outboundBasicDlg().length,0);
  assert.equal(wireGuardDialog().length, 0); assert.doesNotMatch(area('outbounds').props.value, /stale-api-private/);
  assert.equal(outboundSODlg().length,0); assert.equal(muxDlg().length,0);assert.equal(vlessDlg().length,0);assert.equal(downloadDlg().length,0);
  assert.equal(outboundHYDialog().length,0);assert.equal(outboundTLSDlg().length,0);assert.equal(outboundFMDlg().length,0);assert.doesNotMatch(area('outbounds').props.value,/stale-api-outbound-auth/);
  assert.equal(directDialog().length, 0); assert.doesNotMatch(area('outbounds').props.value, /stale-api-direct/);
  assert.doesNotMatch(area('inbounds').props.value, /api-stale-form|api-stale-xhttp|api-stale-transport|api-stale-hysteria/);
  assert.equal(xhttpDialog().length, 0);
  assert.equal(hysteriaDialog().length, 0);assert.equal(tlsDialog().length,0);assert.equal(realityDialog().length,0);
  await act(async () => renderer.unmount());
  stored = { ...stored, document: { schema_version: 'xui-draft/v1', inbounds: [], outbounds: [],
    core: { core_type: '', target_version: '', api_address: '' }, raw_patch: { present: false, value: null } } };
  await mount(`/nodes/${encodeURIComponent(nodeId)}/xray`);
  assert.equal(area('inbounds').props.value, '[]');
  assert.equal(area('outbounds').props.value, '[]');
  assert.equal(stringify(parse(area('core').props.value)), '{"core_type":"","target_version":"","api_address":""}');
  assert.equal(stringify(parse(area('raw_patch').props.value)), '{"present":false,"value":null}');
  assert.equal(stringify(runtime), runtimeBefore);
  console.log('XrayPage component behavior: PASS (REST transport simulated; production acceptance belongs to PM)');
  }
  }
  }
} finally {
  if (renderer) await act(async () => renderer.unmount());
  globalThis.fetch = originalFetch;
  delete globalThis.IS_REACT_ACT_ENVIRONMENT;
  await vite.close();
}
