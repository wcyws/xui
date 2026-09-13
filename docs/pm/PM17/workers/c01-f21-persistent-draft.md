# C01-F21 — Persistent typed Draft GetOrCreate

PM17；[Function #196](https://github.com/wcyws/xui/issues/196)；[tracking #1253](https://github.com/wcyws/xui/issues/1253)；[accepted Review #1249](https://github.com/wcyws/xui/issues/1249#issuecomment-5653618308)。唯一实现分支 `codex/pm17-c01-f21-196`，target main，产品基线 `07220bf8762555c1482e1851daab53aeaef623b6`。旧 #197 已保全关闭，唯一替代 [PR #1254](https://github.com/wcyws/xui/pull/1254)。

## 启动与权属

唯一启动链：实际 assigned cwd 的 docs/README.md → user/USER_REQUIREMENTS.md → user/USER_DIALOGUE.md 索引 → archive/README.md 索引 → 本 Worker task；Role 职责读 core/DELIVERY.md、GITHUB.md，current 为本 task 与 PM17 README。读 PRODUCT/ARCHITECTURE 完整相关保存合同。核验正式 Session、Luna/max/full-access/never、当前 Linux 用户自己的 HOME/CODEX_HOME/config/auth ownership、sudo、assigned cwd、fresh Git/GitHub；只记录 ownership，不输出秘密。只操作分配工作树，不修改共享 /work/xui、其他 Role 树或历任保全资源。

Worker 唯一允许产品路径：
- `internal/controller/drafts/types.go`、`internal/controller/drafts/document.go`（仅必要文件）；
- `internal/controller/store/drafts/repository.go`、`repository_test.go`；
- `migrations/controller/drafts/migrations.go`、`migrations_test.go`；
- 单次 PM00 特许 `internal/controller/app/migrations.go`、`migrations_test.go`，仅 drafts.Definitions 注册与直接断言；永久 owner PM00。

Worker 唯一允许文档为本文件。PM 自己维护 README、授权 catalog/Reference，不交 Worker。阶段性整理本 task 的实现/验证/链路，直接替换过时说明，保留有效接口与证据；跨 ownership 历史迁移、索引修订精确报 PM，不自行改文档。冲突链 Worker→PM17→Supervisor，不补造业务。只展开 #1249/#1235 已接受结论及 #196/#197、#200/#201 和下面旧 stack 保全关系；精读 PM05 workers/C11-F04.md 与 PM06 workers/c17-f01-compile-node.md 的已交付接口，不重验。Worker 不读取、管理或等待 Zcode。

## 冻结领域与序列化合同

只新增真正持久实体，不能存整个 NodeBuildInput、CompiledNode 或最终 Core JSON：

```go
type Draft struct {
    NodeID string `json:"node_id"`
    Version int64 `json:"draft_version"`
    Document Document `json:"document"`
    CreatedAt time.Time `json:"created_at"`
    UpdatedAt time.Time `json:"updated_at"`
}
type Document struct {
    SchemaVersion string `json:"schema_version"`
    Inbounds []InboundConfig `json:"inbounds"`
    Outbounds []OutboundConfig `json:"outbounds"`
    Core CoreMetadata `json:"core"`
    RawPatch RawPatch `json:"raw_patch"`
}
type CoreMetadata struct {
    CoreType string `json:"core_type"`
    TargetVersion string `json:"target_version"`
    APIAddress string `json:"api_address"`
}
type RawPatch struct {
    Present bool `json:"present"`
    Value json.RawMessage `json:"value"`
}
```

`DocumentSchemaVersion = "xui-draft/v1"` 是本领域 JSON schema，独立于后继投影的 `ir.SchemaVersionV1`。新建 Version=1，Document Inbounds/Outbounds 初始化空切片，Core 三字段均空（明确未配置），RawPatch.Present=false、Value=nil。初始 RawPatch.Value JSON 存 null、读回 RawMessage("null") 是正常 JSON 表达；GetOrCreate 创建返回必须与实际持久读回等价（可序列化后统一解码），不能首次 nil、再次 null 导致不一致。无随机身份、默认用户/监听/Core/version/API。非空 Core 各字段原值保留，不规范化或默认。

InboundConfig **显式声明** ir.InboundConfig 的配置字段，排除 ClientRefs（成员由 PM04 binding 冻结后投影）：ID/Tag string、Protocol ir.ProtocolKind、Listen string、Port int、ProfileRefs []ir.ProfileRef、DefaultOutboundID/TrafficPolicyRef string、ProtocolConfig json.RawMessage、UIOnlyFields map[string]string；JSON tags 对应现有 neutral snake_case。另含 Transport transport.Config、Security security.SecurityConfig、Sockopt advanced.SockoptConfig、FinalMask advanced.FinalMaskConfig、XMUX advanced.XMUXConfig（tags transport/security/sockopt/final_mask/xmux）。不嵌入带 Clients 或 ClientRefs 的 resolved 类型；VLESS decryption/flow、HY2 version 保持现有 ProtocolConfig payload，不添加用户数组。

OutboundConfig 可嵌入 `ir.OutboundConfig`（标准 JSON 展平）作为唯一 neutral 配置，附加 Sockopt、XMUX、Mux 和 Freedom/VLESS/Hysteria2/WireGuard/Socks/HTTP/Blackhole，全部复用 `advanced.*Config` / `outbound.*Config` 值类型，对应 snake_case tags，保持原 typed arms 内 stream/security/finalmask 字段。不复制 renderer/registry。Document 无 GlobalClient、NodeClientBinding、Clients、ClientRefs 或 Profiles 实体快照；只存 ProfileRefs 等配置引用。

序列化用标准 encoding/json typed 读写，无 legacy fallback/healing/协议编译校验。RawMessage 保存 raw patch JSON 值与 number 文本；present=false、present=true+null、present=true+object 在 reopen 后保持不同，不能重写 null 为 absent/空对象。raw patch 到 compiler 的后继投影才用 Decoder.UseNumber 解成 any，本片不实现 adapter。Sockopt.TCPFastOpen 的现有 any 合同实际接受 bool/float64/nil，Document typed decode 使用标准数字类型，不全局 UseNumber 使该字段变成不支持的 json.Number。结构无效返回零 Draft/error，不能重初始化或修改已有行；诊断不回显 document/凭据。

## Repository 与 migration

`storedrafts.NewRepository(db *sql.DB, tx TxRunner) *Repository`；`TxRunner.WithTx(context.Context, func(*sql.Tx) error) error` 复用 PM00。`(*Repository).GetOrCreate(ctx context.Context, nodeID string) (drafts.Draft, error)`。

有效输入用一次真实 WithTx：SELECT 命中解码 typed Document、version、原时间返回；仅 ErrNoRows 时 INSERT 新空态，CreatedAt=UpdatedAt 为一次 UTC 时间；无 Save/update/修订/applied、无 compiler/HTTP/SSH。NodeID 原样使用，不生成或改变 ID；空/空白 ID invalid，nil 依赖 unavailable；SQL/结构/时间/事务错误稳定 `drafts.repo_get_or_create_failed`、零结果且保留 cause，事件 `DRAFT_REPO_GET_OR_CREATE` 仅含 op/phase/node_id。不引入反射 nil 框架、fake callback 状态矩阵、重试或并发 upsert 兜底。

fresh 核对 2001–2007，新增 `2008/create_node_drafts`，表 `node_drafts(node_id TEXT PRIMARY KEY, draft_version INTEGER NOT NULL, document TEXT NOT NULL, created_at TEXT NOT NULL, updated_at TEXT NOT NULL)`；document 必须有效 JSON 对象（json_valid/json_type CHECK）；不改历史 migration。不在本片引入 Node 删除联动或其他领域 FK 行为。领域 Definitions 由真实 app.RunControllerMigrations 注册。只维护本片注册断言及由新增版本直接影响的现有 migration 预期。

## Reference 已实读与采用

PM 下载 exact source 到 `/tmp/xui-pm17-f21-preservation/reference`，Worker 可只读复核或自行下载同 commit：
- Xray-core `5ca6f4b7d4dc20a881d4330e498892697627ec0c`：infra/conf/xray.go:126 起、transport_internet.go:44 起；采用 protocol/stream/security/socket/finalmask 分层，拒绝 Core 缺省行为冒充中心 metadata。
- 3x-ui `2730e4d071ae7d05225d44930463fccfa89b630e`（证据 commit，不改 null pin）：internal/database/model/model.go:48–74,181–218,343–391，internal/web/service/xray.go:145–239,275–368，setting.go:446；采用持久 Settings/StreamSettings 与独立中心用户、逐入站装配；拒绝 display email 身份、配额副作用、默认端口、静默 healing 与 legacy string fallback。该读取不是跨 Draft/Client 原子快照证明。
- 旧 #197 采用单次 WithTx、参数化 SQL、命中不改时间和领域 Definitions 结构；拒绝 opaque Payload/默认 `{}`、3002 旧编号、生产未注册、大量防御状态。#201 的 caller CreatedAt 返回不可沿用，本片不实现 Save。

## 最小证明与后继边界

真实 app.OpenControllerDB/RunControllerMigrations → GetOrCreate 新建/幂等/close-reopen；证明原 Version/时间和空态一致，无业务默认值。明确 SQL seed 实际 document 列，再由真实 F21 读回非默认 inbound stream/security（包括 allowInsecure 原值）/advanced、outbound typed arm、引用和 Core metadata；absent/null/object patch、较大 JSON number 文本不丢。seed 只证明读取合同，不能称 Save/provider。结构错误不得覆盖既有行；只挑实际序列化失败证明，无全协议/故障/安全矩阵。

Go `/home/capi/.local/go1.27.1/bin/go`；仅直接 drafts/domain/store/migration 包测试与 app `-run '^TestRunControllerMigrations'`，gofmt/git diff --check。无需重跑 F04/F01/全仓。PM 在自己 assigned 树独立验收最终提交。

F22 已复用 Document 做真实保存，`Save(ctx context.Context, input drafts.Draft) (drafts.Draft,error)` 的合同、独立验收和唯一 #1259 见 [F22 task](c01-f22-save-draft.md)；C10-F06 后继用同一 *sql.Tx 读取 Draft 和 PM04 新 tx-bound binding/GlobalClient provider，事务结束后按实际 inbound/protocol 投影，再 BuildNodeIR→CompileNode。PM04 已有凭据/统计身份，C09-F08 不带凭据且不是跨 Draft 快照。F06 消费现有 final JSON/maps/warnings/Validation/Trace，不重调 F10。PM07 Push 固定同次产物；PM03→PM01 同源 API 写入仍待交付。本片不提供这些消费者，不伪称保存→预览→Push 已闭合。

## 旧 stack 保全

C01-F21 由正式 PM17 接管并按 Review #1249 重新冻结，沿用 Function #196，tracking #1253。旧 #197 的 opaque payload、3002 编号和缺失生产注册不符合当前 typed Document 合同；现有分支又是后续五级 stack 的固定 base，改写会污染未接管工作，因此保全后关闭 #197，在 fresh main 创建唯一替代实现。没有删除 main 业务。

保全：/tmp/xui-pm17-f21-preservation/{stack.json,pr-*.json,pr-*.patch,old-stack.bundle}；git bundle verify 通过，complete history；共享 Git refs/pm17-preserve/pr-N 同时保留。

|Issue/PR|Exact head（也是该级唯一提交）|Base|
|---|---|---|
|#196/#197|`2ca65b79bcacb919b9b2eb0c0d71e9193bc70bf9`|`main` @ `1cc65e013ecc4d1de98a4582ffd9a4c346c13cee`|
|#200/#201|`0c7115c0b2ce9f0dee3d14e4461324005e8df0bd`|`zcode/pm17-c01-f21-draft-repo-get-or-create` @ `2ca65b79bcacb919b9b2eb0c0d71e9193bc70bf9`|
|#208/#209|`fdbe186fed85b6200d4eb4528e5087af15d168b3`|`zcode/pm17-c01-f22-draft-repo-save` @ `0c7115c0b2ce9f0dee3d14e4461324005e8df0bd`|
|#210/#211|`cf9c871c6cfb46436c8e3829fb144452e7d200d1`|`zcode/pm17-c01-f23-draft-repo-create-revision` @ `fdbe186fed85b6200d4eb4528e5087af15d168b3`|
|#212/#213|`5cf9d059b299fcd02196bd309c4da9af0658b1a1`|`zcode/pm17-c01-f24-draft-repo-get-revision` @ `cf9c871c6cfb46436c8e3829fb144452e7d200d1`|
|#214/#215|`95d95cf0e869a637c1871728e0a696d32c483d46`|`zcode/pm17-c01-f25-draft-repo-list-revisions` @ `5cf9d059b299fcd02196bd309c4da9af0658b1a1`|

#201 已由 [F22 task](c01-f22-save-draft.md) 保全关闭并接管为唯一 #1259；#197/#201 旧分支继续暂停保留，#201 仍为 #209 base。#209/#211/#213/#215 未修改、未自动 rebase、未验收；解除保留条件仍是后继 owner 逐项重新冻结并接管独有提交。

## 当前执行

正式 Worker Session `01a09b05-41d4-7f92-9b34-9dee3bc0796f` 已在 assigned `/home/capi/.codex/worktrees/2456/xui` 启动，实际为 Luna/max、full-access、approval never；Linux 用户 `capi` 的 HOME/CODEX_HOME/config/auth ownership 与 `sudo -n` 已核验且未读取 secret。从冻结提交 `1c0f110c5b29bb865881e4c2dffc0a4157ddef53` detached 实现并提交最终 `3a0058a1ec3207d927a86a422b344ef73dc7ac6a`，工作树干净；未建分支、未 push、未建 PR。

本次实现链路已完成：

- `internal/controller/drafts` 定义 typed Draft/Document/Inbound/Outbound/Core/RawPatch；初始空态显式 schema、空 slices、空 Core 和可持久化的 JSON null，复用现有 typed arms，排除 Clients/ClientRefs 身份副本。
- `internal/controller/store/drafts` 以一次 caller-owned `WithTx` 查询；仅 `sql.ErrNoRows` 时插入 version 1 空态，命中只解码标准 `encoding/json` typed Document 与时间；RawPatch 保留 absent/null/object 及大数文本，错误统一稳定 code 并保留 cause。
- `migrations/controller/drafts` 新增 `2008/create_node_drafts`，只加有效 JSON object 检查；PM00 app composition 仅注册 `drafts.Definitions()` 并更新直接 migration 断言。
- 真实 app DB migration → GetOrCreate 的新建、幂等、close/reopen 已验证；typed SQL seed 与 absent/null/object patch seed 均在 close/reopen 后读取，覆盖 allowInsecure、Sockopt Mark/HappyEyeballs、FinalMask、TCPFastOpen bool/float64、typed outbound arm、references/Core/raw number，seed 仅证明读取合同。

已执行验证：`/home/capi/.local/go1.27.1/bin/go test ./internal/controller/app ./internal/controller/store/drafts ./migrations/controller/drafts`、gofmt、`git diff --check` 均通过。未实现 Save/Revision/Apply/preview/Push/HTTP/BuildController 或下一 Function；PM 负责独立验收、合并、归档与回收。

## PM 独立验收与生命周期

[PM 独立验收](https://github.com/wcyws/xui/pull/1254#issuecomment-5653764173) 接受 Worker final `3a0058a1ec3207d927a86a422b344ef73dc7ac6a`；PM assigned `/home/capi/.codex/worktrees/9181/xui` 集成产品 head `ed61a041a1c910cdf1e1cf2e5aa395e77147e5c7`，8个产品文件与Worker逐一相同。PM全文检查新增产品/直接测试及app diff，fresh运行 `go test -count=1 -v ./internal/controller/drafts ./internal/controller/store/drafts ./migrations/controller/drafts`、`go test -count=1 -v ./internal/controller/app -run '^TestRunControllerMigrations'`，均PASS；gofmt/diff-check通过。日志在保全目录 pm-direct-tests.log、pm-app-migration-tests.log。

Worker自然completed/error=null，PM已归档；无Active Worker，不继续下一Function。README/catalog/Reference在唯一PR同步，Function #196的关闭及branch/worktree回收终态登记 [tracking #1253](https://github.com/wcyws/xui/issues/1253)。仅交付F21，后继未闭合边界保持如上。
