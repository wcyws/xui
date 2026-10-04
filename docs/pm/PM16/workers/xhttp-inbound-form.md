# 已有 VLESS/XHTTP 入站与唯一 XMUX 表单 — #1861

后继 [#1863 WS5/gRPC8完整传输表单](ws-grpc-inbound-form.md#pm-独立验收与交付)复用同一local文本、字段控件与lossless局部回写，XHTTP/XMUX原行为和公共consumer回归通过。新能力不改本provider/历史证据，也不唤醒本已accepted Role或重跑本运行树。

合同 v1。integrating PM `PM16-1861` 直属 `SUPERVISOR`；唯一正式 Worker `WORKER-PM16-1861` 直属 PM。能力/任务 [#1861](https://github.com/wcyws/xui/issues/1861)，tracking [#5](https://github.com/wcyws/xui/issues/5)。原完整指派 `/work/xui/.local/supervisor-xhttp-form-20261004/assignment.md` 适用；本合同不覆盖上位 current。仅本次已有 VLESS/XHTTP 的表单结果，涉及 C29-F04/F05 与 C29-F07 的 XMUX 子集，永久 owner/点数不变。

PM assigned `/work/xui/.worktrees/pm16-xhttp-inbound-form-1861`，唯一产品 branch `codex/pm16-xhttp-inbound-form-1861`，源基线 `6e04ca156d6c7de58aa7c72d6f9e81b2d862571b`。Worker assigned `/work/xui/.worktrees/worker-pm16-xhttp-inbound-form-1861`，由 PM 从含本合同的提交分配 **detached** 树并返回连续提交，不另建 branch/PR。初始 `gpt-6.1-sol/high`、never/full：原 provider 与 Reference 已核清，普通有界 UI 集成使用 DELIVERY 默认档。实际冻结 commit/thread/turn/config/列表回执取 #1861 与 PM `/work/xui/.local/pm16-xhttp-inbound-form-1861/worker-created.json`。无辅助 agent。

## 到哪里结束

用户在现 Xray 工作区明确选择**已有** VLESS/XHTTP 入站，用常用/高级表单编辑完整27字段与原唯一六字段 XMUX，提交到当前同一份 local typed Draft，沿原 Save、同库/页面进程重开、Compile、Deployments 显式 Push，使实际官方 Core 的 XHTTP 新连接配置改变。PM 亲验这条生产入口后完成唯一产品 PR、必要 current/catalog、Worker验收归档与全部生成资源保全/正常回收；整段完成才向 Supervisor delivered。

不新增/删除/复制/重排入站，不改 ID/protocol/transport.Kind，不切协议/transport，不扩出站/security/其他 advanced/Profile。JSON、基础表单、历史/恢复/Diff/rich/mock 全保留；无业务/fallback/历史兼容删除授权。PM06-1859 已 accepted，只读复用现 provider 与原收口证据，不唤醒旧 Role、不重跑其 fixture/VM；独立1856及维护1821/1840/1842不接管。

## 启动、真实 provider 与 Reference

完整读 [docs/README](../../../README.md) → USER_REQUIREMENTS/DELIVERY → 本任务；PM16 [README](../README.md)/[PLAN](../PLAN.md)/[WEB](../WEB.md) 的本能力、Draft workspace/API/production executable；PRODUCT产品定义/P0/高级配置与身份/中心保存与应用/不可违反边界；CONFIG_FIELDS传输与安全分层/完整C14.1；ARCHITECTURE总体/单一生成路径/依赖方向。完整适用catalog：C29-F04/F05/F07、C10-F02/F06、C02-F18/F20、C14-F05、C16-F07/F08；CSV与镜像等义内容读一次，direct edges核实际调用。直接读 PM06 [完整字段合同](../../PM06/workers/xhttp-inbound-fields.md)与[Reference](../../PM06/REFERENCE_NOTES.md)，原[基础表单](inbound-basic-form.md)/[工作区](draft-workspace-ui.md)消费者合同。规则只引 current，Worker不读/管理/等待 Zcode。

先自己实际读 [Reference](../../../core/REFERENCES.md) 与 [本次源码选择](../REFERENCE_NOTES.md)，共享 checkout只读：3x-ui `2730e4d071ae7d05225d44930463fccfa89b630e` 的 `frontend/src/pages/inbounds/form/transport/xhttp.tsx`、`schemas/protocols/stream/xhttp.ts`、`lib/xray/stream-wire-normalize.ts`；官方Core `5ca6f4b7d4dc20a881d4330e498892697627ec0c` 的 `infra/conf/transport_method.go` SplitHTTPConfig/Build、`common.go` Int32Range/ParseRangeString 与 `transport/internet/splithttp/{hub,config,dialer}.go` 的对应消费。采用字段分组与可理解输入，拒绝自动seed、按side/mode清值、互斥自动清除、默认值回写与legacy迁移；不复制其业务代码。

实际源码起点：`web/src/pages/XrayPage.tsx`、`features/xray/{InboundBasicEditor,inboundBasicFields}.tsx/ts`、现 `lossless-json` 用法与受影响公共组件测试；只读 `drafts/types.go`、`transport/{transport,xhttp,xhttp_range,xhttp_validation}.go`、`advanced/xmux.go`、`compiler/inbounds.go` 与原保存/编译/Push consumer。

真实链：C29-F04 **当前texts.inbounds** → C29-F05 XHTTP表单及其C29-F07唯一XMUX字段 → 同一texts → 原 `patchDraft`/C02-F18/C10-F02/F22 → SQLite/GET → C10-F06同次冻结当前Document与PM04身份/Binding → BuildNodeIR/VLESS typed carrier → C14-F05 + C16-F08 → Compiler → 原显式Push新revision/SSH-SFTP/CLI/UDS/Agent/Core。表单没有直接HTTP、后端validator或最终Xray JSON生成器；持久业务真值仍是原Draft。

## 用户操作与 presence

- 在原基础区旁挂独立 XHTTP 区；用户先选当前local中已有 `protocol=vless` 且 `transport.Kind=xhttp` 入站，展示实际 ID/tag/protocol/transport，只读身份。不能从旧GET对象重建当前文本。
- 常用区包括 Host/Path/Mode；高级区按 padding、session/sequence、uplink、server/client tuning 分组，再包含独立 XMUX 六字段。折叠只改变可见性；所有27+6字段均可表达，Mode/obfs/placement改变不清其他值。标清客户端专属字段在入站只保存/输出，不宣称服务器消费；Headers是客户端请求头，NoGRPCHeader与入站NoSSEHeader不同。
- 每字段以 **Keep original / Set value / Unset** 明确操作：打开默认Keep，显示原absent/null/显式空/false/0/类型；Keep完全不写回。Set才写明确值，Unset仅删除该字段键；不自动把null写成absent、空、false或0。Mode也可保持原absent/null/empty；明确Set可选四mode或空字符串，后端原empty→auto解释不回写。XMUX使用同级原对象，若缺失/null，仅在用户明确设其成员时建立对象，无默认成员；Unset不隐式清整个对象或另一个互斥成员。原XMUX typed Go值在后端保存后正常输出默认零字段属于既有provider语义，不伪称后端保留原词法。
- “Submit XHTTP to local Draft”只提交明确差异，取消或无变化返回原文本。使用现lossless parse/stringify，保其他入站、顺序、非编辑字段/未知字段、其他三组、numeric tokens与range string文本；未编辑未知/非法组合不自动修复。局部 JSON 排版可变，值/类型/presence保持。重复/未知业务字段交原后端处理。
- 相关inbounds文本变动（含基础提交）、切Node/目标/API、原Save/重读/恢复或任何workspace pending，使旧编辑立即失效；复用原 remount/disabled 与绑定原文本机制。其他组改变不由表单覆盖。取消不改local；提交与原JSON编辑同样清旧validation/preview/Diff但不保存/应用。保存失败保已经提交的local文本；原目标迟到响应不污染新对象。
- 只检查当前表单输入必要形状/整数表示；坏inbounds数组或所选transport/XHTTP/XMUX对象形状无法编辑时保JSON并显示问题。无新缓存/API/poll/retry/自动Save/Push/第二配置源；后端完整组合校验和真实错误保持。

## 完整字段输入输出

精确 wire 是 `inbounds[].transport.XHTTP` 的以下 **Go-cased** 字段，最终Core小写字段由原renderer产生。

| 字段 | Set value输入 | 约束与消费说明 |
|---|---|---|
| Host、Path、Mode | 原样string；Mode空/auto/packet-up/stream-up/stream-one | 主机/路径/模式；不trim/default |
| Headers | header key/value行，明确空对象也可设置 | map[string]string；新增/删行只在此字段Set时生效，后端拒绝Host键 |
| XPaddingBytes | integer或range text选择 | int32 scalar或原范围string |
| XPaddingObfsMode | 明确true/false | 入站padding |
| XPaddingKey、XPaddingHeader、XPaddingPlacement、XPaddingMethod | 原样string，placement/method可建议官方值 | 空值保留，官方实际组合校验仍后端 |
| SessionIDPlacement、SessionIDKey、SessionIDTable | 原样string，可建议官方placement/table | table/length用于客户端session生成；入站保真 |
| SessionIDLength | integer或range text | int32 scalar或原范围string |
| SeqPlacement、SeqKey、UplinkDataPlacement、UplinkDataKey、UplinkHTTPMethod | 原样string，可建议官方placement/method | 方法非白名单；GET及header/cookie上行的mode约束交后端 |
| UplinkChunkSize | integer或range text | 客户端分块，入站保真 |
| NoGRPCHeader、NoSSEHeader | 明确true/false | 前者客户端；后者入站SSE回应 |
| ScMaxEachPostBytes、ScMinPostsIntervalMs、ScStreamUpServerSecs | integer或range text | int32；分别入站packet上界/客户端节流/stream-up时序 |
| ScMaxBufferedPosts | 十进制integer文本 | 完整signed int64，BigInt/现lossless number保持精确 |
| ServerMaxHeaderBytes | 十进制integer文本 | signed int32；负值保真输入交后端真实错误 |

XHTTP六个range字段的integer分支必须是JSON十进制整数 `-2147483648..2147483647`；range text分支保空串、signed integer或left-right文本（含负端点、逆序、原正号/零），各端点int32；不排序、trim或改string→number。必要输入形状校验可用小型转换，不复制Go组合validator。无意义对象/array/小数/指数不能冒充integer。`ScMaxBufferedPosts`与XMUX keep-alive为 `-9223372036854775808..9223372036854775807`；不经JS Number，未编辑numeric tokens保持。

同级 `inbounds[].xmux` **原唯一来源**：`maxConcurrency/maxConnections/cMaxReuseTimes/hMaxRequestTimes/hMaxReusableSecs`为原string输入（可空/signed integer/范围文本，不转换成JSON number；原C16-F07只检真实互斥，非法范围不由新UI修复）；`hKeepAlivePeriod`为signed int64。一个字段设值不修改另一字段，不造 `transport.XHTTP.xmux`、enableXmux、extra或downloadSettings。前端不新加XMUX理论validator。

## 精确单写与资源

Worker仅以下产品路径（不需要就不创建/改）：

```
web/src/pages/XrayPage.tsx
web/src/features/xray/InboundXHTTPEditor.tsx
web/src/features/xray/xhttpFields.ts
web/src/features/xray/InboundXMUXFields.tsx
web/src/features/xray/InboundBasicEditor.tsx
web/src/features/xray/inboundBasicFields.ts
web/src/styles.css
web/tests/XrayPage.component.test.mjs
web/tests/InboundXHTTPEditor.component.test.mjs
```

原basic editor/helpers仅本能力必要复用，原行为保持；样式仅本表单。不改依赖/lockfile、API/Go/backend/Save/Compile/Push/provider。若确需package测试注册或同目录命名，先给PM实际理由，由PM在assignment内冻结精确delta，超范围交Supervisor。

Worker不改tracked文档；Reference/验证/反证/最终提交和**全部**新local/ignored/空目录/raw symlink及外部生成资源映射写assigned `.local/xhttp-inbound-form-1861/`。尽量将工具cache/TMP/XDG归此目录，已存在共享缓存只读复用，新资源完整清单保全，不擅删；原shared/local/ref/bundle/VM/c002/1498/H-R全部保留。

PM串行单写assignment允许文档：PM16 README/PLAN/WEB/REFERENCE_NOTES/本任务；原basic/workspace仅当前consumer与剩余边界链接；PM06 README仅UI交接；STATUS/ARCHITECTURE仅本次链/未交边界。CSV与MD镜像仅C29-F04/F05/F07本XMUX子集的input/output/responsibility/state_contract/test/paths/active_worker_task/calls；active_call_edges仅真实UI边及reverse。没有HTTP所以API_COMMANDS/backend合同不改，永久owner不变。

## 最小证据与正式收口

1. Worker以公共组件交互证明全部27+6字段可表达，关键absent/null/空/false/0、int64大数与number/range string类型/逆序保持；only target/explicit fields改变、取消/no-op、相关文本/pending/目标失效、坏JSON/形状保输入、mode/obfs折叠不丢值。原Xray consumer通过实际form→同texts→原Save，至少一个真实失败transport保已提交local；原基础/历史/恢复/Diff行为不破坏。HTTP模拟与生产证据分开。
2. 现有typecheck/build与受影响两公共组件/原基础检查足够，不新建测试工程/全量lint/覆盖率或重做1859 renderer矩阵。首次真实consumer证据 `checkpoint` 给PM后继续；最后连续commits、命令/结果/反证/完整资源清单 `delivered` 后自然final，不等待验收/自归档/合并。
3. PM在fixed产品head独立核真实diff/调用/数据流，亲验正常production executable嵌入SPA/14生产migrations/SQLite：由**新表单**准备代表性现代host/path+padding/session变化及原XMUX→原Save→同库进程/新页面重开→Compile→原网页显式Push→真实官方Core新连接成功且旧参数负控失败。保存只Draft、零隐式SSH/Apply、原applied/身份Binding/策略账本/历史保持；原SQL500保local输入证据一条足够。prepared新Node/合法身份Binding/A-B/canonical service/API与system-manager隔离明示，不称Bootstrap/完整出站或客户端XMUX runtime已交。新隔离证明，不跑旧fixture/VM。
4. PM能力级集成checkpoint无blocker直接继续唯一PR review/merge及必要current/catalog同交；Worker自然completed/error/final定向核→accept→精确archive/archived list读回，全部生成资源/必要Git bundle保全后clean树normal remove。整个目标和尾项完成才PM delivered+natural final；PM原assigned树/资源留Supervisor收口。

通信入口 `/work/xui/tools/role-mailbox/role-mailbox`，唯一原箱 `/work/xui/.local/role-mailbox/state.sqlite3`；本人/直接上级标识如开头，创建自动登记，不再register。首核actual thread/turn/model/effort/never-full、自有capi HOME/CODEX_HOME/config/auth/sudo、assigned detached/HEAD/独立持久列表后report status。统一[通信/创建/收口](../../../core/CODEX_ROLE_WORKFLOW.md)与[GITHUB](../../../core/GITHUB.md)，只等下级时自然结束turn，重要事件接续。普通技术反证先给PM原位修订/取版，跨目标ownership或业务删除由PM上报Supervisor。

Zcode：表单、local consumer与实际应用是紧密主线，无可独立丢弃的低风险包；PM按current协议自然复核公开状态，不拆字段/helper/fixture填队列，Worker不参与。

## PM 独立验收与交付

已实现C29-F04当前texts→C29-F05 `InboundXHTTPEditor`/`xhttpFields`→C29-F07本XMUX子集 `InboundXMUXFields`→原editGroup/Save。仅七允许产品路径改变，原basic helpers、API/backend/依赖/lockfile不改；全部27+6字段公共交互、Keep/Set/Unset、presence/大数/范围text、取消/no-op、坏JSON/shape与目标/pending隔离通过。原XrayPage公共consumer通过真实restApiClient（HTTP传输模拟），fetch拒绝保已提交local，原基础/历史/恢复/Diff通过。PM独立运行受影响公共组件与正常 `build-production.sh`，不以HTTP模拟替代生产证明。

固定产品 `79ee34b724d707f57891662d11a7f1c99e53e289` 的正常Controller executable嵌入SPA、14生产migrations/真实SQLite通过新隔离 `TestXHTTPInboundFormEmbeddedSPAOriginalPush`，PASS/10.57秒。浏览器无API拦截、没有写JSON textarea，只用新表单设代表性Host/Path、reverse range padding/obfs/header/placement、session header/key、NoSSEHeader/ScMaxBufferedPosts及原XMUX maxConnections/keep-alive；Mode保持packet-up。原Save真实SQL trigger拒绝500时保全部local/version/applied、全中心/Node表及runtime/SSH不变；撤trigger后原Save仅改变Document/version/time，其他三组和未编辑raw大数保持，2.08秒窗口零隐式SSH/Apply。正常Controller同库重启、新页面重开/原Compile保配置，固定官方Core checker通过。

用户原Deployments显式Push→exact Task succeeded/applied→新revision，手动Refresh显示完成；真实SSH/SFTP/CLI/UDS/Agent/官方Core `26.7.28/5ca6f4b`：Push前旧连接允许/新拒绝，成功后新连接返回marker/旧拒绝，同host/path错session key拒绝。HTTP新session下行200、短padding400、响应padding长度131（128..160）、NoSSEHeader不返回Content-Type。保存metadata、身份/Binding/A-B/贡献账本历史与旧bundle保持，applied仅整体成功推进。

前提明确：全新Node/SSH credential+trust/AgentDB/canonical service/API、合法current VLESS身份Binding、A/B 1GiB、baseline原成功Push与历史counter/contribution；仅systemctl/busctl以新per-node wrapper/proot隔离宿主，实际Core/proc/API/Stats及生产调用不模拟，不称宿主systemd/Bootstrap已验。探针出站仅官方客户端，不扩产品出站；客户端专属字段及XMUX只证明存储/输出。首attempt漏Core默认seq/path所需末尾斜杠导致最后HTTP404，读取实际Core后只修任务probe；完整最终证明通过，attempt保全。没有重跑1859旧fixture/VM/矩阵或唤醒accepted角色。

持久入口 `/work/xui/.local/pm16-xhttp-inbound-form-1861/pm-acceptance.md`、`product-fixed.json`、`production-run-final.log`、`runs/r-2466559898/{production-proof.json,browser-proof.json,browser-network.json}`及截图/实际DB/Core产物。完整资源与唯一产品PR fixed review/merge关系、Worker自然final/accept/精确archive读回/normal树回收统一取 [#1861](https://github.com/wcyws/xui/issues/1861)终包，不预写未来尾项；PM原assigned树由Supervisor收口。其他完整protocol/transport/security、完整出站XHTTP/Relay/downloadSettings/Profile继续后继。

## 后继 Hysteria 表单消费

[#1867](hysteria-inbound-form.md#pm-独立验收与交付)在同一local `texts.inbounds`增加已有Hysteria2/Hysteria timeout与完整Masquerade八字段，实际Version只读、对象/成员presence与数字token保持。原本表单/JSON/history/restore/Diff和原Save/Compile/显式Push不改；PM独立新生产SPA/SQLite的新表单保存/失败保输入/同库重开/Compile与一条原网页Push→真实HTTP3 status/header/body和原合法/错误身份新连接通过。原合同/ownership与历史证据保持，专用认证/TLS/Profile/文件分发/出站仍后继。
