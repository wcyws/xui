# PM15 Reference实读

## 六非Relay跨节点出站复制 #1965

本人PM独立核两checkout clean、实际commit与manifest相符；逐文件SHA256及范围在本人树`.local/cross-node-outbound-copy/reference-read.json`。不沿用Reviewer阅读回执，不修改shared Reference，不复制Reference实现代码。

| Reference / commit | 实际读取 | 采用与拒绝 |
|---|---|---|
| 3x-ui `2730e4d071ae7d05225d44930463fccfa89b630e` | `frontend/src/pages/xray/outbounds/OutboundsTab.tsx:175–270`；`outbounds-tab-helpers.ts`、`frontend/src/lib/xray/inbound-clone.ts`全文 | 采用从目标配置取得候选dialer tag、显式独立append/原编辑入口及另行保存；拒绝普通JS JSON clone精度损失、清身份/默认disabled/随机port、rename传播、删除清理、首出站重排、订阅/多目标/直接Push。它没有证明XUI同款跨节点已保存出站能力。 |
| Xray-core `5ca6f4b7d4dc20a881d4330e498892697627ec0c` | `infra/conf/xray.go:210–239,285–350,672–696`；`transport/internet/dialer.go:260–286`；`app/proxyman/outbound/outbound.go:80–118`；`app/dispatcher/default.go:436–490` | 核sendThrough/stream层次、dialer按tag取handler、首handler成为默认和无显式route时使用默认。采用graph ID与dialer tag分别显式映射，如实说明Normalize排序可能改变隐式默认出口；不扩Core/网络/默认策略实现。 |

源码仅从`/work/xui/reference_projects/{MHSanaei__3x-ui,Xray-core}`只读。官方同固定版本[dialer lookup](https://raw.githubusercontent.com/XTLS/Xray-core/5ca6f4b7d4dc20a881d4330e498892697627ec0c/transport/internet/dialer.go)、[默认handler](https://raw.githubusercontent.com/XTLS/Xray-core/5ca6f4b7d4dc20a881d4330e498892697627ec0c/app/proxyman/outbound/outbound.go)亦本人读取；不运行Core或网络。

历史节点默认Freedom意图来源为原报告第4节追到规划提交`8d25ad1b`与纯值合同`0921f53a`，生产缺Draft为空、Normalize/compiler没有自动补Freedom。此次六类单值构造不具target集合状态，不能据历史句创设默认tag/注入排序算法；保留未实现缺口及PM05/节点集合caller owner。完整实施合同只在[唯一任务](workers/cross-node-outbound-copy.md)。

## 已交两P0跨节点入站Copy #1962

本次PM独立核四checkout clean及commit，读取以下固定文件；核验原始值在本树`.local/cross-node-inbound-copy/reference-checkouts.json`。不沿用Reviewer已读回执，不修改shared Reference。

| Reference / commit | 实际读取 | 采用与拒绝 |
|---|---|---|
| 3x-ui `2730e4d071ae7d05225d44930463fccfa89b630e` | `frontend/src/lib/xray/inbound-clone.ts`、`frontend/src/pages/inbounds/CloneInboundModal.tsx`全文，`InboundsPage.tsx:565–610` | 采用显式源/目标确认与独立配置；拒绝清clients/listen、流量清零、默认disabled、随机port、多目标/online限制及直接应用，其UUID不跨Node前提与XUI相反。 |
| remnawave/panel `79a7542f5929734a67b8bfb5c381261aff0d9584` | `_panel-docs/help-articles/zh/PAGE_CONFIG_PROFILES.md`、`PAGE_INTERNAL_SQUADS.md`全文 | 采用配置/关联/身份分离及明确Node引用；这是文档证据，不称实现；不采默认协议/flow/商业squad。 |
| remnawave/backend `b22970cc88481a7e278b5767721672a18f8b2ada` | `prisma/schema.prisma:46–112,164–232,381–475`；`src/modules/nodes/nodes.service.ts:1–117,460–534`；`src/modules/config-profiles/config-profile.service.ts:136–304`；`src/modules/users/queries/get-prepared-config-with-users/get-prepared-config-with-users.handler.ts`全文 | 采用Users/UserTraffic/Config/Node关联分开、生成时重组当前用户、明确关联核对与事务更新；不采用清clients/fix names/证书healing、全删重建关联或自动重启Node。 |
| Xray-core `5ca6f4b7d4dc20a881d4330e498892697627ec0c` | `infra/conf/transport_security.go:248–297` | TLS读取目标文件/字符串，复制path不证明文件就绪；不扩搬文件/SSH/自动签发。 |

源码位于`/work/xui/reference_projects/{MHSanaei__3x-ui,remnawave__panel,remnawave__backend,Xray-core}`，与manifest固定来源一致。3个checkout以单命令safe.directory只读核Git，无global配置修改。仅采用结构/行为判断，不复制Reference代码。实施合同与Worker独立实读回执见[任务](workers/cross-node-inbound-copy.md)。
