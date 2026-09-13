# Supervisor 执行提醒

正式职责、模型和并发只认 [DELIVERY](../core/DELIVERY.md)，启动与交接按 [Supervisor 路由](../routes/SUPERVISOR.md)。

## 当前要求

- 实现细节不清楚时，先仔细审核相关参考源码，结合 XUI 自主选择最合适实现；重大冲突才问用户，不反复上交普通技术选择。
- 用户批准的旧 Bundle 与旧 A/B 状态/查询迁移已交付。失败恢复、整个数据库、物理旧文件删除不在批准内；其他业务删除按说明/确认规则处理。
- 中心保存并显式 Push，节点唯一运行配置；节点额度独立、用户额度跨节点。离线继续服务和已下发限制，恢复补账并同步，接受可能超额；产品细节只认 PRODUCT。
- Supervisor 保持轻量：管理 Reviewer/PM、用户裁决和全局冲突，核对高层闭环。PM 管理 Worker、独立验收、返修、合并并收口。每个 Role 维护自身文档、任务与相关索引，派遣明确路径、环境、模型、验证和交接责任。
- 只用 fresh Role/Git/GitHub/catalog/代码事实调度，不按旧 STATUS 或历史报告恢复任务；Zcode 未启用。

## 当前进展与交接

单运行状态 #1184、服务绑定 #1194、指定配置启动 #1190 均已合并，相关 Issue 关闭，全部已派 PM 返回并归档；Worker、分支及干净临时工作区已回收。两项测试例外已闭合，无待返修项。PM 验证通过不代表真实 systemd/Xray 已部署，也不代表完整 Apply、运行确认 writer、PM10 限制或生产接入完成。

当前 Supervisor `01a09913-773d-70f0-be5a-dd40a7e23fc1` 已完成 fresh 接管，前任 `01a098b7-7cf0-7c71-a06c-d12f867b6f29` 已确认并归档，保留 afd7 工作区。[正式交接](../core/SUPERVISOR_HANDOFF_2026-09-13_RUNTIME.md) 仅作交付证据。N04-F08 已通过 #1200 交付并完成真实 Xray 验证与 PM/Worker 回收；现派正式 PM10 接通 N06-F06 直接消费者。运行确认 writer 仍缺可信 revision 来源，完整 Apply 缺资格/限制链；热移除不等于存量连接全断或配额链完成。

无真实产品选择或交接触发时继续推进。再次察觉上下文污染风险时，冻结新调度，让已派 PM 自然完成、等全部返回，再持久化交接，不催促或强停。

共享 `/work/xui`、原始备份、root 旧任务与本次 assigned 工作区保留，具体路径见 [STATUS](../core/STATUS.md)。要求与原文见 USER_REQUIREMENTS、USER_DIALOGUE 和 archive 索引。
