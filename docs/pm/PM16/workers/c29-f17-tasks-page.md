# C29-F17 — TasksPage()

## 已交付范围

- PM：PM16；tracking [#5](https://github.com/wcyws/xui/issues/5)；Function Issue
  [#1138](https://github.com/wcyws/xui/issues/1138)。
- 原交付 Base：`475b92ab462b30a25b079b42bd1d51684dbec574` (`origin/main`)；原分支
  `pm16/c29-f17-tasks-page`；PR target `main`。
- Provider/consumer：PM16 `C29-F17` consumer → PM00 `C02-F76 HandleListTasks` provider；只消费现有 DTO，不重解释 provider。

## Goal and frozen contract

- 新增独立 `/tasks` 页面，不放入 Dashboard 或 Deployments。
- 固定请求 `GET /api/v1/tasks?limit=20`，production 不得 mock fallback。
- Task wire 九字段原样消费：`id`、`kind`、`node_id`、`status`、`phase`、`progress`、`payload`、
  `created_at`、`updated_at`。
- 主列表依次展示 `kind`、`node_id`（`null` 显示 `—`）、`status`、`phase`、原始整数 `progress`、
  `updated_at`、`created_at`、`id`；详情抽屉展示完整九字段。
- `payload` 只作为 opaque JSON 详情，不合成 `target`/`global`、百分比、phases、logs 或 `canceled`。
- 首版不做分页器或固定 20 条上的假分页。
- 普通 `TaskRecord` 与既有 rich/mock `Task` 分离；不重解释 Deployments/Dashboard 的语义。rich `listTasks/getTask/watchTask` 的生产 provider 仍 unavailable，阶段/日志和 stream 目标未完成。

## 原交付证据

以下 RED→GREEN、构建和 component 结果对应原交付版本；本轮仅修文档，未重跑产品测试。

- Worker implementation commits: `99bbf0a` (REST consumer) and `b066fd7`
  (TasksPage view, hook, route, navigation, styles, and component test).
- Actual Worker paths: `web/src/api/ApiClient.ts`, `web/src/api/index.ts`,
  `web/src/api/mockApiClient.ts`, `web/src/api/restApiClient.ts`,
  `web/src/api/types.ts`, `web/src/api/unavailableApiClient.ts`,
  `web/src/hooks/useApiData.ts`, `web/src/pages/TasksPage.tsx`,
  `web/src/pages/index.ts`, `web/src/App.tsx`, `web/src/AppShell.tsx`,
  `web/src/styles.css`, `web/tests/restApiClient.contract.test.mjs`, and
  `web/tests/TasksPage.component.test.mjs`, plus the test-only
  `web/package.json` and `web/package-lock.json` React renderer dependency.
- RED → GREEN:
  1. REST contract RED was `restApiClient.listTaskRecords is not a function`;
     GREEN proves the exact `GET /api/v1/tasks?limit=20`, nine-field output,
     opaque payload, backend error, and network failure.
  2. Public view RED was the missing `TasksPage.tsx` module; GREEN proves the
    required eight-field list order, loading, failure, detail drawer, null
    node display, raw integer progress, and opaque payload. A public
    `TasksPage` integration path then proves failure → public Refresh →
    successful recovery through `useTaskRecords`; Refresh increments the hook
    dependency key and clears selection.
- Call/data flow: `/tasks` → `TasksPage` → `useTaskRecords(refreshKey)` →
  `ApiClient.listTaskRecords()` → `restApiClient` → same-origin provider
  `GET /api/v1/tasks?limit=20`; the existing rich `listTasks()` path remains
  unavailable in production for rich Task consumers. The added API method is
  the minimum shared seam needed to keep those semantics separate.
- PM16 repair on the same Worker/PR: the REST contract now includes a queued
  record with `phase: ""`. RED reproduced `invalid_response`; the GREEN fix
  changes only the phase check to require a string while allowing empty phase.
  No unrelated wire validation or provider behavior changed.
- Validation: fresh `npm ci`; `npm run typecheck`; `npm run build` (61 modules);
  `node web/tests/restApiClient.contract.test.mjs`; `node
  web/tests/SystemPage.component.test.mjs`; `node
  web/tests/TasksPage.component.test.mjs`; and `git diff --check` all pass.
- Production has no mock fallback, no pagination control, and no synthesized
  target/global/percentage/phases/logs/canceled fields. Provider/backend,
  Dashboard, Deployments, schema, and Go paths were not changed.
- PR: [#1140](https://github.com/wcyws/xui/pull/1140), target `main`, associates
  #1138 and #5. PM16 accepted implementation/repair head
  `1face65b7bddf6c06f979f04eeb61d4e0f54617c` after Standards review had no
  findings and the sole Spec finding (provider-valid empty phase) was repaired
  on the same Worker/PR and independently revalidated. Remaining debt within this bounded subset: none.
- PR #1140 已合并，merge SHA `f357e0e69997d10935886ff9e29ac3d8934e36bb`（本轮 fresh GitHub 核验为 MERGED）。

当前四条 REST 及领域目标见 [WEB](../WEB.md#api-boundary) 和 [PM16 README](../README.md)。
