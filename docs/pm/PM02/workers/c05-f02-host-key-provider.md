# C05-F02-HOST-KEY-PROVIDER — 持久化信任与当前差距

## 现行目标

[PRODUCT](../../../core/PRODUCT.md#产品裁决与边界)要求首次 SSH 接入自动记录 host key；已记录密钥或地址变化时，必须由 UI 确认后更新信任。现有实现不能反向替代这条裁决。

这是 PM02 提供给 PM03 C05-F02 的 provider，不是独立 active Function。原交付 [#972/#973](https://github.com/wcyws/xui/pull/973) 已合并，tracking [#38](https://github.com/wcyws/xui/issues/38)。原 source base 为 `6ec7104258479eb8aeb06cbc9e07a0694a73ec6b`。

## 实际接口、消费与缺口

- `VerifyHostKey(ctx, nodeID, endpoint, algorithm, marshaledPublicKey) error` 是当前 callback seam；nil 表示接受。解析 marshaled public key、核对 algorithm 后计算 OpenSSH SHA256 fingerprint，失败拒绝握手并保留 cause。
- `nodes/host_key_provider.go` → `store/nodes/host_key.go` 的实际链为单事务读取、首次 insert / 相同 no-op / 变化 replace、commit 后事件。SQLite 保存每个 Node 当前完整 key material、algorithm、fingerprint、首次/更新时间；相同 key 不写 DB、不重复事件。migration 2005 `node_ssh_host_keys` 已进入生产组合。
- PM03 `sshtransport/manager.go` 已在 Dial callback 绑定该 provider（[#978](https://github.com/wcyws/xui/pull/978)）；`app/controller.go` 已组合真实 repository/AuthResolver/provider/pool，并由 [C02-F13 HTTP](c02-f13-handle-test-node-ssh.md) 经 C03-F06、C05-F04 消费。pool 接入已存在。
- 产品缺口：当前 key 变化仍直接替换并接受；`endpoint` 只进入输入校验/事件，持久记录与比较不包含地址，也没有 UI 确认输入或确认流程。清理旧 pooled connection 不等于确认新信任。后续产品修复须落实已决确认目标，本轮不修改 provider、schema、API 或 UI，也不为确认机制补造新合同。
- 事件 `NODE_HOST_KEY_TRUSTED` 在 commit 后写，只含 Node ID、endpoint、old/new fingerprint 等诊断元数据，不含 credential、private key、public-key bytes 或 secret；失败事务无事件。错误覆盖 invalid、Node not found、repository unavailable、transaction/read/write，失败不先接受再异步保存。

原任务未记录外部 pinned 项目；本轮只读现行 PRODUCT 与真实 provider/consumer 证明文档事实，没有新增 Reference 研究。后续实现遵循[参考项目与提问顺序](../../../user/USER_REQUIREMENTS.md#参考项目与提问顺序)。

## 原交付验证证据

PM02 接受 integrated head `2ad2c717177451391a9a969f86b765a035d3f628`，PR #973 合并为 `ab751fa5166a3d87d4de9417615212b373a20a47`。以下为原固定版本验证，本轮未重跑；其中 changed-key 自动替换只证明现有实现，不证明 UI 确认目标已完成。

- Branch: `pm02/c05-f02-host-key-provider`; fixed-head implementation: `108589eab93b6a0dc95f7a8dc63d0d633ad2343c` (prior implementation `418ded6`); source base: `6ec7104258479eb8aeb06cbc9e07a0694a73ec6b`.
- Changed paths: `internal/controller/nodes/host_key_provider.go`, `internal/controller/nodes/host_key_provider_test.go`, `internal/controller/store/nodes/host_key.go`, `internal/controller/store/nodes/host_key_test.go`, `migrations/controller/nodes/migrations.go`, `migrations/controller/nodes/migrations_test.go`, `docs/pm/PM02/workers/c05-f02-host-key-provider.md`.
- Focused PASS: `go test ./internal/controller/nodes ./internal/controller/store/nodes ./migrations/controller/nodes -count=1`.
- Fixed-head repair PASS: after `ssh.ParsePublicKey`, algorithm mismatch returns invalid before the repository call; focused test proves zero repository calls and zero events.
- Real SQLite PASS: first insert stores full marshaled key/algorithm/fingerprint/timestamps; same key performs no DML and emits no event; close/reopen compares persisted state; changed key atomically replaces material while retaining `first_seen_at`.
- Negative-control PASS: injected replacement commit failure preserves the old row, returns the injected cause, and emits no replacement event. Node not-found, invalid/nil/canceled context, invalid key, repository unavailable, transaction, read, and write failures reject and preserve causes/phases.
- Event PASS: first/replacement each emit one post-commit `NODE_HOST_KEY_TRUSTED` diagnostic with node ID, endpoint, both fingerprint fields; first-seen uses stable `old_fingerprint=""`, replacement uses the real old fingerprint; unchanged/error/mismatch paths emit none; no key bytes, credential, private-key, or secret fields are logged.
- Migration PASS: `Definitions()` returns 2002 plus 2005 `create_node_ssh_host_keys`; production composition test observes version 2005 and `node_ssh_host_keys`.
- PM00 integration PASS: #974/#975 changed only `internal/controller/app/migrations_test.go` and PM00 evidence docs,
  updating production expectations to five migrations/current 2005/`node_ssh_host_keys`; provider/schema tree objects are
  unchanged from PM02 fixed head `e416d6d071a0903dfd593b486f7b0b42386db615`.
- PM02 integrated-head PASS: provider/store/migration packages, full `internal/controller/app`, focused
  `TestRunControllerMigrations`, targeted first/same/reopen/replacement and failure negative controls, `gofmt -d`, and
  `git diff --check`.
