# 同 ID 凭据更新后的 SSH 连接失效（#2003）

## 执行关系与启动

冻结 v1，2026-10-11；产品基线 `f8e68314aa53a4a82b9cebef89139123f875fea8`。唯一任务 [#2003](https://github.com/wcyws/xui/issues/2003)，永久 [tracking #38](https://github.com/wcyws/xui/issues/38)，唯一产品分支 `codex/pm02-credential-invalidation`、一个产品 PR。Integrating `PM02-2003` 直属稳定 `SUPERVISOR`；PM assigned `/work/xui/.worktrees/pm02-credential-invalidation`，thread `01a12930-c5e3-7da2-a47a-5835846d223a`，实际 Sol/max、never/full。

唯一正式 `WORKER-PM02-2003` 直属 PM02-2003；PM 提交推送本合同后分配 `/work/xui/.worktrees/worker-pm02-credential-invalidation-2003`，detached 于合同提交。初始 `gpt-6.1-sol/high`、never/full、自有 capi：Get/Encode/Update、List 和 generation leaf 已核清，主要难点是有界同步来源与生命周期接线；默认档适用。实际启动 ID/turn/config 和唯一 create request/result 取 Issue/消息箱及 PM `.local/credential-invalidation/`，不预写已启动。确有判断难点由 PM 按 [DELIVERY](../../../core/DELIVERY.md#role-模型与-session-生命周期)在原自然新 turn 升档。

从本人 assigned [docs/README](../../../README.md) 唯一链完整读 USER_REQUIREMENTS、DELIVERY，以本文件为 Worker route；首次核本人非空 thread/turn、model/effort/never/full、uid/HOME/CODEX_HOME/auth/socket owner/mode/sudo、cwd/detached/HEAD 与允许路径，核 global/cwd archived/unarchived 完整持久分页，记录自身 `.local/credential-invalidation/intake/` 并 `report --kind status` 给直接 PM。通信唯一入口 `/work/xui/tools/role-mailbox/role-mailbox`，共享 venv/消息箱 `/work/xui/.local/role-mailbox/{venv,state.sqlite3}`；[通信](../../../core/CODEX_ROLE_WORKFLOW.md#通信等待与续跑)和 [GITHUB](../../../core/GITHUB.md)按动作读。Worker不使用辅助 agent，不管理/等待 Zcode；普通技术自主，关键业务/越权/未授权删除沿 Worker→PM→SUPERVISOR。

实现前完整读本合同和 [PM02 current](../README.md#当前领域合同)、[PM00 Node SSH 装配](../../PM00/README.md#node-ssh信任装配-1817)、[PM03 current/pool](../../PM03/README.md#当前状态)。PRODUCT 取产品定义/Controller运行、中心保存/节点应用、身份/A-B、Node修改、非目标/不可违反边界；ARCHITECTURE取总体框架/Controller生命周期/共享内核/垂直领域/依赖方向。由 [catalog](../../../catalog/README.md)定位完整 C04-F02、C00-F08、C01-F10、C05-F03、C02-F74及直接 Get/Update/Encode/Mask/ResolveAuth/GetConnection 合同和原凭据 HTTP 输入。源码实读原 updater、NodeRepo.List、CredentialRepo.Update、codec/view/auth、BuildController/StartController、router/credential handler、shared manager/dial/正常Run。原 [C04-F02说明](c04-f02-update-credential-117.md)只复用更新链，旧“Mask无id”失效；[node-onboarding](node-onboarding.md#4-同源信任旧数据并发与旧连接)只取现 pool/trust/进程边界，不重跑已交 Bootstrap/Web/旧安全矩阵。

## 唯一结果与行为合同

原 `PATCH /api/v1/credentials/{id}` 成功保存同 ID 认证材料 → PM02 同步变更来源及当前 Node 映射 → C00-F08 本 Controller 真实绑定 → 原 shared C05-F03 逐 Node 失效 → 后续正常 SSH consumer 通过原持久 AuthResolver 以新认证建立连接。事件、mock callback、Close leaf 或 SSHTest 更新后成功都不能单独代表完成。无获准未完成债；本任以整条结果、独立亲验、同 PR 文档、Issue/tracking 与 Worker/Git/必要资源收口为结束点。

- **更新来源**：保留旧 `NewCredentialUpdater(repository, codec)` 独立调用方式；production root 注入本 Controller 的窄 PM02 来源。原 exact ID、presence merge、可选 Encode、仓储实际返回实体及唯一 Mask 顺序保持。name-only、显式相同 type/username及无认证变化不发布；type/username 实际变化，或显式非空 secret 成功保存时发布。显式 secret 即使文本相同也发布，不为比较新增解密/秘密副本。Get/Encode/Update失败不发布、不查询映射、不关闭，原 cause/安全诊断及 zero view 保持。
- **查询时点与同步范围**：仓储 Update 成功提交之后、成功返回 view 之前，PM02 来源以原请求 context 一次 `NodeRepo.List(ctx, NodeFilter{})` 查询当时已持久 Node；只选择 `node.CredentialID == updated.ID`，保真实返回顺序和 exact NodeID。来源/通知只携必要非秘密身份（credential/node IDs），不携 username/plaintext/ciphertext/完整实体。绑定已解除后后续通知不再查询/调用旧 callback；无关联是空集合。不能从更新前快照或缓存猜关系，不新增查询/表/过滤器。
- **已提交失败边界**：映射失败如实 warning（阶段 list_nodes）；不声称已完成失效、不回滚或将已提交凭据报为保存失败。每个关联 Node 均调用原 CloseConnection，一项 close error 不阻止其余调用；聚合真实 cause 返回到来源并记录安全 warning（阶段 close_connection、opaque IDs）。最终 HTTP仍返回 exact committed 四字段 view。原请求若提交后取消而 List 失败，同属已提交但未完成失效的可观测边界；不换 context兜底、不建全池清理/补偿/outbox/重放。同步 callback 在 PATCH成功返回前完成；不制造跨请求、多进程强原子性。
- **注册与解除**：PM02 来源是本 Controller 的窄通知对象；C00-F08只把该来源注册到同一个既有 manager，返回解除该实际绑定的函数。每个 Controller只建立一次本题绑定，核心接线不依赖 optional polling。BuildController在可能失败的构建步骤完成后注册，失败构建不遗留监听/资源；不启动SSH。Controller保留该解除函数；StartController退出/原失败返回均在原HTTP排空、取消/Dispatcher排空之后，解除绑定再关闭该 shared manager，caller随后关DB。解除后的新更新不调用旧pool，已经执行的callback沿原调用完成；不引入全局常驻监听或新锁链。
- **generation与远端命令**：复用原 CloseConnection 的先evict、无cache也generation++、锁外Close、late dial禁止publish、失败不回池。已经借出的远端命令不声称被撤销，unknown不重放。原Node PATCH/显式SSH test/信任确认、pool消费者、polling/Dispatcher顺序保持。
- **安全与状态**：CredentialView仍恰为 `id/name/type/updated_at`，原 name/type/username/secret 输入、null/absent与 UTF-8 secret 语义不改。只目标credential原允许字段/UpdatedAt变化；其他凭据、全部Node metadata及host trust/key/confirmed/version/first_seen_at、Draft/immutable Revision/applied、Client/Binding、独立A-B/账本/水位、Task/snapshot/template保持。认证变化不改host trust，不自动SSH test/confirm/安装/Core/Compile/Push。后续正常consumer明确或既有正常调用才连SSH。

普通实现方法由Worker选择；满足以上单来源/方向/失败边界即可，不建通用event bus、新pool/cache、队列、重试或fallback，不新增Web或删除业务代码。当前永久ownership保持 PM02来源/映射、PM00接线/Controller生命周期、PM03共享pool。

## Reference：各自本人读取

固定 clean [1Panel e7ef35740ccd5ea026e091ee15168a2ba35ab923](https://github.com/1Panel-dev/1Panel/tree/e7ef35740ccd5ea026e091ee15168a2ba35ab923)，共享只读 `/work/xui/reference_projects/1panel-20260912`。PM已本人读 `agent/app/service/host.go` TestLocalConn/Update，及 `agent/utils/ssh/ssh.go` 全文；Worker也须本人核commit/clean并实读该范围，在交付给出文件hash与采用/拒绝依据。可使用该单目录 `git -c safe.directory=...`，不改全局配置或参考源码。

采用从当前已保存认证构造新SSH client，持久更新与关闭旧连接分离；拒绝 InsecureIgnoreHostKey、秘密回读、默认timeout、IPv6推测和新通信拓扑。XUI原加密/安全view/host-trust优先，不复制外部代码。上级阅读回执不能代替本人源码阅读。

## 单写者、允许路径与文档落点

Worker最多以下13个 tracked 路径，未用不制造变更：

1. `internal/controller/credentials/update.go`
2. `internal/controller/credentials/update_test.go`
3. `internal/controller/credentials/change_events.go`（新）
4. `internal/controller/credentials/change_events_test.go`（新）
5. `internal/controller/app/credential_invalidation.go`（新）
6. `internal/controller/app/credential_invalidation_test.go`（新）
7. `internal/controller/app/credential_invalidation_integration_test.go`（新）
8. `internal/controller/app/controller.go`
9. `internal/controller/app/controller_test.go`
10. `internal/controller/app/start_controller.go`
11. `internal/controller/app/start_controller_test.go`
12. `internal/controller/httpapi/credentials/handler_test.go`（仅本题原wire保持）
13. 本文件（Worker仅在下方交付记录写实际实现/材料/结果/限制；行为合同由PM单写）

各自 assigned `.local/credential-invalidation/`只放本题必要输入/oracle/proof source/运行结果/缓存。额外必要tracked路径或责任变化给PM具体影响，由原链处理后落回合同，不凭物理权限扩范围。NodeRepo/SSH manager业务、schema/migration、Web/package/go.mod/依赖不修改；不删除业务、安全诊断或兼容调用。

本文是本题行为/验收唯一落点；现有 C04-F02说明保留原更新链并修正过时view/新增来源，node-onboarding只替换“同ID失效尚未闭合”的当前缺口，旧1817实现和证据边界保留。PM单写：PM02 README/C04-F02说明/node-onboarding、PM03 README、PM00 README、STATUS、ARCHITECTURE、DELIVERY_STAGES、API_COMMANDS、active_function_ownership.csv、FUNCTION_CONTRACTS.md、active_call_edges.csv，共12个current/catalog路径，同产品PR。PM02 current原位替换旧1817活动指派，STATUS当前协调/保全段及其他能力保持；不能称完整Node CRUD/凭据编辑UI完成。

catalog仅 C00-F08 responsibility/input/output/state_contract/debug_event/test/paths/active_worker_task 八格、C04-F02同八格及calls九格、C01-F10 called_by_or_actor一格、C05-F03 state_contract/debug_event/test三格、C02-F74同三格，最多24cells；唯一新增C04-F02→C01-F10，双方calls/caller同步。534身份/owner/points/name/其他cells、529其他MD块和其余raw字节保全；五块MD同CSV全文且含Paths/Worker task，缺失项只补CSV当前原值。Worker只交精确缺口，PM独立完整读正文及引用、原位整理并验收。

## 随交材料与 PM 亲验

薄扩现Go app/SQLite/HTTP/本地SSH设施，主要材料落允许的 integration test，不新建生产实验室。随交源码、准确命令、前提、input/oracle/result路径和所有断言的证明范围。真实链与fixture测试分开标明，不以PASS文本/compile代替生产证据。

关键integration test支持测试专用 `XUI_CREDENTIAL_INVALIDATION_TEST_INPUT` JSON文件：`literal`为本次新对象/认证literal前缀，`secret_key_base64`为fresh32-byte key，`run_dir`为本人授权`.local/credential-invalidation/`内结果目录。未提供文件时用普通独立测试fixture；这不是生产配置项。输入/DB/key/原始snapshot留0600，不输出秘密；只输出阶段、计数、非秘密身份或hash。PM在亲验前自己生成不同literal/freshkey及运行目录，读完整源码/输入/预先oracle后执行同入口。

最小证明：

- 正常 `BuildController`/`BuildRouter`、真实迁移SQLite/codec和受控真实SSH握手；两个Node共用目标credential，另一个不同credential。原正常shared Run（或原traffic GET）预热并证明cache hit；host key经原真实provider首次建立。原HTTP PATCH显式secret成功后，在同Controller无手动清pool下两个旧连接失效，随后正常consumer各新认证成功，另一Node仍复用旧连接；可观测authenticated次数/旧连接关闭与新认证，而非只mock回调。
- name-only及相同type/username保cache；真实SQLite保存失败保原认证/cache/安全错误；空关联与exact映射、一个close失败仍处理全部、提交后映射失败保saved view与cause，用最薄fixture补关键顺序。原四字段view及code/request_id不泄secret。
- 解除及正常/失败退出后callback/pool生命周期正确；用本题事件与受控真实late dial证明原generation边界确被调用，不重跑未变化leaf全部矩阵。
- PATCH前完整各表/schema oracle，允许变化仅目标credential原mutable字段/UpdatedAt，其ID/CreatedAt保持；全部Node/trust与其他凭据完全不变。复用现fixture给独立Draft/Revision/applied、Client/Binding、A-B/账本/水位、Task/snapshot/template有意义的既存值并比较，不测旧业务流程或用SQL预置更新后结果。后续consumer读取不产生独立业务写入。

Worker运行相关credential/update、来源/接线/收尾和真实链测试及Controller编译，gofmt/diff/13路径检查即可；无Web变化不重跑前端或全仓/历史矩阵。首次真实集成后按 [checkpoint](../../../core/DELIVERY.md#能力检查点)报PM，继续完整结果。缺必要材料或实际前提不符，交原未accepted Worker补齐；PM不先accepted后长期自己开发证明。

Worker固定提交及本人的必要proof source/input/oracle/result manifest交PM；收完本人临时进程与必要记录后才delivered，立即自然final。PM独立读fixed diff/真实provider/每份proof source输入断言，亲跑新literal/freshDBkey关键链，完整读修改后的current/catalog，在同产品PR验收merge，关闭2003/同步永久38，核Worker最新自然final/completed/error=null、accepted/精确archive，必要source→stable bytes-hash及任务树/Git/资源闭合后才给Supervisor delivered。PM clean assigned/已合branch及必要材料留Supervisor最终收口。

## Worker 交付记录

唯一 WORKER-PM02-2003 已完成本人实现与可运行材料，固定最终提交 `570c9128094727272ed75015282330f1c8990446`并自然final/completed/error=null；PM本人独立亲验结果见下节，产品/Git与accepted/archive精确终态取原Issue/消息箱。源码固定 `102e3c62315b0e28161c430528a6c47a688db97a`；本人 fetch/read PM 文档 `af2b2ba02f48bfa65ba4a15ac33c9c9e189dda80` 的完整指定 current/API/五 Function 正文及精确 diff，代码先提交后在原 detached 集成至 `ce03a505182a6b1319cfd11cdb37c5e38a01ba61`，原冻结行为 SHA256 `b3a6946b95ec587f4ac1865311edb1e19ff6bec142e78524ef1ad80eec6ddf46` 未改；无新 branch/PR/push、辅助 agent 或业务删除。

实现闭环：旧 NewCredentialUpdater 保持，production 使用 WithChanges 注入单 Controller 的 PM02 ChangeEvents；实际 kind/username 变化或显式 secret 保存成功后，原 context 一次 NodeRepo.List 做 exact CredentialID/返回顺序映射，C00-F08 绑定同一既有 manager 并逐 Node CloseConnection/聚合 cause。提交后 List/close 失败返回原 committed Mask 四字段，安全 warning 保真实 cause；不回滚/重试/另建 pool。Build 的可失败步骤之后绑定一次；Start 的 HTTP 返回、取消与 Dispatcher 排空之后解除，继而关 manager，DB 仍 caller 持有。只改本人授权10个源码/测试路径；未用 controller_test/handler_test 不制造变更，本交付段为第11个 Worker tracked 路径。

本人 intake 在 assigned `.local/credential-invalidation/intake/`：真实 thread `01a1293a-43a7-7721-aec3-de6424e6c895`、非空 turn `01a1293a-4497-7423-aa04-61f62557c0bb`、live Sol/high 与本人原 turn_context never/full；uid1002、自有 capi HOME/CODEX_HOME、auth0600及 sudo uid0。socket symlink lstat0777 与实际 target socket/capi/uid1002/0600 分开本人 os.stat 取证，已更正并回执 PM 指令。global 未归档1页4项/归档8页750项，cwd 未归档1页1项/归档1页0项，全部 nextCursor=null，本人 non-ephemeral/paginated。版本理解与实际集成回执见 understanding.md/current-sync.md；原 Issue2003/38 与 fetch 事实随 intake 保留，旧资源不调查。

本人 Reference：clean只读 1Panel `e7ef35740ccd5ea026e091ee15168a2ba35ab923`，实读 host.go TestLocalConn/Update、ssh.go全文；hash分别 `d3b3a7e8ae23f3ca47bf2f0769dd6ddad449da48c5b95a5b37cc342f6158fd29` / `16511236b65be617c160786f57d39a3fb9eb32c8e7f97de4bbd9390b569dcd4c`。采用持久认证构造新 client及 save/close分离；拒绝 InsecureIgnoreHostKey/秘密回读/默认timeout/IPv6推测/新拓扑，无生产代码复制。reference.json及必要参考源码快照随交。

完整可运行命令/前提/证明范围在 assigned `.local/credential-invalidation/proof/run.md`；主要固定 proof source为 [credential_invalidation_integration_test.go](../../../../internal/controller/app/credential_invalidation_integration_test.go)，source-manifest.json保留全部实际源码和所复用的 app all-table snapshot/draft fixture/直接 provider hashes。`proof/make_input.py`支持 PM 自己指定不同 literal、新 run_dir并生成 fresh32-byte key；测试专用 XUI_CREDENTIAL_INVALIDATION_TEST_INPUT，无生产配置项。input/key/DB/raw snapshots0600，源码不输出秘密。

本人新输入首次真实结果 `proof/worker-live/` 已以 checkpoint 消息1107报 PM；固定代码的另一本人新 literal/freshkey 结果 `proof/worker-fixed/` 及 worker-fixed.log通过。两次均原 Build/StartController/Router→PATCH→实际 SQLite/codec→同 manager 正常 Run与受控真实 SSH；两个共享credential Node预热auth计数1/1，成功更新后2/2且旧连接各关闭，另一个不同credential Node始终auth1。name-only/null/same type/username及真实 SQLite abort保存失败保cache；显式相同secret仍失效。真实认证中事件进入原无cache generation，late dial得到CONFLICT/publish并关闭、零命令，之后新认证；最终auth4/3/1。没有 SSHTest、自行清pool、替换manager/Controller或自动远端动作。

每次先写 input/oracle，再建 DB/SSH；PATCH前全15表+完整schema snapshot，后续逐阶段只允许目标credential原mutable字段/UpdatedAt，其ID/CreatedAt、其他凭据、所有Node/trust/key/version/first_seen与独立状态完全保持。Client/Binding/Draft/immutable Revision/applied、非零独立 A/B/history/cycle/watermark、旧unknown Task/snapshot/template均为有意义的预存输入；手工 frozen compiled carrier/applied marker仅证明保全，不代表 Compile/Apply运行。真实 SQLite/SSH链与 fixture来源/关闭错误证明在run.md和源码注释分列。

`proof/focused-final.log`通过 credential/update/source、app接线/正常退出/HTTP失败/原恢复失败、原credential HTTP输入/四字段/common code/request_id检查。真实commit后原context取消→原Node List失败仍保saved view，warning errors.Is(context.Canceled)；fixture exact mapping/空关联/一项close失败继续及全部cause/解除后零List，已进入callback正常完成。原Dispatcher/TaskRunner/SQLite终态写完才解除的独立测试 `proof/dispatcher-drain.log`通过。Controller Go编译 `proof/controller-build-final.log`通过；仅编译，不将fresh SPA marker二进制当网页运行证明。gofmt/diff/13路径核通过，不重跑前端或旧历史矩阵。

必要 source/input/预先oracle/result/准确命令/Reference与资源核对由delivery-manifest.json及delivery.md进入，已由PM逐份hash核验并复制必要原件至PM assigned `.local/credential-invalidation/stable/worker/`，source→stable原字节/hash一致。117份4911512bytes包含完整源码/输入/DB/oracle/结果/命令与原manifest；唯一编译marker binary为可再生输出，不作为生产网页证明/必要保全，原hash/日志保留，checkout/cache不打包。全部本人临时HTTP/SSH/测试执行已退出，manager关闭/caller DB可用后由test关闭、无残留WAL/SHM或本人测试进程。PM负责12 current/catalog复核、同产品PR合并和Issue/tracking/accepted精确archive/任务树收口，精确结果只落原Issue/消息箱。已交2001/旧accepted、1498/STATUS保全十heads/c002/PM17/old-stack/native/managed/role-probe/shared.local、两历史accepted未确认和paused保持，不reconcile/重发/越级调查。

## PM 独立验收与交付

PM本人完整读fixed diff、新来源/接线/全部proof source，以及原Get/Update/NodeRepo.List/Mask/ResolveAuth/codec/manager/Dial/Run/原HTTP/router和所用all-table/Document fixture；43份固定源码快照与本人checkout同字节。Worker必要117份材料全hash验证，实际current版本取得/集成、最新natural final/completed/error=null均已实核。验收未委托上级或辅助agent。

2026-10-11本人于原assigned `6de43894`集成实现，以不同新literal/fresh32-byte key和独立run_dir亲跑 `TestCredentialInvalidationProduction`，先准备自身input/oracle；原正常BuildController/StartController/BuildRouter的HTTP PATCH→真实迁移SQLite/AES→原同manager普通Run/受控真实SSH通过。预热1/1/1；成功secret更新后2/2/1、两个目标旧连接各close1，另Node保持原cache。name-only/相同type-username/null secret与真实SQLite保存失败保cache；显式same secret失效，之后事件在无cache实际认证中递增原generation，旧dial CONFLICT/publish、零命令并关闭，后续新auth4/3/1；解除后新保存不再调用旧pool，HTTP/Dispatcher收尾后manager关闭且caller DB仍可用。

本人独立解读完整before/逐阶段snapshot与HTTP/result，并按原presence逐请求对照：name-only仅name/time可变，后续secret阶段仅ciphertext/time可变；目标ID/CreatedAt保持。全部15表均含非零既存输入，完整16项schema对象及所有其他credential/Node/trust/独立Draft/revision/applied、Client/Binding、A-B/账本水位、Task/snapshot/template保持。SQLite integrity为ok、无残留trigger；四字段view/request_id/错误code保持，输入/key/DB/raw snapshots0600且不输出秘密。预存frozen/applied仅保全输入，不作Compile/Apply声明。

本人命令（cwd为PM assigned，Go1.25.0，无新增依赖）：

```sh
GOCACHE=$PWD/.local/credential-invalidation/cache XUI_CREDENTIAL_INVALIDATION_TEST_INPUT=$PWD/.local/credential-invalidation/pm-proof/input.json /usr/local/go/bin/go test -count=1 -timeout=60s -run '^TestCredentialInvalidationProduction$' -v ./internal/controller/app
GOCACHE=$PWD/.local/credential-invalidation/cache /usr/local/go/bin/go test -count=1 -timeout=60s -v ./internal/controller/credentials ./internal/controller/app ./internal/controller/httpapi/credentials -run 'TestCredentialUpdater|TestChangeEvents|TestWireCredentialInvalidation|TestCredentialInvalidation|TestBuildController$|TestStartController|TestHandleUpdateCredential'
GOCACHE=$PWD/.local/credential-invalidation/cache /usr/local/go/bin/go build -o .local/credential-invalidation/pm-proof/xpanel-controller ./cmd/xpanel-controller
python3 .local/credential-invalidation/pm-proof/check_result.py
python3 .local/credential-invalidation/catalog/audit_documents.py
git diff --check
```

关键链exit0；相关三包25个top-level focused通过、0FAIL/0SKIP，source exact/context/空关联/提交失败/close继续、真实commit后List取消cause、正常/HTTP失败/恢复失败及原Dispatcher终态排空后解除均覆盖，Controller编译exit0。本人最初shell无go PATH，改用已装`/usr/local/go/bin/go`后执行上述真实命令，不增加依赖或更改全局配置；无Web修改不重跑前端/旧accepted矩阵。结果在PM `.local/credential-invalidation/pm-proof/{input,oracle,independent-result-audit}.json`、`run/`及`logs/`；stable材料和source→stable核对由 `.local/credential-invalidation/stable/worker-source-stable-manifest.json`进入，待Supervisor收口本PM clean assigned后仍沿原manifest核必要原件。

本题12个current/catalog已完整相关复读并原位替换同ID失效缺口/旧错误投影；24许可cells、五完整MD块与CSV一致、仅C04-F02→C01-F10新边，534身份/owner/points/name、529其他MD块、原949edges及其余raw保持；STATUS协调/保全原文和旧1817/2001有效证据保持。实际产品合并、Issue2003关闭/永久38同步、Worker独立accepted/精确archive及tree/Git资源尾项以原Issue终包为准，无已获准未完成产品债。
