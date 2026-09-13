# Supervisor 执行提醒

职责、模型和并发只认 [DELIVERY](../core/DELIVERY.md)，启动与接管按 [Supervisor 路由](../routes/SUPERVISOR.md)。

## 当前执行

工程实现估算约30%，原统计口径见[进度报告](../core/PROGRESS_2026-09-13.md)，新增配置追踪后的覆盖为483/1571点。#1233已合并，原PM/Worker均自然完成并归档。#1235已确定输入衔接：下一项PM05 C11-F04薄聚合，之后PM06 C17-F01；实现进展查[PM05 tracking](https://github.com/wcyws/xui/issues/22)和fresh Role状态。最新证据与保全见[STATUS](../core/STATUS.md)。

正式 Supervisor `01a09aae-84e6-7570-b8ae-ac08f196fe2f` 已完成 fresh 接管并归档前任，继续执行已确定的输入聚合链。PM05 `01a09ab0-7225-7a92-9733-0b98c553e3ef` 已在独立 `b77d/xui` 启动 C11-F04；Astra medium、danger-full-access/never 已核验。PM负责冻结签名、唯一Worker及验收合并，后继仍为PM06 C17-F01。

## 执行边界

- 普通调度和技术选择自主处理，按需直接create_thread；失败且无任何回复立即停止创建，不反复新建。关键业务取舍、范围冲突及未授权业务删除才问用户。
- PM自然判断相关Zcode Reserve并返回具体短原因，Supervisor在自然调度/收口核验；按[协议](../core/ZCODE_COLLABORATION.md)执行。
- 主动履行文档维护职责，不等待用户提醒。修改文档须先理解相关内容和引用，直接删除失效、错误与冗余文本，同步索引；不得用追加和标注代替清理。保全用户原文与有效合同/证据。
- 中心保存与Push、唯一运行配置、两层额度、离线继续服务和高级patch身份边界以[PRODUCT](../core/PRODUCT.md)为准。已批准的Bundle/A-B迁移不重问；整个数据库、物理配置/二进制与失败恢复删除未授权。
- 保全共享工作区、前任c002的原ref/完整归档及历任指定资源；详见[STATUS](../core/STATUS.md)及其接管证据。目录缺失不等于已确认回收。
- 普通PM收口、接管确认和进度汇报不是停点。仍有待返回PM时继续高层监控。上下文污染开始影响理解时冻结新Function，让已派PM自然完成并等全部最终返回，再持久化交接；不以idle或阶段消息代替最终证据。
