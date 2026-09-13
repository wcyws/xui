# 单运行状态与 Apply 后继边界 Review

协调 [Issue #1179](https://github.com/wcyws/xui/issues/1179)。Supervisor `01a098b7-7cf0-7c71-a06c-d12f867b6f29`；Reviewer `01a098b9-4f11-7441-b539-a7242f1ccbc4` 启动时已核验 active；assigned `/home/capi/.codex/worktrees/8891/xui` 干净 detached，真实 turn_context 为 Astra medium、完全访问、approval never。基线为 fresh origin/main，初次观察 `913e15cc`。

目的：Bundle v2、N07-F03、N08-F05 已交付之后，定向判断运行状态跨 PM 迁移与下一依赖闭合任务。只读 Reviewer 不实现、不创建 Worker、不改文件或分支，不做普通产品终验。

检查 current PRODUCT、PM08/PM09/PM10 和必要的 PM01 ownership、active catalog/edges/完整合同，以及现存 state/slots、slots migration、slots service、xray/deploy、metrics/IPC 的直接 provider/consumer。Function 范围 N03-F07/F08、N07-F01/F04、N04-F02、N08-F06/F07、N10-F03 及直接依赖；不默认通读全库或历史。

输出最小任务/Function IDs、provider/consumer、owner/允许路径、最小验证和真实阻塞；若涉及旧状态库、SlotRepo/GetSlots/slot.list、PM09 读链或恢复业务删除，具体列出作用、原因、影响和建议，由 Supervisor 提交用户裁决。既有首片 Bundle 删除已获批且已交付，不重复询问。

Reviewer 负责整理短分析并指出需修改的 catalog/API/PM README/route/index/archive 精确路径及 owner；由 Supervisor 保存本次 Review 证据，下级 Role 自行负责领域落盘。不以 no-op、空接口、policy 存储或 unknown 回执冒充运行成功；不为绕过删除批准增加兼容层。Zcode 未启用。

Reviewer 已返回[最终短证据包](REVIEW_2026-09-13_RUNNING_STATE.md)。结论：下一最小组为 N03-F07/F08、N07-F01、N02-F10，附 N10-F03 直接适配及 schema 前向迁移；业务删除与旧库处置已获用户明确批准，见同日用户原文。真实启动和 PM10 限制执行仍属后继，不派完整 Apply。
