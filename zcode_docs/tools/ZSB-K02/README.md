# ZSB-K02 tool — test/helper reference -> callable evidence neighborhood (exact-identity join)

One navigation attachment per ZSB-J03 production reference (issue #579):
each test/helper reference site is linked to its ZSB-J01 callable evidence
neighborhood ONLY when the producer identity and the J01 canonical callable
key/position agree exactly on all seven fields (package_path, receiver,
name, kind, declaration file, declaration line, declaration column). The
ZSB-J03 test/helper topology and every reference site are preserved
verbatim; only a `callable_attachment` block is added per reference.
Navigation only — no coverage, adequacy, causality, behavior or quality
claim. Never a name-only, nearest-match or similarity join.

## Frozen inputs (sha256-pinned in `build.py`; any mismatch -> exit 1, no output)

| task | artifact | sha256 |
|---|---|---|
| ZSB-J03 | `zcode_docs/artifacts/ZSB-J03/test_reference_neighborhoods.json` | `7d05615367a39e1f106b6cf4e68b98a378ae2f6da6d3fd84633f39e5bb884858` |
| ZSB-J03 | `zcode_docs/artifacts/ZSB-J03/helper_reference_neighborhoods.json` | `32cdbc4aac6dfa4ad328eedf238ecb5a900c9c708a8e393104c7d68cef8a4e80` |
| ZSB-J01 | `zcode_docs/artifacts/ZSB-J01/callable_neighborhoods.json` | `8d0793948eca015e9473d17272cb013009ef4faaf8bf2e0ff1db810aea84d133` |

## Bases

- mailbox/input base `eb03d87ab816e15115adffad8e271519542c1aab` (this
  task's worktree HEAD; the three input blobs are read from the commit,
  and re-hashed on disk when HEAD == the mailbox);
- read-only frozen source base `64499dfa7abd49c73d9ecd6303c161071d4614cb`
  (declared by both producers' meta and re-declared from `go.mod`; used by
  `source-check.sh` and by the in-build package-identity re-derivation).

## Build-time gates (all hard stops: exit 1, nothing written)

1. provenance: git work tree, both commits present, pinned input blobs at
   the mailbox commit (and on disk when HEAD == mailbox), parse-time
   duplicate-object-key detection on all three inputs;
2. base agreement: both J03 files and J01 declare the frozen source base;
   module path re-derived from `go.mod` at the source base;
3. universe rebuild: the 422 ZSB-J01 spine keys are rebuilt from each
   record's canonical fields and compared (drift = stop), with
   `counts.neighborhoods_keyed` / `counts.by_kind` agreement; the J03 sides
   rebuild enclosure identities (unique, kind-rule re-derived, sorted per
   the frozen order), per-neighborhood `production_reference_count`,
   reference-site identities (unique per side AND across sides),
   `referenced_identifier == declaration name`, `*_test.go` scope, and the
   package identity of every referenced file re-derived from the frozen
   source package clause;
4. exact-identity join: attach only on the 7-field agreement above, with
   explicit componentwise identity proof; a J03 declaration sharing the
   4-field identity with a J01 callable but disagreeing on the position is
   a canonical-position conflict hard stop (never a silent non-join);
5. full accounting: attached + unmatched == reference totals per side and
   overall, no duplicate attach, no silent drop; unmatched reasons are
   exactly `non_callable_declaration_kind` (kind absent from the rebuilt
   J01 kind universe) and `no_callable_at_exact_identity`.

`--pin` exists ONLY so `gate-test.sh` can drive tampered copies past gate 1
to exercise the deeper gates; every real run pins.

## Join rule

attached iff `package_path|receiver|name|kind|declaration_file:line:column`
rebuilt from the J03 `production_declaration` IS a rebuilt ZSB-J01 spine
key (and the canonical record agrees componentwise). Everything else stays
unmatched with an explicit reason and evidence — nothing dropped, nothing
guessed, no name-only join, no coverage/adequacy claim.

## Scripts

- `run.sh [repo] [mailbox] [out-dir]` — clean gated build into
  `zcode_docs/artifacts/ZSB-K02/` + immediate `verify.py` re-check +
  sha256s;
- `verify.py` — independent re-verification of the committed artifacts:
  input pins from the mailbox blobs, J03-topology-verbatim proof, join
  rebuild equality, unmatched rebuild equality, summary equality and
  canonical-JSON byte determinism;
- `source-check.sh [repo] [artifacts]` — frozen-source position checks at
  `64499dfa…`: all distinct attached J01 callable declarations, all 3105
  reference sites, package clauses of every referenced test file;
- `gate-test.sh` — 19 negative cases; every one must exit 1 with no output
  written.

## Outputs (`zcode_docs/artifacts/ZSB-K02/`)

- `test_callable_neighborhoods.json` — 418 J03 test neighborhoods verbatim
  + per-reference callable attachment (1301 attached / 1547 unmatched
  blocks);
- `helper_callable_neighborhoods.json` — 145 J03 helper neighborhoods
  verbatim + per-reference callable attachment (50 attached / 207
  unmatched blocks);
- `unmatched.json` — 1754 references with reasons
  (1754 `non_callable_declaration_kind`, 0 `no_callable_at_exact_identity`);
- `summary.json` — input pins, universe rebuild facts, join accounting,
  neighborhood accounting, distributions.

Determinism: sorted keys, the frozen J03 array orders re-proven sorted,
identity-sorted unmatched list, indent 2, trailing newline; two fresh runs
are byte-identical.
