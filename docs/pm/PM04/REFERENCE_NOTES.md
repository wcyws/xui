# PM04 删除能力 Reference

本轮 #1835 定向源码阅读；Reference 不覆盖 PRODUCT/current。未复制外部代码。

| 固定源码 | 观察与采用 | XUI 拒绝及理由 |
|---|---|---|
| Remnawave backend `b22970cc88481a7e278b5767721672a18f8b2ada`，`src/modules/users/users.service.ts:367` → `src/modules/users/repositories/users.repository.ts:530` | 明确 ID 找真实身份，缺失失败，repository 使用事务 client 删除持久行；采用明确目标及真实数据库结果 | 删除后 `RemoveUserFromNodeEvent` 自动移除节点用户，不符合 XUI 保存/显式 Push 边界 |
| MHSanaei/3x-ui 实际 checkout `2730e4d071ae7d05225d44930463fccfa89b630e`，`internal/web/service/inbound.go:2052` | `updateClientTraffics` 在入站成员变化时对照 email 集合；确认其统计清理属于独立业务副作用 | 调用 `DelClientStat`/`DelClientIPs` 清除消失 email 统计，不符合 XUI 历史/周期/raw 保全；不照搬 email 作为稳定身份 |

上表版本通过本轮 Git HEAD 核实；manifest 的 checked_out/latest_seen 是历史观察，本轮未修改共享 Reference checkout 或 manifest。公开固定源的选段与 SHA256 留 PM assigned `.local/pm04-client-delete-1835/references/`。完整删除/事务/HTTP/Web合同只见 [本任务](workers/client-delete-workspace.md)。

旧 PR205 的有效 parameterized ID、单事务、缺失/cause 及失败回滚/持久重开成果由本任务适配当前 schema 承接；它旧主表-only、欠全部 Binding 清理，不能直接合入或当作交付。替代关闭与资源保全事实取 #1835/旧204205，其他旧栈不动。
