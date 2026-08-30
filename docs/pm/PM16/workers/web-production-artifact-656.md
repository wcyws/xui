# PM16 Worker task — retain production Controller artifact (#656)

> **Closed task evidence; not current.** Task-era startup, Role/Session, status, next-step, Zcode and workaround instructions below are inactive. Confirm any retained implementation contract against the PM README, active catalog and current code.

## Identity and startup

- PM tracking: [#5](https://github.com/wcyws/xui/issues/5)
- Worker Issue: [#656](https://github.com/wcyws/xui/issues/656)
- Function ID: none; corrective leaf for the production build seam
- Branch: `pm16/web-production-artifact-656`
- Baseline: `fd9cf4b95e78826ef16f8511ddc0e044b2934eea`

Follow `docs/README.md` -> `docs/user/USER_REQUIREMENTS.md` -> `docs/user/USER_DIALOGUE.md` index ->
`docs/archive/README.md` -> `docs/routes/PM_INDEX.md` -> this task -> `docs/pm/PM16/README.md`. Expand #640/#641,
#652/#654, #653/#655, live #5/#656, and actual `web/build-production.sh`, PM00 staging/provider, and command code.
Fresh-check Session/Worker Role, `capi` user/root capability, HOME/CODEX_HOME, isolated worktree, branch/baseline,
GitHub, and code facts before writing. Conflicts route Worker -> PM16 -> Supervisor.

## Defect and goal

Merged #655 builds into `mktemp -d` and deletes that directory on EXIT, so success leaves no runnable Controller. Make the
smallest change under `web/**` so a successful command retains exactly one deterministic runnable binary artifact.
Choose the simplest fixed output under PM16 ownership, keep it ignored/uncommitted, and document it. Do not add a new
configuration surface.

Preserve this exact chain: fresh npm install/build -> clean PM00 generated staging -> exact `web/dist/**` copy -> staged
`index.html` gate -> real `cmd/xpanel-controller` build. Missing index must fail before Go invocation and before any
deterministic output artifact exists, including removal of an artifact left by an earlier successful run.

## Allowed paths and exclusions

- Product: `web/**`
- Documentation: this task file

PM16 owns README/tracking/acceptance/merge/cleanup. Do not edit PM00 Go paths, generated staging assets, core/user/routes/
archive/catalog, other PM docs, or source planning. No SPA/API behavior, runtime `web/dist`, mock/fallback, new config,
retry/framework/coverage/security work, sing-box, or Zcode.

## Minimum proof and delivery

- fresh `npm --prefix web ci` and production Web build;
- stale staging removed, exact assets copied, staged `index.html` present;
- missing-index exits non-zero before Go invocation and leaves no deterministic binary, even if one existed before;
- success leaves exactly one deterministic executable, which is ignored/uncommitted;
- execute the retained real binary with minimum valid inputs, observe the expected startup/API behavior, and terminate it
  cleanly;
- focused Web/PM00 checks, `bash -n`, strict allowed-path diff, and `git diff --check` pass.

Maintain this task with exact changed paths, call/data flow, commands/results, limitations, and handoff. Apply archive
relevance rules within allowed docs; report cross-ownership index needs precisely. Commit/push this one branch and open
one non-draft PR that `Closes #656`, `Refs #5`, and links #655/#654; do not merge. PM16 owns review,返修, merge, Issue,
branch, worktree, Session, tracking, and current closeout.

## Worker current / evidence (2026-08-23)

Status: complete. PR #657 carries the accepted delivery; PM16 completed merge, Issue, branch/worktree, Session,
tracking, and cross-PM handoff closeout without starting another Function.

Exact changed paths:

- `web/build-production.sh`: clear the deterministic output at the start, preserve fresh Web install/build, staging
  cleanup, exact copy, staged `index.html` gate, and build the real command to `web/xpanel-controller`.
- `web/.gitignore`: ignore the generated `xpanel-controller` artifact.

Call/data flow: `npm --prefix web ci` -> `npm --prefix web run build` -> remove stale generated PM00 staging content
while preserving markers -> copy exact `web/dist/**` to `internal/controller/app/spa/dist/**` -> require staged
`index.html` -> `go build ./cmd/xpanel-controller -o web/xpanel-controller`. The retained binary embeds the staged
SPA through PM00's existing provider and is then started by the existing Controller command; no PM00 source changed.

Proof completed:

- Three real `./web/build-production.sh` runs passed with fresh npm install, 59-module production Vite build, and
  real `cmd/xpanel-controller` build.
- A stale staging sentinel was removed; `diff -qr --exclude=.gitignore --exclude=.gitkeep web/dist
  internal/controller/app/spa/dist` passed and staged `index.html` was present.
- With a pre-existing executable artifact, a controlled missing-index run exited non-zero with
  `production SPA staging is missing index.html`; the Go wrapper was not called and `web/xpanel-controller` did not
  exist afterward.
- Success leaves exactly one executable `web/xpanel-controller`; `git check-ignore -v` proves it is ignored and
  `git status --short` shows no generated artifact.
- Retained-binary smoke with valid HTTP/DB/secret environment returned SPA `200` with `<title>XUI</title>`, unknown
  API `404`, dashboard summary `503 UNAVAILABLE`, and SIGTERM exit `0`.
- `npm --prefix web run typecheck`, focused `go test -count=1 ./internal/controller/app/spa ./internal/controller/app
  ./cmd/xpanel-controller`, `bash -n web/build-production.sh`, strict Web-only allowlist, exact asset comparison,
  and `git diff --check` passed.

Limitations: `web/xpanel-controller`, `web/dist/**`, PM00 staging assets, and `web/node_modules/**` are generated
ignored outputs; they are not delivery files. Existing fresh-install audit findings (3 moderate, 2 high) remain out
of scope. No SPA/API behavior, PM00 Go path, runtime `web/dist` read, or new configuration was added.

Handoff: non-draft PR #657 (`Closes #656`, `Refs #5`, links #655/#654) is published. PM16 independently reproduced
the positive build, controlled missing-index path, retained-binary HTTP/SPA/API/SIGTERM smoke, focused checks, exact
allowlist, and Standards/Spec review. Final merge SHA, lifecycle cleanup, and cross-PM delivery evidence are preserved
on PR #657, Issue #656, tracking #5, and the PM00/Supervisor handoffs.
