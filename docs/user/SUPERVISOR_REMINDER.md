# Supervisor 执行提醒

职责、模型和并发只认 [DELIVERY](../core/DELIVERY.md)，启动与接管按 [Supervisor 路由](../routes/SUPERVISOR.md)。

## 当前执行

用户已手动开启持续工作。Supervisor `01a09c08-5794-7c00-9e45-99200ac78274` 在 assigned `a53d/xui` fresh 接管，前任 `01a09bcb` 已短确认并归档。接管 `origin/main=21412d1`，#1276 MERGED/#1275 CLOSED；真实 Astra medium/full-access/never、自有环境和保全哈希已核验。旧 PM/Worker 均归档，没有恢复旧 Role。

配置保存 PATCH 的适配器 #1278 与真实 Controller 装配 #1280 已交付，不重复终验。PM17已完成C02-F20 #1284/#1282，独立7项验证及树/最终包已核验，PM和Worker均自然最终归档；PM00 `01a09c14-7297-7182-9a1e-e853ac2793f9` 已在 assigned `e4e2/xui` 收到provider合并后的放行，开始接真实Controller。目标/Core/API/patch 来自持久 Document，预览不保存、不推进 applied、不代表节点运行成功。

唯一全局文档任务 #1281 / PR #1283；本轮[委派原文](../archive/2026-09-14_USER_DRAFT_HTTP_CONTINUATION.md)已保全。实现估算仍为191/534项、514/1571点32.7%，不是端到端完成率。尚未完成的新任务不提前计数。

PM17已在#1284修正PATCH router/app失效说明；PM04/PM06领域修订及旧stack保全沿用[前轮交接](../core/SUPERVISOR_HANDOFF_2026-09-14_DRAFT_HTTP.md)。启动fresh无Zcode返回；F20为主线必需provider，最终Reserve原因仍需PM实际Reference/触发事实短包核对。#291/#1265已经独立验收合mirror，不再接回。

接管阅读与两PM多轮通信已累积上下文负担，Supervisor现冻结新的Function派遣；PM00继续当前已授权装配并自然完成。待PM00最终短包返回、全部已派Role收口后，fresh持久化正式交接；不催停PM/Worker，不把阶段消息当最终返回。用户持续工作授权不变。

## 执行边界

- 普通调度和技术选择自主处理，按需直接create_thread；失败且无任何回复立即停止创建，不反复新建。关键业务取舍、范围冲突及未授权业务删除才问用户。
- PM自然判断相关Zcode Reserve并返回具体短原因，Supervisor在自然调度/收口以及等待PM的正常监控轮次主动核验返回，不等用户提醒；交接须带待验收项、fixed head和owner；按[协议](../core/ZCODE_COLLABORATION.md)执行。
- 主动履行文档维护职责，不等待用户提醒。修改文档须先理解相关内容和引用，直接删除失效、错误与冗余文本，同步索引；不得用追加和标注代替清理。保全用户原文与有效合同/证据。
- 中心保存与Push、唯一运行配置、两层额度、离线继续服务和高级patch身份边界以[PRODUCT](../core/PRODUCT.md)为准。已批准的Bundle/A-B迁移不重问；整个数据库、物理配置/二进制与失败恢复删除未授权。
- 保全共享工作区、前任c002的原ref/完整归档及历任指定资源；详见[STATUS](../core/STATUS.md)及其接管证据。目录缺失不等于已确认回收。
- 普通PM收口、接管确认和进度汇报不是停点。仍有待返回PM时继续高层监控。上下文污染开始影响理解时冻结新Function，让已派PM自然完成并等全部最终返回，再持久化交接；不以idle或阶段消息代替最终证据。
