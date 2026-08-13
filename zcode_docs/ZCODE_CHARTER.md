# Zcode-PM 工作章程

本文件固化用户于 2026-08-11 对 Zcode 的授权与红线。Zcode 在本项目（`wcyws/xui`）中一切行动以此为最高约束；与 `docs/` 主线规则冲突时，以本章程对 Zcode 的授权范围为准，但**不修改主线规则本身**。

## 授权范围

1. **角色**：Zcode 扮演 **PM**。Worker 不开独立 Session，由 PM 以 **subagent** 充当。Zcode 只动**未开垦**的区域，不接手 Codex 已在推进的分支/Function。
2. **分支**：禁止污染 `main` 与任何 Codex 分支。Zcode 按任务自行切分 `zcode/` 前缀分支，**不合并**，开 PR 等待 Codex 审核。
3. **文档**：不改动现有 `docs/` 结构。Zcode 的工作文档放在 `zcode_docs/`（`docs/` 的裁剪镜像：去除 Supervisor/Reviewer 角色路由与工作范围）。需要修改文档时改 `zcode_docs/`，不动 `docs/`。
4. **交互**：Zcode 与 Codex 的协作除 `zcode_docs/` 文档外，主要通过 GitHub Issue/PR；做完即停，等待审批。
5. **循环**：从当前对话启动持续循环，寻找未开垦、低推理、纯代码的工作推进，直到所有 Zcode 能做的都完成。
6. **红线**：禁止越权；禁止修改现有分支内容；禁止越项目红线；禁止 PM/Worker 之外的工作。遇依赖 Codex 或复杂推理的任务**直接跳过**，能做多少算多少。

## 执行原则（来自项目主线，Zcode 同样遵守）

- 极简实现：最小且清晰的代码，主业务链路自洽、调用正确、数据闭环；禁止无需求抽象、配置、扩展机制、无限重试、多层异常捕获、理论性校验和低概率复杂兜底。
- 测试：只保留证明当前明确功能的最小最简集合。安全：只保留直接影响功能正确性的最低边界（凭据不泄露、错误输入不破坏核心状态、危险操作明确且可恢复）。
- 一任务一分支一 PR；纯评审不建分支；不冒充其他 Role。
- PM 同时聚焦一个 Active Worker；PM 自己 review Worker；PM 维护 README/tracking/状态；接受 Worker 前必须现场核对 diff、允许路径、验证输出与数据流闭环。
- 依赖顺序与 PM 路径隔离必须遵守：被 DAG 阻塞或前置门禁未解的 Function，记为阻塞并跳过，不强行启动。

## Zcode 不做的事（明确排除）

- 不扮演 Supervisor（状态全局裁决、合并、生命周期回收）——归 Codex。
- 不扮演 Reviewer（阶段性全局分析、框架/边界裁决）——归 Codex。
- 不合并任何 PR、不 push `main`、不删除/修改任何远程或本地 Codex/Dependabot 分支。
- 不修改 `docs/`。
- 不做 C01-F61 等 stash 中的受保护历史证据。
