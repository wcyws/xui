# C09-F07 — 当前绑定与已入账 lifetime 只读视图

[Function #1419](https://github.com/wcyws/xui/issues/1419) · [PM tracking #715](https://github.com/wcyws/xui/issues/715) · [固定 Reviewer 判断](https://github.com/wcyws/xui/issues/1403#issuecomment-5809491103)。Owner/集成者 PM10；完整 C09-F07，3 points。PM04 继续独占 C01-F19 绑定 provider。

## Worker route 与冻结接口

Worker 从本工作树的 `docs/README.md` 唯一入口完整读取 `USER_REQUIREMENTS`、`DELIVERY`，以本文件为自己的任务 route；按需读 `PRODUCT` 的身份、中心保存/应用、两层流量、清零与非目标，`ARCHITECTURE` 的总体/垂直包/依赖方向，以及 catalog 的 C09-F07/C01-F19/C23-F05/C23-F12/C24-F01/C02-F40 与直接边。提交/同步/通信读 `GITHUB` 和 `CODEX_ROLE_WORKFLOW` 对应动作；不读、管理或等待 Zcode。固定 Reviewer 判断须读，不重复 Reviewer。旧 #222/#223、旧 stack 与保全资源只作存在性边界，不恢复或改写。

在 `internal/controller/traffic` 提供可调用 `ListClientNodes(ctx context.Context, clientID string) ([]ClientNodeView, error)`。每项为完整 `clients.NodeClientBinding`（NodeID、ClientID、InboundIDs、Enabled、CreatedAt、UpdatedAt）与可空 `*ClientLedgerWatermark`，字段名 `Binding`、`BookedLifetime`。`BookedLifetime` 原样包含 NodeID、双方向 HighWatermark、Source、SourceUpdatedAt 和 ReceivedAt；它只表示中心已入账的该节点 Client lifetime，不表示节点 B 周期份额、远端实时读数或限制已执行。

两个窄 reader 分别注入真实 `storeclients.Repository.ListBindingsByClient(ctx, clientID)`（C01-F19）和 `storetraffic.ContributionRepository.GetClientLedger(ctx, clientID)`（C23-F05 已交 repository 子片），由 caller 给两者同一个已完成 Controller migrations 的 DB；本服务不开/迁移/关闭 DB。先调用 F19 判 Client 存在，成功后调用 F05，按 NodeID 只将当前绑定关联到水位；保留 F19 的 `node_id ASC` 顺序与 disabled，不按资格过滤。构造器的普通命名与内部匹配结构由 Worker 按现有 Go 风格选择，不能新增中间持久来源。

- 已有 Client 无当前绑定：非 nil 空 slice；即使 F05 含历史解绑水位也不把它放入当前绑定列表，F05 本身仍完整保留历史和全局 B Usage。
- 当前绑定无水位：`BookedLifetime=nil`；已入账零累计水位：非 nil、两个 HighWatermark 均为零。F05 的 `Usage=nil` 与真实零 Usage 仍各有含义，不能据此改写水位或给节点分配一份 B cycle。
- F19 缺 Client：返回 nil slice 与其 NotFound/`sql.ErrNoRows` cause，不把 F05 的空账本当存在性判断。任一实际 provider 失败均返回 nil slice、保留原 error cause，不给 partial。两次读取独立，不承诺跨读取同一时刻快照。
- 纯读，不 refresh/reset/ingest，不做 90 秒、policy、enabled 或额度资格过滤；不输出 synced/enforced/applied/eligible/online。`Binding.Enabled` 仅是中心关联开关，InboundIDs 不是已应用 Core tag。0 额度与缺 policy 的资格由真正的 F12 消费时裁决。

未来 C23-F12 消费 F07 当前绑定，另从 F05 取全局 B cycle、从既有 `GetClientPolicy` repository 取策略，后续才处理同步目标及节点执行回报；C24-F01 的 endpoint、C02-F40 的 HTTP/UI 也仍是计划消费。本 Function 交付不计完整 F05/F12、节点执行回报、HTTP/UI 或端到端限制完成。

## 路径、证据与通信

Worker 仅可修改 `internal/controller/traffic/client_nodes.go`、`internal/controller/traffic/client_nodes_test.go` 和本 task 文件；PM 独占 README、六 Function 节/行、五边、module map、PM04 README、PM_INDEX 与唯一 PR/Issue。禁止修改 PM04 产品、store/traffic、schema/migrations、app/HTTP/Node、共享 DTO、PRODUCT 或其他业务文件；不增加迁移、事务、缓存、第二真相源、资格、同步状态或业务删除。PM 会先提交/推送本合同与精确跨 owner 文档，Worker 从该提交分配项目 `.worktrees/` 中 detached 树；后续相关文档版本按 `GITHUB` 精确取得并向 PM 回执。

最小证明用真实 `RunControllerMigrations`/SQLite、F19 实体与绑定、现有 F11 `IngestClientContributions`/F05 读侧；同 Client 多节点含 disabled、无水位/已入账和历史解绑，核完整字段、顺序、Source/两类时间及 B cycle 与 lifetime 不同。另核存在无绑定的非 nil 空集、缺 Client、零水位无 Usage 与真实零 Usage；读取前后 DB 行和时间不变，provider 原 cause 与 nil/no partial。使用窄 reader 的错误例只为证明调用顺序和保因，主体使用真实 provider。只运行本服务定向测试、gofmt 与 `git diff --check`；不重跑 F19/F05/Core 或全仓 test/lint。Worker 提交 detached commit、精确路径、命令/PASS/SKIP、Reference 取舍及剩余边界；PM 在唯一产品分支上独立固定 head 验收、合并和回收。

实际 Reference 源码起点：`remnawave/panel@79a7542f` 的 `docs/learn-en/{users,nodes}.md` 和 `remnawave/backend@b22970cc` 的 `prisma/schema.prisma`、`users.repository.ts/getUserAccessibleNodes`、`users.service.ts/getUserAccessibleNodes`；`MHSanaei/3x-ui@2730e4d0` 的 `model.go/ClientRecord,ClientInbound`、`client_portable.go/ExportAll`、`client_link.go/ListForInbound`、`xray.go/GetXrayConfig`；`cedar2025/Xboard@4f48e61` 的 `TrafficFetchJob.php`、`ServerService.php/getAvailableUsers`、`UserService.php/getUserTrafficInfo`、`NodeSyncService.php`、`TrafficResetService.php`、`User.php`。按 `REFERENCES`/manifest 核实际 commit 并读取这些实现；采用身份/关联与持久入账分开、显式排序和无数据区别；不采用参考中的资格预筛、display email 身份、直接增量/倍率/Redis 队列、读时 reset 或发送即执行。

本次唯一正式 Worker 的消息箱标识为 `WORKER-PM10-1419`，直接上级 `PM10-1419`（thread `01a0d272-7ce0-7661-8acf-dfa12cc65366`），再上级 `SUPERVISOR`（thread `01a0d26e-79b6-7611-b714-5f1bcd71e30f`）；统一入口 `/work/xui/tools/role-mailbox/role-mailbox`、共享库 `/work/xui/.local/role-mailbox/state.sqlite3`。首次核验后向 PM `report status`，临时指令 `ack`，blocked/decision/delivered 按通信段报告；普通技术自主解，真实产品/授权冲突沿 Worker→PM→Supervisor。Worker 的实际 thread/cwd/HEAD/turn 与最终证据由 PM 在创建及验收时补记，不凭本文件宣称已启动。

## Worker 实际交付证据（2026-09-24）

- 启动回执：`capi`，自有 `HOME=/home/capi`、`CODEX_HOME=/home/capi/.codex`、`gh auth` 为 `wcyws`、`sudo -n` 可用；实际 Role `WORKER-PM10-1419` / thread `01a0d278-7e2b-70c0-97d7-e1d5c201ae0f` / 非空 turn `01a0d278-ec84-74c0-a698-ce1eda40dd12` 为 `gpt-6-sol/high`、`danger-full-access/never`。assigned cwd 即本树，detached/clean 基线 `7daf963c4967cfc2a94524c37cda6b12a01218a6`；fetch 后唯一产品分支同 head，所读冻结 task blob 双方均 `a7dc1365db3acc05d0976d18d3ad8dae84858a3e`。完整读取 README/USER_REQUIREMENTS/DELIVERY 与本 route，按指定范围核 PRODUCT、ARCHITECTURE、六 Function 合同/行、五边、PM04 F19 和 PM10 F05/F11 直接任务、固定 Reviewer 评论；未展开 STATUS/其他 PM/全 catalog/历史。首次现场核验已向 PM 消息箱 `report status`。
- 相关文档同步：PM 纯 README 提交 `b6854f3532ededd0c34eb036f031d1d14d8c01a6` 已 fetch/read/cherry-pick 为本 detached 树 `b79c5945dd1e9b1ee949938a4199e7deb1c8ab68`，README blob 同为 `4691b9b533ec09932194a7a282eca330132a77ec`；PM 纯 C24-F01 展示合同修正 `d866d651a23f43e8d55144b1cdf06cc9f4dbff12` 已 fetch/read/cherry-pick 为 `d8c08c8e33da23e3d3f96a28f216093e36c2325e`，catalog 两 blob 分别同为 `87279b391762b24ec406d1d98dc3929f6d354793`、`e7ca71b80bce5537b6e217519b7a1ace4b8f462d`。两条消息箱指令已 `ack handled`；已有两产品文件先保全到 detached 提交，再取得第二次文档。
- 实现：`NewClientNodeReader(bindings, ledger)` 注入 F19/F05 窄 reader，`ListClientNodes` 先读完整当前绑定并判 Client 存在，再读持久账本，按 NodeID 只关联当前绑定的 `ClientLedgerWatermark`；返回 F19 顺序、完整 Binding、disabled 与可空水位。F19/F05 错误原样返回，nil slice、无 partial；正常空为非 nil。caller 提供两个真实 repository 使用的同一个已迁移 DB；服务无 DB 生命周期、事务、写入、资格、90 秒过滤、同步或执行状态。代码提交 `b3a79d33`，针对历史解绑/零水位/NotFound 的测试补提交 `917ffb98369fc5bc195cd0d317ea781bd3dca32e`。
- 定向验证：`/usr/local/go/bin/gofmt -w internal/controller/traffic/client_nodes.go internal/controller/traffic/client_nodes_test.go`；`/usr/local/go/bin/go test -mod=readonly -count=1 -timeout=60s -v ./internal/controller/traffic -run '^TestClientNodeReader'`：`TestClientNodeReaderListClientNodes`、`TestClientNodeReaderProviderErrors` 均 PASS，0 SKIP，包 PASS。真实 `RunControllerMigrations` 至 2012/SQLite、同 DB F19 Upsert/读取、F11 repository 入账/F05 读取验证多节点 disabled/顺序/完整字段和时间、无水位/零水位、绑定后解绑的历史水位与全局 B cycle 仍在 F05、缺 Usage 与真零、存在无绑定与缺 Client；`total_changes()`、账本前后比较及 `query_only` 证只读；窄 reader 错误例证调用顺序、原 error 和 nil/no partial。`git diff --check` PASS。未跑 F19/F05/Core 终验、全仓 test/lint，未建第二分支或 PR。
- Reference 实核：`remnawave/panel@79a7542f5929734a67b8bfb5c381261aff0d9584` 的 `docs/learn-en/users.md`、`nodes.md` 与 `remnawave/backend@b22970cc88481a7e278b5767721672a18f8b2ada` 的 `prisma/schema.prisma`、`users.repository.ts/getUserAccessibleNodes`、`users.service.ts/getUserAccessibleNodes`；`MHSanaei/3x-ui@2730e4d071ae7d05225d44930463fccfa89b630e` 的 `model.go/ClientRecord,ClientInbound`、`client_portable.go/ExportAll`、`client_link.go/ListForInbound`、`xray.go/GetXrayConfig`；`cedar2025/Xboard@4f48e61a2cbc6db5338872b6bdb45ef954ec1256` 的 `TrafficFetchJob.php`、`ServerService.php/getAvailableUsers`、`UserService.php/getUserTrafficInfo`、`NodeSyncService.php`、`TrafficResetService.php`、`User.php`。采用稳定身份/关联与持久入账分开、显式排序和无数据区别；拒绝参考中的资格预筛、display email 身份、直接增量/倍率/Redis 队列、读时 reset 或发送即执行。无 Reference 代码复制或 checkout 修改。
- 边界：本片交付可调用只读服务，不计完整 F05/F12、节点持久执行回报、HTTP/UI 或端到端限制；0 额度/缺 policy 留实际 F12 消费裁决。PM 独立固定 head 验收、唯一 PR/Issue 与 Worker 归档回收。

## PM 固定产品验收（2026-09-24）

PM 在唯一 [PR #1423](https://github.com/wcyws/xui/pull/1423) 的产品 head `a3a302801359f5e016deb701cf1e7dfccf92029c` 审查实现与数据流；`client_nodes.go`、`client_nodes_test.go` 和本 task 的 blob 与 Worker 干净 detached 交付 `6e263538a64f9d2485b3651dea7b89941f27fe63` 完全相同。只 cherry-pick Worker 的 `b3a79d33`、`917ffb98`、`6e263538` 为 PM 分支 `e7f57442`、`7bbb3f6e`、`a3a30280`，未重复引入 Worker 树的两个 PM 文档副本。

PM 在该 exact head 独立执行 `/usr/local/go/bin/go test -mod=readonly -count=1 -timeout=60s -v ./internal/controller/traffic -run '^TestClientNodeReader'`：两例 PASS、0 SKIP、包 PASS（0.039s）；`gofmt -l` 两产品文件无输出，`git diff --check 53dfd975...HEAD` PASS。真实 SQLite/F19/F11/F05 主体证明完整 Binding、disabled/顺序、解绑历史只留 F05、B cycle 与 lifetime 分离、零水位/缺 Usage/真零及空/缺 Client、Source/时间、只读；错误例证明 F19 先行、原 cause 与 nil/no partial。固定审查见 [PR 验收评论](https://github.com/wcyws/xui/pull/1423#issuecomment-5810491776)；PM 已在消息箱 accept Worker delivered 回执。最终 merge、Worker 归档和资源回收记录留 [tracking #715](https://github.com/wcyws/xui/issues/715)。
