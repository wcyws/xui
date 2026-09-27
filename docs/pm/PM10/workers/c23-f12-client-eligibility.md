# C23-F12 — 中心 Client B 资格只读判定子片

[Function #1482](https://github.com/wcyws/xui/issues/1482) · [PM10 tracking #715](https://github.com/wcyws/xui/issues/715) · [主线 #1403](https://github.com/wcyws/xui/issues/1403)。PM10-1482 是唯一产品集成、验收、合并 owner。本片不计完整 C23-F12 的 3 points；无获准未完成债。

## Worker route 与冻结边界

从 docs/README.md 唯一入口完整读 USER_REQUIREMENTS、DELIVERY，再以本 task 为 Worker route。只读 PRODUCT 的产品定义、中心保存与节点应用、两层流量与限制、清零、Node usage 和不可违反边界；CONFIG_FIELDS 的节点A与用户B计量；ARCHITECTURE 的总体框架与依赖方向；catalog 的 C23-F12/F05/F03/F09、API_COMMANDS 中用户资格和直接 provider。按动作读 GITHUB、CODEX_ROLE_WORKFLOW；Worker 不读、管理或等待 Zcode。旧 F09/F05/F11 Worker 与历史 Role 均已交付，不恢复。

在 internal/controller/traffic/client_eligibility.go 交付可直接调用的只读 domain 服务，冻结公开 Go 接口：

    type ClientEligibilityReason string
    const (
        ClientEligibilityReasonDisabled       ClientEligibilityReason = "disabled"
        ClientEligibilityReasonExpired        ClientEligibilityReason = "expired"
        ClientEligibilityReasonQuotaExhausted ClientEligibilityReason = "quota_exhausted"
    )
    type ClientEligibility struct {
        ClientID  string
        Eligible  bool
        Reason    ClientEligibilityReason
        ExpiresAt *time.Time
    }
    type ClientPolicyReader interface {
        GetClientPolicy(context.Context, string) (GlobalClientPolicy, error)
    }
    func NewClientEligibilityService(policy ClientPolicyReader, ledger ClientLedgerReader) *ClientEligibilityService
    func (s *ClientEligibilityService) GetClientEligibility(ctx context.Context, clientID string, now time.Time) (ClientEligibility, error)

ClientLedgerReader 已在 client_nodes.go 定义；直接传 storetraffic.NewRepository(db) 与 storetraffic.NewContributionRepository(db)，由 caller 持有同一个已迁移 Controller DB。服务按原样 clientID/context 先调用 GetClientPolicy，成功后调用 GetClientLedger，各恰一次；任一 reader 失败返回零 ClientEligibility 和原 error/cause，不使用 partial。缺 policy 沿现有 NotFound/sql.ErrNoRows，不构造默认 policy 或 false 假判定。两次读取不承诺跨调用原子快照；不加新 Tx、缓存或第二账本。

成功读取后只根据全局 policy.Enabled、ExpiresAt 与 ledger.Usage 的 CycleUplink/CycleDownlink 判定。Usage 为 nil（包括完全空账本或只有首次零水位）视为当前周期 0；有真实零 Usage 也为 0。用户 B 用量为当前周期两个方向的数学和；达到或超过 QuotaBytes 即耗尽，QuotaBytes=0 从零用量起也不可用。比较避免 int64 求和溢出；不读 Lifetime、水位、Binding.Enabled 或节点 A 来判全局资格。ExpiresAt=nil 不到期；now 早于 ExpiresAt 可用，now 等于或晚于 ExpiresAt 已到期，比较实际 time.Time 时刻并保留纳秒精度。单一原因优先级为 disabled、expired、quota_exhausted；可用时 Reason 为空。成功结果始终带原样 ClientID 和 policy 的可空 ExpiresAt，供后继使用；不生成策略标识或实际执行状态。

本服务无写入/重置、Draft、SSH、Node、共享 wire、HTTP/composition、迁移、Bundle 或完整 applied。F07 仍只给完整绑定候选；后继 F12 才决定目标裁剪、下发并消费节点持久执行回报，F09 后继才组完整策略。既有 GetClientPolicy/GetClientLedger repository 与 production migration 不改。

## Reference 与取舍

已实核 manifest 的 Xboard checkout commit 4f48e61a2cbc6db5338872b6bdb45ef954ec1256，并阅读 app/Models/User.php 的 isActive/isAvailable/getRemainingTraffic、app/Services/ServerService.php 的 getAvailableUsers、app/Services/NodeSyncService.php 的单人/全量用户同步调用。User.php 用未封禁、plan 存在、到期严格大于当前秒、剩余额度大于 0 判可用，空已用量按 0；ServerService.php 的全量查询却以到期大于等于当前秒筛选，等于边界与单人判定不同。XUI 采用严格到期界线、0 额度不可用、空 usage 为 0，拒绝全量查询的等于边界。XUI 没有 Xboard 的 plan/group/banned 商业模型；不复制其套餐、HTTP、WS、Redis、用户增删或节点筛选流程。当前 Reference 已足以回答本片普通资格细节，无额外 3x-ui/Remnawave 调查需求。

## 路径、证明与交付

唯一产品分支 codex/pm10-c23-f12-client-eligibility，基线为 #1481 merge fb8f172e4a5fefef244e33a487708d05ce199cee 后已集成 #1484/STATUS 的 328766a4cce882f4c8f575219e98654884fb155b。PM 发布本 task/README 冻结提交后，在项目 .worktrees 分配 detached Worker 树并以该提交启动。Worker 仅可改 internal/controller/traffic/client_eligibility.go、同名前缀定向测试、本文档；PM 独占 docs/pm/PM10/README.md 和 docs/catalog/FUNCTION_CONTRACTS.md、active_function_ownership.csv 的 C23-F12 六字段。Worker 不改其他产品、迁移、旧 repo、catalog 或其他 Role 文档，不建第二产品 PR；无业务删除。

最小证明用真实生产 RunControllerMigrations 的 SQLite，同库 PutClientPolicy 保存显式全局 B policy、两节点 IngestClientContributions 入账，再通过现有 GetClientPolicy/GetClientLedger reader 调本服务。区分 lifetime/各节点水位与当前 cycle，可用测试 setup 仅改变现有 cycle 列模拟未来 B reset；证明启用、未到期/等于到期/已到期、0/未满/刚好耗尽/超额与空 Usage，单个全局资格不按节点复制。缺 policy 保 NotFound/sql.ErrNoRows；账本读错保真实 cause、零结果；原样 ClientID 与可空 ExpiresAt；只读前后 policy、usage/watermark 和连接级 total_changes 不变。只做能区分错误实现的定向测试，PM 在固定产品 head 独立复跑并审查调用链/diff/gofmt；不重跑旧产品全链。

Worker 消息箱标识 WORKER-PM10-1482，直接上级 PM10-1482 / thread 01a0d3dd-5d3b-7df0-ad6b-9f3d14fbfcef，再上级 SUPERVISOR / thread 01a0d3d8-eed2-7263-ba1e-29867a76d6cd。统一入口 /work/xui/tools/role-mailbox/role-mailbox，唯一共享消息箱 /work/xui/.local/role-mailbox/state.sqlite3；通信及回执依 CODEX_ROLE_WORKFLOW 的“通信等待与续跑”。首次核验后 report status，临时指令 ack，阻塞/待裁决/交付按阶段 report。普通技术自主解决，真实关键产品或跨 owner 冲突沿 Worker→PM→Supervisor。相关文档新版本发布后先 fetch/read/集成并回执实际版本；Worker 在本 task 保存精确代码路径、commit、验证与 Reference、剩余边界，向 PM delivered 并自然 final。PM 独立验收与收口。

## Worker 实施与验证回执（2026-09-27）

- assigned detached 树起于 `09db06b794ba7a06b6f19574b830a8974b308f59`。PM10 发布的 README-only `c0b5a3a265e997c3bb0e8ccc05bbd7960112aef2` 已在保全两个未提交本片文件后 fetch/read，并 fast-forward 实际集成到本树；`docs/pm/PM10/README.md` blob 为 `2776c56f103423e84e2543b32fddd688cb3edce7`，未编辑该 PM-owned 路径，消息箱指令 `pm10-readme-worker-launch-c0b5a3a2` 已回执 handled。
- 产品实现提交 `96c05e29466c1186e03334a1a20c9647aee7ae09`，仅新增 `internal/controller/traffic/client_eligibility.go` 与 `internal/controller/traffic/client_eligibility_test.go`。公开签名按冻结合同；先读 policy 再读 ledger，失败原 error 与零结果，不产生写入或节点执行状态。成功只比较 Enabled、ExpiresAt 和当前周期双方向用量；以 `up >= quota || down >= quota-up` 避免求和溢出。
- 在同一真实 Controller SQLite 库经 `OpenControllerDB`、production `RunControllerMigrations`（到 2012）构造显式 policy 与两个节点的 `IngestClientContributions`，再用现有 `GetClientPolicy`/`GetClientLedger` reader 调本服务。主样本 lifetime 为 100/50、两个节点水位保留，测试 setup 仅把 B cycle 改为 4/5；额度 10 可用、9 刚好耗尽、8 超额。另核 disabled 优先、到期前 1ns/等于/晚于 1ns、可空到期、0 额度、空账本、仅零水位与真实零 Usage、原样带空格 ClientID、超出 int64 可表示求和的用量。缺 policy 保 `ErrNotFound`/`sql.ErrNoRows` 且不读 ledger；真实错误时间戳导致 ledger reader 保 `time.ParseError`、服务返回零结果。各成功读取前后 policy、usage、水位与同连接 `total_changes()` 均相同；失败读取的 `total_changes()` 亦不变。
- 定向命令：`GOCACHE=/work/xui/.local/pm10-c23-f12-1482/worker-gocache TMPDIR=/work/xui/.local/pm10-c23-f12-1482/worker-tmp /usr/local/go/bin/go test -mod=readonly -count=1 -timeout=60s -v ./internal/controller/traffic -run '^TestClientEligibilityService'`。结果 3 个顶层测试与 11 个子例 PASS、0 SKIP；`/usr/local/go/bin/gofmt` 已应用，`git diff --check` PASS。
- 实读 Xboard checkout `4f48e61a2cbc6db5338872b6bdb45ef954ec1256` 的 `app/Models/User.php`、`app/Services/ServerService.php`、`app/Services/NodeSyncService.php`。采用 User.php 单人判定的严格到期界线、0 剩余额度不可用和空用量按 0；拒绝 ServerService 全量筛选在等于到期时仍可用的边界。XUI 无 plan/group/banned 商业模型，本片不复制其节点同步、HTTP/WS/Redis 流程。
- 剩余边界：F07 当前绑定候选、F12 目标裁剪/SSH 下发/节点持久执行回报、完整 F09 策略、Bundle/Apply、F11 自动触发与 reset 执行均留给各后继；本片只交全局 B 资格读服务，不计完整 C23-F12/3 points。

## PM10 固定产品验收（2026-09-27）

PM 将 Worker 两提交从 c0b5a3a265e997c3bb0e8ccc05bbd7960112aef2 快进集成，固定产品 head 261436f0b6e822efc055666932b8946dee039a63；相对基线只新增两个同名前缀 Go 文件并更新本文九行。PM 独立审查接口、读取顺序、错误零结果、无溢出额度比较及不读取 lifetime/水位/绑定的主链，未发现越界或业务删除。

PM 在 assigned 产品树独立运行同一 `go test -mod=readonly -count=1 -timeout=60s -v ./internal/controller/traffic -run '^TestClientEligibilityService'`，使用独立 `/work/xui/.local/pm10-c23-f12-1482/pm-gocache` 和 `pm-tmp`：生产迁移到 2012、显式 policy、两个 Node 入账、真实双读侧与资格服务，3 顶层和 11 子例 PASS、0 SKIP、包 0.140s。测试中的 future B cycle 4/5 与 lifetime 100/50、水位并存；启用、纳秒到期等号、0/未满/刚满/超额、三种无/零 usage、缺 policy 与真实 ledger ParseError、错误零结果均通过。成功前后 policy、ledger、同连接 total_changes 相等，失败读取 total_changes 不变；gofmt -l 为空且 git diff --check 通过。Worker 原 turn 01a0e119-1411-7502-9328-1bf2c5653ea2 自然 completed/error=null，消息箱 delivery 105 已由 PM accepted。完整产品合并与资源终态见 [PR #1485](https://github.com/wcyws/xui/pull/1485) 和 [tracking #715](https://github.com/wcyws/xui/issues/715)。
