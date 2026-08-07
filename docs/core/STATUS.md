# XUI 当前状态

- 活动文档版本：v3.6 P0 架构裁决落地版
- 更新时间：2026-08-07
- 当前阶段：首批 Zcode 实现已返回，进入合并前正式评审
- GitHub：已在认证账户 `wcyws` 下创建私有仓库 `wcyws/xui`
- Git：本轮建立本地 `main` baseline 并推送 GitHub；以 `git log -1` 为实际 commit 证据
- 产品代码：PM16 Web Foundation 与 PM07 Bundle contract 已在 PR 中，尚未合入 `main`
- Active PM：PM16（PR #10 待 Reviewer）、PM07（PR #12 待 PM08 消费者评审）
- Active Worker：PM16 `WEB-SCAFFOLD`、PM07 `BUNDLE-CONTRACT` 均已完成实现并进入评审
- Reference 源码：尚未拉取；`reference_projects/` 仅有占位文件

## 已完成

- 唯一文档入口和角色路由；
- 完整、无编号、主题化用户要求文件；
- Supervisor 防漂移摘要；
- 四角色 Skill；
- 18 个领域 PM 工作包；
- 541 个 Function ID 唯一 ownership；
- 641 条活动调用边；
- Wave 和端到端产品链；
- 7 个 Reference 的功能映射和 Manifest；
- 原始 v2.0 规划逐文件保全；
- 最终阶段性 Reviewer 全面沙盘。
- 用户新增的对话记录、防漂移、功能优先、root 开发、PM 并发和 GitHub Issue/PR 要求已进入正式文档。
- XUI Role 模型与 Session 层级已固定：Supervisor/Reviewer/PM 使用 `gpt-5.6-sol medium`，Worker 使用 `gpt-5.6-luna max`；正式 Role 每个新任务必须新建 Session，Subagent 不按 Role 管理。
- P0 Inbound 仅为 VLESS/Hysteria2；Traffic Policy/Binding 独立保存且不修改 Draft。
- PM 默认隔离；`internal/contracts/bundle` 由 PM07 唯一落盘，PM08 评审并消费，最小 contract 必须早于 PM08 Bundle Apply。
- 角色状态闭环已明确：Reviewer/PM/Worker 各自更新权属文档，Supervisor 通过 Git/PR、修改路径和验证命令抽查真实进度。
- 用户外部分流预留两个低交集 PM：PM16 `WEB-SCAFFOLD`（Issue #5）和 PM07 `BUNDLE-CONTRACT`（Issue #7）。Zcode 使用 GLM，因此对应提示词不携带 Codex 模型/reasoning 要求；Role ownership、独立 Session、文档和 GitHub 记录规则仍然适用。
- Reviewer 架构更正 PR #8 已合入 `main`（merge commit `b6cb124`），PM07 `BUNDLE-CONTRACT` 的启动门禁已满足，可以从该 commit 或更新的 `main` 开始。
- Zcode 已返回 PM16 PR #10 与 PM07 PR #12。Supervisor 已在隔离 worktree 独立复验：PM16 `npm ci`、`npm run typecheck`、`npm run build` 通过；PM07 使用 Go 1.25.0 执行 build、vet、test 通过，且 package imports 仅为 `encoding/json`、`errors`、`fmt`。

完整结论见 `docs/core/READINESS.md`。

## 下一步

1. 为 PM16 PR #10 启动独立 Reviewer Session，核对 Web Foundation 的规格、路径边界和可运行结果；
2. 为 PM07 PR #12 启动 PM08 消费者评审 Session，只在 PR 留反馈，不直接修改 PM07-owned contract；
3. 两条评审通过后分别合并；PM16 暂停至 Wave 3，PM07 contract 合并后解除 PM08 Bundle Apply 前置依赖；
4. 合并完成并更新状态后，再选择下一批最多 2–3 个无冲突 PM，当前不抢跑新功能。

## 真实未完成项

- 产品代码 baseline；
- Go/React 产品骨架；
- 真实 Supervisor/Reviewer/PM/Worker 实施会话；
- 编译、SQLite、SSH、Xray、浏览器和 Node 自治验证；
- Reference 实际源码 checkout。

因此当前结论是：**P0 文档和任务边界已消除已知启动冲突，可以准备 Wave 1；这不表示产品代码已经完成。**

2026-08-07 更新：Repository Intake 发现的三个 P0 冲突已按用户裁决落地，详见 `docs/core/REVIEW_2026-08-07.md`；后续仍按 Wave 和 PM 隔离规则启动，不一次性激活全部 PM。
