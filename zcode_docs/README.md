# Zcode mailbox workspace

This is Zcode's isolated, disposable mailbox workspace. It lives **only** on the
`zcode/docs-mirror` branch (and per-task `zcode/*` branches). It is **not** merged
into `main`, is **not** a second documentation authority, and never overrides
`docs/`.

## Authoritative sources (read-only for Zcode)

- Project documentation entry: [`docs/README.md`](../docs/README.md) on `main`.
- Codex ↔ Zcode collaboration protocol:
  [`docs/core/ZCODE_COLLABORATION.md`](../docs/core/ZCODE_COLLABORATION.md).
- Durable coordination issue: <https://github.com/wcyws/xui/issues/260>.
- This batch control issue: <https://github.com/wcyws/xui/issues/272>.

Per task, the frozen Issue is the live authority: the `frozen base`, allowed
paths, dependencies and minimum proof there override anything mirrored here.
Git history remains the recovery path for anything removed during minimization
(see `CHARTER.md` and `batches/`).

## Layout

```
zcode_docs/
  README.md              # this file — links only
  CHARTER.md             # red-line summary, no authority over main
  READINESS.md           # this batch's runtime readiness receipt
  batches/<batch-id>.md  # batch Issue/PR/status index
  receipts/<task>.md     # optional offline receipts; GitHub Issue is authoritative
```

Sibling sidecar tasks add their own `tools/<TASK>/**`, `artifacts/<TASK>/**` and
`receipts/<TASK>.md` under this directory; they do not appear in this minimal
bootstrap tree.

Two legacy top-level files — `ZCODE_CHARTER.md` and `ZCODE_PM_STATUS.md` — are
retained because they fall outside the frozen deletion allowlist for task
`ZSB-A00` (#273). They are obsolete Zcode-PM working state and hold no authority
here; Git history remains their recovery path.
