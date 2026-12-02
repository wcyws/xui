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

当前主模板依据 cn-center-final-2342。1Panel-dev/1Panel@a2d00b6 的 frontend/src/layout/components/Sidebar/components/node-drawer/index.vue 已取得并核读；按名称和地址定位，分组呈现条目与状态，选中目标再执行该机动作。在 XUI 原生 React 中移植，保留全局「节点」直达、真实多机入出对照、任务回到原机和保留返回条件。妙妙屋 X 首次设置管理员账号；独立的服务器列表提供添加服务器和回访入口，XUI 自身实现 SSH 接入；X-Panel 的逐机部署及结果用于节点动作，订阅中的“节点”不作为受管 Debian。主管实操、官方图和相关源码在项目受限 dec02-cn/，1Panel 用户反馈 #11294、#11735。继续使用的 Portainer/Beszel 源码保留各自许可与修改说明。仅选中节点的内核设置可用 3x-ui。
## Worker 本地验证与接续点

纯后端提交 `26aa8a6134f219af8a9370197dfa7b5ee04ed381` 已通过 checkpoint 6623 交 PM 独验。原 `POST /api/v1/nodes/onboard` 在同一事务保存 Node、管理凭据引用和原 Task，接收 IP、SSH 端口、可选名称及密码、未加密匹配私钥、已存 root 私钥 ID 三者之一。旧请求省略端口仍取 22。密钥起步沿原真实 SSH 安装路径，不重复追加已安装的公钥。首次及显式复核在确认密钥与恢复通道后观察新连接。已仅密钥的节点可现场复核而无需重载。既有节点以原安装 Task（含独立的手动 bootstrap 安装）及远端同一 Node/Task/plan 标记核对。原下载恢复、失败与回滚记录留在原 Task。

本地验证使用隔离临时库、密钥和 loopback。通过 `go test ./internal/controller/app ./internal/controller/sshtransport -run 'Onboard|RevisitManagedKeyOnlyNode|PasswordPolicy|DownloadRecovery|LegacyDownload' -count=1`。正常 HTTP、真实本地 SSH 服务分别以密码、输入私钥及已存私钥完成握手，按测试条件在预检或取包阶段停止；回读原 Task 的准确失败阶段。既有手动安装记录上的显式复核完成三次真实 key-only SSH 连接，远端命令由测试端处理。另用本机 OpenSSH 的 `sshd -T -C` 实读同一隔离配置，原 `00-xui-admin.conf` 和旧 `00-xui-managed-key.conf` 同时存在时，增加再撤回产品覆盖文件，两项口令认证均为 yes → no → yes。真实 Debian 来宾效果由 PM 独验。

原工作树未提交的 Web 中间版通过 production 构建及 NodesPage、NodeEdit、TasksPage 定向组件测试。Linux 本地实际 Controller 和 Chromium 从节点表单分别提交密码、私钥，刻意选择无 SSH 服务的本地端口，精确读回两笔原任务的失败阶段和密码策略 unchanged。关进程、关闭浏览器后，使用同库同 key 的新 Controller 与新 Chromium，从原节点回到原 Task，编辑两个节点的名称、读回列表成功。无秘密回执与复现脚本在 `/work/xui/.local/w16-2345/`（`browser-observations.json`、`browser.log`、`local-check.py`、`check-browser.mjs`）。此结果检验数据流，仅作为中间版证据。

## 中文多机首片与来源

主管最终指令 `w2345-cn-center-final` 采用 1Panel 中文多机操作。Worker 在已集成 #2349 的 `b6e379cf557318eb31a394fe8b9eb33db09ca474` 工作树读取 `dec02-cn` 实材、1Panel #11294 的多机菜单/目标设置反馈、#11735 的高频节点总览反馈。以下为本片实际适配。

| XUI 文件 | 上游部件与本地操作 |
| --- | --- |
| `features/nodes/NodePicker.tsx`、`styles.css` | 1Panel-dev/1Panel `a2d00b6a8b69fa5089fe22192101e6eb5339a696` 的 `frontend/src/layout/components/Sidebar/components/node-drawer/index.vue`。将关键词匹配、分组计数、名称选择与选择后关闭移植到 React。XUI 没有用户分组字段，按已保存管理状态分组，显示 SSH 地址与当前所选；用原 Node ID 导航。附 `web/src/LICENSE.1panel`（GPLv3）。 |
| `App.tsx`、`AppShell.tsx`、`features/nodes/NodeWorkspaceNav.tsx`、`nodeWorkspace.ts` | 首页和主导航打开节点，运行总览在 /dashboard；复用 Portainer EnvironmentSidebar 的已选对象工作区和 EnvironmentCard 的点名直达/返回，XUI 原路由分别承载连接、运行确认、内核、部署结果及运维。 |
| `features/nodes/NodeList.tsx`、`styles.css` | 保留 Portainer HomeView/EnvironmentHeader 的状态筛选、EnvironmentCard 与 EditButtons 的逐对象动作，以及 Beszel systems-table / systems-table-columns 的行目标和可比数据；字段由原节点健康卡、持久观察、中心额度提供。上述两个项目固定 SHA 见本页“中心多节点工作区”，原许可随 `web/src/LICENSE.portainer`、`LICENSE.beszel` 提供。 |
| `features/nodes/ManagedOnboarding.tsx`、`NodeOnboarding.tsx`、`pages/TasksPage.tsx` | 对照妙妙屋 X 的服务器清单、添加服务器和回访入口；单一接入表单接 XUI 原受管 Debian、SSH 和 Task。订阅节点与协议导入不属于此入口。 |
| `features/nodes/NodeDeploymentResults.tsx`、`pages/NodesPage.tsx`、`SystemPage.tsx` | 对照 X-Panel 逐机部署/结果操作；按 Node ID 进入原工具。展示中心最近 20 个 Task 中该机的部署记录，另有该机持久运行确认入口。配置编辑及快速部署调用原 PM07 实现。 |

`web/build-production.sh` 生成嵌入 SPA 的 Controller。NodesPage、NodeEdit、NodeDetails、TasksPage、SystemPage 定向组件验证通过，包括精确流量/时间、未取得与已存零值、原 Task 与节点的绑定。Worker 独立临时库通过正常首页、表单创建两台不同名称的节点，1280px 用密码、390px 用匹配私钥。loopback 端口刻意关闭，两笔 Task 各自停在 password_login、key_login，原密码策略未变。重启 Controller 并重开 Chromium，在启动轮询后向本岗库写入一条 ready、一条 offline 状态样本，分别实查两个宽度的筛选、按名称及地址切换两台机器、对象内四项操作、打开原 Task、返回同一 Node ID、回列表恢复筛选和滚动位置、逐台编辑持久名称。首轮将状态样本写在启动前，被真实失败轮询清除，原观察保存在 center-debug.log。成功实测记录、精确原 Task/Node ID、截图与复现脚本均在 `/work/xui/.local/w16-2345/` 的 `center-*`、`fleet-*.png`、`node-*.png`。

本任区间交清点为双认证后端及以上公共首片来源提交交 PM；中心方向已由主管裁决，原合同及单写者持续到本片交回。下一接续点为 PM16-2342 在 xnode-3 用桌面/390 真机独验首次双认证、旧节点和原任务回访并还场，依现场结果决定本片返修。其余中心页面由直属 PM 按 #2342 分派。

## PM 独立验收

首页与一级「节点」打开 `/nodes`。管理员按名称或地址进入目标，在节点内打开连接、内核配置与快速部署、部署结果或运维。在公共任务详情可以读到该任务的原 ID 和节点 ID、该节点当前的名称与 SSH 地址，并返回原节点。

| 独立场景 | 从真实页面取得的 Task | Node | 结果 |
|---|---|---|---|
| 1440×900，槐树-桌面，首次密码 | `b1643b83a22abeb277b7c001015594be` | `cef3820c5821c7129608b31af028fa32` | 初始认证、管理安装、独立验钥、恢复通道均成功。 |
| 390×900，松树-手机，首次匹配私钥 | `91a3010cced5702a047793099bc1b2eb` | `ab3605f6e8f9ffb98246d1c62b5c334b` | 同一流程进入该机及其原任务。两个首次接入场内 Agent 和 Xray 均运行。 |
| 既有 alpha.2 受管节点，经网页显式核验并关闭密码 | `0aaffeccccc0241efa383b283cd81d76` | `c695a16ff13998de18dbaa9662637d2d` | 记录引用原失败任务 `260c232686d46aab59692a732e2ac78e` 和上一次操作 `dcd05c8ebaf30b440dc8f3bb2924a52d`。原失败详情及返回目标保持。 |

三笔正常 HTTP 操作均以 202 接受，分别读原 Task 获得 succeeded/completed、key=verified、recovery=verified、password=disabled。PM 另起固定指纹 SSH 客户端用公钥登录并观察认证协商，三场都只提供 publickey。旧节点收紧前的新连接实际提供 password 和 publickey。已存私钥引用的首次接入沿用前述独立后端实测。

两个自有旧库各以相同数据库与加密 key 重启中心，再用全新浏览器上下文打开。两种尺寸分别保留其原登记 ID、凭据、地址和端口；编辑接入节点别名后，从该机的原接入任务链接看到更新的名称、10.1.2.7:22 和同一 Node ID，返回其运行确认。按名及地址搜索和切换、原筛选及行位置、进入该 ID 的 #2350 配置页、原 11 个路由均实查。原始脚本首轮在首次提交前遇到重复标签，桌面提交后亦曾等待错误的瞬时标题；保留原录制，以实际任务详情及原 ID 复验，未重发接入。

另从唯一接入入口选「仅登记连接资料」，得到 `3275504f5bbd4801effce483beb5bd0a`。该对象无观测，与上述原 alpha.2 节点的真实 ready/观测时间同屏。两种宽度均以就绪筛选进入原机，切换器显示两组，按另一目标地址切换后回到原就绪筛选及行。无观测和已采集的零用量可区分。xnode-3 已恢复原试用并核固定指纹 SSH、服务、网络、SSH 策略、身份与配置摘要。xnode-1 由 PM07 保管。

[桌面双目标](admin-node-onboarding/fleet-desktop.png) · [390px 双目标](admin-node-onboarding/fleet-mobile.png) · [手机接入结果](admin-node-onboarding/mobile-admission.png)

公共 TaskDetails 修正后，在最后产品源 93713500 的生产构建重开两台测试中心，分别从已编辑名称进入各自原 Task，看到一致的名称、SSH 地址、Node ID 与 Task ID。原始数据与详细日志初始收起，展开后可读原 payload 和持久日志，返回按钮进入同一节点。[手机原任务](admin-node-onboarding/task-mobile.png)

原态再次逐项吻合后由 PM 通过虚拟机管理入口定向清理自己的三枚快照，原 `pm00-2318-6571-before-dd` 保留，固定指纹 SSH 和原试用状态复查通过。受限原件、独立测试库和恢复记录原址保管。
