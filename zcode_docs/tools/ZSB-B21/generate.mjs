#!/usr/bin/env node
// ZSB-B21 — TypeScript/JavaScript module inventory generator.
//
// Reads the frozen read-only source base (a git commit SHA) via the shared
// object store of the current worktree (`git show <sha>:<path>`), enumerates
// tracked web/** files with extensions .ts/.tsx/.js/.jsx, and records for each
// module: path, kind, byte size, sha256, and parser status (from a lightweight
// dependency-free tokenizer). Output is deterministic (sorted, stable keys, no
// timestamps, no absolute paths, no environment data).
//
// This script is self-locating: it computes its own worktree root from
// import.meta.url, so it does not depend on the current working directory.

import { execFileSync } from 'node:child_process';
import { createHash } from 'node:crypto';
import { mkdirSync, writeFileSync } from 'node:fs';
import path from 'node:path';
import { fileURLToPath } from 'node:url';

const SOURCE_BASE = 'f6f51dc66ed19dd08b32d64231741a7752e895d3';
const WEB_ROOT = 'web';
const EXT_KIND = { '.ts': 'ts', '.tsx': 'tsx', '.js': 'js', '.jsx': 'jsx' };
const EXTENSIONS = Object.keys(EXT_KIND);

// Worktree root = 3 levels above this file (.../zcode_docs/tools/ZSB-B21).
const HERE = path.dirname(fileURLToPath(import.meta.url));
const REPO_ROOT = path.resolve(HERE, '../../..');

function git(args) {
  return execFileSync('git', args, { cwd: REPO_ROOT, maxBuffer: 64 * 1024 * 1024 });
}

function gitText(args) {
  return git(args).toString('utf8');
}

// Enumerate tracked files under web/ at the frozen base, keep only ts/tsx/js/jsx.
function listModules() {
  const out = gitText(['ls-tree', '-r', '--name-only', `${SOURCE_BASE}`, '--', `${WEB_ROOT}/`]);
  return out
    .split('\n')
    .map((l) => l.trim())
    .filter(Boolean)
    .filter((p) => EXTENSIONS.includes(path.extname(p)))
    .sort();
}

// Lightweight, dependency-free tokenizer pass used only to assert a file is
// processable (parser status). It masks comments / string / template / regex
// literals (preserving newlines) and never throws on well-formed input; it
// returns {ok:false} only if decoding or structural scanning fails.
function maskScan(buf) {
  let src;
  try {
    src = buf.toString('utf8');
  } catch (e) {
    return { ok: false, reason: `utf8_decode_failed: ${e.message}` };
  }
  // Detect invalid UTF-8 sequences (toString replaces them with U+FFFD; a
  // byte-wise check is more exact).
  if (!buf.equals(Buffer.from(src, 'utf8'))) {
    return { ok: false, reason: 'invalid_utf8_sequence' };
  }
  const n = src.length;
  let prevSig = '';
  let i = 0;
  while (i < n) {
    const c = src[i];
    const d = src[i + 1];
    if (c === '/' && d === '/') {
      while (i < n && src[i] !== '\n') i++;
      continue;
    }
    if (c === '/' && d === '*') {
      i += 2;
      while (i < n && !(src[i] === '*' && src[i + 1] === '/')) i++;
      i += 2;
      continue;
    }
    if (c === '"' || c === "'") {
      const q = c;
      i++;
      while (i < n && src[i] !== q) {
        if (src[i] === '\\') { i += 2; continue; }
        if (src[i] === '\n') return { ok: false, reason: 'unterminated_string_literal' };
        i++;
      }
      if (i >= n) return { ok: false, reason: 'unterminated_string_literal' };
      i++;
      prevSig = ')';
      continue;
    }
    if (c === '`') {
      i++;
      while (i < n && src[i] !== '`') {
        if (src[i] === '\\') { i += 2; continue; }
        if (src[i] === '$' && src[i + 1] === '{') {
          i += 2;
          let depth = 1;
          while (i < n && depth > 0) {
            if (src[i] === '{') depth++;
            else if (src[i] === '}') depth--;
            if (src[i] === '\n') { /* keep newlines */ }
            i++;
          }
          continue;
        }
        i++;
      }
      if (i >= n) return { ok: false, reason: 'unterminated_template_literal' };
      i++;
      prevSig = ')';
      continue;
    }
    if (c === '/' && isRegexPreceding(prevSig)) {
      i++;
      let inClass = false;
      while (i < n) {
        const ch = src[i];
        if (ch === '\\') { i += 2; continue; }
        if (ch === '[') inClass = true;
        else if (ch === ']') inClass = false;
        else if (ch === '/' && !inClass) break;
        else if (ch === '\n') return { ok: false, reason: 'unterminated_regex_literal' };
        i++;
      }
      if (i >= n) return { ok: false, reason: 'unterminated_regex_literal' };
      i++;
      while (i < n && /[A-Za-z]/.test(src[i])) i++;
      prevSig = '/';
      continue;
    }
    if (c !== ' ' && c !== '\t' && c !== '\r' && c !== '\n') prevSig = c;
    i++;
  }
  return { ok: true };
}

// Conservative regex-literal detection: a `/` is treated as a regex start only
// when the previous significant token is unambiguously an operator/punctuation
// that cannot follow a value. JSX-heavy code makes the inverse (blacklist)
// approach unsafe, so a tight whitelist is used. The frozen source base for
// this task contains no regex literals; this guard exists only so a stray `/`
// cannot trigger a false unterminated-regex failure on .tsx files.
const REGEX_PREV_SET = new Set([
  '', '(', ',', '=', ':', ';', '!', '?', '&', '|', '+', '-', '*', '%', '^', '~', '[',
]);
function isRegexPreceding(prev) {
  return REGEX_PREV_SET.has(prev);
}

function build() {
  const modules = listModules();
  const entries = [];
  const parseFailures = [];
  const counts = { total: modules.length, ts: 0, tsx: 0, js: 0, jsx: 0, parsed: 0, failed: 0 };
  for (const p of modules) {
    const buf = git(['show', `${SOURCE_BASE}:${p}`]);
    const ext = path.extname(p);
    const kind = EXT_KIND[ext];
    counts[kind] += 1;
    const sha256 = createHash('sha256').update(buf).digest('hex');
    const scan = maskScan(buf);
    let parserStatus;
    if (scan.ok) {
      parserStatus = 'parsed';
      counts.parsed += 1;
    } else {
      parserStatus = 'failed';
      counts.failed += 1;
      parseFailures.push({ path: p, reason: scan.reason });
    }
    entries.push({
      path: p,
      kind,
      bytes: buf.length,
      sha256,
      parser_status: parserStatus,
    });
  }
  const manifest = {
    task: 'ZSB-B21',
    kind: 'typescript-javascript-module-inventory',
    source_base: SOURCE_BASE,
    input_scope: 'tracked web/** files with extensions .ts/.tsx/.js/.jsx (git ls-tree at source_base)',
    parser: {
      name: 'lightweight-tokenizer-mask',
      runtime: 'node dependency-free',
      scope: 'comment/string/template/regex masking for processability assertion only',
      statement_parsing: 'none (file-level inventory)',
    },
    counts,
    modules: entries,
    parse_failures: parseFailures,
  };
  return manifest;
}

function renderMarkdown(manifest) {
  const c = manifest.counts;
  const lines = [];
  lines.push(`# ZSB-B21 — TypeScript/JavaScript module inventory`);
  lines.push('');
  lines.push(`- Task ID: \`ZSB-B21\``);
  lines.push(`- Kind: ${manifest.kind}`);
  lines.push(`- Source base (read-only): \`${manifest.source_base}\``);
  lines.push(`- Input scope: ${manifest.input_scope}`);
  lines.push(`- Parser: ${manifest.parser.name} (${manifest.parser.runtime}); scope: ${manifest.parser.scope}`);
  lines.push('');
  lines.push(`## Counts`);
  lines.push('');
  lines.push(`| total | ts | tsx | js | jsx | parsed | failed |`);
  lines.push(`|-------|----|----|----|----|--------|--------|`);
  lines.push(`| ${c.total} | ${c.ts} | ${c.tsx} | ${c.js} | ${c.jsx} | ${c.parsed} | ${c.failed} |`);
  lines.push('');
  lines.push(`## Modules (${c.total})`);
  lines.push('');
  lines.push(`| path | kind | bytes | sha256 | parser_status |`);
  lines.push(`|------|------|-------|--------|---------------|`);
  for (const m of manifest.modules) {
    lines.push(`| \`${m.path}\` | ${m.kind} | ${m.bytes} | \`${m.sha256}\` | ${m.parser_status} |`);
  }
  lines.push('');
  lines.push(`## Parse failures`);
  lines.push('');
  if (manifest.parse_failures.length === 0) {
    lines.push(`_(none — all ${c.total} modules parsed.)_`);
  } else {
    lines.push(`| path | reason |`);
    lines.push(`|------|--------|`);
    for (const f of manifest.parse_failures) {
      lines.push(`| \`${f.path}\` | ${f.reason} |`);
    }
  }
  lines.push('');
  return lines.join('\n');
}

function main() {
  const manifest = build();
  const outDir = path.join(REPO_ROOT, 'zcode_docs', 'artifacts', 'ZSB-B21');
  mkdirSync(outDir, { recursive: true });
  const jsonPath = path.join(outDir, 'module_inventory.json');
  const mdPath = path.join(outDir, 'module_inventory.md');
  writeFileSync(jsonPath, JSON.stringify(manifest, null, 2) + '\n');
  writeFileSync(mdPath, renderMarkdown(manifest));
  console.log(`ZSB-B21 wrote ${path.relative(REPO_ROOT, jsonPath)} and ${path.relative(REPO_ROOT, mdPath)}`);
  console.log(`counts: ${JSON.stringify(manifest.counts)}`);
}

main();
