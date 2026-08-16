# ZSB-K03 receipt — Go test reference to type evidence neighborhood (issue #580)

- **Issue:** wcyws/xui #580 (task ZSB-K03, batch control #577, batch K)
- **Task ID:** `ZSB-K03`
- **Role:** Zcode sidecar Task Worker (one issue only; no labels touched, no PR opened/merged, nothing pushed, no `gh` mutations)
- **Branch:** `zcode/ZSB-K03-test-type-neighborhood` (worktree `/work/zcode-wt/K03`)
- **Mailbox/input base (worktree HEAD / PR target `zcode/docs-mirror`):** `eb03d87ab816e15115adffad8e271519542c1aab`
- **Read-only frozen SOURCE base (analyzed):** `64499dfa7abd49c73d9ecd6303c161071d4614cb`
- **blocked_by:** none; dependencies: accepted ZSB-J02 and ZSB-J03 artifacts (present and hash-frozen at the mailbox base; nothing else consumed)

## Value

One disposable offline navigation bundle attaching the accepted ZSB-J02
named-type evidence records to exactly those ZSB-J03 test/helper production
references that cite them by exact declaration identity, preserving every
test/helper enclosure and reference site verbatim and keeping every
callable/constant/non-type reference explicit as unmatched. Navigation
facts only — no coverage, adequacy, causality, behavior, quality,
type-relatedness or completeness claim; no inferred type relation.

## Frozen inputs (pins verified on disk AND as mailbox-commit blobs)

| producer | artifact | sha256 (verified) |
|---|---|---|
| ZSB-J03 | `zcode_docs/artifacts/ZSB-J03/test_reference_neighborhoods.json` | `7d05615367a39e1f106b6cf4e68b98a378ae2f6da6d3fd84633f39e5bb884858` |
| ZSB-J03 | `zcode_docs/artifacts/ZSB-J03/helper_reference_neighborhoods.json` | `32cdbc4aac6dfa4ad328eedf238ecb5a900c9c708a8e393104c7d68cef8a4e80` |
| ZSB-J02 | `zcode_docs/artifacts/ZSB-J02/type_neighborhoods.json` | `7ff1c7744eb362d4ce8293197a79267b5c5beeba7c9a9da1a266d792fddfd847` |

Cross-base facts (**recomputed by the tool, not trusted**): both producers
declare source base `64499df…`; the earlier producer base
`772d0bb93401e62d52b9eaa272c89b810f413de6` (E02/E03/E11) is an ancestor of
the frozen source base; the intervening diff touches only 3 `docs/*.md`
files (`docs/core/STATUS.md`, `docs/user/SUPERVISOR_REMINDER.md`,
`docs/user/USER_DIALOGUE.md`); `go.mod` at `64499df` declares module
`github.com/wcyws/xui`.

## Join rule (exact identity only; never name-only, never similarity)

A ZSB-J03 production reference joins a ZSB-J02 type record iff (a) the J03
`production_declaration` kind is `type` with an empty receiver; (b) its
`(package_path, name, declaration file:line:column)` equals exactly ONE
ZSB-J02 neighborhood canonical identity; (c) that record's kind is in the
J02 producer-recorded named-type kind set (`alias, basic, interface,
signature, struct, map, slice, array, pointer, chan`). Callable
(`func`/`method`), constant (`const`) and non-type value (`var`)
references never join a type record and stay explicit in `unmatched.json`
with reasons. A `type` reference matching a J02 non-type record at the same
position is a producer identity disagreement (hard stop). A `type`
reference with no exact J02 counterpart stays explicit unmatched (0
occurrences in the frozen data). Test/helper enclosures and all reference
sites are preserved verbatim from ZSB-J03.

## Outputs (allowlist only; python3 stdlib; deterministic)

Tools: `zcode_docs/tools/ZSB-K03/{build.py, run.sh, gate-test.sh,
verify.py, source-check.sh, README.md}` (build.py sha256
`2189c458d607a23266de7b32921aea1e0da0a0d29b0666ed268cac8d95043f8b`).

| artifact | bytes | sha-256 |
|---|---|---|
| `zcode_docs/artifacts/ZSB-K03/test_type_neighborhoods.json` | 3089455 | `7f7c9b4ffdcca544c61bf8723d321bd71ffc2109bf16780ec97a67c56e0a549b` |
| `zcode_docs/artifacts/ZSB-K03/helper_type_neighborhoods.json` | 980617 | `fc74e3a8975d873d0f4f8a8007bcef6591fa68e187ddcbd4c606c64b7a045799` |
| `zcode_docs/artifacts/ZSB-K03/unmatched.json` | 3680077 | `2408254d827bb51fb0b80b63e4bf0ba743d656c1055638a7985e48b33c0a78ca` |
| `zcode_docs/artifacts/ZSB-K03/summary.json` | 6246 | `0c2840ccb20c1b66f4aeb2cfe55d1aa9aa28f57dd8863ec9853686120d7ec956` |

Exact accounting (partition of the 3105 ZSB-J03 references):
- test side: 2848 = 846 joined type references + 2002 unmatched
  (1301 callable, 641 constant, 60 value) across 418 enclosures
  (276 with joined type references, 142 without);
- helper side: 257 = 140 joined + 117 unmatched (50 callable, 66 constant,
  1 value) across 145 enclosures (72 with, 73 without);
- both sides: 986 joined + 2119 unmatched = 3105; reference site identities
  unique (3105 distinct sites), no duplicate attach;
- ZSB-J02 universe: 836 spine keys all rebuilt byte-exactly, 163 named-type
  records (162 E02-attached, 1 `no_e02_node`), 93 referenced by at least
  one side (77 struct, 7 interface, 6 basic, 2 alias, 1 signature), 70 not
  referenced (a property of the frozen reference set, never a completeness
  claim).

## Gates run (every one passed; any failure exits 1 with no output written)

Build-time (`zcode_docs/tools/ZSB-K03/build.py`, all before any output
byte): pinned sha256 of all 3 inputs as mailbox blobs (and on disk at the
mailbox HEAD) + parse-time duplicate-JSON-key detection; meta/base
compatibility recomputed (source bases, module path, ancestor relation,
docs-only intervening diff); ZSB-J02 key universe rebuilt from each
record's own canonical block (836/836) with counts-block agreement;
ZSB-J03 enclosure universes rebuilt (418 + 145, unique identities, stable
order, per-enclosure reference counts) and both reference universes
rebuilt (2848 + 257, globally unique site identities, kind vocabulary
gate); exact-identity join with ambiguity/disagreement hard stops; full
accounting (joined + unmatched == totals per side and overall); exhaustive
frozen-source checks at `64499df` (163 named-type declarations, 563
enclosures, 986 joined reference sites; name-token + `type`/`func`
context, comments/strings/rune literals masked).

Negative gates (`gate-test.sh`, 15/15 PASS, each exit 1, no output,
distinctive message): not-git; wrong mailbox (blob missing); input digest
mismatch; dirty worktree at the mailbox HEAD; duplicate JSON object key;
silent drop (per-enclosure count drift); duplicated reference record
(duplicate site identity); neighborhood list order drift;
`neighborhood_count` drift; receiver on a `type` reference;
J03/J02 identity disagreement (type reference at a J02 func position);
ambiguous J02 named-type identity (second record, counts kept consistent);
J02 canonical key not rebuilding to its dict key; J02 counts block drift;
J02 named-type declaration moved to a bogus position (caught only by the
frozen-source position gate).

Independent verification (`verify.py`, 21/21 PASS): serialization
convention byte-check on all four artifacts; meta/pin agreement; enclosure
verbatim preservation (deep-equal); joined lists == independent set-algebra
rebuild with verbatim record equality and J02 key/canonical/status
agreement; unmatched set == independent rebuild with reasons; summary
counts == independent rebuild.

Frozen-source checks (`source-check.sh` at `64499dfa`, via `git show`):
163 named-type declarations + 563 enclosures + 986 joined reference sites
verified across 123 files, 0 failures.

Determinism: two isolated fresh builds (`/tmp/zsb-k03-iso1`,
`/tmp/zsb-k03-iso2`) are byte-identical to each other and to the committed
artifacts (`cmp` per file, all four).

## Stop conditions

None triggered: no base/hash/scope mismatch, no duplicate key, no
ambiguous or disagreeing identity, no unaccounted record, no required-but-
inferred relation. Navigation only — no coverage, reachability,
type-relatedness, ownership or architecture conclusion is made by this
task.

## Remains

None for this task. (Out-of-scope observation, not a defect: 70 of the 163
ZSB-J02 named-type records are cited by no ZSB-J03 test/helper reference;
recorded in summary.json as a property of the frozen reference set.)
