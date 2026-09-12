# PM06 — Xray Stream, Security & Compiler

- 范围：37 Functions / 108 Points；tracking [#298](https://github.com/wcyws/xui/issues/298)。
- 负责：`internal/xraymodel/transport`、`security`、`advanced`、`compiler`。
- 不负责：节点部署、Draft 持久化和 Web 表单。

## Current

- C17-F05 `CompilePolicyStats(ir)` is complete: Function [#1159](https://github.com/wcyws/xui/issues/1159) closed; unique product PR [#1160](https://github.com/wcyws/xui/pull/1160) merged from final head `b55ee88f7cdb3a11352d65ec4f409a779cda2ef0` as `30f37a5a733ac99e104126cf54ddd324f29a7f28`; final contract and evidence are in [`workers/C17-F05.md`](workers/C17-F05.md).
- Delivered current P0 `ir.NodeIR -> CompilePolicyStats -> policy/stats JSON`: fixed level `0` enables user uplink/downlink, system inbound/outbound uplink/downlink, and top-level empty `stats`; `statsUserOnline` and all extra fields are absent. Each call returns an independently mutable deterministic tree without input mutation. No arbitrary level, IR/schema/UI, I/O, API wiring, fallback, other compiler Function, Task/Dashboard/Snapshot, or unrelated drift repair was added.
- PM fixed-head acceptance found Standards 0 / Spec 0; focused compiler test, race, vet, gofmt, diff-check and exact four-path allowlist passed, and official Xray `v26.7.28@5ca6f4b7d4dc20a881d4330e498892697627ec0c` returned `Configuration OK.` Worker Session `01a093de-36f9-70b1-88e9-085e77995826` is archived; its clean worktree and local/remote task branch were reclaimed. No incomplete debt or blocker; PM06 is paused after this Function and has no Active Worker.
- C17-F02 `CompileInbounds(ir)` 已完成：Function [#1073](https://github.com/wcyws/xui/issues/1073)，产品 PR [#1074](https://github.com/wcyws/xui/pull/1074)，PM accepted head `2f3f174cd42375c356c297d5ba018c043ab60b23`，merge `0f8e1fcc0ed707e63cdce5416b20fbbe743c7d08`；最终合同与证据见 [`workers/C17-F02.md`](workers/C17-F02.md)。
- 已交付 `[]inbound.InboundIR -> CompileInbounds -> []map[string]any`：按输入顺序生成 VLESS/Hysteria2 final inbound JSON，组合 C14 transport、C15 security/VLESS encryption 与 C16 Sockopt/FinalMask/XMUX renderers；reachable provider failure 返回 nil output 和带 `inbound_id` 的 typed error，输入与输出 mutable data 隔离。
- PM05 provider correction [#1071](https://github.com/wcyws/xui/issues/1071) / [#1072](https://github.com/wcyws/xui/pull/1072) 提供 exact typed Sockopt/FinalMask/XMUX carrier；C17-F02 已接入 C16-F03/F06/F08 direct edges。
- C17-F03 `CompileOutbounds(ir)` 已交付：Function [#1085](https://github.com/wcyws/xui/issues/1085)，产品 PR [#1086](https://github.com/wcyws/xui/pull/1086)，PM accepted product head `86dcedb38eb8f04748d8389e954a6e2e094c6e5f`；最终合同与证据见 [`workers/C17-F03.md`](workers/C17-F03.md)。
- 已交付七类 P0 outbound final JSON：保持输入顺序，校验空/重复 ID 与重复 tag，消费真实 VLESS Encryption/Flow、Sockopt、XMUX、Mux carriers；renderer failure 返回 nil output 和带 `outbound_id` 的 typed error，且输入与输出 mutable data 隔离。pinned Xray v26.7.28 config-test 通过。
- PM05 carrier correction [#1087](https://github.com/wcyws/xui/issues/1087) / [#1088](https://github.com/wcyws/xui/pull/1088) 已接入；未修改 providers，VLESS + RAW + REALITY 边界保持不变。C17-F01 仍为未实现的直接下游，不属于本 Function。C17-F03 无已知 blocker 或技术债。
