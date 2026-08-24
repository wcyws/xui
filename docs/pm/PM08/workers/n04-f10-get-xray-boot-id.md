# N04-F10 — GetXrayBootID

## Current

- 状态：Active；唯一 Function Issue [#711](https://github.com/wcyws/xui/issues/711)，唯一产品分支
  `pm08/n04-f10-get-xray-boot-id-711`，唯一 Draft PR
  [#712](https://github.com/wcyws/xui/pull/712)。
- Function：N04-F10 `GetXrayBootID(pid, starttime)`。
- PM tracking：[PM08 #41](https://github.com/wcyws/xui/issues/41)，保持 OPEN。
- baseline：`b8069d6026ac3dff0f95aedda7f31be01a47fd30`。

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
