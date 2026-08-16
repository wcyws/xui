# ZSB-J01 receipt — Go callable call/test/facet neighborhoods (issue #566)

- Task ID: `ZSB-J01`
- Branch: `zcode/ZSB-J01-callable-neighborhood` (worktree `/work/zsb-j01`)
- Mailbox/input base: `f1bb635d31e3da06173821511014686e59c4bbea` (verified = worktree HEAD)
- Read-only source base (context only, never modified): `64499dfa7abd49c73d9ecd6303c161071d4614cb`
- Earlier producer base used by ZSB-E01/ZSB-E03: `772d0bb93401e62d52b9eaa272c89b810f413de6`
  — RECOMPUTED (not trusted): `git merge-base --is-ancestor` passes; the
  intervening diff touches only `docs/core/STATUS.md`,
  `docs/user/SUPERVISOR_REMINDER.md`, `docs/user/USER_DIALOGUE.md`; 0 `.go`
  files and 0 non-docs files differ between the two bases, so the producer
  scans read byte-identical production source (re-run via
  `zcode_docs/tools/ZSB-J01/scope-check.sh`).
- Output contract: deterministic `callable_neighborhoods.json`, `unmatched.json`,
  `summary.json`; the ZSB-I01 canonical key
  `package_path|receiver|name|kind|file:line:column` is the spine; joins only on
  exact agreement of package path, receiver, name, kind and declaration
  position; producer records preserved verbatim; synthetic package-init callers
  and non-callable sites stay separate; unresolved calls remain unresolved;
  navigation only.

## Inputs (sha256 verified against issue #566 before any use)

| input | sha256 | status |
| --- | --- | --- |
| `zcode_docs/artifacts/ZSB-I01/callable_dossiers.json` | `d26aae3a1c60c3bf871e0749208eac5307287c3fea443c0e225eb0879ff2088c` | verified, pinned in build.py |
| `zcode_docs/artifacts/ZSB-E01/caller_to_callee.json` | `85c614f0c1100d2de5f2f9c4cd370494aaac419c87b0c52f5b834d9ac9c88cad` | verified, pinned in build.py |
| `zcode_docs/artifacts/ZSB-E01/callee_to_caller.json` | `c474a68be37700708844eee9b288f64c02fc62976b15a20d36bac5b7547feb49` | verified, pinned in build.py |
| `zcode_docs/artifacts/ZSB-E01/unresolved_dynamic.json` | `0616b555116b0cb5fb2d87f8c0cccb6302c2ff88e86a71c28c4d7792d210a5a5` | verified, pinned in build.py |
| `zcode_docs/artifacts/ZSB-E03/test_references.json` | `efd12c6f707cba14b8fb03e085e4a3c1f4dc95b5640057c58ae70edc085b615b` | verified, pinned in build.py |
| `zcode_docs/artifacts/ZSB-G05/callable_facets.json` | `a9637b0edd24ad4701425576d36f15392ac1e936f2326bfe43bee20d2c00405d` | verified, pinned in build.py |
| `zcode_docs/artifacts/ZSB-G05/non_callable_sites.json` | `7ff658f76458ce37c3be0a5c167940d3622178e5da9169198f0ded9543ae6bf2` | verified, pinned in build.py |

## Gates run (every one passed; any failure exits 1 with no output)

Build-time (`zcode_docs/tools/ZSB-J01/build.py`):

1. pinned sha256 of all 7 inputs + parse-time duplicate-object-key detection;
2. every callable key rebuilt from its record fields: 422 ZSB-I01 spine keys,
   422 ZSB-G05 record keys; ZSB-I01 counts (by_kind, dossiers_keyed,
   attachments) and per-dossier attachment bookkeeping independently
   recomputed and compared;
3. ZSB-E01 structural gates: unique identities/edges/sites, edge kind vs
   callee kind (function/generic_instantiation vs method), call-site file vs
   caller declaration file, `outgoing_count`/`incoming_count`/`site_count`
   recomputed (they are site totals), synthetic `<package-init>` form (kind
   `init`, file `""`, line 0, column 0), unresolved categories and item
   uniqueness, `unresolved_count` recomputed;
4. forward/reverse inversion PROVED: identical 676-edge key sets, identical
   site lists per edge, identical caller and callee identity sets, identical
   984-site totals both directions;
5. canonical-position conflict scan (same package/receiver/name/kind with a
   different declaration position = hard stop): 0 conflicts across E01
   endpoints/unresolved callers, E03 func/method declarations, G05 callables;
6. exact-once accounting: E01 forward caller records 237 attached + 2 init
   separate = 239; forward edges 674 attached + 2 init separate = 676 =
   reverse edges all attached; forward sites 974 + 10 = 984 = reverse sites;
   reverse callee records 307 attached + 0 unmatched; unresolved items
   1030 attached + 7 init separate = 1037; E03 declarations 422 attached +
   413 non-callable = 835 and references 1371 + 1888 = 3259; G05 callables
   422 attached + 0 unmatched, facet records 148 attached exactly once,
   non-callable sites 31 separate; neighborhoods 422 = I01 universe.

Negative gates (`gate-test.sh`, all exit 1 with no output written): missing
input; hash drift; I01 key drift; E03 canonical-position conflict;
forward/reverse site-list disagreement (self-consistent tamper); E03
unaccounted reference count; duplicate canonical key in raw JSON bytes; E01
`unresolved_count` drift — 8 PASS, 0 FAIL.

Frozen-source checks (`source-check.sh` at `64499dfa`, via
`git cat-file blob`): 5789 position checks, 0 failures — 422 I01 callable
declarations, 984 E01 static call sites, 1033 E01 unresolved sites
(4 verbatim-only: producer-truncated `fun_text`), 3259 E03 test reference
sites, 91 positioned G05 facet records (57 facet records carry no position or
no name token and are preserved verbatim only).

Scope check (`scope-check.sh`): ancestry + docs-only intervening diff + 0
non-docs differing files + declared producer source bases (E01/E03 →
`772d0bb9`, I01/G05 → `64499dfa`) + `go.mod` module path agreement — all OK.

Determinism: two isolated fresh builds (`/tmp/zsb-j01-iso1`, `/tmp/zsb-j01-iso2`)
are byte-identical to each other (cmp) and to the committed artifacts
(`cmp` per file).

## Committed artifacts

| file | bytes | sha256 |
| --- | --- | --- |
| `zcode_docs/artifacts/ZSB-J01/callable_neighborhoods.json` | 6004952 | `8d0793948eca015e9473d17272cb013009ef4faaf8bf2e0ff1db810aea84d133` |
| `zcode_docs/artifacts/ZSB-J01/unmatched.json` | 1222059 | `aaf73b1043cacffa7ac8f0b08f5dc7e883c7fb677b31045f02b0b2067b248aeb` |
| `zcode_docs/artifacts/ZSB-J01/summary.json` | 16129 | `1906c51e3d31d4f30acef66067dc4a3b8d3486fb24ca4a06d095ae1651651613` |

Tools: `zcode_docs/tools/ZSB-J01/{build.py,run.sh,scope-check.sh,source-check.sh,gate-test.sh,README.md}`
(Python 3 stdlib only; no timestamps, host paths or environment data).

## Stop conditions

None triggered: no base/hash/scope mismatch, no duplicate key, no
canonical-position conflict, no forward/reverse disagreement, no unaccounted
record, no required-but-inferred relationship. Navigation only — no
reachability, coverage, correctness, ownership or architecture conclusion is
made by this task.
