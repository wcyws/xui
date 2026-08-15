#!/usr/bin/env node
/*
 * ZSB-E16 — CSS selector to literal class consumer cross-index.
 *
 * Cross-indexes CSS class selectors defined in the tracked `web/src` CSS
 * file(s) with literal class tokens consumed by `className` attributes in the
 * tracked `web/src` `.ts`/`.tsx` files, at a frozen read-only source base.
 *
 * Mechanical extraction model (documented EXACTLY; no guessing):
 *
 * CSS side (per tracked web/src *.css file):
 *   - comments and string literals are masked before scanning; selector text
 *     is recorded with whitespace runs collapsed to single spaces;
 *   - every rule prelude before `{` at top level or inside a grouping at-rule
 *     block (@media/@supports/@layer/@container/@scope/@document) is a
 *     selector list; each comma-separated selector contributes one record per
 *     `.class` occurrence found in it (compound selectors like `.a.b .c`
 *     contribute each class; functional pseudo arguments such as `:not(.x)`
 *     count too);
 *   - inside @keyframes the preludes are keyframe selectors (rule_kind
 *     'keyframes_selector'; recorded for completeness);
 *   - unterminated comment/string, brace-stack underflow or leftover braces
 *     are CSS parse failures -> exit 1, no artifact (stop condition).
 *
 * TS side (per tracked web/src *.ts|.tsx file):
 *   - FIRST, before any extraction, every .ts/.tsx input is syntax-checked
 *     with the REAL frozen TypeScript parser: `typescript` 5.6.3 — exactly the
 *     version pinned by `web/package-lock.json`
 *     (packages["node_modules/typescript"].version) at the source base
 *     commit. A `ts.Program` is built over the exact git-object-store texts
 *     through a custom CompilerHost (noResolve/noLib; nothing is read from
 *     disk) and queried with `program.getSyntacticDiagnostics(sourceFile)`
 *     per file. ANY syntactic diagnostic — e.g. the lexically balanced but
 *     syntactically invalid statement `const = ;` (TS1134 "Variable
 *     declaration expected.") — is a TS(X) parse failure -> exit 1, NO
 *     artifact written (stop condition `Stop on CSS/TSX parse failure`).
 *     The parser version is verified at load time; the run refuses any other
 *     version. The package is never committed (installed into scratch space
 *     outside the repository by run.sh / the proof scripts).
 *   - comments, string literals, template literals (with their `${...}`
 *     interpolation sub-expressions) and regex literals are masked (regex
 *     detection is conservative: a `/` starts a regex only after an
 *     operator/punctuation character, and a candidate regex that would span
 *     a newline is re-scanned as code, since regex literals cannot contain
 *     raw newlines);
 *   - an occurrence of the identifier `className` in significant code that
 *     is NOT preceded by `.` (property access) and IS followed by `=` is a
 *     className attribute site; occurrences not followed by `=` are recorded
 *     in `non_attribute_classname_identifiers` and not interpreted;
 *   - attribute value forms:
 *       "…" / '…'                         -> string_literal tokens
 *       {`…`}                             -> template literal: whitespace-
 *         separated static chunks that are delimited on the left by the
 *         template start or whitespace AND on the right by the template end
 *         or whitespace are template_static_token consumers; chunks glued to
 *         an interpolation edge are template_glued_fragments (facts, never
 *         matched, because an interpolation may continue the token);
 *       {…} other expression              -> value_form recorded factually
 *         (arrow_function / conditional_expression / other_expression /
 *         expression_string_literal);
 *   - RECOGNIZED simple conditional literal branches: inside any className
 *     value expression (recursively, including template interpolations), a
 *     string or template literal that is the ONLY token of a ternary
 *     consequent (`? lit :`), a ternary alternate (`: lit` up to the end of
 *     the enclosing expression / a same-depth `,;)]}`), or a logical right
 *     operand (`&& lit` / `|| lit` up to the same boundary) is recorded as a
 *     conditional_literal_branch consumer; empty-string branches are
 *     recorded as sites with zero tokens;
 *   - `${...}` interpolation expressions are dynamic_expressions facts;
 *   - unterminated comment/string/template/interpolation/regex is a TS(X)
 *     parse failure -> exit 1, no artifact (stop condition); this lexical
 *     fast-fail is IN ADDITION to (and never a substitute for) the real
 *     TypeScript parser syntax gate above.
 *
 * Matching is exact class-name string equality between a CSS class selector
 * occurrence and a literal token. Unmatched names appear ONLY in factual
 * separate lists (`unmatched_literal_tokens`,
 * `css_classes_without_literal_consumer`) and are NEVER labeled unused, dead
 * or erroneous.
 *
 * Provenance gate (mandatory, BEFORE any analysis or output):
 *   1. <source> is inside a git work tree;
 *   2. `git -C <source> rev-parse HEAD` == <source-commit> (resolved to a
 *      full sha via the same object database);
 *   3. `git -C <source> status --porcelain` is empty.
 *   Any failure -> exit 1, NO artifact written.
 *
 * Determinism: inputs are read from the git object store at the declared
 * commit (`git show <commit>:<path>`), all arrays sorted, object keys
 * deep-sorted, JSON indent 2 + trailing newline, repo-relative paths, source
 * commit + per-file and aggregate sha-256 hashes recorded. No timestamps,
 * host paths or environment-derived ordering.
 *
 * Dependencies: Node built-ins + read-only `git` + the frozen `typescript`
 * 5.6.3 parser package (loaded from an absolute path given as the optional
 * 4th CLI argument or the env ZSB_E16_TYPESCRIPT — a typescript package dir,
 * its lib/typescript.js file, or a node_modules root). The loaded version is
 * verified to equal the frozen pin or the run refuses to start. The package
 * is installed into scratch space outside the repository (see ts-parser.sh)
 * and is NEVER committed; no product dependency is added.
 *
 * Usage:
 *   node analyze.mjs <source-checkout> <source-commit> <out-dir> [typescript-path]
 */

import { execFileSync } from 'node:child_process';
import { createHash } from 'node:crypto';
import { mkdirSync, readFileSync, writeFileSync } from 'node:fs';
import { createRequire } from 'node:module';
import path from 'node:path';

const TASK_ID = 'ZSB-E16';
const INPUT_ROOT = 'web/src'; // repo-relative frozen input tree

// The frozen real TS/TSX parser: `typescript` 5.6.3, exactly as pinned by
// web/package-lock.json (packages["node_modules/typescript"].version,
// lockfileVersion 3) at the source base commit. The analyzer refuses to run
// with any other version, so the syntax gate and artifact metadata are
// deterministic. The package itself is never committed.
const FROZEN_TS_PARSER = Object.freeze({
  name: 'typescript',
  version: '5.6.3',
  pinned_by: 'web/package-lock.json packages["node_modules/typescript"].version at the source base commit',
});

// ---------------------------------------------------------------------------
// CLI + small helpers
// ---------------------------------------------------------------------------
const [sourceArg, commitArg, outDirArg, tsPathArg] = process.argv.slice(2);
function die(msg) {
  process.stderr.write(`${TASK_ID} ERROR: ${msg}\n`);
  process.exit(1);
}
if (!sourceArg || !commitArg || !outDirArg) {
  die(
    'usage: node analyze.mjs <source-checkout> <source-commit> <out-dir> [typescript-path]\n' +
      '  <source-checkout>  read-only frozen git checkout to analyze\n' +
      '  <source-commit>    declared commit SHA the checkout must be at\n' +
      '  <out-dir>          output directory (created; nothing else is written)\n' +
      '  [typescript-path]  frozen typescript parser (version pinned by\n' +
      '                     web/package-lock.json at the source base commit):\n' +
      '                     a typescript package dir, its lib/typescript.js\n' +
      '                     file, or a node_modules root. Env ZSB_E16_TYPESCRIPT\n' +
      '                     is honored when the argument is omitted'
  );
}
const SOURCE = path.resolve(sourceArg);
const OUT_DIR = path.resolve(outDirArg);
const TS_PATH = tsPathArg || process.env.ZSB_E16_TYPESCRIPT || '';

function gitText(args) {
  return execFileSync('git', ['-C', SOURCE].concat(args), {
    encoding: 'utf8',
    maxBuffer: 64 * 1024 * 1024,
  });
}
function gitBlob(relToRepo) {
  return execFileSync('git', ['-C', SOURCE, 'show', `${COMMIT}:${relToRepo}`], {
    maxBuffer: 64 * 1024 * 1024,
  });
}
const sha256 = (buf) => createHash('sha256').update(buf).digest('hex');

// ---------------------------------------------------------------------------
// PROVENANCE GATE (before any analysis; writes nothing on failure)
// ---------------------------------------------------------------------------
function provenanceGate() {
  let inside;
  try {
    inside = gitText(['rev-parse', '--is-inside-work-tree']).trim();
  } catch (e) {
    die(`provenance gate: not a git repository (-source ${SOURCE}): ${e.message}`);
  }
  if (inside !== 'true') {
    die('provenance gate: source is not inside a git work tree');
  }
  let declaredFull;
  try {
    declaredFull = gitText(['rev-parse', `${commitArg}^{commit}`]).trim();
  } catch (e) {
    die(`provenance gate: source-commit ${commitArg} is not a valid commit: ${e.message}`);
  }
  const head = gitText(['rev-parse', 'HEAD']).trim();
  if (head !== declaredFull) {
    die(`provenance gate: HEAD ${head} != declared ${declaredFull} (-source-commit ${commitArg})`);
  }
  let status;
  try {
    status = gitText(['status', '--porcelain']);
  } catch (e) {
    die(`provenance gate: git status failed: ${e.message}`);
  }
  if (status.trim() !== '') {
    die('provenance gate: working tree not clean (git status --porcelain not empty)');
  }
  return declaredFull;
}
const COMMIT = provenanceGate();

// ---------------------------------------------------------------------------
// frozen real TS/TSX parser: load the typescript package and verify it is
// EXACTLY the version pinned by the frozen web/package-lock.json.
// ---------------------------------------------------------------------------
const requireCjs = createRequire(import.meta.url);

function loadFrozenTsParser(spec) {
  const candidates = [];
  if (spec) {
    const p = path.resolve(spec);
    candidates.push(
      path.join(p, 'node_modules', 'typescript', 'lib', 'typescript.js'), // scratch prefix dir
      path.join(p, 'typescript', 'lib', 'typescript.js'), // node_modules root
      path.join(p, 'lib', 'typescript.js'), // typescript package dir
      path.join(p, 'typescript.js'),
      p // the lib file itself
    );
  }
  const tried = [];
  for (const file of candidates) {
    tried.push(file);
    let mod;
    try {
      mod = requireCjs(file);
    } catch {
      continue; // wrong shape or not present: try the next candidate
    }
    const okShape =
      mod &&
      mod.version &&
      typeof mod.createProgram === 'function' &&
      typeof mod.createSourceFile === 'function';
    if (okShape && mod.version === FROZEN_TS_PARSER.version) return mod;
    if (okShape) {
      die(
        `frozen TS parser: ${file} is typescript ${mod.version}, expected exactly ` +
          `${FROZEN_TS_PARSER.version} (${FROZEN_TS_PARSER.pinned_by})`
      );
    }
    die(`frozen TS parser: ${file} is not a usable typescript package`);
  }
  die(
    'frozen TS parser not provided/loadable. Pass the typescript package dir, ' +
      'its lib/typescript.js file, or a node_modules root as the 4th argument ' +
      '(or env ZSB_E16_TYPESCRIPT); it must be typescript ' +
      `${FROZEN_TS_PARSER.version} (${FROZEN_TS_PARSER.pinned_by}).` +
      (tried.length ? ` Tried: ${tried.join(', ')}` : '')
  );
}
const ts = loadFrozenTsParser(TS_PATH);

// ---------------------------------------------------------------------------
// frozen input enumeration + hashing (from the git object store at COMMIT)
// ---------------------------------------------------------------------------
function listInputs() {
  const out = gitText(['ls-tree', '-r', '--name-only', COMMIT, '--', `${INPUT_ROOT}/`]);
  return out
    .split('\n')
    .map((l) => l.trim())
    .filter(Boolean)
    .filter((p) => /\.(css|ts|tsx)$/.test(p))
    .sort();
}
function hashInputs(files) {
  const records = files.map((p) => ({ path: p, sha256: sha256(gitBlob(p)) }));
  const payload = records.map((r) => `${r.path}\n${r.sha256}\n`).join('');
  return { records, aggregate: sha256(Buffer.from(payload, 'utf8')) };
}

// ---------------------------------------------------------------------------
// REAL-parser TS/TSX syntax gate (runs FIRST, before CSS and before any TS
// extraction; on any syntactic diagnostic it exits 1 and writes NO artifact).
//
// A ts.Program is created over the exact git-object-store texts at COMMIT via
// a custom CompilerHost: noResolve + noLib, so nothing is resolved, nothing is
// read from disk, and no semantic (type) diagnostics are produced — the gate
// is purely SYNTACTIC validity, which is exactly the stop condition
// `Stop on CSS/TSX parse failure`. For example the lexically balanced but
// syntactically invalid statement `const = ;` yields TS1134 and is rejected.
// ---------------------------------------------------------------------------
function tsSyntaxGate(tsFilesAll) {
  const scriptKindOf = (p) => (p.endsWith('.tsx') ? ts.ScriptKind.TSX : ts.ScriptKind.TS);
  const texts = new Map();
  for (const p of tsFilesAll) {
    const buf = gitBlob(p);
    const text = buf.toString('utf8');
    if (!buf.equals(Buffer.from(text, 'utf8'))) die(`${p}: invalid UTF-8 (TSX parse failure)`);
    texts.set(p, text);
  }
  const compilerOptions = {
    noResolve: true,
    noLib: true,
    allowNonTsExtensions: true,
    target: ts.ScriptTarget.ESNext,
    jsx: ts.JsxEmit.Preserve,
  };
  const host = {
    getSourceFile: (fileName, languageVersion) =>
      texts.has(fileName)
        ? ts.createSourceFile(fileName, texts.get(fileName), languageVersion, false, scriptKindOf(fileName))
        : undefined,
    getDefaultLibFileName: () => 'lib.d.ts',
    writeFile: () => {},
    getCurrentDirectory: () => SOURCE,
    getCanonicalFileName: (f) => f,
    useCaseSensitiveFileNames: () => true,
    getNewLine: () => '\n',
    fileExists: (f) => texts.has(f),
    readFile: (f) => texts.get(f),
    directoryExists: () => true,
    getDirectories: () => [],
    readDirectory: () => [],
  };
  const program = ts.createProgram(tsFilesAll, compilerOptions, host);
  const failures = [];
  for (const p of tsFilesAll) {
    const sourceFile = program.getSourceFile(p);
    for (const d of program.getSyntacticDiagnostics(sourceFile)) {
      const pos = d.file
        ? d.file.getLineAndCharacterOfPosition(d.start ?? 0)
        : { line: 0, character: 0 };
      failures.push(
        `${p}:${pos.line + 1}:${pos.character + 1} - TS${d.code}: ` +
          `${ts.flattenDiagnosticMessageText(d.messageText, ' ')}`
      );
    }
  }
  if (failures.length > 0) {
    die(
      `TSX parse failure, stopping (no artifact written): frozen TypeScript ` +
        `${ts.version} parser reported ${failures.length} syntactic diagnostic(s):\n  ` +
        failures.slice(0, 20).join('\n  ') +
        (failures.length > 20 ? `\n  ... +${failures.length - 20} more` : '')
    );
  }
}

// ---------------------------------------------------------------------------
// shared text helpers
// ---------------------------------------------------------------------------
function buildLineStarts(text) {
  const starts = [];
  let acc = 0;
  for (const line of text.split('\n')) {
    starts.push(acc);
    acc += line.length + 1;
  }
  return starts;
}
function lineCol(starts, offset) {
  let lo = 0;
  let hi = starts.length - 1;
  while (lo < hi) {
    const mid = (lo + hi + 1) >> 1;
    if (starts[mid] <= offset) lo = mid;
    else hi = mid - 1;
  }
  return { line: lo + 1, column: offset - starts[lo] + 1 };
}
const isIdentChar = (c) => /[A-Za-z0-9_$]/.test(c);
const posCompare = (ka, kb) => {
  for (let i = 0; i < Math.max(ka.length, kb.length); i++) {
    const a = i < ka.length ? ka[i] : '';
    const b = i < kb.length ? kb[i] : '';
    if (typeof a === 'number' || typeof b === 'number') {
      const d = (a || 0) - (b || 0);
      if (d !== 0) return d;
      continue;
    }
    if (a < b) return -1;
    if (a > b) return 1;
  }
  return 0;
};

// ---------------------------------------------------------------------------
// CSS tokenizer: mask comments + strings; ALL other characters (including
// whitespace, which is selector-significant) become single-char code tokens.
// ---------------------------------------------------------------------------
function cssTokenize(text, file) {
  const toks = [];
  let i = 0;
  const n = text.length;
  while (i < n) {
    const c = text[i];
    if (c === '/' && text[i + 1] === '*') {
      const s = i;
      i += 2;
      while (i < n && !(text[i] === '*' && text[i + 1] === '/')) i++;
      if (i >= n) return { error: `${file}: unterminated CSS comment at offset ${s}` };
      i += 2;
      toks.push({ t: 'com', start: s, end: i });
      continue;
    }
    if (c === '"' || c === "'") {
      const s = i;
      const q = c;
      i++;
      while (i < n && text[i] !== q && text[i] !== '\n') {
        if (text[i] === '\\') i++;
        i++;
      }
      if (text[i] !== q) return { error: `${file}: unterminated CSS string at offset ${s}` };
      i++;
      toks.push({ t: 'str', start: s, end: i });
      continue;
    }
    toks.push({ t: 'code', ch: c, start: i, end: i + 1 });
    i++;
  }
  return { toks };
}

// Split a selector list (code tokens; strings/comments already absent) on
// top-level commas (parenthesized/bracketed groups are not split).
function splitSelectorList(codeToks) {
  const parts = [];
  let cur = [];
  let paren = 0;
  let bracket = 0;
  for (const tok of codeToks) {
    const c = tok.ch;
    if (c === '(') paren++;
    else if (c === ')') paren--;
    else if (c === '[') bracket++;
    else if (c === ']') bracket--;
    if (c === ',' && paren <= 0 && bracket <= 0) {
      parts.push(cur);
      cur = [];
    } else {
      cur.push(tok);
    }
  }
  parts.push(cur);
  return parts.filter((p) => p.length > 0);
}

// Extract `.class` occurrences from a selector's code tokens with exact
// positions. A class is `.` immediately followed by an identifier
// (`-?[A-Za-z_][A-Za-z0-9_-]*`); the leading `-` is allowed by CSS ident rules.
function extractClasses(selToks) {
  const out = [];
  for (let i = 0; i < selToks.length; i++) {
    const t = selToks[i];
    if (t.t !== 'code' || t.ch !== '.') continue;
    let j = i + 1;
    let name = '';
    while (
      j < selToks.length &&
      selToks[j].t === 'code' &&
      /[A-Za-z0-9_-]/.test(selToks[j].ch)
    ) {
      name += selToks[j].ch;
      j++;
    }
    if (!name || !/^-?[A-Za-z_]/.test(name)) continue;
    out.push({ name, start: selToks[i + 1].start });
    i = j - 1;
  }
  return out;
}

const GROUPING_AT = ['media', 'supports', 'layer', 'container', 'scope', 'document'];

function analyzeCss(text, file) {
  const { toks, error } = cssTokenize(text, file);
  if (error) return { error };
  const starts = buildLineStarts(text);

  const classDefs = [];
  const rules = [];
  const atStatements = [];
  const stack = []; // {kind:'style'|'keyframes'|'group'|'at_block', label}
  let buf = [];

  const normSel = (toks) =>
    toks.map((t) => t.ch).join('').replace(/\s+/g, ' ').trim();
  const firstNonWs = (toks) => toks.find((t) => !/\s/.test(t.ch)) || toks[0];

  for (const tok of toks) {
    if (tok.t !== 'code') continue;
    const c = tok.ch;
    if (c === '{') {
      const prelude = buf;
      buf = [];
      const pre = normSel(prelude);
      const ctx = stack[stack.length - 1];
      const inAt = stack
        .filter((s) => s.kind === 'group' || s.kind === 'at_block')
        .map((s) => s.label);
      if (ctx === undefined || ctx.kind === 'group') {
        if (pre.startsWith('@')) {
          const m = /^@([A-Za-z-]+)/.exec(pre);
          const name = m ? m[1].toLowerCase() : '';
          if (name === 'keyframes') stack.push({ kind: 'keyframes', label: pre });
          else if (GROUPING_AT.includes(name)) stack.push({ kind: 'group', label: pre });
          else stack.push({ kind: 'at_block', label: pre });
        } else {
          for (const sel of splitSelectorList(prelude)) {
            const selText = normSel(sel);
            const head = firstNonWs(sel);
            rules.push({
              file,
              line: lineCol(starts, head.start).line,
              selector: selText,
              rule_kind: 'style',
              in_at: inAt,
            });
            for (const cls of extractClasses(sel)) {
              const { line, column } = lineCol(starts, cls.start);
              classDefs.push({
                file,
                line,
                column,
                class: cls.name,
                selector: selText,
                rule_kind: 'style',
                in_at: inAt,
              });
            }
          }
          stack.push({ kind: 'style', label: pre });
        }
      } else if (ctx.kind === 'keyframes') {
        const head = firstNonWs(prelude);
        rules.push({
          file,
          line: lineCol(starts, head.start).line,
          selector: pre,
          rule_kind: 'keyframes_selector',
          in_at: inAt,
        });
        stack.push({ kind: 'style', label: pre });
      } else {
        // nested block inside a declaration context: not interpreted further
        stack.push({ kind: 'at_block', label: pre });
      }
      continue;
    }
    if (c === '}') {
      buf = [];
      if (stack.length === 0) {
        return { error: `${file}: CSS brace underflow (extra '}') at offset ${tok.start}` };
      }
      stack.pop();
      continue;
    }
    if (c === ';') {
      const pre = normSel(buf);
      const ctx = stack[stack.length - 1];
      if (pre.startsWith('@') && (ctx === undefined || ctx.kind === 'group')) {
        atStatements.push({
          file,
          line: lineCol(starts, firstNonWs(buf).start).line,
          statement: pre,
        });
      }
      buf = [];
      continue;
    }
    buf.push(tok);
  }
  if (stack.length !== 0) {
    return { error: `${file}: CSS brace stack not empty at EOF (${stack.length} open)` };
  }
  return { classDefs, rules, atStatements };
}

// ---------------------------------------------------------------------------
// JS/TS tokenizer: comments, strings, templates (nested interpolations),
// regex literals (conservative); everything else as single-char code tokens.
// ---------------------------------------------------------------------------
const REGEX_PREV_SET = new Set([
  '', '(', ',', '=', ':', ';', '!', '?', '&', '|', '+', '-', '*', '%', '^', '~', '[',
]);

function jsTokenize(text, file, base = 0) {
  // token shapes:
  //   {t:'code',ch,start,end}  single significant char
  //   {t:'ws',start,end}
  //   {t:'str'|'com'|'re',text,start,end}
  //   {t:'tpl',start,end,spans:[{kind:'static'|'interp',start,end,text}]}
  const toks = [];
  let i = 0;
  const n = text.length;
  let prevSig = '';

  while (i < n) {
    const c = text[i];
    if (c === ' ' || c === '\t' || c === '\r' || c === '\n') {
      const s = i;
      while (i < n && ' \t\r\n'.includes(text[i])) i++;
      toks.push({ t: 'ws', start: base + s, end: base + i });
      continue;
    }
    if (c === '/' && text[i + 1] === '/') {
      const s = i;
      while (i < n && text[i] !== '\n') i++;
      toks.push({ t: 'com', start: base + s, end: base + i });
      continue;
    }
    if (c === '/' && text[i + 1] === '*') {
      const s = i;
      i += 2;
      while (i < n && !(text[i] === '*' && text[i + 1] === '/')) i++;
      if (i >= n) return { error: `${file}: unterminated block comment at offset ${base + s}` };
      i += 2;
      toks.push({ t: 'com', start: base + s, end: base + i, text: text.slice(s, i) });
      continue;
    }
    if (c === '"' || c === "'") {
      const s = i;
      const q = c;
      i++;
      while (i < n && text[i] !== q && text[i] !== '\n') {
        if (text[i] === '\\') i++;
        i++;
      }
      if (text[i] !== q) {
        return { error: `${file}: unterminated string literal at offset ${base + s}` };
      }
      i++;
      toks.push({ t: 'str', start: base + s, end: base + i, text: text.slice(s + 1, i - 1) });
      prevSig = ')';
      continue;
    }
    if (c === '`') {
      const tplStart = i;
      i++;
      const spans = [];
      let statStart = i;
      let done = false;
      while (!done) {
        if (i >= n) {
          return { error: `${file}: unterminated template literal at offset ${base + tplStart}` };
        }
        const ch = text[i];
        if (ch === '\\') {
          i += 2;
          continue;
        }
        if (ch === '`') {
          spans.push({ kind: 'static', start: base + statStart, end: base + i, text: text.slice(statStart, i) });
          i++;
          done = true;
          continue;
        }
        if (ch === '$' && text[i + 1] === '{') {
          spans.push({ kind: 'static', start: base + statStart, end: base + i, text: text.slice(statStart, i) });
          const interpStart = i + 2;
          let depth = 1;
          i += 2;
          while (i < n && depth > 0) {
            const c2 = text[i];
            if (c2 === '{') depth++;
            else if (c2 === '}') depth--;
            else if (c2 === '"' || c2 === "'" || c2 === '`') {
              const q2 = c2;
              i++;
              while (i < n && text[i] !== q2) {
                if (text[i] === '\\') i++;
                i++;
              }
            } else if (c2 === '/' && text[i + 1] === '*') {
              i += 2;
              while (i < n && !(text[i] === '*' && text[i + 1] === '/')) i++;
            } else if (c2 === '/' && text[i + 1] === '/') {
              while (i < n && text[i] !== '\n') i++;
            }
            i++;
          }
          if (depth !== 0) {
            return { error: `${file}: unterminated template interpolation at offset ${base + interpStart}` };
          }
          spans.push({ kind: 'interp', start: base + interpStart, end: base + i - 1, text: text.slice(interpStart, i - 1) });
          statStart = i;
          continue;
        }
        i++;
      }
      toks.push({ t: 'tpl', start: base + tplStart, end: base + i, spans });
      prevSig = ')';
      continue;
    }
    if (c === '/' && REGEX_PREV_SET.has(prevSig)) {
      // candidate regex literal; if it would span a newline before closing,
      // it cannot be a regex (regex literals never contain raw newlines) —
      // re-scan the '/' as a plain code char instead.
      let j = i + 1;
      let inClass = false;
      let closed = false;
      while (j < n) {
        const ch = text[j];
        if (ch === '\n') break;
        if (ch === '\\') {
          j += 2;
          continue;
        }
        if (ch === '[') inClass = true;
        else if (ch === ']') inClass = false;
        else if (ch === '/' && !inClass) {
          closed = true;
          break;
        }
        j++;
      }
      if (closed) {
        const s = i;
        i = j + 1;
        while (i < n && /[A-Za-z]/.test(text[i])) i++;
        toks.push({ t: 're', start: base + s, end: base + i, text: text.slice(s, i) });
        prevSig = ')';
        continue;
      }
      // fall through: treat as division/code char
    }
    toks.push({ t: 'code', ch: c, start: base + i, end: base + i + 1 });
    prevSig = c;
    i++;
  }
  return { toks };
}

// ---------------------------------------------------------------------------
// className consumer extraction
// ---------------------------------------------------------------------------
function splitLiteralTokens(text) {
  // returns [{token, indexInText}] with exact offsets inside `text`
  const out = [];
  const re = /\S+/g;
  let m;
  while ((m = re.exec(text)) !== null) {
    out.push({ token: m[0], indexInText: m.index });
  }
  return out;
}

// Extract template-literal static tokens / glued fragments from one tpl token.
function processTemplate(tplTok, file, starts, acc, kindOverride, branch) {
  const spans = tplTok.spans;
  for (let s = 0; s < spans.length; s++) {
    const span = spans[s];
    if (span.kind === 'interp') {
      acc.dynamicExpressions.push({
        file,
        ...lineCol(starts, span.start),
        form: 'template_interpolation',
        expression: span.text.replace(/\s+/g, ' ').trim(),
      });
      continue;
    }
    const leftIsTemplateStart = s === 0;
    const rightIsTemplateEnd = s === spans.length - 1;
    for (const { token, indexInText } of splitLiteralTokens(span.text)) {
      const absStart = span.start + indexInText;
      const leftOk = leftIsTemplateStart || indexInText > 0;
      const rightOk = rightIsTemplateEnd || indexInText + token.length < span.text.length;
      if (leftOk && rightOk && !kindOverride) {
        acc.literalTokens.push({
          token,
          kind: 'template_static_token',
          file,
          ...lineCol(starts, absStart),
        });
      } else if (kindOverride) {
        // template literal used as a conditional branch: its bounded static
        // chunks are conditional_literal_branch tokens
        if (leftOk && rightOk) {
          acc.literalTokens.push({
            token,
            kind: kindOverride,
            file,
            ...(branch ? { branch } : {}),
            ...lineCol(starts, absStart),
          });
        } else {
          acc.gluedFragments.push({
            fragment: token,
            file,
            ...lineCol(starts, absStart),
            adjacency: leftOk ? 'prefix_of_interpolation' : 'suffix_of_interpolation',
          });
        }
      } else {
        acc.gluedFragments.push({
          fragment: token,
          file,
          ...lineCol(starts, absStart),
          adjacency: leftOk ? 'prefix_of_interpolation' : 'suffix_of_interpolation',
        });
      }
    }
  }
}

// Recognized simple conditional literal branches within a significant-token
// slice (ws/comments removed; literals kept atomic).
function findConditionalBranches(sig, file, starts, acc) {
  const codeIdx = [];
  sig.forEach((t, idx) => {
    if (t.t === 'code') codeIdx.push(idx);
  });

  const operandIsSingleLiteral = (from, toExclusive) => {
    if (from >= toExclusive) return false;
    const inner = sig.slice(from, toExclusive);
    return inner.length === 1 && (inner[0].t === 'str' || inner[0].t === 'tpl');
  };
  const operandEnd = (from) => {
    let depth = 0;
    for (let j = from; j < sig.length; j++) {
      const t = sig[j];
      if (t.t !== 'code') continue;
      if (t.ch === '(' || t.ch === '[' || t.ch === '{') depth++;
      else if (t.ch === ')' || t.ch === ']' || t.ch === '}') {
        if (depth === 0) return j;
        depth--;
      } else if (depth === 0 && (t.ch === ',' || t.ch === ';')) return j;
    }
    return sig.length;
  };

  const recordBranch = (litTok, branch) => {
    if (litTok.t === 'str') {
      for (const { token, indexInText } of splitLiteralTokens(litTok.text)) {
        acc.literalTokens.push({
          token,
          kind: 'conditional_literal_branch',
          file,
          branch,
          ...lineCol(starts, litTok.start + 1 + indexInText),
        });
      }
      acc.conditionalBranchSites.push({
        file,
        ...lineCol(starts, litTok.start),
        branch,
        literal_kind: 'string',
        literal_text: litTok.text,
        token_count: splitLiteralTokens(litTok.text).length,
      });
    } else {
      processTemplate(litTok, file, starts, acc, 'conditional_literal_branch', branch);
      acc.conditionalBranchSites.push({
        file,
        ...lineCol(starts, litTok.start),
        branch,
        literal_kind: 'template',
        literal_text: '<template literal>',
        token_count: null,
      });
    }
  };

  for (let k = 0; k < codeIdx.length; k++) {
    const idx = codeIdx[k];
    const tok = sig[idx];
    const nextCode = k + 1 < codeIdx.length ? sig[codeIdx[k + 1]] : null;

    if (tok.ch === '?') {
      if (nextCode && (nextCode.ch === '.' || nextCode.ch === '?')) continue; // ?. or ??
      let depth = 0;
      let colonIdx = -1;
      for (let j = idx + 1; j < sig.length; j++) {
        const t = sig[j];
        if (t.t !== 'code') continue;
        if (t.ch === '(' || t.ch === '[' || t.ch === '{') depth++;
        else if (t.ch === ')' || t.ch === ']' || t.ch === '}') {
          if (depth === 0) break;
          depth--;
        } else if (t.ch === ':' && depth === 0) {
          colonIdx = j;
          break;
        } else if (t.ch === ';' && depth === 0) break;
      }
      if (colonIdx === -1) continue;
      if (operandIsSingleLiteral(idx + 1, colonIdx)) {
        recordBranch(sig[idx + 1], 'ternary_consequent');
      }
      const altFrom = colonIdx + 1;
      if (operandIsSingleLiteral(altFrom, operandEnd(altFrom))) {
        recordBranch(sig[altFrom], 'ternary_alternate');
      }
      continue;
    }
    if (tok.ch === '&' && nextCode && nextCode.ch === '&') {
      const from = codeIdx[k + 1] + 1;
      if (operandIsSingleLiteral(from, operandEnd(from))) recordBranch(sig[from], 'logical_and_right');
      continue;
    }
    if (tok.ch === '|' && nextCode && nextCode.ch === '|') {
      const from = codeIdx[k + 1] + 1;
      if (operandIsSingleLiteral(from, operandEnd(from))) recordBranch(sig[from], 'logical_or_right');
      continue;
    }
  }
}

// Analyze the significant-token slice of a className value expression
// (recursive through template interpolations).
function analyzeExprSlice(sig, file, starts, acc, depth = 0) {
  if (sig.length === 0) return;
  if (depth > 16) return; // recursion guard (not reached by the frozen input)

  // value form (only recorded for the outermost expression of the attribute)
  let arrow = false;
  let d = 0;
  for (let j = 0; j < sig.length; j++) {
    const t = sig[j];
    if (t.t !== 'code') continue;
    if (t.ch === '(' || t.ch === '[' || t.ch === '{') d++;
    else if (t.ch === ')' || t.ch === ']' || t.ch === '}') d--;
    else if (
      t.ch === '=' &&
      d === 0 &&
      j + 1 < sig.length &&
      sig[j + 1].t === 'code' &&
      sig[j + 1].ch === '>'
    ) {
      arrow = true;
      break;
    }
  }
  let form;
  if (sig.length === 1 && sig[0].t === 'str') form = 'expression_string_literal';
  else if (sig.length === 1 && sig[0].t === 'tpl') form = 'template_literal';
  else if (arrow) form = 'arrow_function';
  else if (
    sig.some(
      (t, j) =>
        t.t === 'code' &&
        t.ch === '?' &&
        !(j + 1 < sig.length && sig[j + 1].t === 'code' && ['.', '?'].includes(sig[j + 1].ch))
    )
  )
    form = 'conditional_expression';
  else form = 'other_expression';
  if (acc.currentAttribute && depth === 0) acc.currentAttribute.value_form = form;

  for (const t of sig) {
    if (t.t !== 'tpl') continue;
    processTemplate(t, file, starts, acc);
    for (const span of t.spans) {
      if (span.kind !== 'interp') continue;
      const sub = jsTokenize(span.text, file, span.start);
      if (sub.error) {
        acc.parseError = sub.error;
        return;
      }
      analyzeExprSlice(
        sub.toks.filter((x) => x.t !== 'ws' && x.t !== 'com'),
        file,
        starts,
        acc,
        depth + 1
      );
      if (acc.parseError) return;
    }
  }
  findConditionalBranches(sig, file, starts, acc);
}

function analyzeTs(text, file) {
  const { toks, error } = jsTokenize(text, file);
  if (error) return { error };
  const starts = buildLineStarts(text);

  const acc = {
    attributes: [],
    literalTokens: [],
    dynamicExpressions: [],
    gluedFragments: [],
    conditionalBranchSites: [],
    nonAttributeIdentifiers: [],
    nonLiteralValues: [],
    currentAttribute: null,
    parseError: null,
  };

  // significant-char view for identifier search: non-code tokens -> spaces
  let sigText = '';
  const sigTok = [];
  for (const t of toks) {
    if (t.t === 'code') {
      sigText += t.ch;
      sigTok.push(t);
    } else {
      sigText += ' ';
      sigTok.push(t);
    }
  }
  const NAME = 'className';
  const re = new RegExp(NAME, 'g');
  let m;
  while ((m = re.exec(sigText)) !== null) {
    const before = m.index > 0 ? sigText[m.index - 1] : '';
    const after = m.index + NAME.length < sigText.length ? sigText[m.index + NAME.length] : '';
    if (isIdentChar(before) || before === '.' || isIdentChar(after)) continue;
    const attrStartTok = sigTok[m.index];

    let j = m.index + NAME.length;
    while (j < sigTok.length && (sigTok[j].t === 'ws' || sigTok[j].t === 'com')) j++;
    const eqTok = j < sigTok.length ? sigTok[j] : null;
    if (!eqTok || eqTok.t !== 'code' || eqTok.ch !== '=') {
      const nxt = eqTok ? (eqTok.t === 'code' ? `'${eqTok.ch}'` : `<${eqTok.t}>`) : '<EOF>';
      acc.nonAttributeIdentifiers.push({
        file,
        ...lineCol(starts, attrStartTok.start),
        next_significant: nxt,
      });
      continue;
    }
    j++;
    while (j < sigTok.length && (sigTok[j].t === 'ws' || sigTok[j].t === 'com')) j++;
    const valTok = j < sigTok.length ? sigTok[j] : null;

    const attr = {
      file,
      ...lineCol(starts, attrStartTok.start),
      value_form: null,
    };
    acc.attributes.push(attr);

    if (!valTok) {
      attr.value_form = 'missing_value';
      continue;
    }
    if (valTok.t === 'str') {
      attr.value_form = 'string_literal';
      for (const { token, indexInText } of splitLiteralTokens(valTok.text)) {
        acc.literalTokens.push({
          token,
          kind: 'string_literal',
          file,
          ...lineCol(starts, valTok.start + 1 + indexInText),
        });
      }
      continue;
    }
    if (valTok.t === 'code' && valTok.ch === '{') {
      // JSX expression container: collect tokens AFTER the opening '{' up to
      // the matching '}' (braces inside strings/templates are already atomic)
      const slice = [];
      let depth = 1;
      let closed = false;
      for (let k = j + 1; k < sigTok.length; k++) {
        const t = sigTok[k];
        if (t.t === 'code') {
          if (t.ch === '{') depth++;
          else if (t.ch === '}') {
            depth--;
            if (depth === 0) {
              closed = true;
              break;
            }
          }
        }
        slice.push(t);
      }
      if (!closed) {
        return {
          error: `${file}: unterminated className expression container at offset ${valTok.start}`,
        };
      }
      acc.currentAttribute = attr;
      analyzeExprSlice(
        slice.filter((t) => t.t !== 'ws' && t.t !== 'com'),
        file,
        starts,
        acc
      );
      acc.currentAttribute = null;
      if (acc.parseError) return { error: acc.parseError };
      continue;
    }
    // any other value form (identifier, call, template without braces, ...)
    attr.value_form = 'non_literal_value';
    acc.nonLiteralValues.push({
      file,
      ...lineCol(starts, valTok.start),
      form: 'non_literal_value',
      first_token_type: valTok.t,
    });
  }
  return acc;
}

// ---------------------------------------------------------------------------
// deep key sort + deterministic stringify
// ---------------------------------------------------------------------------
function deepSort(value) {
  if (Array.isArray(value)) return value.map(deepSort);
  if (value && typeof value === 'object') {
    const out = {};
    for (const key of Object.keys(value).sort()) out[key] = deepSort(value[key]);
    return out;
  }
  return value;
}
const dump = (obj) => JSON.stringify(deepSort(obj), null, 2) + '\n';

// ---------------------------------------------------------------------------
// main analysis
// ---------------------------------------------------------------------------
function main() {
  const files = listInputs();
  const cssFiles = files.filter((p) => p.endsWith('.css'));
  const tsFiles = files.filter((p) => p.endsWith('.ts'));
  const tsxFiles = files.filter((p) => p.endsWith('.tsx'));
  const { records, aggregate } = hashInputs(files);

  // ---- TS/TSX real-parser syntax gate (FIRST gate; any syntactic
  //      diagnostic on any input exits 1 with NO artifact written) ----
  tsSyntaxGate(tsFiles.concat(tsxFiles));

  // ---- CSS ----
  const cssClassDefs = [];
  const cssRules = [];
  const cssAtStatements = [];
  let cssParsed = 0;
  for (const p of cssFiles) {
    const buf = gitBlob(p);
    const text = buf.toString('utf8');
    if (!buf.equals(Buffer.from(text, 'utf8'))) die(`${p}: invalid UTF-8 (CSS parse failure)`);
    const r = analyzeCss(text, p);
    if (r.error) die(`CSS parse failure, stopping (no artifact written): ${r.error}`);
    cssParsed++;
    cssClassDefs.push(...r.classDefs);
    cssRules.push(...r.rules);
    cssAtStatements.push(...r.atStatements);
  }

  // ---- TS/TSX ----
  const attributes = [];
  const literalTokens = [];
  const dynamicExpressions = [];
  const gluedFragments = [];
  const conditionalBranchSites = [];
  const nonAttributeIdentifiers = [];
  const nonLiteralValues = [];
  let tsParsed = 0;
  for (const p of tsFiles.concat(tsxFiles)) {
    const buf = gitBlob(p);
    const text = buf.toString('utf8');
    if (!buf.equals(Buffer.from(text, 'utf8'))) die(`${p}: invalid UTF-8 (TSX parse failure)`);
    const r = analyzeTs(text, p);
    if (r.error) die(`TSX parse failure, stopping (no artifact written): ${r.error}`);
    tsParsed++;
    attributes.push(...r.attributes);
    literalTokens.push(...r.literalTokens);
    dynamicExpressions.push(...r.dynamicExpressions);
    gluedFragments.push(...r.gluedFragments);
    conditionalBranchSites.push(...r.conditionalBranchSites);
    nonAttributeIdentifiers.push(...r.nonAttributeIdentifiers);
    nonLiteralValues.push(...r.nonLiteralValues);
  }

  // ---- cross-index (exact class-name string equality) ----
  const definedClasses = new Map();
  for (const d of cssClassDefs) {
    if (!definedClasses.has(d.class)) definedClasses.set(d.class, []);
    definedClasses.get(d.class).push({
      file: d.file,
      line: d.line,
      column: d.column,
      selector: d.selector,
      rule_kind: d.rule_kind,
      in_at: d.in_at,
    });
  }

  const tokens = literalTokens
    .slice()
    .sort((a, b) =>
      posCompare(
        [a.file, a.line, a.column, a.kind, a.token],
        [b.file, b.line, b.column, b.kind, b.token]
      )
    )
    .map((t) => ({
      token: t.token,
      kind: t.kind,
      file: t.file,
      line: t.line,
      column: t.column,
      ...(t.branch ? { branch: t.branch } : {}),
      matched: definedClasses.has(t.token),
    }));

  const consumersByClass = new Map();
  for (const t of tokens) {
    if (!t.matched) continue;
    if (!consumersByClass.has(t.token)) consumersByClass.set(t.token, []);
    consumersByClass.get(t.token).push({
      file: t.file,
      line: t.line,
      column: t.column,
      kind: t.kind,
      ...(t.branch ? { branch: t.branch } : {}),
    });
  }

  const sortDefs = (arr) =>
    arr.slice().sort((a, b) => posCompare([a.file, a.line, a.column, a.selector], [b.file, b.line, b.column, b.selector]));
  const sortSites = (arr) =>
    arr.slice().sort((a, b) => posCompare([a.file, a.line, a.column, a.kind], [b.file, b.line, b.column, b.kind]));

  const selectorsIndex = [...definedClasses.keys()].sort().map((name) => ({
    class: name,
    definitions: sortDefs(definedClasses.get(name)),
    literal_consumers: sortSites(consumersByClass.get(name) || []),
  }));

  const unmatchedMap = new Map();
  for (const t of tokens) {
    if (t.matched) continue;
    if (!unmatchedMap.has(t.token)) unmatchedMap.set(t.token, []);
    unmatchedMap.get(t.token).push({
      file: t.file,
      line: t.line,
      column: t.column,
      kind: t.kind,
      ...(t.branch ? { branch: t.branch } : {}),
    });
  }
  const unmatchedLiteralTokens = [...unmatchedMap.keys()].sort().map((name) => ({
    token: name,
    sites: sortSites(unmatchedMap.get(name)),
  }));

  const cssClassesWithoutLiteralConsumer = selectorsIndex
    .filter((s) => s.literal_consumers.length === 0)
    .map((s) => ({ class: s.class, definitions: s.definitions }));

  const sortedAttributes = attributes
    .slice()
    .sort((a, b) => posCompare([a.file, a.line, a.column], [b.file, b.line, b.column]));
  const sortedDynamic = dynamicExpressions
    .slice()
    .sort((a, b) =>
      posCompare(
        [a.file, a.line, a.column, a.form, a.expression],
        [b.file, b.line, b.column, b.form, b.expression]
      )
    );
  const sortedGlued = gluedFragments
    .slice()
    .sort((a, b) =>
      posCompare([a.file, a.line, a.column, a.fragment], [b.file, b.line, b.column, b.fragment])
    );
  const sortedBranchSites = conditionalBranchSites
    .slice()
    .sort((a, b) =>
      posCompare([a.file, a.line, a.column, a.branch], [b.file, b.line, b.column, b.branch])
    );
  const sortedRules = cssRules
    .slice()
    .sort((a, b) =>
      posCompare(
        [a.file, a.line, a.selector, a.rule_kind],
        [b.file, b.line, b.selector, b.rule_kind]
      )
    );
  const sortedNonAttr = nonAttributeIdentifiers
    .slice()
    .sort((a, b) => posCompare([a.file, a.line, a.column], [b.file, b.line, b.column]));
  const sortedNonLit = nonLiteralValues
    .slice()
    .sort((a, b) => posCompare([a.file, a.line, a.form], [b.file, b.line, b.form]));
  const sortedAtStatements = cssAtStatements
    .slice()
    .sort((a, b) => posCompare([a.file, a.line, a.statement], [b.file, b.line, b.statement]));

  const countBy = (arr, fn) => {
    const m = {};
    for (const x of arr) {
      const k = fn(x);
      m[k] = (m[k] || 0) + 1;
    }
    return m;
  };
  const tokenKindCounts = countBy(tokens, (t) => t.kind);
  for (const k of ['string_literal', 'template_static_token', 'conditional_literal_branch']) {
    if (!(k in tokenKindCounts)) tokenKindCounts[k] = 0;
  }
  const formCounts = countBy(sortedAttributes, (a) => a.value_form);

  const matchedInstances = tokens.filter((t) => t.matched).length;
  const unmatchedInstances = tokens.length - matchedInstances;
  const uniqueTokenNames = new Set(tokens.map((t) => t.token)).size;
  const uniqueMatchedNames = new Set(tokens.filter((t) => t.matched).map((t) => t.token)).size;

  const artifact = {
    meta: {
      task_id: TASK_ID,
      kind: 'css-selector-literal-class-consumer-crossindex',
      source_base_commit: COMMIT,
      input_scope:
        'git-tracked web/src files with extensions .css/.ts/.tsx at the source base (git ls-tree)',
      analyzer:
        'zcode_docs/tools/ZSB-E16/analyze.mjs (Node scanner; TS/TSX inputs syntax-gated by the frozen real TypeScript parser before extraction)',
      matching_model:
        'exact class-name string equality between CSS class selector occurrences and literal className tokens',
      recognition_model: {
        css: 'selector lists at top level and inside grouping at-rules; every .class occurrence per comma-separated selector; @keyframes preludes recorded as keyframes_selector; comments/strings masked; selector text recorded with whitespace collapsed',
        tsx: 'identifier className (not preceded by ".") followed by "="; string-literal values; template-literal static chunks delimited by template edges or whitespace; ternary/logical branches that are exactly one string/template literal (recursively, including interpolations)',
        dynamic:
          "template ${...} interpolation expressions, glued template fragments, non-literal value forms, and className identifiers not followed by '=' are recorded as separate facts and are never interpreted",
        completeness_note:
          'unmatched entries (either side) are factual separate lists only; no unused/dead/erroneous labeling',
      },
      determinism:
        'inputs read from the git object store at source_base_commit; arrays sorted; object keys deep-sorted; JSON indent 2 + trailing newline; repo-relative paths; no timestamps or host paths',
      input_counts: {
        css_files: cssFiles.length,
        ts_files: tsFiles.length,
        tsx_files: tsxFiles.length,
        total_files: files.length,
      },
      input_sha256: aggregate,
      input_files: records,
      parse_status: {
        css_files_parsed: cssParsed,
        css_parse_failures: 0,
        ts_tsx_files_parsed: tsParsed,
        ts_tsx_parse_failures: 0,
      },
      ts_tsx_syntax_gate: {
        parser: FROZEN_TS_PARSER.name,
        version: FROZEN_TS_PARSER.version,
        pinned_by: FROZEN_TS_PARSER.pinned_by,
        check: 'ts.Program created over the git-object-store input texts with a custom CompilerHost (noResolve/noLib); program.getSyntacticDiagnostics(sourceFile) queried per .ts/.tsx input (syntactic validity only, no semantic diagnostics)',
        on_any_diagnostic: 'TS/TSX parse failure: exit 1, no artifact written',
      },
      counts: {
        css_selector_rules: sortedRules.length,
        css_class_occurrences: cssClassDefs.length,
        css_unique_class_names: selectorsIndex.length,
        classname_attributes: sortedAttributes.length,
        literal_token_instances: tokens.length,
        matched_token_instances: matchedInstances,
        unmatched_token_instances: unmatchedInstances,
        unmatched_unique_token_names: unmatchedLiteralTokens.length,
        css_classes_without_literal_consumer: cssClassesWithoutLiteralConsumer.length,
        css_classes_with_literal_consumer:
          selectorsIndex.length - cssClassesWithoutLiteralConsumer.length,
        dynamic_expressions: sortedDynamic.length,
        template_glued_fragments: sortedGlued.length,
        conditional_branch_sites: sortedBranchSites.length,
        non_attribute_classname_identifiers: sortedNonAttr.length,
        non_literal_values: sortedNonLit.length,
        token_instances_by_kind: tokenKindCounts,
        attributes_by_value_form: formCounts,
        reconciliation: {
          literal_tokens_eq_matched_plus_unmatched:
            tokens.length === matchedInstances + unmatchedInstances,
          unique_names_eq_matched_plus_unmatched:
            uniqueMatchedNames + unmatchedLiteralTokens.length === uniqueTokenNames,
          token_instances_eq_kind_sum:
            tokens.length ===
            Object.values(tokenKindCounts).reduce((a, b) => a + b, 0),
          attributes_eq_form_sum:
            sortedAttributes.length === Object.values(formCounts).reduce((a, b) => a + b, 0),
        },
      },
    },
    selectors: selectorsIndex,
    literal_tokens: tokens,
    unmatched_literal_tokens: unmatchedLiteralTokens,
    css_classes_without_literal_consumer: cssClassesWithoutLiteralConsumer,
    dynamic_expressions: sortedDynamic,
    template_glued_fragments: sortedGlued,
    conditional_branch_sites: sortedBranchSites,
    classname_attributes: sortedAttributes,
    non_attribute_classname_identifiers: sortedNonAttr,
    non_literal_values: sortedNonLit,
    css_rules: sortedRules,
    css_at_statements: sortedAtStatements,
  };

  const rec = artifact.meta.counts.reconciliation;
  if (
    !rec.literal_tokens_eq_matched_plus_unmatched ||
    !rec.unique_names_eq_matched_plus_unmatched ||
    !rec.token_instances_eq_kind_sum ||
    !rec.attributes_eq_form_sum
  ) {
    die('internal count reconciliation failure');
  }

  // ---- write deterministic outputs (only after all gates passed) ----
  mkdirSync(OUT_DIR, { recursive: true });
  const jsonPath = path.join(OUT_DIR, 'css-class-crossindex.json');
  const mdPath = path.join(OUT_DIR, 'css-class-crossindex.md');
  writeFileSync(jsonPath, dump(artifact), 'utf8');
  writeFileSync(mdPath, renderMarkdown(artifact), 'utf8');

  const outSha = sha256(readFileSync(jsonPath));
  process.stdout.write(
    JSON.stringify(
      {
        ok: true,
        out: path.basename(jsonPath),
        sha256: outSha,
        source_base_commit: COMMIT,
        input_sha256: aggregate,
        counts: artifact.meta.counts,
      },
      null,
      2
    ) + '\n'
  );
}

// ---------------------------------------------------------------------------
// deterministic markdown rendering
// ---------------------------------------------------------------------------
function renderMarkdown(a) {
  const L = [];
  const c = a.meta.counts;
  const ic = a.meta.input_counts;
  L.push('# ZSB-E16 — CSS selector to literal class consumer cross-index');
  L.push('');
  L.push(`- Task ID: \`${a.meta.task_id}\``);
  L.push(`- Kind: ${a.meta.kind}`);
  L.push(`- Source base (read-only): \`${a.meta.source_base_commit}\``);
  L.push(`- Input scope: ${a.meta.input_scope}`);
  L.push(
    `- Input files: ${ic.total_files} (${ic.css_files} css, ${ic.tsx_files} tsx, ${ic.ts_files} ts)`
  );
  L.push(`- Input aggregate sha-256: \`${a.meta.input_sha256}\``);
  L.push(`- Matching: ${a.meta.matching_model}`);
  L.push('');
  L.push('## Counts');
  L.push('');
  L.push(
    '| css selector rules | css class occurrences | unique css classes | className attributes | literal token instances | matched | unmatched | dynamic expressions | glued fragments | conditional branch sites |'
  );
  L.push('|---|---|---|---|---|---|---|---|---|---|');
  L.push(
    `| ${c.css_selector_rules} | ${c.css_class_occurrences} | ${c.css_unique_class_names} | ${c.classname_attributes} | ${c.literal_token_instances} | ${c.matched_token_instances} | ${c.unmatched_token_instances} | ${c.dynamic_expressions} | ${c.template_glued_fragments} | ${c.conditional_branch_sites} |`
  );
  L.push('');
  L.push(
    `## CSS classes with literal consumers (${c.css_classes_with_literal_consumer})`
  );
  L.push('');
  L.push('| class | css definitions | literal consumer sites |');
  L.push('|---|---|---|');
  for (const s of a.selectors.filter((x) => x.literal_consumers.length > 0)) {
    const defs = s.definitions.map((d) => `${d.file}:${d.line} (\`${d.selector}\`)`).join('<br>');
    const cons = s.literal_consumers
      .map((x) => `${x.file}:${x.line} (${x.kind}${x.branch ? `, ${x.branch}` : ''})`)
      .join('<br>');
    L.push(`| \`.${s.class}\` | ${defs} | ${cons} |`);
  }
  L.push('');
  L.push(
    `## CSS classes without literal consumers (${c.css_classes_without_literal_consumer}) — separate factual list; no unused/dead labeling`
  );
  L.push('');
  L.push('| class | css definitions |');
  L.push('|---|---|');
  for (const s of a.css_classes_without_literal_consumer) {
    const defs = s.definitions.map((d) => `${d.file}:${d.line} (\`${d.selector}\`)`).join('<br>');
    L.push(`| \`.${s.class}\` | ${defs} |`);
  }
  L.push('');
  L.push(
    `## Unmatched literal tokens (${c.unmatched_unique_token_names} names / ${c.unmatched_token_instances} instances) — separate factual list; no erroneous labeling`
  );
  L.push('');
  L.push('| token | sites |');
  L.push('|---|---|');
  for (const u of a.unmatched_literal_tokens) {
    const sites = u.sites
      .map((x) => `${x.file}:${x.line} (${x.kind}${x.branch ? `, ${x.branch}` : ''})`)
      .join('<br>');
    L.push(`| \`${u.token}\` | ${sites} |`);
  }
  L.push('');
  L.push(`## Dynamic expressions (${c.dynamic_expressions}) — separate factual list`);
  L.push('');
  L.push('| file:line:col | form | expression |');
  L.push('|---|---|---|');
  for (const d of a.dynamic_expressions) {
    L.push(`| ${d.file}:${d.line}:${d.column} | ${d.form} | \`${d.expression}\` |`);
  }
  L.push('');
  L.push(
    `## Template glued fragments (${c.template_glued_fragments}) — static chunks adjacent to interpolations; never matched`
  );
  L.push('');
  L.push('| file:line:col | fragment | adjacency |');
  L.push('|---|---|---|');
  for (const g of a.template_glued_fragments) {
    L.push(`| ${g.file}:${g.line}:${g.column} | \`${g.fragment}\` | ${g.adjacency} |`);
  }
  L.push('');
  L.push(`## Conditional literal branch sites (${c.conditional_branch_sites})`);
  L.push('');
  L.push('| file:line:col | branch | literal | tokens |');
  L.push('|---|---|---|---|');
  for (const b of a.conditional_branch_sites) {
    L.push(
      `| ${b.file}:${b.line}:${b.column} | ${b.branch} | \`${b.literal_text}\` | ${b.token_count} |`
    );
  }
  L.push('');
  L.push('## className attributes by value form');
  L.push('');
  L.push('| form | count |');
  L.push('|---|---|');
  for (const f of Object.keys(c.attributes_by_value_form).sort()) {
    L.push(`| ${f} | ${c.attributes_by_value_form[f]} |`);
  }
  L.push('');
  return L.join('\n');
}

main();
