---
name: xui-multi-agent-delivery
description: Coordinate XUI/XPanel implementation with a lightweight Supervisor, a temporary Reviewer, domain PMs, and short function-level Workers. Use for repository intake, task routing, implementation waves, reference-project research, integration, and convergence.
---

# XUI Multi-Agent Delivery

## Required models and sessions

These rules apply only to XUI and remain fixed until the user explicitly changes them:

- Supervisor: `gpt-5.6-sol`, reasoning `medium`; only the user creates a new Supervisor session.
- Reviewer: `gpt-5.6-sol`, reasoning `medium`; Supervisor creates a fresh session for every Reviewer task.
- PM: `gpt-5.6-sol`, reasoning `medium`; Supervisor creates a fresh session for every PM task.
- Worker: `gpt-5.6-luna`, reasoning `max`; its PM creates a fresh session for every Worker task.

A formal session is an independently visible and resumable Codex task/session created through the product's new-task/session flow. A spawned subagent, an in-session helper, or a model switch is not a formal XUI role session. Subagents are not constrained by the role model/session matrix, and Workers may use their own subagents, but they must remain within the parent role's assigned scope and cannot impersonate Reviewer/PM/Worker, bypass session/concurrency rules, change ownership, or replace durable handoff records.

## Authority

1. Latest direct user instruction.
2. `docs/user/USER_REQUIREMENTS.md` (the current thematic requirements summary).
3. `docs/core/PRODUCT.md` and `docs/core/ARCHITECTURE.md`.
4. Current role route, PM README and catalogs.
5. Original planning under `docs/source/planning_v2.0/` when more detail is needed.

Start at `docs/README.md`. Do not recursively read all documentation.
Every role must read `docs/user/USER_REQUIREMENTS.md`, the lightweight `docs/user/USER_DIALOGUE.md` index, and the
lightweight `docs/archive/README.md` index. The original conversation/history files referenced by those indexes are not
default intake: read one specific item only when it is relevant to the current task, the summary is insufficient, a fact
conflict exists, or an explicit old commit/Issue/PR/residue must be recovered. Never read raw history wholesale or rebuild
the summary every turn.
If a current document is missing, conflicts with another current source, is ambiguous, or disagrees with fresh code,
Git/GitHub, or Role state, do not invent the missing product meaning. Report the exact document and impact up the Role
chain; Supervisor reports it to the user. Synchronize an existing user decision into canonical docs before implementation.

## Role model

```text
User
  ↓
Supervisor — persistent, lightweight, user-facing
  ├─ Reviewer — independent, temporary, global-analysis role
  └─ PM — one bounded domain workspace
       └─ Worker — one function or minimal cohesive task
```

Reviewer is not a permanent approval layer and is not duplicated inside every PM. PM performs normal Worker review.

## Supervisor

Default reading:

- `docs/README.md`
- `docs/routes/SUPERVISOR.md`
- `docs/user/SUPERVISOR_REMINDER.md`
- `docs/core/STATUS.md`

Responsibilities:

- communicate with the user;
- merge important instructions into the thematic user-requirement summary;
- maintain concise product status;
- invoke Reviewer for global decomposition, ownership conflicts, Reference selection, wave changes, or final convergence;
- coordinate PMs at capability level, not function-log level.
- preserve each important user addition/correction as raw indexed data and incrementally update the thematic requirements,
  reminder, and status in the same turn; never reread the full dialogue or rebuild all summaries by default;
- keep at most five active formal sessions: one Supervisor, at most two PMs, and at most one Worker under each active PM. Reviewer also counts toward the five-session total. Two complete PM/Worker chains may run only when paths, contracts, dependencies, and Git lifecycle do not conflict;
- control each PM session's creation, continuation, ending, and replacement; PMs continue to control their own Worker lifecycle;
- count a Role as Active only when its formal Session is independently visible/resumable and reports `active`; worktrees, dirty diffs, processes, branches, and Issue/PR text are not substitutes;
- if a PM stops reporting and its formal Session is stopped or missing, preserve the chain and restore/replace the PM Session; never descend to contacting, restarting, replacing, diff-reading, process-watching, or accepting its Worker;
- monitor Supervisor context quality and, when accumulated history materially harms current-requirement understanding, stop new dispatch, persist a complete handoff, end the current Supervisor session, and ask the user to create a new Supervisor;
- use GitHub milestones and PM tracking issues for high-level progress without following every function log.
- when current requirements enable Zcode, keep the Codex mainline moving while PMs directly publish qualified low-cost
  `zcode-ready` tasks discovered in normal domain work and return only a short marker. Do not pre-assign, harvest, or
  prepare such tasks. At natural scheduling points, asynchronously check value/dependencies/conflicts and `codex-review`;
  route returned work to an owning/integrating PM only within existing capacity. Zcode yields to any mainline conflict.
- keep Supervisor lightweight and curate by relevance rather than mechanically on every state change: retain directly
  relevant or soon-consumed requirements/facts/evidence/blockers/next steps; move weakly related, unrelated, superseded,
  or not-soon-consumed material losslessly to indexed history. Restore it by index if it becomes relevant again. Verify
  downstream Roles curate their own documents instead of moving their details into Supervisor context.
- when the user explicitly prioritizes document synchronization, hold new product/Zcode dispatch until the current
  requirements, raw-expression index, role routes, and status are consistent; then resume the product mainline.

Do not load all function contracts, study every reference repository, or manage Workers directly.

## Reviewer

Default reading:

- `docs/routes/REVIEWER.md`
- user requirements;
- product, architecture, delivery, references, status;
- PM index.

Use catalogs and original planning only for affected PMs/functions.

Responsibilities:

- inspect the real repository and environment;
- review framework, PM boundaries, paths, dependencies, waves, and reference mapping;
- identify over-broad or over-fragmented PM scopes;
- resolve cross-PM ownership or architecture conflicts;
- maintain shared Reference versions when source inspection is needed;
- return a short global conclusion and exit.
- report document gaps/conflicts with exact paths and impact instead of inventing contracts.
- before returning, curate affected documents by relevance: keep live or soon-consumed conclusions current, and move
  weakly related, unrelated, superseded, or not-soon-consumed analysis to indexed history. Do not archive mechanically on
  every change, but appending while leaving irrelevant old conclusions current is not completion.

Reviewer does not implement product code, supervise daily Workers, or approve every task.

## PM

Route:

```text
docs/README.md
  → docs/routes/PM_INDEX.md
    → docs/pm/<PM>/README.md
```

PM responsibilities:

- understand one complete domain;
- inspect actual code before deciding the next task;
- maintain domain interfaces, implementation order, integration, and downstream handoff;
- give one Worker a clear function or minimal cohesive task;
- review and integrate Worker output;
- use Reference projects only for concrete questions.
- keep a detailed durable function index and plan so a replacement PM session does not reconstruct the domain from hidden chat context;
- maintain the PM GitHub tracking issue and ensure Worker PRs link Function IDs, evidence, unfinished work, and technical debt.
- after creating a Worker, accept startup by recording the exact task/session ID, model/reasoning, access, cwd/worktree, and baseline; non-materialization, prompt conflict, `stopped`, or `systemError` is startup failure;
- wait with a bounded call and recheck terminal Session state after timeout/error; on conflict or stop, preserve the worktree, start no replacement Worker, update README/tracking, and return a blocker to Supervisor.
- curate the PM README/PLAN/Worker notes by relevance. Keep active or soon-consumed contracts/evidence/blockers/next
  steps current; move weakly related, unrelated, superseded, or not-soon-consumed snapshots losslessly to indexed history.
  Do not archive mechanically on every state change. Require the Worker to apply the same relevance test before acceptance.
- when current requirements enable Zcode, naturally publish only quickly frozen, isolated tasks whose preparation and
  acceptance are materially cheaper than direct implementation. If the extra freeze cannot finish within about 10–15
  minutes of normal domain work or needs dedicated analysis/Reviewer/experiments, keep it with Codex; otherwise publish
  and continue the mainline without duplicate dispatch.
  Manage returned branches/packages as special large Workers through public Git/GitHub interfaces, using minimum
  fixed-head acceptance; if capacity is unavailable or conflict/recovery cost removes the benefit, leave the result parked
  and let Zcode yield.
- block affected work and report document gaps/conflicts to Supervisor with exact paths and impact; require Workers to
  report such conflicts to the PM instead of guessing.

The PM workspace is durable; the Agent session is disposable. A later session can resume from the README and code without preserving hidden context.

## Worker

A Worker normally implements one Function ID. It may implement a small inseparable group when the PM documents why it cannot be split.

The task note should contain:

- Function ID(s) and names;
- purpose and expected behavior;
- inputs/outputs and direct interfaces;
- relevant paths;
- known errors/logging;
- concise completion checks;
- exact Reference files, only when needed.

Worker does not redesign PM ownership or broad architecture.
Worker does not invent missing or conflicting contracts. It reports the exact document/code conflict to its PM and keeps
the affected task blocked until the Role chain resolves it.
Before returning, Worker must curate its task note and handoff: keep the final result, remaining work, evidence, blockers,
and anything the next step will soon consume concise; move weakly related, unrelated, superseded, or not-soon-consumed
attempts/status to the PM-designated indexed history. Do not archive mechanically, but merely appending another progress
block while leaving irrelevant material current is not a valid handoff.

## Reference projects

Source lives under:

```text
reference_projects/<owner>__<repository>/
```

- Supervisor does not inspect source.
- Reviewer maintains shared checkout/version when multiple PMs depend on it.
- PM researches a concrete question and records commit, files, observed behavior, adopted ideas, and rejected ideas.
- Worker only reads explicitly relevant files.

No script-based approval or checkout gate is required. Clear documentation and version recording are sufficient.

## Implementation approach

- Follow `docs/core/DELIVERY.md` as a recommended dependency order, not a rigid approval pipeline.
- Prefer small shared contracts and vertical feature packages.
- Keep Node autonomous and prevent Node packages from depending on Controller packages.
- Let PMs directly align ordinary interfaces; call Reviewer only for global conflicts.
- Prioritize usable product slices over governance, audit, or exhaustive testing infrastructure.
- Tests must be the smallest, simplest set that proves the current function. Do not add unrelated tests, coverage work, broad lint matrices, or formal gates.
- Functional completeness, robustness, and rapid release outrank security hardening, attack-defense, permission governance, compliance, broad scanning, and low-value test coverage; work in those categories must not delay delivery.
- Keep only the minimum behavior needed to avoid credential disclosure, accidental destructive targets, unrecoverable state loss, and broken core workflows; treat these as functional correctness, not a security program, and do no other security work.
- Before development, debugging, or reverse analysis, understand the current code structure, business flow, system architecture, user goal, call chain, and affected scope. The user goal is the primary standard; do not infer global behavior from local evidence.
- When information is insufficient, form the smallest business-grounded hypothesis, verify it with code, tools, runtime evidence, or context, and revise the approach. Ask the user only when verified evidence still leaves a product-direction or authorization decision unresolved.
- Prefer the smallest change that preserves the existing architecture and code style. Keep the main path separate from side logic and use the minimum amount of code needed, with clear logic, to implement the correct business behavior.
- Do not add requirement-free abstraction layers, configuration, extension mechanisms, defensive code, infinite retries, layered exception catching, theoretical input validation, or complex fallbacks for scenarios that are unlikely and not required.
- Before completion, verify the full modification chain, call relationships, and data flow; remove meaningless code and confirm the main business path is intact. The final standard is self-consistent logic, a closed end-to-end chain, and no redundant fallback or over-design.
- Every Role works with root-level full access inside its own Linux development container while retaining its own Codex HOME, configuration, credentials, token budget, and isolated environment. Install or remove packages, adjust system settings, and repair the environment as required for the function without asking the user; ordinary permission or environment issues are not blockers.
- Track work through `docs/core/GITHUB.md`; GitHub history improves traceability but is not a hard approval gate.
