# C29-F02 — NodesPage persisted-node-list consumer

- 状态：PM accepted / merge-ready。
- 正式 task/session：`01a05501-f455-7113-875b-32dc9d6dbb2e`（host `remote-ssh-codex-managed:wcyws`，独立可见、可恢复；`gpt-5.6-luna` / `max`）。
- Active gate（fresh）：`USER=wcyws`、`uid=1001`、`HOME=/home/wcyws`、`CODEX_HOME=/home/wcyws/.codex`；cwd 为本 worktree；branch `pm16/c29-f02-nodes-page`；HEAD `e7d8d35553742772c75a5051d5e71b029178ff50`，包含源基线 `17b5a231cd7e2c82fd8c7e37454e9ac39bcbb0f4`；filesystem unrestricted、approval disabled；sudo/root 能力与 GitHub wcyws auth 已核验。
- PM / tracking / Worker Issue：PM16 / [#5](https://github.com/wcyws/xui/issues/5) / [#1008](https://github.com/wcyws/xui/issues/1008)
- branch / base / target：`pm16/c29-f02-nodes-page` / `17b5a231cd7e2c82fd8c7e37454e9ac39bcbb0f4` / `main`

## 任务

目标：让 production `NodesPage` 通过真实 provider 链展示全部持久化 Node 行：SQLite C01-F10 → C03-F05 `NodeListReader` → C02-F08 `GET /api/v1/nodes` → `restApiClient.listNodes` → `useNodes` → `NodesPage` → browser。

包含的 Function IDs：C29-F02。

输入/输出与调用接口：同源、bodyless、queryless `GET /api/v1/nodes`，恰好一次。成功 envelope 的每行只映射 `id/alias/host/ssh_port/credential_id/created_at/updated_at`，浏览器可 camelCase，保持 provider 顺序并展示所有持久行。`[]` 必须显示 `No nodes registered.`。

错误：network failure → `phase=network,cause=unreachable`；非法 JSON/envelope/row → `phase=fetch,cause=invalid_response`；合法 backend error envelope 保留 `phase/cause/message` 及适用的 code/request id/details 诊断字段，`cause=backend_error`，不得吞掉或重写成 mock/unavailable。

禁止：retry、polling、fallback、mock fallback、第二 API；不得推导、过滤或展示 online/health/latency/region/Xray version/inbound count/Snapshot/offline。catalog 的“不隐藏离线节点”只解释为不筛除任何持久行。status-rich mock 保留为显式 dev/test/demo negative control，production 不引用 mock。

允许修改的代码路径：

- `web/src/api/types.ts`
- `web/src/api/ApiClient.ts`
- `web/src/api/restApiClient.ts`
- `web/src/api/unavailableApiClient.ts`
- `web/src/api/mockApiClient.ts`
- `web/src/api/mockData.ts`
- `web/src/api/index.ts`
- `web/src/hooks/useApiData.ts`
- `web/src/pages/NodesPage.tsx`
- `web/README.md`
- 为证明 frozen contract 必需的精确 web 测试文件

允许修改的文档路径：本文件、`docs/pm/PM16/README.md`。Worker 不改 tracking Issue；PM 负责 GitHub 生命周期。

不在本任务处理：任何 Go/backend、Dashboard、Node detail、Xray、catalog；C03-F05/C02-F08 filter/sort/Snapshot/DecodeJSON/C01-F36 漂移；覆盖率、安全或无关矩阵；额外抽象与相邻功能。

完成证据：fresh `npm ci`、`npm run typecheck`、`npm run build`；动态两行顺序与七字段、`[]`、loading、network、合法 backend error、malformed JSON/envelope/row、status-rich mock negative control、production 不引用 mock且只发一次 GET；真实 Controller/SQLite + built SPA browser smoke。测试只证明本功能。

修改链路、调用关系与数据流闭环：必须从真实 HTTP response 到 browser DOM 可复查；不得以 fixture、静态 HTML 或 source assertion 代替真实 smoke。

明确允许但尚未完成的技术债及退出条件：无。

## Ready handoff evidence

- 修改路径：`web/src/api/types.ts`、`web/src/api/errors.ts`、`web/src/api/restApiClient.ts`、`web/src/api/mockApiClient.ts`、`web/src/api/mockData.ts`、`web/src/pages/NodesPage.tsx`、`web/README.md`、`web/tests/restApiClient.contract.test.mjs`，以及本 task/PM16 current 文档。
- Fresh checks：`npm ci`、`npm run typecheck`、`npm run build`、`bash web/build-production.sh` 均通过；contract test `node tests/restApiClient.contract.test.mjs` 通过。
- Focused contract proof：两行顺序与七字段、空数组、非法 JSON/envelope/row、network `phase=network,cause=unreachable`、backend `phase=fetch,cause=backend_error` 及 code/request id/details、单次 bodyless/queryless GET 均通过；status-rich response extra 字段未进入 browser DTO。
- Built SPA browser proof：Chrome for Testing 149 对临时同源 API harness 真实渲染两行、`No nodes registered.`、loading/error 分类；真实 Controller/SQLite + embedded built SPA 在 `127.0.0.1:18081/nodes` 渲染数据库中的 `c29-alpha` 与 `c29-zulu` 两行及七列，保持后端 provider ID 顺序。生产 bundle 静态核验无 `mockApiClient`/`mockNodes` 引用。
- Synthetic socket-reset network harness 中 Chromium 对幂等 GET 发生了传输层重试；这是浏览器网络栈行为，应用仅执行一次 `fetch`，由 contract test 的 invocation count 复核。
- 遗留项/blocker：无。为 browser smoke 补装了当前用户环境缺失的 Chromium 运行库，不改变仓库代码或产品行为。

## PM acceptance / merge-ready

- PM 独立验收：exact head `ab9081bd`（`ab9081bd148457447a0e36b0a9d0ea570b9797e2`）已通过 review，无代码 finding。
- Fresh 验收：`npm ci`、`npm run typecheck`、`npm run build`、`node tests/restApiClient.contract.test.mjs` 均通过。
- 真实验收：Controller/SQLite + embedded built SPA browser smoke 通过，真实数据库两行节点按七列顺序展示；无 blocker、无 tech debt。
- 生命周期：由 [PR #1009](https://github.com/wcyws/xui/pull/1009) merge 完成；此处不伪造 merge SHA。

文档整理：Ready handoff 前把本文件和 PM16 README 更新为准确 current/证据；无追溯价值的旧文字直接修正，不创建额外计划文档。

上下文规则：遵守 `docs/README.md` 唯一启动链；Worker 只读本 task、目标代码和关联 Issue/PR，不递归读取 docs，历史对象无。

文档冲突：catalog 的状态语义与当前持久 DTO 漂移已由 frozen contract 裁决为“不筛除任何持久行”，本任务不改 catalog、不发明状态；其他冲突立即报 PM。

Zcode：Worker 不读取、管理或等待；发现候选只向 PM 返回短标记。
