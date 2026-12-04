# 从所选源克隆、编辑并应用到新目标

[Worker #2378](https://github.com/wcyws/xui/issues/2378) · [PM 目标 #2375](https://github.com/wcyws/xui/issues/2375) · [用户反馈和两次补充](../../../archive/2026-12-04_USER_ALPHA3_FEEDBACK.md)

## 办理流程与验收

1. 管理员从节点页明确选择已保存配置的源。清单以名称及地址识别。源决定新名称建议、可编辑的 SSH 端口、安全列表内适合新机器的凭据及适用的内核设置。新主机地址空白并有灰色示例。独有的管理密钥不推定适用新机。切源以新源为准；读不到、没有或不支持时如实提示，给出现有可行操作。只查询源不改变它；特别注意普通 GET draft 会初始化缺行。核实际已保存源及内核差异（sing-box 原生草稿与 Xray Document 不同）。
2. 采用 1Panel 资源标题、正文和底部主/次操作，桌面及 390px 能在同一办理流程作选择、修改和确认。已有 XUI dialog 和组件按需适配，次要设定按需展开。用真值体现加载、空态及结果，按钮说明实际动作。来源为 [1Panel 固定源码和组件导航](../../../core/REFERENCES.md)，需实际阅读 node-drawer、drawer-pro、TableOperationActions、SSH certification 和 operate；保留实际移植源码的署名/许可。公开素材和截图只用自造数据。
3. 显式创建目标，沿原事务复制真实保存草稿和适用额度，返回新 NodeID、来源版本、目标 Draft 和额度；复制后尚未应用。在同一个新目标的正常工作区完成合法管理接入、编辑、保存和重开，核适用路径。目标的认证、证书私钥、身份关联、用量、管理配对及已应用修订遵循原产品边界，不向新机复制源权限。已授权暂离线、首次未认证、已发现组件分别按事实处理。禁止伪造状态、手工改库授予资格或用另一个新登记冒充目标。
4. 原部署 review 显示目标、内核、版本、本次完整 Core 配置。只有显式确认才能下发，输入变化需重核；原任务成功/失败/未知及目标实际运行修订从生产读回。源及其他目标不变。所支持和实际测通范围分别记录，不能照搬其他版本验证。

## 调用链、路径和责任

首读 docs/README.md 的 Worker 路线，读 current PRODUCT 的 Controller、P0、身份、中心保存与节点应用、Core 扩展、Node 修改/硬边界；ARCHITECTURE 总体和 Controller runtime、配置单一生成；适用 catalog C08-F05、C29-F02、原关联入口 C29-F08。源的已保存草稿→NodeCloner.CloneNode 单事务→新目标原 Xray 工作区→同目标 DeploymentsPage/ReviewConfig→Task→运行确认。既有复制格式、A 及协议范围见 [原克隆](node-clone.md) 和 [VLESS 增量](vless-node-reuse.md)。检查当前实际 provider/consumer，必要跨成员定位给 PM。

产品写入只限 #2378 正文允许路径；本合同由 Worker 随成果更新，PM 维护 README、集成及产品 PR。共享 NodesPage、AppShell、全局样式统一由 PM16 写，当前列表已有 NodeClone 挂载与来源选择，必要入口提供精确签名交 PM 协调。其他普通表单由 PM 后段安排。原库、原试用、受限原图、现场凭据/信任均保全。

W15-2378 直属 PM15-2375。assigned /work/xui/.worktrees/w15-clone-apply-2378，detached 于本合同首次发布提交，仅返回连续提交。产品分支 codex/pm15-clone-forms-2375。创建者保存请求与结果；精确取得版本回执在消息箱。Astra 6.2 medium，跨层用户操作与真实下发需要共同核对。自行在本树 .local 内建立独立中心、库、浏览器和受控测试材料，提供可复跑证据/操作与安全截图；不得借用用户数据、历史节点身份或 PM 独验库。devbox 按 USER_REQUIREMENTS 禁止安装、运行新虚拟机及配套工具。本地用普通开发环境、独立中心/SQLite、浏览器和真实 sshd。xnode-3（.7）由主管保全现状、新冷快照或提供兼容测试条件并明确开窗后，PM 单写调度原生终验。Worker 先提供具体操作、输入和还场依赖。PM 使用不同的生产中心、数据库与目标，以独立输入亲跑上述关键流程。

本任从克隆办理到同目标真实应用，交完整结果及证据给 PM 后自然结束；出现身份、取源、共享写入或需现场时提前反思，只报告受影响的操作并继续独立工作。首次真实集成向 PM checkpoint，合同由 PM 原位处理；启动、状态、回执、交付、交接依 CODEX_ROLE_WORKFLOW。收口由 PM 最终评审、集成和合并。无获准留债。
