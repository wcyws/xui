# ZSB-F14 — Go type navigation bundle (join)

Pure mechanical join (python3 stdlib only, no Go compilation, no network) of
four accepted producer artifacts into one navigation bundle keyed by
canonical named type/interface identity:

| producer | facts joined |
|---|---|
| `ZSB-E02` (type dependency graph) | declaration nodes, XUI→XUI structural dependency edges (outgoing + incoming, with roles and reference sites), non-XUI type references, method signatures by receiver |
| `ZSB-E04` (struct fields/tags) | named-struct field records with verbatim tag literals and parsed tag entries |
| `ZSB-E05` (interface catalog) | explicit methods, embedded interface elements, expanded method sets |
| `ZSB-C02` (interface satisfaction) | value/pointer satisfaction pairs (required/provided method sets) |

The bundle is navigation data only. No ownership, contract, provider,
consumer, layering or architecture conclusion is drawn; nothing is inferred
that the producers did not already state.

## Identity and join rules

- Canonical key: `package_path + "." + name`. The key is valid only because
  each producer's joinable set is verified duplicate-free at that key inside
  the joiner (duplicate ⇒ hard stop). **No join is ever made by name alone**:
  every join additionally requires exact position agreement:
  - ZSB-E04 `kind=named` structs join ZSB-E02 struct nodes on
    `package_path` + `name` + `file` + `line` (the E04 StructType position is
    on the same line as the E02 TypeSpec name position);
  - ZSB-E05 interfaces join ZSB-E02 interface nodes on `package_path` +
    `name` + `declaration_file` + `declaration_line`;
  - ZSB-C02 sides join on `package` + `name` + `file` + `line` (type side
    against the ZSB-E02 named-type registry, interface side against ZSB-E02
    interface nodes or ZSB-E05 declarations); a kind disagreement between
    ZSB-C02 and ZSB-E02 is a hard stop.
- Dependency edges and non-XUI references attach to a key only when the
  producer's own node identity tuple (`package_path`, `receiver`, `name`,
  `kind`, `file`, `line`, `column`) equals the registry node's tuple exactly.
- Records that fail exact-identity verification are **never** joined by
  fallback: they are emitted verbatim under explicit `unmatched` sections
  with the failing evidence. Anonymous ZSB-E04 structs (no package-level
  name) and ZSB-E02 func/method signature nodes (not named types) are
  recorded under `classifications`, never keyed.

## Provenance gate (runs before any output byte; failure = exit 1, no output)

1. each of the ten frozen input files exists and its sha256 equals the
   frozen value; JSON inputs parse; TSV inputs match their frozen header,
   column count and row counts;
2. the repo is a git work tree and every input path's blob at `HEAD` hashes
   to the same frozen value (the inputs are the frozen mailbox-base
   content — this holds both before and after the ZSB-F14 commit because
   ZSB-F14 never touches those paths);
3. every producer artifact is internally consistent (declared counts
   reconcile with its records, TSV vs JSON views reconcile);
4. the four producers are input-compatible: identical `module_path` and
   `go_directive`; identical values for every equally scoped hash/count
   field declared by more than one producer (`prod_go_files_sha256` /
   `prod_go_file_count` across the production-scoped group, `go_mod_sha256`
   / `go_sum_sha256`); the production-scope group also agrees on its
   `packages` list. Producers declare their own frozen source bases; those
   are recorded per producer, and the identical production input hash proves
   the production-scoped artifacts analyzed byte-identical input.

Stop conditions: any gate failure, a duplicate canonical key inside a
producer's joinable set, an ambiguous join, or an identity/kind disagreement
between joined producers ⇒ exit 1, no output.

## Determinism

Output depends only on the frozen input bytes: JSON with sorted keys,
explicit stable sort rules for every array, producer declaration order
preserved only where the producer declares source order as a fact (ZSB-E04
fields, ZSB-E05 method lists). No timestamps, no host paths, no environment
data, no runtime versions. Two runs produce byte-identical files.

## Files

- `join.py` — the gated deterministic joiner (`--repo`, `--out-dir`).
- `run.sh` — reproducer wrapper; prints output sha256s.
- `gate-test.sh` — proves the gate refuses tampered-on-disk, committed-tampered
  and missing inputs (exit 1, no output).
- `../../artifacts/ZSB-F14/types.json` — the bundle: `meta`, `counts`,
  `types` (one dossier per canonical key), `unmatched`, `classifications`.
- `../../artifacts/ZSB-F14/summary.json` — `meta` + `counts` (provenance and
  reconciliation summary).

Every fact container inside a dossier carries its producer artifact path,
the frozen sha256 of that artifact and the producer's declared frozen source
base commit.
