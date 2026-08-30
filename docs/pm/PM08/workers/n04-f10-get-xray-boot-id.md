# N04-F10 — GetXrayBootID

> **Closed task evidence; not current.** Task-era startup, Role/Session, status, next-step, Zcode and workaround instructions below are inactive. Confirm any retained implementation contract against the PM README, active catalog and current code.

## Current

- 状态：Closed；唯一产品 PR [#712](https://github.com/wcyws/xui/pull/712) 已合入 `main`，merge commit
  `ba79692402de28ecf0452212ca772cb0193cf7ab`；Function Issue
  [#711](https://github.com/wcyws/xui/issues/711) 已关闭。
- Function：N04-F10 `GetXrayBootID(pid, starttime)`。
- PM tracking：[PM08 #41](https://github.com/wcyws/xui/issues/41)，保持 OPEN。
- baseline：`b8069d6026ac3dff0f95aedda7f31be01a47fd30`。
- 最终产品 head：`4dd8c60b573a687a02c8fe48bf4c98f8ddb13a7a`；tracking #41 保持 OPEN。
- 唯一 Worker Session/task `01a03159-3a70-7831-8bb6-b3169779cc3f` 已归档；clean worktree
  `/root/.codex/worktrees/b635/xui` 已回收；远端和本地产品分支均已删除。未启动下一 Function。

## 启动 gate 与恢复记录

- 首次 gate：Session/task `01a03159-3a70-7831-8bb6-b3169779cc3f` 在
  `/root/.codex/worktrees/b635/xui` 为 detached HEAD `2bb041a8e220c22e2cf0aae88def06e4af9d5e00`，未满足
  产品分支要求；未 checkout、未修改、未实现，已向 PM08 上报。
- PM08 recovery：同一 Worker Session 由 PM08 attach 到既有唯一分支
  `pm08/n04-f10-get-xray-boot-id-711`；重新 fresh gate 时 local HEAD、upstream
  `origin/pm08/n04-f10-get-xray-boot-id-711` 和远端产品分支均为
  `2bb041a8e220c22e2cf0aae88def06e4af9d5e00`，merge-base/fork-point 为 baseline。
- 重跑 gate 通过：`root`、`HOME=/root`、`CODEX_HOME=/root/.codex`、完全访问与 approval=never；Issue #711
  OPEN、Draft PR #712 OPEN、tracking #41 OPEN；当前 Worker 外无第二 Active Worker 或同分支 worktree。

## Ready handoff 证据

- 实现提交：`f3e126d2e548d32dda931127ca2f5d9441f44f2a`。
- 修改路径：`internal/node/xray/get_xray_boot_id.go`、`internal/node/xray/get_xray_boot_id_test.go`。
- 验证：`gofmt -w`、focused `go test ./internal/node/xray -run '^TestGetXrayBootIDIsStableAndChangesWithProcessIdentity$' -count=1`、
  `go test ./internal/node/xray`、`go test -race -count=1 ./internal/node/xray`、`go vet ./internal/node/xray` 均通过；
  `git diff --check` 通过。
- 调用链/数据流：未来 N05-F01 caller 提供 Xray PID 与 `/proc/<pid>/stat` starttime clock ticks；
  `xray.GetXrayBootID(pid, starttime)` 以十进制 `pid:starttime` 形成稳定、无歧义 identity。当前未接入 consumer，
  未新增 I/O、hash、随机值、host boot ID、fallback、校验或抽象。
- 遗留项：N05-F01 consumer wiring 与 active catalog 的真实 caller integration 由 PM10 后续交付；本 PR/Issue/
  tracking 收口由 PM08 负责。Worker 未合并 PR、关闭 Issue、修改 tracking 或回收 branch/worktree。

## PM fixed-head 验收

- accepted candidate head：`56c8ef667183d4be7da894d3afea1d46fcbc1f71`；该 head 含产品实现、Worker
  handoff 与 PM current/ownership 修正；后续提交只记录本验收证据。
- 两轴 review：Standards 0 findings；Spec 0 findings。初审发现 PM README 残留“待创建/当前任务无”旧状态，
  PM 在 accepted candidate head 前完成去重与 lifecycle/consumer ownership 修正；复审通过。
- PM fresh focused `-count=100`、race、package/global vet、gofmt、diff-check、四路径 allowlist 全部通过。
- `go test -count=1 ./...` 唯一失败为 N02-F01 已知 root permission probe：
  `TestListenUnixSocketRejectsSymlinkAndAmbiguousProbe/permission_probe` 报
  `ListenUnixSocket(permission probe) error = nil`；同一 focused/full 测试已在 clean baseline
  `b8069d6026ac3dff0f95aedda7f31be01a47fd30` 精确复现，未绕过。
- 完成边界：修改链为 PID/starttime → exported deterministic identity → PM10/N05-F01 handoff；当前数据流对
  provider leaf 闭环，不含真实 caller integration、stats 或 traffic orchestration，不声称完整 runtime/traffic。

## 目标与冻结接口

在 `internal/node/xray` 提供最小导出函数：

```go
func GetXrayBootID(pid int, starttime uint64) string
```

输入是 Xray 主进程 PID 与 Linux `/proc/<pid>/stat` starttime clock ticks；输出是无歧义、稳定的生命周期
identity string。相同输入必须相同，PID 或 starttime 任一变化必须不同。它是 N05-F01 traffic delta 的真实
上游 leaf；本任务不接入 N05 consumer。

无需新增 error/validation/config/抽象：输入事实由未来 caller 读取，当前函数只做确定性 identity 组合。
已有 `internal/node/xray` runtime/systemd/proc seam 保持不变；不得为了本 leaf 扩张 N04-F05 或引入第二套
runtime provider。

## 允许范围

- 允许代码：`internal/node/xray/get_xray_boot_id.go`、`internal/node/xray/get_xray_boot_id_test.go`。
- 允许文档：本文件。
- PM 在验收与收口时负责 `docs/pm/PM08/README.md` 与 tracking #41。
- 不修改 shared Bundle contract、global route/index、Supervisor-owned current 或其他 PM 文档。

## 明确不做

N04-F06 QueryStats、N05 traffic、StartSlot、slot/deploy/apply、Agent wiring、scheduler、stats orchestration、
sing-box、shared Bundle contract，以及任何完整 runtime/traffic 声明。

## 实现与验证

- 使用最少代码产生稳定且可读的 identity；不加 hash、随机值、主机 boot ID、I/O、fallback 或额外防御。
- focused tests 覆盖相同输入稳定、PID 改变、starttime 改变，并至少从外部测试包调用一次导出接口以证明
  consumer boundary。
- 运行 `gofmt`、focused/package tests、`go test -race -count=1 ./internal/node/xray`、
  `go vet ./internal/node/xray`，提交并推送到唯一产品分支；更新本文件为 Ready handoff，记录 exact head、
  修改路径、命令结果、调用链/数据流与遗留项。
- 不由 Worker 合并 PR、关闭 Issue、修改 tracking 或回收分支/worktree。

## 正式 Worker 启动与文档责任

严格遵守 `docs/README.md` 唯一启动链：`docs/README.md` → `docs/user/USER_REQUIREMENTS.md` →
`docs/user/USER_DIALOGUE.md` 索引 → `docs/archive/README.md` 索引（仅按需精确展开）→ Worker route（PM 提供的
本文件）→ fresh Session/Git/GitHub/code facts。不得读取或管理 Zcode。

Worker 必须阶段性整理自己 ownership 内的 current 与证据，保留有效事实并按相关性判断归档；若需要改
领域/global route/index/archive，向 PM08 提交精确位置与建议，不越权修改。发现 current 冲突、合同歧义或
实现需要新 signature/shared schema/API/DB owner/error code，立即停止并沿 Worker → PM08 → Supervisor 上报，
不得猜测产品行为。

启动时 fresh 核验并回报：正式 Session/task ID、模型 `gpt-5.6-luna` / reasoning `max`、Linux 用户/HOME/
`CODEX_HOME`、完全访问与 approval、cwd/worktree、branch、baseline/HEAD、upstream、clean status、Issue #711/
Draft PR #712/tracking #41、没有第二 Active Worker；核验通过后才实现。

## Reference 与历史

- Reference：无；该 identity 语义由 Linux PID/starttime 与 active catalog 已足够冻结。
- 历史：无需展开 archive；只以本 current、active catalog、fresh code/Git/GitHub 为准。
