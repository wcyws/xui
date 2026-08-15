#!/usr/bin/env node
/*
 * ZSB-F11 - INDEPENDENT syntax scan (second pass, different method).
 *
 * This scanner deliberately does NOT build a Program or a TypeChecker. It
 * parses each frozen web/src .ts/.tsx file standalone with the same frozen
 * typescript compiler (createSourceFile, no type resolution) and counts the
 * same surface categories using pure syntax plus a lexical scope model:
 *
 *   - a candidate timer/Promise site (call of setTimeout/setInterval/
 *     clearTimeout/clearInterval, `new Promise`, `Promise.<member>`, or a
 *     `Promise` type reference) is counted only when NO lexically enclosing
 *     scope declares the same name (function/variable/parameter/class/
 *     interface/type-alias/enum/import binding). A shadowing local
 *     declaration makes the site a lookalike exclusion - locally declared
 *     functions with the same names are NOT global timer sites.
 *   - timer delay/handle classification follows the exact same rule as the
 *     compiler-aware analyzer: plain NumericLiteral -> literal (value),
 *     any other expression -> dynamic, absent -> missing.
 *
 * Its counts are reconciled against the compiler-aware analyzer counts by
 * run.sh; any difference fails the proof.
 *
 * Provenance gate identical to analyze.mjs (HEAD == -source-commit, clean
 * tree); on failure: exit 1, NO output written.
 *
 * Usage:
 *   node scan-syntax.mjs -source <checkout-dir> -source-commit <sha> \
 *     -node-modules <external-node_modules-dir> -out <scan.json>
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
const OUT = args.out;

function die(msg) {
  process.stderr.write('ZSB-F11-scan ERROR: ' + msg + '\n');
  process.exit(1);
}

if (!SOURCE || !SOURCE_COMMIT || !NODE_MODULES || !OUT) {
  die('missing required args. Need: -source, -source-commit, -node-modules, -out');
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
// git helpers + PROVENANCE GATE (identical semantics to analyze.mjs)
// ---------------------------------------------------------------------------
function git(gitArgs) {
  return execFileSync('git', ['-C', SOURCE].concat(gitArgs), {
    encoding: 'utf8',
    maxBuffer: 64 * 1024 * 1024,
  }).trim();
}
function provenanceGate() {
  let inside;
  try {
    inside = git(['rev-parse', '--is-inside-work-tree']);
  } catch (e) {
    die('provenance gate: not a git work tree (-source=' + SOURCE + '): ' + e.message);
  }
  if (inside !== 'true') die('provenance gate: -source is not inside a git work tree');
  let declaredFull;
  try {
    declaredFull = git(['rev-parse', SOURCE_COMMIT + '^{commit}']);
  } catch (e) {
    die('provenance gate: -source-commit ' + SOURCE_COMMIT + ' is not a valid commit: ' + e.message);
  }
  const head = git(['rev-parse', 'HEAD']);
  if (head !== declaredFull) {
    die('provenance gate: HEAD ' + head + ' != declared ' + declaredFull);
  }
  const status = execFileSync('git', ['-C', SOURCE, 'status', '--porcelain'], { encoding: 'utf8' });
  if (status.trim() !== '') die('provenance gate: working tree not clean');
  return declaredFull;
}
const COMMIT_FULL = provenanceGate();

// ---------------------------------------------------------------------------
// frozen input enumeration (git object store)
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
  const pkgs = all.filter((p) => p === 'web/package.json' || p === 'web/package-lock.json').sort();
  return { src, configs, pkgs };
}
const inputs = listFrozenInputs();
const frozenSrcWebRel = inputs.src.map((p) => p.replace(/^web\//, '')).sort();

// verify the working tree files match the frozen blobs (gate already proved
// HEAD + clean, so disk content is the frozen content; hash-assert anyway)
for (const repoRel of inputs.src) {
  const webRel = repoRel.replace(/^web\//, '');
  const disk = fs.readFileSync(path.join(SOURCE, 'web', webRel));
  if (sha256Buf(disk) !== sha256Buf(gitBlob(repoRel))) {
    die('working tree file does not match frozen blob: web/' + webRel);
  }
}

// ---------------------------------------------------------------------------
// syntax helpers
// ---------------------------------------------------------------------------
const TIMER_NAMES = ['setTimeout', 'setInterval', 'clearTimeout', 'clearInterval'];
const PROMISE_MEMBERS = ['all', 'allSettled', 'race', 'any', 'resolve', 'reject'];
const GLOBAL_RECEIVERS = ['window', 'globalThis', 'self'];
const WATCHED_NAMES = new Set(TIMER_NAMES.concat(['Promise']));

function isFunctionLikeNode(node) {
  return ts.isFunctionLike ? ts.isFunctionLike(node) : !!node && [
    ts.SyntaxKind.FunctionDeclaration, ts.SyntaxKind.FunctionExpression,
    ts.SyntaxKind.ArrowFunction, ts.SyntaxKind.MethodDeclaration,
    ts.SyntaxKind.MethodSignature, ts.SyntaxKind.GetAccessor,
    ts.SyntaxKind.SetAccessor, ts.SyntaxKind.Constructor,
  ].includes(node.kind);
}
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

// collect binding names introduced by an import declaration
function importBindingNames(node, into) {
  if (node.importClause) {
    if (node.importClause.name) into.add(node.importClause.name.text);
    const nb = node.importClause.namedBindings;
    if (nb) {
      if (nb.kind === ts.SyntaxKind.NamespaceImport) into.add(nb.name.text);
      else if (nb.kind === ts.SyntaxKind.NamedImports) {
        for (const sp of nb.elements) into.add(sp.name.text);
      }
    }
  }
}

// collect the names declared DIRECTLY in a statement list (block-like scope)
function collectStatementDeclarations(statements, into) {
  for (const st of statements) {
    if (!st) continue;
    switch (st.kind) {
      case ts.SyntaxKind.FunctionDeclaration:
        if (st.name) into.add(st.name.text);
        break;
      case ts.SyntaxKind.ClassDeclaration:
        if (st.name) into.add(st.name.text);
        break;
      case ts.SyntaxKind.InterfaceDeclaration:
      case ts.SyntaxKind.TypeAliasDeclaration:
      case ts.SyntaxKind.EnumDeclaration:
      case ts.SyntaxKind.ModuleDeclaration:
        if (st.name && ts.isIdentifier(st.name)) into.add(st.name.text);
        break;
      case ts.SyntaxKind.VariableStatement:
        for (const d of st.declarationList.declarations) {
          collectBindingPatternNames(d.name, into, !(ts.getCombinedNodeFlags(d) & ts.NodeFlags.Let) &&
            !(ts.getCombinedNodeFlags(d) & ts.NodeFlags.Const));
        }
        break;
      case ts.SyntaxKind.ImportDeclaration:
        importBindingNames(st, into);
        break;
      default:
        break;
    }
  }
}
function collectBindingPatternNames(name, into, isVar) {
  if (ts.isIdentifier(name)) {
    into.add(name.text);
    return;
  }
  if (isVar) return; // destructuring only tracked for let/const simplicity
  if (ts.isObjectBindingPattern(name) || ts.isArrayBindingPattern(name)) {
    for (const el of name.elements) {
      if (ts.isBindingElement(el) && ts.isIdentifier(el.name)) into.add(el.name.text);
    }
  }
}
// var declarations hoist to the nearest function scope: collect them from
// all descendants without crossing nested function-likes
function collectVarNamesDeep(node, into) {
  for (const child of node.getChildren()) { // getChildren stays within this file
    if (isFunctionLikeNode(child) || child.kind === ts.SyntaxKind.ClassDeclaration) continue;
    if (child.kind === ts.SyntaxKind.VariableDeclarationList &&
        !(child.flags & ts.NodeFlags.Let) && !(child.flags & ts.NodeFlags.Const)) {
      for (const d of child.declarations) {
        if (ts.isIdentifier(d.name)) into.add(d.name.text);
      }
    }
    collectVarNamesDeep(child, into);
  }
}

function pos(sf, node) {
  const lc = ts.getLineAndCharacterOfPosition(sf, node.getStart(sf));
  return { line: lc.line + 1, column: lc.character + 1 };
}
function textOf(sf, node, cap) {
  let t = node.getText(sf).replace(/\s+/g, ' ');
  const limit = cap || 120;
  return t.length > limit ? t.slice(0, limit) + '...<truncated>' : t;
}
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
    expression_text: textOf(sf, arg, 120),
  };
}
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
// scan
// ---------------------------------------------------------------------------
const asyncByKind = {
  async_function: 0, async_method: 0, async_method_signature: 0,
  async_function_expression: 0, async_arrow: 0,
  async_get_accessor: 0, async_set_accessor: 0, async_constructor: 0,
};
const promiseByKind = { new: 0, all: 0, allSettled: 0, race: 0, any: 0, resolve: 0, reject: 0 };
const timersByKind = { setTimeout: 0, setInterval: 0, clearTimeout: 0, clearInterval: 0 };
const delayClass = { literal: 0, dynamic: 0, missing: 0 };
const handleClass = { literal: 0, dynamic: 0, missing: 0 };
const lookalikeExclusions = [];
const localLookalikeDeclarations = [];
let asyncCount = 0;
let awaitCount = 0;
let promiseOpsCount = 0;
let promiseTypeRefCount = 0;
let timersCount = 0;

for (const webRel of frozenSrcWebRel) {
  const abs = path.join(SOURCE, 'web', webRel);
  const text = fs.readFileSync(abs, 'utf8');
  const sf = ts.createSourceFile(
    abs, text, ts.ScriptTarget.ES2023, true,
    webRel.endsWith('.tsx') ? ts.LanguageVariant.JSX : ts.LanguageVariant.Standard
  );

  // scope stack: each entry is a Set of names declared in that lexical scope
  function shadowed(scopes, name) {
    for (const s of scopes) if (s.has(name)) return true;
    return false;
  }
  function scopeDeclarationsFor(node) {
    const into = new Set();
    if (node.kind === ts.SyntaxKind.SourceFile) {
      collectStatementDeclarations(sf.statements, into);
    } else if (isFunctionLikeNode(node)) {
      if (node.name && ts.isIdentifier(node.name)) into.add(node.name.text); // function expr self-reference
      for (const p of node.parameters || []) collectBindingPatternNames(p.name, into, false);
      if (node.typeParameters) {
        for (const tp of node.typeParameters) if (ts.isIdentifier(tp.name)) into.add(tp.name.text);
      }
      if (node.body) collectVarNamesDeep(node.body, into);
    } else if (node.kind === ts.SyntaxKind.Block || node.kind === ts.SyntaxKind.ModuleBlock) {
      collectStatementDeclarations(node.statements, into);
    } else if (node.kind === ts.SyntaxKind.CaseBlock) {
      for (const cs of node.clauses) collectStatementDeclarations(cs.statements, into);
    } else if (node.kind === ts.SyntaxKind.ForStatement ||
               node.kind === ts.SyntaxKind.ForInStatement ||
               node.kind === ts.SyntaxKind.ForOfStatement) {
      const init = node.initializer;
      if (init && init.kind === ts.SyntaxKind.VariableDeclarationList) {
        for (const d of init.declarations) collectBindingPatternNames(d.name, into, false);
      }
    } else if (node.kind === ts.SyntaxKind.CatchClause) {
      if (node.variableDeclaration && ts.isIdentifier(node.variableDeclaration.name)) {
        into.add(node.variableDeclaration.name.text);
      }
    }
    return into;
  }
  function createsScope(node) {
    return node.kind === ts.SyntaxKind.SourceFile ||
      node.kind === ts.SyntaxKind.Block ||
      node.kind === ts.SyntaxKind.ModuleBlock ||
      node.kind === ts.SyntaxKind.CaseBlock ||
      node.kind === ts.SyntaxKind.ForStatement ||
      node.kind === ts.SyntaxKind.ForInStatement ||
      node.kind === ts.SyntaxKind.ForOfStatement ||
      node.kind === ts.SyntaxKind.CatchClause ||
      isFunctionLikeNode(node);
  }

  function walk(node, scopes) {
    let stack = scopes;
    if (createsScope(node)) {
      stack = scopes.concat([scopeDeclarationsFor(node)]);
    }

    // async callables
    if (isFunctionLikeNode(node)) {
      const isAsync = (node.modifiers || []).some((m) => m.kind === ts.SyntaxKind.AsyncKeyword);
      if (isAsync) {
        const kind = 'async_' + callableBaseKind(node);
        asyncByKind[kind] = (asyncByKind[kind] || 0) + 1;
        asyncCount++;
      }
    }

    // awaits
    if (node.kind === ts.SyntaxKind.AwaitExpression) awaitCount++;

    // new Promise
    if (node.kind === ts.SyntaxKind.NewExpression && node.expression &&
        ts.isIdentifier(node.expression) && node.expression.text === 'Promise') {
      const p = pos(sf, node);
      if (shadowed(stack, 'Promise')) {
        lookalikeExclusions.push({
          module: webRel, line: p.line, column: p.column,
          surface: 'promise_constructor', name: 'Promise', reason: 'lexically-shadowed',
        });
      } else {
        promiseByKind.new++;
        promiseOpsCount++;
      }
    }

    // calls: Promise.<member> and timers
    if (node.kind === ts.SyntaxKind.CallExpression && node.expression) {
      const callee = node.expression;
      const p = pos(sf, node);
      if (ts.isPropertyAccessExpression(callee) &&
          ts.isIdentifier(callee.expression) && callee.expression.text === 'Promise' &&
          ts.isIdentifier(callee.name) && PROMISE_MEMBERS.includes(callee.name.text)) {
        if (shadowed(stack, 'Promise')) {
          lookalikeExclusions.push({
            module: webRel, line: p.line, column: p.column,
            surface: 'promise_member', name: 'Promise.' + callee.name.text, reason: 'lexically-shadowed',
          });
        } else {
          promiseByKind[callee.name.text]++;
          promiseOpsCount++;
        }
      }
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
        const args = node.arguments || [];
        const isCreation = timerName === 'setTimeout' || timerName === 'setInterval';
        const argClassification = isCreation
          ? classifyTimerArg(sf, args, 1)
          : classifyTimerArg(sf, args, 0);
        if (shadowed(stack, timerName) || (receiver !== 'global' && shadowed(stack, receiver))) {
          lookalikeExclusions.push({
            module: webRel, line: p.line, column: p.column,
            surface: 'timer', name: timerName, receiver, reason: 'lexically-shadowed',
          });
        } else {
          timersByKind[timerName]++;
          timersCount++;
          if (isCreation) delayClass[argClassification.classification]++;
          else handleClass[argClassification.classification]++;
        }
      }
    }

    // Promise type references
    if (ts.isTypeReferenceNode(node) && ts.isIdentifier(node.typeName) &&
        node.typeName.text === 'Promise') {
      const p = pos(sf, node);
      if (shadowed(stack, 'Promise')) {
        lookalikeExclusions.push({
          module: webRel, line: p.line, column: p.column,
          surface: 'promise_type_reference', name: 'Promise', reason: 'lexically-shadowed',
        });
      } else {
        promiseTypeRefCount++;
      }
    }

    // local lookalike declarations (watched names)
    {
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
      if (nameNode && ts.isIdentifier(nameNode) && WATCHED_NAMES.has(nameNode.text)) {
        const p = pos(sf, nameNode);
        localLookalikeDeclarations.push({
          module: webRel, name: nameNode.text, declaration_kind: declKind, line: p.line, column: p.column,
        });
      }
    }

    for (const child of node.getChildren()) walk(child, stack);
  }
  walk(sf, []);
}

const cmpStr = (a, b) => (a < b ? -1 : a > b ? 1 : 0);
lookalikeExclusions.sort((a, b) =>
  cmpStr(a.module, b.module) || (a.line - b.line) || (a.column - b.column) || cmpStr(a.name, b.name)
);
localLookalikeDeclarations.sort((a, b) =>
  cmpStr(a.module, b.module) || (a.line - b.line) || (a.column - b.column) || cmpStr(a.name, b.name)
);

const counts = {
  async_callables: asyncCount,
  async_callables_by_kind: asyncByKind,
  await_expressions: awaitCount,
  promise_ops: promiseOpsCount,
  promise_ops_by_kind: promiseByKind,
  promise_type_references: promiseTypeRefCount,
  timers: timersCount,
  timers_by_kind: timersByKind,
  timer_delay_classification: delayClass,
  timer_handle_classification: handleClass,
  lookalike_exclusions: lookalikeExclusions.length,
  local_lookalike_declarations: localLookalikeDeclarations.length,
};

const result = {
  meta: {
    task_id: 'ZSB-F11',
    method: 'independent-syntax-scan',
    source_base_commit: COMMIT_FULL,
    typescript_version: TS_VERSION,
    model:
      'standalone createSourceFile parse per frozen file (no Program, no TypeChecker); ' +
      'lookalike exclusion by lexical scope shadowing; identical literal/dynamic/missing ' +
      'timer argument rule as the compiler-aware analyzer.',
    files_scanned: frozenSrcWebRel.length,
  },
  counts,
  lookalike_exclusions: lookalikeExclusions,
  local_lookalike_declarations: localLookalikeDeclarations,
};

fs.mkdirSync(path.dirname(OUT), { recursive: true });
fs.writeFileSync(OUT, stableStringify(result, 0) + '\n', 'utf8');
process.stdout.write(JSON.stringify({ ok: true, out: OUT, counts }, null, 2) + '\n');
