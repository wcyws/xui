# 中心 REALITY 配对生成与既有入站表单 — #1892

合同 v1，源基线 `dc0fc38717bbb6aefe078334af21d801683b5597`。integrating PM `PM06-1892` 直属稳定 Role `SUPERVISOR`；唯一 Worker `WORKER-PM06-1892` 直属本 PM。任务 [#1892](https://github.com/wcyws/xui/issues/1892)，tracking [#298](https://github.com/wcyws/xui/issues/298)。本任 Supervisor 正式采用、有限周期及跨层单写授权以该 Issue 正文和 `/work/xui/.local/supervisor-reality-keypair-20261005/assignment.md` 为准，SHA256 `667ec858793b8cbdb8497498702736ed000e08c8edf615fe93377be1c95270b4`；旧候选评论/Reviewer报告不构成续任或派工许可。

PM assigned `/work/xui/.worktrees/pm06-reality-keypair-form-1892`，唯一产品 branch `codex/pm06-reality-keypair-form-1892` / 一个 PR。Worker assigned `/work/xui/.worktrees/worker-pm06-reality-keypair-form-1892`，由 PM 从包含本合同的提交分配 **detached** 树并返回连续 commits，不另建产品 branch/PR。冻结提交、实际 thread/非空 turn/持久列表与启动回执记录在 #1892 和 PM `.local/pm06-1892/worker-create-result.json`，未创建时不预写活动事实。

Worker 初始选择 `gpt-6.1-sol/xhigh`、never/full：算法本身明确，新增 HTTP、异步表单失效隔离及可复现的真实配对应用链需共同实现和判断，选默认以上一档完成同一内聚结果。PM 当前 `gpt-6.1-sol/max`。使用 capi 自有 HOME/CODEX_HOME/认证/现有服务，sudo 提供 root 能力；不用辅助 agent。

本轮新增限制的[用户原文](../../../archive/2026-10-05_USER_PM_RETURN_MANUAL_HANDOFF.md)是“PM返回写好手动交接提示词, 停止新增”。#1892 及唯一 Worker 的必要创建、返修、亲验、合并与子链/资源收口继续；不新增能力目标、额外 PM/Reviewer 或自动 Supervisor 继任，不用 pause 阻断正常回归。PM 完整返回后，由 Supervisor 完成其必要核验收口并提供手动交接提示词。未完整完成的安全返回用 decision 交清剩余项，不冒报 delivered/accept；此限制只约束本轮。

## 可验收结果与来源

中心显式生成一对匹配 X25519 key，经真实生产 HTTP/API client 填入当前仍有效的已有 VLESS/REALITY 表单 PrivateKey/PublicKey 编辑；用户原 Submit to local Draft、Save、同 SQLite 进程/新页面重开、Compile 和原网页显式 Push 使官方 Core 接受对应公钥客户端的新连接，不匹配公钥不能取得 VLESS 专属结果，原合法 Client 身份保持。完整结果、必要材料/文档、唯一 PR 和 Worker/Git/本题资源收口为本任结束点，无获准未完成债。

按 [docs/README 唯一链](../../../README.md)完整 USER_REQUIREMENTS/DELIVERY → 本 Worker route。完整本合同和 assignment；PM06 [README](../README.md)当前 #1892、[PLAN](../PLAN.md)、[Reference](../REFERENCE_NOTES.md#reality-配对生成)。PRODUCT 取产品定义/P0/高级配置与用户身份/中心保存与节点应用；CONFIG_FIELDS 取传输与安全分层；ARCHITECTURE 取总体框架/单一配置生成路径/依赖方向。完整 catalog C15-F05、C00-F04/C02-F01、C29-F04/F05，CSV 用 `utf-8-sig` 正常解析，与 FUNCTION_CONTRACTS 同文正文只读一次；C15-F04 完整 side-filter 合同见 [provider](C15-F04.md)。

原 [REALITY 表单](../../PM16/workers/inbound-reality-form.md)输入、Keep/Set/Unset、隐藏私钥、lossless 和失效状态，原 [Draft workspace](../../PM16/workers/draft-workspace-ui.md#完整消费行为)、API_COMMANDS Draft GET/PATCH/validate/compile，及 PM17 [Save](../../PM17/workers/c01-f22-save-draft.md#冻结-save-合同)、[Patch](../../PM17/workers/c10-f02-patch-draft.md#冻结接口与语义)、[CompileFrozen](../../PM17/workers/c10-f06-frozen-compilation.md#冻结范围)继续适用。本题对旧 #1889 的唯一新消费边界是下面的生成 HTTP 与两字段编辑；旧“无HTTP/无生成”只描述当时交付，不约束本题已授权扩展。旧任务/生命周期/运行矩阵不重开。

## C15-F05 配对 provider

新增 `security.KeyPair{PrivateKey string, PublicKey string}` 和 `GenerateRealityKeyPair() (KeyPair, error)`，无业务输入。中心用标准库 `crypto/rand` 取恰好32随机字节，按 Xray Reference 处理 `private[0] &= 248`、`private[31] &= 127`、`private[31] |= 64`，再用 `crypto/ecdh.X25519().NewPrivateKey` 派生匹配公钥。两值都是32字节的 `base64.RawURLEncoding`，43字符、无填充，不返回 Hash32。

随机源/派生失败返回零 KeyPair 并保 cause；必要的 unexported reader seam 可在同新文件内用 `io.ReadFull` 证明随机失败，不改全局随机源、不重试、不引入新依赖。错误/日志不含随机字节或 key 值。provider 不读 DB、不连接 SSH、不保存、编译、生成身份或 ShortID；原 renderer/validator 只读。

当前 [Basic VLESS Encryption #2174](../../PM16/workers/vless-encryption-generation.md)获准复用同一 C15-F05/HTTP：只把返回 private_key 按官方 X25519/native/600s 格式写入 decryption 待提交编辑，不保存 public twin；Submit/Save/Compile/Push仍分离。provider与原REALITY合同不变，#2174新随机主链的状态和证明只取其原任务，本节旧验收不扩大。

## 附属生成 HTTP 与实际装配

唯一入口 **bodyless `POST /api/v1/security/reality/keypair`**，无 Node、target、seed 或生成选项。handler 不解码或消费 body/query；没有请求 DTO/default/扫描。其他方法由现 ServeMux 保持405，API不落到SPA。使用现 `common.WriteAPIResultContext` 和原 request context/correlation：

```json
{"ok":true,"request_id":"<request id>","data":{"private_key":"<43-character key>","public_key":"<43-character key>"}}
```

HTTP200只表示生成。响应 `Cache-Control: no-store`；值不进入 URL、日志或公开证据。缺注入 generator 用现 `UNAVAILABLE`/503；真实生成失败用现 common `INTERNAL_ERROR`/500，`ok:false`、无配对数据，保 handler 返回的 cause/writer error。不得新增 common 错误码、日志 secret 或局部成功。

`httpapi/security` 定义最小函数 seam `RealityKeyPairGenerator func() (security.KeyPair,error)` 和 `NewRealityKeyPairHandler`。`httpapi.Services.RealityKeyPairGenerator` 由 `app.BuildController` 直接绑定真实 `security.GenerateRealityKeyPair`；BuildController 只注入，不在构建时生成。BuildRouter 注册该附属 handler，route count39→40。原 DB/Dispatcher/生命周期/Save/Compile/Push/common 不改；不额外造 Function ID、controller service 或资源。

Web `RealityKeyPair` DTO 使用 `private_key/public_key`；`ApiClient.generateRealityKeyPair(signal?: AbortSignal): Promise<Result<RealityKeyPair>>`。真实 REST 每次显式调用仅一次同源 bodyless POST，可传 signal；沿原 envelope/request_id/backend code/details，成功检查两项非空字符串，网络/畸形响应/aborted 返回现 Result 错误，不 throw 原值、不浏览器生成或派生。mock/unavailable 明确不可用，不生成 fixture key 或转成生产成功。

catalog 映射保永久 owner：C15-F05 附属 HTTP 的注册依赖为 C02-F01，实际表单调用为 C29-F05；C29-F04 仍调用 C29-F05。C00-F04 记录真实函数注入，不能称构建执行生成。只同步这些真实依赖及双方字段/edge，不添加虚构 HTTP Function 或编译器自动生成调用。

## 当前表单的 Generate 与失效语义

只有用户明确选择并打开当前 `protocol=vless/security.Kind=reality/Reality对象` 的有效表单，才能点击 **Generate REALITY key pair**。API 依赖通过现 XrayPage/ApiClient 边界传给本 editor；原 Node/API 更换已有 keyed lifecycle 保持。

生成开始不写任何编辑值或 local 文本。等待期间禁重复 Generate 和 Submit，保留 Cancel REALITY edit 与手动字段编辑；任一成员手动编辑使在途生成失效并取消其请求，继续用户编辑。只允许本表单当前请求完成；成功仅在原 `FieldEdits` 中将 PrivateKey/PublicKey 的 action 改为 Set、text 改为返回值，其他七字段及其未提交动作/文本、目标、其他对象/三组不变。私钥仍默认隐藏/密码输入，PublicKey 仍只存储，不成为服务端 wire。

失败保所有原编辑/目标/local，显示现 Result 的安全 code/request_id/错误，允许用户再显式生成；不自动重试。取消本表单沿原关闭语义保 local；关闭/目标切换/相关 inbounds 文本变化/任一原表单 Submit含no-op/Node/API变化/workspace pending/Save、重读、恢复均取消并失效旧请求。即使底层忽略 abort 后仍迟到成功/失败，也不得写新目标、清新请求状态或新错误。简单 lifetime/request guard 足够，不创建第二份配置或通用请求管理层。

成功生成尚未进入 local，原 **Submit REALITY to local Draft** 才沿 `submitRealityFields`/`editGroup('inbounds', text)` 写明确差异并清旧 validation/preview/Diff；原 **Save Draft** 才持久，Compile只读保存值，原显式Push才应用。手动 Keep/Set/Unset、逐行数组、不trim/seed、未编辑 presence/number token/顺序、取消/no-op与原 JSON/其他表单/history/restore/Diff均保持。

不自动Save/Compile/Push/SSH，不生成ShortID/扫描target，不新增/删除/复制/重排入站、不切Kind，不扩字段/出站/Profile/Bootstrap，不改身份/Binding/A-B/账本/历史；无业务代码/fallback/兼容删除授权。

## 精确单写路径

Worker 产品写入仅以下文件；新文件按原指派名字：

- `internal/xraymodel/security/reality_keypair.go`、`reality_keypair_test.go`；
- `internal/controller/httpapi/security/reality_keypair.go`、`reality_keypair_test.go`；
- `internal/controller/httpapi/router.go`、`router_test.go`；
- `internal/controller/app/controller.go`、`controller_test.go`，必要生产集成测试 `reality_keypair_integration_test.go`；
- `web/src/api/ApiClient.ts`、`types.ts`、`index.ts`、`restApiClient.ts`、`mockApiClient.ts`、`unavailableApiClient.ts`；
- `web/src/features/xray/InboundRealityEditor.tsx`、`realityFields.ts`；`web/src/pages/XrayPage.tsx`；
- `web/tests/restApiClient.contract.test.mjs`、`InboundRealityEditor.component.test.mjs`、`XrayPage.component.test.mjs`；
- `web/src/styles.css`仅本交互确需样式，`web/package.json`仅必要同风格测试注册，无新产品依赖/lockfile。

Worker 不写 tracked 文档；在自己 `.local/pm06-1892/` 交实现/Reference/验证与下述材料。PM 独占本 task、PM06 README/PLAN/REFERENCE_NOTES，以及 assignment 精确授权的 PM16 README/WEB/两个 consumer task、PM00 README、STATUS/ARCHITECTURE 与 catalog 五行/镜像/实际边/API导航。双方不同时写同一文件；产品与这些必要文档同唯一PR。范围外确需修改给PM具体路径/原因/影响，由PM沿原链处理。

## Worker 必须交的材料与 PM 亲验

所有本题 local 材料仅自有 assigned 树的 `.local/pm06-1892/`，普通 ignored Web/SPA staging产物可写并登记。Worker 完成时交：

- `verification.md`：真实实现链、Reference取舍、exact commits、命令/结果/限制；
- `proof/run.sh`：从当前产品 cwd 可运行的最短入口；`proof/production-proof_test.go` 与必要 Node/SSH helper、`proof/production-overlay.json`只承载本题测试入口/必要 system-manager隔离，不替换生产 provider/consumer。若复用现 test helper，应基于真实当前版本，不能以旧shadow helper误报生产接线；
- `browser/production-browser.mjs`及其仅本地必要package/lock；使用正常 `web/build-production.sh` 的 embedded SPA/真实 HTTP，不Vite演示、不拦截生成/Save/Push成功；
- `core/xray`及固定版本/来源/hash；`runs/<new-run>/`下新中心SQLite、NodeDB/config/target/浏览器/安全结果；`cache/`、`tmp/`存任务专有缓存，脚本只使用这些根。路径参数支持 PM 在自己同名目录亲跑；
- `resource-manifest.json`：本题全路径/type/size/hash、原symlink target/空目录、用途与进程关闭状态；原始private配置/DB只留本题私有材料，公开摘要排除private key。

可以只读定位 `/work/xui/.local/supervisor-reality-form-20261005/{pm-final/,resource-closeout-map.md}` 与其中明确tar映射，读取旧proof/browser**源码结构**以适配新的最小入口；旧PM树已移除。不得运行/改旧fixture、VM、共享缓存或Reference，不整体复制旧运行实例当新证据。全新准备 Node/SSH/Agent/target/原身份Binding/A-B；必要隔离/依赖安装自主完成，变更与用途记材料。

足够证明仅为本次新增行为：

1. provider32字节/Raw URL/clamp/匹配派生和一次随机失败零产物；HTTP200/envelope/no-store、缺seam503、生成失败500无key与cause、真实route/production函数注入。REST请求/Result及组件成功只改两字段、失败保编辑、取消/手改/目标/text/pending/Node/API失效与迟到隔离。受影响定向 tests、typecheck和正常production build；不新增覆盖率/全仓/旧矩阵。
2. 先证明最不确定的**真实生成 API→新配对→官方客户端实际可用**，再完善页面流程。正常 Controller embedded SPA/生产migrations/新SQLite：新表单真实API生成、其他编辑保持，Submit后原Save持久，同一DB进程/新页面重开Compile；保存两值，入站wire只含PrivateKey且无PublicKey。生成与Submit/Save/Compile期间原保存版本/Node应用及其他状态只按原操作改变，零隐式SSH/Apply，旧合法连接可新建，生成的新配对尚不能冒充已应用。
3. 一条原网页**显式Push**，按exact Task手动读到真实succeeded/applied，经真实SSH/SFTP/CLI/UDS/Agent/固定官方Core应用新生成PrivateKey。使用**本次API对应PublicKey**和原合法Client UUID启动全新官方客户端，取得VLESS专属marker；另用不匹配PublicKey、其余相同的全新客户端不能取得marker，普通fallback TLS成功不计隧道成功。不重跑旧SQL500/九字段/身份拒绝/旧TLS或协议矩阵，未变结论引用#1889；有新增疑点才定向补证。
4. 保存编译不隐式应用/失败与失效保输入；原身份Binding/A-B/账本历史/旧Bundle保持。prepared Node/target/TLS/原身份与本地marker最小Freedom规则、system-manager隔离如实披露，本题只解除预备key前提，不称Bootstrap、宿主systemd、公网target可靠性或完整出站已交。所有成功/失败run正常关闭，无在途写入；足够即交付。

PM独立读diff、生产provider/consumer与脚本输入/断言，然后从自身 `.local/pm06-1892/` **亲跑以上新能力关键路径**。缺约定材料或合同遗漏原位返修给同一未accepted Worker；不能先accept后由PM长期补证明工程。PM自己的单次探针修正可自主做。验收依据是亲验和判断，不是Worker PASS文本。

## 通信与完成边界

唯一入口 `/work/xui/tools/role-mailbox/role-mailbox --db /work/xui/.local/role-mailbox/state.sqlite3`；Worker标识 `WORKER-PM06-1892`、parent `PM06-1892`。RPC用项目venv/自有现有服务，全部Role取证经授权入口，不直读mailbox DB/全量会话/另建台账；按 [WORKFLOW通信](../../../core/CODEX_ROLE_WORKFLOW.md#通信等待与续跑)，重要提醒先attention，held即结束turn，逐条handle，accept另需独立验收。

Worker首次核assigned detached/冻结HEAD/allowlist、自有环境/实际配置/非空turn/持久列表后status给版本/理解/下一动作。首次真实集成checkpoint给PM，普通status静默；实现/返修沿原任务，不等阶段审批。新指令received/handled明确回执。完整产品和材料交exact head后delivered并自然final，不等待验收；若未完成在安全点交回用decision明确剩余项，不能假报delivered。

PM按DELIVERY在冻结和亲验能力集成report checkpoint给SUPERVISOR，无明确阻塞继续review/唯一PR合并、原Issue/tracking/current/下游、Worker自然final→独立accept→精确archive/原服务archived列表读回、远端head与全任务资源正常收口。只等Worker且无独立工作自然结束turn，由重要事件接续，不轮询。整能力和全部必要尾项完成才PM delivered并自然final；本PM assigned树交Supervisor最后核验回收。

压缩/压力/超预期按当前DELIVERY本人短查，不设Reviewer续任许可。冲突Worker→PM→SUPERVISOR，普通技术自主解决，关键业务/未授权删除才沿链请求。本能力密钥/装配/应用留Codex，Zcode不拆填队列；Worker不读/管理/等待Zcode。shared.local、旧tree/ref/bundle/VM、c002/#1498/PRIVATE/publicH-R和独立#1871/#1872/#1856/#1821/#1840/#1842/#1882全部保全、不接管旧accepted Role。

## PM 独立验收与交付

PM 已独立读唯一 Worker 固定产品 `f02fdfd0468895aeb58563470e22819ad9ecd10e` 的全部20项diff、真实provider/handler/common映射/BuildController函数注入/router、REST和表单request guard，以及proof/browser/Node/SSH helper的输入和正负断言。该commit仅命中冻结产品路径；PM集成到唯一branch的亲验HEAD为 `ef4357603b791c726a1bcb84f27d457b6a1a37dc`，20产品blob与Worker逐项一致，未修改原Save/Compile/Push或side-filter。overlay只增加本题测试、将现有测试SSH helper适配任务隔离，不替换生产provider/consumer；正常Controller、CLI和Agent二进制均从本产品cwd正常构建。

在PM自己的 `.local/pm06-1892/` exact复制10项Worker材料后，冷缓存运行 `bash .local/pm06-1892/proof/run.sh` 返回0，`TestRealityKeyPairEmbeddedSPAOriginalPush` PASS25.13s。新root `runs/t-3349348946/` 的正常embedded SPA/14生产migrations/新SQLite：网页真实bodyless POST200/no-store生成两key编辑，保其他七成员及原四组local文本；原Submit只改两字段，原Save仅PATCH inbounds保存两值，同DB新Controller进程/新页面重开并原Compile。服务端wire仅原四成员含PrivateKey、无PublicKey，隐藏私钥保持。Generate/Submit不改中心或Node，Save/Compile只有Draft改变；14中心表/schema、NodeDB/原文件及SSH计数核零隐式应用。

一条原网页显式Push的exact Task `be550c51f85c366f577a5aaf0a6e205e` 真实succeeded/applied，新revision `388132f2d858b032857ba089379f45c7`，原revision `98d55c26c817f0efc172e02fafac13a0` 与旧Bundle保持。真实SSH/SFTP/CLI/UDS/Agent/官方Xray v26.7.28@5ca6f4b应用本次API私钥后，对应API公钥+原合法UUID/同ShortID的全新官方客户端取得VLESS专属marker；仅换不匹配公钥的新客户端无marker。Push前旧key新连接可用、新key未生效；Client/Binding/A-B/水位账本历史保持。fallback TLS target只丢弃payload，不能伪造marker；所有新服务正常关闭。

PM 定向provider32字节/clamp/RawURL/派生及随机失败零结果、HTTP200/no-store/503/500/cause/writer、真实生产DI/route40/method隔离/DB不变、REST与现表单成功/失败/手改/取消/目标text/pending/Node/API迟到隔离、XrayPage原Submit含no-op和Save失败保local均通过；typecheck、normal production build、gofmt与diff检查通过。公共组件沿原套件运行，未追加旧SQL500/九字段/身份拒绝/TLS/协议运行矩阵；其既有结论仅按#1889原范围复用。

精确命令/安全结果：PM `runs/pm-production-run.log`、`pm-targeted-go.log`、`pm-rest.log`、`pm-reality-component.log`、`pm-xray-page.log`及新root下 `production-proof.json`、`browser-proof.json`、`browser-network.json`、`completed.json`。组件测试并发启动的Vite websocket出现同端口提示，套件断言均完成并exit0；不作为产品服务问题。官方binary SHA256 `64d46afb80adea1bf97a0d467e83f4a9ac1ebd0995891e84bca3f1a1d1affb1d`与新下载固定来源一致。原private key/config/DB留本题私有资源；公开结果不含key。

证明仍需新预备Node/SSH信任/credential/AgentDB与原Client/Binding/A-B、本地TLS1.3/X25519 ECDSA P256 target及精确localhost Freedom marker规则，systemctl/busctl/proot隔离宿主管理命令，实际Core/proc/API保持。只解除预备key前提，不计Bootstrap、宿主systemd、公网target可靠性或完整出站/Profile。本题无获准未完成债。唯一[PR #1893](https://github.com/wcyws/xui/pull/1893)的exact reviewed head、merge、Worker自然final/accept/精确archive与完整资源/远端head终态只取 [#1892终包](https://github.com/wcyws/xui/issues/1892)，不预写尚未完成的尾项；PM assigned树留Supervisor最后核验回收。
