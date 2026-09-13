# 单运行状态跨 PM 阶段 Review

协调 [Issue #1179](https://github.com/wcyws/xui/issues/1179)、[PR #1180](https://github.com/wcyws/xui/pull/1180)；[任务范围](REVIEW_REQUEST_2026-09-13_RUNNING_STATE.md)。以下为 Reviewer 返回的定向结论与推荐审批范围，本片业务删除已获用户[明确批准](../archive/2026-09-13_USER_RUNNING_STATE_APPROVAL.md)，本报告仍不是产品终验。

## 范围与证据

Reviewer `01a098b9-4f11-7441-b539-a7242f1ccbc4` 只读核对 PRODUCT、相关 active catalog/edges/完整合同、PM08/PM09/PM10 current，以及因 migration 注册交叉而必要的 PM01 state 合同。源码范围为 state/slots、slots migration/service、xray/deploy、metrics/IPC 与 collection-policy；历史仅定向前次 Apply Review 和 1Panel 报告，不是全仓审计。

基线 HEAD=origin/main=`913e15cc5404c9a37795036c8bc6cb8c1f0e0a61`；assigned `8891/xui` 干净 detached。capi 自身 HOME/CODEX_HOME/config/auth，GitHub `wcyws`，sudo 可用；真实 turn_context 为 Astra medium、完全访问、approval never。Go1.27.1 可用；未运行产品测试、改文件、创建实现分支或下级 Role。#1172/#1174/#1176 fresh 均 MERGED。

- Bundle→候选→TestConfig 已有真实代码；RunningConfigRepo、StartConfiguredCore、ApplyRunningConfig、ApplyBundle、RecordDeployment 尚未实现。
- 旧链为 `core_slots → SlotRepo.GetPair → SlotService.GetSlots → slot.list / CollectSlotSnapshot`。定位：`internal/node/state/slots/repository.go:83`、`internal/node/slots/service.go:23`、`internal/node/ipc/deployment/slot_list_handler.go:35`、`internal/node/metrics/slot_snapshot.go:25`。存在 SQLite/service/IPC 测试组装，未找到生产 composition。
- `migrations/node/slots/migrations.go` 的 v4 A/B 表/索引/seed 由 `internal/node/state/core/migrate.go:79` 真实注册。既有 v5 已用于 collection-policy，不得改写 v4 或覆盖 v5；不能由没有生产 caller 推定没有旧库。
- PM10 资格/限制执行尚缺；`internal/node/deploy/apply_policy.go:24` 的成功仅表示策略存储。`internal/node/xray/runtime_status.go` 只观察进程状态，不能证明 requested revision 或限制执行；现存 install 模板也未建立 Xray binary/config 与 service 绑定。

Supervisor 已核对 Reviewer completed/idle，归档正式任务并回收干净临时工作区；无待返回 Reviewer/PM。

## 已获批准的迁移范围

PM08 为 integrating owner：N03-F07/F08、N07-F01、N02-F10，加 PM09 N10-F03 的必要直接适配和 schema 前向迁移。这五个 Function 构成单状态存取与两条现有读取消费者的最小内聚组。不实施完整 Apply、启停 Core、资格/限制执行或失败恢复。

1. 保留同一 state.db、schema_migrations、已发布 v1-v5 migration 身份与内容、现有 runner/注册结构；在 fresh 最高版本后追加一次前向迁移。
2. 若存在唯一 active 槽，将其 revision/core/version/binary_path/config_path 元数据迁入唯一记录，明确为**未核实来源**；不存在 active 时单例记录为空。随后在同一事务删除 core_slots 表和 A/B 索引，非 active 槽元数据不保留。迁移失败不提交；不维持双读双写或另建 legacy 表。
3. 替换 Slot/CoreSlot/SlotPair、SlotRepo.GetPair、GetSlots、A/B 专用诊断及测试，提供 RunningConfigRepo.Get/Upsert 和 GetRunningConfig。
4. slot.list handler 替换为 runtime.status/HandleRuntimeStatus，不保留旧命令别名或 SlotPair wire；PM09 CollectSlotSnapshot/SlotProvider 改为单运行配置 collector。
5. 保留 node_meta、traffic_counters、current_traffic_policy 和全部计数/raw baseline；保留配置/二进制文件、正在运行的服务及必要失败恢复副本与恢复能力。不删除整个 state.db、不做物理文件回收、不停止服务。

用户已确认的影响：取消 A/B 查询和 slot.list 兼容、删除非 active 槽元数据；旧客户端须改用 runtime.status。旧 active 元数据升级后不再被当作已应用/实际运行标识，确认须由后续真实核对或 Push 完成。该范围为首片 Bundle 删除之外的新增批准，按此范围实施，不扩张至失败恢复删除。

## 合同与技术责任

旧 active 标签不填充已确认 running revision、不标 applied；新库/无 active 不种成功记录。读结果须区分未核实来源与已确认运行结果，不从旧字段加新 PID 拼接运行身份。此片不凭空实现确认过程，后续真实核对/Apply 才能写入已确认结果。

PM08 冻结单例 DTO、缺记录/未确认返回、requested 与 confirmed revision、Core 元数据和结果写入合同；失败不得推进 running revision。migration 编号、SQL/DTO/文件名和最小事务/错误实现由 PM 决定，无需逐项询问，不扩大通用框架。

允许路径与永久 ownership：

- PM08：`internal/node/state/slots/`、`migrations/node/slots/`、`internal/node/slots/service.go` 及替代/测试、`internal/node/ipc/deployment/slot_list_handler.go` 及替代/测试。
- PM09 文件级适配例外：`internal/node/metrics/slot_snapshot.go` 及替代/测试；永久 owner 仍 PM09，不扩 Controller polling/Dashboard/生产 Agent composition。
- PM01 必要例外：`internal/node/state/core/migrate_test.go` 的直接合同同步。优先通过现有 slotmigrations.Definitions 注册新 migration；确需修改 `migrate.go` 时仅限该文件并交接 PM01，runner ownership 不变。

## 最小验证与后继

供 PM 执行，本次没有测试通过声明：真实新库/旧 v4-v5 库→MigrateStateDB→RunningConfigRepo.Get→GetRunningConfig→runtime.status registry/handler；同一 service→PM09 collector。验证旧 active 来源保留但不成为 applied/running revision，非 active 数据按批准删除，其他 state/counter/policy 不变；真实 Upsert→重开→两条读取一致，读取错误与未确认事实如实返回。

该组只交付可调用的真实持久化/读取，不宣称生产 Agent composition 或完整 Push。完整 Apply 仍需真实 service/config 绑定、运行身份确认、PM10 资格/限制执行及恢复后重协调；不得用 systemctl start 的 nil、policy 存储、空计划或 unknown 回执冒充完成。本次没有证明另一项无需删除且合同已闭合的即时派遣能力。

## 文档交接

- Supervisor 保存本报告、request、STATUS、archive 索引；收到裁决后同步用户原文、requirements/dialogue/reminder。Review 与批准已完成，产品实现由 PM08 推进。
- 获授权 catalog 集成者据 PM 合同同步 `active_function_ownership.csv`、`FUNCTION_CONTRACTS.md` 的上述五个 ID 和后继边界，`active_call_edges.csv` 同步真实双方调用；`API_COMMANDS.md:105` 的 runtime.status 输出不能仍写 Slot pair。
- PM08 维护 README、新唯一任务与 #41，清除已结束 PM 仍待生命周期决定的陈旧表述；PM09 更新 collector 状态及 README:234“NodeSnapshot/store 不存在”的过时断言，承认既有最小 persisted readiness model，保留采集/生产接入缺口。PM01 只补必要 migration 交接；PM10 保持策略存储和执行缺口分离。
- 获授权文档集成者修正 `reference_manifest.yaml:155` 旧双槽排除语句。不需要为本片修改 REVIEWER/PM_INDEX/catalog README 或永久 module ownership，也不开展新 Reference 专项。
