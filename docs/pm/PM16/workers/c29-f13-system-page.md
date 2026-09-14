# C29-F13 — SystemPage(nodeID)

- PM：PM16；tracking [#5](https://github.com/wcyws/xui/issues/5)；Worker Issue [#1094](https://github.com/wcyws/xui/issues/1094)
- branch：`pm16/C29-F13-system-page`；source base：`09059a7476a74d70a049ba96361c72664398b184`；PR target：`main`

## 目标与合同

把 production `/system` 占位页替换为可用内核只读展示。页面先通过既有 `listNodes()` 获取持久 Node 列表并要求用户明确选择 Node；未选择时不请求内核。每次选择变化或手动 Refresh，恰好一次 bodyless/queryless `GET /api/v1/nodes/{encodeURIComponent(nodeID)}/system/kernels`。

成功响应按 backend 顺序显示且仅显示 `name`、`version`、`architecture`；合法空数组显示明确空状态。loading、backend error、network failure、非法 JSON/envelope/row 都必须可见；合法 backend error 的 `code`、`message`、`request_id`、可选 `details` 沿既有 structured error boundary 保留。production 默认仍为同源 REST；mock 仅允许显式 dev/test/demo 注入，无 fallback。

调用与数据链：`SystemPage → useNodes/restApiClient.listNodes → GET /api/v1/nodes`；选择或刷新后 `SystemPage → useAvailableKernels/restApiClient.listAvailableKernels → GET /api/v1/nodes/{encoded-id}/system/kernels → C02-F50 → C25-F04 → C05-F04`。

## 允许路径

- `web/src/api/types.ts`
- `web/src/api/ApiClient.ts`
- `web/src/api/restApiClient.ts`
- `web/src/api/unavailableApiClient.ts`
- `web/src/api/mockApiClient.ts`
- `web/src/hooks/useApiData.ts`
- `web/src/pages/SystemPage.tsx`
- `web/src/pages/index.ts`
- `web/src/App.tsx`
- `web/src/styles.css`（仅必要）
- `web/tests/restApiClient.contract.test.mjs`
- `web/tests/SystemPage.component.test.mjs`
- `web/README.md`
- `docs/pm/PM16/README.md`
- `docs/pm/PM16/workers/c29-f13-system-page.md`

除此全部禁止，尤其 Go/backend、catalog/core、package/lockfile、其他页面。

## 验证与边界

- `cd web && npm ci`
- `cd web && npm run typecheck`
- `cd web && npm run build`
- focused REST contract test 与 `web/tests/SystemPage.component.test.mjs`
- 核对请求次数、encoded path、GET 无 body/query、后端顺序、非 nil 空数组、错误状态、production 无 mock fallback、页面无操作按钮。
- `git diff --check` 与 changed-path allowlist audit。

不处理：内核安装、系统升级、重启、命令执行、轮询、retry、cache、后端或 catalog/core、依赖升级、无关测试/安全/覆盖率。明确允许但尚未完成的技术债：无。

## 文档与恢复

启动按 [docs/README 唯一链](../../../README.md#唯一启动链)及 [PM/Worker 路由](../../../routes/PM_INDEX.md)执行；按相关性读取本任务与直接依赖。模型、权限、实际 assigned cwd、自有配置认证和 Git/GitHub 生命周期统一按 [DELIVERY](../../../core/DELIVERY.md#role-模型与-session-生命周期)及 [GITHUB](../../../core/GITHUB.md)核验，不沿用旧账号、目录或 Session 指令。

维护允许路径内的接口与证据；跨 owner 冲突给 PM 精确定位，不补造业务语义。

## Worker 证据（2026-09-06）

- Fresh frozen task head：`515981e2e54665a5b70d291aeee7050d8f474f2d`；task source base：`09059a7476a74d70a049ba96361c72664398b184`（`origin/main`）。两者分别表示冻结任务起点与源基线，不是同一 commit。
- Assigned independent App worktree 已切换到 `pm16/C29-F13-system-page`，跟踪 `origin/pm16/C29-F13-system-page`；当前 handoff head 为 `6edaf639631624d523f6c989372942fed46ddc01`；实现仅触及本文件声明的 allowlist。
- 实现链：`SystemPage → useNodes → ApiClient.listNodes → restApiClient.listNodes → GET /api/v1/nodes`；明确选择或 Refresh 后 `SystemPage → useAvailableKernels → ApiClient.listAvailableKernels → restApiClient.listAvailableKernels → GET /api/v1/nodes/{encodeURIComponent(nodeID)}/system/kernels`。生产 `ApiProvider` 仍默认 REST，无 mock fallback；页面仅有只读 Refresh，无安装、升级、重启或命令按钮。
- Exact implementation commit：`af4a0b1cfda5ef89dffcd4c10feb9bf43c46a9d9`；唯一 PR：[#1095](https://github.com/wcyws/xui/pull/1095)，目标 `main`，已关联 Worker Issue #1094 与 PM tracking #5，未合并。
- 验证：`npm ci`、`npm run typecheck`、`npm run build`、`node tests/restApiClient.contract.test.mjs`、`node tests/SystemPage.component.test.mjs`、`git diff --check` 与 changed-path allowlist audit 均通过。component test 覆盖 SSR loading/empty/error/success 视图与未选择时零 kernel 请求；未引入 browser test dependency。遗留项：无。
