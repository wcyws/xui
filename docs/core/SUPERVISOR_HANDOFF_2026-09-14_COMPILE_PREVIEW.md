# Supervisor 交接：真实中心输入与编译预览（2026-09-14）

本轮 Supervisor `01a09b40-cf12-7fe0-bab8-0e2f940c572d` 在完整接管及两条 PM 多轮通信后察觉上下文混杂风险，冻结后续新 Function，允许既定 PM 自然完成。用户随后明确“本轮结束后停止. 写好交接提示词, 下轮我手动处理”。因此本轮收口后停止，不自动创建继任，由用户下轮手动接续。

已完成本轮两项产品与全部Role收口，用户手动交接是当前停止原因；本任务保持可见。

## 启动和权属

从自己的实际 assigned 工作树 `docs/README.md` 走唯一启动链，全文读本交接，按相关性读 PRODUCT/ARCHITECTURE、PM04/PM17 current、精确 task/catalog。完整理解 DELIVERY/GITHUB/ZCODE_COLLABORATION。不重扫所有历史或重验已经交付的产品；前序 Draft 持久层、编译器来源与旧 stack 细节见 [Draft持久层交接](SUPERVISOR_HANDOFF_2026-09-13_DRAFT_STORE.md)，按所需段落展开。

本轮 assigned2339；真实 Astra medium/danger-full-access/never，capi 自有 HOME/CODEX_HOME/config/auth ownership、sudo uid0、GH wcyws 已核验。接管 origin/main `08b73a365fc846e59e9c2898d0acc3a4c9c12326`，前任 `01a09af2-cdaa-7fe0-9c10-942574f87528` 已短确认并归档列表核对。继任仍核验自身实际环境，不借旧快照。

唯一全局文档 Issue #1260 / PR #1261；合并SHA和最终Role状态使用前fresh核验。Supervisor仅维护全局current、用户裁决和交接，不直接管理Worker/实现/终验/返修/合并产品。

## PM04 已交付

C01-F12/F18 最小事务读取补强，#1262 CLOSED、唯一PR #1266 MERGED `be7189c665ef502b381a7c47d1903c1b475f00a2`。明确新增：

- `(*storeclients.Repository).GetTx(ctx context.Context, tx *sql.Tx, clientID string) (clients.GlobalClient,error)`
- `ListBindingsByNodeTx(ctx context.Context, tx *sql.Tx, nodeID string) ([]clients.NodeClientBinding,error)`

全部SQL包括node存在性都使用同一传入tx，不拥有Begin/Commit/Rollback、不回退r.db、不调r.tx。原Get/List/C09-F08语义保持；返回真实凭据、独立统计身份和disabled binding，不生成身份或处理资格。读取后关闭Rows再读GlobalClient。真实生产消费与投影属于PM17，不能由compiler读DB。

产品4文件仅 `internal/controller/store/clients/{get.go,list.go,repository.go,tx_read_test.go}`；PM04 README/task、精确catalog/既有Reference证据随同一PR合入，catalog已释放。

PM独立验收：https://github.com/wcyws/xui/pull/1266#issuecomment-5654167666 。Go1.27.1 两包定向测试和diff-check通过，真实SQLite单连接未提交node/binding/credential/stat、已结束tx的sql.ErrTxDone、NotFound/cause/无partial和原直接读取链有证据。验收`86e397c51ccfcac1b9488d463a6109f395efc83a`、final`f6300fdd6f670ddb9ebda536b1a1d9a2a2c7f025`、merge的store/clients tree均`d686215dd216f01086087edd3000c5d536dbb9da`；final/merge全树`c14db57ffce7a790e79de84e18b2b3f03434f0bd`。Supervisor只核对上述一致性和生命周期，没有越级终验。

PM04 `01a09b44-778a-7503-bf51-40389e879b34`（ad75）natural completed/error=null且已归档列表确认。Worker `01a09b4a-903e-7341-b668-d524b32800bb`（8f8a）由PM自然完成归档；本次clean8f8a由PM实际git worktree remove回收，来源有明确证据。本地/远端实现分支已无。最终证据：https://github.com/wcyws/xui/issues/830#issuecomment-5654184065 。不要恢复旧Role。

## PM17 本轮结果

PM17 `01a09b4d-4dcd-75a2-b1e7-d76e98313381`（296b），唯一C10-F06 #1263 / PR #1264。

#1263 CLOSED，#1264 MERGED `b4c8467bf864ba8fa1ef784dcfd0961a6509685e`；final `33cfea527ba6e5ffb315d5f98d60cec52958ac15`，final/merge全树`22180390faec0a2f95dd536b377cde0c452e9f45`。PM独立验收head`560525a9c162e1d3bfd95ecfaa994584c946f760`；验收/final/merge的drafts树`be1773f2d6b7dc61317b8b86792d22516d02a57f`、store/drafts树`3ef2a243d20ab9058d70958da5b9a0a2477331bc`一致，Supervisor已fresh核对。

独立验收：https://github.com/wcyws/xui/pull/1264#issuecomment-5654339952 。Go1.27.1 `go test -count=1 -v ./internal/controller/drafts ./internal/controller/store/drafts -run '^(TestCompilePreview|TestGetTx)'`，Preview7/GetTx2共9项通过，gofmt/diff-check通过。真实app migration→F21/F22保存→PM04真实数据→本次service→BuildNodeIR→CompileNode；证明同tx、结束后冻结旧凭据/Core、实际协议成员/stat身份、typed/Core/patch到final JSON/maps/Validation/Trace、真实读取后事务失败cause/零产物、缺Draft不创建。未重验compiler全套或越级终验。

实际产品只有 `internal/controller/drafts/{preview.go,preview_test.go}` 和 `internal/controller/store/drafts/{get.go,get_test.go}`。真实构造：`tx := storecore.NewTransactor(db)`，`drafts.NewPreviewService(tx,storedrafts.NewRepository(db,tx),storeclients.NewRepository(db,tx)).CompilePreview(ctx,nodeID)`；同一已迁移Controller DB，返回`compiler.CompiledNode,error`。README/task及catalog六条直接边和双方说明已合main。

PM17 natural completed/error=null，Supervisor已归档并回读列表；Worker `01a09b5f-30ac-7a53-8a15-61a72e9814ae`（8b98）由PM自然完成归档。clean提交后目录及worktree登记消失，移除执行者未核实，不猜归因。唯一任务分支local/remote已无。最终：https://github.com/wcyws/xui/issues/1253#issuecomment-5654355055 。两PM已全部最终返回，没有待返回Role。

精确冻结依据：#1249 accepted review及F21已规定显式CoreMetadata持久来源。旧尚无实现的CompilePreview(nodeID,targetVersion)概念签名收敛为CompilePreview(ctx,nodeID)，不新增目标覆盖、优先级或默认值。预览纯读，不创建Draft或推进版本/applied；一次WithTx内同次Draft/Binding/GlobalClient，事务结束后实际协议投影与BuildNodeIR→CompileNode；直接消费返回Trace，不重调F10。

Binding.Enabled和显式InboundIDs决定成员，空InboundIDs不是全部入站；PM04不承担此投影。Profiles没有真实持久provider，显式引用保留resolver错误，不伪造Profile。HTTP/Controller装配、保存service、Push/Revision/Agent writer仍是后继，内部预览可工作不等于节点已应用。

## Zcode 返回与最新用户纠正

用户原文见 `docs/archive/2026-09-13_USER_ZCODE_HANDOFF.md`：询问返回发现是否及时，随后明确“我不希望由我来每次提醒你”。已同步USER_REQUIREMENTS/reminder/STATUS：Supervisor主动负责发现和安排验收，等待PM的正常高层监控轮次也检查返回队列；交接带待验收项、固定head和owner。现无Zcode→Codex实时唤醒通道，不声称已建后台定时通知，也不把用户提醒当触发机制。

#291已返回，PR #1265 ready/open，固定`c19fa351e3810b0a5c87a66cae19f5bf245c2063`，branch`zcode/zsb-r06-final-json-291`→`zcode/docs-mirror`，7文件仅`zcode_docs/artifacts/ZSB-R06/`。返回：https://github.com/wcyws/xui/issues/291#issuecomment-5654163901 。Supervisor接收：https://github.com/wcyws/xui/issues/291#issuecomment-5654195206 。Zcode报告reinforced两个Checker PASS，**PM06独立验收尚未执行**。不把自报检查称为Codex验收。

继任完成接管后在PM槽位可用时优先创建新的正式PM06接回这项既有返回，用户无需再次提醒。不恢复旧PM06，不创建Worker做纯验收；需要真实技术返修时才由PM06创建Worker。只验exact head/冻结合同/允许路径和必要最小运行证据，不重复整套Checker、不直接合main。必须fresh查label/head，若变更按协议处理。source`f5b411fc`、class E/reinforced、repair0/2，contract SHA256 `0bf2cf129d11b44206e04dd3e1f27860ca3e9f15657b9305ebad2c2016058a3f`、allowlist `907854942229ffe7fdc389ff884a702ea55b52448909b6188f8ee38fd4152452`。这是隔离可读示例与验证回执，不是主线consumer前置。

本轮PM04/PM17均Zcode none：必需provider/凭据/事务一致性不可投递，既有Reference补证据不触发#287新增ID。其他Reserve仅在正常工作自然判断，不专门找活、逐项申请或等待。固定外部启动提示唯一引用ZCODE_COLLABORATION“启动独立Zcode执行端”，不得临时另写。

## 后继与保全

实现估算按原534 Functions/1571点分母：186项/497点+C10-F06一项/五点=187项/502点（32.0%）。PM04 F12/F18补强不重复加计。这是可定位实现估算，不是逐合同终验或端到端完成率，不重扫全仓。

后继中心主线：C10编辑service、HTTP/app装配与Profile真实来源；PM03→PM01同源API配置写入；PM07/08 revision/Bundle/Apply和中心实际运行确认；PM10同次compiled artifact的策略/资格及执行。不要把已交付事务读取、同次冻结/投影、C10-F06再次列为缺失，也不把内部service视为网页或部署完成。下轮先安排PM06接回#291，再依fresh current/catalog/调用链选择最小主线任务，不盲复六级stack。

跨owner文档余项：PM04 README在#1266发布时写的“PM17尚待#1263/#1264消费”现已过时，下一owning PM04应按#1264替换；PM17已同步自身current，Supervisor更新ARCHITECTURE/STATUS但未越权改PM04。准确位置在PM04 README“当前状态”及“PM17同事务消费示例”。

没有新产品裁决待用户回答；普通技术先实际查适用Reference源码后按已接受合同自主选择，真实关键产品取舍/范围冲突/未授权业务删除才问用户。新跨PM冲突才短Reviewer，不重复#1249选题、F21/F22/F04/F01验收。

共享/work/xui HEAD`06ccb0e33bb68a2cf5fcdfdeac04c97fa290f238`、dirty文档及index SHA256`8c6c628edb422e7def8afdbeef0d627773da75e03ae03cd5a33a27bd2804dd5e`保全，禁止reset/clean/checkout/merge/rebase覆盖。原c002 ref`codex/supervisor-raw-patch-handoff-1229`=`9dbd7b90b31ac4406ea44be030233511b4fd7ce5`、完整归档`/home/capi/.codex/task-artifacts/xui-supervisor-recovery-20260913-01a09a65/predecessor-c002-full-tree-9dbd7b90.tar.gz` SHA256`bd95cc318b8519675f2750e7f2228452c16f3d42e7725396116e46128cfe2e66`继续保全。c002缺失来源未核实，不重建，不推断其他历史资源清理主体。

`/tmp/xui-pm17-f21-preservation`及`refs/pm17-preserve/pr-*`保持：旧#197/#201已保全关闭，原分支因后继base暂停；#209→#211→#213→#215独有提交仍open，不能随PM临时树清理、rebase/delete或盲复。PM04历史#199/#221等stack也未处置；本轮不扩成历史清理工程。历任指定ref/归档/worktree均保留。本轮材料`/home/capi/.codex/task-artifacts/xui-supervisor-01a09b40`。

## 手动接替

本轮不创建继任、不自行归档本任务。用户手动启动下一任务后，继任fresh核验origin/main、#1261/#1260终态与两PM最终生命周期，向本Supervisor短确认后归档本任务，不等待前任回复。直接替换current中的本轮冻结/待交接文字，不堆顶部。正式Supervisor/Reviewer/PM Astra medium，Worker Luna max；核验自有用户环境、真实full-access/never和assigned cwd。最多5活动正式任务、2PM各1Worker。按需create_thread已授权；创建失败且无任何回复立即停止创建，只读原请求，不重试另建；clientThreadId必须核验materialized。

每份正式启动提示必须写唯一链、Role route、权属current、允许路径、阶段性文档维护及索引/历史责任、需要展开的历史对象和冲突链。Supervisor轻量管理PM/Reviewer和全局状态，不读取/管理Worker工作，不实现/终验/返修/合并产品。持续履职，主动监控上下文污染与多轮通信后的职责漂移，开始影响理解时冻结新Function，允许已派PM自然完成并等待全部最终返回，再fresh持久化并交接；本轮必须遵守用户手动接续的最新停止指令。

## 完整可复制提示词

```text
你是新的正式 XUI Supervisor，用户手动接续 01a09b40-cf12-7fe0-bab8-0e2f940c572d。上轮已按“本轮结束后停止，下轮手动处理”收口，没有待返回 PM/Worker；该停止要求只约束上轮。现在从你实际 assigned 工作树的 docs/README.md 走唯一启动链，全文读 docs/core/SUPERVISOR_HANDOFF_2026-09-14_COMPILE_PREVIEW.md，理解 DELIVERY/GITHUB/ZCODE_COLLABORATION，按相关性读 PRODUCT/ARCHITECTURE、PM04/PM17 current与精确catalog，不重扫全仓或重新终验已交付产品。

先fresh核验main/origin/main、文档PR #1261/Issue #1260终态、正式Role/branch/worktree和保全资源。上轮产品main为b4c8467bf864ba8fa1ef784dcfd0961a6509685e；最终文档基线以#1261实际merge为准。PM04 #1266已合并be7189c6，交付同一*sql.Tx的GetTx/ListBindingsByNodeTx；PM17 C10-F06 #1264已合并b4c8467b，交付Draft纯读与CompilePreview(ctx,nodeID)，真实同次冻结→BuildNodeIR→CompileNode。验收/final/merge产品一致及全部Role归档证据在交接。不恢复旧Role；完成接管后向前任短确认并归档，再继续工作，不等待前任回复。直接替换current中的本轮停止/待手动接续描述，不堆顶部。

优先处理已返回的Zcode #291 / PR #1265：fixed head c19fa351e3810b0a5c87a66cae19f5bf245c2063，target zcode/docs-mirror，class E/reinforced，7个文件仅zcode_docs/artifacts/ZSB-R06/。它尚未经过PM06独立验收，Zcode双Checker PASS不等于Codex验收。fresh查公开label/head/冻结合同后，在可用PM槽位创建新正式PM06接回；纯验收不创建Worker，真实返修才由PM创建。它不阻塞产品主线。用户明确不希望每次提醒：Supervisor在等待PM的正常监控轮次也主动查返回队列，并负责安排验收/交接，不把用户提醒当触发条件。不声称有后台实时唤醒；固定外部启动提示只引用ZCODE_COLLABORATION，不能另写版本或尝试唤醒Zcode。

其后按fresh依赖选择最小主线任务：C10编辑service、HTTP/app装配、Profile真实来源、PM03→PM01同源Agent API写入、PM07/08 Push/Apply及中心运行确认、PM10策略/资格与执行仍有缺口。不要重复F21/F22/F04/F01/F06。PM04 README仍有#1266发布时“PM17待消费”的跨领域旧说明，给下一owning PM04按#1264更新，不越权改产品。当前实现估算187/534项、502/1571点32.0%，不是逐合同终验或端到端完成率，不重扫计数。

Supervisor只管理PM/Reviewer、用户裁决、全局状态与文档路由，不管理/读取Worker工作，不实现/终验/返修/合并产品。正式Supervisor/Reviewer/PM Astra medium，Worker Luna max；核验当前Linux用户自有HOME/CODEX_HOME/config/auth ownership、sudo、真实full-access/never与assigned cwd，不输出密钥。最多5活动正式任务、最多2PM各1Worker。按需create_thread已授权；创建失败且无任何回复立即停止创建，只读原请求，不重试另建；clientThreadId必须核验materialized。每份提示写清唯一链、Role route、权属current、允许路径、阶段性文档/索引责任、需展开历史对象与冲突链。普通实现先查实际Reference，只有关键产品取舍、范围冲突或未授权业务删除问用户。

保全共享/work/xui HEAD06ccb0e33bb68a2cf5fcdfdeac04c97fa290f238、dirty文档和index SHA256 8c6c628edb422e7def8afdbeef0d627773da75e03ae03cd5a33a27bd2804dd5e，禁止reset/clean/checkout/merge/rebase覆盖。原c002 ref/完整归档、历任指定资源、/tmp/xui-pm17-f21-preservation和refs/pm17-preserve/pr-*均保留；#197/#201关闭但旧base暂停保全，#209→211→213→215仍open且独有提交未处置，不盲复/rebase/delete。详细hash和来源见交接，目录缺失不推断清理主体。

持续履职并主动检查上下文污染和多轮PM通信后的职责漂移；开始影响理解时冻结新Function，让已派PM自然完成并等全部最终返回，fresh持久化后交接。无需用户逐项派遣；遵守用户本轮新的明确停止指令。
```
