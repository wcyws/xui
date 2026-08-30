# PM16 Worker task — production embedded-SPA build command (#653)

> **Closed task evidence; not current.** Task-era startup, Role/Session, status, next-step, Zcode and workaround instructions below are inactive. Confirm any retained implementation contract against the PM README, active catalog and current code.

## Identity and dependency gate

- PM tracking: [#5](https://github.com/wcyws/xui/issues/5)
- Worker Issue: [#653](https://github.com/wcyws/xui/issues/653)
- Function ID: none; bounded production build seam
- Branch: `pm16/web-production-build-653`
- Product baseline: `15bd64835ea711ed7a6d66901f34b30684b8241e`
- Provider/command dependency: PM00 [#652](https://github.com/wcyws/xui/issues/652), merged by
  [PR #654](https://github.com/wcyws/xui/pull/654)

Dependency gate satisfied: PR #654 merged as `15bd64835ea711ed7a6d66901f34b30684b8241e`; Issue #652 is closed. Fresh
verification confirmed `cmd/xpanel-controller/**`, `internal/controller/app/spa/**`, and the ignored staging markers on
that exact `main`. Implement only against these merged facts.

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

## Current implementation and handoff

- Worker role/session: `PM16 Worker WEB-PROD-BUILD #653`, thread `01a02ced-b74a-7c81-8ec5-fbd0a6d5ee3f`,
  `gpt-5.6-luna / max`; implementation delivered from its independent Worker worktree.
- Exact implementation path: executable `web/build-production.sh` only. It resolves the repository root, runs
  `npm --prefix web ci` and `npm --prefix web run build`, preserves PM00's tracked `spa/dist/.gitignore` and
  `spa/dist/.gitkeep` markers while removing all other staging contents, copies `web/dist/.` to
  `internal/controller/app/spa/dist/`, requires staged `index.html`, then runs
  `go build -o <temporary>/xpanel-controller ./cmd/xpanel-controller`. The temporary binary directory is removed on
  exit; generated Web and PM00 staging assets remain ignored and are not delivery files.
- Call/data flow: fresh npm install/build → clear generated PM00 staging → exact asset copy → staged index preflight →
  real PM00 Controller command build. The check is before the `go build` invocation and does not alter the merged
  `internal/controller/app/spa/**` or `cmd/xpanel-controller/**` contract.
- Positive evidence (2026-08-23): `./web/build-production.sh` PASS; fresh npm install added 74 packages, Vite
  production build transformed 59 modules, and the real `cmd/xpanel-controller` build exited 0. A stale
  `internal/controller/app/spa/dist/stale-before-production-build.html` was removed; staged `index.html` exists;
  `diff -qr --exclude=.gitignore --exclude=.gitkeep web/dist internal/controller/app/spa/dist` PASS.
- Negative evidence (2026-08-23): controlled npm wrapper produced only `web/dist/not-index.txt`; the command exited 1
  with `production SPA staging is missing index.html`. The controlled Go wrapper was not called and produced no
  binary marker. The real script was rerun afterward and restored the exact staged tree.
- Scope/limits: no SPA/API/runtime behavior change, runtime `web/dist` read, PM00 Go edit, generated asset commit,
  mock/fallback, configuration, retry, plugin, sing-box, Zcode, or unrelated test/security/coverage work. Fresh npm
  audit reports the existing `3 moderate + 2 high` vulnerabilities; dependency remediation is outside #653.
- Handoff: Worker created non-draft PR #655 at head `4e8efd72e036ea3ac5efd12e5128c8616c4f64f1` with `Closes #653`,
  `Refs #5`, and links to merged #654/#652. PM16 owns review, merge, and Issue/branch/worktree/Session closeout;
  Worker does not edit PM16 README/tracking or merge the PR.
- Scope accounting: Worker delta relative to brief head `90234262f11f480c32be3d5d4a82c41cfbfa7d8c` is exactly two
  paths, `web/build-production.sh` and this task note. PR #655 relative to `main` contains three paths because it also
  carries PM-owned `docs/pm/PM16/README.md` preparation commits; Worker did not modify that README.
- PM16 acceptance: implementation head `4e8efd72e036ea3ac5efd12e5128c8616c4f64f1` plus Worker evidence correction
  `fa9dce0fd2e86ad54fc7675bdaae3f473a71dcc6` passed the independent positive/negative build proof, focused Web/Go
  checks, strict allowlist, and Standards/Spec review. PM16 added only final current/handoff integration afterward.
