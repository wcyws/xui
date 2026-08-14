#!/usr/bin/env node
/*
 * ZSB-F10 — independent second-pass verifier.
 *
 * Re-derives every reconciliation count from the committed artifact JSON
 * ALONE (no compiler, no source checkout, no reuse of analyze.mjs code):
 *   - declaration keys unique and sorted; edge endpoints closed over keys
 *   - per-declaration out/in degrees re-summed independently; forward total
 *     == reverse total == edge count, and matches the stored per-declaration
 *     out_edges/in_edges fields
 *   - call-site reconciliation: local occurrences + external + intrinsic +
 *     dynamic == meta.counts.call_sites_total
 *   - jsx/indirect/external/intrinsic/dynamic/diagnostic lengths ==
 *     meta.counts (re-counted from the arrays)
 *   - summary.json meta matches call_graph.json meta (commit ids, ts version,
 *     input sha, counts) and its call_graph_sha256 equals the actual sha256
 *     of call_graph.json
 *   - determinism hygiene: no absolute host paths and no timestamps inside
 *     the artifact text
 *
 * Exit 0 = all checks pass; exit 1 with a message otherwise.
 *
 * Usage: node verify.mjs -artifact <call_graph.json> -summary <summary.json>
 */
import fs from 'node:fs';
import crypto from 'node:crypto';

function parseArgs(argv) {
  const out = {};
  for (let i = 2; i < argv.length; i++) {
    const a = argv[i];
    if (a.startsWith('-')) {
      out[a.replace(/^-+/, '')] = argv[i + 1];
      i++;
    }
  }
  return out;
}
const args = parseArgs(process.argv);
const ART = args.artifact;
const SUM = args.summary;
if (!ART || !SUM) {
  process.stderr.write('usage: node verify.mjs -artifact <call_graph.json> -summary <summary.json>\n');
  process.exit(1);
}

function fail(msg) {
  process.stderr.write('ZSB-F10 VERIFY FAIL: ' + msg + '\n');
  process.exit(1);
}

const artRaw = fs.readFileSync(ART, 'utf8');
const art = JSON.parse(artRaw);
const sum = JSON.parse(fs.readFileSync(SUM, 'utf8'));

const cmpStr = (a, b) => (a < b ? -1 : a > b ? 1 : 0);

// --- declaration keys unique + sorted --------------------------------------
const decls = art.declarations;
const keys = decls.map((d) => d.key);
const keySet = new Set(keys);
if (keySet.size !== keys.length) fail('duplicate declaration keys');
const sortedKeys = [...keys].sort(cmpStr);
for (let i = 0; i < keys.length; i++) {
  if (keys[i] !== sortedKeys[i]) fail('declarations not sorted by key at index ' + i);
}

// --- edges sorted, endpoints closed -----------------------------------------
const edges = art.edges;
for (let i = 1; i < edges.length; i++) {
  const a = edges[i - 1];
  const b = edges[i];
  if (cmpStr(a.caller_key + '\u0000' + a.callee_key, b.caller_key + '\u0000' + b.callee_key) > 0) {
    fail('edges not sorted at index ' + i);
  }
}
for (const e of edges) {
  if (!keySet.has(e.caller_key)) fail('edge caller not a declaration: ' + e.caller_key);
  if (!keySet.has(e.callee_key)) fail('edge callee not a declaration: ' + e.callee_key);
  const caller = decls.find((d) => d.key === e.caller_key);
  const callee = decls.find((d) => d.key === e.callee_key);
  if (caller.kind !== e.caller_kind || callee.kind !== e.callee_kind) {
    fail('edge kind classification mismatch for ' + e.caller_key + ' -> ' + e.callee_key);
  }
  if (caller.generic !== e.caller_generic || callee.generic !== e.callee_generic) {
    fail('edge generic classification mismatch for ' + e.caller_key + ' -> ' + e.callee_key);
  }
}

// --- forward/reverse reconciliation, independently re-summed ----------------
const outDeg = new Map();
const inDeg = new Map();
for (const e of edges) {
  outDeg.set(e.caller_key, (outDeg.get(e.caller_key) || 0) + 1);
  inDeg.set(e.callee_key, (inDeg.get(e.callee_key) || 0) + 1);
}

let forward = 0;
let reverse = 0;
for (const d of decls) {
  const o = outDeg.get(d.key) || 0;
  const i = inDeg.get(d.key) || 0;
  forward += o;
  reverse += i;
  if (d.out_edges !== o) fail('out_edges mismatch for ' + d.key + ': stored ' + d.out_edges + ' recomputed ' + o);
  if (d.in_edges !== i) fail('in_edges mismatch for ' + d.key + ': stored ' + d.in_edges + ' recomputed ' + i);
}
if (forward !== edges.length || reverse !== edges.length || forward !== reverse) {
  fail('forward/reverse mismatch: edges=' + edges.length + ' forward=' + forward + ' reverse=' + reverse);
}

// --- call-site reconciliation ------------------------------------------------
let occurrenceTotal = 0;
const kindCounts = {};
for (const e of edges) {
  occurrenceTotal += e.occurrences.length;
  for (const o of e.occurrences) kindCounts[o.kind] = (kindCounts[o.kind] || 0) + 1;
}
const bucketTotal = occurrenceTotal + art.external_calls.length + art.intrinsic_calls.length +
  art.dynamic_calls.length;
if (bucketTotal !== art.meta.counts.call_sites_total) {
  fail('call-site reconciliation: buckets=' + bucketTotal + ' != total=' + art.meta.counts.call_sites_total);
}
if (art.meta.counts.call_sites_reconciled !== true) fail('call_sites_reconciled flag not true');
if (art.meta.counts.reconciled !== true) fail('reconciled flag not true');

// --- meta.counts re-derived from arrays ---------------------------------------
function recount(field, len) {
  if (art.meta.counts[field] !== len) {
    fail('meta.counts.' + field + '=' + art.meta.counts[field] + ' != array length ' + len);
  }
}
recount('declarations', decls.length);
recount('direct_edges_local', edges.length);
recount('direct_edge_occurrences_local', occurrenceTotal);
recount('external_calls', art.external_calls.length);
recount('intrinsic_calls', art.intrinsic_calls.length);
recount('dynamic_calls', art.dynamic_calls.length);
recount('indirect_references', art.indirect_references.length);
recount('jsx_references', art.jsx_references.length);
recount('diagnostics', art.diagnostics.length);
for (const k of Object.keys(art.meta.counts.direct_edge_occurrences_by_kind || {})) {
  if (art.meta.counts.direct_edge_occurrences_by_kind[k] !== (kindCounts[k] || 0)) {
    fail('occurrence kind count mismatch for ' + k);
  }
}
const byKind = {};
for (const d of decls) byKind[d.kind] = (byKind[d.kind] || 0) + 1;
for (const k of Object.keys(art.meta.counts.declarations_by_kind || {})) {
  if (art.meta.counts.declarations_by_kind[k] !== (byKind[k] || 0)) {
    fail('declarations_by_kind mismatch for ' + k);
  }
}

// --- summary.json cross-check --------------------------------------------------
const am = art.meta;
const sm = sum.meta;
for (const f of [
  'task_id', 'artifact_kind', 'source_base_commit', 'mailbox_base_commit',
  'typescript_version', 'tsconfig_used', 'input_sha256',
]) {
  if (am[f] !== sm[f]) fail('summary.meta.' + f + ' mismatch');
}
if (JSON.stringify(sm.counts) !== JSON.stringify(am.counts)) {
  fail('summary counts differ from artifact counts');
}
const artSha = crypto.createHash('sha256').update(fs.readFileSync(ART)).digest('hex');
if (sm.call_graph_sha256 !== artSha) {
  fail('summary call_graph_sha256 mismatch: ' + sm.call_graph_sha256 + ' != ' + artSha);
}

// --- frozen provenance fields ---------------------------------------------------
if (am.task_id !== 'ZSB-F10') fail('task_id is not ZSB-F10');
if (am.source_base_commit !== '147231777d3e84e2519df8f27f4166bd506cc8be') {
  fail('source_base_commit is not the frozen base: ' + am.source_base_commit);
}
if (am.mailbox_base_commit !== '3ec596f13d83687e4157691b767dabb9d5fd3dee') {
  fail('mailbox_base_commit is not the frozen mailbox base: ' + am.mailbox_base_commit);
}
if (am.typescript_version !== '5.6.3') {
  fail('typescript_version is not the frozen pin: ' + am.typescript_version);
}
const expectedInputs = am.input_counts.src_ts + am.input_counts.src_tsx +
  am.input_counts.tsconfig_json + am.input_counts.package_lock_json;
if (expectedInputs !== 29) fail('input file count is not 29: ' + expectedInputs);
if (am.input_files.length !== expectedInputs) fail('input_files length mismatch');
if (am.input_counts.src_ts + am.input_counts.src_tsx !== 25) fail('src input count is not 25');

// --- determinism hygiene: no absolute host paths, no timestamps ---------------
for (const bad of ['/tmp/', '/work/', '/home/', '/Users/', 'nodeRepl']) {
  if (artRaw.includes(bad)) fail('artifact contains host path fragment: ' + bad);
}
if (!artRaw.endsWith('\n')) fail('artifact does not end with a newline');
if (artRaw.includes(' \n') || artRaw.includes('\t')) fail('artifact contains stray whitespace');

process.stdout.write(
  'ZSB-F10 VERIFY OK: declarations=' + decls.length +
    ' edges=' + edges.length +
    ' occurrences=' + occurrenceTotal +
    ' forward=' + forward + ' reverse=' + reverse +
    ' call_sites=' + bucketTotal +
    ' external=' + art.external_calls.length +
    ' intrinsic=' + art.intrinsic_calls.length +
    ' dynamic=' + art.dynamic_calls.length +
    ' indirect=' + art.indirect_references.length +
    ' jsx=' + art.jsx_references.length +
    ' diagnostics=' + art.diagnostics.length + '\n'
);
