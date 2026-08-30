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

## Active Worker

- `C02-F13 HandleTestNodeSSH` 与不可分离的 production route/composition 接入已在 Function Issue
  [#998](https://github.com/wcyws/xui/issues/998) 和分支 `pm02/c02-f13-handle-test-node-ssh` 上完成实现与 fresh 验证；唯一
  Worker task 是 [`workers/c02-f13-handle-test-node-ssh.md`](workers/c02-f13-handle-test-node-ssh.md)。
- 允许的 PM00 窄路径仅为 `internal/controller/httpapi/router.go`、`internal/controller/app/controller.go`、
  `internal/controller/app/start_controller.go` 及三者直接测试；需要第四处 production composition 路径即停止。
- 额外授权 A 仅新增 `internal/controller/sshtransport/manager_test.go` 测试路径；保持 `package sshtransport`，不改
  PM03 production。
- active catalog 的 `C02-F13 → C02-F02` edge 与 path-only POST 合同漂移，本产品 PR 不改 catalog，收口后交回
  Supervisor/owning 文档链。
- 原 `go test ./...` 精确 cycle `internal/controller/sshtransport` → `internal/controller/app`（`manager_test.go`）→
  `internal/controller/sshtransport`（`controller.go`）：`import cycle not allowed in test`，已按额外授权 A 解除；仅在
  `internal/controller/sshtransport/manager_test.go` 保持 `package sshtransport` 并改用 direct `modernc.org/sqlite` 测试 DB。
  fresh `go test ./...`、`go build ./...`、两包 manager test/race 与 C02-F13 三包 race 均通过；未采用 forbidden PM03
  测试包边界或第四 production `cmd/xpanel-controller/main.go` 路径。

## 已交付能力

- `C03-F06 TestNodeSSH(nodeID)` 由 Function Issue [#995](https://github.com/wcyws/xui/issues/995) 与 PR
  [#996](https://github.com/wcyws/xui/pull/996) 交付。`NodeSSHTester.TestNodeSSH` 通过窄 C05-F04 `Run`
  adapter，对 exact non-empty `nodeID` 依次执行 `true`、`uname`、`cat /etc/os-release`，返回四阶段结果与两份
  stdout；真实 persisted Node/Auth/host-key/SSH chain 已验证。
- `C02-F13` direct consumer 已完成并通过真实 persisted SSH chain；catalog direct-edge drift 留给 Supervisor。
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
