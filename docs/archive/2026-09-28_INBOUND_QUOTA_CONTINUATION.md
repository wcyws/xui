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
