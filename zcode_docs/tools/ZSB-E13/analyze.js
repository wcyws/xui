#!/usr/bin/env node
/*
 * ZSB-E13 - React component JSX consumer graph.
 *
 * Maps local React component declarations under `web/src` to their JSX
 * usage sites using TypeScript SYMBOL IDENTITY (never text matching):
 *
 *   - builds a TS Program from the frozen `web/tsconfig.app.json`
 *     (jsx: react-jsx) with the `typescript` compiler version pinned by the
 *     frozen `web/package-lock.json` (compiler supplied via an EXTERNAL
 *     node_modules, never written into the repo);
 *   - identifies local function / const-arrow / class components that
 *     participate in JSX: a declaration is a component iff (a) its canonical
 *     symbol is used as a JSX tag somewhere in the program OR (b) one of its
 *     own (non-nested) return statements returns JSX syntax. Both predicates
 *     are mechanical; no architecture is inferred;
 *   - for EVERY JSX element site (JsxOpeningElement + JsxSelfClosingElement)
 *     the consumed tag is resolved through the TypeChecker
 *     (`getSymbolAtLocation` -> `getAliasedSymbol` chain -> canonical
 *     declaration), which follows imports AND barrel re-exports;
 *   - intrinsic/DOM tags (lowercase-first identifier per the JSX name rule),
 *     external tags (resolved outside `web/src`), unresolved tags and dynamic
 *     (member-expression / other non-identifier) tags are recorded in
 *     SEPARATE buckets, never guessed;
 *   - each site records its consumer file/line/column and the innermost
 *     enclosing local component (or module scope).
 *
 * Stop condition honored: if the Program has module-resolution errors in the
 * input files, or the Program's web/src file set differs from the frozen
 * input set, the tool exits 1 and writes NO artifact (BLOCKER).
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
  process.stderr.write('ZSB-E13 ERROR: ' + msg + '\n');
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
  // sha256 over sorted "webRel\n<file-sha256>\n" records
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
// symbol resolution (checker identity, never text matching)
// ---------------------------------------------------------------------------
function isAlias(sym) {
  return !!(sym && sym.flags & ts.SymbolFlags.Alias);
}

// hop descriptor for one symbol in an alias chain
function hopInfo(symbol) {
  const decl = symbol && (symbol.valueDeclaration || (symbol.declarations || [])[0]);
  const name = symbol ? symbol.name : null;
  if (!decl) {
    return { name: name, kind: 'no_declaration', module: null, line: null, column: null };
  }
  let kind = 'other';
  switch (decl.kind) {
    case ts.SyntaxKind.ImportSpecifier: kind = 'import_specifier'; break;
    case ts.SyntaxKind.ExportSpecifier: kind = 'export_specifier'; break;
    case ts.SyntaxKind.ImportClause: kind = 'import_default'; break;
    case ts.SyntaxKind.NamespaceImport: kind = 'namespace_import'; break;
    case ts.SyntaxKind.NamespaceExport: kind = 'namespace_export'; break;
    case ts.SyntaxKind.ImportEqualsDeclaration: kind = 'import_equals'; break;
    case ts.SyntaxKind.FunctionDeclaration: kind = 'function_declaration'; break;
    case ts.SyntaxKind.ClassDeclaration: kind = 'class_declaration'; break;
    case ts.SyntaxKind.VariableDeclaration: kind = 'variable_declaration'; break;
    default: kind = 'other_declaration'; break;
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
  return { name: name, kind: kind, module: module, line: line, column: column };
}

// resolve the full alias chain (import specifier -> barrel export specifier
// -> ... -> canonical declaration) and return it with the final symbol.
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
  return { hops: hops, canonical: s };
}

function canonicalDecl(symbol) {
  if (!symbol) return null;
  return symbol.valueDeclaration || (symbol.declarations || [])[0] || null;
}

// stable label for a declaration file (web-relative for repo files,
// package name for node_modules, '<lib>' for TS lib files)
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
  if (isUnderWebSrc(absPath)) return toWebRel(absPath);
  if (isUnderWeb(absPath)) return toWebRel(absPath);
  const pkg = pkgFromPath(absPath);
  if (pkg) return '<package:' + pkg + '>';
  return '<lib>';
}

// ---------------------------------------------------------------------------
// JSX predicate helpers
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
      const rs = node;
      if (rs.expression && isJsxValueNode(unwrap(rs.expression))) {
        found = true;
        return;
      }
    }
    // do not descend into nested function-like scopes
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
// letter is an intrinsic (host/DOM string) tag; it never resolves to a value
// binding. Mechanical per the JSX/TS spec -- no guessing.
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
    (m) =>
      m.kind === ts.SyntaxKind.ExportKeyword ||
      m.kind === ts.SyntaxKind.DefaultKeyword
  );
}

// ---------------------------------------------------------------------------
// main analysis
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
        'cannot guarantee exact local symbol matching'
    );
  }

  // ---- diagnostics (raw) + resolution-error stop condition ---------------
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
        ' module-resolution error(s) in web/src preventing exact local symbol ' +
        'matching, e.g. ' + resolutionErrors[0].file + ':' + resolutionErrors[0].line +
        ' TS' + resolutionErrors[0].code + ' ' + resolutionErrors[0].message +
        '. Per the task stop condition: no artifact, no inference.'
    );
  }

  // ---- pass 1: collect JSX tag sites + component-declaration candidates ---
  const tagSites = []; // raw sites (one record per opening/self-closing element)
  const declCandidates = []; // function-like/class declarations under web/src
  let fragmentOpenings = 0;

  function recordCandidate(node, nameNode, kind) {
    if (!nameNode) return;
    declCandidates.push({
      node: node,
      fnNode: kind === 'class' ? null : node,
      nameNode: nameNode,
      name: nameNode.text,
      kind: kind,
      module: toWebRel(node.getSourceFile().fileName),
      exported: isExported(node),
      pos: node.getStart(node.getSourceFile()),
      end: node.end,
      returnsJsx: null, // filled later
    });
  }

  function visitFile(sf) {
    function walk(node) {
      switch (node.kind) {
        case ts.SyntaxKind.JsxOpeningFragment: {
          fragmentOpenings++;
          break;
        }
        case ts.SyntaxKind.JsxOpeningElement:
        case ts.SyntaxKind.JsxSelfClosingElement: {
          const element = node;
          tagSites.push({
            sf: sf,
            element: element,
            tagNode: element.tagName,
            selfClosing: node.kind === ts.SyntaxKind.JsxSelfClosingElement,
          });
          break;
        }
        case ts.SyntaxKind.FunctionDeclaration: {
          const fn = node;
          if (fn.name) recordCandidate(fn, fn.name, 'function');
          break;
        }
        case ts.SyntaxKind.ClassDeclaration: {
          const cls = node;
          if (cls.name) recordCandidate(cls, cls.name, 'class');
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
              v.initializer.kind === ts.SyntaxKind.ArrowFunction ? 'const_arrow' : 'const_function'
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

  // ---- pass 2: resolve every tag site through the checker ----------------
  // canonicalKey -> { count } for local components used as tags
  const localTagUse = new Map();

  function resolveSite(site) {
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
        return Object.assign(base, {
          bucket: 'intrinsic',
          tag: text,
          tag_kind: 'identifier',
        });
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
        return Object.assign(base, {
          bucket: 'local',
          tag: text,
          tag_kind: 'identifier',
          canonical_key: key,
          canonical_module: canonicalModule,
          canonical_name: canonicalName,
          alias_chain: hops,
          binding: bindingFor(base.file, text, hops, canonicalModule),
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
      // member-expression tag, e.g. <Ctx.Provider /> -- resolve the property
      // symbol through the checker; if it resolves outside web/src it is an
      // external tag, inside web/src a local tag, otherwise dynamic.
      const text = sf.text.substring(tag.getStart(sf), tag.end);
      const sym = checker.getSymbolAtLocation(tag);
      if (sym) {
        const { hops, canonical } = resolveChain(checker, sym);
        const decl = canonicalDecl(canonical);
        if (decl && isUnderWebSrc(decl.getSourceFile().fileName)) {
          const canonicalModule = toWebRel(decl.getSourceFile().fileName);
          const canonicalName = canonical.name;
          const key = canonicalModule + '::' + canonicalName;
          localTagUse.set(key, (localTagUse.get(key) || 0) + 1);
          return Object.assign(base, {
            bucket: 'local',
            tag: text,
            tag_kind: 'member_expression',
            canonical_key: key,
            canonical_module: canonicalModule,
            canonical_name: canonicalName,
            alias_chain: hops,
            binding: 'member_expression',
          });
        }
        return Object.assign(base, {
          bucket: 'external',
          tag: text,
          tag_kind: 'member_expression',
          external_module: decl
            ? pkgFromPath(decl.getSourceFile().fileName) || '<lib>'
            : null,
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
    // any other tag form (e.g. JSX namespaced names) is dynamic
    const text = sf.text.substring(tag.getStart(sf), tag.end);
    return Object.assign(base, {
      bucket: 'dynamic',
      tag: text,
      tag_kind: 'other',
      reason: 'non_identifier_tag_form',
    });
  }

  // binding classification for a local identifier-tag site in `file`:
  //   same_file        canonical declaration lives in the consuming file
  //   direct_import    consumer imports from the canonical module directly
  //   reexport_import  consumer imports through a re-export hop (barrel)
  // derived mechanically from the alias chain + the import declaration.
  function bindingFor(fileRel, tagText, hops, canonicalModule) {
    if (canonicalModule === fileRel && !hops.some((h) => h.kind === 'import_specifier' || h.kind === 'import_default')) {
      return 'same_file';
    }
    // find the import hop located in the consuming file and recover its
    // module specifier + resolved module file
    for (let i = 0; i < hops.length; i++) {
      const h = hops[i];
      if (h.module !== fileRel) continue;
      if (h.kind !== 'import_specifier' && h.kind !== 'import_default' && h.kind !== 'namespace_import') continue;
      // locate the declaration node of this hop symbol to reach its import
      // declaration (filled from site walk below via nodeForHop)
      const node = hopNodes.get(hopNodeId(h, i));
      if (!node) return 'other';
      const importDecl = findAncestor(node, ts.SyntaxKind.ImportDeclaration);
      if (!importDecl || !importDecl.moduleSpecifier) return 'other';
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
    return 'other';
  }

  // node lookup for bindingFor: re-resolve chains with node access
  const hopNodes = new Map();
  function hopNodeId(h, i) {
    return h.module + '#' + h.line + '#' + h.column + '#' + i;
  }
  function findAncestor(node, kind) {
    let cur = node;
    while (cur) {
      if (cur.kind === kind) return cur;
      cur = cur.parent;
    }
    return null;
  }
  // build hop->node map by re-walking chains for identifier tags (local only)
  function indexChainNodes(sym) {
    let s = sym;
    let guard = 0;
    let i = 0;
    while (s && guard < 64) {
      const h = hopInfo(s);
      const decl = canonicalDecl(s);
      if (decl) hopNodes.set(hopNodeId(h, i), decl);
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

  const resolvedSites = [];
  for (const site of tagSites) {
    // pre-index chain nodes for identifier tags so bindingFor can see them
    if (site.tagNode.kind === ts.SyntaxKind.Identifier) {
      const sym = checker.getSymbolAtLocation(site.tagNode);
      if (sym) indexChainNodes(sym);
    }
    const rec = resolveSite(site);
    // normalize a binding object return into the record
    if (rec.binding && typeof rec.binding === 'object') {
      const b = rec.binding;
      rec.import_module_specifier = b.import_module_specifier;
      rec.import_resolved_module = b.import_resolved_module;
      rec.binding = b.binding;
    }
    resolvedSites.push(rec);
  }

  // ---- pass 3: component declaration set ---------------------------------
  // canonical key per candidate (via checker identity on its name node)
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
  const compByRange = components.slice(); // for enclosing attribution

  // ---- pass 4: enclosing component attribution per site ------------------
  function enclosingComponent(siteAbsFile, sitePos) {
    let best = null;
    for (const c of compByRange) {
      if (c.node.getSourceFile().fileName !== siteAbsFile) continue;
      if (c.pos <= sitePos && sitePos < c.end) {
        if (!best || c.pos >= best.pos) best = c; // innermost
      }
    }
    return best;
  }
  for (let i = 0; i < tagSites.length; i++) {
    const site = tagSites[i];
    const enc = enclosingComponent(site.sf.fileName, site.element.getStart(site.sf));
    const rec = resolvedSites[i];
    rec.consumer_component = enc ? enc.name : null;
    rec.consumer_component_module = enc ? enc.module : null;
    rec.scope = enc ? 'component' : 'module';
  }

  // ---- assemble components with consumer edges ---------------------------
  const componentRecords = new Map(); // canonical_key -> record
  const componentList = [];
  for (const c of components) {
    const rec = {
      component_key: c.canonicalKey || c.module + '::' + c.name,
      module: c.module,
      name: c.name,
      kind: c.kind,
      exported: c.exported,
      line: pos(c.node).line,
      column: pos(c.node).column,
      returns_jsx: c.returnsJsx,
      used_as_jsx_tag: c.tagUseCount > 0,
      jsx_tag_use_count: c.tagUseCount,
      consumers: [],
    };
    componentList.push(rec);
    if (!componentRecords.has(rec.component_key)) {
      componentRecords.set(rec.component_key, rec);
    }
  }
  for (const rec of resolvedSites) {
    if (rec.bucket !== 'local') continue;
    const owner = componentRecords.get(rec.canonical_key);
    if (!owner) continue; // tag resolved to a non-component local symbol (fact)
    owner.consumers.push({
      file: rec.file,
      line: rec.line,
      column: rec.column,
      tag: rec.tag,
      binding: rec.binding,
      import_module_specifier: rec.import_module_specifier || null,
      import_resolved_module: rec.import_resolved_module || null,
      scope: rec.scope,
      consumer_component: rec.consumer_component,
    });
  }

  // ---- bucket views -------------------------------------------------------
  function siteView(rec) {
    return {
      file: rec.file,
      line: rec.line,
      column: rec.column,
      tag: rec.tag,
      tag_kind: rec.tag_kind,
      self_closing: rec.self_closing,
      scope: rec.scope,
      consumer_component: rec.consumer_component,
    };
  }
  const intrinsicSites = [];
  const externalSites = [];
  const unresolvedSites = [];
  const dynamicSites = [];
  const localSites = [];
  for (const rec of resolvedSites) {
    const view = siteView(rec);
    if (rec.bucket === 'intrinsic') {
      view.tag_name = rec.tag;
      intrinsicSites.push(view);
    } else if (rec.bucket === 'external') {
      view.external_module = rec.external_module;
      view.external_declaration = rec.external_declaration;
      externalSites.push(view);
    } else if (rec.bucket === 'unresolved') {
      view.reason = rec.reason;
      unresolvedSites.push(view);
    } else if (rec.bucket === 'dynamic') {
      view.reason = rec.reason;
      dynamicSites.push(view);
    } else {
      const lv = Object.assign(view, {
        canonical_key: rec.canonical_key,
        canonical_module: rec.canonical_module,
        canonical_name: rec.canonical_name,
        binding: rec.binding,
        import_module_specifier: rec.import_module_specifier || null,
        import_resolved_module: rec.import_resolved_module || null,
        alias_chain: rec.alias_chain,
      });
      localSites.push(lv);
    }
  }

  // ---- sorting (explicit, stable) -----------------------------------------
  function siteSort(a, b) {
    return (
      (a.file < b.file ? -1 : a.file > b.file ? 1 : 0) ||
      (a.line - b.line) ||
      (a.column - b.column) ||
      (a.tag < b.tag ? -1 : a.tag > b.tag ? 1 : 0) ||
      (a.tag_kind < b.tag_kind ? -1 : a.tag_kind > b.tag_kind ? 1 : 0)
    );
  }
  function consumerSort(a, b) {
    return (
      (a.file < b.file ? -1 : a.file > b.file ? 1 : 0) ||
      (a.line - b.line) ||
      (a.column - b.column) ||
      (a.tag < b.tag ? -1 : a.tag > b.tag ? 1 : 0)
    );
  }
  intrinsicSites.sort(siteSort);
  externalSites.sort(siteSort);
  unresolvedSites.sort(siteSort);
  dynamicSites.sort(siteSort);
  localSites.sort(siteSort);
  componentList.sort((a, b) =>
    a.component_key < b.component_key ? -1 : a.component_key > b.component_key ? 1 : 0
  );
  for (const c of componentList) c.consumers.sort(consumerSort);
  diagnostics.sort((a, b) => {
    const af = a.file || '';
    const bf = b.file || '';
    return (
      (af < bf ? -1 : af > bf ? 1 : 0) ||
      (a.line == null ? -1 : b.line == null ? 1 : a.line - b.line) ||
      (a.code - b.code)
    );
  });

  // ---- reconciliation -----------------------------------------------------
  const totalSites = resolvedSites.length;
  const bucketTotal =
    intrinsicSites.length + localSites.length + externalSites.length +
    unresolvedSites.length + dynamicSites.length;
  if (totalSites !== bucketTotal) {
    die('internal reconciliation failure: ' + totalSites + ' sites != bucket sum ' + bucketTotal);
  }
  let consumerEdgeSum = 0;
  for (const c of componentList) consumerEdgeSum += c.consumers.length;
  if (consumerEdgeSum !== localSites.length) {
    die(
      'internal reconciliation failure: consumer edges ' + consumerEdgeSum +
        ' != local sites ' + localSites.length
    );
  }
  const distinct = (arr, f) => Array.from(new Set(arr.map(f))).sort();
  const bindingCounts = {};
  for (const s of localSites) {
    bindingCounts[s.binding] = (bindingCounts[s.binding] || 0) + 1;
  }

  const inputHash = buildInputHash(inputs);

  const artifact = {
    meta: {
      task_id: 'ZSB-E13',
      source_base_commit: COMMIT_FULL,
      typescript_version: TS_VERSION,
      tsconfig_used: 'web/tsconfig.app.json',
      jsx_option: 'react-jsx',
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
        tsx_files_in_program: programWebRels.filter((p) => p.endsWith('.tsx')).length,
        component_declarations: componentList.length,
        components_exported: componentList.filter((c) => c.exported).length,
        components_file_local: componentList.filter((c) => !c.exported).length,
        components_returning_jsx: componentList.filter((c) => c.returns_jsx).length,
        components_used_as_jsx_tag: componentList.filter((c) => c.used_as_jsx_tag).length,
        jsx_element_sites: totalSites,
        intrinsic_sites: intrinsicSites.length,
        distinct_intrinsic_tags: distinct(intrinsicSites, (s) => s.tag).length,
        local_sites: localSites.length,
        external_sites: externalSites.length,
        distinct_external_tags: distinct(externalSites, (s) => s.tag).length,
        unresolved_sites: unresolvedSites.length,
        dynamic_sites: dynamicSites.length,
        jsx_fragments_not_sites: fragmentOpenings,
        local_binding_kinds: bindingCounts,
        consumer_edges: consumerEdgeSum,
        components_without_jsx_consumers: componentList.filter((c) => c.consumers.length === 0)
          .map((c) => c.component_key),
        diagnostics: diagnostics.length,
      },
      resolution_model:
        'every JSX tag is resolved via the TS TypeChecker symbol identity ' +
        '(getSymbolAtLocation -> getAliasedSymbol chain -> canonical declaration); ' +
        'imports and barrel re-exports are followed by the alias chain; no text matching',
      component_model:
        'a local function/const-arrow/class declaration under web/src is a component ' +
        'iff its canonical symbol is used as a JSX tag anywhere in the program OR one ' +
        'of its own (non-nested) return statements returns JSX syntax',
      tag_classification:
        'identifier tags with a lowercase first ASCII letter are intrinsic (JSX name ' +
        'rule); uppercase identifiers resolve to local (canonical declaration under ' +
        'web/src) or external symbols; member-expression tags resolve via the checker ' +
        'and unresolvable/non-identifier tags are recorded as dynamic, never guessed',
      exclusions:
        'JSX fragments (no tag) are counted separately and are not element sites; ' +
        'tags resolving to local non-component symbols are still recorded as local ' +
        'sites but attach to no component record',
    },
    components: componentList,
    local_sites: localSites,
    intrinsic_sites: intrinsicSites,
    external_sites: externalSites,
    unresolved_sites: unresolvedSites,
    dynamic_sites: dynamicSites,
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
