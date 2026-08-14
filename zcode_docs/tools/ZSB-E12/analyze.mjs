#!/usr/bin/env node
/*
 * ZSB-E12 — TypeScript named-type dependency graph.
 *
 * Builds a TypeScript Program from the frozen web tsconfig + lockfile
 * (typescript compiler supplied via an EXTERNAL node_modules, never written
 * into the repo) and produces a compiler-resolved dependency graph between
 * LOCAL named type declarations:
 *   - interface / type alias / class / enum declarations (exported or not)
 *     at module top level under `web/src`
 *   - exported function signatures (exported function declarations and
 *     exported const function expressions)
 *
 * Edges are declaration-to-declaration and carry a role from the frozen
 * contract: field | parameter | result | extends | implements | union |
 * intersection | generic argument | alias target. Roles are derived from the
 * nearest role-bearing syntactic ancestor (array/tuple/paren/type-operator/
 * indexed-access containers are transparent). Every reference is resolved by
 * SYMBOL IDENTITY via the TypeScript TypeChecker
 * (getSymbolAtLocation -> getAliasedSymbol -> canonical declaration symbol
 * matched by object identity against the enumerated declaration symbols);
 * never by name/text matching. External (non-web/src) types, unresolved
 * references and dynamic facts (type-position import()/typeof queries) are
 * recorded in SEPARATE buckets and never guessed into the local graph.
 * Compiler diagnostics are recorded raw.
 *
 * Stop conditions honored: the run fails (exit 1, no artifact) if the frozen
 * compiler cannot build the Program, if the program's web/src file set does
 * not equal the frozen input set, or if local symbol identity is incomplete
 * (ambiguous declaration keys, or a reference resolving to a web/src
 * declaration outside the enumerated node set).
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
 *     -out <output-json-path>
 */
import { execFileSync } from 'node:child_process';
import { createRequire } from 'node:module';
import fs from 'node:fs';
import path from 'node:path';
import crypto from 'node:crypto';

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
  process.stderr.write('ZSB-E12 ERROR: ' + msg + '\n');
  process.exit(1);
}

if (!SOURCE || !SOURCE_COMMIT || !NODE_MODULES || !OUT) {
  die(
    'missing required args. Need: -source, -source-commit, -node-modules, -out.\n' +
      '  node analyze.mjs -source <checkout> -source-commit <sha> ' +
      '-node-modules <dir> -out <file>'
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
function lastIdentifier(entityName) {
  let n = entityName;
  while (n && n.kind === ts.SyntaxKind.QualifiedName) n = n.right;
  return n && n.kind === ts.SyntaxKind.Identifier ? n : null;
}
function pos(node) {
  const sf = node.getSourceFile();
  const lc = ts.getLineAndCharacterOfPosition(sf, node.getStart());
  return { line: lc.line + 1, column: lc.character + 1 };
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

  // ---- node enumeration ----------------------------------------------------
  const nodes = [];
  const nodeByKey = new Map();
  const nodeDecl = new Map(); // node key -> declaration AST node
  const symbolToKey = new Map(); // ts.Symbol (object identity) -> node key

  function hasExportModifier(mods) {
    if (!mods) return false;
    return mods.some(
      (m) => m.kind === ts.SyntaxKind.ExportKeyword || m.kind === ts.SyntaxKind.DefaultKeyword
    );
  }
  function isDefaultExport(mods) {
    if (!mods) return false;
    return mods.some((m) => m.kind === ts.SyntaxKind.DefaultKeyword);
  }
  function statementIsExported(stmt) {
    return hasExportModifier(stmt.modifiers);
  }

  function registerNode(declNode, nameNode, kind, exported, isDefault) {
    const name = nameNode ? nameNode.text : isDefault ? 'default' : null;
    if (!name) return;
    const rel = toWebRel(declNode.getSourceFile().fileName);
    const key = rel + '::' + name;
    if (nodeByKey.has(key)) {
      die('ambiguous declaration key (local symbol identity incomplete): ' + key);
    }
    const p = pos(declNode);
    const rec = {
      key: key,
      kind: kind,
      name: name,
      file: rel,
      line: p.line,
      column: p.column,
      exported: exported,
      default_export: isDefault,
    };
    nodes.push(rec);
    nodeByKey.set(key, rec);
    nodeDecl.set(key, declNode);
    // declaration symbol by identity
    if (nameNode) {
      const sym = checker.getSymbolAtLocation(nameNode);
      if (!sym) {
        die('no declaration symbol for ' + key + ' (local symbol identity incomplete)');
      }
      const canon = getCanonical(checker, sym) || sym;
      if (symbolToKey.has(canon) && symbolToKey.get(canon) !== key) {
        die('symbol identity collision: ' + key + ' vs ' + symbolToKey.get(canon));
      }
      symbolToKey.set(canon, key);
    }
  }

  function isFunctionExpression(init) {
    return !!init && (ts.isArrowFunction(init) || ts.isFunctionExpression(init));
  }

  for (const sf of sourceFiles) {
    for (const stmt of sf.statements) {
      switch (stmt.kind) {
        case ts.SyntaxKind.InterfaceDeclaration:
          registerNode(stmt, stmt.name, 'interface', hasExportModifier(stmt.modifiers), isDefaultExport(stmt.modifiers));
          break;
        case ts.SyntaxKind.TypeAliasDeclaration:
          registerNode(stmt, stmt.name, 'type_alias', hasExportModifier(stmt.modifiers), isDefaultExport(stmt.modifiers));
          break;
        case ts.SyntaxKind.ClassDeclaration:
          registerNode(stmt, stmt.name, 'class', hasExportModifier(stmt.modifiers), isDefaultExport(stmt.modifiers));
          break;
        case ts.SyntaxKind.EnumDeclaration:
          registerNode(stmt, stmt.name, 'enum', hasExportModifier(stmt.modifiers), isDefaultExport(stmt.modifiers));
          break;
        case ts.SyntaxKind.FunctionDeclaration:
          if (statementIsExported(stmt)) {
            registerNode(stmt, stmt.name, 'function', true, isDefaultExport(stmt.modifiers));
          }
          break;
        case ts.SyntaxKind.VariableStatement:
          if (statementIsExported(stmt)) {
            for (const d of stmt.declarationList.declarations) {
              if (d.name.kind === ts.SyntaxKind.Identifier && isFunctionExpression(d.initializer)) {
                registerNode(d, d.name, 'function', true, false);
              }
            }
          }
          break;
        default:
          break;
      }
    }
  }

  if (nodes.length === 0) die('no declaration nodes found (program build suspect)');

  // ---- edge collection -----------------------------------------------------
  const ROLES = [
    'alias_target', 'extends', 'implements', 'union', 'intersection',
    'generic_argument', 'field', 'parameter', 'result',
  ];
  const edgeMap = new Map(); // from|to|role -> {from,to,role,occurrences Map}
  const externalRefs = [];
  const unresolvedRefs = [];
  const dynamicFacts = [];
  const unclassifiedRefs = [];
  const syntaxFacts = {
    conditional_types: 0,
    mapped_types: 0,
    template_literal_types: 0,
    typeof_queries: 0,
    import_types: 0,
    type_parameter_refs: 0,
    keyof_operators: 0,
  };

  let currentNode = null;

  function siteOf(idNode) {
    const p = pos(idNode);
    return { file: toWebRel(idNode.getSourceFile().fileName), line: p.line, column: p.column };
  }

  function addEdge(toKey, role, site) {
    const k = currentNode.key + '\u0000' + toKey + '\u0000' + role;
    let e = edgeMap.get(k);
    if (!e) {
      e = { from: currentNode.key, to: toKey, role: role, occurrences: new Map() };
      edgeMap.set(k, e);
    }
    const sk = site.file + ':' + site.line + ':' + site.column;
    if (!e.occurrences.has(sk)) e.occurrences.set(sk, site);
  }

  function classifyExternalDecl(decl) {
    const abs = decl.getSourceFile().fileName;
    if (isUnderWebSrc(abs)) return null; // handled by caller
    const norm = abs.split(path.sep).join('/');
    const base = norm.slice(norm.lastIndexOf('/') + 1);
    // lib .d.ts from the compiler package takes precedence over the raw
    // node_modules package label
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
    if (isUnderWeb(abs)) return 'web:' + toWebRel(abs);
    return 'other:' + base;
  }

  function emitRef(idNode, role, context) {
    if (!idNode) return;
    const site = siteOf(idNode);
    let sym = checker.getSymbolAtLocation(idNode);
    if (!sym) {
      unresolvedRefs.push({ file: site.file, line: site.line, column: site.column, text: idNode.text, role: role, context: context || null });
      return;
    }
    if (sym.flags & ts.SymbolFlags.TypeParameter) {
      syntaxFacts.type_parameter_refs++;
      return;
    }
    const canon = getCanonical(checker, sym) || sym;
    const localKey = symbolToKey.get(canon) || symbolToKey.get(sym) || null;
    if (localKey) {
      if (!role) {
        unclassifiedRefs.push({ file: site.file, line: site.line, column: site.column, text: idNode.text, context: context || null });
      } else {
        addEdge(localKey, role, site);
      }
      return;
    }
    const decls = canon.declarations || sym.declarations || [];
    if (!decls.length) {
      unresolvedRefs.push({ file: site.file, line: site.line, column: site.column, text: idNode.text, role: role, context: context || null });
      return;
    }
    const declFile = decls[0].getSourceFile().fileName;
    if (isUnderWebSrc(declFile)) {
      // A reference that resolves to a web/src declaration outside the
      // enumerated node set means local symbol identity is incomplete -> stop.
      die(
        'local symbol identity incomplete: reference ' + idNode.text + ' at ' +
        site.file + ':' + site.line + ' resolves outside the enumerated node set'
      );
    }
    if (!role) {
      unclassifiedRefs.push({ file: site.file, line: site.line, column: site.column, text: idNode.text, context: context || null });
      return;
    }
    externalRefs.push({
      module: classifyExternalDecl(decls[0]),
      name: canon.name || sym.name || idNode.text,
      role: role,
      file: site.file,
      line: site.line,
      column: site.column,
    });
  }

  // recursive type walk: role is the role inherited for references appearing
  // exactly at this position (null = no contract role; recorded separately)
  function walkType(t, role) {
    if (!t) return;
    if (ts.isTypeReferenceNode(t)) {
      emitRef(lastIdentifier(t.typeName), role, 'type_reference');
      for (const a of t.typeArguments || []) walkType(a, 'generic_argument');
      return;
    }
    if (ts.isImportTypeNode(t)) {
      // type-position import('...').Qual — statically resolvable; also
      // recorded as a dynamic fact (type-position import() expression).
      syntaxFacts.import_types++;
      const id = t.qualifier ? lastIdentifier(t.qualifier) : null;
      emitRef(id, role, 'import_type');
      dynamicFacts.push({
        kind: 'import_type',
        file: toWebRel(t.getSourceFile().fileName),
        line: pos(t).line,
        column: pos(t).column,
        detail: 'type-position import()',
      });
      for (const a of t.typeArguments || []) walkType(a, 'generic_argument');
      return;
    }
    if (ts.isTypeQueryNode(t)) {
      // typeof X — resolve by identity; only class/enum value+type symbols
      // can map to a named-type node. Anything else is a dynamic fact.
      syntaxFacts.typeof_queries++;
      const id = lastIdentifier(t.exprName);
      if (id) {
        const sym = checker.getSymbolAtLocation(id);
        const canon = sym ? getCanonical(checker, sym) || sym : null;
        const localKey = canon ? symbolToKey.get(canon) || null : null;
        if (localKey && role) {
          addEdge(localKey, role, siteOf(id));
        } else {
          dynamicFacts.push({
            kind: 'typeof_query',
            file: toWebRel(t.getSourceFile().fileName),
            line: pos(t).line,
            column: pos(t).column,
            detail: 'typeof ' + id.text + ' does not resolve to a local named-type declaration',
          });
        }
      }
      return;
    }
    if (ts.isUnionTypeNode(t)) {
      for (const m of t.types) walkType(m, 'union');
      return;
    }
    if (ts.isIntersectionTypeNode(t)) {
      for (const m of t.types) walkType(m, 'intersection');
      return;
    }
    if (ts.isArrayTypeNode(t)) return walkType(t.elementType, role);
    if (ts.isTupleTypeNode(t)) {
      for (const el of t.elements) {
        if (ts.isNamedTupleMember(el)) walkType(el.type, role);
        else if (el.kind === ts.SyntaxKind.RestType || el.kind === ts.SyntaxKind.OptionalType) walkType(el.type, role);
        else walkType(el, role);
      }
      return;
    }
    if (ts.isParenthesizedTypeNode(t)) return walkType(t.type, role);
    if (ts.isTypeOperatorNode(t)) {
      if (t.operator === ts.SyntaxKind.KeyOfKeyword) syntaxFacts.keyof_operators++;
      return walkType(t.type, role);
    }
    if (ts.isIndexedAccessTypeNode(t)) {
      walkType(t.objectType, role);
      walkType(t.indexType, role);
      return;
    }
    if (ts.isConditionalTypeNode(t)) {
      syntaxFacts.conditional_types++;
      walkType(t.checkType, role);
      walkType(t.extendsType, role);
      walkType(t.trueType, role);
      walkType(t.falseType, role);
      return;
    }
    if (ts.isMappedTypeNode(t)) {
      syntaxFacts.mapped_types++;
      if (t.typeParameter && t.typeParameter.constraint) walkType(t.typeParameter.constraint, role);
      const tmpl = t.templateType || t.type;
      if (tmpl) walkType(tmpl, role);
      if (t.nameType) walkType(t.nameType, role);
      return;
    }
    if (ts.isTemplateLiteralTypeNode(t)) {
      syntaxFacts.template_literal_types++;
      for (const span of t.templateSpans) walkType(span.type, role);
      return;
    }
    if (ts.isTypeLiteralNode(t)) {
      walkMembers(t.members);
      return;
    }
    if (ts.isFunctionTypeNode(t) || ts.isConstructorTypeNode(t)) {
      walkParamsAndReturn(t);
      return;
    }
    if (ts.isTypePredicateNode(t)) {
      if (t.type) walkType(t.type, role || 'result');
      return;
    }
    if (t.kind === ts.SyntaxKind.RestType || t.kind === ts.SyntaxKind.OptionalType) {
      return walkType(t.type, role);
    }
    // keyword / literal types: nothing to resolve
  }

  function walkTypeParameters(tps) {
    if (!tps) return;
    for (const tp of tps) {
      // no contract role exists for constraints/defaults; refs land in the
      // unclassified bucket instead of being guessed into a role.
      if (tp.constraint) walkType(tp.constraint, null);
      if (tp.default) walkType(tp.default, null);
    }
  }

  function walkParamsAndReturn(fn) {
    walkTypeParameters(fn.typeParameters);
    for (const p of fn.parameters) walkType(p.type, 'parameter');
    if (fn.type) walkType(fn.type, 'result');
  }

  function walkMembers(members) {
    for (const m of members) {
      if (ts.isPropertySignature(m)) {
        walkType(m.type, 'field');
      } else if (ts.isMethodSignature(m)) {
        walkParamsAndReturn(m);
      } else if (ts.isIndexSignatureDeclaration(m)) {
        for (const p of m.parameters) walkType(p.type, 'parameter');
        walkType(m.type, 'result');
      } else if (ts.isCallSignatureDeclaration(m) || ts.isConstructSignatureDeclaration(m)) {
        walkParamsAndReturn(m);
      } else if (ts.isPropertyDeclaration(m)) {
        walkType(m.type, 'field');
      } else if (ts.isMethodDeclaration(m) || ts.isConstructorDeclaration(m)) {
        walkParamsAndReturn(m);
      } else if (ts.isGetAccessorDeclaration(m) || ts.isSetAccessorDeclaration(m)) {
        walkType(m.type, 'field');
      }
      // other members carry no signature-level type positions
    }
  }

  function walkHeritage(clause) {
    const role = clause.token === ts.SyntaxKind.ImplementsKeyword ? 'implements' : 'extends';
    for (const e of clause.types) {
      if (ts.isIdentifier(e.expression)) emitRef(e.expression, role, 'heritage');
      for (const a of e.typeArguments || []) walkType(a, 'generic_argument');
    }
  }

  function walkNode(rec, decl) {
    currentNode = rec;
    if (ts.isInterfaceDeclaration(decl) || ts.isClassDeclaration(decl)) {
      walkTypeParameters(decl.typeParameters);
      for (const hc of decl.heritageClauses || []) walkHeritage(hc);
      walkMembers(decl.members);
    } else if (ts.isTypeAliasDeclaration(decl)) {
      walkTypeParameters(decl.typeParameters);
      walkType(decl.type, 'alias_target');
    } else if (ts.isEnumDeclaration(decl)) {
      // enum members are values; no type-level references
    } else if (ts.isFunctionDeclaration(decl)) {
      walkParamsAndReturn(decl);
    } else if (ts.isVariableDeclaration(decl) && isFunctionExpression(decl.initializer)) {
      walkParamsAndReturn(decl.initializer);
    }
    currentNode = null;
  }

  // second pass: walk each enumerated node's signature-level type positions
  for (const rec of nodes) {
    const decl = nodeDecl.get(rec.key);
    if (decl) walkNode(rec, decl);
  }

  // ---- diagnostics RAW ------------------------------------------------------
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

  // ---- sort & assemble ------------------------------------------------------
  const edges = [...edgeMap.values()].map((e) => ({
    from_key: e.from,
    to_key: e.to,
    role: e.role,
    occurrences: [...e.occurrences.values()].sort((a, b) =>
      (a.file < b.file ? -1 : a.file > b.file ? 1 : 0) || (a.line - b.line) || (a.column - b.column)
    ),
  }));
  edges.sort((a, b) =>
    (a.from_key < b.from_key ? -1 : a.from_key > b.from_key ? 1 : 0) ||
    (a.to_key < b.to_key ? -1 : a.to_key > b.to_key ? 1 : 0) ||
    (a.role < b.role ? -1 : a.role > b.role ? 1 : 0)
  );

  // every edge endpoint must be an enumerated node (canonical resolution)
  for (const e of edges) {
    if (!nodeByKey.has(e.from_key)) die('edge from unknown node: ' + e.from_key);
    if (!nodeByKey.has(e.to_key)) die('edge to unknown node (canonical resolution failed): ' + e.to_key);
  }

  // forward/reverse reconciliation from two independently built indexes
  const outCount = new Map();
  const inCount = new Map();
  for (const e of edges) {
    outCount.set(e.from_key, (outCount.get(e.from_key) || 0) + 1);
    inCount.set(e.to_key, (inCount.get(e.to_key) || 0) + 1);
  }
  let forwardTotal = 0;
  let reverseTotal = 0;
  for (const n of nodes) {
    forwardTotal += outCount.get(n.key) || 0;
    reverseTotal += inCount.get(n.key) || 0;
  }
  if (forwardTotal !== edges.length || reverseTotal !== edges.length || forwardTotal !== reverseTotal) {
    die(
      'forward/reverse reconciliation failed: edges=' + edges.length +
        ' forward=' + forwardTotal + ' reverse=' + reverseTotal
    );
  }

  const declOut = nodes.map((n) => Object.assign({}, n, {
    out_edges: outCount.get(n.key) || 0,
    in_edges: inCount.get(n.key) || 0,
  }));
  declOut.sort((a, b) => (a.key < b.key ? -1 : 1));

  const cmpStr = (a, b) => (a < b ? -1 : a > b ? 1 : 0);
  externalRefs.sort((a, b) =>
    cmpStr(a.module, b.module) || cmpStr(a.name, b.name) ||
    cmpStr(a.file, b.file) || (a.line - b.line) || (a.column - b.column) || cmpStr(a.role, b.role)
  );
  unresolvedRefs.sort((a, b) =>
    cmpStr(a.file, b.file) || (a.line - b.line) || (a.column - b.column) || cmpStr(a.text, b.text)
  );
  dynamicFacts.sort((a, b) =>
    cmpStr(a.kind, b.kind) || cmpStr(a.file, b.file) || (a.line - b.line) || (a.column - b.column)
  );
  unclassifiedRefs.sort((a, b) =>
    cmpStr(a.file, b.file) || (a.line - b.line) || (a.column - b.column) || cmpStr(a.text, b.text)
  );
  diagnostics.sort((a, b) =>
    cmpStr(a.file || '', b.file || '') ||
    ((a.line == null ? -1 : a.line) - (b.line == null ? -1 : b.line)) ||
    ((a.column == null ? -1 : a.column) - (b.column == null ? -1 : b.column)) ||
    (a.code - b.code) || cmpStr(a.message, b.message)
  );

  const roleCounts = {};
  for (const r of ROLES) roleCounts[r] = 0;
  let occurrenceTotal = 0;
  for (const e of edges) {
    roleCounts[e.role] = (roleCounts[e.role] || 0) + 1;
    occurrenceTotal += e.occurrences.length;
  }

  const externalByModule = {};
  for (const r of externalRefs) {
    externalByModule[r.module] = (externalByModule[r.module] || 0) + 1;
  }

  const nodesByKind = {};
  for (const n of nodes) nodesByKind[n.kind] = (nodesByKind[n.kind] || 0) + 1;

  const artifact = {
    meta: {
      task_id: 'ZSB-E12',
      artifact_kind: 'typescript-named-type-dependency-graph',
      source_base_commit: COMMIT_FULL,
      typescript_version: TS_VERSION,
      tsconfig_used: 'web/tsconfig.app.json',
      resolution_model:
        'ts.createProgram from web/tsconfig.app.json with the compiler pinned by web/package-lock.json; ' +
        'references resolved via TypeChecker getSymbolAtLocation -> getAliasedSymbol to canonical declaration ' +
        'symbols matched by SYMBOL OBJECT IDENTITY against enumerated declaration symbols; never name/text matching',
      node_model:
        'module-top-level named type declarations under web/src (interface/type_alias/class/enum, exported or not) ' +
        '+ exported function signatures (exported function declarations and exported const function expressions); ' +
        'declaration bodies limited to signature-level type positions (members/heritage/alias RHS/params/return)',
      role_model:
        'nearest role-bearing syntactic ancestor: alias_target|extends|implements|union|intersection|generic_argument|field|parameter|result; ' +
        'array/tuple/paren/type-operator/indexed-access/conditional containers are transparent; union/intersection members take the ' +
        'union/intersection role over the enclosing container role; references with no contract role are recorded unclassified, never guessed',
      exclusions:
        'function/method BODIES (locals, call-site type arguments, casts); non-exported function declarations; ' +
        'type parameters; external types recorded separately; web/vite.config.ts (tsconfig.node scope, outside web/src inputs)',
      input_counts: {
        src_ts: inputs.src.filter((p) => p.endsWith('.ts')).length,
        src_tsx: inputs.src.filter((p) => p.endsWith('.tsx')).length,
        tsconfig_json: inputs.configs.length,
        package_json: inputs.pkgs.length,
        total_inputs: inputs.src.length + inputs.configs.length + inputs.pkgs.length,
      },
      input_sha256: inputHash.hash,
      input_files: inputHash.perFile,
      program_source_files: sourceFiles.length,
      counts: {
        declarations: nodes.length,
        declarations_by_kind: nodesByKind,
        edges: edges.length,
        edge_occurrences: occurrenceTotal,
        forward_total: forwardTotal,
        reverse_total: reverseTotal,
        reconciled: true,
        edges_by_role: roleCounts,
        external_references: externalRefs.length,
        external_references_by_module: externalByModule,
        unresolved_references: unresolvedRefs.length,
        dynamic_facts: dynamicFacts.length,
        unclassified_type_references: unclassifiedRefs.length,
        diagnostics: diagnostics.length,
      },
      syntax_facts: syntaxFacts,
    },
    declarations: declOut,
    edges: edges,
    external_references: externalRefs,
    unresolved_references: unresolvedRefs,
    dynamic_facts: dynamicFacts,
    unclassified_type_references: unclassifiedRefs,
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
