# PM04 Client 与 Binding Reference

## #2218 单节点既有 Binding 局部编辑

本题先完整读取当前同库与正常消费者，再定向读取下列相关完整源码单元。最终集成PM3702已独立核适用源码与fixed/fresh差异，未重跑已证normal。普通carrier/HTTP/UI已自主冻结，来源用于理解后调用本项目既有实现；未复制外部GPL/AGPL代码，未改共享Reference checkout/manifest。完整输入输出、权限和正常证明取[本Task](workers/node-client-binding-patch.md)。

| 本题实际读取的固定/fresh来源 | 具体差异与本题决定 |
|---|---|
| 3x-ui fixed `2730e4d071ae7d05225d44930463fccfa89b630e`，`frontend/src/hooks/useClients.ts` hydrate315–355、update535–544、setEnable675–707；`pages/clients/ClientsPage.tsx` onToggle629–639及Switch1031–1044 | 启停先整体hydrate再update，含全局认证/流量默认；本题只改某Node既有关系，不采用这些全局字段或整份保存。 |
| fresh GitHub HEAD `83ea59fb693fee1815d867dff4d33028ddaf12a9`（2026-11-05），完整hydrate/updateMut/update/setEnable及ClientsPage onToggleEnable/Switch；另与原比较版本`c621ba9014a6aa21fd7c9ecf45655e44e24ebf13`对照 | 相对fixed仍多`resetWeekday/trafficReset/trafficResetDay`默认及可访问名称；相关调用仍hydrate后整份全局更新，不符合XUI单Node两字段presence保存。直接调用本项目既有Tx/decoder/common/REST和页面状态，不移植全局默认或自动应用。 |
| 原Zcode `7dd2bf57bcb75989540994ec60eb9a5e73620731` supplied F17 repository单元843–944 | 旧GetBinding只有五字段、使用自有DB且enabled解码宽松；本题六字段和caller Tx直接复用当前`selectBindingSQL/scanBinding/decodeBinding/sqlQueryer`，不搬旧decoder/schema。 |
| Remnawave backend fixed `b22970cc88481a7e278b5767721672a18f8b2ada`与2026-11-05 fresh HEAD `4e989707a20785ea7d445ddb1e09132d800f48d8`，Prisma InternalSquadMembers复合键及users repository四个成员增删方法 | 成员schema字节相同，相关成员方法仍把关系与身份分开；整组添加/删除/fanout不适用于exact `(node,client)`两字段局部编辑，不引入组模型或自动应用。 |
| 固定官方 Xray `v26.7.28` / `5ca6f4b7d4dc20a881d4330e498892697627ec0c`，`infra/conf/xray.go` OutboundDetourConfig/check/requiresTransportSecurity/validate/Build213–377、`infra/conf/vless.go` VLessOutboundConfig/Build237–386；2026-11-05 fresh HEAD `a52db8f6ed19384dbc91a6f7e2cf4c09fbe7c2ca` 的完整requiresTransportSecurity/validateOutboundTransportSecurity，与原比较`a4a3dff5`相关单元字节相同 | 固定完整相关单元与W首新client原错误分别有据，本任复核fixed/fresh输入和安全检查：无TLS/其他加密的公网RAW/None outbound会在启动时拒绝，不是Binding认证失败。fixed IP用private geodata matcher且nil地址返回false；fresh改标准private/loopback/linklocal判断且nil返回true，正常有效loopback仍适用。保固定官方Core，测试RAW用原授权SSH真实loopback转发到本题Core，HY2保持TLS；明确carrier及新client健康前提，不改Node/Compiler、安全或全局认证默认，不借旧VLESS私料/运行。 |

本项目采用`get.go`的DB/Tx queryer、原UpsertBindingTx真实六字段readback、`update_client.go`的WithTx/presence/Wrap、HTTP UpdateClient RawMessage/common及现REST/Clients请求失效。PM新SQLite真实接缝探针证明false保旧有序重复数组/CreatedAt、缺行不写、真实写后SQL错误全回滚；它只证明当前provider，不代替本Task要求的正常SPA/重启/完整Compile/显式Push/Core链。旧#218/#219及全部历史私料/ref保全，未据此自动收口旧栈。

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
