# 从节点清单接入并回访 #2345

[公共界面目标 #2342](https://github.com/wcyws/xui/issues/2342) · [Worker #2345](https://github.com/wcyws/xui/issues/2345) · [领域 #5](https://github.com/wcyws/xui/issues/5) · [整套产品 #2341](https://github.com/wcyws/xui/issues/2341)

## 管理员操作与边界

从公共导航打开节点。全站采用 1Panel 中文多机工作方式，沿用已接入的对象上下文与可比较清单，按总览、节点、用户、配置模板、证书与运维、任务和用量组织。保留原 11 路由、书签及动作；从同一节点可进该节点配置和快速部署（PM07 拥有配置、JSON 与 Push，使用原节点路由，双方仅改自己成员）。节点清单只有一个接入动作。独立表单选密码或公钥认证，后者使用匹配私钥或已存 SSH 凭据。提交真正发起原托管初始化，显示原任务 ID、阶段、结果，可打开任务详情。中心重开同库能找到原节点、看到原任务并编辑。仅登记地址/凭据在同一流程内作为明确效果的次选。旧节点及其原操作照常访问。有关诊断、详细帮助和低频操作按需打开。

用户最新明确“凡是接入了的, 都统一关闭密码登录, 仅保留密钥”。首次密码、私钥/已存凭据两条路，以及管理员明确选中的既有受管节点，均须先以独立新 SSH 验证管理密钥、具备可用恢复通道，再关闭密码登录。之后重新连接验证密钥，并观察服务端不再提供 password 或 keyboard-interactive，才可报已完成。既有受管节点可从同一持久身份主动核验和收紧。只登记资料或填写公钥不改变远端，无后台批量改机。原任务及已存凭据、失败和恢复入口/数据完整保留。其他业务删除按用户规则。无已批准欠债。

## 输入、来源与交付

C29-F02 NodesPage、C29-F17 TasksPage。基线 da9be1c706c9c9300468a3e17214276876a79cd4 上 ManagedOnboarding → ApiClient.onboardNode → httpapi/bootstrap.NewOnboardingHandler → bootstrap.Service.Onboard → app admission 的 Node/凭据/Task 事务 → dispatcher.HandleOnboarding → 已认证 SSH/BuildBootstrapPlan/ExecutePlan → 持久 Task。基线只收 IP/password，独立密钥连接后调用 applyPasswordPolicy。必须在服务端落实本次新行为，保留历史状态语义与原 ID。仅登记复用 NodeOnboarding.createNode，回访和编辑走持久列表、NodeEdit 与 TasksPage。Web 不持久保存认证秘密、报告及截图不含秘密。失败报告实际阶段，未确认不可显示完成。

PM 已取得上级逐字稿 dec02-ui-redesign-handoff.md 及其 dec02-ref/（本机 /work/xui/.local/sup5677-capi/），核 nodes.png 的独立表单、地址/端口同排、底部提交与取消；该版 3x-ui 曾被指定为主模板。用户已撤回中心使用该模板的选择，中心按下列主管实测与评价取舍实施。保留已取得的资料和在途差异。3x-ui 仅供选定节点的内部设置参考。后端、认证、持久回访、任务与独验准备继续。依据 docs/core/PRODUCT.md、ARCHITECTURE.md 管理初装/节点维护、docs/catalog/FUNCTION_CONTRACTS.md 两直接消费端、现有节点和凭据 API，最新逐字稿与 #2342 优先。

## 执行与验证责任

唯一 W16-2345 直属 PM16-2342。Worker 在 /work/xui/.worktrees/w16-admin-onboarding-2345 detached 冻结合同提交工作；唯一分支 codex/pm16-admin-workspace-2342、产品 PR 与现场独验归 PM。Worker 可改 web 公共 shell/样式、路由、节点和相关原任务页面、节点 API，internal/controller 下真实接入必需节点/凭据、SSH、bootstrap、HTTP、app 绑定和定向测试，以及本任务文档之来源/实现材料。PM07 的配置编辑、快速部署、JSON、Push 及共享文件其他成员归 PM07。不要动 NAS 旧试用、其他项目或原配对库钥。

Worker 交付两种认证经正常 API/原 Task、新旧受管节点完成密钥专用登录、真实组件构建和旧路由/节点编辑结果，原任务交接源提交；实际首个可运行集成即报 checkpoint。现场由 PM 排班并独立验证，以独立目录、库/key、xnode-3 原态和可用恢复通道为前提，分别通过真实浏览器完成密码、密钥两次接入并验证收紧前恢复途径、收紧后新连接的认证方式、已接入老节点显式核验/收紧、原任务、同库重开/旧数据、桌面和窄屏，保留无秘密阶段图并逐项还场。现场当前留给 PM 独验，Worker 在本地构建/验证。首次正常链合并后按 #2342 剩余总览、用户、模板、任务、统计、证书与系统工具、导出及最终单 YAML 集成决定下一接续；合理续任需有具体依据，否则同任务交接。认证语义、现场保管或返修范围变化即时复核。

岗位通信与检查点只走 /work/xui/tools/role-mailbox/role-mailbox --db /work/xui/.local/role-mailbox/state.sqlite3。实际创建结果、模型、最新状态及取版回执取原任务消息箱与受限本岗目录。正式流程由 docs/README.md、DELIVERY 及 CODEX_ROLE_WORKFLOW 的通信等待/回执/处理/交接章节定义。

已取得主管 PR #2344 合并版 85d81f4ce45b9065511e0fa9e0f01a295c1e29c3，PM 产品分支集成 99cb2cd2b58ead346c9c6c2a08c6ec0ca8e8afa3。该版 PRODUCT、REFERENCES、STATUS、USER_REQUIREMENTS、12 月 2 日原话及索引随冻结提交提供给 Worker。地址、SSH 端口或凭据修改沿原主机身份核对流程并反馈真实验证结果。

主管指令 ssh-all-enrolled-2342 转达上述最新逐字裁决，覆盖 #2344 中首次保留密码的原句；接收前 Worker 树无未提交产品修改，已通过原 turn 转达。

## PM 独验准备与首次真实观察

PM 以含 #2347 的 1d8295b8 集成全局裁决，W16-2345 已在原 detached 树实际取版。中心 3x-ui 呈现已冻结待调整。两次范围反思后，本任继续到原接入/回访链交清：同一 PM 已掌握真实原任务、恢复点及独立登录证据；本次仍只处理已获派的两种接入、旧节点与公共入口。若后续中心选型扩大首片、现场保管变化或返修再次扩张，重新核区间。

独立旧版 Controller 从 alpha.2 产品代码构建，在两个自有库通过正常 API 创建既有节点和凭据，留作新版重开对照。另一个独立库实际接入试验来宾。旧版原任务 260c232686d46aab59692a732e2ac78e、Node c695a16ff13998de18dbaa9662637d2d 的管理安装与独立密钥连接成功，密码收紧失败并已恢复。现场既有 00-xui-admin.conf 的密码配置排在产品 drop-in 前。恢复后独立 SSH 握手仍提供 publickey 和 password，已把原布局和失败交 Worker 处理。该样本用于新版从已有节点主动核验/收紧并回读旧 Task。试验不使用原业务配对库钥。

xnode-3 的原状态、空试验态和上述旧版已安装态按各自用途保管。PM 已实际恢复自有原态冷快照，固定指纹重新登录，原 SSH 策略、XUI 配置摘要、Node/Agent 文件摘要、原服务和网络逐项吻合。现场间歇已回到原试用，后续采用自建快照串行执行。受限目录 /work/xui/.local/pm16-admin-2342 内保存原 Task 回读、对比、独立输入和快照回执。至此仅为验收准备及旧版证据，新版桌面/手机独验未执行。

PM 已集成后端 26aa8a6134f219af8a9370197dfa7b5ee04ed381，以独立构建、同一自有旧库/key、同一试验来宾和旧 Task 执行正常 password-policy 端点。新任务 dcd05c8ebaf30b440dc8f3bb2924a52d 回读 succeeded/completed，source_task 和 after_task 均为原 260c232686d46aab59692a732e2ac78e，原 Task 仍为 failed，Node ID 未变。另起 SSH 客户端以本场密钥连接成功，认证协商只列 publickey。自有原态快照再次还原、SSH/配置/服务比对通过。此结果覆盖既有节点的后端实际收紧，新的中心 UI、桌面/手机双接入及持久回访属于同一 [草稿 PR #2348](https://github.com/wcyws/xui/pull/2348) 的后续独验。


## 中心多节点工作区

上一轮指令 center-reference-handoff-2342 指定了 Portainer CE 2.45.4（505380c8eecff08cf513c457494bde91634db9ff，zlib）与 Beszel 0.21.2（c97759f0ca4badc824ab0ff43f1571cc3c8f3a72，MIT）。PM 实查 dec02-center-ref 的桌面双目标与手机清单实图、源码与原许可。Portainer 的 EnvironmentSidebar、HomeView/EnvironmentHeader、EnvironmentList/EnvironmentItem/EnvironmentCard 和 EditButtons 提供目标上下文、状态筛选、按对象进入与返回；Beszel systems-table.tsx、systems-table-columns.tsx 提供逐行比较和点名直达。直接适配这些交互及部件，在代码随附原许可和修改说明。

清单直接比较名称、管理状态、累计入与出、周期用量和数据时间。首屏可选目标或异常，进入某台后呈现它的名称、地址、连接、内核配置、部署结果和运维；返回保留筛选及位置，原任务可回同一台。窄屏保留目标和可操作项，实测两个不同状态的持久节点及 390px 宽度，无观测的字段保留未知。现有同一控制器路由及数据源继续提供实际值。

另以 PM 自建已保存私钥和独立空态在 26aa8a61 实际接入成功，Task e2357295712f4ae390ea7ef05350bda4，管理安装/独立密钥验证/恢复通道成功，password=disabled。新握手仅提供 publickey，持久节点回指本次已存 Credential。此为正常后端验证，桌面与 390px 完整操作仍由 PM 另行执行。

当前主模板依据 cn-center-final-2342。1Panel-dev/1Panel@a2d00b6 的 frontend/src/layout/components/Sidebar/components/node-drawer/index.vue 已取得并核读；按名称和地址定位，分组呈现条目与状态，选中目标再执行该机动作。在 XUI 原生 React 中移植，保留全局「节点」直达、真实多机入出对照、任务回到原机和保留返回条件。妙妙屋 X 的服务器接入向导用于单一接入到结果回访；X-Panel 的逐机部署及结果用于节点动作，订阅中的“节点”不作为受管 Debian。主管实操、官方图和相关源码在项目受限 dec02-cn/，1Panel 用户反馈 #11294、#11735。继续使用的 Portainer/Beszel 源码保留各自许可与修改说明。仅选中节点的内核设置可用 3x-ui。
