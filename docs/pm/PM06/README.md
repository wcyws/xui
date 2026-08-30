# PM06 — Xray Stream, Security & Compiler

- 范围：37 Functions / 108 Points；tracking [#298](https://github.com/wcyws/xui/issues/298)。
- 负责：`internal/xraymodel/transport`、`security`、`advanced`、`compiler`。
- 不负责：节点部署、Draft 持久化和 Web 表单。

## Current

- Active task/Worker：无。C16-F07 `ValidateXMUX` 已由 [#953](https://github.com/wcyws/xui/pull/953) 合入并由 #954 收口；证据见 [`workers/C16-F07.md`](workers/C16-F07.md)。
- 已交付 XMUX 六字段 typed 校验，遵循 Xray `Int32Range` 端点与 `To > 0` 互斥语义，保持确定性和输入不变。
- C16-F08 的唯一依赖已解除，但它只是 ready 候选；不得据此预派 C16-F08/C16-F10 或整条 compiler 链。
- C13-F06 与 C15-F03 分别是未完成 provider，不再使用“二者冲突”的旧说法。下一项必须 fresh 比较全部 ready leaf 和 ownership。

Session、worktree、SHA、测试与分支回收只查 Worker、Git 与 GitHub。
