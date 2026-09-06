# PM06 — Xray Stream, Security & Compiler

- 范围：37 Functions / 108 Points；tracking [#298](https://github.com/wcyws/xui/issues/298)。
- 负责：`internal/xraymodel/transport`、`security`、`advanced`、`compiler`。
- 不负责：节点部署、Draft 持久化和 Web 表单。

## Current

- C17-F02 `CompileInbounds(ir)` 已由唯一 Worker 完成 Ready handoff：Function [#1073](https://github.com/wcyws/xui/issues/1073)，产品 PR [#1074](https://github.com/wcyws/xui/pull/1074)，当前 exact head `92f8259c01fcb4d896e5438decf996740618c9ea`；冻结合同与证据见 [`workers/C17-F02.md`](workers/C17-F02.md)。
- PM05 provider correction [#1071](https://github.com/wcyws/xui/issues/1071) / [#1072](https://github.com/wcyws/xui/pull/1072) 已合并；`InboundIR` 携带 exact typed Sockopt/FinalMask/XMUX，C17-F02 保留并接入 C16-F03/F06/F08 direct edges。
- C17-F02 当前实现按输入顺序生成 VLESS/Hysteria2 final typed inbound JSON，组合 C14 transport、C15 security/VLESS encryption 与 C16 advanced renderers；reachable provider failure 返回 nil output 和带 `inbound_id` 的 typed error，输入与输出 mutable data 隔离。
- 最近完成 C15-F03 `RenderTLSSettings(config, side)`；Function [#1050](https://github.com/wcyws/xui/issues/1050)，产品 PR [#1051](https://github.com/wcyws/xui/pull/1051)，实现 `d58da84c37cf49273ef20a459f8a3eca498eb228`，PM accepted head `975a1300898f8e62bbc1051558cc3befb5b30f09`，merge `848bb000aa7078aab14863b94a0a45b21daad0e2`；合同与证据见 [`workers/C15-F03.md`](workers/C15-F03.md)。
- 最近完成 C16-F03 `RenderSockopt(config)`；Function [#970](https://github.com/wcyws/xui/issues/970)，产品 PR [#971](https://github.com/wcyws/xui/pull/971)，实现 `f2b76ebd5525819b9e50f11d20d66bc4b5683c85`，PM accepted head `585be45c8e20f4aaa2c552e16e6242d3b6e5e660`，merge `7cc432f64674e2d035cb556ab2aafdb40890644b`；合同与证据见 [`workers/C16-F03.md`](workers/C16-F03.md)。
- C15/C16 renderer providers 已由 C17-F02 接入；C17-F03 尚未启动。C17-F01 是 C17-F02 的后续 consumer，当前尚未接入。

- Active Worker：C17-F02 Worker `01a0757d-0871-7d51-b7df-a47c360d4c40`，Ready，等待 PM fixed-head 验收。Blocker/debt：无。

Session、worktree、SHA、测试与分支回收只查 Worker、Git 与 GitHub。
