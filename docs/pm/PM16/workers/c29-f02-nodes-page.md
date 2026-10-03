# C29-F02 — NodesPage persisted-node-list consumer

- 状态：只读持久 Node 列表已交付；PR #1009 已合并。
- PM / tracking / Worker Issue：PM16 / [#5](https://github.com/wcyws/xui/issues/5) / [#1008](https://github.com/wcyws/xui/issues/1008)
- 原交付 branch / base / target：`pm16/c29-f02-nodes-page` / `17b5a231cd7e2c82fd8c7e37454e9ac39bcbb0f4` / `main`

## 任务

目标：让 production `NodesPage` 通过真实 provider 链展示全部持久化 Node 行：SQLite C01-F10 → C03-F05 `NodeListReader` → C02-F08 `GET /api/v1/nodes` → `restApiClient.listNodes` → `useNodes` → `NodesPage` → browser。

包含的 Function IDs：C29-F02。

输入/输出与调用接口：同源、bodyless、queryless `GET /api/v1/nodes`，每次调用一次；#1817创建成功或用户手动刷新可再次读取。成功 envelope 的每行只映射 `id/alias/host/ssh_port/credential_id/created_at/updated_at`，浏览器可 camelCase，保持 provider 顺序并展示所有持久行。`[]` 必须显示 `No nodes registered.`。

错误：network failure → `phase=network,cause=unreachable`；非法 JSON/envelope/row → `phase=fetch,cause=invalid_response`；合法 backend error envelope 保留 `phase/cause/message` 及适用的 code/request id/details 诊断字段，`cause=backend_error`，不得吞掉或重写成 mock/unavailable。

禁止：retry、polling、fallback、mock fallback、第二 API；不得推导、过滤或展示 online/health/latency/region/Xray version/inbound count/Snapshot/offline。catalog 的“不隐藏离线节点”只解释为不筛除任何持久行。status-rich mock 保留为显式 dev/test/demo negative control，production 不引用 mock。

范围边界：原交付只读持久列表。#1817 在已有页面接入安全凭据创建/选择、持久Node创建/选择、fresh SSH、legacy/变化候选确认、精确Bootstrap和手动exact Task读取；原七字段列表及独立A编辑保持。确认后不自动测试或安装，Task202仅接受，只有关联Task succeeded/completed才称本次管理基础完成。Node detail、复制和状态派生仍未扩；不代表完整 C29-F02 完成。

新增 `NodeOnboarding`/`SSHTrustConfirmation` 消费真实ApiClient；输入失败保留且展示code/request_id，目标切换隔离迟到响应，保留accepted Task原目标。创建表单编辑不修改持久Node；管理动作只用持久ID。编辑安装参数/重新读取清旧完成声明，不自动重放。完整合同与最终真实浏览器/独立VM验收见 [PM02唯一任务](../../PM02/workers/node-onboarding.md)，组件HTTP fixture证明不冒充现场安装。

## 原交付验证证据

以下 npm、contract 和浏览器结果属于原交付版本，本轮文档修复未重跑。原修改路径中的 `web/README.md` 已迁为 [WEB](../WEB.md)，不是当前文件入口。

- 修改路径：`web/src/api/types.ts`、`web/src/api/errors.ts`、`web/src/api/restApiClient.ts`、`web/src/api/mockApiClient.ts`、`web/src/api/mockData.ts`、`web/src/pages/NodesPage.tsx`、`web/README.md`、`web/tests/restApiClient.contract.test.mjs`，以及本 task/PM16 current 文档。
- Fresh checks：`npm ci`、`npm run typecheck`、`npm run build`、`bash web/build-production.sh` 均通过；contract test `node tests/restApiClient.contract.test.mjs` 通过。
- Focused contract proof：两行顺序与七字段、空数组、非法 JSON/envelope/row、network `phase=network,cause=unreachable`、backend `phase=fetch,cause=backend_error` 及 code/request id/details、单次 bodyless/queryless GET 均通过；status-rich response extra 字段未进入 browser DTO。
- Built SPA browser proof：Chrome for Testing 149 对临时同源 API harness 真实渲染两行、`No nodes registered.`、loading/error 分类；真实 Controller/SQLite + embedded built SPA 在 `127.0.0.1:18081/nodes` 渲染数据库中的 `c29-alpha` 与 `c29-zulu` 两行及七列，保持后端 provider ID 顺序。生产 bundle 静态核验无 `mockApiClient`/`mockNodes` 引用。
- Synthetic socket-reset network harness 中 Chromium 对幂等 GET 发生了传输层重试；这是浏览器网络栈行为，应用仅执行一次 `fetch`，由 contract test 的 invocation count 复核。
- 遗留项/blocker：无。为 browser smoke 补装了当前用户环境缺失的 Chromium 运行库，不改变仓库代码或产品行为。

## 原 PM 验收与合并

- PM 独立验收：exact head `ab9081bd`（`ab9081bd148457447a0e36b0a9d0ea570b9797e2`）已通过 review，无代码 finding。
- Fresh 验收：`npm ci`、`npm run typecheck`、`npm run build`、`node tests/restApiClient.contract.test.mjs` 均通过。
- 真实验收：Controller/SQLite + embedded built SPA browser smoke 通过，真实数据库两行节点按七列顺序展示；无 blocker、无 tech debt。
- 生命周期：由 [PR #1009](https://github.com/wcyws/xui/pull/1009) merge 完成，merge SHA `c5b0afe9af1c690a1e16e074e95e01e3e6368cc1`（本轮 fresh GitHub 核验为 MERGED）。

当前 REST 范围见 [WEB](../WEB.md#api-boundary)，领域目标与后续恢复入口见 [PM16 README](../README.md)。
