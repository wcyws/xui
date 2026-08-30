# PM06 — Xray Stream, Security & Compiler

- 范围：37 Functions / 108 Points；tracking [#298](https://github.com/wcyws/xui/issues/298)。
- 负责：`internal/xraymodel/transport`、`security`、`advanced`、`compiler`。
- 不负责：节点部署、Draft 持久化和 Web 表单。

## Current

- Active task/Worker：C16-F08 `RenderXMUX(config)`，Function [#959](https://github.com/wcyws/xui/issues/959)，PR [#960](https://github.com/wcyws/xui/pull/960)，分支 `pm06/c16-f08-render-xmux`；唯一 Worker Session `01a05363-ea93-7961-92c4-fb1c33c5f5e5` 的 Ready head 已由 PM 固定验收通过，等待同轮合并收口。冻结合同与证据见 [`workers/C16-F08.md`](workers/C16-F08.md)。
- 直接 provider：已完成的 C16-F07 `ValidateXMUX`。直接 consumers：C17-F02 `CompileInbounds`、C17-F03 `CompileOutbounds`，之后供 C17-F01；本任务不接入 caller。
- 合同只把现有 `advanced.XMUXConfig` 六字段无默认地映射为 pinned Xray JSON；失败返回零输出与项目既有 typed `DomainError`，不扩 schema、range parser、fallback 或 workaround。
- C13-F06 relay 标识与 C15-F03 `allowInsecure`/removed-feature 仍是未裁决产品选择，只认 [`PRODUCT.md` 未决事项](../../core/PRODUCT.md#未决事项)；不得直接启动或自行选边。
- Blocker：无。PM06 是 Worker 唯一管理者；未启动下游 Function。

Session、worktree、SHA、测试与分支回收只查 Worker、Git 与 GitHub。
