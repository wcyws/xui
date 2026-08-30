# PM00 Worker — C02-F01 BuildRouter

> **Closed task evidence; not current.** Task-era startup, Role/Session, status, next-step, Zcode and workaround instructions below are inactive. Confirm any retained implementation contract against the PM README, active catalog and current code.

## Task

- Issue: [#165](https://github.com/wcyws/xui/issues/165)
- Function: `C02-F01` — `BuildRouter(services) -> http.Handler`
- Parent tracking: [#17](https://github.com/wcyws/xui/issues/17)
- Baseline: `origin/main@8f2b1b65ed11a5cd92c460767249f118ca055377`
- Branch: `pm00/c02-f01-build-router`
- Formal Worker Session: `019fefd2-d517-7922-8a8a-ccc7ebe9e41b`

## Startup acceptance

PM00 accepted the Worker startup as GREEN before implementation.

- Session is independently visible/resumable and live `active`.
- Model/reasoning: `gpt-5.6-luna` / `max`.
- `pwd=/home/wcyws/.codex/worktrees/f71a/xui`.
- `id=uid=1001(wcyws) gid=0(root) groups=0(root),10(uucp),27(sudo)`.
- `HOME=/home/wcyws`; `CODEX_HOME=/home/wcyws/.codex`.
- Desktop execution reports danger-full-access, unrestricted filesystem, and approval policy `never`; no sandbox or approval gate.
- The worktree is isolated at `/home/wcyws/.codex/worktrees/f71a/xui`.
- Initial worktree was clean and detached at the exact baseline; target branch was absent locally/remotely before creation.

## Frozen contract and scope

`BuildRouter` owns only composition. It injects one `Services` bundle containing the five existing credential HTTP service seams and one SPA `http.Handler`, registers exactly these credential routes, and emits one construction-time log with `route_count=6`:

- `GET /api/v1/credentials`
- `POST /api/v1/credentials`
- `GET /api/v1/credentials/{id}`
- `PATCH /api/v1/credentials/{id}`
- `DELETE /api/v1/credentials/{id}`
- SPA fallback for non-API paths

The API subtree is mounted separately from the SPA fallback, so unknown `/api/v1` paths return 404 and never reach SPA content. No process/config/listener/server lifecycle, repository/database/SQLite/service construction, SSH/event wiring, static filesystem policy, business-error classification, or adjacent Function is included.

Allowed paths are limited to this note, the PM00 README, `internal/controller/httpapi/router.go`, and `internal/controller/httpapi/router_test.go`.

## Implementation and evidence

Implemented the standard-library `ServeMux` composition using the existing credential handler constructors. The focused `TestBuildRouter` table-drives all five method/path registrations through the returned handler, checks one and only one expected injected service call per request, preserves item-route IDs, verifies unknown API versus SPA behavior, and checks exactly one `HTTP_ROUTER_BUILT` log carrying `route_count=6`.

Required focused verification:

```text
go test ./internal/controller/httpapi -run '^TestBuildRouter' -count=1
ok   github.com/wcyws/xui/internal/controller/httpapi  0.004s
```

PM00 terminal acceptance is recorded at reviewed fixed head `2f9b8c0e49b089dd61e5e5374f7a130bfeb2aadc`: Standards `0`, Spec `0`, exact four-path scope and diff-check PASS, and no blockers. PM fresh focused verification on the product-equivalent head passed:

```text
go test ./internal/controller/httpapi -run '^TestBuildRouter' -count=1
ok   github.com/wcyws/xui/internal/controller/httpapi  0.005s
```

Product PR [#166](https://github.com/wcyws/xui/pull/166), titled `[PM00][C02-F01] build credential router and SPA composition`, was merged as `a8cfd342bc1d49b437b570297ddf486ecc36aa96`; [Issue #165](https://github.com/wcyws/xui/issues/165) is `CLOSED/completed`, and live `main == origin/main` at that exact merge commit. Supervisor fresh merged-main verification passed:

```text
go test ./internal/controller/httpapi -run '^TestBuildRouter' -count=1
ok   github.com/wcyws/xui/internal/controller/httpapi  0.003s
```

Formal Worker Session `019fefd2-d517-7922-8a8a-ccc7ebe9e41b` remains archived and is absent from the live task list; no Worker is Active. This post-merge closeout changes only this note and the PM00 README, has no blocker, does not resume a Worker, and does not start another Function.

Downstream limitation/handoff: `BuildRouter` now exists on `main`, but user-accessible credential REST remains blocked by C00-F05 and the future `cmd/xpanel-controller` entrypoint. They must supply config, construct the five real credential services and the concrete SPA `http.Handler` from built `web/dist` artifacts, pass them to `BuildRouter`, start the HTTP server, and own lifecycle/error logging. This closeout does not claim a live process.
