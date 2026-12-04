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
