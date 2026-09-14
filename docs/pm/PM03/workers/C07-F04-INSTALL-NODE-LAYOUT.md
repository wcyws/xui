# C07-F04 — InstallNodeLayout

状态：[PR #990](https://github.com/wcyws/xui/pull/990) 已合并为 `a56f0b87478ef6c92881e1ce9f777f943f8f7caa`，Function Issue #989 已关闭。

## 目标与 Function

- 唯一 Function：`C07-F04 InstallNodeLayout(plan)`。
- 用户价值：通过已交付 C05-F05 `RunStream`，一次幂等创建当前 XUI Node layout；这是 RunStream 的首个上层
  production consumer，并只推进未来 C07-F09。
- 不包含 C07-F01/F03/F05/F06/F07/F08/F09；不宣称后续 C02-F15/C26-F06 已接入。

## 冻结接口与行为

- 在 `internal/controller/bootstrap/layout.go` 定义 C07-F04 本地最小 plan；它只含只读、稳定 `NodeID`，不得
  创建共享 `BootstrapPlan`、步骤预览、版本、artifact 或任何 C07-F01 类型。
- 输入：`context.Context` + 本地最小 plan + 非 nil `sshtransport.StreamSink`；输出：`error`。
- 依赖：窄接口只表达 C05-F05 `RunStream(context.Context, string, string, sshtransport.StreamSink)
  (sshtransport.CommandResult, error)`；实现一次调用，不拥有连接或 transport lifecycle。
- 固定 command 必须精确等价于：

  ```sh
  umask 022; mkdir -p -- /usr/local/bin /etc/xui /etc/xui/agent /var/lib/xui /opt/xui /run/xui /var/log/xui
  ```

- 目录唯一事实源是 PM01 `internal/node/install/layout.go` 的 Layout 路径与 `CreateNodeDirectories`：上述七项均 0755；不得创建
  `/etc/systemd/system`，不得采用旧 `/opt/xnode`、`/var/lib/xnode`、`/etc/xnode`。
- `mkdir -p` 保证重复调用幂等；本 Function 不上传、安装、启动服务或初始化状态。

## 错误与日志

- 稳定 event：`BOOTSTRAP_LAYOUT`。
- context 已取消或 deadline 到期时原样返回 `context.Cause(ctx)`；不得包装。
- provider、sink、non-zero exit 的底层 cause 必须通过包装仍可 `errors.Is/As`；typed stdout/stderr 与 data
  原样交给 caller sink。
- 失败诊断只保留稳定 operation/event/phase/node_id 等安全上下文；不得记录完整 command、输出、credential
  或 secret。
- 不新增 Task/log abstraction，不 retry、fallback 或截断输出。

## GitHub / branch / baseline

- Function Issue：[#989](https://github.com/wcyws/xui/issues/989)
- PM tracking：[#269](https://github.com/wcyws/xui/issues/269)
- Exact source baseline：`origin/main@2df292e502c412682486d2d16896b10562a7a22e`
- PR：[#990](https://github.com/wcyws/xui/pull/990)，target `main`。

## 必须证明

- 精确一次 command、NodeID、同一 sink 调用；重复两次仍是同一幂等 command。
- stdout/stderr typed 实时透传；provider、sink、non-zero、cancel/deadline cause 边界。
- 使用真实 persisted Node/Auth/HostKey `ConnectionManager.RunStream` 的集成测试；不得用 fake 冒充该证据。
- fresh：`go test -count=1 ./internal/controller/bootstrap ./internal/controller/sshtransport ./internal/node/install`。
- focused RunStream 集成 `-race`、touched Go `gofmt -l` 为空、`git diff --check`。
- 修改链：persisted Node/Auth/HostKey → C05-F02 pool → C05-F05 RunStream → C07-F04 layout command → typed sink。

## 实现证据

- implementation head：`a2ac1e4` (`a2ac1e45bb67b468e54b241a1939965a389bd2ba`)。
- changed paths：`internal/controller/bootstrap/layout.go`、`internal/controller/bootstrap/layout_test.go`、本文件。
- 实现：本地 `InstallNodeLayoutPlan` 仅含稳定 `NodeID`；`LayoutInstaller` 通过窄 C05-F05 `RunStream` 接口将
  固定当前 layout command 精确调用一次，并把 caller sink 原样传入；不持有连接或 transport lifecycle。
- 证明：测试覆盖精确 command/NodeID/sink、重复两次幂等调用、typed stdout/stderr 透传、provider/sink/non-zero
  cause 的 `errors.Is/As`、cancel/deadline 原样返回，以及真实 persisted Node/Auth/HostKey
  `ConnectionManager.RunStream` 集成；集成确认 pooled connection 一次握手、两次独立 session 和 host-key 持久化。
- fresh 验证：
  - `go test -count=1 ./internal/controller/bootstrap ./internal/controller/sshtransport ./internal/node/install`
  - `go test -race -count=1 ./internal/controller/bootstrap -run '^TestLayoutInstallerInstallNodeLayoutUsesPersistedConnectionManagerRunStream$' -v`
  - `go test -race -count=1 ./internal/controller/bootstrap -run '^TestLayoutInstaller' -v`
  - touched Go `gofmt -l` 为空；PM 验收 diff-check 结果见下。
- 调用链：persisted Node/Auth/HostKey → C05-F02 authenticated pool → C05-F05 `RunStream` → C07-F04 layout
  command → caller typed sink。
- PM03 acceptance：exact head `c9e81ccd14696ab6fd2f1a0eb7cd9a717291d14b`，0 findings；PM 独立 fresh 三包
  测试、全部 `TestLayoutInstaller*` race、gofmt 与 diff-check 均通过。
- 原目录创建切片无未完成债；C07-F09 与 C02-F15/C26-F06 尚未实现，不把目录创建视为一键 Bootstrap 完成。

验证仅对应所列原交付版本；本轮为文档修复，未重跑产品测试。当前状态与入口见 [PM README](../README.md)。
