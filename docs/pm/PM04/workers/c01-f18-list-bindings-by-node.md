# C01-F18 — ClientRepo.ListBindingsByNode

[领域入口](../README.md) · [Tracking #830](https://github.com/wcyws/xui/issues/830) · [Issue #838](https://github.com/wcyws/xui/issues/838) · [PR #840](https://github.com/wcyws/xui/pull/840)

已合并：`4665242bc73f065f928189a7d0e41e99ebf14ce0`。以下保存接口与交付时验证证据；当前消费关系见领域入口。

## 接口与实现

- Added `Repository.ListBindingsByNode(ctx, nodeID)` under `internal/controller/store/clients/list.go`.
  It validates the node ID, verifies node identity, reads the caller-owned DB directly, returns structured
  not-found for a missing node, returns a non-nil empty slice for an existing node without bindings, decodes
  all binding fields, orders by `client_id ASC`, and emits `BINDING_REPO_LIST_NODE`. It does not open, migrate,
  close, or transact the database.
- Reused the existing typed binding decoder from `internal/controller/store/clients/binding.go`; no migration,
  contract, consumer, service, HTTP, or unrelated CRUD changes were made.
- Added focused proof in `internal/controller/store/clients/list_test.go` for complete decode/order and
  migration-2004 close/reopen persistence, missing-node versus empty-node behavior, repository failure, and the
  no-`TxRunner` read seam.

## Verification

- `go test -count=1 ./internal/controller/store/clients ./migrations/controller/clients ./internal/controller/app` — passed.
- `go test -race -count=1 ./internal/controller/store/clients` — passed.
- `git diff --check` — passed.

Implementation commit: `2b8b02ba7b6589e2f5dece235742f9ef1d5b9eb3`。显式同事务入口见 [事务读取补强](c01-f12-f18-tx-read.md)。
