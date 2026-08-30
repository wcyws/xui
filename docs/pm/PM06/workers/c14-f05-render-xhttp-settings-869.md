# C14-F05 — RenderXHTTPSettings(config, side)

任务：实现 PM06-owned typed XHTTP renderer。

- 包含的 Function ID：仅 C14-F05。
- 输入/输出：`RenderXHTTPSettings(config Config, side Side) (XHTTPSettingsJSON, error)`；`Side` 仅接受
  `inbound`、`outbound`，输出 typed `XHTTPSettingsJSON`，JSON 字段 `mode`。
- 主链：先调用 `ValidateTransport(KindXHTTP, config)`；valid 时读取 matching XHTTP arm；空 mode 输出
  `auto`，其余仅接受 `auto`、`packet-up`、`stream-up`、`stream-one`。当前 typed surface 无 side-specific
  字段，因此 inbound/outbound 输出相同，但非法 side 必须失败。
- 错误：settings arm/mode validator failure 或非法 side 均返回 `XHTTPSettingsJSON{}` + typed error；错误必须
  包含 side、path、validation_code。无 partial output、fallback、retry 或输入修改。
- 直接关系：C14-F05 → C14-F03；未来 caller 为 C17-F02/F03。本任务只用 caller-shaped test 证明两侧可消费，
  不实现或启动 compiler caller。
- 允许产品路径：`internal/xraymodel/transport/**`。
- 允许文档路径：`docs/pm/PM06/workers/**`；本文件保存 Worker current 与证据。
- 禁止范围：其他 renderer、C17-F01/F02/F03、outbound builder、maps/raw patch、Bundle/deployment/policy、
  shared validation framework、额外 XHTTP 字段、aliases/case normalization。
- 验证：inbound/outbound caller-shaped、空 mode→auto、四个明确合法 mode、validator/side failure、zero output、
  deterministic/input unchanged；`go test -count=1 ./internal/xraymodel/transport`、同包 race/vet、
  `go test ./internal/xraymodel/...`、gofmt、`git diff --check`。
- 删除边界：不得删除业务代码、fallback、兼容、备用或降级逻辑；确需删除立即停止并报 PM。
- 冲突边界：若实现要求改变 frozen signature、typed output、side/error 语义或扩张字段，停止并向 PM 返回
  精确位置、影响与待裁决项，不自行发明。
- GitHub：PM tracking #298；Function Issue #869；唯一 branch
  `pm06/c14-f05-render-xhttp-settings`；唯一产品 PR 尚未创建，完成后由同一 branch 创建并关联 #869/#298。
- baseline：`origin/main@cf8ee6e8003213303cb88bf6c91833c5ebf419b5`。
- Reference：无需额外读取；本任务精确合同与现有 C14-F01/F03 代码已足够。
- 文档整理：Worker 仅在本文件记录 Session、环境、branch/head、实现、验证、PR 和 Ready handoff；PM current、
  archive/index 与 tracking #298 由 PM 更新。
- 上下文：严格遵守 `docs/README.md` 唯一启动链；只读取本任务文件、目标代码与精确 C14-F03/F05 合同。
  不读取或管理 Zcode。

## 当前状态

- 状态：等待正式 Worker 启动验收；未授权实现。
- 正式 Worker Session、assigned worktree/cwd、权限、baseline、branch/head、token：待 PM 启动验收后回填。
