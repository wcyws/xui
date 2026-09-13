# XUI 当前状态

更新时间：2026-09-13。以下为 Supervisor 最近核对的高层事实；Git/GitHub/Role 与代码使用前仍须 fresh 查询。

## 当前量化与活动任务

工程实现估算约32%。[基线统计](PROGRESS_2026-09-13.md)为181/534项、479/1571点；C17-F10新增4点、C11-F04与C17-F01各新增5点、C01-F21/F22各新增2点后，按同一口径增量为186项、497点（31.6%）。这是可定位主线实现覆盖，不是逐合同重新终验或端到端完成率。

同次节点模型聚合、完整配置编译及 PM17 typed Draft 初始化/读取/修改保存已交付，对应 PM/Worker 已自然返回并归档，本轮产品分支已清理。后继是 C10/HTTP 真实服务接线、PM04 同次身份读取与 PM17 冻结/预览；不重复派遣 F04/F01/F21/F22，也不把仓库能力称为保存→预览→Push 已闭合。

Supervisor `01a09b40-cf12-7fe0-bab8-0e2f940c572d` 已完成接管、确认并归档前任。PM04 `01a09b44-778a-7503-bf51-40389e879b34` 的 [#1262/#1266](https://github.com/wcyws/xui/pull/1266) 已交付、最终返回并归档；其 Worker 由 PM 自然收口，临时树由 PM 实际移除，本轮实现分支已无。[最终证据](https://github.com/wcyws/xui/issues/830#issuecomment-5654184065)已回读。

PM17 `01a09b4d-4dcd-75a2-b1e7-d76e98313381` 在 assigned `296b/xui` 推进 C10-F06 [#1263/#1264](https://github.com/wcyws/xui/pull/1264)，provider 已合入并释放 catalog，唯一 Worker 已经 PM 启动核验。接管历史和两条 PM 多轮通信开始增加上下文混杂风险，本 Supervisor 已冻结后续新 Function；当前 PM17 继续自然完成，待最终返回后 fresh 持久化并提供完整交接提示词；按用户最新要求本轮停止，下轮由用户手动接续，不创建继任任务，不以阶段消息或 idle 代替最终返回。旧 #197/#201 均保全关闭，依赖分支与后四级 stack 不自动 rebase 或清理。

## Zcode 返回交接

ZSB-R06 / [#291](https://github.com/wcyws/xui/issues/291) 已返回 [PR #1265](https://github.com/wcyws/xui/pull/1265)，固定 head `c19fa351e3810b0a5c87a66cae19f5bf245c2063`，目标 `zcode/docs-mirror`，仅7个 `zcode_docs/artifacts/ZSB-R06/` 文件。Supervisor 已核对[返回包](https://github.com/wcyws/xui/issues/291#issuecomment-5654163901)、公开标签及 PR fixed head，尚未由 PM06 独立验收。它是隔离配置示例/回执，不是主线 consumer 前置，也不把 Zcode 自报双检查称为 Codex 验收。

本轮已冻结后续新派遣；按用户最新停止指令，本轮只保全返回并纳入完整提示；下轮手动接管后优先在可用PM槽位安排新的正式 PM06，不恢复旧Role，不要求用户再次搬运或提醒该返回。Supervisor 在等待 PM 的正常监控轮次也主动核对返回，正式交接携带 fixed head/owner/未验收事实；不声称有后台实时唤醒。动态公开状态使用前 fresh 查询，职责只认[协作协议](ZCODE_COLLABORATION.md)。

## 接管结果

Supervisor `01a09b40-cf12-7fe0-bab8-0e2f940c572d` assigned `/home/capi/.codex/worktrees/2339/xui`，真实 rollout 为 Astra medium、danger-full-access/never；capi 自有 HOME/CODEX_HOME/config/auth、sudo uid0、GitHub wcyws 已核验。fresh HEAD/origin/main=`08b73a365fc846e59e9c2898d0acc3a4c9c12326`，#1258 MERGED/#1257 CLOSED，文档远端分支已删除；F21/#1254 与 F22/#1259 merge 状态、PM 独立验收和终态证据一致。前任 `01a09af2-cdaa-7fe0-9c10-942574f87528` 已收到短确认并在归档列表确认，不等待回复。接管依据见[Draft 交接](SUPERVISOR_HANDOFF_2026-09-13_DRAFT_STORE.md)，本轮状态维护见[#1260](https://github.com/wcyws/xui/issues/1260)。

## 已交付能力

- **同事务用户与绑定读取**：C01-F12/F18 补强 [#1266](https://github.com/wcyws/xui/pull/1266) MERGED `be7189c6`、#1262 CLOSED。显式 `GetTx`/`ListBindingsByNodeTx` 只使用 caller 提供的事务，返回原 GlobalClient/NodeClientBinding，保持真实凭据和独立统计身份；不生成身份、过滤资格或管理事务。PM [独立验收](https://github.com/wcyws/xui/pull/1266#issuecomment-5654167666) 通过真实 SQLite 未提交数据/已结束事务及既有直接读取链验证；验收/final/merge store/clients 树均 `d686215dd216f01086087edd3000c5d536dbb9da`，final/merge 全树 `c14db57ffce7a790e79de84e18b2b3f03434f0bd`。PM17 [#1263](https://github.com/wcyws/xui/issues/1263) 接续消费，不把 provider 补强称为预览已完成。

- **持久 Draft 修改保存**：C01-F22 [#1259](https://github.com/wcyws/xui/pull/1259) MERGED `3181184a`、#200 CLOSED。`Save(ctx,input drafts.Draft) (drafts.Draft,error)` 真实 UPDATE 并在同事务读回，保存 caller Version、保留 DB CreatedAt、本次 UTC UpdatedAt，NotFound 不插入、失败零结果及 cause 保留。产品仅 save.go/save_test.go；PM [独立验收](https://github.com/wcyws/xui/pull/1259#issuecomment-5653885476)证明真实迁移→创建→保存→reopen 读回、typed/Core/patch与最小错误行为。验收/final/merge store/drafts 树均为 `5f58fe7c9b7e6bc5e98fd02a70ade07103b76025`，final/merge 全树 `02bc3f4097cf887fad8ab92372e21484a963d7a4`；[最终证据](https://github.com/wcyws/xui/issues/1253#issuecomment-5653907999)已回读，PM/Worker自然返回归档、本轮分支已无。Worker目录/登记归档后消失的来源未核实，PM已[撤回未经核实归因](https://github.com/wcyws/xui/issues/1253#issuecomment-5653914535)。不等于 C10/HTTP 或预览/Push 完成。
- **持久 Draft 初始化与读取**：C01-F21 [#1254](https://github.com/wcyws/xui/pull/1254) MERGED `36077d58`、#196 CLOSED。`storedrafts.NewRepository(db,tx)` 与 `GetOrCreate(ctx,nodeID) (drafts.Draft,error)` 使用一次真实事务读取/创建 typed Document；生产 migration 2008 已注册。Core 初始明确未配置，不生成业务身份/监听或默认元数据；patch absent/null/value 保留。PM [独立验收](https://github.com/wcyws/xui/pull/1254#issuecomment-5653764173) 覆盖生产迁移、创建/幂等/reopen 与 typed/patch 读回；8个产品文件从验收到 merge 未变，final/merge 全树同为 `26174ec398c14e4d2f276c4834b5be4d54c5e096`。[Supervisor 生命周期核对](https://github.com/wcyws/xui/issues/1253#issuecomment-5653794738)已落盘，PM/Worker自然完成归档、本轮分支已无。SQL seed 只证明读取，不表示修改保存、预览或 Push 已闭合。
- **完整配置编译**：C17-F01 [#1246](https://github.com/wcyws/xui/pull/1246) MERGED `f5b411fc`、#1245 CLOSED。`CompileNode(CompileInput) (CompiledNode,error)`消费同次PM05聚合及显式统计身份、Core/version/APIAddress和patch presence/value，真实组合已有片段，返回一致的final Config/JSON、身份/成员映射与trace；错误零产物。PM独立定向验证和官方Xray26.7.28对未patch/合法patch完整配置的实际检查通过；验收/final/merge compiler树同为`522424634439410d8a1053e2254cf22e3e678388`。[最终证据](https://github.com/wcyws/xui/issues/298#issuecomment-5653521238)已回读，PM/Worker自然完成并归档，产品分支已无。当前renderer版本范围不等于永久产品版本限制，官方配置检查不等于节点Apply或中心确认。
- **完整节点输入聚合**：C11-F04 [#1242](https://github.com/wcyws/xui/pull/1242) MERGED `02f88452`、#1241 CLOSED。`xraymodel.BuildNodeIR(NodeBuildInput) (NodeIR,error)` 同次生成 resolved neutral、typed入站/出站、真实warnings/validation及neutral fingerprint；按stable ID和实际ClientRefs投影成员。PM独立验证真实compiler消费、跨协议身份、stream/advanced保留、错误零产物与输入不变；验收/final/merge产品树同为`d2d80b410f83ea898aa0201d4c2f756316a3f524`。[最终证据](https://github.com/wcyws/xui/issues/22#issuecomment-5653337409)已回读，PM/Worker自然完成并归档，产品分支已无。完整总配置官方Core验收及生产保存/Push尚未包含。
- **最终配置追踪**：C17-F10 [#1233](https://github.com/wcyws/xui/pull/1233) MERGED `b1d25251`，#1231 CLOSED。`BuildCompileTrace(ir.NodeIR, finalJSON)`输出稳定对象ID到实际RFC6901路径，缺失/歧义返回nil+错误。PM独立验证真实compiler/patch输出、重排和路径回解析通过；merge全树与final相同，compiler subtree为`39bf55fcfe7b40ef44b9b5a7f6ce7ab5d077c852`。[#298最终证据](https://github.com/wcyws/xui/issues/298#issuecomment-5653042531)已核对，PM/Worker自然完成并归档、产品分支无；归档后Worker目录消失来源未核实。C17-F01已消费F10，PM17 C10-F06生产consumer尚未接入。
- **高级配置合并与保护**：C11-F07 RFC7396 helper [#1226](https://github.com/wcyws/xui/pull/1226)，C17-F07 [#1228](https://github.com/wcyws/xui/pull/1228) 已合并。ApplyRawPatch 消费唯一 helper，保护必需本地 API、统计与中心管理的身份关系，合法高级字段保留，冲突返回字段错误和 nil。PM 原验收包含 Go1.27.1 定向测试与官方 Xray26.7.28 的配置/实际 StatsService、HandlerService 验证；本轮只核对交付与验收证据，不替 PM 重新终验。详见 [PM06](../pm/PM06/README.md)及其任务。
- **稳定身份与管理 API**：C17-F02 [#1212](https://github.com/wcyws/xui/pull/1212) 同次输出真实入站 JSON、持久 ClientID/CoreEmail 与精确成员映射；C17-F06 [#1216](https://github.com/wcyws/xui/pull/1216) 提供显式 loopback 管理 API 与前置规则片段。既有独立官方 Core 验证见[编译交接](SUPERVISOR_HANDOFF_2026-09-13_COMPILER.md)。
- **VLESS 认证移除**：N04-F08 [#1200](https://github.com/wcyws/xui/pull/1200) 与真实消费者 N06-F06 [#1205](https://github.com/wcyws/xui/pull/1205) 已交付；仅对给定真实 email/tag 执行热移除，不承诺存量连接全部断开或完整额度执行。
- **单运行配置基础**：Bundle v2/直接消费者 #1172、候选/Bundle检查 #1174/#1176、单运行状态存取及 IPC/PM09 读取 #1184、服务绑定 #1194 和 Core 启动原语 #1190 已交付。字段/接口及最小验证继续由 [PM07](../pm/PM07/README.md)、[PM08](../pm/PM08/README.md)持有；这些基础能力不等于完整 Apply。
- 文档全面集成 #1168 与后续参考优先/身份批准规则已进入主线；[审查范围](REVIEW_PROGRESS.md)只证明报告中的实际阅读和验证，不代表全产品完成。

## 尚未闭合与下一依赖

1. **生产配置输入与预览**：PM05聚合、PM06总编译和 PM17 typed Document/GetOrCreate/Save 已交付；C10/HTTP 保存服务、同次凭据/统计身份冻结和 C10-F06 生产调用仍缺。Core/version/APIAddress 与 patch presence 已有真实持久读写，不能再称存储整体不存在；编译投影和服务 caller 尚未接线。PM04身份仓库/C09-F08已存在，但view不带凭据、不保证跨Draft/Client原子冻结；PM04 已由 #1266 提供同一事务的 GetTx/ListBindingsByNodeTx，PM17 实际消费仍在进行。PM03→PM01同源Agent配置传写仍未接线，不能用测试helper或默认端口冒充provider。
2. **策略与资格**：PM10 C23-F09 要消费同次最终编译产物、冻结身份及资格；N06-F01/F05 的评估/执行、跨节点用户贡献入账与资格同步、生产 Agent composition 仍未闭合。节点 counter/collection-policy 已有，不能再次写成持久层整体缺失。
3. **真正部署生效**：PM07/08 的 revision/Bundle 绑定、N07-F04/N08-F06、限制重施加及真实运行记录仍未闭合；N07-F08 缺可信 revision 来源。中心必须按真实节点运行结果推进已应用状态，unknown、上传、语法检查或 policy 落库都不是 Apply 成功。

上述以 current catalog、PM README 和当前代码核对，是能力缺口而非自动派遣队列。PM17 已同步 F21/F22、真实 WithTx 调用及 F06 的实际产物说明；后继按 #1249 已接受边界和 fresh 代码选择最小服务/读取任务，不重做选题或产品终验。PM04 事务读入口已由 #1266 合并，README/catalog 已交接 PM17；此片不增加 Function 数量，不把读取补强记为预览已完成。没有新增产品裁决待用户回答。临时官方 Core 验证不代表真实 systemd 节点部署、HY2 enforcement 或完整产品端到端可用。

## 裁决与保全

中心保存/显式 Push、节点单运行配置、节点额度独立和用户额度跨节点、离线继续服务与补账、高级 patch 不改受管用户/认证关系均沿用 [PRODUCT](PRODUCT.md)。已批准并完成的旧 Bundle/A-B 状态迁移不重问；整个数据库、物理配置/二进制和失败恢复删除未授权。Zcode 公开异步接口按既有协议运行，历史 Zcode/Dependabot Open PR 不自动恢复为新任务。PM自然判断相关Reserve，Supervisor核验短回执，不专门找活。

共享 `/work/xui` 的 HEAD 保持 `06ccb0e33bb68a2cf5fcdfdeac04c97fa290f238`，它不是产品最新基线。原 index SHA256 `8c6c628edb422e7def8afdbeef0d627773da75e03ae03cd5a33a27bd2804dd5e` 已 fresh 复核；本 Supervisor 仅在 assigned 2339 工作树维护权属文档，不 reset/clean/checkout/merge/rebase 共享工作树。前任 c002 目录此前缺失的原因未确认；原 ref 9dbd7b90 与完整文件树归档继续保全，不反复重建或推断清理来源。其他历史资源不清理。

前任原文档备份和接管证据位于 `/home/capi/.codex/task-artifacts/xui-supervisor-recovery-20260913-01a09a65`。此前指定保全包继续保留，存在性在使用前核对，不从旧文档推断资源仍在。当前工具链位置由 owning PM 使用前自行核验。

PM17 六级旧 stack 的 exact heads、逐级独有提交与 base 关系已由 [#1253 保全记录](https://github.com/wcyws/xui/issues/1253#issuecomment-5653647172)固定；`/tmp/xui-pm17-f21-preservation` 与 `refs/pm17-preserve/pr-*` 继续保留。旧 #197/#201 已关闭，其分支仍作为旧 stack 的依赖 base 暂停保留；#209→#211→#213→#215 尚未接管/验收，不因前序关闭强删或改写依赖。
