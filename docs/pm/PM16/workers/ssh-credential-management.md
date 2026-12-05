# 从节点清单管理 SSH 凭据及共用中文模板

[Worker #2385](https://github.com/wcyws/xui/issues/2385) 直属 PM16-2374，目标 [#2374](https://github.com/wcyws/xui/issues/2374)。基线 746b1011，集成分支 codex/pm16-node-admission-2374，W16-2385 只用 PM 分配的 detached 树。正式通信使用 role-mailbox。启动按 docs/README；本文件是 Worker route。产品合同取 PRODUCT 的产品定义、中心交互和节点接入，ARCHITECTURE 的 /nodes 管理链、凭据保存、删除及信任，C29-F02、C02-F74/F75、C04-F03 与实际仓储。#2379 首段独验证据见同目录 node-admission-recovery；保留已验分类和历史边界。

用户图 02/05 反映标题压框、已选钥匙与空创建表单和删除确认同屏。标题已改善。管理员从「节点 → 管理 SSH 凭据」见真实空态和新建入口；有对象时读名称、中文类型和安全元数据，能识别当前对象、同名时能区分。常用动作优先，低频动作归行更多。选定对象后只打开该项的新建、编辑或确认。可以改的推导值填入控件，目标专属值给灰例；替换秘密保持原编辑合同、不会预填旧秘密。取消无写入。读回真实保存及选择器更新，未决/错误时保目标、输入、互斥和已知/未知区别。所有公开界面/错误/日志只用安全信息。

基线 PM 已在同一正常管理入口取得被引用 DELETE 500、无引用 200，根因须跟踪 SQLite → repo Delete → service → HTTP → UI。保留 FK 原子保护，按真实引用说明哪些节点（人读名/地址）正在使用和具体可办理的更换方式；引用可变化，不能静默改节点、清凭据或历史。按既有节点编辑改用另一凭据后，原凭据确无引用再显式确认单删。已移除失败登记及旧资料按 #2379 保全语义。名称可重复，动作实际目标为精确 ID。

1Panel 283ce138757092ef1a7688589010d1a45e8dba84 的 node-drawer、drawer-pro、TableOperationActions、host/ssh/ssh/certification/index.vue 和 operate/index.vue 是实际参考（PM 取版副本和官方页面图在 /work/xui/.local/pm16-2374/ref）。移植清单工具栏、当前对象、行主次操作、选择及单任务弹窗到 React 嵌入页面，标注原许可。沿 AppShell、TableOperationActions、现有对话组件与 styles.css 处理共用样式，交给 #2375 可直接使用的接口/例子。核 AppShell.groups 全部一级页在 1440/390 的真实表现与导航，实见公共问题在公共层修正。按各页真实资格与来源判断；无匹配版本时说明安装所需组件、可核来源/下一步，官方版本列表与项目可用安装组合各按实际用途，保留历史兼容入口。业务表单与克隆内部归 PM15。核查差距附页、尺寸、动作、owner。

允许产品路径：web/src/features/nodes 的凭据、接入、节点编辑、清单及工作区直接组件（排除 NodeClone 及其测试），web/src/pages/NodesPage.tsx、web/src/{App,AppShell}.tsx、web/src/styles.css、web/src/components 内本目标必要共用 UI、web/src/api 对应原成员与测试。服务端限 internal/controller/{store/credentials,credentials,httpapi/credentials} 及确需的原 #2374 直接 DTO/调用点；准确新增路径或超出授权的测试先交 PM。原有业务删除须按用户规则。开发材料放 /work/xui/.local/pm16-2374/credentials-next/worker，只提交本结果；领域文档、集成、终验由 PM 办理。现场仅自造 SQLite、密钥、虚拟测试身份与 loopback，禁止接触已还 .7、.6、配对、旧库/原件、试用或 NAS。不得读 PM 私有密钥或复用受保全 DB。无获准债。

本任到可运行交付。给源提交、可复跑命令、输入/必要前提、真实回执、两宽截图与版本边界。请由网页新建、选择、编辑、重开、受引用删除、改绑及无引用删除，核安全响应及数据保全；给全页清单和必要操作脚本。首个真实 UI→HTTP→SQLite 关键环节给 PM checkpoint。若范围或证据缺失、路径冲突、用户行为冲突或上下文承压，在原任务报告；不另派助手、不另开分支。PM 用独立自造库和虚拟身份亲跑、核 diff 及正常成品再集成。

## 一级系统维护的目标选择

主管 6877 裁决增加 web/src/pages/SystemPage.tsx、web/tests/SystemPage.component.test.mjs，由 PM16 单写。PM 独验仅登记节点的真实 workspace=false，而从一级「系统维护」选择同机仍显示十二项运维。单机运维与原深链用同一管理资格，未接入显示人读名称/地址、前往修正入口；已获权暂离线保留。中心备份恢复、自存命令不依赖该资格，保留正常办理。PM15 的 CommandPresetsPanel 专用表单维持原归属。两宽核首次失败与已获权节点，不需要发起重启或 DD。无匹配版本提供准确可执行的发布/刷新入口，项目支持和当次安装资产核验各按来源。PM 自造基线 11 页的 22 次路由读回、500/200 与未获权机器的运维界面均已保存。

## 凭据操作的既有组件测试

沿 #2374 的 6814/6830 授权，web/tests/NodesPage.component.test.mjs 与 web/tests/CredentialDelete.component.test.mjs 可调整受本次影响的操作定位、具名弹窗和真实输入，覆盖新建、编辑和确认分别办理。保留精确目标、pending 互斥、取消后迟返、请求次数及未知结果不重发的原断言。主管对 6886 的裁决将 web/tests/CredentialEdit.component.test.mjs 纳入本任务单写范围。按独立编辑弹窗和当前目标适配并运行该测试，验证取消不写且清空敏感输入、PATCH 仅包含手改的准确字段、旧目标迟返不污染当前对象、结果未知时不自动重发。

## 与 #2388 组合验证

已读 #2375 的实际交付 e0640e2b，PM 原分支集成提交 abacf93c。系统页同时保留有资格节点的运维、首次失败的修正入口和无须选节点的中心自存命令。后者的专用表单沿用 #2388，组合成品两宽复验。PM 在 abacf93c 运行 web/tests/PolicyEntryPage.component.test.mjs，113 行在旧的「设置节点额度 · one」按钮处停止；原失败留 PM 受限证据。主管允许 Worker 仅在这份直接测试适配当前具名节点、真实资格、行操作及已变化的直接入口，保留原 A/B 的目标、输入、请求与结果断言。B 的两宽生产证据另见 PM15 的 ordinary-forms-2387 合同。发行由主管协调，本轮用独立中心。
