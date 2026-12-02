# 从公共用户清单导出指定节点上的订阅

[C29-F08 / C29-F15 · #2354](https://github.com/wcyws/xui/issues/2354) 归 [PM16 公共管理界面 #2342](https://github.com/wcyws/xui/issues/2342)。整站交付从单 YAML 在 NAS 启动，管理员在浏览器完成日常操作。本片从一级「用户」找指定真实身份，选择该身份在指定机器上的绑定、保存及重读、取得该绑定的订阅。桌面及 390px 手机都能认清当前对象、来源、实际文件与中心保存结果。余页和单 YAML 由原主管统筹。

## 行为和复用

直接复用 [1Panel 主模板已移植的对象查找与确认](admin-node-onboarding.md)、本库 ad5aa9ed 的 ClientsPage 和 BindingEditor。清单可按 ID、显示名或邮箱定位；节点用真实名称/地址及标识识别。选中后以当前身份与机器组织操作，保存只在明确请求时执行。常用绑定和导出可直达，身份管理、额度和进阶诊断按需可达。保留原入口、兼容数据、既有权限和错误。切换后只呈现新对象的绑定和下载。实际复用来源和适配由实现者记入本页。

持久 GlobalClient 六字段、节点目录、DraftView.node_clients 的匹配键、完整及局部保存遵守[用户与节点绑定合同](../../PM04/workers/client-binding-workspace.md)及[现有绑定局部保存](../../PM04/workers/node-client-binding-patch.md)。Client B 为全局独立额度，节点 A 归节点；编辑、中心保存、显式下发各有实际效果。沿 [PRODUCT](../../../core/PRODUCT.md) 的身份、中心保存及两层流量章节和 [ARCHITECTURE](../../../core/ARCHITECTURE.md) 总体框架与依赖方向。先读既有 Web 及获得的服务合同。

原 SubscriptionExportDialog 只用已持久绑定的入站、所选来源与真实返回的 artifact；沿用[静态导出](../../PM15/workers/static-links.md)的默认 applied、显式 saved_draft、原权限/可用性、限制、显式地址或已绑域名、一次预览及同份内容下载。保留集合、已有格式和旧 /export 指路。界面层无需另造用户、列表源、订阅服务、缓存或推送。必要域外改动先带路径/调用依据交直属 PM。业务删除按用户现行要求。

## 分工与验证

PM16-2342 单写本岗 README、唯一产品分支 codex/pm16-user-subscription-2354 及 PR。W16-2354 仅在 /work/xui/.worktrees/w16-user-subscription-2354 detached 冻结本合同提交工作。允许 web/src/pages/ClientsPage.tsx、公共导出指路所在 PlaceholderPage.tsx、web/src/features/clients 与 features/export 的直接成员、公共用户/关联导出的路由成员与 styles.css 对应规则、web/src/api 中对应既有方法及直接测试、本任务文件。可在 Worker 自有项目临时根开发并交付必要的可运行浏览器证明，材料可引用，包含支持 PM 自定两组输入的新库准备及正常浏览器步骤。禁止使用受限旧资料、其他岗位 DB/key 或现场；独立新库。恢复、SSH、发行不在本片。

Worker 在真实 Controller 首次跑通选择和导出后向 PM 报关键发现；交固定提交、命令、依赖、两组不同身份/节点数据的实际运行与桌面、390px 画面。PM 在固定候选使用自己的数据亲跑公共导航、定位、选择、保存并重开、下载实际文件，检查标识、节点入站、来源/额度和解码的身份、地址等字段与独立预期；以实际文件保全及必要脱敏画面为据。新库可采用正常保存草稿来源，无应用时保持原 applied 结果。原用户数据、路由和已交节点页保留。无批准欠债。Worker 到界交付直属 PM；目标错配、跨域写入或材料/判断承压，先报告 PM 复核。

[统一通信](../../../core/CODEX_ROLE_WORKFLOW.md#回执与报告) 使用 /work/xui/tools/role-mailbox/role-mailbox 及项目自有 DB。首次核验后报 status。选 gpt-6.2-sol/max 默认 Worker 配置，工作为已冻结 UI 实现与真实消费。运行入口为 /work/xui/.local/pm16-admin-2342/subscription/worker-result.json，仅含创建元数据，现场材料按各自目录保管。
