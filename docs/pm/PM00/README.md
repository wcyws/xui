# PM00 — Controller Platform, Store Core & Task Runtime

## 当前任务 · 绿联单文件升级及同版用户流程 #2389

绿联独立项目已从公开 alpha.3 建库，保留整个 `./data` 和原密钥升级至内部候选 `99453ba8`。该候选有 1440 和 390 两宽七项、11 个一级页的现场记录，其中总览的汇总不可用提示和普通命令的目标显示已交 PM16 修正。修正后的固定产品源 `8039f404` 已编成候选，在同一绿联项目沿用整目录和密钥后，两宽均可识别汇总不可用并在命令确认时核准目标。两宽还分别完成了失败登记的更正重试与移除、凭据与用户表单的保存回访，核过 11 个一级页和代表弹窗。桌面和手机各自从同一保存源克隆到独立新目标，在中心修改并重开草稿，显式下发后核对了运行修订与实际监听。公开发行、绿联公源冷装及升级、独立 Docker 默认安装与另一设备浏览器回访、现场归还由本任务接续。[两套新目标的接入、下发及运行确认](https://github.com/wcyws/xui/issues/2389#issuecomment-7430664203) · [两宽实办及历史对象的实测范围](https://github.com/wcyws/xui/issues/2389#issuecomment-7430416786) · [本版同库实测与两成员摘要](https://github.com/wcyws/xui/issues/2389#issuecomment-7430330724) · [发行跟踪](https://github.com/wcyws/xui/issues/2389) · [界面修正](https://github.com/wcyws/xui/issues/2394) · [管理员首装或升级](CONTROLLER_DEPLOYMENT.md#020-alpha4-首装或从-alpha3-升级)

[W00-2391 的安装输入](workers/alpha4-compose-2391.md)已验收归档。最终成品编译、现场验证和公开字节由 PM00 独立核对。

## 已交付 · 全站中文中心单文件安装与发行 #2357

公开版本 0.2.0-alpha.3 已在绿联官方 Docker 空项目导入单份中文 YAML 实装。另一台 LAN 设备直访节点页；沿用原 `./data` 重建后，在新浏览器重开原任务，并以保存的连接资料在同一台真实节点执行了第二条命令。此前的内部候选为 `ec78d87e`，旧 alpha.2 仍可下载。[下载 YAML](https://github.com/wcyws/xui/releases/download/0.2.0-alpha.3/docker-compose.yaml) · [安装与改址](CONTROLLER_DEPLOYMENT.md#绿联-nas-单文件安装) · [最终同版实证](https://github.com/wcyws/xui/issues/2357#issuecomment-7367240156)

xnode-1 保留原受管身份。该机通过 DD 续行恢复，原中心已退出；PM 在独立串口和原管理钥均实登后，以现有来宾 SSH 策略脚本关闭密码登录。新连接仅提供公钥认证，原钥可用，原 Node、安装 Task、计划及试用保持。原中心页面处理 DD 来源的后续由公共节点工作区跟进。[原 DD 合同](https://github.com/wcyws/xui/issues/2184) · [节点工作区后续](https://github.com/wcyws/xui/issues/2342#issuecomment-7339287452)

## 已发行 · 0.2.0-alpha.2 单文件安装 #2339

绿联 UGOS Docker 导入 `docker-compose.yaml`，自动从同一 GitHub Release 取预编译 Linux/amd64 运行包并装配本机 `xui` 镜像。中心用 `vnet` 的独立地址提供 HTTP 80，容器 DNS 为 `10.1.2.3`。NAS 地址与 MAC 共用地址尾号。整目录 `./data` 持久化。[本轮任务](https://github.com/wcyws/xui/issues/2339) · [安装步骤](CONTROLLER_DEPLOYMENT.md#绿联-nas-单文件安装)

运行包沿用 alpha.1 的官方 Alpine、生产程序、内嵌 SPA 和核心工具，将已校验的初装脚本放在 `/usr/local/bin/xui-start`。已有库时，初装入口要求配对密钥。绿联实际安装、跨容器数据回访和还场证据见 alpha.1 的交付记录。[alpha.1 交付记录](https://github.com/wcyws/xui/issues/2337#issuecomment-7311554470) · [#2318 初装入口](workers/macvlan-compose.md)

## 已验收 · 固定 Compose 中文中心 #2318

主仓的 [v4 完整 Compose 工程](https://github.com/wcyws/xui/releases/tag/pm00-2318-compose-v4)含 #2250 命令模板、#2335 主仓发行解析及 #2331 首接准备、DD 配对。该工程继续供源码构建和已有试用回溯。下载、校验、构建、中心地址和恢复步骤见[部署说明](CONTROLLER_DEPLOYMENT.md#从源码构建-macvlan-中心)。

上一版 v3 的完整 Compose 工程中，四份官方核心归档和 Go 模块输入已配齐。PM 用该工程在 NAS 官方 Docker 上完成默认构建，独立 LAN 浏览器直访容器 80 端口，在「系统维护」保存快捷命令。换容器后，新浏览器通过原项目 data 和配钥读回同一条命令。同一中心从简中页面通过一次 IP/密码接入空 Debian 12.15，自动安装 Xray 26.11.9 与节点组件 .3，验专钥并关闭密码登录。再次替换中心后，新浏览器留空密码，从原节点成功执行 SSH 测试。部署说明还提供节点认证编辑、备份恢复、手动整盘重装和客户端下载入口。[完整工程](https://github.com/wcyws/xui/releases/tag/pm00-2318-compose-v3) · [部署说明](CONTROLLER_DEPLOYMENT.md#从源码构建-macvlan-中心) · [构建及回访](https://github.com/wcyws/xui/issues/2318#issuecomment-7297967669)

发行工程 v1 将两份可从公开 Git 源重建的 Go 模块交给普通 Compose 构建。当时 NAS 已完成生产 Go 编译；后续 v3、v4 完整工程已配齐四份官方原档。原程序、两种网络配置和整套管理员流程沿用 #2318。[固定工程配套及分项结果](CONTROLLER_DEPLOYMENT.md#含固定-go-模块输入的工程-v1)

PM00 直属 SUPERVISOR，是从双核源码到管理员实际操作的集成人。管理员从固定项目 build，设 LAN 地址和时区，在另一台 LAN 设备打开容器 IP 的 80 端口。在页面首次输入节点 IP 和密码，中心验证新的管理密钥；以后通过同一节点回访，编辑地址、端口或密码，并从中文 UI 手动运行 DD、按线路预览和应用 TCP、导出备份及预检恢复。双核心的配置、实际下发、代理与来源修订均随整套中心验收。[主任务](https://github.com/wcyws/xui/issues/2318) · [用户原话](../../archive/2026-11-21_USER_RESUME_AUTONOMY.md#11-月-29-日上午的部署接入与持久化)

固定 Compose 与持久化已合入 [PR #2321](https://github.com/wcyws/xui/pull/2321)。源自 .38 的双核与 main 的 Dashboard、探针界面在 `bbb397e3` 合成。PM 在两代 NAS 容器与独立 LAN 浏览器核过同一数据、节点凭据与真实 SSH。原首段 Worker 已验收归档。[构建与重建实证](workers/macvlan-compose.md)

在第二份配对中，空 Debian 12 完成 Xray 26.11.9 与节点组件 v0.1.7-pm07.3 的安装。原接入在 SSH 重新监听前连接遭拒，原 Task `835ed836` 记录密码策略 restored。管理员后来单独继续收紧，`953240e9` 通过新连接确认原专用钥可用，独立客户端用先前有效的密码只得到公钥方式。容器重建及新浏览器免输入回访已实测。编辑认证在固定版本 `4829475c` 验证了同一 Debian 更改 IP/端口、明确确认变更指纹、原钥读回及改回原端点后的回访。[首次接入和显式收紧](https://github.com/wcyws/xui/issues/2322#issuecomment-7250362106) · [编辑与回访](https://github.com/wcyws/xui/issues/2324#issuecomment-7250595532)

第一份配对保留了两类下载失败。旧 Task `ea229c4a` 缺少接入时的原凭据 ID 和公钥指纹，管理页可回看详情、编辑和复核，继续安装实际返回 409，无 SSH 或新 Task。另一个新 Node `332c3564` 的首接 `112d2f7d` 在同一事务保存了原绑定，随后真实下载失败。管理员核对两种认证后另点继续，`068f7628` 沿原计划和原专用钥完成目标自下载、校验、安装、新 SSH 验钥、收紧及免输回访。两项现场使用固定 `b0860eee` 的测试镜像和临时 LAN 映射。[旧失败](https://github.com/wcyws/xui/issues/2326#issuecomment-7251114235) · [新操作与还场](https://github.com/wcyws/xui/issues/2326#issuecomment-7251235813)

固定 `3aefe541` 已在正常 System 从有节点/成员的源中心下载 9,060 B，使用外部原配钥在同版独立空中心选回同一文件。只读预检通过，一次明确恢复的原 Task `691ffff7620609bb0b46d80ba31f16b6` 安装了时间点中心库，最终为 `failed/partial`。新会话的三个页面读回原 Node、v2 草稿和启用绑定，原 ECDSA 信任与节点公钥吻合。节点 SSH 可达，但没有管理库，补账 `unknown`；成员资格停在 `eligibility`，无逐节点执行回执。[同文件、原 Task 与恢复后读回](https://github.com/wcyws/xui/issues/2318#issuecomment-7266977210)

已有账的 NAS 项目缺配钥时，生产 Compose 入口提示恢复 `/data/controller-key.b64` 并以 1 退出，原库和两份恢复历史文件逐字节保存。隔离三个登记后，在同一容器放回正确原钥，新简中浏览器读回原三节点、启用成员、累计及水位 32,924／49,612 B、v3 与最近应用修订 `d5631c83`，以及原下发的 6 条日志和原部分恢复的空日志。停机库逐行核对了五笔贡献及原 10 个任务／31 条日志。镜像沿用固定程序和已核 Alpine 运行层。[部署操作与分版实证](https://github.com/wcyws/xui/issues/2318#issuecomment-7271519650)

同一有账节点的真实 SSH 端口变更后，简中编辑保留原 Node 和凭据。独立核实主机指纹、确认新端点后，原专钥登录成功，密码连接返回对端未提供。新浏览器免输回访读回同一节点、五笔原账的水位、v3 和两份原任务。SSH 监听及登记恢复到 22，两处试用均已复核。[分项认证、取版和还场](https://github.com/wcyws/xui/issues/2318#issuecomment-7272124463)

固定程序在另一个已受管的 Xray 配对上正常导出 40,635 B，并从同一文件恢复到独立空中心。启动中心前已隔离三个登记，浏览器经 Unix 套接字转发到中心回环，唯一可达的是 `332c3564` 的工作副本。原 Task `6373ad001de61cd9e31a930dc34fdd51` 已安装中心库。该节点的累计、中心原账与水位均为 18,238／24,806 B，F11 完成、增量为零。F12 核准原绑定成员，节点已保存并完成执行。另两条登记的贡献为 unknown，整项为 failed/partial。新会话读回启用绑定、v3 与运行修订 `e442b1bf`。现场已归还。[三登记的端点与恢复回执](https://github.com/wcyws/xui/issues/2318#issuecomment-7267206857)

固定程序的「系统维护 → 节点备份与恢复」已从原 Node `332c3564` 的独立副本预检 40,373,242 B 的原自治包。页面提交的文件、中心暂存和节点收件的 SHA-256 均为 `e857a633…`。节点实际执行预检并清理临时文件，返回兼容，包内修订 `21a9a186`、1 个成员。管理员取消后，原 8 个 Task、25 条日志、启用绑定、运行修订 `e442b1bf` 和成员原账及水位 18,238／24,806 B 保持。实际节点导入见下方同机恢复记录。DD 最终包仍待验证。[节点预检步骤和取版](https://github.com/wcyws/xui/issues/2318#issuecomment-7267382530)

首库 System 有三份独立记录。10,266 B 同文件预检后取消，包内来源与构建源码有差异。10,267 B 来源核准后明确恢复一次，`c001176e` 已装库，终态 failed/partial，两节点贡献 unknown。默认 Compose 从 `3ca844e6` 构建后下载 11,169 B 并选回同一文件预检，来源修订、库摘要及两行密文验证均吻合。[预检取消](https://github.com/wcyws/xui/issues/2318#issuecomment-7250737939) · [明确恢复](https://github.com/wcyws/xui/issues/2318#issuecomment-7250856952) · [默认 Compose 预检](https://github.com/wcyws/xui/issues/2318#issuecomment-7251043832)

同节点恢复与 Compose 来源修订在 `0bd6ee2f` 集成。[部署说明](CONTROLLER_DEPLOYMENT.md#从源码构建-macvlan-中心)给出固定源码取得和管理页操作。手动 TCP 已在固定 `6ce9aff4` 的两台节点上逐端验证应用、按原 Task 恢复和还场；`5e3ff143` 的内嵌页面已核同节点中文纠正提示及零写、八个原任务的类别和阶段、payload 和日志。四端实证与开发缺键失败见[线路调优合同](workers/tcp-route-tuning.md#固定实现的独验与界面返修)。[唯一 PR](https://github.com/wcyws/xui/pull/2329)承接产品集成。正常 Nodes 首接在 Debian 12.15 自动安装缺失的系统总线，成功读取已加载的单元。管理安装在发行解析阶段停止；该节点保存草稿成功，显式 Push 任务在上传阶段失败，运行修订为空。[首接、保存与下发实证](https://github.com/wcyws/xui/issues/2318#issuecomment-7255940796) 在较早已安装的 Xray 节点上，运行总览读取了同一已应用修订，管理已就绪，手动代理检查因运行状态未获确认而失败。同修订的官方客户端在节点回环经 VLESS 上传 8,192 B、收到 12,288 B，独立接收端与节点计量均已核对。[中心检查与同机实际收发](https://github.com/wcyws/xui/issues/2318#issuecomment-7256120817) 在另一个可还原副本中，管理员从入站基础设置保存可路由的业务监听，再单独下发。新修订实际运行且成员获准，中心从运行总览连到该入站；节点因固定 HTTPS 目标的现场 DNS 地址命中 Xray 默认规则而阻止出站。相同修订从中心网络到独立隔离接收端实际收发成功，节点成员累计与中心水位一致。[正常保存、应用及两段网络实测](https://github.com/wcyws/xui/issues/2318#issuecomment-7256317355) 手动 DD 的[首接配对合同](workers/first-contact-dd.md)和[实施任务 #2330](https://github.com/wcyws/xui/issues/2330)覆盖当前 Xray 26.11.9／v0.1.7-pm07.3 的正常选择、回看、生产准入和完整包匹配。本配对的整盘恢复、整套导入导出和双稳定各自运行修订与中心代理，继续由本岗沿 [#2318](https://github.com/wcyws/xui/issues/2318) 独验。

固定成品的手动 TCP 直连页面已对照两组实际线路。两次估算均触及缓冲下限，当前节点可用的 CUBIC 产生相同九值，均止于预览。已独立核回该机的关机快照恢复、原九值及文件状态。从第二次原应用任务恢复非空专用文件仍待两种确实不同的可应用设置。[实测与边界](https://github.com/wcyws/xui/issues/2318#issuecomment-7271181567)

固定 `3aefe541` 的生产中心在 NAS 官方 Docker 的 macvlan 地址运行。管理员在同一物理 NAS 的独立 Debian 12.15 来宾中用 Chrome 153 直接打开容器 80 端口，两个简中页面返回 200。在「系统维护」保存「查看系统盘可用空间」快捷命令；替换容器并沿用项目 `./data:/data`、原库和配对钥后，新浏览器从列表和编辑框读回同一记录与命令。此前 devbox 和中心使用同一 NAS 的两个 macvlan 容器，也已实测两页直访。两次中心均由本版程序与已核官方 Alpine/客户端层另行构建；该次未运行默认 Dockerfile。固定 v3 默认构建及回访见本节开头。[独立来宾、保存与重建回访](https://github.com/wcyws/xui/issues/2318#issuecomment-7266582314) · [固定源码与先前两容器实证](https://github.com/wcyws/xui/issues/2318#issuecomment-7256629118)

固定中心的「客户端」页已从原 Push 对应的已应用修订 `e442b1bf` 下载 Xray JSON。另一独立 LAN 来宾运行官方 Xray 26.11.9，经实际入站向受控接收端上传 8,192 B、下载 12,288 B，两端正文一致。两来宾同属一台物理 NAS。原成员的节点累计、中心原账和贡献水位均从 9,875／12,403 增至 18,238／24,806 B。导出时运行观测为 `unknown`；中心固定目标仍按早一次探针的失败结果记录。[两来宾套接字、正文、计量及还场](https://github.com/wcyws/xui/issues/2318#issuecomment-7256826803)

在相同程序的独立工作库，简中「内核配置」将原有效成员绑定的入站保存为 sing-box 1.14.6，v3 到 v4。同库同钥重开后，官方草稿校验通过，编译结果保有同一成员，最近应用仍为 Xray `e442b1bf`。可恢复来宾上虽已安装官方 1.14.6，其实际运行配对是管理 .18 与 1.14.4。现有中心登记与该来宾的活动 Node ID 不同。固定 v3 后续已在原 Node `408aef8b` 完成 .24／1.14.6 生产初始化。该节点在草稿补入实际回环 API 后已应用修订 `30d7d530`，同修订客户端下载、实际双向收发和分节点入账均已核对；固定 HTTPS 检查超时。[保存、重开与实际身份](https://github.com/wcyws/xui/issues/2318#issuecomment-7257045371) · [生产初始化](https://github.com/wcyws/xui/issues/2318#issuecomment-7299141755) · [同修订下发、下载与计量](https://github.com/wcyws/xui/issues/2318#issuecomment-7299337609)

同一程序从空中心在独立 Debian 12.15 建立了新 Node `408aef8b` 和专用密码凭据，真实 SSH 登录、命令与主机指纹一致。「初始化管理环境」的 sing-box 1.14.6 / .24 目录项在零跳现场显示“组件暂不可用”，未产生 Task。新节点保存自己的 v2、普通 VLESS 入站与启用成员绑定；同库同钥重开后再次 SSH 成功，成员和绑定读回一致，最近应用为空。同一停止根及配对库随后在 NAS macvlan 中心完成跨容器验证。独立 Debian 来宾的新 Chrome 从三页读回原 Node、草稿 v2 和启用绑定，用已存密码在原端点实际登录并执行命令，原 ECDSA 信任仍为 v1。[跨容器回访与两端套接字](https://github.com/wcyws/xui/issues/2318#issuecomment-7266778937) [新节点初始化入口与实证](https://github.com/wcyws/xui/issues/2318#issuecomment-7257306178)

在已通过首接配置专钥的受管配对中，固定程序真实替换了 NAS macvlan 中心。两代沿用同一 `/data`、原库与配对钥，启动中心前各自隔离另两登记。新 Chrome 从另一 LAN 容器直访新中心，在原 Node `332c3564` 留空密码测试 SSH。目标 sshd 在点击时新建的连接上接受了原专用公钥，命令返回 Linux 和 Debian 12。节点、凭据、ECDSA 信任 v1、绑定、v3 草稿、运行修订 `e442b1bf`、原任务及成员用量均已核回；现场已归还。[已存公钥回访与本次成品取得方式](https://github.com/wcyws/xui/issues/2318#issuecomment-7267598271)

固定程序的简中「节点」清单和「客户端」账本已用同一笔已应用 Xray 业务逐行核对。节点 `332c3564` 的累计入／出增加 8,504／16,670 B，按 `sum_in_out` 本周期增加 25,174 B。成员 `pm6121-member` 的周期、历史和该节点贡献分别增加上传 6,315 B、下载 10,355 B。两端正文实收 6,144／10,240 B。页面的计数更新时间、源更新时间和中心接收时间均有原始采样与账本记录。另两条登记前后显示「尚无已保存观察」。[两页实际读数、计量来源与采样时间](https://github.com/wcyws/xui/issues/2318#issuecomment-7267802440)

固定程序在原受管节点的独立工作副本上从「系统维护」明确恢复同一自治包一次。原 Task `7e79e96ceedacf5749003215ff4b9082` 和节点实际状态均为 complete。旧 Agent 与数据库退出，节点启动包内 Xray 修订 `21a9a186`，中心保留 v3、最近应用 `e442b1bf` 和原账。本机四类累计保全，首次启动配置包含当前允许的成员。恢复后，同修订客户端通过节点回环上传 7,168 B、下载 11,264 B。成员原账及该 Node 水位新增 7,339／11,379 B，到 25,577／36,185 B。[同机明确恢复、原 Task 和真实续账](https://github.com/wcyws/xui/issues/2318#issuecomment-7267952124)

恢复后的独立冷配对已在新浏览器按原 ID 回看成功及两条日志。管理员从同一 Node 下载了 40,373,658 B 的新自治包，包内原恢复关联、四类累计、成员 25,577／36,185 B 和实际修订均已核回。简中预检核过该文件的同一摘要、原节点与 1 个成员，取消后中心原四条贡献和 9 个任务／27 条日志均保持。[恢复后新包与同文件预检](https://github.com/wcyws/xui/issues/2318#issuecomment-7268087280)

使用原 40,635 B 中心包配较新的同一节点，简中 System 确认恢复后，原任务对唯一可达节点补入 7,339／11,379 B 并完成该成员的资格同步。新中心保有三条原历史与本次第四条，周期、历史累计及该节点水位为 25,577／36,185 B。另两登记各为 unknown，任务为 failed/partial。新浏览器按原 ID 回看，客户端页核对了源记录和中心接收时间。[原恢复任务的非零补账、资格与取版](https://github.com/wcyws/xui/issues/2318#issuecomment-7268226357)

恢复后的中心保存 v3、最近应用为 `e442b1bf`，节点实际运行 `21a9a186`。管理员在「部署应用」一次下发已保存配置，新任务 `4ef37ff8` 应用修订 `d5631c83`，实际 Xray 监听从回环切到草稿所存的 `172.30.218.8:24861`。新浏览器按原 ID 读回 6 条日志和同修订的已确认观察。节点实际成员、三项允许与 A/B 资格一致；原四条贡献、旧恢复任务及节点恢复关联已核回。[已保存 v3 的显式下发与取版](https://github.com/wcyws/xui/issues/2318#issuecomment-7268361444)

简中「客户端」在恢复后选择最近已应用的 `d5631c83`，实际预览并下载原成员的 549 B Xray JSON。冻结 v3、绑定、显式对外端点及预览／附件字节已核。导出页的本次运行观察为未知；新浏览器按原 Push ID 回看 6 条日志，原四笔贡献、10 个任务和 31 条日志逐行保全。[实际下载与本次运行窗口](https://github.com/wcyws/xui/issues/2318#issuecomment-7270473539)

恢复后下载的原 549 B 配置已由另一 LAN 来宾上的 Xray 26.11.9 实际使用。修订 `d5631c83` 的一次业务上传 7,168 B、下载 13,312 B，两端正文及进程连接均核实。节点页本周期增加 33,382 B，客户端页显示第五笔贡献，原成员上传／下载增加 7,347／13,427 B。两台来宾位于同一物理 NAS，前后运行确认窗均为 `window_invalid`。[两层计量及各自读取时点](https://github.com/wcyws/xui/issues/2318#issuecomment-7270718751)

### 管理员流程的现有实现与接线点

- **安装与回访。** 3x-ui `2730e4d0` 的根 Compose 把源码 build 与宿主持久目录放在同一项目；核到上游 `428dfe77` 时该文件逐字相同。XUI 复用自己的 Dockerfile、双核资产和生产 SPA；项目 data 同时持久数据库与解密文件。没有现成 macvlan 的宿主从父接口和 IPAM 建网络。已有网络的现场用同项目的 `compose.external.yaml` 选择原网络。原安装器的空目录保护和原 SecretCodec 跨容器继续使用。[首段实现](https://github.com/wcyws/xui/issues/2320) · [3x-ui Compose](https://github.com/MHSanaei/3x-ui/blob/2730e4d071ae7d05225d44930463fccfa89b630e/docker-compose.yml)
- **接入与编辑。** XUI 的分步节点弹窗已适配 3x-ui。一次接入另外复用现有 Credential、Node 和 Task writer，在同库事务存节点专用密钥，并通过原 Bootstrap 与主机信任管理连接。现有 NodeSSHTester 先关闭旧连接，再在真实对端执行三条只读命令；HostKey 确认已有端点与版本条件，Node 更新仅在管理端点或凭据变化时清连接。1Panel 固定版 `e7ef3574` 的终端主机编辑和连接测试分开，读取记住的认证；上游 `f179365b` 的 `ConfigurePasswordless` 已有已存钥优先、初始认证安装公钥、独立钥匙连接复验顺序。XUI 首接页只收 IP 和密码，沿同一 Node、已有 SecretCodec 与主机信任实现编辑和回访。1Panel 的宿主 HOME 密钥、系统 ssh-copy-id 与独立客户端信任不是中心的持久权威。远端关闭密码前需核实际新会话与恢复途径。[主机表单](https://github.com/1Panel-dev/1Panel/blob/e7ef35740ccd5ea026e091ee15168a2ba35ab923/frontend/src/views/terminal/host/operate/index.vue) · [免密设置实现](https://github.com/1Panel-dev/1Panel/blob/f179365b812f7c9de96bbf4c3ee5a1cffdf5afea/agent/utils/ssh/passwordless.go)
- **备份与恢复。** 3x-ui 的 BackupSQLite 从在线库生成一致备份；1Panel 的快照恢复页选择备份、目标和确认，后端核版本、节点类型并按任务回看。XUI 已有 System 下 ControllerRecoveryPanel 的下载、选文件、预检、明确恢复和原 Task 回读，直接接 PackageService/RecoveryService。中心 DB 恢复到所选时刻，当前目标提供原解密钥与 TLS/config；普通凭据不经单项明文导出。三次 System 操作按本页各自回执追溯，原钥位置见部署说明。[中心备份与恢复](CONTROLLER_DEPLOYMENT.md#正常页面备份与恢复) · [1Panel 恢复](https://github.com/1Panel-dev/1Panel/blob/e7ef35740ccd5ea026e091ee15168a2ba35ab923/agent/app/service/snapshot_recover.go)
- **手动高级工具。** PM 用浏览器实际选择 Omnitt V6 直连与中转并生成配置。直连输入电脑带宽/接收窗、线路 RTT/丢包、服务器带宽/内存/拥塞控制；中转需两跳与两端实际参数。预览明确估算与瓶颈，生成九项 sysctl、应用条件、变更前原值及回滚。旧 XUI network.tuning 只有固定 bbr/fq/tfo 三键。[#2328 线路调优合同](workers/tcp-route-tuning.md)覆盖直连、分段 TCP 中转与只调落地的 DNAT，按目标明确应用并依原 Task 恢复运行值和持久原态。DD 走独立选择与确认。参考网页的命令没有在节点执行。[Omnitt](https://omnitt.com/) · [原调优合同](../PM13/workers/network-tuning.md)

## 用户一键安装与简体中文中心 #2256

固定发行 `controller-2256-zh.1` 支持从空 Docker 宿主安装中文中心，在页面上添加自己的节点、初始化、保存草稿并下发。已按原 Task 校验独立 Node 的实际运行值。部署要求、可复制命令、正常操作步骤、截图和原始修订均见[用户部署说明](CONTROLLER_DEPLOYMENT.md#一键部署简体中文管理中心-2256)。[发布页](https://github.com/wcyws/xui/releases/tag/controller-2256-zh.1) · [任务 #2256](https://github.com/wcyws/xui/issues/2256)

## 已保存 Draft JSON/YAML 附属装配 #2243（保原#2237）

Integrating PM14-2243保#2237原caller-owned DB/transactor/draftRepository与Services.DraftExporter装配，仅原C02-F01薄recovery.NewDraftExportHandler接受精确path/空body和可选format=json或yaml；无query保原JSON。C27-F05一次WithTx→C01-F21.GetTx→完整JSON，YAML在原JSON后薄Node转换；不初始化或读取NodeClients，不改变C01-F02 supplied-tx或provider算法。成功固定JSON/YAML原bytes附件，错误仍C02-F03安全envelope，C02-F54 DD、当前105路由不新增。完整合同/六材料、原版本normal2与首P1/P2证明、完整R3判断/PM产品验收及唯一PR实际收口事实取 [唯一任务](../PM14/workers/draft-yaml-export.md)，永久平台ownership和原资源生命周期保持；原#2239 JSON导入装配保持。

## Controller Docker 部署 #2032

Integrating PM00-2032 已交可 save/load/run 的 `linux/amd64` Controller 镜像 `xui-controller:2033-b43c6f15`，原生产单程序/API/嵌入SPA/SQLite/加密凭据/共享出站SSH和Linux直接运行合同保持，永久ownership不变。PM独立正常LAN UI/API、外部Node SSH/System/两次固定apt、同整DB/key新容器/新browser回读与继续控制、旧Task/log不重放、key/TLS拒绝及原key恢复和SIGTERMexit0已通过。实际版本、原件及[build/save/load/run说明](CONTROLLER_DEPLOYMENT.md)、[唯一合同与亲验](workers/controller-docker-deployment.md)是入口。实测LAN；普通-p/public/生产证书信任未实测，受限host runtime不成为产品部署平台要求；本轮完成后的用户手动root接续取任务正文。

## Controller 正常备份恢复 #2133

Integrating PM14-2133 负责同一产品 PR 的完整 System→包/预检/原 Task→DB-owning root→纯补账/F12 链；永久平台 owner 不变。`runController` 按代管理 caller-owned DB：旧服务真实结束后保一致原副本及当前 Task，关 DB 后直接 `storecore.RestoreControllerDB` 安装，再分别 Open/Migrate/Build。Start 真实 join C22/B/Dispatcher/proxy/HTTP-SSE/SSH，构造仅注入，无新队列或进程管理器。新 listener 失败纠正同 Task failed/unknown 并保 cause/原副本。

原 SecretCodec、目标 config/TLS 与嵌入 SPA 保持原输入；原 generic Task.Create 不改，只另设本次精确 receipt carry，旧 Task 不重放。HTTP success→succeeded 和九字段 DTO 保持。行为及当前独立验收/收口状态取 [PM14 唯一任务](../PM14/workers/controller-recovery.md)，操作取 [部署说明](CONTROLLER_DEPLOYMENT.md#正常页面备份与恢复)。

## 当前 Node 最近完整观察与正常详情 #2011

由 integrating PM09-2011 交付，永久领域 ownership 不变。原30秒polling复用共享SSH/CLI/Agent/parser，把实际目标完整五段与可空确认的原stdout和中心received_at保存同库node_observations（3007）。先完成原F11及提交后F12，再独立保存；任一阶段失败保各自cause和已提交事实，traffic错误不抹掉其他成功段。正常Nodes明确选择/重读经bodyless GET只读Node与已存观察，精确64位十进制字符串、逐行旧时间、段error/unavailable与历史确认分开呈现；不SSH、不写、不据ok推ready或据旧runtime推当前执行。完整合同、独立输入/正常生产亲验和收口见 [Node 最近完整观察与正常详情 #2011](../PM09/workers/node-latest-details.md)。

BuildController只装配同DB/transactor的NodeDetailReader；生产polling注入完整writer，原消费者/资源生命周期保持。该片迁移3007/create_node_observations保原身份；#2018前向3008/create_task_logs后最高3008。#2011 GET注册时共54路由，#2016新增一路至55，#2018 events为56。

[PM10 #2016](../PM10/workers/client-observation.md)已接通同 caller DB 原 ClientNodeReader/ClientEligibilityService/安全 NodeDetailReader 的薄组合与 `Services.ClientObservationReader`：附属 bodyless `GET /api/v1/clients/{id}/observation` 接 C02-F40，新路由54→55，constructor仅注入不执行业务。原 `/traffic`、Node detail、default polling/共享SSH、DB/migration/Dispatcher与资源生命周期保持；正常生产/嵌入SPA、同key新进程-browser/真读失败恢复、16表及GET零写零SSH的PM本人亲验已通过，原件与限制取任务，永久 PM00 ownership 不变。

[PM10 #2168](../PM10/workers/client-sync-readback.md)在同代 caller DB 为 setter/manual/cycle、共用 probePoller、production fallback 和 Controller 恢复四处 F12 构造显式注入真实 recorder；`Services.ClientSyncReader` 复用原资格/完整 Binding 和同库最近尝试 repository，附属 bodyless GET `/api/v1/clients/{id}/traffic/sync` 由 C02-F40 消费，本题 route_count 91→92。2018 只前向增加每 Client 一行有限 carrier；constructor 仅装配，不打开新 DB/资源或启动 loop。恢复换代取新 DB，原纯 F11→cycle→F12 及退出屏障保持。历史结果、当前资格/目标与 Node 执行分清，完整行为和实际验收只取该唯一任务。

## 中心 REALITY ShortID 附属 HTTP 装配 #1896

[PM06 #1896](../PM06/workers/reality-shortid-form.md#pm-独立验收与交付)新增 `Services.RealityShortIDGenerator` 直绑既有 `security.GenerateRealityShortID`，BuildController仅注入，BuildRouter注册bodyless POST `/api/v1/security/reality/short-id`，计数40→41。原common Result/no-store返回一个short_id，缺seam503/生成失败500；生成无DB/SSH/保存或应用。PM独立生产嵌入SPA/新SQLite生成、原Save、同库新进程新页面重开/Compile通过；精确合同、材料和限制取任务，永久平台owner不变。

## 中心 REALITY 配对生成附属 HTTP 装配 #1892

integrating PM06在本任正式单写授权下接入 `Services.RealityKeyPairGenerator` 直接注入真实 `security.GenerateRealityKeyPair`，BuildRouter注册bodyless POST `/api/v1/security/reality/keypair`，计数39→40。BuildController仅装配、不执行生成，handler沿现common Result返回两字段/no-store，缺seam503/生成失败500；无新DB/Dispatcher/资源，原Save/Compile/Push生命周期不改。真实DI/HTTP及PM独立正常embedded SPA/SQLite生成、同DB重开/Compile/原网页显式Push/官方Core新配对正负控已通过，完整合同/产品与限制取 [唯一task](../PM06/workers/reality-keypair-form.md#pm-独立验收与交付)，永久平台owner不变。

## Node A 读取与 reset 装配 #1831

BuildController由同库NodeRepo/共享SSH注入NodeTrafficReader，原telemetry parser通过函数适配避免循环依赖；读取仅投影成功traffic段，不入账。NodeResetService复用原Task creator/store/registry/唯一Dispatcher；Services实际注册bodyless GET `/nodes/{id}/traffic`和POST `/nodes/{id}/traffic/reset`，router共33条。StartController在Push、Bootstrap、Client reset、Node reset四域旧任务分类后只Start一次；Node reset旧queued/running保收到的commit事实并标failed/unknown，不重放，退出排空再关SSH/DB。永久ownership不变；见[PM10合同与独立验收](../PM10/workers/node-a-traffic.md#pm独立验收与交付)。

- 建议波次：Wave 1
- 范围规模：41 个 Function ID / 114 Function Points
- PM 工作区是持久记录，具体 Agent 会话可以在里程碑间结束并重新创建，不要求长期占用同一上下文。
- Worker 按可验收结果组织任务，所涉 Function IDs 用于合同与 ownership 定位；任务粒度、跨域授权和反证处理统一见 [DELIVERY](../../core/DELIVERY.md#pm-与-worker-的实际工作方式)。

## 文档责任与恢复入口

按 [PM 路由](../../routes/PM_INDEX.md) 和 [DELIVERY 文档责任](../../core/DELIVERY.md#文档与完成责任)执行；模型、正式 Session、并发和合并规则只引用 DELIVERY，不从历史任务复制。

- PM 维护本 README 的领域合同、能力/阻塞、Worker 状态、接口交接和历史索引；创建 Worker 时明确允许文档路径及文档责任，验收时补齐 Worker 无权修改的领域索引与迁移。
- Worker 更新自己的任务文件、实际修改链路、Function Issue/PR 和最小验证证据；跨 ownership 的文档缺口给 PM 精确位置，不擅改全局 canonical。
- 完成前同时检查业务、接口、调用/数据流、current 与历史索引。普通产品 PR 的验收/返修/合并/收口由 integrating PM 完成，Supervisor 判断能力目标、关键路径、任务价值与粒度并纠偏，职责统一见 DELIVERY。

[函数与调用导航](../../catalog/README.md)说明 active 字段和历史字段；本 README 的 Function 索引按 ID 定位 active 行。任务技术说明只保存仍有效的接口与必要证据；过时指令和错误合同删除，原始用户表达按全局对话索引保全。

## 显式策略入口 #1811

四条A/B策略GET/PATCH已由同库`PolicyService`接入，该片router共26条。保存先核Node/Client身份，再Put/readback，随后复用共享SSH：A独立命令、B原F12；不依赖polling开关、不创建新DB或任务队列。HTTP200仅表示中心保存，GET只读中心事实；同步错误和逐Node结果原样保留。永久平台owner仍PM00；合同与证明见[唯一任务](../PM10/workers/explicit-policy-entry.md)。

## Node SSH信任装配 #1817

BuildController 用原同DB Node repository/HostKeyProvider/唯一SSH manager装配 HostKeyConfirmer，Services.NodeHostKeyConfirmer 注册独立confirm adapter；NodeSSHTester注入同manager CloseConnection作fresh测试准备。不增DB/pool/Dispatcher，不启动确认后的测试/安装。合同及证据只见 [PM02唯一任务](../PM02/workers/node-onboarding.md)。

同ID认证失效按 [PM02 #2003唯一合同](../PM02/workers/credential-invalidation.md#唯一结果与行为合同)：同库原CredentialUpdater注入PM02窄同步来源，其提交后一次List精确映射由C00-F08绑定到同manager CloseConnection。BuildController在可能失败的构建步骤后仅注册一次、不启动SSH或依赖optional polling；Controller保存实际unsubscribe。原HTTP/取消/Dispatcher排空后先解除再关闭manager，caller再关DB；解除后的新更新不调用旧pool。来源/映射归PM02、接线/进程生命周期归PM00、pool归PM03，不新增全局监听/队列/DB资源。

## Bootstrap 共享Task接线 #1813

BuildController沿同库Node/Task repo、原加密credential/hostkey/SSH manager装配PM03 Bootstrap service与node.bootstrap handler。Push独立Start/Shutdown兼容入口保留，生产composition不再借Push重复启动dispatcher；Task九字段/状态与GET投影不变，未知旧任务只分类不重放。实际代码、发行及固定head验收见[PM03任务](../PM03/workers/bootstrap-managed-node.md)。

#1829 产品PR以原同库Client/Contribution repo、当前F12和Task repo/creator装配ClientResetService及exact `client.traffic.reset`，与Push/Bootstrap共用原registry/runner/唯一Dispatcher。新增bodyless reset POST后router为31条；StartController在三域旧queued/running分类后只Start一次，reset已确认提交与已知sync保留，旧payload不转执行输入；退出取消排空再关SSH，caller随后关DB。平台实现/协议及optional polling不改，完整领域合同和实际验收边界见 [PM10任务](../PM10/workers/client-b-reset.md)。

## 任务目标

建立 Controller 启动、共享结果/错误、HTTP common、SQLite 核心、Task Engine 与 Task Repository。

## 边界

**负责：**
- `go.mod`
- `cmd/xpanel-controller`
- `internal/contracts/result`
- `internal/contracts/errors`
- `internal/contracts/task`
- `internal/controller/app`
- `internal/controller/tasks`
- `internal/controller/httpapi/common`
- `internal/controller/httpapi/tasks`
- `internal/controller/store/core`
- `internal/controller/store/tasks`
- `migrations/controller/core`
- `migrations/controller/tasks`

**不负责：**
- 领域业务 Repository/handler
- Node 运行时实现
- Xray 语义与编译

## 输入与交付

**主要输入：** 当前产品和架构基线；领域装配消费已交付的对应 PM provider。

**主要交付：**
- 建立 Controller 启动、共享结果/错误、HTTP common、SQLite 核心、Task Engine 与 Task Repository。
- 自有路径中的接口、实现、迁移和必要验证说明。
- 给下游的短交接：可调用接口、DTO/command、已知限制和示例。

## 开发分段

1. **Controller 启动与生命周期** — C00-F01, C00-F02, C00-F03, C00-F04, C00-F05, C00-F06, C00-F07, C00-F08
2. **SQLite 与迁移核心** — C01-F01, C01-F02, C01-F03, C01-F04, C01-F05, C01-F27, C01-F28, C01-F29, C01-F30, C01-F31, C01-F32, C01-F33, C01-F34
3. **Task Engine 与任务编排** — C06-F01, C06-F02, C06-F03, C06-F04, C06-F05, C06-F06, C06-F07, C06-F08, C06-F09, C06-F10
4. **HTTP common 与 task adapters** — C02-F01, C02-F02, C02-F03, C02-F04, C02-F05, C02-F06, C02-F07, C02-F56, C02-F57, C02-F76

这些分段是推荐顺序。代码现状允许时可以交错，但同一时间保持一个清晰的 Active Worker。

## Function 索引

| 模块 | 数量 | Function IDs |
|---|---:|---|
| C00 | 8 | C00-F01, C00-F02, C00-F03, C00-F04, C00-F05, C00-F06, C00-F07, C00-F08 |
| C01 | 13 | C01-F01, C01-F02, C01-F03, C01-F04, C01-F05, C01-F27, C01-F28, C01-F29, C01-F30, C01-F31, C01-F32, C01-F33, C01-F34 |
| C02 | 10 | C02-F01, C02-F02, C02-F03, C02-F04, C02-F05, C02-F06, C02-F07, C02-F56, C02-F57, C02-F76 |
| C06 | 10 | C06-F01, C06-F02, C06-F03, C06-F04, C06-F05, C06-F06, C06-F07, C06-F08, C06-F09, C06-F10 |

详细签名、输入输出、调用关系、错误语义和active/历史字段区别见 [catalog导航](../../catalog/README.md)；按本表Function ID定位，旧source仅作按需证据，不覆盖current合同。

## 协作关系

**实现依赖：** 平台基础无业务 PM 前置；已交付 Draft GET/PATCH/validate/compile 装配消费 PM17 HTTP/service 及 PM04 Client/Binding provider，与同一 DB 的 Draft/Client repositories。

直接caller/callee与跨PM归属按 [active调用边](../../catalog/active_call_edges.csv)精确查询，避免在本页重复维护易漂移计数。

跨 PM 接口优先用小型 type/interface/DTO/command 说明解决；Reviewer 只在边界冲突或全局重新划分时介入，不作为日常审批人。

## Reference 提示

| 功能问题 | 项目 | 参考内容 |
|---|---|---|
| Controller 状态与任务信息流 | `remnawave/panel` | 观察中心化节点管理对象和任务反馈；不采用其通信拓扑 |

实现前先实际查阅适用参考源码/模板，优先复用已登记缓存；结合 XUI 合同择优，记录 commit、文件与采用/拒绝原因。参考冲突或查后仍无法决定才沿 Role 链升级。

## 完成定义

- 本范围的用户可见能力和核心内部能力已连通。
- 下游需要的接口和示例已经交接。
- 关键路径有足以证明行为的编译、单元或最小集成验证。
- 未把相邻 PM 的业务逻辑吸收到本范围。
- 使用过 Reference 时，已记录 commit、查看文件、采用和拒绝内容。
- 本领域 current、任务证据、接口交接与历史索引已同步，跨 ownership 文档缺口已交给 owning Role 并记录处理状态。

## 当前领域合同（2026-09-12）

- [#2165](../PM07/workers/normal-core-update.md#httptasknode-安装)在原Controller同DB/codec/Task/单Dispatcher/shared SSH装配固定支持/官方列表及Core安装handler，沿原九字段Task和system/stdout/stderr Feedback。受理前参数/真实Node/依赖失败零Task/SSH；已安装而反馈或持久失败保安装事实/cause，旧unknown无重放。本题router88→91/production root接线已由PM正常Controller独立核；同DB/原Task与唯一Dispatcher重开通过，无新schema、队列或第二安装库。

- [#2147 WARP 附属 HTTP](../PM16/workers/warp-wizard.md#冻结-http-与账户输入输出)复用 C02-F01 注册 `/api/v1/warp/generate`、`/api/v1/warp/import`，经原 DecodeJSON/common no-store Result 调永久 PM05 C13-F13。C00-F04只构造并注入真实 provider，不在启动生成账户；无新 handler ID、DB/SSH/Task/Apply 或生命周期改动。输入 null/unknown 与安全上游错误取唯一合同，不复用 Cloudflare DNS token/SSH Credential。

- [#1995 新NodeClone](../PM15/workers/node-clone.md)在唯一同库root使用现transactor/NodeRepo/DraftRepo/trafficRepo构造NodeCloner并注入Services；原planned POST /api/v1/nodes/{id}/clone真实接C02-F16→一次F05，route_count从51到52。构建仅装配，不执行source读取/创建/策略/SSH或启动consumer，不新增DB/migration/Dispatcher；原polling、资源/进程生命周期与standalone保持。新Tx接缝已随本真实consumer实现；PM独立正常Controller/embeddedSPA新库完整关键链及九Go包/REST-page/TS/normalbuild通过，输入/oracle/命令与精确收口取原任务Issue #1995/PR #1996。
- [#1988六类outbound模板](../PM15/workers/outbound-templates.md)已接同一caller DB/transactor/DraftRepo与TemplateRepo/Service六API，原45路由增加到51，原14迁移前向注册3006/create_templates精确SQL；原独立SPA/SQLite/Save/新进程重开Compile与迁移证明按未变版本复用。[#1990两P0inbound模板](../PM15/workers/inbound-templates.md)已把现同库clientRepository的ListBindingsByNodeTx只读reader显式注入原TemplateService，六route/51计数、五字段仓储/3006 SQL和旧wire不改；实现与PM独立正常Controller/SQLite/嵌入SPA新p2及同DB-key新进程重开亲验已通过。BuildController仅组装，不执行template读取/CRUD/实例化、开新DB/资源或启动Dispatcher/consumer，constructor业务Calls与生命周期保持；Binding writer不进入新模板seam。

- [#1978静态导出](../PM15/workers/static-links.md)已装配原同 DB/repos/transactor/PreviewService 的 get-only applied reader，同 Node/共享 SSH 的 observation，现 B/A getter与纯原因供 static exporter；root只组装/注入，不执行读取，不开新 DB/资源/Dispatcher/消费者。C02-F55 POST `/api/v1/subscriptions/export`已注册，原route_count=44；[#1986](../PM15/workers/all-clients-export.md)已用同一export.NewService实例同时注入StaticExporter/AllClientsExporter，附属POST `/api/v1/subscriptions/export/all-clients`实际增加一路至45；同实例/原路由定向检查及PM独立新p2正常Controller原Push/SPA同ZIP原文件消费已通过；源/资格/URI规则仍归原领域，正常嵌入SPA/同库/原Push与真实文件消费已由PM独立亲验，完整证明和隔离限制取唯一任务。

- [#1965保存出站Copy](../PM15/workers/cross-node-outbound-copy.md)仅从现同DB/transactor/DraftRepo构造 `templates.NewOutboundCopier` 并注入 `Services.OutboundCopier`；附属POST outbound copy真实注册，该交付时production route_count=43。不另开DB/资源/消费者，原copy_inbound/provider和进程生命周期保持；完整链/PM亲验取任务。

- [#1962 跨节点Copy](../PM15/workers/cross-node-inbound-copy.md)由现同一DB/transactor与Draft/Client repositories构造 `templates.NewInboundCopier` 并注入 `Services.InboundCopier`；附属POST source-node/inbound copy真实注册，该交付时生产route_count为42。构造只注入，无新DB/资源/消费者/迁移，原standalone调用和进程生命周期保持。

- [证书能力 #2127](../PM12/workers/node-certificate-autonomy.md)在同一 caller DB/transactor/SecretCodec、Node/Task repository、registry/单 Dispatcher/共享认证 SSH 装配 certificates.Service 和九条 REST。3011/3012/3013 仅前向增加本域 provider/hostname/profile；Issue 内部先策略接收，再执行签发，Renew 用已收策略。Build 只装配；Start 在 Dispatcher 前分类旧证书 Task 为 interrupted/unknown，退出仍先 cancel/排空任务，再关 SSH/caller DB，不重放。同一装配已由 PM 独立正常页面 Issue/真实 DNS-01 与 CA、原 TLS 显式 Push、中心离线 Node 共享 renew 和同 DB/key 重开纯读回看证明；具体原件与 staging/自然 due 边界留原任务。
- 平台提供 caller-owned DB、唯一迁移 runner、Task 及 HTTP composition；领域配置持久化由 PM17、额度账本由 PM10负责，PM00不吸收领域规则。
- Push/API 的接收或 Task 建立不等于节点已生效；Task 必须承载 PM07/PM08 返回的真实阶段与结果，最终结果通过真实 HTTP/IPC 链路交给 PM16。
- #1789 在 `BuildController` 注册真实 `node.push` handler并复用同库 Draft/revision/A/B 与共享 SSH；`StartController` 启动进程 Dispatcher，已接受任务按进程顺序执行，浏览器结束不取消任务。退出先取消并收完任务再关闭 SSH，caller随后关闭DB；旧进程 queued/running Push 保 unknown且不重放。生产入口和获准 unknown 后继债见 [PM07 task](../PM07/workers/center-push-1789.md)。
- Controller 离线不使节点服务退出；polling/telemetry 缺失或初始化失败不阻塞 HTTP/API/SPA；read side 按实际可信快照判断，缺少可信数据时明确 unavailable。

## 当前状态

[#2218 单节点既有 Binding 局部编辑](../PM04/workers/node-client-binding-patch.md)已接通同一caller DB/transactor/clientRepository构造Binding updater、原Services注入与`PATCH /api/v1/nodes/{node}/clients/{client}`注册（98→99）。F05只在一短事务GetBindingTx→两字段presence合并→原UpsertBindingTx；constructor只装配，无新DB/schema/资源/Dispatcher/后台或业务执行。原完整assign/unassign、正常polling/资格、CLI/UDS/Push和退出屏障保持。PM不同输入的正常SPA/同DB-key新进程回读/完整Compile/显式Push/Core证明、后台真实差量及unknown边界见同Task；固定852e0dae/base be66e810的正式独立Review未发现阻断；产品合并、Worker验收与资源生命周期的精确事实取原#2218/PR2221。永久平台owner不变。

[#1825 全局 Client 列表](../PM04/workers/client-list-workspace.md) 由 integrating PM04 在原同一已迁移 DB 的 `clientRepository` 上构造 `NewClientListReader` 并注入 `Services.ClientListReader`，router 新增 bodyless `GET /api/v1/clients`（28→29 routes）。repository/service/HTTP/真实 `/clients` 列表选择已连通，原 Create/Get/assign/B 与 API/SPA、资源生命周期保持；不新建 DB/迁移、默认状态或后台消费者，不依赖 optional polling。PM 亲验正常 executable 嵌入 SPA/SQLite 的真实创建、刷新、同库重开、不同 ID 原目标与网络错误保输入，见[验收](../PM04/workers/client-list-workspace.md#pm独立验收与交付)。永久平台 owner 仍 PM00；精确 Git/Role 收口取原 Issue。

[#1809 / PR #1810](https://github.com/wcyws/xui/pull/1810)由integrating PM10在同一生产polling装配中复用caller DB、原贡献repo、B/Binding reader与共享SSH，接通F11提交后F12；默认30秒串行scheduler与Controller资源/启动边界不变。逐Node保存/适用/执行事实由Store消费，完整合同与真实双Node独立验证见[唯一任务](../PM10/workers/client-eligibility-sync.md)。永久平台owner仍PM00。

[#1801 / PR #1802](https://github.com/wcyws/xui/pull/1802)由integrating PM04新增`POST /api/v1/clients/{id}/assign`，该片router为22条route（#1811四条策略接口接入后该片为26条）；`BuildController`用现同库clientRepository构造`clients.NewClientAssigner`并注入Services，不新建DB/迁移或旁路writer。六字段创建/按ID读取、完整Binding保存重读与原Compiler已有生产网页consumer；PM亲验正常Controller嵌入SPA、同库双Node/重开/真实JSON/错误恢复，无Draft/Traffic/Task/revision写入。精确合同、固定head与最终Role/Git回执只见[PM04任务](../PM04/workers/client-binding-workspace.md#pm独立验收与交付)与[tracking #830](https://github.com/wcyws/xui/issues/830)；永久平台owner仍PM00，不扩大为Bootstrap/节点应用或全C29-F08完成。

本次跨域接入由 integrating PM07 [#1789 / PR #1790](https://github.com/wcyws/xui/pull/1790) 完成生产 Push/Task 与 applied 的实现和独立真实链验证，永久平台 owner 仍为 PM00；正式 Worker与最终收口只在 [PM07当前入口](../PM07/README.md#当前状态) 维护，下列 #1456 等记录保留各自证据边界。

领域 tracking：[Issue #17](https://github.com/wcyws/xui/issues/17)。[#2018 真实任务进展与持久日志](workers/task-feedback.md) 已接通生产 Task/原 node.push → 同库有序安全system日志 → SSE/replay → 正常 `/tasks`，原PM独立生产亲验与Git/Role历史保持。当前新增 [PM13 #2020](../PM13/workers/apt-update.md#pm独立验收与交付) 固定 apt 索引刷新消费者，复用该同库Task链，新增明确source与真实stdout/stderr；其本人独立亲验和收口由integrating PM13负责，永久PM00 ownership不变。

#1456 的生产轮询已由 [PR #1459](https://github.com/wcyws/xui/pull/1459) 交付，真实命令、原 Worker 和初次未 materialize 会话的历史证据见 [原任务](workers/c00-f04-production-node-polling.md)。这不是本轮活动派工。

前项 [Draft 校验生产装配 #1323](https://github.com/wcyws/xui/issues/1323) 已由唯一 [PR #1324](https://github.com/wcyws/xui/pull/1324) 交付，增强 C00-F04/C02-F01 而不增加 Function 计数。产品固定 `b9e211b51a2d7f25d80388f821d0fb6cde0fe1e5`，Worker final `3868bb3cb726089bf4a8c09887fa993619f0597b` 仅多任务文档，产品树一致。21 项 focused app/router 测试通过，见 [验收](https://github.com/wcyws/xui/pull/1324#issuecomment-5732967458) 与 [task](workers/draft-validate-composition.md)。旧文档复查有效证据留在 [复查记录](DOCUMENT_REVIEW_1310.md)。

- **Controller**：配置、持久密钥、HTTP/HTTPS、编译时嵌入SPA与真实命令入口已交付。正式命令现以同一已迁移DB、`BuildController`的Node repository及共享SSH manager组装C22-F01/F02/F03/F04→F11已持久贡献轮询；[#2050](../PM10/workers/client-b-auto-cycle.md#pm独立验收与产品收口)同 DB/transactor/GetTx/traffic repository/原 F12 和共享 SSH 构造独立 B fixed loop/纯 reader，Build 仅注入；`StartController`以原 child context 一次启动默认 1 秒串行 B 检查，独立于 Node polling，退出取消并等待真实 loop/有限收尾后按 [#2003生命周期](../PM02/workers/credential-invalidation.md#唯一结果与行为合同)先解除本Controller凭据失效绑定，再关闭自身SSH manager，DB及注入资源由caller持有。`web/build-production.sh`已验证真实SPA构建；配置/资源边界见[启动合同](workers/controller-runnable-config-startup-contract-640.md)。
- **SQLite**：唯一Migrator/Transactor、Health和WAL一致性backup已交付。`RunControllerMigrations`显式组合credentials/nodes/clients/tasks/snapshots/drafts/traffic，#1789 的2013/add_node_applied_revision保持；#1817前向2014/add_node_ssh_trust_endpoint保旧key/first_seen_at，legacy endpoint=NULL、confirmed=false、trust_version=1。既有migration身份与旧Draft行applied为空保持。 #2050 前向追加 2016/add_client_b_fixed_cycle，旧 B 四字段/null/零/A/history 保持； #2056 前向 3009/create_node_proxy_probes，该次交付实测 20 项。当前 C00-F03 共注册 28 项，最高 `3015/create_system_command_presets`，旧库正常启动保旧版本身份和旧行，同 key 重开无新增迁移。C00-F04 用原 caller-owned DB/Transactor 装配库，C02-F01 新增四条 System CRUD 路由，正常启动实测 103 条。完整新备份包含新表，恢复预检仍要求 schema 和 migration identities 精确一致。 [#2235](../PM13/workers/command-presets.md)
- **Task**：Repository Create/Get/UpdateStatus/List及安全结果UpdatePayload已接生产Push；原九字段/domain状态与终态在最后payload/日志尝试后写入保持，反馈/持久失败保cause与部分事实。#2018独立TaskLog/SetPhase/AppendLog/ListLogs服务runner/Push安全system；#2020 node.apt.update、[#2022 node.kernel.install](../PM13/workers/kernel-install.md#pm-独立验收与收口)、[#2024 node.kernel.default](../PM13/workers/kernel-default.md)与[#2026 node.reboot](../PM13/workers/node-reboot.md)提供各自实际工具双流/安全system及领域结果。BuildController同Task repo/registry/runner/单Dispatcher/共享SSH注册各kind并注入Services；StartController一次Start前分类旧queued/running，不恢复授权或重放，保已有真实exit/安装、默认或boot/SystemInfo观察，无退出才null。reboot的一次性admission不从payload恢复；不同boot及同boot完整信息才rebooted/100，命令接受/连通不证明新boot，unknown不重放。默认有效回读与Task/反馈持久结果分清，不据exit0冒成功。Retry原函数只保旧Task并创建queued，未注册HTTP且不自动运行。 [#2035 node.system.upgrade](../PM13/workers/system-upgrade.md)同库注册/一次性admission，真实exit与before/after/changes和具名kernel提示分列；旧queued/running保原事实分类unknown，不重放，原Task/日志/schema语义保持。 [#2041 node.custom.command](../PM13/workers/custom-command.md)复用同Node/Task repos、Creator/registry/单Dispatcher/共享认证RunStream，原命令一次性admission只在本进程；真实原文本双流/exit/null/output_complete沿同Feedback/TaskLog持久，最后结果/log先于runner终态。Start前只分类本kind旧queued/running为unknown并保command/已录exit/日志，不从payload恢复授权或重放；原Task/日志查询、状态、schema与所有权保持。 [#2044 node.network.tuning](../PM13/workers/network-tuning.md#worker交付与pm独立亲验)及[#2046 node.provider.cleanup](../PM13/workers/provider-cleanup.md)复用同库Creator/registry/runner/唯一Dispatcher与共享认证SSH，各固定source沿原Feedback/TaskLog。调优保存运行与marked自有file分别事实；清理保存selection/snapshot、完整before、stop独立after_stop及remove后实际包/unit/文件状态、全部APT动作、真实阶段exit或null。各阶段progress0，完整applied/completed才100；非0保实际partial、缺退出/观察unknown，末结果/log尝试先于runner终态，反馈失败保cause/已观察效果。Start前各域只分类本kind旧queued/running failed/unknown/process_interrupted并保已有事实/log，不恢复admission/SSH重放；原Task九字段、日志查询、schema/资源与同DB-keyTasks回看保持。
- **Task HTTP**：详情C02-F56与通用列表C02-F76（必填正整数limit）已接真实持久化链，列表经C28-F04→C06-F09→C01-F34。九字段DTO只将success映射为succeeded，其余状态/payload保持；PM16独立`/tasks`保通用列表，精确GET与bodyless events流按原ID读取当前九字段/独立日志；SSE每批256、每连接1024，显式重连/下一页，不写库/SSH。初读失败走common，开流后安全error；请求随Controller退出取消，不把Task混入Dashboard summary。
- **Dashboard**：[#1156](https://github.com/wcyws/xui/pull/1156)已将真实NodeRepo.List与persisted Snapshot reader接入命令/HTTP；缺少或不可信快照为unavailable，可信完整集合按实际状态返回ready/not_ready。polling缺失不阻断HTTP，也不单独决定已有快照的可用性；#1456只接生产贡献拉取；#2056新增独立health writer，不从traffic推readiness，node.probe沿原Task/Dispatcher且启动只分类旧未完Task不重放。
- **Draft HTTP**：[PATCH #1280](https://github.com/wcyws/xui/pull/1280)、[compile #1286](https://github.com/wcyws/xui/pull/1286)、[GET #1296](https://github.com/wcyws/xui/pull/1296)及[validate #1324](https://github.com/wcyws/xui/pull/1324)均已装配。GET初始化缺行且F08失败保留已提交初始化；PATCH只保存中心；compile读取保存Document并保持Draft/version/applied不变；validate只读保存配置与同事务PM04身份，返回模型报告（配置失败仍为200/data.valid=false/findings，缺Draft404且不创建）。完整接口、独有Reference与固定验证分别留在下方任务；这些历史装配证据不扩大范围。现Draft网页、Client/Binding网页与独立Push/Apply消费分别见PM16 #1797、本包#1801及PM07 #1789。

## 尚未闭合的主链

- #1789已接通node.push创建/注册/执行与结果；#2018已交SetPhase/持久日志/events与正常Tasks，#2020固定apt索引刷新、#2022准确内核包安装、[#2024](../PM13/workers/kernel-default.md)标准GRUB默认操作及[#2026](../PM13/workers/node-reboot.md)一次标准重启/有界真实新boot-SystemInfo消费者已接，均沿原同库资源且不重放旧任务。其他领域专属阶段/远端输出、Retry HTTP/artifact/取消仍独立规划。 [#2035](../PM13/workers/system-upgrade.md)再接明确模式系统包升级的真实双流/包对照和可选kernel提示，沿同一资源及恢复规则。 [#2041](../PM13/workers/custom-command.md)单次命令已接同Task/共享SSH真实输出和退出或unknown、同DB-key新Controller-browser回读，不重放；[#2044](../PM13/workers/network-tuning.md)有限网络调优保存运行/file的applied/partial/unknown；[#2046](../PM13/workers/provider-cleanup.md)明确stop/remove保存前态、独立after_stop/卸包后事实与真实exit/partial/unknown，原Tasks/重开/旧授权不重放保持；其它输出/rich历史与Retry/Cancel/artifact仍独立。
- Dashboard持久读侧已接通；正式命令现接入#1456已持久贡献轮询，仍独立读取可信三字段快照。完整observation latest与正常只读详情已由#2011接通；[#2056](../PM09/workers/node-health-probe.md)经独立真实health段接通可信三字段writer、全Node卡与逐入口10分钟代理检查；贡献入账不推导ready，history/applied仍独立。
- 已有Draft GET/PATCH/validate/compile不重复派遣；#1789 消费保存输入，已接通固定revision/Bundle→真实Apply回包→中心applied。现Draft工作区与本包Client身份/完整Binding网页已消费既有接口；完整协议/身份管理、差异/Revision/Rollback、Profile/Bootstrap来源及unknown的现场运行证据确认仍由对应owner后继完成。保存、上传、接受命令或unknown不等于节点生效。

## 接口与任务证据

- [真实 Task 进展与持久日志 #2018](workers/task-feedback.md)

以下索引包含本领域所有任务说明。有效函数签名、输入输出、错误、Reference与固定验证保留；旧执行权限和阶段状态不形成第二启动链。原始交付差异可按各任务Issue/PR固定提交追溯。

- [c00-f02-open-controller-db-50](c00-f02-open-controller-db-50.md)
- [C01-F27](workers/C01-F27.md)
- [C01-F28](workers/C01-F28.md)
- [C01-F29](workers/C01-F29.md)
- [C01-F34](workers/C01-F34.md)
- [C02-F56](workers/C02-F56.md)
- [C02-F76](workers/C02-F76.md)
- [C06-F01](workers/C06-F01.md)
- [C06-F02](workers/C06-F02.md)
- [C06-F03](workers/C06-F03.md)
- [C06-F08](workers/C06-F08.md)
- [C06-F09](workers/C06-F09.md)
- [C06-F10](workers/C06-F10.md)
- [C28-F01-production-composition](workers/C28-F01-production-composition.md)
- [c00-f01-controller-config-644](workers/c00-f01-controller-config-644.md)
- [c00-f02-foreign-keys-correction-130](workers/c00-f02-foreign-keys-correction-130.md)
- [c00-f03-nodes-composition-140](workers/c00-f03-nodes-composition-140.md)
- [c00-f03-run-controller-migrations-78](workers/c00-f03-run-controller-migrations-78.md)
- [c00-f04-build-controller-172](workers/c00-f04-build-controller-172.md)
- [c00-f04-production-node-polling](workers/c00-f04-production-node-polling.md)
- [c00-f05-f06-embedded-command-652](workers/c00-f05-f06-embedded-command-652.md)
- [c00-f05-f06-start-controller-646](workers/c00-f05-f06-start-controller-646.md)
- [c00-f05-https-coordinator-650](workers/c00-f05-https-coordinator-650.md)
- [c00-f05-startup-preflight-648](workers/c00-f05-startup-preflight-648.md)
- [c01-f01-migrate-45](workers/c01-f01-migrate-45.md)
- [c01-f02-withtx-52](workers/c01-f02-withtx-52.md)
- [c01-f03-backup-controller-db](workers/c01-f03-backup-controller-db.md)
- [c01-f05-health-48](workers/c01-f05-health-48.md)
- [c02-f01-build-router-165](workers/c02-f01-build-router-165.md)
- [c02-f01-c00-f04-node-create-composition-320](workers/c02-f01-c00-f04-node-create-composition-320.md)
- [c05-f02-host-key-provider-migration-integration](workers/c05-f02-host-key-provider-migration-integration.md)
- [common-result-error](workers/common-result-error.md)
- [concrete-http-server-631](workers/concrete-http-server-631.md)
- [controller-runnable-config-startup-contract-640](workers/controller-runnable-config-startup-contract-640.md)
- [dashboard-summary-router-wiring-627](workers/dashboard-summary-router-wiring-627.md)
- [draft-compile-composition](workers/draft-compile-composition.md)
- [draft-get-composition](workers/draft-get-composition.md)
- [draft-validate-composition](workers/draft-validate-composition.md)
- [draft-patch-composition](workers/draft-patch-composition.md)
- [http-common-adapters](workers/http-common-adapters.md)
