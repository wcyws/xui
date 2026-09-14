# C01-F11 — ClientRepo.Create

[领域入口](../README.md) · [Tracking #830](https://github.com/wcyws/xui/issues/830) · [Issue #831](https://github.com/wcyws/xui/issues/831) · [PR #834](https://github.com/wcyws/xui/pull/834)

已合并：`568e9b576276f02c558a0064e61d635af3ec449d`。以下保存接口与交付时验证证据；当前消费关系见领域入口。

## 接口与持久化

`Create(context.Context, clients.GlobalClient) (clients.GlobalClient, error)` 使用 caller-owned DB 和注入的 TxRunner；不拥有数据库 open/migrate/close。当前创建链已接通 [C09-F01](C09-F01.md) 与 [POST client](C02-F26.md)。

- 已实现：`clients.GlobalClient` typed model；`clients` migration version `2003/create_clients`，对
  `id`、`vless_uuid`、`hy2_auth`、`xray_user_stat_identity` 设置唯一约束；
  `store/clients.Repository.Create` 使用 caller-owned DB 与注入 TxRunner，原样保存六个调用方字段，
  repository-owned UTC timestamps，返回结构化 invalid/conflict/persistence errors，并保留底层 cause、
  phase、`CLIENT_REPO_CREATE` 与 opaque `client_id` context；app migration composition 追加该 definition。
- 修改路径：`internal/controller/clients/types.go`、`internal/controller/store/clients/repository.go`、
  `internal/controller/store/clients/repository_test.go`、`migrations/controller/clients/migrations.go`、
  `migrations/controller/clients/migrations_test.go`、`internal/controller/app/migrations.go`、
  `internal/controller/app/migrations_test.go` 及本文件。
- 验证：`go test -count=100 ./migrations/controller/clients ./internal/controller/store/clients` PASS；
  `go test -count=100 ./internal/controller/app -run '^TestRunControllerMigrations_'` PASS；三包 focused
  race PASS；`go build ./...` PASS；`go vet ./...` PASS；`git diff --check` 与 strict allowlist PASS。
  测试覆盖真实 `RunControllerMigrations → Repository.Create → close/reopen → SQL readback`、显式 ID/credential/
  stat identity 原值、四种唯一冲突、失败无额外行、invalid 与 persistence cause。
- PM fixed-head 复验：三包 focused tests、三包 race、`go build ./...`、`go vet ./...`、`git diff --check`
  全部 PASS；strict allowlist 与上述闭环现场审阅通过。
- Full-suite 限制：`go test -count=1 ./...` 除未改动的
  `internal/node/ipc/common/TestListenUnixSocketRejectsSymlinkAndAmbiguousProbe/permission_probe` 外通过；该
  root 环境 permission probe 实际返回 nil（既有测试失败，路径不在本 diff）。

实现提交 `bfb1cd3bd40986678022efc6cd869a50851eecbc`；PM accepted/final head `b2458279cbefd63a3fb593d6e15a34fe80e35e94`。上述 full-suite 限制属于交付时 root 环境证据，不是本轮产品失败或测试要求。
