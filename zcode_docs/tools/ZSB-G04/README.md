# ZSB-G04 — Go test lifecycle navigation (join)

Pure deterministic join of two accepted frozen artifacts into one
navigation bundle that unifies the Go **test topology** with the **test
resource-lifecycle** facts. **No Go compilation, no source re-analysis, no
name-only matching, no leak/quality/completion conclusion** — a join with
full provenance only.

## Inputs (frozen, read from the pinned mailbox blobs)

| artifact | role |
|---|---|
| `zcode_docs/artifacts/ZSB-E11/test_topology.json` | 418 Test/Benchmark/Fuzz/Example entrypoints + 132 typed `t.Run`/`b.Run`/`f.Fuzz` subtest sites |
| `zcode_docs/artifacts/ZSB-F09/test_lifecycle.json` | 276 `testing.T/B/F` Helper/Cleanup/TempDir/Setenv/Parallel sites in 202 enclosures + per-file facts + lookalike declarations |

SHA-256 pins for both inputs (and the mailbox base commit
`ca797b86661a501ec52a2206d69280186d3ec42c`) are frozen in `run.sh`/`join.py`.

## Usage

```
./run.sh <repo-checkout> <mailbox-commit> <out-dir>
```

`<repo-checkout>` is any git work tree whose object store contains the
mailbox commit and the producers' declared source bases; inputs are always
read from the pinned blobs of `<mailbox-commit>`, never from a mutable
working tree (so the tool re-runs byte-identically even after this task's
commit lands on top of the mailbox base). All scratch is a private
`mktemp -d` removed on exit; nothing fixed/global, nothing written into
the checkout.

## Provenance gate (no output on any failure)

1. repo is a git work tree; mailbox commit exists and equals the frozen pin;
2. if `HEAD` is the mailbox commit, the tree must be clean;
3. both inputs are extracted from the pinned blobs and their SHA-256 must
   match the frozen pins exactly (missing / truncated / tampered input ⇒
   nonzero exit, no artifact — see `gate-test.sh`);
4. producer-meta compatibility is **recomputed, not trusted**: both producers
   must declare the identical module path, go directive, test-file count and
   aggregate test-file hash; `E11 meta.input_files` and `F09 test_files`
   must agree per file (path + sha256); the scoped test-Go hash (sha256 over
   `relpath\n<file-sha256>\n` records of the 70 tracked `*_test.go` files)
   is recomputed from the frozen git object store at **every** declared
   source base and at the batch source base `64499df…`; F09's `go.mod` /
   `go.sum` hashes are recomputed at its base; E11's `entrypoint_counts.total`
   must equal F09's `test_entrypoint_function_count` (418);
5. intra-artifact count gates (all hard): E11 entrypoint kind counts,
   unique `(file, name)` keys and `package_path.name` ids, run/fuzz split,
   name-kind / range-loop / nesting / helper-enclosed counts, every run site
   resolving to exactly one entrypoint with agreeing reaching-entrypoint
   attribution, per-entrypoint `run_fuzz_site_count` == recomputed children,
   non-testing and unresolved counts; F09 site classification/method/
   site-form/binding/callback counts, unique enclosure keys, every site
   resolving to exactly one enclosure with agreeing kind, per-enclosure and
   per-test-file count recomputation, internal/external split, lookalike
   count;
6. cross-artifact join gates (all hard): every F09 **test** enclosure must
   match exactly one E11 entrypoint on the exact stable identifier
   `(file, name)` + identical declared position `(line, column)` (and kind
   `test` on both sides); no F09 **helper** enclosure may collide with an
   E11 entrypoint key; site attribution must partition 276 = (sites in
   matched test enclosures) + (sites in helper enclosures); every
   `subtest_closure` lifecycle site must sit in an entrypoint E11 records
   with `run_fuzz_site_count ≥ 1` (parent/child agreement).

Any failure exits nonzero and writes **no artifact** (Issue stop condition).

## Join rule

Entrypoint identity is the exact tuple `(file, name, line, column)` plus the
`package_path.name` id — the position both producers recorded for the same
top-level function declaration. A matched test enclosure attributes its
lifecycle sites to the exactly-matched entrypoint. Helper enclosures keep
their sites attributed to the helper only: neither input publishes
helper→entrypoint call-graph edges for lifecycle sites (E11 attributes only
Run/Fuzz sites, all entrypoint-enclosed, `helper_enclosed_site_count = 0`),
so no attribution is guessed — those 185 sites are explicit unmatched
records. Everything without an exact match stays in `unmatched.json`; it is
never joined by name. Producer classifications (test/example/benchmark/
fuzz, helper, subtest run/fuzz sites, resolved / dynamic_receiver /
non_testing_lookalike) are preserved verbatim.

## Output (`artifacts/ZSB-G04/`)

* `tests.json` — one navigation record per **all 418** E11 entrypoints
  (verbatim E11 facts + `run_fuzz_sites` children + `lifecycle` section:
  matched enclosure facts and verbatim F09 sites, or an explicit
  `no_lifecycle_sites` status).
* `helpers.json` — the 145 F09 helper enclosures with their verbatim
  lifecycle sites and explicit `not_derivable_from_inputs` entrypoint
  attribution; E11's 351-helper count anchor preserved.
* `unmatched.json` — explicit records: 361 entrypoints without a lifecycle
  enclosure, 145 helper enclosures and 185 sites without entrypoint
  attribution, 5 dynamic-receiver sites and 87 dynamic-name run sites
  (runtime targets/names unknown, never guessed), preserved-not-joined
  records (1 non-testing `Run` call, 2 lookalike declarations, 0 unresolved
  facts), and the gate-enforced-empty `join_failures` lists.
* `summary.json` — same `meta` (inputs + hashes + declared bases + full
  recomputed source-base compatibility evidence), `counts`, per-artifact
  `reconciliation` results and `unmatched_counts`.

Deterministic: all JSON keys sorted, lists sorted by stable record keys
(file/line/column then name/method), indent 2, trailing newline; no
timestamps, host paths or environment ordering. Two runs produce
byte-identical files.

## Runtime

Python 3 stdlib only (`json`, `hashlib`, `subprocess`); git is used
read-only to read frozen blobs. `gate-test.sh` proves the rejection paths
(wrong mailbox pin, missing input blobs, tampered input hash, non-worktree
repo: all nonzero exit, zero artifacts).
