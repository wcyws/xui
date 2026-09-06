# PM06 — Xray Stream, Security & Compiler

- 范围：37 Functions / 108 Points；tracking [#298](https://github.com/wcyws/xui/issues/298)。
- 负责：`internal/xraymodel/transport`、`security`、`advanced`、`compiler`。
- 不负责：节点部署、Draft 持久化和 Web 表单。

## Current

- C17-F02 `CompileInbounds(ir)` 已完成：Function [#1073](https://github.com/wcyws/xui/issues/1073)，产品 PR [#1074](https://github.com/wcyws/xui/pull/1074)，PM accepted head `2f3f174cd42375c356c297d5ba018c043ab60b23`，merge `0f8e1fcc0ed707e63cdce5416b20fbbe743c7d08`；最终合同与证据见 [`workers/C17-F02.md`](workers/C17-F02.md)。
- 已交付 `[]inbound.InboundIR -> CompileInbounds -> []map[string]any`：按输入顺序生成 VLESS/Hysteria2 final inbound JSON，组合 C14 transport、C15 security/VLESS encryption 与 C16 Sockopt/FinalMask/XMUX renderers；reachable provider failure 返回 nil output 和带 `inbound_id` 的 typed error，输入与输出 mutable data 隔离。
- PM05 provider correction [#1071](https://github.com/wcyws/xui/issues/1071) / [#1072](https://github.com/wcyws/xui/pull/1072) 提供 exact typed Sockopt/FinalMask/XMUX carrier；C17-F02 已接入 C16-F03/F06/F08 direct edges。
- C17-F01 是 C17-F02 的真实下游，当前尚未接入；C17-F03 未启动。
- Active Worker：无。Blocker/debt：无。

Session、worktree、SHA、测试与分支回收只查 Worker、Git 与 GitHub。
