// Real SPA/REST save-and-reopen proof. No issue/renew request is sent here.
import fs from 'node:fs/promises';
import path from 'node:path';
import { pathToFileURL } from 'node:url';
const [base, inputFile, outputDirectory] = process.argv.slice(2);
if (!base || !inputFile || !outputDirectory) throw new Error('usage: browser.mjs BASE INPUT_JSON OUTPUT_DIRECTORY');
const input = JSON.parse(await fs.readFile(inputFile, 'utf8'));
const {chromium} = await import(process.env.XUI_PLAYWRIGHT_MODULE ? pathToFileURL(process.env.XUI_PLAYWRIGHT_MODULE).href : 'playwright');
await fs.mkdir(outputDirectory, {recursive: true, mode: 0o700});
const browser = await chromium.launch({headless: true, executablePath: process.env.XUI_CHROME_PATH, args: ['--no-sandbox']});
const context = await browser.newContext();
const page = await context.newPage();
const writes = [], responses = [];
page.on('request', r => { if (r.method() !== 'GET' && new URL(r.url()).pathname.startsWith('/api/')) writes.push({method:r.method(), path:new URL(r.url()).pathname}); });
async function save(label, endpoint) {
  const done = page.waitForResponse(r => new URL(r.url()).pathname === endpoint && r.request().method() === 'POST');
  await page.getByRole('button', {name:label, exact:true}).click();
  const response = await done;
  const raw = await response.text();
  if (response.status() !== 200 || !JSON.parse(raw).ok || raw.includes(input.token)) throw new Error(`unsafe or failed ${endpoint}`);
  const data = JSON.parse(raw).data;
  responses.push({path:endpoint, status:response.status(), data});
  await page.getByRole('button', {name:label, exact:true}).waitFor({state:'visible'});
  await page.waitForFunction(() => !document.querySelector('fieldset')?.disabled);
  return data;
}
try {
  await page.goto(`${base}/certificates`);
  await page.getByRole('heading', {name:'Certificates', exact:true}).waitFor();
  await page.getByLabel('Target Node', {exact:true}).selectOption(input.node_id);
  let profile;
  let provider = null, hostname = null;
  if (input.profile_id) { profile = {id:input.profile_id}; } else {
  await page.getByLabel('Provider name', {exact:true}).fill(input.name);
  await page.getByLabel('Cloudflare zone ID', {exact:true}).fill(input.zone_id);
  await page.getByLabel('Cloudflare token', {exact:true}).fill(input.token);
  provider = await save('Save provider', '/api/v1/cloudflare/providers');
  if (await page.getByLabel('Cloudflare token', {exact:true}).inputValue()) throw new Error('token retained after save');
  await page.getByLabel('Explicit hostname', {exact:true}).fill(input.hostname);
  hostname = await save('Save hostname', '/api/v1/hostnames');
  await page.getByLabel('Profile name', {exact:true}).fill(input.name);
  await page.getByLabel('Explicit CA directory URL', {exact:true}).fill(input.ca_directory);
  await page.getByLabel('Node certificate file path', {exact:true}).fill(input.certificate_path);
  await page.getByLabel('Node private key file path', {exact:true}).fill(input.private_key_path);
  if (input.account_email) await page.getByLabel('Account email (optional)', {exact:true}).fill(input.account_email);
  profile = await save('Save certificate profile', '/api/v1/certificate-profiles');
  if (writes.some(w => !['/api/v1/cloudflare/providers','/api/v1/hostnames','/api/v1/certificate-profiles'].includes(w.path))) throw new Error('save dispatched an operation');
  }
  await page.screenshot({path:path.join(outputDirectory,'saved.png'), fullPage:true});
  await context.close();
  const reopened = await browser.newContext();
  const fresh = await reopened.newPage();
  await fresh.goto(`${base}/certificates`);
  await fresh.getByLabel('Target Node', {exact:true}).selectOption(input.node_id);
  await fresh.getByLabel('Saved profile', {exact:true}).selectOption(profile.id);
  await fresh.getByText(input.ca_directory, {exact:true}).waitFor();
  if (await fresh.getByLabel('Cloudflare token', {exact:true}).inputValue()) throw new Error('reopened page received token');
  await fresh.screenshot({path:path.join(outputDirectory,'reopened.png'), fullPage:true});
  await fs.writeFile(path.join(outputDirectory,'save-reopen.json'), JSON.stringify({provider,hostname,profile,writes,responses,proof:input.profile_id ? 'existing saved profile read in fresh browser; no writes' : 'real SPA Save and fresh browser read; no issue or renew executed'},null,2));
  console.log(JSON.stringify({profile_id:profile.id, provider_id:provider?.id ?? null, hostname_id:hostname?.id ?? null, writes, reopened:true}));
} finally { await browser.close(); }
