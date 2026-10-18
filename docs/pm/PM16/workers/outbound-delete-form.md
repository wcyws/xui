# 当前节点六普通出站显式本地删除 #1999

当前原Delete普通四matching VLESS同节点显式单删取 [#2115完整新合同](outbound-vless-delete-form.md)；原六候选/完整typed ID-tag引用含[#2113独立下载保护](outbound-download-delete-guard.md)/最终确认/保存链保持。下方全部VLESS排除及完整亲验记录保#1999原时点，不作为当前资格；旧Role/树/材料不恢复，新PM/Worker各自按新合同启动与独立封存。

## 当前合同 v1：已接通并经 PM 独立亲验

唯一结果：[Issue #1999](https://github.com/wcyws/xui/issues/1999) 的正常 Xray 当前同 Node local 删除，沿原 Save、同 DB/key 新 Controller/browser 重开和原 Compile 消费。integrating `PM16-1999` 直属稳定 `SUPERVISOR`；唯一产品分支 `codex/pm16-outbound-delete`，初始基线 `d94bb2a9b7e7f69ee65172ea4fcff0a9b44da3eb`。原指派和全部边界取 `/work/xui/.local/supervisor-outbound-delete-20261011/assignment.md`，公开周期取 [#1403](https://github.com/wcyws/xui/issues/1403#issuecomment-6104289753)。旧 accepted 不恢复。

正式 Worker 使用新的 detached assigned `/work/xui/.worktrees/worker-pm16-outbound-delete`，Role `WORKER-PM16-1999`，唯一上级 `PM16-1999`。从本合同的已推送冻结提交起步；没有第二分支/PR。初始 `gpt-6.1-sol/high`、never/full、自有 capi 环境：引用/lossless/失效语义及原 provider 已核清，实现为有界组件与现正常证明框架薄适配，DELIVERY 默认 Worker 档适用。原 request/result、真实 thread/turn/分页可见性由 PM 保存，不因 unknown 重建。

## 产品行为与最小 parser

候选仅协议字符串为 `freedom`、`blackhole`、`socks`、`http`、`hysteria2`、`wireguard` 的现 local outbound。显示 ID/tag/protocol；VLESS/未知协议及内部 service_uuid/认证内容不进入候选或确认。用户先明确选择一个实际数组对象，再单独最终确认；不自动选第一项。确认显示当前 Node、该对象身份、仅 local 未保存、另行 Save、运行需显式 Push。Cancel 保持四个原 local 文本，不发 HTTP。

引用取**当前 local** inbounds/outbounds；存活者任一 typed 引用阻止删除并显示全部实际位置：

| 存活引用位置 | 精确匹配目标 |
|---|---|
| `inbounds[i].default_outbound_id` | outbound 的原 `id` |
| 其他 `outbounds[i].dependency_outbound_id` | outbound 的原 `id` |
| `inbounds[i].sockopt.dialerProxy`、其他 `outbounds[i].sockopt.dialerProxy` | outbound 的原 `tag` |

缺失/null/空字符串表示无引用；其余值必须 string。sockopt 缺失/null 表示没有该引用，存在时必须普通对象；非对象、引用非 string 时定位错误并保持原文本。inbounds 只读 lossless 普通对象数组及上述引用字段，不额外验证 port/protocol/其它业务字段。outbounds 复用 `readProxyOutbounds` 的数组与 string id/tag/protocol 结构。所选 id/tag 为空或与其它对象相同则定位所选/冲突位置并阻止，不 trim、猜测或自动去重；别的无关重复不建立全局校验。选中对象自身的 dependency/sockopt 随对象删除，不能当作外部引用。ID 不当成 dialer tag，opaque/raw/其它层级不解释。

检查与最终删除基于同份当前输入。仅移除所选 index，一个对象；幸存对象的完整全部字段/typed arms/unknown/null/presence/opaque 大数和数值 token、顺序保持，允许 stringify 排版变化。复用现 lossless-json/isObject/协议清单，不用 JSON 克隆或协议 builder 重建。inbounds/core/raw 三文本保持原字节。guard 不自动改引用/路由、清 dependency/dialer 或删除成员。

页面明确披露：隐式默认出口可能改变，raw/opaque 引用由用户判断。原 Normalize 按 (tag,id) 排序，Xray 第一 outbound 承担隐式 default；可先用原入站 Basic 显式选择保留出口。本题不补 Freedom，不生成默认出口集合或承诺删后运行不变。C13-F03 的 OUTBOUND_IN_USE/不自动清引用产品含义适用，但源码尚未接 DeleteOutbound Go service，本题不虚报其实现。

## 原保存链与交互失效

新组件只收 `nodeId/inbounds/outbounds/disabled/onSubmit` 等最小必要输入，回调一次交原 `editGroup('outbounds', next)`；不加 API、持久层或同数据副本。接入原 formsEditKey/key 和 pending。相关 inbounds/outbounds 修改、任意相关表单 Submit（含 no-op）、Save/Reload/恢复/Node/API 切换关闭旧选择/最终确认；删除使所有原编辑器及两 REALITY 生成 guard 失效。core/raw 保原独立行为。普通函数/状态布局由 Worker 自主选择。

未 Save 的 Validate/Compile 继续读旧保存值。原 Save 才 PATCH 完整改变组，真实版本 +1；失败保 local 和原 code/request_id。用户用原 Basic/Sockopt 改引用时该组另由原 Save 保存，删除本身不改它。原 typed 持久化的 unknown/omitempty/null/零值规范化与 local 词法保真分列；renderer 的省略/默认/排序与保存、运行分列。保持所有其它 Node、身份/Binding、独立 A/B、账本/watermark、Task/revision/applied、完整 schema/当前 15 表和非零 snapshot。原 polling 保留；无效 SSH_AUTH fixture 只能证明本次未写，不证明生产 polling 不能独立写。

## 读取入口与真实 provider/consumer

Worker 首轮从本人 assigned `docs/README.md` 唯一链 → USER_REQUIREMENTS → DELIVERY → 本任务 route，完整读本合同。PRODUCT 取产品定义/P0/身份/中心保存应用/独立 A-B/内部凭据/非目标硬边界；ARCHITECTURE 取总体、单一生成链与依赖方向；current C29-F04/F06 八允许字段及其它未改合同完整读取，C13-F03 保留原状态。PM16 README/PLAN/WEB 的本任务段提供当前安排。通信创建/报告/交付按 WORKFLOW 相应章节；Worker 不读、不管理 Zcode/其他 Role。

必须实读：XrayPage texts/editGroup/formsEditKey/pending/Save、所有相关 key 与两个生成 guard；outboundProxyFields/outboundCreateFields/outboundCopyFields/outboundBasicFields/inboundBasicFields 与原 CopyEditor；原 REST draftRequest/get/patch/validate/compile；`drafts` 的 Document/typed carriers/Patch/preview.projectInbound 和 store Save；router/app 真实注册；IR Normalize/Resolve/Validate、BuildNodeIR、六 builder、Compiler outbounds/minimal_routing/CompileNode/maps/Trace。原 Draft 四 HTTP 全文见 API_COMMANDS 的 C02-F17..20。不能借 PM 的阅读回执。

PM 本人已实读 clean pinned 3x-ui `2730e4d071ae7d05225d44930463fccfa89b630e` 的 OutboundsTab mutate/confirmDelete 和 reference-cleanup plan/apply；Xray `5ca6f4b7d4dc20a881d4330e498892697627ec0c` 的 Manager.GetDefaultHandler/AddHandler。采用明确所选对象/最终确认/local 与 Save 分开；拒绝其 tag 级联清路由-balancer-dialer、observer 同步、普通 JSON 克隆和自动重载。Worker 自行核相同适用源码/版本并记录采用/拒绝，不复制外部业务代码或修改 shared checkout。PM hash/范围取本人 `.local/outbound-delete-form/identity/source-baseline.json`。

## 允许路径与唯一写者

Worker 最多七个 tracked 路径；未用不制造变化：

1. `web/src/features/xray/OutboundDeleteEditor.tsx`（新）
2. `web/src/features/xray/outboundDeleteFields.ts`（新）
3. `web/tests/OutboundDeleteEditor.component.test.mjs`（新）
4. `web/src/pages/XrayPage.tsx`（本题接线/原失效）
5. `web/tests/XrayPage.component.test.mjs`（本题公共行为，独立最小模式）
6. `web/src/styles.css`（确需样式）
7. 本任务文件（只写下方 Worker 本人交付记录，正文由 PM 单写）。

Worker 可写本人 assigned `.local/outbound-delete-form/` 的本题 source/input/result/cache 及正常 ignored build 产物。原 helper/表单只读复用，无 Go/API/schema/依赖/lockfile/业务代码删除授权；材料中的 Go 薄 adapter 属本人 ignored source，不是产品 provider。实质额外路径给位置/原因/影响沿 Worker→PM→SUPERVISOR，范围内普通实现继续。

PM 单写十个 current/catalog（README/PLAN/WEB/REFERENCE_NOTES、STATUS/ARCHITECTURE/DELIVERY_STAGES、API_COMMANDS/active_function_ownership.csv/FUNCTION_CONTRACTS），同唯一产品 PR。catalog 仅 C29-F04/F06 的 responsibility/input/output/state_contract/debug_event/test/paths/active_worker_task 16 cells 和 MD 完整同文；全部 534 ID/owner/points/name/calls/callers/actor/其余 cells、532 其它 MD 块和 STATUS 协作与保全原字节保持。baseline MD 两块 Paths/Worker task 落后 CSV 的允许字段缺项由 PM 同题纠正，不增直接边/永久 ownership。

## 随交最小可运行材料与独立 oracle

本题唯一 source 在各本人 assigned `.local/outbound-delete-form/source/`。冻结时 PM 提供 `worker-input.json`、`pm-input.json` 两份不同新 literal、`oracle.py` 的独立目标/完整 Compile 预期，以及沿原正常框架的 seed/snapshot/run 薄适配起点与 README。PM 输入/oracle 归 PM，不以实际 UI/Patch/Compile 回包重算预期，不调用新删除 helper。Worker 补齐本题 `browser.mjs`、必要最小 runner/seed/snapshot 适配和执行断言；source 全文件随交，可在另一授权 assigned checkout 运行。

只读参考 [1946 原 source](/work/xui/.local/role-resources/01a11b95-f22f-7072-986f-a0c3124c7394/task-evidence/source/README.md) 的正常 build/进程/seed/snapshot，精确 parent 文件 hash 记 source manifest；不执行旧 accepted 目标、不复制解包旧包或累计旧矩阵。旧 14 表常数按当前实际完整 15 表/schema 纠正，snapshot 非零且参与所有比较，production polling 不改。

最终命令（新 run-root、每 Role 自己的 literal 和 fresh DB/key）：

```sh
/work/xui/.local/role-mailbox/venv/bin/python .local/outbound-delete-form/source/run.py --repo "$PWD" --input "$PWD/.local/outbound-delete-form/source/worker-input.json" --run-root "$PWD/.local/outbound-delete-form/run/worker-01"
```

PM 在本人 assigned 同命令使用 `pm-input.json` 与 `run/pm-01`。默认原 `web/build-production.sh` /正常 Controller/embedded SPA；新 key、同库两进程、全新 browser profile、assigned cache/tmp（不改 HOME/CODEX_HOME/auth）、正常停进程、HTTP/完整 Compile 与所有快照保留。只保必要 source/input/结果/原 DB-key/normal binary 和 manifest，checkout/Gitadmin/cache 不做备份。稳定可运行九source分别在 `/work/xui/.local/role-resources/01a128b9-1905-7e23-ae0a-546541a840fb/task-evidence/source/`（Worker）与 `/work/xui/.local/role-resources/01a128a0-109c-71f3-b82d-144b33f43299/task-evidence/source/`（PM）；另一授权 checkout 只将这九份本题源取到本人 assigned `.local/outbound-delete-form/source/`，按上方命令使用本人不同新 literal/fresh run-root，无需恢复旧 checkout/cache。

最小证据闭环：

- 组件：六候选/显式选择/最终确认/Cancel/精确一个对象/lossless 幸存值；四类引用路径、ID/tag 原样与缺失-null-empty、自引用随删、所选重复/必要 shape；VLESS/opaque 不解释；共享相关 no-op 双向失效和两生成 guard，原 Save 失败保 local/code/request_id。只跑本题及受影响公共模式、TS、normal build，足够即止。
- 一个正常生产新场景：从实际控件取消；分别尝试被 inbound default、其它 outbound dependency、in/out dialer 引用的目标，显示位置且零 local/DB 写。用原 inbound Basic 明确从目标 Freedom 改到保留 Freedom、原 inbound Sockopt 明确从目标 HY2 改到保留 HY2；再删除源引用对象释放剩余目标，不自动清引用。依独立 actions 删除六代表（每次一个），幸存完整配置/顺序及除用户明确编辑外三文本保持。未 Save 原 Compile 完整旧产物。
- 原 Save 只实际改变 inbounds/outbounds，目标 Document/version/time +1；同 DB/key 新 Controller/browser 真实新候选无六目标、每类保留出口原代表控件、两 P0 与真实中心身份/显式路由回读；原 Compile 完整 12 字段 config/json/maps/warnings/validation/每条 trace 按冻结 literal oracle 比较。合法排序按 stable ID/tag 对齐；完整其余配置不拿节选或 Worker PASS 替代。
- 全部 schema/15 表纯操作、未 Save/Compile/重开/正常 shutdown 前后零写；每 Save 只该 Draft 三列，applied/revision/其它节点/独立 A-B/身份/Binding/非零账本及 snapshot 保持。分别记录 local token、typed DB 和 renderer 的合法差别。无全仓 Go/SQLfault/Core 网络/Push专项或运行成功声明。

PM 独立读完整 fixed diff、真实 provider-consumer、每个 source 输入及断言后亲跑。材料遗漏交原未 accepted Worker 修复，PM 自己一次性探针错误自己改；不 accepted 后再开发证明入口。

## 报告与完成

启动及来源理解回执按 [DELIVERY](../../../core/DELIVERY.md#role-模型与-session-生命周期)，使用本题已分配的 detached cwd、冻结版本、allowlist 与 `WORKER-PM16-1999` 标识，经[统一通信](../../../core/CODEX_ROLE_WORKFLOW.md#通信等待与续跑)向直属 PM 报告。关键共享链形成真实证据时给 checkpoint，继续授权工作；完整实现、可运行材料和本人新场景证据提交后 delivered 并自然 final。

PM 按 [DELIVERY 的工作方式](../../../core/DELIVERY.md#pm-与-worker-的实际工作方式)独立验收及返修，按 [GITHUB](../../../core/GITHUB.md)完成唯一产品 PR、十份文档及任务 Issue/#5 同步；Worker 自然终态、验收归档、source→stable bytes/hash 和本题临时 Git/资源闭合后，再向稳定 SUPERVISOR delivered 并自然 final。Worker 不自行 accept/archive 或管理 PM 文档及其他 Role。

原1997/1995/1993/1990/1988final202/1986及 STATUS 全指定保全、1498/十 heads/c002/PM17/old-stack/native/managed/role-probe/shared.local/两历史 accepted未确认和 paused 保持，不 reconcile 或越级调查。

## Worker 本人交付记录

本人 `WORKER-PM16-1999`，原 thread `01a128b9-1905-7e23-ae0a-546541a840fb` / turn `01a128b9-19ed-7ea0-80c6-04c21c79c470`；fresh 实核 `gpt-6.1-sol/high`、never/full、自有 capi HOME/CODEX_HOME/auth/socket owner/mode、sudo 与完整持久 thread/list 分页含 assigned cwd。证据在本人 `.local/outbound-delete-form/identity/`，不回显认证内容。初始 detached `1313ec0fcb4fd7801504f881d0fe589d8a620eba`，实读并 ff 集成 PM 单写 `a59a7ac3e795571dcd2d4e2bbc45c34c61ee207e`，无冲突，handled 回执原指令 `pm16-1999-current-sync-a59`。正文 v1 不变；本文只改本节，十 current/catalog 仍归 PM。

固定产品提交 `1d5a132038a5e5633682bc41f8ea414278b505b3`：五个产品/测试允许路径，新组件与 lossless helper 只移除明确选择的一个实际 index，单独最终确认，聚合全部存活 typed 引用/最小 shape 错误。沿原 `editGroup('outbounds')`、formsEditKey/pending、Save；无 Go/API/schema/依赖或原业务代码删除。未用 styles。交付记录另作文档提交；完整最终 detached HEAD、两提交次序与源字节 manifest 见本人 `.local/outbound-delete-form/delivery/fixed-head.json`，不 push/PR/merge。

本人完整读唯一启动链、本 v1、规定 PRODUCT/ARCHITECTURE/current C29-F04/F06 与 C13-F03、原四 Draft HTTP、实际页面/相关 helper/key/两 guard、REST/typed/Patch/store/router/app/IR/builders/compiler/Trace。本人核 clean pinned 3x-ui `2730e4d071ae7d05225d44930463fccfa89b630e` 的 OutboundsTab mutate/confirmDelete、reference-cleanup plan/apply，以及 Xray `5ca6f4b7d4dc20a881d4330e498892697627ec0c` 的 outbound Manager.GetDefaultHandler/AddHandler。采用明确对象、最终确认、local 与 Save 分开；拒绝普通 JSON clone、tag 级联引用/路由/balancer/dialer 清理、observer 同步及自动重载，未复制外部代码。隐式默认变化已披露，原 Basic 可显式选择幸存对象；C13-F03 仍未接 Go DeleteOutbound service。

最小验证日志在本人 `.local/outbound-delete-form/tests/`：新组件、本题 `XUI_OUTBOUND_DELETE_ONLY=1` 页面模式，以及受影响 `XUI_OUTBOUND_COPY_ONLY=1`、`XUI_INBOUND_COPY_ONLY=1`、`XUI_COMBINATION_ONLY=1` 原公共模式和 TS 均 exit 0。核六候选无自动选择/独立最终确认/Cancel、四类精确路径与 ID-tag 分离、缺失-null-empty/自引用/所选重复/必要 parser、完整 lossless 幸存与原大数/数值 token、23 相关入口及 no-op 双向失效、两真实生成请求 abort/晚回包不写、原 Save 失败 local/code/request_id 保留及生命周期。公共模式是 HTTP 模拟证据；正常生产证据分列，不跑全仓 Go/SQLfault/Core/Push。并发 Vite 非使用的 websocket 端口提示及原 normalbuild 已有 audit/chunk 提示保留在原日志，未调整依赖。

本人 fresh literal/DB/key 最终正常运行 `.local/outbound-delete-form/run/worker-04/`，执行本节上方默认命令仅将 run-root 改为 `run/worker-04`。原 `web/build-production.sh`/embedded SPA 正常二进制在固定产品 HEAD 构建；源码 hash 与 fixed commit 完全一致。真实控件 Cancel、四类阻止、原 Basic/Sockopt 明确改两引用、六次逐对象删除及三文本保全、未 Save Validate/完整旧 Compile、原 Save 实际 inbounds/outbounds 组与 version +1、同 DB/key 新 Controller/新 profile 回读六幸存原控件/两 P0 显式路由/真实中心身份 Binding，保存前/后/重开三份完整 HTTP12 Compile 与独立 literal oracle 全字段深比较均通过。完整 HTTP、实际 local 文本、回读、全 schema/15 表快照、启动跨度与两次 shutdown 比较、两进程 returncode 0/无 sentinel 连接及原 DB/key/binary 均保留。此前 worker-01/02 是本人脚本原控件标签/折叠定位错误，完整失败与 cleanup 保留；修正真实控件后 worker-03 全通过，worker-04 在固定提交加跨启动比较，不改 oracle 或弱化断言。

完整九份可运行 source（两份不同新 literal、独立 oracle、browser/run/seed/snapshot/README/parent manifest）在本人 `.local/outbound-delete-form/source/`；parent 四原 source 本人只读与逐 hash 核相同，不执行旧 accepted 目标。PM-input 与 oracle 原字节保持；最小 runner 只增实际源码 hash/启动跨度断言，snapshot 增 seeded 非零当前实体校验，source 全文件与 executed source 一致。另一授权 assigned checkout 取得这些源后使用自己的 literal/fresh run-root 即可沿正常框架复跑。

local 词法/presence、原 Go typed unknown/omitempty/null/零值规范化、renderer active-arm/排序/默认/省略与 runtime 分列在本人 `.local/outbound-delete-form/delivery/` 和各 mode-boundaries；保存的完整合法差异不以节选替代。全部 15 表/schema、3 非零 snapshot、独立其它节点/A-B/账本-watermark/身份 Binding/applied/revision/Task 保全，仅目标 Draft document/version/updated_at 三列变化。原 polling 未改，无效 SSH_AUTH 只隔离本次 fixture；没有 Core 网络或 Push 运行成功声明。材料完整 byte/hash 在 delivery manifest；剩余由 PM 独立 diff/provider/source 阅读和本人 PM literal 亲验、产品 cherry-pick 与接受收口，本人报告 delivered 后自然 final，不等 accept/archive。

本次合理返修按 PM 指令 `pm16-1999-save-error-assertion`：原 Save 失败位置将 `/INTERNAL_ERROR|req-failure/` 拆为分别匹配 `INTERNAL_ERROR`、`req-failure` 两条断言，确证原 code 和 request_id 同时保留。仅重跑本题 `XUI_OUTBOUND_DELETE_ONLY=1` 页面模式，exit 0；不改变产品/error 逻辑，不增加故障框架。原 `1089` delivered 和两提交保留，补交 detached commit 次序见既有 fixed-head.json。本次只改允许测试路径与本人记录；source/oracle/PM-input、三个产品实现文件和原组件测试字节不变，worker-04 normalbuild/正常场景证明继续复用，不重跑正常生产或旧模式。既有 validation.json 与 manifest 更新本次结果/固定 HEAD/完整 bytes-hash，未新增材料入口；仍由 PM 亲验和接受收口。

## PM 独立验收与交付

PM 本人独立完整审固定产品 `1d5a132038a5e5633682bc41f8ea414278b505b3`、Worker记录 `9f8cc1c028a62d98717207c7e8cab15d8e2dfb75` 与最小断言返修 `5a8a04738b0bba4424ae8cec0893ccd177bd3a8d` 全diff，真实provider-consumer与九source/两完整不同新literal/预先独立oracle输入和断言；集成本唯一branch分别为 `4e43e111`/`ffa39511`/`4bb84047`。产品只五允许路径，新组件/helper接原editGroup/formsEditKey/pending；原helpers、Go/API/schema/依赖/renderer/polling与调用边不变，styles未用。返修只原Save失败分别核code与request_id，产品hash相同，原normal证明复用；没有accepted后补材料或产品债。

本人不同新 `pm-1999` literal/fresh SQLite-key，在 assigned `.local/outbound-delete-form/run/pm-01` 按默认正常build命令一次亲跑完成。真实页面Cancel零local/HTTP/DB写，四typed存活引用实际阻止并给位置；原Inbound Basic明确选保留Freedom、原Inbound Sockopt明确转保留HY2，再通过新Delete控件依次删六类代表，每次仅一个，完整幸存对象/顺序和inbounds/core/raw三文本原字节保持（两入站引用另由原表单明确修改）。未Save Validate/完整Compile读旧保存值；原Save只PATCH实际inbounds/outbounds，目标Document/draft_version/updated_at三列变化且2→3。原DB-key的新Controller/全新browser实际新候选不含六目标/VLESS内部身份，六幸存原协议控件、两P0基础与显式默认路由、真实中心Client/Binding回读一致。保存前、保存后、重开三份HTTP12Compile完整config/json/client/inbound/outbound maps、warnings/validation和每条Trace与预先literal oracle深比较相等，合法排序/trace变化按稳定ID/tag对齐，没有从实际回包构造预期。

29浏览器pure、两启动跨度和两正常shutdown全schema/15表所有行比较通过，三个非零node_snapshots、另两个NodeDraft、applied/revision/Task、身份/四Binding、独立A/B非零政策和账本/watermark保持；仅一Save目标三列且version+1。两Controller进程exit0/正常停止、无fixture sentinel连接，原HTTP/各local文本/完整snapshot/source/inputs/oracles及原DB-key/normalbinary已稳定保存。PM本题组件、`XUI_OUTBOUND_DELETE_ONLY=1`页面与TS exit0，核23相关入口与no-op双向失效、两真实生成请求Abort/晚回包guard、Save失败local/code/request_id分别保留与生命周期；Worker受影响Copy/combination公共模式已通过。HTTP模拟与正常生产分列，prepare-only不计UI证据，不重跑旧accepted/全仓Go/SQLfault/Core网络-Push。

local词法/presence/lossless numeric-token与完整幸存对象保持；新literal初次进入原typed Document的omitempty/null/零值/unknown与Go JSON tag规范化独立记录，正常local保存后完整typed值无额外差异。renderer继续按tag/id排序、选active arms、省略/默认与端侧过滤（WG interface/workers只保存，VLESS服务端字段只保值）；这些不推成运行不变。页面披露隐式default可能变化及opaque限制，可用原Basic明确保留出口，不自动清引用/路由/成员或补Freedom。VLESS/internal凭据不候选，C13-F03未接Go service保持；原polling不改，invalid SSH_AUTH仅隔离该次fixture，不保证生产polling不能独立写。无产品/材料债。

唯一正式Worker最新返修turn `01a128c7-eb39-7992-a622-5350a7339700`已自然final_answer/completed/error=null，无在途写入/队列，PM独立accept后精确archive读回。Worker必要214文件（原213+manifest）已从本人新assigned稳定到 `/work/xui/.local/role-resources/01a128b9-1905-7e23-ae0a-546541a840fb/task-evidence/`，逐bytes/sha256全相等，原manifest `f0c2b50e976fc6a7f8a5dba112af2682946793ed1df472a412b10038aeae6204`。PM必要source/本人正常输入结果/验收与原DB-key/normalbinary稳定到 `/work/xui/.local/role-resources/01a128a0-109c-71f3-b82d-144b33f43299/task-evidence/`，只新增本题文件，不重包旧1997/1995/1993/1990/1988final202/1986。原始DB和二进制运行配置仍记录assigned执行路径，迁移的bytes不改写；另一checkout重跑使用完整source与新run-root，原DB-key成对保留。精确manifest、merge/Issue/#5、Workerclose及树/Git临时资源闭合事实只取[#1999](https://github.com/wcyws/xui/issues/1999)/原消息箱，产品与十current/catalog同[唯一PR#2000](https://github.com/wcyws/xui/pull/2000)，不为最终SHA/archive尾项另开PR。
