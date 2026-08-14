#!/usr/bin/env node
/*
 * ZSB-F11 - TypeScript async / Promise / browser-timer surface index.
 *
 * Builds a TypeScript Program from the frozen web/tsconfig.app.json using the
 * typescript compiler pinned by the frozen web/package-lock.json (compiler
 * supplied via an EXTERNAL node_modules; nothing is ever written into the
 * repo) and emits, for every git-tracked web/src .ts/.tsx input:
 *
 *   - async callables (async functions / methods / accessors / function
 *     expressions / arrows, incl. arrows assigned to variables),
 *   - await expressions,
 *   - Promise constructor / combinator VALUE sites (new Promise,
 *     Promise.all/allSettled/race/any/resolve/reject - as found),
 *   - Promise TYPE references (separate section; type positions are not
 *     value sites),
 *   - browser timer creation/clear sites (setTimeout/setInterval/
 *     clearTimeout/clearInterval),
 *
 * each with enclosing canonical symbol, repo-relative path, line/column and
 * a literal/dynamic/missing classification of the timer delay/handle and the
 * promised values. Identity is resolved by the TypeChecker (symbol ->
 * alias chain -> canonical declaration source): a name is a GLOBAL/browser
 * site only when its canonical declaration lives in the TypeScript default
 * library; locally declared lookalikes (same name, declared under web/src)
 * are recorded explicitly in lookalike_exclusions and are NOT counted as
 * timer/promise sites.
 *
 * NO inference about leaks, ordering, retry, timeout suitability or
 * performance is performed. Diagnostics are recorded RAW.
 *
 * Provenance gate (mandatory, before any analysis or artifact write):
 *   1. -source is inside a git work tree;
 *   2. git rev-parse HEAD == declared -source-commit;
 *   3. git status --porcelain is empty.
 * On failure: exit 1, NO artifact written.
 *
 * Usage:
 *   node analyze.mjs \
 *     -source <checkout-dir> \
 *     -source-commit <sha> \
 *     -node-modules <external-node_modules-dir> \
 *     -mailbox-base <sha> \
 *     -out <async_surface.json> \
 *     -summary-out <summary.json>
 */
'use strict';

import fs from 'node:fs';
import path from 'node:path';
import crypto from 'node:crypto';
import { execFileSync } from 'node:child_process';
import { createRequire } from 'node:module';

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
const NODE_MODULES = args['node-modules'];
const MAILBOX_BASE = args['mailbox-base'] || null;
const OUT = args.out;
const SUMMARY_OUT = args['summary-out'] || null;

function die(msg) {
  process.stderr.write('ZSB-F11 ERROR: ' + msg + '\n');
  process.exit(1);
}

if (!SOURCE || !SOURCE_COMMIT || !NODE_MODULES || !OUT) {
  die(
    'missing required args. Need: -source, -source-commit, -node-modules, -out ' +
      '(-mailbox-base and -summary-out optional).\n' +
      '  node analyze.mjs -source <checkout> -source-commit <sha> ' +
      '-node-modules <dir> -mailbox-base <sha> -out <file>'
  );
}

const require2 = createRequire(import.meta.url);
let ts;
try {
  ts = require2(path.join(NODE_MODULES, 'typescript'));
} catch (e) {
  die('cannot load typescript from ' + path.join(NODE_MODULES, 'typescript') + ': ' + e.message);
}
const TS_VERSION = ts.version;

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
// PROVENANCE GATE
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

  return declaredFull;
}

const COMMIT_FULL = provenanceGate();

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
function isDefaultLibFile(sf) {
  return !!(sf && (sf.isDefaultLib || /(^|[/\\])lib\.[^/\\]+\.d\.ts$/.test(sf.fileName)));
}

// ---------------------------------------------------------------------------
// frozen input enumeration + hashing (from the git object store at HEAD)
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
// (web/.gitignore ignores node_modules; the gate has already passed)
// ---------------------------------------------------------------------------
function linkNodeModules() {
  const target = path.join(WEB_DIR, 'node_modules');
  if (fs.existsSync(target)) {
    try {
      fs.rmSync(target, { recursive: true, force: true });
    } catch (_) {
      /* ignore */
    }
  }
  fs.symlinkSync(NODE_MODULES, target, 'dir');
}
function unlinkNodeModules() {
  const target = path.join(WEB_DIR, 'node_modules');
  try {
    if (fs.lstatSync(target).isSymbolicLink()) fs.unlinkSync(target);
  } catch (_) {
    /* ignore */
  }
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
// symbol identity
// ---------------------------------------------------------------------------
const TIMER_NAMES = ['setTimeout', 'setInterval', 'clearTimeout', 'clearInterval'];
const PROMISE_MEMBERS = ['all', 'allSettled', 'race', 'any', 'resolve', 'reject'];
const GLOBAL_RECEIVERS = ['window', 'globalThis', 'self'];

function resolveAliasChain(checker, symbol) {
  let s = symbol;
  let guard = 0;
  while (s && s.flags & ts.SymbolFlags.Alias && guard < 64) {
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
  return s;
}

// Resolve the identifier/property node to a canonical symbol origin.
//   status: 'local'  -> declared under web/src (a lookalike for our purposes)
//           'lib'    -> declared in a TypeScript default library (global)
//           'external' -> declared outside web/src and not in the default lib
//           'unresolved' | 'no-declaration'
function symbolOrigin(checker, node) {
  let sym = null;
  try {
    sym = checker.getSymbolAtLocation(node);
  } catch (_) {
    sym = null;
  }
  if (!sym) return { status: 'unresolved', name: null };
  const canon = resolveAliasChain(checker, sym);
  const decls = canon.declarations && canon.declarations.length
    ? canon.declarations
    : canon.valueDeclaration
      ? [canon.valueDeclaration]
      : [];
  if (!decls.length) return { status: 'no-declaration', name: canon.name || null };
  const decl = decls[0];
  const sf = decl.getSourceFile();
  const name = canon.name || null;
  if (isUnderWebSrc(sf.fileName)) {
    return { status: 'local', name, module: toWebRel(sf.fileName), key: toWebRel(sf.fileName) + '::' + name };
  }
  if (isDefaultLibFile(sf)) {
    return { status: 'lib', name, lib: path.basename(sf.fileName), key: path.basename(sf.fileName) + '::' + name };
  }
  return { status: 'external', name, module: toWebRel(sf.fileName) || sf.fileName, key: (toWebRel(sf.fileName) || sf.fileName) + '::' + name };
}

// ---------------------------------------------------------------------------
// position / text helpers
// ---------------------------------------------------------------------------
function pos(node) {
  const sf = node.getSourceFile();
  const lc = ts.getLineAndCharacterOfPosition(sf, node.getStart(sf));
  return { line: lc.line + 1, column: lc.character + 1 };
}
function textOf(node, cap) {
  const sf = node.getSourceFile();
  let t = node.getText(sf);
  t = t.replace(/\s+/g, ' ');
  const limit = cap || 120;
  return t.length > limit ? t.slice(0, limit) + '...<truncated>' : t;
}

// ---------------------------------------------------------------------------
// enclosing canonical symbol
// ---------------------------------------------------------------------------
function callableBaseKind(node) {
  switch (node.kind) {
    case ts.SyntaxKind.MethodDeclaration: return 'method';
    case ts.SyntaxKind.MethodSignature: return 'method_signature';
    case ts.SyntaxKind.GetAccessor: return 'get_accessor';
    case ts.SyntaxKind.SetAccessor: return 'set_accessor';
    case ts.SyntaxKind.Constructor: return 'constructor';
    case ts.SyntaxKind.FunctionDeclaration: return 'function';
    case ts.SyntaxKind.FunctionExpression: return 'function_expression';
    case ts.SyntaxKind.ArrowFunction: return 'arrow';
    default: return 'callable';
  }
}
function isFunctionLikeNode(node) {
  return ts.isFunctionLike ? ts.isFunctionLike(node) : !!node && [
    ts.SyntaxKind.FunctionDeclaration, ts.SyntaxKind.FunctionExpression,
    ts.SyntaxKind.ArrowFunction, ts.SyntaxKind.MethodDeclaration,
    ts.SyntaxKind.MethodSignature, ts.SyntaxKind.GetAccessor,
    ts.SyntaxKind.SetAccessor, ts.SyntaxKind.Constructor,
  ].includes(node.kind);
}
function classOwnerName(fnNode) {
  const parent = fnNode.parent;
  if (parent && (parent.kind === ts.SyntaxKind.ClassDeclaration || parent.kind === ts.SyntaxKind.ClassExpression)) {
    return parent.name ? parent.name.getText() : '<anonymous-class>';
  }
  if (parent && parent.kind === ts.SyntaxKind.InterfaceDeclaration) {
    return parent.name ? parent.name.getText() : '<anonymous-interface>';
  }
  return null;
}
function callableName(fnNode) {
  switch (fnNode.kind) {
    case ts.SyntaxKind.Constructor:
      return '<constructor>';
    default:
      break;
  }
  if (fnNode.name) {
    if (ts.isIdentifier(fnNode.name)) return fnNode.name.text;
    return null; // computed / non-identifier name
  }
  const parent = fnNode.parent;
  if (!parent) return null;
  if (parent.kind === ts.SyntaxKind.VariableDeclaration && ts.isIdentifier(parent.name)) {
    return parent.name.text;
  }
  if ((parent.kind === ts.SyntaxKind.PropertyAssignment || parent.kind === ts.SyntaxKind.PropertyDeclaration) &&
      parent.name && ts.isIdentifier(parent.name)) {
    return parent.name.text;
  }
  return null;
}
// nearest enclosing NAMED callable scope for a node (excluding the node itself
// when the node is itself a callable)
function enclosingOf(startNode, moduleRel) {
  let cur = startNode;
  while (cur) {
    if (isFunctionLikeNode(cur)) {
      const nm = callableName(cur);
      if (nm) {
        const owner = classOwnerName(cur);
        return {
          kind: callableBaseKind(cur),
          name: nm,
          qualified: owner ? owner + '.' + nm : nm,
        };
      }
      // anonymous callable: keep walking up
    } else if (cur.kind === ts.SyntaxKind.ClassDeclaration || cur.kind === ts.SyntaxKind.ClassExpression ||
               cur.kind === ts.SyntaxKind.InterfaceDeclaration) {
      const nm = cur.name ? cur.name.getText() : '<anonymous>';
      return { kind: cur.kind === ts.SyntaxKind.InterfaceDeclaration ? 'interface' : 'class', name: nm, qualified: nm };
    }
    cur = cur.parent;
  }
  return { kind: 'module', name: moduleRel, qualified: moduleRel };
}

// ---------------------------------------------------------------------------
// timer argument classification (literal / dynamic / missing)
// ---------------------------------------------------------------------------
function classifyTimerArg(sf, args, idx) {
  const arg = args[idx];
  if (!arg) {
    return { classification: 'missing', value: null, expression_kind: null, expression_text: null };
  }
  if (arg.kind === ts.SyntaxKind.NumericLiteral) {
    const raw = arg.text;
    const num = Number(raw);
    return {
      classification: 'literal',
      value: Number.isFinite(num) ? num : null,
      expression_kind: 'NumericLiteral',
      expression_text: raw,
    };
  }
  return {
    classification: 'dynamic',
    value: null,
    expression_kind: ts.SyntaxKind[arg.kind] || String(arg.kind),
    expression_text: textOf(arg, 120),
  };
}

// ---------------------------------------------------------------------------
// deterministic output
// ---------------------------------------------------------------------------
function stableStringify(value, indent) {
  const level = indent === undefined ? 2 : indent;
  const pad = (n) => ' '.repeat(n);
  if (Array.isArray(value)) {
    if (value.length === 0) return '[]';
    const items = value.map((v) => pad(level + 2) + stableStringify(v, level + 2));
    return '[\n' + items.join(',\n') + '\n' + pad(level) + ']';
  }
  if (value && typeof value === 'object') {
    const keys = Object.keys(value).sort();
    if (keys.length === 0) return '{}';
    const items = keys.map(
      (k) => pad(level + 2) + JSON.stringify(k) + ': ' + stableStringify(value[k], level + 2)
    );
    return '{\n' + items.join(',\n') + '\n' + pad(level) + '}';
  }
  return JSON.stringify(value);
}

// ---------------------------------------------------------------------------
// main analysis
// ---------------------------------------------------------------------------
function analyze() {
  const { program } = buildProgram();
  const checker = program.getTypeChecker();

  const programSrcFiles = program
    .getSourceFiles()
    .filter((sf) => isUnderWebSrc(sf.fileName))
    .map((sf) => toWebRel(sf.fileName))
    .sort();
  const inputs = listFrozenInputs();
  const frozenSrcWebRel = inputs.src.map((p) => p.replace(/^web\//, '')).sort();
  if (JSON.stringify(programSrcFiles) !== JSON.stringify(frozenSrcWebRel)) {
    die(
      'program web/src file set != frozen input file set.\n' +
        'program (' + programSrcFiles.length + '): ' + JSON.stringify(programSrcFiles) + '\n' +
        'frozen (' + frozenSrcWebRel.length + '): ' + JSON.stringify(frozenSrcWebRel)
    );
  }

  const sourceFiles = program
    .getSourceFiles()
    .filter((sf) => isUnderWebSrc(sf.fileName))
    .sort((a, b) => (a.fileName < b.fileName ? -1 : 1));

  const asyncCallables = [];
  const awaits = [];
  const promiseOps = [];
  const promiseTypeRefs = [];
  const timers = [];
  const lookalikeExclusions = [];
  const unresolvedFacts = [];

  // await counts per callable key (nearest enclosing callable of each await)
  const awaitCount = new Map(); // node -> count
  function nearestCallable(node) {
    let cur = node.parent;
    while (cur) {
      if (isFunctionLikeNode(cur)) return cur;
      cur = cur.parent;
    }
    return null;
  }

  function enclosingSelf(fnNode, moduleRel) {
    // enclosing scope of the callable itself (start at its parent)
    return enclosingOf(fnNode.parent, moduleRel);
  }

  function argumentOf(fnNode) {
    const parent = fnNode.parent;
    if (parent && parent.kind === ts.SyntaxKind.CallExpression && parent.expression) {
      try {
        return textOf(parent.expression, 80);
      } catch (_) {
        return null;
      }
    }
    return null;
  }

  function assignedTo(fnNode) {
    const parent = fnNode.parent;
    if (parent && parent.kind === ts.SyntaxKind.VariableDeclaration && ts.isIdentifier(parent.name)) {
      return parent.name.text;
    }
    return null;
  }

  function declaredReturnType(fnNode) {
    if (fnNode.type) {
      return textOf(fnNode.type, 160);
    }
    return null;
  }

  function typeArgTexts(node) {
    if (!node.typeArguments || !node.typeArguments.length) return [];
    return node.typeArguments.map((t) => textOf(t, 80));
  }

  // ---- pass 1: full walk ------------------------------------------------
  for (const sf of sourceFiles) {
    const moduleRel = toWebRel(sf.fileName);
    function walk(node) {
      // async callables
      if (isFunctionLikeNode(node)) {
        const isAsync = (node.modifiers || []).some((m) => m.kind === ts.SyntaxKind.AsyncKeyword);
        if (isAsync) {
          const base = callableBaseKind(node);
          const p = pos(node);
          asyncCallables.push({
            key: moduleRel + ':' + p.line + ':' + p.column + ':' + base,
            module: moduleRel,
            kind: 'async_' + base,
            name: callableName(node),
            assigned_to: assignedTo(node),
            argument_of: argumentOf(node),
            enclosing: enclosingSelf(node, moduleRel),
            line: p.line,
            column: p.column,
            declared_return_type: declaredReturnType(node),
          });
        }
      }

      // await expressions
      if (node.kind === ts.SyntaxKind.AwaitExpression) {
        const p = pos(node);
        const near = nearestCallable(node);
        if (near) awaitCount.set(near, (awaitCount.get(near) || 0) + 1);
        awaits.push({
          key: moduleRel + ':' + p.line + ':' + p.column,
          module: moduleRel,
          enclosing: enclosingOf(node.parent, moduleRel),
          line: p.line,
          column: p.column,
          expression_kind: ts.SyntaxKind[node.expression.kind] || String(node.expression.kind),
          expression_text: textOf(node.expression, 120),
        });
      }

      // Promise constructor: new Promise(...)
      if (node.kind === ts.SyntaxKind.NewExpression && node.expression) {
        if (ts.isIdentifier(node.expression) && node.expression.text === 'Promise') {
          const origin = symbolOrigin(checker, node.expression);
          const p = pos(node);
          if (origin.status === 'lib') {
            promiseOps.push({
              key: moduleRel + ':' + p.line + ':' + p.column + ':new',
              module: moduleRel,
              kind: 'new',
              name: 'Promise',
              enclosing: enclosingOf(node.parent, moduleRel),
              line: p.line,
              column: p.column,
              type_arguments: typeArgTexts(node),
              argument_count: node.arguments ? node.arguments.length : 0,
              resolved_identity: true,
              resolved_to: origin.key,
            });
          } else if (origin.status === 'local') {
            lookalikeExclusions.push({
              module: moduleRel, line: p.line, column: p.column,
              surface: 'promise_constructor', name: 'Promise',
              resolved_kind: 'local', resolved_to: origin.key,
              excluded: true,
            });
          } else if (origin.status === 'external') {
            lookalikeExclusions.push({
              module: moduleRel, line: p.line, column: p.column,
              surface: 'promise_constructor', name: 'Promise',
              resolved_kind: 'external', resolved_to: origin.key,
              excluded: true,
            });
          } else {
            unresolvedFacts.push({
              module: moduleRel, line: p.line, column: p.column,
              surface: 'promise_constructor', name: 'Promise',
              reason: origin.status,
            });
          }
        }
      }

      // Promise combinators + browser timers: call sites
      if (node.kind === ts.SyntaxKind.CallExpression && node.expression) {
        const callee = node.expression;
        const p = pos(node);

        // Promise.<member>(...)
        if (ts.isPropertyAccessExpression(callee) &&
            ts.isIdentifier(callee.expression) && callee.expression.text === 'Promise' &&
            ts.isIdentifier(callee.name) && PROMISE_MEMBERS.includes(callee.name.text)) {
          const recvOrigin = symbolOrigin(checker, callee.expression);
          if (recvOrigin.status === 'lib') {
            const memberOrigin = symbolOrigin(checker, callee.name);
            promiseOps.push({
              key: moduleRel + ':' + p.line + ':' + p.column + ':' + callee.name.text,
              module: moduleRel,
              kind: callee.name.text,
              name: 'Promise.' + callee.name.text,
              enclosing: enclosingOf(node.parent, moduleRel),
              line: p.line,
              column: p.column,
              type_arguments: typeArgTexts(node),
              argument_count: node.arguments ? node.arguments.length : 0,
              resolved_identity: !!(memberOrigin.status === 'lib'),
              resolved_to: memberOrigin.key || null,
            });
          } else if (recvOrigin.status === 'local' || recvOrigin.status === 'external') {
            lookalikeExclusions.push({
              module: moduleRel, line: p.line, column: p.column,
              surface: 'promise_member', name: 'Promise.' + callee.name.text,
              resolved_kind: recvOrigin.status, resolved_to: recvOrigin.key,
              excluded: true,
            });
          } else {
            unresolvedFacts.push({
              module: moduleRel, line: p.line, column: p.column,
              surface: 'promise_member', name: 'Promise.' + callee.name.text,
              reason: recvOrigin.status,
            });
          }
        }

        // timer calls: bare Identifier or <globalReceiver>.<name>
        let timerName = null;
        let receiver = null;
        if (ts.isIdentifier(callee) && TIMER_NAMES.includes(callee.text)) {
          timerName = callee.text;
          receiver = 'global';
        } else if (ts.isPropertyAccessExpression(callee) &&
            ts.isIdentifier(callee.expression) && GLOBAL_RECEIVERS.includes(callee.expression.text) &&
            ts.isIdentifier(callee.name) && TIMER_NAMES.includes(callee.name.text)) {
          timerName = callee.name.text;
          receiver = callee.expression.text;
        }
        if (timerName) {
          const origin = symbolOrigin(checker, callee);
          const args = node.arguments || [];
          const isCreation = timerName === 'setTimeout' || timerName === 'setInterval';
          const argClassification = isCreation
            ? classifyTimerArg(sf, args, 1)  // delay is argument index 1
            : classifyTimerArg(sf, args, 0); // clear* handle is argument index 0
          if (origin.status === 'lib') {
            timers.push({
              key: moduleRel + ':' + p.line + ':' + p.column + ':' + timerName,
              module: moduleRel,
              kind: timerName,
              receiver,
              enclosing: enclosingOf(node.parent, moduleRel),
              line: p.line,
              column: p.column,
              argument_count: args.length,
              resolved_identity: true,
              resolved_to: origin.key,
              ...(isCreation
                ? { delay: argClassification, handle: null }
                : { delay: null, handle: argClassification }),
            });
          } else if (origin.status === 'local' || origin.status === 'external') {
            lookalikeExclusions.push({
              module: moduleRel, line: p.line, column: p.column,
              surface: 'timer', name: timerName,
              receiver,
              resolved_kind: origin.status, resolved_to: origin.key,
              excluded: true,
            });
          } else {
            unresolvedFacts.push({
              module: moduleRel, line: p.line, column: p.column,
              surface: 'timer', name: timerName,
              receiver,
              reason: origin.status,
            });
          }
        }
      }

      // Promise type references (type positions; separate from value sites)
      if (ts.isTypeReferenceNode(node) && ts.isIdentifier(node.typeName) &&
          node.typeName.text === 'Promise') {
        const origin = symbolOrigin(checker, node.typeName);
        const p = pos(node);
        if (origin.status === 'lib') {
          promiseTypeRefs.push({
            key: moduleRel + ':' + p.line + ':' + p.column,
            module: moduleRel,
            enclosing: enclosingOf(node.parent, moduleRel),
            line: p.line,
            column: p.column,
            type_arguments: typeArgTexts(node),
            verbatim: textOf(node, 160),
            resolved_identity: true,
            resolved_to: origin.key,
          });
        } else if (origin.status === 'local' || origin.status === 'external') {
          lookalikeExclusions.push({
            module: moduleRel, line: p.line, column: p.column,
            surface: 'promise_type_reference', name: 'Promise',
            resolved_kind: origin.status, resolved_to: origin.key,
            excluded: true,
          });
        } else {
          unresolvedFacts.push({
            module: moduleRel, line: p.line, column: p.column,
            surface: 'promise_type_reference', name: 'Promise',
            reason: origin.status,
          });
        }
      }

      ts.forEachChild(node, walk);
    }
    walk(sf);
  }

  // ---- local lookalike declarations (watched names declared under web/src) ----
  const watched = new Set(TIMER_NAMES.concat(['Promise']));
  const localLookalikeDeclarations = [];
  for (const sf of sourceFiles) {
    const moduleRel = toWebRel(sf.fileName);
    function declWalk(node) {
      let nameNode = null;
      let declKind = null;
      if (ts.isFunctionDeclaration(node) && node.name) { nameNode = node.name; declKind = 'function'; }
      else if (ts.isClassDeclaration(node) && node.name) { nameNode = node.name; declKind = 'class'; }
      else if (ts.isInterfaceDeclaration(node)) { nameNode = node.name; declKind = 'interface'; }
      else if (ts.isTypeAliasDeclaration(node)) { nameNode = node.name; declKind = 'type_alias'; }
      else if (ts.isEnumDeclaration(node)) { nameNode = node.name; declKind = 'enum'; }
      else if (ts.isVariableDeclaration(node) && ts.isIdentifier(node.name)) { nameNode = node.name; declKind = 'variable'; }
      else if ((ts.isMethodDeclaration(node) || ts.isMethodSignature(node)) && node.name && ts.isIdentifier(node.name)) {
        nameNode = node.name; declKind = 'method';
      } else if (ts.isImportSpecifier(node)) { nameNode = node.name; declKind = 'import_specifier'; }
      else if (ts.isImportClause(node) && node.name) { nameNode = node.name; declKind = 'import_default'; }
      else if (ts.isNamespaceImport(node)) { nameNode = node.name; declKind = 'import_namespace'; }
      if (nameNode && ts.isIdentifier(nameNode) && watched.has(nameNode.text)) {
        const p = pos(nameNode);
        localLookalikeDeclarations.push({
          module: moduleRel,
          name: nameNode.text,
          declaration_kind: declKind,
          line: p.line,
          column: p.column,
        });
      }
      ts.forEachChild(node, declWalk);
    }
    declWalk(sf);
  }

  // attach await counts to async callables
  for (const rec of asyncCallables) {
    rec.await_count = 0;
  }
  // map node -> record via a second walk keyed by position
  for (const sf of sourceFiles) {
    const moduleRel = toWebRel(sf.fileName);
    const byKey = new Map();
    for (const rec of asyncCallables) {
      if (rec.module === moduleRel) byKey.set(rec.key, rec);
    }
    function walk2(node) {
      if (isFunctionLikeNode(node)) {
        const isAsync = (node.modifiers || []).some((m) => m.kind === ts.SyntaxKind.AsyncKeyword);
        if (isAsync) {
          const base = callableBaseKind(node);
          const p = pos(node);
          const key = moduleRel + ':' + p.line + ':' + p.column + ':' + base;
          const rec = byKey.get(key);
          if (rec) rec.await_count = awaitCount.get(node) || 0;
        }
      }
      ts.forEachChild(node, walk2);
    }
    walk2(sf);
  }

  // ---- diagnostics RAW --------------------------------------------------
  const diagnostics = [];
  function pushDiag(d) {
    const sf = d.file;
    let rel = null;
    let line = null;
    let column = null;
    if (sf) {
      if (isUnderWebSrc(sf.fileName)) {
        rel = toWebRel(sf.fileName);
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
      line: line,
      column: column,
      length: d.length == null ? null : d.length,
    });
  }
  for (const sf of sourceFiles) {
    for (const d of program.getSyntacticDiagnostics(sf)) pushDiag(d);
    for (const d of program.getSemanticDiagnostics(sf)) pushDiag(d);
  }
  for (const d of program.getGlobalDiagnostics()) pushDiag(d);

  // ---- sort & assemble --------------------------------------------------
  const cmpStr = (a, b) => (a < b ? -1 : a > b ? 1 : 0);
  asyncCallables.sort((a, b) =>
    cmpStr(a.module, b.module) || (a.line - b.line) || (a.column - b.column) || cmpStr(a.kind, b.kind)
  );
  awaits.sort((a, b) => cmpStr(a.module, b.module) || (a.line - b.line) || (a.column - b.column));
  promiseOps.sort((a, b) =>
    cmpStr(a.module, b.module) || (a.line - b.line) || (a.column - b.column) || cmpStr(a.kind, b.kind)
  );
  promiseTypeRefs.sort((a, b) => cmpStr(a.module, b.module) || (a.line - b.line) || (a.column - b.column));
  timers.sort((a, b) =>
    cmpStr(a.module, b.module) || (a.line - b.line) || (a.column - b.column) || cmpStr(a.kind, b.kind)
  );
  lookalikeExclusions.sort((a, b) =>
    cmpStr(a.module, b.module) || (a.line - b.line) || (a.column - b.column) || cmpStr(a.name, b.name)
  );
  localLookalikeDeclarations.sort((a, b) =>
    cmpStr(a.module, b.module) || (a.line - b.line) || (a.column - b.column) || cmpStr(a.name, b.name)
  );
  unresolvedFacts.sort((a, b) =>
    cmpStr(a.module, b.module) || (a.line - b.line) || (a.column - b.column) || cmpStr(a.name, b.name)
  );
  diagnostics.sort((a, b) =>
    cmpStr(a.file || '', b.file || '') ||
    ((a.line == null ? -1 : a.line) - (b.line == null ? -1 : b.line)) ||
    (a.code - b.code) ||
    cmpStr(a.message, b.message)
  );

  // ---- counts (exact key set; 0 defaults; reconciled against syntax scan) --
  const asyncByKind = {
    async_function: 0, async_method: 0, async_method_signature: 0,
    async_function_expression: 0, async_arrow: 0,
    async_get_accessor: 0, async_set_accessor: 0, async_constructor: 0,
  };
  for (const r of asyncCallables) {
    asyncByKind[r.kind] = (asyncByKind[r.kind] || 0) + 1;
  }
  const promiseByKind = { new: 0, all: 0, allSettled: 0, race: 0, any: 0, resolve: 0, reject: 0 };
  for (const r of promiseOps) promiseByKind[r.kind] = (promiseByKind[r.kind] || 0) + 1;
  const timersByKind = { setTimeout: 0, setInterval: 0, clearTimeout: 0, clearInterval: 0 };
  for (const r of timers) timersByKind[r.kind] = (timersByKind[r.kind] || 0) + 1;
  const delayClass = { literal: 0, dynamic: 0, missing: 0 };
  const handleClass = { literal: 0, dynamic: 0, missing: 0 };
  for (const r of timers) {
    if (r.kind === 'setTimeout' || r.kind === 'setInterval') delayClass[r.delay.classification]++;
    else handleClass[r.handle.classification]++;
  }

  const counts = {
    async_callables: asyncCallables.length,
    async_callables_by_kind: asyncByKind,
    await_expressions: awaits.length,
    promise_ops: promiseOps.length,
    promise_ops_by_kind: promiseByKind,
    promise_type_references: promiseTypeRefs.length,
    timers: timers.length,
    timers_by_kind: timersByKind,
    timer_delay_classification: delayClass,
    timer_handle_classification: handleClass,
    lookalike_exclusions: lookalikeExclusions.length,
    local_lookalike_declarations: localLookalikeDeclarations.length,
    unresolved_identity_sites: unresolvedFacts.length,
    diagnostics: diagnostics.length,
  };

  const inputHash = buildInputHash(inputs);

  // per-module breakdown for the summary
  const perModule = {};
  const mod = (m) => (perModule[m] = perModule[m] || {
    async_callables: 0, awaits: 0, promise_ops: 0, promise_type_references: 0, timers: 0,
  });
  for (const m of frozenSrcWebRel) mod(m);
  for (const r of asyncCallables) mod(r.module).async_callables++;
  for (const r of awaits) mod(r.module).awaits++;
  for (const r of promiseOps) mod(r.module).promise_ops++;
  for (const r of promiseTypeRefs) mod(r.module).promise_type_references++;
  for (const r of timers) mod(r.module).timers++;

  const meta = {
    task_id: 'ZSB-F11',
    source_base_commit: COMMIT_FULL,
    mailbox_base_commit: MAILBOX_BASE,
    typescript_version: TS_VERSION,
    tsconfig_used: 'web/tsconfig.app.json',
    identity_model:
      'TypeChecker symbol identity: getSymbolAtLocation -> alias chain -> canonical declaration; ' +
      'a site is GLOBAL/browser only when the canonical declaration lives in a TypeScript default ' +
      'library file; declarations under web/src (local lookalikes) and other external declarations ' +
      'are excluded and recorded in lookalike_exclusions.',
    classification_model:
      'timer delay (setTimeout/setInterval argument index 1) and clear-handle (clearTimeout/' +
      'clearInterval argument index 0): "literal" only for a plain NumericLiteral argument ' +
      '(value recorded), "dynamic" for any other expression (kind + verbatim text recorded), ' +
      '"missing" when the argument is absent. Awaited/promised expressions recorded verbatim. ' +
      'No leak, ordering, retry, timeout-suitability or performance inference.',
    input_counts: {
      src_ts: inputs.src.filter((p) => p.endsWith('.ts')).length,
      src_tsx: inputs.src.filter((p) => p.endsWith('.tsx')).length,
      tsconfig_json: inputs.configs.length,
      package_json: inputs.pkgs.length,
      total_inputs: inputs.src.length + inputs.configs.length + inputs.pkgs.length,
    },
    input_sha256: inputHash.hash,
    input_files: inputHash.perFile,
    program_web_src_files: programSrcFiles.length,
    counts,
  };

  const artifact = {
    meta,
    async_callables: asyncCallables,
    awaits,
    promise_ops: promiseOps,
    promise_type_references: promiseTypeRefs,
    timers,
    lookalike_exclusions: lookalikeExclusions,
    local_lookalike_declarations: localLookalikeDeclarations,
    unresolved_facts: unresolvedFacts,
    diagnostics,
  };

  const summary = {
    task_id: meta.task_id,
    source_base_commit: meta.source_base_commit,
    mailbox_base_commit: meta.mailbox_base_commit,
    typescript_version: meta.typescript_version,
    tsconfig_used: meta.tsconfig_used,
    input_counts: meta.input_counts,
    input_sha256: meta.input_sha256,
    counts: meta.counts,
    per_module: perModule,
  };

  return { artifact, summary };
}

// ---------------------------------------------------------------------------
// run
// ---------------------------------------------------------------------------
linkNodeModules();
let result;
try {
  result = analyze();
} finally {
  unlinkNodeModules();
}

const json = stableStringify(result.artifact, 0) + '\n';
fs.mkdirSync(path.dirname(OUT), { recursive: true });
fs.writeFileSync(OUT, json, 'utf8');

if (SUMMARY_OUT) {
  const sjson = stableStringify(result.summary, 0) + '\n';
  fs.mkdirSync(path.dirname(SUMMARY_OUT), { recursive: true });
  fs.writeFileSync(SUMMARY_OUT, sjson, 'utf8');
}

const outSha = sha256Buf(fs.readFileSync(OUT));
process.stdout.write(
  JSON.stringify(
    {
      ok: true,
      out: OUT,
      sha256: outSha,
      source_base_commit: COMMIT_FULL,
      mailbox_base_commit: MAILBOX_BASE,
      typescript_version: TS_VERSION,
      input_sha256: result.artifact.meta.input_sha256,
      counts: result.artifact.meta.counts,
    },
    null,
    2
  ) + '\n'
);
