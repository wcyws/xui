# PM06 — Xray Stream, Security & Compiler

- 范围：37 Functions / 108 Points；tracking [#298](https://github.com/wcyws/xui/issues/298)。
- 负责：`internal/xraymodel/transport`、`security`、`advanced`、`compiler`。
- 不负责：节点部署、Draft 持久化和 Web 表单。

## Current

- Active task/Worker：无。最近完成 C16-F01 `NormalizeSockopt(config)`；Function [#966](https://github.com/wcyws/xui/issues/966)，产品 PR [#967](https://github.com/wcyws/xui/pull/967)，实现 head `298dd0458006a682ef001ef8be900714fa4e7fd7`；合同与证据见 [`workers/C16-F01.md`](workers/C16-F01.md)。
- 已交付 `HappyEyeballsConfig -> NormalizeHappyEyeballs -> SockoptConfig -> NormalizeSockopt`：完整 typed Sockopt/custom Sockopt 字段，零值和 absent HE 不注入，present HE 精确消费 C16-F04 的 pinned `false/0/1/4` 默认，显式字段、custom sockopt 与 trusted XFF 保留，返回不修改输入的确定性 copy；无业务错误、validation、fallback 或 caller 接入。
- 交付链：C16-F04 -> C16-F01 -> C16-F03 -> C17-F02/F03 -> C17-F01 -> C10-F06/C23-F09；本次只交付 C16-F01 typed normalization seam，不预派或宣称下游已解锁。catalog 中 C16-F01 -> C16-F04 与 C16-F03 -> C16-F01 直接边均已存在，无需重复修改。
- C13-F06 relay 标识与 C15-F03 `allowInsecure`/removed-feature 仍是未裁决产品选择，只认 [`PRODUCT.md` 未决事项](../../core/PRODUCT.md#未决事项)；不得直接启动或自行选边。
- Blocker：无。C17-F02/F03 获得该 provider，但仍等待各自其他依赖；本次不预派下一 Function。

Session、worktree、SHA、测试与分支回收只查 Worker、Git 与 GitHub。
