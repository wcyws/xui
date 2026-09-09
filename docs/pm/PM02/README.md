# PM02 — Node Inventory, Credentials & Repositories

本文件只保存 PM02 的领域边界和仍会消费的 current。Function、points 与调用边按需查询
[`active_function_ownership.csv`](../../catalog/active_function_ownership.csv) 和
[`active_call_edges.csv`](../../catalog/active_call_edges.csv)；已完成任务的细节在 `workers/`、GitHub 与 Git，
其中旧启动提示和状态不再执行。

GitHub tracking：[PM02 #38](https://github.com/wcyws/xui/issues/38)。当前唯一任务是
`C02-F11 HandleUpdateNode(w,r)`：Function Issue [#1131](https://github.com/wcyws/xui/issues/1131)，
分支 `pm02/c02-f11-handle-update-node`，基线 `4c37e8552e43c5a53bed1475d4f8780e34595b3f`；唯一正式
Worker Session `01a0852a-96a8-7eb1-8f6a-bdd45ad78b49` 正在独立 worktree
`/root/.codex/worktrees/28dc/xui` 等待合并；唯一普通产品 PR
[#1132](https://github.com/wcyws/xui/pull/1132) 已由 PM 验收 product head
`38a9e75cf14128d011d25e19edce1698dc07a175`，无 blocker 或授权债。冻结合同与证据见
[`workers/C02-F11.md`](workers/C02-F11.md)。

## 负责

- Node 与 SSH Credential 实体、Repository、service 和 REST adapter；
- credential 加密材料的领域接口，以及与 Node 身份绑定的 SSH host-key 持久信任数据；
- `internal/controller/{nodes,credentials,httpapi/nodes,httpapi/credentials,store/nodes,store/credentials}`
  和对应 migration。

不负责 SSH transport、连接池或 Bootstrap 实现，也不允许 Node 主动回连。

## 协作

- 消费 PM00 store/HTTP core；向 PM03 提供 `CredentialRef`、`AuthMaterial`、Node endpoint 与最终 host-key
  trust source。PM03 负责 transport 和 pool。
- PM02 的连接测试消费 PM03 接口；Node/Credential CRUD 不等待完整 Bootstrap。
- Reference 仅在具体对象关系问题需要时查 `remnawave/panel`，不复制其主动回连模型。

## 已交付能力

- `C03-F02 UpdateNode(nodeID, patch)` 由 Function Issue
  [#1125](https://github.com/wcyws/xui/issues/1125)、PR [#1126](https://github.com/wcyws/xui/pull/1126) 与
  [`workers/C03-F02.md`](workers/C03-F02.md) 交付公开 service seam：四字段 presence patch 固定执行
  Get → merge → Update → conditional CloseConnection，只在连接字段实际变化且持久化成功后清理；close 失败
  保持 persisted success 并记录安全 warning。真实 SQLite reopen 已验证；HTTP consumer C02-F11 尚未实现。
- `C03-F05 ListNodes(filter)` 由 Function Issue [#1001](https://github.com/wcyws/xui/issues/1001) 与 PR
  [#1002](https://github.com/wcyws/xui/pull/1002) 交付。`NodeListReader.ListNodes` 恰好一次消费真实 C01-F10
  `Repository.List`，保持 ID 升序、非 nil 空列表与 exact provider error/cancel，返回只含 7 个 persisted Node
  字段的 PM02-owned `[]NodeSummary`；C02-F08 已接通真实 production GET route，C28-F01/C28-F02 consumer 仍未实现。
- `C02-F08 HandleListNodes` 已由 Function Issue [#1004](https://github.com/wcyws/xui/issues/1004) 与 PR
  [#1005](https://github.com/wcyws/xui/pull/1005) 交付 implementation：bodyless `GET /api/v1/nodes` 只调用一次
  empty `NodeFilter`，通过统一 envelope 返回 non-nil、七字段有序 persisted Node wire，并贯通
  `BuildController` 真实 SQLite composition；provider error/cancel 与 writer join 行为已验证。下一 consumer
  仍为 C28-F01/C28-F02，启动前须由 Supervisor fresh 选择。
- `C03-F06 TestNodeSSH(nodeID)` 由 Function Issue [#995](https://github.com/wcyws/xui/issues/995) 与 PR
  [#996](https://github.com/wcyws/xui/pull/996) 交付。`NodeSSHTester.TestNodeSSH` 通过窄 C05-F04 `Run`
  adapter，对 exact non-empty `nodeID` 依次执行 `true`、`uname`、`cat /etc/os-release`，返回四阶段结果与两份
  stdout；真实 persisted Node/Auth/host-key/SSH chain 已验证。
- `C02-F13` 已由 Function Issue [#998](https://github.com/wcyws/xui/issues/998) 与 PR
  [#999](https://github.com/wcyws/xui/pull/999) 交付真实用户可达的 `POST /api/v1/nodes/{id}/test-ssh` route、safe string
  DTO/error phase，并贯通 production persisted Node/Credential/Auth/HostKey/SSH chain 与 pool shutdown；catalog 的
  `C02-F02` edge drift 仍交 Supervisor。
- `C05-F02-HOST-KEY-PROVIDER` 前置切片由任务
  [#972](https://github.com/wcyws/xui/issues/972)、PR [#973](https://github.com/wcyws/xui/pull/973) 和
  [`workers/c05-f02-host-key-provider.md`](workers/c05-f02-host-key-provider.md) 完成交付。它提供
  `VerifyHostKey(ctx, nodeID, endpoint, algorithm, marshaledPublicKey) error`：在 Controller SQLite 中按 Node
  保存唯一完整 SSH public key，首次自动记录、相同 key no-op、变化时单事务替换并继续连接；仅 first/change
  写含 Node ID、endpoint、old/new fingerprint 的安全事件。
- 已交付：Node Repository create/get/update/delete/list、CreateNode service/handler；Credential Repository
  create/get/update/delete/list、SecretCodec、create/update/delete/get/list/resolve/mask services 与对应 REST
  adapters。
- SSH host-key schema 为 migration 2005 / `node_ssh_host_keys`；PM00 已通过 #974/#975 同步 production
  migration 测试的 5/current 2005/table-list 预期。完整产品行为见
  [`PRODUCT.md`](../../core/PRODUCT.md#ssh-节点身份自动持久化)。

## 完成责任

PM02 验收自己的 Worker、合并普通产品 PR、维护本文件和 tracking。每次收口删除过时状态；已完成细节只
留在对应 Worker、Issue/PR 与 Git，不回填成 current 长账本。
