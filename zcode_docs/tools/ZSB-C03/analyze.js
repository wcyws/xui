#!/usr/bin/env node
/*
 * ZSB-C03 - TypeScript exported-symbol consumer index.
 *
 * Builds a TypeScript Program from the frozen web tsconfig + lockfile
 * (typescript compiler supplied via an EXTERNAL node_modules, never written
 * into the repo) and produces a symbol-level offline map from EXPORTED
 * declarations under `web/src` to:
 *   - value usage
 *   - type-only usage
 *   - re-exports
 *   - resolved consumer references
 *
 * A consumer is emitted ONLY when the TypeScript TypeChecker resolves the
 * reference (getSymbolAtLocation -> getAliasedSymbol -> canonical declaration)
 * to the SAME declaration symbol as the exported declaration.
 * Type-only vs value usage, re-exports, and unresolved/dynamic imports are
 * separated explicitly. Diagnostics are recorded RAW. No DTO/route/product
 * contracts are inferred.
 *
 * Provenance gate: -source <checkout> + -source-commit <sha> are mandatory.
 * Before analysis the tool verifies the checkout is a clean git work tree
 * whose HEAD equals the declared commit; otherwise it exits 1 and writes NO
 * artifact.
 *
 * Usage:
 *   node analyze.js \
 *     -source <checkout-dir> \
 *     -source-commit <full-or-short-sha> \
 *     -node-modules <external-node_modules-dir> \
 *     -out <output-json-path>
 */
'use strict';

const fs = require('fs');
const path = require('path');
const crypto = require('crypto');
const { execFileSync } = require('child_process');

// ---------------------------------------------------------------------------
// argv parsing
// ---------------------------------------------------------------------------
function parseArgs(argv) {
  const out = {};
  for (let i = 2; i < argv.length; i++) {
    const a = argv[i];
    if (a.startsWith('-')) {
      const key = a.replace(/^-+/, '');
      const val = argv[i + 1];
      out[key] = val;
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
  process.stderr.write('ZSB-C03 ERROR: ' + msg + '\n');
  process.exit(1);
}

if (!SOURCE || !SOURCE_COMMIT || !NODE_MODULES || !OUT) {
  die(
    'missing required args. Need: -source, -source-commit, -node-modules, -out.\n' +
      '  node analyze.js -source <checkout> -source-commit <sha> ' +
      '-node-modules <dir> -out <file>'
  );
}

const tsPath = path.join(NODE_MODULES, 'typescript');
let ts;
try {
  ts = require(tsPath);
} catch (e) {
  die('cannot load typescript from ' + tsPath + ': ' + e.message);
}
const TS_VERSION = ts.version;

// ---------------------------------------------------------------------------
// git helpers (operate on the -source checkout)
// ---------------------------------------------------------------------------
function git(args) {
  return execFileSync('git', ['-C', SOURCE].concat(args), {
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
  return r === '' || !r.startsWith('..') || r === '';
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
  // enumerate tracked paths at HEAD matching the frozen input set
  const out = git([
    'ls-tree', '-r', '--name-only', COMMIT_FULL,
    '--', 'web/src', 'web/tsconfig.json', 'web/tsconfig.app.json',
    'web/tsconfig.node.json', 'web/package.json', 'web/package-lock.json',
  ]);
  const all = out.split('\n').filter(Boolean);
  const re = /^web\/src\/.*\.(ts|tsx)$/;
  const src = all.filter((p) => re.test(p)).sort();
  const configs = all
    .filter((p) => /^web\/tsconfig.*\.json$/.test(p))
    .sort();
  const pkgs = all
    .filter((p) => p === 'web/package.json' || p === 'web/package-lock.json')
    .sort();
  return { src, configs, pkgs };
}

function buildInputHash(inputs) {
  // sha256 over sorted "relpath\n<file-sha256>\n" (relpath relative to web/)
  const lines = [];
  for (const repoRel of inputs.src.concat(inputs.configs, inputs.pkgs).sort()) {
    const webRel = repoRel.replace(/^web\//, '');
    const buf = gitBlob(repoRel);
    lines.push(webRel + '\n' + sha256Buf(buf) + '\n');
  }
  // already sorted by webRel-equivalent; sort again defensively on webRel
  const records = [];
  for (const repoRel of inputs.src.concat(inputs.configs, inputs.pkgs)) {
    const webRel = repoRel.replace(/^web\//, '');
    const buf = gitBlob(repoRel);
    records.push({ webRel: webRel, sha: sha256Buf(buf) });
  }
  records.sort((a, b) => (a.webRel < b.webRel ? -1 : a.webRel > b.webRel ? 1 : 0));
  const payload = records.map((r) => r.webRel + '\n' + r.sha + '\n').join('');
  return { hash: sha256Buf(Buffer.from(payload, 'utf8')), perFile: records };
}

// ---------------------------------------------------------------------------
// make the external node_modules resolvable from web/src WITHOUT polluting
// the repo: a transient symlink inside the throwaway checkout (web/.gitignore
// already ignores `node_modules`; the gate has already passed).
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
  const parsed = ts.parseJsonConfigFileContent(
    configFile.config,
    ts.sys,
    WEB_DIR
  );
  if (parsed.errors && parsed.errors.length) {
    // record but continue; non-fatal parse warnings of the config
  }
  const program = ts.createProgram(parsed.fileNames, parsed.options);
  return { program, parsed };
}

// ---------------------------------------------------------------------------
// symbol resolution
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
function canonicalKey(checker, symbol) {
  if (!symbol) return null;
  const canon = getCanonical(checker, symbol);
  if (!canon) return null;
  const decls = canon.declarations || [];
  const decl = canon.valueDeclaration || decls[0];
  if (!decl) return null;
  const sf = decl.getSourceFile();
  if (!isUnderWebSrc(sf.fileName)) return { external: true };
  const rel = toWebRel(sf.fileName);
  return {
    external: false,
    module: rel,
    name: canon.name,
    key: rel + '::' + canon.name,
  };
}

// ---------------------------------------------------------------------------
// declaration kind helpers
// ---------------------------------------------------------------------------
function localDeclKind(node) {
  switch (node.kind) {
    case ts.SyntaxKind.FunctionDeclaration:
      return 'function';
    case ts.SyntaxKind.ClassDeclaration:
      return 'class';
    case ts.SyntaxKind.InterfaceDeclaration:
      return 'interface';
    case ts.SyntaxKind.TypeAliasDeclaration:
      return 'type_alias';
    case ts.SyntaxKind.EnumDeclaration:
      return 'enum';
    case ts.SyntaxKind.VariableDeclaration:
      return node.parent && node.parent.kind === ts.SyntaxKind.VariableDeclarationList &&
        ts.getCombinedNodeFlags(node) & ts.NodeFlags.Const
        ? 'const'
        : 'let';
    default:
      return 'value';
  }
}

function pos(node) {
  const sf = node.getSourceFile();
  const lc = ts.getLineAndCharacterOfPosition(sf, node.getStart());
  return { line: lc.line + 1, column: lc.character + 1 };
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

  // ---- exports ----------------------------------------------------------
  // export records keyed by a stable per-record id; also map canonical_key ->
  // owning local record (to attach consumers).
  const exports = [];
  const canonicalOwner = new Map(); // canonical_key -> local export record

  function addExport(rec) {
    exports.push(rec);
  }

  function isExportedLocal(node) {
    // node can carry modifiers (function/class/interface/type/var-statement)
    if (!ts.canHaveModifiers || !ts.canHaveModifiers(node)) {
      // statements like VariableStatement still can; fallback
    }
    let mods = node.modifiers;
    if (!mods && node.parent && node.parent.kind === ts.SyntaxKind.VariableStatement) {
      mods = node.parent.modifiers;
    }
    if (!mods) return false;
    return mods.some(
      (m) =>
        m.kind === ts.SyntaxKind.ExportKeyword ||
        m.kind === ts.SyntaxKind.DefaultKeyword
    );
  }

  function recordLocalExport(node, nameNode, kind, isDefault) {
    const name = isDefault ? 'default' : nameNode && nameNode.text;
    if (!name) return;
    const rel = toWebRel(node.getSourceFile().fileName);
    // canonical = itself (local declaration). Resolve via checker for parity.
    let canonKey = rel + '::' + name;
    let canonModule = rel;
    let canonName = name;
    if (nameNode) {
      const sym = checker.getSymbolAtLocation(nameNode);
      if (sym) {
        const ck = canonicalKey(checker, sym);
        if (ck && !ck.external) {
          canonKey = ck.key;
          canonModule = ck.module;
          canonName = ck.name;
        }
      }
    }
    const rec = {
      export_key: rel + '::' + kind + '::' + name,
      module: rel,
      name: name,
      kind: kind,
      declaration: 'local',
      type_only:
        kind === 'interface' || kind === 'type_alias',
      canonical_key: canonKey,
      canonical_module: canonModule,
      canonical_name: canonName,
      line: pos(node).line,
      consumers: [],
    };
    addExport(rec);
    if (!canonicalOwner.has(canonKey)) canonicalOwner.set(canonKey, rec);
  }

  function recordReExport(curRel, specifier, moduleSpecifierText, isTypeOnly) {
    const exportedName = specifier.name ? specifier.name.text : null;
    if (!exportedName) return;
    // resolve canonical target via checker
    let canonKey = null,
      canonModule = null,
      canonName = null,
      external = false;
    const sym = checker.getSymbolAtLocation(specifier.name);
    if (sym) {
      const ck = canonicalKey(checker, sym);
      if (ck) {
        if (ck.external) {
          external = true;
        } else {
          canonKey = ck.key;
          canonModule = ck.module;
          canonName = ck.name;
        }
      }
    }
    const kind = isTypeOnly ? 'reexport_type' : 'reexport_value';
    const rec = {
      export_key: curRel + '::' + kind + '::' + exportedName,
      module: curRel,
      name: exportedName,
      kind: kind,
      declaration: 'reexport',
      type_only: isTypeOnly,
      canonical_key: canonKey,
      canonical_module: canonModule,
      canonical_name: canonName,
      from_module: moduleSpecifierText,
      external: external,
      line: pos(specifier).line,
      consumers: [],
    };
    addExport(rec);
    // the re-export itself is a (reexport) consumer of the canonical target
    if (canonKey) {
      addConsumer(canonKey, {
        module: curRel,
        name: exportedName,
        usage: 'reexport',
        type_only: isTypeOnly,
        line: rec.line,
        column: pos(specifier).column,
      });
    }
  }

  // ---- consumers --------------------------------------------------------
  // canonical_key -> array of consumer refs (value/type/reexport)
  const consumersByCanonical = new Map();
  function addConsumer(canonKey, ref) {
    if (!canonKey) return;
    let arr = consumersByCanonical.get(canonKey);
    if (!arr) {
      arr = [];
      consumersByCanonical.set(canonKey, arr);
    }
    arr.push(ref);
  }

  // non-local / dynamic import buckets
  const externalImports = []; // resolved but outside web/src (packages / lib)
  const unresolvedImports = []; // checker could not resolve
  const dynamicImports = []; // import() expressions
  const wildcardReexports = []; // export * from
  const namespaceImports = []; // import * as ns

  function recordNonLocalImport(kind, entry) {
    if (kind === 'external') externalImports.push(entry);
    else if (kind === 'unresolved') unresolvedImports.push(entry);
  }

  function moduleSpecifierText(node) {
    if (!node) return null;
    return node.text;
  }

  function resolveImportRef(curRel, refNameNode, localName, usage, typeOnly) {
    // usage: 'value' | 'type'
    const sym = checker.getSymbolAtLocation(refNameNode);
    if (!sym) {
      return { resolved: false };
    }
    const ck = canonicalKey(checker, sym);
    if (!ck) return { resolved: false };
    if (ck.external) return { resolved: true, external: true };
    addConsumer(ck.key, {
      module: curRel,
      name: localName,
      usage: usage,
      type_only: typeOnly,
      line: pos(refNameNode).line,
      column: pos(refNameNode).column,
    });
    return { resolved: true, external: false };
  }

  function visitImport(curRel, node) {
    const clause = node.importClause;
    const specText = moduleSpecifierText(node.moduleSpecifier);
    if (!clause) {
      // side-effect import: import './x' -- no bindings; record as external/unresolved
      return;
    }
    const clauseTypeOnly = !!clause.isTypeOnly;
    // default import
    if (clause.name) {
      const refNode = clause.name;
      const r = resolveImportRef(curRel, refNode, refNode.text, clauseTypeOnly ? 'type' : 'value', clauseTypeOnly);
      if (!r.resolved) {
        recordNonLocalImport('unresolved', {
          module: curRel, specifier: specText, names: [refNode.text],
          type_only: clauseTypeOnly, line: pos(refNode).line,
        });
      } else if (r.external) {
        recordNonLocalImport('external', {
          module: curRel, specifier: specText, names: [refNode.text],
          type_only: clauseTypeOnly, line: pos(refNode).line,
        });
      }
    }
    // named / namespace bindings
    if (clause.namedBindings) {
      const nb = clause.namedBindings;
      if (nb.kind === ts.SyntaxKind.NamedImports) {
        for (const sp of nb.elements) {
          const localName = sp.name.text;
          const typeOnly = clauseTypeOnly || !!sp.isTypeOnly;
          const r = resolveImportRef(curRel, sp.name, localName, typeOnly ? 'type' : 'value', typeOnly);
          if (!r.resolved) {
            recordNonLocalImport('unresolved', {
              module: curRel, specifier: specText, names: [sp.propertyName ? sp.propertyName.text : localName],
              type_only: typeOnly, line: pos(sp.name).line,
            });
          } else if (r.external) {
            recordNonLocalImport('external', {
              module: curRel, specifier: specText, names: [sp.propertyName ? sp.propertyName.text : localName],
              type_only: typeOnly, line: pos(sp.name).line,
            });
          }
        }
      } else if (nb.kind === ts.SyntaxKind.NamespaceImport) {
        // import * as ns -- cannot bind a single canonical at import site
        namespaceImports.push({
          module: curRel, specifier: specText, local: nb.name.text,
          type_only: clauseTypeOnly, line: pos(nb.name).line,
        });
      }
    }
  }

  function visitExportDecl(curRel, node) {
    const specText = moduleSpecifierText(node.moduleSpecifier);
    const isTypeOnly = !!node.isTypeOnly;
    if (node.exportClause) {
      if (node.exportClause.kind === ts.SyntaxKind.NamedExports) {
        for (const sp of node.exportClause.elements) {
          // each specifier is a re-export of `name` (propertyName optional)
          recordReExport(
            curRel,
            sp,
            specText,
            isTypeOnly || !!sp.isTypeOnly
          );
        }
      } else if (node.exportClause.kind === ts.SyntaxKind.NamespaceExport) {
        // export * as ns from './x'
        wildcardReexports.push({
          module: curRel, from_module: specText, as: node.exportClause.name.text,
          kind: 'namespace', line: pos(node).line,
        });
      }
    } else {
      // export * from './x'
      wildcardReexports.push({
        module: curRel, from_module: specText, as: null,
        kind: 'wildcard', line: pos(node).line,
      });
    }
  }

  function visitStatements(sf) {
    const curRel = toWebRel(sf.fileName);
    function walk(node) {
      if (node.kind === ts.SyntaxKind.ImportDeclaration) {
        visitImport(curRel, node);
        return;
      }
      if (node.kind === ts.SyntaxKind.ExportDeclaration) {
        visitExportDecl(curRel, node);
        return;
      }
      // exported local declarations
      switch (node.kind) {
        case ts.SyntaxKind.FunctionDeclaration:
        case ts.SyntaxKind.ClassDeclaration:
        case ts.SyntaxKind.InterfaceDeclaration:
        case ts.SyntaxKind.TypeAliasDeclaration:
        case ts.SyntaxKind.EnumDeclaration: {
          if (isExportedLocal(node)) {
            const isDefault = node.modifiers.some((m) => m.kind === ts.SyntaxKind.DefaultKeyword);
            recordLocalExport(node, node.name, localDeclKind(node), isDefault);
          }
          break;
        }
        case ts.SyntaxKind.VariableStatement: {
          if (isExportedLocal(node)) {
            for (const d of node.declarationList.declarations) {
              recordLocalExport(d, d.name, localDeclKind(d), false);
            }
          }
          break;
        }
        case ts.SyntaxKind.ExportAssignment: {
          // export default <expr>; record a "default" export pointing at the
          // expression's resolved symbol if any.
          const expr = node.expression;
          let nameNode = expr.kind === ts.SyntaxKind.Identifier ? expr : null;
          recordLocalExport(node, nameNode, 'default_export', true);
          break;
        }
        default:
          break;
      }
      // dynamic import() detection anywhere in the tree
      ts.forEachChild(node, walk);
    }
    // also need to descend into the file body for dynamic imports & nested
    function deepWalk(node) {
      if (
        node.kind === ts.SyntaxKind.CallExpression &&
        node.expression &&
        node.expression.kind === ts.SyntaxKind.ImportKeyword
      ) {
        const arg = node.arguments && node.arguments[0];
        dynamicImports.push({
          module: curRel,
          specifier: arg && arg.kind === ts.SyntaxKind.StringLiteral ? arg.text : null,
          line: pos(node).line,
        });
      }
      ts.forEachChild(node, deepWalk);
    }
    ts.forEachChild(sf, walk);
    ts.forEachChild(sf, deepWalk);
  }

  for (const sf of sourceFiles) visitStatements(sf);

  // attach resolved consumers to canonical-owning local export records
  for (const [ck, refs] of consumersByCanonical.entries()) {
    const owner = canonicalOwner.get(ck);
    if (owner) {
      owner.consumers = refs.slice();
    }
  }

  // ---- diagnostics RAW --------------------------------------------------
  const diagnostics = [];
  function pushDiag(d) {
    const sf = d.file;
    let rel = null;
    let line = null,
      column = null;
    if (sf) {
      if (isUnderWebSrc(sf.fileName) || isUnderWeb(sf.fileName)) {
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
  function sortConsumers(arr) {
    return arr.sort((a, b) => {
      return (
        (a.module < b.module ? -1 : a.module > b.module ? 1 : 0) ||
        (a.line - b.line) ||
        (a.column - b.column) ||
        (a.name < b.name ? -1 : a.name > b.name ? 1 : 0) ||
        (a.usage < b.usage ? -1 : a.usage > b.usage ? 1 : 0)
      );
    });
  }
  for (const e of exports) {
    e.consumers = sortConsumers(e.consumers);
  }
  exports.sort((a, b) => (a.export_key < b.export_key ? -1 : 1));

  const sortNonLocal = (arr) =>
    arr.sort((a, b) => {
      const am = a.module || '';
      const bm = b.module || '';
      return (
        (am < bm ? -1 : am > bm ? 1 : 0) ||
        ((a.specifier || '') < (b.specifier || '') ? -1 : (a.specifier || '') > (b.specifier || '') ? 1 : 0) ||
        (a.line - b.line)
      );
    });
  sortNonLocal(externalImports);
  sortNonLocal(unresolvedImports);
  sortNonLocal(dynamicImports);
  sortNonLocal(namespaceImports);
  wildcardReexports.sort((a, b) =>
    (a.module < b.module ? -1 : a.module > b.module ? 1 : 0) || a.line - b.line
  );
  diagnostics.sort((a, b) => {
    const af = a.file || '';
    const bf = b.file || '';
    return (
      (af < bf ? -1 : af > bf ? 1 : 0) ||
      (a.line == null ? -1 : b.line == null ? 1 : a.line - b.line) ||
      (a.code - b.code)
    );
  });

  // ---- input hashes -----------------------------------------------------
  const inputs = listFrozenInputs();
  const inputHash = buildInputHash(inputs);

  // ---- summary counts ---------------------------------------------------
  let valueConsumers = 0,
    typeConsumers = 0,
    reexportConsumers = 0;
  for (const e of exports) {
    for (const c of e.consumers) {
      if (c.usage === 'value') valueConsumers++;
      else if (c.usage === 'type') typeConsumers++;
      else if (c.usage === 'reexport') reexportConsumers++;
    }
  }

  const artifact = {
    meta: {
      task_id: 'ZSB-C03',
      source_base_commit: COMMIT_FULL,
      typescript_version: TS_VERSION,
      tsconfig_used: 'web/tsconfig.app.json',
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
        exports: exports.length,
        local_exports: exports.filter((e) => e.declaration === 'local').length,
        reexport_records: exports.filter((e) => e.declaration === 'reexport').length,
        value_consumers: valueConsumers,
        type_consumers: typeConsumers,
        reexport_consumers: reexportConsumers,
        external_imports: externalImports.length,
        unresolved_imports: unresolvedImports.length,
        dynamic_imports: dynamicImports.length,
        wildcard_reexports: wildcardReexports.length,
        namespace_imports: namespaceImports.length,
        diagnostics: diagnostics.length,
      },
    },
    exports: exports,
    external_imports: externalImports,
    unresolved_imports: unresolvedImports,
    dynamic_imports: dynamicImports,
    wildcard_reexports: wildcardReexports,
    namespace_imports: namespaceImports,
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

const json = JSON.stringify(artifact, null, 2) + '\n';
fs.mkdirSync(path.dirname(OUT), { recursive: true });
fs.writeFileSync(OUT, json, 'utf8');
const outSha = sha256Buf(fs.readFileSync(OUT));
process.stdout.write(
  JSON.stringify(
    {
      ok: true,
      out: OUT,
      sha256: outSha,
      source_base_commit: COMMIT_FULL,
      typescript_version: TS_VERSION,
      input_sha256: artifact.meta.input_sha256,
      counts: artifact.meta.counts,
    },
    null,
    2
  ) + '\n'
);
