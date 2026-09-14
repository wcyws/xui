# PM00 Worker — C02-F01 BuildRouter

## Task

- Issue: [#165](https://github.com/wcyws/xui/issues/165)
- Function: `C02-F01` — `BuildRouter(services) -> http.Handler`
- Parent tracking: [#17](https://github.com/wcyws/xui/issues/17)
- Baseline: `origin/main@8f2b1b65ed11a5cd92c460767249f118ca055377`
- Branch: `pm00/c02-f01-build-router`

## Frozen contract and scope

`BuildRouter` owns only composition. It injects one `Services` bundle containing the real HTTP service seams and one SPA `http.Handler`, includes these credential routes; the current full router also registers Client, Node, Draft GET/PATCH/compile, Task GET/list, kernel list and Dashboard summary. It emits one construction-time log with current `route_count=19` (18 API routes plus SPA):

- `GET /api/v1/credentials`
- `POST /api/v1/credentials`
- `GET /api/v1/credentials/{id}`
- `PATCH /api/v1/credentials/{id}`
- `DELETE /api/v1/credentials/{id}`
- SPA fallback for non-API paths

The API subtree is mounted separately from the SPA fallback, so unknown `/api/v1` paths return 404 and never reach SPA content. No process/config/listener/server lifecycle, repository/database/SQLite/service construction, SSH/event wiring, static filesystem policy, business-error classification, or adjacent Function is included.

Original changed paths were this note, the PM00 README, `internal/controller/httpapi/router.go`, and `internal/controller/httpapi/router_test.go`.

## Implementation and evidence

Implemented the standard-library `ServeMux` composition using the existing credential handler constructors. The focused `TestBuildRouter` table-drives all five method/path registrations through the returned handler, checks one and only one expected injected service call per request, preserves item-route IDs, verifies unknown API versus SPA behavior, and checks exactly one `HTTP_ROUTER_BUILT` log. The credential-only count of 6 was the original baseline; it is no longer the current route set.

Original focused verification:

```text
go test ./internal/controller/httpapi -run '^TestBuildRouter' -count=1
ok   github.com/wcyws/xui/internal/controller/httpapi  0.004s
```

实现验收证据 is recorded at reviewed fixed head `2f9b8c0e49b089dd61e5e5374f7a130bfeb2aadc`: Standards `0`, Spec `0`, exact four-path scope and diff-check PASS, and no blockers. PM fresh focused verification on the product-equivalent head passed:

```text
go test ./internal/controller/httpapi -run '^TestBuildRouter' -count=1
ok   github.com/wcyws/xui/internal/controller/httpapi  0.005s
```

```text
go test ./internal/controller/httpapi -run '^TestBuildRouter' -count=1
ok   github.com/wcyws/xui/internal/controller/httpapi  0.003s
```
