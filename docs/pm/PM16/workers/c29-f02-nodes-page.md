# C29-F02 — NodesPage persisted-node-list consumer

- 状态：Worker provisioning；完成 Active gate 后改为 Active，并记录正式 task/session。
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

文档整理：Ready handoff 前把本文件和 PM16 README 更新为准确 current/证据；无追溯价值的旧文字直接修正，不创建额外计划文档。

上下文规则：遵守 `docs/README.md` 唯一启动链；Worker 只读本 task、目标代码和关联 Issue/PR，不递归读取 docs，历史对象无。

文档冲突：catalog 的状态语义与当前持久 DTO 漂移已由 frozen contract 裁决为“不筛除任何持久行”，本任务不改 catalog、不发明状态；其他冲突立即报 PM。

Zcode：Worker 不读取、管理或等待；发现候选只向 PM 返回短标记。
