# PM06 — Xray Stream, Security & Compiler

- 范围：37 Functions / 108 Points；tracking [#298](https://github.com/wcyws/xui/issues/298)。
- 负责：`internal/xraymodel/transport`、`security`、`advanced`、`compiler`。
- 不负责：节点部署、Draft 持久化和 Web 表单。

## Current

- Active task：C16-F08 `RenderXMUX(config)`，Function [#959](https://github.com/wcyws/xui/issues/959)，分支 `pm06/c16-f08-render-xmux`；唯一正式 Worker 待启动验收。冻结合同见 [`workers/C16-F08.md`](workers/C16-F08.md)。
- 直接 provider：已完成的 C16-F07 `ValidateXMUX`。直接 consumers：C17-F02 `CompileInbounds`、C17-F03 `CompileOutbounds`，之后供 C17-F01；本任务不接入 caller。
- 合同只把现有 `advanced.XMUXConfig` 六字段无默认地映射为 pinned Xray JSON；失败返回零输出与项目既有 typed `DomainError`，不扩 schema、range parser、fallback 或 workaround。
- Blocker：无。Active Worker 只有正式 Session startup 验收通过后才计入。

Session、worktree、SHA、测试与分支回收只查 Worker、Git 与 GitHub。
