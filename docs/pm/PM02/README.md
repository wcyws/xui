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

- Active 工程前置切片：`C05-F02-HOST-KEY-PROVIDER`，任务
  [#972](https://github.com/wcyws/xui/issues/972)，draft PR
  [#973](https://github.com/wcyws/xui/pull/973)，分支 `pm02/c05-f02-host-key-provider`，任务文件
  [`workers/c05-f02-host-key-provider.md`](workers/c05-f02-host-key-provider.md)。它只交付按 Node 持久化的
  SSH host-key trust provider，不是新增 active Function，不实现或关闭 C05-F02 connection pool；Active
  Worker 的 Session/PR 以 fresh 事实与 tracking [#38](https://github.com/wcyws/xui/issues/38) 为准。
- PM02 已独立验收 Worker fixed head `e416d6d071a0903dfd593b486f7b0b42386db615`：allowlist、完整 key
  material、single-transaction insert/no-op/replace、reopen、失败回滚、cause、算法错配拒绝和 first/change
  安全事件均通过 focused tests。当前状态为 integration-ready，Worker Session
  `01a053d0-4230-7a13-8088-693c8452fa1b` 与独立 worktree 保留，等待下述唯一 PM00 集成修复后由同一
  PM02 做 final merged-head 验收；PR 仍为 draft/open。
- 已交付：Node Repository create/get/update/delete/list、CreateNode service/handler；Credential Repository
  create/get/update/delete/list、SecretCodec、create/update/delete/get/list/resolve/mask services 与对应 REST
  adapters。精确实现状态仍须与 main、代码和 live Issue/PR 交叉核对，本文件不复制 PR/Session/hash 流水。
- SSH host-key 已裁决为按 Node 存入 Controller SQLite：首次自动保存，变化时自动替换并继续连接，不要求
  用户确认。PM02 负责最小 schema/repository/provider；不增加环境变量、临时 known-hosts、独立文件或
  第二套 registry。完整行为见 [`PRODUCT.md`](../../core/PRODUCT.md#ssh-节点身份自动持久化)。
- 跨域集成依赖：PM00-owned `internal/controller/app/migrations_test.go` 当前硬编码 4 个 migration、current
  2004 和旧 table list；2005 `node_ssh_host_keys` migration 进入同一产品链后，PM00 必须将其更新为 expected
  5/current 2005/包含新表。PM02 与 Worker 不修改该路径；在 PM00 修复进入同一产品链前，#972、PR、branch、
  worktree 保持 open，不宣称 provider 收口。

## 完成责任

PM02 验收自己的 Worker、合并普通产品 PR、维护本文件和 tracking。每次收口删除过时状态；已完成细节只
留在对应 Worker、Issue/PR 与 Git，不回填成 current 长账本。
