# 当前 Function 合同

本文件覆盖当前534个Function。与active CSV共用相同字段与调用源；修改具体合同须同步CSV与调用图，PM责任及路径以active_module_map为准。此处描述目标行为，不能作为代码已实现或运行验收证据。

职责保留原Function有效的产品细节；旧手工槽流程、旧治理指令、固定测试数量已移除。退役追溯只见retired_function_ownership的ID映射。详细协议字段仍按现行产品字段事实及目标Core版本定向核对，不以本函数级表替代协议schema。

共通前提：调用方提供本Function实际需要的依赖与明确输入；纯模型不要求Controller运行，Node操作需要对应本地资源。共通后置条件：返回值必须反映真实副作用；未完成/unknown不能写成完成。测试只选择证明本次明确功能的最小集合；不要求固定测试种类/数量。HTTP及命令链见[API_COMMANDS](API_COMMANDS.md)。


## C00-F01 — `LoadControllerConfig(path, env)`

| Field | Current contract |
|---|---|
| Owner | PM00 / Controller Platform, Store Core & Task Runtime |
| Kind / points | service / 3 |
| Responsibility | 读取可选 JSON 与显式环境映射中的 database、HTTP/HTTPS 和 SecretCodec 密钥来源配置；完整字段/默认值见 [runnable 配置合同](../pm/PM00/workers/controller-runnable-config-startup-contract-640.md#frozen-configuration-wire)。 |
| Input | path string（空表示无配置文件）、env map[string]string |
| Output | ControllerConfig, error |
| Caller / actor | process entrypoint / container lifecycle |
| Calls | — |
| State / side effect | 仅操作本Function明确职责对应的领域状态或注入依赖；路径ownership见active_module_map。 |
| Result / debug | APP_CONFIG_LOADED；默认值→JSON→已提供的环境变量；启用的 transport 必须显式提供 bind address，HTTPS 还须提供证书/私钥路径，至少启用一个 transport；无效输入返回 APP_CONFIG_FAILED，不以默认值替代。密钥内容加载与 TLS 文件校验由后续启动 preflight 完成。 |
| Minimal verification | 按本函数明确行为选择最小验证；无固定单元/集成数量、覆盖率或形式 Gate。 |


## C00-F02 — `OpenControllerDB(cfg)`

| Field | Current contract |
|---|---|
| Owner | PM00 / Controller Platform, Store Core & Task Runtime |
| Kind / points | service / 3 |
| Responsibility | 打开 SQLite，设置 WAL、busy timeout。 |
| Input | ControllerConfig |
| Output | *sql.DB (WAL, busy_timeout, foreign_keys=ON per pooled connection) |
| Caller / actor | process entrypoint / container lifecycle |
| Calls | C01-F05 |
| State / side effect | 仅操作本Function明确职责对应的领域状态或注入依赖；路径ownership见active_module_map。 |
| Result / debug | APP_DB_OPEN；失败返回 DB_OPEN_FAILED |
| Minimal verification | 按本函数明确行为选择最小验证；无固定单元/集成数量、覆盖率或形式 Gate。 |


## C00-F03 — `RunControllerMigrations(db)`

| Field | Current contract |
|---|---|
| Owner | PM00 / Controller Platform, Store Core & Task Runtime |
| Kind / points | service / 3 |
| Responsibility | 按版本执行 schema migration。 |
| Input | *sql.DB |
| Output | MigrationReport |
| Caller / actor | process entrypoint / container lifecycle |
| Calls | C01-F01 |
| State / side effect | 仅操作本Function明确职责对应的领域状态或注入依赖；路径ownership见active_module_map。 |
| Result / debug | APP_DB_MIGRATION_START/DONE |
| Minimal verification | 按本函数明确行为选择最小验证；无固定单元/集成数量、覆盖率或形式 Gate。 |


## C00-F04 — `BuildController(deps)`

| Field | Current contract |
|---|---|
| Owner | PM00 / Controller Platform, Store Core & Task Runtime |
| Kind / points | pure_or_adapter / 2 |
| Responsibility | 显式依赖注入并注册模块；保留同一 Node repository 与共享 SSH manager 供正式命令构造生产调度。 |
| Input | 已迁移 caller-owned DB、SecretCodec、SPA handler、HTTPServer；NodePollingScheduler/summary reader 可选；正式命令用同 DB 绑定生产 scheduler |
| Output | *Controller；Services 含同 DB/transactor 构造的真实 DraftReader、DraftPatcher、DraftCompiler 与 DraftValidator，并保留同 DB Node repository 与共享 SSH manager |
| Caller / actor | process entrypoint / container lifecycle |
| Calls | — |
| State / side effect | 复用现有 DB/transactor、Draft/Client repositories 构造 drafts.GetService（注入 clients.NewNodeClientListReader）、PatchService、PreviewService 与 ValidationService 并注入 Services；保留现 Node repository 与 owned SSH manager。正式 runController 在 BuildController 后用同一已迁移 DB 的现 F11 repository 构造并注入生产 C22-F01/F02；BuildController 不打开/迁移/关闭资源或启动消费者；非关键 polling/telemetry 缺失不阻塞 HTTP/API/SPA。 |
| Result / debug | APP_BUILD_COMPONENT；显式注入且禁止隐藏全局单例 |
| Minimal verification | 真实 BuildController→BuildRouter→HTTP GET 初始化/读取 SQLite Draft及F08绑定视图；已有Draft完整不变，F08失败保留初始化并重开读回；既有PATCH/compile验证保留。#1456 PM 在 fixed `96940303` 另验正式 runController→同库 Node/SSH/Agent/CLI→F11→F05/F07、默认第二轮与 HTTP/SPA/readiness，命令2项、app6项及既有2项 PASS、0 SKIP；见 PM00 production-node-polling task。 |


## C00-F05 — `StartController(ctx, controller)`

| Field | Current contract |
|---|---|
| Owner | PM00 / Controller Platform, Store Core & Task Runtime |
| Kind / points | service / 3 |
| Responsibility | 启动真实HTTP/HTTPS与可选后台能力；后台read-side缺失不阻止主listener。 |
| Input | caller-owned context、*Controller（HTTP/HTTPS coordinator；polling optional） |
| Output | error（阻塞至 context cancellation 或 listener hard failure） |
| Caller / actor | process entrypoint / container lifecycle |
| Calls | C02-F01;C22-F01;C06-F02 |
| State / side effect | 沿原 childCtx 启动可选 NodePollingScheduler 并服务 HTTP/HTTPS；首次同步 List 失败记录 APP_COMPONENT_UNAVAILABLE 原 cause，listener 继续。正式命令已注入同库/共享SSH的真实 scheduler；StartController 不另建 pool/配置/队列/重试或 stop handle。退出先取消 childCtx 再关闭自身 SSH manager，caller DB 仍由命令在返回后关闭。 |
| Result / debug | APP_START；polling 缺失或初始化失败仅记录 APP_COMPONENT_UNAVAILABLE 且不阻断 listener；listener hard failure 取消 sibling 并保留 cause |
| Minimal verification | #1456 PM fixed `96940303` 真实 runController 两 Node 默认 30 秒轮次与同步 List 失败仍可服务 HTTP/SPA；现 StartController 六项定向 PASS 核 nil/typed-nil、失败保 cause、listener 失败取消和 owned SSH 关闭；不重跑上游全矩阵。 |


## C00-F06 — `Controller context cancellation and bounded shutdown`

| Field | Current contract |
|---|---|
| Owner | PM00 / Controller Platform, Store Core & Task Runtime |
| Kind / points | service / 3 |
| Responsibility | 停止接单并有界shutdown；DB由调用方关闭。 |
| Input | StartController 的 caller-owned context cancellation |
| Output | error（等待 HTTP/HTTPS coordinator bounded exit；DB 由 command 在返回后关闭） |
| Caller / actor | process entrypoint / container lifecycle |
| Calls | — |
| State / side effect | caller ctx 取消驱动同一 childCtx 停止 HTTP/HTTPS 与现 C22-F01；先取消 childCtx，后关闭 BuildController 自有 SSH manager；命令返回后关闭 caller-owned DB。保留现 bounded server shutdown，不新增 scheduler stop handle 或第二生命周期。 |
| Result / debug | APP_SHUTDOWN；不关闭 caller-owned DB/codec/SPA/reader/scheduler/certificate |
| Minimal verification | #1456 PM fixed `96940303` 正式命令取消后再过完整 31 秒无新 SSH exec；既有 StartController 定向核 listener 硬失败取消、原 cause 与 owned SSH 关闭；不重跑上游全矩阵。 |


## C00-F07 — `GetBuildInfo()`

| Field | Current contract |
|---|---|
| Owner | PM00 / Controller Platform, Store Core & Task Runtime |
| Kind / points | pure_or_adapter / 2 |
| Responsibility | 返回版本、commit、构建时间、schema 版本。 |
| Input | 无 |
| Output | BuildInfo |
| Caller / actor | process entrypoint / container lifecycle |
| Calls | — |
| State / side effect | 仅操作本Function明确职责对应的领域状态或注入依赖；路径ownership见active_module_map。 |
| Result / debug | 供 UI About/Debug 页使用 |
| Minimal verification | 按本函数明确行为选择最小验证；无固定单元/集成数量、覆盖率或形式 Gate。 |


## C00-F08 — `WireCredentialInvalidation(credentialEvents, sshPool)`

| Field | Current contract |
|---|---|
| Owner | PM00 / Controller Platform, Store Core & Task Runtime |
| Kind / points | orchestrator / 3 |
| Responsibility | Register PM-owned callback that closes cached node connections when a credential changes. |
| Input | event source/SSH pool |
| Output | unsubscribe func |
| Caller / actor | process entrypoint / container lifecycle |
| Calls | C05-F03 |
| State / side effect | 仅操作本Function明确职责对应的领域状态或注入依赖；路径ownership见active_module_map。 |
| Result / debug | APP_WIRE_CREDENTIAL_INVALIDATION |
| Minimal verification | 按本函数明确行为选择最小验证；无固定单元/集成数量、覆盖率或形式 Gate。 |


## C01-F01 — `Migrate(ctx)`

| Field | Current contract |
|---|---|
| Owner | PM00 / Controller Platform, Store Core & Task Runtime |
| Kind / points | repository / 2 |
| Responsibility | 创建/升级表和索引。 |
| Input | DB |
| Output | MigrationReport |
| Caller / actor | C00-F03 |
| Calls | — |
| State / side effect | 仅操作本Function明确职责对应的领域状态或注入依赖；路径ownership见active_module_map。 |
| Result / debug | 每条 migration 独立编号 |
| Minimal verification | 按本函数明确行为选择最小验证；无固定单元/集成数量、覆盖率或形式 Gate。 |


## C01-F02 — `WithTx(ctx, fn)`

| Field | Current contract |
|---|---|
| Owner | PM00 / Controller Platform, Store Core & Task Runtime |
| Kind / points | repository / 2 |
| Responsibility | 提交或回滚。 |
| Input | 事务函数 |
| Output | error |
| Caller / actor | Controller services through repository interfaces;C01-F21;C01-F22;C10-F06;C10-F05 |
| Calls | — |
| State / side effect | 仅操作本Function明确职责对应的领域状态或注入依赖；路径ownership见active_module_map。 |
| Result / debug | 日志 tx_id 与耗时 |
| Minimal verification | 按本函数明确行为选择最小验证；无固定单元/集成数量、覆盖率或形式 Gate。 |


## C01-F03 — `BackupControllerDB(dest)`

| Field | Current contract |
|---|---|
| Owner | PM00 / Controller Platform, Store Core & Task Runtime |
| Kind / points | repository / 2 |
| Responsibility | 生成一致性 SQLite 备份。 |
| Input | 目标文件 |
| Output | BackupInfo |
| Caller / actor | C27-F01 |
| Calls | — |
| State / side effect | 仅操作本Function明确职责对应的领域状态或注入依赖；路径ownership见active_module_map。 |
| Result / debug | DB_BACKUP_DONE |
| Minimal verification | 按本函数明确行为选择最小验证；无固定单元/集成数量、覆盖率或形式 Gate。 |


## C01-F04 — `RestoreControllerDB(src)`

| Field | Current contract |
|---|---|
| Owner | PM00 / Controller Platform, Store Core & Task Runtime |
| Kind / points | repository / 8 |
| Responsibility | 停止写入后替换 DB 并重新打开。 |
| Input | 备份文件 |
| Output | RestoreReport |
| Caller / actor | C27-F02 |
| Calls | — |
| State / side effect | 仅操作本Function明确职责对应的领域状态或注入依赖；路径ownership见active_module_map。 |
| Result / debug | 失败不替换当前 DB |
| Minimal verification | 按本函数明确行为选择最小验证；无固定单元/集成数量、覆盖率或形式 Gate。 |


## C01-F05 — `Health(ctx)`

| Field | Current contract |
|---|---|
| Owner | PM00 / Controller Platform, Store Core & Task Runtime |
| Kind / points | repository / 2 |
| Responsibility | 执行轻量读写检查。 |
| Input | 无 |
| Output | DBHealth |
| Caller / actor | C00-F02 |
| Calls | — |
| State / side effect | 仅操作本Function明确职责对应的领域状态或注入依赖；路径ownership见active_module_map。 |
| Result / debug | 供 Dashboard |
| Minimal verification | 按本函数明确行为选择最小验证；无固定单元/集成数量、覆盖率或形式 Gate。 |


## C01-F06 — `NodeRepo.Create(ctx, node)`

| Field | Current contract |
|---|---|
| Owner | PM02 / Node Inventory, Credentials & Repositories |
| Kind / points | repository / 2 |
| Responsibility | 插入节点记录。 |
| Input | Node{ID,Alias,Host,SSHPort,CredentialID} |
| Output | Node{ID,Alias,Host,SSHPort,CredentialID,CreatedAt,UpdatedAt} |
| Caller / actor | C03-F01;C03-F09 |
| Calls | — |
| State / side effect | 仅操作本Function明确职责对应的领域状态或注入依赖；路径ownership见active_module_map。 |
| Result / debug | NODE_REPO_CREATE |
| Minimal verification | 按本函数明确行为选择最小验证；无固定单元/集成数量、覆盖率或形式 Gate。 |


## C01-F07 — `NodeRepo.Get(ctx, nodeID)`

| Field | Current contract |
|---|---|
| Owner | PM02 / Node Inventory, Credentials & Repositories |
| Kind / points | repository / 2 |
| Responsibility | 读取节点记录。 |
| Input | node_id |
| Output | Node |
| Caller / actor | C03-F02;C03-F04;C03-F09;C05-F02 |
| Calls | — |
| State / side effect | 仅操作本Function明确职责对应的领域状态或注入依赖；路径ownership见active_module_map。 |
| Result / debug | NODE_REPO_GET |
| Minimal verification | 按本函数明确行为选择最小验证；无固定单元/集成数量、覆盖率或形式 Gate。 |


## C01-F08 — `NodeRepo.Update(ctx, node)`

| Field | Current contract |
|---|---|
| Owner | PM02 / Node Inventory, Credentials & Repositories |
| Kind / points | repository / 2 |
| Responsibility | 更新节点记录。 |
| Input | Node |
| Output | Node |
| Caller / actor | C03-F02 |
| Calls | — |
| State / side effect | 仅操作本Function明确职责对应的领域状态或注入依赖；路径ownership见active_module_map。 |
| Result / debug | NODE_REPO_UPDATE |
| Minimal verification | 按本函数明确行为选择最小验证；无固定单元/集成数量、覆盖率或形式 Gate。 |


## C01-F09 — `NodeRepo.Delete(ctx, nodeID)`

| Field | Current contract |
|---|---|
| Owner | PM02 / Node Inventory, Credentials & Repositories |
| Kind / points | repository / 2 |
| Responsibility | 删除节点记录。 |
| Input | node_id |
| Output | error |
| Caller / actor | C03-F03 |
| Calls | — |
| State / side effect | 仅操作本Function明确职责对应的领域状态或注入依赖；路径ownership见active_module_map。 |
| Result / debug | NODE_REPO_DELETE |
| Minimal verification | 按本函数明确行为选择最小验证；无固定单元/集成数量、覆盖率或形式 Gate。 |


## C01-F10 — `NodeRepo.List(ctx, filter)`

| Field | Current contract |
|---|---|
| Owner | PM02 / Node Inventory, Credentials & Repositories |
| Kind / points | repository / 2 |
| Responsibility | 查询节点列表。 |
| Input | NodeFilter |
| Output | []Node |
| Caller / actor | C03-F05;C22-F01;C28-F01 |
| Calls | — |
| State / side effect | 仅操作本Function明确职责对应的领域状态或注入依赖；路径ownership见active_module_map。 |
| Result / debug | NODE_REPO_LIST |
| Minimal verification | 按本函数明确行为选择最小验证；无固定单元/集成数量、覆盖率或形式 Gate。 |


## C01-F11 — `ClientRepo.Create(ctx, client)`

| Field | Current contract |
|---|---|
| Owner | PM04 / Clients, Node Bindings & Repositories |
| Kind / points | repository / 2 |
| Responsibility | 插入全局客户端。 |
| Input | GlobalClient |
| Output | GlobalClient |
| Caller / actor | C09-F01 |
| Calls | — |
| State / side effect | 仅操作本Function明确职责对应的领域状态或注入依赖；路径ownership见active_module_map。 |
| Result / debug | CLIENT_REPO_CREATE |
| Minimal verification | 按本函数明确行为选择最小验证；无固定单元/集成数量、覆盖率或形式 Gate。 |


## C01-F12 — `ClientRepo.Get(ctx, clientID) / GetTx(ctx, tx, clientID)`

| Field | Current contract |
|---|---|
| Owner | PM04 / Clients, Node Bindings & Repositories |
| Kind / points | repository / 2 |
| Responsibility | 按原语义读取客户端；GetTx 仅使用传入事务，不生成或修改身份。 |
| Input | client_id；GetTx 显式接收 caller-owned *sql.Tx |
| Output | GlobalClient（含真实 VLESSUUID/HY2Auth/独立 XrayUserStatIdentity）；失败零值 |
| Caller / actor | C09-F02;C09-F08;C09-F11;C10-F06;C10-F05 |
| Calls | — |
| State / side effect | 原 Get/List 直接读 DB；Tx 入口只读传入 tx，不自开/结束事务。PM17/C10-F06 已在 #1263/#1264 实现同一短事务消费；错误零值/无 partial、原排序/NotFound/cause 不变。 |
| Result / debug | CLIENT_REPO_GET；NotFound 与 sql.ErrNoRows/cause 保留 |
| Minimal verification | 真实 SQLite 单连接未提交 node/binding/credential/stat 读取；原直接读链兼容，NotFound/cause/失败无 partial。见 PM04 workers/c01-f12-f18-tx-read.md。 |


## C01-F13 — `ClientRepo.Update(ctx, client)`

| Field | Current contract |
|---|---|
| Owner | PM04 / Clients, Node Bindings & Repositories |
| Kind / points | repository / 2 |
| Responsibility | 更新客户端身份。 |
| Input | GlobalClient |
| Output | GlobalClient |
| Caller / actor | C09-F02 |
| Calls | — |
| State / side effect | 仅操作本Function明确职责对应的领域状态或注入依赖；路径ownership见active_module_map。 |
| Result / debug | CLIENT_REPO_UPDATE |
| Minimal verification | 按本函数明确行为选择最小验证；无固定单元/集成数量、覆盖率或形式 Gate。 |


## C01-F14 — `ClientRepo.Delete(ctx, clientID)`

| Field | Current contract |
|---|---|
| Owner | PM04 / Clients, Node Bindings & Repositories |
| Kind / points | repository / 2 |
| Responsibility | 删除客户端及受控关联。 |
| Input | client_id |
| Output | error |
| Caller / actor | C09-F03 |
| Calls | — |
| State / side effect | 仅操作本Function明确职责对应的领域状态或注入依赖；路径ownership见active_module_map。 |
| Result / debug | CLIENT_REPO_DELETE |
| Minimal verification | 按本函数明确行为选择最小验证；无固定单元/集成数量、覆盖率或形式 Gate。 |


## C01-F15 — `ClientRepo.List(ctx, filter)`

| Field | Current contract |
|---|---|
| Owner | PM04 / Clients, Node Bindings & Repositories |
| Kind / points | repository / 2 |
| Responsibility | 查询客户端。 |
| Input | ClientFilter |
| Output | []GlobalClient |
| Caller / actor | C09-F12 |
| Calls | — |
| State / side effect | 仅操作本Function明确职责对应的领域状态或注入依赖；路径ownership见active_module_map。 |
| Result / debug | CLIENT_REPO_LIST |
| Minimal verification | 按本函数明确行为选择最小验证；无固定单元/集成数量、覆盖率或形式 Gate。 |


## C01-F16 — `ClientRepo.UpsertBinding(ctx, binding)`

| Field | Current contract |
|---|---|
| Owner | PM04 / Clients, Node Bindings & Repositories |
| Kind / points | repository / 2 |
| Responsibility | 写入节点客户端绑定。 |
| Input | NodeClientBinding |
| Output | NodeClientBinding |
| Caller / actor | C09-F04;C09-F05 |
| Calls | — |
| State / side effect | 仅操作本Function明确职责对应的领域状态或注入依赖；路径ownership见active_module_map。 |
| Result / debug | BINDING_REPO_UPSERT |
| Minimal verification | 按本函数明确行为选择最小验证；无固定单元/集成数量、覆盖率或形式 Gate。 |


## C01-F17 — `ClientRepo.GetBinding(ctx, nodeID, clientID)`

| Field | Current contract |
|---|---|
| Owner | PM04 / Clients, Node Bindings & Repositories |
| Kind / points | repository / 2 |
| Responsibility | 读取节点用户绑定，不读取或保存PM10独立额度策略。 |
| Input | node_id/client_id |
| Output | NodeClientBinding |
| Caller / actor | C09-F05 |
| Calls | — |
| State / side effect | 仅操作本Function明确职责对应的领域状态或注入依赖；路径ownership见active_module_map。 |
| Result / debug | BINDING_REPO_GET |
| Minimal verification | 按本函数明确行为选择最小验证；无固定单元/集成数量、覆盖率或形式 Gate。 |


## C01-F18 — `ClientRepo.ListBindingsByNode(ctx, nodeID) / ListBindingsByNodeTx(ctx, tx, nodeID)`

| Field | Current contract |
|---|---|
| Owner | PM04 / Clients, Node Bindings & Repositories |
| Kind / points | repository / 2 |
| Responsibility | 查询节点真实绑定；事务入口的 node lookup 与 binding query 均使用传入事务，不做资格过滤。 |
| Input | node_id；ListBindingsByNodeTx 显式接收 caller-owned *sql.Tx |
| Output | []NodeClientBinding；client_id ASC，含 disabled；存在 node 无绑定为非 nil 空 slice，失败 nil |
| Caller / actor | C09-F08;C10-F06;C10-F05 |
| Calls | — |
| State / side effect | 原 Get/List 直接读 DB；Tx 入口只读传入 tx，不自开/结束事务。PM17/C10-F06 已在 #1263/#1264 实现同一短事务消费；错误零值/无 partial、原排序/NotFound/cause 不变。 |
| Result / debug | BINDING_REPO_LIST_NODE；缺 node NotFound，保留 cause，失败无 partial |
| Minimal verification | 真实 SQLite 单连接未提交 node/binding/credential/stat 读取；原直接读链兼容，NotFound/cause/失败无 partial。见 PM04 workers/c01-f12-f18-tx-read.md。 |


## C01-F19 — `ClientRepo.ListBindingsByClient(ctx, clientID)`

| Field | Current contract |
|---|---|
| Owner | PM04 / Clients, Node Bindings & Repositories |
| Kind / points | repository / 2 |
| Responsibility | 查询已存在全局 Client 的完整节点绑定；不做资格过滤。 |
| Input | client_id |
| Output | []NodeClientBinding；node_id ASC，含 disabled；存在 Client 无绑定为非 nil 空 slice，失败 nil |
| Caller / actor | C09-F03;C09-F07 |
| Calls | — |
| State / side effect | 纯读当前生产 clients/node_client_bindings；不经 TxRunner、不增事务变体/migration，不读额度/policy/Draft。C09-F03 仍为计划 caller；PM10 C09-F07 #1419/#1423 已真实调用本 provider，不计 C23-F12。 |
| Result / debug | BINDING_REPO_LIST_CLIENT；缺 Client 为 NotFound 且保留 sql.ErrNoRows cause；repository 查询/解码失败保留原 cause，无 partial |
| Minimal verification | 真实 Controller migrations + SQLite：完整字段/disabled/node_id 顺序/跨 Client 隔离、空/缺失、重开及只读；repository 定向测试。 |


## C01-F20 — `ClientRepo.DeleteBinding(ctx, nodeID, clientID)`

| Field | Current contract |
|---|---|
| Owner | PM04 / Clients, Node Bindings & Repositories |
| Kind / points | repository / 2 |
| Responsibility | 删除节点绑定。 |
| Input | node_id/client_id |
| Output | error |
| Caller / actor | C09-F06 |
| Calls | — |
| State / side effect | 仅操作本Function明确职责对应的领域状态或注入依赖；路径ownership见active_module_map。 |
| Result / debug | BINDING_REPO_DELETE |
| Minimal verification | 按本函数明确行为选择最小验证；无固定单元/集成数量、覆盖率或形式 Gate。 |


## C01-F21 — `DraftRepo.GetOrCreate(ctx,nodeID) / GetTx(ctx,tx,nodeID)`

| Field | Current contract |
|---|---|
| Owner | PM17 / Drafts, Revisions & Configuration Workspace |
| Kind / points | repository / 2 |
| Responsibility | 单次 WithTx 读取或持久创建 typed Draft；命中保持内容、版本与原时间，失败零结果。 GetTx 复用同表/解码纯读，NotFound 不创建；不拥有事务生命周期。 |
| Input | nodeID；caller-owned DB 与同库 TxRunner；精确持久 Document 见 PM17 workers/c01-f21-persistent-draft.md；GetTx 使用 caller-owned *sql.Tx 纯读现有行 |
| Output | drafts.Draft{NodeID, Version, Document, CreatedAt, UpdatedAt}；Document含typed Inbounds/Outbounds、Core metadata、RawPatch Present/Value；新建版本1、Core未配置、无业务默认用户/监听 |
| Caller / actor | C10-F01;C10-F02;C10-F06;C10-F05 |
| Calls | C01-F02 |
| State / side effect | 仅新建 node_drafts 空态；生产 migration 2008；不实现 Save/Revision/预览/Push，不保存 PM04 身份或绑定副本。 GetTx 由 C10-F06 在同一短事务消费，不调用 GetOrCreate。 |
| Result / debug | C10-F02消费GetOrCreate后自行递增版本；F21本身不更新已有行。  DRAFT_REPO_GET_OR_CREATE；GetTx: DRAFT_REPO_GET，not_found/sql.ErrNoRows 或 drafts.repo_get_failed/cause，错误零 Draft |
| Minimal verification | 按本函数明确行为选择最小验证；无固定单元/集成数量、覆盖率或形式 Gate。 |


## C01-F22 — `DraftRepo.Save(ctx context.Context, input drafts.Draft) (drafts.Draft, error)`

| Field | Current contract |
|---|---|
| Owner | PM17 / Drafts, Revisions & Configuration Workspace |
| Kind / points | repository / 2 |
| Responsibility | 保存可变 Draft。 |
| Input | C10-F02传入读取版本加1及选择性修改后的完整Draft； 现有 typed drafts.Draft；caller Version 原值，Document schema/字段/patch 见 [F22 task](../pm/PM17/workers/c01-f22-save-draft.md)；C10-F03 直接传入 caller 显式目标与版本 |
| Output | 实际持久 drafts.Draft；数据库 CreatedAt、本次 UpdatedAt；NotFound 不插入，失败零 Draft/保留 cause；不递增版本或推进 applied |
| Caller / actor | C10-F02;C10-F03;C10-F09 |
| Calls | C01-F02 |
| State / side effect | 仅操作本Function明确职责对应的领域状态或注入依赖；路径ownership见active_module_map。 |
| Result / debug | DRAFT_REPO_SAVE |
| Minimal verification | 按本函数明确行为选择最小验证；无固定单元/集成数量、覆盖率或形式 Gate。 |


## C01-F23 — `CreateRevision(ctx context.Context, input drafts.NodeRevision) (drafts.NodeRevision, error)`

| Field | Current contract |
|---|---|
| Owner | PM17 / Drafts, Revisions & Configuration Workspace |
| Kind / points | repository / 2 |
| Responsibility | 保存C10-F06同次FrozenCompilation为typed不可变配置历史；沿#208/#1329交付，旧#209保全关闭，不恢复旧stack。 |
| Input | NodeRevision{RevisionID string, Frozen FrozenCompilation, CreatedAt time.Time}；caller显式ID与一次CompileFrozen整体，包含源Draft/Document/version、Bindings/Clients和完整Compiled；忽略caller CreatedAt，不重读补全或重编译 |
| Output | 已保存NodeRevision独立副本；CreatedAt由repository单次UTC now生成，源Draft时间保留；所有失败零值 |
| Caller / actor | C10-F08 |
| Calls | — |
| State / side effect | 单次WithTx append-only INSERT node_revisions（migration2009）；重复revision_id返回Conflict且不覆盖，无revision_number约束。drafts.Definitions已被app动态组合；不写Draft/身份/策略/usage/applied，无缓存。C10-F08已实现生成ID并调用本provider保存整体；读取/Push仍后继。 |
| Result / debug | REVISION_REPO_CREATE；基础ID/源version/NodeID一致性失败Invalid、依赖Unavailable、重复IDConflict；编码/SQL/事务错误drafts.revision_repo_create_failed，保留cause且不回显配置/凭据；UTC RFC3339Nano。 |
| Minimal verification | 真实SQLite/app migration→同次CompileFrozen→CreateRevision→源修改/reopen，完整源/身份/Config/JSON/maps/Validation/Trace保持；重复ID无覆盖、同源不同ID可追加，失败零值且Draft/身份/applied不变；必要事务回滚与cause。 |


## C01-F24 — `DraftRepo.GetRevision(ctx, revisionID)`

| Field | Current contract |
|---|---|
| Owner | PM17 / Drafts, Revisions & Configuration Workspace |
| Kind / points | repository / 2 |
| Responsibility | 读取 Revision。 |
| Input | revision_id |
| Output | NodeRevision |
| Caller / actor | C10-F07;C10-F09;C19-F07;C19-F08;C24-F01 |
| Calls | — |
| State / side effect | 仅操作本Function明确职责对应的领域状态或注入依赖；路径ownership见active_module_map。 |
| Result / debug | REVISION_REPO_GET |
| Minimal verification | 按本函数明确行为选择最小验证；无固定单元/集成数量、覆盖率或形式 Gate。 |


## C01-F25 — `DraftRepo.ListRevisions(ctx, nodeID)`

| Field | Current contract |
|---|---|
| Owner | PM17 / Drafts, Revisions & Configuration Workspace |
| Kind / points | repository / 2 |
| Responsibility | 列出节点 Revision。 |
| Input | node_id |
| Output | []NodeRevision |
| Caller / actor | C10-F11 |
| Calls | — |
| State / side effect | 仅操作本Function明确职责对应的领域状态或注入依赖；路径ownership见active_module_map。 |
| Result / debug | REVISION_REPO_LIST |
| Minimal verification | 按本函数明确行为选择最小验证；无固定单元/集成数量、覆盖率或形式 Gate。 |


## C01-F26 — `DraftRepo.SetAppliedRevision(ctx, nodeID, revisionID)`

| Field | Current contract |
|---|---|
| Owner | PM17 / Drafts, Revisions & Configuration Workspace |
| Kind / points | repository / 2 |
| Responsibility | 更新中心观察到的应用版本。 |
| Input | node_id/revision_id |
| Output | error |
| Caller / actor | C19-F06 |
| Calls | — |
| State / side effect | 仅操作本Function明确职责对应的领域状态或注入依赖；路径ownership见active_module_map。 |
| Result / debug | REVISION_REPO_SET_APPLIED |
| Minimal verification | 按本函数明确行为选择最小验证；无固定单元/集成数量、覆盖率或形式 Gate。 |


## C01-F27 — `TaskRepo.Create(ctx, task)`

| Field | Current contract |
|---|---|
| Owner | PM00 / Controller Platform, Store Core & Task Runtime |
| Kind / points | repository / 2 |
| Responsibility | 插入任务。 |
| Input | Task |
| Output | Task |
| Caller / actor | C06-F01 |
| Calls | — |
| State / side effect | 仅操作本Function明确职责对应的领域状态或注入依赖；路径ownership见active_module_map。 |
| Result / debug | TASK_REPO_CREATE |
| Minimal verification | 按本函数明确行为选择最小验证；无固定单元/集成数量、覆盖率或形式 Gate。 |


## C01-F28 — `TaskRepo.Get(ctx, taskID)`

| Field | Current contract |
|---|---|
| Owner | PM00 / Controller Platform, Store Core & Task Runtime |
| Kind / points | repository / 2 |
| Responsibility | 读取任务。 |
| Input | task_id |
| Output | Task |
| Caller / actor | C06-F03;C06-F07;C06-F08;C06-F10;C26-F09 |
| Calls | — |
| State / side effect | 仅操作本Function明确职责对应的领域状态或注入依赖；路径ownership见active_module_map。 |
| Result / debug | TASK_REPO_GET |
| Minimal verification | 按本函数明确行为选择最小验证；无固定单元/集成数量、覆盖率或形式 Gate。 |


## C01-F29 — `TaskRepo.UpdateStatus(ctx, taskID, status, phase, progress)`

| Field | Current contract |
|---|---|
| Owner | PM00 / Controller Platform, Store Core & Task Runtime |
| Kind / points | repository / 2 |
| Responsibility | 更新状态。 |
| Input | 状态更新 |
| Output | Task |
| Caller / actor | C06-F03;C06-F04;C06-F07 |
| Calls | — |
| State / side effect | 仅操作本Function明确职责对应的领域状态或注入依赖；路径ownership见active_module_map。 |
| Result / debug | TASK_REPO_STATUS |
| Minimal verification | 按本函数明确行为选择最小验证；无固定单元/集成数量、覆盖率或形式 Gate。 |


## C01-F30 — `TaskRepo.AppendLog(ctx, log)`

| Field | Current contract |
|---|---|
| Owner | PM00 / Controller Platform, Store Core & Task Runtime |
| Kind / points | repository / 2 |
| Responsibility | 追加日志。 |
| Input | TaskLog |
| Output | sequence |
| Caller / actor | C06-F05 |
| Calls | — |
| State / side effect | 仅操作本Function明确职责对应的领域状态或注入依赖；路径ownership见active_module_map。 |
| Result / debug | TASK_REPO_LOG |
| Minimal verification | 按本函数明确行为选择最小验证；无固定单元/集成数量、覆盖率或形式 Gate。 |


## C01-F31 — `TaskRepo.ListLogs(ctx, taskID, after)`

| Field | Current contract |
|---|---|
| Owner | PM00 / Controller Platform, Store Core & Task Runtime |
| Kind / points | repository / 2 |
| Responsibility | 重放日志。 |
| Input | task_id/sequence |
| Output | []TaskLog |
| Caller / actor | C02-F05 |
| Calls | — |
| State / side effect | 仅操作本Function明确职责对应的领域状态或注入依赖；路径ownership见active_module_map。 |
| Result / debug | TASK_REPO_LIST_LOGS |
| Minimal verification | 按本函数明确行为选择最小验证；无固定单元/集成数量、覆盖率或形式 Gate。 |


## C01-F32 — `TaskRepo.CreateArtifact(ctx, artifact)`

| Field | Current contract |
|---|---|
| Owner | PM00 / Controller Platform, Store Core & Task Runtime |
| Kind / points | repository / 2 |
| Responsibility | 登记产物。 |
| Input | Artifact |
| Output | Artifact |
| Caller / actor | C06-F06 |
| Calls | — |
| State / side effect | 仅操作本Function明确职责对应的领域状态或注入依赖；路径ownership见active_module_map。 |
| Result / debug | TASK_REPO_ARTIFACT |
| Minimal verification | 按本函数明确行为选择最小验证；无固定单元/集成数量、覆盖率或形式 Gate。 |


## C01-F33 — `TaskRepo.GetArtifact(ctx, artifactID)`

| Field | Current contract |
|---|---|
| Owner | PM00 / Controller Platform, Store Core & Task Runtime |
| Kind / points | repository / 2 |
| Responsibility | 读取产物元数据。 |
| Input | artifact_id |
| Output | Artifact |
| Caller / actor | C02-F06 |
| Calls | — |
| State / side effect | 仅操作本Function明确职责对应的领域状态或注入依赖；路径ownership见active_module_map。 |
| Result / debug | TASK_REPO_GET_ARTIFACT |
| Minimal verification | 按本函数明确行为选择最小验证；无固定单元/集成数量、覆盖率或形式 Gate。 |


## C01-F34 — `TaskRepo.List(ctx, filter)`

| Field | Current contract |
|---|---|
| Owner | PM00 / Controller Platform, Store Core & Task Runtime |
| Kind / points | repository / 2 |
| Responsibility | 查询任务。 |
| Input | TaskFilter |
| Output | []Task |
| Caller / actor | C06-F09 |
| Calls | — |
| State / side effect | 仅操作本Function明确职责对应的领域状态或注入依赖；路径ownership见active_module_map。 |
| Result / debug | TASK_REPO_LIST |
| Minimal verification | 按本函数明确行为选择最小验证；无固定单元/集成数量、覆盖率或形式 Gate。 |


## C01-F35 — `SnapshotRepo.UpsertLatest(ctx, snapshot)`

| Field | Current contract |
|---|---|
| Owner | PM09 / Telemetry, Events & Dashboard Read Models |
| Kind / points | repository / 2 |
| Responsibility | 保存最新节点快照。 |
| Input | NodeSnapshot |
| Output | error |
| Caller / actor | C22-F04 |
| Calls | — |
| State / side effect | 仅操作本Function明确职责对应的领域状态或注入依赖；路径ownership见active_module_map。 |
| Result / debug | SNAPSHOT_REPO_UPSERT |
| Minimal verification | 按本函数明确行为选择最小验证；无固定单元/集成数量、覆盖率或形式 Gate。 |


## C01-F36 — `SnapshotRepo.GetLatest(ctx, nodeID)`

| Field | Current contract |
|---|---|
| Owner | PM09 / Telemetry, Events & Dashboard Read Models |
| Kind / points | repository / 2 |
| Responsibility | 读取最新快照。 |
| Input | node_id |
| Output | NodeSnapshot |
| Caller / actor | C03-F04;C23-F04;C23-F10;C28-F01 |
| Calls | — |
| State / side effect | 仅操作本Function明确职责对应的领域状态或注入依赖；路径ownership见active_module_map。 |
| Result / debug | SNAPSHOT_REPO_GET |
| Minimal verification | 按本函数明确行为选择最小验证；无固定单元/集成数量、覆盖率或形式 Gate。 |


## C01-F37 — `SnapshotRepo.InsertTrafficSample(ctx, sample)`

| Field | Current contract |
|---|---|
| Owner | PM09 / Telemetry, Events & Dashboard Read Models |
| Kind / points | repository / 2 |
| Responsibility | 插入历史样本。 |
| Input | TrafficSample |
| Output | error |
| Caller / actor | C22-F04 |
| Calls | — |
| State / side effect | 仅操作本Function明确职责对应的领域状态或注入依赖；路径ownership见active_module_map。 |
| Result / debug | TRAFFIC_SAMPLE_INSERT |
| Minimal verification | 按本函数明确行为选择最小验证；无固定单元/集成数量、覆盖率或形式 Gate。 |


## C01-F38 — `SnapshotRepo.QueryTraffic(ctx, nodeID, range)`

| Field | Current contract |
|---|---|
| Owner | PM09 / Telemetry, Events & Dashboard Read Models |
| Kind / points | repository / 2 |
| Responsibility | 按类型查询流量或系统历史样本；系统图表使用CPU/memory等明确字段。 |
| Input | node_id/range |
| Output | []TrafficSample |
| Caller / actor | C22-F06;C22-F07;C28-F03 |
| Calls | — |
| State / side effect | 仅操作本Function明确职责对应的领域状态或注入依赖；路径ownership见active_module_map。 |
| Result / debug | TRAFFIC_SAMPLE_QUERY |
| Minimal verification | 按本函数明确行为选择最小验证；无固定单元/集成数量、覆盖率或形式 Gate。 |


## C01-F39 — `SnapshotRepo.DeleteBefore(ctx, cutoff)`

| Field | Current contract |
|---|---|
| Owner | PM09 / Telemetry, Events & Dashboard Read Models |
| Kind / points | repository / 2 |
| Responsibility | 清理旧样本。 |
| Input | 时间 |
| Output | count |
| Caller / actor | Controller services through repository interfaces |
| Calls | — |
| State / side effect | 仅操作本Function明确职责对应的领域状态或注入依赖；路径ownership见active_module_map。 |
| Result / debug | SNAPSHOT_REPO_CLEAN |
| Minimal verification | 按本函数明确行为选择最小验证；无固定单元/集成数量、覆盖率或形式 Gate。 |


## C01-F40 — `TemplateRepo.Create(ctx, template)`

| Field | Current contract |
|---|---|
| Owner | PM15 / Reuse, Static Export & Template Repository |
| Kind / points | repository / 2 |
| Responsibility | Insert template. |
| Input | Template |
| Output | Template |
| Caller / actor | C08-F01 |
| Calls | — |
| State / side effect | 仅操作本Function明确职责对应的领域状态或注入依赖；路径ownership见active_module_map。 |
| Result / debug | TEMPLATE_REPO_CREATE |
| Minimal verification | 按本函数明确行为选择最小验证；无固定单元/集成数量、覆盖率或形式 Gate。 |


## C01-F41 — `TemplateRepo.Get(ctx, templateID)`

| Field | Current contract |
|---|---|
| Owner | PM15 / Reuse, Static Export & Template Repository |
| Kind / points | repository / 2 |
| Responsibility | Read template. |
| Input | template_id |
| Output | Template |
| Caller / actor | C08-F04;C08-F11 |
| Calls | — |
| State / side effect | 仅操作本Function明确职责对应的领域状态或注入依赖；路径ownership见active_module_map。 |
| Result / debug | TEMPLATE_REPO_GET |
| Minimal verification | 按本函数明确行为选择最小验证；无固定单元/集成数量、覆盖率或形式 Gate。 |


## C01-F42 — `TemplateRepo.Update(ctx, template)`

| Field | Current contract |
|---|---|
| Owner | PM15 / Reuse, Static Export & Template Repository |
| Kind / points | repository / 2 |
| Responsibility | Create/update template version metadata. |
| Input | Template |
| Output | Template |
| Caller / actor | C08-F02 |
| Calls | — |
| State / side effect | 仅操作本Function明确职责对应的领域状态或注入依赖；路径ownership见active_module_map。 |
| Result / debug | TEMPLATE_REPO_UPDATE |
| Minimal verification | 按本函数明确行为选择最小验证；无固定单元/集成数量、覆盖率或形式 Gate。 |


## C01-F43 — `TemplateRepo.List(ctx, filter)`

| Field | Current contract |
|---|---|
| Owner | PM15 / Reuse, Static Export & Template Repository |
| Kind / points | repository / 2 |
| Responsibility | List templates. |
| Input | TemplateFilter |
| Output | []Template |
| Caller / actor | C08-F10 |
| Calls | — |
| State / side effect | 仅操作本Function明确职责对应的领域状态或注入依赖；路径ownership见active_module_map。 |
| Result / debug | TEMPLATE_REPO_LIST |
| Minimal verification | 按本函数明确行为选择最小验证；无固定单元/集成数量、覆盖率或形式 Gate。 |


## C01-F44 — `TemplateRepo.Delete(ctx, templateID)`

| Field | Current contract |
|---|---|
| Owner | PM15 / Reuse, Static Export & Template Repository |
| Kind / points | repository / 2 |
| Responsibility | Delete template. |
| Input | template_id |
| Output | error |
| Caller / actor | C08-F03 |
| Calls | — |
| State / side effect | 仅操作本Function明确职责对应的领域状态或注入依赖；路径ownership见active_module_map。 |
| Result / debug | TEMPLATE_REPO_DELETE |
| Minimal verification | 按本函数明确行为选择最小验证；无固定单元/集成数量、覆盖率或形式 Gate。 |


## C01-F45 — `RelayRepo.Create(ctx, relay)`

| Field | Current contract |
|---|---|
| Owner | PM11 / Encrypted Relay & Repository |
| Kind / points | repository / 2 |
| Responsibility | Insert relay. |
| Input | RelayLink |
| Output | RelayLink |
| Caller / actor | C20-F01 |
| Calls | — |
| State / side effect | 仅操作本Function明确职责对应的领域状态或注入依赖；路径ownership见active_module_map。 |
| Result / debug | RELAY_REPO_CREATE |
| Minimal verification | 按本函数明确行为选择最小验证；无固定单元/集成数量、覆盖率或形式 Gate。 |


## C01-F46 — `RelayRepo.Get(ctx, relayID)`

| Field | Current contract |
|---|---|
| Owner | PM11 / Encrypted Relay & Repository |
| Kind / points | repository / 2 |
| Responsibility | Read relay. |
| Input | relay_id |
| Output | RelayLink |
| Caller / actor | C20-F12 |
| Calls | — |
| State / side effect | 仅操作本Function明确职责对应的领域状态或注入依赖；路径ownership见active_module_map。 |
| Result / debug | RELAY_REPO_GET |
| Minimal verification | 按本函数明确行为选择最小验证；无固定单元/集成数量、覆盖率或形式 Gate。 |


## C01-F47 — `RelayRepo.Update(ctx, relay)`

| Field | Current contract |
|---|---|
| Owner | PM11 / Encrypted Relay & Repository |
| Kind / points | repository / 2 |
| Responsibility | Update relay. |
| Input | RelayLink |
| Output | RelayLink |
| Caller / actor | C20-F07 |
| Calls | — |
| State / side effect | 仅操作本Function明确职责对应的领域状态或注入依赖；路径ownership见active_module_map。 |
| Result / debug | RELAY_REPO_UPDATE |
| Minimal verification | 按本函数明确行为选择最小验证；无固定单元/集成数量、覆盖率或形式 Gate。 |


## C01-F48 — `RelayRepo.List(ctx, filter)`

| Field | Current contract |
|---|---|
| Owner | PM11 / Encrypted Relay & Repository |
| Kind / points | repository / 2 |
| Responsibility | List relays. |
| Input | RelayFilter |
| Output | []RelayLink |
| Caller / actor | C20-F11 |
| Calls | — |
| State / side effect | 仅操作本Function明确职责对应的领域状态或注入依赖；路径ownership见active_module_map。 |
| Result / debug | RELAY_REPO_LIST |
| Minimal verification | 按本函数明确行为选择最小验证；无固定单元/集成数量、覆盖率或形式 Gate。 |


## C01-F49 — `RelayRepo.Delete(ctx, relayID)`

| Field | Current contract |
|---|---|
| Owner | PM11 / Encrypted Relay & Repository |
| Kind / points | repository / 2 |
| Responsibility | Delete relay. |
| Input | relay_id |
| Output | error |
| Caller / actor | C20-F08 |
| Calls | — |
| State / side effect | 仅操作本Function明确职责对应的领域状态或注入依赖；路径ownership见active_module_map。 |
| Result / debug | RELAY_REPO_DELETE |
| Minimal verification | 按本函数明确行为选择最小验证；无固定单元/集成数量、覆盖率或形式 Gate。 |


## C01-F50 — `CloudflareRepo.CreateProvider(ctx, provider)`

| Field | Current contract |
|---|---|
| Owner | PM12 / Domain, Cloudflare & Certificate Autonomy |
| Kind / points | repository / 2 |
| Responsibility | Insert provider. |
| Input | CloudflareProvider |
| Output | CloudflareProvider |
| Caller / actor | C21-F01 |
| Calls | — |
| State / side effect | 仅操作本Function明确职责对应的领域状态或注入依赖；路径ownership见active_module_map。 |
| Result / debug | CF_REPO_PROVIDER_CREATE |
| Minimal verification | 按本函数明确行为选择最小验证；无固定单元/集成数量、覆盖率或形式 Gate。 |


## C01-F51 — `CloudflareRepo.ListProviders(ctx)`

| Field | Current contract |
|---|---|
| Owner | PM12 / Domain, Cloudflare & Certificate Autonomy |
| Kind / points | repository / 2 |
| Responsibility | List providers. |
| Input | none |
| Output | []CloudflareProvider |
| Caller / actor | C21-F12 |
| Calls | — |
| State / side effect | 仅操作本Function明确职责对应的领域状态或注入依赖；路径ownership见active_module_map。 |
| Result / debug | CF_REPO_PROVIDER_LIST |
| Minimal verification | 按本函数明确行为选择最小验证；无固定单元/集成数量、覆盖率或形式 Gate。 |


## C01-F52 — `CloudflareRepo.CreateHostname(ctx, hostname)`

| Field | Current contract |
|---|---|
| Owner | PM12 / Domain, Cloudflare & Certificate Autonomy |
| Kind / points | repository / 2 |
| Responsibility | Insert hostname. |
| Input | Hostname |
| Output | Hostname |
| Caller / actor | C21-F02 |
| Calls | — |
| State / side effect | 仅操作本Function明确职责对应的领域状态或注入依赖；路径ownership见active_module_map。 |
| Result / debug | CF_REPO_HOSTNAME_CREATE |
| Minimal verification | 按本函数明确行为选择最小验证；无固定单元/集成数量、覆盖率或形式 Gate。 |


## C01-F53 — `CloudflareRepo.UpdateHostname(ctx, hostname)`

| Field | Current contract |
|---|---|
| Owner | PM12 / Domain, Cloudflare & Certificate Autonomy |
| Kind / points | repository / 2 |
| Responsibility | Update hostname. |
| Input | Hostname |
| Output | Hostname |
| Caller / actor | C21-F04 |
| Calls | — |
| State / side effect | 仅操作本Function明确职责对应的领域状态或注入依赖；路径ownership见active_module_map。 |
| Result / debug | CF_REPO_HOSTNAME_UPDATE |
| Minimal verification | 按本函数明确行为选择最小验证；无固定单元/集成数量、覆盖率或形式 Gate。 |


## C01-F54 — `CloudflareRepo.ListHostnames(ctx, filter)`

| Field | Current contract |
|---|---|
| Owner | PM12 / Domain, Cloudflare & Certificate Autonomy |
| Kind / points | repository / 2 |
| Responsibility | List hostnames. |
| Input | HostnameFilter |
| Output | []Hostname |
| Caller / actor | C21-F13 |
| Calls | — |
| State / side effect | 仅操作本Function明确职责对应的领域状态或注入依赖；路径ownership见active_module_map。 |
| Result / debug | CF_REPO_HOSTNAME_LIST |
| Minimal verification | 按本函数明确行为选择最小验证；无固定单元/集成数量、覆盖率或形式 Gate。 |


## C01-F55 — `CertificateRepo.CreateProfile(ctx, profile)`

| Field | Current contract |
|---|---|
| Owner | PM12 / Domain, Cloudflare & Certificate Autonomy |
| Kind / points | repository / 2 |
| Responsibility | Insert certificate profile. |
| Input | CertificateProfile |
| Output | CertificateProfile |
| Caller / actor | C21-F05 |
| Calls | — |
| State / side effect | 仅操作本Function明确职责对应的领域状态或注入依赖；路径ownership见active_module_map。 |
| Result / debug | CERT_REPO_PROFILE_CREATE |
| Minimal verification | 按本函数明确行为选择最小验证；无固定单元/集成数量、覆盖率或形式 Gate。 |


## C01-F56 — `CertificateRepo.ListProfiles(ctx, filter)`

| Field | Current contract |
|---|---|
| Owner | PM12 / Domain, Cloudflare & Certificate Autonomy |
| Kind / points | repository / 2 |
| Responsibility | List certificate profiles. |
| Input | CertificateProfileFilter |
| Output | []CertificateProfile |
| Caller / actor | C21-F14 |
| Calls | — |
| State / side effect | 仅操作本Function明确职责对应的领域状态或注入依赖；路径ownership见active_module_map。 |
| Result / debug | CERT_REPO_PROFILE_LIST |
| Minimal verification | 按本函数明确行为选择最小验证；无固定单元/集成数量、覆盖率或形式 Gate。 |


## C01-F57 — `CredentialRepo.Create(ctx, credential)`

| Field | Current contract |
|---|---|
| Owner | PM02 / Node Inventory, Credentials & Repositories |
| Kind / points | repository / 2 |
| Responsibility | Insert credential. |
| Input | SSHCredential |
| Output | SSHCredential |
| Caller / actor | C04-F01 |
| Calls | — |
| State / side effect | 仅操作本Function明确职责对应的领域状态或注入依赖；路径ownership见active_module_map。 |
| Result / debug | CREDENTIAL_REPO_CREATE |
| Minimal verification | 按本函数明确行为选择最小验证；无固定单元/集成数量、覆盖率或形式 Gate。 |


## C01-F58 — `CredentialRepo.Get(ctx, credentialID)`

| Field | Current contract |
|---|---|
| Owner | PM02 / Node Inventory, Credentials & Repositories |
| Kind / points | repository / 2 |
| Responsibility | Read credential. |
| Input | credential_id |
| Output | SSHCredential |
| Caller / actor | C04-F02;C04-F04;C04-F08 |
| Calls | — |
| State / side effect | 仅操作本Function明确职责对应的领域状态或注入依赖；路径ownership见active_module_map。 |
| Result / debug | CREDENTIAL_REPO_GET |
| Minimal verification | 按本函数明确行为选择最小验证；无固定单元/集成数量、覆盖率或形式 Gate。 |


## C01-F59 — `CredentialRepo.Update(ctx, credential)`

| Field | Current contract |
|---|---|
| Owner | PM02 / Node Inventory, Credentials & Repositories |
| Kind / points | repository / 2 |
| Responsibility | Update credential. |
| Input | SSHCredential |
| Output | SSHCredential |
| Caller / actor | C04-F02 |
| Calls | — |
| State / side effect | 仅操作本Function明确职责对应的领域状态或注入依赖；路径ownership见active_module_map。 |
| Result / debug | CREDENTIAL_REPO_UPDATE |
| Minimal verification | 按本函数明确行为选择最小验证；无固定单元/集成数量、覆盖率或形式 Gate。 |


## C01-F60 — `CredentialRepo.List(ctx)`

| Field | Current contract |
|---|---|
| Owner | PM02 / Node Inventory, Credentials & Repositories |
| Kind / points | repository / 2 |
| Responsibility | List credentials. |
| Input | none |
| Output | []SSHCredential |
| Caller / actor | C04-F09 |
| Calls | — |
| State / side effect | 仅操作本Function明确职责对应的领域状态或注入依赖；路径ownership见active_module_map。 |
| Result / debug | CREDENTIAL_REPO_LIST |
| Minimal verification | 按本函数明确行为选择最小验证；无固定单元/集成数量、覆盖率或形式 Gate。 |


## C01-F61 — `CredentialRepo.Delete(ctx, credentialID)`

| Field | Current contract |
|---|---|
| Owner | PM02 / Node Inventory, Credentials & Repositories |
| Kind / points | repository / 2 |
| Responsibility | Delete credential. |
| Input | credential_id |
| Output | error |
| Caller / actor | C04-F03 |
| Calls | — |
| State / side effect | 仅操作本Function明确职责对应的领域状态或注入依赖；路径ownership见active_module_map。 |
| Result / debug | CREDENTIAL_REPO_DELETE |
| Minimal verification | 按本函数明确行为选择最小验证；无固定单元/集成数量、覆盖率或形式 Gate。 |


## C02-F01 — `BuildRouter(services)`

| Field | Current contract |
|---|---|
| Owner | PM00 / Controller Platform, Store Core & Task Runtime |
| Kind / points | transport / 3 |
| Responsibility | 注册 `/api/v1` 和 SPA。 |
| Input | Service 集合，含已构造的 httpapi/drafts.DraftReader、DraftPatcher、DraftCompiler、DraftValidator 与 SPA handler |
| Output | http.Handler |
| Caller / actor | C00-F05 |
| Calls | C06-F09;C06-F07;C06-F08;C23-F03;C23-F01;C21-F06;C25-F02;C25-F06;C25-F08;C25-F09;C25-F10;C26-F09;C27-F01;C27-F02;C27-F03;C27-F04;C18-F01;C18-F02;C18-F08;C02-F08;C02-F09;C02-F10;C02-F11;C02-F12;C02-F13;C02-F14;C02-F15;C02-F16;C02-F17;C02-F18;C02-F19;C02-F20;C02-F21;C02-F22;C02-F23;C02-F24;C02-F25;C02-F26;C02-F27;C02-F28;C02-F29;C02-F30;C02-F31;C02-F32;C02-F33;C02-F34;C02-F37;C02-F38;C02-F40;C02-F41;C02-F42;C02-F43;C02-F44;C02-F45;C02-F46;C02-F47;C02-F48;C02-F49;C02-F50;C02-F51;C02-F52;C02-F53;C02-F54;C02-F55;C02-F56;C02-F57;C02-F58;C02-F59;C02-F60;C02-F61;C02-F62;C02-F63;C02-F64;C02-F65;C02-F66;C02-F67;C02-F68;C02-F69;C02-F70;C02-F71;C02-F72;C02-F73;C02-F74;C02-F75; C02-F76 |
| State / side effect | 只做注册/传输适配；GET /api/v1/nodes/{id}/draft 注册 NewGetHandler，PATCH同路径注册 NewPatchHandler，POST /api/v1/nodes/{id}/draft/compile 注册 NewCompileHandler，POST /api/v1/nodes/{id}/draft/validate 注册 NewValidateHandler；读取/初始化交 C02-F17/C10-F01，保存交 C02-F18/C10-F02，纯读编译交 C02-F20/C10-F06，只读模型校验交 C02-F19/C10-F05；保持 API/SPA 分离，不另写 DTO/领域逻辑。 |
| Result / debug | 启动时打印路由数量 |
| Minimal verification | 真实Controller注入DraftReader后HTTP GET→F01/F21/F08返回DraftView，首次初始化、已有Draft完整不变、真实绑定及错误持久边界；保留既有PATCH/compile与路由/path/context/SPA/日志计数检查。见PM00 draft-get-composition。 |


## C02-F02 — `DecodeJSON(r, dst)`

| Field | Current contract |
|---|---|
| Owner | PM00 / Controller Platform, Store Core & Task Runtime |
| Kind / points | transport / 3 |
| Responsibility | 统一 body 解码与错误格式。 |
| Input | HTTP Request |
| Output | error |
| Caller / actor | C02-F09;C02-F10;C02-F11;C02-F12;C02-F14;C02-F15;C02-F16;C02-F18;C02-F19;C02-F20;C02-F21;C02-F22;C02-F23;C02-F24;C02-F25;C02-F26;C02-F28;C02-F29;C02-F30;C02-F31;C02-F32;C02-F33;C02-F34;C02-F37;C02-F38;C02-F40;C02-F41;C02-F42;C02-F43;C02-F44;C02-F45;C02-F46;C02-F47;C02-F48;C02-F49;C02-F51;C02-F52;C02-F53;C02-F54;C02-F55;C02-F57;C02-F59;C02-F60;C02-F61;C02-F62;C02-F63;C02-F64;C02-F65;C02-F66;C02-F67;C02-F68;C02-F69;C02-F70;C02-F72;C02-F74 |
| Calls | — |
| State / side effect | 只做注册/传输适配；副作用由所列领域callee负责。F18复用本解码入口读取四组presence-aware DTO，不增加第二套body读取；具体对象/组null规则见F18。 F20复用本入口解码空struct请求；{}及null接受，unknown忽略但不成为编译override。 |
| Result / debug | API_BAD_JSON |
| Minimal verification | 按本函数明确行为选择最小验证；无固定单元/集成数量、覆盖率或形式 Gate。 |


## C02-F03 — `WriteAPIResult(w, result)`

| Field | Current contract |
|---|---|
| Owner | PM00 / Controller Platform, Store Core & Task Runtime |
| Kind / points | transport / 3 |
| Responsibility | 统一 JSON envelope。 |
| Input | Result |
| Output | 无 |
| Caller / actor | C02-F08;C02-F09;C02-F10;C02-F11;C02-F12;C02-F13;C02-F14;C02-F15;C02-F16;C02-F17;C02-F18;C02-F19;C02-F20;C02-F21;C02-F22;C02-F23;C02-F24;C02-F25;C02-F26;C02-F27;C02-F28;C02-F29;C02-F30;C02-F31;C02-F32;C02-F33;C02-F34;C02-F37;C02-F38;C02-F40;C02-F41;C02-F42;C02-F43;C02-F44;C02-F45;C02-F46;C02-F47;C02-F48;C02-F49;C02-F50;C02-F51;C02-F52;C02-F53;C02-F54;C02-F55;C02-F56;C02-F57;C02-F58;C02-F59;C02-F60;C02-F61;C02-F62;C02-F63;C02-F64;C02-F65;C02-F66;C02-F67;C02-F68;C02-F69;C02-F70;C02-F71;C02-F72;C02-F73;C02-F74;C02-F75; C02-F76 |
| Calls | — |
| State / side effect | 只做注册/传输适配；副作用由所列领域callee负责。F18使用WriteAPIResultContext输出真实Draft Result并传播request_id与writer error；成功200，失败沿现有common映射。 F20输出CompileDraftResponse完整产物；json以RawMessage传输，request_id与错误沿现有common。 |
| Result / debug | 附 request_id |
| Minimal verification | 按本函数明确行为选择最小验证；无固定单元/集成数量、覆盖率或形式 Gate。 |


## C02-F04 — `MapDomainError(err)`

| Field | Current contract |
|---|---|
| Owner | PM00 / Controller Platform, Store Core & Task Runtime |
| Kind / points | transport / 3 |
| Responsibility | 将业务错误映射为稳定 code。 |
| Input | domain error |
| Output | HTTP status + APIError |
| Caller / actor | HTTP request or browser SSE download |
| Calls | — |
| State / side effect | 只做注册/传输适配；副作用由所列领域callee负责。 |
| Result / debug | 未知错误为 INTERNAL_ERROR |
| Minimal verification | 按本函数明确行为选择最小验证；无固定单元/集成数量、覆盖率或形式 Gate。 |


## C02-F05 — `StreamTaskEvents(taskID)`

| Field | Current contract |
|---|---|
| Owner | PM00 / Controller Platform, Store Core & Task Runtime |
| Kind / points | transport / 3 |
| Responsibility | 实时输出任务阶段、stdout/stderr、进度。 |
| Input | task_id |
| Output | SSE/WS stream |
| Caller / actor | C02-F57 |
| Calls | C01-F31 |
| State / side effect | 只做注册/传输适配；副作用由所列领域callee负责。 |
| Result / debug | 断开不取消后台任务 |
| Minimal verification | 按本函数明确行为选择最小验证；无固定单元/集成数量、覆盖率或形式 Gate。 |


## C02-F06 — `DownloadArtifact(id)`

| Field | Current contract |
|---|---|
| Owner | PM00 / Controller Platform, Store Core & Task Runtime |
| Kind / points | transport / 3 |
| Responsibility | 下载编译配置、订阅、备份、日志。 |
| Input | artifact_id |
| Output | 文件流 |
| Caller / actor | HTTP request or browser SSE download |
| Calls | C01-F33 |
| State / side effect | 只做注册/传输适配；副作用由所列领域callee负责。 |
| Result / debug | 文件不存在返回 404 |
| Minimal verification | 按本函数明确行为选择最小验证；无固定单元/集成数量、覆盖率或形式 Gate。 |


## C02-F07 — `ServeSPA(path)`

| Field | Current contract |
|---|---|
| Owner | PM00 / Controller Platform, Store Core & Task Runtime |
| Kind / points | transport / 3 |
| Responsibility | 返回嵌入式 React 构建。 |
| Input | URL path |
| Output | 静态页面 |
| Caller / actor | HTTP request or browser SSE download |
| Calls | — |
| State / side effect | 只做注册/传输适配；副作用由所列领域callee负责。 |
| Result / debug | API 路由不得被 SPA fallback 吞掉 |
| Minimal verification | 按本函数明确行为选择最小验证；无固定单元/集成数量、覆盖率或形式 Gate。 |


## C02-F08 — `HandleListNodes(w,r)`

| Field | Current contract |
|---|---|
| Owner | PM02 / Node Inventory, Credentials & Repositories |
| Kind / points | transport / 3 |
| Responsibility | Bodyless GET /api/v1/nodes 调用 Node list service，输出七字段持久 Node summary；不解码 body 或读取 query。 |
| Input | request context；无 body/filter/query |
| Output | NodeSummary[] |
| Caller / actor | C02-F01;C29-F02;C29-F13 |
| Calls | C03-F05;C02-F03 |
| State / side effect | 只做注册/传输适配；副作用由所列领域callee负责。 |
| Result / debug | API_NODE_LIST |
| Minimal verification | 按本函数明确行为选择最小验证；无固定单元/集成数量、覆盖率或形式 Gate。 |


## C02-F09 — `HandleCreateNode(w,r)`

| Field | Current contract |
|---|---|
| Owner | PM02 / Node Inventory, Credentials & Repositories |
| Kind / points | transport / 3 |
| Responsibility | Create node record. |
| Input | CreateNodeRequest |
| Output | Node |
| Caller / actor | C02-F01 |
| Calls | C03-F01;C02-F02;C02-F03 |
| State / side effect | 只做注册/传输适配；副作用由所列领域callee负责。 |
| Result / debug | API_NODE_CREATE |
| Minimal verification | 按本函数明确行为选择最小验证；无固定单元/集成数量、覆盖率或形式 Gate。 |


## C02-F10 — `HandleGetNode(w,r)`

| Field | Current contract |
|---|---|
| Owner | PM02 / Node Inventory, Credentials & Repositories |
| Kind / points | transport / 3 |
| Responsibility | Return node detail. |
| Input | node_id |
| Output | NodeDetail |
| Caller / actor | C02-F01 |
| Calls | C03-F04;C02-F02;C02-F03 |
| State / side effect | 只做注册/传输适配；副作用由所列领域callee负责。 |
| Result / debug | API_NODE_GET |
| Minimal verification | 按本函数明确行为选择最小验证；无固定单元/集成数量、覆盖率或形式 Gate。 |


## C02-F11 — `HandleUpdateNode(w,r)`

| Field | Current contract |
|---|---|
| Owner | PM02 / Node Inventory, Credentials & Repositories |
| Kind / points | transport / 3 |
| Responsibility | Patch node. |
| Input | node_id/patch |
| Output | Node |
| Caller / actor | C02-F01 |
| Calls | C03-F02;C02-F02;C02-F03 |
| State / side effect | 只做注册/传输适配；副作用由所列领域callee负责。 |
| Result / debug | API_NODE_UPDATE |
| Minimal verification | 按本函数明确行为选择最小验证；无固定单元/集成数量、覆盖率或形式 Gate。 |


## C02-F12 — `HandleDeleteNode(w,r)`

| Field | Current contract |
|---|---|
| Owner | PM02 / Node Inventory, Credentials & Repositories |
| Kind / points | transport / 3 |
| Responsibility | Delete Controller node record. |
| Input | node_id/options |
| Output | DeleteReport |
| Caller / actor | C02-F01 |
| Calls | C03-F03;C02-F02;C02-F03 |
| State / side effect | 只做注册/传输适配；副作用由所列领域callee负责。 |
| Result / debug | API_NODE_DELETE |
| Minimal verification | 按本函数明确行为选择最小验证；无固定单元/集成数量、覆盖率或形式 Gate。 |


## C02-F13 — `HandleTestNodeSSH(w,r)`

| Field | Current contract |
|---|---|
| Owner | PM02 / Node Inventory, Credentials & Repositories |
| Kind / points | transport / 3 |
| Responsibility | Run SSH test. |
| Input | node_id |
| Output | SSHTestResult |
| Caller / actor | C02-F01 |
| Calls | C03-F06;C02-F03 |
| State / side effect | 只做注册/传输适配；副作用由所列领域callee负责。 |
| Result / debug | API_NODE_SSH_TEST |
| Minimal verification | 按本函数明确行为选择最小验证；无固定单元/集成数量、覆盖率或形式 Gate。 |


## C02-F14 — `HandleProbeNode(w,r)`

| Field | Current contract |
|---|---|
| Owner | PM02 / Node Inventory, Credentials & Repositories |
| Kind / points | transport / 3 |
| Responsibility | Queue manual probe. |
| Input | node_id |
| Output | Task |
| Caller / actor | C02-F01 |
| Calls | C03-F07;C02-F02;C02-F03 |
| State / side effect | 只做注册/传输适配；副作用由所列领域callee负责。 |
| Result / debug | API_NODE_PROBE |
| Minimal verification | 按本函数明确行为选择最小验证；无固定单元/集成数量、覆盖率或形式 Gate。 |


## C02-F15 — `HandleBootstrapNode(w,r)`

| Field | Current contract |
|---|---|
| Owner | PM03 / SSH Transport & Node Bootstrap |
| Kind / points | transport / 3 |
| Responsibility | Queue one-click bootstrap. |
| Input | node_id/options |
| Output | Task |
| Caller / actor | C02-F01 |
| Calls | C07-F09;C02-F02;C02-F03 |
| State / side effect | 只做注册/传输适配；副作用由所列领域callee负责。 |
| Result / debug | API_NODE_BOOTSTRAP |
| Minimal verification | 按本函数明确行为选择最小验证；无固定单元/集成数量、覆盖率或形式 Gate。 |


## C02-F16 — `HandleCloneNode(w,r)`

| Field | Current contract |
|---|---|
| Owner | PM15 / Reuse, Static Export & Template Repository |
| Kind / points | transport / 3 |
| Responsibility | Clone node record and full Draft. |
| Input | source_id/overrides |
| Output | Node/Draft |
| Caller / actor | C02-F01 |
| Calls | C08-F05;C02-F02;C02-F03;C03-F09 |
| State / side effect | 只做注册/传输适配；副作用由所列领域callee负责。 |
| Result / debug | API_NODE_CLONE |
| Minimal verification | 按本函数明确行为选择最小验证；无固定单元/集成数量、覆盖率或形式 Gate。 |


## C02-F17 — `HandleGetDraft(w,r)`

| Field | Current contract |
|---|---|
| Owner | PM17 / Drafts, Revisions & Configuration Workspace |
| Kind / points | transport / 3 |
| Responsibility | Return editable Draft. |
| Input | node_id |
| Output | DraftView (`draft`, `node_clients`) |
| Caller / actor | C02-F01 |
| Calls | C10-F01;C02-F03 |
| State / side effect | 无请求体；adapter 不新增副作用；C10-F01 可能初始化缺失 Draft，F08 失败仍保留初始化。 |
| Result / debug | API_DRAFT_GET |
| Minimal verification | 按本函数明确行为选择最小验证；无固定单元/集成数量、覆盖率或形式 Gate。 |


## C02-F18 — `HandlePatchDraft(w,r)`

| Field | Current contract |
|---|---|
| Owner | PM17 / Drafts, Revisions & Configuration Workspace |
| Kind / points | transport / 3 |
| Responsibility | 将局部配置HTTP输入适配到真实C10-F02，仅保存中心Draft。 |
| Input | `r.PathValue("id")`与原context；JSON对象可选inbounds/outbounds/core/raw_patch，结构沿typed Document；缺省保留、组null拒绝、列表完整值；[HTTP冻结task](../pm/PM17/workers/c02-f18-patch-draft-http.md) |
| Output | common Result envelope；data为F02真实持久drafts.Draft（node_id/draft_version/document/created_at/updated_at），request_id贯通；HandlePatchDraft返回error |
| Caller / actor | C02-F01 |
| Calls | C10-F02;C02-F02;C02-F03 |
| State / side effect | NewPatchHandler(DraftPatcher)提供ServeHTTP/HandlePatchDraft；DecodeJSON→一次PatchDraft→WriteAPIResultContext。四组按显式值映射drafts.Patch，RawPatch内部present/value三态与大数保持；未知字段沿既有JSON惯例忽略，不映射Version/schema/Traffic Policy/Quota/身份body。空对象仍由F02保存递增；Core空对象保存未配置态。PM00 [#1280](https://github.com/wcyws/xui/pull/1280) 已接通真实 BuildController/BuildRouter，同一 DB/transactor 构造 Draft repository/service；保存不表示 Push 或节点 Apply。 |
| Result / debug | API_DRAFT_PATCH为事件；空body/非对象/组null/类型错误/尾随JSON经DecodeJSON为API_BAD_JSON；provider错误沿common映射，handler保留provider与writer cause。 |
| Minimal verification | HTTP JSON→ServeMux→真实F02/repository/migration保存并读回；显式替换/未选保留、列表清空、RawPatch三态大数、空patch版本；错误输入不改原行及必要cause。 |


## C02-F19 — `HandleValidateDraft(w,r)`

| Field | Current contract |
|---|---|
| Owner | PM17 / Drafts, Revisions & Configuration Workspace |
| Kind / points | transport / 3 |
| Responsibility | 通过薄 HTTP adapter 返回已保存 Draft 的真实校验报告；配置结果与运行失败分开。 |
| Input | POST /api/v1/nodes/{id}/draft/validate；原 request context/path id；body {} 经 common.DecodeJSON 空 struct，无配置 override。 |
| Output | 200 common data 为原样 ir.ValidationReport{valid,findings}；配置失败含首个 finding 且 valid=false；无报告运行失败返回 common error envelope；HandleValidateDraft 返回 provider/writer error。 |
| Caller / actor | C02-F01 |
| Calls | C10-F05;C02-F02;C02-F03 |
| State / side effect | 单次 DraftValidator.ValidateDraft 消费 C10-F05；不编译、不保存/初始化、不推进 applied、不 Push。成功或配置失败报告走 data，ok 仅表示取得报告，配置结果读 valid；零报告运行失败保持失败。PM00 BuildController/BuildRouter 已生产装配同库 ValidationService 与本 POST 路由，见 PM00 draft-validate-composition。 |
| Result / debug | API_DRAFT_VALIDATE 仅事件标识；坏 body 400 API_BAD_JSON；零报告错误按 common 映射（缺 Draft 404、invalid 400、unavailable 503、私有码/未知 500）；配置报告保留 warning/首个 finding 的 severity/code/message/object_id/object_type/path，直接方法保留原 cause 并 join writer error。 |
| Minimal verification | 真实 HTTP→F05→生产 migrations/SQLite/Draft/PM04→BuildNodeIR；warning、配置失败真实 object/path、缺 Draft 零创建、真实闭库运行故障失败、成功失败 Draft 不变/reopen、成功身份不变/reopen；注入仅证明 context/path/单次调用及 provider/writer cause。见 PM17 F19 task。 |


## C02-F20 — `HandleCompileDraft(w,r)`

| Field | Current contract |
|---|---|
| Owner | PM17 / Drafts, Revisions & Configuration Workspace |
| Kind / points | transport / 3 |
| Responsibility | 一次消费真实C10-F06，薄传输完整编译预览/映射/Warnings/Validation/Trace；精确HTTP合同见PM17 F20 task。 |
| Input | POST /api/v1/nodes/{id}/draft/compile 的 id/context；common.DecodeJSON空结构请求，{}及null接受，unknown忽略；无target/Core/API/patch override |
| Output | CompileDraftResponse：CompiledNode全部12字段顶层snake_case；json为RawMessage最终JSON对象，其余值和嵌套类型原样保留；common envelope/request_id |
| Caller / actor | C02-F01 |
| Calls | C10-F06;C02-F02;C02-F03 |
| State / side effect | 只读适配，不创建/保存Draft、不改version/applied、不Push；PM00 [#1286](https://github.com/wcyws/xui/pull/1286) 已接通生产 router/app，同一 DB/transactor 与 Draft/Client repositories 构造 PreviewService 并注入 POST handler。 |
| Result / debug | API_DRAFT_COMPILE仅事件标识；坏body API_BAD_JSON；provider错误沿common映射，保留cause/writer error |
| Minimal verification | 最小真实HTTP→F06→迁移/SQLite/PM04→BuildNodeIR/CompileNode；可读JSON/Trace同源、重开无写、缺Draft不建行、必要失败/context/cause。 |


## C02-F21 — `HandleDiffDraft(w,r)`

| Field | Current contract |
|---|---|
| Owner | PM17 / Drafts, Revisions & Configuration Workspace |
| Kind / points | transport / 3 |
| Responsibility | Compare Draft with applied Revision. |
| Input | node_id |
| Output | DraftDiff |
| Caller / actor | C02-F01 |
| Calls | C10-F07;C02-F02;C02-F03 |
| State / side effect | 只做注册/传输适配；副作用由所列领域callee负责。 |
| Result / debug | API_DRAFT_DIFF |
| Minimal verification | 按本函数明确行为选择最小验证；无固定单元/集成数量、覆盖率或形式 Gate。 |


## C02-F22 — `HandlePushNode(w,r)`

| Field | Current contract |
|---|---|
| Owner | PM07 / Controller Deployment & Push Planning |
| Kind / points | transport / 3 |
| Responsibility | Queue full Revision Push. |
| Input | node_id/options |
| Output | Task |
| Caller / actor | C02-F01 |
| Calls | C19-F04;C02-F02;C02-F03 |
| State / side effect | 只做注册/传输适配；副作用由所列领域callee负责。 |
| Result / debug | API_NODE_PUSH |
| Minimal verification | 按本函数明确行为选择最小验证；无固定单元/集成数量、覆盖率或形式 Gate。 |


## C02-F23 — `HandleListRevisions(w,r)`

| Field | Current contract |
|---|---|
| Owner | PM17 / Drafts, Revisions & Configuration Workspace |
| Kind / points | transport / 3 |
| Responsibility | List immutable revisions. |
| Input | node_id |
| Output | NodeRevision[] |
| Caller / actor | C02-F01 |
| Calls | C02-F02;C02-F03;C10-F11 |
| State / side effect | 只做注册/传输适配；副作用由所列领域callee负责。 |
| Result / debug | API_REVISION_LIST |
| Minimal verification | 按本函数明确行为选择最小验证；无固定单元/集成数量、覆盖率或形式 Gate。 |


## C02-F24 — `HandleRollbackRevision(w,r)`

| Field | Current contract |
|---|---|
| Owner | PM07 / Controller Deployment & Push Planning |
| Kind / points | transport / 3 |
| Responsibility | Queue rollback deployment. |
| Input | node_id/revisionID |
| Output | Task |
| Caller / actor | C02-F01 |
| Calls | C19-F08;C02-F02;C02-F03 |
| State / side effect | 只做注册/传输适配；副作用由所列领域callee负责。 |
| Result / debug | API_REVISION_ROLLBACK |
| Minimal verification | 按本函数明确行为选择最小验证；无固定单元/集成数量、覆盖率或形式 Gate。 |


## C02-F25 — `HandleListClients(w,r)`

| Field | Current contract |
|---|---|
| Owner | PM04 / Clients, Node Bindings & Repositories |
| Kind / points | transport / 3 |
| Responsibility | List global clients. |
| Input | filter |
| Output | GlobalClient[] |
| Caller / actor | C02-F01 |
| Calls | C02-F02;C02-F03;C09-F12 |
| State / side effect | 只做注册/传输适配；副作用由所列领域callee负责。 |
| Result / debug | API_CLIENT_LIST |
| Minimal verification | 按本函数明确行为选择最小验证；无固定单元/集成数量、覆盖率或形式 Gate。 |


## C02-F26 — `HandleCreateClient(w,r)`

| Field | Current contract |
|---|---|
| Owner | PM04 / Clients, Node Bindings & Repositories |
| Kind / points | transport / 3 |
| Responsibility | Create global identity. |
| Input | CreateClientRequest |
| Output | GlobalClient |
| Caller / actor | C02-F01 |
| Calls | C09-F01;C02-F02;C02-F03 |
| State / side effect | 只做注册/传输适配；副作用由所列领域callee负责。 |
| Result / debug | API_CLIENT_CREATE |
| Minimal verification | 按本函数明确行为选择最小验证；无固定单元/集成数量、覆盖率或形式 Gate。 |


## C02-F27 — `HandleGetClient(w,r)`

| Field | Current contract |
|---|---|
| Owner | PM04 / Clients, Node Bindings & Repositories |
| Kind / points | transport / 3 |
| Responsibility | Return client. |
| Input | r.PathValue("id")与原context；无请求body |
| Output | GlobalClient |
| Caller / actor | C02-F01 |
| Calls | C02-F03;C09-F11 |
| State / side effect | 只调用C09-F11一次，完整GlobalClient经common envelope返回；不调用DecodeJSON，不构造持久依赖。 |
| Result / debug | API_CLIENT_GET |
| Minimal verification | 按本函数明确行为选择最小验证；无固定单元/集成数量、覆盖率或形式 Gate。 |


## C02-F28 — `HandleUpdateClient(w,r)`

| Field | Current contract |
|---|---|
| Owner | PM04 / Clients, Node Bindings & Repositories |
| Kind / points | transport / 3 |
| Responsibility | Update identity. |
| Input | client_id/patch |
| Output | GlobalClient |
| Caller / actor | C02-F01 |
| Calls | C09-F02;C02-F02;C02-F03 |
| State / side effect | 只做注册/传输适配；副作用由所列领域callee负责。 |
| Result / debug | API_CLIENT_UPDATE |
| Minimal verification | 按本函数明确行为选择最小验证；无固定单元/集成数量、覆盖率或形式 Gate。 |


## C02-F29 — `HandleDeleteClient(w,r)`

| Field | Current contract |
|---|---|
| Owner | PM04 / Clients, Node Bindings & Repositories |
| Kind / points | transport / 3 |
| Responsibility | Delete client. |
| Input | client_id |
| Output | DeleteReport |
| Caller / actor | C02-F01 |
| Calls | C09-F03;C02-F02;C02-F03 |
| State / side effect | 只做注册/传输适配；副作用由所列领域callee负责。 |
| Result / debug | API_CLIENT_DELETE |
| Minimal verification | 按本函数明确行为选择最小验证；无固定单元/集成数量、覆盖率或形式 Gate。 |


## C02-F30 — `HandleAssignClient(w,r)`

| Field | Current contract |
|---|---|
| Owner | PM04 / Clients, Node Bindings & Repositories |
| Kind / points | transport / 3 |
| Responsibility | Assign shared identity to node. |
| Input | client/node/inbounds |
| Output | NodeClientBinding |
| Caller / actor | C02-F01 |
| Calls | C09-F04;C02-F02;C02-F03 |
| State / side effect | 只做注册/传输适配；副作用由所列领域callee负责。 |
| Result / debug | API_CLIENT_ASSIGN；拒绝 Traffic Policy 字段 |
| Minimal verification | 按本函数明确行为选择最小验证；无固定单元/集成数量、覆盖率或形式 Gate。 |


## C02-F31 — `HandlePatchNodeClient(w,r)`

| Field | Current contract |
|---|---|
| Owner | PM04 / Clients, Node Bindings & Repositories |
| Kind / points | transport / 3 |
| Responsibility | 修改节点用户绑定；拒绝quota/expiry/reset。 |
| Input | node/client/inbounds/enabled patch（不含 Traffic Policy） |
| Output | NodeClientBinding |
| Caller / actor | C02-F01 |
| Calls | C09-F05;C02-F02;C02-F03 |
| State / side effect | 只做注册/传输适配；副作用由所列领域callee负责。 |
| Result / debug | API_NODE_CLIENT_PATCH；拒绝 quota/expiry/reset |
| Minimal verification | 按本函数明确行为选择最小验证；无固定单元/集成数量、覆盖率或形式 Gate。 |


## C02-F32 — `HandleResetClientTraffic(w,r)`

| Field | Current contract |
|---|---|
| Owner | PM10 / Traffic, Quota & Node Autonomy |
| Kind / points | transport / 3 |
| Responsibility | API_CLIENT_TRAFFIC_RESET |
| Input | client_id |
| Output | Task |
| Caller / actor | C02-F01 |
| Calls | C23-F08;C02-F02;C02-F03 |
| State / side effect | 只做注册/传输适配；副作用由所列领域callee负责。 |
| Result / debug | API_CLIENT_TRAFFIC_RESET |
| Minimal verification | 按本函数明确行为选择最小验证；无固定单元/集成数量、覆盖率或形式 Gate。 |


## C02-F33 — `HandleGetRunningConfig(w,r)`

| Field | Current contract |
|---|---|
| Owner | PM07 / Controller Deployment & Push Planning |
| Kind / points | transport / 3 |
| Responsibility | API_RUNNING_CONFIG_GET |
| Input | node_id |
| Output | RunningConfigState |
| Caller / actor | C02-F01 |
| Calls | C18-F07;C02-F02;C02-F03 |
| State / side effect | 只做注册/传输适配；副作用由所列领域callee负责。 |
| Result / debug | API_RUNNING_CONFIG_GET |
| Minimal verification | 按本函数明确行为选择最小验证；无固定单元/集成数量、覆盖率或形式 Gate。 |


## C02-F34 — `HandleInstallCore(w,r)`

| Field | Current contract |
|---|---|
| Owner | PM07 / Controller Deployment & Push Planning |
| Kind / points | transport / 3 |
| Responsibility | Install Xray version. |
| Input | node_id/version |
| Output | Task |
| Caller / actor | C02-F01 |
| Calls | C18-F04;C02-F02;C02-F03 |
| State / side effect | 只做注册/传输适配；副作用由所列领域callee负责。 |
| Result / debug | API_CORE_INSTALL |
| Minimal verification | 按本函数明确行为选择最小验证；无固定单元/集成数量、覆盖率或形式 Gate。 |


## C02-F37 — `HandleGetNodeTraffic(w,r)`

| Field | Current contract |
|---|---|
| Owner | PM10 / Traffic, Quota & Node Autonomy |
| Kind / points | transport / 3 |
| Responsibility | Return node/inbound/outbound/client counters. |
| Input | node_id |
| Output | TrafficView |
| Caller / actor | C02-F01 |
| Calls | C23-F04;C02-F02;C02-F03 |
| State / side effect | 只做注册/传输适配；副作用由所列领域callee负责。 |
| Result / debug | API_TRAFFIC_GET |
| Minimal verification | 按本函数明确行为选择最小验证；无固定单元/集成数量、覆盖率或形式 Gate。 |


## C02-F38 — `HandleResetNodeTraffic(w,r)`

| Field | Current contract |
|---|---|
| Owner | PM10 / Traffic, Quota & Node Autonomy |
| Kind / points | transport / 3 |
| Responsibility | Reset node cycle. |
| Input | node_id |
| Output | Task |
| Caller / actor | C02-F01 |
| Calls | C23-F06;C02-F02;C02-F03 |
| State / side effect | 只做注册/传输适配；副作用由所列领域callee负责。 |
| Result / debug | API_TRAFFIC_NODE_RESET |
| Minimal verification | 按本函数明确行为选择最小验证；无固定单元/集成数量、覆盖率或形式 Gate。 |


## C02-F40 — `HandleGetClientTraffic(w,r)`

| Field | Current contract |
|---|---|
| Owner | PM10 / Traffic, Quota & Node Autonomy |
| Kind / points | transport / 3 |
| Responsibility | 向调用方传输一份全局 Client B 用量、各节点已入账 lifetime 贡献及后续真实同步状态；不按节点分配 B cycle。 |
| Input | client_id |
| Output | 目标 CrossNodeTraffic：全局 B 与节点已入账 lifetime 分列；synced/enforced/applied 须等待真实同步和节点执行来源，当前不可伪造。 |
| Caller / actor | C02-F01 |
| Calls | C23-F05;C02-F02;C02-F03 |
| State / side effect | 计划传输适配；副作用由所列领域 callee 负责。F05 已交读侧只给账本与水位，完整状态尚未交付；不能把 F07 的当前绑定水位当节点 B 周期或运行结果。 |
| Result / debug | API_TRAFFIC_CLIENT_GET |
| Minimal verification | 按本函数明确行为选择最小验证；无固定单元/集成数量、覆盖率或形式 Gate。 |


## C02-F41 — `HandleListRelays(w,r)`

| Field | Current contract |
|---|---|
| Owner | PM11 / Encrypted Relay & Repository |
| Kind / points | transport / 3 |
| Responsibility | List relay definitions. |
| Input | filter |
| Output | RelayLink[] |
| Caller / actor | C02-F01 |
| Calls | C02-F02;C02-F03;C20-F11 |
| State / side effect | 只做注册/传输适配；副作用由所列领域callee负责。 |
| Result / debug | API_RELAY_LIST |
| Minimal verification | 按本函数明确行为选择最小验证；无固定单元/集成数量、覆盖率或形式 Gate。 |


## C02-F42 — `HandleCreateRelay(w,r)`

| Field | Current contract |
|---|---|
| Owner | PM11 / Encrypted Relay & Repository |
| Kind / points | transport / 3 |
| Responsibility | Create encrypted relay composition. |
| Input | RelayRequest |
| Output | RelayLink |
| Caller / actor | C02-F01 |
| Calls | C20-F01;C02-F02;C02-F03 |
| State / side effect | 只做注册/传输适配；副作用由所列领域callee负责。 |
| Result / debug | API_RELAY_CREATE |
| Minimal verification | 按本函数明确行为选择最小验证；无固定单元/集成数量、覆盖率或形式 Gate。 |


## C02-F43 — `HandleUpdateRelay(w,r)`

| Field | Current contract |
|---|---|
| Owner | PM11 / Encrypted Relay & Repository |
| Kind / points | transport / 3 |
| Responsibility | Update relay. |
| Input | relay_id/patch |
| Output | RelayLink |
| Caller / actor | C02-F01 |
| Calls | C20-F07;C02-F02;C02-F03 |
| State / side effect | 只做注册/传输适配；副作用由所列领域callee负责。 |
| Result / debug | API_RELAY_UPDATE |
| Minimal verification | 按本函数明确行为选择最小验证；无固定单元/集成数量、覆盖率或形式 Gate。 |


## C02-F44 — `HandleDeleteRelay(w,r)`

| Field | Current contract |
|---|---|
| Owner | PM11 / Encrypted Relay & Repository |
| Kind / points | transport / 3 |
| Responsibility | Delete relay definition. |
| Input | relay_id |
| Output | DeleteReport |
| Caller / actor | C02-F01 |
| Calls | C20-F08;C02-F02;C02-F03 |
| State / side effect | 只做注册/传输适配；副作用由所列领域callee负责。 |
| Result / debug | API_RELAY_DELETE |
| Minimal verification | 按本函数明确行为选择最小验证；无固定单元/集成数量、覆盖率或形式 Gate。 |


## C02-F45 — `HandleDeployRelay(w,r)`

| Field | Current contract |
|---|---|
| Owner | PM11 / Encrypted Relay & Repository |
| Kind / points | transport / 3 |
| Responsibility | Queue landing/source deployment order. |
| Input | relay_id |
| Output | Task[] |
| Caller / actor | C02-F01 |
| Calls | C02-F02;C02-F03;C20-F13 |
| State / side effect | 只做注册/传输适配；副作用由所列领域callee负责。 |
| Result / debug | API_RELAY_DEPLOY |
| Minimal verification | 按本函数明确行为选择最小验证；无固定单元/集成数量、覆盖率或形式 Gate。 |


## C02-F46 — `HandleIssueCertificate(w,r)`

| Field | Current contract |
|---|---|
| Owner | PM12 / Domain, Cloudflare & Certificate Autonomy |
| Kind / points | transport / 3 |
| Responsibility | Issue certificate now. |
| Input | node/profile |
| Output | Task |
| Caller / actor | C02-F01 |
| Calls | C21-F07;C02-F02;C02-F03 |
| State / side effect | 只做注册/传输适配；副作用由所列领域callee负责。 |
| Result / debug | API_CERT_ISSUE |
| Minimal verification | 按本函数明确行为选择最小验证；无固定单元/集成数量、覆盖率或形式 Gate。 |


## C02-F47 — `HandleRenewCertificate(w,r)`

| Field | Current contract |
|---|---|
| Owner | PM12 / Domain, Cloudflare & Certificate Autonomy |
| Kind / points | transport / 3 |
| Responsibility | Renew certificate now. |
| Input | node/profile |
| Output | Task |
| Caller / actor | C02-F01 |
| Calls | C21-F08;C02-F02;C02-F03 |
| State / side effect | 只做注册/传输适配；副作用由所列领域callee负责。 |
| Result / debug | API_CERT_RENEW |
| Minimal verification | 按本函数明确行为选择最小验证；无固定单元/集成数量、覆盖率或形式 Gate。 |


## C02-F48 — `HandleGetCertificateStatus(w,r)`

| Field | Current contract |
|---|---|
| Owner | PM12 / Domain, Cloudflare & Certificate Autonomy |
| Kind / points | transport / 3 |
| Responsibility | Return certificate snapshot. |
| Input | node_id |
| Output | CertificateState[] |
| Caller / actor | C02-F01 |
| Calls | C21-F09;C02-F02;C02-F03 |
| State / side effect | 只做注册/传输适配；副作用由所列领域callee负责。 |
| Result / debug | API_CERT_STATUS |
| Minimal verification | 按本函数明确行为选择最小验证；无固定单元/集成数量、覆盖率或形式 Gate。 |


## C02-F49 — `HandleSystemUpgrade(w,r)`

| Field | Current contract |
|---|---|
| Owner | PM13 / System Operations |
| Kind / points | transport / 3 |
| Responsibility | Queue system upgrade. |
| Input | node/options |
| Output | Task |
| Caller / actor | C02-F01 |
| Calls | C25-F03;C02-F02;C02-F03 |
| State / side effect | 只做注册/传输适配；副作用由所列领域callee负责。 |
| Result / debug | API_SYSTEM_UPGRADE |
| Minimal verification | 按本函数明确行为选择最小验证；无固定单元/集成数量、覆盖率或形式 Gate。 |


## C02-F50 — `HandleKernelList(w,r)`

| Field | Current contract |
|---|---|
| Owner | PM13 / System Operations |
| Kind / points | transport / 3 |
| Responsibility | List kernels. |
| Input | node_id |
| Output | Kernel[] |
| Caller / actor | C02-F01;C29-F13 |
| Calls | C25-F04;C02-F03 |
| State / side effect | 只做注册/传输适配；副作用由所列领域callee负责。 |
| Result / debug | API_KERNEL_LIST |
| Minimal verification | 按本函数明确行为选择最小验证；无固定单元/集成数量、覆盖率或形式 Gate。 |


## C02-F51 — `HandleKernelInstall(w,r)`

| Field | Current contract |
|---|---|
| Owner | PM13 / System Operations |
| Kind / points | transport / 3 |
| Responsibility | Install kernel. |
| Input | node/package |
| Output | Task |
| Caller / actor | C02-F01 |
| Calls | C25-F05;C02-F02;C02-F03 |
| State / side effect | 只做注册/传输适配；副作用由所列领域callee负责。 |
| Result / debug | API_KERNEL_INSTALL |
| Minimal verification | 按本函数明确行为选择最小验证；无固定单元/集成数量、覆盖率或形式 Gate。 |


## C02-F52 — `HandleNodeReboot(w,r)`

| Field | Current contract |
|---|---|
| Owner | PM13 / System Operations |
| Kind / points | transport / 3 |
| Responsibility | Reboot node. |
| Input | node_id |
| Output | Task |
| Caller / actor | C02-F01 |
| Calls | C25-F07;C02-F02;C02-F03 |
| State / side effect | 只做注册/传输适配；副作用由所列领域callee负责。 |
| Result / debug | API_NODE_REBOOT |
| Minimal verification | 按本函数明确行为选择最小验证；无固定单元/集成数量、覆盖率或形式 Gate。 |


## C02-F53 — `HandleRunCommand(w,r)`

| Field | Current contract |
|---|---|
| Owner | PM13 / System Operations |
| Kind / points | transport / 3 |
| Responsibility | Run UI command. |
| Input | node/command |
| Output | Task |
| Caller / actor | C02-F01 |
| Calls | C25-F11;C02-F02;C02-F03 |
| State / side effect | 只做注册/传输适配；副作用由所列领域callee负责。 |
| Result / debug | API_COMMAND_RUN |
| Minimal verification | 按本函数明确行为选择最小验证；无固定单元/集成数量、覆盖率或形式 Gate。 |


## C02-F54 — `HandleStartDD(w,r)`

| Field | Current contract |
|---|---|
| Owner | PM14 / DD/Reinstall & Backup/Restore |
| Kind / points | transport / 3 |
| Responsibility | 创建并启动单节点DD任务；参数明确，阶段结果真实。 |
| Input | node/options |
| Output | Task |
| Caller / actor | C02-F01 |
| Calls | C26-F01;C02-F02;C02-F03 |
| State / side effect | 只做注册/传输适配；副作用由所列领域callee负责。 |
| Result / debug | API_DD_START |
| Minimal verification | 按本函数明确行为选择最小验证；无固定单元/集成数量、覆盖率或形式 Gate。 |


## C02-F55 — `HandleExportSubscription(w,r)`

| Field | Current contract |
|---|---|
| Owner | PM15 / Reuse, Static Export & Template Repository |
| Kind / points | transport / 3 |
| Responsibility | Generate static LAN export. |
| Input | selection/format |
| Output | Artifact |
| Caller / actor | C02-F01 |
| Calls | C02-F02;C02-F03;C24-F09 |
| State / side effect | 只做注册/传输适配；副作用由所列领域callee负责。 |
| Result / debug | API_EXPORT_SUBSCRIPTION |
| Minimal verification | 按本函数明确行为选择最小验证；无固定单元/集成数量、覆盖率或形式 Gate。 |


## C02-F56 — `HandleGetTask(w,r)`

| Field | Current contract |
|---|---|
| Owner | PM00 / Controller Platform, Store Core & Task Runtime |
| Kind / points | transport / 3 |
| Responsibility | Return task state. |
| Input | task_id |
| Output | Task |
| Caller / actor | C02-F01 |
| Calls | C02-F03;C06-F10 |
| State / side effect | 只做注册/传输适配；副作用由所列领域callee负责。 |
| Result / debug | API_TASK_GET |
| Minimal verification | 按本函数明确行为选择最小验证；无固定单元/集成数量、覆盖率或形式 Gate。 |


## C02-F57 — `HandleTaskEvents(w,r)`

| Field | Current contract |
|---|---|
| Owner | PM00 / Controller Platform, Store Core & Task Runtime |
| Kind / points | transport / 3 |
| Responsibility | Stream/replay task logs. |
| Input | task_id/after |
| Output | SSE |
| Caller / actor | C02-F01 |
| Calls | C02-F05;C02-F02;C02-F03 |
| State / side effect | 只做注册/传输适配；副作用由所列领域callee负责。 |
| Result / debug | API_TASK_EVENTS |
| Minimal verification | 按本函数明确行为选择最小验证；无固定单元/集成数量、覆盖率或形式 Gate。 |


## C02-F58 — `HandleDashboardSummary(w,r)`

| Field | Current contract |
|---|---|
| Owner | PM09 / Telemetry, Events & Dashboard Read Models |
| Kind / points | transport / 3 |
| Responsibility | Return dashboard aggregate. |
| Input | 无请求 body 或 range 参数 |
| Output | DashboardSummary |
| Caller / actor | C02-F01;C29-F01 |
| Calls | C28-F01;C02-F03 |
| State / side effect | 只做注册/传输适配；副作用由所列领域callee负责。 |
| Result / debug | API_DASHBOARD |
| Minimal verification | 按本函数明确行为选择最小验证；无固定单元/集成数量、覆盖率或形式 Gate。 |


## C02-F59 — `HandleCreateTemplate(w,r)`

| Field | Current contract |
|---|---|
| Owner | PM15 / Reuse, Static Export & Template Repository |
| Kind / points | transport / 3 |
| Responsibility | Create reusable template. |
| Input | type/source |
| Output | Template |
| Caller / actor | C02-F01 |
| Calls | C08-F01;C02-F02;C02-F03 |
| State / side effect | 只做注册/传输适配；副作用由所列领域callee负责。 |
| Result / debug | API_TEMPLATE_CREATE |
| Minimal verification | 按本函数明确行为选择最小验证；无固定单元/集成数量、覆盖率或形式 Gate。 |


## C02-F60 — `HandleUpdateTemplate(w,r)`

| Field | Current contract |
|---|---|
| Owner | PM15 / Reuse, Static Export & Template Repository |
| Kind / points | transport / 3 |
| Responsibility | Update template version. |
| Input | template/content |
| Output | TemplateVersion |
| Caller / actor | C02-F01 |
| Calls | C08-F02;C02-F02;C02-F03 |
| State / side effect | 只做注册/传输适配；副作用由所列领域callee负责。 |
| Result / debug | API_TEMPLATE_UPDATE |
| Minimal verification | 按本函数明确行为选择最小验证；无固定单元/集成数量、覆盖率或形式 Gate。 |


## C02-F61 — `HandleDeleteTemplate(w,r)`

| Field | Current contract |
|---|---|
| Owner | PM15 / Reuse, Static Export & Template Repository |
| Kind / points | transport / 3 |
| Responsibility | Delete template. |
| Input | template_id |
| Output | DeleteReport |
| Caller / actor | C02-F01 |
| Calls | C08-F03;C02-F02;C02-F03 |
| State / side effect | 只做注册/传输适配；副作用由所列领域callee负责。 |
| Result / debug | API_TEMPLATE_DELETE |
| Minimal verification | 按本函数明确行为选择最小验证；无固定单元/集成数量、覆盖率或形式 Gate。 |


## C02-F62 — `HandleInstantiateTemplate(w,r)`

| Field | Current contract |
|---|---|
| Owner | PM15 / Reuse, Static Export & Template Repository |
| Kind / points | transport / 3 |
| Responsibility | Apply template to Draft. |
| Input | template/node |
| Output | NodeDraft |
| Caller / actor | C02-F01 |
| Calls | C08-F04;C02-F02;C02-F03 |
| State / side effect | 只做注册/传输适配；副作用由所列领域callee负责。 |
| Result / debug | API_TEMPLATE_INSTANTIATE |
| Minimal verification | 按本函数明确行为选择最小验证；无固定单元/集成数量、覆盖率或形式 Gate。 |


## C02-F63 — `HandleListTemplates(w,r)`

| Field | Current contract |
|---|---|
| Owner | PM15 / Reuse, Static Export & Template Repository |
| Kind / points | transport / 3 |
| Responsibility | List templates. |
| Input | filter |
| Output | Template[] |
| Caller / actor | C02-F01 |
| Calls | C08-F10;C02-F02;C02-F03 |
| State / side effect | 只做注册/传输适配；副作用由所列领域callee负责。 |
| Result / debug | API_TEMPLATE_LIST |
| Minimal verification | 按本函数明确行为选择最小验证；无固定单元/集成数量、覆盖率或形式 Gate。 |


## C02-F64 — `HandleGetTemplate(w,r)`

| Field | Current contract |
|---|---|
| Owner | PM15 / Reuse, Static Export & Template Repository |
| Kind / points | transport / 3 |
| Responsibility | Get template. |
| Input | template_id |
| Output | Template |
| Caller / actor | C02-F01 |
| Calls | C08-F11;C02-F02;C02-F03 |
| State / side effect | 只做注册/传输适配；副作用由所列领域callee负责。 |
| Result / debug | API_TEMPLATE_GET |
| Minimal verification | 按本函数明确行为选择最小验证；无固定单元/集成数量、覆盖率或形式 Gate。 |


## C02-F65 — `HandleListCloudflareProviders(w,r)`

| Field | Current contract |
|---|---|
| Owner | PM12 / Domain, Cloudflare & Certificate Autonomy |
| Kind / points | transport / 3 |
| Responsibility | List CF providers. |
| Input | none |
| Output | CloudflareProvider[] |
| Caller / actor | C02-F01 |
| Calls | C21-F12;C02-F02;C02-F03 |
| State / side effect | 只做注册/传输适配；副作用由所列领域callee负责。 |
| Result / debug | API_CF_PROVIDER_LIST |
| Minimal verification | 按本函数明确行为选择最小验证；无固定单元/集成数量、覆盖率或形式 Gate。 |


## C02-F66 — `HandleCreateCloudflareProvider(w,r)`

| Field | Current contract |
|---|---|
| Owner | PM12 / Domain, Cloudflare & Certificate Autonomy |
| Kind / points | transport / 3 |
| Responsibility | Create CF provider. |
| Input | CreateProviderRequest |
| Output | CloudflareProvider |
| Caller / actor | C02-F01 |
| Calls | C21-F01;C02-F02;C02-F03 |
| State / side effect | 只做注册/传输适配；副作用由所列领域callee负责。 |
| Result / debug | API_CF_PROVIDER_CREATE |
| Minimal verification | 按本函数明确行为选择最小验证；无固定单元/集成数量、覆盖率或形式 Gate。 |


## C02-F67 — `HandleListHostnames(w,r)`

| Field | Current contract |
|---|---|
| Owner | PM12 / Domain, Cloudflare & Certificate Autonomy |
| Kind / points | transport / 3 |
| Responsibility | List hostnames. |
| Input | filter |
| Output | Hostname[] |
| Caller / actor | C02-F01 |
| Calls | C21-F13;C02-F02;C02-F03 |
| State / side effect | 只做注册/传输适配；副作用由所列领域callee负责。 |
| Result / debug | API_HOSTNAME_LIST |
| Minimal verification | 按本函数明确行为选择最小验证；无固定单元/集成数量、覆盖率或形式 Gate。 |


## C02-F68 — `HandleCreateHostname(w,r)`

| Field | Current contract |
|---|---|
| Owner | PM12 / Domain, Cloudflare & Certificate Autonomy |
| Kind / points | transport / 3 |
| Responsibility | Create hostname. |
| Input | CreateHostnameRequest |
| Output | Hostname |
| Caller / actor | C02-F01 |
| Calls | C21-F02;C02-F02;C02-F03 |
| State / side effect | 只做注册/传输适配；副作用由所列领域callee负责。 |
| Result / debug | API_HOSTNAME_CREATE |
| Minimal verification | 按本函数明确行为选择最小验证；无固定单元/集成数量、覆盖率或形式 Gate。 |


## C02-F69 — `HandleListCertificateProfiles(w,r)`

| Field | Current contract |
|---|---|
| Owner | PM12 / Domain, Cloudflare & Certificate Autonomy |
| Kind / points | transport / 3 |
| Responsibility | List certificate profiles. |
| Input | filter |
| Output | CertificateProfile[] |
| Caller / actor | C02-F01 |
| Calls | C21-F14;C02-F02;C02-F03 |
| State / side effect | 只做注册/传输适配；副作用由所列领域callee负责。 |
| Result / debug | API_CERT_PROFILE_LIST |
| Minimal verification | 按本函数明确行为选择最小验证；无固定单元/集成数量、覆盖率或形式 Gate。 |


## C02-F70 — `HandleCreateCertificateProfile(w,r)`

| Field | Current contract |
|---|---|
| Owner | PM12 / Domain, Cloudflare & Certificate Autonomy |
| Kind / points | transport / 3 |
| Responsibility | Create certificate profile. |
| Input | CreateCertificateProfileRequest |
| Output | CertificateProfile |
| Caller / actor | C02-F01 |
| Calls | C21-F05;C02-F02;C02-F03 |
| State / side effect | 只做注册/传输适配；副作用由所列领域callee负责。 |
| Result / debug | API_CERT_PROFILE_CREATE |
| Minimal verification | 按本函数明确行为选择最小验证；无固定单元/集成数量、覆盖率或形式 Gate。 |


## C02-F71 — `HandleListCredentials(w,r)`

| Field | Current contract |
|---|---|
| Owner | PM02 / Node Inventory, Credentials & Repositories |
| Kind / points | transport / 3 |
| Responsibility | List masked credentials. |
| Input | none |
| Output | SSHCredentialView[] |
| Caller / actor | C02-F01 |
| Calls | C04-F09;C02-F03 |
| State / side effect | 只做注册/传输适配；副作用由所列领域callee负责。 |
| Result / debug | API_CREDENTIAL_LIST；CredentialView包含id/name/type/updated_at，不回传秘密。 |
| Minimal verification | 按本函数明确行为选择最小验证；无固定单元/集成数量、覆盖率或形式 Gate。 |


## C02-F72 — `HandleCreateCredential(w,r)`

| Field | Current contract |
|---|---|
| Owner | PM02 / Node Inventory, Credentials & Repositories |
| Kind / points | transport / 3 |
| Responsibility | Create credential. |
| Input | CreateCredentialRequest |
| Output | CredentialView |
| Caller / actor | C02-F01 |
| Calls | C04-F01;C02-F02;C02-F03 |
| State / side effect | 只做注册/传输适配；副作用由所列领域callee负责。 |
| Result / debug | API_CREDENTIAL_CREATE；CredentialView包含id/name/type/updated_at，不回传秘密。 |
| Minimal verification | 按本函数明确行为选择最小验证；无固定单元/集成数量、覆盖率或形式 Gate。 |


## C02-F73 — `HandleGetCredential(w,r)`

| Field | Current contract |
|---|---|
| Owner | PM02 / Node Inventory, Credentials & Repositories |
| Kind / points | transport / 3 |
| Responsibility | Get masked credential. |
| Input | credential_id |
| Output | SSHCredentialView |
| Caller / actor | C02-F01 |
| Calls | C04-F08;C02-F03 |
| State / side effect | 只做注册/传输适配；副作用由所列领域callee负责。 |
| Result / debug | API_CREDENTIAL_GET；CredentialView包含id/name/type/updated_at，不回传秘密。 |
| Minimal verification | 按本函数明确行为选择最小验证；无固定单元/集成数量、覆盖率或形式 Gate。 |


## C02-F74 — `HandleUpdateCredential(w,r)`

| Field | Current contract |
|---|---|
| Owner | PM02 / Node Inventory, Credentials & Repositories |
| Kind / points | transport / 3 |
| Responsibility | Update credential. |
| Input | path credential_id + optional name/type/username/secret patch |
| Output | CredentialView |
| Caller / actor | C02-F01 |
| Calls | C04-F02;C02-F02;C02-F03 |
| State / side effect | 只做注册/传输适配；副作用由所列领域callee负责。 |
| Result / debug | API_CREDENTIAL_UPDATE；CredentialView包含id/name/type/updated_at，不回传秘密。 |
| Minimal verification | 按本函数明确行为选择最小验证；无固定单元/集成数量、覆盖率或形式 Gate。 |


## C02-F75 — `HandleDeleteCredential(w,r)`

| Field | Current contract |
|---|---|
| Owner | PM02 / Node Inventory, Credentials & Repositories |
| Kind / points | transport / 3 |
| Responsibility | Delete credential. |
| Input | credential_id |
| Output | DeleteReport |
| Caller / actor | C02-F01 |
| Calls | C04-F03;C02-F03 |
| State / side effect | 只做注册/传输适配；副作用由所列领域callee负责。 |
| Result / debug | API_CREDENTIAL_DELETE |
| Minimal verification | 按本函数明确行为选择最小验证；无固定单元/集成数量、覆盖率或形式 Gate。 |


## C02-F76 — `HandleListTasks(w,r)`

| Field | Current contract |
|---|---|
| Owner | PM00 / Controller Platform, Store Core & Task Runtime |
| Kind / points | transport / 3 |
| Responsibility | 读取正整数limit，返回最近任务的九字段wire；不增加filter或解释opaque payload。 |
| Input | positive limit query |
| Output | []Task |
| Caller / actor | C02-F01; C29-F17 |
| Calls | C02-F03; C28-F04 |
| State / side effect | 仅操作本Function明确职责对应的领域状态或注入依赖；路径ownership见active_module_map。 |
| Result / debug | API_TASK_LIST |
| Minimal verification | 按本函数明确行为选择最小验证；无固定单元/集成数量、覆盖率或形式 Gate。 |


## C03-F01 — `CreateNode(input)`

| Field | Current contract |
|---|---|
| Owner | PM02 / Node Inventory, Credentials & Repositories |
| Kind / points | service / 3 |
| Responsibility | 创建节点记录，不自动部署。 |
| Input | alias/host/port/credential |
| Output | Node |
| Caller / actor | C02-F09 |
| Calls | C01-F06 |
| State / side effect | 仅操作本Function明确职责对应的领域状态或注入依赖；路径ownership见active_module_map。 |
| Result / debug | NODE_CREATED |
| Minimal verification | 按本函数明确行为选择最小验证；无固定单元/集成数量、覆盖率或形式 Gate。 |


## C03-F02 — `UpdateNode(nodeID, patch)`

| Field | Current contract |
|---|---|
| Owner | PM02 / Node Inventory, Credentials & Repositories |
| Kind / points | service / 3 |
| Responsibility | 仅更新 patch 中显式提供的 Alias、Host、SSHPort、CredentialID；NodeUsageMode 归独立 TrafficPolicy，不属于 Node patch。 |
| Input | 节点字段 patch |
| Output | Node |
| Caller / actor | C02-F11 |
| Calls | C01-F07;C01-F08;C05-F03 |
| State / side effect | 仅操作本Function明确职责对应的领域状态或注入依赖；路径ownership见active_module_map。 |
| Result / debug | 连接字段变更后清空连接缓存 |
| Minimal verification | 按本函数明确行为选择最小验证；无固定单元/集成数量、覆盖率或形式 Gate。 |


## C03-F03 — `DeleteNode(nodeID)`

| Field | Current contract |
|---|---|
| Owner | PM02 / Node Inventory, Credentials & Repositories |
| Kind / points | service / 3 |
| Responsibility | 删除中心记录；默认不卸载远端。 |
| Input | node_id |
| Output | DeleteReport |
| Caller / actor | C02-F12 |
| Calls | C01-F09 |
| State / side effect | 仅操作本Function明确职责对应的领域状态或注入依赖；路径ownership见active_module_map。 |
| Result / debug | 有关联 Draft/Revision 时要求 UI 明确选择级联 |
| Minimal verification | 按本函数明确行为选择最小验证；无固定单元/集成数量、覆盖率或形式 Gate。 |


## C03-F04 — `GetNode(nodeID)`

| Field | Current contract |
|---|---|
| Owner | PM02 / Node Inventory, Credentials & Repositories |
| Kind / points | service / 3 |
| Responsibility | 聚合中心配置、实际运行配置、证书及用量摘要。 |
| Input | node_id |
| Output | NodeDetail |
| Caller / actor | C02-F10 |
| Calls | C01-F07;C01-F36 |
| State / side effect | 仅操作本Function明确职责对应的领域状态或注入依赖；路径ownership见active_module_map。 |
| Result / debug | 不实时 SSH |
| Minimal verification | 按本函数明确行为选择最小验证；无固定单元/集成数量、覆盖率或形式 Gate。 |


## C03-F05 — `ListNodes(filter)`

| Field | Current contract |
|---|---|
| Owner | PM02 / Node Inventory, Credentials & Repositories |
| Kind / points | service / 3 |
| Responsibility | Dashboard/Nodes 列表。 |
| Input | context.Context、当前空 NodeFilter；filter/sort 扩展尚未实现 |
| Output | []NodeSummary |
| Caller / actor | C02-F08;C28-F02 |
| Calls | C01-F10 |
| State / side effect | 仅操作本Function明确职责对应的领域状态或注入依赖；路径ownership见active_module_map。 |
| Result / debug | 当前只投影七字段持久 Node 元数据并保持 repository ID 顺序；最近 Snapshot 状态展示是尚未接入的规划，不把缺少观测伪造成 online/ready。 |
| Minimal verification | 按本函数明确行为选择最小验证；无固定单元/集成数量、覆盖率或形式 Gate。 |


## C03-F06 — `TestNodeSSH(nodeID)`

| Field | Current contract |
|---|---|
| Owner | PM02 / Node Inventory, Credentials & Repositories |
| Kind / points | service / 3 |
| Responsibility | 执行 `true`、读取 uname/os-release。 |
| Input | node_id |
| Output | SSHTestResult |
| Caller / actor | C02-F13 |
| Calls | C05-F04 |
| State / side effect | 仅操作本Function明确职责对应的领域状态或注入依赖；路径ownership见active_module_map。 |
| Result / debug | 显示 DNS、TCP、认证、命令阶段 |
| Minimal verification | 按本函数明确行为选择最小验证；无固定单元/集成数量、覆盖率或形式 Gate。 |


## C03-F07 — `ProbeNodeNow(nodeID)`

| Field | Current contract |
|---|---|
| Owner | PM02 / Node Inventory, Credentials & Repositories |
| Kind / points | service / 3 |
| Responsibility | 创建一次即时探测任务。 |
| Input | node_id |
| Output | Task |
| Caller / actor | C02-F14 |
| Calls | C06-F01 |
| State / side effect | 仅操作本Function明确职责对应的领域状态或注入依赖；路径ownership见active_module_map。 |
| Result / debug | 不修改配置 |
| Minimal verification | 按本函数明确行为选择最小验证；无固定单元/集成数量、覆盖率或形式 Gate。 |


## C03-F08 — `RefreshNodeSnapshot(nodeID)`

| Field | Current contract |
|---|---|
| Owner | PM02 / Node Inventory, Credentials & Repositories |
| Kind / points | service / 3 |
| Responsibility | 调用 xnode snapshot 并持久化。 |
| Input | node_id |
| Output | NodeSnapshot |
| Caller / actor | HTTP Node API / Dashboard service |
| Calls | C05-F04;C22-F03;C22-F04 |
| State / side effect | 仅操作本Function明确职责对应的领域状态或注入依赖；路径ownership见active_module_map。 |
| Result / debug | NODE_SNAPSHOT_UPDATED |
| Minimal verification | 按本函数明确行为选择最小验证；无固定单元/集成数量、覆盖率或形式 Gate。 |


## C03-F09 — `CloneNodeRecord(sourceID, overrides)`

| Field | Current contract |
|---|---|
| Owner | PM02 / Node Inventory, Credentials & Repositories |
| Kind / points | service / 3 |
| Responsibility | 只复制节点元数据和默认策略。 |
| Input | 源节点、IP/凭据/别名替换 |
| Output | Node |
| Caller / actor | C02-F16 |
| Calls | C01-F07;C01-F06 |
| State / side effect | 仅操作本Function明确职责对应的领域状态或注入依赖；路径ownership见active_module_map。 |
| Result / debug | 配置复制由 Template/Draft 模块完成 |
| Minimal verification | 按本函数明确行为选择最小验证；无固定单元/集成数量、覆盖率或形式 Gate。 |


## C03-F10 — `SetNodeTrafficPolicy(nodeID, policy)`

| Field | Current contract |
|---|---|
| Owner | PM02 / Node Inventory, Credentials & Repositories |
| Kind / points | service / 3 |
| Responsibility | 保存并应用独立节点A策略，不修改Draft。 |
| Input | mode/quota/reset |
| Output | Node |
| Caller / actor | HTTP Node API / Dashboard service |
| Calls | C23-F01 |
| State / side effect | 仅操作本Function明确职责对应的领域状态或注入依赖；路径ownership见active_module_map。 |
| Result / debug | 不直接修改远端 |
| Minimal verification | 按本函数明确行为选择最小验证；无固定单元/集成数量、覆盖率或形式 Gate。 |


## C04-F01 — `CreateCredential(input)`

| Field | Current contract |
|---|---|
| Owner | PM02 / Node Inventory, Credentials & Repositories |
| Kind / points | service / 3 |
| Responsibility | 保存密码或私钥。 |
| Input | name/type/username/secret |
| Output | CredentialView |
| Caller / actor | C02-F72 |
| Calls | C04-F06;C01-F57;C04-F05 |
| State / side effect | 仅操作本Function明确职责对应的领域状态或注入依赖；路径ownership见active_module_map。 |
| Result / debug | service generates opaque ID; UI receives existing masked view；CredentialView包含id/name/type/updated_at，不回传秘密。 |
| Minimal verification | 按本函数明确行为选择最小验证；无固定单元/集成数量、覆盖率或形式 Gate。 |


## C04-F02 — `UpdateCredential(id, patch)`

| Field | Current contract |
|---|---|
| Owner | PM02 / Node Inventory, Credentials & Repositories |
| Kind / points | service / 3 |
| Responsibility | 更新凭据。 |
| Input | credential patch |
| Output | CredentialView |
| Caller / actor | C02-F74 |
| Calls | C04-F06;C01-F58;C01-F59;C04-F05 |
| State / side effect | 仅操作本Function明确职责对应的领域状态或注入依赖；路径ownership见active_module_map。 |
| Result / debug | 保存后返回唯一安全投影；SSH Pool 失效等待 C00-F08/C05-F03 与 credential event-source 集成；CredentialView包含id/name/type/updated_at，不回传秘密。 |
| Minimal verification | 按本函数明确行为选择最小验证；无固定单元/集成数量、覆盖率或形式 Gate。 |


## C04-F03 — `DeleteCredential(id)`

| Field | Current contract |
|---|---|
| Owner | PM02 / Node Inventory, Credentials & Repositories |
| Kind / points | service / 3 |
| Responsibility | 无节点引用时删除。 |
| Input | credential_id |
| Output | DeleteReport |
| Caller / actor | C02-F75 |
| Calls | C01-F61 |
| State / side effect | 仅操作本Function明确职责对应的领域状态或注入依赖；路径ownership见active_module_map。 |
| Result / debug | 被引用返回 CREDENTIAL_IN_USE |
| Minimal verification | 按本函数明确行为选择最小验证；无固定单元/集成数量、覆盖率或形式 Gate。 |


## C04-F04 — `ResolveAuth(id)`

| Field | Current contract |
|---|---|
| Owner | PM02 / Node Inventory, Credentials & Repositories |
| Kind / points | service / 3 |
| Responsibility | 读取并解码认证材料；SSH signer由PM03构造。 |
| Input | credential_id |
| Output | SSHAuth |
| Caller / actor | C05-F02 |
| Calls | C04-F07;C01-F58 |
| State / side effect | 仅操作本Function明确职责对应的领域状态或注入依赖；路径ownership见active_module_map。 |
| Result / debug | 不写日志明文 |
| Minimal verification | 按本函数明确行为选择最小验证；无固定单元/集成数量、覆盖率或形式 Gate。 |


## C04-F05 — `MaskCredential(entity)`

| Field | Current contract |
|---|---|
| Owner | PM02 / Node Inventory, Credentials & Repositories |
| Kind / points | service / 3 |
| Responsibility | 隐藏密码和私钥内容。 |
| Input | Credential |
| Output | CredentialView |
| Caller / actor | C04-F01;C04-F02;C04-F08;C04-F09 |
| Calls | — |
| State / side effect | 仅操作本Function明确职责对应的领域状态或注入依赖；路径ownership见active_module_map。 |
| Result / debug | CredentialView 目标包含 id/name/type/updated_at，不回传秘密；当前 view.go 仍缺 id，不能以三字段实现替代目标。 |
| Minimal verification | 按本函数明确行为选择最小验证；无固定单元/集成数量、覆盖率或形式 Gate。 |


## C04-F06 — `SecretCodec.Encode(plain)`

| Field | Current contract |
|---|---|
| Owner | PM02 / Node Inventory, Credentials & Repositories |
| Kind / points | service / 3 |
| Responsibility | 编码持久化 secret。 |
| Input | []byte |
| Output | []byte |
| Caller / actor | C04-F01;C04-F02 |
| Calls | — |
| State / side effect | 仅操作本Function明确职责对应的领域状态或注入依赖；路径ownership见active_module_map。 |
| Result / debug | SECRET_ENCODE |
| Minimal verification | 按本函数明确行为选择最小验证；无固定单元/集成数量、覆盖率或形式 Gate。 |


## C04-F07 — `SecretCodec.Decode(stored)`

| Field | Current contract |
|---|---|
| Owner | PM02 / Node Inventory, Credentials & Repositories |
| Kind / points | service / 3 |
| Responsibility | 解码认证材料。 |
| Input | []byte |
| Output | []byte |
| Caller / actor | C04-F04 |
| Calls | — |
| State / side effect | 仅操作本Function明确职责对应的领域状态或注入依赖；路径ownership见active_module_map。 |
| Result / debug | SECRET_DECODE |
| Minimal verification | 按本函数明确行为选择最小验证；无固定单元/集成数量、覆盖率或形式 Gate。 |


## C04-F08 — `GetCredential(id)`

| Field | Current contract |
|---|---|
| Owner | PM02 / Node Inventory, Credentials & Repositories |
| Kind / points | service / 3 |
| Responsibility | Read and mask one credential. |
| Input | credential_id |
| Output | SSHCredentialView |
| Caller / actor | C02-F73 |
| Calls | C01-F58;C04-F05 |
| State / side effect | 仅操作本Function明确职责对应的领域状态或注入依赖；路径ownership见active_module_map。 |
| Result / debug | CREDENTIAL_GET；CredentialView包含id/name/type/updated_at，不回传秘密。 |
| Minimal verification | 按本函数明确行为选择最小验证；无固定单元/集成数量、覆盖率或形式 Gate。 |


## C04-F09 — `ListCredentials()`

| Field | Current contract |
|---|---|
| Owner | PM02 / Node Inventory, Credentials & Repositories |
| Kind / points | service / 3 |
| Responsibility | List masked credentials. |
| Input | none |
| Output | []SSHCredentialView |
| Caller / actor | C02-F71 |
| Calls | C01-F60;C04-F05 |
| State / side effect | 仅操作本Function明确职责对应的领域状态或注入依赖；路径ownership见active_module_map。 |
| Result / debug | CREDENTIAL_LIST；CredentialView包含id/name/type/updated_at，不回传秘密。 |
| Minimal verification | 按本函数明确行为选择最小验证；无固定单元/集成数量、覆盖率或形式 Gate。 |


## C05-F01 — `Dial(ctx, endpoint, auth)`

| Field | Current contract |
|---|---|
| Owner | PM03 / SSH Transport & Node Bootstrap |
| Kind / points | service / 3 |
| Responsibility | 首次连接自动记录SSH host key；后续变化由UI明确确认后才继续；按已记录信任建立连接，不启动keepalive。 |
| Input | host/port/auth/timeout |
| Output | SSHConnection |
| Caller / actor | C05-F02 |
| Calls | — |
| State / side effect | 仅操作本Function明确职责对应的领域状态或注入依赖；路径ownership见active_module_map。 |
| Result / debug | 分阶段错误 SSH_DNS/SSH_CONNECT/SSH_AUTH |
| Minimal verification | 按本函数明确行为选择最小验证；无固定单元/集成数量、覆盖率或形式 Gate。 |


## C05-F02 — `GetConnection(nodeID)`

| Field | Current contract |
|---|---|
| Owner | PM03 / SSH Transport & Node Bootstrap |
| Kind / points | service / 3 |
| Responsibility | 复用健康连接或重连。 |
| Input | node_id |
| Output | SSHConnection |
| Caller / actor | C05-F04;C05-F05;C05-F06;C05-F07;C05-F08;C05-F09;C05-F10 |
| Calls | C01-F07;C04-F04;C05-F01 |
| State / side effect | 仅操作本Function明确职责对应的领域状态或注入依赖；路径ownership见active_module_map。 |
| Result / debug | connect_count只计成功纳入pool的新authenticated connection；cache hit/failed attempt不计且不持久化 |
| Minimal verification | 按本函数明确行为选择最小验证；无固定单元/集成数量、覆盖率或形式 Gate。 |


## C05-F03 — `CloseConnection(nodeID)`

| Field | Current contract |
|---|---|
| Owner | PM03 / SSH Transport & Node Bootstrap |
| Kind / points | service / 3 |
| Responsibility | 关闭缓存连接。 |
| Input | node_id |
| Output | error |
| Caller / actor | C00-F08;C03-F02 |
| Calls | — |
| State / side effect | 仅操作本Function明确职责对应的领域状态或注入依赖；路径ownership见active_module_map。 |
| Result / debug | 凭据/IP 变化时调用 |
| Minimal verification | 按本函数明确行为选择最小验证；无固定单元/集成数量、覆盖率或形式 Gate。 |


## C05-F04 — `Run(ctx, nodeID, command, stdin)`

| Field | Current contract |
|---|---|
| Owner | PM03 / SSH Transport & Node Bootstrap |
| Kind / points | service / 3 |
| Responsibility | 非交互执行，捕获 stdout/stderr/exit code。 |
| Input | 命令、stdin |
| Output | CommandResult |
| Caller / actor | C03-F06;C03-F08;C07-F02;C07-F03;C07-F08;C18-F07;C18-F08;C21-F09;C22-F02;C25-F01;C25-F04;C27-F03 |
| Calls | C05-F02 |
| State / side effect | 仅操作本Function明确职责对应的领域状态或注入依赖；路径ownership见active_module_map。 |
| Result / debug | 记录 command_name，不记录 secret 参数 |
| Minimal verification | 按本函数明确行为选择最小验证；无固定单元/集成数量、覆盖率或形式 Gate。 |


## C05-F05 — `RunStream(ctx, nodeID, command, sink)`

| Field | Current contract |
|---|---|
| Owner | PM03 / SSH Transport & Node Bootstrap |
| Kind / points | service / 4 |
| Responsibility | 实时流式输出。 |
| Input | 命令、日志 sink |
| Output | CommandResult |
| Caller / actor | C07-F04;C07-F05;C07-F06;C07-F07;C18-F04;C19-F03;C21-F03;C21-F04;C21-F06;C21-F07;C21-F08;C22-F02;C23-F01;C23-F06;C23-F12;C25-F02;C25-F03;C25-F05;C25-F06;C25-F07;C25-F08;C25-F09;C25-F10;C25-F11;C26-F03;C26-F04;C27-F04 |
| Calls | C05-F02 |
| State / side effect | 仅操作本Function明确职责对应的领域状态或注入依赖；路径ownership见active_module_map。 |
| Result / debug | Task 页面实时显示 |
| Minimal verification | 按本函数明确行为选择最小验证；无固定单元/集成数量、覆盖率或形式 Gate。 |


## C05-F06 — `Upload(ctx, nodeID, local, remote)`

| Field | Current contract |
|---|---|
| Owner | PM03 / SSH Transport & Node Bootstrap |
| Kind / points | service / 3 |
| Responsibility | SFTP 上传。 |
| Input | 文件路径 |
| Output | TransferResult |
| Caller / actor | C19-F02;C21-F06;C27-F04 |
| Calls | C05-F02 |
| State / side effect | 仅操作本Function明确职责对应的领域状态或注入依赖；路径ownership见active_module_map。 |
| Result / debug | 显示 bytes 和速度 |
| Minimal verification | 按本函数明确行为选择最小验证；无固定单元/集成数量、覆盖率或形式 Gate。 |


## C05-F07 — `Download(ctx, nodeID, remote, local)`

| Field | Current contract |
|---|---|
| Owner | PM03 / SSH Transport & Node Bootstrap |
| Kind / points | service / 3 |
| Responsibility | SFTP 下载。 |
| Input | 文件路径 |
| Output | TransferResult |
| Caller / actor | C27-F03 |
| Calls | C05-F02 |
| State / side effect | 仅操作本Function明确职责对应的领域状态或注入依赖；路径ownership见active_module_map。 |
| Result / debug | 支持状态/备份文件 |
| Minimal verification | 按本函数明确行为选择最小验证；无固定单元/集成数量、覆盖率或形式 Gate。 |


## C05-F08 — `WriteRemoteAtomic(nodeID, path, data, mode)`

| Field | Current contract |
|---|---|
| Owner | PM03 / SSH Transport & Node Bootstrap |
| Kind / points | service / 3 |
| Responsibility | 写临时文件后 rename。 |
| Input | 远端文件内容 |
| Output | error |
| Caller / actor | Controller services and task handlers |
| Calls | C05-F02 |
| State / side effect | 仅操作本Function明确职责对应的领域状态或注入依赖；路径ownership见active_module_map。 |
| Result / debug | 仅用于 bootstrap 小文件；配置部署走 bundle |
| Minimal verification | 按本函数明确行为选择最小验证；无固定单元/集成数量、覆盖率或形式 Gate。 |


## C05-F09 — `RemoteStat(nodeID, path)`

| Field | Current contract |
|---|---|
| Owner | PM03 / SSH Transport & Node Bootstrap |
| Kind / points | service / 3 |
| Responsibility | 判断文件/版本存在。 |
| Input | 路径 |
| Output | FileInfo |
| Caller / actor | Controller services and task handlers |
| Calls | C05-F02 |
| State / side effect | 仅操作本Function明确职责对应的领域状态或注入依赖；路径ownership见active_module_map。 |
| Result / debug | 不存在不算 SSH 失败 |
| Minimal verification | 按本函数明确行为选择最小验证；无固定单元/集成数量、覆盖率或形式 Gate。 |


## C05-F10 — `Ping(nodeID)`

| Field | Current contract |
|---|---|
| Owner | PM03 / SSH Transport & Node Bootstrap |
| Kind / points | service / 3 |
| Responsibility | 执行轻量命令测控制面延迟。 |
| Input | node_id |
| Output | latency |
| Caller / actor | C25-F07;C26-F05 |
| Calls | C05-F02 |
| State / side effect | 仅操作本Function明确职责对应的领域状态或注入依赖；路径ownership见active_module_map。 |
| Result / debug | 与网络代理测速区分 |
| Minimal verification | 按本函数明确行为选择最小验证；无固定单元/集成数量、覆盖率或形式 Gate。 |


## C06-F01 — `CreateTask(kind, nodeID, payload)`

| Field | Current contract |
|---|---|
| Owner | PM00 / Controller Platform, Store Core & Task Runtime |
| Kind / points | service / 3 |
| Responsibility | 持久化 queued 任务。 |
| Input | 任务类型/节点/payload |
| Output | Task |
| Caller / actor | C03-F07;C06-F08;C07-F09;C21-F07;C22-F08;C26-F01 |
| Calls | C01-F27;C06-F03 |
| State / side effect | 仅操作本Function明确职责对应的领域状态或注入依赖；路径ownership见active_module_map。 |
| Result / debug | 持久queued后交进程runner调度并返回task_id；浏览器断开不取消。 |
| Minimal verification | 按本函数明确行为选择最小验证；无固定单元/集成数量、覆盖率或形式 Gate。 |


## C06-F02 — `RegisterHandler(kind, handler)`

| Field | Current contract |
|---|---|
| Owner | PM00 / Controller Platform, Store Core & Task Runtime |
| Kind / points | service / 3 |
| Responsibility | 启动时注册任务处理器。 |
| Input | kind/handler |
| Output | error |
| Caller / actor | C00-F05 |
| Calls | — |
| State / side effect | 仅操作本Function明确职责对应的领域状态或注入依赖；路径ownership见active_module_map。 |
| Result / debug | 成功返回 nil；重复 kind 返回 controller.task_handler_already_registered 并保留原 handler；启动 caller 须传播注册失败，不能当作启动成功。 |
| Minimal verification | 按本函数明确行为选择最小验证；无固定单元/集成数量、覆盖率或形式 Gate。 |


## C06-F03 — `RunTask(ctx, taskID)`

| Field | Current contract |
|---|---|
| Owner | PM00 / Controller Platform, Store Core & Task Runtime |
| Kind / points | service / 3 |
| Responsibility | 按 Handler 执行并管理状态。 |
| Input | task_id |
| Output | Task |
| Caller / actor | C06-F01 |
| Calls | C01-F28;C01-F29 |
| State / side effect | 仅操作本Function明确职责对应的领域状态或注入依赖；路径ownership见active_module_map。 |
| Result / debug | 持久状态 queued/running/success/failed；HTTP adapter 将 success 映射为 succeeded。启动识别中断任务不自动重放副作用，结果未知先核对。 |
| Minimal verification | 按本函数明确行为选择最小验证；无固定单元/集成数量、覆盖率或形式 Gate。 |


## C06-F04 — `SetPhase(taskID, phase, progress)`

| Field | Current contract |
|---|---|
| Owner | PM00 / Controller Platform, Store Core & Task Runtime |
| Kind / points | service / 3 |
| Responsibility | 更新 UI 进度。 |
| Input | 阶段/百分比 |
| Output | error |
| Caller / actor | C26-F04;C26-F08 |
| Calls | C01-F29 |
| State / side effect | 仅操作本Function明确职责对应的领域状态或注入依赖；路径ownership见active_module_map。 |
| Result / debug | phase 使用稳定枚举 |
| Minimal verification | 按本函数明确行为选择最小验证；无固定单元/集成数量、覆盖率或形式 Gate。 |


## C06-F05 — `AppendLog(taskID, stream, message)`

| Field | Current contract |
|---|---|
| Owner | PM00 / Controller Platform, Store Core & Task Runtime |
| Kind / points | service / 3 |
| Responsibility | 追加日志并广播。 |
| Input | stdout/stderr/system |
| Output | sequence |
| Caller / actor | Controller services / background task runner |
| Calls | C01-F30 |
| State / side effect | 仅操作本Function明确职责对应的领域状态或注入依赖；路径ownership见active_module_map。 |
| Result / debug | 单条限制大小，超长分片 |
| Minimal verification | 按本函数明确行为选择最小验证；无固定单元/集成数量、覆盖率或形式 Gate。 |


## C06-F06 — `AttachArtifact(taskID, file)`

| Field | Current contract |
|---|---|
| Owner | PM00 / Controller Platform, Store Core & Task Runtime |
| Kind / points | service / 3 |
| Responsibility | 登记可下载产物。 |
| Input | 文件 |
| Output | Artifact |
| Caller / actor | Controller services / background task runner |
| Calls | C01-F32 |
| State / side effect | 仅操作本Function明确职责对应的领域状态或注入依赖；路径ownership见active_module_map。 |
| Result / debug | 编译 JSON、备份、日志 |
| Minimal verification | 按本函数明确行为选择最小验证；无固定单元/集成数量、覆盖率或形式 Gate。 |


## C06-F07 — `CancelTask(taskID)`

| Field | Current contract |
|---|---|
| Owner | PM00 / Controller Platform, Store Core & Task Runtime |
| Kind / points | service / 3 |
| Responsibility | 取消可取消阶段。 |
| Input | task_id |
| Output | CancelResult |
| Caller / actor | C02-F01 |
| Calls | C01-F28;C01-F29 |
| State / side effect | 仅操作本Function明确职责对应的领域状态或注入依赖；路径ownership见active_module_map。 |
| Result / debug | DD 启动后不保证可取消 |
| Minimal verification | 按本函数明确行为选择最小验证；无固定单元/集成数量、覆盖率或形式 Gate。 |


## C06-F08 — `RetryTask(taskID)`

| Field | Current contract |
|---|---|
| Owner | PM00 / Controller Platform, Store Core & Task Runtime |
| Kind / points | service / 3 |
| Responsibility | 复制 payload 创建新任务。 |
| Input | 失败任务 |
| Output | new Task |
| Caller / actor | C02-F01 |
| Calls | C01-F28;C06-F01 |
| State / side effect | 仅操作本Function明确职责对应的领域状态或注入依赖；路径ownership见active_module_map。 |
| Result / debug | 原任务保留 |
| Minimal verification | 按本函数明确行为选择最小验证；无固定单元/集成数量、覆盖率或形式 Gate。 |


## C06-F09 — `ListTasks(filter)`

| Field | Current contract |
|---|---|
| Owner | PM00 / Controller Platform, Store Core & Task Runtime |
| Kind / points | service / 3 |
| Responsibility | 任务页查询。 |
| Input | node/kind/status |
| Output | []Task |
| Caller / actor | C02-F01;C28-F04 |
| Calls | C01-F34 |
| State / side effect | 仅操作本Function明确职责对应的领域状态或注入依赖；路径ownership见active_module_map。 |
| Result / debug | 默认倒序 |
| Minimal verification | 按本函数明确行为选择最小验证；无固定单元/集成数量、覆盖率或形式 Gate。 |


## C06-F10 — `GetTask(taskID)`

| Field | Current contract |
|---|---|
| Owner | PM00 / Controller Platform, Store Core & Task Runtime |
| Kind / points | service / 3 |
| Responsibility | Read task through TaskService. |
| Input | task_id |
| Output | Task |
| Caller / actor | C02-F56;C20-F13 |
| Calls | C01-F28 |
| State / side effect | 仅操作本Function明确职责对应的领域状态或注入依赖；路径ownership见active_module_map。 |
| Result / debug | TASK_GET |
| Minimal verification | 按本函数明确行为选择最小验证；无固定单元/集成数量、覆盖率或形式 Gate。 |


## C07-F01 — `BuildBootstrapPlan(nodeID, options)`

| Field | Current contract |
|---|---|
| Owner | PM03 / SSH Transport & Node Bootstrap |
| Kind / points | pure_or_adapter / 2 |
| Responsibility | 生成安装步骤。 |
| Input | 节点、Xray 版本、Agent 版本 |
| Output | BootstrapPlan |
| Caller / actor | C07-F09 |
| Calls | — |
| State / side effect | 仅操作本Function明确职责对应的领域状态或注入依赖；路径ownership见active_module_map。 |
| Result / debug | 计划可在 UI 预览 |
| Minimal verification | 按本函数明确行为选择最小验证；无固定单元/集成数量、覆盖率或形式 Gate。 |


## C07-F02 — `ProbeBootstrapEnvironment(nodeID)`

| Field | Current contract |
|---|---|
| Owner | PM03 / SSH Transport & Node Bootstrap |
| Kind / points | service / 3 |
| Responsibility | 读取 OS、arch、systemd、磁盘、内存、端口。 |
| Input | node_id |
| Output | EnvironmentReport |
| Caller / actor | C07-F09 |
| Calls | C05-F04 |
| State / side effect | 仅操作本Function明确职责对应的领域状态或注入依赖；路径ownership见active_module_map。 |
| Result / debug | 只阻止明确不支持 OS/arch |
| Minimal verification | 按本函数明确行为选择最小验证；无固定单元/集成数量、覆盖率或形式 Gate。 |


## C07-F03 — `DownloadNodeBinaries(plan)`

| Field | Current contract |
|---|---|
| Owner | PM03 / SSH Transport & Node Bootstrap |
| Kind / points | service / 3 |
| Responsibility | 节点自行下载并校验xnode/xnode-agent/Xray对应架构二进制；Controller经SSH执行下载流程。 |
| Input | 节点架构amd64/arm64与下载、校验信息 |
| Output | TransferReport |
| Caller / actor | C07-F09 |
| Calls | C05-F04 |
| State / side effect | 仅操作本Function明确职责对应的领域状态或注入依赖；路径ownership见active_module_map。 |
| Result / debug | 支持amd64/arm64；校验成功才安装，不恢复Controller上传二进制路径。 |
| Minimal verification | 按本函数明确行为选择最小验证；无固定单元/集成数量、覆盖率或形式 Gate。 |


## C07-F04 — `InstallNodeLayout(plan)`

| Field | Current contract |
|---|---|
| Owner | PM03 / SSH Transport & Node Bootstrap |
| Kind / points | service / 3 |
| Responsibility | 建立canonical /etc/xui、/var/lib/xui、/run/xui及二进制目录。 |
| Input | canonical /etc/xui、/var/lib/xui、/run/xui目录计划 |
| Output | error |
| Caller / actor | C07-F09 |
| Calls | C05-F05 |
| State / side effect | 仅操作本Function明确职责对应的领域状态或注入依赖；路径ownership见active_module_map。 |
| Result / debug | BOOTSTRAP_LAYOUT |
| Minimal verification | 按本函数明确行为选择最小验证；无固定单元/集成数量、覆盖率或形式 Gate。 |


## C07-F05 — `InstallNodeSystemd(plan)`

| Field | Current contract |
|---|---|
| Owner | PM03 / SSH Transport & Node Bootstrap |
| Kind / points | service / 3 |
| Responsibility | 安装 agent、Xray、cert timer。 |
| Input | unit/timer 模板 |
| Output | error |
| Caller / actor | C07-F09 |
| Calls | C05-F05 |
| State / side effect | 仅操作本Function明确职责对应的领域状态或注入依赖；路径ownership见active_module_map。 |
| Result / debug | systemctl daemon-reload |
| Minimal verification | 按本函数明确行为选择最小验证；无固定单元/集成数量、覆盖率或形式 Gate。 |


## C07-F06 — `InitializeNodeState(plan)`

| Field | Current contract |
|---|---|
| Owner | PM03 / SSH Transport & Node Bootstrap |
| Kind / points | service / 3 |
| Responsibility | 调用 `xnode init --json`。 |
| Input | node_id、Core类型/显式API地址及Agent路径 |
| Output | NodeInitResult |
| Caller / actor | C07-F09 |
| Calls | C05-F05 |
| State / side effect | 仅操作本Function明确职责对应的领域状态或注入依赖；路径ownership见active_module_map。 |
| Result / debug | 通过N00-F01写/etc/xui/agent/config.json及state；缺必填字段失败。 |
| Minimal verification | 按本函数明确行为选择最小验证；无固定单元/集成数量、覆盖率或形式 Gate。 |


## C07-F07 — `InstallInitialCore(plan)`

| Field | Current contract |
|---|---|
| Owner | PM03 / SSH Transport & Node Bootstrap |
| Kind / points | service / 3 |
| Responsibility | 初始化唯一运行配置；不创建备用配置。 |
| Input | Core类型/版本、初始运行配置及显式API地址 |
| Output | RuntimeReport |
| Caller / actor | C07-F09 |
| Calls | C05-F05 |
| State / side effect | 仅操作本Function明确职责对应的领域状态或注入依赖；路径ownership见active_module_map。 |
| Result / debug | 初始化唯一运行配置；不创建备用配置。 |
| Minimal verification | 按本函数明确行为选择最小验证；无固定单元/集成数量、覆盖率或形式 Gate。 |


## C07-F08 — `VerifyBootstrap(nodeID)`

| Field | Current contract |
|---|---|
| Owner | PM03 / SSH Transport & Node Bootstrap |
| Kind / points | service / 3 |
| Responsibility | 检查真实Agent、Core、唯一运行配置、SQLite及node_id。 |
| Input | node_id |
| Output | NodeSnapshot |
| Caller / actor | C07-F09 |
| Calls | C05-F04 |
| State / side effect | 仅操作本Function明确职责对应的领域状态或注入依赖；路径ownership见active_module_map。 |
| Result / debug | 真实agent.health/snapshot校验node_id与运行字段后才标managed。 |
| Minimal verification | 按本函数明确行为选择最小验证；无固定单元/集成数量、覆盖率或形式 Gate。 |


## C07-F09 — `RunOneClickBootstrap(nodeID, options)`

| Field | Current contract |
|---|---|
| Owner | PM03 / SSH Transport & Node Bootstrap |
| Kind / points | orchestrator / 8 |
| Responsibility | 串联全部步骤。 |
| Input | 完整输入 |
| Output | Task |
| Caller / actor | C02-F15;C26-F06 |
| Calls | C07-F01;C07-F02;C07-F03;C07-F04;C07-F05;C07-F06;C07-F07;C07-F08;C06-F01 |
| State / side effect | 仅操作本Function明确职责对应的领域状态或注入依赖；路径ownership见active_module_map。 |
| Result / debug | 任一步失败保留日志，允许重试 |
| Minimal verification | 按本函数明确行为选择最小验证；无固定单元/集成数量、覆盖率或形式 Gate。 |


## C08-F01 — `CreateTemplate(type, source)`

| Field | Current contract |
|---|---|
| Owner | PM15 / Reuse, Static Export & Template Repository |
| Kind / points | service / 3 |
| Responsibility | 保存可复用快照。 |
| Input | 类型与配置片段 |
| Output | Template |
| Caller / actor | C02-F59 |
| Calls | C10-F01;C01-F40 |
| State / side effect | 仅操作本Function明确职责对应的领域状态或注入依赖；路径ownership见active_module_map。 |
| Result / debug | 模板内容带 schema_version |
| Minimal verification | 按本函数明确行为选择最小验证；无固定单元/集成数量、覆盖率或形式 Gate。 |


## C08-F02 — `UpdateTemplate(id, content)`

| Field | Current contract |
|---|---|
| Owner | PM15 / Reuse, Static Export & Template Repository |
| Kind / points | service / 3 |
| Responsibility | 创建新版本。 |
| Input | 模板内容 |
| Output | TemplateVersion |
| Caller / actor | C02-F60 |
| Calls | C01-F42 |
| State / side effect | 仅操作本Function明确职责对应的领域状态或注入依赖；路径ownership见active_module_map。 |
| Result / debug | 不自动修改现有 Draft |
| Minimal verification | 按本函数明确行为选择最小验证；无固定单元/集成数量、覆盖率或形式 Gate。 |


## C08-F03 — `DeleteTemplate(id)`

| Field | Current contract |
|---|---|
| Owner | PM15 / Reuse, Static Export & Template Repository |
| Kind / points | service / 3 |
| Responsibility | 删除模板定义。 |
| Input | template_id |
| Output | DeleteReport |
| Caller / actor | C02-F61 |
| Calls | C01-F44 |
| State / side effect | 仅操作本Function明确职责对应的领域状态或注入依赖；路径ownership见active_module_map。 |
| Result / debug | 已实例化内容不受影响 |
| Minimal verification | 按本函数明确行为选择最小验证；无固定单元/集成数量、覆盖率或形式 Gate。 |


## C08-F04 — `InstantiateTemplate(templateID, nodeID)`

| Field | Current contract |
|---|---|
| Owner | PM15 / Reuse, Static Export & Template Repository |
| Kind / points | service / 3 |
| Responsibility | 深复制到节点 Draft。 |
| Input | 模板、目标节点 |
| Output | DraftPatch |
| Caller / actor | C02-F62 |
| Calls | C10-F02;C01-F41;C09-F08 |
| State / side effect | 后继接入F02时构造typed drafts.Patch；仅显式字段组替换，列表提供完整新值，不传Traffic Policy/Quota或身份body；本条不声明caller已接入。 仅操作本Function明确职责对应的领域状态或注入依赖；路径ownership见active_module_map。 |
| Result / debug | ClientRef 保持全局引用 |
| Minimal verification | 按本函数明确行为选择最小验证；无固定单元/集成数量、覆盖率或形式 Gate。 |


## C08-F05 — `CloneFullNodeDraft(sourceNodeID, targetNodeID, overrides)`

| Field | Current contract |
|---|---|
| Owner | PM15 / Reuse, Static Export & Template Repository |
| Kind / points | service / 3 |
| Responsibility | 复制完整配置。 |
| Input | 源/目标/节点字段替换 |
| Output | NodeDraft |
| Caller / actor | C02-F16 |
| Calls | C10-F01;C10-F03 |
| State / side effect | 仅操作本Function明确职责对应的领域状态或注入依赖；路径ownership见active_module_map。 |
| Result / debug | 自动清理源 node_id、IP、证书状态、revision；调用 C10-F03 时显式提供目标 NodeID、Version 与完整 typed Draft，不由 F03 自动递增或建行 |
| Minimal verification | 按本函数明确行为选择最小验证；无固定单元/集成数量、覆盖率或形式 Gate。 |


## C08-F06 — `CopyInbound(sourceNodeID, inboundID, targetNodeID)`

| Field | Current contract |
|---|---|
| Owner | PM15 / Reuse, Static Export & Template Repository |
| Kind / points | service / 3 |
| Responsibility | 复制入站、Transport、Security 与客户端引用。 |
| Input | 源入站 |
| Output | Inbound |
| Caller / actor | Template/Clone HTTP API |
| Calls | C12-F01;C10-F02 |
| State / side effect | 后继接入F02时构造typed drafts.Patch；仅显式字段组替换，列表提供完整新值，不传Traffic Policy/Quota或身份body；本条不声明caller已接入。 仅操作本Function明确职责对应的领域状态或注入依赖；路径ownership见active_module_map。 |
| Result / debug | 端口/tag 冲突提示用户修改 |
| Minimal verification | 按本函数明确行为选择最小验证；无固定单元/集成数量、覆盖率或形式 Gate。 |


## C08-F07 — `CopyOutbound(sourceNodeID, outboundID, targetNodeID)`

| Field | Current contract |
|---|---|
| Owner | PM15 / Reuse, Static Export & Template Repository |
| Kind / points | service / 3 |
| Responsibility | 复制出站和高级设置。 |
| Input | 源出站 |
| Output | Outbound |
| Caller / actor | Template/Clone HTTP API |
| Calls | C13-F01;C10-F02 |
| State / side effect | 后继接入F02时构造typed drafts.Patch；仅显式字段组替换，列表提供完整新值，不传Traffic Policy/Quota或身份body；本条不声明caller已接入。 仅操作本Function明确职责对应的领域状态或注入依赖；路径ownership见active_module_map。 |
| Result / debug | 管理型 Relay 引用不得盲复制 |
| Minimal verification | 按本函数明确行为选择最小验证；无固定单元/集成数量、覆盖率或形式 Gate。 |


## C08-F08 — `CopyClientSet(clientIDs, targetNodeID, bindingDefaults)`

| Field | Current contract |
|---|---|
| Owner | PM15 / Reuse, Static Export & Template Repository |
| Kind / points | service / 3 |
| Responsibility | 复用相同用户身份和B引用，建立目标节点绑定，不复制余额或运行计数。 |
| Input | 客户端集合与非 Traffic binding defaults |
| Output | []NodeClientBinding |
| Caller / actor | Template/Clone HTTP API |
| Calls | C09-F04 |
| State / side effect | 仅操作本Function明确职责对应的领域状态或注入依赖；路径ownership见active_module_map。 |
| Result / debug | 复用同一用户身份与B引用；不复制/重置B、节点A或运行计数。 |
| Minimal verification | 按本函数明确行为选择最小验证；无固定单元/集成数量、覆盖率或形式 Gate。 |


## C08-F09 — `PreviewCopyDiff(source, target)`

| Field | Current contract |
|---|---|
| Owner | PM15 / Reuse, Static Export & Template Repository |
| Kind / points | pure_or_adapter / 2 |
| Responsibility | 列出新增、覆盖和节点特有字段。 |
| Input | 源与目标 Draft |
| Output | CopyPreview |
| Caller / actor | Template/Clone HTTP API |
| Calls | C10-F07 |
| State / side effect | 仅操作本Function明确职责对应的领域状态或注入依赖；路径ownership见active_module_map。 |
| Result / debug | UI 确认后执行 |
| Minimal verification | 按本函数明确行为选择最小验证；无固定单元/集成数量、覆盖率或形式 Gate。 |


## C08-F10 — `ListTemplates(filter)`

| Field | Current contract |
|---|---|
| Owner | PM15 / Reuse, Static Export & Template Repository |
| Kind / points | service / 3 |
| Responsibility | List reusable templates. |
| Input | TemplateFilter |
| Output | []Template |
| Caller / actor | C02-F63 |
| Calls | C01-F43 |
| State / side effect | 仅操作本Function明确职责对应的领域状态或注入依赖；路径ownership见active_module_map。 |
| Result / debug | TEMPLATE_LIST |
| Minimal verification | 按本函数明确行为选择最小验证；无固定单元/集成数量、覆盖率或形式 Gate。 |


## C08-F11 — `GetTemplate(templateID)`

| Field | Current contract |
|---|---|
| Owner | PM15 / Reuse, Static Export & Template Repository |
| Kind / points | service / 3 |
| Responsibility | Read template and current version. |
| Input | template_id |
| Output | Template |
| Caller / actor | C02-F64 |
| Calls | C01-F41 |
| State / side effect | 仅操作本Function明确职责对应的领域状态或注入依赖；路径ownership见active_module_map。 |
| Result / debug | TEMPLATE_GET |
| Minimal verification | 按本函数明确行为选择最小验证；无固定单元/集成数量、覆盖率或形式 Gate。 |


## C09-F01 — `CreateClient(input)`

| Field | Current contract |
|---|---|
| Owner | PM04 / Clients, Node Bindings & Repositories |
| Kind / points | service / 3 |
| Responsibility | 原样转交一次C01-F11，返回完整持久对象，不生成身份。 |
| Input | caller显式GlobalClient：ID/Name/Email/VLESSUUID/HY2Auth/XrayUserStatIdentity |
| Output | GlobalClient |
| Caller / actor | C02-F26 |
| Calls | C01-F11 |
| State / side effect | 仅操作本Function明确职责对应的领域状态或注入依赖；路径ownership见active_module_map。 |
| Result / debug | provider错误原样返回，失败零GlobalClient；唯一冲突由repository负责。 |
| Minimal verification | 按本函数明确行为选择最小验证；无固定单元/集成数量、覆盖率或形式 Gate。 |


## C09-F02 — `UpdateClient(clientID, patch)`

| Field | Current contract |
|---|---|
| Owner | PM04 / Clients, Node Bindings & Repositories |
| Kind / points | service / 3 |
| Responsibility | 更新全局身份。 |
| Input | 身份/名称/默认设置 |
| Output | GlobalClient |
| Caller / actor | C02-F28 |
| Calls | C01-F12;C01-F13 |
| State / side effect | 仅操作本Function明确职责对应的领域状态或注入依赖；路径ownership见active_module_map。 |
| Result / debug | 保存身份；Get/Diff/Push按实际全局身份引用比较已应用配置，派生待Push状态。 |
| Minimal verification | 按本函数明确行为选择最小验证；无固定单元/集成数量、覆盖率或形式 Gate。 |


## C09-F03 — `DeleteClient(clientID)`

| Field | Current contract |
|---|---|
| Owner | PM04 / Clients, Node Bindings & Repositories |
| Kind / points | service / 3 |
| Responsibility | 删除全局身份及绑定。 |
| Input | client_id |
| Output | DeleteReport |
| Caller / actor | C02-F29 |
| Calls | C01-F14;C01-F19;C10-F02 |
| State / side effect | 后继接入F02时构造typed drafts.Patch；仅显式字段组替换，列表提供完整新值，不传Traffic Policy/Quota或身份body；本条不声明caller已接入。 仅操作本Function明确职责对应的领域状态或注入依赖；路径ownership见active_module_map。 |
| Result / debug | 清理受影响绑定与中心配置引用后才成功；不清用户B历史账。 |
| Minimal verification | 按本函数明确行为选择最小验证；无固定单元/集成数量、覆盖率或形式 Gate。 |


## C09-F04 — `AssignClientToNode(clientID, nodeID, inboundIDs)`

| Field | Current contract |
|---|---|
| Owner | PM04 / Clients, Node Bindings & Repositories |
| Kind / points | service / 3 |
| Responsibility | 建立节点独立绑定。 |
| Input | 客户端、节点、入站 |
| Output | NodeClientBinding |
| Caller / actor | C02-F30;C08-F08 |
| Calls | C01-F16;C10-F02 |
| State / side effect | 后继接入F02时构造typed drafts.Patch；仅显式字段组替换，列表提供完整新值，不传Traffic Policy/Quota或身份body；本条不声明caller已接入。 仅操作本Function明确职责对应的领域状态或注入依赖；路径ownership见active_module_map。 |
| Result / debug | 同节点唯一；只同步 ClientRef/Inbound 绑定，不接受 Traffic Policy |
| Minimal verification | 按本函数明确行为选择最小验证；无固定单元/集成数量、覆盖率或形式 Gate。 |


## C09-F05 — `UpdateNodeClientBinding(nodeID, clientID, patch)`

| Field | Current contract |
|---|---|
| Owner | PM04 / Clients, Node Bindings & Repositories |
| Kind / points | service / 3 |
| Responsibility | 修改单节点绑定字段；额度、全局启用/到期由PM10维护。 |
| Input | inbound_ids/enabled 等非 Traffic binding 字段 |
| Output | NodeClientBinding |
| Caller / actor | C02-F31;C09-F10 |
| Calls | C01-F17;C01-F16;C10-F02 |
| State / side effect | 后继接入F02时构造typed drafts.Patch；仅显式字段组替换，列表提供完整新值，不传Traffic Policy/Quota或身份body；本条不声明caller已接入。 仅操作本Function明确职责对应的领域状态或注入依赖；路径ownership见active_module_map。 |
| Result / debug | 不影响其他节点；拒绝 quota/expiry/reset，Traffic Policy/Quota 由 PM10 独立维护 |
| Minimal verification | 按本函数明确行为选择最小验证；无固定单元/集成数量、覆盖率或形式 Gate。 |


## C09-F06 — `UnassignClientFromNode(nodeID, clientID)`

| Field | Current contract |
|---|---|
| Owner | PM04 / Clients, Node Bindings & Repositories |
| Kind / points | service / 3 |
| Responsibility | 从目标 Draft 移除。 |
| Input | 绑定键 |
| Output | DeleteReport |
| Caller / actor | Client HTTP API and relay service |
| Calls | C01-F20;C10-F02 |
| State / side effect | 后继接入F02时构造typed drafts.Patch；仅显式字段组替换，列表提供完整新值，不传Traffic Policy/Quota或身份body；本条不声明caller已接入。 仅操作本Function明确职责对应的领域状态或注入依赖；路径ownership见active_module_map。 |
| Result / debug | Push 后远端移除 |
| Minimal verification | 按本函数明确行为选择最小验证；无固定单元/集成数量、覆盖率或形式 Gate。 |


## C09-F07 — `ListClientNodes(ctx, clientID)`

| Field | Current contract |
|---|---|
| Owner | PM10 / Traffic, Quota & Node Autonomy |
| Kind / points | service / 3 |
| Responsibility | 只读组合已存在全局 Client 的完整当前绑定与中心已入账的各绑定节点 Client lifetime 水位。 |
| Input | ctx, clientID；caller 为 F19/F05 窄 reader 提供同一个已迁移 Controller DB |
| Output | []ClientNodeView{Binding clients.NodeClientBinding, BookedLifetime *ClientLedgerWatermark}；保留 F19 的 NodeID 升序和 disabled；存在 Client 无绑定为非 nil 空集合，当前绑定无水位为 nil，已入账零水位为非 nil 零值。 |
| Caller / actor | C23-F12;C24-F01 |
| Calls | C01-F19;C23-F05 |
| State / side effect | 先以 F19 判 Client 存在，再按 NodeID 关联 F05 水位；纯读、不刷新/reset/ingest、不做 policy/资格/90秒过滤，不增加跨读取事务。两次读取不承诺同一时刻快照。Binding.Enabled 只是中心关联开关，BookedLifetime 不是节点 B cycle、远端实时用量或 synced/enforced/applied。全局 B cycle 和历史解绑贡献仍由 F05 原样提供。 |
| Result / debug | F19 缺 Client 保留 NotFound/sql.ErrNoRows；任一 provider 失败返回 nil slice 和原 cause、无 partial。无数据不伪造零/资格/状态。 |
| Implementation paths | internal/controller/traffic/client_nodes.go; internal/controller/traffic/client_nodes_test.go |
| Minimal verification | 真实 Controller migrations/SQLite 与 F11 入账链：多节点含 disabled/未入账/历史解绑、完整字段和时间、空/缺失、零水位无 Usage/真实零 Usage、B cycle 与 lifetime 分离、纯读和原 cause；仅本服务定向测试。 |


## C09-F08 — `ListNodeClients(nodeID)`

| Field | Current contract |
|---|---|
| Owner | PM04 / Clients, Node Bindings & Repositories |
| Kind / points | service / 3 |
| Responsibility | 读取中心 node bindings，再按 binding 顺序读取 GlobalClient，返回只读绑定/统计身份视图；不读取节点状态，不把 display/credential 当 counter key。 |
| Input | node_id |
| Output | []NodeClientView：ClientID、Binding、XrayUserStatIdentity；不含展示字段或协议凭据，也不是跨 Draft/Client 原子冻结快照 |
| Caller / actor | C08-F04;C10-F01;C10-F07 |
| Calls | C01-F18;C01-F12 |
| State / side effect | 仅操作本Function明确职责对应的领域状态或注入依赖；路径ownership见active_module_map。 |
| Result / debug | 读取中心绑定/统计身份；失败无 partial view。PM17 负责同次编译冻结，所需补充读接口由 PM04 提供。 |
| Minimal verification | 按本函数明确行为选择最小验证；无固定单元/集成数量、覆盖率或形式 Gate。 |


## C09-F09 — `BuildClientTrafficResetRequest(clientID)`

| Field | Current contract |
|---|---|
| Owner | PM04 / Clients, Node Bindings & Repositories |
| Kind / points | pure_or_adapter / 3 |
| Responsibility | 构造全局clientID重置请求，副作用只由PM10执行。 |
| Input | 全局clientID |
| Output | ClientTrafficResetRequest |
| Caller / actor | PM10 traffic/quota service |
| Calls | — |
| State / side effect | 仅操作本Function明确职责对应的领域状态或注入依赖；路径ownership见active_module_map。 |
| Result / debug | 纯DTO；唯一执行者PM10 C23-F08，不按节点单独重置B。 |
| Minimal verification | 按本函数明确行为选择最小验证；无固定单元/集成数量、覆盖率或形式 Gate。 |


## C09-F10 — `SetClientEnabled(nodeID, clientID, enabled)`

| Field | Current contract |
|---|---|
| Owner | PM04 / Clients, Node Bindings & Repositories |
| Kind / points | service / 3 |
| Responsibility | 保存节点绑定启用状态，明确Push才应用；全局用户资格由PM10下发。 |
| Input | 节点绑定状态 |
| Output | Task/Draft |
| Caller / actor | Client HTTP API and relay service |
| Calls | C09-F05 |
| State / side effect | 仅操作本Function明确职责对应的领域状态或注入依赖；路径ownership见active_module_map。 |
| Result / debug | 节点绑定启用状态只保存中心；显式Push生效。全局用户资格由PM10独立同步。 |
| Minimal verification | 按本函数明确行为选择最小验证；无固定单元/集成数量、覆盖率或形式 Gate。 |


## C09-F11 — `GetClient(clientID)`

| Field | Current contract |
|---|---|
| Owner | PM04 / Clients, Node Bindings & Repositories |
| Kind / points | service / 3 |
| Responsibility | Read global client through ClientService. |
| Input | client_id |
| Output | GlobalClient |
| Caller / actor | C02-F27 |
| Calls | C01-F12 |
| State / side effect | 仅操作本Function明确职责对应的领域状态或注入依赖；路径ownership见active_module_map。 |
| Result / debug | CLIENT_GET |
| Minimal verification | 按本函数明确行为选择最小验证；无固定单元/集成数量、覆盖率或形式 Gate。 |


## C09-F12 — `ListClients(filter)`

| Field | Current contract |
|---|---|
| Owner | PM04 / Clients, Node Bindings & Repositories |
| Kind / points | service / 3 |
| Responsibility | List global clients through ClientService. |
| Input | ClientFilter |
| Output | []GlobalClient |
| Caller / actor | C02-F25 |
| Calls | C01-F15 |
| State / side effect | 仅操作本Function明确职责对应的领域状态或注入依赖；路径ownership见active_module_map。 |
| Result / debug | CLIENT_LIST |
| Minimal verification | 按本函数明确行为选择最小验证；无固定单元/集成数量、覆盖率或形式 Gate。 |


## C10-F01 — `GetOrCreateDraft(ctx context.Context, nodeID string) (drafts.DraftView,error)`

| Field | Current contract |
|---|---|
| Owner | PM17 / Drafts, Revisions & Configuration Workspace |
| Kind / points | service / 3 |
| Responsibility | 返回当前中心持久Draft与PM04只读绑定/统计身份视图；NewGetService注入真实DraftGetter/NodeClientLister。 |
| Input | 原node_id/context |
| Output | DraftView{Draft drafts.Draft, NodeClients []clients.NodeClientView}；JSON draft/node_clients；Draft原实体/Document、身份顺序及字段原值保留。 |
| Caller / actor | C02-F17;C08-F01;C08-F05;C10-F04;C27-F05 |
| Calls | C01-F21;C09-F08 |
| State / side effect | F21一次GetOrCreate后F08一次ListNodeClients；缺行只初始化version1未配置空态，不造Core/target/API/监听/用户。已有Draft不写；NodeClients不持久化、不含凭据、不形成第二份身份真相或编译快照。两个调用非原子，F08失败不回滚已提交初始化；不Save/编译/Push或改资格。 |
| Result / debug | 失败零DraftView，保留provider错误/cause；F21失败不调F08；不回显配置或凭据。精确实现与验证见PM17 workers/c10-f01-get-or-create-draft.md / #1289。 |
| Minimal verification | 真实migration/SQLite/F21/F08及其client repository，创建/重复读取/保存后reopen；最新绑定身份视图不改变持久Draft；最小错误及调用证据。 |


## C10-F02 — `PatchDraft(ctx context.Context, nodeID string, patch drafts.Patch) (drafts.Draft,error)`

| Field | Current contract |
|---|---|
| Owner | PM17 / Drafts, Revisions & Configuration Workspace |
| Kind / points | service / 3 |
| Responsibility | 中心配置局部编辑真实持久保存。 |
| Input | typed Patch 的可选 Inbounds/Outbounds/Core/RawPatch；nil保留，显式值整组替换，列表caller提供完整新值；[冻结task](../pm/PM17/workers/c10-f02-patch-draft.md) |
| Output | F22实际持久Draft、数据库时间；失败零Draft/保留provider code/cause |
| Caller / actor | C02-F18;C08-F04;C08-F06;C08-F07;C09-F03;C09-F04;C09-F05;C09-F06;C10-F10;C19-F05;C20-F04;C20-F05;C20-F06;C20-F07;C20-F08;C21-F10 |
| Calls | C01-F21;C01-F22 |
| State / side effect | F21读取/创建明确空态→仅修改显式字段组→已读Version加1→F22保存；新行首次patch返回2，空patch仍保存加1。两个既有repo调用各自事务，不提供跨调用原子性/CAS/并发合并保证。 |
| Result / debug | 不接收Traffic Policy/Quota/PM04身份或绑定；不修改schema/显式目标，不默认填充/编译/Push/推进applied；F03继续保存caller Version。F18 按其冻结 HTTP DTO 消费本签名，PM00 #1280 已完成真实 router/app 装配；其余 caller 仍须按真实实现核对，不据此宣称全部接通。 |
| Minimal verification | 真实migration与repository连续局部编辑、未选字段保持、typed/RawPatch三态大数、版本+1及数据库重开；编码失败已有行不变、provider cause；见task。 |


## C10-F03 — `ReplaceDraft(ctx context.Context, input drafts.Draft) (drafts.Draft, error)`

| Field | Current contract |
|---|---|
| Owner | PM17 / Drafts, Revisions & Configuration Workspace |
| Kind / points | service / 3 |
| Responsibility | Raw/import 场景完整配置替换保存。 |
| Input | 完整 typed drafts.Draft；caller 提供目标 NodeID、显式 Version 与全部 Document；[冻结 task](../pm/PM17/workers/c10-f03-replace-draft.md) |
| Output | C01-F22 实际持久读回 drafts.Draft；保存 caller Version 与数据库时间；失败零 Draft，保留 provider code/cause |
| Caller / actor | C08-F05;C10-F04;C27-F06 |
| Calls | C01-F22 |
| State / side effect | 完整替换目标 Document；不 merge、默认填充、自动递增版本、隐式建行、编译、Push 或推进 applied；HTTP/app 与三个 caller 尚未接入。 |
| Result / debug | 先校验 DocumentSchemaVersion；编码/结构检查复用 F22，基础 schema 检查不等于 Core 可运行验证。 |
| Minimal verification | 真实 migration→F21创建→本 service连续替换→持久读回/reopen；schema/编码失败不改原行、缺行不插入；见 task。 |


## C10-F04 — `CloneDraft(sourceID, targetID)`

| Field | Current contract |
|---|---|
| Owner | PM17 / Drafts, Revisions & Configuration Workspace |
| Kind / points | service / 3 |
| Responsibility | 调用模板复制规则。 |
| Input | 源/目标节点 |
| Output | NodeDraft |
| Caller / actor | Node editor HTTP API and deployment service |
| Calls | C10-F01;C10-F03 |
| State / side effect | 仅操作本Function明确职责对应的领域状态或注入依赖；路径ownership见active_module_map。 |
| Result / debug | 不复制应用状态；调用 C10-F03 时显式提供目标 NodeID、Version 与完整 typed Draft，不由 F03 自动递增或建行 |
| Minimal verification | 按本函数明确行为选择最小验证；无固定单元/集成数量、覆盖率或形式 Gate。 |


## C10-F05 — `ValidateDraft(ctx context.Context, nodeID string) (ir.ValidationReport, error)`

| Field | Current contract |
|---|---|
| Owner | PM17 / Drafts, Revisions & Configuration Workspace |
| Kind / points | pure_or_adapter / 2 |
| Responsibility | 只读冻结已保存 typed Draft 与真实身份，复用既有投影后调用 BuildNodeIR，检查跨引用、端口、组合和必填字段。 |
| Input | nodeID；NewValidationService(tx,DraftReader,ClientReader) 注入同库读取依赖；同一事务读取已保存 typed Draft 与 PM04 bindings/GlobalClient |
| Output | ir.ValidationReport{Valid,Findings}；成功原样返回 BuildNodeIR.Validation；配置失败返回首个真实 finding 与原 error，读取/事务运行失败零 report 与原 error |
| Caller / actor | C02-F19;C19-F01 |
| Calls | C01-F02;C01-F21;C01-F18;C01-F12;C11-F04 |
| State / side effect | 只读；不初始化/保存 Draft，不更新版本/时间/applied，不写身份/绑定，不调用 CompileNode。缺 Profile 保留真实 resolver 错误；成功仅表示模型校验通过，不表示 compiler-only Core/API/raw patch 或 Push 通过。C02-F19 HTTP handler 与 PM00 BuildController/BuildRouter 已生产接通同库 ValidationService；C19-F01 仍待后继消费。 |
| Result / debug | 保留 provider code/cause；配置 finding 使用真实 code/message/object/path，validation_code 优先，inbound_id/outbound_id 可映射对象；保留 JSON-ish/UI field 路径，不解析错误文本或回显凭据。首个失败即停止，不承诺全部错误聚合。 |
| Minimal verification | 按本函数明确行为选择最小验证；无固定单元/集成数量、覆盖率或形式 Gate。 |


## C10-F06 — `CompileFrozen(ctx context.Context, nodeID string) (FrozenCompilation, error); CompilePreview(ctx context.Context, nodeID string) (compiler.CompiledNode, error)`

| Field | Current contract |
|---|---|
| Owner | PM17 / Drafts, Revisions & Configuration Workspace |
| Kind / points | orchestrator / 5 |
| Responsibility | 一次短事务纯读冻结 Draft/Bindings/Clients，事务结束后按既有 Enabled/显式 InboundIDs/实际协议投影，再各一次 BuildNodeIR→CompileNode。CompilePreview 委托 CompileFrozen 只取 Compiled；精确合同见 PM17 workers/c10-f06-frozen-compilation.md。 |
| Input | nodeID；NewPreviewService(tx,DraftReader,ClientReader) 注入真实依赖；同一事务读取已保存 typed Draft 和 PM04 bindings/完整 GlobalClient；Core/TargetVersion/APIAddress/RawPatch 来自同次 Document，无 target override |
| Output | FrozenCompilation{Draft,Bindings,Clients,Compiled}，保留同次源 Document/version、引用身份与完整 CompiledNode（Config/JSON/maps/Warnings/Validation/Trace）；CompilePreview 仅返回其中 Compiled；任何失败零完整结果 |
| Caller / actor | C02-F20;C19-F01 |
| Calls | C01-F02;C01-F21;C01-F18;C01-F12;C11-F04;C17-F01 |
| State / side effect | 纯读；不初始化/保存 Draft、不更新版本/时间/applied、不生成 revision ID、不写身份/绑定。carrier 仅本次返回值，无快照存储/缓存/第二份可编辑身份真相；F20/HTTP仍只返回Compiled，不暴露完整GlobalClient。C01-F23已由#1329交付固定整体的不可变持久化；C10-F08已消费返回整体生成revision ID并调用repository；Push/Agent writer仍后继。 |
| Result / debug | 保持现有 error op/code/cause，读取/事务/投影/构建/编译失败零完整结果；不回显凭据。不重调F10、不独立重编译/重读补全；Profile provider缺口仍由真实resolver报错。 |
| Minimal verification | 真实SQLite/repositories同tx读取；事务结束后修改源Draft/Client，返回源/身份/final JSON/maps仍为原值；缺行/编译失败零整体且无写/原cause；既有CompilePreview与HTTP定向回归。 |


## C10-F07 — `DiffAgainstApplied(nodeID)`

| Field | Current contract |
|---|---|
| Owner | PM17 / Drafts, Revisions & Configuration Workspace |
| Kind / points | service / 3 |
| Responsibility | 显示业务层和 JSON 层 Diff。 |
| Input | Draft/last revision |
| Output | StructuredDiff |
| Caller / actor | C02-F21;C08-F09;C19-F07 |
| Calls | C01-F24;C09-F08 |
| State / side effect | 仅操作本Function明确职责对应的领域状态或注入依赖；路径ownership见active_module_map。 |
| Result / debug | 供 Push 确认 |
| Minimal verification | 按本函数明确行为选择最小验证；无固定单元/集成数量、覆盖率或形式 Gate。 |


## C10-F08 — `CreateRevision(ctx context.Context, frozen FrozenCompilation) (NodeRevision, error)`

| Field | Current contract |
|---|---|
| Owner | PM17 / Drafts, Revisions & Configuration Workspace |
| Kind / points | service / 4 |
| Responsibility | 消费C10-F06同次FrozenCompilation整体，生成revision_id并调用C01-F23保存不可变NodeRevision；NewRevisionService注入单一RevisionWriter。 |
| Input | 一次CompileFrozen返回的FrozenCompilation整体：Draft/version、Bindings/Clients与同次Compiled（含Validation）；不独立调用F05/F06重读拼接，不以最新Draft补全旧产物；原ctx传递writer |
| Output | provider实际返回的完整NodeRevision，含新revision_id、完整Frozen及repository生成的CreatedAt；所有失败零值，不表示节点已应用 |
| Caller / actor | C19-F01 |
| Calls | C01-F23 |
| State / side effect | 一次crypto/rand生成16字节并hex为opaque ID，一次调用C01-F23；不设置CreatedAt、不重试、不再读源或编译，不保存Draft、不推进applied、不保存策略/usage/资格。直接provider已交付；GetRevision/HTTP/Push/Bundle/Apply仍后继。 |
| Result / debug | nil/取消ctx为Invalid并保留cause；ID生成失败不写；provider失败原error/cause，均零NodeRevision；nil服务/依赖Unavailable，无凭据或配置日志。 |
| Minimal verification | 真实CompileFrozen→服务→SQLite/reopen；冻结后改源仍保存原完整整体，同源两次服务调用不同ID可追加；生成失败不写、provider失败零值/cause与必要持久不变。 |


## C10-F09 — `ResetDraftToRevision(nodeID, revisionID)`

| Field | Current contract |
|---|---|
| Owner | PM17 / Drafts, Revisions & Configuration Workspace |
| Kind / points | service / 3 |
| Responsibility | 从历史恢复为新 Draft。 |
| Input | 目标 revision |
| Output | NodeDraft |
| Caller / actor | Node editor HTTP API and deployment service |
| Calls | C01-F24;C01-F22 |
| State / side effect | 仅操作本Function明确职责对应的领域状态或注入依赖；路径ownership见active_module_map。 |
| Result / debug | 不直接 Push |
| Minimal verification | 按本函数明确行为选择最小验证；无固定单元/集成数量、覆盖率或形式 Gate。 |


## C10-F10 — `SetRawConfigPatch(nodeID, patch)`

| Field | Current contract |
|---|---|
| Owner | PM17 / Drafts, Revisions & Configuration Workspace |
| Kind / points | service / 3 |
| Responsibility | 保存高级补丁。 |
| Input | JSON Merge Patch (RFC 7396) |
| Output | NodeDraft |
| Caller / actor | Node editor HTTP API and deployment service |
| Calls | C10-F02 |
| State / side effect | 后继将原始merge-patch存入drafts.Patch.RawPatch；其JSON值不是F02结构化Patch本身，F02不执行raw merge。 仅操作本Function明确职责对应的领域状态或注入依赖；路径ownership见active_module_map。 |
| Result / debug | 中心保存raw patch；编译末尾单一应用点。 |
| Minimal verification | 按本函数明确行为选择最小验证；无固定单元/集成数量、覆盖率或形式 Gate。 |


## C10-F11 — `ListRevisions(nodeID)`

| Field | Current contract |
|---|---|
| Owner | PM17 / Drafts, Revisions & Configuration Workspace |
| Kind / points | service / 3 |
| Responsibility | List node revisions through DraftService. |
| Input | node_id |
| Output | []NodeRevision |
| Caller / actor | C02-F23 |
| Calls | C01-F25 |
| State / side effect | 仅操作本Function明确职责对应的领域状态或注入依赖；路径ownership见active_module_map。 |
| Result / debug | REVISION_LIST |
| Minimal verification | 按本函数明确行为选择最小验证；无固定单元/集成数量、覆盖率或形式 Gate。 |


## C11-F01 — `NormalizeDraft(draft)`

| Field | Current contract |
|---|---|
| Owner | PM05 / Xray Domain & Protocol Model |
| Kind / points | pure_or_adapter / 2 |
| Responsibility | 补默认值、排序、清理 UI-only 字段。 |
| Input | NodeDraft |
| Output | NormalizedDraft |
| Caller / actor | C11-F04 |
| Calls | — |
| State / side effect | 只变换传入值/生成产物，不直接落DB或SSH；持久化由调用方领域负责。 |
| Result / debug | 输出 warnings |
| Minimal verification | 按本函数明确行为选择最小验证；无固定单元/集成数量、覆盖率或形式 Gate。 |


## C11-F02 — `ResolveReferences(draft, clients, profiles)`

| Field | Current contract |
|---|---|
| Owner | PM05 / Xray Domain & Protocol Model |
| Kind / points | service / 3 |
| Responsibility | 展开 ClientRef、证书、Template 值。 |
| Input | Draft 与引用对象 |
| Output | ResolvedIR |
| Caller / actor | C11-F04 |
| Calls | — |
| State / side effect | 只变换传入值/生成产物，不直接落DB或SSH；持久化由调用方领域负责。 |
| Result / debug | 缺失引用返回 VALIDATION_REF_MISSING |
| Minimal verification | 按本函数明确行为选择最小验证；无固定单元/集成数量、覆盖率或形式 Gate。 |


## C11-F03 — `ValidateGraph(ir)`

| Field | Current contract |
|---|---|
| Owner | PM05 / Xray Domain & Protocol Model |
| Kind / points | pure_or_adapter / 2 |
| Responsibility | 检查 tag、端口、ID、依赖循环。 |
| Input | ResolvedIR |
| Output | ValidationReport |
| Caller / actor | C11-F04 |
| Calls | — |
| State / side effect | 只变换传入值/生成产物，不直接落DB或SSH；持久化由调用方领域负责。 |
| Result / debug | 错误带 object_id/path |
| Minimal verification | 按本函数明确行为选择最小验证；无固定单元/集成数量、覆盖率或形式 Gate。 |


## C11-F04 — `BuildNodeIR(input NodeBuildInput) (NodeIR, error)`

| Field | Current contract |
|---|---|
| Owner | PM05 / Xray Domain & Protocol Model |
| Kind / points | orchestrator / 5 |
| Responsibility | 在 PM05 父包按同次显式输入复用 neutral 基础与现有 typed builders；完整冻结合同见 PM05 workers/C11-F04.md。 |
| Input | NodeBuildInput{Draft ir.NodeDraft; Profiles []ir.Profile; Inbounds []inbound.ResolvedInbound; Outbounds []outbound.ResolvedOutbound}；Draft 为 neutral 配置唯一来源，carrier 以 ID 对齐且只提供 typed 字段/入站 Clients 目录，实际成员由 Draft.ClientRefs 解析；身份由 caller 按入站投影 uuid/hy2_auth |
| Output | NodeIR{Resolved ir.NodeIR; Inbounds []inbound.InboundIR; Outbounds []outbound.OutboundIR; Warnings []ir.Warning; Validation ir.ValidationReport; NeutralFingerprint string}；任一失败返回零 NodeIR |
| Caller / actor | C10-F05;C10-F06 |
| Calls | C11-F01;C11-F02;C11-F03;C12-F09;C12-F10;C13-F05;C13-F06;C13-F07;C13-F08;C13-F09;C13-F10;C13-F11;C11-F05 |
| State / side effect | 只变换传入值/生成产物，不直接落DB或SSH；持久化由调用方领域负责。 |
| Result / debug | 缺失/空/重复/无对应 stable carrier ID 返回 xray.node.input_invalid；引用及 builder 错误保留原 code/cause/context，graph error 带真实 finding 的 object/path/code。成功保留实际 warnings/report；NeutralFingerprint 仅覆盖 neutral，不是完整编译缓存键。不读 DB/SSH，不 import compiler/controller。 |
| Minimal verification | 真实 Normalize/Resolve/Validate/builders→typed 聚合→现有 compiler 可消费；同一 Client 跨 VLESS/HY2 投影、字段/ID 对应、失败零产物与输入不变；定向编译证明无 import cycle。 |


## C11-F05 — `ComputeIRFingerprint(ir)`

| Field | Current contract |
|---|---|
| Owner | PM05 / Xray Domain & Protocol Model |
| Kind / points | pure_or_adapter / 2 |
| Responsibility | 用于 Diff/cache，不用于安全校验。 |
| Input | NodeIR |
| Output | sha256 string |
| Caller / actor | C11-F04 |
| Calls | — |
| State / side effect | 只变换传入值/生成产物，不直接落DB或SSH；持久化由调用方领域负责。 |
| Result / debug | 相同语义应稳定 |
| Minimal verification | 按本函数明确行为选择最小验证；无固定单元/集成数量、覆盖率或形式 Gate。 |


## C11-F06 — `UpgradeIRSchema(old)`

| Field | Current contract |
|---|---|
| Owner | PM05 / Xray Domain & Protocol Model |
| Kind / points | service / 3 |
| Responsibility | 执行显式迁移。 |
| Input | 旧 schema |
| Output | 新 IR |
| Caller / actor | Draft validation/compiler pipeline |
| Calls | — |
| State / side effect | 只变换传入值/生成产物，不直接落DB或SSH；持久化由调用方领域负责。 |
| Result / debug | 每次升级有 golden test |
| Minimal verification | 按本函数明确行为选择最小验证；无固定单元/集成数量、覆盖率或形式 Gate。 |


## C11-F07 — `MergeRawPatch(rendered, patch any) (any, error)`

| Field | Current contract |
|---|---|
| Owner | PM05 / Xray Domain & Protocol Model |
| Kind / points | pure_or_adapter / 2 |
| Responsibility | RFC7396 对象递归、null 成员删除、非对象/数组整体替换；保留输入。 |
| Input | encoding/json 可序列化 JSON 值，含 json.RawMessage；nil 表示 JSON null |
| Output | 独立 JSON 值树（map[string]any / []any / json.Number / string / bool / nil）；失败 nil,error |
| Caller / actor | C17-F07 |
| Calls | — |
| State / side effect | 只变换传入值/生成产物，不直接落DB或SSH；持久化由调用方领域负责。 |
| Result / debug | 只实现合并值语义；产品最终校验由C17-F07完成。 |
| Minimal verification | 按本函数明确行为选择最小验证；无固定单元/集成数量、覆盖率或形式 Gate。 |


## C12-F01 — `CreateInbound(nodeID, input)`

| Field | Current contract |
|---|---|
| Owner | PM05 / Xray Domain & Protocol Model |
| Kind / points | service / 3 |
| Responsibility | 构造中心Draft的入站配置值；由调用方保存。 |
| Input | 传入配置值及明确修改参数；common/protocol/transport/security |
| Output | InboundConfig |
| Caller / actor | C08-F06;C20-F04;C21-F11 |
| Calls | — |
| State / side effect | 只变换传入值/生成产物，不直接落DB或SSH；持久化由调用方领域负责。 |
| Result / debug | 自动生成稳定 tag；纯值操作，不持久化/不SSH；调用方经C10-F02/F03保存结果。 |
| Minimal verification | 按本函数明确行为选择最小验证；无固定单元/集成数量、覆盖率或形式 Gate。 |


## C12-F02 — `UpdateInbound(nodeID, inboundID, patch)`

| Field | Current contract |
|---|---|
| Owner | PM05 / Xray Domain & Protocol Model |
| Kind / points | service / 3 |
| Responsibility | 修改入站。 |
| Input | 传入配置值及明确修改参数；patch |
| Output | InboundConfig |
| Caller / actor | 中心编辑/复用调用方构造值，保存经/F03 |
| Calls | — |
| State / side effect | 只变换传入值/生成产物，不直接落DB或SSH；持久化由调用方领域负责。 |
| Result / debug | 保留 object_id，允许 tag 修改；纯值操作，不持久化/不SSH；调用方经C10-F02/F03保存结果。 |
| Minimal verification | 按本函数明确行为选择最小验证；无固定单元/集成数量、覆盖率或形式 Gate。 |


## C12-F03 — `DeleteInbound(nodeID, inboundID)`

| Field | Current contract |
|---|---|
| Owner | PM05 / Xray Domain & Protocol Model |
| Kind / points | service / 3 |
| Responsibility | 修改传入配置值并报告需解除的引用；调用方完成PM04/Relay及Draft保存。 |
| Input | 传入配置值及明确修改参数；ID |
| Output | DeleteReport |
| Caller / actor | 中心编辑/复用调用方构造值，保存经/F03 |
| Calls | — |
| State / side effect | 只变换传入值/生成产物，不直接落DB或SSH；持久化由调用方领域负责。 |
| Result / debug | 管理型 landing inbound 需从 Relay 删除；纯值操作，不持久化/不SSH；调用方经C10-F02/F03保存结果。 |
| Minimal verification | 按本函数明确行为选择最小验证；无固定单元/集成数量、覆盖率或形式 Gate。 |


## C12-F04 — `DuplicateInbound(nodeID, inboundID)`

| Field | Current contract |
|---|---|
| Owner | PM05 / Xray Domain & Protocol Model |
| Kind / points | service / 3 |
| Responsibility | 同节点复制并生成新 tag/端口待修改。 |
| Input | 传入配置值及明确修改参数；ID |
| Output | InboundConfig |
| Caller / actor | 中心编辑/复用调用方构造值，保存经/F03 |
| Calls | — |
| State / side effect | 只变换传入值/生成产物，不直接落DB或SSH；持久化由调用方领域负责。 |
| Result / debug | 客户端身份引用保持；纯值操作，不持久化/不SSH；调用方经C10-F02/F03保存结果。 |
| Minimal verification | 按本函数明确行为选择最小验证；无固定单元/集成数量、覆盖率或形式 Gate。 |


## C12-F05 — `BindInboundClients(inboundID, clientIDs)`

| Field | Current contract |
|---|---|
| Owner | PM05 / Xray Domain & Protocol Model |
| Kind / points | service / 3 |
| Responsibility | 设置允许的客户端集合。 |
| Input | 传入配置值及明确修改参数；入站与全局客户端 |
| Output | InboundConfig |
| Caller / actor | 中心编辑/复用调用方构造值，保存经/F03 |
| Calls | — |
| State / side effect | 只变换传入值/生成产物，不直接落DB或SSH；持久化由调用方领域负责。 |
| Result / debug | 纯值操作，只绑定已由PM04建立的节点用户；调用方先C09-F04，再由C10-F02保存，不在模型helper创建Binding。 |
| Minimal verification | 按本函数明确行为选择最小验证；无固定单元/集成数量、覆盖率或形式 Gate。 |


## C12-F06 — `SetInboundOutbound(inboundID, outboundID)`

| Field | Current contract |
|---|---|
| Owner | PM05 / Xray Domain & Protocol Model |
| Kind / points | service / 3 |
| Responsibility | 指定唯一默认出口。 |
| Input | 传入配置值及明确修改参数；入站、默认出站 |
| Output | InboundConfig |
| Caller / actor | C20-F06 |
| Calls | — |
| State / side effect | 只变换传入值/生成产物，不直接落DB或SSH；持久化由调用方领域负责。 |
| Result / debug | 编译器生成最小路由规则；纯值操作，不持久化/不SSH；调用方经C10-F02/F03保存结果。 |
| Minimal verification | 按本函数明确行为选择最小验证；无固定单元/集成数量、覆盖率或形式 Gate。 |


## C12-F08 — `ValidateInboundCombination(inbound)`

| Field | Current contract |
|---|---|
| Owner | PM05 / Xray Domain & Protocol Model |
| Kind / points | pure_or_adapter / 2 |
| Responsibility | 协议/传输/安全兼容矩阵。 |
| Input | 入站对象 |
| Output | ValidationReport |
| Caller / actor | C12-F09;C12-F10 |
| Calls | — |
| State / side effect | 只变换传入值/生成产物，不直接落DB或SSH；持久化由调用方领域负责。 |
| Result / debug | 不允许静默替换用户选择 |
| Minimal verification | 按本函数明确行为选择最小验证；无固定单元/集成数量、覆盖率或形式 Gate。 |


## C12-F09 — `BuildVLESSInboundIR(inbound, clients)`

| Field | Current contract |
|---|---|
| Owner | PM05 / Xray Domain & Protocol Model |
| Kind / points | pure_or_adapter / 2 |
| Responsibility | 映射 clients、decryption、flow 等。 |
| Input | VLESS 入站 |
| Output | InboundIR |
| Caller / actor | C11-F04 |
| Calls | C12-F08 |
| State / side effect | 只变换传入值/生成产物，不直接落DB或SSH；持久化由调用方领域负责。 |
| Result / debug | VLESS Encryption 与 flow 单独处理 |
| Minimal verification | 按本函数明确行为选择最小验证；无固定单元/集成数量、覆盖率或形式 Gate。 |


## C12-F10 — `BuildHysteria2InboundIR(inbound, clients)`

| Field | Current contract |
|---|---|
| Owner | PM05 / Xray Domain & Protocol Model |
| Kind / points | pure_or_adapter / 2 |
| Responsibility | 生成 version=2、users 与 Hysteria transport。 |
| Input | HY2 入站 |
| Output | InboundIR |
| Caller / actor | C11-F04 |
| Calls | C12-F08 |
| State / side effect | 只变换传入值/生成产物，不直接落DB或SSH；持久化由调用方领域负责。 |
| Result / debug | 安全必须满足 HY2 组合 |
| Minimal verification | 按本函数明确行为选择最小验证；无固定单元/集成数量、覆盖率或形式 Gate。 |


## C13-F01 — `CreateOutbound(nodeID, input)`

| Field | Current contract |
|---|---|
| Owner | PM05 / Xray Domain & Protocol Model |
| Kind / points | service / 3 |
| Responsibility | 创建出站并生成 tag。 |
| Input | 传入配置值及明确修改参数；protocol/common/stream |
| Output | OutboundConfig |
| Caller / actor | C08-F07;C20-F05 |
| Calls | — |
| State / side effect | 只变换传入值/生成产物，不直接落DB或SSH；持久化由调用方领域负责。 |
| Result / debug | 默认 Freedom 存在且不可重复 tag；纯值操作，不持久化/不SSH；调用方经C10-F02/F03保存结果。 |
| Minimal verification | 按本函数明确行为选择最小验证；无固定单元/集成数量、覆盖率或形式 Gate。 |


## C13-F02 — `UpdateOutbound(nodeID, outboundID, patch)`

| Field | Current contract |
|---|---|
| Owner | PM05 / Xray Domain & Protocol Model |
| Kind / points | service / 3 |
| Responsibility | 修改地址、认证、stream。 |
| Input | 传入配置值及明确修改参数；patch |
| Output | OutboundConfig |
| Caller / actor | 中心编辑/复用调用方构造值，保存经/F03 |
| Calls | — |
| State / side effect | 只变换传入值/生成产物，不直接落DB或SSH；持久化由调用方领域负责。 |
| Result / debug | 更新引用检查；纯值操作，不持久化/不SSH；调用方经C10-F02/F03保存结果。 |
| Minimal verification | 按本函数明确行为选择最小验证；无固定单元/集成数量、覆盖率或形式 Gate。 |


## C13-F03 — `DeleteOutbound(nodeID, outboundID)`

| Field | Current contract |
|---|---|
| Owner | PM05 / Xray Domain & Protocol Model |
| Kind / points | service / 3 |
| Responsibility | 删除未被入站绑定的出站。 |
| Input | 传入配置值及明确修改参数；ID |
| Output | DeleteReport |
| Caller / actor | 中心编辑/复用调用方构造值，保存经/F03 |
| Calls | — |
| State / side effect | 只变换传入值/生成产物，不直接落DB或SSH；持久化由调用方领域负责。 |
| Result / debug | 被引用返回 OUTBOUND_IN_USE；纯值操作，不持久化/不SSH；调用方经C10-F02/F03保存结果。 |
| Minimal verification | 按本函数明确行为选择最小验证；无固定单元/集成数量、覆盖率或形式 Gate。 |


## C13-F04 — `DuplicateOutbound(nodeID, outboundID)`

| Field | Current contract |
|---|---|
| Owner | PM05 / Xray Domain & Protocol Model |
| Kind / points | service / 3 |
| Responsibility | 复制出站。 |
| Input | 传入配置值及明确修改参数；ID |
| Output | OutboundConfig |
| Caller / actor | 中心编辑/复用调用方构造值，保存经/F03 |
| Calls | — |
| State / side effect | 只变换传入值/生成产物，不直接落DB或SSH；持久化由调用方领域负责。 |
| Result / debug | 管理型 Relay 出站转为普通副本或禁止；纯值操作，不持久化/不SSH；调用方经C10-F02/F03保存结果。 |
| Minimal verification | 按本函数明确行为选择最小验证；无固定单元/集成数量、覆盖率或形式 Gate。 |


## C13-F05 — `BuildFreedomOutboundIR(outbound)`

| Field | Current contract |
|---|---|
| Owner | PM05 / Xray Domain & Protocol Model |
| Kind / points | pure_or_adapter / 2 |
| Responsibility | 支持 domainStrategy、redirect、fragment、noises、proxyProtocol、finalRules。 |
| Input | FreedomConfig |
| Output | OutboundIR |
| Caller / actor | C11-F04 |
| Calls | C13-F12 |
| State / side effect | 只变换传入值/生成产物，不直接落DB或SSH；持久化由调用方领域负责。 |
| Result / debug | 常用字段表单化，高级字段可 Raw |
| Minimal verification | 按本函数明确行为选择最小验证；无固定单元/集成数量、覆盖率或形式 Gate。 |


## C13-F06 — `BuildVLESSOutboundIR(outbound)`

| Field | Current contract |
|---|---|
| Owner | PM05 / Xray Domain & Protocol Model |
| Kind / points | pure_or_adapter / 2 |
| Responsibility | 生成落地/中转 VLESS 出站。 |
| Input | VLESS server/identity |
| Output | OutboundIR |
| Caller / actor | C11-F04 |
| Calls | C13-F12 |
| State / side effect | 只变换传入值/生成产物，不直接落DB或SSH；持久化由调用方领域负责。 |
| Result / debug | 要求加密组合满足 Relay 规则 |
| Minimal verification | 按本函数明确行为选择最小验证；无固定单元/集成数量、覆盖率或形式 Gate。 |


## C13-F07 — `BuildHysteria2OutboundIR(outbound)`

| Field | Current contract |
|---|---|
| Owner | PM05 / Xray Domain & Protocol Model |
| Kind / points | pure_or_adapter / 2 |
| Responsibility | version=2 + Hysteria transport/TLS/FinalMask。 |
| Input | HY2 address/port |
| Output | OutboundIR |
| Caller / actor | C11-F04 |
| Calls | C13-F12 |
| State / side effect | 只变换传入值/生成产物，不直接落DB或SSH；持久化由调用方领域负责。 |
| Result / debug | UDP 参数在 quicParams |
| Minimal verification | 按本函数明确行为选择最小验证；无固定单元/集成数量、覆盖率或形式 Gate。 |


## C13-F08 — `BuildWireGuardOutboundIR(outbound)`

| Field | Current contract |
|---|---|
| Owner | PM05 / Xray Domain & Protocol Model |
| Kind / points | pure_or_adapter / 2 |
| Responsibility | 生成 WireGuard 出站。 |
| Input | WG/WARP 配置 |
| Output | OutboundIR |
| Caller / actor | C11-F04 |
| Calls | C13-F12 |
| State / side effect | 只变换传入值/生成产物，不直接落DB或SSH；持久化由调用方领域负责。 |
| Result / debug | 支持 interface 与 reserved bytes |
| Minimal verification | 按本函数明确行为选择最小验证；无固定单元/集成数量、覆盖率或形式 Gate。 |


## C13-F09 — `BuildSocksOutboundIR(outbound)`

| Field | Current contract |
|---|---|
| Owner | PM05 / Xray Domain & Protocol Model |
| Kind / points | pure_or_adapter / 2 |
| Responsibility | 生成 SOCKS5 上游。 |
| Input | SOCKS server/auth |
| Output | OutboundIR |
| Caller / actor | C11-F04 |
| Calls | C13-F12 |
| State / side effect | 只变换传入值/生成产物，不直接落DB或SSH；持久化由调用方领域负责。 |
| Result / debug | UDP 支持由目标配置决定 |
| Minimal verification | 按本函数明确行为选择最小验证；无固定单元/集成数量、覆盖率或形式 Gate。 |


## C13-F10 — `BuildHTTPOutboundIR(outbound)`

| Field | Current contract |
|---|---|
| Owner | PM05 / Xray Domain & Protocol Model |
| Kind / points | pure_or_adapter / 2 |
| Responsibility | 生成 HTTP 上游。 |
| Input | HTTP server/auth |
| Output | OutboundIR |
| Caller / actor | C11-F04 |
| Calls | C13-F12 |
| State / side effect | 只变换传入值/生成产物，不直接落DB或SSH；持久化由调用方领域负责。 |
| Result / debug | 明确仅 TCP |
| Minimal verification | 按本函数明确行为选择最小验证；无固定单元/集成数量、覆盖率或形式 Gate。 |


## C13-F11 — `BuildBlackholeOutboundIR(outbound)`

| Field | Current contract |
|---|---|
| Owner | PM05 / Xray Domain & Protocol Model |
| Kind / points | pure_or_adapter / 2 |
| Responsibility | 生成阻断出站。 |
| Input | response type |
| Output | OutboundIR |
| Caller / actor | C11-F04 |
| Calls | C13-F12 |
| State / side effect | 只变换传入值/生成产物，不直接落DB或SSH；持久化由调用方领域负责。 |
| Result / debug | 用于手工绑定 |
| Minimal verification | 按本函数明确行为选择最小验证；无固定单元/集成数量、覆盖率或形式 Gate。 |


## C13-F12 — `ValidateOutboundCombination(outbound)`

| Field | Current contract |
|---|---|
| Owner | PM05 / Xray Domain & Protocol Model |
| Kind / points | pure_or_adapter / 2 |
| Responsibility | 协议/transport/security/FinalMask 检查。 |
| Input | 出站对象 |
| Output | ValidationReport |
| Caller / actor | C13-F05;C13-F06;C13-F07;C13-F08;C13-F09;C13-F10;C13-F11 |
| Calls | — |
| State / side effect | 只变换传入值/生成产物，不直接落DB或SSH；持久化由调用方领域负责。 |
| Result / debug | 错误路径返回 UI |
| Minimal verification | 按本函数明确行为选择最小验证；无固定单元/集成数量、覆盖率或形式 Gate。 |


## C14-F01 — `CreateTransport(kind)`

| Field | Current contract |
|---|---|
| Owner | PM06 / Xray Stream, Security & Compiler |
| Kind / points | service / 3 |
| Responsibility | 生成该类型默认值。 |
| Input | raw/xhttp/ws/grpc/hysteria |
| Output | TransportConfig |
| Caller / actor | Xray compiler |
| Calls | — |
| State / side effect | 只变换传入值/生成产物，不直接落DB或SSH；持久化由调用方领域负责。 |
| Result / debug | 默认值参考目标 Xray/3x-ui |
| Minimal verification | 按本函数明确行为选择最小验证；无固定单元/集成数量、覆盖率或形式 Gate。 |


## C14-F02 — `UpdateTransport(config, patch)`

| Field | Current contract |
|---|---|
| Owner | PM06 / Xray Stream, Security & Compiler |
| Kind / points | service / 3 |
| Responsibility | 修改字段。 |
| Input | Transport patch |
| Output | TransportConfig |
| Caller / actor | Xray compiler |
| Calls | — |
| State / side effect | 只变换传入值/生成产物，不直接落DB或SSH；持久化由调用方领域负责。 |
| Result / debug | 类型切换时保留独立草稿缓存可由 UI 实现 |
| Minimal verification | 按本函数明确行为选择最小验证；无固定单元/集成数量、覆盖率或形式 Gate。 |


## C14-F03 — `ValidateTransport(kind, config)`

| Field | Current contract |
|---|---|
| Owner | PM06 / Xray Stream, Security & Compiler |
| Kind / points | pure_or_adapter / 2 |
| Responsibility | 范围、互斥、必填检查。 |
| Input | 类型与配置 |
| Output | ValidationReport |
| Caller / actor | C14-F04;C14-F05;C14-F06;C14-F07;C14-F08 |
| Calls | — |
| State / side effect | 只变换传入值/生成产物，不直接落DB或SSH；持久化由调用方领域负责。 |
| Result / debug | 如 XMUX maxConcurrency/maxConnections 互斥 |
| Minimal verification | 按本函数明确行为选择最小验证；无固定单元/集成数量、覆盖率或形式 Gate。 |


## C14-F04 — `RenderRawSettings(config)`

| Field | Current contract |
|---|---|
| Owner | PM06 / Xray Stream, Security & Compiler |
| Kind / points | pure_or_adapter / 2 |
| Responsibility | header none/http、request/response。 |
| Input | RawConfig |
| Output | JSON object |
| Caller / actor | C17-F02;C17-F03 |
| Calls | C14-F03 |
| State / side effect | 只变换传入值/生成产物，不直接落DB或SSH；持久化由调用方领域负责。 |
| Result / debug | 不混入 sockopt |
| Minimal verification | 按本函数明确行为选择最小验证；无固定单元/集成数量、覆盖率或形式 Gate。 |


## C14-F05 — `RenderXHTTPSettings(config, side)`

| Field | Current contract |
|---|---|
| Owner | PM06 / Xray Stream, Security & Compiler |
| Kind / points | pure_or_adapter / 4 |
| Responsibility | 输出对应 xhttpSettings；过滤 UI-only 字段。 |
| Input | XHTTP + inbound/outbound |
| Output | JSON object |
| Caller / actor | C17-F02;C17-F03 |
| Calls | C14-F03 |
| State / side effect | 只变换传入值/生成产物，不直接落DB或SSH；持久化由调用方领域负责。 |
| Result / debug | 区分 inbound/outbound-only 字段 |
| Minimal verification | 按本函数明确行为选择最小验证；无固定单元/集成数量、覆盖率或形式 Gate。 |


## C14-F06 — `RenderWebSocketSettings(config)`

| Field | Current contract |
|---|---|
| Owner | PM06 / Xray Stream, Security & Compiler |
| Kind / points | pure_or_adapter / 2 |
| Responsibility | path、host、headers、heartbeatPeriod、acceptProxyProtocol。 |
| Input | WS config |
| Output | JSON object |
| Caller / actor | C17-F02;C17-F03 |
| Calls | C14-F03 |
| State / side effect | 只变换传入值/生成产物，不直接落DB或SSH；持久化由调用方领域负责。 |
| Result / debug | headers 往返不丢失 |
| Minimal verification | 按本函数明确行为选择最小验证；无固定单元/集成数量、覆盖率或形式 Gate。 |


## C14-F07 — `RenderGRPCSettings(config)`

| Field | Current contract |
|---|---|
| Owner | PM06 / Xray Stream, Security & Compiler |
| Kind / points | pure_or_adapter / 2 |
| Responsibility | serviceName、authority、multiMode。 |
| Input | gRPC config |
| Output | JSON object |
| Caller / actor | C17-F02;C17-F03 |
| Calls | C14-F03 |
| State / side effect | 只变换传入值/生成产物，不直接落DB或SSH；持久化由调用方领域负责。 |
| Result / debug | 保留版本支持的高级字段 |
| Minimal verification | 按本函数明确行为选择最小验证；无固定单元/集成数量、覆盖率或形式 Gate。 |


## C14-F08 — `RenderHysteriaSettings(config, side)`

| Field | Current contract |
|---|---|
| Owner | PM06 / Xray Stream, Security & Compiler |
| Kind / points | pure_or_adapter / 2 |
| Responsibility | version=2、auth、udpIdleTimeout、masquerade。 |
| Input | Hysteria config |
| Output | JSON object |
| Caller / actor | C17-F02;C17-F03 |
| Calls | C14-F03 |
| State / side effect | 只变换传入值/生成产物，不直接落DB或SSH；持久化由调用方领域负责。 |
| Result / debug | Inbound users 可覆盖共享 auth |
| Minimal verification | 按本函数明确行为选择最小验证；无固定单元/集成数量、覆盖率或形式 Gate。 |


## C14-F09 — `TransportCapabilities(kind, xrayVersion)`

| Field | Current contract |
|---|---|
| Owner | PM06 / Xray Stream, Security & Compiler |
| Kind / points | service / 3 |
| Responsibility | 决定字段是否展示/编译。 |
| Input | 类型/版本 |
| Output | CapabilitySet |
| Caller / actor | Xray compiler |
| Calls | — |
| State / side effect | 只变换传入值/生成产物，不直接落DB或SSH；持久化由调用方领域负责。 |
| Result / debug | 版本变化集中处理 |
| Minimal verification | 按本函数明确行为选择最小验证；无固定单元/集成数量、覆盖率或形式 Gate。 |


## C15-F01 — `CreateSecurity(kind)`

| Field | Current contract |
|---|---|
| Owner | PM06 / Xray Stream, Security & Compiler |
| Kind / points | service / 3 |
| Responsibility | 生成默认设置。 |
| Input | none/tls/reality |
| Output | SecurityConfig |
| Caller / actor | Xray compiler and certificate UI |
| Calls | — |
| State / side effect | 只变换传入值/生成产物，不直接落DB或SSH；持久化由调用方领域负责。 |
| Result / debug | None 不产生 settings |
| Minimal verification | 按本函数明确行为选择最小验证；无固定单元/集成数量、覆盖率或形式 Gate。 |


## C15-F02 — `ValidateSecurity(config, protocol, transport, side)`

| Field | Current contract |
|---|---|
| Owner | PM06 / Xray Stream, Security & Compiler |
| Kind / points | pure_or_adapter / 2 |
| Responsibility | 检查可用组合和客户端/服务端字段。 |
| Input | 安全与组合 |
| Output | ValidationReport |
| Caller / actor | C15-F03;C15-F04 |
| Calls | — |
| State / side effect | 只变换传入值/生成产物，不直接落DB或SSH；持久化由调用方领域负责。 |
| Result / debug | 不自动降级为 none |
| Minimal verification | 按本函数明确行为选择最小验证；无固定单元/集成数量、覆盖率或形式 Gate。 |


## C15-F03 — `RenderTLSSettings(config, side)`

| Field | Current contract |
|---|---|
| Owner | PM06 / Xray Stream, Security & Compiler |
| Kind / points | pure_or_adapter / 2 |
| Responsibility | 生成 tlsSettings。 |
| Input | TLS config |
| Output | JSON object |
| Caller / actor | C17-F02;C17-F03 |
| Calls | C15-F02 |
| State / side effect | 只变换传入值/生成产物，不直接落DB或SSH；持久化由调用方领域负责。 |
| Result / debug | 证书路径与客户端 allowInsecure 分开 |
| Minimal verification | 按本函数明确行为选择最小验证；无固定单元/集成数量、覆盖率或形式 Gate。 |


## C15-F04 — `RenderRealitySettings(config, side)`

| Field | Current contract |
|---|---|
| Owner | PM06 / Xray Stream, Security & Compiler |
| Kind / points | pure_or_adapter / 2 |
| Responsibility | 生成 realitySettings。 |
| Input | Reality config |
| Output | JSON object |
| Caller / actor | C17-F02;C17-F03 |
| Calls | C15-F02 |
| State / side effect | 只变换传入值/生成产物，不直接落DB或SSH；持久化由调用方领域负责。 |
| Result / debug | 服务端/客户端字段各自过滤 |
| Minimal verification | 按本函数明确行为选择最小验证；无固定单元/集成数量、覆盖率或形式 Gate。 |


## C15-F05 — `GenerateRealityKeyPair()`

| Field | Current contract |
|---|---|
| Owner | PM06 / Xray Stream, Security & Compiler |
| Kind / points | service / 3 |
| Responsibility | 中心本地生成REALITY密钥对；由表单正常保存。 |
| Input | 无 |
| Output | KeyPair |
| Caller / actor | Xray compiler and certificate UI |
| Calls | — |
| State / side effect | 只变换传入值/生成产物，不直接落DB或SSH；持久化由调用方领域负责。 |
| Result / debug | 中心本地生成；表单经C10-F02保存，不SSH、不在helper落库。 |
| Minimal verification | 按本函数明确行为选择最小验证；无固定单元/集成数量、覆盖率或形式 Gate。 |


## C15-F06 — `GenerateRealityShortID()`

| Field | Current contract |
|---|---|
| Owner | PM06 / Xray Stream, Security & Compiler |
| Kind / points | service / 3 |
| Responsibility | 生成有效 shortId。 |
| Input | 无 |
| Output | string |
| Caller / actor | Xray compiler and certificate UI |
| Calls | — |
| State / side effect | 只变换传入值/生成产物，不直接落DB或SSH；持久化由调用方领域负责。 |
| Result / debug | UI 可重新生成 |
| Minimal verification | 按本函数明确行为选择最小验证；无固定单元/集成数量、覆盖率或形式 Gate。 |


## C15-F07 — `BindCertificate(securityID, certProfileID)`

| Field | Current contract |
|---|---|
| Owner | PM06 / Xray Stream, Security & Compiler |
| Kind / points | service / 3 |
| Responsibility | 引用节点证书路径策略。 |
| Input | TLS 与证书 |
| Output | SecurityConfig |
| Caller / actor | Xray compiler and certificate UI |
| Calls | — |
| State / side effect | 只变换传入值/生成产物，不直接落DB或SSH；持久化由调用方领域负责。 |
| Result / debug | REALITY 不需要证书 |
| Minimal verification | 按本函数明确行为选择最小验证；无固定单元/集成数量、覆盖率或形式 Gate。 |


## C15-F08 — `RenderVLESSEncryption(protocolConfig, side)`

| Field | Current contract |
|---|---|
| Owner | PM06 / Xray Stream, Security & Compiler |
| Kind / points | pure_or_adapter / 2 |
| Responsibility | 在协议 settings/client link 层输出。 |
| Input | VLESS decryption/encryption/flow |
| Output | JSON fields |
| Caller / actor | C17-F02;C17-F03 |
| Calls | — |
| State / side effect | 只变换传入值/生成产物，不直接落DB或SSH；持久化由调用方领域负责。 |
| Result / debug | 不得写到 stream security |
| Minimal verification | 按本函数明确行为选择最小验证；无固定单元/集成数量、覆盖率或形式 Gate。 |


## C16-F01 — `NormalizeSockopt(config)`

| Field | Current contract |
|---|---|
| Owner | PM06 / Xray Stream, Security & Compiler |
| Kind / points | pure_or_adapter / 2 |
| Responsibility | 将 0/空值按 wire 规则省略。 |
| Input | Sockopt |
| Output | Sockopt |
| Caller / actor | C16-F03 |
| Calls | — |
| State / side effect | 只变换传入值/生成产物，不直接落DB或SSH；持久化由调用方领域负责。 |
| Result / debug | 不把文档示例值强制写入所有配置 |
| Minimal verification | 按本函数明确行为选择最小验证；无固定单元/集成数量、覆盖率或形式 Gate。 |


## C16-F02 — `ValidateSockopt(config)`

| Field | Current contract |
|---|---|
| Owner | PM06 / Xray Stream, Security & Compiler |
| Kind / points | pure_or_adapter / 2 |
| Responsibility | 检查 enum、范围和 HE 前置条件。 |
| Input | Sockopt |
| Output | ValidationReport |
| Caller / actor | C16-F03 |
| Calls | — |
| State / side effect | 只变换传入值/生成产物，不直接落DB或SSH；持久化由调用方领域负责。 |
| Result / debug | Happy Eyeballs + AsIs 返回错误/提示 |
| Minimal verification | 按本函数明确行为选择最小验证；无固定单元/集成数量、覆盖率或形式 Gate。 |


## C16-F03 — `RenderSockopt(config)`

| Field | Current contract |
|---|---|
| Owner | PM06 / Xray Stream, Security & Compiler |
| Kind / points | pure_or_adapter / 2 |
| Responsibility | 输出完整 sockopt。 |
| Input | Sockopt |
| Output | JSON object |
| Caller / actor | C17-F02;C17-F03 |
| Calls | C16-F01;C16-F02 |
| State / side effect | 只变换传入值/生成产物，不直接落DB或SSH；持久化由调用方领域负责。 |
| Result / debug | 保留 customSockopt |
| Minimal verification | 按本函数明确行为选择最小验证；无固定单元/集成数量、覆盖率或形式 Gate。 |


## C16-F04 — `NormalizeHappyEyeballs(config)`

| Field | Current contract |
|---|---|
| Owner | PM06 / Xray Stream, Security & Compiler |
| Kind / points | pure_or_adapter / 2 |
| Responsibility | 默认 tryDelayMs/interleave/maxConcurrentTry。 |
| Input | HE config |
| Output | HE config |
| Caller / actor | Xray compiler |
| Calls | — |
| State / side effect | 只变换传入值/生成产物，不直接落DB或SSH；持久化由调用方领域负责。 |
| Result / debug | 明确 prioritizeIPv6 |
| Minimal verification | 按本函数明确行为选择最小验证；无固定单元/集成数量、覆盖率或形式 Gate。 |


## C16-F05 — `ValidateFinalMask(config, transport)`

| Field | Current contract |
|---|---|
| Owner | PM06 / Xray Stream, Security & Compiler |
| Kind / points | pure_or_adapter / 2 |
| Responsibility | TCP/UDP mask 类型、QUIC 参数范围。 |
| Input | FinalMask |
| Output | ValidationReport |
| Caller / actor | C16-F06 |
| Calls | — |
| State / side effect | 只变换传入值/生成产物，不直接落DB或SSH；持久化由调用方领域负责。 |
| Result / debug | 非 QUIC transport 也可按 Xray 能力允许部分 mask |
| Minimal verification | 按本函数明确行为选择最小验证；无固定单元/集成数量、覆盖率或形式 Gate。 |


## C16-F06 — `RenderFinalMask(config)`

| Field | Current contract |
|---|---|
| Owner | PM06 / Xray Stream, Security & Compiler |
| Kind / points | pure_or_adapter / 4 |
| Responsibility | 输出 tcp/udp masks 和 quicParams。 |
| Input | FinalMask |
| Output | JSON object |
| Caller / actor | C17-F02;C17-F03 |
| Calls | C16-F05 |
| State / side effect | 只变换传入值/生成产物，不直接落DB或SSH；持久化由调用方领域负责。 |
| Result / debug | 空数组省略 |
| Minimal verification | 按本函数明确行为选择最小验证；无固定单元/集成数量、覆盖率或形式 Gate。 |


## C16-F07 — `ValidateXMUX(config)`

| Field | Current contract |
|---|---|
| Owner | PM06 / Xray Stream, Security & Compiler |
| Kind / points | pure_or_adapter / 2 |
| Responsibility | maxConcurrency/maxConnections 互斥。 |
| Input | XMUX |
| Output | ValidationReport |
| Caller / actor | C16-F08 |
| Calls | — |
| State / side effect | 只变换传入值/生成产物，不直接落DB或SSH；持久化由调用方领域负责。 |
| Result / debug | 范围字符串原样保留 |
| Minimal verification | 按本函数明确行为选择最小验证；无固定单元/集成数量、覆盖率或形式 Gate。 |


## C16-F08 — `RenderXMUX(config)`

| Field | Current contract |
|---|---|
| Owner | PM06 / Xray Stream, Security & Compiler |
| Kind / points | pure_or_adapter / 2 |
| Responsibility | 作为 XHTTP 子对象输出。 |
| Input | XMUX |
| Output | JSON object |
| Caller / actor | C17-F02;C17-F03 |
| Calls | C16-F07 |
| State / side effect | 只变换传入值/生成产物，不直接落DB或SSH；持久化由调用方领域负责。 |
| Result / debug | UI-only enableXmux 移除 |
| Minimal verification | 按本函数明确行为选择最小验证；无固定单元/集成数量、覆盖率或形式 Gate。 |


## C16-F09 — `RenderMux(config)`

| Field | Current contract |
|---|---|
| Owner | PM06 / Xray Stream, Security & Compiler |
| Kind / points | pure_or_adapter / 2 |
| Responsibility | 生成 outbound mux。 |
| Input | Mux/XUDP config |
| Output | JSON object |
| Caller / actor | C17-F03 |
| Calls | — |
| State / side effect | 只变换传入值/生成产物，不直接落DB或SSH；持久化由调用方领域负责。 |
| Result / debug | XUDP 策略按版本能力 |
| Minimal verification | 按本函数明确行为选择最小验证；无固定单元/集成数量、覆盖率或形式 Gate。 |


## C16-F10 — `CapabilityForAdvancedField(field, version)`

| Field | Current contract |
|---|---|
| Owner | PM06 / Xray Stream, Security & Compiler |
| Kind / points | service / 3 |
| Responsibility | 控制 UI 与编译。 |
| Input | 字段与 Xray 版本 |
| Output | bool/reason |
| Caller / actor | Xray compiler |
| Calls | — |
| State / side effect | 只变换传入值/生成产物，不直接落DB或SSH；持久化由调用方领域负责。 |
| Result / debug | Debug 页可查看能力矩阵 |
| Minimal verification | 按本函数明确行为选择最小验证；无固定单元/集成数量、覆盖率或形式 Gate。 |


## C17-F01 — `CompileNode(input CompileInput) (CompiledNode, error)`

| Field | Current contract |
|---|---|
| Owner | PM06 / Xray Stream, Security & Compiler |
| Kind / points | orchestrator / 5 |
| Responsibility | 装配真实 compiler 片段，前置管理 API rule，patch 后核对 final identity maps；同次 neutral/final JSON 交 F10，返回 trace 给 C10-F06，错误零产物。 |
| Input | CompileInput{Node xraymodel.NodeIR, ClientStatIdentities []ClientStatIdentity, CoreType, TargetVersion, APIAddress, RawPatchPresent, RawPatch}；Node来自同次BuildNodeIR，其他字段由caller显式冻结；完整合同见PM06 workers/c17-f01-compile-node.md |
| Output | CompiledNode{NodeID, CoreType, TargetVersion, APIAddress, Config, JSON, ClientIdentities, InboundBindings, OutboundIdentities, Warnings, Validation, Trace}；当前实现支持xray 26.7.28（非产品永久版本限制），不伪造字段来源/运行成功 |
| Caller / actor | C10-F06 |
| Calls | C17-F02;C17-F03;C17-F04;C17-F05;C17-F06;C17-F07;C17-F08;C17-F10 |
| State / side effect | 只变换传入值/生成产物，不直接落DB或SSH；持久化由调用方领域负责。 |
| Result / debug | 区分未提供 patch 与 JSON null；传 C17-F07 同次 JSON/APIAddress/CompiledInbounds；传播 trace 错误，不将 trace 当 applied maps，不伪造字段来源。 |
| Minimal verification | 按本函数明确行为选择最小验证；无固定单元/集成数量、覆盖率或形式 Gate。 |


## C17-F02 — `CompileInbounds(inputs []inbound.InboundIR, identities []ClientStatIdentity) (CompiledInbounds, error)`

| Field | Current contract |
|---|---|
| Owner | PM06 / Xray Stream, Security & Compiler |
| Kind / points | service / 4 |
| Responsibility | 逐入站按 ClientIR.ID 精确连接显式持久统计身份，复用 typed renderer，在同次编译中产生 JSON 与实际身份/成员映射；保留调用方输入和展示 label。 |
| Input | typed InboundIR 列表；ClientStatIdentity{ClientID, XrayUserStatIdentity}，由调用方从同次冻结完整 PM04 记录投影；生产 PM17 CompilePreview 在同一事务读 Document、bindings、完整凭据与统计身份，C09-F08 仅为独立无凭据视图；Compiler 不读取 DB、不从 label/UUID 生成身份。 |
| Output | CompiledInbounds{JSON, ClientIdentities, InboundBindings}；JSON 为 []map[string]any，client 映射为 ClientID/CoreEmail 且去重，binding 为 InboundID/Tag/实际 Core Protocol/ClientIDs，均按实际编译顺序。 |
| Caller / actor | C17-F01 |
| Calls | C14-F04;C14-F05;C14-F06;C14-F07;C14-F08;C15-F03;C15-F04;C15-F08;C16-F03;C16-F06;C16-F08 |
| State / side effect | 只变换传入值/生成产物，不直接落 DB 或 SSH；产物不证明节点 applied，持久化由调用方领域负责。 |
| Result / debug | 错误包含 inbound_id；缺所需身份/tag、矛盾映射或 renderer 失败均返回零产物，不 fallback/生成/静默跳过。跨入站同 client 使用身份原值；case-fold 冲突只限制同一 VLESS 入站实际用户。 |
| Minimal verification | 真实 PM04 repository/view → typed inbound → 本次产物；跨入站身份一致、label 独立、输入不变、失败零产物；VLESS/HY2 官方 26.7.28 配置检查，返回 CoreEmail/Tag 驱动 N06-F06→N04-F08 后目标新认证失效而控制用户/未选入站保持。 |


## C17-F03 — `CompileOutbounds(ir)`

| Field | Current contract |
|---|---|
| Owner | PM06 / Xray Stream, Security & Compiler |
| Kind / points | service / 4 |
| Responsibility | 逐出站编译。 |
| Input | OutboundIR 列表 |
| Output | []JSON |
| Caller / actor | C17-F01 |
| Calls | C14-F04;C14-F05;C14-F06;C14-F07;C14-F08;C15-F03;C15-F04;C15-F08;C16-F03;C16-F06;C16-F08;C16-F09 |
| State / side effect | 只变换传入值/生成产物，不直接落DB或SSH；持久化由调用方领域负责。 |
| Result / debug | 保证唯一 tag |
| Minimal verification | 按本函数明确行为选择最小验证；无固定单元/集成数量、覆盖率或形式 Gate。 |


## C17-F04 — `CompileMinimalRouting(ir)`

| Field | Current contract |
|---|---|
| Owner | PM06 / Xray Stream, Security & Compiler |
| Kind / points | service / 4 |
| Responsibility | 仅生成 inboundTag -> outboundTag 规则。 |
| Input | 入站默认出站映射 |
| Output | routing JSON |
| Caller / actor | C17-F01 |
| Calls | — |
| State / side effect | 只变换传入值/生成产物，不直接落DB或SSH；持久化由调用方领域负责。 |
| Result / debug | 不提供用户通用路由 |
| Minimal verification | 按本函数明确行为选择最小验证；无固定单元/集成数量、覆盖率或形式 Gate。 |


## C17-F05 — `CompilePolicyStats(ir)`

| Field | Current contract |
|---|---|
| Owner | PM06 / Xray Stream, Security & Compiler |
| Kind / points | service / 4 |
| Responsibility | 打开 inbound/outbound/user uplink/downlink 统计。 |
| Input | 流量/用户 level |
| Output | policy/stats JSON |
| Caller / actor | C17-F01 |
| Calls | — |
| State / side effect | 只变换传入值/生成产物，不直接落DB或SSH；持久化由调用方领域负责。 |
| Result / debug | Agent 所需统计必须完整 |
| Minimal verification | 按本函数明确行为选择最小验证；无固定单元/集成数量、覆盖率或形式 Gate。 |


## C17-F06 — `CompileLocalAPI(address string) (CompiledLocalAPI, error)`

| Field | Current contract |
|---|---|
| Owner | PM06 / Xray Stream, Security & Compiler |
| Kind / points | service / 4 |
| Responsibility | 使用显式 Core loopback API 地址生成管理 API 配置；不猜默认端口、不 SSH。 |
| Input | 显式 loopback host:port；IPv4/IPv6 或 localhost，端口 1..65535。 |
| Output | CompiledLocalAPI{API, Inbound, Rule}，各为 map[string]any；StatsService/HandlerService、TCP dokodemo-door 入站和到 API 的 field rule，内部 tag 为 xui-api。 |
| Caller / actor | C17-F01 |
| Calls | — |
| State / side effect | 只变换传入值/生成产物，不直接落 DB 或 SSH；不读取环境、不启停 Core；持久化由调用方领域负责。 |
| Result / debug | 非法地址返回错误和零产物；原输入不变。总装配调用方保留内部 tag 并将 API rule 置于业务规则之前，最终配置冲突检查由 C17-F01 负责。 |
| Minimal verification | 显式 IPv4/IPv6/localhost 与必要非法地址；官方 Xray 26.7.28 加载真实片段及已交付 compiler 产物，在显式 endpoint 访问 StatsService counter 与 HandlerService 用户列表/移除。 |


## C17-F07 — `ApplyRawPatch(config RawPatchConfig, patch any) (map[string]any, error)`

| Field | Current contract |
|---|---|
| Owner | PM06 / Xray Stream, Security & Compiler |
| Kind / points | service / 3 |
| Responsibility | 唯一 RFC7396 合并后校验必需管理 API、统计和已批准不可由高级配置改写的中心 managed 身份关系。 |
| Input | RawPatchConfig{JSON any, APIAddress string, Inbounds CompiledInbounds}：同次已装配 JSON、显式 Core endpoint 与 C17-F02 原产物；patch 为 JSON 可序列化值，nil 为 JSON null。 |
| Output | 独立 UseNumber JSON object；不输出 final maps；缺省 patch 由 caller 明确表示并跳过调用。 |
| Caller / actor | C17-F01 |
| Calls | C11-F07 |
| State / side effect | 只变换传入值/生成产物，不直接落DB或SSH；持久化由调用方领域负责。 |
| Result / debug | 唯一 ir.MergeRawPatch；保留内部 xui-api 端点/首条路由/两服务、系统和实际用户level统计、managed tag/protocol/成员/credential→email关系；允许无冲突高级字段。错误含字段path且返回nil，输入不变，不静默修复。 |
| Minimal verification | 按本函数明确行为选择最小验证；无固定单元/集成数量、覆盖率或形式 Gate。 |


## C17-F08 — `RenderCanonicalJSON(config)`

| Field | Current contract |
|---|---|
| Owner | PM06 / Xray Stream, Security & Compiler |
| Kind / points | pure_or_adapter / 2 |
| Responsibility | 稳定缩进与键顺序（可选）。 |
| Input | JSON tree |
| Output | []byte |
| Caller / actor | C17-F01 |
| Calls | — |
| State / side effect | 只变换传入值/生成产物，不直接落DB或SSH；持久化由调用方领域负责。 |
| Result / debug | 便于 Diff |
| Minimal verification | 按本函数明确行为选择最小验证；无固定单元/集成数量、覆盖率或形式 Gate。 |


## C17-F09 — `BuildDeploymentBundle(revisionID string, compiled CompiledNode, policy json.RawMessage) (*bundle.Bundle, error)`

| Field | Current contract |
|---|---|
| Owner | PM06 / Xray Stream, Security & Compiler |
| Kind / points | pure_or_adapter / 8 |
| Responsibility | 通过现有 NewBundle/AddComponent 组装 Bundle v2 JSON 容器；schema 固定 v2，node/Core/version 来自同次 compiled，直接复用 final JSON 与 caller 显式 opaque policy。 |
| Input | revisionID string、CompiledNode、policy json.RawMessage；PM07 从同一 NodeRevision.RevisionID/Frozen.Compiled 投影，不让 compiler import controller/drafts。 |
| Output | *bundle.Bundle, error；错误返回 nil Bundle 并保留 provider cause。 |
| Caller / actor | C19-F01 |
| Calls | — |
| State / side effect | 纯组装，不读 DB/SSH、不生成 ID、不重编译或调用 RenderCanonicalJSON、不保存状态。 |
| Result / debug | core-neutral metadata 与 core-config/traffic-policy 组件；core/config.json 是既有 Node ExtractBundle 路径，不是 tar/zip。nil policy 仅表示未提供；非 nil JSON 由 AddComponent 校验，不解释策略或补默认，不授权缺所需策略部署。 |
| Minimal verification | 真实 CompileFrozen→CreateRevision 返回值→builder→wire roundtrip→InspectBundle/ExtractBundle；核 ID/node/Core/version/final JSON 与 policy 原值、nil policy 和非法 JSON 零产物。collection policy 仅证明 opaque 传输，不代表完整额度/资格/Apply。 |


## C17-F10 — `BuildCompileTrace(node ir.NodeIR, config map[string]any) (TraceMap, error)`

| Field | Current contract |
|---|---|
| Owner | PM06 / Xray Stream, Security & Compiler |
| Kind / points | pure_or_adapter / 4 |
| Responsibility | 按传入 IR 的稳定对象身份定位最终 JSON 中真实对象位置，不用 IR 下标猜测。 |
| Input | 同次 ir.NodeIR（resolved Clients 与 Identity）及最终配置 map[string]any；支持现有 compiler 片段数组和 patch 后 JSON 数组。 |
| Output | TraceMap：map[string]map[string][]string，kind 为 node/inbound/outbound/client，stable ID 对应 RFC6901 JSON Pointer 数组；node 根路径为空字符串，同一 client 可对应多个入站路径。 |
| Caller / actor | C17-F01 |
| Calls | — |
| State / side effect | 只读传入值；不重新编译、不生成身份、不改输入或 DB/SSH。 |
| Result / debug | 入/出站以 tag 和 Core protocol 匹配；client 按所属入站和 resolved UUID/HY2 auth 匹配实际有效 clients/users，不用展示 email。缺失或歧义返回含 object_type/object_id/path 的 DomainError 及 nil trace，凭据不进入结果或错误。只报告对象位置，不伪造 raw-only/API/profile 字段来源或 applied identity maps。 |
| Minimal verification | 真实 IR builder/编译片段与最终 patch -> trace；重排/额外对象后路径解析正确，VLESS/HY2及跨入站client、缺失/歧义nil、输入不变。 |


## C18-F01 — `ListConfiguredXrayVersions()`

| Field | Current contract |
|---|---|
| Owner | PM07 / Controller Deployment & Push Planning |
| Kind / points | service / 3 |
| Responsibility | 列出已缓存/常用版本。 |
| Input | 无 |
| Output | []CoreVersion |
| Caller / actor | C02-F01 |
| Calls | — |
| State / side effect | 仅操作本Function明确职责对应的领域状态或注入依赖；路径ownership见active_module_map。 |
| Result / debug | 允许手工输入版本 |
| Minimal verification | 按本函数明确行为选择最小验证；无固定单元/集成数量、覆盖率或形式 Gate。 |


## C18-F02 — `FetchOfficialVersionList()`

| Field | Current contract |
|---|---|
| Owner | PM07 / Controller Deployment & Push Planning |
| Kind / points | service / 3 |
| Responsibility | 供 UI 刷新版本列表。 |
| Input | 官方 release 地址 |
| Output | []CoreVersion |
| Caller / actor | C02-F01 |
| Calls | — |
| State / side effect | 仅操作本Function明确职责对应的领域状态或注入依赖；路径ownership见active_module_map。 |
| Result / debug | 失败不影响已有版本 |
| Minimal verification | 按本函数明确行为选择最小验证；无固定单元/集成数量、覆盖率或形式 Gate。 |


## C18-F03 — `CreateCoreInstallPlan(nodeID, version)`

| Field | Current contract |
|---|---|
| Owner | PM07 / Controller Deployment & Push Planning |
| Kind / points | service / 3 |
| Responsibility | 决定安装或复用二进制。 |
| Input | 节点/Core版本 |
| Output | CoreInstallPlan |
| Caller / actor | C18-F04 |
| Calls | — |
| State / side effect | 仅操作本Function明确职责对应的领域状态或注入依赖；路径ownership见active_module_map。 |
| Result / debug | P0只支持Xray；安装不等于应用配置。 |
| Minimal verification | 按本函数明确行为选择最小验证；无固定单元/集成数量、覆盖率或形式 Gate。 |


## C18-F04 — `InstallVersion(nodeID, version)`

| Field | Current contract |
|---|---|
| Owner | PM07 / Controller Deployment & Push Planning |
| Kind / points | service / 3 |
| Responsibility | 调用远端 xnode 安装。 |
| Input | 节点/Core版本 |
| Output | Task |
| Caller / actor | C02-F34 |
| Calls | C05-F05;C18-F03 |
| State / side effect | 仅操作本Function明确职责对应的领域状态或注入依赖；路径ownership见active_module_map。 |
| Result / debug | 下载官方版本；当前使用版本不得被删除；运行配置由显式Push应用。 |
| Minimal verification | 按本函数明确行为选择最小验证；无固定单元/集成数量、覆盖率或形式 Gate。 |


## C18-F07 — `GetRunningConfigState(nodeID)`

| Field | Current contract |
|---|---|
| Owner | PM07 / Controller Deployment & Push Planning |
| Kind / points | service / 3 |
| Responsibility | 探测实际运行配置标识、Core版本与运行结果。 |
| Input | node_id |
| Output | RunningConfigState |
| Caller / actor | C02-F33 |
| Calls | C05-F04 |
| State / side effect | 仅操作本Function明确职责对应的领域状态或注入依赖；路径ownership见active_module_map。 |
| Result / debug | 探测实际运行配置标识、Core版本与运行结果。 |
| Minimal verification | 按本函数明确行为选择最小验证；无固定单元/集成数量、覆盖率或形式 Gate。 |


## C18-F08 — `DeleteUnusedVersion(nodeID, version)`

| Field | Current contract |
|---|---|
| Owner | PM07 / Controller Deployment & Push Planning |
| Kind / points | service / 3 |
| Responsibility | 删除当前运行配置未使用的Core版本。 |
| Input | 版本 |
| Output | Task |
| Caller / actor | C02-F01 |
| Calls | C05-F04 |
| State / side effect | 仅操作本Function明确职责对应的领域状态或注入依赖；路径ownership见active_module_map。 |
| Result / debug | 使用中返回 conflict |
| Minimal verification | 按本函数明确行为选择最小验证；无固定单元/集成数量、覆盖率或形式 Gate。 |


## C19-F01 — `PrepareDeployment(nodeID, draftID)`

| Field | Current contract |
|---|---|
| Owner | PM07 / Controller Deployment & Push Planning |
| Kind / points | service / 3 |
| Responsibility | 完整 F01 仍需 Validate、Compile、CreateRevision、BuildBundle。#1474 已交四字段 `BuildCollectionBundle`；#1494 已交 `BuildMatchedPolicyBundle` 薄子片：同次已持久 revision 的 Compiled 经 PM10 真实资格/完整策略、既有 `MarshalJSON`、PM06 `BuildDeploymentBundle` 组装匹配 Core+policy。 |
| Input | 完整目标为中心已保存配置及本次身份/策略输入。#1474 为 caller 已持久 `NodeRevision{RevisionID,Frozen.Compiled}` 与显式 `NodeQuotaPolicy`；#1494 新入口另收显式 ctx/now 与真实 PM10 ClientEligibilityReader，不回读最新 Draft/身份补 maps。 |
| Output | 完整目标为 DeploymentPlan。#1474 返回四字段 collection Bundle v2；#1494 新入口返回同一 revision/node/Core/version、final Core JSON 与七字段匹配策略（原 mode/三组原序 final maps + A bytes、B 资格、入站协议/成员）的现有 Bundle v2；不含实际 applied。 |
| Caller / actor | C19-F04 |
| Calls | C10-F05;C10-F06;C10-F08;C17-F09;C23-F09 |
| State / side effect | 两入口均薄装配，不读写 DB/SSH/Node、不生成 ID 或重编译；revision 已由 caller 持久。#1494 使用外部真实资格 reader，不建第二真相/额外事务。完整 Prepare/Push/Apply/节点执行/applied 仍后继。 |
| Result / debug | 三段任一失败 nil Bundle，`%w` 保 provider cause/阶段；错 Node、mode/maps/成员、资格或 Core JSON 报具体原因，不回显配置/凭据。缺 A 保留 caller `GetNodeQuota` NotFound；不报告节点 applied。 |
| Minimal verification | #1474 固定四字段真实同库→wire→Inspect/Extract 证据保留。#1494 PM 固定 head ff8354cc 已验收真实 production SQLite A/B/跨节点贡献、一次 CompileFrozen/CreateRevision → 真实资格→匹配 Bundle→wire/Inspect/Extract→Node Apply/单例重开；核同 revision/Core、七字段，错误 nil 产物及 cause。不重复完整 Push/Apply/旧终验。 |


## C19-F02 — `UploadDeployment(plan)`

| Field | Current contract |
|---|---|
| Owner | PM07 / Controller Deployment & Push Planning |
| Kind / points | service / 8 |
| Responsibility | SFTP上传到canonical /var/lib/xui/inbox并报告传输进度。 |
| Input | Bundle |
| Output | RemoteBundle |
| Caller / actor | C19-F04 |
| Calls | C05-F06 |
| State / side effect | 仅操作本Function明确职责对应的领域状态或注入依赖；路径ownership见active_module_map。 |
| Result / debug | 显示 bytes/progress |
| Minimal verification | 按本函数明确行为选择最小验证；无固定单元/集成数量、覆盖率或形式 Gate。 |


## C19-F03 — `ApplyDeployment(plan)`

| Field | Current contract |
|---|---|
| Owner | PM07 / Controller Deployment & Push Planning |
| Kind / points | orchestrator / 5 |
| Responsibility | SSH 执行 `xnode deploy apply --json`。 |
| Input | remote bundle path |
| Output | NodeApplyResult |
| Caller / actor | C19-F04 |
| Calls | C05-F05 |
| State / side effect | 仅操作本Function明确职责对应的领域状态或注入依赖；路径ownership见active_module_map。 |
| Result / debug | Agent 返回逐阶段结果 |
| Minimal verification | 按本函数明确行为选择最小验证；无固定单元/集成数量、覆盖率或形式 Gate。 |


## C19-F04 — `PushNodeConfig(nodeID, options)`

| Field | Current contract |
|---|---|
| Owner | PM07 / Controller Deployment & Push Planning |
| Kind / points | orchestrator / 8 |
| Responsibility | 完整 Push 流程。 |
| Input | nodeID及明确Push选项，无目标槽或switch_after |
| Output | Task |
| Caller / actor | C02-F22;C19-F05;C19-F08;C20-F13 |
| Calls | C19-F01;C19-F02;C19-F03;C19-F06 |
| State / side effect | 仅操作本Function明确职责对应的领域状态或注入依赖；路径ownership见active_module_map。 |
| Result / debug | 节点确认真实运行与限制后才推进applied；回执丢失为unknown并探测。 |
| Minimal verification | 按本函数明确行为选择最小验证；无固定单元/集成数量、覆盖率或形式 Gate。 |


## C19-F05 — `PushComponent(nodeID, componentPatch)`

| Field | Current contract |
|---|---|
| Owner | PM07 / Controller Deployment & Push Planning |
| Kind / points | service / 3 |
| Responsibility | 实际仍创建完整 Revision 并 Push。 |
| Input | 单节点局部配置修改 |
| Output | Task |
| Caller / actor | Push/rollback HTTP API and task handler |
| Calls | C10-F02;C19-F04 |
| State / side effect | 后继接入F02时构造typed drafts.Patch；仅显式字段组替换，列表提供完整新值，不传Traffic Policy/Quota或身份body；本条不声明caller已接入。 仅操作本Function明确职责对应的领域状态或注入依赖；路径ownership见active_module_map。 |
| Result / debug | 避免远端碎片状态 |
| Minimal verification | 按本函数明确行为选择最小验证；无固定单元/集成数量、覆盖率或形式 Gate。 |


## C19-F06 — `FinalizeDeployment(result)`

| Field | Current contract |
|---|---|
| Owner | PM07 / Controller Deployment & Push Planning |
| Kind / points | service / 3 |
| Responsibility | 更新 last_applied_revision 与 Snapshot。 |
| Input | NodeApplyResult或节点实际配置探测 |
| Output | 中心已应用配置状态 |
| Caller / actor | C19-F04;C22-F04 |
| Calls | C01-F26 |
| State / side effect | 仅操作本Function明确职责对应的领域状态或注入依赖；路径ownership见active_module_map。 |
| Result / debug | 仅真实applied推进标识；unknown保持未确认；写库失败后以相同标识探测修正。 |
| Minimal verification | 按本函数明确行为选择最小验证；无固定单元/集成数量、覆盖率或形式 Gate。 |


## C19-F07 — `GetDeploymentDiff(nodeID, revisionID)`

| Field | Current contract |
|---|---|
| Owner | PM07 / Controller Deployment & Push Planning |
| Kind / points | service / 3 |
| Responsibility | 业务对象 + JSON Diff。 |
| Input | 历史/当前 |
| Output | Diff |
| Caller / actor | Push/rollback HTTP API and task handler |
| Calls | C01-F24;C10-F07 |
| State / side effect | 仅操作本Function明确职责对应的领域状态或注入依赖；路径ownership见active_module_map。 |
| Result / debug | UI 可下载 |
| Minimal verification | 按本函数明确行为选择最小验证；无固定单元/集成数量、覆盖率或形式 Gate。 |


## C19-F08 — `RollbackToRevision(nodeID, revisionID)`

| Field | Current contract |
|---|---|
| Owner | PM07 / Controller Deployment & Push Planning |
| Kind / points | service / 3 |
| Responsibility | 重新部署历史配置。 |
| Input | 中心历史配置标识 |
| Output | Task |
| Caller / actor | C02-F24 |
| Calls | C01-F24;C19-F04 |
| State / side effect | 仅操作本Function明确职责对应的领域状态或注入依赖；路径ownership见active_module_map。 |
| Result / debug | 读取历史配置重新Push；使用当前策略，不回滚流量或资格。 |
| Minimal verification | 按本函数明确行为选择最小验证；无固定单元/集成数量、覆盖率或形式 Gate。 |


## C20-F01 — `CreateRelayLink(input)`

| Field | Current contract |
|---|---|
| Owner | PM11 / Encrypted Relay & Repository |
| Kind / points | service / 3 |
| Responsibility | 生成内部 relay credential、落地入站、源出站并绑定。 |
| Input | source/landing/source inbounds/mode |
| Output | RelayLink |
| Caller / actor | C02-F42 |
| Calls | C20-F02;C20-F03;C20-F04;C20-F05;C20-F06;C20-F09;C20-F10;C01-F45 |
| State / side effect | 仅操作本Function明确职责对应的领域状态或注入依赖；路径ownership见active_module_map。 |
| Result / debug | 仅一层中转 |
| Minimal verification | 按本函数明确行为选择最小验证；无固定单元/集成数量、覆盖率或形式 Gate。 |


## C20-F02 — `BuildRelayPreset(mode)`

| Field | Current contract |
|---|---|
| Owner | PM11 / Encrypted Relay & Repository |
| Kind / points | pure_or_adapter / 2 |
| Responsibility | 生成默认低开销加密组合。 |
| Input | 三种 mode |
| Output | RelayPreset |
| Caller / actor | C20-F01 |
| Calls | — |
| State / side effect | 仅操作本Function明确职责对应的领域状态或注入依赖；路径ownership见active_module_map。 |
| Result / debug | 默认 VLESS RAW REALITY |
| Minimal verification | 按本函数明确行为选择最小验证；无固定单元/集成数量、覆盖率或形式 Gate。 |


## C20-F03 — `GenerateRelayServiceIdentity(mode)`

| Field | Current contract |
|---|---|
| Owner | PM11 / Encrypted Relay & Repository |
| Kind / points | service / 3 |
| Responsibility | 生成 RelayLink 专用内部协议凭据；当前 P0 为 VLESS UUID，不创建普通 GlobalClient。 |
| Input | 模式 |
| Output | RelayLink 内部协议凭据 |
| Caller / actor | C20-F01 |
| Calls | — |
| State / side effect | 仅操作本Function明确职责对应的领域状态或注入依赖；路径ownership见active_module_map。 |
| Result / debug | managed service identity与普通用户分开，不消耗普通用户B。 |
| Minimal verification | 按本函数明确行为选择最小验证；无固定单元/集成数量、覆盖率或形式 Gate。 |


## C20-F04 — `ConfigureLandingInbound(link)`

| Field | Current contract |
|---|---|
| Owner | PM11 / Encrypted Relay & Repository |
| Kind / points | service / 3 |
| Responsibility | 创建 managed inbound。 |
| Input | 落地节点/端口 |
| Output | InboundConfig |
| Caller / actor | C20-F01 |
| Calls | C12-F01;C10-F02 |
| State / side effect | 后继接入F02时构造typed drafts.Patch；仅显式字段组替换，列表提供完整新值，不传Traffic Policy/Quota或身份body；本条不声明caller已接入。 仅操作本Function明确职责对应的领域状态或注入依赖；路径ownership见active_module_map。 |
| Result / debug | 默认只接受该 RelayLink 的内部 service identity |
| Minimal verification | 按本函数明确行为选择最小验证；无固定单元/集成数量、覆盖率或形式 Gate。 |


## C20-F05 — `ConfigureSourceOutbound(link)`

| Field | Current contract |
|---|---|
| Owner | PM11 / Encrypted Relay & Repository |
| Kind / points | service / 3 |
| Responsibility | 创建 managed outbound。 |
| Input | 落地地址/协议 |
| Output | OutboundConfig |
| Caller / actor | C20-F01 |
| Calls | C13-F01;C10-F02 |
| State / side effect | 后继接入F02时构造typed drafts.Patch；仅显式字段组替换，列表提供完整新值，不传Traffic Policy/Quota或身份body；本条不声明caller已接入。 仅操作本Function明确职责对应的领域状态或注入依赖；路径ownership见active_module_map。 |
| Result / debug | 绑定 stream/security |
| Minimal verification | 按本函数明确行为选择最小验证；无固定单元/集成数量、覆盖率或形式 Gate。 |


## C20-F06 — `BindSourceInbounds(link, ids)`

| Field | Current contract |
|---|---|
| Owner | PM11 / Encrypted Relay & Repository |
| Kind / points | service / 3 |
| Responsibility | 设置默认出站。 |
| Input | 源入站列表 |
| Output | DraftPatch |
| Caller / actor | C20-F01 |
| Calls | C12-F06;C10-F02 |
| State / side effect | 后继接入F02时构造typed drafts.Patch；仅显式字段组替换，列表提供完整新值，不传Traffic Policy/Quota或身份body；本条不声明caller已接入。 仅操作本Function明确职责对应的领域状态或注入依赖；路径ownership见active_module_map。 |
| Result / debug | 生成最小路由 |
| Minimal verification | 按本函数明确行为选择最小验证；无固定单元/集成数量、覆盖率或形式 Gate。 |


## C20-F07 — `UpdateRelayLink(id, patch)`

| Field | Current contract |
|---|---|
| Owner | PM11 / Encrypted Relay & Repository |
| Kind / points | service / 3 |
| Responsibility | 同步修改两端 Draft。 |
| Input | 地址/端口/mode |
| Output | RelayLink |
| Caller / actor | C02-F43 |
| Calls | C10-F02;C01-F47 |
| State / side effect | 后继接入F02时构造typed drafts.Patch；仅显式字段组替换，列表提供完整新值，不传Traffic Policy/Quota或身份body；本条不声明caller已接入。 仅操作本Function明确职责对应的领域状态或注入依赖；路径ownership见active_module_map。 |
| Result / debug | 需要分别 Push 两节点 |
| Minimal verification | 按本函数明确行为选择最小验证；无固定单元/集成数量、覆盖率或形式 Gate。 |


## C20-F08 — `DeleteRelayLink(id)`

| Field | Current contract |
|---|---|
| Owner | PM11 / Encrypted Relay & Repository |
| Kind / points | service / 3 |
| Responsibility | 删除 managed 对象并解除绑定。 |
| Input | relay_id |
| Output | DeletePlan |
| Caller / actor | C02-F44 |
| Calls | C10-F02;C01-F49 |
| State / side effect | 后继接入F02时构造typed drafts.Patch；仅显式字段组替换，列表提供完整新值，不传Traffic Policy/Quota或身份body；本条不声明caller已接入。 仅操作本Function明确职责对应的领域状态或注入依赖；路径ownership见active_module_map。 |
| Result / debug | 不自动删除普通用户对象 |
| Minimal verification | 按本函数明确行为选择最小验证；无固定单元/集成数量、覆盖率或形式 Gate。 |


## C20-F09 — `ValidateRelayEncryption(link)`

| Field | Current contract |
|---|---|
| Owner | PM11 / Encrypted Relay & Repository |
| Kind / points | pure_or_adapter / 2 |
| Responsibility | 禁止明文链路。 |
| Input | link |
| Output | ValidationReport |
| Caller / actor | C20-F01 |
| Calls | — |
| State / side effect | 仅操作本Function明确职责对应的领域状态或注入依赖；路径ownership见active_module_map。 |
| Result / debug | None security 仅在启用 VLESS Encryption 且模式允许时通过 |
| Minimal verification | 按本函数明确行为选择最小验证；无固定单元/集成数量、覆盖率或形式 Gate。 |


## C20-F10 — `PreviewRelayDeployOrder(link)`

| Field | Current contract |
|---|---|
| Owner | PM11 / Encrypted Relay & Repository |
| Kind / points | pure_or_adapter / 2 |
| Responsibility | 先落地后入口。 |
| Input | link |
| Output | []Step |
| Caller / actor | C20-F01;C20-F13 |
| Calls | — |
| State / side effect | 仅操作本Function明确职责对应的领域状态或注入依赖；路径ownership见active_module_map。 |
| Result / debug | UI 按顺序 Push |
| Minimal verification | 按本函数明确行为选择最小验证；无固定单元/集成数量、覆盖率或形式 Gate。 |


## C20-F11 — `ListRelayLinks(filter)`

| Field | Current contract |
|---|---|
| Owner | PM11 / Encrypted Relay & Repository |
| Kind / points | service / 3 |
| Responsibility | List relay definitions. |
| Input | RelayFilter |
| Output | []RelayLink |
| Caller / actor | C02-F41 |
| Calls | C01-F48 |
| State / side effect | 仅操作本Function明确职责对应的领域状态或注入依赖；路径ownership见active_module_map。 |
| Result / debug | RELAY_LIST |
| Minimal verification | 按本函数明确行为选择最小验证；无固定单元/集成数量、覆盖率或形式 Gate。 |


## C20-F12 — `GetRelayLink(relayID)`

| Field | Current contract |
|---|---|
| Owner | PM11 / Encrypted Relay & Repository |
| Kind / points | service / 3 |
| Responsibility | Read relay definition. |
| Input | relay_id |
| Output | RelayLink |
| Caller / actor | C20-F13 |
| Calls | C01-F46 |
| State / side effect | 仅操作本Function明确职责对应的领域状态或注入依赖；路径ownership见active_module_map。 |
| Result / debug | RELAY_GET |
| Minimal verification | 按本函数明确行为选择最小验证；无固定单元/集成数量、覆盖率或形式 Gate。 |


## C20-F13 — `DeployRelayLink(relayID)`

| Field | Current contract |
|---|---|
| Owner | PM11 / Encrypted Relay & Repository |
| Kind / points | orchestrator / 5 |
| Responsibility | Deploy landing then source according to preview order. |
| Input | relay_id |
| Output | []Task |
| Caller / actor | C02-F45 |
| Calls | C20-F12;C20-F10;C19-F04;C06-F10 |
| State / side effect | 仅操作本Function明确职责对应的领域状态或注入依赖；路径ownership见active_module_map。 |
| Result / debug | 等待落地实际applied后才Push入口；Task accepted不等于成功。终端用户B仅入口计入，两端A独立。 |
| Minimal verification | 按本函数明确行为选择最小验证；无固定单元/集成数量、覆盖率或形式 Gate。 |


## C21-F01 — `CreateCloudflareProvider(input)`

| Field | Current contract |
|---|---|
| Owner | PM12 / Domain, Cloudflare & Certificate Autonomy |
| Kind / points | service / 3 |
| Responsibility | 保存 CF 配置。 |
| Input | name/token/zone |
| Output | DNSProvider |
| Caller / actor | C02-F66 |
| Calls | C01-F50 |
| State / side effect | 仅操作本Function明确职责对应的领域状态或注入依赖；路径ownership见active_module_map。 |
| Result / debug | P0 不做复杂权限审计 |
| Minimal verification | 按本函数明确行为选择最小验证；无固定单元/集成数量、覆盖率或形式 Gate。 |


## C21-F02 — `CreateHostname(input)`

| Field | Current contract |
|---|---|
| Owner | PM12 / Domain, Cloudflare & Certificate Autonomy |
| Kind / points | service / 3 |
| Responsibility | 建立域名与节点绑定。 |
| Input | fqdn/node/address/proxied |
| Output | Hostname |
| Caller / actor | C02-F68 |
| Calls | C01-F52 |
| State / side effect | 仅操作本Function明确职责对应的领域状态或注入依赖；路径ownership见active_module_map。 |
| Result / debug | 支持 A/AAAA |
| Minimal verification | 按本函数明确行为选择最小验证；无固定单元/集成数量、覆盖率或形式 Gate。 |


## C21-F03 — `UpsertDNSRecord(hostnameID)`

| Field | Current contract |
|---|---|
| Owner | PM12 / Domain, Cloudflare & Certificate Autonomy |
| Kind / points | service / 3 |
| Responsibility | 通过 Controller 或节点脚本调用 CF API。 |
| Input | hostname |
| Output | Task |
| Caller / actor | Domain/certificate HTTP API and task handler |
| Calls | C05-F05 |
| State / side effect | 仅操作本Function明确职责对应的领域状态或注入依赖；路径ownership见active_module_map。 |
| Result / debug | 记录 record id/结果 |
| Minimal verification | 按本函数明确行为选择最小验证；无固定单元/集成数量、覆盖率或形式 Gate。 |


## C21-F04 — `SetCloudflareProxy(hostnameID, proxied)`

| Field | Current contract |
|---|---|
| Owner | PM12 / Domain, Cloudflare & Certificate Autonomy |
| Kind / points | service / 3 |
| Responsibility | 修改 DNS proxied。 |
| Input | 橙云开关 |
| Output | Task |
| Caller / actor | Domain/certificate HTTP API and task handler |
| Calls | C05-F05;C01-F53 |
| State / side effect | 仅操作本Function明确职责对应的领域状态或注入依赖；路径ownership见active_module_map。 |
| Result / debug | 与证书操作分离 |
| Minimal verification | 按本函数明确行为选择最小验证；无固定单元/集成数量、覆盖率或形式 Gate。 |


## C21-F05 — `CreateCertificateProfile(input)`

| Field | Current contract |
|---|---|
| Owner | PM12 / Domain, Cloudflare & Certificate Autonomy |
| Kind / points | service / 3 |
| Responsibility | 定义节点证书策略。 |
| Input | hostname/CA/mode/path |
| Output | CertificateProfile |
| Caller / actor | C02-F70 |
| Calls | C01-F55 |
| State / side effect | 仅操作本Function明确职责对应的领域状态或注入依赖；路径ownership见active_module_map。 |
| Result / debug | 默认 ACME DNS-01 |
| Minimal verification | 按本函数明确行为选择最小验证；无固定单元/集成数量、覆盖率或形式 Gate。 |


## C21-F06 — `PushCertificatePolicy(nodeID, profileID)`

| Field | Current contract |
|---|---|
| Owner | PM12 / Domain, Cloudflare & Certificate Autonomy |
| Kind / points | service / 3 |
| Responsibility | 写节点配置并安装 timer。 |
| Input | 节点/策略/token |
| Output | Task |
| Caller / actor | C02-F01;C21-F07 |
| Calls | C05-F06;C05-F05 |
| State / side effect | 仅操作本Function明确职责对应的领域状态或注入依赖；路径ownership见active_module_map。 |
| Result / debug | 上传并调用cert.policy.apply持久化profile/token及自治timer，首次签发前完成。 |
| Minimal verification | 按本函数明确行为选择最小验证；无固定单元/集成数量、覆盖率或形式 Gate。 |


## C21-F07 — `IssueCertificateNow(nodeID, profileID)`

| Field | Current contract |
|---|---|
| Owner | PM12 / Domain, Cloudflare & Certificate Autonomy |
| Kind / points | service / 3 |
| Responsibility | 执行 `xnode cert issue`。 |
| Input | 节点/策略 |
| Output | Task |
| Caller / actor | C02-F46 |
| Calls | C06-F01;C05-F05;C21-F06 |
| State / side effect | 仅操作本Function明确职责对应的领域状态或注入依赖；路径ownership见active_module_map。 |
| Result / debug | 结果回写状态 |
| Minimal verification | 按本函数明确行为选择最小验证；无固定单元/集成数量、覆盖率或形式 Gate。 |


## C21-F08 — `RenewCertificateNow(nodeID, profileID)`

| Field | Current contract |
|---|---|
| Owner | PM12 / Domain, Cloudflare & Certificate Autonomy |
| Kind / points | service / 3 |
| Responsibility | 执行强制续签。 |
| Input | 节点/策略 |
| Output | Task |
| Caller / actor | C02-F47 |
| Calls | C05-F05 |
| State / side effect | 仅操作本Function明确职责对应的领域状态或注入依赖；路径ownership见active_module_map。 |
| Result / debug | 允许 Xray reload/restart |
| Minimal verification | 按本函数明确行为选择最小验证；无固定单元/集成数量、覆盖率或形式 Gate。 |


## C21-F09 — `GetCertificateStatus(nodeID)`

| Field | Current contract |
|---|---|
| Owner | PM12 / Domain, Cloudflare & Certificate Autonomy |
| Kind / points | service / 3 |
| Responsibility | 显示域名、到期、最近续签。 |
| Input | 节点 |
| Output | []CertificateState |
| Caller / actor | C02-F48 |
| Calls | C05-F04 |
| State / side effect | 仅操作本Function明确职责对应的领域状态或注入依赖；路径ownership见active_module_map。 |
| Result / debug | 来自 snapshot |
| Minimal verification | 按本函数明确行为选择最小验证；无固定单元/集成数量、覆盖率或形式 Gate。 |


## C21-F10 — `BindHostnameToInbound(nodeID, inboundID, hostnameID)`

| Field | Current contract |
|---|---|
| Owner | PM12 / Domain, Cloudflare & Certificate Autonomy |
| Kind / points | service / 3 |
| Responsibility | 设置 address/SNI/cert。 |
| Input | 绑定 |
| Output | Draft |
| Caller / actor | Domain/certificate HTTP API and task handler |
| Calls | C10-F02 |
| State / side effect | 后继接入F02时构造typed drafts.Patch；仅显式字段组替换，列表提供完整新值，不传Traffic Policy/Quota或身份body；本条不声明caller已接入。 仅操作本Function明确职责对应的领域状态或注入依赖；路径ownership见active_module_map。 |
| Result / debug | CF XHTTP/TLS 向导使用 |
| Minimal verification | 按本函数明确行为选择最小验证；无固定单元/集成数量、覆盖率或形式 Gate。 |


## C21-F11 — `BuildCFXHTTPPreset(input)`

| Field | Current contract |
|---|---|
| Owner | PM12 / Domain, Cloudflare & Certificate Autonomy |
| Kind / points | pure_or_adapter / 2 |
| Responsibility | 生成 VLESS Encryption + XHTTP + TLS + CF 配置。 |
| Input | node/hostname/port |
| Output | DraftPatch |
| Caller / actor | Domain/certificate HTTP API and task handler |
| Calls | C12-F01 |
| State / side effect | 仅操作本Function明确职责对应的领域状态或注入依赖；路径ownership见active_module_map。 |
| Result / debug | 协议/transport/security 分层保存 |
| Minimal verification | 按本函数明确行为选择最小验证；无固定单元/集成数量、覆盖率或形式 Gate。 |


## C21-F12 — `ListCloudflareProviders()`

| Field | Current contract |
|---|---|
| Owner | PM12 / Domain, Cloudflare & Certificate Autonomy |
| Kind / points | service / 3 |
| Responsibility | List Cloudflare provider credentials. |
| Input | none |
| Output | []CloudflareProvider |
| Caller / actor | C02-F65 |
| Calls | C01-F51 |
| State / side effect | 仅操作本Function明确职责对应的领域状态或注入依赖；路径ownership见active_module_map。 |
| Result / debug | CF_PROVIDER_LIST |
| Minimal verification | 按本函数明确行为选择最小验证；无固定单元/集成数量、覆盖率或形式 Gate。 |


## C21-F13 — `ListHostnames(filter)`

| Field | Current contract |
|---|---|
| Owner | PM12 / Domain, Cloudflare & Certificate Autonomy |
| Kind / points | service / 3 |
| Responsibility | List hostnames and DNS/proxy state. |
| Input | HostnameFilter |
| Output | []Hostname |
| Caller / actor | C02-F67 |
| Calls | C01-F54 |
| State / side effect | 仅操作本Function明确职责对应的领域状态或注入依赖；路径ownership见active_module_map。 |
| Result / debug | HOSTNAME_LIST |
| Minimal verification | 按本函数明确行为选择最小验证；无固定单元/集成数量、覆盖率或形式 Gate。 |


## C21-F14 — `ListCertificateProfiles(filter)`

| Field | Current contract |
|---|---|
| Owner | PM12 / Domain, Cloudflare & Certificate Autonomy |
| Kind / points | service / 3 |
| Responsibility | List certificate policies. |
| Input | CertificateProfileFilter |
| Output | []CertificateProfile |
| Caller / actor | C02-F69 |
| Calls | C01-F56 |
| State / side effect | 仅操作本Function明确职责对应的领域状态或注入依赖；路径ownership见active_module_map。 |
| Result / debug | CERT_PROFILE_LIST |
| Minimal verification | 按本函数明确行为选择最小验证；无固定单元/集成数量、覆盖率或形式 Gate。 |


## C22-F01 — `NewNodePollingScheduler(source, poller).ScheduleNodePolling(ctx)`

| Field | Current contract |
|---|---|
| Owner | PM09 / Telemetry, Events & Dashboard Read Models |
| Kind / points | service / 3 |
| Responsibility | 每 30 秒重读已持久 Node 全集并串行调用现 PollNode，形成已持久贡献定时拉取子片；#1456 已由正式命令生产消费本子片，不计完整 F01 三点。 |
| Input | caller-owned context、`nodes.NodeLister`（实际 C01-F10 全部持久 Node）与现 `*NodeSnapshotPoller`；调用方持有已迁移同一 Controller DB、SSH、F11 资源生命周期。 |
| Output | `error`：ctx/依赖或同步首次 List 失败保 cause 且不启动；nil 仅表示后台任务已开始，不表示首轮完成、online、fresh、ready 或 applied。 |
| Caller / actor | C00-F05;C27-F02 |
| Calls | C01-F10;C22-F02 |
| State / side effect | #1447 可调用调度：同步首次 C01-F10 全量 List 失败保 cause 且不启动；成功后首轮立即异步，后续每 30 秒重读全集/顺序 PollNode 不重叠，运行失败保原 cause 诊断并继续其他 Node，原 ctx 取消停止。持久副作用只沿 F02/F03/F04 进入既有同库 F11 水位/历史/当前 B，旧/重复不重计；不按 90 秒 readiness 或资格过滤，不写三字段 ready/applied。#1456 正式 main 已在 BuildController 后以同 DB、现 Node repository 与共享 SSH manager 注入生产 scheduler；Agent 周期及完整 F01/F02/F04 仍缺。 |
| Result / debug | 固定 30 秒；运行失败用 slog `NODE_POLL_SCHEDULE`，`phase=list` 或 `phase=poll`，poll 含 `node_id`，`cause` 保原 error；List 失败本轮不 poll、下轮重读；单节点失败继续，取消停止。 |
| Minimal verification | #1447 PM fixed `f6dbf159` 定向 4 顶层 PASS、0 SKIP：真实双持久 Node/同 Controller DB、隔离 Agent/CLI/SSH、实际 30 秒周期、F11 后 F05/F07 正 B 与水位、重复 0 新增/取消；真实 NodeRepo 首次 List cause、运行 List 失败/恢复及动态全集。实现限 `schedule_node_polling.go` 和两项定向测试，不重跑 #1441 全矩阵。 |


## C22-F02 — `NewNodeSnapshotPoller(...).PollNode(ctx, nodeID)`

| Field | Current contract |
|---|---|
| Owner | PM09 / Telemetry, Events & Dashboard Read Models |
| Kind / points | service / 3 |
| Responsibility | 单节点主动 SSH 执行一次 `xnode snapshot --json`，把成功五段观察交既有 F03/F04，并由 F04 接入 F11 的成功 traffic 入账子片；#1447 可调用默认 30 秒调度与 #1456 正式命令已消费本 poller，events 仍属后继。 |
| Input | `ctx`、持久目标 `nodeID`、注入的 `NodeSnapshotRunner`（实际 `*sshtransport.ConnectionManager.Run`）及 `*NodeSnapshotStore`；固定命令、nil stdin，不生成 Controller request ID。 |
| Output | 成功返回原完整 `NodeObservation`；transport、ExitCode、F03 或 F04/F11 失败返回零观察及保留原 cause 的 error。不是三字段 readiness `NodeSnapshot`。 |
| Caller / actor | C22-F01;C26-F08 |
| Calls | C05-F04;C22-F03;C22-F04;C05-F05 |
| State / side effect | #1439 已交单次 `Run(ctx,nodeID,"xnode snapshot --json",nil)` → 原 stdout 一次 F03 → 原观察/目标/ctx 一次 F04；唯一持久副作用为既有 F11 同事务的 client B 水位/历史/当前周期。F04 核成功 traffic 与真实目标 NodeID；旧、解绑、disabled、无 policy 的累计仍入账，重复/旧报不重计。完整 events.list/ack、latest/history/applied/readiness 和 Agent 其他命令仍缺，本子片不计整项 3 点。#1447 C22-F01 可调用默认 30 秒调度已消费现 PollNode；#1456 正式 main 已以同库/共享SSH生产注入该调度。 |
| Result / debug | 先 transport/ExitCode，再 F03/F04；失败不从 stdout 补成功、不入账。CLI 自核本次 request_id，原 Raw/RequestID、五段 DTO/int64/duration/逐行时间与独立 Error/Unavailable 保留；其他段失败不阻断成功 traffic。后继主动事件拉取/保存/ack、离线和 provider 状态语义保持原目标，不由本片宣称完成。 |
| Minimal verification | #1439/#1441 定向证明真实 Agent/CLI 经持久 Node、加密凭据、host key、SSH Run 到同一 Controller DB F11/F05/F07；含大整数、旧解绑、重复、远端失败、独立源错误与事务回滚。实现限 `poll_node_snapshot.go` 和两项定向测试；不把既有上游矩阵设为本片 Gate。 |


## C22-F03 — `ParseNodeSnapshot(raw []byte) (NodeObservation, error)`

| Field | Current contract |
|---|---|
| Owner | PM09 / Telemetry, Events & Dashboard Read Models |
| Kind / points | pure_or_adapter / 2 |
| Responsibility | 契约版本校验与映射。 |
| Input | 一条实际 CommandResponse NDJSON 原始字节；caller 先处理 transport error/ExitCode，parser 不执行 CLI/SSH。 |
| Output | PM09 NodeObservation：实际 schema_version、request_id、完整 raw 与 system/xray/running_config/traffic/certificates 五段；同一来源 DTO、int64 duration_ns、nullable error 文本，不是三字段 readiness NodeSnapshot。 |
| Caller / actor | C03-F08;C22-F02 |
| Calls | — |
| State / side effect | 纯解析，无采集、状态写入、cache、默认版本或兼容转换；核 response type、显式 ok/request_id、实际 data.schema_version=snapshot.xui/v1 及五段必要字段；不复制来源模型、不重建 Go cause、不合成 node_id/observed_at/ready/applied/confirmed-zero。 |
| Result / debug | 完整 raw 与 request_id 供关联/Debug，不声明与发出请求已匹配，不提供下载端点；缺/未知版本或不完整数据报解析错误；ok=false 保留现 CommandError code/message/context 并失败；合法空、内部 Unavailable、分段失败和独立成功原样保留。 |
| Minimal verification | 按本函数明确行为选择最小验证；无固定单元/集成数量、覆盖率或形式 Gate。 |


## C22-F04 — `StoreNodeSnapshot(snapshot)`

| Field | Current contract |
|---|---|
| Owner | PM09 / Telemetry, Events & Dashboard Read Models |
| Kind / points | service / 3 |
| Responsibility | 更新 latest 与可选历史。 |
| Input | 完整 NodeObservation 与 caller 掌握的真实节点/采集关联；不同于现 node_id/state/observed_at 三字段 readiness NodeSnapshot。 |
| Output | error |
| Caller / actor | C03-F08;C22-F02 |
| Calls | C01-F35;C23-F11;C19-F06;C01-F37 |
| State / side effect | #1427 已交可调用的成功 traffic 子片：`NewNodeSnapshotStore(ingester).StoreNodeSnapshot(ctx, targetNodeID, observation) error` 在 traffic 段无错、真实目标匹配时将原 `Traffic.Value` 一次交现有 F11 repository，原 error/cause 保留；其他段失败不阻断。#1439 的单节点 SSH PollNode 已实际消费此子片。完整 observation latest/history/applied 与 production scheduler/完整 polling 仍缺；C01-F35/F36 readiness repo 不代表完整 observation 已持久化。原调用边保留，PM07 仅按真实实际配置确认；不得从 ok/解析成功推导 ready/applied，或按90秒readiness丢弃未入账旧累计。 |
| Result / debug | 保存latest与图表历史；PM10独立入账；仅明确实际配置标识可修正applied。 |
| Minimal verification | 按本函数明确行为选择最小验证；无固定单元/集成数量、覆盖率或形式 Gate。 |


## C22-F05 — `ComputeConnectionState(previous, current)`

| Field | Current contract |
|---|---|
| Owner | PM09 / Telemetry, Events & Dashboard Read Models |
| Kind / points | pure_or_adapter / 2 |
| Responsibility | online/offline/degraded。 |
| Input | 前后快照 |
| Output | state/event |
| Caller / actor | poll scheduler and manual probe API |
| Calls | — |
| State / side effect | 仅操作本Function明确职责对应的领域状态或注入依赖；路径ownership见active_module_map。 |
| Result / debug | 不主动修复节点 |
| Minimal verification | 按本函数明确行为选择最小验证；无固定单元/集成数量、覆盖率或形式 Gate。 |


## C22-F06 — `GetSystemHistory(nodeID, range)`

| Field | Current contract |
|---|---|
| Owner | PM09 / Telemetry, Events & Dashboard Read Models |
| Kind / points | service / 3 |
| Responsibility | CPU/mem/disk/network。 |
| Input | 节点/时间 |
| Output | Series |
| Caller / actor | poll scheduler and manual probe API |
| Calls | C01-F38 |
| State / side effect | 仅操作本Function明确职责对应的领域状态或注入依赖；路径ownership见active_module_map。 |
| Result / debug | 按CPU/memory等系统样本读取；历史repo类型需包含系统字段，不用流量样本冒充。 |
| Minimal verification | 按本函数明确行为选择最小验证；无固定单元/集成数量、覆盖率或形式 Gate。 |


## C22-F07 — `GetXrayHistory(nodeID, range)`

| Field | Current contract |
|---|---|
| Owner | PM09 / Telemetry, Events & Dashboard Read Models |
| Kind / points | service / 3 |
| Responsibility | Xray RSS、restart、连接、流量。 |
| Input | 节点/时间 |
| Output | Series |
| Caller / actor | poll scheduler and manual probe API |
| Calls | C01-F38 |
| State / side effect | 仅操作本Function明确职责对应的领域状态或注入依赖；路径ownership见active_module_map。 |
| Result / debug | 用于图表 |
| Minimal verification | 按本函数明确行为选择最小验证；无固定单元/集成数量、覆盖率或形式 Gate。 |


## C22-F08 — `TriggerManualProbe(nodeID)`

| Field | Current contract |
|---|---|
| Owner | PM09 / Telemetry, Events & Dashboard Read Models |
| Kind / points | service / 3 |
| Responsibility | 立即采集详细状态。 |
| Input | 节点 |
| Output | Task |
| Caller / actor | 领域注册入口/直接调用，见API_COMMANDS.md；非已实现声明 |
| Calls | C06-F01 |
| State / side effect | 仅操作本Function明确职责对应的领域状态或注入依赖；路径ownership见active_module_map。 |
| Result / debug | 不等待周期 |
| Minimal verification | 按本函数明确行为选择最小验证；无固定单元/集成数量、覆盖率或形式 Gate。 |


## C23-F01 — `SetNodeQuota(nodeID, quota, resetPolicy, mode)`

| Field | Current contract |
|---|---|
| Owner | PM10 / Traffic, Quota & Node Autonomy |
| Kind / points | service / 3 |
| Responsibility | 配置节点总额度。 |
| Input | 节点策略 |
| Output | TrafficPolicy |
| Caller / actor | C02-F01;C03-F10 |
| Calls | C23-F09;C05-F05 |
| State / side effect | repository 前置：storetraffic.NewRepository(db).PutNodeQuota(ctx, NodeQuotaPolicy) / GetNodeQuota(ctx, nodeID)，返回 (NodeQuotaPolicy, error)；仅保存 NodeID/QuotaBytes/Mode，migration 2010 由 production RunControllerMigrations 组合。完整 setter 调用目标仍见 Calls。 |
| Result / debug | 独立持久化 Node policy；mode 为 max_in_out、sum_in_out、outbound_only；不得修改 Draft。完整 setter 的 resetPolicy 与策略下发职责保留；#1340 仅交付 typed NodeID/QuotaBytes/Mode repository 与生产迁移前置，不计完整 Function 完成 |
| Minimal verification | 按本函数明确行为选择最小验证；无固定单元/集成数量、覆盖率或形式 Gate。 |


## C23-F03 — `SetClientQuota(clientID, policy)`

| Field | Current contract |
|---|---|
| Owner | PM10 / Traffic, Quota & Node Autonomy |
| Kind / points | service / 3 |
| Responsibility | 配置用户额度/到期。 |
| Input | 全局用户额度B、启用/到期/重置策略 |
| Output | GlobalClientPolicy |
| Caller / actor | C02-F01 |
| Calls | C23-F12 |
| State / side effect | repository 前置：storetraffic.NewRepository(db).PutClientPolicy(ctx, GlobalClientPolicy) / GetClientPolicy(ctx, clientID)，返回 (GlobalClientPolicy, error)；仅保存全局 ClientID/QuotaBytes/Enabled/可空 ExpiresAt，migration 2011 由既有 production RunControllerMigrations 组合。完整 setter 的同步目标仍见 Calls。 |
| Result / debug | 中心只保存一份B，不写Draft或给每节点复制独立额度；完整 setter 保存后同步资格。#1343 仅交付 typed policy repository 与生产迁移前置；reset 表示/执行、资格计算/同步尚未交付，不计完整 Function 完成。0 与到期仅存值，不推导运行资格。 |
| Minimal verification | 按本函数明确行为选择最小验证；无固定单元/集成数量、覆盖率或形式 Gate。 |


## C23-F04 — `GetNodeTraffic(nodeID)`

| Field | Current contract |
|---|---|
| Owner | PM10 / Traffic, Quota & Node Autonomy |
| Kind / points | service / 3 |
| Responsibility | 显示 node/inbound/outbound/client usage。 |
| Input | 节点 |
| Output | NodeTrafficView |
| Caller / actor | C02-F37 |
| Calls | C01-F36 |
| State / side effect | 仅操作本Function明确职责对应的领域状态或注入依赖；路径ownership见active_module_map。 |
| Result / debug | 数据来自最新 snapshot |
| Minimal verification | 按本函数明确行为选择最小验证；无固定单元/集成数量、覆盖率或形式 Gate。 |


## C23-F05 — `GetClientTrafficAcrossNodes(clientID)`

| Field | Current contract |
|---|---|
| Owner | PM10 / Traffic, Quota & Node Autonomy |
| Kind / points | service / 3 |
| Responsibility | 读取持久用户B账本、节点贡献与未同步状态。 |
| Input | 完整服务输入client_id；已交repository使用ctx/clientID与caller-owned Controller DB |
| Output | 完整目标GlobalClientUsageView仍待同步/执行来源；repository返回(controllertraffic.ClientLedger,error)：ClientID、可空Usage、按NodeID排序的Watermarks；失败零整体保cause |
| Caller / actor | C02-F40;C09-F07;C23-F12;C24-F01;C28-F03 |
| Calls | — |
| State / side effect | #1399/#1400 仅交付 repository 子片：storetraffic.NewContributionRepository(db).GetClientLedger(ctx, clientID)单条SQL只读2012两表同一已提交视图；Usage为history/current B cycle/原ReceivedAt，Watermarks保双方向high watermark、Source/SourceUpdatedAt/ReceivedAt。缺 Usage 保零水位，真实零 Usage 不同，完全空不判断 Client 不存在或建行；不按绑定/policy/90秒过滤、不刷新时间或触发 reset/入账/资格。C09-F07 #1419/#1423 已调用水位读侧，C23-F12 的全局 B read 仍为计划；完整 F05/3点、F12/节点持久执行回报未完成，无 synced/enforced/applied 假字段。 |
| Result / debug | 已交读侧只返回持久全局 B 账本和每节点已入账 lifetime；完整目标的未同步状态须有后续真实来源，不以 latest snapshot 求和替代账本。 |
| Implementation paths | internal/controller/traffic/client_ledger.go; internal/controller/store/traffic/client_ledger.go |
| Minimal verification | 按本函数明确行为选择最小验证；无固定单元/集成数量、覆盖率或形式 Gate。 |


## C23-F06 — `ResetNodeTraffic(nodeID)`

| Field | Current contract |
|---|---|
| Owner | PM10 / Traffic, Quota & Node Autonomy |
| Kind / points | service / 3 |
| Responsibility | 远端重置 node cycle。 |
| Input | 节点 |
| Output | Task |
| Caller / actor | C02-F38 |
| Calls | C05-F05 |
| State / side effect | 仅操作本Function明确职责对应的领域状态或注入依赖；路径ownership见active_module_map。 |
| Result / debug | 不默认重置 client |
| Minimal verification | 按本函数明确行为选择最小验证；无固定单元/集成数量、覆盖率或形式 Gate。 |


## C23-F08 — `ResetClientTraffic(clientID)`

| Field | Current contract |
|---|---|
| Owner | PM10 / Traffic, Quota & Node Autonomy |
| Kind / points | service / 3 |
| Responsibility | 只重置全局用户B周期，保持节点A、历史累计及raw baseline。 |
| Input | 全局clientID及已冻结重置语义 |
| Output | Task |
| Caller / actor | C02-F32 |
| Calls | C23-F12 |
| State / side effect | 仅操作本Function明确职责对应的领域状态或注入依赖；路径ownership见active_module_map。 |
| Result / debug | 只重置B本周期，保留历史/raw baseline和A；离线迟报按中心收到时间计入新周期。 |
| Minimal verification | 按本函数明确行为选择最小验证；无固定单元/集成数量、覆盖率或形式 Gate。 |


## C23-F09 — `BuildTrafficPolicyBundle(nodeID)`

| Field | Current contract |
|---|---|
| Owner | PM10 / Traffic, Quota & Node Autonomy |
| Kind / points | pure_or_adapter / 2 |
| Responsibility | 生成节点 A 与最近用户 B 资格的匹配文档，消费同次 compiled artifact 最终身份/成员/协议。#1464 已交四字段 `BuildCollectionPolicy` 采集投影；#1494 已交 `BuildTrafficPolicy(ctx,quota,compiled,reader,now)`，经现有 PM07 Bundle/Node 存取直接消费，不计完整 F09 两点或独立资格下发。 |
| Input | 显式 `NodeQuotaPolicy`（caller `GetNodeQuota`）与同次已持久 `NodeRevision.Frozen.Compiled`，ctx/now/真实 `ClientEligibilityService` reader。非空 NodeID 同一；每个不同 compiled ClientID 用同一 now 读一次 B，不回读最新 C09-F08/Draft/Binding、不重编译/反推 Core JSON。 |
| Output | `TrafficPolicyDocument` 完整七字段：原 Mode、ClientID/CoreEmail、InboundID/Tag、OutboundID/Tag 三组 final maps 原序，加原 A `node_quota_bytes`、每 Client `Eligible/Reason/ExpiresAt`、每 inbound `InboundID/Protocol/ClientIDs`。拒绝用户保成员，A=0 仅透传；无 B 额度/用量副本或节点独立 B。旧四字段 collection 输出保持。 |
| Caller / actor | C19-F01;C23-F01 |
| Calls | C23-F12 |
| State / side effect | #1494 纯组装并从真实 F12 已交只读服务取资格，不读写持久状态，不补默认、重编译、复制 B 账本或改 Draft/usage/applied；不加事务/rollback。独立 F12 同步与实际限制执行后继。 |
| Result / debug | 缺 A 由 GetNodeQuota 保原 NotFound；F09 错 Node/mode/maps/成员、reader 缺 B/错误或结果 ID 错配均零文档/具体 cause。完整策略七字段 strict encode/decode，旧四字段显式 Apply/store/采集仍可用但不能冒称完整限制；Bundle 阶段失败 nil。 |
| Minimal verification | #1464 四字段固定验收保留。#1494 PM 固定 head ff8354cc 已验收真实 Controller/Node 生产迁移 SQLite：显式 A/B/两 Node 贡献、持久 Draft/Client/Binding→一次 CompileFrozen/CreateRevision→真实资格→F09→PM07 Bundle→wire/Inspect/Extract→Apply/单例重开；核三 mode、原序 maps/成员/协议、A bytes 含 0、B 纳秒到期/拒绝仍在，重复成员仅一次 B read；错误零文档/nil Bundle/保 cause，旧四字段显式 Apply/store/采集可用而新完整读侧失败。不计完整 F09/Prepare/Push/Apply/执行。 |


## C23-F10 — `ExplainUnavailable(nodeID, clientID, inboundID)`

| Field | Current contract |
|---|---|
| Owner | PM10 / Traffic, Quota & Node Autonomy |
| Kind / points | pure_or_adapter / 2 |
| Responsibility | 返回 node/inbound/client/expiry 原因。 |
| Input | 状态组合 |
| Output | []Reason |
| Caller / actor | C24-F01 |
| Calls | C01-F36 |
| State / side effect | 仅操作本Function明确职责对应的领域状态或注入依赖；路径ownership见active_module_map。 |
| Result / debug | UI 显示精确阻断层级 |
| Minimal verification | 按本函数明确行为选择最小验证；无固定单元/集成数量、覆盖率或形式 Gate。 |


## C23-F11 — `IngestClientContributions(snapshot)`

| Field | Current contract |
|---|---|
| Owner | PM10 / Traffic, Quota & Node Autonomy |
| Kind / points | service / 3 |
| Responsibility | PM10事务保存节点贡献与已入账进度；仅计新量，旧快照不覆盖；Relay服务身份不计普通B；迟报按中心收到时间计入新周期。 |
| Input | 原共享 TrafficContributionSnapshot；仅 Clients 的 nodeID+ScopeID、directional lifetime、Source/逐行UpdatedAt入账，caller负责外层成功traffic段及真实目标/request匹配。 |
| Output | 完整目标 GlobalUsageUpdate 仍待资格同步；已交repository返回 controllertraffic.ContributionIngestResult（NodeID/ReceivedAt/正新增Updates及提交后lifetime/current-cycle），error时零结果。 |
| Caller / actor | C22-F04 |
| Calls | C23-F12 |
| State / side effect | #1395/#1396 repository子片：storetraffic.NewContributionRepository(db).IngestClientContributions(ctx、snapshot)，core.Transactor同事务保存node/client方向高水位与全局历史/B当前cycle；migration2012追加client_contribution_watermarks、client_traffic_usage。仅Clients lifetime正新增，重复/旧报不倒退或刷新来源；Source/原UpdatedAt与中心received分开，迟报计当前cycle，不按readiness/绑定/资格过滤。#1427 可调用 F04 成功 traffic 子片及 #1439 单节点 SSH PollNode 已依次实际消费该 repository；production scheduler/完整 polling、完整F11→F12与reset仍缺，不计整项3点。 |
| Result / debug | PM10事务保存节点贡献与已入账进度；仅计新量，旧快照不覆盖；Relay服务身份不计普通B；迟报按中心收到时间计入新周期。 |
| Implementation paths | internal/controller/traffic/contributions.go; internal/controller/store/traffic/contributions.go; migrations/controller/traffic/migrations.go |
| Minimal verification | 按本函数明确行为选择最小验证；无固定单元/集成数量、覆盖率或形式 Gate。 |


## C23-F12 — `SyncClientEligibility(clientID)`

| Field | Current contract |
|---|---|
| Owner | PM10 / Traffic, Quota & Node Autonomy |
| Kind / points | service / 3 |
| Responsibility | 完整 F12 仍由中心计算、SSH 下发并取得节点持久执行回报；#1482 已交可调用的全局 Client B 资格只读判定，#1494 F09 已实证真实调用该服务组成匹配策略。 |
| Input | 完整目标仍组合 F07 当前绑定候选；#1482 输入显式 ctx/clientID/now、现有 GetClientPolicy 的 QuotaBytes/Enabled/可空 ExpiresAt 和 GetClientLedger 的全局 current cycle；不调用 C23-F03 setter 或按节点水位求 B。 |
| Output | 完整目标 PerNodeEnforcementResults 仍后继；#1482 返回 (ClientEligibility,error)：原样 ClientID、Eligible、单一 Reason、可空 ExpiresAt；任一读取错误零结果并保原 cause。 |
| Caller / actor | C23-F03;C23-F08;C23-F09;C23-F11 |
| Calls | C09-F07;C23-F05;C05-F05 |
| State / side effect | #1482 已交 NewClientEligibilityService(policy,ledger).GetClientEligibility：先读真实 policy 再读真实 ledger，各一次、无跨读取事务或写入。缺 policy 保 NotFound/sql.ErrNoRows；缺 Usage 按当前周期 0；QuotaBytes=0 不可用；now 等于或晚于 ExpiresAt 已到期。只用 CycleUplink/CycleDownlink 与全局 policy，不读 lifetime、水位、Binding.Enabled、节点 A；不生成默认 policy、第二账本、synced/enforced/applied。#1494 F09 在固定 head ff8354cc 已实证每个不同 compiled ClientID 同一 now 调本已交只读服务一次；不代表完整 F12 已同步。 |
| Result / debug | #1482 已交单一拒绝原因依次 disabled、expired、quota_exhausted；可用时 Reason 为空，始终保可空 ExpiresAt。完整 F12 的绑定目标裁剪、SSH、节点持久执行与真实结果仍未交付，发送成功不能冒充已执行；离线保留最近限制。 |
| Minimal verification | #1482 PM 在固定产品 head 261436f0b6e822efc055666932b8946dee039a63 独立复核真实生产迁移 SQLite→显式 Put/GetClientPolicy 与跨节点 IngestClientContributions→GetClientLedger→本服务，3 顶层/11 子例 PASS、0 SKIP。证明 current cycle 与 lifetime/水位分开、启用/到期等号/零及额度边界、缺 policy/usage 和真实读取 cause；零错误结果、持久状态及 total_changes 不变。不计完整 F12/3 points。 |


## C24-F01 — `BuildClientEndpoints(clientID, selection)`

| Field | Current contract |
|---|---|
| Owner | PM15 / Reuse, Static Export & Template Repository |
| Kind / points | pure_or_adapter / 2 |
| Responsibility | 展开可用连接。 |
| Input | 客户端/节点/入站选择；F07 提供当前 Binding，F05 提供全局 B 用量/未来真实同步事实，C23-F10 提供不可用原因，真实已应用配置另取来源；不由 Binding.Enabled 或水位推断资格或 applied。 |
| Output | []Endpoint |
| Caller / actor | C24-F04;C24-F06;C24-F07;C24-F08 |
| Calls | C09-F07;C01-F24;C23-F05;C23-F10 |
| State / side effect | 计划只读组合；F07 只给当前绑定与已入账 lifetime，不由 Binding.Enabled 或水位推断资格或 applied；全局同步及实际应用事实各由其真实来源补充。 |
| Result / debug | 默认已应用配置，结合全局资格和节点限制生成同一endpoint快照；不可用返回原因，Draft标未应用，离线标数据时间。 |
| Minimal verification | 按本函数明确行为选择最小验证；无固定单元/集成数量、覆盖率或形式 Gate。 |


## C24-F02 — `BuildVLESSShareLink(endpoint, client)`

| Field | Current contract |
|---|---|
| Owner | PM15 / Reuse, Static Export & Template Repository |
| Kind / points | pure_or_adapter / 2 |
| Responsibility | 生成 VLESS URI。 |
| Input | VLESS 配置 |
| Output | URI |
| Caller / actor | C24-F04 |
| Calls | — |
| State / side effect | 仅操作本Function明确职责对应的领域状态或注入依赖；路径ownership见active_module_map。 |
| Result / debug | 包含 transport/security/encryption/flow |
| Minimal verification | 按本函数明确行为选择最小验证；无固定单元/集成数量、覆盖率或形式 Gate。 |


## C24-F03 — `BuildHysteria2ShareLink(endpoint, client)`

| Field | Current contract |
|---|---|
| Owner | PM15 / Reuse, Static Export & Template Repository |
| Kind / points | pure_or_adapter / 2 |
| Responsibility | 生成 hysteria2 URI。 |
| Input | HY2 配置 |
| Output | URI |
| Caller / actor | C24-F04 |
| Calls | — |
| State / side effect | 仅操作本Function明确职责对应的领域状态或注入依赖；路径ownership见active_module_map。 |
| Result / debug | 保留 ALPN、FinalMask 等可编码字段 |
| Minimal verification | 按本函数明确行为选择最小验证；无固定单元/集成数量、覆盖率或形式 Gate。 |


## C24-F04 — `ExportRawLinks(clientID, selection)`

| Field | Current contract |
|---|---|
| Owner | PM15 / Reuse, Static Export & Template Repository |
| Kind / points | service / 3 |
| Responsibility | 每行一个 URI。 |
| Input | 选择 |
| Output | text file |
| Caller / actor | C24-F05;C24-F09 |
| Calls | C24-F01;C24-F02;C24-F03 |
| State / side effect | 仅操作本Function明确职责对应的领域状态或注入依赖；路径ownership见active_module_map。 |
| Result / debug | 静态下载 |
| Minimal verification | 按本函数明确行为选择最小验证；无固定单元/集成数量、覆盖率或形式 Gate。 |


## C24-F05 — `ExportBase64(clientID, selection)`

| Field | Current contract |
|---|---|
| Owner | PM15 / Reuse, Static Export & Template Repository |
| Kind / points | service / 3 |
| Responsibility | Base64 URI 列表。 |
| Input | 选择 |
| Output | text file |
| Caller / actor | C24-F09 |
| Calls | C24-F04 |
| State / side effect | 仅操作本Function明确职责对应的领域状态或注入依赖；路径ownership见active_module_map。 |
| Result / debug | 不启动订阅 server |
| Minimal verification | 按本函数明确行为选择最小验证；无固定单元/集成数量、覆盖率或形式 Gate。 |


## C24-F06 — `ExportXrayClientJSON(clientID, selection)`

| Field | Current contract |
|---|---|
| Owner | PM15 / Reuse, Static Export & Template Repository |
| Kind / points | service / 3 |
| Responsibility | 生成 Xray 客户端配置。 |
| Input | 选择/本地端口 |
| Output | JSON file |
| Caller / actor | C24-F09 |
| Calls | C24-F01 |
| State / side effect | 仅操作本Function明确职责对应的领域状态或注入依赖；路径ownership见active_module_map。 |
| Result / debug | P0 支持 |
| Minimal verification | 按本函数明确行为选择最小验证；无固定单元/集成数量、覆盖率或形式 Gate。 |


## C24-F07 — `ExportAllClients(selection)`

| Field | Current contract |
|---|---|
| Owner | PM15 / Reuse, Static Export & Template Repository |
| Kind / points | service / 3 |
| Responsibility | 批量静态导出。 |
| Input | 客户端集合 |
| Output | zip |
| Caller / actor | LAN export dialog/API |
| Calls | C24-F01 |
| State / side effect | 仅操作本Function明确职责对应的领域状态或注入依赖；路径ownership见active_module_map。 |
| Result / debug | 仅局域网下载 |
| Minimal verification | 按本函数明确行为选择最小验证；无固定单元/集成数量、覆盖率或形式 Gate。 |


## C24-F08 — `PreviewExport(selection)`

| Field | Current contract |
|---|---|
| Owner | PM15 / Reuse, Static Export & Template Repository |
| Kind / points | pure_or_adapter / 2 |
| Responsibility | UI 预览节点/标签/链接。 |
| Input | 选择 |
| Output | ExportPreview |
| Caller / actor | C24-F09 |
| Calls | C24-F01 |
| State / side effect | 仅操作本Function明确职责对应的领域状态或注入依赖；路径ownership见active_module_map。 |
| Result / debug | 不保存长期 URL |
| Minimal verification | 按本函数明确行为选择最小验证；无固定单元/集成数量、覆盖率或形式 Gate。 |


## C24-F09 — `ExportStaticSubscription(selection, format)`

| Field | Current contract |
|---|---|
| Owner | PM15 / Reuse, Static Export & Template Repository |
| Kind / points | orchestrator / 5 |
| Responsibility | Dispatch to selected static export renderer. |
| Input | selection/format |
| Output | Artifact |
| Caller / actor | C02-F55 |
| Calls | C24-F08;C24-F04;C24-F05;C24-F06 |
| State / side effect | 仅操作本Function明确职责对应的领域状态或注入依赖；路径ownership见active_module_map。 |
| Result / debug | EXPORT_STATIC |
| Minimal verification | 按本函数明确行为选择最小验证；无固定单元/集成数量、覆盖率或形式 Gate。 |


## C25-F01 — `GetSystemInfo(nodeID)`

| Field | Current contract |
|---|---|
| Owner | PM13 / System Operations |
| Kind / points | service / 3 |
| Responsibility | 读取 OS/kernel/packages/services。 |
| Input | 节点 |
| Output | SystemInfo |
| Caller / actor | C25-F07 |
| Calls | C05-F04 |
| State / side effect | 仅操作本Function明确职责对应的领域状态或注入依赖；路径ownership见active_module_map。 |
| Result / debug | 来自 snapshot 或即时任务 |
| Minimal verification | 按本函数明确行为选择最小验证；无固定单元/集成数量、覆盖率或形式 Gate。 |


## C25-F02 — `RunAptUpdate(nodeID)`

| Field | Current contract |
|---|---|
| Owner | PM13 / System Operations |
| Kind / points | service / 3 |
| Responsibility | 执行 apt update。 |
| Input | 节点 |
| Output | Task |
| Caller / actor | C02-F01 |
| Calls | C05-F05 |
| State / side effect | 仅操作本Function明确职责对应的领域状态或注入依赖；路径ownership见active_module_map。 |
| Result / debug | 实时输出 |
| Minimal verification | 按本函数明确行为选择最小验证；无固定单元/集成数量、覆盖率或形式 Gate。 |


## C25-F03 — `RunSystemUpgrade(nodeID, options)`

| Field | Current contract |
|---|---|
| Owner | PM13 / System Operations |
| Kind / points | service / 3 |
| Responsibility | 升级系统包。 |
| Input | upgrade/dist-upgrade |
| Output | Task |
| Caller / actor | C02-F49 |
| Calls | C05-F05 |
| State / side effect | 仅操作本Function明确职责对应的领域状态或注入依赖；路径ownership见active_module_map。 |
| Result / debug | 完成后提示是否重启 |
| Minimal verification | 按本函数明确行为选择最小验证；无固定单元/集成数量、覆盖率或形式 Gate。 |


## C25-F04 — `ListAvailableKernels(nodeID)`

| Field | Current contract |
|---|---|
| Owner | PM13 / System Operations |
| Kind / points | service / 3 |
| Responsibility | 读取 apt 可安装内核。 |
| Input | 节点 |
| Output | []KernelPackage |
| Caller / actor | C02-F50 |
| Calls | C05-F04 |
| State / side effect | 仅操作本Function明确职责对应的领域状态或注入依赖；路径ownership见active_module_map。 |
| Result / debug | Debian 12/13 |
| Minimal verification | 按本函数明确行为选择最小验证；无固定单元/集成数量、覆盖率或形式 Gate。 |


## C25-F05 — `InstallKernel(nodeID, package)`

| Field | Current contract |
|---|---|
| Owner | PM13 / System Operations |
| Kind / points | service / 3 |
| Responsibility | 安装指定内核。 |
| Input | 内核包 |
| Output | Task |
| Caller / actor | C02-F51 |
| Calls | C05-F05 |
| State / side effect | 仅操作本Function明确职责对应的领域状态或注入依赖；路径ownership见active_module_map。 |
| Result / debug | 不自动 DD |
| Minimal verification | 按本函数明确行为选择最小验证；无固定单元/集成数量、覆盖率或形式 Gate。 |


## C25-F06 — `SetDefaultKernel(nodeID, kernel)`

| Field | Current contract |
|---|---|
| Owner | PM13 / System Operations |
| Kind / points | service / 3 |
| Responsibility | 更新启动项。 |
| Input | 版本 |
| Output | Task |
| Caller / actor | C02-F01 |
| Calls | C05-F05 |
| State / side effect | 仅操作本Function明确职责对应的领域状态或注入依赖；路径ownership见active_module_map。 |
| Result / debug | 实现由 Node adapter |
| Minimal verification | 按本函数明确行为选择最小验证；无固定单元/集成数量、覆盖率或形式 Gate。 |


## C25-F07 — `RebootNode(nodeID)`

| Field | Current contract |
|---|---|
| Owner | PM13 / System Operations |
| Kind / points | service / 3 |
| Responsibility | 执行 reboot 并轮询 SSH 恢复。 |
| Input | 节点 |
| Output | Task |
| Caller / actor | C02-F52 |
| Calls | C05-F05;C05-F10;C25-F01 |
| State / side effect | 仅操作本Function明确职责对应的领域状态或注入依赖；路径ownership见active_module_map。 |
| Result / debug | ack仅表示接受；有界等待SSH恢复并读取新系统状态，超时显示待确认。 |
| Minimal verification | 按本函数明确行为选择最小验证；无固定单元/集成数量、覆盖率或形式 Gate。 |


## C25-F08 — `ApplyNetworkTuning(nodeID, preset)`

| Field | Current contract |
|---|---|
| Owner | PM13 / System Operations |
| Kind / points | service / 3 |
| Responsibility | 应用常用优化。 |
| Input | BBR/FQ/TFO/sysctl preset |
| Output | Task |
| Caller / actor | C02-F01 |
| Calls | C05-F05 |
| State / side effect | 仅操作本Function明确职责对应的领域状态或注入依赖；路径ownership见active_module_map。 |
| Result / debug | 模块化脚本 |
| Minimal verification | 按本函数明确行为选择最小验证；无固定单元/集成数量、覆盖率或形式 Gate。 |


## C25-F09 — `RemoveProviderBloat(nodeID, selections)`

| Field | Current contract |
|---|---|
| Owner | PM13 / System Operations |
| Kind / points | service / 3 |
| Responsibility | 停止/卸载用户选择的监控或冗余组件。 |
| Input | 服务/包列表 |
| Output | Task |
| Caller / actor | C02-F01 |
| Calls | C05-F05 |
| State / side effect | 仅操作本Function明确职责对应的领域状态或注入依赖；路径ownership见active_module_map。 |
| Result / debug | 不自动猜测全部服务 |
| Minimal verification | 按本函数明确行为选择最小验证；无固定单元/集成数量、覆盖率或形式 Gate。 |


## C25-F10 — `RunCommandTemplate(nodeID, templateID, params)`

| Field | Current contract |
|---|---|
| Owner | PM13 / System Operations |
| Kind / points | service / 3 |
| Responsibility | 渲染受控命令并运行。 |
| Input | 模板参数 |
| Output | Task |
| Caller / actor | C02-F01 |
| Calls | C05-F05 |
| State / side effect | 仅操作本Function明确职责对应的领域状态或注入依赖；路径ownership见active_module_map。 |
| Result / debug | 显示最终命令（secret 除外） |
| Minimal verification | 按本函数明确行为选择最小验证；无固定单元/集成数量、覆盖率或形式 Gate。 |


## C25-F11 — `RunCustomCommand(nodeID, command)`

| Field | Current contract |
|---|---|
| Owner | PM13 / System Operations |
| Kind / points | service / 3 |
| Responsibility | 单次非交互执行。 |
| Input | 用户输入命令 |
| Output | Task |
| Caller / actor | C02-F53 |
| Calls | C05-F05 |
| State / side effect | 仅操作本Function明确职责对应的领域状态或注入依赖；路径ownership见active_module_map。 |
| Result / debug | UI 显示 stdout/stderr/exit code |
| Minimal verification | 按本函数明确行为选择最小验证；无固定单元/集成数量、覆盖率或形式 Gate。 |


## C26-F01 — `StartDD(nodeID, options)`

| Field | Current contract |
|---|---|
| Owner | PM14 / DD/Reinstall & Backup/Restore |
| Kind / points | orchestrator / 8 |
| Responsibility | 计划及备份后执行完整DD任务编排并持久化阶段。 |
| Input | 明确单节点重装选项 |
| Output | Task |
| Caller / actor | C02-F54 |
| Calls | C06-F01;C26-F02;C26-F03;C26-F04;C26-F05;C26-F06;C26-F07;C26-F08 |
| State / side effect | 仅操作本Function明确职责对应的领域状态或注入依赖；路径ownership见active_module_map。 |
| Result / debug | 计划/备份→记录脚本版本参数→准备→重启→确认目标系统→bootstrap→恢复→实际探测；仅本次明确授权可跳过备份失败。 |
| Minimal verification | 按本函数明确行为选择最小验证；无固定单元/集成数量、覆盖率或形式 Gate。 |


## C26-F02 — `CapturePreDDState(nodeID)`

| Field | Current contract |
|---|---|
| Owner | PM14 / DD/Reinstall & Backup/Restore |
| Kind / points | service / 8 |
| Responsibility | 拉取唯一运行配置、Core版本、身份/累计/策略、证书与ACME自治状态。 |
| Input | 节点 |
| Output | RestorePackage |
| Caller / actor | C26-F01 |
| Calls | C27-F03 |
| State / side effect | 仅操作本Function明确职责对应的领域状态或注入依赖；路径ownership见active_module_map。 |
| Result / debug | 失败允许 UI 强制继续 |
| Minimal verification | 按本函数明确行为选择最小验证；无固定单元/集成数量、覆盖率或形式 Gate。 |


## C26-F03 — `UploadOrInvokeDDScript(plan)`

| Field | Current contract |
|---|---|
| Owner | PM14 / DD/Reinstall & Backup/Restore |
| Kind / points | service / 8 |
| Responsibility | 下载/执行选定脚本。 |
| Input | DD plan |
| Output | CommandResult |
| Caller / actor | C26-F01 |
| Calls | C05-F05 |
| State / side effect | 仅操作本Function明确职责对应的领域状态或注入依赖；路径ownership见active_module_map。 |
| Result / debug | 记录脚本版本和命令 |
| Minimal verification | 按本函数明确行为选择最小验证；无固定单元/集成数量、覆盖率或形式 Gate。 |


## C26-F04 — `MarkDDRebooting(taskID)`

| Field | Current contract |
|---|---|
| Owner | PM14 / DD/Reinstall & Backup/Restore |
| Kind / points | service / 8 |
| Responsibility | 进入等待 SSH 阶段。 |
| Input | 任务 |
| Output | error |
| Caller / actor | C26-F01 |
| Calls | C06-F04;C05-F05 |
| State / side effect | 仅操作本Function明确职责对应的领域状态或注入依赖；路径ownership见active_module_map。 |
| Result / debug | SSH 中断不记任务失败 |
| Minimal verification | 按本函数明确行为选择最小验证；无固定单元/集成数量、覆盖率或形式 Gate。 |


## C26-F05 — `PollSSHAfterDD(nodeID, expected)`

| Field | Current contract |
|---|---|
| Owner | PM14 / DD/Reinstall & Backup/Restore |
| Kind / points | service / 8 |
| Responsibility | 周期重连并识别新系统。 |
| Input | IP/port |
| Output | SSHRecovery |
| Caller / actor | C26-F01;C26-F09 |
| Calls | C05-F10 |
| State / side effect | 仅操作本Function明确职责对应的领域状态或注入依赖；路径ownership见active_module_map。 |
| Result / debug | SSH可连不等于新系统完成；确认目标系统身份，超时由用户继续。 |
| Minimal verification | 按本函数明确行为选择最小验证；无固定单元/集成数量、覆盖率或形式 Gate。 |


## C26-F06 — `RebootstrapAfterDD(nodeID, restore)`

| Field | Current contract |
|---|---|
| Owner | PM14 / DD/Reinstall & Backup/Restore |
| Kind / points | service / 8 |
| Responsibility | 重新安装xnode、选定Core与systemd，再恢复既有状态。 |
| Input | 恢复包 |
| Output | TaskSteps |
| Caller / actor | C26-F01;C26-F09 |
| Calls | C07-F09 |
| State / side effect | 仅操作本Function明确职责对应的领域状态或注入依赖；路径ownership见active_module_map。 |
| Result / debug | 复用 Bootstrap 模块 |
| Minimal verification | 按本函数明确行为选择最小验证；无固定单元/集成数量、覆盖率或形式 Gate。 |


## C26-F07 — `RestoreNodeState(nodeID, restore)`

| Field | Current contract |
|---|---|
| Owner | PM14 / DD/Reinstall & Backup/Restore |
| Kind / points | service / 3 |
| Responsibility | 恢复配置、客户端策略、usage、证书策略。 |
| Input | RestorePackage |
| Output | RestoreReport |
| Caller / actor | C26-F01;C26-F09 |
| Calls | C27-F04 |
| State / side effect | 仅操作本Function明确职责对应的领域状态或注入依赖；路径ownership见active_module_map。 |
| Result / debug | 先恢复 state.db，再部署配置 |
| Minimal verification | 按本函数明确行为选择最小验证；无固定单元/集成数量、覆盖率或形式 Gate。 |


## C26-F08 — `FinalizeDD(nodeID)`

| Field | Current contract |
|---|---|
| Owner | PM14 / DD/Reinstall & Backup/Restore |
| Kind / points | service / 8 |
| Responsibility | 实际探测恢复后的Agent/Core/配置与限制，成功后完成DD。 |
| Input | 节点 |
| Output | NodeSnapshot |
| Caller / actor | C26-F01;C26-F09 |
| Calls | C22-F02;C06-F04 |
| State / side effect | 仅操作本Function明确职责对应的领域状态或注入依赖；路径ownership见active_module_map。 |
| Result / debug | 更新 Controller 状态 |
| Minimal verification | 按本函数明确行为选择最小验证；无固定单元/集成数量、覆盖率或形式 Gate。 |


## C26-F09 — `ResumeDDTask(taskID)`

| Field | Current contract |
|---|---|
| Owner | PM14 / DD/Reinstall & Backup/Restore |
| Kind / points | service / 8 |
| Responsibility | 从已持久化阶段继续。 |
| Input | 中断任务 |
| Output | Task |
| Caller / actor | C02-F01 |
| Calls | C01-F28;C26-F05;C26-F06;C26-F07;C26-F08 |
| State / side effect | 仅操作本Function明确职责对应的领域状态或注入依赖；路径ownership见active_module_map。 |
| Result / debug | 按持久化阶段继续；不重放已完成破坏性脚本。 |
| Minimal verification | 按本函数明确行为选择最小验证；无固定单元/集成数量、覆盖率或形式 Gate。 |


## C27-F01 — `BackupController()`

| Field | Current contract |
|---|---|
| Owner | PM14 / DD/Reinstall & Backup/Restore |
| Kind / points | service / 3 |
| Responsibility | SQLite + 配置文件打包。 |
| Input | 无 |
| Output | Artifact |
| Caller / actor | C02-F01 |
| Calls | C01-F03 |
| State / side effect | 仅操作本Function明确职责对应的领域状态或注入依赖；路径ownership见active_module_map。 |
| Result / debug | 从 UI 下载 |
| Minimal verification | 按本函数明确行为选择最小验证；无固定单元/集成数量、覆盖率或形式 Gate。 |


## C27-F02 — `RestoreController(file)`

| Field | Current contract |
|---|---|
| Owner | PM14 / DD/Reinstall & Backup/Restore |
| Kind / points | service / 8 |
| Responsibility | 校验基本格式并恢复。 |
| Input | 备份包 |
| Output | Task |
| Caller / actor | C02-F01 |
| Calls | C01-F04;C22-F01 |
| State / side effect | 仅操作本Function明确职责对应的领域状态或注入依赖；路径ownership见active_module_map。 |
| Result / debug | 恢复中心后先拉节点当前事实补账，再下发资格；不可从旧DB盲目重放命令。 |
| Minimal verification | 按本函数明确行为选择最小验证；无固定单元/集成数量、覆盖率或形式 Gate。 |


## C27-F03 — `BackupNode(nodeID)`

| Field | Current contract |
|---|---|
| Owner | PM14 / DD/Reinstall & Backup/Restore |
| Kind / points | service / 3 |
| Responsibility | 调用 xnode export-state 并下载。 |
| Input | 节点 |
| Output | Artifact |
| Caller / actor | C02-F01;C26-F02 |
| Calls | C05-F07;C05-F04 |
| State / side effect | 仅操作本Function明确职责对应的领域状态或注入依赖；路径ownership见active_module_map。 |
| Result / debug | 包含唯一运行配置/Core版本、稳定身份、计数/策略及证书与ACME自治状态。 |
| Minimal verification | 按本函数明确行为选择最小验证；无固定单元/集成数量、覆盖率或形式 Gate。 |


## C27-F04 — `RestoreNode(nodeID, package)`

| Field | Current contract |
|---|---|
| Owner | PM14 / DD/Reinstall & Backup/Restore |
| Kind / points | service / 3 |
| Responsibility | 上传并调用 xnode import-state。 |
| Input | 节点/备份 |
| Output | Task |
| Caller / actor | C02-F01;C26-F07 |
| Calls | C05-F06;C05-F05 |
| State / side effect | 仅操作本Function明确职责对应的领域状态或注入依赖；路径ownership见active_module_map。 |
| Result / debug | 恢复累计来源与中心已入账进度对齐后重新应用唯一配置和限制；缺失数据区间如实报告。 |
| Minimal verification | 按本函数明确行为选择最小验证；无固定单元/集成数量、覆盖率或形式 Gate。 |


## C27-F05 — `ExportNodeDraft(nodeID)`

| Field | Current contract |
|---|---|
| Owner | PM14 / DD/Reinstall & Backup/Restore |
| Kind / points | service / 3 |
| Responsibility | 导出中心 Draft。 |
| Input | 节点 |
| Output | JSON/YAML artifact |
| Caller / actor | backup/import/export HTTP API/task handler |
| Calls | C10-F01 |
| State / side effect | 仅操作本Function明确职责对应的领域状态或注入依赖；路径ownership见active_module_map。 |
| Result / debug | 可用于人工保存 |
| Minimal verification | 按本函数明确行为选择最小验证；无固定单元/集成数量、覆盖率或形式 Gate。 |


## C27-F06 — `ImportNodeDraft(nodeID, file)`

| Field | Current contract |
|---|---|
| Owner | PM14 / DD/Reinstall & Backup/Restore |
| Kind / points | service / 3 |
| Responsibility | 导入为 Draft。 |
| Input | 节点/文件 |
| Output | Draft |
| Caller / actor | backup/import/export HTTP API/task handler |
| Calls | C10-F03 |
| State / side effect | 仅操作本Function明确职责对应的领域状态或注入依赖；路径ownership见active_module_map。 |
| Result / debug | 不读取节点手工配置；调用 C10-F03 时显式提供目标 NodeID、Version 与完整 typed Draft，不由 F03 自动递增或建行 |
| Minimal verification | 按本函数明确行为选择最小验证；无固定单元/集成数量、覆盖率或形式 Gate。 |


## C28-F01 — `GetDashboardSummary()`

| Field | Current contract |
|---|---|
| Owner | PM09 / Telemetry, Events & Dashboard Read Models |
| Kind / points | service / 3 |
| Responsibility | persisted Snapshot readiness only; no Task data or live SSH |
| Input | 无 |
| Output | DashboardSummary |
| Caller / actor | C02-F58 |
| Calls | C01-F10;C01-F36 |
| State / side effect | 仅操作本Function明确职责对应的领域状态或注入依赖；路径ownership见active_module_map。 |
| Result / debug | persisted Snapshot readiness only; no Task data or live SSH |
| Minimal verification | 按本函数明确行为选择最小验证；无固定单元/集成数量、覆盖率或形式 Gate。 |


## C28-F02 — `GetNodeCards()`

| Field | Current contract |
|---|---|
| Owner | PM09 / Telemetry, Events & Dashboard Read Models |
| Kind / points | service / 3 |
| Responsibility | 每节点状态、内存、Xray、quota、客户端数。 |
| Input | 无 |
| Output | []NodeCard |
| Caller / actor | dashboard HTTP API |
| Calls | C03-F05 |
| State / side effect | 仅操作本Function明确职责对应的领域状态或注入依赖；路径ownership见active_module_map。 |
| Result / debug | 最多 5 节点优先完整展示 |
| Minimal verification | 按本函数明确行为选择最小验证；无固定单元/集成数量、覆盖率或形式 Gate。 |


## C28-F03 — `GetTrafficOverview(range)`

| Field | Current contract |
|---|---|
| Owner | PM09 / Telemetry, Events & Dashboard Read Models |
| Kind / points | service / 3 |
| Responsibility | 按节点/inbound/outbound/client 汇总。 |
| Input | 时间范围 |
| Output | TrafficOverview |
| Caller / actor | dashboard HTTP API |
| Calls | C01-F38;C23-F05 |
| State / side effect | 仅操作本Function明确职责对应的领域状态或注入依赖；路径ownership见active_module_map。 |
| Result / debug | 图表读取历史样本；用户全局B读PM10账本，不再次记账。 |
| Minimal verification | 按本函数明确行为选择最小验证；无固定单元/集成数量、覆盖率或形式 Gate。 |


## C28-F04 — `GetRecentTasks(limit)`

| Field | Current contract |
|---|---|
| Owner | PM09 / Telemetry, Events & Dashboard Read Models |
| Kind / points | service / 3 |
| Responsibility | 最近操作与结果。 |
| Input | 数量 |
| Output | []Task |
| Caller / actor | C02-F76 |
| Calls | C06-F09 |
| State / side effect | 仅操作本Function明确职责对应的领域状态或注入依赖；路径ownership见active_module_map。 |
| Result / debug | 点击进入日志 |
| Minimal verification | 按本函数明确行为选择最小验证；无固定单元/集成数量、覆盖率或形式 Gate。 |


## C28-F05 — `GetExpiringItems(days)`

| Field | Current contract |
|---|---|
| Owner | PM09 / Telemetry, Events & Dashboard Read Models |
| Kind / points | service / 3 |
| Responsibility | 客户端到期与证书到期。 |
| Input | 天数 |
| Output | ExpirySummary |
| Caller / actor | dashboard HTTP API |
| Calls | — |
| State / side effect | 仅操作本Function明确职责对应的领域状态或注入依赖；路径ownership见active_module_map。 |
| Result / debug | 节点本地执行状态为准 |
| Minimal verification | 按本函数明确行为选择最小验证；无固定单元/集成数量、覆盖率或形式 Gate。 |


## C29-F01 — `DashboardPage()`

| Field | Current contract |
|---|---|
| Owner | PM16 / Web Application & Operations UI |
| Kind / points | ui / 2 |
| Responsibility | 节点卡、总体流量、最近任务。 |
| Input | API data |
| Output | UI |
| Caller / actor | React router/user interaction |
| Calls | C02-F58 |
| State / side effect | 只维护UI/query状态，真实业务状态由API返回。 |
| Result / debug | 加载错误按模块显示 |
| Minimal verification | 按本函数明确行为选择最小验证；无固定单元/集成数量、覆盖率或形式 Gate。 |


## C29-F02 — `NodesPage()`

| Field | Current contract |
|---|---|
| Owner | PM16 / Web Application & Operations UI |
| Kind / points | ui / 2 |
| Responsibility | 新增、测试 SSH、复制、Bootstrap。 |
| Input | Node list |
| Output | UI |
| Caller / actor | React router/user interaction |
| Calls | C02-F08 |
| State / side effect | 只维护UI/query状态，真实业务状态由API返回。 |
| Result / debug | 不隐藏离线节点 |
| Minimal verification | 按本函数明确行为选择最小验证；无固定单元/集成数量、覆盖率或形式 Gate。 |


## C29-F03 — `NodeOverviewTab(nodeID)`

| Field | Current contract |
|---|---|
| Owner | PM16 / Web Application & Operations UI |
| Kind / points | ui / 2 |
| Responsibility | 显示系统/Core/唯一运行配置/证书/流量摘要。 |
| Input | Node detail |
| Output | UI |
| Caller / actor | React router/user interaction |
| Calls | — |
| State / side effect | 只维护UI/query状态，真实业务状态由API返回。 |
| Result / debug | 提供即时刷新 |
| Minimal verification | 按本函数明确行为选择最小验证；无固定单元/集成数量、覆盖率或形式 Gate。 |


## C29-F04 — `NodeXrayEditor(nodeID)`

| Field | Current contract |
|---|---|
| Owner | PM16 / Web Application & Operations UI |
| Kind / points | ui / 2 |
| Responsibility | 入站、出站、客户端、transport/security 分栏。 |
| Input | Draft |
| Output | UI |
| Caller / actor | React router/user interaction |
| Calls | — |
| State / side effect | 只维护UI/query状态，真实业务状态由API返回。 |
| Result / debug | 保存 Draft 与 Push 分离 |
| Minimal verification | 按本函数明确行为选择最小验证；无固定单元/集成数量、覆盖率或形式 Gate。 |


## C29-F05 — `InboundEditor()`

| Field | Current contract |
|---|---|
| Owner | PM16 / Web Application & Operations UI |
| Kind / points | ui / 2 |
| Responsibility | 协议、传输、安全分步表单。 |
| Input | Inbound schema |
| Output | UI |
| Caller / actor | React router/user interaction |
| Calls | — |
| State / side effect | 只维护UI/query状态，真实业务状态由API返回。 |
| Result / debug | 兼容矩阵动态过滤但不混合命名 |
| Minimal verification | 按本函数明确行为选择最小验证；无固定单元/集成数量、覆盖率或形式 Gate。 |


## C29-F06 — `OutboundEditor()`

| Field | Current contract |
|---|---|
| Owner | PM16 / Web Application & Operations UI |
| Kind / points | ui / 2 |
| Responsibility | Freedom/中转/WARP 等。 |
| Input | Outbound schema |
| Output | UI |
| Caller / actor | React router/user interaction |
| Calls | — |
| State / side effect | 只维护UI/query状态，真实业务状态由API返回。 |
| Result / debug | 每入站选择默认出站 |
| Minimal verification | 按本函数明确行为选择最小验证；无固定单元/集成数量、覆盖率或形式 Gate。 |


## C29-F07 — `AdvancedStreamEditor()`

| Field | Current contract |
|---|---|
| Owner | PM16 / Web Application & Operations UI |
| Kind / points | ui / 2 |
| Responsibility | 常用字段 + 折叠高级字段。 |
| Input | sockopt/finalmask/xmux |
| Output | UI |
| Caller / actor | React router/user interaction |
| Calls | — |
| State / side effect | 只维护UI/query状态，真实业务状态由API返回。 |
| Result / debug | Raw JSON 可见 |
| Minimal verification | 按本函数明确行为选择最小验证；无固定单元/集成数量、覆盖率或形式 Gate。 |


## C29-F08 — `ClientsPage()`

| Field | Current contract |
|---|---|
| Owner | PM16 / Web Application & Operations UI |
| Kind / points | ui / 2 |
| Responsibility | 显示用户全局B、启用/到期、节点绑定、各节点贡献与同步状态。 |
| Input | global clients |
| Output | UI |
| Caller / actor | React router/user interaction |
| Calls | — |
| State / side effect | 只维护UI/query状态，真实业务状态由API返回。 |
| Result / debug | 创建一次，多节点复用 |
| Minimal verification | 按本函数明确行为选择最小验证；无固定单元/集成数量、覆盖率或形式 Gate。 |


## C29-F09 — `TemplatesPage()`

| Field | Current contract |
|---|---|
| Owner | PM16 / Web Application & Operations UI |
| Kind / points | ui / 2 |
| Responsibility | 保存和实例化配置。 |
| Input | templates |
| Output | UI |
| Caller / actor | React router/user interaction |
| Calls | — |
| State / side effect | 只维护UI/query状态，真实业务状态由API返回。 |
| Result / debug | 不做自动模板同步 |
| Minimal verification | 按本函数明确行为选择最小验证；无固定单元/集成数量、覆盖率或形式 Gate。 |


## C29-F10 — `DeploymentsPage()`

| Field | Current contract |
|---|---|
| Owner | PM16 / Web Application & Operations UI |
| Kind / points | ui / 2 |
| Responsibility | Diff、Compile、Push、Rollback、日志。 |
| Input | tasks/revisions |
| Output | UI |
| Caller / actor | React router/user interaction |
| Calls | — |
| State / side effect | 只维护UI/query状态，真实业务状态由API返回。 |
| Result / debug | 每个步骤可 debug |
| Minimal verification | 按本函数明确行为选择最小验证；无固定单元/集成数量、覆盖率或形式 Gate。 |


## C29-F11 — `StatisticsPage()`

| Field | Current contract |
|---|---|
| Owner | PM16 / Web Application & Operations UI |
| Kind / points | ui / 2 |
| Responsibility | 节点/inbound/outbound/client 统计。 |
| Input | traffic APIs |
| Output | UI |
| Caller / actor | React router/user interaction |
| Calls | — |
| State / side effect | 只维护UI/query状态，真实业务状态由API返回。 |
| Result / debug | 显示计量模式 |
| Minimal verification | 按本函数明确行为选择最小验证；无固定单元/集成数量、覆盖率或形式 Gate。 |


## C29-F12 — `CertificatesPage()`

| Field | Current contract |
|---|---|
| Owner | PM16 / Web Application & Operations UI |
| Kind / points | ui / 2 |
| Responsibility | CF DNS、签发、续签、绑定。 |
| Input | domain/cert |
| Output | UI |
| Caller / actor | React router/user interaction |
| Calls | — |
| State / side effect | 只维护UI/query状态，真实业务状态由API返回。 |
| Result / debug | 显示节点本地状态 |
| Minimal verification | 按本函数明确行为选择最小验证；无固定单元/集成数量、覆盖率或形式 Gate。 |


## C29-F13 — `SystemPage(nodeID)`

| Field | Current contract |
|---|---|
| Owner | PM16 / Web Application & Operations UI |
| Kind / points | ui / 2 |
| Responsibility | 更新内核、升级、优化、命令。 |
| Input | system ops |
| Output | UI |
| Caller / actor | React router/user interaction |
| Calls | C02-F08;C02-F50 |
| State / side effect | 只维护UI/query状态，真实业务状态由API返回。 |
| Result / debug | Web 控制 |
| Minimal verification | 按本函数明确行为选择最小验证；无固定单元/集成数量、覆盖率或形式 Gate。 |


## C29-F14 — `DDPage(nodeID)`

| Field | Current contract |
|---|---|
| Owner | PM16 / Web Application & Operations UI |
| Kind / points | ui / 8 |
| Responsibility | 重装与回填进度。 |
| Input | DD options/status |
| Output | UI |
| Caller / actor | React router/user interaction |
| Calls | — |
| State / side effect | 只维护UI/query状态，真实业务状态由API返回。 |
| Result / debug | 仅单节点 |
| Minimal verification | 按本函数明确行为选择最小验证；无固定单元/集成数量、覆盖率或形式 Gate。 |


## C29-F15 — `SubscriptionExportDialog()`

| Field | Current contract |
|---|---|
| Owner | PM16 / Web Application & Operations UI |
| Kind / points | ui / 2 |
| Responsibility | 生成并下载静态文件。 |
| Input | client selection |
| Output | UI |
| Caller / actor | React router/user interaction |
| Calls | — |
| State / side effect | 只维护UI/query状态，真实业务状态由API返回。 |
| Result / debug | 无公网 URL |
| Minimal verification | 按本函数明确行为选择最小验证；无固定单元/集成数量、覆盖率或形式 Gate。 |


## C29-F16 — `RawConfigDebugPanel()`

| Field | Current contract |
|---|---|
| Owner | PM16 / Web Application & Operations UI |
| Kind / points | ui / 2 |
| Responsibility | 查看最终配置、Diff 和错误 path。 |
| Input | Draft/IR/JSON/trace |
| Output | UI |
| Caller / actor | React router/user interaction |
| Calls | — |
| State / side effect | 只维护UI/query状态，真实业务状态由API返回。 |
| Result / debug | 主要 Debug 工具 |
| Minimal verification | 按本函数明确行为选择最小验证；无固定单元/集成数量、覆盖率或形式 Gate。 |


## C29-F17 — `TasksPage()`

| Field | Current contract |
|---|---|
| Owner | PM16 / Web Application & Operations UI |
| Kind / points | ui / 2 |
| Responsibility | 独立/tasks任务历史页；消费GET /api/v1/tasks?limit=20，九字段原样展示，payload仅作opaque JSON。 |
| Input | GET /api/v1/tasks?limit=20 |
| Output | UI |
| Caller / actor | React router/user interaction |
| Calls | C02-F76 |
| State / side effect | 仅操作本Function明确职责对应的领域状态或注入依赖；路径ownership见active_module_map。 |
| Result / debug | 独立 /tasks；九字段 wire 原样展示且 payload 仅作 opaque JSON |
| Minimal verification | 按本函数明确行为选择最小验证；无固定单元/集成数量、覆盖率或形式 Gate。 |


## N00-F01 — `InitNode(config)`

| Field | Current contract |
|---|---|
| Owner | PM01 / Node Platform Foundation |
| Kind / points | service / 3 |
| Responsibility | 创建目录、state.db、默认 meta。 |
| Input | 稳定node_id及canonical Agent config |
| Output | InitResult |
| Caller / actor | xnode bootstrap CLI |
| Calls | N03-F01;N03-F02;N03-F04;N03-F05 |
| State / side effect | 仅操作本Function明确职责对应的领域状态或注入依赖；路径ownership见active_module_map。 |
| Result / debug | 写/etc/xui/agent/config.json，初始化DB；不从备用来源猜Core/API地址。 |
| Minimal verification | 按本函数明确行为选择最小验证；无固定单元/集成数量、覆盖率或形式 Gate。 |


## N00-F02 — `InstallAgent(binary)`

| Field | Current contract |
|---|---|
| Owner | PM01 / Node Platform Foundation |
| Kind / points | service / 3 |
| Responsibility | 安装 xnode-agent 与 xnode。 |
| Input | binary path |
| Output | InstallResult |
| Caller / actor | xnode bootstrap CLI |
| Calls | — |
| State / side effect | 仅操作本Function明确职责对应的领域状态或注入依赖；路径ownership见active_module_map。 |
| Result / debug | 显示版本 |
| Minimal verification | 按本函数明确行为选择最小验证；无固定单元/集成数量、覆盖率或形式 Gate。 |


## N00-F03 — `InstallSystemdUnits(templates)` / `UnitInstaller.BindXrayService(binary, configPath)`

| Field | Current contract |
|---|---|
| Owner | PM01 / Node Platform Foundation |
| Kind / points | service / 3 |
| Responsibility | 安装所给 unit 模板；提供固定 xray.service 的单配置绑定。 |
| Input | unit templates；Xray 绑定接收已有绝对 binary 与有效单配置路径。配置有效性、停止态、文件独占和限制构造由 caller 负责。 |
| Output | error；nil 只表示真实写入、daemon-reload 和加载来源核对成功，不表示启动/ready/运行 revision。 |
| Caller / actor | xnode bootstrap CLI;N04-F02 |
| Calls | — |
| State / side effect | 仅写 unit 与 daemon-reload，不启停/enable、不下载或生成配置、不写运行状态。Agent/通用 Install 语义保持。 |
| Result / debug | 固定 xray.service；env -u 清除 xray.location.confdir 与 XRAY_LOCATION_CONFDIR 后 exec binary run -config path。加载 FragmentPath 必须匹配写入文件且 DropInPaths 为空；拒绝 DryRun 与已有 drop-in，保留覆盖文件不删除。写入/reload/show 失败保留 cause；失败可能已写 unit/reload，不承诺回滚。 |
| Minimal verification | 真实模板→临时文件写入→reload/show；单配置 argv/env 清理、失败 cause/drop-in 拒绝与 Agent 回归。未运行 systemd/Xray 不声称已启动。 |

具体签名、Reference 和证明见 [PM01 N00-F03](../pm/PM01/workers/n00-f03-xray-service-1188.md)。N04-F02 消费后负责启动及实际进程/状态核对。


## N00-F04 — `CreateNodeDirectories()`

| Field | Current contract |
|---|---|
| Owner | PM01 / Node Platform Foundation |
| Kind / points | service / 3 |
| Responsibility | 创建 etc/var/opt/run 路径。 |
| Input | 无 |
| Output | LayoutReport |
| Caller / actor | xnode bootstrap CLI |
| Calls | — |
| State / side effect | 仅操作本Function明确职责对应的领域状态或注入依赖；路径ownership见active_module_map。 |
| Result / debug | 权限失败明确路径 |
| Minimal verification | 按本函数明确行为选择最小验证；无固定单元/集成数量、覆盖率或形式 Gate。 |


## N00-F05 — `DetectNodeEnvironment()`

| Field | Current contract |
|---|---|
| Owner | PM01 / Node Platform Foundation |
| Kind / points | service / 3 |
| Responsibility | Debian/arch/systemd/资源。 |
| Input | 无 |
| Output | EnvironmentReport |
| Caller / actor | xnode bootstrap CLI |
| Calls | — |
| State / side effect | 仅操作本Function明确职责对应的领域状态或注入依赖；路径ownership见active_module_map。 |
| Result / debug | 供 bootstrap |
| Minimal verification | 按本函数明确行为选择最小验证；无固定单元/集成数量、覆盖率或形式 Gate。 |


## N00-F06 — `UpgradeNodePackage(binary)`

| Field | Current contract |
|---|---|
| Owner | PM01 / Node Platform Foundation |
| Kind / points | service / 3 |
| Responsibility | 替换 xnode/agent 并重启 agent。 |
| Input | 新二进制 |
| Output | UpgradeResult |
| Caller / actor | xnode bootstrap CLI |
| Calls | — |
| State / side effect | 仅操作本Function明确职责对应的领域状态或注入依赖；路径ownership见active_module_map。 |
| Result / debug | 版本可回显 |
| Minimal verification | 按本函数明确行为选择最小验证；无固定单元/集成数量、覆盖率或形式 Gate。 |


## N01-F01 — `RunAgent(ctx context.Context, cfg AgentConfig) error`

| Field | Current contract |
|---|---|
| Owner | PM01 / Node Platform Foundation |
| Kind / points | orchestrator / 5 |
| Responsibility | 打开 Node DB、启动 UDS；#1433 子片装配生产 `snapshot`，完整目标仍包括启动周期任务。 |
| Input | 已由唯一 canonical 路径严格加载的 AgentConfig；进程 main 调用 N01-F02，RunAgent 消费该值。 |
| Output | error |
| Caller / actor | systemd xnode-agent service |
| Calls | N01-F02;N03-F01;N03-F02;N02-F01;N01-F03;N02-F02;N02-F03;N03-F04;N02-F08;N10-F07 |
| State / side effect | #1433 子片在同一已迁移 Node DB 读取 Meta `node.id`，绑定真实 system/xray/running_config/traffic/certificates 五源至 N10-F07，构造 N02-F08 并注册唯一 `snapshot` handler；ServeCommands 承载 UDS，进程 context 取消时关闭 listener 与 DB。缺失/空身份失败启动，不生成身份、不重置 Core 计数；DB/PEM/配置由外部预备。其余命令、scheduler、Bootstrap writer 与部署仍待后续。 |
| Result / debug | `snapshot` 保留 `command.xui/v1` 请求关联及 `snapshot.xui/v1` 五段原值/耗时/分段错误；`ok=true` 仅表示 JSON 输出。CLI 已原样转发 NDJSON；完整 Agent 生命周期和周期任务仍未闭合。 |
| Minimal verification | 按本函数明确行为选择最小验证；无固定单元/集成数量、覆盖率或形式 Gate。 |


## N01-F02 — `LoadAgentConfig()`

| Field | Current contract |
|---|---|
| Owner | PM01 / Node Platform Foundation |
| Kind / points | service / 3 |
| Responsibility | 严格解码 traffic/path 与 nested `core.type`/`core.api_address`，形成 core-neutral AgentConfig；P0 只接受 Xray。 |
| Input | /etc/xui/agent/config.json |
| Output | AgentConfig |
| Caller / actor | N01-F01 |
| Calls | — |
| State / side effect | 仅操作本Function明确职责对应的领域状态或注入依赖；路径ownership见active_module_map。 |
| Result / debug | strict JSON；traffic 默认 5s；core.type=xray 与 loopback core.api_address 必填且无默认端口；失败 node.agent_config_load_failed |
| Minimal verification | 按本函数明确行为选择最小验证；无固定单元/集成数量、覆盖率或形式 Gate。 |


## N01-F03 — `StartSchedulers(ctx)`

| Field | Current contract |
|---|---|
| Owner | PM01 / Node Platform Foundation |
| Kind / points | service / 3 |
| Responsibility | 启动 traffic/health/cert/cleanup ticker。 |
| Input | Agent deps |
| Output | error |
| Caller / actor | N01-F01 |
| Calls | N05-F01;N06-F01;N09-F04;N12-F06;N06-F11;N06-F05 |
| State / side effect | 仅操作本Function明确职责对应的领域状态或注入依赖；路径ownership见active_module_map。 |
| Result / debug | 调度采集、节点周期重置和证书续签；日常限制链先N06-F01评估再N06-F05执行，错误明确记录。 |
| Minimal verification | 按本函数明确行为选择最小验证；无固定单元/集成数量、覆盖率或形式 Gate。 |


## N01-F04 — `AgentHealth()`

| Field | Current contract |
|---|---|
| Owner | PM01 / Node Platform Foundation |
| Kind / points | service / 3 |
| Responsibility | 返回 uptime、goroutine、DB 与 active Core 状态；公共字段为 `core_type`/`core_healthy`，P0 adapter 检查 `xray.service`。 |
| Input | caller-owned DB、Core health probe |
| Output | AgentHealth |
| Caller / actor | N02-F07 |
| Calls | — |
| State / side effect | 仅操作本Function明确职责对应的领域状态或注入依赖；路径ownership见active_module_map。 |
| Result / debug | 仅Ping既有DB；成功完成检查返回已知字段与组件unhealthy状态，命令无法执行才返回错误。 |
| Minimal verification | 按本函数明确行为选择最小验证；无固定单元/集成数量、覆盖率或形式 Gate。 |


## N01-F05 — `ReloadAgentConfig()`

| Field | Current contract |
|---|---|
| Owner | PM01 / Node Platform Foundation |
| Kind / points | service / 3 |
| Responsibility | 配置变更后重载非关键参数。 |
| Input | 无 |
| Output | error |
| Caller / actor | systemd xnode-agent service |
| Calls | — |
| State / side effect | 仅操作本Function明确职责对应的领域状态或注入依赖；路径ownership见active_module_map。 |
| Result / debug | 无需重启 Xray |
| Minimal verification | 按本函数明确行为选择最小验证；无固定单元/集成数量、覆盖率或形式 Gate。 |


## N01-F06 — `ShutdownAgent(ctx)`

| Field | Current contract |
|---|---|
| Owner | PM01 / Node Platform Foundation |
| Kind / points | service / 3 |
| Responsibility | 停止接单、提交当前 delta、关闭 UDS/DB。 |
| Input | 信号 |
| Output | error |
| Caller / actor | systemd xnode-agent service |
| Calls | N05-F01 |
| State / side effect | 仅操作本Function明确职责对应的领域状态或注入依赖；路径ownership见active_module_map。 |
| Result / debug | AGENT_STOP |
| Minimal verification | 按本函数明确行为选择最小验证；无固定单元/集成数量、覆盖率或形式 Gate。 |


## N02-F01 — `ListenUnixSocket(path)`

| Field | Current contract |
|---|---|
| Owner | PM01 / Node Platform Foundation |
| Kind / points | service / 3 |
| Responsibility | 监听canonical /run/xui/agent.sock。 |
| Input | exact non-empty filesystem socket path; caller resolves default /run/xui/agent.sock |
| Output | owned listener holding path+.lock through Close cleanup |
| Caller / actor | N01-F01 |
| Calls | — |
| State / side effect | 只做注册/传输适配；副作用由所列领域callee负责。 |
| Result / debug | NODE_IPC_LISTEN; non-blocking lifetime flock serializes stale cleanup/bind/Close |
| Minimal verification | 按本函数明确行为选择最小验证；无固定单元/集成数量、覆盖率或形式 Gate。 |


## N02-F02 — `RegisterCommand(name, handler)`

| Field | Current contract |
|---|---|
| Owner | PM01 / Node Platform Foundation |
| Kind / points | service / 3 |
| Responsibility | 注册deployment/runtime/traffic/certificate/system命令。 |
| Input | 命令名/handler |
| Output | 无 |
| Caller / actor | N01-F01 |
| Calls | — |
| State / side effect | 只做注册/传输适配；副作用由所列领域callee负责。 |
| Result / debug | 重复命令失败启动 |
| Minimal verification | 按本函数明确行为选择最小验证；无固定单元/集成数量、覆盖率或形式 Gate。 |


## N02-F03 — `HandleCommand(conn)`

| Field | Current contract |
|---|---|
| Owner | PM01 / Node Platform Foundation |
| Kind / points | service / 3 |
| Responsibility | 解码请求、调用 handler、编码响应。 |
| Input | UDS connection |
| Output | CommandResponse |
| Caller / actor | N01-F01 |
| Calls | N02-F04;N02-F06;N02-F05;N02-F07;N02-F08;N02-F09;N02-F10;N02-F12;N02-F13;N02-F14;N02-F15;N02-F16;N02-F17;N02-F18;N02-F19;N02-F20;N02-F21;N02-F22;N02-F23;N07-F02;N07-F07;N08-F04;N09-F02;N11-F01;N11-F05;N11-F06;N11-F07;N06-F01;N06-F05 |
| State / side effect | 只做注册/传输适配；副作用由所列领域callee负责。 |
| Result / debug | 带 request_id |
| Minimal verification | 按本函数明确行为选择最小验证；无固定单元/集成数量、覆盖率或形式 Gate。 |


## N02-F04 — `ValidateCommandVersion(req)`

| Field | Current contract |
|---|---|
| Owner | PM01 / Node Platform Foundation |
| Kind / points | pure_or_adapter / 2 |
| Responsibility | 检查契约版本。 |
| Input | schema_version |
| Output | error |
| Caller / actor | N02-F03 |
| Calls | — |
| State / side effect | 只做注册/传输适配；副作用由所列领域callee负责。 |
| Result / debug | 不兼容返回 COMMAND_VERSION_UNSUPPORTED |
| Minimal verification | 按本函数明确行为选择最小验证；无固定单元/集成数量、覆盖率或形式 Gate。 |


## N02-F05 — `StreamCommandLogs(req, writer)`

| Field | Current contract |
|---|---|
| Owner | PM01 / Node Platform Foundation |
| Kind / points | service / 3 |
| Responsibility | 逐行 JSON event。 |
| Input | 长任务日志 |
| Output | 无 |
| Caller / actor | N02-F03 |
| Calls | — |
| State / side effect | 只做注册/传输适配；副作用由所列领域callee负责。 |
| Result / debug | xnode CLI 转发到 SSH stdout |
| Minimal verification | 按本函数明确行为选择最小验证；无固定单元/集成数量、覆盖率或形式 Gate。 |


## N02-F06 — `RecoverCommandPanic(handler)`

| Field | Current contract |
|---|---|
| Owner | PM01 / Node Platform Foundation |
| Kind / points | service / 3 |
| Responsibility | 避免 Agent 进程因单命令退出。 |
| Input | handler |
| Output | error response |
| Caller / actor | N02-F03 |
| Calls | — |
| State / side effect | 只做注册/传输适配；副作用由所列领域callee负责。 |
| Result / debug | 记录 stack 供 debug |
| Minimal verification | 按本函数明确行为选择最小验证；无固定单元/集成数量、覆盖率或形式 Gate。 |


## N02-F07 — `HandleAgentHealth(req)`

| Field | Current contract |
|---|---|
| Owner | PM01 / Node Platform Foundation |
| Kind / points | transport / 3 |
| Responsibility | Invoke an AgentHealthProvider callback injected during N01 startup; N02 does not import N01. |
| Input | CommandRequest |
| Output | AgentHealth |
| Caller / actor | N02-F03 |
| Calls | N01-F04 |
| State / side effect | 只做注册/传输适配；副作用由所列领域callee负责。 |
| Result / debug | 成功健康查询包含core_type/core_healthy及部分字段；组件unhealthy不使dispatcher丢弃data。 |
| Minimal verification | 按本函数明确行为选择最小验证；无固定单元/集成数量、覆盖率或形式 Gate。 |


## N02-F08 — `NewSnapshotHandler(provider NodeSnapshotProvider) command.Handler`

| Field | Current contract |
|---|---|
| Owner | PM09 / Telemetry, Events & Dashboard Read Models |
| Kind / points | transport / 3 |
| Responsibility | Build snapshot JSON. |
| Input | 非nil NodeSnapshotProvider（真实 N10-F07 service）；handler 接收 context.Context 与完整 CommandRequest JSON，snapshot 命令无业务参数；request 版本/公共信封/分帧由 N02-F03/F04负责，data 版本由本 handler 提供。 |
| Output | data.schema_version=snapshot.xui/v1 和五段 system/xray/running_config/traffic/certificates JSON；各段 value 保留原DTO、duration_ns 为 int64 纳秒、error 为 null 或原 Err.Error() 文本；返回 []byte,error 适配 command.Handler。 |
| Caller / actor | N02-F03;N01-F01 |
| Calls | N10-F07 |
| State / side effect | constructor 只绑定；每次调用一次 GetNodeSnapshot(ctx)，原传context；只做wire适配、不写状态、不缓存、不注册或拥有provider生命周期；N01-F01 负责生产构造、registry 注册及 DB/provider 生命周期；多源及DB/文件观察非原子。 |
| Result / debug | CMD_SNAPSHOT；段失败保留value与可读cause且handler返回nil error，command ok仅表示JSON输出成功；F01/F02内部Unavailable保留，nil外error不代表ready；请求解码/编码失败才返回handler error。 |
| Minimal verification | 按本函数明确行为选择最小验证；无固定单元/集成数量、覆盖率或形式 Gate。 |


## N02-F09 — `HandleDeployApply(req)`

| Field | Current contract |
|---|---|
| Owner | PM08 / Node Core Runtime & Deployment Apply |
| Kind / points | transport / 3 |
| Responsibility | Execute full bundle apply sequence. |
| Input | bundle path/options |
| Output | NodeApplyResult |
| Caller / actor | N02-F03 |
| Calls | N08-F06 |
| State / side effect | 只做注册/传输适配；副作用由所列领域callee负责。 |
| Result / debug | CMD_DEPLOY_APPLY |
| Minimal verification | 按本函数明确行为选择最小验证；无固定单元/集成数量、覆盖率或形式 Gate。 |


## N02-F10 — `HandleRuntimeStatus(req)`

| Field | Current contract |
|---|---|
| Owner | PM08 / Node Core Runtime & Deployment Apply |
| Kind / points | transport / 3 |
| Responsibility | CMD_RUNTIME_STATUS |
| Input | CommandRequest |
| Output | *RunningConfigState；缺记录 nil,nil（IPC 为 null） |
| Caller / actor | N02-F03 |
| Calls | N07-F01 |
| State / side effect | 只做注册/传输适配；副作用由所列领域callee负责。 |
| Result / debug | CMD_RUNTIME_STATUS |
| Minimal verification | 按本函数明确行为选择最小验证；无固定单元/集成数量、覆盖率或形式 Gate。 |

具体可调用合同与最小证明见 [PM08 #1182](../pm/PM08/workers/running-state-1182.md)。单例字段为 sourceRevisionId/requestedRevisionId/runningRevisionId、coreType/coreVersion/binaryPath/configPath、runtimeState/status；旧 active 仅未核实来源，读取错误保留 cause，不据 PID 或文件推定已应用。本片只有真实存储与 service→runtime.status/PM09 collector，生产 Agent composition 和完整 Apply 尚未交付。


## N02-F12 — `HandleTrafficReset(req)`

| Field | Current contract |
|---|---|
| Owner | PM10 / Traffic, Quota & Node Autonomy |
| Kind / points | transport / 3 |
| Responsibility | 重置本地节点A周期并重算有效限制。 |
| Input | 本节点nodeID；只重置节点A周期 |
| Output | ResetResult |
| Caller / actor | N02-F03 |
| Calls | N05-F08 |
| State / side effect | 只做注册/传输适配；副作用由所列领域callee负责。 |
| Result / debug | CMD_TRAFFIC_RESET |
| Minimal verification | 按本函数明确行为选择最小验证；无固定单元/集成数量、覆盖率或形式 Gate。 |


## N02-F13 — `HandleCertificateIssue(req)`

| Field | Current contract |
|---|---|
| Owner | PM12 / Domain, Cloudflare & Certificate Autonomy |
| Kind / points | transport / 3 |
| Responsibility | Issue certificate. |
| Input | profile_id |
| Output | CertificateState |
| Caller / actor | N02-F03 |
| Calls | N09-F03 |
| State / side effect | 只做注册/传输适配；副作用由所列领域callee负责。 |
| Result / debug | CMD_CERT_ISSUE |
| Minimal verification | 按本函数明确行为选择最小验证；无固定单元/集成数量、覆盖率或形式 Gate。 |


## N02-F14 — `HandleCertificateRenew(req)`

| Field | Current contract |
|---|---|
| Owner | PM12 / Domain, Cloudflare & Certificate Autonomy |
| Kind / points | transport / 3 |
| Responsibility | Run renewal path. |
| Input | profile_id、force=true（手动）；周期由scheduler调用 |
| Output | RenewReport |
| Caller / actor | N02-F03 |
| Calls | N09-F04 |
| State / side effect | 只做注册/传输适配；副作用由所列领域callee负责。 |
| Result / debug | 指定profile强制续签参数原样传递。 |
| Minimal verification | 按本函数明确行为选择最小验证；无固定单元/集成数量、覆盖率或形式 Gate。 |


## N02-F15 — `HandleKernelList(req)`

| Field | Current contract |
|---|---|
| Owner | PM13 / System Operations |
| Kind / points | transport / 3 |
| Responsibility | List kernels. |
| Input | CommandRequest |
| Output | Kernel[] |
| Caller / actor | N02-F03 |
| Calls | N11-F03 |
| State / side effect | 只做注册/传输适配；副作用由所列领域callee负责。 |
| Result / debug | CMD_KERNEL_LIST |
| Minimal verification | 按本函数明确行为选择最小验证；无固定单元/集成数量、覆盖率或形式 Gate。 |


## N02-F16 — `HandleKernelInstall(req)`

| Field | Current contract |
|---|---|
| Owner | PM13 / System Operations |
| Kind / points | transport / 3 |
| Responsibility | Install kernel. |
| Input | package |
| Output | InstallResult |
| Caller / actor | N02-F03 |
| Calls | N11-F04 |
| State / side effect | 只做注册/传输适配；副作用由所列领域callee负责。 |
| Result / debug | CMD_KERNEL_INSTALL |
| Minimal verification | 按本函数明确行为选择最小验证；无固定单元/集成数量、覆盖率或形式 Gate。 |


## N02-F17 — `HandleSystemUpgrade(req)`

| Field | Current contract |
|---|---|
| Owner | PM13 / System Operations |
| Kind / points | transport / 3 |
| Responsibility | Upgrade system. |
| Input | mode |
| Output | UpgradeResult |
| Caller / actor | N02-F03 |
| Calls | N11-F02 |
| State / side effect | 只做注册/传输适配；副作用由所列领域callee负责。 |
| Result / debug | CMD_SYSTEM_UPGRADE |
| Minimal verification | 按本函数明确行为选择最小验证；无固定单元/集成数量、覆盖率或形式 Gate。 |


## N02-F18 — `HandleSystemReboot(req)`

| Field | Current contract |
|---|---|
| Owner | PM13 / System Operations |
| Kind / points | transport / 3 |
| Responsibility | Reboot node. |
| Input | CommandRequest |
| Output | RebootAccepted |
| Caller / actor | N02-F03 |
| Calls | N11-F08 |
| State / side effect | 只做注册/传输适配；副作用由所列领域callee负责。 |
| Result / debug | CMD_SYSTEM_REBOOT |
| Minimal verification | 按本函数明确行为选择最小验证；无固定单元/集成数量、覆盖率或形式 Gate。 |


## N02-F19 — `HandleCustomCommand(req)`

| Field | Current contract |
|---|---|
| Owner | PM13 / System Operations |
| Kind / points | transport / 3 |
| Responsibility | Run user command. |
| Input | command/stdin |
| Output | CommandResult |
| Caller / actor | N02-F03 |
| Calls | N11-F09 |
| State / side effect | 只做注册/传输适配；副作用由所列领域callee负责。 |
| Result / debug | CMD_CUSTOM_COMMAND |
| Minimal verification | 按本函数明确行为选择最小验证；无固定单元/集成数量、覆盖率或形式 Gate。 |


## N02-F20 — `HandleStateExport(req)`

| Field | Current contract |
|---|---|
| Owner | PM09 / Telemetry, Events & Dashboard Read Models |
| Kind / points | transport / 3 |
| Responsibility | Export node state. |
| Input | output |
| Output | StatePackage |
| Caller / actor | N02-F03 |
| Calls | N12-F04 |
| State / side effect | 只做注册/传输适配；副作用由所列领域callee负责。 |
| Result / debug | CMD_STATE_EXPORT |
| Minimal verification | 按本函数明确行为选择最小验证；无固定单元/集成数量、覆盖率或形式 Gate。 |


## N02-F21 — `HandleStateImport(req)`

| Field | Current contract |
|---|---|
| Owner | PM09 / Telemetry, Events & Dashboard Read Models |
| Kind / points | transport / 3 |
| Responsibility | Import node state. |
| Input | package |
| Output | RestoreReport |
| Caller / actor | N02-F03 |
| Calls | N12-F05 |
| State / side effect | 只做注册/传输适配；副作用由所列领域callee负责。 |
| Result / debug | CMD_STATE_IMPORT |
| Minimal verification | 按本函数明确行为选择最小验证；无固定单元/集成数量、覆盖率或形式 Gate。 |


## N02-F22 — `HandleEventList(req)`

| Field | Current contract |
|---|---|
| Owner | PM09 / Telemetry, Events & Dashboard Read Models |
| Kind / points | transport / 3 |
| Responsibility | List events. |
| Input | after/limit |
| Output | NodeEvent[] |
| Caller / actor | N02-F03 |
| Calls | N12-F02 |
| State / side effect | 只做注册/传输适配；副作用由所列领域callee负责。 |
| Result / debug | CMD_EVENT_LIST |
| Minimal verification | 按本函数明确行为选择最小验证；无固定单元/集成数量、覆盖率或形式 Gate。 |


## N02-F23 — `HandleEventAck(req)`

| Field | Current contract |
|---|---|
| Owner | PM09 / Telemetry, Events & Dashboard Read Models |
| Kind / points | transport / 3 |
| Responsibility | Ack events. |
| Input | sequence |
| Output | AckResult |
| Caller / actor | N02-F03 |
| Calls | N12-F03 |
| State / side effect | 只做注册/传输适配；副作用由所列领域callee负责。 |
| Result / debug | CMD_EVENT_ACK |
| Minimal verification | 按本函数明确行为选择最小验证；无固定单元/集成数量、覆盖率或形式 Gate。 |


## N03-F01 — `OpenStateDB(path)`

| Field | Current contract |
|---|---|
| Owner | PM01 / Node Platform Foundation |
| Kind / points | repository / 2 |
| Responsibility | WAL + busy timeout。 |
| Input | DB path |
| Output | *sql.DB |
| Caller / actor | N00-F01;N01-F01 |
| Calls | — |
| State / side effect | 仅操作本Function明确职责对应的领域状态或注入依赖；路径ownership见active_module_map。 |
| Result / debug | NODE_DB_OPEN |
| Minimal verification | 按本函数明确行为选择最小验证；无固定单元/集成数量、覆盖率或形式 Gate。 |


## N03-F02 — `MigrateStateDB(db)`

| Field | Current contract |
|---|---|
| Owner | PM01 / Node Platform Foundation |
| Kind / points | repository / 2 |
| Responsibility | 创建节点表。 |
| Input | DB |
| Output | MigrationReport |
| Caller / actor | N00-F01;N01-F01 |
| Calls | — |
| State / side effect | 仅操作本Function明确职责对应的领域状态或注入依赖；路径ownership见active_module_map。 |
| Result / debug | 版本独立于 Controller DB |
| Minimal verification | 按本函数明确行为选择最小验证；无固定单元/集成数量、覆盖率或形式 Gate。 |


## N03-F03 — `WithStateTx(fn)`

| Field | Current contract |
|---|---|
| Owner | PM01 / Node Platform Foundation |
| Kind / points | repository / 2 |
| Responsibility | 计量/状态原子更新。 |
| Input | 事务函数 |
| Output | error |
| Caller / actor | 领域调用方/用户操作 |
| Calls | — |
| State / side effect | 仅操作本Function明确职责对应的领域状态或注入依赖；路径ownership见active_module_map。 |
| Result / debug | 短事务 |
| Minimal verification | 按本函数明确行为选择最小验证；无固定单元/集成数量、覆盖率或形式 Gate。 |


## N03-F04 — `GetMeta(key)`

| Field | Current contract |
|---|---|
| Owner | PM01 / Node Platform Foundation |
| Kind / points | repository / 2 |
| Responsibility | 读取节点元数据。 |
| Input | key |
| Output | value |
| Caller / actor | N00-F01;N01-F01;N08-F02;N09-F05;N09-F07 |
| Calls | — |
| State / side effect | N01-F01 从同一已迁移 Node DB 只读 `NodeIDMetaKey`；缺失或空值由启动 caller 判错，不生成身份。其他调用仍沿原 Meta repository 合同。 |
| Result / debug | NODE_META_GET |
| Minimal verification | 按本函数明确行为选择最小验证；无固定单元/集成数量、覆盖率或形式 Gate。 |


## N03-F05 — `SetMeta(key, value)`

| Field | Current contract |
|---|---|
| Owner | PM01 / Node Platform Foundation |
| Kind / points | repository / 2 |
| Responsibility | 写入节点元数据。 |
| Input | key/value |
| Output | error |
| Caller / actor | N00-F01;N09-F05 |
| Calls | — |
| State / side effect | 仅操作本Function明确职责对应的领域状态或注入依赖；路径ownership见active_module_map。 |
| Result / debug | NODE_META_SET |
| Minimal verification | 按本函数明确行为选择最小验证；无固定单元/集成数量、覆盖率或形式 Gate。 |


## N03-F07 — `RunningConfigRepo.Get()`

| Field | Current contract |
|---|---|
| Owner | PM08 / Node Core Runtime & Deployment Apply |
| Kind / points | repository / 2 |
| Responsibility | NODE_RUNNING_CONFIG_GET |
| Input | 无 |
| Output | *RunningConfigState；缺记录 nil,nil（IPC 为 null） |
| Caller / actor | N07-F01;N07-F07;N08-F06 |
| Calls | — |
| State / side effect | 单例真实持久状态；缺记录=nil，旧active仅未核实source，读取错误不变成功。N08-F06 ReadCurrentBundle按此行选原始源，#1672 N07-F04恢复primitive已有该helper生产读取caller；#1701现有FailureOutcome另一次Get配对当前confirmed revision/Core/path与真实成功收据；Get本身不确认Core，运行代由F06消费F10配对，完整Apply/Agent composition后继。 |
| Result / debug | NODE_RUNNING_CONFIG_GET |
| Minimal verification | 按本函数明确行为选择最小验证；无固定单元/集成数量、覆盖率或形式 Gate。 |

具体可调用合同与最小证明见 [PM08 #1182](../pm/PM08/workers/running-state-1182.md)。单例字段为 sourceRevisionId/requestedRevisionId/runningRevisionId、coreType/coreVersion/binaryPath/configPath、runtimeState/status；旧 active 仅未核实来源，读取错误保留 cause，不据 PID 或文件推定已应用。本片只有真实存储与 service→runtime.status/PM09 collector，生产 Agent composition 和完整 Apply 尚未交付。


## N03-F08 — `RunningConfigRepo.Upsert(state)`

| Field | Current contract |
|---|---|
| Owner | PM08 / Node Core Runtime & Deployment Apply |
| Kind / points | repository / 2 |
| Responsibility | 只保存唯一运行配置状态，不把检查/安装成功写为已应用。 |
| Input | RunningConfigState：本次/未核实来源/实际标识、Core元数据及最终运行/应用状态 |
| Output | error |
| Caller / actor | N07-F08;N08-F07 |
| Calls | — |
| State / side effect | 原子Upsert；applied仅succeeded且requested=running；失败不得推进既有运行标识或metadata；unknown/unavailable无running；#1665 N08-F07成功子片已有同次真实成功链后的生产Upsert caller；#1686又有现有FailureOutcome真实恢复/F05后的restored/failed Upsert caller；#1701同入口又有真实成功收据/同boot确认后的unchanged/failed Upsert caller；repo事务校验及原metadata边界不变，自身仍不探测/确认运行，其他失败记录/完整服务后继。 |
| Result / debug | 只保存唯一运行配置状态，不把检查/安装成功写为已应用。 |
| Minimal verification | 按本函数明确行为选择最小验证；无固定单元/集成数量、覆盖率或形式 Gate。 |

具体可调用合同与最小证明见 [PM08 #1182](../pm/PM08/workers/running-state-1182.md)。单例字段为 sourceRevisionId/requestedRevisionId/runningRevisionId、coreType/coreVersion/binaryPath/configPath、runtimeState/status；旧 active 仅未核实来源，读取错误保留 cause，不据 PID 或文件推定已应用。本片只有真实存储与 service→runtime.status/PM09 collector，生产 Agent composition 和完整 Apply 尚未交付。

applied 必须 succeeded 且 requested=running 非空；失败 unchanged/restored 不得推进已有已确认标识或替换其 Core/路径；unknown/unavailable 不携带 running，不得写 succeeded。事务校验或写入失败不修改记录。v1-v5 内容/身份保留，v6 通过现有 runner 迁移唯一 active 为未核实来源并删除旧表；缺 active 不种单例。#1665 N08-F07 成功子片已在同次真实成功链后调用 Upsert；#1686 已交真实恢复后的 restored/failed 记录；#1701又交真实确认unchanged后的failed记录；其他失败记录及 N07-F08 仍后继，repository 自身不证明运行成功。


## N03-F10 — `CounterRepo.Get(scope)`

| Field | Current contract |
|---|---|
| Owner | PM10 / Traffic, Quota & Node Autonomy |
| Kind / points | repository / 2 |
| Responsibility | 读取计数器。 |
| Input | TrafficScope |
| Output | TrafficCounter |
| Caller / actor | N05-F01 |
| Calls | — |
| State / side effect | 仅操作本Function明确职责对应的领域状态或注入依赖；路径ownership见active_module_map。 |
| Result / debug | COUNTER_REPO_GET |
| Minimal verification | 按本函数明确行为选择最小验证；无固定单元/集成数量、覆盖率或形式 Gate。 |


## N03-F11 — `CounterRepo.Upsert(counter)`

| Field | Current contract |
|---|---|
| Owner | PM10 / Traffic, Quota & Node Autonomy |
| Kind / points | repository / 2 |
| Responsibility | 写入计数器。 |
| Input | TrafficCounter |
| Output | error |
| Caller / actor | node modules through state interfaces |
| Calls | — |
| State / side effect | 仅操作本Function明确职责对应的领域状态或注入依赖；路径ownership见active_module_map。 |
| Result / debug | COUNTER_REPO_UPSERT |
| Minimal verification | 按本函数明确行为选择最小验证；无固定单元/集成数量、覆盖率或形式 Gate。 |


## N03-F12 — `CounterRepo.AddDelta(scope, directionalDelta, cycleDelta, currentRaw, bootID)`

| Field | Current contract |
|---|---|
| Owner | PM10 / Traffic, Quota & Node Autonomy |
| Kind / points | repository / 8 |
| Responsibility | COUNTER_REPO_DELTA；单条 SQLite statement 原子累计 directional totals/cycle 并替换 raw+boot；node cycleDelta 来自 N05-F05，不固定为 uplink+downlink |
| Input | scope、uplink/downlink delta、独立 cycle delta、当前 raw uplink/downlink、Xray boot ID |
| Output | TrafficCounter |
| Caller / actor | N05-F04 |
| Calls | — |
| State / side effect | 仅操作本Function明确职责对应的领域状态或注入依赖；路径ownership见active_module_map。 |
| Result / debug | COUNTER_REPO_DELTA；单条 SQLite statement 原子累计 directional totals/cycle 并替换 raw+boot；node cycleDelta 来自 N05-F05，不固定为 uplink+downlink |
| Minimal verification | 按本函数明确行为选择最小验证；无固定单元/集成数量、覆盖率或形式 Gate。 |


## N03-F13 — `CounterRepo.List(filter)`

| Field | Current contract |
|---|---|
| Owner | PM10 / Traffic, Quota & Node Autonomy |
| Kind / points | repository / 2 |
| Responsibility | 列出计数器。 |
| Input | CounterFilter{ScopeType, ScopeID string}；空字段不限，非空字段精确相等并以 AND 组合 |
| Output | []TrafficCounter, error；按 scope_type ASC、scope_id ASC 返回全部已存字段；空匹配为非 nil 空集合，失败为 nil 集合并保留 cause |
| Caller / actor | N05-F06;N05-F07 |
| Calls | — |
| State / side effect | 只读 caller 已打开并迁移的同一 Node SQLite traffic_counters；不管理库、不重计量、不改变累计/cycle/raw/boot/time。读/扫描/迭代/时间解析失败不返回部分列表；N05-F07 已由 PR #1355 消费；N05-F06 仍待交付。 |
| Result / debug | COUNTER_REPO_LIST |
| Minimal verification | 按本函数明确行为选择最小验证；无固定单元/集成数量、覆盖率或形式 Gate。 |


## N03-F14 — `CounterRepo.ResetCycle(scope, epoch)`

| Field | Current contract |
|---|---|
| Owner | PM10 / Traffic, Quota & Node Autonomy |
| Kind / points | repository / 2 |
| Responsibility | 仅清指定本周期；保留历史累计及raw baseline。 |
| Input | scope/epoch |
| Output | TrafficCounter |
| Caller / actor | N05-F08;N06-F11 |
| Calls | — |
| State / side effect | 仅操作本Function明确职责对应的领域状态或注入依赖；路径ownership见active_module_map。 |
| Result / debug | COUNTER_REPO_RESET |
| Minimal verification | 按本函数明确行为选择最小验证；无固定单元/集成数量、覆盖率或形式 Gate。 |


## N03-F15 — `EnforcementRepo.Get(scope)`

| Field | Current contract |
|---|---|
| Owner | PM10 / Traffic, Quota & Node Autonomy |
| Kind / points | repository / 2 |
| Responsibility | 按原样完整 TrafficScope 读取最近调用方报告的已执行允许/阻断结果；持久记录不证明当前 Core 实际状态。 |
| Input | `counters.TrafficScope{Type,ID}`；Type 沿既有 node/inbound/client/outbound，稳定 ID 原样保留，不 trim/case-fold 或由 email/tag 推导。 |
| Output | `enforcement.NewEnforcementRepo(callerOwnedMigratedNodeDB).Get(scope) (enforcement.EnforcementState,error)`；命中返回原样 Scope/Allowed/Reason；缺行零状态加 NotFound/`sql.ErrNoRows`，与合法 `Allowed=false` 区分；其他错误零状态保原 cause。 |
| Caller / actor | node modules through state interfaces |
| Calls | — |
| State / side effect | 只读生产 Node v7 `enforcement_states`，精确匹配 `(scope_type,scope_id)`；复用 F16 类型/constructor/迁移，不建行、不补默认、不改 Counter/Policy/Core。F17/F05 与 Core 重建后的重施加仍属后继。 |
| Result / debug | `ENFORCEMENT_REPO_GET` / `node.enforcement_repo_get_failed`；NotFound 保 `sql.ErrNoRows`，真实 DB/扫描错保 driver cause、原样 scope 与 phase；不返回部分状态。 |
| Minimal verification | 生产 OpenStateDB→MigrateStateDB→F16 Upsert→F15 Get；原样 scope/同 scope 最新值/不同 scope 隔离、合法 false 与缺行区别、重开及只读不变、真实 SQLite SELECT 错误保 cause；定向本包测试。 |


## N03-F16 — `EnforcementRepo.Upsert(state)`

| Field | Current contract |
|---|---|
| Owner | PM10 / Traffic, Quota & Node Autonomy |
| Kind / points | repository / 2 |
| Responsibility | 按原样 TrafficScope 写入调用方报告的最近已执行允许/阻断结果；不把判定计划或策略落库当作 Core 执行。 |
| Input | `enforcement.EnforcementState{Scope:counters.TrafficScope{Type,ID},Allowed,Reason}`；Type 沿既有 node/inbound/client/outbound，稳定 ID 原样保留。 |
| Output | `enforcement.NewEnforcementRepo(callerOwnedMigratedNodeDB).Upsert(state) error`；nil 仅表示单条记录已在 Node SQLite 提交，不证明运行 Core 当前状态。 |
| Caller / actor | N06-F05 |
| Calls | — |
| State / side effect | 生产 MigrateStateDB 自动组合 traffic v7 `enforcement_states`，复合键 `(scope_type,scope_id)`；单条 UPSERT 仅覆盖 `allowed/reason`。F05 在真实动作成功后才决定写入；Core 重建仍须重施加。F15/F17/F05 不在本片。 |
| Result / debug | `ENFORCEMENT_REPO_UPSERT` / `node.enforcement_repo_upsert_failed`；保原样 scope、phase 与真实 SQLite cause，不造 policyID/第二 truth。 |
| Minimal verification | 生产 OpenStateDB→MigrateStateDB→真实 SQLite Upsert，同 scope 更新/不同 scope 隔离、重开直接 SQL 读回；真实 constraint 失败保 driver cause，旧 counter/policy 不变。定向本包测试，无全量专项。 |


## N03-F17 — `EnforcementRepo.List()`

| Field | Current contract |
|---|---|
| Owner | PM10 / Traffic, Quota & Node Autonomy |
| Kind / points | repository / 2 |
| Responsibility | 原样完整列出最近调用方报告的 Node 持久执行结果；列表不证明当前 Core 执行状态。 |
| Input | 无业务参数；constructor 接收调用方已打开并完成生产迁移的 Node SQLite。 |
| Output | `enforcement.NewEnforcementRepo(callerOwnedMigratedNodeDB).List() ([]enforcement.EnforcementState,error)`；四种 scope 全量按 `(scope_type,scope_id)` 升序，保留原样 Type/ID/Allowed/Reason 与合法 `false`；空表为非 nil 空切片，失败 nil 列表且保原 cause。 |
| Caller / actor | node modules through state interfaces;N06-F05 |
| Calls | — |
| State / side effect | 只读生产Node v7 enforcement_states的最近caller报告，不改Counter/Policy/Core，不加schema、筛选/分页或第二truth。已有F05直接消费；F05尚未生产装配；F05必须真实动作成功后写F16，Core重建后仍重施加全部限制，不能凭记录相同跳过。 |
| Result / debug | `ENFORCEMENT_REPO_LIST` / `node.enforcement_repo_list_failed`；真实 query/scan/iteration/close 错误按 `phase=dependencies|query|scan|rows|close` 保原 cause，任何失败无部分列表。 |
| Minimal verification | 生产 `OpenStateDB→MigrateStateDB→F16 Upsert→F17 List`；四 scope/原样值与 `false`、最近覆盖、排序、空表、关闭重开、只读不改旧 Counter/Policy/执行行，真实 SQLite 查询和扫描错误保 cause/无部分列表；定向本包测试。 |


## N03-F18 — `EventRepo.Append(event)`

| Field | Current contract |
|---|---|
| Owner | PM09 / Telemetry, Events & Dashboard Read Models |
| Kind / points | repository / 2 |
| Responsibility | 追加本地事件。 |
| Input | NodeEvent |
| Output | sequence |
| Caller / actor | N12-F01 |
| Calls | — |
| State / side effect | 仅操作本Function明确职责对应的领域状态或注入依赖；路径ownership见active_module_map。 |
| Result / debug | NODE_EVENT_REPO_APPEND |
| Minimal verification | 按本函数明确行为选择最小验证；无固定单元/集成数量、覆盖率或形式 Gate。 |


## N03-F19 — `EventRepo.List(after, limit)`

| Field | Current contract |
|---|---|
| Owner | PM09 / Telemetry, Events & Dashboard Read Models |
| Kind / points | repository / 2 |
| Responsibility | 读取未同步事件。 |
| Input | sequence/limit |
| Output | []NodeEvent |
| Caller / actor | N12-F02;N12-F06 |
| Calls | — |
| State / side effect | 仅操作本Function明确职责对应的领域状态或注入依赖；路径ownership见active_module_map。 |
| Result / debug | NODE_EVENT_REPO_LIST |
| Minimal verification | 按本函数明确行为选择最小验证；无固定单元/集成数量、覆盖率或形式 Gate。 |


## N03-F20 — `EventRepo.Ack(sequence)`

| Field | Current contract |
|---|---|
| Owner | PM09 / Telemetry, Events & Dashboard Read Models |
| Kind / points | repository / 2 |
| Responsibility | 记录 Controller 已接收序号。 |
| Input | sequence |
| Output | error |
| Caller / actor | N12-F03 |
| Calls | — |
| State / side effect | 仅操作本Function明确职责对应的领域状态或注入依赖；路径ownership见active_module_map。 |
| Result / debug | NODE_EVENT_REPO_ACK |
| Minimal verification | 按本函数明确行为选择最小验证；无固定单元/集成数量、覆盖率或形式 Gate。 |


## N03-F21 — `ExportState()`

| Field | Current contract |
|---|---|
| Owner | PM09 / Telemetry, Events & Dashboard Read Models |
| Kind / points | repository / 2 |
| Responsibility | 供 backup/DD。 |
| Input | 无 |
| Output | SQLite/JSON package |
| Caller / actor | N12-F04 |
| Calls | — |
| State / side effect | 仅操作本Function明确职责对应的领域状态或注入依赖；路径ownership见active_module_map。 |
| Result / debug | 关闭或一致性备份 |
| Minimal verification | 按本函数明确行为选择最小验证；无固定单元/集成数量、覆盖率或形式 Gate。 |


## N03-F22 — `ImportState(package)`

| Field | Current contract |
|---|---|
| Owner | PM09 / Telemetry, Events & Dashboard Read Models |
| Kind / points | repository / 2 |
| Responsibility | 恢复自治状态。 |
| Input | 恢复包 |
| Output | RestoreReport |
| Caller / actor | N12-F05 |
| Calls | — |
| State / side effect | 仅操作本Function明确职责对应的领域状态或注入依赖；路径ownership见active_module_map。 |
| Result / debug | 完成后 Agent reload |
| Minimal verification | 按本函数明确行为选择最小验证；无固定单元/集成数量、覆盖率或形式 Gate。 |


## N03-F23 — `ReplaceCurrentTrafficPolicy(ctx, policy)`

| Field | Current contract |
|---|---|
| Owner | PM10 / Traffic, Quota & Node Autonomy |
| Kind / points | repository / 2 |
| Responsibility | 在 state.db 原子替换唯一 singleton policy；#1494 完整七字段 matched policy 与既有四字段 collection 兼容存取共用该行，不清零 usage/counter。 |
| Input | typed `TrafficPolicyDocument`：七字段 matched 输入含原 mode/三组 maps + A bytes/B 资格/入站成员；已有四字段 typed collection 及显式 Apply 写入保持兼容，不能当完整限制。 |
| Output | error |
| Caller / actor | N08-F04 |
| Calls | — |
| State / side effect | 单条 SQLite statement 替换同一 `singleton_id=1` JSON/mode，无新表/migration/第二策略真相，不修改 usage/counter/raw baseline；PM08 现有 Apply leaf 保留严格四/七字段存储，完整限制读侧拒绝四字段。 |
| Result / debug | 校验或写入失败保原 cause，旧 singleton/counters 不变；成功存储不表示 Core/限制已执行。 |
| Minimal verification | #1494 PM 固定 head ff8354cc 已验收真实 Node production migration/reopen：完整七字段成功替换/读回；SQLite 写失败旧 policy/counters 保持，旧四字段 Bundle→Apply/store→采集读仍可用，完整限制读拒绝旧行。 |


## N03-F24 — `CurrentTrafficCollectionPolicy(ctx)`

| Field | Current contract |
|---|---|
| Owner | PM10 / Traffic, Quota & Node Autonomy |
| Kind / points | repository / 2 |
| Responsibility | 从 state.db 同一 singleton 单次读 typed collection mode/三组 stats maps；旧 v5 四字段与新七字段均可供采集。#1494 新 `CurrentTrafficPolicy(ctx)` 在同一行要求完整七字段供后继限制使用。 |
| Input | context |
| Output | collection `(TrafficCollectionPolicy,error)`；完整 `(TrafficPolicyDocument,error)`。四字段旧行在完整读取失败，不补 A=0 或全允许。 |
| Caller / actor | N05-F01 |
| Calls | — |
| State / side effect | 纯读同一 singleton JSON 与 mode；collection 保留兼容 `Validate()`，新完整读侧加 `ValidateFull()`，无第二策略状态或默认/fallback，不改 counters。 |
| Result / debug | 缺行保 NotFound/sql.ErrNoRows；损坏、mode mismatch、旧四字段作为完整策略均报具体 invalid/cause，失败零结果。 |
| Minimal verification | #1494 PM 固定 head ff8354cc 已验收读新七字段单例/reopen与旧 v5 四字段：旧行 collection/mode reader 继续成功，完整 reader 失败；错误不改 singleton/counters。 |


## N04-F01 — `TestConfig(binary, configPath)`

| Field | Current contract |
|---|---|
| Owner | PM08 / Node Core Runtime & Deployment Apply |
| Kind / points | service / 3 |
| Responsibility | 执行 Xray 官方 config test。 |
| Input | Xray binary/config |
| Output | TestResult |
| Caller / actor | N04-F09;N07-F03 |
| Calls | — |
| State / side effect | 仅操作本Function明确职责对应的领域状态或注入依赖；路径ownership见active_module_map。 |
| Result / debug | 保存 stdout/stderr |
| Minimal verification | 按本函数明确行为选择最小验证；无固定单元/集成数量、覆盖率或形式 Gate。 |


## N04-F02 — `StartConfiguredCore(ctx, config)`

| Field | Current contract |
|---|---|
| Owner | PM08 / Node Core Runtime & Deployment Apply |
| Kind / points | service / 3 |
| Responsibility | 启动指定 Xray binary 与唯一有效配置，核对当次受管进程绑定；有效用户已由上层按限制构造。 |
| Input | `context.Context` 与 `xray.ConfiguredCore{Binary, ConfigPath string}`；已存在的有效文件在调用期间由上层独占。 |
| Output | `(xray.RuntimeStatus, error)`；只表示当次进程快照，不表示 API/业务 ready、Apply 完成或 revision 落库。 |
| Caller / actor | N07-F04；上层先 StopActive，首次 unit 不存在也允许绑定。 |
| Calls | N00-F03 `install.NewUnitInstaller().BindXrayService`；N04-F05 `p.GetRuntimeStatus`。 |
| State / side effect | 确認停止/未安装后绑定 fixed xray.service 并 start；不写 Core 配置、policy、运行 revision 或计数，不添加 stop/restart/恢复；返回错误不保证服务已停止。 |
| Result / debug | 启动命令成功后核对 PID、实际 executable 身份、精确单配置 argv 和 confdir 来源；inactive/不匹配均非成功，保留 provider 实际返回的快照和底层 cause，不输出完整环境或配置；GetRuntimeStatus 自身读取失败的零快照语义保持。 |
| Minimal verification | binary/config/service 传递、真实绑定入口与 N04-F05 复用、停止态/首次安装、启动与观察失败 cause、inactive/不匹配拒绝；不把模拟 systemd 证明写成部署验收。 |

具体签名、Reference、provider 边界和证据见 [PM08 #1185](../pm/PM08/workers/n04-f02-start-configured-core-1185.md)。实现路径 `internal/node/xray/start_configured_core.go`，构造器依赖在 `runtime_status.go`。PM01 绑定 provider 见 [#1188](../pm/PM01/workers/n00-f03-xray-service-1188.md)；N07-F04/N08-F06 与 PM10 限制仍需后续真实编排。


## N04-F03 — `StopActive()`

| Field | Current contract |
|---|---|
| Owner | PM08 / Node Core Runtime & Deployment Apply |
| Kind / points | service / 3 |
| Responsibility | 停止当前 Xray。 |
| Input | 无 |
| Output | RuntimeStatus |
| Caller / actor | N07-F04 |
| Calls | — |
| State / side effect | 仅操作本Function明确职责对应的领域状态或注入依赖；路径ownership见active_module_map。 |
| Result / debug | 停止Core，不修改配置标识或流量状态。 |
| Minimal verification | 按本函数明确行为选择最小验证；无固定单元/集成数量、覆盖率或形式 Gate。 |


## N04-F04 — `RestartActive()`

| Field | Current contract |
|---|---|
| Owner | PM08 / Node Core Runtime & Deployment Apply |
| Kind / points | service / 3 |
| Responsibility | systemctl restart。 |
| Input | 无 |
| Output | RuntimeStatus |
| Caller / actor | N04-F09;N09-F06;N06-F05 |
| Calls | N04-F05 |
| State / side effect | 仅操作本Function明确职责对应的领域状态或注入依赖；路径ownership见active_module_map。 |
| Result / debug | 仅restart并返回运行状态，不单独声明业务就绪。调用方N09-F06或N06-F05经N06-F08/N04-F09负责全部限制重施加后才ready。 |
| Minimal verification | 按本函数明确行为选择最小验证；无固定单元/集成数量、覆盖率或形式 Gate。 |


## N04-F05 — `GetRuntimeStatus()`

| Field | Current contract |
|---|---|
| Owner | PM08 / Node Core Runtime & Deployment Apply |
| Kind / points | service / 3 |
| Responsibility | PID、RSS、started_at、exit。 |
| Input | 无 |
| Output | RuntimeStatus |
| Caller / actor | N04-F02;N04-F04;N07-F04;N07-F08;N10-F02;N08-F06 |
| Calls | — |
| State / side effect | 仅操作本Function明确职责对应的领域状态或注入依赖；路径ownership见active_module_map。 |
| Result / debug | 只读 PID/RSS/start/exit 快照；inactive 可为零 PID。自身不证明 binary/config/revision 身份，N04-F02 负责本次启动绑定核对；读取错误保留 cause。 |
| Minimal verification | 按本函数明确行为选择最小验证；无固定单元/集成数量、覆盖率或形式 Gate。 |


## N04-F06 — `QueryStats(pattern, reset)`

| Field | Current contract |
|---|---|
| Owner | PM08 / Node Core Runtime & Deployment Apply |
| Kind / points | service / 3 |
| Responsibility | 调用 127.0.0.1 gRPC API。 |
| Input | stats query |
| Output | []RawStat |
| Caller / actor | N05-F01 |
| Calls | — |
| State / side effect | 仅操作本Function明确职责对应的领域状态或注入依赖；路径ownership见active_module_map。 |
| Result / debug | 失败不清空本地计量 |
| Minimal verification | 按本函数明确行为选择最小验证；无固定单元/集成数量、覆盖率或形式 Gate。 |


## N04-F07 — `AddVLESSUser(inboundTag, user)`

| Field | Current contract |
|---|---|
| Owner | PM08 / Node Core Runtime & Deployment Apply |
| Kind / points | service / 8 |
| Responsibility | 复用显式 endpoint 的 Go UserProvider，以官方 HandlerService.AlterInbound(AddUserOperation) 向指定 VLESS 入站热添加认证用户。 |
| Input | NewUserProvider(endpoint) 的实际 loopback host:port；方法接收 context、实际 inbound tag 与 VLESSUser{UUID, CoreEmail, Flow}，均由 caller 从对应实际配置显式提供；CoreEmail 是真实 Xray 统计身份。 |
| Output | error；实际 dial、编码和 RPC 失败保留原 cause。 |
| Caller / actor | N06-F07 |
| Calls | — |
| State / side effect | 只在 Core 指定入站添加一个认证用户；不写 policy/资格/账本/运行状态，不确认完整限制或 Apply。 |
| Result / debug | 缺真实 Core 统计身份拒绝；未知 tag、重复或非法用户和取消不转成功；无 CLI、restart、retry 或 fallback。N06-F07 的 quota.EnableVLESSClient 已在 PR #1533 固定产品 head `ea0ff91c` 按给定目标调用此生产 provider。 |
| Minimal verification | 官方 pinned Xray 临时进程 + 生产 Go provider：添加前目标新认证失败、添加后指定入站真实 Core 用户及 payload 往返成功；控制用户/未请求入站保持，真实错误/cause与取消定向证明。PM 固定 head `bb3cd3e7` 独立验收 Add/Remove 共 7 项 PASS、0 FAIL/SKIP，见 PR #1527。 |


## N04-F08 — `UserProvider.RemoveVLESSUser(ctx, inboundTag, email)`

| Field | Current contract |
|---|---|
| Owner | PM08 / Node Core Runtime & Deployment Apply |
| Kind / points | service / 3 |
| Responsibility | 显式 endpoint 的 Go provider 调用 Xray HandlerService.AlterInbound(RemoveUserOperation) 热移除认证用户。 |
| Input | NewUserProvider(endpoint) 接收调用方显式 loopback host:port；方法接收 context、inbound tag 和 Core user email，无默认地址。 |
| Output | error；保留实际 dial/RPC 错误和 cause。 |
| Caller / actor | N06-F06（真实消费者已实现，见 PR #1205；N06-F05/production Agent 调用仍缺）。 |
| Calls | — |
| State / side effect | 仅移除 Core 指定入站的认证用户；不承诺存量连接全部断开，不修改 policy/账本/运行配置或提交 Apply 成功。 |
| Result / debug | 未知 tag/user、取消、不可用均不转成功；无 CLI、restart、retry 或 fallback。全部用户限制仍需后继独立闭合。 |
| Minimal verification | pinned 官方 Xray 临时进程启用 HandlerService、两个用户；新 Go provider 移除目标后 Core 用户列表与新认证证明移除，另一用户仍可用；真实错误/cause 保留。非 systemd 部署或完整配额/Apply 验收。 |


## N04-F09 — `RuntimeStatusProvider.ReplaceHysteriaUsers(ctx, core, filteredConfig)`

| Field | Current contract |
|---|---|
| Owner | PM08 / Node Core Runtime & Deployment Apply |
| Kind / points | service / 3 |
| Responsibility | 应用 caller 已按限制过滤的完整 Hysteria 配置：官方检查、替换唯一有效文件、至多一次重启并返回实际运行状态；不构造策略或部署真相。 |
| Input | `context.Context`、实际 `ConfiguredCore{Binary, ConfigPath}`（已绑定固定 xray.service 的有效文件、调用方独占应用窗口）、`filteredConfig []byte`（同次真实配置的完整 Xray JSON，所有 Hysteria 入站 `settings.clients` 为完整允许集合，Auth/Email/Level 来自该配置，未请求配置保持）。F01 Plan/maps 无认证材料。 |
| Output | `(ReplaceHysteriaUsersResult{ConfigReplaced, RuntimeStatus}, error)`；成功需正 PID；检查错误通过 `TestConfigError` 可取结果/cause，其他错误保原 cause。 |
| Caller / actor | N06-F08 |
| Calls | N04-F01;N04-F04 |
| State / side effect | 同目录候选只调用一次 N04-F01；检查拒绝时有效文件不变且零重启；通过后原子替换有效文件并至多调用一次 N04-F04，成功返回正 PID。替换后失败标记 `ConfigReplaced`，不自动恢复或再重启；不写 policy/账本/revision。 |
| Result / debug | 简明写入/检查/替换/重启/状态阶段与原 cause，不输出认证值或完整配置；重建 Core 后由拥有完整 EnforcementPlan 的 N06-F05 重施加全部当前限制且成功才业务 ready。真实 Core 证据与受控命令环境分开。 |
| Minimal verification | 按本函数明确行为选择最小验证；无固定单元/集成数量、覆盖率或形式 Gate。 |


## N04-F10 — `GetXrayBootID(ctx)`

| Field | Current contract |
|---|---|
| Owner | PM08 / Node Core Runtime & Deployment Apply |
| Kind / points | service / 3 |
| Responsibility | provider 内部读取固定 xray.service MainPID 与 /proc starttime；PM10 不传 PID；防止重启 delta 错算 |
| Input | context |
| Output | (string, error) |
| Caller / actor | N05-F01;N06-F05;N08-F06 |
| Calls | — |
| State / side effect | 仅操作本Function明确职责对应的领域状态或注入依赖；路径ownership见active_module_map。 |
| Result / debug | provider 内部读取固定 xray.service MainPID 与 /proc starttime；PM10 不传 PID；防止重启 delta 错算 |
| Minimal verification | 按本函数明确行为选择最小验证；无固定单元/集成数量、覆盖率或形式 Gate。 |


## N04-F11 — `ReadRecentLogs(lines)`

| Field | Current contract |
|---|---|
| Owner | PM08 / Node Core Runtime & Deployment Apply |
| Kind / points | service / 3 |
| Responsibility | journalctl xray。 |
| Input | 行数 |
| Output | LogChunk |
| Caller / actor | node deployment/runtime/quota/metrics modules |
| Calls | — |
| State / side effect | 仅操作本Function明确职责对应的领域状态或注入依赖；路径ownership见active_module_map。 |
| Result / debug | UI 节点日志 |
| Minimal verification | 按本函数明确行为选择最小验证；无固定单元/集成数量、覆盖率或形式 Gate。 |


## N05-F01 — `CollectTrafficOnce(ctx)`

| Field | Current contract |
|---|---|
| Owner | PM10 / Traffic, Quota & Node Autonomy |
| Kind / points | orchestrator / 5 |
| Responsibility | policy-first；QueryStats("", false) 恰一次；display email/Xray identity/canonical ID 显式映射；全部 baseline pre-read 后计算；canonical scope 顺序逐行写且 node 最后；缺失/非法 policy 无 fallback；provider/read 失败零写，write 失败停止并返回已提交 report |
| Input | caller-owned context；构造时绑定完整 collection-policy reader、匹配同一实际 Core 的 boot/Stats providers、同一已迁移 Node DB 的 CounterRepo/CounterService，以及 caller 从 MetaRepository.GetMeta(core.NodeIDMetaKey="node.id") 取得的稳定 nodeID；caller 串行调用并保证持久 maps 匹配运行配置 |
| Output | (TrafficCollectReport, error)：raw_stats int、ignored_stats int、counters_updated int、committed_node_usage_delta int64、boot_changed bool |
| Caller / actor | N01-F03;N01-F06 |
| Calls | N03-F24;N04-F10;N04-F06;N05-F02;N03-F10;N05-F03;N05-F04;N05-F05 |
| State / side effect | policy-first，boot 前后核对同一进程，中间 QueryStats(ctx,"",false) 恰一次；稳定 maps 映射 canonical scope，同用户多入站只计一次聚合统计；全部 baseline pre-read，只有真实 NotFound 为首次零基线；按 canonical scope 顺序逐行累计 lifetime/cycle/raw/boot，node 最后；node 两通道分别表示映射 inbound/outbound 的双向总量，按各 scope 持久 lifetime 加本次 delta 与 node 已累计的差额续计，三 mode 只决定 node cycleDelta。provider/read/boot 变化失败零写；write 首错停止，report 仅反映真实提交且保 cause，先前行不回滚。不 reset Core，无跨 scope 事务/重试；仅单次入口，不含周期调用、贡献出口、账本/资格、完整已应用匹配或 Agent 生产装配。 |
| Result / debug | policy-first；QueryStats("", false) 恰一次；display email/Xray identity/canonical ID 显式映射；全部 baseline pre-read 后计算；canonical scope 顺序逐行写且 node 最后；缺失/非法 policy 无 fallback；provider/read 失败零写，write 失败停止并返回已提交 report |
| Minimal verification | 按本函数明确行为选择最小验证；无固定单元/集成数量、覆盖率或形式 Gate。 |


## N05-F02 — `ParseXrayStatName(name)`

| Field | Current contract |
|---|---|
| Owner | PM10 / Traffic, Quota & Node Autonomy |
| Kind / points | pure_or_adapter / 2 |
| Responsibility | 解析 user/inbound/outbound uplink/downlink。 |
| Input | stat name |
| Output | scope/direction/id |
| Caller / actor | N05-F01 |
| Calls | — |
| State / side effect | 仅操作本Function明确职责对应的领域状态或注入依赖；路径ownership见active_module_map。 |
| Result / debug | 未知项忽略并 debug |
| Minimal verification | 按本函数明确行为选择最小验证；无固定单元/集成数量、覆盖率或形式 Gate。 |


## N05-F03 — `ComputeDelta(lastRaw, currentRaw, bootChanged)`

| Field | Current contract |
|---|---|
| Owner | PM10 / Traffic, Quota & Node Autonomy |
| Kind / points | pure_or_adapter / 2 |
| Responsibility | 处理递增、重启归零。 |
| Input | 计数值 |
| Output | delta |
| Caller / actor | N05-F01 |
| Calls | — |
| State / side effect | 仅操作本Function明确职责对应的领域状态或注入依赖；路径ownership见active_module_map。 |
| Result / debug | 同boot原始counter降低或新boot，delta=currentRaw；历史累计不丢；主动reset不改raw baseline。 |
| Minimal verification | 按本函数明确行为选择最小验证；无固定单元/集成数量、覆盖率或形式 Gate。 |


## N05-F04 — `ApplyCounterDelta(scope, directionalDelta, cycleDelta, currentRaw, bootID)`

| Field | Current contract |
|---|---|
| Owner | PM10 / Traffic, Quota & Node Autonomy |
| Kind / points | service / 3 |
| Responsibility | thin service；原样单次调用 N03-F12；不重算 mode、不重试、不吞错 |
| Input | scope、directional delta、独立 cycle delta、current raw、boot ID |
| Output | TrafficCounter |
| Caller / actor | N05-F01 |
| Calls | N03-F12 |
| State / side effect | 仅操作本Function明确职责对应的领域状态或注入依赖；路径ownership见active_module_map。 |
| Result / debug | thin service；原样单次调用 N03-F12；不重算 mode、不重试、不吞错 |
| Minimal verification | 按本函数明确行为选择最小验证；无固定单元/集成数量、覆盖率或形式 Gate。 |


## N05-F05 — `ComputeNodeUsage(mode, deltas)`

| Field | Current contract |
|---|---|
| Owner | PM10 / Traffic, Quota & Node Autonomy |
| Kind / points | pure_or_adapter / 2 |
| Responsibility | 按已配置模式计算节点A：max(in,out)、in+out或out；三模式明确选择，UI必填且初始sum_in_out，节点缺失/非法失败。 |
| Input | mode=max_in_out\|sum_in_out\|outbound_only，以及本次directional deltas |
| Output | bytes |
| Caller / actor | N05-F01 |
| Calls | — |
| State / side effect | 仅操作本Function明确职责对应的领域状态或注入依赖；路径ownership见active_module_map。 |
| Result / debug | 纯函数只按显式 mode/deltas 计算；完整本地 policy 属上层经 N03-F24 读取的职责，本函数不读存储，无缺失默认值。 |
| Minimal verification | 按本函数明确行为选择最小验证；无固定单元/集成数量、覆盖率或形式 Gate。 |


## N05-F06 — `AggregateClientUsage(clientID)`

| Field | Current contract |
|---|---|
| Owner | PM10 / Traffic, Quota & Node Autonomy |
| Kind / points | service / 3 |
| Responsibility | 按稳定用户身份汇总本节点Core计数，不因多个入站引用重复求和。 |
| Input | 客户端 |
| Output | bytes |
| Caller / actor | agent traffic scheduler or reset command |
| Calls | N03-F13 |
| State / side effect | 仅操作本Function明确职责对应的领域状态或注入依赖；路径ownership见active_module_map。 |
| Result / debug | 按稳定用户email读取Core已聚合counter，不按多个入站绑定重复相加。 |
| Minimal verification | 按本函数明确行为选择最小验证；无固定单元/集成数量、覆盖率或形式 Gate。 |


## N05-F07 — `SnapshotTraffic()`

| Field | Current contract |
|---|---|
| Owner | PM10 / Traffic, Quota & Node Autonomy |
| Kind / points | service / 3 |
| Responsibility | 生成 Controller 拉取结构。 |
| Input | 构造注入同库 node.id 与 CounterLister；SnapshotTraffic() 无参数，一次 List(CounterFilter{}) |
| Output | (trafficcontract.TrafficContributionSnapshot, error)；PM10 唯一共享 DTO：node_id/source/node/clients/inbounds/outbounds；正常空为 node:null 与三个 []，错误为零 DTO 并保 cause |
| Caller / actor | N10-F04 |
| Calls | N03-F13 |
| State / side effect | 只读已提交四 scope 原值；node 映射 inbound_total/outbound_total，方向组保留 scope_id/lifetime/cycle/逐行 updated_at（持久写入时间，非完整采集或 freshness）。保留解绑 client 与缺 node 时的 client；raw/boot 不输出不修改。不采集/查 policy/重算 cycle/管理 DB。缺身份或依赖、node 身份冲突、不支持 scope/List 错误失败；PM09/中心账本/生产装配另行交付。 |
| Result / debug | 稳定node/user身份、来源、累计与采集信息；节点A周期不改全局用户贡献累计。 |
| Minimal verification | 按本函数明确行为选择最小验证；无固定单元/集成数量、覆盖率或形式 Gate。 |


## N05-F08 — `ResetNodeCycle(nodeID)`

| Field | Current contract |
|---|---|
| Owner | PM10 / Traffic, Quota & Node Autonomy |
| Kind / points | service / 3 |
| Responsibility | 重置节点A本周期并更新epoch；保留历史累计、raw baseline与用户贡献。 |
| Input | 本节点明确nodeID |
| Output | ResetResult |
| Caller / actor | N02-F12 |
| Calls | N03-F14;N06-F01;N06-F05 |
| State / side effect | 仅操作本Function明确职责对应的领域状态或注入依赖；路径ownership见active_module_map。 |
| Result / debug | 不重置B，不提供入站独立额度周期。 |
| Minimal verification | 按本函数明确行为选择最小验证；无固定单元/集成数量、覆盖率或形式 Gate。 |


## N06-F01 — `EvaluateAllPolicies(now)`

| Field | Current contract |
|---|---|
| Owner | PM10 / Traffic, Quota & Node Autonomy |
| Kind / points | orchestrator / 5 |
| Responsibility | #1520生产可调用纯组合：同次完整七字段策略、准确node周期用量与显式now依序评估F02→F03→F04，返回含真实目标的EnforcementPlan；不计实际执行。 |
| Input | `ctx`、原样`nodeID`、注入的完整策略reader `CurrentTrafficPolicy(ctx)`、准确node scope counter reader `Get({Type:"node",ID:nodeID})`的持久`CycleUsage`、显式`now`；同一Node，无默认策略/计数或虚构事务。 |
| Output | `(EnforcementPlan,error)`；计划按原序含`NodeID`/节点决定、每入站`InboundID`/final `XrayTag`/`Protocol`/决定、每成员稳定`ClientID`/final `XrayUserStatIdentity`/决定；任一错误为零计划。 |
| Caller / actor | N01-F03;N02-F03;N05-F08;N06-F11;N07-F04;N08-F06;N09-F06;N12-F05 |
| Calls | N06-F02;N06-F03;N06-F04 |
| State / side effect | 纯评估只读注入的真实reader，无DB/Core/限制写入；读侧、F02或F04错误保原cause且返回零计划，不把零父Decision当拒绝。旧四字段collection业务保留；不声明实际enforced、Core/maps配对或上层Apply/Agent完成。 #1637已有N08-F06内部生产caller以同次收到的完整候选策略值reader、生产Node CounterRepo及显式now消费；PM10纯评估逻辑未改，不要求先持久化候选策略。 |
| Result / debug | 节点A父拒绝先于成员B/到期；空成员仍保入站计划而不命令停用，B拒绝仍保成员；同一Client跨入站按原样稳定ClientID复用最近资格，final身份/tag只作后继限制目标。计划供后继F05及配置检查消费。 |
| Minimal verification | #1523 PM固定产品head fd2229ce独立验收本包定向3顶层PASS、0FAIL/SKIP，gofmt/diff通过。production Controller Client/Binding/Draft/A/B ledger→CompileFrozen/BuildTrafficPolicy七字段→Node SQLite同单例和准确node周期持久/重开→真实reader/counter→F01/F02/F03/F04；证明跨入站ID与final身份/tag、A父限制、最近B拒绝保持、到期等号、空成员、错误零计划/保cause及无持久修改。 |


## N06-F02 — `EvaluateNodePolicy(policy, usage)`

| Field | Current contract |
|---|---|
| Owner | PM10 / Traffic, Quota & Node Autonomy |
| Kind / points | service / 3 |
| Responsibility | #1502 节点 A 纯判定子片：完整七字段策略的显式 A 与准确 node scope 持久周期用量比较，仅返回可调用父决定；不计完整 F02 三点。 |
| Input | `trafficpolicy.TrafficPolicyDocument`（`ValidateFull()`）与非负`nodeCycleUsage int64`；生产F01从同一Node `CurrentTrafficPolicy(ctx)` 与准确`CounterRepo.Get({Type:"node",ID:nodeID}).CycleUsage`取得并传入，读错保原cause、无默认。 |
| Output | `quota.Decision{Allowed bool, Reason string}, error`；非法/不完整策略或负周期用量为零结果和 error。 |
| Caller / actor | N06-F01 |
| Calls | — |
| State / side effect | 纯判定，无DB/reader/写入、mode重算或Core动作；无manual输入不造manual状态。生产F01在真实读侧和本函数成功后才调用F03/F04，错误保cause/零计划；旧四字段仅供既有collection业务，完整读侧拒绝。 |
| Result / debug | `usage >= quota` 拒绝且 `reason=node_quota`，显式 A0/usage0 也拒绝；低于额度允许且 reason 空。只用 node `CycleUsage`，不用 lifetime/raw；错误不冒充决定。 |
| Minimal verification | #1502 production Node SQLite完整七字段/准确周期重开→真实双reader→本函数，证明阈值、cycle≠lifetime/raw、旧四字段拒绝、真实读错及无修改。#1523生产F01固定head fd2229ce将同次真实reader/counter的周期传给F02，再组合F03/F04；定向3顶层PASS、0FAIL/SKIP。 |


## N06-F03 — `EvaluateInboundPolicy(binding, parent)`

| Field | Current contract |
|---|---|
| Owner | PM10 / Traffic, Quota & Node Autonomy |
| Kind / points | service / 3 |
| Responsibility | #1508可调用纯判定子片：同次编译入站成员继承成功的节点A父决定；#1523生产F01已逐入站调用本函数。无独立入站额度/开关，不计完整F03三点。 |
| Input | `binding trafficpolicy.InboundMembership` 取同一 Node `CurrentTrafficPolicy(ctx)` 已校验完整七字段的一项；`parent quota.Decision` 取同次策略与准确 node `CycleUsage` 成功执行 N06-F02。中心 PM04 `Binding.Enabled` 已在 Draft 编译投影时筛选，Node 成员无另一个 enabled 字段；B 拒绝成员仍保留。 |
| Output | `quota.Decision`；父拒绝 `Allowed=false,Reason=parent_disabled`；父允许且编译成员空为 `no_members`；父允许且有成员为 `Allowed=true,Reason=""`。无本函数 error。 |
| Caller / actor | N06-F01 |
| Calls | — |
| State / side effect | 纯判定，不读写DB、Core或持久限制，不修改输入；空成员不表示停用入站对象。生产F01在完整policy/计数/F02成功后才调用本函数，上游错误保原cause/零计划，不传零父决定。 |
| Result / debug | 父拒绝优先于空成员；`no_members` 只表示本次编译没有启用绑定成员，不能推断入站级启用状态或 B 资格。B 逐用户判定留 N06-F04。 |
| Minimal verification | #1508真实Binding→CompileFrozen→BuildTrafficPolicy→Node完整单例/准确周期→F02→F03，证明父拒绝/空成员/B拒绝仍保成员及不修改。#1523生产F01固定head fd2229ce逐同次编译入站调用F03，并在计划中保留空成员入站；本包定向3顶层PASS、0FAIL/SKIP。 |


## N06-F04 — `EvaluateClientPolicy(binding, receivedEligibility, parents, now)`

| Field | Current contract |
|---|---|
| Owner | PM10 / Traffic, Quota & Node Autonomy |
| Kind / points | service / 3 |
| Responsibility | #1514 已验收最近 B 资格与本地到期可调用纯判定子片；继承已交 F02/F03 的成功父决定，不计完整 F04 三点或实际执行。 |
| Input | `trafficpolicy.InboundMembership`为同一Node已校验完整七字段成员；其稳定ClientID对应最近`trafficpolicy.ClientEligibility`；父`quota.Decision`为同次准确node周期成功执行F02→F03的结果，另传显式`now time.Time`。生产F01按原样ClientID配对资格/final身份后逐成员调用；F03已包含A，只传一个父决定。 |
| Output | `quota.EvaluateClientPolicy(binding,received,parent,now) (quota.Decision,error)`；资格 ClientID 不在成员内时零决定/error；合法配对的父拒绝为 `parent_disabled`，中心拒绝保其 Reason，已下发到期等号起为 `expired`，否则允许/Reason 空。 |
| Caller / actor | N06-F01 |
| Calls | — |
| State / side effect | 纯判定，不修改入参、Node singleton/counter/Core，不离线重算B或引入第二truth。生产F01在完整reader/counter/F02成功后才调用F03/F04，错误保原cause/零计划，不能以零Decision冒充父拒绝；旧四字段collection业务保留。 |
| Result / debug | 已校验配对下先继承父拒绝，再保留 `!Eligible` 的最近中心拒绝原因，最后仅以已下发 `ExpiresAt` 作本地截止（`now >= ExpiresAt`）；nil 不到期。离线不自动解禁已下发拒绝；`no_members` 不停用或删除入站对象。 |
| Minimal verification | #1514固定head 871fe74d独立验收真实Controller资格→同次编译成员/七字段→Node SQLite重开→F02/F03/F04，证明最近B拒绝、到期、父限制、错配及不修改。#1523生产F01固定head fd2229ce按稳定ClientID跨入站复用资格和final身份并逐成员调用F04；定向3顶层PASS、0FAIL/SKIP。 |


## N06-F05 — `quota.ApplyEnforcementPlan(ctx, runtime, reports, request)`

| Field | Current contract |
|---|---|
| Owner | PM10 / Traffic, Quota & Node Autonomy |
| Kind / points | service / 4 |
| Responsibility | 分别消费同次原始认证JSON与当前Plan有效候选；预过滤启动核有效文件/真实用户/boot后报告，混合F08以双协议已过滤候选一次重建后核用户；日常同boot F06/F07与Node A F10保持。 |
| Input | context.Context；production EnforcementRuntime、caller已迁移Node DB上的*enforcement.EnforcementRepo；ApplyEnforcementRequest{Plan,RevisionID,CoreType,Core,CompleteConfig,EffectiveConfig,APIAddress,Previous,RebuiltStatus}。CompleteConfig是同版未过滤认证来源，EffectiveConfig由caller消费PM08 PrepareEffectiveConfig生成；Plan/实际binary/config/API/revision/boot由caller配对并持独占窗口。Previous仅匹配同boot Complete收据，或RebuiltStatus为刚完成受控重建的真实正PID。 |
| Output | (ApplyReport,error)；字段NodeID,RevisionID,Core,APIAddress,CoreBootID,CoreRebuilt,ConfigReplaced,Actions,Recorded,Complete。失败保成功Core动作/真实已提交F16行/原cause；Complete仅证明本次F05对已配对运行代完成限制，不表示完整Apply/Agent ready。 |
| Caller / actor | N01-F03;N02-F03;N05-F08;N06-F11;N08-F06;N09-F06;N12-F05;N07-F04 |
| Calls | N03-F16;N03-F17;N04-F04;N04-F10;N06-F06;N06-F07;N06-F08;N06-F10;N07-F04 |
| State / side effect | 先配对原始/有效P0 tag、协议、允许身份和完整client对象；预过滤启动及纯VLESS A恢复重启前读取实际有效文件并与当前候选逐字节相同，重建后读真实用户与前后boot再写F16。混合F08候选已过滤双协议，不事后补删；仅按用户批准清理旧重复VLESS循环。真实动作/已提交行/错误cause与日常F06/F07、F10保持。F05直接消费N07-F04名下GetInboundUserEmails，不直接调PrepareEffectiveConfig或完整Apply；#1644已有N08-F06生产内部caller仅在同次Bundle安装成功后传入原始/有效JSON、Plan、manifest revision/CoreType、实际Core/RebuiltStatus、显式API和生产EnforcementRepo；有效文件/真实用户/boot检查与F16写入仍由本F05执行。#1651上层内部caller已在本F05成功后提交匹配策略；本F05 Complete仍非完整Apply ready，#1658来源保留已由上层成功链接通，#1665上层成功运行记录已接，#1672 N07-F04恢复primitive又在旧确认源按当前策略重建后调用本F05；#1679已将该恢复primitive接入N08-F06同次内部失败选择；#1686在该恢复/F05无错后已接restored/failed必要记录；完整三态/其他失败记录与Agent/F12仍缺。 |
| Result / debug | quota: ApplyEnforcementPlan分阶段包装原始/有效输入失配、文件/当前用户/boot及provider/SQLite错误，保cause和部分报告；Complete仅表示本片已配对运行代，不表示完整Apply ready。 |
| Minimal verification | #1624 fixed9c8c9d3e→finald70e908b仅README/task，final/merge tree5e8a70b3一致；PM独立官方Xray26.7.28/5ca6f4b、生产Node DB/F01与真实provider，2组合+5定向PASS/0FAIL-SKIP。覆盖预过滤、混合重建、A恢复当前文件、日常动作及真实部分错误；受控systemctl非生产Agent/systemd。 |


## N06-F06 — `DisableVLESSClient(ctx, provider, binding)`

| Field | Current contract |
|---|---|
| Owner | PM10 / Traffic, Quota & Node Autonomy |
| Kind / points | service / 3 |
| Responsibility | 通过真实 N04-F08 热移除调用方指定的 VLESS 认证用户。 |
| Input | context、`*xray.UserProvider`（调用方显式 loopback endpoint）、`quota.VLESSClientBinding{Email, InboundTags}`；email/tags 必须对应实际 Core 配置，不从 collection policy 或展示字段推导。 |
| Output | error；保留真实 provider cause 与失败入站 tag。 |
| Caller / actor | N06-F05（尚未实现；无 production Agent caller）。 |
| Calls | N04-F08 |
| State / side effect | 仅移除指定入站认证用户；不改资格、policy、账本、配置或运行状态，不保证存量连接立即终止。 |
| Result / debug | 非空目标列表按输入顺序逐入站处理，首错停止并保留 cause；已完成移除不回滚、后续不执行，无 retry/restart/fallback。nil 仅表示给定目标全部移除，不代表全限制或 Apply 成功。 |
| Minimal verification | 真实 provider→固定官方 Xray，多目标入站 Core 用户列表前后变化，控制用户与未请求入站不动；针对性 RPC 失败、取消及 cause 传播。继承 PM08 认证效果证据。 |


## N06-F07 — `EnableVLESSClient(binding)`

| Field | Current contract |
|---|---|
| Owner | PM10 / Traffic, Quota & Node Autonomy |
| Kind / points | service / 3 |
| Responsibility | quota 层按调用方明确的目标顺序消费真实 N04-F07 `AddVLESSUser`，供后继 N06-F05 恢复 VLESS 认证用户；本函数不决定目标或资格。 |
| Input | `ctx`、绑定实际 loopback endpoint 的 `*xray.UserProvider`、`[]VLESSClientEnableTarget{InboundTag, User xray.VLESSUser{UUID,CoreEmail,Flow}}`；每项目标及用户材料对应同一实际配置。F01 Plan 和七字段 policy maps 没有 UUID/Flow，不是凭据来源。 |
| Output | `error`；空目标报错；失败带入站 tag，以 `%w` 保留真实 provider/Core/context cause。 |
| Caller / actor | N06-F05 |
| Calls | N04-F07 |
| State / side effect | 仅在 Core 给定 VLESS 入站逐项添加给定认证用户；先前成功保留，首错后的目标不执行。不写 policy、资格、账本、配置或运行状态。 |
| Result / debug | 非空目标按输入顺序各调用一次 Add；首错停止，不回滚、重试、重启或 fallback。nil 只表示给定目标全部添加，不代表 Core/maps 配对、完整 F05 限制执行或 Apply 成功。 |
| Minimal verification | 真实 quota 消费者→生产 Add provider→固定官方 Xray：两个请求入站添加前后目标认证、payload 与 Core 用户状态，控制和未请求入站不变；真实 Core 中途失败保 cause/失败 tag 且前项成功后项未动，取消保 cause。PM 固定产品 head `ea0ff91c` 独立执行定向验证，3 PASS、0 FAIL、0 SKIP；见 PR #1533 验收。 |


## N06-F08 — `ApplyHysteriaClientChanges(ctx, provider, changes)`

| Field | Current contract |
|---|---|
| Owner | PM10 / Traffic, Quota & Node Autonomy |
| Kind / points | service / 3 |
| Responsibility | 从同次Plan与caller完整配置构造Hysteria完整允许clients，一次消费N04-F09。F05现可传双协议已过滤的整份EffectiveConfig，避免混合重建带回拒绝VLESS；原直接CompleteConfig过滤能力保留。 |
| Input | context.Context；HysteriaClientChanges{Plan EnforcementPlan,Core xray.ConfiguredCore,CompleteConfig []byte,EffectiveConfig []byte}；EffectiveConfig非nil时作为整份变换/替换来源，否则保留原CompleteConfig路径。F05先以原始CompleteConfig配对真实认证/同次Plan并核候选；直接caller须保证当前有效候选正确。provider为窄ReplaceHysteriaUsers seam，Plan/运行email不是认证来源。 |
| Output | `(xray.ReplaceHysteriaUsersResult, error)`；输入/配置/Plan 错误返回零结果且不调用 provider，provider 结果与 error 直接返回并保留原 cause。 |
| Caller / actor | N06-F05 |
| Calls | N04-F09 |
| State / side effect | 仅内存解析/过滤选定的完整配置，文件检查/替换/一次重启由N04-F09完成；保允许Hysteria原client对象和其他配置（含候选已过滤VLESS）。配置、Plan和provider错误保cause/原结果，不写policy/账本/执行报告，无新重试/回滚/缓存。 |
| Result / debug | 只过滤选定完整配置的Hysteria clients，允许空集；传入有效候选时保持VLESS已过滤内容。provider恰调用一次，结果只表示文件替换/重建事实，F05再读真实用户/boot后报告，不能按PID宣称完整ready。 |
| Minimal verification | #1624 PM固定9c8c9d3e的真实混合重建及整份候选定向验证PASS；候选和重建后用户均无拒绝VLESS，至多一次所需重启，真实替换后失败cause保持。既有CompleteConfig直接过滤能力保留。 |

## N06-F09 — `DisableInbound(ctx, provider, request)`

| Field | Current contract |
|---|---|
| Owner | PM10 / Traffic, Quota & Node Autonomy |
| Kind / points | service / 3 |
| Responsibility | 从 caller 同次 `EnforcementPlan` 与完整 Xray JSON 按稳定 `InboundID` 解析唯一实际业务 `vless`/`hysteria` tag，并通过 PM08 已交付的窄 provider 移除当前 Core handler。 |
| Input | `context.Context`；`InboundRemover`（PM08 `xray.UserProvider.RemoveInbound(ctx, actualTag)` seam）；`InboundDisableRequest{Plan EnforcementPlan, InboundID string, CompleteConfig []byte}`。Plan 与 CompleteConfig 必须来自同一 caller snapshot；F01 Plan/maps 不是认证凭据来源。 |
| Output | `error`；输入/Plan/配置冲突在 provider 前失败且零调用；成功只代表本次运行 Core 的一次 RemoveInbound RPC 成功。真实 provider/Core/context cause 以 `%w` 保留。 |
| Caller / actor | N06-F10 |
| Calls | PM08 `UserProvider.RemoveInbound(ctx, actualTag)`（#1580 provider seam；该薄 provider 不新增 catalog Function ID，因此 `active_call_edges.csv` 不伪造 N04-F09 或其他编号边） |
| State / side effect | 只移除当前 Core 的指定 handler；不删完整配置、不写 policy/账本/执行报告/runtime state，不重启、重试、回滚或 fallback。Core 重建后的完整限制重施加及 ready 由 N06-F05 负责。 |
| Result / debug | 错误带稳定 `InboundID`、实际 tag 和 protocol 上下文；只接受 `vless`/`hysteria`，不作用 API 入站；未知 tag 与取消保持真实 cause。 |
| Minimal verification | 真实 quota consumer→PM08 provider→pinned official Xray：目标调用前认证往返、调用后目标新连接失败，控制业务入站与 API 保持；非法输入零 provider 调用、provider cause 传播及同次 tag/protocol 校验由定向测试证明。 |


## N06-F10 — `DisableNodeTraffic(ctx, provider, request)`

| Field | Current contract |
|---|---|
| Owner | PM10 / Traffic, Quota & Node Autonomy |
| Kind / points | service / 3 |
| Responsibility | Node A 耗尽时从同次完整 Plan/真实 Xray JSON 找齐全部 P0 `vless`/`hysteria` 业务入站，逐个复用 N06-F09 移除当前 Core handler；保留 API/Agent/SSH 管理。 |
| Input | `context.Context`；`InboundRemover`（F09/PM08 provider seam）；`NodeTrafficDisableRequest{Plan EnforcementPlan, CompleteConfig []byte}`。Plan 与完整 JSON 来自同一 caller snapshot；`Plan.Node` 须为 `Allowed=false, Reason="node_quota"`，Plan/maps 不作认证材料。 |
| Output | `([]string, error)`；按 Plan 原序返回已成功移除的原样稳定 `InboundID`。预核失败为 nil 列表、零 provider 调用；执行首错返回先前成功列表和保留真实 cause 的 error，后项不调用；nil error 仅表示本次运行 Core 的全部目标已移除。 |
| Caller / actor | N06-F05 |
| Calls | N06-F09 |
| State / side effect | 首个 RPC 前核完整配置全部业务目标与 Plan 一一对应，含空成员入站并排除 API；空/冲突/坏输入零动作。只移除当前 Core handler，不写完整配置、policy、账本、执行报告或 runtime state；不重试/回滚/重启/缓存。F05 负责重建后完整重施加和 ready。 |
| Result / debug | 按 Plan 顺序逐目标调用 F09 一次；失败带稳定 `InboundID`/实际 tag，以 `%w` 保留 F09/provider/Core/context cause 和先前成功列表。API/Agent/SSH 管理通道不作为业务目标；不保证旧连接立即断开、重建后仍受限或完整 Apply 成功。 |
| Minimal verification | PM 固定产品 head `a4b9197a` 定向 5 项 PASS、0 FAIL/SKIP；真实 F10→F09→PM08 provider→固定官方 Xray，两个业务入站调用前认证往返、移除后新连接均失败且 API 响应；另一真实 Core 第二目标缺 handler 证明首项成功、首错 cause/部分结果和 API 保留。 |


## N06-F11 — `ProcessScheduledResets(now)`

| Field | Current contract |
|---|---|
| Owner | PM10 / Traffic, Quota & Node Autonomy |
| Kind / points | service / 3 |
| Responsibility | daily/weekly/monthly/fixed/manual。 |
| Input | 时间 |
| Output | ResetReport |
| Caller / actor | N01-F03 |
| Calls | N03-F14;N06-F01;N06-F05 |
| State / side effect | 仅操作本Function明确职责对应的领域状态或注入依赖；路径ownership见active_module_map。 |
| Result / debug | 只处理节点A本地周期；B由中心推进。保留历史/raw baseline，重置后重算全部有效限制。 |
| Minimal verification | 按本函数明确行为选择最小验证；无固定单元/集成数量、覆盖率或形式 Gate。 |


## N07-F01 — `GetRunningConfig()`

| Field | Current contract |
|---|---|
| Owner | PM08 / Node Core Runtime & Deployment Apply |
| Kind / points | service / 3 |
| Responsibility | 读取唯一配置与实际状态。 |
| Input | 无 |
| Output | *RunningConfigState；缺记录 nil,nil（IPC 为 null） |
| Caller / actor | N02-F10;N10-F03 |
| Calls | N03-F07 |
| State / side effect | 仅操作本Function明确职责对应的领域状态或注入依赖；路径ownership见active_module_map。 |
| Result / debug | 读取唯一配置与实际状态。 |
| Minimal verification | 按本函数明确行为选择最小验证；无固定单元/集成数量、覆盖率或形式 Gate。 |

具体可调用合同与最小证明见 [PM08 #1182](../pm/PM08/workers/running-state-1182.md)。单例字段为 sourceRevisionId/requestedRevisionId/runningRevisionId、coreType/coreVersion/binaryPath/configPath、runtimeState/status；旧 active 仅未核实来源，读取错误保留 cause，不据 PID 或文件推定已应用。本片只有真实存储与 service→runtime.status/PM09 collector，生产 Agent composition 和完整 Apply 尚未交付。


## N07-F02 — `InstallCore(version, source)`

| Field | Current contract |
|---|---|
| Owner | PM08 / Node Core Runtime & Deployment Apply |
| Kind / points | service / 3 |
| Responsibility | 下载或接收 Xray 二进制。 |
| Input | Core版本/官方URL |
| Output | InstallResult |
| Caller / actor | N02-F03 |
| Calls | — |
| State / side effect | 仅操作本Function明确职责对应的领域状态或注入依赖；路径ownership见active_module_map。 |
| Result / debug | 安装二进制，不提前改变有效配置状态。 |
| Minimal verification | 按本函数明确行为选择最小验证；无固定单元/集成数量、覆盖率或形式 Gate。 |


## N07-F03 — `CheckCandidateConfig(revisionID, binary, configPath)`

| Field | Current contract |
|---|---|
| Owner | PM08 / Node Core Runtime & Deployment Apply |
| Kind / points | service / 4 |
| Responsibility | 真实消费 N04-F01，关联本次配置标识；临时候选不是备用配置。 |
| Input | 本次 revisionID、调用方显式提供的 Xray binary 与临时候选 configPath，均为 string；无新默认或配置来源。 |
| Output | `(ConfigCheckResult, error)`；结果含原样 `RevisionID string` 与 `TestResult xray.TestResult`。 |
| Caller / actor | N08-F05;N07-F04 |
| Calls | N04-F01；直接调用 `xray.TestConfig(binary, configPath)` 一次。 |
| State / side effect | 成功失败均不提交有效配置、策略或运行状态；不启停 Core。 |
| Result / debug | 原样返回 provider error；保留 stdout/stderr、Started/ExitCode、失败类别与底层 cause，失败仍带本次 RevisionID。 |
| Minimal verification | 真实 provider 进程调用：成功、exit23拒绝、缺失binary；标识/结果/cause与候选及有效配置/策略不变。 |

实现与精确接口：[候选检查任务](../pm/PM08/workers/n07-f03-check-candidate-config-1173.md)，`internal/node/deploy/check_candidate_config.go`。永久ownership保持；#1628 InstallEffectiveConfig已新增真实N07-F04→N07-F03消费。


## N07-F04 — `ApplyRunningConfig(candidate, policy)`

| Field | Current contract |
|---|---|
| Owner | PM08 / Node Core Runtime & Deployment Apply |
| Kind / points | orchestrator / 5 |
| Responsibility | 完整Apply编排仍后继；已交纯有效候选准备、运行用户读取、InstallEffectiveConfig及#1672 RestoreConfirmedConfig恢复primitive。恢复按旧确认原始源和当前限制重建真实Core，F05完成才Restored；#1679 N08-F06内部失败入口已有真实恢复caller；完整三态/失败记录及Agent仍后继。 |
| Input | 完整Apply仍取已检查候选/匹配策略/恢复上下文；既有InstallEffectiveConfig/Prepare/GetInboundUserEmails合同保持。RestoreConfirmedConfig(ctx,ConfirmedConfigRecoveryInput{StateDBPath,Running,Core,NodeID,PolicyReader,Counter,Now,Runtime,EnforcementRuntime,Reports,APIAddress})；Running/当前完整PolicyReader/Counter/Reports和StateDBPath来自caller同一已迁移Node DB，显式实际Core/API/NodeID/Now配对并持独占应用窗口，旧running须仍选择待恢复revision。 |
| Output | 完整RuntimeApplyResult仍后继。既有EffectiveInstallResult/纯准备/运行读取返回保持。恢复返回(ConfirmedConfigRecoveryResult{RevisionID,CoreType,CoreVersion,Core,Plan,Install,Enforcement,FailurePhase,Restored},error)；仅真实安装及F05无错才Restored=true。错误保阶段、原cause及已发生结果；不写外层running或返回完整Apply ready。 |
| Caller / actor | N08-F06;N06-F05 |
| Calls | N06-F01;N04-F03;N04-F02;N04-F05;N07-F03;N08-F06;N06-F05 |
| State / side effect | 既有Install仍为Prepare→候选检查→Stop零PID→单文件rename→Start，成功结果供F05，检查前旧文件/服务不变。#1672恢复入口一次ReadCurrentBundle选旧确认原wire→当前完整七字段策略/准确CycleUsage/显式Now调F01→同源/Plan调Install→同源原始/有效JSON与真实RebuiltStatus调F05；F05无错才Restored。恢复不读旧Bundle policy，不从过滤JSON反建认证，不写policy/running/counter；错配沿既有严格provider返回。无新DB/事务/锁/cache/retry或二次自动恢复。N07-F04→N08-F06仅调用其ReadCurrentBundle helper，N07-F04→N06-F05为恢复后限制确认；反向既有边分别指Install与GetInboundUserEmails，真实Go函数不递归调用完整Apply。#1679 N08-F06内部失败入口在同次候选检查成功后应用出错时已调用本恢复primitive一次；恢复成功仍保原应用错误，恢复失败保两因及unknown。#1686现有N08-F06入口又在真实恢复成功后保存restored/failed，原应用错及必要记录写错仍保留；完整三态/其他失败记录与Agent仍后继。 |
| Result / debug | 恢复以input/source/evaluate/install/enforcement保真实%w cause；source/evaluate前错零配置动作，install/F05错保已置入/启动/部分限制报告且Restored=false。成功只证明本次真实恢复/当前限制完成。既有Install的prepare/write/check/stop/install/start阶段和读取错误保持，无新事件码。 |
| Minimal verification | #1672/#1677 PM固定产品97a1c321→证据b1142cd9；Worker d3b4a6cd与PM证据b1142cd9三产品/任务blob及treeb1a62835相同，b1142cd9→final67438fa6仅README；final/merge a8a509cc的tree均a7e7d130。PM独立官方Xray26.7.28/生产持久revision与Bundle/Node DB/当前七字段策略/准确CycleUsage=8/F01，1PASS/0FAIL-SKIP。官方exit23候选拒绝后受控Stop→真实恢复旧源/新boot/7条F05，旧Bundle允许而当前策略拒绝用户不被放行；真实SQLite后续F05错保4条已提交报告/新boot/cause且Restored=false。counter/raw/policy/running保持，受控Start非生产systemd/Agent。 |

具体接口与证据：[纯准备](../pm/PM08/workers/n07-f04-effective-core-config.md)、[运行读取](../pm/PM08/workers/n07-f04-runtime-users-1612.md)、[有效文件置入/受控启动](../pm/PM08/workers/n07-f04-effective-install-1628.md)、[#1672恢复primitive](../pm/PM08/workers/n07-f04-recovery-1672.md)。真实新链为RestoreConfirmedConfig→ReadCurrentBundle→Running.Get，及RestoreConfirmedConfig→F01/Install/F05；没有完整ApplyBundle或ApplyRunningConfig生产caller。完整名称、owner/points及后继责任保持。


## N07-F07 — `DeleteUnusedCoreVersion(version)`

| Field | Current contract |
|---|---|
| Owner | PM08 / Node Core Runtime & Deployment Apply |
| Kind / points | service / 3 |
| Responsibility | 禁止删除当前运行版本。 |
| Input | 未使用Core版本 |
| Output | error |
| Caller / actor | N02-F03 |
| Calls | N03-F07 |
| State / side effect | 仅操作本Function明确职责对应的领域状态或注入依赖；路径ownership见active_module_map。 |
| Result / debug | 禁止删除当前运行版本。 |
| Minimal verification | 按本函数明确行为选择最小验证；无固定单元/集成数量、覆盖率或形式 Gate。 |


## N07-F08 — `ReconcileRunningConfigState()`

| Field | Current contract |
|---|---|
| Owner | PM08 / Node Core Runtime & Deployment Apply |
| Kind / points | service / 3 |
| Responsibility | 只按实际运行事实核对配置标识，不猜测已应用。 |
| Input | 运行进程与本地配置状态 |
| Output | RepairReport |
| Caller / actor | deployment command and runtime command |
| Calls | N04-F05;N03-F08 |
| State / side effect | 仅操作本Function明确职责对应的领域状态或注入依赖；路径ownership见active_module_map。 |
| Result / debug | 只按实际运行事实核对配置标识，不猜测已应用。 |
| Minimal verification | 按本函数明确行为选择最小验证；无固定单元/集成数量、覆盖率或形式 Gate。 |


## N08-F01 — `InspectBundle(path)`

| Field | Current contract |
|---|---|
| Owner | PM08 / Node Core Runtime & Deployment Apply |
| Kind / points | service / 3 |
| Responsibility | 读取 schema/node/revision/core type/version，保持共享 Bundle consumer core-neutral。 |
| Input | bundle path |
| Output | BundleManifest |
| Caller / actor | N08-F06 |
| Calls | — |
| State / side effect | 仅操作本Function明确职责对应的领域状态或注入依赖；路径ownership见active_module_map。 |
| Result / debug | 读取 schema/node/revision/core type/version；不做密码学验证 |
| Minimal verification | 按本函数明确行为选择最小验证；无固定单元/集成数量、覆盖率或形式 Gate。 |


## N08-F02 — `ValidateBundleTarget(manifest)`

| Field | Current contract |
|---|---|
| Owner | PM08 / Node Core Runtime & Deployment Apply |
| Kind / points | pure_or_adapter / 2 |
| Responsibility | 校验 bundle.xui/v2 与目标 Node；拒绝 v1（包括旧 stage-only），不解释为立即生效。 |
| Input | bundle.Manifest：schemaVersion、nodeId、revisionId、core_type、core_version、components；本函数只校验 schemaVersion 与 nodeId。 |
| Output | error；schema unsupported / Node blank / exact mismatch，metadata 错误保留 cause。 |
| Caller / actor | N08-F06 |
| Calls | N03-F04 |
| State / side effect | 只读 MetaReader.GetMeta("node.id")，无 DB lifecycle、Slot 校验、配置或策略写入。 |
| Result / debug | NODE_BUNDLE_TARGET_VALIDATE，schema/node_id/revision_id/phase；既有非 Slot 错误分类保留。 |
| Minimal verification | 无 Slot v2 round-trip → Inspect → 真实 MetaRepository target → Extract；拒绝 v1/错误 schema/Node，保留只读与 cause 证明。 |

共享 Bundle 不新增 Function ID 或调用边。PM07 为唯一 owner，精确输入/结果合同见 [BUNDLE-CONTRACT #1171](../pm/PM07/workers/bundle-single-config-1171.md)：Manifest 使用 v2 与 revisionId；ApplyResult 返回 nodeId/revisionId/runningRevisionId/core_type/runtimeState/status/stages，runtimeState 为 applied/unchanged/restored/unavailable/unknown。unknown 仅表示中心观察未知，不证明节点成功或恢复；真实 Apply/限制执行仍由后继实现完成。


## N08-F03 — `ExtractBundle(path, staging)`

| Field | Current contract |
|---|---|
| Owner | PM08 / Node Core Runtime & Deployment Apply |
| Kind / points | service / 3 |
| Responsibility | 完整decode后独占创建调用前不存在的staging；已存在则冲突且不修改。按Kind固定物化core-config与traffic-policy，未知Kind不物化；创建后失败删除staging，成功交调用外围清理。保持当前单运行配置产品合同。 |
| Input | bundle JSON path；调用前不存在的 staging |
| Output | PM08 Node-local ExtractReport 仅含 CoreConfigPath、TrafficPolicyPath；对应 component 缺失则字段为空；不增加 count/bytes/digest/time/status 或通用 registry |
| Caller / actor | N08-F06 |
| Calls | — |
| State / side effect | 仅操作本Function明确职责对应的领域状态或注入依赖；路径ownership见active_module_map。 |
| Result / debug | 完整decode后独占创建调用前不存在的staging；已存在则冲突且不修改。按Kind固定物化core-config与traffic-policy，未知Kind不物化；创建后失败删除staging，成功交调用外围清理。保持当前单运行配置产品合同。 |
| Minimal verification | 按本函数明确行为选择最小验证；无固定单元/集成数量、覆盖率或形式 Gate。 |


## N08-F04 — `ApplyPolicyDocument(policy)`

| Field | Current contract |
|---|---|
| Owner | PM08 / Node Core Runtime & Deployment Apply |
| Kind / points | service / 3 |
| Responsibility | 已交严格四字段 policy decode→PM10 singleton 保存 leaf；#1494 已交七字段匹配策略直接消费，两种 wire 均可显式 Apply/store，四字段不能冒充完整限制。 |
| Input | Bundle opaque `TrafficPolicyDocument` JSON：严格旧四字段（原 NodeUsageMode/三组 final maps）或严格七字段（另有显式 A bytes、每 Client 全局 B 资格/原因/可空到期、每 inbound 协议/成员）；七字段残缺在 store 前失败，不回退旧格式。 |
| Output | `PolicyApplyResult{Applied:true}` 只表示策略保存成功；不表示运行 Core、限制执行或完整 Apply。 |
| Caller / actor | N02-F03;N08-F06 |
| Calls | N03-F23 |
| State / side effect | 现有strict decode→兼容四/七字段Validate()→PM10 N03-F23单次写同一singleton，不清usage/counters、不加事务/rollback。#1651已有N08-F06生产内部caller仅在同次Install/F05无错后以保留的完整七字段TrafficPolicyJSON消费；F04自身公开合同不变，Applied=true只表示保存，#1658上层同次来源保留已接，#1665成功运行记录已接，完整Apply失败恢复/错误记录仍后继。 |
| Result / debug | decode/validate 失败零 store，写失败保 cause 与旧 policy/counters；`Applied=true` 不能当已执行，四字段成功也不是完整限制。独立 B 更新与旧 Bundle 的交会留后继 F12/Apply 处理。 |
| Minimal verification | #1494 PM固定head ff8354cc已验收七字段Bundle→Node strict decode/Apply→同一singleton reopen；旧四字段Bundle→Apply/store→collection读仍成功而新完整读失败，残缺七字段零store，真实SQLite写失败旧policy/counters不变。仅直接消费，不计完整N08-F06/Apply。 #1651/#1656新增实际Install→F05→F04生产消费，PM固定b086c0c5独立官方Xray/生产Node DB 1PASS/0FAIL-SKIP；完整策略重开，安装/F05错零提交，真实SQLite策略写错保旧policy和前阶段事实。 |


## N08-F05 — `CheckBundleConfig(manifest, binary, configPath)`

| Field | Current contract |
|---|---|
| Owner | PM08 / Node Core Runtime & Deployment Apply |
| Kind / points | service / 3 |
| Responsibility | 连接共享 Bundle 本次标识与真实候选配置检查；仅支持 P0 Xray。 |
| Input | `bundle.Manifest`、显式 Xray binary、已物化候选 configPath（如 ExtractReport.CoreConfigPath） |
| Output | `(ConfigCheckResult, error)`，复用 N07-F03 的 RevisionID/TestResult |
| Caller / actor | N08-F06（后继，尚未实现） |
| Calls | N07-F03 |
| State / side effect | 不提交有效配置、策略、运行状态或 counter，不启停 Core；不重做 N08-F02 schema/Node 校验或提取。 |
| Result / debug | xray 时原样返回 CheckCandidateConfig(manifest.RevisionID, binary, configPath) 的结果/error/cause；非 xray 返回 ErrBundleCoreUnsupported、本次标识与零 TestResult，且不调用 tester。成功仅为检查通过。 |
| Minimal verification | 共享 Bundle v2 标识经真实 N07-F03/N04-F01，成功/exit23/缺失 binary 的结果及 cause 保留；候选/有效配置/策略字节不变；非 xray 不调用 tester。 |

精确 Go API 与允许路径见 [N08-F05 #1175](../pm/PM08/workers/n08-f05-check-bundle-config-1175.md)，实现路径 `internal/node/deploy/check_bundle_config.go`。不复制 Bundle 或 provider，不创建未来 Core 框架。

## N08-F06 — `ApplyBundle(path)`

| Field | Current contract |
|---|---|
| Owner | PM08 / Node Core Runtime & Deployment Apply |
| Kind / points | service / 3 |
| Responsibility | 拥有单配置Apply完整主流程（尚未完成）；既有同次成功记录、一次恢复、restored/failed、即时unavailable与成功收据/同boot检查拒绝unchanged已交。ApplyMatchedBundle一次执行原FailureOutcome并给公共汇总/原Outcome-error，公开四候选阶段、原Recovery的restore和#1736原三个记录点的record尝试。按实际顺序可有两个同名record，指针确认该次持久化成功；不新增执行或writer，真实caller仍仅测试。其余必要阶段/真实consumer/完整RecordDeployment及ApplyBundle(path)、其他失败身份/Agent/IPC/周期仍后继。 #1741仅公开原目标校验validate事实；不重读Bundle、不调用额外provider、不补早期身份，不表示完整Apply或候选最终运行。 #1746已交read失败的同成功收据/confirmed/同boot unchanged及原失败writer直接消费，不扩其他早期失败。 #1751已交target校验失败的同成功收据/confirmed/同boot unchanged和空请求失败记录，公开validate原application原因与record写入原因；真实caller仍仅测试，其他早期失败与完整Apply/AgentIPC仍后继。 #1756已交收到策略拒绝的同成功收据/confirmed/同boot unchanged及同一次空请求失败记录；原公共wrapper不改，validate仍succeeded而整体failed。安装后策略提交失败与恢复保持，真实caller仍仅测试，其他必要缺口及完整Apply/AgentIPC后继。 #1761补合法候选限制评估失败的原成功收据/confirmed/Core/API/同boot unchanged及同一次空请求失败记录，仅两条件；原public wrapper/provider不改，实际caller仍仅测试，完整Apply/AgentIPC及其余必要缺口仍后继。 #1765：只将检查前内层input准入及零manifest比较例外加入原两条件；原FailureOutcome观察/失败Upsert和ApplyMatchedBundle直接消费。外层input、所有provider及公共wrapper保持，actual Apply caller仍仅测试；不称完整Apply/AgentIPC。 #1770仅闭合实际checker未启动的原unchanged准入；公共wrapper不改，actual caller仍仅测试，真实接入和完整Apply后继。 |
| Input | 完整Apply仍取本次Bundle路径。新增InstallMatchedBundleWithFailureOutcome(ctx,MatchedBundleFailureOutcomeInput{RunningRecord MatchedBundleRunningRecordInput,CurrentPolicy quota.FullTrafficPolicyReader,Previous *MatchedBundleRunningRecordResult})；既有RunningRecord保SourceRetention/Running，SourceRetention保PolicyCommit/StateDBPath，PolicyCommit保Enforcement/PolicyStore，Enforcement保Install/EnforcementRuntime/Reports/APIAddress，Install保ReceivedPath/Target/Counter/Runtime/Core/Now。Running/CurrentPolicy/PolicyStore/Reports/Counter与StateDBPath来自同一已迁移Node DB；caller持独占窗口、同次不可变Bundle及实际Core/API/时间配对。CurrentPolicy读当前持久完整策略，不能用旧Bundle policy代替。 Previous可选，仅为此前err=nil的生产成功RunningRecord原样结果；从该成功动作到本次检查拒绝、#1746 read失败、#1751 target校验失败、#1756收到policy拒绝或#1761限制评估失败由caller连续持同一独占应用窗口，且无其间Core/config mutation，不是手造或持久缓存。 #1706新增ApplyMatchedBundle(ctx,input MatchedBundleFailureOutcomeInput)，完整原样复用以上输入与Previous窗口合同，不新增依赖或请求ID参数。 #1756该原样成功Previous及连续独占无mutation/同库窗口也适用于收到策略strict decode/ValidateFull拒绝；不补本次空manifest或请求身份。 #1761同一成功Previous及连续独占无Core/config mutation/同库窗口也适用于合法候选的F01限制评估失败；生产CounterRepo仍读准确node scope CycleUsage，不补本次空manifest/请求身份。 #1765：检查前仅内层Matched.FailurePhase=input拒绝可沿原Previous门槛；Previous仍为此前err=nil生产成功RunningRecord原样收据，从该成功到本次失败连续同一caller独占无Core/config mutation，同库confirmed/Core/API/boot；外层Running/SourceRetention/PolicyCommit/Enforcement输入拒绝不扩。 #1770：同一原成功Previous/连续独占无Core运行进程或配置mutation/同库窗口也适用于实际候选checker未启动；所有既有成功收据、confirmed/Node/Core/API/同boot门槛保持。 |
| Output | 内部返回(MatchedBundleFailureOutcomeResult{RunningRecord,Recovery *ConfirmedConfigRecoveryResult,FailureRecorded *RunningConfigState,RuntimeState bundle.RuntimeState,RunningRevisionID},error)。成功沿真实Recorded给applied/本次ID；恢复无错为restored/旧ID，失败记录Upsert成功才给FailureRecorded，写错保恢复事实和原应用、restored-record两cause。#1701实际候选检查拒绝且Previous/当前running/Core/Node/API/同boot配对才unchanged/旧ID，一次Upsert成功才FailureRecorded非nil；缺证或boot变化unknown/空ID。Get/boot读错保unknown与unchanged-observe两cause；writer错仍保unchanged/旧ID、指针nil与unchanged-record两cause。除#1746 read、#1751 target、#1756收到policy拒绝、#1761 evaluate失败与#1765内层input拒绝满足同成功收据/confirmed/同boot门槛外，尚未实际检查的前错仍unknown/空ID；#1693恢复错后读真实N04-F05一次，零MainPID即时unavailable/空ID，正PID或读取错仍unknown/空ID，FailureRecorded=nil；保原应用/恢复两cause，读取错另保phase=observe第三cause。#1706新增(MatchedBundleApplyResult{Apply bundle.ApplyResult,Outcome MatchedBundleFailureOutcomeResult},error)：Apply.NodeID/RevisionID/CoreType取同次返回manifest，RunningRevisionID/RuntimeState沿原Outcome，仅原err=nil才succeeded，其余failed。前链无manifest时请求字段空。公共Stages：Check.RevisionID空不造check-config；同次真实validate可单独存在，无任何实际阶段才nil；非空先有一个check-config，Started且exit0才succeeded，未启动/非零failed并取原typed TestConfigError.Error。检查Detail原revision_id/started，仅Started带exit_code。仅同次检查通过后紧接追加一个apply-config：Matched.FailurePhase=install为failed，否则安装无错为succeeded；后续F05/policy/source/record/恢复错不反写，恢复不混入候选。安装Detail为原Install.RevisionID/ConfigReplaced对应revision_id/config_replaced，仅正RebuiltStatus.PID带rebuilt_pid；failed的Error取原application分支（现有Join第一项）。F05实际调用才在这两阶段之后追加候选reconcile-limits：仅同次PolicyCommit.Enforcement.RevisionID非空才生成，原Report.Complete才succeeded；实际F05失败为failed，Error只取原application分支（现有顶层Join第一项），原F05全部cause保留。Detail原report revision_id/complete及Actions/Recorded的action_count/recorded_count，仅非空CoreBootID带core_boot_id。后续policy/source/record/恢复错不反写已完成候选限制结果，Recovery.F05不混候选。原Outcome/error/全部Join causes完整保持。阶段成功不等于整体成功或候选仍运行；其余必要阶段、真实consumer/完整逐阶段wire/ApplyBundle(path)、其他失败身份记录及Agent/IPC仍后继。 #1726在原三公共阶段后追加同次候选apply-policy：仅PolicyCommit.Policy.Applied=true或该层FailurePhase=policy才生成；Applied为succeeded，真实提交失败为failed，Error精确为原application分支/顶层Join第一项，保N08-F04/PM10/SQLite包装和全部cause。Detail仅原manifest revision_id/applied。检查/安装/F05前错无该阶段，后续source/record/恢复错不反写，恢复不混候选；策略保存不等于整体成功或候选最终仍运行。 #1731追加bundle.StageRestore：仅同次Outcome.Recovery非nil生成，原Recovery.Restored为真则succeeded/Error空，否则failed，Error精确为原FailureOutcome顶层Join第二项recoveryErr.Error()，保全部包装/cause。Detail仅原Recovery.RevisionID/restored；FailurePhase非空才加failure_phase，input/source失败的空ID保持。成功恢复后的restored-record写错不反写恢复成功，FailureRecorded=nil不抹恢复事实，原整体failed/restored/旧运行ID和全部cause保持。 #1736公开原记录尝试：RunningRecord.Recorded非nil或原FailurePhase=record才在候选apply-policy后/restore前生成候选StageRecord；Outcome.RuntimeState=unchanged/restored时在restore后（若存在）生成原失败结果Upsert的另一个StageRecord。按真实尝试顺序可有两个同名record。各指针非nil才succeeded/Error空，否则failed；候选Error取原application/顶层Join第一项，失败writer取顶层Join第二项完整cause。Detail恰四字段revision_id/running_revision_id/runtime_state/recorded；候选前两ID均为原manifest.RevisionID、state=applied，失败结果running ID/state沿原Outcome，recorded为原对应指针非nil的bool。Detail描述该次尝试写入，不证明最终运行；记录成功仅证持久事实。 #1741在原候选之前公开同次validate：matched.FailurePhase=target为failed，input/policy/evaluate/install或retained Manifest.RevisionID非空为succeeded；read/外层未调用不造阶段。Detail恰原retained revision_id，可空，早期公共请求字段仍空。校验Error保原application完整Error，Outcome/error/所有causes及原阶段相对顺序保持。 #1746 read失败满足原成功收据/当前confirmed/同boot门槛时，unchanged/旧ID，空requested revision，写成功才FailureRecorded非nil。原公共Apply直接消费且签名/wrapper不改：请求NodeID/RevisionID/CoreType仍空，整体failed，仅有一次真实StageRecord；Detail恰revision_id空、running_revision_id旧、runtime_state=unchanged、recorded真/假。成功仅证该次持久化；未执行validate/check/apply/reconcile/policy/restore不造阶段。 #1751 target校验失败在原成功收据/当前confirmed/同boot门槛成立时同样unchanged/旧ID，retained manifest及公共NodeID/RevisionID/CoreType/requested均空，一次原Upsert成功才FailureRecorded非nil。validate failed先保原application完整Error（顶层Join第一项），随后唯一实际失败writer的record沿原四字段与第二写入cause，整体仍failed；不造未执行的check/apply/reconcile/policy/restore阶段。 #1756收到策略拒绝满足同门槛时unchanged/旧ID，一次原Upsert成功才FailureRecorded非nil。retained manifest及公共NodeID/RevisionID/CoreType/requested均空，原公共validate succeeded/Error空/Detail revision_id空，随后唯一真实record沿原四字段及writer第二cause；整体failed并原样保Outcome/error，不造check/apply/reconcile/policy/restore。 #1761 evaluate失败同门槛成立时unchanged/旧ID，空requested一次原Upsert成功才FailureRecorded非nil；零manifest/install/plan和公共请求保持。validate succeeded/空Error/空revision Detail后仅真实四字段record，整体failed；拒写保原RunningRecord/已观察身份/指针nil和两完整cause，record Error只取第二writer分支。 #1765：原门槛全成立才unchanged/旧ID，空requested一次原Upsert成功才FailureRecorded非nil；零manifest/install/plan和公共NodeID/RevisionID/CoreType仍空。validate succeeded/Error空/空revision Detail后仅一次真实四字段record，整体failed。拒写仍保原RunningRecord、已观察身份、nil指针与两完整cause，record Error只取第二writer分支。 #1770：实际checker未启动且原全部门槛成立则unchanged/旧ID，原失败Upsert成功才FailureRecorded非nil，本次requested取retained manifest；原public validate succeeded→check-config failed→实际record，overall failed。缺证unknown空ID。 |
| Caller / actor | N02-F09;N07-F04 |
| Calls | N08-F01;N08-F02;N08-F03;N08-F05;N07-F04;N08-F04;N06-F01;N06-F05;N08-F07;N08-F08;N03-F07;N04-F05;N04-F10 |
| State / side effect | #1679新入口调用InstallMatchedBundleWithRunningRecord一次；其同次Install/F05/匹配策略/原wire/Running.Upsert成功后直接沿Recorded返回，不重复成功gate或观察。原错时保原阶段/事实/cause，仅同次Matched.Install.Check.TestResult.Started且ExitCode=0后调用RestoreConfirmedConfig一次；旧running仍选旧源，恢复输入沿同次依赖，NodeID取已校验manifest，PolicyReader取当前持久完整策略。恢复Install/F05无错才restored，仍保原应用错；恢复错保两因/部分事实；#1693在该错误分支直接调用xray.NewRuntimeStatusProvider().GetRuntimeStatus(ctx)一次，读取固定xray.service的真实MainPID及必要/proc事实。零MainPID即时unavailable，正PID或读取错仍unknown；不推断旧revision，不覆盖旧确认行，保留后继恢复选源。前链正常提交的新策略保留，恢复不额外写/回退策略，counter/raw保持，无新DB/事务/锁/cache/retry。实际新调用为本Function内部FailureOutcome→RunningRecord及N08-F06→N07-F04 Restore；既有反向N07-F04→N08-F06仅ReadCurrentBundle helper，不互递归完整Apply。N08-F06→N08-F07→N03-F08现同时映射同次成功记录和#1686恢复成功后的必要失败记录职责；未新增独立RecordDeployment函数/Function边。#1686仅在Restore/Install/F05无错后，以本次manifest请求ID和恢复旧ID/Core元数据一次Running.Upsert保存restored/failed；成功才FailureRecorded非nil，仍保原应用错。失败写错保已发生restored/旧ID/Recovery与原应用和phase=restored-record两cause，FailureRecorded=nil。#1701在check.Started且ExitCode非零的拒绝分支，Previous必须为连续同一独占窗口内此前真实生产成功收据，无其间Core/config mutation。配对applied/succeeded record、同次manifest/Install/F05完成及非空CoreBootID、当前Node/Core/API；一次Running.Get仍有同confirmed revision/Core/path且无未核实Source，再一次真实GetXrayBootID核同PID:starttime。确认后一次既有Upsert保存本次requested/旧running/unchanged/failed，成功才FailureRecorded非nil；缺证或boot变化unknown且零失败写入。除#1746 read、#1751 target、#1756收到policy拒绝、#1761 evaluate失败与#1765内层input拒绝准入外，尚未实际检查前错/恢复错仍零失败写入，旧来源不先覆盖。本入口尚无Agent/IPC/完整Apply caller，不引入持久收据/cache/锁/schema。 #1706同Function的ApplyMatchedBundle仅调用原FailureOutcome一次，不新增读Bundle/状态观察、DB写入或恢复；unknown/unavailable原观察不覆盖旧confirmed行，保留ReadCurrentBundle恢复选源。原成功/失败实现与所有provider保持，无新调用边、schema、状态来源或缓存。 #1711仅在原FailureOutcome返回后消费同次Matched.Install.Check并投影一个共享check-config StageResult；CheckCandidateConfig实际调用才赋非空RevisionID，检查进程未启动时零ExitCode无成功含义。原单次执行、metadata/运行ID与整体状态、Outcome/error/Join causes及所有前链provider保持，不新增观察、写入、恢复、状态owner或调用边。 #1716同一入口在本次检查通过后追加apply-config；以原Matched.FailurePhase区分安装成功/失败，原Stop/单文件置入/Start及F05/策略/来源/记录/恢复执行不变。不从外层error反推安装结果，不将恢复事实混入候选，无新增checker/读取/观察/DB写入/恢复、provider或调用边。 #1721只在原一次FailureOutcome返回后投影候选F05 ApplyReport；其RevisionID由实际F05入函数设置，Complete为该次限制确认，不以零值/PID/持久行造阶段。恢复和后续writer不反写前阶段，不追加检查/观察/DB写入/恢复，不新增provider/状态来源/调用边。 #1726在原三公共阶段后追加同次候选apply-policy：仅PolicyCommit.Policy.Applied=true或该层FailurePhase=policy才生成；Applied为succeeded，真实提交失败为failed，Error精确为原application分支/顶层Join第一项，保N08-F04/PM10/SQLite包装和全部cause。Detail仅原manifest revision_id/applied。检查/安装/F05前错无该阶段，后续source/record/恢复错不反写，恢复不混候选；策略保存不等于整体成功或候选最终仍运行。 原一次FailureOutcome及三个已交阶段、所有provider/恢复/metadata/整体Status/运行ID、完整七字段策略/准确CycleUsage/累计raw/F05保持；不新增执行、状态来源、wrapper、owner或调用边。Previous仍仅原样生产成功收据/连续独占无mutation/同boot；unknown/unavailable不补旧ID、不覆盖confirmed选源，早期无manifest请求字段空保持。 仅原一次FailureOutcome返回后追加20行事实投影；无新增恢复/读源/检查/观察/DB写入/provider/owner/调用边/状态来源。候选四阶段和原Outcome/error/所有cause保持，恢复不混候选；unknown/unavailable空ID且不覆盖confirmed恢复选源，当前完整policy/准确CycleUsage/累计raw/F05不变。 #1736仅插入41行StageRecord投影，候选记录在restore前，真实unchanged/restored失败结果记录在其后；触发/四字段/顺序沿原记录点，允许同次两个record。候选尝试manifest ID/applied与失败结果原Outcome ID/state均非新增观察；拒写不改变最终RuntimeState/RunningRevisionID/整体Status或之前阶段。原一次FailureOutcome/恢复、writer次数/所有provider、Previous连续独占无mutation同boot、unknown/unavailable空ID及confirmed恢复选源、完整policy/准确CycleUsage/累计raw/F05保持。 #1741只在既有ApplyMatchedBundle增加validate投影，以原matched phase/retained manifest区分target拒绝、通过后失败及未调用；不新增状态来源/读写/观察/恢复，不反写四候选/restore/record。早期未保manifest仍空请求身份，unknown/unavailable不覆盖confirmed恢复源。 #1746仅将Matched.FailurePhase=read纳入同一unchanged准入；Previous仍为此前err=nil生产成功RunningRecord原样收据，caller从成功至本次read失败连续持同一独占窗口，无Core/config mutation且同库。read未取得manifest，仅免本次空manifest NodeID/CoreType比较，原成功record/SourceRetained/Policy.Applied/manifest/Install/F05完成与非空boot、实际当前Core/API全部gate及非read/target/收到policy拒绝/evaluate失败/内层input拒绝的原checker比较保持。一次Running.Get配对confirmed旧revision/Core/path/空Source，一次production GetXrayBootID配对同PID:starttime后，复用一次Upsert保存空RequestedRevisionID/旧running/原Core元数据/unchanged/failed。缺证、绑定不符或boot变化仍unknown/空ID/零失败写入；Get/boot错保原read与unchanged-observe两cause。writer错保已观察unchanged/旧ID、FailureRecorded=nil及原read/unchanged-record两cause。unknown/unavailable不覆盖confirmed恢复源，完整policy/CycleUsage/lifetime/raw/F05与其他成功/恢复/不可用分支保持，无新依赖/状态来源/调用边。 #1751仅将target纳入原unchanged准入；它和read、#1756收到policy拒绝、#1761 evaluate失败及#1765内层input拒绝尚无retained manifest，只免本次空manifest NodeID/CoreType比较，其余成功record/SourceRetained/Policy.Applied/manifest/Install/F05/非空boot及当前Core/API gates保持。一次Running.Get和production GetXrayBootID确认同旧revision/Core/path/空Source及PID:starttime后，仅复用一次原Upsert保存空requested/旧running/原Core元数据/unchanged/failed。缺证或绑定/boot不符仍unknown空ID零写；观察错误Join原target与unchanged-observe，writer错误保unchanged/旧ID、FailureRecorded=nil及原target第一/unchanged-record第二完整cause。原read、检查拒绝、成功/恢复/不可用及完整policy/CycleUsage/lifetime/raw/F05、confirmed恢复选源不变。 #1756只增加收到TrafficPolicyDocument strict decode/ValidateFull拒绝的Matched.FailurePhase=policy准入及空manifest NodeID/CoreType比较豁免；已通过target但未调用checker或改变配置，安装后的PolicyCommit.FailurePhase=policy及原恢复链保持。Previous仍是此前err=nil生产成功RunningRecord原样收据，从成功到本次失败由caller连续持同一独占窗口、无Core/config mutation且同库；原applied/succeeded record、SourceRetained、Policy.Applied、完整manifest/Install/F05及非空boot、当前Core/API全部gate保持。一次Running.Get配对confirmed旧revision/Core/path/空Source，一次production GetXrayBootID配对同PID:starttime后，复用一次原Upsert保存空requested/旧running/原Core元数据/unchanged/failed。缺证、绑定或boot不符仍unknown空ID零失败写；Get/boot错保原policy与unchanged-observe两cause。writer错保unchanged/旧ID、FailureRecorded=nil及原policy第一/unchanged-record第二完整cause，unknown/unavailable不覆盖confirmed恢复选源。原checker比较及所有成功/恢复/不可用、完整policy/CycleUsage/lifetime/raw/F05保持，无新依赖/状态来源/调用边。 #1761仅将检查前Matched.FailurePhase=evaluate加入原unchanged准入及零manifest比较例外：已过target/输入/strict decode/ValidateFull，F01按收到策略值reader、原样nodeID、准确CounterRepo.CycleUsage和Now只读评估失败，未checker/Core/F05。所有原成功收据/SourceRetained/Policy.Applied/完整manifest-Install-F05/非空boot/当前Core-API gate保持；一次Running.Get核同库confirmed revision/Core/path/空Source，一次production GetXrayBootID核同boot，成立才一次原空requested/旧running/Core元数据/unchanged-failed Upsert。缺证/绑定/boot不符unknown空ID零写；观察错保原evaluate与unchanged-observe两cause；拒写保已观察身份、原RunningRecord与nil指针，原evaluate第一/unchanged-record第二完整cause。原checker比较、恢复/成功/不可用、完整策略/计数/raw/F05和confirmed选源保持，无新provider/状态来源/调用边。 #1765：内层input通过target后尚未checker/Core/config mutation；仅免本次零manifest NodeID/CoreType比较，全部原成功Recorded/SourceRetained/Policy.Applied/manifest/Install/F05/非空boot/当前Core-API gate保持。一次Running.Get配对同库confirmed旧revision/Core/path/空Source，一次production GetXrayBootID核同PID:starttime，成立才一次原空requested/旧running/unchanged-failed Upsert。缺证/绑定/boot不符unknown空ID零失败写，不借旧行补ID或覆盖confirmed恢复源；完整七字段policy/CycleUsage/lifetime/raw/F05、一次原执行/必要一次恢复及所有cause保持，无新provider/cache/锁/状态来源/调用边。 #1770：原unchanged准入仅增加Check.RevisionID非空且TestResult.Started=false；零ExitCode不是成功。retained manifest仍比较本次Node/Core，不扩五类零manifest例外。配对后一次原Get/boot观察和Upsert，requested取本次manifest、running取已确认旧ID；缺证unknown空ID零失败写。原成功/恢复及全部cause、provider和调用边保持。 |
| Result / debug | 保留RunningRecord.FailurePhase与嵌套安装/F05/策略/来源/record事实。实际检查拒绝可由#1701成功收据/当前持久行/同boot配对给unchanged/旧ID，Get/boot错以phase=unchanged-observe与原拒绝errors.Join保两cause；writer错以phase=unchanged-record保两cause、已观察身份及FailureRecorded=nil。拒绝仍保原TestResult/RunningRecord.FailurePhase、Recovery=nil；缺证或boot变化仍unknown，尚未检查前错保原cause；恢复错保原应用/恢复两cause及部分事实，零MainPID观察给unavailable/空ID，正PID仍unknown/空ID。读取错以phase=observe包装并errors.Join保第三cause，仍unknown且FailureRecorded=nil。真实恢复成功仍restored/旧ID，记录写错保restored-record两cause及恢复事实。unknown不等于完成失败分类；错误不输出认证/完整配置/策略payload。 #1706直接返回原error与Outcome，不重包或吞cause；失败记录写错仍投影真实观察ID/state及failed，不因FailureRecorded=nil抹去身份。 #1711未调用checker时不造check-config；无任何实际阶段才Stages=nil，不造成功/跳过；实际调用失败沿原error unwrap链取本次typed TestConfigError，不用writer/恢复/Join总错误替代，stdout/stderr保留原TestResult。Started且exit0才检查成功，后续Start/恢复/writer错误不反写该事实；Detail不含完整配置/认证/策略。早期请求字段不借旧行/Previous猜填。 #1716未检查或检查失败不生成apply-config；安装failed的Error只取原application分支（现有Join第一项），不替换原返回error/全部cause。后错不反写前阶段；config_replaced和正rebuilt_pid仅同次安装事实/快照，不能推出候选仍运行或恢复身份，Detail无完整配置/认证/策略。 #1721 reconcile-limits failed Error保本次application原包装与F05全部cause，恢复/观察/writer错误仍在原返回error而不替代阶段Error；Summary只公开原revision、complete、action_count、recorded_count及非空boot，不输出认证/完整配置/策略payload。Complete只表示这次F05，阶段成功不证明候选最终仍运行或整体成功。 #1726在原三公共阶段后追加同次候选apply-policy：仅PolicyCommit.Policy.Applied=true或该层FailurePhase=policy才生成；Applied为succeeded，真实提交失败为failed，Error精确为原application分支/顶层Join第一项，保N08-F04/PM10/SQLite包装和全部cause。Detail仅原manifest revision_id/applied。检查/安装/F05前错无该阶段，后续source/record/恢复错不反写，恢复不混候选；策略保存不等于整体成功或候选最终仍运行。 failed restore Error精确只取原Join第二项而非application/observe/总Join；完整原Cause/部分Install/F05事实仍留Outcome。Detail不输出配置/认证/policy，不猜填旧ID。后续失败记录拒写保restore succeeded及原返回error全部cause。 #1736候选record拒写精确保原application/顶层Join第一项完整Error，失败结果record拒写精确保第二项unchanged-record/restored-record包装及SQLite cause；不字符串解析、递归剥包装或用总Join替代。原error/Outcome全部cause原样返回，双拒写保两个failed record和中间restore succeeded；无新增writer/观察/状态来源。 #1741只输出原retained revision_id（可空），target失败沿原application完整Error，不解析错误或读取Context/Previous/旧行补身份；校验成功只证目标校验事实，整体状态仍仅原err=nil成功。 #1746 read仍保原PathError/decode等包装和全部cause；Get/boot错以unchanged-observe合并原read，writer错以unchanged-record合并原read，record Error精确第二项完整Error，未知不补旧ID。请求三字段/manifest/requested均空；只有已证unchanged且实际writer尝试才公开四字段record，公共汇总不新增读取或阶段投影。 #1751 target错误保原DomainError/sentinel及完整cause；观察/记录错误仍留原Outcome/error，validate Error仅第一原application分支，失败record Error仅第二unchanged-record完整包装与SQLite cause。请求三字段/manifest/requested空，不借错误Context/Previous/旧行补身份；无Core/config mutation，不造未执行阶段。 #1756收到策略strict decode/ValidateFull的原application完整cause保持；真实quota类型错误以json.UnmarshalTypeError可达，观察错Join unchanged-observe，写错Join unchanged-record完整DomainError/SQLite，errors.As/Is可达。validate Error保持空，真实record Error仅第二writer分支；空manifest/请求字段不回填，阶段成功不证整体成功。 #1761原evaluate/F01/CounterRepo DomainError及closed-DB cause完整保留；writer错的unchanged-record/DomainError/SQLite为第二完整分支，errors.As/Is可达。validate Error空，record Error仅第二writer分支；阶段成功不证整体成功或候选仍运行。 #1765：原input完整包装/cause保持；Get/boot错保原input和unchanged-observe两cause；writer错保input第一及unchanged-record/DomainError/SQLite第二完整cause，公共validate Error空、record Error仅第二完整分支。阶段成功不证整体成功或候选正在运行。 #1770：保真实未启动的TestConfigError/PathError/permission cause；公共check-config failed、started=false、无exit_code。原unchanged-observe/unchanged-record完整cause与拒写后的已观察身份保持，不造apply-config或restore。 |
| Minimal verification | #1741/#1744 Worker4eff9d886b959f960fd80a89091879477478bc73→PM fixed9a3de16c74be28b35d94b6d8a6ac2b962e15a755，tree均4eaa8b83b5db92177ebb6d3891633e151f76f8a9；三blob00be6213be058c100bb5ccf48261bd198475d537/539cb1f650bfa50bc9094e3fad1ef21a90fa51fa/83477dd4ed617bd70bd87a12da89b3da24d5d2c8保持。PM亲自Go1.27.1/官方Xray26.7.28 ProductionSummary1PASS/0FAIL/0SKIP9.646s；13行validate+check append外原生产逐字保持。三路径/10380-byte冻结前缀/gofmt/diff/引用PASS。实际target拒绝failed/完整cause/空ID，target通过后Now零input失败但validate succeeded/空ID，外层Running=nil与无Previous的read无阶段；前段零checker/StopStart/写入/恢复，confirmed旧wire/七字段policy/CycleUsage8/lifetime/raw/F05保持。原双writer/record→restore→record/第一第二完整cause、7+7不同boot/total_changes15/UPDATE3/StopStart11保持。实际caller仍仅测试，seeded CompiledNode/受控Start不称完整compiler/systemd/Agent，其他必要阶段/consumer/完整Apply及失败身份记录后继。fixed→final9f9741b4d5979c74c3b3cf5c54ed4d270a009e28仅README，final/merge bdc13521d82957cda017f502f049de9ab46ed7f2各自tree3dc228213978d79f6acb057e4ce6b51d2dc10c2a、三blob跨四版相同；Supervisor未复跑终验。 final9f9741b4d5979c74c3b3cf5c54ed4d270a009e28仅README，final/mergebdc13521d82957cda017f502f049de9ab46ed7f2各自tree3dc228213978d79f6acb057e4ce6b51d2dc10c2a；三product/task blob保持，README92230441c26ec5af33e8aed853a69bcf58a04532。Worker delivery472 accepted/自然completed error=null/final后精确归档，clean detached树正常回收，PM原native树clean detached最新origin/main保留。 #1746/#1749 Worker3a3123feac9aa2a790313c84f253111bafbbb32e与PM fixed61a55266ffdc49cc91bc03a27820ab322468d71e各自tree56f61a274a7e08526641123cb7f9853f9ebb46f4；final434f2f45f2ddec7123a849516dff13d30204ae25/mergefd1784c2f38d4166dcc3719bb92c14e4bf55e767各自tree483c7401333006df1249dc98c7904c4b27fce410，fixed到final仅README。PM亲自Go1.27.1/官方Xray26.7.28原ProductionSummary1PASS/0FAIL/0SKIP9.618s：真实持久revision/Bundle→NodeDB/完整七字段policy/CycleUsage8/lifetime/raw/F01/Core/F05；read无Previous/API错配unknown且零观察零写，同原成功收据/confirmed/同bootmissingfile为unchanged/旧ID/空requested、一次真实Upsert及唯一四字段record。复用SQLite拒写保原read第一cause、unchanged-record第二完整cause及原RunningRecord；早期请求字段/manifest空，无validate/check/恢复。仅多一次成功UPDATE，计数trigger使total_changes增量2；原8/16/15及Stop/Start11、4+4/7+7不同boot/策略/旧wire/恢复选源保持。原生产逆向还原两条件后逐字保持，public Apply不变；受控Start/seeded CompiledNode仍非完整systemd/Agent/compiler，真实公共caller仍仅测试。 #1751/#1754：PM fixed3b673c892b154de1b0aa74137688e5f215cce6f8独立Go1.27.1/官方Xray26.7.28 ProductionSummary1PASS/0FAIL/0SKIP9.661s。真实producer链证明target无Previous/API错配unknown零观察零写，同成功收据/confirmed/同boot时空请求unchanged一次原Upsert（total_changes增量2含计数trigger）；SQLite拒写零提交并保完整target第一/unchanged-record第二cause，validate/record分别精确投影。原完整policy/CycleUsage8/lifetime/raw/F05、4+4/7+7不同boot、恢复双record及total_changes8/16/15、StopStart11保持，仅成功running写数加一。唯一任务docs/pm/PM08/workers/n08-f06-target-failure-1751.md及PM独立终包记录验收；seeded CompiledNode/受控Start不称完整compiler/systemd/Agent，真实caller仍仅测试。 #1756/#1759：PM fixed6923d4b6f04a737740d273156b80488d3a6bb8aa独立Go1.27.1/官方Xray26.7.28 ProductionSummary1PASS/0FAIL/0SKIP9.677s。真实持久revision/Bundle→NodeDB/完整policy/CycleUsage8/lifetime/raw/F01/Core/F05链，仅将收到quota类型改为字符串，缺Previous/API错配unknown空请求零观察零写；同原成功收据/confirmed/同boot时unchanged空请求一次原Upsert，validate succeeded→record且整体failed。真实SQLite拒写零提交并保policy type cause第一/unchanged-record DomainError及SQLite第二完整cause、原RunningRecord/已确认身份/指针nil；record只取writer。一个新增成功UPDATE含计数trigger使total_changes增量2，原4+4/7+7不同boot、8/16/15、StopStart11和双record中间restore、完整策略/计数/raw/F05/有效文件/旧wire/恢复选源保持。唯一任务docs/pm/PM08/workers/n08-f06-policy-failure-1756.md及PR独立验收可核；actual caller仍仅测试，seeded CompiledNode/受控Start不称完整compiler/systemd/Agent。 #1761/#1764 PM在clean fixed1b262840/tree9b7a8d32独立官方Xray/生产NodeDB ProductionSummary1PASS/0FAIL/0SKIP，package9.690s。真实Controller revision/Bundle/完整policy/原成功RunningRecord；同库另开生产CounterRepo关闭前核原counter，只关其句柄制造合法候选F01读错。无Previous/API错配unknown空ID零观察零写；同原收据/confirmed/同boot一次观察与原UPDATE（count trigger total_changes+2）；真实SQLite拒写零提交保两完整cause/原RunningRecord/观察身份/指针nil，validate与record如实投影。原全policy/CycleUsage8/lifetime/raw/F05/文件/旧wire/选源及恢复双record、4+4/7+7、total_changes8/16/15、StopStart11保持；后续成功写数仅加1。完整任务docs/pm/PM08/workers/n08-f06-evaluate-failure-1761.md，独立验收https://github.com/wcyws/xui/pull/1764#issuecomment-5927274959；seeded CompiledNode/受控Start不称完整compiler/systemd/Agent。 #1765最小真实ProductionSummary：现有生产Controller revision/Bundle、NodeDB/完整policy/CycleUsage8/原成功RunningRecord，合法next Bundle仅Now零；无Previous/API错配unknown空ID零观察零写；同原收据/confirmed/同boot一次show和原UPDATE，计数trigger total_changes+2；原SQLite拒写零提交保两完整cause/原结果/身份/nil指针。原4+4/7+7不同boot、8/16/15、StopStart11、恢复双record、七字段策略/周期累计raw/F05/旧wire选源保持，后续成功UPDATE累计仅加1。CompiledNode seeded、Start受控，非完整compiler/systemd/Agent。 PM独立clean fixed2ee3473c5bd151602228f0abdf1977c1b5c8e08c/tree892cc367a8a11cba1947184015b40009c6bf2015，ProductionSummary 1PASS/0FAIL/0SKIP/exit0，package9.668s；日志SHA256 6a7eaec7ebdab70716e07a782b14e903ae91bf05c56084067073246dde5bb5a6；验收 https://github.com/wcyws/xui/pull/1768#issuecomment-5929532154 。 #1770：PM clean fixed ec1f00e26bf18f1c3bb96073185bdbed2f9ddf4d/tree5c7f5ce9独立ProductionSummary，exit0、1PASS/0FAIL/0SKIP、9.811s，前后HEAD/tree/clean同。私有官方Xray仅去exec位：缺Previous unknown零观察写；同成功收据/boot unchanged旧ID、本次requested、一次show/原UPDATE(total_changes+2)，validate/check/真实record且overall failed；运行boot、完整策略/计数/raw/F05/配置/旧源保持。日志及限制见PR1772验收评论5949528660；seeded CompiledNode/受控Start，非完整compiler/systemd/Agent。 |


来源子片完整API、文件生命周期与验收见 [PM08 #1594](../pm/PM08/workers/n08-f06-current-bundle-source.md)；同次匹配策略到有效安装组合见 [PM08 #1637](../pm/PM08/workers/n08-f06-matched-bundle-install-1637.md)，安装结果到F05生产消费见 [PM08 #1644](../pm/PM08/workers/n08-f06-bundle-enforcement-1644.md)，同次匹配策略提交见 [PM08 #1651](../pm/PM08/workers/n08-f06-policy-commit-1651.md)与[固定验收](https://github.com/wcyws/xui/pull/1656#issuecomment-5875762297)；同次原始来源保留见[PM08 #1658](../pm/PM08/workers/n08-f06-source-retention-1658.md)及[固定验收](https://github.com/wcyws/xui/pull/1663#issuecomment-5876149236)。同次成功运行记录见[PM08 #1665](../pm/PM08/workers/n08-f07-running-record-1665.md)与[固定验收](https://github.com/wcyws/xui/pull/1670#issuecomment-5876574268)。原完整ApplyBundle输入输出仍为后继目标；[#1679内部失败选择](../pm/PM08/workers/n08-f06-failure-outcome-1679.md)已在同次成功链错误后真实调用恢复primitive，完整其他失败身份及其持久记录仍后继。

真实恢复后的失败记录接口与证据见 [PM08 #1686](../pm/PM08/workers/n08-f06-restored-failure-record-1686.md)；既有成功记录见 [PM08 #1665](../pm/PM08/workers/n08-f07-running-record-1665.md)。检查拒绝后的真实unchanged/failed已由[#1701](../pm/PM08/workers/n08-f06-confirmed-unchanged-1701.md)交付；其他失败分类/记录与完整公开Apply仍后继。


恢复失败后真实受管服务观察的接口与证据见 [PM08 #1693](../pm/PM08/workers/n08-f06-unavailable-observation-1693.md)；不保存unavailable单例；#1701已交同成功收据/同boot检查拒绝的unchanged，其他失败身份与分支仍后继。

[#1706外层直接消费](../pm/PM08/workers/n08-f06-apply-result-1706.md)已交ApplyMatchedBundle公共汇总与原Outcome/error；[#1711检查阶段](../pm/PM08/workers/n08-f06-check-stage-1711.md)、[#1716安装阶段](../pm/PM08/workers/n08-f06-apply-config-stage-1716.md)、[#1721限制阶段](../pm/PM08/workers/n08-f06-reconcile-limits-stage-1721.md)及[#1726策略阶段](../pm/PM08/workers/n08-f06-apply-policy-stage-1726.md)现公开同次四个候选阶段。未实际调用不造事实，早期无manifest字段空保持；后续失败/恢复不反写前阶段、不混候选，阶段成功不证明候选最终仍运行或整体成功。其余必要阶段、真实consumer/完整逐阶段wire/ApplyBundle、其他失败身份记录及Agent/IPC/周期仍后继。

[#1731恢复阶段](../pm/PM08/workers/n08-f06-restore-stage-1731.md)已交：四候选阶段之后仅原Recovery非nil追加真实restore，Restored决定成功/失败，失败精确原Join第二恢复cause；后续记录拒写不反写已完成恢复。其余必要阶段、真实consumer/完整ApplyBundle、其他失败身份及Agent/IPC/周期仍后继。


[#1736记录阶段](../pm/PM08/workers/n08-f06-record-stage-1736.md)/[PM独立固定验收](https://github.com/wcyws/xui/pull/1739#issuecomment-5923529386)已交：按实际顺序公开候选及unchanged/restored记录尝试，允许两个record；指针决定该次持久成功，拒写保各自完整cause，恢复事实不反写。其余必要阶段/真实consumer/完整RecordDeployment及ApplyBundle、其他失败身份/Agent/IPC/周期仍后继。

[#1741目标校验阶段](../pm/PM08/workers/n08-f06-validate-stage-1741.md)已交：同次真实validate位于候选阶段前，target拒绝failed，校验后input/policy/evaluate/install或retained manifest表明通过；read/外层未调用不造阶段。Detail只取retained revision_id，可空；无checker不造check-config，有真实validate时可单独存在，无任何阶段才nil。原执行/恢复/记录与全部cause保持；其余必要阶段/真实consumer/完整Apply及失败身份/Agent/IPC仍后继。

[#1746读取失败后的unchanged](../pm/PM08/workers/n08-f06-read-failure-1746.md)/[PM独立验收](https://github.com/wcyws/xui/pull/1749#issuecomment-5924471187)已交；仅read且原成功收据/confirmed/同boot成立时沿原一次失败writer保存空requested/旧running，原公共入口直接消费唯一record。其他早期失败身份/真实consumer/完整Apply与Agent/IPC仍后继。

[#1751目标校验失败后的unchanged](../pm/PM08/workers/n08-f06-target-failure-1751.md)/[PM独立固定验收](https://github.com/wcyws/xui/pull/1754#issuecomment-5924984768)已交：仅target在原成功收据/连续独占无mutation/当前confirmed/同boot成立时，空请求身份一次原失败writer；validate和record分别保原application与写入cause。其他早期失败、真实consumer与完整Apply/AgentIPC仍后继。

[#1756收到策略拒绝后的unchanged](../pm/PM08/workers/n08-f06-policy-failure-1756.md)/[PM独立验收](https://github.com/wcyws/xui/pull/1759#issuecomment-5925432850)已交：仅Matched policy拒绝沿原成功收据/连续独占无mutation/同库/confirmed/Core/API/同boot门槛，空请求一次原失败Upsert；validate succeeded且Error空、record只证真实writer及第二cause、整体failed。安装后PolicyCommit policy失败仍沿原恢复链，实际caller仍仅测试，其他必要缺口/完整Apply及AgentIPC后继。

[#1761限制评估失败后的unchanged](../pm/PM08/workers/n08-f06-evaluate-failure-1761.md)/[PM独立固定验收](https://github.com/wcyws/xui/pull/1764#issuecomment-5927274959)：合法候选F01/准确node counter只读评估失败尚未checker或Core变更；原成功Previous/连续独占无mutation/同库confirmed/Core/API/同boot成立才沿同一次原writer保存空requested、旧running、unchanged/failed。原evaluate与拒写第二cause完整保持，validate succeeded/真实record、整体failed；不新增provider/writer/调用边，实际public caller仍仅测试。

[#1770候选检查器未启动](https://github.com/wcyws/xui/pull/1772)已通过[PM独立固定验收](https://github.com/wcyws/xui/pull/1772#issuecomment-5949528660)；全局文档先合，产品合并与生命周期以该PR及Issue最终状态为准。原caller窗口/成功收据门槛不变，实际生产接入仍未闭合。


## N08-F07 — `RecordDeployment(result)`

| Field | Current contract |
|---|---|
| Owner | PM08 / Node Core Runtime & Deployment Apply |
| Kind / points | service / 8 |
| Responsibility | 完整RecordDeployment服务仍后继；同次真实成功applied、恢复成功restored/failed以及#1701实际检查拒绝且真实成功收据/同boot确认后的unchanged/failed必要子片已交。其他失败记录和公开结果不冒称完成。 #1746同一次Upsert现覆盖read失败且真实成功收据/confirmed/同boot确认的unchanged/failed，requested为空；未新增独立writer。 #1751同一原Upsert也覆盖target校验失败且原成功收据/confirmed/同boot成立的unchanged/failed，requested仍空，不新增独立writer或完整RecordDeployment。 #1756同一原Upsert也覆盖收到策略拒绝且原成功收据/confirmed/Core/API/同boot成立的unchanged/failed，requested仍空；安装后策略提交失败的恢复及其他writer保持，不新增独立RecordDeployment或调用边。 #1761同一原Upsert再覆盖检查前evaluate失败在原成功收据/confirmed/Core/API/同boot下的unchanged/failed空请求；无新writer，不声称完整RecordDeployment。 #1765：只将检查前内层input准入及零manifest比较例外加入原两条件；原FailureOutcome观察/失败Upsert和ApplyMatchedBundle直接消费。外层input、所有provider及公共wrapper保持，actual Apply caller仍仅测试；不称完整Apply/AgentIPC。 #1770同一原writer消费checker未启动且已确认unchanged的失败结果；无新独立RecordDeployment或调用边。 |
| Input | 完整RecordDeployment仍取本次/实际标识及应用/恢复结果。成功子片在InstallMatchedBundleWithRunningRecord内部消费同次SourceRetention无错返回的manifest、实际Install.Core及caller-owned同库RunningConfigRepo，不接受手造成功结果绕过生产前链。 #1686失败子片只从现有FailureOutcome同次已校验manifest与真实Restore结果构造本次请求ID、旧运行ID/Core元数据，不接受手造恢复成功输入绕过实际Install/F05。 #1701同一FailureOutcome从可选原样Previous成功链收据、当前confirmed行与production同boot确认unchanged后构造本次manifest请求ID/旧运行ID及原Core元数据；caller连续同一独占窗口且无其间Core/config mutation，不能用手造结果替代成功链。 #1746同一FailureOutcome的read失败满足原成功收据/confirmed/同boot门槛时，使用空requested revision与已观察旧running/原Core元数据；没有retained manifest，不从Previous/旧行补本次请求ID，caller窗口合同保持。 #1751同一FailureOutcome的target校验失败沿原成功收据/连续独占无Core或config mutation/同库/confirmed/同boot门槛，使用空manifest/requested与已观察旧running/原Core元数据，不从Previous或旧行补请求身份。 #1756同一FailureOutcome收到策略strict decode/ValidateFull拒绝也只沿原样成功Previous/连续独占无mutation/同库/confirmed/Core/API/同boot门槛，构造空requested/已确认旧running/原Core元数据；本次manifest及公共请求身份仍空。 #1761同一成功Previous及连续独占无Core/config mutation/同库窗口也适用于合法候选的F01限制评估失败；生产CounterRepo仍读准确node scope CycleUsage，不补本次空manifest/请求身份。 #1765：检查前仅内层Matched.FailurePhase=input拒绝可沿原Previous门槛；Previous仍为此前err=nil生产成功RunningRecord原样收据，从该成功到本次失败连续同一caller独占无Core/config mutation，同库confirmed/Core/API/boot；外层Running/SourceRetention/PolicyCommit/Enforcement输入拒绝不扩。 #1770：同一原成功Previous/连续独占无Core运行进程或配置mutation/同库窗口也适用于实际候选checker未启动；所有既有成功收据、confirmed/Node/Core/API/同boot门槛保持。 |
| Output | 完整DeploymentRecord后继。成功子片以MatchedBundleRunningRecordResult.Recorded返回已持久*RunningConfigState；失败记录子片以MatchedBundleFailureOutcomeResult.FailureRecorded返回已持久restored/failed或#1701已确认unchanged/failed状态，写成功前均为nil。失败记录写错不抹去已发生的restored/旧ID/Recovery或unchanged/旧ID，保原应用与对应restored-record/unchanged-record两cause；不生成完整NodeApplyResult。 #1706由N08-F06新ApplyMatchedBundle一次执行原链后，将这些原Recorded/FailureRecorded及其error随Outcome原样交直接Go caller；没有新增writer、失败持久化或完整RecordDeployment。 #1746 read失败满足原成功收据/当前confirmed/同boot门槛时，unchanged/旧ID，空requested revision，写成功才FailureRecorded非nil。原公共Apply直接消费且签名/wrapper不改：请求NodeID/RevisionID/CoreType仍空，整体failed，仅有一次真实StageRecord；Detail恰revision_id空、running_revision_id旧、runtime_state=unchanged、recorded真/假。成功仅证该次持久化；未执行validate/check/apply/reconcile/policy/restore不造阶段。 #1751 target满足同门槛时同一次原失败Upsert保存空requested/旧running/unchanged/failed，成功才FailureRecorded非nil；写错保unchanged/旧ID、指针nil及原target第一/unchanged-record第二完整cause。公共validate保第一原application，原四字段record只保该次持久事实与第二写入cause，整体failed。 #1756收到policy拒绝的同一次原Upsert成功才FailureRecorded非nil；writer错保unchanged/旧ID、原RunningRecord和指针nil、原policy第一/unchanged-record第二完整cause。公共validate succeeded/Error空，随后原四字段record仅证该次writer事实，record拒写Error只取第二分支，整体failed。 #1761 evaluate失败同门槛成立时unchanged/旧ID，空requested一次原Upsert成功才FailureRecorded非nil；零manifest/install/plan和公共请求保持。validate succeeded/空Error/空revision Detail后仅真实四字段record，整体failed；拒写保原RunningRecord/已观察身份/指针nil和两完整cause，record Error只取第二writer分支。 #1765：原门槛全成立才unchanged/旧ID，空requested一次原Upsert成功才FailureRecorded非nil；零manifest/install/plan和公共NodeID/RevisionID/CoreType仍空。validate succeeded/Error空/空revision Detail后仅一次真实四字段record，整体failed。拒写仍保原RunningRecord、已观察身份、nil指针与两完整cause，record Error只取第二writer分支。 #1770：实际checker未启动且原全部门槛成立后，一次原Upsert返回本次manifest requested/旧running/unchanged-failed；写错保身份、nil指针和两cause，缺证不写。 |
| Caller / actor | N08-F06 |
| Calls | N03-F08 |
| State / side effect | #1665同次Install→F05→策略→原wire无错后，取manifest revision/CoreType/CoreVersion和实际安装binary/config构造Requested=Running、空Source、applied/succeeded；一次调用现有N03-F08 Upsert，repo自行校验及事务保存，成功后才返回Recorded。nil repo在前链前拒绝，前错零写，记录错保前事实和旧持久行；Core可能已变化，不伪造恢复。既有N08-F06→N08-F07→N03-F08规划边保持；成功记录在同一新入口内完成，实际调用现有Running.Upsert，未新增独立RecordDeployment函数或调用边。#1686在现有N08-F06 FailureOutcome内，真实Restore/Install/F05无错后取manifest本次ID及恢复旧ID/Core元数据，一次调用同库Running.Upsert保存restored/failed，成功才FailureRecorded非nil，仍保原应用错。#1701真实候选检查拒绝且成功收据/当前running/Node/Core/API/production同boot配对后，一次既有Upsert保存本次requested/旧running/unchanged/failed及原Core元数据；缺证或boot变化零写，写错保已观察unchanged/旧ID、指针nil与两cause。除#1746 read、#1751 target、#1756收到policy拒绝、#1761 evaluate失败与#1765内层input拒绝准入外，尚未实际检查前错/恢复错零失败写入，恢复选源前不覆盖旧行；写错保原应用/phase=restored-record两cause及已发生恢复事实，指针nil。既有职责边覆盖此直接Upsert调用，不新增独立writer或Function边；其他失败记录、完整服务和最终Apply结果仍后继。 #1746仅将Matched.FailurePhase=read纳入同一unchanged准入；Previous仍为此前err=nil生产成功RunningRecord原样收据，caller从成功至本次read失败连续持同一独占窗口，无Core/config mutation且同库。read未取得manifest，仅免本次空manifest NodeID/CoreType比较，原成功record/SourceRetained/Policy.Applied/manifest/Install/F05完成与非空boot、实际当前Core/API全部gate及非read/target/收到policy拒绝/evaluate失败/内层input拒绝的原checker比较保持。一次Running.Get配对confirmed旧revision/Core/path/空Source，一次production GetXrayBootID配对同PID:starttime后，复用一次Upsert保存空RequestedRevisionID/旧running/原Core元数据/unchanged/failed。缺证、绑定不符或boot变化仍unknown/空ID/零失败写入；Get/boot错保原read与unchanged-observe两cause。writer错保已观察unchanged/旧ID、FailureRecorded=nil及原read/unchanged-record两cause。unknown/unavailable不覆盖confirmed恢复源，完整policy/CycleUsage/lifetime/raw/F05与其他成功/恢复/不可用分支保持，无新依赖/状态来源/调用边。 #1751 target、read、#1756收到policy拒绝、#1761 evaluate失败与#1765内层input拒绝尚无retained manifest，仅这五类免本次空manifest NodeID/CoreType比较，原成功收据/SourceRetained/Policy.Applied/完整Install/F05/非空boot、当前Core/API及一次Get/production boot确认保持。确认后一次原Upsert保存空requested/旧running/原Core元数据；缺证或绑定/boot不符仍unknown空ID零失败写，观察错保原target/unchanged-observe两cause，写错保原target/unchanged-record两cause与已观察身份/指针nil。原成功/恢复/read和confirmed恢复选源、完整policy/CycleUsage/lifetime/raw/F05保持，无新依赖/状态来源/调用边。 #1756只增加收到TrafficPolicyDocument strict decode/ValidateFull拒绝的Matched.FailurePhase=policy准入及空manifest NodeID/CoreType比较豁免；已通过target但未调用checker或改变配置，安装后的PolicyCommit.FailurePhase=policy及原恢复链保持。Previous仍是此前err=nil生产成功RunningRecord原样收据，从成功到本次失败由caller连续持同一独占窗口、无Core/config mutation且同库；原applied/succeeded record、SourceRetained、Policy.Applied、完整manifest/Install/F05及非空boot、当前Core/API全部gate保持。一次Running.Get配对confirmed旧revision/Core/path/空Source，一次production GetXrayBootID配对同PID:starttime后，复用一次原Upsert保存空requested/旧running/原Core元数据/unchanged/failed。缺证、绑定或boot不符仍unknown空ID零失败写；Get/boot错保原policy与unchanged-observe两cause。writer错保unchanged/旧ID、FailureRecorded=nil及原policy第一/unchanged-record第二完整cause，unknown/unavailable不覆盖confirmed恢复选源。原checker比较及所有成功/恢复/不可用、完整policy/CycleUsage/lifetime/raw/F05保持，无新依赖/状态来源/调用边。 #1761仅将检查前Matched.FailurePhase=evaluate加入原unchanged准入及零manifest比较例外：已过target/输入/strict decode/ValidateFull，F01按收到策略值reader、原样nodeID、准确CounterRepo.CycleUsage和Now只读评估失败，未checker/Core/F05。所有原成功收据/SourceRetained/Policy.Applied/完整manifest-Install-F05/非空boot/当前Core-API gate保持；一次Running.Get核同库confirmed revision/Core/path/空Source，一次production GetXrayBootID核同boot，成立才一次原空requested/旧running/Core元数据/unchanged-failed Upsert。缺证/绑定/boot不符unknown空ID零写；观察错保原evaluate与unchanged-observe两cause；拒写保已观察身份、原RunningRecord与nil指针，原evaluate第一/unchanged-record第二完整cause。原checker比较、恢复/成功/不可用、完整策略/计数/raw/F05和confirmed选源保持，无新provider/状态来源/调用边。 #1765：内层input通过target后尚未checker/Core/config mutation；仅免本次零manifest NodeID/CoreType比较，全部原成功Recorded/SourceRetained/Policy.Applied/manifest/Install/F05/非空boot/当前Core-API gate保持。一次Running.Get配对同库confirmed旧revision/Core/path/空Source，一次production GetXrayBootID核同PID:starttime，成立才一次原空requested/旧running/unchanged-failed Upsert。缺证/绑定/boot不符unknown空ID零失败写，不借旧行补ID或覆盖confirmed恢复源；完整七字段policy/CycleUsage/lifetime/raw/F05、一次原执行/必要一次恢复及所有cause保持，无新provider/cache/锁/状态来源/调用边。 #1770：原unchanged准入仅增加Check.RevisionID非空且TestResult.Started=false；零ExitCode不是成功。retained manifest仍比较本次Node/Core，不扩五类零manifest例外。配对后一次原Get/boot观察和Upsert，requested取本次manifest、running取已确认旧ID；缺证unknown空ID零失败写。原成功/恢复及全部cause、provider和调用边保持。 |
| Result / debug | 成功子片保input/原前段/record阶段与%w cause，Recorded=nil不冒称持久成功。#1686恢复成功后失败记录写错以phase=restored-record包装，与原应用错errors.Join保两cause、restored/旧ID及Recovery，FailureRecorded=nil。#1701同入口已确认unchanged后直接Upsert，写错以phase=unchanged-record包装并Join原拒绝，保unchanged/旧ID与FailureRecorded=nil；读取错由F06保unchanged-observe及unknown，不调用writer。旧行保持不能单独证明Core运行；其他失败分类/记录仍后继。 #1746 read仍保原PathError/decode等包装和全部cause；Get/boot错以unchanged-observe合并原read，writer错以unchanged-record合并原read，record Error精确第二项完整Error，未知不补旧ID。请求三字段/manifest/requested均空；只有已证unchanged且实际writer尝试才公开四字段record，公共汇总不新增读取或阶段投影。 #1751 target写错仍以unchanged-record包装并Join原target DomainError/sentinel，原Outcome/error保完整两cause；record Error精确第二项，validate由F06保第一项。空manifest/请求三字段/requested不借旧身份填充，FailureRecorded只证原一次Upsert持久成功。 #1756收到policy拒绝的原type/验证cause保持；writer错以unchanged-record与原policy Join，两项完整cause及DomainError/SQLite可由errors.As/Is到达。record Error仅第二writer分支，validate Error保持空；已确认身份与原RunningRecord保持，FailureRecorded只证该次持久化。 #1761原evaluate/F01/CounterRepo DomainError及closed-DB cause完整保留；writer错的unchanged-record/DomainError/SQLite为第二完整分支，errors.As/Is可达。validate Error空，record Error仅第二writer分支；阶段成功不证整体成功或候选仍运行。 #1765：原input完整包装/cause保持；Get/boot错保原input和unchanged-observe两cause；writer错保input第一及unchanged-record/DomainError/SQLite第二完整cause，公共validate Error空、record Error仅第二完整分支。阶段成功不证整体成功或候选正在运行。 #1770：保真实未启动的TestConfigError/PathError/permission cause；公共check-config failed、started=false、无exit_code。原unchanged-observe/unchanged-record完整cause与拒写后的已观察身份保持，不造apply-config或restore。 |
| Minimal verification | #1701/#1704 Worker最终4e5647ed与PM固定d64512ea各自tree210ed858及三产品/任务blob相同；固定到finala009e8cc仅README，final/mergefd1e6304各自tree2b46c6da。PM独立官方Xray26.7.28/生产旧新持久revision/Bundle/迁移NodeDB/完整policy/准确CycleUsage8/F01/Install/F05，1PASS、0FAIL-SKIP。官方exit23候选拒绝，同成功收据/当前running/Core/Node/API/同boot才unchanged/旧ID，真实SQLite trigger恰一次failed写入；缺收据正PID或真实重启后旧收据unknown。Get/boot真读错保unchanged-observe两cause；SQLite写错保已观察身份/指针nil/两cause/原行。有效文件、当前策略、周期/累计/raw、7条F05及旧源保持，重开service/repo/来源核对。原成功/恢复/不可用/restored writer块保持；受控Start非生产systemd/Agent。 既有#1686恢复失败记录证据与成功记录合同保持。 #1746/#1749 Worker3a3123feac9aa2a790313c84f253111bafbbb32e与PM fixed61a55266ffdc49cc91bc03a27820ab322468d71e各自tree56f61a274a7e08526641123cb7f9853f9ebb46f4；final434f2f45f2ddec7123a849516dff13d30204ae25/mergefd1784c2f38d4166dcc3719bb92c14e4bf55e767各自tree483c7401333006df1249dc98c7904c4b27fce410，fixed到final仅README。PM亲自Go1.27.1/官方Xray26.7.28原ProductionSummary1PASS/0FAIL/0SKIP9.618s：真实持久revision/Bundle→NodeDB/完整七字段policy/CycleUsage8/lifetime/raw/F01/Core/F05；read无Previous/API错配unknown且零观察零写，同原成功收据/confirmed/同bootmissingfile为unchanged/旧ID/空requested、一次真实Upsert及唯一四字段record。复用SQLite拒写保原read第一cause、unchanged-record第二完整cause及原RunningRecord；早期请求字段/manifest空，无validate/check/恢复。仅多一次成功UPDATE，计数trigger使total_changes增量2；原8/16/15及Stop/Start11、4+4/7+7不同boot/策略/旧wire/恢复选源保持。原生产逆向还原两条件后逐字保持，public Apply不变；受控Start/seeded CompiledNode仍非完整systemd/Agent/compiler，真实公共caller仍仅测试。 #1751/#1754：PM fixed3b673c892b154de1b0aa74137688e5f215cce6f8独立Go1.27.1/官方Xray26.7.28 ProductionSummary1PASS/0FAIL/0SKIP9.661s。真实producer链证明target无Previous/API错配unknown零观察零写，同成功收据/confirmed/同boot时空请求unchanged一次原Upsert（total_changes增量2含计数trigger）；SQLite拒写零提交并保完整target第一/unchanged-record第二cause，validate/record分别精确投影。原完整policy/CycleUsage8/lifetime/raw/F05、4+4/7+7不同boot、恢复双record及total_changes8/16/15、StopStart11保持，仅成功running写数加一。唯一任务docs/pm/PM08/workers/n08-f06-target-failure-1751.md及PM独立终包记录验收；seeded CompiledNode/受控Start不称完整compiler/systemd/Agent，真实caller仍仅测试。 #1756/#1759：PM fixed6923d4b6f04a737740d273156b80488d3a6bb8aa独立Go1.27.1/官方Xray26.7.28 ProductionSummary1PASS/0FAIL/0SKIP9.677s。真实持久revision/Bundle→NodeDB/完整policy/CycleUsage8/lifetime/raw/F01/Core/F05链，仅将收到quota类型改为字符串，缺Previous/API错配unknown空请求零观察零写；同原成功收据/confirmed/同boot时unchanged空请求一次原Upsert，validate succeeded→record且整体failed。真实SQLite拒写零提交并保policy type cause第一/unchanged-record DomainError及SQLite第二完整cause、原RunningRecord/已确认身份/指针nil；record只取writer。一个新增成功UPDATE含计数trigger使total_changes增量2，原4+4/7+7不同boot、8/16/15、StopStart11和双record中间restore、完整策略/计数/raw/F05/有效文件/旧wire/恢复选源保持。唯一任务docs/pm/PM08/workers/n08-f06-policy-failure-1756.md及PR独立验收可核；actual caller仍仅测试，seeded CompiledNode/受控Start不称完整compiler/systemd/Agent。 #1761/#1764 PM在clean fixed1b262840/tree9b7a8d32独立官方Xray/生产NodeDB ProductionSummary1PASS/0FAIL/0SKIP，package9.690s。真实Controller revision/Bundle/完整policy/原成功RunningRecord；同库另开生产CounterRepo关闭前核原counter，只关其句柄制造合法候选F01读错。无Previous/API错配unknown空ID零观察零写；同原收据/confirmed/同boot一次观察与原UPDATE（count trigger total_changes+2）；真实SQLite拒写零提交保两完整cause/原RunningRecord/观察身份/指针nil，validate与record如实投影。原全policy/CycleUsage8/lifetime/raw/F05/文件/旧wire/选源及恢复双record、4+4/7+7、total_changes8/16/15、StopStart11保持；后续成功写数仅加1。完整任务docs/pm/PM08/workers/n08-f06-evaluate-failure-1761.md，独立验收https://github.com/wcyws/xui/pull/1764#issuecomment-5927274959；seeded CompiledNode/受控Start不称完整compiler/systemd/Agent。 #1765最小真实ProductionSummary：现有生产Controller revision/Bundle、NodeDB/完整policy/CycleUsage8/原成功RunningRecord，合法next Bundle仅Now零；无Previous/API错配unknown空ID零观察零写；同原收据/confirmed/同boot一次show和原UPDATE，计数trigger total_changes+2；原SQLite拒写零提交保两完整cause/原结果/身份/nil指针。原4+4/7+7不同boot、8/16/15、StopStart11、恢复双record、七字段策略/周期累计raw/F05/旧wire选源保持，后续成功UPDATE累计仅加1。CompiledNode seeded、Start受控，非完整compiler/systemd/Agent。 PM独立clean fixed2ee3473c5bd151602228f0abdf1977c1b5c8e08c/tree892cc367a8a11cba1947184015b40009c6bf2015，ProductionSummary 1PASS/0FAIL/0SKIP/exit0，package9.668s；日志SHA256 6a7eaec7ebdab70716e07a782b14e903ae91bf05c56084067073246dde5bb5a6；验收 https://github.com/wcyws/xui/pull/1768#issuecomment-5929532154 。 #1770：PM clean fixed ec1f00e26bf18f1c3bb96073185bdbed2f9ddf4d/tree5c7f5ce9独立ProductionSummary，exit0、1PASS/0FAIL/0SKIP、9.811s，前后HEAD/tree/clean同。私有官方Xray仅去exec位：缺Previous unknown零观察写；同成功收据/boot unchanged旧ID、本次requested、一次show/原UPDATE(total_changes+2)，validate/check/真实record且overall failed；运行boot、完整策略/计数/raw/F05/配置/旧源保持。日志及限制见PR1772验收评论5949528660；seeded CompiledNode/受控Start，非完整compiler/systemd/Agent。 |


真实恢复后的失败记录接口与证据见 [PM08 #1686](../pm/PM08/workers/n08-f06-restored-failure-record-1686.md)；既有成功记录见 [PM08 #1665](../pm/PM08/workers/n08-f07-running-record-1665.md)。检查拒绝后的真实unchanged/failed已由[#1701](../pm/PM08/workers/n08-f06-confirmed-unchanged-1701.md)交付；其他失败分类/记录与完整公开Apply仍后继。


[#1746读取失败后的unchanged](../pm/PM08/workers/n08-f06-read-failure-1746.md)/[PM独立验收](https://github.com/wcyws/xui/pull/1749#issuecomment-5924471187)已交；仅read且原成功收据/confirmed/同boot成立时沿原一次失败writer保存空requested/旧running，原公共入口直接消费唯一record。其他早期失败身份/真实consumer/完整Apply与Agent/IPC仍后继。

[#1751 target失败记录](../pm/PM08/workers/n08-f06-target-failure-1751.md)/[PM独立固定验收](https://github.com/wcyws/xui/pull/1754#issuecomment-5924984768)复用同一原Upsert；同成功收据/confirmed/同boot成立才空requested、旧running、unchanged/failed，写错保原target与unchanged-record完整cause。未新增独立RecordDeployment/provider/调用边。

[#1756收到策略拒绝后的unchanged](../pm/PM08/workers/n08-f06-policy-failure-1756.md)/[PM独立验收](https://github.com/wcyws/xui/pull/1759#issuecomment-5925432850)已交：仅Matched policy拒绝沿原成功收据/连续独占无mutation/同库/confirmed/Core/API/同boot门槛，空请求一次原失败Upsert；validate succeeded且Error空、record只证真实writer及第二cause、整体failed。安装后PolicyCommit policy失败仍沿原恢复链，实际caller仍仅测试，其他必要缺口/完整Apply及AgentIPC后继。

[#1761限制评估失败后的unchanged](../pm/PM08/workers/n08-f06-evaluate-failure-1761.md)/[PM独立固定验收](https://github.com/wcyws/xui/pull/1764#issuecomment-5927274959)：合法候选F01/准确node counter只读评估失败尚未checker或Core变更；原成功Previous/连续独占无mutation/同库confirmed/Core/API/同boot成立才沿同一次原writer保存空requested、旧running、unchanged/failed。原evaluate与拒写第二cause完整保持，validate succeeded/真实record、整体failed；不新增provider/writer/调用边，实际public caller仍仅测试。

[#1770候选检查器未启动](https://github.com/wcyws/xui/pull/1772)已通过[PM独立固定验收](https://github.com/wcyws/xui/pull/1772#issuecomment-5949528660)；全局文档先合，产品合并与生命周期以该PR及Issue最终状态为准。原caller窗口/成功收据门槛不变，实际生产接入仍未闭合。


## N08-F08 — `CleanupInbox()`

| Field | Current contract |
|---|---|
| Owner | PM08 / Node Core Runtime & Deployment Apply |
| Kind / points | service / 3 |
| Responsibility | 清理旧inbox Bundle，保护当前已记录运行revision的必要原始源。 |
| Input | 无 |
| Output | CleanupReport |
| Caller / actor | N08-F06 |
| Calls | — |
| State / side effect | 仅操作本Function明确职责对应的领域状态或注入依赖；路径ownership见active_module_map。 |
| Result / debug | 最近N个的inbox清理不能删除state_db_path+.bundles下由RunningRevisionID选择的当前源；旧保留源不得自动fallback。CleanupInbox尚未实现，#1594没有删除旧源。 |
| Minimal verification | 按本函数明确行为选择最小验证；无固定单元/集成数量、覆盖率或形式 Gate。 |


## N09-F01 — `InstallACMEClient()`

| Field | Current contract |
|---|---|
| Owner | PM12 / Domain, Cloudflare & Certificate Autonomy |
| Kind / points | service / 3 |
| Responsibility | 安装 acme.sh。 |
| Input | 无 |
| Output | InstallResult |
| Caller / actor | N09-F03 |
| Calls | — |
| State / side effect | 仅操作本Function明确职责对应的领域状态或注入依赖；路径ownership见active_module_map。 |
| Result / debug | 按需运行 |
| Minimal verification | 按本函数明确行为选择最小验证；无固定单元/集成数量、覆盖率或形式 Gate。 |


## N09-F02 — `ApplyCertificatePolicy(policy)`

| Field | Current contract |
|---|---|
| Owner | PM12 / Domain, Cloudflare & Certificate Autonomy |
| Kind / points | service / 3 |
| Responsibility | 写 root-only 配置并安装 timer。 |
| Input | 域名/CF token/path/timer |
| Output | error |
| Caller / actor | N02-F03 |
| Calls | — |
| State / side effect | 仅操作本Function明确职责对应的领域状态或注入依赖；路径ownership见active_module_map。 |
| Result / debug | NAS 离线可运行 |
| Minimal verification | 按本函数明确行为选择最小验证；无固定单元/集成数量、覆盖率或形式 Gate。 |


## N09-F03 — `IssueCertificate(profileID)`

| Field | Current contract |
|---|---|
| Owner | PM12 / Domain, Cloudflare & Certificate Autonomy |
| Kind / points | service / 3 |
| Responsibility | 在Node本地生成业务证书私钥并执行DNS-01签发，Controller只下发证书策略；签发后安装与重载返回实际结果。 |
| Input | 策略 |
| Output | CertificateState |
| Caller / actor | N02-F13;N09-F04 |
| Calls | N09-F01;N09-F05;N09-F06 |
| State / side effect | 仅操作本Function明确职责对应的领域状态或注入依赖；路径ownership见active_module_map。 |
| Result / debug | 日志隐藏 token |
| Minimal verification | 按本函数明确行为选择最小验证；无固定单元/集成数量、覆盖率或形式 Gate。 |


## N09-F04 — `RenewCertificates(now, profileID, force)`

| Field | Current contract |
|---|---|
| Owner | PM12 / Domain, Cloudflare & Certificate Autonomy |
| Kind / points | service / 3 |
| Responsibility | 检查并续签。 |
| Input | 周期调用now或手动profileID/force=true |
| Output | RenewReport |
| Caller / actor | N01-F03;N02-F14 |
| Calls | N09-F03 |
| State / side effect | 仅操作本Function明确职责对应的领域状态或注入依赖；路径ownership见active_module_map。 |
| Result / debug | 每日仅处理due；手动强制指定profile；skip为无需续签。 |
| Minimal verification | 按本函数明确行为选择最小验证；无固定单元/集成数量、覆盖率或形式 Gate。 |


## N09-F05 — `InstallCertificateFiles(result)`

| Field | Current contract |
|---|---|
| Owner | PM12 / Domain, Cloudflare & Certificate Autonomy |
| Kind / points | service / 3 |
| Responsibility | 验证本机候选后安装到显式固定路径，并生产 PM12 安装记录。 |
| Input | 显式 profileID、预期域名、本机候选 PEM/fullchain 与配对私钥路径、固定目标路径及本次旧文件恢复上下文 |
| Output | error（保留实际步骤与文件/Meta cause）；调用方恢复上下文记录本次备份及替换事实 |
| Caller / actor | N09-F03 |
| Calls | N03-F04;N03-F05 |
| State / side effect | PM12 在现有 cert 包永久拥有 cert.installations 单 key JSON；同库 Meta Get/Set 按 profile 保路径及最近持久化 install stage/outcome/time，保留其他 profile。文件与 SQLite 非跨介质原子；持久失败返回真实 cause，不冒称该尝试已记录。成功仅表示文件与安装记录成功；保留恢复材料，不表示签发/续签/Core 加载/限制 ready。域名和到期由后继读真实 PEM，不缓存。 |
| Result / debug | 验证候选后替换；保留本次失败恢复上下文。 |
| Minimal verification | 按本函数明确行为选择最小验证；无固定单元/集成数量、覆盖率或形式 Gate。 |


## N09-F06 — `ReloadXrayAfterRenew()`

| Field | Current contract |
|---|---|
| Owner | PM12 / Domain, Cloudflare & Certificate Autonomy |
| Kind / points | service / 3 |
| Responsibility | 配置测试后 restart/reload。 |
| Input | 新证书及本次旧文件恢复上下文 |
| Output | error |
| Caller / actor | N09-F03 |
| Calls | N04-F04;N06-F01;N06-F05 |
| State / side effect | 仅操作本Function明确职责对应的领域状态或注入依赖；路径ownership见active_module_map。 |
| Result / debug | 重载失败恢复旧运行文件并记录实际状态；重新施加限制后才就绪。 |
| Minimal verification | 按本函数明确行为选择最小验证；无固定单元/集成数量、覆盖率或形式 Gate。 |


## N09-F07 — `GetCertificateSnapshot() ([]CertificateSnapshot, error)`

| Field | Current contract |
|---|---|
| Owner | PM12 / Domain, Cloudflare & Certificate Autonomy |
| Kind / points | service / 3 |
| Responsibility | 域名、路径、到期、最近结果。 |
| Input | 无参数；NewCertificateSnapshotReader(meta *core.MetaRepository) 绑定调用方同库 Meta |
| Output | []CertificateSnapshot：ProfileID、CertificatePath、DNSNames、NotAfter、LastResult InstallationResult；snake_case JSON；按 ProfileID 排序；无记录为非nil空列表 |
| Caller / actor | N10-F05 |
| Calls | N03-F04 |
| State / side effect | 一次 N03-F04 读取 cert.installations，复用 CertificateInstallations/CertificateInstallation/InstallationResult；指定 PEM/fullchain 解析后取 leaf DNSNames/NotAfter，最近持久结果及操作时间原样保留。只读且非跨DB/文件原子快照；不读私钥、不扫描目录、不缓存/重试/恢复，不表示签发/续签/Core加载/ready；未持久尝试不冒称已记录。 |
| Result / debug | 缺 key/空 map 返回空列表,nil；Meta/decode/read/parse 失败返回 nil,error，无部分成功。CertificateSnapshotError{ProfileID,Step,Err} 保留底层 cause；首次失败无目标、旧success但文件缺失/损坏均显式报错。 |
| Minimal verification | 按本函数明确行为选择最小验证；无固定单元/集成数量、覆盖率或形式 Gate。 |


## N10-F01 — `CollectSystemMetrics()`

| Field | Current contract |
|---|---|
| Owner | PM09 / Telemetry, Events & Dashboard Read Models |
| Kind / points | service / 3 |
| Responsibility | CPU/load/memory/swap/disk/network/uptime/kernel。 |
| Input | 无参数；CollectSystemMetrics() 在当前 Linux 本机调用内读取 OS，CPU 请求 100ms 取样窗口，不依赖历史调用或下游 provider |
| Output | SystemMetrics；八个 nullable 段：CPU usage_percent/sample_interval_ms；Load load1/load5/load15；Memory total_bytes/available_bytes/used_bytes；Swap total_bytes/free_bytes/used_bytes；Disk path=/ 与 total_bytes/free_bytes/used_bytes；Network 全部接口逐项 name/received_bytes/sent_bytes；Uptime seconds；Kernel release；Unavailable map[string]string 保存失败段原因 |
| Caller / actor | N10-F06 |
| Calls | — |
| State / side effect | 单次只读近邻观察，非原子统一时刻。CPU aggregate busy 排除 idle/iowait、guest 不重复；正 interval 本次两次 /proc/stat。load 为 1/5/15 分钟原值；memory used=total-available；swap 按 Sysinfo Unit 换算 bytes；根文件系统 free=Bavail，used=Blocks-Bfree；全部网卡含 loopback/virtual 逐项累计，不合计或计速率，不代表 Core/B 账本。失败段 nil+unavailable 原因、成功段保留含真实零；Sysinfo 失败仅影响 load/swap/uptime。无持久 cache/EMA/后台/重试/网络探测/系统修改；N10-F06 外层、IPC/SSH/polling/Agent composition 另片。 |
| Result / debug | 命令/文件读取失败字段标记 unavailable |
| Minimal verification | 按本函数明确行为选择最小验证；无固定单元/集成数量、覆盖率或形式 Gate。 |


## N10-F02 — `CollectXrayMetrics()`

| Field | Current contract |
|---|---|
| Owner | PM09 / Telemetry, Events & Dashboard Read Models |
| Kind / points | service / 3 |
| Responsibility | PID/RSS/version/start/restart/listeners。 |
| Input | context.Context；NewXrayMetricsCollector绑定真实N04-F05与本机systemctl/proc，只读固定xray.service |
| Output | XrayMetrics：nullable Runtime(PID/RSSBytes/StartedAt/ExitStatus)、Version、AutomaticRestartCount、Listeners(Protocol/Address/Port)；Unavailable按段保留底层cause文本 |
| Caller / actor | N10-F06 |
| Calls | N04-F05 |
| State / side effect | 单次复用N04-F05；活PID的/proc/PID/exe version与同PID fd/net观察TCP LISTEN和未连接bound UDP；systemd NRestarts仅自动重启计数，可被非自动start/reset-failed重置，非历史总数。PID0保留runtime，version/listeners不可用；成功空listeners为非nil空列表，失败段nil且独立成功保留。不缓存/重试/改系统，不证明配置应用或业务ready，非原子跨源快照。 |
| Result / debug | 不依赖公网 |
| Minimal verification | 按本函数明确行为选择最小验证；无固定单元/集成数量、覆盖率或形式 Gate。 |


## N10-F03 — `CollectRunningConfigSnapshot()`

| Field | Current contract |
|---|---|
| Owner | PM09 / Telemetry, Events & Dashboard Read Models |
| Kind / points | service / 3 |
| Responsibility | 返回实际配置标识、Core类型/版本、运行状态。 |
| Input | 无 |
| Output | *RunningConfigState；缺记录 nil,nil（IPC 为 null） |
| Caller / actor | N10-F06 |
| Calls | N07-F01 |
| State / side effect | 仅操作本Function明确职责对应的领域状态或注入依赖；路径ownership见active_module_map。 |
| Result / debug | 返回实际配置标识、Core类型/版本、运行状态。 |
| Minimal verification | 按本函数明确行为选择最小验证；无固定单元/集成数量、覆盖率或形式 Gate。 |

具体可调用合同与最小证明见 [PM08 #1182](../pm/PM08/workers/running-state-1182.md)。单例字段为 sourceRevisionId/requestedRevisionId/runningRevisionId、coreType/coreVersion/binaryPath/configPath、runtimeState/status；旧 active 仅未核实来源，读取错误保留 cause，不据 PID 或文件推定已应用。本片只有真实存储与 service→runtime.status/PM09 collector，生产 Agent composition 和完整 Apply 尚未交付。


## N10-F04 — `CollectTrafficSnapshot()`

| Field | Current contract |
|---|---|
| Owner | PM09 / Telemetry, Events & Dashboard Read Models |
| Kind / points | service / 3 |
| Responsibility | node/inbound/outbound/client。 |
| Input | NewTrafficSnapshotCollector 注入 SnapshotTraffic() (trafficcontract.TrafficContributionSnapshot, error) provider；caller 从同库 node.id 构造真实 N05-F07 snapshotter |
| Output | (trafficcontract.TrafficContributionSnapshot, error)；一次调用原样返回 PM10 同一 DTO 和 exact error/cause，不复制结构或切片 |
| Caller / actor | N10-F06 |
| Calls | N05-F07 |
| State / side effect | 已实现单次 N05-F07 委托，直接返回同一 DTO/error；不覆盖来源 node_id，不以 policy/readiness 阈值拒收旧累计或解绑 client。保留四 scope lifetime/cycle、正常 []/node:null、逐行持久写入时间和失败区别；不声明统一采样时间/freshness/完整采集。collector 不管理 DB；N10-F06 外层 Snapshot/readiness/error-duration、IPC/传输/production polling 与中心水位入账另行交付。 |
| Result / debug | State DB |
| Minimal verification | 按本函数明确行为选择最小验证；无固定单元/集成数量、覆盖率或形式 Gate。 |


## N10-F05 — `CollectCertificateSnapshot() ([]cert.CertificateSnapshot, error)`

| Field | Current contract |
|---|---|
| Owner | PM09 / Telemetry, Events & Dashboard Read Models |
| Kind / points | service / 3 |
| Responsibility | 证书状态。 |
| Input | 无参数；NewCertificateSnapshotCollector(provider CertificateSnapshotProvider) 绑定 N09-F07 GetCertificateSnapshot provider，caller 使用同库 Meta 构造真实 reader |
| Output | PM12 同一 []cert.CertificateSnapshot 与 error；ProfileID、CertificatePath、DNSNames、NotAfter、LastResult InstallationResult 原样保留；正常无记录为非nil空列表 |
| Caller / actor | N10-F06 |
| Calls | N09-F07 |
| State / side effect | 一次直接委托 N09-F07，不复制切片/DTO、不管理 DB/文件、不猜 Meta key 或扫描目录。PM12 永久拥有 DTO/error/安装结果；当前 PEM 事实与最近持久安装结果原值保留，非跨DB/文件原子。不读私钥、不缓存/重试/fallback，不推断签发/续签/Core-loaded/ready；N10-F06 外层、IPC/SSH/polling/生产 Agent 独立。 |
| Result / debug | 原样返回 N09-F07 error；Meta/decode/read/parse 失败为 nil 加 CertificateSnapshotError，保留 ProfileID/Step 与真实 cause，不包装/吞错或折成空成功。 |
| Minimal verification | 按本函数明确行为选择最小验证；无固定单元/集成数量、覆盖率或形式 Gate。 |


## N10-F06 — `BuildNodeSnapshot(ctx context.Context, collectors NodeSnapshotCollectors) NodeSnapshot`

| Field | Current contract |
|---|---|
| Owner | PM09 / Telemetry, Events & Dashboard Read Models |
| Kind / points | pure_or_adapter / 2 |
| Responsibility | 组合统一契约。 |
| Input | context.Context 与五个已绑定现有 collector 的 NodeSnapshotCollectors 函数字段：System/Xray/RunningConfig/Traffic/Certificates；caller 提供全部非nil函数及同库真实 provider |
| Output | metrics.NodeSnapshot 五段 SnapshotSection[T]{Value, Duration time.Duration, Err error}；Value 原样保留 SystemMetrics、XrayMetrics、*stateslots.RunningConfigState、PM10 TrafficContributionSnapshot、PM12 []cert.CertificateSnapshot |
| Caller / actor | N10-F07 |
| Calls | N10-F01;N10-F02;N10-F03;N10-F04;N10-F05 |
| State / side effect | 同步 F01→F02→F03→F04→F05 各调用一次，ctx 原样交 F02，每段独立计时。只读近邻观察，原值/指针/切片和逐行 UpdatedAt 保留，旧累计与解绑行不按90秒readiness丢弃。无统一采样时间/原子/ready判定、cache/retry/background；不改Controller三字段readiness。仅本机Go组合，wire编码/IPC/SSH/polling/Agent装配独立。 |
| Result / debug | F03/F04/F05 原值与 exact error/cause 同时保留，失败不短路其他段或伪装空成功。F01/F02 外层 Err=nil，内部 Unavailable 原样保留，nil Err 不代表完整成功或ready。Duration 为各次调用耗时，不是数据freshness或操作时间。 |
| Minimal verification | 按本函数明确行为选择最小验证；无固定单元/集成数量、覆盖率或形式 Gate。 |


## N10-F07 — `(*NodeSnapshotService).GetNodeSnapshot(ctx context.Context) NodeSnapshot`

| Field | Current contract |
|---|---|
| Owner | PM09 / Telemetry, Events & Dashboard Read Models |
| Kind / points | service / 3 |
| Responsibility | 返回结构化NodeSnapshot，IPC负责编码，CLI负责stdout。 |
| Input | 每次调用仅 context.Context，无业务payload；NewNodeSnapshotService(collectors NodeSnapshotCollectors) 绑定 caller 提供的五个非nil真实collector，constructor不采样，provider生命周期由caller管理 |
| Output | 同一 metrics.NodeSnapshot：System/Xray/RunningConfig/Traffic/Certificates 五段 SnapshotSection 原 Value/Duration/Err；不复制DTO/切片/指针，不新增顶层error或wire类型 |
| Caller / actor | N02-F08;N01-F01 |
| Calls | N10-F06 |
| State / side effect | 每次 GetNodeSnapshot 直接调用一次 N10-F06 BuildNodeSnapshot(ctx, boundCollectors)，ctx原样传递且不存储；重复调用重新观察。只读，无cache/retry/background/默认/fallback/ready或统一采样时间；旧累计及解绑行保留，UpdatedAt不是采样时间，90秒readiness不丢弃未入账贡献。N01-F01 已绑定生产五源与 snapshot IPC；SSH/polling、其他 Agent 命令及完整调度独立。 |
| Result / debug | F06五段 Value/Duration/Err 原样返回：F01/F02内部Unavailable保留且nil外层Err不代表ready；F03-F05原DTO和exact error/cause同时保留，失败不短路独立成功、不伪装空成功。仅结构化Go返回，无JSON/error codec或stdout，IPC编码另片。 |
| Minimal verification | 按本函数明确行为选择最小验证；无固定单元/集成数量、覆盖率或形式 Gate。 |


## N11-F01 — `AptUpdate()`

| Field | Current contract |
|---|---|
| Owner | PM13 / System Operations |
| Kind / points | service / 3 |
| Responsibility | apt-get update。 |
| Input | 无 |
| Output | CommandResult |
| Caller / actor | N02-F03 |
| Calls | N12-F01 |
| State / side effect | 仅操作本Function明确职责对应的领域状态或注入依赖；路径ownership见active_module_map。 |
| Result / debug | 流式输出 |
| Minimal verification | 按本函数明确行为选择最小验证；无固定单元/集成数量、覆盖率或形式 Gate。 |


## N11-F02 — `SystemUpgrade(mode)`

| Field | Current contract |
|---|---|
| Owner | PM13 / System Operations |
| Kind / points | service / 3 |
| Responsibility | 非交互升级。 |
| Input | upgrade/dist-upgrade |
| Output | CommandResult |
| Caller / actor | N02-F17 |
| Calls | N12-F01 |
| State / side effect | 仅操作本Function明确职责对应的领域状态或注入依赖；路径ownership见active_module_map。 |
| Result / debug | 返回 reboot_required |
| Minimal verification | 按本函数明确行为选择最小验证；无固定单元/集成数量、覆盖率或形式 Gate。 |


## N11-F03 — `ListKernels()`

| Field | Current contract |
|---|---|
| Owner | PM13 / System Operations |
| Kind / points | service / 3 |
| Responsibility | 已安装和可用内核。 |
| Input | 无 |
| Output | []KernelPackage |
| Caller / actor | N02-F15 |
| Calls | — |
| State / side effect | 仅操作本Function明确职责对应的领域状态或注入依赖；路径ownership见active_module_map。 |
| Result / debug | Debian adapter |
| Minimal verification | 按本函数明确行为选择最小验证；无固定单元/集成数量、覆盖率或形式 Gate。 |


## N11-F04 — `InstallKernel(package)`

| Field | Current contract |
|---|---|
| Owner | PM13 / System Operations |
| Kind / points | service / 3 |
| Responsibility | 安装内核。 |
| Input | 包名 |
| Output | CommandResult |
| Caller / actor | N02-F16 |
| Calls | N12-F01 |
| State / side effect | 仅操作本Function明确职责对应的领域状态或注入依赖；路径ownership见active_module_map。 |
| Result / debug | 不自动重启 |
| Minimal verification | 按本函数明确行为选择最小验证；无固定单元/集成数量、覆盖率或形式 Gate。 |


## N11-F05 — `SetDefaultKernel(version)`

| Field | Current contract |
|---|---|
| Owner | PM13 / System Operations |
| Kind / points | service / 3 |
| Responsibility | 更新 grub 默认项。 |
| Input | 版本 |
| Output | CommandResult |
| Caller / actor | N02-F03 |
| Calls | N12-F01 |
| State / side effect | 仅操作本Function明确职责对应的领域状态或注入依赖；路径ownership见active_module_map。 |
| Result / debug | 输出最终默认 |
| Minimal verification | 按本函数明确行为选择最小验证；无固定单元/集成数量、覆盖率或形式 Gate。 |


## N11-F06 — `ApplyTuningPreset(preset)`

| Field | Current contract |
|---|---|
| Owner | PM13 / System Operations |
| Kind / points | service / 3 |
| Responsibility | 应用 BBR/FQ/TFO 等。 |
| Input | sysctl/limits |
| Output | ApplyReport |
| Caller / actor | N02-F03 |
| Calls | N12-F01 |
| State / side effect | 仅操作本Function明确职责对应的领域状态或注入依赖；路径ownership见active_module_map。 |
| Result / debug | 模块脚本分文件 |
| Minimal verification | 按本函数明确行为选择最小验证；无固定单元/集成数量、覆盖率或形式 Gate。 |


## N11-F07 — `RemoveSelectedServices(list)`

| Field | Current contract |
|---|---|
| Owner | PM13 / System Operations |
| Kind / points | service / 3 |
| Responsibility | 停止/禁用/可选卸载。 |
| Input | 服务/包 |
| Output | CommandResult |
| Caller / actor | N02-F03 |
| Calls | N12-F01 |
| State / side effect | 仅操作本Function明确职责对应的领域状态或注入依赖；路径ownership见active_module_map。 |
| Result / debug | 由 UI 明确选择 |
| Minimal verification | 按本函数明确行为选择最小验证；无固定单元/集成数量、覆盖率或形式 Gate。 |


## N11-F08 — `Reboot()`

| Field | Current contract |
|---|---|
| Owner | PM13 / System Operations |
| Kind / points | service / 3 |
| Responsibility | 触发系统重启。 |
| Input | 无 |
| Output | ack |
| Caller / actor | N02-F18 |
| Calls | N12-F01 |
| State / side effect | 仅操作本Function明确职责对应的领域状态或注入依赖；路径ownership见active_module_map。 |
| Result / debug | 返回后 SSH 断开正常 |
| Minimal verification | 按本函数明确行为选择最小验证；无固定单元/集成数量、覆盖率或形式 Gate。 |


## N11-F09 — `RunCustomCommand(command)`

| Field | Current contract |
|---|---|
| Owner | PM13 / System Operations |
| Kind / points | service / 3 |
| Responsibility | root 非交互执行。 |
| Input | shell string |
| Output | CommandResult |
| Caller / actor | N02-F19 |
| Calls | N12-F01 |
| State / side effect | 仅操作本Function明确职责对应的领域状态或注入依赖；路径ownership见active_module_map。 |
| Result / debug | 完整 stdout/stderr/exit code |
| Minimal verification | 按本函数明确行为选择最小验证；无固定单元/集成数量、覆盖率或形式 Gate。 |


## N12-F01 — `AppendEvent(type, payload)`

| Field | Current contract |
|---|---|
| Owner | PM09 / Telemetry, Events & Dashboard Read Models |
| Kind / points | service / 3 |
| Responsibility | 记录 quota/reset/restart/cert/deploy。 |
| Input | 事件 |
| Output | sequence |
| Caller / actor | N11-F01;N11-F02;N11-F04;N11-F05;N11-F06;N11-F07;N11-F08;N11-F09 |
| Calls | N03-F18 |
| State / side effect | 仅操作本Function明确职责对应的领域状态或注入依赖；路径ownership见active_module_map。 |
| Result / debug | 不要求企业审计 |
| Minimal verification | 按本函数明确行为选择最小验证；无固定单元/集成数量、覆盖率或形式 Gate。 |


## N12-F02 — `ListEvents(after, limit)`

| Field | Current contract |
|---|---|
| Owner | PM09 / Telemetry, Events & Dashboard Read Models |
| Kind / points | service / 3 |
| Responsibility | Controller 增量拉取。 |
| Input | cursor |
| Output | []NodeEvent |
| Caller / actor | N02-F22 |
| Calls | N03-F19 |
| State / side effect | 仅操作本Function明确职责对应的领域状态或注入依赖；路径ownership见active_module_map。 |
| Result / debug | 按 sequence |
| Minimal verification | 按本函数明确行为选择最小验证；无固定单元/集成数量、覆盖率或形式 Gate。 |


## N12-F03 — `AckEvents(sequence)`

| Field | Current contract |
|---|---|
| Owner | PM09 / Telemetry, Events & Dashboard Read Models |
| Kind / points | service / 3 |
| Responsibility | 标记已读取，可清理旧事件。 |
| Input | cursor |
| Output | error |
| Caller / actor | N02-F23 |
| Calls | N03-F20 |
| State / side effect | 仅操作本Function明确职责对应的领域状态或注入依赖；路径ownership见active_module_map。 |
| Result / debug | 不影响功能状态 |
| Minimal verification | 按本函数明确行为选择最小验证；无固定单元/集成数量、覆盖率或形式 Gate。 |


## N12-F04 — `ExportRuntimeState()`

| Field | Current contract |
|---|---|
| Owner | PM09 / Telemetry, Events & Dashboard Read Models |
| Kind / points | service / 3 |
| Responsibility | 供 backup/DD。 |
| Input | 无 |
| Output | RuntimeStatePackage |
| Caller / actor | N02-F20 |
| Calls | N03-F21 |
| State / side effect | 仅操作本Function明确职责对应的领域状态或注入依赖；路径ownership见active_module_map。 |
| Result / debug | 包含唯一配置、身份、累计/周期、策略、证书与ACME状态。 |
| Minimal verification | 按本函数明确行为选择最小验证；无固定单元/集成数量、覆盖率或形式 Gate。 |


## N12-F05 — `ImportRuntimeState(package)`

| Field | Current contract |
|---|---|
| Owner | PM09 / Telemetry, Events & Dashboard Read Models |
| Kind / points | service / 3 |
| Responsibility | 恢复后重新评估 quota。 |
| Input | 恢复包 |
| Output | RestoreReport |
| Caller / actor | N02-F21 |
| Calls | N03-F22;N06-F01;N06-F05 |
| State / side effect | 仅操作本Function明确职责对应的领域状态或注入依赖；路径ownership见active_module_map。 |
| Result / debug | 恢复先对齐累计与已知限制，再重协调；不将旧累计回退视为新消费。 |
| Minimal verification | 按本函数明确行为选择最小验证；无固定单元/集成数量、覆盖率或形式 Gate。 |


## N12-F06 — `CleanupOldEvents(policy)`

| Field | Current contract |
|---|---|
| Owner | PM09 / Telemetry, Events & Dashboard Read Models |
| Kind / points | service / 3 |
| Responsibility | 清理已 ACK 旧事件。 |
| Input | 保留策略 |
| Output | CleanupReport |
| Caller / actor | N01-F03 |
| Calls | N03-F19 |
| State / side effect | 仅操作本Function明确职责对应的领域状态或注入依赖；路径ownership见active_module_map。 |
| Result / debug | 磁盘保护 |
| Minimal verification | 按本函数明确行为选择最小验证；无固定单元/集成数量、覆盖率或形式 Gate。 |
