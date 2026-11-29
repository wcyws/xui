# 第一次输入 IP 和密码后以同一节点回访

[#2322](https://github.com/wcyws/xui/issues/2322) 是 [#2318](https://github.com/wcyws/xui/issues/2318) 的第二个独立结果。PM00-2318 正式集成，W00-2322 直属该 PM，延续已合 main `85f8061c` 的 Compose、main 探针界面和 .38 双核。Worker 使用 Astra/high，原因是已知主机信任、首次密钥存续与远端 sshd 有同一项真实恢复约束。PM 独占 NAS 与获授来宾；Worker 只在自己的 detached 工作树和隔离开发环境执行。原 #2320 已关闭。

## 一次接入与已存密钥

正常节点页面提供首接入口。用户只填受支持的 Debian 节点 IP 和具有安装权限的登录密码，使用现有管理约定的 root 与标准端口 22，清楚显示目标和影响；按钮一次发起。保留既有分步/管理入口，回访用同一 Node。已有 Node/主机信任变更必须停止在原 trust/CAS 确认边界；不得把一次新记录当可信旁路或把密码交给不同主机。部分成功如实保留同一 Node/Task、标明实际阶段，不能盲重放远端变更。首次并发/重复点击不得为同一目标另造管理身份。不要公开原口令、生成私钥、加密 secret 或认证请求日志。

复用 NodeOnboarding/已适配 3x-ui 的 NodeFormModal、真实同库 Node/Credential 与 SecretCodec、SSHTransport 对端信任和关闭连接、BootstrapService 的标准远端环境准备和必要的旧状态保护。按现有初接产品合同核新空节点默认管理环境；已有受管核心与环境保全，不默认下发业务配置。中心生成并持久保存本次 Node 的 SSH 密钥，使用原认证准备正常远端，打开新的实际 SSH 连接验证已存密钥并核管理恢复路径；确认 sshd 配置有效，方可收紧密码，并从另一个独立会话观察真正生效。失败分清密钥可用、禁用密码生效、管理环境实际状态，避免锁死。不得依赖管理员另建 Credential、手动测试 SSH 或点初始化；手动 DD/TCP 不运行。新浏览器/同 data 中心重开仍按同一 Node、原密钥连接，编辑身份等下段仍归 PM。

技术选择依当前 [产品合同](../../../core/PRODUCT.md#controller-运行与交付裁决) 与 [PM 原位研究](../README.md#管理员流程的现有实现与接线点)。1Panel `e7ef3574` 的主机编辑/SSH 配置与上游 `f179365b` 的 agent/utils/ssh/passwordless.go 已有“试现有钥→安装公钥→重新建连”的实际顺序。复用适用单元和出处，XUI 的 per-Node codec/主机信任与原身份是权威。缺少底层能力时据已证实际依赖补齐，遇影响业务选择且参考与原约束不能解决时沿原 PM 上报，不照搬 1Panel 全局 HOME 密钥、共享 known_hosts 或 sshd 重启行为。不能将旧 .7、.5 身份或管理员基础凭据送入 UI。

## 单写与验收

允许根在 internal/controller/{app,httpapi,nodes,credentials,sshtransport,bootstrap,store/nodes,store/credentials} 内本结果直接 caller/provider；web/src/features/nodes、web/src/pages/NodesPage.tsx、web/src/api 内直接 DTO/调用，必要的同页面 CSS、对应最小正常入口验证与本任务文件。若确认需新增直接存储迁移、其他产品接口或变更合同，列准确路径/用途给 PM 原位调整。不得扩到其它无关 UI 或工具。任务入口记录真正采用的源码、最小命令及结果。PM 使用独立输入、新测试管理身份、隔离正常 Debian 管理环境、可实际使用的另一路恢复以及已验 Compose，从正常页面首次接入与新浏览器回访，核同 Node、标准环境、新钥真实两次会话及口令登录结果。保留旧环境、带版本/身份的错误、真实字段和还场。无批准的未完成实现债。

本任 Worker 限到该接入闭环的实现及可复验材料，或发现真实首接/信任/环境恢复冲突时反馈 PM。首个真实接入即 checkpoint，部署/认证区间扩张前反思，先不涉接点后的编辑、备份或 DD/TCP。PM 的本任按主管 5970 至首次可交清的真实两次登录且口令关闭、或较早的恢复/权限/身份冲突，届时沿直属链报续任依据并落实接续。

## 空 Debian 首接预设与操作

直属链决定 5975 固定新空 Debian 12/13 的管理预设。中心显式传 Xray 26.11.9、Node v0.1.7-pm07.3 和 `127.0.0.1:10085` 给 BuildBootstrapPlan。新预设只用于本页一次接入，通用 Agent 的地址仍由其配置提供。原入口保有单独选择 Xray、sing-box 和版本的能力。3x-ui 的模板同样显式配置了自己的回环管理地址与端口。XUI 使用本项目已验证的配对。[项目目录](../../../../internal/contracts/coreversions/versions.json) · [3x-ui 固定模板](https://github.com/MHSanaei/3x-ui/blob/2730e4d071ae7d05225d44930463fccfa89b630e/internal/web/service/config.json)

1. 从中心「节点工作区」点「接入 Debian 节点」，填写 IP 和当前 root 密码。核对弹窗列出的端口、安装版本及关闭密码登录的影响，再点「配置密钥并接入」。
2. 页面保存原节点和任务标识，自动读取原任务的密码登录、密钥、管理环境、恢复与密码策略结果。管理组件安装走已有 Bootstrap 的资产校验、旧状态保护和健康回执。遇已有节点时从节点列表管理原身份，主机键变化仍用该节点原有的测试、指纹确认和独立再测试。
3. 成功后重开浏览器，或以原配对 data 重建中心，从节点列表进入同一 Node 的管理操作即可使用已保存的密钥。现场验收由 PM 从独立客户端另验旧密码认证被拒以及原可用恢复途径。部分结果或中断保留原任务；重提同一目标可读回该任务。

接线由本树已适配的 3x-ui NodeFormModal、Node/Credential/Task creator 与同库事务、AES-GCM SecretCodec、SSHTransport 的 Dialer/VerifyHostKey、Bootstrap 的 ExecutePlan/VerifyBootstrap 及既有任务事件组成。每次接入生成独立 Ed25519 密钥，初始密码只用于该任务的原连接。采用 1Panel 安装公钥后用新 SSH 客户端复核的调用顺序；其默认 HOME 密钥与独立 ssh-copy-id 客户端无法携带 XUI 原 Node 信任版本，因此实际建连、身份保存和指纹核对直接复用 XUI。收紧密码前保有原 root 会话，节点上为本次新建的 sshd 配置安排定时回滚，语法与目标连接条件生效配置通过后 reload；从第二次新密钥握手读到服务端认证方法并执行确认后解除回滚。[1Panel 主机交互](https://github.com/1Panel-dev/1Panel/blob/e7ef35740ccd5ea026e091ee15168a2ba35ab923/frontend/src/views/terminal/host/operate/index.vue) · [1Panel 免密接入](https://github.com/1Panel-dev/1Panel/blob/f179365b812f7c9de96bbf4c3ee5a1cffdf5afea/agent/utils/ssh/passwordless.go) · [3x-ui 节点弹窗](https://github.com/MHSanaei/3x-ui/blob/2730e4d071ae7d05225d44930463fccfa89b630e/frontend/src/pages/nodes/NodeFormModal.tsx)

## 在已有节点继续关闭 SSH 密码登录

原节点已完成管理安装、已验证本节点密钥，首次接入的密码策略与恢复均明确为 restored 时，管理员可以从该节点正常管理页查看原结果并明确选择继续关闭密码登录。页面显示目标和影响。打开页面、测试 SSH、保存节点字段或再次提交首接都保持原语义。成功的空机首接仍自动完成全部步骤。

操作沿同一 Node、原 Credential 和受信端点，由服务端核原 Task 及当前实际状态。重新取已存钥建立独立连接，核对恢复会话和策略现状，仅执行尚缺的密码收紧阶段。重载时等目标 SSH 监听实际恢复再独立建连验证；继续沿既有恢复定时器、确认和还原语义。原失败和配对保留，新操作用可回看的结果关联原 Task；并发点击不重复执行。主机或管理身份已变、旧结果未知时显示实情并保留原信任确认。复用现有任务、连接及结果展示。开发侧交原入口、可复核的成功和恢复证据，PM 另从观察到 restored 的原节点经此入口核新密钥、已知正确口令的真实拒绝及同节点回访。本任接点为这一结果；编辑 IP/端口/密码与下载失败的同节点恢复继续由同一 PM 沿 #2318 衔接。

## Worker 复验与 PM 接续

本任恢复时核对 5975、5978、5979 与 detached 基线 `c54e16fe`。5979 将现场与终验交还同一直属 PM，原 Worker 继续单写。5978 的独立 SSH 会话、原工作树的生产 caller 和首次失败回执仍可在本树复核。本次续任到同一任务的信任冲突检查、两字段入口回读和固定源码交回。下一接续点是 PM00-2318 用其独立管理身份从原 Compose 页面在获授空 Debian 独验。

- 在仓库根执行 `go test -mod=readonly -count=1 ./internal/controller/{sshtransport,bootstrap,httpapi/bootstrap,httpapi,app,nodes}`。HTTP 并发首接取得同一 Node、Credential、Task，重开后原加密密钥仍可解析；原端点改址且信任待确认时，新旧地址均收到带原节点与版本的 409。SSH 协议测试实得一次密码和两次独立密钥认证，变更主机键后，在提交密码之前返回原信任版本与观察指纹，原会话也停止执行后续命令。
- 执行 `npm --prefix web ci`、`npm --prefix web run build`、`node web/tests/NodesPage.component.test.mjs` 可复核前端和原分步入口。Worker 用生产嵌入页面两次启动中心、分别使用新浏览器配置。对开发用文档地址的一次提交在 SSH 连接阶段失败，管理环境待执行、密码策略保留；第二次启动读回原 Node `0a0b4b690bfe456f38120c3fc5089c76` 和 Task `9361d77eb822fd6183065f497ddba5b9`。本次浏览器逐项记录在 `.local/2322/browser/final-result.log`。
- 隔离 OpenSSH 的实测记录在 `.local/2322/native-chroot-result.log`。原密码和密钥均成功；应用本次 drop-in 并重载后，另开连接密钥成功，密码被拒且服务端只提供公钥。运行本次恢复脚本后，旧密码与密钥均再次成功。开发环境 PID 1 是 supervisord，本项用独立 sshd 的 SIGHUP 执行重载。生产 Debian 的 systemd 计时器、管理组件下载安装与健康回执由 PM 现场独验。
- PM 先核准目标为空 Debian、独立恢复入口可用。自 `/nodes` 一次提交后，保留页面给出的 Node ID、Task ID 和各阶段结果，核安装版本、回环管理地址及既有 Bootstrap 回执。从独立客户端检验旧密码被拒，以相同 data 重开中心和浏览器，再从同一节点「管理」的「测试 SSH 连接」核实原密钥可用。遇主机键变化时，使用原节点的指纹与版本确认流程。现场遇部分失败时按原任务记录已完成项、失败阶段和恢复状态。

### 从还原结果继续操作与复验

在 `/nodes` 打开原节点的「管理节点」。页面从中心按 Node ID 读原接入任务、最近一次继续操作及其结果。原结果为管理安装成功、独立密钥已验证、口令与恢复均为 `restored` 时，页面显示目标和「继续关闭 SSH 密码登录」。按一次即可。关闭页面后从同一节点重新打开，仍能查看原失败和关联的新任务。再次对同一份结果点击会读回同一个新任务。管理组件下载失败沿原任务保留。

服务端在当前受信端点用已存钥开恢复会话，核有效 sshd 设置、当前管理服务和原 Bootstrap 的 Node/Task/Plan 标记，再开独立密钥会话执行收紧。收紧脚本记录 ssh.service 主进程在本次 `SSH_CONNECTION` 端口的监听 socket inode，重载后在原会话有界等待新的监听，随后中心独立建连、检查认证方式并执行远端确认。原会话和原定时回滚一直保留到确认。认证或指纹冲突走原失败与恢复结果。新首接回执保存端点、Credential ID、主机和登录公钥指纹；5984 的旧回执用原安装标记、当前确认的端点及实时密钥认证核对。旧回执未记历史指纹，无法从历史记录单独还原这两个指纹。改别名不改变配对。

- 仓库测试可执行 `go test -mod=readonly -count=1 -run 'TestPasswordPolicyOriginalReceiptAndConcurrentAdmission' ./internal/controller/app`，覆盖真实 HTTP 接受、未知结果、信任待确认、改别名、并发重复及原任务保全。前端回归运行 `node web/tests/NodesPage.component.test.mjs`。
- 该 Worker 树保留独立开发夹具 `.local/2322/continue/check.sh`，使用此树编译的生产 Controller 与 SPA。在本开发机从仓库根导出派工指定的五个 Git 环境变量后，执行 `sudo -n --preserve-env=GIT_CONFIG_COUNT,GIT_CONFIG_KEY_0,GIT_CONFIG_VALUE_0,GIT_CONFIG_KEY_1,GIT_CONFIG_VALUE_1 unshare -n -- bash .local/2322/continue/check.sh`。恢复对照另外导出 `FIXTURE_OUTCOME=restore`，将其加入同一命令的环境变量保留列表。夹具只在临时网络命名空间和 chroot 使用合成身份，退出清理数据库与密钥。真实浏览器经生产路由打开改名后的原节点，信任版本 7，原失败任务不变。中间 TCP 转接已接通而后端监听短暂消失，由夹具独立读到 EOF。成功操作后独立客户端用已知原密码被拒，原密钥可登录；远端确认命令注入失败后，恢复脚本移除本次 drop-in，已知密码和原钥均可登录。对应结果为 `.local/2322/continue/final-success.log` 与 `.local/2322/continue/final-restored.log`。
- 真实 OpenSSH 执行认证与脚本，夹具适配 systemd 命令、服务就绪及计时器状态，并将该网络命名空间的实际监听表和 sshd 自身 socket FD 映射到隔离根。原安装标记与已管状态是合成前置数据。正式 Debian 的 systemd、安装状态及现场端点由 PM 独验。

本次工作区间经 5989、5993 接回，冻结文档源 `56c30d2f` 已集成为 `a6a6e7ff`。5995 的中心 TCP 拒绝对照仅能区分直连失败；随后按原链给出的中间转接事实，使用目标侧监听进行验证。原 Task 绑定、已验证的恢复会话及管理页共用同一结果，Worker 续任至已知恢复节点的成功/恢复对照和固定源码交回。下一接续点为 PM00-2318 在原现场已知状态的管理页独验此操作，再按 #2318 安排后续事项。
