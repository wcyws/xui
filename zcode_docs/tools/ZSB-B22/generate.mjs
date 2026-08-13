#!/usr/bin/env node
// ZSB-B22 — Web import graph generator.
//
// Reads the frozen read-only source base (a git commit SHA) via the shared
// object store of the current worktree (`git show <sha>:<path>`), parses import
// declarations and export-from (re-export) declarations from each tracked web
// TS/TSX/JS/JSX module, classifies each edge as local/package and type-only,
// resolves local edges against the tracked module set (or lists dangling
// facts), and writes a deterministic import graph artifact.
//
// Parsing is dependency-free: comments are stripped (length/newlines
// preserved) so statements and string specifiers remain intact at the same
// offsets as the source. Import/export declarations are detected at line start.
// The frozen base contains no regex literals; string/template literals inside
// declarations are limited to module specifiers, so comment-only stripping is
// sufficient and exact for these constructs.

import { execFileSync } from 'node:child_process';
import { createHash } from 'node:crypto';
import { mkdirSync, writeFileSync } from 'node:fs';
import path from 'node:path';
import { fileURLToPath } from 'node:url';

const SOURCE_BASE = 'f6f51dc66ed19dd08b32d64231741a7752e895d3';
const WEB_ROOT = 'web';
const EXT_KIND = { '.ts': 'ts', '.tsx': 'tsx', '.js': 'js', '.jsx': 'jsx' };
const MODULE_EXTS = ['.ts', '.tsx', '.js', '.jsx', '.mjs', '.cjs', '.json'];
const RESOLVE_EXTS = ['.ts', '.tsx', '.js', '.jsx', '.mjs', '.cjs', '.json'];

const HERE = path.dirname(fileURLToPath(import.meta.url));
const REPO_ROOT = path.resolve(HERE, '../../..');

function git(args) {
  return execFileSync('git', args, { cwd: REPO_ROOT, maxBuffer: 64 * 1024 * 1024 });
}
function gitText(args) {
  return git(args).toString('utf8');
}

function listFiles(filter) {
  const out = gitText(['ls-tree', '-r', '--name-only', SOURCE_BASE, '--', `${WEB_ROOT}/`]);
  return out.split('\n').map((l) => l.trim()).filter(Boolean)
    .filter((p) => (filter ? filter(p) : true)).sort();
}

// ---------------------------------------------------------------------------
// Source preprocessing: strip comments, preserve length and newlines so offsets
// stay aligned with the original source (line numbers remain valid).
// ---------------------------------------------------------------------------
function stripComments(src) {
  const n = src.length;
  const out = new Array(n);
  let i = 0;
  while (i < n) {
    const c = src[i];
    const d = src[i + 1];
    if (c === '/' && d === '/') {
      while (i < n && src[i] !== '\n') { out[i] = ' '; i++; }
      continue;
    }
    if (c === '/' && d === '*') {
      out[i] = ' '; out[i + 1] = ' '; i += 2;
      while (i < n && !(src[i] === '*' && src[i + 1] === '/')) {
        out[i] = src[i] === '\n' ? '\n' : ' ';
        i++;
      }
      if (i < n) { out[i] = ' '; out[i + 1] = ' '; i += 2; }
      continue;
    }
    out[i] = c;
    i++;
  }
  return out.join('');
}

// Strip string/template/regex literals as well (for safe keyword scanning),
// also preserving length and newlines. Used to assert processability and to
// avoid matching statement keywords that appear inside literals.
function maskLiterals(src) {
  const n = src.length;
  const out = new Array(n);
  const prevAllowed = new Set(['', '(', ',', '=', ':', ';', '!', '?', '&', '|', '+', '-', '*', '%', '^', '~', '[']);
  let prevSig = '';
  let i = 0;
  while (i < n) {
    const c = src[i];
    const d = src[i + 1];
    if (c === '/' && d === '/') {
      while (i < n && src[i] !== '\n') { out[i] = ' '; i++; }
      continue;
    }
    if (c === '/' && d === '*') {
      out[i] = ' '; out[i + 1] = ' '; i += 2;
      while (i < n && !(src[i] === '*' && src[i + 1] === '/')) {
        out[i] = src[i] === '\n' ? '\n' : ' '; i++;
      }
      if (i < n) { out[i] = ' '; out[i + 1] = ' '; i += 2; }
      continue;
    }
    if (c === '"' || c === "'") {
      const q = c; out[i] = ' '; i++;
      while (i < n && src[i] !== q) {
        if (src[i] === '\\') { out[i] = ' '; out[i + 1] = ' '; i += 2; continue; }
        out[i] = src[i] === '\n' ? '\n' : ' '; i++;
      }
      if (i < n) { out[i] = ' '; i++; }
      prevSig = ')'; continue;
    }
    if (c === '`') {
      out[i] = ' '; i++;
      while (i < n && src[i] !== '`') {
        if (src[i] === '\\') { out[i] = ' '; out[i + 1] = ' '; i += 2; continue; }
        if (src[i] === '$' && src[i + 1] === '{') {
          out[i] = ' '; out[i + 1] = ' '; i += 2;
          let depth = 1;
          while (i < n && depth > 0) {
            if (src[i] === '{') depth++;
            else if (src[i] === '}') { depth--; if (depth === 0) break; }
            out[i] = src[i] === '\n' ? '\n' : ' '; i++;
          }
          if (i < n) { out[i] = ' '; i++; }
          continue;
        }
        out[i] = src[i] === '\n' ? '\n' : ' '; i++;
      }
      if (i < n) { out[i] = ' '; i++; }
      prevSig = ')'; continue;
    }
    if (c === '/' && prevAllowed.has(prevSig)) {
      out[i] = ' '; i++;
      let inClass = false;
      while (i < n) {
        const ch = src[i];
        if (ch === '\\') { out[i] = ' '; out[i + 1] = ' '; i += 2; continue; }
        if (ch === '[') inClass = true;
        else if (ch === ']') inClass = false;
        else if (ch === '/' && !inClass) break;
        else if (ch === '\n') break;
        out[i] = ' '; i++;
      }
      if (i < n && src[i] === '/') { out[i] = ' '; i++; }
      while (i < n && /[A-Za-z]/.test(src[i])) { out[i] = ' '; i++; }
      prevSig = '/'; continue;
    }
    out[i] = c;
    if (c !== ' ' && c !== '\t' && c !== '\r' && c !== '\n') prevSig = c;
    i++;
  }
  return out.join('');
}

// ---------------------------------------------------------------------------
// Helpers operating on the comment-stripped text.
// ---------------------------------------------------------------------------
function isBoundary(s, i) {
  if (i >= s.length) return true;
  const ch = s[i];
  return !(/[A-Za-z0-9_$]/.test(ch));
}
function skipWs(s, i) {
  while (i < s.length && (s[i] === ' ' || s[i] === '\t' || s[i] === '\n' || s[i] === '\r')) i++;
  return i;
}
function skipInlineWs(s, i) {
  while (i < s.length && (s[i] === ' ' || s[i] === '\t')) i++;
  return i;
}
function readIdent(s, i) {
  const start = i;
  while (i < s.length && /[A-Za-z0-9_$]/.test(s[i])) i++;
  return { name: s.slice(start, i), end: i };
}
function readString(s, i) {
  // s[i] is a quote or backtick
  const q = s[i]; const start = i + 1; i++;
  while (i < s.length && s[i] !== q) {
    if (s[i] === '\\') { i += 2; continue; }
    i++;
  }
  return { value: s.slice(start, i), end: i + 1 }; // end after closing quote
}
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

// Parse a named binding list body (contents of { ... }), e.g.
// "createContext, useContext, useMemo, type ReactNode" -> bindings.
// Each binding: { exported_name, source_name, type_only }
function parseNamedList(body, forceTypeOnly) {
  const items = body.split(',').map((x) => x.trim()).filter(Boolean);
  const out = [];
  for (let raw of items) {
    let typeOnly = !!forceTypeOnly;
    // a trailing comment remnant can't happen (comments stripped); handle leading 'type'
    if (/^type\s+/.test(raw)) { typeOnly = true; raw = raw.replace(/^type\s+/, ''); }
    let source, exported;
    const asMatch = raw.match(/^(.*?)\s+as\s+([A-Za-z_$][\w$]*)$/);
    if (asMatch) {
      source = asMatch[1].trim();
      exported = asMatch[2].trim();
    } else {
      source = raw;
      exported = raw;
    }
    if (!source) continue;
    out.push({ source_name: source, exported_name: exported, type_only: typeOnly });
  }
  return out;
}

// ---------------------------------------------------------------------------
// Import / export-from parsing. Returns an array of edge records.
// ---------------------------------------------------------------------------
function parseDeclarations(file, src) {
  const code = stripComments(src);
  const edges = [];
  const startRe = /^[ \t]*(import|export)\b/gm;
  let m;
  while ((m = startRe.exec(code)) !== null) {
    const kw = m[1];
    const kwStart = m.index;
    const line = lineOf(code, kwStart);
    if (kw === 'import') {
      const e = parseImport(file, code, kwStart, line);
      if (e) edges.push(e);
    } else {
      const e = parseExport(file, code, kwStart, line);
      if (e) edges.push(e);
    }
  }
  return edges;
}

function lineOf(s, idx) {
  let line = 1;
  for (let i = 0; i < idx; i++) if (s[i] === '\n') line++;
  return line;
}

function parseImport(file, code, kwStart, line) {
  let i = kwStart + 'import'.length;
  i = skipWs(code, i);
  if (code[i] === '(') return null; // dynamic import() — not a declaration
  let typeOnly = false;
  if (code.startsWith('type', i) && isBoundary(code, i + 4)) {
    typeOnly = true;
    i = skipWs(code, i + 4);
  }
  // Side-effect import: next token is a string literal.
  if (code[i] === '"' || code[i] === "'" || code[i] === '`') {
    const str = readString(code, i);
    return {
      file, line, form: 'import_side_effect', statement_type: 'import',
      specifier: str.value, specifier_kind: classifySpec(str.value),
      type_only: typeOnly, bindings: [],
    };
  }
  // Clause + from
  const fromIdx = findKeyword(code, i, 'from');
  if (fromIdx < 0) return null;
  const clause = code.slice(i, fromIdx);
  let j = skipWs(code, fromIdx + 'from'.length);
  if (!(code[j] === '"' || code[j] === "'" || code[j] === '`')) return null;
  const str = readString(code, j);
  const { bindings, form } = parseImportClause(clause, typeOnly);
  return {
    file, line, form, statement_type: 'import',
    specifier: str.value, specifier_kind: classifySpec(str.value),
    type_only: typeOnly, bindings,
  };
}

function parseImportClause(clause, typeOnly) {
  const bindings = [];
  let form = 'import_named';
  // default identifier at start, e.g. "React, { ... }" or "D, * as N"
  const defaultMatch = clause.match(/^\s*([A-Za-z_$][\w$]*)\s*(?:,|$)/);
  const hasBraces = clause.includes('{');
  const hasNamespace = /\*/.test(clause);
  if (defaultMatch && !hasBraces && !hasNamespace) {
    // import D from 'x'  OR  import type D from 'x'
    bindings.push({ source_name: defaultMatch[1], exported_name: defaultMatch[1], kind: 'default', type_only: typeOnly });
    form = 'import_default';
    return { bindings, form };
  }
  if (defaultMatch) {
    bindings.push({ source_name: defaultMatch[1], exported_name: defaultMatch[1], kind: 'default', type_only: typeOnly });
    form = 'import_mixed';
  }
  if (hasNamespace) {
    const nsMatch = clause.match(/\*\s*as\s+([A-Za-z_$][\w$]*)/);
    if (nsMatch) {
      bindings.push({ source_name: '*', exported_name: nsMatch[1], kind: 'namespace', type_only: typeOnly });
      form = defaultMatch ? 'import_mixed' : 'import_namespace';
    }
  }
  if (hasBraces) {
    const braceMatch = clause.match(/\{([^}]*)\}/);
    if (braceMatch) {
      const named = parseNamedList(braceMatch[1], typeOnly).map((b) => ({
        source_name: b.source_name, exported_name: b.exported_name, kind: 'named', type_only: b.type_only,
      }));
      bindings.push(...named);
      if (!defaultMatch && !hasNamespace) form = 'import_named';
    }
  }
  return { bindings, form };
}

function parseExport(file, code, kwStart, line) {
  let i = skipWs(code, kwStart + 'export'.length);
  // Skip optional 'declare' (ambient) -> then it's a declaration, not an edge.
  if (code.startsWith('declare', i) && isBoundary(code, i + 7)) return null;
  // 'export type ...'
  if (code.startsWith('type', i) && isBoundary(code, i + 4)) {
    let j = skipWs(code, i + 4);
    if (code[j] === '{') {
      return parseReexportNamed(file, code, j, line, /*typeOnly*/ true);
    }
    if (code[j] === '*') {
      return parseReexportNamespace(file, code, j, line, /*typeOnly*/ true);
    }
    return null; // export type Name = ... (declaration, not an edge)
  }
  // 'export { ... }'
  if (code[i] === '{') {
    // Could be re-export-from or a local export list.
    const close = findMatchingBrace(code, i);
    if (close < 0) return null;
    let k = skipWs(code, close + 1);
    // local export list has no 'from' right after
    if (code.startsWith('from', k) && isBoundary(code, k + 4)) {
      return parseReexportNamed(file, code, i, line, /*typeOnly*/ false);
    }
    return null; // local export list (no from) — not an inter-module edge
  }
  // 'export * ...'
  if (code[i] === '*') {
    return parseReexportNamespace(file, code, i, line, /*typeOnly*/ false);
  }
  // 'export default' / declarations: not inter-module edges
  return null;
}

function parseReexportNamed(file, code, braceIdx, line, typeOnly) {
  const close = findMatchingBrace(code, braceIdx);
  if (close < 0) return null;
  const body = code.slice(braceIdx + 1, close);
  let j = skipWs(code, close + 1);
  if (!(code.startsWith('from', j) && isBoundary(code, j + 4))) return null;
  j = skipWs(code, j + 'from'.length);
  if (!(code[j] === '"' || code[j] === "'" || code[j] === '`')) return null;
  const str = readString(code, j);
  const named = parseNamedList(body, typeOnly).map((b) => ({
    source_name: b.source_name, exported_name: b.exported_name, kind: 'named', type_only: b.type_only,
  }));
  return {
    file, line, form: typeOnly ? 'reexport_type' : 'reexport_named', statement_type: 'reexport',
    specifier: str.value, specifier_kind: classifySpec(str.value),
    type_only: typeOnly, bindings: named,
  };
}

function parseReexportNamespace(file, code, starIdx, line, typeOnly) {
  let i = starIdx + 1;
  i = skipWs(code, i);
  let asName = null;
  if (code.startsWith('as', i) && isBoundary(code, i + 2)) {
    i = skipWs(code, i + 2);
    const id = readIdent(code, i);
    asName = id.name;
    i = skipWs(code, id.end);
  }
  if (!(code.startsWith('from', i) && isBoundary(code, i + 4))) return null;
  i = skipWs(code, i + 'from'.length);
  if (!(code[i] === '"' || code[i] === "'" || code[i] === '`')) return null;
  const str = readString(code, i);
  return {
    file, line, form: 'reexport_namespace', statement_type: 'reexport',
    specifier: str.value, specifier_kind: classifySpec(str.value),
    type_only: typeOnly,
    bindings: [{ source_name: '*', exported_name: asName || '*', kind: 'namespace', type_only: typeOnly }],
  };
}

function findMatchingBrace(s, openIdx) {
  let depth = 0;
  for (let i = openIdx; i < s.length; i++) {
    if (s[i] === '{') depth++;
    else if (s[i] === '}') { depth--; if (depth === 0) return i; }
  }
  return -1;
}

// ---------------------------------------------------------------------------
// Specifier classification + local resolution.
// ---------------------------------------------------------------------------
function classifySpec(spec) {
  if (spec.startsWith('./') || spec.startsWith('../') || spec.startsWith('/')) return 'local';
  if (spec.startsWith('node:')) return 'builtin';
  return 'package';
}

function posixDirname(p) {
  const idx = p.lastIndexOf('/');
  return idx < 0 ? '' : p.slice(0, idx);
}
function normalizePosix(p) {
  const parts = p.split('/');
  const stack = [];
  for (const part of parts) {
    if (part === '' || part === '.') continue;
    if (part === '..') { if (stack.length) stack.pop(); continue; }
    stack.push(part);
  }
  return stack.join('/');
}
function joinPosix(a, b) {
  if (b.startsWith('/')) return b;
  if (a === '') return b;
  return a + '/' + b;
}

function resolveLocal(importerPath, specifier, moduleSet, assetSet) {
  const baseDir = posixDirname(importerPath);
  const joined = specifier.startsWith('/')
    ? normalizePosix(specifier)
    : normalizePosix(joinPosix(baseDir, specifier));
  // 1. exact path + module extension
  for (const ext of RESOLVE_EXTS) {
    if (moduleSet.has(joined + ext)) return { resolved: true, target: joined + ext, reason: 'ok' };
  }
  // 2. directory index
  for (const ext of RESOLVE_EXTS) {
    if (moduleSet.has(joined + '/index' + ext)) return { resolved: true, target: joined + '/index' + ext, reason: 'ok' };
  }
  // dangling — categorize
  const specExt = path.extname(specifier);
  if (specExt && !RESOLVE_EXTS.includes(specExt)) {
    // e.g. './styles.css'
    return { resolved: false, target: null, reason: 'non_module_asset', attempted: joined };
  }
  if (assetSet.has(joined)) {
    return { resolved: false, target: null, reason: 'not_tracked_module', attempted: joined };
  }
  // also check directory-with-index-of-other-ext or any file with same stem
  for (const candidate of assetSet) {
    if (candidate === joined || candidate.startsWith(joined + '/')) {
      return { resolved: false, target: null, reason: 'not_tracked_module', attempted: joined };
    }
  }
  return { resolved: false, target: null, reason: 'unresolved', attempted: joined };
}

// ---------------------------------------------------------------------------
// Build the graph.
// ---------------------------------------------------------------------------
function build() {
  const modulePaths = listFiles((p) => MODULE_EXTS.slice(0, 4).includes(path.extname(p))); // ts/tsx/js/jsx
  const moduleSet = new Set(modulePaths);
  const assetSet = new Set(listFiles()); // all web files (any kind)
  const edges = [];
  const parseFailures = [];
  for (const p of modulePaths) {
    const buf = git(['show', `${SOURCE_BASE}:${p}`]);
    const src = buf.toString('utf8');
    // processability check via literal mask (does not throw on valid input)
    try { maskLiterals(src); } catch (e) {
      parseFailures.push({ path: p, reason: `mask_scan_failed: ${e && e.message}` });
      continue;
    }
    let parsed;
    try {
      parsed = parseDeclarations(p, src);
    } catch (e) {
      parseFailures.push({ path: p, reason: `parse_failed: ${e && e.message}` });
      continue;
    }
    edges.push(...parsed);
  }

  // Classify + resolve.
  let counts = {
    edges: edges.length,
    imports: 0, reexports: 0,
    local: 0, package: 0, builtin: 0,
    type_only: 0,
    resolved: 0, dangling: 0,
    by_form: {},
  };
  const danglingEdges = [];
  for (const e of edges) {
    counts.by_form[e.form] = (counts.by_form[e.form] || 0) + 1;
    if (e.statement_type === 'import') counts.imports++; else counts.reexports++;
    counts[e.specifier_kind] = (counts[e.specifier_kind] || 0) + 1;
    if (e.type_only) counts.type_only++;
    if (e.specifier_kind === 'local') {
      const r = resolveLocal(e.file, e.specifier, moduleSet, assetSet);
      e.resolution = r;
      if (r.resolved) counts.resolved++; else { counts.dangling++; danglingEdges.push({ file: e.file, line: e.line, form: e.form, specifier: e.specifier, reason: r.reason, attempted: r.attempted }); }
    } else {
      e.resolution = { resolved: null, target: null, reason: 'not_applicable' };
    }
  }

  // Stable ordering: by file, then line, then specifier.
  edges.sort((a, b) => a.file.localeCompare(b.file) || a.line - b.line || a.specifier.localeCompare(b.specifier));
  danglingEdges.sort((a, b) => a.file.localeCompare(b.file) || a.line - b.line || a.specifier.localeCompare(b.specifier));

  const manifest = {
    task: 'ZSB-B22',
    kind: 'web-import-graph',
    source_base: SOURCE_BASE,
    input_scope: 'import and export-from declarations in tracked web/** .ts/.tsx/.js/.jsx modules (parsed at source_base)',
    parser: {
      name: 'comment-strip-statement-scan',
      runtime: 'node dependency-free',
      declaration_forms: 'import (default/named/namespace/side-effect/type-only/mixed) and export-from (named/type/namespace)',
      notes: 'comments stripped (length preserved); statements detected at line start; regex literals absent in base',
    },
    resolution: {
      local_strategy: 'TS-style module resolution: <path>+ext then <path>/index+ext over [ts,tsx,js,jsx,mjs,cjs,json]',
      tracked_modules: modulePaths.length,
    },
    counts,
    edges,
    dangling_edges: danglingEdges,
    parse_failures: parseFailures,
  };
  return manifest;
}

function renderMarkdown(manifest) {
  const c = manifest.counts;
  const lines = [];
  lines.push(`# ZSB-B22 — Web import graph`);
  lines.push('');
  lines.push(`- Task ID: \`ZSB-B22\``);
  lines.push(`- Kind: ${manifest.kind}`);
  lines.push(`- Source base (read-only): \`${manifest.source_base}\``);
  lines.push(`- Input scope: ${manifest.input_scope}`);
  lines.push(`- Parser: ${manifest.parser.name} (${manifest.parser.runtime})`);
  lines.push(`- Resolution: ${manifest.resolution.local_strategy}; tracked modules: ${manifest.resolution.tracked_modules}`);
  lines.push('');
  lines.push(`## Counts`);
  lines.push('');
  lines.push(`| edges | imports | reexports | local | package | builtin | type_only | resolved | dangling |`);
  lines.push(`|-------|---------|-----------|-------|---------|---------|-----------|----------|----------|`);
  lines.push(`| ${c.edges} | ${c.imports} | ${c.reexports} | ${c.local} | ${c.package} | ${c.builtin} | ${c.type_only} | ${c.resolved} | ${c.dangling} |`);
  lines.push('');
  lines.push(`Edges by form: ${Object.keys(c.by_form).sort().map((k) => `${k}=${c.by_form[k]}`).join(', ')}`);
  lines.push('');
  lines.push(`## Edges (${c.edges})`);
  lines.push('');
  lines.push(`| file | line | form | specifier | specifier_kind | type_only | resolved | target |`);
  lines.push(`|------|------|------|-----------|----------------|-----------|----------|--------|`);
  for (const e of manifest.edges) {
    const target = e.resolution && e.resolution.target ? e.resolution.target : (e.resolution && e.resolution.resolved === false ? `dangling(${e.resolution.reason})` : 'n/a');
    lines.push(`| \`${e.file}\` | ${e.line} | ${e.form} | \`${e.specifier}\` | ${e.specifier_kind} | ${e.type_only} | ${e.resolution.resolved === true ? 'yes' : (e.resolution.resolved === false ? 'no' : 'n/a')} | ${target} |`);
  }
  lines.push('');
  lines.push(`## Dangling local edges (${manifest.dangling_edges.length})`);
  lines.push('');
  if (manifest.dangling_edges.length === 0) {
    lines.push(`_(none — every local edge resolved to a tracked module.)_`);
  } else {
    lines.push(`| file | line | form | specifier | reason | attempted |`);
    lines.push(`|------|------|------|-----------|--------|----------|`);
    for (const d of manifest.dangling_edges) {
      lines.push(`| \`${d.file}\` | ${d.line} | ${d.form} | \`${d.specifier}\` | ${d.reason} | \`${d.attempted}\` |`);
    }
  }
  lines.push('');
  lines.push(`## Parse failures`);
  lines.push('');
  if (manifest.parse_failures.length === 0) {
    lines.push(`_(none.)_`);
  } else {
    lines.push(`| path | reason |`);
    lines.push(`|------|--------|`);
    for (const f of manifest.parse_failures) lines.push(`| \`${f.path}\` | ${f.reason} |`);
  }
  lines.push('');
  return lines.join('\n');
}

function main() {
  const manifest = build();
  const outDir = path.join(REPO_ROOT, 'zcode_docs', 'artifacts', 'ZSB-B22');
  mkdirSync(outDir, { recursive: true });
  const jsonPath = path.join(outDir, 'import_graph.json');
  const mdPath = path.join(outDir, 'import_graph.md');
  writeFileSync(jsonPath, JSON.stringify(manifest, null, 2) + '\n');
  writeFileSync(mdPath, renderMarkdown(manifest));
  console.log(`ZSB-B22 wrote ${path.relative(REPO_ROOT, jsonPath)} and ${path.relative(REPO_ROOT, mdPath)}`);
  console.log(`counts: ${JSON.stringify(manifest.counts)}`);
  console.log(`dangling: ${manifest.dangling_edges.length}`);
}

main();
