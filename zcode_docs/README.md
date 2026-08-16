# Zcode mailbox workspace

This is Zcode's isolated, disposable mailbox workspace. It lives **only** on the
`zcode/docs-mirror` branch (and per-task `zcode/*` branches). It is **not** merged
into `main`, is **not** a second documentation authority, and never overrides
`docs/`.

## Authoritative sources (read-only for Zcode)

- Project documentation entry:
  <https://github.com/wcyws/xui/blob/main/docs/README.md>.
- Codex ↔ Zcode collaboration protocol:
  <https://github.com/wcyws/xui/blob/main/docs/core/ZCODE_COLLABORATION.md>.
- Durable coordination issue: <https://github.com/wcyws/xui/issues/260>.
- Zcode-only operating rules: [`WORKING_RULES.md`](WORKING_RULES.md).

Per task, the frozen Issue is the live authority: the `frozen base`, allowed
paths, dependencies and minimum proof there override anything mirrored here.
Git history remains the recovery path for anything removed during minimization
(see `CHARTER.md` and `batches/`).

## Layout

```
zcode_docs/
  README.md              # this file — links only
  CHARTER.md             # red-line summary, no authority over main
  WORKING_RULES.md       # Zcode-only controller/worker/checker rules
  READINESS.md           # this batch's runtime readiness receipt
  batches/<batch-id>.md  # batch Issue/PR/status index
  receipts/<task>.md     # optional offline receipts; GitHub Issue is authoritative
  candidates/<task>/**   # mailbox-only patch/manifest/evidence; never product truth
```

P tasks live on independent `zcode/*` branches and open PRs directly to `main`;
they do not copy product code into this mailbox. C/E/M tasks add `tools/<TASK>/**`, `artifacts/<TASK>/**` and
`receipts/<TASK>.md` under this directory. Accepted C tasks add
`candidates/<TASK>/**`; a product PM may later perform a zero-wait read-only lookup,
but must recheck source/contract drift and re-verify any adopted patch.

The active batch is discovered from GitHub labels and Issue #260. Historical
batch files are receipts, not a queue and not current product truth.
