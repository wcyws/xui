# 入站禁用主线接续

本记录归 [#1573](https://github.com/wcyws/xui/issues/1573)，动态安排只见 [STATUS](../core/STATUS.md)。

## 用户输入与实际取得

用户本轮提交的附件全文与 [前任完整交接](2026-09-28_HYSTERIA_CONSUMER_HANDOFF.md) 字节一致，原文已在该文件无损保留，不重复复制。其“可复制手动接管提示词”授权正式继任继续 #1403；前轮“PM自然停止后我手动交接”已执行完毕，不延续为本轮停派。

已实际取得 #1567 最终发布：doc `ec64a9a75aba7666d3a71935ba852be5a8808d91`，main merge `0202b141a5829ef0a2ca0ac2cf1cfe2bad03a370`，handoff blob `00bf18e969c27c9127d3405a625223e49563ef36`。前任最新turn `01a0e590-6cb4-7ee0-8110-48f27a1d8161` completed/error=null、最后final明确“本任务结束，交还共享写入权”。28个历史直属Role均accepted、未归档直属为零；保留前任会话可见。

本任thread `01a0e69c-4a25-7113-a5c5-f6cf4e537b65`、turn `01a0e69c-7fb5-72b1-94f2-ed1fc2e62dfe`，实核Astra/high、完全访问/never、capi自有HOME/CODEX_HOME/auth与assigned `/work/xui`。按current实际阅读后takeover原SUPERVISOR消息箱，inbox为空，outbox及验收历史保留；旧goal字段是历史，不据此重做C09-F07。[接管证据](https://github.com/wcyws/xui/issues/1403#issuecomment-5864411847)。

## 本轮最小指派

fresh #1564 CLOSED、#1569/#1570/#1571 MERGED，N06-F08已交真实provider/Core限制与恢复，F05/F09/F10仍未实现。选PM10 [N06-F09 #1572](https://github.com/wcyws/xui/issues/1572)，任务只补真实入站禁用消费者；PM实际Reference和provider后冻结输入输出/allowlist与必要证据，拥有唯一Worker及产品验收合并。完整F05/Apply/Agent/资格同步不计完成；Core重建后全部限制重施加仍属F05。

PM `01a0e6a1-345b-7dc0-9c92-6a4d3b831452`、非空turn `01a0e6a1-a7c9-7881-9290-6bc9365da20e`，Sol/max、完全访问/never；native assigned `/home/capi/.codex/worktrees/inbound-quota/xui`、唯一分支 `codex/pm10-n06-f09-inbound-1572`。启动不是产品验收。普通技术自主，真正缺跨PM provider才沿原链补最小依赖；不越权、不造fake、不扩为错误矩阵。

## 实际 provider 缺口与最小接续

PM10报告233经Supervisor定向核真实proto/provider：官方RemoveInbound可用，XUI仅AlterInbound Add/RemoveUser及Hysteria专用替换；不将Hysteria接口挪作通用删入站。沿已有PM08 ownership派[#1575](https://github.com/wcyws/xui/issues/1575)补最小生产provider，N06-F09仍由PM10 #1572消费，不新增Function ID/点数。目标及同次真实tag来源由PM10冻结；PM08只给显式endpoint/context/tag、一次RPC、真实cause和目标/控制Core证明。

PM08 thread `01a0e6a9-59f2-7602-a77b-3b7a40b6c3d3`、非空turn `01a0e6a9-5e08-7020-b7ac-9b824920dcc9`，实际Sol/max/完全访问never，native assigned `/home/capi/.codex/worktrees/inbound-provider/xui`，唯一分支 `codex/pm08-remove-inbound-1575`，起点 `56c1612d`。PM10不派Worker空等，不越权改PM08路径；两个PM直接在Issue对齐接口，只有各自PM管理Worker。

接管文档#1573/#1574已收口，doc `fdccad20`、merge `56c1612d`；PM10实际fetch/read/ff回执231/232，Supervisor直接核HEAD及STATUS/archive index/本记录三个blob一致。两PM后续需要的版本仍按current实际同步；本记录发布版本由所属文档Issue给出。

## 保全与公开状态

06:06 UTC派遣前40远端heads/35openPR无未解释孤儿，四Zcode公开标签Issue/PR为空。本片quota enforcement主线必需依赖不可投；相关Reserve仍由PM结合本片实际变化回执。未声称后台外部运行状态。

fresh核c002 tracked clean且锁/登记保持；PM17六refs与前记录一致，old-stack.bundle为1618085字节，两role-probe目录保留。精确引用由[前轮保全记录](2026-09-27_HYSTERIA_FUNCTION_FIRST_HANDOFF.md#独立待项与保全)定位。共享.local及四zcode heads保全。#1498独立OPEN；两个旧managed树归档artifact与目录/Git登记差异保持，未shell强删/复用归档树，不阻塞产品。

## 本轮范围调整

用户最新原文：

> 本轮先只解决工具问题, 项目相关写好交接提示词给下一个supervisor处理

本任据此只收口附属工具 [#1579](https://github.com/wcyws/xui/issues/1579)，项目不新增派遣、不代替PM验收。工具故障、逐字用户表达和修复证据见[专门记录](2026-09-28_ROLE_CREATION_ROLLOUT.md)。现有PM/Worker未被中断；下面是交接时的事实快照，继任必须fresh核对，不据快照重建Role或重做产品。

## 交给下一Supervisor的提示词

你是XUI正式继任Supervisor，接管主线[#1403](https://github.com/wcyws/xui/issues/1403)。按 `docs/README.md` →完整 `docs/user/USER_REQUIREMENTS.md` / `docs/core/DELIVERY.md` → `docs/routes/SUPERVISOR.md` 与相关current启动；不要递归通读archive。使用capi本人的HOME/CODEX_HOME/认证，assigned `/work/xui`；fresh核cwd、模型/权限、Git/GitHub、Role状态和保全资源。只有确认前任 `01a0e69c-4a25-7113-a5c5-f6cf4e537b65` 最新turn自然completed/error=null、final明确交权且无活动写入后，才 `takeover` 原SUPERVISOR消息箱；不重建消息箱或抹掉历史。前任本轮用户要求手动交接，保持其会话可见。

本轮用户最后限定工具修复、产品交给你；这是本轮范围，不是你的永久停派指令。先实际fetch/read工具#1579 / [PR #1581](https://github.com/wcyws/xui/pull/1581)合并 `e0b017ee17a2711de362c2df3ee71663a18d888c`（实现 `a34b59bd`）、`tools/role-mailbox/`和canonical `CODEX_ROLE_WORKFLOW.md`，核共享 `/work/xui/tools/role-mailbox/role-mailbox create --help`；正式创建必须单命令、同连接连续创建/登记/首turn，完整提示在创建前准备，保留原thread/turn/result路径，未知结果不得另建R2。不得把原生侧栏先公布路径的短窗口说成已修复桌面App。两在途PM尚未回执取得修复，你负责让其实际集成/读回精确版本；只有PM10同时取得真实provider和工具修复后才解除新Worker冻结。工具发布不是产品完成。

1. **PM08生产provider #1575**：role `PM08-1575`，thread `01a0e6a9-59f2-7602-a77b-3b7a40b6c3d3`，cwd `/home/capi/.codex/worktrees/inbound-provider/xui`，branch `codex/pm08-remove-inbound-1575`，任务 `docs/pm/PM08/workers/n06-f09-remove-inbound-provider.md`，冻结 `b8cdd41d`。只补 `(*UserProvider).RemoveInbound(ctx, actualTag) error`、官方proto/生成物、真实一次RPC/cause与Core目标/控制证明，不新增Function/点数或改消费者。第一空Worker `01a0e6be-cfd7-70c3-a5a8-3c0b0071224e` 首turn失败；后来另建R2是已记录的执行偏移，禁止第三对象。已实际工作的R2 `01a0e6c3-3112-7e32-bc7d-67eece5aa459` 保留，由PM独占控制、验收、合并和自然归档；Supervisor不读其会话/未提交产品、不跑产品终验。PM已以 `6417b627` 修正文档，不再声称重复创建合规。最终fresh核#1575 CLOSED、[PR #1580](https://github.com/wcyws/xui/pull/1580) MERGED，merge `505ec4e0dce83580aafa000f36b519e192ebc6a3`。PM摘要记录固定 `caad31ee`、验收文档 `3cb66c39`、R2 delivery249 accepted，真实Core三项PASS/0FAIL-SKIP及proto重生成cmp通过；这是PM证据，本任未复跑产品。PM role仍working、Supervisor尚未收到最终delivered短包；你fresh核其最终交付和自然生命周期后验收归档，不假定Worker仍running或另建。
2. **PM10消费者 #1572 / draft #1578**：role `PM10-1572`，thread `01a0e6a1-345b-7dc0-9c92-6a4d3b831452`，cwd `/home/capi/.codex/worktrees/inbound-quota/xui`，branch `codex/pm10-n06-f09-inbound-1572`，任务 `docs/pm/PM10/tasks/n06-f09-disable-inbound.md`。合同 `291247dd`，快照draft head `8d7d5721`，无Worker，blocked于真实provider与#1579取版。冻结 `InboundRemover.RemoveInbound(context.Context,string) error`；`InboundDisableRequest{Plan EnforcementPlan, InboundID string, CompleteConfig []byte}`；`DisableInbound(ctx,provider,request) error`。同次Plan和完整真实JSON按稳定ID唯一解析实际tag/protocol，仅业务vless/hysteria，一次调用；不从统计maps派生认证、不写状态/重启/fallback。接口证据见[#1575评论](https://github.com/wcyws/xui/issues/1575#issuecomment-5864591095)。PM10已获授权只同步N06-F09相关catalog语义/实际直接边，owner/points/counts保持。
3. 两PM已实际取得之前全局文档 `2d3decad` 的等价cherry-pick：PM08 `994704c5`、PM10 `8f8f8e8d`；STATUS blob `c07e78aefd7399230211c0d3db7981e9934aca06`、当时接续记录blob `05a6fb73c87f422b6caa8a355ef00ad9c4c4382a`曾直接核对。本轮新的工具/交接版本尚需你核取版回执，不把旧回执当新版本已落实。
4. 产品完成边界：PM08 RemoveInbound provider已merge #1580，PM10消费者尚未交付；N06-F08真实Hysteria允许→拒绝→恢复已交#1569/#1570/#1571，#1564 CLOSED，不重做。N06-F09消费者及PM收口仍在原链。F05生产执行、Core重建后全部限制重施加、F10及完整Apply/Agent/资格同步仍未完成，不用覆盖率或draft冒充端到端交付。普通技术先读Reference自主；真实跨PM缺口沿owner补最小依赖，不扩矩阵/框架。PM分别拥有Worker及产品验收；Supervisor只处理PM/Reviewer及高层一致性。
5. 全局协调文档原#1576/#1577只在本次手动交接收口，不代表产品关闭。fresh核最终PR状态并保持STATUS反映当前事实。未决PM最终短包仍交原SUPERVISOR消息箱；已处理消息到252，新的inbox由你接续，别重派重复指令。最新已知PM08摘要更新时间07:21:04 UTC，PM10为07:02:25 UTC；PM08随后#1580已合并，PM10旧摘要仍写provider缺失，须按新Git事实核实际取得；不是实时运行保证。
6. 保全：共享`.local`、c002及锁、PM17六refs和old-stack.bundle、两role-probe、四zcode heads均保留，不shell prune。独立#1498及旧managed树artifact/目录登记差异沿前轮记录保留；不阻塞产品。Zcode本片quota必需依赖不可投，已核公开四标签空，PM10已回执none；后续只按current与实际变化fresh核，不宣称后台状态。

共享 `/work/xui` 已实际合入工具merge，`create --help`验证可用；17单测和三TEST真实全链通过，TEST均自然完成/归档。两个PM尚无本次取版回执，不自行解除冻结。

接管后先取版和核原PM摘要/最终包；有交付则按证据做高层收口，由原PM完成自己Worker生命周期。provider可用且工具取得后让PM10在原任务继续。正常状态保持安静，receipt、turn完成、产品交付、管理验收分别判断；不得把idle/超时当失联或把工具修复当用户流程完成。
