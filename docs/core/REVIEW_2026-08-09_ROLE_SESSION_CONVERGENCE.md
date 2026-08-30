# Role Session 与交付规则系统收敛复核（2026-08-09）

> **Historical Review evidence; not current.** Task-era status, blocker, ownership, next-step and dispatch instructions below are inactive. Confirm retained contract evidence against current canonical, active catalog and code.

检查范围：`main@af56fae29223647d5e6fa7824134bd7d45c888fe` 的正式 Session、模型/创建者/并发、角色树、文档路由、用户信息保全、PM/Worker handoff 与 Supervisor merge/recovery、功能优先/最小测试/最低安全和 root 完全访问标准；只读核对 PR #98，不审批或修改该 PR。

结论：系统规则已收敛。正式 Role 必须是 Codex 独立可见、可恢复的新任务，Subagent 不得冒充；Supervisor/Reviewer/PM 固定 `gpt-5.6-sol medium`，Worker 固定 `gpt-5.6-luna max`，创建者和总并发 3 的规则一致；Reviewer 与 PM 是 Supervisor 下不同分支；PM 负责 review、返修和 Ready handoff，Supervisor 负责独立 gate、merge 与 recovery；用户要求、摘要、最小功能测试、最低安全边界和 root/独立 Codex 环境标准一致。

实况证据：当前 Reviewer 是任务列表中独立可见的 Codex task `019fe5a7-5cd5-72c0-bd1a-811e28cad098`，由 Supervisor task `019fe58b-37b7-7081-99e6-5cd074638a4d` 委派；本轮只有这两个 XUI 正式 Session 活动。Linux 用户为 `wcyws`、`HOME=/home/wcyws`，`sudo -n id` 返回 `uid=0(root)`，可读 `/etc/shadow`、可写 `/root`；worktree 是 `/home/wcyws/.codex/worktrees/fb33/xui`，baseline/main/origin-main 均为 `af56fae`，启动时工作区干净。filesystem unrestricted、sandbox disabled、approval never。

GitHub 证据：PR #98 为 Ready/Open、base `main`、exact head `ecad1053461eef5e0a0b446f4870a928084c0f71`，2/2 review threads resolved；Issue #97 和 PM tracking #38 均 Open；Reviewer 创建本证据 PR 前，唯一非 Dependabot Open 产品 PR 是 #98；本 Reviewer 文档 PR #99 创建后，Open 非 Dependabot PR 为 #98/#99，二者零文件重叠；仓库启用 `delete_branch_on_merge`。这些事实与 `core/STATUS.md` 和 Supervisor 摘要一致。

修复：PR #98 分支已包含最新 PM02 README，但 `main` 上该副本在合并前仍停留在 C04-F09 启动前状态。为避免新 PM 从 `main` 重复启动同一 Function，PM 路由与 GitHub 生命周期现在明确以 `core/STATUS.md` exact head、live PR metadata 和 PR 分支 README 处理 Ready handoff 过渡态；Supervisor 合并后必须确认 README 回到 `main` 并完成回收。未复制 PR #98 的 PM02 改动，避免制造冲突。

未解决风险：本次不验证或批准 PR #98 的产品实现；最终刷新时 GitHub API 返回 `MERGEABLE`，但仍应由 Supervisor 在 fixed-head gate 时独立判断。模型/reasoning 由正式任务创建参数和委派记录约束，当前线程读取接口不回显运行时 model 字段，因此只能确认配置要求与创建链，不能用该接口二次证明运行时字段。

下一步：Supervisor 先处理本 Reviewer 文档 PR，再独立 gate PR #98；不要启动下一 Function，直到 PR #98 的 merge、post-merge 验证和生命周期回收完成。
