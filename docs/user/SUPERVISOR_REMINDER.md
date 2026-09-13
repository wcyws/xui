# Supervisor 执行提醒

职责、模型和并发只认 [DELIVERY](../core/DELIVERY.md)，启动与接管按 [Supervisor 路由](../routes/SUPERVISOR.md)。

## 当前执行

用户已手动开启持续工作。Supervisor `01a09bcb-abb2-7222-8c0f-56d13bb502e3` 在 assigned `cc55/xui` fresh 接管，前任 `01a09bac` 已确认归档；#1272 MERGED/#1271 CLOSED，接管 main `fe956eca`。前轮 F02 #1274/#1273 与 PM/Worker 归档已核验；不恢复旧 Role。

当前 PM17 `01a09bce-d148-7322-9844-c61c9ba0ce22` 已实际创建于 `c15a/xui`，负责 C02-F18 局部保存 HTTP adapter，真实启动权限与自有环境已核验，HTTP合同已由 #1277 / PR #1278 冻结。先消费真实 F02，再由 PM00 接入共享 router/app；独立适配器不冒充 Controller 入口已经上线。全局文档唯一任务 #1275 / PR #1276，原文与接管结果见 STATUS。PM00 `01a09be2`已实际创建于d4a7/xui，只读准备接线，等F18合并及最终包后再派Worker。本轮持续推进，不停在接管或普通 Function 收口。

F21/F22/F06/F03/F02已交付，不重复实施。F02显式配置组替换并版本加一，F03保留caller版本；其他HTTP/service、Profile、同源Agent写入、Push/Apply/中心确认仍缺。实现估算189/534项、508/1571点32.3%，不是端到端完成率。PM04/PM06后继领域修订责任沿用[前轮交接](../core/SUPERVISOR_HANDOFF_2026-09-14_DRAFT_PATCH.md)。

Zcode #291/#1265已独立验收并仅合mirror，不再接回。本轮自然调度/等待/收口继续fresh查返回；F18 none已核验：主线必需provider、无新Reference ID触发#287。固定启动提示只引用协议。

## 执行边界

- 普通调度和技术选择自主处理，按需直接create_thread；失败且无任何回复立即停止创建，不反复新建。关键业务取舍、范围冲突及未授权业务删除才问用户。
- PM自然判断相关Zcode Reserve并返回具体短原因，Supervisor在自然调度/收口以及等待PM的正常监控轮次主动核验返回，不等用户提醒；交接须带待验收项、fixed head和owner；按[协议](../core/ZCODE_COLLABORATION.md)执行。
- 主动履行文档维护职责，不等待用户提醒。修改文档须先理解相关内容和引用，直接删除失效、错误与冗余文本，同步索引；不得用追加和标注代替清理。保全用户原文与有效合同/证据。
- 中心保存与Push、唯一运行配置、两层额度、离线继续服务和高级patch身份边界以[PRODUCT](../core/PRODUCT.md)为准。已批准的Bundle/A-B迁移不重问；整个数据库、物理配置/二进制与失败恢复删除未授权。
- 保全共享工作区、前任c002的原ref/完整归档及历任指定资源；详见[STATUS](../core/STATUS.md)及其接管证据。目录缺失不等于已确认回收。
- 普通PM收口、接管确认和进度汇报不是停点。仍有待返回PM时继续高层监控。上下文污染开始影响理解时冻结新Function，让已派PM自然完成并等全部最终返回，再持久化交接；不以idle或阶段消息代替最终证据。
