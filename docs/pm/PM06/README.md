# PM06 — Xray Stream, Security & Compiler

- 范围：37 Functions / 108 Points；tracking [#298](https://github.com/wcyws/xui/issues/298)。
- 负责：`internal/xraymodel/transport`、`security`、`advanced`、`compiler`。
- 不负责：节点部署、Draft 持久化和 Web 表单。

## Current

- Active task：C16-F03 `RenderSockopt(config)`；Function [#970](https://github.com/wcyws/xui/issues/970)，draft PR [#971](https://github.com/wcyws/xui/pull/971)，唯一分支 `pm06/c16-f03-render-sockopt`，Worker task [`workers/C16-F03.md`](workers/C16-F03.md)。唯一 Worker Session `01a053b7-644d-7720-b0ac-7c2c1f121e49` 启动门禁失败后已停止且未实现；不得创建第二个 Worker。
- 最近完成 C16-F02 `ValidateSockopt(config)`；Function [#968](https://github.com/wcyws/xui/issues/968)，产品 PR [#969](https://github.com/wcyws/xui/pull/969)，实现 head `a1e948ae18e1038417f938e18ec8e5f414628ee5`；合同与证据见 [`workers/C16-F02.md`](workers/C16-F02.md)。
- 已交付 `HappyEyeballsConfig -> NormalizeHappyEyeballs -> SockoptConfig -> NormalizeSockopt -> ValidateSockopt`：validation 消费现有 typed config，按 pinned Xray 校验 TCP fast-open 类型/upper bound、domain/address strategy enum，以稳定顺序返回不修改输入的 `ir.ValidationReport`；HE present 且 empty/AsIs 返回非阻断 warning，absent 或非 AsIs 不提示；不渲染 JSON、不改写 TProxy 的 pinned default-to-Off 行为。
- 当前 C16-F03 冻结流为 `NormalizeSockopt(input) -> ValidateSockopt(normalized) -> typed SockoptJSON`；invalid 返回零输出和稳定 typed DomainError，warning-only HE empty/AsIs 成功渲染。providers 为 C16-F01/C16-F02，direct consumers 为 C17-F02/F03；本任务不接入 consumers。
- C13-F06 relay 标识与 C15-F03 `allowInsecure`/removed-feature 仍是未裁决产品选择，只认 [`PRODUCT.md` 未决事项](../../core/PRODUCT.md#未决事项)；不得直接启动或自行选边。
- Blocker：唯一 Worker 在 assigned worktree fresh 执行 `sudo -n -v` 返回 `sudo: a password is required`，无法证明冻结要求的 sudo/root 能力，因此不算 Active；其 worktree 保持 detached 在 pre-Worker head `d8111767453363f8bcf8eef59a9bd9d4ebfa03e6`，无修改。Issue/PR/branch/worktree/Session 均保全，等待 Supervisor 处理该正式 Role 环境 blocker；C17-F02/F03 继续等待本 Function和各自其他依赖。

Session、worktree、SHA、测试与分支回收只查 Worker、Git 与 GitHub。
