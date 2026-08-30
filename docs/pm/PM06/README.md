# PM06 — Xray Stream, Security & Compiler

- 范围：37 Functions / 108 Points；tracking [#298](https://github.com/wcyws/xui/issues/298)。
- 负责：`internal/xraymodel/transport`、`security`、`advanced`、`compiler`。
- 不负责：节点部署、Draft 持久化和 Web 表单。

## Current

- Active task/Worker：C16-F04 `NormalizeHappyEyeballs(config)`，Worker [#963](https://github.com/wcyws/xui/issues/963)，branch `pm06/c16-f04-normalize-happy-eyeballs`，PR 待 Worker 创建；冻结合同见 [`workers/C16-F04.md`](workers/C16-F04.md)。
- 直接 consumer：C16-F01 `NormalizeSockopt`，之后经 C16-F03、C17-F02/F03、C17-F01 供 C10-F06/C23-F09；本任务只落盘 typed Happy Eyeballs config 与 pure normalization，不接入 caller。
- 最近已交付 C16-F08 `RenderXMUX(config)`：[#960](https://github.com/wcyws/xui/pull/960) 已合入；冻结合同与证据见 [`workers/C16-F08.md`](workers/C16-F08.md)。
- C13-F06 relay 标识与 C15-F03 `allowInsecure`/removed-feature 仍是未裁决产品选择，只认 [`PRODUCT.md` 未决事项](../../core/PRODUCT.md#未决事项)；不得直接启动或自行选边。
- Blocker：无。C17-F02/F03 获得该 provider，但仍等待各自其他依赖；本次不预派下一 Function。

Session、worktree、SHA、测试与分支回收只查 Worker、Git 与 GitHub。
