# ZSB-K02 receipt — Go test reference to callable evidence neighborhood

- **Issue:** wcyws/xui #579 (ZSB-K02, batch K under batch control #577)
- **Task ID:** `ZSB-K02`
- **Role:** Zcode sidecar Task Worker (one issue only; no labels touched, no PR opened/merged, nothing pushed, no `gh` mutations)
- **Branch:** `zcode/ZSB-K02-test-callable-neighborhood` (worktree `/work/zcode-wt/K02`)
- **Mailbox/input base (worktree HEAD / PR target `zcode/docs-mirror`):** `eb03d87ab816e15115adffad8e271519542c1aab`
- **Read-only frozen SOURCE base (analyzed):** `64499dfa7abd49c73d9ecd6303c161071d4614cb`
- **blocked_by:** none; dependencies: accepted ZSB-J03 (test/helper reference
  neighborhoods) and ZSB-J01 (callable evidence neighborhoods) artifacts,
  present and hash-frozen at the mailbox base; nothing else consumed

## Value

One disposable offline navigation join attaching the ZSB-J01 callable
evidence neighborhood to every ZSB-J03 test/helper production reference
whose producer identity agrees exactly, preserving the J03 test/helper
topology and reference sites verbatim. Navigation facts only — no
coverage, adequacy, causality, behavior, quality or completeness claim.

## Frozen inputs (pins verified on disk AND as mailbox-commit blobs)

| producer | artifact | sha256 (verified) |
|---|---|---|
| ZSB-J03 | `zcode_docs/artifacts/ZSB-J03/test_reference_neighborhoods.json` | `7d05615367a39e1f106b6cf4e68b98a378ae2f6da6d3fd84633f39e5bb884858` |
| ZSB-J03 | `zcode_docs/artifacts/ZSB-J03/helper_reference_neighborhoods.json` | `32cdbc4aac6dfa4ad328eedf238ecb5a900c9c708a8e393104c7d68cef8a4e80` |
| ZSB-J01 | `zcode_docs/artifacts/ZSB-J01/callable_neighborhoods.json` | `8d0793948eca015e9473d17272cb013009ef4faaf8bf2e0ff1db810aea84d133` |

Base facts (**recomputed by the tool, not trusted**): both J03 files and
J01 declare source base `64499df…` in their meta; the module path
`github.com/wcyws/xui` is re-derived from `go.mod` at the frozen source
base; every referenced test file's package identity (clause, line, test
package path/kind) is re-derived from the frozen `64499df` blobs and must
agree with every J03 record.

## Join rule (exact identity only; never name-only, never nearest-match)

A J03 production reference is attached to a ZSB-J01 callable neighborhood
iff the J03 `production_declaration` and the ZSB-J01 canonical callable
agree EXACTLY on all seven fields — package_path, receiver, name, kind,
declaration file, declaration line, declaration column (the ZSB-I01 spine
key `pkg|recv|name|kind|f:l:c`, itself rebuilt from each J01 canonical
record before any join). A J03 declaration sharing the 4-field identity
(package, receiver, name, kind) with a J01 callable but disagreeing on the
position is a canonical-position conflict HARD STOP, never a silent
non-join. Non-callable declaration kinds (not present in the rebuilt J01
kind universe: func/method only) are unmatched with reason
`non_callable_declaration_kind`; callable-kind identities absent from the
J01 universe are unmatched with reason `no_callable_at_exact_identity`
(none occur in the frozen inputs). The J03 test/helper topology
(entrypoints, helpers, package identities, enclosure proofs, run/fuzz
children, H06 lifecycle/helper facts) and every reference site are
preserved verbatim; only a `callable_attachment` block is added per
reference.

## Outputs (allowlist only; python3 stdlib; deterministic)

- Tool: `zcode_docs/tools/ZSB-K02/{README.md, build.py, run.sh, gate-test.sh, verify.py, source-check.sh}`
  (`build.py` sha256 `bac9d5ce63e2a6f22ad5b7c16ab9e8b0a57014fe3839cba578213f6d74fead83`)

| artifact | bytes | sha-256 |
|---|---|---|
| `artifacts/ZSB-K02/test_callable_neighborhoods.json` | 7188298 | `af5b14791dbc299cbfe90f83bb78210254821d6f45bce0a7bb56c5e53b7bc1cf` |
| `artifacts/ZSB-K02/helper_callable_neighborhoods.json` | 1163832 | `0402d073be76c960ba18e3a506d23c667744c57bc1f02cf7292e78d61c303998` |
| `artifacts/ZSB-K02/unmatched.json` | 2694449 | `a67bbdbda6719431bec17e2eae2a23c8849a90a2b1297fca53acba0e07f875f6` |
| `artifacts/ZSB-K02/summary.json` | 5526 | `5cef403cbfe1997931f1795685c176052af98871c8009a8362d98aa9b90f8d4a` |

## Result facts (all gate-enforced)

- **Exact partition of all 3105 J03 references** (2848 test + 257 helper):
  1351 attached (1301 test + 50 helper) + 1754 unmatched (1547 test + 207
  helper) = 3105; attached + unmatched == totals per side and overall,
  every reference-site identity `(file,line,column)` unique per side and
  across sides, no duplicate attach, nothing dropped.
- **Attached callables:** 1351 attachment pairs resolve to 132 distinct
  ZSB-J01 callables (test: 813 func + 488 method; helper: 39 func + 11
  method); 290 of the 422 J01 callables are never referenced by any J03
  test/helper reference (fact only, no adequacy claim).
- **Unmatched (explicit, evidence per record):** 1754
  `non_callable_declaration_kind` (test: 846 type + 641 const + 60 var;
  helper: 140 type + 66 const + 1 var — the rebuilt J01 universe holds
  func/method callables only); 0 `no_callable_at_exact_identity`. No
  nearest-match, name-only or similarity join exists anywhere.
- **Neighborhoods:** 418 test (408 with ≥1 attachment, 10 with 0) and 145
  helper (24 with ≥1, 121 with 0) — J03 topology deep-equal verbatim
  (proven independently by `verify.py`), reference order preserved.
- **Input rebuild:** 422 J01 spine keys rebuilt from canonical fields ==
  the file's own keys, `counts.neighborhoods_keyed`/`by_kind` agree; 418 +
  145 J03 enclosure identities unique, kind rule re-derived from names,
  per-neighborhood counts agree, `referenced_identifier` == declaration
  name at all 3105 references.

## Frozen-source checks (`source-check.sh` at `64499df…`)

3803 checks, 0 failures: all 132 distinct attached ZSB-J01 callable
declarations hold their declared-name identifier at the canonical
file:line:column (identifier boundaries both sides); all 3105 reference
sites hold their `referenced_identifier` token at the recorded position;
package clauses of every referenced test file agree with the recorded
neighborhood `package_identity`.

## Negative gates (`gate-test.sh`, 19/19 PASS: exit 1, no output, message match)

not-git; wrong mailbox (`blob missing at`); tampered input digest; dirty
worktree at mailbox HEAD; non-JSON parse error; duplicate JSON object key
(textual tamper, re-pinned); J01 canonical key-rebuild drift; J01
`counts.by_kind` drift; J03 per-neighborhood count drift (silent drop,
test and helper sides); duplicate reference-site identity (order
preserved so the identity gate fires); dropped neighborhood (stale
`neighborhood_count`); duplicated entrypoint neighborhood (count kept
consistent so the identity gate fires); **canonical-position conflict**
(func reference declaration line tampered while the 4-field identity
still matches a J01 callable — hard stop, never a silent non-join);
`referenced_identifier` drift; reference file drift (missing blob at the
frozen source base); entrypoint kind-rule drift; reference package
identity conflict; reference order drift. All throwaway clones are
task-private `mktemp -d` with EXIT-trap cleanup (`--shared` alternates,
object store never mutated); the real worktree is never modified.

## Determinism / byte-identical proof

Two fresh isolated runs (`mktemp -d`) plus the committed artifacts:
`cmp` identical for all four files across all three copies; `verify.py`
additionally proves every committed file is byte-equal to its canonical
JSON serialization (indent 2, sorted keys, ensure_ascii, trailing
newline; no timestamps, host paths, environment data).

## Stop conditions honored

No hash drift, no parse anomaly, no duplicate or ambiguous identity, no
canonical-position conflict, no package derivation conflict, no count
drift, no silent drop — no blocker hit; every artifact written. Had any
gate failed, `build.py` exits 1 and writes nothing (proven by the 19
negative cases). Undetermined facts are expressed as explicit unmatched
records with reasons (none occurred beyond
`non_callable_declaration_kind`).

## Changed paths (allowlist only)

```
zcode_docs/tools/ZSB-K02/README.md
zcode_docs/tools/ZSB-K02/build.py
zcode_docs/tools/ZSB-K02/gate-test.sh
zcode_docs/tools/ZSB-K02/run.sh
zcode_docs/tools/ZSB-K02/source-check.sh
zcode_docs/tools/ZSB-K02/verify.py
zcode_docs/artifacts/ZSB-K02/test_callable_neighborhoods.json
zcode_docs/artifacts/ZSB-K02/helper_callable_neighborhoods.json
zcode_docs/artifacts/ZSB-K02/unmatched.json
zcode_docs/artifacts/ZSB-K02/summary.json
zcode_docs/receipts/ZSB-K02.md
```

`git status --porcelain` shows only the two new `ZSB-K02` directories and
this receipt; `git diff --check` clean. No `main`, `docs/**`,
`.github/**`, product code, other task directories, other worktrees, or
Codex HOME touched. No product dependencies added.

## Verification commands (re-runnable)

```
python3 -m json.tool zcode_docs/artifacts/ZSB-K02/*.json > /dev/null  # parse
zcode_docs/tools/ZSB-K02/run.sh            # gated rebuild + verify.py (30 checks) + sha256s
zcode_docs/tools/ZSB-K02/gate-test.sh      # 19 negative cases, all PASS
zcode_docs/tools/ZSB-K02/source-check.sh   # 3803 frozen-source checks at 64499df
sha256sum zcode_docs/artifacts/ZSB-K02/*.json
git diff --check
git diff --name-only eb03d87ab816e15115adffad8e271519542c1aab..HEAD
```

## Remains

None for this task. The 1754 non-callable-kind references and the 290
never-referenced J01 callables are recorded facts (explicit unmatched /
counts in `summary.json`), not open work; no coverage, adequacy or
behavior claim is made about them.
