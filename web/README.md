# XUI web

React + TypeScript + Vite engineering shell for XUI web, with an API-client
boundary backed by a mock data layer. There is **no real backend** in this
milestone; the mock layer simulates observable Task phases and log entries so
the presentation components can demonstrate.

## Stack

- React 18 + TypeScript + Vite (latest stable major versions)
- react-router-dom v6+ for SPA routing
- npm (only package manager guaranteed installed)

## Layout

```
web/
  src/
    api/          # REST DTO types, ApiClient interface, mock implementation
      types.ts        # DTO types consumed by the UI
      errors.ts       # structured ApiError + Result<T>
      ApiClient.ts    # swappable data-access interface + TaskObserver
      mockData.ts     # in-memory fixtures
      mockApiClient.ts# default mock provider (observable tasks)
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

The UI talks only to an `ApiClient` (see `src/api/ApiClient.ts`). The default
provider is the mock client; real REST wiring is a later milestone and only
requires supplying a `restApiClient` to `<ApiProvider>`.

Contract:

- Every method returns a `Result<T>` — `{ ok: true, value }` or
  `{ ok: false, error }` where `error` is a structured `ApiError` with
  `phase` + `cause` + `message`. The boundary never swallows errors and never
  throws for expected failures.
- Observable tasks stream phase + log updates via `watchTask`, which returns an
  unsubscribe function.

## Tech debt (milestone scope)

- Mock-only data layer; real REST deferred.
- Minimal styling; no design system yet.
- Wave 3-5 pages are reserved placeholder routes only.

See `/work/xui/.superpowers/sdd/task-1-report.md` for the full task report.
