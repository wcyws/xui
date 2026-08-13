# ZSB-B23 — Web exported declaration index

- Task ID: `ZSB-B23`
- Kind: web-exported-declaration-index
- Source base (read-only): `f6f51dc66ed19dd08b32d64231741a7752e895d3`
- Input scope: export declarations in tracked web/** .ts/.tsx/.js/.jsx modules (parsed at source_base)
- Parser: comment-strip-statement-scan (node dependency-free)

## Counts

Total exports: **91**

By category: default=1, named_declaration=68, reexport=22

By kind: const=14, default=1, function=25, interface=21, named_from=14, type=8, type_from=8

## Exports (91)

| file | line | category | kind | name / bindings | from |
|------|------|----------|------|-----------------|------|
| `web/src/api/ApiClient.ts` | 27 | named_declaration | interface | TaskObserver |  |
| `web/src/api/ApiClient.ts` | 34 | named_declaration | interface | ApiClient |  |
| `web/src/api/ApiClient.ts` | 56 | named_declaration | const | isOk |  |
| `web/src/api/ApiClient.ts` | 57 | named_declaration | const | isErr |  |
| `web/src/api/context.tsx` | 15 | named_declaration | interface | ApiProviderProps |  |
| `web/src/api/context.tsx` | 24 | named_declaration | function | ApiProvider |  |
| `web/src/api/context.tsx` | 29 | named_declaration | function | useApiClient |  |
| `web/src/api/errors.ts` | 11 | named_declaration | type | ApiErrorPhase |  |
| `web/src/api/errors.ts` | 19 | named_declaration | type | ApiErrorCause |  |
| `web/src/api/errors.ts` | 29 | named_declaration | interface | ApiError |  |
| `web/src/api/errors.ts` | 41 | named_declaration | type | Result |  |
| `web/src/api/errors.ts` | 46 | named_declaration | const | ok |  |
| `web/src/api/errors.ts` | 48 | named_declaration | const | err |  |
| `web/src/api/index.ts` | 5 | reexport | type_from | ApiClient(type), TaskObserver(type) | `./ApiClient` |
| `web/src/api/index.ts` | 9 | reexport | named_from | isOk, isErr | `./ApiClient` |
| `web/src/api/index.ts` | 10 | reexport | type_from | ApiError(type), ApiErrorCause(type), ApiErrorPhase(type), Result(type) | `./errors` |
| `web/src/api/index.ts` | 16 | reexport | named_from | err, ok | `./errors` |
| `web/src/api/index.ts` | 17 | reexport | type_from | DashboardSummary(type), InboundSummary(type), NodeDetail(type), NodeHealth(type), NodeSummary(type), OutboundSummary(type), Task(type), TaskKind(type), TaskLogEntry(type), TaskPhase(type), TaskPhaseStatus(type), TaskState(type), XrayConfigSnapshot(type) | `./types` |
| `web/src/api/index.ts` | 32 | reexport | named_from | mockApiClient | `./mockApiClient` |
| `web/src/api/index.ts` | 33 | reexport | named_from | ApiProvider, useApiClient | `./context` |
| `web/src/api/mockApiClient.ts` | 273 | named_declaration | const | mockApiClient |  |
| `web/src/api/mockData.ts` | 18 | named_declaration | const | MOCK_NOW |  |
| `web/src/api/mockData.ts` | 20 | named_declaration | const | mockNodes |  |
| `web/src/api/mockData.ts` | 59 | named_declaration | const | mockNodeDetails |  |
| `web/src/api/mockData.ts` | 77 | named_declaration | const | mockXrayConfigs |  |
| `web/src/api/mockData.ts` | 129 | named_declaration | const | mockRunningTask |  |
| `web/src/api/mockData.ts` | 164 | named_declaration | const | mockSucceededTask |  |
| `web/src/api/mockData.ts` | 206 | named_declaration | const | mockFailedTask |  |
| `web/src/api/mockData.ts` | 241 | named_declaration | const | mockTasks |  |
| `web/src/api/mockData.ts` | 243 | named_declaration | const | mockDashboardSummary |  |
| `web/src/api/types.ts` | 15 | named_declaration | type | TaskPhaseStatus |  |
| `web/src/api/types.ts` | 22 | named_declaration | interface | TaskPhase |  |
| `web/src/api/types.ts` | 37 | named_declaration | type | TaskKind |  |
| `web/src/api/types.ts` | 45 | named_declaration | type | TaskState |  |
| `web/src/api/types.ts` | 47 | named_declaration | interface | TaskLogEntry |  |
| `web/src/api/types.ts` | 56 | named_declaration | interface | Task |  |
| `web/src/api/types.ts` | 71 | named_declaration | type | NodeHealth |  |
| `web/src/api/types.ts` | 73 | named_declaration | interface | NodeSummary |  |
| `web/src/api/types.ts` | 91 | named_declaration | interface | NodeDetail |  |
| `web/src/api/types.ts` | 98 | named_declaration | interface | InboundSummary |  |
| `web/src/api/types.ts` | 109 | named_declaration | interface | OutboundSummary |  |
| `web/src/api/types.ts` | 120 | named_declaration | interface | XrayConfigSnapshot |  |
| `web/src/api/types.ts` | 134 | named_declaration | interface | DashboardSummary |  |
| `web/src/App.tsx` | 32 | named_declaration | function | App |  |
| `web/src/AppShell.tsx` | 26 | named_declaration | function | AppShell |  |
| `web/src/components/Common.tsx` | 5 | named_declaration | function | Spinner |  |
| `web/src/components/Common.tsx` | 14 | named_declaration | function | EmptyState |  |
| `web/src/components/Common.tsx` | 18 | named_declaration | function | PageHeader |  |
| `web/src/components/Common.tsx` | 38 | named_declaration | function | Pill |  |
| `web/src/components/Errors.tsx` | 30 | named_declaration | interface | ErrorBlockProps |  |
| `web/src/components/Errors.tsx` | 36 | named_declaration | function | ErrorBlock |  |
| `web/src/components/Errors.tsx` | 57 | named_declaration | interface | ErrorListProps |  |
| `web/src/components/Errors.tsx` | 62 | named_declaration | function | ErrorList |  |
| `web/src/components/index.ts` | 1 | reexport | named_from | ErrorBlock, ErrorList | `./Errors` |
| `web/src/components/index.ts` | 2 | reexport | type_from | ErrorBlockProps(type), ErrorListProps(type) | `./Errors` |
| `web/src/components/index.ts` | 3 | reexport | named_from | Logs | `./Logs` |
| `web/src/components/index.ts` | 4 | reexport | type_from | LogsProps(type) | `./Logs` |
| `web/src/components/index.ts` | 5 | reexport | named_from | TaskPhases | `./TaskPhases` |
| `web/src/components/index.ts` | 6 | reexport | type_from | TaskPhasesProps(type) | `./TaskPhases` |
| `web/src/components/index.ts` | 7 | reexport | named_from | TaskCard | `./TaskCard` |
| `web/src/components/index.ts` | 8 | reexport | type_from | TaskCardProps(type) | `./TaskCard` |
| `web/src/components/index.ts` | 9 | reexport | named_from | EmptyState, PageHeader, Pill, Spinner | `./Common` |
| `web/src/components/Logs.tsx` | 15 | named_declaration | interface | LogsProps |  |
| `web/src/components/Logs.tsx` | 22 | named_declaration | function | Logs |  |
| `web/src/components/TaskCard.tsx` | 26 | named_declaration | interface | TaskCardProps |  |
| `web/src/components/TaskCard.tsx` | 32 | named_declaration | function | TaskCard |  |
| `web/src/components/TaskPhases.tsx` | 40 | named_declaration | interface | TaskPhasesProps |  |
| `web/src/components/TaskPhases.tsx` | 44 | named_declaration | function | TaskPhases |  |
| `web/src/hooks/useApiData.ts` | 16 | named_declaration | function | useDashboardSummary |  |
| `web/src/hooks/useApiData.ts` | 21 | named_declaration | function | useNodes |  |
| `web/src/hooks/useApiData.ts` | 26 | named_declaration | function | useNode |  |
| `web/src/hooks/useApiData.ts` | 40 | named_declaration | function | useXrayConfig |  |
| `web/src/hooks/useApiData.ts` | 52 | named_declaration | function | useTasks |  |
| `web/src/hooks/useAsync.ts` | 11 | named_declaration | interface | AsyncState |  |
| `web/src/hooks/useAsync.ts` | 17 | named_declaration | type | AsyncFetcher |  |
| `web/src/hooks/useAsync.ts` | 24 | named_declaration | function | useAsync |  |
| `web/src/hooks/useWatchTask.ts` | 10 | named_declaration | interface | WatchTaskState |  |
| `web/src/hooks/useWatchTask.ts` | 16 | named_declaration | function | useWatchTask |  |
| `web/src/pages/DashboardPage.tsx` | 20 | named_declaration | function | DashboardPage |  |
| `web/src/pages/index.ts` | 1 | reexport | named_from | DashboardPage | `./DashboardPage` |
| `web/src/pages/index.ts` | 2 | reexport | named_from | NodesPage | `./NodesPage` |
| `web/src/pages/index.ts` | 3 | reexport | named_from | XrayPage | `./XrayPage` |
| `web/src/pages/index.ts` | 4 | reexport | named_from | NotFoundPage | `./NotFoundPage` |
| `web/src/pages/index.ts` | 5 | reexport | named_from | PlaceholderPage | `./PlaceholderPage` |
| `web/src/pages/index.ts` | 6 | reexport | type_from | PlaceholderPageProps(type) | `./PlaceholderPage` |
| `web/src/pages/NodesPage.tsx` | 17 | named_declaration | function | NodesPage |  |
| `web/src/pages/NotFoundPage.tsx` | 8 | named_declaration | function | NotFoundPage |  |
| `web/src/pages/PlaceholderPage.tsx` | 9 | named_declaration | interface | PlaceholderPageProps |  |
| `web/src/pages/PlaceholderPage.tsx` | 15 | named_declaration | function | PlaceholderPage |  |
| `web/src/pages/XrayPage.tsx` | 20 | named_declaration | function | XrayPage |  |
| `web/vite.config.ts` | 5 | default | default | default(defineConfig …) |  |

## Parse failures

_(none.)_
