# XUI 当前状态

- 活动文档版本：v3.6 P0 架构裁决落地版
- 更新时间：2026-08-07
- 当前阶段：P0 架构裁决已写入活动 Catalog、PM 边界和实施顺序，可进入 Wave 1 准备
- GitHub：已在认证账户 `wcyws` 下创建私有仓库 `wcyws/xui`
- Git：本轮建立本地 `main` baseline 并推送 GitHub；以 `git log -1` 为实际 commit 证据
- 产品代码：尚未创建
- Active PM：无
- Active Worker：无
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

完整结论见 `docs/core/READINESS.md`。

## 下一步

1. 补充状态权威矩阵、PM 函数过滤视图和首个纵向上线切片；
2. 创建 Wave 1 PM tracking issues；
3. PM07 先落盘最小 Bundle contract，供 PM08 Apply 前评审和消费；
4. 按最多 2–3 个无冲突 PM 分批启动 Wave 1。

## 真实未完成项

- 产品代码 baseline；
- Go/React 产品骨架；
- 真实 Supervisor/Reviewer/PM/Worker 实施会话；
- 编译、SQLite、SSH、Xray、浏览器和 Node 自治验证；
- Reference 实际源码 checkout。

因此当前结论是：**P0 文档和任务边界已消除已知启动冲突，可以准备 Wave 1；这不表示产品代码已经完成。**

2026-08-07 更新：Repository Intake 发现的三个 P0 冲突已按用户裁决落地，详见 `docs/core/REVIEW_2026-08-07.md`；后续仍按 Wave 和 PM 隔离规则启动，不一次性激活全部 PM。
