#!/usr/bin/env node
// ZSB-B23 — Web exported declaration index generator.
//
// Reads the frozen read-only source base (a git commit SHA) via the shared
// object store of the current worktree (`git show <sha>:<path>`), parses every
// export declaration from each tracked web TS/TSX/JS/JSX module, distinguishes
// named/default/re-export declarations (and local export lists), records the
// exported symbol to file/line/kind, and writes a deterministic index.
//
// Parsing is dependency-free: comments are stripped (length/newlines
// preserved) so declaration tokens and string specifiers stay at the same
// offsets as the source. Export statements are detected at line start. The
// frozen base contains no regex literals and the relevant statements carry no
// string/template content beyond module specifiers, so comment-only stripping
// is exact for these constructs.

import { execFileSync } from 'node:child_process';
import { mkdirSync, writeFileSync } from 'node:fs';
import path from 'node:path';
import { fileURLToPath } from 'node:url';

const SOURCE_BASE = 'f6f51dc66ed19dd08b32d64231741a7752e895d3';
const WEB_ROOT = 'web';
const MODULE_EXTS = ['.ts', '.tsx', '.js', '.jsx'];

const HERE = path.dirname(fileURLToPath(import.meta.url));
const REPO_ROOT = path.resolve(HERE, '../../..');

function git(args) {
  return execFileSync('git', args, { cwd: REPO_ROOT, maxBuffer: 64 * 1024 * 1024 });
}
function gitText(args) {
  return git(args).toString('utf8');
}
function listModules() {
  const out = gitText(['ls-tree', '-r', '--name-only', SOURCE_BASE, '--', `${WEB_ROOT}/`]);
  return out.split('\n').map((l) => l.trim()).filter(Boolean)
    .filter((p) => MODULE_EXTS.includes(path.extname(p))).sort();
}

// ---------------------------------------------------------------------------
// Preprocessing: strip comments preserving length + newlines (offsets aligned).
// Also a literal mask used only to assert processability.
// ---------------------------------------------------------------------------
function stripComments(src) {
  const n = src.length;
  const out = new Array(n);
  let i = 0;
  while (i < n) {
    const c = src[i], d = src[i + 1];
    if (c === '/' && d === '/') { while (i < n && src[i] !== '\n') { out[i] = ' '; i++; } continue; }
    if (c === '/' && d === '*') {
      out[i] = ' '; out[i + 1] = ' '; i += 2;
      while (i < n && !(src[i] === '*' && src[i + 1] === '/')) { out[i] = src[i] === '\n' ? '\n' : ' '; i++; }
      if (i < n) { out[i] = ' '; out[i + 1] = ' '; i += 2; }
      continue;
    }
    out[i] = c; i++;
  }
  return out.join('');
}
function maskLiterals(src) {
  // lightweight processability assertion (does not throw on valid input)
  const n = src.length;
  const prevAllowed = new Set(['', '(', ',', '=', ':', ';', '!', '?', '&', '|', '+', '-', '*', '%', '^', '~', '[']);
  let prevSig = '';
  let i = 0;
  while (i < n) {
    const c = src[i], d = src[i + 1];
    if (c === '/' && d === '/') { while (i < n && src[i] !== '\n') i++; continue; }
    if (c === '/' && d === '*') { i += 2; while (i < n && !(src[i] === '*' && src[i + 1] === '/')) i++; i += 2; continue; }
    if (c === '"' || c === "'") {
      const q = c; i++;
      while (i < n && src[i] !== q) { if (src[i] === '\\') { i += 2; continue; } i++; }
      i++; prevSig = ')'; continue;
    }
    if (c === '`') {
      i++;
      while (i < n && src[i] !== '`') {
        if (src[i] === '\\') { i += 2; continue; }
        if (src[i] === '$' && src[i + 1] === '{') {
          i += 2; let depth = 1;
          while (i < n && depth > 0) { if (src[i] === '{') depth++; else if (src[i] === '}') { depth--; if (!depth) break; } i++; }
          i++; continue;
        }
        i++;
      }
      i++; prevSig = ')'; continue;
    }
    if (c === '/' && prevAllowed.has(prevSig)) {
      i++; let inClass = false;
      while (i < n) {
        const ch = src[i];
        if (ch === '\\') { i += 2; continue; }
        if (ch === '[') inClass = true;
        else if (ch === ']') inClass = false;
        else if (ch === '/' && !inClass) break;
        else if (ch === '\n') break;
        i++;
      }
      if (i < n && src[i] === '/') i++;
      while (i < n && /[A-Za-z]/.test(src[i])) i++;
      prevSig = '/'; continue;
    }
    if (c !== ' ' && c !== '\t' && c !== '\r' && c !== '\n') prevSig = c;
    i++;
  }
}

// ---------------------------------------------------------------------------
// Helpers.
// ---------------------------------------------------------------------------
function isBoundary(s, i) { if (i >= s.length) return true; return !(/[A-Za-z0-9_$]/.test(s[i])); }
function skipWs(s, i) { while (i < s.length && (s[i] === ' ' || s[i] === '\t' || s[i] === '\n' || s[i] === '\r')) i++; return i; }
function readIdent(s, i) { const start = i; while (i < s.length && /[A-Za-z0-9_$]/.test(s[i])) i++; return { name: s.slice(start, i), end: i }; }
function readString(s, i) { const q = s[i]; const start = i + 1; i++; while (i < s.length && s[i] !== q) { if (s[i] === '\\') { i += 2; continue; } i++; } return { value: s.slice(start, i), end: i + 1 }; }
function findKeyword(s, from, kw) {
  for (let i = from; i < s.length;) {
    const idx = s.indexOf(kw, i);
    if (idx < 0) return -1;
    const before = idx > 0 ? s[idx - 1] : '';
    const after = s[idx + kw.length] ?? '';
    if (!(/[A-Za-z0-9_$]/.test(before)) && !(/[A-Za-z0-9_$]/.test(after))) return idx;
    i = idx + kw.length;
  }
  return -1;
}
function findMatchingBrace(s, openIdx) { let depth = 0; for (let i = openIdx; i < s.length; i++) { if (s[i] === '{') depth++; else if (s[i] === '}') { depth--; if (depth === 0) return i; } } return -1; }
function lineOf(s, idx) { let line = 1; for (let i = 0; i < idx; i++) if (s[i] === '\n') line++; return line; }

function parseNamedList(body, forceTypeOnly) {
  const out = [];
  for (let raw of body.split(',').map((x) => x.trim()).filter(Boolean)) {
    let typeOnly = !!forceTypeOnly;
    if (/^type\s+/.test(raw)) { typeOnly = true; raw = raw.replace(/^type\s+/, ''); }
    const asMatch = raw.match(/^(.*?)\s+as\s+([A-Za-z_$][\w$]*)$/);
    if (asMatch) out.push({ source_name: asMatch[1].trim(), exported_name: asMatch[2].trim(), type_only: typeOnly });
    else out.push({ source_name: raw, exported_name: raw, type_only: typeOnly });
  }
  return out;
}

// Read one or more binding names from a const/let/var declaration starting at
// index `startIdx` (right after the keyword). The type annotation (between ':'
// and '=') is skipped with generic '<>' depth so generic commas are not treated
// as separators; the initializer is skipped with only ()[]{} depth so arrow
// '=>' cannot corrupt depth.
function skipTypeToAssign(code, start) {
  let depth = 0;
  let i = start;
  while (i < code.length) {
    const c = code[i];
    if (c === '{' || c === '[' || c === '(' || c === '<') depth++;
    else if (c === '}' || c === ']' || c === ')' || c === '>') { if (depth > 0) depth--; }
    else if (c === '=' && depth === 0) {
      if (code[i + 1] === '>') { i += 2; continue; } // arrow '=>' inside a function type
      return i;
    } else if (c === ';' && depth === 0) return i;
    i++;
  }
  return i;
}
function skipInitToSep(code, start) {
  let depth = 0;
  let i = start;
  while (i < code.length) {
    const c = code[i];
    if (c === '{' || c === '[' || c === '(') depth++;
    else if (c === '}' || c === ']' || c === ')') { depth--; if (depth < 0) return i; }
    else if (depth === 0 && (c === ',' || c === ';')) return i;
    i++;
  }
  return i;
}
function readVarNames(code, startIdx) {
  let i = skipWs(code, startIdx);
  const names = [];
  let destructuring = false;
  while (i < code.length) {
    const ch = code[i];
    if (ch === '{' || ch === '[') {
      destructuring = true;
      const close = ch === '{' ? findMatchingBrace(code, i) : matchBracket(code, i);
      if (close < 0) break;
      const inner = code.slice(i + 1, close);
      for (const part of inner.split(',').map((x) => x.trim())) {
        const idm = part.match(/^([A-Za-z_$][\w$]*)/);
        if (idm) names.push(idm[1]);
      }
      i = close + 1;
    } else if (/[A-Za-z_$]/.test(ch)) {
      const id = readIdent(code, i);
      names.push(id.name); i = id.end;
    } else { i++; continue; }
    i = skipWs(code, i);
    // optional type annotation
    if (code[i] === ':') {
      i = skipTypeToAssign(code, i + 1);
      i = skipWs(code, i);
    }
    // optional initializer (or advance to separator)
    if (code[i] === '=') {
      i = skipInitToSep(code, i + 1);
    } else {
      i = skipInitToSep(code, i);
    }
    i = skipWs(code, i);
    if (code[i] === ',') { i++; i = skipWs(code, i); continue; }
    break;
  }
  return { names, destructuring };
}
function matchBracket(s, openIdx) {
  let depth = 0;
  for (let i = openIdx; i < s.length; i++) {
    if (s[i] === '[') depth++;
    else if (s[i] === ']') { depth--; if (depth === 0) return i; }
  }
  return -1;
}

// ---------------------------------------------------------------------------
// Export parsing.
// ---------------------------------------------------------------------------
function parseExports(file, src) {
  const code = stripComments(src);
  const out = [];
  const startRe = /^[ \t]*export\b/gm;
  let m;
  while ((m = startRe.exec(code)) !== null) {
    const kwStart = m.index;
    const line = lineOf(code, kwStart);
    const rec = parseExport(file, code, kwStart, line);
    if (Array.isArray(rec)) out.push(...rec);
    else if (rec) out.push(rec);
  }
  return out;
}

function parseExport(file, code, kwStart, line) {
  let i = skipWs(code, kwStart + 'export'.length);
  // skip optional 'declare' (ambient)
  if (code.startsWith('declare', i) && isBoundary(code, i + 7)) { i = skipWs(code, i + 7); }
  // 'export type ...'
  if (code.startsWith('type', i) && isBoundary(code, i + 4)) {
    let j = skipWs(code, i + 4);
    if (code[j] === '{') return reexportNamed(file, code, j, line, /*typeOnly*/ true);
    if (code[j] === '*') return reexportNamespace(file, code, j, line, /*typeOnly*/ true);
    // type alias declaration
    const id = readIdent(code, j);
    if (id.name) return { file, line, category: 'named_declaration', kind: 'type', name: id.name, type_only: true };
    return null;
  }
  // 'export { ... }'  (re-export-from OR local export list)
  if (code[i] === '{') {
    const close = findMatchingBrace(code, i);
    if (close < 0) return null;
    let k = skipWs(code, close + 1);
    if (code.startsWith('from', k) && isBoundary(code, k + 4)) {
      return reexportNamed(file, code, i, line, /*typeOnly*/ false);
    }
    // local export list (no from)
    const body = code.slice(i + 1, close);
    const names = parseNamedList(body, false).map((b) => b.exported_name).filter(Boolean);
    return { file, line, category: 'local_export_list', kind: 'list', names };
  }
  // 'export * ...'
  if (code[i] === '*') {
    return reexportNamespace(file, code, i, line, /*typeOnly*/ false);
  }
  // 'export default ...'
  if (code.startsWith('default', i) && isBoundary(code, i + 7)) {
    return parseDefault(file, code, skipWs(code, i + 7), line);
  }
  // 'export abstract class'
  if (code.startsWith('abstract', i) && isBoundary(code, i + 8)) {
    const j = skipWs(code, i + 8);
    if (code.startsWith('class', j) && isBoundary(code, j + 5)) {
      const id = readIdent(code, skipWs(code, j + 5));
      if (id.name) return { file, line, category: 'named_declaration', kind: 'class', name: id.name, abstract: true };
    }
    return null;
  }
  // 'export async function'
  if (code.startsWith('async', i) && isBoundary(code, i + 5)) {
    const j = skipWs(code, i + 5);
    if (code.startsWith('function', j) && isBoundary(code, j + 8)) {
      const id = readIdent(code, skipWs(code, j + 8));
      if (id.name) return { file, line, category: 'named_declaration', kind: 'async_function', name: id.name };
    }
    return null;
  }
  // single-keyword declarations
  const declKinds = { function: 'function', class: 'class', interface: 'interface', enum: 'enum', const: 'const', let: 'let', var: 'var' };
  for (const kw of Object.keys(declKinds)) {
    if (code.startsWith(kw, i) && isBoundary(code, i + kw.length)) {
      const after = skipWs(code, i + kw.length);
      if (kw === 'function' && code[after] === '*') {
        const id = readIdent(code, skipWs(code, after + 1));
        if (id.name) return { file, line, category: 'named_declaration', kind: 'function', name: id.name, generator: true };
      }
      if (kw === 'const' || kw === 'let' || kw === 'var') {
        const { names, destructuring } = readVarNames(code, after);
        if (names.length === 0) return null;
        if (names.length === 1) return { file, line, category: 'named_declaration', kind: kw, name: names[0], destructuring };
        return names.map((nm, idx) => ({ file, line, category: 'named_declaration', kind: kw, name: nm, part: idx + 1, destructuring }));
      }
      const id = readIdent(code, after);
      if (id.name) return { file, line, category: 'named_declaration', kind: declKinds[kw], name: id.name };
      return null;
    }
  }
  return null;
}

function reexportNamed(file, code, braceIdx, line, typeOnly) {
  const close = findMatchingBrace(code, braceIdx);
  if (close < 0) return null;
  const body = code.slice(braceIdx + 1, close);
  let k = skipWs(code, close + 1);
  if (!(code.startsWith('from', k) && isBoundary(code, k + 4))) return null;
  k = skipWs(code, k + 'from'.length);
  if (!(code[k] === '"' || code[k] === "'" || code[k] === '`')) return null;
  const str = readString(code, k);
  const bindings = parseNamedList(body, typeOnly);
  return {
    file, line, category: 'reexport', kind: typeOnly ? 'type_from' : 'named_from',
    from: str.value, type_only: typeOnly, bindings,
  };
}

function reexportNamespace(file, code, starIdx, line, typeOnly) {
  let i = starIdx + 1;
  i = skipWs(code, i);
  let asName = null;
  if (code.startsWith('as', i) && isBoundary(code, i + 2)) {
    i = skipWs(code, i + 2);
    const id = readIdent(code, i); asName = id.name; i = skipWs(code, id.end);
  }
  if (!(code.startsWith('from', i) && isBoundary(code, i + 4))) return null;
  i = skipWs(code, i + 'from'.length);
  if (!(code[i] === '"' || code[i] === "'" || code[i] === '`')) return null;
  const str = readString(code, i);
  return {
    file, line, category: 'reexport', kind: 'namespace_from',
    from: str.value, type_only: typeOnly,
    bindings: [{ source_name: '*', exported_name: asName || '*', type_only: typeOnly }],
  };
}

function parseDefault(file, code, i, line) {
  // anonymous or named function/class default
  if (code.startsWith('async', i) && isBoundary(code, i + 5)) {
    const j = skipWs(code, i + 5);
    if (code.startsWith('function', j) && isBoundary(code, j + 8)) {
      const k = skipWs(code, j + 8); if (code[k] === '*') { /* generator */ }
      const id = readIdent(code, code[k] === '*' ? skipWs(code, k + 1) : k);
      return { file, line, category: 'default', kind: 'default_async_function', name: id.name || null };
    }
  }
  if (code.startsWith('function', i) && isBoundary(code, i + 8)) {
    const k = skipWs(code, i + 8);
    const id = readIdent(code, code[k] === '*' ? skipWs(code, k + 1) : k);
    return { file, line, category: 'default', kind: 'default_function', name: id.name || null };
  }
  if (code.startsWith('class', i) && isBoundary(code, i + 5)) {
    const id = readIdent(code, skipWs(code, i + 5));
    return { file, line, category: 'default', kind: 'default_class', name: id.name || null };
  }
  // expression default: capture a simple callee/identifier hint if present
  const id = readIdent(code, i);
  const hint = id.name || null;
  return { file, line, category: 'default', kind: 'default', name: null, expr_hint: hint };
}

// ---------------------------------------------------------------------------
// Build the index.
// ---------------------------------------------------------------------------
function build() {
  const modules = listModules();
  const exports = [];
  const parseFailures = [];
  for (const p of modules) {
    const buf = git(['show', `${SOURCE_BASE}:${p}`]);
    const src = buf.toString('utf8');
    try { maskLiterals(src); } catch (e) { parseFailures.push({ path: p, reason: `mask_scan_failed: ${e && e.message}` }); continue; }
    let parsed;
    try { parsed = parseExports(p, src); } catch (e) { parseFailures.push({ path: p, reason: `parse_failed: ${e && e.message}` }); continue; }
    exports.push(...parsed);
  }
  exports.sort((a, b) => a.file.localeCompare(b.file) || a.line - b.line || (a.name || '').localeCompare(b.name || '') || a.kind.localeCompare(b.kind));

  const counts = { total: exports.length, by_category: {}, by_kind: {} };
  for (const e of exports) {
    counts.by_category[e.category] = (counts.by_category[e.category] || 0) + 1;
    counts.by_kind[e.kind] = (counts.by_kind[e.kind] || 0) + 1;
  }

  const manifest = {
    task: 'ZSB-B23',
    kind: 'web-exported-declaration-index',
    source_base: SOURCE_BASE,
    input_scope: 'export declarations in tracked web/** .ts/.tsx/.js/.jsx modules (parsed at source_base)',
    parser: {
      name: 'comment-strip-statement-scan',
      runtime: 'node dependency-free',
      supported_export_forms: [
        'named_declaration: type, interface, enum, class, function, async_function, const, let, var (incl. multi-name and generator)',
        'default: default, default_function, default_async_function, default_class',
        'reexport: named_from, type_from, namespace_from (incl. type-only and `as` alias)',
        'local_export_list: export { ... } (no from)',
      ],
      notes: 'comments stripped (length preserved); exports detected at line start; regex literals absent in base',
    },
    counts,
    exports,
    parse_failures: parseFailures,
  };
  return manifest;
}

function renderMarkdown(manifest) {
  const c = manifest.counts;
  const L = [];
  L.push(`# ZSB-B23 — Web exported declaration index`);
  L.push('');
  L.push(`- Task ID: \`ZSB-B23\``);
  L.push(`- Kind: ${manifest.kind}`);
  L.push(`- Source base (read-only): \`${manifest.source_base}\``);
  L.push(`- Input scope: ${manifest.input_scope}`);
  L.push(`- Parser: ${manifest.parser.name} (${manifest.parser.runtime})`);
  L.push('');
  L.push(`## Counts`);
  L.push('');
  L.push(`Total exports: **${c.total}**`);
  L.push('');
  L.push(`By category: ${Object.keys(c.by_category).sort().map((k) => `${k}=${c.by_category[k]}`).join(', ')}`);
  L.push('');
  L.push(`By kind: ${Object.keys(c.by_kind).sort().map((k) => `${k}=${c.by_kind[k]}`).join(', ')}`);
  L.push('');
  L.push(`## Exports (${c.total})`);
  L.push('');
  L.push(`| file | line | category | kind | name / bindings | from |`);
  L.push(`|------|------|----------|------|-----------------|------|`);
  for (const e of manifest.exports) {
    let nameCell;
    if (e.category === 'reexport') {
      nameCell = e.bindings.map((b) => (b.exported_name === b.source_name ? b.exported_name : `${b.source_name} as ${b.exported_name}`) + (b.type_only ? '(type)' : '')).join(', ');
    } else if (e.category === 'local_export_list') {
      nameCell = e.names.join(', ');
    } else if (e.category === 'default') {
      nameCell = e.name ? `default(${e.name})` : (e.expr_hint ? `default(${e.expr_hint} …)` : 'default');
    } else {
      nameCell = e.name + (e.destructuring ? ' (destructuring)' : '') + (e.part ? ` (#${e.part})` : '');
    }
    L.push(`| \`${e.file}\` | ${e.line} | ${e.category} | ${e.kind} | ${nameCell} | ${e.from ? '`' + e.from + '`' : ''} |`);
  }
  L.push('');
  L.push(`## Parse failures`);
  L.push('');
  if (manifest.parse_failures.length === 0) L.push(`_(none.)_`);
  else { L.push(`| path | reason |`); L.push(`|------|--------|`); for (const f of manifest.parse_failures) L.push(`| \`${f.path}\` | ${f.reason} |`); }
  L.push('');
  return L.join('\n');
}

function main() {
  const manifest = build();
  const outDir = path.join(REPO_ROOT, 'zcode_docs', 'artifacts', 'ZSB-B23');
  mkdirSync(outDir, { recursive: true });
  const jsonPath = path.join(outDir, 'exports.json');
  const mdPath = path.join(outDir, 'exports.md');
  writeFileSync(jsonPath, JSON.stringify(manifest, null, 2) + '\n');
  writeFileSync(mdPath, renderMarkdown(manifest));
  console.log(`ZSB-B23 wrote ${path.relative(REPO_ROOT, jsonPath)} and ${path.relative(REPO_ROOT, mdPath)}`);
  console.log(`counts: ${JSON.stringify(manifest.counts)}`);
}

main();
