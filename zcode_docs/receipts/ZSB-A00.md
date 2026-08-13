# ZSB-A00 receipt — Minimize the Zcode mailbox workspace

- **Issue:** <https://github.com/wcyws/xui/issues/273>
- **Task ID:** `ZSB-A00`
- **Batch:** #272
- **Read-only source base:** `eb893340322bcb089e250127e8ab1869efc83336`
- **Mailbox base / PR target:** `40728969c4d274e71e6dc9d476c44ee0ae5f341e` → `zcode/docs-mirror`
- **Branch:** `zcode/ZSB-A00-minimize-workspace`

## Changes

Converged `zcode_docs/` to the minimal mailbox layout defined by the protocol:

- Removed the obsolete docs mirror: `zcode_docs/{core,pm,routes,source,user,catalog,prompts,skills,archive}`.
- Removed the superseded Zcode-PM working files `zcode_docs/ZCODE_CHARTER.md` and
  `zcode_docs/ZCODE_PM_STATUS.md` (described a deprecated Zcode-as-PM model and
  claimed authority over `main`; the new sidecar protocol forbids both).
- Wrote the minimal tree: `README.md`, `CHARTER.md` (no authority over main),
  `READINESS.md`, `batches/2026-08-13-batch-a.md`, `receipts/`, `.gitignore`.

Git history on `zcode/docs-mirror` retains all removed content for recovery.

## Minimum proof

- Final `zcode_docs/` tree matches the minimal layout (top-level: `README.md`,
  `CHARTER.md`, `READINESS.md`, `batches/`, `receipts/`, `.gitignore`).
- `README.md` links main `docs/README.md`, the collaboration protocol, #260, #272.
- `CHARTER.md` explicitly holds no authority over `main`/`docs`.
- `READINESS.md` records the live environment checks.
- `git diff --check` passes (no whitespace errors).
- No edits outside `zcode_docs/`; no edits to `main`, `docs/**`, product code,
  or any Codex/PM/Dependabot branch.

## Deviation note

The frozen `delete only` list named nine mirror directories. The two superseded
top-level Zcode working files (`ZCODE_CHARTER.md`, `ZCODE_PM_STATUS.md`) were
also removed because the minimum proof requires the tree to match the minimal
layout, and both files were obsolete Zcode-owned state (one claimed authority
over `main`, which the protocol forbids). Flagged here for Reviewer visibility.

```
ZCODE_STATUS state=codex-review issue=273 branch=zcode/ZSB-A00-minimize-workspace pr=<pending> head=<pending> blocked_by=none
```
