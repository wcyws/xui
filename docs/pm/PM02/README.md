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

- C04-F02 Worker：正式 task `019fe635-73ba-7ff3-8d27-ce57e313c0cb` 已从 `origin/main@23c91ca3f4df56354c2f1d7dfd628d5c6c567218` 启动，分支为 `codex/pm02-c04-f02-update-credential`，product commit 为 `96a60cd4bb8599d28e4bd55f33c1d6e1949ea1ad`。`UpdateCredential` 已按 frozen `Get → optional Encode → Update → MaskCredential` 实现；PM terminal re-review at `0dc6760b5c46136cc420435a7351e82cca103e84` 为 Standards 0 / Spec 0 / Fowler smells 0，初始 `8bf612324ad7fd2708b5c29d2cf865946fcc53ca` 的 P2 已解决，fresh PM focused gate 已在该初始 head 通过。本次 acceptance docs sync 不重跑测试或其他 gates；Worker note 见 [`workers/c04-f02-update-credential-117.md`](workers/c04-f02-update-credential-117.md)。PR [#118](https://github.com/wcyws/xui/pull/118) 已 Ready for Supervisor，Worker 已停止，不启动相邻 Function。
- C04-F02 仍不包含 SSH invalidation/event-source/credential-to-node mapping、C00-F08、C05-F03、C02-F74、HTTP/router/process、repository/schema/migration/codec behavior、其他 CRUD 或 shared catalog；真实 invalidation 继续作为后续 PM00/PM03 integration blocker。
- 状态：C04-F06/C04-F07、C01-F57/C01-F58/C01-F59/C01-F60、C04-F01/C04-F04/C04-F05/C04-F08/C04-F09、C02-F71/C02-F72/C02-F73 均已合入 `main`；C01-F59 由 PR [#113](https://github.com/wcyws/xui/pull/113) 以 merge commit `613a39b24411d4547847b10e9d9bde53074a0263` 合入，Supervisor post-merge 单次 focused `TestCredentialRepositoryUpdate` 通过。
- PM tracking：GitHub [#38](https://github.com/wcyws/xui/issues/38) 保持开放；C01-F59 Worker issue [#112](https://github.com/wcyws/xui/issues/112) 已由 PR #113 合并关闭，Worker task 已归档；此前 C02-F72 #109、C04-F01 #106、C01-F60 #94、C04-F09 #97 与 C02-F71 #101 也均随对应 PR 合并关闭。
- 当前任务：正式 PM02 task `019fe620-8217-7741-8f0b-74b41d242902` 已在 Reviewer PR [#116](https://github.com/wcyws/xui/pull/116) 合并、issue #115 关闭后恢复；唯一 C04-F02 Worker issue #117、formal task `019fe635-73ba-7ff3-8d27-ce57e313c0cb`、分支与 PR #118 均已完成。PM 已在 reviewed head `0dc6760b5c46136cc420435a7351e82cca103e84` terminal-accept：Standards 0 / Spec 0 / Fowler smells 0；初始 `8bf612324ad7fd2708b5c29d2cf865946fcc53ca` 的 P2 已由 docs-only remediation 解决。当前 final delivery head 属于本次 acceptance docs sync，由 live PR metadata authoritative 记录，不将其自引用为 reviewed head。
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
- C04-F02 review/handoff：PM terminal re-review at `0dc6760b5c46136cc420435a7351e82cca103e84` 为 Standards 0 / Spec 0 / Fowler smells 0；初始 P2 已解决，产品行为与 scope 通过，fresh PM focused gate 已在 `8bf612324ad7fd2708b5c29d2cf865946fcc53ca` 通过。本次只同步 acceptance docs，不重跑测试或其他 gates，不改变 product/tests/catalogs。PR #118 Ready for Supervisor，Worker 已停止，不启动相邻 Function。
- 阻塞/待协作：C04-F02 仅保留未来 credential event-source、credential-to-node mapping、C00-F08 wiring 与 C05-F03 implementation 的 SSH invalidation integration blocker；不得由本服务 fake/direct-call SSH pool。credential REST/router/process、Node endpoint/repository、SSH transport/signer 与用户可见闭环仍未完成，不启动相邻 Function。
