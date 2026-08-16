# ZSB-I04 tools — repository-path evidence dossier

One offline, exact-path navigation join over the three accepted producer
bundles (issue wcyws/xui#556):

- `zcode_docs/artifacts/ZSB-G08/docs_navigation.json` — accepted
  documentation/Function evidence
- `zcode_docs/artifacts/ZSB-H10/declarations_provenance.json` — Go
  declaration provenance
- `zcode_docs/artifacts/ZSB-H11/commands_provenance.json` —
  executable/script provenance

Path equality is byte-for-byte repo-relative string equality only. No
basename, case-folding, prefix or similarity join exists here. No freshness,
ownership, completeness or quality claim is made — navigation data only.

## Files

- `join.py` — the gated join (python3 stdlib only). Reads the three inputs
  from the pinned mailbox commit's git blobs, verifies every sha256 pin,
  then applies structural, collision, ledger and inversion gates before a
  single output byte is written. Any gate failure exits 1 with no output.
- `run.sh` — reproducer; writes the two committed artifacts into `<out-dir>`
  (default: the committed artifact directory).
- `verify.py` — independent verifier; re-derives the join with fresh code
  from the frozen inputs and checks the committed artifacts (hash gates,
  reconciliation, verbatim preservation, inversion equality, both
  directions).
- `gate-test.sh` — seven negative cases proving the gates fire (exit 1, no
  output) on tampered inputs: digest tamper, duplicate object key, path
  drift, cross-producer exact-path collision, producer count drift,
  functions↔paths inversion drift, missing input.
- `source-check.sh` — representative docs/source/CLI/script checks at the
  frozen read-only source base `64499dfa7abd…` (expectations extracted from
  the frozen input blobs, never hardcoded).

## Outputs

- `zcode_docs/artifacts/ZSB-I04/repo_path_dossiers.json` — forward index:
  one dossier per exact repo-relative path (union of all three producers)
  preserving each producer record verbatim and recording `present=false`
  explicitly for every producer holding no record for that path.
- `zcode_docs/artifacts/ZSB-I04/reverse_indices.json` —
  `by_function_id`, `by_reference_token`, `by_command` reverse indices that
  invert the forward dossiers exactly (verified in both directions).

## Usage

```
./run.sh [<repo-root>] [<mailbox-commit>] [<out-dir>]
./verify.py --repo <repo-root> --artifacts-dir <artifacts-dir>
./gate-test.sh [<repo-root>] [<mailbox-commit>]
./source-check.sh [<repo-root>] [<mailbox-commit>]
```

The `--pin PATH=SHA256` flag of `join.py` exists only so `gate-test.sh` can
re-pin deliberately tampered content and reach the structural gates; it is
never used to produce real output.
