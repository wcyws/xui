# ZSB-G05 — Go callable runtime-facet navigation (join)

Attaches the accepted ZSB-E06 (context surface), ZSB-E07 (concurrency),
ZSB-E08 (time), ZSB-E09 (OS/process/filesystem calls) and ZSB-E10
(JSON-codec type flow) facet records to the exact ZSB-F13 callable
dossiers, producing one offline navigation bundle:

- `zcode_docs/artifacts/ZSB-G05/callable_facets.json` — every one of the
  422 F13 callables with its per-producer facet containers (verbatim
  producer records, producer classifications kept distinct).
- `zcode_docs/artifacts/ZSB-G05/non_callable_sites.json` — records whose
  producer-declared enclosing is not a callable (interface methods,
  struct-field/type sites, package-scope const/var sites), with astscan
  containment evidence.
- `zcode_docs/artifacts/ZSB-G05/unmatched.json` — explicit records that
  could not be joined (empty in the frozen run: 0 of 179).
- `zcode_docs/artifacts/ZSB-G05/summary.json` — counts plus the per-list
  reconciliation proof (attached + non-callable + unmatched == producer
  list length == producer-declared meta count).

## Frozen inputs (hash-pinned; verified at the mailbox base by `run.sh`)

| producer | artifact | sha256 |
|---|---|---|
| ZSB-F13 | `zcode_docs/artifacts/ZSB-F13/callables.json` | `0535cf9162864f3dec588219d395624fc8e7ae2ac051c073c18f38353d5c73e4` |
| ZSB-E06 | `zcode_docs/artifacts/ZSB-E06/context-surface.json` | `3c73eb8ce03b8ef71803ed2627bffe6f2f12485debc499c9e88d07ef7abef148` |
| ZSB-E07 | `zcode_docs/artifacts/ZSB-E07/concurrency_index.json` | `7c2b1d756e46b365c4e81d232b49ff913c3b62fc68338aa39f99a41498f22c83` |
| ZSB-E08 | `zcode_docs/artifacts/ZSB-E08/time-index.json` | `e1eea80a364f20cff9023ec65583bd0a49634edab13ab627917abe65307c856d` |
| ZSB-E09 | `zcode_docs/artifacts/ZSB-E09/calls.json` | `4ed06f87c8f9c8831a186f1d3f2588ae97088a41cb2b8980b209ff4d14badf13` |
| ZSB-E10 | `zcode_docs/artifacts/ZSB-E10/json_codec_type_flow.json` | `ef36e353b16fd8d1acff85186a1ceef70250392387330268acc7e91e6762c4d9` |

- Mailbox base / PR target: `ca797b86661a501ec52a2206d69280186d3ec42c`
- Frozen read-only source base: `64499dfa7abd49c73d9ecd6303c161071d4614cb`
- ZSB-F08 output is explicitly NOT consumed (unaccepted).

## Join model (exact identifiers only; no name-only or guessed joins)

The callable registry is the ZSB-F13 canonical key set
(`package_path:receiver:name:kind`, 422 keys). `astscan.go` (Go stdlib
`go/parser`, run offline over the frozen extracted scope) reproduces that
universe at the frozen source base and emits, for every top-level
declaration, the identifier position and the extent
`[Decl.Pos(), Decl.End()]` in `go/token` coordinates — the same coordinate
model every producer used. The join refuses to run unless astscan and F13
agree on all 422 positions in both directions.

1. **identity + declaration position** — E06 `signatures` (func/method):
   canonical identity must be an F13 key and the declared position must
   equal both the F13 declaration and the astscan name position.
2. **identity + containment** — E07 all lists, E08 func/method-enclosed,
   E09 `resolved_calls`, E10 func/method-enclosed: identity must be an F13
   key AND the site position must lie inside that exact callable's extent.
3. **containment only** — E06 `constructor_calls`/`cancel_functions`/
   `value_sites`, E09 `unresolved_candidates` (records that carry no
   callable identity): the site must be inside exactly one top-level
   callable extent (top-level declarations never overlap) whose key exists
   in the registry; the identity is derived from containment, never guessed.
4. **non-callable** — E06 `interface_method` signatures, E08/E10 type- or
   package-enclosed records: verified against astscan
   type/interface-method/value extents, recorded in
   `non_callable_sites.json` with distinct classifications.

Anything that fails its rule lands verbatim in `unmatched.json` with reason
and evidence — never a fallback join.

## Source-scope compatibility gate

Every producer declares source base `772d0bb…`, an ancestor of the frozen
base `64499df…` whose diff touches only `docs/**` (no production Go file).
`run.sh` verifies the extracted frozen scope against every producer's
declared digest before scanning:

- prod-only digest `400464d5f4995e2e46a75434d085d494750fe64db3116f50ad78fd1d15a016e8`
  (83 files) == the `prod_go_files_sha256` declared by E06/E07/E10;
- prod+go.mod+go.sum digest `053b0c1019f02ed6c62f1b008c0e1f01008d9a5b4235c45d136c1d2f0247e2a8`
  == the E09 `prod_go_files_sha256` and the E10 `inputs_sha256`;
- `go.mod`/`go.sum` hashes == the E07/E08/E10 pins.

## Usage

```sh
zcode_docs/tools/ZSB-G05/run.sh [<repo-root>] [<mailbox-commit>] [<out-dir>]
# defaults: repo-root = the repo containing this tool, mailbox = ca797b8…,
#           out-dir = zcode_docs/artifacts/ZSB-G05
```

Requirements: `git`, `python3` (stdlib only), `go` (stdlib only; the tool
module `zcode_docs/tools/ZSB-G05/go.mod` has no requirements and no
go.sum). All git reads come from the object store of the given repo — the
working tree is never trusted — and all scratch lives in one task-private
`mktemp -d` directory removed on EXIT. Works from a plain
`git clone --no-local` checkout (see `gate-test.sh` case 4).

Determinism: the output is a pure function of the pinned blobs; run twice
and `cmp`/`sha256sum` the four artifacts (proof in
`zcode_docs/receipts/ZSB-G05.md`).

## Negative proof

```sh
zcode_docs/tools/ZSB-G05/gate-test.sh [<repo-root>]
```

Proves on throwaway plain clones that the provenance gate refuses (nonzero
exit, zero output bytes): a tampered input committed at a wrong mailbox
commit, a missing input artifact, and a wrong mailbox commit whose input
blobs are byte-identical to the pins (the accepted base's own parent) —
plus a positive control run on the plain clone.

## Scope

Mechanical navigation facts only. This tool and its artifacts draw no
correctness, completion, coverage, ownership, contract, provider/consumer,
security, priority or currentness conclusion, and add no product
dependency.
