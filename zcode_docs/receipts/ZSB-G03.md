# ZSB-G03 receipt — Go interface consistency cross-index

- **Issue:** wcyws/xui #506 (ZSB-G03) — Go interface consistency cross-index
- **Task ID:** `ZSB-G03`
- **Role:** Zcode sidecar Task Worker (one issue only; no labels touched, no
  PR opened/updated/merged, no push, no other tasks read)
- **Branch:** `wt/zcode/ZSB-G03-go-interface-crossindex`
- **Worktree:** `/work/zcode-wt/G03` (based exactly at the mailbox base)
- **Mailbox base (worktree start / PR target):** `ca797b86661a501ec52a2206d69280186d3ec42c` (`zcode/docs-mirror`)
- **Declared frozen read-only source base:** `64499dfa7abd49c73d9ecd6303c161071d4614cb`
- **blocked_by:** accepted ZSB-F03 and ZSB-F14 artifacts (present and
  hash-frozen at the mailbox base; nothing else consumed — no live task
  output, no unaccepted artifact, no other Batch G task)

## Value

One offline cross-index that reconciles the accepted interface
implementer/use dossier (ZSB-F03) against the accepted Go type navigation
bundle (ZSB-F14) by exact stable identities: every F03 interface identity,
every one of the 126 accepted satisfaction pairs, every joined symbol
forward and reverse, and every test-only identity in both directions.
Pure mechanical set operations (python3 stdlib only, no Go compilation, no
network) — mismatches are mechanical set differences only; no correctness,
quality, ownership, provider/consumer, layering or architecture conclusion
is drawn.

## Frozen inputs (gate-verified on disk AND at the mailbox-base commit)

| input | artifact | sha256 |
|---|---|---|
| ZSB-F03 | `zcode_docs/artifacts/ZSB-F03/interfaces.json` | `f7bec316e8f6f4dd7fa3ba08cf826af082059b0ecf5999a549feb2e767c8d78e` |
| ZSB-F14 | `zcode_docs/artifacts/ZSB-F14/types.json` | `7b9f246660f0b3a89a298b85f683c013b38d715d477a14e6435bb16c156beed2` |

Input compatibility (gate-checked): identical `module_path`
`github.com/wcyws/xui` and `go_directive` `1.25.0`; both artifacts declare
the same ZSB-C02 pair record count (126) and the same upstream ZSB-C02
artifact sha256 `d2173f5dc1db147347cf9c9264bbc3487de7d3a5e12e9cc613b7d0874bf20337`.

## Fixed rules (mechanical; no name-only joins)

- ZSB-F03 symbol key `<package import path>|<name>` joins a ZSB-F14
  canonical key `<package import path>.<name>` only on exact package +
  name equality **plus exact declaration file + line agreement and kind
  agreement**; a disagreement on a joined identity is a hard stop (exit 1,
  no output).
- Satisfaction pairs join on exact interface-side identity (package, name,
  file, line) + type-side identity (package, name, file, line) + form.
- No fallback join: identities present in only one artifact are emitted
  verbatim as explicit absent records; classifications (form, test_only,
  kind, required/provided method sets, resolutions) are copied verbatim and
  never adjudicated.
- Determinism: sorted JSON keys, explicit stable sort rules for every
  emitted array, producer order preserved for verbatim-copied producer
  arrays; no timestamps, no host paths, no environment data.

## Outputs

- Tool: `zcode_docs/tools/ZSB-G03/{join.py, run.sh, gate-test.sh, README.md}`
  (python3 stdlib only; task-private `mktemp -d` scratch + EXIT trap in
  `gate-test.sh`; no product dependencies)
- Artifacts (`zcode_docs/artifacts/ZSB-G03/`):
  - `interfaces.json` sha256 `69e727096d2175051c730a7a4a2df3c4a004f94af0edd0b6ee4bdd77b96fd33c`
  - `test_only.json` sha256 `4989cd61fba2a1b323d8436cbe56e326441de28335c8f6ea7add50c4b9f55ee6`
  - `mismatches.json` sha256 `6b9f42fe92912a0ce7d32d67de47b425a24204963dcda1c5f4a05bc52ae93959`
  - `summary.json` sha256 `8b5da4c781fbd9a3cf7c8160143d2134c47364755aacf1dae4650b7e38016f62`

Every artifact `meta` records: task ID `ZSB-G03`, source base
`64499dfa7abd49c73d9ecd6303c161071d4614cb`, mailbox base
`ca797b86661a501ec52a2206d69280186d3ec42c`, both input paths + sha256,
producer-declared source/mailbox bases, identity model, classification
preservation, mismatch model and determinism rules.

## Result facts (mechanical cross-index of the frozen inputs)

- Interfaces: F03 interface symbols **27** (26 production + 1 test-only) ==
  F14 interface-kind dossiers **27**; identity sets equal (0 each direction);
  position agreement verified on **27/27**, kind agreement **27/27**;
  per-interface pair counts agree **27/27** and per-interface pair identity
  sets equal **27/27**.
- Pairs: F03 **126** == F14 `implemented_by` items **126**; identity sets
  equal (0 F03-only, 0 F14-only); forms value **39/39**, pointer **87/87**;
  contexts production **63/63**, test-only **63/63**; required/provided
  method sets verbatim-equal on **126/126** pairs, classification
  disagreements **0**.
- Side resolution: both sides resolved **63/63**; type side unresolved
  **63/63**; interface side unresolved F03 **1** vs F14 **0** — the single
  difference is the test-only reflexive pair
  `internal/node/install.testingT` (F03: no ZSB-C01 production declaration
  record for either side; F14: interface side keyed from the ZSB-E05
  declaration, type side unresolved). Recorded verbatim from both sides in
  `mismatches.json` `interface_side_resolution_set_difference` — a
  join-scope difference, not a correctness judgment.
- Symbols forward: **95** F03 symbols → **46** joined into F14 (interface 27,
  struct 17, basic 2; all with position + kind agreement), **49** absent —
  every one flagged `test_only=true` by ZSB-F03 (explicit list, not a
  judgment); production symbols absent: **0**.
- Symbols reverse: **163** F14 dossiers → **46** present as F03 symbols,
  **117** absent (struct 100, basic 8, signature 7, alias 2), of which
  **0** carry ZSB-C02 facts (none is a satisfaction-pair endpoint).
  Forward joined 46 == reverse present 46 (forward/reverse counts agree).
- Test-only universe: 50 F03 test-only symbols (49 absent from F14, 1 —
  `testingT` — present via a ZSB-E05 declaration); 63 F03 test-only pairs,
  all 63 present as F14 items with verbatim-equal classifications and
  unresolved type sides; 50 distinct F14-flagged test-only C02 type
  identities, all present as F03 test-only symbols; 1 F14 ZSB-E05
  test-only interface declaration (`testingT`), present as an F03 symbol
  and absent from the F03 production interfaces array.
- Explicit empty difference sections: pair identity differences 0, pair
  classification disagreements 0, declared-count disagreements 0,
  F03-production-symbols-absent 0, F14-C02-fact dossiers absent from F03 0.

## Minimum proof (run on the final tree)

- Provenance gate negatives (`zcode_docs/tools/ZSB-G03/gate-test.sh`,
  throwaway `mktemp -d` clones, real worktree untouched):
  - case 1 tampered input on disk → **exit 1, no output. PASS**
  - case 2 tampered input committed at HEAD → **exit 1, no output. PASS**
  - case 3 mailbox-base commit absent (depth-1 shallow clone of the task
    branch, inputs on disk byte-identical) → **exit 1, no output. PASS**
    (rerun after the ZSB-G03 commit; pre-commit run reported SKIP because
    HEAD was still the mailbox base)
  - case 4 missing input file → **exit 1, no output. PASS**
- Additional gate-layer negatives (scratch copies with patched frozen
  constants only; the committed tool is untouched):
  - mailbox-blob layer: on-disk input bytes matching a patched frozen sha
    but a differing blob at the mailbox commit → **exit 1**
    (`input sha256 mismatch at mailbox base …`), no output.
  - internal-consistency layer: inputs hashing to the patched frozen values
    but with a tampered declared count
    (`meta.counts.satisfaction_pairs` 126→125, records unchanged) →
    **exit 1** (`ZSB-F03 counts.satisfaction_pairs != len(satisfaction_pairs)`),
    no output.
- Determinism: `run.sh` executed into the committed artifact directory plus
  two fresh `mktemp -d` directories — all four artifacts **byte-identical**
  (`cmp`, 4/4 files x 3 runs). A fresh `git clone --no-local` of the repo at
  the mailbox base plus a copy of the tool directory reproduces all four
  artifacts **byte-identically**. **PASS**
- Artifact checks: all four artifacts parse (`python3 -m json.tool`);
  no host paths (`/work`, `/tmp`, `/root`, `/home`) inside any artifact;
  input sha256s re-verified on every run by the gate. **PASS**
- Representative spot-checks (open both input artifacts, compare): the
  `HTTPServer` dossier cross-record (F03 reference sites, pair counts,
  forms, context splits == F14 implemented_by counts) exact; the
  `testingT` cross-record (test-only reflexive value pair, E05-keyed F14
  dossier, both resolution classifications) exact; the
  `buildControllerServer` test-only pair record (F03 pair vs F14
  implemented_by item with unresolved type side) verbatim-equal. **PASS**
- Path allowlist: `git diff --name-only ca797b8..HEAD` contains only
  `zcode_docs/tools/ZSB-G03/**`, `zcode_docs/artifacts/ZSB-G03/**`,
  `zcode_docs/receipts/ZSB-G03.md`. **PASS**
- `git diff --check` clean; no secrets (the only `secret`-substring hits
  are the source-code identifiers `secretEncoder`/`SecretCodec` copied
  verbatim from the inputs); worktree clean after commit. **PASS**

## Exclusions honored

No changes to `main`, `docs/**`, `cmd/**`, `internal/**`, `migrations/**`,
`web/**`, repo-root `go.mod`/`go.sum`, `.github/**`, any other `zcode_docs`
task directory (the ZSB-F03/ZSB-F14 input dirs were read only), Codex
HOME/config/auth/token, or other worktrees. No GitHub labels, PRs, pushes or
comments. No product dependencies added. No architecture, ownership, schema,
migration, contract, provider/consumer readiness, security, compliance,
coverage, dead-code, quality, priority or currentness conclusions. Scope was
not expanded; no blocker encountered (all frozen inputs present, parsed,
hash-verified and joinable by exact stable identifiers).
