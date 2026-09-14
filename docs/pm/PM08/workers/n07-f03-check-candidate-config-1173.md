# N07-F03 — CheckCandidateConfig

## 任务与接口

PM08；唯一 Function N07-F03；[Worker Issue #1173](https://github.com/wcyws/xui/issues/1173)；[PM tracking #41](https://github.com/wcyws/xui/issues/41)。
基线 `949124c7016fdb3bf3b236a801ffdf133675a53d`；唯一实现分支 `codex/pm08-n07-f03-1173`。PM Session `01a09893-cbd7-7a12-8944-153010cca4f9`。

目标：为本次临时候选配置提供真实 N04-F01 测试结果，检查成功或失败均不提交有效配置、策略或运行状态。

冻结 Go API，位于现有 `internal/node/deploy` 包：

```go
type ConfigCheckResult struct {
    RevisionID string
    TestResult xray.TestResult
}
func CheckCandidateConfig(revisionID, binary, configPath string) (ConfigCheckResult, error)
```

直接调用现有 `xray.TestConfig(binary, configPath)` 一次，将原样 revisionID 和完整 TestResult 返回；原样返回 provider error。无需新 tester 接口、错误种类、Passed 标记或配置校验。binary 与候选文件均为调用方明确提供，无默认或配置来源扩展。结果即使失败仍带本次 RevisionID。`errors.Is/As` 必须保留 N04-F01 类别、TestConfigError 和底层 cause；stdout/stderr 不截断或改写。

真实链路：已交付的 [N08-F05 CheckBundleConfig](n08-f05-check-bundle-config-1175.md)（[PR #1176](https://github.com/wcyws/xui/pull/1176)）→本函数→既有 N04-F01→Xray config-test 命令。N08-F05 已在 production 源码直接调用本函数；规划上层 N08-F06 ApplyBundle 仍未实现。只关联检查结果，不表示配置已经运行。P0 为 Xray；不构造其他 Core adapter。

## 原交付范围与证明

原实现只新增 `internal/node/deploy/check_candidate_config.go` 及对应测试，维护本任务文档。
未修改 N04-F01、共享 Bundle、有效配置/策略/counter 或启停/恢复行为。
原验证使用真实 N04-F01 adapter 和临时可执行 fixture，证明 exact argv、成功、exit23、缺 binary、
完整输出/cause 及候选/有效配置/策略字节不变；fixture 不是官方 Xray 发行版验收。
下列命令结果属于原固定版本，本轮未重跑产品测试。当前文档任务及权限见 [PM README](../README.md)。

## 执行证据

实现冻结：`ad184a3e92829fd36efbd956e21ccd139503519b`。

实际修改链路仅新增：

- `internal/node/deploy/check_candidate_config.go`：定义 `ConfigCheckResult`，单次直连
  `xray.TestConfig(binary, configPath)`，返回原样 `RevisionID`、`TestResult` 与 provider error；不写入状态、策略或有效配置。
- `internal/node/deploy/check_candidate_config_test.go`：使用临时真实可执行 fixture 证明成功、exit 23
  配置拒绝及缺失 binary；验证 exact argv、完整 stdout/stderr、revision 标识、`TestConfigError`/分类
  sentinel/底层 `exec` 或 path cause 保留；成功和 exit 23 场景均落盘候选、有效配置、策略哨兵并核对字节不变。

最小验证已通过：

Go 1.27.1：`go test ./internal/node/deploy ./internal/node/xray`

并通过新增 Go 文件 gofmt 与 `git diff --check`；当前无 workaround、技术债、业务状态修改或越界代码。

Worker implementation commit：`2dc975e5abc93674c439681c18c359c9b60a9960`；哨兵验证补正 commit：
`644d23a0`。唯一产品 PR：[#1174](https://github.com/wcyws/xui/pull/1174)，关联 `Closes #1173` 和 tracking `#41`。

PM 已独立审阅并运行两个目标包测试通过，确认真实 N04-F01 调用、结果/错误/cause保真与成功/拒绝的文件不变验证。实现无越界；原有 N04-F01、Bundle、slots/state、恢复和策略业务未修改。

PM 已同步 `FUNCTION_CONTRACTS.md` 与 `active_function_ownership.csv` 的 N07-F03 精确接口及 deploy 文件路径，原 catalog 路径冲突已解决；Function数量/调用边/永久ownership不变。Supervisor两文件current补丁由PM原样纳入同一PR。

Worker 最终提交 `f097a4de58037f480764d9d853890fa1866f173e`；PR #1174 已合并为 `31b9fdda`，#1173 关闭，旧 Worker/工作区/分支已收口。证据见 [tracking #41](https://github.com/wcyws/xui/issues/41)。本任务保留接口与验证证据，不作为新Worker执行入口。
