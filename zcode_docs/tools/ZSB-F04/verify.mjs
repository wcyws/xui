#!/usr/bin/env node
// ZSB-F04 verify.mjs — headless exercise of the offline explorer.
//
// No browser is available in this environment, so the page is built so that
// its query logic is plain JavaScript loadable in node: data.js assigns
// globalThis.ZSB_F04_DATA (same IIFE the browser runs) and explorer.js
// exports its pure query/render functions via CommonJS. This script loads
// BOTH files exactly as shipped, exercises one real query in EACH of the
// three fact classes through those same functions, and checks the rendered
// output counts against the raw input artifacts (ZSB-C01 references.json +
// references.tsv, ZSB-C02 interface_satisfaction.json, ZSB-C03
// consumers.json).
//
// Usage: node verify.mjs <artifact_dir> <repo_root>
// Exits 0 on PASS, 1 on any FAIL.

import { readFileSync } from 'node:fs';
import { createRequire } from 'node:module';
import { resolve } from 'node:path';

const artifactDir = resolve(process.argv[2] || 'zcode_docs/artifacts/ZSB-F04');
const repoRoot = resolve(process.argv[3] || '.');
const require = createRequire(import.meta.url);

// --- load the shipped data.js exactly as the browser loads it -------------
// Indirect eval => global scope; data.js's IIFE falls back to globalThis
// when window is undefined, so the assignment lands on globalThis.
(0, eval)(readFileSync(resolve(artifactDir, 'data.js'), 'utf8'));
const data = globalThis.ZSB_F04_DATA;
if (!data) { console.error('FAIL: ZSB_F04_DATA not defined by data.js'); process.exit(1); }

// --- load the shipped explorer.js and its exported pure functions --------
const explorer = require(resolve(artifactDir, 'explorer.js'));

// --- load the raw input artifacts for independent comparison -------------
const rawC1 = JSON.parse(readFileSync(resolve(repoRoot, 'zcode_docs/artifacts/ZSB-C01/references.json'), 'utf8'));
const rawC2 = JSON.parse(readFileSync(resolve(repoRoot, 'zcode_docs/artifacts/ZSB-C02/interface_satisfaction.json'), 'utf8'));
const rawC3 = JSON.parse(readFileSync(resolve(repoRoot, 'zcode_docs/artifacts/ZSB-C03/consumers.json'), 'utf8'));
const tsvLines = readFileSync(resolve(repoRoot, 'zcode_docs/artifacts/ZSB-C01/references.tsv'), 'utf8').split('\n');
while (tsvLines.length && tsvLines[tsvLines.length - 1] === '') tsvLines.pop();
const tsvRows = tsvLines.length - 1;

let failures = 0;
function check(name, actual, expected) {
  const ok = actual === expected;
  if (!ok) failures += 1;
  console.log(`${ok ? 'PASS' : 'FAIL'}  ${name}: ${actual}${ok ? '' : ` != expected ${expected}`}`);
}
function countMatches(haystack, needle) {
  return haystack.split(needle).length - 1;
}

console.log(`verify.mjs: exercising ${artifactDir} against raw inputs in ${repoRoot}`);

// ===========================================================================
// Dataset-level pass-through: totals must equal the raw artifacts exactly.
// ===========================================================================
check('data.goSymbols total == raw C01 declarations',
  data.goSymbols.length, rawC1.declarations.length);
check('data.goSymbols reference sites == raw C01 reference sites',
  data.goSymbols.reduce((n, s) => n + s.reference_sites.length, 0),
  rawC1.declarations.reduce((n, d) => n + d.reference_sites.length, 0));
check('data.goSymbols reference sites == C01 references.tsv data rows',
  data.goSymbols.reduce((n, s) => n + s.reference_sites.length, 0), tsvRows);
check('data.tsExports total == raw C03 exports',
  data.tsExports.length, rawC3.exports.length);
check('data.tsExports consumer sites == raw C03 consumer sites',
  data.tsExports.reduce((n, e) => n + e.consumers.length, 0),
  rawC3.exports.reduce((n, e) => n + e.consumers.length, 0));
check('data.interfaceSatisfaction total == raw C02 records',
  data.interfaceSatisfaction.length, rawC2.records.length);

// ===========================================================================
// Class 1 — Go declaration/reference query (ZSB-C01):
//   errors.New, package github.com/wcyws/xui/internal/contracts/errors
// ===========================================================================
const GO_PKG = 'github.com/wcyws/xui/internal/contracts/errors';
const rawNew = rawC1.declarations.find(
  (d) => d.package_path === GO_PKG && d.receiver === '' && d.name === 'New' && d.kind === 'func');
if (!rawNew) { console.error('FAIL: raw C01 anchor errors.New not found'); process.exit(1); }
const sym = explorer.goLookup(data, GO_PKG, '', 'New', 'func');
check('C1 goLookup(errors.New) found', sym !== null, true);
check('C1 goReferenceCount(errors.New) == raw C01 reference_count',
  explorer.goReferenceCount(sym), rawNew.reference_count);
check('C1 data.js reference_sites == raw C01 reference_sites',
  sym.reference_sites.length, rawNew.reference_sites.length);
const goTable = explorer.renderGoTable([sym]);
check('C1 rendered go-symbol rows', countMatches(goTable, 'class="go-symbol"'), 1);
check('C1 rendered reference-site rows == raw C01 reference_count',
  countMatches(goTable, 'class="site"'), rawNew.reference_count);
// unfiltered search must surface every declaration (page default view)
check('C1 goSearch("") returns all declarations',
  explorer.goSearch(data, '', 'all').length, rawC1.declarations.length);

// ===========================================================================
// Class 2 — TypeScript export/consumer query (ZSB-C03):
//   interface Task declared in src/api/types.ts
// ===========================================================================
const rawTask = rawC3.exports.find(
  (e) => e.module === 'src/api/types.ts' && e.name === 'Task' && e.kind === 'interface');
if (!rawTask) { console.error('FAIL: raw C03 anchor Task not found'); process.exit(1); }
const exp = explorer.tsLookup(data, 'src/api/types.ts', 'Task', 'interface');
check('C3 tsLookup(src/api/types.ts::Task) found', exp !== null, true);
check('C3 tsConsumerCount(Task) == raw C03 consumers.length',
  explorer.tsConsumerCount(exp), rawTask.consumers.length);
check('C3 data.js consumers == raw C03 consumers',
  exp.consumers.length, rawTask.consumers.length);
const tsTable = explorer.renderTsTable([exp]);
check('C3 rendered ts-export rows', countMatches(tsTable, 'class="ts-export"'), 1);
check('C3 rendered consumer-site rows == raw C03 consumers.length',
  countMatches(tsTable, 'class="site"'), rawTask.consumers.length);
check('C3 tsSearch("") returns all exports',
  explorer.tsSearch(data, '', 'all').length, rawC3.exports.length);

// ===========================================================================
// Class 3 — interface satisfaction query (ZSB-C02):
//   interface TxRunner in internal/controller/store/credentials
// ===========================================================================
const IFACE_PKG = 'github.com/wcyws/xui/internal/controller/store/credentials';
const rawTx = rawC2.records.filter(
  (r) => r.interface.package === IFACE_PKG && r.interface.name === 'TxRunner');
if (rawTx.length === 0) { console.error('FAIL: raw C02 anchor TxRunner not found'); process.exit(1); }
const pairs = explorer.ifaceLookup(data, IFACE_PKG, 'TxRunner');
check('C2 ifaceLookup(TxRunner) pairs == raw C02 record count',
  explorer.ifacePairCount(pairs), rawTx.length);
check('C2 rendered iface-record rows == raw C02 record count',
  countMatches(explorer.renderIfaceTable(pairs), 'class="iface-record"'), rawTx.length);
check('C2 rendered required-method rows == raw C02 sum(required)',
  countMatches(explorer.renderIfaceTable(pairs), 'class="site"'),
  rawTx.reduce((n, r) => n + r.required.length, 0));
check('C2 ifaceSearch("") returns all records',
  explorer.ifaceSearch(data, '', 'all').length, rawC2.records.length);

// ===========================================================================
if (failures > 0) {
  console.error(`verify.mjs: ${failures} check(s) FAILED`);
  process.exit(1);
}

// ===========================================================================
// Stage B — page wiring exercise with a minimal DOM shim.
// A real browser is not available in this environment, so we run the page's
// own initPage() against a tiny document stub: explorer.js is re-required
// with globalThis.document defined, the tab/filter handlers it registers are
// fired exactly like real events, and the resulting innerHTML / count-line
// are checked against the same function results and raw inputs.
// ===========================================================================
function stubEl(id) {
  return {
    id,
    innerHTML: '',
    textContent: '',
    value: '',
    className: '',
    _handlers: {},
    _attrs: {},
    _children: [],
    addEventListener(type, fn) { (this._handlers[type] = this._handlers[type] || []).push(fn); },
    fire(type, event) { (this._handlers[type] || []).forEach((fn) => fn(event)); },
    getAttribute(name) { return this._attrs[name]; },
    setAttribute(name, v) { this._attrs[name] = v; },
    appendChild(child) { this._children.push(child); },
    querySelectorAll() { return []; },
  };
}

const elements = {};
for (const id of ['zsb-f04-root', 'tabs', 'query', 'kind-select', 'clear', 'count-line', 'results', 'provenance']) {
  elements[id] = stubEl(id);
}
globalThis.document = {
  readyState: 'complete',
  getElementById: (id) => elements[id] || null,
  createElement: (tag) => stubEl(tag),
  addEventListener: () => {},
};

// Re-execute explorer.js (fresh module) so initPage() runs against the shim.
delete require.cache[require.resolve(resolve(artifactDir, 'explorer.js'))];
require(resolve(artifactDir, 'explorer.js'));

console.log('-- page wiring (DOM shim) --');
const results = elements['results'];
const countLine = elements['count-line'];

check('page initial view renders Go tab with cap 300 of 835',
  countMatches(results.innerHTML, 'class="go-symbol"'), 300);
check('page initial count-line reports 835 declarations',
  countLine.textContent.includes('835 declaration'), true);
check('page provenance footer shows source base commit',
  elements.provenance.innerHTML.includes('147231777d3e84e2519df8f27f4166bd506cc8be'), true);
check('page provenance footer shows frozen C01 input hash',
  elements.provenance.innerHTML.includes('58d3b3f554c32440e2a9de8857d08ff2c05e26450a2e43c9be0f076f616b7162'), true);

// TS tab + query filter, fired as real events
elements.tabs.fire('click', { target: { getAttribute: () => 'ts' } });
elements.query.value = 'Task';
elements.query.fire('input');
const expectedTs = explorer.tsSearch(data, 'Task', 'all');
check('page TS tab + filter "Task" renders tsSearch row count',
  countMatches(results.innerHTML, 'class="ts-export"'), expectedTs.length);
check('page TS count-line matches filter total',
  countLine.textContent.includes(`${expectedTs.length} export`), true);

// Interface tab + query filter (scoped: the credentials TxRunner; a plain
// "TxRunner" substring correctly matches both TxRunner interfaces, 26, and
// the scoped query also catches one extra record where TxRunner is the
// implementing type of another interface — expected 14)
elements.tabs.fire('click', { target: { getAttribute: () => 'iface' } });
elements.query.value = 'store/credentials TxRunner';
elements.query.fire('input');
check('page iface tab + filter "store/credentials TxRunner" renders ifaceSearch row count',
  countMatches(results.innerHTML, 'class="iface-record"'),
  explorer.ifaceSearch(data, 'store/credentials TxRunner', 'all').length);
check('page iface substring filter "TxRunner" matches both TxRunner interfaces',
  explorer.ifaceSearch(data, 'TxRunner', 'all').length,
  rawC2.records.filter((r) =>
    (r.interface.package + ' ' + r.interface.name + ' ' + r.type.package + ' ' + r.type.name)
      .toLowerCase().includes('txrunner')).length);

// Go kind filter via the select change event
elements.tabs.fire('click', { target: { getAttribute: () => 'go' } });
elements.query.value = '';
elements['kind-select'].value = 'method';
elements['kind-select'].fire('change');
check('page Go tab kind=method renders raw C01 method count',
  countMatches(results.innerHTML, 'class="go-symbol"'),
  rawC1.declarations.filter((d) => d.kind === 'method').length);

delete globalThis.document;

if (failures > 0) {
  console.error(`verify.mjs: ${failures} check(s) FAILED`);
  process.exit(1);
}
console.log('verify.mjs: ALL CHECKS PASSED');
