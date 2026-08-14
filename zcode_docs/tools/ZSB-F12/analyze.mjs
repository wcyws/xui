#!/usr/bin/env node
/*
 * ZSB-F12 - React component props definition-to-JSX assignment index.
 *
 * Emits, for the frozen read-only source base (git-tracked web/src .ts/.tsx,
 * web tsconfig files, web/package-lock.json):
 *
 *   1. canonical LOCAL component symbols (function / const-arrow /
 *      const-function / class declarations under web/src that participate in
 *      JSX: their canonical symbol is used as a JSX tag somewhere in the
 *      program OR one of their own non-nested returns returns JSX syntax);
 *   2. each component's resolved PROPS fields, resolved through the frozen
 *      TypeScript TypeChecker from the component's props parameter type
 *      (symbol identity: props parameter -> checker.getTypeAtLocation ->
 *      type.getProperties() -> per-field symbol, optionality and resolved
 *      type text). Prop FIELDS come from LOCAL components only;
 *   3. every JSX prop ASSIGNMENT site (JsxAttribute + JsxSpreadAttribute on
 *      every JsxOpeningElement / JsxSelfClosingElement, including elements
 *      nested inside attribute expression containers) classified as
 *      `literal`, `identifier`, `expression`, `shorthand`, `spread` or
 *      `dynamic`, each attributed to its canonical local component (via
 *      getSymbolAtLocation -> getAliasedSymbol chain -> canonical
 *      declaration, following direct imports AND barrel re-exports) or to an
 *      explicit intrinsic / external / unresolved / dynamic tag bucket.
 *      Intrinsic and external JSX sites stay in SEPARATE factual lists
 *      (context only, never prop-definition targets).
 *
 * Stop conditions honored (exit 1, NO artifact written):
 *   - provenance gate failure (not a work tree / HEAD != declared commit /
 *     dirty tree / mailbox base commit not resolvable);
 *   - loaded typescript != the analyzed checkout's frozen web/package-lock pin;
 *   - Program web/src file set != frozen input set;
 *   - syntactic diagnostics in any input file (parse must be exact);
 *   - module-resolution errors in web/src (symbol identity not exact);
 *   - a local component's props identity unresolvable (error type / fields
 *     not enumerable / field type not computable) -- issue stop condition;
 *   - checker-pass vs independent-second-pass reconciliation failure.
 *
 * Determinism: no timestamps, no host paths, no env-dependent ordering. All
 * lists sorted by explicit stable keys. Input files enumerated from the git
 * object store at the declared commit with sha-256 per file. Site paths are
 * web-relative (web/ is the root, e.g. src/pages/XrayPage.tsx).
 *
 * A SECOND INDEPENDENT PASS (fresh standalone re-parse of the git-blob texts,
 * stack-based walk, no TypeChecker, name-based identity) recounts components,
 * JSX element buckets and attribute syntax classes and must reconcile with
 * the checker pass or the tool dies without writing an artifact.
 *
 * Usage:
 *   node analyze.mjs \
 *     -source <checkout-dir> \
 *     -source-commit <full-or-short-sha> \
 *     -mailbox-base <full-or-short-sha> \
 *     -node-modules <external-node_modules-dir> \
 *     -out <props_index.json> \
 *     -out-summary <summary.json>
 */
'use strict';

import fs from 'node:fs';
import path from 'node:path';
import crypto from 'node:crypto';
import { execFileSync } from 'node:child_process';
import { createRequire } from 'node:module';

const require2 = createRequire(import.meta.url);

// ---------------------------------------------------------------------------
// argv parsing
// ---------------------------------------------------------------------------
function parseArgs(argv) {
  const out = {};
  for (let i = 2; i < argv.length; i++) {
    const a = argv[i];
    if (a.startsWith('-')) {
      const key = a.replace(/^-+/, '');
      out[key] = argv[i + 1];
      i++;
    }
  }
  return out;
}

const args = parseArgs(process.argv);
const SOURCE = args.source;
const SOURCE_COMMIT = args['source-commit'];
const MAILBOX_BASE = args['mailbox-base'];
const NODE_MODULES = args['node-modules'];
const OUT = args.out;
const OUT_SUMMARY = args['out-summary'];

function die(msg) {
  process.stderr.write('ZSB-F12 ERROR: ' + msg + '\n');
  process.exit(1);
}

if (!SOURCE || !SOURCE_COMMIT || !MAILBOX_BASE || !NODE_MODULES || !OUT || !OUT_SUMMARY) {
  die(
    'missing required args. Need: -source, -source-commit, -mailbox-base, ' +
      '-node-modules, -out, -out-summary.\n' +
      '  node analyze.mjs -source <checkout> -source-commit <sha> ' +
      '-mailbox-base <sha> -node-modules <dir> -out <file> -out-summary <file>'
  );
}

let ts;
try {
  ts = require2(path.join(NODE_MODULES, 'typescript'));
} catch (e) {
  die('cannot load typescript from ' + NODE_MODULES + ': ' + e.message);
}
const TS_VERSION = ts.version;

// frozen pin check (from the analyzed checkout's web/package-lock.json)
{
  let lockTxt;
  try {
    lockTxt = fs.readFileSync(path.join(SOURCE, 'web', 'package-lock.json'), 'utf8');
  } catch (e) {
    die('cannot read web/package-lock.json in -source: ' + e.message);
  }
  let pin = null;
  try {
    pin = JSON.parse(lockTxt).packages['node_modules/typescript'];
  } catch (_) {
    pin = null;
  }
  if (!pin || !pin.version || pin.version !== TS_VERSION) {
    die(
      'loaded typescript ' + TS_VERSION + ' != frozen web/package-lock.json pin ' +
        (pin && pin.version ? pin.version : '<missing>')
    );
  }
}

// ---------------------------------------------------------------------------
// git helpers (operate on the -source checkout)
// ---------------------------------------------------------------------------
function git(gitArgs) {
  return execFileSync('git', ['-C', SOURCE].concat(gitArgs), {
    encoding: 'utf8',
    maxBuffer: 64 * 1024 * 1024,
  }).trim();
}

// ---------------------------------------------------------------------------
// PROVENANCE GATE (mandatory, runs before any analysis / artifact)
// ---------------------------------------------------------------------------
function provenanceGate() {
  let inside;
  try {
    inside = git(['rev-parse', '--is-inside-work-tree']);
  } catch (e) {
    die('provenance gate: not a git work tree (-source=' + SOURCE + '): ' + e.message);
  }
  if (inside !== 'true') {
    die('provenance gate: -source is not inside a git work tree');
  }

  let declaredFull;
  try {
    declaredFull = git(['rev-parse', SOURCE_COMMIT + '^{commit}']);
  } catch (e) {
    die('provenance gate: -source-commit ' + SOURCE_COMMIT + ' is not a valid commit: ' + e.message);
  }

  const head = git(['rev-parse', 'HEAD']);
  if (head !== declaredFull) {
    die(
      'provenance gate: HEAD ' + head + ' != declared ' + declaredFull +
        ' (-source-commit ' + SOURCE_COMMIT + ')'
    );
  }

  const status = execFileSync('git', ['-C', SOURCE, 'status', '--porcelain'], {
    encoding: 'utf8',
  });
  if (status.trim() !== '') {
    die('provenance gate: working tree not clean (git status --porcelain not empty)');
  }

  // mailbox base must resolve in the same object database (recorded metadata;
  // it is a sibling merge line of the source base, not required to be HEAD)
  let mailboxFull;
  try {
    mailboxFull = git(['rev-parse', MAILBOX_BASE + '^{commit}']);
  } catch (e) {
    die('provenance gate: -mailbox-base ' + MAILBOX_BASE + ' is not a valid commit: ' + e.message);
  }

  return { sourceFull: declaredFull, mailboxFull };
}

const GATE = provenanceGate();
const COMMIT_FULL = GATE.sourceFull;
const MAILBOX_FULL = GATE.mailboxFull;

// ---------------------------------------------------------------------------
// path helpers (web-relative, forward slashes; no absolute paths in output)
// ---------------------------------------------------------------------------
const WEB_DIR = path.join(SOURCE, 'web');
function toWebRel(absPath) {
  const r = path.relative(WEB_DIR, absPath);
  if (r === '') return '';
  return r.split(path.sep).join('/');
}
function isUnderWebSrc(absPath) {
  const r = path.relative(WEB_DIR, absPath);
  return r === 'src' || r.startsWith('src' + path.sep);
}
function isUnderWeb(absPath) {
  const r = path.relative(WEB_DIR, absPath);
  return r === '' || (!r.startsWith('..') && !path.isAbsolute(r));
}

// ---------------------------------------------------------------------------
// frozen input enumeration + hashing (read from git object store at HEAD)
// ---------------------------------------------------------------------------
function gitBlob(relToRepo) {
  return execFileSync('git', ['-C', SOURCE, 'show', COMMIT_FULL + ':' + relToRepo], {
    maxBuffer: 64 * 1024 * 1024,
  });
}
function sha256Buf(buf) {
  return crypto.createHash('sha256').update(buf).digest('hex');
}

function listFrozenInputs() {
  const out = git([
    'ls-tree', '-r', '--name-only', COMMIT_FULL,
    '--', 'web/src', 'web/tsconfig.json', 'web/tsconfig.app.json',
    'web/tsconfig.node.json', 'web/package.json', 'web/package-lock.json',
  ]);
  const all = out.split('\n').filter(Boolean);
  const re = /^web\/src\/.*\.(ts|tsx)$/;
  const src = all.filter((p) => re.test(p)).sort();
  const configs = all.filter((p) => /^web\/tsconfig.*\.json$/.test(p)).sort();
  const pkgs = all
    .filter((p) => p === 'web/package.json' || p === 'web/package-lock.json')
    .sort();
  return { src, configs, pkgs };
}

function buildInputHash(inputs) {
  const records = [];
  for (const repoRel of inputs.src.concat(inputs.configs, inputs.pkgs)) {
    const webRel = repoRel.replace(/^web\//, '');
    const buf = gitBlob(repoRel);
    records.push({ path: webRel, sha256: sha256Buf(buf) });
  }
  records.sort((a, b) => (a.path < b.path ? -1 : a.path > b.path ? 1 : 0));
  const payload = records.map((r) => r.path + '\n' + r.sha256 + '\n').join('');
  return { hash: sha256Buf(Buffer.from(payload, 'utf8')), perFile: records };
}

// ---------------------------------------------------------------------------
// transient node_modules symlink inside the throwaway checkout only
// ---------------------------------------------------------------------------
function linkNodeModules() {
  const target = path.join(WEB_DIR, 'node_modules');
  if (fs.existsSync(target)) {
    try {
      fs.rmSync(target, { recursive: true, force: true });
    } catch (_) { /* ignore */ }
  }
  fs.symlinkSync(NODE_MODULES, target, 'dir');
  return target;
}
function unlinkNodeModules() {
  const target = path.join(WEB_DIR, 'node_modules');
  try {
    if (fs.lstatSync(target).isSymbolicLink()) fs.unlinkSync(target);
  } catch (_) { /* ignore */ }
}

// ---------------------------------------------------------------------------
// build the TS Program from the frozen web/tsconfig.app.json
// ---------------------------------------------------------------------------
function buildProgram() {
  const configPath = path.join(WEB_DIR, 'tsconfig.app.json');
  const configFile = ts.readConfigFile(configPath, ts.sys.readFile);
  if (configFile.error) {
    die('failed to read tsconfig: ' + ts.flattenDiagnosticMessageText(configFile.error.messageText, '\n'));
  }
  const parsed = ts.parseJsonConfigFileContent(configFile.config, ts.sys, WEB_DIR);
  const program = ts.createProgram(parsed.fileNames, parsed.options);
  return { program, parsed };
}

// ---------------------------------------------------------------------------
// symbol resolution helpers (checker identity, never text matching)
// ---------------------------------------------------------------------------
function isAlias(sym) {
  return !!(sym && sym.flags & ts.SymbolFlags.Alias);
}

function kindName(decl) {
  const n = ts.SyntaxKind[decl.kind]; // e.g. 'ImportSpecifier'
  return n ? n.replace(/([a-z0-9])([A-Z])/g, '$1_$2').toLowerCase() : 'other';
}

function pkgFromPath(absPath) {
  const norm = absPath.split(path.sep).join('/');
  const idx = norm.lastIndexOf('node_modules/');
  if (idx === -1) return null;
  const rest = norm.slice(idx + 'node_modules/'.length);
  const segs = rest.split('/');
  if (segs.length >= 2 && segs[0].startsWith('@')) {
    return segs[0] + '/' + segs[1];
  }
  return segs[0];
}
function fileLabel(absPath) {
  if (isUnderWeb(absPath)) return toWebRel(absPath);
  const pkg = pkgFromPath(absPath);
  if (pkg) return '<package:' + pkg + '>';
  return '<lib>';
}

function hopInfo(symbol) {
  const decl = symbol && (symbol.valueDeclaration || (symbol.declarations || [])[0]);
  const name = symbol ? symbol.name : null;
  if (!decl) {
    return { name, kind: 'no_declaration', module: null, line: null, column: null };
  }
  const sf = decl.getSourceFile();
  let module = null;
  let line = null;
  let column = null;
  if (sf) {
    module = fileLabel(sf.fileName);
    const lc = ts.getLineAndCharacterOfPosition(sf, decl.getStart(sf));
    line = lc.line + 1;
    column = lc.character + 1;
  }
  return { name, kind: kindName(decl), module, line, column };
}

function resolveChain(checker, symbol) {
  const hops = [];
  let s = symbol;
  let guard = 0;
  while (s && guard < 64) {
    hops.push(hopInfo(s));
    if (!isAlias(s)) break;
    let next;
    try {
      next = checker.getAliasedSymbol(s);
    } catch (_) {
      next = undefined;
    }
    if (!next || next === s) break;
    s = next;
    guard++;
  }
  return { hops, canonical: s };
}

function canonicalDecl(symbol) {
  if (!symbol) return null;
  return symbol.valueDeclaration || (symbol.declarations || [])[0] || null;
}

// ---------------------------------------------------------------------------
// JSX / syntax predicates
// ---------------------------------------------------------------------------
function unwrap(expr) {
  let e = expr;
  let guard = 0;
  while (e && guard++ < 32) {
    switch (e.kind) {
      case ts.SyntaxKind.ParenthesizedExpression:
      case ts.SyntaxKind.AsExpression:
      case ts.SyntaxKind.TypeAssertionExpression:
      case ts.SyntaxKind.NonNullExpression:
      case ts.SyntaxKind.SatisfiesExpression:
        e = e.expression;
        break;
      default:
        return e;
    }
  }
  return e;
}
function isJsxValueNode(node) {
  if (!node) return false;
  return (
    node.kind === ts.SyntaxKind.JsxElement ||
    node.kind === ts.SyntaxKind.JsxSelfClosingElement ||
    node.kind === ts.SyntaxKind.JsxFragment
  );
}

// does this function-like node return JSX syntax directly (not via nested
// function declarations)? mechanical predicate.
function functionReturnsJsx(fnNode) {
  const body = fnNode.body;
  if (!body) return false;
  if (body.kind !== ts.SyntaxKind.Block) {
    return isJsxValueNode(unwrap(body));
  }
  let found = false;
  function walk(node) {
    if (found) return;
    if (node.kind === ts.SyntaxKind.ReturnStatement) {
      if (node.expression && isJsxValueNode(unwrap(node.expression))) {
        found = true;
        return;
      }
    }
    if (
      node !== body &&
      (node.kind === ts.SyntaxKind.FunctionDeclaration ||
        node.kind === ts.SyntaxKind.FunctionExpression ||
        node.kind === ts.SyntaxKind.ArrowFunction ||
        node.kind === ts.SyntaxKind.MethodDeclaration ||
        node.kind === ts.SyntaxKind.GetAccessorDeclaration ||
        node.kind === ts.SyntaxKind.SetAccessorDeclaration)
    ) {
      return;
    }
    ts.forEachChild(node, walk);
  }
  walk(body);
  return found;
}

function pos(node) {
  const sf = node.getSourceFile();
  const lc = ts.getLineAndCharacterOfPosition(sf, node.getStart(sf));
  return { line: lc.line + 1, column: lc.character + 1 };
}

// JSX name rule: an identifier tag whose first character is a lowercase ASCII
// letter is an intrinsic (host/DOM string) tag; mechanical, no guessing.
function isIntrinsicIdentifier(nameText) {
  if (!nameText) return false;
  const c = nameText.charCodeAt(0);
  return c >= 97 /* a */ && c <= 122 /* z */;
}

function isExported(node) {
  let mods = node.modifiers;
  if (!mods && node.parent && node.parent.kind === ts.SyntaxKind.VariableStatement) {
    mods = node.parent.modifiers;
  }
  if (!mods) return false;
  return mods.some(
    (m) => m.kind === ts.SyntaxKind.ExportKeyword || m.kind === ts.SyntaxKind.DefaultKeyword
  );
}

function findAncestor(node, kind) {
  let cur = node;
  while (cur) {
    if (cur.kind === kind) return cur;
    cur = cur.parent;
  }
  return null;
}

// ---------------------------------------------------------------------------
// main analysis (checker pass)
// ---------------------------------------------------------------------------
function analyze() {
  const { program } = buildProgram();
  const checker = program.getTypeChecker();

  const sourceFiles = program
    .getSourceFiles()
    .filter((sf) => isUnderWebSrc(sf.fileName))
    .sort((a, b) => (a.fileName < b.fileName ? -1 : 1));

  // ---- stop condition: Program file set must equal the frozen input set ---
  const inputs = listFrozenInputs();
  const inputWebRels = inputs.src.map((p) => p.replace(/^web\//, '')).sort();
  const programWebRels = sourceFiles.map((sf) => toWebRel(sf.fileName)).sort();
  const missing = inputWebRels.filter((p) => programWebRels.indexOf(p) === -1);
  const extra = programWebRels.filter((p) => inputWebRels.indexOf(p) === -1);
  if (missing.length || extra.length) {
    die(
      'BLOCKER: program web/src file set != frozen input set ' +
        '(missing: [' + missing.join(', ') + '], extra: [' + extra.join(', ') + ']); ' +
        'cannot guarantee exact component/props identity'
    );
  }

  // ---- diagnostics (raw) + stop conditions -------------------------------
  const diagnostics = [];
  function pushDiag(d) {
    const sf = d.file;
    let rel = null;
    let line = null;
    let column = null;
    if (sf) {
      if (isUnderWeb(sf.fileName)) {
        rel = toWebRel(sf.fileName) || null;
        if (typeof d.start === 'number') {
          const lc = ts.getLineAndCharacterOfPosition(sf, d.start);
          line = lc.line + 1;
          column = lc.character + 1;
        }
      } else {
        rel = '<lib:' + path.basename(sf.fileName) + '>';
      }
    }
    diagnostics.push({
      file: rel,
      category: ts.DiagnosticCategory[d.category].toLowerCase(),
      code: d.code,
      message: ts.flattenDiagnosticMessageText(d.messageText, '\n'),
      line,
      column,
      length: d.length == null ? null : d.length,
    });
  }
  for (const sf of sourceFiles) {
    for (const d of program.getSyntacticDiagnostics(sf)) pushDiag(d);
    for (const d of program.getSemanticDiagnostics(sf)) pushDiag(d);
  }
  for (const d of program.getGlobalDiagnostics()) pushDiag(d);

  const syntaxErrors = diagnostics.filter(
    (d) => d.category === 'error' && d.file != null && !d.file.startsWith('<') && d.code < 2000
  );
  if (syntaxErrors.length) {
    die(
      'BLOCKER: ' + syntaxErrors.length + ' syntactic diagnostic(s) in web/src inputs, ' +
        'e.g. ' + syntaxErrors[0].file + ':' + syntaxErrors[0].line + ' TS' +
        syntaxErrors[0].code + ' ' + syntaxErrors[0].message +
        '. Parse is not exact; per the task stop condition: no artifact.'
    );
  }
  const resolutionErrors = diagnostics.filter(
    (d) =>
      d.category === 'error' &&
      d.file != null &&
      !d.file.startsWith('<') &&
      (d.code === 2307 || d.code === 2306 || /Cannot find module/.test(d.message))
  );
  if (resolutionErrors.length) {
    die(
      'BLOCKER: Program has ' + resolutionErrors.length +
        ' module-resolution error(s) in web/src preventing exact component symbol ' +
        'identity, e.g. ' + resolutionErrors[0].file + ':' + resolutionErrors[0].line +
        ' TS' + resolutionErrors[0].code + ' ' + resolutionErrors[0].message +
        '. Per the task stop condition: no artifact, no inference.'
    );
  }

  // ---- pass 1a: collect JSX element sites + declaration candidates --------
  const tagSites = []; // one per opening/self-closing element
  const declCandidates = [];
  let fragmentOpenings = 0;

  function recordCandidate(node, nameNode, kind, fnNode) {
    if (!nameNode) return;
    declCandidates.push({
      node,
      fnNode: fnNode || null,
      nameNode,
      name: nameNode.text,
      kind,
      module: toWebRel(node.getSourceFile().fileName),
      exported: isExported(node),
      pos: node.getStart(node.getSourceFile()),
      end: node.end,
      returnsJsx: null,
    });
  }

  function visitFile(sf) {
    function walk(node) {
      switch (node.kind) {
        case ts.SyntaxKind.JsxOpeningFragment:
          fragmentOpenings++;
          break;
        case ts.SyntaxKind.JsxOpeningElement:
        case ts.SyntaxKind.JsxSelfClosingElement:
          tagSites.push({
            sf,
            element: node,
            tagNode: node.tagName,
            selfClosing: node.kind === ts.SyntaxKind.JsxSelfClosingElement,
          });
          break;
        case ts.SyntaxKind.FunctionDeclaration: {
          const fn = node;
          if (fn.name) recordCandidate(fn, fn.name, 'function', fn);
          break;
        }
        case ts.SyntaxKind.ClassDeclaration: {
          const cls = node;
          if (cls.name) recordCandidate(cls, cls.name, 'class', null);
          break;
        }
        case ts.SyntaxKind.VariableDeclaration: {
          const v = node;
          if (
            v.name.kind === ts.SyntaxKind.Identifier &&
            v.initializer &&
            (v.initializer.kind === ts.SyntaxKind.ArrowFunction ||
              v.initializer.kind === ts.SyntaxKind.FunctionExpression)
          ) {
            recordCandidate(
              v,
              v.name,
              v.initializer.kind === ts.SyntaxKind.ArrowFunction ? 'const_arrow' : 'const_function',
              v.initializer
            );
          }
          break;
        }
        default:
          break;
      }
      ts.forEachChild(node, walk);
    }
    ts.forEachChild(sf, walk);
  }
  for (const sf of sourceFiles) visitFile(sf);

  // ---- binding classification for a local identifier-tag element ----------
  //   same_file / direct_import / reexport_import / other — mechanical, from
  //   the alias chain + its import declaration's checker-resolved module.
  const hopDecls = new Map();
  function hopKey(h, i) {
    return h.module + '#' + h.line + '#' + h.column + '#' + i;
  }
  function indexChainNodes(sym) {
    let s = sym;
    let guard = 0;
    let i = 0;
    while (s && guard < 64) {
      const h = hopInfo(s);
      const decl = canonicalDecl(s);
      if (decl) hopDecls.set(hopKey(h, i), decl);
      if (!isAlias(s)) break;
      let next;
      try {
        next = checker.getAliasedSymbol(s);
      } catch (_) {
        break;
      }
      if (!next || next === s) break;
      s = next;
      i++;
      guard++;
    }
  }
  function bindingFor(fileRel, hops, canonicalModule) {
    const none = { binding: 'other', import_module_specifier: null, import_resolved_module: null };
    if (
      canonicalModule === fileRel &&
      !hops.some((h) => h.kind === 'import_specifier' || h.kind === 'import_default')
    ) {
      return { binding: 'same_file', import_module_specifier: null, import_resolved_module: null };
    }
    for (let i = 0; i < hops.length; i++) {
      const h = hops[i];
      if (h.module !== fileRel) continue;
      if (
        h.kind !== 'import_specifier' &&
        h.kind !== 'import_default' &&
        h.kind !== 'namespace_import'
      ) {
        continue;
      }
      const decl = hopDecls.get(hopKey(h, i));
      if (!decl) return none;
      const importDecl = findAncestor(decl, ts.SyntaxKind.ImportDeclaration);
      if (!importDecl || !importDecl.moduleSpecifier) return none;
      const specText = importDecl.moduleSpecifier.text;
      const modSym = checker.getSymbolAtLocation(importDecl.moduleSpecifier);
      const modDecl = modSym ? canonicalDecl(modSym) : null;
      const resolvedModule =
        modDecl && modDecl.kind === ts.SyntaxKind.SourceFile
          ? fileLabel(modDecl.fileName)
          : null;
      return {
        binding: resolvedModule === canonicalModule ? 'direct_import' : 'reexport_import',
        import_module_specifier: specText,
        import_resolved_module: resolvedModule,
      };
    }
    return none;
  }

  // ---- pass 1b: resolve every element tag through the checker -------------
  const localTagUse = new Map(); // canonicalKey -> element count

  function resolveTag(site) {
    const tag = site.tagNode;
    const sf = site.sf;
    const p = pos(tag);
    const base = {
      file: toWebRel(sf.fileName),
      line: p.line,
      column: p.column,
      self_closing: site.selfClosing,
    };
    if (tag.kind === ts.SyntaxKind.Identifier) {
      const text = tag.text;
      if (isIntrinsicIdentifier(text)) {
        return Object.assign(base, { bucket: 'intrinsic', tag: text, tag_kind: 'identifier' });
      }
      const sym = checker.getSymbolAtLocation(tag);
      if (!sym) {
        return Object.assign(base, {
          bucket: 'unresolved',
          tag: text,
          tag_kind: 'identifier',
          reason: 'no_symbol',
        });
      }
      const { hops, canonical } = resolveChain(checker, sym);
      const decl = canonicalDecl(canonical);
      if (!decl) {
        return Object.assign(base, {
          bucket: 'unresolved',
          tag: text,
          tag_kind: 'identifier',
          reason: 'canonical_symbol_has_no_declaration',
        });
      }
      if (isUnderWebSrc(decl.getSourceFile().fileName)) {
        const canonicalModule = toWebRel(decl.getSourceFile().fileName);
        const canonicalName = canonical.name;
        const key = canonicalModule + '::' + canonicalName;
        localTagUse.set(key, (localTagUse.get(key) || 0) + 1);
        const b = bindingFor(base.file, hops, canonicalModule);
        return Object.assign(base, {
          bucket: 'local',
          tag: text,
          tag_kind: 'identifier',
          canonical_key: key,
          canonical_module: canonicalModule,
          canonical_name: canonicalName,
          alias_chain: hops,
          binding: b.binding,
          import_module_specifier: b.import_module_specifier,
          import_resolved_module: b.import_resolved_module,
        });
      }
      return Object.assign(base, {
        bucket: 'external',
        tag: text,
        tag_kind: 'identifier',
        external_module: pkgFromPath(decl.getSourceFile().fileName) || '<lib>',
        external_declaration: fileLabel(decl.getSourceFile().fileName),
      });
    }
    if (tag.kind === ts.SyntaxKind.PropertyAccessExpression) {
      const text = sf.text.substring(tag.getStart(sf), tag.end);
      const sym = checker.getSymbolAtLocation(tag);
      if (sym) {
        const { hops, canonical } = resolveChain(checker, sym);
        const decl = canonicalDecl(canonical);
        if (decl && isUnderWebSrc(decl.getSourceFile().fileName)) {
          const canonicalModule = toWebRel(decl.getSourceFile().fileName);
          const key = canonicalModule + '::' + canonical.name;
          localTagUse.set(key, (localTagUse.get(key) || 0) + 1);
          return Object.assign(base, {
            bucket: 'local',
            tag: text,
            tag_kind: 'member_expression',
            canonical_key: key,
            canonical_module: canonicalModule,
            canonical_name: canonical.name,
            alias_chain: hops,
            binding: 'member_expression',
            import_module_specifier: null,
            import_resolved_module: null,
          });
        }
        return Object.assign(base, {
          bucket: 'external',
          tag: text,
          tag_kind: 'member_expression',
          external_module: decl ? pkgFromPath(decl.getSourceFile().fileName) || '<lib>' : null,
          external_declaration: decl ? fileLabel(decl.getSourceFile().fileName) : null,
        });
      }
      return Object.assign(base, {
        bucket: 'dynamic',
        tag: text,
        tag_kind: 'member_expression',
        reason: 'member_expression_not_resolvable_statically',
      });
    }
    const text = sf.text.substring(tag.getStart(sf), tag.end);
    return Object.assign(base, {
      bucket: 'dynamic',
      tag: text,
      tag_kind: 'other',
      reason: 'non_identifier_tag_form',
    });
  }

  const resolvedElements = [];
  for (const site of tagSites) {
    if (site.tagNode.kind === ts.SyntaxKind.Identifier) {
      const sym = checker.getSymbolAtLocation(site.tagNode);
      if (sym) indexChainNodes(sym);
    }
    resolvedElements.push(resolveTag(site));
  }

  // ---- pass 1c: component set (checker identity on the name node) ---------
  for (const c of declCandidates) {
    c.returnsJsx = c.fnNode ? functionReturnsJsx(c.fnNode) : false;
    let key = null;
    const sym = checker.getSymbolAtLocation(c.nameNode);
    if (sym) {
      const { canonical } = resolveChain(checker, sym);
      const decl = canonicalDecl(canonical);
      if (decl && isUnderWebSrc(decl.getSourceFile().fileName)) {
        key = toWebRel(decl.getSourceFile().fileName) + '::' + canonical.name;
      }
    }
    c.canonicalKey = key;
    c.tagUseCount = key ? localTagUse.get(key) || 0 : 0;
    c.isComponent = c.returnsJsx || c.tagUseCount > 0;
  }
  const components = declCandidates.filter((c) => c.isComponent);

  // ---- pass 1d: props field resolution (checker; LOCAL components only) ---
  function isErrorType(type) {
    return !!(type && type.flags & ts.TypeFlags.Any && type.intrinsicName === 'error');
  }

  function fieldDeclLocation(sym) {
    const decl = canonicalDecl(sym);
    if (!decl) return null;
    const sf = decl.getSourceFile();
    const lc = pos(decl);
    return {
      file: fileLabel(sf.fileName),
      line: lc.line,
      column: lc.column,
      kind: kindName(decl),
    };
  }

  function buildProps(c, param, typeAnnotationNode, type) {
    let propsTypeKind = 'other_syntax';
    let propsTypeName = null;
    let propsTypeDeclaredAt = null;
    if (!typeAnnotationNode) {
      propsTypeKind = 'none';
    } else if (typeAnnotationNode.kind === ts.SyntaxKind.TypeLiteral) {
      propsTypeKind = 'inline_type_literal';
      const lc = pos(typeAnnotationNode);
      propsTypeDeclaredAt = {
        file: toWebRel(typeAnnotationNode.getSourceFile().fileName),
        line: lc.line,
        column: lc.column,
      };
    } else if (typeAnnotationNode.kind === ts.SyntaxKind.TypeReference) {
      propsTypeKind = 'type_reference';
      const ref = typeAnnotationNode;
      propsTypeName =
        ref.typeName.kind === ts.SyntaxKind.Identifier
          ? ref.typeName.text
          : ref.getSourceFile().text.substring(
              ref.typeName.getStart(ref.getSourceFile()),
              ref.typeName.end
            );
      const sym = checker.getSymbolAtLocation(ref.typeName);
      if (sym) {
        const { canonical } = resolveChain(checker, sym);
        const decl = canonicalDecl(canonical);
        if (decl) {
          const sf = decl.getSourceFile();
          const lc = pos(decl);
          propsTypeDeclaredAt = {
            file: fileLabel(sf.fileName),
            line: lc.line,
            column: lc.column,
            kind: kindName(decl),
          };
        }
      }
    }

    let props;
    try {
      props = type.getProperties();
    } catch (e) {
      die(
        'BLOCKER: cannot enumerate props fields of ' +
          (c.canonicalKey || c.module + '::' + c.name) + ': ' + e.message +
          '; component/props identity is not exact; per the task stop condition: no artifact.'
      );
    }

    const fields = [];
    for (const sym of props) {
      let typeText;
      try {
        typeText = param
          ? checker.typeToString(checker.getTypeOfSymbolAtLocation(sym, param))
          : checker.typeToString(checker.getTypeOfSymbol(sym));
      } catch (e) {
        die(
          'BLOCKER: cannot resolve field type of prop "' + sym.name + '" of ' +
            (c.canonicalKey || c.module + '::' + c.name) + ': ' + e.message +
            '; component/props identity is not exact; per the task stop condition: no artifact.'
        );
      }
      fields.push({
        name: sym.name,
        optional: !!(sym.flags & ts.SymbolFlags.Optional),
        type_text: typeText,
        declared_at: fieldDeclLocation(sym),
      });
    }
    fields.sort((a, b) =>
      a.name < b.name ? -1 : a.name > b.name ? 1 : a.declared_at && b.declared_at ? a.declared_at.line - b.declared_at.line : 0
    );

    return {
      resolution_kind: param
        ? param.type
          ? 'declared_parameter_type'
          : 'checker_inferred_parameter_type'
        : 'class_heritage_type_argument',
      parameter_binding: param
        ? param.name.kind === ts.SyntaxKind.ObjectBindingPattern
          ? 'object_binding_pattern'
          : param.name.kind === ts.SyntaxKind.Identifier
            ? 'identifier'
            : 'other'
        : null,
      has_type_annotation: param ? !!param.type : !!typeAnnotationNode,
      props_type_kind: propsTypeKind,
      props_type_name: propsTypeName,
      props_type_declared_at: propsTypeDeclaredAt,
      props_type_text: checker.typeToString(type),
      fields,
    };
  }

  function resolveProps(c) {
    if (c.kind === 'class') {
      // class component: props type = first type argument of the heritage
      // clause (e.g. `class X extends React.Component<P, S>`)
      let typeNode = null;
      for (const hc of c.node.heritageClauses || []) {
        for (const t of hc.types) {
          if (t.typeArguments && t.typeArguments.length) {
            typeNode = t.typeArguments[0];
            break;
          }
        }
        if (typeNode) break;
      }
      if (!typeNode) {
        return {
          resolution_kind: 'class_without_props_type_argument',
          parameter_binding: null,
          has_type_annotation: null,
          props_type_kind: null,
          props_type_name: null,
          props_type_declared_at: null,
          props_type_text: null,
          fields: [],
        };
      }
      const type = checker.getTypeAtLocation(typeNode);
      if (!type || isErrorType(type)) {
        die(
          'BLOCKER: class component ' + c.canonicalKey + ' props type argument does not ' +
            'resolve to an exact type; per the task stop condition: no artifact.'
        );
      }
      return buildProps(c, null, typeNode, type);
    }

    const fn = c.fnNode;
    const param = fn.parameters[0];
    if (!param) {
      return {
        resolution_kind: 'no_props_parameter',
        parameter_binding: null,
        has_type_annotation: null,
        props_type_kind: null,
        props_type_name: null,
        props_type_declared_at: null,
        props_type_text: null,
        fields: [],
      };
    }
    const type = checker.getTypeAtLocation(param);
    if (!type || isErrorType(type)) {
      die(
        'BLOCKER: props identity of local component ' +
          (c.canonicalKey || c.module + '::' + c.name) +
          ' cannot be resolved exactly (parameter type resolves to the error ' +
          'type); per the task stop condition: no artifact, no inference.'
      );
    }
    return buildProps(c, param, param.type || null, type);
  }

  for (const c of components) c.propsResolution = resolveProps(c);

  const componentKeyOf = (c) => c.canonicalKey || c.module + '::' + c.name;
  const fieldIndex = new Map(); // component_key -> Set(field name)
  for (const c of components) {
    fieldIndex.set(
      componentKeyOf(c),
      new Set(c.propsResolution.fields.map((f) => f.name))
    );
  }

  // ---- pass 1e: enclosing component attribution ---------------------------
  function enclosingComponent(siteAbsFile, sitePos) {
    let best = null;
    for (const c of components) {
      if (c.node.getSourceFile().fileName !== siteAbsFile) continue;
      if (c.pos <= sitePos && sitePos < c.end) {
        if (!best || c.pos >= best.pos) best = c; // innermost
      }
    }
    return best;
  }

  // ---- pass 1f: assignment-site extraction + classification ---------------
  const LITERAL_EXPR_KINDS = new Set([
    ts.SyntaxKind.StringLiteral,
    ts.SyntaxKind.NumericLiteral,
    ts.SyntaxKind.BigIntLiteral,
    ts.SyntaxKind.TrueKeyword,
    ts.SyntaxKind.FalseKeyword,
    ts.SyntaxKind.NullKeyword,
    ts.SyntaxKind.NoSubstitutionTemplateLiteral,
  ]);

  function exprKindName(expr) {
    const n = ts.SyntaxKind[expr.kind];
    return n ? n.replace(/([a-z0-9])([A-Z])/g, '$1_$2').toLowerCase() : 'unknown';
  }

  function classifyInitializer(expr, sf) {
    if (expr.kind === ts.SyntaxKind.Identifier) {
      const sym = checker.getSymbolAtLocation(expr);
      if (!sym) {
        return {
          assignment_kind: 'dynamic',
          reason: 'identifier_initializer_without_resolved_symbol',
          identifier_name: expr.text,
        };
      }
      const { hops, canonical } = resolveChain(checker, sym);
      const decl = canonicalDecl(canonical);
      const dpos = decl ? pos(decl) : { line: null, column: null };
      return {
        assignment_kind: 'identifier',
        identifier_name: expr.text,
        symbol: {
          name: canonical.name,
          module: decl ? fileLabel(decl.getSourceFile().fileName) : null,
          line: dpos.line,
          column: dpos.column,
        },
        alias_hops: hops.length,
      };
    }
    if (LITERAL_EXPR_KINDS.has(expr.kind)) {
      return {
        assignment_kind: 'literal',
        literal_kind: exprKindName(expr),
        value_text: sf.text.substring(expr.getStart(sf), expr.end),
      };
    }
    return {
      assignment_kind: 'expression',
      expression_kind: exprKindName(expr),
      expression_text: sf.text.substring(expr.getStart(sf), expr.end),
    };
  }

  const localSites = [];
  const intrinsicSites = [];
  const externalSites = [];
  const unresolvedTagSites = [];
  const dynamicTagSites = [];
  const elementBucketCounts = { intrinsic: 0, local: 0, external: 0, unresolved: 0, dynamic: 0 };
  const bindingCounts = {};

  function pushSite(out, rec) {
    if (rec.bucket === 'local') {
      Object.assign(out, {
        component_key: rec.canonical_key,
        canonical_module: rec.canonical_module,
        canonical_name: rec.canonical_name,
        binding: rec.binding,
        import_module_specifier: rec.import_module_specifier || null,
        import_resolved_module: rec.import_resolved_module || null,
      });
      localSites.push(out);
    } else if (rec.bucket === 'intrinsic') {
      intrinsicSites.push(out);
    } else if (rec.bucket === 'external') {
      out.external_module = rec.external_module;
      out.external_declaration = rec.external_declaration;
      externalSites.push(out);
    } else if (rec.bucket === 'unresolved') {
      if (!out.reason) out.reason = rec.reason;
      unresolvedTagSites.push(out);
    } else {
      if (!out.reason) out.reason = rec.reason;
      dynamicTagSites.push(out);
    }
  }

  for (let i = 0; i < tagSites.length; i++) {
    const site = tagSites[i];
    const rec = resolvedElements[i];
    elementBucketCounts[rec.bucket]++;
    if (rec.bucket === 'local') {
      bindingCounts[rec.binding] = (bindingCounts[rec.binding] || 0) + 1;
    }

    const enc = enclosingComponent(site.sf.fileName, site.element.getStart(site.sf));
    const attrsNode = site.element.attributes;

    for (const attr of attrsNode.properties) {
      const sf = site.sf;
      const p = pos(attr.name || attr);
      const base = {
        file: toWebRel(sf.fileName),
        line: p.line,
        column: p.column,
        element_line: rec.line,
        element_column: rec.column,
        tag: rec.tag,
        tag_kind: rec.tag_kind,
        self_closing: rec.self_closing,
        bucket: rec.bucket,
        scope: enc ? 'component' : 'module',
        consumer_component: enc ? enc.name : null,
        consumer_component_module: enc ? enc.module : null,
      };

      if (attr.kind === ts.SyntaxKind.JsxSpreadAttribute) {
        const out = Object.assign(base, {
          attribute: null,
          assignment_kind: 'spread',
          spread_expression_text: sf.text.substring(attr.expression.getStart(sf), attr.expression.end),
        });
        if (attr.expression.kind === ts.SyntaxKind.Identifier) {
          const sym = checker.getSymbolAtLocation(attr.expression);
          if (sym) {
            const { canonical } = resolveChain(checker, sym);
            const decl = canonicalDecl(canonical);
            out.spread_expression_kind = 'identifier';
            out.spread_symbol = {
              name: canonical.name,
              module: decl ? fileLabel(decl.getSourceFile().fileName) : null,
            };
          } else {
            out.spread_expression_kind = 'identifier';
            out.spread_symbol = null;
          }
        } else {
          out.spread_expression_kind = exprKindName(attr.expression);
          out.spread_symbol = null;
        }
        out.prop_field = null;
        out.prop_field_match = 'not_applicable_non_local_bucket';
        pushSite(out, rec);
        continue;
      }

      // JsxAttribute
      if (attr.name.kind !== ts.SyntaxKind.Identifier) {
        const out = Object.assign(base, {
          attribute: sf.text.substring(attr.name.getStart(sf), attr.name.end),
          assignment_kind: 'dynamic',
          reason: 'namespaced_attribute_name',
        });
        out.prop_field = null;
        out.prop_field_match = 'not_applicable_non_local_bucket';
        pushSite(out, rec);
        continue;
      }

      const out = Object.assign(base, { attribute: attr.name.text });
      if (!attr.initializer) {
        out.assignment_kind = 'shorthand';
      } else if (attr.initializer.kind === ts.SyntaxKind.StringLiteral) {
        out.assignment_kind = 'literal';
        out.literal_kind = 'string';
        out.value_text = sf.text.substring(attr.initializer.getStart(sf), attr.initializer.end);
      } else if (attr.initializer.kind === ts.SyntaxKind.JsxExpression) {
        if (!attr.initializer.expression) {
          out.assignment_kind = 'dynamic';
          out.reason = 'empty_expression_container';
        } else {
          Object.assign(out, classifyInitializer(attr.initializer.expression, sf));
        }
      } else {
        out.assignment_kind = 'dynamic';
        out.reason = 'unexpected_initializer_form';
      }

      // prop-field matching: LOCAL components only (fields are local-only)
      if (rec.bucket === 'local') {
        const names = fieldIndex.get(rec.canonical_key);
        if (names && names.has(out.attribute)) {
          out.prop_field = out.attribute;
          out.prop_field_match = 'field';
        } else {
          out.prop_field = null;
          out.prop_field_match = 'no_matching_field';
        }
      } else {
        out.prop_field = null;
        out.prop_field_match = 'not_applicable_non_local_bucket';
      }
      pushSite(out, rec);
    }
  }

  // ---- component records ---------------------------------------------------
  const componentRecords = new Map();
  const componentList = [];
  for (const c of components) {
    const key = componentKeyOf(c);
    const p = pos(c.node);
    const rec = {
      component_key: key,
      module: c.module,
      name: c.name,
      kind: c.kind,
      exported: c.exported,
      line: p.line,
      column: p.column,
      returns_jsx: c.returnsJsx,
      used_as_jsx_tag: c.tagUseCount > 0,
      jsx_element_use_count: c.tagUseCount,
      props: c.propsResolution,
    };
    componentList.push(rec);
    componentRecords.set(key, rec);
  }

  // ---- SECOND INDEPENDENT PASS (no checker; fresh parse of git blobs) -----
  const secondPass = independentSecondPass(inputs);

  // ---- reconciliation (checker pass vs independent second pass) -----------
  const allAssignment = localSites.concat(
    intrinsicSites, externalSites, unresolvedTagSites, dynamicTagSites
  );
  const kindTotal = {};
  for (const s of allAssignment) {
    kindTotal[s.assignment_kind] = (kindTotal[s.assignment_kind] || 0) + 1;
  }
  const kindOf = (k) => kindTotal[k] || 0;

  const pass1ComponentKeys = componentList.map((c) => c.component_key).sort();
  const pass2ComponentKeys = Object.keys(secondPass.components).sort();
  const only1 = pass1ComponentKeys.filter((k) => secondPass.components[k] === undefined);
  const only2 = pass2ComponentKeys.filter((k) => componentRecords.get(k) === undefined);

  const checks = [
    {
      check: 'local_component_set',
      checker_pass: pass1ComponentKeys.length,
      second_pass: pass2ComponentKeys.length,
      equal:
        pass1ComponentKeys.length === pass2ComponentKeys.length &&
        only1.length === 0 &&
        only2.length === 0,
      detail: { only_in_checker_pass: only1, only_in_second_pass: only2 },
    },
    {
      check: 'jsx_element_total',
      checker_pass: tagSites.length,
      second_pass: secondPass.elements.total,
      equal: tagSites.length === secondPass.elements.total,
    },
    {
      check: 'intrinsic_elements',
      checker_pass: elementBucketCounts.intrinsic,
      second_pass: secondPass.elements.intrinsic,
      equal: elementBucketCounts.intrinsic === secondPass.elements.intrinsic,
    },
    {
      check: 'local_elements',
      checker_pass: elementBucketCounts.local,
      second_pass: secondPass.elements.local,
      equal: elementBucketCounts.local === secondPass.elements.local,
    },
    {
      check: 'non_local_elements',
      checker_pass:
        elementBucketCounts.external + elementBucketCounts.unresolved + elementBucketCounts.dynamic,
      second_pass: secondPass.elements.other,
      equal:
        elementBucketCounts.external + elementBucketCounts.unresolved + elementBucketCounts.dynamic ===
        secondPass.elements.other,
    },
    {
      check: 'assignment_sites_total',
      checker_pass: allAssignment.length,
      second_pass: secondPass.attributes.total,
      equal: allAssignment.length === secondPass.attributes.total,
    },
    {
      check: 'shorthand_sites',
      checker_pass: kindOf('shorthand'),
      second_pass: secondPass.attributes.shorthand,
      equal: kindOf('shorthand') === secondPass.attributes.shorthand,
    },
    {
      check: 'spread_sites',
      checker_pass: kindOf('spread'),
      second_pass: secondPass.attributes.spread,
      equal: kindOf('spread') === secondPass.attributes.spread,
    },
    {
      check: 'literal_sites',
      checker_pass: kindOf('literal'),
      second_pass: secondPass.attributes.string_direct + secondPass.attributes.container_literal,
      equal:
        kindOf('literal') ===
        secondPass.attributes.string_direct + secondPass.attributes.container_literal,
    },
    {
      check: 'identifier_plus_dynamic_sites',
      checker_pass: kindOf('identifier') + kindOf('dynamic'),
      second_pass: secondPass.attributes.container_identifier + secondPass.attributes.dynamic_syntactic,
      equal:
        kindOf('identifier') + kindOf('dynamic') ===
        secondPass.attributes.container_identifier + secondPass.attributes.dynamic_syntactic,
    },
    {
      check: 'expression_sites',
      checker_pass: kindOf('expression'),
      second_pass: secondPass.attributes.container_other,
      equal: kindOf('expression') === secondPass.attributes.container_other,
    },
  ];

  for (const c of checks) {
    if (!c.equal) {
      die(
        'BLOCKER: reconciliation check "' + c.check + '" failed: checker pass=' +
          JSON.stringify(c.checker_pass) + ' second pass=' + JSON.stringify(c.second_pass) +
          '. Independent recount disagrees; per the task stop condition: no artifact.'
      );
    }
  }

  // ---- bucket-local kind counts -------------------------------------------
  function kindCounts(list) {
    const m = {};
    for (const s of list) m[s.assignment_kind] = (m[s.assignment_kind] || 0) + 1;
    return m;
  }

  // ---- sorting (explicit, stable) -----------------------------------------
  function siteSort(a, b) {
    return (
      (a.file < b.file ? -1 : a.file > b.file ? 1 : 0) ||
      a.line - b.line ||
      a.column - b.column ||
      (a.tag < b.tag ? -1 : a.tag > b.tag ? 1 : 0) ||
      ((a.attribute || '') < (b.attribute || '') ? -1 : (a.attribute || '') > (b.attribute || '') ? 1 : 0)
    );
  }
  localSites.sort(siteSort);
  intrinsicSites.sort(siteSort);
  externalSites.sort(siteSort);
  unresolvedTagSites.sort(siteSort);
  dynamicTagSites.sort(siteSort);
  componentList.sort((a, b) =>
    a.component_key < b.component_key ? -1 : a.component_key > b.component_key ? 1 : 0
  );
  diagnostics.sort((a, b) => {
    const af = a.file || '';
    const bf = b.file || '';
    return (
      (af < bf ? -1 : af > bf ? 1 : 0) ||
      (a.line == null ? -1 : b.line == null ? 1 : a.line - b.line) ||
      (a.column == null ? -1 : b.column == null ? 1 : a.column - b.column) ||
      a.code - b.code
    );
  });

  // ---- internal bucket-sum reconciliation ---------------------------------
  if (
    allAssignment.length !==
    localSites.length + intrinsicSites.length + externalSites.length +
      unresolvedTagSites.length + dynamicTagSites.length
  ) {
    die('internal reconciliation failure: assignment bucket sum mismatch');
  }
  const totalElements =
    elementBucketCounts.intrinsic + elementBucketCounts.local + elementBucketCounts.external +
    elementBucketCounts.unresolved + elementBucketCounts.dynamic;
  if (totalElements !== tagSites.length) {
    die('internal reconciliation failure: element bucket sum ' + totalElements + ' != ' + tagSites.length);
  }

  const inputHash = buildInputHash(inputs);
  const propFieldsTotal = componentList.reduce((n, c) => n + c.props.fields.length, 0);

  const notes = [];
  if (kindOf('spread') === 0) {
    notes.push(
      'spread assignment sites: 0 -- no JsxSpreadAttribute node exists on any JSX ' +
        'element in the frozen web/src inputs (second-pass syntactic recount: 0)'
    );
  }
  if (unresolvedTagSites.length === 0 && dynamicTagSites.length === 0) {
    notes.push('unresolved and dynamic tag buckets are empty for this frozen base');
  }

  const counts = {
    src_ts: inputs.src.filter((p) => p.endsWith('.ts')).length,
    src_tsx: inputs.src.filter((p) => p.endsWith('.tsx')).length,
    tsconfig_json: inputs.configs.length,
    package_json: inputs.pkgs.length,
    total_inputs: inputs.src.length + inputs.configs.length + inputs.pkgs.length,
    tsx_files_in_program: programWebRels.filter((p) => p.endsWith('.tsx')).length,
    local_components: componentList.length,
    components_by_kind: componentList.reduce((m, c) => {
      m[c.kind] = (m[c.kind] || 0) + 1;
      return m;
    }, {}),
    components_exported: componentList.filter((c) => c.exported).length,
    components_file_local: componentList.filter((c) => !c.exported).length,
    components_returning_jsx: componentList.filter((c) => c.returns_jsx).length,
    components_used_as_jsx_tag: componentList.filter((c) => c.used_as_jsx_tag).length,
    components_without_props_parameter: componentList.filter(
      (c) => c.props.resolution_kind === 'no_props_parameter'
    ).length,
    prop_fields_total: propFieldsTotal,
    prop_fields_optional: componentList.reduce(
      (n, c) => n + c.props.fields.filter((f) => f.optional).length,
      0
    ),
    prop_fields_required: componentList.reduce(
      (n, c) => n + c.props.fields.filter((f) => !f.optional).length,
      0
    ),
    jsx_element_sites: tagSites.length,
    jsx_elements_by_bucket: elementBucketCounts,
    jsx_fragments_not_sites: fragmentOpenings,
    assignment_sites_total: allAssignment.length,
    assignment_sites_by_kind: kindTotal,
    assignment_sites_by_bucket: {
      local: { count: localSites.length, by_kind: kindCounts(localSites) },
      intrinsic: { count: intrinsicSites.length, by_kind: kindCounts(intrinsicSites) },
      external: { count: externalSites.length, by_kind: kindCounts(externalSites) },
      unresolved_tag: { count: unresolvedTagSites.length, by_kind: kindCounts(unresolvedTagSites) },
      dynamic_tag: { count: dynamicTagSites.length, by_kind: kindCounts(dynamicTagSites) },
    },
    local_assignment_sites_matching_prop_field: localSites.filter(
      (s) => s.prop_field_match === 'field'
    ).length,
    local_assignment_sites_without_matching_field: localSites.filter(
      (s) => s.prop_field_match === 'no_matching_field'
    ).length,
    local_element_binding_kinds: bindingCounts,
    components_without_jsx_consumers: componentList
      .filter((c) => c.jsx_element_use_count === 0)
      .map((c) => c.component_key),
    diagnostics: diagnostics.length,
  };

  return {
    meta: {
      task_id: 'ZSB-F12',
      source_base_commit: COMMIT_FULL,
      mailbox_base_commit: MAILBOX_FULL,
      typescript_version: TS_VERSION,
      tsconfig_used: 'web/tsconfig.app.json',
      jsx_option: 'react-jsx',
      path_convention: 'site paths are web-relative (web/ is the root, e.g. src/pages/XrayPage.tsx)',
      input_sha256: inputHash.hash,
      input_files: inputHash.perFile,
      counts,
      resolution_model:
        'every JSX tag is resolved via the frozen TS TypeChecker symbol identity ' +
        '(getSymbolAtLocation -> getAliasedSymbol chain -> canonical declaration); ' +
        'imports and barrel re-exports are followed by the alias chain; no text matching',
      component_model:
        'a local function/const-arrow/const-function/class declaration under web/src is a ' +
        'component iff its canonical symbol is used as a JSX tag anywhere in the program OR ' +
        'one of its own (non-nested) return statements returns JSX syntax',
      props_model:
        'prop fields come from LOCAL components only: props parameter (or class heritage ' +
        'type argument) -> checker.getTypeAtLocation -> type.getProperties(); each field ' +
        'records name, optionality (symbol flags), resolved type text ' +
        '(checker.typeToString of the field symbol type) and its declaration site',
      assignment_classification_model:
        'per JsxAttribute/JsxSpreadAttribute: literal = string/number/boolean/null/bigint ' +
        'literal or template without substitution; identifier = bare identifier whose ' +
        'symbol resolves through the checker (symbol + declaration recorded); expression = ' +
        'any other initializer expression (syntactic expression_kind recorded); shorthand = ' +
        'attribute without initializer; spread = JsxSpreadAttribute; dynamic = identifier ' +
        'initializer without a resolvable symbol, empty expression container, or a ' +
        'namespaced attribute name -- never guessed',
      exclusions:
        'JSX fragments are not element sites; JSX children expressions are not prop ' +
        'assignment sites (only JsxAttribute/JsxSpreadAttribute are); intrinsic and ' +
        'external JSX sites carry no prop-field matching (fields are local-only) and are ' +
        'context lists, not prop-definition targets',
      notes,
    },
    components: componentList,
    local_assignment_sites: localSites,
    intrinsic_sites: intrinsicSites,
    external_sites: externalSites,
    unresolved_tag_sites: unresolvedTagSites,
    dynamic_tag_sites: dynamicTagSites,
    diagnostics,
    reconciliation: {
      model:
        'an independent second pass re-parses the git-blob texts of every web/src input ' +
        'with ts.createSourceFile (no TypeChecker, stack-based walk, name-based matching) ' +
        'and recounts components, JSX element buckets and attribute syntax classes; every ' +
        'check must match the checker pass exactly or no artifact is written',
      checks,
      second_pass: secondPass,
    },
  };
}

// ---------------------------------------------------------------------------
// SECOND INDEPENDENT PASS
// Standalone re-parse of the git object-store texts; no TypeChecker, no
// Program, different traversal (explicit stack), name-based component identity.
// Used ONLY for reconciliation counts; never for artifact content.
// ---------------------------------------------------------------------------
function independentSecondPass(inputs) {
  const pendingByName = new Map(); // name -> [{module, returnsJsx, isClass}]
  const uppercaseTagUsers = new Set(); // names used as uppercase JSX tags

  const elements = { total: 0, intrinsic: 0, local: 0, other: 0 };
  const attributes = {
    total: 0,
    shorthand: 0,
    spread: 0,
    string_direct: 0,
    container_identifier: 0,
    container_literal: 0,
    container_other: 0,
    dynamic_syntactic: 0, // empty expression containers + namespaced attribute names
  };

  const LITERAL_KINDS = new Set([
    ts.SyntaxKind.StringLiteral,
    ts.SyntaxKind.NumericLiteral,
    ts.SyntaxKind.BigIntLiteral,
    ts.SyntaxKind.TrueKeyword,
    ts.SyntaxKind.FalseKeyword,
    ts.SyntaxKind.NullKeyword,
    ts.SyntaxKind.NoSubstitutionTemplateLiteral,
  ]);

  function unwrapSyn(e) {
    let g = 0;
    while (e && g++ < 32) {
      if (
        e.kind === ts.SyntaxKind.JsxElement ||
        e.kind === ts.SyntaxKind.JsxSelfClosingElement ||
        e.kind === ts.SyntaxKind.JsxFragment
      ) {
        return true;
      }
      if (
        e.kind === ts.SyntaxKind.ParenthesizedExpression ||
        e.kind === ts.SyntaxKind.AsExpression ||
        e.kind === ts.SyntaxKind.NonNullExpression ||
        e.kind === ts.SyntaxKind.TypeAssertionExpression ||
        e.kind === ts.SyntaxKind.SatisfiesExpression
      ) {
        e = e.expression;
      } else {
        return false;
      }
    }
    return false;
  }

  function returnsJsxOwn(fnNode) {
    const body = fnNode.body;
    if (!body) return false;
    if (body.kind !== ts.SyntaxKind.Block) {
      return unwrapSyn(body);
    }
    const stack = [body];
    while (stack.length) {
      const n = stack.pop();
      if (n.kind === ts.SyntaxKind.ReturnStatement && n.expression && unwrapSyn(n.expression)) {
        return true;
      }
      if (
        n !== body &&
        (n.kind === ts.SyntaxKind.FunctionDeclaration ||
          n.kind === ts.SyntaxKind.FunctionExpression ||
          n.kind === ts.SyntaxKind.ArrowFunction ||
          n.kind === ts.SyntaxKind.MethodDeclaration ||
          n.kind === ts.SyntaxKind.GetAccessorDeclaration ||
          n.kind === ts.SyntaxKind.SetAccessorDeclaration)
      ) {
        continue;
      }
      for (let i = n.getChildCount() - 1; i >= 0; i--) stack.push(n.getChildAt(i));
    }
    return false;
  }

  // phase A: parse every input; gather candidates + uppercase tag users
  const parsed = [];
  for (const repoRel of inputs.src) {
    const webRel = repoRel.replace(/^web\//, '');
    const text = gitBlob(repoRel).toString('utf8');
    const sf = ts.createSourceFile(webRel, text, ts.ScriptTarget.ES2023, true);
    parsed.push({ webRel, sf });

    const stack = [sf];
    while (stack.length) {
      const n = stack.pop();
      if (
        n.kind === ts.SyntaxKind.JsxOpeningElement ||
        n.kind === ts.SyntaxKind.JsxSelfClosingElement
      ) {
        const t = n.tagName;
        if (t && t.kind === ts.SyntaxKind.Identifier && !/^[a-z]/.test(t.text)) {
          uppercaseTagUsers.add(t.text);
        }
      }
      if (n.kind === ts.SyntaxKind.FunctionDeclaration && n.name && returnsJsxOwn(n)) {
        addCandidate(n.name.text, webRel, true, false);
      }
      if (n.kind === ts.SyntaxKind.ClassDeclaration && n.name) {
        addCandidate(n.name.text, webRel, false, true);
      }
      if (n.kind === ts.SyntaxKind.VariableDeclaration) {
        if (
          n.name.kind === ts.SyntaxKind.Identifier &&
          n.initializer &&
          (n.initializer.kind === ts.SyntaxKind.ArrowFunction ||
            n.initializer.kind === ts.SyntaxKind.FunctionExpression) &&
          returnsJsxOwn(n.initializer)
        ) {
          addCandidate(n.name.text, webRel, true, false);
        }
      }
      for (let i = n.getChildCount() - 1; i >= 0; i--) stack.push(n.getChildAt(i));
    }
  }

  function addCandidate(name, module, returnsJsx, isClass) {
    const list = pendingByName.get(name) || [];
    list.push({ module, returnsJsx, isClass });
    pendingByName.set(name, list);
  }

  // component set (name-based): returns JSX, OR (class) name used as tag
  const components = {};
  for (const [name, cands] of pendingByName) {
    for (const c of cands) {
      if (c.returnsJsx || (!c.isClass && uppercaseTagUsers.has(name)) || (c.isClass && uppercaseTagUsers.has(name))) {
        components[c.module + '::' + name] = true;
      }
    }
  }
  const componentNames = new Set(Object.keys(components).map((k) => k.split('::')[1]));

  // phase B: count elements + attributes by syntactic category. The walk
  // descends everywhere (JSX elements may nest inside attribute expression
  // containers, e.g. actions={<Link .../>}).
  for (const { sf } of parsed) {
    const stack = [sf];
    while (stack.length) {
      const n = stack.pop();
      if (
        n.kind === ts.SyntaxKind.JsxOpeningElement ||
        n.kind === ts.SyntaxKind.JsxSelfClosingElement
      ) {
        elements.total++;
        const t = n.tagName;
        let bucket = 'other';
        if (t && t.kind === ts.SyntaxKind.Identifier) {
          if (/^[a-z]/.test(t.text)) bucket = 'intrinsic';
          else if (componentNames.has(t.text)) bucket = 'local';
        }
        elements[bucket]++;

        for (const a of n.attributes.properties) {
          attributes.total++;
          if (a.kind === ts.SyntaxKind.JsxSpreadAttribute) {
            attributes.spread++;
            continue;
          }
          if (a.kind !== ts.SyntaxKind.JsxAttribute) continue;
          if (a.name && a.name.kind !== ts.SyntaxKind.Identifier) {
            attributes.dynamic_syntactic++;
            continue;
          }
          if (!a.initializer) {
            attributes.shorthand++;
          } else if (a.initializer.kind === ts.SyntaxKind.StringLiteral) {
            attributes.string_direct++;
          } else if (a.initializer.kind === ts.SyntaxKind.JsxExpression) {
            const e = a.initializer.expression;
            if (!e) {
              attributes.dynamic_syntactic++;
            } else if (e.kind === ts.SyntaxKind.Identifier) {
              attributes.container_identifier++;
            } else if (LITERAL_KINDS.has(e.kind)) {
              attributes.container_literal++;
            } else {
              attributes.container_other++;
            }
          } else {
            attributes.container_other++;
          }
        }
        // fall through: keep descending (nested elements inside attribute
        // expression containers must be counted too)
      }
      for (let i = n.getChildCount() - 1; i >= 0; i--) stack.push(n.getChildAt(i));
    }
  }

  return { components, elements, attributes };
}

// ---------------------------------------------------------------------------
// run
// ---------------------------------------------------------------------------
linkNodeModules();
let artifact;
try {
  artifact = analyze();
} finally {
  unlinkNodeModules();
}

const json = JSON.stringify(artifact, null, 2) + '\n';
fs.mkdirSync(path.dirname(OUT), { recursive: true });
fs.writeFileSync(OUT, json, 'utf8');
const outSha = sha256Buf(fs.readFileSync(OUT));

const summary = {
  task_id: 'ZSB-F12',
  source_base_commit: COMMIT_FULL,
  mailbox_base_commit: MAILBOX_FULL,
  typescript_version: TS_VERSION,
  tsconfig_used: 'web/tsconfig.app.json',
  jsx_option: 'react-jsx',
  input_sha256: artifact.meta.input_sha256,
  props_index_canonical_path: 'zcode_docs/artifacts/ZSB-F12/props_index.json',
  props_index_sha256: outSha,
  counts: artifact.meta.counts,
  diagnostics_count: artifact.diagnostics.length,
  reconciliation_checks_passed: artifact.reconciliation.checks.length,
  reconciliation_all_equal: artifact.reconciliation.checks.every((c) => c.equal),
  notes: artifact.meta.notes,
};
fs.mkdirSync(path.dirname(OUT_SUMMARY), { recursive: true });
fs.writeFileSync(OUT_SUMMARY, JSON.stringify(summary, null, 2) + '\n', 'utf8');

process.stdout.write(
  JSON.stringify(
    {
      ok: true,
      out: OUT,
      out_summary: OUT_SUMMARY,
      sha256: outSha,
      source_base_commit: COMMIT_FULL,
      mailbox_base_commit: MAILBOX_FULL,
      typescript_version: TS_VERSION,
      input_sha256: artifact.meta.input_sha256,
      counts: artifact.meta.counts,
    },
    null,
    2
  ) + '\n'
);
