# C14-F05 — RenderXHTTPSettings(config, side)

- 包含的 Function ID：仅 C14-F05。
- 输入/输出：`RenderXHTTPSettings(config Config, side Side) (XHTTPSettingsJSON, error)`；`Side` 仅接受
  `inbound`、`outbound`，输出 typed `XHTTPSettingsJSON`，JSON 字段 `mode`。
- 主链：先调用 `ValidateTransport(KindXHTTP, config)`；valid 时读取 matching XHTTP arm；空 mode 输出
  `auto`，其余仅接受 `auto`、`packet-up`、`stream-up`、`stream-one`。当前 typed surface 无 side-specific
  字段，因此 inbound/outbound 输出相同，但非法 side 必须失败。
- 错误：settings arm/mode validator failure 或非法 side 均返回 `XHTTPSettingsJSON{}` + typed error；错误必须
  包含 side、path、validation_code。无 partial output、fallback、retry 或输入修改。
- 直接关系：C14-F05 → C14-F03；caller 为 C17-F02/F03。
- 验证：inbound/outbound caller-shaped、空 mode→auto、四个明确合法 mode、validator/side failure、zero output、
  deterministic/input unchanged；`go test -count=1 ./internal/xraymodel/transport`、同包 race/vet、
  `go test ./internal/xraymodel/...`、gofmt、`git diff --check`。
- GitHub：PM tracking #298；Function Issue #869；唯一 branch
  `pm06/c14-f05-render-xhttp-settings`；唯一产品 PR [#870](https://github.com/wcyws/xui/pull/870) 已合并，
  由同一 branch 创建并关联 #869/#298。
- Reference：后续实现或修订遵循 [PM06 Reference 提示](../README.md#reference-提示)；本任务的既有交付证据如下。
- Implementation commit：`203d2e861e6788d07e77223fe686bff46701c1a5`。
- 实现：新增严格 `Side`（仅 `inbound`/`outbound`）、typed `XHTTPSettingsJSON`（仅 JSON `mode`）、
  `RenderXHTTPSettings`；先调用 `ValidateTransport(KindXHTTP, config)`，空 mode 规范化为 `auto`，四个明确
  合法 mode 保持不变，两侧当前输出相同。validator/side failure 返回 zero output 与 namespaced typed
  `DomainError`，Context 稳定包含 `side`、`path`、`validation_code`；不修改输入，无 partial/fallback/retry。
- 修改路径仅为：
  - `internal/xraymodel/transport/xhttp.go`
  - `internal/xraymodel/transport/xhttp_test.go`
  - `internal/xraymodel/transport/transport_external_test.go`
  - 本任务说明
- 测试覆盖：inbound/outbound external caller-shaped、空 mode→auto、`auto`/`packet-up`/`stream-up`/`stream-one`、
  missing settings arm、invalid mode、invalid side、validator-before-side 顺序、zero output、JSON 仅含 `mode`、
  deterministic 与 input unchanged。
- 验证结果：`go test -count=1 ./internal/xraymodel/transport`、
  `go test -race -count=1 ./internal/xraymodel/transport`、`go vet ./internal/xraymodel/transport`、
  `go test ./internal/xraymodel/...` 均通过；`gofmt -l` 无输出；`git diff --check` 通过。
- 限制/债务：当前 typed surface 无 side-specific 字段，inbound/outbound 有意输出相同；C17-F02/F03 caller、
  其他 renderer、Bundle/deployment/policy 不在本 Function 内；无新增技术债。

## PM 验收与 lifecycle closeout

- Worker Ready head：`e6b265afb5ca600d87b4c4f5db88a7446eea4ea1`；PM fixed-head 验收为 0 findings。
- Final accepted PR head：`07ff8030b063652043882751675f45618166cc6d`；唯一产品 PR #870 已合并，merge
  commit 为 `f156234706f386ba2df1624474b0e51e9442b1d4`；Function Issue #869 已关闭。
- PM 在 fixed head 与 merged main 分别验证 allowlist、调用链、数据流、错误结构、输入不变，并运行 focused
  test/race/vet、`go test ./internal/xraymodel/...`、gofmt 与 diff-check，均 PASS。
