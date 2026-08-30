# PM08 — Node Xray, Slots & Deployment Apply

- 范围：34 Functions / 110 Points；tracking [#41](https://github.com/wcyws/xui/issues/41)。
- 负责：`internal/node/xray`、`slots`、`deploy`、deployment IPC、slot state/migrations。
- 不负责：Controller 部署编排、Draft、TrafficPolicy 定义和 `internal/contracts/bundle`。

## Current

- Active task/Worker：无。N08-F04 full `TrafficPolicyDocument` apply correction 已由 [#824](https://github.com/wcyws/xui/pull/824) 合入；证据见 [`workers/n08-f04-apply-policy-document.md`](workers/n08-f04-apply-policy-document.md)。
- 当前消费链：PM07 opaque `TrafficPolicy()` → PM10 strict decode/validate → N03-F23 exact-once replacement；三种 mode 和三类 identity maps 原样传递。无效输入零 store call，失败保持旧 policy 且不清 usage/counters。
- N03-F06、N07-F01、N02-F10、N08-F01/F02/F03/F04 已交付；N02-F09 outer caller 仍未实现，因此不能声称 deployment pipeline 用户可达。
- 不自动启动 N02-F09、C23-F09、N05-F01 或其他 Function；下一项须 fresh 核对 ready leaf 和 ownership。

完成的 lifecycle、旧 mode-only 基线和测试流水只查 Worker、Git 与 GitHub。
