# Zcode red-line summary

This file is a convenience summary for Zcode batch runs. It holds **no
authority** over `main`, `docs/`, the collaboration protocol, or any Codex role.
If anything here disagrees with `docs/core/ZCODE_COLLABORATION.md` or the live
frozen Issue, those win and this file is wrong.

## What Zcode is

A non-blocking sidecar for low-reasoning, high-volume, mechanical chores only.
Zcode and Codex do not run concurrently and do not wait for each other; the
GitHub mailbox (Issues, PRs, exact heads, `ZCODE_STATUS` receipts) is the only
handoff.

## Hard boundaries — every task must satisfy all

- Not on the current or next user-visible mainline critical path.
- Not schema, migration number/registration, shared contract, composition,
  production provider, architecture decision, mainline prerequisite, or anything
  that unlocks Codex's next step.
- Codex can always continue its own next mainline item if a Zcode task never
  starts, fails, or never returns.
- Low-reasoning, low-complexity, mechanical, repetitive, token-heavy work behind
  a frozen contract (e.g. non-critical boilerplate, data/doc index tidying,
  independent fixtures, thin adapters with no mainline dependency).

## Forbidden actions

- Do not modify `main`, `docs/**`, product code, `go.mod`/`go.sum`,
  `.github/**`, or any Codex/PM/Dependabot branch or existing product PR.
- Do not read, write, rebase, or share Codex HOME, config, credentials, or token.
- Do not impersonate Codex Supervisor/Reviewer; do not merge any PR.
- Do not handle non-`zcode-ready` tasks, complex reasoning, unfrozen contracts,
  mainline prerequisites, critical-path providers, or cross-PM conflicts.
- Do not stack task branches unless real code/schema/provider dependencies gate.

## Workspace rules

- `zcode_docs/` is disposable mailbox state on `zcode/docs-mirror`; it is never
  a second documentation tree and is never merged to `main`. Git history is the
  recovery path for anything deleted here.
- One task = one Issue, one `zcode/<TASK>` branch, one PR. Claim by moving the
  label `zcode-ready → zcode-claimed`; after self-review move to `codex-review`.
- Post the machine-readable receipt on the Issue/PR:

  ```
  ZCODE_STATUS state=<state> issue=<n> branch=<branch-or-none> pr=<n-or-none> head=<sha-or-none> blocked_by=<issue-or-none>
  ```

- Stop when the queue is drained or only a blocker remains; update the batch
  summary first.
