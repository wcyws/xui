# ZSB-G03 — Go interface consistency cross-index

Pure mechanical cross-index (python3 stdlib only; no Go compilation, no
network, no product dependencies) of two accepted mailbox artifacts:

| input | facts cross-indexed |
|---|---|
| `ZSB-F03` (`zcode_docs/artifacts/ZSB-F03/interfaces.json`) | 95 joined satisfaction-pair endpoint symbols (27 interface identities, 66 struct, 2 basic), the 26-record production interfaces array, all 126 ZSB-C02 satisfaction pairs with their form/test_only/required/provided classifications |
| `ZSB-F14` (`zcode_docs/artifacts/ZSB-F14/types.json`) | 163 canonical named-type/interface dossiers (interface 27, struct 117, basic 10, signature 7, alias 2), per-dossier ZSB-C02 `implemented_by`/`implements` blocks and unmatched records |

The cross-index is navigation and reconciliation data only. No new source
analysis is performed; every emitted fact is copied verbatim from one of the
two inputs or is an exact set difference between them. **No ownership,
contract, provider, consumer, layering, architecture, correctness or quality
conclusion is drawn.**

## Identity and join rules

- A ZSB-F03 symbol (key `<package import path>|<name>`) joins a ZSB-F14
  canonical key (`<package import path>.<name>`) only on exact
  `package_path` + `name` equality, and the join additionally requires
  exact declaration `file` + `line` agreement and `kind` agreement. **No
  join is ever made by name alone**; a disagreement on a joined identity is
  a hard stop (exit 1, no output).
- A satisfaction pair joins only on exact interface-side identity
  (`package`, `name`, `file`, `line`) + type-side identity (`package`,
  `name`, `file`, `line`) + `form` (value/pointer).
- There is no fallback join. Identities present in one artifact and not the
  other are emitted verbatim as explicit absent records
  (`mismatches.json`); classifications are preserved exactly as each
  producer recorded them, never re-derived and never adjudicated.

## Provenance gate (runs before any output byte; failure = exit 1, no output)

1. the repo is a git work tree; the frozen mailbox-base commit
   `ca797b86661a501ec52a2206d69280186d3ec42c` exists;
2. each frozen input's blob **at the mailbox-base commit** hashes to its
   frozen sha256 (the mailbox-base content is the frozen content), each
   on-disk input hashes to the same frozen sha256, and each parses as JSON;
3. each input is internally consistent: every declared count in its
   meta/counts block is recomputed from its records (ZSB-F03: symbol/pair
   identity uniqueness, pair endpoint/symbol identity agreement, form and
   context counts, reference-site totals and how-tags; ZSB-F14: canonical
   key uniqueness and format, by-kind and present_in counts, pair
   reconciliation, unmatched/classification counts); duplicate identity
   keys inside a joinable set are a hard stop;
4. the two inputs are join-compatible: identical `module_path` and
   `go_directive`, and identical declared ZSB-C02 pair record counts.

Stop conditions: any gate failure, a duplicate or malformed identity, or a
kind/position disagreement on a joined identity ⇒ exit 1, no output. A
missing/malformed/hash-mismatched input never replaces accepted output.

## Determinism

Output depends only on the frozen input bytes: JSON with sorted keys, an
explicit stable sort rule for every emitted array (producer arrays copied
verbatim — required/provided method sets, reference sites, `present_in`,
`satisfaction_pair_keys` — keep producer order), no timestamps, no host
paths, no environment data. Two fresh runs produce byte-identical files.

## Files

- `join.py` — the gated deterministic cross-indexer (`--repo`, `--out-dir`).
- `run.sh` — reproducer wrapper; parse-checks and prints output sha256s.
- `gate-test.sh` — proves the gate refuses tampered-on-disk, committed-
  tampered, mailbox-absent (shallow clone) and missing inputs (exit 1, no
  output) using only task-private `mktemp -d` scratch removed by EXIT trap.
- `../../artifacts/ZSB-G03/interfaces.json` — one record per interface
  identity (27): ZSB-F03 dossier facts, ZSB-F14 dossier facts, and the
  per-interface cross agreement (position, kind, pair counts, pair identity
  sets).
- `../../artifacts/ZSB-G03/test_only.json` — every test-only identity in
  both directions: 50 ZSB-F03 test-only symbols (present/absent in ZSB-F14
  with evidence), the 63 ZSB-F03 test-only pairs against their ZSB-F14
  items, and the ZSB-F14-flagged test-only identities against ZSB-F03.
- `../../artifacts/ZSB-G03/mismatches.json` — mechanical set differences
  only: ZSB-F03 symbols absent from ZSB-F14, ZSB-F14 dossiers absent from
  the ZSB-F03 symbol set, the interfaces-array set difference, pair
  identity/classification differences, the interface-side resolution set
  difference, and declared-count disagreements (each an explicit, possibly
  empty, sorted list).
- `../../artifacts/ZSB-G03/summary.json` — provenance meta, both-artifact
  counts and the forward/reverse reconciliation proof (interfaces, symbols
  forward and reverse, pairs, side resolution).

Every artifact's `meta` records the task ID, the declared frozen source
base `64499dfa7abd49c73d9ecd6303c161071d4614cb`, the mailbox base
`ca797b86661a501ec52a2206d69280186d3ec42c`, both input paths and SHA-256
values, the producer-declared source/mailbox bases, the identity model and
the determinism rules.
