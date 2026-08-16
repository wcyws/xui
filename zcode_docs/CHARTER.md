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

- The frozen Issue explains why the task is non-critical, independent and
  safely discardable.
- Not schema, migration number/registration, shared contract, composition,
  production provider, architecture decision or mainline prerequisite.
- Low-reasoning, low-complexity, repetitive work behind a frozen contract (e.g.
  pure transforms, parsers/formatters, ordinary Get/List, thin adapters,
  frozen-DTO UI, read-only CLI, exact local bugs and independent fixtures).
- The Issue freezes `task_class`, `verification_tier`, contract hash, oracle,
  negative controls, root chain, drift/conflict keys, repair budget (1–5,
  defaulting to 5 when omitted) and adoption note before claim. It also gives expected changed paths/diff, exact external
  commands and the short evidence format so external review stays cheaper than
  reimplementation.

## Forbidden actions

- Do not write directly to `main` or modify `docs/**`, `.github/**`, any
  Codex/PM/Dependabot branch, another task's paths or an existing product PR.
  P tasks use their own `zcode/*` branch and PR target `main`; only the frozen
  Issue's allowlist is writable. C/E/M use the frozen mailbox target.
- Do not read, write, rebase, or share Codex HOME, config, credentials, or token.
- Do not impersonate Supervisor/PM/formal Codex Reviewer; do not merge any PR.
- Do not create or edit Codex Role, Session, model, reasoning, or delivery rules.
- Only recover live `zcode-claimed` work, handle `zcode-review` original-branch
  repair/checking, or claim `zcode-ready` new tasks. Do not handle
  `codex-review`, Reserve, unlabeled work, complex reasoning, unfrozen contracts,
  mainline prerequisites, critical-path providers or cross-PM conflicts.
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
- After a Builder commits and the draft PR is fixed, the Coordinator records the
  exact head and current check or blocker status on the Issue/PR so a later run
  can rediscover it. Labels and status are durable handoff notes, not an
  automated transition system.
- Post the machine-readable receipt on the Issue/PR:

  ```
  ZCODE_STATUS state=<state> class=<P|C|E|M> verify=<standard|reinforced> issue=<n> branch=<branch-or-none> pr=<n-or-none> head=<sha-or-none> contract=<sha256-or-none> repair_round=<used>/<budget> blocked_by=<stable-id-or-none>
  ```

- Stop when the queue is drained or only a blocker remains; update the batch
  summary first.
- If the queue is empty, end truthfully. Do not invent work, create tasks,
  unlock Reserve, or scan for busywork.
- Ready inventory and concurrency have no artificial numeric cap, but conflict
  keys must be disjoint, claim/status writes stay serial, and one Coordinator must
  maintain a reliable ledger. A frozen Issue may set a lower repair budget, but
  Zcode performs no more than five fresh repair rounds. Each round requires a new
  Builder head and all required fresh Checker results. Contract drift, risk
  escalation or a clearly repeated root finding may stop earlier.
- When the configured repair budget is exhausted or an earlier contract/risk/root-finding
  stop applies, use the terminal takeover marker defined in `WORKING_RULES.md`, stop
  modifying the task and leave the original Issue/PR/branch, exact head, actual round
  findings, final failing evidence and unresolved problem at the external acceptance
  interface for takeover. The recovery-integrity exception may use `head=none` only
  with the complete residue snapshot defined in `WORKING_RULES.md`; the external Role
  must first preserve it as a reproducible commit in the original task worktree.
- An invalid, drifted or oversized frozen package is never repaired by Zcode.
  With no candidate head or dirty task residue, keep it at
  `zcode-review/state=blocked` and wait for the external task freezer to revise the
  contract/hash/base and republish it. Resume only
  through the residue snapshot and ownership-transfer path in `WORKING_RULES.md`.
  Verified same-task residue may be adopted in the original worktree by a fresh
  Builder; residue with unknown integrity or ownership becomes a terminal takeover
  package instead of remaining blocked forever. Nothing is deleted or reset. A
  contract invalidating an existing candidate head or dirty task residue is a terminal
  takeover. No transition-control script is required.

## Natural-language coordination

Use task briefs, short checklists and reproducible evidence. RUN/TASK locks are
written notes, not OS locks or script gates. Do not add watchdogs, process
killers, automatic agent interruption, permanent polling or mechanical
orchestration scripts for governance.

Detailed Zcode-only execution isolation and concurrency rules are in
[`WORKING_RULES.md`](WORKING_RULES.md). In the current Zcode conversation, the
main agent coordinates work and creates one-use Builder/Checker subagents.
These internal duties do not define or modify any formal XUI Role.
