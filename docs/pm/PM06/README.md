# PM06 — Xray Stream, Security & Compiler

- 范围：37 Functions / 108 Points；tracking [#298](https://github.com/wcyws/xui/issues/298)。
- 负责：`internal/xraymodel/transport`、`security`、`advanced`、`compiler`。
- 不负责：节点部署、Draft 持久化和 Web 表单。

## Current

- Active task/Worker：无。C16-F08 `RenderXMUX(config)` 已由 [#960](https://github.com/wcyws/xui/pull/960) 合入；冻结合同与证据见 [`workers/C16-F08.md`](workers/C16-F08.md)。
- 直接 provider：已完成的 C16-F07 `ValidateXMUX`。直接 consumers：C17-F02 `CompileInbounds`、C17-F03 `CompileOutbounds`，之后供 C17-F01；本任务不接入 caller。
- 已交付 `advanced.XMUXConfig -> ValidateXMUX -> RenderXMUX -> XMUXJSON`：六字段原样映射，失败返回零输出与项目既有 typed `DomainError`；未扩 schema、range parser、fallback、workaround 或 compiler caller。
- C13-F06 relay 标识与 C15-F03 `allowInsecure`/removed-feature 仍是未裁决产品选择，只认 [`PRODUCT.md` 未决事项](../../core/PRODUCT.md#未决事项)；不得直接启动或自行选边。
- Blocker：无。C17-F02/F03 获得该 provider，但仍等待各自其他依赖；本次不预派下一 Function。

Session、worktree、SHA、测试与分支回收只查 Worker、Git 与 GitHub。
