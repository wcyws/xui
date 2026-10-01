# N08-F06：检查前输入拒绝后的真实 unchanged（#1765）

PM `PM08-1765` 直属 `SUPERVISOR`（thread `01a0f6c9-7a71-75c3-92e3-60ed93e58343`）；唯一产品 [#1765](https://github.com/wcyws/xui/issues/1765)、领域 [tracking #41](https://github.com/wcyws/xui/issues/41)，唯一分支 `codex/pm08-n08-f06-next-1765`。PM assigned 原树 `/home/capi/.codex/worktrees/node-traffic/xui` 保留；产品基线 `7d6a0d3cede79a504752a21d01e2620dd4560045`，初始 clean `efed7103b8bf4b99ee065382702b9b6070bc7ed7`。global 未合并源 `d40a1637098c48363592d928b577c6884455669e` 两增量已完整读并安全集成 `9b2c594bebfb971bee3ce63af66c4cd94aa89aa9`；只 carry，不编辑或合并 global。

## 选择与冻结合同

现有 `InstallMatchedBundleConfig` 读同版 Bundle、通过真实 target 校验后，在 Core 类型/元数据、必需依赖与时间、Core JSON object 检查拒绝时返回仅 `FailurePhase=input` 的零 manifest/install/plan 结果。没有 checker、Core/config mutation、候选策略评估或提交。本片只将这一个内层 matched input 拒绝接入原 unchanged gate 及零 manifest 比较例外；外层 Running/SourceRetention/PolicyCommit/Enforcement 的 input 拒绝仍保持原结果。已有 #1761 evaluate/read/target/收到 policy/check 拒绝、公共阶段与恢复不重做。

签名、类型与全部依赖保持：

```go
func InstallMatchedBundleWithFailureOutcome(ctx context.Context, input MatchedBundleFailureOutcomeInput) (MatchedBundleFailureOutcomeResult, error)
func ApplyMatchedBundle(ctx context.Context, input MatchedBundleFailureOutcomeInput) (MatchedBundleApplyResult, error)
```

输入仍为原完整 `RunningRecord`、`CurrentPolicy` 与可选 `Previous *MatchedBundleRunningRecordResult`。Previous 只接此前 err=nil 的生产成功 RunningRecord 原样收据；caller 从该成功到本次拒绝连续持同一独占窗口，无 Core/config mutation，同库/confirmed/Core/API/boot。完整 [#1701](n08-f06-confirmed-unchanged-1701.md) gate 不削弱：applied/succeeded/requested=running 的原 Recorded，SourceRetained/Policy.Applied，完整 manifest/Install/F05 的 revision/Core/version/binary/config/Node/API 配对、ConfigReplaced、正 PID、Complete/非空 boot；再一次 Running.Get 核同 confirmed revision/Core/path/空 Source，一次 production GetXrayBootID 核同 PID:starttime。

- 只增加原两条件中的 `matched.FailurePhase == "input"` / `!= "input"`。本次零 manifest 只免其 NodeID/CoreType 比较，原成功 receipt/current Core/API/confirmed/boot 全部门槛保持。
- 无 Previous、缺证、绑定或 boot 不符：unknown/空 ID、零失败写，不借旧行/错误上下文填请求身份。观察错误保原 input 和原 unchanged-observe 两 cause，未知且不写。
- 全部门槛成立：unchanged/旧 ID，一次原 Upsert 保存空 requested、旧 running/原 Core 元数据、unchanged/failed；写成功才 FailureRecorded 非 nil。写错保已观察身份、原完整 RunningRecord、指针 nil，原 input 第一/unchanged-record DomainError 与 SQLite 第二完整 cause；不重试或额外恢复。
- 原公共 wrapper 直接消费：NodeID/RevisionID/CoreType 与 requested 保持空；validate succeeded/Error 空/Detail revision_id 空，随后仅一个实际四字段 record；成功 succeeded，拒写 failed/Error 仅原第二 writer 分支。整体始终 failed；不造 checker/apply-config/F05/apply-policy/restore。

真实 provider 链为 RunningRecord→SourceRetention→PolicyCommit→Enforcement→MatchedInstall；本片 consumer 是现有 FailureOutcome 的 gate/观察/原 Upsert，再由 ApplyMatchedBundle 公开原 Outcome/error 与 validate/record。实际 public caller 仍只有集成测试，规划边不作为 Agent 接线。原一次执行/必要至多一次恢复、全部 causes、七字段 policy/准确 CycleUsage/lifetime/raw/F05、confirmed 原 wire 恢复选源保持；unknown/unavailable 不补旧 ID、不覆盖恢复源。Previous 不是跨调用身份或缓存。

## 精确路径与足够证明

Worker `WORKER-PM08-1765` 唯一直属 PM08-1765；PM 分配 `/work/xui/.worktrees/pm08-n08-f06-input-failure-worker-1765` clean detached 冻结提交，只返回 commit，不另建产品分支/PR。Worker 只写三路径：

1. `internal/node/deploy/install_matched_bundle_failure_outcome.go`：上述两个 input 条件。
2. `internal/node/deploy/apply_matched_bundle_integration_test.go`：原 ProductionSummary 内本片必要证明及新增成功 UPDATE 后的累计写数调整。
3. 本任务文件：冻结标记后追加真实取版/配置/实现/验证/交付证据，冻结前缀含 marker LF 逐字保持。

PM 另维护 `docs/pm/PM08/README.md`。其他 provider/shared/API/AgentIPC/quota/state/migrations/global/catalog 只读。无新业务删除或债授权；不合包完整 Apply、全部失败、日常 Coremaps/F12，不新增 wrapper/helper/锁/cache/配置项/事务或状态来源。真实跨 owner 冲突沿 Worker→PM→Supervisor，普通技术按 Reference 自主择优。

复用原 `TestApplyMatchedBundleProductionSummary` 的生产 Controller migration/CreateRevision/BuildMatchedPolicyBundle→迁移 NodeDB/全七字段 policy/准确 CycleUsage8/lifetime/raw/F01→官方 Xray26.7.28/5ca6f4b/真实 process-proc-API/Install/F05/source/成功 RunningRecord。已有合法 nextReceived，仅 Now 置零足以证明内层 input 拒绝；不伪造 Outcome/provider，不重建测试矩阵。

- 原 before-check 对照改为无 Previous，并复用同收据/API 错配对照：unknown/空请求、仅 validate succeeded，零观察/写入/Core 动作，原全部持久事实与选源保持。外层 Running=nil 原对照仍无 matched phase/阶段/观察/写入。
- 同原成功收据/连续独占无 mutation/同库 confirmed/Core/API/同 boot：unchanged/旧 ID，原 input 完整包装/cause 和零 matched 结果保持；validate→唯一 record/整体 failed，命令仅一次 show，一次原 running UPDATE（已有计数 trigger 使 total_changes 增量2）。
- 复用原真实 SQLite unchanged writer 拒写：零提交，原完整 RunningRecord/观察身份/FailureRecorded nil，第一 input/第二 unchanged-record/DomainError/SQLite 完整 cause，record Error 仅第二分支。原完整 policy/计数/raw/F05/文件/旧 wire/confirmed 选源不变。

只调整新增成功 UPDATE 后累计计数；原 4+4/7+7 不同 boot、total_changes8/16/15、Stop/Start11、双 record 中间真实 restore 等既有断言保持。必要命令仅：

```sh
XRAY_BINARY=/work/xui/.local/pm08-n04-f07-1524/xray /home/capi/.local/go1.27.1/bin/go test ./internal/node/deploy -run '^TestApplyMatchedBundleProductionSummary$' -count=1 -v
```

Worker 一次必要验证；PM 亲自在 clean fixed 独立运行并判断 producer→consumer、完整 diff/数据流与日志，记录前后 clean/commit/tree、exit/PASS/FAIL/SKIP。只因实际新改/失败补验，不扩矩阵；gofmt/diff-check/allowlist/冻结前缀/本地引用核对。CompiledNode seeded、Start 受控，不能称完整 compiler、生产 systemd 或 Agent/IPC。

## 必须实读、Reference 与通信

从实际 docs/README 唯一链完整 USER_REQUIREMENTS/DELIVERY；本文件为 Worker route。PM08 README 基本职责/完整 current 领域/#1761 current、本任务全文；完整 #1761/#1701/#1736/#1741（input 与 validate/record 直接相邻），其他历史只具体问题展开。PRODUCT 中心保存与节点应用/两层限制/清零，ARCHITECTURE 总体/Node owner/单配置/依赖；正常 N08-F06/F07/N07-F04 CSV、完整 MD 和直接边、shared Apply/Stage/RuntimeState、实际 provider/caller/producer/harness。全局初始四文档本轮适用内容、两新 archive 全文及已发布增量实际取版；旧 POLICY_REJECTION archive 仅必要问题展开。GITHUB 完整；CODEX_ROLE_WORKFLOW 连接/通信，收口按管理动作读。Worker 不读、管理或等待 Zcode，不递归所有 PM/历史/会话。

Reference 真实 `/work/xui/reference_projects/Xray-core` pin `5ca6f4b7d4dc20a881d4330e498892697627ec0c`，main/run.go73–108；`/work/xui/reference_projects/1panel-20260912` pin `e7ef35740ccd5ea026e091ee15168a2ba35ab923`，nginx.go52–170/nginx_utils.go241–260。PM 已实读；Worker 自己读。采用单配置、检查/运行/保存/恢复分段真实事实，不采用忽略恢复写错、未经确认旧进程、额外 restart fallback/锁/cache。1Panel Git 仅 per-command safe.directory。

唯一入口 `/work/xui/tools/role-mailbox/role-mailbox`，共享 `/work/xui/.local/role-mailbox/state.sqlite3`，RPC 用既有 venv；本人/上级 WORKER-PM08-1765/PM08-1765，已由 create 登记不 register。实际 Worker gpt-6.1-sol/high、never/full，核自有 HOME/CODEX_HOME/config/auth/sudo 与 assigned detached/HEAD/文档后首次 report status。新文档先实际 fetch/read/安全集成并 ack 精确版本，PM 核实际；所有状态/blocked/decision/delivered 只入父 inbox，不启动父 turn。每次 functions.exec 总输出≤6000，UTF8每块宜≤8500bytes，截断补全；blob/前人已读不代全文。

交付精确 commit/tree/blob、最小完整日志和实际边界后自然 final。PM 独占独立 fixed 验收、唯一产品合并、领域/GitHub收口；确认 Worker 自然 completed/error=null/final 后 accept/精确 archive 跨 provider 读回、正常回收自己创建的 clean detached Worker 与唯一产品分支。PM 不自归档，原 assigned 树最终 clean detached 最新 origin/main 保留。共享 .local/c002锁/PM17六refs及old-stack.bundle/role-probe/四保全 heads/#1498/早期额度失败/其他 native 树保持。

## 本轮重要用户原文

以下由 PM 从本人实际 user 输入逐字保存；UTF8 5680 bytes，SHA256 `96e8c181098e0a0df7455fc690a4e630f7186ad5f37d7d9d8f8df249183fd52d`。不继承历史停止指令，本片产品和 Worker 正常完成后由用户手动交接 Supervisor。

```text
你是新的正式 PM08-1765，直接上级 SUPERVISOR(thread=01a0f6c9-7a71-75c3-92e3-60ed93e58343)。本轮完成一片真实最薄产品；用户确认继续下一片，最终由用户手动交接Supervisor，不打断本任务。不是只preflight/冻结即结束。

assigned cwd=/home/capi/.codex/worktrees/node-traffic/xui，已明确保留并移交的原PM树，唯一branch=codex/pm08-n08-f06-next-1765，clean初始HEAD=efed7103b8bf4b99ee065382702b9b6070bc7ed7，产品基线7d6a0d3cede79a504752a21d01e2620dd4560045。全局初始四文档efed7103已经创建者安全分配到树，正式阅读后核work/HEAD/source并report实际取得；只carry不编辑/自行合并global。产品Issue https://github.com/wcyws/xui/issues/1765，tracking #41；global #1766。本任务产品唯一branch/PR；PM负责冻结、唯一正式Worker、独立固定验收、合并产品、领域/Worker/资源收口。Supervisor不管理/联系/验收Worker，不代做终验。

先从actual assigned docs/README.md唯一链完整USER_REQUIREMENTS/DELIVERY→routes/PM_INDEX→你的README基本职责、完整current领域、#1761 current，完整新archive docs/archive/2026-10-01_AFTER_EVALUATE_CONTINUATION.md、docs/archive/2026-10-01_USER_AFTER_EVALUATE_TAKEOVER.md；此前POLICY_REJECTION两篇仅按必要问题展开。不要递归全部历史/其他PM/会话。先核actual gpt-6.1-sol/max、danger-full-access/never、自有HOME/CODEX_HOME/config.toml/auth.json所有权可用及sudo root/cwd/HEAD/fetch/Issue/Role，不能继承前任已读。最新DELIVERY指定Worker gpt-6.1-sol/high。正式创建与通信统一/work/xui/tools/role-mailbox/role-mailbox，共享.local/role-mailbox/state.sqlite3，RPC既有venv；连接/创建/通信/收口章节按动作读。本人role PM08-1765，上级SUPERVISOR。首次fresh后report短状态，阶段变化/阻塞/裁决/交付主动report，不定时噪声。你管理唯一Worker；Worker不得读管等Zcode。

先完整适用PRODUCT中心保存与应用/两层限制/计数，ARCHITECTURE总体/Node owner/单配置/依赖，完整N08-F06/F07/N07-F04正常CSV+MD与直接边、实际provider/caller/Reference。从已交#1761/#1764后的真实直接consumer、其余必要阶段或剩余失败链，自主选最薄真实缺口并原位冻结#1765和唯一Worker任务；普通技术先Reference自主择优，不因旧合同未写实现细节上交选择。完整#1761任务docs/pm/PM08/workers/n08-f06-evaluate-failure-1761.md；涉及Previous/record时完整#1701/#1736，涉及相邻phase按需完整#1741/#1746/#1751/#1756，不以摘要代合同。当前ApplyMatchedBundle caller仍仅测试。Supervisor已读生产Apply/FailureOutcome/MatchedInstall/RunningRecord/SourceRetention/PolicyCommit/Enforcement，未替PM冻结新片。

允许本片internal/node/deploy薄服务及直接必要验证、docs/pm/PM08/README.md和唯一Worker任务。其他provider/shared/API/AgentIPC/quota/state/migrations/global/catalog默认只读，真实owner冲突才定向给缺口。原一次执行/必要一次恢复/所有causes、完整七字段policy/准确CycleUsage/lifetime/raw/F05、confirmed选源保持。Previous仅此前err=nil生产成功RunningRecord原样收据，成功到本次失败连续同一caller独占无Core/config mutation、同库同boot；不是跨调用身份或缓存。unknown/unavailable不借旧行补ID或覆盖恢复来源。

不重复read/target/收到policy/evaluate失败、validate/四候选/restore/record/公共wrapper，不重做#1595–#1764或#1604同题Reviewer，不合包全部Apply/全部失败/AgentIPC/日常Coremaps/F12。无新增业务删除/债授权。最小真实功能证明足够即收口，不新增无需求兜底/抽象或扩大测试矩阵。普通产品必须你在clean fixed亲自独立验收，按实际producer→consumer给证明及局限，不仅重述Worker日志；本轮结束给准确fixed/final/merge commit和各自tree/blob，不把commit当tree。

Reference已有Xray-core5ca6f4b7 main/run.go73–108、1Panel e7ef3574 agent/app/service/nginx.go52–170/nginx_utils.go241–260；按本片实读，采用单配置和检查/运行/保存/恢复分段事实，不采用吞恢复写错/未经确认旧进程/额外restart fallback/锁/cache。1Panel Git仅per-command safe.directory。Go/Xray现有工具和真实验证材料可从.local/pm08-next-1761按需定位，不读Worker旧会话。

每次functions.exec累计输出<=6000，长文UTF8按字节分批每块宜<=8500bytes，任何截断必须补齐；blob不是全文，不能因长文跳必要合同。文档职责按DELIVERY/GITHUB主动维护允许路径；重要原文同轮无损保存，global/catalog精确建议交Supervisor，发布后相关在途Worker实际fetch/read/集成回执，由你核实际版本。不要因纯文档唤醒已交Worker。

Zcode按PM职责/准入/公开状态自然fresh，核Reserve287/288/289/292触发并回短理由；Apply/enforcement禁投，不为队列找活或等待。当前四公开label空、四ReserveOPEN，无新ReferenceID/UI DTO/PM16brief/PM15formatter；使用前再核。

保留该原PM树给下一任，收口后clean detached最新origin/main；你可正常回收自己创建的clean git Worker树与产品分支，不强删其他native树，不自归档PM。c002锁、PM17六refs/old-stack.bundle、role-probe/四指定heads/#1498/早期额度失败/共享.local保持。所有Role按current职责/框架/spec与本片目标自查防漂移，真实冲突沿Worker→你→Supervisor，普通技术自行解决。完成返回产品/文档/GitHub/真实证明/剩余边界和自然Worker终态，不把turn结束/preflight当产品完成。

```

<!-- PM08-1765 FROZEN CONTRACT END; append execution evidence only below -->
