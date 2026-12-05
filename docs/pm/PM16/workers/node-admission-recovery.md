# 从节点清单处理一次失败的接入

直属 PM16-2374 集成并独验。[主管目标 #2373](https://github.com/wcyws/xui/issues/2373) · [PM tracking #2374](https://github.com/wcyws/xui/issues/2374) · [用户原话及两次补充](../../../archive/2026-12-04_USER_ALPHA3_FEEDBACK.md)。产品基线 548567b0。用户要从一级清单看懂当前目标、状态和下一步。首段修正图 01、03、04、07，后续凭据操作和全站推广仍由 PM16 负责；克隆归 PM15。

## 用户操作与数据

- 从生产内嵌页面以错误凭据首次连接实际 sshd，重开清单及该节点链接，能够更正、显式重试或明确按名称与地址移除。相同 endpoint 已登记时，沿同一逻辑节点继续；保全可按原任务重读的历史，不自动重放。先查失败实际留下的引用。确有业务用途时拒绝删除并说出具体原因。保全旧数据、配对密钥与 SSH 信任。
- 将仅登记/从未认证、历史管理资格但暂离线、已经认证却在检查环境遇到组件分别办理。资格取中心已有持久证据及老链路，列表、详情及工具深链一致；已授权节点可回到自己工作区。已有组件呈现已通过步骤、实际判据和去原中心或恢复配对的可执行路径。归属未知保持原服务。图 07 仅证实到检查阶段。
- 节点清单按名称、地址找目标，主动作在行内，低频动作进更多。删除单独确认，所选目标在标题可见，诊断内可查 ID。保留原筛选、各机流量和时间、克隆及其他已支持入口。桌面与 390px 共用简中层次，避免整列等宽按钮、叠底色和套框。加载、空态、失败、提交后真实回执能读懂。需要手动初始化时，在真实项目支持且资产可用的版本组合中给出可改默认，说明组件用途和无可用匹配时的下一步。目标特有必填给灰色示例。
- C29-F02 → NodesPage/NodeList、App 节点工具路由、NodeOnboarding → 现有 API → C02 节点及 C03/C04 SSH、bootstrap；app.onboardingAdmission.Admit 已把 Node、凭据及 Task 一次保存，同目标返回原任务，store/nodes.DeleteUnused 在事务内合并查询 12 类引用。验证实际生产读写，保持实际 SSH 信任变更确认与显式新连接验证。

## 实现和边界

依据 docs/core/PRODUCT.md 的项目目标及 Controller 运行与交付裁决、ARCHITECTURE 的 Controller 垂直领域与依赖方向，及 PM16 WEB 的 Node onboarding、Unused Node deletion 相关原行为。用 docs/README.md 唯一入口。核对本合同与现有代码，普通选择自行查参考。用户原图仅在 /work/xui/.local/sup5677-capi/dec04-feedback/ 内查看，不复制进 Git、Issue 或其他目录。

使用 1Panel 官方演示及固定源码 283ce138757092ef1a7688589010d1a45e8dba84，frontend/src 下 layout/components/Sidebar/components/node-drawer/index.vue、components/drawer-pro/index.vue、components/table/TableOperationActions.vue、views/host/ssh/ssh/certification/{index.vue,operate/index.vue}。采用其名称/地址/状态清单、visible/inline/more 分配、所选资源标题和抽屉正文/页脚、独立确认。按 React 和现有 GPL 许可/署名适配，XUI 凭据只用安全视图。在本合同记录落到哪些实际调用与样式。优先可运行页面。

允许 web/src/features/nodes/{NodeList,NodeFormModal,NodeDelete,NodeEdit,NodeDetails,ManagedOnboarding,NodeOnboarding,NodeWorkspaceNav,nodeWorkspace}、web/src/{pages/NodesPage.tsx,App.tsx,AppShell.tsx,styles.css,components/Errors.tsx}、直接且必要的共享 UI 组件、对应 web/src/api 原成员与同目录测试；internal/controller/{app,bootstrap,nodes,httpapi/nodes,httpapi/bootstrap,store/nodes,store/tasks,sshtransport} 及直接 DTO 的本操作代码与同处测试。本合同是 Worker 唯一文档写入点。需扩路径列生产调用给 PM，PM 报主管。PM15 独写 NodeClone 及其测试，PM16 唯一写 NodesPage、共享模板与 CSS。凭据 CRUD 归下一段，不改全局文档/catalog。保留原业务路径，删除业务代码须依用户规则。

## 运行证明与本任区间

Worker 以独立中心、自有数据库与实际 SSH 登录环境从浏览器复现基线、交付修正，提供 PM 可复跑的启动、干净数据准备、双宽浏览器操作与必要工具路径。实际创建引用，验证不误删；保留原失败任务并重读，区分三种身份含历史证据，再测深链。给出桌面和 390px 实际页面及来源、范围与未证项，绝不公开用户截图、凭据和密钥。首次取得真实集成证据即报 checkpoint，交付提交给 PM。PM 用独立数据与不同目标亲走关键操作核验，再合并。没有预准债。隔离测试不能改变开发宿主 SSH、原节点、现有试用、用户安装或 .6；需要现场由 PM 经主管预约。问题只停相关部分。

本任至上述首段可运行材料和实现交给 PM 或实证需调整范围，保留原任务返修；身份/信任、数据历史、跨域或现场边界变化时先报 PM，按 DELIVERY 防漂移交回或有据续任。创建/通信以 CODEX_ROLE_WORKFLOW，使用统一 role-mailbox。独立 worktree detached 于含本合同的提交，不建分支/PR。Astra 6.2 medium 用于跨层修正与情景验证；准确创建结果见原任务。

正式 Worker [W16-2377](https://github.com/wcyws/xui/issues/2377)，上级 PM16-2374。assigned /work/xui/.worktrees/w16-node-admission-2377。运行证据 /work/xui/.local/pm16-2374/。

## 真实失败登记及持久身份

PM 与 Worker 各自的独立真实首次认证失败均在十二类引用中留下各一条 Task 和 SSH 主机键。主机键引用 Node 且硬删除会级联。主管批准在原 Node 存储增加最小持久移除状态，旧数据默认沿原语义。活动清单、深链接、绑定、快照写入按所选 Node 是否仍为活动登记判断；从新接入操作显式恢复同一端点时保全可核的原身份和主机信任。原 Task 仍能按原 ID 查阅。已有真实业务引用应说明具体原因。移除不能造成无用凭据被不可见引用永久锁住，须给出可实际操作的下一步，同时保全仍需的原配对凭据、信任和历史。参见 [主管批准的范围](https://github.com/wcyws/xui/issues/2374)（role-mailbox 指令 sup6779-6797-node-state）。

扩充 Worker 写路径仅为 migrations/controller/nodes/{migrations.go,migrations_test.go}、internal/controller/store/clients/{binding.go,binding_test.go}、internal/controller/store/snapshots/{upsert.go,repository_test.go}。其他实际必须的调用/迁移组合入口由 PM 报准确路径。

## 克隆入口与新目标接入

#2374 唯一写 NodesPage.tsx，在未选择 workspaceId 的清单直接挂载现有 NodeClone 并沿用原 props。#2375 的组件提供自己的打开按钮和独立办理弹窗，原外层仅作排版的 details/summary 由本次调用方调整。由已选源进入时沿用该源。新目标 /nodes?node=<cloneID> 用同一登记、原凭据、主机身份和实际管理资格走连接修正、信任、SSH 或明确接入。已保存的草稿和原身份均须保全，应用仍由管理员显式下发。接口变动同步两 PM。

## 共享克隆回归测试

主管指令 sup6779-6814-shared-tests 授权本 Worker 调整 web/tests/NodesPage.component.test.mjs 的克隆场景和 web/tests/CredentialDelete.component.test.mjs 的对应操作。按 #2378 实际组件先打开克隆弹窗，给出符合实际接口形状的已保存源，保留待处理动作互斥、目标/来源切换及失效时的原断言意图。没有新增产品签名。PM 在与 548567b0 完全一致的 web 树执行 node web/tests/NodeDelete.component.test.mjs，基线先报 client.getPasswordPolicy is not a function；允许在该测试的直接 fixture 补真实安全形状的 getPasswordPolicy。原输出在 PM 运行目录 node-delete-baseline.log。若有其他失败先核其原行为与实际接口。

主管指令 sup1403-dec05-6830-scope 明确三份共享测试由 PM16 单写。可根据当前节点名、所属行、具名弹窗和路由调整直接操作定位，并为每个对象提供符合实际管理资格的 fixture。在 ab74fb13 起始场景中观察到两次安全凭据 GET，另有节点清单、管理状态、指定节点详情、该机额度及同机 onboarding/password-policy 各一次。按真实消费者核对应发请求；保留 pending、迟返、目标隔离、仅移除选中节点、结果未知时只读重查与不自动重发的断言。实际产品行为错误由产品代码修正。

## 本任实证与同任务接续

W16-2377 的 capi 原 thread 01a24158-df85-7361-aab6-6aaf593b5d10，直属 PM16-2374，无下级。原创建 request/result 在 /work/xui/.local/pm16-2374/，实证独占子目录 w16/。原 detached 从 56ae8352 依次集成 cb2a8d93、ebc8d7dc、5d2de4c3，仅合同变化。产品首段暂存为本合同所在 detached commit，未验收。用户操作为从清单更正失败、移除并按原身份回访，以及识别已授权离线及已有组件；PM 仍持现场和产品集成权。

* 基线从 548567b0 产品的内嵌浏览器提交错误认证，sshd 仅监听 loopback；w16/baseline.cjs、accepted.json、baseline-facts.json、delete.json 和 read-facts.py 留下节点、原任务及十二类引用。首接失败实际写入 tasks 和 node_ssh_host_keys 各一条，删除返回 409。PM 已独立复核。开发宿主 SSH 配置及用户实例未改。
* 候选生产构建用 web 锁定依赖、tsc/vite、内嵌 dist 和 Go 1.25.0。w16/fetch-root.py、debian-image.txt、isolated-sshd.sh、proof.cjs 是实际工具。以新 owner 目录取得 Debian bookworm-slim 层并验证摘要，运行 isolated-sshd.sh DIR FREE_PORT（DIR 中需有 debian.tar.gz），sshd 强制所有会话在私有 chroot 内执行 /bin/sh -s，里面有实际 xray 文件。新中心设 XUI_CONTROLLER_DB_PATH、XUI_CONTROLLER_SECRET_KEY_FILE、XUI_CONTROLLER_HTTP_BIND_ADDRESS=127.0.0.1、XUI_CONTROLLER_HTTP_PORT 到独立值，运行构建的 xpanel-controller。对空库执行 PROOF_ROOT=DIR OUTPUT=已创建的结果目录 URL=http://127.0.0.1:中心端口 SSH_PORT=隔离端口 node /work/xui/.local/pm16-2374/w16/proof.cjs。PLAYWRIGHT、CHROME 可指向等效工具。私钥、中心 DB/key 均留受限目录。复跑须用新私有测试目录；脚本不负责启停中心与回收。
* w16/verify/first.json、restored.json 和 corrected.json 对应同一逻辑节点，首次错误密码、显式移除后再接入、显式换正确私钥重试。原 Task 按 ID 完整重读相等，恢复原 ID、生成新 Task。在真实 OpenSSH 成功认证后，生产脚本实查隔离根内的 /usr/local/bin/xray，未改服务。真实中心额度保存、远端同步失败、删除拒绝的具体引用见 quota.json、in-use.json。desktop.png、mobile.png（390px）、component.png 是本次页面，克隆部分尚是 PM15 接入前版本。w16/packages2.log 的七个 Go 包全过，web/build 通过。原来两个 sshd、三个中心均已停止，私有根的准确路径在 w16/jail.path，保留以便继续核对后清理。
* 直接复用固定 1Panel 节点名/地址清单与 TableOperationActions 的 visible/inline/more，落在 NodeList 和共享 TableOperationActions，主操作按资格进入连接或管理，低频动作收于更多。DrawerPro 标题/正文/页脚落在原 NodeFormModal/.node-form-modal__body、__actions；移除使用同组件独立确认，保原 props。官方 demo 的 PM 本地截图与五个固定源码在 PM 目录 ref/。原用户图只在既定来源查看。
* 前任依 6821 交回，换绑在继任 thread 01a2416e-4889-7373-b634-e71e9b4182b3 完成，旧 thread 已归档。6824 回执及 successor-6821-receipt.md 保留于原 PM 受限目录。继任按核准的 85bc47dc 合同接收 58846e15，合入为 db5dc518，含正式 #2380（f95e274b）。Worker 产品 b9ce5044，三份回归在 831b93f8 与首屏修正中。NodeClone 的消费组件与模板实现来自正式合入，仅调用方和共享测试在本任修改。
* 本次 Worker 实证和脚本均在 w16/combined-6821。screen-build.log 与 screen-{NodeDelete,CredentialDelete,NodesPage}.log 对应最终内嵌页面及三项组件回归；测试包含实际节点资格 GET 的目标与次数、不同来源与迟返回执、同源刷新保留额度输入、节点/凭据互斥和取消本地确认后继续等待原请求。先创建保存源再打开克隆弹窗的真实证明在 run/screen-clone，包含原导出、目标 ID、凭据、截图和按 ID 读取的 terminal.json。显式接入原目标与原私钥受理 202，整份目标草稿保留。目标端口未监听，原任务最终 failed/key_login。
* run/screen-filter/attention-{1366,390}.png 在前任原失败库副本上点击“需关注”实际命中首次接入失败的一行。run/screen-component/component-{1366,390}.png 是无滚动的默认视口，首屏显示 SSH 已验证、实际发现文件、原服务保留及回原中心和恢复入口。点击链接还可打开系统维护的中心备份与恢复。旧服务器已记录的退出 41 概括照原文显示，其他环境失败不宣称已发现组件。分步诊断与认证复核可展开。此库副本的 retained.json 记录首次凭据已可删除、原 Task 与信任行（含首次时间和版本）保全、当前引用凭据仍然存在。删除仍被引用的凭据，现有凭据端点返回 500 INTERNAL_ERROR；该凭据 CRUD 结果交 PM 后段。run/screen-eligibility/catalog.json 记录当前可用默认资产与清单、详情及运维深链读取资格失败后显式重读（只在该浏览器对第一次 GET 注入网络失败）。
* PM 复跑从本树构建生产内嵌包，放到 w16/combined-6821/final-controller。令 W=/work/xui/.local/pm16-2374/w16，R=$W/combined-6821/run；各次使用**全新空目录名**及空闲 loopback 端口。克隆执行 `LOGIN_KEY="$W/login" bash "$R/start-proof.sh" "$R/pm-fresh-clone" 42471`；两宽筛选执行 `bash "$R/copy-proof.sh" "$R/pm-fresh-filter" "$W/controller.db" 42472 filter`；组件回访与凭据测试执行 `bash "$R/copy-proof.sh" "$R/pm-fresh-component" "$W/verify/controller.db" 42473 retained`；资格重读与版本核对同筛选命令，替换新输出目录、空闲端口与末参数 eligibility。脚本只改各自产生的副本并在退出时停止中心。PM 独验应另用独立数据。复跑本身不需要接触用户实例或 .6/.7。
* 区间到界：产品和可复跑材料交直属 PM；真实历史授权离线与回原中心由 PM16 按已调度 A/B、配对密钥及现场唯一写者安排独验。Worker 此库只有失败接入与检查受阻节点，无可信历史受管对象。此项与产品总验收待 PM 读回，不由模拟资格或未监听端口代证。如 PM 独验有反证，沿同一 #2377 对该入口返修。

## PM 独立验收与接续

PM 以旧生产库副本升级后，首次认证失败节点的「移除登记」返回 200，重开后从清单消失，原任务、两条日志和主机信任逐行一致。独立另一节点保存额度 704923 字节，远端同步失败；移除时返回 409 并在确认框说明「节点仍有节点额度策略」。两宽下从「需关注」均能找到失败行。公共行操作入口为 web/src/components/TableOperationActions.tsx，头部/正文/底栏见原 NodeFormModal，#2380 的克隆弹窗沿用同一组件。PM 以正式合入版确认清单仅一个克隆入口，来自当前行时已选择对应源。

PM 在 06fde319 实际运行两个独立生产中心。A 首次接入原 Task 1a31681bc62389001051937c6e20a92e 成功，已验证新的公钥登录与恢复，SSH 密码认证关闭。VMM 确认来宾已关机后，1440px 和 390px 均从 A 的原节点打开运维深链、运行确认和原任务。按同一临时盘重启后，B 以自己的身份首次认证成功，原 Task d38411f7e370d9aac9a7e50692b25348 在空机检查命中 xray.service (loaded)，B 只有连接办理入口。检查前后 xray、xnode-agent 的 PID、启动时刻和两个配置摘要一致。回 A 的原任务、Node、凭据与主机信任一致。两中心停止后现场交还主管，VMM 还场由主管负责。

最终产品 b9ce5044 与 main d7563f32 组合为 00833c97。PM 用新构建中禁止向外建立连接的 Controller 打开 B 的原任务库副本，两种视口滚动位置均为零。原组件原因在 1440×900 的 y=364、390×844 的 y=413，恢复入口分别在 y=405、522，实际可打开系统维护；任务分步诊断默认收起。三份共享组件回归均由 PM 运行通过，保留未决写入、目标隔离与不盲重发。PM 独立浏览器及安全字段证据在 /work/xui/.local/pm16-2374/ 下 pm-ab74、field-centers、final-first，Worker 复跑入口见上节。用户现场原图仅保留原受限入口。

凭据新增、选择、安全读取、编辑、受引用与无引用删除及其余公共模板覆盖由 [#2374](https://github.com/wcyws/xui/issues/2374) 接续。首段修正了凭据标题与布局，原有引用删除 500 的基线仍供下一段处理。
