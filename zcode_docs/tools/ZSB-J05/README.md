# ZSB-J05 — Repository path history and accepted-lineage neighborhood

Read-only navigation join (issue #569) over five frozen, hash-pinned
mailbox inputs, read from the frozen input base commit's git blobs:

| producer | artifact | sha256 (frozen pin) |
|---|---|---|
| ZSB-I04 | `zcode_docs/artifacts/ZSB-I04/repo_path_dossiers.json` | `3b533747…671a30` |
| ZSB-G09 | `zcode_docs/artifacts/ZSB-G09/files.json` | `117f172b…5794c` |
| ZSB-G09 | `zcode_docs/artifacts/ZSB-G09/commits.json` | `612a07fc…8652c` |
| ZSB-I05 | `zcode_docs/artifacts/ZSB-I05/accepted_lineage_refresh.json` | `4868ecd2…806c7` |
| ZSB-I05 | `zcode_docs/artifacts/ZSB-I05/reverse_consumers.json` | `fdbce273…2cdc2f` |

## Outputs (`zcode_docs/artifacts/ZSB-J05/`)

- `path_history_lineage.json` — one neighborhood entry per union path
  (585 = I04 236 ∪ G09 348 ∪ I05-input 336, exact byte-for-byte
  repo-relative path equality only): I04 per-path facts (producer
  presence, record counts, declared last-touch tuples, declared blob
  identities), the G09 file record verbatim (`b01_tree` /
  `b07_last_touch` / `b08_commit_join`), and the I05 consumer edges
  verbatim; every producer not holding a path is explicit `present=false`.
- `commit_reverse_paths.json` — commit→path inversion of the G09
  snapshot: 220 B08 commit records (commit/PR identity copied only from
  the G09 exact records) + 161 last-touch-only commits (identity copied
  only from the G09 b07 rows, PR explicitly
  `unknown_no_b08_commit_record`); all 348 file records assigned exactly
  once.
- `artifact_consumers.json` — input→consumer inversion of the I05
  lineage: 336 input entries / 569 edges rebuilt independently from the
  I05 forward records and gated byte-equal to the declared
  `reverse_consumers.json` inputs; all 451 consumer records and 594
  unresolved declared inputs accounted exactly once.
- `unmatched.json` — every explicit absence, with counts.
- `summary.json` — counts, the full 28-entry check ledger and the
  representative git-object check results.

## Join rules (mechanical; no judgment)

- Path equality is byte-for-byte repo-relative string equality only; no
  basename, case-folding, prefix, similarity or nearest-node join.
- G09 product-tree paths and I05 mailbox artifact/receipt paths may be
  disjoint namespaces; both stay explicit (`present=false` on the other
  side) and nothing is inferred from the disjointness.
- Commit and PR identities are copied only from G09 exact records;
  declared-input consumer edges are copied only from I05; each producer's
  frozen base and interpretation is preserved verbatim.
- Earlier producer base `772d0bb93401e62d52b9eaa272c89b810f413de6`
  (issue #569's body drops one hex char, 39 chars; the 40-hex identity is
  fixed by the frozen I05 input bytes): ancestry of the source base and
  the docs-only intervening diff are **recomputed** on every run, plus
  the byte-scope fact that none of the 215 I05 edges declared at that
  base resolves into the 3-path intervening diff.
- No ownership, blame, quality, freshness or completion claim; pure
  provenance navigation.

## Usage

```sh
./run.sh [<repo-root>] [<input-base-commit>] [<out-dir>]
./gate-test.sh [<repo-root>] [<input-base-commit>]   # proves gates fire
```

python3 stdlib only; no network; no writes outside `<out-dir>`;
deterministic (sorted keys, stable list sorts, indent 2 + trailing
newline, no timestamps or host data).
