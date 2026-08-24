# 2026-08-24 等待当前 PM 完成后正式交接

本文件保留用户要求当前 PM 自然完成后停止本轮并进行 Supervisor 正式交接的原始表达。动态状态以
`docs/core/STATUS.md`、`docs/user/SUPERVISOR_REMINDER.md` 和 fresh 查询为准。

> 等待当前PM完成后交接, 不要催促

执行含义：Supervisor 不再启动下一 Function，不催促、不强停当前 PM；等待 PM 按正式生命周期完成 review、
合并和收口后，归档已结束 Role，fresh 核验全局事实，持久化 current checkpoint 并交付完整接手提示词。
