# 本轮用户手动交接要求

用户原文：

> 本轮完成我需要跨linux用户手动交接, 你准备材料

关于目标 Linux 用户的首次答复：

> capi

随后更正原文：

> 说错了 root

最终有效目标是 root。本文件保留原始表达与更正关系；当前执行用户仍是 capi，当前 Docker 周期继续完成，本轮 Supervisor 自动继任改为用户手动启动。

本轮原 PM00-2032/Worker 链继续完成 #2032 的完整 Docker 能力、必要返修、PM 独立亲验、唯一产品 PR/current 文档、Worker 自然收口、材料与 Git 保全。PM delivered 并自然结束后，Supervisor 完成高层核验和收口，再向用户交手动接续材料；本轮不自动创建 Supervisor 继任、不 defer-handoff 或排队启动新任，不立即跨账号迁移或暂停当前产品工作。此选择仅覆盖本轮，不修改全局 [DELIVERY](../core/DELIVERY.md) 默认规则或后继完整持续推进授权。

原始记录：`/work/xui/.local/supervisor-manual-handoff-2032-20261013/user-request.md`；任务及最终事实取 [Controller Docker #2032](../pm/PM00/workers/controller-docker-deployment.md)。root 使用自有环境接续，不复制 capi 认证。
