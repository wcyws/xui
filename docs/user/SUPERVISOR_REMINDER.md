# Supervisor 执行提醒

职责、模型和并发只认 [DELIVERY](../core/DELIVERY.md)，启动与接管按 [Supervisor 路由](../routes/SUPERVISOR.md)。

## 当前执行

本轮按用户最新要求停止，下轮由用户手动接续；不创建继任任务，保留完整[交接提示](../core/SUPERVISOR_HANDOFF_2026-09-14_COMPILE_PREVIEW.md)。PM04/PM17及其Worker全部自然完成归档，无待返回Role，任务分支已清理，旧stack和历任资源保全。

PM04同事务读取[#1266](https://github.com/wcyws/xui/pull/1266)、PM17真实持久配置编译预览[#1264](https://github.com/wcyws/xui/pull/1264)已独立验收并合并。当前实现估算187/534项、502/1571点（32.0%），口径见[STATUS](../core/STATUS.md)；不是端到端完成率。C10编辑service、HTTP/app装配、Profile来源、Agent同源配置写入与Push/Apply仍留后继。

Zcode #291已返回[#1265](https://github.com/wcyws/xui/pull/1265)，fixed `c19fa351e3810b0a5c87a66cae19f5bf245c2063`，目标zcode/docs-mirror，待新正式PM06独立验收；已纳入手动交接，下轮接管后优先安排，无需用户再次提醒。返回不是已验收；公开状态使用前fresh查询。固定Zcode启动提示只引用协作协议，不另写版本。

## 执行边界

- 普通调度和技术选择自主处理，按需直接create_thread；失败且无任何回复立即停止创建，不反复新建。关键业务取舍、范围冲突及未授权业务删除才问用户。
- PM自然判断相关Zcode Reserve并返回具体短原因，Supervisor在自然调度/收口以及等待PM的正常监控轮次主动核验返回，不等用户提醒；交接须带待验收项、fixed head和owner；按[协议](../core/ZCODE_COLLABORATION.md)执行。
- 主动履行文档维护职责，不等待用户提醒。修改文档须先理解相关内容和引用，直接删除失效、错误与冗余文本，同步索引；不得用追加和标注代替清理。保全用户原文与有效合同/证据。
- 中心保存与Push、唯一运行配置、两层额度、离线继续服务和高级patch身份边界以[PRODUCT](../core/PRODUCT.md)为准。已批准的Bundle/A-B迁移不重问；整个数据库、物理配置/二进制与失败恢复删除未授权。
- 保全共享工作区、前任c002的原ref/完整归档及历任指定资源；详见[STATUS](../core/STATUS.md)及其接管证据。目录缺失不等于已确认回收。
- 普通PM收口、接管确认和进度汇报不是停点。仍有待返回PM时继续高层监控。上下文污染开始影响理解时冻结新Function，让已派PM自然完成并等全部最终返回，再持久化交接；不以idle或阶段消息代替最终证据。
