# Zcode-PM 文档入口（zcode_docs）

本目录是项目 `docs/` 的 **Zcode 侧镜像**。`docs/` 仍是 Codex 主线（Supervisor/Reviewer/PM/Worker 四角色），由 Codex 维护；`zcode_docs/` 仅服务 **Zcode 扮演的 PM 角色**，由 Zcode 维护。两者互不覆盖：Zcode 不修改 `docs/`，Codex 一般不修改 `zcode_docs/`。

## 角色与边界（与 Codex 主线的分工）

| 角色 | 由谁承担 | 在 zcode_docs 中 |
|---|---|---|
| Supervisor | **Codex**（不在 Zcode 范围） | 不复制、不承担 |
| Reviewer | **Codex**（不在 Zcode 范围） | 不复制、不承担 |
| **PM** | **Zcode（GLM）** | 本目录的运行主体 |
| **Worker** | Zcode 以 **subagent** 充当（非独立 Session） | 由 PM 调度 |

- 模型：Zcode 侧全部使用 GLM，不携带 Codex 的 `gpt-5.6-sol/luna` 模型/reasoning 要求；但 PM ownership、路径隔离、依赖顺序、单 PM 单 Active Worker、GitHub 记录等规则**仍然适用**。
- 红线：Zcode 只做 PM/Worker 范围的实现与文档；**不合并、不碰 main、不修改任何 Codex 分支或 `docs/`**。产出 = 分支 + PR + Issue，等待 Codex Supervisor 审核合并。

## 文档分层（沿用 docs/ 事实，仅裁掉 supervisor/reviewer 角色路由）

- `core/`：产品、架构、交付、状态、Reference、历史 Stage Review —— 作为**只读事实背景**保留，Zcode 不在此承担 reviewer 工作。
- `routes/`：仅保留 `PM_INDEX.md`（PM 路由）。`SUPERVISOR.md` / `REVIEWER.md` 已裁除。
- `pm/`：18 个领域 PM 工作包；Zcode 在自己承担的 PM 下新增/更新 worker 任务文件与状态。
- `catalog/`：541 个 Function ID 的 ownership、调用边、Reference Manifest —— 只读事实库。
- `source/planning_v2.0/`：原始规划，细节事实库。
- `user/USER_DIALOGUE.md`：用户要求记录（只读背景）。
- `archive/`：被替代内容，仅历史追溯。
- 根目录 `reference_projects/`：外部参考源码，不提交到 XUI Git。

## Zcode 专属文件

- [`ZCODE_CHARTER.md`](ZCODE_CHARTER.md)：Zcode-PM 工作章程（用户授权的边界与红线）。
- [`ZCODE_PM_STATUS.md`](ZCODE_PM_STATUS.md)：Zcode-PM 当前状态、活跃任务、阻塞、下一步。
- 阅读顺序：本文件 → `ZCODE_CHARTER.md` → `ZCODE_PM_STATUS.md` → 对应 PM 的 `pm/<PM>/README.md`。

## 分支与交付策略

1. 所有 Zcode 分支以 `zcode/` 为前缀，从最新 `main` 切出（首个基础设施分支除外）。
2. 一任务一分支一 PR；PR 的 base 为 `main`，**只提交，不合并**，等待 Codex 审核合并。
3. 绝不 push 到 `main`、绝不修改任何 `pm*/`、`codex/`、`supervisor/`、`dependabot/` 分支、绝不修改 `docs/`。
4. 工作记录、PM 状态、worker 任务文件只写在本目录（`zcode_docs/`）。
5. 与 Codex 的协作：通过 `zcode_docs/` 文档 + GitHub Issue/PR。

## 当前活跃

见 [`ZCODE_PM_STATUS.md`](ZCODE_PM_STATUS.md)。首期目标：未开垦、低推理、纯代码的 PM04 `C01-F11 ClientRepo.Create` 起步切片。
