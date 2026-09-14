# C15-F01 — CreateSecurity(kind)

- 包含的 Function ID：C15-F01。
- 输入/输出：`CreateSecurity(kind)` 接受仅 `none`、`tls`、`reality`；返回 typed `SecurityConfig`。
- 合同：none 不产生 settings；tls/reality 各自只激活对应 typed settings arm；合法输入确定性；未知 kind
  返回 zero value + error，无 fallback、默认猜测、partial output 或外部状态修改。
- 直接关系：为 PM05 C12-F08 提供类型面。
- 代码风格：按现有 `internal/xraymodel/transport.CreateTransport` 收敛最小 `Kind`、typed settings/config、
  sentinel error 与 constructor，不新增无需求抽象。
- 验证：none/tls/reality 形状、unknown kind error + zero output、一个 caller-shaped typed usage、输入不变
  （如适用），以及 focused test/race/vet/build、gofmt、`git diff --check`。

- 实现：新增 PM06-owned `Kind`（`none`、`tls`、`reality`）、`TLSSettings`、`RealitySettings`、
  `SecurityConfig`、`ErrUnsupportedKind` 与 `CreateSecurity`。
- 语义：`none` 只返回 `KindNone` 且不激活 settings；`tls` 只激活空 typed `TLSSettings`；`reality` 只激活空
  typed `RealitySettings`；未知 kind 返回 `SecurityConfig{}` 与 sentinel `ErrUnsupportedKind`。
- 修改路径：
  - `internal/xraymodel/security/security.go`
  - `internal/xraymodel/security/security_test.go`
  - `internal/xraymodel/security/security_external_test.go`
- 验证结果：
  - `go test ./internal/xraymodel/security`：通过。
  - `go test -race ./internal/xraymodel/security`：通过。
  - `go vet ./internal/xraymodel/security`：通过。
  - `go build ./internal/xraymodel/security`：通过。
  - `gofmt`：通过；`git diff --check`：通过。
- 测试覆盖：none/tls/reality arm 形状、确定性、unknown kind sentinel error + zero output，以及外部
  `security_test` caller-shaped typed usage。
- 环境证据：因容器初始缺少 Go，按交付规则安装 Ubuntu `golang-go`；Go 1.25 toolchain 已就绪用于验证。
- 产品 PR：[#858](https://github.com/wcyws/xui/pull/858) MERGED，标题
  `[PM06][C15-F01] add typed security constructor`，base `main`，head
  `pm06/c15-f01-create-security`。final PR head 为
  `c7ec562622b2b5f7a6594ddbb34f5e590a8c20a0`，merge 为
  `98bbccb80bea2e5dd132d938a0cf042cf1b9a6d0`；#857 已关闭。
