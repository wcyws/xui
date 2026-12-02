# 从节点清单接入并回访 #2345

[公共界面目标 #2342](https://github.com/wcyws/xui/issues/2342) · [Worker #2345](https://github.com/wcyws/xui/issues/2345) · [领域 #5](https://github.com/wcyws/xui/issues/5) · [整套产品 #2341](https://github.com/wcyws/xui/issues/2341)

## 管理员操作与边界

从公共导航打开节点。全站桌面白侧栏、蓝选中态、移动抽屉与灰底白工作区，按总览、节点、用户、配置模板、证书与运维、任务和用量组织。保留原 11 路由、书签及动作；从同一节点可进该节点配置和快速部署（PM07 拥有配置、JSON 与 Push，使用原节点路由，双方仅改自己成员）。节点清单只有一个接入动作。独立表单选密码或公钥认证，后者使用匹配私钥或已存 SSH 凭据。提交真正发起原托管初始化，显示原任务 ID、阶段、结果，可打开任务详情。中心重开同库能找到原节点、看到原任务并编辑。仅登记地址/凭据在同一流程内作为明确效果的次选。旧节点及其原操作照常访问。有关诊断、详细帮助和低频操作按需打开。

用户最新明确“凡是接入了的, 都统一关闭密码登录, 仅保留密钥”。首次密码、私钥/已存凭据两条路，以及管理员明确选中的既有受管节点，均须先以独立新 SSH 验证管理密钥、具备可用恢复通道，再关闭密码登录。之后重新连接验证密钥，并观察服务端不再提供 password 或 keyboard-interactive，才可报已完成。既有受管节点可从同一持久身份主动核验和收紧。只登记资料或填写公钥不改变远端，无后台批量改机。原任务及已存凭据、失败和恢复入口/数据完整保留。其他业务删除按用户规则。无已批准欠债。

## 输入、来源与交付

C29-F02 NodesPage、C29-F17 TasksPage。基线 da9be1c706c9c9300468a3e17214276876a79cd4 上 ManagedOnboarding → ApiClient.onboardNode → httpapi/bootstrap.NewOnboardingHandler → bootstrap.Service.Onboard → app admission 的 Node/凭据/Task 事务 → dispatcher.HandleOnboarding → 已认证 SSH/BuildBootstrapPlan/ExecutePlan → 持久 Task。基线只收 IP/password，独立密钥连接后调用 applyPasswordPolicy。必须在服务端落实本次新行为，保留历史状态语义与原 ID。仅登记复用 NodeOnboarding.createNode，回访和编辑走持久列表、NodeEdit 与 TasksPage。Web 不持久保存认证秘密、报告及截图不含秘密。失败报告实际阶段，未确认不可显示完成。

PM 已取得上级逐字稿 dec02-ui-redesign-handoff.md 及其 dec02-ref/（本机 /work/xui/.local/sup5677-capi/），核 nodes.png 的独立表单、地址/端口同排、底部提交与取消；主模板固定 MHSanaei/3x-ui@267379456ae3bcedbd148d4b158cb72b792ddfc2。Worker 从 frontend/src/layouts/AppSidebar.tsx、AppSidebar.css 实际移植侧栏/抽屉与选中状态，pages/nodes/NodeList.tsx 的列表与行内动作、NodeFormModal.tsx 的控件/布局；用 XUI 真实字段替换上游面板连接参数，保持 GPL-3.0 与署名。交付列逐文件对应和必要适配。依据 docs/core/PRODUCT.md、ARCHITECTURE.md 管理初装/节点维护、docs/catalog/FUNCTION_CONTRACTS.md 两直接消费端、现有节点和凭据 API，最新逐字稿与 #2342 优先。

## 执行与验证责任

唯一 W16-2345 直属 PM16-2342。Worker 在 /work/xui/.worktrees/w16-admin-onboarding-2345 detached 冻结合同提交工作；唯一分支 codex/pm16-admin-workspace-2342、产品 PR 与现场独验归 PM。Worker 可改 web 公共 shell/样式、路由、节点和相关原任务页面、节点 API，internal/controller 下真实接入必需节点/凭据、SSH、bootstrap、HTTP、app 绑定和定向测试，以及本任务文档之来源/实现材料。PM07 的配置编辑、快速部署、JSON、Push 及共享文件其他成员归 PM07。不要动 NAS 旧试用、其他项目或原配对库钥。

Worker 交付两种认证经正常 API/原 Task、新旧受管节点完成密钥专用登录、真实组件构建和旧路由/节点编辑结果，原任务交接源提交；实际首个可运行集成即报 checkpoint。现场由 PM 排班并独立验证，以独立目录、库/key、xnode-3 原态和可用恢复通道为前提，分别通过真实浏览器完成密码、密钥两次接入并验证收紧前恢复途径、收紧后新连接的认证方式、已接入老节点显式核验/收紧、原任务、同库重开/旧数据、桌面和窄屏，保留无秘密阶段图并逐项还场。现场当前留给 PM 独验，Worker 在本地构建/验证。首次正常链合并后按 #2342 剩余总览、用户、模板、任务、统计、证书与系统工具、导出及最终单 YAML 集成决定下一接续；合理续任需有具体依据，否则同任务交接。认证语义、现场保管或返修范围变化即时复核。

岗位通信与检查点只走 /work/xui/tools/role-mailbox/role-mailbox --db /work/xui/.local/role-mailbox/state.sqlite3。实际创建结果、模型、最新状态及取版回执取原任务消息箱与受限本岗目录。正式流程由 docs/README.md、DELIVERY 及 CODEX_ROLE_WORKFLOW 的通信等待/回执/处理/交接章节定义。

已取得主管 PR #2344 合并版 85d81f4ce45b9065511e0fa9e0f01a295c1e29c3，PM 产品分支集成 99cb2cd2b58ead346c9c6c2a08c6ec0ca8e8afa3。该版 PRODUCT、REFERENCES、STATUS、USER_REQUIREMENTS、12 月 2 日原话及索引随冻结提交提供给 Worker。地址、SSH 端口或凭据修改沿原主机身份核对流程并反馈真实验证结果。

主管指令 ssh-all-enrolled-2342 转达上述最新逐字裁决，覆盖 #2344 中首次保留密码的原句；接收前 Worker 树无未提交产品修改，已通过原 turn 转达。
