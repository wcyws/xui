# PM06 — Xray Stream, Security & Compiler

- 范围：37 Functions / 108 Points；tracking [#298](https://github.com/wcyws/xui/issues/298)。
- 负责：`internal/xraymodel/transport`、`security`、`advanced`、`compiler`。
- 不负责：节点部署、Draft 持久化和 Web 表单。

## Current

- C17-F02 `CompileInbounds(ir)` 已启动：Function [#1073](https://github.com/wcyws/xui/issues/1073)，唯一实现分支 `pm06/c17-f02-compile-inbounds`；冻结合同与证据见 [`workers/C17-F02.md`](workers/C17-F02.md)。
- PM05 provider correction [#1071](https://github.com/wcyws/xui/issues/1071) / [#1072](https://github.com/wcyws/xui/pull/1072) 已合并；`InboundIR` 现携带 exact typed Sockopt/FinalMask/XMUX，C17-F02 保留 C16-F03/F06/F08 direct edges。
- 最近完成 C15-F03 `RenderTLSSettings(config, side)`；Function [#1050](https://github.com/wcyws/xui/issues/1050)，产品 PR [#1051](https://github.com/wcyws/xui/pull/1051)，实现 `d58da84c37cf49273ef20a459f8a3eca498eb228`，PM accepted head `975a1300898f8e62bbc1051558cc3befb5b30f09`，merge `848bb000aa7078aab14863b94a0a45b21daad0e2`；合同与证据见 [`workers/C15-F03.md`](workers/C15-F03.md)。无需返修 Worker；旧 Worker 现场保留且不复用。
- 最近完成 C16-F03 `RenderSockopt(config)`；Function [#970](https://github.com/wcyws/xui/issues/970)，产品 PR [#971](https://github.com/wcyws/xui/pull/971)，实现 `f2b76ebd5525819b9e50f11d20d66bc4b5683c85`，PM accepted head `585be45c8e20f4aaa2c552e16e6242d3b6e5e660`，merge `7cc432f64674e2d035cb556ab2aafdb40890644b`；合同与证据见 [`workers/C16-F03.md`](workers/C16-F03.md)。唯一 Worker Session 已归档，远端/本地任务 branch 与 clean Worker worktree 已回收。
- 最近完成 C16-F02 `ValidateSockopt(config)`；Function [#968](https://github.com/wcyws/xui/issues/968)，产品 PR [#969](https://github.com/wcyws/xui/pull/969)，实现 head `a1e948ae18e1038417f938e18ec8e5f414628ee5`；合同与证据见 [`workers/C16-F02.md`](workers/C16-F02.md)。
- 已交付 `HappyEyeballsConfig -> NormalizeHappyEyeballs -> SockoptConfig -> NormalizeSockopt -> ValidateSockopt`：validation 消费现有 typed config，按 pinned Xray 校验 TCP fast-open 类型/upper bound、domain/address strategy enum，以稳定顺序返回不修改输入的 `ir.ValidationReport`；HE present 且 empty/AsIs 返回非阻断 warning，absent 或非 AsIs 不提示；不渲染 JSON、不改写 TProxy 的 pinned default-to-Off 行为。
- 已交付 `NormalizeSockopt(input) -> ValidateSockopt(normalized) -> typed SockoptJSON`：完整映射 20 个 pinned wire 字段，隔离 mutable input；invalid 返回零输出和稳定 typed DomainError，warning-only HE empty/AsIs 成功渲染。providers 为 C16-F01/C16-F02，direct consumers 为 C17-F02/F03；consumers 尚未接入。
- C15-F03 `RenderTLSSettings(config, side)` 已交付实现。原 v2.0 要求保存 `allowInsecure`；pinned
  Xray-core `v26.7.28@5ca6f4b7` 在值为 `true` 时返回 removed-feature error。因此 typed TLS model 保留该
  字段，renderer 对 `false` 不输出旧 wire field，对 `true` 返回稳定 typed unsupported/version-mapping error
  与零输出；不得静默忽略、伪装成功或自动改写为 pin/name。完整合同见
  [`PRODUCT.md`](../../core/PRODUCT.md#tls-allowinsecure-与-pinned-xray-映射)。
- 已交付链路为 `SecurityConfig.TLS → ValidateSecurity(VLESS+RAW, side) → TLS kind/version mapping → side-filtered TLSSettingsJSON`：按 inbound/outbound 分离证书与 client verification 字段，克隆 mutable slices；`allowInsecure=true` 返回零输出与稳定 typed error。C15-F02 是 direct provider，C17-F02/F03 是尚未启动的 direct consumers。

- Active Worker：启动准备中；唯一任务 C17-F02。Blocker/debt：无。

Session、worktree、SHA、测试与分支回收只查 Worker、Git 与 GitHub。
