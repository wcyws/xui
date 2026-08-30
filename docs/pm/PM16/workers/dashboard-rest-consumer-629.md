# PM16 Worker — Dashboard REST consumer (#629)

> **Closed task evidence; not current.** Task-era startup, Role/Session, status, next-step, Zcode and workaround instructions below are inactive. Confirm any retained implementation contract against the PM README, active catalog and current code.

任务：在 PM16 ownership 内消费唯一已合入的 Dashboard summary REST contract。

目标：production Dashboard 只显示该合同真实证明的 readiness、provenance 和 freshness；所有不可用或非法响应均诚实显示 unavailable，且没有 mock fallback 或旧 fixture counts。

包含的 Function IDs：`C29-F01` bounded slice；本任务不完成目录中尚无可信 DTO 支持的节点卡、总体流量或最近任务责任。

基线与上游：

- source baseline：`origin/main=e56b93445e7c5dfc731a66c8a2e035a177a94da1`
- PM09：Issue #625 / PR #626，merge `60ef5c7b4ab73c1a1a8fbb33a7caa97a3726e0f4`
- PM00：Issue #627 / PR #628，merge `e56b93445e7c5dfc731a66c8a2e035a177a94da1`
- tracking：#5；implementation：#629
- PM task/session：`01a01e87-9be2-73b0-a538-145d749cd363`，`gpt-5.6-sol / medium`，root/full access
- Worker task/session：`01a01e8b-ba84-79f1-9ecb-32b1de99879b`；worktree `/root/.codex/worktrees/56d6/xui`；固定 `gpt-5.6-luna / max`；root/full access；`HOME=/root`、`CODEX_HOME=/root/.codex`；GitHub `wcyws`；source branch `codex/pm16-dashboard-rest-consumer-629`；source head `2ea6860`

输入/输出与调用接口：

- 唯一 I/O：同源 `GET /api/v1/dashboard/summary`。
- 200 common envelope：`ok:true`、非空 `request_id`、`data={state:"ready"|"not_ready",generated_at,source:{kind:"persisted_node_snapshots",observed_at}}`。
- 503 common envelope：`ok:false`、非空 `request_id`、`error={code:"UNAVAILABLE",message,...}`。
- browser DTO 只包含 `state`、`generatedAt`、`source.kind`、`source.observedAt`；wire snake_case 在 REST client 精确转换，不改上游合同。
- `ApiProvider` production 默认使用 REST client；`mockApiClient` 只允许显式 dev/test/demo 注入。
- REST client 的其他现有方法全部继续委托 `unavailableApiClient`，不得对不存在 route 发请求。

状态与错误语义：

- 200 `ready`：显示 `Ready`、生成时间、`persisted_node_snapshots` 和 observed time。
- 200 `not_ready`：显示 `Not ready` 和同样 provenance/freshness；不得转成 unavailable。
- 503 `UNAVAILABLE`、network/unreachable、malformed JSON/envelope、非法 state/timestamp、非可信 source kind：显示 `Dashboard unavailable`，不显示 summary 数据。
- Dashboard 不再调用 tasks API，也不显示 node/task/traffic/inbound/certificate/slot/client/quota counts。
- Nodes、Deployments、Xray 继续现有 honest unavailable，无新增请求。

精确允许路径：

- `web/src/api/ApiClient.ts`
- `web/src/api/context.tsx`
- `web/src/api/index.ts`
- `web/src/api/types.ts`
- `web/src/api/restApiClient.ts`（new）
- `web/src/api/mockData.ts`（PM-approved explicit mock contract alignment）
- `web/src/api/mockApiClient.ts`（PM-approved explicit mock contract alignment）
- `web/src/AppShell.tsx`
- `web/src/pages/DashboardPage.tsx`
- `web/README.md`
- `docs/pm/PM16/README.md`
- `docs/pm/PM16/workers/dashboard-rest-consumer-629.md`

完成后如何证明行为：

1. fresh `npm ci`、`npm run typecheck`、`npm run build`。
2. strict path allowlist、`git diff --check`。
3. source assertions：production 不 import/select mock；REST client 只有 Dashboard route；Dashboard 无旧 counts/tasks。
4. 用临时、受控 HTTP/browser fixture（不得合入 production）证明 ready、not_ready、503 三态 DOM；ready/not_ready 必须显示合同字段，503 必须显示 unavailable 且不显示 summary。
5. 浏览器访问 Nodes、Deployments、Xray，证明仍为 unavailable 且没有对应 REST request。

## Worker 交付记录

- 状态：PM fixed-head acceptance GREEN；实现仅修改上述 12 exact paths，未修改 Go、PM09、PM00 或 protected global docs。
- PM 批准的 allowlist 扩展：仅增加 `web/src/api/mockData.ts` 与 `web/src/api/mockApiClient.ts`，因为它们是显式 dev/test/demo mock 的定义与返回点；移除 production contract 的 legacy counts 需要同步这两个点。
- production wiring：`ApiProvider` 默认 `restApiClient`；唯一 REST I/O 为同源 `GET /api/v1/dashboard/summary`；其他 `ApiClient` methods 委托 `unavailableApiClient`。
- wire parsing：严格接受 200 `ok:true` + 非空 `request_id` + `ready|not_ready` + RFC3339 timestamps + `persisted_node_snapshots`；严格识别 503 `ok:false` + 非空 `request_id` + `UNAVAILABLE`；network、invalid、503 均返回 `Dashboard unavailable`。
- DOM：ready 显示 `Ready`、generated/observed time 与 `persisted_node_snapshots`；not_ready 显示 `Not ready` 与同样合同字段；unavailable 不显示 summary；Dashboard 无旧 counts/recent tasks。
- 浏览器 fixture：临时受控 HTTP server + Playwright 已证明 ready、not_ready、503；Nodes、Deployments、Xray 页面只保留现有 unavailable/no-node 语义，fixture server 除三次 Dashboard GET 外无 API 请求。
- Worker 验证：fresh `npm ci`、`npm run typecheck`、`npm run build`、`git diff --check`、strict allowlist 与 source no-mock/no-old-dashboard assertions 均通过。
- PM fixed-head 复验：accepted code head `5c7eba2c1dedc3539575f35fd451606ab6ad764f`；fresh `npm ci`、typecheck、build（59 modules）、12-path allowlist、source assertions、`git diff --check` 与临时受控 Playwright ready/not_ready/503、Nodes/Deployments/Xray 边界全部通过；server 日志仅有三次 `GET /api/v1/dashboard/summary`。
- source branch：`codex/pm16-dashboard-rest-consumer-629`。

不在本任务处理：

- 任何 Go、PM09、PM00、受保护全局文档修改。
- concrete HTTP server/cmd/lifecycle/provider。
- 其他 Dashboard/Nodes/Deployments/Xray routes、DTO 或 counts。
- API base 配置、retry/backoff/polling、fallback、测试框架或无关测试矩阵。
- N02/PM06/N08-F03/Zcode 管理。
