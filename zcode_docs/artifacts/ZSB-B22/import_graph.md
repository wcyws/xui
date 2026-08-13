# ZSB-B22 — Web import graph

- Task ID: `ZSB-B22`
- Kind: web-import-graph
- Source base (read-only): `f6f51dc66ed19dd08b32d64231741a7752e895d3`
- Input scope: import and export-from declarations in tracked web/** .ts/.tsx/.js/.jsx modules (parsed at source_base)
- Parser: comment-strip-statement-scan (node dependency-free)
- Resolution: TS-style module resolution: <path>+ext then <path>/index+ext over [ts,tsx,js,jsx,mjs,cjs,json]; tracked modules: 26

## Counts

| edges | imports | reexports | local | package | builtin | type_only | resolved | dangling |
|-------|---------|-----------|-------|---------|---------|-----------|----------|----------|
| 73 | 51 | 22 | 60 | 13 | 0 | 23 | 59 | 1 |

Edges by form: import_default=1, import_named=49, import_side_effect=1, reexport_named=14, reexport_type=8

## Edges (73)

| file | line | form | specifier | specifier_kind | type_only | resolved | target |
|------|------|------|-----------|----------------|-----------|----------|--------|
| `web/src/api/ApiClient.ts` | 16 | import_named | `./errors` | local | true | yes | web/src/api/errors.ts |
| `web/src/api/ApiClient.ts` | 17 | import_named | `./types` | local | true | yes | web/src/api/types.ts |
| `web/src/api/context.tsx` | 9 | import_named | `react` | package | false | n/a | n/a |
| `web/src/api/context.tsx` | 10 | import_named | `./ApiClient` | local | true | yes | web/src/api/ApiClient.ts |
| `web/src/api/context.tsx` | 11 | import_named | `./mockApiClient` | local | false | yes | web/src/api/mockApiClient.ts |
| `web/src/api/index.ts` | 5 | reexport_type | `./ApiClient` | local | true | yes | web/src/api/ApiClient.ts |
| `web/src/api/index.ts` | 9 | reexport_named | `./ApiClient` | local | false | yes | web/src/api/ApiClient.ts |
| `web/src/api/index.ts` | 10 | reexport_type | `./errors` | local | true | yes | web/src/api/errors.ts |
| `web/src/api/index.ts` | 16 | reexport_named | `./errors` | local | false | yes | web/src/api/errors.ts |
| `web/src/api/index.ts` | 17 | reexport_type | `./types` | local | true | yes | web/src/api/types.ts |
| `web/src/api/index.ts` | 32 | reexport_named | `./mockApiClient` | local | false | yes | web/src/api/mockApiClient.ts |
| `web/src/api/index.ts` | 33 | reexport_named | `./context` | local | false | yes | web/src/api/context.tsx |
| `web/src/api/mockApiClient.ts` | 17 | import_named | `./ApiClient` | local | true | yes | web/src/api/ApiClient.ts |
| `web/src/api/mockApiClient.ts` | 18 | import_named | `./errors` | local | false | yes | web/src/api/errors.ts |
| `web/src/api/mockApiClient.ts` | 19 | import_named | `./mockData` | local | false | yes | web/src/api/mockData.ts |
| `web/src/api/mockApiClient.ts` | 27 | import_named | `./types` | local | true | yes | web/src/api/types.ts |
| `web/src/api/mockData.ts` | 8 | import_named | `./types` | local | true | yes | web/src/api/types.ts |
| `web/src/App.tsx` | 6 | import_named | `react-router-dom` | package | false | n/a | n/a |
| `web/src/App.tsx` | 7 | import_named | `./AppShell` | local | false | yes | web/src/AppShell.tsx |
| `web/src/App.tsx` | 8 | import_named | `./pages` | local | false | yes | web/src/pages/index.ts |
| `web/src/AppShell.tsx` | 9 | import_named | `react-router-dom` | package | false | n/a | n/a |
| `web/src/AppShell.tsx` | 10 | import_named | `./api` | local | false | yes | web/src/api/index.ts |
| `web/src/components/Errors.tsx` | 9 | import_named | `../api` | local | true | yes | web/src/api/index.ts |
| `web/src/components/index.ts` | 1 | reexport_named | `./Errors` | local | false | yes | web/src/components/Errors.tsx |
| `web/src/components/index.ts` | 2 | reexport_type | `./Errors` | local | true | yes | web/src/components/Errors.tsx |
| `web/src/components/index.ts` | 3 | reexport_named | `./Logs` | local | false | yes | web/src/components/Logs.tsx |
| `web/src/components/index.ts` | 4 | reexport_type | `./Logs` | local | true | yes | web/src/components/Logs.tsx |
| `web/src/components/index.ts` | 5 | reexport_named | `./TaskPhases` | local | false | yes | web/src/components/TaskPhases.tsx |
| `web/src/components/index.ts` | 6 | reexport_type | `./TaskPhases` | local | true | yes | web/src/components/TaskPhases.tsx |
| `web/src/components/index.ts` | 7 | reexport_named | `./TaskCard` | local | false | yes | web/src/components/TaskCard.tsx |
| `web/src/components/index.ts` | 8 | reexport_type | `./TaskCard` | local | true | yes | web/src/components/TaskCard.tsx |
| `web/src/components/index.ts` | 9 | reexport_named | `./Common` | local | false | yes | web/src/components/Common.tsx |
| `web/src/components/Logs.tsx` | 6 | import_named | `../api` | local | true | yes | web/src/api/index.ts |
| `web/src/components/TaskCard.tsx` | 6 | import_named | `../api` | local | true | yes | web/src/api/index.ts |
| `web/src/components/TaskCard.tsx` | 7 | import_named | `./Common` | local | false | yes | web/src/components/Common.tsx |
| `web/src/components/TaskCard.tsx` | 8 | import_named | `./TaskPhases` | local | false | yes | web/src/components/TaskPhases.tsx |
| `web/src/components/TaskPhases.tsx` | 6 | import_named | `../api` | local | true | yes | web/src/api/index.ts |
| `web/src/hooks/useApiData.ts` | 6 | import_named | `../api` | local | false | yes | web/src/api/index.ts |
| `web/src/hooks/useApiData.ts` | 7 | import_named | `../api` | local | true | yes | web/src/api/index.ts |
| `web/src/hooks/useApiData.ts` | 14 | import_named | `./useAsync` | local | false | yes | web/src/hooks/useAsync.ts |
| `web/src/hooks/useAsync.ts` | 7 | import_named | `react` | package | false | n/a | n/a |
| `web/src/hooks/useAsync.ts` | 8 | import_named | `../api` | local | true | yes | web/src/api/index.ts |
| `web/src/hooks/useAsync.ts` | 9 | import_named | `../api` | local | true | yes | web/src/api/index.ts |
| `web/src/hooks/useWatchTask.ts` | 6 | import_named | `react` | package | false | n/a | n/a |
| `web/src/hooks/useWatchTask.ts` | 7 | import_named | `../api` | local | false | yes | web/src/api/index.ts |
| `web/src/hooks/useWatchTask.ts` | 8 | import_named | `../api` | local | true | yes | web/src/api/index.ts |
| `web/src/main.tsx` | 1 | import_named | `react` | package | false | n/a | n/a |
| `web/src/main.tsx` | 2 | import_named | `react-dom/client` | package | false | n/a | n/a |
| `web/src/main.tsx` | 3 | import_side_effect | `./styles.css` | local | false | no | dangling(non_module_asset) |
| `web/src/main.tsx` | 4 | import_named | `./App` | local | false | yes | web/src/App.tsx |
| `web/src/pages/DashboardPage.tsx` | 7 | import_named | `react-router-dom` | package | false | n/a | n/a |
| `web/src/pages/DashboardPage.tsx` | 8 | import_named | `../hooks/useApiData` | local | false | yes | web/src/hooks/useApiData.ts |
| `web/src/pages/DashboardPage.tsx` | 9 | import_named | `../components` | local | false | yes | web/src/components/index.ts |
| `web/src/pages/index.ts` | 1 | reexport_named | `./DashboardPage` | local | false | yes | web/src/pages/DashboardPage.tsx |
| `web/src/pages/index.ts` | 2 | reexport_named | `./NodesPage` | local | false | yes | web/src/pages/NodesPage.tsx |
| `web/src/pages/index.ts` | 3 | reexport_named | `./XrayPage` | local | false | yes | web/src/pages/XrayPage.tsx |
| `web/src/pages/index.ts` | 4 | reexport_named | `./NotFoundPage` | local | false | yes | web/src/pages/NotFoundPage.tsx |
| `web/src/pages/index.ts` | 5 | reexport_named | `./PlaceholderPage` | local | false | yes | web/src/pages/PlaceholderPage.tsx |
| `web/src/pages/index.ts` | 6 | reexport_type | `./PlaceholderPage` | local | true | yes | web/src/pages/PlaceholderPage.tsx |
| `web/src/pages/NodesPage.tsx` | 6 | import_named | `react-router-dom` | package | false | n/a | n/a |
| `web/src/pages/NodesPage.tsx` | 7 | import_named | `../hooks/useApiData` | local | false | yes | web/src/hooks/useApiData.ts |
| `web/src/pages/NodesPage.tsx` | 8 | import_named | `../api` | local | true | yes | web/src/api/index.ts |
| `web/src/pages/NodesPage.tsx` | 9 | import_named | `../components` | local | false | yes | web/src/components/index.ts |
| `web/src/pages/NotFoundPage.tsx` | 5 | import_named | `react-router-dom` | package | false | n/a | n/a |
| `web/src/pages/NotFoundPage.tsx` | 6 | import_named | `../components` | local | false | yes | web/src/components/index.ts |
| `web/src/pages/PlaceholderPage.tsx` | 7 | import_named | `../components` | local | false | yes | web/src/components/index.ts |
| `web/src/pages/XrayPage.tsx` | 10 | import_named | `react-router-dom` | package | false | n/a | n/a |
| `web/src/pages/XrayPage.tsx` | 11 | import_named | `../hooks/useApiData` | local | false | yes | web/src/hooks/useApiData.ts |
| `web/src/pages/XrayPage.tsx` | 12 | import_named | `../hooks/useWatchTask` | local | false | yes | web/src/hooks/useWatchTask.ts |
| `web/src/pages/XrayPage.tsx` | 13 | import_named | `../hooks/useApiData` | local | false | yes | web/src/hooks/useApiData.ts |
| `web/src/pages/XrayPage.tsx` | 14 | import_named | `../components` | local | false | yes | web/src/components/index.ts |
| `web/vite.config.ts` | 1 | import_named | `vite` | package | false | n/a | n/a |
| `web/vite.config.ts` | 2 | import_default | `@vitejs/plugin-react` | package | false | n/a | n/a |

## Dangling local edges (1)

| file | line | form | specifier | reason | attempted |
|------|------|------|-----------|--------|----------|
| `web/src/main.tsx` | 3 | import_side_effect | `./styles.css` | non_module_asset | `web/src/styles.css` |

## Parse failures

_(none.)_
