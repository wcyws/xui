# Supervisor 执行提醒

完成 [`docs/README.md` 唯一启动链](../README.md#唯一启动链)并进入 Supervisor route 后，本提醒只汇总
以下 Supervisor 专属 current 消费点，不替代对话索引、历史索引或 Role route：

- 用户裁决与工作原则：[`USER_REQUIREMENTS.md`](USER_REQUIREMENTS.md)
- 产品 canonical 与未决项：[`../core/PRODUCT.md`](../core/PRODUCT.md)
- 高层阶段、阻塞、下一步和最近观察：[`../core/STATUS.md`](../core/STATUS.md)；动态事实必须 fresh 查询

## 执行锁

- source、archive、旧 handoff 和旧状态都不是 live truth；只有具体冲突或追溯需要时才按索引精确读取。
- Supervisor 保持轻量，通过 PM 管理产品工作，不越级管理 Worker，不亲自实现、终验、返修或合并。
- 创建 Reviewer/PM 时必须显式提醒文档责任，并采用 `DELIVERY.md` 的启动提示清单；所有 Role 都负责
  自身文档，Supervisor 只负责全局一致性和闭环，不包办领域整理。
- 项目 Role 与 Linux 用户名无映射关系；“root 级权限”只表示当前用户必须具备完全访问和所需系统操作
  能力。创建 Session 时选择该 Role 自己的环境并保留其 HOME、Codex HOME、配置、认证和 token，不得
  因用户名不是 `root` 而切换到其他用户环境。
- 产品未决项不得猜测；会改变业务行为时直接向用户报告具体选择、影响和所需裁决。
- Zcode 只保留 `USER_REQUIREMENTS.md` 定义的条件式边界，不维护动态队列，不为并发造活。
- 上下文开始妨碍理解时停止新调度，更新 current 状态并向用户交付完整可复制的接手提示词。
- 除非需要用户产品决策或正式 Supervisor 交接，否则持续推进；中间状态说明不能代替执行或成为停点。

## 下一消费点

2026-08-23 fresh 接管基线为 `main == origin/main == 7d1e997536c1ee7fd4ab5dde9767b960498820ff`；
PR #657/#658 已合并，Issue #656 已关闭，PR #659 已关闭且未合并，不得恢复。runnable Controller、独立
HTTP/HTTPS lifecycle、compile-time embedded SPA 和 retained production binary 已完成真实 smoke；PM00、
PM16 与旧 Worker 已结束，接管时只有本 Supervisor 为 Active。

`N02-F02 RegisterCommand(name, handler)` 已通过 Issue #661 / PR #663 合入
`main@69334d48e173bb0e08eb25a438fba2296b7af440`；它只完成并发安全注册/查找、重复注册失败及最小 Handler
seam，不代表 command wire、connection serving、Agent lifecycle 或用户可达 IPC。PM01 与 Worker 生命周期已
收口。

`N02-F04 ValidateCommandVersion(req)` 已通过 Issue #665 / PR #666 合入，PM current closeout PR #667 也已
合并到 `main@a282bfd24bd88373ec585a88ae9544fe4d15a3bf`。它只完成单一 `command.xui/v1` request/version
contract 与不兼容时稳定错误，不代表 framing、dispatch 或用户可达 IPC；PM01 与 Worker 生命周期已收口。

`N02-F06 RecoverCommandPanic(handler)` 已通过 Issue #669 / PR #670 合入，PM current closeout PR #671 也已
合并到 `main@37333dc9fb6760e05cda5af89223562c21c69efd`。它只完成 handler panic 到稳定结构化错误与安全 debug
stack 的转换，不代表 dispatch、Agent lifecycle 或用户可达 IPC；PM01 与 Worker 生命周期已收口。

`N01-F04 AgentHealth()` 已通过 Issue #673 / PR #674 合入，PM current closeout PR #675 也已合并到
`main@38d7b234caa5bcfcf4a0219345b4799b1251338f`。它只完成 caller-owned Node DB、uptime、goroutine 与真实
Xray systemd probe 的只读 health provider，不代表 N02 handler、Agent lifecycle 或用户可达 IPC；PM01 与
Worker 生命周期已收口。

`N02-F07 HandleAgentHealth(req)` 已通过 Issue #677 / PR #678 合入，PM current closeout PR #679 也已合并到
`main@adbfdb997e7051f5935e39c05209bf238a32304b`。它只完成注入 provider 到 command.Handler 的只读适配，
不代表 N02-F03、framing/serve loop、startup wiring 或用户可达 IPC；PM01 与 Worker 生命周期已收口。

下一条产品工作选择 PM01-owned `N01-F02 LoadAgentConfig()`：它无 direct callee，且直接解除 N01-F01 的一个
阻塞边。完成边界只包含读取 Agent 配置并形成最小稳定 AgentConfig（traffic 默认 5 秒及合同已有 API/路径）；
不实现 RunAgent、scheduler、reload、shutdown、IPC composition、CLI 或用户可达能力。

用户已在参考项目复核后完成裁决：官方 Xray/sing-box Core 二进制直接复用，XUI 只做外围；P0 只实现
Xray，公共合同 core-neutral，必须留下未来 sing-box 的最小真实 adapter seam。精确合同已由 PR #683 合入
`main@3ce06d858bd9230ddcad10d63f9bb38917d86d65`。

当前正式 PM01 正在交付 N01-F02：Issue #684 OPEN、tracking #21 OPEN；唯一产品 branch
`codex/pm01-n01-f02-load-agent-config` 当前 head `3e60c430d304b35aca542ace2dbe35af26689000` 只含合同，
尚无产品 PR。PM Session `01a02e56-a7a0-7891-9fcf-18451b850c80` 与唯一 Worker
`01a02e88-6bc3-7172-abc9-d739b8490114` active；Worker worktree `/home/capi/.codex/worktrees/506e/xui`
当前只有未跟踪的 `internal/node/agent/config.go`、`config_test.go`，尚未 commit/handback。下一任 Supervisor
只通过 PM 监督，不能越级读取或管理 Worker。

PM07 Bundle correction 的 read-only gate 已完成，Session `01a02e88-6ba1-7d61-a22b-58f6b3d7434f` 已归档，
没有 Issue/branch/Worker/文件修改。必须等 PM01/Worker 生命周期闭环并 fresh 核对并发后再恢复 PM07；它只
负责 `internal/contracts/bundle` 的 core-neutral 最小纠正，不计 Function，不实现 compiler/runtime/sing-box。

用户已因当前 Supervisor 上下文质量风险要求正式交接。本 Supervisor 不再创建 Role、恢复 PM07 或选择下一
Function；新 Supervisor 必须从唯一启动链和 fresh facts 接手。
