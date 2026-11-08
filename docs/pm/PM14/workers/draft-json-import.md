# #2239 正常 Xray 导入 Draft JSON：完整冻结与首实现/独立proof合同（SUP3957权限 / SUP3986产品收口段）

本文件初版由 SUP3949 委任，原 PM 的首冻结 SHA256 为 `f8d8422a8047f817b06a8cfd3780a884db14ff6c7b40032d9239c5ccb56ec7c1`。2026-11-07 唯一同任务继任按 SUP3950 的完整裁决原位补齐 nullable 直接消费和签名；原SUP3957下唯一W首完整包已交回，PM按3966 review_trigger交3979运行前材料Kind反证；现SUP3980已明确同PM/同W有限续接兼容与纯中心无SSH准备、首集成及原一次独立正常proof。原反证/成功失败保留，PM已在原唯一分支首集成完整产品和最终五材料，原一次正常独立亲验passed，proof_run_count=1；SUP3980首结果已以checkpoint3986交回并由SUP完整核读；SUP3986明确授同版唯一产品PR/最终review/正常合并、原W验收及完整能力收口，本段区间见下文。唯一 integrating PM14-2239 直属 SUPERVISOR；Issue https://github.com/wcyws/xui/issues/2239，PM14 tracking #1081，父目标 #1403。assigned `/work/xui/.worktrees/pm14-draft-json-import-2239`，唯一分支 `codex/pm14-draft-json-import-2239`，基线 `77920df46a3ae5a2730a12ed17dee6cd30d08940`。原三文档未提交成果合法保留并原位修订，修订前副本在 `.local/draft-json-import/pm3951-successor/original/`；本合同与产品、领域及必要current文档随本题唯一产品PR交付；不另开文档PR。

此前首冻结必须处理的直属裁决是 `/work/xui/.local/supervisor-independent-capability-20261106/sup3950-freeze-review.md`：核心导入语义和原 provider 证据有据，但原消费清单不完整，旧建议直接实现段未批准。修正冻结已由3955审结；SUP3957原生指令 `sup3957-2239-first-implementation-proof` 明确授本次有限实现、至多一正式Worker、一次独立正常proof与下表精确权限，正文保存在PM assigned `.local/draft-json-import/pm3957/instruction.json`。首冻结旧权限/等待不再适用，W首实现已有提交，PM首完整集成与原一次独立正常亲验已passed，SUP3986已明确同一能力的唯一PR/merge、Worker验收归档及完整能力收口；各项实际结果取原#2239/#2240及终包，不把首passed自动当正式accepted。

## 目标与用户要求摘要

正常 Xray 工作区能将管理员提供的 Draft JSON 文件导入为中央完整可编辑 Draft，并沿正常回读/后续编辑/Compile消费；保存不等于Push或节点运行。C27-F06主能力、C10-F03直接provider、C29-F04正常consumer；必要装配C00-F04/C02-F01、同库C01-F02/F21/F22保持永久owner。本PM对本能力整体集成、独立验收、唯一产品PR/领域与必要全局文档、Worker生命周期负责；SUP3980首proof已passed，当前SUP3986段负责同版最终review/PR/正常合并/main同步、W真实验收归档及完整能力交付。

最高优先理解后直接复用：先现XUI provider，再适用Reference源码及必要适配，不能只有链接声明。最短路径、不新建SQL/validator/缓存/队列/配置框架，不扩YAML/Profile/模板/Clone/Controller或Node备份恢复。普通技术完整核来源后自主择优；会改变关键产品行为、owner冲突或删除业务代码则给精确依据沿PM→SUP。完整选题比较、已核来源与待核边界见 `/work/xui/.local/supervisor-independent-capability-20261106/sup3949-capability-decision.md`，其源证据可直接引用。

#2237完整JSON下载已accepted，#2235及全部旧accepted复用，不唤醒、不重验；不得读原PM/W input/expected/key/oracle/DB或借其封存值做本题。#2232/mask暂停，禁恢复/重试/换名、执行seam.py或任何规避措施；旧cyberPolicy不证明项目安全问题。新JSON输入不构成运行mask许可。全部旧树/refs/DB/key/输入预期/成功失败/消息保全，归档不授权删除。

## 唯一 startup 和完整适用来源

PM按docs/README→完整USER_REQUIREMENTS/适用DELIVERY→PM_INDEX→本PM README当前领域及本任务；PM14旧#2237一节是已交能力，不是本Role/current指派。STATUS只取本轮限制，更多历史按明确缺项补读，不递归旧handoff/accepted私料。WORKFLOW首次连接/回执报告/管理/创建/首冻结所需动作；到交接才取完整对应章节；GITHUB在提交发布前全文。

正式Worker按docs/README→完整USER_REQUIREMENTS/适用DELIVERY→本Task作为Worker route，PM14 README/REFERENCE_NOTES只取本题完整章节与已交格式限制；不套PM管理权、不读PM/SUP历史handoff或私料。Reference公开源码可只读PM assigned `.local/draft-json-import/reference/{units.json,fixed-*,fresh-*,unit-*.diff}`（仅这组源码/hash，不含PM输入期望/DB/key）；不得展开PM其余.local。六单元固定/原fresh取版已核，W实际读必要完整源码并记直接采用/差异，不再查latest或改变公共pin。

本题完整产品来源：PRODUCT的产品定义/P0功能/高级配置与用户身份/中心保存与节点应用，以及涉及身份、traffic和applied独立状态的适用段；ARCH总体框架/依赖方向及配置单一生成路径中本题语义。按catalog导航读C27-F06、C10-F03、C01-F21/F22/F02、C29-F04及真实直接边/API相关完整段，MD/CSV同文则一次。PM17 README完整replacement接口与workers/c10-f03-replace-draft.md完整冻结合同，PM14 #2237只取已交格式/边界和Reference。拟改current先读完整语义单元与直接引用。

真实provider：internal/controller/drafts/{types.go,document.go,replace.go,patch.go,reset_to_revision.go}、store/drafts/{repository.go,get.go,save.go}及templates/{clone_node.go,instantiate_node.go}的实际调用。F03只保存caller明确NodeID/Version/完整Document；F22不建行、不用源时间/applied，schema检查不是Compile。consumer：正常 XrayPage 的四文本/acceptView/立即 RelayPanel、两 CrossNode Copy、CertificatesManager→HostnameBindingEditor、TemplatesPage 源与目标选择、ClientsPage 的既有 null 投影，及 api interface/types/restApiClient/unavailable/mock adapter；HTTP recovery、router和app同库composition。nullable 的完整直接单元和必要适配见下表，不能只查 Import/Copy 或搜索一行；原来源代际/明确Node/本地编辑与成功回读贯通，不另起编辑状态源。

Reference：3x-ui固定2730e4d071ae7d05225d44930463fccfa89b630e；SUP fresh e535df03745c5ad003ae48e812024eb5fdc2124d。定向实际读OutboundsTab importOutbounds/mutate、XrayPage onSaveAll、hooks/useXraySetting saveMut/saveAll、internal/web/service/xray_setting.go SaveXraySetting完整unit及必要调用。固定/最新单位差异取sup3925-successor-native/reference-check.json与fresh源。参考append/JS Number、wrapper healing/路由注入/Core检查不等XUI F03完整typed替换；优先直接采用现XUI服务与source隔离。无需移动共享pin；若仍不足按当前Reference顺序补必要来源。

## 首冻结必须完整回答

1. 文件载体与完整typed范围：#2237六字段JSON能被正常上传/读取；源metadata与目标身份/版本/时间/applied如何区分。不得盲恢复源Node、版本或应用事实。是否仅Document作为导入内容、明确目标如何选择、缺行如何处理，须按完整已有合同说明技术选择依据，不能从旧PM建议推业务已定。
2. C27-F06如何显式构造目标完整Draft并调用现F03；目标version、时间/LastApplied由谁负责；完整替换与不merge/不改独立Client-Binding/A-B/revision的闭环。既有正常编辑允许基础schema有效但尚不可Compile，不能无依据新增整套Core校验或限制矩阵。若有实际新业务差异须先decision。
3. 正常页面选文件、看目标/替换影响、取消/明确提交、pending/source隔离、成功回读与未保存本地编辑的处理；是何时持久化须清楚，不能把本地加载称中央导入。文件字节/typed大数/raw patch/presence按已保存语义保持，不借JS Number静默损失；错误保原cause且不回显secret。
4. 原任已以一次最小真实现有 provider 调用验证最不确定接缝（F03 caller→真实Save/SaveTx→完整typed与metadata回读，新自有SQLite）；原始命令/源/输入依据/实际结果与限制在本题.local。本任按未变版本复用，不重跑 provider/run1、不读取原 input/expected/DB/key 建自己的期望。原冻结时新HTTP/页面尚未存在；本次W首实现已写，PM首完整集成和原一次独立正常证明已passed，准确范围及未验取下方首结果，不扩大已有证明。
5. 提交逐文件实现/材料/current候选allowlist、精确catalog字段/边/镜像、错误和日志、最小正常产品证明方案。Worker已交必要可运行材料；PM使用原派前封存不同输入/期望并亲自核正常UI导入→同DB/key新Controller/browser回读→继续编辑/Compile和独立状态保全，测试只证本结果，不复跑旧矩阵。版本及原材料失败如实保留。无获准债。

## 本次权限、区间与实际执行权

SUP3957已明确授本次有限段，不再等旧首冻结许可。产品/材料精确路径取下方唯一允许表，由PM创建管理的至多一个正式Worker先单写，PM之后集成；PM单写本题领域/共享文档及自己的 `.local/draft-json-import/`，SUP只维护#1403。永久owner、535 ID/kind/points/模块/Reference pin不改。业务删除仍沿原链说明作用/原因/影响并由用户决定，普通实现不增门槛。

稳定PM14-2239已沿3966唯一原result实际换绑到thread `01a1b4ca-8c15-7b62-a7f1-bd25fe2f43a8`，首turn `01a1b4ca-8c51-7fb0-80c1-15dd613d0b2f`；capi/gpt-6.1-sol/max/never/full、独立持久nonfork/native no-parent、assigned/唯一分支维持，无helper。基线仍 `77920df46a3ae5a2730a12ed17dee6cd30d08940`，原3966/3980段只授必要任务修订和首集成；当前SUP3986已明确授同一产品PR、正常push/merge及main同步，执行材料和产品源码保持已验版。唯一原W保持独立cwd和detached seed，不checkout、换W、建第二实现分支/PR或helper；实际 `gpt-6.1-sol/high`：合同/直接调用/消费条件已清，原有限材料段无升降档依据。PM派前不同literal完整typed期望与最小可Compile依据已封存，唯一W已创建，不重做；同PM继任可核自己原seal的hash/模式/来源并用原件，禁止改seal或从输出回填期望。SUP/W不得读取PM私有input/expected/DB/key，PM不取W期望作自己的oracle。

原3966创建区间与唯一原request/result逐值核对一致，以下原文保留，不改写原创建对象；SUP3957精确产品/文档/字段权限保持：

```json
{
  "scope": "同任务承接稳定PM14-2239/#2239/交接3966、原assigned/唯一分支和唯一W14-2240；核原已审合同/公开材料接口与原PM封存证据，接管原W剩余材料有限段及第一新接口自检/完整交付；独立审查并集成首完整包，使用原派前seal亲跑一次正常独立proof。维持SUP3957精确产品/共享字段权限及所有保全，不另建PM/W链。",
  "end_condition": "原唯一W首完整实现/材料交回，PM完成首完整集成和一次正常独立proof首passed/needs-fix结果后，连同源码/材料/全值及状态保全/未验和本人有界续任或交接建议checkpoint交SUP；由SUP处理turn落实下一有限段或唯一接续。首独立run无论结果到界；不自动第二修正run/换W/merge/远端/第二能力。真实依赖且独立工作穷尽则准确报告。",
  "review_triggers": "最新用户停令或业务/删除决策、原PM/W执行权/owner/单写冲突、与2232/mask重复、nullable清单外反证/路径范围增长、原封存或公开接口实际矛盾、unknown/明显材料返修增长/上下文可靠性下降；无充分依据立即安全交回，不滚动扩段。"
}
```

SUP3980原有限段三区间（首结果已到界，原文保留）（原指令 `sup3980-2239-kind-compatible-first-proof`，实际transport/本turn已核，handled回执3981；原文保存于 `.local/draft-json-import/pm3980/instruction.json`）：

```json
{
  "scope": "同一PM14-2239/#2239、原assigned/唯一分支和原W14-2240，针对3979已定位运行前材料反证，在原五材料最小子集闭合合法CredentialKind兼容及纯中心无SSH准备，保原九件seal和全部产品合同；本人审查同W的有限材料交付，首完整产品集成并使用原seal亲跑原一次正常独立proof。SUP3957的27W文件、11PM文档、8行精确字段/4边权限及单写保持，不建第二链。",
  "end_condition": "材料条件按完整必要源码闭合后，首完整产品集成及原一次正常独立proof的首passed/needs-fix结果，连同源码/原材料、完整值和独立状态保全、未验/剩余职责及本人具体有界续任或交接建议checkpoint交SUP；SUP在处理turn落实同能力下一有限段或唯一同任务接续。真实依赖且独立工作穷尽则准确交回。本段无自动第二W正常run/第二PM正常run、换W、PR或merge、远端或第二能力。",
  "review_triggers": "新用户停令或关键业务/删除决策，原PM/W/owner或单写冲突，与2232/mask实质重复，nullable清单外反证/新增产品路径或业务范围，原seal改变需求，新的材料接口反证或实质材料返修增长，unknown及上下文可靠性下降；提前交回，不将持续授权或原一次未运行当无限试错理由。"
}
```

原SUP3980段的W只写原五材料的实际最小子集及自己的唯一Worker交付小节；不默认改公开input/expected，不修22产品/测试源码、不覆盖PM当前Task前缀。必要静态检查/语法/setup build和原材料包交回在权限内，normal-interface-v3-first首passed保留，**不授第二W正常run**。当前正常root/polling/auth/dial路径已完整定向核，现config无停poll开关；本机新的空Linux网络namespace能力已核可用。最小技术由PM/原W自主在既有环境完成，保持合法Kind/正常SecretCodec/原fixture与纯中心无SSH，不以private_key-only限制或产品开关代替。材料条件闭合后，PM直接首集成并用原九件seal亲跑原一次完整正常proof，首结果即到界。

消息箱仍 `/work/xui/tools/role-mailbox/role-mailbox`，本人PM14-2239仅向稳定SUPERVISOR报告；原3966实际换绑时SUP为 `01a1b478-b45e-7240-ae4b-7643c9720b3c`；当前SUP3980正式指令所载实际thread为 `01a1b502-f2d8-7353-8eaf-56c7e9301d1f`，按原稳定Role投递，不私发历史thread。本任Linux/HOME/CODEX_HOME、自有认证、native model/effort/never-full/cwd、首非空input三区间、持久列表/nonfork/no-parent和原request/result已实际核；完整理解与finish原回执在 `pm3966-successor-ready.md` / `pm3966/finish-handoff-result.json`。原3951/3954/旧归档保持，3966对应旧turn真实release且自然completed/error=null/fullqueue空后已finish、归档complete，不重create/register或代release。已审3955及原三文档/静态消费原件保存在 `pm3957/approved-original/`，旧provider/Reference与所有私料原址保留。

3979运行前交回的原事实保留：W delivered3977材料setup117行额外要求Kind=private_key，而公开接口沿原合法CredentialKind；PM静态核原seal确认不兼容，没有启动setup/Controller/browser或正常proof。原9件seal hash/0400未变，新旧计划proof-root不存在，PM未集成/proof_run_count=0。原完整checkpoint在 assigned `.local/draft-json-import/pm3966/pre-run-interface-checkpoint.md`。现SUP3980已落实上述下一有限区间，PM已handled并定向核实际路径，原W已实际取得并完整阅读233a162a/Task SHA256 3f3f171f22f81548b49f4678f7c14ab306b5f4d6bb482912e0e3907bc09e42c9，handled回执3983；875bb01e终包delivered3984/自然completed/null/fullqueue空，PM已完整只读审查并handle3984/3985，未accepted。三材料兼容及无SSH准备条件闭合，PM已首集成并完成原一次独立正常proof首passed，SUP3980首结果已以checkpoint3986交SUP。SUP/W不读PM私料；原3980段不授第二W正常run、第二PM正常run、PR/merge或远端，当前3986仅新增同版Git/产品收口权限。

原SUP3980段须执行到一W首完整包集成与一次正常独立proof首结果checkpoint，run无论passed/needs-fix即到界；不自动第二修正run、换W、产品merge、远端测试或第二能力。到界/反证/可靠性信号先按DELIVERY反思，给直属SUP完整结果与有限续任或交回依据，由SUP处理turn落实接续；不把W delivered当PM accepted。真实依赖且无独立动作才blocked，按原事件恢复，不循环wait。

VM22/23仍SUP custody writer=null，本段不VM/NAS/SSH或远端测试；正常Git push/唯一PR/merge已由SUP3986明确允许；已有最大资源测试权不重复请示，NAS官方Docker中心test最小权限保持。SUP不管理/联系/验收W或替PM产品实现/亲验。

## 首冻结事实与完整来源

首次身份、原 native request/result、三区间与已验/未验入口为 assigned `.local/draft-json-import/startup.md` 及其原生输出。fetch `--no-prune` 后 assigned HEAD 与 origin/main 均为基线；GitHub 本人 wcyws、repository ADMIN，#2239/#1081/#1403 OPEN。#1403 完整当前主线段仍绑定本原 thread/assigned/基线与首区间，历史发布段未展开；父 runtime 没有冒报本人实核。全状态 `"C27-F06"` 搜索 total10/incomplete=false，新增的唯一在途导入能力为 #2239；39 个远端 heads 不证明旧 #2237 remote head 仍存在。只查公共 tracking/原请求和本人的 native 对象，未读旧 accepted 私料、父会话或绕过原生 self/direct-child 权限。

| 完整适用来源单元 | 本题核定结果 |
|---|---|
| 唯一 README → 全部 USER_REQUIREMENTS、适用 DELIVERY/PM_INDEX/WORKFLOW，发布前 GITHUB；SUP3949 委任 | 首段边界与用户原文一致，完整能力尚未交。跨段/跨 owner 写入由直属链明确；本题与 mask、旧 accepted 独立 |
| PRODUCT 产品/P0/高级 typed 与身份/保存应用/traffic 权威；ARCHITECTURE 总体/依赖方向/单一生成路径 | Document 是中央配置源。Client/Binding、A/B、历史和实际 applied 分离；Compile 消费保存数据，保存不要求配置已可 Compile |
| C27-F06、C10-F03、C01-F02/F21/F22、C00-F04、C02-F01、C29-F04 的适用 active 字段与镜像/直接边 | 原 C27-F06 只有节点/文件→Draft→F03 的规划。8 行适用字段镜像经 Markdown `\|` 还原后全部同文；r1/r2 的 C02 Output false 是表示差异，原件保留在 r3 前 |
| PM17 README 完整 replacement 接口、完整 `workers/c10-f03-replace-draft.md`；typed Draft/Document、Replace/Patch/Reset/Get、F21/F22/事务源码 | F03 仅检查基础 schema 并一次 Save，caller 明确目标/版本/完整 Document；F22 UPDATE 既有行并读回，不建行、不用 caller 时间/applied。GetTx 纯读，GetOrCreate 属显式初始化 |
| Node Clone/Instantiate 与 `templates/copy_inbound.go` 的 supplied-tx adapter | 已有一次 WithTx→GetTx→F03→SaveTx 可直接复用。Clone 的 API 地址替换及无 Binding 条件属于 Clone，不能移作导入限制 |
| 正常 XrayPage、DraftExport/Revisions、ApiClient/types/rest/unavailable/mock；PM16 WEB 的正常 typed workspace/production 单元 | 原 Node/source 递增 key、四文本、editGroup/formsEditKey、begin/finish/acceptView 是唯一编辑链。现 wire validator 仅接受列表数组，但 Go typed slice 持久时可为 null，须作下述必要接线 |
| recovery/common decoder/router/app 原同库装配；`web/build-production.sh`、标准 `cmd/xpanel-controller` 启动与嵌入 SPA | 复用同 DB/transactor/repository 和原 JSON/common error。标准生产构建嵌入 SPA，不能用临时自建 HTTP 或开发页代替产品证明 |
| 3x-ui fixed/fresh 的 importOutbounds/mutate、onSaveAll、saveMut/saveAll、SaveXraySetting 完整单元及必要调用 | 前五单元相同；fresh Save 多 DNS qtype 重写。参考的本地 append、Number、healing/路由注入/Core 检查与本题 typed 完整替换不同，实际采用见 REFERENCE_NOTES |

原公共 source/搜索/镜像/Reference SHA、单元 diff 与新 SQLite 接缝保存在本题 `.local/draft-json-import/`；读取版及冻结版哈希分别取 source-basis/checkpoint 文件。本表只列适用单元，不表示递归读取所有历史或重新验收任何旧能力。Serena Go 工具不可用时定向改用源码读取和本机已存在 Go1.27.1，未安装依赖或修改产品来修工具。

## 冻结输入、目标与完整 typed 范围

正常 `/xray` 或 `/nodes/:nodeId/xray` 从当前 API 来源的已保存 Node list 明确选择目标，先完成原 DraftView 读取。管理员选择 Draft JSON 文件，确认后将**文件的完整 Document 保存到该目标中央 Draft**。这是保存操作，后续原 Save、回读和 Compile 消费同一源。

文件载体沿已交 #2237 六字段 JSON：`node_id`、`draft_version`、`document`、`created_at`、`updated_at`、`last_applied_revision`。服务输入是 HTTP 已按现有类型解码的 `drafts.Draft`；仅 `Document` 是导入内容，元数据按现有 JSON 类型解码，不要求源 Node/Revision 存在，也不将元数据作为目标的并发令牌或运行事实。允许 metadata 缺省为现类型零值；目标始终由精确 path 指定。

| 持久结果 | 唯一来源/冻结行为 |
|---|---|
| NodeID | 当前明确目标 path；文件 NodeID 不参与选目标，不创建 Node 或源 Draft 行 |
| Version | 一次 supplied transaction 中 GetTx 的目标当前 Version +1；F03 保存这个显式版本。不是源版本、初始化版本或额外 CAS |
| Document | source.Document 全部替换：schema/inbounds/outbounds/core/raw_patch、顺序、重复条目、全部 typed arms 和已有 RawMessage。Core type/version/API address 保文件值，后续由管理员原编辑明确修改 |
| CreatedAt / UpdatedAt | F22 保目标 CreatedAt，生成本次数据库 UpdatedAt 并读回；源时间不用于写目标 |
| LastAppliedRevision | 原目标行保持，不能从文件、Save 或 Compile 推定节点应用 |
| 缺目标 Draft | GetTx 的原 not_found；不在导入服务调用 GetOrCreate。原正常 GET 的显式初始化行为保持，初始化之后才可导入 |

保真基准为现有 typed 持久状态：所有 Go int64/uint64 与 RawMessage 数字按现 decoder/encoder 保持，不经过 JS Number 重编码；RawPatch.Present 与 Value 的 null/对象/数值独立保持。零值/omitempty、map 顺序、空白、转义、inactive arm null→typed 零值等仍按原 F22 规范化；未知非 typed 字段不是可恢复内容。Sockopt.TCPFastOpen 的 `any` 数字仍受既有 float64 decoder 语义约束，不许诺 arbitrary authored JSON 的未保存词法或任意大整数。

Go `Document.Inbounds/Outbounds` 允许 nil slice，已有 typed 导出可出现 JSON null；导入保留这一范围，不能仅为现 UI validator 而拒绝或默改成 []。`DraftDocument` 两列表各自为数组或 null，`isNodeDraft` 只放宽这两项，其余 schema/metadata/core/raw_patch 条件保持。`draftTexts` 原 lossless stringify 将 null 原样放入文本；DraftPatch 的既有非 null group 合同保持，管理员可在原文本中明确改为 []/列表。

### nullable 直接消费与最小呈现/选择

已在同基线完整核以下实际消费单元及同类直接链。`?? []` 只在组件的只读查找/呈现值上使用，或沿已有可选链读取；不赋回 Document、不提交规范化 PATCH、不清身份/关联。原实际单元、行位/hash、搜索范围、已有 guard 与未运行边界在 `.local/draft-json-import/pm3951-successor/consumer-basis.json`。本次必要补充是 Relay、证书和模板三个文件，不增加这三个领域的业务能力。

| 实际来源/消费（基线行位） | 最小语义与必要路径 |
|---|---|
| `XrayPage.tsx` draftTexts 64–67、acceptView/edits/action/四文本 127–362、247 有 view 即 render Relay | wire null 仍显示为文本 `null`；Import 成功后实际 saved Draft 进原 acceptView，Relay 的 disabled 不能阻止其 render。页面接线已在原候选路径，不能隐藏 Relay 或把 null 变成 [] 来避错。 |
| `CrossNodeInboundCopyEditor.tsx` 完整 CopyForm/外层，35 find、94 filter、107 target map | 对源 inbounds 和目标 outbounds 的只读列表取空选择集；源无项沿原 `!source` 条件禁用提交。目标仍可由用户明确选 No explicit mapping，未选状态仍是 null；不自动选、不改 Binding/defaults/Copy provider。 |
| `CrossNodeOutboundCopyEditor.tsx` 完整 CopyForm/外层，40 find、107 filter、119/123/127 target map | 源 outbounds null 无来源，原提交禁用；目标 null 无 dependency/dialer/download ID 可选，required 条件仍阻止提交。无对应引用时保持原空值/允许条件，不能因目标 null blanket 禁用原无引用 Copy。 |
| `features/relay/RelayPanel.tsx` 完整 read/begin/mutate/deploy/edit/render，109 sources filter | 仅用 `(view.draft.document.inbounds ?? []).filter(...)` 呈现源选项。null 时无源 checkbox，新建仍沿原 `inbounds.length > 0` 条件；已有 links/Task/编辑状态保留。update/delete/deploy、owned 对象和两端保存/执行合同不改。 |
| `features/certificates/HostnameBindingEditor.tsx` 完整 read/lookup/ready/save/render，40 find、64 filter；CertificatesManager 165 直接挂载 | 从 `draft?.document.inbounds ?? []` 同一只读集合 find/filter。null 无 TLS 入站，原 ready 为假值、无证书位置/append/确认可提交；hostname/profile 的原列表与关系保留。读取仍原 getDraft，不自动绑定、签发或保存。 |
| `TemplatesPage.tsx` 完整 workspace，selectSource/Target/Template 重置、instantiate 247 索引、568/589/611/633 map | 目标 outbounds 用同一只读空集合支撑四 selector 和原默认出口索引。空选择保持 Select explicitly；仅明确 `__none__` 才发送空 default ID，实际索引只从该目标展示的数组选择，沿原重置/禁用条件，不猜第一项。required 三引用缺项仍禁用；无引用、node 模板资格与原 CRUD/实例化/替换 provider 不改。源450–466的 `(source-list)?.filter(...).map(...)` 为连续可选链，null已安全，不机械改写源筛选。 |
| `ClientsPage.tsx` 完整 BindingEditor，302 `view?.draft.document.inbounds ?? []`，缺失引用/子组件传参 | 已有空集合与 missing 引用呈现，null 时旧 Binding IDs仍显示为 unavailable，交原显式编辑。无需新产品路径，不自动 detach/重写 Binding 或复验旧订阅/身份产品矩阵。 |
| 原文本 reader `xhttpFields`/`inboundBasicFields`/`outboundProxyFields`/`outboundHysteriaFields`/`outboundDirectFields`/`outboundWireGuardFields` 与 Create/Copy/Delete直接调用 | 输入来自页面四文本，先 parse/Array.isArray 再操作数组；null 沿原数组错误提示/禁用，有效原文本保留，管理员可明确改 [] 后使用原表单。不放宽原 PATCH 或扩表单业务，无新增这些文件路径。 |

最小定向证明随本能力新两份 focused 入口交付：REST 证明独立两 nullable 字段被原 GET/新 Import 的 isNodeDraft 接受、值/大数/原 bytes 保持；component 证明 Import 返回 null 后真实 XrayPage→RelayPanel 立即 render，打开两 Copy 的 null source/target、Hostname 的 getDraft null、Templates 的源null和目标null四 selector。Templates 用原 inbound template 和 required 三引用的 outbound template 仅开启条件分支，核原空选/显式 no mapping/禁用条件；不调用 Copy/Relay mutation/hostname binding/template CRUD或instantiate。不得 stub 掉出错 consumer 只测投影 helper。Clients 已有 missing 呈现可在同次 null 只读检查中核，不另加旧矩阵。标准 strict typecheck 关闭共享 wire 的类型缺口；若出现本清单外的真实消费反证，交原 PM→SUP 修冻结/路径，不越权补文件或用类型断言绕过。

基础 schema 使用原 xui-draft/v1/F03/F22，不新增协议/Core/Binding/Profile 限制矩阵。完整 typed 保存可暂不可 Compile。原 enabled Binding 指向文件中已不存在的 inbound 时由原 Compile 返回真实引用错误；禁自动 detach/复制身份/改 Enable 或先清空关联。PM16 当前完整 JSON/local delete 单元已有“配置删除不撤身份、无 zero-Binding gate、显式关系编辑、dangling Compile 失败”的同一行为，故本题没有新业务例外。

## 冻结现 provider 调用、HTTP 与错误

最小服务位置为 `internal/controller/backup/draft_import.go`：`NewDraftImportService(tx drafts.TxRunner, repository DraftImportRepository)`，`ImportNodeDraft(ctx context.Context, nodeID string, source drafts.Draft) (drafts.Draft, error)`。此完整签名同时是 C27-F06 的唯一候选 name/MD heading，不再保留 `ImportNodeDraft(nodeID, file)`。narrow repository 只需已有 `GetTx` 与 `SaveTx`；复用 templates 原 Save→SaveTx 的小 adapter，不依赖整个 Template service。

一次原 WithTx 中：GetTx 精确目标→以目标 NodeID/Version+1 与 source.Document 构造完整 Draft→原 `NewReplaceService(adapter).ReplaceDraft` 一次→原 SaveTx 更新及读回→原事务 commit。外层失败返回零 Draft 与原 cause，成功只返回真实读回值。没有新的 SQL、decoder、事务框架、retry、初始化、缓存、Queue/Task 或 Compile/Push。

唯一新 HTTP 为 **POST `/api/v1/nodes/{id}/draft/import`**；path 是唯一目标，禁止 query/空白目标。body 是所选 File 的原 JSON bytes，`Content-Type: application/json`，不包 multipart、payload envelope 或另存 Artifact。`recovery.NewDraftImportHandler` 是 C02-F01 的薄附属 adapter，BuildController 注入 `Services.DraftImporter`，沿原 C02-F02 `common.DecodeJSON`，包括原固定 1 MiB body 边界、单 JSON 值和原类型错误。无新增 MIME/扩展名业务校验、上传配置或认证/RBAC 层。

成功为原 HTTP200/common `{ok:true,request_id,data}`、no-store；data 是完整实际保存六字段 NodeDraft。`ApiClient.importNodeDraft(nodeId:string,file:File,signal?:AbortSignal):Promise<Result<NodeDraft>>` 在原 draftRequest 上增加必要 File body/signal 接线：File/Blob 原 body 与原 JSON patch body 区分，响应仍 `response.text()`→lossless parse→isNodeDraft，且必须匹配所请求目标 node_id。不能复用 controllerUpload 的 `response.json()` 去损失 Draft 数字。Mock/unavailable adapter 对此新方法返回真实 unavailable。

| 失败条件 | 现错误合同与写入事实 |
|---|---|
| path/query 或 JSON 语法/类型/空 body/超原 1 MiB/尾随值 | 原 INVALID_ARGUMENT 或 API_BAD_JSON 400；不调用导入 provider |
| 既有目标、基础 schema 不符 | 原 F03 INVALID_ARGUMENT 400；可以读目标，但不 Save |
| 缺 Draft | 原 NOT_FOUND 404/cause；不建行 |
| 缺 service/dependency | 原 UNAVAILABLE 503 |
| F21/F22/SQL/事务/context 错误 | 原 code/cause，未知沿 common500；失败不返回假 saved Draft |
| 发送后断网/取消且提交结果未知 | 不声称 DB 回滚，不自动重发。保原 local，管理员沿原回读核目标实际版本 |

新代码只记录必要 op/phase/opaque node ID/request_id，保原 errors.Is/As 因果链；不用 error.Error/body/Document/secret 作新日志或公共提示。原 common API 的安全 code/message/request_id 保持；handler 的 Handle 返回原错误，writer error 使用现 join 风格。

## 冻结正常页面与本地编辑

新 `DraftImport.tsx` 仅管理所选 File 和确认，confirmed import 放在原 DraftEditor action，复用 begin/finish/active、API/Node 递增 key 与 acceptView。选择文件无需 JS JSON parse 或第二份配置 state。

1. 目标未读完、原 operation pending/Core busy 或来源无效时入口禁用。选择文件只留当前 File；显示目标 Node/文件名、整份中央及四组本地替换影响、现有 Client/Binding 仍保持及 Save≠Push。当前有本地编辑时明确提醒这些文本将被替换，确认前不 Save 本地内容。
2. Cancel/换文件/关确认不发 POST、不改 view/texts/saved/validation/preview/diff。独立确认按钮才发当前目标和文件，沿原 pending 锁住冲突动作及 Node picker。
3. parent operation 持有 AbortController，unmount/source/Node 变化走原 remount/active guard 并取消请求；晚成功/错误、忽略 Abort、A→B→A 都不能更新新工作区。文件不存在异步预解析链，不新增代际框架。
4. 成功只把实际返回 Draft 接 `acceptView({...view,draft:savedDraft})`，保当前只读 node_clients，saved=true、四文本取实际持久结果，并递增原 formsEditKey 使所有旧 form preparation 失效。正常手动 GET 再核完整 DraftView。
5. JSON/provider 失败保 view 与四 local 文本，显示原安全错误。begin 与原 Save 一样失效旧 validation/preview/diff；不能宣称失败保全部旧预览。没有假 saved、隐式 Save/Compile/Push 或后台重试。

## 首段真实接缝结果与证明边界

一次实际执行在 `.local/draft-json-import/provider/`：`main.go`、`source.json`、派前 `expected.json`、`command-r1.json`、build/run 原日志、`execution-r1.json`，以及新 `run1/controller.sqlite3`、before/saved/reopened/result/migrations。已有 `/home/capi/.local/go1.27.1/bin/go` 构建 exit0；唯一 probe execution exit0，F03 calls=1。输入/expected/source 运行后 SHA 与运行前记录一致，没有重跑/覆写原根或触及旧 DB/key。

原 app.OpenControllerDB/RunControllerMigrations→F21 显式建立本题 fixture→F22 保存目标 v17→一次原 WithTx/GetTx/F03/SaveTx→commit→关闭、重开同 SQLite/GetTx。实得精确目标 `pm14-target-2239`、v18，源文件 v9007199254740993 与源 Node 没有变成目标；目标 CreatedAt=2025-01-02、原 nonempty applied marker 保持，UpdatedAt 是 writer 本次值。完整 decoded typed Document 相等；uint64 最大值18446744073709551615、int64/ProtocolConfig/raw patch 9007199254740993、present=true/explicit null 原值保持；新连接完整 Draft 相等，只有目标一行。

fixture 的 `transport.network` 不是当前 carrier 的 `Kind`，被原 decoder 忽略为未配置 Kind；该原输入和结果保留，完整比较按 decoded typed Document，不把它当正常 Compile 输入。它进一步限定本次不是 authored-unknown-field/词法保真证明。未来正常材料使用实际 Go-cased carrier，并在独立流程核 Compile。

本次没有 Import service/HTTP/REST/UI、Controller 进程或浏览器运行，也没有证明 Node 存在/部署/运行、全部独立表保全或错误矩阵。新 SQLite 的 applied 字符串是保存保全 fixture，不代表真实节点已应用。Draft provider 不需要 SecretCodec；没有创建/读取旧 key。不能将本接缝/首冻结作为 delivered/accepted。

## 本段精确允许路径（SUP3957已授）

| 执行者与精确路径 | 最小修改/责任 |
|---|---|
| Worker：`internal/controller/backup/draft_import.go` | 原task已冻结caller/薄HTTP/同库装配/唯一路由及相关有界真实tests；不改F03/F21/F22 |
| Worker：`internal/controller/backup/draft_import_test.go` | 原task已冻结caller/薄HTTP/同库装配/唯一路由及相关有界真实tests；不改F03/F21/F22 |
| Worker：`internal/controller/httpapi/recovery/draft_import.go` | 原task已冻结caller/薄HTTP/同库装配/唯一路由及相关有界真实tests；不改F03/F21/F22 |
| Worker：`internal/controller/httpapi/recovery/draft_import_test.go` | 原task已冻结caller/薄HTTP/同库装配/唯一路由及相关有界真实tests；不改F03/F21/F22 |
| Worker：`internal/controller/app/controller.go` | 原task已冻结caller/薄HTTP/同库装配/唯一路由及相关有界真实tests；不改F03/F21/F22 |
| Worker：`internal/controller/app/draft_import_integration_test.go` | 原task已冻结caller/薄HTTP/同库装配/唯一路由及相关有界真实tests；不改F03/F21/F22 |
| Worker：`internal/controller/httpapi/router.go` | 原task已冻结caller/薄HTTP/同库装配/唯一路由及相关有界真实tests；不改F03/F21/F22 |
| Worker：`internal/controller/httpapi/router_test.go` | 原task已冻结caller/薄HTTP/同库装配/唯一路由及相关有界真实tests；不改F03/F21/F22 |
| Worker：`web/src/api/ApiClient.ts` | 原task已冻结API/File/lossless/wire与Xray确认/source/local/forms或两Copy只读nullable适配 |
| Worker：`web/src/api/types.ts` | 原task已冻结API/File/lossless/wire与Xray确认/source/local/forms或两Copy只读nullable适配 |
| Worker：`web/src/api/restApiClient.ts` | 原task已冻结API/File/lossless/wire与Xray确认/source/local/forms或两Copy只读nullable适配 |
| Worker：`web/src/api/unavailableApiClient.ts` | 原task已冻结API/File/lossless/wire与Xray确认/source/local/forms或两Copy只读nullable适配 |
| Worker：`web/src/api/mockApiClient.ts` | 原task已冻结API/File/lossless/wire与Xray确认/source/local/forms或两Copy只读nullable适配 |
| Worker：`web/src/pages/XrayPage.tsx` | 原task已冻结API/File/lossless/wire与Xray确认/source/local/forms或两Copy只读nullable适配 |
| Worker：`web/src/features/xray/DraftImport.tsx` | 原task已冻结API/File/lossless/wire与Xray确认/source/local/forms或两Copy只读nullable适配 |
| Worker：`web/src/features/xray/CrossNodeInboundCopyEditor.tsx` | 原task已冻结API/File/lossless/wire与Xray确认/source/local/forms或两Copy只读nullable适配 |
| Worker：`web/src/features/xray/CrossNodeOutboundCopyEditor.tsx` | 原task已冻结API/File/lossless/wire与Xray确认/source/local/forms或两Copy只读nullable适配 |
| Worker：`web/src/features/relay/RelayPanel.tsx` | 仅109只读sources/filter接受null；原link/Task/mutation/deploy不改 |
| Worker：`web/src/features/certificates/HostnameBindingEditor.tsx` | 只读同一入站集合find/filter，保原ready/append/确认条件；不改绑定/签发 |
| Worker：`web/src/pages/TemplatesPage.tsx` | 只读目标四selector/索引，保源可选链及显式选择/重置/required；不改CRUD/instantiate |
| Worker：`web/tests/DraftImport.rest.test.mjs` | 两个新focused入口，含原取消/ABA/forms及真实nullable consumer呈现/条件选择；不跑旧accepted矩阵 |
| Worker：`web/tests/DraftImport.component.test.mjs` | 两个新focused入口，含原取消/ABA/forms及真实nullable consumer呈现/条件选择；不跑旧accepted矩阵 |
| Worker：`docs/pm/PM14/workers/draft-json-import-materials/README.md` | 完整最小正常embedded Controller/browser可运行材料；public input/expected仅W自己的无secret例子，运行私料放自己的.local |
| Worker：`docs/pm/PM14/workers/draft-json-import-materials/setup.go` | 完整最小正常embedded Controller/browser可运行材料；public input/expected仅W自己的无secret例子，运行私料放自己的.local |
| Worker：`docs/pm/PM14/workers/draft-json-import-materials/run.mjs` | 完整最小正常embedded Controller/browser可运行材料；public input/expected仅W自己的无secret例子，运行私料放自己的.local |
| Worker：`docs/pm/PM14/workers/draft-json-import-materials/input.json` | 完整最小正常embedded Controller/browser可运行材料；public input/expected仅W自己的无secret例子，运行私料放自己的.local |
| Worker：`docs/pm/PM14/workers/draft-json-import-materials/expected.json` | 完整最小正常embedded Controller/browser可运行材料；public input/expected仅W自己的无secret例子，运行私料放自己的.local |
| Worker：自己的assigned `.local/draft-json-import/`、标准ignored `web/dist/`、`internal/controller/app/spa/dist/`（保tracked markers）、`web/xpanel-controller`，及本Task唯一“Worker交付”小节 | 原始运行根/DB/key/input/expected/logs保全、标准build；只写交付小节，不改PM合同/领域/current |
| PM：`docs/pm/PM14/README.md`、`docs/pm/PM14/REFERENCE_NOTES.md`、本Task、自己的 `.local/draft-json-import/`、`docs/pm/PM17/README.md`、`docs/pm/PM16/WEB.md` | PM14本题；PM17仅replacement handoff；PM16仅本题typed workspace；PM私有期望/DB/key独立保全 |
| PM：`docs/catalog/active_function_ownership.csv`、`docs/catalog/FUNCTION_CONTRACTS.md`、`docs/catalog/active_call_edges.csv`、`docs/catalog/API_COMMANDS.md`、`docs/core/STATUS.md`、`docs/core/ARCHITECTURE.md` | 仅下表8行字段/4边/API唯一POST和本JSON/单一保存路径；真实产品未证不预写已交，不写#1403 |

本表已由SUP3957逐路径明确授本有限段，仍按执行者单写。相比3950仅补上表三个真实 nullable 消费文件，证明放入原两个新 focused 候选入口；Clients和已有文本 reader无需产品修改。TemplatesPage原C29-F09、HostnameBindingEditor原C29-F12路径已在catalog登记，Relay等原领域provider/调用边不变；这些组件读取保存结果，不直接调用F06，不新增它们→F06的虚假边。无需改 F03/F21/F22 源码、schema/migration、主程序、构建脚本、任何旧 accepted task/私料或远端。本seed发布时Worker尚未创建；PM派前独立封存已完成，唯一Issue/Role/cwd与原创建request/result入口在下节。永久 C27/PM14、C10/F21/F22/PM17、C00/C02/F02/PM00、C29/PM16 ownership 保持。

### 精确 catalog/镜像字段

SUP3957只授以下8个Function rows的必要字段并同步FUNCTION_CONTRACTS同文项；来源filename/实际测试名以唯一产品结果为准，规划不写成已实现：

| 行 | 候选 CSV 字段及改变 |
|---|---|
| C27-F06 | name/input/output采用下表完整同文值；responsibility/calls/called_by_or_actor/debug_event/test/paths/active_owned_paths/active_worker_task/state_contract：明确完整目标替换、F02/F21/F03、File HTTP/UI/错误和实际证明路径 |
| C10-F03 | state_contract/active_worker_task：原 planned C27 consumer 更新为本次实际 supplied-tx consumer 并引用任务；原 input/output/calls/provider 代码保持 |
| C01-F21 | called_by_or_actor/state_contract/active_worker_task：追加 C27-F06 GetTx reader，注明不初始化 |
| C01-F22 | state_contract/active_worker_task：F03 经 adapter 用原 SaveTx，原 F03→F22 provider 与 UPDATE 权威保持 |
| C01-F02 | called_by_or_actor/state_contract/active_worker_task：本题一次原 WithTx；保事务 owner/行为 |
| C00-F04 | input/output/state_contract/debug_event/test/paths/active_owned_paths/active_worker_task：同 DB 注入 DraftImporter，构造不执行导入；仅追加本题实际装配及测试路径 |
| C02-F01 | input/output/state_contract/debug_event/test/paths/active_owned_paths/active_worker_task：唯一 POST/raw JSON/common200及 route_count105；仅追加本题路由路径，不改 C02-F54 DD |
| C29-F04 | input/output/calls/state_contract/debug_event/test/paths/active_owned_paths/active_worker_task：原工作区确认/保存/回读、source/local/forms隔离与 null wire适配 |

C27-F06 的 CSV 字段与 `FUNCTION_CONTRACTS.md` 同文项使用以下值；ctx/目标/source为 service 输入，File→typed 解码只属于既定 HTTP adapter，不能留两个签名：

| CSV 字段 / MD 同文项 | 完整候选值 |
|---|---|
| name / `## C27-F06` heading | `ImportNodeDraft(ctx context.Context, nodeID string, source drafts.Draft) (drafts.Draft, error)` |
| input / Input | `ctx context.Context；nodeID string（唯一明确目标path）；source drafts.Draft（File原JSON bytes经现HTTP typed DecodeJSON，仅Document为替换内容，源metadata不作目标身份/版本/时间/applied依据）` |
| output / Output | `drafts.Draft, error：原同库事务成功后返回目标完整六字段实际保存Draft（目标当前Version+1、原CreatedAt/LastApplied、本次UpdatedAt、完整typed Document）；失败零Draft并保原code/cause，不隐式初始化/Compile/Push` |

`active_call_edges.csv` 新增4条：C27-F06→C01-F02（PM14→PM00）、C27-F06→C01-F21（PM14→PM17）、C02-F01→C27-F06（PM00→PM14）、C29-F04→C27-F06（PM16→PM14）；各 caller/callee_function,module,pm 与 active_caller_pm/active_callee_pm 同永久 owner，cross_module=True、cross_pm/active_cross_pm=true。保原 C27-F06→C10-F03→C01-F22，不添加绕过 F03 的 business Save。C00 仅构造注入，不为构造添加运行边。旧导出边/成果保持。

API_COMMANDS 仅新增 POST 表行和本题完整行为/错误单元；ARCH 单一保存生成路径只增本入口；STATUS 原 Draft导入未交表述仅在真实产品已证后精确关闭 JSON 部分，YAML/其它格式与 mask 仍分开。535 Functions、ID/kind/points/pm/ownership、模块划分及 Reference pin 不改。首冻结不作 current 已交声明。

## 最小实现交付与 PM 独立验收安排

Worker 交付必要源码、Reference 实读/复用位置、focused test/typecheck/正常 build 原 argv/exit、完整 runnable 材料和原成功失败/fixture/DB/key所在私料入口。材料需从标准 `web/build-production.sh` 的真实嵌入 SPA/`cmd/xpanel-controller` 跑本能力，目标是当前已保存 Node，披露自己的 fixture 初始化和不可连 SSH 准备；不以 mock/component/helper seam 或 exit0 代产品流程。

新 backend tests 只测本 caller/HTTP/实际装配；原 `TestBuildRouter` 的 route-count assertion 必须过。Web 两个新 focused mjs 入口按当前 Vite/React-test-renderer 模式运行；原 typecheck 与生产 build 为相关必需检查。不跑全仓、旧 exporter、mask/Core网络/VM或全部旧 accepted 矩阵。

PM 必须在派 Worker 前于自己的新材料中准备并封存**不同于 provider 与 Worker 的 literal 输入和完整 typed 期望**，不得读 Worker 期望或旧 accepted 私料作 oracle。候选独立输入用自己的 target/source/other Node、不同元数据/大数/顺序、原 target Version 超 JS safe integer、已有独立 Client/Binding/A/B/历史 marker；固定期望是 target-current+1、source Document 持久语义与目标 metadata，不能从实际输出回填或让 runner 自动制造。本PM先根据现typed/Compiler/持久provider复核独立fixture最小可Compile依据后派工，不运行旧provider或accepted矩阵。

一个有界正常 proof run 至少包含：

1. 新自有 DB/key、标准生产 binary 和 browser；正常 Node→Draft GET、原四组 local 编辑（包括非法未保存文本）；选独立完整 JSON、Cancel 验零 POST/零 DB/local保持，再确认实际 POST 原 file bytes→actual saved NodeDraft→页面四组实际回读。完整 typed 值/数值 token/metadata、其它 Draft/Client/Binding/A-B/history/applied 按封存期望与 before 核。
2. 保同 DB/key，正常停旧 Controller并核退出，起新 PID、新 browser profile；不另 Save，正常 GET/四实际文本再次读取导入结果与版本，完成 original form/text编辑→Save→完整现有14字段 Compile（含原service_identities/relay_outbounds）。保存允许尚不可 Compile：可在同预定流程记录一个真实 dangling/未配置失败，再原编辑明确修正，禁止偷偷改 oracle或把失败当成功。
3. 第二份预定不同 literal 文件覆盖 typed null 列表及 RawPatch present/null/值，确认保存、原 GET/四文本保持 null，真实 Xray立即Relay呈现与原两Copy source/target、Certificates已保存TLS目标读取、Templates已保存源/目标选择不异常；仅本题GET/打开选择，不执行 Copy、Relay写/部署、证书绑定/签发或模板写/实例化。条件selector的完整null分支用上表focused component证据补齐，不复建这些旧业务产品矩阵。原文本明确编辑列表/Save/Compile仍沿正常链。这个必要新输入补共享wire范围，不唤醒或重验旧 accepted。

component/fetch 材料只证取消/晚结果/ABA/忽略 Abort/现表单 preparation失效，不能替代以上正常产品链。PM亲验报告分开列正常 UI/同DB新进程、完整值与状态保全、错误与组件 seams；任何失败保原根/输入/期望/命令/日志，按原 PM→SUP 的真实增长触发停止裁决，不无界增加证明/返修。单次允许范围/原材料失败与未验点不可改名抹平。未来 PR 由 integrating PM 审查、独立判断、必要返修/merge和域/current收口，完整目标到那时才可 delivered。

## 可运行材料最小接口

W的setup.go/run.mjs必须能读调用者给的外部input/expected、原primary/null文件、编辑文本和新独立运行根；不得在runner生成或回填expected，不读取PM私料开发。公开例子用W自己的literal，只定义相同材料接口供PM复用。fixture input JSON包括target/other Node实体、credential、initial_target/initial_other/primary/nullable六字段typed Draft、clients/bindings、a_marker/b_marker/revision_id/edit_tag；Node/Client/Binding字段沿现Go实体大小写。setup使用新DB/key与现migrations/repositories，披露固定时间/applied/历史/独立账本与A counter的fixture准备；A用本地独立traffic_counters fixture不启动Node/Agent/Core，不称真实采集或节点运行证明。

expected文件是派前独立literal：documents(initial_target/initial_other/imported/edited/nullable/restored)完整typed Document；versions为各次明确保存的精确int64；metadata为明确目标/原CreatedAt/LastApplied及实际writer UpdatedAt规则；compile列当前14字段和本次源/身份/映射/支持Core预期；cancel与独立表/otherDraft/A fixture保持规则。调用入口只读其原bytes。PM自己的第一份准备稿发现UI direct与非法/缺失VLESS payload，未派W/运行产品；旧根封存不改，新正确literal按freedom与每个VLESS decryption/flow写定，最小Compile依据是当前源码，不是复跑产品或从输出造期望。无须W读PM旧/新期望值；普通接口接线方法由W自主选择并写README原argv。

派前封存的外部材料使用下列字段名和形状；这里仅公开接口，不公开任何PM literal值。W五材料60052d78和唯一Worker段145bfe9e已交回，cancel/preserve/numeric_tokens/service-relay数组断言已接且第一自有新接口正常自检passed；3979 PM终包审查发现setup额外Kind限制不兼容原封存；SUP3980下875bb01e三材料已闭合合法Kind与纯中心无SSH准备并首集成，PM原一次正常独立亲验已passed。调用者原期望不修改或投影，不能把W自有例子通过当全部外部接口已闭合：

- `credential` 为 `ID/Name/Kind/Username/PlainSecret`；Kind沿现Go CredentialKind合法范围，W自有private_key例子不构成调用者限制；Node/Client/Binding仍取现Go实体字段。当前setup已移除额外Kind guard，保原Codec/repository的password/private_key合法范围；run在任何setup前核独立仅lo/无外向route和listener，HTTP/CDP排除fixture SSHPort，以capi原HOME/CODEX_HOME正常启动。调用者literal不改。
- `a_marker` 为 `client_id/node_id/uplink/downlink`；`b_marker` 为 `client_id/uplink/downlink/version`。以当前本地counter/Controller B usage、水位、immutable history schema准备非零标记并披露，不能因未匹配JSON字段而静默写零值。`b_marker.version`不是当前usage/history/watermark的列，原输入补充字段保全且明确未消费，不为它新增业务列或传播规则；本次版本证明仍取目标Draft五次保存的精确版本。
- `expected.documents` 六个stage已是完整typed Document，原bytes只读，不能由实际输出回填。`expected.metadata` 为 `node_id/created_at/last_applied_revision/updated_at_rule`，不得重新编码成另一套字段丢失约束。
- `expected.versions` 为 `initial/after_primary_import/after_explicit_edit_save/after_nullable_import/after_restore_save`；它们分别对应 `initial_target/imported/edited/nullable/restored`，不能用stage名直接取不存在的键。
- `expected.compile` 为 `required_fields/node_id/core_type/target_version/api_address/selected_client_id/stat_identity/inbound_id/outbound_ids/service_identities/relay_outbounds/nullable_before_explicit_restore_error`。完整14字段实际响应与源/身份/路由映射按这些预封值核，空service/relay保持原provider的null/空边界，不将fixture计为空业务成员；预封的optional失败期望与实际未执行边界分别报告。
- `expected.cancel` 是 `import_POST_count/DB_changes/local_text_changes` 的对象；`expected.preserve` 是 `other_draft/tables/node_A/applied` 的对象；`expected.numeric_tokens` 是数组。读取器不能按旧样例的string/count结构删去这些断言。

W可继续选用一个外部 `--edits` 包装或独立文本argv；PM只从原封存编辑文本和输入组装调用包装，不改变literal或typed期望，也不从W结果制造新oracle。正常原Basic Submit应先核完整local结果再Save，不能用文本覆写隐藏原表单失值。W公开例子按相同键名使用自己的literal，所有先前运行的原input/expected/root和失败继续保留；修复读取/观察材料属于原首完整结果，不增加产品路径、Role、业务或PM proof次数。

W3963/3965请求的公开类型补充：`preserve.other_draft/node_A/applied`均为string约束描述，`preserve.tables`为string[]表名；固定验证仍是other Draft完整六字段、原schema/所有独立表行/BLOB和原applied指针/revision保全，不解析描述文字去跳过约束。`compile.service_identities/relay_outbounds`均为数组，不是count；本fixture无成员，实际provider的null/[]边界如实记录并核无成员，不改响应。`numeric_tokens`为string[] JSON数字词元（成员为JSON数字词元字符串），按完整typed保存值/精确版本/原File bytes及相应阶段核，不把source metadata词元要求进target metadata。`nullable_before_explicit_restore_error`为string错误code期望，原cause与common运输映射按源码；未执行optional失败则明报未验。以上没有公开PM的任何Node/Client ID、数值、时间或私料原件。

## SUP3980原有限段续任依据与接续记录

SUP3980已明确同PM/同W下一有限段，原SUP3957精确权限与3966创建区间/原结果保留。连续性收益：本PM刚核完整typed合同、同PM原派前九件seal、W首产品/五材料/断言和五nullable消费者，3979反证定位到setup额外Kind限制；此小段与原一次正常proof的输入接线直接耦合，立即换任会重复这些必要理解。现已完整定向读正常root/config/start、polling→auth→Dial实际路径，优先用可用的既有Linux运行环境完成无SSH准备，不重审未变provider/Compiler/Reference或另建链。

SUP3980启动时的可靠性依据：原PM绑定/唯一branch6196b356、Sol/max/never-full/capi和原W145bfe9e clean、同turncompleted/null/fullqueue空已fresh核；W单写已交清、仍未accepted。原九件seal hash/0400/来源未变，PM在launch前保proof=0，没有unknown请求、输出回填期望或把W passed冒PM亲验。原3966首input/request/result/执行权/归档证据保持，SUP3980当时三区间与实际正式指令同文。SUP自身换任与本PM适任分开；本次只有可定位的材料兼容与运行环境准备，不沿旧SUP依据无限续任。

失效点：材料条件按完整源码闭合后，首完整集成和原一次独立正常proof首passed/needs-fix结果即checkpoint交稳定SUP，由SUP处理turn落实同能力下一有限段或唯一同任务接续。新停令/关键业务或删除取舍、owner/单写冲突、mask重复、nullable清单外反证/新增产品路径或业务、改seal需求、新材料反证或实质返修增长、unknown/上下文可靠性下降均提前交回。本段不自动第二W正常run、第二PM正常run、换W、PR/merge、远端或第二能力，不因未消耗一次run而扩大试错。

前任thread `01a1b455-57ec-70d3-9cf8-297f3ae67797` 因上下文可靠性下降交回3966并停止产品判断/集成/新运行，其原 `pm3957/pm-handoff.md`/checkpoint/准备稿/提交及失败原址保全。本PM沿原 `pm3966-successor-{request,result}.json`实际finish，一次takeover-complete报告3973及旧归档complete保留。同一W按实质v3 send完成五材料和唯一新接口自检，delivered3977/终HEAD145bfe9e及passed事实不改。3979材料Kind静态反证及三依据保存在 `pm3966/pre-run-interface-checkpoint.md`；3977/3978已handle审查/交回和自然终态，未accepted W。该段实际received SUP3980并handled3981，按上述明确段修原材料；不是等待用户再审批，也不修改旧创建区间或原结果。首完整独立结果仍由PM亲验并交SUP，当前首集成与原一次独立亲验passed/proof=1，首结果已到界。

## PM首集成与原一次独立proof当前状态

2026-11-07，PM在原分支首cherry-pick产品01f21792形成cc8d8f58；随后只取875bb01ecdf0c1b850620a721823ca1545fecf12的最终五材料，形成0b545a1d88aca6b6c72469a82008efd01dd86df4。22产品/测试文件与原W产品逐文件hash一致，五材料与终包逐byte一致；SUP3980本次仅setup/run/README三文件修正，公开input/expected和W旧2008文件hash/mode保持。原W取得233a162a合同后已静态/语法/setup build和空namespace检查exit0，没有新增W正常run，合法Kind及真实Controller/Chrome子PID/CDP运行留给PM原一次亲验。

PM完整审查原产品/spec/diff/provider-consumer、公开外部材料shape和原九件seal/原包装，3979额外Kind限制在保原Codec/repository范围与独立Linux仅lo无外向运行环境下闭合；不新增产品开关、不停原polling或复验旧provider/Reference。原8行精确字段与4条真实calls边及MD镜像已随首产品集成同步，535 ID/永久owner/kind/points/模块/Reference pin不改，原独立状态和accepted文档保持。

当前proof_run_count=1，唯一原计划正常根assigned `.local/draft-json-import/pm3966/proof-run1`已保留首passed及全部原件，禁止覆盖。本人完成focused检查、标准production Controller和新setup自构建，在build源48bb6c4efe9e43b5882c5f802f146b994c963740使用原九件0400封存及原包装亲跑正常File→同DB-key新PID/profile→原Basic/四文本Save→完整14字段Compile→null五消费者/显式恢复及全独立状态保全。Native exit0/phase complete/13.728s与PM原封存逐值、全库和完整artifact独立复核一致；SUP3980首结果已到界并以checkpoint3986交稳定SUP；当前SUP3986落实同版有限收口，不追加第二PM/W正常run或远端测试。

## 首独立结果与到界接续建议（SUP3980）

2026-11-07T09:02:24.980093Z，PM本人在原唯一分支用原派前九件seal和原编辑包装完成一次正常独立proof，native exit0、phase complete、13.728s、PM独立结论passed，proof_run_count=1。源为48bb6c4efe9e43b5882c5f802f146b994c963740；22产品/测试与原W产品01f21792同byte，最终五材料与875bb01e同byte，Driver SHA256 41cb1ff8ed2f60fb700e7999cf5ecd8a1e6bdef08c89880cd288a92d9eb76236。原所有失败、旧准备稿/封存/根/refs/消息均保留，原seal的proof=0仍是派前快照，不改写为新计数。

完整独立结果：Cancel零import POST/零DB变化/四组exact local保持；两份File原bytes经正常确认POST实际保存，完整六字段target与原六stage typed期望的全部适用值逐值核。目标四次保存各currentVersion+1，CreatedAt/applied保原目标，UpdatedAt在本次真实DB writer时间窗；source metadata不写回目标。保同DB/key正常停旧进程后以新Controller PID/profile无另Save完整回读；原Basic Submit先核完整四组local、无文本覆写，再Save/Compile；nullable保持持久null/四文本，实际五消费者只读路径及原显式恢复Save/Compile通过。两次原Compile完整14字段、原source/client/stat/Binding/outbound/显式route约束与validation.valid=true/warnings0，service_identities和relay_outbounds实际均null、无成员，完整响应原值保留。

全值保全：before/cancel/imported/reopened/edited/nullable/restored七份snapshot，65项schema、29表45行及所有BLOB逐值核；Cancel与before全库相同，reopen与imported全库相同。28独立表和其它Draft完整六字段不变，目标仅document/draft_version/updated_at三字段按四次显式保存变化；Node/Credential/Client/三Binding、独立A/B、水位/history/revision/applied保持。实际HTTP仅2 import POST+2原Save PATCH+2原Compile POST，均200，无Copy/Relay/证书/模板写。Controller PID1837234→1837610，Chrome PID1837258→1837627；四主进程均UID1002/同独立仅lo namespace，exit0且fresh /proc无，精确新根无残留进程。所有原九文件hash/0400/uid1002和原包装hash在运行后未变。私有原input/expected/DB/key/full value比对只由PM保管，SUP/W不得读取；公开checkpoint只给完整核验结论和安全元数据。

未验/限制：optional nullable-before-restore Compile失败未执行；b_marker.version无现存列、原输入保留但未消费；A counters及历史/applied是本地fixture，不证明Node/Core/Agent/SSH/实际应用或采集。Templates四条件selector、required/__none__/重置与晚结果/ABA/表单代际仅focused真实组件证据，不冒正常browser全业务；正常五消费者已读但未执行其写动作。原typed normalization与any/float64限制不扩，#2232/mask暂停及所有accepted保持。W旧passed属于W，875bb01e本次只有材料静态/空namespace准备、没有第二W正常run；SUP3980首结果交回时W仍delivered、未accepted/归档，PR/merge及完整能力交付当时未执行；当前收口权限及正式结果入口见下节。PM能力接受与归档始终由SUP负责。

SUP3980首结果时的到界反思及建议（已由SUP3986落实，原判断保留）：建议SUP在处理turn明确同PM下一有限收口段，只在当前产品源码不变、首proof仍有效前提下完成唯一产品PR/最终review与必要检查、W验收和Git/Role收口；当时不自行执行。连续性收益是该收口直接依赖本人刚核的原seal/终包27文件、8行字段4边及一次完整私有proof；立即换任会重复这些必要接口/保全判断和准确证明范围。当前可靠证据是原owner/单写/唯一branch、875bb01e自然completed/null/fullqueue空、原9件不变、当前实际全链/全值/全部进程退出及无unknown，源码/材料没有扩大。一次补充文档校验的列表格式TypeError被末尾diff命令掩盖、文档提交先行，已明确保留该技术错误并在任何build/正常launch前补齐完整源/字段/byte检查，不把exit0冒产品证明；首正常结果另经原封存全值复核。下一失效点为该单能力完成交付或任何新用户停令、owner冲突、source/范围/材料增长、需改seal/再跑、unknown或上下文可靠性下降；届时交回，不沿本次passed自动扩段或第二run。SUP若选择唯一同任务接续，可直接按本Task和公开checkpoint复用本次同版结论及原件，归档不构成业务gating。

## SUP3986同版唯一产品收口区间与续任依据

正式指令 `sup3986-2239-unique-pr-product-closeout` 已由PM实际理解并handled3987。SUP完整核读首独立checkpoint3986，决定同一PM在已验源码不变的基础上完成唯一产品PR、最终spec/产品/文档review、适用已有证明与必要检查、正常合并/main同步、原W14-2240真实验收归档，以及#2239/#2240和#1081本JSON能力收口；#1081仍为领域tracking。产品与setup/run/input/expected不变，仅原精确文档权限内修正文义；另明确授PM只整理材料README中W交包时点的阶段句，不唤醒W做纯文字。

```json
{
  "scope": "沿原PM14-2239/#2239/assigned/唯一分支，在SUP已核3986首完整独立proof passed的同版产品基础上，完成已有精确权限内文档收口、唯一产品PR/最终review及正常合并/main同步、原W14-2240接受归档和本能力Git/Issue/资源保全交清，以完整PM能力delivered交SUP；不建新W或第二链、不跨第二能力。",
  "end_condition": "唯一产品PR合并、必要current/领域/API/catalog与Task完整整理，原W已由PM真实验收并归档或明确原机械待办，原Issue/分支与保全责任交清，完整PM能力delivered及证据交稳定SUP；SUP在处理turn核全目标、接PM生命周期并实际落实项目下一有限段或唯一同任务接续。真实依赖且独立工作穷尽则准确交回，机械归档pending不挡已交清职责。",
  "review_triggers": "新用户停令或关键业务/删除决策，原owner/单写冲突，产品或setup/run/input/expected需变化、证明source不匹配、需要第二正常run/改seal、新反证或实质材料范围增长，unknown/上下文可靠性下降；提前交SUP，不自动扩段或第二能力。"
}
```

连续性收益：本段直接依赖本人刚完成的完整typed/provider-consumer/27文件/8行4边审查和原seal全值亲验，复用这些同版证据可完成实际交付。当前可靠证据：d9b84ce3及remote同版clean、main仍原基线、产品22文件与01f21792同blob且执行四材料与875bb01e同blob；首proof原9件0400与包装不变、全链/全值/独立状态及进程退出已经核实，无新反证或unknown。下一失效点：上述区间到完整能力delivered即到界，或任一review_trigger提前触发；需要修改产品/执行材料或第二正常run时交SUP，不在收口段自动修代码、改seal或跨第二能力。

最终产品/文档与证明适用性由integrating PM独立判断，W delivered与PM首passed不自动等于accepted。唯一PR、exact head/merge/main、W真实验收/原生归档、Issue关闭及保全责任分别取[#2239](https://github.com/wcyws/xui/issues/2239)、[#2240](https://github.com/wcyws/xui/issues/2240)和原终包/消息箱实际记录；当前文档保能力、合同与证明边界，不预写未来合并或归档结果。原W交付正文、3966/3980原区间、原失败和原件均保留。

## 唯一Worker分配与交付

唯一Worker任务Issue已建 [#2240](https://github.com/wcyws/xui/issues/2240)，Role `W14-2240` 直属PM14-2239；assigned `/work/xui/.worktrees/w14-draft-json-import-2240`，detached seed `58a2c801d4cb2c7f128b375606b74fa8f31bbbb5` 已由PM在原唯一分支发布。PM自己的不同literal/完整typed期望与最小Compile来源已派前封存，最初准备稿保全；不把类型展开称产品运行。原生request/result与首非空input/三区间/模型权限/持久列表核验入口为PM assigned `.local/draft-json-import/pm3957/worker2240-{request,result,verification}.json`；唯一实际thread `01a1b495-1ee5-77d1-aee0-dfc13f6f2fe1`、首turn `01a1b495-1f73-75e1-90d3-bce0736432de` 已核持久nonfork/no-parent、Sol/high、never/full，首次自检回PM，完整源码采用随交付核。W只改上表产品/材料与自己的.local、标准ignored产物，以及下方唯一“Worker交付”小节；Task合同/PM领域及共享文档仅PM写。W不建branch/PR/helper，完成后正常delivered/final，PM独立处理证据，accepted不是自动结果。

### Worker交付

W14-2240 首完整产品提交：`01f21792d0b4bf3cb2a88f753cb181ff14222458`；同接口五材料提交：`60052d782dfc1759d1a3cb8da83ecf95d408b451`。由 assigned detached seed `58a2c801d4cb2c7f128b375606b74fa8f31bbbb5` 原地提交，精确27路径，无branch/PR/push/merge/helper或第二Role。直属稳定PM14-2239；原创建者三区间已在首次 `.local/draft-json-import/worker-startup.md` 核实并报告 implementing。实际本人native独立持久nonfork/no-parent、capi自有环境、Sol/high、never/full核验见同目录 `identity.json`，未重复create/register。

完整主链已接：raw File→POST `/api/v1/nodes/{id}/draft/import`→原 DecodeJSON/common error/cause→一次原 WithTx/GetTx→target-current+1→原 F03 NewReplaceService 的 Save→SaveTx adapter→actual saved Draft→原 REST lossless parse→原 Xray begin/finish/active/key/acceptView/source/local/forms链。仅完整source.Document参与替换，目标CreatedAt/LastApplied和writer UpdatedAt保留，不初始化或修改独立身份／Binding／A-B／history。两列表各自array|null，Patch仍数组，四文本持久null；两Copy、Relay、Hostname、Templates四target selector及原索引只取空只读集合，原无引用允许、required、显式__none__、重置与选择业务保留。

**实际源码采用。** 只读授权Reference cached六完整单元及units/diff，并核整文件和单元SHA256未变：fixed `2730e4d071ae7d05225d44930463fccfa89b630e`、原fresh `e535df03745c5ad003ae48e812024eb5fdc2124d`，没有新查latest或移动pin。OutboundsTab `mutate`/`importOutbounds`（195–205/300–323；fresh197–207/302–325）采用选择与显式确认分离，落实于新DraftImport，排除JSON Number parse／append／clone列表；XrayPage `onSaveAll`（194–217）采用显式提交边界，直接沿现DraftEditor动作链，排除balancer healing／循环检查；useXraySetting `saveMut`/`saveAll`（248–264/286–288；fresh253–269/291–293）采用实际成功才保存／失效原则，直接复用acceptView与formsEditKey和Node/API remount，不建第二saved state；backend `SaveXraySetting`（27–44；fresh57–77）采用原错误传播和显式保存，排除unwrap修复／Core前置／stats或DNS默认路由，fresh多出的RewriteDNSOutboundQTypeZero不引入。本库实际直接调用 `drafts.NewReplaceService`、`storecore.Transactor.WithTx`、`storedrafts.Repository.GetTx/SaveTx`；adapter沿 `templates.copyDraftTx`，HTTP沿原recovery/common、REST沿draftRequest/response.text/lossless-json，nullable呈现沿ClientsPage现 `?? []` 和Templates已有可选链。新UI保留fixed SHA/单元/GNU GPL v3来源说明，原GPL正文/既有标注未改。

**检查原命令与结果。** 私有原日志统一在 assigned `.local/draft-json-import/`；源码检查后仅材料／测试／本小节变化，标准产品binary仍是下列build的原产物。

| 原 argv（assigned root） | 实际结果与原日志 |
| --- | --- |
| `/home/capi/.local/go1.27.1/bin/go test -count=1 -v ./internal/controller/backup ./internal/controller/httpapi/recovery ./internal/controller/app ./internal/controller/httpapi -run '^(TestDraftImport.*\|TestBuildControllerDraftImport.*\|TestBuildRouter)$'` | 首exit1：新backup/HTTP和TestBuildRouter105通过；新app fixture缺Node导致失败，`go-focused-r1.log`保留 |
| `/home/capi/.local/go1.27.1/bin/go test -count=1 -v ./internal/controller/app -run '^TestBuildControllerDraftImport'` | 补本测试现Node/credential fixture后exit0，`go-app-r2.log`；实际同库装配／router／GET通过 |
| `node web/tests/DraftImport.rest.test.mjs` | exit0，`rest-r1.log`及最后去掉无意义条件guard后的`rest-r2.log`；原File body/signal、独立两null、精确大数／fraction／target和错误 |
| `node web/tests/DraftImport.component.test.mjs` | 最终exit0，`component-r3.log`；真实Xray/两Copy/Relay/Hostname/Templates含四条件selector、无引用／required／__none__／reset、取消／pending／late／ABA／source／form失效。首两轮本测试标签／缺Template source字段失败原`component-r1/r2.log`保留；此项是transport seam证据 |
| `npm --prefix web run typecheck` | strict exit0，`typecheck-r1.log` |
| `PATH=/home/capi/.local/go1.27.1/bin:$PATH web/build-production.sh` | 标准production/嵌入Controller build exit0，`build-r1.log`；原npm audit／bundle-size等提示保留，未运行audit fix或扩改依赖 |
| `/home/capi/.local/go1.27.1/bin/go build -o .local/draft-json-import/setup docs/pm/PM14/workers/draft-json-import-materials/setup.go` | exit0，`setup-build-r1.log` |
| `git diff --check` | exit0；精确27路径已核，本小节外Task原文与seed相同 |

**可运行材料与自己的正常结果。** 五文件接口和原命令在 [materials/README](draft-json-import-materials/README.md)。setup只准备全新自有fixture DB／随机持久key，使用原migrations/repositories；snapshot只读全schema／table／row／BLOB；expected模式只用原Go types读调用者预先封存的文件，不读取产品结果或写expected。runner用标准built `web/xpanel-controller` 和真实Chrome原页面／控件，读取外部不可变input/expected、primary/null原bytes、明确编辑文本、新root。公开input/expected全是本W自己的无secret literal；原filename/argv/hash、实际HTTP／截图／进程／全状态在私有root，不读PM/provider/accepted input/expected/DB/key。

首三根 `normal-r1`、`normal-r2`、`normal-r3` 的全部原成功／失败／input／expected／DB／key／日志保全：r1/r2正常取消和导入回读通过，后续CDP不能读取File POST／no-store被evict而timeout，未冒称后续成功；材料改为透明被动native-fetch观察原File和实际response clone，原fetch参数／Promise／结果不替换。r3原bytes、同DB/key新进程回读和原Basic Save通过，真实Compile因W自己额外VLESS `worker_literal` 被原parser拒绝。只读自有root诊断原cause见 `compile-diagnostic-r1.log`；完整原 `parseVLESSProtocolConfig` 明确仅decryption/flow字符串。只修自己的预定义公开input/expected及新external文件（不是从输出回填，也未改产品validator），旧原件仍在原根。Compile原响应改用独立序号保存，避免两个响应互相覆盖。

本任在原checkpoint3960/3961向唯一PM报告真实材料缺口与上下文自查：三区间／owner／单写未变，续任仅已定位示例修正后的normal-r4一次有界完整运行，新unknown或负担增长即decision交回，不滚动扩段。该次原命令为：

```sh
node docs/pm/PM14/workers/draft-json-import-materials/run.mjs \
  --input docs/pm/PM14/workers/draft-json-import-materials/input.json \
  --expected docs/pm/PM14/workers/draft-json-import-materials/expected.json \
  --primary .local/draft-json-import/worker-example-v2/primary.json \
  --nullable .local/draft-json-import/worker-example-v2/nullable.json \
  --edits .local/draft-json-import/worker-example-v2/edits.json \
  --root .local/draft-json-import/normal-r4 \
  --setup .local/draft-json-import/setup --binary web/xpanel-controller
```

实际exit0、`normal-r4/result.json` passed及`normal-r4.log`：正常取消零POST／整DB和四非法local不变；原File bytes精确相等、完整typed／int64 target-current+1／目标metadata；Controller PID99922→100298、Chrome99944→100332新profile同DB/key正常回读；原Basic编辑／四文本Save和两次原完整14字段Compile；第二文件null持久／GET／四文本、立即Relay、两Copy源／目标读取、Certificates保存TLS读取、Templates源／目标选择及原文本恢复Save／Compile均通过。完整schema和每表每行／BLOB、other Draft／Client／Binding／独立A-B fixture／history/applied保持；只target Document/version/UpdatedAt随每次明确Save变化。两Controller和两Chrome均native exit0，最终/proc核无残留PID；两Compile完整原body分别`compile-1.json`／`compile-2.json`。

**未验与接续。** A只是新本地traffic_counters fixture，history/applied是明确fixture；不证明真实Node应用／采集。未运行Node/Core/Agent/SSH/remote/VM/NAS，也未恢复mask或唤醒／重验#2237/#2235及旧accepted。conditional Templates完整分支是上述实际component证据，正常browser是独立真实产品链；两者不互代。PM自己的独立封存输入／正常proof、源码审查、集成／接受／merge和领域/current文档仍由稳定PM14-2239接续；本W仅delivered原首完整结果后自然结束，不代PMaccepted，不追加run或第二能力。原全部私料只在本assigned `.local`保全，不入Git/GitHub。

**最新首完整包／第一新接口本任到界。** 原3965因公开类型缺项blocked、3969按types-v2安全交回及四材料diff均在原checkpoint／safe-return-types-v2.md／safe-return-metadata.json保全，未将旧r4称新接口或PM验收。8c83583e公开类型已核；可靠稳定PM实际换绑后的实质指令 `pm2239-w2240-3966-material-first-interface-v3` 明确结束停新增，仅授权五材料接清／预先封存自有bytes／必要语法与setup build／一次第一新接口正常自检首结果交回。received3974、handled3975；完整本任依据在自己的 `material-v3-start.md`。

实际receipt最新公开Task `4e4cca466f3db6da3b5db40912feb89e29a49d95`，SHA256=`fa5191fac2b6f01cf5d40b48b75704be4c3201d233d7fcd13ad1ccd61b66557a`，完整当前权限／27路径／材料接口／末节区间已读。未checkout/cherry-pick该版本或覆盖PM合同；本assigned Task在Worker段之前保持seed原字节。PM集成应保其4e4cca4最新合同，合入本唯一Worker交付段，不以本detached旧seed Task覆盖PM正文。当前self仍唯一thread `01a1b495-1ee5-77d1-aee0-dfc13f6f2fe1`、turn `01a1b4dd-7e3b-79a1-b56a-fc920a5876a7`、Sol/high、never/full、原assigned／detached链，无helper或重复Role。

五材料现在接清：PlainSecret、非零A node/client counters／B usage／watermark／immutable history及明确未消费b_marker.version；lossless直接读原完整expected、Go只读typed Document比较值和精确五版本键／目标metadata；cancel三成员分别核零POST／零DB及完整四local；preserve描述不解析去跳过，tables成员核存在且全schema／独立行／BLOB／other完整六字段／applied与revision固定保全；numeric_tokens string[]按原primary/null File字节及各适用typed持久值／目标版本核，不把source metadata词元要求进target。Basic Submit原完整四local先核后Save，后续文本不覆写掩盖form失值。两Compile都保完整14字段、所选Client/stat/inbound／outbound ID和原明确source route映射；service/relay预期为无成员数组，实际provider null/[]边界记录，不改响应成count。optional nullable-before-restore错误code只保留原期望并明报未验，未新增失败run。

本次五材料SHA256（与封存时及运行后逐字节相同）：

| 材料 | SHA256 |
| --- | --- |
| `README.md` | `48da16a784bd54cb1b6c1864581735a385af574992d33128b83b6c5463eeaf15` |
| `setup.go` | `8c9db48a5040849ed99f38ee2b200ee05109ff78977bf7322da6bb5c13d44510` |
| `run.mjs` | `194b8c85b45d90b75fd59eabe201557559935b31db829ecf573a4d7a9b8d0ef5` |
| `input.json` | `fe7b3f9dae8fb016b9b4a117f6a73c21e30d2b0aaf4443cb6f50cefa8e50e72f` |
| `expected.json` | `276e0300e11a1b33ebed3a4ab85886fc8f2675f53d5dbcecd837888532f110f1` |

自有新seal `.local/draft-json-import/interface-v3-seal/` 中input/expected/primary/nullable/edits五原bytes及manifest均在运行前0400封存，来源为W原独立作者literal及公开接口键适配，Document期望未改值、不取产品输出或PM私料。manifest记录来源／hash／mode、当时唯一运行根尚不存在及first-interface run count=0；运行后原源／hash／mode未变。新root为 `.local/draft-json-import/normal-interface-v3-first/`；与旧r1-r4和seal分开，未覆盖任何原根。

必要新增checks原argv：`node --check docs/pm/PM14/workers/draft-json-import-materials/run.mjs` exit0（`syntax-interface-v3.log`）；`/home/capi/.local/go1.27.1/bin/go build -o .local/draft-json-import/setup-interface-v3 docs/pm/PM14/workers/draft-json-import-materials/setup.go` exit0（`setup-build-interface-v3.log`）；`git diff --check` exit0。完整argv/exit见 `material-v3-checks.json`。旧focused Go／REST／实际component／strict typecheck／标准production build复用原通过版；本次只改五材料，不重跑旧矩阵。标准 `web/xpanel-controller` hash与safe-return时相同；新setup binary原件另存不覆盖v1或旧setup。

唯一第一新接口正常自检原argv：

```sh
node docs/pm/PM14/workers/draft-json-import-materials/run.mjs \
  --input .local/draft-json-import/interface-v3-seal/input.json \
  --expected .local/draft-json-import/interface-v3-seal/expected.json \
  --primary .local/draft-json-import/interface-v3-seal/primary.json \
  --nullable .local/draft-json-import/interface-v3-seal/nullable.json \
  --edits .local/draft-json-import/interface-v3-seal/edits.json \
  --root .local/draft-json-import/normal-interface-v3-first \
  --setup .local/draft-json-import/setup-interface-v3 \
  --binary web/xpanel-controller
```

实际只执行一次，exit0／result.json passed、phase complete（同级 `normal-interface-v3-first.log` 保原stdout）。正常Cancel三零与全DB／四local保持、两原File bytes、完整typed值及五精确int64版本／目标metadata、同DB/key新Controller/browser回读且整DB零写、原Basic完整local／Save／两次14字段Compile、null真实Relay／两Copy／Certificates／Templates只读链、明确原文本restore Save／Compile和全独立状态均通过。数字74/82仅核原文件源metadata，uint64/raw大数及目标五版本按适用stage核；numericEvidence保存实际阶段。b_marker.version原值明确unconsumed。两Compile的service_identities/relay_outbounds均实际null、无成员，compile-1.json/compile-2.json保存完整原body；optional error期望仍not executed。

Controller PID766783→767152、Chrome766806→767183，四进程均native exit0且最终/proc核不存在；无在途产品请求／材料writer或Controller/browser控制冲突。原HTTP／截图／整schema表行BLOB／fixture DB/key／setup操作与hash在唯一新root保持；首passed已在checkpoint3976准确交稳定PM。没有第二修正run、追加产品修复、Node/Core/Agent/SSH/远端/accepted/mask运行，五消费者与provider代码未变。

首完整同接口结果现在由W delivered交稳定PM14-2239后自然结束；实际最终HEAD在同级 `material-v3-delivery.md` 和消息箱终包报告取得。只五材料commit及本唯一Worker段更新，不建branch/PR/push/merge。不把W自检、组件seam或本地A/applied fixture当PM独立proof／真实Node应用。PM独立源码审查／首集成／原seal一次正常proof／验收和下一有限段仍由可靠稳定PM执行；本任到界，不自行追加run或扩段。


**SUP3980同W材料最小兼容包（本次到界）。** 直属稳定PM实质指令`pm2239-w2240-3980-kind-compatible-materials`本任三区间已核，received3982／handled3983；实际fetch --no-prune并完整取得公开Task233a162abb471261b1e9fad8cf9a602805758cd1，SHA256=`3f3f171f22f81548b49f4678f7c14ab306b5f4d6bb482912e0e3907bc09e42c9`，README／REFERENCE_NOTES当前#2239段同版已读。原assigned／稳定W14-2240→PM14-2239／唯一thread／Sol-high never-full和detached链不变；live当前turn01a1b513-a376-72f3-9a29-1c9b8e8ae1bd正常。续任收益／可靠性／失效点及首次status在自己的`kind3980/start.md`，不重复Role/helper/分支/PR，不读PM私料。PM集成时保持233a162a当前合同前缀，仅合本Worker段；本Task前缀仍逐字节等于原seed。

本次实际材料commit **`bda9a4d64783d70d29a97a88a83af8cc99ce8baf`**（原HEAD145bfe9e→此commit），仅`draft-json-import-materials/setup.go`、`run.mjs`、`README.md`三文件，68行加入／14行移除。setup仅去额外private_key-only材料guard，仍直接现SecretCodec.Encode→原credential Repository.Create→原validateCredential，password/private_key合法范围及正常密文／Node端点／全部fixture不改。run在任何setup模式、建root／DB前核独立netns／唯一启用lo／loopback地址与路由／无gateway、default、TCP listener，失败直接停准备；HTTP与明确CDP端口从18080–18084排除两fixture SSHPort，可选HTTP同样不得冲突。正常Controller／Chrome仍是原binary和真实browser，同原DB/key再起新PID/profile，材料记录并核其UID/netns，沿原stop/cancel/cleanup；清掉本进程中HTTP/HTTPS enable/bind/port环境覆盖以让既有config实际使用这两个端口。README给完整sudo/unshare/ip/setpriv回capi、保HOME/CODEX_HOME的标准build／setup-build／外部argv，无新产品开关、proxy/SSH mock/LD_PRELOAD、provider/schema或断言改变。

本次完整实际source采用：`cmd/xpanel-controller/main.go` runController/buildControllerGeneration→`app.StartController`，现ControllerConfig/LoadControllerConfig无停polling参数；`NewProductionNodePollingScheduler`→`ScheduleNodePolling`即刻poll→`PollNode`／`ReadNodeSnapshot`→ConnectionManager.Run/GetConnection→AuthResolver.ResolveAuth→Dialer.Dial/dialRaw。完整相关函数／当前配置与startup、credential types/create/repository、现runner启动/port/PID/close单元已定向读；hash在`kind3980/source-hashes.json`，全部产品source未改。password构造原ssh.Password，dialRaw直接net.Dialer.DialContext后原ssh.NewClientConn；原自有invalid private-key例子只能在原authenticationMethod解析密钥时于dial之前失败，不能作为公共Kind限制或password无SSH依据。采用真实Linux网络边界，不绕过resolver/dialer/SecretCodec，不删产品业务；本能力原公共Reference完整源码／采用排除与GPL沿上文未变版复用，不重跑provider或accepted。

必要检查均原exit0：`node --check docs/pm/PM14/workers/draft-json-import-materials/run.mjs`；`/home/capi/.local/go1.27.1/bin/gofmt -d docs/pm/PM14/workers/draft-json-import-materials/setup.go`无差异；`/home/capi/.local/go1.27.1/bin/go build -o .local/draft-json-import/kind3980/setup-kind3980 docs/pm/PM14/workers/draft-json-import-materials/setup.go`（独立新artifact，未执行）；README完整命令及空namespace准备脚本`sh -n`；`git diff --check`。argv/stdout/stderr/exit与setup binary hash在`kind3980/checks.json`。原focused Go/route105/REST/真实components/strict typecheck/标准production build复用01f产品未变版，不跑旧矩阵。

仅一次必要**空namespace准备核验**：`sh .local/draft-json-import/kind3980/empty-namespace.sh`，与README同bootstrap，仅把正常runner参数替为从现run.mjs逐字取networkIsolation/localPorts/processIdentity函数的只读空环境检查；不是Controller/browser正常proof或mock/helper seam。实际sudo unshare→ip lo up→setpriv capi：parent net:[4026533405]／new net:[4026533639]，PID1469989 uid1002/gid0、CapEff0、自有HOME=/home/capi／CODEX_HOME=/home/capi/.codex；只有lo和127.0.0.1／::1原本地route，tcp/tcp6 listener均空，公开原fixture SSHPort1排除后HTTP18080／CDP18081。原stderr为空、native exit0，/proc PID已无，匿名namespace无持久名或活进程；原argv／完整内核输出／来源hash与cleanup在`kind3980/empty-namespace-check.json`／`empty-namespace.stdout`／`empty-namespace-cleanup.json`。

本次五材料hash：

| 材料 | SHA256 |
| --- | --- |
| `README.md` | `bd19079e1046014e34e0432215a8e2cfbb26e1bb43baf8c42c86c80b5da69ef4` |
| `setup.go` | `1af462a0f1626392aa985a46f40bf7f962a0a0fb63d100898c99c45984037146` |
| `run.mjs` | `41cb1ff8ed2f60fb700e7999cf5ecd8a1e6bdef08c89880cd288a92d9eb76236` |
| `input.json` | `fe7b3f9dae8fb016b9b4a117f6a73c21e30d2b0aaf4443cb6f50cefa8e50e72f` |
| `expected.json` | `276e0300e11a1b33ebed3a4ab85886fc8f2675f53d5dbcecd837888532f110f1` |

**保全与准确未验。** 22产品／测试逐字节等01f21792；原public input/expected值、hash、mode未改。原interface-v3-seal五件+manifest0400与所有normal-r1/r2/r3失败、r4旧接口成功、normal-interface-v3-first原passed／DB/key／input-expected／HTTP／日志／browser目录原件共2008非修改文件按`kind3980/preservation-before.json`逐件核hash/mode未变；`preservation-check.json`记当前五材料／22产品／标准binary hash。旧setup／build原件不覆盖。本段**零setup建DB／零Controller／零Chrome／零SSH／零新增正常run**；只空namespace self PID核验，正常Controller/Chrome子PID继承／实际CDP／合法password正常流程尚未运行，不把旧v3 passed当本修正已正常验过。保原File bytes／五精确version／全typed与target metadata／Cancel三零／Basic全local先核Save／两次完整14字段Compile／null五consumer／显式restore与全schema／独立表行BLOB/applied断言；optional nullable失败仍未验、b_marker.version仍明确未消费、A/applied仍fixture不证明Node应用。

本任最小包与此唯一Worker段分别commit；实际Task commit／最终HEAD／完整delta在同级`kind3980/delivery.md`及终包消息箱report。W delivered稳定PM后自然final，无在途正常产品PID／请求／单写冲突，不自开第二段／新run。PM负责独立审查、首集成及其原派前九件seal的一次正常embedded proof和accepted/merge；本交付不代PM验收，不恢复mask/accepted/provider、Node/Core/Agent/remote/VM/NAS，不push/PR/merge。
