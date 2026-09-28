# 限制计划执行接续

本记录归 [#1599](https://github.com/wcyws/xui/issues/1599)，本轮[用户原文](2026-09-28_USER_BUNDLE_SOURCE_TAKEOVER.md)已逐字保全。动态安排只在 [STATUS](../core/STATUS.md)。前置来源产品与旧Role完整证据见[来源交付](2026-09-28_ENFORCEMENT_CONTINUATION.md)，不重复实现或恢复已结束会话。

## 实际接手

Supervisor `01a0e7f9-0334-70f3-82f5-f6968681f9a1`，首 turn `01a0e7f9-0398-7451-a3bf-ba3eefdf734c`。实际 App Server/turn_context 双核 Astra/high、danger-full-access/never，capi 自有 HOME/CODEX_HOME/config/auth，sudo root 可用，assigned `/work/xui`；fetch 后 HEAD=origin/main `561f18e4b8392adab2edac565a9f74a200892373`、tracked clean。完整唯一启动链与指定记录、适用canonical的实际11个blob写入 `.local/supervisor-bundle-handoff-20260928/successor-ready.json`，前任已读。

前任 `01a0e7cb-0db9-7340-8c3c-90196f30cc7c` 最新 turn `01a0e7cb-0e33-74a0-b156-df428d2084f3` 自然 completed/error=null，最后 final 明确交还共享写入权、无活动工作后，继任才 takeover 原 SUPERVISOR；inbox为空、原指令/PM IDs保留。精确归档前任并同一App Server archived列表读回。[#1596接手证据](https://github.com/wcyws/xui/issues/1596#issuecomment-5869825667)已发布、Issue CLOSED。更早额度失败会话现场处于归档，按用户保留可见要求仅unarchive并非归档列表读回，未启动turn、不记项目RED。

## 产品选择与边界

#1594/#1595来源产品、PM固定3PASS与final/merge tree一致、PM delivery277/Reviewer273 accepted及自然归档均fresh核过。来源是可调用的Retain/Read，不代表生产Apply/F05/Agent/ready。原始完整CoreConfig和实际binary/config绑定已具备；API endpoint仍由实际Agent配置交caller。

实际F01产完整Plan，F06/F07热改VLESS用户、F08过滤Hysteria并一次重启、F09/F10移除handler、F15/F16/F17持久caller报告均存在，F05没有实现。实读Xray `5ca6f4b7` 的 `app/proxyman/command/command.go` 65–112行区分handler与用户操作；3x-ui `2730e4d0` 的 `internal/web/service/xray.go` 1350–1393行在完整配置基础上选热应用或重启。采用同次完整来源和明确重建分支，不照搬其商业状态/拓扑或宽泛fallback。既有[#1592判断](https://github.com/wcyws/xui/issues/1592#issuecomment-5869318275)仍适用，不设普通Reviewer审批层。

下一任务为 [PM10 N06-F05 #1598](https://github.com/wcyws/xui/issues/1598)：PM先核Reference和真实consumer/provider，自主冻结最小执行片、具体签名/精确allowlist/日常差异与重建顺序，再派唯一Worker。F07不能恢复整个handler；F08重启后全部限制成功才有执行成功，不能按持久报告相同跳过、不能递归重启。若仍缺跨PM有效配置准备/重建provider，给精确owner与最小前置，不能造空provider或声称完整恢复；完整Apply/Push/Agent/资格同步仍后继。PM独占Worker、固定验收和产品合并，Supervisor只高层/全局及生命周期。

## PM启动

新PM10-1598独立thread `01a0e800-c66c-7533-a5cf-79b58e10eaf1`、非空turn `01a0e800-c74f-7003-aa94-d9a6b93b1a19` 已实际materialize；创建结果与App Server/turn_context核得Sol/max、danger-full-access/never、assigned node-traffic树、原生列表可见。启动前本树已从561f18e4快进取得Supervisor纯文档61905988，产品分支唯一。PM先读合同并冻结，实际读版回执和产品生命周期以后续真实结果为准，不以创建成功作业务完成。

## 资源与公开协作

复用用户显式移交、未归档的 `/home/capi/.codex/worktrees/node-traffic/xui`，派遣前clean detached561f18e4、无活动Role依赖，为新任务准备唯一产品分支；旧PM不复活。共享根用唯一文档分支，不为取得被旧归档managed树占用的main名称覆盖/删除旧树。c002/锁、PM17六refs/旧stack/bundle、role-probe、四zcode heads及.local保全；#1498资源差异不阻塞主线。

本片quota执行为主线必需依赖不可投Zcode，无新Reference manifest/UI corpus/PM16brief/PM15formatter触发；公开队列与远端孤儿分支在自然调度/收口fresh核，动态数量只留GitHub。
