# 2026-08-23 Supervisor 上下文质量交接触发

本文件保留用户因当前 Supervisor 上下文质量风险而要求立即停止新调度、收尾并准备完整交接的原始表达。
动态状态以 `docs/core/STATUS.md`、`docs/user/SUPERVISOR_REMINDER.md` 和 fresh 查询为准。

> 我认为你可能已经接近被污染, 收尾这轮, 请准备好交接提示词

执行含义：本 Supervisor 立即停止新 Function/PM/Reviewer 调度，只完成现有 Role 的精确 checkpoint、current
状态持久化和完整可复制交接；不得因交接强停或丢弃 PM01 Worker 的进行中工作。
