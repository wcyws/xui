#!/usr/bin/env node
/*
 * ZSB-E14 - React hook and dependency-array inventory.
 *
 * Builds a TypeScript Program (frozen compiler, frozen web tsconfig + lockfile;
 * the compiler is supplied via an EXTERNAL node_modules and is never written
 * into the repo) and produces a deterministic, symbol-resolved inventory of
 * React hook call sites under `web/src`:
 *
 *   - React built-in hooks: useState, useReducer, useEffect, useLayoutEffect,
 *     useMemo, useCallback, useRef, useContext (per the frozen task package).
 *   - Local custom hooks: `use*` functions declared under `web/src`.
 *   - Other external `use*` calls (e.g. react-router-dom's useParams) are
 *     recorded in a separate fact bucket; nothing is guessed.
 *
 * Every hook call is resolved by SYMBOL IDENTITY through the TypeChecker
 * (`getSymbolAtLocation` -> `getAliasedSymbol` -> canonical declaration),
 * never by name matching. The `use[A-Z0-9]` callee check is only the
 * mechanical CANDIDATE filter; classification happens on the resolved symbol.
 *
 * For each call site the tool mechanically records: enclosing declaration,
 * assigned binding, and dependency-array facts (literal elements with resolved
 * identities; spread / non-literal / missing recorded as facts). No dependency
 * completeness, rendering or performance judgment is made.
 *
 * Provenance gate (mandatory, BEFORE any analysis or artifact write):
 *   1. -source is inside a git work tree;
 *   2. `git rev-parse HEAD` equals the declared -source-commit;
 *   3. `git status --porcelain` is empty.
 * On any failure it exits 1 and writes NO artifact.
 *
 * Stop conditions honored: any candidate hook call whose symbol identity
 * cannot be resolved, or any blocking (error) TypeScript diagnostic, aborts
 * the run (exit 1, no artifact).
 *
 * Usage:
 *   node analyze.js \
 *     -source <analyzed-checkout-dir> \
 *     -source-commit <full-or-short-sha> \
 *     -node-modules <external-node_modules-dir> \
 *     -out-json <output-json-path> \
 *     -out-tsv <output-tsv-path>
 */
'use strict';

const fs = require('fs');
const path = require('path');
const crypto = require('crypto');
const { execFileSync } = require('child_process');

// React built-in hooks exactly as listed by the frozen task package (issue #451).
const REACT_BUILTIN_HOOKS = [
  'useState',
  'useReducer',
  'useEffect',
  'useLayoutEffect',
  'useMemo',
  'useCallback',
  'useRef',
  'useContext',
];
// Built-ins whose React signature carries a dependency array at argument
// index 1; used ONLY to classify a non-literal argument there as "dynamic".
const DEP_CONVENTION_HOOKS = new Set([
  'useEffect',
  'useLayoutEffect',
  'useMemo',
  'useCallback',
]);
// Mechanical candidate filter (classification is always by symbol identity).
const CANDIDATE_RE = /^use[A-Z0-9]/;
const PINNED_TS_VERSION = '5.6.3';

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
const OUT_JSON = args['out-json'];
const OUT_TSV = args['out-tsv'];

function die(msg) {
  process.stderr.write('ZSB-E14 ERROR: ' + msg + '\n');
  process.exit(1);
}

if (!SOURCE || !SOURCE_COMMIT || !NODE_MODULES || !OUT_JSON || !OUT_TSV) {
  die(
    'missing required args. Need: -source, -source-commit, -node-modules, -out-json, -out-tsv.\n' +
      '  node analyze.js -source <checkout> -source-commit <sha> -node-modules <dir>' +
      ' -out-json <file> -out-tsv <file>'
  );
}

const tsPath = path.join(NODE_MODULES, 'typescript');
let ts;
try {
  ts = require(tsPath);
} catch (e) {
  die('cannot load typescript from ' + tsPath + ': ' + e.message);
}
if (ts.version !== PINNED_TS_VERSION) {
  die(
    'typescript version ' + ts.version + ' != pinned frozen version ' + PINNED_TS_VERSION
  );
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
// PROVENANCE GATE (mandatory, runs before any analysis / artifact)
// ---------------------------------------------------------------------------
function provenanceGate() {
  // (1) inside a work tree
  let inside;
  try {
    inside = git(['rev-parse', '--is-inside-work-tree']);
  } catch (e) {
    die('provenance gate: not a git work tree (-source=' + SOURCE + '): ' + e.message);
  }
  if (inside !== 'true') {
    die('provenance gate: -source is not inside a git work tree');
  }

  // resolve declared commit to full sha via the same object database
  let declaredFull;
  try {
    declaredFull = git(['rev-parse', SOURCE_COMMIT + '^{commit}']);
  } catch (e) {
    die('provenance gate: -source-commit ' + SOURCE_COMMIT + ' is not a valid commit: ' + e.message);
  }

  // (2) HEAD == declared commit
  const head = git(['rev-parse', 'HEAD']);
  if (head !== declaredFull) {
    die(
      'provenance gate: HEAD ' + head + ' != declared ' + declaredFull +
        ' (-source-commit ' + SOURCE_COMMIT + ')'
    );
  }

  // (3) working tree clean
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
  let r = path.relative(WEB_DIR, absPath);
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

// package name for a declaration file under some node_modules tree, else null
function packageNameOf(fileName) {
  const parts = fileName.split('/');
  const idx = parts.lastIndexOf('node_modules');
  if (idx === -1 || idx + 1 >= parts.length) return null;
  let pkg = parts[idx + 1];
  if (pkg.startsWith('@') && idx + 2 < parts.length) pkg = pkg + '/' + parts[idx + 2];
  return pkg;
}

// ---------------------------------------------------------------------------
// frozen input enumeration + hashing (read from the git object store at HEAD)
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
  // sha256 over sorted "webRelativePath\n<file-sha256>\n"
  const records = [];
  for (const repoRel of inputs.src.concat(inputs.configs, inputs.pkgs)) {
    const webRel = repoRel.replace(/^web\//, '');
    records.push({ webRel: webRel, sha: sha256Buf(gitBlob(repoRel)) });
  }
  records.sort((a, b) => (a.webRel < b.webRel ? -1 : a.webRel > b.webRel ? 1 : 0));
  const payload = records.map((r) => r.webRel + '\n' + r.sha + '\n').join('');
  return { hash: sha256Buf(Buffer.from(payload, 'utf8')), perFile: records };
}

// ---------------------------------------------------------------------------
// external node_modules: transient symlink INSIDE the analyzed (throwaway)
// checkout only; the repo and the frozen read-only checkout are never written.
// ---------------------------------------------------------------------------
function linkNodeModules() {
  const target = path.join(WEB_DIR, 'node_modules');
  try {
    fs.lstatSync(target);
    fs.rmSync(target, { recursive: true, force: true });
  } catch (_) { /* not present */ }
  fs.symlinkSync(NODE_MODULES, target, 'dir');
  return target;
}
function unlinkNodeModules() {
  const target = path.join(WEB_DIR, 'node_modules');
  try {
    if (fs.lstatSync(target).isSymbolicLink()) fs.unlinkSync(target);
  } catch (_) { /* not present */ }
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
  // Anchor module/type resolution to the analyzed checkout's web/ dir so the
  // Program is independent of the invocation cwd (the tsconfig's
  // `types: ["vite/client"]` is resolved relative to the host current dir).
  const host = ts.createCompilerHost(parsed.options, true);
  host.getCurrentDirectory = () => WEB_DIR;
  const program = ts.createProgram(parsed.fileNames, parsed.options, host);
  return { program, parsed };
}

// ---------------------------------------------------------------------------
// symbol resolution (identity, never name matching)
// ---------------------------------------------------------------------------
function isAlias(sym) {
  return !!(sym && sym.flags & ts.SymbolFlags.Alias);
}
function getCanonical(checker, symbol) {
  let s = symbol;
  let guard = 0;
  while (s && isAlias(s) && guard < 64) {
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
function canonicalDecl(symbol) {
  if (!symbol) return null;
  const decls = symbol.declarations || [];
  return symbol.valueDeclaration || decls[0] || null;
}

function pos(node) {
  const sf = node.getSourceFile();
  const lc = ts.getLineAndCharacterOfPosition(sf, node.getStart());
  return { line: lc.line + 1, column: lc.character + 1 };
}

function kindName(kind) {
  return ts.SyntaxKind[kind] || String(kind);
}

// ---------------------------------------------------------------------------
// main analysis
// ---------------------------------------------------------------------------
function analyze() {
  const { program, parsed } = buildProgram();
  const checker = program.getTypeChecker();

  const sourceFiles = program
    .getSourceFiles()
    .filter((sf) => isUnderWebSrc(sf.fileName))
    .sort((a, b) => (a.fileName < b.fileName ? -1 : 1));

  // ---- blocking diagnostics gate (raw record; expect none) ----------------
  const diagnostics = [];
  let blocking = 0;
  function pushDiag(d) {
    if (d.category === ts.DiagnosticCategory.Error) blocking++;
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
        rel = '<lib:' + path.posix.basename(sf.fileName) + '>';
      }
    }
    diagnostics.push({
      file: rel,
      category: ts.DiagnosticCategory[d.category].toLowerCase(),
      code: d.code,
      message: ts.flattenDiagnosticMessageText(d.messageText, '\n'),
      line: line,
      column: column,
    });
  }
  for (const d of parsed.errors || []) pushDiag(d);
  for (const d of program.getOptionsDiagnostics()) pushDiag(d);
  for (const d of program.getConfigFileParsingDiagnostics()) pushDiag(d);
  for (const d of program.getGlobalDiagnostics()) pushDiag(d);
  for (const sf of sourceFiles) {
    for (const d of program.getSyntacticDiagnostics(sf)) pushDiag(d);
    for (const d of program.getSemanticDiagnostics(sf)) pushDiag(d);
  }
  if (blocking > 0) {
    process.stderr.write(
      'ZSB-E14 blocking diagnostics:\n' + JSON.stringify(diagnostics, null, 2) + '\n'
    );
    die('blocking TypeScript diagnostics: ' + blocking + '; no artifact written');
  }

  // ---- hook symbol classification ------------------------------------------
  // Classify a resolved canonical symbol by its declaration location:
  //   web/src  -> local custom hook
  //   react / @types/react declaration + name in the built-in list -> react_builtin
  //   anything else under node_modules -> external package (fact bucket)
  function classifyCanonical(canonical) {
    const decl = canonicalDecl(canonical);
    if (!decl) return { ok: false };
    const fileName = decl.getSourceFile().fileName;
    const name = canonical.name;
    if (isUnderWebSrc(fileName)) {
      const rel = toWebRel(fileName);
      return {
        ok: true,
        hook_kind: 'local_custom',
        name: name,
        module: rel,
        key: rel + '::' + name,
        declaration_line: pos(decl).line,
      };
    }
    const pkg = packageNameOf(fileName);
    if (pkg && (pkg === 'react' || pkg === '@types/react') &&
        REACT_BUILTIN_HOOKS.indexOf(name) !== -1) {
      return { ok: true, hook_kind: 'react_builtin', name: name, package: pkg };
    }
    return { ok: true, hook_kind: 'external_package', name: name, package: pkg || '<unknown>' };
  }

  // ---- enclosing declaration ------------------------------------------------
  function enclosingOf(node) {
    let cur = node.parent;
    while (cur) {
      switch (cur.kind) {
        case ts.SyntaxKind.FunctionDeclaration:
        case ts.SyntaxKind.MethodDeclaration:
        case ts.SyntaxKind.Constructor:
        case ts.SyntaxKind.GetAccessor:
        case ts.SyntaxKind.SetAccessor: {
          const nameNode = cur.name;
          const name =
            nameNode && (nameNode.kind === ts.SyntaxKind.Identifier ||
              nameNode.kind === ts.SyntaxKind.PrivateIdentifier)
              ? nameNode.text
              : null;
          return finish(cur, kindName(cur.kind), name);
        }
        case ts.SyntaxKind.ArrowFunction:
        case ts.SyntaxKind.FunctionExpression: {
          let name = null;
          if (cur.parent && cur.parent.kind === ts.SyntaxKind.VariableDeclaration &&
              cur.parent.name && cur.parent.name.kind === ts.SyntaxKind.Identifier) {
            name = cur.parent.name.text;
          } else if (cur.parent && cur.parent.kind === ts.SyntaxKind.PropertyAssignment &&
              cur.parent.name && cur.parent.name.kind === ts.SyntaxKind.Identifier) {
            name = cur.parent.name.text;
          }
          return finish(cur, kindName(cur.kind), name);
        }
        default:
          cur = cur.parent;
      }
    }
    return { kind: 'module', name: null, module: null, line: null, exported: false };
    function finish(fnNode, kind, name) {
      const rel = toWebRel(fnNode.getSourceFile().fileName);
      let exported = false;
      let stmt = fnNode;
      if (fnNode.parent && fnNode.parent.kind === ts.SyntaxKind.VariableStatement) {
        stmt = fnNode.parent;
      }
      const mods = (ts.getModifiers && ts.getModifiers(stmt)) || stmt.modifiers || [];
      exported = mods.some(
        (m) => m.kind === ts.SyntaxKind.ExportKeyword || m.kind === ts.SyntaxKind.DefaultKeyword
      );
      return {
        kind: kind,
        name: name,
        module: rel,
        line: pos(fnNode).line,
        exported: exported,
      };
    }
  }

  // ---- assigned binding -----------------------------------------------------
  function bindingOf(call) {
    const parent = call.parent;
    if (parent && parent.kind === ts.SyntaxKind.VariableDeclaration) {
      const declKind =
        ts.getCombinedNodeFlags(parent) & ts.NodeFlags.Const ? 'const' : 'let_or_var';
      const nameNode = parent.name;
      if (nameNode.kind === ts.SyntaxKind.Identifier) {
        return { kind: 'identifier', name: nameNode.text, declaration: declKind };
      }
      if (nameNode.kind === ts.SyntaxKind.ArrayBindingPattern) {
        const elements = nameNode.elements.map((el) => {
          if (el.kind === ts.SyntaxKind.OmittedExpression) return { omitted: true };
          const nm =
            el.name && el.name.kind === ts.SyntaxKind.Identifier ? el.name.text : null;
          return el.dotDotDotToken ? { rest: true, name: nm } : { name: nm };
        });
        return { kind: 'array_pattern', elements: elements, declaration: declKind };
      }
      if (nameNode.kind === ts.SyntaxKind.ObjectBindingPattern) {
        const properties = nameNode.elements.map((el) => {
          const propName =
            el.propertyName && el.propertyName.kind === ts.SyntaxKind.Identifier
              ? el.propertyName.text
              : null;
          const bound =
            el.name && el.name.kind === ts.SyntaxKind.Identifier ? el.name.text : null;
          return { property: propName, name: bound };
        });
        return { kind: 'object_pattern', properties: properties, declaration: declKind };
      }
      return { kind: 'other_pattern', declaration: declKind };
    }
    if (parent && parent.kind === ts.SyntaxKind.ExpressionStatement) {
      return { kind: 'statement' };
    }
    return { kind: 'other', parent_kind: parent ? kindName(parent.kind) : null };
  }

  // ---- dependency-array facts (mechanical; never judged) --------------------
  function depElement(el, checker) {
    if (el.kind === ts.SyntaxKind.Identifier) {
      const sym = checker.getSymbolAtLocation(el);
      const canonical = sym ? getCanonical(checker, sym) : null;
      const decl = canonicalDecl(canonical);
      if (decl) {
        const fileName = decl.getSourceFile().fileName;
        let resolved;
        if (isUnderWebSrc(fileName)) {
          resolved = {
            module: toWebRel(fileName),
            name: canonical.name,
            declaration_kind: declarationKindOf(decl),
            line: pos(decl).line,
          };
        } else {
          resolved = {
            module: null,
            package: packageNameOf(fileName) || '<unknown>',
            name: canonical.name,
            declaration_kind: declarationKindOf(decl),
          };
        }
        return { kind: 'identifier', text: el.text, resolved: resolved };
      }
      return { kind: 'identifier', text: el.text, resolved: null };
    }
    if (el.kind === ts.SyntaxKind.SpreadElement) {
      return { kind: 'spread', text: exprText(el.expression) };
    }
    return { kind: kindName(el.kind), text: exprText(el) };
  }

  function exprText(node) {
    try {
      return node.getText ? node.getText().replace(/\s+/g, ' ').slice(0, 80) : null;
    } catch (_) {
      return null;
    }
  }

  function declarationKindOf(decl) {
    switch (decl.kind) {
      case ts.SyntaxKind.Parameter:
        return 'parameter';
      case ts.SyntaxKind.VariableDeclaration:
        return ts.getCombinedNodeFlags(decl) & ts.NodeFlags.Const ? 'const' : 'let_or_var';
      case ts.SyntaxKind.FunctionDeclaration:
        return 'function';
      case ts.SyntaxKind.ImportSpecifier:
        return 'import_binding';
      default:
        return kindName(decl.kind);
    }
  }

  function analyzeDeps(call, resolved) {
    const argList = call.arguments || [];
    const arrayIndex = argList.findIndex(
      (a) => a.kind === ts.SyntaxKind.ArrayLiteralExpression
    );
    if (arrayIndex >= 0) {
      const arr = argList[arrayIndex];
      const elements = arr.elements.map((el) => depElement(el, checker));
      return {
        status: 'array_literal',
        argument_index: arrayIndex,
        element_count: elements.length,
        elements: elements,
      };
    }
    // No array-literal argument: for the React built-ins whose signature
    // carries a dependency array at index 1, a present non-literal argument
    // there is recorded as dynamic (fact, no completeness judgment).
    if (
      resolved.hook_kind === 'react_builtin' &&
      DEP_CONVENTION_HOOKS.has(resolved.name) &&
      argList.length >= 2 &&
      argList[1]
    ) {
      return {
        status: 'dynamic',
        argument_index: 1,
        expression_kind: kindName(argList[1].kind),
        text: exprText(argList[1]),
      };
    }
    return { status: 'not_present' };
  }

  // ---- local hook definitions inventory --------------------------------------
  const localDefs = [];
  const localDefKeys = new Map(); // key -> record

  function collectLocalDefinition(node, nameNode, declKind) {
    const name = nameNode && nameNode.text;
    if (!name || !CANDIDATE_RE.test(name)) return;
    const sym = checker.getSymbolAtLocation(nameNode);
    const canonical = sym ? getCanonical(checker, sym) : null;
    if (!canonical) return;
    const decl = canonicalDecl(canonical);
    if (!decl || !isUnderWebSrc(decl.getSourceFile().fileName)) return;
    const rel = toWebRel(decl.getSourceFile().fileName);
    const key = rel + '::' + canonical.name;
    if (localDefKeys.has(key)) return;
    let exported = false;
    let stmt = node;
    if (node.parent && node.parent.kind === ts.SyntaxKind.VariableStatement) {
      stmt = node.parent;
    }
    const mods = (ts.getModifiers && ts.getModifiers(stmt)) || stmt.modifiers || [];
    exported = mods.some((m) => m.kind === ts.SyntaxKind.ExportKeyword);
    const rec = {
      key: key,
      module: rel,
      name: canonical.name,
      declaration_kind: declKind,
      line: pos(decl).line,
      exported: exported,
      call_count: 0,
    };
    localDefKeys.set(key, rec);
    localDefs.push(rec);
  }

  // ---- candidate call collection ---------------------------------------------
  const hookCalls = [];
  const externalCalls = [];
  const unresolvedCalls = [];

  function visitFile(sf) {
    const curRel = toWebRel(sf.fileName);
    function walk(node) {
      if (
        node.kind === ts.SyntaxKind.CallExpression &&
        node.expression &&
        node.expression.kind === ts.SyntaxKind.Identifier &&
        CANDIDATE_RE.test(node.expression.text)
      ) {
        const callee = node.expression;
        const where = pos(callee);
        const sym = checker.getSymbolAtLocation(callee);
        const canonical = sym ? getCanonical(checker, sym) : null;
        const base = {
          module: curRel,
          line: where.line,
          column: where.column,
          call_name: callee.text,
          argument_count: (node.arguments || []).length,
          argument_kinds: (node.arguments || []).map((a) => kindName(a.kind)),
        };
        const classified = canonical ? classifyCanonical(canonical) : null;
        if (!canonical || !classified || !classified.ok) {
          unresolvedCalls.push(base);
        } else if (classified.hook_kind === 'external_package') {
          externalCalls.push(Object.assign(base, {
            hook_kind: 'external_package',
            resolved: { package: classified.package, name: classified.name },
          }));
        } else {
          const resolvedOut =
            classified.hook_kind === 'react_builtin'
              ? { name: classified.name, package: classified.package }
              : {
                  name: classified.name,
                  module: classified.module,
                  key: classified.key,
                  declaration_line: classified.declaration_line,
                };
          hookCalls.push(Object.assign(base, {
            hook_kind: classified.hook_kind,
            resolved: resolvedOut,
            enclosing: enclosingOf(node),
            binding: bindingOf(node),
            deps: analyzeDeps(node, classified),
          }));
        }
      }
      // local hook definitions
      if (node.kind === ts.SyntaxKind.FunctionDeclaration && node.name) {
        collectLocalDefinition(node, node.name, 'function');
      }
      if (
        node.kind === ts.SyntaxKind.VariableDeclaration &&
        node.name &&
        node.name.kind === ts.SyntaxKind.Identifier &&
        node.initializer &&
        (node.initializer.kind === ts.SyntaxKind.ArrowFunction ||
          node.initializer.kind === ts.SyntaxKind.FunctionExpression)
      ) {
        collectLocalDefinition(node, node.name, 'function_variable');
      }
      ts.forEachChild(node, walk);
    }
    walk(sf);
  }

  for (const sf of sourceFiles) visitFile(sf);

  // Stop condition: hook identity must be resolvable for every candidate.
  if (unresolvedCalls.length > 0) {
    process.stderr.write(
      'ZSB-E14 BLOCKER: ' + unresolvedCalls.length +
        ' use* call(s) could not be resolved by symbol identity:\n' +
        JSON.stringify(unresolvedCalls, null, 2) + '\n'
    );
    die('hook identity cannot be resolved; stopping (no artifact written)');
  }

  // count calls per local definition
  for (const c of hookCalls) {
    if (c.hook_kind === 'local_custom' && c.resolved.key) {
      const rec = localDefKeys.get(c.resolved.key);
      if (rec) rec.call_count++;
    }
  }

  // ---- deterministic sorting ---------------------------------------------------
  const cmpStr = (a, b) => (a < b ? -1 : a > b ? 1 : 0);
  const hookCmp = (a, b) =>
    cmpStr(a.module, b.module) ||
    a.line - b.line ||
    a.column - b.column ||
    cmpStr(a.call_name, b.call_name);
  hookCalls.sort(hookCmp);
  externalCalls.sort(hookCmp);
  unresolvedCalls.sort(hookCmp);
  localDefs.sort((a, b) => cmpStr(a.module, b.module) || a.line - b.line || cmpStr(a.name, b.name));
  diagnostics.sort((a, b) =>
    cmpStr(a.file || '', b.file || '') ||
    (a.line == null ? -1 : b.line == null ? 1 : a.line - b.line) ||
    a.code - b.code
  );

  // ---- counts -------------------------------------------------------------------
  const byKind = { react_builtin: 0, local_custom: 0 };
  const reactByName = {};
  const localByName = {};
  const externalByName = {};
  const depsStatus = { array_literal: 0, dynamic: 0, not_present: 0 };
  let elementsTotal = 0;
  const elementKinds = {};
  let identifierResolved = 0;
  let identifierUnresolved = 0;
  for (const c of hookCalls) {
    byKind[c.hook_kind] = (byKind[c.hook_kind] || 0) + 1;
    if (c.hook_kind === 'react_builtin') {
      reactByName[c.resolved.name] = (reactByName[c.resolved.name] || 0) + 1;
    } else if (c.hook_kind === 'local_custom') {
      localByName[c.resolved.name] = (localByName[c.resolved.name] || 0) + 1;
    }
    if (c.deps.status) depsStatus[c.deps.status] = (depsStatus[c.deps.status] || 0) + 1;
    if (c.deps.status === 'array_literal') {
      for (const el of c.deps.elements) {
        elementsTotal++;
        elementKinds[el.kind] = (elementKinds[el.kind] || 0) + 1;
        if (el.kind === 'identifier') {
          if (el.resolved) identifierResolved++;
          else identifierUnresolved++;
        }
      }
    }
  }
  for (const c of externalCalls) {
    externalByName[c.call_name] = (externalByName[c.call_name] || 0) + 1;
  }
  const localMapped = hookCalls.filter(
    (c) => c.hook_kind === 'local_custom' && localDefKeys.has(c.resolved.key)
  ).length;

  // ---- input hashes ---------------------------------------------------------------
  const inputs = listFrozenInputs();
  const inputHash = buildInputHash(inputs);

  const artifact = {
    meta: {
      task_id: 'ZSB-E14',
      source_base_commit: COMMIT_FULL,
      typescript_version: TS_VERSION,
      tsconfig_used: 'web/tsconfig.app.json',
      candidate_rule:
        'CallExpression with an Identifier callee matching /^use[A-Z0-9]/ in web/src (candidate filter only; classification is by resolved symbol identity)',
      resolution_model:
        'TypeChecker symbol identity: getSymbolAtLocation(callee) -> getAliasedSymbol chain -> canonical declaration; react built-ins classified by declaration in the react/@types/react package and membership in the frozen built-in list; local hooks by declaration under web/src; never name matching',
      react_builtin_hook_list: REACT_BUILTIN_HOOKS.slice().sort(),
      deps_rule:
        'first ArrayLiteralExpression argument recorded as the dependency array (elements classified mechanically); for useEffect/useLayoutEffect/useMemo/useCallback a present non-literal argument at index 1 is recorded as dynamic; otherwise not_present. No completeness judgment.',
      input_counts: {
        src_ts: inputs.src.filter((p) => p.endsWith('.ts')).length,
        src_tsx: inputs.src.filter((p) => p.endsWith('.tsx')).length,
        tsconfig_json: inputs.configs.length,
        package_json: inputs.pkgs.length,
        total_inputs: inputs.src.length + inputs.configs.length + inputs.pkgs.length,
      },
      input_sha256: inputHash.hash,
      input_files: inputHash.perFile,
      counts: {
        hook_calls_total: hookCalls.length,
        by_kind: Object.assign(byKind, {
          external_package: externalCalls.length,
          unresolved: unresolvedCalls.length,
        }),
        react_builtin_by_name: reactByName,
        local_by_name: localByName,
        external_by_name: externalByName,
        local_hook_definitions: localDefs.length,
        local_calls_mapped_to_definitions: localMapped,
        deps_status: depsStatus,
        deps_elements: {
          total: elementsTotal,
          by_kind: elementKinds,
          identifier_resolved: identifierResolved,
          identifier_unresolved: identifierUnresolved,
        },
        diagnostics: diagnostics.length,
      },
    },
    hook_calls: hookCalls,
    local_hook_definitions: localDefs,
    external_package_use_calls: externalCalls,
    unresolved_use_calls: unresolvedCalls,
    diagnostics: diagnostics,
  };

  return artifact;
}

// ---------------------------------------------------------------------------
// deterministic JSON serializer: indent 2, object keys sorted, trailing newline
// ---------------------------------------------------------------------------
function stableStringify(value, indent) {
  const pad = (n) => ' '.repeat(n);
  function ser(v, level) {
    if (v === undefined) return 'null';
    if (v === null || typeof v !== 'object') {
      return JSON.stringify(v);
    }
    if (Array.isArray(v)) {
      if (v.length === 0) return '[]';
      const items = v.map((x) => ser(x, level + indent));
      return (
        '[\n' +
        items.map((s) => pad(level + indent) + s).join(',\n') +
        '\n' +
        pad(level) +
        ']'
      );
    }
    const keys = Object.keys(v).sort();
    if (keys.length === 0) return '{}';
    const items = keys.map((k) => JSON.stringify(k) + ': ' + ser(v[k], level + indent));
    return (
      '{\n' +
      items.map((s) => pad(level + indent) + s).join(',\n') +
      '\n' +
      pad(level) +
      '}'
    );
  }
  return ser(value, 0) + '\n';
}

// ---------------------------------------------------------------------------
// flat TSV view
// ---------------------------------------------------------------------------
function tsvEscape(v) {
  if (v === null || v === undefined) return '';
  return String(v).replace(/[\t\n\r]/g, ' ');
}

function toTsv(artifact) {
  const header = [
    'module', 'line', 'column', 'call_name', 'hook_kind',
    'resolved_package', 'resolved_module', 'resolved_name',
    'enclosing_kind', 'enclosing_name', 'enclosing_line', 'enclosing_exported',
    'binding_kind', 'binding_detail',
    'deps_status', 'deps_detail',
  ];
  const rows = [header.join('\t')];
  function bindingDetail(b) {
    if (b.kind === 'identifier') return b.name + (b.declaration ? ':' + b.declaration : '');
    if (b.kind === 'array_pattern') {
      return b.elements
        .map((e) => (e.omitted ? '_' : (e.rest ? '...' : '') + (e.name || '')))
        .join(',');
    }
    if (b.kind === 'object_pattern') {
      return b.properties
        .map((p) => (p.property ? p.property + ':' : '') + (p.name || ''))
        .join(',');
    }
    return '';
  }
  function depsDetail(d) {
    if (d.status === 'array_literal') {
      return d.elements
        .map((el) => {
          if (el.kind === 'identifier') {
            if (!el.resolved) return el.text + '@unresolved';
            const where = el.resolved.module
              ? el.resolved.module + ':' + el.resolved.line
              : el.resolved.package;
            return el.text + '@' + where + '(' + el.resolved.declaration_kind + ')';
          }
          return '<' + el.kind + '>';
        })
        .join(';');
    }
    if (d.status === 'dynamic') {
      return d.expression_kind + (d.text ? ':' + d.text : '');
    }
    return '';
  }
  function row(c) {
    return [
      c.module, c.line, c.column, c.call_name, c.hook_kind,
      c.resolved.package || '', c.resolved.module || '', c.resolved.name,
      c.enclosing ? c.enclosing.kind : '', c.enclosing && c.enclosing.name ? c.enclosing.name : '',
      c.enclosing ? c.enclosing.line : '', c.enclosing ? c.enclosing.exported : '',
      c.binding ? c.binding.kind : '', c.binding ? bindingDetail(c.binding) : '',
      c.deps ? c.deps.status : '', c.deps ? depsDetail(c.deps) : '',
    ].map(tsvEscape).join('\t');
  }
  for (const c of artifact.hook_calls) rows.push(row(c));
  for (const c of artifact.external_package_use_calls) {
    rows.push([
      c.module, c.line, c.column, c.call_name, c.hook_kind,
      c.resolved.package || '', '', c.resolved.name,
      '', '', '', '', '', '', '', '',
    ].map(tsvEscape).join('\t'));
  }
  // drop trailing empty fields (trailing tabs) so no line carries trailing
  // whitespace (git diff --check clean); leading/internal tabs preserved.
  return rows.map((r) => r.replace(/[\t ]+$/, '')).join('\n') + '\n';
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

fs.mkdirSync(path.dirname(OUT_JSON), { recursive: true });
fs.writeFileSync(OUT_JSON, stableStringify(artifact, 2), 'utf8');
fs.mkdirSync(path.dirname(OUT_TSV), { recursive: true });
fs.writeFileSync(OUT_TSV, toTsv(artifact), 'utf8');

const outSha = sha256Buf(fs.readFileSync(OUT_JSON));
process.stdout.write(
  JSON.stringify(
    {
      ok: true,
      out_json: OUT_JSON,
      out_json_sha256: outSha,
      source_base_commit: COMMIT_FULL,
      typescript_version: TS_VERSION,
      input_sha256: artifact.meta.input_sha256,
      counts: artifact.meta.counts,
    },
    null,
    2
  ) + '\n'
);
