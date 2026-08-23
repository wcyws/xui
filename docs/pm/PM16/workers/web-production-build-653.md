# PM16 Worker task — production embedded-SPA build command (#653)

## Identity and dependency gate

- PM tracking: [#5](https://github.com/wcyws/xui/issues/5)
- Worker Issue: [#653](https://github.com/wcyws/xui/issues/653)
- Function ID: none; bounded production build seam
- Branch: `pm16/web-production-build-653`
- Preparation baseline: `b85b3fc0faf44cf255931e16763d7000bd473890`
- Provider/command dependency: PM00 [#652](https://github.com/wcyws/xui/issues/652) and its future single PR

Do not create the Worker or modify product code until the #652 PR is merged into `main` and fresh verification confirms
the real provider, staging path, command path, and build behavior. Waiting is an active dependency wait, not a product
blocker. Rebase this branch onto that merged `main` before Worker startup.

## Startup chain and Role

Follow `docs/README.md` -> `docs/user/USER_REQUIREMENTS.md` -> original-dialogue index
`docs/user/USER_DIALOGUE.md` -> history index `docs/archive/README.md` -> `docs/routes/PM_INDEX.md` -> this task ->
`docs/pm/PM16/README.md`. Expand the exact PM00-to-PM16 handoff comment on #5, #640/#641 section
`PM16 build to PM00 embedded-SPA seam`, and the merged #652 Issue/PR/provider/cmd implementation. Fresh-check the
Worker Session/Role, `capi` user and root capability, preserved HOME/CODEX_HOME, isolated worktree, branch/baseline,
GitHub authentication, clean status, and actual merged code before writing.

The Worker is PM16's sole Active Worker, fixed to `gpt-5.6-luna` / `max`, full access, current `capi` environment, and an
independent worktree. It is not PM/Supervisor/Reviewer. Conflicts route Worker -> PM16 -> Supervisor; do not ask the user
about ordinary implementation, tool, permission, or environment choices.

## Goal and exact data flow

Add exactly one production build command/script under `web/**` that:

1. performs/consumes a fresh successful production build of `web`;
2. cleans PM00's generated ignored staging directory defined by the merged #652 implementation;
3. copies exact `web/dist/**` into that staging directory;
4. verifies staged `index.html` exists and fails before invoking or emitting the Go binary when it does not;
5. builds the real `cmd/xpanel-controller` against the staged embedded assets.

Use the merged PM00 provider/cmd paths and behavior as facts; do not pre-guess or alter their Go contract.

## Allowed paths and exclusions

- Product: `web/**`
- Documentation: this task file

PM16 alone updates `docs/pm/PM16/README.md`, tracking #5, acceptance, merge, and lifecycle closeout. Do not modify
`internal/controller/app/spa/**`, `cmd/xpanel-controller/**`, generated staging assets, core/user/routes/archive/catalog,
other PM docs, or source planning. Do not change SPA pages/API behavior, add runtime `web/dist` reads, mock/fallback
assets, sing-box, generic plugins/extensions, new configuration, retries, defensive frameworks, security/coverage work,
or Zcode.

## Minimum proof and delivery

- fresh `npm --prefix web ci` and production Web build;
- stale staging content is removed;
- staged tree exactly matches `web/dist/**` and contains `index.html`;
- controlled missing-index case exits non-zero before any Go binary is emitted;
- real `cmd/xpanel-controller` build succeeds against the merged PM00 provider/cmd;
- strict allowed-path diff and `git diff --check` pass; generated assets remain ignored and uncommitted.

Maintain this task with exact changed paths, call/data flow, commands/results, limits, and handoff. Consolidate stale text
and apply archive relevance rules within the allowed documentation path; report any required PM/global index change to
PM16 precisely. Commit/push this one branch, open one non-draft PR that `Closes #653`, `Refs #5`, and links merged #652;
do not merge it. PM16 performs review,返修, merge, Issue/branch/worktree/Session cleanup, and final tracking/current update.
