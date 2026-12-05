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

## 管理员操作及实测边界

1. 在节点清单点“克隆节点”。从具体行返回清单时，表单采用 URL 中仍存在的该行作为初选。按名称和 SSH 地址选择或切换源，确认新名称、端口和新机器可用的凭据，输入新机器地址。连接设置可修改 SSH 端口和内核 API 地址。
2. “核对新节点”只读额度。“确认创建新节点”调用原克隆事务。结果给出源版本、新目标与额度。无额度的目标可点“设置新节点额度”；应用之前由管理员给出额度与计量方式。
3. 点“验证新节点连接”，核对目标地址，实际测试 SSH。需确认变化的主机密钥时核对实际观察，明确确认后重新测试。空机通过同一目标的管理安装取得接入回执；已有组件或未知归属按原检查处理。成功的手动安装任务也是密码策略页认可的管理来源，须有当前管理私钥、实际信任及恢复通道才能继续。现场用与目标匹配的私钥。单纯通过一次 SSH 测试只证明该凭据能登录。
4. 在同一目标工作区选“内核配置与快速部署”，编辑、保存、重开核对。核查文件、证书和上游在新机器上是否可用。配置所需用户从客户端页显式关联。核对目标名称、地址、内核版本与完整 Core JSON，“确认应用到此节点”提交原审核摘要。以该次 Task 和运行确认判断结果。

**取源与模板。** 读取生产 draft/export 的 GetTx，只取实际源、版本与 Core 字段用于预填；服务端仍从事务重新读取原保存 Document。安全凭据清单可确定密码类型和同一私钥的多节点引用；仅由源节点引用的私钥需管理员在新机器上明确选择。缺行、未配置、sing-box 原生草稿沿各自提示处理。已存 Xray 克隆协议范围见上面两份原合同。后端同步拒绝 sing-box 标记的 Document，避免只复制其元数据并遗失原生配置。

UI 按 1Panel 官方 `283ce138757092ef1a7688589010d1a45e8dba84` 的 node-drawer 以名称/地址选机器，按 drawer-pro 的 header/resource、content、footer 与 SSH certification/operate 的顶置字段、底栏取消/提交直接适配 React。沿用 XUI 的原生 NodeFormModal、dialog 和字段样式。TableOperationActions 的清单/更多操作归公共页，本组件只实现打开后的一项办理。上游 GPL-3.0 许可在 web/src/LICENSE.1panel。

**Worker 独立材料。** 在 assigned 树的 `.local/proof/` 保存 start.sh、seed.py、browser.mjs、apply.mjs，run1、run2 各有独立 SQLite、控制器日志与真实浏览器截图，限自造数据。run2 从中心 API 创建源和凭据，用本次新建的回环 sshd 登录。1240×950、390×844 分别核所选源、缺草稿、sing-box 提示、名称/端口/凭据/API 预填、目标地址示例、零写确认、克隆 1 GiB 额度、同目标 SSH、保存重开、完整部署预览以及其他源导出前后一致。双宽截图在 run2 的 form、confirm、review 文件。桌面用单一引用私钥显式选择；随后手机源已有多节点私钥引用。run1 缺额度的目标明确确认后，生产 API 返回 NOT_FOUND，未创建 Task。

复跑时在 assigned 树构建嵌入 SPA 的 Controller 到 `.local/controller`，在 `.local/browser` 安装 playwright-core，设置 CHROME 为可执行的 Chromium 路径。使用空目录及空闲的本机 32378、32379 端口。第一终端运行 `bash .local/proof/start.sh .local/proof/fresh`，第二终端运行如下命令。结束后按 fresh 目录的 pid 文件核实并停止本次两个进程。目录内的登录密钥、配对文件、库和日志保留在本机。

```sh
python3 .local/proof/seed.py .local/proof/fresh
node .local/proof/browser.mjs .local/proof/fresh 1240
node .local/proof/browser.mjs .local/proof/fresh 390
node .local/proof/apply.mjs .local/proof/fresh 390
```

**本次应用与现场接续。** run2 手机目标 `c8d33cb5a08e0c821f8c39c93d2cae44` 受理的原 node.push 为 `0e18b61bb3a02411ec494c55640790fb`，请求修订 `07c460adec2197a6af6e8cbad962fa3d`，终态 failed/upload，传输 0 字节。该测试 sshd 没有节点组件，目标 draft 的 last_applied_revision 仍为空。

**PM 独立终验。** 本次自建中心用 1440px 和 390px 的嵌入式生产页面复核可编辑默认、真实保存及缺额度目标入口。现场沿同一克隆 ID 操作。首次安装因 DNS 无法解析官方发布域名，在下载阶段失败。恢复解析后从浏览器选择 Xray 26.11.9 和节点组件 v0.1.7-pm07.3，安装成功。管理私钥及恢复路径验证通过，密码登录已关闭。

在目标工作区将业务入站端口从 31942 改为 31947，保存、重开后核实新值，在 390px 审核完整 JSON 并明确应用。任务、浏览器展示、中心最后应用修订与节点运行库均读到同一修订，Xray 正在监听新端口。源导出前后完全一致，仍为 31942。独立目标的 Node、Agent 和 Xray 文件摘要符合公开发行物，实际过程及剩余共享入口工作见 [产品 PR #2380](https://github.com/wcyws/xui/pull/2380)。
