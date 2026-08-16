# ZSB-J03 tools — Go test topology to production-reference navigation

Issue wcyws/xui #568. Deterministic pure-stdlib join (python3 only; no Go
toolchain, no network) connecting every ZSB-E03 production-symbol test
reference site to its producer-recorded top-level test/helper enclosure,
preserving ZSB-H06 test/helper lifecycle facts and ZSB-E11 nested Run/Fuzz
topology verbatim. Navigation facts only — no coverage, adequacy,
causality, behavior, quality or completeness claim.

## Files

| file | role |
|---|---|
| `build.py` | the deterministic build; every gate runs BEFORE any output byte is written; on failure exit 1, no output |
| `run.sh` | regenerates the committed artifacts from the frozen mailbox blobs |
| `gate-test.sh` | 14 negative cases proving the provenance and structural gates fire (exit 1, no output, distinctive message) |

## Frozen pins

| pin | value |
|---|---|
| mailbox base | `f1bb635d31e3da06173821511014686e59c4bbea` |
| frozen source base | `64499dfa7abd49c73d9ecd6303c161071d4614cb` |
| earlier producer base (E03/E11) | `772d0bb93401e62d52b9eaa272c89b810f413de6` |
| `ZSB-E03/test_references.json` | `efd12c6f707cba14b8fb03e085e4a3c1f4dc95b5640057c58ae70edc085b615b` |
| `ZSB-E11/test_topology.json` | `63f2e7819d46445ea75f584086dc77a56a0adb200e16b749deb759cdea003c59` |
| `ZSB-H06/tests.json` | `3632805073da9f55fb4b69f98f278964209d2940cfa184b3aeb223b7b868df37` |
| `ZSB-H06/helpers.json` | `b5b2b29b6af5317fac76570436333ac14b4198e9f71e6987163db86ae744e798` |

## Join rule (exact identity only)

A ZSB-E03 reference joins an enclosure iff ALL of:

1. **exact repo path** — the reference file is one of the 70 frozen
   `*_test.go` files, byte-identical at the producer base `772d0bb9…` and
   the frozen source base `64499df…` (recomputed: ancestor relation,
   docs-only intervening diff, scoped hash `relpath\n<file-sha256>\n` equal
   to the E03/E11 meta hashes, all 70 E11 per-file hashes equal);
2. **test package identity** — re-derived from the file's package clause at
   `64499df` (module path + directory [+ `_test`]) and equal to the
   reference's `test_package`/`test_kind` and the enclosure record's
   package identity;
3. **enclosing function name/kind** — the producer-recorded
   `enclosing_function`/`enclosing_function_kind` equal the name and
   prefix-kind of the unique top-level declaration whose extent contains
   the reference position;
4. **unique declaration identity proven from the frozen source** — the
   enclosure is resolved by byte-exact extent containment (comments,
   strings, raw strings and rune literals masked; extents never overlap),
   and its declared-name token position equals the enclosure record's
   recorded position. Same-name methods in one file (e.g. two `Get` funcs
   on different receivers) are disambiguated ONLY by this source identity.

Name-only, package-only, similarity and lexical-proximity joins are never
performed. References are NEVER attributed to subtests: ZSB-E03 records
only the top-level enclosure and no producer records a per-reference
subtest chain, so none is invented; nested `t.Run`/`b.Run`/`f.Fuzz` facts
remain verbatim navigation children of their top-level entrypoint
enclosure.

## Outputs

| artifact | content |
|---|---|
| `test_reference_neighborhoods.json` | 418 entrypoint neighborhoods (E11 == H06 identity, proven equal): joined production references + verbatim E11 run/fuzz children + verbatim H06 lifecycle facts |
| `helper_reference_neighborhoods.json` | 145 ZSB-H06 helper neighborhoods: joined production references + verbatim H06 helper lifecycle facts |
| `unmatched.json` | 154 references with no producer-recorded enclosure (30 `package_top_level_enclosure`, 124 `helper_enclosure_not_producer_recorded`), each with explicit reason and source-proven evidence; nothing dropped, nothing guessed |
| `summary.json` | base compatibility, source rebuild anchors (769/351/418), exhaustive position-check counts, shared-topology agreement, exact join accounting, distributions |

Accounting (exact partition of the 3259 E03 references):
2848 entrypoint-enclosed + 257 helper-enclosed + 154 unmatched; every E11
entrypoint (418), E11 run/fuzz site (132), E11 non-testing call (1,
accounted, never a child), H06 test record (418) and H06 helper record
(145) is accounted exactly once.

## Usage

```
./run.sh                                   # regenerate the committed artifacts
./gate-test.sh                             # 14 negative cases, all must PASS
python3 build.py --repo <repo> --mailbox <commit> --out-dir <dir>
```

`--pin path=sha256` overrides exist for the negative harness ONLY and are
never used for real output.
