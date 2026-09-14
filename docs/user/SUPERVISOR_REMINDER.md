# Supervisor 执行提醒

职责、模型和并发只认 [DELIVERY](../core/DELIVERY.md)，启动与接管按 [Supervisor 路由](../routes/SUPERVISOR.md)。

## 当前执行

用户最新要求“继续, 本次尽快收尾(不中断), 给我提示词 我手动交接”。本轮已停止新调度，唯一PM自然完成，没有待返回Role；收口唯一文档#1287/PR#1288后提供[完整提示](../core/SUPERVISOR_HANDOFF_2026-09-14_DRAFT_READ.md)，用户手动开启下一任，本任务不自动创建继任并保持可见。

Supervisor `01a09c55-ac73-76f2-bbd0-a6873fd24e18`在assigned `c4f1/xui`完成fresh接管，前任01a09c08已归档。自有环境、真实Astra medium/full-access/never、GH与保全哈希已核验。[本轮委派和最新收尾原文](../archive/2026-09-14_USER_COMPILE_HTTP_CONTINUATION.md)已保全。

本轮C10-F01 #1290 MERGED d88e0deb/#1289 CLOSED，独立5项验证与产品树一致已核验，最终包5655961746已回读；PM17 native最终后已归档，Worker自然最终归档、任务分支无。接口返回持久Draft与F08独立只读绑定视图；F08失败不回滚已完成初始化，无跨读取原子性，不造默认、不复制身份。下一步C02-F17及PM00真实GET装配，本轮未启动。

实现估算192/534项、517/1571点32.9%，不是端到端完成率，不重扫计数。PATCH和compile均已实际接入Controller，不重复F21/F22/F06/F03/F02/F18/F20/F01及已有装配；GET/UI/Profile/Agent写入/Push/Apply/中心确认和PM10账本资格仍有缺口。

PM17 README中F20待装配句已由#1290按#1286改为已消费；PM04/PM06修订与旧stack保全沿交接，Supervisor不越权领域文档或Worker管理。Zcode #291/#1265已验收仅合mirror，不再接回；F01为F17必需provider且无新Reference ID触发#287，none已核验。自然监控继续主动fresh检查公开返回，不声称后台唤醒。

## 执行边界

- 普通调度和技术选择自主处理，按需直接create_thread；失败且无任何回复立即停止创建，不反复新建。关键业务取舍、范围冲突及未授权业务删除才问用户。
- PM自然判断相关Zcode Reserve并返回具体短原因，Supervisor在自然调度/收口以及等待PM的正常监控轮次主动核验返回，不等用户提醒；交接须带待验收项、fixed head和owner；按[协议](../core/ZCODE_COLLABORATION.md)执行。
- 主动履行文档维护职责，不等待用户提醒。修改文档须先理解相关内容和引用，直接删除失效、错误与冗余文本，同步索引；不得用追加和标注代替清理。保全用户原文与有效合同/证据。
- 中心保存与Push、唯一运行配置、两层额度、离线继续服务和高级patch身份边界以[PRODUCT](../core/PRODUCT.md)为准。已批准的Bundle/A-B迁移不重问；整个数据库、物理配置/二进制与失败恢复删除未授权。
- 保全共享工作区、前任c002的原ref/完整归档及历任指定资源；详见[STATUS](../core/STATUS.md)及其接管证据。目录缺失不等于已确认回收。
- 普通PM收口、接管确认和进度汇报不是停点。仍有待返回PM时继续高层监控。上下文污染开始影响理解时冻结新Function，让已派PM自然完成并等全部最终返回，再持久化交接；不以idle或阶段消息代替最终证据。
