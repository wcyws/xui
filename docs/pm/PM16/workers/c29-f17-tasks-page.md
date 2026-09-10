# C29-F17 — TasksPage()

## Current task

- PM：PM16；tracking [#5](https://github.com/wcyws/xui/issues/5)；Function Issue
  [#1138](https://github.com/wcyws/xui/issues/1138)。
- Base：`475b92ab462b30a25b079b42bd1d51684dbec574` (`origin/main`)；唯一分支
  `pm16/c29-f17-tasks-page`；PR target `main`。
- Provider/consumer：PM16 `C29-F17` consumer → PM00 `C02-F76 HandleListTasks` provider。不得修改或重解释
  provider；发现 live contract 冲突立即停止受影响链并向 PM16 报精确证据。

## Goal and frozen contract

- 新增独立 `/tasks` 页面，不放入 Dashboard 或 Deployments。
- 固定请求 `GET /api/v1/tasks?limit=20`，production 不得 mock fallback。
- Task wire 九字段原样消费：`id`、`kind`、`node_id`、`status`、`phase`、`progress`、`payload`、
  `created_at`、`updated_at`。
- 主列表依次展示 `kind`、`node_id`（`null` 显示 `—`）、`status`、`phase`、原始整数 `progress`、
  `updated_at`、`created_at`、`id`；详情抽屉展示完整九字段。
- `payload` 只作为 opaque JSON 详情，不合成 `target`/`global`、百分比、phases、logs 或 `canceled`。
- 首版不做分页器或固定 20 条上的假分页。
- 用 public component/Hook/REST consumer 的最小行为测试证明 API success、failure、loading 与刷新恢复；
  先 RED 后 GREEN。既有 rich/mock `Task`、Deployments/Dashboard 语义不得被 C29-F17 重解释；若必须扩展
  `web/` 共享 API seam，保持最小并在 handoff 说明理由。

## Allowed paths

- `docs/pm/PM16/workers/c29-f17-tasks-page.md`
- `web/` 内 C29-F17 所需的最小既有 app/router/API/types/features/tasks/样式/测试/package 文件

Worker 不修改 PM16 README 或 tracking Issue；这些由 PM16 owning。

## Forbidden scope

- `docs/core/**`、`docs/user/**`、`docs/routes/**`、`docs/catalog/**`、其他 PM 文档
- 所有 Go/backend、C02-F76 provider、schema/migration、Reference 源码、其他 Role worktree
- Dashboard/Deployments 产品语义、无需求抽象/配置/兜底/分页/派生字段

## Startup and fresh gate

Worker 从 `docs/README.md` 开始，完整读取 `docs/user/USER_REQUIREMENTS.md`、
`docs/core/DELIVERY.md`、`docs/core/GITHUB.md`，然后完整读取本文件作为唯一 Worker current。普通 Worker
不读取、管理或等待 Zcode，发现合格候选只向 PM16 返回短标记。历史默认不读；仅本 current 明确不足或
冲突时按入口精确路由一份证据。

实现前向 PM16 返回 fresh gate：task/session ID、模型/reasoning、runtime、真实用户/uid/HOME/CODEX_HOME/
root capability、filesystem/approval、cwd/独立 worktree、branch/clean、HEAD/base/origin/main、GitHub账号，
以及 Issue/PR/branch/code/catalog/path conflict。必须 fetch，以本任务 branch 中记录的 fresh origin/main 基线
核验；若 drift 或存在第二 Worker/Issue/PR/branch，保全现场并先报 PM16。

## Evidence and documentation responsibility

- Worker 是唯一正式实现者，固定 `gpt-5.6-luna/max`；PM16 是唯一联系人和验收者。
- 修改本文件记录实际 changed paths、RED→GREEN、typecheck/build/focused test、调用/数据流、commit/PR、
  遗留（无则写无）。同一事实只在 owning canonical 展开；完全作废内容删除；Git/Issue/PR 可恢复的普通
  生命周期不复制成历史。
- Ready 前核对允许路径、调用关系、失败语义、production 无 mock fallback、无 fake pagination/派生字段，
  并创建唯一 PR 关联 #1138 与 #5。不要合并；向 PM16 返回 exact head 和短证据包。

## Handoff evidence

- Formal Worker Session: `01a08bd3-b274-7322-97fc-dd7ee28f3be8` (`gpt-5.6-luna/max`).
- Fresh implementation gate: after `git fetch origin`, `HEAD` and
  `origin/pm16/c29-f17-tasks-page` were both
  `7d72f7026e411bd6382c39faa749c5efd7a15e15`, with
  `475b92ab462b30a25b079b42bd1d51684dbec574` as an ancestor. The PM-owned
  Active Worker README commit was preserved; the Worker did not modify that file.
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
  unchanged for Deployments/Dashboard/Xray consumers. The added API method is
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
  on the same Worker/PR and independently revalidated. Remaining debt: none.
