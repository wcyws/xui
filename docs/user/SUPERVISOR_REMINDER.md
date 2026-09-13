# Supervisor 执行提醒

职责、模型和并发只认 [DELIVERY](../core/DELIVERY.md)，启动与接管按 [Supervisor 路由](../routes/SUPERVISOR.md)。

## 当前执行

工程实现估算约32%，原统计口径见[进度报告](../core/PROGRESS_2026-09-13.md)，新增F10/F04/F01/F21/F22后为186/534项、497/1571点（31.6%），不是端到端完成率。PM17 typed Draft 初始化/读取[#1254](https://github.com/wcyws/xui/pull/1254)和修改保存[#1259](https://github.com/wcyws/xui/pull/1259)均已验收合并，PM/Worker自然完成归档。C10/HTTP、同次冻结/预览、Agent写入及Push/Apply仍未闭合。

Supervisor `01a09af2-cdaa-7fe0-9c10-942574f87528` 因接管、跨 PM Review 与两轮 PM 通信后的上下文混杂风险冻结新 Function，并已等全部已派 PM 最终返回。现 F21/F22 PM 与 #1249 Reviewer 均完成归档，无待返回 Role；按[正式交接](../core/SUPERVISOR_HANDOFF_2026-09-13_DRAFT_STORE.md)创建继任继续真实中心输入链，不因普通 Function 收口停止项目。旧 stack 继续保全。

本次 `Zcode: published #291` 已核验，隔离示例不阻塞主线；#287无新增Reference ID。后续状态fresh查询，不把发布等同外部执行端运行。固定 Zcode 启动提示直接引用协作协议的“启动独立 Zcode 执行端”，不另写版本。

## 执行边界

- 普通调度和技术选择自主处理，按需直接create_thread；失败且无任何回复立即停止创建，不反复新建。关键业务取舍、范围冲突及未授权业务删除才问用户。
- PM自然判断相关Zcode Reserve并返回具体短原因，Supervisor在自然调度/收口核验；按[协议](../core/ZCODE_COLLABORATION.md)执行。
- 主动履行文档维护职责，不等待用户提醒。修改文档须先理解相关内容和引用，直接删除失效、错误与冗余文本，同步索引；不得用追加和标注代替清理。保全用户原文与有效合同/证据。
- 中心保存与Push、唯一运行配置、两层额度、离线继续服务和高级patch身份边界以[PRODUCT](../core/PRODUCT.md)为准。已批准的Bundle/A-B迁移不重问；整个数据库、物理配置/二进制与失败恢复删除未授权。
- 保全共享工作区、前任c002的原ref/完整归档及历任指定资源；详见[STATUS](../core/STATUS.md)及其接管证据。目录缺失不等于已确认回收。
- 普通PM收口、接管确认和进度汇报不是停点。仍有待返回PM时继续高层监控。上下文污染开始影响理解时冻结新Function，让已派PM自然完成并等全部最终返回，再持久化交接；不以idle或阶段消息代替最终证据。
