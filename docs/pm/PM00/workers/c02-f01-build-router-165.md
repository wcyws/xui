# PM00 Worker — C02-F01 BuildRouter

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

Ready PR: [#166](https://github.com/wcyws/xui/pull/166), titled `[PM00][C02-F01] build credential router and SPA composition`, is open against `main` with `draft=false`; the implementation commit is `6792f1e239e84d32a7fe18345ed498bfb9ec514b`. PM00 fixed-head review/remediation remains the next acceptance step on this same branch/PR. Supervisor alone merges; this Worker does not claim a live/user-accessible Controller process until downstream C00-F05 and entrypoint composition exist.
