#!/usr/bin/env node
/*
 * ZSB-E15 - Web route and navigation surface index.
 *
 * Builds a TypeScript Program from the frozen web/tsconfig.app.json using the
 * typescript compiler version pinned by the frozen web/package-lock.json
 * (compiler supplied via an EXTERNAL node_modules, never written into the
 * repo) and records the route/navigation surface of `web/src` as mechanical
 * facts:
 *
 *   - route-table API calls (createBrowserRouter / createHashRouter /
 *     createMemoryRouter / useRoutes) whose argument is a literal array of
 *     route object literals, including nested `children`
 *   - `<Route path=... element=...>` JSX declarations (nested via JSX parents)
 *   - each route's `path` (string literal preserved verbatim; params `:seg`
 *     and splat `*` marked mechanically; non-literal `path` recorded as
 *     dynamic, never guessed), `index`, `element` component symbol (resolved
 *     by TypeChecker identity to its canonical declaration under web/src)
 *   - `<Link to=...>` / `<NavLink to=...>` destinations (literal preserved;
 *     expressions recorded as dynamic with the expression kind + source text)
 *   - `useNavigate()` bindings and `navigate(...)` call targets
 *
 * Every router API symbol (createBrowserRouter, Link, NavLink, ...) is
 * resolved by SYMBOL IDENTITY via the TypeChecker: a usage counts only when
 * the checker resolves it to the very export symbol of the `react-router-dom`
 * module (canonical alias chain + declaration identity). There is NO text
 * matching anywhere.
 *
 * Stop conditions honored: if the react-router-dom module symbol cannot be
 * resolved, if any react-router-dom import binding fails identity resolution,
 * if a route-table argument / `children` array is not a static array literal
 * of object literals (shape requires runtime interpretation), or if the
 * Program has blocking (error) diagnostics, the tool exits 1 and writes NO
 * artifact. No product route is changed or validated; nothing is guessed.
 *
 * Provenance gate: -source <checkout> + -source-commit <sha> are mandatory.
 * Before any analysis the tool verifies the checkout is a clean git work tree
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

const TASK_ID = 'ZSB-E15';
const ROUTER_MODULE = 'react-router-dom';
// Router APIs recognized by this index (exactly the frozen issue surface):
// route-table APIs taking a literal route-object array...
const ROUTE_TABLE_APIS = ['createBrowserRouter', 'createHashRouter', 'createMemoryRouter', 'useRoutes'];
// ...the JSX route declaration element, and navigation surfaces.
const ROUTE_JSX = 'Route';
const NAVIGATION_JSX = ['Link', 'NavLink'];
const NAVIGATE_HOOK = 'useNavigate';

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
  process.stderr.write(TASK_ID + ' ERROR: ' + msg + '\n');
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
// git helpers (operate on the -source checkout; READ-ONLY apart from the
// transient web/node_modules symlink created after the gate passes)
// ---------------------------------------------------------------------------
function git(gitArgs, opts) {
  return execFileSync('git', ['-C', SOURCE].concat(gitArgs), Object.assign({
    encoding: 'utf8',
    maxBuffer: 64 * 1024 * 1024,
  }, opts || {}));
}
function gitText(gitArgs) {
  return git(gitArgs).trim();
}

// ---------------------------------------------------------------------------
// PROVENANCE GATE (mandatory, runs before any analysis / artifact)
// ---------------------------------------------------------------------------
function provenanceGate() {
  // (1) inside a work tree
  let inside;
  try {
    inside = gitText(['rev-parse', '--is-inside-work-tree']);
  } catch (e) {
    die('provenance gate: not a git work tree (-source=' + SOURCE + '): ' + e.message);
  }
  if (inside !== 'true') {
    die('provenance gate: -source is not inside a git work tree');
  }

  // resolve declared commit to full sha via the same object database
  let declaredFull;
  try {
    declaredFull = gitText(['rev-parse', SOURCE_COMMIT + '^{commit}']);
  } catch (e) {
    die('provenance gate: -source-commit ' + SOURCE_COMMIT + ' is not a valid commit: ' + e.message);
  }

  // (2) HEAD == declared commit
  const head = gitText(['rev-parse', 'HEAD']);
  if (head !== declaredFull) {
    die(
      'provenance gate: HEAD ' + head + ' != declared ' + declaredFull +
        ' (-source-commit ' + SOURCE_COMMIT + ')'
    );
  }

  // (3) working tree clean
  const status = git(['status', '--porcelain']);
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

// ---------------------------------------------------------------------------
// frozen input enumeration + hashing (read from git object store at HEAD)
// Issue inputs: git-tracked web/src .ts/.tsx files, web tsconfig files and
// the frozen package lock at the source base.
// ---------------------------------------------------------------------------
function gitBlob(relToRepo) {
  return git(['show', COMMIT_FULL + ':' + relToRepo], { encoding: 'buffer' });
}
function sha256Buf(buf) {
  return crypto.createHash('sha256').update(buf).digest('hex');
}

function listFrozenInputs() {
  const out = gitText([
    'ls-tree', '-r', '--name-only', COMMIT_FULL,
    '--', 'web/src', 'web/tsconfig.json', 'web/tsconfig.app.json',
    'web/tsconfig.node.json', 'web/package-lock.json',
  ]);
  const all = out.split('\n').filter(Boolean);
  const src = all.filter((p) => /^web\/src\/.*\.(ts|tsx)$/.test(p)).sort();
  const configs = all.filter((p) => /^web\/tsconfig.*\.json$/.test(p)).sort();
  const locks = all.filter((p) => p === 'web/package-lock.json').sort();
  return { src: src, configs: configs, locks: locks };
}

function buildInputHash(inputs) {
  const records = [];
  for (const repoRel of inputs.src.concat(inputs.configs, inputs.locks)) {
    const webRel = repoRel.replace(/^web\//, '');
    const buf = gitBlob(repoRel);
    records.push({ webRel: webRel, sha: sha256Buf(buf) });
  }
  records.sort((a, b) => (a.webRel < b.webRel ? -1 : a.webRel > b.webRel ? 1 : 0));
  const payload = records.map((r) => r.webRel + '\n' + r.sha + '\n').join('');
  return { hash: sha256Buf(Buffer.from(payload, 'utf8')), perFile: records };
}

function frozenPackageLock() {
  return JSON.parse(gitBlob('web/package-lock.json').toString('utf8'));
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
  if (parsed.errors && parsed.errors.length) {
    const msgs = parsed.errors.map((e) => ts.flattenDiagnosticMessageText(e.messageText, ' ')).join('; ');
    die('tsconfig parse errors: ' + msgs);
  }
  const program = ts.createProgram(parsed.fileNames, parsed.options);
  return { program: program, parsed: parsed };
}

// ---------------------------------------------------------------------------
// small helpers
// ---------------------------------------------------------------------------
function pos(node) {
  const sf = node.getSourceFile();
  const lc = ts.getLineAndCharacterOfPosition(sf, node.getStart(sf));
  return { line: lc.line + 1, column: lc.character + 1 };
}
function nodeSourceText(node) {
  const sf = node.getSourceFile();
  return node.getText(sf);
}
function kindName(node) {
  return ts.SyntaxKind[node.kind] || String(node.kind);
}
function nameOf(nameNode) {
  if (nameNode.text !== undefined) return nameNode.text;
  return nodeSourceText(nameNode);
}

// ---------------------------------------------------------------------------
// symbol identity resolution (TypeChecker only; NO text matching)
// ---------------------------------------------------------------------------
function makeIdentityResolver(checker) {
  function canonicalSymbol(symbol) {
    let s = symbol;
    let guard = 0;
    while (s && (s.flags & ts.SymbolFlags.Alias) && guard < 64) {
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
  // Stable declaration-identity key: canonical symbol -> declaration file +
  // node start (+ symbol name as sanity tiebreaker). Two references resolve
  // to the SAME symbol iff their canonical declaration identity keys match.
  function declIdentityKey(canon) {
    if (!canon) return null;
    const decl = canon.valueDeclaration || (canon.declarations && canon.declarations[0]);
    if (!decl) return null;
    const sf = decl.getSourceFile();
    return sf.fileName + '#' + decl.getStart(sf) + '#' + canon.getName();
  }
  return { canonicalSymbol: canonicalSymbol, declIdentityKey: declIdentityKey };
}

// ---------------------------------------------------------------------------
// expression classification (literal vs dynamic; never guessed)
// ---------------------------------------------------------------------------
function classifyPathExpression(init) {
  if (init.kind === ts.SyntaxKind.StringLiteral) {
    return { kind: 'literal', value: init.text };
  }
  return { kind: 'dynamic', expression_kind: kindName(init), expression: nodeSourceText(init) };
}
function pathFacts(value) {
  // mechanical string facts on a LITERAL path only
  const segments = value.split('/').filter((s) => s !== '');
  const params = segments.filter((s) => s.startsWith(':')).map((s) => s.slice(1));
  const splat = segments.some((s) => s === '*');
  return { params: params, splat: splat };
}

// ---------------------------------------------------------------------------
// main analysis
// ---------------------------------------------------------------------------
function analyze() {
  const built = buildProgram();
  const program = built.program;
  const checker = program.getTypeChecker();
  const id = makeIdentityResolver(checker);

  const sourceFiles = program
    .getSourceFiles()
    .filter((sf) => isUnderWebSrc(sf.fileName))
    .sort((a, b) => (a.fileName < b.fileName ? -1 : 1));

  // ---- frozen inputs + program file-set reconciliation --------------------
  const inputs = listFrozenInputs();
  const inputHash = buildInputHash(inputs);
  const programWebRel = sourceFiles.map((sf) => toWebRel(sf.fileName)).sort();
  const inputWebRel = inputs.src.map((p) => p.replace(/^web\//, '')).sort();
  if (JSON.stringify(programWebRel) !== JSON.stringify(inputWebRel)) {
    die(
      'program file set != frozen input set.\n  program-only: ' +
        programWebRel.filter((p) => inputWebRel.indexOf(p) < 0).join(', ') +
        '\n  input-only: ' + inputWebRel.filter((p) => programWebRel.indexOf(p) < 0).join(', ')
    );
  }

  // ---- diagnostics (blocking = any error; all recorded raw) ---------------
  const diagnostics = [];
  let blocking = 0;
  function pushDiag(d) {
    const sf = d.file;
    let rel = null;
    let line = null;
    let column = null;
    if (sf) {
      if (isUnderWebSrc(sf.fileName)) {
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
    const rec = {
      file: rel,
      category: ts.DiagnosticCategory[d.category].toLowerCase(),
      code: d.code,
      message: ts.flattenDiagnosticMessageText(d.messageText, '\n'),
      line: line,
      column: column,
    };
    diagnostics.push(rec);
    if (rec.category === 'error') blocking++;
  }
  for (const sf of sourceFiles) {
    for (const d of program.getSyntacticDiagnostics(sf)) pushDiag(d);
    for (const d of program.getSemanticDiagnostics(sf)) pushDiag(d);
  }
  for (const d of program.getGlobalDiagnostics()) pushDiag(d);
  if (blocking > 0) {
    const first = diagnostics.find((d) => d.category === 'error');
    die(
      'blocking diagnostics: ' + blocking +
        ' error(s) building the Program from web/tsconfig.app.json; first: ' +
        (first ? first.file + ':' + first.line + ' ts' + first.code + ' ' + first.message : '?')
    );
  }

  // ---- locate the react-router-dom module symbol ---------------------------
  const routerImportStatements = [];
  let routerModuleSymbol = null;
  const otherRouterModuleImports = []; // e.g. 'react-router' or subpaths

  for (const sf of sourceFiles) {
    const rel = toWebRel(sf.fileName);
    function scanImports(node) {
      if (node.kind === ts.SyntaxKind.ImportDeclaration) {
        const spec = node.moduleSpecifier;
        const specText = spec && spec.kind === ts.SyntaxKind.StringLiteral ? spec.text : null;
        if (specText === ROUTER_MODULE) {
          const modSym = checker.getSymbolAtLocation(spec);
          routerImportStatements.push({
            module: rel,
            specifier: specText,
            line: pos(node).line,
            module_symbol_resolved: !!modSym,
          });
          if (modSym && !routerModuleSymbol) routerModuleSymbol = modSym;
        } else if (specText && (specText === 'react-router' || specText.indexOf(ROUTER_MODULE + '/') === 0)) {
          otherRouterModuleImports.push({ module: rel, specifier: specText, line: pos(node).line });
        }
        return;
      }
      ts.forEachChild(node, scanImports);
    }
    scanImports(sf);
  }

  if (!routerModuleSymbol) {
    die(
      'stop condition: react-router-dom module symbol unresolved ' +
        '(import statements found: ' + routerImportStatements.length + ')'
    );
  }

  // export identity anchors
  const routerExports = []; // {name, declKey}
  const routerExportKeys = new Map(); // declKey -> name
  for (const sym of checker.getExportsOfModule(routerModuleSymbol)) {
    const canon = id.canonicalSymbol(sym);
    const key = id.declIdentityKey(canon);
    routerExports.push({ name: sym.getName(), decl_key_resolved: key !== null });
    if (key !== null) routerExportKeys.set(key, sym.getName());
  }
  routerExports.sort((a, b) => (a.name < b.name ? -1 : a.name > b.name ? 1 : 0));

  // Resolve a reference node to a react-router-dom export NAME by identity.
  function resolveRouterName(node) {
    const sym = checker.getSymbolAtLocation(node);
    if (!sym) return null;
    const canon = id.canonicalSymbol(sym);
    if (!canon) return null;
    const key = id.declIdentityKey(canon);
    if (key === null) return null;
    return routerExportKeys.has(key) ? routerExportKeys.get(key) : null;
  }

  // ---- router import bindings (proof: every binding resolves by identity) --
  const routerImports = [];
  const unresolvedRouterBindings = [];
  function recordImportBinding(rel, importedName, localName, localNode, typeOnly, clauseKind) {
    const routerName = resolveRouterName(localNode);
    const rec = {
      module: rel,
      clause: clauseKind,
      imported: importedName,
      local: localName,
      type_only: typeOnly,
      line: pos(localNode).line,
      resolved_identity: routerName !== null,
      resolved_to: routerName !== null ? ROUTER_MODULE + '::' + routerName : null,
    };
    routerImports.push(rec);
    if (routerName === null) unresolvedRouterBindings.push(rec);
  }

  for (const sf of sourceFiles) {
    const rel = toWebRel(sf.fileName);
    function scanBindings(node) {
      if (node.kind === ts.SyntaxKind.ImportDeclaration) {
        const spec = node.moduleSpecifier;
        if (!(spec && spec.kind === ts.SyntaxKind.StringLiteral && spec.text === ROUTER_MODULE)) return;
        const clause = node.importClause;
        if (clause) {
          const typeOnly = !!clause.isTypeOnly;
          if (clause.name) {
            recordImportBinding(rel, 'default', clause.name.text, clause.name, typeOnly, 'default');
          }
          if (clause.namedBindings) {
            const nb = clause.namedBindings;
            if (nb.kind === ts.SyntaxKind.NamedImports) {
              for (const sp of nb.elements) {
                recordImportBinding(
                  rel,
                  sp.propertyName ? sp.propertyName.text : sp.name.text,
                  sp.name.text,
                  sp.name,
                  typeOnly || !!sp.isTypeOnly,
                  'named'
                );
              }
            } else if (nb.kind === ts.SyntaxKind.NamespaceImport) {
              const sym = checker.getSymbolAtLocation(nb.name);
              routerImports.push({
                module: rel,
                clause: 'namespace',
                imported: '*',
                local: nb.name.text,
                type_only: typeOnly,
                line: pos(nb.name).line,
                resolved_identity: !!sym,
                resolved_to: sym ? ROUTER_MODULE + '::<namespace>' : null,
              });
            }
          }
        }
        return;
      }
      ts.forEachChild(node, scanBindings);
    }
    scanBindings(sf);
  }

  if (unresolvedRouterBindings.length) {
    die(
      'stop condition: unresolved react-router-dom import bindings: ' +
        unresolvedRouterBindings.map((r) => r.module + ':' + r.line + ' ' + r.imported).join(', ')
    );
  }

  // ---- record containers ----------------------------------------------------
  const routeTables = [];
  const routeDeclarations = [];
  const navigationSites = []; // Link / NavLink JSX usages
  const useNavigateBindings = [];
  const navigateCalls = [];
  const dynamicFacts = [];

  // element/component symbol resolution (identity via checker)
  function componentRecord(jsx) {
    const opening = jsx.kind === ts.SyntaxKind.JsxElement ? jsx.openingElement : jsx;
    const tag = opening.tagName;
    const compName = nameOf(tag);
    const sym = checker.getSymbolAtLocation(tag);
    const canon = sym ? id.canonicalSymbol(sym) : null;
    const decl = canon ? (canon.valueDeclaration || (canon.declarations && canon.declarations[0])) : null;
    const attributes = [];
    for (const attr of opening.attributes.properties) {
      if (attr.kind === ts.SyntaxKind.JsxAttribute) {
        const an = nameOf(attr.name);
        if (attr.initializer && attr.initializer.kind === ts.SyntaxKind.StringLiteral) {
          attributes.push({ name: an, kind: 'literal', value: attr.initializer.text });
        } else if (attr.initializer && attr.initializer.kind === ts.SyntaxKind.JsxExpression) {
          const inner = attr.initializer.expression;
          attributes.push({
            name: an,
            kind: 'dynamic',
            expression_kind: inner ? kindName(inner) : null,
            expression: inner ? nodeSourceText(inner) : null,
          });
        } else {
          attributes.push({ name: an, kind: attr.initializer ? kindName(attr.initializer) : 'none' });
        }
      } else {
        attributes.push({ name: null, kind: kindName(attr) });
      }
    }
    attributes.sort((a, b) => {
      const an = a.name || '';
      const bn = b.name || '';
      return (an < bn ? -1 : an > bn ? 1 : 0) || (a.kind < b.kind ? -1 : a.kind > b.kind ? 1 : 0);
    });
    const local = !!decl && isUnderWebSrc(decl.getSourceFile().fileName);
    return {
      kind: 'jsx',
      component: compName,
      component_module: local ? toWebRel(decl.getSourceFile().fileName) : null,
      component_declaration: decl ? (local ? 'local' : 'external') : 'unresolved',
      component_line: decl ? pos(decl).line : null,
      attributes: attributes,
    };
  }

  // route object literal recorder (createBrowserRouter/useRoutes arrays)
  function recordRouteObject(obj, api, tableKey, parentKey, depth) {
    if (obj.kind !== ts.SyntaxKind.ObjectLiteralExpression) {
      die(
        'stop condition: route array element is not an object literal (' + kindName(obj) +
        ' at ' + toWebRel(obj.getSourceFile().fileName) + ':' + pos(obj).line +
        ') - route shape requires runtime interpretation'
      );
    }
    const p = pos(obj);
    const rel = toWebRel(obj.getSourceFile().fileName);
    const routeKey = rel + ':' + p.line + ':' + p.column;
    const rec = {
      route_key: routeKey,
      api: api,
      route_table: tableKey,
      parent_route_key: parentKey,
      depth: depth,
      module: rel,
      line: p.line,
      column: p.column,
      path: null,
      path_kind: 'none',
      path_params: [],
      path_splat: false,
      index: false,
      element: null,
      property_names: [],
    };
    let childrenNode = null;
    for (const prop of obj.properties) {
      if (prop.kind !== ts.SyntaxKind.PropertyAssignment) {
        die(
          'stop condition: route object has a non-PropertyAssignment property (' + kindName(prop) +
          ' at ' + rel + ':' + pos(prop).line + ') - route shape requires runtime interpretation'
        );
      }
      const propName = nameOf(prop.name);
      rec.property_names.push(propName);
      const init = prop.initializer;
      if (propName === 'path') {
        const cls = classifyPathExpression(init);
        rec.path_kind = cls.kind;
        if (cls.kind === 'literal') {
          rec.path = cls.value;
          const facts = pathFacts(cls.value);
          rec.path_params = facts.params;
          rec.path_splat = facts.splat;
        } else {
          dynamicFacts.push({
            what: 'route.path',
            route_key: routeKey,
            module: rel,
            line: pos(prop).line,
            expression_kind: cls.expression_kind,
            expression: cls.expression,
          });
        }
      } else if (propName === 'index') {
        rec.index = init.kind === ts.SyntaxKind.TrueKeyword;
      } else if (
        propName === 'element' || propName === 'errorElement' || propName === 'fallbackElement'
      ) {
        const expr = init.kind === ts.SyntaxKind.JsxExpression && init.expression ? init.expression : init;
        if (expr.kind === ts.SyntaxKind.JsxElement || expr.kind === ts.SyntaxKind.JsxSelfClosingElement) {
          rec[propName] = componentRecord(expr);
        } else {
          rec[propName] = {
            kind: 'dynamic',
            expression_kind: kindName(expr),
            expression: nodeSourceText(expr),
          };
          dynamicFacts.push({
            what: 'route.' + propName,
            route_key: routeKey,
            module: rel,
            line: pos(prop).line,
            expression_kind: kindName(expr),
            expression: nodeSourceText(expr),
          });
        }
      } else if (propName === 'children') {
        childrenNode = init;
      }
    }
    rec.property_names.sort();
    routeDeclarations.push(rec);

    if (childrenNode) {
      if (childrenNode.kind !== ts.SyntaxKind.ArrayLiteralExpression) {
        die(
          'stop condition: route `children` is not an array literal (' + kindName(childrenNode) +
          ' at ' + rel + ':' + pos(childrenNode).line +
          ') - route shape requires runtime interpretation'
        );
      }
      for (const el of childrenNode.elements) {
        recordRouteObject(el, api, tableKey, routeKey, depth + 1);
      }
    }
    return rec;
  }

  // route-table API calls (createBrowserRouter etc.)
  function recordRouteTableCall(call, api) {
    const p = pos(call);
    const rel = toWebRel(call.getSourceFile().fileName);
    let assignedTo = null;
    if (
      call.parent &&
      call.parent.kind === ts.SyntaxKind.VariableDeclaration &&
      call.parent.name &&
      call.parent.name.kind === ts.SyntaxKind.Identifier
    ) {
      assignedTo = call.parent.name.text;
    }
    const arg = call.arguments[0];
    if (!arg || arg.kind !== ts.SyntaxKind.ArrayLiteralExpression) {
      die(
        'stop condition: ' + api + ' argument is not an array literal (' +
        (arg ? kindName(arg) : 'missing') + ' at ' + rel + ':' + p.line +
        ') - route shape requires runtime interpretation'
      );
    }
    const tableKey = rel + ':' + p.line + ':' + p.column;
    const tableRec = {
      table_key: tableKey,
      api: api,
      module: rel,
      line: p.line,
      column: p.column,
      assigned_to: assignedTo,
      route_count_direct: arg.elements.length,
    };
    const opts = call.arguments[1];
    if (opts && opts.kind === ts.SyntaxKind.ObjectLiteralExpression) {
      tableRec.options_property_names = opts.properties
        .filter((pr) => pr.name)
        .map((pr) => nameOf(pr.name))
        .sort();
    }
    routeTables.push(tableRec);
    for (const el of arg.elements) {
      recordRouteObject(el, api, tableKey, null, 0);
    }
  }

  // Link/NavLink JSX sites
  function recordNavigationJsx(jsx, api) {
    const opening = jsx.kind === ts.SyntaxKind.JsxElement ? jsx.openingElement : jsx;
    const p = pos(opening);
    const rel = toWebRel(jsx.getSourceFile().fileName);
    const rec = {
      nav_key: rel + ':' + p.line + ':' + p.column,
      api: api,
      module: rel,
      line: p.line,
      column: p.column,
      to_kind: 'missing',
      to: null,
      to_expression_kind: null,
      to_expression: null,
      attribute_names: [],
    };
    for (const attr of opening.attributes.properties) {
      if (attr.kind === ts.SyntaxKind.JsxAttribute) {
        const an = nameOf(attr.name);
        rec.attribute_names.push(an);
        if (an === 'to') {
          const init = attr.initializer;
          if (init && init.kind === ts.SyntaxKind.StringLiteral) {
            rec.to_kind = 'literal';
            rec.to = init.text;
          } else if (init && init.kind === ts.SyntaxKind.JsxExpression) {
            const inner = init.expression;
            rec.to_kind = 'dynamic';
            rec.to_expression_kind = inner ? kindName(inner) : 'JsxEmptyExpression';
            rec.to_expression = inner ? nodeSourceText(inner) : null;
            dynamicFacts.push({
              what: 'navigation.to',
              nav_key: rec.nav_key,
              api: api,
              module: rel,
              line: p.line,
              expression_kind: rec.to_expression_kind,
              expression: rec.to_expression,
            });
          }
        }
      } else {
        rec.attribute_names.push('<' + kindName(attr) + '>');
      }
    }
    rec.attribute_names.sort();
    navigationSites.push(rec);
  }

  // <Route path=... element=...> JSX declarations (nested via JSX parents)
  function recordRouteJsx(jsx) {
    const opening = jsx.kind === ts.SyntaxKind.JsxElement ? jsx.openingElement : jsx;
    const p = pos(opening);
    const rel = toWebRel(jsx.getSourceFile().fileName);
    let parent = jsx.parent;
    let parentKey = null;
    while (parent) {
      if (
        parent.kind === ts.SyntaxKind.JsxElement &&
        parent.openingElement &&
        parent.openingElement.tagName &&
        resolveRouterName(parent.openingElement.tagName) === ROUTE_JSX
      ) {
        const pp = pos(parent.openingElement);
        parentKey = toWebRel(parent.getSourceFile().fileName) + ':' + pp.line + ':' + pp.column;
        break;
      }
      parent = parent.parent;
    }
    const rec = {
      route_key: rel + ':' + p.line + ':' + p.column,
      api: 'Route-jsx',
      route_table: null,
      parent_route_key: parentKey,
      depth: parentKey ? 1 : 0,
      module: rel,
      line: p.line,
      column: p.column,
      path: null,
      path_kind: 'none',
      path_params: [],
      path_splat: false,
      index: false,
      element: null,
      property_names: [],
    };
    for (const attr of opening.attributes.properties) {
      if (attr.kind !== ts.SyntaxKind.JsxAttribute) {
        rec.property_names.push('<' + kindName(attr) + '>');
        continue;
      }
      const an = nameOf(attr.name);
      rec.property_names.push(an);
      if (an === 'path') {
        const init = attr.initializer;
        if (init && init.kind === ts.SyntaxKind.StringLiteral) {
          rec.path_kind = 'literal';
          rec.path = init.text;
          const facts = pathFacts(init.text);
          rec.path_params = facts.params;
          rec.path_splat = facts.splat;
        } else if (init && init.kind === ts.SyntaxKind.JsxExpression && init.expression) {
          rec.path_kind = 'dynamic';
          dynamicFacts.push({
            what: 'route.path',
            route_key: rec.route_key,
            module: rel,
            line: p.line,
            expression_kind: kindName(init.expression),
            expression: nodeSourceText(init.expression),
          });
        }
      } else if (an === 'index') {
        rec.index = !!(
          attr.initializer &&
          attr.initializer.kind === ts.SyntaxKind.JsxExpression &&
          attr.initializer.expression &&
          attr.initializer.expression.kind === ts.SyntaxKind.TrueKeyword
        );
      } else if (an === 'element') {
        const init = attr.initializer;
        const expr = init && init.kind === ts.SyntaxKind.JsxExpression && init.expression
          ? init.expression
          : init;
        if (expr && (expr.kind === ts.SyntaxKind.JsxElement || expr.kind === ts.SyntaxKind.JsxSelfClosingElement)) {
          rec.element = componentRecord(expr);
        } else if (expr) {
          rec.element = { kind: 'dynamic', expression_kind: kindName(expr), expression: nodeSourceText(expr) };
          dynamicFacts.push({
            what: 'route.element',
            route_key: rec.route_key,
            module: rel,
            line: p.line,
            expression_kind: kindName(expr),
            expression: nodeSourceText(expr),
          });
        }
      }
    }
    rec.property_names.sort();
    routeDeclarations.push(rec);
  }

  // ---- PASS 1: collect useNavigate bindings (so PASS 2 sees them all) ------
  const useNavigateVarKeys = new Set();
  for (const sf of sourceFiles) {
    function hookWalk(node) {
      if (
        node.kind === ts.SyntaxKind.CallExpression &&
        node.expression &&
        node.expression.kind === ts.SyntaxKind.Identifier &&
        resolveRouterName(node.expression) === NAVIGATE_HOOK
      ) {
        const p = pos(node);
        const rel = toWebRel(sf.fileName);
        let varName = null;
        let varKey = null;
        if (
          node.parent &&
          node.parent.kind === ts.SyntaxKind.VariableDeclaration &&
          node.parent.name &&
          node.parent.name.kind === ts.SyntaxKind.Identifier
        ) {
          varName = node.parent.name.text;
          const vs = checker.getSymbolAtLocation(node.parent.name);
          const vk = id.declIdentityKey(vs ? id.canonicalSymbol(vs) : null);
          if (vk) {
            varKey = vk;
            useNavigateVarKeys.add(vk);
          }
        }
        useNavigateBindings.push({
          module: rel,
          line: p.line,
          column: p.column,
          variable: varName,
          variable_key: varKey,
        });
      }
      ts.forEachChild(node, hookWalk);
    }
    hookWalk(sf);
  }

  // ---- PASS 2: route tables, Link/NavLink, Route JSX, navigate calls -------
  for (const sf of sourceFiles) {
    function walk(node) {
      if (node.kind === ts.SyntaxKind.CallExpression && node.expression) {
        if (node.expression.kind === ts.SyntaxKind.Identifier) {
          const name = resolveRouterName(node.expression);
          if (name && ROUTE_TABLE_APIS.indexOf(name) >= 0) {
            recordRouteTableCall(node, name);
          } else if (useNavigateVarKeys.size > 0) {
            // navigate(...) call via a useNavigate-bound variable
            const vsym = checker.getSymbolAtLocation(node.expression);
            const vkey = id.declIdentityKey(vsym ? id.canonicalSymbol(vsym) : null);
            if (vkey && useNavigateVarKeys.has(vkey)) {
              const p = pos(node);
              const rel = toWebRel(sf.fileName);
              const rec = {
                module: rel,
                line: p.line,
                column: p.column,
                target_kind: 'missing',
                target: null,
                target_expression_kind: null,
                target_expression: null,
              };
              const arg = node.arguments[0];
              if (arg) {
                const cls = classifyPathExpression(arg);
                if (cls.kind === 'literal') {
                  rec.target_kind = 'literal';
                  rec.target = cls.value;
                } else {
                  rec.target_kind = 'dynamic';
                  rec.target_expression_kind = cls.expression_kind;
                  rec.target_expression = cls.expression;
                  dynamicFacts.push({
                    what: 'navigate.target',
                    module: rel,
                    line: p.line,
                    expression_kind: cls.expression_kind,
                    expression: cls.expression,
                  });
                }
              }
              navigateCalls.push(rec);
            }
          }
        }
        ts.forEachChild(node, walk);
        return;
      }
      if (node.kind === ts.SyntaxKind.JsxElement || node.kind === ts.SyntaxKind.JsxSelfClosingElement) {
        const opening = node.kind === ts.SyntaxKind.JsxElement ? node.openingElement : node;
        if (opening.tagName && opening.tagName.kind === ts.SyntaxKind.Identifier) {
          const name = resolveRouterName(opening.tagName);
          if (name && NAVIGATION_JSX.indexOf(name) >= 0) {
            recordNavigationJsx(node, name);
          } else if (name === ROUTE_JSX) {
            recordRouteJsx(node);
          }
        }
      }
      ts.forEachChild(node, walk);
    }
    walk(sf);
  }

  // ---- router symbol usage sites (identity; excludes import declarations) ---
  const usageByName = new Map();
  for (const sf of sourceFiles) {
    const rel = toWebRel(sf.fileName);
    function usageWalk(node) {
      if (
        node.kind === ts.SyntaxKind.ImportDeclaration ||
        node.kind === ts.SyntaxKind.ExportDeclaration
      ) {
        return; // bindings are recorded separately in routerImports
      }
      if (node.kind === ts.SyntaxKind.Identifier) {
        const name = resolveRouterName(node);
        if (name) {
          let arr = usageByName.get(name);
          if (!arr) {
            arr = [];
            usageByName.set(name, arr);
          }
          const p = pos(node);
          arr.push({ module: rel, line: p.line, column: p.column });
        }
      }
      ts.forEachChild(node, usageWalk);
    }
    usageWalk(sf);
  }

  // ---- assemble + reconcile -------------------------------------------------
  const routesPathLiteral = routeDeclarations.filter((r) => r.path_kind === 'literal').length;
  const routesPathDynamic = routeDeclarations.filter((r) => r.path_kind === 'dynamic').length;
  const routesIndex = routeDeclarations.filter((r) => r.index).length;
  const routesNoPath = routeDeclarations.filter((r) => r.path_kind === 'none' && !r.index).length;
  const routesRouteJsx = routeDeclarations.filter((r) => r.api === 'Route-jsx').length;
  const elementsJsx = routeDeclarations.filter((r) => r.element && r.element.kind === 'jsx').length;
  const elementsDynamic = routeDeclarations.filter((r) => r.element && r.element.kind === 'dynamic').length;

  const linkSites = navigationSites.filter((n) => n.api === 'Link').length;
  const navlinkSites = navigationSites.filter((n) => n.api === 'NavLink').length;
  const navLiteral =
    navigationSites.filter((n) => n.to_kind === 'literal').length +
    navigateCalls.filter((n) => n.target_kind === 'literal').length;
  const navDynamic =
    navigationSites.filter((n) => n.to_kind === 'dynamic').length +
    navigateCalls.filter((n) => n.target_kind === 'dynamic').length;
  const navMissing =
    navigationSites.filter((n) => n.to_kind === 'missing').length +
    navigateCalls.filter((n) => n.target_kind === 'missing').length;
  const navTotal = navigationSites.length + navigateCalls.length;

  // reconciliation invariants (die if violated - never publish a broken index)
  if (routesPathLiteral + routesPathDynamic + routesIndex + routesNoPath !== routeDeclarations.length) {
    die('count reconciliation failed: route path kinds do not sum to route_declarations');
  }
  if (linkSites + navlinkSites + navigateCalls.length !== navTotal) {
    die('count reconciliation failed: navigation kinds do not sum to navigation_sites');
  }
  if (navLiteral + navDynamic + navMissing !== navTotal) {
    die('count reconciliation failed: literal/dynamic/missing do not sum to navigation_sites');
  }
  if (unresolvedRouterBindings.length !== 0) {
    die('count reconciliation failed: unresolved router import bindings remain');
  }

  // sorts (explicit, stable)
  const byPos = (a, b) =>
    (a.module < b.module ? -1 : a.module > b.module ? 1 : 0) || (a.line - b.line) || (a.column - b.column);
  routeTables.sort((a, b) => (a.table_key < b.table_key ? -1 : a.table_key > b.table_key ? 1 : 0));
  routeDeclarations.sort((a, b) => (a.route_key < b.route_key ? -1 : a.route_key > b.route_key ? 1 : 0));
  navigationSites.sort((a, b) => (a.nav_key < b.nav_key ? -1 : a.nav_key > b.nav_key ? 1 : 0));
  useNavigateBindings.sort(byPos);
  navigateCalls.sort(byPos);
  dynamicFacts.sort((a, b) =>
    (a.module < b.module ? -1 : a.module > b.module ? 1 : 0) || (a.line - b.line) ||
    ((a.what || '') < (b.what || '') ? -1 : (a.what || '') > (b.what || '') ? 1 : 0));
  routerImports.sort((a, b) =>
    (a.module < b.module ? -1 : a.module > b.module ? 1 : 0) || (a.line - b.line) ||
    ((a.imported || '') < (b.imported || '') ? -1 : (a.imported || '') > (b.imported || '') ? 1 : 0));
  routerImportStatements.sort(byPos);
  otherRouterModuleImports.sort(byPos);
  diagnostics.sort((a, b) =>
    ((a.file || '') < (b.file || '') ? -1 : (a.file || '') > (b.file || '') ? 1 : 0) ||
    (a.line == null ? -1 : b.line == null ? 1 : a.line - b.line) ||
    (a.code - b.code));
  const routerSymbolUsage = [];
  for (const name of Array.from(usageByName.keys()).sort()) {
    const sites = usageByName.get(name).sort(byPos);
    routerSymbolUsage.push({ name: name, site_count: sites.length, sites: sites });
  }

  const lock = frozenPackageLock();
  const rrLock = (lock.packages && lock.packages['node_modules/' + ROUTER_MODULE]) || null;
  const tsLock = (lock.packages && lock.packages['node_modules/typescript']) || null;

  return {
    meta: {
      task_id: TASK_ID,
      source_base_commit: COMMIT_FULL,
      typescript_version: TS_VERSION,
      typescript_version_lock: tsLock ? tsLock.version : null,
      react_router_dom_version_lock: rrLock ? rrLock.version : null,
      tsconfig_used: 'web/tsconfig.app.json',
      path_convention: 'web-relative (e.g. src/App.tsx)',
      router_module: ROUTER_MODULE,
      recognized_apis: {
        route_table_calls: ROUTE_TABLE_APIS,
        route_jsx_elements: [ROUTE_JSX],
        navigation_jsx_elements: NAVIGATION_JSX,
        navigate_hook: NAVIGATE_HOOK,
      },
      resolution_model:
        'TypeChecker symbol identity: a router API usage counts only when the checker resolves it ' +
        '(getSymbolAtLocation -> getAliasedSymbol alias chain -> canonical declaration identity: ' +
        'source file + node start) to the exact export symbol of the react-router-dom module. ' +
        'No text matching. Element/component symbols are resolved the same way to their canonical ' +
        'declaration under web/src.',
      dynamic_fact_model:
        'Non-literal path/to/target expressions and non-JSX elements are recorded as dynamic facts ' +
        '(kind + verbatim source text); params (:seg) and splat (*) are marked mechanically on ' +
        'literal paths only. Nothing is guessed or resolved through data flow.',
      input_counts: {
        src_ts: inputs.src.filter((p) => p.endsWith('.ts')).length,
        src_tsx: inputs.src.filter((p) => p.endsWith('.tsx')).length,
        tsconfig_json: inputs.configs.length,
        package_lock_json: inputs.locks.length,
        total_inputs: inputs.src.length + inputs.configs.length + inputs.locks.length,
      },
      input_sha256: inputHash.hash,
      input_hash_model: "sha256 over sorted 'webRel\\n<file-sha256>\\n' records",
      input_files: inputHash.perFile,
      counts: {
        route_tables: routeTables.length,
        route_declarations: routeDeclarations.length,
        route_declarations_jsx: routesRouteJsx,
        routes_path_literal: routesPathLiteral,
        routes_path_dynamic: routesPathDynamic,
        routes_index: routesIndex,
        routes_no_path: routesNoPath,
        routes_with_params: routeDeclarations.filter((r) => r.path_params.length > 0).length,
        routes_splat: routeDeclarations.filter((r) => r.path_splat).length,
        path_params_total: routeDeclarations.reduce((n, r) => n + r.path_params.length, 0),
        route_elements_jsx: elementsJsx,
        route_elements_dynamic: elementsDynamic,
        navigation_sites: navTotal,
        link_sites: linkSites,
        navlink_sites: navlinkSites,
        navigate_calls: navigateCalls.length,
        use_navigate_bindings: useNavigateBindings.length,
        navigation_literal: navLiteral,
        navigation_dynamic: navDynamic,
        navigation_missing: navMissing,
        router_import_statements: routerImportStatements.length,
        router_import_bindings: routerImports.length,
        router_import_bindings_unresolved: unresolvedRouterBindings.length,
        router_symbol_usage_sites: routerSymbolUsage.reduce((n, u) => n + u.site_count, 0),
        other_router_module_imports: otherRouterModuleImports.length,
        diagnostics: diagnostics.length,
        blocking_diagnostics: blocking,
      },
    },
    router_exports: routerExports,
    route_tables: routeTables,
    route_declarations: routeDeclarations,
    navigation_link_navlink: navigationSites,
    navigate_bindings: useNavigateBindings,
    navigate_calls: navigateCalls,
    router_imports: routerImports,
    router_import_statements: routerImportStatements,
    router_symbol_usage: routerSymbolUsage,
    other_router_module_imports: otherRouterModuleImports,
    dynamic_facts: dynamicFacts,
    unresolved_facts: [],
    diagnostics: diagnostics,
  };
}

// deterministic serialization: recursively sorted keys, indent 2, trailing newline
function sortKeysDeep(v) {
  if (Array.isArray(v)) return v.map(sortKeysDeep);
  if (v && typeof v === 'object') {
    const out = {};
    for (const k of Object.keys(v).sort()) out[k] = sortKeysDeep(v[k]);
    return out;
  }
  return v;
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

const json = JSON.stringify(sortKeysDeep(artifact), null, 2) + '\n';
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
