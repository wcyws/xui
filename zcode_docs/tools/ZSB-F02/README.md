# ZSB-F02 — Function evidence cross-index (pure join)

One-hop factual dossier for each of the 541 canonical Function IDs defined by
the accepted ZSB-A01 inventory, joining only accepted producer artifacts:

| Arm | Producer | Join key (mechanical) |
|---|---|---|
| `base` | ZSB-A01 `function_inventory.json` | `function_id`, verbatim |
| `ownership` | ZSB-A03 `module_to_pm.json` + `pm_to_modules.json` | `module` from the A01 base record |
| `callees` | ZSB-A02 `caller_to_callee.json` | `function`, verbatim |
| `callers` | ZSB-A02 `callee_to_caller.json` | `function`, verbatim |
| `cross_pm_edges_as_caller` | ZSB-A02 `cross_pm_edges.json` | `caller_function`; one edge → one dossier (the caller's) |
| `mentions` | ZSB-A07 `reverse_index.json` | `function_id`, verbatim |
| `commit_evidence` | ZSB-B08 `commit_pr_map.json` | FID-shaped tokens in the frozen commit subject |
| `github_refs` | ZSB-B33 `refs.json` | FID-shaped tokens in the ref source basename |
| `worker_manifest` | ZSB-B34 `manifest.json` (+ `by_function.json` key check) | `function_ids`, verbatim |

Token rule (identical to the accepted ZSB-B34 producer):
`(?<![A-Za-z0-9])([A-Za-z])([0-9]+)-[Ff]([0-9]+)(?![A-Za-z0-9])`, normalised
upper-case. Underscore variants (`C01_F06` in `core/REVIEW_*` names) are **not**
rewritten — separator rewriting exceeds mechanical normalisation — so those
records stay under `unresolved` with `reason: no_function_id_key`.

Rules: missing arms are EMPTY ARRAYS; nothing is synthesised; foreign keys that
do not resolve (and records with no key at all) are listed under `unresolved`
with source provenance; every input record appears in exactly one dossier arm
or under `unresolved` (multi-key records count once per key as join edges);
lifecycle/done/readiness is never inferred.

Determinism: no timestamps, no host paths, no environment ordering; JSON is
`indent=2, sort_keys=True` UTF-8 with trailing newline; `functions.tsv` is a
fixed 16-column projection with no ragged rows and no trailing tabs.

Provenance gate: `inputs.json` pins the SHA-256 of all 31 consumed input files
as they exist at the frozen mailbox base `3ec596f…`; `join.py` verifies
existence + hash + parse for every one of them BEFORE writing any output byte
(mismatch/missing/malformed → nonzero exit, no output).

## Files
- `join.py` — the pure join (python3 stdlib only, single runtime).
- `inputs.json` — pinned task constants + input hashes (frozen).
- `run.sh` — gate self-tests (tamper / truncated input), two-run byte-identity
  proof, install into `zcode_docs/artifacts/ZSB-F02/` and the receipt.

## Run
```bash
./run.sh
```
