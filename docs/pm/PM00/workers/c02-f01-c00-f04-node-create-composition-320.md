# PM00 Worker — C02-F01 + C00-F04 Node create composition (#320)

## Frozen scope and provider chain

This is one inseparable composition correction. `httpapi.Services` now carries
the existing PM02-exported C03-F01 Node creator seam. `BuildController` creates
one `core.Transactor` for the caller-owned, already-migrated DB, passes that
same transactor to the existing credential repository and the real C01-F06
Node repository, constructs the real C03-F01 `NodeCreator`, and stores it in
`httpapi.Services`. `BuildRouter` registers the exact `POST /api/v1/nodes`
route through the existing C02-F09 handler and participates in the current router construction log (19 routes including SPA).

The chain is:

`BuildController -> real C01-F06 Node repository / C03-F01 NodeCreator -> httpapi.Services -> BuildRouter -> C02-F09 HandleCreateNode`

The composition does not open, migrate, close, or own the DB; start HTTP or
polling; or implement C00-F05, other Node CRUD, SSH, deploy, probe, snapshot,
telemetry, or a shared abstraction. The Node-create seam is now consumed by the runnable Controller process.

## Direct interfaces and error/logging boundaries

- `BuildController(Dependencies) -> (*Controller, error)` keeps the caller's
  DB/resource ownership and returns the real Node creator in `Controller.Services`.
- `BuildRouter(Services) -> http.Handler` consumes the existing exported
  `httpapi/nodes.NodeCreator` seam and registers only exact `POST /api/v1/nodes`
  for this addition.
- Construction emits the existing `HTTP_ROUTER_BUILT` event with the current full
  route count; the C02-F09 handler retains its existing request decode,
  context, service-error mapping, response-writer cause, and once-only call
  semantics.
- Build dependency failures retain the existing `APP_BUILD_FAILED` /
  `APP_BUILD_COMPONENT` error context. The real Node path retains C03-F01
  `NODE_CREATED` and C01-F06 `NODE_REPO_CREATE` diagnostics, including
  dependency, foreign-key, credential-not-found, and persistence causes.

## Changed paths

- `internal/controller/httpapi/router.go`
- `internal/controller/httpapi/router_test.go`
- `internal/controller/app/controller.go`
- `internal/controller/app/controller_test.go`
- `docs/pm/PM00/README.md`
- this Worker note

## Focused implementation evidence

- `gofmt` applied to all four product/test files.
- `go test ./internal/controller/httpapi -run '^TestBuildRouter$' -count=1` — PASS.
- `go test ./internal/controller/app -run '^TestBuildController$' -count=1` — PASS.

The first controller focused run correctly exposed that its pre-existing test
fixture used bare `sql.Open` without the production SQLite foreign-key policy;
the fixture now reuses `OpenControllerDB` before migration, matching the real
C01-F06 prerequisite. No PM02 product or documentation path was changed.
