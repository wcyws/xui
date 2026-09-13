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

真实链路：后继 N08-F05（本片不实现）→本函数→既有 N04-F01→官方 Xray config-test 命令；只关联检查结果，不表示配置已经运行。P0 为 Xray；不构造其他 Core adapter。

## 精确允许路径

Worker 仅新增：
- `internal/node/deploy/check_candidate_config.go`
- `internal/node/deploy/check_candidate_config_test.go`

Worker 仅维护本任务文档：
- `docs/pm/PM08/workers/n07-f03-check-candidate-config-1173.md`

PM 维护 `docs/pm/PM08/README.md` 与 catalog 中 N07-F03 的精确说明。禁止修改既有 N04-F01、共享 Bundle、旧 slots/slot.list/状态/恢复、有效配置/策略/counter，不启停 Core、不实现 Apply，不创建备用配置或无需求抽象。任何必要越界先向 PM 报精确路径和理由。

## 最小验证与完成

使用现有真实 N04-F01，无注入 mock tester；测试可用临时可执行进程 fixture 控制真实进程输出和退出码。证明成功、配置拒绝 exit 23、缺失 binary 启动失败的完整结果与 cause、本次标识及准确 binary/config argv 传递。测试中候选/有效配置与策略保持原样；不新增状态库测试工程。执行：

`PATH=/home/capi/.local/go1.27.1/bin:$PATH go test ./internal/node/deploy ./internal/node/xray`

同时检查新增 Go 文件 gofmt 与 `git diff --check`。记录实际修改链路、提交、验证及无越界结论。一个实现分支/PR；PM 审阅、合并、Issue 与 Worker/分支/worktree 收口。未授权变通/技术债：无。

## 文档与上下文责任

按 `docs/README.md` 唯一启动链进入本任务，读取自己目标代码、#1173、PM08 README及 DELIVERY/GITHUB 必要规则。不展开历史；无需新 Reference，既有 provider 是直接接口依据。Worker 在本文件保留有效接口与验证证据，整理过时任务状态；跨 owner 索引/合同缺口给 PM 精确交接，不改全局 canonical。文档冲突按 Worker→PM→Supervisor 上报，不自行补造业务合同。

## 执行证据

Worker Session `01a09895-6e04-7eb2-9cf0-914888a72d6f` 已在当前 capi 自身分配工作树启动，运行时核验为
`gpt-5.6-luna` / `max`、`danger-full-access`、approval `never`；初始 detached HEAD 为基线
`949124c7016fdb3bf3b236a801ffdf133675a53d`，随后按 PM 授权 checkout 唯一分支
`codex/pm08-n07-f03-1173`，分支起点为冻结提交 `ad184a3e92829fd36efbd956e21ccd139503519b`。

实际修改链路仅新增：

- `internal/node/deploy/check_candidate_config.go`：定义 `ConfigCheckResult`，单次直连
  `xray.TestConfig(binary, configPath)`，返回原样 `RevisionID`、`TestResult` 与 provider error；不写入状态、策略或有效配置。
- `internal/node/deploy/check_candidate_config_test.go`：使用临时真实可执行 fixture 证明成功、exit 23
  配置拒绝及缺失 binary；验证 exact argv、完整 stdout/stderr、revision 标识、`TestConfigError`/分类
  sentinel/底层 `exec` 或 path cause 保留；成功和 exit 23 场景均落盘候选、有效配置、策略哨兵并核对字节不变。

最小验证已通过：

`PATH=/home/capi/.local/go1.27.1/bin:$PATH go test ./internal/node/deploy ./internal/node/xray`

并通过新增 Go 文件 gofmt 与 `git diff --check`；当前无 workaround、技术债、业务状态修改或越界代码。

Worker implementation commit：`2dc975e5abc93674c439681c18c359c9b60a9960`；哨兵验证补正 commit：
`644d23a0`。唯一产品 PR：[#1174](https://github.com/wcyws/xui/pull/1174)，关联 `Closes #1173` 和 tracking `#41`。

PM 已独立审阅并运行两个目标包测试通过，确认真实 N04-F01 调用、结果/错误/cause保真与成功/拒绝的文件不变验证。实现无越界；原有 N04-F01、Bundle、slots/state、恢复和策略业务未修改。

PM 已同步 `FUNCTION_CONTRACTS.md` 与 `active_function_ownership.csv` 的 N07-F03 精确接口及 deploy 文件路径，原 catalog 路径冲突已解决；Function数量/调用边/永久ownership不变。Supervisor两文件current补丁由PM原样纳入同一PR。

Worker已在自身 `/home/capi/.codex/worktrees/d1c3/xui` clean detach，提交 `f097a4de58037f480764d9d853890fa1866f173e`；Worker正式任务completed后由PM归档；PM接管同一分支进行产品PR收口。合并及Session/worktree/分支回收的动态实况见 [tracking #41](https://github.com/wcyws/xui/issues/41)。本任务保留接口与验证证据，不作为新Worker执行入口。
