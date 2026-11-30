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
| Responsibility | 按版本执行 schema migration。 #1988模板精确原SQL前向接入，不替换旧身份。 2050只前向加入B独立周期存储，不拥有领域reset规则。 #2065只前向注册Node接收历史，不拥有领域计量/账本规则。 本题仅前向注册中央B正入账历史2017。 |
| Input | caller-owned *sql.DB；唯一组合各域Definitions，证书前向3011/create_dns_providers、3012/create_hostnames、3013/create_certificate_profiles；本题另注册3014/create_relay_links；所有旧migration身份/SQL保持。 #2235 前向追加 `3015/create_system_command_presets`。 |
| Output | 真实MigrationReport；当前注册 28 项，最高 3015，首次实际执行与同DB/key重开0新增如实返回；不改旧schema/data或#2121原失败历史。 |
| Caller / actor | process entrypoint / container lifecycle |
| Calls | C01-F01 |
| State / side effect | 维持唯一caller-owned DB迁移组合及旧ID/SQL身份；同题Relay原SQL前向3014/create_relay_links接入，仅新增relay_links，不覆盖已占用3007或改变旧数据；既有Nodes前向2014/add_node_ssh_trust_endpoint迁移保持。旧node_ssh_host_keys保留key/fingerprint/first_seen_at，endpoint=NULL、confirmed=false、trust_version=1，不以当前nodes地址回填成已确认；无旧trust行才允许首次自动记录。 #1988在同caller DB注册旧候选3006/create_templates原SQL字节；只前向加templates表，版本/source/typed放原payload，无旧ID/SQL覆盖。 #2018只新增独立task_logs六字段表，主键(task_id,sequence)；旧Task不回填日志，2006及其它旧migration身份保持。 B forward2016仅新增明确fixed及current/recent progress/finite cycle事实，旧2011四字段B/NodeA2015/usage null零/history/水位/其它schema行保全；reopen按已应用ID不再执行，无旧SQL覆写或runner改义。 #2065原Definitions组合自动汇入3010/node_traffic_history及索引，不改任何旧migration内容；同DB/key重开保原点/时间，按已应用ID不重复执行。 2017仅增client_contribution_history/必要索引与原metadata记录，无当前Client/Node FK、无lifetime/raw回填，不改任何旧SQL/runner；history_migration_at由该行applied_at按UTC秒精度读取，不新增标记表。 #2235 只新增五列 `system_command_presets`。正常启动可前向迁移旧运行库，新版本完整备份包含新表。恢复预检要求对象 SQL 和 migration identities 精确一致，新增表前的备份包无法直接通过。 |
| Result / debug | APP_DB_MIGRATION_START/DONE；记录实际applied_count/current_version，不写死数量，不以迁移成功冒完整产品可用。 中央B正入账历史当时最高identity为3010，迁移时间非精确writer启用；证书前向后最高3013，本题Relay前向后最高3014；数量及版本只取实际MigrationReport。 #2235 新库实际 28 项，最高 3015。同 DB/key 重开实际零新增。 |
| Minimal verification | 按本函数明确行为选择最小验证；无固定单元/集成数量、覆盖率或形式 Gate。 #1988相关Go六包/REST-page/TypeScript/normal embedded build均0；PM独立新p2正常Controller/SQLite/SPA亲验CRUD/v1-v2独立、SQL保存失败零data回滚、原控件Save/新进程新browser重开Compile/显式route/15表非零其他状态保持exit0。精确输入/命令与证据见唯一任务；未重跑旧accepted网络矩阵。 #2018 PM独立预先输入/新DB-key正常executable与embedded SPA、真实SSH/CLI/UDS/Agent/Core成败、SQL后缀/分页/读错恢复/同库重开及GET零写零SSH通过；命令与原件见 docs/pm/PM00/workers/task-feedback.md#pm独立验收。 #2050当前B fixed真实normal生产入口、同库原子merge/clear-progress、取消wait及纯读/同DB-key新browser的定向材料与PM亲验取 docs/pm/PM10/workers/client-b-auto-cycle.md#pm独立验收与产品收口，原已验provider不重跑无关矩阵。 PM2050已用旧18项正常binary新同DB/key亲跑前向2016/reopen，17原表旧列/四字段B/Usage零-null/history/A/密文BLOB精确保持；首次1/二次0迁移、最高3008原件取同task。 #2065旧库前向3010、原数据与新历史重开保留见 docs/pm/PM09/workers/node-traffic-history.md。 中央B正入账历史的同tx/范围/真实分页、正常Controller与独立Statistics、新DB-key预选输入和PM本人生产亲验材料见 docs/pm/PM10/workers/client-b-history.md；不从raw回填，未改Core/Apply/F12矩阵按原版本复用。 #2235 定向验真实 3014→3015 保旧数据和重开。Original14 的历史断言更新按实际 identity 序列核验，原哨兵保留。PM 新库和两次重开结果见 docs/pm/PM13/workers/command-presets.md#pm-独立亲验结果。 |
| Paths | cmd/xpanel-controller; internal/controller/app;internal/controller/app/migrations.go;internal/controller/app/migrations_test.go;migrations/controller/templates/migrations.go;migrations/controller/templates/migrations_test.go;migrations/controller/tasks/migrations.go;migrations/controller/traffic/migrations.go;migrations/controller/traffic/client_cycle_test.go;migrations/controller/snapshots/migrations.go;migrations/controller/traffic/client_contribution_history_test.go;migrations/controller/systemops/migrations.go;migrations/controller/systemops/migrations_test.go |
| Worker task | docs/pm/PM15/workers/outbound-templates.md;docs/pm/PM00/workers/task-feedback.md;docs/pm/PM10/workers/client-b-auto-cycle.md;docs/pm/PM09/workers/node-traffic-history.md;docs/pm/PM10/workers/client-b-history.md;docs/pm/PM12/workers/node-certificate-autonomy.md;docs/pm/PM13/workers/command-presets.md |

## C00-F04 — `BuildController(deps)`

| Field | Current contract |
|---|---|
| Owner | PM00 / Controller Platform, Store Core & Task Runtime |
| Kind / points | pure_or_adapter / 2 |
| Responsibility | #2147 只装配WARP provider到原Services/root，不改变原生命周期或业务启动； 显式依赖注入并注册模块；保留同一Node repository与共享SSH manager供正式命令构造生产调度。 同Node repo/SSH/Task repo组装Bootstrap service并注册node.bootstrap，与Push共用一个Dispatcher。 本次只装配 source reader/Node observation/B-A getter/纯原因与 export，不执行导出或策略。 #1986已用同一export.NewService实例同时注入Services.StaticExporter/AllClientsExporter，原同DB/repos/source与共享SSH不变，同实例/实际路由及PM独立新p2正常Controller/SQLite/原Push/SPA同ZIP原文件消费已通过。 #1988只组装同库TemplateRepo/Service与六template capability，不执行CRUD/实例化。 #1990仅原同DB reader装配，不执行业务，不增加constructor直接业务调用边。 #1995仅同库Clone service与原Tx adapter装配，constructor不是业务calls，不执行创建/策略。 同库明确注入B事务merge、central checker与pure reader，不启动或读取业务，领域规则仍PM10。 #2065原历史writer保持；#2067/#2069只同库装配资源与三scope纯reader，构造不读取/采集或执行。 本题仅同库构造中央B纯范围reader。 Controller恢复构造仅注入，不在constructor换库、拉Node或F12；真实代际编排在runController。 |
| Input | #2147 复用原构造环境构造窄WARP provider，不需DB/schema/新秘密库或启动账户输入； 已迁移 caller-owned DB、SecretCodec、SPA handler、HTTPServer；NodePollingScheduler/summary reader 可选；正式命令用同 DB 绑定生产 scheduler 本列表服务复用同DB的现clientRepository。 本题ClientUpdater复用同一transactor/clientRepository。 本题ClientDeleter复用同一transactor/clientRepository。 #1852 ClientUnassigner复用原同库clientRepository，仅DeleteBinding seam。 #1965以现同DB/transactor/draftRepository构造OutboundCopier，无Client writer依赖。 本次 source/observation/资格/A 与纯原因/export 复用同库原 repos/transactor/PreviewService 和共享 SSH。 #1986已用同一export.NewService实例同时注入Services.StaticExporter/AllClientsExporter，原同DB/repos/source与共享SSH不变，同实例/实际路由及PM独立新p2正常Controller/SQLite/原Push/SPA同ZIP原文件消费已通过。 #1988同caller DB/transactor/DraftRepo与新TemplateRepo构造唯一TemplateService。 #1990复用原同库clientRepository的ListBindingsByNodeTx，只读reader明确注入原TemplateService。 #1995同原DB/transactor/NodeRepo/DraftRepo/trafficRepo构造新NodeCloner；无source读取/新DB资源。 #2009同一已迁移caller DB/transactor/原NodeRepository构造NodeDeleter，原SSH manager/polling/Task资源保持。 #2016同callerDB的原ClientNodeReader、纯ClientEligibilityService与共享原安全NodeDetailReader构造ClientObservationReader。 #2018复用同caller-owned TaskRepository.Get/ListLogs作为TaskLogReader。 #2020复用原Node/TaskRepository、TaskCreator/Feedback/唯一Dispatcher与共享SSH RunStream。 #2022同原Node/TaskRepo、原TaskCreator/registry/单Dispatcher与共享SSH Run/RunStream构造KernelInstallService；同一KernelListReader供列表HTTP与安装执行前复核。 #2024复用同Node/Task repositories、TaskCreator/registry/单Dispatcher及共享SSH Run/RunStream构造KernelDefaultReader/Service。 #2026 同原Node/Task repositories、TaskCreator/registry/单Dispatcher、共享Run/RunStream/精确CloseConnection及原SystemInfoReader构造NodeRebootService。 本题复用同Node/Task repos、TaskCreator/registry/唯一Dispatcher与共享认证RunStream构造CustomCommandService。 有限网络调优与组件清理复用同一Node/Task repositories、TaskCreator/registry/唯一Dispatcher与共享认证SSH Run/RunStream，构造NetworkTuningService/ProviderCleanupService；无新DB/schema/pool。 #2050现caller DB/transactor、Client.GetTx、traffic repository与同一原F12/shared SSH组装B policy merge/中央cycle service/只读投影。 #2065复用同caller DB/原NodeRepo/snapshotsRepo/共享probePoller与安全投影。 #2067/#2069同库Node.Get/QueryTraffic及原安全system/Xray/三scope投影供独立范围reader，无新writer或资源。 本题同caller DB现ContributionRepository作为ClientTrafficHistoryReader唯一provider。 Controller恢复每代注入该新DB的RecoveryService；SecretCodec/目标config/TLS和嵌入SPA由root保留。 Node恢复仅复用同caller DB、现Node/Client/Task repos/Creator/Dispatcher、共享probePoller/SSH和当前B getter。 #2143同DB/transactor的RelayRepo/DraftRepo/Binding reader与原Push/TaskRunner/单Dispatcher/shared SSH。 #2168四处生产F12构造均显式注入各自本代caller DB的真实traffic recorder；纯reader复用该DB原资格与Binding。 DD复用同DB/Node/Task repos、auth/trust/release resolver、共享ConnectionManager、Bootstrap及同probePoller的NodeRecovery。 #2218以同caller DB/transactor/clientRepository构造唯一既有Binding updater，constructor不执行更新或网络。 #2235 复用本代 caller-owned DB 和 Transactor。 #2237复用现有同DB transactor与draftRepository注入DraftExportService，无新DB/key/后台输入。 #2239复用本代已迁移caller-owned DB/transactor和同一draftRepository构造backup.NewDraftImportService，无新DB/key或后台输入。 |
| Output | #2147 Services真实注入同一WARP provider给两附属POST，构造时零注册/GET； *Controller；同DB/transactor Draft/Client/revision/A/B、真实NodePusher与node.push registry/runner/Dispatcher、原Node repository和共享SSH manager。 #1801同DB ClientAssigner构造并注入Services。 同一Node repository/HostKeyProvider/共享SSH manager注入PM02 HostKeyConfirmer；SSH tester绑定fresh测试准备。 同一Task repo/registry/runner/Dispatcher装配ClientResetService与Services.ClientTrafficResetter，exact client.traffic.reset注册。 Services.ClientUpdater真实注入。 Services.ClientDeleter真实注入。 Services.DraftDiffer真实同库注入。 Services.RevisionLister/DraftResetter由现draftRepository与同一个patchService注入。 Services.ClientUnassigner真实注入。 Services.RealityKeyPairGenerator直接绑定security.GenerateRealityKeyPair，构建仅注入。 Services.RealityShortIDGenerator直接绑定既有security.GenerateRealityShortID，构建仅注入。 同DB/transactor注入Services.InboundCopier。 #1965 Services.OutboundCopier真实同库注入。 注入同源 static exporter 与 subscriptions/export thin handler，无新增 DB/Dispatcher。 #1986已用同一export.NewService实例同时注入Services.StaticExporter/AllClientsExporter，原同DB/repos/source与共享SSH不变，同实例/实际路由及PM独立新p2正常Controller/SQLite/原Push/SPA同ZIP原文件消费已通过。 #1988注入六template handlers使用同一TemplateService。 #1990原TemplateService六route/51计数新增inbound branch，仅BindingReader seam，无writer/new resource。 #1995 Services.NodeCloner真实同库注入，HTTP只一次F05编排。 #2009 Services.NodeDeleter来自同DB原NodeRepo的受限入口，交原router消费，构建仅注入。 #2016 Services.ClientObservationReader附属只读能力；构建仅装配不执行业务，无新增constructor直接业务边。 #2018 Services.TaskLogReader注入同TaskRepository，runner/Push Feedback共用原repo/transactor；不增加资源或构造时执行。 Services.AptUpdater注入同库AptUpdateService，原registry注册node.apt.update。 Services.KernelInstaller注入同库KernelInstallService，原registry注册node.kernel.install→HandleTask，Controller持有本域恢复入口。 #2024同reader/setter注入Services并在原registry注册node.kernel.default；构造仅注入/注册，不读取或设置默认。 #2026 Services.NodeRebooter注入同库service，原registry注册node.reboot→HandleTask，Controller持有分类恢复入口。 Services.SystemUpgrader注入同库SystemUpgradeService，原registry注册node.system.upgrade→HandleTask，构造只注入/注册，不执行apt或读取包。 Services.CustomCommandRunner注入同库service，原registry注册node.custom.command→HandleTask，Controller持有旧任务分类入口。 Services.NetworkTuner/ProviderCleaner同库真实注入原router，原registry注册node.network.tuning/node.provider.cleanup→各自HandleTask，Controller持有各kind旧任务分类入口；构造仅注入/注册。 #2050同库 Controller.clientCycles 和Services.ClientCycleReader真实注入，原F12同实例供setter/manual/automatic；构造仅注入，新centralloop由Start持有。 #2065注入Node traffic history纯reader及原共用poller的history writer。 #2067/#2069 Services.NodeResourceHistoryReader/NodeScopeHistoryReader同库真实注入；构造不读业务/采集。 Services.ClientTrafficHistoryReader同库真实注入。 恢复重建全部DB依赖及新共享SSH，不复用旧仓储/reader指针；RecoveryService同时供三HTTP route与Start旧恢复Task分类。 Services.NodeRecovery及node.restore原registry handler；与正常manual/scheduled polling共用同一probePoller，不增加资源/构造时业务。 Services.RelayService/RelayDeployer；同一typed RelayService reader真实注入PreviewService与ValidationService，原registry注册relay.deploy→HandleTask。 Services.ClientSyncReader真实同库注入；setter/manual/cycle、probePoller、fallback及恢复F12均接真实recorder。 Services.NodeDD及原registry的node.dd→HandleTask真实注册；构造不执行业务。 #2218把同库Binding updater注入原Services供F31；无新DB/schema/背景loop/Dispatcher或SSH实例。 #2235 将 `NewCommandPresetService(NewCommandPresetRepository(deps.DB, transactor))` 注入 `Services.CommandPresets`。 #2237 Services.DraftExporter真实绑定同库DraftExportService，正常附属GET消费。 #2239 Services.DraftImporter真实注入同库DraftImportService；构造只注入，不执行导入。 |
| Caller / actor | process entrypoint / container lifecycle |
| Calls | C06-F02;C09-F12;C23-F08;C23-F04;C23-F06;C09-F02;C09-F03;C10-F07;C10-F11;C10-F09;C09-F06 |
| State / side effect | #2147 构造不发账户网络请求、不存账户/接管凭据/DB/SSH/Apply资源；账户operation只由显式两POST触发； 复用现有DB/transactor、Draft/Client repositories构造drafts.GetService（注入clients.NewNodeClientListReader）、PatchService、PreviewService与ValidationService并注入Services；保留现Node repository与owned SSH manager。正式runController在BuildController后用同一已迁移DB的现F11 repository构造并注入生产C22-F01/F02；BuildController不打开/迁移/关闭资源或启动消费者；非关键polling/telemetry缺失不阻塞HTTP/API/SPA。 #1789复用PreviewService与同DB repositories构造生产Push Service，注册node.push handler并注入Services.NodePusher；这里只组装，进程执行由StartController启动。 #1801用现clientRepository构造clients.NewClientAssigner并注入Services.ClientAssigner，不新建DB/迁移或旁路writer。 本题NewProductionNodePollingScheduler同caller DB组合原贡献repo、B/Binding reader、共享SSH和F11→F12coordinator；BuildController资源/启动责任及非关键polling边界不改。 BuildController在原同一已迁移DB/Node和Client repositories/共享SSH manager装配PM10策略服务、现F12与独立A sender；HTTP能力不依赖optional polling可用。现polling结构/时序不变，无新队列或后台worker。 本目标仅用现Node repository/provider及唯一SSH manager的uncached观察/CloseConnection组装显式host-key确认并注入Services；不打开新DB、不增pool/Dispatcher、不启动自动重试或确认后的SSH/Bootstrap。资源生命周期与所有既有业务装配保持。 #1825在现clientRepository上构造NewClientListReader并注入Services.ClientListReader，只组装纯读列表，无新DB/迁移/资源或后台消费者。 #1829以同库Client/Contribution repositories、现F12和原TaskCreator/store/Dispatcher构造reset域；F12同一无状态实例供策略setter与reset，不启动第二Dispatcher或后台消费者。 本次同NodeRepo/SSH/Task registry/单Dispatcher注入NodeTrafficReader及NodeResetService。 本题NewClientUpdater(transactor,clientRepository)注入Services.ClientUpdater；不新建DB/资源/Dispatcher，不启动消费者。 本题NewClientDeleter(transactor,clientRepository)注入Services.ClientDeleter；只组装，无新DB/资源/Dispatcher或自动删除consumer。 #1837复用现previewService/draftRepository构造NewDiffService并注入DraftDiffer；只组装纯读能力，无新DB/资源/Dispatcher/自动执行。 本能力复用原draftRepository及单一PatchService，构造NewRevisionListService/NewResetService并注入Services；只组装，无新DB/迁移/资源/Dispatcher/后台消费者。 #1852 NewClientUnassigner(clientRepository)注入Services；只装配原DB，不开资源/新Dispatcher或自动consumer。 #1892注入无状态RealityKeyPairGenerator函数，不在BuildController执行生成，无新DB/资源/Dispatcher/消费者；原生命周期保持。 #1896注入无状态ShortID函数，不执行生成，不新建DB/资源/Dispatcher或consumer；原生命周期保持。 #1962用现draftRepository/clientRepository/transactor构造templates.NewInboundCopier，只组装，无新DB/资源/后台消费者。 #1965 templates.NewOutboundCopier复用现transactor/draftRepository，只注入，不执行Copy/开新资源/消费者，原生命周期保持。 同 DB 原 Draft/Client/revision 与 PreviewService 构造 applied reader，现 Node/SSH 构造 observation，原 B/A getter 与纯原因供 exporter；只注入不读取/执行，不打开资源或启动新 consumer，不把 constructor 注入写成业务直接调用边。 #1986已用同一export.NewService实例同时注入Services.StaticExporter/AllClientsExporter，原同DB/repos/source与共享SSH不变，同实例/实际路由及PM独立新p2正常Controller/SQLite/原Push/SPA同ZIP原文件消费已通过。 #1988同DB/transactor/DraftRepo+TemplateRepo组装TemplateService，仅注入，不打开/迁移资源、执行template业务、注册新Dispatcher或消费者；constructor Calls不伪记业务直调。 #1990 NewService(transactor,draftRepository,templateRepository,clientRepository)只注入ListBindingsByNodeTx只读集合，旧outbound/CRUD不新增reader gate。原3006 SQL/五字段仓储/六route与DB/Dispatcher/consumer生命周期保持，constructor Calls原样。 #1995无新DB/迁移/Dispatcher/consumer，原NodePollingScheduler与资源/进程生命周期保持。 #2009仅NewNodeDeleter(nodeRepository)同库注入，不读取/删除业务，不打开/迁移/关闭资源或新增Dispatcher/polling/consumer；constructor不伪造业务直接调用边，原generic Delete/schema/shared SSH生命周期保持。 #2011同caller DB/transactor装配Node.Get与SavedObservationViewReader并注入NodeDetailReader，只组装不读取。NewProductionNodePollingScheduler以原共享SSH/30秒scheduler/F11-F12先行链注入完整观察writer；无新DB/资源/消费者，3007由原migration runner注册。 #2016仅同DB/read providers注入与附属GET注册，原NodeDetail GET、30秒scheduler/共享SSH/F11-F12及资源生命周期保持；无新DB/迁移/Dispatcher/consumer，constructor不伪造业务调用。 #2020仅装配同DB的apt service/handler；不启动执行，不增加DB/迁移/Dispatcher或constructor业务边。 #2022仅构造/注入上述共享实例及注册本kind；不执行安装或新增DB/迁移/runner/Dispatcher，构造注入不是C25-F05业务calls。 #2024仅同库同共享实例组装读写服务及注册kind；无构造业务执行、新DB/迁移/Dispatcher/consumer。 #2026 构建仅同原资源注入/注册，不执行SSH/boot观察/reboot或创建第二Dispatcher；注册失败保cause。 本题CustomCommandService只同原资源构造/注入/注册，不执行命令或增加DB/schema/Dispatcher/SSH；constructor不是C25-F11业务calls。 同库仅构造/注入NetworkTuningService和ProviderCleanupService、注册原registry各kind handler；构造不执行sysctl/stop/remove或读状态，不伪造constructor业务calls，原共享资源/退出顺序保持。 #2050复用现transactor/ClientRepo.GetTx/trafficRepo及原无状态eligibilitySync实例，组装PolicyService交易merge、NewClientCycleService和ClientCycleReader，只构造/inject不newDB/迁移/读业务或自动执行；原NodePoll/Task/共享SSH与standalone必要行为保持。 #2065 BuildController共用probePoller及production_polling原fallback均绑定同DB历史writer；原F11/F12/latest/health各阶段保持。NodeRepo.Get/history repo/telemetry原parser安全投影注入Node历史reader及原router；构造注入不造业务执行边，无新DB/调度/资源生命周期。 #2067/#2069仅同库注入资源/三scope history纯reader及原parser/完整目标校验/安全投影和原router，原polling/writer/schema与资源退出保持；无constructor执行边。 ClientTrafficHistoryReader直接绑定同DB原ledger历史provider，不构造当前身份/Node/Binding依赖，不在constructor查询/采集或执行；原F11共享repo自然覆盖probePoller与fallback，资源生命周期/调度保持，无constructor业务边。 证书本域复用同DB/transactor/SecretCodec、Node/TaskRepo/TaskCreator、registry/唯一Dispatcher与共享SSH构造Service并注入Services.Certificates，注册certificate.issue/renew的HandleTask，以及cloudflare.dns.upsert/proxy的HandleDNSTask；构造不执行保存/CF/SSH/ACME，无第二DB/pool/Dispatcher。 #2143只组装上述现资源，构造不执行业务/新建队列或owner；无来源默认伪投影，原三参Preview/Validation caller语义保持。 #2168构造仅注入recorder/普通尝试reader，不读写业务/另开DB或loop；恢复重建取新代DB，原生命周期/整轮纯F11→cycle→F12保持。 DD只注入上述原实例；无新DB、pool或Dispatcher，私有计划属于DD域。 #2235 构造只装配库，原执行、调度、资源与生命周期保持。 #2237 constructor仅装配既有TxRunner/DraftReader，零GetTx/导出/写入/新资源；Start/Stop/polling与caller DB生命周期保持。 #2239 constructor只注入现有TxRunner/GetTx-SaveTx repository；不读File/目标、不打开资源、写Draft、执行F03或启动新消费者，原Start/Stop/polling与caller DB生命周期保持，不伪造constructor业务calls。 #2308/#2309 复用 Bootstrap 的可信发布、已确认 SSH 与同一 Dispatcher 注册 node.management.update，按固定目标选择精确源/Core，启动识别中断为 unknown。 |
| Result / debug | APP_BUILD_COMPONENT；显式注入且禁止隐藏全局单例；新Bloop构造不冒启动/ready。 #2239无新装配业务日志；原error/cause保持。 |
| Minimal verification | #2147 真实composition/router同provider到正常production消费者、原Save/同DB-key重开/full14/显式Push-applied、真实WARP TCP与UDP及错误peer拒绝纠正恢复已由PM不同账户独立亲验；完整运行与原件保全取 docs/pm/PM16/workers/warp-wizard.md； 生产双Node关键路径与PM固定head独立验收见[唯一任务](../pm/PM10/workers/client-eligibility-sync.md#执行与交付证据)；Controller同库默认polling、真实SSH/CLI/UDS、独立NodeDB/Agent/官方Core/Stats/F05与新连接。服务管理命令隔离真实Core，非宿主systemd/Bootstrap；不重跑历史完整矩阵。 Bootstrap HTTP202→真实SQLite/Dispatcher→unknown及恢复不重放定向验证见PM03任务。 列表最小同DB HTTP创建/读取/重开与嵌入SPA consumer见PM04 #1825任务。 正常嵌入SPA/HTTP/SQLite新增链已亲验通过，见[PM04 #1825独立验收](../pm/PM04/workers/client-list-workspace.md#pm独立验收与交付)。 #1829原composition/单Dispatcher/HTTP/真实Core与嵌入SPA及cancel-drain/recovery验证见 docs/pm/PM10/workers/client-b-reset.md。 本题真实SQLite事务/冲突/关联读取与commit失败回滚/重开、HTTP精确PATCH及页面consumer；PM固定head生产证明见 docs/pm/PM04/workers/client-identity-update.md#pm独立验收与交付。 本题最小同库原子删除/完整disabled节点范围/历史保全/实际SQL失败回滚、原Get/List/重开及原Compiler/显式Push与嵌入SPA证明见 docs/pm/PM04/workers/client-delete-workspace.md。 #1837同库真实Diff与嵌入SPA来源/两层变更/关键失败及pure-read见PM17 task。 本次精确双Node/其他Client、disabled/空Binding、错复合键/缺失、真实SQLite失败保全及同库重开；原Compiler与正常Controller嵌入SPA/原显式Push双官方Core证明见 docs/pm/PM04/workers/client-unassign-workspace.md#pm独立验收与交付。 #1892新增无输入真实生成HTTP/生产函数注入与表单配对应用最小证明见 docs/pm/PM06/workers/reality-keypair-form.md。 PM06已独立在ef435760亲跑新增正常embedded SPA/14migrations/SQLite真实生成两key编辑→原Save/同DB新进程新页面重开/Compile→原网页一条显式Push/官方Core对应API公钥新连接marker和不匹配公钥拒绝；生成/local/Save/Compile零隐式应用，新失败/取消/手改/NodeAPI/pending/text迟到隔离通过。精确证据和披露边界见 docs/pm/PM06/workers/reality-keypair-form.md#pm-独立验收与交付。 #1896 PM独立fixed产品正常embedded SPA/14migrations/新SQLite真实生成与取消→原Submit/Save→同DB新进程新页面重开/Compile通过；生成/取消/Submit零写、Save仅Draft、Compile纯读，列表/客户端其他编辑及身份Binding/A-B/history/Task/applied保持。新增Result/失败/取消/迟到隔离定向检查通过，provider/renderer/Push未改而复用#1889应用证明。精确新证明与polling预备无效SSH key/零Node连接限制见 docs/pm/PM06/workers/reality-shortid-form.md#pm-独立验收与交付。 本题最小正常embedded SPA/SQLite六Copy、原控件/独立Save、同DB-key新Controller-browser/完整Compile与显式路由、引用冲突/SaveTx失败的PM独立证明见 docs/pm/PM15/workers/cross-node-outbound-copy.md#pm-独立验收与交付；不重验旧表单/协议/Core网络矩阵。 本次必要生产 HTTP/embedded SPA、同一下载文件和固定真实客户端消费及来源反证见 docs/pm/PM15/workers/static-links.md；不扩历史完整矩阵。 #1986已验证同实例实际all-clients路由、normal Controller/SQLite/嵌入SPA同ZIP及解出原文件消费；PM独立新p2见 docs/pm/PM15/workers/all-clients-export.md。 #1988相关Go六包/REST-page/TypeScript/normal embedded build均0；PM独立新p2正常Controller/SQLite/SPA亲验CRUD/v1-v2独立、SQL保存失败零data回滚、原控件Save/新进程新browser重开Compile/显式route/15表非零其他状态保持exit0。精确输入/命令与证据见唯一任务；未重跑旧accepted网络矩阵。 #1990相关5Go包count=1/REST-page/TypeScript/normal embedded build均exit0；PM独立fixed产品7779c5e1，用全部新literal/fresh DB-key亲跑正常Controller/SQLite/embeddedSPA两P0 CRUD/v1-v2独立、newID避disabled/悬空Binding不继承成员、原Xray实际控件Save/原Clients显式关联/新Controller-browser Compile真实UUID-HY2Auth/stat与明确default-dialer；48阶段完整15表/schema含非零node_snapshots保持，真实SQL500/no data/原cause及全表零partial、解除trigger后显式retry均通过。精确输入/命令/oracle/原记录及限制见docs/pm/PM15/workers/inbound-templates.md#pm-独立验收与交付；旧#1988/#1962证明按未变版本复用，无新Core/网络矩阵。 #1995 PM独立26阶段fresh DB-key正常Nodes/原Xray Save/Clients显式已有GlobalClient/同DB-key新Controller-browser两P0身份Compile、新Node已写后真实SQL500全15表/schema零partial及显式retry；九Go包无skip、REST-page/TS/normalbuild均0；完整输入/oracle/实际命令与polling限制见 docs/pm/PM15/workers/node-clone.md 和原Issue1995/PR1996。不重验accepted历史网络矩阵。 #2009已由同Role接续PM独立完整审fixed/provider/四source及派工前不同literal外部input/expected/oracle，用新DB-key-normalbinary亲跑正常embedded SPA/原HTTP/SQLite通过：40浏览器结果/19完整快照/15非空表全行列BLOB/fullschema，真实误建/Cancel零DELETE/exact单删同ID单字段与真list/emptyDraft-zeroA占用409/AFTER DELETE非FK先写后ABORT零partial原confirm显式恢复/同key新Controller-browser已删缺席及幸存控件回读。全schema33→34→33仅显式trigger，18完整相邻比较含两shutdown只准明确Node Create/Delete差量；11polling诊断与独立其它表0写分列，12正常命令及runner exit0。原五Go八guard逐表/真实事务及七Web REST-component-TS-normalbuild成功raw按未变产品复用，旧exit143原失败保留；typedtrust/Task/history仅保全交互，不新证SSH/Core/cache。完整外部输入/source/hash/命令与限制取 docs/pm/PM02/workers/unused-node-delete.md#pm-独立验收与收口。 #2016已由PM本人审fixed diff/实际provider并换独立literal、新DB/key亲跑正常Controller/HTTP/embeddedSPA；原Push/SSH/CLI/UDS/Agent/官方Core产生positive raw并由未改默认完整poller持久化，原stdout/BLOB hash相同。同key新process/browser保原观察/接收时间；真实SQLite读500无data、手动恢复及原编辑保持。全部16表schema/columns/rows/BLOB、GET零写零SSH/defaultpoll独立分类，以及相关Go/REST/component/TS/正常build均通过；原输入、来源/hash/实际命令与隔离限制取 docs/pm/PM10/workers/client-observation.md#pm-独立验收与产品收口。 #2018 PM独立预先输入/新DB-key正常executable与embedded SPA、真实SSH/CLI/UDS/Agent/Core成败、SQL后缀/分页/读错恢复/同库重开及GET零写零SSH通过；命令与原件见 docs/pm/PM00/workers/task-feedback.md#pm独立验收。 #2020实际消费者与PM本人新输入/DB-key正常Controller/SPA→真实Debian/SSH→Task/kernel、同库重开和保全证据见 docs/pm/PM13/workers/apt-update.md#pm独立验收与交付。 #2022准确三字段/202、真实apt/dpkg、SQL-SSE-Tasks/同DB-key重开、失败与不重放验证见 docs/pm/PM13/workers/kernel-install.md#pm-独立验收与收口。 #2024固定实现/最小Go-Web-REST/正常build及PM独立Bookworm50→47、新Node-DBkey生产SPA-HTTP-共享SSH实际成功/只读write2失败、SQL=SSE=DOM、同key新Controller-browser/17表-schema和远端字节保全见 docs/pm/PM13/workers/kernel-default.md#worker-交付与-pm-验收；原provider不重跑历史矩阵。 #2026 本题实现与正常System/一次Task-SSH、新boot及完整SystemInfo、有界unknown和同DB-key回看验证入口为 docs/pm/PM13/workers/node-reboot.md；原provider证明保持自身版本边界。 #2035 具体正常System/原Task-SSH/SQL-SSE-DOM与独立新输入/同DB-key新Controller-browser及保全证据见 docs/pm/PM13/workers/system-upgrade.md；旧provider证明按未改版本复用。 #2044有限网络调优原独立亲验按其版本复用，见docs/pm/PM13/workers/network-tuning.md#worker交付与pm独立亲验。#2046明确服务stop/包remove的固定实现、prepare与actual V3越界拒绝、真实combined success/prerm100 partial/实际中断unknown、正常SPA-Task-共享SSH及SQL-SSE-DOM/同DB-key重开不重放、完整中心与远端保全和资源退出，取docs/pm/PM13/workers/provider-cleanup.md#worker交付与pm独立亲验；不重跑旧七能力。 #2050当前B fixed真实normal生产入口、同库原子merge/clear-progress、取消wait及纯读/同DB-key新browser的定向材料与PM亲验取 docs/pm/PM10/workers/client-b-auto-cycle.md#pm独立验收与产品收口，原已验provider不重跑无关矩阵。 #2065原probePoller→同库追加→纯范围API→正常Statistics/持久重开与独立亲验见 docs/pm/PM09/workers/node-traffic-history.md。 #2067原完整raw安全系统/Xray范围GET、正常Statistics及PM本人不同输入/新DB-key亲验见 docs/pm/PM09/workers/node-resource-history.md；未改writer/采集/schema按#2066复用。 三scope附属reader同DB真实注入/注册与正常embeddedSPA链取docs/pm/PM09/workers/node-scope-history.md；原资源生命周期保持。 中央B正入账历史的同tx/范围/真实分页、正常Controller与独立Statistics、新DB-key预选输入和PM本人生产亲验材料见 docs/pm/PM10/workers/client-b-history.md；不从raw回填，未改Core/Apply/F12矩阵按原版本复用。 本题 #2168 的跨独立F12/真实SQLite次序、原业务cause与登记/完成SQL错误分工、正常生产材料及独立亲验入口：docs/pm/PM10/workers/client-sync-readback.md。 #2235 同库 root 集成及 PM 独立生产入口结果见 docs/pm/PM13/workers/command-presets.md#pm-独立亲验结果。 #2243同保存源JSON/YAML same-DB装配/真实原GET及正常embedded SPA一次Save后两真实附件HTTPbytes/完整保texts-form/全DB零写、同DB-key新PID-profile不Save再下载，首结果及未验见docs/pm/PM14/workers/draft-yaml-export.md。 #2239 TestBuildControllerDraftImportUsesSameDatabase与原标准嵌入SPA实际链，结果/未验见docs/pm/PM14/workers/draft-json-import.md。 |
| Paths | cmd/xpanel-controller;internal/controller/app;internal/controller/app/controller.go;internal/controller/app/controller_test.go;internal/controller/app/outbound_copy_integration_test.go;internal/controller/app/outbound_template_integration_test.go;internal/controller/app/inbound_template_integration_test.go;internal/controller/app/node_clone_integration_test.go;internal/controller/app/node_delete_integration_test.go;internal/controller/app/production_polling.go;internal/controller/app/node_detail_integration_test.go;internal/controller/app/client_observation_integration_test.go;internal/controller/app/kernel_install_production_test.go;internal/controller/app/kernel_default_production_test.go;internal/controller/app/node_reboot_production_test.go;internal/controller/app/system_upgrade_production_test.go;internal/controller/app/custom_command_production_test.go;internal/controller/app/network_tuning_production_test.go;internal/controller/app/provider_cleanup_production_test.go;internal/controller/app/client_cycle_production_test.go;internal/controller/app/node_traffic_history_integration_test.go;internal/controller/app/node_resource_history_integration_test.go;internal/controller/app/node_scope_history_integration_test.go;internal/controller/app/client_traffic_history_integration_test.go;internal/controller/backup/node_package.go;internal/controller/backup/node_restore.go;internal/controller/warp;internal/controller/traffic/client_sync.go;internal/controller/store/traffic/client_sync.go;internal/controller/app/client_sync_integration_test.go;internal/controller/store/systemops/command_presets.go;internal/controller/systemops/command_presets.go;internal/controller/app/command_presets_integration_test.go;internal/controller/app/draft_export_integration_test.go;internal/controller/app/draft_import_integration_test.go |
| Worker task | docs/pm/PM15/workers/inbound-templates.md;docs/pm/PM15/workers/node-clone.md;docs/pm/PM02/workers/unused-node-delete.md;docs/pm/PM09/workers/node-latest-details.md;docs/pm/PM00/workers/task-feedback.md;docs/pm/PM13/workers/apt-update.md;docs/pm/PM13/workers/kernel-install.md;docs/pm/PM13/workers/kernel-default.md;docs/pm/PM13/workers/node-reboot.md;docs/pm/PM13/workers/network-tuning.md;docs/pm/PM13/workers/provider-cleanup.md;docs/pm/PM10/workers/client-b-auto-cycle.md;docs/pm/PM09/workers/node-traffic-history.md;docs/pm/PM09/workers/node-resource-history.md;docs/pm/PM09/workers/node-scope-history.md;docs/pm/PM10/workers/client-b-history.md;docs/pm/PM12/workers/node-certificate-autonomy.md;docs/pm/PM14/workers/controller-recovery.md;docs/pm/PM14/workers/node-recovery.md;docs/pm/PM16/workers/warp-wizard.md;docs/pm/PM10/workers/client-sync-readback.md;docs/pm/PM14/workers/dd-reinstall.md;docs/pm/PM12/workers/cloudflare-dns-records.md;docs/pm/PM13/workers/command-presets.md;docs/pm/PM14/workers/draft-json-import.md |

## C00-F05 — `StartController(ctx, controller)`

| Field | Current contract |
|---|---|
| Owner | PM00 / Controller Platform, Store Core & Task Runtime |
| Kind / points | service / 3 |
| Responsibility | 启动真实HTTP/HTTPS与可选后台能力；后台read-side缺失不阻止主listener。 一次childCtx启动/持有PM10 B独立检查，网络不占中央tx，退出等待该checker完成。 |
| Input | caller-owned context、*Controller（HTTP/HTTPS coordinator；polling optional）；真实Controller持有PM10 Bcycle检查器及结束回执，不依赖optional NodePollingScheduler。 |
| Output | error（阻塞至 context cancellation 或 listener hard failure）；B检查取消与必要有限结果收尾已等待完成，再解绑/关共享SSH，DB仍caller持有。 |
| Caller / actor | process entrypoint / container lifecycle |
| Calls | C02-F01;C22-F01;C19-F04;C06-F03;C23-F08;C23-F06;C25-F02;C25-F05;C25-F06;C25-F07;C25-F03;C25-F11;C25-F08;C25-F09;C21-F06;C21-F03;C21-F04 |
| State / side effect | Controller进程先分别执行Push/Bootstrap/Client B reset RecoverInterrupted，再一次Start共享Dispatcher；只分类各自旧queued/running为unknown，不重放。reset已确认中心提交与已知sync保留，未确认为null；退出取消排空该Dispatcher后关SSH，caller随后关DB。optional polling及HTTP/HTTPS边界保持。 本次在同一Dispatcher Start前分类旧node.traffic.reset queued/running为failed/unknown，保已知收到事实，不重放；排空后才关SSH/DB。 #2018 HTTP BaseContext消费原Controller ctx，SSE随进程取消先退出；原任务排空/SSH关闭/caller DB关闭顺序保持。日志回看不重派旧任务。 #2020同一Dispatcher一次Start前调用AptUpdateService.RecoverInterrupted，仅旧node.apt.update queued/running写failed/unknown/null，不重建admission或执行apt，终态保持；取消排空后才关闭原SSH/DB。 #2022在同一Dispatcher Start前调用KernelInstallService.RecoverInterrupted，旧node.kernel.install queued/running分类failed/unknown/process_interrupted，保准确Node/包三字段、已记录真实exit及dpkg观察；无退出证据才为null，终态保持，不恢复admission或重放apt。 #2024同一Dispatcher Start前RecoverInterrupted分类旧node.kernel.default queued/running为failed/unknown/process_interrupted，保原selection/已录exit及观察，未录退出为null；不重建admission或重放SSH，原取消排空/SSH/DB顺序保持。 #2026 在同一Dispatcher.Start之前NodeRebootService.RecoverInterrupted只分类旧node.reboot queued/running为failed/unknown/process_interrupted，保真实exit/null、before/after与stage/command_outcome，不SSH、不重建admission或重放；执行/恢复用原child process ctx，取消排空后解绑/关原SSH，caller关DB。 #2035 同一Dispatcher.Start前SystemUpgradeService.RecoverInterrupted仅将旧node.system.upgrade queued/running分类failed/unknown/process_interrupted，保原mode、exit0/非0/null、before/after/changes及具名reboot观察，不SSH、不从payload恢复一次性授权或重放；原取消排空/解绑/SSH/DB顺序保持。 本题同一Dispatcher.Start前CustomCommandService.RecoverInterrupted仅分类旧node.custom.command queued/running为failed/unknown，保原command/已录真实exit/输出完整性/日志，不SSH、不从payload恢复admission或重放；原取消排空/解绑/SSH/caller DB顺序保持。 同一Dispatcher.Start前NetworkTuningService/ProviderCleanupService各自RecoverInterrupted仅分类本kind旧queued/running为failed/unknown/process_interrupted；保preset/settings或selection/snapshot及已录真实exit/前后观察/stages/file事实和logs，不SSH、不从payload恢复admission或重放。原取消排空/解绑/SSH/caller DB顺序保持。 #2050真实childCtx一次启动Controller.clientCycles.Run(childCtx)，首轮立即异步、固定内部1秒串行；当前Client候选中央短事务先全部完成，再原F12，单Client失败保cause继续，HTTP/SPA不依赖NodeList/Binding/SSH成功。cancel后有限收尾并等checker done，先于unsubscribe/ownedSSH/callerDB close；原Dispatcher classification/排空与polling不改变，旧auto已commit无receipt不重清/replay。 Dispatcher前调用certificates.RecoverInterrupted分类旧证书Task，failed/unknown保事实，不从payload重建私有admission或重放；新证书在途SSH同原cancel/drain顺序后才关共享资源。 Controller恢复每代先分类旧controller.restore为failed/unknown；HTTP准入与handler WaitGroup实际排空，C22启动成功后调用真实Wait，B/Dispatcher/proxy与SSH结束后才返回DB-owner。close错误合并保留。 同Dispatcher.Start之前NodeRecovery.RecoverInterrupted仅分类旧node.restore queued/running为failed/unknown，保已记录安装/坐标/运行事实，不恢复私有admission或重放SSH import。 #2143原Push RecoverInterrupted同时分类node.push/relay.deploy旧queued/running为未重放的中断事实，不重新创建pending计划或执行旧SSH。 同一Dispatcher.Start前DD.RecoverInterrupted仅把旧node.dd queued/running分类failed/unknown/dd.process_interrupted/explicit_confirmation_required，保原阶段/attempt/receipt，不从payload重建pending或SSH执行；原排空顺序不变。 正常DNS在同一Dispatcher.Start前由RecoverInterruptedDNS只分类cloudflare.dns.upsert/proxy旧queued/running为failed/领域unknown/process_interrupted，保requested/before/mutation/observed，不恢复私有admission或请求CF；沿原取消排空/解绑/SSH/caller DB顺序。 |
| Result / debug | APP_START；polling 缺失或初始化失败仅记录 APP_COMPONENT_UNAVAILABLE 且不阻断 listener；listener hard failure 取消 sibling 并保留 cause；B检查有限phase/code与cause诊断，不伪造已持久成功/全部执行。 CONTROLLER_HOLDER_DRAINED在http_sse/node_polling/client_cycles/tasks/proxy_probe/ssh实际收完后记录。 |
| Minimal verification | #1456 PM fixed 96940303真实runController两Node默认30秒轮次与同步List失败仍可服务HTTP/SPA；现StartController六项定向PASS核nil/typed-nil、失败保cause、listener失败取消和owned SSH关闭；不重跑上游全矩阵。 #1789生产Push场景另核请求结束不取消、重启遗留unknown/无重放与shutdown；取消竞争的真实SQLite定向证据见PM07 task。 Bootstrap HTTP202→真实SQLite/Dispatcher→unknown及恢复不重放定向验证见PM03任务。 #1829原composition/单Dispatcher/HTTP/真实Core与嵌入SPA及cancel-drain/recovery验证见 docs/pm/PM10/workers/client-b-reset.md。 #2018 PM独立预先输入/新DB-key正常executable与embedded SPA、真实SSH/CLI/UDS/Agent/Core成败、SQL后缀/分页/读错恢复/同库重开及GET零写零SSH通过；命令与原件见 docs/pm/PM00/workers/task-feedback.md#pm独立验收。 #2020实际消费者与PM本人新输入/DB-key正常Controller/SPA→真实Debian/SSH→Task/kernel、同库重开和保全证据见 docs/pm/PM13/workers/apt-update.md#pm独立验收与交付。 #2022准确三字段/202、真实apt/dpkg、SQL-SSE-Tasks/同DB-key重开、失败与不重放验证见 docs/pm/PM13/workers/kernel-install.md#pm-独立验收与收口。 #2024固定实现/最小Go-Web-REST/正常build及PM独立Bookworm50→47、新Node-DBkey生产SPA-HTTP-共享SSH实际成功/只读write2失败、SQL=SSE=DOM、同key新Controller-browser/17表-schema和远端字节保全见 docs/pm/PM13/workers/kernel-default.md#worker-交付与-pm-验收；原provider不重跑历史矩阵。 #2026 本题实现与正常System/一次Task-SSH、新boot及完整SystemInfo、有界unknown和同DB-key回看验证入口为 docs/pm/PM13/workers/node-reboot.md；原provider证明保持自身版本边界。 #2035 具体正常System/原Task-SSH/SQL-SSE-DOM与独立新输入/同DB-key新Controller-browser及保全证据见 docs/pm/PM13/workers/system-upgrade.md；旧provider证明按未改版本复用。 #2044有限网络调优原独立亲验按其版本复用，见docs/pm/PM13/workers/network-tuning.md#worker交付与pm独立亲验。#2046明确服务stop/包remove的固定实现、prepare与actual V3越界拒绝、真实combined success/prerm100 partial/实际中断unknown、正常SPA-Task-共享SSH及SQL-SSE-DOM/同DB-key重开不重放、完整中心与远端保全和资源退出，取docs/pm/PM13/workers/provider-cleanup.md#worker交付与pm独立亲验；不重跑旧七能力。 #2050当前B fixed真实normal生产入口、同库原子merge/clear-progress、取消wait及纯读/同DB-key新browser的定向材料与PM亲验取 docs/pm/PM10/workers/client-b-auto-cycle.md#pm独立验收与产品收口，原已验provider不重跑无关矩阵。 |
| Worker task | docs/pm/PM10/workers/node-a-traffic.md;docs/pm/PM00/workers/task-feedback.md;docs/pm/PM13/workers/apt-update.md;docs/pm/PM13/workers/kernel-install.md;docs/pm/PM13/workers/kernel-default.md;docs/pm/PM13/workers/node-reboot.md;docs/pm/PM13/workers/network-tuning.md;docs/pm/PM13/workers/provider-cleanup.md;docs/pm/PM10/workers/client-b-auto-cycle.md;docs/pm/PM12/workers/node-certificate-autonomy.md;docs/pm/PM14/workers/controller-recovery.md;docs/pm/PM14/workers/node-recovery.md;docs/pm/PM14/workers/dd-reinstall.md;docs/pm/PM12/workers/cloudflare-dns-records.md |
| Paths | cmd/xpanel-controller; internal/controller/app;internal/controller/app/http_server.go;cmd/xpanel-controller/task_feedback_integration_test.go;internal/controller/app/start_controller.go;internal/controller/app/kernel_install_production_test.go;internal/controller/app/kernel_default_production_test.go;internal/controller/app/node_reboot_production_test.go;internal/controller/app/system_upgrade_production_test.go;cmd/xpanel-controller/system_upgrade_production_test.go;internal/controller/app/custom_command_production_test.go;internal/controller/app/network_tuning_production_test.go;internal/controller/app/provider_cleanup_production_test.go;internal/controller/app/start_controller_test.go;internal/controller/app/client_cycle_production_test.go |

## C00-F06 — `Controller context cancellation and bounded shutdown`

| Field | Current contract |
|---|---|
| Owner | PM00 / Controller Platform, Store Core & Task Runtime |
| Kind / points | service / 3 |
| Responsibility | DB-owning runController管理正常退出及恢复代际：取消/等待旧服务，保一致原副本与当前Task，关DB后安装、重开/迁移、全量重建，首轮补账/同步后再Start。 |
| Input | caller-owned process context cancellation，或本代明确新接受的Controller RestoreRequest。 |
| Output | error；所有旧DB holder完成后才关闭/替换DB；新代同Task可回读，硬失败保cause/原副本和明确unavailable。 |
| Caller / actor | process entrypoint / container lifecycle |
| Calls | C01-F04 |
| State / side effect | 每代用原StartController和child context，等待HTTP/SSE handlers、Dispatcher终态、C22 Wait、B Run、proxy/probe子进程及SSH结束；caller随后关DB。root直接调用C01-F04，Open/Migrate/Build是root的独立后续调用，不伪记为provider->Build或constructor业务边。原副本和失败main/WAL/SHM保留；新listener启动失败改同Taskfailed/unknown并写本地真实cause。没有第二队列/进程管理器/自动重试；正常signal仍沿原退出语义。 |
| Result / debug | CONTROLLER_HOLDER_DRAINED与CONTROLLER_RECOVERY_*只记实际结束/安装/补账事实；新代服务启动失败退出非0并保cause，不把先前complete当最终服务可用。 |
| Minimal verification | #1456 PM fixed `96940303` 正式命令取消后再过完整 31 秒无新 SSH exec；既有 StartController 定向核 listener 硬失败取消、原 cause 与 owned SSH 关闭；不重跑上游全矩阵。 |
| Paths | cmd/xpanel-controller; internal/controller/app;cmd/xpanel-controller/main.go;internal/controller/app/start_controller.go;internal/controller/app/production_polling.go |
| Worker task | C00-F06;docs/pm/PM14/workers/controller-recovery.md |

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
| Responsibility | 将本Controller的PM02窄凭据变更来源绑定到原shared CloseConnection，返回解除该实际绑定的函数。 |
| Input | 本Controller PM02同步来源；同一shared SSH manager的CloseConnection |
| Output | unsubscribe func；逐Node关闭的真实error回传到来源 |
| Caller / actor | process entrypoint / container lifecycle |
| Calls | C05-F03 |
| State / side effect | BuildController在可能失败的构建步骤后仅注册一次，不启动SSH或依赖optional polling。来源提供提交后精确关联NodeID，逐Node调用C05-F03，一项失败仍处理其余并聚合cause。Controller保存实际解除函数；StartController原HTTP/取消/Dispatcher排空后先解除再关shared manager，caller再关DB。解除后新更新不再查询映射或调用旧callback，已开始的同步callback沿原调用完成。无新pool、队列或后台consumer。 |
| Result / debug | APP_WIRE_CREDENTIAL_INVALIDATION；已提交list_nodes/close_connection失败由来源安全warning保cause，保存仍成功。 |
| Minimal verification | 按#2003唯一任务验证同Controller真实注册/解除、构建失败无绑定、正常及失败退出收尾；原PATCH→SQLite→两共享Credential Node旧连接关闭/新认证及另一Node缓存保持，事件驱动late dial拒绝publish。 |
| Paths | internal/controller/app/credential_invalidation.go; internal/controller/app/controller.go; internal/controller/app/start_controller.go |
| Worker task | docs/pm/PM02/workers/credential-invalidation.md |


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
| Responsibility | 原caller DB事务提交/回滚；新Bsetter与automaticcycle只消费已有runner，不改变本provider算法。 |
| Input | ctx与一次fn(ctx,*sql.Tx)，使用原caller DB；新C23-F03/F08短事务消费者，不自建DB或retries。 |
| Output | error；fn仅执行一次，nil才Commit，失败/取消Rollback保cause，panic原样传播；不提供自动重试/网络事务平台。 |
| Caller / actor | Controller services through repository interfaces;C01-F21;C01-F22;C10-F06;C10-F05;C01-F26;C01-F13;C09-F02;C09-F03;C01-F14;C08-F06;C08-F07;C08-F01;C08-F02;C08-F04;C01-F40;C01-F42;C01-F44;C08-F05;C23-F03;C23-F08;C23-F11;C01-F50;C01-F52;C01-F55;C20-F01;C20-F07;C20-F08;C20-F11;C20-F12;C20-F13;C09-F05;C27-F05;C27-F06 |
| Calls |  |
| State / side effect | 仅操作本Function明确职责对应的领域状态或注入依赖；路径ownership见active_module_map。 本题复用原caller-owned DB事务runner，由C09-F02原子完成Client更新与Binding范围读取；standalone C01-F13也经本入口，不改runner。 #1962 F06持有一次Draft+全部Binding事务，任一后段写失败全部回滚；无重试/全局CAS。 C23-F03/F08新caller在同一个tx取得SQLite写权再读Client.GetTx/当时plan，分别原子merge或两cycle+progress+未确认result；后段真SQL失败全回滚。F11/manual/automatic成功写提交顺序，不加globalwriter/锁/retry，F12网络事务外。原Client B系列GET仍不调用此mutationrunner。 #2237 C27-F05另复用同库原WithTx只读事务，callback仅GetTx与encoding/json完整Draft，原错误rollback/cause保持；不改变事务算法、B GET/写入链或加写锁/retry。 #2239 C27-F06持有一次原同库WithTx：GetTx目标当前值→Version+1→原F03/SaveTx完整替换及读回；任一callback或commit失败原Rollback/cause，外层zero Draft，无嵌套事务/retry或新锁。 |
| Result / debug | 日志 tx_id 与耗时；Bconsumer失败保原errorcause，日志不替commit/持久收据事实。 |
| Minimal verification | 按本函数明确行为选择最小验证；无固定单元/集成数量、覆盖率或形式 Gate。 本题真实SQLite事务/冲突/关联读取与commit失败回滚/重开、HTTP精确PATCH及页面consumer；PM固定head生产证明见 docs/pm/PM04/workers/client-identity-update.md#pm独立验收与交付。 #2050当前B fixed真实normal生产入口、同库原子merge/clear-progress、取消wait及纯读/同DB-key新browser的定向材料与PM亲验取 docs/pm/PM10/workers/client-b-auto-cycle.md#pm独立验收与产品收口，原已验provider不重跑无关矩阵。 |
| Paths | internal/controller/store; migrations/controller;internal/controller/store/core/transactor.go;internal/controller/traffic/policy_service.go;internal/controller/traffic/schedule_client_cycles.go;internal/controller/store/traffic/client_cycle_test.go |
| Worker task | C01-F02;docs/pm/PM10/workers/client-b-auto-cycle.md;docs/pm/PM14/workers/draft-json-import.md |


## C01-F03 — `BackupControllerDB(dest)`

| Field | Current contract |
|---|---|
| Owner | PM00 / Controller Platform, Store Core & Task Runtime |
| Kind / points | repository / 2 |
| Responsibility | 生成一致性 SQLite 备份。 |
| Input | 目标文件 |
| Output | BackupInfo |
| Caller / actor | C27-F01 C27-F02 的 root PrepareSwitch 同样经原 backup.Controller 消费。 |
| Calls | — |
| State / side effect | 仅操作本Function明确职责对应的领域状态或注入依赖；路径ownership见active_module_map。 Controller整包导出与切换前一致原副本均由原backup.Controller直接注入本provider；在线backup算法/Artifact本义不变。 |
| Result / debug | DB_BACKUP_DONE |
| Minimal verification | 按本函数明确行为选择最小验证；无固定单元/集成数量、覆盖率或形式 Gate。 |
| Worker task | C01-F03;docs/pm/PM14/workers/controller-recovery.md |
| Paths | internal/controller/store; migrations/controller |

## C01-F04 — `RestoreControllerDB(src)`

| Field | Current contract |
|---|---|
| Owner | PM00 / Controller Platform, Store Core & Task Runtime |
| Kind / points | repository / 8 |
| Responsibility | store/core.RestoreControllerDB(livePath,candidatePath,retainedDir)保旧DB及sidecar并rename候选；RecoverControllerDB保失败文件并复制一致原副本。 |
| Input | 已预检且可由目标原key解密的candidatePath、目标livePath及本次唯一retainedDir；caller已排空所有holder并关闭旧DB。 |
| Output | error；成功仅表示旧main/WAL/SHM已保留、candidate rename安装。完整Task/重开结果由root返回。 |
| Caller / actor | C00-F06 / cmd/xpanel-controller.runController recovery continuation（真实直接caller） |
| Calls | — |
| State / side effect | provider不打开DB或构造/启动Controller。root另行Open/Health/migration及全依赖Build；安装/重开失败由root一次Recover/Open原副本并报告，同样无法重开则明确unavailable及原件位置。不覆盖旧原件，不混用旧WAL/SHM，不加自动retry/framework。 |
| Result / debug | provider返回原文件cause；root记录CONTROLLER_RECOVERY_INSTALLED/FAILED并保同Task与retained_copy。 |
| Minimal verification | 按本函数明确行为选择最小验证；无固定单元/集成数量、覆盖率或形式 Gate。 |
| Paths | internal/controller/store; migrations/controller;internal/controller/store/core/restore.go;cmd/xpanel-controller/main.go |
| Worker task | C01-F04;docs/pm/PM14/workers/controller-recovery.md |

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
| Responsibility | 插入节点记录。 附属CreateTx供F09→F01窄adapter，只原表插入/readback。 |
| Input | Node{ID,Alias,Host,SSHPort,CredentialID} #1995附属CreateTx使用caller-owned *sql.Tx，仍由原NodeCreator提供新ID/四字段，不复制source metadata。 |
| Output | Node{ID,Alias,Host,SSHPort,CredentialID,CreatedAt,UpdatedAt} 附属CreateTx同原Create返回实际数据库新时间/字段；失败zero Node、credential缺失/ID冲突/SQL cause保持。 |
| Caller / actor | C03-F01 |
| Calls | — |
| State / side effect | 仅操作本Function明确职责对应的领域状态或注入依赖；路径ownership见active_module_map。 CreateTx不拥有tx生命周期，复用原验证/SQL/credential dependency/时间/error；原Create一次WithTx保持，F05整体失败rollback。 |
| Result / debug | NODE_REPO_CREATE |
| Minimal verification | 按本函数明确行为选择最小验证；无固定单元/集成数量、覆盖率或形式 Gate。 #1995 PM独立26阶段fresh DB-key正常Nodes/原Xray Save/Clients显式已有GlobalClient/同DB-key新Controller-browser两P0身份Compile、新Node已写后真实SQL500全15表/schema零partial及显式retry；九Go包无skip、REST-page/TS/normalbuild均0；完整输入/oracle/实际命令与polling限制见 docs/pm/PM15/workers/node-clone.md 和原Issue1995/PR1996。不重验accepted历史网络矩阵。 |
| Paths | internal/controller/store;migrations/controller;internal/controller/store/nodes/clone_tx.go;internal/controller/app/node_clone_integration_test.go |
| Worker task | C01-F06;docs/pm/PM15/workers/node-clone.md |


## C01-F07 — `NodeRepo.Get(ctx, nodeID)`

| Field | Current contract |
|---|---|
| Owner | PM02 / Node Inventory, Credentials & Repositories |
| Kind / points | repository / 2 |
| Responsibility | 读取节点记录。 |
| Input | node_id #1995附属GetTx使用caller-owned *sql.Tx、原source NodeID纯读同表。 |
| Output | Node GetTx复用原scanner/时间decoder/error，missing真实NotFound/sql.ErrNoRows，失败zero Node。 |
| Caller / actor | C03-F02;C03-F04;C03-F09;C05-F02;C23-F01;C23-F04;C23-F06;C22-F03;C25-F02;C25-F05;C25-F06;C25-F07;C25-F03;C25-F11;C25-F08;C25-F09;C28-F03;C22-F06;C22-F07;C21-F02;C21-F05;C21-F07;C21-F08;C21-F09;C21-F10 |
| Calls | — |
| State / side effect | 仅操作本Function明确职责对应的领域状态或注入依赖；路径ownership见active_module_map。 GetTx只读已有Node，不复制secret/trust/计数，不拥有tx生命周期；原Get direct DB保持。 #2035 C25-F03只读取exact persisted Node，missing仍NotFound；不改Node/凭据/trust/配置。 #2044 C25-F08按原精确Node ID读取同库持久Node，缺失不创建Task；不写Node/信任/独立配置账本。 |
| Result / debug | NODE_REPO_GET |
| Minimal verification | 按本函数明确行为选择最小验证；无固定单元/集成数量、覆盖率或形式 Gate。 #1995 PM独立26阶段fresh DB-key正常Nodes/原Xray Save/Clients显式已有GlobalClient/同DB-key新Controller-browser两P0身份Compile、新Node已写后真实SQL500全15表/schema零partial及显式retry；九Go包无skip、REST-page/TS/normalbuild均0；完整输入/oracle/实际命令与polling限制见 docs/pm/PM15/workers/node-clone.md 和原Issue1995/PR1996。不重验accepted历史网络矩阵。 #2022准确三字段/202、真实apt/dpkg、SQL-SSE-Tasks/同DB-key重开、失败与不重放验证见 docs/pm/PM13/workers/kernel-install.md#pm-独立验收与收口。 #2024固定实现/最小Go-Web-REST/正常build及PM独立Bookworm50→47、新Node-DBkey生产SPA-HTTP-共享SSH实际成功/只读write2失败、SQL=SSE=DOM、同key新Controller-browser/17表-schema和远端字节保全见 docs/pm/PM13/workers/kernel-default.md#worker-交付与-pm-验收；原provider不重跑历史矩阵。 #2026 本题实现与正常System/一次Task-SSH、新boot及完整SystemInfo、有界unknown和同DB-key回看验证入口为 docs/pm/PM13/workers/node-reboot.md；原provider证明保持自身版本边界。 #2035 具体正常System/原Task-SSH/SQL-SSE-DOM与独立新输入/同DB-key新Controller-browser及保全证据见 docs/pm/PM13/workers/system-upgrade.md；旧provider证明按未改版本复用。 #2044有限网络调优原独立亲验按其版本复用，见docs/pm/PM13/workers/network-tuning.md#worker交付与pm独立亲验。#2046明确服务stop/包remove的固定实现、prepare与actual V3越界拒绝、真实combined success/prerm100 partial/实际中断unknown、正常SPA-Task-共享SSH及SQL-SSE-DOM/同DB-key重开不重放、完整中心与远端保全和资源退出，取docs/pm/PM13/workers/provider-cleanup.md#worker交付与pm独立亲验；不重跑旧七能力。 |
| Paths | internal/controller/store;migrations/controller;internal/controller/store/nodes/clone_tx.go;internal/controller/app/node_clone_integration_test.go |
| Worker task | C01-F07;docs/pm/PM15/workers/node-clone.md;docs/pm/PM13/workers/kernel-install.md;docs/pm/PM13/workers/kernel-default.md;docs/pm/PM13/workers/node-reboot.md;docs/pm/PM13/workers/network-tuning.md;docs/pm/PM13/workers/provider-cleanup.md |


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
| State / side effect | 在同一Node Update事务读取真实旧host/ssh_port并保存Node；实际地址变化时同事务将既有trust标为confirmed=false并递增trust_version，保旧endpoint/key/first_seen_at；alias或credential_id单独变化不改key信任。不得删旧trust行或地址回填假首次。Node service原成功后CloseConnection及close失败warning语义保持。 |
| Result / debug | NODE_REPO_UPDATE |
| Minimal verification | 按本函数明确行为选择最小验证；无固定单元/集成数量、覆盖率或形式 Gate。 |
| Worker task | docs/pm/PM02/workers/node-onboarding.md |

## C01-F09 — `NodeRepo.Delete(ctx, nodeID)`

| Field | Current contract |
|---|---|
| Owner | PM02 / Node Inventory, Credentials & Repositories |
| Kind / points | repository / 2 |
| Responsibility | 删除节点记录；原通用NodeRepo.Delete单SQL合同保持。附属受限DeleteUnused仅在同DB原tx确认目标存在且十类附属表（含node_observations及node_traffic_history）均无该node_id行后删唯一Node，不触发既有cascade。 |
| Input | ctx、原exact node_id；原通用Delete保持，受限入口使用同DB既有Repository/TxRunner，沿validNodeText，不trim或重建ID。 |
| Output | error；受限入口commit确定才nil，missing沿not-found/原cause，占用CodeConflict，SQL/tx/context cause保原错误链；通用Delete输出保持。 |
| Caller / actor | C03-F03 |
| Calls | — |
| State / side effect | 通用Delete在原tx做一参数化Node DELETE，原证据/方法/schema不改。受限DeleteUnused一次原WithTx内确认存在、检查十来源 node_drafts/node_revisions/node_client_bindings/node_ssh_host_keys/node_snapshots/node_quota_policies/client_contribution_watermarks/tasks/node_observations/node_traffic_history 任意node_id行均不存在、只删target Node一行；empty/disabled/zero/历史终态都拒绝。失败rollback无partial，不调用自开tx旧Delete、不开新DB/事务框架/依赖注册表。只保证同原tx内检查删除，不声明所有provider全局串行；credentials/Client/B/独立状态保持。 #2009交付时的八来源/ABORT证明保持原范围；#2011新增node_observations来源/FK证明，不重写旧验收。 #2065仅新增node_traffic_history任意行的同tx占用来源及FK RESTRICT；仅history引用也拒绝，原确认/冲突/common/genericDelete和历史验收不改，无历史级联清理。 本分支#2127新增hostnames/certificate_profiles任意Node引用与原十来源共十二项，同原DeleteUnused事务检查，不级联/清策略；原八/十来源证明保持原版本。 |
| Result / debug | 原NODE_REPO_DELETE与safe node_id/cause保持；#2009受限结果区分不存在、占用与SQL/tx失败，成功仅确定commit后报告，不泄漏SQL/凭据。 |
| Minimal verification | #2009已由同Role接续PM独立完整审fixed/provider/四source及派工前不同literal外部input/expected/oracle，用新DB-key-normalbinary亲跑正常embedded SPA/原HTTP/SQLite通过：40浏览器结果/19完整快照/15非空表全行列BLOB/fullschema，真实误建/Cancel零DELETE/exact单删同ID单字段与真list/emptyDraft-zeroA占用409/AFTER DELETE非FK先写后ABORT零partial原confirm显式恢复/同key新Controller-browser已删缺席及幸存控件回读。全schema33→34→33仅显式trigger，18完整相邻比较含两shutdown只准明确Node Create/Delete差量；11polling诊断与独立其它表0写分列，12正常命令及runner exit0。原五Go八guard逐表/真实事务及七Web REST-component-TS-normalbuild成功raw按未变产品复用，旧exit143原失败保留；typedtrust/Task/history仅保全交互，不新证SSH/Core/cache。完整外部输入/source/hash/命令与限制取 docs/pm/PM02/workers/unused-node-delete.md#pm-独立验收与收口。 |
| Paths | internal/controller/store; migrations/controller;internal/controller/store/nodes/delete_unused.go;internal/controller/store/nodes/delete_unused_test.go |
| Worker task | docs/pm/PM02/workers/c01-f09-node-repo-delete-407.md;docs/pm/PM02/workers/unused-node-delete.md;docs/pm/PM09/workers/node-latest-details.md;docs/pm/PM12/workers/node-certificate-autonomy.md |


## C01-F10 — `NodeRepo.List(ctx, filter)`

| Field | Current contract |
|---|---|
| Owner | PM02 / Node Inventory, Credentials & Repositories |
| Kind / points | repository / 2 |
| Responsibility | 查询节点列表。 |
| Input | NodeFilter |
| Output | []Node |
| Caller / actor | C03-F05;C22-F01;C28-F01;C04-F02 |
| Calls | — |
| State / side effect | 仅操作本Function明确职责对应的领域状态或注入依赖；路径ownership见active_module_map。 |
| Result / debug | NODE_REPO_LIST |
| Minimal verification | 按本函数明确行为选择最小验证；无固定单元/集成数量、覆盖率或形式 Gate。 |
| Paths | internal/controller/store; migrations/controller |
| Worker task | C01-F10 |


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
| Responsibility | 读取客户端。 仅给Bpolicy/cyclecaller提供真实身份读，reset/plan规则仍PM10。 |
| Input | client_id；Tx 入口显式接收 caller-owned *sql.Tx；C23-F03/F08明确同一个写tx核当前identity，cycle纯读仍保持原精确ID。 |
| Output | GlobalClient：真实 VLESSUUID/HY2Auth/独立 XrayUserStatIdentity；失败零值；missing身份与usage缺行不混淆，orphan retained B/history不能当currentClient。 |
| Caller / actor | C09-F02;C09-F08;C09-F11;C10-F06;C10-F05;C23-F03;C23-F05;C23-F08;C01-F13;C24-F01 |
| Calls |  |
| State / side effect | 原 Get/List 直接读 DB；Tx 入口只读传入 tx，不自开/结束事务。PM17/C10-F06 已在 #1263/#1264 实现同一短事务消费；错误零值/无 partial、原排序/NotFound/cause 不变。 本题C01-F13 UpdateTx在同tx GetTx真实readback，不改变原Get wire。 C24-F01 只读现 Client 用于存在性与源身份变化比较，不用当前新认证替换 applied 历史、不调用 setter。 新F03/F08消费原GetTx于已取得写权的同tx，不自开/结束tx、保存默认identity或做B副作用；候选/计划行存在不代替当前identity，身份删除保B/history但不继续automatic target。原GetTx/standaloneGet和NotFoundcause/零值wire保持。 |
| Result / debug | CLIENT_REPO_GET；currentidentity只读consumer，不从ledger空判缺失。 |
| Minimal verification | 真实 SQLite 单连接未提交 node/binding/credential/stat 读取及原直接读链兼容；见 PM04 workers/c01-f12-f18-tx-read.md。 本题真实SQLite事务/冲突/关联读取与commit失败回滚/重开、HTTP精确PATCH及页面consumer；PM固定head生产证明见 docs/pm/PM04/workers/client-identity-update.md#pm独立验收与交付。 #2050当前B fixed真实normal生产入口、同库原子merge/clear-progress、取消wait及纯读/同DB-key新browser的定向材料与PM亲验取 docs/pm/PM10/workers/client-b-auto-cycle.md#pm独立验收与产品收口，原已验provider不重跑无关矩阵。 |
| Paths | internal/controller/store/clients;internal/controller/store/clients/get.go |
| Worker task | C01-F12;docs/pm/PM10/workers/client-b-auto-cycle.md |

## C01-F13 — `ClientRepo.Update(ctx, client) / UpdateTx(ctx, tx, client)`

| Field | Current contract |
|---|---|
| Owner | PM04 / Clients, Node Bindings & Repositories |
| Kind / points | repository / 2 |
| Responsibility | 只更新name/email/vless_uuid/hy2_auth及repository UTC updated_at，按ID真实readback。 |
| Input | 完整GlobalClient；UpdateTx显式caller-owned *sql.Tx；ID是目标，caller stat/created_at/timestamps不写 |
| Output | 真实持久GlobalClient八字段；失败零值 |
| Caller / actor | C09-F02 |
| Calls | C01-F02;C01-F12 |
| State / side effect | standalone Update经现WithTx；UpdateTx只用传入tx，不自开/结束。稳定ID/stat/created_at保持；缺目标NotFound保sql.ErrNoRows，SQLite协议UNIQUE冲突为Conflict保driver cause；SQL/readback/commit失败回滚且结果零值，不upsert、不迁移、不改Binding/A/B/历史。 |
| Result / debug | CLIENT_REPO_UPDATE |
| Minimal verification | 本题真实SQLite事务/冲突/关联读取与commit失败回滚/重开、HTTP精确PATCH及页面consumer；PM固定head生产证明见 docs/pm/PM04/workers/client-identity-update.md#pm独立验收与交付。 |


## C01-F14 — `ClientRepo.Delete(ctx, clientID) / DeleteTx(ctx, tx, clientID)`

| Field | Current contract |
|---|---|
| Owner | PM04 / Clients, Node Bindings & Repositories |
| Kind / points | repository / 2 |
| Responsibility | 同库原子删除目标全局Client及其全部独立Binding。 |
| Input | 精确client_id；Tx入口显式caller-owned *sql.Tx |
| Output | error；成功commit后nil，缺目标NotFound/cause，任一失败不半删 |
| Caller / actor | C09-F03 |
| Calls | C01-F02 |
| State / side effect | standalone Delete经现注入TxRunner；DeleteTx只用传入tx，不新开/结束事务。先删目标全部node_client_bindings再删clients，零受影响身份行NotFound且保sql.ErrNoRows。现FK RESTRICT/schema保持；失败回滚，其他身份/Binding、Draft/applied、A/B/全部账本历史/raw不变；无SSH/F12/Push/Task。 |
| Result / debug | CLIENT_REPO_DELETE |
| Minimal verification | 本题最小同库原子删除/完整disabled节点范围/历史保全/实际SQL失败回滚、原Get/List/重开及原Compiler/显式Push与嵌入SPA证明见 docs/pm/PM04/workers/client-delete-workspace.md。 |
| Paths | internal/controller/store/clients/delete.go; internal/controller/store/clients/delete_test.go |
| Worker task | docs/pm/PM04/workers/client-delete-workspace.md |

## C01-F15 — `ClientRepo.List(ctx, filter)`

| Field | Current contract |
|---|---|
| Owner | PM04 / Clients, Node Bindings & Repositories |
| Kind / points | repository / 2 |
| Responsibility | 纯读同库所有全局Client，承接旧207有效列表行为并适配current八字段身份。 |
| Input | context.Context + ClientFilter{}（空seam，无业务filter/search/pagination） |
| Output | 完整八字段 []GlobalClient，按ID升序；空库non-nil空slice，失败nil且无partial |
| Caller / actor | C09-F12 |
| Calls | — |
| State / side effect | 直接QueryContext读取caller-owned已迁移DB的clients表，ORDER BY id ASC；八字段及RFC3339Nano/UTC时间沿现Get原样返回，不用TxRunner、不创建/写入身份、Binding、Draft、B或运行状态，无跨其他读取快照承诺。 |
| Result / debug | CLIENT_REPO_LIST；安全操作/阶段，原cause保留，错误无partial，不输出凭据 |
| Minimal verification | 真实Controller migrations/SQLite empty、不同ID八字段/UTC与Get一致、关闭重开及无写入通过；生产HTTP/嵌入SPA创建/刷新/重开/选择证据见[PM04 #1825独立验收](../pm/PM04/workers/client-list-workspace.md#pm独立验收与交付)。 |
| Paths | internal/controller/store/clients/global_list.go |
| Worker task | docs/pm/PM04/workers/client-list-workspace.md |


## C01-F16 — `ClientRepo.UpsertBinding(ctx, binding) / UpsertBindingTx(ctx, tx, binding)`

| Field | Current contract |
|---|---|
| Owner | PM04 / Clients, Node Bindings & Repositories |
| Kind / points | repository / 2 |
| Responsibility | 写入节点客户端绑定。 |
| Input | NodeClientBinding Tx变体接收caller-owned *sql.Tx。 |
| Output | NodeClientBinding |
| Caller / actor | C09-F04;C09-F05 |
| Calls | — |
| State / side effect | 仅操作本Function明确职责对应的领域状态或注入依赖；路径ownership见active_module_map。 原standalone校验顺序、依赖/callback检查、一次WithTx、node/client存在检查、完整数组/Enabled替换、CreatedAt保持与真实time/readback/error保留；Tx变体复用写体，仅用传入tx，不自开/提交/回滚。#1962由F08经绑定当前tx的原F04消费，合并不藏进provider。 #2218 F05先在同tx由F17核已有行并合并，再调用本原Tx入口；不把presence合并/缺行gate藏进完整assign provider。 |
| Result / debug | BINDING_REPO_UPSERT |
| Minimal verification | 按本函数明确行为选择最小验证；无固定单元/集成数量、覆盖率或形式 Gate。 原store回归与本次真实后段SQL失败回滚见 docs/pm/PM15/workers/cross-node-inbound-copy.md。 |


## C01-F17 — `ClientRepo.GetBinding(ctx, nodeID, clientID) / GetBindingTx(ctx, tx, nodeID, clientID)`

| Field | Current contract |
|---|---|
| Owner | PM04 / Clients, Node Bindings & Repositories |
| Kind / points | repository / 2 |
| Responsibility | 精确只读已有节点用户Binding，直接复用当前六字段SQL/scan/decoder；不读取或保存PM10独立额度策略。 |
| Input | ctx与精确非空无首尾空白node_id/client_id；standalone用caller DB，Tx变体只接收caller-owned *sql.Tx，不要求自有DB/runner。 |
| Output | 完整六字段NodeClientBinding：NodeID/ClientID/InboundIDs/Enabled/CreatedAt/UpdatedAt；保数组顺序/重复/空集与真实时间，缺行NotFound/sql.ErrNoRows cause，失败零实体。 |
| Caller / actor | C09-F05 |
| Calls | — |
| State / side effect | #2218冻结合同：GetBinding只读同caller DB；GetBindingTx只用传入tx，不访问自有DB、不创建/提交/回滚事务。缺exact pair不创建，query/scan/JSON/time/context错误保原DomainError/cause，完整独立身份/B/Draft及历史零写。C09-F05在同一短事务消费；实现/正常验收状态见docs/pm/PM04/workers/node-client-binding-patch.md。 |
| Result / debug | BINDING_REPO_GET |
| Minimal verification | 当前SQLite六字段独立DB/同Tx读、false/[]/有序重复数组、缺行不建和原query/decoder/cancel cause；同一局部保存正常证明见docs/pm/PM04/workers/node-client-binding-patch.md，不以probe代生产链。 |


## C01-F18 — `ClientRepo.ListBindingsByNode(ctx, nodeID) / ListBindingsByNodeTx(ctx, tx, nodeID)`

| Field | Current contract |
|---|---|
| Owner | PM04 / Clients, Node Bindings & Repositories |
| Kind / points | repository / 2 |
| Responsibility | 查询节点客户端绑定。 |
| Input | node_id；Tx 入口显式接收 caller-owned *sql.Tx |
| Output | []NodeClientBinding：client_id ASC，含 disabled，空 slice 非 nil，失败 nil |
| Caller / actor | C09-F08;C10-F06;C10-F05;C08-F06;C08-F04;C20-F01;C20-F08;C20-F12 |
| Calls | — |
| State / side effect | 原 Get/List 直接读 DB；Tx 入口只读传入 tx，不自开/结束事务。PM17/C10-F06 已在 #1263/#1264 实现同一短事务消费；错误零值/无 partial、原排序/NotFound/cause 不变。 #1962 F06同tx读取源/目标全部Binding含disabled；作为完整成员及ID占用依据。 #1990 C08-F04同caller-owned tx只读全部target Binding InboundIDs占用集合含disabled/悬空/重复，防新ID激活原关联；不读source成员/改变Enabled或调用writer，原顺序/错误/cause保持。 #1993 C08-F04 node同caller-owned tx只读全部target Binding并要求整个集合为空，disabled/空InboundIDs/悬空记录不可过滤；原reader/排序/NotFound/cause/owner及写侧不变，无source成员查询或Binding writer。 |
| Result / debug | BINDING_REPO_LIST_NODE |
| Minimal verification | 真实 SQLite 单连接未提交 node/binding/credential/stat 读取及原直接读链兼容；见 PM04 workers/c01-f12-f18-tx-read.md。 |
| Paths | internal/controller/store/clients |
| Worker task | C01-F18 |


## C01-F19 — `ClientRepo.ListBindingsByClient(ctx, clientID) / ListBindingsByClientTx(ctx, tx, clientID)`

| Field | Current contract |
|---|---|
| Owner | PM04 / Clients, Node Bindings & Repositories |
| Kind / points | repository / 2 |
| Responsibility | 查询已存在全局 Client 的完整节点绑定；不做资格过滤。 |
| Input | client_id；Tx入口显式caller-owned *sql.Tx |
| Output | []NodeClientBinding：node_id ASC，含 disabled；存在 Client 无绑定非 nil 空 slice；失败 nil |
| Caller / actor | C09-F03;C09-F07;C09-F02 |
| Calls | — |
| State / side effect | 原直接入口纯读clients/node_client_bindings，不经TxRunner；新Tx入口仅用传入tx，不自开/结束。原缺Client NotFound且保sql.ErrNoRows，查询/解码失败保cause且无partial，完整实体/node_id ASC/disabled/非nil空集保持，无migration或资格过滤。C09-F03在删除的同一短事务消费Tx入口，含disabled/完整范围；C09-F07真实调用原入口；C09-F02在更新的同一短事务消费Tx入口。 |
| Result / debug | BINDING_REPO_LIST_CLIENT |
| Minimal verification | 真实 Controller migrations + SQLite：完整字段/disabled/node_id 顺序/跨 Client 隔离、空/缺失、重开及只读；repository 定向测试。 本题真实SQLite事务/冲突/关联读取与commit失败回滚/重开、HTTP精确PATCH及页面consumer；PM固定head生产证明见 docs/pm/PM04/workers/client-identity-update.md#pm独立验收与交付。 本题最小同库原子删除/完整disabled节点范围/历史保全/实际SQL失败回滚、原Get/List/重开及原Compiler/显式Push与嵌入SPA证明见 docs/pm/PM04/workers/client-delete-workspace.md。 |


## C01-F20 — `ClientRepo.DeleteBinding(ctx, nodeID, clientID)`

| Field | Current contract |
|---|---|
| Owner | PM04 / Clients, Node Bindings & Repositories |
| Kind / points | repository / 2 |
| Responsibility | 持久删除精确(nodeID,clientID)的一条独立Binding，包括disabled/空入站；保全局身份、其他Binding及全部历史。 |
| Input | ctx context.Context、nodeID/clientID 原非空持久字符串；caller-owned 已迁移同一 DB。只用 DB，不要求 TxRunner。 |
| Output | error；单条 SQLite DELETE 成功提交才返回 nil。零行 NotFound/sql.ErrNoRows；空输入 Invalid，依赖缺失 Unavailable，SQL/RowsAffected 失败 Internal 且保 cause。 |
| Caller / actor | C09-F06 |
| Calls | — |
| State / side effect | 参数化 DELETE FROM node_client_bindings WHERE node_id = ? AND client_id = ?，单语句自动提交；不预读/trim/WithTx编排、不写Draft/applied/A-B/历史、不发SSH/F12/Task/Push。 |
| Result / debug | BINDING_REPO_DELETE；仅已提交的opaque node_id/client_id，不含凭据。 |
| Minimal verification | 本次精确双Node/其他Client、disabled/空Binding、错复合键/缺失、真实SQLite失败保全及同库重开；原Compiler与正常Controller嵌入SPA/原显式Push双官方Core证明见 docs/pm/PM04/workers/client-unassign-workspace.md#pm独立验收与交付。 |
| Paths | internal/controller/store/clients/delete_binding.go; internal/controller/store/clients/delete_binding_test.go |
| Worker task | docs/pm/PM04/workers/client-unassign-workspace.md |

## C01-F21 — `DraftRepo.GetOrCreate(ctx,nodeID) / GetTx(ctx,tx,nodeID)`

| Field | Current contract |
|---|---|
| Owner | PM17 / Drafts, Revisions & Configuration Workspace |
| Kind / points | repository / 2 |
| Responsibility | 单次 WithTx 读取或持久创建 typed Draft；命中保持内容、版本与原时间，失败零结果。 GetTx 复用同表/解码纯读，NotFound 不创建；不拥有事务生命周期。 GetOrCreateTx复用空Document/version1/原时间/decoder/error，仅caller tx；已有行不写。 |
| Input | nodeID；caller-owned DB 与同库 TxRunner；精确持久 Document 见 PM17 workers/c01-f21-persistent-draft.md；GetTx 使用 caller-owned *sql.Tx 纯读现有行；C10-F02消费GetOrCreate后自行递增版本，F21不更新已有行 #1995附属GetOrCreateTx(ctx,tx,newNodeID)只初始化本命令生成的新target；source仍pure GetTx，均同caller tx。 |
| Output | drafts.Draft{NodeID,Version,Document,CreatedAt,UpdatedAt,LastAppliedRevision}；Document保持typed配置/Core/RawPatch；新建版本1且last_applied_revision为空，已有标识来自持久行，不从保存或编译推断成功。 |
| Caller / actor | C10-F01;C10-F02;C10-F06;C10-F05;C08-F06;C08-F07;C08-F01;C08-F02;C08-F04;C08-F05;C20-F12;C21-F10;C27-F05;C27-F06 |
| Calls | C01-F02 |
| State / side effect | 仅新建 node_drafts 空态；生产 migration 2008；不实现 Save/Revision/预览/Push，不保存 PM04 身份或绑定副本。 GetTx 由 C10-F06 在同一短事务消费，不调用 GetOrCreate。 #1789前向2013新增last_applied_revision读字段；F21/GetTx不推进标识，不改变已有配置/版本/时间。 #1962 F06及其F02 adapter仅消费同tx GetTx，不初始化源/目标。 #1965 F07及原F02窄adapter直接同tx GetTx读最新保存源/目标，缺行不初始化，原standalone合同保持。 #1995 F05同tx source.GetTx→new target.GetOrCreateTx EmptyDocument/version1，missing source不补行，不调用带身份F01。初始化与随后F03完整Replace/可选A失败同tx零残留；原GetOrCreate自身WithTx/GetTx保持。 #2239 C27-F06只在同caller tx消费GetTx现有目标完整Draft；missing原NotFound且不调用GetOrCreate/GetOrCreateTx，不递增版本/写时间/身份。 |
| Result / debug | DRAFT_REPO_GET_OR_CREATE；GetTx: DRAFT_REPO_GET，not_found/sql.ErrNoRows 或 drafts.repo_get_failed/cause，错误零 Draft |
| Minimal verification | 按本函数明确行为选择最小验证；无固定单元/集成数量、覆盖率或形式 Gate。 #1995 PM独立26阶段fresh DB-key正常Nodes/原Xray Save/Clients显式已有GlobalClient/同DB-key新Controller-browser两P0身份Compile、新Node已写后真实SQL500全15表/schema零partial及显式retry；九Go包无skip、REST-page/TS/normalbuild均0；完整输入/oracle/实际命令与polling限制见 docs/pm/PM15/workers/node-clone.md 和原Issue1995/PR1996。不重验accepted历史网络矩阵。 |
| Paths | internal/controller/store;migrations/controller;internal/controller/store/drafts/get_or_create_tx.go;internal/controller/app/node_clone_integration_test.go |
| Worker task | C01-F21;docs/pm/PM15/workers/node-clone.md;docs/pm/PM14/workers/draft-json-import.md |


## C01-F22 — `DraftRepo.Save(ctx, input) / SaveTx(ctx, tx, input) (drafts.Draft,error)`

| Field | Current contract |
|---|---|
| Owner | PM17 / Drafts, Revisions & Configuration Workspace |
| Kind / points | repository / 2 |
| Responsibility | 保存可变 Draft。 原SaveTx为新NodeClone复用，不初始化、不自动递增caller Version。 |
| Input | 现有 typed drafts.Draft；caller Version 原值，Document schema/字段/patch 合同见 PM17 workers/c01-f22-save-draft.md；C10-F03 直接传入 caller 显式目标与版本；C10-F02传入读取版本+1及选择性修改后的完整Draft SaveTx显式caller-owned *sql.Tx。 #1995 F05经原F03和copyDraftTx传target新envelope/显式Version2/完整Document，仅caller tx。 |
| Output | 实际持久drafts.Draft，包含原last_applied_revision、数据库CreatedAt和本次UpdatedAt；NotFound不插入，失败零Draft并保cause，不递增版本或推进applied。 |
| Caller / actor | C10-F02;C10-F03 |
| Calls | C01-F02 |
| State / side effect | 单次WithTx更新caller Version/Document及编辑时间并读回；忽略caller LastAppliedRevision，保持库内原标识。已确认applied只由F26更新，保存不推进/清空标识，不覆盖PM04身份或PM10状态。 SaveTx复用原编码/写体/时间/readback/error，只操作传入tx；生命周期由Copy caller负责。原standalone校验及一次WithTx保持。 #1995 samecaller tx附属F21已初始化new target，原F03→SaveTx完整Replace/readback；生命周期由F05拥有，失败Node/Draft/A整体rollback；旧standalone保持。 #2239 C27-F06通过原F03的importDraftTx.Save→SaveTx一次UPDATE/readback；caller已读目标并显式Version+1/全Document，F22仍保原CreatedAt/applied并生成UpdatedAt，missing不插入，原standalone/事务/编码规则不变。 |
| Result / debug | DRAFT_REPO_SAVE |
| Minimal verification | 按本函数明确行为选择最小验证；无固定单元/集成数量、覆盖率或形式 Gate。 原store回归及Copy真实后段Binding失败Draft零残留见 docs/pm/PM15/workers/cross-node-inbound-copy.md。 #1995 PM独立26阶段fresh DB-key正常Nodes/原Xray Save/Clients显式已有GlobalClient/同DB-key新Controller-browser两P0身份Compile、新Node已写后真实SQL500全15表/schema零partial及显式retry；九Go包无skip、REST-page/TS/normalbuild均0；完整输入/oracle/实际命令与polling限制见 docs/pm/PM15/workers/node-clone.md 和原Issue1995/PR1996。不重验accepted历史网络矩阵。 |
| Paths | internal/controller/store; migrations/controller |
| Worker task | C01-F22;docs/pm/PM15/workers/node-clone.md;docs/pm/PM14/workers/draft-json-import.md |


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


## C01-F24 — `GetRevision(ctx context.Context, revisionID string) (drafts.NodeRevision,error)`

| Field | Current contract |
|---|---|
| Owner | PM17 / Drafts, Revisions & Configuration Workspace |
| Kind / points | repository / 2 |
| Responsibility | 按ID读取原不可变Frozen；不使用当前配置/身份重编译或补全。实现/消费合同见PM17 #1837。 |
| Input | 显式revisionID；caller-owned DB，纯读不要求TxRunner |
| Output | 原typed NodeRevision{RevisionID,Frozen,CreatedAt}；UseNumber保Config/Compiled.JSON/RawPatch；CreatedAt解析为UTC；失败零结果 |
| Caller / actor | C10-F07;C10-F09;C19-F07;C19-F08;C10-F06 |
| Calls | — |
| State / side effect | 直接SELECT node_revisions，不走WithTx、不初始化/写Draft/身份/Binding/revision/applied/Task；missing保sql.ErrNoRows cause；持久Node/Frozen一致性、SQL/解码/时间失败不伪空历史。 |
| Result / debug | REVISION_REPO_GET；invalid/NotFound/unavailable沿现合同，SQL/解码/时间私有码drafts.revision_repo_get_failed；保cause且无凭据诊断。 |
| Minimal verification | 真实production migration/CompileFrozen→F08→GetRevision/reopen保持原来源/身份/Compiled与UTC、大数；纯读/missing cause/no-Tx及实际HTTP/Web消费，见PM17 #1837。 |


## C01-F25 — `ListRevisions(ctx context.Context,nodeID string) ([]drafts.NodeRevision,error)`

| Field | Current contract |
|---|---|
| Owner | PM17 / Drafts, Revisions & Configuration Workspace |
| Kind / points | repository / 2 |
| Responsibility | 按Node纯读不可变历史；复用现Frozen解码/Node一致性与UTC，不重编译或补当前身份；承接旧213适用纯读成果，不合旧revision_number/opaque payload栈。 |
| Input | 明确ctx/nodeID；caller-owned已迁移DB，无TxRunner要求；生产2009 node_revisions原typed Frozen。 |
| Output | 原typed []NodeRevision，CreatedAt真实UTC；CreatedAt降序、同时间RevisionID升序稳定排序；真实空[]，失败零集合/无partial。 |
| Caller / actor | C10-F11 |
| Calls | — |
| State / side effect | 直接SELECT node_revisions，原revision_id/node_id/frozen/created_at；不初始化/保存Draft，不写revision/身份/Binding/applied/策略/账本/Task，无缓存或新schema。 |
| Result / debug | REVISION_REPO_LIST；invalid/unavailable沿现边界；SQL/scan/解码/时间/iteration错误drafts.revision_repo_list_failed，保cause且不回显配置/凭据。 |
| Minimal verification | 本能力真实Controller/production migrations/SQLite两历史过滤/稳定排序/empty[]/原Frozen与重开、错误无partial/纯读及public安全投影；最小证据见PM17 revision-restore任务。 |
| Paths | internal/controller/store/drafts/list_revisions.go; internal/controller/store/drafts/list_revisions_test.go |
| Worker task | docs/pm/PM17/workers/revision-restore.md |

## C01-F26 — `DraftRepo.SetAppliedRevision(ctx, nodeID, revisionID)`

| Field | Current contract |
|---|---|
| Owner | PM17 / Drafts, Revisions & Configuration Workspace |
| Kind / points | repository / 2 |
| Responsibility | 独立持久化中心已确认应用标识，不覆盖之后的新编辑。 |
| Input | ctx、nodeID、revisionID；caller已校验本次整体成功回包或本次可信当前确认，revision仍须持久且归属该Node。 |
| Output | error；成功后Draft.last_applied_revision可由既有GET Draft读取。 |
| Caller / actor | C19-F06 |
| Calls | C01-F02 |
| State / side effect | 同事务读取node_revisions归属并仅UPDATE node_drafts.last_applied_revision；不改Document/version/CreatedAt/UpdatedAt、策略/计数/raw，不由repo推断Node成功。2013前向迁移保留既有身份，旧行初始标识为空。 本题不改repository实现，成功证据判定归C19-F06；不由旧行/持久confirmation推断当前Node。 |
| Result / debug | REVISION_REPO_SET_APPLIED；缺revision/Draft为NotFound，异Node为Invalid；SQL/事务cause保留。 |
| Minimal verification | #1789真实SQLite的保存不推进、后续编辑→SetAppliedRevision→重开读取、保存保标识与异Node拒绝；完整生产Push/applied证据归PM07任务和PR #1790。 |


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
| State / side effect | 仅操作本Function明确职责对应的领域状态或注入依赖；路径ownership见active_module_map。 Controller恢复另用独立CarryControllerRestore精确插入本次running receipt，保ID/created_at；generic Create仍只接受原初始queued及重设时间，不以放宽Create替代receipt。 |
| Result / debug | TASK_REPO_CREATE |
| Minimal verification | 按本函数明确行为选择最小验证；无固定单元/集成数量、覆盖率或形式 Gate。 |
| Paths | internal/controller/store; migrations/controller;internal/controller/store/tasks/recovery.go |
| Worker task | C01-F27;docs/pm/PM14/workers/controller-recovery.md |

## C01-F28 — `TaskRepo.Get(ctx, taskID)`

| Field | Current contract |
|---|---|
| Owner | PM00 / Controller Platform, Store Core & Task Runtime |
| Kind / points | repository / 2 |
| Responsibility | 读取任务。 |
| Input | task_id |
| Output | Task |
| Caller / actor | C06-F03;C06-F07;C06-F08;C06-F10;C26-F09;C07-F09;C02-F05 |
| Calls | — |
| State / side effect | 仅操作本Function明确职责对应的领域状态或注入依赖；路径ownership见active_module_map。 |
| Result / debug | TASK_REPO_GET |
| Minimal verification | 按本函数明确行为选择最小验证；无固定单元/集成数量、覆盖率或形式 Gate。 #2018 PM独立预先输入/新DB-key正常executable与embedded SPA、真实SSH/CLI/UDS/Agent/Core成败、SQL后缀/分页/读错恢复/同库重开及GET零写零SSH通过；命令与原件见 docs/pm/PM00/workers/task-feedback.md#pm独立验收。 |
| Worker task | C01-F28;docs/pm/PM00/workers/task-feedback.md |

## C01-F29 — `TaskRepo.UpdateStatus / UpdatePayload / SetPhase`

| Field | Current contract |
|---|---|
| Owner | PM00 / Controller Platform, Store Core & Task Runtime |
| Kind / points | repository / 2 |
| Responsibility | 持久Task状态与必要安全领域结果，公共九字段不变。 |
| Input | runner-owned状态/phase/progress；或domain-owned安全JSON结果/phase/progress。 SetPhase(ctx,taskID,phase,progress)保原始整数。 |
| Output | UpdateStatus返回完整Task；UpdatePayload返回error并保持原status。 SetPhase返回error。 |
| Caller / actor | C06-F03;C06-F04;C06-F07;C19-F04;C07-F09;C25-F02;C25-F05;C25-F06;C25-F07;C25-F03;C25-F11;C25-F08;C25-F09;C21-F06;C21-F07;C21-F08;C21-F03;C21-F04 |
| Calls | — |
| State / side effect | UpdateStatus原事务语义保留；本轮UpdatePayload仅UPDATE已有任务的payload/phase/progress/updated_at，缺行NotFound，不写配置/凭据或Task日志。 #2018附属SetPhase仅UPDATE已有Task的phase/progress/updated_at，保status/payload/身份/created_at；缺行NotFound，事务失败保cause。 #2022本域沿原UpdatePayload/UpdateStatus保存准确安装观察、真实exit或null与恢复unknown；不改repository写入范围或终态映射。 #2024原接口保存准确默认selection、prepare/write/generate/readback阶段退出或null及before/after观察；恢复保已录事实，无repository语义或公共状态修改。 #2026 原接口持久命令accepted/failed/unknown、真实exit/null、前后boot/完整或部分SystemInfo和阶段；恢复只分类保原事实，repository语义不变。 #2035 C25-F03在mutation前保完整before，随后保真实mode/exit与after/changes/kernel提示；最后结果/log尝试先于runner终态，旧未完只unknown分类，不改repository原写语义。 本题原接口保存command、真实exit/null与输出完整性；恢复仅unknown分类，末次result/log尝试先于runner终态，原repository范围/状态语义不变。 原UpdatePayload持久node.network.tuning/node.provider.cleanup各实际阶段progress0、完整applied/completed才100，保存settings或selection/snapshot、exit/null、before/after_stop/after、完整动作/stages/file事实；known失败/partial/unknown不伪造原子提交或成功，Start仅分类保已有事实，repository语义保持。 正常DNS沿原接口按检查/mutation/readback/complete保安全事实；前置写库失败零CF mutation，CF变化与中心持久失败分别成立，保最后已录阶段；不增repository语义、Task wire或DNS镜像。 |
| Result / debug | TASK_REPO_STATUS |
| Minimal verification | #1789真实SQLite/Task HTTP消费整体成功、partial/recovery与unknown观察；shutdown持久收尾定向验证。 #2018 PM独立预先输入/新DB-key正常executable与embedded SPA、真实SSH/CLI/UDS/Agent/Core成败、SQL后缀/分页/读错恢复/同库重开及GET零写零SSH通过；命令与原件见 docs/pm/PM00/workers/task-feedback.md#pm独立验收。 #2022准确三字段/202、真实apt/dpkg、SQL-SSE-Tasks/同DB-key重开、失败与不重放验证见 docs/pm/PM13/workers/kernel-install.md#pm-独立验收与收口。 #2024固定实现/最小Go-Web-REST/正常build及PM独立Bookworm50→47、新Node-DBkey生产SPA-HTTP-共享SSH实际成功/只读write2失败、SQL=SSE=DOM、同key新Controller-browser/17表-schema和远端字节保全见 docs/pm/PM13/workers/kernel-default.md#worker-交付与-pm-验收；原provider不重跑历史矩阵。 #2026 本题实现与正常System/一次Task-SSH、新boot及完整SystemInfo、有界unknown和同DB-key回看验证入口为 docs/pm/PM13/workers/node-reboot.md；原provider证明保持自身版本边界。 #2035 具体正常System/原Task-SSH/SQL-SSE-DOM与独立新输入/同DB-key新Controller-browser及保全证据见 docs/pm/PM13/workers/system-upgrade.md；旧provider证明按未改版本复用。 #2044有限网络调优原独立亲验按其版本复用，见docs/pm/PM13/workers/network-tuning.md#worker交付与pm独立亲验。#2046明确服务stop/包remove的固定实现、prepare与actual V3越界拒绝、真实combined success/prerm100 partial/实际中断unknown、正常SPA-Task-共享SSH及SQL-SSE-DOM/同DB-key重开不重放、完整中心与远端保全和资源退出，取docs/pm/PM13/workers/provider-cleanup.md#worker交付与pm独立亲验；不重跑旧七能力。 |
| Paths | internal/controller/store; migrations/controller;internal/controller/store/tasks/update_phase.go |
| Worker task | C01-F29;docs/pm/PM00/workers/task-feedback.md;docs/pm/PM13/workers/kernel-install.md;docs/pm/PM13/workers/kernel-default.md;docs/pm/PM13/workers/node-reboot.md;docs/pm/PM13/workers/network-tuning.md;docs/pm/PM13/workers/provider-cleanup.md;docs/pm/PM12/workers/cloudflare-dns-records.md |

## C01-F30 — `TaskRepo.AppendLog(ctx, log)`

| Field | Current contract |
|---|---|
| Owner | PM00 / Controller Platform, Store Core & Task Runtime |
| Kind / points | repository / 2 |
| Responsibility | 在caller-owned SQLite短事务追加有序持久日志。 |
| Input | TaskLog{task_id,sequence,stream,source,message,created_at}；调用者只给ID/stream/source/message，UTF-8 message≤4096bytes |
| Output | 已提交的Task内int64 sequence,error；失败sequence=0 |
| Caller / actor | C06-F05 |
| Calls | — |
| State / side effect | 首句INSERT SELECT MAX(sequence)+1 RETURNING在原WithTx内原子分配Task内sequence，repo生成UTC；缺Task NotFound，失败回滚不回假sequence。合法stream stdout/stderr/system，source仅task.runner/node.push/node.apt.update/node.kernel.install/node.kernel.default/node.reboot/node.system.upgrade/node.custom.command/node.network.tuning/node.provider.cleanup，UTF8记录≤4096。producer经原Feedback按序追加，后块失败保已提交partial；原sequence/UTC/事务语义不变。runner/Push仅安全system；原System操作保各自输出处理，本题custom command保合法原文本与普通URI、非法byte表示由领域producer负责，不复制认证profile/凭据或任意SSH诊断，不新增日志平台。 网络调优/组件清理各用固定合法source，仍由原C06-F05唯一写入；字段、序号、大小、UTC与append-only保持。 |
| Result / debug | tasks.repo_append_log_failed保原cause；invalid/not_found/unavailable明确返回 |
| Minimal verification | 按本函数明确行为选择最小验证；无固定单元/集成数量、覆盖率或形式 Gate。 #2018 PM独立预先输入/新DB-key正常executable与embedded SPA、真实SSH/CLI/UDS/Agent/Core成败、SQL后缀/分页/读错恢复/同库重开及GET零写零SSH通过；命令与原件见 docs/pm/PM00/workers/task-feedback.md#pm独立验收。 #2020实际消费者与PM本人新输入/DB-key正常Controller/SPA→真实Debian/SSH→Task/kernel、同库重开和保全证据见 docs/pm/PM13/workers/apt-update.md#pm独立验收与交付。 #2022准确三字段/202、真实apt/dpkg、SQL-SSE-Tasks/同DB-key重开、失败与不重放验证见 docs/pm/PM13/workers/kernel-install.md#pm-独立验收与收口。 #2024固定实现/最小Go-Web-REST/正常build及PM独立Bookworm50→47、新Node-DBkey生产SPA-HTTP-共享SSH实际成功/只读write2失败、SQL=SSE=DOM、同key新Controller-browser/17表-schema和远端字节保全见 docs/pm/PM13/workers/kernel-default.md#worker-交付与-pm-验收；原provider不重跑历史矩阵。 #2026 本题实现与正常System/一次Task-SSH、新boot及完整SystemInfo、有界unknown和同DB-key回看验证入口为 docs/pm/PM13/workers/node-reboot.md；原provider证明保持自身版本边界。 #2035 具体正常System/原Task-SSH/SQL-SSE-DOM与独立新输入/同DB-key新Controller-browser及保全证据见 docs/pm/PM13/workers/system-upgrade.md；旧provider证明按未改版本复用。 #2044有限网络调优原独立亲验按其版本复用，见docs/pm/PM13/workers/network-tuning.md#worker交付与pm独立亲验。#2046明确服务stop/包remove的固定实现、prepare与actual V3越界拒绝、真实combined success/prerm100 partial/实际中断unknown、正常SPA-Task-共享SSH及SQL-SSE-DOM/同DB-key重开不重放、完整中心与远端保全和资源退出，取docs/pm/PM13/workers/provider-cleanup.md#worker交付与pm独立亲验；不重跑旧七能力。 |
| Paths | internal/controller/store; migrations/controller;internal/controller/store/tasks/logs.go |
| Worker task | C01-F30;docs/pm/PM00/workers/task-feedback.md;docs/pm/PM13/workers/apt-update.md;docs/pm/PM13/workers/kernel-install.md;docs/pm/PM13/workers/kernel-default.md;docs/pm/PM13/workers/node-reboot.md;docs/pm/PM13/workers/network-tuning.md;docs/pm/PM13/workers/provider-cleanup.md |

## C01-F31 — `TaskRepo.ListLogs(ctx, taskID, after)`

| Field | Current contract |
|---|---|
| Owner | PM00 / Controller Platform, Store Core & Task Runtime |
| Kind / points | repository / 2 |
| Responsibility | 短查询读取持久日志后缀。 |
| Input | 精确task_id；非负int64 after |
| Output | 按sequence升序且sequence>after的[]TaskLog，最多256条；旧存在Task无记录返回[] |
| Caller / actor | C02-F05 |
| Calls | — |
| State / side effect | 先核原Task存在，缺失NotFound；每次读完释放rows，不持事务等待producer、不写库/SSH。query/scan/time/rows失败保cause。 #2020同原GET/events/Tasks按精确ID消费本库node.apt.update六字段双流/阶段，source/stream/sequence/message/UTC时间原样读取；provider查询语义不变。 #2022同原GET/events/Tasks消费本库node.kernel.install六字段真实双流/阶段，精确ID/后缀与读零写零SSH保持。 #2024同原GET/events/Tasks消费node.kernel.default六字段真实双流与阶段；精确ID/后缀及读零写零SSH保持。 #2026 原GET/events/Tasks按精确ID只读本库node.reboot日志，真实stream/source/sequence/message/UTC保持，零SSH/零写/不重放。 #2035 原GET/events/Tasks精确ID只读node.system.upgrade六字段原日志，零SSH/零写/不重放，provider查询语义保持。 |
| Result / debug | tasks.repo_list_logs_failed；读取失败不回空成功 |
| Minimal verification | 按本函数明确行为选择最小验证；无固定单元/集成数量、覆盖率或形式 Gate。 #2018 PM独立预先输入/新DB-key正常executable与embedded SPA、真实SSH/CLI/UDS/Agent/Core成败、SQL后缀/分页/读错恢复/同库重开及GET零写零SSH通过；命令与原件见 docs/pm/PM00/workers/task-feedback.md#pm独立验收。 #2020实际消费者与PM本人新输入/DB-key正常Controller/SPA→真实Debian/SSH→Task/kernel、同库重开和保全证据见 docs/pm/PM13/workers/apt-update.md#pm独立验收与交付。 #2022准确三字段/202、真实apt/dpkg、SQL-SSE-Tasks/同DB-key重开、失败与不重放验证见 docs/pm/PM13/workers/kernel-install.md#pm-独立验收与收口。 #2024固定实现/最小Go-Web-REST/正常build及PM独立Bookworm50→47、新Node-DBkey生产SPA-HTTP-共享SSH实际成功/只读write2失败、SQL=SSE=DOM、同key新Controller-browser/17表-schema和远端字节保全见 docs/pm/PM13/workers/kernel-default.md#worker-交付与-pm-验收；原provider不重跑历史矩阵。 #2026 本题实现与正常System/一次Task-SSH、新boot及完整SystemInfo、有界unknown和同DB-key回看验证入口为 docs/pm/PM13/workers/node-reboot.md；原provider证明保持自身版本边界。 #2035 具体正常System/原Task-SSH/SQL-SSE-DOM与独立新输入/同DB-key新Controller-browser及保全证据见 docs/pm/PM13/workers/system-upgrade.md；旧provider证明按未改版本复用。 |
| Paths | internal/controller/store; migrations/controller;internal/controller/store/tasks/logs.go |
| Worker task | C01-F31;docs/pm/PM00/workers/task-feedback.md;docs/pm/PM13/workers/apt-update.md;docs/pm/PM13/workers/kernel-install.md;docs/pm/PM13/workers/kernel-default.md;docs/pm/PM13/workers/node-reboot.md |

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
| Caller / actor | C06-F09;C19-F04;C07-F09;C25-F02;C25-F05;C25-F06;C25-F07;C25-F03;C25-F11;C25-F08;C25-F09;C21-F06 |
| Calls | — |
| State / side effect | 仅操作本Function明确职责对应的领域状态或注入依赖；路径ownership见active_module_map。 #2022由C25-F05按kind=node.kernel.install读取旧记录，仅本域分类queued/running不重放；仓储查询语义不变。 #2024本域在Dispatcher Start前原List(kind=node.kernel.default)取旧任务分类，不重放；本repository读侧保持。 #2026 C25-F07在唯一Dispatcher.Start之前原List(kind=node.reboot)读取旧任务，仅分类本kind queued/running，provider纯读语义不变。 #2035 C25-F03在同一Dispatcher.Start前原List(kind=node.system.upgrade)读取旧queued/running仅分类，不授予SSH执行，本repository纯读语义保持。 C25-F08/F09各按node.network.tuning/node.provider.cleanup读取旧Task，只分类本kind queued/running并保已知事实；repository纯读，不从payload恢复执行授权或连SSH。 |
| Result / debug | TASK_REPO_LIST |
| Minimal verification | 按本函数明确行为选择最小验证；无固定单元/集成数量、覆盖率或形式 Gate。 #2022准确三字段/202、真实apt/dpkg、SQL-SSE-Tasks/同DB-key重开、失败与不重放验证见 docs/pm/PM13/workers/kernel-install.md#pm-独立验收与收口。 #2024固定实现/最小Go-Web-REST/正常build及PM独立Bookworm50→47、新Node-DBkey生产SPA-HTTP-共享SSH实际成功/只读write2失败、SQL=SSE=DOM、同key新Controller-browser/17表-schema和远端字节保全见 docs/pm/PM13/workers/kernel-default.md#worker-交付与-pm-验收；原provider不重跑历史矩阵。 #2026 本题实现与正常System/一次Task-SSH、新boot及完整SystemInfo、有界unknown和同DB-key回看验证入口为 docs/pm/PM13/workers/node-reboot.md；原provider证明保持自身版本边界。 #2035 具体正常System/原Task-SSH/SQL-SSE-DOM与独立新输入/同DB-key新Controller-browser及保全证据见 docs/pm/PM13/workers/system-upgrade.md；旧provider证明按未改版本复用。 #2044有限网络调优原独立亲验按其版本复用，见docs/pm/PM13/workers/network-tuning.md#worker交付与pm独立亲验。#2046明确服务stop/包remove的固定实现、prepare与actual V3越界拒绝、真实combined success/prerm100 partial/实际中断unknown、正常SPA-Task-共享SSH及SQL-SSE-DOM/同DB-key重开不重放、完整中心与远端保全和资源退出，取docs/pm/PM13/workers/provider-cleanup.md#worker交付与pm独立亲验；不重跑旧七能力。 |
| Worker task | C01-F34;docs/pm/PM13/workers/kernel-install.md;docs/pm/PM13/workers/kernel-default.md;docs/pm/PM13/workers/node-reboot.md;docs/pm/PM13/workers/network-tuning.md;docs/pm/PM13/workers/provider-cleanup.md |
| Paths | internal/controller/store; migrations/controller |

## C01-F35 — `SnapshotRepo.UpsertLatest(ctx,snapshot) / UpsertObservation(ctx,observation)`

| Field | Current contract |
|---|---|
| Owner | PM09 / Telemetry, Events & Dashboard Read Models |
| Kind / points | repository / 2 |
| Responsibility | 保留原三字段readiness；附属入口保存每Node最近完整原stdout与中心收到时间。 |
| Input | caller DB/原Transactor；原readiness NodeSnapshot，或SavedNodeObservation{NodeID,ReceivedAt,Raw} |
| Output | error（保SQLite/tx cause） |
| Caller / actor | C22-F04;C22-F02 |
| Calls | — |
| State / side effect | 原2007 node_snapshots/UpsertLatest合同保持；3007/create_node_observations新增NodeID PK/FK RESTRICT、received_at UTC RFC3339Nano、raw BLOB。UpsertObservation使用同DB原tx替换单行，旧收到时间不覆盖新记录，SQL失败保旧raw/time。完整观察和F11提交/F12同步分阶段，不推导ready/applied。新表纳入原DeleteUnused同tx引用保护；不存history或建立第二账本。 #2056独立ManagementHealthWriter经可信AgentHealth调用原UpsertLatest；未知删除该Node旧readiness而非写offline，独立于traffic/raw失败。3009 node_proxy_probes按Node+Inbound持久显式选择/version/next_due/attempt/result，版本及attempt匹配阻断迟到覆盖；附属选择GET不执行网络。 #2075独立online段自然随原完整raw保存/读取，由现Node详情/同份Dashboard安全consumer解码；原SQL/provider签名、readiness与最近接收时间排序保持，无新存储或writer。 |
| Result / debug | 数据库cause原样包装；CONTROLLER_OBSERVATION_SAVE由PollNode记录。 |
| Minimal verification | 真实采集原stdout与BLOB/原parser DeepEqual；新保存SQL ABORT保旧raw/time及原F11-F12事实；较旧收到时间不覆盖；迁移原数据/幂等；新来源DeleteUnused与FK。 #2056公共seam/真实双入口/Task/纯读/重开及发行证据见 docs/pm/PM09/workers/node-health-probe.md。 |
| Worker task | C01-F35;docs/pm/PM09/workers/node-latest-details.md;docs/pm/PM09/workers/node-health-probe.md |

## C01-F36 — `SnapshotRepo.GetLatest(ctx,nodeID) / GetObservation(ctx,nodeID)`

| Field | Current contract |
|---|---|
| Owner | PM09 / Telemetry, Events & Dashboard Read Models |
| Kind / points | repository / 2 |
| Responsibility | 分别读取原三字段readiness和最近完整观察，不混同来源。 |
| Input | caller DB、ctx、exact nodeID |
| Output | 原readiness或*SavedNodeObservation；新记录缺失nil，真实查询/时间解析失败error |
| Caller / actor | C03-F04;C28-F01 |
| Calls | — |
| State / side effect | 原GetLatest/90秒可信readiness provider保持；附属GetObservation只读同库node_observations的NodeID/ReceivedAt/原Raw。查询缺行与SQL/时间解析错不同，不写入/采集/入账/同步。HTTP安全视图由telemetry原parser投影，不对外原raw。 #2075独立online段自然随原完整raw保存/读取，由现Node详情/同份Dashboard安全consumer解码；原SQL/provider签名、readiness与最近接收时间排序保持，无新存储或writer。 |
| Result / debug | 不新增mutation；保原query/时间parse cause。 |
| Minimal verification | 正常同DB-key重开读取原raw/time；GET全库零写、零SSH；真实查询/损坏raw失败保安全HTTP500。 |
| Paths | internal/controller/store/snapshots/observation.go;internal/controller/telemetry/observation_view.go;internal/controller/app/node_detail_integration_test.go |
| Worker task | C01-F36;docs/pm/PM09/workers/node-latest-details.md |


## C01-F37 — `SnapshotRepo.InsertTrafficSample(ctx, SavedNodeObservation)`

| Field | Current contract |
|---|---|
| Owner | PM09 / Telemetry, Events & Dashboard Read Models |
| Kind / points | repository / 2 |
| Responsibility | 追加真实Node接收观察完整raw原件，供Node计量及system/Xray范围安全consumer复用；原writer/阶段不变，不是区间消费或B账本。 |
| Input | 同caller-owned DB；SavedNodeObservation{NodeID,ReceivedAt,Raw}，由原共用PollNode通过完整目标校验后交同次真实接收值，单条SQLite INSERT原子追加。 |
| Output | error；成功追加独立sample_id，SQL/tx失败保此前历史及原cause。 |
| Caller / actor | C22-F02 |
| Calls | — |
| State / side effect | 3010/create_node_traffic_history在同库新增sample_id INTEGER PRIMARY KEY AUTOINCREMENT、node_id FK RESTRICT、固定宽度UTC九位received_at及raw BLOB，索引(node_id,received_at,sample_id)。每轮真实接收追加，重复累计/旧row时间仍是新观察；不以request_id去重，不从latest回填。原F11/F12/latest/health各自独立，历史写失败不撤销原成功；无TTL/删除/rollup/缓存。任意历史行加入DeleteUnused原同tx第十引用来源。 |
| Result / debug | CONTROLLER_TRAFFIC_HISTORY_SAVE由C22-F02保存阶段记录node_id/received_at/saved；repository保真实SQL cause，无raw或任意内部错误公开。 |
| Minimal verification | 原共用polling/真实SQLite追加与阶段反证、原F11重复不重计、迁移重开/第十引用和正常Statistics消费；最小材料及PM本人不同输入亲验见 docs/pm/PM09/workers/node-traffic-history.md。 |
| Worker task | docs/pm/PM09/workers/node-traffic-history.md;docs/pm/PM09/workers/node-resource-history.md |
| Paths | internal/controller/store/snapshots/traffic_history.go;internal/controller/store/snapshots/traffic_history_test.go;internal/controller/telemetry/traffic_history.go;migrations/controller/snapshots/migrations.go |

## C01-F38 — `SnapshotRepo.QueryTraffic(ctx, nodeID, TrafficRange) (TrafficPage, error)`

| Field | Current contract |
|---|---|
| Owner | PM09 / Telemetry, Events & Dashboard Read Models |
| Kind / points | repository / 2 |
| Responsibility | 同库完整Node接收原件的范围纯读，现供Node计量、client/inbound/outbound与system/Xray安全历史consumer；不另建类型历史表或采集。 #2077 xray_online附属consumer复用同份原件，不改本方法签名/算法。 |
| Input | exact nodeID；UTC [from,to)、limit1..500、初页最大sample_id上界及可空最后(received_at,sample_id)位置，续页固定相同上界/范围。 |
| Output | 按真实received_at/sample_id升序的有界原件页、稳定位置/上界与真实还有后页事实；正常空与SQL/时间错误分开。 |
| Caller / actor | C22-F06;C22-F07;C28-F03 |
| Calls | — |
| State / side effect | 纯读同库node_traffic_history；固定宽度UTC九位时间存/查统一正规化，严格[from,to)，不依赖变长RFC3339Nano字典序。初页取最大sample_id，所有续页上界固定，以最后时间/ID严格keyset、limit+1判下一页；不静默截断为全范围。相同原值/同时间的不同ID均保留；无采集/SSH/Task/写入/去重/补零/聚合。C28-F03消费Node计量及client/inbound/outbound原行，C22-F06/F07消费system/Xray及附属xray_online；每种resource经原parser/完整目标关联后安全投影，三scope经原parser/完整目标关联/方向安全投影消费，不按当前Binding过滤；中央B范围由PM10同tx正新增历史独立供C28-F03消费，不从本raw重建。 |
| Result / debug | QueryTraffic纯读并保原query/时间parse cause，不新增mutation或事件。 |
| Minimal verification | 真实SQLite纳秒/相等时刻稳定ID、范围边界/固定上界keyset/重开及安全API和正常页面续读；见 docs/pm/PM09/workers/node-traffic-history.md。 系统/Xray沿同一未改QueryTraffic原件的安全范围API/正常Statistics及PM独立亲验见 docs/pm/PM09/workers/node-resource-history.md。 三scope沿未改原件页的安全范围/真实续页及正常consumer证明见docs/pm/PM09/workers/node-scope-history.md；原签名/算法不变。 #2077在线身份的原raw/安全投影/真实resource分页、正常Statistics及不同预选新DB-key的PM本人亲验入口为 docs/pm/PM09/workers/node-online-history.md；本方法未改，不重跑旧存储全矩阵。 |
| Worker task | docs/pm/PM09/workers/node-traffic-history.md;docs/pm/PM09/workers/node-resource-history.md;docs/pm/PM09/workers/node-scope-history.md;docs/pm/PM09/workers/node-online-history.md |
| Paths | internal/controller/store/snapshots/traffic_history.go;internal/controller/store/snapshots/traffic_history_test.go;internal/controller/telemetry/traffic_history.go |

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


## C01-F40 — `TemplateRepo.Create(ctx,template) / CreateTx(ctx,tx,template)`

| Field | Current contract |
|---|---|
| Owner | PM15 / Reuse, Static Export & Template Repository |
| Kind / points | repository / 2 |
| Responsibility | 持久创建一份模板定义及独立opaque payload；caller-owned CreateTx复用原事务。 |
| Input | templates.Template{ID,Name,opaque Payload,CreatedAt,UpdatedAt}；payload存当前typed schema/type/version/source version-time/outbound，仓储不解释配置 |
| Output | 实际insert/readback Template，真实创建/更新时间；失败零值/cause |
| Caller / actor | C08-F01 |
| Calls | C01-F02 |
| State / side effect | standalone一次WithTx，CreateTx不拥有tx生命周期；ID唯一/duplicate CONFLICT，名称不唯一；3006/create_templates精确原SQL，模板版本及typed/source载体放原payload；不写Draft/身份/实例。 |
| Result / debug | 无新增仓储事件；不回显payload/凭据，失败零结果保原domain/cause |
| Minimal verification | #1988相关Go六包/REST-page/TypeScript/normal embedded build均0；PM独立新p2正常Controller/SQLite/SPA亲验CRUD/v1-v2独立、SQL保存失败零data回滚、原控件Save/新进程新browser重开Compile/显式route/15表非零其他状态保持exit0。精确输入/命令与证据见唯一任务；未重跑旧accepted网络矩阵。 |
| Paths | internal/controller/store/templates/repository.go;internal/controller/store/templates/repository_test.go;migrations/controller/templates/migrations.go;migrations/controller/templates/migrations_test.go |
| Worker task | docs/pm/PM15/workers/outbound-templates.md |


## C01-F41 — `TemplateRepo.Get(ctx,templateID) / GetTx(ctx,tx,templateID)`

| Field | Current contract |
|---|---|
| Owner | PM15 / Reuse, Static Export & Template Repository |
| Kind / points | repository / 2 |
| Responsibility | 读取实际当前模板行；GetTx复用同表/decoder，供版本更新和实例化在原事务读取。 |
| Input | template_id；GetTx使用caller-owned *sql.Tx |
| Output | 真实当前Template/独立opaque Payload；缺失NOT_FOUND/零值/cause |
| Caller / actor | C08-F04;C08-F11;C08-F02 |
| Calls | — |
| State / side effect | 纯读不初始化、不改version/time；GetTx不拥有事务生命周期；payload克隆、不记录配置或认证。 |
| Result / debug | 无新增仓储事件；不回显payload/凭据，失败零结果保原domain/cause |
| Minimal verification | #1988相关Go六包/REST-page/TypeScript/normal embedded build均0；PM独立新p2正常Controller/SQLite/SPA亲验CRUD/v1-v2独立、SQL保存失败零data回滚、原控件Save/新进程新browser重开Compile/显式route/15表非零其他状态保持exit0。精确输入/命令与证据见唯一任务；未重跑旧accepted网络矩阵。 |
| Paths | internal/controller/store/templates/repository.go;internal/controller/store/templates/repository_test.go;migrations/controller/templates/migrations.go;migrations/controller/templates/migrations_test.go |
| Worker task | docs/pm/PM15/workers/outbound-templates.md |


## C01-F42 — `TemplateRepo.Update(ctx,template) / UpdateTx(ctx,tx,template)`

| Field | Current contract |
|---|---|
| Owner | PM15 / Reuse, Static Export & Template Repository |
| Kind / points | repository / 2 |
| Responsibility | 更新模板定义的opaque当前payload，版本业务由C08-F02负责；caller-owned UpdateTx复用原事务。 |
| Input | templates.Template{ID,Name,opaque Payload,CreatedAt,UpdatedAt}；payload存当前typed schema/type/version/source version-time/outbound，仓储不解释配置 |
| Output | 实际update/readback Template，保原ID/CreatedAt，真实UpdatedAt；失败零值/cause |
| Caller / actor | C08-F02 |
| Calls | C01-F02 |
| State / side effect | standalone一次WithTx、UpdateTx不另开tx；缺行NOT_FOUND不插入，保created_at/ID；只改name/payload/updated_at，不改任何已实例化Draft。 |
| Result / debug | 无新增仓储事件；不回显payload/凭据，失败零结果保原domain/cause |
| Minimal verification | #1988相关Go六包/REST-page/TypeScript/normal embedded build均0；PM独立新p2正常Controller/SQLite/SPA亲验CRUD/v1-v2独立、SQL保存失败零data回滚、原控件Save/新进程新browser重开Compile/显式route/15表非零其他状态保持exit0。精确输入/命令与证据见唯一任务；未重跑旧accepted网络矩阵。 |
| Paths | internal/controller/store/templates/repository.go;internal/controller/store/templates/repository_test.go;migrations/controller/templates/migrations.go;migrations/controller/templates/migrations_test.go |
| Worker task | docs/pm/PM15/workers/outbound-templates.md |


## C01-F43 — `TemplateRepo.List(ctx,filter)`

| Field | Current contract |
|---|---|
| Owner | PM15 / Reuse, Static Export & Template Repository |
| Kind / points | repository / 2 |
| Responsibility | 读取真实模板定义列表，不解释typed payload或制造假成功。 |
| Input | TemplateFilter{}，本期无筛选/query |
| Output | 按ID升序实际[]Template，空[]；各Payload独立；错误无partial/cause |
| Caller / actor | C08-F10 |
| Calls | — |
| State / side effect | 纯读templates表，ID升序/空[]，不初始化/改时间/version/Draft/身份。 |
| Result / debug | 无新增仓储事件；不回显payload/凭据，失败零结果保原domain/cause |
| Minimal verification | #1988相关Go六包/REST-page/TypeScript/normal embedded build均0；PM独立新p2正常Controller/SQLite/SPA亲验CRUD/v1-v2独立、SQL保存失败零data回滚、原控件Save/新进程新browser重开Compile/显式route/15表非零其他状态保持exit0。精确输入/命令与证据见唯一任务；未重跑旧accepted网络矩阵。 |
| Paths | internal/controller/store/templates/repository.go;internal/controller/store/templates/repository_test.go;migrations/controller/templates/migrations.go;migrations/controller/templates/migrations_test.go |
| Worker task | docs/pm/PM15/workers/outbound-templates.md |


## C01-F44 — `TemplateRepo.Delete(ctx,templateID)`

| Field | Current contract |
|---|---|
| Owner | PM15 / Reuse, Static Export & Template Repository |
| Kind / points | repository / 2 |
| Responsibility | 显式删除一行模板定义。 |
| Input | template_id |
| Output | error；缺行NOT_FOUND，失败保cause |
| Caller / actor | C08-F03 |
| Calls | C01-F02 |
| State / side effect | 一次WithTx仅删除templates对应行；缺行NOT_FOUND，不删除或修改已有实例/Draft/身份，无级联/自动Push。 |
| Result / debug | 无新增仓储事件；不回显payload/凭据，失败零结果保原domain/cause |
| Minimal verification | #1988相关Go六包/REST-page/TypeScript/normal embedded build均0；PM独立新p2正常Controller/SQLite/SPA亲验CRUD/v1-v2独立、SQL保存失败零data回滚、原控件Save/新进程新browser重开Compile/显式route/15表非零其他状态保持exit0。精确输入/命令与证据见唯一任务；未重跑旧accepted网络矩阵。 |
| Paths | internal/controller/store/templates/repository.go;internal/controller/store/templates/repository_test.go;migrations/controller/templates/migrations.go;migrations/controller/templates/migrations_test.go |
| Worker task | docs/pm/PM15/workers/outbound-templates.md |


## C01-F45 — `RelayRepo.Create(ctx, ...) / CreateTx(ctx, suppliedTx, ...)`

| Field | Current contract |
|---|---|
| Owner | PM11 / Encrypted Relay & Repository |
| Kind / points | repository / 2 |
| Responsibility | 直接移植五旧PR累积原仓储Create SQL/错误处理，增加supplied-tx适配供同库双端保存。 |
| Input | RelayLink含独立Node对和opaque私有payload；Tx变体明确接收caller-owned *sql.Tx。 |
| Output | RelayLink, error |
| Caller / actor | C20-F01 |
| Calls | — |
| State / side effect | 原事务/SQL身份及错误语义保留；Tx适配只绑定既有caller Tx，不Begin/Commit/Rollback嵌套事务。前向3014仅建relay_links，旧3007保持；opaque payload不作为普通Client表。 |
| Result / debug | RELAY_REPO_CREATE；真实SQL/cause保持，Get/Update/Delete缺失及冲突沿原语义。 |
| Minimal verification | 按本函数明确行为选择最小验证；无固定单元/集成数量、覆盖率或形式 Gate。 |


## C01-F46 — `RelayRepo.Get(ctx, ...) / GetTx(ctx, suppliedTx, ...)`

| Field | Current contract |
|---|---|
| Owner | PM11 / Encrypted Relay & Repository |
| Kind / points | repository / 2 |
| Responsibility | 直接移植五旧PR累积原仓储Get SQL/错误处理，增加supplied-tx适配供同库双端保存。 |
| Input | relay_id；Tx变体明确接收caller-owned *sql.Tx。 |
| Output | RelayLink, error |
| Caller / actor | C20-F07;C20-F08;C20-F12;C20-F13 |
| Calls | — |
| State / side effect | 原事务/SQL身份及错误语义保留；Tx适配只绑定既有caller Tx，不Begin/Commit/Rollback嵌套事务。前向3014仅建relay_links，旧3007保持；opaque payload不作为普通Client表。 |
| Result / debug | RELAY_REPO_GET；真实SQL/cause保持，Get/Update/Delete缺失及冲突沿原语义。 |
| Minimal verification | 按本函数明确行为选择最小验证；无固定单元/集成数量、覆盖率或形式 Gate。 |


## C01-F47 — `RelayRepo.Update(ctx, ...) / UpdateTx(ctx, suppliedTx, ...)`

| Field | Current contract |
|---|---|
| Owner | PM11 / Encrypted Relay & Repository |
| Kind / points | repository / 2 |
| Responsibility | 直接移植五旧PR累积原仓储Update SQL/错误处理，增加supplied-tx适配供同库双端保存。 |
| Input | 既有RelayLink含稳定ID/创建时间和新payload；Tx变体明确接收caller-owned *sql.Tx。 |
| Output | RelayLink, error |
| Caller / actor | C20-F07 |
| Calls | — |
| State / side effect | 原事务/SQL身份及错误语义保留；Tx适配只绑定既有caller Tx，不Begin/Commit/Rollback嵌套事务。前向3014仅建relay_links，旧3007保持；opaque payload不作为普通Client表。 |
| Result / debug | RELAY_REPO_UPDATE；真实SQL/cause保持，Get/Update/Delete缺失及冲突沿原语义。 |
| Minimal verification | 按本函数明确行为选择最小验证；无固定单元/集成数量、覆盖率或形式 Gate。 |


## C01-F48 — `RelayRepo.List(ctx, ...) / ListTx(ctx, suppliedTx, ...)`

| Field | Current contract |
|---|---|
| Owner | PM11 / Encrypted Relay & Repository |
| Kind / points | repository / 2 |
| Responsibility | 直接移植五旧PR累积原仓储List SQL/错误处理，增加supplied-tx适配供同库双端保存。 |
| Input | RelayFilter可选source/landing Node；Tx变体明确接收caller-owned *sql.Tx。 |
| Output | []RelayLink, error |
| Caller / actor | C20-F01;C20-F11;C20-F12 |
| Calls | — |
| State / side effect | 原事务/SQL身份及错误语义保留；Tx适配只绑定既有caller Tx，不Begin/Commit/Rollback嵌套事务。前向3014仅建relay_links，旧3007保持；opaque payload不作为普通Client表。 |
| Result / debug | RELAY_REPO_LIST；真实SQL/cause保持，Get/Update/Delete缺失及冲突沿原语义。 |
| Minimal verification | 按本函数明确行为选择最小验证；无固定单元/集成数量、覆盖率或形式 Gate。 |


## C01-F49 — `RelayRepo.Delete(ctx, ...) / DeleteTx(ctx, suppliedTx, ...)`

| Field | Current contract |
|---|---|
| Owner | PM11 / Encrypted Relay & Repository |
| Kind / points | repository / 2 |
| Responsibility | 直接移植五旧PR累积原仓储Delete SQL/错误处理，增加supplied-tx适配供同库双端保存。 |
| Input | relay_id；Tx变体明确接收caller-owned *sql.Tx。 |
| Output | error |
| Caller / actor | C20-F08 |
| Calls | — |
| State / side effect | 原事务/SQL身份及错误语义保留；Tx适配只绑定既有caller Tx，不Begin/Commit/Rollback嵌套事务。前向3014仅建relay_links，旧3007保持；opaque payload不作为普通Client表。 |
| Result / debug | RELAY_REPO_DELETE；真实SQL/cause保持，Get/Update/Delete缺失及冲突沿原语义。 |
| Minimal verification | 按本函数明确行为选择最小验证；无固定单元/集成数量、覆盖率或形式 Gate。 |


## C01-F50 — `cloudflare.Repository.CreateProvider(ctx, certificates.Provider)`

| Field | Current contract |
|---|---|
| Owner | PM12 / Domain, Cloudflare & Certificate Autonomy |
| Kind / points | repository / 2 |
| Responsibility | 参数化插入typed CF provider，时间取本次UTC。 |
| Input | caller context、ID/name/zone_id/已加密 EncryptedToken |
| Output | (certificates.Provider,error) |
| Caller / actor | C21-F01 |
| Calls | C01-F02 |
| State / side effect | 同caller WithTx插入且重复ID不覆盖；不负责加密，密文只供内部service，HTTP不直接返回。 |
| Result / debug | 无独立event；typed store error保原SQL cause，不输出密文/secret。 |
| Minimal verification | TestCertificatesNormalSaveReadAndInterruptedTask：正常HTTP保存/安全列表/真实filter/同DB-key重开/Node引用；旧仓储参数SQL按原来源适配。 |
| Paths | internal/controller/store/cloudflare/repository.go; migrations/controller/certificates/migrations.go |
| Worker task | docs/pm/PM12/workers/node-certificate-autonomy.md |

## C01-F51 — `cloudflare.Repository.ListProviders(ctx) / GetProvider(ctx,id)`

| Field | Current contract |
|---|---|
| Owner | PM12 / Domain, Cloudflare & Certificate Autonomy |
| Kind / points | repository / 2 |
| Responsibility | 有序列表或精确读取内部provider。 |
| Input | caller context；Get用精确provider ID |
| Output | ([]certificates.Provider,error) / (certificates.Provider,error) |
| Caller / actor | C21-F12;C21-F02;C21-F05;C21-F07;C21-F08;C21-F03;C21-F04 |
| Calls | — |
| State / side effect | ID顺序/非nil空集合；Get缺失NotFound；内部含EncryptedToken，只经Service安全投影。 |
| Result / debug | 无独立event；typed store error保原SQL cause，不输出密文/secret。 |
| Minimal verification | TestCertificatesNormalSaveReadAndInterruptedTask：正常HTTP保存/安全列表/真实filter/同DB-key重开/Node引用；旧仓储参数SQL按原来源适配。 |
| Paths | internal/controller/store/cloudflare/repository.go; migrations/controller/certificates/migrations.go |
| Worker task | docs/pm/PM12/workers/node-certificate-autonomy.md |

## C01-F52 — `cloudflare.Repository.CreateHostname(ctx, certificates.Hostname)`

| Field | Current contract |
|---|---|
| Owner | PM12 / Domain, Cloudflare & Certificate Autonomy |
| Kind / points | repository / 2 |
| Responsibility | 插入typed hostname与Node/provider关系。 |
| Input | ID/node_id/provider_id/fqdn |
| Output | (certificates.Hostname,error) |
| Caller / actor | C21-F02 |
| Calls | C01-F02 |
| State / side effect | 同caller WithTx/参数SQL/UTC；新3012 FK RESTRICT，重复ID不覆盖；不创建A/AAAA或proxy记录。 |
| Result / debug | 无独立event；typed store error保原SQL cause，不输出密文/secret。 |
| Minimal verification | TestCertificatesNormalSaveReadAndInterruptedTask：正常HTTP保存/安全列表/真实filter/同DB-key重开/Node引用；旧仓储参数SQL按原来源适配。 |
| Paths | internal/controller/store/cloudflare/repository.go; migrations/controller/certificates/migrations.go |
| Worker task | docs/pm/PM12/workers/node-certificate-autonomy.md |

## C01-F53 — `CloudflareRepo.UpdateHostname(ctx, hostname)`

| Field | Current contract |
|---|---|
| Owner | PM12 / Domain, Cloudflare & Certificate Autonomy |
| Kind / points | repository / 2 |
| Responsibility | Update hostname. |
| Input | Hostname |
| Output | Hostname |
| Caller / actor | — |
| Calls | — |
| State / side effect | 仅操作本Function明确职责对应的领域状态或注入依赖；路径ownership见active_module_map。 |
| Result / debug | CF_REPO_HOSTNAME_UPDATE |
| Minimal verification | 按本函数明确行为选择最小验证；无固定单元/集成数量、覆盖率或形式 Gate。 |


## C01-F54 — `cloudflare.Repository.ListHostnames(ctx,filter) / GetHostname(ctx,id)`

| Field | Current contract |
|---|---|
| Owner | PM12 / Domain, Cloudflare & Certificate Autonomy |
| Kind / points | repository / 2 |
| Responsibility | 按真实Node/provider过滤或精确读hostname。 |
| Input | HostnameFilter{NodeID,ProviderID}；Get精确hostname ID |
| Output | ([]certificates.Hostname,error) / (certificates.Hostname,error) |
| Caller / actor | C21-F13;C21-F05;C21-F07;C21-F08;C21-F03;C21-F04;C21-F10 |
| Calls | — |
| State / side effect | 两个非空filter在SQL实际生效，ID有序，空非nil；Get缺失NotFound，不执行DNS。 |
| Result / debug | 无独立event；typed store error保原SQL cause，不输出密文/secret。 |
| Minimal verification | TestCertificatesNormalSaveReadAndInterruptedTask：正常HTTP保存/安全列表/真实filter/同DB-key重开/Node引用；旧仓储参数SQL按原来源适配。 |
| Paths | internal/controller/store/cloudflare/repository.go; migrations/controller/certificates/migrations.go |
| Worker task | docs/pm/PM12/workers/node-certificate-autonomy.md |

## C01-F55 — `certificates.Repository.CreateProfile(ctx, domain.Profile)`

| Field | Current contract |
|---|---|
| Owner | PM12 / Domain, Cloudflare & Certificate Autonomy |
| Kind / points | repository / 2 |
| Responsibility | 持久化明确Node DNS-01 profile。 |
| Input | typed name/hostname_id/node_id/ca_directory/optional account_email/固定certificate_path与private_key_path |
| Output | (domain.Profile,error) |
| Caller / actor | C21-F05 |
| Calls | C01-F02 |
| State / side effect | 同caller WithTx/参数SQL/UTC，重复不覆盖；3013复合FK固定hostname与Node归属，email nullable；不存token/key。 |
| Result / debug | 无独立event；typed store error保原SQL cause，不输出密文/secret。 |
| Minimal verification | TestCertificatesNormalSaveReadAndInterruptedTask：正常HTTP保存/安全列表/真实filter/同DB-key重开/Node引用；旧仓储参数SQL按原来源适配。 |
| Paths | internal/controller/store/certificates/repository.go; migrations/controller/certificates/migrations.go |
| Worker task | docs/pm/PM12/workers/node-certificate-autonomy.md |

## C01-F56 — `certificates.Repository.ListProfiles(ctx,nodeID) / GetProfile(ctx,id)`

| Field | Current contract |
|---|---|
| Owner | PM12 / Domain, Cloudflare & Certificate Autonomy |
| Kind / points | repository / 2 |
| Responsibility | 有序读取已保存profile或精确执行输入。 |
| Input | 明确nodeID过滤；Get精确profile ID |
| Output | ([]domain.Profile,error) / (domain.Profile,error) |
| Caller / actor | C21-F14;C21-F07;C21-F08;C21-F09;C21-F10 |
| Calls | — |
| State / side effect | Node filter实际生效，非nil空集合；Get缺失NotFound；保optional email/null及固定路径，不执行Node。 |
| Result / debug | 无独立event；typed store error保原SQL cause，不输出密文/secret。 |
| Minimal verification | TestCertificatesNormalSaveReadAndInterruptedTask：正常HTTP保存/安全列表/真实filter/同DB-key重开/Node引用；旧仓储参数SQL按原来源适配。 |
| Paths | internal/controller/store/certificates/repository.go; migrations/controller/certificates/migrations.go |
| Worker task | docs/pm/PM12/workers/node-certificate-autonomy.md |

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
| Responsibility | #2293 唯一附属只读 GET `/api/v1/nodes/{id}/core/installed` 经原 Services.CoreVersions，不另造handler Function 或库存。 #2147 注册两附属WARP POST并调C13-F13，不另造handler ID或把账户网络塞builder； 注册 `/api/v1` 和 SPA。 #1988薄注册既定六模板API，DTO/副作用归PM15。 #1995薄adapter route注册，不执行分步Node/Draft/A提交。 本题只注册ClientCycleReader薄GET，并承载原B policy fixedpresence，无router业务执行。 #2065 Node history与#2069三scope history附属GET→C28-F03；当前mode仍原C23-F01纯getter，无新Function。 新附属client-history GET仅薄注册/运输。 #2077原resource-history附属adapter按xray_online分派C22-F07，不新增endpoint或业务层。 三Controller恢复route由原recovery adapter消费同一RecoveryService；BuildRouter只注册，运行请求才调用领域入口。 |
| Input | #2201复用原Services.Certificates附属POST /api/v1/nodes/{id}/cfxhttp-preset，无新root依赖；body与完整DTO见 docs/pm/PM12/workers/cfxhttp-preset.md。 #2147 Services注入真实PM05 WARP参数provider，附属POST generate {} / import三非空string，null/unknown/error精确合同见 docs/pm/PM16/workers/warp-wizard.md； Service 集合，含已构造的 httpapi/drafts.DraftReader、DraftPatcher、DraftCompiler、DraftValidator 与 SPA handler；#1789 NodePusher注入真实Push service。 新增Services.NodeHostKeyConfirmer，来自PM02确认service与同源PM03观察seam。 Services.ClientListReader来自同库Client列表服务。 Services.ClientTrafficReader由同库ClientRepository与原ContributionRepository构造。 Services.ClientTrafficResetter由同库reset/Task/F12构造。 Services.NodeTrafficReader由同NodeRepo/SSH与原parser适配构造，Services.NodeTrafficResetter复用现Task/Dispatcher。 Services.ClientUpdater来自同库ClientUpdater。 Services.ClientDeleter来自同库原子删除service。 Services.DraftDiffer来自同库DiffService(previewService,draftRepository)。 Services.RevisionLister/DraftResetter来自现同DB历史列表/Document恢复服务。 #1852 Services.ClientUnassigner来自原同库F06。 Services.RealityKeyPairGenerator为无输入security.KeyPair函数，由C00-F04绑定真实provider。 Services.RealityShortIDGenerator为无输入string/error函数，由C00-F04绑定真实provider。 #1965 Services.OutboundCopier来自现同DB/transactor/DraftRepo。 本次注入同库 static exporter，注册 subscriptions/export。 #1986已注册附属POST /api/v1/subscriptions/export/all-clients→NewAllClientsHandler(Services.AllClientsExporter)，production route_count44→45；原路由/common/SPA保持，同实例/实际路由及PM独立新p2正常Controller/SQLite/原Push/SPA同ZIP原文件消费已通过。 #1988六template capability来自同DB/同TemplateService。 #1995 Services.NodeCloner真实注入，原planned source clone route落生产。 #2009 Services.NodeDeleter来自C00-F04同DB受限service，bodyless path adapter不DecodeJSON。 #2016同callerDB的原ClientNodeReader、纯ClientEligibilityService与共享原安全NodeDetailReader构造ClientObservationReader。 #2022 Services.KernelInstaller来自同库KernelInstallService；同一KernelListReader继续供C02-F50。 #2024 Services.KernelDefaultReader/Setter复用C25-F06；附属同路径GET无body/query、POST恰entry_id/snapshot两required非null string。 #2026 Services.NodeRebooter由同库root真实注入。 Services.NetworkTuner/ProviderCleaner来自同库各service；router仅传输严格唯一preset或cleanup GET准确service/package query、POST services/packages/snapshot。 Services.ClientCycleReader由同库B pure projection构造，原ClientPolicyService消费reset_policy presence。 #2065同库Node history纯reader，由C00-F04构造注入。 #2067/#2069 Services.NodeResourceHistoryReader/NodeScopeHistoryReader来自同DB资源/三scope安全范围reader。 新Services.ClientTrafficHistoryReader来自同DB C28-F03安全范围投影。 #2077复用原Services.NodeResourceHistoryReader同对象附属GetXrayOnlineHistory，无新root注入或route。 #2165 同caller DB/codec/Task/单Dispatcher/shared SSH装配固定Core支持/官方观察/安装provider，真实handler由Services注入。 Services.ClientSyncReader来自本代同DB纯reader。 Services.NodeDD为实际DD service。 #2204复用Services.Certificates原实例附属POST nodes/{id}/inbounds/{inbound_id}/hostname-binding，hostname_id/profile_id/certificate_index见 docs/pm/PM12/workers/hostname-binding.md。 #2235 从 `Services.CommandPresets` 注册 `/api/v1/system/command-presets` 的 GET/POST 和 `/{id}` 的 PUT/DELETE。 #2243沿#2237 Services.DraftExporter注入，原GET /nodes/{id}/draft/export精确path ID、可选唯一format=json或yaml、空body；无query默认JSON。 #2239/#2246原Services.DraftImporter与recovery.NewDraftImportHandler不变；POST /api/v1/nodes/{id}/draft/import仅精确path/no-query，原File bytes默认common.DecodeJSON/单值1MiB；只有MIME解析后的application/yaml（参数沿成熟解析）走成熟Node→原完整typed Draft/单doc EOF/同一次原输入1MiB，其余Content-Type保持原JSON行为。 #2308/#2309 注册 POST /api/v1/nodes/{id}/management/update，严格接受唯一字段 node_release 与精确管理用途标签。 |
| Output | #2201原common 200/no-store/request_id返回CFXHTTPPreset完整typed Add值，保存源缺失/关联无效/服务缺失保实际错误。 #2147 两附属POST原common200 no-store {account,wireguard}；输入400/上游安全503/内部原500，无持久/Task/SSH/Apply。接线后按实际router count维护； http.Handler；原已注册 routes 保持，本次 POST /api/v1/subscriptions/export 落真实路由后 production route_count=44。 #1986已注册附属POST /api/v1/subscriptions/export/all-clients→NewAllClientsHandler(Services.AllClientsExporter)，production route_count44→45；原路由/common/SPA保持，同实例/实际路由及PM独立新p2正常Controller/SQLite/原Push/SPA同ZIP原文件消费已通过。 #1988真实六路由GET/POST templates、GET/PATCH/DELETE templates/{id}、POST templates/{id}/instantiate，production route_count45→51。 #1995 POST /api/v1/nodes/{id}/clone→C02-F16→F05，生产route_count从51到52。 #2009新增DELETE /api/v1/nodes/{id}→C02-F12，真实生产route_count52→53；原52routes/SPA保持。 #2016 Services.ClientObservationReader附属只读能力；GET /api/v1/clients/{id}/observation→C02-F40附属handler，production route_count54→55。 #2022既定POST /api/v1/nodes/{id}/system/kernel/install落生产，route_count57→58。 #2024 default GET真实KernelDefaultState200，POST原202queued九字段Task；总route_count60。 #2026 原planned POST /api/v1/nodes/{id}/system/reboot实际注册C02-F52，原route_count60→61。 原planned tuning POST与附属services/remove GET/POST均注册真实薄adapter；prepare200 CleanupPlan、remove原common202/no-store九字段queued Task，该片route_count=65，其余API/SPA保持。 #2050唯一attached bodyless GET /api/v1/clients/{id}/traffic/cycle→C02-F40 ClientCycleHandler.HandleGetClientCycle(w,r)，production route_count65→66；原所有API/SPA与Taskwire保持。 #2065附属GET /api/v1/nodes/{id}/traffic-history沿原common/no-store返回安全历史页，原API/SPA保持。 #2067附属bodyless resource-history GET保持；#2069附属bodyless GET /api/v1/nodes/{id}/scope-history，scope=client\|inbound\|outbound，经C28-F03返回安全范围原行页。 附属bodyless GET /api/v1/traffic/client-history→ClientTrafficHistoryHandler，common/no-store返回安全正入账页。 #2077原resource-history第三resource=xray_online沿原common/no-store安全页，原system/xray及其它route保持，不增加route_count。 Controller恢复三route实际注册：bodyless下载200附件，单file preview200纯摘要，单file import202原queued九字段Task/null Node；最终结果沿原Task。 NodeRecovery新增四个实际route：POST nodes/{id}/backup、restore/preview、restore，GET nodes/{id}/restore/{taskID}/state；原Task/common和其他route保持。 #2165 两Core GET与既有Node core/install POST使用原common envelope；实现/亲验进度取唯一合同。 附属GET /api/v1/clients/{id}/traffic/sync注册到C02-F40；本题生产route_count91→92。 两原DD路径接真实DDHandler：nodes/{id}/dd与tasks/{id}/dd/resume，均返回原202九字段Task。 #2204附属正常200/no-store返回F10实际完整Draft，原common错误/路由/SPA保持，无新Function ID。 #2218按冻结Task新增原PATCH /api/v1/nodes/{node}/clients/{client}→F31，98→99；注册/实现状态取同Task，不加alias。 #2235 正常启动 route_count 99→103。集合 GET 返回完整记录，POST 201、PUT 200 返回完整五字段，DELETE 200 返回精确 `preset_id`。 #2243原GET成功完整六字段JSON或YAML原bytes固定附件xui-node-draft.json或xui-node-draft.yaml/no-store/length/request_id，无success envelope；YAML application/yaml，JSON原MIME；失败原C02-F03安全envelope。 #2239成功200原common envelope data为完整实际保存六字段Draft/no-store/request_id；失败原common安全code/cause，无假成功或初始化；当前registry105。 #2308/#2309 成功受理返回同 Node 的 node.management.update Task，状态与安全回执由原 Tasks API 读取。 |
| Caller / actor | C00-F05;C29-F02;C29-F08;C29-F13;C29-F01;C29-F11;C29-F12;C29-F04 |
| Calls | C06-F09;C06-F07;C06-F08;C23-F03;C23-F01;C25-F02;C25-F06;C25-F08;C25-F09;C25-F10;C26-F09;C27-F01;C27-F02;C27-F03;C27-F04;C18-F01;C18-F02;C18-F08;C02-F08;C02-F09;C02-F10;C02-F11;C02-F12;C02-F13;C02-F14;C02-F15;C02-F16;C02-F17;C02-F18;C02-F19;C02-F20;C02-F21;C02-F22;C02-F23;C02-F24;C02-F25;C02-F26;C02-F27;C02-F28;C02-F29;C02-F30;C02-F31;C02-F32;C02-F33;C02-F34;C02-F37;C02-F38;C02-F40;C02-F41;C02-F42;C02-F43;C02-F44;C02-F45;C02-F46;C02-F47;C02-F48;C02-F49;C02-F50;C02-F51;C02-F52;C02-F53;C02-F54;C02-F55;C02-F56;C02-F57;C02-F58;C02-F59;C02-F60;C02-F61;C02-F62;C02-F63;C02-F64;C02-F65;C02-F66;C02-F67;C02-F68;C02-F69;C02-F70;C02-F71;C02-F72;C02-F73;C02-F74;C02-F75;C02-F76;C10-F09;C09-F06;C15-F05;C15-F06;C02-F02;C02-F03;C28-F03;C22-F06;C22-F07;C13-F13;C21-F03;C21-F04;C21-F11;C21-F10;C27-F05 |
| State / side effect | #2293 新路由恰一core selector/no-store，真实Node→Service.Installed→原认证SSH，历史Task/草稿/运行不改、不新建安装或命令Task；已有无变化host key读不写业务状态、首次/变化沿原SSH信任。 #2201只注册证书附属handler→C21-F11，不在adapter写Draft/身份/Binding或发DNS-Issue-Task-Save-Compile-Push；原其它route/common/SPA保持。 #2147 原DecodeJSON/WriteAPIResult及no-store；generate与import各一次上游请求，服务缺失503，失败无假参数，不自动Save/Compile/Push/retry； 只做注册/传输适配；GET /api/v1/nodes/{id}/draft 注册 NewGetHandler，PATCH同路径注册 NewPatchHandler，POST /api/v1/nodes/{id}/draft/compile 注册 NewCompileHandler，POST /api/v1/nodes/{id}/draft/validate 注册 NewValidateHandler；读取/初始化交 C02-F17/C10-F01，保存交 C02-F18/C10-F02，纯读编译交 C02-F20/C10-F06，只读模型校验交 C02-F19/C10-F05；保持 API/SPA 分离，不另写 DTO/领域逻辑。 #1789注册POST /api/v1/nodes/{id}/push→NewPushHandler，#1789路由计数21；领域副作用仍由PM07负责。 #1801新增POST /api/v1/clients/{id}/assign→NewAssignHandler(Services.ClientAssigner)，该片路由计数22；其他规划calls保留。 本目标只新增/装配PM10领域GET/PATCH nodes/{id}/traffic-policy与clients/{id}/traffic-policy四路；GET不下发，PATCH返回中心保存与本次同步事实。common envelope、Draft/Node PATCH、Task/Push路由不改。 四条策略GET/PATCH及精确Bootstrap POST→Services.NodeBootstrapper保持；Bootstrap领域输入/Task交PM03。 本目标新增POST /api/v1/nodes/{id}/ssh-host-key/confirm→PM02域adapter，route count由27变28；四字段输入与safe trust409由Node adapter负责，router不实现信任业务。新thin adapter以具名actor/API导航定位，不新造Function ID。 #1825新增GET /api/v1/clients→NewListHandler(Services.ClientListReader)，route count 28→29；bodyless纯GET及八字段映射由PM04 adapter负责，原创建/精确Get/assign/B与common/SPA保持。 #1827新增GET /api/v1/clients/{id}/traffic→NewClientTrafficHandler(Services.ClientTrafficReader)，route count 29→30；bodyless/DTO/错误交C02-F40，原创建/Get/列表/assign/B、common/SPA保持。 #1829新增bodyless POST clients/{id}/traffic/reset→PM10 NewClientResetHandler(Services.ClientTrafficResetter)，route count30→31；领域mutation和202安全Task交F32/F08，不改原GET/策略/Task/SPA。 #1831新增bodyless GET nodes/{id}/traffic→NewNodeTrafficHandler(Services.NodeTrafficReader)、POST nodes/{id}/traffic/reset→NewNodeResetHandler(Services.NodeTrafficResetter)，route count31→33；原parser经composition函数注入避免traffic/telemetry循环依赖，领域读取与reset交F37/F38。 本题注册PATCH /api/v1/clients/{id}→NewUpdateHandler(Services.ClientUpdater)，route count33→34；薄传输与新包装交C02-F28，原Create/Get/List/assign/Task/SPA保持。 本题注册bodyless DELETE /api/v1/clients/{id}→NewDeleteHandler(Services.ClientDeleter)，route count34→35；精确DeleteReport与领域删除交C02-F29/C09-F03，原route/SPA保持。 #1837新增bodylessGET nodes/{id}/draft/diff→NewDiffHandler(Services.DraftDiffer)，route_count35→36；业务比较交PM17，不调DecodeJSON，旧API/SPA保持。 本能力实际注册bodyless GET nodes/{id}/revisions→NewListRevisionsHandler(RevisionLister)及POST nodes/{id}/draft/restore→F09附属NewResetHandler(DraftResetter)，route_count36→38；不借F24 rollback/Task路由。 #1852新增bodyless DELETE /api/v1/clients/{id}/bindings/{node_id}→F06附属NewUnassignHandler(Services.ClientUnassigner)，route_count38→39；精确报告/错误交F06，原API/SPA及全局Delete保持。 #1892新增bodyless POST /api/v1/security/reality/keypair→C15-F05附属NewRealityKeyPairHandler，计数39→40；adapter沿common Result/no-store运输匹配配对，router仅注册，无Save/Compile/SSH/Push。完整新增HTTP合同见 docs/pm/PM06/workers/reality-keypair-form.md。 #1896注册bodyless POST /api/v1/security/reality/short-id→C15-F06附属NewRealityShortIDHandler，route_count40→41；common Result/no-store data.short_id，缺generator503 UNAVAILABLE、生成失败500 INTERNAL_ERROR无data，保cause/request_id/writer error。router只注册，无保存/编译/应用。 #1962 Services.InboundCopier经templates.NewCopyHandler注册POST /api/v1/nodes/{id}/inbounds/{inbound_id}/copy；原routes保持。 #1965注册POST /api/v1/nodes/{id}/outbounds/{outbound_id}/copy并注入NewOutboundCopyHandler；严格四required非null string仅限新入口，原HTTP/SPA/lifecycle不变，无新Function ID或constructor业务调用边。 C02-F55 既定 planned 注册本次落真实 POST /api/v1/subscriptions/export；thin adapter/DTO/领域分别归本 Function/PM15，原 API/SPA 路由与生命周期不变。 #1986已注册附属POST /api/v1/subscriptions/export/all-clients→NewAllClientsHandler(Services.AllClientsExporter)，production route_count44→45；原路由/common/SPA保持，同实例/实际路由及PM独立新p2正常Controller/SQLite/原Push/SPA同ZIP原文件消费已通过。 #1988既定F59..64六路由接真实同TemplateService，production route_count45→51；仅bodyfulF59/F60/F62调用DecodeJSON，bodylessF61/F63/F64不调，原API/common/SPA/lifecycle保持。 #1995同DB/原common envelope/error/request_id，旧51 routes/standalone保持，无自动SSH/Bootstrap/Compile/Push。 #2009注册NewDeleteHandler(Services.NodeDeleter)，原native PathValue仅目标，bodyless/noquery，领域副作用交C03-F03/C01-F09受限入口；原common/cause/request_id和资源生命周期保持，无batch/cascade/新Function或constructor业务边。 #2011注册bodyless GET nodes/{id}→NewGetHandler(NodeDetailReader)，53→54条route；无SSH/写入，领域读取交C03-F04。 #2016仅同DB/read providers注入与附属GET注册，原NodeDetail GET、30秒scheduler/共享SSH/F11-F12及资源生命周期保持；无新DB/迁移/Dispatcher/consumer，constructor不伪造业务调用。 #2018注册GET /api/v1/tasks/{id}/events→NewEventsHandler(Services.TaskLogReader)，55→56条route；bodyless SSE，原common/SPA与业务所有权保持。 #2020注册既定POST /api/v1/nodes/{id}/system/apt-update→systemops.NewAptUpdateHandler(Services.AptUpdater)，56→57 routes；path-only/bodyless/queryless，202完整匹配Node/kind queued九字段Task，missing404/unavailable503/失败500沿common安全结果并保cause/writer错误，命令输入不被消费。 #2022注册NewKernelInstallHandler(Services.KernelInstaller)→C02-F51；准确三字段body/202及错误交原common adapter，领域副作用交C25-F05，API/SPA与其它57路由保持。 #2024注册同path kernel/default GET与POST薄adapter，GET只读无Task，POST只accepted原Task；缺Node/支持外/实际读错分清，wire与资源生命周期保持。 #2026 仅新增上述bodyless thin adapter；原API/SPA/common与生命周期保持，无新Function ID。 #2035 Services.SystemUpgrader供C02-F49原POST /nodes/{id}/system/upgrade，严格mode→原202九字段queued Task；本router只接线不执行apt。 原C02-F53注册POST /nodes/{id}/commands并注入Services.CustomCommandRunner；只传输适配，沿原common/九字段Task，不执行或解释命令授权。 planned tuning与services/remove附属adapter接同库NetworkTuner/ProviderCleaner；GET无body/零Task，POST经原DecodeJSON后严格领域DTO，结果沿原common no-store envelope/202。router不执行设置/stop/remove或解释授权，真实事实交C25-F08/F09。 #2050只将Services.ClientCycleReader注入traffic.NewClientCycleHandler并注册bodyless pure route；原B PATCH由领域F03 strictpresence，同common/no-store/cause/writer语义不变。router不清周期/调F12/读DB，新GET沿既有F40→F05，不造新Function/重复edge。 #2063 C29-F01通过既有GET /api/v1/nodes/{id}/traffic-policy附属handler消费C23-F01.GetNodePolicy的中心当前A，不新增route或Node/SSH动作；只新增Web consumer导航，完整边界见 docs/pm/PM16/workers/dashboard-node-traffic.md。 #2065 bodyless history GET只验证范围/真实Node并读同库，UTC[from,to)、真实keyset/cursor和安全错误按唯一合同；原parser/完整目标关联破坏整体500，source_mismatch仅完整校验后的空traffic.NodeID/非持久source。C29-F11经本附属handler及原traffic-policy GET，不造UI→Go service直调边。router只注册/适配，无SSH/Task/采集/写入。 #2067新resource-history GET先验证resource/范围/cursor再核Node与只读同库raw，system/Xray cursor准确分型绑定，完整parser/目标错误整体500，安全section_failed/字段unknown/零空原义保持；read_at独立，无SSH/Task/写入。只新增Services/route注册，原traffic-history/mode/API/SPA与运行资源保持，完整合同见 docs/pm/PM09/workers/node-resource-history.md。 #2069附属bodyless/no-store scope-history GET先验证scope/UTC范围/v3 cursor，再真实Node及同库raw安全方向投影。scope成功[]、不可用null、traffic/source错误和整体SQL/parser/目标错误按唯一合同；不改旧traffic/resource GET。仅注册/运输，无SSH/Task/写入/constructor业务边。完整DTO与正常Statistics历史ID发现/缺行语义见docs/pm/PM09/workers/node-scope-history.md。 新GET复用history query解析与C28-F03，from/to必需带时区、UTC[from,to)、limit省略200/1..500、独立kind/version cursor；不核当前Node/Client/Binding/readiness。安全DTO仅原事件/ID/双delta/source/两时间及from/to/history_migration_at/read_at/next_cursor，整数精确string；invalid400/provider503/真实SQL-parse500无data保cause/request_id，成功空[]。不调用DecodeJSON/SSH/写/Task/F11/F12/reset；旧clients/{id}/traffic缺身份404保持，原API/SPA/调度不变。 #2077原resource-history新增准确xray_online selector；其同v2 cursor绑定第三resource，不与system/xray/traffic/scope互用；原UTC范围/limit/参数错误和Node404/provider503/真实SQL-parser-成功目标500保持。安全section:null表示旧缺段，成功七字段/ClientID数组/原duration与有限错误、observed/received/read三时间仅纯读；完整合同 docs/pm/PM09/workers/node-online-history.md。无新route/root生产改动/SSH/Task/写入。 #2165 Core读入口无DB/SSH mutation；安装受理/执行归C18-F04，原生命周期/认证与其他route保持。 #2168只接原native路径和ClientSyncHandler/common结果，不触发DB/SSH/同步；原API/SPA与资源生命周期保持。 DD两POST仅严格传输/注册，start用NodeID、resume用TaskID；完整准入/安全继续由DD，GET不恢复执行。 正常DNS三附属route由现Services.Certificates薄adapter接线：hostnames/{id}/dns-records GET/POST及dns-records/{record_id}/proxy POST；GET200实时安全记录，POST202原queued九字段Task，route_count94→97。只传path/DTO/common结果，领域/CF作用归F03/F04。 #2204 handler直接F10，root复用同DB/TxRunner/DraftRepo/原Patch注入绑定依赖；构造注入不计业务直接边，无第二service/DB/队列。 #2235 附属 handler 走 common envelope/no-store/request_id。POST/PUT 仅两个必填非 null 字符串，沿单 JSON/1 MiB/EOF 并拒重复、未知字段。DELETE 空体，精确 path ID。库路由只调用中心服务。 #2243沿原#2237 recovery.NewDraftExportHandler薄附属handler，原F05只读同源一次后按format选择原JSON或薄YAML；非法path、未知/重复/空值/坏编码query或非空body在provider前400，missing404/read-tx-marshal-convert500/unavailable503保原cause、零附件/无空成功或建行。成功直接bytes，C02-F03仅失败；原#2237route_count103→104，本题复用原GET不增ID/route，当前registry105。 #2239/#2246附属DraftImportHandler只调原C27-F06；raw File不包multipart/envelope、只取Document替换，nil两列表合法。path/query（含ForceQuery）拒绝400 INVALID_ARGUMENT、原JSON解码拒绝400 API_BAD_JSON，显式YAML empty/syntax/multi-doc/IO/typed读取拒绝安全400 INVALID_ARGUMENT且保cause，均在provider前；不猜/重试另一格式或转换后第二限额。原F03 schema INVALID_ARGUMENT可在F06同Tx已GetTx目标后拒绝Save；missing404/unavailable503/其它原500与writer join cause保持，common200完整实际保存六字段/no-store/request_id不变。原registry105/全部route/SPA/生命周期保持，无新Function或装配/SQL依赖；原JSON普通Content-Type被忽略的行为保留。 |
| Result / debug | #2147 构造只注册两route，账户/key/rawbody不入日志；common request_id与安全operation/status保留； 启动时按实际router日志报告路由注册事实；不写死数量，不从注册成功推采集/Node执行。 新GET错误沿common安全code/request_id且内部cause保因，成功与错误no-store。 普通尝试GET沿API_TRAFFIC_CLIENT_SYNC_GET；HTTP_ROUTER_BUILT为92。 #2235 当前 `HTTP_ROUTER_BUILT` 实测 103。 #2239保原request_id/code/cause/no-store，零File/Document/secret新日志。 |
| Minimal verification | #2293 生产router→真实Node/SSH与native官件 local 独验，固定 .12 对照/新 .13 6实际正常页面GET、已信任DB/key/Task/观察/文件保持；完整证明 [固定包独验](https://github.com/wcyws/xui/releases/download/controller-2273-dual-core.13/installed-core-verification.json)。 #2201 Worker/PM不同封存input的正常production保存源/明确第二Profile、Build-Cancel无saved写、完整列表Add/Save、Clients独立Binding、原Basic-XHTTP-TLS、同DB-key新进程-browser、完整14字段Compile及固定Core配置接受已通过；完整材料与限制见 docs/pm/PM12/workers/cfxhttp-preset.md。 #2147 正常BuildController/BuildRouter真实生产注入、公开HTTP精确解码/same-response结果/必要失败通过；正常Generate/Import到原Save重开/full14/显式ID路由Push-applied/真实WARP TCP与UDP、错误peer拒绝纠正恢复已由PM不同账户独立亲验，原件取 docs/pm/PM16/workers/warp-wizard.md； 真实Controller注入DraftReader后HTTP GET→F01/F21/F08返回DraftView，首次初始化、已有Draft完整不变、真实绑定及错误持久边界；保留既有PATCH/compile与路由/path/context/SPA/日志计数检查。见PM00 draft-get-composition。 #1789真实生产router HTTP Push 202/Task结果/applied读取验证。 #1801新assign route及原21routes受影响检查、同库生产绑定/编译证明；见PM04任务。 Bootstrap HTTP202→真实SQLite/Dispatcher→unknown及恢复不重放定向验证见PM03任务。 列表GET注册/原route受影响检查和真实BuildController列表consumer见PM04 #1825任务。 正常嵌入SPA/HTTP/SQLite新增链已亲验通过，见[PM04 #1825独立验收](../pm/PM04/workers/client-list-workspace.md#pm独立验收与交付)。 本片GET注册、计数30及真实同库/嵌入SPA consumer证明见PM10 workers/client-traffic-read.md。 #1829原composition/单Dispatcher/HTTP/真实Core与嵌入SPA及cancel-drain/recovery验证见 docs/pm/PM10/workers/client-b-reset.md。 本题真实SQLite事务/冲突/关联读取与commit失败回滚/重开、HTTP精确PATCH及页面consumer；PM固定head生产证明见 docs/pm/PM04/workers/client-identity-update.md#pm独立验收与交付。 本题最小同库原子删除/完整disabled节点范围/历史保全/实际SQL失败回滚、原Get/List/重开及原Compiler/显式Push与嵌入SPA证明见 docs/pm/PM04/workers/client-delete-workspace.md。 #1837真实Controller/SQLite/嵌入SPA两层Diff与纯读/关键失败见PM17 task。 本次精确双Node/其他Client、disabled/空Binding、错复合键/缺失、真实SQLite失败保全及同库重开；原Compiler与正常Controller嵌入SPA/原显式Push双官方Core证明见 docs/pm/PM04/workers/client-unassign-workspace.md#pm独立验收与交付。 #1892新增无输入真实生成HTTP/生产函数注入与表单配对应用最小证明见 docs/pm/PM06/workers/reality-keypair-form.md。 PM06已独立在ef435760亲跑新增正常embedded SPA/14migrations/SQLite真实生成两key编辑→原Save/同DB新进程新页面重开/Compile→原网页一条显式Push/官方Core对应API公钥新连接marker和不匹配公钥拒绝；生成/local/Save/Compile零隐式应用，新失败/取消/手改/NodeAPI/pending/text迟到隔离通过。精确证据和披露边界见 docs/pm/PM06/workers/reality-keypair-form.md#pm-独立验收与交付。 #1896 PM独立fixed产品正常embedded SPA/14migrations/新SQLite真实生成与取消→原Submit/Save→同DB新进程新页面重开/Compile通过；生成/取消/Submit零写、Save仅Draft、Compile纯读，列表/客户端其他编辑及身份Binding/A-B/history/Task/applied保持。新增Result/失败/取消/迟到隔离定向检查通过，provider/renderer/Push未改而复用#1889应用证明。精确新证明与polling预备无效SSH key/零Node连接限制见 docs/pm/PM06/workers/reality-shortid-form.md#pm-独立验收与交付。 本题最小正常embedded SPA/SQLite六Copy、原控件/独立Save、同DB-key新Controller-browser/完整Compile与显式路由、引用冲突/SaveTx失败的PM独立证明见 docs/pm/PM15/workers/cross-node-outbound-copy.md#pm-独立验收与交付；不重验旧表单/协议/Core网络矩阵。 本次必要生产 HTTP/embedded SPA、同一下载文件和固定真实客户端消费及来源反证见 docs/pm/PM15/workers/static-links.md；不扩历史完整矩阵。 #1986已验证同实例实际all-clients路由、normal Controller/SQLite/嵌入SPA同ZIP及解出原文件消费；PM独立新p2见 docs/pm/PM15/workers/all-clients-export.md。 #1988相关Go六包/REST-page/TypeScript/normal embedded build均0；PM独立新p2正常Controller/SQLite/SPA亲验CRUD/v1-v2独立、SQL保存失败零data回滚、原控件Save/新进程新browser重开Compile/显式route/15表非零其他状态保持exit0。精确输入/命令与证据见唯一任务；未重跑旧accepted网络矩阵。 #1995 PM独立26阶段fresh DB-key正常Nodes/原Xray Save/Clients显式已有GlobalClient/同DB-key新Controller-browser两P0身份Compile、新Node已写后真实SQL500全15表/schema零partial及显式retry；九Go包无skip、REST-page/TS/normalbuild均0；完整输入/oracle/实际命令与polling限制见 docs/pm/PM15/workers/node-clone.md 和原Issue1995/PR1996。不重验accepted历史网络矩阵。 #2009已由同Role接续PM独立完整审fixed/provider/四source及派工前不同literal外部input/expected/oracle，用新DB-key-normalbinary亲跑正常embedded SPA/原HTTP/SQLite通过：40浏览器结果/19完整快照/15非空表全行列BLOB/fullschema，真实误建/Cancel零DELETE/exact单删同ID单字段与真list/emptyDraft-zeroA占用409/AFTER DELETE非FK先写后ABORT零partial原confirm显式恢复/同key新Controller-browser已删缺席及幸存控件回读。全schema33→34→33仅显式trigger，18完整相邻比较含两shutdown只准明确Node Create/Delete差量；11polling诊断与独立其它表0写分列，12正常命令及runner exit0。原五Go八guard逐表/真实事务及七Web REST-component-TS-normalbuild成功raw按未变产品复用，旧exit143原失败保留；typedtrust/Task/history仅保全交互，不新证SSH/Core/cache。完整外部输入/source/hash/命令与限制取 docs/pm/PM02/workers/unused-node-delete.md#pm-独立验收与收口。 #2016已由PM本人审fixed diff/实际provider并换独立literal、新DB/key亲跑正常Controller/HTTP/embeddedSPA；原Push/SSH/CLI/UDS/Agent/官方Core产生positive raw并由未改默认完整poller持久化，原stdout/BLOB hash相同。同key新process/browser保原观察/接收时间；真实SQLite读500无data、手动恢复及原编辑保持。全部16表schema/columns/rows/BLOB、GET零写零SSH/defaultpoll独立分类，以及相关Go/REST/component/TS/正常build均通过；原输入、来源/hash/实际命令与隔离限制取 docs/pm/PM10/workers/client-observation.md#pm-独立验收与产品收口。 #2018 PM独立预先输入/新DB-key正常executable与embedded SPA、真实SSH/CLI/UDS/Agent/Core成败、SQL后缀/分页/读错恢复/同库重开及GET零写零SSH通过；命令与原件见 docs/pm/PM00/workers/task-feedback.md#pm独立验收。 #2020实际消费者与PM本人新输入/DB-key正常Controller/SPA→真实Debian/SSH→Task/kernel、同库重开和保全证据见 docs/pm/PM13/workers/apt-update.md#pm独立验收与交付。 #2022准确三字段/202、真实apt/dpkg、SQL-SSE-Tasks/同DB-key重开、失败与不重放验证见 docs/pm/PM13/workers/kernel-install.md#pm-独立验收与收口。 #2024固定实现/最小Go-Web-REST/正常build及PM独立Bookworm50→47、新Node-DBkey生产SPA-HTTP-共享SSH实际成功/只读write2失败、SQL=SSE=DOM、同key新Controller-browser/17表-schema和远端字节保全见 docs/pm/PM13/workers/kernel-default.md#worker-交付与-pm-验收；原provider不重跑历史矩阵。 #2026 本题实现与正常System/一次Task-SSH、新boot及完整SystemInfo、有界unknown和同DB-key回看验证入口为 docs/pm/PM13/workers/node-reboot.md；原provider证明保持自身版本边界。 #2035 具体正常System/原Task-SSH/SQL-SSE-DOM与独立新输入/同DB-key新Controller-browser及保全证据见 docs/pm/PM13/workers/system-upgrade.md；旧provider证明按未改版本复用。 #2044有限网络调优原独立亲验按其版本复用，见docs/pm/PM13/workers/network-tuning.md#worker交付与pm独立亲验。#2046明确服务stop/包remove的固定实现、prepare与actual V3越界拒绝、真实combined success/prerm100 partial/实际中断unknown、正常SPA-Task-共享SSH及SQL-SSE-DOM/同DB-key重开不重放、完整中心与远端保全和资源退出，取docs/pm/PM13/workers/provider-cleanup.md#worker交付与pm独立亲验；不重跑旧七能力。 #2050当前B fixed真实normal生产入口、同库原子merge/clear-progress、取消wait及纯读/同DB-key新browser的定向材料与PM亲验取 docs/pm/PM10/workers/client-b-auto-cycle.md#pm独立验收与产品收口，原已验provider不重跑无关矩阵。 #2065原probePoller→同库追加→纯范围API→正常Statistics/持久重开与独立亲验见 docs/pm/PM09/workers/node-traffic-history.md。 #2067原完整raw安全系统/Xray范围GET、正常Statistics及PM本人不同输入/新DB-key亲验见 docs/pm/PM09/workers/node-resource-history.md；未改writer/采集/schema按#2066复用。 三scope附属GET参数/安全DTO/错误与真实route/composition、正常Statistics及PM独立亲验见docs/pm/PM09/workers/node-scope-history.md；实际注册计数以原HTTP_ROUTER_BUILT日志为准。 中央B正入账历史的同tx/范围/真实分页、正常Controller与独立Statistics、新DB-key预选输入和PM本人生产亲验材料见 docs/pm/PM10/workers/client-b-history.md；不从raw回填，未改Core/Apply/F12矩阵按原版本复用。 #2077原route实际同库第三resource分派、缺段/错误/成功空/安全500恢复及正常Statistics真续页/同库重开，见 docs/pm/PM09/workers/node-online-history.md。 #2165 必要source/effective/recovery/record及strict receipt、固定计划/slot/两目标映射/完整REST-Web均独立通过；PM派前不同业务输入与正式自构建完整正常现场、144原件/双SQLite/当前限制/一次旧pair恢复/同库重开及先限资源保全已核，精确证据/原失败/arm64构建边界见 docs/pm/PM07/workers/normal-core-update.md。 本题 #2168 的跨独立F12/真实SQLite次序、原业务cause与登记/完成SQL错误分工、正常生产材料及独立亲验入口：docs/pm/PM10/workers/client-sync-readback.md。 #2204真实注册/正常API和完整UI/source最低证明见 docs/pm/PM12/workers/hostname-binding.md。 #2235 原 HTTP/SQLite 集成及嵌入 SPA 的独立 Maple 亲验见 docs/pm/PM13/workers/command-presets.md#pm-独立亲验结果。 #2243实际同源service/route两原bytes/固定附件头-length-request_id、前拒绝guard/原error cause/只读、REST原Blob/旧JSON保持与正常SPA完整texts-form/全state/新PID-profile证明见docs/pm/PM14/workers/draft-yaml-export.md。 #2239/#2246：原新reader F05/完整typed-raw/native/alias/duplicate/null/presence、原JSON兼容/MIME/单doc/同1MiB/error-before-provider、真实同DB装配/TestBuildRouter(105)、REST/component File-format/Cancel/late/ABA/只读选择和strict typecheck/标准production build按固定15产品blob复用。原W公开normal及PM派前不同五seal在4b8a4a26的一次完整正常链已各有证据；PM逐链核两File六字段、Cancel三零、同DB-key新PID-profile、Basic四local先核Save、两完整14字段/Config=json/数组数字、nullable六consumer含Clients原missing Binding自动GET、显式restore保edited、六Document/五Version/metadata与全29表schema-columns-rows-BLOB/独立身份Binding-A/B-history-applied和六零写通过。原10项清单只逐项必在，原数字适用与null/数组边界不改。Conditional Templates原JSON合同允许focused补required/default/__none__/切换，saved-template条件正常UI/optional Compile/DOM/SQL-WAL/真实Node-Core-Agent-SSH-Apply-traffic未另跑，A/applied仍fixture。原失败与quota保持，运行源与随后仅文档差量/完整安全证明及唯一产品PR和生命周期取docs/pm/PM14/workers/draft-yaml-import.md及原Issue2246/2247。 |
| Paths | internal/controller/httpapi;internal/controller/httpapi/router.go;internal/controller/httpapi/router_test.go;internal/controller/app/node_delete_integration_test.go;internal/controller/httpapi/traffic/client_observation.go;internal/controller/httpapi/traffic/client_observation_test.go;internal/controller/httpapi/systemops/apt_update.go;internal/controller/httpapi/systemops/kernel_install.go;internal/controller/httpapi/systemops/kernel_default.go;internal/controller/httpapi/systemops/kernel_default_test.go;internal/controller/httpapi/systemops/node_reboot.go;internal/controller/httpapi/systemops/system_upgrade.go;internal/controller/httpapi/systemops/custom_command.go;internal/controller/httpapi/systemops/network_tuning.go;internal/controller/httpapi/systemops/network_tuning_test.go;internal/controller/httpapi/systemops/provider_cleanup.go;internal/controller/httpapi/systemops/provider_cleanup_test.go;internal/controller/httpapi/traffic/client_cycle.go;internal/controller/httpapi/traffic/client_cycle_test.go;internal/controller/httpapi/dashboard/node_traffic_history.go;internal/controller/httpapi/dashboard/node_resource_history.go;internal/controller/httpapi/dashboard/node_scope_history.go;internal/controller/httpapi/dashboard/node_scope_history_test.go;internal/controller/httpapi/dashboard/client_traffic_history.go;internal/controller/httpapi/dashboard/client_traffic_history_test.go;internal/controller/httpapi/recovery/controller.go;internal/controller/httpapi/recovery/node.go;internal/controller/httpapi/warp/handler.go;internal/controller/httpapi/coreversions/handler.go;internal/controller/httpapi/traffic/client_sync.go;internal/controller/httpapi/certificates/handlers.go;internal/controller/httpapi/certificates/cfxhttp_preset_test.go;internal/controller/httpapi/systemops/command_presets.go;internal/controller/httpapi/systemops/command_presets_test.go;internal/controller/httpapi/recovery/draft.go;internal/controller/httpapi/recovery/draft_test.go;internal/controller/httpapi/recovery/draft_import.go;internal/controller/httpapi/recovery/draft_import_test.go |
| Worker task | docs/pm/PM15/workers/outbound-templates.md;docs/pm/PM15/workers/node-clone.md;docs/pm/PM02/workers/unused-node-delete.md;docs/pm/PM09/workers/node-latest-details.md;docs/pm/PM00/workers/task-feedback.md;docs/pm/PM13/workers/apt-update.md;docs/pm/PM13/workers/kernel-install.md;docs/pm/PM13/workers/kernel-default.md;docs/pm/PM13/workers/node-reboot.md;docs/pm/PM13/workers/network-tuning.md;docs/pm/PM13/workers/provider-cleanup.md;docs/pm/PM10/workers/client-b-auto-cycle.md;docs/pm/PM09/workers/node-traffic-history.md;docs/pm/PM09/workers/node-resource-history.md;docs/pm/PM09/workers/node-scope-history.md;docs/pm/PM10/workers/client-b-history.md;docs/pm/PM09/workers/node-online-history.md;docs/pm/PM12/workers/node-certificate-autonomy.md;docs/pm/PM14/workers/controller-recovery.md;docs/pm/PM14/workers/node-recovery.md;docs/pm/PM16/workers/warp-wizard.md;docs/pm/PM07/workers/normal-core-update.md;docs/pm/PM10/workers/client-sync-readback.md;docs/pm/PM14/workers/dd-reinstall.md;docs/pm/PM12/workers/cloudflare-dns-records.md;docs/pm/PM12/workers/cfxhttp-preset.md;docs/pm/PM12/workers/hostname-binding.md;docs/pm/PM13/workers/command-presets.md;docs/pm/PM14/workers/draft-json-import.md;docs/pm/PM14/workers/draft-yaml-import.md |


## C02-F02 — `DecodeJSON(r, dst)`

| Field | Current contract |
|---|---|
| Owner | PM00 / Controller Platform, Store Core & Task Runtime |
| Kind / points | transport / 3 |
| Responsibility | 统一 body 解码与错误格式。 |
| Input | HTTP Request |
| Output | error |
| Caller / actor | C02-F09;C02-F10;C02-F11;C02-F14;C02-F15;C02-F16;C02-F18;C02-F19;C02-F20;C02-F22;C02-F24;C02-F26;C02-F28;C02-F30;C02-F31;C02-F33;C02-F34;C02-F41;C02-F42;C02-F43;C02-F44;C02-F45;C02-F46;C02-F47;C02-F49;C02-F51;C02-F53;C02-F54;C02-F55;C02-F59;C02-F60;C02-F62;C02-F66;C02-F68;C02-F70;C02-F72;C02-F74;C10-F09;C02-F01 |
| Calls | — |
| State / side effect | 只做注册/传输适配；副作用由所列领域callee负责。F18复用本解码入口读取四组presence-aware DTO，不增加第二套body读取；具体对象/组null规则见F18。 F20复用本入口解码空struct请求；{}及null接受，unknown忽略但不成为编译override。 C02-F28消费精确新PATCH map DTO：JSON格式/类型/trailing由本decoder，unknown/null/空patch语义交F28；原decoder不变。 #2024附属C02-F01 default adapter沿原single-object/1MiB/EOF检查，领域selection decoder拒绝重复/未知/缺项/null/非string；不接受命令/路径。 #2035 C02-F49沿原单JSON/1MiB/EOF，再局部严格required非null string mode和重复字段；本common不改。 C02-F53沿原单JSON/1MiB/EOF读取RawMessage，局部唯一required非null string command/重复unknown检查；本common不改。 C02-F01 tuning/cleanup POST沿原single JSON/1MiB/EOF读取RawMessage，领域薄adapter局部逐token拒绝重复/未知/缺失/null/错型及范围；tuning恰唯一preset，cleanup恰services/packages/snapshot，包项恰name/architecture。cleanup prepare GET无body且不调用本函数；common语义保持。 |
| Result / debug | API_BAD_JSON |
| Minimal verification | 按本函数明确行为选择最小验证；无固定单元/集成数量、覆盖率或形式 Gate。 #2024固定实现/最小Go-Web-REST/正常build及PM独立Bookworm50→47、新Node-DBkey生产SPA-HTTP-共享SSH实际成功/只读write2失败、SQL=SSE=DOM、同key新Controller-browser/17表-schema和远端字节保全见 docs/pm/PM13/workers/kernel-default.md#worker-交付与-pm-验收；原provider不重跑历史矩阵。 #2035 具体正常System/原Task-SSH/SQL-SSE-DOM与独立新输入/同DB-key新Controller-browser及保全证据见 docs/pm/PM13/workers/system-upgrade.md；旧provider证明按未改版本复用。 #2046本函数实际调用及正常System-Task-共享SSH/同DB-key回看证明仅取docs/pm/PM13/workers/provider-cleanup.md#worker交付与pm独立亲验，既有provider验证按未改版本复用。 |
| Paths | internal/controller/httpapi |
| Worker task | C02-F02;docs/pm/PM13/workers/kernel-default.md;docs/pm/PM13/workers/network-tuning.md;docs/pm/PM13/workers/provider-cleanup.md |


## C02-F03 — `WriteAPIResult(w, result)`

| Field | Current contract |
|---|---|
| Owner | PM00 / Controller Platform, Store Core & Task Runtime |
| Kind / points | transport / 3 |
| Responsibility | 统一 JSON envelope。 |
| Input | Result #2237导出失败原domain/infra error及context request_id；成功JSONbytes不入本helper。 |
| Output | 无 #2237失败400/404/500/503原code/message/request_id envelope、no-store；无成功空附件或配置/SQL秘密。 |
| Caller / actor | C02-F08;C02-F09;C02-F10;C02-F11;C02-F12;C02-F13;C02-F14;C02-F15;C02-F16;C02-F17;C02-F18;C02-F19;C02-F20;C02-F21;C02-F22;C02-F23;C02-F24;C02-F25;C02-F26;C02-F27;C02-F28;C02-F29;C02-F30;C02-F31;C02-F32;C02-F33;C02-F34;C02-F37;C02-F38;C02-F40;C02-F41;C02-F42;C02-F43;C02-F44;C02-F45;C02-F46;C02-F47;C02-F48;C02-F49;C02-F50;C02-F51;C02-F52;C02-F53;C02-F54;C02-F55;C02-F56;C02-F57;C02-F58;C02-F59;C02-F60;C02-F61;C02-F62;C02-F63;C02-F64;C02-F65;C02-F66;C02-F67;C02-F68;C02-F69;C02-F70;C02-F71;C02-F72;C02-F73;C02-F74;C02-F75; C02-F76;C10-F09;C09-F06;C02-F01 |
| Calls | — |
| State / side effect | 只做注册/传输适配；副作用由所列领域callee负责。F18使用WriteAPIResultContext输出真实Draft Result并传播request_id与writer error；成功200，失败沿现有common映射。 F20输出CompileDraftResponse完整产物；json以RawMessage传输，request_id与错误沿现有common。 C02-F28输出新client/affected_node_ids包装，原八字段Client与cause/request_id/writer错误不变。 #1852 C09-F06附属HTTP复用本writer运输两字段DeleteReport，domain不调用；common实现/映射不变。 #2024同path default adapter200真实状态或202原queued Task；缺Node404/依赖503/支持外200 reason，真实cause与writer error沿原链。 #2035 C02-F49复用原202 Task与安全400/404/503/500 envelope/request_id/cause/writer error，不改common mapper或九字段。 C02-F53沿原202九字段queued Task与400/404/503/500安全envelope/no-store/request_id/cause/writer error，本common不改。 C02-F01 tuning/cleanup adapter沿原common no-store envelope，prepare以200返回真实CleanupPlan，POST只以202返回queued九字段Task；安全400/404/503/500、request_id/cause/writer error及原mapper/Task wire保持，202不等于完成。 #2237仅薄导出handler错误分支复用WriteAPIResultContext/MapDomainError，原cause返回，private read/tx/marshal generic消息；不改Result算法或成功附件写入。 |
| Result / debug | 附 request_id |
| Minimal verification | 按本函数明确行为选择最小验证；无固定单元/集成数量、覆盖率或形式 Gate。 #2024固定实现/最小Go-Web-REST/正常build及PM独立Bookworm50→47、新Node-DBkey生产SPA-HTTP-共享SSH实际成功/只读write2失败、SQL=SSE=DOM、同key新Controller-browser/17表-schema和远端字节保全见 docs/pm/PM13/workers/kernel-default.md#worker-交付与-pm-验收；原provider不重跑历史矩阵。 #2035 具体正常System/原Task-SSH/SQL-SSE-DOM与独立新输入/同DB-key新Controller-browser及保全证据见 docs/pm/PM13/workers/system-upgrade.md；旧provider证明按未改版本复用。 #2046本函数实际调用及正常System-Task-共享SSH/同DB-key回看证明仅取docs/pm/PM13/workers/provider-cleanup.md#worker交付与pm独立亲验，既有provider验证按未改版本复用。 #2237handler原missing/read/unavailable/invalid与writer cause定向check；HTTP200成功不经本Result helper。 |
| Paths | internal/controller/httpapi |
| Worker task | C02-F03;docs/pm/PM13/workers/kernel-default.md;docs/pm/PM13/workers/network-tuning.md;docs/pm/PM13/workers/provider-cleanup.md |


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


## C02-F05 — `StreamTaskEvents(w, r, taskID, after, task, logs)`

| Field | Current contract |
|---|---|
| Owner | PM00 / Controller Platform, Store Core & Task Runtime |
| Kind / points | transport / 3 |
| Responsibility | 流式读取当前九字段Task和独立持久日志。 |
| Input | 精确Task ID/非负int64 cursor及初读Task/日志 |
| Output | text/event-stream：task/log/page/end/error |
| Caller / actor | C02-F57 |
| Calls | C01-F31;C01-F28 |
| State / side effect | 同TaskRepository.Get/ListLogs短查询；500ms观察，单批256/连接最多1024条log；task不带id，log id=sequence，page/end带after。终态且日志排空才end，达到上限page并关闭；读错安全error。断开不取消业务，不写库/SSH，不新建WS/自动业务重试。 |
| Result / debug | API_TASK_EVENTS_FAILED保真实cause；响应error仅安全固定文案 |
| Minimal verification | 按本函数明确行为选择最小验证；无固定单元/集成数量、覆盖率或形式 Gate。 #2018 PM独立预先输入/新DB-key正常executable与embedded SPA、真实SSH/CLI/UDS/Agent/Core成败、SQL后缀/分页/读错恢复/同库重开及GET零写零SSH通过；命令与原件见 docs/pm/PM00/workers/task-feedback.md#pm独立验收。 |
| Paths | internal/controller/httpapi;internal/controller/httpapi/tasks/events.go |
| Worker task | C02-F05;docs/pm/PM00/workers/task-feedback.md |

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
| Caller / actor | C02-F01;C29-F02;C29-F13;C29-F10;C29-F04;C29-F08;C29-F09;C29-F11;C29-F12 |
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
| Caller / actor | C02-F01;C29-F02 |
| Calls | C03-F01;C02-F02;C02-F03 |
| State / side effect | 只做注册/传输适配；副作用由所列领域callee负责。 |
| Result / debug | API_NODE_CREATE |
| Minimal verification | 按本函数明确行为选择最小验证；无固定单元/集成数量、覆盖率或形式 Gate。 |


## C02-F10 — `HandleGetNode(w,r)`

| Field | Current contract |
|---|---|
| Owner | PM02 / Node Inventory, Credentials & Repositories |
| Kind / points | transport / 3 |
| Responsibility | 原bodyless/no-store GET返回同库Node和最近完整历史观察安全视图，供Nodes及Dashboard同份只读consumer。 |
| Input | *http.Request（原PathValue id唯一目标，无body/query解码）与NodeDetailReader 原无body的同Node detail请求读取独立可缺online观察。 |
| Output | common Result[{node,observation,read_at}]；Node七snake_case字段，observation可空；64位整数十进制string；Cache-Control:no-store observation另可缺node_a_cycle安全九字段，fixed计划interval_seconds及duration_ns为十进制string，daily/weekly/monthly计划仅kind/first_reset_at两键。 observation另含可缺xray_online安全身份/原时间及有限安全原因；成功[]不等缺/失败。 #2165 正常版本面板沿同份Node detail读取原已保存观察/来源时间，最近观察不冒当前运行确认，零SSH/零写。 #2292 可缺 sing_box_runtime，安全三字段/有限错误、duration精确，独立运行没有Node时钟；实例段原wire保持。 |
| Caller / actor | C02-F01;C29-F02;C29-F01;C29-F04 |
| Calls | C03-F04;C02-F02;C02-F03 |
| State / side effect | 当前bodyless GET一次C03-F04，不调用DecodeJSON、不SSH/保存/入账/同步/初始化Draft。缺Node404、未采集200/null、依赖503、真实读取或解析错500；safe common error/request_id与cause保持。原catalog C02-F02为规划调用，不代表此GET实际调用。 新段仅同库安全历史投影；可消费目标关联/段隔离保持，无新HTTP入口或读侧执行。 online只扩同份安全详情字段，不新建endpoint/reader/SSH/业务写；缺段/错误独立，目标关联/原完整raw校验和HTTP真实读取失败保持。身份数由成功原ClientID列表长度取得，不承诺人数/连接数/现在在线。 #2292 仍只用原已存详情，不发SSH/write/Task；两个正常入口同次读取原版本来源和分列实例错误，不代表当前/ready/applied。 |
| Result / debug | API_NODE_GET；不输出原raw、stderr、秘密或私有路径。 xray_online只公开有限安全原因，原safe common error/request_id保持。 |
| Minimal verification | 本题可缺/坏段隔离、成功目标关联/安全ID和错误、原GetNodeDetail同份consumer、真实官方VLESS双流/HY2→CLI/raw/HTTP/Dashboard及同DB-key回看/读取失败恢复/PM预先不同输入亲验材料见 docs/pm/PM09/workers/node-online-observation.md。 #2160已通过shared日周月边界/短月恢复/纳秒与fixed兼容、原A/B真实SQLite后段回滚/迟报/重复/重开、正常两页和官方Core。PM派前不同Ibis literal/新DB-key独立亲验A离线/B正常cadence、当次收据、四纯GET/26表差量归因、真读错恢复/六控件、同key新PID与原calendar载体；原失败和范围见[日历合同](../pm/PM10/workers/calendar-auto-cycle.md#pm-独立验收与产品收口)。旧完整恢复/WARP矩阵按未变版本复用。 #2165 必要source/effective/recovery/record及strict receipt、固定计划/slot/两目标映射/完整REST-Web均独立通过；PM派前不同业务输入与正式自构建完整正常现场、144原件/双SQLite/当前限制/一次旧pair恢复/同库重开及先限资源保全已核，精确证据/原失败/arm64构建边界见 docs/pm/PM07/workers/normal-core-update.md。 |
| Worker task | C02-F10;docs/pm/PM09/workers/node-latest-details.md;docs/pm/PM10/workers/node-a-auto-cycle.md;docs/pm/PM09/workers/node-online-observation.md;docs/pm/PM10/workers/calendar-auto-cycle.md |
| Paths | internal/controller/httpapi/nodes/get.go;internal/controller/app/node_detail_integration_test.go |


## C02-F11 — `HandleUpdateNode(w,r)`

| Field | Current contract |
|---|---|
| Owner | PM02 / Node Inventory, Credentials & Repositories |
| Kind / points | transport / 3 |
| Responsibility | Patch node. |
| Input | node_id/patch |
| Output | Node |
| Caller / actor | C02-F01;C29-F02 |
| Calls | C03-F02;C02-F02;C02-F03 |
| State / side effect | 只做注册/传输适配；副作用由所列领域callee负责。 |
| Result / debug | API_NODE_UPDATE |
| Minimal verification | 按本函数明确行为选择最小验证；无固定单元/集成数量、覆盖率或形式 Gate。 |
| Paths | internal/controller/httpapi |
| Worker task | C02-F11 |


## C02-F12 — `HandleDeleteNode(w,r)`

| Field | Current contract |
|---|---|
| Owner | PM02 / Node Inventory, Credentials & Repositories |
| Kind / points | transport / 3 |
| Responsibility | Delete Controller node record. #2009当前入口bodyless exact-ID，只通过C03-F03受限删除未使用Node；完整级联/远端卸载仍后继。 |
| Input | DELETE /api/v1/nodes/{id} 的原native PathValue exact node_id；bodyless/noquery，无options/cascade，Web encodeURIComponent一次，不DecodeJSON。 |
| Output | HTTP200原common envelope/data恰DeleteReport{id: exactNodeID}；404 NOT_FOUND、409 CONFLICT、503 UNAVAILABLE、500 INTERNAL_ERROR/generic internal error，原request_id/cause及writer error保持。 |
| Caller / actor | C02-F01;C29-F02 |
| Calls | C03-F03;C02-F03 |
| State / side effect | 只path/context传输适配，一次C03-F03.NodeDeleter，再原C02-F03写真实结果。missing非幂等success，C01-F09所列十来源（含node_observations及node_traffic_history）任何empty/disabled/zero/历史终态占用CodeConflict409；真实SQL/tx保原500/cause/request_id，不改common或泄漏SQL/secret。新bodyless handler不读body/query，无preview/依赖扫描/batch或新Function。 #2009交付时的八来源/ABORT证明保持原范围；#2011新增node_observations来源/FK证明，不重写旧验收。 #2065仅新增node_traffic_history任意行的同tx占用来源及FK RESTRICT；仅history引用也拒绝，原确认/冲突/common/genericDelete和历史验收不改，无历史级联清理。 |
| Result / debug | API_NODE_DELETE；同ID确定commit结果与安全失败码/request_id分列，SQL cause仅内部保留；saved与list失败由实际Web consumer区分。 |
| Minimal verification | #2009已由同Role接续PM独立完整审fixed/provider/四source及派工前不同literal外部input/expected/oracle，用新DB-key-normalbinary亲跑正常embedded SPA/原HTTP/SQLite通过：40浏览器结果/19完整快照/15非空表全行列BLOB/fullschema，真实误建/Cancel零DELETE/exact单删同ID单字段与真list/emptyDraft-zeroA占用409/AFTER DELETE非FK先写后ABORT零partial原confirm显式恢复/同key新Controller-browser已删缺席及幸存控件回读。全schema33→34→33仅显式trigger，18完整相邻比较含两shutdown只准明确Node Create/Delete差量；11polling诊断与独立其它表0写分列，12正常命令及runner exit0。原五Go八guard逐表/真实事务及七Web REST-component-TS-normalbuild成功raw按未变产品复用，旧exit143原失败保留；typedtrust/Task/history仅保全交互，不新证SSH/Core/cache。完整外部输入/source/hash/命令与限制取 docs/pm/PM02/workers/unused-node-delete.md#pm-独立验收与收口。 |
| Paths | internal/controller/httpapi;internal/controller/httpapi/nodes/delete.go;internal/controller/httpapi/nodes/delete_test.go |
| Worker task | docs/pm/PM02/workers/unused-node-delete.md;docs/pm/PM09/workers/node-latest-details.md |


## C02-F13 — `HandleTestNodeSSH(w,r)`

| Field | Current contract |
|---|---|
| Owner | PM02 / Node Inventory, Credentials & Repositories |
| Kind / points | transport / 3 |
| Responsibility | Run SSH test. |
| Input | path node_id；无请求体，用户显式触发fresh SSH test |
| Output | 成功原六字段SSHTestResult DTO dns/connect/auth/command/uname/os_release；记录key、endpoint或旧未知endpoint待确认时HTTP409 common-shape error.details安全trust challenge，不含key bytes或secret。 |
| Caller / actor | C02-F01;C29-F02 |
| Calls | C03-F06;C02-F03 |
| State / side effect | 只运输C03-F06结果；先errors.As识别typed trust challenge，再沿原四阶段503/common映射。普通验证不更新既有变化key/地址；确认取消零mutation。safe详情仅type/node_id/trusted{endpoint可null,algorithm,fingerprint,version字符串,confirmed}/observed{endpoint,algorithm,fingerprint}。其他HTTP输入输出规则不改。 |
| Result / debug | API_NODE_SSH_TEST |
| Minimal verification | 按本函数明确行为选择最小验证；无固定单元/集成数量、覆盖率或形式 Gate。 |
| Worker task | docs/pm/PM02/workers/node-onboarding.md |

## C02-F14 — `HandleProbeNode(w,r)`

| Field | Current contract |
|---|---|
| Owner | PM02 / Node Inventory, Credentials & Repositories |
| Kind / points | transport / 3 |
| Responsibility | bodyless POST /nodes/{id}/probe接受一次真实node.probe Task，HTTP202只表示接受。 |
| Input | 路径node_id；bodyless，无探测配置覆盖 |
| Output | 原九字段Task/common envelope；不存在404、缺provider503、其余原common错误 |
| Caller / actor | C02-F01;C29-F01 |
| Calls | C03-F07;C02-F02;C02-F03 |
| State / side effect | 只做注册/传输适配；副作用由所列领域callee负责。 |
| Result / debug | API_NODE_PROBE |
| Minimal verification | 按本函数明确行为选择最小验证；无固定单元/集成数量、覆盖率或形式 Gate。 #2056公共seam/真实双入口/Task/纯读/重开及发行证据见 docs/pm/PM09/workers/node-health-probe.md。 |
| Worker task | C02-F14;docs/pm/PM09/workers/node-health-probe.md |

## C02-F15 — `HandleBootstrapNode(w,r)`

| Field | Current contract |
|---|---|
| Owner | PM03 / SSH Transport & Node Bootstrap |
| Kind / points | transport / 3 |
| Responsibility | 接受已存在Node的显式管理安装，调用Bootstrap service冻结计划并入共享Dispatcher。 |
| Input | path NodeID；精确对象 {node_release,core:{type,version,api_address},retry_of?}，必填非null字符串，拒重复/未知/尾随值。Xray 26.7.28 取可信组件，26.11.9 取 .3，历史 .2 仅供同计划重试。sing-box 新建 1.14.4 配 v0.1.7-pm07.13、1.14.5 配 v0.1.7-pm07.16。1.14.4 的历史 .1、.4、.5、.6、.7、.12 仅供原明确失败的同计划重试。API 均为显式 loopback。 |
| Output | 202 common envelope + 完整queued九字段Task；400/404/409/依赖不可用沿common。 |
| Caller / actor | C02-F01;C29-F02 |
| Calls | C07-F09;C02-F02;C02-F03 |
| State / side effect | 无公开URL/digest/arch/runtime override；不写Draft/策略/revision，不把202当管理完成。 |
| Result / debug | 安全领域error_code/Task关联；请求/凭据/配置正文不进入Task日志。 |
| Minimal verification | 见PM03 bootstrap-managed-node唯一任务：官方Core/同源health、真实systemd由PM验证；公开发行及HTTP→自下载最终验收分开记实。 |
| Paths | internal/controller/httpapi/bootstrap |
| Worker task | docs/pm/PM03/workers/bootstrap-managed-node.md |


## C02-F16 — `HandleCloneNode(w,r)`

| Field | Current contract |
|---|---|
| Owner | PM15 / Reuse, Static Export & Template Repository |
| Kind / points | transport / 3 |
| Responsibility | thin HTTP只decode→一次C08-F05复合克隆→common Result，不在handler分步提交Node/Draft/A。 |
| Input | POST /api/v1/nodes/{id}/clone；path为已有保存source NodeID；精确五required/non-null字段alias:string/host:string/port:integer/credential:string/api_address:string，原Create四字段与显式APIAddress；不接已有target/Document/local/identity/secret/reset/deploy选项。 saved source资格/完整Document保值按docs/pm/PM15/workers/vless-node-reuse.md，五输入/四结果原合同保持。 |
| Output | HTTP200 common data恰node/draft/source/node_policy；node沿原Go-cased7字段，draft为newID/显式version2/完整Document/新时间/applied空，source为实际node_id/draft_version/saved_at，node_policy为null或精确{node_id,quota_bytes,node_usage_mode,reset_policy:null}四键；node_id对应实际new NodeID、quota/mode保原义及lossless整数，fixed/recent计划不复制。Clone REST仅本方法严格四键/null，缺字段/非null计划/未知字段拒绝，不加旧三键兼容或fallback、不扩共享isNodeQuota。失败无data/request_id/code保持。 |
| Caller / actor | C02-F01;C29-F02 |
| Calls | C08-F05;C02-F02;C02-F03 |
| State / side effect | 新增入口strict五字段，原common一JSON/1MiB及旧standalone wire保持；所有副作用由F05同caller tx承担，HTTP失败无partial data，不自动SSH/Bootstrap/Compile/Push。 node/NodeClone共享整份资格为两P0 active inbound、原六active outbound加ordinary VLESS：typed service_uuid空，RAW/XHTTP/WS/gRPC matching非nil对象（{}有效），none或TLS/Reality matching对象；id missing/null/empty、level nil/0按原typed保存，不加Compile认证gate；internal/dual/非string service_uuid/坏matching仍拒绝，inactive arms保值。源A只quota/mode，fixed/recent计划和历史不复制；模板替换保目标A是另一命令。完整xui-draft/v1四组/schema/Core/ID-tag/顺序/default-dependency-common-download引用、远端id-level与typed/opaque/RawMessage大整数/presence/所有inactive/ProfileRefs/UI/配置秘密保值；不逐出站映射/重排/补Freedom-route/修复坏配置。 |
| Result / debug | 原common安全error/request_id；strict五字段一次callee，无新增event日志。400 INVALID_ARGUMENT/API_BAD_JSON、404 NOT_FOUND、409 CONFLICT、503 UNAVAILABLE、500 INTERNAL_ERROR；provider原cause/writer error保留但不吐配置/秘密/SQL。 本轮ordinary整份资格复用原诊断；完整配置/身份/策略保全与保存-Compile-运行分层按docs/pm/PM15/workers/vless-node-reuse.md。 |
| Minimal verification | 普通VLESS整份新增状态转换：node CRUD/current安全view、source显式Save不追随/Update后旧实例保持/Delete仅定义；正常Templates原未配置及最终确认全Binding空替换、正常Nodes新Clone/独立完整Document与A quota-mode不带计划。原Xray四matching和rich下载实际控件独立Save、同DB-key新PID/profile实际回读、预封完整Document/full12逐key-type-value-order-整数及明确ID路由；新增资格路径必要失败/全Tx零partial、全当前schema/每表全部列行BLOB与非零身份A-B/水位历史保全。focused Go/实际受影响Web-REST/TS/normal embedded build。独立source-input-seal与实际验收只取docs/pm/PM15/workers/vless-node-reuse.md；#2119及原未变guard/事务/已验协议证明按原版本复用，不重跑旧矩阵。 #2121必要Clone REST精确四键/reset_policy:null及null策略、0/大整数保持，缺字段/非null计划/额外字段拒绝；原正常Nodes成功消费的PM独立亲验证据见本任务PM验收节。 |
| Paths | internal/controller/httpapi/templates/clone_node.go;internal/controller/httpapi/templates/clone_node_test.go;internal/controller/app/node_clone_integration_test.go |
| Worker task | docs/pm/PM15/workers/vless-node-reuse.md |


## C02-F17 — `HandleGetDraft(w,r)`

| Field | Current contract |
|---|---|
| Owner | PM17 / Drafts, Revisions & Configuration Workspace |
| Kind / points | transport / 3 |
| Responsibility | Return editable Draft. |
| Input | node_id |
| Output | DraftView (`draft`, `node_clients`) |
| Caller / actor | C02-F01;C29-F04;C29-F08;C29-F09 |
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
| Output | common Result envelope；data为F02真实持久drafts.Draft（node_id/draft_version/document/created_at/updated_at/last_applied_revision），request_id贯通；HandlePatchDraft返回error |
| Caller / actor | C02-F01;C29-F04 |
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
| Caller / actor | C02-F01;C29-F04 |
| Calls | C10-F05;C02-F02;C02-F03 |
| State / side effect | 单次 DraftValidator.ValidateDraft 消费 C10-F05；Xray 做原 IR 校验，sing-box 先渲染再调用官方 1.14.4 校验（无 TLS 为中心 checker，合法普通 RAW、path-only WS 或 service-name-only gRPC TLS 经原可信 SSH 在所选节点执行，真实官方拒绝仍 data/valid=false，未能执行零报告503）。不保存/初始化、不推进 applied、不 Push。成功或配置失败报告走 data，ok 仅表示取得报告，配置结果读 valid；零报告运行失败保持失败。PM00 BuildController/BuildRouter 已生产装配同库 ValidationService 与本 POST 路由，见 PM00 draft-validate-composition。 #2298 普通 Hysteria2 必需 TLS，沿所选 Node 原固定官方 checker；原失败/未应用/零报告边界不变。 |
| Result / debug | API_DRAFT_VALIDATE 仅事件标识；坏 body 400 API_BAD_JSON；零报告错误按 common 映射（缺 Draft 404、invalid 400、unavailable 503、私有码/未知 500）；配置报告保留 warning/首个 finding 的 severity/code/message/object_id/object_type/path，直接方法保留原 cause 并 join writer error。 |
| Minimal verification | 真实 HTTP→F05→生产 migrations/SQLite/Draft/PM04→BuildNodeIR；warning、配置失败真实 object/path、缺 Draft 零创建、真实闭库运行故障失败、成功失败 Draft 不变/reopen、成功身份不变/reopen；注入仅证明 context/path/单次调用及 provider/writer cause。见 PM17 F19 task。 |


## C02-F20 — `HandleCompileDraft(w,r)`

| Field | Current contract |
|---|---|
| Owner | PM17 / Drafts, Revisions & Configuration Workspace |
| Kind / points | transport / 3 |
| Responsibility | 一次消费真实C10-F06，薄传输完整编译预览/映射/Warnings/Validation/Trace；精确HTTP合同见PM17 F20 task。 |
| Input | POST /api/v1/nodes/{id}/draft/compile 的 id/context；common.DecodeJSON空结构请求，{}及null接受，unknown忽略；无target/Core/API/patch override |
| Output | CompileDraftResponse：CompiledNode全部14字段顶层snake_case（含service_identities/relay_outbounds）；json为RawMessage最终JSON对象，其余值和嵌套类型原样保留；common envelope/request_id 嵌套compiler导出字段不重塑，InboundBinding.ServiceIDs与trace.service保同次产物。 sing-box 的 json 是同一冻结输入生成的原生配置，仍经原 envelope 运输。 #2298 普通 HY2 输出实际 native hysteria2、users.name/password、udp_timeout=60s、Node TLS 引用和实际 InboundBinding.Protocol=hysteria2；不改变 DTO。 |
| Caller / actor | C02-F01;C29-F04 |
| Calls | C10-F06;C02-F02;C02-F03 |
| State / side effect | 只读适配，不创建/保存Draft、不改version/applied、不Push；PM00 [#1286](https://github.com/wcyws/xui/pull/1286) 已接通生产 router/app，同一 DB/transactor 与 Draft/Client repositories 构造 PreviewService 并注入 POST handler。 |
| Result / debug | API_DRAFT_COMPILE仅事件标识；坏body API_BAD_JSON；provider错误沿common映射，保留cause/writer error |
| Minimal verification | 最小真实HTTP→F06→迁移/SQLite/PM04→BuildNodeIR/CompileNode；可读JSON/Trace同源、重开无写、缺Draft不建行、必要失败/context/cause。 |


## C02-F21 — `HandleDiffDraft(w,r)`

| Field | Current contract |
|---|---|
| Owner | PM17 / Drafts, Revisions & Configuration Workspace |
| Kind / points | transport / 3 |
| Responsibility | 只读Diff传输；NewDiffHandler注入DraftDiffer，复用common result，不生成配置或业务默认。 |
| Input | bodyless GET /api/v1/nodes/{id}/draft/diff；精确path nodeID/context，无override、不调DecodeJSON |
| Output | 200 common envelope data为完整DraftDiff；来源/current/applied及两组结构化changes保数值与missing/null |
| Caller / actor | C02-F01;C29-F04 |
| Calls | C10-F07;C02-F03 |
| State / side effect | 200 compared明确changed布尔；no_applied_revision明确applied/changed null。缺Draft/revision404，wrongNode409，generic invalid400/unavailable503，真实Compiler/私有码沿common通常500；保request_id/cause/writer错误，无副作用。 |
| Result / debug | 沿现common错误映射，无新API code，safe details及原cause，不输出凭据。 |
| Minimal verification | production Controller同库注入/GET注册、实际来源/两层差异与纯读/关键HTTP失败及嵌入SPA真实consumer，见PM17 #1837。 |


## C02-F22 — `HandlePushNode(w,r)`

| Field | Current contract |
|---|---|
| Owner | PM07 / Controller Deployment & Push Planning |
| Kind / points | transport / 3 |
| Responsibility | 适配已保存配置的显式Push，返回真实持久Task。 |
| Input | request context/path nodeID；body必须为{}，null/额外字段/错误类型拒绝，无配置/Core/Slot覆盖。 |
| Output | 202 common envelope，data为已持久queued node.push Task（原九字段、data.id定位）；预检失败走原common错误。 |
| Caller / actor | C02-F01;C29-F10 |
| Calls | C19-F04;C02-F02;C02-F03 |
| State / side effect | NewPushHandler消费NodePusher.PushNodeConfig一次；不解析Draft/身份/策略，不自行执行Node。浏览器请求结束不取消已接受任务；不扩公共Task字段。 sing-box 在建 revision、读 Node A/B 和接受 Task 前返回 503。 |
| Result / debug | 复用common安全错误和请求 ID。正式 sing-box 前置拒绝附 error.details.reason=sing_box_push_prerequisites，其他错误保留既有响应。接受仅表示 queued，实际结果由既有 Task GET/List 读取。 |
| Minimal verification | #1789 TestCenterPushProductionChain：真实BuildController/StartController HTTP接受、override拒绝、Task GET/List九字段、保存与applied分离；见PM07 task/PR #1790。 |


## C02-F23 — `HandleListRevisions(w,r)`

| Field | Current contract |
|---|---|
| Owner | PM17 / Drafts, Revisions & Configuration Workspace |
| Kind / points | transport / 3 |
| Responsibility | 列出安全历史元数据供明确选版，绝不输出Frozen.Clients/认证/完整配置；列表包含可能仅Prepare的历史，不标全部已应用。 |
| Input | bodyless GET /api/v1/nodes/{id}/revisions；原request context/path id；NewListRevisionsHandler注入F11。 |
| Output | 200原common envelope的RevisionSummary[]，仅revision_id/node_id/draft_version/created_at；draft_version来自历史Frozen.Draft、created_at原UTC，真实empty[]。 |
| Caller / actor | C02-F01;C29-F04 |
| Calls | C10-F11;C02-F03 |
| State / side effect | 一次F11后投影；bodyless GET不DecodeJSON，不写Draft/revision/Task/applied、不触发编译/SSH/Push，无分页/筛选/revision_number/成功标签。 |
| Result / debug | 沿common/request_id及F25日志；Unavailable/provider错误/writer cause保持，真实错误不伪empty。 |
| Minimal verification | 真实BuildController/BuildRouter列表与Web consumer，四字段安全投影/empty[]/错误保留；最小证据见PM17 revision-restore任务。 |
| Paths | internal/controller/httpapi/drafts/list_revisions.go; internal/controller/httpapi/drafts/list_revisions_test.go |
| Worker task | docs/pm/PM17/workers/revision-restore.md |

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
| Responsibility | 返回完整全局Client列表；复用现单个Client响应映射和common writer。 |
| Input | bodyless GET /api/v1/clients，原request context；无业务query/filter/pagination，不DecodeJSON |
| Output | HTTP200 common envelope，data为现snake_case完整八字段GlobalClient[]，空[] |
| Caller / actor | C02-F01;C29-F08 |
| Calls | C02-F03;C09-F12 |
| State / side effect | 只传原context/ClientFilter{}到C09-F12，按provider顺序逐项映射八字段；不构造DB/service、初始化或触发任何保存/Push。服务和writer失败沿common code/request_id及原cause（含join），原Create/Get合同保持。 |
| Result / debug | API_CLIENT_LIST；common code/request_id与原cause，unavailable503/持久失败500，无凭据日志 |
| Minimal verification | 正常BuildController同SQLite创建两个Client→GET完整列表/empty与原Get一致、重开保持；common503/500/cause/writer join与bodyless证明通过，REST/public页面及现场证据见[PM04 #1825独立验收](../pm/PM04/workers/client-list-workspace.md#pm独立验收与交付)。 |
| Paths | internal/controller/httpapi/clients/list.go |
| Worker task | docs/pm/PM04/workers/client-list-workspace.md |


## C02-F26 — `HandleCreateClient(w,r)`

| Field | Current contract |
|---|---|
| Owner | PM04 / Clients, Node Bindings & Repositories |
| Kind / points | transport / 3 |
| Responsibility | Create global identity. |
| Input | CreateClientRequest |
| Output | GlobalClient |
| Caller / actor | C02-F01;C29-F08 |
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
| Caller / actor | C02-F01;C29-F08 |
| Calls | C02-F03;C09-F11 |
| State / side effect | 只调用C09-F11一次，完整GlobalClient经common envelope返回；不调用DecodeJSON，不构造持久依赖。 |
| Result / debug | API_CLIENT_GET |
| Minimal verification | 按本函数明确行为选择最小验证；无固定单元/集成数量、覆盖率或形式 Gate。 |


## C02-F28 — `HandleUpdateClient(w,r)`

| Field | Current contract |
|---|---|
| Owner | PM04 / Clients, Node Bindings & Repositories |
| Kind / points | transport / 3 |
| Responsibility | 解码新身份PATCH，调用单一原子ClientUpdater并映射真实包装与安全错误。 |
| Input | PATCH /api/v1/clients/{id}；非空JSON对象，精确name/email/vless_uuid/hy2_auth，遗漏保留、显式null/空/首尾空白/unknown拒绝；同key最后值生效，最后null无效 |
| Output | HTTP200 common envelope data={client:原八字段响应,affected_node_ids:全部实际绑定ID ASC含disabled}；无绑定[]；原GET/List/Create wire不变 |
| Caller / actor | C02-F01;C29-F08 |
| Calls | C09-F02;C02-F02;C02-F03 |
| State / side effect | common.DecodeJSON处理空/损坏/非对象/类型/trailing为API_BAD_JSON400；null/{}及语义字段为INVALID_ARGUMENT400。NotFound404、协议UNIQUE Conflict409、Unavailable503、其他SQL/read/commit500；原cause/request_id/writer error保持。只此新PATCH exact keys，不改变原Create/Get/List/assign；不发Push/SSH或写Binding/A/B。 |
| Result / debug | API_CLIENT_UPDATE |
| Minimal verification | 本题真实SQLite事务/冲突/关联读取与commit失败回滚/重开、HTTP精确PATCH及页面consumer；PM固定head生产证明见 docs/pm/PM04/workers/client-identity-update.md#pm独立验收与交付。 |


## C02-F29 — `HandleDeleteClient(w,r)`

| Field | Current contract |
|---|---|
| Owner | PM04 / Clients, Node Bindings & Repositories |
| Kind / points | transport / 3 |
| Responsibility | 真实全局Client删除的薄HTTP适配与DeleteReport输出。 |
| Input | bodyless DELETE /api/v1/clients/{id}，Go path value为唯一精确目标；不读body/query、不DecodeJSON或别名 |
| Output | HTTP200 common data={client_id,affected_node_ids}；完整node_id ASC含disabled，无Binding[]；404 NOT_FOUND、400 INVALID_ARGUMENT、503 UNAVAILABLE、500 INTERNAL_ERROR，原request_id/cause/writer错误保持 |
| Caller / actor | C02-F01;C29-F08 |
| Calls | C09-F03;C02-F03 |
| State / side effect | NewDeleteHandler消费注入ClientDeleter并传原context/path目标；领域mutation交C09-F03。成功只证明中心删除，未Push/应用未核对；未读body不新增DecodeJSON依赖；旧GET/Create/PATCH八字段响应保持。 |
| Result / debug | API_CLIENT_DELETE |
| Minimal verification | 本题最小同库原子删除/完整disabled节点范围/历史保全/实际SQL失败回滚、原Get/List/重开及原Compiler/显式Push与嵌入SPA证明见 docs/pm/PM04/workers/client-delete-workspace.md。 |
| Paths | internal/controller/httpapi/clients/delete.go; internal/controller/httpapi/clients/delete_test.go |
| Worker task | docs/pm/PM04/workers/client-delete-workspace.md |

## C02-F30 — `HandleAssignClient(w,r)`

| Field | Current contract |
|---|---|
| Owner | PM04 / Clients, Node Bindings & Repositories |
| Kind / points | transport / 3 |
| Responsibility | Assign shared identity to node. |
| Input | POST /api/v1/clients/{id}/assign；path唯一ClientID；body对象精确必填node_id:string/inbound_ids:string[]/enabled:boolean；缺失/null/unknown拒绝，false/[]有效 |
| Output | 200 common envelope data精确node_id/client_id/inbound_ids/enabled/created_at/updated_at，来自F16真实返回；request_id保持 |
| Caller / actor | C02-F01;C29-F08 |
| Calls | C09-F04;C02-F02;C02-F03 |
| State / side effect | 新F30独立strict carrier，仅三必填字段，拒绝client_id/time/credential/Traffic及其null值；格式/类型API_BAD_JSON400，缺失/null/extra INVALID_ARGUMENT400；provider NotFound404/Unavailable503/persistence500沿common和cause。只调用F04，不改既有Create/Get decoder，不写Draft/Traffic/Task/revision或Push。 |
| Result / debug | API_CLIENT_ASSIGN；拒绝Traffic/额外字段，真实false/[]与provider readback；错误request_id/cause及writer error保持，不输出凭据。 |
| Minimal verification | 公共HTTP严格carrier、false/[]、真实404/持久失败；生产同库route双Node保存/重开/Compiler真实JSON，见PM04 client-binding-workspace。 |


## C02-F31 — `HandlePatchNodeClient(w,r)`

| Field | Current contract |
|---|---|
| Owner | PM04 / Clients, Node Bindings & Repositories |
| Kind / points | transport / 3 |
| Responsibility | 单节点既有Binding presence PATCH的薄传输适配；只调用C09-F05，拒绝全部非两字段输入。 |
| Input | 原PATCH /api/v1/nodes/{node}/clients/{client}，path keys node/client；单一JSON object只准inbound_ids:string[]与enabled:bool且至少一项；遗漏保留、false/[]有效，null/未知/身份/Traffic字段拒绝。 |
| Output | HTTP200原common envelope/data六字段Binding与真实UTC readback；错误无data，原400/404/503/500与code/request_id/details，不虚造成功。 |
| Caller / actor | C02-F01;C29-F08 |
| Calls | C09-F05;C02-F02;C02-F03 |
| State / side effect | #2218冻结合同：复用原UpdateClient RawMessage presence、DecodeJSON/WriteResult，null/未知/类型/语法/大小沿同域规则，缺行404不create；不额外读取Draft/写身份或策略，不发SSH/F12/Task/Compile/Push。正常Clients两个独立Save消费，完整assign/unassign不变；最终实现/验收取本Task。 |
| Result / debug | API_NODE_CLIENT_PATCH；拒绝 quota/expiry/reset |
| Minimal verification | 原common单JSON/type/presence/null/unknown/Traffic拒绝；false/[]真实六字段/UTC，缺pair/Unavailable和真实SQL500无data/cause/rollback；同生产app/router/REST/SPA及正常链见本Task。 |


## C02-F32 — `HandleResetClientTraffic(w,r)`

| Field | Current contract |
|---|---|
| Owner | PM10 / Traffic, Quota & Node Autonomy |
| Kind / points | transport / 3 |
| Responsibility | 仅适配显式Client周期reset与202 Task；副作用归C23-F08，结果从原Task GET手动读取。 |
| Input | bodyless POST /api/v1/clients/{id}/traffic/reset；path是唯一原精确Client ID，不读取或解释body，不调用DecodeJSON。 |
| Output | common envelope/request_id；HTTP202完整queued九字段Task，不表示中心已reset或Node已执行。缺Client404/provider或Dispatcher不接受503/已知冲突409/其他500沿原安全common映射。 |
| Caller / actor | C02-F01;C29-F08 |
| Calls | C23-F08;C02-F03 |
| State / side effect | HandleResetClientTraffic调用注入ClientTrafficResetter，empty body且只用PathValue(id)；resetAcceptedWriter将成功200映为202，原common安全错误及writer返回保留。HTTP请求只负责检查/创建，已接受Task用进程ctx执行；不直接SQL/F12/SSH、不增加同步poll或重试。 |
| Result / debug | HTTP只输出真实Task/common安全错误；Task payload依本域固定安全合同，不输出cause/secret。 |
| Minimal verification | #1829 PM独立验证真实Controller/migrations/SQLite/F11/HTTP202/Task→周期提交→当前F12/SSH/CLI/UDS/Agent/官方Xray，B耗尽拒绝→reset后新连接可用、disabled仍拒、离线目标保中心提交与其他Node事实；history/watermarks/原时间/A/raw保持、迟报/duplicate、缺用量/真实零/缺策略/SQL与结果持久失败、取消/旧任务不重放，真实嵌入SPA显式POST/手动Task/账本刷新和失败保编辑。服务管理命令隔离宿主；未重跑旧VM或全历史矩阵，详见 docs/pm/PM10/workers/client-b-reset.md。 |
| Paths | internal/controller/httpapi/traffic/reset_client.go |
| Worker task | docs/pm/PM10/workers/client-b-reset.md |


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
| Responsibility | 适配已有Node的明确Core版本安装，调用同库C18-F04一次；安装与Save/Push分开。 |
| Input | 准确 path node_id，query core=xray 或 sing-box（缺省 Xray），严格单对象{version}；仅所选内核清单内 bare/v-tag，非对象/null/unknown/非法值沿原common错误。 |
| Output | 202原九字段queued Task，kind=node.core.install；原common envelope。受理前参数/真实Node/依赖失败零Task/SSH。 |
| Caller / actor | C02-F01;C29-F04 |
| Calls | C18-F04;C02-F02;C02-F03 |
| State / side effect | 只传输适配与safe错误；仅支持已登记内核选择，不提供 URL/arch/hash/runtime override，不自动 Save/Push/重放。 |
| Result / debug | 原API_BAD_JSON/INVALID_ARGUMENT/NOT_FOUND/UNAVAILABLE及安全request_id；不公开private plan/cause。 |
| Minimal verification | 按本函数明确行为选择最小验证；无固定单元/集成数量、覆盖率或形式 Gate。 #2165 必要source/effective/recovery/record及strict receipt、固定计划/slot/两目标映射/完整REST-Web均独立通过；PM派前不同业务输入与正式自构建完整正常现场、144原件/双SQLite/当前限制/一次旧pair恢复/同库重开及先限资源保全已核，精确证据/原失败/arm64构建边界见 docs/pm/PM07/workers/normal-core-update.md。 |


## C02-F37 — `HandleGetNodeTraffic(w,r)`

| Field | Current contract |
|---|---|
| Owner | PM10 / Traffic, Quota & Node Autonomy |
| Kind / points | transport / 3 |
| Responsibility | Return node/inbound/outbound/client counters. |
| Input | GET /api/v1/nodes/{id}/traffic，bodyless，path为精确目标。 |
| Output | common envelope包裹C23-F04真实NodeTrafficView；保持null/[]/int64/time和安全错误。 |
| Caller / actor | C02-F01;C29-F02 |
| Calls | C23-F04;C02-F03 |
| State / side effect | 薄传输适配，读取无Task或采集/入账；缺身份404，不可达/无可用观察503，内部失败500按现common映射。 |
| Result / debug | API_TRAFFIC_GET |
| Minimal verification | 按本函数明确行为选择最小验证；无固定单元/集成数量、覆盖率或形式 Gate。 |
| Worker task | docs/pm/PM10/workers/node-a-traffic.md |

## C02-F38 — `HandleResetNodeTraffic(w,r)`

| Field | Current contract |
|---|---|
| Owner | PM10 / Traffic, Quota & Node Autonomy |
| Kind / points | transport / 3 |
| Responsibility | Reset node cycle. |
| Input | POST /api/v1/nodes/{id}/traffic/reset；bodyless，不解释body ID/scope/flags。 |
| Output | HTTP202原queued九字段Task；接受不是Node reset或执行完成。 |
| Caller / actor | C02-F01;C29-F02 |
| Calls | C23-F06;C02-F03 |
| State / side effect | 只做注册/传输适配；副作用由所列领域callee负责。 |
| Result / debug | API_TRAFFIC_NODE_RESET |
| Minimal verification | 按本函数明确行为选择最小验证；无固定单元/集成数量、覆盖率或形式 Gate。 |
| Worker task | docs/pm/PM10/workers/node-a-traffic.md |

## C02-F40 — HandleGetClientTraffic(w,r) / HandleGetClientObservation(w,r) / HandleGetClientCycle(w,r) / HandleGetClientSync(w,r)

| Field | Current contract |
|---|---|
| Owner | PM10 / Traffic, Quota & Node Autonomy |
| Kind / points | transport / 3 |
| Responsibility | 传输一份持久全局Client B用量与全部节点已入账lifetime/来源时间，区别无记录与真实零；不提供当前同步/执行事实。 新增独立observation只传目标安全B/时间/值比较，不修改原traffic wire。 新attached cycle GET只投影同DB一次已提交plan-progress-result，已commit/那次safe F12/未知收据及historical分列。 附属普通同步尝试纯GET沿F05读取历史与本次比较，不与原traffic/observation/cycle混同。 |
| Input | bodyless GET /api/v1/clients/{id}/traffic；PathValue id与request context，无body/query输入，不DecodeJSON 附属bodyless GET /api/v1/clients/{id}/observation，同原native PathValue唯一目标，不DecodeJSON。 新bodyless GET /api/v1/clients/{id}/traffic/cycle仅原PathValue id和请求ctx，无DecodeJSON/业务query/body。 附属bodyless GET /api/v1/clients/{id}/traffic/sync仅原native PathValue id/request context，无新query/body/别名或DecodeJSON。 |
| Output | common success 200 envelope：data.client_id、usage(null或四个非负int64与received_at)、watermarks([]或全部六字段水位)。int64原样JSON integer、UTC RFC3339Nano；404 NOT_FOUND/500 INTERNAL_ERROR/503 UNAVAILABLE沿common，request_id/header保持 附属 GetClientObservation 合同：ClientID、center_b(value/unknown_reason/read_at)、nodes(node_id/node_alias/binding_enabled/value/unknown_reason/observed_at/received_at/read_at/comparison)，完整nullable B三字段和UTC纳秒时间、same/different/unknown；详情取唯一任务。 common200/400/404/503/原500、安全request_id，failure无data，no-store。 新ClientCycleView为exact client_id/reset_policy/plan_id/recent_plan_id/next_reset_at/last_reset_at/last_committed_at/last_cycle/last_failure/read_at，null/历史association/未知保真实；common200/no-store，missing身份404、provider503、实际SQL/parse500保cause/writer。 #2160该cycle view的strict reset_policy为fixed三键或daily/weekly/monthly两键，无日历interval；原lossless int64与UTC/null保持。 普通同步尝试为F05固定ClientSyncView，200/null无记录；空id400、真实身份缺404、依赖缺503、实际读/解码/关联错500无data，common envelope/request_id/no-store。 |
| Caller / actor | C02-F01;C29-F08 |
| Calls | C23-F05;C02-F03 |
| State / side effect | NewClientTrafficHandler经真实身份检查service读取原账本，只映射snake_case DTO并使用WriteAPIResultContext，不读body、不写库/刷新时间、不重新求和或触发采集/F12/Push/reset。保底层cause与writer error；历史解绑贡献保留，水位不是每Node B周期。 附属handler只调GetClientObservation与原common result，GET no-store，原错误cause及writer error保留。附属读链先C09-F07核真实Client/全部当前Binding含disabled，再C23-F12纯getter判当前B，每Node一次C03-F04原安全持久详情；只有精确Node/Client且可用确认client_eligibilities取B，decisions/流量/旧回执不补值。缺政策/观察/可用确认/Client未知，真DB/完整解析/错目标失败零整体保cause；无全局读事务/SSH/写/同步或新parser。same/different仅历史值比较，不确认现在在线/同步/执行。 新handler仅GetClientCycle与原WriteAPIResultContext；samecommittedview/null语义由F05，同exactID/target校验。read_at本次读不更新已有时间，GET不写/触发due/F12/SSH/Task/reset；原账本/观察接口与pure边界保持，不据cycle历史成功推当前online/execute。 NewClientSyncHandler只调GetClientSync和原common writer；保原cause及writer error，零业务写/SSH/F11/F12/周期/Task/Push/reset。 |
| Result / debug | API_TRAFFIC_CLIENT_GET；只记安全目标ID/结果，不输出凭据 API_TRAFFIC_CLIENT_OBSERVATION_GET，仅安全目标与原诊断，不输出raw/其他Client/boot/secret。；cycle仅安全目标/阶段与原cause诊断，safeDTO不输出SQL/秘密/raw stdout/config。 API_TRAFFIC_CLIENT_CYCLE_GET；仅安全Client目标和原cause诊断，读不写。 API_TRAFFIC_CLIENT_SYNC_GET仅安全Client目标和成功布尔，错误不把旧成功当本次可读。 |
| Minimal verification | 真实同Controller/migrations/SQLite/F11→GET→嵌入SPA：双Node贡献、历史解绑、大int64、原纳秒时间、Usage空/零、空/零水位、404/真实读取与网络失败、刷新/切换保编辑及重开只读；完整证明与边界见 docs/pm/PM10/workers/client-traffic-read.md。未改Node/SSH/Core/enforcement引用既有证据。 #2016已由PM本人审fixed diff/实际provider并换独立literal、新DB/key亲跑正常Controller/HTTP/embeddedSPA；原Push/SSH/CLI/UDS/Agent/官方Core产生positive raw并由未改默认完整poller持久化，原stdout/BLOB hash相同。同key新process/browser保原观察/接收时间；真实SQLite读500无data、手动恢复及原编辑保持。全部16表schema/columns/rows/BLOB、GET零写零SSH/defaultpoll独立分类，以及相关Go/REST/component/TS/正常build均通过；原输入、来源/hash/实际命令与隔离限制取 docs/pm/PM10/workers/client-observation.md#pm-独立验收与产品收口。 #2050当前B fixed真实normal生产入口、同库原子merge/clear-progress、取消wait及纯读/同DB-key新browser的定向材料与PM亲验取 docs/pm/PM10/workers/client-b-auto-cycle.md#pm独立验收与产品收口，原已验provider不重跑无关矩阵。 #2160已通过shared日周月边界/短月恢复/纳秒与fixed兼容、原A/B真实SQLite后段回滚/迟报/重复/重开、正常两页和官方Core。PM派前不同Ibis literal/新DB-key独立亲验A离线/B正常cadence、当次收据、四纯GET/26表差量归因、真读错恢复/六控件、同key新PID与原calendar载体；原失败和范围见[日历合同](../pm/PM10/workers/calendar-auto-cycle.md#pm-独立验收与产品收口)。旧完整恢复/WARP矩阵按未变版本复用。 本题 #2168 的跨独立F12/真实SQLite次序、原业务cause与登记/完成SQL错误分工、正常生产材料及独立亲验入口：docs/pm/PM10/workers/client-sync-readback.md。 |
| Implementation paths | internal/controller/httpapi/traffic/client_traffic.go;internal/controller/httpapi/traffic/client_traffic_test.go;internal/controller/httpapi/traffic/client_observation.go;internal/controller/httpapi/traffic/client_observation_test.go;internal/controller/httpapi/traffic/client_cycle.go;internal/controller/httpapi/traffic/client_cycle_test.go;internal/controller/httpapi/traffic/client_sync.go;internal/controller/httpapi/traffic/client_sync_test.go |
| Worker task | docs/pm/PM10/workers/client-traffic-read.md;docs/pm/PM10/workers/client-observation.md;docs/pm/PM10/workers/client-b-auto-cycle.md;docs/pm/PM10/workers/calendar-auto-cycle.md;docs/pm/PM10/workers/client-sync-readback.md |


## C02-F41 — `Handler.ServeHTTP(list)`

| Field | Current contract |
|---|---|
| Owner | PM11 / Encrypted Relay & Repository |
| Kind / points | transport / 3 |
| Responsibility | 正常Relay List薄HTTP适配，调用原领域provider。 |
| Input | GET，无body或filter override；列表读取全部安全link。 |
| Output | []View，成功200 common envelope。 |
| Caller / actor | C02-F01;C29-F04 |
| Calls | C20-F11;C02-F02;C02-F03 |
| State / side effect | 只注册/运输；create/update/deploy对象拒绝null/unknown字段，保真实domain错误/common envelope/request_id；不泄露私有credential/key。保存/部署实际副作用由所列callee负责。 |
| Result / debug | API_RELAY_LIST；接受Task非运行成功，保存非Push，删除失败保准确引用path。 |
| Minimal verification | 按本函数明确行为选择最小验证；无固定单元/集成数量、覆盖率或形式 Gate。 |


## C02-F42 — `Handler.ServeHTTP(create)`

| Field | Current contract |
|---|---|
| Owner | PM11 / Encrypted Relay & Repository |
| Kind / points | transport / 3 |
| Responsibility | 正常Relay Create薄HTTP适配，调用原领域provider。 |
| Input | POST对象：source_node_id/landing_node_id/source_inbound_ids/mode及平铺Connection七字段。 |
| Output | MutationResult，成功200 common envelope。 |
| Caller / actor | C02-F01;C29-F04 |
| Calls | C20-F01;C02-F02;C02-F03 |
| State / side effect | 只注册/运输；create/update/deploy对象拒绝null/unknown字段，保真实domain错误/common envelope/request_id；不泄露私有credential/key。保存/部署实际副作用由所列callee负责。 |
| Result / debug | API_RELAY_CREATE；接受Task非运行成功，保存非Push，删除失败保准确引用path。 |
| Minimal verification | 按本函数明确行为选择最小验证；无固定单元/集成数量、覆盖率或形式 Gate。 |


## C02-F43 — `Handler.ServeHTTP(update)`

| Field | Current contract |
|---|---|
| Owner | PM11 / Encrypted Relay & Repository |
| Kind / points | transport / 3 |
| Responsibility | 正常Relay Update薄HTTP适配，调用原领域provider。 |
| Input | PATCH path relay_id及仅Connection七字段可选对象；固定Node对/模式/入口集合。 |
| Output | MutationResult，成功200 common envelope。 |
| Caller / actor | C02-F01;C29-F04 |
| Calls | C20-F07;C02-F02;C02-F03 |
| State / side effect | 只注册/运输；create/update/deploy对象拒绝null/unknown字段，保真实domain错误/common envelope/request_id；不泄露私有credential/key。保存/部署实际副作用由所列callee负责。 |
| Result / debug | API_RELAY_UPDATE；接受Task非运行成功，保存非Push，删除失败保准确引用path。 |
| Minimal verification | 按本函数明确行为选择最小验证；无固定单元/集成数量、覆盖率或形式 Gate。 |


## C02-F44 — `Handler.ServeHTTP(delete)`

| Field | Current contract |
|---|---|
| Owner | PM11 / Encrypted Relay & Repository |
| Kind / points | transport / 3 |
| Responsibility | 正常Relay Delete薄HTTP适配，调用原领域provider。 |
| Input | DELETE path relay_id，无请求body解释。 |
| Output | MutationResult，成功200 common envelope。 |
| Caller / actor | C02-F01;C29-F04 |
| Calls | C20-F08;C02-F02;C02-F03 |
| State / side effect | 只注册/运输；create/update/deploy对象拒绝null/unknown字段，保真实domain错误/common envelope/request_id；不泄露私有credential/key。保存/部署实际副作用由所列callee负责。 |
| Result / debug | API_RELAY_DELETE；接受Task非运行成功，保存非Push，删除失败保准确引用path。 |
| Minimal verification | 按本函数明确行为选择最小验证；无固定单元/集成数量、覆盖率或形式 Gate。 |


## C02-F45 — `Handler.ServeHTTP(deploy)`

| Field | Current contract |
|---|---|
| Owner | PM11 / Encrypted Relay & Repository |
| Kind / points | transport / 3 |
| Responsibility | 正常Relay Deploy薄HTTP适配，调用原领域provider。 |
| Input | POST path relay_id，body {}，无override。 |
| Output | 原九字段TaskResponse[]，顺序landing/source，成功200 common envelope。 |
| Caller / actor | C02-F01;C29-F04 |
| Calls | C20-F13;C02-F02;C02-F03 |
| State / side effect | 只注册/运输；create/update/deploy对象拒绝null/unknown字段，保真实domain错误/common envelope/request_id；不泄露私有credential/key。保存/部署实际副作用由所列callee负责。 |
| Result / debug | API_RELAY_DEPLOY；接受Task非运行成功，保存非Push，删除失败保准确引用path。 |
| Minimal verification | 按本函数明确行为选择最小验证；无固定单元/集成数量、覆盖率或形式 Gate。 |


## C02-F46 — `certificates.NewHandler(service,"issue")`

| Field | Current contract |
|---|---|
| Owner | PM12 / Domain, Cloudflare & Certificate Autonomy |
| Kind / points | transport / 3 |
| Responsibility | 同router已注册的本域issue薄HTTP adapter。 |
| Input | required profile_id；path精确NodeID |
| Output | HTTP202 queued九字段Task；kind certificate.issue |
| Caller / actor | C02-F01;C29-F12 |
| Calls | C21-F07;C02-F02;C02-F03 |
| State / side effect | 复用common envelope/错误与request context；POST经原DecodeJSON，required缺/null/类型与值失败，unknown字段沿common，不加alias。 Issue/renew接受Task不代表已完成；无独立policy REST。 |
| Result / debug | 原common request_id/安全错误，无新增日志协议。 |
| Minimal verification | TestCertificatesNormalSaveReadAndInterruptedTask：正常HTTP保存/安全列表/真实filter/同DB-key重开/Node引用；旧仓储参数SQL按原来源适配。 |
| Paths | internal/controller/httpapi/certificates/handlers.go |
| Worker task | docs/pm/PM12/workers/node-certificate-autonomy.md |

## C02-F47 — `certificates.NewHandler(service,"renew")`

| Field | Current contract |
|---|---|
| Owner | PM12 / Domain, Cloudflare & Certificate Autonomy |
| Kind / points | transport / 3 |
| Responsibility | 同router已注册的本域renew薄HTTP adapter。 |
| Input | required profile_id；path精确NodeID |
| Output | HTTP202 queued九字段Task；kind certificate.renew |
| Caller / actor | C02-F01;C29-F12 |
| Calls | C21-F08;C02-F02;C02-F03 |
| State / side effect | 复用common envelope/错误与request context；POST经原DecodeJSON，required缺/null/类型与值失败，unknown字段沿common，不加alias。 Issue/renew接受Task不代表已完成；无独立policy REST。 |
| Result / debug | 原common request_id/安全错误，无新增日志协议。 |
| Minimal verification | TestCertificatesNormalSaveReadAndInterruptedTask：正常HTTP保存/安全列表/真实filter/同DB-key重开/Node引用；旧仓储参数SQL按原来源适配。 |
| Paths | internal/controller/httpapi/certificates/handlers.go |
| Worker task | docs/pm/PM12/workers/node-certificate-autonomy.md |

## C02-F48 — `certificates.NewHandler(service,"status")`

| Field | Current contract |
|---|---|
| Owner | PM12 / Domain, Cloudflare & Certificate Autonomy |
| Kind / points | transport / 3 |
| Responsibility | 同router已注册的本域status薄HTTP adapter。 |
| Input | bodyless精确NodeID |
| Output | HTTP200 StatusView |
| Caller / actor | C02-F01;C29-F12 |
| Calls | C21-F09;C02-F03 |
| State / side effect | 复用common envelope/错误与request context；GET仅调用本域reader，列表不执行远端；Node status只读snapshot。 Issue/renew接受Task不代表已完成；无独立policy REST。 |
| Result / debug | 原common request_id/安全错误，无新增日志协议。 |
| Minimal verification | TestCertificatesNormalSaveReadAndInterruptedTask：正常HTTP保存/安全列表/真实filter/同DB-key重开/Node引用；旧仓储参数SQL按原来源适配。 |
| Paths | internal/controller/httpapi/certificates/handlers.go |
| Worker task | docs/pm/PM12/workers/node-certificate-autonomy.md |

## C02-F49 — `HandleSystemUpgrade(w,r)`

| Field | Current contract |
|---|---|
| Owner | PM13 / System Operations |
| Kind / points | transport / 3 |
| Responsibility | 严格模式薄adapter只接受原Task；upgrade副作用由C25-F03执行。 |
| Input | 原PathValue exact persisted NodeID；body恰一个required非null string mode=upgrade/dist-upgrade，重复/unknown/missing/null/非string/非法JSON400，不TrimSpace/alias/任意参数。 |
| Output | 202原queued九字段Task，匹配node_id/kind=node.system.upgrade；missing404/unavailable503/真实create-DB失败500，原common安全envelope/request_id/cause/writer error。 |
| Caller / actor | C02-F01;C29-F13 |
| Calls | C25-F03;C02-F02;C02-F03 |
| State / side effect | 沿原common.DecodeJSON单JSON/1MiB/EOF与局部严格mode解码，调用RunSystemUpgrade一次；原Task和accepted writer/schema/common不改，router真实注册原planned route。无query命令输入、自动重试/索引刷新/reboot或NodeIPC。 |
| Result / debug | API_SYSTEM_UPGRADE；原202仅接受，不冒完成/所有最新/重启。 |
| Minimal verification | 精确两mode/body错误、真实Node/runtime/create结果与原common错误/202；normal Controller/System/Task/SSH和独立亲验见 docs/pm/PM13/workers/system-upgrade.md。 |
| Paths | internal/controller/httpapi/systemops/system_upgrade.go;internal/controller/httpapi/systemops/system_upgrade_test.go |
| Worker task | docs/pm/PM13/workers/system-upgrade.md |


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
| Responsibility | 准确三字段内核包安装的薄HTTP adapter。 |
| Input | native PathValue的精确Node ID；单一JSON恰含必填非null string name/version/architecture，无命令/URL/额外参数 |
| Output | HTTP202原九字段queued Task、准确Node/kind=node.kernel.install和所选三字段payload；原common错误/code/request_id |
| Caller / actor | C02-F01;C29-F13 |
| Calls | C25-F05;C02-F02;C02-F03 |
| State / side effect | 只DecodeJSON并核body形状、一次调用C25-F05及WriteAPIResult；不在HTTP读SSH/安装、替换选择或等apt完成。依赖503、invalid400、missing404及真实500保原cause/writer错误；202只表示原Dispatcher接受queued Task。 |
| Result / debug | 原common安全错误/request_id；不公开命令/认证/任意原始cause |
| Minimal verification | 按本函数明确行为选择最小验证；无固定单元/集成数量、覆盖率或形式 Gate。 #2022准确三字段/202、真实apt/dpkg、SQL-SSE-Tasks/同DB-key重开、失败与不重放验证见 docs/pm/PM13/workers/kernel-install.md#pm-独立验收与收口。 |
| Paths | internal/controller/httpapi/systemops/kernel_install.go;internal/controller/httpapi/systemops/kernel_install_test.go |
| Worker task | C02-F51;docs/pm/PM13/workers/kernel-install.md |

## C02-F52 — `HandleNodeReboot(w,r)`

| Field | Current contract |
|---|---|
| Owner | PM13 / System Operations |
| Kind / points | transport / 3 |
| Responsibility | bodyless精确Node reboot HTTP adapter，消费C25-F07并沿原common返回202 queued Task。 |
| Input | 原POST /api/v1/nodes/{id}/system/reboot精确path id；无body/query业务输入，无DecodeJSON。 |
| Output | HTTP202 common envelope原九字段queued Task kind=node.reboot、原node_id；依赖缺503/Node缺404/真实failure沿原common和Request-ID。 |
| Caller / actor | C02-F01;C29-F13 |
| Calls | C25-F07;C02-F03 |
| State / side effect | thin adapter仅一次RebootNode(r.Context(),r.PathValue(id))并复用原common writer成功200→202；不读body、不启动第二执行器、解释payload或伪rebooted。HTTP请求结束不取消已接受process Task；202只接受，真实结果读原Tasks。 |
| Result / debug | API_NODE_REBOOT；真202queued只接受，失败保domain/writer cause与安全common code/request_id。 |
| Minimal verification | thin bodyless精确encoded ID/202原九字段、typed-nil unavailable、domain及writer错误focused通过；#2026 PM独立用户VM/Debian12、产品操作前v2/新Node-DBkey正常embedded SPA：原System installed-default52→一次bodyless202 Task/原共享SSH→17.625秒不同真实boot并完整308包/85service、运行52；真实block exit1/无新boot和350秒标准关机延迟在300秒内unknown、后来只读新boot不改旧Task；SQL=GET=SSE=DOM、同key新Controller/四新browser零POST、6旧queued/running保null0或7及观察不重放，全17表/schema/各列行BLOB、Node6表/配置身份账本限制/hostkeys及reboot boot输入保全通过。实际版本/原件/局限见 docs/pm/PM13/workers/node-reboot.md#pm-独立验收与收口；原accepted provider证明不扩大，无Core或Docker部署声明。 |
| Paths | internal/controller/httpapi/systemops/node_reboot.go;internal/controller/httpapi/systemops/node_reboot_test.go;internal/controller/httpapi/router.go |
| Worker task | docs/pm/PM13/workers/node-reboot.md |

## C02-F53 — `HandleRunCommand(w,r)`

| Field | Current contract |
|---|---|
| Owner | PM13 / System Operations |
| Kind / points | transport / 3 |
| Responsibility | 正常System单次命令的原HTTP入口；局部严格输入、一次领域调用及原Task202/common错误适配。 |
| Input | POST /api/v1/nodes/{id}/commands；path唯一精确Node，body恰一个required非null string command，拒重复/unknown/其他JSON值；沿原单JSON/1MiB/EOF。 |
| Output | 原common/no-store/request_id HTTP202 queued九字段Task kind=node.custom.command且node_id为目标；输入400/缺Node404/runtime503/create500，安全cause/writer error保原链。 |
| Caller / actor | C02-F01;C29-F13 |
| Calls | C25-F11;C02-F02;C02-F03 |
| State / side effect | 沿原DecodeJSON解码RawMessage后局部验证唯一command与空白/NUL，不trim/规范化或添加执行前缀，领域服务复核命令并处理Node/Task/执行。只一次调用C25-F11，回原九字段Task接受视图；不实现SSH、持久授权、重试或另一套日志/wire。原Request-ID、Cache-Control与writer/cause语义保持。 |
| Result / debug | 原request_id与安全common错误诊断；202仅接受，实际结果由原GET/events/Tasks读取，不输出认证或任意dependency诊断。 |
| Minimal verification | strict command body/重复未知缺项null/类型/trailing与真实202九字段Node-kind、400/404/503/500、原root注册和PM正常System-Task-SSH证明见 docs/pm/PM13/workers/custom-command.md。 |


## C02-F54 — `HandleStartDD(w,r)`

| Field | Current contract |
|---|---|
| Owner | PM14 / DD/Reinstall & Backup/Restore |
| Kind / points | transport / 3 |
| Responsibility | 创建并启动单节点DD任务；参数明确，阶段结果真实。 |
| Input | POST /api/v1/nodes/{id}/dd，严格os_version/target_disk/bootstrap/confirm四键；无query，nested两固定Core与精确发行。 |
| Output | HTTP202 common/no-store envelope中的原node.dd queued九字段Task；输入/目标/冲突/依赖错误沿原common。 |
| Caller / actor | C02-F01;C29-F13 |
| Calls | C26-F01;C02-F02;C02-F03 |
| State / side effect | 只做注册/传输适配；副作用由所列领域callee负责。 |
| Result / debug | 安全common错误与原Task；不回显敏感输入或raw。 |
| Minimal verification | 严格两POST输入/common202九字段Task；正常System确认/Cancel、原Task只读回看，复用DD合同固定版本证据。 |


## C02-F55 — `HandleExportSubscription(w,r)`

| Field | Current contract |
|---|---|
| Owner | PM15 / Reuse, Static Export & Template Repository |
| Kind / points | transport / 3 |
| Responsibility | LAN静态导出薄适配原F09；同Function附属all-clients将显式集合薄适配F07，沿原common envelope/error mapper。 |
| Input | 原POST /api/v1/subscriptions/export接受完整ExportRequest，source缺省applied/显式saved_draft、raw/base64/xray_json与原selection/endpoint/TLS/native单选端口保持；附属POST /api/v1/subscriptions/export/all-clients接受{clients:[]ExportRequest}非空且精确ClientID唯一。 #2204原Selection附属endpoint_source=manual/hostname_binding，绑定模式host/SNI为空且port明确；新字段直接原typed请求，详见 docs/pm/PM12/workers/hostname-binding.md。 |
| Output | common envelope原ExportResult（保标准URI或GECKO/Sudoku/header-custom native可空URI及同次artifact）；附属ExportAllClientsResult含按序client_id/entry_name/原完整result及同次ZIP artifact或null，外层application/zip encoding=base64，不生成第二份内层文件。; #2214同次VLESS单TCP Sudoku native URI-null/artifact及两Client原ZIP；mixed raw unsupported任一缺artifact整ZIP-null；#2222单TCP header-custom沿同次完整native artifact/URI-null消费，raw/Base64 unsupported与mixed整ZIP-null保持 #2226 HY2单UDP header-custom同次完整native可URI-null；原raw/Base64 unsupported/artifact-null及mixed整ZIP-null保持。 #2228/#2232 原静态单项/集合响应携带 HY2 单 mkcp/有序 UDP native 的原完整 artifact/URI-null 或精准行诊断；全选有 artifact 才有同次 ZIP，缺项整包 null，原 envelope/wire 不变。 #2230 原单项和集合响应承载 VLESS 有序 TCP 组合的完整 native artifact 或精准行诊断，沿原 URI-null、逐项结果与 ZIP 空语义。 |
| Caller / actor | C02-F01;C29-F15 |
| Calls | C02-F02;C02-F03;C24-F09;C24-F07 |
| State / side effect | 原单项DecodeJSON→F09→WriteJSON保持；附属DecodeJSON→F07→WriteJSON。原INVALID_ARGUMENT400/API_BAD_JSON400/真实Client-Node缺404/mandatory cause503或500/源限制unsupported200-null保持，集合mandatory零整体结果无partial；只读无Save/Push/另取source。#1986实现与PM独立新p2亲验已通过。 #2204原F09/F07运输明确source及endpoint模式，不在HTTP层补hostname/Profile/当前Draft或另读配置，原errors/rows/artifact保持。; #2214复用原结果/文件消费，无新请求/DTO/编码/默认/内层重建；source/身份/当前资格保持；#2222复用原PreparedEndpoint与文件结果，不新增source/认证/请求或内层生成，全部原限制与无partial保持 #2226沿同次原source/历史auth/显式endpoint与当前Binding/B/A/runtime，不增provider/请求/身份/内层生成器；URI-null不等于已运行，原blocked/unsupported/mandatory零partial保持。 #2228/#2232 透传原单项 F09/集合 F07 的 HY2 单 mkcp/有序 UDP 结果，不新 DTO/route/生成器/来源；raw/Base64 与 mixed 整 ZIP-null、原 status/error cause、mandatory 零整体结果及无写入保持。 #2230 沿原 F09/F07、DecodeJSON 和 error mapper 传递 VLESS 组合结果，source、格式及 mandatory 零整体结果依原规则。 |
| Result / debug | API_EXPORT_SUBSCRIPTION；附属API_EXPORT_ALL_CLIENTS，逐Client原safe reasons与cause保持，不把Context作API details/泄raw或凭据。 |
| Minimal verification | 原thin HTTP/common/error与native已交按未改版本复用；#1986已验证集合typed wire/读取前拒绝、all-null/mandatory零结果cause、实际路由同实例和正常SPA ZIP Blob/解出原文件消费；PM独立新p2见 docs/pm/PM15/workers/all-clients-export.md。 #2204正常同source消费/手填/原文件/集合字节与最小失败见 docs/pm/PM12/workers/hostname-binding.md。 GECKO native已由PM派前不同Bamboo input-v2/expected新p1亲验正常Save/同库重开/Compile/显式Push/原Blob/固定Core双向载荷与错PSK拒绝恢复、applied X/Save-only Y、业务blocked/raw-Base64和ZIP原字节；两Go包含query-only与source/observation一次、两Dialog/TypeScript/正常build通过。最小材料、原件及本地bridge准确限制只取docs/pm/PM15/workers/hy2-gecko-native.md；旧标准URI/native证明保持原范围。 #2211 单UDP Sudoku完整FinalMask十字段/alias/null/uint32原值、同source一次/SQL query_only与原Clients Blob/ZIP由Worker Acer及PM不同预封Willow正常Save-重开Compile-显式Push applied-固定Core双向/仅错PSK拒绝/原Blob恢复分别取证；完整退出值与旧unknown限制见docs/pm/PM15/workers/hy2-sudoku-native.md。; PM3457同f38原Clients完整native预览/Blob、两Client同次ZIP全bytes及mixed对照，既有失效/request-token/HTTP零写不变；#2222真实provider/当前资格/source隔离/零写与同次ZIP直接检查通过，Worker Pine RAW/TLS和PM不同预封Ilex WS/TLS正常Save-重开Compile-显式Push applied-原Blob固定Core双向、两向仅错header拒绝/原文件恢复、Save-only Y及ZIP第二Client原文件消费分别取证；精确源、材料和未测组合见docs/pm/PM15/workers/vless-tcp-header-custom-native.md #2226 fixed f10dbe52公共seam/真实provider focused0，W Alder和PM不同预封Rowan完整正常Save/重开/14字段Compile/单Push/原Blob-Core/有限负控恢复/source/两Client原ZIP分别通过；standalone只证本例窗口，精确原件及未完生命周期见docs/pm/PM15/workers/hy2-udp-header-custom-native.md。 #2228 原 SQLite 有序 UDP 与 Sudoku 非末位拒绝、Lichen/PM 独立 Garnet 正常 Save/重开/Compile/Push/原 Blob/两 Client ZIP/错序恢复及 source 资格，仍只属 docs/pm/PM15/workers/hy2-udp-mask-chain-native.md 的既有范围。#2232 定向真实 SQLite/HTTP RED→GREEN 核 mkcp 单项/组合原值与重复、DNS 字节边界、applied/saved 历史身份、当前资格、精确坏字段、ZIP 原 bytes/整包 null、query_only；PM 两 Go 包通过。PM 独立 r3 完成 X/Y 正常 Save/同 DB-key 新 Controller-profile回读、两完整14字段 Compile、单 POST/原 preview/Blob、同次两 Client ZIP原字节；固定官方 Core 消费原 Blob及ZIP第二原文件完整双向，AES 单错值零marker/恢复原Blob后双向及Y/资格通过。r2原curl28已据固定Core blocked target定位本人测试marker allow缺项，原件/封存保持。唯一W完整delivered且尚未accepted；PM从94c4d687自构建的一次VM23真实SSH/CLI bootstrap/Agent/systemd、显式单Push六阶段succeeded/applied及Node/Core revision身份、原applied Blob/同次ZIP第二原文件完整双向、AES唯一错值/原Blob恢复、Save-only Y/历史applied X/当前资格均经事前v5全量独审通过。1519源/五binary、九组21原canonical/auth/SSH/unit精确归回、八远端/三Controller进程退出及端口释放另核；VM23已由SUP亲核接回writer=null、稳定SUP保管；完整normal/PM最终产品review合格。PM负责原PR正常合并与唯一W验收，SUP核完整PM交付并接受PM，实际PR/Role状态取原Issue/消息箱。证据与边界见 docs/pm/PM15/workers/hy2-mkcp-legacy-native.md。 #2230 HTTP export 包与 PM 精确头的实际单项、双 Client ZIP、raw/Base64 和混合 ZIP-null 响应通过。证据见 docs/pm/PM15/workers/vless-tcp-mask-chain-native.md。 #2271 中文客户端同一草稿两名绑定的下载及真实无已应用来源，见 docs/pm/PM07/workers/sing-box-2271.md。 |
| Implementation paths | internal/controller/httpapi/export/static.go; internal/controller/httpapi/export/static_test.go; internal/controller/httpapi/export/all_clients.go; internal/controller/httpapi/export/all_clients_test.go |
| Worker task | docs/pm/PM15/workers/all-clients-export.md;docs/pm/PM12/workers/hostname-binding.md;docs/pm/PM15/workers/hy2-gecko-native.md;docs/pm/PM15/workers/hy2-sudoku-native.md; docs/pm/PM15/workers/vless-tcp-sudoku-native.md; docs/pm/PM15/workers/vless-tcp-header-custom-native.md; docs/pm/PM15/workers/hy2-udp-header-custom-native.md; docs/pm/PM15/workers/hy2-udp-mask-chain-native.md; docs/pm/PM15/workers/vless-tcp-mask-chain-native.md; docs/pm/PM15/workers/hy2-mkcp-legacy-native.md; docs/pm/PM07/workers/sing-box-2271.md |


## C02-F56 — `HandleGetTask(w,r)`

| Field | Current contract |
|---|---|
| Owner | PM00 / Controller Platform, Store Core & Task Runtime |
| Kind / points | transport / 3 |
| Responsibility | Return task state. |
| Input | task_id |
| Output | Task #2165 Core安装payload保持原opaque领域值，stored success沿既有HTTP仅投影succeeded，不新增字段/状态或解释为已应用。 |
| Caller / actor | C02-F01;C29-F10;C29-F02;C29-F17;C29-F12;C29-F04 |
| Calls | C02-F03;C06-F10 |
| State / side effect | 只做注册/传输适配；副作用由所列领域callee负责。 |
| Result / debug | API_TASK_GET |
| Minimal verification | 按本函数明确行为选择最小验证；无固定单元/集成数量、覆盖率或形式 Gate。 #2018 PM独立预先输入/新DB-key正常executable与embedded SPA、真实SSH/CLI/UDS/Agent/Core成败、SQL后缀/分页/读错恢复/同库重开及GET零写零SSH通过；命令与原件见 docs/pm/PM00/workers/task-feedback.md#pm独立验收。 #2165 必要source/effective/recovery/record及strict receipt、固定计划/slot/两目标映射/完整REST-Web均独立通过；PM派前不同业务输入与正式自构建完整正常现场、144原件/双SQLite/当前限制/一次旧pair恢复/同库重开及先限资源保全已核，精确证据/原失败/arm64构建边界见 docs/pm/PM07/workers/normal-core-update.md。 |
| Worker task | C02-F56;docs/pm/PM00/workers/task-feedback.md |

## C02-F57 — `HandleTaskEvents(w,r)`

| Field | Current contract |
|---|---|
| Owner | PM00 / Controller Platform, Store Core & Task Runtime |
| Kind / points | transport / 3 |
| Responsibility | 校验cursor并初读，打开有界Task/log SSE。 |
| Input | bodyless GET /api/v1/tasks/{id}/events；after默认0、Last-Event-ID优先，均单一非负十进制int64 |
| Output | 初读common400/404/503/500；成功text/event-stream/no-store |
| Caller / actor | C02-F01;C29-F17 |
| Calls | C02-F05;C02-F03 |
| State / side effect | 不DecodeJSON；初读Task/日志成功才提交200，后续进入同repo stream。header优先但提供的query也须合法；输入失败不写Task/日志或运行SSH。 |
| Result / debug | API_TASK_EVENTS_FAILED；初读保common error/request_id/cause |
| Minimal verification | 按本函数明确行为选择最小验证；无固定单元/集成数量、覆盖率或形式 Gate。 #2018 PM独立预先输入/新DB-key正常executable与embedded SPA、真实SSH/CLI/UDS/Agent/Core成败、SQL后缀/分页/读错恢复/同库重开及GET零写零SSH通过；命令与原件见 docs/pm/PM00/workers/task-feedback.md#pm独立验收。 |
| Paths | internal/controller/httpapi;internal/controller/httpapi/tasks/events.go |
| Worker task | C02-F57;docs/pm/PM00/workers/task-feedback.md |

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


## C02-F59 — `Handler.Handle(w,r) [POST /api/v1/templates]`

| Field | Current contract |
|---|---|
| Owner | PM15 / Reuse, Static Export & Template Repository |
| Kind / points | transport / 3 |
| Responsibility | 明确saved source建立独立current三类型模板，ordinary VLESS完整node快照与原single-outbound资格一致。 |
| Input | 严格互斥三arm：outbound恰{type=outbound,name,source_node_id,source_outbound_id}四required/non-null string；inbound恰{type=inbound,name,source_node_id,source_inbound_id}四required/non-null string；node恰{type=node,name,source_node_id}三required/non-null string。name/source IDs非空不trim，unknown/mixed/null拒绝；只明确saved source.GetTx。outbound原六加ordinary gate及三引用合同按docs/pm/PM15/workers/vless-outbound-templates.md保持；node/NodeClone共享整份资格为两P0 active inbound、原六active outbound加ordinary VLESS：typed service_uuid空，RAW/XHTTP/WS/gRPC matching非nil对象（{}有效），none或TLS/Reality matching对象；id missing/null/empty、level nil/0按原typed保存，不加Compile认证gate；internal/dual/非string service_uuid/坏matching仍拒绝，inactive arms保值。完整整份合同见docs/pm/PM15/workers/vless-node-reuse.md。 |
| Output | actual type安全TemplateView：outbound/inbound仍十一top key及各自source-selector/reference精确arm；outbound schema xui-outbound-template/v1、原六加ordinary vless，references恰dependency_required/dialer_proxy_required/download_dialer_proxy_required三个required bool（false也输出），inbound仅原dialer bool。node仍十top key id/name/type/schema_version/version/source/created_at/updated_at/counts/environment，无protocol/references；source恰node_id/draft_version/saved_at，counts恰inbounds/outbounds实际长度。node对active ordinary VLESS以Outbound N命名parent/一层download address-port/interface、present TLS/Reality serverName及cert-key file；原六inactive VLESS不新增提示，原白名单保持；://或@?#值隐藏，不泄id/service_uuid/password/privateKey/headers/opaque/document/payload。 |
| Caller / actor | C02-F01;C29-F09 |
| Calls | C08-F01;C02-F02;C02-F03 |
| State / side effect | 原DecodeJSON一个对象/1MiB；按actual请求arm先核key集合再typed，required/null/unknown/mixed/type不符/空值400 INVALID_ARGUMENT，非对象/坏JSON/字段类型400 API_BAD_JSON。outbound仅download新key省略为空，显式null400 INVALID_ARGUMENT、非string400 API_BAD_JSON；source非空缺/空映射、source空而非空映射400。缺template/source/target/所选dependency或dialer目标404 NOT_FOUND；inbound default缺ID保持原400，歧义/空或重复dialer tag400；新tag或原inbound非零port冲突409 CONFLICT；seam503，SQL/坏snapshot/internal500安全message。原domain/writer cause/request_id保留、无data/partial/重试/secret；GET/List/Delete不读body/query。inbound/node原wire/错误及guard/替换保持。 原同一个WithTx：source.GetTx→完整snapshot/version1→CreateTx/readback新定义。node snapshot仍原五字段entity/3006 SQL和xui-node-template/v1，内含完整xui-draft/v1四组、schema/Core、ID-tag/顺序/default ID/dependency ID/common-download dialer tag、普通远端id-level、typed/opaque/RawMessage大整数/零值/nil-empty/全部transport-security-advanced-download与inactive/ProfileRefs/UI/配置秘密；不逐出站映射/重排/补Freedom或route、不解释opaque/修复坏配置。source Save不追随，Update/Delete定义不回写旧实例/后来Binding；source/template/target版本分列，无新schema/provider/历史表/cache/CAS/第二生成来源。原single-outbound/inbound快照和wire行为保持，不读local/Binding/GlobalClient/finalJSON。 |
| Result / debug | 无新增模板/API事件；原domain/writer cause/request_id与安全message保留，不记录payload/认证/秘密；saved/current/local/Compile/Core运行分开，不宣称Push/applied。 本轮ordinary整份资格复用原诊断；完整配置/身份/策略保全与保存-Compile-运行分层按docs/pm/PM15/workers/vless-node-reuse.md。 |
| Minimal verification | 普通VLESS整份新增状态转换：node CRUD/current安全view、source显式Save不追随/Update后旧实例保持/Delete仅定义；正常Templates原未配置及最终确认全Binding空替换、正常Nodes新Clone/独立完整Document与A quota-mode不带计划。原Xray四matching和rich下载实际控件独立Save、同DB-key新PID/profile实际回读、预封完整Document/full12逐key-type-value-order-整数及明确ID路由；新增资格路径必要失败/全Tx零partial、全当前schema/每表全部列行BLOB与非零身份A-B/水位历史保全。focused Go/实际受影响Web-REST/TS/normal embedded build。独立source-input-seal与实际验收只取docs/pm/PM15/workers/vless-node-reuse.md；#2119及原未变guard/事务/已验协议证明按原版本复用，不重跑旧矩阵。 |
| Paths | internal/controller/httpapi/templates/templates.go;internal/controller/httpapi/templates/templates_test.go;internal/controller/httpapi/router.go;internal/controller/httpapi/router_test.go;internal/controller/app/node_template_integration_test.go |
| Worker task | docs/pm/PM15/workers/vless-node-reuse.md |


## C02-F60 — `Handler.Handle(w,r) [PATCH /api/v1/templates/{id}]`

| Field | Current contract |
|---|---|
| Owner | PM15 / Reuse, Static Export & Template Repository |
| Kind / points | transport / 3 |
| Responsibility | 同actual type显式读取本次saved source更新独立current version，完整node和原single实例均不联动。 |
| Input | 严格互斥三arm：outbound恰{type=outbound,name,source_node_id,source_outbound_id}四required/non-null string；inbound恰{type=inbound,name,source_node_id,source_inbound_id}四required/non-null string；node恰{type=node,name,source_node_id}三required/non-null string。name/source IDs非空不trim，unknown/mixed/null拒绝；只明确saved source.GetTx。outbound原六加ordinary gate及三引用合同按docs/pm/PM15/workers/vless-outbound-templates.md保持；node/NodeClone共享整份资格为两P0 active inbound、原六active outbound加ordinary VLESS：typed service_uuid空，RAW/XHTTP/WS/gRPC matching非nil对象（{}有效），none或TLS/Reality matching对象；id missing/null/empty、level nil/0按原typed保存，不加Compile认证gate；internal/dual/非string service_uuid/坏matching仍拒绝，inactive arms保值。完整整份合同见docs/pm/PM15/workers/vless-node-reuse.md。 |
| Output | actual type安全TemplateView：outbound/inbound仍十一top key及各自source-selector/reference精确arm；outbound schema xui-outbound-template/v1、原六加ordinary vless，references恰dependency_required/dialer_proxy_required/download_dialer_proxy_required三个required bool（false也输出），inbound仅原dialer bool。node仍十top key id/name/type/schema_version/version/source/created_at/updated_at/counts/environment，无protocol/references；source恰node_id/draft_version/saved_at，counts恰inbounds/outbounds实际长度。node对active ordinary VLESS以Outbound N命名parent/一层download address-port/interface、present TLS/Reality serverName及cert-key file；原六inactive VLESS不新增提示，原白名单保持；://或@?#值隐藏，不泄id/service_uuid/password/privateKey/headers/opaque/document/payload。 |
| Caller / actor | C02-F01;C29-F09 |
| Calls | C08-F02;C02-F02;C02-F03 |
| State / side effect | 原DecodeJSON一个对象/1MiB；按actual请求arm先核key集合再typed，required/null/unknown/mixed/type不符/空值400 INVALID_ARGUMENT，非对象/坏JSON/字段类型400 API_BAD_JSON。outbound仅download新key省略为空，显式null400 INVALID_ARGUMENT、非string400 API_BAD_JSON；source非空缺/空映射、source空而非空映射400。缺template/source/target/所选dependency或dialer目标404 NOT_FOUND；inbound default缺ID保持原400，歧义/空或重复dialer tag400；新tag或原inbound非零port冲突409 CONFLICT；seam503，SQL/坏snapshot/internal500安全message。原domain/writer cause/request_id保留、无data/partial/重试/secret；GET/List/Delete不读body/query。inbound/node原wire/错误及guard/替换保持。 原同一个WithTx：current.GetTx/同actual type→本次source.GetTx→完整snapshot/version+1→UpdateTx/readback，保ID/created_at，只name/payload/updated_at。node snapshot仍原五字段entity/3006 SQL和xui-node-template/v1，内含完整xui-draft/v1四组、schema/Core、ID-tag/顺序/default ID/dependency ID/common-download dialer tag、普通远端id-level、typed/opaque/RawMessage大整数/零值/nil-empty/全部transport-security-advanced-download与inactive/ProfileRefs/UI/配置秘密；不逐出站映射/重排/补Freedom或route、不解释opaque/修复坏配置。source Save不追随，Update/Delete定义不回写旧实例/后来Binding；source/template/target版本分列，无新schema/provider/历史表/cache/CAS/第二生成来源。原single-outbound/inbound快照和wire行为保持，不读local/Binding/GlobalClient/finalJSON。 |
| Result / debug | 无新增模板/API事件；原domain/writer cause/request_id与安全message保留，不记录payload/认证/秘密；saved/current/local/Compile/Core运行分开，不宣称Push/applied。 本轮ordinary整份资格复用原诊断；完整配置/身份/策略保全与保存-Compile-运行分层按docs/pm/PM15/workers/vless-node-reuse.md。 |
| Minimal verification | 普通VLESS整份新增状态转换：node CRUD/current安全view、source显式Save不追随/Update后旧实例保持/Delete仅定义；正常Templates原未配置及最终确认全Binding空替换、正常Nodes新Clone/独立完整Document与A quota-mode不带计划。原Xray四matching和rich下载实际控件独立Save、同DB-key新PID/profile实际回读、预封完整Document/full12逐key-type-value-order-整数及明确ID路由；新增资格路径必要失败/全Tx零partial、全当前schema/每表全部列行BLOB与非零身份A-B/水位历史保全。focused Go/实际受影响Web-REST/TS/normal embedded build。独立source-input-seal与实际验收只取docs/pm/PM15/workers/vless-node-reuse.md；#2119及原未变guard/事务/已验协议证明按原版本复用，不重跑旧矩阵。 |
| Paths | internal/controller/httpapi/templates/templates.go;internal/controller/httpapi/templates/templates_test.go;internal/controller/httpapi/router.go;internal/controller/httpapi/router_test.go;internal/controller/app/node_template_integration_test.go |
| Worker task | docs/pm/PM15/workers/vless-node-reuse.md |


## C02-F61 — `Handler.Handle(w,r) [DELETE /api/v1/templates/{id}]`

| Field | Current contract |
|---|---|
| Owner | PM15 / Reuse, Static Export & Template Repository |
| Kind / points | transport / 3 |
| Responsibility | DELETE原Templates精确定义，三类型实例和后来关联不变。 |
| Input | path template_id；bodyless |
| Output | HTTP200 common envelope data=DeleteReport{template_id}；失败无data/原request_id |
| Caller / actor | C02-F01;C29-F09 |
| Calls | C08-F03;C02-F03 |
| State / side effect | bodyless，不调用DecodeJSON/不读取query；同common200/400/404/409/503/500与原request_id，不fake成功或重试；准确只运输安全metadata，Instantiate返回原已保存typed Draft但页面不dump，原source/身份/保存边界见唯一任务。 按actual type运送新inbound或原outbound safe view/删除定义，不读body/query，原wire/error保持；具体source/references互斥arm见docs/pm/PM15/workers/inbound-templates.md #1993 node删除仍只定义，不回写完整Document实例或后来Binding/身份；原Delete wire/错误保持，产品与PM独立新p2完整亲验已通过。 |
| Result / debug | 无新增API_TEMPLATE事件；common envelope/request_id，Handle保留domain与writer原cause；无payload/凭据日志 #1993沿原code/cause/request_id，无partial/内部秘密回显或重试；普通node预览无singular protocol。 |
| Minimal verification | 原#1988/#1990已交两类型CRUD/版本/同tx保存/原Save-Clients-新进程Compile与SQL/15表证明按未变版本复用，完整证据只取原任务；#1993相关三Go包/REST-page/TypeScript/normal嵌入SPA均exit0；PM本人51字段全新literal/fresh DB-key亲验38阶段：完整node CRUD/v1-v2-v3/只APIAddress及四组-ID-tag-引用保值、未配置target边界、原Save/Clients显式关联/同DB-key新Controller-browser两P0真实身份Compile、真实SQL500零partial及全部15表/schema含非零snapshot保全均通过。完整caller input/oracle/命令及独立PM亲验只取docs/pm/PM15/workers/node-templates.md；产品654e6b21/task143b9456与实际限制见唯一任务，不重跑旧accepted网络矩阵。 |
| Paths | internal/controller/httpapi/templates/templates.go;internal/controller/httpapi/templates/templates_test.go;internal/controller/httpapi/router.go;internal/controller/httpapi/router_test.go;internal/controller/app/node_template_integration_test.go |
| Worker task | docs/pm/PM15/workers/node-templates.md |


## C02-F62 — `Handler.Handle(w,r) [POST /api/v1/templates/{id}/instantiate]`

| Field | Current contract |
|---|---|
| Owner | PM15 / Reuse, Static Export & Template Repository |
| Kind / points | transport / 3 |
| Responsibility | 原单Tx实例化完整独立node配置含ordinary VLESS：未配置guard或明确全Binding空替换；原single-outbound三引用/inbound追加保持。 |
| Input | outbound无type原四required/non-null string target_node_id/tag/dependency_outbound_id/dialer_proxy_outbound_id，仅新增optional string download_dialer_proxy_outbound_id；新key省略为空、显式null INVALID_ARGUMENT、非string API_BAD_JSON。source非空引用各自明确目标ID，source空对应输入空，不造download/sockopt。inbound原六required字段（type/target/tag/port/default ID/dialer ID）和node原type/target/APIAddress三required string+仅可省略replace_document:true保持，均拒绝新download key含null；type=outbound alias/unknown/mixed拒绝。原single wire见docs/pm/PM15/workers/vless-outbound-templates.md；node current node/NodeClone共享整份资格为两P0 active inbound、原六active outbound加ordinary VLESS：typed service_uuid空，RAW/XHTTP/WS/gRPC matching非nil对象（{}有效），none或TLS/Reality matching对象；id missing/null/empty、level nil/0按原typed保存，不加Compile认证gate；internal/dual/非string service_uuid/坏matching仍拒绝，inactive arms保值。完整整份合同见docs/pm/PM15/workers/vless-node-reuse.md。 |
| Output | outbound恰{template_id,template_version,outbound_id,draft}；inbound原{template_id,template_version,inbound_id,draft}；node原{type=node,template_id,template_version,draft}。draft为commit后实际保存完整target，template_version取同Tx current；源Draft/template/target Draft版本独立。不加flat target_node_id/outbound_tag，失败零result/HTTP无data/原cause/request_id。 |
| Caller / actor | C02-F01;C29-F09 |
| Calls | C08-F04;C02-F02;C02-F03 |
| State / side effect | 原DecodeJSON一个对象/1MiB；按actual请求arm先核key集合再typed，required/null/unknown/mixed/type不符/空值400 INVALID_ARGUMENT，非对象/坏JSON/字段类型400 API_BAD_JSON。outbound仅download新key省略为空，显式null400 INVALID_ARGUMENT、非string400 API_BAD_JSON；source非空缺/空映射、source空而非空映射400。缺template/source/target/所选dependency或dialer目标404 NOT_FOUND；inbound default缺ID保持原400，歧义/空或重复dialer tag400；新tag或原inbound非零port冲突409 CONFLICT；seam503，SQL/坏snapshot/internal500安全message。原domain/writer cause/request_id保留、无data/partial/重试/secret；GET/List/Delete不读body/query。inbound/node原wire/错误及guard/替换保持。 原一个caller-owned WithTx：current TemplateRepo.GetTx→target.GetTx→ID/tag保留/三映射→C13-F01完整deep-copy→copyDraftTx+原Patch(full Outbounds append1)→SaveTx/version+1/readback→commit。仅target document/draft_version/updated_at三列，无缺行初始化/第二tx/cache/CAS/retry/自动Push。dependency按target唯一ID写ID；common与一层download dialer各自目标唯一ID在同Tx取唯一非空tag，source空对应输入空、不新造对象；旧六inactive VLESS下载同规则。保留现ID/typed dependency和inbound default dangling ID、所有outbound tags及in/out common dialers、每个outbound一层download非空tag含inactive/dangling；不扫opaque/修旧引用。失败rollback/零result/原cause/request_id，所有其它target组/旧outbounds值序/source/模板/旧实例/身份Binding/独立非零A-B/watermark/history/Node/revision/applied/Task/key保全；source==target合法，实例化不重读source。node完整快照和安全环境按docs/pm/PM15/workers/vless-node-reuse.md；不把ordinary gate升级为认证/Compile validator。原inbound同Tx全targetBinding只读避ID/C12-F01/仅Inbounds追加/port-tag-default-dialer和node无selector未配置无applied全Binding空guard、replace_document:true仅放宽已有Document-applied且全Binding仍空、四完整组仅明确APIAddress/Patch-SaveTx原result均保持。无Freedom/重排/自动route/新Core网络Push声明。 |
| Result / debug | 无新增模板/API事件；原domain/writer cause/request_id与安全message保留，不记录payload/认证/秘密；saved/current/local/Compile/Core运行分开，不宣称Push/applied。 本轮ordinary整份资格复用原诊断；完整配置/身份/策略保全与保存-Compile-运行分层按docs/pm/PM15/workers/vless-node-reuse.md。 |
| Minimal verification | 普通VLESS整份新增状态转换：node CRUD/current安全view、source显式Save不追随/Update后旧实例保持/Delete仅定义；正常Templates原未配置及最终确认全Binding空替换、正常Nodes新Clone/独立完整Document与A quota-mode不带计划。原Xray四matching和rich下载实际控件独立Save、同DB-key新PID/profile实际回读、预封完整Document/full12逐key-type-value-order-整数及明确ID路由；新增资格路径必要失败/全Tx零partial、全当前schema/每表全部列行BLOB与非零身份A-B/水位历史保全。focused Go/实际受影响Web-REST/TS/normal embedded build。独立source-input-seal与实际验收只取docs/pm/PM15/workers/vless-node-reuse.md；#2119及原未变guard/事务/已验协议证明按原版本复用，不重跑旧矩阵。 |
| Paths | internal/controller/httpapi/templates/templates.go;internal/controller/httpapi/templates/templates_test.go;internal/controller/httpapi/router.go;internal/controller/httpapi/router_test.go;internal/controller/app/node_template_integration_test.go;internal/controller/app/node_template_replace_integration_test.go;docs/pm/PM15/workers/node-template-replace.md |
| Worker task | docs/pm/PM15/workers/vless-node-reuse.md |


## C02-F63 — `Handler.Handle(w,r) [GET /api/v1/templates]`

| Field | Current contract |
|---|---|
| Owner | PM15 / Reuse, Static Export & Template Repository |
| Kind / points | transport / 3 |
| Responsibility | 纯读实际持久三类型current安全列表。 |
| Input | bodyless，无filter/query |
| Output | ID升序非nil混合三类型[]；actual type安全TemplateView：outbound/inbound仍十一top key及各自source-selector/reference精确arm；outbound schema xui-outbound-template/v1、原六加ordinary vless，references恰dependency_required/dialer_proxy_required/download_dialer_proxy_required三个required bool（false也输出），inbound仅原dialer bool。node仍十top key id/name/type/schema_version/version/source/created_at/updated_at/counts/environment，无protocol/references；source恰node_id/draft_version/saved_at，counts恰inbounds/outbounds实际长度。node对active ordinary VLESS以Outbound N命名parent/一层download address-port/interface、present TLS/Reality serverName及cert-key file；原六inactive VLESS不新增提示，原白名单保持；://或@?#值隐藏，不泄id/service_uuid/password/privateKey/headers/opaque/document/payload。 |
| Caller / actor | C02-F01;C29-F09 |
| Calls | C08-F10;C02-F03 |
| State / side effect | 原DecodeJSON一个对象/1MiB；按actual请求arm先核key集合再typed，required/null/unknown/mixed/type不符/空值400 INVALID_ARGUMENT，非对象/坏JSON/字段类型400 API_BAD_JSON。outbound仅download新key省略为空，显式null400 INVALID_ARGUMENT、非string400 API_BAD_JSON；source非空缺/空映射、source空而非空映射400。缺template/source/target/所选dependency或dialer目标404 NOT_FOUND；inbound default缺ID保持原400，歧义/空或重复dialer tag400；新tag或原inbound非零port冲突409 CONFLICT；seam503，SQL/坏snapshot/internal500安全message。原domain/writer cause/request_id保留、无data/partial/重试/secret；GET/List/Delete不读body/query。inbound/node原wire/错误及guard/替换保持。 只解持久current snapshot，node使用共享ordinary matching资格，原single-outbound/inbound精确arm和三required引用bool保持；不回读source/初始化/save/读成员，坏payload保cause无partial。node snapshot仍原五字段entity/3006 SQL和xui-node-template/v1，内含完整xui-draft/v1四组、schema/Core、ID-tag/顺序/default ID/dependency ID/common-download dialer tag、普通远端id-level、typed/opaque/RawMessage大整数/零值/nil-empty/全部transport-security-advanced-download与inactive/ProfileRefs/UI/配置秘密；不逐出站映射/重排/补Freedom或route、不解释opaque/修复坏配置。source Save不追随，Update/Delete定义不回写旧实例/后来Binding；source/template/target版本分列，无新schema/provider/历史表/cache/CAS/第二生成来源。 |
| Result / debug | 无新增模板/API事件；原domain/writer cause/request_id与安全message保留，不记录payload/认证/秘密；saved/current/local/Compile/Core运行分开，不宣称Push/applied。 本轮ordinary整份资格复用原诊断；完整配置/身份/策略保全与保存-Compile-运行分层按docs/pm/PM15/workers/vless-node-reuse.md。 |
| Minimal verification | 普通VLESS整份新增状态转换：node CRUD/current安全view、source显式Save不追随/Update后旧实例保持/Delete仅定义；正常Templates原未配置及最终确认全Binding空替换、正常Nodes新Clone/独立完整Document与A quota-mode不带计划。原Xray四matching和rich下载实际控件独立Save、同DB-key新PID/profile实际回读、预封完整Document/full12逐key-type-value-order-整数及明确ID路由；新增资格路径必要失败/全Tx零partial、全当前schema/每表全部列行BLOB与非零身份A-B/水位历史保全。focused Go/实际受影响Web-REST/TS/normal embedded build。独立source-input-seal与实际验收只取docs/pm/PM15/workers/vless-node-reuse.md；#2119及原未变guard/事务/已验协议证明按原版本复用，不重跑旧矩阵。 |
| Paths | internal/controller/httpapi/templates/templates.go;internal/controller/httpapi/templates/templates_test.go;internal/controller/httpapi/router.go;internal/controller/httpapi/router_test.go;internal/controller/app/node_template_integration_test.go |
| Worker task | docs/pm/PM15/workers/vless-node-reuse.md |


## C02-F64 — `Handler.Handle(w,r) [GET /api/v1/templates/{id}]`

| Field | Current contract |
|---|---|
| Owner | PM15 / Reuse, Static Export & Template Repository |
| Kind / points | transport / 3 |
| Responsibility | 纯读实际持久三类型current安全单定义。 |
| Input | path template_id；bodyless |
| Output | actual type安全TemplateView：outbound/inbound仍十一top key及各自source-selector/reference精确arm；outbound schema xui-outbound-template/v1、原六加ordinary vless，references恰dependency_required/dialer_proxy_required/download_dialer_proxy_required三个required bool（false也输出），inbound仅原dialer bool。node仍十top key id/name/type/schema_version/version/source/created_at/updated_at/counts/environment，无protocol/references；source恰node_id/draft_version/saved_at，counts恰inbounds/outbounds实际长度。node对active ordinary VLESS以Outbound N命名parent/一层download address-port/interface、present TLS/Reality serverName及cert-key file；原六inactive VLESS不新增提示，原白名单保持；://或@?#值隐藏，不泄id/service_uuid/password/privateKey/headers/opaque/document/payload。 |
| Caller / actor | C02-F01;C29-F09 |
| Calls | C08-F11;C02-F03 |
| State / side effect | 原DecodeJSON一个对象/1MiB；按actual请求arm先核key集合再typed，required/null/unknown/mixed/type不符/空值400 INVALID_ARGUMENT，非对象/坏JSON/字段类型400 API_BAD_JSON。outbound仅download新key省略为空，显式null400 INVALID_ARGUMENT、非string400 API_BAD_JSON；source非空缺/空映射、source空而非空映射400。缺template/source/target/所选dependency或dialer目标404 NOT_FOUND；inbound default缺ID保持原400，歧义/空或重复dialer tag400；新tag或原inbound非零port冲突409 CONFLICT；seam503，SQL/坏snapshot/internal500安全message。原domain/writer cause/request_id保留、无data/partial/重试/secret；GET/List/Delete不读body/query。inbound/node原wire/错误及guard/替换保持。 只解持久current snapshot，node使用共享ordinary matching资格，原single-outbound/inbound精确arm和三required引用bool保持；不回读source/初始化/save/读成员，坏payload保cause无partial。node snapshot仍原五字段entity/3006 SQL和xui-node-template/v1，内含完整xui-draft/v1四组、schema/Core、ID-tag/顺序/default ID/dependency ID/common-download dialer tag、普通远端id-level、typed/opaque/RawMessage大整数/零值/nil-empty/全部transport-security-advanced-download与inactive/ProfileRefs/UI/配置秘密；不逐出站映射/重排/补Freedom或route、不解释opaque/修复坏配置。source Save不追随，Update/Delete定义不回写旧实例/后来Binding；source/template/target版本分列，无新schema/provider/历史表/cache/CAS/第二生成来源。 |
| Result / debug | 无新增模板/API事件；原domain/writer cause/request_id与安全message保留，不记录payload/认证/秘密；saved/current/local/Compile/Core运行分开，不宣称Push/applied。 本轮ordinary整份资格复用原诊断；完整配置/身份/策略保全与保存-Compile-运行分层按docs/pm/PM15/workers/vless-node-reuse.md。 |
| Minimal verification | 普通VLESS整份新增状态转换：node CRUD/current安全view、source显式Save不追随/Update后旧实例保持/Delete仅定义；正常Templates原未配置及最终确认全Binding空替换、正常Nodes新Clone/独立完整Document与A quota-mode不带计划。原Xray四matching和rich下载实际控件独立Save、同DB-key新PID/profile实际回读、预封完整Document/full12逐key-type-value-order-整数及明确ID路由；新增资格路径必要失败/全Tx零partial、全当前schema/每表全部列行BLOB与非零身份A-B/水位历史保全。focused Go/实际受影响Web-REST/TS/normal embedded build。独立source-input-seal与实际验收只取docs/pm/PM15/workers/vless-node-reuse.md；#2119及原未变guard/事务/已验协议证明按原版本复用，不重跑旧矩阵。 |
| Paths | internal/controller/httpapi/templates/templates.go;internal/controller/httpapi/templates/templates_test.go;internal/controller/httpapi/router.go;internal/controller/httpapi/router_test.go;internal/controller/app/node_template_integration_test.go |
| Worker task | docs/pm/PM15/workers/vless-node-reuse.md |


## C02-F65 — `certificates.NewHandler(service,"providers.list")`

| Field | Current contract |
|---|---|
| Owner | PM12 / Domain, Cloudflare & Certificate Autonomy |
| Kind / points | transport / 3 |
| Responsibility | 同router已注册的本域providers.list薄HTTP adapter。 |
| Input | 纯GET无secret输入 |
| Output | HTTP200 []ProviderView |
| Caller / actor | C02-F01;C29-F12 |
| Calls | C21-F12;C02-F03 |
| State / side effect | 复用common envelope/错误与request context；GET仅调用本域reader，列表不执行远端；Node status只读snapshot。 Issue/renew接受Task不代表已完成；无独立policy REST。 |
| Result / debug | 原common request_id/安全错误，无新增日志协议。 |
| Minimal verification | TestCertificatesNormalSaveReadAndInterruptedTask：正常HTTP保存/安全列表/真实filter/同DB-key重开/Node引用；旧仓储参数SQL按原来源适配。 |
| Paths | internal/controller/httpapi/certificates/handlers.go |
| Worker task | docs/pm/PM12/workers/node-certificate-autonomy.md |

## C02-F66 — `certificates.NewHandler(service,"providers.create")`

| Field | Current contract |
|---|---|
| Owner | PM12 / Domain, Cloudflare & Certificate Autonomy |
| Kind / points | transport / 3 |
| Responsibility | 同router已注册的本域providers.create薄HTTP adapter。 |
| Input | required name/zone_id/token |
| Output | HTTP200 ProviderView |
| Caller / actor | C02-F01;C29-F12 |
| Calls | C21-F01;C02-F02;C02-F03 |
| State / side effect | 复用common envelope/错误与request context；POST经原DecodeJSON，required缺/null/类型与值失败，unknown字段沿common，不加alias。 Issue/renew接受Task不代表已完成；无独立policy REST。 |
| Result / debug | 原common request_id/安全错误，无新增日志协议。 |
| Minimal verification | TestCertificatesNormalSaveReadAndInterruptedTask：正常HTTP保存/安全列表/真实filter/同DB-key重开/Node引用；旧仓储参数SQL按原来源适配。 |
| Paths | internal/controller/httpapi/certificates/handlers.go |
| Worker task | docs/pm/PM12/workers/node-certificate-autonomy.md |

## C02-F67 — `certificates.NewHandler(service,"hostnames.list")`

| Field | Current contract |
|---|---|
| Owner | PM12 / Domain, Cloudflare & Certificate Autonomy |
| Kind / points | transport / 3 |
| Responsibility | 同router已注册的本域hostnames.list薄HTTP adapter。 |
| Input | query node_id/provider_id实际filter |
| Output | HTTP200 []Hostname |
| Caller / actor | C02-F01;C29-F12 |
| Calls | C21-F13;C02-F03 |
| State / side effect | 复用common envelope/错误与request context；GET仅调用本域reader，列表不执行远端；Node status只读snapshot。 Issue/renew接受Task不代表已完成；无独立policy REST。 |
| Result / debug | 原common request_id/安全错误，无新增日志协议。 |
| Minimal verification | TestCertificatesNormalSaveReadAndInterruptedTask：正常HTTP保存/安全列表/真实filter/同DB-key重开/Node引用；旧仓储参数SQL按原来源适配。 |
| Paths | internal/controller/httpapi/certificates/handlers.go |
| Worker task | docs/pm/PM12/workers/node-certificate-autonomy.md |

## C02-F68 — `certificates.NewHandler(service,"hostnames.create")`

| Field | Current contract |
|---|---|
| Owner | PM12 / Domain, Cloudflare & Certificate Autonomy |
| Kind / points | transport / 3 |
| Responsibility | 同router已注册的本域hostnames.create薄HTTP adapter。 |
| Input | required node_id/provider_id/fqdn |
| Output | HTTP200 Hostname |
| Caller / actor | C02-F01;C29-F12 |
| Calls | C21-F02;C02-F02;C02-F03 |
| State / side effect | 复用common envelope/错误与request context；POST经原DecodeJSON，required缺/null/类型与值失败，unknown字段沿common，不加alias。 Issue/renew接受Task不代表已完成；无独立policy REST。 |
| Result / debug | 原common request_id/安全错误，无新增日志协议。 |
| Minimal verification | TestCertificatesNormalSaveReadAndInterruptedTask：正常HTTP保存/安全列表/真实filter/同DB-key重开/Node引用；旧仓储参数SQL按原来源适配。 |
| Paths | internal/controller/httpapi/certificates/handlers.go |
| Worker task | docs/pm/PM12/workers/node-certificate-autonomy.md |

## C02-F69 — `certificates.NewHandler(service,"profiles.list")`

| Field | Current contract |
|---|---|
| Owner | PM12 / Domain, Cloudflare & Certificate Autonomy |
| Kind / points | transport / 3 |
| Responsibility | 同router已注册的本域profiles.list薄HTTP adapter。 |
| Input | query node_id实际filter |
| Output | HTTP200 []Profile |
| Caller / actor | C02-F01;C29-F12 |
| Calls | C21-F14;C02-F03 |
| State / side effect | 复用common envelope/错误与request context；GET仅调用本域reader，列表不执行远端；Node status只读snapshot。 Issue/renew接受Task不代表已完成；无独立policy REST。 |
| Result / debug | 原common request_id/安全错误，无新增日志协议。 |
| Minimal verification | TestCertificatesNormalSaveReadAndInterruptedTask：正常HTTP保存/安全列表/真实filter/同DB-key重开/Node引用；旧仓储参数SQL按原来源适配。 |
| Paths | internal/controller/httpapi/certificates/handlers.go |
| Worker task | docs/pm/PM12/workers/node-certificate-autonomy.md |

## C02-F70 — `certificates.NewHandler(service,"profiles.create")`

| Field | Current contract |
|---|---|
| Owner | PM12 / Domain, Cloudflare & Certificate Autonomy |
| Kind / points | transport / 3 |
| Responsibility | 同router已注册的本域profiles.create薄HTTP adapter。 |
| Input | required name/hostname_id/ca_directory/certificate_path/private_key_path；account_email optional/null |
| Output | HTTP200 Profile |
| Caller / actor | C02-F01;C29-F12 |
| Calls | C21-F05;C02-F02;C02-F03 |
| State / side effect | 复用common envelope/错误与request context；POST经原DecodeJSON，required缺/null/类型与值失败，unknown字段沿common，不加alias。 Issue/renew接受Task不代表已完成；无独立policy REST。 |
| Result / debug | 原common request_id/安全错误，无新增日志协议。 |
| Minimal verification | TestCertificatesNormalSaveReadAndInterruptedTask：正常HTTP保存/安全列表/真实filter/同DB-key重开/Node引用；旧仓储参数SQL按原来源适配。 |
| Paths | internal/controller/httpapi/certificates/handlers.go |
| Worker task | docs/pm/PM12/workers/node-certificate-autonomy.md |

## C02-F71 — `HandleListCredentials(w,r)`

| Field | Current contract |
|---|---|
| Owner | PM02 / Node Inventory, Credentials & Repositories |
| Kind / points | transport / 3 |
| Responsibility | List masked credentials. |
| Input | none |
| Output | CredentialView[] |
| Caller / actor | C02-F01;C29-F02 |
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
| Caller / actor | C02-F01;C29-F02 |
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
| Output | CredentialView |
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
| Caller / actor | C02-F01;C29-F02 |
| Calls | C04-F02;C02-F02;C02-F03 |
| State / side effect | 原path唯一exact CredentialID及可选name/type/username/secret输入、null/absent/未知字段语义不变；只一次调用C04-F02，返回同id/name/type/updated_at四字段及原common code/request_id。成功保存认证的同步失效在callee完成；name-only或保存失败不失效。提交后映射/close失败仍为saved成功，安全warning归来源；无新route、秘密回读或自动SSH测试/安装/Compile/Push。 |
| Result / debug | API_CREDENTIAL_UPDATE；CredentialView恰id/name/type/updated_at，无username/secret/ciphertext/created_at，原cause/request_id保持。 |
| Minimal verification | #2003原handler输入/四字段/common envelope与失败cause测试；PM独立本人freshliteral/freshDBkey在正常BuildController/BuildRouter执行原PATCH→真实SQLite→shared SSH再认证，name-only/真实SQL失败及完整独立状态保持。 |
| Paths | internal/controller/httpapi |
| Worker task | C02-F74 |


## C02-F75 — `HandleDeleteCredential(w,r)`

| Field | Current contract |
|---|---|
| Owner | PM02 / Node Inventory, Credentials & Repositories |
| Kind / points | transport / 3 |
| Responsibility | Delete credential. |
| Input | credential_id |
| Output | DeleteReport |
| Caller / actor | C02-F01;C29-F02 |
| Calls | C04-F03;C02-F03 |
| State / side effect | 只做注册/传输适配；副作用由所列领域callee负责。 |
| Result / debug | API_CREDENTIAL_DELETE |
| Minimal verification | 按本函数明确行为选择最小验证；无固定单元/集成数量、覆盖率或形式 Gate。 |
| Paths | internal/controller/httpapi |
| Worker task | C02-F75 |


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
| Caller / actor | C02-F09;C03-F09 |
| Calls | C01-F06 |
| State / side effect | 仅操作本Function明确职责对应的领域状态或注入依赖；路径ownership见active_module_map。 |
| Result / debug | NODE_CREATED |
| Minimal verification | 按本函数明确行为选择最小验证；无固定单元/集成数量、覆盖率或形式 Gate。 |
| Paths | internal/controller/nodes |
| Worker task | C03-F01 |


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
| State / side effect | 原Get→presence merge→Repository.Update→连接字段实际变化后的CloseConnection保持；Repository.Update在其事务内标记既有endpoint信任待确认。保存成功不因close失败回滚；原alias-only/显式同值不清理语义保持。pool借用额外核真实Node/trust snapshot，不能以旧service读值绕过已提交变化。 |
| Result / debug | 连接字段变更后清空连接缓存 |
| Minimal verification | 按本函数明确行为选择最小验证；无固定单元/集成数量、覆盖率或形式 Gate。 |
| Worker task | docs/pm/PM02/workers/node-onboarding.md |

## C03-F03 — `DeleteNode(nodeID)`

| Field | Current contract |
|---|---|
| Owner | PM02 / Node Inventory, Credentials & Repositories |
| Kind / points | service / 3 |
| Responsibility | 删除中心记录；默认不卸载远端。当前受限NodeDeleter仅删除无十类附属行（含node_observations及node_traffic_history）的未使用Node；完整已使用Node删除/明确级联仍后继。 |
| Input | ctx、已保存exact node_id；仅调用注入同DB NodeRepo的一次受限删除入口，不收cascade/options/body/query。 |
| Output | DeleteReport恰{id: exactNodeID}, error；只确定commit成功返回同ID；不存在/占用/SQL cause原样沿领域边界。 |
| Caller / actor | C02-F12 |
| Calls | C01-F09 |
| State / side effect | 一次C01-F09受限DeleteUnused以同DB原tx检查目标存在及十来源 node_drafts/node_revisions/node_client_bindings/node_ssh_host_keys/node_snapshots/node_quota_policies/client_contribution_watermarks/tasks/node_observations/node_traffic_history 无任意关联行再删唯一Node；不先独立read后调用generic Delete。原validNodeText/context/缺依赖语义保持，missing404、CodeConflict409、SQL/tx原500/cause/request_id由现adapter/common投影。无自动解绑/删credential/附属行/远端卸载/新pool失效/SSH/Bootstrap/Compile/Push。原通用Delete和schema保持；完整Draft/Revision明确级联需求是未来。 #2009交付时的八来源/ABORT证明保持原范围；#2011新增node_observations来源/FK证明，不重写旧验收。 #2065仅新增node_traffic_history任意行的同tx占用来源及FK RESTRICT；仅history引用也拒绝，原确认/冲突/common/genericDelete和历史验收不改，无历史级联清理。 本分支#2127新增hostnames/certificate_profiles任意Node引用与原十来源共十二项，同原DeleteUnused事务检查，不级联/清策略；原八/十来源证明保持原版本。 |
| Result / debug | 当前受限删除区分commit成功/missing/占用/SQL失败；有关联Draft/Revision时要求UI明确选择级联的完整需求仍属未来，本题一律拒绝关联，无cascade选项。 |
| Minimal verification | #2009已由同Role接续PM独立完整审fixed/provider/四source及派工前不同literal外部input/expected/oracle，用新DB-key-normalbinary亲跑正常embedded SPA/原HTTP/SQLite通过：40浏览器结果/19完整快照/15非空表全行列BLOB/fullschema，真实误建/Cancel零DELETE/exact单删同ID单字段与真list/emptyDraft-zeroA占用409/AFTER DELETE非FK先写后ABORT零partial原confirm显式恢复/同key新Controller-browser已删缺席及幸存控件回读。全schema33→34→33仅显式trigger，18完整相邻比较含两shutdown只准明确Node Create/Delete差量；11polling诊断与独立其它表0写分列，12正常命令及runner exit0。原五Go八guard逐表/真实事务及七Web REST-component-TS-normalbuild成功raw按未变产品复用，旧exit143原失败保留；typedtrust/Task/history仅保全交互，不新证SSH/Core/cache。完整外部输入/source/hash/命令与限制取 docs/pm/PM02/workers/unused-node-delete.md#pm-独立验收与收口。 |
| Paths | internal/controller/nodes;internal/controller/nodes/delete.go;internal/controller/nodes/delete_test.go |
| Worker task | docs/pm/PM02/workers/unused-node-delete.md;docs/pm/PM09/workers/node-latest-details.md;docs/pm/PM12/workers/node-certificate-autonomy.md |


## C03-F04 — `NewNodeDetailReader(...).GetNodeDetail(ctx, nodeID)`

| Field | Current contract |
|---|---|
| Owner | PM02 / Node Inventory, Credentials & Repositories |
| Kind / points | service / 3 |
| Responsibility | 聚合同库Node元数据与最近完整观察安全视图，包含独立在线身份段，保来源/观察/接收/读取时间与可用性。 |
| Input | ctx、exact nodeID、原Node.Get与只读已存观察投影函数 同份raw另有可缺xray_online，不增加DB/HTTP或身份目录依赖。 |
| Output | SavedNodeDetail{Node, Observation *SavedObservationView, ReadAt UTC}，error 可缺NodeACycle安全独立段：fixed interval为精确十进制string，daily/weekly/monthly仅kind/first_reset_at两键；UTC/null/安全执行阶段。 可缺XrayOnline安全段仅含Node/source/revision/Core/version/observed_at与排序去重ClientID数组，失败value不可消费。 #2292 可缺 sing_box_runtime 安全独立段，value 仅 node_id/source:"sing_box"/core_version，error 或失配 value:null，duration 十进制string；无节点运行时钟。 |
| Caller / actor | C02-F10;C23-F05 |
| Calls | C01-F07;C01-F36 |
| State / side effect | 先原Node.Get，再C01-F36附属GetObservation经原parser/明确安全字段投影；无记录为nil，数据库/解析/目标关联错误保cause。system/xray/running_config/traffic/certificates与nullable runtime_confirmation保结构和原整数、逐行时间；error/unavailable仅安全标识，排除私有路径/bootID/原raw。历史确认不代表现在执行，GET不SSH/写入/调用F11-F12/初始化Draft。函数注入只解决现有包依赖，不复制provider。 #2016附属C23-F05只消费本原只读方法：复用原安全GetNodeDetail及完整持久parser/目标校验，取ReadAt/ReceivedAt/RuntimeConfirmation目标B；不复制provider、SSH或改Node读链。 #2048从同份持久raw投影node_a_cycle，成功NodeID核目标，坏段仅本段不可用；不泄内部cause/路径，只表已收到及那次历史commit/execution。关闭当前plan/next为空且最近进度标历史；observed/received/read时间分列，不据历史complete确认当前在线或限制。 xray_online沿同一原parser/共用target guard安全投影；旧缺段、未启用/未知key/跨代/RPC失败为独立不可用，可信成功空保[]。不公开IP/boot/file/API/认证，不把原ClientID集合按当前Binding裁剪；本次ReadAt不替代Node ObservedAt/中心ReceivedAt，不保证此刻在线。 #2292 原同份raw的安全runtime投影只用 bound NodeID/配置Core与原有效官方运行证据，不借健康/安装/持久修订。原段缺省略，错误section_failed、identity_unavailable、generation_mismatch 独立；原可信实例值和UTC、原target guard/其它段保持，不补造时间或共同运行。 |
| Result / debug | 不新增业务mutation；ReadAt仅本次中心读取完成时间，ReceivedAt是中心收到时间。 在线有限安全原因只供历史可用性，不合成0/人数/连接数。 |
| Minimal verification | 本题可缺/坏段隔离、成功目标关联/安全ID和错误、原GetNodeDetail同份consumer、真实官方VLESS双流/HY2→CLI/raw/HTTP/Dashboard及同DB-key回看/读取失败恢复/PM预先不同输入亲验材料见 docs/pm/PM09/workers/node-online-observation.md。 #2160已通过shared日周月边界/短月恢复/纳秒与fixed兼容、原A/B真实SQLite后段回滚/迟报/重复/重开、正常两页和官方Core。PM派前不同Ibis literal/新DB-key独立亲验A离线/B正常cadence、当次收据、四纯GET/26表差量归因、真读错恢复/六控件、同key新PID与原calendar载体；原失败和范围见[日历合同](../pm/PM10/workers/calendar-auto-cycle.md#pm-独立验收与产品收口)。旧完整恢复/WARP矩阵按未变版本复用。 |
| Worker task | C03-F04;docs/pm/PM09/workers/node-latest-details.md;docs/pm/PM10/workers/node-a-auto-cycle.md;docs/pm/PM09/workers/node-online-observation.md;docs/pm/PM10/workers/calendar-auto-cycle.md |
| Paths | internal/controller/nodes/get.go;internal/controller/telemetry/observation_view.go;internal/controller/telemetry/observation_view_test.go;internal/controller/app/node_detail_integration_test.go;internal/controller/telemetry/node_cycle_test.go;internal/controller/telemetry/online_observation_test.go;internal/controller/telemetry/singbox_runtime.go;internal/controller/telemetry/singbox_runtime_test.go |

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
| Responsibility | 用户显式SSH test先使该Node旧pool/in-flight拨号失效，再沿原真实Run执行true及uname/os-release；不扩完整环境检测。 |
| Input | node_id |
| Output | SSHTestResult |
| Caller / actor | C02-F13 |
| Calls | C05-F03;C05-F04 |
| State / side effect | 每次显式test为本Node建立fresh握手，不以旧cache证明当前key；首次信任与变化拒绝由同源HostKeyProvider/repository决定。typed SSHTrustRequired沿cause保留供C02-F13安全409识别；其他原dns/connect/auth/command失败边界保持。close已evict后的失败不得重用旧连接，无自动重试。 |
| Result / debug | 显示 DNS、TCP、认证、命令阶段 |
| Minimal verification | 按本函数明确行为选择最小验证；无固定单元/集成数量、覆盖率或形式 Gate。 |
| Worker task | docs/pm/PM02/workers/node-onboarding.md |

## C03-F07 — `ProbeNodeNow(nodeID)`

| Field | Current contract |
|---|---|
| Owner | PM02 / Node Inventory, Credentials & Repositories |
| Kind / points | service / 3 |
| Responsibility | 创建一次即时探测任务。 |
| Input | node_id |
| Output | Task |
| Caller / actor | C02-F14 |
| Calls | C06-F01;C22-F08 |
| State / side effect | 原Node.Get验证，TaskCreator/唯一Dispatcher创建node.probe，私有一次性admission经C22-F08执行同Node管理poll及所选入口；不改配置。旧queued/running启动分类failed/process_interrupted，不从payload恢复或重放。 |
| Result / debug | 不修改配置 |
| Minimal verification | 按本函数明确行为选择最小验证；无固定单元/集成数量、覆盖率或形式 Gate。 #2056公共seam/真实双入口/Task/纯读/重开及发行证据见 docs/pm/PM09/workers/node-health-probe.md。 |
| Worker task | C03-F07;docs/pm/PM09/workers/node-health-probe.md |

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


## C03-F09 — `CloneNodeRecord(ctx, tx, sourceID, input)`

| Field | Current contract |
|---|---|
| Owner | PM02 / Node Inventory, Credentials & Repositories |
| Kind / points | service / 3 |
| Responsibility | 同caller tx核source Node并经原C03-F01/NodeCreator+CreateTx创建明确新记录；原默认策略合同按当前独立A模型由F05调用PM10 pure Tx helper复制source已配置quota/mode，缺仍缺/0原义。完整Document由Template/Draft处理。 |
| Input | caller-owned *sql.Tx、同库source NodeID、明确新alias/host/port/已有credential；source只核存在，不取其endpoint/credential隐式默认或读取secret。 |
| Output | 原NodeCreator返回全新opaque ID、明确四字段及本次数据库CreatedAt/UpdatedAt的Node；失败zero Node保原code/cause。 |
| Caller / actor | C08-F05 |
| Calls | C01-F07;C03-F01 |
| State / side effect | 不拥有WithTx生命周期，NodeRepo GetTx/CreateTx复用原validation/SQL/error/时间；不继承source ID/Host/CredentialID/trust/probe/资源/计数或部署状态，不自动SSH/Bootstrap，不复制Document或身份。旧standalone Create/Get保持。 |
| Result / debug | 复用原NODE_CREATED、NodeRepo Create/Get错误event与phase/opaque IDs；无新增clone event日志，不吐secret/Document。source/credential缺失及真实SQL/cause保持，新记录与Draft/A由F05同tx整体rollback。 |
| Minimal verification | #1995 PM独立26阶段fresh DB-key正常Nodes/原Xray Save/Clients显式已有GlobalClient/同DB-key新Controller-browser两P0身份Compile、新Node已写后真实SQL500全15表/schema零partial及显式retry；九Go包无skip、REST-page/TS/normalbuild均0；完整输入/oracle/实际命令与polling限制见 docs/pm/PM15/workers/node-clone.md 和原Issue1995/PR1996。不重验accepted历史网络矩阵。 |
| Paths | internal/controller/nodes/clone.go;internal/controller/store/nodes/clone_tx.go;internal/controller/app/node_clone_integration_test.go |
| Worker task | docs/pm/PM15/workers/node-clone.md |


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
| Responsibility | 按原presence语义更新凭据，成功保存认证变化后由PM02同步来源以NodeRepo.List映射全部精确关联Node。 |
| Input | exact credential ID与原name/type/username/secret可选patch；可注入本Controller窄来源 |
| Output | 实际仓储返回实体的安全CredentialView：id/name/type/updated_at |
| Caller / actor | C02-F74 |
| Calls | C04-F06;C01-F58;C01-F59;C04-F05;C01-F10 |
| State / side effect | 保原Get→presence merge/可选Encode→Update→唯一Mask及独立构造调用。仅实际type/username变化或显式非空secret成功保存触发；name-only/同type和username/保存失败不触发。提交后以原context一次NodeRepo.List(NodeFilter{})，仅CredentialID exact等于已更新ID，保返回顺序；通知仅opaque credential/node IDs。C00-F08同步逐Node关闭在成功view返回前完成。list/close失败保已提交view与真实cause安全warning，不回滚、重试或全pool兜底；解除后新更新不查询旧映射。只目标credential允许字段/time变化，host trust和独立业务状态保持，无自动SSH测试/安装/Compile/Push。 |
| Result / debug | 保存后返回唯一四字段安全投影；认证变化同步通知关联Node失效。已提交映射或关闭失败以list_nodes/close_connection阶段安全warning，保真实cause，不回传秘密。 |
| Minimal verification | 按#2003唯一任务验证实际auth变化/显式secret、name-only与同type/username、Get/Encode/Update失败零通知、提交后一次exact List/context/顺序、空关联/映射失败保saved view；真实HTTP/SQLite/shared SSH再认证与完整表/schema保全。 |
| Paths | internal/controller/credentials/update.go; internal/controller/credentials/change_events.go |
| Worker task | docs/pm/PM02/workers/credential-invalidation.md |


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
| Output | CredentialView {id,name,type,updated_at} |
| Caller / actor | C04-F01;C04-F02;C04-F08;C04-F09 |
| Calls | — |
| State / side effect | 统一公开projection补既定opaque id，Create/List/Get/PATCH复用同一MaskCredential；只读投影，无username/secret/ciphertext/created_at，不改变原name/type/updated_at。 |
| Result / debug | CredentialView实际四字段id/name/type/updated_at，可直接作为Node credential引用；不回传秘密。 |
| Minimal verification | 按本函数明确行为选择最小验证；无固定单元/集成数量、覆盖率或形式 Gate。 |
| Worker task | docs/pm/PM02/workers/node-onboarding.md |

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
| Output | CredentialView |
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
| Output | []CredentialView |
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
| Caller / actor | C05-F02;PM03 ConnectionManager.ObserveHostKey (PM02 explicit confirmation observer) |
| Calls | — |
| State / side effect | 现Dialer必须执行同源VerifyHostKey callback，首次key只在真实Node/current endpoint事务持久后接受；已记录key/地址或legacy未确认阻止认证/命令并保typed cause。PM03 ConnectionManager.ObserveHostKey复用相同Dialer，在实际key callback取得候选后有意停止，零信任写入/认证/远端命令，不开第二transport/pool。 |
| Result / debug | 分阶段错误 SSH_DNS/SSH_CONNECT/SSH_AUTH |
| Minimal verification | 按本函数明确行为选择最小验证；无固定单元/集成数量、覆盖率或形式 Gate。 |
| Worker task | docs/pm/PM02/workers/node-onboarding.md |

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
| State / side effect | cache借用和fresh dial发布均校验同DB Node/HostKeyProvider trust snapshot，含真实endpoint/credential_id、confirmed、trust_version和握手key身份；pending/不同状态不能返回旧connection。现NodeRepo.Get/ResolveAuth/Dial链保留；每Node内存generation阻断Close之后late dial重新入池。并发loser关掉，关闭后不publish，connect_count仍只计纳入pool的新authenticated connection；不加keepalive/singleflight/全健康探针。 |
| Result / debug | connect_count只计成功纳入pool的新authenticated connection；cache hit/failed attempt不计且不持久化 |
| Minimal verification | 按本函数明确行为选择最小验证；无固定单元/集成数量、覆盖率或形式 Gate。 |
| Worker task | docs/pm/PM02/workers/node-onboarding.md |

## C05-F03 — `CloseConnection(nodeID)`

| Field | Current contract |
|---|---|
| Owner | PM03 / SSH Transport & Node Bootstrap |
| Kind / points | service / 3 |
| Responsibility | 关闭缓存连接。 |
| Input | node_id |
| Output | error |
| Caller / actor | C00-F08;C03-F02;C03-F06;PM02 HostKeyConfirmer (post-commit);C25-F07;C26-F05;C26-F04 |
| Calls | — |
| State / side effect | 有效Node的invalidate在无cache时也递增generation；先evict再close且不持pool锁执行close。close失败不回池，late dial不能重新发布；Node PATCH、显式SSH test、信任确认提交后及同ID认证保存后经C00-F08共用此入口。逐Node独立失效，已借出命令不声称撤销，unknown不重放；host trust/业务状态不改。 #2026 C25-F07命令后及失败只读观察后精确Node失效旧pool；下一读按原credential/host trust重新取得连接，不重trust/重发reboot。 DD C26-F05同样逐Node失效旧pool，随后原Run重新认证/核trust；不清信任或授予重放。 |
| Result / debug | 连接资料实际变更/显式SSH测试/信任确认/同ID认证保存后的全部精确关联Node失效；复用原generation和锁外Close，失败不回池。 |
| Minimal verification | 复用已交pool leaf证据；#2003只以本题事件和受控真实late dial核generation调用、两个共享credential Node旧连接关闭/正常consumer新认证、其它Node仍cache hit；逐Nodeclose失败继续由接线fixture验证，不重跑旧矩阵。 #2026 本题实现与正常System/一次Task-SSH、新boot及完整SystemInfo、有界unknown和同DB-key回看验证入口为 docs/pm/PM13/workers/node-reboot.md；原provider证明保持自身版本边界。 |
| Worker task | docs/pm/PM02/workers/node-onboarding.md;docs/pm/PM13/workers/node-reboot.md |
| Paths | internal/controller/sshtransport |

## C05-F04 — `Run(ctx, nodeID, command, stdin)`

| Field | Current contract |
|---|---|
| Owner | PM03 / SSH Transport & Node Bootstrap |
| Kind / points | service / 3 |
| Responsibility | 非交互执行，捕获 stdout/stderr/exit code。 |
| Input | 命令、stdin |
| Output | CommandResult |
| Caller / actor | C03-F06;C03-F08;C07-F02;C07-F03;C07-F08;C18-F07;C18-F08;C22-F02;C25-F01;C25-F04;C27-F03;C19-F02;C19-F04;C23-F12;C23-F01;C07-F07;C23-F04;C23-F06;C22-F03;C25-F05;C25-F06;C25-F07;C25-F09;C21-F06;C21-F07;C21-F08;C18-F04;C26-F03;C26-F04;C26-F05;C10-F05 |
| Calls | C05-F02 |
| State / side effect | #2293 现附属Service.Installed直接消费原认证SSH Run核固定受管官件与Xray loaded binding；仅已记录且未变化信任时证明读窗无业务写，首次登记/变化走原机制；业务Task/配置/服务均不因读更改。 仅操作本Function明确职责对应的领域状态或注入依赖；路径ownership见active_module_map。 #2024调用域固定只读dpkg/image/实际GRUB config-env-menu与标准无-o预览，返回原分离输出/真实exit和cause；共享provider不新增命令平台。 #2026 C25-F07用原Run有界只读Linux boot_id；C25-F01仍原OS/version/kernel/arch/packages/services完整读取，不新增Ping。 C25-F09经同一认证/trust Run只读OS/工具、dpkg/准确unit及文件归属/传播与APT simulation、实际after；返回原输出/exit/cause，不创建Task或执行stop/remove。 DD C26-F05以原Run只读真实目标与本次late安装标记；业务最终系统判断由DD负责。 #2290 C10-F05 以原认证/trust Run 的同次 stdin 承载合法普通 RAW TLS native bytes，固定官方目标程序摘要/版本与实际 check 的安全标记由调用方检查，节点私钥/原诊断不回传，provider 原分离输出/exit/cause 保持。 |
| Result / debug | 记录 command_name，不记录 secret 参数 |
| Minimal verification | 按本函数明确行为选择最小验证；无固定单元/集成数量、覆盖率或形式 Gate。 #2022准确三字段/202、真实apt/dpkg、SQL-SSE-Tasks/同DB-key重开、失败与不重放验证见 docs/pm/PM13/workers/kernel-install.md#pm-独立验收与收口。 #2024固定实现/最小Go-Web-REST/正常build及PM独立Bookworm50→47、新Node-DBkey生产SPA-HTTP-共享SSH实际成功/只读write2失败、SQL=SSE=DOM、同key新Controller-browser/17表-schema和远端字节保全见 docs/pm/PM13/workers/kernel-default.md#worker-交付与-pm-验收；原provider不重跑历史矩阵。 #2026 本题实现与正常System/一次Task-SSH、新boot及完整SystemInfo、有界unknown和同DB-key回看验证入口为 docs/pm/PM13/workers/node-reboot.md；原provider证明保持自身版本边界。 #2046本函数实际调用及正常System-Task-共享SSH/同DB-key回看证明仅取docs/pm/PM13/workers/provider-cleanup.md#worker交付与pm独立亲验，既有provider验证按未改版本复用。 |
| Worker task | C05-F04;docs/pm/PM13/workers/kernel-install.md;docs/pm/PM13/workers/kernel-default.md;docs/pm/PM13/workers/node-reboot.md;docs/pm/PM13/workers/provider-cleanup.md |
| Paths | internal/controller/sshtransport |

## C05-F05 — `RunStream(ctx, nodeID, command, sink)`

| Field | Current contract |
|---|---|
| Owner | PM03 / SSH Transport & Node Bootstrap |
| Kind / points | service / 4 |
| Responsibility | 实时流式输出。 |
| Input | 命令、日志 sink |
| Output | CommandResult |
| Caller / actor | C07-F04;C07-F05;C07-F06;C07-F07;C19-F03;C22-F02;C25-F02;C25-F03;C25-F05;C25-F06;C25-F07;C25-F08;C25-F09;C25-F10;C25-F11;C27-F04 |
| Calls | C05-F02 |
| State / side effect | 仅操作本Function明确职责对应的领域状态或注入依赖；路径ownership见active_module_map。 #2024调用域只执行准确full-ID产品drop-in写入和一次标准update-grub，原真实stdout/stderr/exit/cause；反馈失败由领域保事实上抛，不重执行，SSH provider与连接所有权保持。 #2026 C25-F07一次固定标准reboot的真实双流/退出消费；session结束或断连不证明新boot，缺exit不造0，恢复不再调用RunStream。 #2035 C25-F03经同一manager/原认证-trust执行一次固定enum apt及前后只读dpkg和可选kernel probe；双流沿真实sink，Wait/真实退出/缺退出分开，缺退出不能以CommandResult零值作0，不改pool/Close/SSH生命周期或重放。 C25-F08/F09按原Node认证/已记录trust执行有限sysctl/file或一次标准stop/remove；真实ExitError非0和缺exit/null保持，各领域producer沿node.network.tuning/node.provider.cleanup写真实双流，APT保原UTF8/URI处理。pool/Close/取消排空保持，不重放。 |
| Result / debug | Task 页面实时显示 |
| Minimal verification | 按本函数明确行为选择最小验证；无固定单元/集成数量、覆盖率或形式 Gate。 #2024固定实现/最小Go-Web-REST/正常build及PM独立Bookworm50→47、新Node-DBkey生产SPA-HTTP-共享SSH实际成功/只读write2失败、SQL=SSE=DOM、同key新Controller-browser/17表-schema和远端字节保全见 docs/pm/PM13/workers/kernel-default.md#worker-交付与-pm-验收；原provider不重跑历史矩阵。 #2026 本题实现与正常System/一次Task-SSH、新boot及完整SystemInfo、有界unknown和同DB-key回看验证入口为 docs/pm/PM13/workers/node-reboot.md；原provider证明保持自身版本边界。 #2035 具体正常System/原Task-SSH/SQL-SSE-DOM与独立新输入/同DB-key新Controller-browser及保全证据见 docs/pm/PM13/workers/system-upgrade.md；旧provider证明按未改版本复用。 #2044有限网络调优原独立亲验按其版本复用，见docs/pm/PM13/workers/network-tuning.md#worker交付与pm独立亲验。#2046明确服务stop/包remove的固定实现、prepare与actual V3越界拒绝、真实combined success/prerm100 partial/实际中断unknown、正常SPA-Task-共享SSH及SQL-SSE-DOM/同DB-key重开不重放、完整中心与远端保全和资源退出，取docs/pm/PM13/workers/provider-cleanup.md#worker交付与pm独立亲验；不重跑旧七能力。 |
| Paths | internal/controller/sshtransport |
| Worker task | C05-F05;docs/pm/PM13/workers/kernel-default.md;docs/pm/PM13/workers/node-reboot.md;docs/pm/PM13/workers/network-tuning.md;docs/pm/PM13/workers/provider-cleanup.md |


## C05-F06 — `Upload(ctx, nodeID, local, remote)`

| Field | Current contract |
|---|---|
| Owner | PM03 / SSH Transport & Node Bootstrap |
| Kind / points | service / 3 |
| Responsibility | SFTP 上传。 |
| Input | 文件路径 |
| Output | TransferResult |
| Caller / actor | C19-F02;C27-F04 |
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
| Caller / actor | C27-F03;C26-F03 |
| Calls | C05-F02 |
| State / side effect | 复用池内按原认证与host trust取得的SSH连接；本次SFTP client/file handles、取消、partial与cause保持原Download语义。C27-F03取回原Node包；C26-F03在prepare完成且reboot尚未attempt时取回同次私有installer artifacts。关联、路径持久化、size/SHA校验及Retrieved事实由DD caller负责，Download不新增摘要验证或业务状态职责。 |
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
| Caller / actor | — |
| Calls | C05-F02 |
| State / side effect | Ping目标尚未实现；C25-F07与DD C26-F05实际恢复均用C05-F04 Run和C05-F03失效旧pool，不因重连能力已交而宣称Ping实现。 |
| Result / debug | 与网络代理测速区分 |
| Minimal verification | 按本函数明确行为选择最小验证；无固定单元/集成数量、覆盖率或形式 Gate。 |
| Worker task | C05-F10 |

## C06-F01 — `CreateTask(kind, nodeID, payload)`

| Field | Current contract |
|---|---|
| Owner | PM00 / Controller Platform, Store Core & Task Runtime |
| Kind / points | service / 3 |
| Responsibility | 持久化 queued 任务。 |
| Input | 任务类型/节点/payload |
| Output | Task |
| Caller / actor | C03-F07;C06-F08;C07-F09;C21-F07;C22-F08;C26-F01;C19-F04;C23-F08;C23-F06;C25-F02;C25-F05;C25-F06;C25-F07;C25-F03;C25-F11;C25-F08;C25-F09;C21-F08;C27-F02（恢复预检成功后）;C20-F13;C21-F03;C21-F04 |
| Calls | C01-F27 |
| State / side effect | 保持单次ID生成/一次repository Create；#1789由caller Dispatcher在创建/挂接私有plan后接受运行，浏览器ctx仅用于创建，执行用进程ctx。 Bootstrap复用原Task/registry/runner与单Dispatcher：exact node.bootstrap handler，安全payload/phase持久后原终态收尾；wire/schema不变。 Client B reset复用CreateTask(kind=client.traffic.reset,nodeID=nil)与原Dispatcher；本函数不执行或解释reset payload。 本次复用kind=node.traffic.reset、明确node_id；不解释/执行payload。 #2020复用kind=node.apt.update、精确node_id与queued/null安全payload；本函数只创建原九字段Task，不解释或执行apt。 #2022复用node.kernel.install、准确Node和所选包三字段queued payload；仍只创建，不解释payload或取得执行授权。 #2024复用node.kernel.default、准确Node及entry_id/snapshot queued安全payload；原Task只创建，执行授权在调用域私有内存admission，不从payload取得。 #2026 复用node.reboot/准确Node/queued安全payload；仍只创建九字段Task，执行授权只在领域本进程admission。 #2035 只创建kind=node.system.upgrade/准确Node-mode安全queued payload，升级授权在领域本进程admission，不由本函数解释或恢复。 只创建node.custom.command/精确Node/原command queued payload，命令一次性授权在领域本进程admission，不解释或恢复执行。 为明确确认的tuning或cleanup创建node.network.tuning/node.provider.cleanup原queued九字段Task及settings或selection/snapshot；本服务只一次持久创建，领域本进程admission不从本服务或payload恢复。 Controller restore预检成功后沿原CreateTask新建null Node/controller.restore；本代请求在HTTP202收尾后交root，不入Dispatcher或旧payload重放。 正常DNS复用cloudflare.dns.upsert/proxy、saved hostname关联NodeID及安全queued payload；本函数不解释DNS/秘密或执行CF，授权仅本进程私有admission。 |
| Result / debug | TASK_CREATED只记录opaque task_id；返回完整持久queued Task，本函数不启动执行。 |
| Minimal verification | 按本函数明确行为选择最小验证；无固定单元/集成数量、覆盖率或形式 Gate。 Bootstrap HTTP202→真实SQLite/Dispatcher→unknown及恢复不重放定向验证见PM03任务。 #2020实际消费者与PM本人新输入/DB-key正常Controller/SPA→真实Debian/SSH→Task/kernel、同库重开和保全证据见 docs/pm/PM13/workers/apt-update.md#pm独立验收与交付。 #2022准确三字段/202、真实apt/dpkg、SQL-SSE-Tasks/同DB-key重开、失败与不重放验证见 docs/pm/PM13/workers/kernel-install.md#pm-独立验收与收口。 #2024固定实现/最小Go-Web-REST/正常build及PM独立Bookworm50→47、新Node-DBkey生产SPA-HTTP-共享SSH实际成功/只读write2失败、SQL=SSE=DOM、同key新Controller-browser/17表-schema和远端字节保全见 docs/pm/PM13/workers/kernel-default.md#worker-交付与-pm-验收；原provider不重跑历史矩阵。 #2026 本题实现与正常System/一次Task-SSH、新boot及完整SystemInfo、有界unknown和同DB-key回看验证入口为 docs/pm/PM13/workers/node-reboot.md；原provider证明保持自身版本边界。 #2035 具体正常System/原Task-SSH/SQL-SSE-DOM与独立新输入/同DB-key新Controller-browser及保全证据见 docs/pm/PM13/workers/system-upgrade.md；旧provider证明按未改版本复用。 #2044有限网络调优原独立亲验按其版本复用，见docs/pm/PM13/workers/network-tuning.md#worker交付与pm独立亲验。#2046明确服务stop/包remove的固定实现、prepare与actual V3越界拒绝、真实combined success/prerm100 partial/实际中断unknown、正常SPA-Task-共享SSH及SQL-SSE-DOM/同DB-key重开不重放、完整中心与远端保全和资源退出，取docs/pm/PM13/workers/provider-cleanup.md#worker交付与pm独立亲验；不重跑旧七能力。 |
| Worker task | docs/pm/PM03/workers/bootstrap-managed-node.md;docs/pm/PM13/workers/apt-update.md;docs/pm/PM13/workers/kernel-install.md;docs/pm/PM13/workers/kernel-default.md;docs/pm/PM13/workers/node-reboot.md;docs/pm/PM13/workers/network-tuning.md;docs/pm/PM13/workers/provider-cleanup.md;docs/pm/PM14/workers/controller-recovery.md;docs/pm/PM12/workers/cloudflare-dns-records.md |
| Paths | internal/controller/tasks |


## C06-F02 — `RegisterHandler(kind, handler)`

| Field | Current contract |
|---|---|
| Owner | PM00 / Controller Platform, Store Core & Task Runtime |
| Kind / points | service / 3 |
| Responsibility | 启动时注册任务处理器。 |
| Input | kind/handler |
| Output | error |
| Caller / actor | C00-F04 |
| Calls | — |
| State / side effect | 仅操作本Function明确职责对应的领域状态或注入依赖；路径ownership见active_module_map。 Bootstrap复用原Task/registry/runner与单Dispatcher：exact node.bootstrap handler，安全payload/phase持久后原终态收尾；wire/schema不变。 #2020 BuildController在原registry注册node.apt.update→AptUpdateService.HandleTask，注册失败原样返回；不新建runner/Dispatcher或自动执行。 #2022原registry注册node.kernel.install→KernelInstallService.HandleTask，失败上抛；原runner/单Dispatcher与九字段协议不变。 #2024 BuildController在原registry注册node.kernel.default→KernelDefaultService.HandleTask，失败上抛；原runner/单Dispatcher与Task协议保持。 #2026 BuildController在原registry注册node.reboot→NodeRebootService.HandleTask，注册失败上抛；原runner/单Dispatcher不改。 #2035 BuildController原registry注册node.system.upgrade→SystemUpgradeService.HandleTask，失败上抛；原单runner/Dispatcher/Task协议保持。 BuildController原registry注册node.custom.command→CustomCommandService.HandleTask，失败上抛；原runner/单Dispatcher/Task wire保持。 BuildController在同registry注册node.network.tuning/node.provider.cleanup→各service.HandleTask；仅注册不执行业务，失败上抛，原runner/单Dispatcher保持，handler执行受各领域本进程一次admission。 同一BuildController以原证书Service.HandleDNSTask注册cloudflare.dns.upsert/proxy，仅注册不执行业务；失败上抛、无新Dispatcher。 |
| Result / debug | 成功返回 nil；重复 kind 返回 controller.task_handler_already_registered 并保留原 handler；启动 caller 须传播注册失败，不能当作启动成功。 |
| Minimal verification | 按本函数明确行为选择最小验证；无固定单元/集成数量、覆盖率或形式 Gate。 Bootstrap HTTP202→真实SQLite/Dispatcher→unknown及恢复不重放定向验证见PM03任务。 #2020实际消费者与PM本人新输入/DB-key正常Controller/SPA→真实Debian/SSH→Task/kernel、同库重开和保全证据见 docs/pm/PM13/workers/apt-update.md#pm独立验收与交付。 #2022准确三字段/202、真实apt/dpkg、SQL-SSE-Tasks/同DB-key重开、失败与不重放验证见 docs/pm/PM13/workers/kernel-install.md#pm-独立验收与收口。 #2024固定实现/最小Go-Web-REST/正常build及PM独立Bookworm50→47、新Node-DBkey生产SPA-HTTP-共享SSH实际成功/只读write2失败、SQL=SSE=DOM、同key新Controller-browser/17表-schema和远端字节保全见 docs/pm/PM13/workers/kernel-default.md#worker-交付与-pm-验收；原provider不重跑历史矩阵。 #2026 本题实现与正常System/一次Task-SSH、新boot及完整SystemInfo、有界unknown和同DB-key回看验证入口为 docs/pm/PM13/workers/node-reboot.md；原provider证明保持自身版本边界。 #2035 具体正常System/原Task-SSH/SQL-SSE-DOM与独立新输入/同DB-key新Controller-browser及保全证据见 docs/pm/PM13/workers/system-upgrade.md；旧provider证明按未改版本复用。 #2044有限网络调优原独立亲验按其版本复用，见docs/pm/PM13/workers/network-tuning.md#worker交付与pm独立亲验。#2046明确服务stop/包remove的固定实现、prepare与actual V3越界拒绝、真实combined success/prerm100 partial/实际中断unknown、正常SPA-Task-共享SSH及SQL-SSE-DOM/同DB-key重开不重放、完整中心与远端保全和资源退出，取docs/pm/PM13/workers/provider-cleanup.md#worker交付与pm独立亲验；不重跑旧七能力。 |
| Worker task | docs/pm/PM03/workers/bootstrap-managed-node.md;docs/pm/PM13/workers/apt-update.md;docs/pm/PM13/workers/kernel-install.md;docs/pm/PM13/workers/kernel-default.md;docs/pm/PM13/workers/node-reboot.md;docs/pm/PM13/workers/network-tuning.md;docs/pm/PM13/workers/provider-cleanup.md;docs/pm/PM12/workers/cloudflare-dns-records.md |
| Paths | internal/controller/tasks |


## C06-F03 — `RunTask(ctx, taskID)`

| Field | Current contract |
|---|---|
| Owner | PM00 / Controller Platform, Store Core & Task Runtime |
| Kind / points | service / 3 |
| Responsibility | 按 Handler 执行并管理状态。 |
| Input | task_id |
| Output | Task |
| Caller / actor | C00-F05 / process Dispatcher;C20-F10 |
| Calls | C01-F28;C01-F29;C19-F04;C07-F09;C23-F08;C23-F06;C06-F05;C25-F11;C25-F08;C25-F09;C21-F06;C21-F07;C21-F08;C20-F10;C21-F03;C21-F04 |
| State / side effect | 读取queued Task并执行exact kind注册handler一次；handler可更新安全payload/phase/progress，runner再读最新行写success或failed终态。执行使用进程ctx；取消后仍完成持久收尾，保handler与写库cause，不负责重放或伪造Node成功。 Bootstrap复用原Task/registry/runner与单Dispatcher：exact node.bootstrap handler，安全payload/phase持久后原终态收尾；wire/schema不变。 Client B reset exact kind由注册域handler处理，仅该域admission允许执行；共享runner不变。 本次按现registry运行C23-F06；无当前进程admission不执行旧reset。 #2018 running后及handler返回后经C06-F05写固定system记录，末次日志尝试后写终态；反馈失败保cause并判failed，不跳过handler或覆盖安全领域结果。 正常DNS两kind执行同Service.HandleDNSTask一次；领域unknown留payload/phase，原succeeded/failed wire和固定task.runner日志保持，不重建CF授权或重放。 |
| Result / debug | 持久状态 queued/running/success/failed；HTTP adapter 将 success 映射为 succeeded。启动识别中断任务不自动重放副作用，结果未知先核对。 |
| Minimal verification | #1789真实Push生命周期/结果读取；shutdown取消竞争的真实SQLite定向证据见PM07 task。 Bootstrap HTTP202→真实SQLite/Dispatcher→unknown及恢复不重放定向验证见PM03任务。 #2018 PM独立预先输入/新DB-key正常executable与embedded SPA、真实SSH/CLI/UDS/Agent/Core成败、SQL后缀/分页/读错恢复/同库重开及GET零写零SSH通过；命令与原件见 docs/pm/PM00/workers/task-feedback.md#pm独立验收。 |
| Worker task | docs/pm/PM03/workers/bootstrap-managed-node.md;docs/pm/PM00/workers/task-feedback.md;docs/pm/PM12/workers/cloudflare-dns-records.md |
| Paths | internal/controller/tasks |


## C06-F04 — `SetPhase(taskID, phase, progress)`

| Field | Current contract |
|---|---|
| Owner | PM00 / Controller Platform, Store Core & Task Runtime |
| Kind / points | service / 3 |
| Responsibility | 通过原repo附属SetPhase持久真实执行阶段和原始进度。 |
| Input | ctx、taskID、phase、progress原始整数 |
| Output | error |
| Caller / actor | C26-F04;C26-F08;C19-F04;C25-F02;C25-F05;C25-F06;C25-F07;C25-F03;C25-F11;C25-F08;C25-F09 |
| Calls | C01-F29 |
| State / side effect | 只更新phase/progress/updated_at，不覆盖status/payload；真实Push upload/apply/observation/finalize为0，最终applied由原安全结果写100。 #2020仅SetPhase apt_running/raw0；completed/failed/unknown与实际退出事实由domain原UpdatePayload保存，不推造百分比。 #2022只记kernel_prepare/kernel_installing/raw0；安装结果由C25-F05原UpdatePayload保存，dpkg精确确认installed才100，其余不造进度。 #2024记录kernel_default_prepare/write/generate/readback/raw0；仅有效默认确认后的领域UpdatePayload写100，不由退出0推成功。 #2026 保存reboot_prepare/command/recovery/verify/complete原raw0，只有不同boot_id与同boot完整系统info由领域UpdatePayload确认rebooted才100。 #2035 C25-F03写upgrade_prepare/upgrade_running/upgrade_observe raw0；真实exit0且完整包对照才completed/100，保unknown真实退出/观察，不造中间百分比。 本题保存command_running/raw0；domain原UpdatePayload保存真实exit/unknown与output_complete，不从退出推造百分比。 原Feedback只写各实际阶段/progress0；tuning五阶段或cleanup prepare/stop_services/observe_services/remove_packages/observe_after，最终applied/completed100由领域UpdatePayload按运行/file或完整stop/remove观察写入，不从工具exit0臆造全系统完成。 |
| Result / debug | phase 使用稳定枚举 |
| Minimal verification | 按本函数明确行为选择最小验证；无固定单元/集成数量、覆盖率或形式 Gate。 #2018 PM独立预先输入/新DB-key正常executable与embedded SPA、真实SSH/CLI/UDS/Agent/Core成败、SQL后缀/分页/读错恢复/同库重开及GET零写零SSH通过；命令与原件见 docs/pm/PM00/workers/task-feedback.md#pm独立验收。 #2020实际消费者与PM本人新输入/DB-key正常Controller/SPA→真实Debian/SSH→Task/kernel、同库重开和保全证据见 docs/pm/PM13/workers/apt-update.md#pm独立验收与交付。 #2022准确三字段/202、真实apt/dpkg、SQL-SSE-Tasks/同DB-key重开、失败与不重放验证见 docs/pm/PM13/workers/kernel-install.md#pm-独立验收与收口。 #2024固定实现/最小Go-Web-REST/正常build及PM独立Bookworm50→47、新Node-DBkey生产SPA-HTTP-共享SSH实际成功/只读write2失败、SQL=SSE=DOM、同key新Controller-browser/17表-schema和远端字节保全见 docs/pm/PM13/workers/kernel-default.md#worker-交付与-pm-验收；原provider不重跑历史矩阵。 #2026 本题实现与正常System/一次Task-SSH、新boot及完整SystemInfo、有界unknown和同DB-key回看验证入口为 docs/pm/PM13/workers/node-reboot.md；原provider证明保持自身版本边界。 #2035 具体正常System/原Task-SSH/SQL-SSE-DOM与独立新输入/同DB-key新Controller-browser及保全证据见 docs/pm/PM13/workers/system-upgrade.md；旧provider证明按未改版本复用。 #2044有限网络调优原独立亲验按其版本复用，见docs/pm/PM13/workers/network-tuning.md#worker交付与pm独立亲验。#2046明确服务stop/包remove的固定实现、prepare与actual V3越界拒绝、真实combined success/prerm100 partial/实际中断unknown、正常SPA-Task-共享SSH及SQL-SSE-DOM/同DB-key重开不重放、完整中心与远端保全和资源退出，取docs/pm/PM13/workers/provider-cleanup.md#worker交付与pm独立亲验；不重跑旧七能力。 |
| Paths | internal/controller/tasks;internal/controller/tasks/feedback.go |
| Worker task | C06-F04;docs/pm/PM00/workers/task-feedback.md;docs/pm/PM13/workers/apt-update.md;docs/pm/PM13/workers/kernel-install.md;docs/pm/PM13/workers/kernel-default.md;docs/pm/PM13/workers/node-reboot.md;docs/pm/PM13/workers/network-tuning.md;docs/pm/PM13/workers/provider-cleanup.md |

## C06-F05 — `AppendLog(ctx, taskID, stream, source, message)`

| Field | Current contract |
|---|---|
| Owner | PM00 / Controller Platform, Store Core & Task Runtime |
| Kind / points | service / 3 |
| Responsibility | 验证全输入并按UTF-8边界分块追加同库日志。 |
| Input | 合法Task ID/stream/source、UTF-8 message≤65536bytes |
| Output | 最后已提交sequence,error；首块失败0 |
| Caller / actor | Controller services / background task runner;C06-F03;C19-F04;C25-F02;C25-F05;C25-F06;C25-F07;C25-F03;C25-F11;C25-F08;C25-F09 |
| Calls | C01-F30 |
| State / side effect | 先验证整个UTF8输入≤65536，再每块≤4096按字符边界调用C01-F30；后块失败保已提交前缀和最后sequence，不自动重试。source仅task.runner/node.push/node.apt.update/node.kernel.install/node.kernel.default/node.reboot/node.system.upgrade/node.custom.command/node.network.tuning/node.provider.cleanup。runner/Push仍固定安全system；既有System操作保各自producer的UTF8/URI处理。custom command直接增量保原合法UTF8/普通URI，非法byte\xNN和system解释由该producer处理，不套apt专用URI改写。原短事务/UTC/sequence/部分失败保持，无广播/cache/第二日志存储或任意source放开。 网络调优/组件清理真实工具双流和安全system沿各固定source及原追加/分块/UTC/序号，原wire/大小限制保持；反馈失败保cause和已观察效果。 |
| Result / debug | 单条限制大小，超长分片 |
| Minimal verification | 按本函数明确行为选择最小验证；无固定单元/集成数量、覆盖率或形式 Gate。 #2018 PM独立预先输入/新DB-key正常executable与embedded SPA、真实SSH/CLI/UDS/Agent/Core成败、SQL后缀/分页/读错恢复/同库重开及GET零写零SSH通过；命令与原件见 docs/pm/PM00/workers/task-feedback.md#pm独立验收。 #2020实际消费者与PM本人新输入/DB-key正常Controller/SPA→真实Debian/SSH→Task/kernel、同库重开和保全证据见 docs/pm/PM13/workers/apt-update.md#pm独立验收与交付。 #2022准确三字段/202、真实apt/dpkg、SQL-SSE-Tasks/同DB-key重开、失败与不重放验证见 docs/pm/PM13/workers/kernel-install.md#pm-独立验收与收口。 #2024固定实现/最小Go-Web-REST/正常build及PM独立Bookworm50→47、新Node-DBkey生产SPA-HTTP-共享SSH实际成功/只读write2失败、SQL=SSE=DOM、同key新Controller-browser/17表-schema和远端字节保全见 docs/pm/PM13/workers/kernel-default.md#worker-交付与-pm-验收；原provider不重跑历史矩阵。 #2026 本题实现与正常System/一次Task-SSH、新boot及完整SystemInfo、有界unknown和同DB-key回看验证入口为 docs/pm/PM13/workers/node-reboot.md；原provider证明保持自身版本边界。 #2035 具体正常System/原Task-SSH/SQL-SSE-DOM与独立新输入/同DB-key新Controller-browser及保全证据见 docs/pm/PM13/workers/system-upgrade.md；旧provider证明按未改版本复用。 #2044有限网络调优原独立亲验按其版本复用，见docs/pm/PM13/workers/network-tuning.md#worker交付与pm独立亲验。#2046明确服务stop/包remove的固定实现、prepare与actual V3越界拒绝、真实combined success/prerm100 partial/实际中断unknown、正常SPA-Task-共享SSH及SQL-SSE-DOM/同DB-key重开不重放、完整中心与远端保全和资源退出，取docs/pm/PM13/workers/provider-cleanup.md#worker交付与pm独立亲验；不重跑旧七能力。 |
| Paths | internal/controller/tasks;internal/controller/tasks/feedback.go |
| Worker task | C06-F05;docs/pm/PM00/workers/task-feedback.md;docs/pm/PM13/workers/apt-update.md;docs/pm/PM13/workers/kernel-install.md;docs/pm/PM13/workers/kernel-default.md;docs/pm/PM13/workers/node-reboot.md;docs/pm/PM13/workers/network-tuning.md;docs/pm/PM13/workers/provider-cleanup.md |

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
| Output | Task Controller恢复仍按原九字段/同ID与created_at回读，domain success映射succeeded，payload保本次complete/partial/unknown与原副本定位。 |
| Caller / actor | C02-F56 |
| Calls | C01-F28 |
| State / side effect | 仅操作本Function明确职责对应的领域状态或注入依赖；路径ownership见active_module_map。 |
| Result / debug | TASK_GET |
| Minimal verification | 按本函数明确行为选择最小验证；无固定单元/集成数量、覆盖率或形式 Gate。 |
| Worker task | C06-F10;docs/pm/PM14/workers/controller-recovery.md |
| Paths | internal/controller/tasks |

## C07-F01 — `BuildBootstrapPlan(nodeID, options)`

| Field | Current contract |
|---|---|
| Owner | PM03 / SSH Transport & Node Bootstrap |
| Kind / points | pure_or_adapter / 2 |
| Responsibility | 固定PUBLIC wcyws/xui-releases公开发行解析后，按 Core 生成唯一管理配置。Xray 走空 typed BuildNodeIR→CompileNode，sing-box 使用原生无入站配置及显式 loopback Clash API；不读取/保存业务Draft。 |
| Input | NodeID、显式 Core 版本和 loopback API、精确 Node 发行 tag。Xray 26.7.28 取可信组件，26.11.9 配 v0.1.7-pm07.3，历史 .2 仅供同计划明确失败重试。sing-box 1.14.4 配 v0.1.7-pm07.13，1.14.5 配 v0.1.7-pm07.16，1.14.6 仅配 bootstrap-v0.1.7-pm07.20。新专用 tag 超出旧 Xray/DD 发行语法。1.14.4 历史 .1、.4、.5、.6、.7、.12 仅供同计划明确失败重试。可选 retry_of。 |
| Output | private Plan：manifest声明私有源码H、公共tag解析metadata R、release ID、API资产ID/size/URL/digest、两架构Core冻结资产、Compiled.JSON及同源Agent config、planID。 |
| Caller / actor | C07-F09 |
| Calls | C11-F04;C17-F01 |
| State / side effect | 精确tag→公共R，按R读releases/<tag>.json并与已验API digest的manifest字节一致；source_commit为合法40位私有H声明，不要求H=R、不访问私有源码。拒draft/latest/任意URL/缺metadata或字节错配。Xray 的 loopback 管理入站及空 outbounds，或 sing-box 的 loopback Clash 管理端和空业务入站，无用户/A/B/source/revision；retry字段不改变plan内容身份。 |
| Result / debug | 可信来源失败在建Task前报依赖不可用；不以target_commitish作commit。 |
| Minimal verification | v2 H与R不同正常通过、非法H/私有资产URL/metadata缺失及字节变化拒绝；无认证、固定公共API与R读取。其余实证见PM03唯一任务。 |
| Paths | internal/controller/bootstrap/plan.go; internal/controller/bootstrap/releases.go; internal/controller/bootstrap/initial_core.go |
| Worker task | docs/pm/PM03/workers/bootstrap-managed-node.md |


## C07-F02 — `ProbeBootstrapEnvironment(nodeID)`

| Field | Current contract |
|---|---|
| Owner | PM03 / SSH Transport & Node Bootstrap |
| Kind / points | service / 3 |
| Responsibility | 现有read-only环境provider保留；组合shell在下载前核root、Debian12/13、uname amd64/arm64与systemd。磁盘/内存/端口全面检测仍为未交规划。 |
| Input | node_id |
| Output | EnvironmentReport |
| Caller / actor | C07-F09 |
| Calls | C05-F04 |
| State / side effect | 未知架构/OS在下载前失败；活动服务/既有未知安装拒绝mutation。 |
| Result / debug | 只阻止明确不支持 OS/arch |
| Minimal verification | 见PM03 bootstrap-managed-node唯一任务：官方Core/同源health、真实systemd由PM验证；公开发行及HTTP→自下载最终验收分开记实。 |
| Worker task | docs/pm/PM03/workers/bootstrap-managed-node.md |


## C07-F03 — `DownloadNodeBinaries(plan)`

| Field | Current contract |
|---|---|
| Owner | PM03 / SSH Transport & Node Bootstrap |
| Kind / points | service / 3 |
| Responsibility | SSH shell令Node直连固定HTTPS下载xnode、Agent和官方Xray zip；每文件SHA256通过后才允许执行/安装。 |
| Input | private trusted Plan；实际Node uname，不接受公开架构选择。 |
| Output | 已校验staging文件或真实download/verify-assets失败回执。 |
| Caller / actor | C07-F09 |
| Calls | C05-F04 |
| State / side effect | 现curl生成点固定--http1.1，三个精确资产均保原HTTPS/redirect/defaultCA/URL和逐件digest后才执行；无retry/fallback/新配置。独占本Task临时目录，退出只清理自己的staging；不上传Controller二进制、不使用latest、不更换digest兜底。 |
| Result / debug | unsupported_arch/asset_digest_mismatch等安全代码，错字节不得执行。 |
| Minimal verification | 见PM03 bootstrap-managed-node唯一任务：官方Core/同源health、真实systemd由PM验证；公开发行及HTTP→自下载最终验收分开记实。 |
| Paths | internal/controller/bootstrap/download.go |
| Worker task | docs/pm/PM03/workers/bootstrap-managed-node.md |


## C07-F04 — `InstallNodeLayout(plan)`

| Field | Current contract |
|---|---|
| Owner | PM03 / SSH Transport & Node Bootstrap |
| Kind / points | service / 3 |
| Responsibility | 保留旧目录leaf；新组合在归属检查后经公开InitNode创建canonical目录。 |
| Input | canonical /etc/xui、/var/lib/xui、/run/xui目录计划 |
| Output | error |
| Caller / actor | C07-F09 |
| Calls | C05-F05 |
| State / side effect | 首次拒已有config/DB/binary/unit/drop-in；显式停止态同plan重试仅复用本次拥有且字节仍匹配的文件。 |
| Result / debug | BOOTSTRAP_LAYOUT |
| Minimal verification | 见PM03 bootstrap-managed-node唯一任务：官方Core/同源health、真实systemd由PM验证；公开发行及HTTP→自下载最终验收分开记实。 |
| Worker task | docs/pm/PM03/workers/bootstrap-managed-node.md |


## C07-F05 — `InstallNodeSystemd(plan)`

| Field | Current contract |
|---|---|
| Owner | PM03 / SSH Transport & Node Bootstrap |
| Kind / points | service / 3 |
| Responsibility | 新组合安装root Agent和唯一xray.service，Agent After/Wants=xray，无Requires/PartOf；cert timer仍未交。 |
| Input | unit/timer 模板 |
| Output | error |
| Caller / actor | C07-F09 |
| Calls | C05-F05 |
| State / side effect | 实际Core绑定/启动后enable两服务、start Agent并有界等本次UDS；active/PID不单独算成功。 |
| Result / debug | 保真实install/start阶段与已完成动作；不stop/restart已有服务。 |
| Minimal verification | 见PM03 bootstrap-managed-node唯一任务：官方Core/同源health、真实systemd由PM验证；公开发行及HTTP→自下载最终验收分开记实。 |
| Worker task | docs/pm/PM03/workers/bootstrap-managed-node.md |


## C07-F06 — `InitializeNodeState(plan)`

| Field | Current contract |
|---|---|
| Owner | PM03 / SSH Transport & Node Bootstrap |
| Kind / points | service / 3 |
| Responsibility | 旧xnode init leaf保留；新组合调用N00-F01 InitNodeDetailed生成同源Agent config与原新库counter。 |
| Input | NodeID、Core类型/显式API及已核digest的Agent路径。 |
| Output | InitResult含实际steps、AgentConfigWritten和FailurePhase。 |
| Caller / actor | C07-F09 |
| Calls | C05-F05;N00-F01 |
| State / side effect | 缺新Core/API的旧公开init语义不变；Bootstrap前置拒已有业务，安全retry不归零counter、不改身份。 |
| Result / debug | config/state/agent/unit真实partial保留，不造成功。 |
| Minimal verification | 见PM03 bootstrap-managed-node唯一任务：官方Core/同源health、真实systemd由PM验证；公开发行及HTTP→自下载最终验收分开记实。 |
| Worker task | docs/pm/PM03/workers/bootstrap-managed-node.md |


## C07-F07 — `InstallInitialCore(plan)`

| Field | Current contract |
|---|---|
| Owner | PM03 / SSH Transport & Node Bootstrap |
| Kind / points | service / 3 |
| Responsibility | 内部bootstrap-managed消费完整private输入，按 Core 安装固定官方二进制，再校验并以唯一配置启动对应的受控 systemd unit。 |
| Input | 冻结的本架构所选版本 Core archive 和 SHA、Plan.CoreConfig 字节、唯一配置路径及同源 API。sing-box 按显式版本核匹配 Node 组件和官方程序摘要。 |
| Output | 实际config-check/config-write/start收据及安全partial/unknown。 |
| Caller / actor | C07-F09 |
| Calls | C05-F05;C05-F04;N07-F02;N04-F01;N04-F02 |
| State / side effect | 临时配置带.json后缀；启动前写start_attempted，启动后中断unknown不重放；无Bundle/业务revision。 |
| Result / debug | core-check失败保真实动作，不能靠exit0/文件存在冒管理成功。 |
| Minimal verification | 见PM03 bootstrap-managed-node唯一任务：官方Core/同源health、真实systemd由PM验证；公开发行及HTTP→自下载最终验收分开记实。 |
| Paths | internal/controller/bootstrap/service.go; cmd/xnode/core_bootstrap.go; internal/node/slots/initial_core.go |
| Worker task | docs/pm/PM03/workers/bootstrap-managed-node.md |


## C07-F08 — `VerifyBootstrap(nodeID)`

| Field | Current contract |
|---|---|
| Owner | PM03 / SSH Transport & Node Bootstrap |
| Kind / points | service / 3 |
| Responsibility | 核本次 Core 启动链、Agent installed executable/canonical config、fresh health/snapshot IDs、NodeID、API/version/boot 及配置摘要。Xray 核零 counter，sing-box 核同次 systemd 进程和冻结版本、实际架构的官方 binary 摘要。 |
| Input | 本次冻结Plan及完整安装执行receipt。 |
| Output | error；仅全部事实匹配才允许outcome=managed。 |
| Caller / actor | C07-F09 |
| Calls | C05-F04;N02-F07;N02-F08 |
| State / side effect | DB/Core均healthy；running_config仍无revision，缺业务source自治unavailable；丢回执/错配unknown，无自动重启/重放/ready写入。原DD确认模式另用VerifyConfirmedBootstrap要求本次core-confirmed及实际尾段，复用共同身份/配置/health/snapshot验证；普通首次core-started要求不变，准确前提取PM14 DD owning合同。 sing-box 管理回执核 `sing_box` 与 `management_health`，业务 revision 空，traffic 明确不可用。 |
| Result / debug | bootstrap.receipt_unknown/receipt_mismatch；snapshot五段与health五字段不改。 |
| Minimal verification | 见PM03 bootstrap-managed-node唯一任务：官方Core/同源health、真实systemd由PM验证；公开发行及HTTP→自下载最终验收分开记实。 |
| Paths | internal/controller/bootstrap/verify.go; cmd/xnode/core_bootstrap.go |
| Worker task | docs/pm/PM03/workers/bootstrap-managed-node.md |


## C07-F09 — `RunOneClickBootstrap(nodeID, options)`

| Field | Current contract |
|---|---|
| Owner | PM03 / SSH Transport & Node Bootstrap |
| Kind / points | orchestrator / 8 |
| Responsibility | 冻结private plan后现Dispatcher.Enqueue，exact kind handler一次执行SSH组合并持久领域结果。 |
| Input | NodeID及Options；retry_of只接受同Node/failed/同plan/非unknown旧Task。 DD内部ExecutePlan/ConfirmExistingCore由C26-F06提供本次fresh准入与固定Plan。 |
| Output | 完整queued Task，kind=node.bootstrap；最终真实managed或failed/unknown安全payload。 内部同步返回原Result/error，由DD保存同一Task，不enqueue子Task自等。 |
| Caller / actor | C02-F15;C26-F06;C06-F03 |
| Calls | C07-F01;C07-F02;C07-F03;C07-F04;C07-F05;C07-F06;C07-F07;C07-F08;C06-F01;C01-F28;C01-F29;C01-F34 |
| State / side effect | 执行用进程ctx；持久payload同时保source_commit=H与metadata_commit=R、安全资产身份/实际动作/回执，不含config正文/凭据/任意stdout。retry_root保持最初归属；进程遗留queued/running只分类unknown不重派。DD内部ConfirmExistingCore只确认同原owner已运行Core并补未执行管理尾段，原锁内核事实及再次复核，直接复用原CLI/结果验证；不经过普通首装/retry，不清Started或重启Core。 |
| Result / debug | 失败保真实phase；启动后/回执丢失failed+unknown；Task持久失败保cause，只有验证且payload持久成功才handler nil。 |
| Minimal verification | 见PM03 bootstrap-managed-node唯一任务：官方Core/同源health、真实systemd由PM验证；公开发行及HTTP→自下载最终验收分开记实。 |
| Paths | internal/controller/bootstrap/service.go |
| Worker task | docs/pm/PM03/workers/bootstrap-managed-node.md |


## C08-F01 — `CreateTemplate(ctx,input)`

| Field | Current contract |
|---|---|
| Owner | PM15 / Reuse, Static Export & Template Repository |
| Kind / points | service / 3 |
| Responsibility | 明确saved source建立独立current三类型模板，ordinary VLESS完整node快照与原single-outbound资格一致。 |
| Input | 严格互斥三arm：outbound恰{type=outbound,name,source_node_id,source_outbound_id}四required/non-null string；inbound恰{type=inbound,name,source_node_id,source_inbound_id}四required/non-null string；node恰{type=node,name,source_node_id}三required/non-null string。name/source IDs非空不trim，unknown/mixed/null拒绝；只明确saved source.GetTx。outbound原六加ordinary gate及三引用合同按docs/pm/PM15/workers/vless-outbound-templates.md保持；node/NodeClone共享整份资格为两P0 active inbound、原六active outbound加ordinary VLESS：typed service_uuid空，RAW/XHTTP/WS/gRPC matching非nil对象（{}有效），none或TLS/Reality matching对象；id missing/null/empty、level nil/0按原typed保存，不加Compile认证gate；internal/dual/非string service_uuid/坏matching仍拒绝，inactive arms保值。完整整份合同见docs/pm/PM15/workers/vless-node-reuse.md。 |
| Output | actual type安全TemplateView：outbound/inbound仍十一top key及各自source-selector/reference精确arm；outbound schema xui-outbound-template/v1、原六加ordinary vless，references恰dependency_required/dialer_proxy_required/download_dialer_proxy_required三个required bool（false也输出），inbound仅原dialer bool。node仍十top key id/name/type/schema_version/version/source/created_at/updated_at/counts/environment，无protocol/references；source恰node_id/draft_version/saved_at，counts恰inbounds/outbounds实际长度。node对active ordinary VLESS以Outbound N命名parent/一层download address-port/interface、present TLS/Reality serverName及cert-key file；原六inactive VLESS不新增提示，原白名单保持；://或@?#值隐藏，不泄id/service_uuid/password/privateKey/headers/opaque/document/payload。 |
| Caller / actor | C02-F59 |
| Calls | C01-F21;C01-F40;C01-F02 |
| State / side effect | 原同一个WithTx：source.GetTx→完整snapshot/version1→CreateTx/readback新定义。node snapshot仍原五字段entity/3006 SQL和xui-node-template/v1，内含完整xui-draft/v1四组、schema/Core、ID-tag/顺序/default ID/dependency ID/common-download dialer tag、普通远端id-level、typed/opaque/RawMessage大整数/零值/nil-empty/全部transport-security-advanced-download与inactive/ProfileRefs/UI/配置秘密；不逐出站映射/重排/补Freedom或route、不解释opaque/修复坏配置。source Save不追随，Update/Delete定义不回写旧实例/后来Binding；source/template/target版本分列，无新schema/provider/历史表/cache/CAS/第二生成来源。原single-outbound/inbound快照和wire行为保持，不读local/Binding/GlobalClient/finalJSON。 |
| Result / debug | 无新增模板/API事件；原domain/writer cause/request_id与安全message保留，不记录payload/认证/秘密；saved/current/local/Compile/Core运行分开，不宣称Push/applied。 本轮ordinary整份资格复用原诊断；完整配置/身份/策略保全与保存-Compile-运行分层按docs/pm/PM15/workers/vless-node-reuse.md。 |
| Minimal verification | 普通VLESS整份新增状态转换：node CRUD/current安全view、source显式Save不追随/Update后旧实例保持/Delete仅定义；正常Templates原未配置及最终确认全Binding空替换、正常Nodes新Clone/独立完整Document与A quota-mode不带计划。原Xray四matching和rich下载实际控件独立Save、同DB-key新PID/profile实际回读、预封完整Document/full12逐key-type-value-order-整数及明确ID路由；新增资格路径必要失败/全Tx零partial、全当前schema/每表全部列行BLOB与非零身份A-B/水位历史保全。focused Go/实际受影响Web-REST/TS/normal embedded build。独立source-input-seal与实际验收只取docs/pm/PM15/workers/vless-node-reuse.md；#2119及原未变guard/事务/已验协议证明按原版本复用，不重跑旧矩阵。 |
| Paths | internal/controller/templates/types.go;internal/controller/templates/doc.go;internal/controller/templates/service.go;internal/controller/templates/instantiate.go;internal/controller/app/outbound_template_integration_test.go;internal/controller/templates/inbound_template.go;internal/controller/app/inbound_template_integration_test.go;internal/controller/templates/node_template.go;internal/controller/templates/node_template_test.go;internal/controller/app/node_template_integration_test.go;internal/controller/templates/vless_template_test.go |
| Worker task | docs/pm/PM15/workers/vless-node-reuse.md |


## C08-F02 — `UpdateTemplate(ctx,id,input)`

| Field | Current contract |
|---|---|
| Owner | PM15 / Reuse, Static Export & Template Repository |
| Kind / points | service / 3 |
| Responsibility | 同actual type显式读取本次saved source更新独立current version，完整node和原single实例均不联动。 |
| Input | 严格互斥三arm：outbound恰{type=outbound,name,source_node_id,source_outbound_id}四required/non-null string；inbound恰{type=inbound,name,source_node_id,source_inbound_id}四required/non-null string；node恰{type=node,name,source_node_id}三required/non-null string。name/source IDs非空不trim，unknown/mixed/null拒绝；只明确saved source.GetTx。outbound原六加ordinary gate及三引用合同按docs/pm/PM15/workers/vless-outbound-templates.md保持；node/NodeClone共享整份资格为两P0 active inbound、原六active outbound加ordinary VLESS：typed service_uuid空，RAW/XHTTP/WS/gRPC matching非nil对象（{}有效），none或TLS/Reality matching对象；id missing/null/empty、level nil/0按原typed保存，不加Compile认证gate；internal/dual/非string service_uuid/坏matching仍拒绝，inactive arms保值。完整整份合同见docs/pm/PM15/workers/vless-node-reuse.md。 |
| Output | actual type安全TemplateView：outbound/inbound仍十一top key及各自source-selector/reference精确arm；outbound schema xui-outbound-template/v1、原六加ordinary vless，references恰dependency_required/dialer_proxy_required/download_dialer_proxy_required三个required bool（false也输出），inbound仅原dialer bool。node仍十top key id/name/type/schema_version/version/source/created_at/updated_at/counts/environment，无protocol/references；source恰node_id/draft_version/saved_at，counts恰inbounds/outbounds实际长度。node对active ordinary VLESS以Outbound N命名parent/一层download address-port/interface、present TLS/Reality serverName及cert-key file；原六inactive VLESS不新增提示，原白名单保持；://或@?#值隐藏，不泄id/service_uuid/password/privateKey/headers/opaque/document/payload。 |
| Caller / actor | C02-F60 |
| Calls | C01-F42;C01-F21;C01-F41;C01-F02 |
| State / side effect | 原同一个WithTx：current.GetTx/同actual type→本次source.GetTx→完整snapshot/version+1→UpdateTx/readback，保ID/created_at，只name/payload/updated_at。node snapshot仍原五字段entity/3006 SQL和xui-node-template/v1，内含完整xui-draft/v1四组、schema/Core、ID-tag/顺序/default ID/dependency ID/common-download dialer tag、普通远端id-level、typed/opaque/RawMessage大整数/零值/nil-empty/全部transport-security-advanced-download与inactive/ProfileRefs/UI/配置秘密；不逐出站映射/重排/补Freedom或route、不解释opaque/修复坏配置。source Save不追随，Update/Delete定义不回写旧实例/后来Binding；source/template/target版本分列，无新schema/provider/历史表/cache/CAS/第二生成来源。原single-outbound/inbound快照和wire行为保持，不读local/Binding/GlobalClient/finalJSON。 |
| Result / debug | 无新增模板/API事件；原domain/writer cause/request_id与安全message保留，不记录payload/认证/秘密；saved/current/local/Compile/Core运行分开，不宣称Push/applied。 本轮ordinary整份资格复用原诊断；完整配置/身份/策略保全与保存-Compile-运行分层按docs/pm/PM15/workers/vless-node-reuse.md。 |
| Minimal verification | 普通VLESS整份新增状态转换：node CRUD/current安全view、source显式Save不追随/Update后旧实例保持/Delete仅定义；正常Templates原未配置及最终确认全Binding空替换、正常Nodes新Clone/独立完整Document与A quota-mode不带计划。原Xray四matching和rich下载实际控件独立Save、同DB-key新PID/profile实际回读、预封完整Document/full12逐key-type-value-order-整数及明确ID路由；新增资格路径必要失败/全Tx零partial、全当前schema/每表全部列行BLOB与非零身份A-B/水位历史保全。focused Go/实际受影响Web-REST/TS/normal embedded build。独立source-input-seal与实际验收只取docs/pm/PM15/workers/vless-node-reuse.md；#2119及原未变guard/事务/已验协议证明按原版本复用，不重跑旧矩阵。 |
| Paths | internal/controller/templates/types.go;internal/controller/templates/doc.go;internal/controller/templates/service.go;internal/controller/templates/instantiate.go;internal/controller/app/outbound_template_integration_test.go;internal/controller/templates/inbound_template.go;internal/controller/app/inbound_template_integration_test.go;internal/controller/templates/node_template.go;internal/controller/templates/node_template_test.go;internal/controller/app/node_template_integration_test.go;internal/controller/templates/vless_template_test.go |
| Worker task | docs/pm/PM15/workers/vless-node-reuse.md |


## C08-F03 — `DeleteTemplate(ctx,id)`

| Field | Current contract |
|---|---|
| Owner | PM15 / Reuse, Static Export & Template Repository |
| Kind / points | service / 3 |
| Responsibility | 删除精确模板定义；三类型实例及后来身份关联保持独立。 |
| Input | template_id |
| Output | DeleteReport{template_id}，实际删除；缺行NOT_FOUND |
| Caller / actor | C02-F61 |
| Calls | C01-F44 |
| State / side effect | 只调用原repo显式Delete一次；不访问/回写Node Draft、身份/Binding/账本/applied/Task或自动Push。 新inbound与旧outbound均只删definition，版本/实例/后来原Clients关联独立，原Delete错误/cause不变。 #1993 node删除仍只定义，不回写完整Document实例或后来Binding/身份；原Delete wire/错误保持，产品与PM独立新p2完整亲验已通过。 |
| Result / debug | 无新增模板事件；普通预览隐藏秘密，原domain/cause及事务错误保留；实际保存、Compile和运行分开 #1993沿原code/cause/request_id，无partial/内部秘密回显或重试；普通node预览无singular protocol。 |
| Minimal verification | 原#1988/#1990已交两类型CRUD/版本/同tx保存/原Save-Clients-新进程Compile与SQL/15表证明按未变版本复用，完整证据只取原任务；#1993相关三Go包/REST-page/TypeScript/normal嵌入SPA均exit0；PM本人51字段全新literal/fresh DB-key亲验38阶段：完整node CRUD/v1-v2-v3/只APIAddress及四组-ID-tag-引用保值、未配置target边界、原Save/Clients显式关联/同DB-key新Controller-browser两P0真实身份Compile、真实SQL500零partial及全部15表/schema含非零snapshot保全均通过。完整caller input/oracle/命令及独立PM亲验只取docs/pm/PM15/workers/node-templates.md；产品654e6b21/task143b9456与实际限制见唯一任务，不重跑旧accepted网络矩阵。 |
| Paths | internal/controller/templates/types.go;internal/controller/templates/doc.go;internal/controller/templates/service.go;internal/controller/templates/instantiate.go;internal/controller/app/outbound_template_integration_test.go;internal/controller/templates/node_template.go;internal/controller/templates/node_template_test.go;internal/controller/app/node_template_integration_test.go |
| Worker task | docs/pm/PM15/workers/node-templates.md |


## C08-F04 — `InstantiateTemplate(ctx,templateID,input)`

| Field | Current contract |
|---|---|
| Owner | PM15 / Reuse, Static Export & Template Repository |
| Kind / points | service / 3 |
| Responsibility | 原单Tx实例化完整独立node配置含ordinary VLESS：未配置guard或明确全Binding空替换；原single-outbound三引用/inbound追加保持。 |
| Input | outbound无type原四required/non-null string target_node_id/tag/dependency_outbound_id/dialer_proxy_outbound_id，仅新增optional string download_dialer_proxy_outbound_id；新key省略为空、显式null INVALID_ARGUMENT、非string API_BAD_JSON。source非空引用各自明确目标ID，source空对应输入空，不造download/sockopt。inbound原六required字段（type/target/tag/port/default ID/dialer ID）和node原type/target/APIAddress三required string+仅可省略replace_document:true保持，均拒绝新download key含null；type=outbound alias/unknown/mixed拒绝。原single wire见docs/pm/PM15/workers/vless-outbound-templates.md；node current node/NodeClone共享整份资格为两P0 active inbound、原六active outbound加ordinary VLESS：typed service_uuid空，RAW/XHTTP/WS/gRPC matching非nil对象（{}有效），none或TLS/Reality matching对象；id missing/null/empty、level nil/0按原typed保存，不加Compile认证gate；internal/dual/非string service_uuid/坏matching仍拒绝，inactive arms保值。完整整份合同见docs/pm/PM15/workers/vless-node-reuse.md。 |
| Output | outbound恰{template_id,template_version,outbound_id,draft}；inbound原{template_id,template_version,inbound_id,draft}；node原{type=node,template_id,template_version,draft}。draft为commit后实际保存完整target，template_version取同Tx current；源Draft/template/target Draft版本独立。不加flat target_node_id/outbound_tag，失败零result/HTTP无data/原cause/request_id。 |
| Caller / actor | C02-F62 |
| Calls | C10-F02;C01-F41;C01-F21;C01-F02;C13-F01;C01-F18;C12-F01 |
| State / side effect | 原一个caller-owned WithTx：current TemplateRepo.GetTx→target.GetTx→ID/tag保留/三映射→C13-F01完整deep-copy→copyDraftTx+原Patch(full Outbounds append1)→SaveTx/version+1/readback→commit。仅target document/draft_version/updated_at三列，无缺行初始化/第二tx/cache/CAS/retry/自动Push。dependency按target唯一ID写ID；common与一层download dialer各自目标唯一ID在同Tx取唯一非空tag，source空对应输入空、不新造对象；旧六inactive VLESS下载同规则。保留现ID/typed dependency和inbound default dangling ID、所有outbound tags及in/out common dialers、每个outbound一层download非空tag含inactive/dangling；不扫opaque/修旧引用。失败rollback/零result/原cause/request_id，所有其它target组/旧outbounds值序/source/模板/旧实例/身份Binding/独立非零A-B/watermark/history/Node/revision/applied/Task/key保全；source==target合法，实例化不重读source。node完整快照和安全环境按docs/pm/PM15/workers/vless-node-reuse.md；不把ordinary gate升级为认证/Compile validator。原inbound同Tx全targetBinding只读避ID/C12-F01/仅Inbounds追加/port-tag-default-dialer和node无selector未配置无applied全Binding空guard、replace_document:true仅放宽已有Document-applied且全Binding仍空、四完整组仅明确APIAddress/Patch-SaveTx原result均保持。无Freedom/重排/自动route/新Core网络Push声明。 |
| Result / debug | 无新增模板/API事件；原domain/writer cause/request_id与安全message保留，不记录payload/认证/秘密；saved/current/local/Compile/Core运行分开，不宣称Push/applied。 本轮ordinary整份资格复用原诊断；完整配置/身份/策略保全与保存-Compile-运行分层按docs/pm/PM15/workers/vless-node-reuse.md。 |
| Minimal verification | 普通VLESS整份新增状态转换：node CRUD/current安全view、source显式Save不追随/Update后旧实例保持/Delete仅定义；正常Templates原未配置及最终确认全Binding空替换、正常Nodes新Clone/独立完整Document与A quota-mode不带计划。原Xray四matching和rich下载实际控件独立Save、同DB-key新PID/profile实际回读、预封完整Document/full12逐key-type-value-order-整数及明确ID路由；新增资格路径必要失败/全Tx零partial、全当前schema/每表全部列行BLOB与非零身份A-B/水位历史保全。focused Go/实际受影响Web-REST/TS/normal embedded build。独立source-input-seal与实际验收只取docs/pm/PM15/workers/vless-node-reuse.md；#2119及原未变guard/事务/已验协议证明按原版本复用，不重跑旧矩阵。 |
| Paths | internal/controller/templates/types.go;internal/controller/templates/doc.go;internal/controller/templates/service.go;internal/controller/templates/instantiate.go;internal/controller/app/outbound_template_integration_test.go;internal/controller/templates/instantiate_inbound.go;internal/controller/templates/instantiate_inbound_test.go;internal/controller/app/inbound_template_integration_test.go;internal/controller/templates/node_template.go;internal/controller/templates/node_template_test.go;internal/controller/app/node_template_integration_test.go;internal/controller/templates/instantiate_node.go;internal/controller/templates/instantiate_node_test.go;internal/controller/app/node_template_replace_integration_test.go;docs/pm/PM15/workers/node-template-replace.md;internal/controller/templates/vless_template_test.go |
| Worker task | docs/pm/PM15/workers/vless-node-reuse.md |


## C08-F05 — `NodeCloner.CloneNode(ctx, sourceNodeID, CloneNodeInput) (CloneNodeResult, error)`

| Field | Current contract |
|---|---|
| Owner | PM15 / Reuse, Static Export & Template Repository |
| Kind / points | service / 3 |
| Responsibility | 新Node完整配置复合命令的唯一transaction owner：一次原WithTx读源Node/saved Draft/可选A，创建新Node/F21空target/原F03完整Replace-SaveTx/可选A，全部同caller tx；不创建临时template。 |
| Input | 已有保存source NodeID及明确新alias/host/port/已有credential/api_address；source实际saved xui-draft/v1 Document，node/NodeClone共享整份资格为两P0 active inbound、原六active outbound加ordinary VLESS：typed service_uuid空，RAW/XHTTP/WS/gRPC matching非nil对象（{}有效），none或TLS/Reality matching对象；id missing/null/empty、level nil/0按原typed保存，不加Compile认证gate；internal/dual/非string service_uuid/坏matching仍拒绝，inactive arms保值。可选source已保存独立A。 |
| Output | commit后CloneNodeResult{Node,Draft,Source{NodeID,DraftVersion,SavedAt},NodePolicy?}；全新Node、完整独立Document仅改Core.APIAddress、显式DraftVersion2/新envelope/applied空、源A quota/mode精确readback或null；失败zero result保原cause。 #2121当前Clone wire：node_policy为null或精确{node_id,quota_bytes,node_usage_mode,reset_policy:null}四键；node_id对应实际new NodeID、quota/mode保原义及lossless整数，fixed/recent计划不复制。Clone REST仅本方法严格四键/null，缺字段/非null计划/未知字段拒绝，不加旧三键兼容或fallback、不扩共享isNodeQuota。 |
| Caller / actor | C02-F16 |
| Calls | C10-F03;C03-F09;C01-F21;C23-F01;C01-F02 |
| State / side effect | GetTx缺保存行不初始化，不调用C10-F01/身份；F21 GetOrCreateTx初始化本命令new target EmptyDocument/version1，caller以target envelope/显式Version2交原F03+copyDraftTx SaveTx/readback。源A存在只复制quota/mode（0耗尽）、missing保持missing；源后续Save/A不追随。Node元数据/时间明确全新，source envelope/applied/Client/Binding/B/账本/计数/trust/revision/Task/snapshot/文件资源不复制。任一步/commit失败整体rollback，原cause、无partial，不新DB/migration/CAS/retry/补偿删除或自动SSH/Bootstrap/关联/Compile/Push。 node/NodeClone共享整份资格为两P0 active inbound、原六active outbound加ordinary VLESS：typed service_uuid空，RAW/XHTTP/WS/gRPC matching非nil对象（{}有效），none或TLS/Reality matching对象；id missing/null/empty、level nil/0按原typed保存，不加Compile认证gate；internal/dual/非string service_uuid/坏matching仍拒绝，inactive arms保值。源A只quota/mode，fixed/recent计划和历史不复制；模板替换保目标A是另一命令。完整xui-draft/v1四组/schema/Core/ID-tag/顺序/default-dependency-common-download引用、远端id-level与typed/opaque/RawMessage大整数/presence/所有inactive/ProfileRefs/UI/配置秘密保值；不逐出站映射/重排/补Freedom-route/修复坏配置。 |
| Result / debug | 复用原WithTx tx_id/duration、NODE_CREATED及Draft/Node repo安全diagnostic，无新增clone event日志。只明确new Core.APIAddress，保listen/port/证书路径/配置秘密/ID-tag与引用，不清洗任意IP/opaque值；原保存/Compile/运行与Profile/renderer/文件适用边界保持。 本轮ordinary整份资格复用原诊断；完整配置/身份/策略保全与保存-Compile-运行分层按docs/pm/PM15/workers/vless-node-reuse.md。 |
| Minimal verification | 普通VLESS整份新增状态转换：node CRUD/current安全view、source显式Save不追随/Update后旧实例保持/Delete仅定义；正常Templates原未配置及最终确认全Binding空替换、正常Nodes新Clone/独立完整Document与A quota-mode不带计划。原Xray四matching和rich下载实际控件独立Save、同DB-key新PID/profile实际回读、预封完整Document/full12逐key-type-value-order-整数及明确ID路由；新增资格路径必要失败/全Tx零partial、全当前schema/每表全部列行BLOB与非零身份A-B/水位历史保全。focused Go/实际受影响Web-REST/TS/normal embedded build。独立source-input-seal与实际验收只取docs/pm/PM15/workers/vless-node-reuse.md；#2119及原未变guard/事务/已验协议证明按原版本复用，不重跑旧矩阵。 #2121必要Clone REST精确四键/reset_policy:null及null策略、0/大整数保持，缺字段/非null计划/额外字段拒绝；原正常Nodes成功消费的PM独立亲验证据见本任务PM验收节。 |
| Paths | internal/controller/templates/clone_node.go;internal/controller/app/node_clone_integration_test.go;internal/controller/templates/node_template.go |
| Worker task | docs/pm/PM15/workers/vless-node-reuse.md |


## C08-F06 — `CopyInbound(ctx, sourceNodeID, inboundID, targetNodeID, CopyInput) (CopyResult,error)`

| Field | Current contract |
|---|---|
| Owner | PM15 / Reuse, Static Export & Template Repository |
| Kind / points | service / 3 |
| Responsibility | 复制完整typed两P0配置和全部源成员引用，原子保存目标Draft与Binding。 |
| Input | 已保存源Node/入站、单一不同目标Node；CopyInput为Tag/Port/DefaultOutboundID/BindingDefaults，defaults仅源派生且目标缺Binding的Client显式bool。完整合同 docs/pm/PM15/workers/cross-node-inbound-copy.md |
| Output | CopyResult{Draft,InboundID,Bindings}；commit成功后的目标实际Draft及本次六字段Binding readback，失败零结果。 |
| Caller / actor | C29-F05;POST /api/v1/nodes/{id}/inbounds/{inbound_id}/copy (附属HTTP，非C02-F16) |
| Calls | C12-F01;C10-F02;C01-F02;C01-F21;C01-F18;C08-F08 |
| State / side effect | 同一WithTx内GetTx源/目标、ListBindingsByNodeTx全部含disabled→避Document及所有Binding引用分配inbound-N→F01纯值→transaction-bound原F02→F08/原F04。目标tag/非零port冲突无写，outbound明确目标ID或空映射；新Binding显式Enabled，既有保持。原独立caller无新原子/CAS承诺；无身份/账本克隆、自动Save local/Push、Profile/文件部署。 |
| Result / debug | tag/port冲突409须用户修改；strict新wire/null/defaults错误400；原provider code/cause/request_id保持，外层事务失败templates.copy_inbound_failed，无配置/凭据诊断。 |
| Minimal verification | 真实router RED→SQLite Copy/重开/原Compile；PM正常嵌入SPA两P0、新Controller/browser同DB-key及真实后段Binding失败全回滚；材料与准备限制见 docs/pm/PM15/workers/cross-node-inbound-copy.md |


## C08-F07 — `CopyOutbound(ctx,sourceNodeID,outboundID,targetNodeID,input) (OutboundCopyResult,error)`

| Field | Current contract |
|---|---|
| Owner | PM15 / Reuse, Static Export & Template Repository |
| Kind / points | service / 3 |
| Responsibility | 原六非Relay及普通VLESS RAW/XHTTP/WS/gRPC matching保存出站完整配置跨节点Copy；三引用显式目标映射与原同库中心保存。 |
| Input | 一次本事务最新保存source/target Draft与source outbound ID；OutboundCopyInput{Tag,DependencyOutboundID,DialerProxyOutboundID,DownloadDialerProxyOutboundID}。三项source非空各显式目标唯一ID，空source保持空/presence；HTTP原四required nonnull string仅增optional download_dialer_proxy_outbound_id，省略等价空映射、显式null invalid、非string API_BAD_JSON。普通id未完成仍保typed值，matching {}可复制；完整presence/错误见 docs/pm/PM15/workers/cross-node-vless-outbound-copy.md。 |
| Output | 真实目标持久Draft与新OutboundID；仅末尾追加一个完整typed独立副本，含ordinary id/level指针及全部inactive/opaque/download；只明确新ID/tag和三引用，失败零结果/零Copy提交且保provider code/cause/request_id。 |
| Caller / actor | Template/Clone HTTP API;C29-F06 |
| Calls | C13-F01;C10-F02;C01-F02;C01-F21 |
| State / side effect | 一次WithTx纯GetTx源目标（缺行不创建）；新outbound-N避全部target IDs及typed default/dependency dangling ID，新tag避全部target tags、in/out common dialer与所有outbound一层typed download dialer（含inactive/dangling）。dependency写显式目标ID；common/download各从独立目标唯一ID取非空唯一精确tag，源空不造下载/Sockopt。C13-F01完整pure后append→原PatchService(copyDraftTx)仅Outbounds→原SaveTx readback→commit。仅target document/draft_version/updated_at各次版本+1，source/local/旧序/其他组/applied/身份Binding/非零A-B-watermark-history/Task-revision/key保持。只一层typed，不解释opaque，不补Freedom/自动route/重排；Normalize可改变implicit default，原Inbound Basic显式ID路由验收。模板six gate/internal Relay及完整Compile validator不扩。 |
| Result / debug | 沿原common错误/request_id与repository cause；opaque IDs/阶段、无配置秘密日志。ordinary matching资格不等于Compile认证/组合合法或Core转发；不复制身份/账本，不新增Core/network/Push/applied声明。 |
| Minimal verification | 当前#2117已由PM独立派前不同input/完整Documents/full12 literals与新DB-key首次正常生产亲验通过、seal零修订；正常embedded SPA四Copy/三不同映射、原目标六连接与代表matching/advanced/download控件、独立Save/新PID-profile重读/完整Compile和显式ID路由；新下载失败/dangling tag冲突/写后SQLrollback及完整schema/all-table-BLOB保全。pure id/level/download双向隔离、{}与缺id保值、internal/dual/badmatching拒绝及旧六/template共享pure回归；focused检查与PM独立完整证据见 docs/pm/PM15/workers/cross-node-vless-outbound-copy.md。原#1965六类证明见 docs/pm/PM15/workers/cross-node-outbound-copy.md，未变历史/网络矩阵不重跑。 |
| Paths | internal/controller/templates/copy_outbound.go;internal/controller/httpapi/templates/copy_outbound.go;internal/controller/httpapi/templates/copy_outbound_test.go;internal/controller/app/outbound_copy_integration_test.go;internal/controller/app/outbound_template_integration_test.go;docs/pm/PM15/workers/cross-node-vless-outbound-copy.md |
| Active worker task | docs/pm/PM15/workers/cross-node-vless-outbound-copy.md |


## C08-F08 — `CopyClientSet(ctx, assigner, clientIDs, targetNodeID, inboundID, existing, bindingDefaults) ([]NodeClientBinding,error)`

| Field | Current contract |
|---|---|
| Owner | PM15 / Reuse, Static Export & Template Repository |
| Kind / points | service / 3 |
| Responsibility | 复用同一GlobalClient/B，合并目标入站关联并保节点级Enabled。 |
| Input | F06同tx派生全部源ClientID/目标Binding快照、新目标入站ID；defaults精确覆盖缺目标Binding成员，显式bool；assigner为绑定当前tx的原F04。 |
| Output | 原F04/F16的本次完整Binding持久readback列表；失败nil并保provider cause。 |
| Caller / actor | Template/Clone HTTP API;C08-F06 |
| Calls | C09-F04 |
| State / side effect | 已有InboundIDs原顺序/重复/旧引用与Enabled/CreatedAt保持，只追加新ID一次；新Binding仅新ID并取显式default。拒绝缺项/非派生成员/已有Binding覆盖；无身份凭据或流量复制。合并属于F08，原F04仍完整upsert；事务由F06持有。 |
| Result / debug | 复用同一用户身份与B引用；不复制/重置B、节点A或运行计数。 |
| Minimal verification | 源disabled成员、目标existing on/off、新true/false、dangling避让、后段真实SQL失败全回滚见 docs/pm/PM15/workers/cross-node-inbound-copy.md |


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


## C08-F10 — `ListTemplates(ctx)`

| Field | Current contract |
|---|---|
| Owner | PM15 / Reuse, Static Export & Template Repository |
| Kind / points | service / 3 |
| Responsibility | 纯读实际持久三类型current安全列表。 |
| Input | 无filter/query参数；内部调用TemplateRepo.List(ctx,TemplateFilter{}) |
| Output | ID升序非nil混合三类型[]；actual type安全TemplateView：outbound/inbound仍十一top key及各自source-selector/reference精确arm；outbound schema xui-outbound-template/v1、原六加ordinary vless，references恰dependency_required/dialer_proxy_required/download_dialer_proxy_required三个required bool（false也输出），inbound仅原dialer bool。node仍十top key id/name/type/schema_version/version/source/created_at/updated_at/counts/environment，无protocol/references；source恰node_id/draft_version/saved_at，counts恰inbounds/outbounds实际长度。node对active ordinary VLESS以Outbound N命名parent/一层download address-port/interface、present TLS/Reality serverName及cert-key file；原六inactive VLESS不新增提示，原白名单保持；://或@?#值隐藏，不泄id/service_uuid/password/privateKey/headers/opaque/document/payload。 |
| Caller / actor | C02-F63 |
| Calls | C01-F43 |
| State / side effect | 只解持久current snapshot，node使用共享ordinary matching资格，原single-outbound/inbound精确arm和三required引用bool保持；不回读source/初始化/save/读成员，坏payload保cause无partial。node snapshot仍原五字段entity/3006 SQL和xui-node-template/v1，内含完整xui-draft/v1四组、schema/Core、ID-tag/顺序/default ID/dependency ID/common-download dialer tag、普通远端id-level、typed/opaque/RawMessage大整数/零值/nil-empty/全部transport-security-advanced-download与inactive/ProfileRefs/UI/配置秘密；不逐出站映射/重排/补Freedom或route、不解释opaque/修复坏配置。source Save不追随，Update/Delete定义不回写旧实例/后来Binding；source/template/target版本分列，无新schema/provider/历史表/cache/CAS/第二生成来源。 |
| Result / debug | 无新增模板/API事件；原domain/writer cause/request_id与安全message保留，不记录payload/认证/秘密；saved/current/local/Compile/Core运行分开，不宣称Push/applied。 本轮ordinary整份资格复用原诊断；完整配置/身份/策略保全与保存-Compile-运行分层按docs/pm/PM15/workers/vless-node-reuse.md。 |
| Minimal verification | 普通VLESS整份新增状态转换：node CRUD/current安全view、source显式Save不追随/Update后旧实例保持/Delete仅定义；正常Templates原未配置及最终确认全Binding空替换、正常Nodes新Clone/独立完整Document与A quota-mode不带计划。原Xray四matching和rich下载实际控件独立Save、同DB-key新PID/profile实际回读、预封完整Document/full12逐key-type-value-order-整数及明确ID路由；新增资格路径必要失败/全Tx零partial、全当前schema/每表全部列行BLOB与非零身份A-B/水位历史保全。focused Go/实际受影响Web-REST/TS/normal embedded build。独立source-input-seal与实际验收只取docs/pm/PM15/workers/vless-node-reuse.md；#2119及原未变guard/事务/已验协议证明按原版本复用，不重跑旧矩阵。 |
| Paths | internal/controller/templates/types.go;internal/controller/templates/doc.go;internal/controller/templates/service.go;internal/controller/templates/instantiate.go;internal/controller/app/outbound_template_integration_test.go;internal/controller/templates/inbound_template.go;internal/controller/templates/node_template.go;internal/controller/templates/node_template_test.go;internal/controller/app/node_template_integration_test.go;internal/controller/templates/vless_template_test.go |
| Worker task | docs/pm/PM15/workers/vless-node-reuse.md |


## C08-F11 — `GetTemplate(ctx,templateID)`

| Field | Current contract |
|---|---|
| Owner | PM15 / Reuse, Static Export & Template Repository |
| Kind / points | service / 3 |
| Responsibility | 纯读实际持久三类型current安全单定义。 |
| Input | template_id |
| Output | actual type安全TemplateView：outbound/inbound仍十一top key及各自source-selector/reference精确arm；outbound schema xui-outbound-template/v1、原六加ordinary vless，references恰dependency_required/dialer_proxy_required/download_dialer_proxy_required三个required bool（false也输出），inbound仅原dialer bool。node仍十top key id/name/type/schema_version/version/source/created_at/updated_at/counts/environment，无protocol/references；source恰node_id/draft_version/saved_at，counts恰inbounds/outbounds实际长度。node对active ordinary VLESS以Outbound N命名parent/一层download address-port/interface、present TLS/Reality serverName及cert-key file；原六inactive VLESS不新增提示，原白名单保持；://或@?#值隐藏，不泄id/service_uuid/password/privateKey/headers/opaque/document/payload。 |
| Caller / actor | C02-F64 |
| Calls | C01-F41 |
| State / side effect | 只解持久current snapshot，node使用共享ordinary matching资格，原single-outbound/inbound精确arm和三required引用bool保持；不回读source/初始化/save/读成员，坏payload保cause无partial。node snapshot仍原五字段entity/3006 SQL和xui-node-template/v1，内含完整xui-draft/v1四组、schema/Core、ID-tag/顺序/default ID/dependency ID/common-download dialer tag、普通远端id-level、typed/opaque/RawMessage大整数/零值/nil-empty/全部transport-security-advanced-download与inactive/ProfileRefs/UI/配置秘密；不逐出站映射/重排/补Freedom或route、不解释opaque/修复坏配置。source Save不追随，Update/Delete定义不回写旧实例/后来Binding；source/template/target版本分列，无新schema/provider/历史表/cache/CAS/第二生成来源。 |
| Result / debug | 无新增模板/API事件；原domain/writer cause/request_id与安全message保留，不记录payload/认证/秘密；saved/current/local/Compile/Core运行分开，不宣称Push/applied。 本轮ordinary整份资格复用原诊断；完整配置/身份/策略保全与保存-Compile-运行分层按docs/pm/PM15/workers/vless-node-reuse.md。 |
| Minimal verification | 普通VLESS整份新增状态转换：node CRUD/current安全view、source显式Save不追随/Update后旧实例保持/Delete仅定义；正常Templates原未配置及最终确认全Binding空替换、正常Nodes新Clone/独立完整Document与A quota-mode不带计划。原Xray四matching和rich下载实际控件独立Save、同DB-key新PID/profile实际回读、预封完整Document/full12逐key-type-value-order-整数及明确ID路由；新增资格路径必要失败/全Tx零partial、全当前schema/每表全部列行BLOB与非零身份A-B/水位历史保全。focused Go/实际受影响Web-REST/TS/normal embedded build。独立source-input-seal与实际验收只取docs/pm/PM15/workers/vless-node-reuse.md；#2119及原未变guard/事务/已验协议证明按原版本复用，不重跑旧矩阵。 |
| Paths | internal/controller/templates/types.go;internal/controller/templates/doc.go;internal/controller/templates/service.go;internal/controller/templates/instantiate.go;internal/controller/app/outbound_template_integration_test.go;internal/controller/templates/inbound_template.go;internal/controller/templates/node_template.go;internal/controller/templates/node_template_test.go;internal/controller/app/node_template_integration_test.go;internal/controller/templates/vless_template_test.go |
| Worker task | docs/pm/PM15/workers/vless-node-reuse.md |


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
| Responsibility | 一次同库短事务读取、合并四身份字段、真实更新readback与读取全部绑定事实。 |
| Input | clientID；ClientPatch精确四字段Name/Email/VLESSUUID/HY2Auth presence指针，至少一项，遗漏保留；非空/无首尾空白原字符串，不生成/规范化 |
| Output | ClientUpdate{Client GlobalClient, AffectedNodeIDs []string}；实际全部Binding节点ID ASC含disabled，真实无绑定非nil空slice；失败零值 |
| Caller / actor | C02-F28;C00-F04 |
| Calls | C01-F02;C01-F12;C01-F13;C01-F19 |
| State / side effect | 同一WithTx中GetTx→merge→UpdateTx→ListBindingsByClientTx，commit后才返回；任一查询/解码/UNIQUE/commit失败回滚并保cause。原ID/stat/created_at、Binding/A/B/历史/raw保持；无默认设置/自动Push/SSH/Task/配置比较/pending表，不把未知绑定当空或旧applied当新身份已运行。 |
| Result / debug | 仅中心身份保存；本次绑定范围与未由此入口Push分开；日志仅opaque client_id，不输出凭据。 |
| Minimal verification | 本题真实SQLite事务/冲突/关联读取与commit失败回滚/重开、HTTP精确PATCH及页面consumer；PM固定head生产证明见 docs/pm/PM04/workers/client-identity-update.md#pm独立验收与交付。 |


## C09-F03 — `DeleteClient(ctx, clientID)`

| Field | Current contract |
|---|---|
| Owner | PM04 / Clients, Node Bindings & Repositories |
| Kind / points | service / 3 |
| Responsibility | 原子删除全局身份及全部独立Binding，返回本次真实受影响节点。 |
| Input | request context与精确client_id；空/首尾空白invalid，不trim或别名 |
| Output | DeleteReport{ClientID,AffectedNodeIDs}；node_id ASC、含disabled/空入站关联、无Binding非nil空[]；失败零report/error |
| Caller / actor | C02-F29;C00-F04 |
| Calls | C01-F14;C01-F19;C01-F02 |
| State / side effect | NewClientDeleter绑定同库现transactor/clientRepository；一次WithTx内ListBindingsByClientTx核身份/完整范围→DeleteTx清理，commit成功后才回report。缺失NotFound，读/写/commit失败保cause并回滚，无未知降为空成功。仅写身份/Binding，不写Draft或Traffic历史/策略，不自动F12/SSH/Push/Task。 |
| Result / debug | 清理受影响独立绑定后才成功；不清用户B历史账、不要求清Draft引用。 |
| Minimal verification | 本题最小同库原子删除/完整disabled节点范围/历史保全/实际SQL失败回滚、原Get/List/重开及原Compiler/显式Push与嵌入SPA证明见 docs/pm/PM04/workers/client-delete-workspace.md。 |
| Paths | internal/controller/clients/delete_client.go; internal/controller/clients/delete_client_test.go |
| Worker task | docs/pm/PM04/workers/client-delete-workspace.md |

## C09-F04 — `AssignClientToNode(ctx context.Context, input clients.NodeClientBinding) (clients.NodeClientBinding,error)`

| Field | Current contract |
|---|---|
| Owner | PM04 / Clients, Node Bindings & Repositories |
| Kind / points | service / 3 |
| Responsibility | 建立节点独立绑定。 |
| Input | 原ctx与完整NodeClientBinding；显式NodeID/ClientID/InboundIDs/Enabled，时间由F16负责；见PM04 client-binding-workspace v1 |
| Output | C01-F16同事务真实readback NodeClientBinding；失败零值且provider error/cause保持 |
| Caller / actor | C02-F30;C08-F08 |
| Calls | C01-F16 |
| State / side effect | 只调用caller-owned UpsertBinding(ctx,input)，原样完整替换单个(node_id,client_id)的InboundIDs/Enabled；false/[]有效，CreatedAt保留、UpdatedAt来自provider真实time.Now写入并读回。不写Draft/Traffic，不生成身份/时间，不CAS/合并/Push/跨节点联动。 #1962 F08完成合并后通过同tx adapter委派UpsertBindingTx；原签名/完整替换与standalone职责不变。 |
| Result / debug | 同节点唯一完整绑定；只传非Traffic关联字段；provider错误/cause保持，不回显credentials/stat identity。 |
| Minimal verification | 真实production router→F30→F04→F16同库SQLite双Node独立upsert/读取/reopen及已有compile消费；失败无假成功/旁路写入，见PM04 client-binding-workspace。 |


## C09-F05 — `UpdateNodeClientBinding(nodeID, clientID, patch)`

| Field | Current contract |
|---|---|
| Owner | PM04 / Clients, Node Bindings & Repositories |
| Kind / points | service / 3 |
| Responsibility | 仅修改一个已有(node,client)的inbound_ids/enabled，遗漏保留；额度、全局启用/到期由PM10维护。 |
| Input | ctx、exact nodeID/clientID、NodeClientBindingPatch{InboundIDs *[]string,Enabled *bool}；nil pointer遗漏，至少一项；false/非nil []有效，显式nil slice/null无效，只有两字段，无Traffic或身份默认。 |
| Output | 成功提交后的原F16真实六字段NodeClientBinding；未提交字段/CreatedAt/原数组顺序重复保留，失败零结果并保provider code/cause。 |
| Caller / actor | C02-F31;C09-F10 |
| Calls | C01-F02;C01-F17;C01-F16 |
| State / side effect | #2218冻结合同：同caller DB一次WithTx→GetBindingTx当前行→合并显式两字段→原UpsertBindingTx实际readback，Commit成功才返回；缺行不调用写、不创建，不生成时间/身份，不去重排序或验证/修复Draft引用。保其他Binding、GlobalClient/B/A/Draft/version/applied/所有历史。保存不额外SSH/F12/Task/Compile/Push，原正常后台独立执行分列。C09-F10仍为规划caller，不因本PATCH宣称alias交付；实现/亲验见本Task。 |
| Result / debug | 不影响其他节点；拒绝 quota/expiry/reset，Traffic Policy/Quota 由 PM10 独立维护 |
| Minimal verification | false-only保旧有序重复/未知入站引用；inbound-only含[]保enabled；双字段/遗漏/非法presence，缺行不建、当前同Tx读和真实SQL写后/commit失败零半写；正常SPA/同DB-key新进程回读/完整Compile/显式Push/Core见本Task。 |


## C09-F06 — `UnassignClientFromNode(ctx, nodeID, clientID)`

| Field | Current contract |
|---|---|
| Owner | PM04 / Clients, Node Bindings & Repositories |
| Kind / points | service / 3 |
| Responsibility | 只解除指定Node的独立Client Binding，保全局身份/其他Node关联及Draft、applied、策略和全部账本历史。 |
| Input | ctx context.Context、nodeID/clientID 原持久字符串；NewClientUnassigner 注入仅有 DeleteBinding 的 caller-owned F20 provider。附属HTTP只消费path id/node_id，body/query不作输入。 |
| Output | clients.DeleteReport{ClientID:clientID,AffectedNodeIDs:[]string{nodeID}},error；F20成功提交后才返回唯一节点report，失败零report/原provider error。HTTP200 common data精确client_id/affected_node_ids两个字段；缺失404、Invalid400、Unavailable503、SQL/Internal500。 |
| Caller / actor | C00-F04;C02-F01;C29-F08 |
| Calls | C01-F20;C02-F03 |
| State / side effect | domain单次调F20；附属NewUnassignHandler/HandleUnassignClient注册bodyless DELETE /api/v1/clients/{id}/bindings/{node_id}，复用deleteResponse及C02-F03 common writer并保cause/request_id/writer error。C02-F03边仅属HTTP adapter，domain不依赖HTTP/common。不调DecodeJSON、Draft、Traffic、SSH、F12、Task或Push；原Compiler下次读取排除该Node身份，远端仅随用户原显式Push移除。 |
| Result / debug | API_CLIENT_UNASSIGN与F20 BINDING_REPO_DELETE；中心提交不表示远端移除，原显式Push独立。 |
| Minimal verification | 本次精确双Node/其他Client、disabled/空Binding、错复合键/缺失、真实SQLite失败保全及同库重开；原Compiler与正常Controller嵌入SPA/原显式Push双官方Core证明见 docs/pm/PM04/workers/client-unassign-workspace.md#pm独立验收与交付。 |
| Paths | internal/controller/clients/unassign_client.go; internal/controller/clients/unassign_client_test.go; internal/controller/httpapi/clients/unassign.go; internal/controller/httpapi/clients/unassign_test.go |
| Worker task | docs/pm/PM04/workers/client-unassign-workspace.md |

## C09-F07 — `ListClientNodes(ctx, clientID)`

| Field | Current contract |
|---|---|
| Owner | PM10 / Traffic, Quota & Node Autonomy |
| Kind / points | service / 3 |
| Responsibility | 只读组合已存在全局 Client 的完整当前绑定与中心已入账的各绑定节点 Client lifetime 水位。 |
| Input | ctx, clientID；caller 为 F19/F05 窄 reader 提供同一个已迁移 Controller DB |
| Output | []ClientNodeView{Binding clients.NodeClientBinding, BookedLifetime *ClientLedgerWatermark}；保留 F19 的 NodeID 升序和 disabled；存在 Client 无绑定为非 nil 空集合，当前绑定无水位为 nil，已入账零水位为非 nil 零值。 |
| Caller / actor | C23-F12;C24-F01;C23-F05 |
| Calls | C01-F19;C23-F05 |
| State / side effect | 先以 F19 判 Client 存在，再按 NodeID 关联 F05 水位；纯读、不刷新/reset/ingest、不做 policy/资格/90秒过滤，不增加跨读取事务。两次读取不承诺同一时刻快照。Binding.Enabled 只是中心关联开关，BookedLifetime 不是节点 B cycle、远端实时用量或 synced/enforced/applied。全局 B cycle 和历史解绑贡献仍由 F05 原样提供。 C24-F01 消费完整当前绑定，仅取 Enabled/InboundIDs 限制；不以水位判 B 资格/Node 执行，不二次读取 ledger。 #2016附属C23-F05只消费本原只读方法：完整当前Binding含disabled和顺序/真实空，历史unbound留原ledger；不变更本F07及repository。 |
| Result / debug | F19 缺 Client 保留 NotFound/sql.ErrNoRows；任一 provider 失败返回 nil slice 和原 cause、无 partial。无数据不伪造零/资格/状态。 |
| Implementation paths | internal/controller/traffic/client_nodes.go; internal/controller/traffic/client_nodes_test.go |
| Minimal verification | 真实 Controller migrations/SQLite 与 F11 入账链：多节点含 disabled/未入账/历史解绑、完整字段和时间、空/缺失、零水位无 Usage/真实零 Usage、B cycle 与 lifetime 分离、纯读和原 cause；仅本服务定向测试。 #2016已由PM本人审fixed diff/实际provider并换独立literal、新DB/key亲跑正常Controller/HTTP/embeddedSPA；原Push/SSH/CLI/UDS/Agent/官方Core产生positive raw并由未改默认完整poller持久化，原stdout/BLOB hash相同。同key新process/browser保原观察/接收时间；真实SQLite读500无data、手动恢复及原编辑保持。全部16表schema/columns/rows/BLOB、GET零写零SSH/defaultpoll独立分类，以及相关Go/REST/component/TS/正常build均通过；原输入、来源/hash/实际命令与隔离限制取 docs/pm/PM10/workers/client-observation.md#pm-独立验收与产品收口。 |


## C09-F08 — `ListNodeClients(nodeID)`

| Field | Current contract |
|---|---|
| Owner | PM04 / Clients, Node Bindings & Repositories |
| Kind / points | service / 3 |
| Responsibility | 读取中心 node bindings，再按 binding 顺序读取 GlobalClient，返回只读绑定/统计身份视图；不读取节点状态，不把 display/credential 当 counter key。 |
| Input | node_id |
| Output | []NodeClientView：ClientID、Binding、XrayUserStatIdentity；不含展示字段或协议凭据，也不是跨 Draft/Client 原子冻结快照 |
| Caller / actor | C10-F01 |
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


## C09-F12 — `ListClients(ctx, filter)`

| Field | Current contract |
|---|---|
| Owner | PM04 / Clients, Node Bindings & Repositories |
| Kind / points | service / 3 |
| Responsibility | 经caller-owned窄repository List读完整全局Client集合；C00-F04仅构造并注入服务，HTTP实际调用。 |
| Input | 原context.Context + 空ClientFilter{} |
| Output | 完整八字段 []GlobalClient，保provider顺序/时间；provider失败nil、原error |
| Caller / actor | C02-F25;C00-F04 |
| Calls | C01-F15 |
| State / side effect | NewClientListReader绑定现clientRepository；ListClients转交原context/空filter，保持完整provider集合和错误，不生成身份/默认状态，不缓存、写库或判断资格。 |
| Result / debug | CLIENT_LIST；provider错误原样返回，失败不产生partial，不输出身份凭据 |
| Minimal verification | 同库真实repository→service→正常BuildController HTTP与生产嵌入SPA创建/刷新/重开/不同ID选择通过，见[PM04 #1825独立验收](../pm/PM04/workers/client-list-workspace.md#pm独立验收与交付)。 |
| Paths | internal/controller/clients/list_clients.go |
| Worker task | docs/pm/PM04/workers/client-list-workspace.md |


## C10-F01 — `GetOrCreateDraft(ctx context.Context, nodeID string) (drafts.DraftView,error)`

| Field | Current contract |
|---|---|
| Owner | PM17 / Drafts, Revisions & Configuration Workspace |
| Kind / points | service / 3 |
| Responsibility | 返回当前中心持久Draft与PM04只读绑定/统计身份视图；NewGetService注入真实DraftGetter/NodeClientLister。 |
| Input | 原node_id/context |
| Output | DraftView{Draft drafts.Draft, NodeClients []clients.NodeClientView}；JSON draft/node_clients；Draft原实体/Document、身份顺序及字段原值保留。 |
| Caller / actor | C02-F17;C10-F04 |
| Calls | C01-F21;C09-F08 |
| State / side effect | F21一次GetOrCreate后F08一次ListNodeClients；缺行只初始化version1未配置空态，不造Core/target/API/监听/用户。已有Draft不写；NodeClients不持久化、不含凭据、不形成第二份身份真相或编译快照。两个调用非原子，F08失败不回滚已提交初始化；不Save/编译/Push或改资格。 |
| Result / debug | 失败零DraftView，保留provider错误/cause；F21失败不调F08；不回显配置或凭据。精确实现与验证见PM17 workers/c10-f01-get-or-create-draft.md / #1289。 |
| Minimal verification | 真实migration/SQLite/F21/F08及其client repository，创建/重复读取/保存后reopen；最新绑定身份视图不改变持久Draft；最小错误及调用证据。 |
| Paths | internal/controller/drafts |
| Worker task | C10-F01 |


## C10-F02 — `PatchDraft(ctx context.Context,nodeID string,patch drafts.Patch)(drafts.Draft,error)`

| Field | Current contract |
|---|---|
| Owner | PM17 / Drafts, Revisions & Configuration Workspace |
| Kind / points | service / 3 |
| Responsibility | 中心配置局部编辑真实持久保存。 |
| Input | typed Patch可选Inbounds/Outbounds/Core/RawPatch；nil保留，显式值整组替换；列表caller提供完整新值；见PM17 c10-f02-patch-draft task C10-F09把已核目标历史Document四组均以非nil字段传入，仍是原Patch而非历史Draft元数据。 #2204 C21-F10只传所选修改后的完整Inbounds列表，其他三个组nil保留。 |
| Output | F22实际持久Draft/数据库时间；失败零Draft且provider code/cause保持 |
| Caller / actor | C02-F18;C08-F04;C08-F06;C08-F07;C10-F10;C19-F05;C20-F07;C20-F08;C21-F10;C10-F09;C20-F01 |
| Calls | C01-F21;C01-F22 |
| State / side effect | F21读取/创建→显式字段组替换→已读Version+1→F22保存；新行首次patch为2，空patch仍保存加1；两个repo调用各自事务，不提供跨调用原子性/CAS/并发合并保证。 #1962 Copy在自身同tx内注入窄adapter，GetOrCreate委派纯GetTx（缺行不创建），Save委派SaveTx；原签名及字段组完整替换/Version+1职责不变。上述独立事务说明继续适用于原standalone调用。 #1965 F07复用同tx copyDraftTx，仅传目标完整Outbounds组，原GetTx/SaveTx持久一次Version+1；source及其他组保持，standalone责任不改。 #1988 C08-F04沿同一copyDraftTx仅追加完整Outbounds，一次Version+1/GetTx/SaveTx；模板/目标读与Patch同caller事务，不改原standalone语义。 #1990 C08-F04同tx copyDraftTx根据actual type只非nil完整Inbounds或Outbounds追加一个，GetTx/SaveTx一次Version+1；standalone原两个repo调用独立事务语义、签名和其他Patch组保持。 #1993 C08-F04 node在同tx copyDraftTx传完整Document四个非nil组，仅Core APIAddress为caller明确覆写，原GetTx/SaveTx一次Version+1/readback，保target NodeID/CreatedAt/applied；未配置/全Binding空前提由F04判断。原standalone两repo独立事务、旧两模板单组追加及签名/其他caller保持。 #2204 F10在结束GetTx短只读事务后调用原standalone Patch；公开地址/SNI/明确证书路径一次保存，完整Tag含空值及其他状态由caller保持，不承诺跨调用原子性或CAS。 |
| Result / debug | 不接收Traffic Policy/Quota/PM04身份或绑定；schema/NodeID/Version/time不属于Patch；显式Core组按原值替换，未提交则保留；不隐式改target/API、不默认填充/编译/Push/推进applied；F03继续保存caller Version。F18 按其冻结 HTTP DTO 消费本签名，PM00 #1280 已完成真实 router/app 装配；其余 caller 仍须按真实实现核对，不据此宣称全部接通。 #1965保存源Copy仅显式完整Outbounds组，同事务归F07，错误无Copy提交，不调用编译/Push。 |
| Minimal verification | 真实migration/repository连续局部编辑→reopen，未选typed字段保留、RawPatch三态大数、版本+1；编码失败保已有行，provider cause；见task。 本题最小正常embedded SPA/SQLite六Copy、原控件/独立Save、同DB-key新Controller-browser/完整Compile与显式路由、引用冲突/SaveTx失败的PM独立证明见 docs/pm/PM15/workers/cross-node-outbound-copy.md#pm-独立验收与交付；不重验旧表单/协议/Core网络矩阵。 #1988相关Go六包/REST-page/TypeScript/normal embedded build均0；PM独立新p2正常Controller/SQLite/SPA亲验CRUD/v1-v2独立、SQL保存失败零data回滚、原控件Save/新进程新browser重开Compile/显式route/15表非零其他状态保持exit0。精确输入/命令与证据见唯一任务；未重跑旧accepted网络矩阵。 #1990相关5Go包count=1/REST-page/TypeScript/normal embedded build均exit0；PM独立fixed产品7779c5e1，用全部新literal/fresh DB-key亲跑正常Controller/SQLite/embeddedSPA两P0 CRUD/v1-v2独立、newID避disabled/悬空Binding不继承成员、原Xray实际控件Save/原Clients显式关联/新Controller-browser Compile真实UUID-HY2Auth/stat与明确default-dialer；48阶段完整15表/schema含非零node_snapshots保持，真实SQL500/no data/原cause及全表零partial、解除trigger后显式retry均通过。精确输入/命令/oracle/原记录及限制见docs/pm/PM15/workers/inbound-templates.md#pm-独立验收与交付；旧#1988/#1962证明按未变版本复用，无新Core/网络矩阵。 #1993完整四组分支/同tx SaveTx/只APIAddress及空目标、SQL零partial、原保存身份Compile及15表含snapshot亲验按docs/pm/PM15/workers/node-templates.md#pm-独立验收与交付已通过：相关三Go包与PM全新p2正常embeddedSPA的38阶段完整版本链/实际身份Compile/真实SQL500全15表schema含非零snapshot零partial，不重跑旧accepted网络矩阵。 #2204 原列表保存/真实失败/同库重开证明见 docs/pm/PM12/workers/hostname-binding.md。 |
| Worker task | docs/pm/PM15/workers/node-templates.md;docs/pm/PM12/workers/hostname-binding.md |
| Paths | internal/controller/drafts |


## C10-F03 — `ReplaceDraft(ctx context.Context, input drafts.Draft) (drafts.Draft, error)`

| Field | Current contract |
|---|---|
| Owner | PM17 / Drafts, Revisions & Configuration Workspace |
| Kind / points | service / 3 |
| Responsibility | Raw/import场景完整配置替换保存；#1995新NodeClone同caller tx复用原ReplaceService，无service行为改动。 |
| Input | 完整 typed drafts.Draft；caller提供目标NodeID、显式Version与全部Document；原冻结docs/pm/PM17/workers/c10-f03-replace-draft.md。#1995 F05提供new target envelope/version2及完整独立source Document仅改APIAddress，经copyDraftTx调用原service。 |
| Output | C01-F22实际持久读回drafts.Draft；保存caller Version/数据库时间与库内applied，失败zero Draft保provider code/cause。 |
| Caller / actor | C08-F05;C10-F04;C27-F06 |
| Calls | C01-F22 |
| State / side effect | 完整替换目标Document；不merge、默认填充、自动递增Version、隐式建行、编译、Push或推进applied。#1995 F05生产HTTP/app caller以已初始化target/显式Version2/完整Document经copyDraftTx→SaveTx/readback；C10-F04仍规划；#2239 C27-F06现提供既有目标当前Version+1及完整source.Document，经importDraftTx在原caller tx一次Replace→原SaveTx/readback，不初始化/改F03 provider；其独立结果见docs/pm/PM14/workers/draft-json-import.md。原standalone一次F22 Save保持。 |
| Result / debug | 先校验DocumentSchemaVersion；编码/结构检查复用F22，基础schema不等于Core可运行。#1995保原error/cause/zero Draft、不改版本或建行，不复制身份/traffic。 |
| Minimal verification | 真实migration→F21创建→原service连续替换→持久readback/reopen；schema/编码失败不改原行、missing不插入，见原F03冻结合同。 #1995 PM独立26阶段fresh DB-key正常Nodes/原Xray Save/Clients显式已有GlobalClient/同DB-key新Controller-browser两P0身份Compile、新Node已写后真实SQL500全15表/schema零partial及显式retry；九Go包无skip、REST-page/TS/normalbuild均0；完整输入/oracle/实际命令与polling限制见 docs/pm/PM15/workers/node-clone.md 和原Issue1995/PR1996。不重验accepted历史网络矩阵。 |
| Paths | internal/controller/drafts |
| Worker task | docs/pm/PM17/workers/c10-f03-replace-draft.md;docs/pm/PM15/workers/node-clone.md;docs/pm/PM14/workers/draft-json-import.md |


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
| Responsibility | 只读冻结已保存 typed Draft 与真实身份，复用既有投影后调用 BuildNodeIR，检查跨引用、端口、组合和必填字段。 #2143经共用readPreviewSnapshot→buildInput→BuildNodeIR读取可信service，与Preview/Frozen同源。 sing-box 复用同次冻结和 BuildNodeIR，沿 C17-F01 渲染；无 TLS 以固定中心官方二进制检查这些字节，普通 RAW、path-only WS 或 service-name-only gRPC TLS 证书/私钥属目标节点，合法渲染后经既有 C05-F04 认证/trust Run 将同次 compiled.JSON 原字节交所选 Node 已装、按实际 native 架构摘要与版本核验的固定官方 1.14.4 检查；不运行中心同路径 checker。 |
| Input | nodeID；NewValidationService(tx,DraftReader,ClientReader) 注入同库读取依赖；同一事务读取已保存 typed Draft 与 PM04 bindings/GlobalClient #2143可附加同一个typed supplied-tx RelayReader；BuildController真实注入，`ConfigureSingBoxNodeCheck(connectionManager)` 仅注入既有认证 SSH runner；旧三参caller仍可用，未配置 runner 的合法普通 RAW、path-only WS 或 service-name-only gRPC TLS 如实不可用。 |
| Output | ir.ValidationReport{Valid,Findings}；成功返回该次 IR 校验观察，sing-box 成功还要求官方 check 通过；配置失败返回首个真实 finding 与原 error，读取/事务运行失败零 report 与原 error |
| Caller / actor | C02-F19 |
| Calls | C01-F02;C01-F21;C01-F18;C01-F12;C11-F04;C20-F12;C17-F01;C05-F04 |
| State / side effect | 只读；不初始化/保存 Draft，不更新版本/时间/applied，不写身份/绑定，Xray 成功仅表示模型校验通过，缺 Profile 保留真实 resolver 错误。sing-box 无 TLS 校验器缺失、版不符或不可执行走 unavailable，官方配置拒绝给原报告 finding；普通 RAW、path-only WS 或 service-name-only gRPC TLS 合法编译后经所选节点固定命令校验实际架构/已装官方 binary SHA/版本，在目标以 `check --disable-color -c stdin` 消费原 native 字节；official 0 通过、1 返回 `singbox.config_rejected`/config 中文所选节点官方拒绝，SSH/信任/未装/错版或摘要/未执行及不合回包等不可用 HTTP503 UNAVAILABLE/零报告。节点私钥不回传，不传原 diagnostics、不修改节点运行/文件、无新业务 revision/Task；片外字段仍先按原 finding。C02-F19 HTTP handler 与 PM00 BuildController/BuildRouter 已生产接通同库 ValidationService；本轮C19-F01消费CompileFrozen自带Validation，不独立调用F05；F05原HTTP只读校验职责保留。 同库短只读Tx，reader核保存link/两端owned对象再给typed投影；Xray 不运行 CompileNode；sing-box 同次原渲染后仅检查，不调用部署编译/Save/初始化/改applied，HTTP输入输出保持，Compiler/CompileFrozen 不连接 SSH。 #2294 sing-box 普通 direct 原同次已保存值空或四 native strategy 先沿 C17-F01 原生编译再以原官方 checker 校验；其他非空值保持原保存及 outbounds[0].freedom.domain_strategy finding。配置接受不证明实际 Node DNS 可达或应用，原无TLS中心/RAW TLS目标checker不变。 #2295 普通 sing-box direct 的原 send_through 空或可无损具体单族 IP 同次先编译再官方 check；其它非空值保持保存并原 outbounds[0].send_through finding。校验不证明所选 Node 实有地址、拨号或应用；原 DNS/TLS 目标路径不变。 #2298 普通 HY2 必须 TLS，沿同一已保存目标校验路径，不读取或复制私钥。 |
| Result / debug | 保留 provider code/cause；配置 finding 使用真实 code/message/object/path，validation_code 优先，inbound_id/outbound_id 可映射对象；保留 JSON-ish/UI field 路径，不解析错误文本或回显凭据、native 配置或节点诊断；原目标安全因果可 unwrap，不在错误展示远端原输出。首个失败即停止，不承诺全部错误聚合。 Relay来源/owned漂移等真实读取或模型错误沿原report/error语义，不伪成功或制造service来源。 |
| Minimal verification | 按本函数明确行为选择最小验证；无固定单元/集成数量、覆盖率或形式 Gate。 #2294 固定 .13 真正常浏览器保存非空后 Compile400、新固定 .14 原 Save/新进程重开及同次实际官方校验，独验 [独立验证JSON](https://github.com/wcyws/xui/releases/download/controller-2273-dual-core.14/direct-dns-verification.json)。 #2295 固定 .14 literal Save/重开后 Compile400、新固定 .15 原 Save、同库重开及真实官方校验，[独立验证JSON](https://github.com/wcyws/xui/releases/download/controller-2273-dual-core.15/direct-source-verification.json)。 #2296 固定 .15 组合反证后新固定包实际同次两目标官校/错配及新进程重开，[独立验证JSON](https://github.com/wcyws/xui/releases/download/controller-2273-dual-core.16/ws-tls-verification.json)。 #2297 固定 .16 组合反证、新包同次两目标官校正反/新进程重开，[独立验证JSON](https://github.com/wcyws/xui/releases/download/controller-2273-dual-core.17/grpc-tls-verification.json)。 #2298 固定 .17 实际协议拒绝、新固定包同次两目标官校与重开，[独立验证JSON](https://github.com/wcyws/xui/releases/download/controller-2273-dual-core.18/hy2-verification.json)。 |


## C10-F06 — `CompileFrozen(ctx context.Context, nodeID string) (FrozenCompilation, error); CompilePreview(ctx context.Context, nodeID string) (compiler.CompiledNode, error) ; ReadAppliedExportSource(ctx, nodeID) (AppliedExportSource, error)`

| Field | Current contract |
|---|---|
| Owner | PM17 / Drafts, Revisions & Configuration Workspace |
| Kind / points | orchestrator / 5 |
| Responsibility | 一次短事务纯读冻结 Draft/Bindings/Clients，事务结束后按既有 Enabled/显式 InboundIDs/实际协议投影，再各一次 BuildNodeIR→按 Core 渲染（Xray `CompileNode` 或 sing-box `CompileSingBox`）。CompilePreview 委托 CompileFrozen 只取 Compiled；完整 typed XHTTP 与同级 XMUX 来自同次已保存 Document，精确合同见 PM17 workers/c10-f06-frozen-compilation.md 与 PM06 xhttp-inbound-fields。 同 Function 附属 get-only applied 入口：短事务读已有 Draft/LastAppliedRevision，事务后原 GetRevision 核目标 Frozen Node，保历史认证；不依赖当前可编译性。 |
| Input | nodeID；NewPreviewService(tx,DraftReader,ClientReader) 注入真实依赖；同一事务读取已保存 typed Draft 和 PM04 bindings/完整 GlobalClient；Core/TargetVersion/APIAddress/RawPatch 来自同次 Document，无 target override 附属 applied reader 注入同库 TxRunner/DraftRepo.GetTx/GetRevision，仅现 nodeID 与已有 LastApplied 指针，不取 current Compile。 #2143同Tx RelayReader把两端保存核对后的[]RelayProjection加入snapshot。 |
| Output | FrozenCompilation{Draft,Bindings,Clients,Compiled}，保留同次源 Document/version、引用身份与完整 CompiledNode（Config/JSON/maps/Warnings/Validation/Trace）；CompilePreview 仅返回其中 Compiled；任何失败零完整结果 附属 AppliedExportSource 保原 RevisionID/Frozen/CreatedAt/DraftVersion/read_at；缺指针、缺修订、错 Node 返回 typed source 诊断，真实操作失败零结果/原 cause。 FrozenCompilation.Relays及CompiledNode.ServiceIdentities/RelayOutbounds；immutable Frozen/Preview同次读取产物。 #2204 Frozen.Draft保完整advertised_address和原TLS.ServerName/证书条目，Compiled仅消费服务端证书，不输出入站SNI/公开地址元数据；普通 sing-box RAW、path-only WS 或 service-name-only gRPC TLS 同样只将该一对节点绝对路径映射 native tls，WS/gRPC 保同次 native transport/path 或 service_name，原客户端 ServerName/advertised_address 写入仍保持 metadata，不读文件。 #2294 sing-box 1.14.4 普通 direct 从同次 Draft 的原 typed freedom.domain_strategy 读取空或精确四 native 值；空 native 原字节不变，显式生成原同型 local DNS transport 及 direct.domain_resolver 的明确 strategy，保原身份/route.final/其他载体；未知非空沿原字段拒绝，无静默 fallback。 #2295 同次 saved typed send_through 空保原 native 字节，具体单族 IP 原值生成该 direct 的 inet4_bind_address 或 inet6_bind_address。无另一族、接口或默认回退字段；原 DNS、身份、tag/route、保存和旧 Xray 不变，其它非空值原字段拒绝。 #2298 普通 HY2 源同已启用 Binding/原 HY2Auth，native type=hysteria2/users.name/password、原默认 UDP 60s、原 TLS 目标绝对路径对，实际 Core Protocol 映射；不另建来源/信任。 |
| Caller / actor | C02-F20;C19-F01;C10-F07;C24-F01;C20-F13 |
| Calls | C01-F02;C01-F21;C01-F18;C01-F12;C11-F04;C17-F01;C01-F24;C20-F12 |
| State / side effect | 纯读；不初始化/保存 Draft、不更新版本/时间/applied、不生成 revision ID、不写身份/绑定。carrier 仅本次返回值，无快照存储/缓存/第二份可编辑身份真相；F20/HTTP仍只返回Compiled，不暴露完整GlobalClient。C01-F23已由#1329交付固定整体的不可变持久化；C10-F08已消费返回整体生成revision ID并调用repository；#1789生产Prepare已消费本次整体；未扩完整compiler/Profile来源。 ReadAppliedExportSource 不 CompileFrozen/GetOrCreate/Diff/保存/写 revision，无 current fallback；原 CompileFrozen/CompilePreview 签名与短事务编译行为保持。缺/错源不伪操作失败，真实 SQL/解码/时间/事务失败不伪空历史。 不从UI/service_uuid/tag前缀推断可信来源；显式Relay admission在一个外层Tx冻结两端，普通三参caller语义保持。 #2204 C24-F01的明确hostname_binding模式直接消费这一次所选Frozen.Draft；applied保原不可变两值，saved一次原CompileFrozen，无新reader/fallback或存储。 |
| Result / debug | 保持现有 error op/code/cause，读取/事务/投影/构建/编译失败零完整结果；不回显凭据。不重调F10、不独立重编译/重读补全；Profile provider缺口仍由真实resolver报错。 |
| Minimal verification | 真实SQLite/repositories同tx读取；事务结束后修改源Draft/Client，返回源/身份/final JSON/maps仍为原值；缺行/编译失败零整体且无写/原cause；既有CompilePreview与HTTP定向回归。 本次必要生产 HTTP/embedded SPA、同一下载文件和固定真实客户端消费及来源反证见 docs/pm/PM15/workers/static-links.md；不扩历史完整矩阵。 普通VLESS #2081新增真实SQLite/migrations/repositories Save→close/reopen→Frozen Compile的同次id/可选level来源、独立GlobalClient入口与内部旧值保全、成功/失败均纯读，失败零完整产物；不同正常生产/Core亲验由integrating PM05完成，取 docs/pm/PM05/workers/vless-upstream-draft.md #2204 完整typed回读/Compile和两来源隔离最低证明见 docs/pm/PM12/workers/hostname-binding.md。 #2294 固定候选正常中文 Save/同库新进程重开、实际 Compile 原 native HTTP token与原未设置字节对照、固定官方实际域名结果；[独立验证JSON](https://github.com/wcyws/xui/releases/download/controller-2273-dual-core.14/direct-dns-verification.json)。 #2295 固定 .15 正常中文同 Node Save/重开、另 Node 独立，实际 Compile 原未设 bytes 对照、固定官方真实 socket，[独立验证JSON](https://github.com/wcyws/xui/releases/download/controller-2273-dual-core.15/direct-source-verification.json)。 #2296 正常 WS+TLS Save/同 DB-key 重开、实际同源 Compile/所选 Binding 和 fixed consumer，[独立验证JSON](https://github.com/wcyws/xui/releases/download/controller-2273-dual-core.16/ws-tls-verification.json)。 #2297 正常 gRPC+TLS Save/同 DB-key 重开、同源 Compile/所选 Binding 和实际固定客户端，[独立验证JSON](https://github.com/wcyws/xui/releases/download/controller-2273-dual-core.17/grpc-tls-verification.json)。 #2298 正常中文 Save/同库重开及固定官件实际消费，[独立验证JSON](https://github.com/wcyws/xui/releases/download/controller-2273-dual-core.18/hy2-verification.json)。 |
| Implementation paths | internal/controller/drafts/preview.go; internal/controller/drafts/frozen_compilation.go; internal/controller/store/drafts/get.go ; internal/controller/drafts/read_export_source.go; internal/controller/drafts/read_export_source_test.go;internal/controller/drafts/vless_upstream_integration_test.go;docs/pm/PM05/workers/vless-upstream-draft.md |
| Worker task | docs/pm/PM15/workers/static-links.md;docs/pm/PM12/workers/hostname-binding.md |


## C10-F07 — `DiffAgainstApplied(ctx context.Context, nodeID string) (DraftDiff,error)`

| Field | Current contract |
|---|---|
| Owner | PM17 / Drafts, Revisions & Configuration Workspace |
| Kind / points | service / 3 |
| Responsibility | 历史applied→当前中心保存的业务对象/字段和final JSON结构化add/remove/replace；稳定ID对齐身份/配置，保数组顺序，不按DraftVersion跳过身份变化。 |
| Input | 一次CompileFrozen的完整当前源及同次LastAppliedRevision；GetRevision读取该ID原immutable Frozen，不拼接重读 |
| Output | DraftDiff{node_id,status,current,applied,changed,business_changes,json_changes}；compared或no_applied_revision；完整DTO/presence/数值/顺序见PM17 task |
| Caller / actor | C02-F21;C08-F09;C19-F07;C00-F04 |
| Calls | C01-F24;C10-F06 |
| State / side effect | 纯读，同次当前Document/Bindings/Clients/Compiled与原历史Frozen；不重编译历史、不保存/初始化、写身份/策略/revision/Task/applied或SSH/Push。无applied为changed/applied null的不可比较状态；缺历史/错Node/真实编译失败保持失败，无新持久状态/cache/retry。 |
| Result / debug | 无applied明确no_applied_revision；provider/Compiler保真实cause；错误历史Node Conflict；JSON/投影真实错误不伪无差异。只含safe op/phase/opaque IDs。 |
| Minimal verification | 同库真实provider→domain→Controller注册HTTP→嵌入SPA；相同/身份单独变化及保存配置变化两层准确，历史/reopen保持，大数/raw三态/数组顺序及关键失败纯读，PM独立证明见task。 |


## C10-F08 — `CreateRevision(ctx context.Context, frozen FrozenCompilation) (NodeRevision, error)`

| Field | Current contract |
|---|---|
| Owner | PM17 / Drafts, Revisions & Configuration Workspace |
| Kind / points | service / 4 |
| Responsibility | 消费C10-F06同次FrozenCompilation整体，生成revision_id并调用C01-F23保存不可变NodeRevision；NewRevisionService注入单一RevisionWriter。 |
| Input | 一次CompileFrozen返回的FrozenCompilation整体：Draft/version、Bindings/Clients与同次Compiled（含Validation）；不独立调用F05/F06重读拼接，不以最新Draft补全旧产物；原ctx传递writer #2143 FrozenCompilation增加typed Relays；沿原完整JSON序列化保留同次service/outbound来源。 |
| Output | provider实际返回的完整NodeRevision，含新revision_id、完整Frozen及repository生成的CreatedAt；所有失败零值，不表示节点已应用 |
| Caller / actor | C19-F01 |
| Calls | C01-F23 |
| State / side effect | 一次crypto/rand生成16字节并hex为opaque ID，一次调用C01-F23；不设置CreatedAt、不重试、不再读源或编译，不保存Draft、不推进applied、不保存策略/usage/资格。直接provider已交付；#1789生产Prepare消费该整体创建；不改变其他revision HTTP合同。 原不可变revision载体自然保存新typed字段，无新revision表/特殊renderer或重读当前link替换冻结输入。 |
| Result / debug | nil/取消ctx为Invalid并保留cause；ID生成失败不写；provider失败原error/cause，均零NodeRevision；nil服务/依赖Unavailable，无凭据或配置日志。 |
| Minimal verification | 真实CompileFrozen→服务→SQLite/reopen；冻结后改源仍保存原完整整体，同源两次服务调用不同ID可追加；生成失败不写、provider失败零值/cause与必要持久不变。 |


## C10-F09 — `ResetService.ResetDraftToRevision(ctx context.Context,nodeID,revisionID string) (Draft,error); 附属HTTP NewResetHandler/HandleResetDraftToRevision`

| Field | Current contract |
|---|---|
| Owner | PM17 / Drafts, Revisions & Configuration Workspace |
| Kind / points | service / 3 |
| Responsibility | 先F24读原历史/核归属，仅Frozen.Draft.Document四组恢复为新的中心已保存Draft。service直接F24/F02；附属HTTP只DecodeJSON→service→WriteResult，不借F24 Task/rollback路线。 |
| Input | service明确ctx/nodeID/revisionID；附属HTTP POST /api/v1/nodes/{id}/draft/restore，仅业务body revision_id。NewResetService复用原RevisionReader与F02 patcher。 |
| Output | F02/F22真实新保存Draft/version/time/原applied；HTTP200原common envelope，失败零Draft并保provider code/cause。 |
| Caller / actor | C00-F04;C02-F01;C29-F04 |
| Calls | C01-F24;C10-F02;C02-F02;C02-F03 |
| State / side effect | 只把inbounds/outbounds/core/raw_patch全组交F02一次；按当前version+1、真实保存/readback，缺Draft沿原F02初始化首次保存2。不抄历史schema/Node/version/时间/applied，不恢复身份/凭据/stable stat/Binding/A/B/资格/累计cycle水位raw或改原历史；不编译/revision/Task/SSH/Apply、不新CAS/跨域事务/fallback。后续原显式Push冻结恢复Document和当下身份/Binding创建新revision；缺入站/raw认证冲突/Profile失败沿原错误，不自动修复。 |
| Result / debug | service缺历史NotFound/404、异NodeConflict/409，无写；无revisionID Invalid/400；依赖Unavailable/保存错误不冒成功。附属HTTP沿common JSON/request_id/error/writer cause，不输出凭据配置诊断。 |
| Minimal verification | 真实Controller/SQLite/嵌入SPA两历史明确选择/确认→仅Document新保存/重开；原身份/Binding/策略账本/applied/历史保持，恢复零Task/SSH/Apply，原Compiler当前认证/真实缺入站错误及原Push新revision成功；missing/错Node/实际保存失败与网页保输入。见PM17 revision-restore任务。 |
| Paths | internal/controller/drafts/reset_to_revision.go; internal/controller/drafts/reset_to_revision_test.go; internal/controller/httpapi/drafts/reset_to_revision.go; internal/controller/httpapi/drafts/reset_to_revision_test.go |
| Worker task | docs/pm/PM17/workers/revision-restore.md |

直接边备注：`C10-F09→C01-F24/C10-F02` 是 ResetService 调用；`C10-F09→C02-F02/C02-F03` 是附属 `HandleResetDraftToRevision` 的传输调用。`C02-F01/C29-F04→C10-F09` 同样指附属 HTTP 的注册/REST consumer，domain service 不依赖 HTTP 工具。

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


## C10-F11 — `RevisionListService.ListRevisions(ctx context.Context,nodeID string) ([]NodeRevision,error)`

| Field | Current contract |
|---|---|
| Owner | PM17 / Drafts, Revisions & Configuration Workspace |
| Kind / points | service / 3 |
| Responsibility | 一次调用F25列出该Node不可变历史，供F23安全选版；不是独立产品终点。 |
| Input | 明确ctx/nodeID；NewRevisionListService注入原同DB RevisionListRepository。 |
| Output | F25真实原typed []NodeRevision/empty[]及原错误，失败零集合。 |
| Caller / actor | C02-F23;C00-F04 |
| Calls | C01-F25 |
| State / side effect | 不创建/改写历史，不读当前身份重编译，不保存/初始化Draft或Task/Push/applied；生产consumer为F23，root只组装。 |
| Result / debug | 沿F25 REVISION_REPO_LIST；依赖Unavailable，provider错误/cause保持，不输出Frozen/凭据诊断。 |
| Minimal verification | 同库F25→F11→真实HTTP/Web列表、安全元数据与empty/error；最小能力证明见PM17 revision-restore任务。 |
| Paths | internal/controller/drafts/list_revisions.go; internal/controller/drafts/list_revisions_test.go |
| Worker task | docs/pm/PM17/workers/revision-restore.md |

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
| Responsibility | 在 PM05 父包按同次显式输入复用 neutral 基础与现有 typed builders；完整冻结合同见 PM05 workers/C11-F04.md。XHTTP 完整 carrier 经原 C12-F09 交 Compiler，独立 XMUX 不合并成第二来源。 |
| Input | NodeBuildInput{Draft ir.NodeDraft; Profiles []ir.Profile; Inbounds []inbound.ResolvedInbound; Outbounds []outbound.ResolvedOutbound}；Draft 为 neutral 配置唯一来源，carrier 以 ID 对齐且只提供 typed 字段/入站 Clients 目录，实际成员由 Draft.ClientRefs 解析；身份由 caller 按入站投影 uuid/hy2_auth #2143 NodeBuildInput.Relays仅来自supplied-tx可信reader；ResolvedInbound.Services与ordinary Clients分开。 |
| Output | NodeIR{Resolved ir.NodeIR; Inbounds []inbound.InboundIR; Outbounds []outbound.OutboundIR; Warnings []ir.Warning; Validation ir.ValidationReport; NeutralFingerprint string}；任一失败返回零 NodeIR NodeIR.Relays保同次link/version/role及owned inbound/outbound/typed service来源。 |
| Caller / actor | C10-F05;C10-F06;C07-F01 |
| Calls | C11-F01;C11-F02;C11-F03;C12-F09;C12-F10;C13-F05;C13-F06;C13-F07;C13-F08;C13-F09;C13-F10;C13-F11;C11-F05 |
| State / side effect | 只变换传入值/生成产物，不直接落DB或SSH；持久化由调用方领域负责。 只对明确可信投影组装内部身份，普通GlobalClient/Binding解析和原VLESS出站认证门禁保持。 |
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


## C12-F01 — `CreateInbound(nodeID string, input CreateInput) (InboundConfig,error)`

| Field | Current contract |
|---|---|
| Owner | PM05 / Xray Domain & Protocol Model |
| Kind / points | service / 3 |
| Responsibility | 构造独立完整入站配置值，不承载身份成员或持久化。 #1990新增C08-F04配置模板caller，pure继续不承载成员/身份/持久化。 |
| Input | PM05纯值InboundConfig Source、明确ID/Tag/Port/DefaultOutboundID；完整typed字段覆盖当前Draft carrier，PM15唯一适配；仅两P0。 #2093完整RAW十叶typed可选对象/Path/多值Headers，来源仍原carrier；docs/pm/PM06/workers/raw-transport-fields.md #2204 Source与drafts.InboundConfig同形可选advertised_address scalar；不携带hostname/Profile动态关系。 |
| Output | 深复制可变typed配置，仅覆写ID/tag/port/目标outbound；空Tag取明确ID稳定值。 RAW新增对象/指针/Path/map及每键slice完整独立深副本，nil/空原义保持；含原carrier的inactive VLESS arm，不改变CreateOutbound原六类source范围或开放VLESS Copy。 #2204 完整scalar保留；原空Tag补ID行为不变，F10在caller独立副本上恢复已有原Tag含空字符串。 |
| Caller / actor | C08-F06;C21-F11;C08-F04;C20-F02;C21-F10 |
| Calls | — |
| State / side effect | 依赖ir/transport/security/advanced，不import controller。所有typed transport/security/sockopt/finalmask/xmux、Profile/Traffic引用、protocol RawMessage数字文本/UI metadata保留；不清配置或造Profile provider。实际caller C08-F06、C21-F11；#2201由真实saved readers构造完整Source并直接typed转换，C20-F04仍是计划caller。 #1990 C08-F04复用完整deep-copy，只传明确新ID/tag/port/default；source DialerProxy目标映射仅由模板caller在独立返回副本上覆盖，pure/旧Copy语义不改；其他计划caller仍不称实现。 #2204真实caller C21-F10复用完整Source/deep-copy/typed转换，只在caller副本应用明确绑定值并恢复原Tag；原Copy/F11、所有可变配置独立性保持。 |
| Result / debug | 自动生成稳定 tag；纯值操作，不持久化/不SSH；调用方经C10-F02/F03保存结果。 |
| Minimal verification | #2201 Worker/PM不同封存input的正常production保存源/明确第二Profile、Build-Cancel无saved写、完整列表Add/Save、Clients独立Binding、原Basic-XHTTP-TLS、同DB-key新进程-browser、完整14字段Compile及固定Core配置接受已通过；完整材料与限制见 docs/pm/PM12/workers/cfxhttp-preset.md。 完整值仅明确override、源副本可变值独立、RawMessage最大数/原词法及稳定tag；生产持久/Compile见 docs/pm/PM15/workers/cross-node-inbound-copy.md RAW完整nested mutable clone双向隔离、原nil/明确空值；provider及两表单保存重开完整Compile见#2093，不扩认证/协议/Copy支持。 #2093 PM不同预封input/full12字段literal、新DB-key正常生产20叶/6对象Save-新PID/profile-全Compile及真实type失败恢复、固定Core配置检查已独立通过；详见docs/pm/PM06/workers/raw-transport-fields.md#实际实现材料与-pm-独立验收。 #2204 carrier/证书slice/transport map独立和空Tagcaller保值见 docs/pm/PM12/workers/hostname-binding.md。 |
| Worker task | docs/pm/PM15/workers/cross-node-inbound-copy.md;docs/pm/PM12/workers/cfxhttp-preset.md;docs/pm/PM12/workers/hostname-binding.md |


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
| Caller / actor | — |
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
| Responsibility | 映射 clients、decryption、flow；完整 XHTTP transport carrier 与同级独立 XMUX 经原 typed VLESS 入站交 C17-F02，新 XHTTP map/pointer/range 值隔离调用方输入别名。 |
| Input | VLESS ResolvedInbound、显式 ClientRefs/投影身份；Transport.XHTTP 完整字段见 PM06 xhttp-inbound-fields，XMUX 仍是同级唯一来源 #2093完整RAW十叶typed可选对象/Path/多值Headers，来源仍原carrier；docs/pm/PM06/workers/raw-transport-fields.md #2143 ResolvedInbound.Services为typed ServiceMember，与普通Clients独立；只准VLESS+RAW+REALITY。 |
| Output | InboundIR；完整 typed XHTTP 和原独立 XMUX 透传，不从最终 JSON 反建配置 RAW新增对象/指针/Path/map及每键slice完整独立深副本，nil/空原义保持；含原carrier的inactive VLESS arm，不改变CreateOutbound原六类source范围或开放VLESS Copy。 服务ClientIR携带ServiceID/RelayLinkID/RelayVersion及专属Core stat key；普通ClientID保持独立。 |
| Caller / actor | C11-F04 |
| Calls | C12-F08 |
| State / side effect | 只变换传入值/生成产物，不直接落DB或SSH；持久化由调用方领域负责。 |
| Result / debug | VLESS Encryption 与 flow 单独处理 |
| Minimal verification | 按本函数明确行为选择最小验证；无固定单元/集成数量、覆盖率或形式 Gate。 RAW完整nested mutable clone双向隔离、原nil/明确空值；provider及两表单保存重开完整Compile见#2093，不扩认证/协议/Copy支持。 #2093 PM不同预封input/full12字段literal、新DB-key正常生产20叶/6对象Save-新PID/profile-全Compile及真实type失败恢复、固定Core配置检查已独立通过；详见docs/pm/PM06/workers/raw-transport-fields.md#实际实现材料与-pm-独立验收。 |


## C12-F10 — `BuildHysteria2InboundIR(inbound, clients)`

| Field | Current contract |
|---|---|
| Owner | PM05 / Xray Domain & Protocol Model |
| Kind / points | pure_or_adapter / 2 |
| Responsibility | 生成原 version=2/users 与 Hysteria transport；完整 typed masquerade 保值/presence 交 C17-F02，认证仍由原 PM04 GlobalClient/Binding 投影，非 transport.Auth。 |
| Input | HY2 ResolvedInbound 与 clients；原 HysteriaSettings{Version,UDPIdleTimeout} 新增可选 Masquerade 八字段 typed carrier，完整 presence 合同见 docs/pm/PM06/workers/hysteria-inbound-masquerade.md |
| Output | InboundIR；保原 version=2、PM04 HY2Auth/稳定统计身份；Hysteria arm、Masquerade、scalar pointers 与 headers map 深拷贝，不别名输入或另一构建产物 |
| Caller / actor | C11-F04 |
| Calls | C12-F08 |
| State / side effect | 只变换传入值/生成产物，不直接落DB或SSH；持久化由调用方领域负责。 |
| Result / debug | 安全必须满足 HY2 组合 |
| Minimal verification | 真实原 HTTP Save→同 SQLite DB 关闭/重开 GET→CompileFrozen/BuildNodeIR/完整 JSON/maps/Trace；八字段与 headers/pointers 隔离、原认证/timeout 保存0输出60；必要失败零产物。 |
| Paths | internal/xraymodel/inbound/hysteria2.go; internal/xraymodel/inbound/hysteria_masquerade_test.go; internal/controller/drafts/hysteria_masquerade_integration_test.go |
| Worker task | [Hysteria2 入站 typed masquerade](../pm/PM06/workers/hysteria-inbound-masquerade.md) |


## C13-F01 — `CreateOutbound(nodeID string,input CreateInput) (OutboundConfig,error)`

| Field | Current contract |
|---|---|
| Owner | PM05 / Xray Domain & Protocol Model |
| Kind / points | service / 3 |
| Responsibility | 完整单值pure构造原六及ordinary VLESS四matching来源，完整neutral/typed/inactive/opaque/advanced/id-level/download深副本；不投影builder/生成凭据。当前F07和单outbound模板F04集合caller分别负责三引用与保留集合；shared node/NodeClone普通资格由#2121复用同一ordinary matching判断。内部Relay的C20-F05对应现ownedConfigs内部阶段，直接用VLESS/Freedom builder，不调用本pure。 |
| Input | 完整Source OutboundConfig、明确ID/Tag/DependencyOutboundID/DialerProxy与optional下载目标tag覆写；旧caller未传新增覆写保持原下载值（含inactive VLESS carrier），F07跨NodeCopy及F04单outbound模板各自强制非空source三映射并在其原Tx传目标精确tag。原六source及ordinary VLESS service_uuid typed空、RAW/XHTTP/WS/gRPC matching pointer存在（{}有效）、none或TLS/Reality matching对象；普通id nil/empty、level nil/0保原presence，不加Compile认证gate。RAW与一层download完整typed来源见#2093/#2095及 docs/pm/PM15/workers/cross-node-vless-outbound-copy.md。 |
| Output | 单个完整独立OutboundConfig：neutral RawMessage/UI metadata、七typed arms、ID/Level与所有nested pointer/map/slice/raw integers/order/nil-empty presence/上游认证深副本；原四明确覆写及仅明确传入的download tag。XHTTP/range/TLS-REALITY lists-certificates/RAW headers-path/Sockopt TFO-HE-custom-XFF/FinalMask raw-QUIC-ports/XMUX均沿原clone。未传download覆写原值独立保全。 |
| Caller / actor | C08-F07;C08-F04 |
| Calls | — |
| State / side effect | pure无Controller/DB/SSH或集合状态；F07及F04单outbound模板caller各自负责ID/tag/typed dangling下载保留/三映射，明确传入download tag时仅改已存在的独立download.sockopt。ordinary matching资格不等于认证/完整Compile合法，原builder/renderer与internal/dual排除保持；shared node/Clone普通资格取#2121。默认Freedom集合旧意图没有当前独立consumer；现显式Freedom/入口ID映射及完整Document复用已表达当前结果，不注入Freedom/重排/自动route或保证implicit default。内部Relay ownedConfigs直接用builder，普通CreateOutbound不接受内部ServiceUUID；含内部出站的整份拓扑复用仍受限。调用接线取docs/pm/PM15/workers/vless-outbound-templates.md及docs/pm/PM15/workers/vless-node-reuse.md。 |
| Result / debug | 无新增模板/API事件；原domain/writer cause/request_id与安全message保留，不记录payload/认证/秘密；saved/current/local/Compile/Core运行分开，不宣称Push/applied。 |
| Minimal verification | 本题最小验证：四ordinary matching完整模板CRUD/current与三独立目标映射、原Tx/精确wire-view/旧六inactive下载及shared node gate；正常Templates四实例/source Save未追随/stale→显式Update v2→新实例/旧实例保全→Delete仅定义；原target控件独立Save、同DB-key新PID-profile实际字段回读/full12 literal/显式IDroute；directHTTP/disabled/真实UI失败分别、target UPDATE后SQLreadback失败rollback和全schema每表列行BLOB/非零A-B保全。focused Go/REST/Page/TS/normalbuild；独立封存/input/完整材料及实际状态只取docs/pm/PM15/workers/vless-outbound-templates.md，旧#1988/#1990/#1993/#1995/#1997/#2117已验原件按未变版本复用，不重跑历史矩阵。 本题实现及原PM不同预封literal/新DB-key首次正常生产已通过，30文件/source/seal未改；root继任按同版本复用原结果，完整证据和精确收口取原任务/Issue，不重造首次。 |
| Paths | internal/xraymodel/outbound;internal/xraymodel/outbound/create.go;internal/xraymodel/outbound/create_test.go;internal/xraymodel/outbound/raw_carrier_test.go;internal/xraymodel/outbound/xhttp_download.go;internal/xraymodel/outbound/xhttp_download_test.go;docs/pm/PM06/workers/xhttp-download-settings.md;docs/pm/PM15/workers/cross-node-vless-outbound-copy.md |
| Active worker task | docs/pm/PM15/workers/vless-outbound-templates.md |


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
| Caller / actor | C11-F04;C20-F02 |
| Calls | C13-F12 |
| State / side effect | 只变换传入值/生成产物，不直接落DB或SSH；持久化由调用方领域负责。 |
| Result / debug | 常用字段表单化，高级字段可 Raw |
| Minimal verification | 按本函数明确行为选择最小验证；无固定单元/集成数量、覆盖率或形式 Gate。 |


## C13-F06 — `BuildVLESSOutboundIR(outbound)`

| Field | Current contract |
|---|---|
| Owner | PM05 / Xray Domain & Protocol Model |
| Kind / points | pure_or_adapter / 2 |
| Responsibility | #2095 仅增一层VLESS carrier/clone；C13-F01只处理inactive VLESS arm，原六协议source gate不变；C13-F06保普通/内部身份和validator-first，非递归，不开放VLESS Copy或完整Relay。 构建普通VLESS上游及内部落地/中转typed出站；第一步真实C13-F12 matrix，普通复用RAW/XHTTP/WS/gRPC与None/TLS/REALITY既有组合，WS+REALITY仍拒绝；内部仅RAW+REALITY/canonical UUID。上游id独立于GlobalClient入口和ServiceUUID，不生成/转换/猜认证；不放开完整Relay。 |
| Input | #2095 VLESS聚合可选一层download_settings：显式address/port、matching XHTTP27、独立Security及可选Sockopt/FinalMask/XMUX；纯typed来源，完整合同 docs/pm/PM06/workers/xhttp-download-settings.md。 ResolvedOutbound neutral字段与typed VLESSConfig；普通上游显式ID *string/可选Level *uint32，原Address/Port/Encryption/Flow/transport/security/final-mask；内部ServiceUUID来源分开，两来源互斥；完整合同 docs/pm/PM05/workers/vless-upstream-draft.md #2093完整RAW十叶typed可选对象/Path/多值Headers，来源仍原carrier；docs/pm/PM06/workers/raw-transport-fields.md |
| Output | #2095 新download对象本身和全部mutable叶深副本，含XHTTP指针/map/range、TLS/REALITY列表/证书、Sockopt TFO JSON/HE/custom/XFF、FinalMask RawMessage/QUIC/ports及可选XMUX。 OutboundIR，原neutral/advanced与独立typed VLESS arm；普通id/显式level原值保留，内部ServiceUUID保原值；clone隔离新增指针和nested mutable值；失败zero OutboundIR。 RAW新增对象/指针/Path/map及每键slice完整独立深副本，nil/空原义保持；含原carrier的inactive VLESS arm，不改变CreateOutbound原六类source范围或开放VLESS Copy。 |
| Caller / actor | C11-F04;C20-F02 |
| Calls | C13-F12;C14-F03;C15-F02;C16-F02;C16-F05;C16-F07 |
| State / side effect | 只变换传入值/生成产物，不直接落DB或SSH；持久化由调用方领域负责。 |
| Result / debug | xray.outbound.vless_invalid；缺/双认证来源、普通空/首尾空白id、内部level及原endpoint/encryption/gate失败零产物；只outbound_id/path/stable validation_code，不回显凭据。 |
| Minimal verification | #2095 定向clone双向隔离、nil/明确空presence及普通/内部gate保持；完整production和PM独立下载证明状态只取 docs/pm/PM06/workers/xhttp-download-settings.md；定向Go及PM正常表单全authored保存/新PID-profile控件/完整Compile和TLS下载正负控已通过，旧QUIC wire兼容未修边界取任务。 普通四transport字段/id原值、level absent/null/0/max、缺/双来源及WS+REALITY零产物；内部旧数据/RAW+REALITY/UUID gate、validator-first与新增指针/TLS深副本。真实typed Save/同DB-key新Controller-browser/Compile和完整未改写官方Core上游marker/错id负控由integrating PM05独立亲验；要求及限制取 docs/pm/PM05/workers/vless-upstream-draft.md RAW完整nested mutable clone双向隔离、原nil/明确空值；provider及两表单保存重开完整Compile见#2093，不扩认证/协议/Copy支持。 #2093 PM不同预封input/full12字段literal、新DB-key正常生产20叶/6对象Save-新PID/profile-全Compile及真实type失败恢复、固定Core配置检查已独立通过；详见docs/pm/PM06/workers/raw-transport-fields.md#实际实现材料与-pm-独立验收。 |
| Paths | internal/xraymodel/outbound/vless.go;internal/xraymodel/outbound/vless_test.go;internal/xraymodel/outbound/vless_external_test.go;internal/controller/drafts/vless_upstream_integration_test.go;docs/pm/PM05/workers/vless-upstream-draft.md;internal/xraymodel/outbound/raw_carrier_test.go;internal/xraymodel/outbound/xhttp_download.go;internal/xraymodel/outbound/xhttp_download_test.go;docs/pm/PM06/workers/xhttp-download-settings.md |
| Worker task | docs/pm/PM05/workers/vless-upstream-draft.md |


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
| Responsibility | 构建WireGuard typed arm；两个runtime scalar只保值透传，网络账户producer归C13-F13。 |
| Input | 现typed WireGuardConfig；含独立NoKernelTun bool/no_kernel_tun与DomainStrategy string/domain_strategy；Interface/Workers中性值原义不变。 |
| Output | 原OutboundIR.WireGuard深副本；两个scalar沿原clone透传给C17-F03；旧zero保持。 |
| Caller / actor | C11-F04 |
| Calls | C13-F12 |
| State / side effect | pure值变换/原校验与深副本；零DB/SSH/外部API/Apply。账户生成或导入不塞入本builder；Interface/Workers不映射成NoKernelTun/DomainStrategy。 |
| Result / debug | 原安全typed错误/path/code，保reserved/MTU等原校验；不记录key/账户，不发网络。 |
| Minimal verification | 原公开pure builder/完整Compiler已消费两个scalar并保持旧zero省略；同次真实账户→原完整14字段JSON→pinned userspace WARP TCP/UDP、错误peer拒绝无direct绕过及原控件纠正恢复已由PM独立亲验。完整原件、限额与保全取 docs/pm/PM16/workers/warp-wizard.md。 |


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


## C13-F13 — `PrepareWARPParameters(ctx,input)`

| Field | Current contract |
|---|---|
| Owner | PM05 / Xray Domain & Protocol Model |
| Kind / points | service / 3 |
| Responsibility | 为WARP向导生成或读取已有账户并返回同次原件与typed WG；直接移植固定3x-ui必要注册/GET/映射，调用原C15-F05并作Std Base64适配，保GPL许可。 |
| Input | 显式Generate或Import三账户字段device_id/access_token/private_key；caller ctx。固定单一3x-ui v0a4005/a-6.30-3596请求；HTTP精确null/unknown/error合同见 docs/pm/PM16/workers/warp-wizard.md。 |
| Output | 同次WARPParameters{account,wireguard}；account为device_id/access_token/private_key/license_key/client_id原件，wireguard复用outbound.WireGuardConfig；真实addresses/第一peer/reserved，MTU1420/NoKernelTun true/DomainStrategy ForceIPv4v6；失败零结果。 |
| Caller / actor | C02-F01;C29-F06 |
| Calls | C15-F05 |
| State / side effect | 上游网络service：Generate本地配对后一次POST；Import显式三字段后一次Bearer GET。不存DB/账户、不SSH/Compile/Save/Apply、无自动重试/轮换/远端删除。账户原件敏感返回/显式本地下载，token/id不进Document；runtime私钥沿原typed明文JSON。后续原local Add/控件Save/Frozen/Compiler/显式IDroute-Push和真实出口分别实证。 |
| Result / debug | 只安全operation/category/HTTP status及common request_id；账户token/key/device/rawbody不进公开日志/错误；ctx取消不冒远端未注册。 |
| Minimal verification | 公开service/真实HTTP生产注入、same-response映射及必要不完整失败通过；PM不同原账户/input独立正常UI Generate/Import、原控件Save/同DB-key新PID-profile回读/完整14字段Compile、显式ID路由Push-applied、真实WARP TCP/UDP和A-B限制恢复、错误peer拒绝无direct绕过与原控件纠正恢复均闭合。原两场完整224MiB fit、92原件每场核读/hash ACK/精确释放取 docs/pm/PM16/workers/warp-wizard.md；无helper-call-count矩阵。 |



## C14-F01 — `CreateTransport(kind)`

| Field | Current contract |
|---|---|
| Owner | PM06 / Xray Stream, Security & Compiler |
| Kind / points | service / 3 |
| Responsibility | 生成现有 transport typed arm；XHTTP 仅默认 Mode=auto，完整可选字段不预填 Core 默认值；字段/presence 合同见 PM06 xhttp-inbound-fields。 Hysteria 构造器保原 version2/timeout60、不 seed Masquerade；本新增由原 JSON 保存 authored 值。 Auth 不生成、不必填、不关联 Client/Relay，原 factory version2/timeout60 与 Masquerade 行为不改；输出 side 由 C14-F08 控制。 RAW factory保持空RawSettings，不预填Header或官方默认；完整字段仅承载明确authored值。 |
| Input | raw/xhttp/ws/grpc/hysteria；完整 XHTTP typed surface 见 docs/pm/PM06/workers/xhttp-inbound-fields.md；Hysteria2 入站 masquerade typed 八字段见 docs/pm/PM06/workers/hysteria-inbound-masquerade.md #1920 HysteriaSettings.Auth string，精确 persisted Auth,omitempty；上游认证合同 docs/pm/PM06/workers/outbound-hysteria-auth.md。 #2093 完整 typed RawSettings：AcceptProxyProtocol、Header.Type none/http、Request.Version/Method/Path/Headers、Response.Version/Status/Reason/Headers；Path有序string list，Headers为map[string][]string，optional指针保明确false/空串/[]/{}，absent/null typed省略。 合同 docs/pm/PM06/workers/raw-transport-fields.md |
| Output | transport.Config；XHTTPSettings 保原 Mode string 与可选 string/bool/map/int32/int64/integer-range scalar；未提供/null 为 unset，显式空/false/0/{} 保留；Hysteria.Masquerade 可选对象含 string/bool/map[string]string/int32 指针，unset/null 与显式空/false/0/{} 区分 共享 Hysteria.Auth string 缺省/空为原零值，不 seed；Go 原 string/null 解码与 typed 保存行为保持。 RAW旧零值保持{}，不seed Core默认或改其他arm；本次presence/渲染边界见#2093。 |
| Caller / actor | Xray compiler |
| Calls | — |
| State / side effect | 只变换传入值/生成产物，不直接落DB或SSH；持久化由调用方领域负责。 |
| Result / debug | Core 默认解释不回写 typed Draft；独立 XMUX 不迁入 transport。 RAW finding不回显输入，原稳定Code/Path排序；不trim/default/联清或探测网络。 |
| Minimal verification | 旧 Mode-only/default 兼容；完整可选字段与整数/范围 JSON 类型、presence 往返；只验证本次明确行为。 Hysteria 原构造默认与无 Masquerade 两字段 JSON 保持；八字段 typed/presence 往返。 Auth string typed 保存/同库重开、缺省/空旧表示与原 string/null 行为，见 #1920 最小公共证明。 RAW旧{}、十叶/presence/空值、多值headers、有序path、none保非当前成员；http null-header和真实type错误及无partial，按#2093定向验证。 #2093 PM不同预封input/full12字段literal、新DB-key正常生产20叶/6对象Save-新PID/profile-全Compile及真实type失败恢复、固定Core配置检查已独立通过；详见docs/pm/PM06/workers/raw-transport-fields.md#实际实现材料与-pm-独立验收。 |
| Worker task | docs/pm/PM06/workers/outbound-hysteria-auth.md |
| Paths | internal/xraymodel/transport/transport.go; internal/xraymodel/transport/xhttp_fields.go; internal/xraymodel/transport/xhttp_range.go; internal/xraymodel/transport/hysteria_masquerade.go |


## C14-F02 — `UpdateTransport(config, patch)`

| Field | Current contract |
|---|---|
| Owner | PM06 / Xray Stream, Security & Compiler |
| Kind / points | service / 3 |
| Responsibility | 规划为修改字段；本能力仅原 typed JSON/Draft whole-group 保存，不新建 UpdateTransport、type 切换 seed/清字段或独立缓存机制。 |
| Input | Transport patch（规划接口）；Hysteria optional Masquerade 八字段/presence 服从 docs/pm/PM06/workers/hysteria-inbound-masquerade.md |
| Output | TransportConfig（规划接口）；本新增实际保存沿原完整 inbounds group PATCH，未新增 UpdateTransport 实现或另一 patch API |
| Caller / actor | Xray compiler |
| Calls | — |
| State / side effect | 规划纯变换传入值/生成产物，不直接落 DB 或 SSH；本题实际持久由原 Draft caller/repository 负责，Save 与 Compile/Apply 分开。 |
| Result / debug | 类型切换时保留独立草稿缓存可由 UI 实现 |
| Minimal verification | 无新 UpdateTransport 实现；实际保存证明由原 HTTP/Draft 同库重开与完整 Compile 集成承担，见 docs/pm/PM06/workers/hysteria-inbound-masquerade.md |


## C14-F03 — `ValidateTransport(kind, config)`

| Field | Current contract |
|---|---|
| Owner | PM06 / Xray Stream, Security & Compiler |
| Kind / points | pure_or_adapter / 2 |
| Responsibility | 保原 kind/arm/mode 与稳定 Code/Path 排序；新增完整 XHTTP 字段的官方范围形状、Host header、placement/method、GET/packet-up、padding/session charset 和 header size 真实约束，不自创 tuning 上限或修复。 Hysteria 保原 version2/timeout0或2..600，新增 lower-case 比较 type、file 非空dir、proxy http/https URL+Host、string非0status100..999；非当前分支字段保持，不探测文件/网络或修复输入。side由renderer检查。 RAW Header存在须Type精确none/http；http request/response Headers value不得nil，空列表合法；none不验证被Core忽略的request/response，不增加HTTP语法/状态/路径业务校验。 |
| Input | kind 与 transport.Config；XHTTP 精确字段/组合按 PM06 xhttp-inbound-fields 和 pinned Core 5ca6f4b 源码；Hysteria optional Masquerade 字段/side 前检查见 docs/pm/PM06/workers/hysteria-inbound-masquerade.md #2093 完整 typed RawSettings：AcceptProxyProtocol、Header.Type none/http、Request.Version/Method/Path/Headers、Response.Version/Status/Reason/Headers；Path有序string list，Headers为map[string][]string，optional指针保明确false/空串/[]/{}，absent/null typed省略。 合同 docs/pm/PM06/workers/raw-transport-fields.md |
| Output | transport.ValidationReport{Valid,Findings{Code,Path}}；不改输入，不排序/trim/重写 authored range 或补默认；新 finding 使用 transport.hysteria_masquerade_* 与 config.hysteria.masquerade.<field>，不输出输入内容 RAW旧零值保持{}，不seed Core默认或改其他arm；本次presence/渲染边界见#2093。 |
| Caller / actor | C14-F04;C14-F05;C14-F06;C14-F07;C14-F08;C13-F06;C17-F03;C21-F10 |
| Calls | — |
| State / side effect | 只变换传入值/生成产物，不直接落DB或SSH；持久化由调用方领域负责。 |
| Result / debug | XMUX 互斥仍由 C16-F07/F08 负责；不在 transport 验证中建立第二来源或自动删值。 RAW finding不回显输入，原稳定Code/Path排序；不trim/default/联清或探测网络。 |
| Minimal verification | 完整 XHTTP 合法字段与必要官方非法组合、稳定 finding；其他 transport/原 mode 兼容；整数范围端点含逆序/负数及 JSON 形状/溢出。 Hysteria 未配置/空对象/显式zero/presence 与必要 type/file/proxy/string 非法值稳定 finding，原错误排序保持。 RAW旧{}、十叶/presence/空值、多值headers、有序path、none保非当前成员；http null-header和真实type错误及无partial，按#2093定向验证。 #2093 PM不同预封input/full12字段literal、新DB-key正常生产20叶/6对象Save-新PID/profile-全Compile及真实type失败恢复、固定Core配置检查已独立通过；详见docs/pm/PM06/workers/raw-transport-fields.md#实际实现材料与-pm-独立验收。 |
| Worker task | [Hysteria2 入站 typed masquerade](../pm/PM06/workers/hysteria-inbound-masquerade.md) |
| Paths | internal/xraymodel/transport/validation.go; internal/xraymodel/transport/xhttp_validation.go; internal/xraymodel/transport/xhttp_range.go; internal/xraymodel/transport/hysteria_masquerade.go; internal/xraymodel/transport/hysteria_masquerade_test.go |


## C14-F04 — `RenderRawSettings(config)`

| Field | Current contract |
|---|---|
| Owner | PM06 / Xray Stream, Security & Compiler |
| Kind / points | pure_or_adapter / 2 |
| Responsibility | 先原C14-F03 validator，完整映射十叶；none仍保authored request/response，所有mutable值隔离，不改wire别名/默认/业务gate，不混入sockopt/XMUX/security/DownloadSettings。 |
| Input | transport.Config/KindRaw；完整 typed RawSettings：AcceptProxyProtocol、Header.Type none/http、Request.Version/Method/Path/Headers、Response.Version/Status/Reason/Headers；Path有序string list，Headers为map[string][]string，optional指针保明确false/空串/[]/{}，absent/null typed省略。 完整合同 docs/pm/PM06/workers/raw-transport-fields.md |
| Output | typed RawSettingsJSON深副本，lower-case Core键；原C17-F02/F03消费为network=tcp、streamSettings.tcpSettings，只补内容。旧空{}；明确false/空串/[]/{}保留，nil optional省略；失败zero typed产物+CodeRenderRawSettings DomainError/path/validation_code，无partial。 |
| Caller / actor | C17-F02;C17-F03 |
| Calls | C14-F03 |
| State / side effect | 只变换传入值/生成产物，不直接落DB或SSH；持久化由调用方领域负责。 |
| Result / debug | 原typed错误与稳定path/validation_code，不回显值；PROXY仅listener，request客户端生成/服务端path校验、response服务端生成/客户端读取；配置消费不冒网络效果或applied。 |
| Minimal verification | 完整十叶/有序path/每键多值headers，nil/显式空/none/http/旧{}，真实type及http null-header失败zero产物，输入/两次产物clone隔离；真实两表单Save/新PID-profile/完整Compile与pinned Core配置消费，PM独立输入/oracle，见docs/pm/PM06/workers/raw-transport-fields.md #2093 PM不同预封input/full12字段literal、新DB-key正常生产20叶/6对象Save-新PID/profile-全Compile及真实type失败恢复、固定Core配置检查已独立通过；详见docs/pm/PM06/workers/raw-transport-fields.md#实际实现材料与-pm-独立验收。 |


## C14-F05 — `RenderXHTTPSettings(config, side)`

| Field | Current contract |
|---|---|
| Owner | PM06 / Xray Stream, Security & Compiler |
| Kind / points | pure_or_adapter / 4 |
| Responsibility | 输出完整 typed xhttpSettings，按 authored presence/JSON scalar 类型保真；empty Mode→auto；合法 inbound/outbound 均保官方统一解析的字段，客户端专属值说明实际消费边界，不静默 pruning。 |
| Input | transport.Config{Kind:xhttp,XHTTP:*XHTTPSettings} 与 SideInbound/SideOutbound；完整字段/范围/presence 见 PM06 xhttp-inbound-fields |
| Output | XHTTPSettingsJSON；Core 字段名 host/path/mode/headers、padding、session/seq/uplink、sc、header 控制；未提供可选值省略，显式空/false/0/{} 保留；不含第二 XMUX、downloadSettings、extra 或 UI toggle |
| Caller / actor | C17-F02;C17-F03 |
| Calls | C14-F03 |
| State / side effect | 只变换传入值/生成产物，不直接落DB或SSH；新 map/pointer/range 产物与输入隔离；持久化由调用方领域负责。 |
| Result / debug | 先 ValidateTransport 后 side；xray.transport.xhttp_settings_invalid 保 side/path/validation_code 与零产物；入站 runtime 与仅客户端字段边界见 Reference/task。 |
| Minimal verification | 完整字段和 presence 两合法 side 输出；旧 empty/four modes 与错误零产物兼容；新 map/pointer 修改产物后输入不变，官方必要非法组合保真实失败。 |
| Worker task | [完整 XHTTP 入站字段](../pm/PM06/workers/xhttp-inbound-fields.md) |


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
| Responsibility | 先原 ValidateTransport 后 side；version2、timeout0仅输出60。入站渲染完整 typed masquerade，非当前type字段保留；出站非nil Masquerade（含{}）明确拒绝，原未配置两字段保持。入站认证仍 PM04 identity/Binding→settings.clients，入站不输出transport auth或第二口令；新增共享Auth仅SideOutbound非空原值输出，不trim/seed/生成/Client关联。 |
| Input | transport.Config/HysteriaSettings{Version uint32,UDPIdleTimeout uint32,Auth string,Masquerade *HysteriaMasqueradeSettings} 与 Side；Masquerade八字段原合同保留，新增Auth精确持久键/side/最小证明见 docs/pm/PM06/workers/outbound-hysteria-auth.md |
| Output | typed HysteriaSettingsJSON{version,udpIdleTimeout,auth?,masquerade?}；SideOutbound仅非空Auth原string输出auth，缺省/空保持旧省略；SideInbound不输出auth。原typed Masquerade八字段及scalar/map产物隔离保持。 |
| Caller / actor | C17-F02;C17-F03 |
| Calls | C14-F03 |
| State / side effect | 纯渲染/不改输入、DB或SSH；任何验证或side失败原 typed DomainError/zero output，context仅side/path/validation_code。默认404保持；file目录、proxy可达上游与TLS为明确目标前提，保存/编译不表示应用。 |
| Result / debug | 错误沿原side/path/validation_code，无Auth或身份凭据原值；入站只由PM04 Client/Binding→settings.clients/validator认证，不采用共享Auth fallback。 |
| Minimal verification | typed 八字段/null/空/false/0/headers{}及对象{} JSON 往返/clone/重复输出隔离；代表非法值/side零产物；真实 Save/同库重开/Compile与 PM 独立原网页 Push/官方 Core HTTP3/原身份隧道证明见 docs/pm/PM06/workers/hysteria-inbound-masquerade.md #1920公共outboundAuth原值/缺省/空、inbound无auth且原clients/maps保持、原timeout0→60及timeout1/Version/side/Masquerade错误；正常Save/重开/Compile及未改写官方Core认证正负证明取 docs/pm/PM06/workers/outbound-hysteria-auth.md。 |
| Paths | internal/xraymodel/transport/transport.go; internal/xraymodel/transport/validation.go; internal/xraymodel/transport/hysteria.go; internal/xraymodel/transport/hysteria_masquerade.go; internal/xraymodel/transport/hysteria_masquerade_test.go;internal/xraymodel/transport/hysteria_auth_test.go;internal/xraymodel/compiler/hysteria_auth_test.go |
| Worker task | docs/pm/PM06/workers/outbound-hysteria-auth.md |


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
| Caller / actor | C15-F03;C15-F04;C13-F06;C17-F03;C21-F10 |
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


## C15-F05 — `GenerateRealityKeyPair() (KeyPair, error)`

| Field | Current contract |
|---|---|
| Owner | PM06 / Xray Stream, Security & Compiler |
| Kind / points | service / 3 |
| Responsibility | 中心生成匹配X25519配对，经原bodyless POST供REALITY双字段编辑及Basic VLESS Encryption单decryption编辑复用；持久与应用沿原显式流程。 |
| Input | 无业务输入；中心crypto/rand取32字节，按Xray位规则处理后用标准库X25519派生匹配公钥。 |
| Output | security.KeyPair{PrivateKey string,PublicKey string}；两值为32字节Raw URL Base64/43字符无填充；失败零KeyPair并保cause。 |
| Caller / actor | C02-F01;C29-F05;C20-F01;C13-F13 |
| Calls | — |
| State / side effect | GenerateRealityKeyPair只生成值，无DB/SSH/Save/Compile/身份/ShortID。附属POST /api/v1/security/reality/keypair由C02-F01注册，Services函数由C00-F04直接绑定但构建时不生成；HTTP200 common Result数据private_key/public_key、no-store；缺generator503 UNAVAILABLE，生成失败500 INTERNAL_ERROR且无key。C29-F05的REALITY及#2174 Basic显式消费；Basic只用private_key设原decryption待提交值，不存public twin，原Submit/local→Save→Compile→Push保持；完整新合同见 docs/pm/PM06/workers/reality-keypair-form.md。 |
| Result / debug | 中心本地生成，无key日志/URL/公开证据；错误安全保cause和common request_id，不新增错误码或业务副作用。 |
| Minimal verification | 32字节/位规则/Raw URL/匹配派生、一次随机失败零结果；真实HTTP/生产函数注入、REST/表单两字段及取消失效隔离；PM正常嵌入SPA/SQLite同库重开/原显式Push/官方Core新配对连接与不匹配公钥拒绝。最小合同和结果见 docs/pm/PM06/workers/reality-keypair-form.md。 PM06已独立在ef435760亲跑新增正常embedded SPA/14migrations/SQLite真实生成两key编辑→原Save/同DB新进程新页面重开/Compile→原网页一条显式Push/官方Core对应API公钥新连接marker和不匹配公钥拒绝；生成/local/Save/Compile零隐式应用，新失败/取消/手改/NodeAPI/pending/text迟到隔离通过。精确证据和披露边界见 docs/pm/PM06/workers/reality-keypair-form.md#pm-独立验收与交付。 #2174 PM获准Cedarwave marker-allow-v2独立完整亲验与两定向组件/独立build已通过，原两curl28/旧curl52保全且不追认动态根因；Basic复用原provider的真实生成至保存/应用/native Blob消费证明取 docs/pm/PM16/workers/vless-encryption-generation.md；provider/wire/随机及上述REALITY原验收范围不变。 |


## C15-F06 — `GenerateRealityShortID()`

| Field | Current contract |
|---|---|
| Owner | PM06 / Xray Stream, Security & Compiler |
| Kind / points | service / 3 |
| Responsibility | 生成一个有效REALITY ShortID；#1896附属HTTP与当前REALITY服务端列表显式追加consumer复用既有provider。 |
| Input | 无业务输入；直接使用crypto/rand.Reader。 |
| Output | (string,error)：精确8随机字节→16字符lowercase hex；失败为空串与原cause。 |
| Caller / actor | C02-F01;C29-F05;C20-F01 |
| Calls | — |
| State / side effect | 只生成产物，不落DB/SSH/缓存/固定值或重试。C00-F04仅注入函数；C02-F01附属bodyless POST返回no-store common data.short_id。C29-F05只更新当前表单有效ShortIDs编辑；原Submit/local、Save、Compile与显式Push分别负责提交、持久、编译和应用。 |
| Result / debug | provider无日志；HTTP沿common安全Result/request_id，生成值不进入公开日志。 |
| Minimal verification | 原算法format/decode/reader/cause证明取PM06 workers/c15-f06-generate-reality-short-id-305.md；新增真实HTTP/production函数注入与表单保存重开Compile证明取 docs/pm/PM06/workers/reality-shortid-form.md#pm-独立验收与交付。 |
| Worker task | docs/pm/PM06/workers/reality-shortid-form.md |
| Paths | internal/xraymodel/security/reality_short_id.go;internal/xraymodel/security/reality_short_id_test.go;internal/controller/httpapi/security/reality_short_id.go;internal/controller/httpapi/security/reality_short_id_test.go;internal/controller/app/reality_short_id_integration_test.go |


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
| Caller / actor | C16-F03;C13-F06;C17-F03 |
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
| Minimal verification | 按本函数明确行为选择最小验证；无固定单元/集成数量、覆盖率或形式 Gate。 UI间接消费的新增证明入口：PM16 workers/inbound-sockopt-form.md（#1898，PM独立正常生产保存/同DB新进程新页面实际回读/Compile亲验通过）；provider合同及仅CompileInbounds/CompileOutbounds直接消费者不变。 UI间接出站consumer新增合同/证明入口：PM16 workers/outbound-sockopt-form.md（#1926；只补已有VLESS/Hysteria2同级完整表单、原Save/同DB-key重开实际全控件回读/Compile；PM独立正常production两已有出站全172实际控件Save/同DB-key新进程新profile回读/原Compile亲验通过，最大uint64/HE0仅输出1-4及原enum失败显式纠正；完整输入/全表断言/限制取本任务#pm-独立验收与交付）；provider及CompileInbounds/CompileOutbounds直接消费者不变。 #2103 Freedom新增间接consumer经原C13-F05/CompileOutbounds→唯一RenderSockopt，PM不同完整literal正常Save/同DB-key新PID-profile全部控件回读/七次全Compile、HE presence/default和原HTTP失败显式恢复已亲验，完整原件取 docs/pm/PM06/workers/freedom-sockopt.md#pm-独立验收与产品收口；本helper/F01-F02-F04与仅C17-F02/F03直接consumer不变，旧#1898/#1926独立证明保持。 #2105三拨号出站SOCKS/HTTP/WireGuard经原C13-F08-F09-F10/CompileOutbounds间接消费同一完整helper，最小full/zero/原错误和正常三目标控件/原Save/新Controller-profile全回读/完整12字段literal/全库保全证明取 docs/pm/PM06/workers/dialing-sockopt.md#pm-独立验收与产品收口；helper/F01-F02-F04及仅C17-F02/F03直接consumer保持，旧证明不重跑，PM已用派前不同Cypress/Sycamore/Willow完整12字段literal、新DB-key正常production独立亲验通过：三全表单Submit/Save、新PID-profile94个value控件回读、七次全Compile/HE Unset/原500零Frozen私有cause与显式恢复；19pure零写、四Save仅目标三列各+1、全46schema/22表42行3BLOB及原身份独立非零A-B/history保持；本题Go/Web/key-noop两guard失败Save/TS正常build通过，旧证明不重跑。 |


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
| Caller / actor | C16-F06;C13-F06;C17-F03 |
| Calls | — |
| State / side effect | 只变换传入值/生成产物，不直接落DB或SSH；持久化由调用方领域负责。 |
| Result / debug | 非 QUIC transport 也可按 Xray 能力允许部分 mask |
| Minimal verification | 按本函数明确行为选择最小验证；无固定单元/集成数量、覆盖率或形式 Gate。 |


## C16-F06 — `RenderFinalMask(config)`

| Field | Current contract |
|---|---|
| Owner | PM06 / Xray Stream, Security & Compiler |
| Kind / points | pure_or_adapter / 4 |
| Responsibility | 唯一 RenderFinalMask validator-first 后输出 tcp/udp masks 与完整 quicParams；固定 Xray 26.7.28 的 UDP-hop interval 相等点/原顺序范围及 ports 空/点/多范围逗号列表映射，保零/相等/合法反向、列表顺序重复与输入/结果隔离。入站、普通出站及 nested XHTTP download 共用此 renderer；不改原 validator/default/持久类型/身份或另建生成器。 |
| Input | FinalMask |
| Output | 目标 Core FinalMask JSON object；TCP/UDP 空列表及 nil QUIC 省略；完整 QUIC 原字段保持，UdpHop interval 与 ports 仅在 final wire 映射为十进制 scalar/range-list 字符串，typed Draft 端点对象不变。 |
| Caller / actor | C17-F02;C17-F03 |
| Calls | C16-F05 |
| State / side effect | 只变换传入值/生成产物，不直接落DB或SSH；持久化由调用方领域负责。 |
| Result / debug | 空数组省略 |
| Minimal verification | interval 零/相等/合法反向，ports 空/单点/多范围顺序重复与 0 点；完整其他字段、原 validator-first 错误零产物及 input/结果隔离；真实三 caller 完整 CompileNode、正常生产 Save/同 DB-key 新 Controller PID 重开/完整 Compiler 原 JSON→固定官方 Core 配置解析及 PM 预选不同输入亲验，入口 docs/pm/PM06/workers/quic-wire-compatibility.md。仅证明配置解析，QUIC 网络跳跃/Push/applied 分列；原 #1900 UI/持久/编译消费按其固定版本复用，不重跑旧 UI/TLS/网络矩阵。 |
| Paths | internal/xraymodel/advanced/finalmask_render.go; internal/xraymodel/advanced/finalmask_render_test.go; internal/xraymodel/compiler/finalmask_wire_test.go; docs/pm/PM06/workers/quic-wire-compatibility.md |


## C16-F07 — `ValidateXMUX(config)`

| Field | Current contract |
|---|---|
| Owner | PM06 / Xray Stream, Security & Compiler |
| Kind / points | pure_or_adapter / 2 |
| Responsibility | maxConcurrency/maxConnections 互斥。#1859 完整 XHTTP 复用原同级独立 XMUX 与本验证，行为不变。 |
| Input | XMUX |
| Output | ValidationReport |
| Caller / actor | C16-F08;C13-F06;C17-F03 |
| Calls | — |
| State / side effect | 只变换传入值/生成产物，不直接落DB或SSH；持久化由调用方领域负责。 |
| Result / debug | 范围字符串原样保留 |
| Minimal verification | 按本函数明确行为选择最小验证；无固定单元/集成数量、覆盖率或形式 Gate。 |


## C16-F08 — `RenderXMUX(config)`

| Field | Current contract |
|---|---|
| Owner | PM06 / Xray Stream, Security & Compiler |
| Kind / points | pure_or_adapter / 2 |
| Responsibility | 作为 XHTTP 子对象输出。#1859 由 C17-F02/F03 将原唯一 XMUX 与完整 C14-F05 输出合成，不新建 transport XMUX 来源；行为不变。 |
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
| Minimal verification | 按本函数明确行为选择最小验证；无固定单元/集成数量、覆盖率或形式 Gate。 #1930 PM独立正常production七目标原Save/同DB-key新Controller新browser28实际值及35动作回读/原Compile与非法policy显式纠正恢复通过，新增间接UI证据入口 docs/pm/PM16/workers/outbound-mux-form.md#pm-独立验收与交付；仅消费原provider，不称协议flow运行兼容或网络效果。 |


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
| Responsibility | 装配真实 compiler 片段，前置管理 API rule，patch 后核对 final identity maps；同次 neutral/final JSON 交 F10，返回 trace 给 C10-F06，错误零产物。 #2165 final canonical/raw合成后、maps/trace/JSON前集中一次目标映射，不在各renderer复制版本分支。 相邻 `CompileSingBox` 消费同次合法 NodeIR 及身份，生成固定 1.14.4 的普通 VLESS RAW（无 native transport）、WebSocket path-only（type=ws/path）或 gRPC service-name-only（type=grpc/service_name）与 direct 原生 JSON 和同源映射；普通 RAW、path-only WS 或 service-name-only gRPC TLS 仅加 enabled/certificate_path/key_path（WS/gRPC 各保原 path/service_name），不读节点文件。 #2298 普通 Hysteria2 的 native Hysteria2 用户名/密码及必要 TLS/60s 渲染复用共享 IR、稳定身份和路由；保 VLESS/Xray 原路径。 |
| Input | CompileInput{Node xraymodel.NodeIR, ClientStatIdentities []ClientStatIdentity, CoreType, TargetVersion, APIAddress, RawPatchPresent, RawPatch}；Node来自同次BuildNodeIR，其他字段由caller显式冻结；完整合同见PM06 workers/c17-f01-compile-node.md。#2165只两fixed目标26.7.28/26.9.9及准确v-tag。 sing-box 1.14.4 使用显式 loopback API、已有 enabled Binding 及该协议真实身份（VLESS UUID 或 HY2Auth）；普通 VLESS RAW、WebSocket path-only 或 gRPC service-name-only，gRPC 只允许 matching GRPC.ServiceName 及其余七字段中性；普通 RAW、path-only WS 或 service-name-only gRPC TLS matching arm 只一对目标 Node 绝对证书/私钥路径、空或 encipherment usage、其他高级与 flags 中性，ServerName 为原客户端元数据。片外字段仍拒绝。 #2294 普通 sing-box direct 只按保存的 core 判别接受 Freedom.domain_strategy 空、ipv4_only、ipv6_only、prefer_ipv4、prefer_ipv6；不映射 Xray 枚举，不改变 Xray 原 renderer。 #2295 普通 sing-box direct 按保存 Core 判别复用已有可选 SendThrough string，接受空或具体无损单 IPv4/IPv6 字面 IP；非法/接口/网段/通配/IPv4-mapped/zone 原字段拒绝，不映射旧 Xray 语义。 #2298 普通 HY2 仅匹配 version2/Hysteria v2/TLS 单证书对、原 UDP IdleTimeout 0/60、同源 HY2Auth；其余高级及非中性字段拒绝。 |
| Output | CompiledNode{NodeID, CoreType, TargetVersion, APIAddress, Config, JSON, ClientIdentities, InboundBindings, OutboundIdentities, Warnings, Validation, Trace}；本题目标支持xray 26.7.28/26.9.9，实际交付取#2165亲验（非产品永久版本限制），不伪造字段来源或运行成功 #2143 ServiceIdentities/RelayOutbounds及trace.service与final JSON同次生成，ordinary ClientIdentities不混入service。 #2294 空保原 direct；显式值唯一新增 dns.servers[{type:local,tag:local}] 与该 direct.domain_resolver{server:local,strategy:原值}，与原隐含节点系统解析来源一致；不生成旧兼容键、公服、其他 DNS 规则/回退配置。其余原生字段、身份 maps/trace/route.final 保持。 #2295 非空仅输出相应 inet4_bind_address 或 inet6_bind_address 原值，空原 native 不变；原 resolver strategy/route.final、identity maps 及未绑定族系统选址保持，不造路由策略。 |
| Caller / actor | C10-F06;C07-F01;C10-F05 |
| Calls | C17-F02;C17-F03;C17-F04;C17-F05;C17-F06;C17-F07;C17-F08;C17-F10 |
| State / side effect | 只变换传入值/生成产物，不直接落DB或SSH；持久化由调用方领域负责。 #2165 新目标拒有效quicParams.udpHop（根/download/raw）、raw proxySettings及Freedom非None addressPortStrategy；仅确实全零无效hop省略。原保存模型/旧wire保留，TLS true仍unsupported、显式pin/name不改；REALITY显式raw保留、无显式值沿所选官方行为，不补默认。 |
| Result / debug | 区分未提供 patch 与 JSON null；传 C17-F07 同次 JSON/APIAddress/CompiledInbounds；传播 trace 错误，不将 trace 当 applied maps，不伪造字段来源。 #2165 xray.compiler.target_version_unsupported的target_version/path/reason准确，错误整体零CompiledNode；不据配置检查声称字段运行生效。 |
| Minimal verification | 按本函数明确行为选择最小验证；无固定单元/集成数量、覆盖率或形式 Gate。 #2165 必要source/effective/recovery/record及strict receipt、固定计划/slot/两目标映射/完整REST-Web均独立通过；PM派前不同业务输入与正式自构建完整正常现场、144原件/双SQLite/当前限制/一次旧pair恢复/同库重开及先限资源保全已核，精确证据/原失败/arm64构建边界见 docs/pm/PM07/workers/normal-core-update.md。 #2294 固定官件真实 check、来自实际 HTTP 编译 JSON 的隔离 15 个实际普通 TCP 请求（11 成功，其余为预期失败） 与 A/AAAA、缺族/错误、连接失败/literal 读法；[独立验证JSON](https://github.com/wcyws/xui/releases/download/controller-2273-dual-core.14/direct-dns-verification.json)。 #2295 固定官件 actual Compile HTTP bytes 的 13 个实际普通 TCP 请求（11 成功，2 为预期失败）、OS default、实际 bind socket/receiver、缺源和跨族、only/prefer/literal，[独立验证JSON](https://github.com/wcyws/xui/releases/download/controller-2273-dual-core.15/direct-source-verification.json)。 #2296 真实 HTTP Compile bytes 同时含原 path 和 TLS 引用，固定官件/实际客户端 7 个实际合成请求（3 成功，4 预期拒绝），[独立验证JSON](https://github.com/wcyws/xui/releases/download/controller-2273-dual-core.16/ws-tls-verification.json)。 #2297 真实 HTTP Compile 原字节同时含 service_name 与 TLS 引用、固定官件实际 TLS/h2 7 个实际合成请求（3 成功，4 预期拒绝），[独立验证JSON](https://github.com/wcyws/xui/releases/download/controller-2273-dual-core.17/grpc-tls-verification.json)。 #2298 真实编译原字节及固定官方 UDP/QUIC 客户端，[独立验证JSON](https://github.com/wcyws/xui/releases/download/controller-2273-dual-core.18/hy2-verification.json)。 |


## C17-F02 — `CompileInbounds(inputs []inbound.InboundIR, identities []ClientStatIdentity) (CompiledInbounds, error)`

| Field | Current contract |
|---|---|
| Owner | PM06 / Xray Stream, Security & Compiler |
| Kind / points | service / 4 |
| Responsibility | 逐入站按 ClientIR.ID 精确连接显式持久统计身份，复用 typed renderer，同次生成完整 JSON/实际身份与成员映射；XHTTP 保完整 C14-F05 产物并合成同级唯一 C16-F08 XMUX，保输入和展示 label。 Hysteria 直接消费完整 C14-F08 产物，保原合法身份/Binding/maps，不截断 masquerade 或自动回写 default。 共享Auth的出站新增不改变入站PM04唯一认证；原masquerade、identity及所有其他协议保持。 RAW直接调用唯一RenderRawSettings，不手写截断/默认或迁移rawSettings别名；原身份/maps/routing/gates保持。 |
| Input | typed InboundIR 列表；ClientStatIdentity{ClientID, XrayUserStatIdentity}，由调用方从同次冻结完整 PM04 记录投影；生产 PM17 CompilePreview 在同一事务读 Document、bindings、完整凭据与统计身份，C09-F08 仅为独立无凭据视图；Compiler 不读取 DB、不从 label/UUID 生成身份。 Hysteria carrier完整八字段可选 Masquerade，不以 RawPatch 注入或第二认证来源。 共享Hysteria.Auth可typed保存，但SideInbound不消费为认证来源。 #2093完整RAW typed十叶/可选对象/有序Path/多值Headers，原身份来源不变；docs/pm/PM06/workers/raw-transport-fields.md #2143只消费BuildNodeIR已核typed service成员；不接受UI直接身份来源。 |
| Output | CompiledInbounds{JSON, ClientIdentities, ServiceIdentities, InboundBindings}；JSON 为 []map[string]any，client 映射为 ClientID/CoreEmail 且去重，binding 为 InboundID/Tag/实际 Core Protocol/ClientIDs/ServiceIDs，均按实际编译顺序；XHTTP 不再仅重组 mode+xmux。 Hysteria 保完整 C14-F08 typed 输出，认证仍原settings.clients，masquerade与source/另一产物隔离。 入站hysteriaSettings不输出auth，原settings.clients/持久稳定身份/maps保持。 RAW直接保完整C14-F04 typed产物，network=tcp及streamSettings.tcpSettings沿旧wire；空{}兼容。 ServiceIdentity{ServiceID,LinkID,Version,CoreEmail}及InboundBinding.ServiceIDs；普通ClientIdentities仅普通Client。 |
| Caller / actor | C17-F01 |
| Calls | C14-F04;C14-F05;C14-F06;C14-F07;C14-F08;C15-F03;C15-F04;C15-F08;C16-F03;C16-F06;C16-F08 |
| State / side effect | 只变换传入值/生成产物，不直接落 DB 或 SSH；产物不证明节点 applied，持久化由调用方领域负责。 渲染服务UUID与stat来自同一typed成员，service/ordinary key碰撞失败，不更改普通B映射。 |
| Result / debug | 错误包含 inbound_id；缺所需身份/tag、矛盾映射或 renderer 失败均返回零产物，不 fallback/生成/静默跳过。跨入站同 client 使用身份原值；case-fold 冲突只限制同一 VLESS 入站实际用户。 |
| Minimal verification | 真实同库 Draft 保存/重开→PM04 身份/Binding→typed inbound→完整 XHTTP+唯一 XMUX/final JSON/maps/trace；renderer 编译必要非法组合零产物、输入别名隔离；保原身份/label/协议合同。PM06 xhttp-inbound-fields 含正常 SPA/原显式 Push/官方 Core 证明边界。 Hysteria 原 HTTP Save/同库重开→完整八字段 JSON/maps/Trace及真实原 Push HTTP3/合法与错误身份新隧道，见 docs/pm/PM06/workers/hysteria-inbound-masquerade.md 新增共享Auth入站保存而不输出transport auth，settings.clients/maps仍取同次PM04身份/Binding，缺省/空与原入站行为保持。 RAW双正常表单→typed Save/同DB-key新PID-profile→Frozen/BuildNodeIR→完整12字段Compile与Core配置消费，真实错误无partial/明确恢复和完整状态保全见#2093；不冒网络或applied。 #2093 PM不同预封input/full12字段literal、新DB-key正常生产20叶/6对象Save-新PID/profile-全Compile及真实type失败恢复、固定Core配置检查已独立通过；详见docs/pm/PM06/workers/raw-transport-fields.md#实际实现材料与-pm-独立验收。 |
| Worker task | docs/pm/PM06/workers/outbound-hysteria-auth.md |
| Paths | internal/xraymodel/compiler/inbounds.go; internal/xraymodel/compiler/xhttp_fields_test.go; internal/controller/app/draft_xhttp_integration_test.go; internal/xraymodel/compiler/hysteria_masquerade_test.go; internal/controller/drafts/hysteria_masquerade_integration_test.go;internal/xraymodel/compiler/hysteria_auth_test.go;internal/controller/drafts/hysteria_auth_integration_test.go |


## C17-F03 — `CompileOutbounds(ir)`

| Field | Current contract |
|---|---|
| Owner | PM06 / Xray Stream, Security & Compiler |
| Kind / points | service / 4 |
| Responsibility | #2147 在唯一WG renderer映射两个runtime scalar，不含注册/GET/第二JSON生成器； #2095 原聚合消费/私有helper，只普通VLESS+父matching XHTTP且父非stream-one，下载显式endpoint/仅matching XHTTP；独立GET/父session复用/池与penetrate全对象覆盖按固定Core，保存wire不merge继承。下层mode原validator、仅实际TLS ALPN[h3]+brutal拒绝，不扩通用禁令；原边保持，#2095补充授权同步两caller共十条真实validator边；无递归或第二业务outbound。 逐出站编译；#2105 Freedom/SOCKS/HTTP/WireGuard沿同一C16-F03消费所有原同级Sockopt，仅streamSettings.sockopt、不合成network/security/finalmask，不复制默认/validator；Blackhole不拨号无consumer；共享 XHTTP renderer 的完整产物与唯一 C16-F08 XMUX 合成，保其他协议/身份/maps/RawPatch；普通VLESS复用原四transport/security/advanced renderer并取显式id/level；内部保RAW+REALITY/UUID builder限制，缺/双来源或内部level typed失败且nil整体，无DB/认证生成/入口身份借用。 Hysteria入站Masquerade（含{}）在出站仍明确拒绝；直接C14-F08(SideOutbound)新输出Auth，仅现完整typed传递、不新增映射/side-filter/第二生成来源。 RAW直接调用唯一RenderRawSettings，不手写截断/默认或迁移rawSettings别名；原身份/maps/routing/gates保持。 |
| Input | #2147 同次typed WG NoKernelTun/DomainStrategy，来源C13-F13或原WG控件； #2095 原typed VLESS可选一层download_settings，下载endpoint/XHTTP27/独立none-TLS-REALITY/可选Sockopt-FinalMask-XMUX，普通账号仍仅父settings；docs/pm/PM06/workers/xhttp-download-settings.md。 OutboundIR列表；完整typed Hysteria2 endpoint/transport/Auth/TLS/FinalMask沿原carrier传递，共享非nil Masquerade仍仅供入站；新增上游Auth合同 docs/pm/PM06/workers/outbound-hysteria-auth.md；普通VLESS同次typed ID/可选uint32 Level与内部ServiceUUID互斥来源，合同 docs/pm/PM05/workers/vless-upstream-draft.md #2093完整RAW typed十叶/可选对象/有序Path/多值Headers，原身份来源不变；docs/pm/PM06/workers/raw-transport-fields.md #2105同次typed原同级SOCKS/HTTP/WireGuard Sockopt由C13-F08-F09-F10保全，含旧保存/zero/HE present或absent；docs/pm/PM06/workers/dialing-sockopt.md。Freedom C13-F05原consumer及旧#2103证明保持。 |
| Output | #2147 原renderWireGuardSettings仅true输出noKernelTun:true、非空输出domainStrategy，旧false/空保持省略；Interface/Workers不输出； #2095 唯一合成streamSettings.xhttpSettings.downloadSettings：显式address/port/network=splithttp/security/matching安全settings/XHTTP27；optional sockopt/finalmask及下载自己的xhttpSettings.xmux沿原叶renderer，absent省略，整体失败nil/no artifact。 []JSON；共享XHTTP完整settings+xmux保持，普通VLESS flat address/port/id/encryption、非空flow与显式level含0保持，absent/null level省略；内部settings.id仍仅ServiceUUID且无level。丰富出站表单沿PM16 current，独立DownloadSettings取#2095；完整Relay入口不由此声明。Hysteria2原settings version/address/port，streamSettings.hysteriaSettings仅SideOutbound非空Auth原值输出auth，缺省/空保旧两字段；非nil Masquerade保原错误及nil整体产物。 RAW直接保完整C14-F04 typed产物，network=tcp及streamSettings.tcpSettings沿旧wire；空{}兼容。 #2105 Freedom/SOCKS/HTTP/WireGuard每项streamSettings仅sockopt，唯一现RenderSockopt完整20wire/HE absent-null或present-zero仅输出1-4，custom六string和有序XFF原样；原settings/final_rules/mux/tag/sendThrough/identity与VLESS/HY2原stream保持。Blackhole不拨号无Sockopt stream；WG Interface/Workers中性仅存与sockopt.interface分开，HTTP仍TCP，typed/wire完整不推每项UDP/平台效果。 |
| Caller / actor | C17-F01 |
| Calls | C14-F04;C14-F05;C14-F06;C14-F07;C14-F08;C15-F03;C15-F04;C15-F08;C16-F03;C16-F06;C16-F08;C16-F09;C14-F03;C15-F02;C16-F02;C16-F05;C16-F07 |
| State / side effect | #2147 原Save/Frozen/BuildNodeIR链透传runtime scalar，正常向导true/ForceIPv4v6；实际Core消费/应用/出口分别实证； 只变换传入值/生成产物，不直接落DB或SSH；持久化由调用方领域负责。 Freedom及#2105三拨号出站消费不回写已保存Sockopt/HE默认，不新增Save校验或另一配置源；纯输出不证明平台socket/HE竞速/网络/Node应用。 |
| Result / debug | #2147 完整编译失败保原typed cause和安全字段，纯输出不冒握手/出口； 原typed编译错误保outbound_id/validation_code及明确download_settings子路径；聚合或叶失败整体nil，即使前面已有成功对象。不回显账号；下载未配置不变。 保证唯一 tag Freedom及#2105 SOCKS/HTTP/WireGuard invalid同级Sockopt保原helper code/path/validation_code/cause与compiler outbound_id，前一项成功后也整体nil/no artifact；不新增业务错误码。 |
| Minimal verification | #2147 原完整14字段Compiler JSON、两scalar/旧zero、同次真实账户及pinned userspace WARP TCP/UDP、错误peer拒绝无direct绕过/原控件纠正恢复已由PM不同账户独立亲验；完整运行与保全取 docs/pm/PM16/workers/warp-wizard.md； #2095 聚合/叶错误明确下载路径/先成功后失败整体nil、presence/不alias；正常原Save/同DB-key新PID-browser/完整12字段oracle、真实下载marker-只阻断下载新session失败-恢复及全库保全由PM独立验收，PM新input/freshDB-key完整亲验已通过，旧 #2095 QUIC 对象 wire 的真实拒绝保留在 docs/pm/PM06/workers/xhttp-download-settings.md；共享 interval/ports scalar wire 的三 caller 与生产 Save/同库重开/完整 Compile 原 JSON/固定 Core 解析、PM 独立不同输入验收只取 docs/pm/PM06/workers/quic-wire-compatibility.md，解析不代表 QUIC 网络或 Node applied。 共享 typed XHTTP 完整字段/presence+唯一 XMUX 与必要失败零产物；原内部VLESS RAW+REALITY/UUID限制与其他协议保持；普通id原值/level absent-0-max/缺双来源与内部level零整体产物，以及原四transport编译输出。 Hysteria共享类型未配置兼容、配置非nil Masquerade的side finding/保cause/先成功后失败仍nil整体产物。 上游Auth/endpoint/timeout真实typed Save/同库重开/Compile、入站auth不输出及身份保持；新增四控件生产链和完整未改写Compiled.JSON官方Core marker/错Auth负控由integrating PM06亲验，要求/限制取 docs/pm/PM06/workers/outbound-hysteria-auth.md。 普通VLESS正常JSON Save/同DB-key新Controller-browser/Compile→完整未改写Compiled.JSON官方Core上游marker/错id负控由integrating PM05亲验，取 docs/pm/PM05/workers/vless-upstream-draft.md RAW双正常表单→typed Save/同DB-key新PID-profile→Frozen/BuildNodeIR→完整12字段Compile与Core配置消费，真实错误无partial/明确恢复和完整状态保全见#2093；不冒网络或applied。 #2093 PM不同预封input/full12字段literal、新DB-key正常生产20叶/6对象Save-新PID/profile-全Compile及真实type失败恢复、固定Core配置检查已独立通过；详见docs/pm/PM06/workers/raw-transport-fields.md#实际实现材料与-pm-独立验收。 #2103 full/zero Freedom映射/HE默认仅输出、原helper错误cause与outbound_id含先成功后失败整体nil、输入结果隔离/其他协议保持的Go通过；PM以派前不同Juniper/Hazel完整12字段literal亲跑正常freshDB-key全部20控件Submit/Save/同库新PID-profile回读/七次全Compile全等，精确大uint64/HE Unset/原HTTP失败及同表单显式恢复通过，四Save仅目标三列+1/全46schema-22表42行3BLOB保全。完整原件与限制取 docs/pm/PM06/workers/freedom-sockopt.md#pm-独立验收与产品收口。 #2105最小三协议full/zero/原helper错误含先成功后失败整体nil、输入输出独立及Blackhole/原消费者保持；PM派前独立三目标完整12字段literal、freshDB-key正常embedded SPA全部20/HE4/custom6/XFF原控件Submit/unsaved旧Compile/Save/同库新PID-profile全实际回读/全字段Compile，HE Unset/真实HTTP500无data及原CompileFrozen私有cause/零Frozen纯读/同表单合法恢复、whole Document/全schema表行BLOB及非零独立A-B历史保全，实际结果与限制取 docs/pm/PM06/workers/dialing-sockopt.md#pm-独立验收与产品收口；PM已用派前不同Cypress/Sycamore/Willow完整12字段literal、新DB-key正常production独立亲验通过：三全表单Submit/Save、新PID-profile94个value控件回读、七次全Compile/HE Unset/原500零Frozen私有cause与显式恢复；19pure零写、四Save仅目标三列各+1、全46schema/22表42行3BLOB及原身份独立非零A-B/history保持；本题Go/Web/key-noop两guard失败Save/TS正常build通过，旧证明不重跑。 |
| Worker task | docs/pm/PM06/workers/dialing-sockopt.md |
| Paths | internal/xraymodel/compiler/outbounds.go; internal/xraymodel/compiler/xhttp_fields_test.go; internal/xraymodel/outbound/vless.go; internal/xraymodel/compiler/hysteria_masquerade_test.go;internal/xraymodel/compiler/hysteria_auth_test.go;internal/controller/drafts/hysteria_auth_integration_test.go;internal/xraymodel/compiler/outbounds_test.go;internal/controller/drafts/vless_upstream_integration_test.go;docs/pm/PM05/workers/vless-upstream-draft.md;internal/xraymodel/compiler/xhttp_download.go;internal/xraymodel/compiler/xhttp_download_test.go;internal/controller/drafts/xhttp_download_integration_test.go;docs/pm/PM06/workers/xhttp-download-settings.md;docs/pm/PM06/workers/freedom-sockopt.md;internal/xraymodel/compiler/freedom_sockopt_test.go;docs/pm/PM06/workers/dialing-sockopt.md;internal/xraymodel/compiler/dialing_sockopt_test.go |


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
| Responsibility | 为新编译产物开启用户两方向计量与online身份跟踪、四方向系统计量。 |
| Input | 只读 ir.NodeIR；当前P0无可配置level，固定生成level0。 |
| Output | 独立policy/stats JSON树：level0 statsUserUplink/Downlink/Online=true，四system inbound/outbound方向flag=true，stats={}。 |
| Caller / actor | C17-F01 |
| Calls | — |
| State / side effect | 纯映射，不改输入/DB/SSH或已有不可变revision/Bundle；新online能力只在用户新Compile并显式Push后进入Node。在线capability独立于旧流量/Apply source gate。 |
| Result / debug | 无IO或错误；新产物不以online flag宣称在线人数、连接数或已应用。 |
| Minimal verification | 精确policy树/原输入不变及最终level冲突；固定官方Core真实协议→CLI/raw/HTTP/Dashboard证明见 docs/pm/PM09/workers/node-online-observation.md。 |
| Worker task | C17-F05;docs/pm/PM09/workers/node-online-observation.md |
| Paths | internal/xraymodel/compiler/policy_stats.go;internal/xraymodel/compiler/policy_stats_test.go |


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
| Responsibility | 唯一RFC7396合并后校验必需管理API、统计与受管理身份关系；实际managed level必须保持online能力。 |
| Input | RawPatchConfig{Relays []xraymodel.RelayProjection, JSON any, APIAddress string, Inbounds CompiledInbounds}：同次已装配JSON、显式Core endpoint与C17-F02原产物；RFC7396 patch为JSON可序列化值，nil为JSON null。 |
| Output | 独立UseNumber JSON object；不输出final maps；缺省patch由caller明确表示并跳过调用。 |
| Caller / actor | C17-F01 |
| Calls | C11-F07 |
| State / side effect | 只变换传入值/生成产物；final level0及最终实际managed user各level（absent=0，uint32语义）uplink/downlink/online=true。false/null/移除/实际level未启用返回原字段错误，不强写patch；合法advanced字段保持。旧revision/Bundle不重写、不自动Push，不修改旧流量/Apply source gate。 #2143保护完整owned对象/auth/REALITY及选中源入口有效first-match路由。条件domain/ip/port等规则不能冒全部入口覆盖；准确path错误返回零产物。非Relay原raw patch语义保持。 |
| Result / debug | 唯一ir.MergeRawPatch后保xui-api端点/首条路由/两服务、system四flag与实际user level三flag、原tag/protocol/member/credential→稳定email关系；原DomainError path/cause与nil失败、输入不变保持。 |
| Minimal verification | 原API/身份/advanced边界及最终level online缺失/false/null/删除冲突、启用成功；最小真实官方Core与独立亲验见 docs/pm/PM09/workers/node-online-observation.md。 |
| Worker task | C17-F07;docs/pm/PM09/workers/node-online-observation.md |
| Paths | internal/xraymodel/compiler/apply_raw_patch.go;internal/xraymodel/compiler/apply_raw_patch_test.go;internal/xraymodel/compiler/apply_raw_patch_integration_test.go |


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
| Input | revisionID string、CompiledNode、policy json.RawMessage；PM07从同一NodeRevision.RevisionID/Frozen.Compiled投影，compiler不import controller/drafts #2143同CompiledNode派生strict九字段full policy，service与源Relay outbound来源显式成对；原Bundle-v2封套及严格旧四/七字段格式保持。 |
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
| Responsibility | 提供明确固定支持集合给正常Xray版本面板；保旧目标，不用live latest推兼容。 |
| Input | context；按可选内核从固定目录读取。默认 Xray，支持 Xray 与 sing-box 分开读取。Xray 含 26.7.28、26.9.9 和 26.11.9。 |
| Output | {versions:[{version,tag,source_commit,prerelease,release_id}],read_at}，返回标准版本、官方发布及实际用途。Xray 可另读真实 Bootstrap 可用性。实测范围取 [#2275](../pm/PM07/workers/xray-26-11-9.md#固定包与独立验收)。 |
| Caller / actor | C02-F01;C29-F04 |
| Calls | — |
| State / side effect | #2293 所选Node现存文件核验另走C02-F01附属Service.Installed；本函数仍只读固定支持元数据，不以支持目录推已装。 纯读fixed metadata，无缓存/DB/SSH；不受官方观察请求失败影响，不提供任意版本。 |
| Result / debug | 支持集合与本次官方发布观察分列；官方prerelease标签不证明任意版本可用。 |
| Minimal verification | 按本函数明确行为选择最小验证；无固定单元/集成数量、覆盖率或形式 Gate。 #2165 必要source/effective/recovery/record及strict receipt、固定计划/slot/两目标映射/完整REST-Web均独立通过；PM派前不同业务输入与正式自构建完整正常现场、144原件/双SQLite/当前限制/一次旧pair恢复/同库重开及先限资源保全已核，精确证据/原失败/arm64构建边界见 docs/pm/PM07/workers/normal-core-update.md。 |


## C18-F02 — `FetchOfficialVersionList()`

| Field | Current contract |
|---|---|
| Owner | PM07 / Controller Deployment & Push Planning |
| Kind / points | service / 3 |
| Responsibility | 正常面板手动观察本次官方release列表；直接适配固定3x-ui GetXrayVersions JSON/request循环并保GPL来源。 |
| Input | context、内核与 caller-owned HTTP client。按固定内核仓库 XTLS/Xray-core 或 SagerNet/sing-box 读取默认一页。 |
| Output | {repository,versions:[{tag,prerelease,published_at,supported}],read_at}。supported 与本内核的固定目录相交。 |
| Caller / actor | C02-F01;C29-F04 |
| Calls | — |
| State / side effect | 本次direct HTTP/JSON，无分页/history/cache/失败fallback/DB/SSH；错误保cause及safe公开UNAVAILABLE。 |
| Result / debug | 观察失败不产生支持/执行结论；不照搬numeric minimum、缓存或Stop-before-download。 |
| Minimal verification | 按本函数明确行为选择最小验证；无固定单元/集成数量、覆盖率或形式 Gate。 #2165 必要source/effective/recovery/record及strict receipt、固定计划/slot/两目标映射/完整REST-Web均独立通过；PM派前不同业务输入与正式自构建完整正常现场、144原件/双SQLite/当前限制/一次旧pair恢复/同库重开及先限资源保全已核，精确证据/原失败/arm64构建边界见 docs/pm/PM07/workers/normal-core-update.md。 |


## C18-F03 — `CreateCoreInstallPlan(nodeID, core, version)`

| Field | Current contract |
|---|---|
| Owner | PM07 / Controller Deployment & Push Planning |
| Kind / points | service / 3 |
| Responsibility | 冻结本次安装信任输入给C18-F04；实际native架构/已装复用由Node验证，不在中心猜运行。 |
| Input | 准确 nodeID、所选内核及固定目录中的 bare 或 v-tag。冻结官方 release ID、源码提交与两 native 架构归档、二进制摘要。 #2308 sing-box 1.14.6 仅登记两种 native 官件的安装及文件核验资格。 |
| Output | 受理前冻结的private CoreInstallPlan；未执行arch/path/hash/installed均不伪造，目标规范为bare。 |
| Caller / actor | C18-F04 |
| Calls | — |
| State / side effect | 无持久安装库/SSH/Apply，不读latest/任意URL，不改变Draft/Core运行绑定；sing-box private plan 含明确 core_type 与两 native asset；原 Xray plan wire/ID 保持。 |
| Result / debug | unsupported exact target INVALID_ARGUMENT；private plan不进入公开Task/log。 |
| Minimal verification | 按本函数明确行为选择最小验证；无固定单元/集成数量、覆盖率或形式 Gate。 #2165 必要source/effective/recovery/record及strict receipt、固定计划/slot/两目标映射/完整REST-Web均独立通过；PM派前不同业务输入与正式自构建完整正常现场、144原件/双SQLite/当前限制/一次旧pair恢复/同库重开及先限资源保全已核，精确证据/原失败/arm64构建边界见 docs/pm/PM07/workers/normal-core-update.md。 |


## C18-F04 — `InstallVersion(nodeID, core, version)`

| Field | Current contract |
|---|---|
| Owner | PM07 / Controller Deployment & Push Planning |
| Kind / points | service / 3 |
| Responsibility | 一次Dispatcher→shared SSH/private stdin→xnode core install --json→UDS→原InstallCore，消费真实receipt/阶段，保存安全结果及Feedback。 |
| Input | 真实已保存 Node、所选内核及固定目录中的准确版本。使用同 DB Task、Feedback、Dispatcher 与认证 SSH，受理前冻结 C18-F03 的计划。 |
| Output | 原queued Task及持久安装领域结果node_id/core_type/version/release_id/source_commit/plan_id/phase/outcome/architecture/archive_sha256/binary_path/binary_sha256/actual_version/installed/ssh_exit_code/error_code；未观察null，Task九字段/存储状态保持。 |
| Caller / actor | C02-F34 |
| Calls | C05-F04;C18-F03 |
| State / side effect | root/Debian12或13/native amd64或arm64由Node自下载fixed archive并先SHA再exec/实际version/独占发布；同值可信复用、异值拒绝。phase probe/download/verify_archive/install/complete，outcome queued/installed/reused/failed/partial/unknown；安装不Stop/Bind/Save/Apply/revision/policy/counter/applied。无新schema/store/队列/自动retry；旧command不支持真实失败，已知安装后反馈/持久失败保实际安装与cause。 #2308/#2309 1.14.6 由原 CLI 和正在运行的 Agent 核对同一计划，执行只增加受管文件。管理员按实际前态另行明确更新 .16 或 .7 管理组件。 |
| Result / debug | node.core.install安全system/原stdout-stderr stream sequence；准确类型/分支映射code取唯一合同。receipt 缺失或 Node/内核/版本/摘要/路径失配不成功，transport 未知 exit=null，零隐式重放。 |
| Minimal verification | 按本函数明确行为选择最小验证；无固定单元/集成数量、覆盖率或形式 Gate。 #2165 必要source/effective/recovery/record及strict receipt、固定计划/slot/两目标映射/完整REST-Web均独立通过；PM派前不同业务输入与正式自构建完整正常现场、144原件/双SQLite/当前限制/一次旧pair恢复/同库重开及先限资源保全已核，精确证据/原失败/arm64构建边界见 docs/pm/PM07/workers/normal-core-update.md。 |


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


## C19-F01 — `PrepareDeployment(ctx, nodeID)  / PrepareFrozenDeployment(ctx, FrozenCompilation)`

| Field | Current contract |
|---|---|
| Owner | PM07 / Controller Deployment & Push Planning |
| Kind / points | service / 3 |
| Responsibility | 一次CompileFrozen→CreateRevision→同库GetNodeQuota/真实B资格→BuildMatchedPolicyBundle；保留既有四字段BuildCollectionBundle兼容。 |
| Input | 已保存Node Draft/身份；注入同DB FrozenCompiler/RevisionCreator/NodeQuotaReader与真实ClientEligibilityReader，无默认Profile或override。既有collection/matched builder仍消费caller已持久revision。 #2143可消费已在外层Tx冻结的完整FrozenCompilation，不重新读取当前Draft/link。 |
| Output | 私有DeploymentPlan{Manifest,APIAddress,wire}：本次revision/node/Core/version、final Core JSON和匹配七字段策略的原Bundle v2；失败零plan，不表示applied。 |
| Caller / actor | C19-F04;C20-F13 |
| Calls | C10-F06;C10-F08;C23-F01;C23-F09;C17-F09 |
| State / side effect | 冻结读取只发生一次，revision整体只持久一次；匹配Bundle在排队前固定，执行时不重读Draft/身份/策略或重编译。builder仍薄组装，不建第二策略真相，不推进applied。 复用原CompileFrozen/immutable revision/full policy/Bundle计划；保存来源与实际执行分开，无新生成器。 #2299 普通 sing-box HY2 的独立同次已持久revision可经现 matched builder/Bundle到 Node 候选，PrepareFrozenDeployment 正式入口仍在创建revision/Task前 unavailable/503；不新增中心旁路或实际应用。 |
| Result / debug | 原 provider cause 和阶段保留。已编译 sing-box 在创建修订前返回 unavailable，并标识部署前置缺项。缺配置/Profile/A/B 或组装失败不上传或执行，不回显完整配置或身份。 |
| Minimal verification | #1789真实同库HTTP保存→一次freeze/revision/七字段Bundle→实际生产Push；后续Draft/策略编辑不改变本次输入。#1474/#1494固定builder证据及四字段兼容继续保留。 |


## C19-F02 — `UploadDeployment(ctx, plan)`

| Field | Current contract |
|---|---|
| Owner | PM07 / Controller Deployment & Push Planning |
| Kind / points | service / 8 |
| Responsibility | 准备canonical inbox并真实SFTP上传本次Bundle。 |
| Input | 本次私有DeploymentPlan的冻结Bundle字节。 |
| Output | 本次绝对remote path、真实TransferResult与error；返回已传字节事实，不表示Node成功。 |
| Caller / actor | C19-F04 |
| Calls | C05-F04;C05-F06 |
| State / side effect | 本地私有temp使用后删除；SSH mkdir /var/lib/xui/inbox后SFTP上传到该目录的本次revision.json。不删远端上传源，不修改Draft/策略/计数/applied；上传失败不执行Apply。 |
| Result / debug | Task安全结果保存实际transferred_bytes；不公开Bundle正文。 |
| Minimal verification | #1789真实SSH认证/SFTP/磁盘文件经生产CLI/Agent消费；主场景3次SFTP对应3次实际Apply。 |


## C19-F03 — `ApplyDeployment(ctx, plan, remote)`

| Field | Current contract |
|---|---|
| Owner | PM07 / Controller Deployment & Push Planning |
| Kind / points | orchestrator / 5 |
| Responsibility | 真实SSH运行xnode deploy apply --json --bundle绝对路径并消费原生产Node整体回包。 |
| Input | 本次目标plan及canonical绝对Bundle path。 |
| Output | 安全ApplyReceipt、SSHExitCode、error；真实失败保候选partial与独立recovery，回执缺失/错配为unknown。 |
| Caller / actor | C19-F04 |
| Calls | C05-F05 |
| State / side effect | RunStream原stdout按CommandResponse解析；非零SSH exit可携有效失败data，不据exit0/单阶段/恢复判成功。成功严格配对本次node/revision/running/Core、限制身份/Complete/boot/真实绑定与六成功阶段；不改Node/Previous或建立成功缓存。 #2165 整体成功check/apply实际core_version/binary_path/binary_sha256必须配requested manifest、Enforcement.Core和同次boot；不将候选/恢复pair混合。 |
| Result / debug | 安全receipt保原apply/enforcement/recovery?/failure_phase及public error；配置/认证/内部Plan/完整policy不入Task。 |
| Minimal verification | #1789实际CLI/UDS/RunAgent/官方Core/proc/API：整体成功、真实报告写入partial/恢复与非零exit、执行后丢channel；system-manager隔离见task。 #2165 必要source/effective/recovery/record及strict receipt、固定计划/slot/两目标映射/完整REST-Web均独立通过；PM派前不同业务输入与正式自构建完整正常现场、144原件/双SQLite/当前限制/一次旧pair恢复/同库重开及先限资源保全已核，精确证据/原失败/arm64构建边界见 docs/pm/PM07/workers/normal-core-update.md。 |


## C19-F04 — `PushNodeConfig(ctx, nodeID) / HandleTask(ctx, task)  / CreatePreparedTask / ExecutePrepared / CancelUnstartedPrepared`

| Field | Current contract |
|---|---|
| Owner | PM07 / Controller Deployment & Push Planning |
| Kind / points | orchestrator / 8 |
| Responsibility | 贯通原Prepare/上传/Apply/Finalize与一次unknown后的有限同owner当前确认。 |
| Input | 中心已保存配置的nodeID；handler只消费接受前冻结的该Task私有plan。 #2143明确的不可变DeploymentPlan及原Task，含可缺RelayTaskRelation{link_id,version,role,source_task_id?}。 |
| Output | 持久queued Task，原安全PushResult附可缺typed runtime_confirmation观察；本次完整整体回包或一次可信当前确认可applied，其余failed/unknown，九字段不变。 |
| Caller / actor | C02-F22;C19-F05;C19-F08;C20-F13;C06-F03;C00-F05;C20-F10 |
| Calls | C19-F01;C19-F02;C19-F03;C19-F06;C06-F01;C01-F29;C01-F34;C05-F04;C22-F03;C06-F04;C06-F05 |
| State / side effect | 进程Dispatcher顺序执行接受前冻结的私有plan，同Node执行/finalize顺序一致；请求结束不取消。回执未知只发一次原SSH snapshot/CLI关联响应，经C22-F03取得本次当前确认；完整confirmed、Node/revision/Core type/version匹配本plan、boot/observed_at/限制投影齐备且段无错才走独立确认finalize→原C01-F26。成功持久payload后返回nil供runner succeeded；真实完整失败/partial不走确认覆盖。缺证仍failed/unknown，不重放、不扫描旧Tasks，不将polling改为applied writer。进程遗留queued/running保持unknown分类。 #2018真实upload/apply/有限observation/finalize处SetPhase+安全system日志，原结果持久后再记录applied/failed/unknown。反馈失败保cause仍尝试原必要Apply/Finalize/结果/恢复；已applied安全payload/raw100不回滚或冒Task成功。 准备Task可保存而不排入新队列；ExecutePrepared复用原Upload/Apply/Finalize/result持久化，仅真正applied后nil。取消仅未启动pending计划；重开分类node.push/relay.deploy，不自动重放。 #2165 安装Task不推进applied；原Save后显式Push本次已装fixed目标，真实缺装/检查/切换/恢复失败沿原failed/unknown，旧确认窗口不补新目标。 |
| Result / debug | Task九字段/四存储状态和opaque payload保持；原receipt与当前runtime_confirmation分开，保丢回执安全诊断，不伪造ApplyReceipt/历史阶段。原cause、finalize DB和payload写错保留，不称回滚已提交applied；配置/认证/内部Plan不入新段。 |
| Minimal verification | 本题最小真实证明与固定验收见[运行确认任务](../pm/PM09/workers/runtime-confirmation.md#执行与交付证据)：同owner/官方Core/CLI/SSH/parser/Task，当前A/B与unknown边界；system-manager隔离不证明宿主systemd或Bootstrap。 #2018 PM独立预先输入/新DB-key正常executable与embedded SPA、真实SSH/CLI/UDS/Agent/Core成败、SQL后缀/分页/读错恢复/同库重开及GET零写零SSH通过；命令与原件见 docs/pm/PM00/workers/task-feedback.md#pm独立验收。 #2165 必要source/effective/recovery/record及strict receipt、固定计划/slot/两目标映射/完整REST-Web均独立通过；PM派前不同业务输入与正式自构建完整正常现场、144原件/双SQLite/当前限制/一次旧pair恢复/同库重开及先限资源保全已核，精确证据/原失败/arm64构建边界见 docs/pm/PM07/workers/normal-core-update.md。 |
| Worker task | C19-F04;docs/pm/PM00/workers/task-feedback.md |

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


## C19-F06 — `FinalizeDeployment(ctx, plan, receipt)`

| Field | Current contract |
|---|---|
| Owner | PM07 / Controller Deployment & Push Planning |
| Kind / points | service / 3 |
| Responsibility | 分别验证本次整体回包或有限当前确认，调用原repository推进中心applied。 |
| Input | 本次private plan及两种独立证据：匹配整体成功ApplyReceipt，或本次SSH/CLI关联且完整可信的RuntimeConfirmation。 |
| Output | error；成功仅推进目标Node Draft.last_applied_revision，既有GET Draft可读。 |
| Caller / actor | C19-F04;C22-F04 |
| Calls | C01-F26 |
| State / side effect | 原FinalizeDeployment核successfulReceipt；独立finalizeRuntimeConfirmation核本次观察关联/段可用性、confirmed及Node/revision/Core type/version、非空boot/observed_at/完整安全limits。两者各自通过才调用原C01-F26，不伪造ApplyReceipt。不据旧持久行、单阶段、恢复或普通snapshot推进；真实失败/partial不覆盖。DB失败保原cause，不重放；仅更新applied标识，保最新Document/version/编辑时间与策略/账本。 #2165 成功整体回包还核check/apply真实version/path/hash同次pair；原有限当前确认只认本plan fixed target/boot/current limits，不由另一成功或恢复覆盖失败。 |
| Result / debug | 只有匹配整体成功推进标识；写库失败保真实finalize失败，不伪造applied，不自动重放Node。 |
| Minimal verification | 本题最小真实证明与固定验收见[运行确认任务](../pm/PM09/workers/runtime-confirmation.md#执行与交付证据)：同owner/官方Core/CLI/SSH/parser/Task，当前A/B与unknown边界；system-manager隔离不证明宿主systemd或Bootstrap。 #2165 必要source/effective/recovery/record及strict receipt、固定计划/slot/两目标映射/完整REST-Web均独立通过；PM派前不同业务输入与正式自构建完整正常现场、144原件/双SQLite/当前限制/一次旧pair恢复/同库重开及先限资源保全已核，精确证据/原失败/arm64构建边界见 docs/pm/PM07/workers/normal-core-update.md。 |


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


## C20-F01 — `Service.CreateRelayLink(ctx, CreateInput)`

| Field | Current contract |
|---|---|
| Owner | PM11 / Encrypted Relay & Repository |
| Kind / points | service / 3 |
| Responsibility | 创建唯一单层VLESS+RAW+REALITY Relay；同库原事务保存link私有身份及两端typed Draft。 |
| Input | CreateInput：不同source_node_id/landing_node_id、非空唯一source_inbound_ids、mode=vless_raw_reality及明确Connection七字段；两端须已有保存Draft/Core/API。 |
| Output | MutationResult{link:安全View,saved:[landing,source]}；各SavedNode含node_id/draft_version/last_applied_revision/requires_push。 |
| Caller / actor | C02-F42 |
| Calls | C20-F02;C20-F09;C20-F12;C15-F05;C15-F06;C01-F02;C01-F18;C01-F48;C10-F02;C01-F45 |
| State / side effect | 只改选中源入站DefaultOutboundID并追加本link源出站、落地入站及显式Freedom；保其它对象/路由顺序/普通Client和Binding。link原payload与两端Patch同一caller-owned Tx，任一步失败零partial；保存不Push、不改applied。 |
| Result / debug | 内部service_id/stat及协议化VLESS UUID/REALITY私钥留私有payload；不创建GlobalClient、不借普通用户UUID/B，安全View不输出认证/私钥。 |
| Minimal verification | 按本函数明确行为选择最小验证；无固定单元/集成数量、覆盖率或形式 Gate。 |


## C20-F02 — `ownedConfigs(link, payload)`

| Field | Current contract |
|---|---|
| Owner | PM11 / Encrypted Relay & Repository |
| Kind / points | pure_or_adapter / 2 |
| Responsibility | 复用现有provider生成本link的落地VLESS RAW REALITY入站、源VLESS出站和显式Freedom。 |
| Input | 已确定link及私有linkPayload：稳定owned IDs、VLESS credential、REALITY pair/short ID和Connection。 |
| Output | typed (drafts.InboundConfig, source drafts.OutboundConfig, landing drafts.OutboundConfig, error)。 |
| Caller / actor | C20-F01;C20-F07;C20-F09 |
| Calls | C12-F01;C13-F06;C13-F05 |
| State / side effect | 纯组装/既有模型校验，不独立保存、分配普通身份、改默认出口顺序或运行Core。落地入站明确DefaultOutboundID指向本link Freedom。 |
| Result / debug | 仅mode=vless_raw_reality；生成与owned对象重建核对使用同一函数。 |
| Minimal verification | 按本函数明确行为选择最小验证；无固定单元/集成数量、覆盖率或形式 Gate。 |


## C20-F03 — `CreateRelayLink private identity generation (internal stage)`

| Field | Current contract |
|---|---|
| Owner | PM11 / Encrypted Relay & Repository |
| Kind / points | service / 3 |
| Responsibility | CreateRelayLink内部生成协议化service身份和专属统计身份；无独立可调用provider。 |
| Input | 本次新link及固定vless_raw_reality模式。 |
| Output | 私有payload的service_id/stat_identity/credential{protocol:vless,vless_uuid}。 |
| Caller / actor | Service.CreateRelayLink内部生成阶段 |
| Calls | — |
| State / side effect | UUID仅在创建时生成，Update保留；由Create的同一事务持久保存，不写GlobalClient/Binding/B ledger。 |
| Result / debug | 身份可信度来自同库保存link和两端owned对象的reader核对，不来自UUID格式、UI字段或tag前缀。 |
| Minimal verification | 按本函数明确行为选择最小验证；无固定单元/集成数量、覆盖率或形式 Gate。 |


## C20-F04 — `ownedConfigs landing assembly (internal stage)`

| Field | Current contract |
|---|---|
| Owner | PM11 / Encrypted Relay & Repository |
| Kind / points | service / 3 |
| Responsibility | ownedConfigs内部落地组装阶段；不独立Patch或部署。 |
| Input | link/payload的落地Node、端口、REALITY私有配置及owned IDs。 |
| Output | 只接受本link service身份的typed落地入站及明确Freedom default。 |
| Caller / actor | ownedConfigs内部阶段 |
| Calls | — |
| State / side effect | 由ownedConfigs统一调用CreateInbound；两端保存归Create/Update的原事务。无独立ConfigureLandingInbound函数或Patch边。 |
| Result / debug | 普通Binding不能占用managed落地入站，私有credential不投影成普通Client。 |
| Minimal verification | 按本函数明确行为选择最小验证；无固定单元/集成数量、覆盖率或形式 Gate。 |


## C20-F05 — `ownedConfigs source assembly (internal stage)`

| Field | Current contract |
|---|---|
| Owner | PM11 / Encrypted Relay & Repository |
| Kind / points | service / 3 |
| Responsibility | ownedConfigs内部源出站组装阶段；复用原VLESS builder。 |
| Input | 固定落地代理地址/端口、私有service UUID、REALITY公开连接参数及owned outbound ID。 |
| Output | typed源VLESS RAW REALITY出站。 |
| Caller / actor | ownedConfigs内部阶段 |
| Calls | — |
| State / side effect | 不调用普通CreateOutbound门禁，不修改其现有service_uuid gate；只在可信Relay保存链中组装，不独立Patch或Push。 |
| Result / debug | 代理地址与SSH管理地址分别明确，不借源入站普通用户认证。 |
| Minimal verification | 按本函数明确行为选择最小验证；无固定单元/集成数量、覆盖率或形式 Gate。 |


## C20-F06 — `CreateRelayLink selected inbound routing (internal stage)`

| Field | Current contract |
|---|---|
| Owner | PM11 / Encrypted Relay & Repository |
| Kind / points | service / 3 |
| Responsibility | Create内部仅将明确选中的保存源入站DefaultOutboundID指向owned源出站。 |
| Input | 同次源Draft及唯一source_inbound_ids。 |
| Output | 与owned出站一同提交的完整新Inbounds组。 |
| Caller / actor | Service.CreateRelayLink内部阶段 |
| Calls | — |
| State / side effect | 直接typed赋值后由Create调用原PatchDraft；不独立调用SetInboundOutbound、不重排全局出口，不影响其它入站；Delete要求用户先显式改引用并Save。 |
| Result / debug | 编译时核最终first-match路由确实覆盖全部选中入口，条件规则不能冒完整覆盖。 |
| Minimal verification | 按本函数明确行为选择最小验证；无固定单元/集成数量、覆盖率或形式 Gate。 |


## C20-F07 — `Service.UpdateRelayLink(ctx, id, UpdateInput)`

| Field | Current contract |
|---|---|
| Owner | PM11 / Encrypted Relay & Repository |
| Kind / points | service / 3 |
| Responsibility | 保稳定身份及两端关联，只更新本link连接字段和实际变化的typed组。 |
| Input | relay_id及Connection七字段的非null可选patch；Node对/模式/源入站集合固定。 |
| Output | MutationResult{安全link,saved:[landing,source]}；保存摘要分别保真实Draft版本及requires_push。 |
| Caller / actor | C02-F43 |
| Calls | C01-F02;C01-F46;C20-F12;C20-F09;C20-F02;C10-F02;C01-F47 |
| State / side effect | 同Tx读两端并核owned对象；UUID/service/stat/REALITY pair/short ID及owned IDs保留。只变化组Patch/Version+1，link连接改变则共享version+1、两端均需Push；无变化patch零写。 |
| Result / debug | 保存成功不代表运行已更新；保普通对象/Client/Binding/账本及原applied。 |
| Minimal verification | 按本函数明确行为选择最小验证；无固定单元/集成数量、覆盖率或形式 Gate。 |


## C20-F08 — `Service.DeleteRelayLink(ctx, id)`

| Field | Current contract |
|---|---|
| Owner | PM11 / Encrypted Relay & Repository |
| Kind / points | service / 3 |
| Responsibility | 用户先显式解除保存源引用后，事务删除link及其准确owned对象。 |
| Input | relay_id；当前两端保存对象与原私有payload必须吻合。 |
| Output | MutationResult{被删除link的安全View,saved:[landing,source]}。 |
| Caller / actor | C02-F44 |
| Calls | C01-F02;C01-F46;C20-F12;C20-F09;C01-F18;C10-F02;C01-F49 |
| State / side effect | 存活typed ID/tag/default/dialer/download引用或managed落地Binding均阻止，返回准确path；用户在原Xray编辑/Save后才能删。只移本link源出站/落地入站/落地Freedom和link，同Tx失败零partial；不自动改直连/级联Client/Binding/历史或清账。 |
| Result / debug | 两端保存仍须显式Push；旧包中的服务关联不能绕当前link校验恢复。 |
| Minimal verification | 按本函数明确行为选择最小验证；无固定单元/集成数量、覆盖率或形式 Gate。 |


## C20-F09 — `connectionValid / decodePayload / checkOwned / checkOwnedObjects`

| Field | Current contract |
|---|---|
| Owner | PM11 / Encrypted Relay & Repository |
| Kind / points | pure_or_adapter / 2 |
| Responsibility | 本服务直接使用的连接、私有payload、精确owned对象和保存路由校验集合。 |
| Input | Connection、私有RelayLink payload及同Tx两端保存Draft；固定VLESS RAW REALITY。 |
| Output | 合法性bool、解码payload或带Node/path的原domain error。 |
| Caller / actor | C20-F01;C20-F07;C20-F08;C20-F11;C20-F12;C20-F13 |
| Calls | C20-F02 |
| State / side effect | 只读/纯校验；按稳定IDs和完整认证/REALITY/typed对象核对；不因UI标记、UUID或前缀授信，不修复/保存任何对象。 |
| Result / debug | 输入不合法或owned对象漂移返回真实Invalid/Conflict及路径，不降级明文或制造替代身份。 |
| Minimal verification | 按本函数明确行为选择最小验证；无固定单元/集成数量、覆盖率或形式 Gate。 |


## C20-F10 — `Deployer.HandleTask(ctx, Task)`

| Field | Current contract |
|---|---|
| Owner | PM11 / Encrypted Relay & Repository |
| Kind / points | pure_or_adapter / 2 |
| Responsibility | 原TaskRunner调用的relay.deploy handler：先原真实landing执行并持久applied，再由同一runner同步执行准备好的source。 |
| Input | 原registry注册的relay.deploy Task及本进程pending admission：两个不可变DeploymentPlan和source Task。 |
| Output | error；两端各自原Task/payload/实际revision、applied或失败事实。 |
| Caller / actor | C06-F03 |
| Calls | C19-F04;C06-F03 |
| State / side effect | ExecutePrepared的真实Apply/Finalize/result持久化均成功才启动source RunTask；landing失败按原CancelUnstartedPrepared标记source未执行。单Dispatcher不排子Task等待自己；source失败保landing已applied事实，unknown不重放。 |
| Result / debug | 无虚构PreviewRelayDeployOrder/UI轮询排序；缺pending拒绝，进程重开沿原中断分类而非重放。 |
| Minimal verification | 按本函数明确行为选择最小验证；无固定单元/集成数量、覆盖率或形式 Gate。 |


## C20-F11 — `Service.ListRelayLinks(ctx, RelayFilter)`

| Field | Current contract |
|---|---|
| Owner | PM11 / Encrypted Relay & Repository |
| Kind / points | service / 3 |
| Responsibility | 同库只读列出安全Relay View。 |
| Input | RelayFilter{source/landing Node可选}。 |
| Output | []View，含稳定owned IDs、Connection、version与时间；不含私有credential/key。 |
| Caller / actor | C02-F41 |
| Calls | C01-F02;C01-F48;C20-F09 |
| State / side effect | 同一短只读事务读取原仓储并严格解码；不初始化Draft、编译、保存或运行。 |
| Result / debug | 真实读取/坏payload错误保持，不用空成功替代失败。 |
| Minimal verification | 按本函数明确行为选择最小验证；无固定单元/集成数量、覆盖率或形式 Gate。 |


## C20-F12 — `Service.GetRelayLink / ends / ReadRelaysTx / VerifyPackageServices`

| Field | Current contract |
|---|---|
| Owner | PM11 / Encrypted Relay & Repository |
| Kind / points | service / 3 |
| Responsibility | 本服务真实只读provider集合：安全单link读取、同Tx两端保存读取、可信typed投影及当前完整包service成员验证。 |
| Input | Get的relay_id；ends的supplied *sql.Tx/Node对；ReadRelaysTx的同DB supplied Tx/node_id；VerifyPackageServices的目标Node及包service关联。 |
| Output | 安全View、两端Draft、[]RelayProjection或当前link/版本/角色/owned对象/认证SHA匹配结果，按实际方法分别返回。 |
| Caller / actor | C20-F01;C20-F07;C20-F08;C10-F05;C10-F06;C27-F04 |
| Calls | C01-F02;C01-F46;C01-F48;C01-F21;C01-F18;C20-F09 |
| State / side effect | ReadRelaysTx只在原caller事务核两端owned对象/auth/REALITY、当前选中源路由和落地Binding；不嵌套新事务。Validate/Compile/Frozen共享该实际reader；包Verifier核link/version/serviceID/role/owned inbound或outbound及credential SHA，删除/不兼容不能恢复。 |
| Result / debug | 此ID覆盖列明的真实方法；Deploy直接GetTx而非调用GetRelayLink，constructor注入不是业务调用边。 |
| Minimal verification | 按本函数明确行为选择最小验证；无固定单元/集成数量、覆盖率或形式 Gate。 |


## C20-F13 — `Deployer.DeployRelayLink(ctx, relayID)`

| Field | Current contract |
|---|---|
| Owner | PM11 / Encrypted Relay & Repository |
| Kind / points | orchestrator / 5 |
| Responsibility | 同库冻结所选link和两端编译结果，按原Push计划接纳显式双端部署。 |
| Input | relay_id；保存link/两端Draft/可信service投影与原shared resources。 |
| Output | []Task按[landing relay.deploy,source node.push]；对外为原九字段TaskResponse，accepted仍非applied。 |
| Caller / actor | C02-F45 |
| Calls | C01-F02;C01-F46;C20-F09;C10-F06;C19-F01;C19-F04;C06-F01 |
| State / side effect | 同一个caller-owned Tx中CompileFrozen两端；先PrepareFrozenDeployment得到不可变revision/Bundle/full policy，再由唯一Dispatcher接纳landing并保存未排队source。注册的真实HandleTask决定后续顺序；后改Draft/link不改变已接纳计划。 |
| Result / debug | 复用原TaskCreator/Runner/Dispatcher/shared SSH/Node连续owner；无GetTask轮询、第二队列、并行两端或unknown自动重放。 |
| Minimal verification | 按本函数明确行为选择最小验证；无固定单元/集成数量、覆盖率或形式 Gate。 |


## C21-F01 — `Service.CreateCloudflareProvider(ctx, CreateProviderInput)`

| Field | Current contract |
|---|---|
| Owner | PM12 / Domain, Cloudflare & Certificate Autonomy |
| Kind / points | service / 3 |
| Responsibility | 用现SecretCodec加密CF token后保存并只返回安全投影。 |
| Input | name/zone_id/token required非空string |
| Output | ProviderView{id,name,zone_id,has_token,created_at,updated_at} |
| Caller / actor | C02-F66 |
| Calls | C01-F50 |
| State / side effect | 仅中心保存；原AES-256-GCM codec，HTTP/Task/log不含token/密文；不执行CF或SSH。 |
| Result / debug | 无独立event；有限安全certificate错误/phase，保内部cause，原request_id/Task边界不变。 |
| Minimal verification | TestCertificatesNormalSaveReadAndInterruptedTask：正常HTTP保存/安全列表/真实filter/同DB-key重开/Node引用；旧仓储参数SQL按原来源适配。 正常Task/SSH与外部链范围见唯一任务，不以loopback证明ACME。 |
| Paths | internal/controller/certificates/service.go |
| Worker task | docs/pm/PM12/workers/node-certificate-autonomy.md |

## C21-F02 — `Service.CreateHostname(ctx, CreateHostnameInput)`

| Field | Current contract |
|---|---|
| Owner | PM12 / Domain, Cloudflare & Certificate Autonomy |
| Kind / points | service / 3 |
| Responsibility | 核真实Node/provider后保存typed hostname。 |
| Input | node_id/provider_id/fqdn required，明确合法hostname |
| Output | (Hostname,error) |
| Caller / actor | C02-F68 |
| Calls | C01-F07;C01-F51;C01-F52 |
| State / side effect | 原NodeRepo.Get与本域GetProvider核归属；没有address/proxied默认或DNS mutation。 |
| Result / debug | 无独立event；有限安全certificate错误/phase，保内部cause，原request_id/Task边界不变。 |
| Minimal verification | TestCertificatesNormalSaveReadAndInterruptedTask：正常HTTP保存/安全列表/真实filter/同DB-key重开/Node引用；旧仓储参数SQL按原来源适配。 正常Task/SSH与外部链范围见唯一任务，不以loopback证明ACME。 |
| Paths | internal/controller/certificates/service.go |
| Worker task | docs/pm/PM12/workers/node-certificate-autonomy.md |

## C21-F03 — `(*Service).GetDNSRecords(ctx,hostnameID) / UpsertDNSRecord(ctx,hostnameID,input) / HandleDNSTask[upsert]`

| Field | Current contract |
|---|---|
| Owner | PM12 / Domain, Cloudflare & Certificate Autonomy |
| Kind / points | service / 3 |
| Responsibility | 管理员明确新建或选exact ID创建/更新正常A/AAAA地址、TTL和代理；只读官方当前记录与zone身份，同名其它类型只读。 |
| Input | ctx、已有hostname exact ID；明确new或record_id，required type=A/AAAA、匹配IP content、整数seconds ttl、显式boolean proxied。读取仅hostname ID。 |
| Output | 实时zone/exact-name全记录安全投影与read_at；POST原HTTP202九字段queued cloudflare.dns.upsert Task。payload保请求/前态/写回/独立读回及success/failed/unknown。 |
| Caller / actor | C02-F01;C06-F03;C00-F05 |
| Calls | C01-F54;C01-F51;C06-F01;C01-F29 |
| State / side effect | 同DB GetHostname/GetProvider→SecretCodec只在私有admission持Bearer；HTTP受理冻结Node/provider/hostname/fqdn/zone/request，原Creator一次建queued Task并由唯一Dispatcher挂接。handler用进程ctx先zone/record检查和持久事实，再官方v6.10.0/maxRetries0一次New/Edit、独立Get；requested/before/mutation/observed/read_at分列。有效写回与读回配对才success/100；明确CF拒绝failed，网络/408/5xx/缺有效回包或写后读回不完整unknown，保已确认mutation和真实CF code/HTTP状态。通用Task终态不增unknown；旧queued/running只process_interrupted/unknown保事实、零重放。token不入Task/日志/HTTP；hostname无DNS镜像，无SSH/Node/证书动作、迁移/retry/rollback。 新建before=null；更新只PATCH content/ttl/proxied，执行前同ID/name/type核对；不选第一条或转换name/type。TTL1 Automatic及代理TTL规范化按云端事实分列。列表用SDK分页并以现WithMiddleware保caller ctx，读取错误不冒空。 |
| Result / debug | 原Task/phase与安全cloudflare.* code；cf_error_codes/http_status保真实数值或null，无SDK raw/header输出。 |
| Minimal verification | TestCloudflareDNSProductionChain本地SDK/Task/SQLite；原Worker与PM不同封存input/新DB-key/本人binary-browser双真实CF窗各8 Task、7完整创建或exact-ID更新/代理成功及1真实HTTP400/CF81058拒绝；Cancel/reopen0POST，全七字段SDK/normal GET/同key回看一致，六own IDs已清/原frt保持/四Controller退出。原SQL直接等式失败保留，继任独立核既有success→succeeded mapper和其它八JSON字段；原件与限制取唯一任务。 |
| Paths | internal/controller/certificates/dns_types.go;internal/controller/certificates/dns_sdk.go;internal/controller/certificates/dns_tasks.go;internal/controller/httpapi/certificates/handlers.go |
| Worker task | docs/pm/PM12/workers/cloudflare-dns-records.md |

## C21-F04 — `(*Service).SetCloudflareProxy(ctx,hostnameID,recordID,input) / HandleDNSTask[proxy]`

| Field | Current contract |
|---|---|
| Owner | PM12 / Domain, Cloudflare & Certificate Autonomy |
| Kind / points | service / 3 |
| Responsibility | 明确所选A/AAAA记录的Cloudflare代理开关，独立于地址更新、证书及中心hostname保存。 |
| Input | ctx、已有hostname exact ID、明确A/AAAA exact record ID、required显式boolean proxied。 |
| Output | 原HTTP202九字段queued cloudflare.dns.proxy Task；payload含before/单项请求/实际mutation/独立observed及有限错误。 |
| Caller / actor | C02-F01;C06-F03;C00-F05 |
| Calls | C01-F54;C01-F51;C06-F01;C01-F29 |
| State / side effect | 同DB GetHostname/GetProvider→SecretCodec只在私有admission持Bearer；HTTP受理冻结Node/provider/hostname/fqdn/zone/request，原Creator一次建queued Task并由唯一Dispatcher挂接。handler用进程ctx先zone/record检查和持久事实，再官方v6.10.0/maxRetries0一次New/Edit、独立Get；requested/before/mutation/observed/read_at分列。有效写回与读回配对才success/100；明确CF拒绝failed，网络/408/5xx/缺有效回包或写后读回不完整unknown，保已确认mutation和真实CF code/HTTP状态。通用Task终态不增unknown；旧queued/running只process_interrupted/unknown保事实、零重放。token不入Task/日志/HTTP；hostname无DNS镜像，无SSH/Node/证书动作、迁移/retry/rollback。 执行前官方Get核同ID/fqdn/A或AAAA；唯一sparse PATCH只有proxied，保type/name/IP及其它字段，实际TTL规范化分列；无UpdateHostname写入。 |
| Result / debug | 原Task/phase与安全cloudflare.* code；请求/实际代理及TTL分别显示，不推传播或Xray连通。 |
| Minimal verification | TestCloudflareDNSProductionChain本地明确拒绝/丢回包或读回失败unknown、保已确认mutation、同key分类零重放；双真实CF窗各对明确第二A exact ID执行sparse proxy true→false，实际TTL规范化与请求分列、survivor/AAAA保持，独立七字段GET/同key回看及own-ID清理已完成。原件和传播/Xray未证边界取唯一任务。 |
| Paths | internal/controller/certificates/dns_sdk.go;internal/controller/certificates/dns_tasks.go;internal/controller/httpapi/certificates/handlers.go |
| Worker task | docs/pm/PM12/workers/cloudflare-dns-records.md |

## C21-F05 — `Service.CreateCertificateProfile(ctx, CreateProfileInput)`

| Field | Current contract |
|---|---|
| Owner | PM12 / Domain, Cloudflare & Certificate Autonomy |
| Kind / points | service / 3 |
| Responsibility | 从hostname/provider/Node关系核明确DNS-01策略并保存。 |
| Input | name/hostname_id/ca_directory/certificate_path/private_key_path required；account_email optional/null |
| Output | (Profile,error)，含实际NodeID |
| Caller / actor | C02-F70 |
| Calls | C01-F54;C01-F51;C01-F07;C01-F55 |
| State / side effect | 复用Node Policy.Validate验证显式CA/互异绝对路径；Save不解密token/不执行远端；不写Draft/Bundle。 |
| Result / debug | 无独立event；有限安全certificate错误/phase，保内部cause，原request_id/Task边界不变。 |
| Minimal verification | TestCertificatesNormalSaveReadAndInterruptedTask：正常HTTP保存/安全列表/真实filter/同DB-key重开/Node引用；旧仓储参数SQL按原来源适配。 正常Task/SSH与外部链范围见唯一任务，不以loopback证明ACME。 |
| Paths | internal/controller/certificates/service.go |
| Worker task | docs/pm/PM12/workers/node-certificate-autonomy.md |

## C21-F06 — `Service.HandleTask(ctx,task) 的 Issue policy 分支`

| Field | Current contract |
|---|---|
| Owner | PM12 / Domain, Cloudflare & Certificate Autonomy |
| Kind / points | service / 3 |
| Responsibility | 正常Issue Task内先经共享Run/CLI/UDS接收策略，收到才继续issue。 |
| Input | 原进程私有admission冻结的Node/profile/hostname/zone/token/CA/固定路径；原Task context |
| Output | 安全PolicyReceipt及TaskResult；原cause/已知失败或unknown |
| Caller / actor | C06-F03;C00-F05 |
| Calls | C05-F04;C01-F29;C01-F34 |
| State / side effect | 不是独立REST/UI动作或独立policy Task。物理入口与issue/renew共用HandleTask；本行只标策略分支及旧证书Task RecoverInterrupted，不虚构PushCertificatePolicy方法。旧queued/running仅分类failed/unknown，私有admission不恢复、不重放；本次safe payload通过原TaskRepo更新。 |
| Result / debug | 无独立event；有限安全certificate错误/phase，保内部cause，原request_id/Task边界不变。 |
| Minimal verification | TestCertificatesNormalSaveReadAndInterruptedTask：正常HTTP保存/安全列表/真实filter/同DB-key重开/Node引用；旧仓储参数SQL按原来源适配。 正常Task/SSH与外部链范围见唯一任务，不以loopback证明ACME。 |
| Paths | internal/controller/certificates/tasks.go |
| Worker task | docs/pm/PM12/workers/node-certificate-autonomy.md |

## C21-F07 — `Service.IssueCertificateNow(ctx,nodeID,profileID) / HandleTask issue 分支`

| Field | Current contract |
|---|---|
| Owner | PM12 / Domain, Cloudflare & Certificate Autonomy |
| Kind / points | service / 3 |
| Responsibility | 冻结本次输入，原Task/单Dispatcher执行先policy后cert.issue。 |
| Input | 精确Node/profile ID；真实profile→hostname→provider→Node和原codec |
| Output | 原queued九字段certificate.issue Task；后续payload为安全TaskResult |
| Caller / actor | C02-F46;C06-F03 |
| Calls | C01-F07;C01-F56;C01-F54;C01-F51;C06-F01;C05-F04;C01-F29 |
| State / side effect | TaskCreator在原Dispatcher.Enqueue admission内建立Task；执行经原runner到HandleTask，不把排队写成直接调用policy方法。token仅进程私有admission/SSH stdin，持久payload只含node_id/profile_id/outcome/phase/error_code?/policy/operation；回包未知不重发。 |
| Result / debug | 无独立event；有限安全certificate错误/phase，保内部cause，原request_id/Task边界不变。 |
| Minimal verification | TestCertificatesNormalSaveReadAndInterruptedTask：正常HTTP保存/安全列表/真实filter/同DB-key重开/Node引用；旧仓储参数SQL按原来源适配。 正常Task/SSH与外部链范围见唯一任务，不以loopback证明ACME。 |
| Paths | internal/controller/certificates/tasks.go; internal/controller/certificates/service.go |
| Worker task | docs/pm/PM12/workers/node-certificate-autonomy.md |

## C21-F08 — `Service.RenewCertificateNow(ctx,nodeID,profileID) / HandleTask renew 分支`

| Field | Current contract |
|---|---|
| Owner | PM12 / Domain, Cloudflare & Certificate Autonomy |
| Kind / points | service / 3 |
| Responsibility | 显式指定profile强制续签，使用Node已收到策略。 |
| Input | 精确Node/profile ID；冻结关联，执行仅profile_id/force:true |
| Output | 原queued九字段certificate.renew Task及真实安全操作结果 |
| Caller / actor | C02-F47;C06-F03 |
| Calls | C01-F07;C01-F56;C01-F54;C01-F51;C06-F01;C05-F04;C01-F29 |
| State / side effect | 原单Dispatcher/私有admission/共享Run，不隐式重发policy；Task接受不等于renew/install/loaded成功；有效失败data与真实SSH非零cause保留，丢失/无效回包unknown不重放。 |
| Result / debug | 无独立event；有限安全certificate错误/phase，保内部cause，原request_id/Task边界不变。 |
| Minimal verification | TestCertificatesNormalSaveReadAndInterruptedTask：正常HTTP保存/安全列表/真实filter/同DB-key重开/Node引用；旧仓储参数SQL按原来源适配。 正常Task/SSH与外部链范围见唯一任务，不以loopback证明ACME。 |
| Paths | internal/controller/certificates/tasks.go; internal/controller/certificates/service.go |
| Worker task | docs/pm/PM12/workers/node-certificate-autonomy.md |

## C21-F09 — `Service.GetCertificateStatus(ctx,nodeID)`

| Field | Current contract |
|---|---|
| Owner | PM12 / Domain, Cloudflare & Certificate Autonomy |
| Kind / points | service / 3 |
| Responsibility | 正常只读关联中心profile、真实F07文件与独立自治观察。 |
| Input | 明确已有NodeID，caller context；现ReadNodeObservation |
| Output | StatusView{node_id,saved_profiles,installations,installation_error,autonomy,autonomy_error,received_at,read_at,error_code} |
| Caller / actor | C02-F48 |
| Calls | C01-F07;C01-F56;C22-F03 |
| State / side effect | 直接调用C22-F03的ReadNodeObservation→原snapshot/parser，不直连SSH；F07 LastResult仍仅install。新段缺/错Node/错误独立未取得，保存/收到/操作/加载和各时间分列，不GET执行/补ready。 |
| Result / debug | 无独立event；有限安全certificate错误/phase，保内部cause，原request_id/Task边界不变。 |
| Minimal verification | TestCertificatesNormalSaveReadAndInterruptedTask：正常HTTP保存/安全列表/真实filter/同DB-key重开/Node引用；旧仓储参数SQL按原来源适配。 正常Task/SSH与外部链范围见唯一任务，不以loopback证明ACME。 |
| Paths | internal/controller/certificates/status.go |
| Worker task | docs/pm/PM12/workers/node-certificate-autonomy.md |

## C21-F10 — `BindHostnameToInbound(ctx,nodeID,inboundID,input) (drafts.Draft,error)`

| Field | Current contract |
|---|---|
| Owner | PM12 / Domain, Cloudflare & Certificate Autonomy |
| Kind / points | service / 3 |
| Responsibility | 正常已有 TLS 入站明确绑定本次保存 hostname/匹配 Profile：公开地址与客户端 SNI 为独立配置值，服务端证书只替换明确服务端条目两文件路径或明确追加；正常客户端明确消费同 selected source。 |
| Input | 明确已有 Node/inbound ID、已保存同 Node hostname_id、匹配 profile_id 和 required 非null整数 certificate_index；目标为原合法 P0 VLESS RAW/XHTTP/WS/gRPC TLS 或 HY2 Hysteria2 TLS。现 saved readers、真实 TxRunner/DraftReader 与原 Patch 注入；完整输入和条目选择见 docs/pm/PM12/workers/hostname-binding.md。 |
| Output | 原 Patch 实际保存回读的完整 drafts.Draft（含版本/时间/applied）；真实验证/reader/保存失败保原code/cause，零伪成功。 |
| Caller / actor | C02-F01（证书附属HTTP handler） |
| Calls | C01-F07;C01-F54;C01-F56;C01-F21;C14-F03;C15-F02;C12-F01;C10-F02 |
| State / side effect | 真实 Node/GetHostname/GetProfile 核同 Node/hostname/Profile；caller-owned真实*sql.Tx中GetTx只读已有Draft，短事务结束后复用ValidateTransport/ValidateSecurity和完整CreateInbound深副本，恢复原Tag含空字符串，只改目标advertised_address、TLS.ServerName及明确服务端证书两路径/追加条目。index<len仅Usage空或encipherment，保该条目其他flags/所有无关证书；index=len明确追加encipherment。原完整Inbounds列表经standalone Patch保存，其他三组/非目标/Listen/port/Node.Host/身份Binding/A-B/history/applied保持。读事务和原Patch分开，无跨调用原子性/CAS；验证失败零Patch，保存失败保cause。不解密token/发DNS-ACME-SSH-Task/Compile/Push，不改None/REALITY/内部Relay。typed公开地址不入server IR，client SNI入站renderer不输出；正常F01从同Frozen.Draft消费，applied不借后来saved源。一次值应用，无后台跟随/第二库/schema/resolver。完整合同/最小材料/实际验收见 docs/pm/PM12/workers/hostname-binding.md。 |
| Result / debug | 正常保存Draft、原Patch日志和common request_id/安全错误；配置/签发/应用分别成立，不输出token或私钥。 |
| Minimal verification | 正常明确saved源/第二Profile/既有TLS目标与服务端条目、Cancel零POST/确认原Patch、空Tag及完整其他值保持、同DB-key新Controller-browser回读/Compile、原Blob两来源隔离/手填/真实Save失败；Worker和PM不同封存输入/最小材料与实际结果见 docs/pm/PM12/workers/hostname-binding.md。 |
| Worker task | docs/pm/PM12/workers/hostname-binding.md |
| Paths | internal/controller/certificates/bind_hostname.go;internal/controller/certificates/bind_hostname_test.go;internal/controller/certificates/service.go;internal/controller/certificates/types.go |

## C21-F11 — `Service.BuildCFXHTTPPreset(ctx,nodeID,input)`

| Field | Current contract |
|---|---|
| Owner | PM12 / Domain, Cloudflare & Certificate Autonomy |
| Kind / points | pure_or_adapter / 2 |
| Responsibility | 生成 VLESS Encryption + XHTTP + TLS + CF 配置。 |
| Input | 明确saved Node/hostname/Profile关联及inbound_id/tag/listen/port/default_outbound_id、启用decryption/可选flow、XHTTP path/mode、TLS alpn/min_version/max_version；Host和证书文件仅取保存来源。 |
| Output | CFXHTTPPreset {node_id,hostname_id,profile_id,fqdn,inbound}；inbound为原完整typed drafts.InboundConfig独立Add值，不是单元素替换Patch或持久Draft。 |
| Caller / actor | C29-F05;C02-F01；正常Xray经证书附属POST /api/v1/nodes/{id}/cfxhttp-preset已实际接入，完整合同见#2201。 |
| Calls | C12-F01 |
| State / side effect | 只读现Node/hostname/明确Profile，组合matching VLESS Encryption/XHTTP/TLS并直接调用F01及合法typed转换；Profile文件路径是本次独立配置值。正常UI明确Add只追加当前完整local列表，原Save才完整列表Patch/Version+1；不调用DNS/Issue/Renew/SSH/Task/身份/Binding/Compile/Push，不做F10已有入站自动绑定。 |
| Result / debug | 原common Result/request_id及实际错误；Build返回安全来源与完整typed值，敏感值不进入新日志。 |
| Minimal verification | #2201 Worker/PM不同封存input的正常production保存源/明确第二Profile、Build-Cancel无saved写、完整列表Add/Save、Clients独立Binding、原Basic-XHTTP-TLS、同DB-key新进程-browser、完整14字段Compile及固定Core配置接受已通过；完整材料与限制见 docs/pm/PM12/workers/cfxhttp-preset.md。 PM原TLS无差量pending内ALPN改后恢复，原no-op Save精确{}仍Version+1；不放宽完整payload。 |
| Paths | internal/controller/certificates/cfxhttp_preset.go; internal/controller/certificates/cfxhttp_preset_test.go; internal/controller/certificates/types.go; internal/controller/httpapi/certificates/handlers.go; internal/controller/httpapi/certificates/cfxhttp_preset_test.go; internal/controller/httpapi/router.go; web/src/features/xray/CFXHTTPPresetEditor.tsx; web/src/features/xray/cfxhttpPresetFields.ts; web/src/pages/XrayPage.tsx; web/src/features/certificates/types.ts; web/src/api/ApiClient.ts; web/src/api/restApiClient.ts; web/src/api/unavailableApiClient.ts; web/src/api/index.ts; web/tests/CFXHTTPPresetEditor.component.test.mjs; web/tests/XrayPage.component.test.mjs; web/tests/restApiClient.contract.test.mjs; web/src/api/mockApiClient.ts仅3050补授的feature import/原UNAVAILABLE转发 |
| Worker task | docs/pm/PM12/workers/cfxhttp-preset.md / #2202；Role responsibilities and task granularity: docs/core/DELIVERY.md；PM12-2201完整冻结，W12-2202唯一实现及最小材料；正常生产接线与PM独立亲验已通过，准确产品/Worker收口取原#2201 Task/tracking。 |


## C21-F12 — `Service.ListCloudflareProviders(ctx)`

| Field | Current contract |
|---|---|
| Owner | PM12 / Domain, Cloudflare & Certificate Autonomy |
| Kind / points | service / 3 |
| Responsibility | 纯读provider安全投影。 |
| Input | caller context |
| Output | []ProviderView，非nil空集合 |
| Caller / actor | C02-F65 |
| Calls | C01-F51 |
| State / side effect | 只返回id/name/zone_id/has_token/时间；不返回token/密文、不联系CF。 |
| Result / debug | 无独立event；有限安全certificate错误/phase，保内部cause，原request_id/Task边界不变。 |
| Minimal verification | TestCertificatesNormalSaveReadAndInterruptedTask：正常HTTP保存/安全列表/真实filter/同DB-key重开/Node引用；旧仓储参数SQL按原来源适配。 正常Task/SSH与外部链范围见唯一任务，不以loopback证明ACME。 |
| Paths | internal/controller/certificates/service.go |
| Worker task | docs/pm/PM12/workers/node-certificate-autonomy.md |

## C21-F13 — `Service.ListHostnames(ctx, HostnameFilter)`

| Field | Current contract |
|---|---|
| Owner | PM12 / Domain, Cloudflare & Certificate Autonomy |
| Kind / points | service / 3 |
| Responsibility | 纯读实际typed hostname关系。 |
| Input | 明确NodeID/providerID可选filter |
| Output | []Hostname，非nil空集合 |
| Caller / actor | C02-F67 |
| Calls | C01-F54 |
| State / side effect | 实际SQL过滤，保ID序；不合成DNS/proxy状态或执行CF。 |
| Result / debug | 无独立event；有限安全certificate错误/phase，保内部cause，原request_id/Task边界不变。 |
| Minimal verification | TestCertificatesNormalSaveReadAndInterruptedTask：正常HTTP保存/安全列表/真实filter/同DB-key重开/Node引用；旧仓储参数SQL按原来源适配。 正常Task/SSH与外部链范围见唯一任务，不以loopback证明ACME。 |
| Paths | internal/controller/certificates/service.go |
| Worker task | docs/pm/PM12/workers/node-certificate-autonomy.md |

## C21-F14 — `Service.ListCertificateProfiles(ctx,nodeID)`

| Field | Current contract |
|---|---|
| Owner | PM12 / Domain, Cloudflare & Certificate Autonomy |
| Kind / points | service / 3 |
| Responsibility | 纯读已保存证书profile。 |
| Input | 明确nodeID可选filter |
| Output | []Profile，非nil空集合 |
| Caller / actor | C02-F69 |
| Calls | C01-F56 |
| State / side effect | 实际Node filter与ID序；保CA/optional email/路径与时间，保存不是Node收到或签发。 |
| Result / debug | 无独立event；有限安全certificate错误/phase，保内部cause，原request_id/Task边界不变。 |
| Minimal verification | TestCertificatesNormalSaveReadAndInterruptedTask：正常HTTP保存/安全列表/真实filter/同DB-key重开/Node引用；旧仓储参数SQL按原来源适配。 正常Task/SSH与外部链范围见唯一任务，不以loopback证明ACME。 |
| Paths | internal/controller/certificates/service.go |
| Worker task | docs/pm/PM12/workers/node-certificate-autonomy.md |

## C22-F01 — `NewNodePollingScheduler(source, poller).ScheduleNodePolling(ctx)`

| Field | Current contract |
|---|---|
| Owner | PM09 / Telemetry, Events & Dashboard Read Models |
| Kind / points | service / 3 |
| Responsibility | 每30秒重读已持久Node全集并串行调用现PollNode，形成已持久贡献定时拉取子片；#1456已由正式命令生产消费本子片，不计完整F01三点。 只Nodepoll，不拥有或驱动Bautomatic reset。 |
| Input | caller-owned context、nodes.NodeLister（实际C01-F10全部持久Node）与现*NodeSnapshotPoller；调用方持有已迁移同一ControllerDB、SSH、F11资源生命周期。 Bfixed中央检查是PM10/PM00独立consumer，不接受NodeList/Binding/SSH作为候选门槛。 |
| Output | error：ctx/依赖或同步首次List失败保cause且不启动；nil仅后台任务已开始，不表示首轮完成、online、fresh、ready或applied；其nil或failure均不确认/禁止Bcentralcycle处理。 具体NodePollingScheduler.Wait()只在成功启动后等待done真正关闭；nil启动返回不是完成屏障。 |
| Caller / actor | C00-F05;C27-F02 |
| Calls | C01-F10;C22-F02 |
| State / side effect | #1447可调用调度：同步首次C01-F10全量List失败保cause且不启动；成功后首轮立即异步，后续每30秒重读全集/顺序PollNode不重叠，运行失败保原cause诊断并继续其他Node，原ctx取消停止。持久副作用只沿F02/F03/F04进入既有同库F11水位/历史/当前B，旧/重复不重计；不按90秒readiness或资格过滤，不写三字段ready/applied。#1456正式main已在BuildController后以同DB、现Node repository与共享SSH manager注入生产scheduler；Agent周期及完整F01/F02/F04仍缺。 #2050Bcentralloop独立由C00-F05→C23-F08持有，原C22-F01/F02/F04无新reset调用，先入账再原F12/独立raw顺序保持；正常pollingF12不改旧cycle receipt。Node离线保最近B，central按explicitplan本身处理不以poll成功驱动。 原source/30秒/失败继续/可选启动语义保持；StartController取消后真实Wait，再关共享SSH和caller DB，恢复不得只cancel就换库。 |
| Result / debug | 固定30秒；运行失败slog NODE_POLL_SCHEDULE，phase=list或poll，poll含node_id，cause保原error；List失败本轮不poll、下轮重读；单节点失败继续，取消停止；只原poller诊断，不将B计划/commit/receipt混成pollready。 |
| Minimal verification | #1447 PM固定f6dbf159定向4顶层PASS/0SKIP：真实双持久Node/同ControllerDB、隔离Agent/CLI/SSH、实际30秒周期、F11后F05/F07正B与水位、重复0新增/取消；真实NodeRepo首次List cause、运行List失败/恢复及动态全集。 #2050当前B fixed真实normal生产入口、同库原子merge/clear-progress、取消wait及纯读/同DB-key新browser的定向材料与PM亲验取 docs/pm/PM10/workers/client-b-auto-cycle.md#pm独立验收与产品收口，原已验provider不重跑无关矩阵。 |
| Paths | internal/controller/telemetry/schedule_node_polling.go; internal/controller/telemetry/schedule_node_polling_test.go; internal/controller/telemetry/schedule_node_polling_integration_test.go |
| Worker task | C22-F01;docs/pm/PM10/workers/client-b-auto-cycle.md;docs/pm/PM14/workers/controller-recovery.md |

## C22-F02 — `NewCompleteNodeSnapshotPoller(...).PollNode(ctx,nodeID)`

| Field | Current contract |
|---|---|
| Owner | PM09 / Telemetry, Events & Dashboard Read Models |
| Kind / points | service / 3 |
| Responsibility | 复用原单次SSH/CLI/parser与入账同步链，分别独立保存同次完整latest和追加接收观察历史。 |
| Input | ctx、实际目标NodeID、原NodeSnapshotRunner/NodeSnapshotStore与同库ObservationWriter；固定xnode snapshot --json、nil stdin 原default采集可含可缺独立node_a_cycle；无新poller/表。 #2065另注入同DB HistoryWriter，复用SavedNodeObservation/原parser与同一次ReceivedAt，无新调度。 |
| Output | 成功原NodeObservation；任一阶段失败返回零观察及保阶段/cause的error |
| Caller / actor | C22-F01;C26-F08;C22-F08 Controller.ReconcileControllerRecovery只消费纯ReadNodeSnapshot。 |
| Calls | C05-F04;C22-F03;C22-F04;C05-F05;C01-F35;C01-F37 |
| State / side effect | transport/exit/parse失败不保存；成功解析即记中心ReceivedAt，先调用原F04/F11及提交后F12，再独立调用C01-F35附属完整保存，traffic/F11/F12失败不跳过后者。成功traffic、runtime_confirmation及node_a_cycle有NodeID时须匹配实际目标；可消费可缺段错目标拒存整份但不撤销有效traffic入账。errors.Join保原两阶段cause；原30秒scheduler/共享SSH与旧NewNodeSnapshotPoller入口保持。GET不调用本链。events、其它scope历史及applied仍独立，不计完整Function完成；系统/Xray范围consumer由C22-F06/F07复用原完整raw，本poller无新阶段。 新cycle畸形仅段不可消费，完整raw仍按原各阶段规则保存；原F11事务→提交后F12→独立raw写及错误Join不变。 #2056原poller另绑定独立management writer，解析后先核health真实目标/源时间/完整布尔与core_type；未知失效旧readiness，已知DB健康且Core健康ready/明确inactive not_ready，health失败不跳过原traffic/raw。手动与周期共实例串行，不让旧失败覆盖新成功。 #2065在原health阶段后固定同一ReceivedAt，保原F04/F11/F12后分别尝试latest/history；原完整目标校验一致，transport/exit/整体parse失败无记录。F11/F12失败不跳过有效history，history失败不撤销原成功，errors.Join保各阶段cause。BuildController共用probePoller与原fallback均接同callerDB；手动/30秒原周期、Task与管理代理语义保持。 ReadNodeSnapshot从原PollNode提取真实SSH/exit/parser纯读取；普通PollNode仍原存储/观察链。Controller恢复首轮只读该helper再交纯F11，不在每Node调用普通coordinator/F12。 #2168共用与fallback生产F12各接同代DB recorder；原raw仍来自先前snapshot，不拿后续F12结果改写raw或观察时点。 管理健康白名单增加 sing-box，该管理 Agent 的 traffic 明确不可用。 |
| Result / debug | CONTROLLER_OBSERVATION_SAVE含node_id/saved；保存失败有save stage，原F04仍保Ingested/Contribution/逐Node同步事实。 #2065独立history保存阶段诊断不替代原阶段事实。 普通尝试安全记录错误由F12独立诊断，不冒Node执行失败；最近已成功登记尝试的完整合同与最小生产材料见 docs/pm/PM10/workers/client-sync-readback.md；不是当前执行保证。 |
| Minimal verification | PM独立真实SSH/CLI/Agent/原parser/SQLite/normalHTTP-SPA，新DB/key/30秒repeat不重计；traffic和cert真实源错、新保存与原入账SQL失败、错误目标/旧收到时间、完整raw/整数/可空段。 #2048 fixed实际行为、正常UI/原同步/VM离线Core、真实事务回滚及同库历史读回的独立证明见[唯一任务](../pm/PM10/workers/node-a-auto-cycle.md#pm-独立验收与产品收口)。 #2056公共seam/真实双入口/Task/纯读/重开及发行证据见 docs/pm/PM09/workers/node-health-probe.md。 #2065共用writer/正常范围点表和阶段反证、PM本人新输入亲验见 docs/pm/PM09/workers/node-traffic-history.md。 本题 #2168 的跨独立F12/真实SQLite次序、原业务cause与登记/完成SQL错误分工、正常生产材料及独立亲验入口：docs/pm/PM10/workers/client-sync-readback.md。 |
| Worker task | C22-F02;docs/pm/PM09/workers/node-latest-details.md;docs/pm/PM10/workers/node-a-auto-cycle.md;docs/pm/PM09/workers/node-health-probe.md;docs/pm/PM09/workers/node-traffic-history.md;docs/pm/PM09/workers/node-resource-history.md;docs/pm/PM14/workers/controller-recovery.md;docs/pm/PM10/workers/client-sync-readback.md |
| Paths | internal/controller/telemetry/poll_node_snapshot.go;internal/controller/telemetry/saved_observation.go;internal/controller/telemetry/complete_observation_test.go;cmd/xpanel-controller/production_polling_integration_test.go;internal/controller/telemetry/node_cycle_test.go;internal/controller/telemetry/traffic_history.go;internal/controller/telemetry/traffic_history_test.go |

## C22-F03 — `ParseNodeSnapshot(raw []byte) (NodeObservation, error) ; ReadNodeObservation(ctx, nodeID) (ReadObservation, error)（附属运输读）`

| Field | Current contract |
|---|---|
| Owner | PM09 / Telemetry, Events & Dashboard Read Models |
| Kind / points | pure_or_adapter / 2 |
| Responsibility | 契约版本校验与映射。 附属薄运输读验证目标 Node、处理 SSH/exit 并原 parser 一次，internal 保同条 raw/read_at；导出只投影必要安全事实。 Node A cycle safe九字段严格解码，畸形仅本段不可消费。 在线扩展严格解码、失败只隔离本段；不从流量或当前中心Binding重建在线身份。 |
| Input | 一条实际 CommandResponse NDJSON 原始字节；caller 先处理 transport error/ExitCode，parser 不执行 CLI/SSH。 附属 reader 在同 root 注入 Node.Get/共享 SSH Run，固定 xnode snapshot --json、nil stdin，各一次后交原 parser；parser 本身不 SSH。 原snapshot.xui/v1可缺独立xray_online扩展，必要五段/原完整response规则保持。 |
| Output | PM09 NodeObservation：实际 schema_version、request_id、完整 raw 与 system/xray/running_config/traffic/certificates 五段；同一来源 DTO、int64 duration_ns、nullable error 文本，不是三字段 readiness NodeSnapshot。；另有可空typed RuntimeConfirmation段和独立可用性/安全错误。 #2048另有可空独立typed NodeACycle及该段错误，时间/null/int64保持。 #2056可空typed ManagementHealth保NodeID/源observed_at/AgentHealth和独立段错误。 XrayOnline可缺typed段保node_id/source/revision_id/core_type/core_version/observed_at/client_ids和独立error。 traffic的可缺recovery直接从原共享类型解码，来源关联由真实SSH目标/本次恢复caller校验；原五段与其他扩展隔离不变。 #2160 NodeACycle严格接收fixed三键或daily/weekly/monthly两键；详情二次安全投影fixed interval为十进制string、日历仅两键。 原可缺 `sing_box` 管理运行观察为独立 typed *singbox.Runtime 段及真实错误，无 Node 采样时刻；安全详情取原同份 runtime。 |
| Caller / actor | C03-F08;C22-F02;C19-F04;C23-F04;C24-F01;C21-F09 C27-F04（复用纯ReadNodeSnapshot/Parse链）。 |
| Calls | C01-F07;C05-F04 |
| State / side effect | 纯解析，无采集、写入、cache或默认版本。原response type/显式ok/request_id、data.schema_version=snapshot.xui/v1及五段必要字段保持。旧合法五段缺runtime_confirmation表示不可确认；新段畸形仅使该段不可消费，原五段照常返回。新段核完整安全字段/值；不合成确认、applied/readiness或统一时间。 附属 ReadNodeObservation 仅 Node.Get/SSH Run/同一原 parser，不 Poll/F11/F12/持久 snapshot/Task/同步；核可用 Traffic/RuntimeConfirmation 的 NodeID；原 RunningConfig 持久行没有 NodeID，不以其独立持久标识替代 runtime confirmation，不假造发出 request_id 关联；运输/缺段/失效为安全 unknown，完整匹配由 consumer 关联。原 parser 五段与隔离规则不改。 node_a_cycle旧缺段未知，畸形/null/未知值仅隔离本段；可消费成功NodeID在ReadNodeObservation运输入口核真实目标，错配保原error，不从center plan补历史或把complete当现在执行。原五段及confirmation校验保持。 management_health缺段不造值；DBHealthy/CoreHealthy布尔缺失或core_type非支持的xray/sing-box使本段management_health.invalid，其他段仍可消费；可信目标/时间由独立writer核，不由parser合成ready。 xray_online缺段不可用，畸形/未知来源/无效ID集合仅该段xray_online.invalid，不放宽必要五段与原完整raw校验。成功列表为原source映射的排序去重ClientID，[]只表当时可信成功空；目标关联由原poll/latest/history/安全详情共用observationTargetMatches核真实NodeID。旁路ReadNodeObservation的现static-export只消费RuntimeConfirmation，原独立transport guard不扩在线失败条件，不新增consumer。 可缺certificate_autonomy用原类型独立解码，畸形/错误仅本段不可消费；安全持久详情核段NodeID，错配value=null。ReadNodeObservation仍固定snapshot纯读，新增C21-F09 caller不改变parser五段/ready/Task含义。 #2160新kind仍走原strict plan解码和独立错误隔离，未知/畸形不合成固定计划或成功；纯解析与同目标安全关联保持。 #2292 原 sing_box 的正PID/对应boot、现版本清单的裸受管版本 1.14.4／1.14.5／1.14.6、对应官方 native 摘要、配置SHA/回环证据合法才保内部typed；实例段同受管版本并保实际 Node UTC、来源和字节；坏/错误独立不可消费，presence及旧实例null保持。不改原raw、必要段、管理readiness，目标与安全公共投影由原同库reader处理。 |
| Result / debug | 完整 raw 与 request_id 供关联/Debug，不声明与发出请求已匹配，不提供下载端点；缺/未知版本或不完整数据报解析错误；ok=false 保留现 CommandError code/message/context 并失败；合法空、内部 Unavailable、分段失败和独立成功原样保留。 新段畸形固定runtime_confirmation.invalid；provider安全错误保持；parser不判applied，关联仍由本次SSH/CLI caller提供。 线上错误保有限安全原因，不把缺段/未启用/读取失败变0；内部raw保原字节，无IP或任意cause公开。 |
| Minimal verification | 本题可缺/坏段隔离、成功目标关联/安全ID和错误、原GetNodeDetail同份consumer、真实官方VLESS双流/HY2→CLI/raw/HTTP/Dashboard及同DB-key回看/读取失败恢复/PM预先不同输入亲验材料见 docs/pm/PM09/workers/node-online-observation.md。 原运行确认/导出/周期的独有证明仍在各原task，本题不重跑旧矩阵。 #2160已通过shared日周月边界/短月恢复/纳秒与fixed兼容、原A/B真实SQLite后段回滚/迟报/重复/重开、正常两页和官方Core。PM派前不同Ibis literal/新DB-key独立亲验A离线/B正常cadence、当次收据、四纯GET/26表差量归因、真读错恢复/六控件、同key新PID与原calendar载体；原失败和范围见[日历合同](../pm/PM10/workers/calendar-auto-cycle.md#pm-独立验收与产品收口)。旧完整恢复/WARP矩阵按未变版本复用。 |
| Implementation paths | internal/controller/telemetry ; internal/controller/telemetry/read_node_observation.go; internal/controller/telemetry/read_node_observation_test.go;internal/controller/telemetry/node_cycle_test.go;internal/controller/telemetry/online_observation_test.go;internal/controller/telemetry/parse_node_snapshot.go;internal/controller/telemetry/saved_observation.go;internal/controller/telemetry/observation_view.go |
| Worker task | docs/pm/PM15/workers/static-links.md;docs/pm/PM10/workers/node-a-auto-cycle.md;docs/pm/PM09/workers/node-online-observation.md;docs/pm/PM12/workers/node-certificate-autonomy.md;docs/pm/PM14/workers/node-recovery.md;docs/pm/PM10/workers/calendar-auto-cycle.md |
| Paths | internal/controller/telemetry ; internal/controller/telemetry/read_node_observation.go; internal/controller/telemetry/read_node_observation_test.go;internal/controller/telemetry/node_cycle_test.go;internal/controller/telemetry/online_observation_test.go;internal/controller/telemetry/parse_node_snapshot.go;internal/controller/telemetry/saved_observation.go;internal/controller/telemetry/observation_view.go;internal/controller/telemetry/singbox_runtime.go;internal/controller/telemetry/singbox_runtime_test.go |

## C22-F04 — `StoreNodeSnapshot(snapshot)`

| Field | Current contract |
|---|---|
| Owner | PM09 / Telemetry, Events & Dashboard Read Models |
| Kind / points | service / 3 |
| Responsibility | 原成功traffic入账阶段；消费F11完整结果并分清入账与提交后同步，保持原Ingested/Contribution/ClientResults。 |
| Input | 完整 NodeObservation 与 caller 掌握的真实节点/采集关联；不同于现 node_id/state/observed_at 三字段 readiness NodeSnapshot。 生产ingester接口改为返回GlobalUsageUpdate的F11 coordinator；原成功traffic/真实target关联仍是前提。 |
| Output | error 原Store error和PollNode observation不变；生产Store消费并记录完整GlobalUsageUpdate（成功亦记录），提交后同步失败保Ingested/Contribution/逐Node事实。 |
| Caller / actor | C03-F08;C22-F02 |
| Calls | C01-F35;C23-F11;C19-F06 |
| State / side effect | StoreNodeSnapshot(ctx,targetNodeID,observation)仍只接受无错且真实目标匹配的traffic；其他段失败不阻断。原Traffic.Value交同DB F11 coordinator，消费并记录完整GlobalUsageUpdate，成功与失败均保Ingested/Contribution/逐Node结果；同步失败保已提交入账事实及阶段cause。正式Controller默认30秒串行polling已消费本链；不改snapshot wire、scheduler或账本事务。完整observation latest由#2011的C22-F02另调C01-F35附属入口保存；本片Node接收历史由C22-F02独立交C01-F37，applied仍后继，readiness repo不替代完整观察；不从ok/解析推导ready/applied，不按90秒丢弃旧累计。 当前F04不写完整观察；catalog所列latest/applied规划边不作为当前实调，history写边归C22-F02→C01-F37，不能伪作实际直调。 Controller恢复首轮绕过普通StoreNodeSnapshot/coordinator，直接纯repository整轮入账；后续Start恢复原poll/F04及独立观察/history消费者，本provider语义不改。 正常Node恢复只在同一共享poller.WithRecovery下排空本Read→F11→F12链并临时独占；重开仍回原poll/store流程，显式recovery坐标由原F11消费，本Store不建第二账本。 #2168普通尝试由原F12自身写同库2018载体，Store继续原GlobalUsageUpdate及cause；不另写一份尝试、不修改F11或独立raw/history。 |
| Result / debug | 原traffic→F11提交与后续F12的完整Ingested/Contribution/ClientResults诊断；latest/history由C22-F02独立保存，applied仍需真实运行确认。 普通尝试安全记录错误由F12独立诊断，不冒Node执行失败；最近已成功登记尝试的完整合同与最小生产材料见 docs/pm/PM10/workers/client-sync-readback.md；不是当前执行保证。 |
| Minimal verification | 生产双Node关键路径与PM固定head独立验收见[唯一任务](../pm/PM10/workers/client-eligibility-sync.md#执行与交付证据)；Controller同库默认polling、真实SSH/CLI/UDS、独立NodeDB/Agent/官方Core/Stats/F05与新连接。服务管理命令隔离真实Core，非宿主systemd/Bootstrap；不重跑历史完整矩阵。 本题 #2168 的跨独立F12/真实SQLite次序、原业务cause与登记/完成SQL错误分工、正常生产材料及独立亲验入口：docs/pm/PM10/workers/client-sync-readback.md。 |
| Worker task | docs/pm/PM10/workers/client-eligibility-sync.md;docs/pm/PM09/workers/node-latest-details.md;docs/pm/PM14/workers/controller-recovery.md;docs/pm/PM14/workers/node-recovery.md;docs/pm/PM10/workers/client-sync-readback.md |
| Paths | internal/controller/telemetry;internal/controller/telemetry/store_node_snapshot.go |

## C22-F05 — `ComputeConnectionState(previous, current)`

| Field | Current contract |
|---|---|
| Owner | PM09 / Telemetry, Events & Dashboard Read Models |
| Kind / points | pure_or_adapter / 2 |
| Responsibility | 当前实现独立管理健康到readiness映射；完整online/offline/degraded转换及event仍后继。 |
| Input | 本次可信management_health段和实际目标NodeID |
| Output | ready/not_ready持久观察或失效旧观察；完整state/event目标不据此完成 |
| Caller / actor | poll scheduler and manual probe API |
| Calls | — |
| State / side effect | 真实同库AgentHealth及源observed_at；未知/缺段/错目标/未来/DB错误不造offline，已完成Core inactive才not_ready。不将代理成功或traffic结果映射为管理ready，不自动修复。 |
| Result / debug | 不主动修复节点 |
| Minimal verification | 按本函数明确行为选择最小验证；无固定单元/集成数量、覆盖率或形式 Gate。 #2056公共seam/真实双入口/Task/纯读/重开及发行证据见 docs/pm/PM09/workers/node-health-probe.md。 |
| Worker task | C22-F05;docs/pm/PM09/workers/node-health-probe.md |

## C22-F06 — `NodeResourceHistoryReader.GetSystemHistory(ctx,nodeID,NodeResourceHistoryQuery) (NodeResourceHistory,error)`

| Field | Current contract |
|---|---|
| Owner | PM09 / Telemetry, Events & Dashboard Read Models |
| Kind / points | service / 3 |
| Responsibility | 正常Statistics系统接收观察范围读：CPU/load/memory/swap/disk/逐网卡累计/uptime/kernel；仅已存历史，不采集或推当前ready。 |
| Input | ctx、真实NodeID、明确UTC [from,to)、limit省略200/1..500、可选绑定system/Node/范围/上界/位置的cursor；同库C01-F38完整raw及原安全系统投影。 |
| Output | 资源页{node_id,resource=system,from,to,read_at,items,next_cursor}；每点sample_id/received_at/section{value,duration_ns,error}，原system八段nullable安全值/精确整数string。 |
| Caller / actor | C02-F01附属node resource-history HTTP handler（resource=system） |
| Calls | C01-F38;C01-F07 |
| State / side effect | 参数/cursor合法后Node.Get，再QueryTraffic同库固定上界keyset；每份raw沿原ParseNodeSnapshot→observationTargetMatches→安全系统投影，完整解析/目标坏整体500，不跳坏点。traffic段失败/缺node不遮资源；system段error安全section_failed，字段null/unavailable与真实零/成功空分开。CPU本次100ms、load1/5/15原值、bytes/s/ns原单位，网络逐接口累计非速率。received_at/sample_id沿原件，read_at仅本次读取；无SSH/Task/写入/采集/补零/聚合/缓存。 共用资源页形状增加第三resource=xray_online的nullable section，仅该附属能力由C22-F07消费；本system成功/错误及非nullable section原义保持，见 docs/pm/PM09/workers/node-online-history.md。 |
| Result / debug | 范围纯读保原cause/common安全错误和request_id，不公开raw/任意内部错误；无新采集或mutation日志。 |
| Minimal verification | 公共reader/API完整raw关联与安全投影、独立段失败/未知/真实零空/64位精度、真实keyset与resource隔离；正常Statistics/同DB-key新Controller-browser及PM不同预先输入亲验见 docs/pm/PM09/workers/node-resource-history.md。 #2077仅共用资源形状/接口必要兼容回归，system本义不变。 |
| Paths | internal/controller/dashboard/node_resource_history.go;internal/controller/telemetry/resource_history.go;internal/controller/httpapi/dashboard/node_resource_history.go;internal/controller/app/node_resource_history_integration_test.go |
| Worker task | docs/pm/PM09/workers/node-resource-history.md |

## C22-F07 — `NodeResourceHistoryReader.GetXrayHistory(ctx,nodeID,NodeResourceHistoryQuery) (NodeResourceHistory,error)`

| Field | Current contract |
|---|---|
| Owner | PM09 / Telemetry, Events & Dashboard Read Models |
| Kind / points | service / 3 |
| Responsibility | 已交Xray RSS/PID/started_at/exit_status、version、可清零自动重启计数与监听socket接收历史；原连接/traffic目标缺专属来源部分继续保留，listeners不冒活跃连接或人数。 #2077附属每Node在线身份接收历史只复用已交GetAllOnlineUsers同代/能力/精确身份来源，列表长度为去重Client身份数，成功空才0；不冒人数、IP、连接数或现在在线。 |
| Input | ctx、真实NodeID、明确UTC [from,to)、limit省略200/1..500、可选绑定xray/Node/范围/上界/位置的cursor；同库C01-F38完整raw及原安全Xray投影。 附属GetXrayOnlineHistory取同query、resource=xray_online的原v2独立cursor及同份raw安全XrayOnline，不查当前Client/Binding。 |
| Output | 资源页{node_id,resource=xray,from,to,read_at,items,next_cursor}；每点sample_id/received_at/section{value,duration_ns,error}，runtime/version/automatic_restart_count/listeners安全事实与精确整数string。 xray_online页保同字段；section:null表示旧缺段，否则原safe {value,duration_ns,error}，成功value七字段node_id/source/revision_id/core_type/core_version/observed_at/client_ids，失败value:null/有限安全原因码。 |
| Caller / actor | C02-F01附属node resource-history HTTP handler（resource=xray或xray_online） |
| Calls | C01-F38;C01-F07 |
| State / side effect | 参数/cursor合法后Node.Get，再QueryTraffic同库固定上界keyset；每份raw沿原ParseNodeSnapshot→observationTargetMatches→安全Xray投影，完整解析/目标坏整体500。traffic失败/缺node与system失败不遮合法Xray；段error/字段null-unavailable/真实PID0-零-成功空分别保留。NRestarts仅可清零自动重启非历史总数，listeners是socket；started_at非观察时刻。原sample_id/received_at与本次read_at分列，无SSH/Task/写入/采集/速率或当前ready-applied-enforced推断；原连接/流量规划未因本片完成。 xray_online沿同reader/QueryTraffic→原完整parser/target guard/projectObservation.XrayOnline；缺段section:null不造duration，坏可缺段沿原invalid形态独立不可用，已解析失败value:null/原有限xray_online原因码，原精确duration_ns非时钟。七字段/原ClientID与sample_id/received_at原件保持，observed_at和本页read_at分列；不按当前身份裁剪。原v2 cursor精确绑定第三resource/Node/UTC范围/初始上界/位置，成功[]才0；独立traffic/system/Xray段失败不遮online，成功目标或完整raw破坏仍整页500，不跳坏点或读错回空。无新route/writer/schema/采集，GET纯读；两点不推连续状态/时长。 |
| Result / debug | 范围纯读保原cause/common安全错误和request_id，不公开raw/任意内部错误；无新采集或mutation日志。 |
| Minimal verification | 公共reader/API完整raw关联与安全投影、独立段失败/未知/真实零空/64位精度、真实keyset与resource隔离；正常Statistics/同DB-key新Controller-browser及PM不同预先输入亲验见 docs/pm/PM09/workers/node-resource-history.md。 #2077公共reader/HTTP/REST/组件证明旧缺段、段错/invalid、成功空、traffic失败独立成功、完整parser/目标错误及resource隔离；正常embedded SPA/defaultpoll/外部官方Core一条VLESS非空→成功空历史、limit1续页、同DB-key重开和真实SQL500恢复的参数化材料/PM预选独立亲验见 docs/pm/PM09/workers/node-online-history.md。 |
| Paths | internal/controller/dashboard/node_resource_history.go;internal/controller/telemetry/resource_history.go;internal/controller/httpapi/dashboard/node_resource_history.go;internal/controller/app/node_resource_history_integration_test.go;tools/verification/node-online-history.py;tools/verification/node-online-history.browser.mjs;tools/verification/node-online-history.example.json |
| Worker task | docs/pm/PM09/workers/node-resource-history.md;docs/pm/PM09/workers/node-online-history.md |

## C22-F08 — `TriggerManualProbe(nodeID)`

| Field | Current contract |
|---|---|
| Owner | PM09 / Telemetry, Events & Dashboard Read Models |
| Kind / points | service / 3 |
| Responsibility | 同一node.probe Task内立即管理采集并检查本Node显式所选入口。 |
| Input | 已admit的nodeID与process ctx，沿C03-F07同一Task |
| Output | 原Task终态；同库独立management和每入口安全结果 |
| Caller / actor | C03-F07 |
| Calls | C06-F01;C22-F02;C24-F09 |
| State / side effect | 不另建第二Task。原poller及串行ProxyProber共逻辑；每次applied/xray_json原exporter、固定官方客户端/loopback SOCKS→选定入口→固定HTTPS204，仅204成功。30秒总界/15秒HTTPS、无直连/重定向/立即重试，手动重置10分钟next_due；自动每连接10分钟且至少错开5秒，重开保attempt。检查失败Task failed，结果失败/unknown/blocked/unsupported各自保留；未选择不伪称所有入口可用。取消回收child及敏感临时配置。 |
| Result / debug | 不等待周期 |
| Minimal verification | 按本函数明确行为选择最小验证；无固定单元/集成数量、覆盖率或形式 Gate。 #2056公共seam/真实双入口/Task/纯读/重开及发行证据见 docs/pm/PM09/workers/node-health-probe.md。 |
| Worker task | C22-F08;docs/pm/PM09/workers/node-health-probe.md |

## C23-F01 — `SetNodeQuota(nodeID, quota, resetPolicy, mode)`

| Field | Current contract |
|---|---|
| Owner | PM10 / Traffic, Quota & Node Autonomy |
| Kind / points | service / 3 |
| Responsibility | 为已有Node显式保存A额度与计量模式并立即沿独立策略链下发；复用Put/GetNodeQuota，不修改Draft、不编译或自动Push。显式Node A fixed/daily/weekly/monthly沿同一原保存/同步链；B自动周期保持独立中央owner。 #1995独立A仅中心配置复制，不调用原SetNodePolicy同步分支；只复制quota/mode并清当前/最近reset plan，不继承B/计数/账本。 |
| Input | 当前入口PolicyService.GetNodePolicy(ctx,nodeID)与SetNodePolicy(ctx,nodeID,NodeQuotaPatch{QuotaBytes?,Mode?,ResetPolicy?})；path唯一决定已有Node；初建必须显式quota_bytes/node_usage_mode，编辑absent保留、quota/mode的null、unknown或空patch拒绝。reset_policy absent保留/null关闭；fixed必须显式first_reset_at UTC与正整数interval_seconds；daily/weekly/monthly仅kind/first_reset_at两键、首UTC完整时刻，无interval或默认。新增或不同计划首边界须未来，同当前/最近相同计划可恢复过去anchor；无默认/无限计划历史。 #1995附属pure clone helper与NodeQuota GetTx/PutTx使用F05 caller-owned *sql.Tx、source/实际newNodeID，只source已保存A quota/mode；不存在保持missing。 |
| Output | getter返回(NodePolicyView（含当前reset_policy或null）,error)；setter返回(NodePolicySaveResult{Saved,Policy,Sync,SyncError},error)。保存后的同步error仍保Saved=true/真实持久Policy及Sync为NodeQuotaSyncResult{node_id,policy_id,received,transport_error?}，目标Node可空received/transport_error；HTTP按本次保存事实投影，不能等同Core执行。 clone helper返回null或实际newNodeID NodePolicyView；0保原义，无Sync/执行回执，SQL/其他失败保原cause、F05 zero result。 |
| Caller / actor | C02-F01;C03-F10;C19-F01;C24-F01;C08-F05 |
| Calls | C01-F07;C05-F04 |
| State / side effect | 同库NodeRepo.Get确认目标→可选GetNodeQuota合并明确patch→PutNodeQuota单条持久readback→C05-F04 Run固定xnode traffic policy apply --json+明确第五字段reset_policy（可null）的严格JSON stdin；旧Node拒绝时保中心Saved和实际sync error，不降格重发。SSH在保存之后，无跨节点事务/回滚；同Node owner先保存独立A再以真实当前source/effective/current counter/F01/F05执行。保存成功但同步失败保保存和真实partial/unknown，重复显式PATCH同值仍同步。原Prepare C19-F01仅直接GetNodeQuota读A，不调用setter或SSH；C03-F10/reset仍为未接规划。 C24-F01 仅消费 GetNodePolicy 真实当前 A 读侧；缺行保持未知、操作失败保 cause，getter 不下发/执行或以中心正 quota 推断 Node 可用。 附属Tx Get/Put与pure clone helper只源quota/mode→newNodeID同caller tx/readback；missing只识别NotFound，0耗尽、不吞真实SQL，source后来变动不追随。原explicit setter保存后SSH同步/同值PATCH、get-only及全部standalone不变。 #2048同一A row前向2015保存当前/最近一个计划；设置/关闭只改计划不清cycle，相同最近内容可恢复且不重新起算，quota/mode编辑不换plan identity。Get纯读；Clone同caller tx只quota/mode，当前及最近计划均null。 #2063 Dashboard C29-F01仅经C02-F01附属traffic-policy GET消费GetNodePolicy，中心当前quota/mode与同份详情历史cycle分列；无service直调、SSH或同步，不由历史cycle和当前设置算余额/当前执行，consumer见 docs/pm/PM16/workers/dashboard-node-traffic.md。 #2065 Statistics C29-F11也只通过C02-F01既有traffic-policy GET消费当前mode；历史点当时mode未记录，不直调Go或回算历史，无SSH/同步。 已管 sing-box 管理 .21 持久保存该独立 A，现有中心校验保留同 Node 和同内容 ID 的 Node 已保存回执及 accounting 执行不可用。 |
| Result / debug | quota>=0，0沿现A耗尽判定，mode三种且无runtime fallback。中心保存与逐Node接收/执行分开；无source/缺真实Node counter/blocked不造0或ready，不阻止按原前提独立Push；不清cycle/lifetime/raw。 plan保存、Node收到、到期cycle commit和当次施限分别成立，Apply八字段成功不保证未来执行。 |
| Minimal verification | 本能力真实公开init/同库counter、显式A/B保存重读、SSH/CLI/UDS/Agent/官方Core及逐Node执行/partial证据与PM独立验收见[唯一任务](../pm/PM10/workers/explicit-policy-entry.md#执行与交付证据)。不预置策略/counter冒首次Push，不重跑历史完整矩阵。 #1995 PM独立26阶段fresh DB-key正常Nodes/原Xray Save/Clients显式已有GlobalClient/同DB-key新Controller-browser两P0身份Compile、新Node已写后真实SQL500全15表/schema零partial及显式retry；九Go包无skip、REST-page/TS/normalbuild均0；完整输入/oracle/实际命令与polling限制见 docs/pm/PM15/workers/node-clone.md 和原Issue1995/PR1996。不重验accepted历史网络矩阵。 #2048 fixed实际行为、正常UI/原同步/VM离线Core、真实事务回滚及同库历史读回的独立证明见[唯一任务](../pm/PM10/workers/node-a-auto-cycle.md#pm-独立验收与产品收口)。 #2160已通过shared日周月边界/短月恢复/纳秒与fixed兼容、原A/B真实SQLite后段回滚/迟报/重复/重开、正常两页和官方Core。PM派前不同Ibis literal/新DB-key独立亲验A离线/B正常cadence、当次收据、四纯GET/26表差量归因、真读错恢复/六控件、同key新PID与原calendar载体；原失败和范围见[日历合同](../pm/PM10/workers/calendar-auto-cycle.md#pm-独立验收与产品收口)。旧完整恢复/WARP矩阵按未变版本复用。 |
| Paths | internal/controller/traffic;internal/controller/traffic/policy_service.go;internal/controller/traffic/sync_node_quota.go;internal/controller/httpapi/traffic/policy.go;internal/controller/traffic/clone_node_policy.go;internal/controller/store/traffic/node_quota_tx.go;internal/controller/app/node_clone_integration_test.go;internal/controller/store/traffic/client_policy_test.go;internal/controller/store/traffic/contributions_test.go;internal/controller/store/traffic/node_quota_test.go;migrations/controller/traffic/migrations.go |
| Worker task | docs/pm/PM10/workers/explicit-policy-entry.md;docs/pm/PM15/workers/node-clone.md;docs/pm/PM10/workers/node-a-auto-cycle.md;docs/pm/PM10/workers/calendar-auto-cycle.md |


## C23-F03 — SetClientQuota(clientID, policy) / PolicyService.GetClientPolicy / SetClientPolicy / NewTransactionalPolicyService(...)

| Field | Current contract |
|---|---|
| Owner | PM10 / Traffic, Quota & Node Autonomy |
| Kind / points | service / 3 |
| Responsibility | 同库为当前真实全局Client显式保存B与fixed/daily/weekly/monthly计划，短事务merge保当前/最近进度，提交后原setter F12；保存/关闭不清cycle、不生成默认B或绑定/配置副作用。 |
| Input | 现PolicyService.GetClientPolicy(ctx,clientID)与SetClientPolicy(ctx,clientID,ClientPolicyPatch{QuotaBytes?,Enabled?,ExpiryPresent,ExpiresAt,ResetPolicyPresent,ResetPolicy})；同caller DB transactor和原Client.GetTx。初建明确quota/enabled，expiry可空，reset_policy absent保留/null关闭/strict fixed三键UTC首时刻与正int64秒，或daily/weekly/monthly精确kind/first_reset_at两键；新不同计划实际merge首边界未来，相同当前/最近可恢复过去anchor。 |
| Output | getter(ClientPolicyView,error)含明确reset_policy fixed/daily/weekly/monthly或null（日历无interval_seconds）；setter(ClientPolicySaveResult{Saved,Policy,Sync,SyncError},error)，原F12 safe typed结果/逐Nodepartial未知保留。HTTP200仅中心保存，不证明自动边界已处理或每Node执行。 |
| Caller / actor | C02-F01 |
| Calls | C23-F12;C01-F12;C01-F02 |
| State / side effect | 原caller WithTx先取得SQLite写权再GetTx核当下身份，原位merge明确presence/当时plan-progress，不写回事务外旧对象。quota/enabled/expiry-only、相同当前计划和刚关闭最近恢复保成功边界；不同计划新进度但最近真实cycle result保原association，只有当前/最近可复用，无无限缓存。关闭plan/next为null保最近事实，所有保存不清cycle。原Put/Get必要行为保持，失败无F12；成功事务结束后原F12按当前B/ledger/now与全部Binding，不回滚已存B或其它Node事实，不保证多读取/多Node强原子。 #2160仍由原merge点校验新/不同计划未来首UTC；日历保anchor完整UTC纳秒及原日，相同当前/最近plan ID恢复不重清；原事务、F12和唯一当前/最近规则保持。 #2168保存后原F12自行登记普通尝试；记录故障不回滚Saved或改变本次安全业务返回，编辑器局部receipt保持。 |
| Result / debug | 原B0/disabled/expired/quota priority保持；计划UTC纳秒/正int64精确，无默认/套餐/expiry锚点。Saved、setter本次sync、automatic commit与历史cycle receipt分列；普通setter F12不改旧automatic结果。 普通尝试安全记录错误由F12独立诊断，不冒Node执行失败；最近已成功登记尝试的完整合同与最小生产材料见 docs/pm/PM10/workers/client-sync-readback.md；不是当前执行保证。 |
| Minimal verification | 本能力真实公开init/同库counter、显式A/B保存重读、SSH/CLI/UDS/Agent/官方Core及逐Node执行/partial证据与PM独立验收见[唯一任务](../pm/PM10/workers/explicit-policy-entry.md#执行与交付证据)。不预置策略/counter冒首次Push，不重跑历史完整矩阵。 本题#2050的实际实现、同库F11/manual/due顺序、后段真实SQLite失败回滚/收据未知、正常Controller嵌入SPA与原F12/认证SSH/CLI/UDS/Agent/官方Core新连接、派工前不同Heron173秒输入/新DB-key和同key新进程-browser纯读证明取 docs/pm/PM10/workers/client-b-auto-cycle.md#pm独立验收与产品收口；原accepted矩阵按未变provider版本复用。 #2160已通过shared日周月边界/短月恢复/纳秒与fixed兼容、原A/B真实SQLite后段回滚/迟报/重复/重开、正常两页和官方Core。PM派前不同Ibis literal/新DB-key独立亲验A离线/B正常cadence、当次收据、四纯GET/26表差量归因、真读错恢复/六控件、同key新PID与原calendar载体；原失败和范围见[日历合同](../pm/PM10/workers/calendar-auto-cycle.md#pm-独立验收与产品收口)。旧完整恢复/WARP矩阵按未变版本复用。 本题 #2168 的跨独立F12/真实SQLite次序、原业务cause与登记/完成SQL错误分工、正常生产材料及独立亲验入口：docs/pm/PM10/workers/client-sync-readback.md。 |
| Paths | internal/controller/traffic/client_policy.go;internal/controller/traffic/policy_service.go;internal/controller/store/traffic/client_policy.go;internal/controller/httpapi/traffic/policy.go |
| Worker task | docs/pm/PM10/workers/explicit-policy-entry.md;docs/pm/PM10/workers/client-b-auto-cycle.md;docs/pm/PM10/workers/calendar-auto-cycle.md;docs/pm/PM10/workers/client-sync-readback.md |


## C23-F04 — `GetNodeTraffic(nodeID)`

| Field | Current contract |
|---|---|
| Owner | PM10 / Traffic, Quota & Node Autonomy |
| Kind / points | service / 3 |
| Responsibility | 显示 node/inbound/outbound/client usage。 |
| Input | ctx、真实持久NodeID、同库NodeRepo.Get与共享SSH runner；path唯一目标，bodyless GET。 |
| Output | NodeTrafficView：原TrafficContributionSnapshot六字段加read_at（Controller本次成功读取UTC时间）；Node可null，三个方向集合正常空为[]，int64/逐行时间保持。 |
| Caller / actor | C02-F37;C00-F04 |
| Calls | C01-F07;C05-F04;C22-F03 |
| State / side effect | 同库NodeRepo.Get核实际目标；共享SSH Run(ctx,nodeID,"xnode snapshot --json",nil)与现C22-F03纯parser，取成功且node_id/source匹配的Traffic.Value；不调用C22-F02/F04/F11/F12，不采集Core、不写中心或节点。返回已提交四scope原值和独立read_at；逐行updated_at只表示行写入时间，完整采集/freshness未知；缺Node行保null，旧记录不填0或fake-ready。 |
| Result / debug | 读取Node已提交counter；read_at不是采集时间或ready证据。 |
| Minimal verification | 按本函数明确行为选择最小验证；无固定单元/集成数量、覆盖率或形式 Gate。 |
| Worker task | docs/pm/PM10/workers/node-a-traffic.md |

## C23-F05 — NewClientTrafficReader(...).GetClientTrafficAcrossNodes(ctx, clientID) / ContributionRepository.GetClientLedger(ctx, clientID) / NewClientObservationReader(...).GetClientObservation(ctx, clientID) / ClientCycleService.GetClientCycle(ctx,clientID) / ContributionRepository.QueryClientContributionHistory(ctx,range) / NewClientSyncReader(...).GetClientSync(ctx,clientID)

| Field | Current contract |
|---|---|
| Owner | PM10 / Traffic, Quota & Node Autonomy |
| Kind / points | service / 3 |
| Responsibility | 读取真实Client全局B周期/历史与全部节点已入账lifetime贡献；原账本不确认同步/执行；附属只读比较中心当前B与每个当前Binding节点的最近持久观察B，分列时间与未知，不建立当前执行保证。 附属自动周期只读consumer从一个已提交视图取得current/recent计划进度与最近cycle/关联failure，区分当前/历史/receipt未知。 附属历史只读provider提供原F11同tx正新增范围，不查当前Client/Node/Binding；原当前getter仍先核Client并对缺身份404。 #2073仅为同一已加载正新增的Web三视图consumer，来源Node贡献非Node A/接口/服务商或发生期；原provider不变。 附属普通同步读侧比较中心本次B/完整当前Binding目标与最近已成功登记尝试，逐Node原安全结果及时间各自保留。 |
| Input | ctx与原样精确clientID；caller-owned已迁移Controller DB的Client Get/ContributionRepository两个provider 附属入口ctx/精确clientID；现EligibilityNodeReader/ClientEligibilityReader及原NodeDetailReader只读接口，同caller DB。 新GetClientCycle(ctx,精确clientID)同caller DB current身份及plan/progress/finite cycle结果只读provider。 新附属历史provider仅同caller DB、UTC[from,to)/limit/可空初始event上界和最后接收时间-ID位置；无当前身份输入依赖。 GetClientSync仅ctx/精确真实ClientID；同caller DB原资格/Binding reader及最近尝试repository。 |
| Output | (ClientLedger,error)：ClientID、可空Usage(lifetime_uplink/downlink、cycle_uplink/downlink、ReceivedAt)、按NodeID排序全部Watermarks(node_id、双方向high watermark、Source/SourceUpdatedAt/ReceivedAt)；失败零整体保cause 附属 GetClientObservation 合同：ClientID、center_b(value/unknown_reason/read_at)、nodes(node_id/node_alias/binding_enabled/value/unknown_reason/observed_at/received_at/read_at/comparison)，完整nullable B三字段和UTC纳秒时间、same/different/unknown；详情取唯一任务。 新ClientCycleView精确client_id/reset_policy/plan_id/recent_plan_id/next_reset_at/last_reset_at/last_committed_at/last_cycle/last_failure/read_at；全部未发生/未知为null，last_cycle exactplan边界及usage_present/原safe sync/recorded_at/error，last_failure有限phase/code/commit三态，UTC纳秒/正int64保持。 历史页含原event_id/node_id/client_id/双方向delta/source/source_updated_at/received_at、固定上界/真实Next及本库2017 migration applied_at；Go原int64/time，读错零整体保cause。 下游#2073直接复用此真实分页事件做全体/Client/来源Node双向精确Web总览，无新聚合API。 #2160 ClientCycleView的reset_policy严格支持fixed三键或daily/weekly/monthly两键，current/recent/last关联及有限failure不变；纯读不处理due。 ClientSyncView固定client_id/center_b/current_target_node_ids/last_attempt/eligibility_comparison/targets_comparison/read_at；last_attempt严格七键、资格/目标/结果未知为null。完整wire取 docs/pm/PM10/workers/client-sync-readback.md。 |
| Caller / actor | C02-F40;C09-F07;C23-F12;C28-F03 |
| Calls | C01-F12;C09-F07;C23-F12;C03-F04 |
| State / side effect | 原repository单SQL读2012两表已提交视图保持；新service先同库Client Get存在检查，缺身份沿NotFound，随后仅调用原GetClientLedger。Usage nil与真实零、空/零水位不同，历史解绑/disabled节点贡献不按Binding过滤。不按policy/snapshot/90秒重计，不刷新时间/建行或触发采集/F12/SSH/reset/Push；不输出synced/enforced/applied。既有C09-F07/C23-F12的repository消费保持；本片闭合账本网页读侧，附属历史B观察读侧按#2016合同；当前同步/执行保证仍后继。 附属读链先C09-F07核真实Client/全部当前Binding含disabled，再C23-F12纯getter判当前B，每Node一次C03-F04原安全持久详情；只有精确Node/Client且可用确认client_eligibilities取B，decisions/流量/旧回执不补值。缺政策/观察/可用确认/Client未知，真DB/完整解析/错目标失败零整体保cause；无全局读事务/SSH/写/同步或新parser。same/different仅历史值比较，不确认现在在线/同步/执行。 新cycleGET核当前真实Client，单一已提交读视图读取nullable计划/进度/最近结果；缺policy/plan保null，missing身份404，真实SQL/parsecause为error不伪empty。关闭/新不同plan不借历史结果冒当前已处理，已commit无收据仅未知。周期GET无mutation WithTx/due/F12/SSH/Task/reset，只读自动周期历史且不作当前执行保证，原ledger/observation各自读合同不变。 新QueryClientContributionHistory只读2017事件表/原schema_migrations：固定宽度UTC[from,to)，received_at/event_id升序、初页最大event_id上界、严格keyset/limit+1、limit默认由adapter取200且1..500；较早接收后提交事件须重读才纳入。保历史原ID/来源和真实单方向0，空页[]；SQL/scan/迭代/存储时间错误零整体保cause，不回部分成功。history_migration_at只为UTC秒精度migration记录，非writer精确启用/首笔或完整过去；不按当前存在/Binding过滤，不回填、不写、不SSH/F11/F12/reset。 下游#2073复用原分页provider/GET做全体/Client/来源Node BigInt分组，未完/失败只小计，耗尽限本范围本次记录上界，保历史身份与原单Client明细；不新增backend/writer/API。人数、完整reset轨迹与当前全局执行仍后继；A/B显式UTC日历沿#2160原独立owner和shared plan交付。 GetClientSync依次原C09-F07真实身份/全部Binding、纯资格getter、同库严格解码的最近尝试；无记录null、无政策未知、实际SQL/解码/关联失败整体error保cause。资格按eligible/reason/精确expiry instant比较，目标按集合比较；只读非全局原子快照，不刷新历史时间、不触发F12/SSH或业务写。 |
| Result / debug | 持久B账本读侧；真实Client NotFound与底层cause保留；无伪造同步/执行状态 附属读侧安全目标/原cause；未知与真实错误分开，历史值比较不声称当前执行。 cycle只返回safe原F12允许字段/有限错误/association，rawSQL/凭据/config/stdout/cause不输出；read_at本次读时刻不刷新已存时间。 历史query保底层cause；启用前无逐笔记录不补造零，迁移/接收/来源/本次读时间含义分开。 普通尝试same/different/unknown仅比较历史内容；当前额度数值/Binding启用/配置/执行不由same推定。 |
| Implementation paths | internal/controller/traffic/client_traffic.go;internal/controller/traffic/client_ledger.go;internal/controller/store/traffic/client_ledger.go;internal/controller/traffic/client_observation.go;internal/controller/traffic/client_observation_test.go;tools/client-observation-proof;internal/controller/traffic/client_cycle.go;internal/controller/store/traffic/client_cycle.go;internal/controller/traffic/client_contribution_history.go;internal/controller/store/traffic/client_contribution_history.go;internal/controller/store/traffic/client_contribution_history_test.go;internal/controller/traffic/client_sync.go;internal/controller/store/traffic/client_sync.go |
| Minimal verification | 真实同Controller/migrations/SQLite/F11→GET→嵌入SPA：双Node贡献、历史解绑、大int64、原纳秒时间、Usage空/零、空/零水位、404/真实读取与网络失败、刷新/切换保编辑及重开只读；完整证明与边界见 docs/pm/PM10/workers/client-traffic-read.md。未改Node/SSH/Core/enforcement引用既有证据。 #2016已由PM本人审fixed diff/实际provider并换独立literal、新DB/key亲跑正常Controller/HTTP/embeddedSPA；原Push/SSH/CLI/UDS/Agent/官方Core产生positive raw并由未改默认完整poller持久化，原stdout/BLOB hash相同。同key新process/browser保原观察/接收时间；真实SQLite读500无data、手动恢复及原编辑保持。全部16表schema/columns/rows/BLOB、GET零写零SSH/defaultpoll独立分类，以及相关Go/REST/component/TS/正常build均通过；原输入、来源/hash/实际命令与隔离限制取 docs/pm/PM10/workers/client-observation.md#pm-独立验收与产品收口。 本题#2050的实际实现、同库F11/manual/due顺序、后段真实SQLite失败回滚/收据未知、正常Controller嵌入SPA与原F12/认证SSH/CLI/UDS/Agent/官方Core新连接、派工前不同Heron173秒输入/新DB-key和同key新进程-browser纯读证明取 docs/pm/PM10/workers/client-b-auto-cycle.md#pm独立验收与产品收口；原accepted矩阵按未变provider版本复用。 中央B正入账历史的同tx/范围/真实分页、正常Controller与独立Statistics、新DB-key预选输入和PM本人生产亲验材料见 docs/pm/PM10/workers/client-b-history.md；不从raw回填，未改Core/Apply/F12矩阵按原版本复用。 #2073在同一已加载原事件上提供全体/Client/来源Node三视图的精度、后页新组/未完小计/耗尽、失败恢复/新上界重读与原明细/来源隔离；最小参数化正常Controller/defaultpoll/认证SSH-CLI-Agent/嵌入SPA、PM派工前不同input-oracle/新DB-key本人亲验及同库新进程-browser材料取 docs/pm/PM16/workers/client-b-overview.md；不重做旧writer/Core/reset矩阵。 #2160已通过shared日周月边界/短月恢复/纳秒与fixed兼容、原A/B真实SQLite后段回滚/迟报/重复/重开、正常两页和官方Core。PM派前不同Ibis literal/新DB-key独立亲验A离线/B正常cadence、当次收据、四纯GET/26表差量归因、真读错恢复/六控件、同key新PID与原calendar载体；原失败和范围见[日历合同](../pm/PM10/workers/calendar-auto-cycle.md#pm-独立验收与产品收口)。旧完整恢复/WARP矩阵按未变版本复用。 本题 #2168 的跨独立F12/真实SQLite次序、原业务cause与登记/完成SQL错误分工、正常生产材料及独立亲验入口：docs/pm/PM10/workers/client-sync-readback.md。 |
| Worker task | docs/pm/PM10/workers/client-traffic-read.md;docs/pm/PM10/workers/client-observation.md;docs/pm/PM10/workers/client-b-auto-cycle.md;docs/pm/PM10/workers/client-b-history.md;docs/pm/PM16/workers/client-b-overview.md;docs/pm/PM10/workers/calendar-auto-cycle.md;docs/pm/PM10/workers/client-sync-readback.md |


## C23-F06 — `ResetNodeTraffic(nodeID)`

| Field | Current contract |
|---|---|
| Owner | PM10 / Traffic, Quota & Node Autonomy |
| Kind / points | service / 3 |
| Responsibility | 远端重置 node cycle。 |
| Input | ctx、精确已存在NodeID；bodyless HTTP与node_id唯一stdin；当前进程一次性task admission。 |
| Output | HTTP202原九字段queued Task，kind=node.traffic.reset、node_id为精确目标；安全payload node_id/outcome/received(null或typed NodeResetResponse)/transport_error?。 |
| Caller / actor | C02-F38;C00-F04;C00-F05;C06-F03 |
| Calls | C01-F07;C06-F01;C05-F04 |
| State / side effect | bodyless显式Node目标，经原TaskCreator/单Dispatcher的一次性本进程admission执行固定xnode traffic reset --json及精确node_id stdin；不从旧payload重放。Node同owner短事务只清准确node CycleUsage并写最后成功manual reset epoch；提交后reconcile(false)复用当前source/effective A/最近B/now及真实F01/F05/有界恢复。保存、执行、partial、unknown分开；失败保已提交，不无条件放行。 |
| Result / debug | 中心不清A账；Node commit与限制执行独立，无自动重放。 |
| Minimal verification | 按本函数明确行为选择最小验证；无固定单元/集成数量、覆盖率或形式 Gate。 |
| Worker task | docs/pm/PM10/workers/node-a-traffic.md |

## C23-F08 — ResetClientTraffic(clientID) / NewClientCycleService(...).CheckClientCycles(ctx) / Run(ctx)

| Field | Current contract |
|---|---|
| Owner | PM10 / Traffic, Quota & Node Autonomy |
| Kind / points | service / 3 |
| Responsibility | 保原显式manual Task/admission并新增当前Client explicit fixed/daily/weekly/monthly中央到期处理/生命周期；同短事务只清两cycle并提交progress与未确认结果，事务外原F12和精确association收据。 |
| Input | ResetClientTraffic(ctx,clientID)：原精确全局ID，先同库ClientRepo.Get；无body/选项/别名。handler只消费本进程taskID→clientID一次admission；中心同库ResetClientCycle(ctx,clientID)仅更新cycle两列，提交后调用原当前F12。 自动附属处理用真实进程ctx/同caller DB WithTx、原Client.GetTx、active explicit fixed/daily/weekly/monthly与当前成功进度；候选仅当前真实Client，不依赖Node/Binding/启用/到期/quota/Usage/SSH。PM10串行1秒检查由C00-F05真实childCtx启动/持有。 |
| Output | 原完整九字段queued Task，kind=client.traffic.reset、node_id=null、初始phase空/progress0。领域安全payload为client_id/outcome/reset_committed(null/false/true)/usage_present(null/bool)/sync(null/原ClientEligibilitySyncResult)/error_code?；真实GET仍映射success→succeeded。 自动附属结果独立于Task：最近成功cycle exact client_id/plan_id/reset_at/committed_at/usage_present与safe sync/记录时刻/错误，至多一个关联失败及commit三态；原Go cause保因。 |
| Caller / actor | C02-F32;C06-F03;C00-F04;C00-F05 Controller.ReconcileControllerRecovery（整轮纯补账后）。 |
| Calls | C23-F12;C06-F01;C01-F12;C01-F02 |
| State / side effect | 一次原SQLite WithTx只SET cycle_uplink/cycle_downlink=0，不读旧值整行覆写、不改history/usage.received_at或watermarks。无用量是合法no-op且保Usage null；已有Client缺B策略仍可提交，随后原F12真实eligibility失败，不补默认策略。提交后F12从当前cycle/policy/now/全部Binding重算，同Node owner沿当前A/最近B执行；空目标不称已执行，partial/unknown/失败保中心提交和每Node事实，不回滚/重放。真实payload依次resetting→synchronizing→completed/reset_failed/sync_failed/cancelled/unknown；progress固定0。结果持久化沿WithoutCancel+5秒，runner保原终态。旧queued/running启动只分类failed/unknown，已确认true及sync保留；无admission不能执行持久旧payload。只复用单Dispatcher并在SSH/DB关闭前排空。 自动每Client同一次原WithTx内先取得写权/原GetTx核身份，再读当时plan/due-progress，只处理晚于已成功边界的latest一次；cycle两列/last-next/commit/usage_present/未记录sync一起提交，任一后段失败全回滚。Usage缺行保持null但进度成功、已有零行true；orphan身份保留history但非候选，原Node A/raw/history/lifetime/水位/source全部保持。manual不移动自动进度，F11和各reset沿成功写提交顺序、迟报delta留新当前cycle。每轮先中央短事务全体再F12，个别失败继续；原F12读当时当前限制，空/disabled/offline与partial未知保真实事实。按exact Client/plan/boundary条件收据，旧结果不盖新边界，普通F12不写旧cycle；记录失败保已commit及未确认，重开旧无收据为unknown，不重清或重放F12。进程cancel观察和有限收尾后wait，先于解绑/SSH/caller DB close；不创建auto Task/队列/outbox/retry/cache。 Controller恢复先完成所有Node纯贡献尝试，随后直接调用本原CheckClientCycles，再对恢复中心真实Client执行F12；恢复备份cycle权威不改原latest算法，Start后原Run继续。 #2160只扩共享Next/LatestDue有限kind：首UTC自身为首界，日/周保原时刻，月以原首日夹末后恢复；多遗漏只最新一次、同界/回拨不清新量。原一秒cadence、当前身份候选、cycle/progress/pending事务与事务外exact receipt保持，不按Node/Binding/enabled/expiry/Usage过滤。 #2168 manual/due原F12可登记独立最近尝试；Task与exact Client/plan/boundary历史仍各自持久，普通后续成功不补写失败/unknown。 |
| Result / debug | 原Task日志只含opaque task_id；领域安全结果只含目标/本次提交和原F12安全逐Node事实，error_code固定；Go cause保因但不写payload，不输出stdin/stdout/config/认证。 自动诊断固定phase=reset/sync/receipt和安全code，不把未持久失败冒已记录；成功进度和最近失败分开，不写原cause/raw stdout/秘密到safeDTO。 普通尝试安全记录错误由F12独立诊断，不冒Node执行失败；最近已成功登记尝试的完整合同与最小生产材料见 docs/pm/PM10/workers/client-sync-readback.md；不是当前执行保证。 |
| Minimal verification | #1829 PM独立验证真实Controller/migrations/SQLite/F11/HTTP202/Task→周期提交→当前F12/SSH/CLI/UDS/Agent/官方Xray，B耗尽拒绝→reset后新连接可用、disabled仍拒、离线目标保中心提交与其他Node事实；history/watermarks/原时间/A/raw保持、迟报/duplicate、缺用量/真实零/缺策略/SQL与结果持久失败、取消/旧任务不重放，真实嵌入SPA显式POST/手动Task/账本刷新和失败保编辑。服务管理命令隔离宿主；未重跑旧VM或全历史矩阵，详见 docs/pm/PM10/workers/client-b-reset.md。 本题#2050的实际实现、同库F11/manual/due顺序、后段真实SQLite失败回滚/收据未知、正常Controller嵌入SPA与原F12/认证SSH/CLI/UDS/Agent/官方Core新连接、派工前不同Heron173秒输入/新DB-key和同key新进程-browser纯读证明取 docs/pm/PM10/workers/client-b-auto-cycle.md#pm独立验收与产品收口；原accepted矩阵按未变provider版本复用。 #2160已通过shared日周月边界/短月恢复/纳秒与fixed兼容、原A/B真实SQLite后段回滚/迟报/重复/重开、正常两页和官方Core。PM派前不同Ibis literal/新DB-key独立亲验A离线/B正常cadence、当次收据、四纯GET/26表差量归因、真读错恢复/六控件、同key新PID与原calendar载体；原失败和范围见[日历合同](../pm/PM10/workers/calendar-auto-cycle.md#pm-独立验收与产品收口)。旧完整恢复/WARP矩阵按未变版本复用。 本题 #2168 的跨独立F12/真实SQLite次序、原业务cause与登记/完成SQL错误分工、正常生产材料及独立亲验入口：docs/pm/PM10/workers/client-sync-readback.md。 |
| Paths | internal/controller/traffic/reset_client.go;internal/controller/store/traffic/reset_client.go;internal/controller/traffic/client_cycle.go;internal/controller/traffic/schedule_client_cycles.go;internal/controller/store/traffic/client_cycle.go;internal/contracts/trafficpolicy/calendar_cycle.go;internal/contracts/trafficpolicy/calendar_cycle_test.go |
| Worker task | docs/pm/PM10/workers/client-b-reset.md;docs/pm/PM10/workers/client-b-auto-cycle.md;docs/pm/PM14/workers/controller-recovery.md;docs/pm/PM10/workers/calendar-auto-cycle.md;docs/pm/PM10/workers/client-sync-readback.md |


## C23-F09 — `BuildTrafficPolicy(ctx, quota, compiled, eligibility, now)`

| Field | Current contract |
|---|---|
| Owner | PM10 / Traffic, Quota & Node Autonomy |
| Kind / points | pure_or_adapter / 2 |
| Responsibility | 生成节点 A 与最近用户 B 资格的匹配文档，消费同次 compiled artifact 最终身份/成员/协议。#1464 已交四字段 `BuildCollectionPolicy` 采集投影；#1494 已交 `BuildTrafficPolicy(ctx,quota,compiled,reader,now)`，经现有 PM07 Bundle/Node 存取直接消费，不计完整 F09 两点或独立资格下发。 |
| Input | 显式NodeQuotaPolicy（caller GetNodeQuota）与同次已持久NodeRevision.Frozen.Compiled，ctx/now/真实ClientEligibilityService reader。非空NodeID同一；每个不同compiled ClientID用同一now读一次B，不回读最新C09-F08/Draft/Binding、不重编译/反推Core JSON。 #2143同次CompiledNode的ServiceIdentities/RelayOutbounds及InboundBinding.ServiceIDs，service不进入普通Client资格输入。 |
| Output | TrafficPolicyDocument普通完整七字段，或带可信Relay来源的严格九字段：原mode及普通Client/inbound/outbound三maps原序，显式A bytes、普通Client资格/原因/可空到期和inbound成员；九字段再带成对非null service_identities/relay_outbounds及合法service_ids。服务不成为普通Client/B，只继承Node/入站A；拒绝普通用户仍保成员，A=0原样透传。旧四字段collection输出保持，完整读侧拒四字段。 #2299 保编译 native Protocol，明确 sing-box 来源的临时 matched scope 才接纳 hysteria2；未限定/Xray 原 hysteria 与严格旧四/七/九字段合法及非法值域保持，scope 不入 wire/schema/持久策略。 |
| Caller / actor | C19-F01 |
| Calls | C23-F12 |
| State / side effect | #1494纯组装并从真实F12已交只读服务取资格，不读写持久状态，不补默认、重编译、复制B账本或改Draft/usage/applied；不加事务/rollback。 本题冻结：原matched Bundle B是配置种子；独立已收F12在Node effective reader/安装前覆盖对应Client种子，raw Bundle不变。F09 getter不会自动同步，后到冻结资格不覆盖最新独立消息；新Push报告实际effective F05结果。 显式A入口后，raw Bundle的node_quota_bytes/node_usage_mode也仅为匹配种子；Node曾成功接收独立A时优先读该A/mode，未接时才用合法raw种子。结构/maps/成员仍由本次Bundle决定，raw原字节与验证保留；本纯builder不触发独立A保存。 服务只继承Node/入站A，B资格/账本只普通Client；同一编译JSON/maps配对，拒残缺/未知/重复或不匹配服务来源。 |
| Result / debug | 缺 A 由 GetNodeQuota 保原 NotFound；F09 错 Node/mode/maps/成员、reader 缺 B/错误或结果 ID 错配均零文档/具体 cause。完整策略七字段 strict encode/decode，旧四字段显式 Apply/store/采集仍可用但不能冒称完整限制；Bundle 阶段失败 nil。 |
| Minimal verification | #1464 四字段固定验收保留。#1494 PM 固定 head ff8354cc 已验收真实 Controller/Node 生产迁移 SQLite：显式 A/B/两 Node 贡献、持久 Draft/Client/Binding→一次 CompileFrozen/CreateRevision→真实资格→F09→PM07 Bundle→wire/Inspect/Extract→Apply/单例重开；核三 mode、原序 maps/成员/协议、A bytes 含 0、B 纳秒到期/拒绝仍在，重复成员仅一次 B read；错误零文档/nil Bundle/保 cause，旧四字段显式 Apply/store/采集可用而新完整读侧失败。不计完整 F09/Prepare/Push/Apply/执行。 #2299 同一 .18 编译/稳定身份与独立持久 revision/真实A/B，原 protocol invalid→原七字段 Bundle，Node .8 实际候选官校和拒绝证据；不计正式Push或执行。 |


## C23-F10 — `ExplainUnavailable(UnavailabilityInput)`

| Field | Current contract |
|---|---|
| Owner | PM10 / Traffic, Quota & Node Autonomy |
| Kind / points | pure_or_adapter / 2 |
| Responsibility | 纯组合当前限制和独立运行事实的安全原因。 |
| Input | 调用方已读的普通安全 Binding/中心 B-A/关联后 Node 运行值；不接 repository/SSH/readiness。 |
| Output | []Reason{code,path?,message}；已知阻断与缺/未知事实分开。 |
| Caller / actor | C24-F01 |
| Calls | — |
| State / side effect | 纯函数；无 DB/SSH/telemetry import、C01-F36/readiness、cache 或写入；不读或执行策略、不同层值不覆盖，不把 null/unknown 当 false/零或 applied。 |
| Result / debug | UI 精确阻断层级与待同步/未确认原因；不泄原 transport/raw/身份，不造资格或执行。 |
| Minimal verification | 调用方真实 provider/runtime 投影及 unknown/false、所选入站组、多 Client、安全原因反证见 docs/pm/PM15/workers/static-links.md。 |
| Implementation paths | internal/controller/traffic/explain_unavailable.go; internal/controller/traffic/explain_unavailable_test.go |
| Worker task | docs/pm/PM15/workers/static-links.md |


## C23-F11 — `IngestClientContributions(snapshot)`

| Field | Current contract |
|---|---|
| Owner | PM10 / Traffic, Quota & Node Autonomy |
| Kind / points | service / 3 |
| Responsibility | 原同tx保存Node+Client方向lifetime高水位与全局B usage，并追加本次真实正新增及原来源/时间；只计新量。成功后coordinator对snapshot distinct ClientID（含重复/迟报）事务外调用原F12，失败保已入账和逐目标事实。F11/manual/due仍按成功写提交顺序，迟报进入当前cycle。 |
| Input | 原共享 TrafficContributionSnapshot；仅 Clients 的 nodeID+ScopeID、directional lifetime、Source/逐行UpdatedAt入账，caller负责外层成功traffic段及真实目标/request匹配。 生产coordinator沿原snapshot.Clients distinct ID，含零新增/迟报；不按Updates筛选。 与新central fixed cycle共用原Controller DB，source时间不用于reset分桶。 Node恢复显式可缺recovery载体含restore_id/包SHA256/S0/H/前段依据，真实scope原值不变。 |
| Output | 生产coordinator返回(GlobalUsageUpdate{Ingested,Contribution,ClientResults},error)：入账失败零结果；提交后同步失败保入账结果/逐Client逐Node事实/cause。原repository仍返回ContributionIngestResult/error，原接口/事务保留；显式恢复时水位是贡献坐标，真实Node累计另保。 普通提交后F12结果不补写automatic cycle receipt。 |
| Caller / actor | C22-F04 Controller.ReconcileControllerRecovery（直接纯repository）。 C27-F04（纯repository补账与建立一次恢复坐标）。 |
| Calls | C23-F12;C01-F02 |
| State / side effect | 原输入接受范围、signature/ContributionIngestResult、高水位算法、ReceivedAt在WithTx前采集位置和事务边界保持。原Clients正新增分支在同一个C01-F02事务追加client_contribution_history事件，至少一方向正才记、另一真实0保留；空/首次双零/重复/旧报不造事件或刷新旧来源。不按当前身份/Binding/资格/readiness过滤，不从lifetime/raw回填。history/usage/watermark/commit任一后段失败全部回滚、零结果/cause、无F12；成功后F12失败保已提交ledger/history。event_id稳定、received_at及source_updated_at固定宽度UTC九位；它们不是Node流量发生/commit/reset归属时刻。manual/due不写不清历史，仍只清cycle；duplicate的F12不改旧automatic receipt，无outbox/补偿重试或新writer。 Controller.ReconcileControllerRecovery整轮直接调用本原ContributionRepository，纯入账不附带F12；全部Node尝试完后再由caller原周期/F12。normal coordinator的逐Node提交后F12保持；max水位/正delta/history同tx及duplicate0不复制不改写。 Node正常恢复caller在原pollMu独占窗口先纯F11处理可证明贡献，再一次建立Node持久恢复依据。存在合法显式依据时只将client方向投影为E=S+(H−S0)，沿原正增量/同一usage-watermark-history事务提交；无依据沿原坐标。不改实测counter/cycle/raw或另建账本，较旧Controller纯F11可消费可信当前Node自描述依据；重复/迟到仍不回退或重扣。 #2168只由提交后原F12登记独立最近尝试，原F11高水位/usage/history事务与错误分工不变；记录失败不回滚已入账事实。 |
| Result / debug | 原入账/后续sync诊断保持，history失败保原SQL cause与安全phase；ReceivedAt仍为原F11中央接收时间，非commit/Node发生时刻。原正新增与F12结果分列，不作cycle收据writer。 普通尝试安全记录错误由F12独立诊断，不冒Node执行失败；最近已成功登记尝试的完整合同与最小生产材料见 docs/pm/PM10/workers/client-sync-readback.md；不是当前执行保证。 |
| Implementation paths | internal/controller/traffic/contributions.go;internal/controller/store/traffic/contributions.go;migrations/controller/traffic/migrations.go;internal/controller/traffic/ingest_and_sync.go;internal/controller/traffic/client_contribution_history.go;internal/controller/store/traffic/client_contribution_history.go;internal/controller/store/traffic/client_contribution_history_test.go |
| Minimal verification | 生产双Node关键路径与PM固定head独立验收见[唯一任务](../pm/PM10/workers/client-eligibility-sync.md#执行与交付证据)；Controller同库默认polling、真实SSH/CLI/UDS、独立NodeDB/Agent/官方Core/Stats/F05与新连接。服务管理命令隔离真实Core，非宿主systemd/Bootstrap；不重跑历史完整矩阵。 本题#2050的实际实现、同库F11/manual/due顺序、后段真实SQLite失败回滚/收据未知、正常Controller嵌入SPA与原F12/认证SSH/CLI/UDS/Agent/官方Core新连接、派工前不同Heron173秒输入/新DB-key和同key新进程-browser纯读证明取 docs/pm/PM10/workers/client-b-auto-cycle.md#pm独立验收与产品收口；原accepted矩阵按未变provider版本复用。 中央B正入账历史的同tx/范围/真实分页、正常Controller与独立Statistics、新DB-key预选输入和PM本人生产亲验材料见 docs/pm/PM10/workers/client-b-history.md；不从raw回填，未改Core/Apply/F12矩阵按原版本复用。 本题 #2168 的跨独立F12/真实SQLite次序、原业务cause与登记/完成SQL错误分工、正常生产材料及独立亲验入口：docs/pm/PM10/workers/client-sync-readback.md。 |
| Worker task | docs/pm/PM10/workers/client-eligibility-sync.md;docs/pm/PM10/workers/client-b-auto-cycle.md;docs/pm/PM10/workers/client-b-history.md;docs/pm/PM14/workers/controller-recovery.md;docs/pm/PM14/workers/node-recovery.md;docs/pm/PM10/workers/client-sync-readback.md |
| Paths | internal/controller/traffic/contributions.go;internal/controller/store/traffic/contributions.go;migrations/controller/traffic/migrations.go;internal/controller/traffic/ingest_and_sync.go;internal/controller/traffic/client_contribution_history.go;internal/controller/store/traffic/client_contribution_history.go;internal/controller/store/traffic/client_contribution_history_test.go;internal/controller/store/traffic/node_restore.go;internal/controller/store/traffic/node_restore_test.go;internal/contracts/traffic/snapshot.go |

## C23-F12 — `SyncClientEligibility(clientID)`

| Field | Current contract |
|---|---|
| Owner | PM10 / Traffic, Quota & Node Autonomy |
| Kind / points | service / 3 |
| Responsibility | 保既有纯B资格判定；完整Sync由中心当前B→全部当前Binding候选→C05-F04 Run→CLI/UDS→同owner持久资格→当前source真实F01/F05→逐Node事实。getter caller不自动触发SSH。 自动central reset与manual/setter/F11消费同一当前限制语义；本原provider不拥有automatic receipt历史。 统一在原公开F12登记并完成每Client最近成功登记尝试，四个生产构造显式接本代同库recorder；纯getter不登记。 |
| Input | 原GetClientEligibility(ctx,clientID,now)只读输入不变。新增SyncClientEligibility(ctx,clientID)，内部取当前time.Now()：现B reader和C09-F07全部当前Binding候选（含disabled/空关联）；静态xnode traffic eligibility apply --json+stdin精确node_id/client_id/policy_id/eligible/reason/expires_at。 C23-F08自动cycle成功事务结束后同样消费此原接口，读取调用时当前B/ledger/now。 同库ClientSyncRecorder仅保本次实际资格/完整distinct候选与唯一中心attempt；原Node wire无attempt字段。 |
| Output | 原(ClientEligibility,error) getter不变；新增(ClientEligibilitySyncResult,error)含内容标识及每target Node的可空received safe data/transport error。保存、适用、当前F05 Complete、partial/error/未知分开，任一目标失败保其余事实。 自动caller仅将那一次实际safe返回关联自己的cycle，不把空nodes/保存/exit0合成全部已执行。 原返回和业务cause不变；独立安全记录诊断不改为Node失败，有限历史由C23-F05纯读。 已管 sing-box 管理 .22 的同目标失败回执保真实 saved、unknown/unavailable/accounting 和空执行/恢复。 |
| Caller / actor | C23-F03;C23-F08;C23-F09;C23-F11;C24-F01;C23-F05 Controller.ReconcileControllerRecovery（整轮纯贡献及周期后）。 C27-F04（仅当前资格getter）。 |
| Calls | C09-F07;C23-F05;C05-F04 |
| State / side effect | #1482已交NewClientEligibilityService(policy,ledger).GetClientEligibility：先读真实policy再读真实ledger，各一次、无跨读取事务或写入。缺policy保NotFound/sql.ErrNoRows；缺Usage按当前周期0；QuotaBytes=0不可用；now等于或晚于ExpiresAt已到期。只用CycleUplink/CycleDownlink与全局policy，不读lifetime、水位、Binding.Enabled、节点A；不生成默认policy、第二账本、synced/enforced/applied。本能力接通完整Sync：JSON内容ID仅关联不排序；每次duplicate仍重算/触达，不按id缓存成功。当前cycle B/既有policy语义不变，水位不选目标，SSH在F11事务外；非零Run保有效失败stdout，校Node/Client/内容ID/envelope后按实际data判事实。中心cancel保已得到和未完成目标的真实结果，不伪空成功。 本目标C23-F03在真实PutClientPolicy成功后消费完整Sync；getter/F09仍只读；#1829 C23-F08在周期提交后也消费完整Sync，不改变本接口。HTTP只投影本次返回的保存/适用/F05及safe transport事实，不新增状态cache。 C24-F01 仅调用原 GetClientEligibility(ctx,id,now) 读侧，缺 policy 不造资格；不调用 Sync、不用 Binding/lifetime/Node A 替代当前 B，不把 getter true 当 Node 已执行。 #2016附属C23-F05只消费本原只读方法：只调GetClientEligibility一次，以本次UTC now保原policy/ledger语义，缺policy由caller映射未知；Sync/F11/Node执行完全保持。 新automatic caller的SSH仍在cycle事务外；B清零不能绕disabled/expiry/B0或Node当前A/最近B/expiry、原blocked/partial/source安全边界。receipt存储只属于F08 exactplan/boundary，普通F11/setter/manual F12不改旧自动结果，不回滚已commitcycle/重清或追加重试/outbox/cache。 Controller恢复的caller在整轮纯F11和原周期检查后读取恢复中心当前身份/Binding/enabled/额度与周期同步；备份后中心修改/manual reset不保留，Node当前配置/累计/source/A/ACME不回滚；offline/partial/unknown保原safe事实，不冒全体成功。 C27-F04在整包成员当前身份/Binding核对和纯贡献补账后，仅消费原GetClientEligibility为全部恢复成员建立本次当前资格，写候选后才首次受限重建；不把本Sync枚举当完整包成员或新reason，不调用普通Sync在旧未过滤业务已启动后补救。 预读后、首条Node命令前按成功登记SQL完成顺序替换每Client一行2018 client_sync_state，未知null/真实空[]分开；结果按exact client+attempt条件写回，后登记未知也不被旧完成覆盖。登记/完成失败保原业务返回与已提交状态，分别诊断原存储cause；无收据仅未知，重开不重放。该中心attempt不排序Node接收或保证当前执行；原Task/cycle/raw互不替代。 |
| Result / debug | 生产Store的CONTROLLER_TRAFFIC_SYNC记录保node_id/client_id/policy_id及保存/适用/执行阶段；getter拒绝原因依次disabled、expired、quota_exhausted，允许reason为空且保可空到期。生产Sync保每Node真实结果与安全transport error，不打印原stdin/stdout/secret/cause；发送或保存不当执行。 自动caller保partial/failed/unavailable/unknown与commit分离，原wire和原safe解析不改。 记录错误独立CONTROLLER_CLIENT_SYNC_RECORD，固定begin/finish和traffic.client_sync_begin_failed/finish_failed；原SQL cause只保内部诊断，公开回包不带原文。 |
| Minimal verification | 生产双Node关键路径与PM固定head独立验收见[唯一任务](../pm/PM10/workers/client-eligibility-sync.md#执行与交付证据)；Controller同库默认polling、真实SSH/CLI/UDS、独立NodeDB/Agent/官方Core/Stats/F05与新连接。服务管理命令隔离真实Core，非宿主systemd/Bootstrap；不重跑历史完整矩阵。 #2016已由PM本人审fixed diff/实际provider并换独立literal、新DB/key亲跑正常Controller/HTTP/embeddedSPA；原Push/SSH/CLI/UDS/Agent/官方Core产生positive raw并由未改默认完整poller持久化，原stdout/BLOB hash相同。同key新process/browser保原观察/接收时间；真实SQLite读500无data、手动恢复及原编辑保持。全部16表schema/columns/rows/BLOB、GET零写零SSH/defaultpoll独立分类，以及相关Go/REST/component/TS/正常build均通过；原输入、来源/hash/实际命令与隔离限制取 docs/pm/PM10/workers/client-observation.md#pm-独立验收与产品收口。 本题#2050的实际实现、同库F11/manual/due顺序、后段真实SQLite失败回滚/收据未知、正常Controller嵌入SPA与原F12/认证SSH/CLI/UDS/Agent/官方Core新连接、派工前不同Heron173秒输入/新DB-key和同key新进程-browser纯读证明取 docs/pm/PM10/workers/client-b-auto-cycle.md#pm独立验收与产品收口；原accepted矩阵按未变provider版本复用。 本题 #2168 的跨独立F12/真实SQLite次序、原业务cause与登记/完成SQL错误分工、正常生产材料及独立亲验入口：docs/pm/PM10/workers/client-sync-readback.md。 |
| Worker task | docs/pm/PM10/workers/client-eligibility-sync.md;docs/pm/PM10/workers/client-b-auto-cycle.md;docs/pm/PM14/workers/controller-recovery.md;docs/pm/PM14/workers/node-recovery.md;docs/pm/PM10/workers/client-sync-readback.md |
| Paths | internal/controller/traffic;internal/controller/traffic/sync_client_eligibility.go;internal/contracts/trafficpolicy/eligibility.go;internal/controller/traffic/client_sync.go;internal/controller/store/traffic/client_sync.go;migrations/controller/traffic/client_sync_test.go |

## C24-F01 — `BuildClientEndpoints(ctx, request)`

| Field | Current contract |
|---|---|
| Owner | PM15 / Reuse, Static Export & Template Repository |
| Kind / points | pure_or_adapter / 2 |
| Responsibility | 一次读取所选真实来源与当前限制，准备连接参数及分层诊断；applied 不以当前身份重编译历史。 |
| Input | ExportRequest：精确client_id、source缺省applied/显式saved_draft、format=raw/base64/xray_json、显式advertised/TLS；raw/base64保持同Node非空不同selection，xray_json恰一个selection与显式local_socks_port整数1..65535（读取前验证）。共享来源见docs/pm/PM15/workers/static-links.md，新格式见 docs/pm/PM15/workers/xray-client-json.md。 #2204 Selection.endpoint_source省略或manual保持显式host/SNI；hostname_binding明确从所选source取两值，请求手填host/server_name为空/省略，原advertised.port仍明确1..65535，pin仍独立输入。 |
| Output | PreparedEndpoints：所选最终 compiled endpoint/原源认证及 source、当前身份变化、Binding、中心 B/A、独立 Node runtime 的安全诊断和各自 read_at；不是全域原子快照。 |
| Caller / actor | C24-F09 |
| Calls | C09-F07;C23-F10;C01-F12;C10-F06;C23-F12;C23-F01;C22-F03 |
| State / side effect | 只读；applied 经 C10-F06 附属 ReadAppliedExportSource 读原 GetTx/LastAppliedRevision/GetRevision，saved_draft 一次 CompileFrozen且标 unapplied。当前 Client/F07/B/A 和 C22-F03 薄观察各读一次，不初始化 Draft、不写 revision/身份/Binding/ledger/policy/snapshot/Task，不 Push/reset/同步或缓存。原成员认证取 patch 后 compiled；当前身份只比较、当前 Binding/B 真限制独立生效，A/运行未知不造执行。完整 runtime 需同 Node/revision/core、有效窗口与所选入站组关联，已知 false/来源冲突不被中心 B=true 覆盖。 安全已知中心/Node A quota-mode或Client B eligible-reason-expires_at不同只给typed待同步warning；unknown/source_mismatch/缺事实不比较，不自动同步或覆盖独立限制。 #2056由app注入原链给逐入口执行器，固定applied/native唯一selection，不改变本合同；GET卡片/选择不调用本链。 #2204 binding模式只从同一次Frozen.Draft的同inbound_id取advertised_address/TLS.ServerName，同时沿该Frozen.Compiled的final/member认证和原限制；缺绑定/非TLS（含final被raw_patch改安全）blocked/null artifact，无当前Draft/UI/hostname/Profile fallback。原renderer/高级unsupported/raw/Base64/native/ZIP字节保持，不删配置凑文件。 #2271/#2291 按所选 Frozen 的 Core 类型读取实际普通 sing-box VLESS 的 listen_port 和 users.name/uuid；沿同源稳定入站、成员、当前 Binding/资格。支持原普通 native TLS 恰 enabled=true、绝对 certificate_path/key_path，无 transport（RAW）、原可无损 path-only ws 或 service-name-only grpc（其它 transport+TLS 拒绝）；hostname_binding 在同一 Frozen.Draft 取地址/SNI并核实际同一已准备好的 native TLS final；不借当前 Draft 或其他来源、不给节点文件作为客户端信任、其他形态仍明确拒绝。 #2298 普通 sing-box HY2 只认同次实际 native type=hysteria2、listen_port、必需普通 TLS/60s、users.name/password；按同次 ClientID/CoreEmail 选原 HY2Auth，保当前 Binding/资格与原端点来源。 |
| Result / debug | source/recorded_at/read_at、identity_changed_since_source、当前 Binding/B/A 与 Node observed_at 分开；缺/错源、unsupported、运行 unknown/冲突给安全 typed reasons，不回显 raw/服务端 key/当前新认证。 |
| Minimal verification | 本次必要生产 HTTP/embedded SPA、同一下载文件和固定真实客户端消费及来源反证见 docs/pm/PM15/workers/static-links.md；不扩历史完整矩阵。 #2056公共seam/真实双入口/Task/纯读/重开及发行证据见 docs/pm/PM09/workers/node-health-probe.md。 #2204正常明确消费、immutable applied/new saved隔离、旧manual/port/原Blob与最低失败材料见 docs/pm/PM12/workers/hostname-binding.md。 #2296 正常同源两身份选定 Binding、manual/hostname_binding、三格式与 no_applied_revision 不变，[独立验证JSON](https://github.com/wcyws/xui/releases/download/controller-2273-dual-core.16/ws-tls-verification.json)。 #2297 同源选定 Binding、manual/hostname_binding、三格式及原 no_applied_revision，[独立验证JSON](https://github.com/wcyws/xui/releases/download/controller-2273-dual-core.17/grpc-tls-verification.json)。 #2298 同次实际三格式、手填及 hostname_binding，[独立验证JSON](https://github.com/wcyws/xui/releases/download/controller-2273-dual-core.18/hy2-verification.json)。 |
| Implementation paths | internal/controller/export/endpoints.go; internal/controller/export/types.go; internal/controller/export/static_integration_test.go; internal/controller/export/singbox_client.go |
| Worker task | docs/pm/PM15/workers/static-links.md;docs/pm/PM09/workers/node-health-probe.md;docs/pm/PM12/workers/hostname-binding.md; docs/pm/PM07/workers/sing-box-2271.md |


## C24-F02 — `BuildVLESSShareLink(endpoint, client)`

| Field | Current contract |
|---|---|
| Owner | PM15 / Reuse, Static Export & Template Repository |
| Kind / points | pure_or_adapter / 2 |
| Responsibility | 生成实际可表达的 VLESS RAW/WS/gRPC/XHTTP 静态 URI，保持源身份与有效 final 参数。 |
| Input | 所选patch后最终VLESS compiled endpoint及其settings.decryption/有效method-network-config、源成员认证与显式advertised/TLS；只从本次final派生公开参数，不以Draft/其他revision/当前Client覆盖源。 |
| Output | VLESS URI（仅公开client encryption）或typed unsupported reason及准确最终compiled字段path；server私钥/seed/原decryption、下载流及无关身份不出结果。 |
| Caller / actor | C24-F04 |
| Calls | — |
| State / side effect | 纯渲染；final decryption恰none→encryption=none，有效mlkem768x25519plus按固定官方解析保native/xorpub/random与实际认证顺序，32-byte X25519 private派生public、64-byte ML-KEM768 seed派生1184-byte encapsulation key；用官方0rtt/default client padding，不复制server seconds/响应padding。无效或不可表示源准确compiled.inbounds[i].settings.decryption的unsupported_parameter，所有格式artifact=null、不降级none。有效 method/network/config 取 Core 优先级，raw/tcp/WS/gRPC/XHTTP、源 UUID、per-client flow 优先否则最终 settings.flow，空 flow；vision 仅 RAW TLS/REALITY；TLS 显式 SNI/fp=chrome/有序普通 ALPN/可选单叶 pin。REALITY 从最终 32byte X25519 privateKey 派生 pbk，显式 SNI/sid 属于最终候选，min/max 容纳 pinned Xray26.7.28。userinfo/query/fragment 各一次 RFC3986 编解码，空格 %20、字面 +/%/Unicode 保真；无法完整表达的传输、mask、握手参数给精确 unsupported，不丢字段/改认证。 WS host/path、gRPC serviceName/authority/multiMode 按真实消费者表达；gRPC 本地调优取客户端 Config，不要求服务器相等。XHTTP extra 替换外层高级字段后只保外层 host/path/mode，公开字段 lossless JSON 表达；TrimEx 改值、有效 headers/downloadSettings/未知字段等精准 unsupported。 #2271/#2281/#2288 普通 sing-box VLESS 从同次所选 Frozen 的 native member.uuid 与入站 transport 生成无 TLS 的 URI；无 transport 为原 type=tcp，path-only WebSocket 为 type=ws 与原 literal path；普通 gRPC 为 type=grpc、mode=gun 与原非空 serviceName（空值沿原省略语义）。前导 / 在固定 Xray 方法语义不同、首尾空白被既有链接消费者 TrimEx 改值，原 URI→JSON 三格式精确 native transport.service_name unsupported_parameter；其他不支持形态/字段按原行诊断无 URI/附件，不降级 RAW。#2291 接合法普通 RAW TLS native 形态：无 transport、tls 恰 enabled=true 与既有绝对 certificate_path/key_path；F01守卫，F02 复用原 tlsQuery 输出 security=tls/type=tcp/encryption=none、显式同源 SNI/fp=chrome、可选单叶 pcs。缺名沿原诊断、SNI 首尾空白因固定 URI 消费 TrimEx 精确 selection.tls.server_name unsupported，不裁剪，不自造信任；片外 native TLS 精确字段拒绝，不降无 TLS。固定 Xray26.11.9 无显式 pin 时按默认内置 CA bundle 与服务器名验证；私有 CA/系统信任由客户端另行明确配置。原显式单叶 pin 的匹配是独立信任（不再要求 CA/名称均通过），错 pin 拒绝；不自动补 pin、useSystemCA、allowInsecure 或任何信任/证书文件，不输出服务端 证书/私钥路径。 #2296 原普通 path-only WS+TLS 从同一次 final/member 复用原 transportQuery 与 TLS query，同一 type=ws/path、security=tls、SNI/fp 和原显式可选 pcs；不增信任、字段或 source，当版 gRPC TLS/其它不兼容仍拒绝，不降明文。 #2297 普通 service-name-only grpc+TLS 同次 final/member 复用原 transportQuery/TLS query，type=grpc/mode=gun、原 serviceName（空省略）、security=tls/SNI/fp/显式可选 pcs；前导 / 或首尾空白仍不可无损导出，保原信任/资格、不降明文。 |
| Result / debug | 保留源UUID、有效端口/transport/TLS/REALITY及VLESS Encryption公开参数和精准unsupported；只从所选final派生，不输出server key/seed/原decryption或完整StreamSettings。XHTTP effective extra、TrimEx及gRPC本地调优仍取原唯一合同。 |
| Minimal verification | WS/gRPC/XHTTP 下载同行经固定 v2rayN7.25.4 原 Resolve→InitApp/真实 Config/ContextBuilder/Generator→Xray26.7.28 三 marker、extra 优先级/TrimEx/once decode/precise unsupported 见 docs/pm/PM15/workers/vless-transport-links.md；RAW/TLS/REALITY 原证明见 docs/pm/PM15/workers/static-links.md。 新增final两认证类型/三mode/有序key、精确unsupported与无secret、applied X/saved Y及原native Blob两固定官方Core真实marker/错public负控/同DB-key重开，PM派前不同输入和完整native oracle见docs/pm/PM15/workers/vless-encryption-export.md。 #2296 真实三格式同源下载及固定客户端实际加密访问，[独立验证JSON](https://github.com/wcyws/xui/releases/download/controller-2273-dual-core.16/ws-tls-verification.json)。 #2297 三格式同源下载及固定客户端实际 TLS/h2 与服务名/信任，[独立验证JSON](https://github.com/wcyws/xui/releases/download/controller-2273-dual-core.17/grpc-tls-verification.json)。 |
| Implementation paths | internal/controller/export/vless.go; internal/controller/export/vless_transport.go; internal/controller/export/vless_transport_test.go; internal/controller/export/static_integration_test.go; internal/controller/export/vless_encryption.go; internal/controller/export/vless_encryption_test.go |
| Worker task | docs/pm/PM15/workers/vless-encryption-export.md; docs/pm/PM15/workers/vless-tcp-sudoku-native.md; docs/pm/PM07/workers/sing-box-2271.md |


## C24-F03 — `BuildHysteria2ShareLink(endpoint, client)`

| Field | Current contract |
|---|---|
| Owner | PM15 / Reuse, Static Export & Template Repository |
| Kind / points | pure_or_adapter / 2 |
| Responsibility | 生成官方 Hysteria 指定消费者能完整恢复的 HY2/TLS 静态 URI。 |
| Input | 所选 patch 后最终 HY2 compiled endpoint、源完整 HY2Auth 与显式 advertised/TLS；不是 UUID/stat/transport auth。 |
| Output | hysteria2 URI 或 typed unsupported reason（含最终 compiled 字段 path）。 |
| Caller / actor | C24-F04 |
| Calls | — |
| State / side effect | 纯渲染；最终 version2/TLS h3、完整源 auth、显式 SNI/insecure=0、可选单叶 SHA256 hex pin；正常 CA/SNI 校验仍需成立。无 mask 或恰一个标准 UDP Salamander，password 原样至少4 UTF8 bytes、packetSize absent/0、无其他设置；不 TrimSpace。userinfo/query/fragment 各一次 RFC3986 编解码，%41/保留字符/Unicode/首尾空格保真。GECKO packetSize/custom ALPN/多 mask/非空 quicParams 等未验证表达子集给精确 unsupported，不称 Core 不支持。 #2298 普通 sing-box native hysteria2 的原所选 password 和普通 TLS/端点，经原 HY2 URI 投影 h3/insecure=0/显式 SNI/可选 pinSHA256；原官方客户端正常 CA/SNI 及可选附加 pin 保持，不由 Node 文件推出信任。 |
| Result / debug | 仅保留官方 app/v2.13.0 parser/client 可完整恢复的字段，其余精准 unsupported；pin 不替代 CA 信任，不自动 insecure=1，不改 auth/PSK 兼容其他消费者。 |
| Minimal verification | 同一下载行作为官方 Hysteria app/v2.13.0 server: URI 经 Config/client 访问 marker，核原 auth/PSK/%/空格/Unicode/pin/obfs 与拒绝反证；额外私有 CA 信任披露见 docs/pm/PM15/workers/static-links.md。 #2298 实际普通 Hysteria2 URI 固定官方 app/v2.13.0 消费正反，[独立验证JSON](https://github.com/wcyws/xui/releases/download/controller-2273-dual-core.18/hy2-verification.json)。 |
| Implementation paths | internal/controller/export/hysteria2.go; internal/controller/export/static_integration_test.go |
| Worker task | docs/pm/PM15/workers/static-links.md |


## C24-F04 — `ExportRawLinks(preparedEndpoints)`

| Field | Current contract |
|---|---|
| Owner | PM15 / Reuse, Static Export & Template Repository |
| Kind / points | service / 3 |
| Responsibility | 按选择原顺序每行一个 URI；VLESS RAW/WS/gRPC/XHTTP 与 HY2 使用同次 raw artifact。 |
| Input | C24-F01 同次 PreparedEndpoints，已含最终源参数及分层限制；不再展开来源。 |
| Output | RenderedResult{rows,artifact}；所有所选 exportable 时同次 UTF8 raw artifact，否则 artifact=null，无 partial 文件。 |
| Caller / actor | C24-F05;C24-F09;C24-F06 |
| Calls | C24-F02;C24-F03 |
| State / side effect | 纯渲染，仅调用 F02/F03；不读 provider/F01。UTF8/LF、末尾恰一个 LF、无 BOM/Base64/JSON/ZIP，filename=xui-links.txt、media_type=text/plain; charset=utf-8；任一 blocked/unsupported 不给 partial artifact。 #2298 同次实际 sing-box Protocol=hysteria2 走原 F03；旧 Xray hysteria、原格式失败/整份 artifact 规则保持。 |
| Result / debug | 同次 rows/URI/content 来源一致；不生成长期订阅 URL 或附加身份。 |
| Minimal verification | 正常 Clients/HTTP 同一三行 Blob 经固定原 v2rayN 完整生成/Xray marker及 precise unsupported/no partial 见 docs/pm/PM15/workers/vless-transport-links.md；原 source/身份/HY2 证明见 docs/pm/PM15/workers/static-links.md，不重跑 accepted 矩阵。 |
| Implementation paths | internal/controller/export/static.go; internal/controller/export/static_integration_test.go |
| Worker task | docs/pm/PM15/workers/vless-transport-links.md;docs/pm/PM15/workers/hy2-gecko-native.md; docs/pm/PM15/workers/vless-tcp-sudoku-native.md |


## C24-F05 — `ExportBase64(preparedEndpoints)`

| Field | Current contract |
|---|---|
| Owner | PM15 / Reuse, Static Export & Template Repository |
| Kind / points | service / 3 |
| Responsibility | 将原 F04 完整 URI 列表封装为 Base64 静态订阅文件，保持原 rows 与失败边界。 |
| Input | F09 一次 F01 准备的 preparedEndpoints；与原 raw 相同 source/身份/限制/最终 URI 合同，不再次读取来源。 |
| Output | ExportResult{rows,artifact}；rows 保原 URI/诊断，artifact 为 xui-subscription-base64.txt、text/plain; charset=utf-8、RFC4648 padded Base64 编码的原完整 UTF8/LF 列表；无外层 BOM/折行/末 LF，原 null 保 null。 |
| Caller / actor | C24-F09 |
| Calls | C24-F04 |
| State / side effect | 只调用原 C24-F04 一次并包装其完整 artifact.content，解码等于原顺序及末 LF；不逐行重渲染、不 F01/DB/SSH/编译/写入/cache/前端编码。blocked/unsupported 保 rows 与 artifact=null，mandatory error 保原 cause/零结果；不启动订阅 server。 |
| Result / debug | 保原 rows/reasons 和 error cause；Base64 仅文件编码，不新增身份或信任。 |
| Minimal verification | 相关Go/HTTP与原format组件回归已通过；PM独立新fixture核正常Clients同Blob完整文本直接原AddBatchServers、导入自然退出后真实SQLite两Profile、持久VLESS原生成链/Xray marker及runner退出0；完整字节/null/mandatory零结果、format双向迟到/失效和原REST条件保持见 docs/pm/PM15/workers/subscription-file-import.md，不重跑#1978/#1980 accepted完整矩阵。 |
| Implementation paths | internal/controller/export/base64.go; internal/controller/export/base64_test.go |
| Worker task | docs/pm/PM15/workers/subscription-file-import.md |


## C24-F06 — `ExportXrayClientJSON(preparedEndpoints, localSOCKSPort)`

| Field | Current contract |
|---|---|
| Owner | PM15 / Reuse, Static Export & Template Repository |
| Kind / points | service / 3 |
| Responsibility | 把同次唯一PreparedEndpoint表达为完整Xray客户端文件：原标准URI分支保持，GECKO/Sudoku直接读取其final/member和原TLS参数；不绕source/身份/资格成功边界。; #2214从同次PreparedEndpoint直接构建VLESS单TCP Sudoku完整native，原VLESS守卫/公开参数private helper保留，不新Function边；#2222直接复用原VLESS公开参数与四个private helper/encoder，有限source-derived类型/长度/纯uint64校验后保原mask，不增加Core解释器 #2226直接复用hysteria2Query/xrayClientParameters/encoder与共享有限校验，UDP壳保完整原值，不引Core解释器。 #2228/#2232 直接复用同次 PreparedEndpoint、hysteria2Query/公开参数、既有三叶及薄 mkcp 叶校验和 encoder 表达 HY2 单 mkcp/有序 UDP；只增加叶和单项分派，DNS 字节 pack 适配固定 MPL-2.0 源码，不新建 provider/Function 边或动态包解释器。 #2230 多 TCP VLESS 直接复用原公开参数、两类叶检查与 encoder。 |
| Input | F09同次F01准备的唯一selected PreparedEndpoint和显式local_socks_port整数1..65535；final/member及同Frozen.Draft元数据、原资格已准备，不再读来源。完整native见docs/pm/PM15/workers/xray-client-json.md与docs/pm/PM15/workers/hy2-gecko-native.md及docs/pm/PM15/workers/hy2-sudoku-native.md。；#2222同次VLESS单TCP header-custom完整authored finalmask，合同见docs/pm/PM15/workers/vless-tcp-header-custom-native.md #2226同次HY2 final单UDP header-custom与两个显式version、原TLS/h3，完整合同见docs/pm/PM15/workers/hy2-udp-header-custom-native.md。 #2228/#2232 仅取同次 HY2 final 的完整 UDP 数组：单项 mkcp-legacy 以及 Salamander/GECKO、header-custom、Sudoku、mkcp-legacy 四叶的合法有序组合，保重复和多层 standalone。固定版 Sudoku 在末位；mkcp 是 UDP 数据包封装，沿两个显式 HY2 version 与原 TLS/h3。 #2230 同次 VLESS final 有多项 TCP 且含 Sudoku/header-custom 时，读取完整数组逐项校验。 |
| Output | ExportResult{rows,artifact}：保同source/历史身份/资格安全诊断；旧标准URI保原值，合法GECKO/Sudoku/header-custom native可uri=null并说明standard_uri_unavailable。成功仍xui-xray-client.json/application/json、完整单SOCKS/单proxy；业务blocked/格式unsupported仍artifact=null。; VLESS单TCP Sudoku可exportable、URI=null+standard_uri_unavailable、完整authored finalmask.tcp数组/十字段/alias/null/uint32及单SOCKS/唯一proxy文件；#2222完整三数组/八TCPItem字段/17表达原值保留，成功URI-null/standard_uri_unavailable，原单SOCKS/唯一proxy文件 #2226保原finalmask.udp完整单数组/settings、mode空或prefix或standalone、client/server有序单数组、七UDPItem字段/17表达、null/presence/精确uint64；原单SOCKS/唯一hysteria proxy，合法URI-null/standard_uri_unavailable。 #2228/#2232 合格 HY2 单 mkcp/UDP 组合返回完整原序、重复和原值的 native JSON，含 settings 的存在性/null/原 header/value、大小写/UTF8/数字。URI=null 与 standard_uri_unavailable 指向 finalmask.udp；原单 SOCKS/唯一 hysteria proxy 文件不变。坏成员/字段与 Sudoku 非末位定位实际 .udp[j] 路径，artifact=null。 #2230 VLESS 合格组合保完整 finalmask.tcp 原序、重复、settings 的存在性和 null、alias 与数字原值，URI=null。坏项按实际下标和字段给 unsupported_parameter，artifact=null。 |
| Caller / actor | C24-F09 |
| Calls | C24-F04 |
| State / side effect | 原不带TCP Sudoku/header-custom的标准VLESS和可表达标准HY2调用F04一次投影同次URI；GECKO仅从同次私有PreparedEndpoint经共用HY2/TLS参数读取构建native，不先清F04 unsupported或业务blocked理由。GECKO仅同级单UDP Salamander、原password和有效正packetSize整数/数字或范围字符串1..2048，Core范围左右排序而输出原值，URI=null并明确standard_uri_unavailable。raw/Base64标准URI不支持GECKO仍保持；原final历史member认证、同Frozen.Draft显式端点及Binding/B/A/runtime限制不变。原标准VLESS encryption消费原F04公开参数，lossless extra/完整auth/PSK和原transport/TLS/REALITY/flow保持。一个127.0.0.1 SOCKS noauth/UDP inbound与唯一selected proxy；HY2 settings.version/address/port与streamSettings.hysteriaSettings.version/auth原层次，leaf pin命中先于CA/SNI、无pin正常CA/SNI，不输出allowInsecure或server key/证书/masquerade。不加routing/DNS/direct/block/模板或F01/DB/SSH/Compile/第二身份/通用URI importer。#2056 app消费者只取同次artifact，不要求URI；GET卡片/选择不调用本链。 #2211 同级单UDP Sudoku直接表达原settings；十个字段、canonical/alias、缺省/null和0..4294967295 uint32原值保留。仅按固定Core实际JSON类型、ASCII模式及生效custom pattern校验；不把大小写/空白/alias precedence或Core padding修整写回，不套Salamander密码长度。native成功URI=null；raw/Base64仍精准unsupported/null，不放宽其他mask/TLS或原业务限制。; #2214只读同次prepared，native Sudoku直接复用原VLESS公开private helper/原HY2 Sudoku pure校验，成品不归一化；标准分支仍F04，无新F01/DB/SSH/Compile/身份；#2222仅单TCP header-custom及既有RAW/WS/gRPC/非H3 XHTTP的原security/flow子集，UDP/QUIC/multiple和固定XHTTP TLS恰[h3]精准unsupported。八字段/17表达只保固定Core类型/长度与纯uint64常量事实、literal测长，不模拟transform/random/capture动态bytes、不重写值；clients/servers递归端点metadata精准拒绝，errors-only合法metadata保持。source/历史final认证、同Frozen端点、Binding/B/A/runtime、原blocked与raw/Base64拒绝均保持，无新增provider/Function边 #2226单UDP header-custom仅校验固定Core类型/长度/纯uint64事实；client捕获长度向server fallback，非TCP二维序列；UDP matcher无地址context，实际选中metadata递归拒绝，未选null/空保留。原mode/七字段/17表达/null/顺序/精确数字不重写，不计算动态bytes；原HY2两个version/TLS/h3、历史auth/同Frozen端点/当前Binding/B/A/runtime与raw/Base64限制保持，standalone非强制header认证，无新provider/Function边。 #2228/#2232 格式资格及原来源/限制允许时如实输出，动态匹配由固定 Core 执行。mkcp settings 仅 header/value；缺省/null 保原值，空 header/value 为 original，空 header/非空 value 为 AES，六 header 不 trim、只作大小写匹配。DNS 仅按固定256-byte构造资格拒失败/越界 value，内部默认不写回；其他五 header 的 value 保留。原数组顺序/重复/null/数字/UTF8不重写，不增加 mKCP transport/URI/默认/身份源；raw/Base64 拒绝、历史 auth/同 Frozen 端点、当前 Binding/B/A/runtime、blocked 与 mandatory 零结果保持。 #2230 VLESS TCP Sudoku 任意位置，HY2 UDP Sudoku 仍由原末位规则判定。有效 UDP/QUIC 与固定 XHTTP TLS 恰 ALPN=[h3] 沿原守卫。格式资格依原来源与叶检查，动态握手由 Core 执行。 #2291 普通 sing-box RAW TLS 直接消费同次原 F04 URI→xrayClientParameters，network=raw/security=tls、同所选认证及端点、serverName/fingerprint、原显式 pcs→pinnedPeerCertSha256；未加新源/格式映射或信任。固定 Xray26.11.9 无显式 pin 时按默认内置 CA bundle 与服务器名验证；私有 CA/系统信任由客户端另行明确配置。原显式单叶 pin 的匹配是独立信任（不再要求 CA/名称均通过），错 pin 拒绝；不自动补 pin、useSystemCA、allowInsecure 或任何信任/证书文件，不输出服务端 证书/私钥路径。 #2296 普通 path-only WS+TLS 复用相同 F04 URI→原 xrayClientParameters，network=ws/wsSettings.path、security=tls/原 tlsSettings 和同一选中认证，保原信任及不支持语义。 #2297 原同次 F04 URI→xrayClientParameters 映射 network=grpc、grpcSettings.multiMode=false、原 serviceName（空不默认）/tlsSettings 与选定认证，不新增来源或信任。 #2298 同次 sing-box 普通 HY2 的原 F04 URI→原 Xray protocol=hysteria/settings.version=2/hysteriaSettings.auth 与 h3/TLS，显式 pin 独立信任，缺 pin 原 CA/name；不新增信任/来源。 |
| Result / debug | 同次PreparedEndpoint的完整native映射；旧URI分支保持，GECKO保final password/packetSize原UTF8及数值或范围字符串。保source/auth/endpoint/reasons，不泄server key/证书路径，native leaf pin与官方HY2 URI信任分开。; 单项及组合沿各自边界，UDP/QUIC、固定 XHTTP TLS 恰 [h3] 及叶字段错误精准 unsupported，不升blocked状态；header-custom错误保精确字段路径；clients/servers递归端点metadata精准unsupported，errors-only合法metadata不由握手限制拒绝 #2226及当前叶检查对有效TCP/QUIC、未知UDP叶及实际选中递归metadata精准unsupported；null/空metadata未选该kind时不误拒，错误保实际compiled字段/下标，不能提升known blocked。 #2228/#2232 标准 URI 不可用定位 finalmask.udp；mkcp 未知叶/字段、字段类型、未知 header 或固定 DNS 字节构造失败定位实际 udp[j].type/settings/header/value，不改原行原因或提升 known blocked。 #2230 组合的 standard_uri_unavailable 指向 finalmask.tcp。类型失败指向实际 tcp[j].type，settings 失败保具体路径及既有行原因。 |
| Minimal verification | 真实SQLite/HTTP/REST/dialog回归已覆盖一次F01/F04、端口/单选读取前拒绝、applied/saved/限制/unsupported/mandatory零结果；十个native分支由固定Core实际config-test。PM独立新p2正常Clients完整preview/原Blob直接Xray26.7.28运行VLESS/HY2两marker退出0，auth/PSK/int64/false/0/null保持；不重跑旧accepted矩阵，见 docs/pm/PM15/workers/xray-client-json.md。 #2056公共seam/真实双入口/Task/纯读/重开及发行证据见 docs/pm/PM09/workers/node-health-probe.md。 #2171原native公开encryption、正常Clients同Blob直接两固定Core真实消费及applied/saved来源隔离的独立新输入证明见docs/pm/PM15/workers/vless-encryption-export.md。 GECKO native已由PM派前不同Bamboo input-v2/expected新p1亲验正常Save/同库重开/Compile/显式Push/原Blob/固定Core双向载荷与错PSK拒绝恢复、applied X/Save-only Y、业务blocked/raw-Base64和ZIP原字节；两Go包含query-only与source/observation一次、两Dialog/TypeScript/正常build通过。最小材料、原件及本地bridge准确限制只取docs/pm/PM15/workers/hy2-gecko-native.md；旧标准URI/native证明保持原范围。 #2211 单UDP Sudoku完整FinalMask十字段/alias/null/uint32原值、同source一次/SQL query_only与原Clients Blob/ZIP由Worker Acer及PM不同预封Willow正常Save-重开Compile-显式Push applied-固定Core双向/仅错PSK拒绝/原Blob恢复分别取证；完整退出值与旧unknown限制见docs/pm/PM15/workers/hy2-sudoku-native.md。; VLESSSudoku三组全值/transport-security-flow/精确排除守卫；真实providers applied-vs-saved/identity/Binding-B-A-runtime零写、同次ZIP/mixed；PM3457同f38完整WS-TLS-ASCII九步与r3有效独核按版复用；#2222真实provider/当前资格/source隔离/零写与同次ZIP直接检查通过，Worker Pine RAW/TLS和PM不同预封Ilex WS/TLS正常Save-重开Compile-显式Push applied-原Blob固定Core双向、两向仅错header拒绝/原文件恢复、Save-only Y及ZIP第二Client原文件消费分别取证；精确源、材料和未测组合见docs/pm/PM15/workers/vless-tcp-header-custom-native.md #2226 fixed f10dbe52公共seam/真实provider focused0，W Alder和PM不同预封Rowan完整正常Save/重开/14字段Compile/单Push/原Blob-Core/有限负控恢复/source/两Client原ZIP分别通过；standalone只证本例窗口，精确原件及未完生命周期见docs/pm/PM15/workers/hy2-udp-header-custom-native.md。 #2228 原 SQLite 有序 UDP 与 Sudoku 非末位拒绝、Lichen/PM 独立 Garnet 正常 Save/重开/Compile/Push/原 Blob/两 Client ZIP/错序恢复及 source 资格，仍只属 docs/pm/PM15/workers/hy2-udp-mask-chain-native.md 的既有范围。#2232 定向真实 SQLite/HTTP RED→GREEN 核 mkcp 单项/组合原值与重复、DNS 字节边界、applied/saved 历史身份、当前资格、精确坏字段、ZIP 原 bytes/整包 null、query_only；PM 两 Go 包通过。PM 独立 r3 完成 X/Y 正常 Save/同 DB-key 新 Controller-profile回读、两完整14字段 Compile、单 POST/原 preview/Blob、同次两 Client ZIP原字节；固定官方 Core 消费原 Blob及ZIP第二原文件完整双向，AES 单错值零marker/恢复原Blob后双向及Y/资格通过。r2原curl28已据固定Core blocked target定位本人测试marker allow缺项，原件/封存保持。唯一W完整delivered且尚未accepted；PM从94c4d687自构建的一次VM23真实SSH/CLI bootstrap/Agent/systemd、显式单Push六阶段succeeded/applied及Node/Core revision身份、原applied Blob/同次ZIP第二原文件完整双向、AES唯一错值/原Blob恢复、Save-only Y/历史applied X/当前资格均经事前v5全量独审通过。1519源/五binary、九组21原canonical/auth/SSH/unit精确归回、八远端/三Controller进程退出及端口释放另核；VM23已由SUP亲核接回writer=null、稳定SUP保管；完整normal/PM最终产品review合格。PM负责原PR正常合并与唯一W验收，SUP核完整PM交付并接受PM，实际PR/Role状态取原Issue/消息箱。证据与边界见 docs/pm/PM15/workers/hy2-mkcp-legacy-native.md。 #2230 真实 SQLite 公共入口 RED→GREEN 核原序、重复、原值与精准坏项。PM 精确头 71e97dd2 独立 WS/TLS 用原 Blob、ZIP 第二项、错序和原文件恢复验证固定 Core。证据见 docs/pm/PM15/workers/vless-tcp-mask-chain-native.md。 #2296 固定 26.11.9 实际下载 JSON 与固定 1.14.4 生产 native 连接/信任/路径正反，[独立验证JSON](https://github.com/wcyws/xui/releases/download/controller-2273-dual-core.16/ws-tls-verification.json)。 #2297 固定 Xray 26.11.9 实际下载原 JSON 与固定 1.14.4 生产 native 真实 TLS/h2 连接，[独立验证JSON](https://github.com/wcyws/xui/releases/download/controller-2273-dual-core.17/grpc-tls-verification.json)。 #2298 固定 Xray26.11.9 直接消费同次下载 JSON 真实请求，[独立验证JSON](https://github.com/wcyws/xui/releases/download/controller-2273-dual-core.18/hy2-verification.json)。 |
| Implementation paths | internal/controller/export/xray_client.go; internal/controller/export/xray_client_test.go; internal/controller/export/static_integration_test.go; internal/controller/export/hysteria2_sudoku_native.go; internal/controller/export/hysteria2_sudoku_native_test.go; internal/controller/export/vless_sudoku_native.go; internal/controller/export/vless_sudoku_native_test.go; tools/vless-tcp-sudoku-proof/; internal/controller/export/vless_header_custom_native.go; internal/controller/export/vless_header_custom_native_test.go; tools/vless-tcp-header-custom-proof/; internal/controller/export/hysteria2_header_custom_native.go; internal/controller/export/hysteria2_header_custom_native_test.go; tools/hy2-udp-header-custom-proof/; internal/controller/export/hysteria2_mask_chain_native.go; tools/hy2-udp-mask-chain-proof/; internal/controller/export/vless_tcp_mask_chain_native.go; tools/vless-tcp-mask-chain-proof/; internal/controller/export/hysteria2_mkcp_legacy_native.go; internal/controller/export/hysteria2_mkcp_legacy_native_test.go; tools/hy2-mkcp-legacy-proof/ |
| Worker task | docs/pm/PM15/workers/xray-client-json.md;docs/pm/PM09/workers/node-health-probe.md;docs/pm/PM15/workers/vless-encryption-export.md;docs/pm/PM15/workers/hy2-gecko-native.md;docs/pm/PM15/workers/hy2-sudoku-native.md; docs/pm/PM15/workers/vless-tcp-sudoku-native.md; docs/pm/PM15/workers/vless-tcp-header-custom-native.md; docs/pm/PM15/workers/hy2-udp-header-custom-native.md; docs/pm/PM15/workers/hy2-udp-mask-chain-native.md; docs/pm/PM15/workers/vless-tcp-mask-chain-native.md; docs/pm/PM15/workers/hy2-mkcp-legacy-native.md |


## C24-F07 — `ExportAllClients(ctx, ExportAllClientsRequest) (ExportAllClientsResult,error)`

| Field | Current contract |
|---|---|
| Owner | PM15 / Reuse, Static Export & Template Repository |
| Kind / points | service / 3 |
| Responsibility | 组合显式不同Client原静态导出，返回逐项完整原结果及同次完整ZIP。 |
| Input | ExportAllClientsRequest{clients:[]ExportRequest}：非空、精确client_id唯一；每项复用原source/三format/同Node不同selection，native恰一连接及显式local_socks_port整数1..65535；全部原validation在provider读取前完成。 |
| Output | ExportAllClientsResult{clients:[{client_id,entry_name:string&#124;null,result:原完整ExportResult}],artifact:ZIP&#124;null}；ZIP为xui-all-clients.zip/application/zip/encoding=base64/content标准padded Base64；entry为client-%04d/原固定filename，逐项原UTF8content字节。; #2214同次VLESS单TCP Sudoku native URI-null/artifact及两Client原ZIP；mixed raw unsupported任一缺artifact整ZIP-null；#2222单TCP header-custom沿同次完整native artifact/URI-null消费，raw/Base64 unsupported与mixed整ZIP-null保持 #2226 HY2单UDP header-custom同次完整native可URI-null；原raw/Base64 unsupported/artifact-null及mixed整ZIP-null保持。 #2228/#2232 两 Client 的合格 HY2 单 mkcp/有序 UDP native 文件保完整 header/value、顺序/重复/null/原值，以各自同次 content 字节入原 ZIP；URI=null 不阻止有效 artifact，任一缺项仍整 ZIP=null。 #2230 VLESS 有序 TCP native 两 Client 的同次完整文件各以原 content 字节入 ZIP，URI=null 可用。 |
| Caller / actor | C02-F55 |
| Calls | C24-F09 |
| State / side effect | #1986实现与PM独立新p2亲验已通过；按序每项原F09一次，不直接F01/复制renderer或共享Node source。各read_at独立非原子快照，逐项原result保持；任一selected blocked/unsupported全ZIP null但仍取全部诊断，mandatory保cause/零整体结果无partial。GECKO/Sudoku native成功的uri=null不阻止ZIP，仅依据同次原artifact；标准内存ZIP写原artifact.content字节，Close成功后发布；无写入/初始化/Save/Push/同步/cache/第二身份源/持久URL。完整合同见 docs/pm/PM15/workers/all-clients-export.md。; #2214复用原结果/文件消费，无新请求/DTO/编码/默认/内层重建；source/身份/当前资格保持；#2222复用原PreparedEndpoint与文件结果，不新增source/认证/请求或内层生成，全部原限制与无partial保持 #2226沿同次原source/历史auth/显式endpoint与当前Binding/B/A/runtime，不增provider/请求/身份/内层生成器；URI-null不等于已运行，原blocked/unsupported/mandatory零partial保持。 #2228/#2232 合法 HY2 单 mkcp/有序 UDP native URI-null 可入原 ZIP，按各 Client 同次 F09/F06 artifact.content，不取新 source/认证或内层重建；任一缺 artifact 仍整包 null 并保逐 Client 原诊断。 #2230 VLESS 组合由各项原 F09/F06 生成，任一项无 artifact 时整体 null，逐 Client 原诊断保留。 |
| Result / debug | EXPORT_ALL_CLIENTS；仅评估与静态下载，逐Client安全原facts/reasons保持，不泄无关身份或冒称已运行。 |
| Minimal verification | #1986已验证：逐项原F09/F01次数/顺序、真实不同Client身份隔离、三格式ZIP原字节/标准Reader、blocked与unsupported全null且完整诊断、mandatory零结果/原cause、读取前集合/native拒绝；正常Controller/SQLite/Push/Clients同次ZIP解出原native真实消费及PM独立新p2见 docs/pm/PM15/workers/all-clients-export.md。 GECKO native已由PM派前不同Bamboo input-v2/expected新p1亲验正常Save/同库重开/Compile/显式Push/原Blob/固定Core双向载荷与错PSK拒绝恢复、applied X/Save-only Y、业务blocked/raw-Base64和ZIP原字节；两Go包含query-only与source/observation一次、两Dialog/TypeScript/正常build通过。最小材料、原件及本地bridge准确限制只取docs/pm/PM15/workers/hy2-gecko-native.md；旧标准URI/native证明保持原范围。 #2211 单UDP Sudoku完整FinalMask十字段/alias/null/uint32原值、同source一次/SQL query_only与原Clients Blob/ZIP由Worker Acer及PM不同预封Willow正常Save-重开Compile-显式Push applied-固定Core双向/仅错PSK拒绝/原Blob恢复分别取证；完整退出值与旧unknown限制见docs/pm/PM15/workers/hy2-sudoku-native.md。; PM3457同f38原Clients完整native预览/Blob、两Client同次ZIP全bytes及mixed对照，既有失效/request-token/HTTP零写不变；#2222真实provider/当前资格/source隔离/零写与同次ZIP直接检查通过，Worker Pine RAW/TLS和PM不同预封Ilex WS/TLS正常Save-重开Compile-显式Push applied-原Blob固定Core双向、两向仅错header拒绝/原文件恢复、Save-only Y及ZIP第二Client原文件消费分别取证；精确源、材料和未测组合见docs/pm/PM15/workers/vless-tcp-header-custom-native.md #2226 fixed f10dbe52公共seam/真实provider focused0，W Alder和PM不同预封Rowan完整正常Save/重开/14字段Compile/单Push/原Blob-Core/有限负控恢复/source/两Client原ZIP分别通过；standalone只证本例窗口，精确原件及未完生命周期见docs/pm/PM15/workers/hy2-udp-header-custom-native.md。 #2228 原 SQLite 有序 UDP 与 Sudoku 非末位拒绝、Lichen/PM 独立 Garnet 正常 Save/重开/Compile/Push/原 Blob/两 Client ZIP/错序恢复及 source 资格，仍只属 docs/pm/PM15/workers/hy2-udp-mask-chain-native.md 的既有范围。#2232 定向真实 SQLite/HTTP RED→GREEN 核 mkcp 单项/组合原值与重复、DNS 字节边界、applied/saved 历史身份、当前资格、精确坏字段、ZIP 原 bytes/整包 null、query_only；PM 两 Go 包通过。PM 独立 r3 完成 X/Y 正常 Save/同 DB-key 新 Controller-profile回读、两完整14字段 Compile、单 POST/原 preview/Blob、同次两 Client ZIP原字节；固定官方 Core 消费原 Blob及ZIP第二原文件完整双向，AES 单错值零marker/恢复原Blob后双向及Y/资格通过。r2原curl28已据固定Core blocked target定位本人测试marker allow缺项，原件/封存保持。唯一W完整delivered且尚未accepted；PM从94c4d687自构建的一次VM23真实SSH/CLI bootstrap/Agent/systemd、显式单Push六阶段succeeded/applied及Node/Core revision身份、原applied Blob/同次ZIP第二原文件完整双向、AES唯一错值/原Blob恢复、Save-only Y/历史applied X/当前资格均经事前v5全量独审通过。1519源/五binary、九组21原canonical/auth/SSH/unit精确归回、八远端/三Controller进程退出及端口释放另核；VM23已由SUP亲核接回writer=null、稳定SUP保管；完整normal/PM最终产品review合格。PM负责原PR正常合并与唯一W验收，SUP核完整PM交付并接受PM，实际PR/Role状态取原Issue/消息箱。证据与边界见 docs/pm/PM15/workers/hy2-mkcp-legacy-native.md。 #2230 PM 独立 WS/TLS 核同次响应两项 ZIP 原字节、第二原文件固定 Core 双向、混合缺项整 ZIP-null。证据见 docs/pm/PM15/workers/vless-tcp-mask-chain-native.md。 |
| Implementation paths | internal/controller/export/all_clients.go; internal/controller/export/all_clients_test.go; internal/controller/export/types.go; internal/controller/export/static_integration_test.go |
| Worker task | docs/pm/PM15/workers/all-clients-export.md;docs/pm/PM15/workers/hy2-gecko-native.md;docs/pm/PM15/workers/hy2-sudoku-native.md; docs/pm/PM15/workers/vless-tcp-sudoku-native.md; docs/pm/PM15/workers/vless-tcp-header-custom-native.md; docs/pm/PM15/workers/hy2-udp-header-custom-native.md; docs/pm/PM15/workers/hy2-udp-mask-chain-native.md; docs/pm/PM15/workers/vless-tcp-mask-chain-native.md; docs/pm/PM15/workers/hy2-mkcp-legacy-native.md |



## C24-F08 — `PreviewExport(renderedResult)`

| Field | Current contract |
|---|---|
| Owner | PM15 / Reuse, Static Export & Template Repository |
| Kind / points | pure_or_adapter / 2 |
| Responsibility | 将已经生成的结果投影给 UI，预览与下载保持同一份内容。 |
| Input | F04/F05/F06 已生成的 ExportResult；不重新读取任何来源/provider，不解码或重生成原文件。 |
| Output | 同源preview rows/原标准URI或GECKO/Sudoku/header-custom native可空URI/分层诊断与同次raw/Base64/native JSON artifact；完整native内容直接预览及Blob，不另编码下载。; #2214单Client已生成的VLESS单TCP Sudoku native URI-null/artifact原样投影，供F07消费；集合及整ZIP-null由F07负责；#2222单TCP header-custom沿同次完整native artifact/URI-null消费，raw/Base64 unsupported与mixed整ZIP-null保持 #2226 HY2单UDP header-custom同次完整native可URI-null；原raw/Base64 unsupported/artifact-null及mixed整ZIP-null保持。 #2228/#2232 同次 HY2 单 mkcp/有序 UDP native 原 content 直接供完整预览和 Blob，行 URI 可为 null；precise unsupported/blocked 与 artifact=null 保原结果。 #2230 VLESS 有序 TCP native 保同次完整 content 与 URI-null，供原预览、Blob 和集合消费。 |
| Caller / actor | C24-F09 |
| Calls | — |
| State / side effect | 纯结果投影，calls 为空；不 F01、不读 DB/SSH、不再次生成文件或改变所选格式、不保存长期 URL。; #2214复用原结果/文件消费，无新请求/DTO/编码/默认/内层重建；source/身份/当前资格保持；#2222复用原PreparedEndpoint与文件结果，不新增source/认证/请求或内层生成，全部原限制与无partial保持 #2226沿同次原source/历史auth/显式endpoint与当前Binding/B/A/runtime，不增provider/请求/身份/内层生成器；URI-null不等于已运行，原blocked/unsupported/mandatory零partial保持。 #2228/#2232 原纯投影消费 HY2 单 mkcp/有序 UDP 的同次完整 artifact/source/资格诊断；不再次生成、读来源或将 Core 启动解释为已应用。 #2230 纯投影原 VLESS 组合 artifact、来源和资格诊断。 |
| Result / debug | 原 recorded_at/read_at/observed_at 与 unknown/false/unapplied 保持，不伪运行确认。 |
| Minimal verification | 原raw/Base64同结果证明保持；F06结果不变投影、native完整preview/原Blob/无第二POST和格式/端口迟到失效回归已通过，PM独立新p2真实SPA同文件两marker已核，见 docs/pm/PM15/workers/xray-client-json.md。 GECKO native已由PM派前不同Bamboo input-v2/expected新p1亲验正常Save/同库重开/Compile/显式Push/原Blob/固定Core双向载荷与错PSK拒绝恢复、applied X/Save-only Y、业务blocked/raw-Base64和ZIP原字节；两Go包含query-only与source/observation一次、两Dialog/TypeScript/正常build通过。最小材料、原件及本地bridge准确限制只取docs/pm/PM15/workers/hy2-gecko-native.md；旧标准URI/native证明保持原范围。 #2211 单UDP Sudoku完整FinalMask十字段/alias/null/uint32原值、同source一次/SQL query_only与原Clients Blob/ZIP由Worker Acer及PM不同预封Willow正常Save-重开Compile-显式Push applied-固定Core双向/仅错PSK拒绝/原Blob恢复分别取证；完整退出值与旧unknown限制见docs/pm/PM15/workers/hy2-sudoku-native.md。; PM3457同f38原Clients完整native预览/Blob、两Client同次ZIP全bytes及mixed对照，既有失效/request-token/HTTP零写不变；#2222真实provider/当前资格/source隔离/零写与同次ZIP直接检查通过，Worker Pine RAW/TLS和PM不同预封Ilex WS/TLS正常Save-重开Compile-显式Push applied-原Blob固定Core双向、两向仅错header拒绝/原文件恢复、Save-only Y及ZIP第二Client原文件消费分别取证；精确源、材料和未测组合见docs/pm/PM15/workers/vless-tcp-header-custom-native.md #2226 fixed f10dbe52公共seam/真实provider focused0，W Alder和PM不同预封Rowan完整正常Save/重开/14字段Compile/单Push/原Blob-Core/有限负控恢复/source/两Client原ZIP分别通过；standalone只证本例窗口，精确原件及未完生命周期见docs/pm/PM15/workers/hy2-udp-header-custom-native.md。 #2228 原 SQLite 有序 UDP 与 Sudoku 非末位拒绝、Lichen/PM 独立 Garnet 正常 Save/重开/Compile/Push/原 Blob/两 Client ZIP/错序恢复及 source 资格，仍只属 docs/pm/PM15/workers/hy2-udp-mask-chain-native.md 的既有范围。#2232 定向真实 SQLite/HTTP RED→GREEN 核 mkcp 单项/组合原值与重复、DNS 字节边界、applied/saved 历史身份、当前资格、精确坏字段、ZIP 原 bytes/整包 null、query_only；PM 两 Go 包通过。PM 独立 r3 完成 X/Y 正常 Save/同 DB-key 新 Controller-profile回读、两完整14字段 Compile、单 POST/原 preview/Blob、同次两 Client ZIP原字节；固定官方 Core 消费原 Blob及ZIP第二原文件完整双向，AES 单错值零marker/恢复原Blob后双向及Y/资格通过。r2原curl28已据固定Core blocked target定位本人测试marker allow缺项，原件/封存保持。唯一W完整delivered且尚未accepted；PM从94c4d687自构建的一次VM23真实SSH/CLI bootstrap/Agent/systemd、显式单Push六阶段succeeded/applied及Node/Core revision身份、原applied Blob/同次ZIP第二原文件完整双向、AES唯一错值/原Blob恢复、Save-only Y/历史applied X/当前资格均经事前v5全量独审通过。1519源/五binary、九组21原canonical/auth/SSH/unit精确归回、八远端/三Controller进程退出及端口释放另核；VM23已由SUP亲核接回writer=null、稳定SUP保管；完整normal/PM最终产品review合格。PM负责原PR正常合并与唯一W验收，SUP核完整PM交付并接受PM，实际PR/Role状态取原Issue/消息箱。证据与边界见 docs/pm/PM15/workers/hy2-mkcp-legacy-native.md。 #2230 PM 精确头独验核单次原响应、预览和 Blob 字节一致。证据见 docs/pm/PM15/workers/vless-tcp-mask-chain-native.md。 |
| Implementation paths | internal/controller/export/static.go; internal/controller/export/static_integration_test.go |
| Worker task | docs/pm/PM15/workers/xray-client-json.md;docs/pm/PM15/workers/hy2-gecko-native.md;docs/pm/PM15/workers/hy2-sudoku-native.md; docs/pm/PM15/workers/vless-tcp-sudoku-native.md; docs/pm/PM15/workers/vless-tcp-header-custom-native.md; docs/pm/PM15/workers/hy2-udp-header-custom-native.md; docs/pm/PM15/workers/hy2-udp-mask-chain-native.md; docs/pm/PM15/workers/vless-tcp-mask-chain-native.md; docs/pm/PM15/workers/hy2-mkcp-legacy-native.md |


## C24-F09 — `ExportStaticSubscription(ctx, request) (ExportResult, error)`

| Field | Current contract |
|---|---|
| Owner | PM15 / Reuse, Static Export & Template Repository |
| Kind / points | orchestrator / 5 |
| Responsibility | 统一静态raw/Base64与单连接Xray JSON格式分发，复用一次来源与当前限制准备。 |
| Input | ExportRequest：精确client_id、source缺省applied/显式saved_draft、format=raw/base64/xray_json；原同Node非空不同selection及显式endpoint/TLS保持，xray_json仅一个selection且显式local_socks_port整数1..65535。 #2204 Selection.endpoint_source省略或manual保持显式host/SNI；hostname_binding明确从所选source取两值，请求手填host/server_name为空/省略，原advertised.port仍明确1..65535，pin仍独立输入。 |
| Output | ExportResult{rows,artifact}；安全source/endpoint/历史identity/Binding/中心B-A/Node runtime与typed reasons；原标准URI保值，GECKO/Sudoku/header-custom native成功uri可null，原同次raw/Base64/native artifact。; #2214 VLESS单TCP Sudoku native同次完整artifact可URI-null；raw/Base64 unsupported/null仍由原格式范围决定；#2222单TCP header-custom沿同次完整native artifact/URI-null消费，raw/Base64 unsupported与mixed整ZIP-null保持 #2226 HY2单UDP header-custom同次完整native可URI-null；原raw/Base64 unsupported/artifact-null及mixed整ZIP-null保持。 #2228/#2232 合格 HY2 单 mkcp/有序 UDP 的同次完整 native artifact 可 URI=null，保原 header/value/顺序/重复/null/数字；坏字段定位实际 compiled UDP 成员，raw/Base64 仍 unsupported/artifact=null。 #2230 同次合格 VLESS 有序 TCP 组合 native 可 URI=null，坏项定位编译数组实际成员。raw/Base64 仍 unsupported 且 artifact=null。 |
| Caller / actor | C02-F55;C24-F07;C22-F08 |
| Calls | C24-F08;C24-F04;C24-F01;C24-F05;C24-F06 |
| State / side effect | 一次F01准备，raw原F04，base64经F05调用原F04一次包装，xray_json经F06表达同次PreparedEndpoint：原标准URI分支仍F04一次，GECKO、Sudoku、header-custom 的已支持 native 分支直接取其 final/member 与原公开信任参数，URI 可为 null；不清unsupported或blocked理由，最后F08同结果。默认applied原不可变源，saved_draft标未应用；任一限制/unsupported artifact=null，无partial。无写入/初始化/Push/同步/cache/重复source，mandatory provider失败保cause/零结果，optional observation原safe unknown。 #2056由app注入原链给逐入口执行器，固定applied/native唯一selection，不改变本合同；GET卡片/选择不调用本链。 #2204 binding模式只从同一次Frozen.Draft的同inbound_id取advertised_address/TLS.ServerName，同时沿该Frozen.Compiled的final/member认证和原限制；缺绑定/非TLS（含final被raw_patch改安全）blocked/null artifact，无当前Draft/UI/hostname/Profile fallback。原renderer/高级unsupported/raw/Base64/native/ZIP字节保持，不删配置凑文件。; #2214验证后唯一F01准备并交原F06，未新增source/生成器/写入或改变原因；#2222复用原PreparedEndpoint与文件结果，不新增source/认证/请求或内层生成，全部原限制与无partial保持 #2226沿同次原source/历史auth/显式endpoint与当前Binding/B/A/runtime，不增provider/请求/身份/内层生成器；URI-null不等于已运行，原blocked/unsupported/mandatory零partial保持。 #2228/#2232 HY2 单 mkcp/有序 UDP 沿同一次 F01/F06/F08，无新 provider/Compile/身份/保存；applied 历史 final/member/同 Frozen.Draft、saved_draft unapplied 与当前 Binding/B/A/runtime 分别取原事实，mandatory cause/零结果与 optional safe unknown 保持。 #2230 VLESS 有序 TCP 组合沿唯一 F01 准备和原 F06/F08。applied 历史身份、saved_draft unapplied 与当前资格独立判定。 |
| Result / debug | EXPORT_STATIC；ok 仅评估完成，exportable 不等于已运行；保持各层事实、时间和精准 safe reasons。 |
| Minimal verification | 原raw/Base64与#1978/#1980/#1982有效证明复用；native端口/单选读取前拒绝、一次F01/F04、applied/saved/限制/mandatory零结果、同artifact与真实HTTP/SPA原Blob固定Core两marker均已通过，PM独立新p2原runner退出0，见 docs/pm/PM15/workers/xray-client-json.md。 #2056公共seam/真实双入口/Task/纯读/重开及发行证据见 docs/pm/PM09/workers/node-health-probe.md。 #2204正常明确消费、immutable applied/new saved隔离、旧manual/port/原Blob与最低失败材料见 docs/pm/PM12/workers/hostname-binding.md。 GECKO native已由PM派前不同Bamboo input-v2/expected新p1亲验正常Save/同库重开/Compile/显式Push/原Blob/固定Core双向载荷与错PSK拒绝恢复、applied X/Save-only Y、业务blocked/raw-Base64和ZIP原字节；两Go包含query-only与source/observation一次、两Dialog/TypeScript/正常build通过。最小材料、原件及本地bridge准确限制只取docs/pm/PM15/workers/hy2-gecko-native.md；旧标准URI/native证明保持原范围。 #2211 单UDP Sudoku完整FinalMask十字段/alias/null/uint32原值、同source一次/SQL query_only与原Clients Blob/ZIP由Worker Acer及PM不同预封Willow正常Save-重开Compile-显式Push applied-固定Core双向/仅错PSK拒绝/原Blob恢复分别取证；完整退出值与旧unknown限制见docs/pm/PM15/workers/hy2-sudoku-native.md。; 真实保存/应用Frozen与当前identity/Binding/B-A/runtime、零写、native/ZIP/mixed；PM3457同f38完整九步按精确源输入版复用；#2222真实provider/当前资格/source隔离/零写与同次ZIP直接检查通过，Worker Pine RAW/TLS和PM不同预封Ilex WS/TLS正常Save-重开Compile-显式Push applied-原Blob固定Core双向、两向仅错header拒绝/原文件恢复、Save-only Y及ZIP第二Client原文件消费分别取证；精确源、材料和未测组合见docs/pm/PM15/workers/vless-tcp-header-custom-native.md #2226 fixed f10dbe52公共seam/真实provider focused0，W Alder和PM不同预封Rowan完整正常Save/重开/14字段Compile/单Push/原Blob-Core/有限负控恢复/source/两Client原ZIP分别通过；standalone只证本例窗口，精确原件及未完生命周期见docs/pm/PM15/workers/hy2-udp-header-custom-native.md。 #2228 原 SQLite 有序 UDP 与 Sudoku 非末位拒绝、Lichen/PM 独立 Garnet 正常 Save/重开/Compile/Push/原 Blob/两 Client ZIP/错序恢复及 source 资格，仍只属 docs/pm/PM15/workers/hy2-udp-mask-chain-native.md 的既有范围。#2232 定向真实 SQLite/HTTP RED→GREEN 核 mkcp 单项/组合原值与重复、DNS 字节边界、applied/saved 历史身份、当前资格、精确坏字段、ZIP 原 bytes/整包 null、query_only；PM 两 Go 包通过。PM 独立 r3 完成 X/Y 正常 Save/同 DB-key 新 Controller-profile回读、两完整14字段 Compile、单 POST/原 preview/Blob、同次两 Client ZIP原字节；固定官方 Core 消费原 Blob及ZIP第二原文件完整双向，AES 单错值零marker/恢复原Blob后双向及Y/资格通过。r2原curl28已据固定Core blocked target定位本人测试marker allow缺项，原件/封存保持。唯一W完整delivered且尚未accepted；PM从94c4d687自构建的一次VM23真实SSH/CLI bootstrap/Agent/systemd、显式单Push六阶段succeeded/applied及Node/Core revision身份、原applied Blob/同次ZIP第二原文件完整双向、AES唯一错值/原Blob恢复、Save-only Y/历史applied X/当前资格均经事前v5全量独审通过。1519源/五binary、九组21原canonical/auth/SSH/unit精确归回、八远端/三Controller进程退出及端口释放另核；VM23已由SUP亲核接回writer=null、稳定SUP保管；完整normal/PM最终产品review合格。PM负责原PR正常合并与唯一W验收，SUP核完整PM交付并接受PM，实际PR/Role状态取原Issue/消息箱。证据与边界见 docs/pm/PM15/workers/hy2-mkcp-legacy-native.md。 #2230 真实 SQLite query_only 核组合文件、applied/saved 来源和当前资格。PM 精确头正常 Save-only Y 与历史 X 的原 Blob 消费及 Binding 阻断和恢复见 docs/pm/PM15/workers/vless-tcp-mask-chain-native.md。 #2271 草稿 v4 两份原下载文件经官方客户端连接隔离 sing-box 1.14.4 得 HTTP 200，原 applied 无修订时无附件，见 docs/pm/PM07/workers/sing-box-2271.md。 |
| Implementation paths | internal/controller/export/static.go; internal/controller/export/types.go; internal/controller/export/static_integration_test.go |
| Worker task | docs/pm/PM15/workers/xray-client-json.md;docs/pm/PM09/workers/node-health-probe.md;docs/pm/PM12/workers/hostname-binding.md;docs/pm/PM15/workers/hy2-gecko-native.md;docs/pm/PM15/workers/hy2-sudoku-native.md; docs/pm/PM15/workers/vless-tcp-sudoku-native.md; docs/pm/PM15/workers/vless-tcp-header-custom-native.md; docs/pm/PM15/workers/hy2-udp-header-custom-native.md; docs/pm/PM15/workers/hy2-udp-mask-chain-native.md; docs/pm/PM15/workers/vless-tcp-mask-chain-native.md; docs/pm/PM15/workers/hy2-mkcp-legacy-native.md; docs/pm/PM07/workers/sing-box-2271.md |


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
| State / side effect | 仅操作本Function明确职责对应的领域状态或注入依赖；路径ownership见active_module_map。 #2026 C25-F07复用原完整只读SystemInfoReader；原固定五命令读取OS/version/kernel/arch/packages/services，精确systemctl标准展示末行识别仅跳过 To show all installed unit files use 'systemctl list-unit-files'.，完整service rows及其它严格解析/all-or-error保持；结果由相同真实boot_id包围，未完整不冒新系统状态；无Snapshot/IPC/provider字段扩展。 |
| Result / debug | 来自 snapshot 或即时任务 |
| Minimal verification | 按本函数明确行为选择最小验证；无固定单元/集成数量、覆盖率或形式 Gate。 #2026 本题实现与正常System/一次Task-SSH、新boot及完整SystemInfo、有界unknown和同DB-key回看验证入口为 docs/pm/PM13/workers/node-reboot.md；原provider证明保持自身版本边界。 |
| Paths | internal/controller/systemops;internal/controller/systemops/system_info.go;internal/controller/systemops/system_info_test.go |
| Worker task | C25-F01;docs/pm/PM13/workers/node-reboot.md |

## C25-F02 — `RunAptUpdate(ctx, nodeID)`

| Field | Current contract |
|---|---|
| Owner | PM13 / System Operations |
| Kind / points | service / 3 |
| Responsibility | 固定显式apt索引刷新与原Task/共享SSH/持久双流消费；不安装升级重启或修改源/信任。 |
| Input | ctx与精确持久NodeID；不接命令、包名、选项或body/query执行输入 |
| Output | 完整持久queued九字段Task,error；异步结果为本Task安全payload node_id/outcome/可空exit_code/适用error_code与原status/phase/raw0 |
| Caller / actor | C02-F01;C00-F05 |
| Calls | C05-F05;C01-F07;C06-F01;C01-F29;C01-F34;C06-F04;C06-F05 |
| State / side effect | 先核原Node，再用TaskCreator/唯一Dispatcher接受kind=node.apt.update与本进程精确admission；执行用process ctx，固定LC_ALL=C apt-get -q=1 --error-on=any update经共享RunStream一次。阶段apt_running，只有真exit0为completed，known非零保真实code/failed，无退出证据为unknown/null；raw0不造百分比。逐流完整行仅定向移除URI userinfo，合法UTF-8字符边界≤4096bytes经原Feedback追加，非法byte显式\xNN并有system说明；不补造最终汇总历史。结果与末次日志用取消后有界原repo收尾，feedback失败保cause/已提交前缀与真实执行payload，不重试apt。启动只将本kind旧queued/running分类failed/unknown，不重放，已终态保持。原kernel Refresh独立GET；部分索引/warning不推全部新鲜。 |
| Result / debug | source=node.apt.update；真实apt stdout/stderr、固定安全system阶段/结果；不公开凭据或任意SSH诊断 |
| Minimal verification | #2020实际消费者与PM本人新输入/DB-key正常Controller/SPA→真实Debian/SSH→Task/kernel、同库重开和保全证据见 docs/pm/PM13/workers/apt-update.md#pm独立验收与交付。 |
| Paths | internal/controller/systemops/apt_update.go;internal/controller/systemops/apt_output.go;internal/controller/httpapi/systemops/apt_update.go;internal/controller/app/apt_update_production_test.go |
| Worker task | docs/pm/PM13/workers/apt-update.md |


## C25-F03 — `RunSystemUpgrade(ctx, nodeID, mode)`

| Field | Current contract |
|---|---|
| Owner | PM13 / System Operations |
| Kind / points | service / 3 |
| Responsibility | 当前sources/索引下显式普通升级或可能新增/移除依赖的标准dist-upgrade，真实结果沿原Task持久回看。 |
| Input | ctx与exact持久NodeID；mode恰upgrade/dist-upgrade，由正常System明确选择/最终影响确认，无alias/任意apt参数/发行版目标。 |
| Output | 原202 queued九字段Task kind=node.system.upgrade,error；payload node_id/mode/outcome/nullable真实exit_code、before/after完整dpkg四字段观察与UTC、真实changes、nullable reboot_required及needrestart.kernel具名观察/error_code。 |
| Caller / actor | C02-F49;C00-F05 |
| Calls | C05-F05;C01-F07;C06-F01;C06-F04;C06-F05;C01-F29;C01-F34 |
| State / side effect | 原Node.Get/TaskCreator/registry/单Dispatcher挂本进程不可变Node-mode admission，LoadAndDelete一次；执行用process ctx，before真实dpkg观察先保存，再一次标准非交互apt升级，after单次原认证RunStream读取。两模式各固定枚举命令，confold/UCF保用户配置、NEEDRESTART_MODE=list-only；原源/信任/hooks保持，明确禁止隐式索引刷新/autoremove/purge/repair/force/held-downgrade/自动reboot。真实Wait nil/exit0且完整before-after才completed/100，只证本次退出与包变化；真实非0 failed保实际退出与可取得部分after，缺退出或观察缺失unknown，零值不作0。升级双流在原sink→aptOutput UTF8/URI→Feedback source=node.system.upgrade，不补历史；反馈失败保原执行/观察/cause，最后日志/result在runner终态前。可选已装needrestart -b -k -r l只读具名kernel提示，KSTA2/3才reboot_required=true，其余全系统未知/null，无source缺失false或旧pending归因；probe不安装工具、不改原apt结果、不自动重启。Start前原List只分类本kind旧queued/running failed/unknown/process_interrupted，保原退出/完整或部分观察，不从payload恢复授权或重放；取消排空后才关原SSH/DB。完整命令/wire见唯一任务。 |
| Result / debug | upgrade_prepare/upgrade_running/upgrade_observe raw0；退出/包观察/reboot kernel hint分开，unknown不重放，不推所有最新/新boot/Core ready。 |
| Minimal verification | 正常System明确模式/取消零POST/原202Task/认证SSH真实官方包差异及partial/失败/unknown、SQL-GET-SSE-DOM/同DB-key新Controller-browser和旧任务不重放/中心Node保全；输入/oracle/版本/最小受影响检查与PM独立亲验见 docs/pm/PM13/workers/system-upgrade.md。 |
| Paths | internal/controller/systemops/system_upgrade.go;internal/controller/systemops/system_upgrade_test.go;internal/controller/app/system_upgrade_production_test.go;cmd/xpanel-controller/system_upgrade_production_test.go |
| Worker task | docs/pm/PM13/workers/system-upgrade.md |


## C25-F04 — `ListAvailableKernels(nodeID)`

| Field | Current contract |
|---|---|
| Owner | PM13 / System Operations |
| Kind / points | service / 3 |
| Responsibility | 读取 apt 可安装内核。 |
| Input | 节点 |
| Output | []KernelPackage |
| Caller / actor | C02-F50;C25-F05 |
| Calls | C05-F04 |
| State / side effect | 仅操作本Function明确职责对应的领域状态或注入依赖；路径ownership见active_module_map。 #2022被C25-F05在执行apt前读取Debian12/13当前可用列表，精确匹配包名/版本/架构；仍固定只读os-release/apt-cache dumpavail、不创建Task或刷新索引。 |
| Result / debug | Debian 12/13 |
| Minimal verification | 按本函数明确行为选择最小验证；无固定单元/集成数量、覆盖率或形式 Gate。 #2022准确三字段/202、真实apt/dpkg、SQL-SSE-Tasks/同DB-key重开、失败与不重放验证见 docs/pm/PM13/workers/kernel-install.md#pm-独立验收与收口。 |
| Worker task | C25-F04;docs/pm/PM13/workers/kernel-install.md |

## C25-F05 — `InstallKernel(ctx, nodeID, selection)`

| Field | Current contract |
|---|---|
| Owner | PM13 / System Operations |
| Kind / points | service / 3 |
| Responsibility | 显式准确内核包安装的原Task编排、执行前复核、真实apt/dpkg结果和不重放恢复。 |
| Input | 精确持久Node与当前可用数字ABI具体linux-image包{name,version,architecture}；amd64/arm64与native架构匹配，值原样保存 |
| Output | 原queued Task kind=node.kernel.install；持久payload含node_id/package/outcome/真实exit_code或null/真实installed观察/error_code |
| Caller / actor | C02-F51;C00-F05 |
| Calls | C05-F05;C01-F07;C25-F04;C05-F04;C06-F01;C01-F29;C01-F34;C06-F04;C06-F05 |
| State / side effect | 接受前核合法三字段和Node；原Dispatcher admission临界区创建Task并挂不可变一次性内存授权，执行用process ctx，不从payload重建命令。C25-F04复核当前三字段和Debian12/13，固定dpkg native架构检查；准备失败不apt/exit=null。一次共享RunStream执行固定apt-get -q=1 -y --no-remove --no-install-recommends、Pattern-Only=true与Force-Yes/allow-downgrades/allow-change-held-packages/Ignore-Hold=false，只追加单引号准确name:arch=version；仅目标及必要标准依赖/hooks，无升级/卸包/源信任变化/默认切换/重启/修复/重试。真apt0后固定dpkg-query四字段完全匹配installed才installed/100；非零failed保实际exit，无退出unknown/null，确认失败unknown保已知0/观察。原UTF-8/URI逐流处理→Feedback→同库SQL/SSE/Tasks source=node.kernel.install；最后payload/日志尝试在runner终态前，反馈错误上抛，保部分事实。旧queued/running恢复unknown/process_interrupted保已知exit/dpkg事实，不恢复授权或重放；安装不等于运行该内核。 |
| Result / debug | 原Task安全kernel_prepare/kernel_installing/结果和明确source真实双流；原cause上抛，不吞反馈失败 |
| Minimal verification | 按本函数明确行为选择最小验证；无固定单元/集成数量、覆盖率或形式 Gate。 #2022准确三字段/202、真实apt/dpkg、SQL-SSE-Tasks/同DB-key重开、失败与不重放验证见 docs/pm/PM13/workers/kernel-install.md#pm-独立验收与收口。 |
| Paths | internal/controller/systemops/kernel_install.go;internal/controller/systemops/kernel_install_test.go;internal/controller/app/kernel_install_production_test.go |
| Worker task | C25-F05;docs/pm/PM13/workers/kernel-install.md |

## C25-F06 — `GetKernelDefault(ctx,nodeID) / SetDefaultKernel(ctx,nodeID,selection)`

| Field | Current contract |
|---|---|
| Owner | PM13 / System Operations |
| Kind / points | service / 3 |
| Responsibility | 读取实际已安装内核/有效GRUB菜单与默认，显式确认后设置准确持久默认并回读；直接共享SSH，不冒独立Node IPC已实现。 |
| Input | 精确持久Node；GET无body/query；POST required entry_id与当前snapshot两string，来自实际installed/image/current标准GRUB菜单 |
| Output | GET实际KernelDefaultState；POST原202queued九字段Task kind=node.kernel.default；真实修改阶段退出与before/after观察存原payload |
| Caller / actor | C02-F01;C00-F05 |
| Calls | C05-F05;C01-F07;C05-F04;C06-F01;C06-F04;C06-F05;C01-F29;C01-F34 |
| State / side effect | 同原NodeRepo/共享SSH固定只读来源、同TaskRepo/registry/单Dispatcher一次性内存admission。准确full ID与snapshot执行前复核，标准preview/唯一末位具名GRUB_DEFAULT drop-in/update-grub/有效config-menu-env回读；保完整env/next/prev/saved/其它菜单与启动参数，固定默认来源影响明确确认。非0/unknown/partial/回读未知与反馈失败保真实事实，无回滚/repair/retry；旧queued/running恢复分类保已记录exit/观察、不重建授权或重放。设置不等于已重启/运行目标内核。 |
| Result / debug | 原Task安全node.kernel.default system与实际stdout/stderr；kernel_default_<stage>、真实preview/write/generate退出及有效before/after；支持外安全reason、非0/unknown/feedback cause，不据exit0冒set。 |
| Minimal verification | 真实标准数字/title/ID/submenu与两版本准确firmware段、stale/private授权、非0/无exit/回读未确认/反馈失败、真实SQL旧任务事实恢复；Go-Web-REST/正常build；PM独立Bookworm50→47与Worker Debian13正常SPA/原Task/共享SSH、真实只读write2失败及同DBkey重开/full preservation，命令与原件见 docs/pm/PM13/workers/kernel-default.md#worker-交付与-pm-验收。 |
| Paths | internal/controller/systemops/;internal/controller/httpapi/systemops/;internal/controller/systemops/kernel_default.go;internal/controller/systemops/kernel_default_state.go;internal/controller/httpapi/systemops/kernel_default.go |
| Worker task | docs/pm/PM13/workers/kernel-default.md |


## C25-F07 — `RebootNode(ctx, nodeID)`

| Field | Current contract |
|---|---|
| Owner | PM13 / System Operations |
| Kind / points | service / 3 |
| Responsibility | 明确持久Node后接受一次标准OS重启Task；有界只读恢复并确认真实新kernel启动与完整系统状态。 |
| Input | ctx与精确持久NodeID；bodyless/queryless POST无命令/boot/内核/期限输入；本题Debian12/13、Linux/systemd标准reboot。 |
| Output | 原queued九字段Task kind=node.reboot,error；同payload保存node_id/outcome/stage/command_outcome/nullable真实exit_code与before/after boot_id、UTC、完整system_info/error_code。 |
| Caller / actor | C02-F52;C00-F05 |
| Calls | C05-F05;C25-F01;C05-F04;C05-F03;C01-F07;C06-F01;C06-F04;C06-F05;C01-F29;C01-F34 |
| State / side effect | 原Node.Get/TaskCreator/单Dispatcher admission存本进程taskID→精确Node，LoadAndDelete一次，不从payload恢复授权。原C25-F01完整Debian系统info由两次相同boot_id包围，prepare总30秒；一次共享RunStream执行 LC_ALL=C SYSTEMCTL_SKIP_AUTO_KEXEC=1 SYSTEMCTL_SKIP_AUTO_SOFT_REBOOT=1 systemctl --no-ask-password --check-inhibitors=yes reboot，命令总30秒，标准inhibitor/权限拒绝保真非0，缺退出不造0。命令后精确CloseConnection失效旧pool，再原Run只读boot_id，每次≤5秒/间隔2秒/恢复总300秒；不同boot_id且同一个新boot包围完整system_info才rebooted/100，其余0/unknown。缺命令退出可由真实新boot独立确认，但command_outcome仍unknown、exit仍null；已知非0不改成功。原UTF-8/URI双流和安全system经Feedback写同Task/logs，读侧零SSH/零写。退出/重开只分类本kind旧queued/running failed/unknown/process_interrupted，保已有exit/观察/stage/command_outcome，绝不重放；取消和最终持久有界。标准启动安排及认证/host trust保持，无force/repair/改默认/包操作/Ping/NodeIPC，真实kernel独立于next/prev/default，不证明Core业务ready。 |
| Result / debug | source=node.reboot，reboot_prepare/command/recovery/verify/complete；202或exit0仅接受，真非0failed、无退出null/unknown、新boot及同boot完整系统信息才rebooted；不冒Core/config/limit ready。 |
| Minimal verification | 必要focused通过：同kernel新boot、缺exit新boot保null/command unknown、旧boot/不完整info/新boot再变不得成功；已知非0不被外部boot洗成功，prepare/反馈失败零命令，重复/无admission零SSH且不覆原事实，命令后日志/最终落盘保cause。Worker独立Debian13原正常binary/Task经完整磁盘BIOS-GRUB真同kernel新boot及同DB-key回看通过；#2026 PM独立用户VM/Debian12、产品操作前v2/新Node-DBkey正常embedded SPA：原System installed-default52→一次bodyless202 Task/原共享SSH→17.625秒不同真实boot并完整308包/85service、运行52；真实block exit1/无新boot和350秒标准关机延迟在300秒内unknown、后来只读新boot不改旧Task；SQL=GET=SSE=DOM、同key新Controller/四新browser零POST、6旧queued/running保null0或7及观察不重放，全17表/schema/各列行BLOB、Node6表/配置身份账本限制/hostkeys及reboot boot输入保全通过。实际版本/原件/局限见 docs/pm/PM13/workers/node-reboot.md#pm-独立验收与收口；原accepted provider证明不扩大，无Core或Docker部署声明。 |
| Paths | internal/controller/systemops/node_reboot.go;internal/controller/systemops/node_reboot_test.go;internal/controller/app/node_reboot_production_test.go |
| Worker task | docs/pm/PM13/workers/node-reboot.md |

## C25-F08 — `ApplyNetworkTuning(nodeID, preset)`

| Field | Current contract |
|---|---|
| Owner | PM13 / System Operations |
| Kind / points | service / 3 |
| Responsibility | 按明确Node和唯一有限preset只设置三个网络sysctl，准确运行回读后写并回读自有标准sysctl.d文件；真实退出、部分/未知与持久边界沿原Task保存。 |
| Input | 精确Node ID与唯一preset="bbr-fq-tfo"；固定net.core.default_qdisc=fq、net.ipv4.tcp_congestion_control=bbr、net.ipv4.tcp_fastopen=3，账号权限/新连接与持久影响经用户完整确认。 |
| Output | 原queued九字段Task，kind=node.network.tuning、原node_id；原opaque payload保存固定settings、真实before/after sysctl观察、实际runtime exit/null、自有文件前后字节和阶段exit；outcome为queued/applied/failed/partial/unknown。 |
| Caller / actor | C02-F01;C06-F03;C00-F05 |
| Calls | C05-F05;C01-F07;C01-F34;C06-F01;C06-F04;C06-F05;C01-F29 |
| State / side effect | 用户Confirm经原POST202/CreateTask/单Dispatcher登记本进程不可变一次性admission；handler只消费一次，不从payload恢复授权。先只读实际kernel、三个键和自有文件，再一次sysctl -w写三个值；真实非0仍定向读after，只有真实exit0及三值准确才写marked regular /etc/sysctl.d/99-xui-network-tuning.conf并字节回读。现有未标记、symlink或非regular文件失败且保持；不执行sysctl --system、tc replace、改其它配置或网络/Core/Node重启。applied仅证明本次准确runtime和已写持久输入；运行已改变而持久失败为partial，缺退出/观察或断连为unknown，保真实exit/null及已观察事实，不rollback/retry/换preset。before/after各自UTC/source/complete真实，文件absent与不可读在阶段/log区分。原Feedback/TaskRepo保存实际阶段及阶段progress0、node.network.tuning双流/system和最终payload，applied100只为本题三值与自有file证据，最后日志尝试先于runner终态；反馈失败保cause及已观察效果。Start前List只分类本kind旧queued/running为failed/unknown/process_interrupted，保已有preset/exit/观察/日志；构造只注入/注册，GET/Tasks不SSH。BBR只改新连接默认且passive继承listener，FQ不替换现接口队列，TFO3仍需应用socket支持；不承诺加速、所有连接/应用、重启后保证或Core/config/limit ready。DTO和完整行为只取docs/pm/PM13/workers/network-tuning.md。 |
| Result / debug | 仅一个确认preset；真实observe_before/apply_runtime/observe_after/write_persistence/read_persistence及各exit/null可辨识。原202只接受，只有准确runtime与自有file字节回读才applied；failed/partial/unknown保cause与已知事实，node.network.tuning安全source不含凭据。 |
| Minimal verification | #2044 PM独立fixed diff/provider-consumer/断言与正常嵌入SPA/真实SSH亲验通过：预先不同Node/Client及两基线、新normalbinary/DB-key，Cancel零POST、一次202后准确三值/file applied、immutable真实write1 partial无回滚、SQL-SSE-DOM一致、同key重开14旧Task不重放、17表完整schema/列/行/BLOB独立配置身份Binding/A-B/贡献/revision-applied与其它远端字节保持；相关四Go/TS/System-REST/normalbuild均0。原件/命令/边界见docs/pm/PM13/workers/network-tuning.md#worker交付与pm独立亲验；旧证明按原版本复用。 |


## C25-F09 — `RemoveProviderBloat(ctx, nodeID, request)；附属 PrepareProviderCleanup(ctx, nodeID, selection)`

| Field | Current contract |
|---|---|
| Owner | PM13 / System Operations |
| Kind / points | service / 3 |
| Responsibility | 正常System明确选择服务stop和/或软件包remove；准备实际服务状态/传播及完整APT求解影响，确认后通过原Task/单Dispatcher/共享认证SSH一次执行并持久真实结果。 |
| Input | 准确 opaque Node ID；services 为最多16个完整 canonical .service/明确实例，packages 为最多16个已装{name,architecture}，两类非null且合计至少一项。GET仅重复service/package query、无body；POST恰services/packages/snapshot三个required非null字段，snapshot为准备事实的SHA256。 |
| Output | 附属prepare返回CleanupPlan{node_id,selection,status:ready/blocked/unsupported,reasons,before,apt_actions,snapshot:string\|null}。remove返回原queued九字段node.provider.cleanup Task/202；原opaque payload保存node_id/selection/snapshot/outcome/exit_code/before/after_stop/after/apt_actions/stages/error_code，原Tasks持久回看真实completed/failed/partial/unknown。 |
| Caller / actor | C02-F01;C06-F03;C00-F05 |
| Calls | C01-F07;C06-F01;C05-F04;C05-F05;C06-F04;C06-F05;C01-F29;C01-F34 |
| State / side effect | 仅Debian12/13及实际systemd/APT/dpkg可读前提；严格拒绝alias/glob/路径/版本表达式/重复和管理基础目标。prepare零Task/配置/授权，snapshot绑定Node/选择/状态/包身份版本/完整动作、排除采集时间；额外删除/安装/configure或未选活动stop传播blocked，不自动加入。原TaskCreator创建queued；本进程复制不可变admission只消费一次。Task先reprepare匹配snapshot并持久完整before，过期/越界零mutation；一次标准systemctl stop，after_stop独立确认inactive/MainPID0/Result success且启用状态不变才继续。一次标准APT remove，明确禁AutomaticRemove/Purge/Update/危险force，保既有hooks；临时DPkg::Pre-Install-Pkgs Version3/InfoFD核全部实际REMOVE身份/架构/版本，额外目标在dpkg前拒绝。remove保conffile；after.provided_by保原已核归属快照，当前包状态取after.packages；真实provided_by所选包已移除且unit文件消失时，after如实保not-found/null/loaded缓存，不误报已确认包作用失败；文件仍在/非所选包拥有则仍核实际停止。各stage原progress0，完整真实退出与观察才completed100；非0保实际partial，缺退出/观察为unknown/null，不retry/rollback/disable/mask/purge/autoremove/reboot。不承诺永久停止、任意标准脚本无副作用或Core/config/limit ready。沿原Feedback/log保存真实双流/结果，唯一合法source node.provider.cleanup；Start前只分类本kind旧queued/running failed/unknown/process_interrupted，保selection/exit/前后/stages/log，不恢复admission或SSH重放。 |
| Result / debug | prepare实际计划/阻断原因；Task真实prepare/stop_services/observe_services/remove_packages/observe_after stage与exit/null、before/after_stop/after；202只接受，stop与disable、remove与purge分开。 |
| Minimal verification | 固定实现与最小Go/Web/正常build、真实APT extra依赖prepare blocked与actual V3 dpkg前100拒绝、正常SPA Review-Cancel零POST/Confirm一次202/真实combined stop-remove success、prerm100 partial/实际阻塞stop中断unknown、SQL-SSE-DOM及同DB-key新Controller-browser不重放、完整17表/schema/列/行/BLOB与远端保全/资源退出，命令和原件取docs/pm/PM13/workers/provider-cleanup.md#worker交付与pm独立亲验。PM用派工前不同Cedar/Heron/Cormorant输入、新normalbinary/DB-key亲验；不借旧七能力PASS。 |
| Paths | internal/controller/systemops/provider_cleanup.go;internal/controller/systemops/provider_cleanup_state.go;internal/controller/systemops/provider_cleanup_test.go;internal/controller/systemops/provider_cleanup_state_test.go;internal/controller/httpapi/systemops/provider_cleanup.go;internal/controller/httpapi/systemops/provider_cleanup_test.go;internal/controller/app/provider_cleanup_production_test.go;tools/pm13-provider-cleanup |
| Worker task | docs/pm/PM13/workers/provider-cleanup.md |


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
| Responsibility | 用户单次非交互shell命令经原Task/单Dispatcher/共享认证SSH执行，真实双流、退出或unknown持久回看；同库重开不恢复一次性授权。 |
| Input | ctx、精确已保存NodeID与required原shell command；仅空/全空白/NUL无效，不trim或替换命令，不加sudo/PTY/交互stdin。 |
| Output | 原HTTP202九字段queued Task kind=node.custom.command,error；原payload node_id/command/outcome/nullable真实exit_code/output_complete及固定安全error_code，原Tasks日志持久回看。 |
| Caller / actor | C02-F53;C00-F05;C06-F03 |
| Calls | C05-F05;C01-F07;C01-F34;C06-F01;C06-F04;C06-F05;C01-F29 |
| State / side effect | 原Node.Get确认后，同TaskCreator/单Dispatcher创建queued Task并挂本进程不可变Node-command admission；LoadAndDelete一次、process ctx经共享RunStream按SSH账号实际shell -c执行原文本，stdin EOF，浏览器关闭不取消执行。无admission不解释旧payload执行。逐流轻量UTF8 producer直接增量写原Feedback，不等整行或用aggregate补日志；保合法UTF8/普通URI/空白/长行/无末尾换行，不套apt URI变换；非法或最终不完整byte显示\xNN并system说明。原Feedback输入65536/记录4096、sequence/分页语义保持，无本题总输出截断。仅RunStream nil与producer全部分块/收尾持久成功才output_complete=true；真实非0可保exit，但x/crypto Wait可能遮蔽copyError，完整性保守false。反馈失败保前缀/真实exit或unknown，不重执行。最后result/log尝试先于runner终态，取消后沿原5秒有界持久收尾。Start前原List仅分类本kind旧queued/running failed/unknown，保command/已录exit/输出完整性和日志，终态不改，不重建admission或重放；无新DB/schema/Dispatcher/SSH/日志平台。exit0只证命令退出，不推Core/config/limit或整个System ready。完整wire/Reference/最小证明见唯一任务。 |
| Result / debug | source=node.custom.command；真实双流与固定system说明。RunStream nil保实际0；无signal ExitError保真实非0；断连/取消/缺exit或signal合成值unknown/null，不伪造进度或重试。 |
| Minimal verification | 正常System单次Confirm/Cancel零POST、原202/同Task/共享SSH真实双流及0/23/断连unknown、同DB-key新Controller-browser回读不重放；合法UTF8分片/长行/无末尾换行和非法byte表示、反馈失败以必要producer测试证明。最小材料与PM预先独立输入/判断见 docs/pm/PM13/workers/custom-command.md，旧provider按未改版本复用。 |


## C26-F01 — `StartDD(nodeID, options)`

| Field | Current contract |
|---|---|
| Owner | PM14 / DD/Reinstall & Backup/Restore |
| Kind / points | orchestrator / 8 |
| Responsibility | 正常入口创建一次DD准入，由原单Dispatcher执行完整冻结包、安装、最终系统确认、可信管理和同Node恢复。 |
| Input | 已保存NodeID、Debian12/13、明确整盘、精确Node release和两固定Core/API、confirm=true；无任意URL/脚本/架构输入。 |
| Output | 原node.dd九字段Task；capture→prepare→reboot→wait-system→bootstrap→restore→verify→complete的安全结果。 |
| Caller / actor | C02-F54 |
| Calls | C06-F01;C26-F02;C26-F03;C26-F04;C26-F05;C26-F06;C26-F07;C26-F08 |
| State / side effect | Controller私有0700目录/0600包和计划持久关联Root/Node/installation。每步先保存attempt再执行，内存pending单次消费；GET/重开不重建许可，旧失败/unknown保持。完整恢复才complete/100；明确capture失败且无破坏步骤才可额外confirm无备份partial。 |
| Result / debug | 仅固定node.dd安全TaskLog及阶段；脚本原输出、凭据、完整配置和私有路径不入公开结果。 |
| Minimal verification | 正常确认只接受一次Task并经原Dispatcher消费；同Root全链结果与历史失败分列，证据取唯一DD合同。 |


## C26-F02 — `CapturePreDDState(nodeID)`

| Field | Current contract |
|---|---|
| Owner | PM14 / DD/Reinstall & Backup/Restore |
| Kind / points | service / 8 |
| Responsibility | 先复用BackupNode保全，再沿原dd-freeze组合冻结最后可读状态、停止旧Agent并取回最终完整包。 |
| Input | 同Node、已明确目标及精确管理来源；早包先作完整兼容预检。 |
| Output | 最终完整自治包及真实cut/stop、原operation/包摘要/管理Plan关联；早包与最终包分列。 |
| Caller / actor | C26-F01 |
| Calls | C27-F03 |
| State / side effect | 复用原capture(true)/外层StopAgent/WriteRuntimePackage和同SSH下载；保DB/完整source/依赖/证书ACME/A周期进度。最终包实际取回校验持久后才boot；unknown只读原ID，不重冻或自动start。普通export仍复制后恢复业务。 |
| Result / debug | capture/freeze真实停止与取回结果；失败/unknown保持，无包只在既定force条件下partial。 |
| Minimal verification | 早包后真实变化进入最终冻结完整包，旧Agent退出、实际取回及后续同包恢复；复用DD合同固定版本原件。 |


## C26-F03 — `UploadOrInvokeDDScript(plan)`

| Field | Current contract |
|---|---|
| Owner | PM14 / DD/Reinstall & Backup/Restore |
| Kind / points | service / 8 |
| Responsibility | 调用固定reinstall准备，并在原一次reboot前保存取回同次真实安装产物。 |
| Input | 同次私有Plan、已确认最终包和固定reinstall Bundle；短暂认证输入仅私有。 |
| Output | 原Run准备结果、同次installer artifacts关联/size/SHA及Retrieved事实。 |
| Caller / actor | C26-F01 |
| Calls | C05-F04;C05-F07 |
| State / side effect | 固定5c697ad适用Debian主流程及九文件/GPL；prepare前记attempt，原Run成功后同ConnectionManager.Download取回私有归档、核关联/size/SHA再持久。已attempt不重prepare；未知/取回失败零后续reboot，显式准入只取回原已知归档。 |
| Result / debug | 安全脚本commit/Bundle和阶段；raw、password/keys、归档私有路径不进入TaskLog。 |
| Minimal verification | 同次prepare输入/修改后initrd原件在reboot前取回；传输取消零reboot、明确继续只取原归档，不二次prepare。 |


## C26-F04 — `MarkDDRebooting(taskID)`

| Field | Current contract |
|---|---|
| Owner | PM14 / DD/Reinstall & Backup/Restore |
| Kind / points | service / 8 |
| Responsibility | 持久一次reboot attempt，经原Run触发标准systemctl reboot并失效旧连接。 |
| Input | 同Root/Node/installation的准备及产物取回事实。 |
| Output | 原Task reboot attempt/结果；随后独立等待最终系统。 |
| Caller / actor | C26-F01 |
| Calls | C06-F04;C05-F04;C05-F03 |
| State / side effect | 不重复原已attempt reboot；断连不能单独证明失败或成功，后续只读最终系统与信任事实。原失败/unknown保存，不从Task payload补执行许可。 |
| Result / debug | reboot真实阶段/unknown；SSH中断不冒最终系统完成。 |
| Minimal verification | 原reboot attempt持久化与一次Run；断连不冒完成，明确继续不重放reboot，原Task/日志保持。 |


## C26-F05 — `PollSSHAfterDD(nodeID, expected)`

| Field | Current contract |
|---|---|
| Owner | PM14 / DD/Reinstall & Backup/Restore |
| Kind / points | service / 8 |
| Responsibility | 在有界wait-system中经原认证Run读目标及安装完成标记，确认真正最终系统。 |
| Input | 同Node当前credential/trust、原目标和installation；新显式准入对应本窗口。 |
| Output | 匹配本次late安装关联的FinalSystem或真实信任/超时/unknown。 |
| Caller / actor | C26-F01;C26-F09 |
| Calls | C05-F04;C05-F03 |
| State / side effect | 核Debian12/13/native arch/root/systemd/整盘、新boot及同installation late marker；installer SSH/旧OS/单独连通不足。变化key交原UI四字段CAS和fresh test，显式继续重新确认当前boot，本执行窗口boot保持一致。失败观察后CloseConnection失效旧pool，不调用未实现Ping，不重放mutation。 |
| Result / debug | wait-system/信任/最终系统观察分列，超时交回原Task供明确继续。 |
| Minimal verification | installer/旧OS不能通过最终系统关联；变化key正常CAS/fresh后显式继续，当前窗口boot配对且不重放。 |


## C26-F06 — `RebootstrapAfterDD(nodeID, restore)`

| Field | Current contract |
|---|---|
| Owner | PM14 / DD/Reinstall & Backup/Restore |
| Kind / points | service / 8 |
| Responsibility | 核精确包与管理依赖，首次内联安装管理基础，或按原owner确认已有Core并只完成未执行管理尾段；状态恢复由C26-F07负责。 |
| Input | 完整原Node包、显式两固定Core/API及精确可信公开Node release；私有ManagementPlan先固定包SHA和同次H/R/依赖 |
| Output | 原DD Task内实际Bootstrap/ManagementConfirmation安全结果与attempt，不创建子Task。 |
| Caller / actor | C26-F01;C26-F09 |
| Calls | C07-F09;N00-F03 |
| State / side effect | BuildManagementPlan只读核完整包/Node/架构/CLI-Agent-Core/canonical配置、全部dependency SHA/mode，复用N00-F03纯renderer，无Bind预检。最终系统确认后ExecutePlan内联原自下载/校验/安装/health；仅原owner已运行Core的精确unknown允许锁内新鲜确认和未执行Agent尾段，旧Started/unknown不改，未知已执行不重放。 |
| Result / debug | 可信H/R/六资产、本次实际启动或确认及管理receipt分列；managed不单独证明DD完成。 |
| Minimal verification | 固定H/R和精确资产管理、原包target preview及首次B0；原Core unknown只新鲜确认并完成未执行尾段，不重启Core。 |
| Paths | internal/controller/dd/plan.go;internal/controller/bootstrap/plan.go;internal/controller/bootstrap/service.go |
| Worker task | docs/pm/PM14/workers/dd-reinstall.md |


## C26-F07 — `RestoreNodeState(nodeID, restore)`

| Field | Current contract |
|---|---|
| Owner | PM14 / DD/Reinstall & Backup/Restore |
| Kind / points | service / 3 |
| Responsibility | 内联原Node恢复provider，在首次业务重建前施加当前限制并连接原贡献账本。 |
| Input | 同Root/Node/原RestoreID和实际取回校验的最终完整包；当前完整members/services、身份/Binding和B。 |
| Output | 原同步NodeRestoreResult及同ID只读receipt，分别记录安装/alignment/首次enforcement/运行和缺口。 |
| Caller / actor | C26-F01;C26-F09 |
| Calls | C27-F04 |
| State / side effect | ExecuteRestore共用原target preview/prepare/alignment/import，WithRecovery只由provider持一次，不排子Task自等。当前中心身份/Binding/B/账本/Draft/LastApplied保持；原本地事实可读先保全，灾损从包点继续。已attempt import只核同ID/Node/hash，不换ID重放。 |
| Result / debug | restore安装、首次限制、坐标、运行与partial/unknown分列；不隐式Push。 |
| Minimal verification | 同Node/原ID恢复receipt、首次当前限制及真实新增精确入原B，重复旧段不双扣；按DD和Node恢复固定版本证据复用。 |


## C26-F08 — `FinalizeDD(nodeID)`

| Field | Current contract |
|---|---|
| Owner | PM14 / DD/Reinstall & Backup/Restore |
| Kind / points | service / 8 |
| Responsibility | 实际探测恢复后的Agent/Core/配置与限制，成功后完成DD。 |
| Input | 原Restore完整receipt、包/来源及本窗口最终系统/Agent-Core代际。 |
| Output | Verification安全观察和原Task complete/100；缺证保持partial。 |
| Caller / actor | C26-F01;C26-F09 |
| Calls | C22-F02;C06-F04 |
| State / side effect | 最终验证按Restore原成功合同：原ID/Node/包关联的安装、alignment、首次enforcement及revision/Agent-Core代际回执，加本次snapshot/现有必要只读来源和真实代际配对，保管理健康/证书自治。running核applied/succeeded、requested=running=恢复revision及Core type/version，sourceRevisionId为空合法。普通runtime_confirmation仅Apply资格，恢复可window_invalid；不新增fresh limits能力或假写true。身份/来源/代际不符和实际partial仍拒，历史首次限制与当前观察分列，原新增计量仍须独立证明。 实际调用telemetry.ReadNodeSnapshot纯SSH/parser helper；不调用PollNodeSnapshot、F11或F12，不写中央观察/账本；正常Controller独立polling另计。 |
| Result / debug | 只读最终校验，不将普通Apply window_invalid或空sourceRevisionId当恢复失败。 |
| Minimal verification | 原Restore receipt与当前来源/代际配对；空sourceRevisionId/window_invalid合法，错误关联/partial拒绝；仅观察零完成动作重放。 |


## C26-F09 — `ResumeDDTask(taskID)`

| Field | Current contract |
|---|---|
| Owner | PM14 / DD/Reinstall & Backup/Restore |
| Kind / points | service / 8 |
| Responsibility | 新明确请求重新核原关联与当前完整准入，只接未执行且已获许可步骤或已完成恢复后的verify-only。 |
| Input | 当前最新failed的node.dd Task及显式confirm；原Root/Node/installation、完整私有Plan与Source一致。 |
| Output | 关联原Root/当前latest前序的新九字段Task；本次重新确认final boot，记录本Task continuation attempt/安全Result，旧Task/attempt/raw保持。 |
| Caller / actor | C02-F01 |
| Calls | C01-F28;C26-F05;C26-F06;C26-F07;C26-F08 |
| State / side effect | 新显式resume核当前latest及完整Root/Node/installation/Plan/Source关联；可信download_failed且CLI未调用，或DD未确认最终系统但本次Bootstrap确未attempt时，可建立一次pending并重新确认当前boot。原安装core-start unknown仅可按PM14 DD owning合同建立独立ManagementConfirmation：核旧实际receipt/raw、同boot同owner/Core代际及Agent无执行历史，在原锁内确认并只补未执行尾段，验证通过后接原Restore。原BootstrapContinuation及Task/attempt/raw保持；Agent/Restore已执行unknown不重放，普通Bootstrap Started拒绝保持。LoadAndDelete单消费，GET/reopen/payload不造pending；旧Task/mismatch/缺Source拒绝，原restore/ValidateTarget及本次窗口boot一致保持。 Restore已complete时public Result与private完整匹配；只有真实startup分类严格unknown/dd.process_interrupted/explicit_confirmation_required三字段在expected副本投影，其余Result、Restore/receipt及fresh完整准入保持。queued/running分类后可新Task verify-only，原Task/私有事实不改，prepare/reboot/Bootstrap/Restore零重放。 |
| Result / debug | 持久事实用于判断，不是执行许可；GET/startup零重放。 |
| Minimal verification | 真实RecoverInterrupted→Resume→pending→HandleTask verify-only及三字段/receipt篡改拒绝；fresh准入、旧Task/private历史和完成动作零重放。 |


## C27-F01 — `BackupController()`

| Field | Current contract |
|---|---|
| Owner | PM14 / DD/Reinstall & Backup/Restore |
| Kind / points | service / 3 |
| Responsibility | PackageService 直接消费原在线 SQLite Artifact，将完整库与安全配置、版本/外部依赖说明打包；原 Controller.BackupController leaf 保持。 |
| Input | 无请求体；注入 caller-owned DB、明确安全 effective config、构建版本和本实例临时目录。 |
| Output | Artifact{Path,Filename,MediaType}；HTTP200 application/gzip 附件，xui-controller-v1 tar.gz 恰含 controller.db/config.json/manifest.json。 |
| Caller / actor | C02-F01 |
| Calls | C01-F03 |
| State / side effect | 原 C01-F03 在线快照覆盖全库、Task/log、配置身份/Binding、密文、usage/watermark/history/cycle 及 migration identities；包含敏感密文，不打包全env、SecretCodec key 或 TLS PEM 内容。源路径仅信息，目标配置不被替换。外层 HTTP consumer 成败/断连均收好临时 Artifact，无另造 backup 引擎。 |
| Result / debug | 正常 System bodyless POST 下载原字节；校验/写出错误沿原 cause，临时目录由 consumer 收尾。 |
| Minimal verification | 按本函数明确行为选择最小验证；无固定单元/集成数量、覆盖率或形式 Gate。 |
| Paths | internal/controller/backup;internal/controller/backup/backup.go;internal/controller/backup/controller_package.go;internal/controller/httpapi/recovery/controller.go |
| Worker task | C27-F01;docs/pm/PM14/workers/controller-recovery.md |

## C27-F02 — `RestoreController(file)`

| Field | Current contract |
|---|---|
| Owner | PM14 / DD/Reinstall & Backup/Restore |
| Kind / points | service / 8 |
| Responsibility | RecoveryService 只接受新请求并把本代进程内授权交 DB-owning root；root 排空、保一致原副本、换库/重开/重建与首轮纯补账后同步共同完成一次恢复。 |
| Input | 唯一 multipart file 原包；PreviewRestore 与 RestoreController 各自完整 stage/integrity/支持schema及全部 SSH/CF 密文原key预检，不取 alias/持久preview token。 |
| Output | preview 返回安全源包/目标配置/兼容摘要且零Task/零live写；restore 返回原202九字段 queued controller.restore Task、node_id=null。最终同ID/created_at的实际 RestoreResult 在原 payload。 |
| Caller / actor | C02-F01 |
| Calls | C06-F01 |
| State / side effect | 202响应收尾后 release 本代内存请求；不由 Dispatcher 执行恢复或从旧payload重建授权。当前一条Task用精确 CarryControllerRestore保ID/created_at进入candidate，原Create不放宽。旧queued/running只failed/unknown、不重放。旧HTTP/SSE/Task/C22/B/proxy/SSH全部结束、旧DB关闭才换库；root直接C01-F04，重开/Build由root分别执行。安装/重开失败保旧main/WAL/SHM、一致原副本与真实cause；新服务启动失败纠正同Task为failed/unknown并保本地unavailable，不能遗留complete。整轮纯F11→原CheckClientCycles→原F12后恢复正常准入；离线partial/unknown、DB已安装与每目标事实分开。R1-A恢复备份中心策略/周期，接受后续中心编辑/manual reset丢失及新deny重新放行；Node现配置/累计/source/A/ACME保持，无隐式Push/清零/重装。 |
| Result / debug | CONTROLLER_RECOVERY_DRAINED/DB_CLOSED/INSTALLED/REBUILT/CONTRIBUTION_ROUND_DONE/ELIGIBILITY/RECONCILED；真实FAILED/PARTIAL保cause；Task HTTP success沿原映射succeeded，partial不冒完整成功。 |
| Minimal verification | 按本函数明确行为选择最小验证；无固定单元/集成数量、覆盖率或形式 Gate。 |
| Paths | internal/controller/backup;internal/controller/backup/restore_controller.go;internal/controller/backup/controller_package.go;internal/controller/httpapi/recovery/controller.go;cmd/xpanel-controller/main.go;internal/controller/app/production_polling.go;internal/controller/store/tasks/recovery.go |
| Worker task | C27-F02;docs/pm/PM14/workers/controller-recovery.md |

## C27-F03 — `BackupNode(nodeID)`

| Field | Current contract |
|---|---|
| Owner | PM14 / DD/Reinstall & Backup/Restore |
| Kind / points | service / 3 |
| Responsibility | 正常Node完整自治包导出；复用原认证SSH/Download消费Node一致staging产物。 |
| Input | 同一持久NodeID；原Node/SSH/poller与已准备运行基础。 |
| Output | Artifact：原tar.gz附件，包含完整Node DB、未过滤Bundle、准确运行依赖和PEM/ACME私有原件；安全manifest记录真实切点。 #2143原完整包Manifest增加可缺services元数据，MembersVerified仍只数原普通Members，不合并服务数冒验收。 |
| Caller / actor | C02-F01;C26-F02 |
| Calls | C05-F04;C05-F07 |
| State / side effect | 原poller互斥排空Read→F11→F12；Node先排空cert作业、同owner最后非reset采集/停止Core并一致复制，复制后释放窗口再压缩/下载。包敏感，不导出中心key/SSH认证，不宣称切点到停止无损。完整行为只取PM14唯一Node任务；不等同Draft导出或整机备份。 DD C26-F02直接消费该早包作保全/预检；最终冻结另由原prepare组合capture(true)/外层StopAgent/writer，早包不冒最终清盘切点。 |
| Result / debug | 真实created_at/cut_at/core_stopped_at及安全依赖清单；导出错误保原cause，不打印私有原文。 |
| Minimal verification | 正常原包下载及一致原件/真实切点，原Agent/Core恢复当前限制；完整入口与材料见PM14唯一Node任务。 |
| Paths | internal/controller/backup/node_package.go;internal/node/agent/runtime_state.go;internal/node/events/runtime_state.go |
| Worker task | docs/pm/PM14/workers/node-recovery.md |


## C27-F04 — `RestoreNode(nodeID, package)`

| Field | Current contract |
|---|---|
| Owner | PM14 / DD/Reinstall & Backup/Restore |
| Kind / points | service / 3 |
| Responsibility | 完整包纯预检、明确确认后沿原Task/SSH编排同逻辑Node准备交回、原账本对齐、离线安装和当前限制重建。 |
| Input | 同NodeID和所选同一原包；preview仅multipart file，确认重新预检并要求previous_instance_stopped=true。目标为受支持且已准备的原机或干净替代实例。 #2143原包services当前关联由RelayService.VerifyPackageServices在preview及实际执行前复核；无新HTTP字段或恢复授权。 内部ExecuteRestore接caller本次新鲜内存准入、显式NodeID/restoreID/原包reader及save，不接受持久payload作为许可。 |
| Output | 原node.restore queued九字段Task；安全payload分preparation/alignment/contributions/installed/缺失区间与failed/partial/unknown。附属GET按原Task/Node/包hash只读Node结果。 内部同步体返回同一NodeRestoreResult/error，由caller保存到原DD Task，不创建子Task；ReadRestoreReceipt显式核Node/原restoreID/包hash。 |
| Caller / actor | C02-F01;C26-F07 |
| Calls | C05-F04;C05-F05;C05-F06;C22-F03;C23-F11;C23-F12;C20-F12 |
| State / side effect | 核包全部成员当前身份/统计认证和Binding，不能用F12当前目标枚举冒覆盖。排空原pollMu后先纯F11补真实贡献，建立随Node持久的显式恢复坐标，再逐成员读取当前B，首次业务重建前保存并过滤。当前本地计数/A/周期/进度可读先保全，灾损取包时间点并披露缺口；当前中心身份/Binding/B/usage/history/水位/cycle保留。旧Agent/cert/handler/owner/DB真实退出后安装重建；不导入Draft/LastApplied、不隐式Push。unknown只读原Task/Node状态，不从payload重建admission或重放import。 旧普通成员验证保持；源outbound和落地service任一删除/不兼容或认证摘要不符均拒绝，不补造link/GlobalClient/Binding，不重放旧恢复矩阵。 public HandleTask与ExecuteRestore共用原prepare/alignment/import体，WithRecovery仅provider持一次；DD C26-F07已真实内联消费，已执行unknown只读原ID/Node/hash，不重放；完整DD结果按唯一DD合同的独立证明。 |
| Result / debug | 原Task ID/Node/created_at与包SHA256关联；安装、alignment、当次运行/施限、原件保全与缺失边界分别表达。 |
| Minimal verification | 同机当前事实/B0、干净替代旧包P<W后真实新增与重复/重开/旧中心纯F11、前置拒绝与切换后失败；PM不同封存输入亲验结果只取原任务实际证据。 |
| Paths | internal/controller/backup/node_package.go;internal/controller/backup/node_restore.go;internal/controller/backup/node_tasks.go;internal/controller/httpapi/recovery/node.go |
| Worker task | docs/pm/PM14/workers/node-recovery.md;docs/pm/PM14/workers/dd-reinstall.md |


## C27-F05 — `ExportNodeDraft(ctx context.Context,nodeID string) ([]byte,error) / ExportNodeDraftYAML(ctx context.Context,nodeID string) ([]byte,error)`

| Field | Current contract |
|---|---|
| Owner | PM14 / DD/Reinstall & Backup/Restore |
| Kind / points | service / 3 |
| Responsibility | 只读导出一个明确保存 Node 的完整可编辑 typed Draft JSON或YAML，供正常Xray人工保存；沿同一保存源，保原JSON下载/导入，不扩YAML导入、Core客户端配置或备份恢复全能力。 |
| Input | 明确已保存 Node ID、context；既有 TxRunner 与 DraftReader 注入；HTTP仅精确path与可选format=json或yaml，无body/local编辑或身份输入；无query保持原JSON。 |
| Output | 完整持久 typed Draft 六字段 JSON或YAML bytes（node_id/draft_version/document/created_at/updated_at/last_applied_revision）；HTTP200原bytes附件 xui-node-draft.json或xui-node-draft.yaml，无成功envelope；YAML application/yaml，JSON原application/json; charset=utf-8。JSON导入已按#2239独立accepted，本题不扩YAML导入/Core客户端配置。 |
| Caller / actor | C02-F01 |
| Calls | C01-F02;C01-F21 |
| State / side effect | #2243沿原#2237：同caller DB一次原WithTx callback→C01-F21.GetTx→encoding/json.Marshal(fullDraft)，仅事务成功返回原JSON；YAML调用该原方法一次后以encoding/json.Decoder.Token/UseNumber解码完整JSON结构和字符串，按原pair/列表次序直接构造固定yaml.v3 v3.0.1 Node；同一Mapping中相同解码string key按现JSON any/UseNumber语义用最后完整value替换前项并保首次键位置，Sequence不去重、不做RFC7396合并；string/key明确!!str和DoubleQuotedStyle，number仅json.Number.String写scalar.Value并适配block Style及numeric Tag，无Go/JS float数值往返。完整Document/default/inactive/nested arms、列表次序、typed int64/uint64及raw超64位整数/长小数/指数、raw_patch presence/null保原decoder已持久typed语义，时间/版本/applied均同一保存行。失败nil bytes并保原cause，无初始化/身份/NodeClients/Save/Compile/Push/Task/缓存/后台/schema/第二DB或持久业务写。HTTP格式/path/query/body前拒绝400；missing404/read-tx-marshal-convert500/unavailable503保持safe common errors。REST原response.blob附件直接保存，四未保存texts及未提交Basic form保持且不入文件；两按钮共用pending/abort/来源代际。 |
| Result / debug | 沿原事务日志与HTTP request_id报告结果/原错误；不打印Document/secret，无新增后台event。 |
| Minimal verification | 真实SQLite完整六字段/全部typed与raw精确值/presence-null/列表/原missing-cause/零写；两格式thin HTTP原bytes/固定MIME-name/长度/request_id/query-body guard、same-DB route、REST同Blob及JSON默认/来源迟返定向checks。完整六材料及W一次public/PM派前不同输入一次正常嵌入SPA四文本→Save→四unsaved文本+未提交Basic form→JSON/YAML实际附件HTTPbytes相同→各窗口全schema/table/row/BLOB零写→同DB-key新PID-profile不Save重开两格式逐byte一致；实际首结果/限制/生命周期取唯一Task，不以W通过冒PM独验或正式acceptance。 |
| Paths | internal/controller/backup/draft_export.go;internal/controller/backup/draft_export_yaml.go;internal/controller/backup/draft_export_test.go |
| Worker task | docs/pm/PM14/workers/draft-yaml-export.md |

## C27-F06 — `ImportNodeDraft(ctx context.Context, nodeID string, source drafts.Draft) (drafts.Draft, error)`

| Field | Current contract |
|---|---|
| Owner | PM14 / DD/Reinstall & Backup/Restore |
| Kind / points | service / 3 |
| Responsibility | 将原File完整JSON或显式YAML经原HTTP/成熟Node读取和JSON标签typed解码后的完整Document保存到明确既有目标中央Draft；复用同库一次GetTx/目标Version+1/F03/SaveTx读回，源metadata不恢复目标身份或applied。 |
| Input | ctx context.Context；nodeID string（唯一明确目标path）；source drafts.Draft（File默认JSON/common.DecodeJSON或显式application/yaml单doc读取→原encoding/json完整六字段typed Draft，仅Document为替换内容，源node_id/draft_version/时间/applied仅解码、不作目标选择或保存依据）。原Go JSON tags/omitempty/unknown/any语义，完整typed arms/RawMessage合法数值词元/null/presence保持，不经通用float或JS Number。 |
| Output | drafts.Draft, error：原同库事务成功后返回目标完整六字段实际保存Draft（目标当前Version+1、原CreatedAt/LastApplied、本次UpdatedAt、完整typed Document）；失败零Draft并保原code/cause，不隐式初始化/Compile/Push |
| Caller / actor | C02-F01 附属 DraftImportHandler；C29-F04 原Xray File确认/ApiClient.importNodeDraft |
| Calls | C01-F02;C01-F21;C10-F03 |
| State / side effect | 一次原WithTx中GetTx只读既有目标，将target.Version+1及完整source.Document交原F03一次，经importDraftTx.Save→原SaveTx更新/读回后commit；不初始化/merge/补默认/Compile/Push或新增SQL/事务框架。保目标NodeID/CreatedAt/LastAppliedRevision、本次writer UTC UpdatedAt；源metadata不作写入依据。完整typed arms、RawPatch.present独立value、nil/null与[]及int64/uint64/RawMessage合法数字按现Go JSON持久语义保持，原any/float64限制不扩。只application/yaml经成熟yaml.v3 Node容器/duplicate/merge/精确标量→JSON→原Draft，单doc EOF与原一次1MiB输入，转换后不另限额；其它Content-Type沿原JSON/API_BAD_JSON行为，不尝试另一格式。独立Node/Credential/Client/Binding/A-B/水位history/revision/applied及其它schema/行/BLOB不变；失败zero Draft保原code/cause。原唯一POST/File/common200/no-store；取消零POST/DB/local，成功沿原action/acceptView/四lossless文本/formsEditKey接实际保存Draft并保node_clients；abort/late/API-Node ABA与pending锁保持。 |
| Result / debug | 无新增导入日志事件；原DRAFT_REPO_GET/DRAFT_REPO_SAVE和HTTP request_id保留，原code/cause逐层返回；不记录File/Document/secret，不把保存或fixture applied称Node应用。 |
| Minimal verification | TestDraftImportCompleteReplacementAndTransaction；TestDraftImportHandlerRawTypedResponseAndErrors；TestDraftImportHandlerRejectsBeforeProvider；TestBuildControllerDraftImportUsesSameDatabase；TestBuildRouter(route_count105)；web/tests/DraftImport.rest.test.mjs、DraftImport.component.test.mjs；strict typecheck/标准production build。独立正常File导入/Cancel/全typed-metadata/同DB-key新PID-profile/原Save/完整14字段Compile/null五消费者/全独立状态的准确结果与未验取 docs/pm/PM14/workers/draft-json-import.md，Worker结果不替PM亲验。 #2246：原新reader F05/完整typed-raw/native/alias/duplicate/null/presence、原JSON兼容/MIME/单doc/同1MiB/error-before-provider、真实同DB装配/TestBuildRouter(105)、REST/component File-format/Cancel/late/ABA/只读选择和strict typecheck/标准production build按固定15产品blob复用。原W公开normal及PM派前不同五seal在4b8a4a26的一次完整正常链已各有证据；PM逐链核两File六字段、Cancel三零、同DB-key新PID-profile、Basic四local先核Save、两完整14字段/Config=json/数组数字、nullable六consumer含Clients原missing Binding自动GET、显式restore保edited、六Document/五Version/metadata与全29表schema-columns-rows-BLOB/独立身份Binding-A/B-history-applied和六零写通过。原10项清单只逐项必在，原数字适用与null/数组边界不改。Conditional Templates原JSON合同允许focused补required/default/__none__/切换，saved-template条件正常UI/optional Compile/DOM/SQL-WAL/真实Node-Core-Agent-SSH-Apply-traffic未另跑，A/applied仍fixture。原失败与quota保持，运行源与随后仅文档差量/完整安全证明及唯一产品PR和生命周期取docs/pm/PM14/workers/draft-yaml-import.md及原Issue2246/2247。 |
| Paths | internal/controller/backup/draft_import.go;internal/controller/backup/draft_import_test.go;internal/controller/httpapi/recovery/draft_import.go;internal/controller/httpapi/recovery/draft_import_test.go;internal/controller/app/controller.go;internal/controller/app/draft_import_integration_test.go;internal/controller/httpapi/router.go;internal/controller/httpapi/router_test.go;web/src/api/ApiClient.ts;web/src/api/types.ts;web/src/api/restApiClient.ts;web/src/api/unavailableApiClient.ts;web/src/api/mockApiClient.ts;web/src/pages/XrayPage.tsx;web/src/features/xray/DraftImport.tsx;web/src/features/xray/CrossNodeInboundCopyEditor.tsx;web/src/features/xray/CrossNodeOutboundCopyEditor.tsx;web/src/features/relay/RelayPanel.tsx;web/src/features/certificates/HostnameBindingEditor.tsx;web/src/pages/TemplatesPage.tsx;web/tests/DraftImport.rest.test.mjs;web/tests/DraftImport.component.test.mjs;docs/pm/PM14/workers/draft-json-import-materials/README.md;docs/pm/PM14/workers/draft-json-import-materials/setup.go;docs/pm/PM14/workers/draft-json-import-materials/run.mjs;docs/pm/PM14/workers/draft-json-import-materials/input.json;docs/pm/PM14/workers/draft-json-import-materials/expected.json;internal/controller/backup/draft_import_yaml.go;internal/controller/backup/draft_import_yaml_test.go;web/src/api/index.ts;docs/pm/PM14/workers/draft-yaml-import-materials/README.md;docs/pm/PM14/workers/draft-yaml-import-materials/setup.go;docs/pm/PM14/workers/draft-yaml-import-materials/run.mjs;docs/pm/PM14/workers/draft-yaml-import-materials/input.json;docs/pm/PM14/workers/draft-yaml-import-materials/expected.json;docs/pm/PM14/workers/draft-yaml-import-materials/primary.yaml;docs/pm/PM14/workers/draft-yaml-import-materials/nullable.yaml;docs/pm/PM14/workers/draft-yaml-import-materials/edits.json |
| Active owned paths | internal/controller/dd; internal/controller/backup; internal/controller/httpapi/recovery;internal/controller/backup/draft_import.go;internal/controller/backup/draft_import_test.go;internal/controller/httpapi/recovery/draft_import.go;internal/controller/httpapi/recovery/draft_import_test.go;internal/controller/app/controller.go;internal/controller/app/draft_import_integration_test.go;internal/controller/httpapi/router.go;internal/controller/httpapi/router_test.go;web/src/api/ApiClient.ts;web/src/api/types.ts;web/src/api/restApiClient.ts;web/src/api/unavailableApiClient.ts;web/src/api/mockApiClient.ts;web/src/pages/XrayPage.tsx;web/src/features/xray/DraftImport.tsx;web/src/features/xray/CrossNodeInboundCopyEditor.tsx;web/src/features/xray/CrossNodeOutboundCopyEditor.tsx;web/src/features/relay/RelayPanel.tsx;web/src/features/certificates/HostnameBindingEditor.tsx;web/src/pages/TemplatesPage.tsx;web/tests/DraftImport.rest.test.mjs;web/tests/DraftImport.component.test.mjs;docs/pm/PM14/workers/draft-json-import-materials/README.md;docs/pm/PM14/workers/draft-json-import-materials/setup.go;docs/pm/PM14/workers/draft-json-import-materials/run.mjs;docs/pm/PM14/workers/draft-json-import-materials/input.json;docs/pm/PM14/workers/draft-json-import-materials/expected.json;internal/controller/backup/draft_import_yaml.go;internal/controller/backup/draft_import_yaml_test.go;web/src/api/index.ts;docs/pm/PM14/workers/draft-yaml-import-materials/README.md;docs/pm/PM14/workers/draft-yaml-import-materials/setup.go;docs/pm/PM14/workers/draft-yaml-import-materials/run.mjs;docs/pm/PM14/workers/draft-yaml-import-materials/input.json;docs/pm/PM14/workers/draft-yaml-import-materials/expected.json;docs/pm/PM14/workers/draft-yaml-import-materials/primary.yaml;docs/pm/PM14/workers/draft-yaml-import-materials/nullable.yaml;docs/pm/PM14/workers/draft-yaml-import-materials/edits.json |
| Worker task | C27-F06;docs/pm/PM14/workers/draft-json-import.md;docs/pm/PM14/workers/draft-yaml-import.md |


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
| Responsibility | 当前提供全部配置Node的管理状态及逐入口选择/代理结果；Dashboard最近system/Xray、traffic四scope及#2075最近采集在线Client身份另复用C02-F10同份详情，中心当前A另走traffic-policy纯GET。资源/计量合同取PM16各原task，在线合同取docs/pm/PM09/workers/node-online-observation.md；本卡DTO不扩，不宣称范围history、全局B、跨Node在线去重/身份历史或自然人数/精确连接及本函数原完整规划完成。 |
| Input | ctx，真实Node全集/持久Snapshot及ProbeRepository、只读Draft/Binding候选 |
| Output | []NodeCard{node_id,alias,management,candidates,selections} |
| Caller / actor | dashboard HTTP API;C29-F01 |
| Calls | C03-F05 |
| State / side effect | GET纯读同库，不初始化Draft/SSH/exporter/Task。管理90秒，代理12分钟后stale；附属PUT显式完整替换同Node选择，拒重复/错Node/非现有绑定用户，空列表关闭；不自动挑首用户/保存认证，变更version隔离旧结果。summary不可用不妨碍卡片独立呈现。 |
| Result / debug | 全部配置Node，无5节点截断；仅所选入口/身份结果，不推广至整Node |
| Minimal verification | 按本函数明确行为选择最小验证；无固定单元/集成数量、覆盖率或形式 Gate。 #2056公共seam/真实双入口/Task/纯读/重开及发行证据见 docs/pm/PM09/workers/node-health-probe.md。 |
| Worker task | C28-F02;docs/pm/PM09/workers/node-health-probe.md |

## C28-F03 — `GetTrafficOverview(range) / NodeTrafficHistoryReader.GetNodeTrafficHistory(ctx,nodeID,query) / NodeScopeHistoryReader.GetNodeScopeHistory(ctx,nodeID,NodeScopeHistoryQuery) / ClientTrafficHistoryReader.GetClientTrafficHistory(ctx,query)`

| Field | Current contract |
|---|---|
| Owner | PM09 / Telemetry, Events & Dashboard Read Models |
| Kind / points | service / 3 |
| Responsibility | 保原Node/三scope接收观察范围；附属中央B范围真实消费PM10 C23-F05同tx正新增历史，不从raw累计差分或Node本地cycle计B，不建第二账本；下游#2073以同一页集合实现全体/Client/来源Node Web总览，原provider/GET/wire保持；来源贡献非Node A或发生期。 |
| Input | Node与三scope附属入口：ctx、真实NodeID；scope入口必需client/inbound/outbound；必需from/to UTC范围、limit默认200/1..500、可选准确类型/Node/范围/初始上界/最后位置cursor。 中央B附属入口仅显式UTC[from,to)、limit默认200/1..500与可选独立kind/version cursor，provider为同库C23-F05正入账历史，不要求Node/Client存在。 |
| Output | Node页{node_id,from,to,read_at,items,next_cursor}保原样；scope页另含scope，每样本sample_id/received_at/source/state及nullable rows，行保原scope_id/uplink_total/downlink_total/cycle_usage/updated_at，整数为精确string。下游#2073复用同一中央B分页事件实现全体/Client/来源Node精确Web分组，未增加后端聚合API。 中央B页{from,to,history_migration_at,read_at,items,next_cursor}；items为原event_id/client_id/node_id/双delta/source/source_updated_at/received_at，ID和delta精确decimal string。 |
| Caller / actor | C02-F01附属node traffic-history/scope-history及traffic/client-history HTTP handlers |
| Calls | C01-F38;C23-F05;C01-F07 |
| State / side effect | 请求范围/cursor合法后真实Node.Get，再同库QueryTraffic，注入telemetry原parser/完整observationTargetMatches/安全投影。整体解析或完整关联破坏整页500，成功非空traffic/confirmation/cycle错目标仍拒绝。Node入口原traffic_error/source_mismatch/node_missing/available及v1 cursor保持。三scope入口通过完整校验后traffic.error优先为traffic_error/source:null/rows:null；否则空traffic.NodeID或非persisted_node_counters为source_mismatch/null/null；合法来源但所选原数组nil/null/缺字段为scope_unavailable/合法source/rows:null，成功数组为available/合法source/原序rows（空为[]）。node:null不遮合法三数组；原scope_id/三整数十进制string/旧row时间保留，不消费失败默认值。UTC[from,to)、固定初始sample_id上界/严格received_at-ID keyset及真实后页；v3 cursor绑定scope/Node/范围/上界/位置，不与v1/v2或其它scope互用。read_at/received_at/updated_at独立，无raw/任意内部错误，无SSH/getNodeTraffic/Task/采集/写入/F11/F12/reset。system/Xray由C22-F06/F07独立consumer承接；附属ClientTrafficHistoryReader实际消费C23-F05正入账历史；独立kind=client-contribution-history/version1 cursor绑定正规化范围/初始event上界/最后接收时刻-ID，不与Node/resource/scope混用。不调用Node.Get/Client.Get/Binding/readiness，历史身份不裁剪。返回安全原ID/原source/两时间与精确双delta，read_at本页读完成；migration_at仅本库秒精度迁移记录，查询错零整体保cause。显式重读取得新上界；无写/SSH/采集/F11/F12/reset/Task，不能按接收时间推reset归属或当前执行。下游#2073只聚合同一已加载正新增，三视图未完小计/本次上界耗尽与原明细保持；无新provider/writer/API/调用边。跨Node在线去重/身份历史、自然人数/精确连接及F07缺专属来源、calendar/reset轨迹与当前全局执行仍后继，不宣称完整Function。 #2075每Node最近在线身份只走原latest/detail/Dashboard，不扩本范围历史或跨Node身份聚合。 |
| Result / debug | 安全范围/空范围、真实零/成功[]/scope不可用/缺行、traffic与来源错误和整体HTTP/SQL失败分列；无区间SUM/速率/当前资格判定。 中央B非法范围/cursor400、依赖503、真实SQL/parse500保cause/无partial；空[]不表示当前Client不存在或真实零流量。 |
| Minimal verification | Node原证明见docs/pm/PM09/workers/node-traffic-history.md；三scope公共projection/reader/API/同库composition、v3绑定与固定上界真续页、正常Statistics历史ID发现/选择/缺行不补零、SQL失败恢复及同DB-key重开、PM预先不同输入本人亲验见docs/pm/PM09/workers/node-scope-history.md；不重跑旧writer/Core矩阵。 中央B正入账历史的同tx/范围/真实分页、正常Controller与独立Statistics、新DB-key预选输入和PM本人生产亲验材料见 docs/pm/PM10/workers/client-b-history.md；不从raw回填，未改Core/Apply/F12矩阵按原版本复用。 #2073在同一已加载原事件上提供全体/Client/来源Node三视图的精度、后页新组/未完小计/耗尽、失败恢复/新上界重读与原明细/来源隔离；最小参数化正常Controller/defaultpoll/认证SSH-CLI-Agent/嵌入SPA、PM派工前不同input-oracle/新DB-key本人亲验及同库新进程-browser材料取 docs/pm/PM16/workers/client-b-overview.md；不重做旧writer/Core/reset矩阵。 |
| Worker task | docs/pm/PM09/workers/node-traffic-history.md;docs/pm/PM09/workers/node-resource-history.md;docs/pm/PM09/workers/node-scope-history.md;docs/pm/PM10/workers/client-b-history.md;docs/pm/PM16/workers/client-b-overview.md |
| Paths | internal/controller/dashboard/node_traffic_history.go;internal/controller/telemetry/traffic_history.go;internal/controller/httpapi/dashboard/node_traffic_history.go;internal/controller/app/node_traffic_history_integration_test.go;internal/controller/telemetry/scope_history.go;internal/controller/telemetry/scope_history_test.go;internal/controller/dashboard/node_scope_history.go;internal/controller/httpapi/dashboard/node_scope_history.go;internal/controller/httpapi/dashboard/node_scope_history_test.go;internal/controller/app/node_scope_history_integration_test.go;internal/controller/dashboard/client_traffic_history.go;internal/controller/dashboard/client_traffic_history_test.go;internal/controller/httpapi/dashboard/client_traffic_history.go;internal/controller/httpapi/dashboard/client_traffic_history_test.go;internal/controller/app/client_traffic_history_integration_test.go |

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
| Responsibility | Dashboard summary、全部Node管理健康/逐入口代理检查、最近system/Xray、traffic四scope及每Node在线Client身份、中心当前A设置；#2079在原各卡同份详情直接取跨Node最近保存原身份并集、全部来源/三时间/覆盖。时间范围history、中央B已在独立Statistics交付，取各唯一合同；自然人数/精确连接、专属来源、其他计量聚合和rich最近Task仍原owner后继，不称完整Dashboard。 |
| Input | 真实summary与C28-F02全部配置Node卡目录、每卡原getNodeDetail同一次安全历史观察/读状态、原30秒refreshKey与显式重读；独立中心当前A设置保持，无身份目录依赖。 |
| Output | Dashboard原Node卡/资源/traffic/A及每Node原在线ClientID列表保持；跨Node原ID精确去重集合/数量，每ID全部实际来源Node和各观察source/revision/Core/version、observed_at/received_at/同次read_at，成功覆盖/未取得原因与加载、失败、无Node分开。 |
| Caller / actor | React router/user interaction |
| Calls | C02-F58;C28-F02;C02-F14;C02-F10;C02-F01 |
| State / side effect | 正常REST每30秒纯读summary与全部配置Node卡，模块独立错误；明确入口/现有用户/advertised-TLS选择；已存入口离开当前草稿仍初始勾选、可显式取消，经原Save完整PUT停止该项且保其余原值/记录，最后一项[]，Cancel/刷新零写，手动一次POST后读取真实Task终态。原管理90秒与代理12分钟stale/未选/blocked/unsupported、固定目标及来源保持，不从管理ready推代理成功；API/选择/卸载隔离迟到。每卡原getNodeDetail同份system八段/Xray四段/traffic四scope/可缺xray_online沿30秒及原详情重读，精确64位string/原单位/ScopeID/全部历史原行/row时间保持；缺观察、字段null/unavailable、空、段error及HTTP错分开，资源错不遮原健康/选择/Task。client本地贡献不冒中央B或人数，原Binding不裁剪。中心当前A另经原GET traffic-policy→C23-F01附属GetNodePolicy，loading/error/404/原重读独立，0非无限；历史cycle与当前设置不相减为余额/百分比、当前允许或执行。每Node原在线ClientID/长度、source/revision/Core/version、observed_at/received_at/read_at保真；可信成功空才[]/0，旧缺段/未启用/缺源/跨代/RPC或身份失败独立不可用。#2079只对当前各卡同次详情的成功client_ids按原字符串相等取跨Node并集，不trim/case-fold/email重联或查当前Client/Binding；全部ID与每ID全部实际来源Node/各自七字段三时间可读，无topN/静默截断。目录本次成功、至少一Node且全部当前在线段成功才完整覆盖，全部成功空才总数0；无Node单列，部分只显示已取得集合/部分覆盖及Node分母/未取得原因，部分空与无来源/加载/目录或详情错不填总数0。API含A→B→A、目录/Node移出移入、30秒刷新、局部显式重读与卸载隔离迟到；新读开始或失败不拿旧成功冒本次完整。不同Node是不同采样时刻的最近保存观察，非共同瞬时、当前全局在线、自然人数/IP/设备/连接数或持续在线，不推当前ready/代理/应用/施限。复用原详情请求与timer，无额外GET/backend/采集/cache/请求平台/身份目录/SSH/Task/业务写，不调用会SSH的getNodeTraffic，原健康/代理/资源/计量/独立A保持。已交独立Statistics范围history/中央B取原各合同；精确连接/入口归属/专属来源、自然人数和rich最近Task仍原owner，本片不完成全部Dashboard。 |
| Result / debug | 原模块/Node错误保持；跨Node覆盖区分目录加载/错误、未完成、缺观察/旧缺段/段失败及HTTP错，缺错不填0或局部冒完整；不公开IP、boot/file/API或认证。 |
| Minimal verification | 按本函数明确行为选择最小验证；无固定单元/集成数量、覆盖率或形式 Gate。 #2056公共seam/真实双入口/Task/纯读/重开及发行证据见 docs/pm/PM09/workers/node-health-probe.md。 #2061公共UI覆盖原值/单位/精度/零/未知错误和迟到隔离，正常Controller嵌入SPA经真实原polling/新DB-key展示两Node与同key重开，GET无新增动作；材料与PM独立输入亲验见 docs/pm/PM16/workers/dashboard-node-resources.md。 #2063四scope/当前A公共行为与正常embeddedSPA、真实VM默认polling→同库BLOB→原GET、独立读错恢复/同key重开及实际30秒GET的材料和PM独立输入亲验见 docs/pm/PM16/workers/dashboard-node-traffic.md。 #2075可缺/坏段隔离、成功目标关联/安全ID和错误、原GetNodeDetail同份consumer、真实官方VLESS双流/HY2→CLI/raw/HTTP/Dashboard及同DB-key回看/读取失败恢复/PM预先不同输入亲验材料见 docs/pm/PM09/workers/node-online-observation.md。 #2079最小公共组件及PM本人原交互/TS/normalbuild通过；PM派工前不同Cedar/Larch原身份/四marker/新DB-key正常embeddedSPA/defaultpoll/官方Core两真实独立Node/source，各卡2/并集3/共享全部来源三时间，原30秒/两重读/A独立、真实500恢复、同DB-key新进程browser、59 GET及46schema/22表/76行全库BLOB保持，原VM资源恢复；材料/亲验取docs/pm/PM16/workers/dashboard-online-overview.md。 |
| Worker task | C29-F01;docs/pm/PM09/workers/node-health-probe.md;docs/pm/PM16/workers/dashboard-node-resources.md;docs/pm/PM16/workers/dashboard-node-traffic.md;docs/pm/PM09/workers/node-online-observation.md;docs/pm/PM16/workers/dashboard-online-overview.md |
| Paths | web/src/pages/DashboardPage.tsx;web/src/components/ProbeSelections.tsx;web/src/features/dashboard/NodeResources.tsx;web/src/pages/DashboardPage.test.tsx;web/tests/DashboardNodeResources.component.test.mjs;tools/verification/dashboard-node-resources.py;web/src/features/dashboard/NodeTrafficQuota.tsx;web/tests/DashboardNodeTrafficQuota.component.test.mjs;tools/verification/dashboard-node-traffic.py;web/src/api/types.ts;web/src/api/restApiClient.ts;web/src/api/node-detail.test.ts;tools/verification/node-online-observation.py;tools/verification/node-online-observation.browser.mjs;tools/verification/node-online-observation.example.json;web/src/features/dashboard/OnlineIdentityOverview.tsx;web/tests/DashboardOnlineIdentityOverview.component.test.mjs;tools/verification/dashboard-online-overview.py;tools/verification/dashboard-online-overview.browser.mjs;tools/verification/dashboard-online-overview.example.json |

## C29-F02 — `NodesPage()`

| Field | Current contract |
|---|---|
| Owner | PM16 / Web Application & Operations UI |
| Kind / points | ui / 2 |
| Responsibility | 在已有 NodesPage 提供持久 Node/Credential 明确选择/创建、显式 fresh SSH/首信任或变化确认、精确 Bootstrap 与手动 exact Task；保独立 Node A/三 mode 保存重读及逐 Node 结果。#1995 独立 NodeClone section 一次 POST，Web 不拼 Document/身份或分步保存；#2001 已有 Node 四字段变化 PATCH/真实列表管理目标刷新。#2005 现有安全凭据明确编辑 name/type 与可选替换 username/secret，消费原 C02-F74 保存同 ID并真实安全列表回读、关联管理前提失效，不建第二 provider。 #2007 已读安全凭据的明确单目标/最终确认，消费原 C02-F75 bodyless exact-ID DELETE/SQLite RESTRICT，同 ID DeleteReport 与真实 list、创建/NodeEdit/Clone安全选择刷新。 #2009正常Nodes明确已有exact NodeID/alias/host/port最终确认，安全删除未投入使用中心Node，后端原子十来源保护（含node_observations及node_traffic_history）；完整Node级联/远端卸载仍后继。 #2011正常列表明确打开/关闭/重读已保存详情，来源/中心收到时间/逐行时间/error/unavailable及历史确认分开显示。 正常Nodes显式A fixed/daily/weekly/monthly保存/关闭/恢复与安全历史周期详情；B自动周期沿独立Clients页和中央owner。 #2121原Clone section复用共享ordinary VLESS整份资格，Node/A/原管理入口保持。 |
| Input | 真实持久Node列表和用户明确选择的Node；独立A GET/PATCH quota_bytes/node_usage_mode，初始表单mode=sum_in_out但quota无默认。 新网页管理链：真实七字段Node列表；安全四字段CredentialView选择/显式创建，Node Create精确alias/host/port/credential；path SSH test与typed trust challenge；用户明确node_release/Core type/version/API；原独立A入口保持。 #1995 Clone source Node与明确五个new字段/已有credential；getNodeQuota纯读确认显示source A实际值或missing，不用Draft GET初始化clone源。 #2001当前持久Node的alias/host/ssh_port/已有credential_id，按实际值仅变化字段；exact encoded NodeID，安全CredentialView，不使用create port/credential别名。 #2005 已读取四字段 CredentialView 的 exact ID/name/type；仅变化 name/type，可选非空新 username/secret 原 UTF-8，空替换省略保持，无 Trim/Base64/defaultroot。 #2007 当前本源成功读取的安全四字段 CredentialView，exact credential ID/name/type 与用户最终确认；不收 Node/secret/自动解绑或批量选择。 #2009本API source成功读取的七字段NodeSummary/exact ID/alias/host/sshPort与用户最终confirm，bodyless/noquery DELETE path一次编码；不使用create输入/alias替代或本地猜测可删。 #2048/#2160正常NodeQuotaEditor明确开关、fixed/daily/weekly/monthly选择、首UTC；仅fixed输入正整数秒；初始不开启/无默认时间，未编辑计划PATCH省略，null关闭，失败保实际输入。 #2121 Clone源两P0 inbound/原六加ordinary RAW/XHTTP/WS/gRPC matching，仍原五显式字段，不新增页面source gate。 新节点安装可选 sing-box、固定 1.14.4 和明确 Node 候选发行。 |
| Output | 已有Node表保留；显示真实中心策略readback和本次逐Node保存/适用/执行/partial/unknown，无结果来源时显示运行未核对。 新网页管理链：已有Node表/A编辑保留；显示持久创建ID、fresh SSH六字段结果或变化确认、精确Bootstrap接受Task ID及手动读取九字段真实终态。 #1995实际new NodeID/Draft版本/source版本/A或未配置、刷新列表与原Xray/Clients链接，失败保五输入/code/request_id。 #2001原大写完整persisted Node七字段及code/request_id；成功读真实列表/管理目标，失败保编辑输入，保存与运行分列。 #2005 同 ID 原 id/name/type/updated_at 四字段和真实 list；失败保替换输入与安全 code/request_id，未知可能提交不重放，保存/列表重读结果分开。 #2007 原 HTTP200 DeleteReport 恰含同 ID；已删除与真实 list/相关 selector 重读失败分列，取消零请求，失败保原确认与安全 code/request_id，未知不重放。 #2009同ID单字段DeleteReport、确定删除事实与真实Node list失败分列；409占用、404缺失、SQL原500/cause/request_id安全显示，失败保原confirm/输入，unknown可能提交不重放。 A保存/本次sync与NodeDetails独立cycle历史区分列：已收到plan/last逻辑边界/实际commit/那次execution/phase、observed/received/read时间；关闭保历史不称仍安排。 #2121 Clone仍原四结果/真实新ID，完整Document只APIAddress，A quota-mode不复制任何kind的current/recent计划。 #2121当前Clone wire：node_policy为null或精确{node_id,quota_bytes,node_usage_mode,reset_policy:null}四键；node_id对应实际new NodeID、quota/mode保原义及lossless整数，任何kind的current/recent计划不复制。Clone REST仅本方法严格四键/null，缺字段/非null计划/未知字段拒绝，不加旧三键兼容或fallback、不扩共享isNodeQuota。 #2292 详情同源显示已存采样时 sing-box 版本和真实来源，失败/缺段与节点/代际未知，不补造运行时刻。 |
| Caller / actor | React router/user interaction |
| Calls | C02-F08;C02-F01;C02-F71;C02-F72;C02-F09;C02-F13;C02-F15;C02-F56;C02-F37;C02-F38;C02-F16;C02-F11;C02-F74;C02-F75;C02-F12;C02-F10 |
| State / side effect | 独立A路径：只消费真实ApiClient；政策与Draft/Node metadata独立。missing policy显示未配置并允许显式初建；切换Node/编辑/GET重读清除旧执行声明，迟到响应不覆盖新目标。HTTP200仅中心保存成功；重开不从旧结果/cache/row推断节点已执行。正常配置Push仍在原Deployments入口明确触发。 新网页管理链：生产只消费same-origin真实ApiClient，同Controller/DB/SSH；不预埋Node/credential/host-key证明网页创建。凭据 secret 只在显式创建或 #2005 替换控件/请求内存，不入结果/URL/log/Task/storage/持久 cache；新增mock/unavailable方法诚实不可用。确认显示旧地址(legacy可未知)/指纹与本次观察，取消无副作用，确认后不自动测试/安装。Bootstrap只送既有node_release/core，无默认API/URL/arch或业务Draft/A-B/source/revision/Push；202仅接受，getTaskRecord手动读取原POST关联id，kind/payload保持opaque。切换目标/编辑后清旧结果，迟到响应不覆盖新目标；保留接受Task及真实原目标关联。既有A中心保存/适用/执行/partial/unknown规则不变，不据管理成功推断业务已运行或全节点ready。 本次Node A读/reset：真实目标首次/显式读取持久四scope和行时间，完整采集未知；独立bodyless reset、202 exact Task手动读取与明确刷新。保策略编辑/旧目标关联，迟到回复隔离；null不填0，历史/Client本地贡献不称B周期，reset不称全部放行。 source/input/ApiClient/cancel/unmount沿request-token使旧确认/结果/迟到响应失效；确认显示A quota/mode或缺失及0原义/仅中心保存，取消零写。Clone不自动导航/关联/Compile/SSH/Bootstrap/Push，后续原Save/Clients显式已有身份/新Controller-browser sameDBkey Compile。旧添加管理/A/traffic入口保持。 #2001无变化不发空PATCH，Cancel仅本地且零写；目标/重读/API/卸载/新编辑隔离迟到Save及安全凭据结果，不自动重发或声称撤销服务器写入。同目标管理在途禁止进入编辑，编辑期间禁止启动同目标管理；连接资料保存或API换源失效旧SSH/challenge/安装输入，原Task保原Node/Task关联。新API pending/failed不消费旧目标/凭据，只有本源列表/安全凭据成功才操作，迟到旧列表不恢复；同API刷新/alias-only保原管理输入，Clone局部换源重置、独立A/历史保持。原Get/merge/Update/connection-change Close保持；host/port只将既有trust confirmed=false/version+1，credentialID仅清pool不改host trust，alias-only保持。除目标变化字段/time及trust两列外，15表/schema、Draft/version/applied/revision、Client/Binding、独立A/B/账本/水位、Task/snapshot/templates/credentials与其它Node保持，保存不自动SSH/confirm/bootstrap/Compile/Push；polling原样。 #2005 用户明确现有凭据/本地副本/显式 Save，无变化或保存前 Cancel 零 PATCH；成功/取消/换目标/API/unmount 清替换秘密。target/API/显式凭据重读/Cancel/unmount 沿 request token 隔离迟到 list/Save，重读后用户再明确打开，不整页 remount 清独立 A/历史。当前关联 Node 管理在途与 editor 局部互斥；认证成功或可能已提交的未知结果只对 credentialId 匹配管理目标清旧 SSH/challenge/安装前提，name-only 与真实明确失败保原有效输入，原 Task 保原 Node关联。safe view 无旧 username，UI 非空替换不得推相等；后端实际认证失效仍原 #2003。仅目标 credential 本次明确字段/time 可变，ID/CreatedAt/其他 credential、全部 Node trust/metadata及独立15表/schema保持；无保存自动管理/Compile/Push，不从成功称全部旧连接已关或配置已运行。 #2007 原 exact encoded ID 路径唯一目标，DELETE 无 body/query，单次确认一次请求，无引用才删单一 credential 行。真实 Node 引用私有码 CREDENTIAL_IN_USE 经原 common 实际为 HTTP500 INTERNAL_ERROR/generic message；不伪称409、不改 Go/common，不自动解绑/删Node/级联/新pool失效或远端动作。失败保原确认与独立输入，unknown 可能已提交而不重放；成功真实 list 及本页创建/NodeEdit/Clone安全选择重读，pending/failed 不消费旧 credential；同API安全重读保幸存explicit Clone确认/既有saved receipt/error和其它输入，已删选择才清无效确认/result，迟到quota-save隔离。删除确认与同凭据编辑、相关保存局部互斥，真实 DELETE/Save settle 前 Cancel/Refresh/目标变化不能解同源对象锁，API A→B→A/目标/重读/取消/unmount 隔离迟到结果，不整页 remount。原管理 test/challenge/安装输入、接受 Task 的原 ID/Node、独立 A/history 保持；除明确已删 credential 行外全15表/全部行列及完整schema保持，原polling开启，采样诊断与独立写入分列。 #2009从当前源成功list明确选择一个persisted Node；最终confirm一次一次DELETE，Cancel零请求。当前源list pending/failed不能拿旧候选发新Node动作。成功真实list刷新，仅已删management/edit/Clone源/A-traffic目标失效；幸存输入/explicit Clone确认-receipt-error/accepted Task原Node/独立A-history保持，不能整页remount。exactNode+API source与NodeEdit Save、SSH test/confirm/Bootstrap、Clone源quota/read/save、A read/save、traffic read/reset双向局部互斥到actual settle；Cancel/Refresh/隐藏重开不能释放在途锁。API A→B→A/目标/重读/unmount迟到隔离，failed保原confirm显式恢复、unknown不自动重放，显式重读只读。C02-F12沿C01-F09同原tx检查十来源（含node_observations及node_traffic_history）任何empty/disabled/zero/终态无行才删Node；不自动解绑/删credential/附属行/新pool失效/SSH/Bootstrap/Compile/Push，原polling和其它provider保持。 #2009交付时的八来源/ABORT证明保持原范围；#2011新增node_observations来源/FK证明，不重写旧验收。 getNodeDetail/SavedNodeDetail消费新GET安全DTO；64位精确字符串，不从旧rich getNode/mock合成事实。target/source ABA/重读/关闭/unmount拒绝迟到结果；保管理输入、幸存Clone、独立A和原Task关联。未采集与HTTP错误分开，显式重读仅中心只读，不SSH/F11/F12/写入，不称当前online/ready/执行。 #2048复用原A GET/PATCH与bodylessNodeDetail GET，quota/mode-only不默改plan，同计划恢复不重算anchor。新plan须未来首边界；safe历史interval十进制string，缺/坏段未知，重读不SSH/采集/写/入账/施限。中心saved、本次sync、Node收到/commit/那次执行各有独立事实，历史complete不推现在在线/执行或完整ready。 #2065仅新增node_traffic_history任意行的同tx占用来源及FK RESTRICT；仅history引用也拒绝，原确认/冲突/common/genericDelete和历史验收不改，无历史级联清理。 #2121普通整份资格/完整typed-opaque-presence及ID-tag引用保值见docs/pm/PM15/workers/vless-node-reuse.md，source后续Save/A不联动；Clone不复制源身份/历史/applied/资源，原所有管理和独立A入口保持。 #2160日历保存精确两键，无默认UTC/interval或expiry推导；切kind后仅fixed校验秒，未编辑plan省略/明确null关闭。原目标/API ABA、失败保编辑与独立pure GET保持，不增timer/retry/cache。 #2292 仅原节点详情 GET：可信实例保原字节/版本/Node UTC；实例失败/缺段且可信独立runtime则明确独立来源、无该段节点时刻；generation_mismatch 不声称共同版本。历史、接收/读取、各错误、原选择/重读隔离保留，零业务写。 |
| Result / debug | 独立A路径：显示本次sync节点saved=true/false/unknown、applicability/execution/实际safe报告、failure_phase与safe transport错误；保存失败保输入/code/request_id，回执丢失不自动重放。 新网页管理链：显示真实id/endpoint/SSH结果、safe trust指纹/code/request_id、Bootstrap Task原status/phase/progress/opaque payload；仅本次已关联Bootstrap succeeded/completed可称管理完成，failed/unknown不自动重放。 #1995克隆确认源A实际值/缺失与0原义，commit结果显示newID/Draft/source版本/A，失败保input/code/request_id；source/input/API/cancel/unmount失效迟到结果，无自动关联/Compile/Push。 #2001失败分别显示safe code/request_id且保输入；成功为中心Node保存与列表/管理目标回读，不推断连接认证/应用完成；unknown不重放。 #2005 exact 凭据目标/安全四字段、保存与 list 重读分开；保存失败分别显示 code/request_id且保输入，unknown 可能提交保输入/不重放，关联旧认证前提失效后提示用户显式再测。 #2007 确认显示当前 safe ID/name/type、仅单对象删除与引用保护；真实 same-ID report 和 list 重读状态分开。原引用/SQL失败显示原 INTERNAL_ERROR/message/request_id，不推断具体引用原因；未知结果明确未核对，不重放。 #2009删除与list重读/安全code-request_id/unknown分列，只有确定commit称已删除；不将界面fixture/history哨兵称新远端或cache证明。 本轮ordinary整份资格复用原诊断；完整配置/身份/策略保全与保存-Compile-运行分层按docs/pm/PM15/workers/vless-node-reuse.md。 |
| Minimal verification | 本能力真实公开init/同库counter、显式A/B保存重读、SSH/CLI/UDS/Agent/官方Core及逐Node执行/partial证据与PM独立验收见[唯一任务](../pm/PM10/workers/explicit-policy-entry.md#执行与交付证据)。不预置策略/counter冒首次Push，不重跑历史完整矩阵。 #1995 PM独立26阶段fresh DB-key正常Nodes/原Xray Save/Clients显式已有GlobalClient/同DB-key新Controller-browser两P0身份Compile、新Node已写后真实SQL500全15表/schema零partial及显式retry；九Go包无skip、REST-page/TS/normalbuild均0；完整输入/oracle/实际命令与polling限制见 docs/pm/PM15/workers/node-clone.md 和原Issue1995/PR1996。不重验accepted历史网络矩阵。 #2001独立验收取docs/pm/PM16/workers/node-edit.md：PM本人完整fixed diff/provider/11source/输入/预先oracle审查，以不同新literal/freshDB-key正常SPA亲跑Cancel/no-change零写、alias-only/credential-only/host-port-credential三真实Save/exactID/presence/原大写7字段/真实列表管理目标，8pure+4启动关闭跨度完整15表/schema保全及同DB-key新Controller-browser三Node实际控件回读通过。本人REST/公共Nodes/NodeEdit/Clone/A/traffic/reset/TS/normalbuild通过；API pending/failed旧目标不可Save、迟到A列表不恢复，旧SSH/challenge/安装前提失效和原Task关联分别核。管理HTTP仅fixture、历史revision/applied/Task为保全哨兵，polling原样且本fixture隔离不推生产不写；不重跑旧accepted网络矩阵。 #2005 独立验收见 docs/pm/PM16/workers/credential-edit.md：PM本人完整fixed diff/provider/全部source与预先输入oracle审查，以不同新literal/freshDB-key亲跑正常embedded SPA→原HTTP→真实SQLite，18条实际结果包括Cancel/no-change零写、name-only/原UTF8-LF username-password/private_key四次成功Save、真AFTER UPDATE abort保输入/code-request_id/零partial及原Save明确恢复、14阶段全15非空表/schema保持、同DB-key新Controller/browser实际安全四字段控件和空替换回读、两种新认证的原显式fresh SSH消费。八组受影响REST/component/Nodes/NodeEdit-Clone/A/traffic/reset/TS和normalbuild通过；真实Save settle前exactID/source管理锁、API A→B→A/目标/重读/Cancel/unmount迟到隔离、saved与list失败分列、不消费pending/failed旧list、success/unknown关联旧前提失效、name-only/明确failure保输入及精确原Task关联/A-history保持已核。#2003完整缓存/late-generation按未改provider复用，新SSHTest主动Close只证认证消费；历史Task/revision/applied与管理HTTPfixture仅保全/交互，polling原样、4真实xnode采样exit127与独立0写分列，不推生产不写。必要source/input/新DB-key/binary/raw与准确命令取本题原材料入口。 #2007 独立验收见 docs/pm/PM16/workers/credential-delete.md：PM本人完整fixed/provider/六source与预先独立input-oracle实读，用不同派工前literal/freshDB-key亲跑正常embedded SPA→原HTTP→真实SQLite，25结果/16完整快照/全15非空表通过。Cancel零写、password/private_key两种无引用单删/bodyless exact encoded ID/同ID单字段报告/三个真实safe selector；真Node引用原HTTP500 INTERNAL_ERROR/generic/request_id及真AFTER DELETE非FK ABORT零partial保原确认/显式恢复；全schema原33每条SQL加唯一trigger34、failure完整34不变、remove原33相等，50→47行仅三个目标credential行消失，其他所有行列/BLOB和四启动/关闭跨度保持。同DB-key新Controller/browser列出两幸存ID、三个实际selector显式选private_key幸存项及空替换秘密回读。八组PM REST/Nodes/NodeEdit-Clone/CredentialEdit/A/traffic/reset/TS及normalbuild通过，actual settle exactID/source双向锁、API ABA/目标/重读/Cancel/unmount迟到隔离、pending/failed旧选择不可Save、失败恢复/unknown不重放、saved/list失败分列已核；幸存Clone确认/回执/error、typed信任candidate/旧endpoint-version、管理输入/Task原ID-Node及独立A保持。原polling六实际connection-refused诊断与snapshot独立0写分列，不推生产不能写。仅normalSPA/HTTP/SQLite与fixture交互，不新证SSH/Core/Compile/Push或重跑旧2003缓存矩阵，2005/2001/2003原证明按未改provider复用。必要source/input/新DB-key/normalbinary/raw/hash与准确命令取本题原入口。 #2009已由同Role接续PM独立完整审fixed/provider/四source及派工前不同literal外部input/expected/oracle，用新DB-key-normalbinary亲跑正常embedded SPA/原HTTP/SQLite通过：40浏览器结果/19完整快照/15非空表全行列BLOB/fullschema，真实误建/Cancel零DELETE/exact单删同ID单字段与真list/emptyDraft-zeroA占用409/AFTER DELETE非FK先写后ABORT零partial原confirm显式恢复/同key新Controller-browser已删缺席及幸存控件回读。全schema33→34→33仅显式trigger，18完整相邻比较含两shutdown只准明确Node Create/Delete差量；11polling诊断与独立其它表0写分列，12正常命令及runner exit0。原五Go八guard逐表/真实事务及七Web REST-component-TS-normalbuild成功raw按未变产品复用，旧exit143原失败保留；typedtrust/Task/history仅保全交互，不新证SSH/Core/cache。完整外部输入/source/hash/命令与限制取 docs/pm/PM02/workers/unused-node-delete.md#pm-独立验收与收口。 PM正常embeddedSPA新DB/key及同库重开、真实HTTP500手动恢复；详情组件/REST精度/来源ABA与原NodesPage组件通过。 #2048 fixed实际行为、正常UI/原同步/VM离线Core、真实事务回滚及同库历史读回的独立证明见[唯一任务](../pm/PM10/workers/node-a-auto-cycle.md#pm-独立验收与产品收口)。 #2121新增ordinary整份Clone及原Save/实际新PID-profile-controls/full12/全当前schema保全的独立证明取docs/pm/PM15/workers/vless-node-reuse.md，原#1995及其它已验能力按各自版本复用。 #2121必要Clone REST精确四键/reset_policy:null及null策略、0/大整数保持，缺字段/非null计划/额外字段拒绝；原正常Nodes成功消费的PM独立亲验证据见本任务PM验收节。 #2160已通过shared日周月边界/短月恢复/纳秒与fixed兼容、原A/B真实SQLite后段回滚/迟报/重复/重开、正常两页和官方Core。PM派前不同Ibis literal/新DB-key独立亲验A离线/B正常cadence、当次收据、四纯GET/26表差量归因、真读错恢复/六控件、同key新PID与原calendar载体；原失败和范围见[日历合同](../pm/PM10/workers/calendar-auto-cycle.md#pm-独立验收与产品收口)。旧完整恢复/WARP矩阵按未变版本复用。 |
| Paths | web/src/pages/NodesPage.tsx;web/src/features/nodes/NodeOnboarding.tsx;web/src/features/nodes/SSHTrustConfirmation.tsx;web/src/api;web/src/hooks/useApiData.ts;web/src/features/traffic/NodeQuotaEditor.tsx;web/src/features/traffic/PolicyResults.tsx;web/src/features/nodes/NodeClone.tsx;web/src/features/nodes/NodeClone.test.tsx;web/src/api/node-clone.test.ts;web/src/features/nodes/NodeEdit.tsx;web/src/api/node-update.test.ts;web/tests/NodeEdit.component.test.mjs;web/tests/NodesPage.component.test.mjs;web/src/features/nodes/CredentialEdit.tsx;web/src/api/credential-update.test.ts;web/tests/CredentialEdit.component.test.mjs;web/src/features/nodes/CredentialDelete.tsx;web/src/api/credential-delete.test.ts;web/tests/CredentialDelete.component.test.mjs;web/src/features/nodes/NodeDelete.tsx;web/src/api/node-delete.test.ts;web/tests/NodeDelete.component.test.mjs;web/src/features/traffic/NodeTrafficPanel.tsx;web/src/features/traffic/NodeResetPanel.tsx;web/tests/NodeTrafficPanel.component.test.mjs;web/tests/NodeResetPanel.component.test.mjs;web/src/features/nodes/NodeDetails.tsx;web/src/api/node-detail.test.ts;web/tests/NodeDetails.component.test.mjs;web/src/api/node-cycle.test.ts;web/tests/NodeCycle.component.test.mjs;web/src/features/nodes/SingBoxInstanceTraffic.tsx;web/tests/SingBoxInstanceTraffic.component.test.mjs |
| Worker task | docs/pm/PM10/workers/node-a-traffic.md;docs/pm/PM15/workers/node-clone.md;docs/pm/PM16/workers/node-edit.md;docs/pm/PM16/workers/credential-edit.md;docs/pm/PM16/workers/credential-delete.md;docs/pm/PM02/workers/unused-node-delete.md;docs/pm/PM09/workers/node-latest-details.md;docs/pm/PM10/workers/node-a-auto-cycle.md;docs/pm/PM15/workers/vless-node-reuse.md;docs/pm/PM10/workers/calendar-auto-cycle.md |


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
| Responsibility | #2293 原内核版本面板明确读取当前所选Node/Core现存受管官件，目录/历史Task/运行采样/草稿分别表达。 #2147 正常WARP账户参数consumer及原唯一保存/编译/显式应用工作区，不拼最终JSON或增加账户库； 负责正常Node Xray工作区的真实Node选择、四组typed JSON编辑、显式Save/重读/Validate/完整Compile、保存对中心applied的Diff和明确历史Document恢复；完整目标仍含入站/出站/客户端及transport/security分栏，所有当前子集沿唯一保存生成链，不把保存、预览或Task接受称节点应用。C29-F05现有两P0基础四字段/VLESS协议与组合、RAW十叶/XHTTP27及唯一同级XMUX6、WS5/gRPC8、HY2 timeout-Masquerade、TLS16-证书6/REALITY9、显式中心keypair-ShortID、Sockopt20-HE4-custom6-XFF、FinalMask-QUIC-Hop、本地Create/Copy与保存源跨NodeCopy保持。普通两P0入站专用单删与原Clients明确单ID关联处理/原Save-重开-完整Compile由 docs/pm/PM16/workers/inbound-delete-form.md 统一；原JSON/完整assign已有业务表达能力，新入口提供明确对象/确认/成员责任，不实现C12-F03或自动关联副作用。C29-F06保七P0共同Basic/Mux、六拨号Sockopt、Freedom-Blackhole完整已有控件含final_rules、SOCKS-HTTP五连接、WireGuard五组、HY2上游Auth-TLS-FinalMask、普通VLESS六连接/RAW-XHTTP-WS-gRPC/TLS-REALITY/FinalMask/组合/独立DownloadSettings、普通及原六Create-Copy-Delete和全部typed ID-tag含一层download引用保护；内部service_uuid门槛不放宽。保存源普通VLESS跨NodeCopy/三独立引用取PM15 cross-node-vless-outbound-copy，模板/Clone取各原PM15合同；源码/字段/原独立证明边界保于本行input-output-state-test和原任务。Web只消费真实REST/同份local，不造最终JSON/身份/账本/第二truth；PM04身份Binding、PM17持久与冻结、PM05/06模型编译、PM11内部Relay永久ownership保持。Profile/完整协议转换/完整内部Relay及未交目标仍归原owner，不从旧片验收推全范围；各片Core/网络/Push证明限原任务，当前local交互不扩。 #2165 原Xray工作区CoreVersionPanel明确版本/确认安装与局部Submit，仍原显式Save/Push。 |
| Input | #2201正常CF准备读取同Node saved hostname/明确Profile与当前完整local inbounds/outbounds；参数和API完整typed Add值见 docs/pm/PM12/workers/cfxhttp-preset.md。 #2147 正常Generate或三字段账户Import的同次typed WG与当前local文本/Node/API/pending； #2115 原Delete当前同Node local lossless in/out arrays/string外层ID-tag-protocol，原六保持，新增普通VLESS直接复用readVLESSUpstreamObjects成功边界：plain vless、service_uuid absent/null/空string、raw/Raw-xhttp/XHTTP-ws/WS-grpc/GRPC matching plain对象、security none或对应TLS/Reality plain对象。内部非空/双源/任何非string及坏matching排除；upstream id缺/null/空仍可删，不加认证/Compile/业务validator。初始空明确选择实际index；所选空/重复ID-tag与全部存活typed exact ID/tag含一层download dialer/current full路径保持，不trim/递归/级联。完整合同 docs/pm/PM16/workers/outbound-vless-delete-form.md。 #2109原Add同当前texts.outbounds普通对象数组，新增普通VLESS显式protocol/tag/transport raw-xhttp-ws-grpc/security none-tls-reality，三选择初始空；tag非空原string不trim/命名/去重，WS+REALITY要求显式纠正不联改。全local IDs首空闲outbound-n；仅matching空transport/security arm，none无active安全arm，无连接认证/高级/默认路由预填。现普通六字段/Basic/matching参数/advanced可选择并明确补齐，service_uuid内部来源保持；完整输入/来源/Caller材料接口见 docs/pm/PM16/workers/outbound-vless-create-form.md。 普通VLESS#2091仅当前texts.outbounds明确已有普通VLESS、transport.Kind=xhttp/matching XHTTP对象及原matching security；沿原普通source reader，service_uuid absent/null/空为空来源，内部/双来源/非string不转换，id缺/null/空仍可原六字段恢复。仅vless.transport.XHTTP原27成员与唯一同级outbounds[].xmux六成员；真实身份/Kind只读。精确原Go名、string/bool/Headers、六int32 integer-or-range-string、signed int32/int64及必要输入表示见 docs/pm/PM16/workers/outbound-vless-xhttp-form.md。 普通VLESS#2089仅当前texts.outbounds明确已有普通VLESS、transport.Kind=xhttp/grpc且matching XHTTP/GRPC普通对象、security.Kind=reality/Reality普通对象；沿#2083来源reader，service_uuid absent-null-空为空来源，内部/双来源/非string不转换，id缺-null-空仍可原六字段恢复。仅Reality五原string Fingerprint/ServerName/PublicKey/ShortID/SpiderX，实际身份/Kind只读，不seed/补shape/默认或Core值校验。 普通VLESS#2087只读当前texts.outbounds明确已有普通VLESS/RAW-XHTTP-WS-gRPC matching对象、security.Kind=tls/TLS普通对象；service_uuid absent-null-空沿原空来源，内部/双来源/非string不转换，id缺-null-空仍可原六字段恢复。仅TLS十三键ServerName/ALPN/Fingerprint/PinnedPeerCertSHA256/VerifyPeerCertByName/DisableSystemRoot/AllowInsecure/MinVersion/MaxVersion/CipherSuites/EnableSessionResumption/CurvePreferences/ECHConfigList；ALPN及curves逐行string[]、三bool其余string，不seed/修shape/默认。 普通VLESS#2083六连接字段保持；#2085只取当前texts.outbounds中明确已有普通VLESS、transport.Kind=ws/grpc且matching WS/GRPC普通对象。WS Host/Path原string、Headers map[string]string、AcceptProxyProtocol bool、HeartbeatPeriod uint32；GRPC ServiceName/Authority/UserAgent原string、MultiMode/PermitWithoutStream bool、IdleTimeout/HealthCheckTimeout/InitialWindowsSize signed int32。service_uuid absent/null/空为空来源，非空内部/双来源或非string不转换；id absent/null/空仍能开表单并经原六字段恢复。实际identity/transport/security Kind只读，未改stream/arm/presence/unknown/精确number token保留。 普通VLESS #2081仅现JSON工作区明确outbounds[].vless.id原string/可选level uint32与原连接字段，内部service_uuid来源互斥；入口GlobalClient独立。完整合同 docs/pm/PM05/workers/vless-upstream-draft.md。 真实持久Node选择；GET DraftView及四组typed Document；用户显式编辑/保存/重读/validate/compile；完整消费合同见PM16 workers/draft-workspace-ui.md。 普通两P0显式单删取当前local texts.inbounds、实际Node和原已读DraftView.node_clients；lossless普通对象数组/string id-tag-protocol，明确选择实际index且初选为空；仅VLESS/Hysteria2，所选id/tag非空唯一，别的无关重复不作全局gate，不增加Core/managed来源validator。关联按所选精确ID显示ClientID/Enabled含disabled，不读凭据；已读视图非原子实时冻结，无匹配不保证无引用。完整合同 docs/pm/PM16/workers/inbound-delete-form.md。 显式GET diff只读后台当前保存输入与本次中心applied原版本，不取未保存文本。 显式bodyless GET安全RevisionSummary[]，明确选revision_id并确认POST draft/restore；恢复可从尚无效的本地四组JSON发起。 当前同一份local typed inbounds/outbounds文本；显式选择已有VLESS/Hysteria2并经C29-F05提交tag/listen/port/default_outbound_id四字段，仍沿原Save/重读/Validate/Compile及原显式Push。 InboundConfig.Transport.XHTTP authored 可选字段/整数或范围字符串与同级唯一 XMUX；完整合同见 PM06 xhttp-inbound-fields。 新XHTTP表单只取当前local texts.inbounds，明确已有protocol=vless/transport.Kind=xhttp目标、27 Go-cased XHTTP字段与同级xmux六字段，Keep/Set/Unset及精确类型/presence见PM16 xhttp-inbound-form；身份和transport.Kind只读。 #1863只取当前local texts.inbounds及明确已有protocol=vless/transport.Kind=ws或grpc目标；transport.WS全部五字段、GRPC全部八字段，Keep/Set/Unset、string/bool/map/WS uint32/gRPC signed int32，身份/tag/protocol/Kind只读；完整合同见PM16 ws-grpc-inbound-form。 #1867同texts.inbounds增加明确已有protocol=hysteria2/transport.Kind=hysteria的timeout与Masquerade八字段表单；Version实际值只读，完整对象/字段/presence输入取PM16 hysteria-inbound-form。 #1880仅当前local texts.inbounds与明确已有VLESS/Hysteria2、security.Kind=tls目标；TLS16及Certificates六成员的真实Go名/JSON tag、逐行string[]、uint64与对象/字段动作取PM16 inbound-tls-form；id/tag/protocol/transport.Kind/security.Kind只读。 #1889只取当前local texts.inbounds及明确已有protocol=vless/security.Kind=reality/matching Reality对象；Target/ServerNames/PrivateKey/ShortIDs/Fingerprint/ServerName/PublicKey/ShortID/SpiderX完整九成员，Keep/Set/Unset、逐行string[]及身份/Kind只读详见PM16 inbound-reality-form。 #1892显式Generate经ApiClient.generateRealityKeyPair(signal?)调用无输入bodyless POST；现REALITY目标、local/pending与Node/API生命周期继续绑定。 #1896当前有效VLESS/REALITY表单经ApiClient.generateRealityShortID(signal?)消费无输入bodyless POST生成一个服务端值。 #1898仅当前local已有VLESS/Hysteria2的同级sockopt，完整20/HE4/custom6及精确TFO bool-number/uint64、对象列表交互见PM16 inbound-sockopt-form；身份/Kind只读。 #1900 C29-F04 当前 local texts.inbounds、明确已有 VLESS/Hysteria2 目标和同级 final_mask；TCP/UDP 有序 type string+可选任意 opaque settings JSON，QUIC14 原键及 nested udpHop.ports.range uint32 endpoints/interval int32 endpoints、四 uint64 windows与 signed int64 time/streams，presence/精确整数/只读身份和全部键见 docs/pm/PM16/workers/inbound-finalmask-form.md。 #1903同一local texts.outbounds与明确已有protocol=socks/http目标，address/port/username/password/user_level五snake_case成员Keep/Set/Unset；精确表示/presence/只读身份见 docs/pm/PM16/workers/outbound-proxy-form.md。 #1905已接已有Freedom四常用字段/完整fragment-noises typed成员与Blackhole显式none/http同源表单，原local/Save/同库新进程新浏览器22实际控件回读/Compile由PM独立正常生产亲验通过；完整合同 docs/pm/PM16/workers/outbound-direct-form.md#pm-独立验收与交付。 #2101 在原Direct同一selector/dialog/Submit明确已有Freedom普通对象；final_rules有序普通对象列表Keep/Use/Unset/Add空对象/Remove指定行，每条action原string Keep/Set/Unset、network/ip各有序string列表Keep/Use/Unset/Add空string/Remove、port有序{from:uint32,to:uint32}列表及block_delay可选{from:int32,to:int32}对象/端点Keep/Set/Unset。uint32 0..4294967295/int32 -2147483648..2147483647只检明确Set十进制JSON表示；无默认action/trim/split/过滤/按action联清delay/Core业务validator。原identity五字段只读、Blackhole/其他Freedom成员保持，完整presence/shape/父动作合同 docs/pm/PM16/workers/outbound-freedom-final-rules-form.md。 #1911只取当前local已有protocol=wireguard普通对象；private_key string、addresses有序string[]、peers有序对象(endpoint/public_key string、可选pre_shared_key string)、reserved原Go []byte的Base64 string/null、mtu signed int32；identity五字段只读，完整交互见 docs/pm/PM16/workers/outbound-wireguard-form.md。 #1920同当前local已有protocol=hysteria2、hysteria2普通对象/transport.Kind=hysteria及Hysteria普通对象；address string、port精确整数1..65535、Auth隐藏string、UDPIdleTimeout精确uint32四成员Keep/Set/Unset，原identity五字段/两个实际Version/security.Kind只读；完整合同 docs/pm/PM06/workers/outbound-hysteria-auth.md。 #1922仅当前local已有protocol=hysteria2、hysteria2/security/TLS普通对象且security.Kind=tls；十三原键ServerName/ALPN/MinVersion/MaxVersion/CipherSuites/AllowInsecure/Fingerprint/DisableSystemRoot/EnableSessionResumption/CurvePreferences/PinnedPeerCertSHA256/VerifyPeerCertByName/ECHConfigList，ALPN/CurvePreferences为逐行string[]、三bool其余string。身份五字段/相关Kind/两个Version只读显示实际值，不seed或修shape；完整普通布局/精确合同 docs/pm/PM16/workers/outbound-hysteria-tls-form.md。 #1924只取当前local texts.outbounds明确已有protocol=hysteria2/hysteria2普通对象及nested final_mask；TCP/UDP有序type string+任意opaque settings JSON、完整QUIC14/ports.range uint32与interval int32、四uint64 window/三int64 time-stream，identity五字段/version/transport/security只读；精确完整行为见 docs/pm/PM16/workers/outbound-hysteria-finalmask-form.md。 #1926 / #2103 / #2105 原texts.outbounds同级Sockopt consumer选当前已有VLESS/Hysteria2/Freedom/SOCKS/HTTP/WireGuard，完整20原tags、HE bool/uint64/uint32、custom每项system/network/level/opt/value/type六string与有序XFF。identity五字段只读，VLESS/HY2只读实际matching Kind，其他四拨号协议无伪造transport/security Kind；入站仍VLESS/HY2、Blackhole不拨号不扩。完整类型/presence/token合同取 docs/pm/PM06/workers/dialing-sockopt.md，旧#1926/#2103独立证明保持。 #1930同texts.outbounds明确已有freedom/blackhole/vless/hysteria2/socks/http/wireguard目标，同级mux enabled bool、concurrency/xudpConcurrency完整signed int16(-32768..32767)十进制JSON整数、xudpProxyUDP443原string含空/未知；identity五字段只读，完整对象/成员presence/token交互取 docs/pm/PM16/workers/outbound-mux-form.md。 #1936仅当前local texts.outbounds明确已有protocol=vless/vless普通对象、transport.Kind=raw与security.Kind=reality/Reality普通对象；vless address/port/encryption/flow及Reality Fingerprint/ServerName/PublicKey/ShortID/SpiderX九原键，port精确十进制整数1..65535、其余string，身份五字段/实际Kind只读；内部service_uuid无新增显示编辑生成或Client入口。完整合同 docs/pm/PM16/workers/outbound-vless-connection-form.md。 #2107原FinalMask入口明确选local普通VLESS RAW/XHTTP/WS/gRPC matching对象及none/TLS/REALITY，普通service_uuid absent/null/空；非空/非string/冲突不借普通分支转换，id缺/null/空保六字段显式恢复。旧内部RAW+REALITY/HY2仍原入口，仅nested final_mask全TCP4/UDP8 type/opaque任意JSON/QUIC14/typed Hop原控件；完整语义取docs/pm/PM16/workers/outbound-vless-upstream-finalmask-form.md。 #1942仅当前local texts.outbounds明确已有七P0 freedom/blackhole/vless/hysteria2/socks/http/wireguard；共同tag原必有string Keep/Set无Unset、send_through可选string Keep/Set/Unset含空白空值；id/protocol/dependency_outbound_id只读。完整合同 docs/pm/PM16/workers/outbound-basic-form.md。 #1946当前同texts.outbounds普通对象数组，用户明确六非Relay协议/tag原非空string；首个未占用node-scoped outbound-n ID、仅所选最小typed arm（HY2固定两version2/Hysteria/TLS），完整输入与必要原表单补齐见 docs/pm/PM16/workers/outbound-create-form.md。 #2099 同一原Outbound Basic目标/dialog/Submit新增普通VLESS四transport raw/xhttp/ws/grpc与三security none/tls/reality明确两轴，并共同tag/send_through；vless及transport/security是普通对象、Kind受支持即可，旧matching arm可缺/null/坏shape而不挡组合。service_uuid absent/null/空为空来源，非空内部/双来源/非string不转换，id缺/null/空仍可六字段明确恢复，身份不生成/编辑；专用参数表单Kind仍只读。完整合同 docs/pm/PM16/workers/outbound-combination-form.md。 #1951 新入口仅取当前 local inbounds 普通对象数组，显式 VLESS/Hysteria2、非空原 tag、十进制整数 port1..65535；VLESS 明确 raw/xhttp/ws/grpc、none/tls/reality、非空原 decryption 与可选原 flow（空则省略），WS+REALITY不可 Add。最小 matching arm 与 HY2两版本2/Hysteria/TLS 固定结构见 docs/pm/PM16/workers/inbound-create-form.md；listen/default_outbound_id 由原 Basic 明确编辑，身份不进 Document。 #2174 原XrayPage给同一Basic editor传当前ApiClient，原local VLESS普通协议对象显式生成消费既有keypair API；原目标/打开/editGroup/formsEditKey保持。 #1953 原Basic同一已选local VLESS，仅普通protocol_config对象中decryption/flow两个原string成员Keep/Set/Unset，含空/空白/absent/null/unknown原值；原四基础字段一次Submit，协议组不写Kind；组合入口取#1955，非对象协议组不可编辑而原基础可用。完整合同 docs/pm/PM16/workers/inbound-vless-protocol-form.md。 #1955 原Basic当前local已有VLESS，普通transport/security对象及Kind为raw/xhttp/ws/grpc与none/tls/reality；两轴显式最终选择与原四基础字段/decryption-flow共同提交。坏组保原基础协议可用；完整输入/单arm/警告与不可兼容边界见 docs/pm/PM16/workers/inbound-combination-form.md。 #1957 / #2111 原Copy只取当前同local outbounds普通对象数组，保原freedom/blackhole/socks/http/hysteria2/wireguard候选与所选普通arm错误方式；新增普通VLESS候选仅readVLESSUpstreamObjects成功时提供，提交再用同reader。vless普通对象、service_uuid absent/null/空串普通，非空内部/双来源/非string排除；transport.Kind原string raw/xhttp/ws/grpc与所选matching arm、security none/tls/reality及必需matching arm。upstream id缺/null/空可原值Copy后六连接显式恢复，不加业务validator或完整Compile前置。明确源及非空原string新tag、不trim/猜名/去重；全local IDs首空闲outbound-n。完整原六行为见 docs/pm/PM16/workers/outbound-copy-form.md，新增普通完整合同 docs/pm/PM16/workers/outbound-vless-copy-form.md；#2111原证明时点Delete六集合/allVLESS排除；当前普通同节点Delete取#2115，原六保持。 #1959 当前同local inbounds普通对象数组，明确已有VLESS/Hysteria2源ID-tag-protocol与非空原新tag/十进制port1..65535；只现必要lossless读取，不修shape或扩大Core validator。完整合同 docs/pm/PM16/workers/inbound-copy-form.md。 #1962跨节点入口读取已保存源DraftView/真实目标Node及保存Draft/Bindings，不取local未保存输入。 #1965/#2117 CrossNodeOutboundCopyEditor取view.draft原六及ordinary VLESS四matching保存源、真实另一Node/保存候选与明确tag；dependency/common dialer/一层typed download dialer各独立目标ID，初选为空，无source引用保空/presence。原四required wire保持，仅新增optional download_dialer_proxy_outbound_id（省略空映射/显式null invalid）。不取source local、不按同名ID/tag预选；{}匹配与ordinary缺id保值，非空internal/dual/badmatching排除。 #1999原证明时点 当前Node/current local inbounds与outbounds，显式选实际数组对象且protocol仅freedom/blackhole/socks/http/hysteria2/wireguard；最终确认只显示Node/id/tag/protocol/local未保存。引用按inbound default_outbound_id与其他outbound dependency_outbound_id精确ID、in/out同级sockopt.dialerProxy精确tag；缺失/null/空无引用，必要错误类型定位阻止，所选重复/空身份不猜测。VLESS/internal service凭据不候选，opaque引用不解释；完整parser与交互取 outbound-delete-form合同。 #2093 正常两表单，十叶/对象presence/有序Path/多值Headers，实际transport.Kind=raw与matching Raw对象；身份/Kind/security只读，内部service_uuid/双来源/非string不转换。docs/pm/PM06/workers/raw-transport-fields.md #2113原六Delete另读所有存活一层typed vless.download_settings.sockopt.dialerProxy，精确原tag而非ID/no-trim，按实际index完整路径；vless/download/sockopt absent-null无引用、存在须普通对象，dialer absent-null-empty无引用其余须string。inactive协议arm/父transport/penetrate不豁免已保存引用，只沿known path不递归opaque；完整合同 docs/pm/PM16/workers/outbound-download-delete-guard.md。 #2165 原已保存Node工作区读取fixed支持/本次官方列表，明确选择安装两fixed目标；局部Submit只core.target_version。 #2243沿原#2237当前ApiClient已保存Node list和加载成功Draft；exportNodeDraft(nodeId,signal?,format?)第三可选格式，旧第二AbortSignal保持；无format默认JSON。四未保存texts及未提交Basic form均不是下载输入。 #2239/#2246从当前ApiClient的已保存Node list明确目标/读DraftView；明确JSON（默认）或YAML格式，File确认后原bytes沿importNodeDraft(nodeId,File,signal,format?)发送，前三参/公共DraftImportFormat出口及mock/unavailable同签名保持；YAML只改本请求Content-Type application/yaml，其它请求JSON不变。文件metadata不选目标、不作并发令牌，node_clients只读，DraftDocument inbounds/outbounds array或null与其余wire不变。 sing-box 普通表单提供一个 VLESS RAW（TCP）、WebSocket path-only 或 gRPC service-name-only 与 direct、固定 1.14.4 和显式管理地址，身份绑定走 Clients。WebSocket 路径初值 /，显式填写以 / 开头的普通 literal 路径，无 query、fragment、需编码字符或高级 WS 参数；gRPC 服务名按 typed GRPC.ServiceName 原字符串保存（空串亦保），不开放其他七个非中性字段。普通 RAW、path-only WebSocket 或 service-name-only gRPC 明确选择 None/TLS、填写一对目标 Node 已有证书/密钥绝对路径；仅引用、不上传，原显式更新/保存/重开，保未编辑 TLS 元数据、其他片外值与选择，不随传输切换降级。合法 TLS Compile 可以预览；显式保存后原「校验已保存草稿」消费 C10-F05 实际所选节点官方校验报告，通过/官方拒绝/503 未能执行分别真实展示，清旧结果；说明后端保存态普通 RAW、path-only WS 或 service-name-only gRPC TLS 在目标检查、无TLS原中心检查，不依据未保存表单承诺通过或应用。未提交选择切换保留本地输入，显式更新、保存与重开保持所选传输和字段、原身份/其他组，不支持或错 arm 不靠普通切换丢弃，不自动应用。 #2294 仅当前 sing-box 普通 VLESS/direct 表单的“域名解析地址族”显式 native select（默认空和四精确值），使用同一 texts.outbounds 的已存 freedom.domain_strategy；未识别不偷改，原 Xray 表单/模型不变。 #2295 仅当前 sing-box 普通 direct 表单“出站源 IP（本节点）”单可选文本，读取同 Node texts.outbounds 原 typed send_through；显式填写本节点具体 IP、不猜接口/地址，原未编辑 string/其它 local shape 及旧 Xray 保原。 #2298 空草稿可正常选择普通 Hysteria2，已有普通 HY2 保同协议编辑；必需 TLS/目标一对绝对 Node 路径、原 HY2 绑定/默认60s，不自动转换已有入站。 |
| Output | #2293 显示本次所选ID/core/native架构、中心读取完成UTC、准确受管路径逐项verified/missing/unconfirmed与Xray旧加载路径来源；仅已核验显示实际版本与官方摘要，不号称整机库存/当前运行或已应用。 #2201 Build只返回独立完整typed预览，明确Add只追加完整local列表；原changed-groups Save、身份Binding及Compile分别消费。 #2147 Prepare仅暂存，明确Add后经原editGroup尾追加新WG；原控件/Save/同库新PID-profile/完整Compile/显式IDroute-Push链保持； #2115 Review和独立final Confirm仅外层Node-ID-tag-protocol；只减所选index，幸存完整lossless值/unknown-own-null/精确token与顺序、其他文本保全。受inbound显式ID及download精确tag引用时原Delete阻止/完整位置/Cancel零写；用户原Basic/download Sockopt分别明确改保留对象后重开选择/逐个确认四ordinary单删。未Save全Compile仍baseline；原Save仅实际inbounds/outbounds整组、目标三列/version+1，同DB-key新PID-browser实际ordinary六连接/download/inbound控件和完整Document/full12比较预封literal。无自动清引用/路由/Freedom/Save-Push。 #2109原Add尾追加一个最小ordinary VLESS到原editGroup/local；现六连接/matching参数控件明确补齐→原Save→同DB-key新Controller/newbrowser每个本次输入实际控件回读→原完整十二字段Compile。缺值可原Save而原Compile真实失败无data，现表单显式补齐恢复；原入站Basic明确新ID后才输出新tag路由。原六创建行为保留，#2109时点Copy/Delete均六集合/allVLESS排除；当前普通同节点Copy取#2111，普通同节点Delete取#2115；不新增API/schema/renderer生成。 普通VLESS#2091仅目标27+6明确Keep/Set/Unset差异回原editGroup/formsEditKey；Cancel/no-op保原文本，未改presence/null/空/false/0/unknown/精确numeric token/顺序和其他stream-auth-arm/三组保持。Submit零HTTP/持久、Save才持久、未Save Compile旧值；同DB-key新Controller/browser全部33实际控件回读及原完整十二字段Compile，ServerMaxHeaderBytes原错误无产物/同表单明确恢复。XMUX只同级原来源，经原C16-F08合成唯一wire；local词法/typedDB规范化/renderer方向-default/网络效果分开。 普通VLESS#2089五string Keep/Set/Unset仅明确lossless差异回原editGroup/formsEditKey，空串空白原样、Cancel/no-op原文；Submit零HTTP/持久，Save才存、未Save Compile旧值，同DB-key新Controller/browser两carrier各五实际控件回读及完整十二字段Compile。server-only四成员保留不显示编辑且SideOutbound过滤，五客户端非空沿原omitempty，无chrome/斜杠回填或生成API。 普通VLESS#2087仅TLS十三键明确lossless差异回原editGroup/formsEditKey，Keep不写/Unset只删明确键；字符串空白与列表空-重复-顺序/零行[]保留，Cancel/no-op原文。Submit零HTTP/持久，Save才存目标Draft，未Save Compile旧值；同DB-key新Controller/browser十三实际控件回读及原完整十二字段Compile。server-only三成员保留不输出，共同/客户端六键沿原omitempty；AllowInsecure=true原typed失败零产物，明确false恢复无旧wire/自动pin-name。pin提示Core hex原string，不Base64或Web校验。 普通VLESS#2085 WS5/gRPC8 Keep/Set/Unset仅明确差异交原editGroup/formsEditKey，取消/no-op原文本不改；string不trim/default，Headers保空键值/末重复取值/零行{}，数值仅检本次Set真实Go表示范围。受影响全部新旧Submit含no-op相互失效、两REALITY guard保持；原Save、同DB-key新Controller/browser十三实际控件回读、完整Compile消费保存值。AcceptProxyProtocol仅存储输出，Headers.Host解释交Core不迁移；gRPC signed负值保存在Draft，仅原renderer归零非正timeout/负window。#2083六字段及原隐藏id/port1..65535/uint32 level语义不变。 普通VLESS #2081原Save持久id/level，同DB-key新Controller/browser JSON回读及完整Compile；无新表单/HTTP，level absent/null省略、显式0/max保留，完整Core消费不冒Node applied。 单删Review后独立最终确认仅减明确index，完整幸存配置/所有arms/Profile/opaque/unknown/presence/null/零值/精确numeric token/顺序和其余三组原文本保持，允许排版变化。只交原editGroup(inbounds)，不改Binding；原Clients明确取消该ID并完整保存剩余IDs/原Enabled，最后[]保关系，整Node unassign仍另一明确操作。原Save/同DB-key新Controller-browser实际候选和保留控件回读/完整十二字段Compile消费保存值，无自动Save-Compile-Push。 真实Draft工作区：中心持久版本/时间与只读node_clients、模型valid/findings、后端完整最终JSON/config/maps/warnings/validation/trace；保存/预览不表示节点应用。 Diff含双方出处与业务/最终JSON对象路径增删改、真实无差异/不可比较/失败。 真实历史元数据、明确选择/确认及F09返回新保存Document/version/time/原applied；提示尚待显式Push。 已有入站基础编辑仅更新local texts.inbounds，保其他三组文本及非编辑字段；原Save返回持久Draft/version/time/原applied，Save不应用。 完整 XHTTP 字段保真进入后端最终 JSON；服务器实际消费与仅客户端字段边界见 PM06 task。 新表单只回写目标明确XHTTP/XMUX差异到同texts.inbounds，其他三组文本保持；原Save500保输入，原显式Push成功后才应用新host/path/padding/session等参数。 #1863提交仅回写目标明确WS/GRPC字段差异到同texts.inbounds，保其他字段/对象/顺序/presence/numeric token及三组文本，取消/no-op保原文本。完整13字段经原Save/重开/Compile；原网页显式Push整体成功后两transport新官方Core连接可用、旧参数和错WS Host拒绝。 #1867新表单局部文本沿原Save/重开/Compile/显式Push；全部九个可编辑字段存储输出，HTTP3新status/header/body与原合法/错误身份新连接由PM独立生产亲验。 #1880 TLS表单只返回目标明确差异的lossless inbounds文本到同C29-F04 texts，取消/no-op保原文本、其他字段/入站/三组/presence/数字token保持；原Save/Compile/显式Push持久与应用，各自独立。 #1889表单仅返回所选Reality明确字段差异的lossless inbounds文本，取消/no-op原样；保未编辑presence/数字token/对象顺序/其他入站与三组，持久与应用沿原Save/Compile/显式Push。 #1892生成成功仅将同FieldEdits的PrivateKey/PublicKey设为Set，其他编辑保持；原Submit才回local、Save才持久、Compile只读保存、显式Push才应用。 #1896成功仅将有效ShortIDs列表追加一个值并设为Set，客户端ShortID与其他编辑保持；原Submit才回local，Save才持久，Compile读取保存值。 #1898仅所选Sockopt明确lossless局部差异回原editGroup；原Submit/Save/同库新进程新页面/Compile分工保持，PM独立正常生产保存/同库重开实际控件回读/Compile亲验通过。 #1900 仅所选 FinalMask 明确差异的 lossless inbounds 文本回 C29-F04 原 editGroup；Cancel/no-op 保原文，原 Submit/local→Save→同库新进程新页面实际控件回读→Compile 分工保持，表单无直接 HTTP/持久/应用调用。 #1903仅所选socks/http臂明确差异的lossless outbounds文本回原editGroup；Cancel/no-op保原文。原Save才持久，GET/Compile读保存值，未隐式Push。 #1905已接已有Freedom四常用字段/完整fragment-noises typed成员与Blackhole显式none/http同源表单，原local/Save/同库新进程新浏览器22实际控件回读/Compile由PM独立正常生产亲验通过；完整合同 docs/pm/PM16/workers/outbound-direct-form.md#pm-独立验收与交付。 #2101 仅所选freedom.final_rules明确lossless差异交原editGroup/formsEditKey；Cancel/no-op原text，保其余Freedom/arm/outbound/unknown/presence/精确token与三组。原Submit零HTTP/持久、Save才存、未Save Compile旧值，同DB-key新Controller/browser全目标实际控件回读及完整12字段Compile；typed空列表omitempty/Action空串/非nil端点零值与local分列，原C17-F03 action-有序network/IP及port/blockDelay范围串消费不推Core接受/网络效果。 #1911仅所选WireGuard明确lossless差异回原editGroup；取消/no-op保原文本，原Save/同DB-key新Controller新浏览器实际控件回读/原Compile各自分工；reserved仍Base64，多peer顺序保持，Interface/Workers保值不编辑不输出。 仅所选Hysteria2 arm四成员明确lossless差异回原editGroup，Cancel/no-op保原local文本；原Save才持久，同DB-key新Controller新浏览器四实际控件回读及Compile读保存值。Auth仅后端SideOutbound非空原值输出，不由Web拼最终JSON。 #1922仅所选hysteria2.security.TLS十三成员明确lossless差异回原editGroup；Cancel/no-op原文，原Save/同DB-key新Controller新浏览器十三实际控件回读/Compile各自分工。原共同六键/客户端六键omitempty、server-only三成员不输出；AllowInsecure真可Save但Compile原typed失败/零产物，显式false恢复无旧wire或自动pin/name。 #1924仅所选hysteria2.final_mask明确lossless差异回原editGroup；Cancel/no-op原local原文，Save才中心持久、同DB-key新进程新浏览器全实际控件回读、Compile读保存值；原streamSettings.finalmask消费，不由Web生成最终JSON。 #1926 / #2103 / #2105 仅所选outbounds[index].sockopt明确lossless差异回原editGroup/formsEditKey；Cancel/no-op原文。原Save才持久、同DB-key新Controller/profile全部实际控件回读、Compile只读保存值；Freedom及三新拨号协议唯一RenderSockopt输出仅含sockopt的streamSettings，所有旧保存/zero同时消费，VLESS/HY2原输出保持、Blackhole无stream。无协议arm副本/Web最终JSON；WG中性Interface/Workers仅存且与sockopt.interface分开，HTTP仍TCP；完整12字段literal取 docs/pm/PM06/workers/dialing-sockopt.md。 #1930仅所选同级mux明确lossless差异回原editGroup，Cancel/no-op原local逐字保持；Save才持久，同DB/key新Controller新browser四实际控件回读，原Compile读保存值输出顶层mux。原空policy仅输出reject、disabled保其他成员，Web无最终JSON/第二配置源。 #1936仅所选vless四协议/Reality五客户端成员明确lossless差异回原editGroup；Cancel/no-op原文本逐字保持。原Save持久、同DB/key新Controller新profile九实际控件回读、原Compile读保存值；settings endpoint/encryption/flow与streamSettings.realitySettings五客户端原键由原provider输出，internal id保持、server-only四成员不输出。 #2107仅所选vless.final_mask或原hysteria2.final_mask明确lossless差异回原editGroup；原Submit/Save/同DB-key新Controller PID-profile全部实际控件回读/完整十二字段Compile读取保存值，Web不造最终JSON。其他arm/身份/download保持，typed settings:null仍own null、空tcp/udp renderer省略和#2097 Hop scalar各按原provider；详见docs/pm/PM16/workers/outbound-vless-upstream-finalmask-form.md。 #1942仅所选共同tag/send_through明确lossless差异回原editGroup；Cancel/no-op原文本逐字保持。原Save持久、同DB-key新Controller新browser十四实际值控件回读、原C17-F03共同tag/sendThrough与C17-F04按稳定ID消费新tag；未编辑协议arms/身份/default_outbound_id保持，不由Web生成最终JSON。 #1946明确Add仅尾追加一个新对象到原editGroup/local，原对象顺序/全部arms/unknown-null-presence/number token与其他组保持；原Save→同DB-key新Controller/browser实际ID-tag-protocol及必要控件回读→原Compile，已有入站显式选新ID才最小路由新tag；六consumer已由PM独立normalproduction亲验完整可用链，不以空壳计交付。 #2099 原Basic一次Submit返回共同字段及最终实际组合lossless差异；未改侧/切出去再切回原值整组保留，实际改组仅替换已知arms为空matching对象，现matching表单明确补齐→原Save→同DB-key新Controller/browser实际Kind/参数控件回读→原完整十二字段Compile。聚合download_settings保持，原父XHTTP限制失败无完整产物；返回XHTTP经现下载表单明确Unset再切换可恢复，未Save Compile仍旧保存值。 #1951 Add 仅尾追加一个首空闲 node-scoped inbound-n 新对象，保旧对象/顺序/arms/unknown-null-presence/数字 token 和其他组；原表单补齐→原 Save→同DB-key新Controller/newbrowser实际控件回读→现Client独立显式已有GlobalClient Binding→原Compile真实UUID/HY2Auth/stat/maps/trace及明确ID默认路由。新对象未保存，初始无用户，不自动创建身份/Binding/引用或应用。 #1953 原Basic一次Submit只回目标基础与协议两成员明确lossless差异到原texts；Cancel/no-op原文本保持。原Save持久，同DB-key新Controller/newbrowser两实际控件回读，原Compile经真实Enabled Binding/GlobalClient输出settings.decryption与每个实际client.flow，空值原renderer省略，身份/maps保持。 #1955 原Submit仅目标基础/协议/最终改变组合的lossless明确差异；改变类别清已知typed arms并建所选唯一空matching arm，none无active arm，未改组/unknown/高级值保持。现表单补齐→原Save→同DB-key新Controller/newbrowser实际Kind/字段回读→原Compile输出选中组合及真实中心UUID-CoreEmail-stat/maps，无身份Binding写。 #1957 / #2111 原Copy仅末尾追加一个完整独立lossless配置副本，外层id/tag改为首空闲ID/明确原tag；remote vless.id/endpoint/level/encryption/flow、transport/security、final_mask/download_settings、同级Sockopt/XMUX/Mux、dependency/其他authored arms/unknown/presence/null/false/精确number token和顺序保留。源与副本沿现表单独立编辑，原Save/同DB-key新ControllerPID-browser实际控件回读/完整十二字段Compile仍唯一consumer；原入站Basic明确副本ID才输出新tag路由。原六Copy证明保持#1957时点，#2111普通四matching源已由PM不同原封存literal/新正常production独立亲验，结果取 docs/pm/PM16/workers/outbound-vless-copy-form.md；无C08-F07/C13-F01或Core网络/Push声明。 #1959 仅尾追加新首空闲node-scoped inbound-n完整独立副本，只改id/tag/port；其余配置-security-key/有序列表/引用/unknown-null-presence/数值token/所有原对象及其他组保持。现表单独立编辑→原Save→同DB-key新Controller/browser实际控件→现Clients显式已有GlobalClient Binding保源→原Compile真实身份/maps-trace/沿用默认路由；无自动身份/关联/流量复制。 显式单目标两P0Copy真实持久结果及目标重读/原Compile链接；完整合同 docs/pm/PM15/workers/cross-node-inbound-copy.md。 #1965/#2117附属Copy中心保存目标完整typed独立副本（含id/level/download/opaque），真实draft/outbound_id及原目标编辑/Compile链接；两个dialer持久各自目标精确tag，source local保持；原控件独立Save/同DB-key新PID-profile/full12 Compile和显式ID路由。 #1999 最终确认仅删除所选一个实际outbound，完整幸存配置/typed arms/unknown-null-presence/opaque大数与数值token/顺序保持，允许排版变化；inbounds/core/raw三文本原字节保持。任一存活typed引用阻止且给实际路径，Cancel零local/HTTP写；原Save才持久目标剩余组/version+1，原Validate/Compile读保存值、未Save仍旧，重开由同DB-key新Controller/browser实际控件回读。 #2093仅目标明确RAW成员lossless差异回原texts与editGroup，旧空{}保持，不拼wire；按原Save/同DB-key新PID-profile全部实际控件回读/完整Compile。 #2113新增下载typed引用阻止及完整位置，零local/HTTP/DB；用户原下载Sockopt明确改保留tag后，原Delete重新明确选择/独立最终确认仅减目标。未Save完整Compile仍旧，原Save仅目标document/version/time变化且version+1；同DB-key新Controller/browser实际下载与保留出口控件回读，完整Document/十二字段Compile按独立literal核。 #2165 真实安装Task与原Node detail/GET Draft按来源回看；保存目标与实际Push应用分列，版本差异和失败沿原safe code/request_id。 #2243 Save旁Download saved Draft JSON与YAML两真实按钮；REST原response.blob六字段固定附件直接保存，不parse/text/stringify或重建Blob，下载只取持久源并完整保四未保存texts及未提交Basic form。 #2239成功接受后端完整实际保存Draft，沿原acceptView重建四lossless文本/原formsEditKey并标saved；source/local/forms代际保持。Confirm Cancel零POST/零DB/零四文本变化；失败/unknown保local和safe code/request_id，不自动重发。 再次打开显示同 Node 的已保存 Core、版本与字段。校验显示实际官方结果，应用暂不可用。 #2292 原内核版本面板读同份Node detail显示采样版本与独立真实来源；流量失败独立、运行Node时刻未知、原实例及历史保留。 |
| Caller / actor | React router/user interaction |
| Calls | C02-F08;C02-F17;C02-F18;C02-F19;C02-F20;C02-F21;C02-F23;C10-F09;C29-F05;C29-F06;C29-F07;C02-F41;C02-F42;C02-F43;C02-F44;C02-F45;C18-F01;C18-F02;C02-F34;C02-F10;C02-F56;C02-F01;C27-F06 |
| State / side effect | #2293 独立read state绑定client/node/core与请求序号，重开/切选/失败不保旧读作当前；原保存目标、安装任务/链接、支持目录、官方刷新与运行观察各保，读取不安装/提交/重启；首次SSH信任按旧合同，已信任读零业务写。 #2201正常CF组件复用原formsEditKey/editGroup/pending及两生成guard，Build/Cancel无saved写、Add仅完整列表local；相关原Submit含no-op/四组文本/Node-API/Save-reload-restore使旧请求失效，Cancel可用，无隐式DNS-Issue-Task-Save-Compile-Push或F10自动绑定。 #2147 token/device_id不入Document；运行private_key保原typed明文JSON。Prepare/Cancel/失败不改local，Add只新local，Save才持久；取消/输入-目标-文本-Node-API-pending/no-op隔离迟到； #2115 只原Delete/helper到editGroup/formsEditKey/pending状态链，所有现失效/no-op/两REALITY generation guard保持；Delete local单index，原Save持久，未Save Compile旧DB。存活known typed引用含download一层保留，不按inactive/parent transport/penetrate豁免；所选自身随删、opaque不扫。原identity/Binding/internal service_uuid/非零A-B/watermarks-contribution-history/otherNode/Task-revision-applied/key保持。全动态schema/table/row/column/BLOB比pure-Compile-start-shutdown零业务写，唯一Save目标三列+1；local词法/typed defaults/renderer排序-trace/runtime分列。无第二truth/生成失效/新provider/API/call-edge/自动行为。 #2109创建仅local尾追加，旧对象顺序/全部arms/unknown/presence/null/false/精确numeric token/其余三组保持，Cancel原文本逐字不变；无自动入站引用/Freedom/Save/Compile/Push。原editGroup/formsEditKey唯一失效、全部受影响Submit含no-op/两REALITY guard及text-target-NodeAPI-pending-Save-reload-restore保持，旧快照不覆盖新对象，Save失败保local/code/request_id。Save只目标Draft三列+1，pure/Compile/重开全库零写，身份/内部/HY2/download/非零独立A-B水位history/revision/applied/Task/otherNode保持；local/typed规范化/renderer-default-省略/Core/应用分列。 普通VLESS六字段#2083：原六键Keep/Set/Unset局部编辑与所有相关formsEditKey/实际新旧Submit含no-op双向失效、两原REALITY生成guard/pending/Node/API/保存重读边界保持。Save才持久，未Save Compile旧值；成功失败Compile纯读且失败无完整产物，原typed规范化与local词法保真分开。内部service_uuid/九字段/gate、完整stream/其它arm/另三组/独立身份Binding和历史保持；保存编译不冒Push/applied或flow网络兼容。 仅维护UI编辑/查询状态，GET返回完整DraftView，PATCH仅显式变更的inbounds/outbounds/core/raw_patch整组替换；RawPatch presence/null/value与number文本、typed原字段/大小写/引用保持。node_clients只读；普通入站删除沿原formsEditKey/editGroup/pending，全部实际受影响Submit含no-op双向失效及两REALITY生成guard/Node-API-text-target-Save-reload-restore保持。打开/选择/Review/Cancel零local-HTTP写；确认只local，Save失败保local及原错误。原DraftSave仅目标document/version/updated_at且+1；现BindingSave独立只明确IDs及provider updated_at、原Enabled/CreatedAt与其他关系保持。Enabled悬空原preview_invalid失败无产物，disabled残留仍持久；同ID再用会继续匹配，配置删除不撤销身份/关系。原身份/非零A-B/账本水位history/Task-revision-applied/其他Node/schema保持，Compile纯读且未Save仍旧值，监听变化仍需显式Push实际成功。无零Binding gate/自动解绑级联/partial API/第二真值或失效机制，不按protocol-tag-无Client-UI/opaque猜Relay来源；C12-F03与Relay生命周期保持原planned边界。 validate/compile固定POST{}只读已保存配置，不造源version绑定、不写revision/Task/applied/身份/策略。旧rich/mock业务保留，新工作区不被unavailable遮挡；Client/Binding身份及完整关联子集由C29-F08 /clients提供；本页node_clients仍只读，需用户重新compile，不把旧预览当新绑定。Diff consumer合同见PM17 workers/draft-applied-diff.md：保local文本、大数/缺侧/null；错误/保存/重读/切换清旧结果，中心applied不证明Node现场运行。其它完整协议分栏/通用ProfileRefs与直接历史Task部署仍未交；#2201明确saved Profile文件路径的独立CF预设已接入。 列表/选版/取消/列表或恢复失败保本地四组文本和选择；成功按真实Draft刷新四组与保存出处、保只读node_clients并失效旧validation/preview/Diff。F09附属HTTP consumer仅恢复Document；当前身份/Binding/账本/历史/applied保持，恢复零compile/revision/Task/SSH/Apply。原显式Push新冻结当前身份与恢复Document，缺入站/raw管理认证冲突/Profile错误不自动修复，无自动保存/Push/轮询；切Node隔离旧响应。 C29-F05与JSON入口共用当前local texts.inbounds；原GET对象不得覆盖尚未保存高级编辑。原基础四字段和#1953协议组只替换目标明确变更的成员，其他字段/入站顺序/大整数token/absent/null/其他组保持，原基础字段表单id/protocol只读且不新增/删除/复制/重排。相关inbounds/outbounds手改、目标/Node/API改变及Save/re读/恢复pending使旧表单失效，迟到响应不影响新对象。保存失败保已提交local输入，保存只写Document/version/time，身份/Binding/策略账本/applied/历史保持；用户原显式Push后才应用新监听/默认路由，不引入新API/第二业务源。 XHTTP表单Keep完全不写、Set保string/bool/map/int32或range-text/int64、Unset仅移除选定键；不剪null/空/false/0、丢大数或按Mode/obfs清值。XMUX只同级原来源，不自动消互斥或默认seed；相关inbounds/目标/Node/API/pending失效旧编辑，其他local组独立，提交沿editGroup清旧validation/preview/Diff。 #1863默认Keep不写，Set仅检本输入表示/type/range，Unset仅删明确字段；不seed/trim/清默认/复制业务validator。gRPC负timeout/window保存原值，仅原renderer输出归零。matching WS/GRPC arm非对象或坏JSON阻止编辑且保文本；相关inbounds/目标/Node/API/pending/Save/重读/恢复失效旧表单，提交沿editGroup清旧validation/preview/Diff。表单零HTTP，原Save500保local，Save仅Draft变更/Compile只读且零隐式SSH/Apply；原JSON/basic/XHTTP/XMUX/history/restore/Diff保持，客户端专属字段只声明入站存储/输出。 #1867已有Hysteria2/Hysteria表单仅写目标UDPIdleTimeout与完整Masquerade八成员的明确差异；实际Version只读含absent/null/非法token。对象默认Keep保absent/null/{}，明确Use仅复用或建空对象、Unset仅删键；成员Keep/Set/Unset保空/false/0/null、全部未编辑数字token与其他组。多行Content、Headers空map/空键值不trim；Type/折叠不seed/清非当前字段。Set仅做uint32/int32/bool/map/string表示检查，原provider校验业务；timeout0仅原输出60不回写。matching Hysteria/Masquerade坏形状保JSON并阻止表单。相关inbounds/任一原表单提交（含no-op）/Node/API/pending/Save/重读/恢复失效旧编辑，提交沿editGroup清旧预览/Diff；原Save失败保local、保存/Compile零隐式SSH/Apply，原认证/Binding/策略账本/历史和全部原表单保持。 #1880 TLS成员Keep/Set/Unset，ALPN/CurvePreferences逐行字符串保空/重复/顺序不split；Certificates默认Keep保absent/null/[]，Use仅复用或建空列表、Unset仅删键、Add空对象、Remove仅所选条目，稳定局部行key保编辑。证书ocspStapling用BigInt/LosslessNumber精确uint64范围；不trim/seed/自动修复。折叠/操作切换保编辑，取消/no-op不改文本；相关inbounds/原表单提交/Node/API/pending/Save/重读/恢复沿原失效机制，提交只editGroup清旧预览/Diff，表单零HTTP/第二配置源。六出站专属字段保存但入站不生效；AllowInsecure=true可Save、原Compile typed错误/零产物，显式false恢复且不输出旧wire。TLS证书成员存储沿原typed omitempty，local词法保真不冒称DB字节保真。 #1889九成员默认Keep完全不写，Set仅明确string/string[]，Unset仅删所选键；ServerNames/ShortIDs逐行保空/重复/顺序，零行Set=[]，不trim/split/seed。PrivateKey隐藏原摘要并密码输入，不扫描或公开日志；后五字段仅保存，原C15-F04 side-filter保持。matching security/Reality坏形状保原JSON；原local/任一表单提交含no-op/目标NodeAPI/pending/Save重读恢复使旧编辑失效，提交沿editGroup清旧预览Diff。REALITY表单除#1892配对及#1896 ShortID显式HTTP外无持久/应用调用或第二配置源，原Save失败保local，保存编译零隐式SSHApply；typed DB规范化/renderer omitempty与local词法保真区分。原JSON及全部现表单/history/restore/Diff和身份BindingA-B保持。 #1892生成等待禁重复/Submit，任一成员手改使请求失效；失败保全部编辑/local/目标，Cancel/关闭、目标或相关文本变化、任一表单Submit含no-op、Node/API/pending/Save重读恢复使旧请求失效，迟到结果不写新目标或清新状态。无自动Save/Push或扫描，完整行为见 docs/pm/PM06/workers/reality-keypair-form.md。 #1896 Keep使用原ShortIDs string[]（absent/null为空）、Set使用当前行、Unset为空，成功只追加一项；保空项/重复/顺序和原字符串，不trim/split/dedup。原非null非法列表仅禁新生成按钮，用户明确Set/Unset后可生成。复用原共享AbortController/失效guard，生成等待禁两生成按钮及Submit、Cancel/手改可用；任一成员手改或原目标/text/no-op Submit/Node/API/pending/Save重读恢复使请求失效，迟到成功/失败不改新状态，失败保全部编辑，无自动Save/Compile/Push。 #1898当前texts.inbounds→C29-F07→原editGroup，同级sockopt没有第二来源；Keep/Use/Unset与成员Keep/Set/Unset只写明确差异，未编辑presence/token保持，原form remount/pending/Node/API失效。取消/no-op不写local，原Save失败保local，Compile只读保存值；不扫描或自动应用，完整合同取PM16 inbound-sockopt-form。 #1900 同级 FinalMask/quicParams/udpHop/ports/interval Keep-Use-Unset，TCP/UDP/range Keep-Use-Unset/Add空对象/Remove选中项，成员 Keep-Set-Unset仅写明确差异；稳定行保空重复顺序及原unknown/presence/精确number token。settings Set只做lossless JSON语法检查，接受任意JSON类型，不解释/trim/迁移或随type清值；type string保原值，TCP4/UDP8仅既有提示。QUIC14全原字段，四uint64与signed int64、range uint32/interval int32精确Go范围仅输入表示检查，原validator判断业务；不用字符串range/默认seed/新udphop type/extra flags。QUIC absent不实例化、对象Use只复用或建空对象，折叠/动作不清编辑，坏nested形状保JSON并阻止表单。Cancel/no-op保原文本，Submit只原editGroup清validation/preview/Diff；任一原表单含no-op Submit、相关文本/目标/Node/API/pending/Save重读恢复共用remount失效。local词法保真与原typedDB zero/nil/unknown剔除、renderer空TCP-UDP/nilQUIC省略分开；无自动Save/Push或第二配置源。 #1903共享formsEditKey覆盖inbounds/outbounds相关文本与全部原新表单Submit含no-op双向失效；目标/Node/API/pending/Save/重读/恢复 guard 保持，core/raw独立编辑保持。完整交互及local词法与typed持久零值/unknown/omitempty边界取 docs/pm/PM16/workers/outbound-proxy-form.md。 #1905已接已有Freedom四常用字段/完整fragment-noises typed成员与Blackhole显式none/http同源表单，原local/Save/同库新进程新浏览器22实际控件回读/Compile由PM独立正常生产亲验通过；完整合同 docs/pm/PM16/workers/outbound-direct-form.md#pm-独立验收与交付。 #2101 final_rules/network/ip/port容器Keep-Use-Unset、rule-port稳定行Add空/Remove指定；action及端点Keep-Set-Unset，block_delay对象Keep-Use-Unset，不按action清delay。Use复用或建空，Unset仅删键不剪父，父Keep/Unset暂存子编辑与错误不生效、回Use恢复；未知原string/空重复顺序/token/presence保Keep，无默认/trim/过滤。原全部Submit含no-op、两REALITY guard与target-text-NodeAPI-pending-Save-reload-restore沿原formsEditKey；Save失败保local，typed列表omitempty/无omitempty Action与端点零值和renderer范围串/网络含义分列。原Save只目标三列+1/Compile纯读，无自动Save-Push、通用routing-GeoIP或第二真值。 #1911成员Keep/Set/Unset、addresses-peers列表Keep/Use/Unset/Add空项/Remove仅目标且稳定行；保unknown/presence/空重复顺序/精确token，动作折叠保编辑。reserved Keep保原表示，Set空或三bytes编码Base64、Unset仅删键；原typed持久omitempty与local词法分开。新表单共用formsEditKey，全部新旧Submit含no-op相互失效，原文本/NodeAPI/pending/Save重读恢复guard保持；Submit零HTTP/持久，Compile读保存值，无自动Save/Push/poll/retry。 #1920默认全部Keep，不编辑其他arm/TLS/FinalMask/sibling高级成员或三组；原formsEditKey覆盖十二表单双向Submit含no-op、文本/NodeAPI/pending/Save重读恢复及旧生成隔离。Auth不生成/关联Client/必填/trim；仅后端outbound输出，inbound原身份/Binding/策略账本历史保持。timeout0存0仅输出60、原side/Masquerade错误不改；无自动保存/应用、探测/新API/依赖/schema，local词法保真与typedDB规范化分别声明。 #1922默认Keep不写、Set仅明确原string/bool/string[]、Unset仅删明确成员；逐行保空重复顺序/零行[]，不trim/split/seed/规范化。原server-only三成员、endpoint/Auth/timeout/FinalMask/其他arm及组保持。Submit只editGroup/formsEditKey，十三原新表单含no-op相互失效，原text/目标/NodeAPI/pending/Save/重读/恢复/旧生成guard保持；无HTTP/持久/自动应用/第二来源/API/schema/依赖。local词法保真与原typedDB/renderer规范化分开，保存编译不称应用或所有TLS字段运行有效。 #1924沿原FinalMask对象/列表Keep-Use-Unset、成员Keep-Set-Unset、稳定行Add空对象/Remove选中项；未启用QUIC不实例化、任意opaque JSON/unknown/presence/token保持，不trim/seed/迁移/按type清值或复制业务validator。原formsEditKey覆盖十四旧新编辑器双向Submit含no-op失效/旧生成隔离与target/text/NodeAPI/pending/Save/重读恢复guard；只写nested原入口，不改Auth/TLS/其他arms或组，无自动持久/应用/新API/依赖。local词法与typedDB零值/null/unknown剔除、renderer空数组/nilQUIC省略分开。 #1926 / #2103 / #2105 原Sockopt/HE对象及custom列表Keep-Use-Unset、成员Keep-Set-Unset/稳定行/XFF逐行/TFO bool-number与精确HE uint64；父Keep/Unset暂存子改不生效，回Use恢复，未改presence/token/坏shape保JSON。原formsEditKey/Submit含no-op双向失效/两REALITY guard与target/text/NodeAPI/pending/Save重读恢复保持；Freedom/SOCKS/HTTP/WireGuard无伪造Kind，入站gate/内部identity/其他arms与独立A-B/history保持。无seed/trim/联清/自动Save-Push/新deps或第二来源；local词法、typed零值-null-unknown规范化与helper HE默认只输出分开，完整typed/wire不推每项UDP/平台实效，完整语义取 docs/pm/PM06/workers/dialing-sockopt.md。 #1930 Mux对象Keep-Use-Unset/成员Keep-Set-Unset不seed8/16/reject，不按enabled/协议/flow丢成员；未编辑presence/token/unknown保持、相关坏shape保JSON并禁表单。原formsEditKey覆盖十六新旧编辑器Submit含no-op双向失效/原生成及target/text/NodeAPI/pending/Save重读恢复guard。仅Set检表示/int16范围，原非法policyCompile失败同表单显式修正；local词法与typedDB零值/unknown/null规范化分开，完整取 docs/pm/PM16/workers/outbound-mux-form.md。 #1936九成员默认Keep，Set仅原string/精确port、Unset仅删目标键；空白未知/null未改值与numeric token保持、动作折叠保编辑、不seed-none-chrome-443或斜杠。只选已有RAW+REALITY匹配普通对象，不修无关arm；service_uuid保持无新增显示编辑生成，服务端Reality四字段/RAW/FinalMask/Sockopt/XMUX/Mux及其他组保持。纳入原formsEditKey，全部十七表单Submit含no-op双向失效/原生成及target-text-NodeAPI-pending-Save重读恢复guard；原Save失败保local、持久与Compile及显式Push分开，无自动保存应用探测poll-retry。local词法与typedDB零值-null-unknown及renderer五string-omitempty分开，不以Compile声称Core运行有效。 #2107原同一FinalMask入口复用容器/列表Keep-Use-Unset、成员Keep-Set-Unset、稳定空行Add/Remove/有序重复/opaque lossless JSON/精确uint64，父动作/折叠保暂存。共享editGroup/formsEditKey所有受影响Submit含no-op双向失效和两REALITY guard保持；Cancel/no-op exact local、Submit/pure/Compile全库零写，每Save仅目标三列version+1。内部VLESS/HY2/六字段/独立download与其mask/全身份Binding独立非零A-B-history-revision-applied-Task/另一Node保持。local与typed/renderer分开，无autoSave/Push/第二源或新Core网络；完整合同docs/pm/PM16/workers/outbound-vless-upstream-finalmask-form.md。 #1942tag默认Keep/Set原string且无删键动作，send_through Keep不写/Set原string/Unset仅删键；原presence-null-unknown/numeric token/其他组保持。原formsEditKey覆盖十八原新表单Submit含no-op双向失效及两旧生成guard/target-text-NodeAPI-pending-Save重读恢复；Save失败保local，Validate/Compile纯读。local与typedDB空值omitempty/null-unknown规范化、renderer非空输出/原normalize排序-fingerprint-maps-trace派生分别说明；raw自写tag引用不自动改名、dependency不当转发。 #1946新对象只id/tag/protocol/所选最小arm，明确Add生成当前集合首个未占用outbound-n（HTTP/LAN可用）并尾追加；打开/Cancel原文不变，不补旧shape/seed运行默认或其他arm。原formsEditKey覆盖新增与全部旧表单Submit含no-op双向失效/两个生成guard，原text-NodeAPI-pending-Save重读恢复保持，core/raw独立。旧快照不覆盖新增或新local，新增不自动改入站引用/身份/internalservice/BindingA-B-history；Save才持久、Compile只读保存、无自动应用或第二来源。local保真与typedDB零值/arms/null-unknown规范化、renderer派生分开；完整合同见 outbound-create-form.md。 #2099 原Basic最终选择相对打开值比较；transport实际改变仅Kind及Raw/XHTTP/WS/GRPC/Hysteria已知arms，选中唯一空arm；security实际改变仅Kind及TLS/Reality，tls/reality空arm、none无arm。unknown/另一侧/协议认证/service_uuid/sockopt-final_mask-xmux-mux-Profile/其余arm文本/精确token保留，最终原值整组不动；聚合download_settings不联清或放宽原父matching XHTTP/非stream-one约束，显式返回XHTTP/现下载Unset恢复。打开/选择/Cancel零local写，原一次Submit全部无差异返回原text；Submit含no-op与两REALITY guard/target-text-NodeAPI-pending-Save-reload-restore沿原formsEditKey，不建新真值/失效机制。Save只目标Draft三列+1/Compile成功失败纯读，无完整错误产物、不自动Save/Push；local词法/typedDB规范化/renderer派生分开。 #1951 新入口复用原 editGroup/formsEditKey 与全部二十入口 Submit 含no-op双向失效及两个旧生成guard，Node/API/pending/Save/重读/恢复边界保持；打开/Cancel不写local，Add/原表单仅local不HTTP/写库，不自动Save/Compile/Push。Draft Save与现Clients独立Binding Save分列，Compile只读保存配置/同次中心身份，ClientRefs不写typed Document；原身份/internalservice/A-B-history/其他组保持。local词法保真与typedDB规范化/renderer合法派生分开，完整合同取本题。 #2174 Basic生成仅pending decryption Set，原相关Submit含no-op/Node/API/text/pending/Save重读恢复统一失效，原REALITY两guard保持；原Submit/local、Save、只读Compile及显式Push分离，不存public twin或引第二配置源。完整合同 docs/pm/PM16/workers/vless-encryption-generation.md。 #1953 两成员默认Keep不写，Set原string含空空白、Unset仅删成员；普通对象局部编辑，非对象/absent不补shape且保原基础可用。与原四字段一次明确差异，其他键/对象/组/identity/Binding/数字token保持，取消/no-op原文；decryption敏感控件隐藏，flow用于实际绑定用户。原editGroup/formsEditKey/no-opSubmit/text-target-NodeAPI-pending-Save重读恢复/两生成guard复用，无新全局机制或并列selector；Submit仅local，Save失败保local，Compile只读保存值且不校验全部Core值，显式Push才应用。local词法/typed持久/renderer空值省略分列，完整合同 docs/pm/PM16/workers/inbound-vless-protocol-form.md。 #1955 原Basic两轴只写最终相对打开值实际改变类别，切出去再切回来组完全不动；transport仅Kind及Raw/XHTTP/WS/GRPC/Hysteria known arms，security仅Kind及TLS/Reality known arms，unknown/另一侧/协议/sockopt-final_mask-xmux-Profile/其他组/未改presence及token保持。原editGroup/formsEditKey/全部受影响Submit含no-op/两生成guard及text-target-NodeAPI-pending-Save重读恢复复用；打开选择Cancel零local写，Submit不HTTP，Save失败保local，Compile读保存值/保存前旧组合，显式Push才应用。id/protocol/身份Binding/internalservice/独立A-B历史保持，Save仅目标Document-version-time且+1；材料/限制见本题合同。 #1957 / #2111 Copy只改local末尾追加，只有新对象外层id/tag变化；保源/所有旧对象顺序、完整认证stream/download/advanced/其他arms/unknown-null-presence-false/精确token、原ID-tag引用与另外三组。源副本现表单编辑互不联动，不复制身份Binding/账本计数/运行状态或依赖对象、不补Freedom/路由。原editGroup/formsEditKey唯一失效：全部实际受影响原新Submit含no-op、两REALITY generation guards和text-target-NodeAPI-pending-Save-reload-restore保持；打开/选择/Cancel逐字不变，Copy/Submit零HTTP/持久，旧快照/迟到生成不覆盖新数组。原Save只目标Document/version/time且+1，失败保local/code/request_id；未Save完整Compile旧值、错误无产物、Basic明确恢复，Compile/pure/重开全库零业务写。内部/HY2/独立download/其他Node/身份/非零独立A-B水位history/Task/revision/applied保持；local词法、typedDB规范化、renderer方向/default/省略/排序/maps-trace/Core网络应用分列。#2111时点Delete原六/allVLESS排除；当前普通同节点Delete取#2115，原六保持，无第二truth/生成失效机制或自动Save-Compile-Push。 #1959 新Copy入口仅当前local尾追加，只改id/tag/port且完整源值lossless保持；源后续编辑与副本不联动、所有原引用保持，不自动改路由/复制Client-凭据-Binding-流量。原editGroup/formsEditKey/全部实际受影响Submit含no-op/两REALITYguard与text-NodeAPI-pending-Save重读恢复双向失效；打开选择Cancel零写，Submit仅local、原Save失败保local、Compile只读保存配置/同次中心身份。Document无ClientRefs，现Clients独立显式增加新ID保源，BindingSave与DraftSave分列；local词法/typedDB规范化/renderer派生分开，无第二源/HTTP/轮询/重试或业务删除。 #1962新增CrossNodeInboundCopyEditor由F05直接发REST，明确目标tag/port/outbound或空映射、新Binding Enabled，显示源全部成员和目标已有Enabled保留。保source local文本，失败保输入/code/request_id；目标/API/view/pending/取消隔离迟到回包。确认只显示非敏感环境值，secret隐藏，中心保存不等于Push。旧local Copy及原编辑/Save/Compile保持。 #1965/#2117保存源跨节点command consumer，三非空引用各明确目标映射，source空保presence；source/target变化清三选择，失败保target/tag/三参数和code/request_id。原client/view/Node/target/pending/cancel/generation隔离迟到回包；success只真实ID/target链接，不acceptView/自动保存source/导航/Compile/Push。sameTx完整target末尾append一对象，保所有target旧值/typed下载dangling tag与source local；原表单/Save/newPID-profile/full12/Inbound Basic显式ID消费。秘密隐藏，父/下载非敏感environment whitelist，不dump认证/keys/headers。原六/模板独立gate保持，只一层typed；不补Freedom/自动route，implicit default排序提示保持。完整合同 docs/pm/PM15/workers/cross-node-vless-outbound-copy.md。 #1999 沿原editGroup/formsEditKey/disabled-pending接入，不新建持久或副本状态；相关in/out修改/任意相关表单Submit含no-op/Save重读恢复/NodeAPI切换使旧选择确认失效，删除使全部原编辑与两生成guard失效。所选自引用随对象删除、存活引用不清不改成员/路由，不trim或自动修其它坏配置。原Save失败保local/code/request_id；local词法、原typed规范化、renderer省略/默认/排序与运行分列。隐式default可能变化，用户原入站Basic可明确选择保留出口；不补Freedom/自动Save-Compile-Push/保证流量不变。全15表schema含非零snapshot/原polling、身份Binding/独立A-B/账本历史/applied/revision/Task/其它Node保持。 #2093复用唯一formsEditKey；两个新入口和全部旧入口Submit含no-op双向失效、两REALITY guard与原text/target/Node/API/pending/Save重读恢复；Save失败保local。unknown/精确token/其他arms组及身份Binding/独立A-B/历史保持，typedDB null规范化与local原文分开，无第二状态源/新API/schema/自动保存应用。 #2113新下载guard沿原readDeleteInputs/reference/dialer与editGroup/formsEditKey/pending；原下载明确Submit和Delete含no-op/两REALITY guard共享失效链，失败Save保local。只扫存活known typed路径、自引用随所选对象去除，不自动清引用/级联/业务删除或新框架。身份Binding/内部service_uuid/HY2/其余download/非零独立A-B水位贡献history/revision-applied-Task/otherNode/key保持；当前全schema/全部22表BLOB亲验边界与准备polling隔离分列，无Core网络Push声明。 #2143正常Xray页RelayPanel用真实五HTTP：选择已保存source inbound和不同landing、显式连接CRUD/部署。source/API/generation变化与父mutation busy阻迟到响应；失败保输入/code/request_id。保存、Task accepted和实际applied分列，九字段Task原phase/progress/payload不造阶段或百分比。 #2165 保持core.type/APIAddress及所有其他local字段lossless；Submit仅目标、Save才持久、install不Save/Push。Cancel确认前零POST，Node/API/selection/ABA/unmount隔离迟到读/accept，pending至实际POSTsettle；接受后关闭仅UI失效不冒后台取消，不自动重放unknown。#2271 同面板按所选内核提供显式安装、原 Task 的新装/复用收据及独立最近运行观察；sing-box 未有正式业务 Apply，安装不改变运行。原formsEditKey/editGroup/所有旧生成guard保持，无第二目标/状态真相。 #2243沿原#2237 useSystemNodes source-tagged listNodes/原ApiDraftEditor单调key，DraftExport原生命周期隔离Node/API/ABA/unmount/忽略Abort迟返Blob或errors。当前已持久v1空态可下载，加载失败/未选不可用，未保存invalid rawpatch不阻下载。两按钮共用独立pending/abort/代际防重复，不锁编辑/换Node、不触发父view/text/forms key；后续显式Save独立，文件为GET事务当时完整持久六字段，不承诺先前UI版本跨请求原子性。原JSON下载/导入、Save/Compile/Push与表单/preview/diff状态保持。 #2239/#2246原begin/finish/active与Node/API/editor递增key接明确格式/File确认/Cancel/导入；切格式仅清File/确认，原四local文本和保存状态保持，pending/relay busy同锁。只原File直传，不按扩展名/MIME猜格式或读为JS/YAML对象；确认当前Node/文件和中央完整Document及四local编辑被替换的影响、独立Client/Binding不变与显式Push边界。Cancel零POST/DB/local；旧来源/ABA/unmount/忽略Abort的迟到成功或失败不得覆盖当前view/local/forms。成功仅用原lossless完整保存Draft/目标node_id校验/acceptView更新view.draft/四文本/saved/formsEditKey，保node_clients；失败保持本地值。Basic先核四完整local再原Save，不用文本覆写掩盖失值；null文本仍null/持久nil，五Copy/Relay/Hostname/Templates只读选项取原空视图，保显式选择/__none__/required/重置和Clients Missing Binding，不赋回null为[]或改PATCH。原PATCH四组null拒绝；Save持久化显式编辑和恢复，Compile读持久Draft/当前Binding-Client并保完整14字段/config=json/原错误；五版本及独立身份/A-B/history/revision/applied保全，无隐式Compile/Push/Task。 #2292 原正常版本面板只读同次已存runtime/instance，保旧实例/Xray/安装Task来源；无时刻不补造；新读清旧detail，失败/重叠/Node/API/Core ABA不冒本次结果。明确代际冲突不合并显示共同版本，保存/Push/安装行为不改。 #2294 normal Update local 不写持久；原 Save/GET 同次真实 typed 配置，显式选值/清回默认仅改该字段，原身份/引用/未改配置与本地编辑、重开保持；未知值保值且 compile/validate 原字段拒绝。默认不写新的 DNS 策略，明确 only/prefer/literal、配置校验非业务应用；无新API或应用状态。 #2295 原 Update local/Save/reopen，明确 Set/Unset 仅修改 send_through，不自动清 DNS/身份/其他配置；另一 Node/内核不串，未绑定族系统选择；配置校验不代表实际归属/回源/NAT/应用。原 API/Task/revision 等保持。 |
| Result / debug | #2147 账户/私钥不进公开摘要或错误；失败保local，异步沿原formsEditKey和两guard失效； #2115 沿原issue/Review禁用，全部typed引用使用当前完整数组路径和精确原ID或tag；非候选内部/双源/非string/坏matching不呈现认证，selected冲突不猜测。原Save失败保local/code/request_id，普通account缺值不冒Compile有效性，无新错误码/业务日志/自动恢复或Core保证。 #2109提示普通远端上游/参数待补/未保存；三选择与WS+REALITY明确修正，无默认安全降级/秘密回显。坏相关JSON/row shape保local禁Add；缺必要值由原Validate/Compile真实code/request_id/无产物返回，原表单显式补齐恢复；无新错误码/业务validator/认证生成/探测重试。 普通VLESS六字段#2083：只报选择/当前shape/本次Set表示错误与原Save/Compile结果；隐藏id摘要、不暴露内部凭据，取消/no-op保持原local，原真实Compile认证失败零产物并由同表单显式Set恢复；不造Web业务validator、不自动修来源/默认或重试。 普通入站单删仅必要lossless表示/所选空或重复身份定位阻止，显示Node/ID/tag/protocol独立确认，不回显secret或自动修配置。提示已读关联非冻结、须现Clients明确处理与同ID残留风险；配置保存/Compile不确认运行监听。原Enabled悬空Compile真实code/request_id/无data，disabled引用不因成功消失；原Save失败保local，无新错误码/业务日志或managed来源猜测。 沿common Result显示backend code/request_id/details；ok:true且valid:false保持配置失败；保存失败保文本、compile失败无假JSON，编辑/保存使旧预览失效。无默认Core/API/Profile、无自动Push/retry/polling；last_applied_revision不证明新编辑已应用。 基础编辑坏inbounds/outbounds文本或选择形状阻止打开并保原文本，缺引用保原值，编辑port检查整数1..65535；同local提交清旧validation/preview/Diff。 TLS坏相关对象/Certificates形状保JSON并阻止表单，uint64仅输入表示范围校验；ECHServerKeys默认隐藏，目标文件路径不探测或签发。AllowInsecure=true沿原真实编译错误，不伪成功或自动代填安全设置。 REALITY只检查本次JSON/matching对象和string/string[]表示，原组合与Core业务合法性保持；PrivateKey不回显日志/公开证据，无target扫描/新错误码；密钥仅经#1892显式生成。 #1892沿Result安全显示code/request_id，不回显private key，网络/aborted/invalid response保编辑。 #1911私钥/PSK原摘要及password输入隐藏；reserved显式空或三个0..255十进制bytes编码原Base64，表示错误保输入；MTU仅精确int32表示检查，必要字段/业务由原builder报真实错误。坏相关shape保JSON，无默认/别名/密钥生成。 Auth原摘要/password输入隐藏，不进日志/公开证据；原JSON/Compile显式查看保持。相关坏shape保JSON并禁表单，真实timeout1/endpoint/version/Masquerade错误由原Compile返回，不静默seed/trim/修复。 #1922相关hysteria2/security/TLS坏shape保JSON并禁相关表单，不扫描/修无关字段或server-only成员；版本/组合/pin/name/ECH解释交原provider/Core。pin保持string，提示官方hex/逗号多pin，无数组/Base64别名或Web证书validator；空Fingerprint=None不seed。 #1924相关FinalMask/nested对象-list-row坏shape保原JSON并禁相关表单，不扫描修复无关TLS/transport；settings仅lossless JSON语法/整数仅Go十进制表示范围，业务由原validator。 #1926 / #2103 / #2105 只检查本Set表示/精确Go范围，domain/address原string由唯一helper判断；坏Sockopt/HE/custom shape保JSON并禁相关表单，不扫描修复无关arm。三新拨号协议与Freedom非法saved Sockopt经原HTTP500/INTERNAL_ERROR/request_id无data，同非法DB原CompileFrozen整体零产物/私有code-path-cause-outbound_id；同原表单明确合法值Submit/Save恢复，不加Save业务validator/API-log改动或新错误码。 #1930四控件仅Set表示/int16范围错误；policy提示reject/allow/skip保空/未知，由原C16-F09/C17-F03及HTTP返回真实非法policy/整体无产物，不造Web业务validator或运行兼容声明。 #1936相关matching对象坏shape保JSON并禁表单，仅Set表示/port范围报UI错误；encryption/endpoint组合由原builder，指纹/公钥/ShortID/SpiderX运行解释交Core，不trim/seed或静默修复。空encryption原Save后Compile真实失败无产物，显式同表单修正恢复，不造Web业务validator或新错误码。 #2107仅原来源/matching/final_mask相关shape与Set表示/Go范围检查；坏shape保JSON/禁相关表单，原WS+REALITY业务拒绝与unsupported congestion HTTP500无data沿原Compile，同表单显式修正/Save恢复。无新错误码/账号生成/trim/seed/无关arm修复；精确限制取docs/pm/PM16/workers/outbound-vless-upstream-finalmask-form.md。 #1942相关shape保JSON/禁相关表单，原重复tag或空被引用tag由Validate/Compile真实失败；不trim/命名/去重或扫描改raw自写tag引用，不造IP或Core业务validator。send_through只证明存储输出，不称主机可绑定或网络转发；dependency仅graph。 #1946坏JSON/row shape保local并禁新增，tag不trim/命名/去重，重复或必要协议值错误由原Validate/Compile真实返回，现表单显式纠正；新增未保存，不称可运行/已应用，无新错误码或认证生成。 #2099 仅实际改变类别旧→新、旧参数将清/需现matching表单补齐/未保存提示，不回显敏感值；实际改变最终WS+REALITY禁Submit并保两选择供显式纠正，未改非法组合不新挡共同字段。不默认另一轴/安全降级；内部/坏组仅组合不可编辑而共同Basic保持，聚合download保留与原父XHTTP失败/显式Unset恢复如实提示，原backend错误保持。 #1951 坏JSON/row shape保原local并禁新增，显式字段只查冻结表示/组合；tag/decryption/flow不trim或补默认/凭据，重复tag-port由原Validate/Compile真实失败并由现Basic显式纠正。新增无假可运行/已应用状态，无新错误码或网络/身份生成。 #1953 decryption原摘要隐藏/password输入，不进日志或公开证据；非对象protocol_config保JSON/原基础可用，不补shape。成员Keep保unknown/null/非string原值，Set原string/Unset仅该键；原builder真实错误保持，不造Web Core合法性或必然失败校验，Compile不证明Core支持。 #1955 实际组合改变后WS+REALITY禁Submit并显示具体原因/保两选择供显式纠正；未改组合不新校验修复。旧→新及清参数/待现表单补齐/未保存提示只含实际改变类别，不回显私钥证书；原Compile真实错误保持，不自动降级none或改另一侧。 #1957 / #2111 坏相关JSON/row保原local禁Copy，VLESS候选由成熟reader排除不合source/matching shape，原六所选坏arm沿旧错误；不fallback修shape、trim/造tag/新凭据或业务validator。提示同Node完整配置副本沿用源连接认证、尚未保存，不回显秘密。重复tag留原Validate false/Compile失败无产物、原Basic显式纠正；原Save失败保local/code/request_id，无新错误码/自动Save-Compile-Push/探测重试。 #1959 坏JSON/array/row保原local禁复制，不fallback修配置/trim/自动tag-port/生成凭据；提示当前节点未保存副本沿用源连接安全参数、独立Save与Clients显式关联，不回显秘密。重复tag-port仅原Validate/Compile真失败经原Basic纠正，无新Web业务validator或错误码。 #1965/#2117失败保tag/target/三引用及原common code/request_id；秘密隐藏，ordinary父/下载非敏感环境命名白名单，implicit default排序提示保持。Copy shape资格、typed保全/原Compile与Core运行分开；新optional null/type错误沿原decoder，不造新错误/自动retry。 #1999 明确所选Node/id/tag/protocol与最终确认，秘密不显示；存活引用逐项指出inbounds[i].default_outbound_id/outbounds[i].dependency_outbound_id及in/out同级sockopt.dialerProxy位置并保原文。缺失-null-empty无引用；必要shape/所选空或重复身份沿实际路径阻止，不造通用validator/新错误码。披露implicit default与opaque限制，不自动改引用或补Freedom；原Save/Validate/Compile错误与code/request_id保持。 #2093坏相关shape保JSON并阻止编辑，原非法scalar可Keep或明确Set/Unset恢复；UI只检本Set必要表示，type业务错误由原Compile，原code/request_id/失败零产物。 #2101 仅本题实际容器shape/明确Set Go表示错误和原Save/Compile code-request_id；错误shape保原JSON不静默重建，父Keep/Unset忽略暂存子错误。原Freedom builder/renderer不验证全部finalRules业务含义，不伪造未知action的Compile失败或把成功当Core接受，无新业务日志。 #2113存活下载引用或必要shape错误显示outbounds[i].vless.download_settings.sockopt.dialerProxy及对应容器完整路径，精确当前数组位置；原issue列表/Review禁用与Save code/request_id保持，无新错误码或Core运行保证。 #2239只原action/error code/request_id提示，无File/Document/secret新日志；保存/Compile/fixture不冒Node应用。 |
| Minimal verification | #2293 固定 .12 无入口，新 .13 正常页面双Node/Core独立真实GET、重开/切选和实际缺/未确认/多版本旧路径，保原两Task/两观察/草稿及已信任同库；[固定包独验](https://github.com/wcyws/xui/releases/download/controller-2273-dual-core.13/installed-core-verification.json)。 #2201 Worker/PM不同封存input的正常production保存源/明确第二Profile、Build-Cancel无saved写、完整列表Add/Save、Clients独立Binding、原Basic-XHTTP-TLS、同DB-key新进程-browser、完整14字段Compile及固定Core配置接受已通过；完整材料与限制见 docs/pm/PM12/workers/cfxhttp-preset.md。 #2147 正常production Generate/Import-Add-原控件Save/同DB-key新PID-profile回读/full14-显式ID路由Push-applied-真实WARP TCP/UDP、A-B限制/受限重建拒绝/恢复和错误peer拒绝无direct绕过/原控件纠正恢复已由PM不同原账户/input独立亲验；原两场完整224MiB fit及每场92原件核读/hash ACK/释放取 docs/pm/PM16/workers/warp-wizard.md； 普通入站单删已由PM继任完整审spec/diff/provider/固定Reference/全部执行source-input-assertion，以原派前不同完整封存、新DB/原新key首次正常生产独立亲验通过，seal和完整预期零修订；实际原件及边界取 docs/pm/PM16/workers/inbound-delete-form.md#pm-独立验收与产品边界。最小证明取 docs/pm/PM16/workers/inbound-delete-form.md：两P0明确选择/独立确认/Cancel、完整lossless幸存值/精确数字/presence/顺序与另三组；原已读真实Client/Binding含disabled、原Clients显式取消目标保剩余IDs/Enabled与最后[]保行，Enabled悬空原失败/明确恢复、disabled残留保持；同DB-key新Controller PID/browser profile实际删除候选及保留代表控件回读、完整Document和十二字段config-json/真实身份maps/全部trace/保留路由，动态全schema/table-row-column-BLOB核pure-Compile启停零业务写、Draft三列+1与独立BindingSave获准差异/其他非零状态保持。新旧受影响Submit含no-op双向失效/两生成guard/原Save失败保local、TS/正常embedded build；HTTP模拟/准备-GET初始化/polling/local词法-typedDB-renderer边界分列，不扩旧迁移网络。 #2115 PM独立全文审适用spec/provider/固定Reference、最终一helper资格/两定向测试及六参数化normal production source/input/断言，以派前不同Aspen-Sequoia-Banyan-Magnolia/Ginkgo/Palm/Teak八完整Document/两完整full12原literal、新DB-key首次本人亲跑通过，预期零修订。实际双typed inbound-ID/download-tag引用阻止/Cancel零写，原Basic/下载Sockopt分别明确改保留对象，四次空选择-Review-独立final Confirm仅删index；未Save Compile仍baseline，唯一Save仅inbounds/outbounds整组及目标三列/version+1。新Controller PID/profile同DB-key真实保留ordinary六连接/download/inbound/Freedom控件、完整GET/Save Document与六次十二字段config-json/身份maps/Normalize warnings/Graph findings/每条trace严格全等。九local纯动作、Compile/启停全46schema22表44行3BLOB及非零身份Binding/A-B/水位贡献历史/otherNode/Task-revision-applied/key保持；原六/四ordinary reader none-TLS-Reality、内部双源非string坏matching/id缺-null-空、全部引用/所选冲突/ID-tag无trim/self-opaque/lossless/确认/现失效-noop两guard/失败Save定向组件和TS-normalbuild通过。旧#2113原seal零修订/失败及#2111/#2109/#2107 own-null-r2/六Sockopt按未改版复用，不重跑旧字段/Core网络Push矩阵；原件/材料/准确生命周期只取 docs/pm/PM16/workers/outbound-vless-delete-form.md 和 /work/xui/.local/vless-delete/2115/PATH_MAP.md。 #2109已由PM独立审完整spec/diff/provider/固定Reference/六Caller source及输入断言，以派前不同Elm-Spruce-Pine-Poplar原封存input/五完整十二字段literal、新DB-key正常embeddedSPA亲跑四目标全从Add/现连接和matching控件产生：RAW+none空集合、XHTTP+TLS/WS+TLS/gRPC+REALITY已有集合，37个本次参数value加四对象ID/tag/两轴新Controller-browser逐项回读，八成功完整Compile严格type/key/逐值全等。新增未Save仍旧Compile、缺值原Save/HTTP500无data及同库原cause/zero Frozen、原控件明确恢复、原入站新ID Save重开新tag路由通过；24 pure/Compile及重开完整schema/每表行/BLOB零业务写，四Save仅目标三列各+1，全46schema/22表44行3BLOB及原身份/内部-HY2-download/非零独立A-B/history/revision-applied-Task/other Node保全。四受影响组件核明确三选择/tag/首空闲ID/空arm/Cancel-lossless/WS+REALITY修正、原#2109时点旧六创建与Copy-Delete六集合/all-VLESS排除、原shared key/no-op/两guard/Save失败及TS/normalbuild通过。预期零修订；完整原件与中心持久/应用限制仅取 docs/pm/PM16/workers/outbound-vless-create-form.md#pm-独立验收与产品收口。 #2091已由PM独立审完整spec/diff/provider/固定Reference/最终五源，以派工前不同Spruce/Juniper input/full十二字段literal oracle和新DB-key亲跑正常production embedded SPA：全部33实际控件Submit-Save/同DB-key新Controller-browser action-value-range-type-Headers回读、五次完整Compile、ServerMaxHeaderBytes=-1原HTTP500无data/同表单16384明确恢复通过；46schema对象/22表42行3BLOB及独立状态保全，四Save仅目标三列各+1。新XHTTP/原入站-上游组件、28旧入口双向Submit-noop/两guard/原Save失败、TS与正常build通过；完整原件和准备/polling限制取 docs/pm/PM16/workers/outbound-vless-xhttp-form.md#实际实现材料与-pm-独立验收，不增Core/VM/Push网络证明。 普通VLESS#2089已由PM独立审完整spec/固定Reference/diff/provider-consumer/最终五源，以派工前不同Redwood XHTTP/Cedar gRPC封存input/full literal oracle和新DB-key亲跑正常production embedded SPA：十actual action/value控件Submit/Save、同DB-key新Controller/browser全控件回读、五阶段完整十二字段Compile全部通过；baseline=unsaved、saved=reopened=recovered，原encryption空值HTTP500/INTERNAL_ERROR无data、明确修复完整恢复。46schema对象/22表/42行/BLOB、纯操作/启动退出及独立非零状态保全，四Save仅目标document/version/time各+1；定向Keep-Set-Unset/空白-empty/presence/lossless/shape、27旧入口双向Submit含no-op/两REALITY guard/原Save失败与失效seam/旧RAW和普通上游组件/typecheck/正常build通过。最终材料仅补已有XHTTP false/0精确audit映射，PM跑最终hash；原Worker已执行manifest保留。normal polling保启用、invalid-key/sentinel隔离与零连接、两Controller exit0分列；local词法/typed规范化/renderer omitempty/网络含义分开。完整材料与PM独立亲验取 docs/pm/PM16/workers/outbound-vless-reality-form.md#pm-独立审查与生产亲验，旧Core/renderer按未变版本复用，无新网络矩阵。 普通VLESS#2087已由PM独立审完整spec/固定Reference/产品diff/provider-consumer及五份可运行源，以派工前封存Orchid WS+TLS输入/完整literal oracle、新DB-key亲跑正常production embedded SPA：十三实际action/value/string-row控件Submit/Save、同DB-key新Controller/newbrowser全13实际控件回读、五阶段完整十二字段Compile的config/json/三maps/warnings/精确finding/trace均通过。unsaved=baseline、saved=reopened=recovered；AllowInsecure=true原500/INTERNAL_ERROR无data及零写，显式false完整恢复、无自动pin/name。全46schema对象/22表/42行/BLOB、所有纯操作/启动退出零写，四Save仅目标Draft三列各version+1，内部身份/Binding/非零独立A-B水位贡献history/另Draft/applied/revision/Task保持。定向完整十三成员/Keep-Set-Unset/逐行空重复顺序-零行/折叠动作保输入/来源shape/Cancel-noop/lossless、26旧入口双向Submit含no-op/两REALITY guard、原Save失败/失效、HY2与普通上游组件/typecheck/normalbuild通过；HTTP模拟与production分列。正常polling启用，invalid SSH-key/sentinel隔离/零连接和两Controller退出0/端口释放已核。PM额外断言按原generic API error及typed inactive-null合同纠正，原script/log保留，产品/input/封存oracle/production原件未变。完整可运行材料、独立结果和local/typed/renderer/网络限制只取 docs/pm/PM16/workers/outbound-vless-tls-form.md#pm-独立审查与生产亲验；旧#2081/#2083/#2085/#1936按未变版本复用，无Core/VM/Push新证明。 普通VLESS#2085由PM16独立审完整spec/diff/provider-consumer及最小材料，以派工前sealed Iris WS+gRPC双目标/新DB-key/完整literal config与三identity maps oracle亲跑正常production embedded SPA：十三实际控件Submit、未Save完整Compile旧值、原Save、同库新Controller/newbrowser十三action/inputValue/Headers回读、完整十二字段Compile通过；原六字段Unset encryption真实500无data/显式Set恢复保持十三字段。baseline/unsaved完整同值，saved/reopened/recovered完整同值；WS max uint32/Headers/true、gRPC int32最小负timeout/最大正health/负window/false-true及renderer-only归零、完整config/json/API/policy/routing/stats/内部凭据、三maps/精确trace和两个原不可达finding符合独立oracle。全46schema对象/22表/42行含BLOB、全部纯操作/重开/退出保值，四Save仅目标Draft三列各version+1；身份Binding/非零独立A-B/usage-watermark-history/applied/revision/task/另Node保持。Worker不同literal双目标材料亦通过；定向十三字段/来源/保真/Cancel-noop和公共25旧入口双向Submit含no-op/两REALITY生成guard、原Save失败/重读/恢复/Node/API、受影响组件/TS/normalbuild通过。完整原件与限制 docs/pm/PM16/workers/outbound-vless-ws-grpc-form.md#pm-独立审查与生产亲验；#2083旧六字段证明按其原任务复用。未改#2081 backend/Core网络按版本复用，无VM/Push或全部参数网络效果新声称。 普通VLESS #2081由integrating PM05独立不同预选输入/oracle/新DB-key，正常production embedded SPA JSON Save→同DB-key新Controller/browser回读→完整Compile→未改写官方Core上游marker及仅同JSON错id新连接负控；入口/Binding/stat/内部旧值/applied与独立状态保持，Save仅Draft、Compile纯读。参数化材料与真实限制取 docs/pm/PM05/workers/vless-upstream-draft.md。 fixed head Web typecheck/build与受影响REST/组件公共行为；PM独立production嵌入SPA→Controller/SQLite/PM04/IR/Compiler浏览器保存/重读/重开/最终JSON，真实失败及RawPatch三态/大数consumer往返；见PM16 draft-workspace-ui任务。 Diff真实嵌入SPA/来源/纯读与关键失败由PM17 #1837独立验收。 本能力正常executable嵌入SPA/SQLite→两历史明确选版/确认/新保存重开→原显式Push/真实SSH-SFTP/Agent/官方Core/新revision确认；相邻失败与保输入seam见PM17 workers/revision-restore.md。 #1855两P0公共form→同local文本→原Save/Reload、取消/no-op/高级数值absent/null/坏JSON/失败/相关文本/Restore/Node/API/迟到隔离；PM独立正常嵌入SPA/SQLite两P0保存/进程页面重开/原Compile，SQL500保输入及全表保全，原显式Push使真实VLESS新监听/default路由A→B且旧监听关闭，边界见PM16 workers/inbound-basic-form.md。 #1861公共组件完整27+6字段表达/presence/大数/range文本/no-op/取消/非法shape/模式不清值、同local→原Save真实REST client失败保输入及原基础/历史/恢复/Diff/目标pending隔离；PM独立正常嵌入SPA/14migrations/SQLite的新表单→原Save/真实SQL500→同库进程页面重开/Compile→原网页显式Push/官方Core新连接成功、旧参数及错session拒绝，padding/NoSSE生效；预备身份BindingA-B与隔离system-manager边界见PM16 xhttp-inbound-form。 #1863公共组件WS5/gRPC8/map/bool/uint32/int32、presence/全部numeric token/取消/no-op/坏arm与目标pending隔离及原consumer回归；PM独立fixed产品正常嵌入SPA/14migrations/SQLite新实际表单→原Save/真实SQL500保local→同库进程新页面重开/Compile→原网页显式Push/真实SSH-SFTP/CLI-UDS/Agent/官方Core两transport新可用旧拒绝及错WS Host负控，完整13字段存储输出、零隐式SSH/Apply与全表保全；预备身份BindingA-B/system-manager隔离及边界见PM16 ws-grpc-inbound-form。 #1867公共组件完整timeout+八字段、多行/map/uint32/int32、对象absent/null/{}与成员presence、原数字token/其他对象/组、取消/no-op/Type折叠不清值、真实Version只读及原consumer/目标pending隔离通过；PM独立fixed正常Controller嵌入SPA/14migrations/SQLite由新表单输入全部字段→原Save/真实SQL500保local与全表→同库进程新页面重开/Compile→一条原网页显式Push/真实SSH-SFTP/CLI-UDS/Agent/官方Core，使HTTP3从404变201及新header/多行body，合法原身份新隧道可用、错误身份无隧道。Save/Compile仅Draft变更/零隐式SSH-Apply，身份BindingA-B账本旧Bundle保持；预备Node/TLS/身份与精确探针规则/system-manager隔离见PM16 hysteria-inbound-form，不重跑1865 mode矩阵。 #1880完整TLS16/证书6、逐行数组与uint64/presence/词法/取消/no-op/坏shape/原consumer失效隔离的公共组件及typecheck；真实嵌入production SPA/SQLite两P0表单Save、文件锁实际500保local/全表/schema/Node、同库进程新页面重开/Compile、AllowInsecure=true真实错误/显式false恢复与一条原网页Push/官方Core证书A-B和TLS1.2-1.3/合法原身份与错身份、版本负控，验证owner/实际结果取PM16 inbound-tls-form。 #1889九字段公共组件/取消no-op/逐行空重复顺序/隐藏私钥/词法presence及原consumer-pending隔离、typecheck/正常production build通过；PM独立新正常嵌入SPA/14migrations/SQLite全九值表单Save/真实WAL锁500保local全表schemaNode/解除恢复/同库进程新页面重开Compile通过，前四输出后五过滤。一条原网页显式Push经真实SSH-SFTP/CLI-UDS/Agent/官方Core，新ShortID B+原身份独立连接取得marker、旧A和错UUID拒绝；保存编译零隐式SSHApply，身份BindingA-B账本历史旧Bundle保持。实际结果与prepared target/key/Node/身份及system-manager隔离见PM16 inbound-reality-form。 #1892仅新增API/两字段/失败取消和迟到隔离、正常production嵌入SPA/SQLite重开与原显式Push/官方Core新配对可用及不匹配公钥拒绝；旧SQL500/九字段/身份/TLS矩阵按原范围复用，见 docs/pm/PM06/workers/reality-keypair-form.md。 PM06已独立在ef435760亲跑新增正常embedded SPA/14migrations/SQLite真实生成两key编辑→原Save/同DB新进程新页面重开/Compile→原网页一条显式Push/官方Core对应API公钥新连接marker和不匹配公钥拒绝；生成/local/Save/Compile零隐式应用，新失败/取消/手改/NodeAPI/pending/text迟到隔离通过。精确证据和披露边界见 docs/pm/PM06/workers/reality-keypair-form.md#pm-独立验收与交付。 #1896 PM独立fixed产品正常embedded SPA/14migrations/新SQLite真实生成与取消→原Submit/Save→同DB新进程新页面重开/Compile通过；生成/取消/Submit零写、Save仅Draft、Compile纯读，列表/客户端其他编辑及身份Binding/A-B/history/Task/applied保持。新增Result/失败/取消/迟到隔离定向检查通过，provider/renderer/Push未改而复用#1889应用证明。精确新证明与polling预备无效SSH key/零Node连接限制见 docs/pm/PM06/workers/reality-shortid-form.md#pm-独立验收与交付。 #1898已通过最小证明：公共完整类型/presence/精确HE uint64/TFO bool-number/列表稳定行/取消失效与原consumer回归、typecheck/正常production build；PM独立新正常embedded SPA/14migrations/SQLite两P0全字段表单→原Submit/Save→同DB新进程新页面重开/Compile，Submit零写、Save仅Draft、Compile纯读及身份BindingA-B保持；API/renderer未改不重跑旧SQL500/TLS/SSH/VM矩阵，真实结果取PM16 inbound-sockopt-form。 #1900 公共完整 ordered masks/任意 raw JSON/QUIC14/typed hop/presence/精确整数/稳定行/取消 no-op/shape/原失效，原 XrayPage/XHTTP/Sockopt/typecheck/正常 build通过；PM 独立正常 embedded SPA/14 migrations/新 SQLite 两 P0 全实际控件→原 Save→同 DB 同 key 新进程新页面全控件回读→Compile与真实 validator失败修正恢复通过。全表 Cancel/no-op/Submit/回读/Compile零写、Save仅Draft，原字段身份 BindingA-B/历史保持；normal polling/预备不可用key/sentinel限制与完整材料取 PM16 inbound-finalmask-form，不计 mask/QUIC/UDP Hop网络效果或重跑旧 SQL500/TLS/SSH/VM矩阵。 #1903公共五字段/全部原新表单双向no-op/原Save失败保local及目标生命周期隔离、受影响XHTTP、正常typecheck/build通过；PM独立正常embedded SPA/14 migrations/新SQLite两协议五控件Save、同DB/key新进程新浏览器十实际输入回读/Compile、真实认证失败纠正及全表边界通过，材料和限制见 docs/pm/PM16/workers/outbound-proxy-form.md#pm-独立验收与交付。 #1905已接已有Freedom四常用字段/完整fragment-noises typed成员与Blackhole显式none/http同源表单，原local/Save/同库新进程新浏览器22实际控件回读/Compile由PM独立正常生产亲验通过；完整合同 docs/pm/PM16/workers/outbound-direct-form.md#pm-独立验收与交付。 #2101 Direct完整nested/list/presence、空未知/精确uint32-int32/稳定规则-port行/父动作/Cancel-no-op与原Page本题最小Submit-key-两guard/Save失败保输入，PM亲跑组件/typecheck/正常production build通过。Worker已交五份可运行必要sources，PM亲审spec-diff-provider/source/输入断言后以派前不同Birch-Fir input/full12字段literal、新DB-key正常embeddedSPA独立通过两完整规则全部成员/有序Add-Remove、unsaved=baseline/原Save/三个新PID-profile全实际控件回读/七次完整Compile及Use空列表local []/Save-omitempty；全Document/46schema-22表-42行-3BLOB核对，身份Binding/独立非零A-B-账本-Task-revision-history保持，两Save只目标三列各+1、纯操作零写。实际原件和normalpolling准备隔离限制取 docs/pm/PM16/workers/outbound-freedom-final-rules-form.md#pm-独立验收与交付；旧#1905证明不重跑，Compile不推Core-VM-网络-Push/applied。 #1911公共全部字段/稳定列表/presence/token/隐藏secret/取消no-op/坏shape、十旧+WireGuard共十一表单双向失效及原Save失败/NodeAPI/pending/重读恢复/旧生成隔离、typecheck/正常build通过；PM独立production embedded SPA/14migrations/新SQLite五组全部输入Save→同DB-key新Controller新profile十一实际inputValue回读→Compile/一次空endpoint原失败同表单纠正通过。31全表schema快照证读/Submit/Compile零写、三Save仅目标Draft，其他NodeDraft/协议arm/身份BindingA-B/非零账本历史保持；normal polling/预备invalid-key隔离/typed规范化与完整材料取 docs/pm/PM16/workers/outbound-wireguard-form.md#pm-独立验收与交付，不计Core/WARP/隧道或重跑旧矩阵。 #1920定向公共四成员/presence/精确token/隐藏secret/取消no-op/坏shape、十一原加本题共十二表单双向no-op失效/原生成隔离、typecheck/build；PM亲验要求是正常production embedded SPA/SQLite四实际控件Save→同DB-key新进程新浏览器四实际控件回读→Compile、timeout1失败显式纠正、完整未改写Compiled.JSON官方Core上游marker/错Auth负控及全表纯读/仅目标Draft保存边界。材料/前提/限制与实际结果取 docs/pm/PM06/workers/outbound-hysteria-auth.md，PM独立亲验全部上述最小要求通过：14 migrations/14表14次pure、4Save仅目标Draft、4实际inputValue同DB/key新进程新profile回读、timeout1失败纠正、未改写官方Core受认证上游marker/错Auth新连接404；十二表单失效为HTTP模拟公共组件。精确前提与本地compiled Core消费边界取本题独立验收。 #1922公共十三字段/Keep-Set-Unset/逐行空重复顺序/Cancel-noop/presence/token/相关shape、十三原新表单no-op双向失效/原生成guard及typecheck/正常production build通过；PM独立完整diff/真实链/source输入断言审查、正常embedded SPA/14 migrations/新SQLite十三实际控件Save→同DB-key新Controller新profile十三控件inputValue/行值回读→Compile/共同与客户端原键/side-filter、AllowInsecure真失败显式false恢复通过。全schema/14表16次纯操作零写、5Save仅目标Draft且版本逐次+1，原server-only/endpointAuthtimeout/FinalMask/身份BindingA-B/非零账本历史保持。完整未改写Compiled.JSON官方Core正确叶pin新连接marker、仅同表单错pin新Core新连接证书拒绝/无marker/仅pin差异通过。准备及本地compiled Core消费限制取 docs/pm/PM16/workers/outbound-hysteria-tls-form.md#pm-独立验收与交付；不重跑旧Auth/SQL500/入站TLS/SSH/VM或全部高级TLS运行矩阵。 #1924最小证明已通过：nested/全字段/任意JSON-精确数值-presence/稳定列表/Cancel-noop/shape/十四表单双向失效、typecheck/正常build及实际受影响公共组件；PM独立完整diff/真实链/source输入断言审查及自身正常production embedded SPA/生产migrations/新SQLite全控件Save→同DB-key新Controller新profile实际全输入回读→精准Compile/一次原validator失败显式修正。全表schema纯操作零写，每Save仅目标Draft Document/version/time+1，原created_at/applied/其他NodeDraft/身份BindingA-B非零账本历史保持；准备/normalpolling无效key-sentinel/限制与实际结果取 docs/pm/PM16/workers/outbound-hysteria-finalmask-form.md。PM已亲跑新树run/pm-01默认正常build/14migrations/新SQLite，41实际输入回读、14pure全表零写、3Save仅目标Draft且每次+1通过；新出站/原入站FinalMask及十四表单工作区组件、typecheck均PASS。HTTP模拟与生产分开，不重跑旧网络矩阵。 #1926最小要求：两出站同级正确写回/完整20-HE4-custom6-XFF/type/presence/token/稳定行/Cancel-noop/相关shape及十五表单双向失效、typecheck/normalbuild/实际受影响公共组件；PM独立完整diff/provider-consumer/材料输入断言并在自身normalproduction嵌入SPA/生产migrations/新SQLite亲跑两目标全实际控件Save→同DB-key新Controller新profile全控件inputValue回读→原Compile、TFO bool-number/精确uint64/原HE0仅输出1-4及一次enum失败显式纠正。全schema/表纯操作零写、每Save仅目标Draft Document/version/time+1，其他协议arm/内部service身份/BindingA-B非零账本历史保持；材料与实际结果取 docs/pm/PM16/workers/outbound-sockopt-form.md。 PM独立亲验结果：完整diff/provider-consumer/八source实际输入断言已审，normalproduction embedded SPA/14migrations/新SQLite两目标全172实际控件Save/同DB-key新Controller新profile回读/原Compile通过，TFO bool-number/最大uint64/HE0仅输出1-4及一次原enum失败显式同表单恢复通过。16浏览器pure+2shutdown全schema14表零写，3Save仅目标Draft/version/time每次+1；其他arms/internalservice身份/BindingA-B非零账本history/compiled maps-trace保持。typecheck/normalbuild与出入站Sockopt/XHTTP/十五表单工作区组件通过，HTTP模拟与production分列；精确输入/隔离/typed规范化限制取该任务#pm-独立验收与交付。 #2103 PM已亲审spec/provider-consumer/最终diff/随交五source，以派前不同Juniper/Hazel完整十二字段literal亲跑freshDB-key正常embeddedSPA：全部20/HE4/custom6/XFF实际控件Submit/unsaved旧Compile/Save/同DB-key新PID-profile全回读、七次完整Compile全等，精确uint64=9007199254741217、HE零值默认仅输出/明确Unset、原HTTP500无data及同表单显式合法恢复通过；同非法DB原CompileFrozen私有cause/零Frozen纯读补证。四Save仅目标三列+1，17pure及重开全46schema/22表/42行/3BLOB、完整Document/身份/Binding/非零独立A-B/ledger/history/applied保持。定向Go/出入站Sockopt/下载/原Page key-noop双向失效/两guard/Save失败/TS/normalbuild通过；完整原件、随交入口与限制取 docs/pm/PM06/workers/freedom-sockopt.md#pm-独立验收与产品收口。 #1930 PM独立完整diff/原provider-consumer/八source输入断言审查与一次normalembedded SPA/14migrations/新SQLite亲验通过：七目标四字段共同Save→同DB-key新Controller新profile28实际值及35动作inputValue回读→七tag顶层mux原Compile；bool两态/int16正负零完整边界/三policy及空仅输出reject/disabled保成员，原非法policyHTTP500无产物同表单显式纠正恢复。36pure+2shutdown全schema14表零写，3Save仅目标Draft/version/time每次+1，其他arms/顺序/内部身份/Binding/独立A-B政策/两Client非零账本历史/完整maps-trace保持。typecheck/normalbuild/受影响公共组件通过；presence-token/Cancel-noop/shape、十六表单双向失效/两旧生成等使用HTTP模拟。实际准备输入/local-typed-renderer限制及全部材料取 docs/pm/PM16/workers/outbound-mux-form.md#pm-独立验收与交付，不计协议flow运行兼容或网络效果。 #1936已接表单且PM独立亲验通过：12 browser pure+2shutdown全schema14表零写，3Save仅目标Draft且version每次+1；九字段正确层级/已有目标/Keep-Set-Unset/presence-token/Cancel-noop/相关shape及无internal service凭据新入口，十六旧表单加本题共十七表单双向no-op失效/原两生成guard；HTTP模拟与production分列。typecheck/normalbuild/实际受影响组件、PM独立完整diff/source输入断言/真实链审查，normal production embedded SPA/生产migrations/新SQLite九实际控件Save→同DB-key新Controller新profile全九inputValue→原Compile/空encryption真实失败显式纠正，纯操作全schema-table零写/每Save仅目标Draft Document-version-time且+1、内部身份BindingA-B非零账本历史与其他compiled-maps-trace保持。实际结果/准备及typed-local-renderer限制取 docs/pm/PM16/workers/outbound-vless-connection-form.md#pm-独立验收与交付，不计Core网络/Push部署。 #2107已由PM独立审spec/diff/provider/五源输入断言并以派前不同Oak XHTTP+TLS全45值与Ash RAW+none/Beech WS+TLS/Cedar gRPC+REALITY精简值、新DB-key正常production亲跑通过：原Submit/未Save旧Compile/四Save仅目标三列+1、新PID-profile全actual回读及六次完整12字段严格type逐值全等；TCP Unset/own settings:null、原congestion500无data和显式恢复、全46schema22表42行3BLOB pure及重开零写、内部HY2-download身份/非零独立A-B/history保全。原组件及Page31入口互逆Submit-noop/两guard/Save失败local、正常build/typecheck通过；旧null预期及源码r2修订保留。精确原件/限制/生命周期只取docs/pm/PM16/workers/outbound-vless-upstream-finalmask-form.md#pm-独立验收与产品收口及唯一PR2108；旧#1940/#1924未变原证据保持。 #1942公共组件七已有目标/共同层两字段原string-optional presence-token/Cancel-noop/相关shape/tag无Unset、十八原新表单双向no-op失效和两原生成guard；typecheck/normalproduction build/实际受影响组件。PM独立完整diff/provider/source实际输入断言审查，正常embedded SPA/现migrations/新SQLite/持久key七目标两字段Save→同DB-key新Controller新profile14实际inputValue→按ID/新tag原Compile、default_outbound_id不改/最小路由新tag，重复tag原失败同表单显式纠正；pure全schema-table零写、每Save仅目标Draft Document-version-time且+1、身份Binding/internalservice/非零A-B账本history保持，允许排序/fingerprint/trace派生差异。精确结果/准备/local-typed-renderer限制取 docs/pm/PM16/workers/outbound-basic-form.md#pm-独立验收与交付。 PM本人normalproduction亲跑已通过：14实际控件回读/稳定ID新tag路由/排序变化与实际trace/原duplicate失败显式纠正；25browser pure+2shutdown全schema14表零写、3Save仅目标Draft/version/time各+1，所有其他表行/身份Binding/非零A-B历史/applied保持。十八表单no-op/两生成guard及Save失败为HTTP模拟，typecheck/normalbuild/受影响组件通过。 #1946公共空/已有数组真实六新增最小shape/Cancel/ID唯一稳定/lossless与十九入口互相失效/两原guard、typecheck/normalbuild/两相关组件通过。PM独立完整diff/provider/六source实际输入断言并在本人正常production/14migrations/新SQLite亲跑六UI新增经现协议TLS控件→5原Save→同DB-key新Controller/newprofile六ID-tag-protocol/16实际inputValue→完整Compile一致，显式新HTTP ID路由及duplicate valid=false/HTTP500零产物经同表单显式纠正恢复。38browser pure+2shutdown全schema14表零写，每Save仅目标Document-version-time且+1；原VLESS全arm/internalservice/Clients四Binding/独立非零A-B历史/applied/Task/revision/其他Draft及完整其他compiled/maps/trace按稳定ID与合法派生变化保持。原模拟HTTP失效/Save失败与production分列，source/实际输入结果/准备和local-typed-renderer限制取 docs/pm/PM16/workers/outbound-create-form.md#pm-独立验收与交付。 #2099 PM已独立审完整spec/provider-consumer/固定Reference/最终产品与五源，以派工前不同Maple input/四阶段完整十二字段literal（两SHA不变）、新DB-key正常embedded SPA亲跑：原Basic gRPC+TLS/common同Submit→现表单→未Save旧Compile→Save保download/原500无data且cause-path准确→仅返回XHTTP保TLS/现表单补齐和现下载明确Unset→Save/newPID-profile实际Basic/XHTTP/TLS/下载缺席→单transport gRPC保TLS→单security REALITY保gRPC→Save/newPID-profile实际Basic/gRPC/REALITY，全8成功完整config/json/三maps/warnings/validation/trace与4literal全等。3新PID/profile、23pure及启停全表schema零写，PM独立25对snapshot/全文Document允许差异；46schema/22表42行3BLOB/身份Binding/internal/非零独立A-Bhistory/applied保全，4能力Save+1准备Save仅目标三列各+1。Basic四transport/三security/来源坏shape/noop/token/下载、30旧入口双向Submit/noop/两guard/Save失败、完整Page/TS/正常build通过；组件HTTP模拟与production分列。所有原件/只读probe一次cause日志解析纠正及不变preseal取docs/pm/PM16/workers/outbound-combination-form.md#pm-独立验收与交付；未重验旧字段/Core网络/VM/Push矩阵。 #1951 PM独立完整diff/真实provider/六source输入断言审查及本人normalproduction嵌入SPA/14migrations/新SQLite/持久key亲跑通过：五UI新目标/现表单输入→4原Draft Save→同DB-key两个Controller/newbrowser十二实际控件记录→现Client两独立Binding→原Compile真实身份/maps/全部trace/显式路由及duplicate纠正。34browser pure+2shutdown全schema14表零写，4Save仅目标Document-version-time且+1，2Binding仅原关系获准字段；原身份/出站internalservice/独立非零A-B历史/其他NodeDraftTaskrevisionapplied保持。typecheck/normalbuild/两受影响公共组件通过，二十入口失效/两guard/Save失败为HTTP模拟；source/准备/local-typed-renderer限制取 docs/pm/PM16/workers/inbound-create-form.md#pm-独立验收与交付。 #2174 PM获准Cedarwave marker-allow-v2独立完整亲验与两定向组件/独立build已通过，原两curl28/旧curl52保全且不追认动态根因；原Page同client/生命周期/Basic Submit-noop使旧两REALITY生成失效，Save失败保local；正常嵌入SPA真实生成、原Save/同DB-key新PID-profile控件/完整Compile/网页Push/原native Blob-Core及Save-only Y来源分离，最小独立亲验与限制取 docs/pm/PM16/workers/vless-encryption-generation.md。 #1953 受影响公共Basic/XrayPage组件验证两字段与四基础共同Submit、Keep-Set-Unset/secret/presence-token/Cancel-noop/非对象保基础/HY2/真实受影响原失效/两生成guard/Save失败保local，typecheck/normalproduction build；PM独立完整diff/provider/source实际输入断言与normalembedded SPA/现migrations/新SQLite-key两实际控件Save→同DB-key新Controller/newbrowser actual controls→原Compile两绑定Client.flow/真实UUID-CoreEmail-stat/maps/Bindings保持，flow显式省略及一条null原失败同表单恢复。全schema-all-table pure零写/每Save仅目标Document-version-time且+1、独立非零A-B历史/其他行保持；HTTP模拟/prepared-polling/local-typed-renderer限制分列，精确结果取 docs/pm/PM16/workers/inbound-vless-protocol-form.md。 #1955 PM本人完整diff/provider/source/actual input/独立literal审查与公共Basic/XrayPage本题/typecheck/normalproduction通过；四transport三security单arm/单侧保真/最终原值noop/WS+REALITY/坏组-HY2/secret/19旧入口双向失效/两生成guard及Save失败HTTP模拟。正常嵌入SPA/14migrations/新SQLite同DB-key三Controller/browser，WS+TLS→gRPC+TLS→gRPC+REALITY，两次实际Kind/匹配字段回读、12原Compile真实UUID/CoreEmail/stat/Bindings、28pure全表零写与三Save仅目标Document/version/time+1；非零A-Bhistory/internalservice保持。准备隔离/local词法-typedDB-renderer/无网络Push限制与实际终态取 docs/pm/PM16/workers/inbound-combination-form.md。 #2111 PM已全面独立审完整spec/provider/Reference/diff及Worker六caller source/三作者和实际封存，以派前本人不同Rowan-Maple-Alder-Linden原input/四完整typed Document/三完整12字段literal、新DB与本人原新key正常production首次亲跑通过，预期零修订。四成功仅原Copy；rich XHTTP含完整download/advanced与其他arms，副本address/Path现控件独立编辑、源临时编辑显式恢复、全local独立保全；sameDB-key三ControllerPID/profile四ID-tag/六连接/matching-security52成员组与rich mark-大uint64HE/六XMUX/四Mux/FinalMask own-null/下载原控件真实回读。六次完整12字段response/config-json/maps-warnings-validation-trace严格key/type/value/顺序/大整数对原literal全等；原入站明确outbound-6后新tag路由，一次duplicate原Validate false/Compile500无data/code-request_id-local保留与原Basic恢复闭合。31pure及启停全46schema/22表44行3BLOB零写，四Save仅目标三列各+1，原身份Binding/非零独立A-B水位history/内部-HY2-download/Task-revision-applied/other-emptyNode全保全。Copy组件/普通Page27 reciprocal-noop-两guard/旧六Page20/fullPage/TS-normalbuild通过。完整source-原seal-HTTP-控件-DB-cleanup及限制取 docs/pm/PM16/workers/outbound-vless-copy-form.md#pm-独立验收与产品收口；local词法/typed规范化/renderer方向-default-省略/网络分列，不重跑旧全字段/Core网络，旧#2107own-null-r2与#2109seal/六Sockopt零修订复用。 原时点#1957 已由PM独立审完整diff/真实provider-consumer/七source实际输入与独立expected，并本人normalproduction embedded SPA/十四migrations/新SQLite-key亲跑六实际UI复制→原表单独立编辑→原Save→同DB-key新Controller-browser六ID-tag-protocol及每类代表控件回读→完整原Compile/明确HTTP副本ID路由；一次duplicate原false/Compile500无产物经原Basic纠正恢复。28pure+2shutdown全schema/十四表零写，4Save仅目标三列/version+1，真实身份Binding/VLESSinternal/非零独立A-B历史与全部其他行保持；公共六源保真/二十原入口双向失效含no-op/两guard/Save失败保local及typecheck正常build通过。准备/local-typed-renderer/HTTP模拟与唯一source/必要actual结果取 docs/pm/PM16/workers/outbound-copy-form.md#pm-独立验收与交付；未重验旧全字段/网络矩阵，无债。 #1959 公共两P0完整lossless复制/首空闲ID/明确tag-port/Cancel/非P0排除/源副本独立编辑与Page实际受影响全部Submit含no-op失效/两guard/Save失败保local，typecheck/normalproduction build；PM独立diff/provider/所有executed source输入断言及本人normalembedded SPA/现migrations/新SQLite-key两UI复制/原代表编辑/Save→同DB-key新Controller-browser实际控件→现Client显式Binding保源→原Compile完整配置/真实UUID-HY2Auth-CoreEmail-stat/maps-trace-default-route。未Save仍Compile旧、一次duplicate原失败显式纠正，全表pure零写/每DraftSave仅目标三列+1/BindingSave分列，prepared-polling/HTTP模拟/local-typed-renderer分开；材料与实际结果取 docs/pm/PM16/workers/inbound-copy-form.md。 #1962两P0正常embedded SPA/同DB-key新Controller-browser控件Binding重读/原Compile完整literal JSON/maps-trace/目标路由、409及真实后段SQL回滚见 docs/pm/PM15/workers/cross-node-inbound-copy.md。 原#1965历史六Copy原证明见 docs/pm/PM15/workers/cross-node-outbound-copy.md；当前#2117四ordinary saved-source实际Copy/三不同ID映射、source未保存local、原六连接与代表matching/advanced/download控件、独立Save/同DB-key新PID-profile/full12与显式ID路由、新下载失败保参数/dangling冲突及写后SQL全库rollback，PM派前不同seal零修订/新DB-key首次正常生产亲验及focused检查已通过，具体证据见 docs/pm/PM15/workers/cross-node-vless-outbound-copy.md；不重验旧矩阵。 #1999 PM已独立完整fixed diff/真实provider-consumer/九source/两完整不同新literal和预先oracle输入断言审查，正常embeddedSPA/freshSQLite-key亲跑取消/四typed引用阻止并给实际位置→原Basic-Sockopt明确转保留出口→六逐对象单删→未Save完整Compile旧→原Save实际inbounds-outbounds且目标三列/version2→3→同DB-key新Controller-browser六幸存原控件/两P0身份显式路由回读→三份完整12字段Compile与独立literal oracle全字段相等。29浏览器pure+两启动跨度+两shutdown全schema15表所有行与三个非零snapshot保持，仅一Save目标三列+1，其他Node/身份Binding/独立非零A-B政策账本水位/applied-revision-Task保持。公共六候选/显式目标/单独确认/Cancel/精确ID-tag路径/自引用/所选重复与必要shape/lossless完整幸存token、23相关入口no-op双向失效/两生成guard和Save失败local/code/request_id分别核，组件/Page/TS/normalbuild通过；受影响Copy/combination公共mode复用。HTTP模拟/local词法/原typed规范化/renderer排序省略与运行分列，原polling保留，不重验旧accepted/全仓Go/SQLfault/Core网络-Push，无产品材料债。完整材料与PM独立验收只取 docs/pm/PM16/workers/outbound-delete-form.md#pm-独立验收与交付，C13-F03未接Go service保持。 #2093要求两实际表单全部十叶、多键多值headers/path顺序，Cancel/Keep/no-op/Set、原Submit/Save/新PID-profile全部实际控件回读/完整12字段Compile、原type失败/同表单明确恢复、全schema/table/BLOB保全；PM预封不同input/wire/full oracle与新DB-key亲验，定向旧入口/两guard/Save失败/TS/normalbuild及pinned Core配置消费，结果取docs/pm/PM06/workers/raw-transport-fields.md #2093 PM不同预封input/full12字段literal、新DB-key正常生产20叶/6对象Save-新PID/profile-全Compile及真实type失败恢复、固定Core配置检查已独立通过；详见docs/pm/PM06/workers/raw-transport-fields.md#实际实现材料与-pm-独立验收。 #2105本consumer三协议全20/HE4/custom6/XFF/精确uint64及present-zero HE、旧保存/zero/真实helper错误消费与Blackhole不扩；最小shared key/no-op双向失效/两guard/Save失败local保持、typecheck/normalbuild。PM派前不同三目标input/full12字段literal，正常freshDB-key原完整控件Submit/未Save旧Compile/Save/新PID-profile全actual回读/全Compile/HE Unset/原500及合法恢复、whole Document/全库schema表行BLOB/非零A-B历史保全，由PM独立亲跑判断，实际结果与限制取 docs/pm/PM06/workers/dialing-sockopt.md#pm-独立验收与产品收口；旧#1926/#2103原实证保持，PM已用派前不同Cypress/Sycamore/Willow完整12字段literal、新DB-key正常production独立亲验通过：三全表单Submit/Save、新PID-profile94个value控件回读、七次全Compile/HE Unset/原500零Frozen私有cause与显式恢复；19pure零写、四Save仅目标三列各+1、全46schema/22表42行3BLOB及原身份独立非零A-B/history保持；本题Go/Web/key-noop两guard失败Save/TS正常build通过，旧证明不重跑。 #2113 PM已独立审完整spec/原provider/固定Reference、八行helper/两定向测试与六份caller source及Worker独立作者/原失败修订依据，以派前本人不同Hazel/Ash/Cedar原input/三完整Document/两十二字段literal及新DB-key正常embeddedSPA首次亲跑通过，预期零修订。实际Delete引用阻止/Cancel零localHTTP-DB→原下载Sockopt明确改保留tag/原Submit→空选择重新选目标/独立最终确认单删→未Save全Compile仍baseline→原Save仅outbounds/目标三列version+1→同DB-key两新PID-profile实际download与保留Freedom控件/全部VLESS及已删排除→三次完整十二字段config-json/maps/validation/trace严格全等。七pure及启停全46schema/22表/44行/3BLOB保全，唯一Save三列2→3；全部原身份Binding/独立非零A-B水位贡献history/Task-revision-applied/otherNode/key保持。组件/必要Page/TS-normalbuild通过，未重复旧矩阵；全材料/PM独立验收与准备local-typed-renderer-polling限制取 docs/pm/PM16/workers/outbound-download-delete-guard.md#pm-独立验收与产品收口。 #2243旧JSON/格式第三参数/原Blob/headers/errors/signal及两按钮共用pending、Node-API-ABA-unmount迟返隔离定向checks；完整新六材料，W一次public与PM派前不同输入一次正常嵌入SPA四文本Save→四unsaved texts+未提交Basic form→两原附件HTTPbytes→保全texts-form/全部schema-table-row-BLOB→同DB-key新PID-profile不Save重开一致，首结果/未验/原件取docs/pm/PM14/workers/draft-yaml-export.md。 #2239原JSON导入完整证明仍取docs/pm/PM14/workers/draft-json-import.md。 #2246：原新reader F05/完整typed-raw/native/alias/duplicate/null/presence、原JSON兼容/MIME/单doc/同1MiB/error-before-provider、真实同DB装配/TestBuildRouter(105)、REST/component File-format/Cancel/late/ABA/只读选择和strict typecheck/标准production build按固定15产品blob复用。原W公开normal及PM派前不同五seal在4b8a4a26的一次完整正常链已各有证据；PM逐链核两File六字段、Cancel三零、同DB-key新PID-profile、Basic四local先核Save、两完整14字段/Config=json/数组数字、nullable六consumer含Clients原missing Binding自动GET、显式restore保edited、六Document/五Version/metadata与全29表schema-columns-rows-BLOB/独立身份Binding-A/B-history-applied和六零写通过。原10项清单只逐项必在，原数字适用与null/数组边界不改。Conditional Templates原JSON合同允许focused补required/default/__none__/切换，saved-template条件正常UI/optional Compile/DOM/SQL-WAL/真实Node-Core-Agent-SSH-Apply-traffic未另跑，A/applied仍fixture。原失败与quota保持，运行源与随后仅文档差量/完整安全证明及唯一产品PR和生命周期取docs/pm/PM14/workers/draft-yaml-import.md及原Issue2246/2247。 #2294 fixed .13 RED 与固定 .14 同库两合成身份、正常中文四选择和 unset/new PID profile reopen、15 个实际普通 TCP 请求（11 成功，其余为预期失败） 消费实际原 JSON，原 A/B/Task/revision/其他表/key保留；[独立验证JSON](https://github.com/wcyws/xui/releases/download/controller-2273-dual-core.14/direct-dns-verification.json)。 #2295 fixed .14 RED 与 fixed .15 两合成节点、正常中文 Save/重开/选定 Node 独立、原 unset native byte equal、13 个实际普通 TCP 请求（11 成功，2 为预期失败），原表/key/Task/revision 保持；[独立验证JSON](https://github.com/wcyws/xui/releases/download/controller-2273-dual-core.15/direct-source-verification.json)。 #2296 固定 .15 组合界面真禁用和 compile400，新固定包正常中文 Save/同库新进程重开所选 Node 路径/TLS 保留及目标官校，[独立验证JSON](https://github.com/wcyws/xui/releases/download/controller-2273-dual-core.16/ws-tls-verification.json)。 #2297 固定 .16 真界面禁用/Compile400、新固定包中文 Save/同库重开/所选官校和同源消费，[独立验证JSON](https://github.com/wcyws/xui/releases/download/controller-2273-dual-core.17/grpc-tls-verification.json)。 #2298 fixed .17 RED、正常中文 HY2 保存重开及实际目标官校，[独立验证JSON](https://github.com/wcyws/xui/releases/download/controller-2273-dual-core.18/hy2-verification.json)。 |
| Paths | web/src/pages/XrayPage.tsx;web/tests/XrayPage.component.test.mjs;web/src/api/ApiClient.ts;web/src/api/restApiClient.ts;web/src/api/unavailableApiClient.ts;web/src/features/xray/OutboundDirectEditor.tsx;web/src/features/xray/outboundDirectFields.ts;web/tests/OutboundDirectEditor.component.test.mjs;web/src/features/xray/OutboundWireGuardEditor.tsx;web/src/features/xray/outboundWireGuardFields.ts;web/tests/OutboundWireGuardEditor.component.test.mjs;web/src/features/xray/OutboundHysteriaEditor.tsx;web/src/features/xray/outboundHysteriaFields.ts;web/src/api/types.ts;web/tests/OutboundHysteriaEditor.component.test.mjs;web/src/features/xray/OutboundHysteriaTLSEditor.tsx;web/src/features/xray/outboundHysteriaTLSFields.ts;web/tests/OutboundHysteriaTLSEditor.component.test.mjs;web/src/features/xray/OutboundHysteriaFinalMaskEditor.tsx;web/src/features/xray/outboundHysteriaFinalMaskFields.ts;web/tests/OutboundHysteriaFinalMaskEditor.component.test.mjs;web/src/features/xray/OutboundSockoptEditor.tsx;web/src/features/xray/outboundSockoptFields.ts;web/src/features/xray/SockoptFields.tsx;web/src/features/xray/sockoptFields.ts;web/tests/OutboundSockoptEditor.component.test.mjs;web/src/features/xray/OutboundMuxEditor.tsx;web/src/features/xray/outboundMuxFields.ts;web/tests/OutboundMuxEditor.component.test.mjs;web/src/features/xray/OutboundVLESSConnectionEditor.tsx;web/src/features/xray/outboundVLESSConnectionFields.ts;web/tests/OutboundVLESSConnectionEditor.component.test.mjs;web/src/features/xray/OutboundBasicEditor.tsx;web/src/features/xray/outboundBasicFields.ts;web/tests/OutboundBasicEditor.component.test.mjs;web/src/features/xray/OutboundCreateEditor.tsx;web/src/features/xray/outboundCreateFields.ts;web/tests/OutboundCreateEditor.component.test.mjs;web/src/features/xray/InboundCreateEditor.tsx;web/src/features/xray/inboundCreateFields.ts;web/tests/InboundCreateEditor.component.test.mjs;web/src/features/xray/InboundBasicEditor.tsx;web/src/features/xray/inboundBasicFields.ts;web/tests/InboundBasicEditor.component.test.mjs;web/src/features/xray/InboundCopyEditor.tsx;web/src/features/xray/inboundCopyFields.ts;web/tests/InboundCopyEditor.component.test.mjs;web/src/features/xray/CrossNodeOutboundCopyEditor.tsx;web/src/api/mockApiClient.ts;web/src/api/index.ts;web/tests/restApiClient.contract.test.mjs;web/tests/CrossNodeOutboundCopyEditor.component.test.mjs;web/src/features/xray/OutboundDeleteEditor.tsx;web/src/features/xray/outboundDeleteFields.ts;web/tests/OutboundDeleteEditor.component.test.mjs;docs/pm/PM16/workers/outbound-delete-form.md;internal/controller/drafts/vless_upstream_integration_test.go;docs/pm/PM05/workers/vless-upstream-draft.md;web/src/features/xray/OutboundVLESSUpstreamEditor.tsx;web/src/features/xray/outboundVLESSUpstreamFields.ts;web/tests/OutboundVLESSUpstreamEditor.component.test.mjs;docs/pm/PM16/workers/outbound-vless-upstream-form.md;web/src/features/xray/OutboundVLESSTransportEditor.tsx;web/src/features/xray/outboundVLESSTransportFields.ts;web/tests/OutboundVLESSTransportEditor.component.test.mjs;docs/pm/PM16/workers/outbound-vless-ws-grpc-form.md;web/src/features/xray/OutboundVLESSTLSEditor.tsx;web/src/features/xray/outboundVLESSTLSFields.ts;web/tests/OutboundVLESSTLSEditor.component.test.mjs;web/src/features/xray/OutboundVLESSRealityEditor.tsx;web/src/features/xray/outboundVLESSRealityFields.ts;web/tests/OutboundVLESSRealityEditor.component.test.mjs;web/src/features/xray/OutboundVLESSXHTTPEditor.tsx;web/src/features/xray/outboundVLESSXHTTPFields.ts;web/src/features/xray/InboundXMUXFields.tsx;web/tests/OutboundVLESSXHTTPEditor.component.test.mjs ;web/src/features/xray/rawTransportFields.ts ;web/src/features/xray/RawTransportFields.tsx;docs/pm/PM16/workers/outbound-combination-form.md;web/src/features/xray/OutboundFreedomFinalRulesFields.tsx;web/src/features/xray/outboundFreedomFinalRulesFields.ts;docs/pm/PM16/workers/outbound-freedom-final-rules-form.md;docs/pm/PM06/workers/freedom-sockopt.md;docs/pm/PM06/workers/dialing-sockopt.md;docs/pm/PM16/workers/outbound-vless-upstream-finalmask-form.md;docs/pm/PM16/workers/outbound-vless-create-form.md;web/src/features/xray/outboundCopyFields.ts;web/tests/OutboundCopyEditor.component.test.mjs;docs/pm/PM16/workers/outbound-vless-copy-form.md;docs/pm/PM16/workers/outbound-download-delete-guard.md;docs/pm/PM16/workers/outbound-vless-delete-form.md;docs/pm/PM15/workers/cross-node-vless-outbound-copy.md;web/src/features/xray/InboundDeleteEditor.tsx;web/src/features/xray/inboundDeleteFields.ts;web/tests/InboundDeleteEditor.component.test.mjs;docs/pm/PM16/workers/inbound-delete-form.md;web/src/features/xray/WarpWizard.tsx;web/src/features/xray/CoreVersionPanel.tsx;web/src/features/xray/coreVersionFields.ts;web/tests/CoreVersionPanel.component.test.mjs;web/src/features/xray/CFXHTTPPresetEditor.tsx;web/src/features/xray/cfxhttpPresetFields.ts;web/src/features/xray/DraftExport.tsx;web/src/api/draft-export.test.ts;web/tests/DraftExport.component.test.mjs;web/src/features/xray/DraftImport.tsx;web/src/features/xray/CrossNodeInboundCopyEditor.tsx;web/src/features/relay/RelayPanel.tsx;web/src/features/certificates/HostnameBindingEditor.tsx;web/src/pages/TemplatesPage.tsx;web/tests/DraftImport.rest.test.mjs;web/tests/DraftImport.component.test.mjs;docs/pm/PM14/workers/draft-yaml-import-materials/README.md;docs/pm/PM14/workers/draft-yaml-import-materials/setup.go;docs/pm/PM14/workers/draft-yaml-import-materials/run.mjs;docs/pm/PM14/workers/draft-yaml-import-materials/input.json;docs/pm/PM14/workers/draft-yaml-import-materials/expected.json;docs/pm/PM14/workers/draft-yaml-import-materials/primary.yaml;docs/pm/PM14/workers/draft-yaml-import-materials/nullable.yaml;docs/pm/PM14/workers/draft-yaml-import-materials/edits.json;web/src/features/nodes/SingBoxInstanceTraffic.tsx |
| Active owned paths | web; web/src/app; web/src/api; web/src/features/dashboard; web/src/features/nodes; web/src/features/xray; web/src/features/clients; web/src/features/templates; web/src/features/export; web/src/features/deployments; web/src/features/statistics; web/src/features/certificates; web/src/features/system; web/src/features/dd; web/src/pages/TasksPage.tsx;web/src/api/ApiClient.ts;web/src/api/types.ts;web/src/api/restApiClient.ts;web/src/api/unavailableApiClient.ts;web/src/api/mockApiClient.ts;web/src/pages/XrayPage.tsx;web/src/features/xray/DraftImport.tsx;web/src/features/xray/CrossNodeInboundCopyEditor.tsx;web/src/features/xray/CrossNodeOutboundCopyEditor.tsx;web/src/features/relay/RelayPanel.tsx;web/src/features/certificates/HostnameBindingEditor.tsx;web/src/pages/TemplatesPage.tsx;web/tests/DraftImport.rest.test.mjs;web/tests/DraftImport.component.test.mjs;web/src/api/index.ts;docs/pm/PM14/workers/draft-yaml-import-materials/README.md;docs/pm/PM14/workers/draft-yaml-import-materials/setup.go;docs/pm/PM14/workers/draft-yaml-import-materials/run.mjs;docs/pm/PM14/workers/draft-yaml-import-materials/input.json;docs/pm/PM14/workers/draft-yaml-import-materials/expected.json;docs/pm/PM14/workers/draft-yaml-import-materials/primary.yaml;docs/pm/PM14/workers/draft-yaml-import-materials/nullable.yaml;docs/pm/PM14/workers/draft-yaml-import-materials/edits.json |
| Worker task | docs/pm/PM16/workers/vless-encryption-generation.md;docs/pm/PM12/workers/cfxhttp-preset.md;docs/pm/PM14/workers/draft-json-import.md;docs/pm/PM14/workers/draft-yaml-import.md |

## C29-F05 — `InboundEditor()`

| Field | Current contract |
|---|---|
| Owner | PM16 / Web Application & Operations UI |
| Kind / points | ui / 2 |
| Responsibility | 负责C29-F04同份local typed inbounds的两P0普通交互：现基础tag-listen-port-default_outbound_id、原Basic VLESS decryption-flow及复用现C15-F05的显式X25519协议生成与transport/security组合，RAW十叶/有序Path和多值Headers、XHTTP27及唯一同级XMUX6、WS5/gRPC8、HY2 timeout-Masquerade八成员、TLS16和Certificates6、REALITY9及显式中心keypair/ShortID生成消费，现有Sockopt/FinalMask高级控件及本地Create/完整独立Copy保持；保存源CrossNodeInboundCopy仍原C08-F06完整事务/显式Binding合同。普通两P0专用local单删只减所选对象，展示已读真实关联并复用现Clients明确单ID处理，原Save/同DB-key新Controller-browser控件回读/完整Compile组成一个consumer结果，完整合同 docs/pm/PM16/workers/inbound-delete-form.md。原JSON/完整assign已可表达业务；不新增自动关联副作用、partial API、零Binding gate或managed来源猜测，不实现C12-F03/Relay生命周期。完整既有字段/presence/lossless/方向过滤/失效与原Save-Compile-显式Push边界取本行input-output-state和各原任务；不计完整协议转换/Profile/ACME文件分发或扩大原Core网络证明，永久owner/provider/edges不变。 |
| Input | #2201正常CF准备读取同Node saved hostname/明确Profile与当前完整local inbounds/outbounds；参数和API完整typed Add值见 docs/pm/PM12/workers/cfxhttp-preset.md。 C29-F04当前local typed Draft文本；普通两P0显式单删取当前local texts.inbounds、实际Node和原已读DraftView.node_clients；lossless普通对象数组/string id-tag-protocol，明确选择实际index且初选为空；仅VLESS/Hysteria2，所选id/tag非空唯一，别的无关重复不作全局gate，不增加Core/managed来源validator。关联按所选精确ID显示ClientID/Enabled含disabled，不读凭据；已读视图非原子实时冻结，无匹配不保证无引用。完整合同 docs/pm/PM16/workers/inbound-delete-form.md。 原基础编辑取inbounds/outbounds及用户明确选择的已有VLESS/Hysteria2入站；id/tag/protocol实际展示，id/protocol只读。四字段tag/listen/port/default_outbound_id；默认出站候选只来自同local outbounds真实ID/tag/protocol。完整合同见PM16 workers/inbound-basic-form.md。 XHTTP表单只取当前local inbounds文本及protocol=vless/transport.Kind=xhttp目标；transport.XHTTP完整27 Go-cased字段、同级xmux六字段；每字段Keep/Set/Unset，整数signed int32/int64或原range string，完整输入合同见PM16 xhttp-inbound-form；id/tag/protocol/Kind只读，不依赖outbound候选。 #1863只取当前local texts.inbounds及明确已有protocol=vless/transport.Kind=ws或grpc目标；transport.WS全部五字段、GRPC全部八字段，Keep/Set/Unset、string/bool/map/WS uint32/gRPC signed int32，身份/tag/protocol/Kind只读；完整合同见PM16 ws-grpc-inbound-form。 #1867仅当前local texts.inbounds与明确已有protocol=hysteria2/transport.Kind=hysteria；transport.Hysteria.UDPIdleTimeout为uint32，Masquerade.Type/Dir/URL/Content为string、RewriteHost/Insecure为boolean、Headers为map[string]string、StatusCode为int32；id/tag/protocol/Kind/实际Version只读，对象Keep/Use/Unset及成员Keep/Set/Unset，精确合同见PM16 hysteria-inbound-form。 #1880仅当前local texts.inbounds与明确已有VLESS/Hysteria2、security.Kind=tls目标；TLS16及Certificates六成员的真实Go名/JSON tag、逐行string[]、uint64与对象/字段动作取PM16 inbound-tls-form；id/tag/protocol/transport.Kind/security.Kind只读。 #1889只取当前local texts.inbounds及明确已有protocol=vless/security.Kind=reality/matching Reality对象；Target/ServerNames/PrivateKey/ShortIDs/Fingerprint/ServerName/PublicKey/ShortID/SpiderX完整九成员，Keep/Set/Unset、逐行string[]及身份/Kind只读详见PM16 inbound-reality-form。 #1892显式Generate经ApiClient.generateRealityKeyPair(signal?)调用无输入bodyless POST；现REALITY目标、local/pending与Node/API生命周期继续绑定。 #1896当前有效VLESS/REALITY表单经ApiClient.generateRealityShortID(signal?)消费无输入bodyless POST生成一个服务端值。 #1951 新入口仅取当前 local inbounds 普通对象数组，显式 VLESS/Hysteria2、非空原 tag、十进制整数 port1..65535；VLESS 明确 raw/xhttp/ws/grpc、none/tls/reality、非空原 decryption 与可选原 flow（空则省略），WS+REALITY不可 Add。最小 matching arm 与 HY2两版本2/Hysteria/TLS 固定结构见 docs/pm/PM16/workers/inbound-create-form.md；listen/default_outbound_id 由原 Basic 明确编辑，身份不进 Document。 #2174 在原Basic已明确打开的local VLESS普通protocol_config对象中显式Generate X25519 VLESS Encryption；同一ApiClient.generateRealityKeyPair(signal)调用原bodyless POST /api/v1/security/reality/keypair，无body/query/seed/options；HY2或坏缺对象无此动作，原基础仍可用。 #1953 原Basic同一已选local VLESS，仅普通protocol_config对象中decryption/flow两个原string成员Keep/Set/Unset，含空/空白/absent/null/unknown原值；原四基础字段一次Submit，协议组不写Kind；组合入口取#1955，非对象协议组不可编辑而原基础可用。完整合同 docs/pm/PM16/workers/inbound-vless-protocol-form.md。 #1955 原Basic当前local已有VLESS，普通transport/security对象及Kind为raw/xhttp/ws/grpc与none/tls/reality；两轴显式最终选择与原四基础字段/decryption-flow共同提交。坏组保原基础协议可用；完整输入/单arm/警告与不可兼容边界见 docs/pm/PM16/workers/inbound-combination-form.md。 #1959 当前同local inbounds普通对象数组，明确已有VLESS/Hysteria2源ID-tag-protocol与非空原新tag/十进制port1..65535；只现必要lossless读取，不修shape或扩大Core validator。完整合同 docs/pm/PM16/workers/inbound-copy-form.md。 #1962跨节点入口读取已保存源DraftView/真实目标Node及保存Draft/Bindings，不取local未保存输入。 #2093 已有VLESS RAW入站，十叶/对象presence/有序Path/多值Headers，实际transport.Kind=raw与matching Raw对象；身份/Kind/security只读，内部service_uuid/双来源/非string不转换。docs/pm/PM06/workers/raw-transport-fields.md |
| Output | #2201 Build只返回独立完整typed预览，明确Add只追加完整local列表；原changed-groups Save、身份Binding及Compile分别消费。 单删Review后独立最终确认仅减明确index，完整幸存配置/所有arms/Profile/opaque/unknown/presence/null/零值/精确numeric token/顺序和其余三组原文本保持，允许排版变化。只交原editGroup(inbounds)，不改Binding；原Clients明确取消该ID并完整保存剩余IDs/原Enabled，最后[]保关系，整Node unassign仍另一明确操作。原Save/同DB-key新Controller-browser实际候选和保留控件回读/完整十二字段Compile消费保存值，无自动Save-Compile-Push。 基础表单显式Submit to local Draft仅返回修改目标明确变更四字段的lossless inbounds文本给C29-F04原texts；取消/无变化保原文本，未保存且未应用。原Save/GET/Validate/Compile/显式Push全部由既有工作区消费。 XHTTP提交返回只改明确XHTTP/XMUX字段的lossless inbounds文本到同C29-F04 texts；其他对象/字段/presence/数值token/range text保持，无变化及取消保原文本，不HTTP/持久/编最终JSON。 #1863提交仅回写目标明确WS/GRPC字段差异到同texts.inbounds，保其他字段/对象/顺序/presence/numeric token及三组文本，取消/no-op保原文本。完整13字段经原Save/重开/Compile；原网页显式Push整体成功后两transport新官方Core连接可用、旧参数和错WS Host拒绝。 #1867仅目标明确timeout/Masquerade差异的lossless inbounds文本回同C29-F04 texts；取消/no-op保原文本，所有其他字段/对象/组/presence/数字token保持。原Save/同库重开/Compile与网页显式Push改变真实HTTP3响应，原合法身份隧道保持、错误身份拒绝。 #1880 TLS表单只返回目标明确差异的lossless inbounds文本到同C29-F04 texts，取消/no-op保原文本、其他字段/入站/三组/presence/数字token保持；原Save/Compile/显式Push持久与应用，各自独立。 #1889表单仅返回所选Reality明确字段差异的lossless inbounds文本，取消/no-op原样；保未编辑presence/数字token/对象顺序/其他入站与三组，持久与应用沿原Save/Compile/显式Push。 #1892生成成功仅将同FieldEdits的PrivateKey/PublicKey设为Set，其他编辑保持；原Submit才回local、Save才持久、Compile只读保存、显式Push才应用。 #1896成功仅将有效ShortIDs列表追加一个值并设为Set，客户端ShortID与其他编辑保持；原Submit才回local，Save才持久，Compile读取保存值。 #1951 Add 仅尾追加一个首空闲 node-scoped inbound-n 新对象，保旧对象/顺序/arms/unknown-null-presence/数字 token 和其他组；原表单补齐→原 Save→同DB-key新Controller/newbrowser实际控件回读→现Client独立显式已有GlobalClient Binding→原Compile真实UUID/HY2Auth/stat/maps/trace及明确ID默认路由。新对象未保存，初始无用户，不自动创建身份/Binding/引用或应用。 #2174 成功仅将当前protocolEdits.decryption设为Set、text为mlkem768x25519plus.native.600s.<private_key>；X25519认证/native/600s/省略自定义tuple沿官方默认padding，600s不是到期。其他编辑和值/presence/精确数值保持，重复显式生成替换该待提交项；不存public twin，最终saved/applied source才由原exporter派生公开值。 #1953 原Basic一次Submit只回目标基础与协议两成员明确lossless差异到原texts；Cancel/no-op原文本保持。原Save持久，同DB-key新Controller/newbrowser两实际控件回读，原Compile经真实Enabled Binding/GlobalClient输出settings.decryption与每个实际client.flow，空值原renderer省略，身份/maps保持。 #1955 原Submit仅目标基础/协议/最终改变组合的lossless明确差异；改变类别清已知typed arms并建所选唯一空matching arm，none无active arm，未改组/unknown/高级值保持。现表单补齐→原Save→同DB-key新Controller/newbrowser实际Kind/字段回读→原Compile输出选中组合及真实中心UUID-CoreEmail-stat/maps，无身份Binding写。 #1959 仅尾追加新首空闲node-scoped inbound-n完整独立副本，只改id/tag/port；其余配置-security-key/有序列表/引用/unknown-null-presence/数值token/所有原对象及其他组保持。现表单独立编辑→原Save→同DB-key新Controller/browser实际控件→现Clients显式已有GlobalClient Binding保源→原Compile真实身份/maps-trace/沿用默认路由；无自动身份/关联/流量复制。 显式单目标两P0Copy真实持久结果及目标重读/原Compile链接；完整合同 docs/pm/PM15/workers/cross-node-inbound-copy.md。 #2093仅目标明确RAW成员lossless差异回原texts与editGroup，旧空{}保持，不拼wire；按原Save/同DB-key新PID-profile全部实际控件回读/完整Compile。 |
| Caller / actor | C29-F04 component/user interaction |
| Calls | C29-F07;C15-F05;C15-F06;C08-F06;C21-F11 |
| State / side effect | #2201正常CF组件复用原formsEditKey/editGroup/pending及两生成guard，Build/Cancel无saved写、Add仅完整列表local；相关原Submit含no-op/四组文本/Node-API/Save-reload-restore使旧请求失效，Cancel可用，无隐式DNS-Issue-Task-Save-Compile-Push或F10自动绑定。 普通入站删除沿原formsEditKey/editGroup/pending，全部实际受影响Submit含no-op双向失效及两REALITY生成guard/Node-API-text-target-Save-reload-restore保持。打开/选择/Review/Cancel零local-HTTP写；确认只local，Save失败保local及原错误。原DraftSave仅目标document/version/updated_at且+1；现BindingSave独立只明确IDs及provider updated_at、原Enabled/CreatedAt与其他关系保持。Enabled悬空原preview_invalid失败无产物，disabled残留仍持久；同ID再用会继续匹配，配置删除不撤销身份/关系。原身份/非零A-B/账本水位history/Task-revision-applied/其他Node/schema保持，Compile纯读且未Save仍旧值，监听变化仍需显式Push实际成功。无零Binding gate/自动解绑级联/partial API/第二真值或失效机制，不按protocol-tag-无Client-UI/opaque猜Relay来源；C12-F03与Relay生命周期保持原planned边界。 仅局部UI编辑状态，不持有第二份业务真值；输入当前local inbounds/outbounds，原基础四字段和#1953协议组提交仅改目标明确成员差异，其他入站/字段/顺序/数值token/absent/null和其他组文本保持。未编辑optional null/absent不补空；明确清空按原provider写空字符串，无变化保原文本。原基础编辑只选已有两P0、id/protocol只读，不新增/删除/复制/重排；#1951独立新建入口仅按后述冻结结构尾追加。缺引用原值保持，候选不给假默认。取消不写local，相关JSON改变/目标切换/pending关闭旧表单。除#1892配对、#1896 ShortID及#2174 Basic复用配对显式HTTP外，没有Save、revision、Task、SSH、Push、F12或Apply直接调用；持久业务真值由C29-F04原Save/PATCH保存，显式Push后应用。其它完整协议转换/通用ProfileRefs等仍未交；#2201仅明确saved Profile文件路径的独立预设已接入；已有VLESS协议/组合编辑取#1953/#1955，现参数表单按后述已交合同，原JSON/rich/mock/history保留。 新XHTTP默认Keep保原absent/null/空/false/0及原非法/unknown组合；Set仅做当前输入必要shape/type/int32/int64表示，后端仍查业务组合；Unset仅删键。折叠/Mode/obfs不清值；独立XMUX子表单不建第二来源/seed/互斥自动修复。只改一个已有目标，无新增/删除/复制/重排；当前inbounds/目标/pending及原工作区Node/API更换使旧编辑失效。 #1863默认Keep不写，Set仅检本输入表示/type/range，Unset仅删明确字段；不seed/trim/清默认/复制业务validator。gRPC负timeout/window保存原值，仅原renderer输出归零。matching WS/GRPC arm非对象或坏JSON阻止编辑且保文本；相关inbounds/目标/Node/API/pending/Save/重读/恢复失效旧表单，提交沿editGroup清旧validation/preview/Diff。表单零HTTP，原Save500保local，Save仅Draft变更/Compile只读且零隐式SSH/Apply；原JSON/basic/XHTTP/XMUX/history/restore/Diff保持，客户端专属字段只声明入站存储/输出。 #1867已有Hysteria2/Hysteria表单仅写目标UDPIdleTimeout与完整Masquerade八成员的明确差异；实际Version只读含absent/null/非法token。对象默认Keep保absent/null/{}，明确Use仅复用或建空对象、Unset仅删键；成员Keep/Set/Unset保空/false/0/null、全部未编辑数字token与其他组。多行Content、Headers空map/空键值不trim；Type/折叠不seed/清非当前字段。Set仅做uint32/int32/bool/map/string表示检查，原provider校验业务；timeout0仅原输出60不回写。matching Hysteria/Masquerade坏形状保JSON并阻止表单。相关inbounds/任一原表单提交（含no-op）/Node/API/pending/Save/重读/恢复失效旧编辑，提交沿editGroup清旧预览/Diff；原Save失败保local、保存/Compile零隐式SSH/Apply，原认证/Binding/策略账本/历史和全部原表单保持。 #1880 TLS成员Keep/Set/Unset，ALPN/CurvePreferences逐行字符串保空/重复/顺序不split；Certificates默认Keep保absent/null/[]，Use仅复用或建空列表、Unset仅删键、Add空对象、Remove仅所选条目，稳定局部行key保编辑。证书ocspStapling用BigInt/LosslessNumber精确uint64范围；不trim/seed/自动修复。折叠/操作切换保编辑，取消/no-op不改文本；相关inbounds/原表单提交/Node/API/pending/Save/重读/恢复沿原失效机制，提交只editGroup清旧预览/Diff，表单零HTTP/第二配置源。六出站专属字段保存但入站不生效；AllowInsecure=true可Save、原Compile typed错误/零产物，显式false恢复且不输出旧wire。TLS证书成员存储沿原typed omitempty，local词法保真不冒称DB字节保真。 #1889九成员默认Keep完全不写，Set仅明确string/string[]，Unset仅删所选键；ServerNames/ShortIDs逐行保空/重复/顺序，零行Set=[]，不trim/split/seed。PrivateKey隐藏原摘要并密码输入，不扫描或公开日志；后五字段仅保存，原C15-F04 side-filter保持。matching security/Reality坏形状保原JSON；原local/任一表单提交含no-op/目标NodeAPI/pending/Save重读恢复使旧编辑失效，提交沿editGroup清旧预览Diff。REALITY表单除#1892配对及#1896 ShortID显式HTTP外无持久/应用调用或第二配置源，原Save失败保local，保存编译零隐式SSHApply；typed DB规范化/renderer omitempty与local词法保真区分。原JSON及全部现表单/history/restore/Diff和身份BindingA-B保持。 #1892生成等待禁重复/Submit，任一成员手改使请求失效；失败保全部编辑/local/目标，Cancel/关闭、目标或相关文本变化、任一表单Submit含no-op、Node/API/pending/Save重读恢复使旧请求失效，迟到结果不写新目标或清新状态。无自动Save/Push或扫描，完整行为见 docs/pm/PM06/workers/reality-keypair-form.md。 #1896 Keep使用原ShortIDs string[]（absent/null为空）、Set使用当前行、Unset为空，成功只追加一项；保空项/重复/顺序和原字符串，不trim/split/dedup。原非null非法列表仅禁新生成按钮，用户明确Set/Unset后可生成。复用原共享AbortController/失效guard，生成等待禁两生成按钮及Submit、Cancel/手改可用；任一成员手改或原目标/text/no-op Submit/Node/API/pending/Save重读恢复使请求失效，迟到成功/失败不改新状态，失败保全部编辑，无自动Save/Compile/Push。 #1951 新入口复用原 editGroup/formsEditKey 与全部二十入口 Submit 含no-op双向失效及两个旧生成guard，Node/API/pending/Save/重读/恢复边界保持；打开/Cancel不写local，Add/原表单仅local不HTTP/写库，不自动Save/Compile/Push。Draft Save与现Clients独立Binding Save分列，Compile只读保存配置/同次中心身份，ClientRefs不写typed Document；原身份/internalservice/A-B-history/其他组保持。local词法保真与typedDB规范化/renderer合法派生分开，完整合同取本题。 #2174 一次点击一次请求，generating禁生成及Basic Submit，Cancel/手改可用；任一Basic/协议/组合手改失效并abort且保本次手改。取消/目标/text/Node/API/pending/Save/重读/恢复/相关Submit含no-op使旧请求失效，忽略abort的迟到成功或错误不能写新状态。沿原REALITY guard内聚实现，Basic同client/open快照及原editGroup/formsEditKey保持，两REALITY guard仍被Basic Submit/no-op失效；未点击保持none/手填/KeepSetUnset。生成仅pending、Submit仅local、Save才持久、Compile只读、显式Push才运行，Save失败保local，无新provider/自动SavePush。完整合同 docs/pm/PM16/workers/vless-encryption-generation.md。 #1953 两成员默认Keep不写，Set原string含空空白、Unset仅删成员；普通对象局部编辑，非对象/absent不补shape且保原基础可用。与原四字段一次明确差异，其他键/对象/组/identity/Binding/数字token保持，取消/no-op原文；decryption敏感控件隐藏，flow用于实际绑定用户。原editGroup/formsEditKey/no-opSubmit/text-target-NodeAPI-pending-Save重读恢复/两生成guard复用，无新全局机制或并列selector；Submit仅local，Save失败保local，Compile只读保存值且不校验全部Core值，显式Push才应用。local词法/typed持久/renderer空值省略分列，完整合同 docs/pm/PM16/workers/inbound-vless-protocol-form.md。 #1955 原Basic两轴只写最终相对打开值实际改变类别，切出去再切回来组完全不动；transport仅Kind及Raw/XHTTP/WS/GRPC/Hysteria known arms，security仅Kind及TLS/Reality known arms，unknown/另一侧/协议/sockopt-final_mask-xmux-Profile/其他组/未改presence及token保持。原editGroup/formsEditKey/全部受影响Submit含no-op/两生成guard及text-target-NodeAPI-pending-Save重读恢复复用；打开选择Cancel零local写，Submit不HTTP，Save失败保local，Compile读保存值/保存前旧组合，显式Push才应用。id/protocol/身份Binding/internalservice/独立A-B历史保持，Save仅目标Document-version-time且+1；材料/限制见本题合同。 #1959 新Copy入口仅当前local尾追加，只改id/tag/port且完整源值lossless保持；源后续编辑与副本不联动、所有原引用保持，不自动改路由/复制Client-凭据-Binding-流量。原editGroup/formsEditKey/全部实际受影响Submit含no-op/两REALITYguard与text-NodeAPI-pending-Save重读恢复双向失效；打开选择Cancel零写，Submit仅local、原Save失败保local、Compile只读保存配置/同次中心身份。Document无ClientRefs，现Clients独立显式增加新ID保源，BindingSave与DraftSave分列；local词法/typedDB规范化/renderer派生分开，无第二源/HTTP/轮询/重试或业务删除。 #1962新增CrossNodeInboundCopyEditor由F05直接发REST，明确目标tag/port/outbound或空映射、新Binding Enabled，显示源全部成员和目标已有Enabled保留。保source local文本，失败保输入/code/request_id；目标/API/view/pending/取消隔离迟到回包。确认只显示非敏感环境值，secret隐藏，中心保存不等于Push。旧local Copy及原编辑/Save/Compile保持。 #2093复用唯一formsEditKey；两个新入口和全部旧入口Submit含no-op双向失效、两REALITY guard与原text/target/Node/API/pending/Save重读恢复；Save失败保local。unknown/精确token/其他arms组及身份Binding/独立A-B/历史保持，typedDB null规范化与local原文分开，无第二状态源/新API/schema/自动保存应用。 |
| Result / debug | 普通入站单删仅必要lossless表示/所选空或重复身份定位阻止，显示Node/ID/tag/protocol独立确认，不回显secret或自动修配置。提示已读关联非冻结、须现Clients明确处理与同ID残留风险；配置保存/Compile不确认运行监听。原Enabled悬空Compile真实code/request_id/无data，disabled引用不因成功消失；原Save失败保local，无新错误码/业务日志或managed来源猜测。 坏相关JSON/选择字段形状阻止打开/提交并保原文本；只验证编辑port整数1..65535；缺默认引用显示原值不自动选择，重复tag/port/缺Profile/dangling引用/raw冲突沿原后端真错误，不填默认/trim/自动修复。 TLS坏相关对象/Certificates形状保JSON并阻止表单，uint64仅输入表示范围校验；ECHServerKeys默认隐藏，目标文件路径不探测或签发。AllowInsecure=true沿原真实编译错误，不伪成功或自动代填安全设置。 REALITY只检查本次JSON/matching对象和string/string[]表示，原组合与Core业务合法性保持；PrivateKey不回显日志/公开证据，无target扫描/新错误码；密钥仅经#1892显式生成。 #1892沿Result安全显示code/request_id，不回显private key，网络/aborted/invalid response保编辑。 #1896 ShortID生成错误沿原Result安全code/request_id，保输入，不记录生成值或私钥。 #1951 坏JSON/row shape保原local并禁新增，显式字段只查冻结表示/组合；tag/decryption/flow不trim或补默认/凭据，重复tag-port由原Validate/Compile真实失败并由现Basic显式纠正。新增无假可运行/已应用状态，无新错误码或网络/身份生成。 #2174 生成失败保全部编辑，原Result安全code/request_id，缺provider503/生成失败500/网络或畸形响应沿原API；不重试或fallback none。decryption继续隐藏摘要/password，private/public不进新存储、URL或日志，无公私钥面板。 #1953 decryption原摘要隐藏/password输入，不进日志或公开证据；非对象protocol_config保JSON/原基础可用，不补shape。成员Keep保unknown/null/非string原值，Set原string/Unset仅该键；原builder真实错误保持，不造Web Core合法性或必然失败校验，Compile不证明Core支持。 #1955 实际组合改变后WS+REALITY禁Submit并显示具体原因/保两选择供显式纠正；未改组合不新校验修复。旧→新及清参数/待现表单补齐/未保存提示只含实际改变类别，不回显私钥证书；原Compile真实错误保持，不自动降级none或改另一侧。 #1959 坏JSON/array/row保原local禁复制，不fallback修配置/trim/自动tag-port/生成凭据；提示当前节点未保存副本沿用源连接安全参数、独立Save与Clients显式关联，不回显秘密。重复tag-port仅原Validate/Compile真失败经原Basic纠正，无新Web业务validator或错误码。 #2093坏相关shape保JSON并阻止编辑，原非法scalar可Keep或明确Set/Unset恢复；UI只检本Set必要表示，type业务错误由原Compile，原code/request_id/失败零产物。 |
| Minimal verification | #2201 Worker/PM不同封存input的正常production保存源/明确第二Profile、Build-Cancel无saved写、完整列表Add/Save、Clients独立Binding、原Basic-XHTTP-TLS、同DB-key新进程-browser、完整14字段Compile及固定Core配置接受已通过；完整材料与限制见 docs/pm/PM12/workers/cfxhttp-preset.md。 普通入站单删已由PM继任完整审spec/diff/provider/固定Reference/全部执行source-input-assertion，以原派前不同完整封存、新DB/原新key首次正常生产独立亲验通过，seal和完整预期零修订；实际原件及边界取 docs/pm/PM16/workers/inbound-delete-form.md#pm-独立验收与产品边界。最小证明取 docs/pm/PM16/workers/inbound-delete-form.md：两P0明确选择/独立确认/Cancel、完整lossless幸存值/精确数字/presence/顺序与另三组；原已读真实Client/Binding含disabled、原Clients显式取消目标保剩余IDs/Enabled与最后[]保行，Enabled悬空原失败/明确恢复、disabled残留保持；同DB-key新Controller PID/browser profile实际删除候选及保留代表控件回读、完整Document和十二字段config-json/真实身份maps/全部trace/保留路由，动态全schema/table-row-column-BLOB核pure-Compile启停零业务写、Draft三列+1与独立BindingSave获准差异/其他非零状态保持。新旧受影响Submit含no-op双向失效/两生成guard/原Save失败保local、TS/正常embedded build；HTTP模拟/准备-GET初始化/polling/local词法-typedDB-renderer边界分列，不扩旧迁移网络。 公共组件覆盖两P0/取消/no-op/四字段精确变更、原高级字段/顺序/opaque ID/大数词法/absent/null保持、当前local outbound/missing/清空、坏JSON形状/相关文本/pending/目标隔离；Xray真实consumer模拟HTTP证明原保存恢复Diff/失败保输入。PM独立正常Controller嵌入SPA/SQLite两P0原Save/重开/Compile、SQL500保全，原显式Push真实VLESS监听及默认routeA→B；仅所述子集，不计完整协议表单。 #1861公共组件完整27+6字段表达/presence/大数/range文本/no-op/取消/非法shape/模式不清值、同local→原Save真实REST client失败保输入及原基础/历史/恢复/Diff/目标pending隔离；PM独立正常嵌入SPA/14migrations/SQLite的新表单→原Save/真实SQL500→同库进程页面重开/Compile→原网页显式Push/官方Core新连接成功、旧参数及错session拒绝，padding/NoSSE生效；预备身份BindingA-B与隔离system-manager边界见PM16 xhttp-inbound-form。 #1863公共组件WS5/gRPC8/map/bool/uint32/int32、presence/全部numeric token/取消/no-op/坏arm与目标pending隔离及原consumer回归；PM独立fixed产品正常嵌入SPA/14migrations/SQLite新实际表单→原Save/真实SQL500保local→同库进程新页面重开/Compile→原网页显式Push/真实SSH-SFTP/CLI-UDS/Agent/官方Core两transport新可用旧拒绝及错WS Host负控，完整13字段存储输出、零隐式SSH/Apply与全表保全；预备身份BindingA-B/system-manager隔离及边界见PM16 ws-grpc-inbound-form。 #1867公共组件完整timeout+八字段、多行/map/uint32/int32、对象absent/null/{}与成员presence、原数字token/其他对象/组、取消/no-op/Type折叠不清值、真实Version只读及原consumer/目标pending隔离通过；PM独立fixed正常Controller嵌入SPA/14migrations/SQLite由新表单输入全部字段→原Save/真实SQL500保local与全表→同库进程新页面重开/Compile→一条原网页显式Push/真实SSH-SFTP/CLI-UDS/Agent/官方Core，使HTTP3从404变201及新header/多行body，合法原身份新隧道可用、错误身份无隧道。Save/Compile仅Draft变更/零隐式SSH-Apply，身份BindingA-B账本旧Bundle保持；预备Node/TLS/身份与精确探针规则/system-manager隔离见PM16 hysteria-inbound-form，不重跑1865 mode矩阵。 #1880完整TLS16/证书6、逐行数组与uint64/presence/词法/取消/no-op/坏shape/原consumer失效隔离的公共组件及typecheck；真实嵌入production SPA/SQLite两P0表单Save、文件锁实际500保local/全表/schema/Node、同库进程新页面重开/Compile、AllowInsecure=true真实错误/显式false恢复与一条原网页Push/官方Core证书A-B和TLS1.2-1.3/合法原身份与错身份、版本负控，验证owner/实际结果取PM16 inbound-tls-form。 #1889九字段公共组件/取消no-op/逐行空重复顺序/隐藏私钥/词法presence及原consumer-pending隔离、typecheck/正常production build通过；PM独立新正常嵌入SPA/14migrations/SQLite全九值表单Save/真实WAL锁500保local全表schemaNode/解除恢复/同库进程新页面重开Compile通过，前四输出后五过滤。一条原网页显式Push经真实SSH-SFTP/CLI-UDS/Agent/官方Core，新ShortID B+原身份独立连接取得marker、旧A和错UUID拒绝；保存编译零隐式SSHApply，身份BindingA-B账本历史旧Bundle保持。实际结果与prepared target/key/Node/身份及system-manager隔离见PM16 inbound-reality-form。 #1892仅新增API/两字段/失败取消和迟到隔离、正常production嵌入SPA/SQLite重开与原显式Push/官方Core新配对可用及不匹配公钥拒绝；旧SQL500/九字段/身份/TLS矩阵按原范围复用，见 docs/pm/PM06/workers/reality-keypair-form.md。 PM06已独立在ef435760亲跑新增正常embedded SPA/14migrations/SQLite真实生成两key编辑→原Save/同DB新进程新页面重开/Compile→原网页一条显式Push/官方Core对应API公钥新连接marker和不匹配公钥拒绝；生成/local/Save/Compile零隐式应用，新失败/取消/手改/NodeAPI/pending/text迟到隔离通过。精确证据和披露边界见 docs/pm/PM06/workers/reality-keypair-form.md#pm-独立验收与交付。 #1896 PM独立fixed产品正常embedded SPA/14migrations/新SQLite真实生成与取消→原Submit/Save→同DB新进程新页面重开/Compile通过；生成/取消/Submit零写、Save仅Draft、Compile纯读，列表/客户端其他编辑及身份Binding/A-B/history/Task/applied保持。新增Result/失败/取消/迟到隔离定向检查通过，provider/renderer/Push未改而复用#1889应用证明。精确新证明与polling预备无效SSH key/零Node连接限制见 docs/pm/PM06/workers/reality-shortid-form.md#pm-独立验收与交付。 #1951 PM独立完整diff/真实provider/六source输入断言审查及本人normalproduction嵌入SPA/14migrations/新SQLite/持久key亲跑通过：五UI新目标/现表单输入→4原Draft Save→同DB-key两个Controller/newbrowser十二实际控件记录→现Client两独立Binding→原Compile真实身份/maps/全部trace/显式路由及duplicate纠正。34browser pure+2shutdown全schema14表零写，4Save仅目标Document-version-time且+1，2Binding仅原关系获准字段；原身份/出站internalservice/独立非零A-B历史/其他NodeDraftTaskrevisionapplied保持。typecheck/normalbuild/两受影响公共组件通过，二十入口失效/两guard/Save失败为HTTP模拟；source/准备/local-typed-renderer限制取 docs/pm/PM16/workers/inbound-create-form.md#pm-独立验收与交付。 #2174 PM获准Cedarwave marker-allow-v2独立完整亲验与两定向组件/独立build已通过，原两curl28/旧curl52保全且不追认动态根因；最小证明为真实Generate-Cancel再X/pending Set/原Submit-Save、同DB-key新PID-profile密码控件回读和完整14字段Compile、网页202 Push及原Clients applied native Blob/独立oracle/固定Core literal marker、独立wrong-public负控与原Blob恢复、Y只Save的savedY/appliedX分离；全库限定差量与normal poll分列。两定向Basic/Page组件覆盖失败保编辑、取消/手改/目标API/迟到隔离及原两REALITY guard，typecheck/正常production build；实际验收和本地proot/service桥接限制只取 docs/pm/PM16/workers/vless-encryption-generation.md，旧证明不冒新生成主链。 #1953 受影响公共Basic/XrayPage组件验证两字段与四基础共同Submit、Keep-Set-Unset/secret/presence-token/Cancel-noop/非对象保基础/HY2/真实受影响原失效/两生成guard/Save失败保local，typecheck/normalproduction build；PM独立完整diff/provider/source实际输入断言与normalembedded SPA/现migrations/新SQLite-key两实际控件Save→同DB-key新Controller/newbrowser actual controls→原Compile两绑定Client.flow/真实UUID-CoreEmail-stat/maps/Bindings保持，flow显式省略及一条null原失败同表单恢复。全schema-all-table pure零写/每Save仅目标Document-version-time且+1、独立非零A-B历史/其他行保持；HTTP模拟/prepared-polling/local-typed-renderer限制分列，精确结果取 docs/pm/PM16/workers/inbound-vless-protocol-form.md。 #1955 PM本人完整diff/provider/source/actual input/独立literal审查与公共Basic/XrayPage本题/typecheck/normalproduction通过；四transport三security单arm/单侧保真/最终原值noop/WS+REALITY/坏组-HY2/secret/19旧入口双向失效/两生成guard及Save失败HTTP模拟。正常嵌入SPA/14migrations/新SQLite同DB-key三Controller/browser，WS+TLS→gRPC+TLS→gRPC+REALITY，两次实际Kind/匹配字段回读、12原Compile真实UUID/CoreEmail/stat/Bindings、28pure全表零写与三Save仅目标Document/version/time+1；非零A-Bhistory/internalservice保持。准备隔离/local词法-typedDB-renderer/无网络Push限制与实际终态取 docs/pm/PM16/workers/inbound-combination-form.md。 #1959 公共两P0完整lossless复制/首空闲ID/明确tag-port/Cancel/非P0排除/源副本独立编辑与Page实际受影响全部Submit含no-op失效/两guard/Save失败保local，typecheck/normalproduction build；PM独立diff/provider/所有executed source输入断言及本人normalembedded SPA/现migrations/新SQLite-key两UI复制/原代表编辑/Save→同DB-key新Controller-browser实际控件→现Client显式Binding保源→原Compile完整配置/真实UUID-HY2Auth-CoreEmail-stat/maps-trace-default-route。未Save仍Compile旧、一次duplicate原失败显式纠正，全表pure零写/每DraftSave仅目标三列+1/BindingSave分列，prepared-polling/HTTP模拟/local-typed-renderer分开；材料与实际结果取 docs/pm/PM16/workers/inbound-copy-form.md。 #1962两P0正常embedded SPA/同DB-key新Controller-browser控件Binding重读/原Compile完整literal JSON/maps-trace/目标路由、409及真实后段SQL回滚见 docs/pm/PM15/workers/cross-node-inbound-copy.md。 #2093要求两实际表单全部十叶、多键多值headers/path顺序，Cancel/Keep/no-op/Set、原Submit/Save/新PID-profile全部实际控件回读/完整12字段Compile、原type失败/同表单明确恢复、全schema/table/BLOB保全；PM预封不同input/wire/full oracle与新DB-key亲验，定向旧入口/两guard/Save失败/TS/normalbuild及pinned Core配置消费，结果取docs/pm/PM06/workers/raw-transport-fields.md #2093 PM不同预封input/full12字段literal、新DB-key正常生产20叶/6对象Save-新PID/profile-全Compile及真实type失败恢复、固定Core配置检查已独立通过；详见docs/pm/PM06/workers/raw-transport-fields.md#实际实现材料与-pm-独立验收。 |
| Paths | web/src/features/xray/InboundBasicEditor.tsx;web/src/features/xray/inboundBasicFields.ts;web/src/features/xray/InboundXHTTPEditor.tsx;web/src/features/xray/xhttpFields.ts;web/src/styles.css;web/tests/InboundXHTTPEditor.component.test.mjs;web/src/features/xray/InboundTransportEditor.tsx;web/src/features/xray/inboundTransportFields.ts;web/src/features/xray/InboundXMUXFields.tsx;web/tests/InboundTransportEditor.component.test.mjs;web/src/features/xray/InboundHysteriaEditor.tsx;web/src/features/xray/hysteriaFields.ts;web/tests/InboundHysteriaEditor.component.test.mjs;web/src/features/xray/InboundTLSEditor.tsx;web/src/features/xray/tlsFields.ts;web/tests/InboundTLSEditor.component.test.mjs;web/src/features/xray/InboundRealityEditor.tsx;web/src/features/xray/realityFields.ts;web/tests/InboundRealityEditor.component.test.mjs;web/src/api/ApiClient.ts;web/src/api/restApiClient.ts;web/src/api/unavailableApiClient.ts;web/src/features/xray/InboundCreateEditor.tsx;web/src/features/xray/inboundCreateFields.ts;web/tests/InboundCreateEditor.component.test.mjs;web/src/features/xray/InboundCopyEditor.tsx;web/src/features/xray/inboundCopyFields.ts;web/tests/InboundCopyEditor.component.test.mjs;web/src/features/xray/CrossNodeInboundCopyEditor.tsx;web/tests/CrossNodeInboundCopyEditor.component.test.mjs ;web/src/features/xray/rawTransportFields.ts ;web/src/features/xray/RawTransportFields.tsx ;web/src/features/xray/InboundRawEditor.tsx;web/src/features/xray/InboundDeleteEditor.tsx;web/src/features/xray/inboundDeleteFields.ts;web/tests/InboundDeleteEditor.component.test.mjs;docs/pm/PM16/workers/inbound-delete-form.md;web/tests/InboundBasicEditor.component.test.mjs;web/tests/XrayPage.component.test.mjs;tools/static-links-proof/run.mjs;tools/static-links-proof/prepare.go;tools/static-links-proof/vless_generation_oracle.go;docs/pm/PM16/workers/vless-encryption-generation.md;web/src/features/xray/CFXHTTPPresetEditor.tsx;web/src/features/xray/cfxhttpPresetFields.ts |
| Worker task | docs/pm/PM16/workers/vless-encryption-generation.md;docs/pm/PM12/workers/cfxhttp-preset.md |

## C29-F06 — `OutboundEditor()`

| Field | Current contract |
|---|---|
| Owner | PM16 / Web Application & Operations UI |
| Kind / points | ui / 2 |
| Responsibility | #2147 REST语义调用C13-F13；Prepare与local Add分开，原表单/Save/Compiler/Push复用；不直接Go调用或造第二配置源； #2117 C29-F04/F06原CrossNodeOutboundCopyEditor与copyOutbound接普通四matching saved-source完整Copy/三独立目标引用；原sameTx target保存、source local/失败输入/原六与模板gate保持，不新增Page/REST runtime/状态源；当前实现/验收取 docs/pm/PM15/workers/cross-node-vless-outbound-copy.md。 #2115唯一integrating PM16-2115直属SUPERVISOR，独占唯一detached默认Sol/high Worker；PM先发布完整合同及本人不同input/八Document/两full12新DB-key独立seal，Worker另封存不同输入且不读借PM oracle。Worker原Delete必要产品/两定向测试与六可参数化正常production材料；PM独立完整spec-diff-provider/每source-input-assertion审查亲跑、返修、同PR必要current/catalog八字段、exact-head review-merge/原Issue领域、Worker验收自然终态archive/hash保全树回收，全目标交清才delivered。永久owner/calls/edges不变，C13-F03 Go Delete未接，无辅助agent/业务代码fallback删除或Core网络Push授权；合同 docs/pm/PM16/workers/outbound-vless-delete-form.md。 #2109仅C29-F04/F06原Add普通VLESS创建consumer及现表单/原保存重开/完整Compile/显式ID路由一个结果，PM16-2109独占唯一正式Worker/返修/独立亲验/review-merge及current/catalog/子链资源；精确合同见 docs/pm/PM16/workers/outbound-vless-create-form.md。#2109最小分离Add与Copy/Delete共享目录，原时点后二者均六集合/allVLESS排除；当前普通同节点Copy取#2111，普通同节点Delete取#2115，原六/确认/引用保护保持；普通远端id与内部service_uuid/入口GlobalClient分开。provider/永久owner/calls/edges不改，本创建无Relay/Copy/Template/WARP/Profile/凭据生成或第二truth；普通同节点Copy另由#2111承接。 #2095 完整下载子表单沿唯一typed/保存/生成链，复用C29-F07原advanced值/控件及TLS-REALITY定义；原普通/internal gate、全部表单shared key/两REALITY guard/身份Binding/独立A-B历史保持；无第二outbound/identity/state/API/schema/default/自动应用，完整合同 docs/pm/PM06/workers/xhttp-download-settings.md。 普通VLESS#2091在C29-F06复用现provider/helper和C29-F07 XMUX子表单补完整27+6实际编辑consumer；原普通来源/内部gate/全部原表单shared key/两REALITY guard与身份Binding/独立A-B历史保持。客户端请求/会话/分块/节流/连接池及服务端仅保存输出方向明确，不复用错误入站提示。不增backend/API/schema/身份/业务validator/默认/联清互斥/第二生成失效源；DownloadSettings取#2095、普通组合取#2099；普通同节点Copy已由#2111独立亲验；普通跨节点Copy取#2117；内部Relay-Copy后继。完整合同 docs/pm/PM16/workers/outbound-vless-xhttp-form.md。 普通VLESS#2089补XHTTP/gRPC客户端REALITY五字段同一consumer；保持原RAW入口/内部gate/身份/WS+REALITY拒绝、普通六连接与其他transport/TLS/高级值，沿原shared key及两REALITY guard，无新backend/API/schema/身份/失效/生成或状态源。完整合同 docs/pm/PM16/workers/outbound-vless-reality-form.md。 普通VLESS#2087沿#2081/#2083/#2085同一保存生成链补客户端TLS十三字段consumer；实际普通来源/Kind只读，Keep-Set-Unset/逐行列表/原shared key及两REALITY guard、内部九字段/gates/全部原表单/独立身份Binding-A-B历史保持。无新backend/API/schema/validator/第二状态源/生成或失效框架；DownloadSettings取#2095、普通组合取#2099；普通同节点Copy已由#2111独立亲验；普通跨节点Copy取#2117；内部Relay Copy仍原owner。完整合同 docs/pm/PM16/workers/outbound-vless-tls-form.md。 普通VLESS#2083六字段与#2085 WS5/gRPC8为C29-F04/F06沿已交#2081同一typed保存生成链的局部Web consumer；原内部service_uuid/九字段/RAW+REALITY及全部builder gate、六连接/security/未改arm、入口Client/Binding、独立A-B及历史保持。无新backend/API/schema/validator/生成或失效框架/永久owner/调用边；其他REALITY编辑沿current；DownloadSettings取#2095，普通同节点VLESS Copy已由#2111独立亲验；普通跨节点Copy取#2117；内部Relay Copy仍后继。完整合同 docs/pm/PM16/workers/outbound-vless-ws-grpc-form.md；旧六字段证明 docs/pm/PM16/workers/outbound-vless-upstream-form.md。 Freedom/中转/WARP 等为完整目标。#1903仅交当前local已有SOCKS5/HTTP单上游五字段表单，经C29-F04直接组织；完整Relay/WARP/Profile/VLESS删除及其余出站能力仍后继。 #1905已接已有Freedom四常用字段/完整fragment-noises typed成员与Blackhole显式none/http同源表单，原local/Save/同库新进程新浏览器22实际控件回读/Compile由PM独立正常生产亲验通过；完整合同 docs/pm/PM16/workers/outbound-direct-form.md#pm-独立验收与交付。 #2101 PM16-2101集成原Direct新增Freedom final_rules全typed局部consumer，独占唯一正式Worker指导返修/独立亲验/review-merge及必要current-source-mirror同PR/子链资源收口。永久owner/calls/edges/provider不变，原Blackhole/其他Freedom/身份/原shared key-两guard保持；Profile/Relay-Copy/其他owner不扩大。无API-Go-schema-dependency-业务validator-第二来源，完整合同 docs/pm/PM16/workers/outbound-freedom-final-rules-form.md。 #1911已接已有WireGuard五组已消费字段表单子集，复用同local/原保存编译；PM独立正常production保存/同库新进程新浏览器全部控件回读/Compile及原失败纠正通过，完整OutboundEditor/WARP向导/其他字段/其余完整创建/复制/VLESS删除/网络效果仍后继。 #1920由integrating PM06管理已有Hysteria2四字段与typed上游Auth这一个结果，永久PM16 owner不变；产品/最小运行证明已获PM独立亲验，真实结果取 docs/pm/PM06/workers/outbound-hysteria-auth.md。完整OutboundEditor/其他协议advanced/Relay/WARP/Profile/其余完整创建/复制/VLESS删除及Node部署仍后继，不把四字段子集称完整功能。 #1922已接已有Hysteria2客户端TLS十三成员同源consumer与最小pin证明；原provider/永久owner不变，PM独立正常production保存/同库新进程新浏览器十三控件回读/Compile与完整未改写官方Core正确pin marker/仅表单错pin新连接证书拒绝通过。完整OutboundEditor/其他协议advanced/Relay/WARP/Profile/其余完整创建/复制/VLESS删除/Node部署仍后继；精确范围与独立验收 docs/pm/PM16/workers/outbound-hysteria-tls-form.md#pm-独立验收与交付。 #1924已接已有HY2 nested FinalMask直接Web consumer：同local完整TCP/UDP有序type+opaque JSON与QUIC14/typed hop→原Save→同DB-key新Controller新浏览器全实际控件回读→Compile；完整合同/材料与PM亲验取 docs/pm/PM16/workers/outbound-hysteria-finalmask-form.md。PM已独立正常production全控件保存/同DB-key新进程新profile回读/Compile及原congestion失败纠正通过，不计mask/拥塞/跳端口网络效果。 #1926 / #2103 / #2105 同一原Sockopt完整20/HE4/custom6/XFF selector/dialog/Submit接已有VLESS/Hysteria2/Freedom/SOCKS/HTTP/WireGuard；原Save/同DB-key新Controller-profile全实际控件回读/完整12字段Compile一个结果。三新拨号协议C13-F08-F09-F10→C17-F03接唯一现RenderSockopt且stream仅sockopt，旧保存/zero/原helper错误均消费。复用纯值controls/永久Web-provider ownership，Blackhole不拨号不扩；当前完整合同/材料/独立证明取 docs/pm/PM06/workers/dialing-sockopt.md，旧#1926/#2103证明保原任务。 #1930已接已有七P0同级Mux四字段同源consumer与原Save/同DB-key新Controller新browser实际控件回读/原Compile一个结果；PM独立正常production亲验通过，provider/永久owner复用，只证明UI/持久/编译消费，不声称协议flow运行兼容/网络效果，完整合同/材料/PM亲验取 docs/pm/PM16/workers/outbound-mux-form.md#pm-独立验收与交付。 #1936已接已有VLESS RAW+REALITY九连接参数同源UI/保存重开编译consumer，PM独立normalproduction亲验通过；现typed provider及永久owner不变，完整Relay创建/内部凭据生命周期/普通六字段以外VLESStransport编辑/WARP-Profile/其余完整创建/复制/VLESS删除/网络Push仍后继，精确合同 docs/pm/PM16/workers/outbound-vless-connection-form.md。 #2107普通VLESS四matching transport/security复用原FinalMask同一selector/dialog/Submit和成熟typed provider；完整TCP4/UDP8 opaque settings/QUIC14/typed Hop经原Save/同库新PID-profile实际回读/完整12字段Compile。旧#1940内部RAW+REALITY/HY2、独立download/原身份-key两guard保持；完整合同和本次独立结果仅取docs/pm/PM16/workers/outbound-vless-upstream-finalmask-form.md。 #1942新增已有七P0共同基础字段同源consumer，原稳定ID默认路由取新tag；不改协议/internal service_uuid/永久owner或Go直接边。 #1946已交六非Relay本地创建接现表单补齐/原保存重开编译与显式新ID默认路由的一个结果；只C29-F04/F06 consumer，不称C13-F01或完整Relay/WARP/Profile/VLESS删除与其余复制，provider/永久owner不变。 #2099 在原Basic补普通VLESS组合consumer，沿现provider/Reference与原Save/FrozenCompile/renderer、唯一editGroup/formsEditKey及两guard；PM16-2099管理唯一正式Worker、审完整spec/diff/随交source并以派前不同input/literal亲跑，必要current/catalog随产品同PR、独立review/merge及子链资源交清。内部service_uuid/双来源/身份/已验#2081–#2097和未改门槛保持；无backend/API/schema/默认/安全降级/业务validator/第二状态或失效源，完整内部Relay/跨节点Copy/Profile及其他owner不扩。 #1957 / #2111 原同节点Copy六非Relay源及新增普通四matching VLESS共用C29-F04/F06、原lossless/editGroup/formsEditKey/现表单与typed Save/Frozen/BuildNodeIR-C13-F06-C17-F03链；远端账号只复用完整原配置，与内部service_uuid/GlobalClient分开，明确副本ID才由C17-F04路由。PM16-2111独占唯一正式Sol/high Worker/完整caller source/不同独立封存与亲验/同产品PR current-catalog八字段/review-merge/Worker验收归档及资源；准确合同 docs/pm/PM16/workers/outbound-vless-copy-form.md。旧六#1957及#2111时点Delete六集合/allVLESS排除证明保持，当前普通同节点Delete取#2115；Page/Go/reader/Create/参数控件只读，无新Function/calls/edges/永久owner，普通跨节点Copy取#2117；内部Relay Copy/Profile/Core网络保持后继。 #1999原证明时点同Node六普通协议显式本地删除consumer已接通并由PM独立正常生产亲验，单对象选择/最终确认/typed存活引用阻止并定位→原Save/同DB-key新Controller-browser/原Compile；完整合同 docs/pm/PM16/workers/outbound-delete-form.md。仅C29-F04/F06原local链，不宣称C13-F03 DeleteOutbound Go service已接，无新API/调用边/永久owner变更。 #2093 已有普通VLESS RAW出站复用readVLESSUpstreamObjects沿唯一provider/保存生成链；十叶Keep/Set/Unset、对象Keep/Use/Unset、Headers每键有序string[]与Path逐行编辑，不trim/default/按type联清/复制业务validator。listener PROXY、client request/server path与response方向准确，保存/生成不冒网络效果。 #2113唯一integrating PM16-2113管理唯一正式Worker，单写完整冻结与必要current/catalog八字段、独立预封/亲验、返修/exact-head review-merge及Worker验收归档/必要原件保全/树回收。#2113时点仅原六Delete下载引用保护consumer/allVLESS排除，当前普通同节点Delete取#2115；普通四和原六Copy保持，无新provider/Function/calls/edges/永久owner，完整合同 docs/pm/PM16/workers/outbound-download-delete-guard.md。 |
| Input | #2147 两附属REST生成/导入结果{account,wireguard}与原local outbounds；原WG两scalar Keep/Set/Unset； #2115 原Delete当前同Node local lossless in/out arrays/string外层ID-tag-protocol，原六保持，新增普通VLESS直接复用readVLESSUpstreamObjects成功边界：plain vless、service_uuid absent/null/空string、raw/Raw-xhttp/XHTTP-ws/WS-grpc/GRPC matching plain对象、security none或对应TLS/Reality plain对象。内部非空/双源/任何非string及坏matching排除；upstream id缺/null/空仍可删，不加认证/Compile/业务validator。初始空明确选择实际index；所选空/重复ID-tag与全部存活typed exact ID/tag含一层download dialer/current full路径保持，不trim/递归/级联。完整合同 docs/pm/PM16/workers/outbound-vless-delete-form.md。 #2109原Add同当前texts.outbounds普通对象数组，新增普通VLESS显式protocol/tag/transport raw-xhttp-ws-grpc/security none-tls-reality，三选择初始空；tag非空原string不trim/命名/去重，WS+REALITY要求显式纠正不联改。全local IDs首空闲outbound-n；仅matching空transport/security arm，none无active安全arm，无连接认证/高级/默认路由预填。现普通六字段/Basic/matching参数/advanced可选择并明确补齐，service_uuid内部来源保持；完整输入/来源/Caller材料接口见 docs/pm/PM16/workers/outbound-vless-create-form.md。 #2095 当前texts.outbounds由原普通source reader选已有ordinary VLESS/XHTTP；父identity/Kind只读，一层download_settings presence/显式endpoint/XHTTP27/自己明确none-TLS-REALITY与原客户端字段/optional Sockopt-FinalMask-XMUX，Go键与精确表示取 docs/pm/PM06/workers/xhttp-download-settings.md。 普通VLESS#2091仅当前texts.outbounds明确已有普通VLESS、transport.Kind=xhttp/matching XHTTP对象及原matching security；沿原普通source reader，service_uuid absent/null/空为空来源，内部/双来源/非string不转换，id缺/null/空仍可原六字段恢复。仅vless.transport.XHTTP原27成员与唯一同级outbounds[].xmux六成员；真实身份/Kind只读。精确原Go名、string/bool/Headers、六int32 integer-or-range-string、signed int32/int64及必要输入表示见 docs/pm/PM16/workers/outbound-vless-xhttp-form.md。 普通VLESS#2089仅当前texts.outbounds明确已有普通VLESS、transport.Kind=xhttp/grpc且matching XHTTP/GRPC普通对象、security.Kind=reality/Reality普通对象；沿#2083来源reader，service_uuid absent-null-空为空来源，内部/双来源/非string不转换，id缺-null-空仍可原六字段恢复。仅Reality五原string Fingerprint/ServerName/PublicKey/ShortID/SpiderX，实际身份/Kind只读，不seed/补shape/默认或Core值校验。 普通VLESS#2087只读当前texts.outbounds明确已有普通VLESS/RAW-XHTTP-WS-gRPC matching对象、security.Kind=tls/TLS普通对象；service_uuid absent-null-空沿原空来源，内部/双来源/非string不转换，id缺-null-空仍可原六字段恢复。仅TLS十三键ServerName/ALPN/Fingerprint/PinnedPeerCertSHA256/VerifyPeerCertByName/DisableSystemRoot/AllowInsecure/MinVersion/MaxVersion/CipherSuites/EnableSessionResumption/CurvePreferences/ECHConfigList；ALPN及curves逐行string[]、三bool其余string，不seed/修shape/默认。 普通VLESS#2083六连接字段保持；#2085只取当前texts.outbounds中明确已有普通VLESS、transport.Kind=ws/grpc且matching WS/GRPC普通对象。WS Host/Path原string、Headers map[string]string、AcceptProxyProtocol bool、HeartbeatPeriod uint32；GRPC ServiceName/Authority/UserAgent原string、MultiMode/PermitWithoutStream bool、IdleTimeout/HealthCheckTimeout/InitialWindowsSize signed int32。service_uuid absent/null/空为空来源，非空内部/双来源或非string不转换；id absent/null/空仍能开表单并经原六字段恢复。实际identity/transport/security Kind只读，未改stream/arm/presence/unknown/精确number token保留。 C29-F04当前local texts.outbounds与明确已有protocol=socks/http目标；所选socks/http普通对象的address/port/username/password/user_level五snake_case成员，Keep/Set/Unset；port精确JSON整数1..65535，user_level精确uint32，string原样且password隐藏；id/tag/protocol/send_through/dependency_outbound_id只读。完整合同 docs/pm/PM16/workers/outbound-proxy-form.md。 #1905同一local明确已有freedom/blackhole普通对象；Freedom domain_strategy/redirect string、user_level/proxy_protocol uint32，fragment packets string和length/interval/max_split各可选{from:int32,to:int32}，有序noises各type/packet/apply_to string及可选delay int32 endpoint对象；Blackhole response可选对象，type Set显式none/http、Keep保原值、Unset仅删键。全部nested presence语义/数值表示/只读身份取outbound-direct-form合同。 #2101 在原Direct同一selector/dialog/Submit明确已有Freedom普通对象；final_rules有序普通对象列表Keep/Use/Unset/Add空对象/Remove指定行，每条action原string Keep/Set/Unset、network/ip各有序string列表Keep/Use/Unset/Add空string/Remove、port有序{from:uint32,to:uint32}列表及block_delay可选{from:int32,to:int32}对象/端点Keep/Set/Unset。uint32 0..4294967295/int32 -2147483648..2147483647只检明确Set十进制JSON表示；无默认action/trim/split/过滤/按action联清delay/Core业务validator。原identity五字段只读、Blackhole/其他Freedom成员保持，完整presence/shape/父动作合同 docs/pm/PM16/workers/outbound-freedom-final-rules-form.md。 #1911只取当前local已有protocol=wireguard普通对象；private_key string、addresses有序string[]、peers有序对象(endpoint/public_key string、可选pre_shared_key string)、reserved原Go []byte的Base64 string/null、mtu signed int32；identity五字段只读，完整交互见 docs/pm/PM16/workers/outbound-wireguard-form.md。 #1920同当前local已有protocol=hysteria2、hysteria2普通对象/transport.Kind=hysteria及Hysteria普通对象；address string、port精确整数1..65535、Auth隐藏string、UDPIdleTimeout精确uint32四成员Keep/Set/Unset，原identity五字段/两个实际Version/security.Kind只读；完整合同 docs/pm/PM06/workers/outbound-hysteria-auth.md。 #1922仅当前local已有protocol=hysteria2、hysteria2/security/TLS普通对象且security.Kind=tls；十三原键ServerName/ALPN/MinVersion/MaxVersion/CipherSuites/AllowInsecure/Fingerprint/DisableSystemRoot/EnableSessionResumption/CurvePreferences/PinnedPeerCertSHA256/VerifyPeerCertByName/ECHConfigList，ALPN/CurvePreferences为逐行string[]、三bool其余string。身份五字段/相关Kind/两个Version只读显示实际值，不seed或修shape；完整普通布局/精确合同 docs/pm/PM16/workers/outbound-hysteria-tls-form.md。 #1924只取当前local texts.outbounds明确已有protocol=hysteria2/hysteria2普通对象及nested final_mask；TCP/UDP有序type string+任意opaque settings JSON、完整QUIC14/ports.range uint32与interval int32、四uint64 window/三int64 time-stream，identity五字段/version/transport/security只读；精确完整行为见 docs/pm/PM16/workers/outbound-hysteria-finalmask-form.md。 #1926 / #2103 / #2105 原texts.outbounds同级Sockopt consumer选当前已有VLESS/Hysteria2/Freedom/SOCKS/HTTP/WireGuard，完整20原tags、HE bool/uint64/uint32、custom每项system/network/level/opt/value/type六string与有序XFF。identity五字段只读，VLESS/HY2只读实际matching Kind，其他四拨号协议无伪造transport/security Kind；入站仍VLESS/HY2、Blackhole不拨号不扩。完整类型/presence/token合同取 docs/pm/PM06/workers/dialing-sockopt.md，旧#1926/#2103独立证明保持。 #1930同texts.outbounds明确已有freedom/blackhole/vless/hysteria2/socks/http/wireguard目标，同级mux enabled bool、concurrency/xudpConcurrency完整signed int16(-32768..32767)十进制JSON整数、xudpProxyUDP443原string含空/未知；identity五字段只读，完整对象/成员presence/token交互取 docs/pm/PM16/workers/outbound-mux-form.md。 #1936仅当前local texts.outbounds明确已有protocol=vless/vless普通对象、transport.Kind=raw与security.Kind=reality/Reality普通对象；vless address/port/encryption/flow及Reality Fingerprint/ServerName/PublicKey/ShortID/SpiderX九原键，port精确十进制整数1..65535、其余string，身份五字段/实际Kind只读；内部service_uuid无新增显示编辑生成或Client入口。完整合同 docs/pm/PM16/workers/outbound-vless-connection-form.md。 #2107原FinalMask入口明确选local普通VLESS RAW/XHTTP/WS/gRPC matching对象及none/TLS/REALITY，普通service_uuid absent/null/空；非空/非string/冲突不借普通分支转换，id缺/null/空保六字段显式恢复。旧内部RAW+REALITY/HY2仍原入口，仅nested final_mask全TCP4/UDP8 type/opaque任意JSON/QUIC14/typed Hop原控件；完整语义取docs/pm/PM16/workers/outbound-vless-upstream-finalmask-form.md。 #1942仅当前local texts.outbounds明确已有七P0 freedom/blackhole/vless/hysteria2/socks/http/wireguard；共同tag原必有string Keep/Set无Unset、send_through可选string Keep/Set/Unset含空白空值；id/protocol/dependency_outbound_id只读。完整合同 docs/pm/PM16/workers/outbound-basic-form.md。 #1946当前同texts.outbounds普通对象数组，用户明确六非Relay协议/tag原非空string；首个未占用node-scoped outbound-n ID、仅所选最小typed arm（HY2固定两version2/Hysteria/TLS），完整输入与必要原表单补齐见 docs/pm/PM16/workers/outbound-create-form.md。 #2099 同一原Outbound Basic目标/dialog/Submit新增普通VLESS四transport raw/xhttp/ws/grpc与三security none/tls/reality明确两轴，并共同tag/send_through；vless及transport/security是普通对象、Kind受支持即可，旧matching arm可缺/null/坏shape而不挡组合。service_uuid absent/null/空为空来源，非空内部/双来源/非string不转换，id缺/null/空仍可六字段明确恢复，身份不生成/编辑；专用参数表单Kind仍只读。完整合同 docs/pm/PM16/workers/outbound-combination-form.md。 #1957 / #2111 原Copy只取当前同local outbounds普通对象数组，保原freedom/blackhole/socks/http/hysteria2/wireguard候选与所选普通arm错误方式；新增普通VLESS候选仅readVLESSUpstreamObjects成功时提供，提交再用同reader。vless普通对象、service_uuid absent/null/空串普通，非空内部/双来源/非string排除；transport.Kind原string raw/xhttp/ws/grpc与所选matching arm、security none/tls/reality及必需matching arm。upstream id缺/null/空可原值Copy后六连接显式恢复，不加业务validator或完整Compile前置。明确源及非空原string新tag、不trim/猜名/去重；全local IDs首空闲outbound-n。完整原六行为见 docs/pm/PM16/workers/outbound-copy-form.md，新增普通完整合同 docs/pm/PM16/workers/outbound-vless-copy-form.md；#2111原证明时点Delete六集合/allVLESS排除；当前普通同节点Delete取#2115，原六保持。 #1965/#2117 CrossNodeOutboundCopyEditor取view.draft原六及ordinary VLESS四matching保存源、真实另一Node/保存候选与明确tag；dependency/common dialer/一层typed download dialer各独立目标ID，初选为空，无source引用保空/presence。原四required wire保持，仅新增optional download_dialer_proxy_outbound_id（省略空映射/显式null invalid）。不取source local、不按同名ID/tag预选；{}匹配与ordinary缺id保值，非空internal/dual/badmatching排除。 #1999原证明时点 当前Node/current local inbounds与outbounds，显式选实际数组对象且protocol仅freedom/blackhole/socks/http/hysteria2/wireguard；最终确认只显示Node/id/tag/protocol/local未保存。引用按inbound default_outbound_id与其他outbound dependency_outbound_id精确ID、in/out同级sockopt.dialerProxy精确tag；缺失/null/空无引用，必要错误类型定位阻止，所选重复/空身份不猜测。VLESS/internal service凭据不候选，opaque引用不解释；完整parser与交互取 outbound-delete-form合同。 #2093 已有普通VLESS RAW出站复用readVLESSUpstreamObjects，十叶/对象presence/有序Path/多值Headers，实际transport.Kind=raw与matching Raw对象；身份/Kind/security只读，内部service_uuid/双来源/非string不转换。docs/pm/PM06/workers/raw-transport-fields.md #2113原六Delete另读所有存活一层typed vless.download_settings.sockopt.dialerProxy，精确原tag而非ID/no-trim，按实际index完整路径；vless/download/sockopt absent-null无引用、存在须普通对象，dialer absent-null-empty无引用其余须string。inactive协议arm/父transport/penetrate不豁免已保存引用，只沿known path不递归opaque；完整合同 docs/pm/PM16/workers/outbound-download-delete-guard.md。 |
| Output | #2147 明确Add复用appendOutbound首空闲ID/末尾追加typed arm；生成账户原件显式本地下载，原WG/Basic控件维护no_kernel_tun/domain_strategy及旧五组； #2115 Review和独立final Confirm仅外层Node-ID-tag-protocol；只减所选index，幸存完整lossless值/unknown-own-null/精确token与顺序、其他文本保全。受inbound显式ID及download精确tag引用时原Delete阻止/完整位置/Cancel零写；用户原Basic/download Sockopt分别明确改保留对象后重开选择/逐个确认四ordinary单删。未Save全Compile仍baseline；原Save仅实际inbounds/outbounds整组、目标三列/version+1，同DB-key新PID-browser实际ordinary六连接/download/inbound控件和完整Document/full12比较预封literal。无自动清引用/路由/Freedom/Save-Push。 #2109原Add尾追加一个最小ordinary VLESS到原editGroup/local；现六连接/matching参数控件明确补齐→原Save→同DB-key新Controller/newbrowser每个本次输入实际控件回读→原完整十二字段Compile。缺值可原Save而原Compile真实失败无data，现表单显式补齐恢复；原入站Basic明确新ID后才输出新tag路由。原六创建行为保留，#2109时点Copy/Delete均六集合/allVLESS排除；当前普通同节点Copy取#2111，普通同节点Delete取#2115；不新增API/schema/renderer生成。 #2095 明确局部edits进入原editGroup/formsEditKey；Keep/Cancel/no-op保原lossless text，Use只建固定XHTTP结构不seed值/联清security arm，Unset仅明确移除。Submit零HTTP/持久，Save才存，新Controller/browser全authored控件回读，完整Compile只取已存；真实消费证据单列。 普通VLESS#2091仅目标27+6明确Keep/Set/Unset差异回原editGroup/formsEditKey；Cancel/no-op保原文本，未改presence/null/空/false/0/unknown/精确numeric token/顺序和其他stream-auth-arm/三组保持。Submit零HTTP/持久、Save才持久、未Save Compile旧值；同DB-key新Controller/browser全部33实际控件回读及原完整十二字段Compile，ServerMaxHeaderBytes原错误无产物/同表单明确恢复。XMUX只同级原来源，经原C16-F08合成唯一wire；local词法/typedDB规范化/renderer方向-default/网络效果分开。 普通VLESS#2089五string Keep/Set/Unset仅明确lossless差异回原editGroup/formsEditKey，空串空白原样、Cancel/no-op原文；Submit零HTTP/持久，Save才存、未Save Compile旧值，同DB-key新Controller/browser两carrier各五实际控件回读及完整十二字段Compile。server-only四成员保留不显示编辑且SideOutbound过滤，五客户端非空沿原omitempty，无chrome/斜杠回填或生成API。 普通VLESS#2087仅TLS十三键明确lossless差异回原editGroup/formsEditKey，Keep不写/Unset只删明确键；字符串空白与列表空-重复-顺序/零行[]保留，Cancel/no-op原文。Submit零HTTP/持久，Save才存目标Draft，未Save Compile旧值；同DB-key新Controller/browser十三实际控件回读及原完整十二字段Compile。server-only三成员保留不输出，共同/客户端六键沿原omitempty；AllowInsecure=true原typed失败零产物，明确false恢复无旧wire/自动pin-name。pin提示Core hex原string，不Base64或Web校验。 普通VLESS#2085 WS5/gRPC8 Keep/Set/Unset仅明确差异交原editGroup/formsEditKey，取消/no-op原文本不改；string不trim/default，Headers保空键值/末重复取值/零行{}，数值仅检本次Set真实Go表示范围。受影响全部新旧Submit含no-op相互失效、两REALITY guard保持；原Save、同DB-key新Controller/browser十三实际控件回读、完整Compile消费保存值。AcceptProxyProtocol仅存储输出，Headers.Host解释交Core不迁移；gRPC signed负值保存在Draft，仅原renderer归零非正timeout/负window。#2083六字段及原隐藏id/port1..65535/uint32 level语义不变。 仅所选协议臂明确差异的lossless outbounds文本回C29-F04原editGroup；Cancel/no-op返回原local原文，其他出站/字段/组/presence/数值token保持。原Save持久、同库GET/Compile消费原typed provider，不直接HTTP/Save/Compile/Push或生成最终JSON。 #1905仅所选Freedom/Blackhole明确lossless差异回同editGroup；未明确编辑的final_rules/其他arm/unknown/presence/token保持，Cancel/no-op保原文；原typed保存和renderer规范化与local词法保真分开。 #2101 仅所选freedom.final_rules明确lossless差异交原editGroup/formsEditKey；Cancel/no-op原text，保其余Freedom/arm/outbound/unknown/presence/精确token与三组。原Submit零HTTP/持久、Save才存、未Save Compile旧值，同DB-key新Controller/browser全目标实际控件回读及完整12字段Compile；typed空列表omitempty/Action空串/非nil端点零值与local分列，原C17-F03 action-有序network/IP及port/blockDelay范围串消费不推Core接受/网络效果。 #1911仅所选WireGuard明确lossless差异回原editGroup；取消/no-op保原文本，原Save/同DB-key新Controller新浏览器实际控件回读/原Compile各自分工；reserved仍Base64，多peer顺序保持，Interface/Workers保值不编辑不输出。 仅所选Hysteria2 arm四成员明确lossless差异回原editGroup，Cancel/no-op保原local文本；原Save才持久，同DB-key新Controller新浏览器四实际控件回读及Compile读保存值。Auth仅后端SideOutbound非空原值输出，不由Web拼最终JSON。 #1922仅所选hysteria2.security.TLS十三成员明确lossless差异回原editGroup；Cancel/no-op原文，原Save/同DB-key新Controller新浏览器十三实际控件回读/Compile各自分工。原共同六键/客户端六键omitempty、server-only三成员不输出；AllowInsecure真可Save但Compile原typed失败/零产物，显式false恢复无旧wire或自动pin/name。 #1924仅所选hysteria2.final_mask明确lossless差异回原editGroup；Cancel/no-op原local原文，Save才中心持久、同DB-key新进程新浏览器全实际控件回读、Compile读保存值；原streamSettings.finalmask消费，不由Web生成最终JSON。 #1926 / #2103 / #2105 仅所选outbounds[index].sockopt明确lossless差异回原editGroup/formsEditKey；Cancel/no-op原文。原Save才持久、同DB-key新Controller/profile全部实际控件回读、Compile只读保存值；Freedom及三新拨号协议唯一RenderSockopt输出仅含sockopt的streamSettings，所有旧保存/zero同时消费，VLESS/HY2原输出保持、Blackhole无stream。无协议arm副本/Web最终JSON；WG中性Interface/Workers仅存且与sockopt.interface分开，HTTP仍TCP；完整12字段literal取 docs/pm/PM06/workers/dialing-sockopt.md。 #1930仅所选同级mux明确lossless差异回原editGroup，Cancel/no-op原local逐字保持；Save才持久，同DB/key新Controller新browser四实际控件回读，原Compile读保存值输出顶层mux。原空policy仅输出reject、disabled保其他成员，Web无最终JSON/第二配置源。 #1936仅所选vless四协议/Reality五客户端成员明确lossless差异回原editGroup；Cancel/no-op原文本逐字保持。原Save持久、同DB/key新Controller新profile九实际控件回读、原Compile读保存值；settings endpoint/encryption/flow与streamSettings.realitySettings五客户端原键由原provider输出，internal id保持、server-only四成员不输出。 #2107仅所选vless.final_mask或原hysteria2.final_mask明确lossless差异回原editGroup；原Submit/Save/同DB-key新Controller PID-profile全部实际控件回读/完整十二字段Compile读取保存值，Web不造最终JSON。其他arm/身份/download保持，typed settings:null仍own null、空tcp/udp renderer省略和#2097 Hop scalar各按原provider；详见docs/pm/PM16/workers/outbound-vless-upstream-finalmask-form.md。 #1942仅所选共同tag/send_through明确lossless差异回原editGroup；Cancel/no-op原文本逐字保持。原Save持久、同DB-key新Controller新browser十四实际值控件回读、原C17-F03共同tag/sendThrough与C17-F04按稳定ID消费新tag；未编辑协议arms/身份/default_outbound_id保持，不由Web生成最终JSON。 #1946明确Add仅尾追加一个新对象到原editGroup/local，原对象顺序/全部arms/unknown-null-presence/number token与其他组保持；原Save→同DB-key新Controller/browser实际ID-tag-protocol及必要控件回读→原Compile，已有入站显式选新ID才最小路由新tag；六consumer已由PM独立normalproduction亲验完整可用链，不以空壳计交付。 #2099 原Basic一次Submit返回共同字段及最终实际组合lossless差异；未改侧/切出去再切回原值整组保留，实际改组仅替换已知arms为空matching对象，现matching表单明确补齐→原Save→同DB-key新Controller/browser实际Kind/参数控件回读→原完整十二字段Compile。聚合download_settings保持，原父XHTTP限制失败无完整产物；返回XHTTP经现下载表单明确Unset再切换可恢复，未Save Compile仍旧保存值。 #1957 / #2111 原Copy仅末尾追加一个完整独立lossless配置副本，外层id/tag改为首空闲ID/明确原tag；remote vless.id/endpoint/level/encryption/flow、transport/security、final_mask/download_settings、同级Sockopt/XMUX/Mux、dependency/其他authored arms/unknown/presence/null/false/精确number token和顺序保留。源与副本沿现表单独立编辑，原Save/同DB-key新ControllerPID-browser实际控件回读/完整十二字段Compile仍唯一consumer；原入站Basic明确副本ID才输出新tag路由。原六Copy证明保持#1957时点，#2111普通四matching源已由PM不同原封存literal/新正常production独立亲验，结果取 docs/pm/PM16/workers/outbound-vless-copy-form.md；无C08-F07/C13-F01或Core网络/Push声明。 #1965/#2117附属Copy中心保存目标完整typed独立副本（含id/level/download/opaque），真实draft/outbound_id及原目标编辑/Compile链接；两个dialer持久各自目标精确tag，source local保持；原控件独立Save/同DB-key新PID-profile/full12 Compile和显式ID路由。 #1999 最终确认仅删除所选一个实际outbound，完整幸存配置/typed arms/unknown-null-presence/opaque大数与数值token/顺序保持，允许排版变化；inbounds/core/raw三文本原字节保持。任一存活typed引用阻止且给实际路径，Cancel零local/HTTP写；原Save才持久目标剩余组/version+1，原Validate/Compile读保存值、未Save仍旧，重开由同DB-key新Controller/browser实际控件回读。 #2093仅目标明确RAW成员lossless差异回原texts与editGroup，旧空{}保持，不拼wire；按原Save/同DB-key新PID-profile全部实际控件回读/完整Compile。 #2113新增下载typed引用阻止及完整位置，零local/HTTP/DB；用户原下载Sockopt明确改保留tag后，原Delete重新明确选择/独立最终确认仅减目标。未Save完整Compile仍旧，原Save仅目标document/version/time变化且version+1；同DB-key新Controller/browser实际下载与保留出口控件回读，完整Document/十二字段Compile按独立literal核。 |
| Caller / actor | React router/user interaction;C29-F04 component (已有SOCKS5/HTTP与Freedom/Blackhole表单子集);C29-F04 component (已有WireGuard已消费字段子集) C29-F04 component (已有Hysteria2四字段上游consumer子集);C29-F04 component (已有Hysteria2客户端TLS十三成员子集);C29-F04 component (已有HY2 nested FinalMask完整表单子集);C29-F04 component (已有VLESS/Hysteria2/Freedom/SOCKS/HTTP/WireGuard同级Sockopt完整表单子集 #2105);C29-F04 component (已有七P0同级Mux四字段consumer子集);C29-F04 component (已有VLESS RAW+REALITY九连接参数consumer子集);C29-F04 component (现FinalMask入口#1940已有VLESS RAW+REALITY扩展);C29-F04 component (已有七P0共同tag/send_through基础表单子集);C29-F04 component (六非Relay本地创建接现表单 consumer);C29-F04 component (已有普通VLESS四carrier六字段上游consumer #2083) |
| Calls | C08-F07;C29-F07;C13-F13 |
| State / side effect | #2147 no_kernel_tun bool/domain_strategy string原控件Keep/Set/Unset，Interface/Workers原义保持；账户原件只敏感返回/显式本地下载，不入Draft。原formsEditKey/no-op/两REALITY guard双向失效； #2115 只原Delete/helper到editGroup/formsEditKey/pending状态链，所有现失效/no-op/两REALITY generation guard保持；Delete local单index，原Save持久，未Save Compile旧DB。存活known typed引用含download一层保留，不按inactive/parent transport/penetrate豁免；所选自身随删、opaque不扫。原identity/Binding/internal service_uuid/非零A-B/watermarks-contribution-history/otherNode/Task-revision-applied/key保持。全动态schema/table/row/column/BLOB比pure-Compile-start-shutdown零业务写，唯一Save目标三列+1；local词法/typed defaults/renderer排序-trace/runtime分列。无第二truth/生成失效/新provider/API/call-edge/自动行为。 #2109创建仅local尾追加，旧对象顺序/全部arms/unknown/presence/null/false/精确numeric token/其余三组保持，Cancel原文本逐字不变；无自动入站引用/Freedom/Save/Compile/Push。原editGroup/formsEditKey唯一失效、全部受影响Submit含no-op/两REALITY guard及text-target-NodeAPI-pending-Save-reload-restore保持，旧快照不覆盖新对象，Save失败保local/code/request_id。Save只目标Draft三列+1，pure/Compile/重开全库零写，身份/内部/HY2/download/非零独立A-B水位history/revision/applied/Task/otherNode保持；local/typed规范化/renderer-default-省略/Core/应用分列。 #2095 下载对象和各optional组默认Keep，explicit Use/Set/Unset，折叠保编辑；保存后transport.Kind空允许表单恢复，只有明确Use补fixed xhttp/XHTTP，其他非空Kind仍拒绝，Keep保原text；security Kind仅明确选择，matching对象明确操作，不按Kind联清或填默认。Cancel/no-op/任一相关Submit含no-op/两guard/target-text-Node-API-pending-Save-reload-restore完全沿原formsEditKey，Save失败保local；local/typedDB/renderer/真实下载方向分开。 普通VLESS六字段#2083：原六键Keep/Set/Unset局部编辑与所有相关formsEditKey/实际新旧Submit含no-op双向失效、两原REALITY生成guard/pending/Node/API/保存重读边界保持。Save才持久，未Save Compile旧值；成功失败Compile纯读且失败无完整产物，原typed规范化与local词法保真分开。内部service_uuid/九字段/gate、完整stream/其它arm/另三组/独立身份Binding和历史保持；保存编译不冒Push/applied或flow网络兼容。 只维护同源local UI；默认全部Keep，Set仅明确成员、Unset仅删该键，不trim/seed/自动清认证配对。所选臂absent/null/坏shape拒绝表单并保JSON；未知成员、顺序和numeric token保持。Submit清旧validation/preview/Diff并使全部原新表单含no-op双向失效；自有目标/相关文本/Node/API/pending/Save/重读/恢复guard保持。local词法与原typed保存unknown剔除/address-port-level零值/空认证omitempty分开，不称DB原文保真。原字段表单无自动Save/Push/上游探测、协议切换/backend/Profile；六普通对象删除由#1999独立明确选择/最终确认入口提供；持久只由原Save，Compile纯读。 #1905沿成员Keep-Set-Unset/对象列表Keep-Use-Unset，Use仅复用/建空对象列表，nested range不接受wire字符串别名；noises Add空对象/Remove选中项且稳定行保编辑和顺序。折叠/动作不清值，坏nested shape保原JSON并阻止表单，全部新旧表单含no-op相互失效。final_rules完整控件由#2101在原Direct接续，#1905历史不写证明保持；Blackhole未知/空/缺失/null原真实错误，无custom/default fallback；Freedom不加完整业务校验，Compile不代表Core接受/网络效果。 #2101 final_rules/network/ip/port容器Keep-Use-Unset、rule-port稳定行Add空/Remove指定；action及端点Keep-Set-Unset，block_delay对象Keep-Use-Unset，不按action清delay。Use复用或建空，Unset仅删键不剪父，父Keep/Unset暂存子编辑与错误不生效、回Use恢复；未知原string/空重复顺序/token/presence保Keep，无默认/trim/过滤。原全部Submit含no-op、两REALITY guard与target-text-NodeAPI-pending-Save-reload-restore沿原formsEditKey；Save失败保local，typed列表omitempty/无omitempty Action与端点零值和renderer范围串/网络含义分列。原Save只目标三列+1/Compile纯读，无自动Save-Push、通用routing-GeoIP或第二真值。 #1911成员Keep/Set/Unset、addresses-peers列表Keep/Use/Unset/Add空项/Remove仅目标且稳定行；保unknown/presence/空重复顺序/精确token，动作折叠保编辑。reserved Keep保原表示，Set空或三bytes编码Base64、Unset仅删键；原typed持久omitempty与local词法分开。新表单共用formsEditKey，全部新旧Submit含no-op相互失效，原文本/NodeAPI/pending/Save重读恢复guard保持；Submit零HTTP/持久，Compile读保存值，无自动Save/Push/poll/retry。 #1920默认全部Keep，不编辑其他arm/TLS/FinalMask/sibling高级成员或三组；原formsEditKey覆盖十二表单双向Submit含no-op、文本/NodeAPI/pending/Save重读恢复及旧生成隔离。Auth不生成/关联Client/必填/trim；仅后端outbound输出，inbound原身份/Binding/策略账本历史保持。timeout0存0仅输出60、原side/Masquerade错误不改；无自动保存/应用、探测/新API/依赖/schema，local词法保真与typedDB规范化分别声明。 #1922默认Keep不写、Set仅明确原string/bool/string[]、Unset仅删明确成员；逐行保空重复顺序/零行[]，不trim/split/seed/规范化。原server-only三成员、endpoint/Auth/timeout/FinalMask/其他arm及组保持。Submit只editGroup/formsEditKey，十三原新表单含no-op相互失效，原text/目标/NodeAPI/pending/Save/重读/恢复/旧生成guard保持；无HTTP/持久/自动应用/第二来源/API/schema/依赖。local词法保真与原typedDB/renderer规范化分开，保存编译不称应用或所有TLS字段运行有效。 #1924沿原FinalMask对象/列表Keep-Use-Unset、成员Keep-Set-Unset、稳定行Add空对象/Remove选中项；未启用QUIC不实例化、任意opaque JSON/unknown/presence/token保持，不trim/seed/迁移/按type清值或复制业务validator。原formsEditKey覆盖十四旧新编辑器双向Submit含no-op失效/旧生成隔离与target/text/NodeAPI/pending/Save/重读恢复guard；只写nested原入口，不改Auth/TLS/其他arms或组，无自动持久/应用/新API/依赖。local词法与typedDB零值/null/unknown剔除、renderer空数组/nilQUIC省略分开。 #1926 / #2103 / #2105 原Sockopt/HE对象及custom列表Keep-Use-Unset、成员Keep-Set-Unset/稳定行/XFF逐行/TFO bool-number与精确HE uint64；父Keep/Unset暂存子改不生效，回Use恢复，未改presence/token/坏shape保JSON。原formsEditKey/Submit含no-op双向失效/两REALITY guard与target/text/NodeAPI/pending/Save重读恢复保持；Freedom/SOCKS/HTTP/WireGuard无伪造Kind，入站gate/内部identity/其他arms与独立A-B/history保持。无seed/trim/联清/自动Save-Push/新deps或第二来源；local词法、typed零值-null-unknown规范化与helper HE默认只输出分开，完整typed/wire不推每项UDP/平台实效，完整语义取 docs/pm/PM06/workers/dialing-sockopt.md。 #1930 Mux对象Keep-Use-Unset/成员Keep-Set-Unset不seed8/16/reject，不按enabled/协议/flow丢成员；未编辑presence/token/unknown保持、相关坏shape保JSON并禁表单。原formsEditKey覆盖十六新旧编辑器Submit含no-op双向失效/原生成及target/text/NodeAPI/pending/Save重读恢复guard。仅Set检表示/int16范围，原非法policyCompile失败同表单显式修正；local词法与typedDB零值/unknown/null规范化分开，完整取 docs/pm/PM16/workers/outbound-mux-form.md。 #1936九成员默认Keep，Set仅原string/精确port、Unset仅删目标键；空白未知/null未改值与numeric token保持、动作折叠保编辑、不seed-none-chrome-443或斜杠。只选已有RAW+REALITY匹配普通对象，不修无关arm；service_uuid保持无新增显示编辑生成，服务端Reality四字段/RAW/FinalMask/Sockopt/XMUX/Mux及其他组保持。纳入原formsEditKey，全部十七表单Submit含no-op双向失效/原生成及target-text-NodeAPI-pending-Save重读恢复guard；原Save失败保local、持久与Compile及显式Push分开，无自动保存应用探测poll-retry。local词法与typedDB零值-null-unknown及renderer五string-omitempty分开，不以Compile声称Core运行有效。 #2107原同一FinalMask入口复用容器/列表Keep-Use-Unset、成员Keep-Set-Unset、稳定空行Add/Remove/有序重复/opaque lossless JSON/精确uint64，父动作/折叠保暂存。共享editGroup/formsEditKey所有受影响Submit含no-op双向失效和两REALITY guard保持；Cancel/no-op exact local、Submit/pure/Compile全库零写，每Save仅目标三列version+1。内部VLESS/HY2/六字段/独立download与其mask/全身份Binding独立非零A-B-history-revision-applied-Task/另一Node保持。local与typed/renderer分开，无autoSave/Push/第二源或新Core网络；完整合同docs/pm/PM16/workers/outbound-vless-upstream-finalmask-form.md。 #1942tag默认Keep/Set原string且无删键动作，send_through Keep不写/Set原string/Unset仅删键；原presence-null-unknown/numeric token/其他组保持。原formsEditKey覆盖十八原新表单Submit含no-op双向失效及两旧生成guard/target-text-NodeAPI-pending-Save重读恢复；Save失败保local，Validate/Compile纯读。local与typedDB空值omitempty/null-unknown规范化、renderer非空输出/原normalize排序-fingerprint-maps-trace派生分别说明；raw自写tag引用不自动改名、dependency不当转发。 #1946新对象只id/tag/protocol/所选最小arm，明确Add生成当前集合首个未占用outbound-n（HTTP/LAN可用）并尾追加；打开/Cancel原文不变，不补旧shape/seed运行默认或其他arm。原formsEditKey覆盖新增与全部旧表单Submit含no-op双向失效/两个生成guard，原text-NodeAPI-pending-Save重读恢复保持，core/raw独立。旧快照不覆盖新增或新local，新增不自动改入站引用/身份/internalservice/BindingA-B-history；Save才持久、Compile只读保存、无自动应用或第二来源。local保真与typedDB零值/arms/null-unknown规范化、renderer派生分开；完整合同见 outbound-create-form.md。 #2099 原Basic最终选择相对打开值比较；transport实际改变仅Kind及Raw/XHTTP/WS/GRPC/Hysteria已知arms，选中唯一空arm；security实际改变仅Kind及TLS/Reality，tls/reality空arm、none无arm。unknown/另一侧/协议认证/service_uuid/sockopt-final_mask-xmux-mux-Profile/其余arm文本/精确token保留，最终原值整组不动；聚合download_settings不联清或放宽原父matching XHTTP/非stream-one约束，显式返回XHTTP/现下载Unset恢复。打开/选择/Cancel零local写，原一次Submit全部无差异返回原text；Submit含no-op与两REALITY guard/target-text-NodeAPI-pending-Save-reload-restore沿原formsEditKey，不建新真值/失效机制。Save只目标Draft三列+1/Compile成功失败纯读，无完整错误产物、不自动Save/Push；local词法/typedDB规范化/renderer派生分开。 #1957 / #2111 Copy只改local末尾追加，只有新对象外层id/tag变化；保源/所有旧对象顺序、完整认证stream/download/advanced/其他arms/unknown-null-presence-false/精确token、原ID-tag引用与另外三组。源副本现表单编辑互不联动，不复制身份Binding/账本计数/运行状态或依赖对象、不补Freedom/路由。原editGroup/formsEditKey唯一失效：全部实际受影响原新Submit含no-op、两REALITY generation guards和text-target-NodeAPI-pending-Save-reload-restore保持；打开/选择/Cancel逐字不变，Copy/Submit零HTTP/持久，旧快照/迟到生成不覆盖新数组。原Save只目标Document/version/time且+1，失败保local/code/request_id；未Save完整Compile旧值、错误无产物、Basic明确恢复，Compile/pure/重开全库零业务写。内部/HY2/独立download/其他Node/身份/非零独立A-B水位history/Task/revision/applied保持；local词法、typedDB规范化、renderer方向/default/省略/排序/maps-trace/Core网络应用分列。#2111时点Delete原六/allVLESS排除；当前普通同节点Delete取#2115，原六保持，无第二truth/生成失效机制或自动Save-Compile-Push。 #1965/#2117保存源跨节点command consumer，三非空引用各明确目标映射，source空保presence；source/target变化清三选择，失败保target/tag/三参数和code/request_id。原client/view/Node/target/pending/cancel/generation隔离迟到回包；success只真实ID/target链接，不acceptView/自动保存source/导航/Compile/Push。sameTx完整target末尾append一对象，保所有target旧值/typed下载dangling tag与source local；原表单/Save/newPID-profile/full12/Inbound Basic显式ID消费。秘密隐藏，父/下载非敏感environment whitelist，不dump认证/keys/headers。原六/模板独立gate保持，只一层typed；不补Freedom/自动route，implicit default排序提示保持。完整合同 docs/pm/PM15/workers/cross-node-vless-outbound-copy.md。 #1999 沿原editGroup/formsEditKey/disabled-pending接入，不新建持久或副本状态；相关in/out修改/任意相关表单Submit含no-op/Save重读恢复/NodeAPI切换使旧选择确认失效，删除使全部原编辑与两生成guard失效。所选自引用随对象删除、存活引用不清不改成员/路由，不trim或自动修其它坏配置。原Save失败保local/code/request_id；local词法、原typed规范化、renderer省略/默认/排序与运行分列。隐式default可能变化，用户原入站Basic可明确选择保留出口；不补Freedom/自动Save-Compile-Push/保证流量不变。全15表schema含非零snapshot/原polling、身份Binding/独立A-B/账本历史/applied/revision/Task/其它Node保持。 #2093复用唯一formsEditKey；两个新入口和全部旧入口Submit含no-op双向失效、两REALITY guard与原text/target/Node/API/pending/Save重读恢复；Save失败保local。unknown/精确token/其他arms组及身份Binding/独立A-B/历史保持，typedDB null规范化与local原文分开，无第二状态源/新API/schema/自动保存应用。 #2113新下载guard沿原readDeleteInputs/reference/dialer与editGroup/formsEditKey/pending；原下载明确Submit和Delete含no-op/两REALITY guard共享失效链，失败Save保local。只扫存活known typed路径、自引用随所选对象去除，不自动清引用/级联/业务删除或新框架。身份Binding/内部service_uuid/HY2/其余download/非零独立A-B水位贡献history/revision-applied-Task/otherNode/key保持；当前全schema/全部22表BLOB亲验边界与准备polling隔离分列，无Core网络Push声明。 |
| Result / debug | #2147 只安全来源/状态/布尔关联，隐藏token/private input；错误沿code/request_id，不打印raw upstream； #2115 沿原issue/Review禁用，全部typed引用使用当前完整数组路径和精确原ID或tag；非候选内部/双源/非string/坏matching不呈现认证，selected冲突不猜测。原Save失败保local/code/request_id，普通account缺值不冒Compile有效性，无新错误码/业务日志/自动恢复或Core保证。 #2109提示普通远端上游/参数待补/未保存；三选择与WS+REALITY明确修正，无默认安全降级/秘密回显。坏相关JSON/row shape保local禁Add；缺必要值由原Validate/Compile真实code/request_id/无产物返回，原表单显式补齐恢复；无新错误码/业务validator/认证生成/探测重试。 DownloadSettings客户端GET/session/独立endpoint-security与父penetrate整体覆盖方向准确；backend真实错误保local，无新业务日志。 普通VLESS六字段#2083：只报选择/当前shape/本次Set表示错误与原Save/Compile结果；隐藏id摘要、不暴露内部凭据，取消/no-op保持原local，原真实Compile认证失败零产物并由同表单显式Set恢复；不造Web业务validator、不自动修来源/默认或重试。 明确已有目标/原值与输入表示错误；密码原值摘要和Set控件隐藏。地址/成对认证业务错误由原Validate/Compile返回，Save成功不冒充有效；原每入站默认出站选择保持。 #1905原Blackhole response错误保原backend code/request_id/零产物，显式Use/Set none-http修正；Freedom仅显示输入表示/Go范围错误，不代填或伪称Core有效。 #2101 仅本题实际容器shape/明确Set Go表示错误和原Save/Compile code-request_id；错误shape保原JSON不静默重建，父Keep/Unset忽略暂存子错误。原Freedom builder/renderer不验证全部finalRules业务含义，不伪造未知action的Compile失败或把成功当Core接受，无新业务日志。 #1911私钥/PSK原摘要及password输入隐藏；reserved显式空或三个0..255十进制bytes编码原Base64，表示错误保输入；MTU仅精确int32表示检查，必要字段/业务由原builder报真实错误。坏相关shape保JSON，无默认/别名/密钥生成。 Auth原摘要/password输入隐藏，不进日志/公开证据；原JSON/Compile显式查看保持。相关坏shape保JSON并禁表单，真实timeout1/endpoint/version/Masquerade错误由原Compile返回，不静默seed/trim/修复。 #1922相关hysteria2/security/TLS坏shape保JSON并禁相关表单，不扫描/修无关字段或server-only成员；版本/组合/pin/name/ECH解释交原provider/Core。pin保持string，提示官方hex/逗号多pin，无数组/Base64别名或Web证书validator；空Fingerprint=None不seed。 #1924相关FinalMask/nested对象-list-row坏shape保原JSON并禁相关表单，不扫描修复无关TLS/transport；settings仅lossless JSON语法/整数仅Go十进制表示范围，业务由原validator。 #1926 / #2103 / #2105 只检查本Set表示/精确Go范围，domain/address原string由唯一helper判断；坏Sockopt/HE/custom shape保JSON并禁相关表单，不扫描修复无关arm。三新拨号协议与Freedom非法saved Sockopt经原HTTP500/INTERNAL_ERROR/request_id无data，同非法DB原CompileFrozen整体零产物/私有code-path-cause-outbound_id；同原表单明确合法值Submit/Save恢复，不加Save业务validator/API-log改动或新错误码。 #1930四控件仅Set表示/int16范围错误；policy提示reject/allow/skip保空/未知，由原C16-F09/C17-F03及HTTP返回真实非法policy/整体无产物，不造Web业务validator或运行兼容声明。 #1936相关matching对象坏shape保JSON并禁表单，仅Set表示/port范围报UI错误；encryption/endpoint组合由原builder，指纹/公钥/ShortID/SpiderX运行解释交Core，不trim/seed或静默修复。空encryption原Save后Compile真实失败无产物，显式同表单修正恢复，不造Web业务validator或新错误码。 #2107仅原来源/matching/final_mask相关shape与Set表示/Go范围检查；坏shape保JSON/禁相关表单，原WS+REALITY业务拒绝与unsupported congestion HTTP500无data沿原Compile，同表单显式修正/Save恢复。无新错误码/账号生成/trim/seed/无关arm修复；精确限制取docs/pm/PM16/workers/outbound-vless-upstream-finalmask-form.md。 #1942相关shape保JSON/禁相关表单，原重复tag或空被引用tag由Validate/Compile真实失败；不trim/命名/去重或扫描改raw自写tag引用，不造IP或Core业务validator。send_through只证明存储输出，不称主机可绑定或网络转发；dependency仅graph。 #1946坏JSON/row shape保local并禁新增，tag不trim/命名/去重，重复或必要协议值错误由原Validate/Compile真实返回，现表单显式纠正；新增未保存，不称可运行/已应用，无新错误码或认证生成。 #2099 仅实际改变类别旧→新、旧参数将清/需现matching表单补齐/未保存提示，不回显敏感值；实际改变最终WS+REALITY禁Submit并保两选择供显式纠正，未改非法组合不新挡共同字段。不默认另一轴/安全降级；内部/坏组仅组合不可编辑而共同Basic保持，聚合download保留与原父XHTTP失败/显式Unset恢复如实提示，原backend错误保持。 #1957 / #2111 坏相关JSON/row保原local禁Copy，VLESS候选由成熟reader排除不合source/matching shape，原六所选坏arm沿旧错误；不fallback修shape、trim/造tag/新凭据或业务validator。提示同Node完整配置副本沿用源连接认证、尚未保存，不回显秘密。重复tag留原Validate false/Compile失败无产物、原Basic显式纠正；原Save失败保local/code/request_id，无新错误码/自动Save-Compile-Push/探测重试。 #1965/#2117失败保tag/target/三引用及原common code/request_id；秘密隐藏，ordinary父/下载非敏感环境命名白名单，implicit default排序提示保持。Copy shape资格、typed保全/原Compile与Core运行分开；新optional null/type错误沿原decoder，不造新错误/自动retry。 #1999 明确所选Node/id/tag/protocol与最终确认，秘密不显示；存活引用逐项指出inbounds[i].default_outbound_id/outbounds[i].dependency_outbound_id及in/out同级sockopt.dialerProxy位置并保原文。缺失-null-empty无引用；必要shape/所选空或重复身份沿实际路径阻止，不造通用validator/新错误码。披露implicit default与opaque限制，不自动改引用或补Freedom；原Save/Validate/Compile错误与code/request_id保持。 #2093坏相关shape保JSON并阻止编辑，原非法scalar可Keep或明确Set/Unset恢复；UI只检本Set必要表示，type业务错误由原Compile，原code/request_id/失败零产物。 #2113存活下载引用或必要shape错误显示outbounds[i].vless.download_settings.sockopt.dialerProxy及对应容器完整路径，精确当前数组位置；原issue列表/Review禁用与Save code/request_id保持，无新错误码或Core运行保证。 |
| Minimal verification | #2147 公开API/向导/原WG及共享失效、真实无效token保值、正常Save-同DB-key新PID/profile-full14-显式ID路由Push-真实WARP TCP/UDP、A-B限制恢复和错误peer拒绝无direct绕过/原控件纠正恢复已由PM不同账户独立亲验；完整限额与原件取 docs/pm/PM16/workers/warp-wizard.md； #2115 PM独立全文审适用spec/provider/固定Reference、最终一helper资格/两定向测试及六参数化normal production source/input/断言，以派前不同Aspen-Sequoia-Banyan-Magnolia/Ginkgo/Palm/Teak八完整Document/两完整full12原literal、新DB-key首次本人亲跑通过，预期零修订。实际双typed inbound-ID/download-tag引用阻止/Cancel零写，原Basic/下载Sockopt分别明确改保留对象，四次空选择-Review-独立final Confirm仅删index；未Save Compile仍baseline，唯一Save仅inbounds/outbounds整组及目标三列/version+1。新Controller PID/profile同DB-key真实保留ordinary六连接/download/inbound/Freedom控件、完整GET/Save Document与六次十二字段config-json/身份maps/Normalize warnings/Graph findings/每条trace严格全等。九local纯动作、Compile/启停全46schema22表44行3BLOB及非零身份Binding/A-B/水位贡献历史/otherNode/Task-revision-applied/key保持；原六/四ordinary reader none-TLS-Reality、内部双源非string坏matching/id缺-null-空、全部引用/所选冲突/ID-tag无trim/self-opaque/lossless/确认/现失效-noop两guard/失败Save定向组件和TS-normalbuild通过。旧#2113原seal零修订/失败及#2111/#2109/#2107 own-null-r2/六Sockopt按未改版复用，不重跑旧字段/Core网络Push矩阵；原件/材料/准确生命周期只取 docs/pm/PM16/workers/outbound-vless-delete-form.md 和 /work/xui/.local/vless-delete/2115/PATH_MAP.md。 #2109已由PM独立审完整spec/diff/provider/固定Reference/六Caller source及输入断言，以派前不同Elm-Spruce-Pine-Poplar原封存input/五完整十二字段literal、新DB-key正常embeddedSPA亲跑四目标全从Add/现连接和matching控件产生：RAW+none空集合、XHTTP+TLS/WS+TLS/gRPC+REALITY已有集合，37个本次参数value加四对象ID/tag/两轴新Controller-browser逐项回读，八成功完整Compile严格type/key/逐值全等。新增未Save仍旧Compile、缺值原Save/HTTP500无data及同库原cause/zero Frozen、原控件明确恢复、原入站新ID Save重开新tag路由通过；24 pure/Compile及重开完整schema/每表行/BLOB零业务写，四Save仅目标三列各+1，全46schema/22表44行3BLOB及原身份/内部-HY2-download/非零独立A-B/history/revision-applied-Task/other Node保全。四受影响组件核明确三选择/tag/首空闲ID/空arm/Cancel-lossless/WS+REALITY修正、原#2109时点旧六创建与Copy-Delete六集合/all-VLESS排除、原shared key/no-op/两guard/Save失败及TS/normalbuild通过。预期零修订；完整原件与中心持久/应用限制仅取 docs/pm/PM16/workers/outbound-vless-create-form.md#pm-独立验收与产品收口。 #2095 全新下载组/authored实际控件、原Save/新PID-profile重开/完整12字段literal、取消no-op/明确移除/unsaved仍旧/真实错误恢复；定向shared控件双向失效/两guard/Save失败，PM不同预封input/freshDB-key亲验及固定Core完整未改JSON独立下载正负控，正常production独立亲验已通过；保存后typed空Kind经明确Use/Save/新PID-profile恢复，rich QUIC存/编译与旧Core兼容未修分列，完整证据取 docs/pm/PM06/workers/xhttp-download-settings.md。 #2091已由PM独立审完整spec/diff/provider/固定Reference/最终五源，以派工前不同Spruce/Juniper input/full十二字段literal oracle和新DB-key亲跑正常production embedded SPA：全部33实际控件Submit-Save/同DB-key新Controller-browser action-value-range-type-Headers回读、五次完整Compile、ServerMaxHeaderBytes=-1原HTTP500无data/同表单16384明确恢复通过；46schema对象/22表42行3BLOB及独立状态保全，四Save仅目标三列各+1。新XHTTP/原入站-上游组件、28旧入口双向Submit-noop/两guard/原Save失败、TS与正常build通过；完整原件和准备/polling限制取 docs/pm/PM16/workers/outbound-vless-xhttp-form.md#实际实现材料与-pm-独立验收，不增Core/VM/Push网络证明。 普通VLESS#2089已由PM独立审完整spec/固定Reference/diff/provider-consumer/最终五源，以派工前不同Redwood XHTTP/Cedar gRPC封存input/full literal oracle和新DB-key亲跑正常production embedded SPA：十actual action/value控件Submit/Save、同DB-key新Controller/browser全控件回读、五阶段完整十二字段Compile全部通过；baseline=unsaved、saved=reopened=recovered，原encryption空值HTTP500/INTERNAL_ERROR无data、明确修复完整恢复。46schema对象/22表/42行/BLOB、纯操作/启动退出及独立非零状态保全，四Save仅目标document/version/time各+1；定向Keep-Set-Unset/空白-empty/presence/lossless/shape、27旧入口双向Submit含no-op/两REALITY guard/原Save失败与失效seam/旧RAW和普通上游组件/typecheck/正常build通过。最终材料仅补已有XHTTP false/0精确audit映射，PM跑最终hash；原Worker已执行manifest保留。normal polling保启用、invalid-key/sentinel隔离与零连接、两Controller exit0分列；local词法/typed规范化/renderer omitempty/网络含义分开。完整材料与PM独立亲验取 docs/pm/PM16/workers/outbound-vless-reality-form.md#pm-独立审查与生产亲验，旧Core/renderer按未变版本复用，无新网络矩阵。 普通VLESS#2087已由PM独立审完整spec/固定Reference/产品diff/provider-consumer及五份可运行源，以派工前封存Orchid WS+TLS输入/完整literal oracle、新DB-key亲跑正常production embedded SPA：十三实际action/value/string-row控件Submit/Save、同DB-key新Controller/newbrowser全13实际控件回读、五阶段完整十二字段Compile的config/json/三maps/warnings/精确finding/trace均通过。unsaved=baseline、saved=reopened=recovered；AllowInsecure=true原500/INTERNAL_ERROR无data及零写，显式false完整恢复、无自动pin/name。全46schema对象/22表/42行/BLOB、所有纯操作/启动退出零写，四Save仅目标Draft三列各version+1，内部身份/Binding/非零独立A-B水位贡献history/另Draft/applied/revision/Task保持。定向完整十三成员/Keep-Set-Unset/逐行空重复顺序-零行/折叠动作保输入/来源shape/Cancel-noop/lossless、26旧入口双向Submit含no-op/两REALITY guard、原Save失败/失效、HY2与普通上游组件/typecheck/normalbuild通过；HTTP模拟与production分列。正常polling启用，invalid SSH-key/sentinel隔离/零连接和两Controller退出0/端口释放已核。PM额外断言按原generic API error及typed inactive-null合同纠正，原script/log保留，产品/input/封存oracle/production原件未变。完整可运行材料、独立结果和local/typed/renderer/网络限制只取 docs/pm/PM16/workers/outbound-vless-tls-form.md#pm-独立审查与生产亲验；旧#2081/#2083/#2085/#1936按未变版本复用，无Core/VM/Push新证明。 普通VLESS#2085由PM16独立审完整spec/diff/provider-consumer及最小材料，以派工前sealed Iris WS+gRPC双目标/新DB-key/完整literal config与三identity maps oracle亲跑正常production embedded SPA：十三实际控件Submit、未Save完整Compile旧值、原Save、同库新Controller/newbrowser十三action/inputValue/Headers回读、完整十二字段Compile通过；原六字段Unset encryption真实500无data/显式Set恢复保持十三字段。baseline/unsaved完整同值，saved/reopened/recovered完整同值；WS max uint32/Headers/true、gRPC int32最小负timeout/最大正health/负window/false-true及renderer-only归零、完整config/json/API/policy/routing/stats/内部凭据、三maps/精确trace和两个原不可达finding符合独立oracle。全46schema对象/22表/42行含BLOB、全部纯操作/重开/退出保值，四Save仅目标Draft三列各version+1；身份Binding/非零独立A-B/usage-watermark-history/applied/revision/task/另Node保持。Worker不同literal双目标材料亦通过；定向十三字段/来源/保真/Cancel-noop和公共25旧入口双向Submit含no-op/两REALITY生成guard、原Save失败/重读/恢复/Node/API、受影响组件/TS/normalbuild通过。完整原件与限制 docs/pm/PM16/workers/outbound-vless-ws-grpc-form.md#pm-独立审查与生产亲验；#2083旧六字段证明按其原任务复用。未改#2081 backend/Core网络按版本复用，无VM/Push或全部参数网络效果新声称。 公共两协议五字段/范围/隐藏密码/Keep-Set-Unset/presence/token/Cancel-noop/坏shape/目标文本pending隔离；真实XrayPage全部原新表单双向Submit含no-op失效及原Save/重读/恢复/Node/API，受影响XHTTP/typecheck/正常build通过。PM独立正常embedded SPA/14 migrations/新SQLite两协议五控件原Save、同DB/key新进程新浏览器十实际输入回读/Compile，成对/空认证与真实认证失败纠正、全表边界通过；预备材料/polling/key/sentinel限制见 docs/pm/PM16/workers/outbound-proxy-form.md#pm-独立验收与交付。 #1905公共完整nested presence/int32-uint32精确/稳定noises/取消no-op/坏shape、真实页面全部九原新表单双向Submit含no-op与pending/Save失败/重读恢复/NodeAPI及异步生成失效、原Proxy-XHTTP/typecheck/正常build通过；PM独立正常embedded SPA/14migrations/新SQLite全字段Save、同DB-key新Controller新浏览器22实际控件回读/Compile、none-http及Blackhole原HTTP500同表单纠正通过；Cancel/no-op/Submit/回读/Compile全表schema零写、Save仅目标Draft，原字段/final_rules/身份BindingA-B/非零账本历史保持。normalpolling/预备输入/无效key隔离和local词法与typedDB/renderer规范化限制明示，精确结果取outbound-direct-form任务#pm-独立验收与交付及#1905。 #2101 Direct完整nested/list/presence、空未知/精确uint32-int32/稳定规则-port行/父动作/Cancel-no-op与原Page本题最小Submit-key-两guard/Save失败保输入，PM亲跑组件/typecheck/正常production build通过。Worker已交五份可运行必要sources，PM亲审spec-diff-provider/source/输入断言后以派前不同Birch-Fir input/full12字段literal、新DB-key正常embeddedSPA独立通过两完整规则全部成员/有序Add-Remove、unsaved=baseline/原Save/三个新PID-profile全实际控件回读/七次完整Compile及Use空列表local []/Save-omitempty；全Document/46schema-22表-42行-3BLOB核对，身份Binding/独立非零A-B-账本-Task-revision-history保持，两Save只目标三列各+1、纯操作零写。实际原件和normalpolling准备隔离限制取 docs/pm/PM16/workers/outbound-freedom-final-rules-form.md#pm-独立验收与交付；旧#1905证明不重跑，Compile不推Core-VM-网络-Push/applied。 #1911公共全部字段/稳定列表/presence/token/隐藏secret/取消no-op/坏shape、十旧+WireGuard共十一表单双向失效及原Save失败/NodeAPI/pending/重读恢复/旧生成隔离、typecheck/正常build通过；PM独立production embedded SPA/14migrations/新SQLite五组全部输入Save→同DB-key新Controller新profile十一实际inputValue回读→Compile/一次空endpoint原失败同表单纠正通过。31全表schema快照证读/Submit/Compile零写、三Save仅目标Draft，其他NodeDraft/协议arm/身份BindingA-B/非零账本历史保持；normal polling/预备invalid-key隔离/typed规范化与完整材料取 docs/pm/PM16/workers/outbound-wireguard-form.md#pm-独立验收与交付，不计Core/WARP/隧道或重跑旧矩阵。 #1920定向公共四成员/presence/精确token/隐藏secret/取消no-op/坏shape、十一原加本题共十二表单双向no-op失效/原生成隔离、typecheck/build；PM亲验要求是正常production embedded SPA/SQLite四实际控件Save→同DB-key新进程新浏览器四实际控件回读→Compile、timeout1失败显式纠正、完整未改写Compiled.JSON官方Core上游marker/错Auth负控及全表纯读/仅目标Draft保存边界。材料/前提/限制与实际结果取 docs/pm/PM06/workers/outbound-hysteria-auth.md，PM独立亲验全部上述最小要求通过：14 migrations/14表14次pure、4Save仅目标Draft、4实际inputValue同DB/key新进程新profile回读、timeout1失败纠正、未改写官方Core受认证上游marker/错Auth新连接404；十二表单失效为HTTP模拟公共组件。精确前提与本地compiled Core消费边界取本题独立验收。 #1922公共十三字段/Keep-Set-Unset/逐行空重复顺序/Cancel-noop/presence/token/相关shape、十三原新表单no-op双向失效/原生成guard及typecheck/正常production build通过；PM独立完整diff/真实链/source输入断言审查、正常embedded SPA/14 migrations/新SQLite十三实际控件Save→同DB-key新Controller新profile十三控件inputValue/行值回读→Compile/共同与客户端原键/side-filter、AllowInsecure真失败显式false恢复通过。全schema/14表16次纯操作零写、5Save仅目标Draft且版本逐次+1，原server-only/endpointAuthtimeout/FinalMask/身份BindingA-B/非零账本历史保持。完整未改写Compiled.JSON官方Core正确叶pin新连接marker、仅同表单错pin新Core新连接证书拒绝/无marker/仅pin差异通过。准备及本地compiled Core消费限制取 docs/pm/PM16/workers/outbound-hysteria-tls-form.md#pm-独立验收与交付；不重跑旧Auth/SQL500/入站TLS/SSH/VM或全部高级TLS运行矩阵。 #1924最小证明已通过：nested/全字段/任意JSON-精确数值-presence/稳定列表/Cancel-noop/shape/十四表单双向失效、typecheck/正常build及实际受影响公共组件；PM独立完整diff/真实链/source输入断言审查及自身正常production embedded SPA/生产migrations/新SQLite全控件Save→同DB-key新Controller新profile实际全输入回读→精准Compile/一次原validator失败显式修正。全表schema纯操作零写，每Save仅目标Draft Document/version/time+1，原created_at/applied/其他NodeDraft/身份BindingA-B非零账本历史保持；准备/normalpolling无效key-sentinel/限制与实际结果取 docs/pm/PM16/workers/outbound-hysteria-finalmask-form.md。PM已亲跑新树run/pm-01默认正常build/14migrations/新SQLite，41实际输入回读、14pure全表零写、3Save仅目标Draft且每次+1通过；新出站/原入站FinalMask及十四表单工作区组件、typecheck均PASS。HTTP模拟与生产分开，不重跑旧网络矩阵。 #1926最小要求：两出站同级正确写回/完整20-HE4-custom6-XFF/type/presence/token/稳定行/Cancel-noop/相关shape及十五表单双向失效、typecheck/normalbuild/实际受影响公共组件；PM独立完整diff/provider-consumer/材料输入断言并在自身normalproduction嵌入SPA/生产migrations/新SQLite亲跑两目标全实际控件Save→同DB-key新Controller新profile全控件inputValue回读→原Compile、TFO bool-number/精确uint64/原HE0仅输出1-4及一次enum失败显式纠正。全schema/表纯操作零写、每Save仅目标Draft Document/version/time+1，其他协议arm/内部service身份/BindingA-B非零账本历史保持；材料与实际结果取 docs/pm/PM16/workers/outbound-sockopt-form.md。 PM独立亲验结果：完整diff/provider-consumer/八source实际输入断言已审，normalproduction embedded SPA/14migrations/新SQLite两目标全172实际控件Save/同DB-key新Controller新profile回读/原Compile通过，TFO bool-number/最大uint64/HE0仅输出1-4及一次原enum失败显式同表单恢复通过。16浏览器pure+2shutdown全schema14表零写，3Save仅目标Draft/version/time每次+1；其他arms/internalservice身份/BindingA-B非零账本history/compiled maps-trace保持。typecheck/normalbuild与出入站Sockopt/XHTTP/十五表单工作区组件通过，HTTP模拟与production分列；精确输入/隔离/typed规范化限制取该任务#pm-独立验收与交付。 #2103 PM已亲审spec/provider-consumer/最终diff/随交五source，以派前不同Juniper/Hazel完整十二字段literal亲跑freshDB-key正常embeddedSPA：全部20/HE4/custom6/XFF实际控件Submit/unsaved旧Compile/Save/同DB-key新PID-profile全回读、七次完整Compile全等，精确uint64=9007199254741217、HE零值默认仅输出/明确Unset、原HTTP500无data及同表单显式合法恢复通过；同非法DB原CompileFrozen私有cause/零Frozen纯读补证。四Save仅目标三列+1，17pure及重开全46schema/22表/42行/3BLOB、完整Document/身份/Binding/非零独立A-B/ledger/history/applied保持。定向Go/出入站Sockopt/下载/原Page key-noop双向失效/两guard/Save失败/TS/normalbuild通过；完整原件、随交入口与限制取 docs/pm/PM06/workers/freedom-sockopt.md#pm-独立验收与产品收口。 #1930 PM独立完整diff/原provider-consumer/八source输入断言审查与一次normalembedded SPA/14migrations/新SQLite亲验通过：七目标四字段共同Save→同DB-key新Controller新profile28实际值及35动作inputValue回读→七tag顶层mux原Compile；bool两态/int16正负零完整边界/三policy及空仅输出reject/disabled保成员，原非法policyHTTP500无产物同表单显式纠正恢复。36pure+2shutdown全schema14表零写，3Save仅目标Draft/version/time每次+1，其他arms/顺序/内部身份/Binding/独立A-B政策/两Client非零账本历史/完整maps-trace保持。typecheck/normalbuild/受影响公共组件通过；presence-token/Cancel-noop/shape、十六表单双向失效/两旧生成等使用HTTP模拟。实际准备输入/local-typed-renderer限制及全部材料取 docs/pm/PM16/workers/outbound-mux-form.md#pm-独立验收与交付，不计协议flow运行兼容或网络效果。 #1936已接表单且PM独立亲验通过：12 browser pure+2shutdown全schema14表零写，3Save仅目标Draft且version每次+1；九字段正确层级/已有目标/Keep-Set-Unset/presence-token/Cancel-noop/相关shape及无internal service凭据新入口，十六旧表单加本题共十七表单双向no-op失效/原两生成guard；HTTP模拟与production分列。typecheck/normalbuild/实际受影响组件、PM独立完整diff/source输入断言/真实链审查，normal production embedded SPA/生产migrations/新SQLite九实际控件Save→同DB-key新Controller新profile全九inputValue→原Compile/空encryption真实失败显式纠正，纯操作全schema-table零写/每Save仅目标Draft Document-version-time且+1、内部身份BindingA-B非零账本历史与其他compiled-maps-trace保持。实际结果/准备及typed-local-renderer限制取 docs/pm/PM16/workers/outbound-vless-connection-form.md#pm-独立验收与交付，不计Core网络/Push部署。 #2107已由PM独立审spec/diff/provider/五源输入断言并以派前不同Oak XHTTP+TLS全45值与Ash RAW+none/Beech WS+TLS/Cedar gRPC+REALITY精简值、新DB-key正常production亲跑通过：原Submit/未Save旧Compile/四Save仅目标三列+1、新PID-profile全actual回读及六次完整12字段严格type逐值全等；TCP Unset/own settings:null、原congestion500无data和显式恢复、全46schema22表42行3BLOB pure及重开零写、内部HY2-download身份/非零独立A-B/history保全。原组件及Page31入口互逆Submit-noop/两guard/Save失败local、正常build/typecheck通过；旧null预期及源码r2修订保留。精确原件/限制/生命周期只取docs/pm/PM16/workers/outbound-vless-upstream-finalmask-form.md#pm-独立验收与产品收口及唯一PR2108；旧#1940/#1924未变原证据保持。 #1942公共组件七已有目标/共同层两字段原string-optional presence-token/Cancel-noop/相关shape/tag无Unset、十八原新表单双向no-op失效和两原生成guard；typecheck/normalproduction build/实际受影响组件。PM独立完整diff/provider/source实际输入断言审查，正常embedded SPA/现migrations/新SQLite/持久key七目标两字段Save→同DB-key新Controller新profile14实际inputValue→按ID/新tag原Compile、default_outbound_id不改/最小路由新tag，重复tag原失败同表单显式纠正；pure全schema-table零写、每Save仅目标Draft Document-version-time且+1、身份Binding/internalservice/非零A-B账本history保持，允许排序/fingerprint/trace派生差异。精确结果/准备/local-typed-renderer限制取 docs/pm/PM16/workers/outbound-basic-form.md#pm-独立验收与交付。 PM本人normalproduction亲跑已通过：14实际控件回读/稳定ID新tag路由/排序变化与实际trace/原duplicate失败显式纠正；25browser pure+2shutdown全schema14表零写、3Save仅目标Draft/version/time各+1，所有其他表行/身份Binding/非零A-B历史/applied保持。十八表单no-op/两生成guard及Save失败为HTTP模拟，typecheck/normalbuild/受影响组件通过。 #1946公共空/已有数组真实六新增最小shape/Cancel/ID唯一稳定/lossless与十九入口互相失效/两原guard、typecheck/normalbuild/两相关组件通过。PM独立完整diff/provider/六source实际输入断言并在本人正常production/14migrations/新SQLite亲跑六UI新增经现协议TLS控件→5原Save→同DB-key新Controller/newprofile六ID-tag-protocol/16实际inputValue→完整Compile一致，显式新HTTP ID路由及duplicate valid=false/HTTP500零产物经同表单显式纠正恢复。38browser pure+2shutdown全schema14表零写，每Save仅目标Document-version-time且+1；原VLESS全arm/internalservice/Clients四Binding/独立非零A-B历史/applied/Task/revision/其他Draft及完整其他compiled/maps/trace按稳定ID与合法派生变化保持。原模拟HTTP失效/Save失败与production分列，source/实际输入结果/准备和local-typed-renderer限制取 docs/pm/PM16/workers/outbound-create-form.md#pm-独立验收与交付。 #2099 PM已独立审完整spec/provider-consumer/固定Reference/最终产品与五源，以派工前不同Maple input/四阶段完整十二字段literal（两SHA不变）、新DB-key正常embedded SPA亲跑：原Basic gRPC+TLS/common同Submit→现表单→未Save旧Compile→Save保download/原500无data且cause-path准确→仅返回XHTTP保TLS/现表单补齐和现下载明确Unset→Save/newPID-profile实际Basic/XHTTP/TLS/下载缺席→单transport gRPC保TLS→单security REALITY保gRPC→Save/newPID-profile实际Basic/gRPC/REALITY，全8成功完整config/json/三maps/warnings/validation/trace与4literal全等。3新PID/profile、23pure及启停全表schema零写，PM独立25对snapshot/全文Document允许差异；46schema/22表42行3BLOB/身份Binding/internal/非零独立A-Bhistory/applied保全，4能力Save+1准备Save仅目标三列各+1。Basic四transport/三security/来源坏shape/noop/token/下载、30旧入口双向Submit/noop/两guard/Save失败、完整Page/TS/正常build通过；组件HTTP模拟与production分列。所有原件/只读probe一次cause日志解析纠正及不变preseal取docs/pm/PM16/workers/outbound-combination-form.md#pm-独立验收与交付；未重验旧字段/Core网络/VM/Push矩阵。 #2111 PM已全面独立审完整spec/provider/Reference/diff及Worker六caller source/三作者和实际封存，以派前本人不同Rowan-Maple-Alder-Linden原input/四完整typed Document/三完整12字段literal、新DB与本人原新key正常production首次亲跑通过，预期零修订。四成功仅原Copy；rich XHTTP含完整download/advanced与其他arms，副本address/Path现控件独立编辑、源临时编辑显式恢复、全local独立保全；sameDB-key三ControllerPID/profile四ID-tag/六连接/matching-security52成员组与rich mark-大uint64HE/六XMUX/四Mux/FinalMask own-null/下载原控件真实回读。六次完整12字段response/config-json/maps-warnings-validation-trace严格key/type/value/顺序/大整数对原literal全等；原入站明确outbound-6后新tag路由，一次duplicate原Validate false/Compile500无data/code-request_id-local保留与原Basic恢复闭合。31pure及启停全46schema/22表44行3BLOB零写，四Save仅目标三列各+1，原身份Binding/非零独立A-B水位history/内部-HY2-download/Task-revision-applied/other-emptyNode全保全。Copy组件/普通Page27 reciprocal-noop-两guard/旧六Page20/fullPage/TS-normalbuild通过。完整source-原seal-HTTP-控件-DB-cleanup及限制取 docs/pm/PM16/workers/outbound-vless-copy-form.md#pm-独立验收与产品收口；local词法/typed规范化/renderer方向-default-省略/网络分列，不重跑旧全字段/Core网络，旧#2107own-null-r2与#2109seal/六Sockopt零修订复用。 原时点#1957 已由PM独立审完整diff/真实provider-consumer/七source实际输入与独立expected，并本人normalproduction embedded SPA/十四migrations/新SQLite-key亲跑六实际UI复制→原表单独立编辑→原Save→同DB-key新Controller-browser六ID-tag-protocol及每类代表控件回读→完整原Compile/明确HTTP副本ID路由；一次duplicate原false/Compile500无产物经原Basic纠正恢复。28pure+2shutdown全schema/十四表零写，4Save仅目标三列/version+1，真实身份Binding/VLESSinternal/非零独立A-B历史与全部其他行保持；公共六源保真/二十原入口双向失效含no-op/两guard/Save失败保local及typecheck正常build通过。准备/local-typed-renderer/HTTP模拟与唯一source/必要actual结果取 docs/pm/PM16/workers/outbound-copy-form.md#pm-独立验收与交付；未重验旧全字段/网络矩阵，无债。 原#1965历史六Copy原证明见 docs/pm/PM15/workers/cross-node-outbound-copy.md；当前#2117四ordinary saved-source实际Copy/三不同ID映射、source未保存local、原六连接与代表matching/advanced/download控件、独立Save/同DB-key新PID-profile/full12与显式ID路由、新下载失败保参数/dangling冲突及写后SQL全库rollback，PM派前不同seal零修订/新DB-key首次正常生产亲验及focused检查已通过，具体证据见 docs/pm/PM15/workers/cross-node-vless-outbound-copy.md；不重验旧矩阵。 #1999 PM已独立完整fixed diff/真实provider-consumer/九source/两完整不同新literal和预先oracle输入断言审查，正常embeddedSPA/freshSQLite-key亲跑取消/四typed引用阻止并给实际位置→原Basic-Sockopt明确转保留出口→六逐对象单删→未Save完整Compile旧→原Save实际inbounds-outbounds且目标三列/version2→3→同DB-key新Controller-browser六幸存原控件/两P0身份显式路由回读→三份完整12字段Compile与独立literal oracle全字段相等。29浏览器pure+两启动跨度+两shutdown全schema15表所有行与三个非零snapshot保持，仅一Save目标三列+1，其他Node/身份Binding/独立非零A-B政策账本水位/applied-revision-Task保持。公共六候选/显式目标/单独确认/Cancel/精确ID-tag路径/自引用/所选重复与必要shape/lossless完整幸存token、23相关入口no-op双向失效/两生成guard和Save失败local/code/request_id分别核，组件/Page/TS/normalbuild通过；受影响Copy/combination公共mode复用。HTTP模拟/local词法/原typed规范化/renderer排序省略与运行分列，原polling保留，不重验旧accepted/全仓Go/SQLfault/Core网络-Push，无产品材料债。完整材料与PM独立验收只取 docs/pm/PM16/workers/outbound-delete-form.md#pm-独立验收与交付，C13-F03未接Go service保持。 #2093要求两实际表单全部十叶、多键多值headers/path顺序，Cancel/Keep/no-op/Set、原Submit/Save/新PID-profile全部实际控件回读/完整12字段Compile、原type失败/同表单明确恢复、全schema/table/BLOB保全；PM预封不同input/wire/full oracle与新DB-key亲验，定向旧入口/两guard/Save失败/TS/normalbuild及pinned Core配置消费，结果取docs/pm/PM06/workers/raw-transport-fields.md #2093 PM不同预封input/full12字段literal、新DB-key正常生产20叶/6对象Save-新PID/profile-全Compile及真实type失败恢复、固定Core配置检查已独立通过；详见docs/pm/PM06/workers/raw-transport-fields.md#实际实现材料与-pm-独立验收。 #2105本consumer三协议全20/HE4/custom6/XFF/精确uint64及present-zero HE、旧保存/zero/真实helper错误消费与Blackhole不扩；最小shared key/no-op双向失效/两guard/Save失败local保持、typecheck/normalbuild。PM派前不同三目标input/full12字段literal，正常freshDB-key原完整控件Submit/未Save旧Compile/Save/新PID-profile全actual回读/全Compile/HE Unset/原500及合法恢复、whole Document/全库schema表行BLOB/非零A-B历史保全，由PM独立亲跑判断，实际结果与限制取 docs/pm/PM06/workers/dialing-sockopt.md#pm-独立验收与产品收口；旧#1926/#2103原实证保持，PM已用派前不同Cypress/Sycamore/Willow完整12字段literal、新DB-key正常production独立亲验通过：三全表单Submit/Save、新PID-profile94个value控件回读、七次全Compile/HE Unset/原500零Frozen私有cause与显式恢复；19pure零写、四Save仅目标三列各+1、全46schema/22表42行3BLOB及原身份独立非零A-B/history保持；本题Go/Web/key-noop两guard失败Save/TS正常build通过，旧证明不重跑。 #2113 PM已独立审完整spec/原provider/固定Reference、八行helper/两定向测试与六份caller source及Worker独立作者/原失败修订依据，以派前本人不同Hazel/Ash/Cedar原input/三完整Document/两十二字段literal及新DB-key正常embeddedSPA首次亲跑通过，预期零修订。实际Delete引用阻止/Cancel零localHTTP-DB→原下载Sockopt明确改保留tag/原Submit→空选择重新选目标/独立最终确认单删→未Save全Compile仍baseline→原Save仅outbounds/目标三列version+1→同DB-key两新PID-profile实际download与保留Freedom控件/全部VLESS及已删排除→三次完整十二字段config-json/maps/validation/trace严格全等。七pure及启停全46schema/22表/44行/3BLOB保全，唯一Save三列2→3；全部原身份Binding/独立非零A-B水位贡献history/Task-revision-applied/otherNode/key保持。组件/必要Page/TS-normalbuild通过，未重复旧矩阵；全材料/PM独立验收与准备local-typed-renderer-polling限制取 docs/pm/PM16/workers/outbound-download-delete-guard.md#pm-独立验收与产品收口。 |
| Paths | web/src/features/xray/OutboundProxyEditor.tsx;web/src/features/xray/outboundProxyFields.ts;web/src/features/xray/xhttpFields.ts;web/src/features/xray/InboundXMUXFields.tsx;web/tests/OutboundProxyEditor.component.test.mjs;web/package.json;web/src/features/xray/OutboundDirectEditor.tsx;web/src/features/xray/outboundDirectFields.ts;web/tests/OutboundDirectEditor.component.test.mjs;web/src/features/xray/OutboundWireGuardEditor.tsx;web/src/features/xray/outboundWireGuardFields.ts;web/tests/OutboundWireGuardEditor.component.test.mjs;web/src/features/xray/OutboundHysteriaEditor.tsx;web/src/features/xray/outboundHysteriaFields.ts;web/src/api/types.ts;web/tests/OutboundHysteriaEditor.component.test.mjs;web/src/features/xray/OutboundHysteriaTLSEditor.tsx;web/src/features/xray/outboundHysteriaTLSFields.ts;web/tests/OutboundHysteriaTLSEditor.component.test.mjs;web/src/features/xray/OutboundHysteriaFinalMaskEditor.tsx;web/src/features/xray/outboundHysteriaFinalMaskFields.ts;web/tests/OutboundHysteriaFinalMaskEditor.component.test.mjs;web/src/features/xray/OutboundSockoptEditor.tsx;web/src/features/xray/outboundSockoptFields.ts;web/src/features/xray/SockoptFields.tsx;web/src/features/xray/sockoptFields.ts;web/tests/OutboundSockoptEditor.component.test.mjs;web/src/features/xray/OutboundMuxEditor.tsx;web/src/features/xray/outboundMuxFields.ts;web/tests/OutboundMuxEditor.component.test.mjs;web/src/features/xray/OutboundVLESSConnectionEditor.tsx;web/src/features/xray/outboundVLESSConnectionFields.ts;web/tests/OutboundVLESSConnectionEditor.component.test.mjs;web/src/features/xray/OutboundBasicEditor.tsx;web/src/features/xray/outboundBasicFields.ts;web/tests/OutboundBasicEditor.component.test.mjs;web/src/features/xray/OutboundCreateEditor.tsx;web/src/features/xray/outboundCreateFields.ts;web/tests/OutboundCreateEditor.component.test.mjs;web/src/features/xray/OutboundCopyEditor.tsx;web/src/features/xray/outboundCopyFields.ts;web/tests/OutboundCopyEditor.component.test.mjs;web/src/features/xray/CrossNodeOutboundCopyEditor.tsx;web/src/pages/XrayPage.tsx;web/src/api/ApiClient.ts;web/src/api/restApiClient.ts;web/src/api/unavailableApiClient.ts;web/src/api/mockApiClient.ts;web/src/api/index.ts;web/tests/restApiClient.contract.test.mjs;web/tests/CrossNodeOutboundCopyEditor.component.test.mjs;web/tests/XrayPage.component.test.mjs;web/src/features/xray/OutboundDeleteEditor.tsx;web/src/features/xray/outboundDeleteFields.ts;web/tests/OutboundDeleteEditor.component.test.mjs;docs/pm/PM16/workers/outbound-delete-form.md;web/src/features/xray/OutboundVLESSUpstreamEditor.tsx;web/src/features/xray/outboundVLESSUpstreamFields.ts;web/tests/OutboundVLESSUpstreamEditor.component.test.mjs;docs/pm/PM16/workers/outbound-vless-upstream-form.md;web/src/features/xray/OutboundVLESSTransportEditor.tsx;web/src/features/xray/outboundVLESSTransportFields.ts;web/tests/OutboundVLESSTransportEditor.component.test.mjs;docs/pm/PM16/workers/outbound-vless-ws-grpc-form.md;web/src/features/xray/OutboundVLESSTLSEditor.tsx;web/src/features/xray/outboundVLESSTLSFields.ts;web/tests/OutboundVLESSTLSEditor.component.test.mjs;web/src/features/xray/OutboundVLESSRealityEditor.tsx;web/src/features/xray/outboundVLESSRealityFields.ts;web/tests/OutboundVLESSRealityEditor.component.test.mjs;web/src/features/xray/OutboundVLESSXHTTPEditor.tsx;web/src/features/xray/outboundVLESSXHTTPFields.ts;web/tests/OutboundVLESSXHTTPEditor.component.test.mjs ;web/src/features/xray/rawTransportFields.ts ;web/src/features/xray/RawTransportFields.tsx ;web/src/features/xray/OutboundVLESSRawEditor.tsx;web/src/features/xray/OutboundVLESSXHTTPDownloadFields.tsx;web/src/features/xray/outboundVLESSXHTTPDownloadFields.ts;docs/pm/PM06/workers/xhttp-download-settings.md;docs/pm/PM16/workers/outbound-combination-form.md;web/src/features/xray/OutboundFreedomFinalRulesFields.tsx;web/src/features/xray/outboundFreedomFinalRulesFields.ts;docs/pm/PM16/workers/outbound-freedom-final-rules-form.md;docs/pm/PM06/workers/freedom-sockopt.md;docs/pm/PM06/workers/dialing-sockopt.md;docs/pm/PM16/workers/outbound-vless-upstream-finalmask-form.md;docs/pm/PM16/workers/outbound-vless-create-form.md;docs/pm/PM16/workers/outbound-vless-copy-form.md;docs/pm/PM16/workers/outbound-download-delete-guard.md;docs/pm/PM16/workers/outbound-vless-delete-form.md;docs/pm/PM15/workers/cross-node-vless-outbound-copy.md |
| Worker task | docs/pm/PM16/workers/outbound-vless-delete-form.md |
| Active worker task | docs/pm/PM15/workers/cross-node-vless-outbound-copy.md |


## C29-F07 — `AdvancedStreamEditor()`

| Field | Current contract |
|---|---|
| Owner | PM16 / Web Application & Operations UI |
| Kind / points | ui / 2 |
| Responsibility | #2095 最小复用原XHTTPField/XMUX/FinalMask list-QUIC及Sockopt纯值controls，原wrapper接口/behavior保持；下载方向单独提示，永久owner及原复用边保持。 #2091新增普通VLESS/XHTTP出站XMUX六字段consumer，复用同一控件及原state语义，仅出站方向提示区别；完整合同 docs/pm/PM16/workers/outbound-vless-xhttp-form.md。 常用字段 + 折叠高级字段。 #1861已有VLESS/XHTTP原唯一同级XMUX六字段折叠子表单由C29-F05组织；#1898已接已有VLESS/Hysteria2完整Sockopt20/HE4/custom6，同local由C29-F04直接组织，完整实现及PM独立正常生产保存/重开实际回读/Compile亲验通过。 #1900已接已有两P0同级FinalMask完整TCP/UDP type+opaque settings JSON有序列表与QUIC14/typed UDP Hop，由C29-F04直接组织；PM独立正常生产全控件Save/同库新页面实际回读/Compile及validator失败恢复通过。settings内部专用表单及除本已交XMUX子集外的其余出站advanced/Profile仍后继。 |
| Input | #2095 C29-F06传下载自己的XHTTP27/独立XMUX6、Sockopt20/HE/custom/XFF、FinalMask ordered masks/QUIC/hop原值及controlled edits，纯值接口，不伪造protocol/id；docs/pm/PM06/workers/xhttp-download-settings.md。 #2091新增C29-F06传当前选定已有普通VLESS/XHTTP出站的唯一同级outbounds[].xmux对象/absent/null和独立六字段edit，五string与signed int64保持原表示，全部默认Keep。 sockopt/finalmask/xmux；本XMUX子集由C29-F05传当前选定已有入站xmux对象/absent/null及独立字段edit，maxConcurrency/maxConnections/cMaxReuseTimes/hMaxRequestTimes/hMaxReusableSecs保持string，hKeepAlivePeriod为精确signed int64；每字段Keep/Set/Unset。 #1898 C29-F04当前local texts.inbounds与明确已有两P0目标；同级sockopt完整20字段、happyEyeballs4及customSockopt6 string成员列表，signed int32/TFO bool或有限JSON number/HE uint64与uint32/有序string[]；精确键及表示见PM16 inbound-sockopt-form。 #1900 C29-F04 当前 local texts.inbounds、明确已有 VLESS/Hysteria2 目标和同级 final_mask；TCP/UDP 有序 type string+可选任意 opaque settings JSON，QUIC14 原键及 nested udpHop.ports.range uint32 endpoints/interval int32 endpoints、四 uint64 windows与 signed int64 time/streams，presence/精确整数/只读身份和全部键见 docs/pm/PM16/workers/inbound-finalmask-form.md。 |
| Output | #2095 仅value/edits返回父下载子表单，父沿原Submit/local/Save链；无独立HTTP/持久/编译或第二typed来源。 #2091新增只把XMUX六成员明确edit回C29-F06，随同目标vless.transport.XHTTP的27成员提交原outbounds文本；无直接HTTP/持久/Compile/Push，不造nested typed第二来源。 UI；本子集只将明确成员edit回传C29-F05，随同原inbounds文本局部提交，不直接HTTP/Save/Compile/Push，不造transport.XHTTP.xmux。 #1898仅选定目标Sockopt明确差异的lossless inbounds文本回C29-F04原editGroup，取消/no-op原文不变；没有HTTP/Save/Compile/Push直接调用。 #1900 仅所选 FinalMask 明确差异的 lossless inbounds 文本回 C29-F04 原 editGroup；Cancel/no-op 保原文，原 Submit/local→Save→同库新进程新页面实际控件回读→Compile 分工保持，表单无直接 HTTP/持久/应用调用。 |
| Caller / actor | React router/user interaction;C29-F05 component (本XMUX子集);C29-F04 component (Sockopt/FinalMask子集);C29-F06 component (普通VLESS/XHTTP同级XMUX六字段 #2091) |
| Calls | — |
| State / side effect | #2095 下载advanced presence与原Keep-Use-Unset/叶Keep-Set-Unset、lossless numbers/map/order一致；Sockopt值与业务reader分开，旧表单default/no-op/失效保持，不联清字段/自动继承/seed/第二key。 #2091新增出站consumer完全沿原XMUX Keep/Set/Unset/presence/互斥与父表单shared-key失效语义；absent/null只明确Set成员建对象、Unset只删键、不联清另一限额/seed/default/enableXmux。客户端连接池在出站只声明本题保存和输出，不以配置证明网络池效果；原入站仅保存输出方向和其他advanced合同不变。 只维护UI/query状态，真实业务状态由API返回。 本XMUX只显示/编辑原同级字段，默认Keep保所有值/presence和原互斥错误；Set不清另一个限额或预填其他成员，absent/null仅明确Set成员才建对象；Unset仅删除选中键，不剪整个对象。不新增enableXmux/default/额外来源或XMUX业务validator；折叠不清值，父表单目标/pending失效。客户端连接池字段在本入站只存储/输出，不宣称服务器runtime消费。 #1898 Sockopt/HE Keep-Use-Unset保absent/null/{}，custom Keep-Use-Unset/Add空对象/Remove选中项，各scalar及六成员Keep-Set-Unset、稳定行与有序字符串保空重复/token；HE uint64用BigInt/LosslessNumber，TFO明确bool-number允许负小数指数，原provider判断业务上界。HE absent不实例化、present0仅原renderer输出1/4不回写；动作类型折叠不清值、坏对象列表保JSON不修复。Submit仅改所选同级Sockopt、清旧preview/Diff，原local/任一表单no-op提交/目标NodeAPI/pending/Save重读恢复失效旧编辑。local词法与typedDB零值/unknown剔除/TFO float64规范化分开，无自动Save/Apply/扫描。 #1900 同级 FinalMask/quicParams/udpHop/ports/interval Keep-Use-Unset，TCP/UDP/range Keep-Use-Unset/Add空对象/Remove选中项，成员 Keep-Set-Unset仅写明确差异；稳定行保空重复顺序及原unknown/presence/精确number token。settings Set只做lossless JSON语法检查，接受任意JSON类型，不解释/trim/迁移或随type清值；type string保原值，TCP4/UDP8仅既有提示。QUIC14全原字段，四uint64与signed int64、range uint32/interval int32精确Go范围仅输入表示检查，原validator判断业务；不用字符串range/默认seed/新udphop type/extra flags。QUIC absent不实例化、对象Use只复用或建空对象，折叠/动作不清编辑，坏nested形状保JSON并阻止表单。Cancel/no-op保原文本，Submit只原editGroup清validation/preview/Diff；任一原表单含no-op Submit、相关文本/目标/Node/API/pending/Save重读恢复共用remount失效。local词法保真与原typedDB zero/nil/unknown剔除、renderer空TCP-UDP/nilQUIC省略分开；无自动Save/Push或第二配置源。 |
| Result / debug | 下载值和direction提示，typedDB/renderer/runtime分别说明，无新日志或业务validator。 Raw JSON 可见 |
| Minimal verification | #2095 受改Sockopt共享接口旧入出站、download实际接入/presence/list/数值、reciprocal Submit含no-op/两guard/Save失败最小检查，受改原入出站共享Sockopt/下载接入、reciprocal/两guard/Save失败与正常production独立亲验通过，结果取 docs/pm/PM06/workers/xhttp-download-settings.md。 #2091新增出站六实际XMUX控件/精确int64/Keep-Set-Unset/absent-null明确Set才建对象/不联清互斥与方向文案、原入站回归均通过；PM派工前不同Spruce/full literal、新DB-key亲跑全部27+6保存/新Controller-browser全实际控件回读/完整十二字段Compile及相关原失败恢复通过，完整证据取 docs/pm/PM16/workers/outbound-vless-xhttp-form.md#实际实现材料与-pm-独立验收；只证明保存输出，不计连接池网络效果。 本XMUX子集的六字段表达/精确int64/原string范围/absent-null-空-0/Keep-Set-Unset/折叠/同级唯一来源/不清互斥及父表单隔离公共交互通过；PM独立新生产新表单→原Save/重开/Compile/显式Push完整配置保唯一XMUX；仅存储输出，不计sockopt/finalmask/客户端池runtime。其他advanced按明确行为选最小证明，无固定测试数量或覆盖率。 #1898新增最小证明及PM独立正常生产表单Save/同库重开Compile按PM16 inbound-sockopt-form，PM独立正常embedded SPA/14migrations/SQLite两P0全字段Save/同DB新进程新页面实际控件回读/Compile亲验通过，Submit/Compile零写、Save仅Draft、原身份BindingA-B/历史保持；只证明新UI/持久/原编译消费，不声称平台调优/HE竞速或重复旧应用矩阵。 #1900 公共完整 ordered masks/任意 raw JSON/QUIC14/typed hop/presence/精确整数/稳定行/取消 no-op/shape/原失效，原 XrayPage/XHTTP/Sockopt/typecheck/正常 build通过；PM 独立正常 embedded SPA/14 migrations/新 SQLite 两 P0 全实际控件→原 Save→同 DB 同 key 新进程新页面全控件回读→Compile与真实 validator失败修正恢复通过。全表 Cancel/no-op/Submit/回读/Compile零写、Save仅Draft，原字段身份 BindingA-B/历史保持；normal polling/预备不可用key/sentinel限制与完整材料取 PM16 inbound-finalmask-form，不计 mask/QUIC/UDP Hop网络效果或重跑旧 SQL500/TLS/SSH/VM矩阵。 |
| Worker task | docs/pm/PM06/workers/xhttp-download-settings.md |
| Paths | web/src/features/xray/InboundXMUXFields.tsx;web/tests/InboundXHTTPEditor.component.test.mjs;web/src/features/xray/InboundSockoptEditor.tsx;web/src/features/xray/sockoptFields.ts;web/tests/InboundSockoptEditor.component.test.mjs;web/tests/XrayPage.component.test.mjs;web/src/features/xray/InboundFinalMaskEditor.tsx;web/src/features/xray/finalMaskFields.ts;web/src/features/xray/InboundFinalMaskLists.tsx;web/src/features/xray/InboundFinalMaskQUICFields.tsx;web/tests/InboundFinalMaskEditor.component.test.mjs;web/src/features/xray/OutboundVLESSXHTTPEditor.tsx;web/src/features/xray/outboundVLESSXHTTPFields.ts;web/tests/OutboundVLESSXHTTPEditor.component.test.mjs;web/src/features/xray/SockoptFields.tsx;web/src/features/xray/OutboundVLESSXHTTPDownloadFields.tsx;web/src/features/xray/outboundVLESSXHTTPDownloadFields.ts;docs/pm/PM06/workers/xhttp-download-settings.md |


## C29-F08 — ClientsPage() / ClientCyclePanel / ClientPolicyEditor explicit UTC cycles / ClientSyncPanel

| Field | Current contract |
|---|---|
| Owner | PM16 / Web Application & Operations UI |
| Kind / points | ui / 2 |
| Responsibility | 保真实创建/按ID读取身份和独立完整Binding；本目标新增全局B/明确启用/可空到期策略编辑/重读及本次F12逐Node事实。身份Update由#1833接入；全局Delete由#1835接入，独立解绑由#1852接通，既有Binding两字段局部编辑由#2218接通；其余Clients能力仍按原owner边界接续。 列表子集从同库真实集合发现/选择身份，保原创建/按ID/Binding/B。 本片在同一Clients目标展示真实B周期/历史与全部已入账节点贡献，持久同步执行状态无法由本读侧确认。 #1829新增显式Client B周期reset及本次Task consumer；不计完整C29-F08，该manual片不扩持久同步监控或Node A reset。 独立身份编辑保存不覆盖Binding/B编辑。 附属独立B观察区按#2016已实现并通过PM亲验，不计完整Clients或当前执行监控。 #2050/#2160沿同一原B编辑与独立持久周期读侧consumer提供明确fixed/daily/weekly/monthly，原完整Clients其余范围不据此完成。 ClientSyncPanel独立消费最近成功登记普通B尝试；编辑器局部receipt/自动周期/Node观察各保原生命周期，完整当前执行仍后继。 |
| Input | 用户显式六字段创建或精确ID GET；真实持久Node与已保存Draft入站、完整Binding及明确Enabled选择；见PM04 client-binding-workspace v1；已读全局身份下的独立B策略GET/PATCH quota_bytes/enabled/expires_at，Enabled初建必须用户明确选择。 本列表子集首次/显式刷新/创建成功读取全局列表；用户从ID/name/email行明确选实际ID，仍用原精确Get。 当前已读真实identity.id→getClientTraffic一次bodyless GET，首次/显式刷新；不自动轮询或重试。 已读identity.id下显式bodyless B周期reset；按接受exact Task ID手动读取。 本题明确选择实际ClientID，独立编辑四身份字段并显式单次PATCH；稳定ID/stat/created_at只读。 当前明确已读真实Client下二次确认一次bodylessDELETE，明确ID/name/email，取消不请求。 #1852真实Client/Node与已读持久Binding，确认识别Client ID/name/email和Node ID/alias/host、只解除该节点；取消不请求。 附属ClientObservationPanel在已读identity.id首次/显式Refresh B observation调用getClientObservation bodyless GET，独立于原traffic/B/reset/Binding/导出编辑。 原B editor明确开关/fixed-daily-weekly-monthly选择/首UTC纳秒时刻，仅fixed输入正int64秒，无prefill或自动plan；新增getClientCycle在实际identity.id下初次/明确Refresh，各自来源/目标token。 已读identity.id初次或显式刷新一次getClientSync，实际来源/Client/API含ABA和卸载使迟到失效。 #2218实际已有六字段Binding及两独立待提交组inbound_ids/enabled；路径两个ID分别编码，只有显式字段发送。 |
| Output | 真实GlobalClient八字段与独立NodeClientBinding六字段持久readback/手动重读、双Node复用及原Xray显式编译导航；只证明中心保存；新增B持久readback与真实F12逐Node保存/适用/执行结果，空候选与unknown分开，不计全流量展示。 列表只展示识别字段，选中真实身份进入原Binding/B管理；空/加载/错误真实。 新ClientTraffic：全局B上传/下载cycle与lifetime、中心入账时间、全部节点双方向已入账lifetime及来源/源更新时间/接收时间；精确bytes+IEC易读，Usage null与零/空水位与零行分开。 新reset保完整queued Task及真实phase/progress，显示本次reset_committed三态/usage_present/原F12完整逐Node安全结果；中心提交与保存/适用/执行/unknown、无目标分别解释，账本另经原显式刷新核对。 本题真实中心持久身份readback/列表刷新及本次全部实际关联NodeIDs含disabled；本工作区未Push此保存，后续运行未核对，原compile/deployments导航。 本次DeleteReport精确ID与全部关联节点；中心已删除/本次未Push/后续节点未核对，空Binding如实；显式原compile/deployments导航。 #1852精确单Node DeleteReport；成功只清该Binding持久展示，保全局身份/其他Node与编辑，提示中心已解除、本次未Push。 附属 GetClientObservation 合同：ClientID、center_b(value/unknown_reason/read_at)、nodes(node_id/node_alias/binding_enabled/value/unknown_reason/observed_at/received_at/read_at/comparison)，完整nullable B三字段和UTC纳秒时间、same/different/unknown；详情取唯一任务。 UI显示center当前资格、Node最近历史B、四类原时间与固定未知原因；disabled Binding单列。 B policy fixed/daily/weekly/monthly或null readback（日历仅两键）与setter本次F12，独立周期区current/recentplan/next-last/lastcommit、recent cycle association/usage_present/原safe逐Nodereceipt/有限failure与unknown/read_at；失效或不同plan旧结果明确历史。 独立历史尝试区分loading/无记录/结果未知/已记录失败/真实读错；显示原时间、资格、完整目标、原NodeResult和两种比较，不清原身份/Binding/B未保存输入。 #2218局部Save回原F31/F05六字段真实Binding；只保存enabled不受旧入站missing挡，false/[]有效、没有行不implicit assign。 |
| Caller / actor | React router/user interaction |
| Calls | C02-F26;C02-F27;C02-F30;C02-F08;C02-F17;C02-F01;C02-F25;C02-F40;C02-F32;C02-F28;C02-F29;C09-F06;C02-F31 |
| State / side effect | 沿原身份/Binding输入输出和显式编译导航，Binding保存不自动生成B。新B GET纯读；显式保存并同步策略复用F12，中心保存与每Node保存/适用/执行分开。无Binding允许中心显式初建，空目标不冒成功；未Push/未知来源节点可保存而执行unavailable。刷新/切换/重新编辑不沿旧结果推断当前执行，无success cache或自动Push/重试。B启用与Binding Enabled为两个明确字段，不能互相代填。 列表首次/显式刷新/创建成功重读，不自动选择；刷新或错误保持当前目标及编辑。点击实际ID另走原getClient，列表与目标request隔离，迟到响应不覆盖当前身份/Binding/B；行不展开协议凭据，无filter/search/pagination/polling/自动Push。 ClientTrafficPanel独立请求与状态，lossless-json/DraftNumber保int64，BigInt格式化而非Number；刷新失败不清身份/Binding/B输入，刷新清除此读侧上次账本显示、失败展示真实错误，切换/卸载后迟到响应不能覆盖新目标。无采集/F12/SSH/Push/reset，历史解绑贡献保留，不沿旧setter回执推断当前执行。 ClientResetPanel独立于账本/策略/Binding编辑：点击一次POST，HTTP202只接受，exact ID手动GET，仅关联本kind/Client解析固定安全payload；无关联/失败保unknown和原Task，不猜中心提交或当前执行。无自动poll/reset/Push/账本刷新，POST丢回包不重试；切换/卸载隔离迟到请求，无localStorage或旧回执重放。mock/unavailable明确unavailable，原fallback保留；通用TasksPage仍opaque。 本题每Client页面生命周期未提交身份草稿保留；失败保输入/code/request_id，失回包保存结果未核对且不自动retry。成功用回包更新原目标并刷新列表，不调用loadIdentity清Node/Binding/B；切换/卸载/API更换隔离迟到结果。应用状态不持久，不用旧applied推断新身份运行；mock/unavailable新方法仍unavailable，无新Push调用。 本题删除失败保原目标/输入及code/request_id；失回包结果未核对，不自动retry。成功只清已删目标的工作区/身份草稿，刷新原列表并保真实report/独立列表错误，不自动选择其他身份；切换/卸载/API更换隔离迟到结果。确认只显示识别字段与历史保全/显式Push含义，新mock/unavailable删除明确unavailable，既有fallback保留。 #1852 ClientUnassignPanel单次bodyless unassignClient；失败/失回包保identity/Binding/B输入和真实错误，不自动重试。成功按真实report移除当前Binding视图，原assign入口和身份编辑保留，Reload显式重读；Node/API/卸载迟到结果隔离。原Compiler/Deployments导航供用户显式compile/Push，不自动发SSH/F12/Task/Push，不持久pending或成功cache。 附属loading/empty/known/unknown/error分开，刷新清旧成功，Client/API ABA/卸载使旧request失效；保父级编辑，首次与手动各一次GET，无poll/retry/cache/自动sync。新mock/unavailable明确不可用，旧fallback保持。 新BplanPATCH absent保/null关、same/recent恢复保进度，新不同需未来；保存不清B，不与identity/Binding默认相连。周期GET首次/手动Refresh独立，失败/读刷新保持所有未保存B/身份/Binding；API/Client ABA/卸载使late响应无效，无前端timer/自动retry/sync/Task。UTC纳秒和losslessint64原值，空usage/targets/unknown分开，原safeF12renderer无需虚造SavedPolicywrapper。manual/traffic/observation原入口各自保持，本次历史receipt不证明当前online/执行。 #2160三种日历均仅kind/明确首UTC，无interval:0、默认日/星期/时刻或到期派生；原identity/Binding/manual入口与source/Client/API迟到隔离保持。 新ClientSyncPanel无timer/cache/retry/同步按钮，真实错误清旧成功并可显式恢复；直接复用PolicyResults.NodeResult，不伪造SavedPolicy，mock/unavailable明确不可用。same/complete仅历史，不确认当前在线/配置/全局执行。 #2218 ClientBindingPatchPanel两明确Save各只提交一组，未提交组及identity/B缓冲保留；旧数组有序/重复/旧引用保持至明确编辑，局部/完整assign/unassign/reload/export按现pending/token互斥，Client/Node/API ABA和卸载隔离迟到结果。失败保两组及原完整编辑/code/request_id；中央保存与未验证Node应用分清，无自动Compile/Push/重试/全局默认，原完整assign/解绑及剩余完整Clients能力保持。 B 表单本次中心保存成功后对同 ClientID 发一次原 GET 并保本次逐节点资格回执。读回失败保原保存及回执，另显示读取失败。显式重读仍清该表单局部旧回执。 |
| Result / debug | 保code/request_id与输入；合法HTTP200可有sync_error和真实逐Nodepartial/unknown；quota用lossless int64 wire，expires_at三态/UTC纳秒保持，不补B/启用默认。 新账本错误保code/request_id，时间取原持久值；无法确认同步/执行，非实时/每Node周期。 reset未知不推测提交，保原Task/code/request_id及安全逐Node事实；原始Task九字段只读。 #1852单Binding中心解除与未核对节点应用明确分开。 附属observation错误保code/request_id，历史观察不确认当前同步/执行，原字符串纳秒时间不经Date改写。；明确保存/自动commit/关联那次receipt与未知/历史分开，quota/interval保持int64、UTC不经Date改写。 普通尝试保backend code/request_id、原UTC纳秒字符串及明确未知，Refresh为纯GET。 |
| Minimal verification | 真实同Controller/migrations/SQLite/F11→GET→嵌入SPA：双Node贡献、历史解绑、大int64、原纳秒时间、Usage空/零、空/零水位、404/真实读取与网络失败、刷新/切换保编辑及重开只读；完整证明与边界见 docs/pm/PM10/workers/client-traffic-read.md。未改Node/SSH/Core/enforcement引用既有证据。 原创建/列表/Binding/B及明确编译导航保持，既有前序证明见PM04/PM10对应任务。 #1829 PM独立验证真实Controller/migrations/SQLite/F11/HTTP202/Task→周期提交→当前F12/SSH/CLI/UDS/Agent/官方Xray，B耗尽拒绝→reset后新连接可用、disabled仍拒、离线目标保中心提交与其他Node事实；history/watermarks/原时间/A/raw保持、迟报/duplicate、缺用量/真实零/缺策略/SQL与结果持久失败、取消/旧任务不重放，真实嵌入SPA显式POST/手动Task/账本刷新和失败保编辑。服务管理命令隔离宿主；未重跑旧VM或全历史矩阵，详见 docs/pm/PM10/workers/client-b-reset.md。 本题真实SQLite事务/冲突/关联读取与commit失败回滚/重开、HTTP精确PATCH及页面consumer；PM固定head生产证明见 docs/pm/PM04/workers/client-identity-update.md#pm独立验收与交付。 本题最小同库原子删除/完整disabled节点范围/历史保全/实际SQL失败回滚、原Get/List/重开及原Compiler/显式Push与嵌入SPA证明见 docs/pm/PM04/workers/client-delete-workspace.md。 本次精确双Node/其他Client、disabled/空Binding、错复合键/缺失、真实SQLite失败保全及同库重开；原Compiler与正常Controller嵌入SPA/原显式Push双官方Core证明见 docs/pm/PM04/workers/client-unassign-workspace.md#pm独立验收与交付。 #2016已由PM本人审fixed diff/实际provider并换独立literal、新DB/key亲跑正常Controller/HTTP/embeddedSPA；原Push/SSH/CLI/UDS/Agent/官方Core产生positive raw并由未改默认完整poller持久化，原stdout/BLOB hash相同。同key新process/browser保原观察/接收时间；真实SQLite读500无data、手动恢复及原编辑保持。全部16表schema/columns/rows/BLOB、GET零写零SSH/defaultpoll独立分类，以及相关Go/REST/component/TS/正常build均通过；原输入、来源/hash/实际命令与隔离限制取 docs/pm/PM10/workers/client-observation.md#pm-独立验收与产品收口。 #2050当前B fixed真实normal生产入口、同库原子merge/clear-progress、取消wait及纯读/同DB-key新browser的定向材料与PM亲验取 docs/pm/PM10/workers/client-b-auto-cycle.md#pm独立验收与产品收口，原已验provider不重跑无关矩阵。 #2160已通过shared日周月边界/短月恢复/纳秒与fixed兼容、原A/B真实SQLite后段回滚/迟报/重复/重开、正常两页和官方Core。PM派前不同Ibis literal/新DB-key独立亲验A离线/B正常cadence、当次收据、四纯GET/26表差量归因、真读错恢复/六控件、同key新PID与原calendar载体；原失败和范围见[日历合同](../pm/PM10/workers/calendar-auto-cycle.md#pm-独立验收与产品收口)。旧完整恢复/WARP矩阵按未变版本复用。 本题 #2168 的跨独立F12/真实SQLite次序、原业务cause与登记/完成SQL错误分工、正常生产材料及独立亲验入口：docs/pm/PM10/workers/client-sync-readback.md。 |
| Paths | web/src/pages/ClientsPage.tsx;web/src/features/traffic/ClientPolicyEditor.tsx;web/src/features/traffic/PolicyResults.tsx;web/src/features/traffic/ClientTrafficPanel.tsx;web/src/features/traffic/ClientResetPanel.tsx web/src/features/clients/ClientIdentityEditor.tsx;web/src/api/restApiClient.ts;web/src/features/clients/ClientDeletePanel.tsx;web/src/features/clients/ClientUnassignPanel.tsx;web/src/features/traffic/ClientObservationPanel.tsx;web/src/features/traffic/ClientObservationPanel.test.tsx;web/src/api/types.ts;web/src/api/ApiClient.ts;web/src/api/mockApiClient.ts;web/src/api/unavailableApiClient.ts;web/src/api/clientObservation.test.ts;web/src/features/traffic/ClientCyclePanel.tsx;web/src/features/traffic/ClientCyclePanel.test.tsx;web/src/api/client-cycle.test.ts;web/src/features/traffic/ClientSyncPanel.tsx;web/src/features/traffic/ClientSyncPanel.test.tsx;web/src/api/client-sync.test.ts |
| Worker task | docs/pm/PM04/workers/client-unassign-workspace.md;docs/pm/PM10/workers/client-observation.md;docs/pm/PM10/workers/client-b-auto-cycle.md;docs/pm/PM10/workers/calendar-auto-cycle.md;docs/pm/PM10/workers/client-sync-readback.md |


## C29-F09 — `TemplatesPage()`

| Field | Current contract |
|---|---|
| Owner | PM16 / Web Application & Operations UI |
| Kind / points | ui / 2 |
| Responsibility | 正常Templates完整node快照CRUD/current/原两目标分支支持ordinary VLESS；原单outbound三引用/inbound交互与PM16永久owner保持。 |
| Input | 原ApiClient/三类型Templates输入；保存ordinary RAW/XHTTP/WS/gRPC来源复用成熟reader，不以Compile/id/level完整性gate。三target引用ID独立blank选择；wire取原四required+仅optional下载新key，其他arm保持。 node整份明确Saved Node/target/APIAddress，不设额外six页面source gate；node/NodeClone共享整份资格为两P0 active inbound、原六active outbound加ordinary VLESS：typed service_uuid空，RAW/XHTTP/WS/gRPC matching非nil对象（{}有效），none或TLS/Reality matching对象；id missing/null/empty、level nil/0按原typed保存，不加Compile认证gate；internal/dual/非string service_uuid/坏matching仍拒绝，inactive arms保值。 |
| Output | 真实current安全列表/CRUD/三引用required view与原成功摘要/target link；outbound原精确result的template_version与draft.version分别显示，不dump配置/秘密，不自动导航或覆盖其它local。 node仍精确十key安全view/三source/counts，命名普通parent-download环境按docs/pm/PM15/workers/vless-node-reuse.md，无singular protocol/references。 |
| Caller / actor | React router/user interaction |
| Calls | C02-F59;C02-F60;C02-F61;C02-F62;C02-F63;C02-F64;C02-F08;C02-F17 |
| State / side effect | 只UI/query/local，真实结果来自API。source/target/template/type/API/reload/cancel/edit/update变更沿原token使旧mapping（含download）/pending/results/late response失效；三select不猜/不自动共用目标。失败保inputs并显示实际code/request_id，disabled与directHTTP拒绝和UI真实错误分开。源Save不追随snapshot、显式Update同type新current/Delete定义不改实例；原node全Binding空guard/replace_document:true最终确认及inbound完整参数保持。GET独立初始化与命令GetTx分开，成功原目标链接；用户后续原控件Save/显式InboundBasic IDroute/同库新PID-profile控件与full12回读，不自动身份/Compile/Push/Freedom/route。 node普通完整图复用原两分支，显式替换仍最终确认/全部Binding空，Clone在Nodes独立命令；整集合ID/tag/内部引用不逐项映射。 |
| Result / debug | 无新增模板/API事件；原domain/writer cause/request_id与安全message保留，不记录payload/认证/秘密；saved/current/local/Compile/Core运行分开，不宣称Push/applied。 本轮ordinary整份资格复用原诊断；完整配置/身份/策略保全与保存-Compile-运行分层按docs/pm/PM15/workers/vless-node-reuse.md。 |
| Minimal verification | 普通VLESS整份新增状态转换：node CRUD/current安全view、source显式Save不追随/Update后旧实例保持/Delete仅定义；正常Templates原未配置及最终确认全Binding空替换、正常Nodes新Clone/独立完整Document与A quota-mode不带计划。原Xray四matching和rich下载实际控件独立Save、同DB-key新PID/profile实际回读、预封完整Document/full12逐key-type-value-order-整数及明确ID路由；新增资格路径必要失败/全Tx零partial、全当前schema/每表全部列行BLOB与非零身份A-B/水位历史保全。focused Go/实际受影响Web-REST/TS/normal embedded build。独立source-input-seal与实际验收只取docs/pm/PM15/workers/vless-node-reuse.md；#2119及原未变guard/事务/已验协议证明按原版本复用，不重跑旧矩阵。 |
| Paths | web/src/pages/TemplatesPage.tsx;web/src/pages/TemplatesPage.test.tsx;web/src/api/types.ts;web/src/api/ApiClient.ts;web/src/api/restApiClient.ts;web/src/api/templates.test.ts;web/src/App.tsx;tools/node-templates-proof/prepare.go;tools/node-templates-proof/run.mjs;internal/controller/app/node_template_replace_integration_test.go;docs/pm/PM15/workers/node-template-replace.md;web/tests/restApiClient.contract.test.mjs |
| Worker task | docs/pm/PM15/workers/vless-node-reuse.md |


## C29-F10 — `DeploymentsPage()`

| Field | Current contract |
|---|---|
| Owner | PM16 / Web Application & Operations UI |
| Kind / points | ui / 2 |
| Responsibility | Diff、Compile、Push、Rollback、日志为完整产品目标；本次交付已保存配置的显式Push与九字段Task结果子集，保留rich history/mock。 |
| Input | 真实持久NodeSummary列表、用户显式NodeID；POST {}返回的queued TaskRecord及按返回ID手动GET的九字段TaskRecord；原rich tasks/revisions目标保留。 |
| Output | Node选择、Push已保存配置、返回Task ID、手动Refresh真实状态/阶段与完整九字段opaque结果；loading和真实请求错误可见；原rich history独立保留。 |
| Caller / actor | React router/user interaction |
| Calls | C02-F08;C02-F22;C02-F56 |
| State / side effect | 只维护UI/query状态；202/queued仅接受，只有按ID GET后端succeeded且phase applied显示应用完成，failed/unknown保持未知，其他失败保原状态/阶段。kind/payload opaque、progress原整数，不造logs/phases。每次显式Push/Refresh一次请求，无轮询/自动重试/重放；POST运输或回包错误不宣称Node确定失败。原rich history/mock保留且不遮挡独立Push区域。 |
| Result / debug | 显示真实 Node/Push/Task 请求错误及后端诊断。仅当前所选节点的 sing_box_push_prerequisites 拒绝说明本次未创建任务，并提供返回该节点已保存草稿的校验入口。运输错误仍显示结果未知。 |
| Minimal verification | #1793：Web typecheck/build与受影响REST/组件行为证明{}、202/准确ID、手动GET、成功/unknown/错误显示和无自动Push；PM固定head生产嵌入SPA浏览器→真实Controller/SSH/SFTP/CLI/UDS/Agent/官方Core终态，明确预备输入和system-manager隔离边界。 |


## C29-F11 — `StatisticsPage()`

| Field | Current contract |
|---|---|
| Owner | PM16 / Web Application & Operations UI |
| Kind / points | ui / 2 |
| Responsibility | 消费真实API的Node/system/Xray与client/inbound/outbound接收观察历史；三scope本地cycle非中心B，不新增入出站额度，不将累计当区间消费/速率，不另建账本或当前执行保证。 B面板独立消费原F11真实正新增，以同一已加载集合做全体/Client/来源Node三视图BigInt分组并保原单Client跨Node明细。来源Node贡献不冒Node A/接口/服务商或发生期，入账范围不冒当前cycle/执行或人数，不建第二账本/新API。 #2077只消费同份raw原身份观察，不重建当前Binding/Client归属，不新增采集或跨Node聚合；不推自然人数/连接数/现在在线或持续在线时长。 |
| Input | 正常REST Node list、显式Node/UTC范围/limit，原traffic-history与独立current traffic-policy GET；资源面板独立system\|xray/from/to/limit和resource-history纯GET。 三scope面板独立client/inbound/outbound/from/to/limit、scope-history纯GET及实际已加载原scope_id选择。 独立B面板仅traffic/client-history纯GET与显式范围/limit，不依赖当前Node列表/选择；原Client/NodeID仅从已加载真实事件发现；同一集合供全体/Client/来源Node总览与本地单Client明细选择，不新增查询。 资源面板增加xray_online选择，沿同resource-history纯GET、原v2第三resource绑定cursor、原safe nullable在线段。 |
| Output | 正常/statistics的Node三计量/当前mode、system八段/Xray四段历史保持；client/inbound/outbound原ID发现/选择、精确行与实际时间离散点、真续页/重读/错误恢复，空/零/不可用/缺行分开。 独立中央B同一已加载事件的全体/按原client_id/按原node_id双向精确B总览，各组求和等于全体，ID字符串升序/无topN；保原历史单Client跨Node明细/来源时间表。三视图未完小计与本范围本次上界内全部已记录入账合计/分组分列，真续页/后页新组/失败恢复/重读清组及同DB-key回看；Node分组仅中央B来源贡献。 #2077每Node在线身份接收历史显示原ClientID完整列表/去重身份数、source/revision/Core/version/observed_at及received_at/read_at、原sample_id；可信空0、缺段null/错误不可用，真实续页/恢复与同库重开。 |
| Caller / actor | React router/user interaction |
| Calls | C02-F08;C02-F01 |
| State / side effect | 只维护UI/query状态，业务事实来自真实API。显式查询UTC[from,to)，limit默认200/1..500，继续加载沿真实cursor；本次固定快照上界，显式重读纳入新接收，首N不冒全部。离散点按真实时间定位，不补零/插值/平滑；表与tooltip保三原整数/row updated_at，不先Number回显。空范围/traffic_error/source_mismatch/node_missing/真实0及读失败分开，续页失败保已加载点且可显式重试。当前mode经C02-F01原traffic-policy纯GET独立读取，明确中心当前保存设置、历史当时mode未记录，不回算cycle/余额/百分比/当前ready或执行。Node/source含ABA/范围/limit/重读/续页/unmount迟到隔离，无新timer/采集/SSH/Task/写入；中央B已记录范围总览由本Function消费；跨Node在线去重、自然人数/精确连接及F07缺专属来源、calendar/reset轨迹与当前全局执行仍后继。 系统/Xray面板共享真实Node选择，独立resource/范围/limit显式查询；CPU/load/memory/swap/disk/uptime/逐接口RX-TX及RSS/自动restart可选离散点，按原received_at定位不插值补零，详情/tooltip保64位精确string与原单位。section失败不出默认值，null/unavailable与真实0/成功空分别呈现。resource/Node/source含ABA/范围/limit/重读/续页/unmount迟到隔离；续页失败保原点和cursor且明示未读完。CPU100ms/load原值、网卡累计非速率、NRestarts可清零/监听socket非连接数，近邻非原子/旧点不确认现在ready-applied-enforced。 三scope共享真实Node、独立scope/范围/limit及显式请求。原scope_id候选只从实际已加载available rows发现，后页新ID加入、历史解绑ID保留，明示已加载覆盖，不按当前Binding/Draft过滤或推用户名/Relay。选中ID仅在接收点有原行时画三值离散点；available无该ID明确缺行/不补零，成功[]与scope_unavailable:null、traffic_error/source_mismatch及HTTP/SQL错分开。表/tooltip保原scope_id/三整数string/B/row updated_at，read_at/received_at分列，实际时间定位不等距/连线/插值。v3 cursor按准确scope续页；失败保原点和cursor/未读完，显式重读纳新接收；scope/Node/source含ABA/范围/limit/重读/续页/unmount隔离迟到，不遮原Node/resource/mode。 ClientTrafficHistory始终独立挂载，Node列表pending/失败/空不挡B查询。每页全部Client事件发现原ID、后页加入/续页保选择；本地选择不请求身份目录/写历史或猜已删除。双delta/event_id精确string，BigInt全程求和/回显不经Number；同一事件各视图计一次，全体与按精确client_id/node_id分组分别求和一致，原ID字符串升序/无topN，后页新组加入；原Client选择仅滤明细不发请求。有cursor/续页pending或失败时三视图及原明细仅已加载小计/未读完，真实全部页耗尽才称本范围、本次记录上界内全部已记录中央B入账合计/分组。来源Node组仅这些B入账贡献，非Node A/接口/服务商或Node发生期；成功空只称无已记录正新增，不称实际零流量或人数。显示已加载全体事件数/首尾接收时间/完整范围/read_at与秒精度migration记录；启用前无逐笔，不补零点，不冒未上报已追平/当前cycle或执行。显式重读清旧页/三组取新上界，原事件不双计，续页失败保数据/cursor/未读完并可恢复，来源ABA/范围/limit/重读/续页/unmount隔离迟到；无新timer/cache/采集/SSH/Task。 #2075已交来源保原latest/detail/Dashboard；#2077在原资源面板增加xray_online历史。 xray_online成功点按实际received_at画原client_ids.length离散点，缺段null/失败不画0、成功[]才0；同值样本不去重、不连线/平均/插值。完整详情保全部原ID/七字段/耗时状态与observed/received/read三时间，当前身份目录不裁历史。沿原资源source含ABA/Node/resource/范围/limit/重读/续页/unmount拒迟到；续页失败保原点/cursor/未读完，重读新上界，初始不查询/无新timer。 |
| Result / debug | 显示实际scope或资源/UTC范围、已加载/还有后页、原sample_id/received_at与read_at、精确值/单位及独立mode；安全ApiError code/request_id，不把失败冒空。 三scope已加载ID候选与选中ID缺行明确，无默认0。 B显示全体及原Client/来源Node精确双向B、原事件来源与两时间/历史ID；三视图未读完保已加载小计，耗尽限本范围本次记录上界，不冒实际全流量/人数或Node A。 xray_online明示历史观察/身份数，缺段和失败不填0，原三时间及全部身份可读。 |
| Minimal verification | 原Node历史基本回归，新REST/组件的精确DTO、resource与Node/source ABA/范围/limit/重读/续页失败恢复/卸载迟到、TypeScript/正常build；真实polling→raw/DB/HTTP/正常Statistics及同DB-key重开/PM预先不同输入亲验见 docs/pm/PM09/workers/node-resource-history.md。原Node历史证明取 docs/pm/PM09/workers/node-traffic-history.md。 三scope REST/候选发现与选择/缺行/迟到、正常production polling原raw-DB-HTTP-DOM精确对应及PM不同输入/新DB-key本人亲验取docs/pm/PM09/workers/node-scope-history.md。 中央B正入账历史的同tx/范围/真实分页、正常Controller与独立Statistics、新DB-key预选输入和PM本人生产亲验材料见 docs/pm/PM10/workers/client-b-history.md；不从raw回填，未改Core/Apply/F12矩阵按原版本复用。 #2073在同一已加载原事件上提供全体/Client/来源Node三视图的精度、后页新组/未完小计/耗尽、失败恢复/新上界重读与原明细/来源隔离；最小参数化正常Controller/defaultpoll/认证SSH-CLI-Agent/嵌入SPA、PM派工前不同input-oracle/新DB-key本人亲验及同库新进程-browser材料取 docs/pm/PM16/workers/client-b-overview.md；不重做旧writer/Core/reset矩阵。 #2077 online REST/组件nullable段/安全字段/三时间/真实零空/缺错/迟到与原resource回归，正常production关键链和派工前独立新DB-key PM本人亲验见 docs/pm/PM09/workers/node-online-history.md。 |
| Worker task | docs/pm/PM09/workers/node-traffic-history.md;docs/pm/PM09/workers/node-resource-history.md;docs/pm/PM09/workers/node-scope-history.md;docs/pm/PM10/workers/client-b-history.md;docs/pm/PM16/workers/client-b-overview.md;docs/pm/PM09/workers/node-online-history.md |
| Paths | web/src/pages/StatisticsPage.tsx;web/src/features/statistics;web/src/api/node-traffic-history.test.ts;web/tests/StatisticsPage.component.test.mjs;web/src/features/statistics/NodeResourceHistory.tsx;web/src/api/node-resource-history.test.ts;web/tests/NodeResourceHistory.component.test.mjs;web/src/features/statistics/NodeScopeHistory.tsx;web/src/features/statistics/NodeScopeHistoryChart.tsx;web/src/api/node-scope-history.test.ts;web/tests/NodeScopeHistory.component.test.mjs;web/src/features/statistics/ClientTrafficHistory.tsx;web/src/api/client-traffic-history.test.ts;web/tests/ClientTrafficHistory.component.test.mjs;tools/verification/client-b-overview.py;tools/verification/client-b-overview.browser.mjs;tools/verification/client-b-overview.example.json;tools/verification/node-online-history.py;tools/verification/node-online-history.browser.mjs;tools/verification/node-online-history.example.json |

## C29-F12 — `CertificatesPage() / CertificatesManager({client,...}) / DNSRecordsManager(...) / HostnameBindingEditor(...)`

| Field | Current contract |
|---|---|
| Owner | PM16 / Web Application & Operations UI |
| Kind / points | ui / 2 |
| Responsibility | 原显式证书保存/Issue/renew及真实观察；同正常页明确读取Cloudflare当前记录、新建或exact-ID地址/TTL/代理确认，独立原Task回看。 #2204在正常页明确应用已有TLS的三个绑定值，原完整列表保存及客户端正常入口组成完整能力。 |
| Input | production ApiClient、明确Node/provider/hostname/CA/固定路径；provider token仅保存输入；DNS用明确saved Node/provider/hostname、新建或exact record ID及A/AAAA/IP/TTL/proxy。 #2204明确同Node已保存hostname/匹配Profile、已有合法P0 TLS目标及服务端证书条目或追加。 |
| Output | 正常/certificates保存列表/Task动作/独立Node事实与TLS工作区链接；当前DNS记录、安全请求/前态/写回/独立读回与原Tasks exact-ID链接。 #2204正常Certificates绑定预览/Cancel/确认，返回实际保存Draft；重开可读/继续编辑，与原TLS/Clients入口衔接。 |
| Caller / actor | React router/user interaction |
| Calls | C02-F46;C02-F47;C02-F48;C02-F65;C02-F66;C02-F67;C02-F68;C02-F69;C02-F70;C02-F08;C02-F56;C02-F01 |
| State / side effect | Save只中心，成功清token；无默认真实域名/CA/账号，无独立policy动作；Node/API/卸载generation失效迟到结果。Task手动GET九字段不变，本域只解释冻结safe结果；不把NotAfter/PID/旧success推ready。原TLS控件Save/Compile/显式Push独立。 DNS读取只官方当前事实，new/exact ID明确，非A/AAAA只读；确认展示Node/provider/zone/fqdn/前态/拟改，Cancel零POST，输入/目标/API/unmount失效旧确认和迟到结果。Page持实际POST pending跨API key remount到settle；原证书状态和行为保持，DNS无自动Save/Push/传播成功判断。 #2204只确认后一次F10 POST，Cancel零POST；完整其他值/空Tag保持，Node/API/目标/来源/输入与unmount失效确认/迟到结果，实际pending跨API remount到settle。重开read不重放；原证书/DNS/Issue/Push行为独立。 |
| Result / debug | 真实loading/error/notice和历史时间；无secret返回。 |
| Minimal verification | 正常production浏览器Save/同DB-key新Controller与浏览器纯GET；PM独立真实Task/SSH/CLI/Issue-DNS01-CA→原TLS显式Push→中心离线共享renew→Agent state重启/中心回读；staging与自然due边界取唯一任务。 正常DNS组件fixture验证来源/输入/卸载隔离与实际POST settle；原Worker与PM不同封存input/新DB-key/本人binary-browser完成正常embedded SPA双真实CF窗各8 Task、7完整成功及1真实HTTP400/CF81058拒绝，明确exact-ID地址/TTL/代理、Cancel/reopen0POST、安全Task及SDK/normal GET/同key七字段回看。六own IDs全清/原frt保持/四Controller退出；原Task success→HTTP succeeded来源和直接SQL失败边界取唯一合同。 #2204完整正常页面/新Controller-browser同DB-key、不同封存输入与原状态保值见 docs/pm/PM12/workers/hostname-binding.md。 |
| Paths | web/src/pages/CertificatesPage.tsx; web/src/features/certificates; web/src/api;web/src/features/certificates/HostnameBindingEditor.tsx;web/tests/HostnameBindingEditor.component.test.mjs |
| Worker task | docs/pm/PM12/workers/node-certificate-autonomy.md;docs/pm/PM12/workers/cloudflare-dns-records.md;docs/pm/PM12/workers/hostname-binding.md |

## C29-F13 — `SystemPage(nodeID)`

| Field | Current contract |
|---|---|
| Owner | PM16 / Web Application & Operations UI |
| Kind / points | ui / 2 |
| Responsibility | 正常System原available/固定apt/准确安装/标准GRUB默认/一次重启/明确模式包升级/单次非交互命令/有限网络调优，加明确服务stop和包remove准备与最终确认；原Tasks真实结果持久回看。中心自存快捷命令提供独立 CRUD、显式载入及原确认入口。C25-F10 参数化受控模板和独立 Node IPC 仍后继。 ControllerRecoveryPanel在Node区之前独立呈现；同一原文件导入，不因Node为空/错误关闭Controller能力。 NodeRecoveryPanel在明确持久Node下提供完整包下载、同File纯预检/取消、停用旧实例确认和原Task/实际state读取。 |
| Input | current API source/明确持久Node；原available/apt/install、实际installed/GRUB-default与fullID-snapshot、一次reboot、明确upgrade/dist-upgrade、初始空原shell command及唯一bbr-fq-tfo preset。组件清理初始空的逐行完整.service与package:architecture，明确用户选择后只读prepare，完整核Node/服务传播/实际APT每项身份版本架构/账号权限和stop-remove影响后最终确认。 Controller区独立于Node选择/列表错误；原File预检后明确确认整库恢复、原外部key和目标部署输入。 Node区使用当前保存Node的ID/host/SSH/credential及原File；确认目标准备与旧实例停用，不从旧preview恢复执行许可。 DD区明确当前Node、Debian12/13、整盘、精确Node release和Core/API，最终影响确认；resume只选原Task并明确confirm，force仅显式无备份风险确认。 #2235 同页库使用当前 ApiClient、精确保存 ID 和完整 name/command。当前有效 Node 及原编辑框可编辑时才能明确 Load。 |
| Output | 原available/installed/menu/default/next/prev与真实运行kernel分列；Confirm仅原202接受、匹配Node-kind queued九字段Task及原Tasks链接。原Tasks保各操作真实exit/观察/partial/unknown；command保原文本/双流/output_complete，tuning运行与自有file输入分开，cleanup保before/after_stop/after/apt_actions/stages及实际unit包归属变化。无前端结果cache或持久执行许可。 Controller包原Blob下载、纯预检摘要、R1-A明确确认及同原恢复Task手动回读/Tasks链接；unavailable/mock三方法真实unavailable。 Node原tar.gz Blob、安全manifest/全成员核对/缺失披露；Confirm一次原node.restore九字段Task及原ID实际state receipt，mock/unavailable四方法真实unavailable。 NodeDDPanel沿ddNode/resumeNodeDD返回原node.dd Task及安全领域结果、原Tasks链接；mock/unavailable真实unavailable。 #2235 库 CRUD 保存完整五字段、删除回精确 ID。Load 把已读原值复制到原编辑框，Task 和库记录各自保留。 |
| Caller / actor | React router/user interaction |
| Calls | C02-F08;C02-F50;C02-F01;C02-F51;C02-F52;C02-F49;C02-F53;C02-F54 |
| State / side effect | 只用current source/持久Node，安装/default不等于运行；GRUB保fullID/snapshot与next-prev影响，reboot只有不同boot_id和同boot完整info才确认，upgrade按明确mode保真实退出/包对照/有来源kernel提示。command完整原文/账号/非交互影响，tuning唯一preset三键及运行/自有file影响，cleanup只手工有限准确服务/包并GET完整实际before/传播/APT动作，ready snapshot才review/Confirm一次原remove202；blocked/unsupported显示真实原因，Cancel零POST。apt/install/default/reboot/upgrade/command/tuning/cleanup八种POST共享pending到实际settle；source/Node含ABA/Node-list/Refresh/选择、mode/command/preset/服务包输入改后改回、重新prepare、Cancel/unmount及其它选择/确认使旧plan/review和迟到读/接受失效，不能从旧GET恢复Confirm。准备有独立reading，关页只取消读，不取消后台；旧Task保原Node/kind/链接，unknown不自动重发。原Tasks opaque payload与逐流日志/显式分页回放，不建终端/执行平台或事实cache。tuning只准确三运行值与marked自有file字节才applied，partial不rollback/retry，BBR新连接/FQ不tc改现接口/TFO需应用支持。cleanup stop不disable、remove保配置；after_stop与卸包后unit消失分开，已确认包拥有/removed/文件消失如实completed，非0/缺证据保真实partial/unknown。不自动扩大目标、purge/autoremove/重启或承诺标准scripts无副作用/永久停止；202或exit0不推全部System/Core/config/limit ready。 Controller下载/预检/导入/回读局部互斥；换File/source/Cancel/unmount隔离迟到读写和旧receipt；preview不授权或改库，Confirm重新预检后一次202，unknown不自动重传。明确整个时间点中心恢复和短时中断、R1-A后续编辑/manual B清零丢失及可能重允，Node现配置/counters/A/ACME保留；关闭页面不取消已接受恢复。 Node恢复的File/source/Node身份与目标连接变化、list刷新卸载和Cancel隔离迟到；当前可读事实保全、灾损包点A/用量/周期/进度及缺失风险明确呈现，当前中心身份/Binding/B/账本保留。确认显式previous_instance_stopped=true，同文件重新预检；202仅接受，手动读取原ID/created_at/Node/kind及此次安装/重建/限制事实，断连只读原Task/state，不自动再导入。 DD和Node/ControllerRecovery面板消费System已有beginRequest/pending直到实际Promise settle；Cancel/source/Node含ABA/list变代隔离迟到与旧确认，不提前释放请求窗口。正常GET/重开只读，变化key进入原Nodes UI CAS/fresh后显式resume，无自动POST/安装或假成功。 #2235 库可独立于 Node 管理。当前 source/读取代际约束迟到结果，失败保输入。显式 Load 调原 `onCommand`，同值也使旧 review 失效。已复制文本可编辑且与库记录独立。库 CRUD、Load、Cancel 零 commands POST/Task/SSH，只有原 Confirm 单次提交。 |
| Result / debug | 准确Node alias/id/host:port、各操作完整输入及账号/影响确认，Cancel零POST、Confirm一次原202；cleanup完整实际APT动作/包身份版本架构和服务前态，停止与卸包后事实沿原Tasks回看，部分/未知不伪造完成。 Node目标alias/id/host:port、包时间/hash/全成员数和同Task关联；safe receipt不含私钥/account/token原文。 |
| Minimal verification | 既有apt/kernel/default/reboot/upgrade证明分别取 docs/pm/PM13/workers/apt-update.md、kernel-install.md、kernel-default.md、node-reboot.md、system-upgrade.md；各自身版本/边界复用。#2041六操作共享pending、source/Node含ABA/list/Refresh/command改回/Cancel/unmount迟到失效、正常SPA准确确认/原REST202/真实SSH和原Tasks同DB-key重开不重放，PM预先独立input/最小材料与判断见 docs/pm/PM13/workers/custom-command.md。 #2044有限网络调优原独立亲验按其版本复用，见docs/pm/PM13/workers/network-tuning.md#worker交付与pm独立亲验。#2046明确服务stop/包remove的固定实现、prepare与actual V3越界拒绝、真实combined success/prerm100 partial/实际中断unknown、正常SPA-Task-共享SSH及SQL-SSE-DOM/同DB-key重开不重放、完整中心与远端保全和资源退出，取docs/pm/PM13/workers/provider-cleanup.md#worker交付与pm独立亲验；不重跑旧七能力。 #2139正常嵌入SPA下载/同File preview/Cancel零restore/明确Confirm一次202/原Task和state，真实退出重建、首次当前限制与原B精确入账及PM不同派前封存输入亲验，实际完成边界只取docs/pm/PM14/workers/node-recovery.md，不由UI构建推交付。 #2235 PM 新 build/DB-key/browser 独立 Maple 亲验含同库重开、同值 Load 失效、Cancel 零提交、一次原 Task/认证 SSH 和精确删除，见 docs/pm/PM13/workers/command-presets.md#pm-独立亲验结果。 |
| Paths | web/src/pages/SystemPage.tsx;web/src/hooks/useApiData.ts;web/src/api/ApiClient.ts;web/src/api/restApiClient.ts;web/tests/SystemPage.component.test.mjs;web/tests/restApiClient.contract.test.mjs;web/src/features/system/KernelDefaultPanel.tsx;web/src/features/system/NodeRebootPanel.tsx;web/src/features/system/SystemUpgradePanel.tsx;web/src/features/system/CustomCommandPanel.tsx;web/src/features/system/NetworkTuningPanel.tsx;web/src/features/system/ProviderCleanupPanel.tsx;web/src/features/system/ControllerRecoveryPanel.tsx;web/src/features/system/NodeRecoveryPanel.tsx;web/src/features/system/CommandPresetsPanel.tsx;web/tests/CommandPresetsPanel.component.test.mjs |
| Worker task | C29-F13;docs/pm/PM13/workers/apt-update.md;docs/pm/PM13/workers/kernel-install.md;docs/pm/PM13/workers/kernel-default.md;docs/pm/PM13/workers/node-reboot.md;docs/pm/PM13/workers/system-upgrade.md;docs/pm/PM13/workers/custom-command.md;docs/pm/PM13/workers/network-tuning.md;docs/pm/PM13/workers/provider-cleanup.md;docs/pm/PM14/workers/controller-recovery.md;docs/pm/PM14/workers/node-recovery.md;docs/pm/PM13/workers/command-presets.md |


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
| Responsibility | 保原三格式单Client导出，正常Clients明确加入各自持久Binding请求的临时集合，逐Client完整预览及同次ZIP下载。 |
| Input | 原真实Client/Node persisted Binding IDs及source/format/selection/advertised/TLS/显式native本地端口保持；Add to ZIP收原请求意图，精确ClientID唯一且显式替换/移除/清空，不消费unsaved身份或Binding/Node.Host猜值。 #2204逐selection明确manual或hostname_binding；绑定模式只发送明确source/IDs/公开port，host/SNI来自服务端同source，不由当前inbounds标签或Node.Host猜。 |
| Output | 按序Client/entry映射及原完整安全rows/标准URI或GECKO/Sudoku/header-custom native可空URI/artifact.content；全选可导出才有同次xui-all-clients.zip Blob，外层Base64只decode一次，内层原raw/Base64/native字节不重建。; #2214同次VLESS单TCP Sudoku native URI-null/artifact及两Client原ZIP；mixed raw unsupported任一缺artifact整ZIP-null；#2222单TCP header-custom沿同次完整native artifact/URI-null消费，raw/Base64 unsupported与mixed整ZIP-null保持 #2226 HY2单UDP header-custom同次完整native可URI-null；原raw/Base64 unsupported/artifact-null及mixed整ZIP-null保持。 #2228/#2232 正常 Clients 原预览、单 Blob 与同次 ZIP 消费 HY2 单 mkcp/有序 UDP native 完整原字节，URI 可为 null；缺 artifact 整 ZIP 禁下载，原 source/endpoint/资格和字段诊断保持。 #2230 原 Clients 预览、单 Blob 与双 Client ZIP 消费完整有序 VLESS TCP native 原字节，URI 可为 null。 |
| Caller / actor | React router/user interaction |
| Calls | C02-F55 |
| State / side effect | #1986实现与PM独立新p2亲验已通过；原单项POST/Blob/token保持。集合仅临时请求状态，一次all-clients POST，任一blocked/unsupported整ZIP禁下载；mandatory无partial。Client/Node/source/format/selection/endpoint/TLS/local port、身份Binding Save/Unassign/Delete/Reload和集合编辑使旧结果失效，token拒迟到；API变更清集合。无前端ZIP/JSON生成、新GetOrCreate/Save/Push/同步/身份快照/持久URL，原BindingEditor GET及mock/unavailable保持。 #2204保原手填缓冲，明确绑定模式消费同source；source/模式/目标/有关输入/身份Binding/API变化使预览与ZIP旧请求失效，绑定缺值的旧applied不借当前saved。下载仍同次原artifact Blob，无额外POST/客户端生成。; #2214复用原结果/文件消费，无新请求/DTO/编码/默认/内层重建；source/身份/当前资格保持；#2222复用原PreparedEndpoint与文件结果，不新增source/认证/请求或内层生成，全部原限制与无partial保持 #2226沿同次原source/历史auth/显式endpoint与当前Binding/B/A/runtime，不增provider/请求/身份/内层生成器；URI-null不等于已运行，原blocked/unsupported/mandatory零partial保持。 #2228/#2232 原控件一次功能 POST 后以返回 artifact.content 预览/Blob，ZIP 只 decode 外层一次；HY2 单 mkcp/有序 UDP 沿原 source/资格、请求 token 和失效条件，任一缺项无 ZIP 下载，不再 POST/前端重建/补 applied 事实。 #2230 VLESS 组合沿原请求和失效 token 消费同次文件，任一缺 artifact 时整 ZIP 为空。 #2291（sup5503-client-preview-zh）原所选身份弹窗对 node_policy_missing、server_name_required、unsupported_parameter、no_applied_revision 四个已知原因显示简体中文说明，保原 code/path、未知 reason 原 message、HTTP/原状态与下载字节；额度策略未知无额外拒绝，不扩批量或全站。 原静态导出正常中文说明官方 HY2 URI 的 CA/SNI+显式可选 pin 与固定 Xray JSON 的独立叶 pin/缺 pin CA/name 差异；#2298 原三格式下载不应用。 |
| Result / debug | 显示逐Client source/未应用、身份变化/current限制/runtime和精准原reasons；整体ZIP缺失不造partial或公网下载。 |
| Minimal verification | 旧三格式同Blob/native显式端口和source/current事实证明按未改版本复用；#1986已验证正常加入两不同Client/替换移除清空、原facts与完整文件、one POST/ZIP Blob精确字节、lossless int64、输入/身份Binding/API及迟到失效；PM独立新p2同SQLite原Push/ZIP解出原native真实消费见 docs/pm/PM15/workers/all-clients-export.md。 #2171用原控件/preview/同Blob消费VLESS Encryption公开参数，格式字节、两固定Core、来源隔离与同库重开材料见docs/pm/PM15/workers/vless-encryption-export.md。 #2204正常raw/Base64/native/集合ZIP同Blob、两个source隔离和旧手填证明见 docs/pm/PM12/workers/hostname-binding.md。 GECKO native已由PM派前不同Bamboo input-v2/expected新p1亲验正常Save/同库重开/Compile/显式Push/原Blob/固定Core双向载荷与错PSK拒绝恢复、applied X/Save-only Y、业务blocked/raw-Base64和ZIP原字节；两Go包含query-only与source/observation一次、两Dialog/TypeScript/正常build通过。最小材料、原件及本地bridge准确限制只取docs/pm/PM15/workers/hy2-gecko-native.md；旧标准URI/native证明保持原范围。 #2211 单UDP Sudoku完整FinalMask十字段/alias/null/uint32原值、同source一次/SQL query_only与原Clients Blob/ZIP由Worker Acer及PM不同预封Willow正常Save-重开Compile-显式Push applied-固定Core双向/仅错PSK拒绝/原Blob恢复分别取证；完整退出值与旧unknown限制见docs/pm/PM15/workers/hy2-sudoku-native.md。; PM3457同f38原Clients完整native预览/Blob、两Client同次ZIP全bytes及mixed对照，既有失效/request-token/HTTP零写不变；#2222真实provider/当前资格/source隔离/零写与同次ZIP直接检查通过，Worker Pine RAW/TLS和PM不同预封Ilex WS/TLS正常Save-重开Compile-显式Push applied-原Blob固定Core双向、两向仅错header拒绝/原文件恢复、Save-only Y及ZIP第二Client原文件消费分别取证；精确源、材料和未测组合见docs/pm/PM15/workers/vless-tcp-header-custom-native.md #2226 fixed f10dbe52公共seam/真实provider focused0，W Alder和PM不同预封Rowan完整正常Save/重开/14字段Compile/单Push/原Blob-Core/有限负控恢复/source/两Client原ZIP分别通过；standalone只证本例窗口，精确原件及未完生命周期见docs/pm/PM15/workers/hy2-udp-header-custom-native.md。 #2228 原 SQLite 有序 UDP 与 Sudoku 非末位拒绝、Lichen/PM 独立 Garnet 正常 Save/重开/Compile/Push/原 Blob/两 Client ZIP/错序恢复及 source 资格，仍只属 docs/pm/PM15/workers/hy2-udp-mask-chain-native.md 的既有范围。#2232 定向真实 SQLite/HTTP RED→GREEN 核 mkcp 单项/组合原值与重复、DNS 字节边界、applied/saved 历史身份、当前资格、精确坏字段、ZIP 原 bytes/整包 null、query_only；PM 两 Go 包通过。PM 独立 r3 完成 X/Y 正常 Save/同 DB-key 新 Controller-profile回读、两完整14字段 Compile、单 POST/原 preview/Blob、同次两 Client ZIP原字节；固定官方 Core 消费原 Blob及ZIP第二原文件完整双向，AES 单错值零marker/恢复原Blob后双向及Y/资格通过。r2原curl28已据固定Core blocked target定位本人测试marker allow缺项，原件/封存保持。唯一W完整delivered且尚未accepted；PM从94c4d687自构建的一次VM23真实SSH/CLI bootstrap/Agent/systemd、显式单Push六阶段succeeded/applied及Node/Core revision身份、原applied Blob/同次ZIP第二原文件完整双向、AES唯一错值/原Blob恢复、Save-only Y/历史applied X/当前资格均经事前v5全量独审通过。1519源/五binary、九组21原canonical/auth/SSH/unit精确归回、八远端/三Controller进程退出及端口释放另核；VM23已由SUP亲核接回writer=null、稳定SUP保管；完整normal/PM最终产品review合格。PM负责原PR正常合并与唯一W验收，SUP核完整PM交付并接受PM，实际PR/Role状态取原Issue/消息箱。证据与边界见 docs/pm/PM15/workers/hy2-mkcp-legacy-native.md。 #2230 PM 独立 WS/TLS 用正常 Clients 核单 POST、完整预览、原 Blob、两 Client 同次 ZIP、格式与当前 Binding。证据见 docs/pm/PM15/workers/vless-tcp-mask-chain-native.md。 |
| Implementation paths | web/src/features/export/SubscriptionExportDialog.tsx; web/src/features/export/SubscriptionExportDialog.test.tsx; web/src/features/export/AllClientsExportDialog.tsx; web/src/features/export/AllClientsExportDialog.test.tsx; web/src/pages/ClientsPage.tsx; web/src/api/types.ts; web/src/api/ApiClient.ts; web/src/api/restApiClient.ts; web/src/api/unavailableApiClient.ts; web/src/api/mockApiClient.ts; web/src/api/staticExportAllClients.test.ts |
| Worker task | docs/pm/PM15/workers/all-clients-export.md;docs/pm/PM15/workers/vless-encryption-export.md;docs/pm/PM12/workers/hostname-binding.md;docs/pm/PM15/workers/hy2-gecko-native.md;docs/pm/PM15/workers/hy2-sudoku-native.md; docs/pm/PM15/workers/vless-tcp-sudoku-native.md; docs/pm/PM15/workers/vless-tcp-header-custom-native.md; docs/pm/PM15/workers/hy2-udp-header-custom-native.md; docs/pm/PM15/workers/hy2-udp-mask-chain-native.md; docs/pm/PM15/workers/vless-tcp-mask-chain-native.md; docs/pm/PM15/workers/hy2-mkcp-legacy-native.md |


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
| Responsibility | 正常/tasks保原最近列表，精确ID当前详情、持久日志与显式重连/分页回看。 |
| Input | GET /api/v1/tasks?limit=20；精确GET /tasks/{id}及/events cursor；URL task_id |
| Output | 九字段当前Task与独立有界日志UI |
| Caller / actor | React router/user interaction |
| Calls | C02-F76;C02-F56;C02-F57 |
| State / side effect | useTaskEvents初次GET后订阅SSE，Task/API切换与卸载清理、迟到隔离；opaque payload原样，sequence精确十进制string，日志按React文本。每页最多1024、Next释放旧页并保cursor、Replay归零、Reconnect保已读记录。读错保last known状态；关闭不取消后台/重放副作用，旧无日志为空。旧rich listTasks/getTask/watchTask仍unavailable。 Controller恢复通过原task_id链接/原GetTaskRecord消费同九字段、原持久历史与opaque payload；不解释新wire/log/phases或从旧payload恢复执行授权，本页面代码不改。 |
| Result / debug | 独立 /tasks 显示九字段及原始 JSON。node.push 另从该任务持久回执显示实际运行修订、同节点同修订的节点额度判断及缺证。 |
| Minimal verification | 按本函数明确行为选择最小验证；无固定单元/集成数量、覆盖率或形式 Gate。 #2018 PM独立预先输入/新DB-key正常executable与embedded SPA、真实SSH/CLI/UDS/Agent/Core成败、SQL后缀/分页/读错恢复/同库重开及GET零写零SSH通过；命令与原件见 docs/pm/PM00/workers/task-feedback.md#pm独立验收。 |
| Paths | web/src/pages/TasksPage.tsx; web/src/api; web/src/hooks;web/src/hooks/useTaskEvents.ts;web/src/api/taskEvents.ts;web/src/pages/TasksPage.test.tsx;web/tests/TasksPage.component.test.mjs |
| Worker task | C29-F17;docs/pm/PM00/workers/task-feedback.md;docs/pm/PM14/workers/controller-recovery.md |

## N00-F01 — `InitNode(config)`

| Field | Current contract |
|---|---|
| Owner | PM01 / Node Platform Foundation |
| Kind / points | service / 3 |
| Responsibility | 沿既有init生产入口初始化Node state；只为本次可证明新建的计数状态建立合法初值，已有历史计数保留，不扩发行/自下载/健康/完整Bootstrap。 显式Core/API共同提供时由同源writer写canonical Agent config；InitNodeDetailed保实际partial步骤。 |
| Input | 稳定node_id及canonical Agent config；DD bootstrap-managed外层显式绑定精确Node release、Core/API和已校验资产，仅组合接受26.7.28/26.9.9；公共Bootstrap请求仍26.7.28 |
| Output | InitResult；InitNodeDetailed保留本次已完成步骤及失败阶段 |
| Caller / actor | xnode bootstrap CLI;C07-F06 |
| Calls | N03-F01;N03-F02;N03-F04;N03-F05;N03-F12;N00-F02;N00-F03;N00-F04;N00-F05 |
| State / side effect | 原InitNode生产SQLite生命周期中，仅本次可证明新建的状态建立准确Node scope合法零directional/cycle/raw与空boot（未采样）。已有库保持原open/migrate/身份/关闭与成功语义，不新增counter读取gate、不补缺行、不改变既有counter任何字段；新建失败不报成功，不覆盖已有目标或历史sidecar。无通用初始化/修复框架；具体实现与证明见本任务。 旧无Core/API init行为和initial_counter原规则保持；Bootstrap外层拥有冲突/停止态归属门槛。 DD私有组合继续由原归属/停止态门槛约束，两固定Core复用slots.InstallCore；旧init、counter及version fallback不变。 |
| Result / debug | 可证明新建的状态初始化成功后同库准确Node counter可读；合法零/空boot不表示Core运行或限制执行。已有库沿原语义，缺counter不补0；canonical Agent配置writer仍未交。 |
| Minimal verification | 原init/counter/旧public Bootstrap行为保持；两固定Core CLI/chroot及selected Core归属检查，DD同v0.1.6精确发行管理/首次B0和PM不同输入组合按唯一DD合同固定版本复用。 |
| Paths | cmd/xnode; internal/node/install;internal/node/install/initial_counter.go;cmd/xnode/core_bootstrap.go;cmd/xnode/core_bootstrap_test.go |
| Worker task | docs/pm/PM03/workers/bootstrap-managed-node.md;docs/pm/PM14/workers/dd-reinstall.md |


## N00-F02 — `InstallAgent(binary)`

| Field | Current contract |
|---|---|
| Owner | PM01 / Node Platform Foundation |
| Kind / points | service / 3 |
| Responsibility | 安装 xnode-agent 与 xnode。 发行builder同head生成两架构xnode+Agent四资产、manifest及SHA256SUMS；Agent --version在读配置前即时退出。 |
| Input | binary path |
| Output | InstallResult |
| Caller / actor | xnode bootstrap CLI;N00-F01 |
| Calls | — |
| State / side effect | 仅操作本Function明确职责对应的领域状态或注入依赖；路径ownership见active_module_map。 |
| Result / debug | 显示版本 |
| Minimal verification | 见PM03 bootstrap-managed-node唯一任务：官方Core/同源health、真实systemd由PM验证；公开发行及HTTP→自下载最终验收分开记实。 |
| Worker task | docs/pm/PM03/workers/bootstrap-managed-node.md |


## N00-F03 — `InstallSystemdUnits(templates)` / `UnitInstaller.BindXrayService(binary, configPath)`

| Field | Current contract |
|---|---|
| Owner | PM01 / Node Platform Foundation |
| Kind / points | service / 3 |
| Responsibility | 安装所给 unit 模板；提供固定 xray.service 的单配置绑定。 |
| Input | unit templates；Xray 绑定接收已有绝对 binary 与有效单配置路径。配置有效性、停止态、文件独占和限制构造由 caller 负责。 纯RenderXrayUnit(binary, configPath)复用相同绝对路径与转义校验供DD包plan比较。 |
| Output | error；nil 只表示真实写入、daemon-reload 和加载来源核对成功，不表示启动/ready/运行 revision。 纯renderer返回UnitTemplate/error，无写盘或systemd副作用。 |
| Caller / actor | xnode bootstrap CLI;N04-F02;N00-F01;C26-F06 |
| Calls | — |
| State / side effect | Xray绑定只写unit、daemon-reload并核对FragmentPath及无DropInPaths；不启停/enable，不下载/生成配置或写运行状态；Agent路径保持。 Bootstrap的Agent显式root，After/Wants=xray，无Requires/PartOf；保既有默认unit语义。 DD BuildManagementPlan直接调用原纯renderer比较unit字节/摘要，不以Bind作预检。本次bootstrap-managed仅将自有且实际生成的Agent/Xray两unit显式0644；共享installer/global umask、原Bind及旧安装启停语义不变。 冷节点 sing-box 安装生成单配置 systemd unit。Agent 的 After/Wants 指向 sing-box.service。 |
| Result / debug | 固定 xray.service；env -u 清除 xray.location.confdir 与 XRAY_LOCATION_CONFDIR 后 exec binary run -config path。加载 FragmentPath 必须匹配写入文件且 DropInPaths 为空；拒绝 DryRun 与已有 drop-in，保留覆盖文件不删除。写入/reload/show 失败保留 cause；失败可能已写 unit/reload，不承诺回滚。 |
| Minimal verification | 原renderer转义/绝对路径/Bind检查与实际两unit0644、归属和同包依赖配对；DD同v0.1.6管理/恢复证明按唯一DD合同固定版本复用，不由纯生成推运行成功。 |
| Paths | cmd/xnode; internal/node/install;internal/node/install/xray_unit.go;internal/node/install/xray_unit_test.go |
| Worker task | docs/pm/PM03/workers/bootstrap-managed-node.md;docs/pm/PM14/workers/dd-reinstall.md |

具体签名、Reference 和证明见 [PM01 N00-F03](../pm/PM01/workers/n00-f03-xray-service-1188.md)。N04-F02 消费后负责启动及实际进程/状态核对。


## N00-F04 — `CreateNodeDirectories()`

| Field | Current contract |
|---|---|
| Owner | PM01 / Node Platform Foundation |
| Kind / points | service / 3 |
| Responsibility | 创建 etc/var/opt/run 路径。 |
| Input | 无 |
| Output | LayoutReport |
| Caller / actor | xnode bootstrap CLI;N00-F01 |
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
| Caller / actor | xnode bootstrap CLI;N00-F01 |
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
| Input | 已纳管 sing-box 的显式管理更新按固定源与实际 Core 配对：.16/1.14.5 → .17、.7/1.14.4 → .18、.18/1.14.4 → .19、引导 .20/1.14.6 → 管理 .21、管理 .21/1.14.6 → .22、管理 .18/1.14.4 → .23。相同 .18 前态按用途选 .19 或 .23；.23 取得额度 A 策略和客户端资格接收。核可信发行、目标两架构包、同 Node 归属与实际加载 Agent。 |
| Output | UpgradeResult 管理更新回执含实际两组件版本、SHA、加载进程及同 Node 核验结果。 |
| Caller / actor | xnode bootstrap CLI |
| Calls | — |
| State / side effect | 仅操作本Function明确职责对应的领域状态或注入依赖；路径ownership见active_module_map。 原 CLI 本地升级仍可用。管理更新经同目录原子发布与一次 Agent 重启，核对原 Core 代际、配置与同 Node 健康。 |
| Result / debug | 版本可回显 |
| Minimal verification | 按本函数明确行为选择最小验证；无固定单元/集成数量、覆盖率或形式 Gate。 |


## N01-F01 — `RunAgent(ctx context.Context, cfg AgentConfig) error`

| Field | Current contract |
|---|---|
| Owner | PM01 / Node Platform Foundation |
| Kind / points | orchestrator / 5 |
| Responsibility | 装配同库snapshot、deploy.apply及唯一连续traffic owner，管理请求/周期与排空退出。 本题traffic.eligibility.apply与周期/deploy.apply共用现唯一连续owner；资格保存/评估/执行不另起mutation线程。 新增A请求进入现owner，与周期/Apply/F12串行；无另一个scheduler。 用同DB/startedAt/canonical Core API注册agent.health；不改变连续owner缺source unavailable。 新增只读确认与原Apply/tick/A/B共用同一串行owner；RunAgent把该provider注入原snapshot。 本次注册traffic.reset到现连续owner，不另开writer/scheduler。 #2048原同owner首个/正常tick先独立A短事务（#2160共享四kind）再原采集施限；同owner只读Node A cycle collector，无第二scheduler/writer。 绑定XrayOnline到原snapshot，原owner串行只读请求取得GetAllOnlineUsers并按同代配对身份映射。 |
| Input | 已由唯一 canonical 路径严格加载的 AgentConfig；进程 main 调用 N01-F02，RunAgent 消费该值。 同一Meta资格adapter、effective full reader/显式install resolver及资格请求。 新增明确reset_policy的五字段traffic.policy.apply独立A请求（严格旧四字段仍读且保已收计划），与原F12同一metadata adapter/effective reader；不新增canonical配置字段。 snapshot新增同owner只读确认请求，消费现effective reader、准确已提交counter与实际Core/source；不增canonical配置字段。 #2048复用caller-owned同DB的当前/最近fixed/daily/weekly/monthly进度；无canonical配置、Bundle或其他计划来源。 附属XrayOnline只读请求使用同owner亲历实际安装的source/file/boot与canonical Core/API，不增加配置字段。 |
| Output | error 资格请求返回真实保存/适用/当前执行/cause结果；原Apply/snapshot/日常结果保留。 独立A请求保目标/content ID/保存/适用/执行/安全部分报告及cause，只有本次有效F05 Complete才执行complete。 独立RuntimeConfirmation只返回安全当前值/unknown或安全分段错误，原Apply/资格/A/周期结果保持。 fixed/daily/weekly/monthly到期commit/pending与那次complete/partial/unavailable分列；snapshot额外返回安全可缺NodeACycleObservation，不确认当前执行。 独立XrayOnline保Node/source/revision/Core/version/observed_at与去重ClientIDs，缺证/未启用/RPC失败只影响该段。 |
| Caller / actor | systemd xnode-agent service |
| Calls | N01-F02;N03-F01;N03-F02;N02-F01;N01-F03;N02-F02;N02-F03;N03-F04;N02-F08;N10-F07;N02-F09;N02-F07;N01-F04;N02-F12;N04-F06;N09-F04;N02-F20;N02-F21 |
| State / side effect | RunAgent全生命周期唯一连续owner串行承载现deploy.apply与traffic周期；同库Meta/Running/Policy/Counter/Reports，实际loaded Core、canonical API和immutable完整source/maps严格配对。独立Apply先终止旧窗口且每请求Previous=nil；无持久或跨独立调用成功cache。仅本人亲历完整成功Apply/F05或原confirmed完整来源加当前限制经真实Restore/Install/F05重建，才能建立连续窗口并原样保留F05 Complete。旧row/PID/文件/用户集仅作一致性检查，不证明完整revision。source/API/maps失配或缺源/legacy/旧四字段时日常unavailable，snapshot/独立Apply保持。失效先撤收据，有严格有效输入时至多一次受控恢复；失败保原cause/partial，停止未知窗口自动mutation，不每tick无限重建。窗口内真实CollectTrafficOnce→当前完整策略/准确已提交Node CycleUsage/now评估F01→PrepareEffectiveConfig→F05，Controller离线仍执行A/最近B/本地expiry；原非reset采集/施限不重置lifetime/cycle/raw、不回退当前策略、不补默认policy。退出停止接收并排空owner/handlers后关闭同库DB。traffic与F12共用owner；health已有独立只读注册，cert/cleanup未接；本题traffic.reset接同owner。 本题接收资格保存后立即用当前source+effective full policy执行。不同F12按owner成功保存顺序取最近；Push只提供未收F12成员的B种子。独立Apply Previous=nil不变；partial最多一次恢复失败blocked，duplicate资格不解锁/重试恢复；取消排空后关闭同库DB。 新资格请求的生产注册/fixture验证独立在本任务，不重跑既有完整自治矩阵；blocked约束限当前owner，Agent新生命周期保现fresh来源规则。 A请求先同库成功保存A/mode再复用当前source配对与reconcile(false)→F01/F05/有界恢复；保存不清旧有效窗口，失配/partial沿原规则失效，blocked时仍可保存但不解锁。原Push安装resolver也投影独立A和B。退出排空接受的新A请求后再关DB；缺源与缺node counter保unavailable，不猜运行。 本题确认资格仅来自本人整体成功Apply的有效连续窗口；正常无错周期/A/B可以延续，重启、失效/错误后的恢复窗口不能补原Push。观察不改window/blocked、不采集/保存/Apply/F05/reconcile/Restore；读取当前effective A/B及准确已提交CycleUsage，以结束now纯F01完整配对已执行plan，核原source、actual binding/API/文件、真实handler/users和前后boot。A拒绝须业务handler全无且管理handler保留，no_members保handler；读错不作空。失配/限制未执行仍unknown；无持久或跨独立调用成功cache。 本次manual NodeA reset同owner：短事务清准确A cycle/记录epoch，保所有history/raw/B；随后当前限制reconcile(false)，blocked不解锁，失败保commit/cause。 #2048首个及正常tick在blocked/source/Collect之前调用N06-F11；latest到期准确A cycle与last逻辑边界/实际commit/next/pending同短WithStateTx，仅推进一次。随后本owner原Collect/F01/F05，失败保那次unavailable/partial，结果写失败保pending及cause；普通后续tick不覆盖历史。重复同步、同计划quota编辑/关闭恢复、同边界tick/重启及时间回退不重清新量；auto不改manual epoch、不解除blocked、不改变原有界恢复。NodeACycle只读队列同owner读取，不做due/Collect/F01/F05或恢复。 onlineGeneration仅在原写路径真实Install返回点保内存source/file/boot事实，不是缓存在线数；不依赖quotaComplete/allow、RuntimeConfirmation或confirmable。只读前后核loaded绑定、固定运行版本、有效文件、实际level online能力与同代，完整key精确映射同次身份，未知key整段unavailable。请求不Collect/reconcile/Apply/Restore、不改window/blocked；未启用只影响online，不加入原MatchRuntimeSource流量gate或重建旧合法配置。 同RunAgent注册cert.policy.apply/issue/renew，持有cert.Service的RecoverInterrupted、RunDaily与Drain；退出取消并收完证书作业及owner/handlers后关DB，恢复损坏仅本域unavailable；canonical AgentConfig不增字段。 同RunAgent注册state.export和只准备交回的state.import，共享原owner/cert.Service/DB；Node完整换库由进程外CLI在本Agent真实退出后进行，新RunAgent重新构造全部holder，不能只换repository指针。 #2143原唯一连续owner消费同源九字段策略/typed service来源，仍由原Install/F05持串行窗口，不新建owner或依赖Controller DB。 sing-box 使用依实际 Core 选择的原 agent.health/snapshot 与 deploy.apply。Node 独占段核候选及实际管理代际，正式应用、计量和施限待完整 provider。 已管 sing-box 的管理 .21 在原 registry 注册 traffic.policy.apply。与该 Core 的现有独占部署候选共用同一锁，由真实目标校验后的存储提供持久接收，计量缺失返回 execution:unavailable/failure_phase:accounting。 管理 .22 同样注册 traffic.eligibility.apply，复用同一独占锁、目标校验和独立资格存储。 |
| Result / debug | snapshot保原command.xui/v1关联与snapshot.xui/v1五段，增加可缺runtime_confirmation安全独立段；ok仍非ready。deploy.apply真实整体/阶段/partial结果与ok=false/data保持。 新可缺node_a_cycle只表安全计划/历史进度与观察时间，旧五段/确认保持。 xray_online只输出有限安全原因：source_unavailable/not_enabled/unsupported/generation_changed/read_failed/identity_unknown；内部cause保留，无IP/boot/file/API/认证公开。 |
| Minimal verification | 固定官方Core/SQLite/RunAgent/UDS证明未启用、成功空、外部换代与真实配额报告失败仍可独立读取；真实外部VM VLESS同源双流/跨入站与HY2、CLI→raw→HTTP→正常Dashboard、关流到0/失败恢复/同DB-key重开及PM独立新输入亲验材料见 docs/pm/PM09/workers/node-online-observation.md。 原Apply/A-B/计量与fixed周期证明仍取各原任务，不重跑旧矩阵。 #2160已通过shared日周月边界/短月恢复/纳秒与fixed兼容、原A/B真实SQLite后段回滚/迟报/重复/重开、正常两页和官方Core。PM派前不同Ibis literal/新DB-key独立亲验A离线/B正常cadence、当次收据、四纯GET/26表差量归因、真读错恢复/六控件、同key新PID与原calendar载体；原失败和范围见[日历合同](../pm/PM10/workers/calendar-auto-cycle.md#pm-独立验收与产品收口)。旧完整恢复/WARP矩阵按未变版本复用。 |

当前生产任务：[Node A读取与显式周期重置 #1831](../pm/PM10/workers/node-a-traffic.md)。
| Worker task | docs/pm/PM10/workers/node-a-traffic.md;docs/pm/PM10/workers/node-a-auto-cycle.md;docs/pm/PM09/workers/node-online-observation.md;docs/pm/PM12/workers/node-certificate-autonomy.md;docs/pm/PM14/workers/node-recovery.md;docs/pm/PM10/workers/calendar-auto-cycle.md |
| Paths | cmd/xnode-agent;internal/node/agent;cmd/xnode;internal/node/agent/run.go;internal/node/agent/traffic_runtime.go;internal/node/agent/node_cycle.go;internal/node/agent/online_observation.go;internal/node/agent/online_observation_integration_test.go;internal/node/agent/runtime_state.go;internal/node/ipc/telemetry/state_handler.go |

## N01-F02 — `LoadAgentConfig()`

| Field | Current contract |
|---|---|
| Owner | PM01 / Node Platform Foundation |
| Kind / points | service / 3 |
| Responsibility | 严格解码 traffic/path 与 nested `core.type`/`core.api_address`，形成 core-neutral AgentConfig；接受 xray 或 sing-box。 |
| Input | /etc/xui/agent/config.json |
| Output | AgentConfig |
| Caller / actor | N01-F01; xnode snapshot/deploy apply CLI ;xnode agent health CLI |
| Calls | — |
| State / side effect | Agent与CLI均复用唯一/etc/xui/agent/config.json严格读取；CLI只用已解析IPCSocketPath转发，deploy不加入Core/binary/config/API字段或env/alternate-file fallback。原schema、默认与失败合同保持。 |
| Result / debug | strict JSON；traffic 默认 5s；core.type（xray 或 sing-box） 与 loopback core.api_address 必填且无默认端口；失败 node.agent_config_load_failed |
| Minimal verification | 按本函数明确行为选择最小验证；无固定单元/集成数量、覆盖率或形式 Gate。 |


## N01-F03 — `StartSchedulers(ctx)`

| Field | Current contract |
|---|---|
| Owner | PM01 / Node Platform Foundation |
| Kind / points | service / 3 |
| Responsibility | 以唯一连续运行owner串行执行现Apply与traffic采集/当前限制；其他规划scheduler尚未接通。 本题traffic.eligibility.apply与周期/deploy.apply共用现唯一连续owner；资格保存/评估/执行不另起mutation线程。 新增A请求进入现owner，与周期/Apply/F12串行；无另一个scheduler。 新增只读确认与原Apply/tick/A/B共用同一串行owner；RunAgent把该provider注入原snapshot。 本次同owner串行清准确Node A周期并立即按当前限制执行，历史/raw/B保持。 #2048原同owner首个/正常tick先独立A短事务（#2160共享四kind）再原采集施限；同owner只读Node A cycle collector，无第二scheduler/writer。 |
| Input | 同一Node DB的Meta node.id/Running/Counter/Policy/Reports；canonical AgentConfig含显式Xray API与正traffic interval；真实runtime/Stats、immutable原Bundle完整配置/NodeID/Core/revision/maps/成员。由RunAgent构造唯一owner，不注入空policy或伪runtime。 同一Meta资格adapter、effective full reader/显式install resolver及资格请求。 新增明确reset_policy的五字段traffic.policy.apply独立A请求（严格旧四字段仍读且保已收计划），与原F12同一metadata adapter/effective reader；不新增canonical配置字段。 snapshot新增同owner只读确认请求，消费现effective reader、准确已提交counter与实际Core/source；不增canonical配置字段。 本次明确本机NodeID的manual reset请求与现Apply/A/B/tick共用同owner，无新canonical字段。 #2048复用caller-owned同DB的当前/最近fixed/daily/weekly/monthly进度；无canonical配置、Bundle或其他计划来源。 |
| Output | 启动生命周期与error；内部周期保真实采集/F05/恢复reports及原cause。日常unavailable不使snapshot/独立Apply失效，原周期结果仍内部使用；资格响应按本命令安全wire。 资格请求返回真实保存/适用/当前执行/cause结果；原Apply/snapshot/日常结果保留。 独立A请求保目标/content ID/保存/适用/执行/安全部分报告及cause，只有本次有效F05 Complete才执行complete。 独立RuntimeConfirmation只返回安全当前值/unknown或安全分段错误，原Apply/资格/A/周期结果保持。 本次reset返回独立事务commit/epoch/提交点周期及真实当前限制执行/安全部分报告/原cause，不证明后续当前值。 fixed/daily/weekly/monthly到期commit/pending与那次complete/partial/unavailable分列；snapshot额外返回安全可缺NodeACycleObservation，不确认当前执行。 |
| Caller / actor | N01-F01;N02-F09;N02-F03;N10-F03;N02-F12;N10-F06;N09-F03;N09-F04 |
| Calls | N05-F01;N06-F01;N12-F06;N06-F11;N06-F05;N03-F24;N04-F05;N04-F10;N07-F04;N08-F06;N08-F04;N05-F08;N09-F05;N04-F03;N12-F04 |
| State / side effect | RunAgent全生命周期唯一连续owner串行承载现deploy.apply与traffic周期；同库Meta/Running/Policy/Counter/Reports，实际loaded Core、canonical API和immutable完整source/maps严格配对。独立Apply先终止旧窗口且每请求Previous=nil；无持久或跨独立调用成功cache。仅本人亲历完整成功Apply/F05或原confirmed完整来源加当前限制经真实Restore/Install/F05重建，才能建立连续窗口并原样保留F05 Complete。旧row/PID/文件/用户集仅作一致性检查，不证明完整revision。source/API/maps失配或缺源/legacy/旧四字段时日常unavailable，snapshot/独立Apply保持。失效先撤收据，有严格有效输入时至多一次受控恢复；失败保原cause/partial，停止未知窗口自动mutation，不每tick无限重建。窗口内真实CollectTrafficOnce→当前完整策略/准确已提交Node CycleUsage/now评估F01→PrepareEffectiveConfig→F05，Controller离线仍执行A/最近B/本地expiry；原非reset采集/施限不重置lifetime/cycle/raw、不回退当前策略、不补默认policy。退出停止接收并排空owner/handlers后关闭同库DB。traffic与F12共用owner；health已有独立只读注册，cert候选短提交已接，cleanup未接；本题traffic.reset接同owner。 本题接收资格保存后立即用当前source+effective full policy执行。不同F12按owner成功保存顺序取最近；Push只提供未收F12成员的B种子。独立Apply Previous=nil不变；partial最多一次恢复失败blocked，duplicate资格不解锁/重试恢复；取消排空后关闭同库DB。 新资格请求的生产注册/fixture验证独立在本任务，不重跑既有完整自治矩阵；blocked约束限当前owner，Agent新生命周期保现fresh来源规则。 A请求先同库成功保存A/mode再复用当前source配对与reconcile(false)→F01/F05/有界恢复；保存不清旧有效窗口，失配/partial沿原规则失效，blocked时仍可保存但不解锁。原Push安装resolver也投影独立A和B。退出排空接受的新A请求后再关DB；缺源与缺node counter保unavailable，不猜运行。 本题确认资格仅来自本人整体成功Apply的有效连续窗口；正常无错周期/A/B可以延续，重启、失效/错误后的恢复窗口不能补原Push。观察不改window/blocked、不采集/保存/Apply/F05/reconcile/Restore；读取当前effective A/B及准确已提交CycleUsage，以结束now纯F01完整配对已执行plan，核原source、actual binding/API/文件、真实handler/users和前后boot。A拒绝须业务handler全无且管理handler保留，no_members保handler；读错不作空。失配/限制未执行仍unknown；无持久或跨独立调用成功cache。 本次manual NodeA reset同owner：短事务清准确A cycle/记录epoch，保所有history/raw/B；随后当前限制reconcile(false)，blocked不解锁，失败保commit/cause。 #2048首个及正常tick在blocked/source/Collect之前调用N06-F11；latest到期准确A cycle与last逻辑边界/实际commit/next/pending同短WithStateTx，仅推进一次。随后本owner原Collect/F01/F05，失败保那次unavailable/partial，结果写失败保pending及cause；普通后续tick不覆盖历史。重复同步、同计划quota编辑/关闭恢复、同边界tick/重启及时间回退不重清新量；auto不改manual epoch、不解除blocked、不改变原有界恢复。NodeACycle只读队列同owner读取，不做due/Collect/F01/F05或恢复。 证书候选经InstallCertificateFiles队列与Apply/A/B/reset/tick串行；DNS/CA在owner外，活跃消费路径先Stop零PID、F05安装、重读source/当前限制后原rebuild/Restore；失败用本次F05文件备份恢复再有界当前限制恢复，失败blocked。首次未消费文件installed/unloaded，不要求confirmed source；新窗口不confirm旧Push，counter/raw/source不清。 Node备份/恢复捕获也沿此owner；先在owner外关闭cert准入并取消/排空作业，再本owner最后非reset采集/停止Core/一致复制。backup复制后恢复当前限制、压缩在owner外；prepare冻结至外层CLI退出本Agent。新代首轮实际受限Restore/Install/F05结果只写本次原恢复ID一次，不把原Push确认恢复。 #2165 仅薄注册core.install installer；下载/安装在连续traffic owner外，不迁移normal service或改配置源。Apply仍原owner内选择trusted已装target；new Agent/current source-current limits rebuild不继承旧Push确认。 |
| Result / debug | 现周期/资格/A动作保真实阶段与cause；运行确认unknown原因限定no_live_window/window_invalid/limits_unconfirmed，provider错以runtime_confirmation安全code暴露，内部保cause。 scheduled事务失败保真实cause；到期结果记录失败为reset_result，旧pending保留。 |
| Minimal verification | 本题最小真实证明与固定验收见[运行确认任务](../pm/PM09/workers/runtime-confirmation.md#执行与交付证据)：同owner/官方Core/CLI/SSH/parser/Task，当前A/B与unknown边界；system-manager隔离不证明宿主systemd或Bootstrap。 #2048 fixed实际行为、正常UI/原同步/VM离线Core、真实事务回滚及同库历史读回的独立证明见[唯一任务](../pm/PM10/workers/node-a-auto-cycle.md#pm-独立验收与产品收口)。 #2160已通过shared日周月边界/短月恢复/纳秒与fixed兼容、原A/B真实SQLite后段回滚/迟报/重复/重开、正常两页和官方Core。PM派前不同Ibis literal/新DB-key独立亲验A离线/B正常cadence、当次收据、四纯GET/26表差量归因、真读错恢复/六控件、同key新PID与原calendar载体；原失败和范围见[日历合同](../pm/PM10/workers/calendar-auto-cycle.md#pm-独立验收与产品收口)。旧完整恢复/WARP矩阵按未变版本复用。 #2165 必要source/effective/recovery/record及strict receipt、固定计划/slot/两目标映射/完整REST-Web均独立通过；PM派前不同业务输入与正式自构建完整正常现场、144原件/双SQLite/当前限制/一次旧pair恢复/同库重开及先限资源保全已核，精确证据/原失败/arm64构建边界见 docs/pm/PM07/workers/normal-core-update.md。 |

当前生产任务：[Node A读取与显式周期重置 #1831](../pm/PM10/workers/node-a-traffic.md)。
| Worker task | docs/pm/PM10/workers/node-a-traffic.md;docs/pm/PM10/workers/node-a-auto-cycle.md;docs/pm/PM12/workers/node-certificate-autonomy.md;docs/pm/PM14/workers/node-recovery.md;docs/pm/PM10/workers/calendar-auto-cycle.md |
| Paths | cmd/xnode-agent;internal/node/agent;internal/node/agent/run.go;internal/node/agent/traffic_runtime.go;internal/node/agent/node_cycle.go;internal/node/agent/runtime_state.go;internal/node/cert/recovery_state.go |

## N01-F04 — `AgentHealth()`

| Field | Current contract |
|---|---|
| Owner | PM01 / Node Platform Foundation |
| Kind / points | service / 3 |
| Responsibility | 返回原五字段；同DB Ping、实际 Core probe。Xray 使用 systemctl 与非 reset Stats RPC，sing-box 使用显式 loopback `/version`。 |
| Input | caller-owned DB、Core health probe |
| Output | AgentHealth |
| Caller / actor | N02-F07;N01-F01 |
| Calls | N04-F06 |
| State / side effect | 只读健康不建立业务revision/source/计量ready，不吞任意probe错误。 |
| Result / debug | 只有实际完成的inactive检查映射成功unhealthy；取消/无法执行/Stats超时或协议错误保partial+cause/ok=false。 |
| Minimal verification | 见PM03 bootstrap-managed-node唯一任务：官方Core/同源health、真实systemd由PM验证；公开发行及HTTP→自下载最终验收分开记实。 |
| Worker task | docs/pm/PM03/workers/bootstrap-managed-node.md |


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
| Input | exact命令名/command.Handler；RunAgent绑定同一deployment service的handler。 |
| Output | 注册成功或重复注册DomainError；原handler保持。 |
| Caller / actor | N01-F01 |
| Calls | — |
| State / side effect | 进程内registry仅注册/查找exact名；本结果RunAgent注册snapshot与deploy.apply，副作用在领域service，无每连接第二实例/应用锁。 |
| Result / debug | 重复命令失败启动 |
| Minimal verification | 按本函数明确行为选择最小验证；无固定单元/集成数量、覆盖率或形式 Gate。 |


## N02-F03 — `HandleCommand(conn)`

| Field | Current contract |
|---|---|
| Owner | PM01 / Node Platform Foundation |
| Kind / points | service / 3 |
| Responsibility | 解码请求、调用 handler、编码响应。 |
| Input | UDS connection；core.install 的 private frozen 内核/version/native asset payload 由 CLI 准备，原 Xray wire、command/framing/request 关联不变。 |
| Output | CommandResponse：成功ok=true/data；失败ok=false/error，handler同时返回有效JSON时保原data。 |
| Caller / actor | N01-F01 |
| Calls | N02-F04;N02-F06;N02-F05;N02-F07;N02-F08;N02-F09;N02-F10;N02-F12;N02-F13;N02-F14;N02-F15;N02-F16;N02-F17;N02-F18;N02-F19;N02-F20;N02-F21;N02-F22;N02-F23;N07-F02;N07-F07;N08-F04;N09-F02;N11-F01;N11-F05;N11-F06;N11-F07;N06-F01;N06-F05;N01-F03 |
| State / side effect | 原NDJSON/version/registry/panic/error安全映射保持。handler返回有效JSON response与error时同时传data与原安全error、ok=false；nil response失败不造data；有效JSON null也保留，runtime.status既有失败null可到caller；response数据不决定整次成功。ServeCommands仍独立dispatch连接，Apply窗口由唯一领域service控制；Agent取消与正在执行handler/DB生命周期按本结果实际接法同步。 本题新增traffic领域薄adapter（路径owner PM10）只调用N01-F03唯一owner；common framing/version/原安全error和失败data不变。命令表其它未注册项不冒充交付。 新增PM10 policy_handler严格四字段A载荷，只调用N01-F03；traffic.policy.apply不接受raw四/七字段文档或B/maps/认证作为该新命令输入，原ApplyPolicyDocument内部兼容leaf保留。原framing/有效失败data/非零CLI退出不变。 本题N02-F12的有效失败data继续原样保留；common wire不变。 本题实际注册cert.policy.apply/issue/renew；policy领域closure直调N09-F02，issue/renew分别经N02-F13/F14，不以命令表推其余注册完成。 #2165 仅薄core.install→现N07-F02；不加handler内Apply/Stop/Save，未知旧command保原unsupported，不引入第二协议。 管理 .21 为已管 sing-box 使用同一 traffic.policy.apply 薄 handler 和原八字段回执；命令与实际部署候选共享独占锁，返回已持久接收及计量阶段不可用。 管理 .22 复用 traffic.eligibility.apply 薄 handler 和原九字段回执，保成功接收后的计量失败。 |
| Result / debug | request_id原关联；部署错误保真实partial data与安全CommandError，不泄露cause/认证/完整配置或策略。 |
| Minimal verification | 本能力真实公开init/同库counter、显式A/B保存重读、SSH/CLI/UDS/Agent/官方Core及逐Node执行/partial证据与PM独立验收见[唯一任务](../pm/PM10/workers/explicit-policy-entry.md#执行与交付证据)。不预置策略/counter冒首次Push，不重跑历史完整矩阵。 #2165 必要source/effective/recovery/record及strict receipt、固定计划/slot/两目标映射/完整REST-Web均独立通过；PM派前不同业务输入与正式自构建完整正常现场、144原件/双SQLite/当前限制/一次旧pair恢复/同库重开及先限资源保全已核，精确证据/原失败/arm64构建边界见 docs/pm/PM07/workers/normal-core-update.md。 |
| Worker task | docs/pm/PM10/workers/explicit-policy-entry.md;docs/pm/PM12/workers/node-certificate-autonomy.md |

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
| Responsibility | Invoke an AgentHealthProvider callback injected during N01 startup; N02 does not import N01. RunAgent生产注册，CLI xnode agent health --json沿canonical reader/UDS/common envelope消费。 |
| Input | CommandRequest |
| Output | AgentHealth |
| Caller / actor | N02-F03;C07-F08;N01-F01 |
| Calls | N01-F04 |
| State / side effect | 只做注册/传输适配；副作用由所列领域callee负责。 |
| Result / debug | 成功健康查询包含core_type/core_healthy及部分字段；组件unhealthy不使dispatcher丢弃data。 |
| Minimal verification | 见PM03 bootstrap-managed-node唯一任务：官方Core/同源health、真实systemd由PM验证；公开发行及HTTP→自下载最终验收分开记实。 |
| Worker task | docs/pm/PM03/workers/bootstrap-managed-node.md |


## N02-F08 — `NewSnapshotHandler(provider NodeSnapshotProvider) command.Handler`

| Field | Current contract |
|---|---|
| Owner | PM09 / Telemetry, Events & Dashboard Read Models |
| Kind / points | transport / 3 |
| Responsibility | 将同一N10-F07观察编码为原snapshot.xui/v1 JSON，独立适配五源及可缺扩展。 |
| Input | 非nil NodeSnapshotProvider（真实 N10-F07 service）；handler 接收 context.Context 与完整 CommandRequest JSON，snapshot 命令无业务参数；request 版本/公共信封/分帧由 N02-F03/F04负责，data 版本由本 handler 提供。 同一service可含XrayOnline collector；无新命令/参数。 |
| Output | data.schema_version=snapshot.xui/v1及原system/xray/running_config/traffic/certificates五段不变；新增可缺runtime_confirmation，同为value/duration_ns/error。返回[]byte,error适配command.Handler。 #2048可缺独立node_a_cycle同value/duration_ns/error形态，value明确九字段node_id/reset_policy/plan_id/next_reset_at/last_reset_at/last_committed_at/execution/failure_phase/observed_at；UTC时间，未发生值null，关闭plan/next为null、最近进度为历史。 可缺xray_online沿相同value/duration_ns/error形态，成功值含Node/source/revision/Core/version/observed_at与排序去重ClientID列表。 可缺certificate_autonomy沿value/duration_ns/error，安全NodeID/observed_at/profiles与收到、last/current/check操作结果；错误固定certificate_autonomy.read_failed，无secret/raw。 traffic沿同一共享DTO携可缺显式recovery；旧五段/可缺扩展、原scope值与逐行时间保持。 #2160 node_a_cycle.reset_policy支持fixed三键和daily/weekly/monthly两键；日历不输出interval_seconds:0，原外层与九字段观察不变。 可缺 `sing_box` 管理段沿同一段 envelope，值为 PID、版本、boot ID、binary/配置 SHA256 和 loopback API 地址。独立错误为 `sing_box.runtime_unavailable`。 |
| Caller / actor | N02-F03;N01-F01;C07-F08 |
| Calls | N10-F07 |
| State / side effect | constructor 只绑定；每次调用一次 GetNodeSnapshot(ctx)，原传context；只做wire适配、不写状态、不缓存、不注册或拥有provider生命周期；N01-F01 负责生产构造、registry 注册及 DB/provider 生命周期；多源及DB/文件观察非原子。 新段仅安全typed投影；unknown为正常观察，provider错误只回固定runtime_confirmation阶段码，内部cause保持，五段独立错误不被新段污染。 NodeACycle只投影safe typed九字段，读错固定node_a_cycle.read_failed阶段码/安全文案，完整cause只内部；不泄路径/SQL/Core配置/凭据，不污染其他段或确认。 xray_online provider错误只编码固定有限安全原因，内部cause可追溯，失败value不可消费；不出IP/boot/file/API/认证。合法空[]仅由可信同代已启用RPC成功产生，ok只表JSON输出成功。 |
| Result / debug | CMD_SNAPSHOT；整体ok仅表示JSON输出成功，不表示ready/confirmed。新段不输出原配置/策略/Plan/maps/tag/email/API/binary/config路径或认证；原五段value/error及合法空保持。请求解码/编码错误仍为handler error。 xray_online错误不污染其他段/整体成功JSON，旧Agent缺段不造0。 |
| Minimal verification | 固定官方Core/SQLite/RunAgent/UDS证明未启用、成功空、外部换代与真实配额报告失败仍可独立读取；真实外部VM VLESS同源双流/跨入站与HY2、CLI→raw→HTTP→正常Dashboard、关流到0/失败恢复/同DB-key重开及PM独立新输入亲验材料见 docs/pm/PM09/workers/node-online-observation.md。 #2160已通过shared日周月边界/短月恢复/纳秒与fixed兼容、原A/B真实SQLite后段回滚/迟报/重复/重开、正常两页和官方Core。PM派前不同Ibis literal/新DB-key独立亲验A离线/B正常cadence、当次收据、四纯GET/26表差量归因、真读错恢复/六控件、同key新PID与原calendar载体；原失败和范围见[日历合同](../pm/PM10/workers/calendar-auto-cycle.md#pm-独立验收与产品收口)。旧完整恢复/WARP矩阵按未变版本复用。 |
| Worker task | N02-F08;docs/pm/PM10/workers/node-a-auto-cycle.md;docs/pm/PM09/workers/node-online-observation.md;docs/pm/PM12/workers/node-certificate-autonomy.md;docs/pm/PM14/workers/node-recovery.md;docs/pm/PM10/workers/calendar-auto-cycle.md |
| Paths | internal/node/ipc/telemetry/snapshot_handler.go;internal/node/ipc/telemetry/snapshot_handler_test.go |

## N02-F09 — `HandleDeployApply(req)`

| Field | Current contract |
|---|---|
| Owner | PM08 / Node Core Runtime & Deployment Apply |
| Kind / points | transport / 3 |
| Responsibility | 解码唯一Bundle路径并调用真实单配置Apply service；保安全部分结果及error，公共framing在N02-F03。 |
| Input | command.xui/v1 deploy.apply请求，payload={"bundle_path":"/absolute/path/to/uploaded/bundle.json"}；provider由RunAgent绑定。 |
| Output | 安全data对象：apply为原bundle.ApplyResult，enforcement为原候选完整quota.ApplyReport，recovery为安全恢复投影，failure_phase为真实层阶段；与原Go error一起返回。 |
| Caller / actor | N02-F03;N01-F01 |
| Calls | N01-F03 |
| State / side effect | 不拥有DB/策略/限制业务；RunAgent注入同一连续owner的ApplyProvider，owner串行进入原ApplyService。RunAgent全生命周期唯一连续owner串行承载现deploy.apply与traffic周期；同库Meta/Running/Policy/Counter/Reports，实际loaded Core、canonical API和immutable完整source/maps严格配对。独立Apply先终止旧窗口且每请求Previous=nil；无持久或跨独立调用成功cache。只编码原安全Apply/report/recovery事实，不输出Plan/完整配置/认证/策略；失败与partial保留，不借旧行补运行身份。 sing-box 使用同一 ApplyService 的独占候选校验，返回已观察的阶段和明示 accounting 未应用。 |
| Result / debug | CMD_DEPLOY_APPLY；稳定node.deploy_apply_failed/Bundle apply failed与安全context，data保持实际阶段及部分候选/恢复报告。 |
| Minimal verification | 按本函数明确行为选择最小验证；无固定单元/集成数量、覆盖率或形式 Gate。 |


## N02-F10 — `HandleRuntimeStatus(req)`

| Field | Current contract |
|---|---|
| Owner | PM08 / Node Core Runtime & Deployment Apply |
| Kind / points | transport / 3 |
| Responsibility | CMD_RUNTIME_STATUS |
| Input | CommandRequest |
| Output | *RunningConfigState；缺记录nil,nil（IPC为null），仅原始持久事实。 |
| Caller / actor | N02-F03 |
| Calls | N07-F01 |
| State / side effect | 只做runtime.status注册/传输适配，读取原单例持久事实；缺记录null，旧active只为未核实source，原错误保持。不是完整revision/当前限制证明；生产snapshot新确认使用独立同owner段。 |
| Result / debug | CMD_RUNTIME_STATUS |
| Minimal verification | 按本函数明确行为选择最小验证；无固定单元/集成数量、覆盖率或形式 Gate。 |

具体可调用合同与最小证明见 [PM08 #1182](../pm/PM08/workers/running-state-1182.md)。单例字段为 sourceRevisionId/requestedRevisionId/runningRevisionId、coreType/coreVersion/binaryPath/configPath、runtimeState/status；旧 active 仅未核实来源，读取错误保留 cause，不据 PID 或文件推定已应用。本片只有真实存储与 service→runtime.status/PM09 collector，生产 Agent composition 和完整 Apply 尚未交付。


## N02-F12 — `HandleTrafficReset(req)`

| Field | Current contract |
|---|---|
| Owner | PM10 / Traffic, Quota & Node Autonomy |
| Kind / points | transport / 3 |
| Responsibility | 重置本地节点A周期并重算有效限制。 |
| Input | traffic.reset命令，payload精确且唯一{node_id:string}；拒绝缺失/null/未知/重复/尾值，写前核本机身份。 |
| Output | typed安全NodeResetResponse；error和有效data同时保留，CLI原raw输出及非零退出不丢已提交事实。 |
| Caller / actor | N02-F03;N01-F01 |
| Calls | N01-F03 |
| State / side effect | 薄handler只注入现同owner provider；无直接并行SQL/Core执行，不修改common framing。 |
| Result / debug | CMD_TRAFFIC_RESET |
| Minimal verification | 按本函数明确行为选择最小验证；无固定单元/集成数量、覆盖率或形式 Gate。 |
| Worker task | docs/pm/PM10/workers/node-a-traffic.md |

## N02-F13 — `certificates.Register 中 cert.issue handler`

| Field | Current contract |
|---|---|
| Owner | PM12 / Domain, Cloudflare & Certificate Autonomy |
| Kind / points | transport / 3 |
| Responsibility | 原registry/UDS到真实cert.Service薄适配。 |
| Input | 原command.xui/v1 envelope与strict领域payload：仅profile_id required非空 |
| Output | OperationResult JSON；失败可带有效data并非零CLI退出 |
| Caller / actor | N02-F03 |
| Calls | N09-F03 |
| State / side effect | 只解析本域payload/调用service/编码；strict拒未知、invalid类型/required缺项，不加alias；safe CMD_CERTIFICATE node.certificate_failed，保内部cause。canonical AgentConfig/framing/Task九字段不改。 |
| Result / debug | CMD_CERTIFICATE / node.certificate_failed |
| Minimal verification | cmd/xnode cert CLI与原VM Task/SSH/UDS材料；原Agent snapshot/health隔离验证。 |
| Paths | internal/node/ipc/certificates/handlers.go; cmd/xnode/cert.go |
| Worker task | docs/pm/PM12/workers/node-certificate-autonomy.md |

## N02-F14 — `certificates.Register 中 cert.renew handler`

| Field | Current contract |
|---|---|
| Owner | PM12 / Domain, Cloudflare & Certificate Autonomy |
| Kind / points | transport / 3 |
| Responsibility | 原registry/UDS到真实cert.Service薄适配。 |
| Input | 原command.xui/v1 envelope与strict领域payload：profile_id及force:true required |
| Output | OperationResult JSON；失败可带有效data并非零CLI退出 |
| Caller / actor | N02-F03 |
| Calls | N09-F04 |
| State / side effect | 只解析本域payload/调用service/编码；strict拒未知、invalid类型/required缺项，不加alias；safe CMD_CERTIFICATE node.certificate_failed，保内部cause。canonical AgentConfig/framing/Task九字段不改。 |
| Result / debug | CMD_CERTIFICATE / node.certificate_failed |
| Minimal verification | cmd/xnode cert CLI与原VM Task/SSH/UDS材料；原Agent snapshot/health隔离验证。 |
| Paths | internal/node/ipc/certificates/handlers.go; cmd/xnode/cert.go |
| Worker task | docs/pm/PM12/workers/node-certificate-autonomy.md |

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
| Responsibility | 活动Agent的state.export信封/严格payload适配，调用同owner一致捕获服务。 |
| Input | command.xui/v1的state.export，payload为空对象；CLI xnode state export --json仅取canonical socket。 |
| Output | StateExportResult安全data；包文件内容不进IPC/Task日志，失败沿原command error/非零退出。 |
| Caller / actor | N02-F03;N01-F01 |
| Calls | N12-F04 |
| State / side effect | 同RunAgent registry绑定原runtimeStateService，不新增daemon/队列或配置源；handler只传输、完整包副作用归N12-F04。 |
| Result / debug | CMD_STATE_EXPORT / node.state_failed安全错误；ok不单独证明业务完整恢复。 |
| Minimal verification | 正常SSH→CLI→原UDS/Agent/owner完整包下载与安全data；取唯一Node任务。 |
| Paths | internal/node/ipc/telemetry/state_handler.go;internal/contracts/command/state.go;cmd/xnode/state.go |
| Worker task | docs/pm/PM14/workers/node-recovery.md |


## N02-F21 — `HandleStateImport(req)`

| Field | Current contract |
|---|---|
| Owner | PM09 / Telemetry, Events & Dashboard Read Models |
| Kind / points | transport / 3 |
| Responsibility | 活动Agent的state.import仅准备交回：同owner捕获可读现事实并冻结，返回外层CLI。 |
| Input | command.xui/v1的state.import，payload为restore_id和package_path；外层已校验候选。原prepare与DD专用dd-freeze均先stageStateFile/ValidateTarget，不新增IPC字段。 |
| Output | 原StateExportResult只指当前完整一致staging。原StatePreparation/安装与新代结果由普通restore CLI完成；DD CLI在外层StopAgent后用原writer归档，以CLI局部receipt区分早包/最终SHA、真实停止及unknown/partial/frozen。 |
| Caller / actor | N02-F03;N01-F01；xnode state prepare和DD专用dd-freeze外层CLI。 |
| Calls | N12-F04 |
| State / side effect | handler不停止或等待自己的Agent/DB。普通prepare取得回执后真实stop/wait并保全，普通import在旧进程之外调用N12-F05；干净目标仍沿原离线准备。DD dd-freeze只组合原capture(true)/StopAgent/writer，原ID独占attempt，原代际核实后才记停止成功，dd-freeze-status只读精确结果；unknown不重冻、不扫目录、不自动start，普通export/restore/shared载体/ValidateTarget不变。 |
| Result / debug | CMD_STATE_IMPORT / node.state_failed；准备交回、DB安装和业务结果分别表示。 |
| Minimal verification | 原活动handler交回/旧Agent真实退出边界；TestDDStateCLI只证精确输入、原ID纯读/重复拒绝。最终冻结/停止/取回及同包恢复的PM独立组合按唯一DD合同固定版本复用。 |
| Paths | internal/node/ipc/telemetry/state_handler.go;internal/contracts/command/state.go;cmd/xnode/state.go;cmd/xnode/state_test.go |
| Worker task | docs/pm/PM14/workers/node-recovery.md;docs/pm/PM14/workers/dd-reinstall.md |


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
| Caller / actor | 领域调用方/用户操作;N03-F14;N06-F11;N03-F23 |
| Calls | — |
| State / side effect | 仅操作本Function明确职责对应的领域状态或注入依赖；路径ownership见active_module_map。 |
| Result / debug | 短事务 |
| Minimal verification | 按本函数明确行为选择最小验证；无固定单元/集成数量、覆盖率或形式 Gate。 |
| Paths | internal/node/state; migrations/node |
| Worker task | N03-F03 |


## N03-F04 — `GetMeta(key)`

| Field | Current contract |
|---|---|
| Owner | PM01 / Node Platform Foundation |
| Kind / points | repository / 2 |
| Responsibility | 读取节点元数据。 |
| Input | key |
| Output | value |
| Caller / actor | N00-F01;N01-F01;N08-F02;N09-F05;N09-F07;N03-F24 |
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
| Caller / actor | N00-F01;N09-F05;N03-F23 |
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
| Output | *RunningConfigState；缺记录nil,nil（IPC为null），仅原始持久事实。 |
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
| State / side effect | 准确持久counter读侧不变，缺行保NotFound而非0；初始化只为可证明新建状态建立合法初值，不新增已有库读取gate。F01仍准确Get失败即失败。 |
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
| Caller / actor | N05-F04;N00-F01 |
| Calls | — |
| State / side effect | 原AddDelta单SQL累计及RETURNING/ownership保持。N00-F01仅对本次可证明独占新建Node状态写准确Node scope合法初值：directional/cycle/raw=0、boot为空表示未采样；不能因缺行/空表/缺身份修改或补建历史计数。collector真实raw/boot增量路径不变。 |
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
| Input | 仅准确node TrafficScope与owner生成UTC time.Time epoch；不接受client/inbound/outbound周期。 |
| Output | 现TrafficCounter原结构；只有事务nil error证明cycle和epoch已提交，缺行NotFound，失败保cause。 |
| Caller / actor | N05-F08 |
| Calls | N03-F03 |
| State / side effect | epoch为owner生成UTC time.Time的最后一次成功manual reset时间，写node_meta的PM10 key traffic.node_cycle_epoch；与准确node scope cycle_usage=0及该行updated_at同一现WithStateTx事务。缺counter保NotFound且不写epoch；无row upsert。TrafficCounter/schema/shared snapshot不加epoch字段，不新增migration或定时/幂等/排序体系；不对已有DB补初始化。 |
| Result / debug | COUNTER_REPO_RESET |
| Minimal verification | 按本函数明确行为选择最小验证；无固定单元/集成数量、覆盖率或形式 Gate。 |
| Paths | internal/node/state/counters/reset.go |
| Worker task | docs/pm/PM10/workers/node-a-traffic.md |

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
| Responsibility | Node同库在线备份及精确schema/integrity读侧，供一致完整自治包调用。 |
| Input | caller-owned已迁移Node DB、context与独占私有dest；跨DB/文件一致窗口由原owner负责。 |
| Output | BackupInfo与真实完整Node SQLite；包含全部原表/历史迁移和traffic恢复关联，不逐表挑导。 |
| Caller / actor | N12-F04 |
| Calls | — |
| State / side effect | 移植既有XUI/SQLite online backup适用代码到Node state core，Node不导入Controller；DB保持caller所有权，完整包文件集合由Node events收集。借用PM01 state core基础路径不改变永久PM09目标ownership。 |
| Result / debug | 真实备份/完整性/schema错误保cause；一致性来自已排空窗口，不把SQLite快照单独称完整包。 |
| Minimal verification | 真实Node DB/WAL一致副本、完整包source/计数/周期与缺损拒绝；最小入口取PM14唯一任务。 |
| Paths | internal/node/state/core/backup.go;internal/node/state/core/restore.go |
| Worker task | docs/pm/PM14/workers/node-recovery.md |


## N03-F22 — `ImportState(package)`

| Field | Current contract |
|---|---|
| Owner | PM09 / Telemetry, Events & Dashboard Read Models |
| Kind / points | repository / 2 |
| Responsibility | 外层CLI在旧Agent及DB holder退出后保原DB/WAL/SHM并换入已校验Node候选。 |
| Input | 同逻辑Node的已校验candidate、live路径与本次唯一保全目录；外层已完成真实排空。 |
| Output | 数据库安装事实/error；失败和旧原件保留，重开/依赖重建及最终运行收据由外层负责。 |
| Caller / actor | N12-F05 |
| Calls | — |
| State / side effect | Stage/validate/retain/rename源自既有XUI/固定3x-ui适用片段并保GPL；不在旧连接仍开时rename，不混旧WAL/SHM。不以Agent reload替代旧进程退出/新RunAgent全依赖构造，不删除原业务有界恢复或原件。 |
| Result / debug | 实际database_installed与保全目录；安装与业务运行/当前限制分别成立。 |
| Minimal verification | 真实旧Agent/cert/handlers/owner/DB退出、新PID/boot和一次切换后失败原件保留，取PM14最小正常材料。 |
| Paths | internal/node/state/core/restore.go;cmd/xnode/state.go |
| Worker task | docs/pm/PM14/workers/node-recovery.md |


## N03-F23 — `ReplaceCurrentTrafficPolicy(ctx, policy)`

| Field | Current contract |
|---|---|
| Owner | PM10 / Traffic, Quota & Node Autonomy |
| Kind / points | repository / 2 |
| Responsibility | 在state.db原子替换唯一singleton policy；#1494完整七字段matched policy与既有四字段collection兼容存取共用该行，不清零usage/counter。 新增PM10精确traffic.eligibility.<hex(clientID)> value adapter，调用原Meta.SetMeta；不加表/migration/完整策略副本。 独立A adapter以原WithStateTx原子保存traffic.node_quota及唯一当前/最近traffic.node_a_cycle关联，初次无运行结构仍能保存；原singleton/资格primitive保持，无第二账本或历史计划缓存。 |
| Input | typed TrafficPolicyDocument：七字段matched输入含原mode/三组maps加A bytes/B资格/入站成员；已有四字段typed collection及显式Apply写入保持兼容，不能当完整限制。 新增独立ReceivedClientEligibility{client_id,policy_id,eligible,reason,expires_at}，同DB PM01 Meta provider；原Replace输入不变。 新增NodeQuotaRequest{node_id,policy_id,node_quota_bytes,node_usage_mode,reset_policy}（strict旧四字段仍读）；目标/内容ID/非负quota/mode及显式fixed/daily/weekly/monthly/null校验（日历两键）后，同库traffic.node_quota与traffic.node_a_cycle当前/最近计划进度关联一起保存。strict旧三字段received仍读；legacy请求只更新quota/mode且保已收计划，receipt旧ID与合并持久canonical ID各表真实内容。 |
| Output | error；成功仅表示同一singleton持久保存，不表示运行Core或限制执行。 新增资格保存error，仅成功保存已收限制；不代表enforcement。 SaveNodeQuota只返回保存error，成功不表示Core执行。 |
| Caller / actor | N08-F04 |
| Calls | N03-F05;N03-F03 |
| State / side effect | 单条SQLite statement替换同一singleton_id=1 JSON/mode，原singleton primitive无新表/migration/结构副本，不修改usage/counter/raw baseline；PM08现有Apply leaf保留严格四/七字段存储，完整限制读侧拒绝四字段。 本题独立资格作为必要最新收到来源同库单条UPSERT；member离开后不删，Push不覆盖；无成功receipt/版本/全局序号，counter/raw/cycle不改。 独立A是最新已收限制值，原WithStateTx将A与当前/最近一个plan进度关联同提交，不清任何counter。相同plan与quota-only保last/next，null关闭保最近进度，恢复相同最近plan复用；不同plan替换关联，不保无限历史。strict旧request合并原plan，不默默关闭；新canonical A ID含plan，legacy receipt保持旧hash事实。不含maps/成员/B/计数，不创建缺失singleton。raw Bundle/Push不覆盖已收A/计划；无序号/时间排序/执行cache。 #2160日历JSON沿原A行/当前最近progress持久载体读回，原legacy wire与ID保持；不向旧严格Node降格为fixed。 |
| Result / debug | 校验或写入失败保原 cause，旧 singleton/counters 不变；成功存储不表示 Core/限制已执行。 |
| Minimal verification | 本能力真实公开init/同库counter、显式A/B保存重读、SSH/CLI/UDS/Agent/官方Core及逐Node执行/partial证据与PM独立验收见[唯一任务](../pm/PM10/workers/explicit-policy-entry.md#执行与交付证据)。不预置策略/counter冒首次Push，不重跑历史完整矩阵。 #2048 fixed实际行为、正常UI/原同步/VM离线Core、真实事务回滚及同库历史读回的独立证明见[唯一任务](../pm/PM10/workers/node-a-auto-cycle.md#pm-独立验收与产品收口)。 #2160已通过shared日周月边界/短月恢复/纳秒与fixed兼容、原A/B真实SQLite后段回滚/迟报/重复/重开、正常两页和官方Core。PM派前不同Ibis literal/新DB-key独立亲验A离线/B正常cadence、当次收据、四纯GET/26表差量归因、真读错恢复/六控件、同key新PID与原calendar载体；原失败和范围见[日历合同](../pm/PM10/workers/calendar-auto-cycle.md#pm-独立验收与产品收口)。旧完整恢复/WARP矩阵按未变版本复用。 |
| Worker task | docs/pm/PM10/workers/explicit-policy-entry.md;docs/pm/PM10/workers/node-a-auto-cycle.md;docs/pm/PM10/workers/calendar-auto-cycle.md |
| Paths | internal/node/state/trafficpolicy;migrations/node/traffic;internal/node/state/trafficpolicy/eligibility.go;internal/node/state/trafficpolicy/node_quota.go;internal/node/state/trafficpolicy/node_cycle.go |

## N03-F24 — `CurrentTrafficCollectionPolicy(ctx)`

| Field | Current contract |
|---|---|
| Owner | PM10 / Traffic, Quota & Node Autonomy |
| Kind / points | repository / 2 |
| Responsibility | 从state.db同一singleton单次读typed collection mode/三组stats maps；旧v5四字段与新七字段均可供采集。#1494新CurrentTrafficPolicy(ctx)在同一行要求完整七字段供后继限制使用。 生产effective full reader及新Push resolver读取精确独立资格；collection primitive继续原四/七字段兼容。 同一effective读侧合入最小独立A载体，无新完整策略副本或通用resolver框架。 |
| Input | context；同一当前策略singleton_id=1。 新增同库独立资格reader；安装resolver以本Bundle完整七字段作输入。原collection/full singleton primitive不变。 同库traffic.node_quota读取；现resolver保签名，先覆盖独立A/mode，再按现key逐Client覆盖已收B。 |
| Output | 原collection/full singleton primitive输出与兼容保持。生产effective完整七字段/安装resolver：本次/当前结构maps与成员保留，已收独立A/mode覆盖种子，已收逐Client F12覆盖B种子；真正从未收到该独立值才保合法种子。缺完整策略仍失败。 |
| Caller / actor | N05-F01;N01-F03;N08-F06 |
| Calls | N03-F04 |
| State / side effect | 原primitive纯读同一singleton JSON与mode；collection保留兼容Validate()，新完整读侧加ValidateFull()，原singleton读侧不生成默认/fallback，不改counters。 本题effective reader读Meta精确key；NotFound仅表示从未接F12，破损/读取错误失败，缺完整策略仍失败。resolver复用同资格来源，raw wire/maps/认证不改。 本目标A key缺失仅表示从未接收独立A；破损/读取错误失败，不回退旧A/mode。生产采集和F01从同次effective read消费，新Push运行替换前/恢复同读侧也消费A+B；不改raw/primitive/counters。 |
| Result / debug | 缺行保 NotFound/sql.ErrNoRows；损坏、mode mismatch、旧四字段作为完整策略均报具体 invalid/cause，失败零结果。 |
| Minimal verification | 本能力真实公开init/同库counter、显式A/B保存重读、SSH/CLI/UDS/Agent/官方Core及逐Node执行/partial证据与PM独立验收见[唯一任务](../pm/PM10/workers/explicit-policy-entry.md#执行与交付证据)。不预置策略/counter冒首次Push，不重跑历史完整矩阵。 |
| Worker task | docs/pm/PM10/workers/explicit-policy-entry.md |
| Paths | internal/node/state/trafficpolicy;migrations/node/traffic;internal/node/state/trafficpolicy/eligibility.go;internal/node/state/trafficpolicy/node_quota.go |

## N04-F01 — `TestConfig(binary, configPath)`

| Field | Current contract |
|---|---|
| Owner | PM08 / Node Core Runtime & Deployment Apply |
| Kind / points | service / 3 |
| Responsibility | 执行 Xray 官方 config test。 |
| Input | Xray binary/config |
| Output | TestResult |
| Caller / actor | N04-F09;N07-F03;C07-F07 |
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
| Caller / actor | N07-F04;C07-F07 |
| Calls | N00-F03 `install.NewUnitInstaller().BindXrayService`；N04-F05 `p.GetRuntimeStatus`。 |
| State / side effect | 确認停止/未安装后绑定 fixed xray.service 并 start；不写 Core 配置、policy、运行 revision 或计数，不添加 stop/restart/恢复；返回错误不保证服务已停止。 |
| Result / debug | 启动命令成功后直接复用固定Xray-install一次1s等待及is-active，失败保cause且不重试；通过后核对 PID、实际 executable 身份、精确单配置 argv 和 confdir 来源；inactive/不匹配均非成功，保留 provider 实际返回的快照和底层 cause，不输出完整环境或配置；GetRuntimeStatus 自身读取失败的零快照语义保持。 |
| Minimal verification | binary/config/service 传递、真实绑定入口与 N04-F05 复用、停止态/首次安装、启动与观察失败 cause、inactive/不匹配拒绝；真实本地包装器延后exec的公开Start路径RED/GREEN、inactive/等待失败cause；systemctl/binder为替身，不冒真实systemd或DD验收。 |

具体签名、Reference、provider 边界和证据见 [PM08 #1185](../pm/PM08/workers/n04-f02-start-configured-core-1185.md)。实现路径 `internal/node/xray/start_configured_core.go`，构造器依赖在 `runtime_status.go`。PM01 绑定 provider 见 [#1188](../pm/PM01/workers/n00-f03-xray-service-1188.md)；N07-F04/N08-F06 与 PM10 限制仍需后续真实编排。


## N04-F03 — `StopActive()`

| Field | Current contract |
|---|---|
| Owner | PM08 / Node Core Runtime & Deployment Apply |
| Kind / points | service / 3 |
| Responsibility | 停止当前 Xray。 |
| Input | 无 |
| Output | RuntimeStatus |
| Caller / actor | N07-F04;N01-F03 |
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
| Caller / actor | N04-F02;N04-F04;N07-F04;N07-F08;N10-F02;N08-F06;N01-F03 |
| Calls | — |
| State / side effect | 仅操作本Function明确职责对应的领域状态或注入依赖；路径ownership见active_module_map。 |
| Result / debug | 只读PID/RSS/start/exit快照；inactive可零PID，本身不证明binary/config/revision或当前限制。N04-F02负责绑定核对，读取错误保cause。同一原受管运行观察链另取 sing-box 真正 active/MainPID、同代际的 canonical argv/唯一配置、同 inode 程序与本机架构官件摘要，核回环 API 确认实跑的 1.14.4／1.14.5／1.14.6。管理观察保配置摘要与真实失败，运行版本观察独立于 applied 和施限。 |
| Minimal verification | 按本函数明确行为选择最小验证；无固定单元/集成数量、覆盖率或形式 Gate。 |


## N04-F06 — `QueryStats(pattern, reset)`

| Field | Current contract |
|---|---|
| Owner | PM08 / Node Core Runtime & Deployment Apply |
| Kind / points | service / 3 |
| Responsibility | 通过caller显式endpoint调用官方Stats API；附属只读online RPC供同owner当前代身份观察。 |
| Input | 原QueryStats(ctx,pattern,reset)保持；附属GetAllOnlineUsers(ctx)只接context与caller构造时显式endpoint，Agent使用canonical core.api_address。 |
| Output | 原[]RawStat/error保持；附属GetAllOnlineUsers返回完整[]string统计key/error，成功空为非nil[]。 |
| Caller / actor | N05-F01;N01-F04;N01-F01 |
| Calls | — |
| State / side effect | QueryStats原pattern/reset原样转发；GetAllOnlineUsers单次官方command client RPC，不reset、不读取配置/计量/持久状态，不重试或fallback。完整key由caller配对真实运行来源，不在adapter猜Client/Relay。失败无成功形态并保gRPC cause，Unimplemented非成功0；不加全局旧流量/Apply gate。 |
| Result / debug | 保dial/query cause及内部endpoint/phase；online RPC失败不清本地计量，不公开IP或凭据。 |
| Minimal verification | 固定官方Core/SQLite/RunAgent/UDS证明未启用、成功空、外部换代与真实配额报告失败仍可独立读取；真实外部VM VLESS同源双流/跨入站与HY2、CLI→raw→HTTP→正常Dashboard、关流到0/失败恢复/同DB-key重开及PM独立新输入亲验材料见 docs/pm/PM09/workers/node-online-observation.md。 |
| Worker task | N04-F06;docs/pm/PM09/workers/node-online-observation.md |
| Paths | internal/node/xray/stats.go;internal/node/xray/online_stats.go;internal/node/xray/online_stats_test.go;internal/node/agent/online_observation_integration_test.go |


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
| Caller / actor | N05-F01;N06-F05;N08-F06;N01-F03 |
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
| Responsibility | 完整单次真实采集原语由RunAgent连续owner周期消费；policy-first、同boot/nonreset Stats、canonical映射与真实逐行持久累计。 |
| Input | caller-owned context；构造时绑定完整 collection-policy reader、匹配同一实际 Core 的 boot/Stats providers、同一已迁移 Node DB 的 CounterRepo/CounterService，以及 caller 从 MetaRepository.GetMeta(core.NodeIDMetaKey="node.id") 取得的稳定 nodeID；caller 串行调用并保证持久 maps 匹配运行配置 |
| Output | (TrafficCollectReport, error)：raw_stats int、ignored_stats int、counters_updated int、committed_node_usage_delta int64、boot_changed bool |
| Caller / actor | N01-F03;N01-F06 |
| Calls | N03-F24;N04-F10;N04-F06;N05-F02;N03-F10;N05-F03;N05-F04;N05-F05 |
| State / side effect | policy-first，boot 前后核对同一进程，中间 QueryStats(ctx,"",false) 恰一次；稳定 maps 映射 canonical scope，同用户多入站只计一次聚合统计；全部 baseline pre-read，只有真实 NotFound 为首次零基线；按 canonical scope 顺序逐行累计 lifetime/cycle/raw/boot，node 最后；node 两通道分别表示映射 inbound/outbound 的双向总量，按各 scope 持久 lifetime 加本次 delta 与 node 已累计的差额续计，三 mode 只决定 node cycleDelta。provider/read/boot 变化失败零写；write 首错停止，report 仅反映真实提交且保 cause，先前行不回滚。不 reset Core，无跨 scope 事务/重试；本函数仍为同步单次原语，生产周期及Core/source/maps配对由N01-F03连续owner负责；不自行确认revision或下发中心资格。 独立A mode保存后，生产owner传入当前effective mode供后续非reset采样计算本次增量。已提交CycleUsage/lifetime/raw保留，不追溯重算、不按新模式改历史账，collector算法不改。 #2143普通Client累计仅原ClientIdentities；服务user key不成为普通贡献，但真实两端inbound/outbound tags继续计各Node A。保原raw/cycle/history语义。 |
| Result / debug | policy-first；QueryStats("", false) 恰一次；display email/Xray identity/canonical ID 显式映射；全部 baseline pre-read 后计算；canonical scope 顺序逐行写且 node 最后；缺失/非法 policy 无 fallback；provider/read 失败零写，write 失败停止并返回已提交 report |
| Minimal verification | 生产Agent自治关键路径与PM固定head独立验收见[本次任务](../pm/PM10/workers/node-traffic-autonomy.md#执行与交付证据)；真实官方Core/Stats/同库DB，服务管理命令隔离边界明示，不证明宿主systemd或Bootstrap。 |

当前生产任务：[已Push节点连续自治 #1805](../pm/PM10/workers/node-traffic-autonomy.md)。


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
| Input | 构造注入同库 node.id 与 CounterLister；SnapshotTraffic() 无参数，一次 List(CounterFilter{})；可选WithRecovery绑定同Node Meta的纯恢复依据reader |
| Output | (trafficcontract.TrafficContributionSnapshot, error)；PM10 唯一共享 DTO：node_id/source/node/clients/inbounds/outbounds；正常空为 node:null 与三个 []，错误为零 DTO 并保 cause 可缺recovery为同NodeDB显式恢复依据，保原node/clients/inbounds/outbounds和逐行时间。 |
| Caller / actor | N10-F04 |
| Calls | N03-F13 |
| State / side effect | 只读已提交四 scope 原值；node 映射 inbound_total/outbound_total，方向组保留 scope_id/lifetime/cycle/逐行 updated_at（持久写入时间，非完整采集或 freshness）。保留解绑 client 与缺 node 时的 client；raw/boot 不输出不修改。不采集/查 policy/重算 cycle/管理 DB。缺身份或依赖、node 身份冲突、不支持 scope/List 错误失败；PM09/中心账本/生产装配另行交付。 WithRecovery从同Meta纯读traffic.recovery，连同全部原scope传输；不把H或offset写入真实累计/周期，缺依据的旧Node原行为保持。 #2143不新增service普通Client累计；旧客户端/解绑历史原样保留，不因当前managed对象而过滤旧行。 |
| Result / debug | 稳定node/user身份、来源、累计与采集信息；节点A周期不改全局用户贡献累计。 |
| Minimal verification | 按本函数明确行为选择最小验证；无固定单元/集成数量、覆盖率或形式 Gate。 |
| Worker task | N05-F07;docs/pm/PM14/workers/node-recovery.md |
| Paths | internal/node/traffic; internal/contracts/traffic;internal/node/state/trafficpolicy/recovery.go;internal/contracts/traffic/snapshot.go |


## N05-F08 — `ResetNodeCycle(nodeID)`

| Field | Current contract |
|---|---|
| Owner | PM10 / Traffic, Quota & Node Autonomy |
| Kind / points | service / 3 |
| Responsibility | 重置节点A本周期并更新epoch；保留历史累计、raw baseline与用户贡献。 |
| Input | ctx、明确本机nodeID；所有请求进入N01-F03现唯一owner，与Apply/A/B/tick同次序；epoch由Node生成。 |
| Output | ResetResult：reset_committed为null/false/true、reset_epoch/提交点node_cycle_usage，以及独立执行/安全enforcement/recovery/phase；不证明当前状态。 |
| Caller / actor | N01-F03 |
| Calls | N03-F14;N06-F01;N06-F05;N07-F04 |
| State / side effect | 仅经现N01-F03唯一owner串行处理本机明确NodeID；先短事务ResetCycle，再reconcile(false)读取当前完整source/effective A/最近B/now并实际F01/F05，复用原有界恢复。blocked或缺source仍可提交准确周期，但执行unavailable且不解锁/循环恢复。commit与执行/partial/unknown分开，失败保commit及原cause；原独立Apply Previous=nil不变。 epoch为owner生成UTC time.Time的最后一次成功manual reset时间，写node_meta的PM10 key traffic.node_cycle_epoch；与准确node scope cycle_usage=0及该行updated_at同一现WithStateTx事务。缺counter保NotFound且不写epoch；无row upsert。TrafficCounter/schema/shared snapshot不加epoch字段，不新增migration或定时/幂等/排序体系；不对已有DB补初始化。 |
| Result / debug | 不重置B，不提供入站独立额度周期。 |
| Minimal verification | 按本函数明确行为选择最小验证；无固定单元/集成数量、覆盖率或形式 Gate。 |
| Paths | internal/node/agent/traffic_reset.go |
| Worker task | docs/pm/PM10/workers/node-a-traffic.md |

## N06-F01 — `EvaluateAllPolicies(now)`

| Field | Current contract |
|---|---|
| Owner | PM10 / Traffic, Quota & Node Autonomy |
| Kind / points | orchestrator / 5 |
| Responsibility | #1520生产可调用纯组合：同次完整七字段策略、准确node周期用量与显式now依序评估F02→F03→F04，返回含真实目标的EnforcementPlan；不计实际执行。RunAgent连续owner是当前周期consumer。 |
| Input | `ctx`、原样`nodeID`、注入的完整策略reader `CurrentTrafficPolicy(ctx)`、准确node scope counter reader `Get({Type:"node",ID:nodeID})`的持久`CycleUsage`、显式`now`；同一Node，无默认策略/计数或虚构事务。 |
| Output | `(EnforcementPlan,error)`；计划按原序含`NodeID`/节点决定、每入站`InboundID`/final `XrayTag`/`Protocol`/决定、每成员稳定`ClientID`/final `XrayUserStatIdentity`/决定；任一错误为零计划。 #2143 MemberPlan区分ServiceID/ClientID；服务仅继承Node/入站A，普通B决定不外溢服务。 |
| Caller / actor | N01-F03;N02-F03;N05-F08;N07-F04;N08-F06;N12-F05 |
| Calls | N06-F02;N06-F03;N06-F04 |
| State / side effect | 纯评估只读注入的真实reader，无DB/Core/限制写入；读侧、F02或F04错误保原cause且返回零计划，不把零父Decision当拒绝。旧四字段collection业务保留；本函数不声明实际enforced；Core/maps配对与执行由上层Apply/Agent连续owner负责。 #1637已有N08-F06内部生产caller以同次收到的完整候选策略值reader、生产Node CounterRepo及显式now消费；PM10纯评估逻辑未改，不要求先持久化候选策略。 日常读取同库当前策略与准确已提交cycle，显式now支持本地expiry，采集partial不制造零用量。 显式A/mode变化只读effective当前策略及准确node scope已提交CycleUsage重新评估，不从directional lifetime反推当前周期，不在本函数重算/清周期或raw；缺counter保原cause。 #2299 同一已核 sing-box Bundle 的临时 matched scope 经原 EligibilityStore 与 F02/F03/F04 真实评估，保 native Protocol；原准确 cycle、最近 A/B/expiry、无持久写或实际执行算法不变。 |
| Result / debug | 节点A父拒绝先于成员B/到期；空成员仍保入站计划而不命令停用，B拒绝仍保成员；同一Client跨入站按原样稳定ClientID复用最近资格，final身份/tag只作后继限制目标。计划供后继F05及配置检查消费。 |
| Minimal verification | #1523 PM固定产品head fd2229ce独立验收本包定向3顶层PASS、0FAIL/SKIP，gofmt/diff通过。production Controller Client/Binding/Draft/A/B ledger→CompileFrozen/BuildTrafficPolicy七字段→Node SQLite同单例和准确node周期持久/重开→真实reader/counter→F01/F02/F03/F04；证明跨入站ID与final身份/tag、A父限制、最近B拒绝保持、到期等号、空成员、错误零计划/保cause及无持久修改。 生产Agent自治关键路径与PM固定head独立验收见[本次任务](../pm/PM10/workers/node-traffic-autonomy.md#执行与交付证据)；真实官方Core/Stats/同库DB，服务管理命令隔离边界明示，不证明宿主systemd或Bootstrap。 |

当前生产任务：[已Push节点连续自治 #1805](../pm/PM10/workers/node-traffic-autonomy.md)。


## N06-F02 — `EvaluateNodePolicy(policy, usage)`

| Field | Current contract |
|---|---|
| Owner | PM10 / Traffic, Quota & Node Autonomy |
| Kind / points | service / 3 |
| Responsibility | #1502 节点 A 纯判定子片：完整七字段策略的显式 A 与准确 node scope 持久周期用量比较，仅返回可调用父决定；不计完整 F02 三点。 |
| Input | `trafficpolicy.TrafficPolicyDocument`（`ValidateFull()`）与非负`nodeCycleUsage int64`；生产F01从同一Node `CurrentTrafficPolicy(ctx)` 与准确`CounterRepo.Get({Type:"node",ID:nodeID}).CycleUsage`取得并传入，读错保原cause、无默认。 #2299 明确 sing-box 候选 typed scope 沿同一 ValidateFull 和准确 CycleUsage；历史/Xray 的验证和值域保持。 |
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
| Input | 完整七字段CurrentTrafficPolicy中同次编译的trafficpolicy.InboundMembership；N06-F02在同一策略和准确node CycleUsage上成功返回的quota.Decision。PM04 Binding.Enabled已在中心编译筛选，Node没有独立enabled字段 #2143显式service_ids属于可信full policy成员；有服务亦为非空入站，不按缺普通Client误判空。 |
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
| Responsibility | 分别消费同次原始认证JSON与当前Plan有效候选；预过滤启动核有效文件/真实用户/boot后报告，混合F08以双协议已过滤候选一次重建后核用户；日常同boot F06/F07与有业务入站时的Node A F10保持。真实Apply及Agent连续owner已消费，receipt只在本人持续窗口内使用。 |
| Input | context.Context；production EnforcementRuntime、caller已迁移Node DB上的*enforcement.EnforcementRepo；ApplyEnforcementRequest{Plan,RevisionID,CoreType,Core,CompleteConfig,EffectiveConfig,APIAddress,Previous,RebuiltStatus}。CompleteConfig是同版未过滤认证来源，EffectiveConfig由caller消费PM08 PrepareEffectiveConfig生成；Plan/实际binary/config/API/revision/boot由caller配对并持独占窗口。Previous仅匹配同boot Complete收据，或RebuiltStatus为刚完成受控重建的真实正PID。空业务Plan仅与完整原来源与有效候选整份JSON语义相等且只含同一保留xui-api管理入站配对；空配置、缺管理、额外或漏业务仍拒绝。 |
| Output | (ApplyReport,error)；字段NodeID,RevisionID,Core,APIAddress,CoreBootID,CoreRebuilt,ConfigReplaced,Actions,Recorded,Complete。失败保成功Core动作/真实已提交F16行/原cause；严格无业务态本次Recorded只含当前Node报告、Actions为空，不生成Client/B或handler结果；Complete仅证明本次F05对已配对运行代完成限制，不表示完整Apply/Agent ready。 |
| Caller / actor | N01-F03;N02-F03;N05-F08;N08-F06;N12-F05;N07-F04 |
| Calls | N03-F16;N03-F17;N04-F04;N04-F10;N06-F06;N06-F07;N06-F08;N06-F10;N07-F04 |
| State / side effect | 非空计划先配对原始/有效P0 tag、协议、普通或typed服务允许身份和完整认证client对象；服务只继承Node/入站A，不写普通Client/B。空业务Plan仅接受完整来源与候选整份JSON语义相等且只含同一保留xui-api管理入站，逐次核实际有效文件及原binding/boot/重建事实或同boot完整收据，按当前Node决定写F16 Node行，不调F10/额外重建或伪造业务动作。非空计划的预过滤启动及纯VLESS A恢复重启前读取实际有效文件并与当前候选逐字节相同，重建后读真实用户与前后boot再写F16。混合F08候选已过滤双协议，不事后补删；仅按用户批准清理旧重复VLESS循环。真实动作/已提交行/错误cause与日常F06/F07、F10保持。F05直接消费N07-F04名下GetInboundUserEmails，不直接调PrepareEffectiveConfig或完整Apply；#1644已有N08-F06生产内部caller仅在同次Bundle安装成功后传入原始/有效JSON、Plan、manifest revision/CoreType、实际Core/RebuiltStatus、显式API和生产EnforcementRepo；有效文件/真实用户/boot检查与F16写入仍由本F05执行。#1651上层内部caller已在本F05成功后提交匹配策略；本F05 Complete仍非完整Apply ready，#1658来源保留已由上层成功链接通，#1665上层成功运行记录已接，#1672 N07-F04恢复primitive又在旧确认源按当前策略重建后调用本F05；#1679已将该恢复primitive接入N08-F06同次内部失败选择；#1686在该恢复/F05无错后已接restored/failed必要记录；完整Apply三态/真实失败记录与Agent生产Apply已接；Agent连续owner新增周期caller，独立Apply仍Previous=nil，partial一律使日常收据失效；仅有效源加当前限制真实重建可开启新窗口。#1809完整F12已接同owner；本目标独立A变化也由该owner以同次当前限制调用本F05，执行与保存仍分开，非空计划算法保持。 |
| Result / debug | quota: ApplyEnforcementPlan分阶段包装原始/有效输入失配、文件/当前用户/boot及provider/SQLite错误，保cause和部分报告；Complete仅表示本片已配对运行代，不表示完整Apply ready。 |
| Minimal verification | #1624 fixed9c8c9d3e→finald70e908b仅README/task，final/merge tree5e8a70b3一致；PM独立官方Xray26.7.28/5ca6f4b、生产Node DB/F01与真实provider，2组合+5定向PASS/0FAIL-SKIP。覆盖预过滤、混合重建、A恢复当前文件、日常动作及真实部分错误；受控systemctl非生产Agent/systemd。 生产Agent自治关键路径与PM固定head独立验收见[本次任务](../pm/PM10/workers/node-traffic-autonomy.md#执行与交付证据)；真实官方Core/Stats/同库DB，服务管理命令隔离边界明示，不证明宿主systemd或Bootstrap。 |

当前生产任务：[已Push节点连续自治 #1805](../pm/PM10/workers/node-traffic-autonomy.md)。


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
| Responsibility | Node A显式fixed及#2160 daily/weekly/monthly：共享LatestDue的最新到期边界与准确A cycle原子提交，并记录该次原owner实际执行结果；不逐界重放。Client B由原独立中央owner处理，manual仍走N05-F08→N03-F14。 |
| Input | 实际ProcessScheduledResets(ctx,caller-owned *sql.DB,exact nodeID,now UTC)，同Node已收到独立A fixed/daily/weekly/monthly计划与当前/最近关联进度；首个及正常tick由唯一N01-F03串行调用，非中心时间/Bundle/B/manual epoch。 |
| Output | (*statepolicy.NodeCycleState,error)：未启用/未到期/已提交为nil；成功为latest逻辑边界/实际commit/next与pending；事务失败nil及原cause。同owner执行原采集/F01/F05后，SaveScheduledExecution只记录那次complete/partial/unavailable及安全phase，失败保pending且返回cause。 |
| Caller / actor | N01-F03 |
| Calls | N03-F03 |
| State / side effect | 同短WithStateTx先读已收A/匹配进度，fixed的latest=anchor+floor((now-anchor)/interval)*interval，日历用同一shared LatestDue保持原UTC相位/原月日；仅准确node scope cycle_usage=0/updated_at及last_reset_at/last_committed_at/next_reset_at/pending同提交。缺counter原NotFound不补零，progress写失败回滚counter；不改history/raw/boot/其他scope/B/manual epoch。plan由独立A保存，仅当前/最近关联；相同计划恢复复用进度，不同替换。重复tick/同步、quota-only、重启/时间回退不重清已提交边界的新量。短事务返回后N01-F03沿原非reset采集/F01/F05执行，未采集delta仍计当前cycle，不称墙钟分桶。提交不依赖source或blocked且不解除它们；结果只记录该次真实pending/complete/partial/unavailable，普通后续成功不改失败历史，无重试框架/第二ticker/计划源。 #2160共享有限kind分派：daily保首UTC完整时刻，weekly保首星期/时刻，monthly以原首日夹短月后恢复原日；latest仅取不晚于now且晚于原last的一次最新边界，原准确counter/progress/pending短事务及离线owner不变。新JSON沿原traffic.%与全部counter保全载体，不扩恢复权威。 |
| Result / debug | NODE_TRAFFIC_CYCLE保reset/reset_result及原cause；安全node_a_cycle仅九字段事实/阶段，commit不等于当次Core执行，历史complete不等于现在在线/可信窗口。 |
| Minimal verification | shared strict旧/新/null wire与canonical plan/hash；真实SQLite latest/重复/关闭恢复/缺准确counter/先counter后progress失败回滚；同owner blocked及结果写失败保pending。#2048 fixed实际行为、正常UI/原同步/VM离线Core、真实事务回滚及同库历史读回的独立证明见[唯一任务](../pm/PM10/workers/node-a-auto-cycle.md#pm-独立验收与产品收口)。 #2160已通过shared日周月边界/短月恢复/纳秒与fixed兼容、原A/B真实SQLite后段回滚/迟报/重复/重开、正常两页和官方Core。PM派前不同Ibis literal/新DB-key独立亲验A离线/B正常cadence、当次收据、四纯GET/26表差量归因、真读错恢复/六控件、同key新PID与原calendar载体；原失败和范围见[日历合同](../pm/PM10/workers/calendar-auto-cycle.md#pm-独立验收与产品收口)。旧完整恢复/WARP矩阵按未变版本复用。 |
| Worker task | docs/pm/PM10/workers/node-a-auto-cycle.md;docs/pm/PM10/workers/calendar-auto-cycle.md |
| Paths | internal/node/quota/scheduled_resets.go;internal/node/state/trafficpolicy/node_cycle.go;internal/node/agent/node_cycle.go;internal/node/agent/node_cycle_integration_test.go;internal/contracts/trafficpolicy/calendar_cycle.go;internal/contracts/trafficpolicy/calendar_cycle_test.go |

## N07-F01 — `GetRunningConfig()`

| Field | Current contract |
|---|---|
| Owner | PM08 / Node Core Runtime & Deployment Apply |
| Kind / points | service / 3 |
| Responsibility | 读取唯一配置与实际状态。 |
| Input | 无 |
| Output | *RunningConfigState；缺记录nil,nil（IPC为null），仅原始持久事实。 |
| Caller / actor | N02-F10;N10-F03 |
| Calls | N03-F07 |
| State / side effect | 原样读取单例持久RunningConfigState；缺记录nil,nil，旧active只为未核实source，原cause保持。不证明当前完整revision/限制；本题不改变该读取行为。 |
| Result / debug | 读取唯一配置与实际状态。 |
| Minimal verification | 按本函数明确行为选择最小验证；无固定单元/集成数量、覆盖率或形式 Gate。 |

具体可调用合同与最小证明见 [PM08 #1182](../pm/PM08/workers/running-state-1182.md)。单例字段为 sourceRevisionId/requestedRevisionId/runningRevisionId、coreType/coreVersion/binaryPath/configPath、runtimeState/status；旧 active 仅未核实来源，读取错误保留 cause，不据 PID 或文件推定已应用。本片只有真实存储与 service→runtime.status/PM09 collector，生产 Agent composition 和完整 Apply 尚未交付。


## N07-F02 — `InstallCore(version, source)`

| Field | Current contract |
|---|---|
| Owner | PM08 / Node Core Runtime & Deployment Apply |
| Kind / points | service / 3 |
| Responsibility | 先核 archive SHA256，读取目标官方程序（Xray ZIP 唯一 xray member；sing-box 固定 tar.gz member），候选 binary hash/实际版本核验后独占发布，已有异值拒绝。 |
| Input | 固定目录中的 Xray 或 sing-box 版本、同架构官方 native 归档、冻结的归档和程序 SHA256 及内部安装根路径。公开入口以固定计划决定可信资产。 |
| Output | 可信实际binary path/version/hash及installed true新独占发布或false同值复用；error保原cause/准确类型供Task映射。 |
| Caller / actor | N02-F03;C07-F07 |
| Calls | — |
| State / side effect | 旧文件不覆盖/删除，拒任意版本/latest；Install不Stop/Bind/Save/业务Apply或写revision/策略/计数；Node下载在continuous owner外。 |
| Result / debug | 安装二进制，不提前改变有效配置状态。 #2165 坏digest先于candidate exec；partial已安装事实不可被反馈失败抹掉，errors唯一类型/分支映射。 |
| Minimal verification | 见PM03 bootstrap-managed-node唯一任务：官方Core/同源health、真实systemd由PM验证；公开发行及HTTP→自下载最终验收分开记实。 #2165 必要source/effective/recovery/record及strict receipt、固定计划/slot/两目标映射/完整REST-Web均独立通过；PM派前不同业务输入与正式自构建完整正常现场、144原件/双SQLite/当前限制/一次旧pair恢复/同库重开及先限资源保全已核，精确证据/原失败/arm64构建边界见 docs/pm/PM07/workers/normal-core-update.md。 |
| Worker task | docs/pm/PM03/workers/bootstrap-managed-node.md |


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
| Responsibility | 提供纯有效候选准备、运行用户读取、InstallEffectiveConfig与RestoreConfirmedConfig；N08-F06 Apply和N01-F03连续owner复用。当前来源/限制受控重建后F05完成才Restored，不以旧运行行宣ready。 #2299 sing-box 原独占候选路径扩普通 HY2/TLS 的同次稳定成员有效配置过滤，仅目标官校，不应用。 #2300 现同一正常 Node sing-box 候选保普通 VLESS RAW/WS/gRPC 各 None/TLS 原形与同次稳定成员，仅官校。 #2301 同普通 direct 已有解析族及单族源IP在资格候选无损消费，现固定Node .10，仅官校。 |
| Input | 完整Apply由N08-F06消费已检查候选/匹配策略/恢复上下文；既有InstallEffectiveConfig/Prepare/GetInboundUserEmails合同保持。RestoreConfirmedConfig(ctx,ConfirmedConfigRecoveryInput{StateDBPath,Running,Core,NodeID,PolicyReader,Counter,Now,Runtime,EnforcementRuntime,Reports,APIAddress})；Running/当前完整PolicyReader/Counter/Reports和StateDBPath来自caller同一已迁移Node DB，显式实际Core/API/NodeID/Now配对并持独占应用窗口，旧running须仍选择待恢复revision。 N01-F03连续owner先严格核原source NodeID/Core/revision/三maps/成员与canonical API，再调用原恢复；本地xrayconfig配对不依赖Controller/compiler。 新增ListInboundTags(ctx)使用provider显式API endpoint，调用pinned ListInbounds(isOnlyTags=true)。 |
| Output | 完整Apply公开结果由N08-F06投影。既有EffectiveInstallResult/纯准备/运行读取返回保持。恢复返回(ConfirmedConfigRecoveryResult{RevisionID,CoreType,CoreVersion,Core,Plan,Install,Enforcement,FailurePhase,Restored},error)；仅真实安装及F05无错才Restored=true。错误保阶段、原cause及已发生结果；不写外层running或返回完整Apply ready。 新增只读tag列表保持合法空/真实RPC错误区别，不取receiver/proxy配置或认证，也不独立证明revision。 |
| Caller / actor | N08-F06;N06-F05;N01-F03;N05-F08 |
| Calls | N06-F01;N04-F03;N04-F02;N04-F05;N07-F03;N08-F06;N06-F05 |
| State / side effect | 既有Install仍为Prepare→候选检查→Stop零PID→单文件rename→Start，成功结果供F05，检查前旧文件/服务不变。#1672恢复入口一次ReadCurrentBundle选旧确认原wire→当前完整七字段策略/准确CycleUsage/显式Now调F01→同源/Plan调Install→同源原始/有效JSON与真实RebuiltStatus调F05；F05无错才Restored。恢复不读旧Bundle policy，不从过滤JSON反建认证，不写policy/running/counter；错配沿既有严格provider返回。无新DB/事务/锁/cache/retry或二次自动恢复。N07-F04→N08-F06仅调用其ReadCurrentBundle helper，N07-F04→N06-F05为恢复后限制确认；反向既有边分别指Install与GetInboundUserEmails，真实Go函数不递归调用完整Apply。#1679 N08-F06内部失败入口在同次候选检查成功后应用出错时已调用本恢复primitive一次；恢复成功仍保原应用错误，恢复失败保两因及unknown。#1686现有N08-F06入口又在真实恢复成功后保存restored/failed，原应用错及必要记录写错仍保留；完整Apply三态及必要记录/Agent入口已有生产consumer；本次N01-F03在严格来源/API/maps配对后消费恢复以建立新窗口。缺证不恢复，F05 partial后至多一次有效恢复，不循环重建。 本题生产CurrentPolicy注入同库effective full reader，恢复继续已收F12与当前A/expiry，不按旧BundleB放行；恢复算法/次数/成功receipt合同不变。 本目标恢复的当前full reader也投影已收独立A/mode，仍用真实准确CycleUsage；不得从原Bundle恢复旧额度/模式或写计数。原恢复次数/认证source/partial边界保持。 本题仅增加真实handler tag读取adapter，Apply/恢复/用户mutation算法不改；供owner确认A拒绝时业务handler已移除且管理handler保留。 #2143同源service maps与当前A/普通B配对，effective候选按IdentityID识别普通或服务成员；仍先过滤/替换再原F05，无无限制恢复窗口。 sing-box 按同次 VLESS 原始认证和现行匹配策略准备有效候选，官方检查后核原管理代，当前止于安装前。 #2299 在原 sing-box 普通单 direct/管理配对下，按原生 hysteria2/name/password 和原计划一一对应保原认证、TLS pair/60s；A拒绝移除业务入站。原 VLESS 明文/Xray 路径保持；#2300 同普通 WS literal path、gRPC string service_name（含空）及三传输普通 TLS 节点绝对文件对原值，按原 Plan/UUID/稳定名仅保允许原 user；原高级拒绝/HY2不变。#2301 只在显式 dns 时接受 .14 原唯一 local DNS server 与同一个 direct.domain_resolver 的 server=local / 四个精确策略，及 .15 原可选一个正确族具体无 zone、非 mapped/unspecified bind；保该原生值、原仅 route.final 与管理地址，片外 DNS/额外字段仍拒绝；原无 DNS /单独绑定 raw outbounds 不被收紧。 官校只证候选，实际计量缺失前不替换运行。 |
| Result / debug | 恢复以input/source/evaluate/install/enforcement保真实%w cause；source/evaluate前错零配置动作，install/F05错保已置入/启动/部分限制报告且Restored=false。成功只证明本次真实恢复/当前限制完成。既有Install的prepare/write/check/stop/install/start阶段和读取错误保持，无新事件码。 |
| Minimal verification | #1672/#1677 PM固定产品97a1c321→证据b1142cd9；Worker d3b4a6cd与PM证据b1142cd9三产品/任务blob及treeb1a62835相同，b1142cd9→final67438fa6仅README；final/merge a8a509cc的tree均a7e7d130。PM独立官方Xray26.7.28/生产持久revision与Bundle/Node DB/当前七字段策略/准确CycleUsage=8/F01，1PASS/0FAIL-SKIP。官方exit23候选拒绝后受控Stop→真实恢复旧源/新boot/7条F05，旧Bundle允许而当前策略拒绝用户不被放行；真实SQLite后续F05错保4条已提交报告/新boot/cause且Restored=false。counter/raw/policy/running保持，受控Start非生产systemd/Agent。 生产Agent自治关键路径与PM固定head独立验收见[本次任务](../pm/PM10/workers/node-traffic-autonomy.md#执行与交付证据)；真实官方Core/Stats/同库DB，服务管理命令隔离边界明示，不证明宿主systemd或Bootstrap。 本题最小真实证明与固定验收见[运行确认任务](../pm/PM09/workers/runtime-confirmation.md#执行与交付证据)：同owner/官方Core/CLI/SSH/parser/Task，当前A/B与unknown边界；system-manager隔离不证明宿主systemd或Bootstrap。 |

具体接口与证据：[纯准备](../pm/PM08/workers/n07-f04-effective-core-config.md)、[运行读取](../pm/PM08/workers/n07-f04-runtime-users-1612.md)、[有效文件置入/受控启动](../pm/PM08/workers/n07-f04-effective-install-1628.md)、[#1672恢复primitive](../pm/PM08/workers/n07-f04-recovery-1672.md)。真实新链为RestoreConfirmedConfig→ReadCurrentBundle→Running.Get，及RestoreConfirmedConfig→F01/Install/F05；没有完整ApplyBundle或ApplyRunningConfig生产caller。完整名称、owner/points及后继责任保持。

技术入口新增 `internal/node/deploy/xrayconfig/runtime_source.go`，其余 paths 保留；本次连续owner合同见 [#1805](../pm/PM10/workers/node-traffic-autonomy.md)。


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
| Responsibility | 已交严格四字段policy decode→PM10 singleton保存leaf；#1494已交七字段匹配策略直接消费，两种wire均可显式Apply/store，四字段不能冒充完整限制。 本题增独立资格保存leaf，由同owner消费；原strict四/七JSON保存合同不放宽。 A独立保存leaf由现owner调用；不让该leaf自行执行Core或覆盖maps/B。 新A只接shared typed plan到PM10持久provider，保存计划不清cycle/不推默认或重新起算；实际施限仍由owner。 |
| Input | Bundle opaque TrafficPolicyDocument JSON：严格旧四字段采集、普通完整七字段（显式A bytes、每普通Client全局B资格/原因/可空到期、每inbound协议/成员），或完整Relay九字段（另需成对非null service_identities/relay_outbounds及合法service_ids）；各自严格校验，残缺不回退旧形状。 新增ApplyClientEligibility typed独立资格载荷/PM10 save provider；前置Node target/content ID在owner/handler内已验证。 新增ApplyNodeQuota typed A request/PM10 SaveNodeQuota provider；原strict四/七字段文档leaf不作为新CLI命令wire。 #2048独立A共享decoder为明确reset_policy的strict五字段request，兼容strict旧四字段/旧三字段received；计划为fixed/daily/weekly/monthly/null（日历精确两键），legacy absent保既有计划。旧4/7字段Bundle保持。 null/unknown/duplicate或来源不匹配拒绝；不drop服务字段降级。 |
| Output | PolicyApplyResult{Applied:true}只表示策略保存成功；不表示运行Core、限制执行或完整Apply。 新增EligibilitySaveResult只表Saved；N01-F03随后F01/F05才表执行。 新增NodeQuotaSaveResult仅表Saved；实际执行继续由同owner F01/F05证明。 新A Saved仍只证明A/plan进度关联原子保存，不证明未来到期执行。 已管 sing-box 复用同一保存叶；确认持久接收后，原回执另报计量失败和执行不可用。 |
| Caller / actor | N02-F03;N08-F06;N01-F03 |
| Calls | N03-F23 |
| State / side effect | 现有strict decode→严格四/七/九字段Validate()→PM10 N03-F23单次写同一singleton，不清usage/counters、不加事务/rollback。#1651已有N08-F06生产内部caller仅在同次Install/F05无错后以本次有效完整七字段或Relay九字段EffectivePolicyJSON消费；F04自身公开合同不变，Applied=true只表示保存，#1658上层同次来源保留已接，#1665成功运行记录已接，完整Apply失败恢复/错误记录已有现生产caller。 本题qualification先独立保存，不回滚执行失败；新Push在同次Install/F05成功后保存effective完整七/九字段。两种保存consumer都不清账，不把Applied/Saved当执行。 本目标A/mode及显式fixed/daily/weekly/monthly/null先同原WithStateTx保存A与当前/最近进度关联，source缺失仍保保存事实；同owner随后读取effective/current真实限制及CycleUsage/F01/F05。没有回写Draft/applied/账本或回滚最新A。 已管 sing-box 的 A 接收和 Deploy Apply 在同一现有锁内顺序处理。存储仍校验目标，写 A 与关联进度；当前官件没有可恢复计量，业务配置、周期提交与施限不发生。 管理 .22 在同一独占锁复用原 ApplyClientEligibility，目标核对后按稳定 ClientID 保存五字段资格。额度与账本保持中心唯一，当前节点报告计量不可用。 |
| Result / debug | decode/validate失败零store，写失败保cause与旧policy/counters；Applied=true不能当已执行，四字段成功也不是完整限制。独立B与旧Bundle优先级已由#1809接通，本目标独立A沿同一raw/effective边界处理。 新A公共失败code=node.policy_apply_failed、event=CMD_TRAFFIC_POLICY_APPLY；有效失败safe data与error并存，非零CLI退出不丢data。 |
| Minimal verification | 本能力真实公开init/同库counter、显式A/B保存重读、SSH/CLI/UDS/Agent/官方Core及逐Node执行/partial证据与PM独立验收见[唯一任务](../pm/PM10/workers/explicit-policy-entry.md#执行与交付证据)。不预置策略/counter冒首次Push，不重跑历史完整矩阵。 #2048 fixed实际行为、正常UI/原同步/VM离线Core、真实事务回滚及同库历史读回的独立证明见[唯一任务](../pm/PM10/workers/node-a-auto-cycle.md#pm-独立验收与产品收口)。 #2160已通过shared日周月边界/短月恢复/纳秒与fixed兼容、原A/B真实SQLite后段回滚/迟报/重复/重开、正常两页和官方Core。PM派前不同Ibis literal/新DB-key独立亲验A离线/B正常cadence、当次收据、四纯GET/26表差量归因、真读错恢复/六控件、同key新PID与原calendar载体；原失败和范围见[日历合同](../pm/PM10/workers/calendar-auto-cycle.md#pm-独立验收与产品收口)。旧完整恢复/WARP矩阵按未变版本复用。 |
| Worker task | docs/pm/PM10/workers/explicit-policy-entry.md;docs/pm/PM10/workers/node-a-auto-cycle.md;docs/pm/PM10/workers/calendar-auto-cycle.md |
| Paths | internal/node/deploy;internal/node/deploy/apply_eligibility.go;internal/node/deploy/apply_node_quota.go |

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
| Responsibility | 拥有真实单配置Apply、来源保留/读取、成功及失败结果/必要恢复；RunAgent唯一连续owner串行调用原ApplyService，中心生产Push已接。独立请求Previous=nil，Bootstrap writer不在本结果。 本题运行替换前用已收F12投影B，policy-commit保存同一实际执行effective策略，原received wire不改。 |
| Input | 生产Apply service消费本次Bundle路径，经RunAgent/deploy.apply绑定；内部InstallMatchedBundleWithFailureOutcome(ctx, MatchedBundleFailureOutcomeInput{RunningRecord MatchedBundleRunningRecordInput,CurrentPolicy quota.FullTrafficPolicyReader,Previous *MatchedBundleRunningRecordResult})与ApplyMatchedBundle(ctx, MatchedBundleFailureOutcomeInput)共用输入。RunningRecord含SourceRetention/Running，SourceRetention含PolicyCommit/StateDBPath，PolicyCommit含Enforcement/PolicyStore，Enforcement含Install/EnforcementRuntime/Reports/APIAddress，Install含ReceivedPath/Target/Counter/Runtime/Core/Now。Running、CurrentPolicy、PolicyStore、Reports、Counter与StateDBPath绑定同一已迁移Node DB；caller配对同次不可变Bundle、实际Core/API/时间并持独占窗口。CurrentPolicy读取当前持久完整七字段或Relay九字段策略，不用旧Bundle policy替代；候选F01按收到策略值、原样nodeID、准确node scope CycleUsage及显式Now评估。Previous可选，只接受此前err=nil生产成功RunningRecord原样收据；从成功到本次失败连续同一caller独占，期间无Core运行进程或配置mutation，不接受手造结果、持久收据或跨调用cache。 生产service在同一独占窗口内复制原wire为私有received文件，从已加载service取得binary/唯一config，绑定production runtime/API与本次time.Now；每请求Previous=nil，不跨调用缓存。 RunAgent将ApplyProvider交唯一连续owner串行调用；ReadCurrentBundle返回原manifest NodeID、TrafficPolicyJSON及既有完整配置/Core/revision，供owner将原三maps/成员与当前policy配对，旧Bundle额度/资格不作恢复权威。 Install明确增加非nil独立资格resolver；原target/Bundle/ConfiguredCore/counter/Now输入语义不改。 现非nil resolver签名不变，本目标返回同次raw结构投影最新已收A/mode+B的effective policy；不新增Core/maps输入或第二Bundle。 #2165 旧ConfiguredCore在切换前独立保留，Bundle验证后只选一次两fixed trusted installed目标并使用实际loaded ConfigPath；Apply不下载。 |
| Output | FailureOutcome返回(MatchedBundleFailureOutcomeResult{RunningRecord,Recovery *ConfirmedConfigRecoveryResult,FailureRecorded *RunningConfigState,RuntimeState bundle.RuntimeState,RunningRevisionID},error)。成功为applied/本次ID；恢复无错为restored/旧ID；Previous与confirmed/同boot门槛成立为unchanged/旧ID；其余按状态合同为unknown或即时unavailable/空ID。失败Upsert成功才FailureRecorded非nil；写错保原RunningRecord、已观察unchanged或已发生restored/旧ID/Recovery，指针nil并保原应用及unchanged-record/restored-record两cause；Get/boot读错为unknown/空ID/nil并保原应用与unchanged-observe。ApplyMatchedBundle返回(MatchedBundleApplyResult{Apply bundle.ApplyResult,Outcome MatchedBundleFailureOutcomeResult},error)，原Outcome/error保持；Apply.NodeID/RevisionID/CoreType取同次retained manifest，未保manifest则空，不借Previous/旧行/错误Context补身份；运行ID/state沿Outcome，仅err=nil整体succeeded，其余failed。Stages仅投影实际事实，完全无阶段才nil，顺序为validate→check-config→apply-config→reconcile-limits→apply-policy→候选record→restore→失败结果record；未触发的阶段省略。validate：Matched.target为failed，input/policy/evaluate/install或retained Manifest.RevisionID非空为succeeded，read/外层未调用不造；Detail仅retained revision_id（可空），失败Error取application完整分支。check-config：Check.RevisionID非空才生成；Started且exit0才succeeded，未启动/非零failed；Detail为revision_id/started，仅Started带exit_code，Error取原typed TestConfigError.Error。apply-config：仅本次检查通过后生成，Matched.FailurePhase=install为failed，否则succeeded；Detail为Install.RevisionID/config_replaced，仅正RebuiltStatus.PID带rebuilt_pid，失败Error取application分支。reconcile-limits：同次候选PolicyCommit.Enforcement.RevisionID非空才生成，Report.Complete决定成功；Detail为revision_id/complete/action_count/recorded_count，仅非空CoreBootID带core_boot_id，失败Error取application分支。apply-policy：PolicyCommit.Policy.Applied=true或该层FailurePhase=policy才生成，Applied决定成功；Detail仅原manifest revision_id/applied，失败Error取application分支。候选StageRecord：RunningRecord.Recorded非nil或FailurePhase=record才生成，位于restore前，指针非nil才succeeded；Detail恰revision_id/running_revision_id/runtime_state/recorded，前两ID均取manifest revision、state=applied、recorded为对应指针非nil的bool，拒写Error取application分支。StageRestore：仅Recovery非nil，Restored决定成功；Detail仅Recovery.RevisionID/restored及非空failure_phase，input/source失败空ID保持，失败Error精确取顶层Join第二恢复分支。失败结果StageRecord：Outcome为unchanged/restored时生成，位于restore后（若有），FailureRecorded非nil才succeeded；Detail同四字段，revision_id取本次manifest（可空）、running ID/state沿Outcome，拒写Error精确取顶层Join第二writer分支。成功阶段Error空，按真实尝试允许两个同名record。read拒绝且已确认unchanged时只有record；target拒绝为validate failed→record；收到policy/evaluate/内层input拒绝为validate succeeded→record（零manifest/install/plan及请求身份不补）；checker未启动为validate succeeded→check-config failed→实际record，整体均failed。候选与恢复不混合，后续policy/source/record/恢复错误不反写此前阶段；记录成功仅证持久化、策略成功仅证保存、F05 Complete仅证本次限制、恢复成功仅证恢复，阶段成功不证候选最终仍运行或整体成功。 生产IPC以安全data对象保原Apply与完整候选Enforcement及必要Recovery报告，失败同时返回非成功error；CLI原字节NDJSON/nonzero保留。 原source helper最小增加NodeID/TrafficPolicyJSON元数据，只读成功不证明live revision。 新增EffectivePolicy/EffectivePolicyJSON供本次F01/候选/保存；原TrafficPolicy/TrafficPolicyJSON继续表示raw Bundle，无认证/raw source反建。 #2165 check/apply detail新增同次实际core_version/binary_path/binary_sha256；未执行不造pair，与Enforcement/boot/requested配对。 |
| Caller / actor | N01-F03;N07-F04 |
| Calls | N08-F01;N08-F02;N08-F03;N08-F05;N07-F04;N08-F04;N06-F01;N06-F05;N08-F07;N08-F08;N03-F07;N04-F05;N04-F10;N03-F24 |
| State / side effect | FailureOutcome只调用InstallMatchedBundleWithRunningRecord一次；Install→F05→匹配策略→原wire→Running.Upsert均成功后沿Recorded返回applied/本次ID，不重复成功gate或观察。应用出错且同次checker Started、ExitCode=0后才调用RestoreConfirmedConfig一次；旧running选旧原始源，沿同次依赖及已校验manifest NodeID，以当前持久完整策略恢复Install/F05。恢复无错才restored/旧ID，再以本次requested和恢复旧Core元数据一次原Upsert保存restored/failed；恢复错保原应用/恢复cause和部分事实，再一次xray.NewRuntimeStatusProvider().GetRuntimeStatus(ctx)读取固定xray.service真实MainPID及必要/proc：零PID为unavailable/空ID，正PID或读取错为unknown/空ID，读取错另加observe cause，不写失败单例。unchanged仅准入：实际checker已启动非零退出；Check.RevisionID非空但Started=false（零ExitCode不证成功）；Matched.FailurePhase为read、target、收到策略strict decode/ValidateFull拒绝的policy、evaluate或检查前内层input。仅后五类未保manifest，豁免本次空manifest NodeID/CoreType比较，requested及公共请求身份保持空；两类checker拒绝仍比较retained manifest、本次requested取其revision。空Check.RevisionID的prepare/write、外层Running/SourceRetention/PolicyCommit/Enforcement输入错误不扩；安装后PolicyCommit policy失败仍走原恢复链。Previous须Recorded非nil、FailurePhase空、SourceRetained及Policy.Applied为真，record为applied/succeeded、requested=非空running、SourceRevisionID空；manifest/Install/F05 revision一致，manifest CoreType/Version及Install binary/config与record相同，ConfigReplaced、正RebuiltStatus.PID、F05 Complete/非空CoreBootID均成立，F05 Node/Core配对原manifest/实际Install.Core，当前Core/API与原收据一致；除五类例外，原manifest NodeID/CoreType还须配对本次manifest。随后一次同库Running.Get核confirmed revision/Core元数据/路径与原record相同且空Source（当前requested可变），一次production GetXrayBootID核同PID:starttime，成立才unchanged/旧ID及一次原Upsert保存unchanged/failed。缺Previous或静态配对不符不额外观察/写入；缺证、confirmed或boot不符仍unknown/空ID/零失败写入。unknown/unavailable不借旧行补ID、不覆盖confirmed恢复选源；恢复前不覆盖旧行。已正常提交的新策略保留，恢复不额外写或回退策略，准确周期/累计/raw及F05事实保持。ApplyMatchedBundle只投影上述一次执行，不新增读源、checker、观察、writer、恢复、DB/事务/锁/cache/retry/schema或状态来源。N07-F04反向只调ReadCurrentBundle helper，不递归完整Apply；N08-F06→N08-F07→N03-F08映射现有成功/必要失败Upsert，无独立RecordDeployment函数或新调用边。 生产caller为RunAgent注册的deploy.apply service，整个接收/实际binding/应用/恢复/来源/record/结果形成共享串行窗口，同库依赖/API/Now实际绑定；Previous=nil，因此前置拒绝缺连续成功收据时unknown空运行ID，不写旧行补身份。原上传文件不删，received临时文件在本次结束清理，confirmed source保留。 上述单次service由N01-F03唯一连续owner调用，新请求先终止日常窗口，成功仅由本人亲历的原始F05结果接续日常窗口；不改内部Previous准入、不为独立请求缓存成功。原source helper的NodeID与TrafficPolicyJSON用于严格同源配对。 本题raw Bundle目标/完整策略通过后resolver覆盖已收F12；读取error在运行替换前终止。F01/过滤候选/F05同effective；成功才commit EffectivePolicyJSON；原immutable received/source、running标识、失败三态/受控恢复/Previous=nil合同均保留。后到旧Bundle不得短暂放宽已收限制。 独立A/mode与B同样在运行替换前覆盖合法raw种子；raw验证/received/source仍原字节，effective F01/F05成功后的原policy commit写同次A/mode。无独立A时仍用本Bundle合法种子，读取错不回退旧A；原算法和独立Previous=nil不改。 #2143收到/保留原完整九字段policy与service/outbound来源，仍复用原target/current限制/F05/source/running/失败恢复链；不能把Saved或applied字段单独冒运行受限成功。 #2165 跨binary前先核旧trusted loaded pair、完整immutable confirmed source与Running精确配对，缺/不符在Stop前准确拒绝并提示原旧target显式Push建source；首次Bootstrap/同旧target不加全局gate。check exit0后原一次Restore传旧pair/source和恢复时最新A/最近B/counter/now；保新requested失败cause及真实旧restored，unknown/unavailable不覆confirmed source。原完整auth/email/level/maps和非零raw/cycle/lifetime/ledger/自动计划保持，Previous=nil无新cache。 sing-box 使用同一接收/target 和独占窗口；#2299 在既有已核 Core/version 的严格匹配策略临时语境下消费普通 HY2 的真实同次 native/member、原 A/B 覆盖/F01、稳定名与原认证及 TLS 60s，有效候选原官方 check。原 VLESS 明文保持；#2300 又同原真实持久编译/member及 Plan 保 VLESS RAW/WS literal path/gRPC string service_name（含空）各 None/TLS 原值、绝对证书/私钥引用，旧高级/片外拒绝不变；仅过滤原允许成员/A父拒绝移除业务 inbound。#2301 只在显式 dns 时接受 .14 原唯一 local DNS server 与同一个 direct.domain_resolver 的 server=local / 四个精确策略，及 .15 原可选一个正确族具体无 zone、非 mapped/unspecified bind；保该原生值、原仅 route.final 与管理地址，片外 DNS/额外字段仍拒绝；原无 DNS /单独绑定 raw outbounds 不被收紧。 计量仍不可用则 apply skipped/accounting failed/unknown/空运行revision/无Complete，目标官校拒绝在 check，零配置、策略、计数、施限或运行记录修改；正式中心 Push503 保持。 |
| Result / debug | 保留RunningRecord.FailurePhase、嵌套安装/F05/策略/来源/record事实、原TestResult及stdout/stderr；Apply直接返回原Outcome/error，不重包、吞cause或凭FailureRecorded=nil抹已观察身份。前置拒绝Recovery=nil，不造未调用或跳过阶段。原read PathError/decode、target DomainError/sentinel、policy strict decode/ValidateFull及json.UnmarshalTypeError、evaluate/F01/CounterRepo与closed-DB、内层input、checker TestConfigError/PathError/permission cause保持errors.As/Is可达。unchanged观察/写入错误以unchanged-observe/unchanged-record与原应用errors.Join；restored写错以restored-record保两cause及恢复事实；恢复错保应用/恢复两cause，读取错再以observe保第三cause。公共阶段Error不替代返回error：validate/apply-config/reconcile-limits/apply-policy/候选record失败取原application（顶层Join第一项）完整包装，check-config取本次typed TestConfigError，restore失败取第二恢复分支，失败record取第二unchanged-record/restored-record分支及DomainError/SQLite cause；不字符串解析、递归剥包装或拿总Join替代。双writer拒写保两个failed record及中间restore succeeded；收到policy/evaluate/内层input拒绝的validate Error空，checker未启动started=false且无exit_code、不造apply-config/restore。错误/Detail不输出认证、完整配置或策略payload；unknown不等于完成全部失败分类，旧行或正PID不独立证明运行revision。 生产IPC保安全Apply/report/recovery数据与非成功error，公共error不回显cause/payload，内部result/error继续可达。 |
| Minimal verification | 生产双Node关键路径与PM固定head独立验收见[唯一任务](../pm/PM10/workers/client-eligibility-sync.md#执行与交付证据)；Controller同库默认polling、真实SSH/CLI/UDS、独立NodeDB/Agent/官方Core/Stats/F05与新连接。服务管理命令隔离真实Core，非宿主systemd/Bootstrap；不重跑历史完整矩阵。 #2165 必要source/effective/recovery/record及strict receipt、固定计划/slot/两目标映射/完整REST-Web均独立通过；PM派前不同业务输入与正式自构建完整正常现场、144原件/双SQLite/当前限制/一次旧pair恢复/同库重开及先限资源保全已核，精确证据/原失败/arm64构建边界见 docs/pm/PM07/workers/normal-core-update.md。 #2299 Node v0.1.7-pm07.8 exact c4fa94b 的同真实持久revision/B/A→原 Bundle→CLI/UDS/Agent/固定官方1.14.4 两次 PM 独立 check0/候选摘要，隔离原两身份实际正对照、最近资格允许/认证拒绝及A父拒绝无listener；W另缺key check1，旧管理/DB/上传/运行修订与 Push503 保持，非现场施限，arm64仅构建。 #2300 Node v0.1.7-pm07.9 exact 60f655f5：PM 派前七真实 matched，.8 RAW check0/六prepare；拟发行 amd64七形态+A拒绝8 check0同独立摘要、缺key check1，原客户端14/14正对照与候选17次7成功10预期拒绝、父拒绝无监听；原状态/正式 Push503，arm64仅构建。 #2301 Node v0.1.7-pm07.10 exact 3e8c8ae5：PM 派前真实 11 同次保存/持久 revision/B→matched Bundle，.9 的默认和仅 v4/v6 三次 check0/独立摘要、6 次成功1资格拒绝，四策略及四组合8次 prepare；.10 用同一独立11 Bundle及 A 父拒绝共12 check0/摘要同、旧3摘要完全同，实际同摘要18次普通 TCP 请求16成功2资格拒绝、A父拒绝无业务监听；原6表/管理代、accounting/正式Push503保持。 另 W 独立输入12 check0/23实际请求，片外DNS仍拒绝；arm64仅构建。 |

技术合同与验收证据按问题定位；以下旧任务中的逐轮进度不覆盖上表当前合同。原始SHA、日志及生命周期保留在对应任务/PR。

[PM08 #1594](../pm/PM08/workers/n08-f06-current-bundle-source.md)；[PM08 #1637](../pm/PM08/workers/n08-f06-matched-bundle-install-1637.md)；[PM08 #1644](../pm/PM08/workers/n08-f06-bundle-enforcement-1644.md)；[PM08 #1651](../pm/PM08/workers/n08-f06-policy-commit-1651.md)；[固定验收](https://github.com/wcyws/xui/pull/1656#issuecomment-5875762297)。

[PM08 #1658](../pm/PM08/workers/n08-f06-source-retention-1658.md)；[固定验收](https://github.com/wcyws/xui/pull/1663#issuecomment-5876149236)；[PM08 #1665](../pm/PM08/workers/n08-f07-running-record-1665.md)；[固定验收](https://github.com/wcyws/xui/pull/1670#issuecomment-5876574268)；[#1679内部失败选择](../pm/PM08/workers/n08-f06-failure-outcome-1679.md)。

[PM08 #1686](../pm/PM08/workers/n08-f06-restored-failure-record-1686.md)；[#1701](../pm/PM08/workers/n08-f06-confirmed-unchanged-1701.md)；[PM08 #1693](../pm/PM08/workers/n08-f06-unavailable-observation-1693.md)；[#1706外层直接消费](../pm/PM08/workers/n08-f06-apply-result-1706.md)；[#1711检查阶段](../pm/PM08/workers/n08-f06-check-stage-1711.md)。

[#1716安装阶段](../pm/PM08/workers/n08-f06-apply-config-stage-1716.md)；[#1721限制阶段](../pm/PM08/workers/n08-f06-reconcile-limits-stage-1721.md)；[#1726策略阶段](../pm/PM08/workers/n08-f06-apply-policy-stage-1726.md)；[#1731恢复阶段](../pm/PM08/workers/n08-f06-restore-stage-1731.md)；[#1736记录阶段](../pm/PM08/workers/n08-f06-record-stage-1736.md)。

[PM独立固定验收](https://github.com/wcyws/xui/pull/1739#issuecomment-5923529386)；[#1741目标校验阶段](../pm/PM08/workers/n08-f06-validate-stage-1741.md)；[#1746读取失败后的unchanged](../pm/PM08/workers/n08-f06-read-failure-1746.md)；[PM独立验收](https://github.com/wcyws/xui/pull/1749#issuecomment-5924471187)；[#1751目标校验失败后的unchanged](../pm/PM08/workers/n08-f06-target-failure-1751.md)。

[PM独立固定验收](https://github.com/wcyws/xui/pull/1754#issuecomment-5924984768)；[#1756收到策略拒绝后的unchanged](../pm/PM08/workers/n08-f06-policy-failure-1756.md)；[PM独立验收](https://github.com/wcyws/xui/pull/1759#issuecomment-5925432850)；[#1761限制评估失败后的unchanged](../pm/PM08/workers/n08-f06-evaluate-failure-1761.md)；[PM独立固定验收](https://github.com/wcyws/xui/pull/1764#issuecomment-5927274959)。

[#1770候选检查器未启动](https://github.com/wcyws/xui/pull/1772)；[PM独立固定验收](https://github.com/wcyws/xui/pull/1772#issuecomment-5949528660)。

[内层input拒绝](../pm/PM08/workers/n08-f06-input-failure-1765.md)；[对应独立固定验收](https://github.com/wcyws/xui/pull/1768#issuecomment-5929532154)。
| Worker task | docs/pm/PM10/workers/client-eligibility-sync.md |
| Paths | internal/node/deploy;internal/node/deploy/install_matched_bundle_config.go;internal/node/deploy/install_matched_bundle_policy_commit.go |

## N08-F07 — `RecordDeployment(result)`

| Field | Current contract |
|---|---|
| Owner | PM08 / Node Core Runtime & Deployment Apply |
| Kind / points | service / 8 |
| Responsibility | 保存已真实完成的成功applied/succeeded、真实恢复后的restored/failed和N08-F06全部现有Previous准入内已确认unchanged/failed结果。记录职责在原成功链/FailureOutcome的一次Running.Upsert中完成，未新增独立RecordDeployment函数或调用边；其他失败分类/记录及完整服务仍后继。公开汇总由RunAgent原deploy.apply/ApplyService消费N08-F06的真实链，完整结果与亲验入口取#2165。 |
| Input | 完整RecordDeployment目标仍取本次/实际标识及应用/恢复结果；现有记录职责由N08-F06真实链直接消费caller-owned同库RunningConfigRepo。成功输入只取InstallMatchedBundleWithRunningRecord中同次SourceRetention无错后的manifest及实际Install.Core，不接受手造成功值绕过生产前链；restored输入只取同次已校验manifest与真实Restore/Install/F05无错结果，构造本次requested及恢复旧running/Core元数据。unchanged输入只取此前err=nil原样生产成功Previous、连续同一caller独占且无Core运行进程/config mutation、同库confirmed/当前Node/Core/API/production同boot全部配对后的旧running/Core元数据；完整门槛及实际拒绝集合按N08-F06状态合同。read/target/收到策略strict decode或ValidateFull拒绝/evaluate/内层input五类未保manifest，requested和公共请求身份空，不能从Previous或旧行补；实际checker非零退出或Check.RevisionID非空但Started=false仍比较本次retained manifest Node/Core，requested取本次revision。外层Running/SourceRetention/PolicyCommit/Enforcement输入拒绝不扩。 |
| Output | 成功Upsert后以MatchedBundleRunningRecordResult.Recorded返回已持久*RunningConfigState；restored/failed或已确认unchanged/failed的Upsert成功后才以MatchedBundleFailureOutcomeResult.FailureRecorded返回已持久状态，写成功前为nil。失败写错不抹已发生restored/旧ID/Recovery或已观察unchanged/旧ID，保原RunningRecord、nil指针及原应用与restored-record/unchanged-record两cause。缺证或观察错误不写失败记录。N08-F06 ApplyMatchedBundle将原Recorded/FailureRecorded、Outcome/error直接交Go caller并投影真实StageRecord，整体仍按原error失败；record Detail恰revision_id/running_revision_id/runtime_state/recorded，仅证该次尝试及持久化。read成功确认后只有record；target为validate failed→record；收到policy/evaluate/内层input为validate succeeded→record且请求身份空；checker未启动为validate succeeded→check-config failed→实际record且requested取retained manifest。不造未执行的apply/F05/policy/restore。完整DeploymentRecord/RecordDeployment服务及完整NodeApplyResult仍后继，无新增独立writer。 |
| Caller / actor | N08-F06 |
| Calls | N03-F08 |
| State / side effect | 成功记录仅在同次Install→F05→策略→原wire无错后，以manifest revision/CoreType/CoreVersion及实际安装binary/config构造requested=running=非空revision、空Source、applied/succeeded；一次N03-F08 Upsert，由repo自行校验和事务保存，成功才Recorded非nil。nil repo在前链前拒绝，前错零写；record错保已发生事实和旧持久行，Core可能已改变，不能伪造恢复。restored记录仅在真实Restore/Install/F05无错后，一次同库Upsert保存本次manifest requested、恢复旧running/Core元数据、restored/failed，仍保原应用错误；恢复选源前不覆盖旧行。unchanged复用N08-F06同一原Upsert：Previous的Recorded/SourceRetained/Policy.Applied/manifest-Install-F05、ConfigReplaced/正PID/Complete/非空boot及当前Node/Core/API全部配对；一次Running.Get核同库confirmed旧revision/Core元数据/路径/空Source，一次production GetXrayBootID核同PID:starttime，成立才保存本次requested、旧running/Core元数据、unchanged/failed。仅read、target、收到policy拒绝、evaluate、检查前内层input五类免本次空manifest NodeID/CoreType比较且requested空；checker已启动非零退出或实际未启动仍保retained manifest比较和请求ID，零ExitCode不表示成功。evaluate仍以收到策略、原样nodeID、准确CounterRepo.CycleUsage及Now只读评估；安装后的PolicyCommit policy错误及恢复链保持，外层依赖错误/空Check.RevisionID的prepare或write不扩。缺证、绑定/confirmed/boot不符为unknown/空ID/零失败写，Get/boot错误不调用writer；恢复失败及其余未准入前错零失败写，unknown/unavailable不覆盖confirmed恢复选源。失败Upsert拒写保持旧持久行、已观察身份/恢复事实、FailureRecorded=nil及原应用与对应record两cause。完整七字段策略、准确CycleUsage/累计/raw及F05事实保持；无新provider、状态来源、cache、锁或调用边，N08-F06→N08-F07→N03-F08仍映射这些直接Upsert职责。 #2165 成功只配同次fixed manifest及实际selected binary/loaded config；失败恢复记录仍旧pair/source元数据，安装本身零Running写。原同一Upsert/provider/调用边保持。 |
| Result / debug | 成功记录保input/原前段/record阶段与%w cause；Recorded=nil不冒称持久成功。restored写错用restored-record，unchanged写错用unchanged-record，与原应用errors.Join保两完整cause、原RunningRecord、已观察旧ID/state或Recovery及FailureRecorded=nil。F06的Get/boot读取错保unchanged-observe/unknown且不调用writer。read PathError/decode、target DomainError/sentinel、policy类型/验证、evaluate/F01/CounterRepo closed-DB、input、checker TestConfigError/PathError/permission，以及writer DomainError/SQLite包装仍errors.As/Is可达。公共失败结果record Error只取顶层Join第二writer完整分支，候选record/target validate失败由F06取第一application；收到policy/evaluate/内层input的validate Error空。checker未启动check-config failed、started=false、无exit_code，不造apply-config/restore。空manifest/请求身份不借旧行补；record成功仅证该次持久化，旧行或阶段成功不独立证明最终Core运行或整次应用成功。 |
| Minimal verification | 复用真实生产链的TestApplyMatchedBundleProductionSummary，按实际变更取最小行为证明；不要求继承历史完整矩阵。官方Xray、生产旧新持久revision/Bundle、迁移NodeDB/完整policy/准确CycleUsage/F01/Install/F05证明成功记录和恢复后失败记录；官方checker非零拒绝及read/target/收到policy/evaluate/内层input/实际checker未启动按N08-F06门槛消费同一writer。缺成功收据、API错配或真实重启后旧收据不冒称unchanged；同收据/confirmed/同boot才恰一次failed Upsert，五类空requested与checker本次requested区分；计数trigger/SQLite拒写区分真实提交、零提交和原行保持。Get/boot读错不写，拒写保两完整cause、原结果/已观察身份与nil指针；真实四字段record及validate/check顺序、两个record中间restore均不伪造。有效文件、当前完整策略、准确周期/累计/raw、F05/旧wire、恢复选源及重开repo/来源保持。CompiledNode seeded、Start受控，不证明完整compiler、生产systemd/Agent，实际Apply公共caller仍仅测试。成功与恢复技术入口见本节证据索引；最新checker未启动[任务](../pm/PM08/workers/n08-f06-checker-start-failure-1770.md)及[PM独立固定验收](https://github.com/wcyws/xui/pull/1772#issuecomment-5949528660)保存真实日志与限制；逐轮SHA/计数/版本/生命周期保留为证据，不写成当前强制步骤。 #2165 必要source/effective/recovery/record及strict receipt、固定计划/slot/两目标映射/完整REST-Web均独立通过；PM派前不同业务输入与正式自构建完整正常现场、144原件/双SQLite/当前限制/一次旧pair恢复/同库重开及先限资源保全已核，精确证据/原失败/arm64构建边界见 docs/pm/PM07/workers/normal-core-update.md。 |

技术合同与验收证据按问题定位；以下旧任务中的逐轮进度不覆盖上表当前合同。原始SHA、日志及生命周期保留在对应任务/PR。

[PM08 #1686](../pm/PM08/workers/n08-f06-restored-failure-record-1686.md)；[PM08 #1665](../pm/PM08/workers/n08-f07-running-record-1665.md)；[#1701](../pm/PM08/workers/n08-f06-confirmed-unchanged-1701.md)；[#1746读取失败后的unchanged](../pm/PM08/workers/n08-f06-read-failure-1746.md)；[PM独立验收](https://github.com/wcyws/xui/pull/1749#issuecomment-5924471187)。

[#1751 target失败记录](../pm/PM08/workers/n08-f06-target-failure-1751.md)；[PM独立固定验收](https://github.com/wcyws/xui/pull/1754#issuecomment-5924984768)；[#1756收到策略拒绝后的unchanged](../pm/PM08/workers/n08-f06-policy-failure-1756.md)；[PM独立验收](https://github.com/wcyws/xui/pull/1759#issuecomment-5925432850)；[#1761限制评估失败后的unchanged](../pm/PM08/workers/n08-f06-evaluate-failure-1761.md)。

[PM独立固定验收](https://github.com/wcyws/xui/pull/1764#issuecomment-5927274959)；[#1770候选检查器未启动](https://github.com/wcyws/xui/pull/1772)；[PM独立固定验收](https://github.com/wcyws/xui/pull/1772#issuecomment-5949528660)。

[内层input拒绝](../pm/PM08/workers/n08-f06-input-failure-1765.md)；[对应独立固定验收](https://github.com/wcyws/xui/pull/1768#issuecomment-5929532154)。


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


## N09-F01 — `(*cert.ACMEClient).InstallACMEClient(ctx) error`

| Field | Current contract |
|---|---|
| Owner | PM12 / Domain, Cloudflare & Certificate Autonomy |
| Kind / points | service / 3 |
| Responsibility | 只准备固定acme.sh、dns_cf及原GPLv3许可证，不运行裸installer/cron/upgrade。 |
| Input | caller context、Node本域client Root |
| Output | error；两固定脚本及同 pin LICENSE.md 准备/核hash |
| Caller / actor | N09-F03;N09-F04 |
| Calls | — |
| State / side effect | pin181425b3；两脚本与LICENSE.md三项SHA256均核实，既有字节核hash，缺才下载核hash后0600安装，许可证随原源码保留。生成私钥/account/candidate在profile私有workspace，不接有效TLS路径/reloadcmd。 |
| Result / debug | 原始ACME输出不转公共日志；进程组取消并收集。 |
| Minimal verification | TestACMEClientPrepareVM真实source/hash/--version；TestACMEProcessCancellationCollectsShellAndChild；PM正常外部Issue实核同pin两脚本与许可证hash并执行原字节。 |
| Paths | internal/node/cert/acme.go |
| Worker task | docs/pm/PM12/workers/node-certificate-autonomy.md |

## N09-F02 — `(*cert.Service).ApplyCertificatePolicy(ctx, Policy) (PolicyReceipt,error)`

| Field | Current contract |
|---|---|
| Owner | PM12 / Domain, Cloudflare & Certificate Autonomy |
| Kind / points | service / 3 |
| Responsibility | 核Node/固定关联后持久收到的root-only策略。 |
| Input | 明确profile_id/node_id/hostname/provider_id/zone_id/token/ca_directory/optional account_email/固定双路径 |
| Output | PolicyReceipt{profile_id,node_id,received_at,received} |
| Caller / actor | N02-F03 |
| Calls | — |
| State / side effect | StateDBPath父目录certificates/下profile哈希目录0700、policy0600原子文件；同profile不并发作业，重复策略不清ACME state或解除owner blocked。接收只写policy，RunAgent持立即/24h检查；不安装裸cron或变AgentConfig。 |
| Result / debug | 无token/key/raw输出；失败沿CMD_CERTIFICATE安全码。 |
| Minimal verification | TestPolicyPersistenceAndIndependentSafeResult；原正常CLI receipt/Agent重启daily skip材料。 |
| Paths | internal/node/cert/policy.go; internal/node/cert/renewal.go |
| Worker task | docs/pm/PM12/workers/node-certificate-autonomy.md |

## N09-F03 — `(*cert.Service).IssueCertificate(ctx,profileID) (OperationResult,error)`

| Field | Current contract |
|---|---|
| Owner | PM12 / Domain, Cloudflare & Certificate Autonomy |
| Kind / points | service / 3 |
| Responsibility | Node本地产key/account/DNS-01候选，再提交唯一owner。 |
| Input | 明确已收profile ID、Agent/request contexts |
| Output | 安全OperationResult；真实ACME退出/commit/失败或unknown |
| Caller / actor | N02-F13 |
| Calls | N09-F01;N01-F03 |
| State / side effect | ACME网络在owner外，20分钟有限作业、per-profile admission；候选隔离，取消收集shell/children并拒绝晚到提交。实际owner.InstallCertificateFiles是N01-F03；不直接调F05或旧F06。last_attempt/current/last_check独立持久，原始secret/ACME输出不回中心。 |
| Result / debug | OperationResult有限failure_code/phase，不输出token/key/ACME raw。 |
| Minimal verification | 取消/持久结果聚焦证明及原VM owner/TLS按未变版本复用；PM正常页面→原Task/SSH/CLI/UDS→固定acme.sh真实DNS-01/CA首次installed/unloaded，实际TXT等待中tick/expiry与原TLS消费见唯一任务；staging不冒生产信任。 |
| Paths | internal/node/cert/acme.go; internal/node/cert/renewal.go |
| Worker task | docs/pm/PM12/workers/node-certificate-autonomy.md |

## N09-F04 — `(*cert.Service).RenewCertificates(ctx,now,profileID,force) / RunDaily / CollectCertificateAutonomy`

| Field | Current contract |
|---|---|
| Owner | PM12 / Domain, Cloudflare & Certificate Autonomy |
| Kind / points | service / 3 |
| Responsibility | 按真实domain state判due或显式force，复用真实候选/owner路径并保独立结果。 |
| Input | 明确now/profileID/force；daily force=false，手动指定force=true；同服务安全只读collector |
| Output | OperationResult；AutonomyObservation{node_id,observed_at,profiles} |
| Caller / actor | N02-F14;N01-F01;N10-F06 |
| Calls | N09-F01;N01-F03 |
| State / side effect | RenewalDue读Le_CertCreateTime/Le_NextRenewTime，区分not_installed/not_issued/state_unavailable/not_due；skip不覆盖最近实际失败/commit。RunAgent立即及24h检查，旧current中断标unknown不重放；Drain关闭admission并等待作业。collector只读安全policy/last_operation/current_operation/last_check，F07 install结果独立。公开now/force与timer接线不冒生产墙钟自然到期。 |
| Result / debug | 有限安全OperationResult；恢复损坏使本域unavailable，原Agent命令保留。 |
| Minimal verification | TestDailySkipAndRestartPreserveRealFailedAttempt、TestRenewalDueUsesExplicitNowAndDistinctMissingFacts、TestCancellationDrainsWithoutSubmittingLateCandidate；PM独立中心停止后正常CLI force共享真实renew安装/受限加载、等待中tick/expiry和counter/source保全、Agent state重启/中心纯读回看；force/公开now/timer与未观察生产自然due分列。 |
| Paths | internal/node/cert/renewal.go; internal/node/cert/renewal_state.go |
| Worker task | docs/pm/PM12/workers/node-certificate-autonomy.md |

## N09-F05 — `InstallCertificateFiles(result)`

| Field | Current contract |
|---|---|
| Owner | PM12 / Domain, Cloudflare & Certificate Autonomy |
| Kind / points | service / 3 |
| Responsibility | 验证本机候选后安装到显式固定路径，并生产 PM12 安装记录。 |
| Input | 显式 profileID、预期域名、本机候选 PEM/fullchain 与配对私钥路径、固定目标路径及本次旧文件恢复上下文 |
| Output | error（保留实际步骤与文件/Meta cause）；调用方恢复上下文记录本次备份及替换事实 |
| Caller / actor | N01-F03 |
| Calls | N03-F04;N03-F05 |
| State / side effect | PM12 在现有 cert 包永久拥有 cert.installations 单 key JSON；同库 Meta Get/Set 按 profile 保路径及最近持久化 install stage/outcome/time，保留其他 profile。文件与 SQLite 非跨介质原子；持久失败返回真实 cause，不冒称该尝试已记录。成功仅表示文件与安装记录成功；保留恢复材料，不表示签发/续签/Core 加载/限制 ready。域名和到期由后继读真实 PEM，不缓存。 |
| Result / debug | 验证候选后替换；保留本次失败恢复上下文。 |
| Minimal verification | 按本函数明确行为选择最小验证；无固定单元/集成数量、覆盖率或形式 Gate。 |


## N09-F06 — `ReloadXrayAfterRenew()`

| Field | Current contract |
|---|---|
| Owner | PM12 / Domain, Cloudflare & Certificate Autonomy |
| Kind / points | service / 3 |
| Responsibility | 保留已交RenewalReloader的单次RestartActive适配leaf。 |
| Input | ctx；原leaf只依赖RestartActive provider，无证书候选或文件恢复输入 |
| Output | error；透传原restart/status cause |
| Caller / actor | — |
| Calls | N04-F04 |
| State / side effect | 原leaf产品字节保持；只调用一次N04-F04，不安装/回滚文件、不施限，当前issue/renew无此生产caller。#2127完整活跃证书更新/本次文件恢复/当前限制重建在N01-F03唯一owner内，不以该leaf冒充完整自治。 |
| Result / debug | 透传真实cause，无重试/fallback；success仅restart leaf。 |
| Minimal verification | 原N09-F06固定版本证据复用；本题owner/F05/Restore关键转换见#2127。 |
| Paths | internal/node/cert/reload_xray_after_renew.go |
| Worker task | docs/pm/PM12/workers/node-certificate-autonomy.md |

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
| Output | XrayMetrics：nullable Runtime(PID/RSSBytes/StartedAt/ExitStatus)、Version、AutomaticRestartCount、Listeners(Protocol/Address/Port)；Unavailable按段保留底层cause文本 #2165 原附属online安全段只扩两fixed版与准确commit，原client_ids/三时间/坏段独立unknown保持。 |
| Caller / actor | N10-F06 |
| Calls | N04-F05 |
| State / side effect | 单次复用N04-F05；活PID的/proc/PID/exe version与同PID fd/net观察TCP LISTEN和未连接bound UDP；systemd NRestarts仅自动重启计数，可被非自动start/reset-failed重置，非历史总数。PID0保留runtime，version/listeners不可用；成功空listeners为非nil空列表，失败段nil且独立成功保留。不缓存/重试/改系统，不证明配置应用或业务ready，非原子跨源快照。 #2165 不改Stats reset/采集计量/raw/history，最近观察不证明旧Push可确认，不加新writer/endpoint。 |
| Result / debug | 不依赖公网 |
| Minimal verification | 按本函数明确行为选择最小验证；无固定单元/集成数量、覆盖率或形式 Gate。 #2165 必要source/effective/recovery/record及strict receipt、固定计划/slot/两目标映射/完整REST-Web均独立通过；PM派前不同业务输入与正式自构建完整正常现场、144原件/双SQLite/当前限制/一次旧pair恢复/同库重开及先限资源保全已核，精确证据/原失败/arm64构建边界见 docs/pm/PM07/workers/normal-core-update.md。 |


## N10-F03 — `CollectRunningConfigSnapshot()`

| Field | Current contract |
|---|---|
| Owner | PM09 / Telemetry, Events & Dashboard Read Models |
| Kind / points | service / 3 |
| Responsibility | 原持久运行观察与同owner当前运行确认分段，互不冒充。 |
| Input | 原持久collector无业务参数；独立CollectRuntimeConfirmation(ctx)由caller绑定同owner的只读provider。 |
| Output | 原*RunningConfigState；缺记录nil,nil保持。独立RuntimeConfirmation含安全Node/revision/Core/boot/结束observed_at/confirmed/reason/limits及error，不冒充ApplyReceipt。 |
| Caller / actor | N10-F06 |
| Calls | N07-F01;N01-F03 |
| State / side effect | 原CollectRunningConfigSnapshot仍原样委托GetRunningConfig，缺行nil、旧active只为未核实source、原错误保持。新增同owner本次只读确认由RunAgent注入snapshot，不从旧行/PID/文件/用户集合证明完整revision；不缓存/写入或拼五段为原子现场。 |
| Result / debug | 返回实际配置标识、Core类型/版本、运行状态。 |
| Minimal verification | 本题最小真实证明与固定验收见[运行确认任务](../pm/PM09/workers/runtime-confirmation.md#执行与交付证据)：同owner/官方Core/CLI/SSH/parser/Task，当前A/B与unknown边界；system-manager隔离不证明宿主systemd或Bootstrap。 |

具体可调用合同与最小证明见 [PM08 #1182](../pm/PM08/workers/running-state-1182.md)。单例字段为 sourceRevisionId/requestedRevisionId/runningRevisionId、coreType/coreVersion/binaryPath/configPath、runtimeState/status；旧 active 仅未核实来源，读取错误保留 cause，不据 PID 或文件推定已应用。本片只有真实存储与 service→runtime.status/PM09 collector，生产 Agent composition 和完整 Apply 尚未交付。
| Worker task | docs/pm/PM09/workers/runtime-confirmation.md |


## N10-F04 — `CollectTrafficSnapshot()`

| Field | Current contract |
|---|---|
| Owner | PM09 / Telemetry, Events & Dashboard Read Models |
| Kind / points | service / 3 |
| Responsibility | node/inbound/outbound/client。 |
| Input | NewTrafficSnapshotCollector 注入 SnapshotTraffic() (trafficcontract.TrafficContributionSnapshot, error) provider；caller 从同库 node.id 构造真实 N05-F07 snapshotter |
| Output | (trafficcontract.TrafficContributionSnapshot, error)；一次调用原样返回 PM10 同一 DTO 和 exact error/cause，不复制结构或切片 原同一TrafficContributionSnapshot现可携Node持久recovery坐标依据；仍是原provider透传，不重算真实值。 |
| Caller / actor | N10-F06 |
| Calls | N05-F07 |
| State / side effect | 已实现单次 N05-F07 委托，直接返回同一 DTO/error；不覆盖来源 node_id，不以 policy/readiness 阈值拒收旧累计或解绑 client。保留四 scope lifetime/cycle、正常 []/node:null、逐行持久写入时间和失败区别；不声明统一采样时间/freshness/完整采集。collector 不管理 DB；N10-F06 外层 Snapshot/readiness/error-duration、IPC/传输/production polling 与中心水位入账另行交付。 |
| Result / debug | State DB |
| Minimal verification | 按本函数明确行为选择最小验证；无固定单元/集成数量、覆盖率或形式 Gate。 |
| Worker task | N10-F04;docs/pm/PM14/workers/node-recovery.md |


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
| Responsibility | 同步组合五个本机/持久观察及四个可缺独立扩展，保独立结果与时间。 |
| Input | context与caller已绑定System/Xray/RunningConfig/Traffic/Certificates五源；另可绑定ManagementHealth/RuntimeConfirmation/NodeACycle/XrayOnline独立collector。 另可绑定CertificateAutonomy=cert.Service.CollectCertificateAutonomy，只读本域真实结果。 |
| Output | 同一NodeSnapshot五段与可缺五扩展各自Value/Duration/Err；XrayOnline成功含node_id/source/revision_id/core_type/core_version/observed_at/client_ids，失败/缺源独立，不转换其它DTO/原cause。 新增可缺CertificateAutonomy段，各自Value/Duration/Err，原五段及其它扩展保持。 #2143runtime_confirmation内部限制决定scope.type可为service，与普通client区分；安全online仍只返回普通Client IDs。 #2160原可缺NodeACycle段保四kind计划、UTC/null及历史执行事实；shared carrier变更不新增collector/scheduler。 已绑定的 SingBox 管理观察有独立 Value/Duration/Err。 |
| Caller / actor | N10-F07 |
| Calls | N10-F01;N10-F02;N10-F03;N10-F04;N10-F05;N01-F03;N09-F04 |
| State / side effect | 原F01→F02→F03→F04→F05各一次，随后调用已绑定扩展各一次，各自计时/保原值与cause。 XrayOnline经同owner只读当前代/实际启用/身份来源与RPC，成功[]和缺段/未启用/失败分开，不依赖confirmation/配额成功，不执行采集、due、施限或恢复。Duration非数据freshness，online observed_at不推广为原五源统一时刻；无cache/retry/background/ready或现在在线保证，原readiness/旧累计/解绑行不受影响。 #2143实际online key仅在本代同源service map精确匹配时排除；其它未知key仍identity_unknown/unavailable，不按前缀或UUID泛化跳过。 |
| Result / debug | 失败不短路独立观察；F01/F02外层nil error不代表内部完整成功。在线有限安全原因/cause独立于原五段/health/confirmation/cycle。 |
| Minimal verification | 固定官方Core/SQLite/RunAgent/UDS证明未启用、成功空、外部换代与真实配额报告失败仍可独立读取；真实外部VM VLESS同源双流/跨入站与HY2、CLI→raw→HTTP→正常Dashboard、关流到0/失败恢复/同DB-key重开及PM独立新输入亲验材料见 docs/pm/PM09/workers/node-online-observation.md。 #2160已通过shared日周月边界/短月恢复/纳秒与fixed兼容、原A/B真实SQLite后段回滚/迟报/重复/重开、正常两页和官方Core。PM派前不同Ibis literal/新DB-key独立亲验A离线/B正常cadence、当次收据、四纯GET/26表差量归因、真读错恢复/六控件、同key新PID与原calendar载体；原失败和范围见[日历合同](../pm/PM10/workers/calendar-auto-cycle.md#pm-独立验收与产品收口)。旧完整恢复/WARP矩阵按未变版本复用。 |
| Worker task | N10-F06;docs/pm/PM10/workers/node-a-auto-cycle.md;docs/pm/PM09/workers/node-health-probe.md;docs/pm/PM09/workers/node-online-observation.md;docs/pm/PM12/workers/node-certificate-autonomy.md;docs/pm/PM10/workers/calendar-auto-cycle.md |
| Paths | internal/node/metrics/node_snapshot.go;internal/node/metrics/online_observation.go;internal/node/agent/online_observation_integration_test.go |

## N10-F07 — `(*NodeSnapshotService).GetNodeSnapshot(ctx context.Context) NodeSnapshot`

| Field | Current contract |
|---|---|
| Owner | PM09 / Telemetry, Events & Dashboard Read Models |
| Kind / points | service / 3 |
| Responsibility | 每次原样委托F06返回重新观察的结构化NodeSnapshot，IPC负责编码、CLI负责stdout。 |
| Input | 每次仅context；constructor只绑定caller提供五源及可缺ManagementHealth/RuntimeConfirmation/NodeACycle/XrayOnline，不采样、不拥有provider生命周期。 |
| Output | 同一NodeSnapshot五段与可缺四扩展各自Value/Duration/Err；XrayOnline成功含node_id/source/revision_id/core_type/core_version/observed_at/client_ids，失败/缺源独立，不转换其它DTO/原cause。 #2160原可缺NodeACycle段保四kind计划、UTC/null及历史执行事实；shared carrier变更不新增collector/scheduler。 原样返回可缺 SingBox 管理观察。 |
| Caller / actor | N02-F08;N01-F01 |
| Calls | N10-F06 |
| State / side effect | GetNodeSnapshot原context一次交F06，constructor只绑定，重复调用重新观察；原五源与全部可缺段原样返回。 XrayOnline经同owner只读当前代/实际启用/身份来源与RPC，成功[]和缺段/未启用/失败分开，不依赖confirmation/配额成功，不执行采集、due、施限或恢复。Duration非数据freshness，online observed_at不推广为原五源统一时刻；无cache/retry/background/ready或现在在线保证，原readiness/旧累计/解绑行不受影响。 |
| Result / debug | 失败不短路独立观察；F01/F02外层nil error不代表内部完整成功。在线有限安全原因/cause独立于原五段/health/confirmation/cycle。 |
| Minimal verification | 固定官方Core/SQLite/RunAgent/UDS证明未启用、成功空、外部换代与真实配额报告失败仍可独立读取；真实外部VM VLESS同源双流/跨入站与HY2、CLI→raw→HTTP→正常Dashboard、关流到0/失败恢复/同DB-key重开及PM独立新输入亲验材料见 docs/pm/PM09/workers/node-online-observation.md。 #2160已通过shared日周月边界/短月恢复/纳秒与fixed兼容、原A/B真实SQLite后段回滚/迟报/重复/重开、正常两页和官方Core。PM派前不同Ibis literal/新DB-key独立亲验A离线/B正常cadence、当次收据、四纯GET/26表差量归因、真读错恢复/六控件、同key新PID与原calendar载体；原失败和范围见[日历合同](../pm/PM10/workers/calendar-auto-cycle.md#pm-独立验收与产品收口)。旧完整恢复/WARP矩阵按未变版本复用。 |
| Worker task | N10-F07;docs/pm/PM10/workers/node-a-auto-cycle.md;docs/pm/PM09/workers/node-health-probe.md;docs/pm/PM09/workers/node-online-observation.md;docs/pm/PM10/workers/calendar-auto-cycle.md |
| Paths | internal/node/metrics/get_node_snapshot.go;internal/node/metrics/node_snapshot.go;internal/node/metrics/online_observation.go |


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
| Responsibility | 同owner一致捕获Node全部自治原件，并在释放维护窗口后写完整包。 |
| Input | 原Node DB/Meta、严格完整Bundle/source、实际Core/API/binding/文件依赖，已排空证书作业。 |
| Output | RuntimePackage及StateExportResult：private路径、created_at/cut_at/core_stopped_at与真实作业排空事实。 #2143 RuntimeManifest.Services可缺扩展；新包从完整policy+raw config推导source outbound与landing service两类关联，含link/service/version/role/owned ID及authentication_sha256。 DD CLI仅组合原prepare完整staging和WriteRuntimePackage，不改变原StateExportResult；CLI局部结果另保最终archive SHA和原ID。 |
| Caller / actor | N02-F20;N02-F21;N01-F03；DD专用xnode state dd-freeze复用原完整writer。 |
| Calls | N03-F21 |
| State / side effect | cert作业先在owner外取消/排空，owner仍可收最后提交；同owner最后配对非reset采集并停止Core，仅一致staging复制期占窗口。完整DB/未过滤Bundle、准确Core/Agent/CLI/配置/service与assets、PEM/key/ACME profile/client/account/domain原件和权限全保；压缩不持owner。普通backup随后沿当前限制受控重建，prepare冻结至外层CLI停止本Agent；handler不等待自己退出。 服务成员不作为普通Clients，完整配置/DB/assets仍原件；旧nil services包按原兼容行为。 DD CLI在capture(true)后只从owner外确认旧Agent退出并归档完整原staging，未取回校验最终包不得进入boot；失败保原目录/unknown或partial，不重放冻结或自动恢复源。原Agent/provider不改。 |
| Result / debug | 安全manifest和切点，不公开私有配置/token/key/account原文，不冒公信CA或无缝计量。 |
| Minimal verification | 真实cert作业排空/同owner复制及备份后受限运行保持；DD最终冻结完整包、真实停止/取回及同包恢复按唯一DD合同固定版本复用，CLI原ID纯读证据与现场分列。 |
| Paths | internal/node/events/runtime_state.go;internal/node/events/runtime_dependencies.go;internal/node/agent/runtime_state.go;internal/node/cert/recovery_state.go;cmd/xnode/state.go;cmd/xnode/state_test.go |
| Worker task | docs/pm/PM14/workers/node-recovery.md;docs/pm/PM14/workers/dd-reinstall.md |


## N12-F05 — `ImportRuntimeState(package)`

| Field | Current contract |
|---|---|
| Owner | PM09 / Telemetry, Events & Dashboard Read Models |
| Kind / points | service / 3 |
| Responsibility | 外层CLI消费已协调的原恢复ID/包/真实起点和全部当前资格，安装Node状态并等待新Agent真实受限重建结果。 |
| Input | 同次StatePreparation/StateImportPlan：Task restore_id、NodeID、包SHA256、真实S0/H/前段依据和全部包成员当前资格。 #2143新包Services须与完整policy/raw config派生成员完全一致，Controller还核当前link/version/credential/owned两端关联；没有Node直读Controller DB。 |
| Output | StateRestoreResult：安装/坐标/旧holder退出、新Agent PID/revision/boot、当前F05执行与缺失区间各自事实。 |
| Caller / actor | xnode state import外层CLI，经C27-F04原认证SSH触发；N02-F21只负责活动Agent的准备交回。 |
| Calls | N03-F22;N06-F01 |
| State / side effect | 当前可读事实保全，灾损取包点并披露未保存区间；真实计数/raw不被坐标伪改。将显式恢复依据和全部当前B先写候选，以当前A/周期评估并预过滤后才换库/启动。新RunAgent首轮由N01-F03沿原Restore/Install/F05建立新窗口，最终Complete来自实际新代收据；本函数不直接调用F05。原Task/包hash只读核对，不重放prepared已推进的请求。 |
| Result / debug | prepared/installing/starting/complete/partial/unknown只投影真实步骤；新窗口不补认旧Push，不恢复旧Previous/confirmation/online收据。 |
| Minimal verification | 同机真实退出重建/当前B0，灾损包点A周期/累计及真实新增正确衔接，失败/unknown保原件且只读同Task。 |
| Paths | internal/node/events/runtime_restore.go;cmd/xnode/state.go;internal/node/agent/runtime_state.go |
| Worker task | docs/pm/PM14/workers/node-recovery.md |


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
