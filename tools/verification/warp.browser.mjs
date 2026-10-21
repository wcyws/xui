/** Real embedded-SPA actions. No route mocks, seeded WARP outbound or API Save.
 * Normal local browser integration is proved separately from PM full runtime.
 * --input is a restricted JSON containing base_url/node_id/source/tag/out.
 * --module and --chrome explicitly select the installed Playwright/Chromium.
 * --mode prepare-save|reread|runtime-fixture|push|bad-peer|restore-peer.
 * Import also requires --account (owner-only JSON).
 * Reread requires --oracle: all14 fields authored/sealed before actual Compile.
 */
import assert from 'node:assert/strict';
import fs from 'node:fs/promises';
import path from 'node:path';
import { pathToFileURL } from 'node:url';
import { createRequire } from 'node:module';
import { createHash, randomUUID } from 'node:crypto';
import { isDeepStrictEqual } from 'node:util';
import { createInterface } from 'node:readline';

const require = createRequire(new URL('../../web/package.json', import.meta.url));
const { parse, stringify } = require('lossless-json');
if (process.argv.includes('--help')) {
  console.log('node warp.browser.mjs --input INPUT --module PLAYWRIGHT --chrome CHROMIUM --mode prepare-save|reread|runtime-fixture|push|bad-peer|restore-peer [--account OWNER_ONLY_JSON] [--oracle PRESEALED_FULL14_JSON]');
  process.exit(0);
}
assert.equal((process.argv.length-2)%2, 0, 'flags require explicit values');
const options = Object.fromEntries(process.argv.slice(2).reduce((rows, value, index, all) =>
  index % 2 === 0 ? [...rows, [value.replace(/^--/, ''), all[index + 1]]] : rows, []));
for (const name of ['input', 'module', 'chrome', 'mode']) assert.ok(options[name], `--${name} required`);
assert.ok(['prepare-save', 'reread', 'runtime-fixture', 'push', 'bad-peer', 'restore-peer'].includes(options.mode), 'unknown browser mode');
process.umask(0o077);
const input = JSON.parse(await fs.readFile(options.input, 'utf8'));
const compileFields = ['service_identities', 'relay_outbounds', 'node_id', 'core_type', 'target_version', 'api_address',
  'config', 'json', 'client_identities', 'inbound_bindings', 'outbound_identities', 'warnings', 'validation', 'trace'].sort();
const same = (actual, expected, label) => assert.ok(isDeepStrictEqual(actual, expected), label);
const acknowledgements = options.coordinated === 'true' ? createInterface({ input: process.stdin })[Symbol.asyncIterator]() : null;
async function checkpoint(name) {
  if (!acknowledgements) return;
  console.log(JSON.stringify({ checkpoint: name }));
  assert.equal((await acknowledgements.next()).value, 'continue', 'caller audit did not acknowledge phase');
}
let oracle, oracleBytes;
if (options.mode === 'reread') {
  assert.ok(options.oracle, 'reread requires a presealed complete14-field oracle');
  assert.equal((await fs.stat(options.oracle)).mode & 0o077, 0, 'oracle must be owner-only');
  oracleBytes = await fs.readFile(options.oracle);
  oracle = parse(oracleBytes.toString());
  same(Object.keys(oracle).sort(), compileFields, 'oracle must contain all14 original response fields');
}
const out = path.resolve(input.out);
// An initial repeated invocation must fail before another registration.
if (options.mode === 'prepare-save') await fs.mkdir(out, { mode: 0o700 });
else assert.ok((await fs.stat(out)).isDirectory(), 'original preparation output required');
await fs.chmod(out, 0o700);
const save = (name, value) => fs.writeFile(path.join(out, name), stringify(value, null, 2)+'\n', { mode: 0o600 });
if (oracle) await save('compile-oracle-seal.json', { sha256: createHash('sha256').update(oracleBytes).digest('hex'),
  fields: compileFields, sealed_before_actual_compile: true });
const { chromium } = await import(pathToFileURL(options.module));
// Each invocation creates a new actual browser profile. Controller restart
// uses the same original DB/key outside this script, before reread mode.
const profile = path.join(out, 'profile-'+options.mode+'-'+randomUUID());
const browser = await chromium.launchPersistentContext(profile, { executablePath: options.chrome, headless: true,
  args: ['--no-sandbox', '--disable-dev-shm-usage'], downloadsPath: path.join(out, 'downloads'),
  viewport: { width: 1440, height: 1100 }, acceptDownloads: true });
process.once('SIGTERM', async () => { await browser.close(); process.exit(143); });
const page = await browser.newPage();
page.setDefaultTimeout(20000);
const requests = [], errors = [];
page.on('request', request => {
  const url = new URL(request.url());
  if (url.pathname.startsWith('/api/v1/')) requests.push({ method: request.method(), path: url.pathname });
});
page.on('pageerror', error => errors.push(String(error)));
const draftPath = `/api/v1/nodes/${encodeURIComponent(input.node_id)}/draft`;
const click = name => page.getByRole('button', { name, exact: true }).click();
// Response observation/click unit transplanted from the current normal
// controller-recovery.browser.mjs action; adapted to lossless full responses.
async function action(method, pathname, operation, status = 200) {
  const observation = page.waitForResponse(response => response.request().method() === method &&
    new URL(response.url()).pathname === pathname);
  await operation();
  const response = await observation, body = parse(await response.text());
  assert.equal(response.status(), status); assert.equal(body.ok, true);
  return body.data;
}
async function openWG(outboundID) {
  const select = page.getByLabel('Existing local WireGuard outbound', { exact: true });
  const rows = parse(await page.getByLabel('outbounds', { exact: true }).inputValue());
  const index = rows.findIndex(row => row.id === outboundID);
  assert.ok(index >= 0);
  await select.selectOption(String(index)); await click('Edit outbound WireGuard fields');
  return page.getByRole('dialog', { name: 'Edit outbound WireGuard fields', exact: true });
}
async function readControls(outboundID, expected, submit = false) {
  const dialog = await openWG(outboundID);
  for (const name of ['private_key', 'no_kernel_tun', 'domain_strategy']) {
    await dialog.getByLabel(name+' action', { exact: true }).selectOption('set');
    same(await dialog.getByLabel(name+' value', { exact: true }).inputValue(), String(expected[name]), name+' control differs');
    if (submit) {
      if (name === 'no_kernel_tun') await dialog.getByLabel(name+' value', { exact: true }).selectOption(String(expected[name]));
      else await dialog.getByLabel(name+' value', { exact: true }).fill(String(expected[name]));
    }
  }
  await dialog.getByLabel('addresses action', { exact: true }).selectOption('use');
  assert.equal(await dialog.getByRole('button', { name: /^Remove addresses row / }).count(), expected.addresses.length);
  for (let i = 0; i < expected.addresses.length; i++) {
    same(await dialog.getByLabel(`addresses row ${i+1}`, { exact: true }).inputValue(), expected.addresses[i], 'address control differs');
    if (submit) await dialog.getByLabel(`addresses row ${i+1}`, { exact: true }).fill(expected.addresses[i]);
  }
  await dialog.locator('summary').filter({ hasText: 'Peers' }).click();
  await dialog.getByLabel('peers action', { exact: true }).selectOption('use');
  const firstPeer = dialog.getByRole('group', { name: 'Peer 1', exact: true });
  for (const name of ['endpoint', 'public_key']) {
    await firstPeer.getByLabel(name+' action', { exact: true }).selectOption('set');
    same(await firstPeer.getByLabel(name+' value', { exact: true }).inputValue(), expected.peers[0][name], 'peer control differs');
    if (submit) await firstPeer.getByLabel(name+' value', { exact: true }).fill(expected.peers[0][name]);
  }
  await dialog.locator('summary').filter({ hasText: 'Reserved bytes and MTU' }).click();
  await dialog.getByLabel('reserved action', { exact: true }).selectOption('set');
  const reserved = [...Buffer.from(expected.reserved, 'base64')].join(',');
  same(await dialog.getByLabel('reserved value', { exact: true }).inputValue(), reserved, 'reserved control differs');
  await dialog.getByLabel('mtu action', { exact: true }).selectOption('set');
  same(await dialog.getByLabel('mtu value', { exact: true }).inputValue(), String(expected.mtu), 'MTU control differs');
  if (submit) {
    await dialog.getByLabel('reserved value', { exact: true }).fill(reserved);
    await dialog.getByLabel('mtu value', { exact: true }).fill(String(expected.mtu));
  }
  await dialog.getByRole('button', { name: submit ? 'Submit WireGuard to local Draft' : 'Cancel WireGuard edit', exact: true }).click();
}
async function routeInbound(inboundID, outboundID) {
  const rows = parse(await page.getByLabel('inbounds', { exact: true }).inputValue());
  const outboundRows = parse(await page.getByLabel('outbounds', { exact: true }).inputValue());
  await page.getByLabel('Existing local inbound', { exact: true }).selectOption(String(rows.findIndex(row => row.id === inboundID)));
  await click('Edit inbound basic fields');
  const dialog = page.getByRole('dialog', { name: 'Edit inbound basic fields', exact: true });
  await dialog.getByLabel('Inbound default outbound', { exact: true }).selectOption(String(outboundRows.findIndex(row => row.id === outboundID)));
  await dialog.getByRole('button', { name: 'Submit to local Draft', exact: true }).click();
}
async function compile(expectedFile, filename) {
  const expectedBytes = await fs.readFile(expectedFile);
  const expected = parse(expectedBytes.toString());
  same(Object.keys(expected).sort(), compileFields, 'presealed oracle must contain all14 fields');
  await save(filename+'-oracle-seal.json', { sha256: createHash('sha256').update(expectedBytes).digest('hex') });
  const compiled = await action('POST', draftPath+'/compile', () => click('Compile saved Draft'));
  await save(filename+'.json', compiled);
  same(Object.keys(compiled).sort(), compileFields, 'Compile response must retain all14 original fields');
  same(compiled, expected, 'complete Compile response differs from presealed oracle');
}
async function pushSaved() {
  assert.ok(options.oracle, 'full Push needs its presealed whole14 oracle');
  await compile(options.oracle, 'push-'+options.mode+'-compiled-response');
  const compiled = parse(await fs.readFile(path.join(out, 'push-'+options.mode+'-compiled-response.json'), 'utf8'));
  assert.ok(compiled.json.outbounds.filter(row => row.protocol === 'wireguard').every(row => row.settings.noKernelTun === true),
    'all WireGuard runtime outbounds must already be userspace in original full Compile');
  await page.getByRole('link', { name: 'Open explicit Push', exact: true }).click();
  const panel = page.getByRole('region', { name: 'Saved configuration Push', exact: true });
  await panel.getByLabel('Select a node', { exact: true }).selectOption(input.node_id);
  const queued = await action('POST', `/api/v1/nodes/${encodeURIComponent(input.node_id)}/push`,
    () => panel.getByRole('button', { name: 'Push saved configuration', exact: true }).click(), 202);
  await save('push-'+options.mode+'-accepted.json', queued);
  const section = panel.getByRole('region', { name: 'Saved Push Task '+queued.id, exact: true });
  const deadline = Date.now()+90000;
  let task;
  do {
    assert.ok(Date.now()<deadline, 'accepted Task deadline; do not resubmit Push');
    task = await action('GET', `/api/v1/tasks/${encodeURIComponent(queued.id)}`,
      () => section.getByRole('button', { name: 'Refresh', exact: true }).click());
    if (!['succeeded','failed'].includes(task.status)) await new Promise(resolve => setTimeout(resolve, 500));
  } while (!['succeeded','failed'].includes(task.status));
  await save('push-'+options.mode+'-task.json', task);
  assert.equal(task.status, 'succeeded'); assert.equal(task.phase, 'applied');
  assert.equal(task.node_id, input.node_id); assert.equal(task.payload.outcome, 'applied');
  assert.ok(task.payload.revision_id, 'same Task must identify its applied revision');
  assert.ok(task.payload.receipt?.ok || task.payload.observation?.runtime_confirmation, 'actual Apply receipt/runtime confirmation required');
  await section.getByRole('status').filter({ hasText: 'Application completed.' }).waitFor();
}
try {
  await page.goto(input.base_url + `/nodes/${encodeURIComponent(input.node_id)}/xray`);
  const outbounds = page.getByLabel('outbounds', { exact: true });
  await outbounds.waitFor();
  if (options.mode === 'prepare-save') {
    const before = await outbounds.inputValue();
    const originals = parse(before);
    await click('Prepare WARP outbound');
    const dialog = page.getByRole('dialog', { name: 'Prepare WARP outbound', exact: true });
    if (input.invalid_token_check) {
      assert.ok(options.account, 'invalid-token proof needs the owner original');
      assert.equal((await fs.stat(options.account)).mode & 0o077, 0);
      const account = JSON.parse(await fs.readFile(options.account, 'utf8'));
      const wrong = { ...account, access_token: 'invalid-token-for-explicit-2147-proof' };
      const groups = ['inbounds', 'outbounds', 'core', 'raw_patch'];
      const texts = await Promise.all(groups.map(name => page.getByLabel(name, { exact: true }).inputValue()));
      await dialog.getByLabel('WARP account source', { exact: true }).selectOption('import');
      for (const key of ['device_id', 'access_token', 'private_key']) await dialog.getByLabel('WARP '+key, { exact: true }).fill(wrong[key]);
      const responseReady = page.waitForResponse(response => response.request().method() === 'POST' && new URL(response.url()).pathname === '/api/v1/warp/import');
      await click('Import WARP parameters');
      const response = await responseReady, body = parse(await response.text());
      assert.equal(response.status(), 503); assert.equal(body.ok, false);
      await dialog.getByRole('alert').waitFor();
      for (const key of ['device_id', 'access_token', 'private_key']) same(await dialog.getByLabel('WARP '+key, { exact: true }).inputValue(), wrong[key], 'failed Import changed field');
      same(await Promise.all(groups.map(name => page.getByLabel(name, { exact: true }).inputValue())), texts, 'invalid token changed local groups');
      await save('invalid-token-safe.json', { http_status: response.status(), error: body.error, local_groups_preserved: true, input_preserved: true });
      await checkpoint('invalid-token');
      await dialog.getByLabel('WARP account source', { exact: true }).selectOption(input.source);
    }
    let parameters;
    if (input.source === 'generate') {
      parameters = await action('POST', '/api/v1/warp/generate', () => click('Generate WARP parameters'));
      const observation = page.waitForEvent('download');
      await click('Download WARP account original');
      const download = await observation;
      await download.saveAs(path.join(out, 'account.json')); await fs.chmod(path.join(out, 'account.json'), 0o600);
      same(JSON.parse(await fs.readFile(path.join(out, 'account.json'), 'utf8')), parameters.account, 'download is not the same account original');
    } else {
      assert.equal(input.source, 'import');
      assert.equal((await fs.stat(options.account)).mode & 0o077, 0);
      const account = JSON.parse(await fs.readFile(options.account, 'utf8'));
      await dialog.getByLabel('WARP account source', { exact: true }).selectOption('import');
      for (const key of ['device_id', 'access_token', 'private_key']) await dialog.getByLabel('WARP '+key, { exact: true }).fill(account[key]);
      parameters = await action('POST', '/api/v1/warp/import', () => click('Import WARP parameters'));
      for (const key of ['device_id', 'access_token', 'private_key']) same(parameters.account[key], account[key], 'import changed original '+key);
    }
    await save('parameters.json', parameters);
    same(await outbounds.inputValue(), before, 'Prepare must not edit local text');
    assert.equal(requests.some(row => row.method === 'PATCH' && row.path === draftPath), false);
    await checkpoint('prepared');
    await dialog.getByLabel('WARP outbound tag', { exact: true }).fill(input.tag);
    await click('Add WARP to local Draft');
    const local = parse(await outbounds.inputValue()), added = local.at(-1);
    same(local.slice(0, -1), originals, 'Add changed existing outbounds');
    assert.equal(added.tag, input.tag); assert.equal(added.protocol, 'wireguard');
    same(added.wireguard, parameters.wireguard, 'Add changed same-response WireGuard');
    assert.equal(requests.some(row => row.method === 'PATCH' && row.path === draftPath), false);
    await save('added.json', { outbound_id: added.id, tag: input.tag, wireguard: parameters.wireguard });
    await readControls(added.id, parameters.wireguard, true);
    if (input.route_inbound_id) await routeInbound(input.route_inbound_id, added.id);
    await checkpoint('local-ready');
    if (acknowledgements) {
      await compile(input.baseline_oracle, 'unsaved-compiled-response');
      await checkpoint('unsaved-compile');
    }
    const saved = await action('PATCH', draftPath, () => click('Save Draft'));
    await save('saved.json', saved);
    same(saved.document.outbounds.find(row => row.id === added.id).wireguard, parameters.wireguard, 'Save changed prepared WireGuard');
    await checkpoint('saved');
  } else if (options.mode === 'reread') {
    assert.equal(options.mode, 'reread');
    const added = parse(await fs.readFile(path.join(out, 'added.json'), 'utf8'));
    await readControls(added.outbound_id, added.wireguard);
    if (input.read_ordinary_userspace) {
      const ordinary = await openWG('outbound-2');
      await ordinary.getByLabel('no_kernel_tun action', { exact: true }).selectOption('set');
      assert.equal(await ordinary.getByLabel('no_kernel_tun value', { exact: true }).inputValue(), 'true');
      await ordinary.getByRole('button', { name: 'Cancel WireGuard edit', exact: true }).click();
    }
    await checkpoint('reread-controls');
    await compile(options.oracle, 'browser-compiled-response');
    await checkpoint('compiled');
  } else if (options.mode === 'runtime-fixture') {
    const dialog = await openWG('outbound-2');
    await dialog.getByLabel('no_kernel_tun action', { exact: true }).selectOption('set');
    await dialog.getByLabel('no_kernel_tun value', { exact: true }).selectOption('true');
    await dialog.getByRole('button', { name: 'Submit WireGuard to local Draft', exact: true }).click();
    await checkpoint('local-ready');
    const saved = await action('PATCH', draftPath, () => click('Save Draft'));
    await save('saved-runtime-fixture.json', saved);
    assert.equal(saved.document.outbounds.find(row => row.id === 'outbound-2').wireguard.no_kernel_tun, true);
    await checkpoint('saved');
  } else {
    if (options.mode !== 'push') {
      const added = parse(await fs.readFile(path.join(out, 'added.json'), 'utf8'));
      const dialog = await openWG(added.outbound_id);
      await dialog.locator('summary').filter({ hasText: 'Peers' }).click();
      await dialog.getByLabel('peers action', { exact: true }).selectOption('use');
      const peer = dialog.getByRole('group', { name: 'Peer 1', exact: true });
      await peer.getByLabel('endpoint action', { exact: true }).selectOption('set');
      await peer.getByLabel('endpoint value', { exact: true }).fill(options.mode === 'bad-peer' ? '127.0.0.1:9' : added.wireguard.peers[0].endpoint);
      await dialog.getByRole('button', { name: 'Submit WireGuard to local Draft', exact: true }).click();
      const saved = await action('PATCH', draftPath, () => click('Save Draft'));
      await save('saved-'+options.mode+'.json', saved);
    }
    await pushSaved();
  }
  assert.equal(errors.length, 0, 'browser page errors; see restricted evidence');
  await save('browser-'+options.mode+'-safe.json', { passed: true, fresh_profile: true,
    actual_controls: true, full14_compared: options.mode === 'reread', profile, requests, errors, push_applied_network_accounting_proven: false });
  console.log('WARP browser '+options.mode+' passed; Push/network/accounting are separate stages');
} finally {
  await save('browser-'+options.mode+'-requests.json', requests);
  await browser.close();
  if (acknowledgements) process.stdin.destroy();
}
