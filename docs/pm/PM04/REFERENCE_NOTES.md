# PM04 Client 与 Binding Reference

本轮 #1835 定向源码阅读；Reference 不覆盖 PRODUCT/current。未复制外部代码。

| 固定源码 | 观察与采用 | XUI 拒绝及理由 |
|---|---|---|
| Remnawave backend `b22970cc88481a7e278b5767721672a18f8b2ada`，`src/modules/users/users.service.ts:367` → `src/modules/users/repositories/users.repository.ts:530` | 明确 ID 找真实身份，缺失失败，repository 使用事务 client 删除持久行；采用明确目标及真实数据库结果 | 删除后 `RemoveUserFromNodeEvent` 自动移除节点用户，不符合 XUI 保存/显式 Push 边界 |
| MHSanaei/3x-ui 实际 checkout `2730e4d071ae7d05225d44930463fccfa89b630e`，`internal/web/service/inbound.go:2052` | `updateClientTraffics` 在入站成员变化时对照 email 集合；确认其统计清理属于独立业务副作用 | 调用 `DelClientStat`/`DelClientIPs` 清除消失 email 统计，不符合 XUI 历史/周期/raw 保全；不照搬 email 作为稳定身份 |

上表版本通过本轮 Git HEAD 核实；manifest 的 checked_out/latest_seen 是历史观察，本轮未修改共享 Reference checkout 或 manifest。公开固定源的选段与 SHA256 留 PM assigned `.local/pm04-client-delete-1835/references/`。完整删除/事务/HTTP/Web合同只见 [本任务](workers/client-delete-workspace.md)。

旧 PR205 的有效 parameterized ID、单事务、缺失/cause 及失败回滚/持久重开成果由本任务适配当前 schema 承接；它旧主表-only、欠全部 Binding 清理，不能直接合入或当作交付。替代关闭与资源保全事实取 #1835/旧204205，其他旧栈不动。

## #1852 独立 Binding 解除

PM本轮核相同两个实际HEAD并实读下列源码，未变更共享Reference/manifest，未复制代码。完整行为与精确路径见 [解绑合同v1](workers/client-unassign-workspace.md)。

| 固定源码 | XUI采用 | XUI不采用及原因 |
|---|---|---|
| Remnawave backend `b22970cc88481a7e278b5767721672a18f8b2ada`，`src/modules/users/repositories/users.repository.ts:457`、`:985`、`:1068`；`prisma/schema.prisma:397` | 用户身份表与独立 `internalSquadMembers` 复合键成员表分开，remove仅写成员表；采用独立关系与参数化精确删除 | 其方法按用户删除全部squad关系；XUI仅删除指定(node,client)，不引入squad/批量关系模型或自动Node事件 |
| 3x-ui `2730e4d071ae7d05225d44930463fccfa89b630e`，实际 `internal/web/service/inbound.go:2052` 与 `internal/web/service/client_crud.go:818` | 入站关联与身份、共享统计有不同作用，确认删除范围必须明确；现实际源码路径不是旧 `web/service` | 成员消失会 DelClientStat/DelClientIPs，完整删除还有fanout/流量baseline调整；XUI解绑保持身份、其他关联及全部账本/IP等状态，不照搬清理、tombstone/重试或自动应用 |

选段和原文件hash在PM assigned `.local/pm04-client-unassign-1852/references/`。现2004复合键约束下，单语句参数化DELETE/RowsAffected即可给精确持久成功与缺失结果，采用SQLite自动提交，不添加跨表事务编排。旧225 exact head `23602ba0d761fc0baa22ee027ef1967258ccd909` 仅审复合键参数化、真实零行/失败/重开成果；不合旧类型/stack或大型防御矩阵，不重做F19。完整承接后才能关闭224/225，原225head/ref及213→215等所有旧保全资源保持，最终事实留1852/tracking830。
