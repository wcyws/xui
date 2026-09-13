# Supervisor 执行提醒

职责、模型和并发只认 [DELIVERY](../core/DELIVERY.md)，启动与接管按 [Supervisor 路由](../routes/SUPERVISOR.md)。

## 当前执行

用户已手动开启持续工作。Supervisor `01a09bac-b2da-7232-9b2e-8b143863f77e` 在assigned `ccd1/xui`接管并归档前任。PM17 `01a09bb2` 的 C10-F02 局部配置编辑保存已由 #1274 合入 `94515d2c`，#1273关闭；独立4项验收、产品树一致、PM/Worker自然最终与归档均已核对，产品分支已无。没有待返回Role。

接管阅读和本轮PM通信累积上下文负担后已冻结新Function，现收口唯一文档 [#1271](https://github.com/wcyws/xui/issues/1271) / [#1272](https://github.com/wcyws/xui/pull/1272) 并正式[交接](../core/SUPERVISOR_HANDOFF_2026-09-14_DRAFT_PATCH.md)，继任持续推进，不停在接管确认。当前实现估算189/534项、508/1571点（32.3%），口径见[STATUS](../core/STATUS.md)，不是端到端完成率。

F21/F22/F06/F03/F02已交付，不重复实施。F02按显式配置组局部替换并版本加一，F03保留caller显式版本；HTTP/app、其余service、Profile来源、同源Agent写入、Push/Apply/中心确认仍缺，按fresh依赖选择最小后继。PM04/PM06领域README后继修订责任见交接。

Zcode #291/#1265已独立验收并仅合mirror，不能再排队或计产品覆盖。本轮正常监控无待返回项；F02是主线必需provider且沿用Reference，无新ID触发#287。固定启动提示只引用协作协议。

## 执行边界

- 普通调度和技术选择自主处理，按需直接create_thread；失败且无任何回复立即停止创建，不反复新建。关键业务取舍、范围冲突及未授权业务删除才问用户。
- PM自然判断相关Zcode Reserve并返回具体短原因，Supervisor在自然调度/收口以及等待PM的正常监控轮次主动核验返回，不等用户提醒；交接须带待验收项、fixed head和owner；按[协议](../core/ZCODE_COLLABORATION.md)执行。
- 主动履行文档维护职责，不等待用户提醒。修改文档须先理解相关内容和引用，直接删除失效、错误与冗余文本，同步索引；不得用追加和标注代替清理。保全用户原文与有效合同/证据。
- 中心保存与Push、唯一运行配置、两层额度、离线继续服务和高级patch身份边界以[PRODUCT](../core/PRODUCT.md)为准。已批准的Bundle/A-B迁移不重问；整个数据库、物理配置/二进制与失败恢复删除未授权。
- 保全共享工作区、前任c002的原ref/完整归档及历任指定资源；详见[STATUS](../core/STATUS.md)及其接管证据。目录缺失不等于已确认回收。
- 普通PM收口、接管确认和进度汇报不是停点。仍有待返回PM时继续高层监控。上下文污染开始影响理解时冻结新Function，让已派PM自然完成并等全部最终返回，再持久化交接；不以idle或阶段消息代替最终证据。
