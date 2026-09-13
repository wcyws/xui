# 单运行状态与直接读取链

Issue [#1182](https://github.com/wcyws/xui/issues/1182)，PM tracking [#41](https://github.com/wcyws/xui/issues/41)，PM09 [#805](https://github.com/wcyws/xui/issues/805)，PM01 [#21](https://github.com/wcyws/xui/issues/21)。五 ID：N03-F07、N03-F08、N07-F01、N02-F10、N10-F03。唯一分支 `codex/pm08-running-state-1182`；产品基线为 #1183 merge `81be36bb0d355405dc13046c1be63c0dde9f3d5a`，Worker 对齐任务提交 `c68b2fbb05c0b9e0533d9088dee907bcb3b87e04`。无临时变通或未完成债授权。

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

## Reference：PM 与 Worker 实际只读核验

PM 冻结前及正式 Worker 实现前各自实际读取固定 commit `e7ef35740ccd5ea026e091ee15168a2ba35ab923` 的只读目录 `/work/xui/reference_projects/1panel-20260912`：`frontend/src/views/website/website/nginx/source/index.vue`、`frontend/src/api/modules/nginx.ts`、`agent/router/ro_nginx.go`、`agent/app/api/v2/nginx.go`、`agent/app/service/nginx.go` 的 GetNginxConfig/UpdateConfigFile/GetStatus（源码约 52-170 行）、`agent/app/service/nginx_utils.go` 的 opNginx/nginxCheckAndReload、`agent/app/service/app_utils.go` 的 getAppInstallByKey、`agent/app/service/runtime_utils.go` 的 checkContainerStatus。

采用：单一配置读取与直接传递 service 错误；读配置和运行观察不同。拒绝：其覆盖文件后检查/reload、忽略恢复写错误且不重新确认旧进程的行为不能证明 XUI running revision；不照搬 Docker/远程 Pro 架构。SQLite singleton/事务复用 XUI 自身 PM01 runner 和 PM10 current-policy 模式，未声称 1Panel 有同样 revision schema。PM 与 Worker 均沿上述实际调用链核验，未将参考报告代替源码。

## 最小证明

新库、旧 v4/v5→真实 MigrateStateDB；active 未核实、无 active 空、非 active 删除、其他 metadata/policy/counter/raw baseline 保留；迁移失败回滚且旧数据/migration 记录保留。真实 Upsert→关闭重开→service→真实 registry/handler 和同 service→collector 一致；未确认/缺记录/读取错误如实传递，失败不推进标识或 metadata。只运行受影响包及直接消费者必要验证，不扩全量矩阵。

## 启动、实现与当前证据

遵守 docs/README.md 唯一启动链；Worker route 为本文件。历史默认不展开，仅本任务涉及的已发布 migration 与 Reference 源码按需读取。冲突 Worker→PM08→Supervisor；普通环境问题自行解决。只在创建流程分配的 assigned worktree 工作，不操作共享 /work/xui；Reference 路径仅只读。

正式 Worker/session `01a098c8-d2f0-78d1-bfaa-1371d889f076`，PM `01a098c6-64a8-7bb0-8271-9c35d129b354`；assigned cwd `/home/capi/.codex/worktrees/92b6/xui`，Git branch `codex/pm08-running-state-1182`，启动 HEAD 与 origin 同为 `c68b2fbb05c0b9e0533d9088dee907bcb3b87e04`。运行核验：`gpt-5.6-luna/max`、`danger-full-access`、approval `never`；用户 `capi`，`HOME=/home/capi`、`CODEX_HOME=/home/capi/.codex`，config/auth 仅核验 `/home/capi/.codex/config.toml` 与 `auth.json` 存在且为 600 未读取内容；`sudo -n -l` 为 `capi NOPASSWD: ALL`；`/home/capi/.local/go1.27.1/bin/go version` 为 `go1.27.1 linux/amd64`。仅使用自身用户环境。

实现证据：`migrations/node/slots/migrations.go` 保留 v4 SQL/身份并追加最短 v6 `CREATE running_config → INSERT active metadata as unknown → DROP core_slots` 事务链；未修改 `migrate.go`。`internal/node/state/slots/` 提供显式 RunningConfig DTO、Get/Upsert、同事务读取当前状态与写前持久状态校验；`internal/node/slots/service.go`、`internal/node/ipc/deployment/slot_list_handler.go`、`internal/node/metrics/slot_snapshot.go` 分别闭合 service、`runtime.status` registry/handler、PM09 collector。未实现 Apply/Core 启动、PM10 或生产 composition。

验证证据：`git diff --check` 通过；仅运行 `/home/capi/.local/go1.27.1/bin/go test -count=1 ./migrations/node/slots ./internal/node/state/core ./internal/node/state/slots ./internal/node/slots ./internal/node/ipc/deployment ./internal/node/metrics`，六个受影响包全部 PASS。测试覆盖 fresh 空值、历史 active v6 未核实迁移、v4/v5 数据保留与 v6 失败回滚、非法 source+requested/status 原行不变且重开可读、Upsert confirmed/failed 语义、同 SQLite 重开后的 service/registry/PM09 collector 一致，以及 closed DB 的真实 registry 错误。提交/推送后由 PM 独立验收、处理已有 Draft PR #1184 与生命周期收口。

## PM 独立验收与交付

产品实现 `24c4ef8e90181cec8363a6cea7f9810626141071`，去除重复封装/校验 `c52d9038d7062870e9fc6f1c1bc87cf218bd724c`。PM 在自身 assigned `/home/capi/.codex/worktrees/e08c/xui` 核对精确 diff/允许路径、真实调用与数据流，并独立通过上述六包 `-count=1`；后续仅 repository 最小清理，再独立跑该包通过。gofmt 与 diff-check 通过。v4 三段已发布 SQL 逐项字节比对不变，v1-v3/v5 与 `migrate.go` 无改动。PM01 原有测试函数全部保留，仅更新直接合同断言并追加本片回滚证明。

预检中的 source 写入后不可读、失败 metadata 静默替换及 PM01 测试过宽改写已在同一 Worker/分支修正；无剩余功能 finding。最终代码路径仅 Issue 允许的 11 个实现/测试文件。active_call_edges 已逐项核对，仍为 N02-F10→N07-F01→N03-F07 及 N10-F03→N07-F01；未来 N07-F08/N08-F07→N03-F08 不表示已有 writer，图无需增加或删除边。catalog 只更新相关五 ID 合同，永久 ownership 不变。

PM 同步 PM08/PM09/PM01 README、API、函数合同、reference_manifest 的旧双槽排除文字，收敛本片替代的三份旧任务并保留独有技术证据。没有移动历史文件、没有新增全局 archive 索引需求；global 用户/STATUS/reminder/archive 由 Supervisor 持续维护。

唯一 Worker `01a098c8-d2f0-78d1-bfaa-1371d889f076` 已 completed/idle 后归档，干净 92b6 worktree 已回收，无 Active Worker。交付 [PR #1184](https://github.com/wcyws/xui/pull/1184)，最终 merge/Issue/branch 生命周期事实见 [#41](https://github.com/wcyws/xui/issues/41)。PM09 [#805](https://github.com/wcyws/xui/issues/805) 与 PM01 [#21](https://github.com/wcyws/xui/issues/21) 保存对应交接。不声称生产 composition、完整 Apply、真实确认 writer 或 PM10 执行已完成；无临时变通或授权技术债。
