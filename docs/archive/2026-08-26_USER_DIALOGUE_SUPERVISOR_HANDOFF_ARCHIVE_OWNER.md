# 2026-08-26 Supervisor 交接归档责任纠正

本文件保留用户对新旧 Supervisor 停止与归档顺序的最新原始表达。当前执行规则以
`docs/routes/SUPERVISOR.md` 和 `docs/user/USER_REQUIREMENTS.md` 为准。

> supervisor交接规则修改一下, 老的supervisor创建新对话接替supervisor后, 停止对话. 由新的supervisor确认后归档老的.  请修改一下, 文档最小化改动, 不要升级/扩大

执行含义：旧 Supervisor 创建继任 Supervisor 对话后停止自己的对话；新 Supervisor 完成 fresh 接管并确认后，
归档旧 Supervisor 任务。只调整停止与归档责任，不改变交接触发条件、Role 边界或其他生命周期规则。
