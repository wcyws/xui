# C13-F09 — BuildSocksOutboundIR

接口与当前消费见 [PM05 README](../README.md)。以下验证对应所列交付提交，本轮文档整理不重作产品验收。

`BuildSocksOutboundIR(ResolvedOutbound) (OutboundIR, error)`：address 非空且无首尾空白，port 为 1–65535，username/password 同时为空或同时提供，UserLevel 为 uint32。实现 commit `401d84af027a0b1c9715646d6a90476b3b52fd67`。

## 实现与验证证据

- 唯一产品 PR：[#943](https://github.com/wcyws/xui/pull/943)，标题含 `[PM05][C13-F09]`，关联 Function
  Issue #942 与 PM tracking #22。
- 实际产品修改路径仅 `internal/xraymodel/outbound/freedom.go`、`socks.go`、`socks_test.go` 与
  `socks_external_test.go`；新增 `ResolvedOutbound.Socks`、`OutboundIR.Socks`、`SocksConfig` 与 exported
  `BuildSocksOutboundIR`。数据流为 `ResolvedOutbound.Socks` → `ValidateOutboundCombination` → 单 endpoint/auth
  与字段校验 → typed `OutboundIR.Socks`；失败均返回 zero output + typed no-leak error。C11-F04 已调用本 builder。
- Reference 实际位于本 assigned worktree 的 `reference_projects/Xray-core`，detached commit
  `5ca6f4b7d4dc20a881d4330e498892697627ec0c`；读取 `infra/conf/socks.go` 与 `proxy/socks/config.proto`。
  采用单一 `server` endpoint 的 address/port、可选 typed username/password account 与 `uint32` user level；拒绝
  `Servers`/raw-user 兼容输入、Email、client-side UDP/runtime 与 Xray final JSON aliases。
- 验证已通过：`go test ./internal/xraymodel/outbound`、`go test ./internal/xraymodel/...`、
  `go vet ./internal/xraymodel/...`、gofmt、`git diff --check`；相对 baseline 的修改保持在产品 outbound 路径与
  本 task 文档 allowlist 内。
- 遗留/阻塞：无。未删除或裁决 fallback、备用、降级或兼容业务逻辑；C13-F10、C13-F06、C11-F04、
  renderer/compiler、relay 与 C13-F08 Interface/Workers 返工均排除。

## Lifecycle closeout

- PM05 accepted fixed head `946c87e8e47890f89cd8dac7d2240d64b552688b` without rework. PR #943 merged
  as `38a912cb1f69cc94f3d0ec30031c1bd15e90fb15`; Function Issue #942 is CLOSED.
- PM reran focused/full xraymodel tests, xraymodel vet, gofmt, diff check and the full branch allowlist on fixed head,
  then repeated the required tests/vet/gofmt/diff check on merged main; all passed.
