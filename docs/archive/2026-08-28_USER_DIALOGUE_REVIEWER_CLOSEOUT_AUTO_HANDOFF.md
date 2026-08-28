# 2026-08-28 Reviewer 收口后的 Supervisor 自动交接

本文件保留本轮交接方式纠正的原始表达；current 行为仍以 Supervisor route、`DELIVERY.md`、
`SUPERVISOR_REMINDER.md`、`STATUS.md` 与 fresh Role/Git/GitHub 事实为准。

## 原始表达

> reviewer返回后准备交接提示词, 本次不要自动交接, 给我就行.

随后用户明确改为：

> 自动交接

## 当前有效含义

后一条指令覆盖前一条“一次性只给提示词”的安排。本轮 N05-F01 Reviewer 返回并完成 canonical 文档合并后，
当前 Supervisor 必须冻结新产品调度、持久化 fresh current，自动创建新的正式 Supervisor；只有继任者明确
完成 fresh 接管后，当前 Supervisor 才归档自己。
