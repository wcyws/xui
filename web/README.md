# XUI web

React + TypeScript + Vite engineering shell for XUI web with an API-client
boundary. Production uses the same-origin REST provider for the frozen
Dashboard summary, persisted node-list, and read-only available-kernel
contracts; routes without a contract remain visibly unavailable. The mock
client remains available only for explicit development, test, or demo
injection.

## Stack

- React 18 + TypeScript + Vite (latest stable major versions)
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
    pages/        # Dashboard, Nodes, System, Xray, NotFound, Placeholder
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
default is the same-origin `restApiClient`. Its active routes are
`GET /api/v1/dashboard/summary`, the bodyless/queryless `GET /api/v1/nodes`, and
the bodyless/queryless `GET /api/v1/nodes/{encoded-node-id}/system/kernels`.
The node response maps each persisted row to exactly `id`, `alias`, `host`,
`sshPort`, `credentialId`, `createdAt`, and `updatedAt`, preserving provider
order. The Dashboard response maps the frozen common envelope to the browser
fields `state`, `generatedAt`, `source.kind`, and `source.observedAt`. The REST
client delegates all other methods to
`unavailableApiClient` until their routes exist. The mock client is available
only when a development, test, or demo caller explicitly supplies
`mockApiClient`.

Contract:

- Every method returns a `Result<T>` — `{ ok: true, value }` or
  `{ ok: false, error }` where `error` is a structured `ApiError` with
  `phase` + `cause` + `message`. The boundary never swallows errors and never
  throws for expected failures.
- For the Dashboard summary, a network failure, invalid response, or HTTP 503
  `UNAVAILABLE` response returns a structured unavailable error and no summary
  data. A valid HTTP 200 `not_ready` response remains visibly `Not ready`.
- The node list renders every persisted row, shows `No nodes registered.` for
  an empty array, maps malformed JSON/envelopes/rows to
  `phase=fetch,cause=invalid_response`, and preserves valid backend error
  `code`, `message`, `request_id`, and `details` with
  `cause=backend_error`.
- The System page requires an explicit persisted Node selection before reading
  available kernels. Selection changes and the read-only Refresh control each
  issue one kernel-list GET, preserving backend order and rendering only
  `name`, `version`, and `architecture`. Loading, empty, backend, network, and
  malformed responses remain visible.
- Observable tasks stream phase + log updates via `watchTask`, which returns an
  unsubscribe function.

## Tech debt (milestone scope)

- Non-Dashboard/non-node REST routes remain deferred; their production reads are
  explicitly unavailable until their contracts exist.
- Mock data is for explicit development, test, or demo injection only.
- Minimal styling; no design system yet.
- Unimplemented Wave 3-5 pages remain reserved placeholder routes.

See `/work/xui/.superpowers/sdd/task-1-report.md` for the full task report.
