# C10-F06 — Persisted Draft compile preview

PM17 / [Function #1263](https://github.com/wcyws/xui/issues/1263) / [tracking #1253](https://github.com/wcyws/xui/issues/1253)。唯一分支 `codex/pm17-c10-f06-1263`，唯一 [PR #1264](https://github.com/wcyws/xui/pull/1264)，target main。intake 基线 `08b73a365fc846e59e9c2898d0acc3a4c9c12326`；provider [#1262](https://github.com/wcyws/xui/issues/1262) / [#1266](https://github.com/wcyws/xui/pull/1266) 已合并 `be7189c665ef502b381a7c47d1903c1b475f00a2`，PM fresh 核验 task/方法及产品树 `d686215dd216f01086087edd3000c5d536dbb9da`，catalog 已释放。

## 唯一启动链与范围

实际 assigned cwd 的 docs/README.md → USER_REQUIREMENTS → USER_DIALOGUE 索引 → archive/README 索引 → 本 task（Worker route/current），再读 PM17 README、DELIVERY/GITHUB 和 PRODUCT/ARCHITECTURE 相关完整保存/编译合同。核验真实 Luna/max/danger-full-access/never、当前 Linux 用户自有 HOME/CODEX_HOME/config/auth ownership、sudo、cwd、fresh Git/GitHub，不输出密钥。只操作 assigned 树，不切换共享 /work/xui 或其他 Role 工作树。先返回启动证据，等 PM 核验后实现。

Worker 只允许新增 `internal/controller/drafts/preview.go`、`preview_test.go` 与 `internal/controller/store/drafts/get.go`、`get_test.go`；现有 repository.go 仅确有必要复用读取辅助，不改 F21 行为。只允许修改本文档；PM 维护 README/tracking/catalog。不改 types/document/schema/migration/app/router、PM04/05/06 产品、go.mod/sum；不删除业务/fallback/兼容。若必要变化超出允许路径，先给 PM 精确理由。

全文读 accepted [#1249](https://github.com/wcyws/xui/issues/1249#issuecomment-5653618308)；精读 [F21](c01-f21-persistent-draft.md)、[F22](c01-f22-save-draft.md)、[PM05 F04](../../PM05/workers/C11-F04.md)、[PM06 F01](../../PM06/workers/c17-f01-compile-node.md)、[PM04 provider task](../../PM04/workers/c01-f12-f18-tx-read.md)。交接 `core/SUPERVISOR_HANDOFF_2026-09-13_DRAFT_STORE.md` 的后继/保全段按相关性展开，其余历史不扫。旧 #209/#211/#213/#215 不是当前队列；/tmp/xui-pm17-f21-preservation、refs/pm17-preserve/pr-*、旧 #197/#201 暂停 base、原 c002 ref/完整归档及历任指定资源全部保全。

Worker 阶段性直接替换本文过时状态，保留有效接口、Reference 与证据；README/索引/历史或其他 current 的缺口给 PM 精确建议，不越权落盘。冲突链 Worker→PM17→Supervisor，普通技术自主解决，不猜产品。Worker 不读取、管理或等待 Zcode。不创建正式下级或替代 Worker，不开下一 Function。

## 冻结接口与数据链

在 domain drafts 包定义最小消费接口，不 import store/drafts 造成环；repository 自然满足接口，PM00 transactor 与 PM04 repository 原样传入：

```go
type TxRunner interface { WithTx(context.Context, func(*sql.Tx) error) error }
type DraftReader interface { GetTx(context.Context, *sql.Tx, string) (Draft, error) }
type ClientReader interface {
    GetTx(context.Context, *sql.Tx, string) (clients.GlobalClient, error)
    ListBindingsByNodeTx(context.Context, *sql.Tx, string) ([]clients.NodeClientBinding, error)
}
func NewPreviewService(tx TxRunner, drafts DraftReader, clients ClientReader) *PreviewService
func (s *PreviewService) CompilePreview(ctx context.Context, nodeID string) (compiler.CompiledNode, error)
// store/drafts, reuse existing NewRepository(db,tx)
func (r *Repository) GetTx(ctx context.Context, tx *sql.Tx, nodeID string) (drafts.Draft, error)
```

1. service 自己调用一次 WithTx；回调中以**同一 tx**依次 GetTx Draft、ListBindingsByNodeTx、按 binding 的 ClientID GetTx 完整 GlobalClient，冻结内存结果。任何 read 或 commit 失败，返回零 CompiledNode。不得在 WithTx 内 GetOrCreate/Get/List 或另开事务。无 DB ownership、重试、ambient tx 或通用 snapshot 框架。
2. 自有 GetTx 只使用传入 tx 和既有 selectDraftSQL/decodeDocument/parseDraftTime；不要求 r.db/r.tx，不 Begin/Commit/Rollback，不写表。无行 `not_found` 并保留 sql.ErrNoRows；输入/缺 tx 沿现有 invalid/unavailable，query/decode/time/context 失败 `drafts.repo_get_failed`、零 Draft、保留 cause，诊断只 op/phase/node_id，不回显 document。
3. WithTx 成功返回后才投影/BuildNodeIR/CompileNode。Document 的 neutral 字段逐项映射，显式设 neutral schema `ir.SchemaVersionV1`，typed carrier 按 stable ID 全量复制所有对应 typed 字段/协议 arms，不能通过 marshal/unmarshal 猜 DTO 对应或丢字段。
4. 成员来自实际 binding 的 Enabled 和明确 InboundIDs；启用关系按入站 ID 投影，空列表不表示全入站，disabled 不渲染。enabled 引用不存在入站返回引用错误，不静默丢弃。读取全部真实 binding/完整 clients 不等于全体 Client×Inbound。PM04 在本轮直接对齐确认未发现相反已接受语义，provider 保留 disabled/空列表原值，消费选择属于 PM17。无 quota/expiry/traffic 资格判断或身份生成。VLESS Identity 仅 `{"uuid":VLESSUUID}`，HY2 仅 `{"hy2_auth":HY2Auth}`，稳定 ClientID 原样；Name/Email 仅展示，独立 `[]compiler.ClientStatIdentity` 使用持久 XrayUserStatIdentity，按选中 client 去重。
5. ProfileRefs 和其他配置引用原样交真实 resolver。当前 Document 不存 Profiles、范围内没有 Profile provider；不捏造空 Profile、不吞引用错误，不让 opaque Config 成 typed 字段。本片可编译完整自含 typed 配置；外部 Profile 引用缺 provider 按真实 resolver 失败。不得新增架空 Profiles 注入/忽略引用来假称全量产品接线。
6. CoreType/TargetVersion/APIAddress 只从同次保存 Document.Core 交给 CompileNode，不补默认、不另加 override。旧 catalog 的 CompilePreview(nodeID,targetVersion) 只有未实现概念签名；#1249 第2/4节、F21 CoreMetadata 与 ARCHITECTURE 已冻结持久同源，故精确化为 `(ctx,nodeID)`，不产生优先级选择。当前 compiler 支持 xray/26.7.28（含 v 前缀），缺失/其他输入让真实 compiler 报错，不重写版本策略。
7. RawPatch.Present=false 不消费 Value；true 用 encoding/json Decoder.UseNumber 将 RawMessage 解为真实 any 后传给 compiler。null 必须到真实 F07 并失败，不能直接把 []byte/RawMessage 传给 patch 或变成空对象。保留大整数文本/真实 JSON 类型。
8. 恰好一次真实 BuildNodeIR→CompileNode；直接返回完整 CompiledNode：NodeID/CoreType/TargetVersion/APIAddress、Config/JSON、ClientIdentities/InboundBindings/OutboundIdentities、Warnings/Validation/Trace。所有错误零完整产物并保留已有 DomainError/cause；本地投影错误使用 `drafts.preview_invalid` 与准确 ID/path，不回显凭据。不重调 F10，不建缓存/不把 NeutralFingerprint 当完整 key，不为 PM10 重编译，不写版本/时间/applied/Revision/Push。

生产形状是可直接注入真实 repositories 的 service；最小集成测试证明真实 caller 链。HTTP/app 全局装配、C10 编辑 service、Push/Revision、Agent API writer 留后继，不能称 UI→Push 端到端已完成。无 workaround。

## Reference 实读与选择

PM 实际下载并阅读既有 `3x-ui` commit `2730e4d071ae7d05225d44930463fccfa89b630e` 的 `internal/web/service/xray.go:145–368` 与 `setting.go:446`（自身 ignored reference_projects/MHSanaei__3x-ui）。保存模板→DB inbound→ListForInbound→按实际协议 credentials 装配是采用结构；拒绝 display email 统计身份、AddTraffic/资格过滤副作用、默认端口、ensure/healing/版本桥接和额外协议。Reference 的逐次 DB 读取不是原子快照证据。Worker 实现前实际复核同 commit 文件，可自行 exact raw 下载至 assigned ignored reference_projects，不切共享 Reference checkout。

XUI 实读 `store/core/transactor.go`、Draft types/document/repository/save、PM04 types/get/list、xraymodel/node.go 与 compiler/compile_node.go；结合 #1249 使用已有 WithTx/typed arms/真实构建。没有新增 Reference ID 或 pin 变化。

## 最小验收

- 真实 app.OpenControllerDB/RunControllerMigrations；F21 GetOrCreate→F22 Save，真实 PM04 repository 准备 node/client/binding（节点使用实际 store/nodes 创建或明确测试 seed，不能伪造 provider）。用 NewPreviewService(真实 transactor,真实 draft repo,真实 client repo)→CompilePreview 完整编译。包含同一 Client 跨 VLESS/HY2、只选指定入站/disabled 不加入、独立统计身份与展示标签不同、非默认 typed/显式 Core/API、合法 patch 到 final JSON 和真实 Trace 指针；验证所有返回字段同源且读取后 Draft 版本/时间/Document 不变。
- 同次事务用真实单连接 DB 加轻量记录/委托 wrapper 验证所有 GetTx 共用 tx，wrapper 仍调用实际 repository；成功 commit 之后修改持久值，产物保持冻结旧值。至少一次回调成功但事务返回失败证明不产出完整编译结果，最小注入只用于失败语义，不当生产装配。
- 缺 Draft 纯读不创建；GetTx 能读传入 tx 未提交记录（使用真实 migrated DB）且外部事务由 caller 结束。RawPatch absent/合法 object/null，null 真实错误、零产物，raw number 不截断。一个真实 builder/compiler 错误与一个 repository/transaction cause 足以证明错误传播，不复制已交付全套矩阵。缺 Profile provider 真实引用错误也准确记录局限。
- `/home/capi/.local/go1.27.1/bin/go test -count=1 ./internal/controller/drafts ./internal/controller/store/drafts -run 'TestCompilePreview|TestGetTx'`，gofmt、git diff --check；不重跑 F21/F22/compiler 全套、全仓/安全/覆盖率工程。PM 自身 assigned 树独立执行，验收/final/merge 产品一致。

## 当前状态

PM `01a09b4d-4dcd-75a2-b1e7-d76e98313381` 已核验本 Worker 为 assigned `8b98/xui`、clean detached HEAD `d50a8616f677087f1419b63101cc1b15e931351b`，并授权在该树提交；不创建第二分支/PR、不 push。Linux 用户自有环境、sudo、GH 与 rollout `gpt-5.6-luna/max/danger-full-access/never` 已回证，未输出密钥。PM04 provider 已在 `origin/main` 合入并由 PM fresh 核验。

本次已按冻结边界实现，实际变更仅为：

- `internal/controller/store/drafts/get.go`：新增纯读 `Repository.GetTx`，只用传入 `*sql.Tx` 复用既有 SQL/typed document/time 解码；not-found 保留 `sql.ErrNoRows`，失败保留 cause，零 Draft，无建行/写入/版本变化。`repository.go` 未修改。
- `internal/controller/drafts/preview.go`：一次 `WithTx` 内实际读取 Draft、`ListBindingsByNodeTx`、每个 binding 的完整 `GetTx`；成功返回后按 `Enabled && InboundIDs` 投影实际成员，VLESS 使用 `uuid`、HY2 使用 `hy2_auth`，统计身份单独使用持久 `XrayUserStatIdentity`。仅选中成员建立 carrier/client refs；neutral typed 字段直接传递，Core/target/API 与 RawPatch 同源；`BuildNodeIR`→`CompileNode` 各一次，所有错误返回零 `CompiledNode`。
- 保留当前真实 resolver 的 Profile provider 缺口；不捏造 Profiles、不加默认/override/fallback/副作用。RawPatch 仅在 Present 时用一次 `Decoder.UseNumber` 解码，显式 null 继续进入真实 compiler F07 错误。
- 新链测试使用真实 app migration、F21 `GetOrCreate`→F22 `Save`、真实 PM04 repository 与 compiler：验证同一 `*sql.Tx`、commit 后返回前的持久值变化仍不影响冻结结果、真实读取后 rollback sentinel 零产物、VLESS/HY2/独立统计身份、非默认 typed 字段、完整映射/Validation、Config↔JSON、Trace pointer 回解析、absent/null patch、缺 Draft 纯读、Profile 缺口及 enabled 悬空入站 ID。

定向结果：

`/home/capi/.local/go1.27.1/bin/go test -count=1 -v ./internal/controller/drafts ./internal/controller/store/drafts -run '^(TestCompilePreview|TestGetTx)'` → Preview 7 项、GetTx 2 项全部 PASS；gofmt 与 `git diff --check` 通过。未运行全仓、compiler/F21/F22 全矩阵、安全或覆盖率工程，符合本 task 的最小验证授权。生产接线仍不包含 HTTP/app/Push/Revision/Agent，留后继明确边界；PM 已在自身树独立验收，并集成唯一 PR、同步 README/catalog。

### PM 固定验收与生命周期

Worker 固定提交 `d376c3d79f791790cd9816aa9de52f6438cc789a`；PM 集成/验收固定 head `560525a9c162e1d3bfd95ecfaa994584c946f760`，四个产品文件逐项相同。在 assigned 296b/xui 独立运行上述精确定向命令，Preview 7/7、GetTx 2/2 PASS；gofmt、diff-check PASS。验收记录：https://github.com/wcyws/xui/pull/1264#issuecomment-5654339952 。

固定产品树：`internal/controller/drafts` = `be1773f2d6b7dc61317b8b86792d22516d02a57f`；`internal/controller/store/drafts` = `3ef2a243d20ab9058d70958da5b9a0a2477331bc`。验收后只改文档；final/merge 同树证明及分支/临时树清理回执写入 #1253/#1264，避免本文自引用最终 commit。

唯一 Worker 已 native completed/error=null 后归档，archived list 已确认，无 Active Worker。本轮收口后停止；用户下轮手动启动，历史 stack 与保全资源不动。Zcode none：必需 provider/凭据/事务一致性不投递，无新 Reference ID 不触发 #287；#291/#1265由 Supervisor保全下轮待验收。
