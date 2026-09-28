# 入站禁用消费者恢复

本记录归 [#1582](https://github.com/wcyws/xui/issues/1582)，动态安排只见 [STATUS](../core/STATUS.md)。

## 用户输入与接管

用户本轮提交的附件全文与[前任交接](2026-09-28_INBOUND_QUOTA_CONTINUATION.md)经 `cmp` 字节一致，原文已在该文件保留。本任依其“交给下一Supervisor的提示词”继续 #1403；上一任仅工具修复/手动交接的限制不延续为本轮停派。

前任 `01a0e69c-4a25-7113-a5c5-f6cf4e537b65` 最新turn `01a0e69c-7fb5-72b1-94f2-ed1fc2e62dfe` 自然completed/error=null，final明确“本任务结束，交还共享写入权”；保留其会话可见。实际取得交接merge `b3da18e86aae293d4836f45b340d15ae4e48ac1b`，工具merge `e0b017ee17a2711de362c2df3ee71663a18d888c`。本任thread `01a0e726-b830-7b93-bae4-96473a1ce353`、turn `01a0e726-ba60-76c1-a745-282b5900d841`，实核Astra/high、完全访问/never、capi自有HOME/CODEX_HOME/auth、assigned `/work/xui`。共享根tracked clean，仅保留`.local/`；main仍被旧原生归档树登记占用，本任以origin/main的干净detached起点建唯一文档分支，不触碰旧归档树。

完成current启动后于08:36 UTC takeover原SUPERVISOR消息箱，历史保持。旧goal字段仍是历史，不据此重做C09-F07。实际取得未处理delivery253，原PM08已delivered、最新turn自然completed/error=null；原PM10为blocked、无Worker，其旧provider缺失摘要不代表当前Git事实。两PM保持原thread/Issue/分支，由原PM独占Worker及产品验收。

## Provider高层核对

PM08 #1575 CLOSED，唯一[PR #1580](https://github.com/wcyws/xui/pull/1580) MERGED `505ec4e0dce83580aafa000f36b519e192ebc6a3`。固定产品 `caad31ee` 至final `3cb66c39`只有PM文档变化，final与merge整树均 `76838b28666accd67e49bddc611d943dd4fb6b10`。实际已提交 `UserProvider.RemoveInbound(ctx, actualTag)` 使用显式endpoint/context、一次官方RemoveInbound RPC并保cause，无状态写入/重启。

PM固定head独立真实Core目标移除/控制与API保留、Add/RemoveUser回归三项PASS/0FAIL-SKIP及proto重生成cmp通过，见[PM验收](https://github.com/wcyws/xui/pull/1580#issuecomment-5865460637)。[最终包](https://github.com/wcyws/xui/issues/1575#issuecomment-5865465083)与[PM10交接](https://github.com/wcyws/xui/issues/1572#issuecomment-5865473963)明确只交provider。Supervisor核文档、已提交接口、GitHub与生命周期，不复跑产品终验、不读取Worker会话或未提交产品。PM已报告R2 delivery249 accepted/自然终态/归档及Worker树回收；首个未物化对象保留为已记录偏移，不创建替代。

## 取版与继续边界

已向原PM10发送 `sup-inbound-20260928-pm10-sync`，要求实际集成provider、工具及交接版本并回执；直接核取得前仍冻结新Worker。已向原PM08发送 `sup-inbound-20260928-pm08-close`，仅补前任明确要求的工具取版和自然收口，不重做产品。两者实际取版和后续结果以本记录增量及消息箱证据为准，不以发送成功冒充落实。

N06-F09沿#1572/#1578交付同次Plan/真实完整配置的稳定ID→唯一业务tag映射，调用已交provider一次。F05/F10、Core重建后完整限制重施加、Apply/Agent/资格同步仍后继，不混入本片。普通技术Reference后自主，无新增Function/点数或测试矩阵。

## 保全与公开状态

08:38 UTC fresh核41远端heads/36openPR，无PR的仅四个明确保全zcode heads，无未解释孤儿；四Zcode公开标签Issue/PR为空。provider/消费者均为quota主链必需依赖不可投；PM08最终包已说明相关Reserve无触发，PM10本轮回执待核，不声称后台运行。

c002 tracked clean且登记/锁保持，PM17六refs与前记录逐项一致，`/tmp/xui-pm17-f21-preservation/old-stack.bundle`仍1618085字节，两role-probe目录存在。共享.local、旧PM17栈/PR、四zcode heads保留；精确引用见[前轮保全](2026-09-27_HYSTERIA_FUNCTION_FIRST_HANDOFF.md#独立待项与保全)。本chat `list_artifacts`为空，不能凭路径跨chat回收旧managed artifact；#1498与旧归档树的目录/登记差异独立保留，不shell强删、不阻塞产品。
