# C12-F08 — ValidateInboundCombination

接口与当前消费见 [PM05 README](../README.md)。以下验证对应所列交付提交，本轮文档整理不重作产品验收。

接口：`ValidateInboundCombination(Config) ir.ValidationReport`。

## 实现证据

- 新增 `internal/xraymodel/inbound/inbound.go`：定义 PM05-owned `Config` aggregate，字段复用
  `ir.ProtocolKind`、`transport.Config` 与 `security.SecurityConfig`；`ValidateInboundCombination` 返回
  现有 `ir.ValidationReport`，始终创建 non-nil `Findings`，只读取 protocol/transport/security kind。
- 冻结矩阵已实现：VLESS 接受 RAW/XHTTP/WS/gRPC 与 None/TLS；REALITY 仅接受 RAW/XHTTP/gRPC；WS+REALITY
  返回组合 finding；Hysteria2 仅接受 Hysteria+TLS；其他 protocol 返回 unsupported finding。所有 finding 使用稳定
  code 与字段 path，按固定 protocol→transport→security/组合顺序输出；不修正或修改输入。
- 未调用或重复 `transport.ValidateTransport` / `security` 内部 settings/value 校验；不检查 settings arm，避免扩大
  C12-F08 结构边界。
- 新增 `internal/xraymodel/inbound/inbound_test.go`，覆盖 VLESS 全部合法矩阵、WS+REALITY、Hysteria2 合法/非法、
  unsupported protocol、stable findings order、合法 non-nil empty findings、输入不变与 nested settings 不重复校验。

## Reference 与范围证据

- 采用 [PRODUCT](../../../core/PRODUCT.md) 的 P0 VLESS/Hysteria2 入站范围，以及精确 Reference `XTLS/Xray-core@c1958dba04ba065cd82a05b65bfe877e2323f0cc` 的
  `infra/conf/transport_internet.go`：REALITY 只接受 RAW、XHTTP、gRPC。
- 明确拒绝 Reference 中额外 transport/protocol、渲染、settings/value 校验、默认替换、错误副作用与 legacy 行为；
  本 Function 只实现冻结的 protocol/transport/security 兼容矩阵。
- Out-of-scope：C12-F09/F10、C13、C11-F04、compiler、raw patch、identity maps、C23-F09、N05-F01、PM06、
  transport/security 内部 validator、fallback/兼容/降级逻辑删除；未修改这些范围。

## 验证证据

- `go test ./internal/xraymodel/inbound ./internal/xraymodel/ir ./internal/xraymodel/transport ./internal/xraymodel/security`：通过。
- `go test -race ./internal/xraymodel/inbound`：通过。
- `go vet ./internal/xraymodel/inbound`、`go build ./internal/xraymodel/inbound`：通过。
- `gofmt -l internal/xraymodel/inbound`、`git diff --check`：无输出；该交付的修改仅位于 inbound 路径与任务文档。

## PM fixed-head acceptance

- PM 核对 Worker Ready head `725eff8356a720e51016d5b1ebe0ea0d1caed3b6`：Worker commit allowlist 仅含
  `internal/xraymodel/inbound/**` 与本任务文件；完整 PR 额外仅含 PM-owned README/archive/index 启动整理。
- `Config` 数据流只读复用 `ir.ProtocolKind`、`transport.Config` 与 `security.SecurityConfig`；validator 只
  返回现有 `ir.ValidationReport`，无 corrected config、输入 mutation、fallback 或 silent downgrade。
- PM 现场复跑 focused packages、inbound race/vet/build、gofmt 与 diff check 全部通过。错误 code/path、deterministic order、合法 non-nil empty findings 与冻结矩阵通过验收。
- 未删除业务、fallback、兼容、备用或降级逻辑；未扩张到 C12-F09/F10 或其他排除范围。

## Lifecycle closeout

- 产品 PR #861 已以 merge commit `d3e16098916582b0d68bc98cb5c48c9963d6ca36` 合入 `main`；Function Issue
  #860 已关闭。
- final PR head `f9284b20e184aeab82f4a6c652e2d59a62d96024`；产品实现 commit
  `14391f70246766a913b345503c61b94b3771ad89`。
