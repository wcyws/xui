# XUI web

React + TypeScript + Vite engineering shell for XUI web with an API-client
boundary. Production uses the same-origin REST provider for Dashboard summary,
persisted Nodes, available kernels, and ordinary TaskRecord lists. Other client
methods remain visibly unavailable. The mock client remains available only for explicit development,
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
    pages/        # Dashboard, Nodes, System, Tasks, Deployments, Xray, placeholders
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
default is the same-origin `restApiClient`. Four GET contracts are connected:

| Client method / consumer | Request | Output |
|---|---|---|
| `getDashboardSummary` / Dashboard | `GET /api/v1/dashboard/summary` | `state`, `generatedAt`, `source.kind`, `source.observedAt` |
| `listNodes` / Nodes and System selector | `GET /api/v1/nodes` | Seven persisted Node fields, mapped to camelCase; provider order retained |
| `listAvailableKernels(nodeID)` / System | `GET /api/v1/nodes/{encodeURIComponent(nodeID)}/system/kernels` | Ordered `name/version/architecture` rows |
| `listTaskRecords` / independent Tasks | `GET /api/v1/tasks?limit=20` | Nine-field `TaskRecord[]`; opaque kind/payload, no rich Task conversion |

Each client invocation performs one bodyless fetch; only Tasks adds the fixed
query above. System requests kernels only after explicit Node selection or
manual Refresh. There is no application retry, polling, or mock fallback.
The REST client still delegates `getNode`, `getXrayConfig`, and rich
`listTasks/getTask/watchTask` to `unavailableApiClient`; backend route existence
alone does not mean its UI consumer is connected. The mock client is available
only when a development, test, or demo caller explicitly supplies
`mockApiClient`.

Contract:

- Every method returns a `Result<T>` — `{ ok: true, value }` or
  `{ ok: false, error }` where `error` is a structured `ApiError` with
  `phase` + `cause` + `message`. The boundary never swallows errors and never
  throws for expected failures.
- For Dashboard, a network failure, invalid response, or HTTP 503 `UNAVAILABLE` response
  returns a structured unavailable error and no summary data. A valid HTTP 200
  `not_ready` response remains visibly `Not ready`.
- Nodes/kernels/TaskRecord lists preserve valid empty arrays and backend error
  diagnostics; network failure and invalid JSON/envelope/rows are visible errors.
- The `watchTask` interface returns an unsubscribe function. Phase/log streaming
  exists only in the explicitly injected mock provider; production delegates it
  to `unavailableApiClient`. Ordinary TaskRecord REST is connected, but rich Task
  reads and production streaming are not.

## Tech debt (milestone scope)

- Rich Task/stream, Node detail and Xray config client reads remain unavailable.
- Nodes add/SSH test/copy/Bootstrap and System kernel install/update, upgrade,
  optimization, reboot/command actions remain product goals, not delivered by
  the read-only Nodes/System subsets.
- Mock data is for explicit development, test, or demo injection only.
- Minimal styling; no design system yet.
- Most Wave 3-5 pages remain placeholders; Deployments has a read-only task-history
  view whose production task provider is still unavailable.

See [PM16 current](README.md),
[Nodes evidence](workers/c29-f02-nodes-page.md),
[System evidence](workers/c29-f13-system-page.md),
[Tasks evidence](workers/c29-f17-tasks-page.md),
[Dashboard REST evidence](workers/dashboard-rest-consumer-629.md), and
[production artifact evidence](workers/web-production-artifact-656.md).

## Production executable

From `web/`, run `./build-production.sh`. It builds Web assets, stages them for
PM00 compile-time embedding, then retains the ignored `web/xpanel-controller`
executable. The executable reads no `web/dist` files at runtime. Configuration
and HTTPS/secret inputs follow the [PM00 runnable contract](../PM00/workers/controller-runnable-config-startup-contract-640.md).
