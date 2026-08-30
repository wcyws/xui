# PM02 — Node Inventory, Credentials & Repositories

- 建议波次：Wave 2
- 范围规模：41 个 Function ID / 113 Function Points
- PM 工作区是持久记录，具体 Agent 会话可以在里程碑间结束并重新创建，不要求长期占用同一上下文。
- Worker 默认处理一个函数；确实不可分割时可处理一个最小内聚任务，并在任务说明中写清包含的 Function IDs。

## 任务目标

管理 Node、SSH 凭据、连接测试、节点探针入口及对应 Repository/REST adapters。

## 边界

**负责：**
- `internal/controller/nodes`
- `internal/controller/credentials`
- `internal/controller/httpapi/nodes`
- `internal/controller/httpapi/credentials`
- `internal/controller/store/nodes`
- `internal/controller/store/credentials`
- `migrations/controller/nodes`
- `migrations/controller/credentials`

**不负责：**
- SSH transport 细节
- Bootstrap 阶段实现
- Node 主动回连

## 输入与交付

**主要输入：**
- PM00 platform/store core
- PM03 SSH transport interface for connection-test functions

**主要交付：**
- 管理 Node、SSH 凭据、连接测试、节点探针入口及对应 Repository/REST adapters。
- 自有路径中的接口、实现、迁移和必要验证说明。
- 给下游的短交接：可调用接口、DTO/command、已知限制和示例。

## 开发分段

1. **Node Repository** — C01-F06, C01-F07, C01-F08, C01-F09, C01-F10
2. **Credential Repository 与加密材料** — C01-F57, C01-F58, C01-F59, C01-F60, C01-F61
3. **Node/Credential 领域服务** — C03-F01, C03-F02, C03-F03, C03-F04, C03-F05, C03-F06, C03-F07, C03-F08, C03-F09, C03-F10, C04-F01, C04-F02, C04-F03, C04-F04, C04-F05, C04-F06, C04-F07, C04-F08, C04-F09
4. **REST adapters** — C02-F08, C02-F09, C02-F10, C02-F11, C02-F12, C02-F13, C02-F14, C02-F71, C02-F72, C02-F73, C02-F74, C02-F75

这些分段是推荐顺序。代码现状允许时可以交错，但同一时间保持一个清晰的 Active Worker。

## Function 索引

| 模块 | 数量 | Function IDs |
|---|---:|---|
| C01 | 10 | C01-F06, C01-F07, C01-F08, C01-F09, C01-F10, C01-F57, C01-F58, C01-F59, C01-F60, C01-F61 |
| C02 | 12 | C02-F08, C02-F09, C02-F10, C02-F11, C02-F12, C02-F13, C02-F14, C02-F71, C02-F72, C02-F73, C02-F74, C02-F75 |
| C03 | 10 | C03-F01, C03-F02, C03-F03, C03-F04, C03-F05, C03-F06, C03-F07, C03-F08, C03-F09, C03-F10 |
| C04 | 9 | C04-F01, C04-F02, C04-F03, C04-F04, C04-F05, C04-F06, C04-F07, C04-F08, C04-F09 |

详细签名、输入输出、调用关系和错误语义按需查询 `docs/catalog/active_function_ownership.csv` 与 `docs/source/planning_v2.0/03_FUNCTION_CONTRACT_CATALOG.md`。

## 协作关系

**实现依赖：**
- PM00 platform/store core
- PM03 SSH transport interface for connection-test functions

**主要调用方：** PM09(2), PM15(1), PM03(1)

**主要被调用方：** PM00(25), PM03(4), PM09(3), PM17(1)

跨 PM 接口优先用小型 type/interface/DTO/command 说明解决；Reviewer 只在边界冲突或全局重新划分时介入，不作为日常审批人。

## PM02/PM03 起步配合

- PM02 先给出不暴露明文的 `CredentialRef` / `AuthMaterial` 结构。
- PM03 给出 `Dial/Run/Ping` 的小型 transport interface。
- PM02 的连接测试调用该 interface；Node/Credential CRUD 不等待完整 Bootstrap。

## Reference 提示

| 功能问题 | 项目 | 参考内容 |
|---|---|---|
| Node/Host 对象关系 | `remnawave/panel` | 观察中心节点清单和状态字段；拒绝 Node 主动回连 |

只有文档不足且问题具体时才拉取源码到 `reference_projects/<owner>__<repository>/`。记录实际 commit 和查看文件即可，不需要额外审批脚本。

## 建议起步

1. `C04-F06` + `C04-F07` — `SecretCodec.Encode/Decode`；这是可作为一个最小内聚任务的成对函数。
2. `C04-F05` — `MaskCredential(entity)`
3. `C01-F57` — `CredentialRepo.Create(ctx, credential)`

PM 开始时先核对真实代码和已有接口，再在 `workers/` 下写一个简短任务说明。任务完成后更新本文件的状态区。

## 完成定义

- 本范围的用户可见能力和核心内部能力已连通。
- 下游需要的接口和示例已经交接。
- 关键路径有足以证明行为的编译、单元或最小集成验证。
- 未把相邻 PM 的业务逻辑吸收到本范围。
- 使用过 Reference 时，已记录 commit、查看文件、采用和拒绝内容。

## 当前状态

- SecretCodec portable-key handoff（2026-08-20）：用户要求同一加密密钥可通过持久化文件和/或环境变量
  跨容器 rebuild 迁移，缺失或无效不得静默生成/替换。PM00拥有 runnable config/startup 输入合同；PM02
  只核对该合同与现有 `SecretCodec` constructor/既有密文兼容，不自行发明 file/env 名称、优先级、编码、
  长度或校验，也不把 key loading 扩张进 repository/service。

- C01-F08 post-merge closeout（2026-08-20，当前）：唯一 [PR #618](https://github.com/wcyws/xui/pull/618)
  accepted head `9b7eec5ff4cd7f710023115eeea72e7d964f8a85` 已由 owning/integrating PM02 以 merge commit
  `0e16ef7bf2e35353b36c3df55fdb554b3d5ca8a0` 合入 `main`，Function Issue
  [#617](https://github.com/wcyws/xui/issues/617) 已 CLOSED；tracking [#38](https://github.com/wcyws/xui/issues/38)
  因 PM02 remaining scope 保持 OPEN。terminal PM review 为 Standards `0` / Spec `0`；pre-merge focused
  `TestRepositoryUpdate` PASS（`0.036s`），merged-main同一命令 PASS（`0.050s`），且
  `main == origin/main == 0e16ef7bf2e35353b36c3df55fdb554b3d5ca8a0`（closeout docs commit前）。正式
  Worker task `01a01d81-c973-7110-a28d-eeaeb9561da0` 已完成并归档；远端/本地产品 branch均已删除，新
  Worker worktree `/root/.codex/worktrees/e600/xui` 已回收。旧 startup-RED worktree
  `/root/.codex/worktrees/ccd4/xui` 仍含三份 Supervisor-owned dirty handoff，故按规则原样保全并报告，未删除。
  已合入能力只关闭现有 internal `NodeRepo.Update(ctx,node)` repository leaf：一次 transaction、stored
  CreatedAt、repository UTC UpdatedAt、stable not-found/cause、rollback/FK failure与close/reopen persistence；
  schema/migration/entity/shared contract、C03-F02 patch/change detection/invalidation、C05-F03、HTTP/router/
  process、用户可达完成与相邻 Function均未实现，本 closeout不启动下一 Function。

- C01-F08 `NodeRepo.Update(ctx,node)` startup RED / BLOCKED（2026-08-20）：Function Issue
  [#617](https://github.com/wcyws/xui/issues/617) 与 tracking [#38](https://github.com/wcyws/xui/issues/38)
  均保持 OPEN。PM preflight 在 fresh
  `HEAD/main/origin/main == a91f0e67ebe4f6ca15db67bcb779b4abf309345b` 上确认 repository 合同充分并在
  本 PM worktree 冻结 README 与
  [`workers/c01-f08-node-repo-update-617.md`](workers/c01-f08-node-repo-update-617.md)，但唯一正式 Worker
  task `01a01d60-5be9-7612-bd23-08b89b75eea5` 的 worktree
  `/root/.codex/worktrees/ccd4/xui` 未 materialize 这两份 PM-owned freeze 文件，只继承三份
  Supervisor-owned global handoff；首次 `gh auth status` 同时超时。因此 startup acceptance 为 RED，Worker
  保持 detached `HEAD=a91f0e67`，未创建 branch、未测试、未修改产品代码、未 stage/commit/push、未创建 PR。
  PM 曾发出同 Worker recovery 指令，但在 Supervisor lifecycle correction 到达后立即撤销；Worker确认只做
  只读查看，未补写任何文件。当前停止整条 Worker 链，不重启、不替换、不新建 Worker，保全其 worktree 与
  三份 global handoff。恢复条件是未来由 Supervisor 显式重新调度，并先保证新 Worker worktree 在启动验收时
  已实际 materialize PM02 README freeze 与唯一 Worker note、GitHub auth 可验证；此前 C01-F08 无产品实现，
  C03-F02/C05-F03/HTTP/router/process/schema/policy 与相邻 Function 均未启动。

- C01-F09 `NodeRepo.Delete(ctx,nodeID)` post-merge closeout：唯一产品 PR [#413](https://github.com/wcyws/xui/pull/413) accepted head `1dd96c647577eb6e228d83bdc50b7f282fc3afd5` 已由 Supervisor 以 merge commit `b57c1b21c8af5377bf033f58552f66a8dbbee90d` 合入 `main`，Function Issue [#407](https://github.com/wcyws/xui/issues/407) 已 CLOSED，tracking [#38](https://github.com/wcyws/xui/issues/38) 因 PM02 remaining scope 保持 OPEN。Supervisor terminal Standards/Spec 为 `0/0`，exact-head focused `TestRepositoryDelete` PASS（`0.033s`）；merged-main 同一 focused test PASS（`0.041s`），且 `main == origin/main == b57c1b21c8af5377bf033f58552f66a8dbbee90d`、主 worktree clean。已合入能力只关闭 future `C03-F03 -> C01-F09` repository leaf：exact node ID、一次 TxRunner、一次参数化 DELETE、not-found/cause、事务失败 rollback/cause、安全 `NODE_REPO_DELETE` diagnostics 与 target-only close/reopen persistence；C03-F03 的 Draft/Revision association、用户选择和 `DeleteReport`，以及 HTTP/router/process 仍未完成。Worker Session `019ffbcd-7e0f-70b1-a9fc-7c31fb5177a4` 已正常完成并归档，terminal `notLoaded`，当前无 Active Worker；其 clean worktree `/home/wcyws/.codex/worktrees/ace2/xui` 与本地已合并产品分支已由 PM02 非强制安全回收，远端产品分支由 GitHub 删除。详细证据见 [`workers/c01-f09-node-repo-delete-407.md`](workers/c01-f09-node-repo-delete-407.md)；本 closeout 不启动下一 Function。

- C02-F09 `HandleCreateNode(w,r)` post-merge closeout：accepted product head
  `b94ef966618b9783c168e54566ee0e39851cdf06` 已由 PR
  [#315](https://github.com/wcyws/xui/pull/315) 以 merge commit
  `e88d1aec3a999f09367e802212c1decad0fcf8bc` 合入；Function Issue
  [#314](https://github.com/wcyws/xui/issues/314) 已 CLOSED，tracking
  [#38](https://github.com/wcyws/xui/issues/38) 因 PM02 尚有 remaining scope 保持 OPEN。
  Supervisor 在 exact merged `main==origin/main` 上运行
  `go test -count=1 ./internal/controller/httpapi/nodes ./internal/controller/nodes
  ./internal/controller/store/nodes ./internal/controller/app` 并 PASS；main worktree clean，
  远端产品分支已由 GitHub 删除。Recovery terminal review 的唯一 Standards docs-evidence
  finding 已由 same-PR docs-only commit `b94ef966618b9783c168e54566ee0e39851cdf06`
  关闭，terminal Standards/Spec 为 `0/0`；Recovery Worker Session
  `019ffb1d-fad8-7312-835a-fefa3a220740` 已完成并归档，旧 usage-limit Worker 未恢复或验收。
  已合入 adapter 只接收 `alias/host/port/credential`，不读取 path/query，传递 exact request
  context，decode 成功后 exact-once 调用 C03-F01，并通过既有 C02 common serializer 返回
  exact `Node`；未注册 router/process，未扩张其他 Node CRUD、SSH/deploy/probe/snapshot、
  shared common/service/store/migration/catalog；该 lifecycle 未处理 Zcode。下游若要形成用户可达 REST 能力，
  必须由未来独立 router/process composition slice 显式注册该 handler；本 closeout 不提前实现。
  详细验收与生命周期见
  [`workers/c02-f09-handle-create-node-314.md`](workers/c02-f09-handle-create-node-314.md)。

- C03-F01 `CreateNode(input)` 已完成 Supervisor final Spec P1 remediation、PM fixed-head
  acceptance 与 merged-main closeout。Issue [#311](https://github.com/wcyws/xui/issues/311)
  已 CLOSED，
  tracking [#38](https://github.com/wcyws/xui/issues/38) 与唯一 PR
  [#312](https://github.com/wcyws/xui/pull/312) 分别保持 OPEN tracking / MERGED；产品 PR
  exact head `e7f103687256e8c8367dcb35d43f1d45ad47be8d` 已由 Supervisor 以 merge commit
  `35a39cb8a570004090377651dceddf6af734aacc` 合入 `main`。Supervisor 在
  `64ba638ac5abfd4e8398989d5484009febb4da2d` 判定 Spec `0`、Standards `1` P2：
  reflection typed-nil、nil receiver/private generator defenses、generated-ID fallback 与
  dependency-error string scanning/wrapping 属于无需求过度防御。唯一 remediation Worker
  Session `019ffa87-32c7-7433-bdd5-1e017265fb17`（`gpt-5.6-luna` / `max`）在独立
  worktree `/root/.codex/worktrees/77ea/xui` 以完全访问启动并由 PM 验收；same-PR
  remediation head `f727182466e92d2fcd99ffcf8b0d5a013c90e2da` 删除上述 machinery 与 excess
  tests，未扩大 scope，Worker terminal Standards/Spec `0/0`，现已归档且不再 Active。
  PM 独立复核确认 ordinary exact cause、zero Node、输入校验、一次 opaque ID、exact-once
  C01-F06 Create、exact returned Node 与 safe NODE_CREATED 主链闭环；fresh nodes/store/app
  focused 分别 PASS（`0.010s` / `0.034s` / `0.018s`），同范围组合 PASS
  （`0.010s` / `0.073s` / `0.013s`），touched Go `gofmt -l` empty、baseline
  `git diff --check`、exact five allowed paths 与 local/remote/PR alignment 均 PASS。
  不包含 C02-F09、router/process、SSH/deploy/probe/snapshot、相邻 CRUD、shared ID、
  store/schema/migration/app；该 lifecycle 未处理 Zcode，未来委派只按全局 current 与 PM route。Supervisor 随后在 exact head
  `58ac3e72b0296e3d10e8199ef5eab10f05f2d8f1` 判定 Standards `0`、Spec `1` P1：
  Issue #311 明确要求 nil/typed-nil repository 或 missing ID generator 在 ID generation /
  persistence 前 controlled stop。唯一 formal remediation Worker Session
  `019ffa97-e421-7251-8cc0-fba95295ddf6`（`gpt-5.6-luna` / `max` / full access）从该 exact
  head 的独立 clean detached worktree `/root/.codex/worktrees/2f22/xui` 启动；commit
  `84d3655542256008ea3486a67d07425d2c91657d` 仅恢复该有界 dependency guard 与 focused
  zero-call tests，未恢复 nil receiver、generated-ID content fallback、dependency error-string
  scanning/wrapping 或 shared abstraction。Worker terminal Standards/Spec `0/0`，已归档。
  Worker 在 PM STOP 到达前误将 active clean PM worktree fast-forward 到该已 push commit；无脏
  文件或数据丢失，PM 随即收回 worktree 控制并独立完成 acceptance。PM fresh nodes/store/app
  focused 分别 PASS（`0.020s` / `0.033s` / `0.016s`），同范围组合 PASS
  （`0.019s` / `0.038s` / `0.019s`）；touched Go `gofmt -d` empty、baseline
  `git diff --check`、exact five allowed paths 与 local/remote/PR fixed-head alignment 均 PASS。
  本次仅再追加 README/Worker note acceptance docs sync；最终 delivery head 以 live PR metadata
  为准，PM 不 merge、不关闭 Issue、不启动相邻 Function。
  Supervisor 已在 exact merged main 运行
  `go test -count=1 ./internal/controller/nodes ./internal/controller/store/nodes ./internal/controller/app`
  并 PASS；`main==origin/main==35a39cb8a570004090377651dceddf6af734aacc`。所有 C03-F01
  formal Workers 均已归档且无 Active Worker；旧远端产品分支已删除，旧本地产品分支在确认
  clean/merged 后安全删除，Worker worktree 已回收。本 closeout 只修改 PM02 README 与 Worker
  note；next consumer C02-F09 保持 unstarted，不启动其他 Function。该 lifecycle 未处理 Zcode；未来委派只按
  全局 current 与 PM route。

- C01-F07 `NodeRepo.Get(ctx,nodeID)` 已完成：Function Issue
  [#190](https://github.com/wcyws/xui/issues/190) 已关闭，产品 PR
  [#191](https://github.com/wcyws/xui/pull/191) 的 accepted head
  `bdbbbdc43ff9cc9967806262706bda6028eb81f7` 已由 Supervisor 以 merge commit
  `1cc65e013ecc4d1de98a4582ffd9a4c346c13cee` 合入 `main`；远端产品分支已删除。
  正式 Worker Session `019ff095-975d-7dd3-9f8c-2a3ca13ceb82` 已由 PM02 接受后
  归档且不在 Active list，相关 PM/lifecycle recovery Sessions 也均已归档，当前无
  Active PM02/Worker。Supervisor merged-main focused
  `go test ./internal/controller/store/nodes -run '^TestRepositoryGet$' -count=1`
  已 PASS（`0.040s`）。冻结范围为
  caller-owned migrated DB 上 exact-ID 固定七列只读、`NODE_REPO_GET`/not-found/
  cause、UTC timestamp 与 focused close/reopen proof；禁止 Tx/迁移/DB lifecycle/
  write/credential/SSH/pool/trust/telemetry/service/HTTP/相邻 CRUD/C05-F02
  扩张。PM terminal product review 已在 fixed product-equivalent head
  `e425676528a4bd78300abfa6ab2a40d0b7eb0249` ACCEPT：Standards 0 findings、
  Spec 0 findings；PM fresh `go test ./internal/controller/store/nodes -run
  '^TestRepositoryGet$' -count=1` PASS (`0.046s`)，`gofmt -l` empty，
  base-to-head `git diff --check` PASS，allowed paths exact 为 PM02 README、
  Worker note、`get.go`、`get_test.go`，branch/remote/PR alignment clean。
  C05-F02 的 trust 与 pool/context/lifecycle blockers 保持不变。详见
  [`workers/c01-f07-node-repo-get-190.md`](workers/c01-f07-node-repo-get-190.md)。
- C05-F02 dependency review：Issue [#188](https://github.com/wcyws/xui/issues/188)
  增加的 `C05-F02→C01-F07` 已生效，C01-F07 也已由 PR #191 合入。post-C01-F07
  Reviewer 现确认下一唯一 leaf 是 PM03 C05-F03，不是新的 PM02 schema Worker。PM02
  继续拥有未来与 Node endpoint 身份绑定的 host-key trust persistence，但用户必须先裁决
  首次 enrollment 是显式 fingerprint确认还是 TOFU，以及 key/endpoint变化后是否必须显式
  re-accept；裁决前禁止新增字段/table/migration/API。详见
  [`REVIEW_2026-08-13_C05_F02_POST_C01_F07.md`](../../core/REVIEW_2026-08-13_C05_F02_POST_C01_F07.md)。
- C01-F10 `NodeRepo.List(ctx, filter)` post-merge closeout：产品 PR [#179](https://github.com/wcyws/xui/pull/179) final head `41525becf7a840bde9d5c32e9be0598290615edd` 已由 Supervisor 以 exact merge commit `1ed1cb8d81fee7e0c7086650214498411d265900` 合入 `main`，Worker issue [#178](https://github.com/wcyws/xui/issues/178) 已 CLOSED/completed；tracking [#38](https://github.com/wcyws/xui/issues/38) 保持 open。Supervisor 在 exact merged `main==origin/main` 上 fresh 运行 `go test ./internal/controller/store/nodes -run '^TestRepositoryList' -count=1` 并 PASS（`ok ... 0.050s`）。formal Worker Session `019ff023-dff4-7e03-8784-0fecdfaaf93e` 已由 PM 归档且不在 live task list；本 closeout 不创建 Worker、不运行或修改 product tests、不启动 next Function。已合入能力只关闭 scheduler 所需的 unfiltered/all-node repository node-source leaf；C22-F01/F02、PM03 transport、concrete NodeSnapshot contract、node producer、parser、snapshot repository/store 等 review DAG 依赖仍 blocked，不声称 telemetry/polling 或 C00-F05 readiness。详细证据见 [`workers/c01-f10-node-repo-list-178.md`](workers/c01-f10-node-repo-list-178.md)。
- C01-F61 narrow correction 已完成：issue [#145](https://github.com/wcyws/xui/issues/145) CLOSED/completed，产品 PR [#152](https://github.com/wcyws/xui/pull/152) 已以 exact head `821c012e3e0e0aeb212bc9ba5649f610c4e3873f` 合入 `main`，merge commit `37bf804d4cfe468c81653469777be4d4d3732d5e`。现有 `CredentialRepo.Delete` 仅将真实 modernc SQLite `ON DELETE RESTRICT` 的 exact `*sqlite.Error` predicate（`errors.As`、`Code()==1811`、`Error()=="constraint failed: FOREIGN KEY constraint failed (1811)"`）分类为 repository `CodeConflict`/in-use，并保留原始 driver cause、missing not-found、一次 `WithTx`/单事务/rollback 与 caller-owned DB 语义。Worker note：[`workers/c01-f61-fk-conflict-145.md`](workers/c01-f61-fk-conflict-145.md)。
- 该轮 C02-F75 产品交付与唯一 Worker lifecycle 已完成。产品 PR [#162](https://github.com/wcyws/xui/pull/162) exact head `5ff4bc638d68e40d79080c7c69cf3b5decc1ce13` 已以 merge commit `d4555de64bea562e2d150562bd86273a5a7edd02` 合入 `main`，Worker issue [#161](https://github.com/wcyws/xui/issues/161) CLOSED，远端与本地产品分支 `pm02/c02-f75-delete-credential` 均已删除。在该轮收口时，Worker Session `019fefa7-bcad-7990-8e15-51ec07dd8597` 已归档，live task list 当时无 Active Worker；随后该轮在 `pm02/c02-f75-closeout` 完成 docs-only closeout，当时未创建/恢复 Worker、未启动下一 Function。
- C01-F61 的旧 PM/Worker lifecycle 已结束；其 prompt-conflict recovery、stash `eb3c557920e4f686e68550f7567b78eca865d0a2`、替代 Sessions、review/merge/closeout 证据保留在本节后续 C01-F61 历史条目和 Worker note，仅作为该轮历史收口证据。C04-F03 Worker Session `019fef74-5063-7391-970c-d85d48fe8896` 已完成并由 PM 归档；在该轮收口时，live task list 不再显示该 Worker、该轮不计 Active；启动验收仍保留：独立可见/可恢复/live `active`，creator-side `gpt-5.6-luna / max`、完全访问，`uid=0(root)`、`HOME=/root`、`CODEX_HOME=/root/.codex`、`pwd/worktree=/root/.codex/worktrees/dd0d/xui`、unrestricted filesystem / danger-full-access / approval never，clean detached `HEAD=9fc5092e462dd58283a11743dfb750e1daef3241`，`origin/main=0f6c8c3021829911b373ea6d71cef8f3072b30b6`；该历史轮次收口时没有 Active Worker。
- C01-F06 formal Reviewer 已在 issue [#128](https://github.com/wcyws/xui/issues/128) 冻结首个 Node persistence contract：minimal `Node{ID,Alias,Host,SSHPort,CredentialID,CreatedAt,UpdatedAt}`、PM02 version `2002/create_nodes` provider、`credential_id NOT NULL` immediate `ON UPDATE/DELETE RESTRICT` FK、caller-owned DB + injected TxRunner 与 exact validation/timestamp/missing credential/duplicate/rollback/error ownership。详情见 [`REVIEW_2026-08-09_WAVE2_STAGE_C01_F06.md`](../../core/REVIEW_2026-08-09_WAVE2_STAGE_C01_F06.md)。
- C01-F06 的 production FK prerequisite 已解除：PM00 C00-F02 correction PR [#134](https://github.com/wcyws/xui/pull/134) 已以 merge commit `41c6a80202b609fb563722e3dde14788efa570a8` 合入，并由 closeout PR [#135](https://github.com/wcyws/xui/pull/135) 带入当前基线 `a250e33a4aaf4721e42643b94406b2030735ab04`。PM02 不接管 connection policy；C01-F06 仍必须在实际 transaction/connection 内先验证 `PRAGMA foreign_keys=1`。
- C01-F06 的 PM02 nodes `Definitions()` provider 已合入；该交付未修改 PM00 app composition，C00-F03 仍需后续另行显式追加到 `RunControllerMigrations`。在该 composition 合入前不得声称 production Controller 会创建 nodes 表。
- C04-F03 的 repository prerequisite 已解除；本轮只新增最小 service seam：valid path exactly once 调用 `CredentialRepo.Delete`，仅 repository `CodeConflict` 映射为 service `CREDENTIAL_IN_USE` 并保留 cause，其余 repository error 保持现有服务分类/identity，成功返回最小 `DeleteReport`。禁止 SQLite/driver 重分类、COUNT/reference precheck、fake lookup、repository code 改写、C02-F75/HTTP/router/process/SSH/catalog/global docs或相邻 Function。
- C02-F75 Reviewer 合同由 issue [#159](https://github.com/wcyws/xui/issues/159) 持久化：canonical `DELETE /api/v1/credentials/{id}` 是 bodyless，logical ID 只取 Go 1.25 `r.PathValue("id")`；删除 active `C02-F75→C02-F02` 并同步 C02-F02 callers，保留 C04-F03/C02-F03。handler 只把 exact context/path ID 传给 C04-F03 exactly once，并用既有 context-aware serializer 与 `joinErrors`；不访问 repository/SQLite、不重复映射 `CREDENTIAL_IN_USE`。Reviewer PR 合并后 C02-F75 可由新的 PM02/Worker 链实现；本 Reviewer 不成为逐 Function gate。
- C01-F61 `CredentialRepo.Delete(ctx, credentialID)` 已通过 PR [#126](https://github.com/wcyws/xui/pull/126) 以 merge commit `5b7f571219143f7dc7d93d1cd9d8b40508b90025` 合入 `main`：caller-owned DB + 既有 TxRunner 上验证 exact ID、一次 WithTx/一次参数化 DELETE、RowsAffected-zero not-found、target-only close/reopen persistence、rollback/cause 与 safe diagnostics。Worker issue [#125](https://github.com/wcyws/xui/issues/125) 已 CLOSED；formal Worker task `019fe671-b42c-7ea2-8d04-7191c8aa3e2f` 已归档，干净 Worker worktree/local branch 已回收，remote branch 已不存在。Supervisor 在 exact merged main 上单次运行 `go test ./internal/controller/store/credentials -run '^TestCredentialRepositoryDelete' -count=1` 并 PASS。该切片未实现 C04-F03/`CREDENTIAL_IN_USE`、reference lookup、C02-F75、HTTP/router/process、migration/schema/entity/codec、其他 CRUD、catalog 或下一 Function。
- C01-F61 PM terminal acceptance：初始 fixed-head `45aae7635d3b23754b92f546e8f528e2c76d26a0` 有 exactly 1 actionable Standards docs-truth finding、Spec 0；同一 Worker 在同一 PR 以 README-only commit `b71fa035bdac19559b886889725e4397a27ad4d0` 修复 stale `当前任务` 状态，未改 product code/tests。fixed product-equivalent terminal head `b71fa035bdac19559b886889725e4397a27ad4d0` 的 Standards 0、Spec 0；PM fresh focused Delete PASS、touched Go gofmt clean、baseline diff-check PASS、exact four allowed paths PASS、clean detached PM worktree 与 PM local/remote head equality均 PASS。此次只做 Worker note/README acceptance sync，不 rerun test，不加 broad gate，不 merge，不启动下一 Function。
- C02-F74 Reviewer 合同已冻结并通过 Ready PR [#121](https://github.com/wcyws/xui/pull/121)，现已进入 `origin/main@a7cb841804eaddb24b5e2b6fd16742897a5ccf25`：HTTP body 精确使用 optional pointer DTO `name/type/username/secret`，ID 只取 `r.PathValue("id")`，exact request context 传给 C04-F02 一次，成功/失败均通过既有 context-aware C02-F03 serializer 返回唯一 `CredentialView{Name, Type, UpdatedAt}`；handler 不接收 entity、不直接调用 C04-F05。详情见 [`REVIEW_2026-08-09_WAVE2_STAGE_C02_F74.md`](../../core/REVIEW_2026-08-09_WAVE2_STAGE_C02_F74.md) 与 Reviewer issue [#120](https://github.com/wcyws/xui/issues/120)。
- C02-F74 边界：decode/dependency/service failure 停止后续业务调用并通过既有 serializer 写 typed `CredentialView` error envelope；primary 与 writer cause 按现有 `errors.Join` 模式保持可观察。explicit JSON `null` 按标准 pointer decoding 等同 omission；unknown key 保持 PM00 C02-F02 当前 decoder 行为。router/process、SSH invalidation/event-source、credential-to-node mapping、C00-F08/C05-F03、其他 CRUD、repository/schema/migration/codec/common refactor 均不属于该 Worker。
- C02-F74 Worker 最小 handler/test slice 已通过 PR [#123](https://github.com/wcyws/xui/pull/123) 以 merge commit `12c259102ccb52a552f9e5f48a92c3e48a55f870` 合入 `main`：formal task `019fe658-af73-7592-9201-8be60359d9f4`，product commit `01f1eb6`，handoff 见 [`workers/c02-f74-update-credential-122.md`](workers/c02-f74-update-credential-122.md)。issue [#122](https://github.com/wcyws/xui/issues/122) 已 CLOSED；Worker task 已归档，干净 worktree/local branch 已回收，remote branch 已不存在。Supervisor 在 merge 后单次运行 `go test ./internal/controller/httpapi/credentials -run '^TestHandleUpdateCredential' -count=1` 并 PASS。
- C02-F74 PM terminal fixed-head acceptance：exact head `532749e9e532053f9e97f32feabd4ff469ffd1a4`，Standards `0` documented-standard violations、Spec `0` actionable product behavior/scope findings、Fowler baseline smells `0`。两项 helper-only evidence-expansion judgment 均 waived/nonactionable：无需重复 nil-request/writer 与 decode/dependency-plus-writer permutations，因为既有 preamble/common serializer/`joinErrors` 形状和当前 suite 已直接证明相关边界；无需穷举每个 pointer field 的 empty/omitted permutations，因为 suite 已证明 present non-nil 与 omitted/null secret nil，且实现是标准 pointer DTO field-for-field 赋值，继续扩张会违反 minimum/simple/current-function single focused-run budget。focused command 在 product-equivalent head 恰好运行一次并 PASS，docs-only sync 后不 rerun；PM terminal acceptance/Ready for Supervisor，PM 不 merge、不启动下一 Function。最终 delivery head 以 docs sync 后 live PR metadata 为准。详见 [`workers/c02-f74-update-credential-122.md`](workers/c02-f74-update-credential-122.md)。
- C04-F02 已通过 PR [#118](https://github.com/wcyws/xui/pull/118) 以 merge commit `dc3458227f1b641f70db88d54c5451aebe92433f` 合入 `main`：optional `name/type/username/secret` patch 严格执行 `Get → optional Encode → Update → MaskCredential`，secret absent 保留既有 ciphertext，成功只返回唯一三字段 `CredentialView`；失败保持 cause、零 partial view，service diagnostics 不含 credential material。Supervisor post-merge 单次 `go test ./internal/controller/credentials -run '^TestCredentialUpdater' -count=1` 通过；issue #117 CLOSED，正式 Worker task已归档，干净 worktree、本地分支和远端分支均已回收。Worker note 见 [`workers/c04-f02-update-credential-117.md`](workers/c04-f02-update-credential-117.md)。
- C04-F02 仍不包含 SSH invalidation/event-source/credential-to-node mapping、C00-F08、C05-F03、C02-F74、HTTP/router/process、repository/schema/migration/codec behavior、其他 CRUD 或 shared catalog；真实 invalidation 继续作为后续 PM00/PM03 integration blocker。
- 状态：C01-F06、C04-F06/C04-F07、C01-F57/C01-F58/C01-F59/C01-F60/C01-F61、C04-F01/C04-F02/C04-F04/C04-F05/C04-F08/C04-F09、C02-F71/C02-F72/C02-F73/C02-F74/C02-F75 均已合入 `main`；C01-F06 由 PR [#138](https://github.com/wcyws/xui/pull/138) 以 merge commit `85be43117c034f80844aed949eea9ad09fd40b9c` 合入，Worker issue [#136](https://github.com/wcyws/xui/issues/136) 已 CLOSED。
- PM tracking：GitHub [#38](https://github.com/wcyws/xui/issues/38) 保持开放；C04-F03 issue [#155](https://github.com/wcyws/xui/issues/155) 已 CLOSED/completed，PR [#156](https://github.com/wcyws/xui/pull/156) 已以 merge commit `bbe16648066c3ddc1bd55420f216a2766a12edb9` 合入 `main`，原产品 branch `pm02/c04-f03-delete-credential` 已从远端删除。产品 commit `a4b46cd0920d8442d665b9b080e898ce0fa3b706`，terminal remediation head `43154dc2ff5f55a7fa2ef6c8c446d8df012f478e`。
- C02-F75 交付闭环：Reviewer issue [#159](https://github.com/wcyws/xui/issues/159) 与合同 PR [#160](https://github.com/wcyws/xui/pull/160) 已完成；Worker issue [#161](https://github.com/wcyws/xui/issues/161) CLOSED；产品 PR [#162](https://github.com/wcyws/xui/pull/162) MERGED at `d4555de64bea562e2d150562bd86273a5a7edd02`；该轮 Worker Session `019fefa7-bcad-7990-8e15-51ec07dd8597` archived，且该轮收口时 no Active Worker；远端/本地产品分支已回收。该轮未修改产品代码/tests/global STATUS，未启动 router/process、SSH/event wiring、其他 CRUD 或下一 Function。
- C04-F03 terminal acceptance：PM fixed-head Standards `0` / Spec `0`；Supervisor 初次 fixed-head gate 的唯一 P2 docs-truth finding由同一 Worker以 note-only commit `43154dc2ff5f55a7fa2ef6c8c446d8df012f478e` 修复，terminal re-review Standards `0` / Spec `0`。修改链为 valid input -> exactly one repository `Delete` -> `DeleteReport{ID}`；仅 repository `CodeConflict` -> `CREDENTIAL_IN_USE` 且保留 repository/driver cause，其余 repository error exact identity passthrough，invalid/dependency 不触碰 repository；未实现 C02-F75/HTTP/router/process/SSH或相邻 Function。
- C01-F61 merged-contract evidence：真实 `2001/create_ssh_credentials` + `2002/create_nodes` production chain 的 `nodes.credential_id TEXT NOT NULL REFERENCES ssh_credentials(id) ON DELETE RESTRICT` 返回原始 modernc `*sqlite.Error`, `Code()==1811`, exact message `constraint failed: FOREIGN KEY constraint failed (1811)`；repository 现在仅在三项 exact predicate 全满足时返回 `CodeConflict` 并保留 cause。Focused `go test ./internal/controller/store/credentials -run '^TestCredentialRepositoryDelete' -count=1` PASS (`0.035s`)，并覆盖 one WithTx/rollback/reference preservation/caller DB usability/missing not-found，以及 reject real 787, base 19, 1811 wrong-message, exact-message wrong-type. Exploratory PRAGMA/deferred-FK changes were reverted; no schema/migration/other CRUD/HTTP/router/process/C04-F03 change was made.
- C01-F06 TDD chronology 必须如实读取：`8906cd7`→`5f4a29b`、`e0c4634`→`4028961`、`1a4e1de`→`f316167` 是 strict RED→GREEN slices；`ca4214a` 是 product GREEN 后的 characterization batch，`8f4e76e` 与 `92dd368` 是 PM correction 后拆分的独立 post-GREEN characterization evidence。后续不得把这三组 characterization commits 宣称为 strict RED chronology。
- C01-F06 PM first fixed-head review：fixed head `e3e97c9e11568be1872fdf66c0746e620035af2f` 为 Standards `1` actionable、Spec `0`；唯一 finding 是 migration test 的 bespoke schema matching helper。Same-branch remediation `3970e742af43bd110ef2cc7c6c2dee01bba14e78` 仅改用标准库 `strings.Contains` 并删除 `containsFold/stringFold/lower`，未改 product code、测试案例或 scope；这是 post-GREEN review remediation，不是新的 RED→GREEN chronology。terminal re-review 已关闭该 finding。
- C01-F06 PM terminal acceptance：fixed product-equivalent head `620722025ec77ce9ef2b13c0b5e2e76963208ac8` 的 Standards `0`、Spec `0`、Fowler smells `0`；首轮 finding 已完全关闭。PM fresh exact-head gate：同一 focused migration/Create command PASS、touched Go `gofmt` empty、baseline `git diff --check` PASS、exact 7-path audit PASS、local/remote head equality PASS。Supervisor 独立核验后，PR #138 已以 `85be43117c034f80844aed949eea9ad09fd40b9c` 合入；本 closeout 不重跑 product test、不启动相邻 Function。
- C01-F06 fresh evidence：touched Go `gofmt` PASS、baseline `git diff --check` PASS、exact 7-path audit PASS；`go test ./migrations/controller/nodes ./internal/controller/store/nodes -run '^(TestDefinitionsCreateNodesMigration|TestRepositoryCreate)' -count=1` PASS。未运行 full/race/vet/security/coverage/source-catalog/unrelated broad gates；未修改 PM00 app composition、go.mod/go.sum、catalog 或其他 CRUD。
- C04-F02 冻结合同：optional `name/type/username/secret` patch 严格执行 `C01-F58 Get -> optional C04-F06 Encode -> C01-F59 Update -> C04-F05 MaskCredential`，返回现有 `CredentialView{Name, Type, UpdatedAt}`。secret absent 保留既有 ciphertext，present 必须非空并 Encode；ID/CreatedAt不可patch，UpdatedAt由repository拥有。任何前置失败不 Update，Update失败不 Mask/不返回partial view。详见 [`REVIEW_2026-08-09_WAVE2_STAGE_C04_F02.md`](../../core/REVIEW_2026-08-09_WAVE2_STAGE_C04_F02.md)。
- C04-F02 integration blocker：不得 fake、no-op或direct-call SSH pool。唯一登记路径仍是未来 credential event-source → C00-F08 `WireCredentialInvalidation` → PM03 C05-F03 `CloseConnection(nodeID)`；C05-F03未实现且event-source/credential-to-node mapping不存在。C04-F02 Worker不修改PM00/PM03，不声称已完成连接失效。
- C01-F59 Worker handoff：实现只在 `internal/controller/store/credentials/**`，任务说明见 [`workers/c01-f59-credential-repo-update-112.md`](workers/c01-f59-credential-repo-update-112.md)。复用 caller-owned DB、既有 TxRunner、validation/entity/schema/error conventions；更新四个可变字段和 repository-owned UTC UpdatedAt，保留 ID/数据库 CreatedAt，缺失 ID 为 `CodeNotFound`，begin/callback/commit 保留 cause 并保持原行，diagnostics/logging 不含凭据材料。
- C01-F59 fresh focused evidence：`go test ./internal/controller/store/credentials -run '^TestCredentialRepositoryUpdate' -count=1` PASS；覆盖真实 migrations/Create→Update→close/reopen→Get、字段/时间/bytes isolation、not-found 无创建、三类事务失败 cause/rollback/original-row preservation、secret-free diagnostics/logging 与 caller-owned DB lifecycle；已完成 touched Go `gofmt`、`git diff --check`、exact allowed-path review。未运行 full/race/vet/security/source-catalog/repetition/coverage/unrelated gates。
- C01-F59 terminal closure：PM fixed-head review head `adde64008c0db6b3a746ce17637aaa7d897bb6af` 为 Standards 0 actionable / Spec 0；唯一 judgment-only P3 duplicated code/data-clump concern 已明确 waived/nonactionable，因为抽取共享 helper 会扩张单一 Function slice。terminal delivery head `7c1893313a567839eaa47f5c6b1cf33c33608dba` 经 Supervisor gate 后由 PR #113 合入；issue #112 CLOSED，Worker 已归档，post-merge 单次 focused test PASS。未运行 full/race/vet/security/source-catalog/repetition/unrelated gates，也未启动相邻 Function。
- C04-F01 Worker handoff：`CreateCredentialInput{Name, Type, Username, Secret}` 只在合法输入后生成 opaque ID，严格执行 `ID -> C04-F06 Encode -> C01-F57 Create -> C04-F05 MaskCredential`，返回现有 `CredentialView`；改动限定于 `internal/controller/credentials/**` 与 [`workers/c04-f01-create-credential-106.md`](workers/c04-f01-create-credential-106.md)，未改变 repository/schema/migration/codec/HTTP/router/process/catalog。
- C04-F01 post-merge closure：PR #107 已以 merge commit `d7fb6d4b58ae96c99dd52090bf2ada2e11ed1c40` 合入 `main`，issue #106 CLOSED，Supervisor 在合并后仅运行单次 focused `TestCredentialCreator` 并通过；Worker task 已归档。未运行 full/race/vet/security/unrelated gates，也未扩张 C02-F72、router/process 或其他 credential CRUD。
- C04-F01 冻结合同：logical request 精确只有 `name/type/username/secret`；service 生成 opaque ID，再执行 `C04-F06 Encode -> C01-F57 Create -> C04-F05 MaskCredential`，返回现有 `CredentialView{Name, Type, UpdatedAt}`。C01-F57 只保存 exact caller ID 并生成同一 UTC CreatedAt/UpdatedAt；C02-F72/PM00 serializer 只消费 view，不接收 entity、不复制 projection、不直接调用 C04-F05。详见 [`REVIEW_2026-08-09_WAVE2_STAGE_C04_F01.md`](../../core/REVIEW_2026-08-09_WAVE2_STAGE_C04_F01.md)。
- Worker 状态：C01-F60 Worker 已停止并合入；C04-F09 Worker 已完成 RED `c411738`、GREEN `2041577`、typed-nil helper remediation `b6ee786` 及后续三个 docs-sync commit，handoff 见 [`workers/c04-f09-list-credentials-97.md`](workers/c04-f09-list-credentials-97.md)。C02-F71 Worker 实现、focused 验证、handoff、push、PR 创建与 PM fixed-head acceptance 均已完成，handoff 见 [`workers/c02-f71-list-credentials-101.md`](workers/c02-f71-list-credentials-101.md)；Worker 已停止，PR #102 已合并且 issue #101 已关闭，没有启动相邻 Function。
- C02-F71 PM fixed-head acceptance：broken-writer、nil/typed-nil、replay cases 因 issue #101 明确要求而 waived；C04-F09 no-material diagnostics、issue #101 preserve service cause 与 C02-F73 established return pattern 共同决定 artificial serializer-redaction sentinel waived；不删测试、不改 product code/error contract。PM fresh gate：`go test ./internal/controller/httpapi/credentials -run '^TestHandle(Get|List)Credential' -count=1` PASS、gofmt empty、diff-check PASS、exactly 4 authorized files、docs request 前 worktree clean。
- C02-F71 post-merge closure：Supervisor gate PASS；PR #102 已以 merge commit `a7c3bc55e318dbaf0575b1d3b18eed3c336941a6` 合入 `main`，issue #101 CLOSED；Supervisor 在合并后 `main` 上完成最小 focused test 并通过。未运行 full/race/security/unrelated gates，也未扩张 router/process 或其他 credential CRUD。
- 已完成能力：`CredentialKind`/`SSHCredential` persistence entity；version `2001` / `create_ssh_credentials` migration；caller-owned DB + injected `TxRunner` repository；opaque ciphertext 单条参数化 `INSERT ... ON CONFLICT(id) DO NOTHING`、duplicate conflict、输入/返回隔离、UTC RFC3339Nano 同时戳与结构化 error diagnostics。
- 已落地下游边界：`CredentialRef{ID string}` 与
  `AuthMaterial{Username string, Password []byte, PrivateKey []byte}`。C04-F04
  现已读取 Credential Repository 并解密后返回内存 `AuthMaterial`；未来 PM03
  C05-F02/C05-F01 只消费 `AuthMaterial`，并在 transport 边界构造 signer/transport
  auth，不得直接读取 Repository、持久化或记录明文材料。
- C01-F58 已合入能力：caller-owned DB 上单条固定七列参数化 `QueryRowContext` 只读查询；不使用 `TxRunner`；exact ID、invalid/unavailable/not-found/context/query/timestamp structured errors 与 causes；独立 ciphertext bytes；RFC3339Nano parse 后 UTC；所有失败 zero entity。
- C01-F60 已合入能力：caller-owned DB 上固定七列、无参数、`ORDER BY id ASC` 的 `QueryContext` 只读列表；空库 non-nil empty slice；nil/canceled/dependency/closed/query/scan/rows/timestamp errors 稳定分 phase 并保留 cause；所有失败 nil/no partial rows；opaque ciphertext 独立拥有且结果/重复读取隔离；zero writes、zero TxRunner、zero DB lifecycle。
- C04-F09 已合入能力：`CredentialListReader.ListCredentials(ctx)` 精确传递 caller context，消费 C01-F60 deterministic entity order，逐项调用唯一 C04-F05 `MaskCredential`，返回 fresh/non-nil-empty 三字段 `[]CredentialView`；dependency error identity/cause 原样保留且失败 nil/no partial output；nil/typed-nil 安全；无 DB/transaction/write/migration/codec/decode/HTTP/SSH/cache/log/lifecycle。
- 完成证据：C01-F57 focused `go test -count=100`、focused race、`gofmt -l`、`git diff --check`、source audit 22/22、source manifest 23/23、active catalog 541/1598/645/endpoints、`go vet ./...` 与 `go test -count=1 ./...` 均通过；真实链路覆盖 `OpenControllerDB -> Definitions -> core.Migrator -> same-DB core.Transactor -> SecretCodec.Encode -> Create -> close/reopen -> read-only SQL observe`。
- C01-F58 完成前 fresh 证据：focused `go test ./internal/controller/store/credentials -run '^TestCredentialRepositoryGet' -count=100`、focused race、`gofmt -l`、`git diff --check`、source audit 22/22、source manifest 23/23、active catalog 541/1598/645/endpoints、`go vet ./...` 与 `go test -count=1 ./...` 均通过；真实链路覆盖 `OpenControllerDB -> RunControllerMigrations -> SecretCodec.Encode -> core.NewTransactor -> Create -> close/reopen -> Get`，完整 `sqlite_master` no-write snapshot、mutate-first-bytes 后 close/reopen/Get、closed concrete cause 与 controlled Scan cause 也已验证。
- TDD/Review 证据：C01-F57 RED 先以 `8e58354` 提交，GREEN `4b8d302`，review remediation `97f0f1b`；C01-F58 RED 先以 `a10df4d` 提交（基线 focused build 明确 `repo.Get undefined`），GREEN `0438e5b`，fixed-head remediation `3966ca9` 补齐四项 review evidence；C01-F60 RED `c2da721` 先证明 `repo.List undefined`，GREEN `e410435` 已包含冻结契约所需完整实现；其后的 `be6b4b8`、`fdc2ee7`、`c56f6b1`、`ee46c0d`、`4066ad3` 是 post-GREEN characterization/evidence（空库/隔离、依赖/上下文、scan/timestamp、query/rows、生命周期），不是严格的 one-test → minimal implementation → repeat vertical slices。该 chronology 偏离已明确记录于 Worker note；C01-F60 未修改 `go.mod/go.sum`、PM00 core/app、HTTP、Node、SSH、Client、Draft、Xray、Bundle、migration/schema、codec 或 catalog。
- C01-F60 terminal PM acceptance：初始 fixed-head review 为 Standards 2 actionable P2 / Spec 0；另有 1 项 P3 duplication concern，PM 明确 waives it，因为抽取共享 Get/List decoder 会把 C01-F60 扩展进已完成的 C01-F58。same-PR docs-only remediation 为 `205b855472dad0e761b12a52b30399db6be2542a`；terminal re-review 为 Standards 0 / Spec 0，所有 live PR threads 3/3 resolved。PM/Supervisor fresh gates通过，PR #95 已合入。Stage Reviewer 现确认 C04-F09 的 active direct callees 必须为 C01-F60/C04-F05；C04-F05 的 active caller list同步加入 C04-F09。
- C04-F09 terminal PM acceptance：初始 fixed head `aa40a8c03201facb5ce31389b32abe3878a2f42c` 为 Standards 1 actionable P3 / Spec 0，同包 typed-nil reflect helper 重复由 `b6ee786e5d04996c7549d0bdacbd5b6470debe65` 抽取为唯一 private `isNilLike(any)`；terminal docs-truth P2 随后修复。终态复审为 Standards 0 / Spec 0 / baseline smells 0，live threads 2/2 已回复并 resolved。PM fresh exact-head gates：focused ResolveAuth/CredentialReader/CredentialListReader ×100、race ×100、gofmt/diff/path/import/no-write/no-secret/no-codec/no-migration、source 22/22、hashes 23/23、ownership 541/541 + 1598 + missing_pm 0、calls 645/645 + missing_endpoints 0、`go vet ./...`、`go test -count=1 ./...` 全通过。Supervisor 独立 gate 与合并后 focused 功能测试均通过；PR #98 最终 head `ecad1053461eef5e0a0b446f4870a928084c0f71` 已以 merge commit `f8c992df567f6ab6e2a53656cb59f7fe6e3fe62c` 合入 `main`。
- C01-F58 历史 review：初始 fixed head `ed1bc0a` 发现 1 项 Standards chronology 与 3 项 Spec evidence，后续 Supervisor 又发现 1 项 nil-receiver Spec evidence；均由原 Worker 修复、回复并 resolve，最终 Standards/Spec 无 actionable finding，随后通过 PR #82 合入 `main`。
- C04-F04 review：首轮 fixed head `26076fdcc930942c418d29e4542532725c7f30f5` 为 Standards 2 / Spec 0，两项均是 Worker note 的 pinned diff evidence/PR 状态漂移；原 Worker 在同一 PR 以 `b6b32f2`/`626224d` 两轮 note-only remediation 修复。`626224da8b33316206df17ccb167cb56f823af53` fixed-head 复审为 Standards 0 / Spec 0，baseline smells 0；Supervisor fixed head `08b3f1b17ca23bb643c83b3569f874cc549dd03c` 为 Standards 0 / product Spec behavior 0 / Spec docs truth 1 (P2)，原 Worker 以 `22127876a534afe80678a97fccbf28d6bc5bb7dc`/`90b518d6d6e4eac3974e1380094000a5cc3e3664` 做同一 PR 的 docs-only remediation。PM re-review 最终 Standards 0 / Spec 0，native thread 已回复并 resolved（发生在本次最终 docs sync 之前）；final exact-head acceptance 记录在 GitHub PR、issue #84 与 tracking #38，当前 exact head 以 GitHub PR metadata / `git rev-parse HEAD` 为准。
- C04-F04 验收证据：外部包 `credentials_test` 真实走通 `OpenControllerDB -> RunControllerMigrations -> SecretCodec.Encode -> core.NewTransactor/Create -> close/reopen -> NewRepository -> NewAuthResolver -> ResolveAuth`；password/private-key、exact/exclusive/fresh material、mutation isolation、DB/schema no-write、invalid/dependency、getter/Decode passthrough、material-invalid 与 secret-free diagnostics 均有 focused evidence。Worker fresh focused ×100、race、gofmt/diff/scope/import/no-write/no-secret、22/22、23 hashes、541/1598/645/endpoints、vet/full test 全通过；PM final exact-head 复验结果由 tracking #38 与 issue #84 记录。
- C04-F05 review/验收：首轮 fixed-head review 在 `c1a084a` 为 Standards 1 / Spec 0，唯一 finding 是底部状态残留 C04-F04；`6b587cc` 完成 docs remediation 并获首轮 0/0 re-review；`5d6f155` 的 acceptance-doc sync 引入第二项 chronology finding（不作为最终 head），`30e75db` 修复该 finding，且此前 2/2 threads 已 resolved；Supervisor P2 thread 随后在 terminal docs sync 前回复并 resolved，live threads 终态为 3/3 resolved。PM fresh exact-head gates：focused ×100、race、gofmt/diff/path/import/field/entity-immutability、source 22/22、hashes 23/23、catalog 541/541 + 1598 + missing_pm 0、calls 645/645 + missing_endpoints 0、`go vet ./...`、`go test -count=1 ./...` 全通过；Worker 已停止，PR #88 保持 Ready/OPEN/CLEAN/MERGEABLE/unmerged，最终 exact head 以 PR metadata / `git rev-parse HEAD` 为准。
- Review/Reference：未使用 Reference；实现只复用 PM00 errors、OpenControllerDB、Migrator、Transactor 与 PM02 SecretCodec public seam，Repository 不调用 codec。
- C04-F08 review chronology：首轮 fixed head `fad4bfc8ee6cf2539a25ae7af992f61b1cfc999a` 为 Standards 3 / Spec 2；remediation head `66e38f8a711e69ec86fdcde7cb9558cafc4f3d20` 的 second review 仅剩 1 项 Standards note evidence；terminal fixed head `f43eabaadc6817ca6333f33d857300b0c6e9003f` 经 PM 接受为 Standards 0 / Spec 0、baseline smells 0，4/4 native threads resolved。
- C02-F73 已合入能力：冻结 canonical bodyless `GET /api/v1/credentials/{id}`，仅以 Go 1.25 `r.PathValue("id")` 取 ID，精确调用 C04-F08 与 context-aware C02-F03 serializer；产品改动仅在 `internal/controller/httpapi/credentials/**`。PR #93 已于 merge `5757fb5` 合入 `main`，详细历史 handoff 见 [`workers/c02-f73-get-credential-92.md`](workers/c02-f73-get-credential-92.md)。router、process、其他 credential handlers 与用户可见 REST 仍未完成。
- C02-F73 review chronology：初始 fixed head `e53d8ad` 为 Standards 1 P2 / Spec 0；同一 PR docs-only remediation `4fc6348` 修复该 finding；terminal review 为 Standards 0 / Spec 0，native thread 1/1 已回复并 resolved。PR #93 已以 merge `5757fb5` 合入 `main`；不据此声称 route registration、process 或产品 closure。
- Supervisor P3 round：exact head `062fc13` 发现 2 项 Standards P3 baseline smells（handler 内 typed-nil reflect helper 重复、`writeResult` 无意义 middle-man）；同一 PR 的 remediation commit `7ce0ae7` 已合并为单一 `isNilLike(any)` 并内联两个 `common.WriteAPIResultContext` 调用；terminal re-review 为 Standards 0 / Spec 0、remaining smells 0，Supervisor P3 threads 2/2 resolved（PR total threads 3/3）。PR #93 已以 merge `5757fb5` 合入 `main`。
- C02-F72 post-merge closure：terminal review head `0263aeb05f8e3dc5dd33df4e5502f733850f5e62` 已接受为 Standards 0 / Spec 0；初始 head `bf05396f1fb9c8db817d3b7405466aa884553f72` 的唯一 Standards 1 P2 已由同一 Worker 完成 docs-only remediation。PR [#110](https://github.com/wcyws/xui/pull/110) 已以 merge commit `8b8c65ab428db44e27804933e5d0d543725563ad` 合入 `main`，issue [#109](https://github.com/wcyws/xui/issues/109) CLOSED，Supervisor post-merge 单次 focused create/get/list handler test 通过，Worker task 已归档。未运行 full/race/vet/security/source-catalog/repetition/unrelated gates，未扩张 router/process、其他 CRUD 或 shared common；详细交接见 [`workers/c02-f72-handle-create-credential-109.md`](workers/c02-f72-handle-create-credential-109.md)。
- C04-F02 post-merge closure：PM terminal re-review at `0dc6760b5c46136cc420435a7351e82cca103e84` 为 Standards 0 / Spec 0 / Fowler smells 0；初始 P2 已解决，产品行为与 scope 通过，fresh PM focused gate 已在 `8bf612324ad7fd2708b5c29d2cf865946fcc53ca` 通过。PR #118 随后以 merge commit `dc3458227f1b641f70db88d54c5451aebe92433f` 合入，issue #117 关闭，Supervisor post-merge 单次 focused test通过，Worker与分支/worktree均已回收；未启动相邻 Function。
- 阻塞/待协作：C04-F02 仅保留未来 credential event-source、credential-to-node mapping、C00-F08 wiring 与 C05-F03 implementation 的 SSH invalidation integration blocker；不得由本服务 fake/direct-call SSH pool。credential REST/router/process、Node endpoint/repository、SSH transport/signer 与用户可见闭环仍未完成，不启动相邻 Function。
- C01-F61 PM terminal acceptance：fixed product-equivalent head `76089388b494edda1261aee385809ab026780986` 的 Standards `0`、Spec `0`，修改链路/调用关系/数据流闭环且无相邻 scope。PM fresh `go test ./internal/controller/store/credentials -run '^TestCredentialRepositoryDelete' -count=1` PASS (`0.035s`)；touched Go `gofmt -l` empty、`git diff --check` PASS、exact four allowed paths PASS、PM worktree clean、local/remote head equality PASS。该验收确认 exact type + 1811 + exact message classifier、原 cause、one TxRunner/rollback、reference preservation、caller-owned DB、missing not-found及四类 near-miss rejection；未运行 full/race/vet/security/catalog/coverage。后续仅做 terminal docs truth sync，不重跑产品测试。
- C01-F61 merged delivery：product implementation commit `54082f6c4bbf2352ddc85f2733cc0293068e0151`；PR [#152](https://github.com/wcyws/xui/pull/152) exact head `821c012e3e0e0aeb212bc9ba5649f610c4e3873f` 已合入 `main`，merge commit `37bf804d4cfe468c81653469777be4d4d3732d5e`；issue #145 CLOSED。Supervisor 在合并后 exact main 单次 focused Delete PASS (`0.037s`) 并确认 `main==origin/main`。Worker complete/`idle`，没有 Active Worker；未启动 C04-F03 或下一 Function。
