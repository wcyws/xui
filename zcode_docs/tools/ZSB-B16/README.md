# ZSB-B16 — Go log-call inventory generator

Static AST generator for issue #355 (Task `ZSB-B16`). It inventories Go
logging call sites and statically visible field keys from the frozen source
base using only `go/parser` + `go/ast` (no type checking, no execution, no
network, no secrets).

## Detection

A call is recorded when its callee is `<pkg>.<Verb>` where `<pkg>` resolves
(via the file import map) to import path `log/slog` or `log`. Each call is
categorized:

- `event` — emits a log record: `Info`/`Debug`/`Warn`/`Error`/`Fatal`/
  `Panic`/`Log` (+`Context` variants), `Output`, and stdlib `log`
  `Print*`/`Fatal*`/`Panic*`.
- `attr` — keyed value constructor: `slog.String`/`Int`/`Int64`/`Uint64`/
  `Float64`/`Bool`/`Duration`/`Time`/`Any`/`Group`.
- `logger` — `New`/`Default`/`With`/`WithGroup`/`WithAttrs`/`NewTextHandler`/
  `NewJSONHandler`.
- `config` — `SetDefault`.

For `event` calls the message (first arg, or second arg for `*Context`
variants) and the alternating key/value field keys after the message are
recorded. For `attr` calls the first arg is the key. For `slog.With` the
key/value pairs are recorded. Non-literal keys/values are marked `dynamic`.

Each record carries repo-relative `file`, `line`, `package`, `test_file`
flag, resolved `import_path`, and `callee`.

## Source surface observed

This source logs exclusively through the `log/slog` package (no method/receiver
loggers, no stdlib `log.*` calls), so detection is unambiguous and free of
`.Error()`-style collisions.

## Determinism

- Input `.go` files walked in lexicographic order; output sorted by
  `(file, line)`; no timestamps, absolute paths, host, or env data.
- A rerun produces a byte-identical artifact (verified: `cmp` identical).

## Provenance

The recorded `source_base_commit` is bound to the actual input, never
independent: `-source` must be a clean git checkout whose `HEAD` exactly
equals `-source-commit`. The tool verifies this before scanning and fails hard
on any mismatch or missing commit, so a caller cannot scan a different tree
while the artifact claims the frozen source. The clean working tree guarantees
the on-disk files equal the declared commit's tree.

## Run

```
cd zcode_docs/tools/ZSB-B16
go run . \
  -source <frozen-source-checkout> \
  -out ../../artifacts/ZSB-B16/log_calls.json \
  -source-commit f6f51dc66ed19dd08b32d64231741a7752e895d3
```

`<frozen-source-checkout>` must be a clean checkout at exactly
`f6f51dc66ed19dd08b32d64231741a7752e895d3`, e.g.
`git worktree add --detach <path> f6f51dc66ed19dd08b32d64231741a7752e895d3`.

Output: `zcode_docs/artifacts/ZSB-B16/log_calls.json`.
