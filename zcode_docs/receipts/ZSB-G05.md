# ZSB-G05 receipt — Go callable runtime-facet navigation (join)

- **Issue:** wcyws/xui #510 (ZSB-G05) — Go callable runtime-facet navigation
- **Task ID:** `ZSB-G05`
- **Role:** Zcode sidecar Task Worker (one issue only; no labels touched, no PR opened/merged, no push, no `gh`)
- **Branch:** `wt/zcode/ZSB-G05-go-callable-facets`
- **Worktree:** `/work/zcode-wt/G05`
- **Mailbox base (worktree start / PR target):** `ca797b86661a501ec52a2206d69280186d3ec42c`
- **Frozen read-only source base:** `64499dfa7abd49c73d9ecd6303c161071d4614cb`
- **blocked_by:** accepted ZSB-F13, ZSB-E06, ZSB-E07, ZSB-E08, ZSB-E09,
  ZSB-E10 artifacts (all present and hash-frozen at the mailbox base;
  nothing else consumed; unaccepted ZSB-F08 explicitly NOT consumed)

## Value

One offline navigation bundle that attaches every accepted runtime-facet
record (context surface, concurrency, time, OS/process/filesystem calls,
JSON-codec type flow) to the exact ZSB-F13 callable dossier: 148 records
attached to 70 of the 422 canonical callables, 31 producer-declared
non-callable sites preserved with distinct classifications, 0 unmatched —
179 of 179 producer records reconciled exactly once. Pure mechanical join
of frozen producer facts (python3 stdlib join over a Go-stdlib go/parser
extent scan; no golang.org/x/tools, no network, no product dependency) —
no correctness, completion, coverage, ownership, contract, provider,
consumer or architecture conclusion is drawn.

## Frozen inputs (all hash-verified at the mailbox base by the run gate, on every run)

| producer | source base (producer-declared) | artifact | sha256 |
|---|---|---|---|
| ZSB-F13 | `772d0bb93401e62d52b9eaa272c89b810f413de6` (E01 declaration facts) / `7eb22808a8a23309b3a0672a36fb3e179f7bdccf` (C01) | `zcode_docs/artifacts/ZSB-F13/callables.json` | `0535cf9162864f3dec588219d395624fc8e7ae2ac051c073c18f38353d5c73e4` |
| ZSB-E06 | `772d0bb93401e62d52b9eaa272c89b810f413de6` | `…/ZSB-E06/context-surface.json` | `3c73eb8ce03b8ef71803ed2627bffe6f2f12485debc499c9e88d07ef7abef148` |
| ZSB-E07 | 〃 | `…/ZSB-E07/concurrency_index.json` | `7c2b1d756e46b365c4e81d232b49ff913c3b62fc68338aa39f99a41498f22c83` |
| ZSB-E08 | 〃 | `…/ZSB-E08/time-index.json` | `e1eea80a364f20cff9023ec65583bd0a49634edab13ab627917abe65307c856d` |
| ZSB-E09 | 〃 | `…/ZSB-E09/calls.json` | `4ed06f87c8f9c8831a186f1d3f2588ae97088a41cb2b8980b209ff4d14badf13` |
| ZSB-E10 | 〃 | `…/ZSB-E10/json_codec_type_flow.json` | `ef36e353b16fd8d1acff85186a1ceef70250392387330268acc7e91e6762c4d9` |

## Base/hash compatibility (stop-condition check) — result: COMPATIBLE

- All five producers declare source base `772d0bb…`, an **ancestor** of the
  frozen base `64499df…`; `git diff --name-only 772d0bb 64499df` touches
  only `docs/**` (no production Go file) — verified by the run gate against
  every declared base.
- The extracted frozen scope (83 production Go files, 0 generated, tests /
  vendor / sidecar excluded) reproduces every producer's declared digest:
  - prod-only digest `400464d5f4995e2e46a75434d085d494750fe64db3116f50ad78fd1d15a016e8`
    == the `prod_go_files_sha256` declared by ZSB-E06/E07/E10;
  - prod+go.mod+go.sum digest `053b0c1019f02ed6c62f1b008c0e1f01008d9a5b4235c45d136c1d2f0247e2a8`
    == the ZSB-E09 `prod_go_files_sha256` and the ZSB-E10 `inputs_sha256`;
  - `go.mod` `57017f61a88feaaab8d08b1880d0cf35f55fb06cf42f208e2a6ec64171c3eeaf` /
    `go.sum` `774c268ff622d6dcc469c7c019a54061c2c04de766d2634b6762c4fa4b551076`
    == the E07/E08/E10 pins; `module_path`/`go_directive`/`package_count`
    agree across all producers.
- F13's callable universe (422 canonical keys) is reproduced independently
  by `astscan.go` at the frozen base with **exact file/line/column
  agreement in both directions** (hard gate inside the join).

## Fixed rules (mechanical; no name-only joins)

- Canonical key = `package_path:receiver:name:kind` (the ZSB-F13 model);
  astscan emits identifier positions and `[Decl.Pos(), Decl.End()]` extents
  in go/token coordinates — the same coordinate model every producer used.
- Rule A (identity + declaration position): E06 `signatures` func/method
  records join only when the identity is an F13 key AND the declared
  position equals both the F13 declaration and the astscan name position.
- Rule B (identity + containment): E07 all lists, E08 func/method-enclosed,
  E09 `resolved_calls`, E10 func/method-enclosed records join only when the
  identity is an F13 key AND the site position lies inside that exact
  callable's extent; producer-declared enclosing positions are cross-checked
  against astscan whenever present.
- Rule C (containment only): E06 `constructor_calls`/`cancel_functions`/
  `value_sites` and E09 `unresolved_candidates` carry no callable identity;
  they join only when the site lies in exactly ONE top-level callable
  extent whose key exists in the registry (top-level declarations never
  overlap); identity is derived from containment, never guessed from names.
- Rule D (non-callable): E06 `interface_method` signatures (verified against
  astscan interface-method name positions), E08/E10 type-enclosed and
  package-scope records (verified against astscan type/value extents) are
  recorded in `non_callable_sites.json` with distinct producer
  classifications and containment evidence — never keyed as callables.
- Any record failing its rule lands verbatim in `unmatched.json` with
  reason + evidence; no fallback join exists. Determinism: sorted JSON
  keys, facet/site lists sorted by (file, line, column, canonical record
  serialization), indent 2, trailing newline; no timestamps/host paths/env.

## Outputs

- Tool: `zcode_docs/tools/ZSB-G05/{astscan.go, go.mod, join.py, run.sh, gate-test.sh, README.md}`
  (Go stdlib astscan in its own nested module — zero requirements, no
  go.sum; python3 stdlib join; task-private `mktemp -d` scratch with EXIT
  trap, no fixed/global tmp paths; all git reads from the object store of
  the given repo, so the documented run works from a plain
  `git clone --no-local` checkout).
- Artifacts:
  - `zcode_docs/artifacts/ZSB-G05/callable_facets.json`
    sha256 `a9637b0edd24ad4701425576d36f15392ac1e936f2326bfe43bee20d2c00405d`
  - `zcode_docs/artifacts/ZSB-G05/non_callable_sites.json`
    sha256 `7ff658f76458ce37c3be0a5c167940d3622178e5da9169198f0ded9543ae6bf2`
  - `zcode_docs/artifacts/ZSB-G05/unmatched.json`
    sha256 `38a485390abc16f1b84b45f36419f6d6a104f417abee7c0b5e5a9ade4fd03ea8`
  - `zcode_docs/artifacts/ZSB-G05/summary.json`
    sha256 `49ec5477cd491664d69c59cfe4bfe91d03217aebafe8b7acca3149df4c9128c2`

Every artifact records task ID, source commit `64499df…`, mailbox commit
`ca797b8…`, all six input paths + SHA-256, repo-relative paths, the join
model and the scope-verification facts; `unmatched.json` carries the
explicit (empty) unmatched record set.

## Result facts (joined from the frozen inputs)

- Callable universe keyed: **422/422** (astscan agreement exact both
  directions); **70** callables carry facets, 352 are facet-free but keyed.
- Attached facet records: **148** — E06 43 (35 signatures + 6
  constructor_calls + 2 value_sites), E07 17 (all 10 lists), E08 49 (10
  duration_uses + 39 time_calls), E09 21 (10 resolved_calls + 11
  unresolved_candidates), E10 18 (13 codec_sites + 2
  other_encoding_json_calls + 3 raw_message_sites).
- Non-callable sites: **31** — E06 16 `interface_method_declaration`;
  E08 10 (3 duration_declarations + 7 duration_uses: 4
  `type_declaration_site`, 6 `package_scope_value_declaration_site`);
  E10 5 `type_declaration_site` (json.RawMessage struct fields).
- Unmatched: **0**. Per-list identity: attached + non_callable + unmatched
  == list length == producer-declared meta count for **all 23 producer
  lists** (e.g. E06 signatures 35+16+0=51, E08 time_calls 39+0+0=39,
  E10 raw_message_sites 3+5+0=8); overall 148+31+0=179.

## Minimum proof (fresh on the final tree)

- Provenance gate (`zcode_docs/tools/ZSB-G05/gate-test.sh`, throwaway
  `git clone --no-local` clones in task-private mktemp scratch; real
  worktree untouched): tampered input committed at a wrong mailbox commit
  → **hash mismatch**, exit 1, no output byte; missing input artifact →
  exit 1, no output; wrong mailbox commit whose input blobs are
  byte-identical to the pins (the accepted base's own parent `d6d2a24`) →
  the exact mailbox-commit pin refuses, exit 1, no output; positive
  control: the same plain clone with the pinned mailbox runs end to end
  and writes all four artifacts. **4/4 PASS** (`ALL GATE CASES PASS`).
- Determinism: `run.sh` executed three times (committed location + two
  fresh isolated mktemp output dirs); all four artifacts byte-identical
  (`cmp`) across runs and with the committed bytes, sha256s above.
  **PASS**.
- Artifact parse/hash checks: `python3 -m json.tool` parses all four
  artifacts; input sha256s re-verified from the pinned mailbox blobs on
  every run; no host paths (`/work`, `/tmp`, `/root`) inside any artifact.
  **PASS**.
- Representative facet source-checks (open the frozen source
  `git show 64499df:<file>`, compare against the dossier facets):
  1. **ZSB-E07** `sshtransport:Dialer:Dial:method` — chan makes
     dial.go:144:17/145:20, go statement 146:2, closes 149:2, receives
     150:2, chan type sites and goroutine callee all inside Dial. **PASS**
  2. **ZSB-E08** `cmd/xnode::printEnvironmentReport:func` —
     `r.DetectedAt.Format(time.RFC3339)` at bootstrap.go:114:51. **PASS**
  3. **ZSB-E09** `internal/node/install:OSFilesystem:MkdirAll:method` —
     `os.MkdirAll(path, perm)` at fs.go:56:12, enclosing decl line 55. **PASS**
  4. **ZSB-E10** `cmd/xnode::printInitResultJSON:func` —
     `json.NewEncoder(w).Encode(r)` at bootstrap.go:128:14, enclosing name
     position 127:6 exact. **PASS**
  5. **ZSB-E06** `httpapi/common::WithRequestID:func` /
     `::RequestIDFrom:func` — constructor `context.Background()` 31:9,
     value producer `context.WithValue` 33:9, value consumer `ctx.Value`
     44:10, both signatures joined by identity + exact declaration
     position. **PASS**
- Path allowlist: changed paths vs `ca797b8` are only
  `zcode_docs/tools/ZSB-G05/**`, `zcode_docs/artifacts/ZSB-G05/**`,
  `zcode_docs/receipts/ZSB-G05.md`. **PASS**.
- `git diff --check` clean (staged + unstaged); worktree clean after
  commit. **PASS**.

## Exclusions honored

No changes to main, docs/**, cmd/**, internal/**, migrations/**, web/**,
repo-root go.mod/go.sum, .github/**, other zcode_docs task dirs (the six
input artifact dirs were read only), Codex HOME/config/auth/token. No
GitHub labels, PRs, pushes or comments. No product dependencies added
(astscan module has an empty requirement set). No
ownership/contract/provider/consumer/architecture/coverage conclusions.
ZSB-F08 output not consumed.
