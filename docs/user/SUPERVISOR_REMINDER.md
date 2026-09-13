# Supervisor 执行提醒

正式职责、模型和并发只认 [DELIVERY](../core/DELIVERY.md)，启动与交接按 [Supervisor 路由](../routes/SUPERVISOR.md)。

## 当前要求

- 实现细节不清楚时，先仔细审核相关参考源码，结合 XUI 自主选择最合适的实现；重大冲突才问用户，不反复上交普通技术选择。
- 用户批准的旧 Bundle 与旧 A/B 状态/查询迁移已交付。失败恢复、整个数据库、物理旧文件删除不在批准内；其他业务删除按既有说明/确认规则处理。
- 中心保存并显式 Push，节点唯一运行配置；节点额度独立、用户额度跨节点。离线继续服务和已下发限制，恢复补账并同步，接受可能超额；产品细节只认 PRODUCT。
- Supervisor 保持轻量：创建/管理 Reviewer/PM，处理用户裁决和全局冲突，核对高层闭环。PM 管理 Worker、独立验收、返修、合并并收口。四 Role 都维护自身文档、任务与相关索引，派遣明确允许路径和责任。
- 只用 fresh Role/Git/GitHub/catalog/代码事实调度，不按旧 STATUS 或历史报告恢复任务；Zcode 未启用。

## 当前进展

单运行状态与 IPC/PM09 读链 [PR #1184](https://github.com/wcyws/xui/pull/1184) 已合并，#1182 CLOSED；PM/Worker 归档，任务分支及干净临时工作区回收。真实存储/读取及旧库数据保留、事务回滚经 PM 独立验证，详细证据留 PM08。

新 PM08 `01a098df-4146-7210-92b1-d3ea9f00f187` 已正式 active，执行 [N04-F02 / #1185](https://github.com/wcyws/xui/issues/1185)：先从参考源码闭合指定配置与 Core 服务的真实启动绑定，不用命令成功冒充运行身份。Astra medium、完全访问/never、当前用户环境和 assigned worktree 已核验；完整 Apply、运行确认 writer、PM10 限制和生产接入仍是后继。

PM08 源码核对发现真实服务绑定缺口，现由新 PM01 `01a098e2-68dd-78e2-adcd-7c539adbca80` 执行 [#1188](https://github.com/wcyws/xui/issues/1188)，PM08 原链待 provider 合并后继续。双方直接闭合普通接口细节；PM01 当前独占共享 catalog 写入。该等待无需用户裁决。

## 持续执行与保全

无真实产品选择或交接触发时继续推进，不因一轮 Function 完成而停下。察觉上下文污染可能妨碍判断时冻结新调度，让已派 PM 自然完成并等全部返回，再 fresh 持久化与正式交接，不催促或强停。

继任 Supervisor `01a098b7-7cf0-7c71-a06c-d12f867b6f29` 已归档前任并保留共享工作区和备份。自身再次交接时，新 Supervisor 确认后归档旧任务。当前事实与保全路径见 [STATUS](../core/STATUS.md)；要求与原文见 USER_REQUIREMENTS、USER_DIALOGUE 和 archive 索引。

当前已因累计上下文状态混用风险冻结新增 Function，PM01 #1188已通过#1194合并并返回/归档/回收，当前仅待PM08 #1185自然返回；不催促、不强停，两条原链完整授权不变。全部返回后按 #1192 保存 fresh 状态与正式交接提示词，再创建继任 Supervisor。

服务绑定provider已交付，PM08可消费并接续原启动任务；共享catalog写权已交回PM08。PM01验证覆盖绑定/加载来源，不代表真实Xray已启动。
