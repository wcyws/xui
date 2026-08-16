# ZSB-K03 tools — Go test reference to type evidence neighborhood

Issue wcyws/xui #580 (task ZSB-K03, batch control #577). Deterministic
pure-stdlib join (python3 only; no Go toolchain, no network) attaching the
accepted ZSB-J02 named-type evidence records to the ZSB-J03 test/helper
production references that cite them. Navigation facts only — no coverage,
adequacy, causality, behavior, quality, type-relatedness or completeness
claim; no inferred type relation is ever produced.

## Files

| file | role |
|---|---|
| `build.py` | the deterministic build; every gate runs BEFORE any output byte is written; on failure exit 1, no output |
| `run.sh` | regenerates the committed artifacts from the frozen mailbox blobs |
| `gate-test.sh` | 15 negative cases proving the provenance and structural gates fire (exit 1, no output, distinctive message) |
| `verify.py` | independent re-verification of the committed artifacts (input rebuild, join re-derivation, verbatim preservation, accounting) |
| `source-check.sh` | re-proves every joined type declaration position, enclosure position and joined reference site against the frozen source blobs |

## Frozen pins

| pin | value |
|---|---|
| mailbox base | `eb03d87ab816e15115adffad8e271519542c1aab` |
| frozen source base | `64499dfa7abd49c73d9ecd6303c161071d4614cb` |
| earlier producer base (E02/E03/E11) | `772d0bb93401e62d52b9eaa272c89b810f413de6` |
| `ZSB-J03/test_reference_neighborhoods.json` | `7d05615367a39e1f106b6cf4e68b98a378ae2f6da6d3fd84633f39e5bb884858` |
| `ZSB-J03/helper_reference_neighborhoods.json` | `32cdbc4aac6dfa4ad328eedf238ecb5a900c9c708a8e393104c7d68cef8a4e80` |
| `ZSB-J02/type_neighborhoods.json` | `7ff1c7744eb362d4ce8293197a79267b5c5beeba7c9a9da1a266d792fddfd847` |

## Join rule (exact identity only)

A ZSB-J03 production reference joins a ZSB-J02 type record iff:

1. the J03 `production_declaration` kind is `type` with an empty receiver
   (a Go named type has no receiver);
2. the referenced declaration identity — `(package_path, name,
   declaration file:line:column)` — equals **exactly one** ZSB-J02
   neighborhood canonical identity;
3. that J02 record's own kind is in the J02 producer-recorded named-type
   kind set (`alias, basic, interface, signature, struct, map, slice,
   array, pointer, chan`).

Callable references (kind `func`/`method`), constant references (kind
`const`) and non-type value references (kind `var`) NEVER join a type
record: each stays explicit in `unmatched.json` with its reason. A `type`
reference whose exact identity matches a J02 **non-type** record is a
producer identity disagreement (hard stop, exit 1). A `type` reference
with no J02 record at the exact identity stays explicit unmatched
(`type_reference_without_exact_j02_type_record`; 0 occurrences in the
frozen data), never name-joined.

Test/helper enclosures (entrypoint/helper identity, package identity,
enclosure identity proof, ZSB-E11 run/fuzz children, ZSB-H06 lifecycle and
helper facts) and every reference site are preserved verbatim from ZSB-J03.

## Outputs

| artifact | content |
|---|---|
| `test_type_neighborhoods.json` | 418 test enclosures preserved verbatim; the 846 declared-type references joined to ZSB-J02 type records, each carrying the joined record key, canonical block and e02_join status |
| `helper_type_neighborhoods.json` | 145 helper enclosures preserved verbatim; the 140 joined declared-type references |
| `unmatched.json` | 2119 non-joined references (1351 callable, 707 constant, 61 value), each with an explicit reason and producer-verbatim evidence; nothing dropped, nothing guessed |
| `summary.json` | base compatibility, input rebuild anchors, exhaustive frozen-source check counts, exact join accounting per side, ZSB-J02 type-record universe facts |

Accounting (exact partition of the 3105 ZSB-J03 references):
2848 test = 846 joined + 2002 unmatched; 257 helper = 140 joined + 117
unmatched; 93 of the 163 ZSB-J02 named-type records are referenced by at
least one side (referenced/unreferenced is a property of the frozen
reference set, never a completeness claim).

## Usage

```
./run.sh                                   # regenerate the committed artifacts
./gate-test.sh                             # 15 negative cases, all must PASS
python3 verify.py --repo . --mailbox eb03d87ab816e15115adffad8e271519542c1aab \
        --artifacts ../../artifacts/ZSB-K03
./source-check.sh                          # frozen-source position re-proof
```

## Gates (each exits 1 and writes no output on failure)

provenance: not a git work tree; mailbox commit missing; input blob missing
at the mailbox; input sha256 drift vs the frozen pins; working-tree input
drift when HEAD is the mailbox; duplicate JSON object key at parse time.

structural: ZSB-J03 `neighborhood_count` drift; per-enclosure
`production_reference_count` drift (silent drop); duplicate reference site
identity (duplicate attach); neighborhood list order drift; declaration
kind outside the recorded vocabulary; a `type` reference carrying a
receiver; ZSB-J03/ZSB-J02 identity disagreement (a `type` reference whose
exact position is a J02 non-type record); ambiguous J02 named-type
identity; ZSB-J02 canonical key not rebuilding to its dict key; ZSB-J02
counts block drift vs the rebuild; named-type declaration position check
against the frozen source blobs.

source checks (exhaustive, in-build): every ZSB-J02 named-type declaration
(163), every preserved enclosure (563) and every joined reference site
(986) re-proven at the `64499df` blobs (name token at the recorded
position, `type`/`func` context; comments/strings/rune literals masked).
