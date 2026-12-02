# 所选节点首次配置 sing-box

[执行任务 #2351](https://github.com/wcyws/xui/issues/2351) · [PM #2343](https://github.com/wcyws/xui/issues/2343)。W07-2351 直属 PM07-2343，工作树由 PM 分配。沿原 PM 产品分支集成。

## 用户操作与实现边界

从节点行进入原 /nodes/:nodeId/xray，在空草稿能选 sing-box、读取这个节点已核验的安装版本，使用可编辑的普通入站和 Direct，填真实必需参数，保存并重开。按 sing-box 实际协议显示基本、相关设置及高级入口，原有草稿、TLS/传输、手动和 YAML 导入导出保持可操作。身份与绑定取原生产接口。组件只用于所选节点内部。沿已有 ReviewPush、ConfirmPush、PrepareFrozenDeployment、Task 与节点回访使用同次真实配置；保留未具资格及配置变化的真实结果，无影子 JSON。不改用户接入或 SSH 策略。采用 #2346 已移植的 GPL 模板与许可，优先复用当前 SingBoxInboundForm/CoreSettingsForm 及其字段构造，核现有 provider/consumer 后再决定是否需适配。中心跨节点选择、清单与返回按 PM16 真正入口及原 Task.node_id 联通。1Panel、妙妙屋 X、X-Panel 的中心行为见直属主管参考资料，3x-ui 只用于节点内部。

Worker 写路径限 web/src/pages/{XrayPage,DeploymentsPage}.tsx、web/src/features/xray 和直接部署特性、必要 web/src/api 自有成员及聚焦测试、确需的 controller/drafts、deployment、直接 httpapi/app、compiler，以及本文件。全局导航/节点清单归 PM16。保留已有业务，删除须先沿直属链确认。使用独立本地库及测试身份；xnode-1 由 PM 单写，其他 VM 也不交 Worker。正式 commit、可复跑的正常浏览器材料与实际证据交 PM。无另开产品分支或 PR。

## 最小证明与区间

Worker 本任到可运行的空草稿 → 编辑 → 保存重开 → 同源核对/应用入口及高级回访，实查模板复用和窄屏；提交后交回 PM。接口、运行资格或实际输入与预期不符时复核。PM 用独立输入从节点行亲测已获配 xnode-1 的实际 sing-box 版本和 Agent 持久计量，保存/核对/明确应用，比对原 Task、目标、运行修订和实际上传的完整 Core JSON，回访原节点并恢复现场。两者共用实际注册的生产链。先前 Xray 和旧 Worker 验收保留。
