# PM06 — Xray Stream, Security & Compiler

- 范围：37 Functions / 108 Points；tracking [#298](https://github.com/wcyws/xui/issues/298)。
- 负责：`internal/xraymodel/transport`、`security`、`advanced`、`compiler`。
- 不负责：节点部署、Draft 持久化和 Web 表单。

## Current

- Active task：C15-F03 `RenderTLSSettings(config, side)`；Function [#1050](https://github.com/wcyws/xui/issues/1050)，branch `pm06/c15-f03-render-tls-settings`，合同见 [`workers/C15-F03.md`](workers/C15-F03.md)。唯一 Worker 正在创建，PR 待建。
- 最近完成 C16-F03 `RenderSockopt(config)`；Function [#970](https://github.com/wcyws/xui/issues/970)，产品 PR [#971](https://github.com/wcyws/xui/pull/971)，实现 `f2b76ebd5525819b9e50f11d20d66bc4b5683c85`，PM accepted head `585be45c8e20f4aaa2c552e16e6242d3b6e5e660`，merge `7cc432f64674e2d035cb556ab2aafdb40890644b`；合同与证据见 [`workers/C16-F03.md`](workers/C16-F03.md)。唯一 Worker Session 已归档，远端/本地任务 branch 与 clean Worker worktree 已回收。
- 最近完成 C16-F02 `ValidateSockopt(config)`；Function [#968](https://github.com/wcyws/xui/issues/968)，产品 PR [#969](https://github.com/wcyws/xui/pull/969)，实现 head `a1e948ae18e1038417f938e18ec8e5f414628ee5`；合同与证据见 [`workers/C16-F02.md`](workers/C16-F02.md)。
- 已交付 `HappyEyeballsConfig -> NormalizeHappyEyeballs -> SockoptConfig -> NormalizeSockopt -> ValidateSockopt`：validation 消费现有 typed config，按 pinned Xray 校验 TCP fast-open 类型/upper bound、domain/address strategy enum，以稳定顺序返回不修改输入的 `ir.ValidationReport`；HE present 且 empty/AsIs 返回非阻断 warning，absent 或非 AsIs 不提示；不渲染 JSON、不改写 TProxy 的 pinned default-to-Off 行为。
- 已交付 `NormalizeSockopt(input) -> ValidateSockopt(normalized) -> typed SockoptJSON`：完整映射 20 个 pinned wire 字段，隔离 mutable input；invalid 返回零输出和稳定 typed DomainError，warning-only HE empty/AsIs 成功渲染。providers 为 C16-F01/C16-F02，direct consumers 为 C17-F02/F03；consumers 尚未接入。
- C15-F03 `RenderTLSSettings(config, side)` 是当前唯一 ready leaf。原 v2.0 要求保存 `allowInsecure`；pinned
  Xray-core `v26.7.28@5ca6f4b7` 在值为 `true` 时返回 removed-feature error。因此 typed TLS model 保留该
  字段，renderer 对 `false` 不输出旧 wire field，对 `true` 返回稳定 typed unsupported/version-mapping error
  与零输出；不得静默忽略、伪装成功或自动改写为 pin/name。完整合同见
  [`PRODUCT.md`](../../core/PRODUCT.md#tls-allowinsecure-与-pinned-xray-映射)。
- C15-F03 direct provider C15-F02 已交付，direct consumers 是 C17-F02/F03。允许产品路径仅
  `internal/xraymodel/security/**`；不得修改 compiler、PM05 IR/protocol、certificate/domain、Web、Node、
  migration 或 catalog。实现须使用 typed JSON、按 inbound/outbound side 分离证书与 client verification
  字段，并以 public caller-shaped tests 证明 exact keys、输入不变、错误零输出及非空字段 negative control。
  C17-F02/F03 在本 leaf 合入前不启动。Function #1050 已按该合同冻结，唯一任务 branch 已创建。

Session、worktree、SHA、测试与分支回收只查 Worker、Git 与 GitHub。
