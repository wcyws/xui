# PM02 — Node Inventory, Credentials & Repositories

本文件只保存 PM02 的领域边界和仍会消费的 current。Function、points 与调用边按需查询
[`active_function_ownership.csv`](../../catalog/active_function_ownership.csv) 和
[`active_call_edges.csv`](../../catalog/active_call_edges.csv)；已完成任务的细节在 `workers/`、GitHub 与 Git，
其中旧启动提示和状态不再执行。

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

## Current

- Active task `C03-F06 TestNodeSSH(nodeID)` 的唯一 Worker 已 Ready：Function Issue
  [#995](https://github.com/wcyws/xui/issues/995)、PR [#996](https://github.com/wcyws/xui/pull/996)、branch
  `pm02/c03-f06-test-node-ssh`、最新修复 commit
  `9e695ffa71e46388ecd81570e88db76cd427a680` 与
  [`workers/c03-f06-test-node-ssh.md`](workers/c03-f06-test-node-ssh.md) 已关联；PM02 负责 fresh exact-head
  验收，Role 活动状态同时以 tracking [#38](https://github.com/wcyws/xui/issues/38) 为准。
- `C05-F02-HOST-KEY-PROVIDER` 前置切片由任务
  [#972](https://github.com/wcyws/xui/issues/972)、PR [#973](https://github.com/wcyws/xui/pull/973) 和
  [`workers/c05-f02-host-key-provider.md`](workers/c05-f02-host-key-provider.md) 完成交付。它提供
  `VerifyHostKey(ctx, nodeID, endpoint, algorithm, marshaledPublicKey) error`：在 Controller SQLite 中按 Node
  保存唯一完整 SSH public key，首次自动记录、相同 key no-op、变化时单事务替换并继续连接；仅 first/change
  写含 Node ID、endpoint、old/new fingerprint 的安全事件。它不是新增 active Function，也未实现或关闭
  C05-F02 connection pool；PM03 后续在 fresh C05-F02 中绑定该 seam。
- 已交付：Node Repository create/get/update/delete/list、CreateNode service/handler；Credential Repository
  create/get/update/delete/list、SecretCodec、create/update/delete/get/list/resolve/mask services 与对应 REST
  adapters。精确实现状态仍须与 main、代码和 live Issue/PR 交叉核对，本文件不复制 PR/Session/hash 流水。
- SSH host-key schema 为 migration 2005 / `node_ssh_host_keys`；PM00 已通过 #974/#975 同步 production
  migration 测试的 5/current 2005/table-list 预期。完整产品行为见
  [`PRODUCT.md`](../../core/PRODUCT.md#ssh-节点身份自动持久化)。

## 完成责任

PM02 验收自己的 Worker、合并普通产品 PR、维护本文件和 tracking。每次收口删除过时状态；已完成细节只
留在对应 Worker、Issue/PR 与 Git，不回填成 current 长账本。
