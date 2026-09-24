# C01-F23 — typed immutable revision repository

## 唯一任务与恢复入口

PM17；Function [#208](https://github.com/wcyws/xui/issues/208)，[tracking #1253](https://github.com/wcyws/xui/issues/1253)，协调 [#1325](https://github.com/wcyws/xui/issues/1325)。唯一实现分支 `codex/pm17-c01-f23-typed-revision`，基线 `8378ac5c31db786f466ed17ec2780a9871a945ee`。PM `01a0b8b5-56aa-75f1-8f2e-a9b7408701a3`，assigned 7474，实测 Astra/medium/full/never、自有 capi HOME/CODEX_HOME/gh wcyws。9月19日仅因额度中断，9月20日用户“继续”沿原任务恢复；未重复创建Role。

Worker 从实际 assigned cwd 的 docs/README.md 严格走唯一启动链：USER_REQUIREMENTS→USER_DIALOGUE索引→archive索引→本task，再读 DELIVERY/GITHUB 与本任务实际代码。只展开旧 #208/#209及 #1253 指定保全记录；其他历史不通读。Worker模型与reasoning按[DELIVERY当前矩阵](../../../core/DELIVERY.md#role-模型与-session-生命周期)，由PM核实际配置；完全访问/never、当前Linux用户自有HOME/CODEX_HOME/配置/认证，不能借其他用户环境。Worker只维护产品允许路径与本task current/证据，不维护README/catalog/tracking，不读管等Zcode。文档缺口和冲突沿 Worker→PM→Supervisor；普通细节先实读Reference择优，关键业务/范围疑问才上报。

## 冻结合同

新增 `drafts.NodeRevision{RevisionID string, Frozen FrozenCompilation, CreatedAt time.Time}`，JSON外层 `revision_id/frozen/created_at`。复用已有 `FrozenCompilation{Draft,Bindings,Clients,Compiled}`，不重复定义其字段。输入显式ID及一次真实 CompileFrozen 返回整体；不得拼接新Draft与旧Compiled、重读身份补全或重编译。caller负责同次来源；本repository不推断来源，不做完整compiler验证。

`(*storedrafts.Repository).CreateRevision(ctx context.Context, input drafts.NodeRevision) (drafts.NodeRevision,error)`：复用既有 NewRepository/TxRunner，对显式ID执行一次 append-only INSERT，保存源Draft完整Document/version/时间、Bindings/完整Clients、完整Compiled含Config/JSON/maps/Warnings/Validation/Trace。返回持久值的独立副本，后续输入/返回值变动不能改数据库。CreatedAt由repository单次 `time.Now().UTC()`生成，忽略caller时间，RFC3339Nano持久化；源Draft时间原样保存。

最小migration编号2009（fresh main最高2008），`node_revisions`：revision_id TEXT PRIMARY KEY、node_id TEXT NOT NULL（来自Frozen.Draft.NodeID）、frozen TEXT NOT NULL CHECK JSON object、created_at TEXT NOT NULL。无revision_number、复合唯一、外键或额外索引；不修改2008定义或引入schema框架。新增定义接入现有drafts.Definitions，app/migrations.go已动态append，无app修改。使用JSON序列化typed整体；Config动态数字须UseNumber保精度，Compiled.JSON字节/RawPatch存在性与数字文本不丢失。正常编码可规范化结构空白，不承诺Go运行时数字具体类型或原文空白一致。

重复revision_id无覆盖，返回CodeConflict；基础无效ID/nodeID、源version<=0或Draft/Compiled.NodeID不一致返回CodeInvalid；不引入其余理论性输入校验。nil context/依赖与取消处理延续repo风格。编码、SQL、事务错误使用稳定 `drafts.revision_repo_create_failed`，event `REVISION_REPO_CREATE`，保留errors.Is/As cause，诊断只含op/phase/opaque ID，不回显源配置或凭据。所有失败零NodeRevision、无partial；事务失败不能写revision或改变Draft/身份/applied。

不实现Get/ListRevision、ID生成、C10-F08、Push/Apply、策略/usage、HTTP/router/app、PM04或compiler。没有缓存、通用版本框架、兼容迁移或默认值；不删除业务/fallback/历史migration。无workaround/本项未完成债。

## 允许路径与责任

产品：`internal/controller/drafts/revision.go`（必要领域type文件）、`internal/controller/store/drafts/revision.go`与对应最小测试，必要时同目录repository.go；`migrations/controller/drafts/`本Function新migration/definitions及必要测试。其他路径须先给实际原因报PM。保持Frozen/preview原行为。

2026-09-20 Supervisor 一次性批准的最小跨 owner 额外路径：`internal/controller/app/migrations_test.go`。仅同步新增 migration 2009 导致的最新版本、应用数量、current_version、metadata 与表列表期望；保留既有 2008 行为检查，不改 app 实现、初始化流程或其他测试范围，不另开 PM00 任务。

Worker文档仅本task。PM维护 [README](../README.md) 当前索引、精确前置 [F06后继链接](c10-f06-frozen-compilation.md)、tracking；一次授权catalog只改C01-F23实际合同及C10-F08真实provider已交付/自身未实现说明，不改IDs/points/ownership/调用边。阶段性整理过时状态；仍有效合同/证据原位保留并由README索引，不为归档另造文件或越权。

## 历史继承与Reference

旧 [#209替代/保全记录](https://github.com/wcyws/xui/pull/209#issuecomment-5748405851) 已写入后关闭，未合并/删除。原head `fdbe186fed85b6200d4eb4528e5087af15d168b3`、base `0c7115c0b2ce9f0dee3d14e4461324005e8df0bd` 与原分支保留；六refs、完整bundle/patch包见 [原保全](https://github.com/wcyws/xui/issues/1253#issuecomment-5653647172)。新typed实现不从旧stack cherry-pick/rebase；后继各级原样保留，c002与锁不动，禁止广泛prune。原分支因旧#211 base依赖及独有证据暂停保留，后继owner明确接管前不删。

PM实读 remnawave/backend `b22970cc88481a7e278b5767721672a18f8b2ada` 的 `src/modules/config-profiles/entities/config-profile.entity.ts:1–17`、`repositories/config-profile.repository.ts:35–85,152–195`（本地 `/tmp/pm17-f23-evidence/reference/`）：采用显式实体ID、配置与创建时间、caller事务；不采用可变update、关联重读、Nest/Prisma框架。其可变profile不是immutable revision现成实现。XUI repo的Save/GetOrCreate及迁移风格是本次SQLite直接参考；旧F23只参考INSERT conflict/时间形状，不复用opaque/schema。Worker须实读适用源码、在本task记实际采用/拒绝理由；不新增Reference ID。

Worker 2026-09-20 实读上述两个本地 Reference 文件：采用显式 caller ID、完整配置与创建时间、caller-owned transaction 的最小形状；拒绝其 mutable `update`、关系重读和 Nest/Prisma 框架。结合 XUI 当前 typed Draft/FrozenCompilation、Repository/TxRunner 与动态 migration 组合，选择单次 JSON typed INSERT，不实现旧 opaque payload、revision number 或关联查询。

## 最小验证与交付

真实SQLite/app migration→现有Draft/PM04 repositories→CompileFrozen→CreateRevision，源随后改变并重开数据库，直接SQL读回证明保存完整同次源/身份/产物；同源version可用不同ID保存，不引入revision_number约束。重复ID不能覆盖，失败零值、事务回滚/cause和Draft/身份/已有节点状态记录不变；直接SQL可查证，不为未实现Get另开功能。编译/序列化数值按实际JSON语义验证，保留大数。

只跑本函数实际需要的repository/migration集：建议 `go test ./internal/controller/store/drafts ./migrations/controller/drafts -count=1`，确需app migration编译时 `go test ./internal/controller/app -run '^TestRunControllerMigrations' -count=1`。禁止全仓go test ./...、全量lint、覆盖率及无关矩阵。gofmt/diff-check。Worker提交并推送唯一分支，在唯一替代PR给exact head/路径/最小验证/限制，完成后自然结束待PM独立验收；PM负责review/merge/归档与分支回收，不自行接F08。

## 本轮授权证据

2026-09-20 Supervisor 已批准上述一次性跨 owner 最小同步；PM 已独立执行 `go test ./internal/controller/app -run '^TestRunControllerMigrations' -count=1`。该授权不改变 C01-F23 的产品边界，也不授权修改 app 生产代码、初始化流程或其他测试文件。

本轮真实链路测试只读取并比较当前 `node_drafts`、`clients`、`node_client_bindings`、`nodes` 与已有 `node_snapshots` 的持久行，以及成功/失败前后的 `node_revisions` 行。当前 schema 没有独立的 applied 字段或 applied 表；`node_snapshots.state='ready'` 也不被解释为已应用配置，因此本测试对 applied 的证据边界仅能如实表述为“无 applied provider 调用、无独立 applied 持久状态可比较”，不造表、不扩展 fixture。

## Worker current / verification evidence

2026-09-20 Worker交付提交 `9146737b4f44bb8ffd3f1d370dac79829e0e19e7`（后续仅本task证据更新），唯一分支 `codex/pm17-c01-f23-typed-revision`。变更路径为本task允许的 typed domain/repository/migration/test，以及已获一次性批准的 `internal/controller/app/migrations_test.go`；未改 app 生产代码、Frozen/preview、旧 migration、applied 状态或其他 owner 文档。

已通过并记录：`go test ./internal/controller/store/drafts ./migrations/controller/drafts -count=1`、`go test ./internal/controller/app -run '^TestRunControllerMigrations' -count=1`、gofmt 与 `git diff --check`。真实链路覆盖 app migration→Draft/PM04 repositories→CompileFrozen→CreateRevision、源表变更/reopen 原 Frozen 深比较、重复 ID/编码/事务失败的源表与 `node_snapshots`/`node_revisions` 不变；没有独立 applied 持久状态可验证。


## PM 独立验收与收口

唯一 [PR #1329](https://github.com/wcyws/xui/pull/1329)，[PM独立验收](https://github.com/wcyws/xui/pull/1329#issuecomment-5748478239) fixed `9146737b4f44bb8ffd3f1d370dac79829e0e19e7`；Worker final `9be1eb0e550e2526b4a908330eaf051fe44b7234`，仅task文档变化。PM在assigned7474以Go1.25.0运行上节两个定向命令（加-v），repository/migration18项与app migration8项顶层测试均PASS，gofmt/diff-check通过。日志 `/tmp/pm17-f23-evidence/pm-repository-migration-tests.log`、`pm-app-migration-tests.log`。

验收和Worker final产品树一致：domain drafts `cef604a79c76acd9494a9230bb057973726248ed`，store drafts `2355de43a163267d41caae30cd350b8486038908`，drafts migrations `1bc7f9f52f92304d79f15af3101ccb32ed7b91b5`，app `c18fca353d3f24bfe73fd961122952217019f6da`。最终PR/merge对照及回收结果记录在[tracking #1253](https://github.com/wcyws/xui/issues/1253)。真实SQLite事务写入后注入rollback证明cause/零值/无写；不是磁盘commit故障模拟。手工fixture只补充完整字段/大数与副本独立性，不替代真实CompileFrozen链。

Worker `01a0bdba-5b18-7dd2-8a3f-e3d05c5b73ac`，assigned297c、实际Luna/max/full/never、自有capi；native最新turn completed/error=null且最终返回已核，已归档，无Active Worker。PM接管唯一分支集成README/catalog与本task；Worker未改PM文档。此前新加callback/reflect防御已按PM意见在本轮实现中简化；未删除已有业务/兼容。两项自查无需要返修的新结论。无全仓测试/全量lint/覆盖率，无未完成债。

本task合同已被 [C10-F08/#1332](c10-f08-create-revision.md) 消费，原位保留；README→task→Issue/PR已连通，F06 task只加精确后继链接，不迁移仍有用证据。catalog仅C01-F23及C10-F08授权字段，534 IDs/points/ownership/调用边不变；跨owner app测试授权见[#208记录](https://github.com/wcyws/xui/issues/208#issuecomment-5748423194)。全局索引由Supervisor维护。

Zcode: none（本项schema/migration与下步必需provider禁止投递；#287新Reference ID未触发，#288/#289/#292 UI/export Reserve无关）。不把旧#209当ready；原stack/c002/六refs/证据包继续保全。C10-F08 ID生成/调用已由独立后继#1332交付；GetRevision、Push/Bundle/策略/Apply/Agent writer仍为后继。原F23 PM已完成，不恢复旧Role。
