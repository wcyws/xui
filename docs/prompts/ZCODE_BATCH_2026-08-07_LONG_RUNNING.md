# Zcode Long-Running Batch — 2026-08-07

> **HISTORICAL — DO NOT RUN.** 本文件只保留历史证据；当前唯一启动提示词在
> `docs/core/ZCODE_COLLABORATION.md`。不得从本文恢复旧 PM/Reviewer、独立 Session 或批次规则。

> 状态：已结束。用户于 2026-08-08 明确停止当时的 Zcode 批次。本文件仅保留历史审计，永不作为
> current 投放入口；当前任务只按 canonical 协议和 live frozen Issue 发现。

本批次优先分配耗时、代码量和验证量较大，但边界明确、不依赖复杂架构裁决的任务。禁止为了延长时间而增加无价值测试、安全扫描、抽象层或文档。

所有 Zcode Session 对自己的 Docker/隔离环境拥有完整权限；缺少依赖、包、运行时、CLI 或普通权限时直接使用 root/`sudo -n` 安装处理，不询问用户。记录新增依赖和版本后继续功能开发。

## 执行顺序

1. 先执行 `ZCODE_REVIEW_PM00_COMMON_RESULT_ERROR.md`，评审 PR #19。
2. PR #19 APPROVE 并合入 `main` 后，同时启动以下三个独立 Zcode Session：
   - `ZCODE_PM00_HTTP_COMMON_ADAPTERS.md`
   - `ZCODE_PM01_NODE_INSTALL_FOUNDATION.md`
   - `ZCODE_PM05_NEUTRAL_IR_FOUNDATION.md`
3. 三个任务必须分别从合并 PR #19 后的最新 `main` 创建分支，不得互相复用 worktree 或提交。
4. 每个任务只维护自己的 PM 路径、Issue、分支和 PR。返回后分别另开独立 Zcode Reviewer，不在实现 Session 自行合并。

## 并发与路径

| 任务 | Issue | 主要产品路径 |
|---|---:|---|
| PM00 HTTP common adapters | #23 | `internal/controller/httpapi/common/**` |
| PM01 Node install foundation | #24 | `cmd/xnode/**`, `internal/node/install/**` |
| PM05 Neutral IR foundation | #25 | `internal/xraymodel/ir/**` |

三个任务没有共享产品文件。`go.mod`、`internal/contracts/**`、全局 core 文档均为只读。若确需共享文件变更，停止并在对应 Issue 报告，不得擅自修改。

本批次预计总工作量超过 8 小时，但以真实功能完成和可复验证据为准，不以运行时长作为完成标准。
