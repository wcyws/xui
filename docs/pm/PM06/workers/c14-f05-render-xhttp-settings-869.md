# C14-F05 — RenderXHTTPSettings(config, side)

> **Closed task evidence; not current.** Task-era startup, Role/Session, status, next-step, Zcode and workaround instructions below are inactive. Confirm any retained implementation contract against the PM README, active catalog and current code.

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
  `pm06/c14-f05-render-xhttp-settings`；唯一产品 PR [#870](https://github.com/wcyws/xui/pull/870) OPEN，
  由同一 branch 创建并关联 #869/#298。
- baseline：`origin/main@cf8ee6e8003213303cb88bf6c91833c5ebf419b5`。
- Reference：无需额外读取；本任务精确合同与现有 C14-F01/F03 代码已足够。
- 文档整理：Worker 仅在本文件记录 Session、环境、branch/head、实现、验证、PR 和 Ready handoff；PM current、
  archive/index 与 tracking #298 由 PM 更新。
- 上下文：严格遵守 `docs/README.md` 唯一启动链；只读取本任务文件、目标代码与精确 C14-F03/F05 合同。
  不读取或管理 Zcode。

## 当前状态

- 状态：C14-F05 已由 PM fixed-head 验收并合并；Worker lifecycle 已归档，未启动下一 Function。
- 正式 Worker Session：`01a050b5-1da9-7ce0-9f62-810286cc17e8`；启动验收时任务列表状态 `active`。
- assigned worktree/cwd：`/home/capi/.codex/worktrees/4722/xui`；当前 Linux 用户：`capi`；`HOME=/home/capi`；
  `CODEX_HOME=/home/capi/.codex`。
- 访问能力：`access=full`、`filesystem=unrestricted`、`sandbox=danger-full-access`、`approval=never`；
  `sudo -n -u root id -u` fresh 结果为 `0`，root capability 可用。
- GitHub auth：`gh auth status` fresh 显示账户 `wcyws` active、HTTPS、scopes `gist/read:org/repo`；
  `gh auth token` 与 `gh api user` 均成功（token 值未写入文档，API 用户为 `wcyws`）。
- fresh fetch 后 baseline：`origin/main@cf8ee6e8003213303cb88bf6c91833c5ebf419b5`。
- 初始为 detached HEAD，HEAD=`106d26f4957f3f6bd9d1112f5523d52e0be343ea`；本地与远端唯一目标分支
  `pm06/c14-f05-render-xhttp-settings` 均指向该 prep head，已附着到现有本地分支，未创建第二分支。
- implementation branch/head：`pm06/c14-f05-render-xhttp-settings@203d2e861e6788d07e77223fe686bff46701c1a5`；
  note evidence commit 后的 final worktree status：clean。
- 相关性 intake：按 `docs/README.md` 唯一启动链读取当前要求/对话与历史索引、Worker route/common delivery 规则、
  PM06 current、C14-F05/C14-F03 合同及 `internal/xraymodel/transport/**` 目标代码；无需额外 Reference，未读取或管理 Zcode。

## 实现与 Ready handoff 证据

- PM acceptance head：先将同一唯一 branch fast-forward 到
  `3ad6fda569b2d3d16fa8da8002153e75f5b0c76d`，保持 clean 后实施。
- Implementation commit：`203d2e861e6788d07e77223fe686bff46701c1a5`。
- 实现：新增严格 `Side`（仅 `inbound`/`outbound`）、typed `XHTTPSettingsJSON`（仅 JSON `mode`）、
  `RenderXHTTPSettings`；先调用 `ValidateTransport(KindXHTTP, config)`，空 mode 规范化为 `auto`，四个明确
  合法 mode 保持不变，两侧当前输出相同。validator/side failure 返回 zero output 与 namespaced typed
  `DomainError`，Context 稳定包含 `side`、`path`、`validation_code`；不修改输入，无 partial/fallback/retry。
- 修改路径仅为：
  - `internal/xraymodel/transport/xhttp.go`
  - `internal/xraymodel/transport/xhttp_test.go`
  - `internal/xraymodel/transport/transport_external_test.go`
  - 本 Worker note
  未修改 PM README、archive/index、其他 PM 路径或 Zcode。
- 测试覆盖：inbound/outbound external caller-shaped、空 mode→auto、`auto`/`packet-up`/`stream-up`/`stream-one`、
  missing settings arm、invalid mode、invalid side、validator-before-side 顺序、zero output、JSON 仅含 `mode`、
  deterministic 与 input unchanged。
- 验证结果：`go test -count=1 ./internal/xraymodel/transport`、
  `go test -race -count=1 ./internal/xraymodel/transport`、`go vet ./internal/xraymodel/transport`、
  `go test ./internal/xraymodel/...` 均通过；`gofmt -l` 无输出；`git diff --check` 通过。
- 删除事实：未删除任何业务代码、fallback、兼容、备用或降级逻辑。
- 限制/债务：当前 typed surface 无 side-specific 字段，inbound/outbound 有意输出相同；C17-F02/F03 caller、
  其他 renderer、Bundle/deployment/policy 不在本 Function 内；无新增技术债。
- 产品 PR：[#870](https://github.com/wcyws/xui/pull/870)，标题
  `[PM06][C14-F05] Render typed XHTTP settings`，关联 `Closes #869` 与 `Refs #298`；当前 branch head
  在 implementation commit 时为 `203d2e861e6788d07e77223fe686bff46701c1a5`，Ready handoff 待本 note
  evidence commit 推送后以 PR fresh head 为准。Worker 不合并 PR、不关闭 Issue、不启动下一 Function。

## PM 验收与 lifecycle closeout

- Worker Ready head：`e6b265afb5ca600d87b4c4f5db88a7446eea4ea1`；PM fixed-head 验收为 0 findings。
- Final accepted PR head：`07ff8030b063652043882751675f45618166cc6d`；唯一产品 PR #870 已合并，merge
  commit 为 `f156234706f386ba2df1624474b0e51e9442b1d4`；Function Issue #869 已关闭。
- PM 在 fixed head 与 merged main 分别验证 allowlist、调用链、数据流、错误结构、输入不变，并运行 focused
  test/race/vet、`go test ./internal/xraymodel/...`、gofmt 与 diff-check，均 PASS。
- Worker 终态核验确认 PR merged、Issue closed、远端产品 branch 已删除、accepted head 为 origin/main 祖先；
  worktree detach 到 exact merged main 且 clean。随后 Session 已归档，clean Worker worktree 与已合并本地
  产品 branch 已安全回收。
- 未删除业务代码、fallback、兼容、备用或降级逻辑；无新增技术债。C17-F02/F03 仅解除一个 renderer 依赖，
  本 lifecycle 未启动它们或其他 Function。
