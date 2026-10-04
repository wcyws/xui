# C14-F05 — RenderXHTTPSettings(config, side)

当前有效扩展合同在 [完整 XHTTP 入站任务 #1859](xhttp-inbound-fields.md)。原 #869 只交 Mode 的范围、仅 mode JSON 断言及旧测试数量均为历史，不是完整现代字段能力或本轮验收要求；原 empty mode→auto、validator-before-side、typed零产物错误和 side/path/validation_code 继续保持。C14-F05→C14-F03、C17-F02/F03 consumer 关系不变。

## 原 Mode 交付证据

以下保留 #869 首版独有实现/验证与 lifecycle 证据，描述当时字段面，不覆盖当前任务。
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
- 原交付边界：当时 typed surface 仅 Mode，两侧输出相同；C17-F02/F03 caller、其他 renderer、Bundle/deployment/policy 未在 #869 实施。现代字段及生产入站链由上方新任务推进。

## PM 验收与 lifecycle closeout

- Worker Ready head：`e6b265afb5ca600d87b4c4f5db88a7446eea4ea1`；PM fixed-head 验收为 0 findings。
- Final accepted PR head：`07ff8030b063652043882751675f45618166cc6d`；唯一产品 PR #870 已合并，merge
  commit 为 `f156234706f386ba2df1624474b0e51e9442b1d4`；Function Issue #869 已关闭。
- PM 在 fixed head 与 merged main 分别验证 allowlist、调用链、数据流、错误结构、输入不变，并运行 focused
  test/race/vet、`go test ./internal/xraymodel/...`、gofmt 与 diff-check，均 PASS。
