#!/usr/bin/env node
/*
 * ZSB-F10 — TypeScript direct static call graph.
 *
 * Builds a TypeScript Program from the frozen web tsconfig + lockfile
 * (typescript compiler supplied via an EXTERNAL node_modules, never written
 * into the repo) and emits, for `web/src` at the declared source base:
 *
 *   declarations[] — every LOCAL callable declaration:
 *     - function declarations and name-bound function expressions/arrows
 *       (const x = () => .., property assignments/declarations with a
 *       function-expression initializer),
 *     - class/object-literal methods and interface method signatures,
 *     - interface property signatures whose type is callable,
 *     - constructors, get/set accessors, classes (callable via `new`),
 *     - anonymous function expressions/arrows (name "anonymous"),
 *     - one module pseudo-scope per file (kind "module") anchoring
 *       module-initializer call sites.
 *     Each declaration carries path/line/column, kind, `generic` (declares
 *     type parameters), export-reachability, container and scope.
 *
 *   edges[] — every DIRECT static call edge (CallExpression / NewExpression /
 *     TaggedTemplate) whose callee resolves — via the frozen TypeChecker, by
 *     SYMBOL IDENTITY (getSymbolAtLocation -> getAliasedSymbol -> canonical
 *     declaration symbol matched by object identity against the enumerated
 *     declaration symbols; NEVER name/text matching) — to one of those local
 *     callable declarations. Barrel re-exports resolve through the alias
 *     chain to the original declaration. Edges carry canonical caller/callee
 *     keys, caller/callee function/method/generic classification and every
 *     occurrence site (path/line/column, call kind, optional chaining).
 *
 * Non-direct facts are recorded in SEPARATE buckets and never guessed into
 * the local graph:
 *   external_calls[]     callee declared in an npm package under node_modules
 *   intrinsic_calls[]    callee declared in the typescript standard library
 *   dynamic_calls[]      calls whose target is not statically a declaration:
 *                        local function-typed values (params/variables/binding
 *                        elements, e.g. setState(...), fetcher(client)) or
 *                        callee expressions with no resolvable symbol
 *   indirect_references[] value references — NOT call sites — to local
 *                        callables (higher-order/callback arguments, property
 *                        references, JSX attribute values, typeof queries)
 *   jsx_references[]     JSX element tags (components are invoked by the JSX
 *                        runtime factory, not by a direct CallExpression)
 *   diagnostics[]        compiler diagnostics, raw
 *
 * Stop conditions honored: the run fails (exit 1, NO artifact) if the frozen
 * compiler cannot build the Program, if the program's web/src file set does
 * not equal the frozen input set, if local symbol identity is incomplete
 * (ambiguous declaration keys or a symbol/key collision), or if the
 * forward/reverse and call-bucket reconciliations fail.
 *
 * Provenance gate: -source <checkout> + -source-commit <sha> are mandatory.
 * Before analysis the tool verifies the checkout is a clean git work tree
 * whose HEAD equals the declared commit; otherwise it exits 1 and writes NO
 * artifact.
 *
 * Usage:
 *   node analyze.mjs \
 *     -source <checkout-dir> \
 *     -source-commit <full-or-short-sha> \
 *     -node-modules <external-node_modules-dir> \
 *     -out <call-graph-json-path> \
 *     -summary <summary-json-path>
 */
import { execFileSync } from 'node:child_process';
import { createRequire } from 'node:module';
import fs from 'node:fs';
import path from 'node:path';
import crypto from 'node:crypto';

// declared mailbox base for this task (frozen constant of ZSB-F10)
const MAILBOX_BASE_COMMIT = '3ec596f13d83687e4157691b767dabb9d5fd3dee';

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
const SUMMARY = args.summary;

function die(msg) {
  process.stderr.write('ZSB-F10 ERROR: ' + msg + '\n');
  process.exit(1);
}

if (!SOURCE || !SOURCE_COMMIT || !NODE_MODULES || !OUT) {
  die(
    'missing required args. Need: -source, -source-commit, -node-modules, -out (-summary optional).\n' +
      '  node analyze.mjs -source <checkout> -source-commit <sha> ' +
      '-node-modules <dir> -out <file> -summary <file>'
  );
}

const requireCjs = createRequire(import.meta.url);
const tsPath = path.join(NODE_MODULES, 'typescript');
let ts;
try {
  ts = requireCjs(tsPath);
} catch (e) {
  die('cannot load typescript from ' + tsPath + ': ' + e.message);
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

// ---------------------------------------------------------------------------
// frozen input enumeration + hashing (read from git object store at HEAD)
// Frozen inputs for ZSB-F10: web/src .ts/.tsx files, the three web tsconfig
// files, and web/package-lock.json (the frozen compiler authority).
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
    'web/tsconfig.node.json', 'web/package-lock.json',
  ]);
  const all = out.split('\n').filter(Boolean);
  const re = /^web\/src\/.*\.(ts|tsx)$/;
  const src = all.filter((p) => re.test(p)).sort();
  const configs = all.filter((p) => /^web\/tsconfig.*\.json$/.test(p)).sort();
  const pkgs = all.filter((p) => p === 'web/package-lock.json').sort();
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

const inputs = listFrozenInputs();
const inputHash = buildInputHash(inputs);

// frozen compiler version cross-check: the loaded compiler must equal the
// version pinned by the frozen web/package-lock.json at the source base.
let lockTsVersion = null;
try {
  const lock = JSON.parse(gitBlob('web/package-lock.json').toString('utf8'));
  lockTsVersion = lock.packages && lock.packages['node_modules/typescript']
    ? lock.packages['node_modules/typescript'].version
    : null;
} catch (_) {
  lockTsVersion = null;
}
if (!lockTsVersion || lockTsVersion !== TS_VERSION) {
  die(
    'frozen compiler mismatch: loaded typescript ' + TS_VERSION +
      ' != web/package-lock.json pin ' + lockTsVersion
  );
}

// ---------------------------------------------------------------------------
// make the external node_modules resolvable from web/src WITHOUT polluting
// the repo: a transient symlink inside the analyzed checkout (web/.gitignore
// ignores `node_modules`; the gate has already passed).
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
  return target;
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
  // Pin the host's current directory to the web/ tsconfig base so default
  // typeRoots / type-reference resolution (e.g. `types: ["vite/client"]`)
  // behaves exactly like running `tsc -b` from web/.
  const host = ts.createCompilerHost(parsed.options, true);
  host.getCurrentDirectory = () => WEB_DIR;
  const program = ts.createProgram(parsed.fileNames, parsed.options, host);
  return { program, parsed };
}

// ---------------------------------------------------------------------------
// symbol resolution helpers (SYMBOL IDENTITY, never text)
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
function pos(node) {
  const sf = node.getSourceFile();
  const lc = ts.getLineAndCharacterOfPosition(sf, node.getStart());
  return { line: lc.line + 1, column: lc.character + 1 };
}
function siteOf(node) {
  const p = pos(node);
  return { file: toWebRel(node.getSourceFile().fileName), line: p.line, column: p.column };
}

// ---------------------------------------------------------------------------
// deterministic JSON (recursive key sort)
// ---------------------------------------------------------------------------
function sortValue(v) {
  if (Array.isArray(v)) return v.map(sortValue);
  if (v && typeof v === 'object') {
    const out = {};
    for (const k of Object.keys(v).sort()) out[k] = sortValue(v[k]);
    return out;
  }
  return v;
}
const cmpStr = (a, b) => (a < b ? -1 : a > b ? 1 : 0);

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

  // ---- program/input completeness (stop condition) -----------------------
  const programSrcSet = new Set(sourceFiles.map((sf) => toWebRel(sf.fileName)));
  const inputSrcSet = new Set(inputs.src.map((p) => p.replace(/^web\//, '')));
  const missingFromProgram = [...inputSrcSet].filter((p) => !programSrcSet.has(p)).sort();
  const extraInProgram = [...programSrcSet].filter((p) => !inputSrcSet.has(p)).sort();
  if (missingFromProgram.length || extraInProgram.length) {
    die(
      'program/input mismatch: missing=' + JSON.stringify(missingFromProgram) +
        ' extra=' + JSON.stringify(extraInProgram)
    );
  }

  // ---- parent map (own bookkeeping; independent of binder behavior) ------
  const parentMap = new Map();
  function buildParentMap(node, parent) {
    parentMap.set(node, parent);
    ts.forEachChild(node, (child) => buildParentMap(child, node));
  }
  for (const sf of sourceFiles) buildParentMap(sf, sf);

  // ========================================================================
  // PASS 1 — enumerate local callable declarations
  // ========================================================================
  const declRaw = []; // {node, nameNode|null, name, kind, generic, accessor}
  const fnExpressionInitKinds = new Set(); // nodes that are direct fn-expr initializers of a registered binding

  function isFnExpression(node) {
    return !!node && (ts.isArrowFunction(node) || ts.isFunctionExpression(node));
  }
  function nameTextOf(nameNode) {
    if (!nameNode) return null;
    if (ts.isIdentifier(nameNode) || ts.isPrivateIdentifier(nameNode)) return nameNode.text;
    if (ts.isStringLiteral(nameNode) || ts.isNumericLiteral(nameNode)) return nameNode.text;
    if (ts.isComputedPropertyName(nameNode)) return null; // not statically named
    return null;
  }
  function hasExportModifier(mods) {
    return !!mods && mods.some(
      (m) => m.kind === ts.SyntaxKind.ExportKeyword || m.kind === ts.SyntaxKind.DefaultKeyword
    );
  }
  function isExportReachable(node) {
    let cur = node;
    let guard = 0;
    while (cur && guard++ < 512) {
      if (cur.modifiers && hasExportModifier(cur.modifiers)) return true;
      const p = parentMap.get(cur);
      if (!p || p.kind === ts.SyntaxKind.SourceFile) return false;
      cur = p;
    }
    return false;
  }
  function containerOf(node) {
    let cur = parentMap.get(node);
    let guard = 0;
    while (cur && guard++ < 512) {
      if (ts.isClassDeclaration(cur) || ts.isClassExpression(cur)) {
        return { container_kind: 'class', container_name: nameTextOf(cur.name) || 'anonymous' };
      }
      if (ts.isInterfaceDeclaration(cur)) {
        return { container_kind: 'interface', container_name: cur.name.text };
      }
      if (ts.isTypeLiteralNode(cur)) return { container_kind: 'type_literal', container_name: null };
      if (ts.isObjectLiteralExpression(cur)) {
        return { container_kind: 'object_literal', container_name: null };
      }
      cur = parentMap.get(cur);
    }
    return { container_kind: 'module', container_name: null };
  }

  function pushDecl(node, nameNode, name, kind, generic, accessorType) {
    declRaw.push({
      node,
      nameNode: nameNode || null,
      name,
      kind,
      generic: !!generic,
      accessor: accessorType || null,
    });
  }

  // module pseudo-scope first (per file) so module-level sites have a caller
  for (const sf of sourceFiles) {
    pushDecl(sf, null, '<module>', 'module', false, null);
  }

  function walkDecls(node) {
    // --- registration candidates (checked before recursing) ---------------
    if (ts.isFunctionDeclaration(node)) {
      const nm = node.name ? node.name.text : 'anonymous';
      pushDecl(node, node.name || null, nm, 'function',
        !!(node.typeParameters && node.typeParameters.length), null);
    } else if (ts.isMethodDeclaration(node)) {
      const nm = nameTextOf(node.name);
      if (nm !== null) {
        pushDecl(node, node.name, nm, 'method',
          !!(node.typeParameters && node.typeParameters.length), null);
      }
    } else if (ts.isMethodSignature(node)) {
      const nm = nameTextOf(node.name);
      if (nm !== null) {
        pushDecl(node, node.name, nm, 'method_signature',
          !!(node.typeParameters && node.typeParameters.length), null);
      }
    } else if (ts.isConstructorDeclaration(node)) {
      pushDecl(node, null, 'constructor', 'constructor', false, null);
    } else if (ts.isGetAccessorDeclaration(node)) {
      const nm = nameTextOf(node.name);
      if (nm !== null) pushDecl(node, node.name, nm, 'accessor', false, 'get');
    } else if (ts.isSetAccessorDeclaration(node)) {
      const nm = nameTextOf(node.name);
      if (nm !== null) pushDecl(node, node.name, nm, 'accessor', false, 'set');
    } else if (ts.isPropertySignature(node)) {
      const nm = nameTextOf(node.name);
      // a property signature whose type is callable is a callable declaration
      if (nm !== null && node.type) {
        let callable = false;
        try {
          const t = checker.getTypeAtLocation(node.type);
          callable = !!t && t.getCallSignatures().length > 0;
        } catch (_) {
          callable = false;
        }
        if (callable) pushDecl(node, node.name, nm, 'property_signature', false, null);
      }
    } else if (ts.isVariableDeclaration(node)) {
      if (node.name.kind === ts.SyntaxKind.Identifier && isFnExpression(node.initializer)) {
        fnExpressionInitKinds.add(node.initializer);
        pushDecl(node, node.name, node.name.text, 'function',
          !!(node.initializer.typeParameters && node.initializer.typeParameters.length), null);
      }
    } else if (ts.isPropertyAssignment(node)) {
      const nm = nameTextOf(node.name);
      if (nm !== null && isFnExpression(node.initializer)) {
        fnExpressionInitKinds.add(node.initializer);
        pushDecl(node, node.name, nm, 'function',
          !!(node.initializer.typeParameters && node.initializer.typeParameters.length), null);
      }
    } else if (ts.isPropertyDeclaration(node)) {
      const nm = nameTextOf(node.name);
      if (nm !== null && isFnExpression(node.initializer)) {
        fnExpressionInitKinds.add(node.initializer);
        pushDecl(node, node.name, nm, 'function',
          !!(node.initializer.typeParameters && node.initializer.typeParameters.length), null);
      }
    } else if (ts.isClassDeclaration(node) || ts.isClassExpression(node)) {
      const nm = node.name ? node.name.text : 'anonymous';
      pushDecl(node, node.name || null, nm, 'class',
        !!(node.typeParameters && node.typeParameters.length), null);
    } else if (isFnExpression(node) && !fnExpressionInitKinds.has(node)) {
      // standalone (argument-position / returned) function expression
      const nm = node.name ? node.name.text : 'anonymous';
      pushDecl(node, node.name || null, nm, 'function',
        !!(node.typeParameters && node.typeParameters.length), null);
    }

    ts.forEachChild(node, walkDecls);
  }
  for (const sf of sourceFiles) walkDecls(sf);

  // deterministic keys: ordinal suffix per (file, base name) in position order
  declRaw.sort((a, b) => {
    const fa = toWebRel(a.node.getSourceFile().fileName);
    const fb = toWebRel(b.node.getSourceFile().fileName);
    const pa = pos(a.node);
    const pb = pos(b.node);
    return cmpStr(fa, fb) || (pa.line - pb.line) || (pa.column - pb.column);
  });
  const declByKey = new Map();
  const nodeToKey = new Map(); // declaration AST node -> key
  const symbolToKey = new Map(); // canonical ts.Symbol (object identity) -> key
  const ordinal = new Map(); // file::name -> count
  for (const d of declRaw) {
    const rel = toWebRel(d.node.getSourceFile().fileName);
    const base = rel + '::' + d.name;
    const n = (ordinal.get(base) || 0) + 1;
    ordinal.set(base, n);
    const key = n === 1 ? base : base + '#' + n;
    if (declByKey.has(key)) die('ambiguous declaration key (local symbol identity incomplete): ' + key);
    const p = pos(d.node);
    const cont = containerOf(d.node);
    const rec = {
      key,
      kind: d.kind,
      name: d.name,
      file: rel,
      line: p.line,
      column: p.column,
      generic: d.generic,
      exported: isExportReachable(d.node),
      container_kind: cont.container_kind,
      container_name: cont.container_name,
    };
    if (d.accessor) rec.accessor = d.accessor;
    declByKey.set(key, rec);
    nodeToKey.set(d.node, key);
    // declaration symbol by identity (self-declaration verified: the canonical
    // symbol's own declarations must include this exact node, so contextually
    // typed object-literal members can never masquerade as the target)
    if (d.nameNode) {
      const sym = checker.getSymbolAtLocation(d.nameNode);
      if (sym) {
        const canon = getCanonical(checker, sym) || sym;
        const selfDecl = canon.declarations && canon.declarations.some((x) => x === d.node);
        if (selfDecl) {
          if (symbolToKey.has(canon) && symbolToKey.get(canon) !== key) {
            die('symbol identity collision: ' + key + ' vs ' + symbolToKey.get(canon));
          }
          symbolToKey.set(canon, key);
        }
      }
    }
  }
  if (declRaw.length === 0) die('no declarations found (program build suspect)');

  // ========================================================================
  // PASS 2 — call sites, JSX references and indirect value references
  // ========================================================================
  const edgeMap = new Map(); // callerKey \0 calleeKey -> {occurrences Map}
  const externalCalls = [];
  const intrinsicCalls = [];
  const dynamicCalls = [];
  const indirectRefs = [];
  const jsxRefs = [];
  let callSitesTotal = 0;
  let jsxElementsTotal = 0;

  function classifyDeclModule(decl) {
    const abs = decl.getSourceFile().fileName;
    const norm = abs.split(path.sep).join('/');
    const base = norm.slice(norm.lastIndexOf('/') + 1);
    if (/^(lib|lib\.dom|lib\.es\d+.*|es\d+.*|dom|webworker\.importscripts|scripthost)\.d\.ts$/.test(base) ||
        norm.includes('/typescript/lib/')) {
      return 'typescript:lib';
    }
    const nmIdx = norm.lastIndexOf('/node_modules/');
    if (nmIdx >= 0) {
      const parts = norm.slice(nmIdx + '/node_modules/'.length).split('/');
      if (parts[0].startsWith('@') && parts.length > 1) return parts[0] + '/' + parts[1];
      return parts[0];
    }
    if (isUnderWebSrc(abs)) return 'web:src/' + toWebRel(abs);
    if (isUnderWeb(abs)) return 'web:' + toWebRel(abs);
    return 'other:' + base;
  }

  // resolve an identifier (or resolvable node) to its identity-based target
  function lookup(idNode) {
    const site = siteOf(idNode);
    let sym = null;
    try {
      sym = checker.getSymbolAtLocation(idNode);
    } catch (_) {
      sym = null;
    }
    if (!sym) return { bucket: 'unresolved', site };
    const canon = getCanonical(checker, sym) || sym;
    const key = symbolToKey.get(canon) || symbolToKey.get(sym) || null;
    if (key) return { bucket: 'local', key, site };
    const decls = canon.declarations || sym.declarations || [];
    if (!decls.length) return { bucket: 'unresolved', site };
    const declFile = decls[0].getSourceFile().fileName;
    const name = canon.name || sym.name || idNode.text;
    if (isUnderWebSrc(declFile)) {
      const dp = pos(decls[0]);
      return {
        bucket: 'local-value',
        site,
        binding: { name, file: toWebRel(declFile), line: dp.line, column: dp.column },
      };
    }
    const module = classifyDeclModule(decls[0]);
    return {
      bucket: module === 'typescript:lib' ? 'intrinsic' : 'external',
      site,
      module,
      name,
    };
  }

  function unwrapCallee(node) {
    let n = node;
    let guard = 0;
    while (n && guard++ < 16) {
      if (ts.isParenthesizedExpression(n) || ts.isNonNullExpression(n) ||
          ts.isAsExpression(n) || ts.isTypeAssertionExpression(n) || ts.isSatisfiesExpression(n)) {
        n = n.expression;
        continue;
      }
      break;
    }
    return n;
  }

  function calleeText(callee, sf) {
    try {
      const t = callee.getText(sf);
      return t.length > 80 ? t.slice(0, 80) : t;
    } catch (_) {
      return null;
    }
  }

  function addOccurrence(callerKey, calleeKey, site, kind, optionalChain) {
    const k = callerKey + '\u0000' + calleeKey;
    let e = edgeMap.get(k);
    if (!e) {
      e = { caller_key: callerKey, callee_key: calleeKey, occurrences: new Map() };
      edgeMap.set(k, e);
    }
    const sk = site.file + ':' + site.line + ':' + site.column + ':' + kind;
    if (!e.occurrences.has(sk)) {
      e.occurrences.set(sk, {
        column: site.column,
        file: site.file,
        kind: kind,
        line: site.line,
        optional_chain: !!optionalChain,
      });
    }
  }

  function handleCallSite(expr, kind) {
    callSitesTotal++;
    const sf = expr.getSourceFile();
    const site = siteOf(expr);
    const optionalChain = !!(expr.questionDotToken ||
      (expr.expression && expr.expression.questionDotToken));
    const calleeRaw = kind === 'tagged_template' ? expr.tag : expr.expression;
    const callee = unwrapCallee(calleeRaw);
    let res = null;
    if (callee && ts.isIdentifier(callee)) res = lookup(callee);
    else if (callee && ts.isPropertyAccessExpression(callee)) res = lookup(callee.name);
    else if (callee && ts.isElementAccessExpression(callee)) res = lookup(callee); // string-index callee: checker resolves if static
    if (res && res.bucket === 'local') {
      addOccurrence(scopeTop(), res.key, site, kind, optionalChain);
      return;
    }
    if (res && res.bucket === 'external') {
      externalCalls.push({
        column: site.column, file: site.file, kind, line: site.line,
        module: res.module, name: res.name, optional_chain: !!optionalChain,
      });
      return;
    }
    if (res && res.bucket === 'intrinsic') {
      intrinsicCalls.push({
        column: site.column, file: site.file, kind, line: site.line,
        name: res.name, optional_chain: !!optionalChain,
      });
      return;
    }
    const rec = {
      callee_text: calleeText(calleeRaw || callee, sf),
      column: site.column,
      file: site.file,
      kind,
      line: site.line,
      optional_chain: !!optionalChain,
      resolution: 'unresolved',
    };
    if (res && res.bucket === 'local-value') {
      rec.resolution = 'local-value';
      rec.binding = res.binding;
    }
    dynamicCalls.push(rec);
  }

  function jsxTagNameText(tagName) {
    if (ts.isIdentifier(tagName) || ts.isJsxNamespacedName(tagName)) return tagName.getText();
    // In the frozen compiler, a JSX member tag <A.B> parses as a
    // PropertyAccessExpression whose text is the dotted tag name.
    if (ts.isPropertyAccessExpression(tagName)) return tagName.getText();
    return null;
  }
  function handleJsxElement(opening) {
    jsxElementsTotal++;
    const site = siteOf(opening);
    const tag = jsxTagNameText(opening.tagName);
    let rec = null;
    const tn = opening.tagName;
    if (ts.isIdentifier(tn)) {
      const res = lookup(tn);
      rec = {
        column: site.column,
        file: site.file,
        line: site.line,
        tag,
        target_kind:
          res.bucket === 'local' ? 'local' :
          res.bucket === 'external' ? 'external' :
          res.bucket === 'intrinsic' ? 'intrinsic' :
          res.bucket === 'local-value' ? 'local-value' : 'unresolved',
        target_key: res.key || null,
        module: res.module || null,
      };
      if (res.bucket === 'local-value') rec.binding = res.binding;
    } else if (ts.isPropertyAccessExpression(tn)) {
      // <Ctx.Provider> — resolve the rightmost property identifier
      let rightmost = tn;
      while (ts.isPropertyAccessExpression(rightmost)) rightmost = rightmost.name;
      const res = lookup(rightmost);
      rec = {
        column: site.column,
        file: site.file,
        line: site.line,
        tag,
        target_kind:
          res.bucket === 'local' ? 'local' :
          res.bucket === 'external' ? 'external' :
          res.bucket === 'intrinsic' ? 'intrinsic' :
          res.bucket === 'local-value' ? 'local-value' : 'unresolved',
        target_key: res.key || null,
        module: res.module || null,
      };
    } else {
      // namespaced / host fragment — no static symbol
      rec = {
        column: site.column,
        file: site.file,
        line: site.line,
        tag,
        target_kind: 'unresolved',
        target_key: null,
        module: null,
      };
    }
    jsxRefs.push(rec);
  }

  const DECL_NAME_PARENT_KINDS = new Set([
    ts.SyntaxKind.VariableDeclaration, ts.SyntaxKind.BindingElement,
    ts.SyntaxKind.Parameter, ts.SyntaxKind.PropertyAssignment,
    ts.SyntaxKind.PropertyDeclaration, ts.SyntaxKind.PropertySignature,
    ts.SyntaxKind.MethodDeclaration, ts.SyntaxKind.MethodSignature,
    ts.SyntaxKind.FunctionDeclaration, ts.SyntaxKind.ClassDeclaration,
    ts.SyntaxKind.ClassExpression, ts.SyntaxKind.InterfaceDeclaration,
    ts.SyntaxKind.TypeAliasDeclaration, ts.SyntaxKind.EnumDeclaration,
    ts.SyntaxKind.EnumMember, ts.SyntaxKind.GetAccessorDeclaration,
    ts.SyntaxKind.SetAccessorDeclaration, ts.SyntaxKind.TypeParameter,
    ts.SyntaxKind.ImportSpecifier, ts.SyntaxKind.ExportSpecifier,
    ts.SyntaxKind.ImportClause, ts.SyntaxKind.NamespaceImport,
    ts.SyntaxKind.NamespaceExport, ts.SyntaxKind.JsxAttribute,
    ts.SyntaxKind.LabeledStatement, ts.SyntaxKind.NamedTupleMember,
    ts.SyntaxKind.TypePredicateNode,
  ]);

  function insideImportOrExportDeclaration(node) {
    let cur = parentMap.get(node);
    let guard = 0;
    while (cur && guard++ < 256) {
      if (ts.isImportDeclaration(cur) || ts.isExportDeclaration(cur) ||
          ts.isImportTypeNode(cur)) {
        return true;
      }
      cur = parentMap.get(cur);
    }
    return false;
  }

  function isDeclarationName(id) {
    const p = parentMap.get(id);
    if (!p) return false;
    if (DECL_NAME_PARENT_KINDS.has(p.kind)) {
      if (p.name === id) return true;
      if (p.kind === ts.SyntaxKind.BindingElement || p.kind === ts.SyntaxKind.Parameter ||
          p.kind === ts.SyntaxKind.VariableDeclaration) {
        // shorthand binding names contain the identifier
        if (p.name === id) return true;
        if (p.name && p.name.kind === ts.SyntaxKind.ShorthandPropertyAssignment &&
            p.name.name === id) return true;
      }
    }
    return false;
  }

  function handleIdentifier(id) {
    const p = parentMap.get(id);
    if (!p) return;
    if (isDeclarationName(id)) return;
    if (insideImportOrExportDeclaration(id)) return;

    // call / new / tagged callee — handled by the call-site path
    if ((ts.isCallExpression(p) || ts.isNewExpression(p)) && p.expression === id) return;
    if (ts.isTaggedTemplateExpression(p) && p.tag === id) return;

    // property name that IS a call/new/tagged/JSX callee — owned by those paths
    if (ts.isPropertyAccessExpression(p) && p.name === id) {
      const gp = parentMap.get(p);
      if (gp && (
        ((ts.isCallExpression(gp) || ts.isNewExpression(gp)) && gp.expression === p) ||
        (ts.isTaggedTemplateExpression(gp) && gp.tag === p) ||
        ((ts.isJsxOpeningElement(gp) || gp.kind === ts.SyntaxKind.JsxSelfClosingElement ||
          ts.isJsxClosingElement(gp)) && gp.tagName === p)
      )) {
        return;
      }
    }

    // JSX tag names — handled by the JSX element path (in the frozen compiler
    // <A.B> tags parse as PropertyAccessExpression, whose receiver identifier
    // is handled below and whose name identifier is skipped by the check above)
    if ((ts.isJsxOpeningElement(p) || p.kind === ts.SyntaxKind.JsxSelfClosingElement ||
         ts.isJsxClosingElement(p)) && p.tagName === id) return;
    if (ts.isJsxAttribute(p) && p.name === id) return; // defensive (also in DECL set)

    let context = null;
    if (ts.isTypeQueryNode(p)) {
      context = 'typeof_query';
    } else if (ts.isShorthandPropertyAssignment(p)) {
      context = 'object_shorthand';
    } else if (ts.isExportAssignment(p)) {
      context = 'export_default';
    } else if (ts.isPropertyAccessExpression(p) && p.name === id) {
      context = 'property';
    } else if (ts.isPropertyAccessExpression(p) && p.expression === id) {
      context = 'receiver';
    } else if (ts.isQualifiedName(p) && p.right === id) {
      context = 'type_property';
    } else if (ts.isQualifiedName(p) && p.left === id) {
      return; // namespace receiver in a type position — not a value reference
    } else if (ts.isJsxExpression(p) || ts.isJsxSpreadAttribute(p)) {
      context = 'jsx_value';
    } else if (ts.isTypeReferenceNode(p)) {
      return; // pure type position
    } else if (ts.isExpressionWithTypeArguments(p) || ts.isHeritageClause(p)) {
      return; // type position
    } else {
      context = 'value';
    }

    const res = lookup(id);
    if (res.bucket !== 'local') return; // only local callable references here
    indirectRefs.push({
      column: res.site.column,
      context,
      file: res.site.file,
      key: res.key,
      line: res.site.line,
      name: id.text,
    });
  }

  const scopeStack = [];
  function scopeTop() {
    return scopeStack.length ? scopeStack[scopeStack.length - 1] : null;
  }

  function walkSites(node) {
    let pushed = false;
    const key = nodeToKey.get(node);
    if (key) {
      scopeStack.push(key);
      pushed = true;
    }
    if (ts.isCallExpression(node)) handleCallSite(node, 'call');
    else if (ts.isNewExpression(node)) handleCallSite(node, 'new');
    else if (ts.isTaggedTemplateExpression(node)) handleCallSite(node, 'tagged_template');
    else if (ts.isJsxOpeningElement(node) ||
             node.kind === ts.SyntaxKind.JsxSelfClosingElement) handleJsxElement(node);
    else if (node.kind === ts.SyntaxKind.Identifier) handleIdentifier(node);

    ts.forEachChild(node, walkSites);
    if (pushed) scopeStack.pop();
  }
  for (const sf of sourceFiles) walkSites(sf);

  // ========================================================================
  // diagnostics RAW
  // ========================================================================
  const diagnostics = [];
  function pushDiag(d, fileOverride) {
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
    if (fileOverride) rel = fileOverride;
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
  for (const d of program.getOptionsDiagnostics()) pushDiag(d);
  for (const e of parsed.errors || []) pushDiag(e, 'tsconfig.app.json');

  // ========================================================================
  // sort & assemble
  // ========================================================================
  const edges = [...edgeMap.values()].map((e) => ({
    caller_key: e.caller_key,
    callee_key: e.callee_key,
    caller_kind: declByKey.get(e.caller_key).kind,
    callee_kind: declByKey.get(e.callee_key).kind,
    caller_generic: declByKey.get(e.caller_key).generic,
    callee_generic: declByKey.get(e.callee_key).generic,
    occurrences: [...e.occurrences.values()].sort((a, b) =>
      cmpStr(a.file, b.file) || (a.line - b.line) || (a.column - b.column) || cmpStr(a.kind, b.kind)
    ),
  }));
  edges.sort((a, b) =>
    cmpStr(a.caller_key, b.caller_key) || cmpStr(a.callee_key, b.callee_key)
  );

  // every edge endpoint must be an enumerated declaration (canonical resolution)
  for (const e of edges) {
    if (!declByKey.has(e.caller_key)) die('edge from unknown declaration: ' + e.caller_key);
    if (!declByKey.has(e.callee_key)) {
      die('edge to unknown declaration (canonical resolution failed): ' + e.callee_key);
    }
  }

  // forward/reverse reconciliation from two independently built indexes
  const outCount = new Map();
  const inCount = new Map();
  for (const e of edges) {
    outCount.set(e.caller_key, (outCount.get(e.caller_key) || 0) + 1);
    inCount.set(e.callee_key, (inCount.get(e.callee_key) || 0) + 1);
  }
  let forwardTotal = 0;
  let reverseTotal = 0;
  for (const key of declByKey.keys()) {
    forwardTotal += outCount.get(key) || 0;
    reverseTotal += inCount.get(key) || 0;
  }
  if (forwardTotal !== edges.length || reverseTotal !== edges.length || forwardTotal !== reverseTotal) {
    die(
      'forward/reverse reconciliation failed: edges=' + edges.length +
        ' forward=' + forwardTotal + ' reverse=' + reverseTotal
    );
  }

  // call-site reconciliation: every visited call site lands in exactly one bucket
  let occurrenceTotal = 0;
  for (const e of edges) occurrenceTotal += e.occurrences.length;
  const bucketTotal = occurrenceTotal + externalCalls.length + intrinsicCalls.length +
    dynamicCalls.length;
  if (bucketTotal !== callSitesTotal) {
    die(
      'call-site reconciliation failed: sites=' + callSitesTotal +
        ' buckets=' + bucketTotal +
        ' (local=' + occurrenceTotal + ' external=' + externalCalls.length +
        ' intrinsic=' + intrinsicCalls.length + ' dynamic=' + dynamicCalls.length + ')'
    );
  }
  if (jsxRefs.length !== jsxElementsTotal) {
    die('jsx reconciliation failed: elements=' + jsxElementsTotal + ' refs=' + jsxRefs.length);
  }

  const declOut = [...declByKey.values()].map((n) => Object.assign({}, n, {
    out_edges: outCount.get(n.key) || 0,
    in_edges: inCount.get(n.key) || 0,
  }));
  declOut.sort((a, b) => cmpStr(a.key, b.key));

  const callBucketSort = (a, b) =>
    cmpStr(a.file, b.file) || (a.line - b.line) || (a.column - b.column) ||
    cmpStr(a.kind, b.kind) || cmpStr(a.module || '', b.module || '') || cmpStr(a.name || '', b.name || '');
  externalCalls.sort(callBucketSort);
  intrinsicCalls.sort(callBucketSort);
  dynamicCalls.sort((a, b) =>
    cmpStr(a.file, b.file) || (a.line - b.line) || (a.column - b.column) || cmpStr(a.kind, b.kind)
  );
  indirectRefs.sort((a, b) =>
    cmpStr(a.file, b.file) || (a.line - b.line) || (a.column - b.column) ||
    cmpStr(a.key, b.key) || cmpStr(a.context, b.context)
  );
  jsxRefs.sort((a, b) =>
    cmpStr(a.file, b.file) || (a.line - b.line) || (a.column - b.column) || cmpStr(a.tag, b.tag)
  );
  diagnostics.sort((a, b) =>
    cmpStr(a.file || '', b.file || '') ||
    ((a.line == null ? -1 : a.line) - (b.line == null ? -1 : b.line)) ||
    ((a.column == null ? -1 : a.column) - (b.column == null ? -1 : b.column)) ||
    (a.code - b.code) || cmpStr(a.message, b.message)
  );

  const declarationsByKind = {};
  for (const d of declOut) declarationsByKind[d.kind] = (declarationsByKind[d.kind] || 0) + 1;
  const externalByModule = {};
  for (const c of externalCalls) externalByModule[c.module] = (externalByModule[c.module] || 0) + 1;
  const intrinsicByName = {};
  for (const c of intrinsicCalls) intrinsicByName[c.name] = (intrinsicByName[c.name] || 0) + 1;
  const dynamicByResolution = {};
  for (const c of dynamicCalls) {
    dynamicByResolution[c.resolution] = (dynamicByResolution[c.resolution] || 0) + 1;
  }
  const indirectByContext = {};
  for (const r of indirectRefs) indirectByContext[r.context] = (indirectByContext[r.context] || 0) + 1;
  const jsxByTargetKind = {};
  for (const r of jsxRefs) jsxByTargetKind[r.target_kind] = (jsxByTargetKind[r.target_kind] || 0) + 1;
  const callsByKind = { call: 0, new: 0, tagged_template: 0 };
  for (const e of edges) {
    for (const o of e.occurrences) callsByKind[o.kind] = (callsByKind[o.kind] || 0) + 1;
  }

  const counts = {
    declarations: declOut.length,
    declarations_by_kind: declarationsByKind,
    declarations_generic: declOut.filter((d) => d.generic).length,
    direct_edges_local: edges.length,
    direct_edge_occurrences_local: occurrenceTotal,
    direct_edge_occurrences_by_kind: callsByKind,
    forward_total: forwardTotal,
    reverse_total: reverseTotal,
    reconciled: true,
    call_sites_total: callSitesTotal,
    call_sites_reconciled: true,
    external_calls: externalCalls.length,
    external_calls_by_module: externalByModule,
    intrinsic_calls: intrinsicCalls.length,
    intrinsic_calls_by_name: intrinsicByName,
    dynamic_calls: dynamicCalls.length,
    dynamic_calls_by_resolution: dynamicByResolution,
    indirect_references: indirectRefs.length,
    indirect_references_by_context: indirectByContext,
    jsx_references: jsxRefs.length,
    jsx_references_by_target_kind: jsxByTargetKind,
    diagnostics: diagnostics.length,
  };

  const artifact = {
    meta: {
      task_id: 'ZSB-F10',
      artifact_kind: 'typescript-direct-static-call-graph',
      source_base_commit: COMMIT_FULL,
      mailbox_base_commit: MAILBOX_BASE_COMMIT,
      typescript_version: TS_VERSION,
      tsconfig_used: 'web/tsconfig.app.json',
      resolution_model:
        'ts.createProgram from web/tsconfig.app.json with the compiler pinned by web/package-lock.json; ' +
        'call targets resolved via TypeChecker getSymbolAtLocation -> getAliasedSymbol to canonical ' +
        'declaration symbols matched by SYMBOL OBJECT IDENTITY against enumerated declaration symbols ' +
        '(self-declaration verified); never name/text matching',
      declaration_model:
        'every local callable declaration under web/src: function declarations, name-bound function ' +
        'expressions/arrows (variable/property bindings with function-expression initializers), ' +
        'standalone/anonymous function expressions and arrows, class and object-literal methods, ' +
        'interface method signatures, callable interface property signatures (checker-verified call ' +
        'signatures), constructors, get/set accessors, classes (callable via new), plus one module ' +
        'pseudo-scope (kind=module) per file anchoring module-initializer call sites',
      call_model:
        'direct static call = CallExpression/NewExpression/TaggedTemplateExpression whose callee ' +
        'expression resolves by symbol identity to a local callable declaration; occurrences record ' +
        'path/line/column, call kind (call|new|tagged_template) and optional chaining; barrel ' +
        're-exports resolve through the alias chain to the original declaration',
      bucket_model:
        'external_calls: callee declared in an npm package under node_modules; intrinsic_calls: callee ' +
        'declared in the typescript standard library (typescript/lib, incl. lib.dom); dynamic_calls: ' +
        'callee is a local function-typed VALUE (parameter/variable/binding element, resolution ' +
        'local-value, exact binding identity recorded) or has no resolvable symbol (resolution ' +
        'unresolved) — never guessed into the local graph; indirect_references: value references that ' +
        'are NOT call sites to local callables (higher-order/callback arguments, property references, ' +
        'JSX attribute values, typeof queries); jsx_references: JSX element tags (components are ' +
        'invoked by the JSX runtime factory, not by a direct CallExpression)',
      exclusions:
        'function BODIES are fully walked (calls attribute to the innermost enclosing callable); ' +
        'type positions other than typeof queries are out of scope (ZSB-E12 covers named types); ' +
        'decorator expressions and value-position dynamic import() would land unresolved (none in the ' +
        'frozen input); web/vite.config.ts (tsconfig.node scope) is outside the frozen input set',
      input_counts: {
        src_ts: inputs.src.filter((p) => p.endsWith('.ts')).length,
        src_tsx: inputs.src.filter((p) => p.endsWith('.tsx')).length,
        tsconfig_json: inputs.configs.length,
        package_lock_json: inputs.pkgs.length,
        total_inputs: inputs.src.length + inputs.configs.length + inputs.pkgs.length,
      },
      input_sha256: inputHash.hash,
      input_files: inputHash.perFile,
      program_source_files: sourceFiles.length,
      counts: counts,
    },
    declarations: declOut,
    edges: edges,
    external_calls: externalCalls,
    intrinsic_calls: intrinsicCalls,
    dynamic_calls: dynamicCalls,
    indirect_references: indirectRefs,
    jsx_references: jsxRefs,
    diagnostics: diagnostics,
  };

  return artifact;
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

const json = JSON.stringify(sortValue(artifact), null, 2) + '\n';
fs.mkdirSync(path.dirname(OUT), { recursive: true });
fs.writeFileSync(OUT, json, 'utf8');
const outSha = sha256Buf(fs.readFileSync(OUT));

if (SUMMARY) {
  const summary = {
    meta: {
      task_id: artifact.meta.task_id,
      artifact_kind: artifact.meta.artifact_kind,
      source_base_commit: artifact.meta.source_base_commit,
      mailbox_base_commit: artifact.meta.mailbox_base_commit,
      typescript_version: artifact.meta.typescript_version,
      tsconfig_used: artifact.meta.tsconfig_used,
      input_sha256: artifact.meta.input_sha256,
      input_counts: artifact.meta.input_counts,
      call_graph_sha256: outSha,
      counts: artifact.meta.counts,
    },
  };
  const summaryJson = JSON.stringify(sortValue(summary), null, 2) + '\n';
  fs.mkdirSync(path.dirname(SUMMARY), { recursive: true });
  fs.writeFileSync(SUMMARY, summaryJson, 'utf8');
}

process.stdout.write(
  JSON.stringify(
    {
      ok: true,
      out: OUT,
      sha256: outSha,
      source_base_commit: COMMIT_FULL,
      mailbox_base_commit: MAILBOX_BASE_COMMIT,
      typescript_version: TS_VERSION,
      input_sha256: artifact.meta.input_sha256,
      counts: artifact.meta.counts,
    },
    null,
    2
  ) + '\n'
);
