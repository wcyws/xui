# PM06 — Xray Stream, Security & Compiler

- 范围：37 Functions / 108 Points；tracking [#298](https://github.com/wcyws/xui/issues/298)。
- 负责：`internal/xraymodel/transport`、`security`、`advanced`、`compiler`。
- 不负责：节点部署、Draft 持久化和 Web 表单。

## Current

- Active task/Worker：无。C16-F04 `NormalizeHappyEyeballs(config)` 已由 [#964](https://github.com/wcyws/xui/pull/964) 合入；冻结合同与证据见 [`workers/C16-F04.md`](workers/C16-F04.md)。
- 已交付 `advanced.HappyEyeballsConfig -> NormalizeHappyEyeballs`：四字段 typed config 返回不修改输入的 normalized copy，pinned 默认 `false/0/1/4`，显式非零值与 IPv6 true/false 原样保留；无业务错误、validation、fallback、outer 实例化或 caller 接入。
- 直接 consumer：C16-F01 `NormalizeSockopt`，之后经 C16-F03、C17-F02/F03、C17-F01 供 C10-F06/C23-F09；直接调用边已登记，consumer 尚未实现。
- C13-F06 relay 标识与 C15-F03 `allowInsecure`/removed-feature 仍是未裁决产品选择，只认 [`PRODUCT.md` 未决事项](../../core/PRODUCT.md#未决事项)；不得直接启动或自行选边。
- Blocker：无。C17-F02/F03 获得该 provider，但仍等待各自其他依赖；本次不预派下一 Function。

Session、worktree、SHA、测试与分支回收只查 Worker、Git 与 GitHub。
