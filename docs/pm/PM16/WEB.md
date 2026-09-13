# XUI web

React + TypeScript + Vite engineering shell for XUI web with an API-client
boundary. Production uses the same-origin REST provider for the frozen
Dashboard summary contract; routes without a contract remain visibly
unavailable. The mock client remains available only for explicit development,
test, or demo injection.

## Stack

- React 18 + TypeScript + Vite (versions pinned in `web/package.json` and the lockfile)
- react-router-dom v6+ for SPA routing
- npm (only package manager guaranteed installed)

## Layout

```
web/
  src/
    api/          # REST DTO types, ApiClient interface, provider implementations
      types.ts        # DTO types consumed by the UI
      errors.ts       # structured ApiError + Result<T>
      ApiClient.ts    # swappable data-access interface + TaskObserver
      mockData.ts     # in-memory fixtures for explicit mock injection
      mockApiClient.ts# explicit mock provider (observable tasks)
      restApiClient.ts      # production same-origin REST client
      unavailableApiClient.ts # honest unavailable implementation for uncovered routes
      context.tsx     # React ApiProvider + useApiClient
      index.ts        # public barrel
    hooks/        # useAsync + domain data hooks (useNodes, useWatchTask, ...)
    components/   # TaskPhases, Logs, ErrorBlock/ErrorList, TaskCard, common
    pages/        # Dashboard, Nodes, Xray, NotFound, Placeholder (Wave 3-5)
    App.tsx       # route table
    AppShell.tsx  # layout + nav
    main.tsx      # entry
    styles.css    # minimal styling (no design system yet)
```

## Develop

All commands run from inside `web/`.

```bash
npm install
npm run dev        # start the Vite dev server
npm run build      # type-check (tsc -b) + production build
npm run preview    # preview the production build
```

## API boundary

The UI talks only to an `ApiClient` (see `src/api/ApiClient.ts`). The production
default is the same-origin `restApiClient`. Its only active route is
`GET /api/v1/dashboard/summary`; the response maps the frozen common envelope
to the browser fields `state`, `generatedAt`, `source.kind`, and
`source.observedAt`. The REST client delegates all other methods to
`unavailableApiClient` until their routes exist. The mock client is available
only when a development, test, or demo caller explicitly supplies
`mockApiClient`.

Contract:

- Every method returns a `Result<T>` — `{ ok: true, value }` or
  `{ ok: false, error }` where `error` is a structured `ApiError` with
  `phase` + `cause` + `message`. The boundary never swallows errors and never
  throws for expected failures.
- A network failure, invalid response, or HTTP 503 `UNAVAILABLE` response
  returns a structured unavailable error and no summary data. A valid HTTP 200
  `not_ready` response remains visibly `Not ready`.
- The `watchTask` interface returns an unsubscribe function. Phase/log streaming
  exists only in the explicitly injected mock provider; production delegates it
  to `unavailableApiClient` and does not yet provide a Task REST/stream connection.

## Tech debt (milestone scope)

- Non-Dashboard REST routes remain deferred; their production reads are
  explicitly unavailable until their contracts exist.
- Mock data is for explicit development, test, or demo injection only.
- Minimal styling; no design system yet.
- Most Wave 3-5 pages remain placeholders; Deployments has a read-only task-history
  view whose production task provider is still unavailable.

See [PM16 current](README.md),
[Dashboard REST evidence](workers/dashboard-rest-consumer-629.md), and
[production artifact evidence](workers/web-production-artifact-656.md).

## Production executable

From `web/`, run `./build-production.sh`. It builds Web assets, stages them for
PM00 compile-time embedding, then retains the ignored `web/xpanel-controller`
executable. The executable reads no `web/dist` files at runtime. Configuration
and HTTPS/secret inputs follow the [PM00 runnable contract](../PM00/workers/controller-runnable-config-startup-contract-640.md).
