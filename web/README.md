# XUI web

React + TypeScript + Vite engineering shell for XUI web with an API-client
boundary. There is **no real backend or REST provider** in this milestone, so
production uses a no-I/O unavailable client and renders structured unavailable
errors instead of fixture state. The mock client remains available only for
explicit development, test, or demo injection.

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
      unavailableApiClient.ts # no-I/O production default while REST is absent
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
default is `unavailableApiClient`; real REST wiring is a later milestone and
requires supplying a client to `<ApiProvider>`. The mock client is likewise
available only when a development, test, or demo caller explicitly supplies
`mockApiClient`.

Contract:

- Every method returns a `Result<T>` — `{ ok: true, value }` or
  `{ ok: false, error }` where `error` is a structured `ApiError` with
  `phase` + `cause` + `message`. The boundary never swallows errors and never
  throws for expected failures.
- Until a real provider exists, production reads return a structured
  unavailable error and no fixture data.
- Observable tasks stream phase + log updates via `watchTask`, which returns an
  unsubscribe function.

## Tech debt (milestone scope)

- Real REST deferred; production reads are unavailable until it exists.
- Mock data is for explicit development, test, or demo injection only.
- Minimal styling; no design system yet.
- Wave 3-5 pages are reserved placeholder routes only.

See `/work/xui/.superpowers/sdd/task-1-report.md` for the full task report.
