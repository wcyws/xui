# 原 Delete 保护独立 XHTTP 下载 dialer 引用 — #2113

## 结果、职责与启动

冻结合同 v1。任务 [#2113](https://github.com/wcyws/xui/issues/2113)、领域 [#5](https://github.com/wcyws/xui/issues/5)、[派前周期](https://github.com/wcyws/xui/issues/1403#issuecomment-6249208631)。唯一 integrating `PM16-2113` 直属稳定 `SUPERVISOR`；PM 管理唯一正式 `WORKER-PM16-2113`，无辅助 agent。唯一产品 branch `codex/pm16-download-delete-guard-2113`，基线 `e8f2589f80ec09e017192cb9143489e10d56e9e7`；PM assigned `/work/xui/.worktrees/pm16-download-delete-guard-2113`，Worker 由 PM 在发布本冻结提交后分配 detached `/work/xui/.worktrees/worker-pm16-download-delete-guard-2113`，只返回连续提交。

本题只交原六 Delete 对存活一层 typed `vless.download_settings.sockopt.dialerProxy` 的精确 tag 引用保护：实际控件阻止并定位 → 原下载 Sockopt 表单明确改为一个保留 tag → 原独立最终确认删除单个目标 → 原 Save → 同 DB/key 新 Controller PID、新 browser profile 实际控件回读 → 完整 Document 与完整十二字段 Compile。依据是中心保存合同、C13-F03 被引用不可删含义、[#1999 原删除](outbound-delete-form.md)及 [#2095 一层 typed 下载](../../PM06/workers/xhttp-download-settings.md)的真实直接依赖。基线原 helper 实际返回 issues=[] 并允许删 Freedom，留下该引用；原复现 `/work/xui/.local/supervisor-vless-copy-20261018/handoff-next-cycle/successor-startup-download-reference-repro.json`。原件 [assignment](/work/xui/.local/supervisor-download-delete-20261018/assignment.md) SHA256 `b13d0cd80d24fadb0569e3be103b12e66e70b0d2d4a66fdfa1cf88c1b7c5166e`。

PM `gpt-6.1-sol/max`、Worker 初始 `gpt-6.1-sol/high`：现 helper/引用语义、typed provider 与界面已核清，有界补齐使用默认档。capi 自有 `/home/capi`、`/home/capi/.codex`、never/full，按 [DELIVERY](../../../core/DELIVERY.md)核实际值，升档沿原自然新 turn。首次在本人 `.local/download-delete-guard/startup/` 保真实 thread/非空 turn/model-effort/权限/环境/cwd/HEAD/detached/按 cwd 过滤持久列表、所读正文版本及理解回执；缺项如实记待核，再 report status。PM 首核入口在本人同目录。

Worker 唯一启动本人 assigned `docs/README.md` → 完整 USER_REQUIREMENTS → 适用完整 DELIVERY → 本合同；实读后继续原授权。通信只用 `/work/xui/tools/role-mailbox/role-mailbox`、共享 `/work/xui/.local/role-mailbox/state.sqlite3`，本人 `WORKER-PM16-2113`、parent `PM16-2113`，RPC 项目 venv、socket `/home/capi/.codex/app-server-control/app-server-control.sock`。取 [WORKFLOW](../../../core/CODEX_ROLE_WORKFLOW.md)连接/回执与报告、异常核查；创建和管理只由 PM 处理。unknown 核同请求/result/ID，不重复 create。首真实集成 checkpoint→PM、PM冻结与能力证据 checkpoint→Supervisor；均为纠偏而非审批，继续授权工作。

## 完整引用与删除行为

原 [Delete v1](outbound-delete-form.md#产品行为与最小-parser)的候选、parser、明确对象、两步确认、Cancel、单 index 移除、所选空/重复 ID/tag、四类存活引用和 lossless 保全全部保持。候选仅 `freedom/blackhole/socks/http/hysteria2/wireguard`；全部普通/内部 VLESS 及未知协议仍排除。原六 Copy 和 #2111 普通四 matching Copy 不改。

输入继续是同一份当前 local inbounds/outbounds；原 `readDeleteInputs/readProxyOutbounds/isObject`、引用函数与 `dialer` 可直接复用。新增规则如下，普通代码布局由 Worker 自主选择：

| 已知 typed 路径 | 必要形状与行为 |
|---|---|
| 存活 `outbounds[i].vless` | absent/null 无该引用；存在时须普通对象，错误定位到该路径 |
| 上述 `.download_settings` | absent/null 无该引用；存在时须普通对象，错误定位到完整路径 |
| 上述 `.sockopt` | 沿原 guard：absent/null 无该引用；存在时须普通对象 |
| 上述 `.dialerProxy` | absent/null/空串无引用；其余必须 string，精确原 string 等于所选 outbound.tag 时阻止并显示 `outbounds[i].vless.download_settings.sockopt.dialerProxy` |

按实际当前数组位置显示，和原四引用问题一并呈现；非对象/非 string 保原文本、禁 Review/最终 local Submit，零 HTTP/持久写入。与原同级引用一样不 trim、不拿 ID 替 tag、不猜名。只读所有幸存对象的已知 typed carrier，不因 row.protocol、父 transport/security/运行状态或 parent penetrate 免除已 authored 下载引用；inactive typed VLESS arm仍是已保存字段，opaque/raw/相似其它层级不进入扫描。选中对象本身整行跳过，它的引用随单对象移除，不成为存活者。引用链仅这一层，不递归到下载里的另一个下载。

无需普通 source reader 或整协议/transport/security validator成为删除前置；本 guard 只核必要路径对象/string。页面现 issues 列表已能呈现完整位置，呈现足够时保持组件字节。

用户在现 `OutboundVLESSXHTTPEditor` 打开所选普通来源的 Independent download/Download Sockopt，明确 Use 对象及 Set dialerProxy 为已保留出口 tag，或明确 Unset。正常生产证明采用改为保留 tag。原 Submit只写 local；重开 Delete 必须重新明确所选对象和独立最终确认。只改变用户明确编辑的该引用及删除一个目标，其余所有幸存字段/顺序/inbounds/core/raw三文本保持。guard不联清引用/路由/账号、级联或补 Freedom/default，不替用户作关键业务选择。

## 原保存、编译和失效链

`texts.outbounds → 原 Delete/helper 或现下载表单 → editGroup('outbounds')/formsEditKey/pending → 原 restApiClient PATCH → PatchService/typed Document/SQLite Save → 原 CompileFrozen/outboundCarriers → BuildNodeIR/C13-F06 → C17-F03/renderXHTTPDownload/RenderSockopt`。Web 不拼最终 JSON，C13-F03 DeleteOutbound Go service 仍未接入，无新 API/provider/Function/call edge。

相关 Submit 含 no-op、两 REALITY generation guard、text/target/Node/API/Save/reload/restore生命周期保持；下载明确 Submit和删除都沿原shared key。旧选择/确认与迟到生成不能写入新数组。Cancel零 local/HTTP/DB；失败 Save保 local/code/request_id。未 Save完整 Compile读旧保存值；成功 Save只有目标 node_drafts.document/draft_version/updated_at变化且 version+1，Compile/纯操作/启停零业务写。原 polling 不改，隔离无效 SSH key只证明本次 fixture写入事实，不能推生产polling无写。

完整 typed Document、renderer/default/omitempty/排序/maps/trace与local numeric-token/presence分列。父 penetrate在Core内存阶段整体覆盖下层Sockopt，XUI保存/wire两个对象保持；此事实不豁免下载tag引用。Compile不保证handler存在，不声称Core配置测试/网络/Push/applied新结果。GlobalClient/Binding/内部service_uuid、HY2/下载其它值、非零独立A-B政策/水位/贡献历史、其它Node/Task/revision/applied/原新key保持。

## 直接实读来源与 Reference

PM/Worker各自完整实读以下适用正文，旧验收按版本复用，旧Role/账号/暂停/资源派遣不继承：

- PRODUCT产品定义/P0/高级身份/中心保存应用/两层流量与清零/内部凭据/Core边界/非目标及硬边界；CONFIG_FIELDS C14.1下载、C16.1 Sockopt、VLESS出站；ARCHITECTURE总体、唯一生成链、依赖方向。
- PM16 WEB Typed workspace内Delete/下载/local-Save-Compile/失效与Production executable；[#1999](outbound-delete-form.md)完整行为/原Save/最小parser，[工作区消费](draft-workspace-ui.md)完整输入输出，[#2095](../../PM06/workers/xhttp-download-settings.md)typed/唯一编译/正常表单与固定Core语义。catalog C29-F04/F06本题完整语义及C13-F03/C17-F03/下载直接依赖；CSV/MD同文核后一次读。
- 实际 `outboundDeleteFields.ts/OutboundDeleteEditor.tsx/outboundProxyFields.ts`、XrayPage caller/editGroup/formsEditKey/pending及两guard；`outboundVLESSXHTTPDownloadFields.ts/OutboundVLESSXHTTPDownloadFields.tsx`与现父下载控件；REST draftRequest/Save/Compile；`internal/controller/drafts/{types,document,patch,preview,frozen_compilation}.go`、`internal/controller/store/drafts/save.go`、`app/controller.go/httpapi/router.go`；`internal/xraymodel/outbound/{vless,xhttp_download}.go`、`compiler/{outbounds,xhttp_download}.go`、`advanced/{sockopt,sockopt_render}.go`。从 rg定位真实路径，不声称猜测文件已读。

固定共享Reference只读：3x-ui `2730e4d071ae7d05225d44930463fccfa89b630e` 的 `frontend/src/pages/xray/outbounds/OutboundsTab.tsx` mutate/confirmDelete及 `reference-cleanup.ts` planOutboundDeletion/applyOutboundDeletion/实际cleanup；Xray-core `5ca6f4b7d4dc20a881d4330e498892697627ec0c` 的 `transport/internet/splithttp/dialer.go` 下层memory/socket、parent penetrate与getHTTPClient，`transport/internet/dialer.go` DialSystem的DialerProxy→GetHandler，以及 `app/proxyman/outbound/outbound.go` GetHandler/GetDefaultHandler/AddHandler。PM/Worker自己读这些适用完整函数、记实际版本/hash/取舍，不复制外部源码或修改shared checkout/manifest。

采用明确对象、显示影响、单独确认、local与Save分开及Core精确tag handler消费事实；拒绝Reference的tag级联路由/balancer/observer/dialer清理、普通JSON克隆/自动动作。缺handler在Core报错；中心Compile成功只表示该次生成。普通实现按原guard自主择优，真实合同/范围反证沿 Worker→PM→Supervisor在原任务纠正。

## 精确允许路径与文档单写者

Worker产品只 `web/src/features/xray/outboundDeleteFields.ts`、仅必要时同目录 `OutboundDeleteEditor.tsx`；测试只 `web/tests/OutboundDeleteEditor.component.test.mjs`、`web/tests/XrayPage.component.test.mjs`的本题/实际受影响部分。tracked文档只本文最末“Worker 本人证据与交付”节；合同正文和PM证据归PM。材料/source/input/expected/commands/build/cache/result只本人assigned `.local/download-delete-guard/`及原正常ignored build位置。

Page产品/原下载与其它helpers/Go/API/schema/renderer/依赖与lockfile只读；确需额外路径以实际反证沿原链取得精确补授再写。无业务代码/fallback/兼容删除授权、无新框架/递归opaque/自动清引用/级联。c002/PM17/历史refs/archive/old-stack.bundle/全部指定保全和paused Role不动；不改治理、不写memory、不恢复#2111及其它accepted周期。

PM单写本合同、PM16 `{README,PLAN,WEB,REFERENCE_NOTES}.md`与原 `workers/outbound-delete-form.md`本次当前接续指针并保旧完整验收；全局仅 STATUS本能力协调/编辑事实/相关缺口、ARCHITECTURE本题唯一引用链。catalog仅 `active_function_ownership.csv/FUNCTION_CONTRACTS.md` C29-F04/F06的 `input/output/debug_event/test/paths/active_worker_task/responsibility/state_contract`八字段及MD完整同文，其余532行/owner/points/calls/called_by/edges保持。产品与必要current/catalog同一PR，无PRODUCT/CONFIG_FIELDS/治理变更。

## 随交最小材料与独立亲验

Worker交 `.local/download-delete-guard/materials/{README.md,setup.sh,prepare.go,audit.py,run.py,source-origin.json}`，必要额外source列manifest；这些是ignored薄准备/浏览器证明，不是新产品provider。`run.py`接口至少 `--repo ABS --input ABS --oracle-dir ABS --run ABS`；接受caller不同输入、预先完整literal与新DB/key，给正常build/模块内prepare/运行/退出命令和环境前提。保原HTTP/控件与local文本/全schema每表行列BLOB快照/严格断言/source hash/正常退出及端口释放；key和认证仅本地受限保全，Git/GitHub不公开值。

只读参考#1999稳定九source `/work/xui/.local/role-resources/01a128b9-1905-7e23-ae0a-546541a840fb/task-evidence/source/`，及#2111轻量准备和当前snapshot方法 `/work/xui/.local/vless-copy/2111/PATH_MAP.md`的 `pm-origin/materials/`。#2095方法按其任务材料入口定向复用。只取必要source/方法/hash，不取旧DB/key/input/expected/PASS/cache/整树或旧seal。当前schema/表数从真实SQLite发现，正常现为46 schema/22表；原全表BLOB snapshot保持，非零独立历史参与比较。

PM派前自己不同Hazel/Ash/Cedar输入、三完整Document（baseline/edited/deleted）与两完整十二字段Compile literal已封存于本人 `.local/download-delete-guard/pm-oracle-v1/`，作者 `author-pm-oracle.py`；新DB-key在 `pm-env-v1/`。Worker不读取/改/借用PM oracle，自己另写不同输入与完整预期、先seal再运行。预期只来自适用provider/原literal/明确动作，不从actual倒填；真预期错误保原source/seal/失败，以provider反证作最小新版本修订，不覆盖原件。

最小证明闭环：

1. 定向组件核原六候选/allVLESS排除与原四引用保持、新精确tag路径和当前index、ID≠tag/无trim、必要absent/null/empty/object-string形状、known-path/opaque/父transport和penetrate边界、自行选中对象不算存活引用。只针对新路径，不穷举协议/高级字段。
2. 一个本人新正常production embedded SPA/SQLite/key场景：至少两个保留/待删六类出口与一个有独立下载的普通XHTTP来源；实际Delete控件尝试目标被阻止，准确路径、零local/HTTP/DB，Cancel保持。原下载Sockopt明确改保留tag/原Submit后，原Delete重新选中、单独最终确认只删目标；完整幸存配置仅上述明确引用变化，三文本保持。未Save完整Compile仍等baseline。
3. 原Save仅outbounds/目标三列/version+1；同DB/key新Controller PID与全新browser，实际下载dialer控件读保留tag，原Delete候选无已删对象/全部VLESS仍排除，保留出口原控件读值。完整typedDocument与十二字段 `node_id/core_type/target_version/api_address/config/json/client_identities/inbound_bindings/outbound_identities/warnings/validation/trace`严格key/type/value/顺序/精确数字深比较预先literal；wire下载dialer为保留tag，目标在完整产物/maps消失，身份/显式路由/其它值保持。
4. 全schema/每表所有列行BLOB从准备后到全部pure/Compile/两次启动及正常shutdown零业务写；每Save只有目标三列+1。旧其它Node/身份Binding/非零A-B/水位/贡献历史/Task/revision/applied保持；准备与原polling隔离如实分列。正常build/typecheck、两个受影响组件及必要Page模式足够；未改#2111/#2109/#2107 own-null/r2/六Sockopt证明按版本复用，不重跑旧矩阵/全仓Go/lint/覆盖率/Core网络Push。

PM独立全文审最终spec/diff/provider及每份source/input/assertion，再用本人原封存literal、新环境亲跑上述关键链；不以Worker PASS替代，也不要求Supervisor终验。约定材料遗漏由原未accepted Worker补，PM自身探针错误自己修。最终固定产品/head/来源与实际运行一致，材料可在另一授权checkout按caller参数直接运行。

## 交付、自然边界与资源

Worker完成实现、本人不同新场景和全部约定source/原件后提交连续commits，向PM delivered并自然final；后续返修沿原ID/Issue/树，不等accept保持空转。PM负责独立亲验/返修、exact-head review/merge、唯一PR与#2113/#5、必要current/catalog一致；验收/原生自然终态/原archive分别取证。必要Worker source/输入/seal/失败/运行结果/DB-key/normalbinary按bytes/hash受限保全后，精确回收无执行/写入/保全用途的干净detached树；不备份整树/cache/Gitadmin，不清全局prunable。PM原树和本地branch留Supervisor。

自然边界是本引用保护/原表单显式恢复/保存重开完整编译、必要同PR文档、PM独立亲验合并与Worker职责/原件/资源交清。PM整个目标才向SUPERVISOR delivered并自然final；直属Supervisor验收PM及必要资源后自动交接。本周期不追加VLESS删除新资格/跨节点Copy/Relay/Profile，归档机械尾项独立。无获准产品/材料债。

## PM 独立验收与产品收口

尚未亲验或合并。首次真实启动/完整阅读与Reference hash在PM本人 `.local/download-delete-guard/startup/`；派前不同literal/source与seal、key准备在上述本题目录。实现、运行、review/合并与资源事实按实际取得后由PM在本节及原Issue补齐。

## Worker 本人证据与交付

由唯一正式Worker填写本人实际启动/取版/阅读、Reference、固定commits/实现、独立封存/运行命令与结果、source/hash/失败/限制/交清资源；不改合同正文或PM证据。
