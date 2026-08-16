# Zcode red-line summary

This file is a convenience summary for Zcode batch runs. It holds **no
authority** over `main`, `docs/`, the collaboration protocol, or any Codex role.
If anything here disagrees with `main:docs/core/ZCODE_COLLABORATION.md`, the main
protocol wins. A live frozen Issue is authoritative only for its task-specific
fields and only when it satisfies that protocol; it cannot weaken red lines,
role boundaries or verification tiers.

## What Zcode is

A non-blocking auxiliary execution lane for frozen, low-reasoning, high-volume work. P
product implementation targeting `main` is the primary lane; C candidate, E
evidence and M mechanical mailbox work are supplements. Zcode carries no formal
XUI Supervisor, PM, Reviewer, Worker or product-decision authority. Its current
main agent may coordinate Builder/Checker subagents inside this one conversation,
but those are internal execution duties only. Zcode does not assume any
external tool or conversation exists. `codex-review` is only an external
acceptance interface: Zcode stops modifying that fixed head and continues other
independent tasks without needing to know who accepts it.

## Hard boundaries — every task must satisfy all

- The frozen Issue explicitly states `critical_path=false`,
  `external_dependency=false` and `discardable=true`.
- Not schema, migration number/registration, shared contract, composition,
  production provider, architecture decision or mainline prerequisite.
- Low-reasoning, low-complexity, repetitive work behind a frozen contract (e.g.
  pure transforms, parsers/formatters, ordinary Get/List, thin adapters,
  frozen-DTO UI, read-only CLI, exact local bugs and independent fixtures).
- The Issue freezes `task_class`, `verification_tier`, contract hash, oracle,
  negative controls, root chain, drift/conflict keys, repair budget and adoption
  note before claim. It also freezes `critical_path=false`,
  `external_dependency=false`, `discardable=true`, and a `review_budget` covering
  maximum changed paths/diff, exact external commands and the short evidence format.

## Forbidden actions

- Do not write directly to `main` or modify `docs/**`, `.github/**`, any
  Codex/PM/Dependabot branch, another task's paths or an existing product PR.
  P tasks use their own `zcode/*` branch and PR target `main`; only the frozen
  Issue's allowlist is writable. C/E/M use the frozen mailbox target.
- Do not read, write, rebase, or share Codex HOME, config, credentials, or token.
- Do not impersonate Supervisor/PM/formal Codex Reviewer; do not merge any PR.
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
- One task = one Issue, one `zcode/<TASK>` branch/worktree, one PR. P targets
  `main`; C/E/M target the frozen mailbox base. Claim by moving the
  label `zcode-ready → zcode-claimed`. Only deterministic M/static E may use one
  fresh Standard Checker; P/C/bug/repair and important E require independent fresh
  Spec and Evidence Checkers before `codex-review`, even if a malformed Issue says
  `standard`.
- After a Builder commits and the draft PR is fixed, the Coordinator atomically
  moves the Issue to `zcode-review` with `state=check-pending`. Any post-claim
  blocker also moves to `zcode-review` with `state=blocked`, so the next batch
  can always rediscover it.
- Post the machine-readable receipt on the Issue/PR:

  ```
  ZCODE_STATUS state=<state> class=<P|C|E|M> verify=<standard|reinforced> issue=<n> branch=<branch-or-none> pr=<n-or-none> head=<sha-or-none> contract=<sha256-or-none> blocked_by=<stable-id-or-none>
  ```

- Stop when the queue is drained or only a blocker remains; update the batch
  summary first.
- If the queue is empty, end truthfully. Do not invent work, create tasks,
  unlock Reserve, or scan for busywork.
- Ready inventory and concurrency have no artificial numeric cap, but conflict
  keys must be disjoint, claim/status writes stay serial, and one Coordinator must
  maintain a reliable ledger. Repeated root findings or two failed repair rounds
  block only that Issue instead of looping.
- An invalid, drifted or over-budget frozen package is never repaired by Zcode.
  If it is `zcode-ready`, first perform the serial atomic
  `zcode-ready -> zcode-claimed` transition and write claimed status, then move
  it to `zcode-review`, `state=blocked`,
  `blocked_by=frozen-package-invalid`. An already claimed/review item converges
  directly to the same blocked state. Only the external task freezer may revise
  and republish it.

Detailed Zcode-only execution isolation and concurrency rules are in
[`WORKING_RULES.md`](WORKING_RULES.md). The newly created Zcode conversation is
the only top-level conversation for that run. Its main agent acts as Run
Coordinator and creates one-use Builder/Checker subagents inside it; the user
does not create another parent conversation or a separate conversation per role.
These internal duties do not define or modify any formal XUI Role.
