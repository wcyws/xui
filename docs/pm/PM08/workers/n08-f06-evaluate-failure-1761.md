# N08-F06 限制评估失败后的真实 unchanged（#1761）

正式 PM `PM08-1761`，直属 `SUPERVISOR`（thread `01a0f601-b834-7900-b163-6eb956bb2562`）；唯一产品 Issue [#1761](https://github.com/wcyws/xui/issues/1761)，领域 tracking [#41](https://github.com/wcyws/xui/issues/41)。唯一 Worker `WORKER-PM08-1761` 只向 PM08-1761 返回。唯一产品分支 `codex/pm08-n08-f06-next-1761`、唯一产品 Draft PR 由 PM 创建并记录于领域 README；Worker 用分配的 clean detached 树返回 commit，不建第二产品分支或 PR。

PM 原 assigned cwd `/home/capi/.codex/worktrees/node-traffic/xui` 保留复用，不创建替代 PM 树。产品 main 基线 `79dd940a510556b26a5580fa7d38725d260762f3`；初始 clean `96633aca8db74b2486f36053a74638da0404bcbf` 四文档完整增量已实读，Supervisor 未合并 global #1763 最新 `42d361cad43351f4b4b85e7e9dd3773b24e992c4` 三文件完整增量已原样 ff 集成，tree `a4175534c1a6e1114b37831e4771e3b0feca8d1b`。只携带，不编辑或合并 global。

## 选择依据与真实调用链

`InstallMatchedBundleConfig` 在同次真实 read、target、Core JSON 和完整七字段 policy strict decode/ValidateFull 成功后，以收到的策略值 reader、原样 manifest.NodeID、生产 CounterRepo 精确 node scope CycleUsage 和显式 Now 调 `quota.EvaluateAllPolicies`。评估错误返回 `MatchedBundleInstallResult{FailurePhase:"evaluate"}`，其 manifest/install/plan 全空，未调用 checker、Install、Core 或限制执行。现有 FailureOutcome 对这一真实失败还返回 unknown；现有公共 Apply 已把实际成功 target 投影为 validate succeeded。下一最薄片仅将该检查前失败加入原 unchanged gate 及其零 manifest 例外。

producer 是原集成测试中的生产 Controller migration/CreateRevision/BuildMatchedPolicyBundle、Node migration/CounterRepo/完整 policy；provider 是原 `InstallMatchedBundleWithRunningRecord` → SourceRetention → PolicyCommit → Enforcement → InstallMatchedBundleConfig → EvaluateAllPolicies → CounterRepo.Get。本片直接 consumer 是现有 `InstallMatchedBundleWithFailureOutcome` 的 confirmed/boot 观察及失败 writer；既有 `ApplyMatchedBundle` 消费完整结果并投影 validate/record。`rg` 核实际 public Apply caller 仍只有集成测试；catalog 规划 caller 不称已接入 Agent/IPC。

## 冻结签名、输入输出与错误

```go
func InstallMatchedBundleWithFailureOutcome(ctx context.Context, input MatchedBundleFailureOutcomeInput) (MatchedBundleFailureOutcomeResult, error)
func ApplyMatchedBundle(ctx context.Context, input MatchedBundleFailureOutcomeInput) (MatchedBundleApplyResult, error)
```

所有类型和依赖保持。输入仍为 `RunningRecord` 原完整生产依赖、`CurrentPolicy` 原完整策略 reader，以及可选 `Previous *MatchedBundleRunningRecordResult`；只增加原 gate 两处 `matched.FailurePhase == "evaluate"` / 对应 `!= "evaluate"` 的条件，不改 provider 或公共 wrapper。

Previous 必须是此前 err=nil 的生产成功 RunningRecord 原样收据。caller 从该成功到本次失败连续持同一独占窗口，没有 Core/config mutation，同一 NodeDB、confirmed、configured Core、API 和 boot。完整适用 #1701/#1736 原合同不变：生产成功 recorded/manifest/Install/F05 收据、source retained、policy applied、applied/succeeded/requested=running、manifest/install/receipt revision/Core/version/binary/config、正 PID、Complete、NodeID/Core/API 配对；再用原 Running.Get 核当前 confirmed revision/Core/path/source 空及原 production GetXrayBootID 核同 boot。阶段成功不证明整体成功或候选仍运行。Previous 不作跨调用身份，不新增锁/cache/第二真相。

- 无 Previous、收据不完整、当前 Core/API/confirmed/boot 不符时，仍 unknown/空运行 ID，不写失败记录，不借旧行或错误上下文填空请求。
- 观察错误保原应用 cause，与原 `phase=unchanged-observe` cause Join；原 unknown 和零 writer 语义保持。
- 全部原 gate 成立才 unchanged/旧运行 ID，一次原 Running.Upsert 保存 `requested=""`、旧 running/Core 元数据、unchanged/failed，成功才 `FailureRecorded!=nil`。零 manifest、公共 NodeID/RevisionID/CoreType、requested 全部仍空。
- writer 错仍返回已确认 unchanged/旧 ID、原完整 RunningRecord、`FailureRecorded=nil`，不额外恢复。原应用错误为顶层 Join 第一分支，原 `phase=unchanged-record`/DomainError/SQLite 为第二分支，完整 errors.As/Is cause 保持。
- 公共 validate succeeded、Error 空、原空 revision_id Detail；其后仅唯一实际 record，成功 succeeded，拒写 failed 且 Error 仅原 writer 分支。无 checker/apply-config/F05/apply-policy/restore 阶段；整体 error 非 nil，Status failed。

原一次执行及必要至多一次恢复、原所有 Outcome/error cause、成功/restored/unavailable/unchanged/writer、完整七字段策略/准确 CycleUsage/lifetime/raw/F05 与 confirmed 选源全部保持。unknown/unavailable 不补旧 ID、不覆盖恢复源。本片不再实现 read/target/收到策略拒绝/validate/候选/restore/record/公共 wrapper，不重做 #1595–#1759，不重派 #1604 Reviewer，不合包完整 Apply、全部失败、AgentIPC、日常 Coremaps、周期 F12。无新业务删除或债，旧 F05 单项授权不扩大。

## 精确 allowlist

Worker 只写三路径：

1. `internal/node/deploy/install_matched_bundle_failure_outcome.go`：上述两个 evaluate 条件。
2. `internal/node/deploy/apply_matched_bundle_integration_test.go`：仅既有 `TestApplyMatchedBundleProductionSummary` 内本片必要真实证明及新增成功 UPDATE 引起的后续累计写数调整。
3. 本任务 `docs/pm/PM08/workers/n08-f06-evaluate-failure-1761.md`：冻结标记后追加真实执行证据；完整冻结前缀（含 marker 结尾 LF）逐字保持。

PM 另维护 `docs/pm/PM08/README.md`。所有其他 provider/shared/API/AgentIPC/quota/state/migrations/global/catalog 默认只读。实际跨 owner 必要缺口先给 PM 精确位置、影响和所需接口；独立部分继续，不自扩授权。

## 最小证明及 Reference

复用既有 ProductionSummary 的真实 Controller revision/Bundle、迁移 NodeDB、七字段 policy、准确 CycleUsage8/lifetime/raw/F01、官方 Xray26.7.28/5ca6f4b、真实 process/proc/API、Install/F05/source/成功 RunningRecord。CompiledNode 是 seed，Start 受控；证据不包含完整 compiler、生产 systemd 或 Agent/IPC。

在同一已迁移 NodeDB 用 `core.OpenStateDB(dbPath)` 新建 reader 句柄，生产 `counters.NewCounterRepo` 在关闭前读出原精确 node counter，确认同库；只关闭该 reader 句柄，将其原 CounterRepo 用于合法 nextReceived 请求。原生产 db、confirmed、Core/config/API/policy/counter/F05/源保持。真实 `CounterRepo.Get({Type:"node",ID:nodeID})` 返回 closed DB DomainError，F01 零计划、matched phase evaluate，未执行 checker 或 Core。不得以 mock/noop、无关坏 scope、替代数据库、删除 counter 或改全策略制造该失败。

- 无 Previous 和同原成功 Previous/API 错配：复用原 before-check 断言 unknown/空请求、仅 validate succeeded、零 Core 命令/观察/Node 写入/恢复，原 confirmed/全 policy/CycleUsage/lifetime/raw/F05、有效文件、原 wire、ReadCurrentBundle 选源保持。
- 同原成功收据/连续窗口/同库 confirmed/Core/API/同 boot：unchanged/旧 ID、零 manifest/公共请求/requested，原 CounterRepo DomainError code/op/read phase/exact scope 及原 closed DB cause、F01 和 matched 包装可达；validate succeeded→唯一 record succeeded、整体 failed。原 Running.Get/boot 观察各一次，只一次原失败 Upsert；原 count trigger 令 total_changes 增量2。
- 复用既有真实 SQLite unchanged writer 拒写：零提交，原完整 RunningRecord 与已确认身份保持，FailureRecorded nil；顶层原 evaluate/CounterRepo/closed DB 第一 cause、unchanged-record/DomainError/SQLite 第二 cause，record 只含第二分支，validate Error 空。原 confirmed/源/全策略/计数/raw/F05/文件保持。

只调整新成功 UPDATE 后的累计写数；原 4+4/7+7 不同 boot、total_changes8/16/15、Stop/Start11、record→真实 restore→record及所有旧行为断言保持。gofmt、完整基线 diff-check、allowlist/冻结前缀/本地引用检查。Worker 一次必要测试，PM 在 clean fixed 亲自独立运行同一最小命令；记录 commit/tree、前后 clean、exit/PASS/FAIL/SKIP，只有实际新改/失败才补验，不扩矩阵。

```sh
XRAY_BINARY=/work/xui/.local/pm08-n04-f07-1524/xray /home/capi/.local/go1.27.1/bin/go test ./internal/node/deploy -run '^TestApplyMatchedBundleProductionSummary$' -count=1 -v
```

Reference 共享真实路径 `reference_projects/Xray-core` pin `5ca6f4b7d4dc20a881d4330e498892697627ec0c`，完整读 main/run.go73–108：检查解析/启动服务事实分开，test 成功未执行 server.Start，不把 checker 成功当运行。`reference_projects/1panel-20260912` pin `e7ef35740ccd5ea026e091ee15168a2ba35ab923`，完整读 agent/app/service/nginx.go52–170 和 nginx_utils.go241–260：采用检查、运行观察、保存和必要恢复各保真实事实；拒绝先保存再校验、忽略恢复写错、未经确认旧进程、额外 restart fallback/锁/cache。git 只 per-command safe.directory，不另作 Reference 专项。

## Worker 启动、通信与自然收口

实际模型按 current DELIVERY：PM gpt-6.1-sol/max；唯一 Worker gpt-6.1-sol/high，真实 turn_context/App Server 双核 never/danger-full-access/cwd，capi HOME=/home/capi、CODEX_HOME=/home/capi/.codex、真实 config.toml/auth.json 的归属/可读性及 sudo root，不输出凭据、不改 provider/daemon。

消息箱 `/work/xui/.local/role-mailbox/state.sqlite3`，命令 `/work/xui/tools/role-mailbox/role-mailbox`，RPC 用既有 venv。Worker 已由 create 登记，勿 register；首次 fresh 后 `report --role WORKER-PM08-1761 --kind status`。临时 send 原 thread 明确 received/handled 与真实版本，status/blocked/decision/delivered 只写 PM 收件箱不启动父 turn，receipt/turn完成/delivery/accepted 分开。

启动实读唯一 docs/README→完整 USER_REQUIREMENTS/DELIVERY→PM_INDEX→PM08 基本职责/完整 current 领域合同/#1756 current、完整本任务冻结前缀和两个 2026-10-01 policy archive。全文 #1756/#1701/#1736、按本片相邻 gate/validate 适用全文 #1746/#1751/#1741；PRODUCT 保存/应用/流量限制与清零、ARCHITECTURE 总体/Node/单配置/依赖、GITHUB 全文、CODEX_ROLE_WORKFLOW 连接/创建/通信/收口、ZCODE PM职责/准入/公开及正常 Reserve287/288/289/292 回执按动作实读；N08-F06/F07/N07-F04 正常 CSV/完整 MD/直接边与本片 provider/producer/caller/Reference 源码。完整读取并记录范围与实际版本，截断补读；每次 functions.exec 总输出≤6000，每块宜≤9000 UTF-8 字节且不粗切长行。旧名字保持，不递归全部 PM/历史，blob 或前人阅读不替全文。

global 初始四文档和最新三文件增量冻结携带，四 work/HEAD/source blob 同：STATUS `57bab5a4cc6d50ad4d4a85edb6480608e641fed2`，CONTINUATION `07d35a5cbea16d38335fa6d9191a814f5680fc4e`，USER_TAKEOVER `e09d34321b7d544aece967df79842d12fdc20d5e`，archive README `a66e0b94b7ad0fee9e14f37e0840fbd8f9959ed5`。PM receipt `.local/pm08-next-1761/global-docs-receipt.json`，handled503（bfafe）及handled505（42d361ca），本次 `.local/pm08-next-1761/manual-handoff-global-receipt.json`。未完成 Worker 的后文档由 PM 转达，Worker 实际 fetch/read/integrate/回执；完成 Worker 不为纯 docs 重启。

Worker 返回 product/evidence commit/tree/精确 blob、最小真实日志和实际读取/配置给 PM，`report --kind delivered` 后自然 final。不自合并/archive/回收。PM clean fixed 独立判断验证、唯一产品 API exactsha 真合并、核最终 tree/领域文档/Issue/tracking；确认原 Worker 自然 final 后 accepted、精确 archive 跨 provider 读回，正常回收 clean detached Worker 和唯一产品分支。原 PM 树最后 clean detached origin/main 保留供后继，PM 不自归档/创建 Supervisor。

共享根/.local、c002 锁、PM17六refs/old-stack.bundle、role-probe/四指定 Zcode heads/#1498/早期额度失败和其他归档 native 树保全，不强删复用。Zcode 冻结自然回执：四公开 label Issue/PR fresh 为空；287无新 ReferenceID，288无适用 UI DTO，289无 PM16 brief，292无 PM15 formatter，Apply/限制执行禁投，none；不找活/等待。收口再按实际变化给一行回执。catalog 由授权 global owner 维护，PM 只给精确 N08-F06/F07 语义/证据建议。

用户追加原话“本轮完成后我手动交接(不打断现有工作)”已由 Supervisor canonical 三文档逐字保全，本 PM 已完整实读三文件增量并原样集成。当前 #1761 产品/Worker/独立验收合并和自然收口照常继续；仅 Supervisor 本轮完成后不新派、不 create successor，产品合同不扩不减。

## 本轮重要用户原文保全

以下原文从本 PM 实际 user 输入逐字保存（UTF-8 6846字节，SHA256 `d2bdb5738157987a381734ab4e40cf3da822c74d6966284db95ce145707ce920`），为本轮授权、职责和边界来源；历史 Role 状态不作 current 指令。

```text
你是新正式 PM08-1761，直属 SUPERVISOR(thread 01a0f601-b834-7900-b163-6eb956bb2562)。用户授权持续推进；本轮唯一产品Issue https://github.com/wcyws/xui/issues/1761 ，领域tracking #41。你独占唯一Worker、冻结/指导/返修/独立验收/产品合并/领域文档与Worker自然收口；Supervisor只管你和全局，不替你实施/终验/合并，不联系Worker。

actual assigned cwd=/home/capi/.codex/worktrees/node-traffic/xui，唯一产品branch codex/pm08-n08-f06-next-1761，初始HEAD=96633aca8db74b2486f36053a74638da0404bcbf，clean。这是明确保留并重新分配的原node-traffic工作树，不另建替代PM树。产品main基线79dd940a510556b26a5580fa7d38725d260762f3；当前HEAD仅前置Supervisor未合并global #1763四文档，已由创建者ff分配，你须实际全文读增量并核work/HEAD/source blob，首次report回执所读/集成版本。不得改/合并global，只携带；后续未完成时按通信实际fetch/read/集成并回执，完成Worker不为纯docs重启。

先从actual cwd/docs/README.md唯一链完整USER_REQUIREMENTS/DELIVERY→routes/PM_INDEX→PM08 README基本职责/完整当前领域合同/#1756 current，完整docs/archive/2026-10-01_POLICY_REJECTION_CONTINUATION.md和USER_POLICY_REJECTION_TAKEOVER.md；旧文件名保持，不递归全部PM/历史。本片前置完整任务docs/pm/PM08/workers/n08-f06-policy-failure-1756.md及N08-F06/F07/N07-F04完整适用MD/正常CSV语义及直接边。PRODUCT中心保存与节点应用/两层流量与限制/流量计数清零，ARCHITECTURE总体/Node owner/单配置生成及owner/依赖。GITHUB完整、CODEX_ROLE_WORKFLOW连接/创建/通信/收口、ZCODE PM职责/准入/公开状态及正常Reserve回执按动作实读。任何截断补读，每次functions.exec总输出<=6000，建议每块<=9000字节（UTF8边界）且给足预算；不可粗切长行，不以blob/前任已读替全文。

actual模型按current DELIVERY：PM gpt-6.1-sol/max，唯一Worker gpt-6.1-sol/high；实际turn双核、danger-full-access/never、capi自有HOME=/home/capi CODEX_HOME=/home/capi/.codex，真实config.toml/auth.json归属/可读性及sudo root，不输出凭据，不改provider/daemon。你已由create登记，勿重复register；工具 /work/xui/tools/role-mailbox/role-mailbox，共享 .local/role-mailbox/state.sqlite3，RPC用既有venv。首次fresh后report --role PM08-1761 --kind status，临时send明确received/handled并给真实版本，blocked/decision/delivered只写父收件箱，不启动父turn。角色状态/turn结束/交付/accepted分开。

目标：在#1756/#1759已交收到策略拒绝的unchanged后，沿真实直接consumer、其余必要阶段或剩余必要失败链自主选一个最薄真实产品。先查实际Apply/FailureOutcome/RunningRecord/SourceRetention/PolicyCommit/Enforcement/MatchedInstall/Install/Restore/provider/caller/Reference；公共Apply目前实际caller仅测试，不以catalog名字当已接线。不要重复read/target/收到policy拒绝/validate/四候选/restore/record/公共wrapper，不重做#1595–#1759，不重派#1604同题Reviewer，不合包完整Apply/全部失败/AgentIPC/日常Coremaps/周期F12。普通实现缺口由你据实冻结，不要求上级替你设计；只遇关键产品/未授权删除/owner冲突才经原链给证据。

允许本片internal/node/deploy薄服务及直接必要验证、docs/pm/PM08/README.md和唯一新worker任务。你选定后原位更新#1761，写精确签名/输入输出/必要错误语义、实际provider/consumer、精确allowlist和最小证明，再创建唯一产品Draft PR和Worker。其他provider/shared/API/AgentIPC/quota/state/migrations/global/catalog默认只读，真实必要跨owner缺口先给精确位置/影响，不自行扩授权。无新业务删除/债授权；此前F05单项删除已交，不重问不扩大。

完整现有行为保持：原一次执行及必要一次恢复、原Outcome/error全部cause、原成功/恢复/不可用/unchanged/writer、完整七字段策略/准确CycleUsage/lifetime/raw/F05和confirmed选源。Previous仅此前err=nil生产成功RunningRecord原样收据，从成功到本次失败持续同一caller独占窗口无Core/config mutation、同库/confirmed/Core/API/同boot，不作跨调用身份，不新增锁/cache/第二真相；unknown/unavailable不借旧行补ID或覆盖恢复源。涉及Previous/record时你完整读#1701/#1736原任务，涉及相邻read/target/validate则按需要完整读#1746/#1751/#1741；不能用此摘要代完整合同。阶段成功不证整体成功或候选仍运行。

Reference实际共享路径reference_projects/Xray-core，pin5ca6f4b7d4dc20a881d4330e498892697627ec0c，main/run.go73–108；1panel-20260912，pine7ef35740ccd5ea026e091ee15168a2ba35ab923，agent/app/service/nginx.go52–170及nginx_utils.go241–260，git仅per-command safe.directory。采用检查/运行/保存/恢复分别保真实事实，不采用忽略恢复写错、未经确认旧进程、额外restart fallback/锁/cache。按新片补读适用源码和采用/拒绝理由，不另做专项。

最小完成：真实producer→provider→本片consumer/结果链证明核心转换；复用现有真实NodeDB/Controller生产revision与Bundle/官方Xray的必要证据，不扩全量矩阵，不用mock/noop/阶段成功顶替。Worker交commit/tree/精确blob/最小日志，PM在clean fixed亲自独立判断验证，只有实际新改/失败才补验。完整编译器、生产systemd/Agent与受控Start/seeded CompiledNode边界如实记录。产品只一个PR，产品合并由你API exactsha真执行并核最终tree/领域文档/Issue和tracking，Worker自然final后你accept/精确archive跨provider读回、正常回收clean detached Worker及唯一产品分支；原PM树最终clean detached origin/main保留供后继，不自归档/创建Supervisor。

收口给Supervisor：简短实际能力/剩余边界、fixed/final/merge各自commit与tree、已提交修改链/必要验证日志、README/任务和catalog精确建议、实际文档取得与Worker自然收口/资源。Supervisor会核高层后accepted并处理你的自然生命周期。重要用户原文无损保全，领域current/索引主动维护，跨owner给精确建议；旧历史状态不作为当前指令。

保全共享根/.local、c002锁、PM17六refs/old-stack.bundle、role-probe/四指定zcode heads/#1498/早期额度失败和其他归档native树，不强删复用。Zcode自然fresh四公开label和Reserve287/288/289/292，现无本片新ReferenceID/UI DTO/PM16 brief/PM15 formatter且Apply禁投，none；你在冻结/收口按实际变化给一行具体回执，不找活/等待。多轮通信后按current职责/framework/spec自检，发现偏移原位修正及同步，不追加形式gate。

```

<!-- PM08-1761 FROZEN CONTRACT END; append execution evidence only below -->

## WORKER-PM08-1761 execution evidence — 2026-10-01

- 实际角色为唯一 WORKER-PM08-1761，直属 PM08-1761；thread `01a0f66d-6275-7cb3-8b34-3e4320d520cc`，turn `01a0f66d-633e-74d1-9de8-f37e4d563b9e`。role-mailbox live 与实际 rollout turn_context 双核：assigned cwd `/work/xui/.worktrees/pm08-n08-f06-evaluate-failure-worker-1761`、`gpt-6.1-sol/high`、`never/danger-full-access`。uid 1002 capi，HOME `/home/capi`、CODEX_HOME `/home/capi/.codex`；真实 config.toml/auth.json 为 capi:root 0600 且可读，`sudo -n id -u` 为 0；未输出凭据、改 provider/daemon 或 register。未联系 Supervisor、创建辅助 Role/新产品 branch/PR/替代树。
- 首次 fresh 为 clean detached `d00536a2c29936aa428db88b5a0da7e87310b31b` / tree `5ac1849e2236ca9d6485137415c36d1dadc7e710`。已从 actual docs/README 唯一链全文读取 USER_REQUIREMENTS、DELIVERY、PM_INDEX，再读 PM08 基本职责、完整 current 领域、#1756 current 和本冻结任务全文（含完整原用户授权）。完整读取 #1756/#1701/#1736/#1746/#1751/#1741 原任务及证据、两当前 policy archive、GITHUB 与适用 CODEX_ROLE_WORKFLOW、PRODUCT/ARCHITECTURE。正常 CSV 与完整 MD 实读 N08-F06/F07/N07-F04 及直接边 N08-F02/N03-F04/F07/F08/N04-F10/N06-F01/F05/C01-F23/C17-F09/C19-F01；已实读 provider/producer/caller 的实际源码，不以 catalog 名字当接线。长行按 UTF8/整行分块，出现截断均补读；没有递归所有 PM/历史。
- 全文实读冻结 global 初始 `96633aca8db74b2486f36053a74638da0404bcbf` 四增量、bfafe 两增量和 `42d361cad43351f4b4b85e7e9dd3773b24e992c4` 三增量。首次 work/HEAD/source 四 blob 分别为 STATUS `57bab5a4cc6d50ad4d4a85edb6480608e641fed2`、CONTINUATION `07d35a5cbea16d38335fa6d9191a814f5680fc4e`、USER_TAKEOVER `e09d34321b7d544aece967df79842d12fdc20d5e`、archive README `a66e0b94b7ad0fee9e14f37e0840fbd8f9959ed5`。
- 临时指令 start-readme-01 已 received/handled：fetch、全文实读唯一 README 增量后 clean ff `578c63705e066da25bc9ff4e0b83c8313ee60654`，README work/HEAD/source `575be9dd803a35b88e58ff6ffef6e430eb8f4525`。global-frozen-02 同样 received/handled：全文两 global 与 README 增量，原树安全 ff 总 HEAD `cb99550a40d61fa69ab7321ff0d04c8039fc4f30`；global source `e032527e5f39a58665298be82939c25c6287a89c`、PM 原样集成 `e949b36fab842c03c800edb351d873ed14fcb852`。当前 work/HEAD/source 四 global 均一致：STATUS `1d4b6c6c5c43ea8bd413b79bab89bfb27c6941f4`、CONTINUATION `4355f38e7fae55d458196eb4d9f5b041ddcb6a38`、USER_TAKEOVER `e09d34321b7d544aece967df79842d12fdc20d5e`、archive README `a66e0b94b7ad0fee9e14f37e0840fbd8f9959ed5`；PM README work/HEAD/source `122a5cdff65e3d819c67751e28a6191a1de4d67e`。仅原样 carry，未编辑/合并 global/README、未因 docs 新增验证。
- read-scope-03 已 handled：此前只实读 ZCODE 当前 9–15/45–84/108–139 片段，如实保留范围；按 PM_INDEX Worker 职责不再补读 Reserve、不管理或等待 Zcode。手动交接不打断本产品。上述 receipt/阶段状态、自然 turn 完成、delivery 与 PM accepted 分开。
- Reference 实际绝对路径 `/work/xui/reference_projects/Xray-core` HEAD `5ca6f4b7d4dc20a881d4330e498892697627ec0c`，完整读 main/run.go 73–108；`/work/xui/reference_projects/1panel-20260912` HEAD `e7ef35740ccd5ea026e091ee15168a2ba35ab923`，完整读 agent/app/service/nginx.go 52–170 与 nginx_utils.go 241–260。采用检查/运行/保存/恢复分别保真及保留原 cause；不采用保存后才检查、忽略恢复写错、未经确认旧进程或额外 restart fallback/锁/cache。git 仅 per-command safe.directory。
- 产品仅 FailureOutcome 原前匹配条件增加 `evaluate`，原空 manifest 对比例外增加 `evaluate`，其余字节保持：反向去掉两新增条件与 `cb99550a` 源文件逐字相等。公共 wrapper/provider/shared/API/quota/state/migrations/catalog 保持只读。冻结原 prefix 含 marker LF 长度 20461、SHA256 `b205de40568edee4e83c4ff8fe5248d0dca90ec1c5601b859f3bf53d932699c2` 逐字保持；无新删除/债/完整 Apply/所有失败/AgentIPC/F12 扩展。
- 同一 ProductionSummary 最小新片复用真实 Controller migration/CreateRevision/BuildMatchedPolicyBundle、同 NodeDB migration/精确 Counter、原官方 Xray 成功 RunningRecord。另一生产 CounterRepo 先核同库原完整 Counter，再仅关闭其句柄；合法 candidate 经过 read/target/input/JSON/七字段 policy 后真实 F01 counter Get 报 `node.counter_repo_get_failed`，Op/context/read/node/exact ID 和 `sql: database is closed` 完整保留，Matched 仅 evaluate phase、Plan/checker/Core 其余零值。无 receipt/API 不匹配为 unknown、空身份、零观察零写；原成功 receipt 在连续独占无 mutation、同库 confirmed/Core/API/同 boot 条件下一次 Running.Get 与生产 GetXrayBootID（命令仅一 show），unchanged 原 ID/空 request、无恢复、一次原 running UPDATE。完整原 RunningRecord 与原 cause 保持，FailureRecorded 仅成功时置值。真实 SQLite ABORT 拒写同 writer，零 committed writes、原 observed identity/result 保留；Join 第一完整 evaluate/Counter/closed cause、第二完整 unchanged-record/DomainError/SQLite cause，两原 cause 均可遍历。公共结果整体失败，validate succeeded/空 Error/空 revision detail 后仅 record 成功或第二 cause 失败。后续原成功 UPDATE 累计数仅加一；原 policy/Counter/F05/wire/选源/effective config 不变断言仍通过，未重建旧矩阵或造 mock/noop。

必要真实验证仅一次，测试产品未再变更；后续纯证据未重跑：

```text
XRAY_BINARY=/work/xui/.local/pm08-n04-f07-1524/xray /home/capi/.local/go1.27.1/bin/go test ./internal/node/deploy -run '^TestApplyMatchedBundleProductionSummary$' -count=1 -v
```

- tested HEAD `cb99550a40d61fa69ab7321ff0d04c8039fc4f30` + work 产品 blob：FailureOutcome `143e6bc89a11a98fcddc4671d5fd10a0f83c3c5e`，ProductionSummary `dfb4e1420ab4a1a9e071017a5152d6b76c6dc857`。exit 0；PASS 1 / FAIL 0 / SKIP 0；`--- PASS: TestApplyMatchedBundleProductionSummary (9.83s)`，package 9.836s。
- 完整必要日志 `/work/xui/.local/pm08-next-1761/worker-production-summary.log`，SHA256 `b32d6ad4af58c7e01da8c84b362f978c629a451dab2624330703572bc1b42450`；测试版本 `/work/xui/.local/pm08-next-1761/worker-test-version.json`，首次 fresh `/work/xui/.local/pm08-next-1761/worker-fresh.json`，最新文档 sync `/work/xui/.local/pm08-next-1761/worker-frozen-global-sync.json`。日志三行新片证明 unknown 零观察/写、same-boot 一观察/UPDATE，以及拒写两完整 cause；原 ProductionSummary 全断言通过。gofmt 与 diff --check 通过。
- 证明边界：复用 seeded CompiledNode、真实 revision/Bundle producer/Node SQLite/官方 Xray/受控 Start harness；不代表完整编译器、生产 systemd 绑定、Agent/IPC、完整 Apply 接线或 F12。仅提交上述三路径交 PM 独立固定树验收；delivery 不等于 accepted/merge，Worker 不自行 merge/archive/清树。
