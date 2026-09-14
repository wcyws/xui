# 单运行状态：删除批准与迁移约束

原协调：[Issue #1179](https://github.com/wcyws/xui/issues/1179)、[PR #1180](https://github.com/wcyws/xui/pull/1180)。业务删除已获用户[明确批准](../archive/2026-09-13_USER_RUNNING_STATE_APPROVAL.md)；本报告保存批准范围与技术依据，不代替产品验收。

## 范围与依据

原只读检查基线 `913e15cc5404c9a37795036c8bc6cb8c1f0e0a61`，定向读取 PRODUCT、相关 catalog、PM08/PM09/PM10 及必要 PM01 migration 合同；源码范围为 state/slots、slots migration/service、xray/deploy、metrics/IPC 与 collection-policy，未运行产品测试。

旧读链为 `core_slots → SlotRepo.GetPair → SlotService.GetSlots → slot.list / CollectSlotSnapshot`。已发布 v4 的 A/B 表/索引/seed 由真实 MigrateStateDB 注册，v5 已用于 collection-policy；不能因没有生产 caller 就推定不存在旧库，也不能改写 v4 或覆盖 v5。

`runtime_status.go` 的进程观察不能证明 requested revision 或限制执行；`ApplyPolicy` 的成功仅表示策略存储。这是区分未核实元数据与真实运行结果的依据。

## 已批准的迁移范围

PM08 integrating 范围为 N03-F07/F08、N07-F01、N02-F10，加 PM09 N10-F03 的必要直接适配和前向 schema 迁移。PM09 collector 永久 ownership 不变，PM01 runner/注册 ownership 不变。

1. 保留同一 state.db、schema_migrations、已发布 v1-v5 migration 身份与内容、现有 runner/注册结构；在最高已发布版本之后追加前向迁移。
2. 若存在唯一 active 槽，将其 revision/core/version/binary_path/config_path 元数据迁入唯一记录，明确为**未核实来源**；不存在 active 时单例记录为空。在同一事务删除 core_slots 表和 A/B 索引，非 active 槽元数据不保留。失败不提交，不维持双读双写或另建 legacy 表。
3. 替换 Slot/CoreSlot/SlotPair、SlotRepo.GetPair、GetSlots、A/B 专用诊断及测试，提供 RunningConfigRepo.Get/Upsert 和 GetRunningConfig。
4. slot.list handler 替换为 runtime.status/HandleRuntimeStatus，不保留旧命令别名或 SlotPair wire；PM09 CollectSlotSnapshot/SlotProvider 改为单运行配置 collector。
5. 保留 node_meta、traffic_counters、current_traffic_policy 和全部计数/raw baseline；保留配置/二进制文件、正在运行的服务及必要失败恢复副本与恢复能力。不删除整个 state.db、不回收物理文件、不停止服务。

用户接受取消 A/B 查询和 slot.list 兼容、删除非 active 槽元数据；旧客户端须改用 runtime.status。该批准独立于首片 Bundle 删除，不扩张为完整 Apply、启停 Core、资格执行或失败恢复删除。

## 运行记录约束与交付证据

旧 active 标签不填充已确认 running revision、不标 applied；新库/无 active 不种成功记录。读结果区分未核实来源与已确认运行结果，不能从旧字段加新 PID 拼接运行身份；真实核对/Apply 才能写入确认结果，失败不得推进 running revision。

具体 DTO、前向 migration、真实 SQLite 迁移/重开及 service→IPC/collector 读取验证见 [PM08 单运行状态任务](../pm/PM08/workers/running-state-1182.md)与 [PR #1184](https://github.com/wcyws/xui/pull/1184)。服务绑定和启动原语分别见 [PM01 service 任务](../pm/PM01/workers/n00-f03-xray-service-1188.md)、[PM08 Core 启动任务](../pm/PM08/workers/n04-f02-start-configured-core-1185.md)，不从旧未实现清单重新派遣。

真实运行身份确认、限制重施加和失败恢复的当前责任以 [PRODUCT](PRODUCT.md)、[ARCHITECTURE](ARCHITECTURE.md)和对应领域合同为准。systemctl start 的 nil、policy 存储、空计划或 unknown 回执均不能冒充完整 Push/Apply 成功。
