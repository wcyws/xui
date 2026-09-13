# 单运行状态与直接读取链

Issue [#1182](https://github.com/wcyws/xui/issues/1182)，PM tracking [#41](https://github.com/wcyws/xui/issues/41)，PM09 [#805](https://github.com/wcyws/xui/issues/805)，PM01 [#21](https://github.com/wcyws/xui/issues/21)。五 ID：N03-F07、N03-F08、N07-F01、N02-F10、N10-F03。唯一分支 `codex/pm08-running-state-1182`；基线 `81be36bb0d355405dc13046c1be63c0dde9f3d5a`。无临时变通或未完成债授权。

## 目标与冻结合同

真实 SQLite 单例→repository→service→runtime.status registry/handler，同一 service→PM09 collector。仅交付持久化及可调用消费者，不宣称生产 Agent composition 或完整 Apply。

- 保留 v1-v5 migration 内容与身份；在现有 slot Definitions 追加 v6，runner 的每 migration 事务覆盖建表、active 来源迁移、删旧表及 migration 记录。新库/无 active 不种单例；唯一 active 的 revision/core/version/binary/config 保留为未核实来源，删除 core_slots 及其索引/非 active 元数据。其他 state、policy、counter/raw baseline、文件和服务不动。
- 保留现有 owned package 路径，替换为 `RunningConfigRepo.Get() (*RunningConfigState, error)`、`Upsert(state RunningConfigState) error`，`RunningConfigService.GetRunningConfig()`、`NewRuntimeStatusHandler`（command=`runtime.status`）、`RunningConfigSnapshotCollector.CollectRunningConfigSnapshot()`。无旧 API/命令别名。
- DTO 使用显式 JSON 字段：`sourceRevisionId`（仅未核实旧来源）、`requestedRevisionId`、`runningRevisionId`、`coreType`、`coreVersion`、`binaryPath`、`configPath`、`runtimeState`、`status`。runtimeState/status 复用 Bundle 现有枚举。metadata 描述已确认 running 或未核实 source，不描述失败的候选。迁移仅 sourceRevisionId 与 metadata 有值，runtimeState=unknown，status 为空；running/requested 为空。缺记录返回 nil,nil / wire null；读取失败保留 error/cause，不能变成成功状态。
- Upsert 写调用者提供的真实最终观察，不执行确认、探测或 Apply。applied 仅允许 succeeded 且 requested=running 非空；unchanged/restored 仅允许 failed，running 必须为已有已确认 revision，保留已有 Core/路径；unavailable/unknown 不携带 running，不得宣称 succeeded。拒绝失败推进 revision 或替换运行 metadata；校验/写入失败不改变原记录。写入由一个事务闭合，错误保留 cause。已确认写入清除 sourceRevisionId。普通技术细节由 Worker 沿此合同最小实现，有冲突先报 PM。
- 不加入 PID 推断、时间戳策略、历史列表、另一套状态 owner、legacy 表或双读双写。不实现 N07-F08/N08-F07 的未来 writer。

## 允许路径与责任

Worker 代码：`internal/node/state/slots/`、`migrations/node/slots/`、`internal/node/slots/service.go` 及对应单配置替代/测试、`internal/node/ipc/deployment/slot_list_handler.go` 及替代/测试、`internal/node/metrics/slot_snapshot.go` 及替代/测试、`internal/node/state/core/migrate_test.go`。`migrate.go` 仅注册确实必要时且先报 PM；优先不改。任何其他直接编译消费者先精确上报，不静默扩路。

Worker 文档仅本文件的实现/验证/Reference 证据；不得修改 PM README、tracking、catalog、其他 PM/global 文档。PM 负责 PM08 README、本任务、相关五 ID catalog/API/edges、PM09 README、必要 PM01 交接及 #41/#805/#21；Supervisor 独占用户/current STATUS/reminder/archive 全局索引。

删除已由 #1182 用户原文批准：替换旧 Slot API/诊断/测试、slot.list 和 A/B collector，不保留兼容。不得删除配置/二进制/恢复副本、其他 state 或必要失败恢复。

## Reference：PM 已实际阅读

1Panel `e7ef35740ccd5ea026e091ee15168a2ba35ab923`，只读 `/work/xui/reference_projects/1panel-20260912`：`frontend/src/views/website/website/nginx/source/index.vue`、`frontend/src/api/modules/nginx.ts`、`agent/router/ro_nginx.go`、`agent/app/api/v2/nginx.go`、`agent/app/service/nginx.go` 的 GetNginxConfig/UpdateConfigFile/GetStatus、`nginx_utils.go` 的 opNginx/nginxCheckAndReload、`app_utils.go` 的 getAppInstallByKey、`runtime_utils.go` 的 checkContainerStatus。

采用：单一配置读取与直接传递 service 错误；读配置和运行观察不同。拒绝：其覆盖文件后检查/reload、忽略恢复写错误且不重新确认旧进程的行为不能证明 XUI running revision；不照搬 Docker/远程 Pro 架构。SQLite singleton/事务复用 XUI 自身 PM01 runner 和 PM10 current-policy 模式，未声称 1Panel 有同样 revision schema。Worker 实现前复核相关源码，记录实际阅读及适配理由。

## 最小证明

新库、旧 v4/v5→真实 MigrateStateDB；active 未核实、无 active 空、非 active 删除、其他 metadata/policy/counter/raw baseline 保留；迁移失败回滚且旧数据/migration 记录保留。真实 Upsert→关闭重开→service→真实 registry/handler 和同 service→collector 一致；未确认/缺记录/读取错误如实传递，失败不推进标识或 metadata。只运行受影响包及直接消费者必要验证，不扩全量矩阵。

## 启动与当前证据

遵守 docs/README.md 唯一启动链；Worker route 为本文件。历史默认不展开，仅本任务涉及的已发布 migration 与 Reference 源码按需读取。冲突 Worker→PM08→Supervisor；普通环境问题自行解决。只在创建流程分配的 assigned worktree 工作，不操作共享 /work/xui；Reference 路径仅只读。

PM `01a098c6-64a8-7bb0-8271-9c35d129b354`，assigned `e08c/xui`，capi 自身 HOME/CODEX_HOME，Astra medium、完全访问/never、sudo、Go1.27.1 已实测。#1183 合并后干净对齐基线。正式 Worker 尚未创建；启动信息由 PM 核验后补充。
