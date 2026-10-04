# 已有 VLESS WebSocket / gRPC 完整传输表单 — #1863

合同 v1.1（仅澄清Reference实际路径/commit写法，行为与allowlist不变）。integrating PM `PM16-1863` 直属 `SUPERVISOR`；唯一正式 Worker `WORKER-PM16-1863` 直属 PM。任务 [#1863](https://github.com/wcyws/xui/issues/1863)，tracking [#5](https://github.com/wcyws/xui/issues/5)，涉及 C29-F04/F05，永久 ownership/点数不变。原指派 `/work/xui/.local/supervisor-ws-grpc-form-20261004/assignment.md` 与 Issue 同文，全部适用；本冻结不覆盖上位 current。

PM assigned `/work/xui/.worktrees/pm16-ws-grpc-inbound-form-1863`，唯一产品 branch `codex/pm16-ws-grpc-inbound-form-1863`，源基线 `42eb142072a7ff670adeaefe8d4d8388c5d5320b`。Worker assigned `/work/xui/.worktrees/worker-pm16-ws-grpc-inbound-form-1863`，PM 从含本冻结的提交分配 **detached** 树；返回连续提交，不建第二产品 branch/PR。初始 `gpt-6.1-sol/high`、never/full：provider/Reference与交互已清楚，有界UI用DELIVERY默认档。actual thread/turn/config、冻结commit与独立列表回执取#1863及PM `/work/xui/.local/pm16-ws-grpc-inbound-form-1863-20261004/worker-created.json`。创建自动登记，不再register；无辅助agent。

## 可验收结果与结束边界

用户明确选择当前 Xray 工作区 local typed Draft 中**已有** VLESS/WS 或 VLESS/gRPC 入站，用完整 WS5/gRPC8 字段表单提交回同一份local文本，经原Save、同库进程/新页面重开、Compile、原网页显式Push，使两种transport各一条有意义变化真正改变官方Core新连接行为，旧参数拒绝。PM独立生产终验、唯一产品PR/current/catalog、Worker验收/自然final/精确归档读回及全部新资源保全/正常回收完成后才向Supervisor delivered。

ID/tag/protocol/transport.Kind只读，不新增/删除/复制/重排入站，不切协议/transport；不扩协议参数、安全、出站、Profile或其他高级字段。原JSON、基础、XHTTP/XMUX、历史/恢复/Diff/rich/mock全保留，无业务/fallback/历史兼容删除授权。#1859/#1861已接受归档，只复用当前provider和原短包，不唤醒旧Role、不运行旧fixture/VM；独立1856及维护1821/1840/1842不接管。本题无获准未完成债。

## 启动与完整适用来源

完整读 [docs/README](../../../README.md) → USER_REQUIREMENTS/DELIVERY → 本任务；PM16 [README](../README.md)/[PLAN](../PLAN.md)/[WEB](../WEB.md)中本能力、Draft workspace/API/production executable。PRODUCT产品定义/P0传输/高级配置与身份/中心保存与应用/不可违反边界；CONFIG_FIELDS传输与安全分层、9.1 VLESS；ARCHITECTURE总体/单一生成路径/依赖方向；STATUS当前协调、相关表单缺口与保全。完整读 [基础表单](inbound-basic-form.md)、[XHTTP表单](xhttp-inbound-form.md)、[原工作区](draft-workspace-ui.md)现局部回写/状态和consumer合同，历史证据不成为新矩阵。

完整catalog：C29-F04/F05、C10-F02/F06、C02-F18/F20、C14-F06/F07、C17-F02。按 [catalog导航](../../../catalog/README.md)核CSV/MD及direct edges，等义合同读一次；C14-F07简短摘要不缩减 [八字段provider合同](../../PM06/workers/C14-F07.md)，WS取 [五字段合同](../../PM06/workers/C14-F06.md)。backend/provider合同只读。

实际源码：`web/src/pages/XrayPage.tsx`、`features/xray/{InboundBasicEditor,inboundBasicFields,InboundXHTTPEditor,xhttpFields,InboundXMUXFields}`、现lossless-json与公共测试；只读 `web/src/api/{types,ApiClient,restApiClient}.ts`、`internal/controller/drafts/types.go`、`internal/xraymodel/transport/{transport,websocket,grpc,validation}.go`、`compiler/inbounds.go`及原Save/Compile/Push consumer。字段取真实Go类型/tags，不能写成最终wsSettings/grpcSettings。

真实链：C29-F04当前 `texts.inbounds` → C29-F05本表单 → 原 `editGroup('inbounds',...)` → `patchDraft`/C02-F18/C10-F02/F22 → SQLite/GET → C10-F06同次冻结Document/PM04身份Binding → BuildNodeIR/typed VLESS → C17-F02/C14-F06或F07 → 原Compiler → 原显式Push的revision/SSH-SFTP/CLI/UDS/Agent/官方Core。新表单没有直接HTTP、backend validator、最终JSON生成器或第二业务真值。

Reference按 [REFERENCES](../../../core/REFERENCES.md)与 [本题选择](../REFERENCE_NOTES.md)自己实际读，不仅复述PM：只读干净实际目录 `/work/xui/reference_projects/MHSanaei__3x-ui`，HEAD `2730e4d071ae7d05225d44930463fccfa89b630e`，`frontend/src/pages/inbounds/form/transport/{ws,grpc}.tsx`、`schemas/protocols/stream/{ws,grpc}.ts`、`components/form/HeaderMapEditor.tsx`；只读干净实际目录 `/work/xui/reference_projects/Xray-core`，HEAD `5ca6f4b7d4dc20a881d4330e498892697627ec0c`，`infra/conf/transport_method.go` WS/GRPC Config/Build，`transport/internet/websocket/{config,hub,connection,dialer}.go`、`grpc/{config,hub,dial}.go`对应消费。采用分组/map行输入；3x-ui gRPC仅三字段，XUI仍覆盖八字段。不采用默认值/自动seed/trim/清字段、普通JSON重建/新依赖，不复制业务代码，不改共享checkout。

## 用户交互与保真

- 原基础/XHTTP区旁增加一个WS/gRPC传输区；用户先选当前local中 `protocol=vless` 且 `transport.Kind=ws/grpc` 实际入站，再明确打开。展示实际ID/tag/protocol/Kind，不自动选首项；身份与Kind只读，无transport切换控件。
- WS常用Host/Path，高级Headers/AcceptProxyProtocol/HeartbeatPeriod；gRPC常用ServiceName/Authority/MultiMode，高级IdleTimeout/HealthCheckTimeout/PermitWithoutStream/InitialWindowsSize/UserAgent。折叠只改变可见性，全部13字段可表达，无联动删除。
- 每字段 **Keep original / Set value / Unset**：默认Keep，显示原absent/null/空/false/0/数值文本。Keep完全不写；Set仅写明确输入；Unset只删除字段键。Set原值或Unset原缺字段不产生差异，取消/no-op返回原文本。null不自动改成absent/空/false/0；matching WS/GRPC arm须为对象，坏JSON/数组/目标或arm形状无法编辑时明确保JSON并阻止编辑，不seed修复。
- 现lossless parse/stringify只改目标明确字段；其余入站、字段/对象及顺序、absent/null、显式空/false/0与全部原numeric token（含大整数、小数尾零、指数）保持，局部排版可变。unknown/非法业务组合保留，交原后端处理。
- Headers为string key/value行，不trim/删空键/自动迁移Host；无行明确设 `{}`，重复键末行取值，与当前map控件一致。Keep原null/absent/非法shape不改；Set才提交完整map；Unset移除Headers键。Core Build对legacy Headers.Host的迁移是运行解释，不回写Draft。
- “Submit transport to local Draft”只改当前inbounds；其他三组独立保留。提交沿editGroup清旧validation/preview/Diff，不持久/应用。原Save失败保已提交local；Validate/Compile读已保存值。last_applied_revision不证明新编辑已应用。
- 绑定打开时inbounds文本/目标；inbounds手改或基础/XHTTP提交、目标/Node/API改变、任何workspace pending、原Save/重读/恢复开始或完成使旧编辑失效。复用原remount/disabled/active隔离迟到响应；其他组编辑不被覆盖。不增cache/poll/retry/隐式Save/Push/API/第二配置源。

## 完整字段输入输出与实际消费

wire为 `inbounds[].transport.WS` 或 `.GRPC` **Go-cased**字段。Set沿原provider保存，最终Core字段仅原renderer产生。

| arm / 字段 | Set输入 | pinned Core作用 |
|---|---|---|
| WS Host | 原样string，可空 | 服务端Host检查、客户端请求Host |
| WS Path | 原样string，可空 | 服务端路径匹配；Core运行规范化，不回写默认 |
| WS Headers | map[string]string行，可空对象 | 客户端请求头；入站仅保存/输出，legacy Host由Core解释 |
| WS AcceptProxyProtocol | 显式true/false | 入站接受PROXY protocol，不扩sockopt表单 |
| WS HeartbeatPeriod | JSON十进制整数 `0..4294967295`，uint32 | 秒；WS连接ping，0关闭 |
| GRPC ServiceName | 原样string，可空/官方自定义路径 | service/stream名称，不自动改斜杠或escape保存值 |
| GRPC Authority | 原样string，可空 | 客户端authority，入站仅保存/输出 |
| GRPC MultiMode | 显式true/false | 客户端Tun/TunMulti选择；服务端同时注册二者，入站仅保存/输出该选择 |
| GRPC IdleTimeout | JSON十进制整数 `-2147483648..2147483647`，int32 | 原renderer非正值输出0；正值server/client keepalive秒 |
| GRPC HealthCheckTimeout | 同上int32 | 原renderer非正值输出0；keepalive timeout秒 |
| GRPC PermitWithoutStream | 显式true/false | 客户端keepalive，入站仅保存/输出 |
| GRPC InitialWindowsSize | 同上int32 | 原renderer负值输出0；客户端window，入站仅保存/输出 |
| GRPC UserAgent | 原样string，可空 | 客户端UA，入站仅保存/输出，不套浏览器默认 |

整数编辑只检表示与真实类型范围：无空白/小数/指数/正号/前导零（JSON整数），BigInt/现lossless number避免舍入。未编辑numeric token全保。gRPC负timeout/window允许明确保存，UI不clamp/修复；原编译输出归零与Draft保存值分开说明。不加Host/header/service名/协议组合理论validator，不复制全validator，真实后端错误保持。

## 精确单写与资源

Worker仅以下产品路径，不需要就不改；现helper仅本能力必要复用且原行为保持：

```
web/src/pages/XrayPage.tsx
web/src/features/xray/InboundTransportEditor.tsx
web/src/features/xray/inboundTransportFields.ts
web/src/features/xray/xhttpFields.ts              # 必要共用字段/type/数字输入
web/src/features/xray/InboundXMUXFields.tsx         # 必要共用字段控件
web/src/styles.css                               # 仅本表单
web/tests/XrayPage.component.test.mjs
web/tests/InboundTransportEditor.component.test.mjs
```

同目录普通命名PM原位确认精确delta，无额外上级审批；超assignment路径先给必要性。不改package.json（现测试直接执行文件无需注册）、依赖/lockfile/API/Go/backend/shared Reference/其他产品路径，不删业务。

Worker不改tracked文档，PM单写本任务。Worker actual Reference/检查/反证/commits、首次consumer与最终包放assigned `.local/ws-grpc-inbound-form-1863/`；既有ignored构建产物可写。工具cache/TMP/XDG尽量归此目录，新local/ignored/外部生成资源、空目录/raw symlink/DB/caches/full bundles全部列映射保全，不删首attempt。旧shared/local/ref/bundle/VM/c002/1498/H-R保持，不复用旧运行树。

PM单写assignment授权文档：PM16 README/PLAN/WEB/REFERENCE_NOTES/本任务；旧basic/xhttp/workspace仅本consumer必要更新；PM06 README仅消费交接；STATUS/ARCHITECTURE仅实际本题新增能力与剩余边界。CSV/MD仅C29-F04/F05 input/output/responsibility/state_contract/test/paths/active_worker_task/calls；active_call_edges仅本UI实际边/reverse。F04→F05与F05→F07仍有效，新表单无backend直接调用，不改其他行/owner/点数/API_COMMANDS/通用规则。

## 最小证明与正式收口

1. Worker公共组件证明WS5/gRPC8表达、bool/map/uint32/int32形状、原presence/全部numeric token；only target/explicit differences、取消/no-op、相关文本/pending/目标失效、坏JSON/arm保输入、折叠不丢字段。原Xray form→同texts→原Save consumer、一条失败保local与原basic/XHTTP/XMUX/history/restore/Diff保持。HTTP模拟与production分开，受影响typecheck/build与现公共组件足够，无固定数量/覆盖率/全局矩阵。
2. 首次真实consumer证据report checkpoint给PM后继续；最终连续commits/最小检查/反证/未交边界/全资源映射report delivered后自然final，不等验收、不自归档/建PR/合并。PM为唯一Worker控制者。
3. PM独立fixed产品head正常build-production executable嵌入SPA/14生产migrations/真实SQLite：**新表单**编辑两transport→原Save/真实SQL500保local→同库进程/新页面重开→原Compile→原网页显式Push。WS Host/Path与gRPC ServiceName变化分别证明Push前旧可用/新拒绝，Push成功后新可用/旧参数拒绝。13字段存储/输出与runtime边界分清；保存只Document/version/time、零隐式SSH/Apply，原身份/Binding/A-B/账本/applied/历史保持。准备新Node/合法current身份BindingA-B/安全/canonical service/API与隔离system-manager明示，不称Bootstrap/证书/Profile/客户端runtime已交，不跑旧XHTTP/历史fixture/VM。
4. 能力级集成checkpoint无blocker继续唯一PR review/merge及产品/current/catalog同交。核Worker自然completed/error=null/final→accept→精确archive/archived list读回；全部新资源/必要Git bundle保全后clean detached树normal remove。整能力与尾项完成才PM delivered/natural final；PM原assigned树留Supervisor回收。

通信 `/work/xui/tools/role-mailbox/role-mailbox`，唯一原箱 `/work/xui/.local/role-mailbox/state.sqlite3`；本人/直接上级如开头。首核actual thread/turn/model/effort/never-full、自有capi HOME/CODEX_HOME/config/auth/sudo、assigned detached/HEAD/独立列表后report status。规则只引 [DELIVERY](../../../core/DELIVERY.md)，操作只引 [CODEX_ROLE_WORKFLOW](../../../core/CODEX_ROLE_WORKFLOW.md)与 [GITHUB](../../../core/GITHUB.md)。重要提醒先attention，逐条handle沿原目标；只等下级自然结束turn不长期wait。普通反证PM原位修订/同步版本，真实跨目标ownership或未授权删除才经PM到Supervisor。

Zcode：两传输表单/同local consumer/实际应用是同一紧密结果，留Codex主线，不拆字段/mock/helper/fixture填队列；PM按current自然核公开状态，Worker不读/管理/等待。

## PM 独立验收与交付

唯一Worker连续提交：冻结0ce86f5c后同步PM v1.1文档48e87a2为e20cf9f7，再交产品8f170bf6138460bc9de99df4928b3d1bea0e95e3；PM仅集成产品为947eb50f7a6c08b0d0c149468fb0f3e604b1fe39，七个产品blob逐一相同。只有allowlist前端新增/必要复用，无API/backend/依赖/lockfile或业务删除；PM自己读完整diff、字段provider、公共consumer，typecheck、正常build-production executable及四公共组件通过。原基础/XHTTP/XMUX/history/restore/Diff与目标/Node/API/pending/迟到响应隔离保持；HTTP模拟证据与以下真实生产终验分开。

PM独立生产固定产品head为947eb50f，证据根 `/work/xui/.local/pm16-ws-grpc-inbound-form-1863-20261004`；新运行树 `runs/r-1543183677`，首轮即通过。正常Controller executable嵌入SPA、14生产migrations/SQLite、真实当前身份/Binding和原Compiler；浏览器没有API拦截或JSON textarea写入，完整13字段只从新实际表单输入，分别提交回原local文本。实际SQL trigger令原Save500，保提交输入/原version/applied、全部14Controller表与Node状态；解除本证明trigger后原Save200只改Document/version/time，三个其他文本组、身份/Binding/A-B/账本历史及原Bundle保持，Compile只读，2.55秒窗口零隐式SSH/Apply。重启正常Controller、同库新页面重开，完整保存值与metadata不变，再走原Validate/Compile。

本次WS保存Host=`after.ws.test`、Path=`/after-1863`、完整Headers、AcceptProxyProtocol=false、HeartbeatPeriod=5；gRPC保存ServiceName=`/after1863/Tun|TunMulti`、Authority、MultiMode=true、IdleTimeout=-17、HealthCheckTimeout=20、PermitWithoutStream=true、InitialWindowsSize=-1和UserAgent。原renderer仅将负IdleTimeout/window输出0，保存值不变；raw patch大整数9007199254740993123保持，官方Core `26.7.28/5ca6f4b` checker通过。

实际新官方Core客户端进程分别证明：Push前两旧参数连接可用、两新参数连接拒绝；原网页显式一次Push202，仅保exact Task `6cc0306ec296237c5990bc467babf9e1`，实际原链SSH/SFTP→CLI/UDS/Agent→Core整体succeeded/applied，revision `05f5c69473bf955cee7b0db40e382301`；网页手动Refresh确认Application completed。Push后WS/gRPC新连接都返回真实marker，旧参数都拒绝，另错WS Host拒绝；实际active JSON完整字段与Compiler一致，仅整体成功推进applied，保存version/time/Document仍保持。`proof/production-first.log`、`runs/r-1543183677/{production-proof,browser-proof,browser-network,completed-task,compiled-after-save}.json`及两完整表单/保存编译/原Push截图保全。

预备输入明示：全新Node/SSH凭据与trust、AgentDB/独立UDS/canonical service/API，当前VLESS身份、两个入站Binding、显式A/B各1GiB、合法decryption/security=none、原成功baseline Push、历史counter/contribution和真实marker。正常生产polling只在短窗口与重启时做隔离安排；Node agent实际运行，systemctl/busctl只以新每Node wrapper/proot隔离宿主，真实Core进程/API/Stats、SSH/SFTP/CLI/UDS链不模拟。只读复用已装工具并复制cache到本新资源，旧fixture/VM/Role不运行。全部本轮服务/客户端/浏览器/Controller证明进程正常关闭，运行DB/bundle/log/profile等完整保留。

客户端Headers、Authority、MultiMode、PermitWithoutStream、window、UserAgent在入站只声明存储/输出，未冒称客户端全部运行语义；本题不证明Bootstrap、宿主systemd、证书、安全/协议参数或出站/Profile。其他protocol/transport/security/Hysteria表单仍后继，无本题获准未完成债。原Reference路径注记反证已PM v1.1同步，Worker首轮测试label作用域失败日志/脚本和最初原turn账号403记录保留；没有产品兜底或重建会话。

实际同Worker thread最新turn `01a106ff-c99a-7360-9844-f8a45ff869e6` completed/error=null、自然final已定向分页读回；初始Sol/high、never/full保持。唯一产品PR、同PR current/catalog、PM review/merge及Workeraccept/archive精确读回/完整资源normal回收终态以 [#1863](https://github.com/wcyws/xui/issues/1863)最终短包为准；PM原assigned树留Supervisor。F04→F05与F05→F07真实调用不变，catalog只改两行获准字段，永久ownership/点数不变。

## 后继 Hysteria 表单消费

[#1867](hysteria-inbound-form.md#pm-独立验收与交付)在同一local `texts.inbounds`增加已有Hysteria2/Hysteria timeout与完整Masquerade八字段，实际Version只读、对象/成员presence与数字token保持。原本表单/JSON/history/restore/Diff和原Save/Compile/显式Push不改；PM独立新生产SPA/SQLite的新表单保存/失败保输入/同库重开/Compile与一条原网页Push→真实HTTP3 status/header/body和原合法/错误身份新连接通过。原合同/ownership与历史证据保持，专用认证/TLS/Profile/文件分发/出站仍后继。
