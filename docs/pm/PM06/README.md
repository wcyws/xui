# PM06 — Xray Stream, Security & Compiler

- 范围：37 Functions / 108 Points；tracking [#298](https://github.com/wcyws/xui/issues/298)。
- 负责：`internal/xraymodel/transport`、`security`、`advanced`、`compiler`。
- 不负责：节点部署、Draft 持久化和 Web 表单。

## Current

- Active task/Worker：无。最近完成 C16-F02 `ValidateSockopt(config)`；Function [#968](https://github.com/wcyws/xui/issues/968)，产品 PR [#969](https://github.com/wcyws/xui/pull/969)，实现 head `a1e948a2ef7f3430bca86e07f829754b5816dc1f`；合同与证据见 [`workers/C16-F02.md`](workers/C16-F02.md)。
- 已交付 `HappyEyeballsConfig -> NormalizeHappyEyeballs -> SockoptConfig -> NormalizeSockopt -> ValidateSockopt`：validation 消费现有 typed config，按 pinned Xray 校验 TCP fast-open 类型/upper bound、domain/address strategy enum，以稳定顺序返回不修改输入的 `ir.ValidationReport`；HE present 且 empty/AsIs 返回非阻断 warning，absent 或非 AsIs 不提示；不渲染 JSON、不改写 TProxy 的 pinned default-to-Off 行为。
- 交付链：C16-F04 -> C16-F01 -> C16-F02 -> C16-F03 -> C17-F02/F03 -> C17-F01 -> C10-F06/C23-F09；C16-F02 已提供给唯一直接 consumer C16-F03，但本次不预派或宣称更下游已解锁。catalog 中 C16-F03 -> C16-F02 直接边已存在，无需重复修改。
- C13-F06 relay 标识与 C15-F03 `allowInsecure`/removed-feature 仍是未裁决产品选择，只认 [`PRODUCT.md` 未决事项](../../core/PRODUCT.md#未决事项)；不得直接启动或自行选边。
- Blocker：无。唯一下一依赖是 C16-F03 `RenderSockopt(config)`；C17-F02/F03 仍等待 C16-F03 和各自其他依赖。

Session、worktree、SHA、测试与分支回收只查 Worker、Git 与 GitHub。
