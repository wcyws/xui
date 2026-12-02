# 所选节点的首次快速部署

[管理目标 #2343](https://github.com/wcyws/xui/issues/2343) · [Worker #2346](https://github.com/wcyws/xui/issues/2346)。PM07-2343 集成与独验，W07-2346 为唯一执行者。采用 gpt-6.2-astra/medium，因表单、两次读取和真实上传须跨层判断。首段先查 xnode-1 已安装内核/版本、管理身份与原试用，选可真正运行的内核。其余在售内核及全部旧高级编辑、导入导出由 #2343 继续交付。

## 用户操作与材料

从节点列表进入 /nodes/:nodeId/xray，明确目标别名、内核及版本。首次空草稿有可编辑的有效设置，通过正常界面取得缺少的必要输入，管理身份、密钥、绑定和节点事实按真实来源取得。把已有能力放回基本、协议、传输、安全和高级等相关入口。中心保存后能重开。核对所选节点的实际将发 Core JSON，确认时针对该次输入；数据变更影响下发时须重新核对。保留普通 Push 等既有调用合同。取消或只保存不能应用。原 Task 读取同次目标、阶段、实际运行修订及结果，明确失败与未知。

生产路由的 BuildController → C02-F20 → C10-F06 CompileFrozen 与 C02-F22 → PrepareDeployment 两次读源。前者以草稿、绑定和 Client 为输入，真实 Push 还经 PrepareFrozenDeployment → CreateRevision → GetNodeQuota → BuildMatchedPolicyBundle → BuildDeploymentBundle → Dispatcher → SFTP/CLI/Apply/Finalize。core-config 使用当次 Compiled.JSON，资格和额度另入 traffic-policy。须进一步核实际运行入口装配及所有覆盖消费者，避免普通草稿响应与真正 Push 有别。PM 在 da9be1c7 亲跑 TestBuildControllerComposesDraftCompileThroughProductionRouter 通过，证明普通草稿路由。它未覆盖实际上传。

从已发 0.2.0-alpha.2 的用户数据与正常入口实现。写入限 web/src/pages/{XrayPage,DeploymentsPage}.tsx、web/src/features/xray 及部署特性、必要的 web/src/api 自有成员，直接 internal/controller/{drafts,deployment,httpapi,app}、internal/xraymodel/compiler 与对应聚焦测试。共享 API 只改本功能成员；全站公共样式/节点列表交 PM16，节点行深链已有约定。不动 SSH 接入策略。测试材料和受限证据在各自 .local，新增可复跑说明/脱敏证据索引写回本文件。删除业务代码、兼容流程先依用户规则沿 PM 上报。单产品分支由 PM 集成，没有第二 PR。

Worker 交可运行入口及其输入、独立测试身份的创建前提、浏览器桌面及手机宽度实图，核保存和取消无下发、变更触发重核，以及预览与同次实际上传的 core-config 对照。原 Task ID、节点和实际运行修订对照、试用/服务/配置归还核对写明。PM 用不同输入从正常界面亲跑一条关键路径，在提交上核模板移植、旧功能可达、接口和证据。原始 JSON/库/密钥在受限目录；公共记录用去敏信息。xnode-1 分时单写，先由 PM 核保管再安排 Worker，开发及本地对照可立即开始。不得占用另两台 VM、旧 NAS 试用或其他项目。首段交付时 PM 对照剩余完整目标，履行有限续任或同任务交接。

## 取得与直接复用

PM 已取得 da9be1c7 对应任务正文、#7 和用户原文；2026-12-02 实际集成 #2344 到 85d81f4ce45b9065511e0fa9e0f01a295c1e29c3。适用合同是 PRODUCT 的产品定义、Controller 运行、中心保存与节点应用、Node 修改、Core 扩展，ARCHITECTURE 的单一生成路径及 FUNCTION_CONTRACTS 的 C10-F06/C02-F20/F22。参考来自 MHSanaei/3x-ui@267379456ae3bcedbd148d4b158cb72b792ddfc2，原始入站实图和源码在主管提供的 dec02-ref。PM 实看 inbound.png 的分区表单、页签和动作，以及 InboundFormModal.tsx 的 tabForValidationPath、受控活动页与高级区和 InboundFormModal.css 的分组布局。Worker 移植适用行为和样式，保留 GPL-3.0 许可、署名和实际文件对应，业务字段沿 XUI 合同。PM16 管理外层布局。Worker 在本节补实际取得版本、代码落点、适配差异与运行收据。
