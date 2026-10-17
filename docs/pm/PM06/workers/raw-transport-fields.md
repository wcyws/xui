# #2093 — 完整 RAW typed 字段与正常入出站表单

## 冻结合同 v1.1

唯一能力来源是 Supervisor [assignment.md v1](/work/xui/.local/supervisor-raw-fields-20261017/assignment.md)，SHA256 `5cbd8eeca446c413e78354d5dfa7e35813efc95d94ecd6a167ce0f4cf73f5e1a`；[任务 #2093](https://github.com/wcyws/xui/issues/2093)，[tracking #298](https://github.com/wcyws/xui/issues/298)。integrating `PM06-2093` 唯一直接上级 `SUPERVISOR`，唯一正式下级 `WORKER-PM06-2093`，Worker 只向 PM 报告。无辅助 agent。本合同冻结当前完整结果，不以旧 C14-F04 空 settings 子集削减 catalog 已列 header/request/response。

交付：已有 VLESS RAW 入站和已有普通 VLESS RAW 出站，在正常 Xray 页面编辑完整 RAW 字段，沿原 Submit/local→Save→同 DB/key 新 Controller PID/新 browser profile 全部实际控件回读→原完整 Compile。typed provider、clone、renderer、两个 UI consumer、必要可运行证明与获准 current/catalog 在同一产品分支/PR交付。没有获准未完成债。PM 独立验收/review/merge及 Worker 生命周期，Supervisor 不实现、产品终验、合并或越级 Worker。

PM assigned `/work/xui/.worktrees/pm06-raw-transport-fields-2093`，唯一 branch `codex/pm06-raw-transport-fields-2093`；初始 main `97680daa27ac4a48ab17ab3ae7c9636af61691ed`。Worker assigned `/work/xui/.worktrees/worker-pm06-raw-transport-fields-2093`，detached于含本冻结合同的 PM 提交，精确 SHA 随创建记录。只返回提交，由 PM 集成，不另建产品分支/PR。PM `gpt-6.1-sol/max`；Worker 初始 `gpt-6.1-sol/high`：字段/链路已核清的有界实现，采用默认配置。双方 capi 自有 HOME `/home/capi`、CODEX_HOME `/home/capi/.codex`，never/full；运行中不换档，异常沿原 thread/配置处理，不替代或无限重试。

## 必取来源与已验边界

按 `docs/README.md` 唯一启动链读 USER_REQUIREMENTS、DELIVERY及 Worker 本任务 route；按实际动作读 WORKFLOW 的连接、创建、回执报告、管理者操作/必要定向核查、收口与 GITHUB。首次本人核真实来源、env、cwd/detached/HEAD、非空原生 turn、model/effort、never/full和持久列表，写本人 `.local/raw-transport-fields/worker/startup-evidence.json`并自身 status；创建结果不代替理解。

完整适用 spec：PRODUCT 的产品定义、Controller运行、P0、高级配置与身份、保存应用、Core、内部Relay、非目标及硬边界；CONFIG_FIELDS 的传输分层、VLESS in/out和当前Relay约束；ARCHITECTURE 总体、依赖、单一生成链的本题完整语义。catalog C14-F01/F03/F04、C12-F09/C13-F06、C17-F02/F03、C29-F04/F05/F06、C12-F01/C13-F01 的本题输入输出/原完整有效边界，正常解析 UTF-8 BOM CSV并核MD同义字段，不只搜名称。C29旧其他表单验收流水按原任务复用，不重做历史矩阵；本题共享key/两guard等适用正文不能跳过。PM 当前领域见 PM06 README 与 C14-F04。

三身份判断按 `/work/xui/.local/supervisor-vless-outbound-20261017/reviewer/{findings.md,sources.md,source-evidence.json}` 的固定版本复用：入口GlobalClient、普通远端id、内部ServiceUUID用途分离。普通 #2081 provider与#2083/#2085/#2087/#2089/#2091表单、#1936旧RAW+REALITY已验，不恢复旧 Role或重做旧 Core/VM/Push。现 `readVLESSUpstreamObjects` 是普通出站来源边界的唯一复用入口。

运行材料唯一旧入口 `/work/xui/.local/vless-xhttp-form/2091/PATH_MAP.md`；只按需读 `materials/{README.md,setup.sh,prepare.go,audit.py,run.py}`及相关有效材料，复制必要源并最小适配，不递归历代包、不读或覆盖旧input/oracle/key/results。不改共享Reference、c002、PM17保全refs/bundle、#2056、旧Relay/独立文档链资源。

## typed 输入、presence和渲染

唯一 `transport.RawSettings` 扩展下列 Go/持久字段；新增字段使用可选指针与 `omitempty`，延续 typed 保存模式。具体辅助类型名由 Worker 选择，不能以 opaque RawPatch/RawMessage 代替 typed 成员。

| Go / Draft 名称 | 类型及明确值 | Core wire |
|---|---|---|
| `AcceptProxyProtocol` | `*bool`，明确 false 保留 | `acceptProxyProtocol` |
| `Header` | 可选 typed 对象 | `header` |
| `Header.Type` | `*string`，有效值精确 `none` / `http` | `type` |
| `Header.Request` | 可选 typed 对象 | `request` |
| `Request.Version` / `Method` | `*string`，空串/空白原值 | `version` / `method` |
| `Request.Path` | 可选有序 `[]string`，保空列表/空项/重复/顺序 | `path` |
| `Request.Headers` | 可选 `map[string][]string`，保空map/空键/空值/每键列表顺序 | `headers` |
| `Header.Response` | 可选 typed 对象 | `response` |
| `Response.Version` / `Status` / `Reason` | `*string`，status是string，非整数 | `version` / `status` / `reason` |
| `Response.Headers` | 同request的多值headers | `headers` |

Path/Headers用指向slice/map的可选成员表达 absent 与明确 `[]` / `{}`。JSON absent/null→nil optional，typed持久化可省略；明确false、空串、空对象/列表仍保留。Go直接输入的nil容器及map内nil list须按其真实表示保全，不在clone中改为空容器；map值nil输出null，在http有效分支是Core实际拒绝的header value。local未改null/unknown/numeric token原文保真与typed DB规范化分开，不能声称DB原文保真。

旧 `RawSettings{}`、CreateTransport(raw)及原空renderer输出精确 `{}`，不seed任何新增默认。`RenderRawSettings(Config)`先原 `ValidateTransport(KindRaw, config)`，成功返回typed wire对象、独立深副本，完整输出所有明确成员；沿 C17-F02/F03 原直接renderer，保持现 `network=tcp`、`streamSettings.tcpSettings` wire路径，只补其typed RAW内容；不迁移network/wire别名，不在compiler手工截断或做第二生成器。Header.Type=none仍保存/输出其他 authored request/response，Core no-op不消费它们；不因选择type或折叠联清。不混入Sockopt/XMUX/security或DownloadSettings。

最小真实校验：原kind/arm/matching/顺序保持；Header存在时Type须精确none/http（absent/null/空/未知不是自动none）；http下request/response Headers各value不得为nil（wire null，Core拒绝），允许空列表/空字符串。none下Core忽略request/response，不为此增加其业务校验。使用稳定 `transport.raw_*` finding与 `config.raw.header...`路径，按原稳定Code/Path排序；renderer失败沿原 `CodeRenderRawSettings` DomainError/context(path,validation_code)，zero typed output/无partial，不回显值。不要新增HTTP语法/状态范围/path/头名/tuning校验、trim、修复、网络探测或默认回填。

新增全部指针/对象/path/map及每键slice须独立clone，覆盖renderer、BuildVLESSInboundIR、BuildVLESSOutboundIR与原CreateInbound/CreateOutbound已支持的完整carrier（含inactive VLESS arm）。源、返回值及两次返回值互改不联动，nil/空保原义；不能借此开放CreateOutbound的完整VLESS Copy/Template协议或改认证/安全矩阵。

## 正常表单与原唯一失效链

仅选已有 `protocol=vless`、`transport.Kind=raw`且matching Raw普通对象；普通outbound复用 `readVLESSUpstreamObjects` 的来源及原security检查。内部非空/冲突/非string service_uuid不可通过新RAW表单编辑或转换；id absent/null/空按原普通reader边界，恢复认证仍原六连接表单。身份/tag/protocol/实际transport和security Kind只读，不新建目标、切Kind/组合、生成或联清其他arms。

全部10叶字段、Header/Request/Response对象都可显式编辑：默认Keep；叶Keep/Set/Unset，对象沿现Keep/Use/Unset，Use仅复用原对象或建空对象；Path沿现有序string列表Add/Remove，Headers使用专用多值形状（名字→有序string list），支持多键及每键多值、空对象/空列表/空串。不得复用XHTTP单string headers后丢值。动作切换/折叠保编辑；选择none/http不替换整Header/清request-response。坏相关对象/列表/值形状保原JSON并明确错误，理论性HTTP业务合法性仍后端/Core负责，UI仅检当前Set必要表示。原存在非法标量值仍可Keep或明确Set/Unset修正。

Submit仅把目标明确lossless差异回 `XrayPage.editGroup`，沿唯一 `formsEditKey`；Cancel与Keep/no-op逐字保local。未改unknown/presence、其他arm/stream、其他三组与精确数字/对象列表顺序保持。新增两个入口与全部原入口Submit（含no-op）双向失效，两REALITY生成guard、text/target/Node/API/pending/Save/重读/restore保原机制；Save失败保local/code/request_id，不建第二key/状态/失效框架。无HTTP/自动Save/Compile/Push、身份来源、复制validator或重试。

控件提示准确说明：acceptProxyProtocol作用RAW服务端listener，outbound保存/输出不代表发送PROXY；http客户端生成request/服务端按request path校验并生成response，response是服务端发送设置，客户端只读响应头，不能称两侧所有字段均运行消费。多值header运行时Core为每键选择一个候选值，path客户端选候选、服务端接受匹配；列表保存顺序不表示逐项全发送。此片证明保存/生成及固定Core配置消费，不宣称HTTP camouflage或PROXY实际网络效果；Compile不等于applied。

## 精确实现允许路径与单写者

以下相对各自assigned repo，仅列文件可写；新文件不是必须全部创建。Worker负责这些实现与必要证明，PM不并发写这些代码：

- `internal/xraymodel/transport/{transport.go,raw.go,validation.go,raw_fields.go,raw_validation.go,raw_test.go,raw_external_test.go,raw_fields_test.go,validation_test.go,transport_test.go}`。
- `internal/xraymodel/inbound/{create.go,advanced_clone.go,vless.go,create_test.go,vless_test.go,raw_carrier_test.go}`，仅RAW完整carrier/clone。
- `internal/xraymodel/outbound/{vless.go,create.go,vless_test.go,create_test.go,raw_carrier_test.go}`，仅RAW clone，不改认证/安全/协议范围。
- `internal/xraymodel/compiler/{inbounds.go,outbounds.go,raw_transport_test.go}`，只有必要时薄适配原直接renderer。
- 新 `internal/controller/drafts/raw_transport_integration_test.go`，若必要用于真实typed Save/Frozen/Compile，不改生产DB/API。
- `web/src/api/types.ts`、`web/src/pages/XrayPage.tsx`；新 `web/src/features/xray/{rawTransportFields.ts,RawTransportFields.tsx,InboundRawEditor.tsx,OutboundVLESSRawEditor.tsx}`。复用现lossless/shared helpers，不改无关旧表单。
- Worker `.local/raw-transport-fields/`：最小组件验证、正常production runner及所有输入/预期/结果。PM同名目录自己的 `pm/`及独立运行材料由PM单写。Worker不得读取PM预选input/oracle/key。

名单外真实必要依赖：给PM准确文件、直接原因、最小改动；仅停该写入，其余继续。PM再沿Supervisor原链解决，不用目录wildcard扩大。无业务代码/gate/fallback删除授权；确需删除先解释原作用/原因/影响沿链询问。

PM单写正式文档：本任务、PM06 README、C14-F04有效合同和旧历史边界；PM05 README、PM16 README/WEB、PM17 README、STATUS本能力/剩余owner、ARCHITECTURE唯一链RAW语义；用户原文逐字一次 `docs/archive/2026-10-17_USER_RAW_FIELDS_SUCCESSOR.md`与archive README单索引。Worker仅随本地delivery给准确事实/限制/文档建议，不修改这些current/catalog，不另开文档PR。

PM单写catalog源 `docs/catalog/active_function_ownership.csv`及镜像 `FUNCTION_CONTRACTS.md`，仅以下字段：C14-F01/F03/F04 input/output/responsibility/debug_event/test/paths/active_worker_task；C12-F09/C13-F06和C12-F01/C13-F01 input/output/test/paths仅RAW typed/clone；C17-F02/F03 input/output/responsibility/test/paths仅原直接provider；C29-F04/F05/F06 input/output/responsibility/debug_event/state_contract/test/paths/active_worker_task仅RAW UI及同链。保其他有效合同与历史、ID/points/ownership/module map/总数；无新增Function调用边预期，纯新组件不是新Function边，反证先报告Supervisor caller/callee/path。

## 随交材料、最小证明与独立验收

Worker在同一任务提供一套可参数化可运行材料（优先最小适配#2091五源），正常 `web/build-production.sh`嵌入SPA/Controller，不改构建或test-only路由。输入由caller文件驱动全部目标/RAW字段/完整预期，无Worker固定literal冒独立oracle；每次全新run/DB-key，两个Controller同DB/key，保失败attempt，不覆盖旧材料。记录来源commit/源码和材料hash、命令/前提/实际结果/清理及边界。完整Compile比较config/json/maps/warnings/validation/trace等所有真实返回成员与独立literal映射，不能只抽一个RAW字段或信PASS文本。

1. 定向Go/provider/renderer证明完整10叶/嵌套多值、nil/空/none/http、旧`{}`、真实type/null-header错误/零产物、所有新增mutable clone隔离；真正typed Save→重开→Frozen→BuildNodeIR→compiler（可由正常browser生产链承担，必要时加授权integration test）。正常相关Go包、TypeScript与production build按变更执行，无全库故障矩阵/覆盖率门槛。
2. 正常页面先原JSON入口建立已有普通RAW目标（不能SQL seed新RAW编辑结果）。两实际RAW表单每个全部10叶（两条多值header、两个有序path），Cancel/Keep-noop/明确Set→原Submit零HTTP/持久→未Save Compile仍旧→原Save仅目标Draft→同DB-key新Controller PID和新browser profile，各对象action及全部实际控件/每键列表顺序回读→原完整Compile。保原GlobalClient/Binding、内部service_uuid、独立非零A-B/账本水位/历史/applied/revision/Task/另一Node/其他配置。复用已有完整schema/table/BLOB快照，不造另套实验室；normal polling前提如实披露，不改生产轮询避比较。
3. 一个实际相关后端错误及同表单明确修正即可：如Header.Type设未知字符串，原Save后原Compile真实失败零产物，再在同RAW表单Set http恢复。UI不复制业务validator；若选UI不能输入未知enum，可原JSON引入错误再用同RAW表单恢复，完整记录入口。回归两个新入口与全部原入口shared-key/no-op双向失效、两REALITY guard、Save失败保local，复用适用未改组件材料；HTTP模拟与production实证分别说明。
4. pinned官方Core对本片正常Compile的完整未改写JSON做配置消费检查，至少含入出站完整RAW结构；保存/生成与HTTP/PROXY网络效果分开。不默认旧Core/VM/Push/全部transport-security矩阵，也不声称applied。
5. Worker提供commit、完整diff入口、材料README/命令/实际result、未完或反证及必要文档事实；首次真实集成向PM checkpoint，普通中间status，完整结果后delivered并自然final。不能先accepted再由PM长期补写缺失runner。

PM亲自读完整适用spec、exact diff、生产provider/consumer与脚本输入/断言；在Worker派发前封存不同RAW literal及完整wire预期，后用本人新DB-key/新端口与独立完整oracle，亲跑上述两真实表单→Save→新PID/profile全控件→完整Compile、原相关失败/明确恢复和fixed Core配置消费。Worker PASS/JSON预期不替PM判断。必要材料不足交原未accepted Worker补齐；PM自身一次性探针错误自行改。

## Reference实读与采用

Xray-core `5ca6f4b7d4dc20a881d4330e498892697627ec0c`：`infra/conf/transport_method.go:30–255`完整NoOp/AuthenticatorRequest/Response/Authenticator/TCPConfig链，`transport_internet.go:44–130`RAW/TCP Build，`transport/internet/tcp/{dialer.go,hub.go}`实际Client/Server与listener PROXY方向，`headers/http/{config.go,http.go}`选值、path校验与request/response消费。采用唯一字段形状、none/http、http下null header value真实错误和默认/方向解释。Core在构造/running时解释版本1.1/GET、path `/`、默认headers/状态200 OK；XUI不回写这些值，也不发明HTTP语义校验。

3x-ui `2730e4d071ae7d05225d44930463fccfa89b630e`：`frontend/src/schemas/protocols/stream/tcp.ts`、`pages/inbounds/form/transport/raw.tsx`、`pages/xray/outbounds/transport/raw.tsx`、HeaderMapEditor、实际in/out adapter→InboundFormModal保存/OutboundFormModal确认→OutboundsTab template mutate→既有Xray设置保存caller。采用字段分组、双方向和多值map；拒绝其默认parse值、启用时整Header覆盖、path split/trim/filter/default、关闭联清，以及其他协议默认/normalize/healing/自动应用。XUI保现local typed→唯一compiler链。

## 通信、完成和剩余owner

消息箱 `/work/xui/tools/role-mailbox/role-mailbox --db /work/xui/.local/role-mailbox/state.sqlite3`；Worker `report --role WORKER-PM06-2093`向PM，PM `report --role PM06-2093`向SUPERVISOR。操作取WORKFLOW回执/报告及管理者/定向核查。checkpoint不是审批，无真实gating自动继续；received/handled、turn结束、delivered、accepted各自取证。额度/服务失败保原thread原配置，由PM恢复push，不重建/无限重试；新显式停令优先。

PM完成产品review/merge、完整相关文档/catalog、实际Worker final/accepted/精确archive请求及必要材料保全/原干净detached树回收后，短包delivered并自然final；已登记机械归档pending独立处理，不延长业务。PM自身验收/归档/assigned树由Supervisor。无DownloadSettings（独立StreamConfig）、完整Relay/Copy/Profile、Kind/组合切换、新API/schema/migration/身份源/第二生成器；这些留原owner，独立文档链/旧Relay stack保持。

## 证据入口

v1.1仅纠正v1的wire外层路径笔误：基线97680daa `compiler/inbounds.go:380–385`与`outbounds.go:263–268`均直接返回 `"tcp", "tcpSettings"`。固定Core兼容rawSettings并不授权本题更名。原预选RAW子对象input/wire literal不含外层键、字节保持，完整配置oracle使用原tcpSettings；来源及纠正记录在PM local，向同一Worker同步实际提交后继续。

PM启动原生核验：assigned `.local/raw-transport-fields/pm/startup-evidence.json`及其RPC原件；12个本题catalog行已按CSV正常解析并对MD所有共同语义字段逐值相等，比较 `.local/raw-transport-fields/pm/catalog-comparison.json`。冻结提交、Worker创建/启动回执、独立预选、实现/验收/合并/生命周期证据沿本任务Issue和各自local单一入口续记，current不复制验收流水或预写终态。

## 实际实现材料与 PM 独立验收

冻结v1.1原文为文档提交 `6dbad9f3cb8d80693a80535da7d82a5cc91c85de`、SHA256 `7d0933d65a927a651ce16a4bff65bfd294be19b2a0758f2f0f9cd6318e169aa9`；本节追加交付事实，未改变冻结行为。唯一Worker固定实现 `7eba4117a20bc823868748af2084b5b9bfb4b1c7`，PM集成为 `06385a4ed3a0a09ba754aab5dd7f54a8c53b91da`。17产品/定向测试文件均在allowlist，逐一字节相等；无编译器wire变更、API/schema/migration或新增Function边。完整源码及直接caller/consumer已亲读，PM独立review无未解决发现。

PM本地单一入口是 assigned `.local/raw-transport-fields/pm/`；五源在同树 `../materials/{README.md,setup.sh,prepare.go,audit.py,run.py}`，可参数化命令和环境前提见README。`preselection-hashes.json`记录派工前RAW input/wire literals；`full-oracle-seal.json`在本人生产运行前封存独立baseline/edited完整十二字段响应。只因材料必需的core_binary参数追加过输入路径，前版及纠正记录保留；RAW与完整响应预期未变，不从实际输出反推。

PM使用不同Cedar/Birch十叶值，含两条有序Path、每侧request/response各两个多值headers，独立新DB/key/端口亲跑正常 `web/build-production.sh`嵌入SPA→原Controller/SQLite生产链，结果在 `pm/run-01/`：

- 两实际表单Cancel/Keep-no-op逐字保local；全部20叶/6对象明确编辑及折叠、原Submit零HTTP/持久，未Save Compile仍等于baseline。
- 原Save、同DB/key新Controller PID `674533`→`674734`和新browser profile，全部实际scalar/Path/每键值列表与13 action/每目标回读；Header map记录实际行序，比较唯一键和每键有序列表，不要求typed持久化键插入序。
- 五次成功Compile的config/json、身份/Binding/出站maps、warnings、validation、trace及其余四元数据，共十二返回字段逐值等于PM预封literal。saved=reopened=recovered，baseline=unsaved；只允许两tcpSettings内容派生差异。
- 同普通RAW表单明确设非法Header.Type，原Save后Compile真实HTTP500/INTERNAL_ERROR/request_id/无data；同表单Set http、原Save/Compile恢复完整同值。错误不被UI业务validator吞掉。
- 全46 schema对象/22表/42行及BLOB逐阶段快照；四次Save各仅目标Draft document/version/updated_at、version+1，非目标配置/另一Node、GlobalClient/Binding、内部ServiceUUID、独立非零A-B/水位/贡献历史/applied/revision/Task不变。两次正常启停、纯读/Submit/Compile均全库保持，PM另直接读最终SQLite与快照逐表核对。无意外sentinel连接。

`pm/run-01/pm-independent-verification.json`是独立完整oracle/实际控件/全库核验结果；同目录保原HTTP请求响应、五完整Compile、controls JSON/截图、两browser traces、命令/源码与材料manifest、启动/清理日志。Go五相关包（transport/inbound/outbound/compiler/drafts）完整通过；PM本人运行两RAW组件和原Xray页材料，29旧入口选择（28组件，含两FinalMask协议选择）及另一RAW双向Submit/no-op、两REALITY生成guard、原Save失败code/request_id/text/target/Node/API/pending/reload/restore通过，HTTP模拟与生产证明分列。TypeScript和正常production build通过。未变源码不重跑旧VM/Core网络/Push矩阵。

固定官方Core为Xray26.7.28、源码pin `5ca6f4b7d4dc20a881d4330e498892697627ec0c`，binary SHA256 `64d46afb80adea1bf97a0d467e83f4a9ac1ebd0995891e84bca3f1a1d1affb1d`；对本次完整未改写saved Compile JSON执行 `run -test -config`，退出0、`Configuration OK`，原件在 `core-proof.json`与`core-config-test.log`。官方version显示七位`5ca6f4b`。这只证配置消费，不声称HTTP camouflage、PROXY网络效果、Push或applied。正常polling保启用，预备无效加密私钥在SSH认证解析前失败；历史applied/Task和非零独立状态是明确保全前提，不冒现场执行。

Worker五源与组件/page材料、三次实际attempt的输入/必要原件/manifest及失效原因沿本地delivery保全：run01为旧输入v前缀与原compiler规范化的预期前提，run02为材料错误要求官方八位短号；均保原失败，run03在原代码/新DB-key完成整链。PM运行的是最终已读五源，其hash和Worker checkpoint一致。完整Worker交付/自然final/PM验收/精确archive、必要材料转存、干净detached树回收以及唯一PR/review/merge结果只在[#2093](https://github.com/wcyws/xui/issues/2093)/[tracking #298](https://github.com/wcyws/xui/issues/298)/原消息箱登记，不在current预写终态；PM assigned树由Supervisor收口。
