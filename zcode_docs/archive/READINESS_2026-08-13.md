# Zcode runtime readiness — Batch A (#272)

> **HISTORICAL RECEIPT — NOT CURRENT READINESS.** New runs must query the live environment, `origin/main`, labels and
> frozen Issues through [`../WORKING_RULES.md`](../WORKING_RULES.md).

Receipt for the live environment checks required by
`docs/core/ZCODE_COLLABORATION.md` before claiming any product task. Mirrored
from the `RUNTIME_READY` comment on <https://github.com/wcyws/xui/issues/260>.
The GitHub Issue is the live authority; this file is an offline copy.

- **Checked at:** 2026-08-13 (Batch A launch).
- **Runtime:** `builtin:bigmodel-coding-plan/GLM-5.2`; auxiliary task execution only,
  with no external product-role authority.
- **Identity/env:** `whoami=root`, `HOME=/root`, `cwd=/work/xui`, clean tree.
- **Frozen main baseline:** `9994d5b60f21a6f79e407ec190e9051eff32cf80` (== `origin/main`).
- **GitHub:** account `wcyws`; repo perms `admin/maintain/pull/push/triage`;
  token scopes `gist,read:org,repo`.
- **Isolation:** own container and credentials; will not touch another tool's private
  configuration, token or branches. Only `zcode/*` and `zcode/docs-mirror` are edited.
- **Runtime:** go1.25.0, node v22.23.0, npm 10.9.8, git 2.43.0.
- **Read:** `docs/README.md`, `docs/core/ZCODE_COLLABORATION.md`, Issue #260,
  batch #272, and tasks #273–#285.
- **Source base (read-only):** `eb893340322bcb089e250127e8ab1869efc83336`.
- **Mailbox base / PR target:** `40728969c4d274e71e6dc9d476c44ee0ae5f341e` → `zcode/docs-mirror`.
- **Red lines confirmed:** no edits to `main`, `docs/**`, product code,
  externally owned or dependency-automation branches, or non-`zcode-ready` work.

**Spot-checked proof targets:** ownership CSV 541 rows; call-edge CSV 648 edges;
module map 18 ownership areas; checksum manifest 23 entries; 7 manifest References; only
`Xray-core` checked out locally; GitHub `git ls-remote` reachable.

**State:** `RUNTIME_READY`.
