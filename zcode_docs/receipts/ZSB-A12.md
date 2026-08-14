# ZSB-A12 receipt — Sidecar artifact provenance manifest

- **Issue:** <https://github.com/wcyws/xui/issues/285> · **Task:** `ZSB-A12`
- **Batch:** #272 · **PR:** #335 (draft, base `zcode/docs-mirror`)
- **Branch:** `zcode/ZSB-A12-artifact-provenance`
- **Frozen mailbox base (PR target / source of truth):** `8a6fb3575231df07d2950e98530421fdea3feac6` on `zcode/docs-mirror` ("Merge pull request #420 ... ZSB-B03-exec-shebang", committer date `2026-08-14T00:45:01+08:00`)
- **Old rejected head (pre-integration, rebuilt from):** `35efa4e736803b2588386f4a27514fd5de3072ed`

## Scope
Enumerate every visible regular blob under `zcode_docs/tools/**` and
`zcode_docs/artifacts/**` **at the frozen commit** `8a6fb35`, reading blob content
from the git object store via plumbing (`git ls-tree` + `git cat-file`), never the
working tree. Record, per file: path, byte size, SHA-256, producer task ID
(mechanically the `ZSB-*` directory directly under `tools/` or `artifacts/`) and
the frozen source base. This manifest's own output
(`artifacts/ZSB-A12/provenance.json`) is excluded as a recursion guard; no
inferred architecture/ownership/readiness/security/product conclusions.

## Rebuild commands (exact)
```sh
cd /work/zcode-batch/ZSB-A12
git reset --hard 8a6fb3575231df07d2950e98530421fdea3feac6
git checkout 35efa4e736803b2588386f4a27514fd5de3072ed -- zcode_docs/tools/ZSB-A12
# build.py rewritten to read from the object store at the frozen commit
python3 zcode_docs/tools/ZSB-A12/build.py \
  --repo "$(pwd)" \
  --source-base 8a6fb3575231df07d2950e98530421fdea3feac6 \
  --out zcode_docs/artifacts/ZSB-A12
```

## Results
- **Manifest:** `artifacts/ZSB-A12/provenance.json`, sha-256
  `2b9b05e1c195a22066ac92f0839b1aea42dd3f6963a48fed28d706b1646ddbb9` (62298 bytes)
- **`artifact_count`:** `233` (57 under `tools/` + 176 under `artifacts/`)
- **`producers`:** 39 distinct (`ZSB-A01..A11`, `ZSB-B01..B36` subset, `ZSB-R05`);
  0 recorded as `unknown`
- **`generated_at`:** `2026-08-14T00:45:01+08:00` (source-base committer date;
  deterministic, no wall-clock)

## Minimum proof
1. **Count + path/size/SHA set vs frozen tree.** Independent reference built from
   `git archive 8a6fb35 -- zcode_docs/tools zcode_docs/artifacts | tar -x` then
   `sha256sum`/`wc -c` per file (a different method than the tool's plumbing):
   - manifest rows `233` == reference rows `233`
   - `(path,size,sha256)` set identical (`manifest==ref`: True)
   - only-in-manifest: `[]`; only-in-reference (omitted): `[]`; ordered mismatch: `0`
2. **Determinism.** Two clean runs into empty dirs produce byte-identical output
   (same sha-256 above, 62298 bytes each; `diff -q` exit `0`).
3. **No omission / no collateral change.** `git diff --name-status 8a6fb35..HEAD`
   touches only ZSB-A12's own files (see Changed paths); no file outside the
   allowlist is added/modified/deleted. `git diff --check 8a6fb35` clean.

## Changed paths (allowlist only)
- `zcode_docs/tools/ZSB-A12/build.py` (ported from `35efa4e`, rewritten to read the object store)
- `zcode_docs/artifacts/ZSB-A12/provenance.json` (generated)
- `zcode_docs/receipts/ZSB-A12.md` (this file)

## Accepted delivery head (recorded by ZSB-C00; receipt-only correction)
The original ZSB-A12 delivery was accepted and merged (Issue #285, PR #335) with
correct tools and artifacts, but the merged receipt omitted the accepted delivery
head. ZSB-C00 records it here without altering any tool or artifact blob.

- **Accepted identifiers**
  - **Issue:** #285
  - **PR:** #335 (accepted/merged)
  - **Accepted delivery head (merged functional A12 content):** `c28af56bacb24fe3e12e7a7d024999b7d4407aa8`
  - **Mailbox merge commit:** `bf338010954fccd93a0c8f347c4fff76573cd1d7`
- **Accepted delivery head vs this corrective receipt commit**
  - `c28af56bacb24fe3e12e7a7d024999b7d4407aa8` is the accepted/merged functional
    A12 content delivered by PR #335 and carried onto the mailbox by merge commit
    `bf338010954fccd93a0c8f347c4fff76573cd1d7`. It is the content this receipt
    attests to.
  - This corrective receipt commit (ZSB-C00, Issue #430) is a distinct,
    receipt-only change confined to this single file. It changes no tool or
    artifact blob — the `tools/ZSB-A12` + `artifacts/ZSB-A12` tree hash is
    byte-identical before and after this commit — and regenerates nothing under
    `tools/ZSB-A12` or `artifacts/ZSB-A12`. Its own commit SHA (not
    `c28af56bacb24fe3e12e7a7d024999b7d4407aa8`) is reported in the Issue #430
    `ZCODE_STATUS state=check-pending` line.

```
ZCODE_STATUS state=check-pending issue=430 branch=zcode/ZSB-C00-a12-receipt-head pr=none blocked_by=none
```
