# N04-F05 — GetRuntimeStatus

> **Closed task evidence; not current.** Task-era startup, Role/Session, status, next-step, Zcode and workaround instructions below are inactive. Confirm any retained implementation contract against the PM README, active catalog and current code.

## Current

- 状态：已交付并完成生命周期收口；无 Active Worker。
- exact Session/task ID：`01a02ecc-f74e-7652-850a-b637d230b548`
- 模型：`gpt-5.6-luna`；reasoning：`max`
- Linux 用户/HOME：`capi` / `/home/capi`
- 权限事实：filesystem `unrestricted`；approval `disabled/never`
- cwd/worktree：`/home/capi/.codex/worktrees/e41f/xui`
- 产品 baseline：`8b245f25e285f819ab8720701f57498eeac56aa5`
- setup head：`b016093809b00a1bda185f76725511e6271dcd0b`
- 产品分支：`pm08/n04-f05-runtime-status-692`，已从远端和本地删除
- 实现提交：`b03935b7b5c83a700b1f63bc8114a1af5db2131f`
- Function Issue：[#692](https://github.com/wcyws/xui/issues/692)，已关闭
- PM tracking：[#41](https://github.com/wcyws/xui/issues/41)
- PR：[#693](https://github.com/wcyws/xui/pull/693) 已合并，merge commit `7bb9f2bbd0ab8fd156384a263a3ced097e4526b0`；PR 关闭 #692 并链接 tracking #41。
- fresh GitHub uniqueness：启动时 #692 为 OPEN、无 assignee且目标分支无 PR；最终仅有 #693，按 `N04-F05` 查询未发现其他同 Function Issue/PR/Worker 或同名 branch。

## 任务

只实现 N04-F05 `GetRuntimeStatus()`：P0 读取真实 Linux/systemd/process 事实，返回
`xray.service` 的 main PID、当前 RSS bytes、started_at 和最新 main-process exit status。
该 API 是只读 snapshot provider，不改变服务或进程状态。

## 接口与调用关系

- 输入：provider/context 之外无业务输入。
- 输出：稳定的 `RuntimeStatus`，包含 PID、RSS、started_at、exit status。
- direct callee：无。
- 后续 direct caller：N04-F02、N04-F04、N07-F04、N07-F08、N10-F02；本任务不实现这些调用方。
- 默认生产实现固定观察 P0 `xray.service`；只保留让 focused test 可替换命令/文件事实源的最小 seam。
- inactive/exited 是可观察运行状态，不等同于查询失败；无法取得或解析所需 systemd/process 事实才返回保留 cause 的 contextual error。

## 允许路径

- 产品与测试：`internal/node/xray/**`
- 文档：`docs/pm/PM08/README.md`
- Worker current/history：`docs/pm/PM08/workers/n04-f05-get-runtime-status.md`

禁止修改 `PRODUCT`、`STATUS`、catalog、user docs、共享 contract、全局配置/schema、production consumer
或其他 PM 路径。若实际实现必须越界，立即停止并向 PM08 报告精确路径、原因和影响，不自行扩权。

## 明确不做

不实现 start/stop/restart/reload、stats、用户变更、Slot、deployment、scheduler、compiler、Agent wiring、
sing-box adapter、第三 Core registry；不增加配置、fallback、retry、复杂抽象或低概率理论防御。

## 验证与完成证据

- focused unit tests 覆盖 active process facts、inactive/exited facts、事实源失败和解析失败；至少一条通过
  exported provider API 的 caller-shaped integration test。
- 保持错误 cause 可由 `errors.Is`/`errors.As` 追溯，并包含 module/function/unit/phase 等可用上下文。
- `gofmt`、`go test -race ./internal/node/xray`、`go vet ./...`、`go test ./...`。
- 列出 exact changed paths，证明 allowlist、调用链、数据流和无副作用边界。
- Worker 提交并推送唯一分支，创建唯一非 Draft PR，PR 同时关联 #692 与 tracking #41；PM08 在固定 head
  做 Standards + Spec 双轴 review，所有返修继续使用同一 Worker/分支/PR。

## 验收与收口

- exact implementation head：`b03935b7b5c83a700b1f63bc8114a1af5db2131f`；此前 Ready handoff 文档证据提交：`cffab59747abb738622ffc71b090155c6e85acd6`；PR #693 与返修均继续同一分支。
- PM08 acceptance：reviewed code head 固定为 `85845af63232905d9f1d54c38b89f383124e9e0b`；Standards 0（hard 0、judgement-call smells 0），Spec 0。
- PM fresh verification：`go test -race -count=1 ./internal/node/xray`、`go vet ./...`、`go test -count=1 ./...`、gofmt、`git diff --check`、严格四路径 allowlist，全部通过。
- exact changed paths：`internal/node/xray/runtime_status.go`、`internal/node/xray/runtime_status_test.go`、`docs/pm/PM08/README.md`、`docs/pm/PM08/workers/n04-f05-get-runtime-status.md`；严格 allowlist 通过。
- 生产数据源：`systemctl show xray.service` 的 `MainPID`、`ExecMainStartTimestamp`、`ExecMainStatus`；active PID 的 `/proc/<PID>/status` `VmRSS`；仅读。
- 行为：active 返回 PID/RSS bytes/started_at/exit status；inactive/exited 的 PID 0 与 systemd 退出事实正常返回，不读 `/proc/0`；命令、文件或解析失败返回带 module/function/unit/phase 且保留 cause 的 contextual error。
- 验证：`go test -race ./internal/node/xray`、`go vet ./...`、`go test ./...`、gofmt、`git diff --check` 均通过；focused tests 覆盖 active、inactive/exited、systemd failure、systemd parse failure、`/proc` read failure，并经 exported provider API 调用。
- 边界：未实现任何 production caller、lifecycle mutation、stats、user/slot/deployment、scheduler/compiler、Agent wiring、sing-box/第三 Core、配置、fallback、retry；无 planned technical debt。
- 生命周期：产品 PR #693 合并后 #692 已关闭；Worker Session `01a02ecc-f74e-7652-850a-b637d230b548` 已归档，clean worktree 已回收，远端/本地产品分支已删除。最终 closeout PR [#694](https://github.com/wcyws/xui/pull/694) 仅更新本文件与 PM08 README，未启动下一 Function。

## 文档责任与历史

Worker 在本文件保存任务 current、实现/测试/PR/提交证据，并同步 PM08 README 的 Active Worker/Ready
状态。按相关性去重、修正过时 current；本任务无需要默认展开的旧历史，仅在 N04-F05/Core runtime 当前
合同与 fresh 事实冲突时按 `docs/archive/README.md` 精确读取。需要跨出上述文档路径迁移历史或更新索引时，
只把精确位置与建议交给 PM08，不自行修改。

## 冲突

当前无。任何 current 文档、代码、GitHub 或产品语义冲突均立即报 PM08，不自行猜测。
