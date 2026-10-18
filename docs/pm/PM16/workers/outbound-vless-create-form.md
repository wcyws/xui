# #2109 普通 VLESS 正常创建表单

## 本任与唯一来源

正式 integrating PM16-2109 直属 SUPERVISOR，唯一任务 [#2109](https://github.com/wcyws/xui/issues/2109)，tracking [#5](https://github.com/wcyws/xui/issues/5)，[派前周期](https://github.com/wcyws/xui/issues/1403#issuecomment-6246510577)。PM assigned `/work/xui/.worktrees/pm16-vless-create`，唯一产品 branch `codex/pm16-vless-create`，基线 `fe338c1dbccd10ae8ea68f3132b1b297ca2f72c1`。PM 冻结后分配唯一 detached Worker 树，正式 Role `WORKER-PM16-2109`、parent `PM16-2109`；不派辅助 agent、不恢复 accepted Role。

PM `gpt-6.1-sol/max`、Worker `gpt-6.1-sol/high`，均 capi 自有 HOME `/home/capi`、CODEX_HOME `/home/capi/.codex`、never/full；用户自动推进/无人值守授权保持，当前无暂停。普通技术先读 Reference 自主择优；scope/ownership 真冲突沿 Worker→PM→Supervisor，未授权业务删除沿原链用户确认。

完整上级 assignment `/work/xui/.local/supervisor-vless-create-20261018/assignment.md`，SHA256 `181a926eb567d57ece0315d39bf7adb25a37ec869f4864422c32fa59b3557677`。本文件保存 #2109 原创建合同与独立证明，不能替代适用 spec。旧 #1946 禁 VLESS 是旧六创建证明范围，本题补普通创建，不改内部凭据。#2109 时点 Copy/Delete 均六集合/allVLESS排除；当前普通同节点 Copy 新资格与证明取 [#2111 完整合同](outbound-vless-copy-form.md)，Delete继续旧范围。#2081–#2107 与六 Sockopt 等已验成果按版本复用；#2107 own settings:null 原 provider/r2仅两pointer、旧sealed/失败保持，不从 actual 倒填 expected。

## 启动、取版与实际环境

唯一链 `docs/README.md`→完整 USER_REQUIREMENTS→完整适用 DELIVERY→本 Worker route；PM 另经 PM_INDEX→PM16 README当前段。按 WORKFLOW 创建、实际启动回执、通信、管理和收口完整对应章节执行。RPC仅项目 `/work/xui/.local/role-mailbox/venv/bin/python`，工具 `/work/xui/tools/role-mailbox/role-mailbox`，DB `/work/xui/.local/role-mailbox/state.sqlite3`，自有原socket `/home/capi/.codex/app-server-control/app-server-control.sock`；不手改库，unknown只核原请求ID。

首核 actual非空thread/turn/model-effort/never-full/自有环境/cwd/HEAD/detached/持久列表及取得正文版本，尽早写本人 `.local/vless-create/startup/` 回执并report status，缺项如实再补。先status后scope-frozen checkpoint，无实际gating继续，checkpoint不是审批。只读直属摘要/必要最新turn，不全读历史。

完整适用正文：

- PRODUCT产品定义/Controller运行交付/P0/高级身份/中心保存应用/两层A-B与清零/内部中转凭据/TLS pinned/非目标/不可违反边界；ARCHITECTURE总体/唯一生成路径/依赖方向；CONFIG_FIELDS分层与9.2 VLESS Outbound。
- PM16 README当前本题、PLAN本题、WEB Typed Draft workspace原local/普通来源/创建/失效/Save/Compile与Production executable；STATUS当前协调。catalog README导航，C29-F04/F06创建/workspace完整适用单元、C13-F06/C17-F03直接保存编译边界；CSV/MD同文核一次，累积历史测试不是新矩阵。
- [原六创建完整新增行为](outbound-create-form.md#完整新增行为)、[普通六连接字段及来源/matching shape](outbound-vless-upstream-form.md)、[四transport/三security组合](outbound-combination-form.md)、[原workspace完整消费行为](draft-workspace-ui.md#完整消费行为)。按四精简目标实读[RAW](../../PM06/workers/raw-transport-fields.md)、[XHTTP](outbound-vless-xhttp-form.md)、[WS/gRPC](outbound-vless-ws-grpc-form.md)、[TLS](outbound-vless-tls-form.md)、[REALITY](outbound-vless-reality-form.md)对应完整行为单元，旧全字段/Core/网络证明不重验。
- 实读本题consumer/helper、source reader、原Basic/matching控件、XrayPage editGroup/formsEditKey、原PATCH/typed Save/FrozenCompile、VLESS builder、transport/security/advanced renderer及十二字段响应。旧下级的资源/换任/矩阵指令不继承。

## 完整行为与 provider-consumer

1. 原 **Add outbound** 一个入口增加普通VLESS。protocol/tag初始无选择/空；VLESS transport/security也各初始空、用户明确选择。transport仅raw/xhttp/ws/grpc，security仅none/tls/reality；WS+REALITY显示不兼容、禁提交，要求明确改一选择，不自动改变另一轴。原六协议选择及最小对象行为保持。
2. 非空tag保原string，包括空白，不trim/自动命名/去重。显式Add据全体当前local IDs取首个未占用正整数`outbound-n`、尾追加一次。VLESS仅生成`{id,tag,protocol:"vless",vless:{transport:{Kind:<选择>,<Raw/XHTTP/WS/GRPC matching arm>:{}},security:{Kind:<选择>,<TLS/Reality仅选中时>:{}}}}`；none无active security arm。不填address/port/id/encryption/flow/level/service_uuid/advanced/default route/证书/其他arms。
3. 新对象必须可由原普通六字段、Basic、matching参数、已有advanced实际选择并补齐。提示普通远端上游/参数待补/本地未保存；普通`vless.id`是管理员填写的远端认证，与本地outbound ID/GlobalClient/内部service_uuid分开。无内部Relay/入口用户引用、凭据生成器、身份副本、Binding/WARP/Profile。
4. 缺值可沿原Save保存为未完成配置；原Validate/Compile真实失败/无产物保持，原表单显式修正恢复。#2109原时点Copy/Delete共用六协议目录，仅最小目录/引用分离，保持Freedom/Blackhole/SOCKS/HTTP/Hysteria2/WireGuard六集合及全部VLESS排除；当前普通同节点Copy取#2111，Delete源形状/引用保护/确认仍原范围。
5. 原对象顺序/全部arms/unknown/presence/null/false/精确numeric token与其他三组保持，仅原lossless stringify可排版。打开/选择/Cancel原local逐字不变；创建不改默认路由/引用、不注入Freedom。一个原入站用原Basic明确选新ID，原Save后C17-F04以新tag输出；原排序/隐式默认语义保持。
6. 唯一失效仍editGroup/formsEditKey：相关text/target/Node/API/pending/Save/重读/restore、全部实际受影响Submit（含no-op）、两REALITY generation guards保持。旧快照不覆盖新增对象，新增快照不覆盖新local；Save失败保input/code/request_id。无新key/状态框架、自动Save/Compile/Push/探测/重试、业务validator或理论兜底。
7. local词法保真、typed Save原规范化、renderer默认/省略、Core/网络/应用分列。原内部/HY2/download、GlobalClient/Binding、非零独立A-B/贡献水位历史、revision/applied/Task/其他Node保持；历史applied是准备前提，不是本次应用证据。

直接链：`texts.outbounds → 原Add helper/dialog → editGroup/formsEditKey → 原PATCH/typed Document/SQLite → 同DB-key GET/CompileFrozen/outboundCarriers → BuildNodeIR/C13-F06 → C17-F03/原transport-security-advanced renderer`。Submit零HTTP/持久，Save才持久；未Save的Compile读旧保存值，成功/失败Compile均纯读，显式Push才应用。本题不改Go/API/schema/renderer。

## 固定 Reference 与自主技术

PM已实读核固定只读checkout：3x-ui `2730e4d071ae7d05225d44930463fccfa89b630e` 的 `frontend/src/pages/xray/outbounds/{OutboundFormModal.tsx,outbound-form-helpers.ts,protocols/vless.tsx}`；Xray-core `5ca6f4b7d4dc20a881d4330e498892697627ec0c` 的 `infra/conf/vless.go` outbound输入/account映射。Worker自己实读并记录cwd/commit/片段/hash，不切版本、不复制Reference源码。

采用显式新增/transport-security分层/matching子表单/远端认证参数，复用本项目source reader/lossless/原控件；拒默认VLESS/none/chrome、UUID/认证生成、transport参数seed、自动安全降级/trim/最终wire builder。Core ID规范化不授权改写XUI保存值/GlobalClient。实现细节Worker自主择优，无普通技术审批。

## 精确允许路径与单写者

Worker产品仅：

- `web/src/features/xray/OutboundCreateEditor.tsx`、`outboundCreateFields.ts`。
- `outboundCopyFields.ts`、`outboundDeleteFields.ts`仅保持六协议资格的必要接线；`web/src/pages/XrayPage.tsx`仅确需的原入口挂载/文案。
- 测试仅`web/tests/OutboundCreateEditor.component.test.mjs`、`OutboundCopyEditor.component.test.mjs`、`OutboundDeleteEditor.component.test.mjs`、`XrayPage.component.test.mjs`本题/实际受影响部分；`web/package.json`仅确需检查注册，无deps/lockfile修改。
- 本文件只追加 **Worker实际交付证据**，不改PM冻结正文/current。可运行source/input/expected/results/build/cache仅本人assigned `.local/vless-create/`，正常ignored build输出可在原位置。凭据仅本地0700/0600，禁止输出/Git/GitHub。

原普通reader/Basic/参数/shared controls及全部Go/backend/API/schema/renderer只读。确需额外路径先给精确反证，PM沿Supervisor取明确范围，不擅扩。PM单写current/catalog C29-F04/F06八字段source/MD，永久owner/calls/edges/其他532行保持、产品/docs同唯一PR。共享根/其他树不回收，保c002/PM17 refs/trees/old-stack.bundle/全部旧原件。

## 随交可运行接口与独立预期

PM派前已封存 `.local/vless-create/pm-oracle-v1/` 独立Elm/Spruce/Pine/Poplar input、五完整十二字段literal、完整typed新出站/未完成对象预期；seal SHA256 `cc416510c24b6874c25791260c0b039e33ca3cc25971d93e3d3d9d3362228bb1`。源/正文/provider/Reference hash在`.local/vless-create/read-evidence.json`，尚未跑产品/读实际响应/派Worker。Worker不读取PM input/expected，用自己不同输入，在自己首次产品运行前封存完整预期/hash；严禁从actual Compile倒填expected。若预期错，保旧错误/失败，给原假设+provider源码+最小修订。

Worker随交必要轻量source于本人`.local/vless-create/materials/`：`README.md`、`setup.sh`、`prepare.go`、`audit.py`、`run.py`、`source-origin.json`。可只读 `/work/xui/.local/vless-finalmask/2107/PATH_MAP.md` 指向`pm-origin/materials/`原正常build/准备/快照方法并必要复制source；不复制DB/key/cache/node_modules/profile/整树/历史包，不借旧PASS。

入口固定`run.py --repo <caller assigned> --input <caller input.json> --run <new output path> --go /usr/local/go/bin/go --oracle-dir <caller presealed dir>`。`setup.sh`在本题local建独立Python venv/固定Playwright/Chromium与cache/browser；正常`web/build-production.sh` fresh embedded SPA/current migrations/new SQLite/new持久SecretCodec key。重开同DB/key、新Controller PID/new profile；日志/trace/截图/HTTP原响应、whole Document/schema/每表行/BLOB/命令/退出/cleanup可核。正常polling用原非法私钥到TCP sentinel准备隔离、零连接；无Core/VM/SSH/Push矩阵。

Caller JSON不得写死Worker值：`node_id/node_alias/empty_node_id/empty_node_alias/other_node_id/other_node_alias/db_path/secret_key_file/controller_port/client_id/client_name/client_email/entry_uuid/hy2_auth/entry_stat_identity/inbound_id/empty_inbound_id/baseline_document/empty_baseline_document`。准备三个真实Node：main原合法集合及真实Client Binding，empty已有入站但空outbounds，other保全。只seed原合法前提，不seed四成功目标。

`targets`按RAW+none、XHTTP+TLS、WS+TLS、gRPC+REALITY四项，各`{node_key:"empty_node_id"或"node_id",outbound_id,outbound_tag,transport,security,upstream_fields:{address,port,id,encryption,flow,level},transport_fields:<Go-cased explicit scalars>,security_fields:<Go-cased explicit strings>}`；RAW在empty，其余main。全部填写成员用原控件/Submit，不填text JSON/API。`route:{inbound_id,outbound_id}`用main原Basic显式路由；`compile_error:{node_key,outbound_id,expected_cause}`指empty缺必要值的新对象，HTTP失败及同库CompileFrozen error/zero_frozen只读核原cause。

Caller oracle：`expected-{baseline,empty-baseline,created,empty-created,routed}-response.json`各完整十二字段(config/json/maps/warnings/validation/trace全量)，`expected-created-outbounds.json`四项`{node_key,outbound:<完整typed新对象>}`，`expected-incomplete-outbound.json`完整typed empty未完成对象。全部从oracle-dir原字节封存到run/hash、严格type/逐值比较；whole Document只追加对应caller typed对象，route仅指定原入站default_outbound_id，其余完整old/new保全，不从实际新对象反推预期。

## 最小证明与交付收口

Worker实现/自验/完整随交材料后delivered并自然final；PM独占全部独立审查/亲跑、product review-merge、Issue/#5/current、Worker acceptance/close/精确archive/必要材料与干净detached树收口，不转Supervisor产品终验。完整结果才PM delivered/final，PM原树/local branch留Supervisor。

- 最小组件核空/已有local的明确三个选择/tag/首空闲ID/尾追加matching最小形状、Cancel/lossless/WS+REALITY明确修正、旧六创建及Copy/Delete六资格/all-VLESS排除；原shared key/no-op/两guard/Save失败取本题影响。typecheck/正常build/受影响检查即可，旧全矩阵按版本复用。
- 一套新生产DB/key/browser从Add创建四精简目标、至少一个空集合；原六连接字段、各一对应transport参数、实际需要TLS/REALITY字符串经原控件补齐。原Save→同库新PID/profile每个本次输入的实际控件回读→完整十二字段Compile与caller独立literal严格全等。摘要/GET/text JSON/局部产物不能代替控件回读。
- main新增未Save原完整Compile仍旧；empty未完成Add原Save/Compile真实失败无data，原表单显式补齐恢复；main原入站Basic明确新ID/原Save/重开控件/完整路由。可集中保存、不拆四环境、不扩业务错误穷举。
- pure/Compile/重开全库零业务写；每Save只目标document/version/updated_at且+1；whole旧对象/其他三组/原身份、内部/HY2/download、非零独立A-B/水位history/revision/applied/Task/other Node保持。准备/polling限制照实，历史applied不是本次运行。

缺约定材料仍由未accepted Worker补交，PM自身探针错自行修复。真实gating只记对象/解除条件/接续动作自然结束，不以等待/checkpoint当审批。

## Worker 实际交付证据

WORKER-PM16-2109 已完成本题实现与自验，产品验收仍由 PM 独占。原 thread `01a14dc8-1bde-78c1-87bc-968595b859b2` / turn `01a14dc8-1cb8-72b0-a7be-9cf049cdf79d`，实际 capi 自有 HOME/CODEX_HOME、Sol/high/never/full、assigned cwd 与 detached `4373d07ac90bbfb2fe11688b35aeb53be37d4c66` 已核；startup 回执、持久列表与取版在本人 `.local/vless-create/startup/`。已实际 fetch/read/integrate PM纯文档 `b09aa7917eded2db5b806a1db6cf92ba433eb633`→detached `95bae81db18464c6a3998631666d702b2b093a5d`，原冻结合同 SHA256 `982a990fb38e72503d2ee065480194b8d2919ccec1b1ccc8391427966bd73846` 未改。catalog四适用单元八字段 CSV/MD实核全同，正确字段映射与hash见 `startup/catalog-verified.json`；旧错误映射回执保留。

仅原 Add 增普通 VLESS 显式 transport/security、matching空arm与未保存/远端认证说明，首空闲ID/尾追加/原string不变；Copy/Delete改引用保六集合、全部VLESS排除。原XrayPage/shared key、reader/参数/Go/provider/API/schema/renderer未改。四获准组件检查与typecheck退出0，命令及原日志见 `.local/vless-create/checks/commands-final.json`；正常 `web/build-production.sh` 退出0见 `run04/production-build.log` 和 `commands.json`。

Worker独立 Aspen/Birch/Larch/Maple 原input与五完整十二字段literal、四typed新对象及未完成对象在首次产品运行前封存，`worker-oracle-v1/seal.json` SHA256 `d7516b10eadc480c885d80a801cecd0f3939e425f65d8f01cf97d89933d3eaa9`，全过程预期零修订、未读PM input/oracle。最终Caller source位于本人assigned `.local/vless-create/materials/` 六必要文件；`README.md`给原固定 `run.py --repo --input --run --go --oracle-dir` 接口。原来源/hash在`source-origin.json`；仅指定旧轻量基础source，未借旧数据/PASS。最终本次输入 `worker-input04.json` 仅换新DB/key位置，实际source/input/oracle原字节、hash与全部运行证据见`run04/`。两次探针失败(Mode select/Basic ID精确locator)及源码修订保在`run01/`、`run02/`及revision文件；原预期/失败不覆盖。`run03/`已有完整通过，最终source及每次回读Cancel逐字保全再次核于`run04/`。

`run04` 四次原Save及24个纯读/local检查通过：空集合RAW+none、新XHTTP+TLS/WS+TLS/gRPC+REALITY全从Add产生，各六连接及对应参数/安全字符串经原控件提交；缺值原Save成功、原HTTP Compile失败无data，同库原CompileFrozen cause/zero_frozen相符，原控件补齐同新对象。未Save完整Compile仍旧literal；同DB/key新Controller PID `1161440`→`1161546`→`1161656` 和三个new profile逐项实际控件回读，五类完整十二字段响应严格type/逐值相等；原入站Basic明确新ID、原Save/重开route控件/完整路由通过。trace/截图/HTTP原文/actual-controls/typed Document/全库schema、22表44行3BLOB及Save审计均在`run04/`，每Save仅目标Document/version/updated_at且+1；其余原对象/三组/身份/内部/HY2/download/A-B贡献history/revision/applied/Task/other Node全保。三PID正常退出0、端口释放、polling invalid-key TCP sentinel零连接见`cleanup.json`；仅中心配置链，无Core/网络/VM/SSH/Push或本次应用证明。

交付索引 `.local/vless-create/README.md`→`delivery.json`→`materials/README.md`/`run04/result.json`/`run04/cleanup.json`，各必要文件均实际非空。获准diff最终commit在提交后本人`final-commit.json`与直属`delivered`回执记录；Worker不自accept/close/merge，PM接续独立亲验/审查/唯一产品PR/验收与资源收口。凭据仅本地受限，不入Git/GitHub；旧原件及其他树未处理。

## PM 独立验收与产品收口

PM 独立读完整适用 spec/provider-consumer/固定 Reference、四产品文件/四受影响组件和全部六份 Caller source及输入/断言，Worker产品 `9df080157e9e6743fd926f61b8867efca2d02a93` 已集成为 `8d511e00589561b3b1199f0986727cb42e37bfdc`。仅原Add增加普通VLESS与matching空arm，Copy/Delete保持原六资格；原reader/Basic/参数/shared key、Go/API/schema/renderer未改。`appendOutbound` 唯一原CreateEditor caller只在VLESS的双轴明确完成后传入combination，旧六行为与lossless/source保真保持。

PM在本人assigned `.local/vless-create/` 独立建立环境，以派工前Elm/Spruce/Pine/Poplar原input/五完整十二字段literal及完整typed对象，通过固定Caller接口亲跑 `pm-run01/`。原seal SHA256 `cc416510c24b6874c25791260c0b039e33ca3cc25971d93e3d3d9d3362228bb1` 不变、预期零修订；Worker输入为不同Aspen/Birch/Larch/Maple，PM不借旧PASS或Worker实际结果作预期。正常`web/build-production.sh`、prepare/当前migrations、新SQLite/新SecretCodec key退出0。

四成功目标全部从正常Add和现六连接/matching控件产生：empty集合RAW+none，已有合法集合XHTTP+TLS/WS+TLS/gRPC+REALITY。缺值新对象原Save可保存，原HTTP Compile为500/INTERNAL_ERROR无data；同DB原CompileFrozen保原`outbound.vless_security_invalid` cause及全零Frozen结果，原表单明确补齐同对象后恢复。新增未Save的Compile仍完整旧literal。四次原Save集中持久，same DB/key Controller PID `1167574`→`1167709`→`1167808`、三个全新browser profile，37个本次参数value加四目标的ID/tag/transport/security真实控件逐项回读、Cancel原local逐字保持；八次成功完整十二字段响应逐值/type/key全等于五预封phase。main原入站Basic明确选择新outbound-5，原Save/新PID-profile路由控件回读和完整Compiler新tag路由通过。

24个local/pure/Compile检查及所有重开完整schema/每表行/BLOB零业务写；每Save仅目标Document/version/updated_at且+1。46schema对象、22表44行3BLOB及原对象/顺序/其余三组/GlobalClient-Binding/内部service/HY2/download/非零独立A-B与贡献水位history/revision/applied/Task/other Node均保持。三PID正常退出0、Controller端口48109释放、原invalid-key polling隔离TCP sentinel零连接。原六创建及Copy/Delete全部VLESS排除、WS+REALITY明确修正、shared key双向Submit/no-op/两REALITY guard/Save失败保local的四受影响组件与typecheck退出0；组件HTTP模拟与上述真实产品链分列。

本人完整源审查与hash在 `worker-delivery-acquired.json`、独立结论/命令/限制在 `pm-independent-verification.md` / `.json`，实际source/input/literal/HTTP/控件截图-trace/全库快照/Save-Compile审计/cleanup在 `pm-run01/`，必要组件命令原日志在 `pm-checks/`。只交中心普通创建/持久/原Compile及显式路由，无Core/网络/VM/SSH/Push或新applied证明；旧#2107 null/r2/失败不改。

Worker原首次turn `01a14dc8-1cb8-72b0-a7be-9cf049cdf79d` 的rateLimitExceeded失败保留；同原thread后续 `01a14dcf-71b3-75f1-8b52-531c0ff48c3b` 已自然completed/error=null且idle，正式交付为原消息1770。PM已逐文件hash保全Worker必要原件到本人 `.local/vless-create/worker-origin/`：原Worker本题路径的每个必要relative文件对应 `worker-origin/<relative>`，原seal/两探针失败/source恢复修订/完整run03-run04/DB-key/控件-trace/退出均在。`PATH_MAP.md`与`worker-material-preservation.json`是唯一定位及逐文件hash入口；省去可重建cache/venv/browser binary/profile/tmp/prepare binary，未复制完整旧树或其他原件。凭据仅本地目录0700/文件0600，禁止输出/Git/GitHub。

产品与必要current/catalog C29-F04/F06八字段在同唯一PR提交；其他532行、永久owner/points/calls/called_by/edges及历史正文保持。精确PR review/merge、Issue/#5、Worker验收/归档和干净detached树回收由PM在原Issue/消息箱及本题local收口回执登记，不预写未来生命周期。PM原树/local branch留Supervisor，整能力完成才delivered。
