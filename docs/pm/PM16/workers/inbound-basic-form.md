# 已有 P0 入站基础编辑 — #1855

当前后继 [#1861 XHTTP完整字段与唯一XMUX表单](xhttp-inbound-form.md#pm-独立验收与交付)已在同一local文本和原Save/Compile/显式Push接入；本基础表单行为与原证据保持，其他完整protocol/transport/security/Profile仍后继。

[#1863 WS5/gRPC8完整传输表单](ws-grpc-inbound-form.md#pm-独立验收与交付)同样在原local文本上接入，基础提交与新传输编辑相互失效旧表单；原公共consumer回归通过，其他边界取该任务，本旧合同/证据不扩大。

合同 v1。能力 [#1855](https://github.com/wcyws/xui/issues/1855)，tracking [#5](https://github.com/wcyws/xui/issues/5)，母目标 [#1403](https://github.com/wcyws/xui/issues/1403)。integrating PM `PM16-1855` 直属 `SUPERVISOR`；唯一正式 Worker `WORKER-PM16-1855` 直属 PM。唯一产品分支 `codex/pm16-inbound-basic-form-1855`，源基线 `190d2a9fa7f1b0f69f478739fbb691bd7c8b09d2`。本任务与同轮产品PR承担整段交付，不把组件或测试当完成。

PM assigned `/work/xui/.worktrees/pm16-inbound-basic-form-1855`；Worker assigned `/work/xui/.worktrees/worker-pm16-inbound-basic-form-1855`，从含本冻结文件的提交分配 **detached** 工作树，不建第二分支/PR。Worker初始 `gpt-6.1-sol/high`、never/full，普通有界UI/既有provider集成用DELIVERY默认档；后续实际难点按原会话新turn升档，不中断重建。真实thread/turn/config及冻结commit由本次Issue启动回执和PM `.local/pm16-inbound-basic-form-1855/worker-created.json` 引用。

## 唯一启动与直接依赖

Worker完整读 [docs/README](../../../README.md) → USER_REQUIREMENTS/DELIVERY → 本任务；取 PM16 [README](../README.md)/[WEB](../WEB.md) 的 Draft workspace、API及生产构建，PRODUCT产品定义/P0/高级配置与用户身份/中心保存与节点应用，ARCHITECTURE总体框架/单一生成路径/依赖方向，CONFIG_FIELDS 9.1及默认路由。catalog完整读C29-F04/F05、C02-F17/F18/F19/F20、C10-F01/F02/F05/F06、C17-F01适用行与同文镜像/相关direct edges；无API route变化。

实际读取 `web/src/pages/XrayPage.tsx`、`web/src/api/{types,ApiClient,restApiClient}.ts`、`DraftRevisionsPanel`/`DraftDiffPanel`；只读 `internal/controller/drafts/{types,document,patch,validate,preview,frozen_compilation}.go`、HTTP原handler及 `internal/xraymodel/ir/{types,normalize,validate,resolve}.go`、`compiler/minimal_routing.go`。Reference实际起点及采用/拒绝见 [REFERENCE_NOTES](../REFERENCE_NOTES.md)，Worker自己实际读 adapter 和 modal基础/载入/保存区，不仅复述摘要；原checkout不改。

真实链：现Node list → 当前同一份本地 `texts.inbounds/outbounds` → C29-F05基础编辑 → C29-F04同一份texts → 用户原 `patchDraft` → C02-F18/C10-F02/F22 → 原GET/SQLite重开 → 原Validate/CompileFrozen/BuildNodeIR/CompileNode → 用户原Deployments Push → 本次revision/SSH/SFTP/CLI/UDS/Agent/官方Core。F05是本地consumer，不虚构直接HTTP calls。PM04身份/Binding和PM10 A/B均独立，只读复用。

## 用户行为与完整输入输出

- 当前Xray工作区增加独立基础区，用户明确选择本地typed Draft里**已有** VLESS/Hysteria2入站（实际id/tag/protocol展示），再打开基础编辑。id/protocol只读，不新增/删除/复制/重排或切协议；四组原JSON入口、rich/mock及历史/Diff入口保留。
- 采用局部编辑区/对话框，只有 `tag`、`listen`、`port`、`default_outbound_id`；按钮明确“提交到本地Draft”，仍未中心保存。取消保原四组文本；原 Save 成功才显示中心持久保存/尚待显式Push。不新增HTTP接口、DTO、持久源、自动保存/Push或UI Core JSON生成器。
- 输入以**当前本地文本**为准，含尚未保存的protocol_config/transport/security/sockopt/final_mask/xmux/Profile/UI字段；不得从旧GET对象重建inbounds。用现 lossless-json，提交只改目标的明确变更字段，其余入站/顺序/字段/数值token与absent/null保持；无变化提交保原文本。没有编辑的可选字段不隐式补空值、trim或归一化。opaque ID原样。optional listen/default的absent/null/空值可原样保留；改变为明确空字符串按现typed provider，UI不编造新默认。基础字段形状不匹配或不可解析的inbounds明确阻止打开/提交，保原文本。
- 默认出站只来自**当前本地 outbounds** 的实际ID/tag/protocol，空引用明确“无显式默认映射”；当前缺失引用显示原值/缺失，不自动选择首项/直连。outbounds不可解析/结构不匹配不给候选并阻止本次基础编辑，不丢引用/原文本。只做选择/数字输入所需检查：编辑port必须整数1..65535；未编辑值原样，重复tag/port、缺Profile、dangling default和raw管理冲突由原后端校验/编译报告，不自动修复。
- 最小失效边界：打开时绑定目标入站和当前inbounds/outbounds文本；任一相关JSON手改、Node/入站切换、API目标改变、原Save/重读/恢复开始或返回后，旧表单不能覆盖当前文本。可以直接关闭旧编辑区；pending禁用表单与相关动作，无新增请求或重试。其他组文本改动保留，表单提交只更新inbounds；无效其他组继续保输入及原Save禁用事实。真实HTTP/SQL失败保已经提交的本地文本/其他组输入。卸载及目标/API切换隔离迟到响应，不能重开旧表单或把旧保存当新对象。
- 本地表单提交与JSON编辑沿原语义清旧validation/preview/Diff；validate/compile仍读后端**已保存**值，未保存form不称已编译/已应用。last_applied只说明中心最后确认。原显式Push才新冻结并改变Core监听/路由；保存不写身份/Binding/策略账本/applied/history，不创建revision/Task/SSH/F12/Apply。

普通技术已由真实Reference和provider自主冻结；无待用户业务选择。完整协议/transport/security表单、Profile来源及相邻产品目标仍后继，无本题债。业务/fallback/兼容代码无删除授权。

## 精确单写与保全

Worker独占产品路径：

```
web/src/pages/XrayPage.tsx
web/src/features/xray/InboundBasicEditor.tsx
web/src/features/xray/inboundBasicFields.ts  # 仅确需局部转换
web/src/styles.css                         # 仅本表单样式
web/tests/XrayPage.component.test.mjs
web/tests/InboundBasicEditor.component.test.mjs
```

Worker不写tracked文档，证据/Reference/反证/检查及最终连续commit写自有 `.local/inbound-basic-form-1855/`，PM串行写本任务文档全部章节；构建既有ignored产物允许，依赖版本不改。新local/ignored包含缓存/工具元数据/临时文件/空目录/raw symlink必须完整保全清单，不只选日志；尽量全部放assigned `.local`，环境变化精确记录，不在shared或父目录另散资源。

PM独占文档：`docs/pm/PM16/{README,PLAN,REFERENCE_NOTES}.md`、本文件、`workers/draft-workspace-ui.md`仅新增consumer/剩余表单边界、`docs/pm/PM17/README.md`仅本次Draft consumer链接/保存语义；`docs/core/STATUS.md`当前协调/已有能力/主链表单事实、`docs/core/ARCHITECTURE.md`仅本表单经原路径事实。

PM独占catalog `docs/catalog/active_function_ownership.csv`及镜像`FUNCTION_CONTRACTS.md` **仅C29-F04/F05**完整input/output、本次基础字段/failure/state/test/task/calls/caller/responsibility；`active_call_edges.csv`仅F04→F05实际组件consumer正边及F05无直接后端的负边校正。原F04 HTTP边不变、owner/Function/points不变，基础子集不标成完整协议编辑器。不得改API_COMMANDS、其他catalog行或其他PM合同。

禁止其他tracked路径，尤其DTO/API/Go/database/IR/Compiler/deployment/Node/migrations/go.mod/package依赖。确需其他路径先给PM实际理由/最小delta，PM沿Supervisor确认，不先扩写。所有shared/旧local/旧树/ref/bundle/VM/Reference与assignment指定旧资源保留，不接管旧PR或独立role-mailbox维护。无辅助agent授权。

## 最小证明、通信与收口

Worker以公共组件交互证明实际载入对象、取消/坏本地JSON/形状错误/缺引用/相关文本变化/切换/原保存失败保输入、未编辑字段lossless保持和两P0选择；原Xray保存/恢复/Diff相关回归、typecheck及production build。按实际行为验证，不造全协议矩阵/覆盖率；构建/日志保本cwd。首次实际集成证据 report checkpoint给PM，继续实现；最后提交连续commits和短映射，report delivered后自然final，不等待accept/自归档。

PM独立：正常Controller executable/嵌入SPA/生产SQLite，披露新真实Node、已有两P0 typed入站/outbounds及当前身份/Binding、有效A/B准备。实际网页选择/改四字段→原Save/GET/同库进程页面重开，两P0保存/Compiler消费通过；只改变目标明确字段/合法version/time，另一入站/高级参数大数absent/null/其他本地组/身份关联账本applied历史保持；真实SQLite trigger保存失败保原输入。单条新鲜VLESS路径原Compile输出tag/listen/port/default路由，原显式Push前旧监听仍可用，Push成功新监听可用/旧监听拒绝，实际默认出站可判定结果变更。system-manager隔离与真实Core边界明示，不重验旧VM/1852/1849/1835 fixture或全HY2/unknown矩阵；只复用生产工具链。

统一 `/work/xui/tools/role-mailbox/role-mailbox`，DB `/work/xui/.local/role-mailbox/state.sqlite3`；规则只引[DELIVERY](../../../core/DELIVERY.md)，操作只引[通信](../../../core/CODEX_ROLE_WORKFLOW.md#通信等待与续跑)。Worker首核真实thread/turn/model/effort/权限/cwd/detached/HEAD、自有capi HOME/CODEX_HOME/config/auth和sudo、独立列表可见及规则版本，写STARTED并report status。PM独占Worker管理。重要提醒先attention，沿原目标处理逐条handle；checkpoint非审批，只等下级时结束turn。

唯一产品PR和同轮文档/catalog/Issue/tracking由PM验收合并。Worker自然completed/final→accept→archive精确读回，全新local/ignored完整保全后normal回收；旧保全资源不动。PM自身全新资源清单和小映射交Supervisor，全能力及尾项完成才delivered并自然final。

## 实现与独立验收证据

Worker已自然返回完整集成包，实际连续提交 `f11e38b41682b81ea321c8ea22762c43a54f6865`（父冻结 `a2664340`）由PM集成为 `203785de`。仅六个获准前端路径；本地表单与四组JSON同源，相关文本/pending关闭旧编辑，Node/API remount与原操作active guard隔离迟到响应。公共两P0/no-op/取消/lossless/缺引用/坏JSON/失败/恢复/Diff检查及typecheck、production嵌入SPA构建通过；PM实际复核diff并独立运行两公共组件检查通过。HTTP transport模拟证据与PM亲验生产证明分开记录，不以组件PASS代替生产验收。

生产准备实际核到：VLESS protocol_config仅接受decryption/flow，HY2仅接受version=2；证明脚本最初附加未知payload键被原Compiler拒绝，已在本ignored证明原位纠正为合法protocol payload、现存sockopt字段与raw patch大数/null。产品无自动修复或provider改动，未知/错误本地值仍保持并由原Compiler报错。所述lossless局部payload保全已由组件交互验证；真实Core主路径采用可编译输入，不以坏payload假称成功。

规则同步已实际fetch/read并正常merge #1857 到assigned分支，无Worker在途：唯一Worker最新turn completed/error=null且有final，未为纯文档取版唤醒；小回执见 [#1856](https://github.com/wcyws/xui/issues/1856#issuecomment-5978136649)。普通技术与必要证据组织继续由PM自主。最终生产/PR/Worker与全新资源终态由本次Issue终包引用。

PM实际独立终验 PASS：正常 `web/build-production.sh` 构建Controller并服务嵌入SPA，生产14migrations/SQLite。新隔离Node合法当前Client/双P0 Binding、两真实Freedom marker出站及显式有效A/B、TLS测试证书、原成功基线Push和历史/raw计数是预备输入。浏览器两P0分别改四字段，合法尚未保存protocol/sockopt与另组raw编辑保留；SQL trigger使原PATCH500，四组文本/version/applied及全部14中心表、Node库/runtime/历史bundle/SSH counts保持。移除trigger后的两次原Save仅改Document/version/time，原Validate/Compile消费保存监听/default映射，保存窗2.28秒内零隐式SSH/Apply。

同库正常Controller重启和新页面重开保持四组/version/time/原applied；原Push前旧VLESS监听真实返回 `route-A!`、新监听未开启。用户原Deployments Push接受精确Task，原CLI/UDS/Agent/固定官方Core真实运行后手动Refresh为succeeded/applied，新127.0.0.2端口返回 `route-B!`、旧监听关闭，两P0应用JSON监听/default均一致。身份/Binding/A-B/贡献历史、原bundle字节保持，Draft编辑version/time不被applied更新改变。仅systemctl/busctl新per-node wrappers/proot隔离宿主；SSH/SFTP、sudo chroot CLI、Agent/Core/proc/API及VLESS网络转发真实。未扩大为Bootstrap/宿主systemd/HY2认证runtime/全协议或unknown矩阵；旧fixture/VM未重跑。

最小证据：PM独立两公共组件、原恢复/Diff回归、正常build及 `TestInboundBasicEmbeddedSPAOriginalPush` PASS/10.37秒。终验脚本/attempt日志及全部新资源只在本任务ignored证据根完整保全；具体入口 `.local/pm16-inbound-basic-form-1855/pm-acceptance.md` 与 `.local/t/b-3097690060/{production-proof.json,browser-proof.json}`。唯一产品PR、Issue/tracking、Worker自然final→accept→精确archive读回/全新资源保全/normal回收及PM资源小映射的最终事实统一取 [#1855](https://github.com/wcyws/xui/issues/1855)，不预写merge/生命周期成功。

## 后继 Hysteria 表单消费

[#1867](hysteria-inbound-form.md#pm-独立验收与交付)在同一local `texts.inbounds`增加已有Hysteria2/Hysteria timeout与完整Masquerade八字段，实际Version只读、对象/成员presence与数字token保持。原本表单/JSON/history/restore/Diff和原Save/Compile/显式Push不改；PM独立新生产SPA/SQLite的新表单保存/失败保输入/同库重开/Compile与一条原网页Push→真实HTTP3 status/header/body和原合法/错误身份新连接通过。原合同/ownership与历史证据保持，专用认证/TLS/Profile/文件分发/出站仍后继。

## 原 Basic 的 VLESS 协议参数 consumer #1953

[#1953](inbound-vless-protocol-form.md#pm-独立验收与交付)在原目标/打开/取消/Submit 内增加 decryption/flow 协议组，与原四基础字段一次回同 local。普通 protocol_config 两 string Keep/Set/Unset/敏感摘要与 password 复用现控件，非对象/absent 保原 JSON且原基础仍可用，Hysteria2 保持；原 editGroup/formsEditKey/相关目标文本与两生成 guard 沿用。原 Save/同 DB-key 新 Controller/new browser 两实际控件回读/原 Compile 投影真实中心身份，flow用于实际绑定用户，UUID/stat/Binding/A-B历史保持；原 renderer 省略空值且 Compile 不校验全部 Core 取值。完整本题材料/独立验收与剩余边界取新任务，原 #1855 四字段/网络证明不扩，不恢复本旧任务的完整资源备份指令。

## 原 Basic 已有 VLESS 组合 consumer #1955

[#1955](inbound-combination-form.md)在原 Basic 目标/对话框/Submit 内增加 transport/security 显式组合，与原基础和协议字段共同回同 local；最终未改组完全保持，实际改变组才清已知 typed arms 并建唯一空 matching arm，unknown/另一侧/协议/高级字段保持。WS+REALITY仅本次实际改变时阻止并保选择供显式纠正，坏组保基础/协议可用，警告不回显敏感参数。现 matching 专用表单补齐后，原 Save/同 DB-key 新 Controller/new browser 实际 Kind/字段控件回读/原 Compile 中心身份保持；原失效/两生成 guard、Save 失败保 local、保存前 Compile 读旧不变。完整本题合同/随交 source/PM 亲验及边界取新任务，旧协议/创建/基础/网络验收不扩；id/protocol/身份 Binding/出站内部 service_uuid/provider 保持，完整协议转换/Relay/Profile/网络 Push仍后继。
