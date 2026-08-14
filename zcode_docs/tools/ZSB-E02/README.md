# ZSB-E02 — Go named-type dependency graph

Exact **named-type dependency graph** of XUI-owned **production** Go
declarations, built with `golang.org/x/tools/go/packages` + `go/types` using
**object identity** (`go/types` `Object`), never text/name matching. Produces
both directions (type→referenced and referenced→type), the complete node
inventory, plus a separate non-XUI reference report.

## What it records

- **Inputs:** git-tracked production `*.go`, `go.mod`, `go.sum` at the frozen
  source-base commit. **Excluded:** `*_test.go`, `vendor/`, generated files
  (header line matching `^// Code generated .* DO NOT EDIT\.$`), and sidecar
  content (`zcode_docs/`).
- **Nodes:**
  - every package-level **named type** declaration in a production XUI file —
    structs, interfaces, aliases, named function-signature types, and any other
    named type (map/slice/array/pointer/chan/basic underlying). Kind is derived
    mechanically from `go/types` (`alias`, or the category of the defined
    type's underlying type).
  - every package-level **function signature** — funcs and concrete methods
    (declared with a receiver). Interface methods are part of their interface
    type declaration and are **not** separate nodes; references inside their
    signatures are attributed to the interface type node.
- **Stable node key:** `package_path` + `receiver` (base receiver type name
  for methods, empty otherwise) + `name` + `kind`, plus repo-relative
  `file`/`line`/`column` so nodes sharing a stable key stay unambiguous.
- **Edges:** for every node, each reference — inside its declaration-level
  type structure — to an XUI-owned package-level named type, with the exact
  repo-relative `file`/`line`/`column` of the referenced type identifier and a
  mechanical **role**:
  `field`, `embedded`, `parameter`, `result`, `receiver`, `constraint`,
  `element`, `key` or `underlying`.
- **Walked positions:** a `TypeSpec`'s type-parameter constraints (role
  `constraint`) and RHS (initial role `underlying`); a `FuncDecl`'s receiver
  (`receiver`), type-parameter constraints (`constraint`), parameters
  (`parameter`) and results (`result`). Function **bodies**, package-level
  `var`/`const` declarations and struct tags are **not** walked — they are not
  structural type dependencies (they belong to ZSB-C01 / ZSB-E01).

### Role derivation (mechanical)

Role = the immediate structural relationship at the reference site:

| construct | role |
|---|---|
| struct field type | `field` |
| struct or interface embedded element | `embedded` |
| innermost func signature parameter / result (func-typed fields, named signature types, interface methods) | `parameter` / `result` |
| method receiver base type | `receiver` |
| type-parameter constraint expression (incl. union terms) | `constraint` |
| `Elem()` of slice / array / chan / pointer / map value | `element` |
| map `Key()` | `key` |
| `TypeSpec` RHS used directly as the definition/alias target | `underlying` |

Transparent constructs keep the outer role: parentheses, `...` (variadic
parameter), a pointer in the two pointer-permitted positions (embedded field,
method receiver), and **generic instantiation** (the instantiated type and its
type arguments all inherit the surrounding role).

- **Non-XUI facts:** references in walked type positions to named types that
  are not XUI-owned package-level declarations — `external` (stdlib/other
  modules), `predeclared` (universe: `error`, `any`, `string`, …),
  `type_param` (type parameters of the enclosing generic declaration) — are
  recorded **separately** in `non_xui_type_references.json`, never as edges,
  and never guessed.
- **Cycles are facts only:** the graph records exactly the direct structural
  references observed, makes no acyclicity assumption, performs no transitive
  closure/reduction, and draws no layering conclusion.

Resolution is by pointer identity within a single `packages.Load("./...")`
call: nodes come from `Info.Defs`; referenced types come from `Info.Uses`
(`Ident`, and `SelectorExpr.Sel` for package-qualified references). Every
emitted edge endpoint is verified against the node registry; an XUI-owned
`TypeName` outside the registry, or a `nil` resolution, is a **hard stop**.

## Provenance gate

`-source-commit` is **mandatory**. Before any analysis the generator verifies:

1. `git -C <source> rev-parse --is-inside-work-tree` == `true`;
2. `git -C <source> rev-parse HEAD` exactly equals `-source-commit`;
3. `git -C <source> status --porcelain` is empty.

On any mismatch it exits `1` and writes **no artifact**.

## Usage

```sh
./run.sh <frozen-checkout> <source-commit-sha> <out-dir>
```

`run.sh` keeps all Go caches outside the repository, downloads module
dependencies once, then runs the generator offline with `GOPROXY=off
-mod=readonly`. To reuse a populated cache across runs set
`ZSB_E02_CACHE_DIR=<dir>`.

Direct invocation (caches must already be populated):

```sh
go run . -source <frozen-checkout> -source-commit <sha> -out <out-dir>
```

## Output (`<out-dir>/`)

- `nodes.json` — the complete node inventory (named types + function
  signatures) sorted by node ref, each with `outgoing_site_count`.
- `type_to_referenced.json` — forward direction: every node with ≥1 outgoing
  edge, listing sorted `referenced` groups (`type`, `role`, `sites`).
- `referenced_to_type.json` — reverse direction: every XUI named type with ≥1
  incoming edge, listing sorted `referenced_by` groups (`source`, `role`,
  `sites`).
- `non_xui_type_references.json` — sorted separate facts (`site`, `source`,
  `category`, `type_text`, `referenced_pkg`).
- `summary.json` — canonical `meta` (provenance + models) plus reconciled
  `counts` and an explicit `reconciliation` block
  (`forward_equals_reverse`, `role_counts_sum_equals_edge_sites`,
  `total_equals_edges_plus_non_xui`, `all_endpoints_resolved`).

Determinism: repo-relative stable paths, explicit sorting everywhere (nodes,
groups, sites, roles, categories), fixed JSON (indent 2, trailing newline).
No timestamps, host paths, or map iteration order in any artifact.

## Stop conditions

If any production package fails to type-check, any production package/file is
not loaded, any reference fails to resolve by object identity, an XUI-owned
type is missing from the node registry, or forward/reverse edge counts do not
reconcile, the generator stops and writes **no artifact** (no degradation to
regex, name matching, or source repair).
