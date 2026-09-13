# Supervisor 执行提醒

职责、模型和并发只认 [DELIVERY](../core/DELIVERY.md)，启动与接管按 [Supervisor 路由](../routes/SUPERVISOR.md)。

## 当前执行

工程实现估算约32%，原统计口径见[进度报告](../core/PROGRESS_2026-09-13.md)，新增F10/F04/F01/F21/F22后为186/534项、497/1571点（31.6%），不是端到端完成率。PM17 typed Draft 初始化/读取[#1254](https://github.com/wcyws/xui/pull/1254)和修改保存[#1259](https://github.com/wcyws/xui/pull/1259)均已验收合并，PM/Worker自然完成归档。C10/HTTP、同次冻结/预览、Agent写入及Push/Apply仍未闭合。

Supervisor `01a09b40-cf12-7fe0-bab8-0e2f940c572d` 已接管并归档前任，正在持续推进真实中心输入链。PM04 `01a09b44-778a-7503-bf51-40389e879b34` 负责同一事务的 binding/GlobalClient 读取补强；PM17 `01a09b4d-4dcd-75a2-b1e7-d76e98313381` 已准备 C10-F06 同次 Draft/身份冻结与编译调用，待 PM04 provider 合并再启动实现。因完整接管与两条 PM 多轮通信的上下文混杂风险，已冻结后续新 Function，允许上述两任务自然完成并等全部 PM 最终返回后正式交接。既有 F21/F22、F04/F01 不重验或重派；精确 ownership 沿用 #1249，旧 stack 继续保全。

本次 `Zcode: published #291` 已核验，隔离示例不阻塞主线；#287无新增Reference ID。后续状态fresh查询，不把发布等同外部执行端运行。已接收 #291 返回 PR #1265，fixed `c19fa351e3810b0a5c87a66cae19f5bf245c2063`，待 PM06 独立验收；本轮冻结新派遣，正式继任接管后优先安排，不恢复旧 PM06。固定 Zcode 启动提示直接引用协作协议的“启动独立 Zcode 执行端”，不另写版本。

## 执行边界

- 普通调度和技术选择自主处理，按需直接create_thread；失败且无任何回复立即停止创建，不反复新建。关键业务取舍、范围冲突及未授权业务删除才问用户。
- PM自然判断相关Zcode Reserve并返回具体短原因，Supervisor在自然调度/收口以及等待PM的正常监控轮次主动核验返回，不等用户提醒；交接须带待验收项、fixed head和owner；按[协议](../core/ZCODE_COLLABORATION.md)执行。
- 主动履行文档维护职责，不等待用户提醒。修改文档须先理解相关内容和引用，直接删除失效、错误与冗余文本，同步索引；不得用追加和标注代替清理。保全用户原文与有效合同/证据。
- 中心保存与Push、唯一运行配置、两层额度、离线继续服务和高级patch身份边界以[PRODUCT](../core/PRODUCT.md)为准。已批准的Bundle/A-B迁移不重问；整个数据库、物理配置/二进制与失败恢复删除未授权。
- 保全共享工作区、前任c002的原ref/完整归档及历任指定资源；详见[STATUS](../core/STATUS.md)及其接管证据。目录缺失不等于已确认回收。
- 普通PM收口、接管确认和进度汇报不是停点。仍有待返回PM时继续高层监控。上下文污染开始影响理解时冻结新Function，让已派PM自然完成并等全部最终返回，再持久化交接；不以idle或阶段消息代替最终证据。
