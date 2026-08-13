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

- Do not modify `main`, `docs/**`, `.github/**`, any Codex/PM/Dependabot branch,
  another task's paths or any existing product PR. Only the frozen Issue's
  explicit allowlist is writable; all other product paths are forbidden.
- Do not read, write, rebase, or share Codex HOME, config, credentials, or token.
- Do not impersonate Codex Supervisor/Reviewer; do not merge any PR.
- Do not create or edit Codex Role, Session, model, reasoning, or delivery rules.
- Only handle live `zcode-review` original-branch repair/checking or
  `zcode-ready` new tasks. Do not handle `codex-review`, Reserve, unlabeled work,
  complex reasoning, unfrozen contracts, mainline prerequisites, critical-path
  providers or cross-PM conflicts.
- Do not stack task branches. Any code/schema/provider dependency or shared
  contract means the candidate is not an independent Zcode sidecar task.

## Workspace rules

- `zcode_docs/` is disposable mailbox state on `zcode/docs-mirror`; it is never
  a second documentation tree and is never merged to `main`. Git history is the
  recovery path for anything deleted here.
- One task = one Issue, one `zcode/<TASK>` branch, one PR. Claim by moving the
  label `zcode-ready → zcode-claimed`; after a different fresh read-only Checker
  returns PASS, the Controller moves it to `codex-review`.
- After a Worker commits and the draft PR is fixed, the Controller atomically
  moves the Issue to `zcode-review` with `state=check-pending`. Any post-claim
  blocker also moves to `zcode-review` with `state=blocked`, so the next batch
  can always rediscover it.
- Post the machine-readable receipt on the Issue/PR:

  ```
  ZCODE_STATUS state=<state> issue=<n> branch=<branch-or-none> pr=<n-or-none> head=<sha-or-none> blocked_by=<stable-id-or-none>
  ```

- Stop when the queue is drained or only a blocker remains; update the batch
  summary first.

Detailed Zcode-only role isolation and concurrency rules are in
[`WORKING_RULES.md`](WORKING_RULES.md). They organize one Zcode batch session
and its subagents only; they do not define or modify any Codex Role.
