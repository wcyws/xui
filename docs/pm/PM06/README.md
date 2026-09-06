# PM06 — Xray Stream, Security & Compiler

- 范围：37 Functions / 108 Points；tracking [#298](https://github.com/wcyws/xui/issues/298)。
- 负责：`internal/xraymodel/transport`、`security`、`advanced`、`compiler`。
- 不负责：节点部署、Draft 持久化和 Web 表单。

## Current

- C17-F02 `CompileInbounds(ir)` 已完成：Function [#1073](https://github.com/wcyws/xui/issues/1073)，产品 PR [#1074](https://github.com/wcyws/xui/pull/1074)，PM accepted head `2f3f174cd42375c356c297d5ba018c043ab60b23`，merge `0f8e1fcc0ed707e63cdce5416b20fbbe743c7d08`；最终合同与证据见 [`workers/C17-F02.md`](workers/C17-F02.md)。
- 已交付 `[]inbound.InboundIR -> CompileInbounds -> []map[string]any`：按输入顺序生成 VLESS/Hysteria2 final inbound JSON，组合 C14 transport、C15 security/VLESS encryption 与 C16 Sockopt/FinalMask/XMUX renderers；reachable provider failure 返回 nil output 和带 `inbound_id` 的 typed error，输入与输出 mutable data 隔离。
- PM05 provider correction [#1071](https://github.com/wcyws/xui/issues/1071) / [#1072](https://github.com/wcyws/xui/pull/1072) 提供 exact typed Sockopt/FinalMask/XMUX carrier；C17-F02 已接入 C16-F03/F06/F08 direct edges。
- C17-F03 `CompileOutbounds(ir)` 当前冻结在 PM review blocker：Function [#1085](https://github.com/wcyws/xui/issues/1085)，PR [#1086](https://github.com/wcyws/xui/pull/1086)，branch `pm06/C17-F03-compile-outbounds`；合同、实现证据与精确 blocker 见 [`workers/C17-F03.md`](workers/C17-F03.md)。
- Active Worker：唯一 Worker 与其独立 worktree 已保留并暂停，等待 Supervisor 处理跨 PM typed carrier 合同。当前 `outbound.OutboundIR` 无 VLESS `Encryption`/`Flow` 及 outbound Sockopt/XMUX/Mux carrier；空配置调用不能形成真实数据流，且 pinned Xray 拒绝空 outbound VLESS encryption。PR 未接受、未合并，Issue 未关闭；C17-F01 仍为未接入下游。技术债：无（未接受 workaround）。

Session、worktree、SHA、测试与分支回收只查 Worker、Git 与 GitHub。
