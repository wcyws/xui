# XUI 当前状态

- 活动文档版本：v3.6 P0 架构裁决落地版
- 更新时间：2026-08-09
- 当前阶段：Wave 1 首批基础能力已合并；Wave 2 先做不依赖尚缺 Store/State core 的最小可运行切片
- GitHub：已在认证账户 `wcyws` 下创建私有仓库 `wcyws/xui`
- Git：`main` 与 `origin/main` 的 exact commit 以实时 `git rev-parse` 为准；状态更新后必须保持两者对齐并记录实际验证
- 产品代码：PR #29 PM00 HTTP common adapters、PR #31 PM01 Node install foundation、PR #30 PM05 Neutral IR、PR #40 PM02 SecretCodec provider、PR #43 PM08 Xray TestConfig tracer、PR #46 PM00 Controller migration core、PR #49 PM00 Controller DB Health、PR #51 PM00 Controller DB open、PR #53 PM00 transaction runner、PR #56 PM01 Node state DB open、PR #58 PM01 Node state migration core、PR #60 PM01 read-only Meta repository、PR #62 N03-F01 root-portable baseline repair、PR #64 PM08 Bundle target validation、PR #67 PM01 Meta write repository、PR #70 N00-F01 identity/state lifecycle contract correction、PR #73 PM08 Bundle inspection、PR #76 PM02 Credential repository create、PR #79 PM00 Controller migration composition、PR #82 PM02 Credential repository get、PR #85 PM02 ResolveAuth、PR #88 PM02 MaskCredential、PR #90 PM02 GetCredential、PR #93 PM02 Get Credential HTTP handler、PR #95 PM02 Credential repository list、PR #98 PM02 ListCredentials service 与 PR #102 PM02 List Credentials HTTP handler 均已合入 `main`；PR #80/#83/#86/#91/#96 Stage Review 已合入且不修改产品代码
- Active PM：无；PM02 `C02-F71 HandleListCredentials` 已通过 PR #102 以 merge commit `a7c3bc55e318dbaf0575b1d3b18eed3c336941a6` 合入，post-merge PM 状态通过 PR #103 以 merge commit `55a2c1f915febfb737aa36bbb1e7176b24c1ce29` 收口；tracking #38 保持开放
- Active Reviewer：无；C02-F73 ownership/API/call-edge 冲突已由纯 docs/catalog PR [#91](https://github.com/wcyws/xui/pull/91) 合并解决
- Active Worker：无；C02-F71 Worker/返修/PM closeout Session、issue #101、实现与收口分支及所有临时 worktree 均已结束或回收；C04-F01 尚未启动
- Reference 源码：忽略目录中的 Xray-core 已固定到 `5ca6f4b7d4dc20a881d4330e498892697627ec0c`，同 commit 的 Xray 26.7.28 binary 已构建并完成 config-test smoke

## 交付历史与持久证据

本节按时间保留已合并能力、裁决和验证证据，供审计与恢复，不是当前任务入口。当前活动状态和下一步只看文件顶部与“下一步”；详细领域状态回到对应 PM README/Worker note/GitHub Issue/PR，避免新 AI 从历史段落误判当前任务。

- 唯一文档入口和角色路由；
- 完整、无编号、主题化用户要求文件；
- Supervisor 防漂移摘要；
- 四角色 Skill；
- 18 个领域 PM 工作包；
- 541 个 Function ID 唯一 ownership；
- 645 条活动调用边（原始 source 641 条保持不可变；active 删除 1 条与 canonical GET path 冲突的 C02-F73→C02-F02，并保留另增的 4 条 N00-F01 生产编排边与 1 条 C04-F09→C04-F05 真实 projection 边）；
- Wave 和端到端产品链；
- 7 个 Reference 的功能映射和 Manifest；
- 原始 v2.0 规划逐文件保全；
- 最终阶段性 Reviewer 全面沙盘。
- 用户新增的对话记录、防漂移、功能优先、root 开发、PM 并发和 GitHub Issue/PR 要求已进入正式文档。
- XUI Role 模型与 Session 层级已固定：Supervisor/Reviewer/PM 使用 `gpt-5.6-sol medium`，Worker 使用 `gpt-5.6-luna max`；正式 Role 每个新任务必须新建 Session，Subagent 不按 Role 管理。
- P0 Inbound 仅为 VLESS/Hysteria2；Traffic Policy/Binding 独立保存且不修改 Draft。
- PM 默认隔离；`internal/contracts/bundle` 由 PM07 唯一落盘，PM08 评审并消费，最小 contract 必须早于 PM08 Bundle Apply。
- 角色状态闭环已明确：Reviewer/PM/Worker 各自更新权属文档，Supervisor 通过 Git/PR、修改路径和验证命令抽查真实进度。
- 用户外部分流预留两个低交集 PM：PM16 `WEB-SCAFFOLD`（Issue #5）和 PM07 `BUNDLE-CONTRACT`（Issue #7）。Zcode 使用 GLM，因此对应提示词不携带 Codex 模型/reasoning 要求；Role ownership、独立 Session、文档和 GitHub 记录规则仍然适用。
- Reviewer 架构更正 PR #8 已合入 `main`（merge commit `b6cb124`），PM07 `BUNDLE-CONTRACT` 的启动门禁已满足，可以从该 commit 或更新的 `main` 开始。
- Zcode 已返回 PM16 PR #10 与 PM07 PR #12。Supervisor 已在隔离 worktree 独立复验：PM16 `npm ci`、`npm run typecheck`、`npm run build` 通过；PM07 使用 Go 1.25.0 执行 build、vet、test 通过，且 package imports 仅为 `encoding/json`、`errors`、`fmt`。
- Zcode 对 PR #10 和 PR #12 的正式评审均为 APPROVE；两项已分别通过 merge commit `4d77d59` 与 `15bc653` 合入 `main`。
- 用户指定持续采用 Zcode 实现→Zcode 评审→Supervisor 核验/合并模式，直到用户明确说结束；Zcode 可并发，最多 8 个 Session，同时继续遵守 PM 路径隔离、依赖顺序和单 PM 单 Active Worker。
- 分支泛滥确认为框架缺口：旧规则只约束创建，没有规定结束后的回收。现已补充一任务一分支一 PR、纯评审不建分支、合并后同轮删除远端 head、干净 worktree/本地分支回收、脏 worktree登记阻塞，以及每批 Zcode 前后由 Supervisor 做孤儿分支审计。
- 用户要求下一批优先交给 Zcode 承担耗 token/耗时但不需要复杂架构推理的有效工作。已准备 PR #19 Reviewer 提示词；通过后并发 PM00 C02-F02/F03/F04、PM01 N00-F01..F06、PM05 C11-F01/F02/F03/F05，三个任务路径隔离，预计总工作量超过 8 小时。
- 用户再次确认所有 Role 对各自 Docker/隔离开发环境拥有完整权限：缺少依赖、包、工具或权限时直接以 root 安装处理，不询问用户。功能开发、快速上线和鲁棒性优先，禁止在安全专项、攻击防御、权限治理或非核心最优方案上浪费时间；Supervisor 必须持续回看该红线并保持全局职责边界。
- PM00 PR #19 已通过独立 Zcode Review：APPROVE，无 Blocker/Important；build、vet、tests、consumer probe 和依赖边界通过。PR 已合入 `main`（merge commit `abc7047`），远端任务分支已自动回收，Issue #23/#24/#25 启动门禁已解除。
- 用户于 2026-08-08 明确结束 Zcode 参与。后续由 Supervisor 按正式 Codex Reviewer/PM/Worker 层级自行安排，除非用户再次明确启用 Zcode。
- Supervisor 已为 PR #29、#30、#31 分别创建新的正式 Reviewer Session；三项并行评审，不创建评审分支，也不由 Reviewer 实现修复。
- 用户补充：非 Zcode 场景下本地新对话总并发最多 2–3 个，所有正式 Reviewer/PM/Worker 对话都计入；当前已经启动的本批任务允许继续，下一批起严格执行，不再叠加高并发。
- 用户再次纠正职责边界：用户只与 Supervisor 对话，不负责批准 Reviewer/PM/Worker 的任务、工具或权限请求。下级 Role 必须自行处理普通执行问题，只向 Supervisor 返回需要全局裁决的 blocker。
- 用户明确审批路由：容器权限充足，Supervisor 能判断的事项直接批准；只有 Supervisor 拿不准、项目文档与 Reference 也无依据且确需人工产品/授权裁决时才询问用户。本次仅临时允许 Supervisor 接手两个卡住 Reviewer 的收尾，不改变 Supervisor 长期职责。
- 用户进一步明确新对话权限：Supervisor/PM 创建任何正式 Codex 新对话时，必须在创建界面将权限全部勾选为“完全访问”并在启动后验权；不能用 prompt 内的口头授权代替真实权限档位。当前 PM05/Worker 已收到停止 approval 请求与等待的纠偏指令。
- 多用户续接规则已明确：各 Linux 用户均以 root 权限参与，但使用各自独立环境、Codex 配置、凭据与 token；某用户额度耗尽后，由用户在另一用户环境创建新 Supervisor，按持久文档与 Git/PR 真实状态继续，不迁移或混用认证配置。
- 用户新增全角色文档红线：严格遵守唯一入口和角色路由，阶段性整理权属文档；可分层、去重和压缩，但不得丢失要求、事实、裁决、边界、Function/接口、证据、状态、阻塞、技术债或交接。Supervisor 负责系统核对入口、路由、摘要、状态与真实 Git/GitHub，保证新 AI 可恢复且不漂移。
- 用户再次强化 Supervisor 执行红线：同轮保存完整用户对话；功能推进绝对优先；测试只做证明当前功能的最小、最简集合；除凭据不泄露、核心状态不被错误输入破坏、危险操作明确且可恢复外，其余安全/攻击防御/合规/审计专项一律不做；所有 Role 在各自 Linux 开发容器内以 root 最高权限、完全访问开发并保留独立 Codex 环境，可自行安装/删除包和调整系统设置，无需用户批准，普通权限/环境问题不得阻塞。
- PR #29 与 PR #31 已完成独立复审并分别以 merge commit `5b1e653`、`b83cca1` 合入 `main`；合并后的 `go test -count=1 ./...` 通过，远端 head、本地分支和干净 worktree 已同轮回收。
- PR #30 第一轮 findings 已修复，但第二轮复审发现 C11-F05 数字 token 未做无精度损失的 canonicalization，以及可选 Profile Name 进入 semantic fingerprint；已回到原 PM05/Worker 会话做最小修复。
- PR #30 后续 oversized exponent 与证据漂移均已修复；最终 Reviewer 对 `3314dc9` 实质结论 APPROVED、0 findings。GitHub 因 reviewer 与 PR 作者同为 `wcyws` 拒绝原生 APPROVE 状态，Review #4888128256 以锚定 head 的 COMMENT 记录实质批准。
- PR #30 已以 merge commit `71f45f8` 合入 `main`；合并后 `go test ./... -count=1` 的 7 个实际包全部通过。远端任务分支、本地分支和 3 个干净 PM/Worker/Reviewer worktree 已同轮回收。
- PM02 `C04-F06/C04-F07` 已落地 AES-256-GCM SecretCodec 与 PM03 可消费的内存态 `CredentialRef/AuthMaterial` 边界；PR #40 以 merge commit `7219e64` 合入 `main`，合并后 `go test ./... -count=1` 的 8 个实际包全部通过。Worker issue #39 已关闭，PM02 tracking #38 保持开放；远端任务分支、本地分支和 3 个干净 PM/Worker/Reviewer worktree 已同轮回收。
- 历史已完成 Worker issues #23/#24/#25 已按真实合并状态关闭，修复 GitHub 生命周期漂移。
- PM08 `N04-F01` 已通过 PR #43 以 merge commit `e25b107` 合入 `main`：`TestConfig(binary, configPath)` 使用参数数组执行官方 `xray run -test -c <config>`，保留 stdout/stderr、启动状态与退出码，并稳定分类 exit 23、其他非零和 missing binary。Worker issue #42 已关闭，tracking #41 保持开放；合并后 `go test ./... -count=1` 全部通过。
- PM00 `C01-F01` 已通过 PR #46 以 merge commit `4d1e448` 合入 `main`：Controller migration core 唯一拥有 `schema_migrations`，按版本顺序幂等应用领域 migration，并保证单项 schema 变更与版本记录同事务。Worker issue #45 已关闭，tracking #17 保持开放；合并后全量测试通过。
- PM00 `C01-F05` 已通过 PR #49 以 merge commit `fb16e66` 合入 `main`：Controller DB Health 在同一固定连接核验 WAL、正数 busy timeout，并以事务内 `user_version` 读写探针证明可写后完整回滚；稳定错误码为 `controller.db_unhealthy`，保留 phase 与底层 cause。Worker issue #48 已关闭，tracking #17 保持开放；Supervisor 合并前 focused ×100、race、vet、全量测试以及合并后全量测试均通过。
- PM00 `C00-F02` 已通过 PR #51 以 merge commit `632f94a` 合入 `main`：`OpenControllerDB` 设置 WAL，通过 DSN 为每个物理连接设置 busy timeout，再调用唯一 Health seam；任一步失败均关闭新 DB并返回保留 cause 的 `DB_OPEN_FAILED`。任务 issue #50 已完成，tracking #17 保持开放；Supervisor 合并前 focused ×100、race、全仓 vet/测试及合并后全量测试均通过。
- PM00 `C01-F02` 已通过 PR #53 以 merge commit `9f94a44` 合入 `main`：统一 transaction runner 单次 begin，成功才 commit，错误与取消均 rollback，保留 callback/rollback/commit cause，panic rollback 后原值重抛，并记录唯一 `tx_id` 与耗时。Worker issue #52 已关闭，tracking #17 保持开放；Supervisor 合并前 focused ×100、race、全仓 vet/测试及合并后全量测试均通过。
- PM01 `N03-F01` 已通过 PR #56 以 merge commit `b32eccc` 合入 `main`：Node 本地 SQLite 采用 WAL，DSN 对每个物理连接设置精确 5 秒 busy timeout，返回前在真实连接验证策略，失败关闭新 DB并保留 phase/path/cause。Worker issue #55 已关闭，tracking #21 保持开放；Supervisor 合并前 focused ×100、race、全仓 vet/测试及合并后全量测试均通过。
- PM01 `N03-F02` 已通过 PR #58 以 merge commit `a22a47d` 合入 `main`：唯一 Node migration runner 独立拥有 Node `schema_migrations`，v1 `create_node_meta` 只创建 metadata 与 `node_meta` 两张表，definition 写前校验，schema/version record 同事务，重跑幂等、冲突稳定失败、回滚后可重试，并保留 nil/closed DB cause。Worker issue #57 已由 PR 关闭，tracking #21 保持开放；Standards/Spec 均为 0 findings，Supervisor 合并前 focused ×100、race、全仓 vet/测试以及合并后全仓 vet/测试均通过。
- PM01 `N03-F04` 已通过 PR #60 以 merge commit `392b075` 合入 `main`：DB-bound `MetaRepository.GetMeta(key)` 对 exact 非空 key 严格只读查询 `node_meta` 并逐字节返回值，missing 可经共享 `ErrNotFound` 区分，invalid/nil/closed/SQL 失败保留结构化诊断与底层 cause，不 open/migrate/close/write。Worker issue #59 已由 PR 关闭，tracking #21 保持开放；Standards/Spec 均为 0 findings，Supervisor 合并前 focused ×100、race、全仓 vet/测试以及合并后全仓 vet/测试均通过。
- N03-F01 的 root 基线测试可移植性已通过 PR #62 以 merge commit `0cae142` 修复：失败输入改为 root 与普通用户都会真实失败的只读 SQLite URI，不使用 UID skip；结构化错误 helper 精确比较 event/phase/path。Issue #61 已关闭，Function 完成数不变；Supervisor 独立验证 focused ×100、race、全仓 vet/测试及合并后全仓 vet/测试均通过，PM/Worker task、远端 head、本地分支和 worktree 已回收。
- PM08 `N08-F02` 已通过 PR #64 以 merge commit `cab5c67` 合入 `main`：`BundleTargetValidator` 按 schema、非空 Node ID、A/B Slot 顺序校验后只读一次固定 `node.id`，exact match 本机身份；typed-nil reader 安全失败，Meta reader/closed DB cause 保持 `errors.Is`/`errors.As` 链，且不读取 payload、不修改 manifest/Meta/Slot。Issue #63 已关闭；Standards/Spec 均为 0 findings，Supervisor 合并前 focused ×100、race、全仓 vet/测试以及合并后全仓 vet/测试均通过。生产生命周期写入 `node.id` 仍是后续 provider blocker。
- PM01 `N03-F05` 已通过 PR #67 以 merge commit `b2155b0` 合入 `main`：`MetaRepository.SetMeta(key,value)` 使用单条 SQLite UPSERT 原子插入/更新 value 与 `updated_at`，保留合法 key/value 原始字节并允许空 value；invalid/unavailable/SQL cause 可区分且诊断不泄漏 value，失败不留下新行或破坏旧行。Issue #66 已关闭；Standards/Spec 均为 0 findings，Supervisor 合并前 focused ×100、race、全仓 vet/测试以及合并后全仓 vet/测试均通过。该 generic provider 不等于 `node.id` production writer 已完成。
- PM01 既有 `N00-F01` 合同已通过 PR #70 以 merge commit `918106f` 完成纠偏：`InitNode` 在写入前 exact 校验 Node ID，按 detect→目录→state DB open/migrate/get-or-set/close→agent→units 编排，same-ID 重放幂等、different-ID 冲突不覆盖，并由真实 `xnode init --json` 与兼容 `bootstrap` CLI 提供生产入口。Issue #69 已关闭；Standards/Spec 均为 0 findings，Supervisor 合并前 install/CLI focused ×100、race、source audit 22/22、hash、全仓 vet/测试以及合并后全仓 vet/测试均通过。该纠偏不重复增加 Function 或 points，总数保持 541 / 1598；`node.id` production writer blocker 已解除。
- Stage Reviewer 已通过 PR #71 以 merge commit `3ea88a5` 冻结 PM08 `N08-F01 InspectBundle(path)` 为下一唯一切片：复用 PM07 Bundle v1 codec、现有 N08-F02 validator 与 PR #70 production `node.id` writer，只读取并完整解码真实本地 Bundle wire file，不吞并 target validation、Slot、staging、IPC 或完整 Apply。Supervisor 独立纠正 Manifest descriptor 携带 opaque RawMessage 且仅浅复制的事实后，fresh 通过 source audit 22/22、23 个 hash、ownership 541/541、1598 points、edges 645/645、全仓 vet/测试；计数与调用边不变。
- PM08 `N08-F01` 已通过 PR #73 以 merge commit `b10cf67` 合入 `main`：`InspectBundle(path)` 对 exact 非空路径执行单次 `os.ReadFile`，通过 public `bundle.Bundle` JSON contract 完整解码并返回 shared shallow-copy `Manifest`，保留 opaque RawMessage；path/read/decode error 保持 stable event/op/code/phase/cause，target validation 仍显式属于 N08-F02。Issue #72 已关闭；PM 最终 Standards/Spec 0/0，Supervisor fresh 通过 focused ×100、race、4-path 审计、22/22、23 hash、541/1598/645、全仓 vet/测试及合并后全仓 vet/测试。该既有 3-point Function 不重复增加总数，N02-F09、N08-F03..F08、Slot、IPC 与完整 Apply 仍未完成。
- Stage Reviewer 已通过 PR #74 以 merge commit `2b09c5b` 冻结 PM02 `C01-F57 CredentialRepo.Create` 为下一唯一切片：只保存 SecretCodec 输出的 opaque ciphertext，复用 PM00 DB/migration/transaction core，并携带不可分离的 `SSHCredential` persistence entity 与 version 2001 credentials migration provider；duplicate ID 使用单条 `ON CONFLICT(id) DO NOTHING` 稳定映射 conflict，nil/typed-nil dependency安全失败，其余 transaction failure保留 cause。Supervisor 修正 tx error可实现性、duplicate机制与 PM08 chronology 后，fresh 通过 22/22、23 hash、541/1598/645、全仓 vet/测试；计数不变。
- PM02 `C01-F57` 已通过 PR #76 以 merge commit `cf39c09` 合入 `main`：新增 ciphertext-only `SSHCredential` persistence entity、version 2001 `create_ssh_credentials` domain migration 与显式 TxRunner repository Create；单次 `ON CONFLICT(id) DO NOTHING` 稳定拒绝 duplicate overwrite，UTC timestamps、typed-nil、context/closed/callback/commit、exact diagnostics/cause 和 bytes isolation 均有真实 SQLite/重开证据。Issue #75 已关闭；首审 1 minor + 3 important 及 Supervisor 追加证据均由同一 Worker修复，最终 Standards/Spec 0/0。Supervisor fresh 通过三包×100、race、8-path、22/22、23 hash、541/1598/645、全仓 vet/测试及合并后全仓 vet/测试；既有 2-point Function 不重复增加总数。
- Stage Reviewer 已通过 PR #77 以 merge commit `454a37e` 冻结 PM00 `C00-F03 RunControllerMigrations(ctx, db)` 为下一唯一切片：在 app composition root显式聚合当前真实 non-empty credentials `Definitions()`并消费唯一 Migrator；ctx仅为调用期plumbing，不新增可配置provider/registry/entrypoint，逐类保留现有 migration错误与 nil/empty report语义。Supervisor 修正接口措辞、错误分类和重跑验收后，fresh 通过22/22、23 hash、541/1598/645、全仓 vet/测试；计数不变，真实 Controller process entrypoint仍未完成。
- PM00 `C00-F03` 已通过 PR #79 以 merge commit `2710613` 合入 `main`：`app.RunControllerMigrations(ctx, db)` 每次构造 fresh local definitions、显式聚合 credentials v2001 provider并调用唯一 Migrator；START每次一次、DONE仅成功，nil ctx只供logger临时Background且原值传core，所有report/error/DB ownership语义保持。Issue #78已关闭；两轮评审与6个threads修正文档状态、raw cause证据和handoff层级，最终 Standards/Spec 0/0。Supervisor fresh通过focused×100、race、4-path、22/22、23 hash、541/1598/645、全仓vet/测试及合并后全仓vet/测试；既有3-point Function不重复增加总数。
- Stage Reviewer 已通过 PR #80 以 merge commit `c87a1eb` 冻结 PM02 `C01-F58 CredentialRepo.Get` 为下一唯一切片：只读复用现有 Repository、credentials v2001 schema 与 C01-F57 Create，直接消费 caller-owned DB且不使用 transaction；精确区分 invalid/unavailable/not-found/query/timestamp failure，返回独立 ciphertext bytes 与 UTC timestamps，并以真实 Create→关闭→重开→Get 证明持久化边界。Supervisor 修正 SQLite `query_only` 连接范围、timestamp cause 表述和 C00-F03 状态漂移后，fresh 通过 22/22、23 hash、541/1598/645、全仓 vet/测试及合并后全仓 vet/测试；计数不变，不吞并 C04-F04 ResolveAuth。
- PM02 `C01-F58` 已通过 PR #82 以 merge commit `f0138b8` 合入 `main`：`CredentialRepo.Get` 在 caller-owned DB 上执行单条固定七列参数化查询，不使用 TxRunner 或任何写/迁移/DB lifecycle，返回独立 opaque ciphertext 与 UTC timestamps，并稳定区分 invalid/unavailable/not-found/context/query/timestamp errors及其 causes。初审 1 项历史 Standards chronology 与 3 项 Spec evidence均由同一 Worker修复；Supervisor 独立追加 nil receiver证据后再次由同一 Worker修复，5/5 threads 全部 resolved，最终 Spec 0/current actionable Standards 0。Supervisor fresh通过focused×100、race、22/22、23 hash、541/1598/645、全仓vet/测试及合并后全仓vet/测试；Issue #81已关闭，既有2-point Function不重复增加总数。
- Stage Reviewer 已通过 PR #83 以 merge commit `bb61800` 冻结 PM02 `C04-F04 ResolveAuth` 为下一唯一切片：依次消费 C01-F58 Get 与 C04-F07 Decode，返回现有 `AuthMaterial` 且 Password/PrivateKey只填一项；PM03 transport边界未来构造 signer，PM02禁止引入 SSH library或第二套 SSHAuth。Supervisor 复审修正 caller-side integration解释、Reviewer/PM任务边界和完成状态后，最终 Standards/Spec 0/0；fresh通过22/22、23 hash、541/1598/645、全仓vet/测试及合并后全仓vet/测试，计数不变。
- PM02 `C04-F04` 已通过 PR #85 以 merge commit `04cd6b6` 合入 `main`：`AuthResolver` 以窄 `CredentialGetter` 依次读取 opaque credential、校验 username/kind、调用现有 SecretCodec Decode并返回只填 Password或PrivateKey一项的 caller-owned `AuthMaterial`；getter/codec errors原样保留，无DB写、transaction、cache、SSH或secret日志。PM首审2项handoff文档漂移、Supervisor追加1项PM状态真实性均由同一Worker修复，3/3 threads resolved，最终 Standards/Spec 0/0。Supervisor fresh通过focused×100、race、22/22、23 hash、541/1598/645、全仓vet/测试及合并后全仓vet/测试；Issue #84已关闭，C03-F06/C05-F02与PM03 signer仍未完成。
- Stage Reviewer 已通过 PR #86 以 merge commit `34dfc2e` 冻结 PM02 `C04-F05 MaskCredential` 的跨 PM/API seam：唯一 `CredentialView` 只含 `name/type/updated_at`，不含 ID、username、secret/ciphertext或createdAt；PM02 owns projection，未来 PM00 common serializer只负责 envelope。Supervisor确认本次 Reviewer只解决真实 ownership/ID whitelist歧义，不形成逐Function gate，并将 caller-side要求收敛为可等价组织的真实 serializer compatibility evidence；最终 Standards/Spec 0/0，fresh通过22/22、23 hash、541/1598/645、全仓vet/测试。
- PM02 `C04-F05` 已通过 PR #88 以 merge commit `01474d4` 合入 `main`：新增唯一三字段 `CredentialView{name,type,updated_at}` 与无error、无副作用的 `MaskCredential` 纯投影；包外测试将真实输出交给 PM00 `WriteAPIResult`，验证success envelope及 forbidden字段/值均不出现，未实现或fake C04-F08/C02-F73。PM与Supervisor发现的3项均为handoff chronology/status并由同一Worker修复，3/3 threads resolved，最终 Standards/Spec 0/0。Supervisor fresh通过focused×100、race×100、22/22、23 hash、541/1598/645、全仓vet/测试及合并后全仓vet/测试；Issue #87已关闭。
- PM02 `C04-F08` 已通过 PR #90 以 merge commit `051066a` 合入 `main`：`CredentialReader.GetCredential` 复用唯一 C01-F58 getter与 C04-F05 MaskCredential，exact传递context/ID、原样返回 repository error、失败zero view，且无DB lifecycle/write/tx/cache/log/HTTP/SSH；包外真实链覆盖Create→reopen→GetCredential→serializer与closed-DB repository error identity。PM首审3 Standards/2 Spec均由同一Worker修复，4/4 threads resolved；Supervisor最终 Spec 0/actionable Standards 0，并接受非阻塞test-helper duplication不扩scope。Fresh通过focused×100、race×100、22/22、23 hash、541/1598/645、全仓vet/测试及合并后全仓vet/测试；Issue #89已关闭，C02-F73仍未完成。
- Stage Reviewer 已通过 PR #91 以 merge commit `61b308c` 裁决 C02-F73 的真实 ownership/API/call-edge 冲突：active owner 维持 PM02；canonical `GET /api/v1/credentials/{id}` 只通过 Go 1.25 `r.PathValue("id")` 提供 logical `credential_id`，不得制造 GET body或 fake/no-op DecodeJSON，因此 active `C02-F73→C02-F02` 删除，直接 callees 精确为 C04-F08/C02-F03。source planning 641 edges与22/22/23 hashes不变；active总量精确为541 Functions/1598 points/644 edges。最终 Standards/Spec 0/0，Supervisor 合并后全仓 vet/测试通过；C02-F73 现可启动，router/process仍是后续未完成项。
- PM02 `C02-F73` 已通过 PR #93 以 merge commit `5757fb5` 合入 `main`：isolated credential GET handler只取 `r.PathValue("id")` 与原 request context，精确调用现有 C04-F08 reader并经 C02-F03 context-aware serializer输出三字段 `CredentialView`；不读body/query，不越过service访问repository，不注册router/process。reader与writer双cause、nil/typed-nil、取消、request-id、稳定错误映射、replay/read-only及真实Create→reopen→handler证据均覆盖。PM首审1项状态P2与Supervisor追加2项P3 smell均由同一Worker修复，3/3 threads resolved，最终 Standards/Spec/smells 0/0/0。Supervisor exact-head通过focused×100、race、22/22、23 hash、541/1598/644、全仓vet/测试及合并后全仓vet/测试；Issue #92已关闭，router/process与其余credential CRUD仍未完成。
- PM02 `C01-F60` 已通过 PR #95 以 merge commit `328d539` 合入 `main`：`CredentialRepo.List(ctx)` 使用固定七列无参数查询并按ID升序返回既有entity，empty为非nil空slice，opaque ciphertext逐项独立，RFC3339Nano timestamps转UTC；caller-owned DB、无tx/write/migration/lifecycle，nil/cancel/closed/query/scan/iteration/timestamp failure均保持stable diagnostics/cause且无partial rows。真实Create多条→close/reopen→List与controlled driver覆盖完整边界。PM首审2项docs P2、Supervisor overlap P2及后续thread-count/chronology漂移均由同一Worker修复，live 3/3 threads resolved；最终 Standards/Spec 0/0。Supervisor exact-head通过focused×100、race、22/22、23 hash、541/1598/644、全仓vet/测试及合并后全仓vet/测试；Issue #94已关闭，C04-F09/C02-F71仍未完成。
- Stage Reviewer 已裁决 C04-F09 的真实 entity→view/provider 冲突：C01-F60 按 deterministic ID order 返回 `[]SSHCredential` entities，而 C04-F09/C02-F71 要求 masked `[]CredentialView`；唯一现有 projection 是 C04-F05 `MaskCredential`。active catalog 因此新增 direct `C04-F09→C04-F05` 并同步双方 caller/callee lists，active edges 644→645；source planning 641 edges及22/22/23 hashes保持不变。冻结实现边界仅为按 repository 顺序逐项调用现有 pure projection，保持 order/read-only/error，不得返回或复制 entity projection，也不得暴露 ID、username、ciphertext/secret、createdAt。本次 Reviewer 因真实 catalog/provider 矛盾介入，不形成逐 Function gate。
- Role Session/路由系统收敛已通过正式 Reviewer PR #99 以 merge commit `2594af91b403d447d2a41c163a11ec8feca8b8dc` 合入：正式 Role 必须是独立可见可恢复的新 Codex Session，Subagent 不得冒充；活动正式 Session 总数最多 3 个并包含 Supervisor；PM 负责 review/返修/Ready handoff，Supervisor 负责独立 gate/merge/recovery；Ready 过渡态以 `core/STATUS.md` exact head、live PR metadata 和 PR 分支 README 交叉核对。
- PM02 `C04-F09` 已通过 PR #98 以 merge commit `f8c992df567f6ab6e2a53656cb59f7fe6e3fe62c` 合入 `main`：`CredentialListReader.ListCredentials(ctx)` 精确传递 context，按 C01-F60 deterministic order读取 entity并逐项复用唯一 C04-F05 `MaskCredential`，返回 fresh/non-nil-empty 三字段 views；error identity/cause原样保留且失败无 partial output，nil/typed-nil安全，无 DB/write/transaction/migration/codec/HTTP/SSH/cache/log lifecycle。PM terminal Standards/Spec/smells 0/0/0、2/2 threads resolved；Supervisor exact-head diff/允许路径/契约核对与最小 C04-F09、ResolveAuth/GetCredential dependency功能测试通过，合并后同组最小 focused回归通过。Issue #97关闭，PR #100 完成 PM README/tracking收口，所有任务分支/worktree/Role Session已回收。
- PM02 `C02-F71` 已通过 PR #102 以 merge commit `a7c3bc55e318dbaf0575b1d3b18eed3c336941a6` 合入 `main`：bodyless list handler 精确传递 request context到 C04-F09，成功与空列表均经既有 C02-F03 context-aware serializer输出，nil结果稳定为 JSON `[]`，service/writer cause保持既有语义；未注册 router/process或扩张其他 CRUD。PM fixed-head Standards/Spec 0/0；Supervisor 仅执行 diff/授权路径/契约检查和单次 credential HTTP focused测试，合并后同一最小测试通过。Issue #101关闭，PR #103 完成 PM README/tracking收口，全部任务分支/worktree/Role Session已回收。

完整结论见 `docs/core/READINESS.md`。

## 下一步

1. C02-F71 已合并并完整回收；当前最短依赖就绪候选是 PM02 `C04-F01 CreateCredential`，它消费已合入的 C04-F06 SecretCodec 与 C01-F57 repository create，并为后续 C02-F72提供唯一 service seam。新正式 PM02 Session仍须从当前 main、PM02 README、active catalog 与 live GitHub冻结输入/返回契约；不得提前吞并 HTTP handler、router/process或其他 CRUD；
2. C04-F05 的 `CredentialView` 精确只有 name/type/updated_at，不含 ID、username、ciphertext/secret、createdAt；未来 C04-F08与 HTTP consumer复用唯一类型，若真实 UI证明 ID 必需再做跨 PM/API contract纠偏；
3. PR #79 `C00-F03` 已在 db-only app composition root显式聚合 PR #76 credentials provider；未来新增领域 `Definitions()` 仍只在 app显式追加，禁止空列表伪完成、全局 registry或领域 `init()`自注册，真实 Controller process entrypoint仍缺；
4. 领域 PM 只提供 migration，不得重建 DB core；写 Repository 必须消费 C01-F02，C01-F58 等只读 Repository 直接消费 caller-owned DB且不得制造 transaction；
5. 活动正式 Session 总数最多 3 个并包含 Supervisor；典型链为 `Supervisor + 1 PM + 1 Worker`。正式 Role 必须是独立可见、可恢复的新 Codex Session，Subagent 不得冒充 Role 或绕过上限；
6. PM02、PM04、PM17 后续只贡献领域 migration，不得自行创建 `schema_migrations`、第二套 runner、DB lifecycle 或 driver policy。

## 真实未完成项

- Controller migration composition/其余启动链、Node 领域 state migrations、SSH transport、完整 Xray compiler、真实 Xray 运行时与 Node 自治验证；
- Xray process wrapper 后续能力与其他 Reference 的按需 checkout。

因此当前结论是：**Wave 1 首批能力已有可编译代码和验证，但 PM00/PM01/PM05 领域并未全部完成；Wave 2 只启动不依赖缺失基建的最小切片。**

2026-08-07 更新：Repository Intake 发现的三个 P0 冲突已按用户裁决落地，详见 `docs/core/REVIEW_2026-08-07.md`；后续仍按 Wave 和 PM 隔离规则启动，不一次性激活全部 PM。
