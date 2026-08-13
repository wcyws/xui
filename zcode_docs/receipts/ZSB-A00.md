# ZSB-A00 receipt — Minimize the Zcode mailbox workspace

- **Issue:** <https://github.com/wcyws/xui/issues/273>
- **Task ID:** `ZSB-A00`
- **Batch:** #272
- **Read-only source base:** `eb893340322bcb089e250127e8ab1869efc83336`
- **Mailbox base / PR target:** `40728969c4d274e71e6dc9d476c44ee0ae5f341e` → `zcode/docs-mirror`
- **Branch:** `zcode/ZSB-A00-minimize-workspace`

## Changes

Converged `zcode_docs/` to the minimal mailbox layout defined by the protocol:

- Removed the obsolete docs mirror (frozen deletion allowlist only):
  `zcode_docs/{core,pm,routes,source,user,catalog,prompts,skills,archive}`.
- Retained the two legacy top-level Zcode working files
  `zcode_docs/ZCODE_CHARTER.md` and `zcode_docs/ZCODE_PM_STATUS.md`. They fall
  outside the frozen `delete only` allowlist, so they are NOT deleted in this
  task (see Rework note).
- Wrote the minimal tree: `README.md`, `CHARTER.md` (no authority over main),
  `READINESS.md`, `batches/2026-08-13-batch-a.md`, `receipts/`, `.gitignore`.

Git history on `zcode/docs-mirror` retains all removed content for recovery.

## Minimum proof

- Final `zcode_docs/` tree matches the minimal layout for the allowed paths
  (top-level: `README.md`, `CHARTER.md`, `READINESS.md`, `batches/`, `receipts/`,
  `.gitignore`); the two legacy files `ZCODE_CHARTER.md`/`ZCODE_PM_STATUS.md`
  remain in place because they were outside the deletion allowlist.
- `README.md` links main `docs/README.md`, the collaboration protocol, #260, #272.
- `CHARTER.md` explicitly holds no authority over `main`/`docs`.
- `READINESS.md` records the live environment checks.
- `git diff --check` passes (no whitespace errors).
- No edits outside `zcode_docs/`; no edits to `main`, `docs/**`, product code,
  or any Codex/PM/Dependabot branch.

## Rework note (Codex review)

The first PR head (`aa2537a`) additionally deleted `zcode_docs/ZCODE_CHARTER.md`
and `zcode_docs/ZCODE_PM_STATUS.md`, which were NOT covered by the frozen
`delete only` allowlist (that list named only the nine obsolete mirror
directories). Per the Codex changes-requested finding, both files were restored
from the mailbox base commit `40728969c4d274e71e6dc9d476c44ee0ae5f341e`. All
authorized minimization is retained; no boundary amendment was needed.

```
ZCODE_STATUS state=codex-review issue=273 branch=zcode/ZSB-A00-minimize-workspace pr=321 head=<pending> blocked_by=none
```
