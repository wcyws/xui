# PM15 #1962 Reference实读

本次PM独立核四checkout clean及commit，读取以下固定文件；核验原始值在本树`.local/cross-node-inbound-copy/reference-checkouts.json`。不沿用Reviewer已读回执，不修改shared Reference。

| Reference / commit | 实际读取 | 采用与拒绝 |
|---|---|---|
| 3x-ui `2730e4d071ae7d05225d44930463fccfa89b630e` | `frontend/src/lib/xray/inbound-clone.ts`、`frontend/src/pages/inbounds/CloneInboundModal.tsx`全文，`InboundsPage.tsx:565–610` | 采用显式源/目标确认与独立配置；拒绝清clients/listen、流量清零、默认disabled、随机port、多目标/online限制及直接应用，其UUID不跨Node前提与XUI相反。 |
| remnawave/panel `79a7542f5929734a67b8bfb5c381261aff0d9584` | `_panel-docs/help-articles/zh/PAGE_CONFIG_PROFILES.md`、`PAGE_INTERNAL_SQUADS.md`全文 | 采用配置/关联/身份分离及明确Node引用；这是文档证据，不称实现；不采默认协议/flow/商业squad。 |
| remnawave/backend `b22970cc88481a7e278b5767721672a18f8b2ada` | `prisma/schema.prisma:46–112,164–232,381–475`；`src/modules/nodes/nodes.service.ts:1–117,460–534`；`src/modules/config-profiles/config-profile.service.ts:136–304`；`src/modules/users/queries/get-prepared-config-with-users/get-prepared-config-with-users.handler.ts`全文 | 采用Users/UserTraffic/Config/Node关联分开、生成时重组当前用户、明确关联核对与事务更新；不采用清clients/fix names/证书healing、全删重建关联或自动重启Node。 |
| Xray-core `5ca6f4b7d4dc20a881d4330e498892697627ec0c` | `infra/conf/transport_security.go:248–297` | TLS读取目标文件/字符串，复制path不证明文件就绪；不扩搬文件/SSH/自动签发。 |

源码位于`/work/xui/reference_projects/{MHSanaei__3x-ui,remnawave__panel,remnawave__backend,Xray-core}`，与manifest固定来源一致。3个checkout以单命令safe.directory只读核Git，无global配置修改。仅采用结构/行为判断，不复制Reference代码。实施合同与Worker独立实读回执见[任务](workers/cross-node-inbound-copy.md)。
