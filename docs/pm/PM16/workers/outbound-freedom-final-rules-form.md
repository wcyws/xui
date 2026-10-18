# 已有 Freedom final_rules 完整字段表单 — #2101

## 结果、职责与启动

合同 v1；产品基线 `641b0f909f10d6bf006538b59241d8e779930d77`。唯一新正式 integrating **PM16-2101** 直属稳定 **SUPERVISOR**，任务 [#2101](https://github.com/wcyws/xui/issues/2101)、领域 [#5](https://github.com/wcyws/xui/issues/5)、[派工前公开周期](https://github.com/wcyws/xui/issues/1403#issuecomment-6243690643)。完整原指派 `/work/xui/.local/supervisor-freedom-final-rules-20261018/assignment.md` 只读。PM assigned `/work/xui/.worktrees/pm16-freedom-final-rules`，唯一产品 branch `codex/pm16-freedom-final-rules`。唯一新正式 **WORKER-PM16-2101** 直属本 PM，assigned `/work/xui/.worktrees/worker-pm16-freedom-final-rules`，由 PM 从包含本合同的公开提交创建 detached 树，不另开 branch/Issue/PR。

本结果给当前 local Draft 已有 Freedom 的 `final_rules` 增加全部现 typed 成员的正常控件，复用原 Freedom/Blackhole selector、Direct 对话框和 Submit。用户明确编辑有序规则及所有成员→原 Submit/local→原 Save→同 SQLite/key 新 Controller PID、新浏览器 profile 的全部目标实际控件回读→原完整十二字段 Compile。必要 current/catalog、不同输入的 PM 独立证明、唯一产品 review/merge、Worker 责任及必要资源交清均属完整目标；checkpoint 是纠偏证据，原范围无真实 gating 时继续。

PM 独占 Worker 指导/返修/验收、产品 review/merge、领域及授权共享文档和子链收口；Supervisor 只管 PM/Reviewer，不越级 Worker。capi 自有 `HOME=/home/capi`、`CODEX_HOME=/home/capi/.codex`；PM `gpt-6.1-sol/max`，Worker `gpt-6.1-sol/high`，`never/danger-full-access`。已核清 provider/同型控件/Reference，用默认档足够；无辅助 agent。首次真实 thread/非空 turn/实际配置/环境/cwd/detached HEAD/持久列表核验后 Worker `report --kind status` 回 PM，缺项如实记录。原 #2099/#2097 与 accepted 旧角色、旧大矩阵和旧 root 环境不继承、不恢复。

启动依 assigned `docs/README.md`→完整 `USER_REQUIREMENTS`→完整适用 `DELIVERY`→本任务作为 Worker route；PM16 [本题 README](../README.md)、[PLAN](../PLAN.md)、[WEB Typed Draft workspace](../WEB.md#typed-draft-workspace) 和 [Reference](../REFERENCE_NOTES.md)。当前授权/删除/无多余兜底约束取 [用户要求](../../../user/USER_REQUIREMENTS.md)；完整自动推进原文已在 [2026-10-17 接替授权](../../../archive/2026-10-17_USER_AUTOMATIC_TAKEOVER.md)，无新停派。普通实现先实读 Reference 自主择优，不让用户设计；业务代码/fallback/兼容删除仍须沿 Worker→PM→Supervisor 说明作用、原因、影响并交用户确认，未授权部分先不动。

通信仅 `/work/xui/tools/role-mailbox/role-mailbox --db /work/xui/.local/role-mailbox/state.sqlite3`；Python RPC 用 `/work/xui/.local/role-mailbox/venv/bin/python`，自有 socket `/home/capi/.codex/app-server-control/app-server-control.sock`。完整适用 [WORKFLOW](../../../core/CODEX_ROLE_WORKFLOW.md) 的连接、回执/报告；PM 另读管理者、工作树、创建和收口动作；提交/发布/取版/资源用 [GITHUB](../../../core/GITHUB.md)。重要事项先 attention，动作完成才 handle，合格才 accept；不轮询、设新定时器或重复 create。来源发布须精确 commit/PR/路径；Worker fetch/read/integrate 并回执原版本，不能假称独立分支自动同步。

## 完整适用 spec 与实际链

完整适用正文：PRODUCT 的产品定义、P0、高级配置与用户身份、中心保存与节点应用、非目标及不可违反边界；CONFIG_FIELDS 的分层和 [9.2 Freedom](../../../core/CONFIG_FIELDS.md#freedom)；ARCHITECTURE 总体框架、[唯一生成路径](../../../core/ARCHITECTURE.md#4-xray-配置有单一生成路径) 中本题/保存消费与依赖方向；WEB Typed Draft workspace 的本题和通用消费、Production executable；[原 Direct 行为](outbound-direct-form.md#全部成员与普通布局)、[完整 workspace 消费](draft-workspace-ui.md#完整消费行为) 及其 Freedom 小节。旧 task 的模型/环境/allowlist/验收矩阵只是历史，不取为本题规则。

直接 provider 合同：[C13-F05 Freedom](../../PM05/workers/c13-f05-build-freedom-outbound-ir-915.md)、PM17 [F22 Save](../../PM17/workers/c01-f22-save-draft.md#冻结-save-合同)、[F06 Preview](../../PM17/workers/c10-f06-compile-preview.md#冻结接口与数据链)、[FrozenCompilation](../../PM17/workers/c10-f06-frozen-compilation.md#冻结范围)。catalog 完整适用 C29-F04/F06、C13-F05/C17-F03、原 C10-F02/F06 和 C02-F18/F20；CSV/MD 同文语义读一次，核真实注册与消费，不重跑旧全协议/事务/Core 矩阵。

真实链：`web/src/api/types.ts DraftFreedomFinalRule`→`XrayPage.texts.outbounds`→原 `OutboundDirectEditor/outboundDirectFields` 的局部控件→原 `editGroup('outbounds', text)/formsEditKey`→原 `PATCH`/`PatchDraft`/F22 Save typed `Document.Outbounds[].Freedom`→同库 GET/FrozenCompilation→`preview.go` 原 outbound carriers→`BuildNodeIR`/C13-F05→C17-F03 `renderFreedomSettings`→原完整 HTTP Compile。Web 只编辑现 typed Draft；Go/API/types/schema/renderer 全部只读。

原 provider 事实：`FinalRules []FreedomFinalRule` 与每条 `Network/Port/IP` 均 `omitempty`；`Action string` 无 `omitempty`；`BlockDelay *FreedomRange` 为可选 pointer；port 的 `from/to uint32`、delay 的 `from/to int32` 都无 `omitempty`。BuildFreedomOutboundIR 只映射并检查原组合；renderer 不验证 action/network/IP/端口业务含义。未知 action 的 Compile 成功不证明 Core 接受，不能捏造它在本 Compile 中必然失败。

## 全部控件及 presence

原 selector 只选 current local 已有 Freedom/Blackhole，不自动选/创建目标；身份 `id/tag/protocol/send_through/dependency_outbound_id` 继续只读。仅 Freedom 显示 final_rules 分组，Blackhole response 和 Freedom 原常用/fragment/noises 行为保留。坏 JSON/顶层数组/目标臂沿原错误提示保原文本；无协议转换、通用 routing/GeoIP/GeoSite 管理或新顶层入口。

| 成员 | 明确编辑与输入 | 原保存/renderer 含义 |
|---|---|---|
| `freedom.final_rules` | 有序对象列表 Keep/Use/Unset；Add 空 `{}`、Remove 指定行，只保留/尾追加/移除，不新增排序功能 | 空列表/null 保存经 omitempty 省略；非空保规则顺序，输出 `finalRules` |
| 每条 `action` | string Keep/Set/Unset；原样含空串/空白/未知值，不默认 allow/block；可提示固定 Core 的 allow/block | absent/null 保存为 `action:""`；renderer 原样输出 action，不做 Web/Core 业务校验 |
| 每条 `network`、`ip` | 各有序 string 列表 Keep/Use/Unset；Add 空 string/Remove 指定项；保空/重复/顺序/空白，不 split/trim/过滤 | `[]`/null 保存省略；非空数组原顺序输出；网络、IP/CIDR 或 geoip 字符串解释属于 Core |
| 每条 `port` | 有序普通对象列表 Keep/Use/Unset；Add 空 `{}`/Remove 指定项；每项 `from/to` 各 Keep/Set/Unset，十进制 JSON uint32 `0..4294967295` | 非空对象端点缺/null保存为 0；输出原顺序的单值/`from-to`，再逗号连接；Web 不编辑 wire 字符串 |
| 每条 `block_delay` | 可选普通对象 Keep/Use/Unset；`from/to` 各 Keep/Set/Unset，十进制 JSON int32 `-2147483648..2147483647` | 非 nil 空对象保存 `{from:0,to:0}`，输出 `blockDelay:"0"`；否则原单值/范围串；不按 action 清理或隐藏失去编辑能力 |

1. 所有动作默认 Keep 完全不写。Use 仅复用原普通容器，或从 absent/null 建空对象/列表，应用明确子编辑；Unset 只删该字段、不剪父对象。所有容器为普通对象/有序数组，数值经原 lossless helper 的 Go 表示范围处理，不新增端口 `1..65535`、范围大小/先后、action/network/IP 或 delay 正负业务规则。
2. selected final_rules 非空错误 shape（非数组、非对象 rule；network/ip 非 string 数组；port 非对象数组；block_delay 非普通对象）不得静默重建或过滤，沿原局部错误方式保 JSON。未改 scalar 的 null/未知/非通常表示保 Keep；只有明确 Set 检其真实输入表示。其余无关协议臂/字段不扫描或修复。
3. rule/port 行有稳定局部身份，移除较早项不丢后项暂存编辑或顺序；网络/IP 行也保明确值和顺序。Add 不补 action、端点、network/IP 或默认 rule。折叠/成员动作/父动作切换不丢编辑；父 Keep/Unset 时所有暂存子编辑及错误不生效、不挡 Submit，回 Use 恢复编辑和必要表示错误。
4. 只将所选 `freedom.final_rules` 的明确差异写入原 lossless outbounds 文本；原 Freedom 常用/fragment/noises、未知成员、其他 arm/outbound、数值 token/presence/null/empty/0/false/对象与数组顺序及另三组文本保持。原 Direct 同 Submit 的其他明确编辑仍按原合同。Cancel 和全无差异 Submit 返回原文本，不以 stringify 重建 no-op。
5. local 未改词法/presence 保真、typed DB 标准解码/unknown 剔除/零值与 omitempty、renderer 产物分开：列表 Use `[]` 可在 local 明确出现，但保存后省略；range Use `{}` 的端点持久为 0；Action Unset 后持久仍是空字符串。renderer 从保存值输出，不承诺 DB 原文字节等同 local；Compile 不表示 Core 配置解析、实际阻断/允许、网络/VM/SSH/Push 或 applied。
6. 全部 Submit（含 no-op）沿原 editGroup/formsEditKey 的双向失效和两 REALITY 生成 guard；目标/text/Node/API/pending/Save/重读/恢复隔离不变，无新失效/配置/身份来源。Submit 零 HTTP/持久；Save 失败保 local，未 Save Compile 仍旧保存值。无需改 XrayPage 接线时不动它；不得重构 shared helpers/生成器/其他编辑器。

## 精确单写路径与剩余边界

Worker tracked 仅以下路径（可选文件须确有本题需要）：

- `web/src/features/xray/OutboundDirectEditor.tsx`
- `web/src/features/xray/outboundDirectFields.ts`
- `web/src/features/xray/OutboundFreedomFinalRulesFields.tsx`
- `web/src/features/xray/outboundFreedomFinalRulesFields.ts`
- `web/src/pages/XrayPage.tsx`（仅原接线/失效必要项，优先原内部表单）
- `web/src/styles.css`（仅本分组确需样式）
- `web/tests/OutboundDirectEditor.component.test.mjs`
- `web/tests/XrayPage.component.test.mjs`（仅本题受影响证明）
- 本任务 **Worker 实现与随交证据** 节；其余正文归 PM。

各自 assigned `.local/outbound-freedom-final-rules/` 的必要 source/input/result/cache 可写，正常 ignored production build 可写。Worker 不读 PM 私有预封 input/oracle/key，不写其他树、共享 Supervisor 包或旧原件。其他 tracked（types/API/所有 Go/schema/migration/package scripts/lockfiles/shared helpers/治理）只读；确需直接依赖扩路径先沿 PM→Supervisor，不借旧 task allowlist。

PM 单写 `docs/pm/PM16/{README.md,PLAN.md,WEB.md,REFERENCE_NOTES.md,workers/outbound-freedom-final-rules-form.md}`；`workers/outbound-direct-form.md`、`workers/draft-workspace-ui.md` 仅本题 consumer/过时仅 JSON 句与剩余边界，旧 #1905 验收原证据不改。`docs/core/STATUS.md` 仅当前协调/本题配置编辑/剩余缺口；`ARCHITECTURE.md` 仅本题唯一生成链与旧仅 JSON 句。catalog 源 `docs/catalog/active_function_ownership.csv`、镜像 `FUNCTION_CONTRACTS.md` 仅 C29-F04/F06 八字段 input/output/debug_event/test/paths/active_worker_task/responsibility/state_contract，保其他原合同、calls/callers/edges/永久 owner/points/其他行。必要文档与产品同一 PR，按已核事实写，不预写 merge/accepted/archive。

保原身份/Binding/独立 A-B/非零账本/Task/revision/history/内部来源及已验 capability；Profile 真来源、完整协议转换、Binding partial、历史直接部署、Relay/Copy/WARP 与其他完整能力仍归原 owner。无新 API/provider/Go/renderer/Core 校验/网络/VM/Push 证明，无默认 Freedom/自动绑定/通用路由或 fallback/兼容删除；无本题获准未完成债。

## Reference 与可运行材料

固定共享只读 Reference 本人必须实读：Xray-core `5ca6f4b7d4dc20a881d4330e498892697627ec0c` 的 `infra/conf/freedom.go` 中 FreedomFinalRuleConfig、Freedom Build 的 finalRules 循环、完整 Rule.Build；3x-ui `2730e4d071ae7d05225d44930463fccfa89b630e` 的 `frontend/src/pages/xray/outbounds/protocols/freedom.tsx` finalRules 控件与 `frontend/src/lib/xray/outbound-form-adapter.ts` Freedom 读取/输出。采用局限于 Freedom 的有序行；不采用默认 allow/block、legacy ipsBlocked 回填、数组折成 wire string/trim/过滤、按 action 丢 blockDelay、GeoIP 数据库管理或通用 routing UI。Core action 规则与 network/IP/端口解释留 Core，Web 使用现 typed 成员及精确表示。

现有正常 production 方法只读来源 `/work/xui/.local/outbound-combination/2099/PATH_MAP.md`→`materials/{README.md,setup.sh,prepare.go,audit.py,run.py}`（原 PR2100 merge 为本题基线）；只取所需准备/启动/同库重开/全表快照源码方法，不复制旧 input/DB/key/result/大包。需要更早方法可按该 PATH_MAP 的 #2091 来源定向读。旧 #1905 的本轮证明只取原合同/验收结论，不解包或重跑旧完整资源。

Worker 随交自己的少量可运行必要 sources，建议 `.local/outbound-freedom-final-rules/materials/{README.md,setup.sh,prepare.go,audit.py,run.py}`；入口参数 `--repo --input --run --go`，prepare 物理路径在 assigned module，正常 `web/build-production.sh` 不 skip。README 写真实 prerequisites、命令、版本/源 hash、观察限制、失败原件与所有必要材料入口。new run 不覆盖旧结果，caller supplied 新 SQLite、严格持久 32-byte Base64 key、free loopback port；保秘密只在受限 local，不发布到 Git/GitHub。

参数 input 沿原准备 keys：role、node_id/node_alias、other_node_id/other_node_alias、client_id/client_name/client_email、entry_uuid/entry_stat_identity/hy2_auth、inbound_id/inbound_tag/entry_address/entry_port、core_type/target_version/api_address、preserved_internal_id/tag/address/port/server_name/reality_public_key、preserved_service_uuid、db_path/secret_key_file/controller_port/default_outbound_id。本题再显式给 `preserved_freedom{id,tag,freedom}`、`preserved_blackhole{id,tag,blackhole}` 与一个 `targets` item（outbound_id/outbound_tag/send_through、原 typed freedom 含两条 baseline final_rules、两条完整 `edited_rules`）。default_outbound_id 指 target。runner 用真实 repositories 建立合法既有目标与独立保全状态作为**准备**；目标后的所有本题修改必须使用真实控件，不手写 textarea/SQL 代替。

最小固定动作可先编辑第二条旧 rule、Add 空 rule 并明确填第二条 edited rule，Remove 第一条旧 rule，证明暂存编辑/顺序及无 seed；最终恰好两条 edited_rules。每条 action/network/ip/多个 port range 与 block_delay 都通过实际控件。PM 派工前自行封存不同 **Birch/Fir** input 与 baseline/edited/empty 三份完整十二字段 literal 于本人 `.local/outbound-freedom-final-rules/pm/`；期望不调用本题 UI helper、不从真实输出反推，Worker 自选不同合法 input，入口支持 PM 参数。PM 自己审每份 source/输入/断言后用该材料亲跑；必要证明入口缺失由原未 accepted Worker 补交，不让 PM 长期重写。

## 最小证明及完成

1. 本新增公共组件证明完整 nested/list/presence、精确 uint32/int32、空/未知/未改 token 与内容、稳定行增删、父 Keep/Unset 忽略子错误、Cancel/no-op。实际 Page 仅本题受影响 Direct 同 Submit/no-op 与原 key/两 guard、现 Save 失败保输入/失效的必要案例；适当受影响组件、typecheck、正常 build。未变旧 30 入口/全字段/Core/VM/Push 矩阵只按原版本复用，不扩覆盖率/安全专项。
2. 新 DB/key 正常 embedded SPA：已有 Freedom 两条不同规则的全部成员控件、明确 Add/Remove/保序→原 Submit；完整 unsaved Compile 等于 baseline；原 Save；同 DB/key 新 Controller PID/新 Chromium profile 逐个动作切 Use/Set读取所有目标控件；完整 Compile 等于预选 edited literal，原 Save/回读/Compile 无隐式 Push。
3. 一个明确列表 presence 分支：原 final_rules Use 后 Remove 全部行→Submit 的 local `[]`→原 Save→typed omitempty 省略→完整 Compile 等于 empty literal；原打开控件/保存回包显示 absent。未保存该动作仍 Compile 旧 edited。无需强凑 action 的 Compile 业务失败；组件/现 Page 的 Save 失败保输入足够，不加 SQL/网络故障矩阵。
4. 每阶段亲核整个 Document 与原 HTTP 完整 data，只所选 final_rules/相应 renderer 产物变化；身份/maps/其他 Freedom 字段、arm/outbound/三组配置保持。全 schema/表/列/行/BLOB 一致读快照；纯 local/GET/回读/Compile/start-stop 零写，Save 只目标 document/draft_version/updated_at 且 +1，CreatedAt/applied/其他 Node/独立身份Binding/非零 A-B/账本水位/Task/revision/history 不变。prepared historical seed 明示；normal polling 保持，若 invalid-key-before-TCP/sentinel 隔离仅证明该前提，不冒真实 Node 健康。
5. Worker 首次真实集成用 checkpoint 回 PM；完成自身实现/材料/证据节后 delivered、简短 final。PM 亲审 spec/diff/provider-consumer/材料，以不同预封 input/fresh DB-key 独立亲跑，能力 checkpoint 回 Supervisor；更新同 PR 全部必要 current/source-mirror，独立产品 review/merge，同步 #2101/#5，Worker close/自然终态/精确 archive 或已交清机械 pending、必要资源保全回收。整个 PM 目标完成才 delivered/自然 final，PM 原树/本地唯一 branch 留 Supervisor；accepted 后仅原机械尾项，不恢复角色或假称归档完成。

## Worker 实现与随交证据

唯一 WORKER-PM16-2101 实现提交 `1b41ae10`（完整 SHA 见随交 `final-package.md`），在 assigned detached 树完成；由 PM 集成到唯一 [PR2102](https://github.com/wcyws/xui/pull/2102)，Worker 未创建或推送其他 branch/Issue/PR。新增 `OutboundFreedomFinalRulesFields` 与局部 helper，原 Direct 中接读 shape、暂存编辑、表示错误门控及 apply；复用 XHTTPField/FieldEdits/lossless 和原 selector/dialog/Submit，不改 XrayPage、shared helpers、Go/API/types/schema/renderer 或样式。完整 action/network/ip/port/block_delay 与有序稳定行、Add 空对象/string、Remove、父 Keep/Unset 暂存子编辑不生效、回 Use 恢复、Cancel/no-op 已实现；原 Freedom/Blackhole/identity/未知成员及其他 outbounds 保留，无业务/fallback/兼容删除。

本人实际 fetch `origin codex/pm16-freedom-final-rules` 得 `edd449664288fd8a3a406616bc1f4730aeff89d0`，assigned HEAD 已包含该精确公开文档版；完整任务冻结 SHA256 `1a8d036b76395fc40d907f8d097b933eaa3d90cd26bc0b8fc47bc877f739a3fe` 已核并回执 PM，未声称分支自动同步。完整启动入口/USER_REQUIREMENTS/适用 DELIVERY 与 WORKFLOW连接及回执报告/GITHUB、本题 current、PRODUCT适用节、CONFIG_FIELDS Freedom、完整适用 Direct/workspace/Save/Frozen/Preview合同及实际 typed→保存→carrier→builder→renderer链均实读。固定 Core `5ca6f4b7` FreedomFinalRuleConfig/finalRules循环/完整Rule.Build、3x-ui `2730e4d0` Freedom控件与读取输出本人实读，采用有序局部行；不采用默认action、legacy回填、wire字符串/trim/filter、按action清delay或通用GeoIP。源版本/hash/范围在本人 `.local/outbound-freedom-final-rules/read-evidence.json`。

首次实际身份 capi、自有 HOME/CODEX_HOME、唯一角色/直属 PM、clean detached/cwd、持久 cwd list 与非空 turn 已核；thread `01a14c7f-c95c-7c60-86fc-a6754121d459`、turn `01a14c7f-ca23-71c3-94db-5ede56d0cc7e` 实际 gpt-6.1-sol/high、never/danger-full-access，记录 `actual-turn-config.json`；请求配置与全局 `config/read` 默认单列，未替代实际 turn。无辅助 agent。首次 status/冻结取版回执及真实能力 checkpoint 已通过 role-mailbox 回 PM；精确事件与后续产品/lifecycle 事实由 PM 记录原 Issue/消息箱。

正常 production 独立 Cypress/Aspen 输入（不同于 PM Birch/Fir）亲跑 `.local/outbound-freedom-final-rules/run-01/`：真实 repository 预备合法已有目标及独立保全；两个完整 edited_rules 的全部正常控件，先编辑第二旧行、Add 空行明确填值、Remove 第一旧行保编辑和顺序→原 Submit/local→unsaved Compile=baseline→原 Save→同 DB/key 三个不同 Controller PID/新 Chromium profile 实际控件回读→完整 Compile；final_rules Use/Remove 全部行的 local `[]`→原 Save 后 typed omitempty/实际 absent 控件与完整 empty Compile 同样通过。7 次完整十二字段原 HTTP data 与运行前输入/既有 wire 语义预封的 baseline/edited/empty literals 全等；期望未调用本题 UI helper、未从实际输出反推。每阶段完整 Document/原 data 核对，仅目标 final_rules 及对应 renderer 产物变化。

全 schema/表/列/行/BLOB 在单一 SQLite 读事务快照：46 schema 对象、22 表、42 行、3 BLOB；两次 Save 仅目标 `document/draft_version/updated_at` 且各 +1，CreatedAt/applied、其他 Node/身份/Binding、非零独立 A-B/账本水位、raw/history/revision/Task/log 保持。所有 local/GET/Compile/start-stop/回读零写，Submit 零 HTTP；normal polling 保留，invalid-key-before-TCP + loopback sentinel 0连接仅证明该隔离前提。三个 Controller 正常 SIGTERM exit0/端口释放见 `run-01/cleanup.json`，不称真实 Node 健康或 applied。

必要五源唯一在 assigned `.local/outbound-freedom-final-rules/materials/{README.md,setup.sh,prepare.go,audit.py,run.py}`，支持 `--repo --input --run --go` 与冻结 caller keys；正常 `web/build-production.sh` 无 skip，产出嵌入 SPA/Controller。README 写 prerequisites、复跑命令、输入、原件及限制；`material-manifest-final.json` 为最终源 hash，`final-package.md`/`retained-manifest.json` 点明全部必要原件（只在受限 local，不发布 key/凭证）。原 #2099 仅少量准备/启动/重开/快照源方法只读参考，没有复制旧 input/DB/key/结果/大包。

验证：`node web/tests/OutboundDirectEditor.component.test.mjs` 完整新增 nested/list/presence、uint32/int32、空/未知/未改 token、稳定行、父子门控、Cancel/no-op 通过；`XUI_FREEDOM_FINAL_RULES_ONLY=1 node web/tests/XrayPage.component.test.mjs` 独立短分支只核受影响 Direct共同 Submit/no-op、一个原 Basic 入口双向失效、两 REALITY guard、Save失败保输入及 target/text/Node/API/pending/Save/reload/restore lifetime 通过；`npm --prefix web run typecheck` 与上述正常 production build 通过。旧 Page 正文保持；首次误用完整 Page 套件虽通过，其原日志保留，后按 PM 指令用本题短分支，不将旧矩阵作为本题新增要求。初始 Direct测试按钮lookup、Page短分支 deferred promise/夹具数值类型的测试自身失败与全部原日志保留，修正后通过，产品未因此扩范围。production run-01 一次通过，无失败生产原件被覆盖。

保存/编译仅证明中心持久和现 provider 消费：列表空值省略、Action/range零值及 renderer范围串与 local保真分开；未知 action 可能 Compile成功，不推 Core接受/阻断允许/网络/VM/SSH/Push/applied。PM不同输入亲审/亲跑、review/merge、accepted/archive及资源收口归 PM，本节不写其结论。

## PM 独立验收与交付

PM 已亲审 `1b41ae10ee6b2cd891e141ead7737dd77d5c6d24` 产品 diff 与 `218c03989c8ff9e8d5fd343d57a22afc465b37bf` Worker 完整交付，实际只有四份局部产品 source、两个受影响组件 test 与本题 Worker 证据节；全部适用 spec/provider-consumer/Reference、shape/presence、完整 uint32/int32、稳定行及父动作门控与原 lossless Submit/key/两 guard 对照一致。原 XrayPage/shared helpers/Go/API/types/schema/renderer/依赖/样式均未改，无业务/fallback/兼容删除或新来源。亲审后未发现产品返修项。

Worker 随交 `materials/{README.md,setup.sh,prepare.go,audit.py,run.py}` 五源已逐份读取来源、准备、原 HTTP/SQLite 快照和全部控件断言；PM 原字节取得到本 assigned `.local/outbound-freedom-final-rules/materials/`，最终 source hash/来源记录 `pm/source-integration-review.json`，runner 未被 PM 改写。PM 用派前不同 Birch/Fir 合法输入 `pm/preselected-input.json`（SHA256 `09e19b81c16d6e86bad0e1e62f00580f8c4c03fc38b3b39f9479ca877f406572`）和独立 baseline/edited/empty 完整十二字段 literal `pm/preselected-oracle.json`（`ad5130c4ea7d8cd165a47ca157acf42072905bb01477179fa694e31f2850cbde`），两份封存 hash 未变；期望未调用新 UI helper、未从实际输出反推，也未复用 Worker 的 Cypress/Aspen input/DB/key/result。

本人正常 production 命令为 `PLAYWRIGHT_BROWSERS_PATH=<本根>/pm/browsers <本根>/pm/proof-venv/bin/python <本根>/materials/run.py --repo /work/xui/.worktrees/pm16-freedom-final-rules --input <本根>/pm/preselected-input.json --run <本根>/pm/run-01 --go /home/capi/.local/go1.27.1/bin/go`；本根为 assigned `.local/outbound-freedom-final-rules/` 的绝对路径。新 SQLite/严格持久 32-byte Base64 key、正常 web/build-production.sh/Go 嵌入 SPA，没有 skip、手写 textarea 或 SQL 代替目标编辑。一次 `pm/run-01` exit 0：两条完整规则的 action/network/ip/多个 port 与 block_delay 全部实际控件、编辑后行/Add 空行/Remove 前行的暂存编辑及顺序、Cancel/Use-noop、原 Submit/未 Save Compile、原 Save、同 DB/key 三个新 Controller PID `988360/988458/988552` 和新 Chromium profile 的全目标实际控件回读均通过。明确 Use 空列表/Remove 全部行后 local `[]`，Save 后 typed omitempty 省略，新页面显示 absent。

本人私有短比较器只读原 HTTP/快照，独立将 baseline/unsaved-baseline/edited-saved/edited-reopened/unsaved-edited/empty-saved/empty-reopened 七次完整 data 的十二字段逐一与派前 literal 比较，全部相等；只目标 finalRules 的阶段产物变化，空阶段省略。整个 Document 与 46 schema/22表/42行/3 BLOB 逐项核对：14个命名纯操作及 shutdown 快照零写，两 Save 只目标 `document/draft_version/updated_at`、版本各 +1，CreatedAt/applied、其他 Node/出站/arm/三组配置、身份 Binding/独立非零 A-B/账本水位/Task/revision/history 全等。Controller 三 PID 均自然 exit 0、端口 `49565` 已释放。独立结果入口 `pm/independent-full-response-checks.json`、`pm/independent-document-db-review.json` 和 `pm/run-01/` 保原 HTTP/DB/snapshot/trace/截图；密钥只在受限 local，Git/GitHub 不外发。

PM 另亲跑原 Direct 组件、新题最小 `XUI_FREEDOM_FINAL_RULES_ONLY=1 node web/tests/XrayPage.component.test.mjs` 和 typecheck，均 exit 0；完整 nested/list/presence/精确端点/稳定行/父动作/Cancel-no-op、原 Submit/no-op reciprocal key/两 REALITY guard 与 Save 失败保 local 的必要案例通过。旧完整 Page/全字段/Core/VM/Push 矩阵未重验；旧 #1905 原证明保留。正常 polling 保持，测试准备的 invalid-key-before-TCP 隔离下 sentinel 连接为 0；这只证明该准备前提下的 UI/Save/回读/完整 Compile，历史/applied 为显式 repository seed，不冒称 Core 接受、Node 健康、阻断/允许网络或 Push/applied 成功。

必要 current/三个消费者语义/目录/source-mirror 与产品同 [PR2102](https://github.com/wcyws/xui/pull/2102)。PM 的实际 review/merge、Worker 业务验收和原 ID 归档/资源保全回收、精确提交与公开取版回执留原 [#2101](https://github.com/wcyws/xui/issues/2101)/消息箱及唯一 `.local/outbound-freedom-final-rules/PATH_MAP.md`；完整 PM 目标完成才 delivered，PM assigned 树/唯一本地 branch 留 Supervisor。`local` 未改词法、typed 空串/零端点/列表省略、renderer 范围串与网络含义分别保持，没有本题未完成债。
