# WEB-PROD-HONESTY — production no-mock wiring

> **Closed task evidence; not current.** Task-era startup, Role/Session, status, next-step, Zcode and workaround instructions below are inactive. Confirm any retained implementation contract against the PM README, active catalog and current code.

任务：解除 production SPA 隐式 mock honesty blocker

目标：production `AppShell`/`ApiProvider` 不得默认选择 `mockApiClient`；当前真实 REST provider/route/DTO 不存在时，Dashboard、Nodes、Deployments、Xray 只显示明确 `unavailable`，不得显示 fixture。

包含的 Function IDs：无。本任务是 bounded production wiring correction，不完成 C29-F01、C29-F02 或 C29-F10。

输入/输出与调用接口：保持现有 `ApiClient`、`Result<T>`、`ApiError` 和页面 hooks；新增/使用一个无 I/O 的 honest unavailable client 作为 production 默认值。`mockApiClient` 只保留给显式 dev/test/demo 注入。

状态语义：当前只能真实表达 provider/read side 缺失导致的 `unavailable`。不得发明 PM09 telemetry/dashboard endpoint、wire DTO、snapshot/read-model、`ready`/`not-ready` payload。未来 PM09 API 的 `CodeUnavailable` 必须映射 HTTP 503 / `UNAVAILABLE`，由后续 real REST client 映射到同一用户可见 unavailable 流程。

主要代码路径（严格 allowlist）：

- `web/src/api/ApiClient.ts`
- `web/src/api/context.tsx`
- `web/src/api/index.ts`
- `web/src/api/unavailableApiClient.ts`（可新增）
- `web/src/AppShell.tsx`
- `web/src/pages/DashboardPage.tsx`
- `web/src/pages/NodesPage.tsx`
- `web/src/pages/DeploymentsPage.tsx`
- `web/src/pages/XrayPage.tsx`
- `web/README.md`
- `web/package.json`
- `docs/pm/PM16/workers/web-production-honesty-623.md`

需要保持的错误/日志行为：expected absence 通过 `Result` 返回结构化 `ApiError`，页面复用 `ErrorBlock`；不抛 raw error，不回退 mock，不新增 retry/backoff/polling/timer。

Reference：无。

完成证明：fresh `npm ci`、`npm run typecheck`、`npm run build`；source assertions 证明 production wiring 不 import/select `mockApiClient`、显式 mock export 仍存在、生产可见文案无 `mock data`；`git diff --check`；strict allowlist。

修改链路：`AppShell -> ApiProvider default -> unavailable ApiClient -> existing hooks/useAsync -> ErrorBlock`，所有 data 分支保持 `null`，因此无 fixture 渲染。

GitHub：PM tracking #5；实现 Issue #623；唯一 PR 已创建为 [#624](https://github.com/wcyws/xui/pull/624)，target `main`。

不在本任务处理：real REST transport、credential UI、Node create UI、Node list/detail route、PM09 provider/readiness、telemetry/dashboard route/DTO、HTTP/process lifecycle、backend/router、测试矩阵。

## Completion evidence

- Production wiring: `ApiProvider` defaults to the no-I/O `unavailableApiClient`; `AppShell` does not select `mockApiClient`; all unavailable reads return structured `Result<ApiError>` failures and no fixture data. `mockApiClient` remains an explicit public injection export.
- User-visible behavior: the shell and Dashboard, Nodes, Deployments, and Xray pages no longer claim `mock data`; unavailable reads flow through the existing hooks and `ErrorBlock` path.
- Fresh install: from `web/`, `npm ci` passed (`added 74 packages`; npm reported the existing audit result of 5 vulnerabilities and an esbuild install-script warning).
- `npm run typecheck`: PASS.
- `npm run build`: PASS (Vite transformed 58 modules and emitted the production bundle).
- Source assertions: PASS — production wiring has no `mockApiClient` reference, the explicit mock export remains, unavailable default/error wiring is present, user-facing mock labels are absent, and the unavailable client adds no fetch/timer/retry/backoff/poll behavior.
- `git diff --check`: PASS.
- Strict allowlist: PASS — only the listed Worker paths changed, including the allowed new `web/src/api/unavailableApiClient.ts`.
- Standards review: PASS with no hard findings; the only noted Fowler smell was a non-actionable repeated adapter method shape in the unavailable client.
- Implementation commit: `5100131dc587889676136daea8253896c1188a8b`.
- Pull request: [#624](https://github.com/wcyws/xui/pull/624), draft, base `main`, head `codex/pm16-web-production-honesty-623`; closes #623 and tracks #5.

## PM16 fixed-head acceptance

- PM independently accepted code head `5100131dc587889676136daea8253896c1188a8b` and Worker evidence head `9649796468194dc19147c9d81bbcbe1a2eeb0f54` with no finding.
- Fresh PM reproduction: 13-path allowlist, `git diff --check`, `npm ci`, `npm run typecheck`, `npm run build` (58 modules), and focused no-mock/no-I/O source assertions all PASS.
- Real-browser Playwright snapshots of Dashboard, Nodes, Deployments, and Xray show `API unavailable` / `Network/unreachable` alerts and no fixture/mock label.
- Real REST transport remains blocked on the PM09 exact method/path, ready/not-ready wire DTO, and HTTP 503 `UNAVAILABLE` response contract; this slice does not invent them.
