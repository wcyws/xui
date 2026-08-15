# ZSB-F02 receipt — Function evidence cross-index

- **Issue:** <https://github.com/wcyws/xui/issues/475> · **Task:** `ZSB-F02`
- **Read-only source base:** `147231777d3e84e2519df8f27f4166bd506cc8be`
- **Mailbox base / frozen input pin:** `3ec596f13d83687e4157691b767dabb9d5fd3dee`
- **Inputs:** 31 files from ZSB-A01/A02/A03/A07/B08/B33/B34 (paths + SHA-256 in
  `tools/ZSB-F02/inputs.json` and in `functions.json` / `summary.json` `inputs`)

## Approach
Pure join, single runtime (python3 stdlib only), no product dependencies. Each of
the 541 canonical Function IDs (ZSB-A01 `function_id`, shape `^[A-Z][0-9]{2}-F[0-9]{2}$`)
gets a dossier with arms: `base` (A01 row, verbatim), `ownership` (A03
`module_to_pm[module]` + `pm_to_modules`), `callees`/`callers` (A02 neighbour
lists), `cross_pm_edges_as_caller` (A02 edges, attached to the caller only),
`mentions` (A07 file/line/origin), `commit_evidence` (B08 commits whose frozen
subject contains the ID), `github_refs` (B33 refs whose source basename contains
the ID) and `worker_manifest` (B34 manifest entries listing the ID). Missing
arms stay EMPTY ARRAYS; every fact keeps its producer artifact path
(`producer_artifact` per fact; SHA-256 + producer source base once per arm in
`arm_provenance`). No done/readiness inference anywhere.

## Key mapping (mechanical only)
| Producer | Key | Mapping to canonical ID |
|---|---|---|
| ZSB-A01 | `function_id` | verbatim |
| ZSB-A02 | `function`, `caller_function`, `callee_function` | verbatim |
| ZSB-A03 | `module` from each A01 base record | `module_to_pm[module]`; `pm_to_modules[mapped PM]` |
| ZSB-A07 | `function_id` | verbatim |
| ZSB-B08 | FID tokens in commit subjects | `(?<![A-Za-z0-9])([A-Za-z])([0-9]+)-[Ff]([0-9]+)(?![A-Za-z0-9])` upper-cased (same rule as accepted ZSB-B34) |
| ZSB-B33 | FID tokens in ref source basenames | same regex on the basename; underscore `C01_F06` variants NOT rewritten (beyond mechanical normalisation) and stay unjoined |
| ZSB-B34 | `by_function` keys / `manifest.function_ids` | verbatim |

## Unresolved rules
- `foreign_key_unresolved` — an FID-shaped or module key that is not one of the 541
  canonical IDs (recorded with its producer record). Count: 0.
- `no_function_id_key` — a record with no joinable key at all (B08 commits with no
  FID token in the subject; B33 refs from `pm/*/README.md` and `core/REVIEW_*`
  underscore-named files). Count: 171.

## Counts
- canonical Function IDs: 541 (duplicates: 0)
- arm population: {"callees": 333, "callers": 332, "commit_evidence": 45, "cross_pm_edges_as_caller": 173, "github_refs": 39, "mentions": 541, "ownership": 541, "worker_manifest": 89}
- empty-evidence dossiers (no B08/B33/B34 arm): 452
- unresolved: {"no_function_id_key": 171} across {"ZSB-B08": {"no_function_id_key": 77}, "ZSB-B33": {"no_function_id_key": 94}}
- reconciliation per input: see `summary.json` (`joined_records + unresolved_records == records`
  holds for every record-list input; map inputs are reconciled at key level)

## Provenance gate
All 31 declared inputs are verified (existence + SHA-256 against the pins taken at
mailbox base `3ec596f13d83687e4157691b767dabb9d5fd3dee` + JSON parse) BEFORE any output byte is written;
mismatch/missing/malformed exits nonzero with no output (proved by the tamper and
missing-file self-tests in `run.sh`).

## Artifacts
| functions.json | `32087d8b98782357705f76a8ba91a8939a30f33f47a7f301a7e39bf09d87567a` |
| functions.tsv | `d65c2faed85224638e6180231aefe4a75d42354435a7d65c9a359dbc8730f303` |
| summary.json | `01a498fc6cc50bffa589f9d372b60fdb8c27d48aea3c5fc6f66882a391a52c99` |

## Minimum proof (re-run)
```
cd zcode_docs/tools/ZSB-F02 && ./run.sh          # gate self-tests + two byte-identical runs
git diff --name-only <mailbox-base>..HEAD        # allowlist: only ZSB-F02 paths
git diff --check                                 # no trailing tabs / ragged TSV rows
```
- Exactly 541 unique canonical keys (asserted; A07 key set equality also asserted).
- Every foreign key resolves or is listed under `unresolved` with provenance.
- Per-input record reconciliation asserted in-tool (identity violations fail the build).
- Representative source-checks: `C00-F05` (cross-PM caller), `C02-F01`/`C00-F04`
  (multi-key B08/B33 evidence), one empty-evidence ID from
  `summary.json.empty_evidence_dossier_ids` (all A02/A07 arms preserved verbatim).
